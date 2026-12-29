//go:build !arm64 && !amd64

package p83
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p82"
"unsafe"
)
func Fn9191(m*base.Module,l0 int32,l1 int32){d:=m.M
var du,e,dk,an,j,bx,ao,ap,by,dl,dm,k,aq,bz,l,bA int32
var dn,c,n,ar,bB,bC,o,p,as,do,q,at,bD,r,s,t int32
var au,u,v,bE,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,av,al,am,aw int32
var ax,ay,az,aA,bF,bG,bH,bI,bJ,dp,dq,dr,a,f,bK,b int32
var aB,aC,bL,aD,bM,bN,aE,aF,bO,bP,aG,aH,bQ,aI,bR,bS int32
var aJ,aK,bT,bU,aL,aM,bV,aN,bW,bX,aO,aP,bY,bZ,aQ,aR int32
var aS,b0,b1,b2,b3,b4,b5,g,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,aT,aU,cG,aV int32
var h,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,cH,bw,cI,cJ,i,cK,cL,cM,cN,cO,cP int32
var cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5 int32
var c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,ds,di,dj,dt int32
du=m.G0
e=du+ -64
m.G0=e
dk= *(*int32)(unsafe.Add(d,uint32(l0)+16))
an= *(*int32)(unsafe.Add(d,uint32(l0)+12))
j= *(*int32)(unsafe.Add(d,uint32(l0)+8))
bx= *(*int32)(unsafe.Add(d,uint32(l0)+4))
ao= *(*int32)(unsafe.Add(d,uint32(l0)))
ap=0
for{by= *(*int32)(unsafe.Add(d,uint32(l1+ap)))
dl=8
*(*int32)(unsafe.Add(d,uint32(ap+e)))=int32(uint32((by^base.I32_rotr(by,int32(16)))&-16711936)>>(uint(dl)%32))^base.I32_rotr(by,dl)
dm=ap+4
if dm!=64{ap=dm
continue
}
break
break
}
k= *(*int32)(unsafe.Add(d,uint32(e)+56))
aq= *(*int32)(unsafe.Add(d,uint32(e)+32))
bz= *(*int32)(unsafe.Add(d,uint32(e)+24))
l= *(*int32)(unsafe.Add(d,uint32(e)+52))
bA= *(*int32)(unsafe.Add(d,uint32(e)+8))
dn= *(*int32)(unsafe.Add(d,uint32(e)))
c=1
n=base.I32_rotl(l^(bA^dn^aq),c)
ar= *(*int32)(unsafe.Add(d,uint32(e)+44))
bB= *(*int32)(unsafe.Add(d,uint32(e)+20))
bC= *(*int32)(unsafe.Add(d,uint32(e)+12))
o=base.I32_rotl(n^(ar^(bB^bC)),c)
p=base.I32_rotl(k^(aq^bz)^o,c)
as= *(*int32)(unsafe.Add(d,uint32(e)+36))
do= *(*int32)(unsafe.Add(d,uint32(e)+4))
q=base.I32_rotl(as^(bC^do)^k,c)
at= *(*int32)(unsafe.Add(d,uint32(e)+48))
bD= *(*int32)(unsafe.Add(d,uint32(e)+16))
r=base.I32_rotl(q^(at^(bz^bD)),c)
s=base.I32_rotl(ar^as^q^p,c)
t=base.I32_rotl(s^(k^at^r),c)
au= *(*int32)(unsafe.Add(d,uint32(e)+40))
u= *(*int32)(unsafe.Add(d,uint32(e)+60))
v=base.I32_rotl(u^(bA^bD^au),c)
bE= *(*int32)(unsafe.Add(d,uint32(e)+28))
w=base.I32_rotl(v^(bE^bB^l),c)
x=base.I32_rotl(au^aq^n^w,c)
y=base.I32_rotl(x^(l^ar^o),c)
z=base.I32_rotl(y^(n^k^p),c)
A=base.I32_rotl(z^(q^o^s),c)
B=base.I32_rotl(p^r^t^A,c)
C=base.I32_rotl(as^bE^u^r,c)
D=base.I32_rotl(C^(au^at^v),c)
E=base.I32_rotl(q^u^C^t,c)
F=base.I32_rotl(D^(r^v)^E,c)
G=base.I32_rotl(s^C^E^B,c)
H=base.I32_rotl(G^(t^D^F),c)
I=base.I32_rotl(l^u^w^D,c)
J=base.I32_rotl(I^(n^v^x),c)
K=base.I32_rotl(J^(o^w^y),c)
L=base.I32_rotl(K^(p^x^z),c)
N=base.I32_rotl(L^(s^y^A),c)
O=base.I32_rotl(N^(t^z^B),c)
P=base.I32_rotl(O^(A^E^G),c)
Q=base.I32_rotl(B^F^H^P,c)
R=base.I32_rotl(w^C^I^F,c)
S=base.I32_rotl(R^(x^D^J),c)
T=base.I32_rotl(E^I^R^H,c)
U=base.I32_rotl(S^(F^J)^T,c)
V=base.I32_rotl(G^R^T^Q,c)
W=base.I32_rotl(V^(H^S^U),c)
X=base.I32_rotl(y^I^K^S,c)
Y=base.I32_rotl(X^(z^J^L),c)
Z=base.I32_rotl(Y^(A^K^N),c)
aa=base.I32_rotl(Z^(B^L^O),c)
ab=base.I32_rotl(aa^(G^N^P),c)
ac=base.I32_rotl(ab^(H^O^Q),c)
ad=base.I32_rotl(ac^(P^T^V),c)
ae=base.I32_rotl(Q^U^W^ad,c)
*(*int32)(unsafe.Add(d,uint32(e)))=ae
af=base.I32_rotl(K^R^X^U,c)
ag=base.I32_rotl(L^S^Y^af,c)
ah=base.I32_rotl(ag^(N^X^Z),c)
ai=base.I32_rotl(T^X^af^W,c)
aj=base.I32_rotl(ai^(U^Y^ag),c)
ak=base.I32_rotl(af^Z^ah^aj,c)
*(*int32)(unsafe.Add(d,uint32(e)+4))=ak
av=base.I32_rotl(V^af^ai^ae,c)
*(*int32)(unsafe.Add(d,uint32(e)+12))=av
al=base.I32_rotl(O^Y^aa^ah,c)
am=base.I32_rotl(al^(P^Z^ab),c)
aw=base.I32_rotl(am^(Q^aa^ac),c)
*(*int32)(unsafe.Add(d,uint32(e)+8))=aw
ax=base.I32_rotl(aa^ag^al^ak,c)
*(*int32)(unsafe.Add(d,uint32(e)+16))=ax
ay=base.I32_rotl(V^ab^ad^aw,c)
*(*int32)(unsafe.Add(d,uint32(e)+20))=ay
az=base.I32_rotl(ab^ah^am^ax,c)
*(*int32)(unsafe.Add(d,uint32(e)+28))=az
aA=base.I32_rotl(W^ag^aj^av,c)
*(*int32)(unsafe.Add(d,uint32(e)+24))=aA
bF=base.I32_rotl(W^ac^ae^ay,c)
*(*int32)(unsafe.Add(d,uint32(e)+32))=bF
bG=base.I32_rotl(ah^ai^ak^aA,c)
*(*int32)(unsafe.Add(d,uint32(e)+36))=bG
bH=base.I32_rotl(ad^ai^av^bF,c)
*(*int32)(unsafe.Add(d,uint32(e)+44))=bH
bI=base.I32_rotl(ac^al^aw^az,c)
*(*int32)(unsafe.Add(d,uint32(e)+40))=bI
bJ=base.I32_rotl(aj^al^ax^bG,c)
*(*int32)(unsafe.Add(d,uint32(e)+48))=bJ
dp=base.I32_rotl(ak^am^az^bJ,c)
*(*int32)(unsafe.Add(d,uint32(e)+60))=dp
dq=base.I32_rotl(ae^aj^aA^bH,c)
*(*int32)(unsafe.Add(d,uint32(e)+56))=dq
dr=base.I32_rotl(ad^am^ay^bI,c)
*(*int32)(unsafe.Add(d,uint32(e)+52))=dr
a=5
f=1518500249
bK=dn+(base.I32_rotl(ao,a)+dk+((j^an)&bx^an))+f
b=30
aB=base.I32_rotl(bK,b)
aC=base.I32_rotl(bx,b)
bL=do+(an+((aC^j)&ao^j))+base.I32_rotl(bK,a)+f
aD=base.I32_rotl(ao,b)
bM=bA+j+(bK&(aC^aD)^aC)+base.I32_rotl(bL,a)+f
bN=bC+aC+(bL&(aB^aD)^aD)+base.I32_rotl(bM,a)+f
aE=base.I32_rotl(bM,b)
aF=base.I32_rotl(bL,b)
bO=aD+bD+(bM&(aB^aF)^aB)+base.I32_rotl(bN,a)+f
bP=bB+aB+(bN&(aE^aF)^aF)+base.I32_rotl(bO,a)+f
aG=base.I32_rotl(bP,b)
aH=base.I32_rotl(bN,b)
bQ=aF+bz+(bO&(aE^aH)^aE)+base.I32_rotl(bP,a)+f
aI=base.I32_rotl(bO,b)
bR=aE+bE+(bP&(aI^aH)^aH)+base.I32_rotl(bQ,a)+f
bS=aq+aH+(bQ&(aG^aI)^aI)+base.I32_rotl(bR,a)+f
aJ=base.I32_rotl(bR,b)
aK=base.I32_rotl(bQ,b)
bT=aI+as+(bR&(aK^aG)^aG)+base.I32_rotl(bS,a)+f
bU=au+aG+(bS&(aJ^aK)^aK)+base.I32_rotl(bT,a)+f
aL=base.I32_rotl(bU,b)
aM=base.I32_rotl(bS,b)
bV=aK+ar+(bT&(aM^aJ)^aJ)+base.I32_rotl(bU,a)+f
aN=base.I32_rotl(bT,b)
bW=aJ+at+(bU&(aN^aM)^aM)+base.I32_rotl(bV,a)+f
bX=l+aM+(bV&(aL^aN)^aN)+base.I32_rotl(bW,a)+f
aO=base.I32_rotl(bW,b)
aP=base.I32_rotl(bV,b)
bY=k+aN+(bW&(aL^aP)^aL)+base.I32_rotl(bX,a)+f
bZ=u+aL+(bX&(aO^aP)^aP)+base.I32_rotl(bY,a)+f
aQ=base.I32_rotl(bZ,b)
aR=base.I32_rotl(bY,b)
aS=base.I32_rotl(bX,b)
b0=n+aP+(bY&(aS^aO)^aO)+base.I32_rotl(bZ,a)+f
b1=q+aO+(bZ&(aR^aS)^aS)+base.I32_rotl(b0,a)+f
b2=base.I32_rotl(b1,b)
b3=base.I32_rotl(b0,b)
b4=aS+v+(b0&(aQ^aR)^aR)+base.I32_rotl(b1,a)+f
b5=aR+o+(b1&(aQ^b3)^aQ)+base.I32_rotl(b4,a)+f
g=1859775393
b6=r+aQ+(b2^b3^b4)+base.I32_rotl(b5,a)+g
b7=base.I32_rotl(b6,b)
b8=base.I32_rotl(b5,b)
b9=base.I32_rotl(b4,b)
ca=b3+w+(b9^b2^b5)+base.I32_rotl(b6,a)+g
cb=p+b2+(b8^b9^b6)+base.I32_rotl(ca,a)+g
cc=base.I32_rotl(cb,b)
cd=base.I32_rotl(ca,b)
ce=b9+C+(b7^b8^ca)+base.I32_rotl(cb,a)+g
cf=b8+x+(b7^cd^cb)+base.I32_rotl(ce,a)+g
cg=s+b7+(cc^cd^ce)+base.I32_rotl(cf,a)+g
ch=base.I32_rotl(cg,b)
ci=base.I32_rotl(cf,b)
cj=base.I32_rotl(ce,b)
ck=cd+D+(cj^cc^cf)+base.I32_rotl(cg,a)+g
cl=cc+y+(ci^cj^cg)+base.I32_rotl(ck,a)+g
cm=base.I32_rotl(cl,b)
cn=base.I32_rotl(ck,b)
co=cj+t+(ch^ci^ck)+base.I32_rotl(cl,a)+g
cp=ci+I+(ch^cn^cl)+base.I32_rotl(co,a)+g
cq=z+ch+(cm^cn^co)+base.I32_rotl(cp,a)+g
cr=base.I32_rotl(cq,b)
cs=base.I32_rotl(cp,b)
ct=base.I32_rotl(co,b)
cu=cn+E+(ct^cm^cp)+base.I32_rotl(cq,a)+g
cv=cm+J+(cs^ct^cq)+base.I32_rotl(cu,a)+g
cw=base.I32_rotl(cv,b)
cx=base.I32_rotl(cu,b)
cy=ct+A+(cr^cs^cu)+base.I32_rotl(cv,a)+g
cz=cs+F+(cr^cx^cv)+base.I32_rotl(cy,a)+g
cA=K+cr+(cw^cx^cy)+base.I32_rotl(cz,a)+g
cB=base.I32_rotl(cA,b)
cC=base.I32_rotl(cy,b)
cD=cx+B+(cC^cw^cz)+base.I32_rotl(cA,a)+g
cE=base.I32_rotl(cz,b)
cF=cw+R+(cC^cE^cA)+base.I32_rotl(cD,a)+g
aT=L+cC+(cD^(cB^cE))+base.I32_rotl(cF,a)+g
aU=base.I32_rotl(cF,b)
cG=base.I32_rotl(cD,b)
aV=cE+G+(cG^cB^cF)+base.I32_rotl(aT,a)+g
h=1894007588
aW=S+cB+((aT|aU)&cG|aT&aU)+base.I32_rotl(aV,a)-h
aX=base.I32_rotl(aW,b)
aY=base.I32_rotl(aT,b)
aZ=cG+N+((aV|aY)&aU|aV&aY)+base.I32_rotl(aW,a)-h
a0=base.I32_rotl(aV,b)
a1=aU+H+((a0|aW)&aY|a0&aW)+base.I32_rotl(aZ,a)-h
a2=X+aY+((aZ|aX)&a0|aZ&aX)+base.I32_rotl(a1,a)-h
a3=base.I32_rotl(a1,b)
a4=base.I32_rotl(aZ,b)
a5=a0+O+((a1|a4)&aX|a1&a4)+base.I32_rotl(a2,a)-h
a6=T+aX+((a2|a3)&a4|a2&a3)+base.I32_rotl(a5,a)-h
a7=base.I32_rotl(a6,b)
a8=base.I32_rotl(a2,b)
a9=a4+Y+((a5|a8)&a3|a5&a8)+base.I32_rotl(a6,a)-h
ba=base.I32_rotl(a5,b)
bb=a3+P+((a6|ba)&a8|a6&ba)+base.I32_rotl(a9,a)-h
bc=U+a8+((a9|a7)&ba|a9&a7)+base.I32_rotl(bb,a)-h
bd=base.I32_rotl(bb,b)
be=base.I32_rotl(a9,b)
bf=ba+Z+((bb|be)&a7|bb&be)+base.I32_rotl(bc,a)-h
bg=Q+a7+((bc|bd)&be|bc&bd)+base.I32_rotl(bf,a)-h
bh=base.I32_rotl(bg,b)
bi=base.I32_rotl(bc,b)
bj=be+af+((bi|bf)&bd|bi&bf)+base.I32_rotl(bg,a)-h
bk=base.I32_rotl(bf,b)
bl=bd+aa+((bk|bg)&bi|bk&bg)+base.I32_rotl(bj,a)-h
bm=V+bi+((bj|bh)&bk|bj&bh)+base.I32_rotl(bl,a)-h
bn=base.I32_rotl(bl,b)
bo=base.I32_rotl(bj,b)
bp=bk+ag+((bl|bo)&bh|bl&bo)+base.I32_rotl(bm,a)-h
bq=ab+bh+((bm|bn)&bo|bm&bn)+base.I32_rotl(bp,a)-h
br=base.I32_rotl(bq,b)
bs=base.I32_rotl(bm,b)
bt=base.I32_rotl(bp,b)
bu=bo+W+((bs|bp)&bn|bs&bp)+base.I32_rotl(bq,a)-h
bv=bn+ah+(bs&(bq|bt)|bq&bt)+base.I32_rotl(bu,a)-h
cH=base.I32_rotl(bv,b)
bw=base.I32_rotl(bu,b)
cI=bs+ac+((bu|br)&bt|bu&br)+base.I32_rotl(bv,a)-h
cJ=bt+ai+((bv|bw)&br|bv&bw)+base.I32_rotl(cI,a)-h
i=899497514
cK=al+br+(cH^bw^cI)+base.I32_rotl(cJ,a)-i
cL=base.I32_rotl(cK,b)
cM=base.I32_rotl(cJ,b)
cN=base.I32_rotl(cI,b)
cO=bw+ad+(cN^cH^cJ)+base.I32_rotl(cK,a)-i
cP=cH+aj+(cM^cN^cK)+base.I32_rotl(cO,a)-i
cQ=base.I32_rotl(cP,b)
cR=base.I32_rotl(cO,b)
cS=cN+am+(cL^cM^cO)+base.I32_rotl(cP,a)-i
cT=cM+ae+(cR^cL^cP)+base.I32_rotl(cS,a)-i
cU=ak+cL+(cQ^cR^cS)+base.I32_rotl(cT,a)-i
cV=base.I32_rotl(cU,b)
cW=base.I32_rotl(cT,b)
cX=base.I32_rotl(cS,b)
cY=cR+aw+(cX^cQ^cT)+base.I32_rotl(cU,a)-i
cZ=cQ+av+(cW^cX^cU)+base.I32_rotl(cY,a)-i
c0=base.I32_rotl(cZ,b)
c1=base.I32_rotl(cY,b)
c2=cX+ax+(cV^cW^cY)+base.I32_rotl(cZ,a)-i
c3=cW+ay+(c1^cV^cZ)+base.I32_rotl(c2,a)-i
c4=aA+cV+(c0^c1^c2)+base.I32_rotl(c3,a)-i
c5=base.I32_rotl(c4,b)
c6=base.I32_rotl(c3,b)
c7=base.I32_rotl(c2,b)
c8=c1+az+(c7^c0^c3)+base.I32_rotl(c4,a)-i
c9=c0+bF+(c6^c7^c4)+base.I32_rotl(c8,a)-i
da=base.I32_rotl(c9,b)
db=base.I32_rotl(c8,b)
dc=c7+bG+(c5^c6^c8)+base.I32_rotl(c9,a)-i
dd=c6+bI+(db^c5^c9)+base.I32_rotl(dc,a)-i
de=bH+c5+(da^db^dc)+base.I32_rotl(dd,a)-i
df=base.I32_rotl(de,b)
*(*int32)(unsafe.Add(d,uint32(l0)+16))=dk+df
dg=base.I32_rotl(dc,b)
dh=db+bJ+(dg^da^dd)+base.I32_rotl(de,a)-i
ds=base.I32_rotl(dh,b)
*(*int32)(unsafe.Add(d,uint32(l0)+12))=ds+an
di=base.I32_rotl(dd,b)
dj=da+dr+(di^dg^de)+base.I32_rotl(dh,a)-i
*(*int32)(unsafe.Add(d,uint32(l0)+8))=base.I32_rotl(dj,b)+j
dt=dg+dq+(di^df^dh)+base.I32_rotl(dj,a)-i
*(*int32)(unsafe.Add(d,uint32(l0)+4))=dt+bx
*(*int32)(unsafe.Add(d,uint32(l0)))=ao+dp+di+(df^ds^dj)+base.I32_rotl(dt,a)-i
base.MemoryFill(m,e,int32(0),int32(64))
m.G0=e- -64
return
}
func Fn10001(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var fF,e,Y,fG,fH,an,fI,fJ,fK,Z,cW,fL,fM,fN,cX,fO int32
var fP,fQ,b,J,cY,K,cZ,c0,aQ,fR,c1,fS,aR,aS,aT,fT int32
var c2,fU,aU,aV,fV,fW,c3,c4,c5,fX,aa,aW,c6,c7,fY,aX int32
var aY,fZ,c8,c9,f0,aZ,a0,u,a1,a2,f1,a3,ao,da,a4,db int32
var a5,ap,a6,f2,aq,f3,f4,v,a7,a8,f5,a9,ar,dc,ba,dd int32
var bb,as,bc,f6,at,f7,f8,f9,de,df,ga,ab,dg,dh,gb,bd int32
var be,di,dj,gc,bf,bg,dk,ac,L,gd,w,bh,bi,ge,bj,au int32
var dl,bk,dm,bl,av,bm,gf,k,dn,bn,gg,do,dp,gh,bo,bp int32
var C,dq,dr,gi,gj,bq,gk,gl,ds,gm,br,bs,dt,gn,gp,bt int32
var gq,gr,du,gs,bu,bv,dv,gt,gu,dw,ad,gv,dx,x,gw,gx int32
var aw,gy,dy,gz,ae,h,dz,dA,bw,gA,gB,dB,N,bx,by,gC int32
var gD,dC,ax,gE,dD,dE,bz,bA,gF,gG,gH,gI,gJ,af,O,dF int32
var dG,bB,gK,gL,ay,d,bC,bD,bE,gM,gN,dH,P,bF,bG,gO int32
var gP,dI,az,gQ,dJ,dK,bH,bI,gR,gS,gT,gU,dL,Q,bJ,bK int32
var gV,gW,dM,aA,gX,dN,dO,bL,bM,gY,gZ,g0,g1,bN,bO,g2 int32
var g3,dP,aB,g4,dQ,dR,bP,bQ,g5,g6,g7,g8,aC,f,s,l int32
var y,dS,z,bR,bS,g9,bT,aD,dT,bU,dU,bV,aE,bW,ha,j int32
var dV,bX,hb,dW,dX,hc,bY,bZ,dY,dZ,D,d0,d1,hd,he,b0 int32
var hf,hg,d2,hh,b1,b2,d3,hi,hj,b3,hk,hl,d4,hm,b4,b5 int32
var hn,ho,ag,hp,d5,A,hq,hr,aF,hs,d6,ht,ah,i,d7,d8 int32
var b6,hu,hv,d9,R,b7,b8,hw,hx,ea,aG,hy,eb,ec,b9,ca int32
var hz,hA,hB,hC,hD,ai,S,ed,ee,cb,hE,hF,aH,c,cc,hG int32
var hH,ef,T,cd,ce,hI,hJ,eg,aI,hK,eh,ei,cf,cg,hL,hM int32
var hN,hO,ej,U,ch,ci,hP,hQ,ek,aJ,hR,el,em,cj,ck,hS int32
var hT,hU,hV,cl,cm,hW,hX,en,aK,hY,eo,ep,cn,co,hZ,h0 int32
var h1,h2,eq,h3,h4,h5,h6,h7,h8,h9,B,n,cp,ia,ib,ic int32
var E,er,es,id,ie,ig,ih,et,eu,g,F,aj,V,aL,ak,cq int32
var ev,cr,ii,ew,ex,ey,ij,ik,il,im,in,io,cs,aM,ez,ct int32
var ip,eA,cu,al,eB,iq,ir,is,eC,it,iu,iv,eD,cv,eE,iw int32
var ix,iy,iz,aN,cw,iA,iB,W,iC,eF,cx,iD,iE,iF,cy,cz int32
var cA,eG,eH,eI,cB,eJ,cC,eK,iG,iH,iI,iJ,iK,iL,iM,aO int32
var eL,eM,iN,cD,cE,iO,eN,eO,eP,iP,iQ,iR,eQ,iS,eR,iT int32
var q,cF,eS,cG,iU,cH,iV,iW,eT,eU,eV,eW,eX,cI,G,iX int32
var eY,iY,eZ,e0,e1,t,aP,e2,r,e3,e4,cJ,iZ,cK,i0,i1 int32
var e5,e6,e7,e8,e9,cL,H,i2,fa,i3,i4,i5,i6,i7,i8,i9 int32
var ja,fb,fc,jb,jc,jd,fd,je,jf,fe,ff,jg,cM,cN,jh,ji int32
var jj,jk,jl,jm,jn,jo,fg,jp,jq,jr,js,I,X,fh,jt,cO int32
var cP,ju,fi,fj,am,jv,fk,fl,jw,jx,fm,jy,cQ,cR,fn,o int32
var fo,fp,fq,fr,fs,jz,jA,ft,jB,jC,jD,jE,jF,jG,fu,jH int32
var p,cS,fv,jI,cT,fw,jJ,fx,jK,fy,fz,jL,fA,cU,fB,jM int32
var jN,fC,jO,jP,fD,jQ,jR,cV int32
var fE,jS,jT,jU,jV int64
_,_,_,_=gv,hp,i8,jz
fF=m.G0
e=fF-160
m.G0=e
*_i32(a,uint32(e)+88)=47
*_i32(a,uint32(e)+84)=l1
*_i32(a,uint32(e)+80)=l0
Y=Fn9949(m,8695328,e+80)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
*_i32(a,uint32(e)+64)=Y
Fn9927(m,8,7,9252657,9565706,e- -64)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
an=0
fI=Fn11016(m,Y,an,e+112)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
switch fI+3{case 0:goto aq
default:case 3:goto ar
}
*_i32(a,uint32(e))=Y
Fn9927(m,8,3,9252653,9064500,e)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
cV=an
v:Fn38023(m,Y)
a=m.M
m.G0=e+160
return cV
a:return 0
aq: *_i32(a,uint32(e)+48)=Y
Fn9927(m,8,10,9277018,9565747,e+48)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
cV=an
goto v
ar:fK= *_i32(a,uint32(e)+112)
if fK!=0{goto as
}
at:p=e+112
cS= *_i32(a,uint32(p)+16)
if cS!=0{goto au
}
av:fz= *_i32(a,uint32(p)+20)
if fz!=0{goto aw
}
ax:cV=1
goto v
as:Z=an
cW=0
ay:fL= *_i32(a,uint32(e)+128)
fM= *_i32(a,uint32(fL+Z))
*_i32(a,uint32(e)+32)=fM
*_i32(a,uint32(e)+36)=l0
Fn9927(m,8,7,9319791,8400710,e+32)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
cX= *(*int32)(unsafe.Add(a,_consts[0]))
fO= *_i32(a,uint32(e)+128)
fP= *_i32(a,uint32(fO+Z))
fQ=m.G0
b=fQ-2304
m.G0=b
fE=0
*_i64(a,uint32(b)+216)=fE
J=0
*_u8(a,uint32(b)+212)=uint8(J)
*_i32(a,uint32(b)+208)=J
*_i32(a,uint32(b)+200)=J
*_i64(a,uint32(b)+224)=fE
*_i32(a,uint32(b)+232)=J
cY=256
K=Fn38022(m,20)
a=m.M
*_i32(a,uint32(K)+16)=J
*_i32(a,uint32(K)+8)=J
*_i32(a,uint32(K)+4)=7683
*_i32(a,uint32(K)+12)=cY
cZ=Fn38022(m,1024)
a=m.M
*_i32(a,uint32(K))=cZ
c0=cY
aQ=cZ
az:fR=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(aQ))=fR
c1=c0-1
if c1!=0{c0=c1
aQ=aQ+4
goto az
}
*_i32(a,uint32(b)+236)=K
fS=Fn37997(m,l0)
a=m.M
aR=fS+1
aS=Fn38022(m,aR)
a=m.M
if aS==0{goto w
}
if aR==0{goto w
}
base.MemoryCopy(m,aS,l0,aR)
w: *_i32(a,uint32(b)+224)=aS
aT=Fn37934(m,fP,8685424)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
if aT==0{goto aA
}
*_i32(a,uint32(b)+228)=aT
*_i32(a,uint32(b)+232)=0
fV=Fn37931(m,b+240,2048,aT)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
if fV!=0{goto aB
}
aC:fd= *_i32(a,uint32(b)+236)
je= *_i32(a,uint32(fd)+16)
if je==0{goto aD
}
jh=0
*_u8(a,uint32(b)+212)=uint8(jh)
ji= *_i32(a,uint32(cX))
Fn9891(m,fd,ji,7685,b+200)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
jk=int32(*_u8(a,uint32(b)+212))
if jk!=0{goto b
}
jl=0
*_u8(a,uint32(b)+212)=uint8(jl)
jm= *_i32(a,uint32(b)+236)
jn= *_i32(a,uint32(cX)+4)
Fn9891(m,jm,jn,7686,b+200)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
fg=1
jp=int32(*_u8(a,uint32(b)+212))
if jp!=fg{fn=fg
goto aE
}
b:jw= *_i32(a,uint32(b)+200)
*_i32(a,uint32(e+108))=jw
jx= *_i32(a,uint32(b)+204)
*_i32(a,uint32(e+104))=jx
fm= *_i32(a,uint32(b)+208)
jy=Fn37997(m,fm)
a=m.M
cQ=jy+1
cR=Fn38022(m,cQ)
a=m.M
if cR==0{goto x
}
if cQ==0{goto x
}
base.MemoryCopy(m,cR,fm,cQ)
x: *_i32(a,uint32(e+100))=cR
fn=0
aE:o=b+200
*_i32(a,uint32(o))=0
fo= *_i32(a,uint32(o)+8)
if fo!=0{goto aF
}
aG:fp= *_i32(a,uint32(o)+16)
if fp!=0{goto aH
}
aI:fq= *_i32(a,uint32(o)+20)
if fq!=0{goto aJ
}
aK:fr= *_i32(a,uint32(o)+24)
if fr!=0{goto aL
}
aM:fs= *_i32(a,uint32(o)+28)
if fs!=0{goto aN
}
aO:ft= *_i32(a,uint32(o)+36)
if ft!=0{goto aP
}
aQ:m.G0=b+2304
if fn==0{goto aR
}
aS:fu=cW+1
jH= *_i32(a,uint32(e)+112)
if uint32(fu)<uint32(jH){Z=Z+4
cW=fu
goto ay
}
goto at
aA: *_i64(a,uint32(b)+200)=1
c2=8945388
fU=Fn37997(m,c2)
a=m.M
aU=fU+1
aV=Fn38022(m,aU)
a=m.M
if aV==0{goto y
}
if aU==0{goto y
}
base.MemoryCopy(m,aV,c2,aU)
y: *_i32(a,uint32(b)+208)=aV
goto b
z:jv= *_i32(a,uint32(am)+12)
fk=jv-1
*_i32(a,uint32(am)+12)=fk
if fk==0{goto aT
}
aU:goto b
e:fh= *_i32(a,uint32(b)+208)
if fh!=0{goto aV
}
aW:jt=Fn37997(m,I)
a=m.M
cO=jt+1
cP=Fn38022(m,cO)
a=m.M
if cP==0{goto A
}
if cO==0{goto A
}
base.MemoryCopy(m,cP,I,cO)
A: *_i32(a,uint32(b)+208)=cP
Fn38023(m,I)
a=m.M
ju= *_i32(a,uint32(f)+12)
fi=ju-1
*_i32(a,uint32(f)+12)=fi
if fi==0{goto aX
}
aY:if X==0{goto b
}
am=X
goto z
aZ: *_i32(a,uint32(b)+4)=eQ
*_i32(a,uint32(b))=F
jq=Fn9949(m,9537270,b)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
*_i32(a,uint32(b)+200)=16
js= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=js
I=jq
X=g
goto e
aB:c3=b+240
c4=c3|14
c5=c3|13
a0:fX= *_i32(a,uint32(b)+232)
aa=fX+1
*_i32(a,uint32(b)+232)=aa
aW=Fn37997(m,b+240)
a=m.M
if aW==0{goto a1
}
fZ=int32(*_u8(a,uint32(b+aW+239)))
if fZ!=10{goto a2
}
if aW==1{goto c
}
jS= *_i64(a,uint32(b)+240)
jT= *_i64(a,uint32(b)+246)
if jS^8097302205795493234|(jT^4213233339914678367)==0{goto a3
}
jU= *_i64(a,uint32(b)+240)
jV= *_i64(a,uint32(b)+245)
if jU^8246195836810391404|(jV^4213233339914678367)==0{goto a4
}
f9=int32(*_u8(a,uint32(b)+240))
if f9==35{goto c
}
de=61
df=Fn37989(m,b+240,de)
a=m.M
ga=int32(*_u8(a,uint32(df)))
if ga==de{goto a5
}
ab=0
a6:if ab==0{goto a7
}
if b+240==ab{goto a8
}
*_i32(a,uint32(b)+2288)=0
dk=b+240
ac=ab-dk
L=Fn38022(m,ac+1)
a=m.M
if L!=0{goto a9
}
ba:w=L
bh=0-L
bb:bi=int32(*_u8(a,uint32(w)))
if uint32(bi-9)<5{goto B
}
if bi==32{goto B
}
if bi==0{goto bc
}
bj=Fn37997(m,w)
a=m.M
if bj<2{goto bd
}
au=w+bj-1
be:dl=int32(*_u8(a,uint32(au)))
if base.B2i32(5<=uint32(dl-9))&base.B2i32(dl!=32)!=0{goto bf
}
bk=au-1
if uint32(w)<uint32(bk){au=bk
goto be
}
bl=bk+1
C:av=bl+bh
bm=Fn38022(m,av+1)
a=m.M
if av!=0{goto bg
}
bh:gf=0
*_u8(a,uint32(bm+av))=uint8(gf)
k=bm
bi:dn=Fn37997(m,k)
a=m.M
*_i32(a,uint32(b)+2300)=dn
bn=0
*_i32(a,uint32(b)+2296)=bn
*_i32(a,uint32(b)+2292)=bn
if dn<=bn{goto bj
}
C= *_i32(a,uint32(b)+220)
if C==0{goto f
}
dq=Fn37997(m,C)
a=m.M
dr=int32(*_u8(a,uint32(k)))
if dr==47{goto i
}
if dq==0{goto i
}
gi=int32(*_u8(a,uint32(C+dq-1)))
if gi==47{goto i
}
*_i32(a,uint32(b)+180)=C
*_i32(a,uint32(b)+184)=k
gj= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+176)=gj
bq=Fn9949(m,9558020,b+176)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
*_i32(a,uint32(b)+200)=8
gl= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=gl
ds= *_i32(a,uint32(b)+208)
if ds!=0{goto bk
}
bl:gm=Fn37997(m,bq)
a=m.M
br=gm+1
bs=Fn38022(m,br)
a=m.M
if bs==0{goto D
}
if br==0{goto D
}
base.MemoryCopy(m,bs,bq,br)
D: *_i32(a,uint32(b)+208)=bs
Fn38023(m,bq)
a=m.M
E:aC=0
f=aC
s=aC
l=aC
y=aC
j:Fn38023(m,k)
a=m.M
Fn38023(m,L)
a=m.M
if f==0{goto b
}
dS=ab+1
z=dS
bR=0-dS
bm:bS=int32(*_u8(a,uint32(z)))
if uint32(bS-9)<5{goto F
}
if bS==32{goto F
}
if bS==0{goto bn
}
bT=Fn37997(m,z)
a=m.M
if bT<2{goto bo
}
aD=z+bT-1
bp:dT=int32(*_u8(a,uint32(aD)))
if base.B2i32(5<=uint32(dT-9))&base.B2i32(dT!=32)!=0{goto bq
}
bU=aD-1
if uint32(z)<uint32(bU){aD=bU
goto bp
}
bV=bU+1
G:aE=bV+bR
bW=Fn38022(m,aE+1)
a=m.M
if aE!=0{goto br
}
bs:ha=0
*_u8(a,uint32(bW+aE))=uint8(ha)
j=bW
bt:dV=Fn37997(m,j)
a=m.M
*_i32(a,uint32(b)+2300)=dV
bX=0
*_i32(a,uint32(b)+2296)=bX
*_i32(a,uint32(b)+2292)=bX
if dV<=bX{goto bu
}
dY=Fn37990(m,9239261,j)
a=m.M
if dY==0{goto bv
}
D= *_i32(a,uint32(b)+216)
if D==0{goto g
}
d0=Fn37997(m,D)
a=m.M
d1=int32(*_u8(a,uint32(j)))
if d1==47{goto k
}
if d0==0{goto k
}
hd=int32(*_u8(a,uint32(D+d0-1)))
if hd==47{goto k
}
*_i32(a,uint32(b)+148)=D
*_i32(a,uint32(b)+152)=j
he= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+144)=he
b0=Fn9949(m,9558020,b+144)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
*_i32(a,uint32(b)+200)=8
hg= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=hg
d2= *_i32(a,uint32(b)+208)
if d2!=0{goto bw
}
bx:hh=Fn37997(m,b0)
a=m.M
b1=hh+1
b2=Fn38022(m,b1)
a=m.M
if b2==0{goto H
}
if b1==0{goto H
}
base.MemoryCopy(m,b2,b0,b1)
H: *_i32(a,uint32(b)+208)=b2
Fn38023(m,b0)
a=m.M
l:Fn38023(m,j)
a=m.M
ih= *_i32(a,uint32(f)+12)
et=ih-1
*_i32(a,uint32(f)+12)=et
if et==0{goto by
}
bz:goto b
a1: *_i32(a,uint32(b)+204)=aa
*_i32(a,uint32(b)+200)=3
c6= *_i32(a,uint32(b)+208)
if c6!=0{goto bA
}
bB:c7=8950426
fY=Fn37997(m,c7)
a=m.M
aX=fY+1
aY=Fn38022(m,aX)
a=m.M
if aY==0{goto I
}
if aX==0{goto I
}
base.MemoryCopy(m,aY,c7,aX)
I: *_i32(a,uint32(b)+208)=aY
goto b
bA:Fn38023(m,c6)
a=m.M
goto bB
a2: *_i32(a,uint32(b)+204)=aa
*_i32(a,uint32(b)+200)=4
c8= *_i32(a,uint32(b)+208)
if c8!=0{goto bC
}
bD:c9=8928235
f0=Fn37997(m,c9)
a=m.M
aZ=f0+1
a0=Fn38022(m,aZ)
a=m.M
if a0==0{goto J
}
if aZ==0{goto J
}
base.MemoryCopy(m,a0,c9,aZ)
J: *_i32(a,uint32(b)+208)=a0
goto b
bC:Fn38023(m,c8)
a=m.M
goto bD
c:jb= *_i32(a,uint32(b)+228)
jc=Fn37931(m,b+240,2048,jb)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if jc!=0{goto a0
}
goto aC
bE: *_i32(a,uint32(b)+216)=at
goto c
bF: *_i32(a,uint32(b)+220)=aq
goto c
a3:u=c4
a1=0-c4
bG:a2=int32(*_u8(a,uint32(u)))
if uint32(a2-9)<5{goto K
}
if a2==32{goto K
}
if a2==0{goto bH
}
a3=Fn37997(m,u)
a=m.M
if a3<2{goto bI
}
ao=u+a3-1
bJ:da=int32(*_u8(a,uint32(ao)))
if base.B2i32(5<=uint32(da-9))&base.B2i32(da!=32)!=0{goto bK
}
a4=ao-1
if uint32(u)<uint32(a4){ao=a4
goto bJ
}
a5=a4+1
L:ap=a5+a1
a6=Fn38022(m,ap+1)
a=m.M
if ap!=0{goto bL
}
bM:f2=0
*_u8(a,uint32(a6+ap))=uint8(f2)
aq=a6
bN:f3=Fn10009(m,b+200,aq)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
if f3!=0{goto bF
}
Fn38023(m,aq)
a=m.M
goto b
bK:a5=ao+1
goto L
K:db=1
u=u+db
a1=a1-db
goto bG
bH:f1=Fn37993(m,9844351)
a=m.M
aq=f1
goto bN
bI:a5=u+a3
goto L
bL:base.MemoryCopy(m,a6,u,ap)
goto bM
a4:v=c5
a7=0-c5
bO:a8=int32(*_u8(a,uint32(v)))
if uint32(a8-9)<5{goto M
}
if a8==32{goto M
}
if a8==0{goto bP
}
a9=Fn37997(m,v)
a=m.M
if a9<2{goto bQ
}
ar=v+a9-1
bR:dc=int32(*_u8(a,uint32(ar)))
if base.B2i32(5<=uint32(dc-9))&base.B2i32(dc!=32)!=0{goto bS
}
ba=ar-1
if uint32(v)<uint32(ba){ar=ba
goto bR
}
bb=ba+1
N:as=bb+a7
bc=Fn38022(m,as+1)
a=m.M
if as!=0{goto bT
}
bU:f6=0
*_u8(a,uint32(bc+as))=uint8(f6)
at=bc
bV:f7=Fn10009(m,b+200,at)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7!=0{goto bE
}
Fn38023(m,at)
a=m.M
goto b
bS:bb=ar+1
goto N
M:dd=1
v=v+dd
a7=a7-dd
goto bO
bP:f5=Fn37993(m,9844351)
a=m.M
at=f5
goto bV
bQ:bb=v+a9
goto N
bT:base.MemoryCopy(m,bc,v,as)
goto bU
a5:ab=df
goto a6
a7: *_i32(a,uint32(b)+204)=aa
*_i32(a,uint32(b)+200)=5
dg= *_i32(a,uint32(b)+208)
if dg!=0{goto bW
}
bX:dh=9581206
gb=Fn37997(m,dh)
a=m.M
bd=gb+1
be=Fn38022(m,bd)
a=m.M
if be==0{goto O
}
if bd==0{goto O
}
base.MemoryCopy(m,be,dh,bd)
O: *_i32(a,uint32(b)+208)=be
goto b
bW:Fn38023(m,dg)
a=m.M
goto bX
a8: *_i32(a,uint32(b)+204)=aa
*_i32(a,uint32(b)+200)=5
di= *_i32(a,uint32(b)+208)
if di!=0{goto bY
}
bZ:dj=9576899
gc=Fn37997(m,dj)
a=m.M
bf=gc+1
bg=Fn38022(m,bf)
a=m.M
if bg==0{goto P
}
if bf==0{goto P
}
base.MemoryCopy(m,bg,dj,bf)
P: *_i32(a,uint32(b)+208)=bg
goto b
bY:Fn38023(m,di)
a=m.M
goto bZ
a9:if ac==0{goto Q
}
if ac==0{goto Q
}
base.MemoryCopy(m,L,dk,ac)
Q:gd=0
*_u8(a,uint32(ac+L))=uint8(gd)
goto ba
bf:bl=au+1
goto C
B:dm=1
w=w+dm
bh=bh-dm
goto bb
bc:ge=Fn37993(m,9844351)
a=m.M
k=ge
goto bi
bd:bl=w+bj
goto C
bg:base.MemoryCopy(m,bm,w,av)
goto bh
bj: *_i32(a,uint32(b)+200)=5
gg= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=gg
do= *_i32(a,uint32(b)+208)
if do!=0{goto b0
}
b1:dp=8394448
gh=Fn37997(m,dp)
a=m.M
bo=gh+1
bp=Fn38022(m,bo)
a=m.M
if bp==0{goto R
}
if bo==0{goto R
}
base.MemoryCopy(m,bp,dp,bo)
R: *_i32(a,uint32(b)+208)=bp
goto E
b0:Fn38023(m,do)
a=m.M
goto b1
f:dv=0
gt=Fn10010(m,b+200,k,b+2300,b+2296,b+2292,dv)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if gt==0{goto b2
}
ad= *_i32(a,uint32(b)+2296)
gv=base.B2i32(0<ad)
if 0<ad{goto b3
}
dx=2
b4:x= *_i32(a,uint32(b)+2300)
gw=int32(*_u8(a,uint32(k+x-1)))
gx= *_i32(a,uint32(b)+2292)
aw= *_i32(a,uint32(b)+220)
if aw!=0{goto b5
}
gL=0
ay=Fn38022(m,20)
a=m.M
*_u8(a,uint32(ay)+16)=uint8(gL)
*_i64(a,uint32(ay)+8)=4294967296
*_i64(a,uint32(ay))=0
d=ay
S:if gw==47{goto b6
}
bC=dx
b7:if 0<ad{goto b8
}
bD=0
b9:if 0<ad{goto ca
}
bE=0
cb:gM=int32(*_u8(a,uint32(k)))
if gM!=46{goto T
}
gN=int32(*_u8(a,uint32(k)+1))
if gN!=47{goto T
}
dH= *_i32(a,uint32(b)+224)
P=Fn37997(m,dH)
a=m.M
bF= *_i32(a,uint32(d)+4)
if bF==0{goto m
}
bG= *_i32(a,uint32(d))
if bG==0{goto m
}
if uint32(bF-1)<uint32(P+bG){goto m
}
gO= *_i32(a,uint32(d)+8)
bH=gO
bI=bG
U:if P!=0{goto cc
}
cd:gR= *_i32(a,uint32(d)+8)
gS= *_i32(a,uint32(d))
gT=0
*_u8(a,uint32(gR+gS+P))=uint8(gT)
gU= *_i32(a,uint32(d))
*_i32(a,uint32(d))=gU+P
dL=1
Q=x-dL
bJ= *_i32(a,uint32(d)+4)
if bJ==0{goto n
}
bK= *_i32(a,uint32(d))
if bK==0{goto n
}
if uint32(bJ-1)<uint32(Q+bK){goto n
}
gV= *_i32(a,uint32(d)+8)
bL=gV
bM=bK
V:if Q!=0{goto ce
}
cf:gY= *_i32(a,uint32(d)+8)
gZ= *_i32(a,uint32(d))
g0=0
*_u8(a,uint32(gY+gZ+Q))=uint8(g0)
g1= *_i32(a,uint32(d))
*_i32(a,uint32(d))=g1+Q
f=d
s=bC
l=bE
y=bD
goto j
i:dt=Fn37997(m,C)
a=m.M
if dr!=47{goto f
}
if dt==0{goto f
}
gn=int32(*_u8(a,uint32(C+dt-1)))
if gn!=47{goto f
}
*_i32(a,uint32(b)+164)=C
*_i32(a,uint32(b)+168)=k
gp= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+160)=gp
bt=Fn9949(m,9557937,b+160)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
*_i32(a,uint32(b)+200)=7
gr= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=gr
du= *_i32(a,uint32(b)+208)
if du!=0{goto cg
}
ch:gs=Fn37997(m,bt)
a=m.M
bu=gs+1
bv=Fn38022(m,bu)
a=m.M
if bv==0{goto W
}
if bu==0{goto W
}
base.MemoryCopy(m,bv,bt,bu)
W: *_i32(a,uint32(b)+208)=bv
Fn38023(m,bt)
a=m.M
goto E
bk:Fn38023(m,ds)
a=m.M
goto bl
cg:Fn38023(m,du)
a=m.M
goto ch
b2:dw=0
f=dv
s=2
l=dw
y=dw
goto j
b3:dx=3
goto b4
b5:gy=int32(*_u8(a,uint32(aw)))
if gy==46{goto ci
}
gJ=0
af=Fn37997(m,aw)
a=m.M
O=Fn38022(m,20)
a=m.M
*_u8(a,uint32(O)+16)=uint8(gJ)
dF=1
*_i32(a,uint32(O)+12)=dF
dG=af+dF
*_i32(a,uint32(O)+4)=dG
*_i32(a,uint32(O))=af
bB=Fn38022(m,dG)
a=m.M
*_i32(a,uint32(O)+8)=bB
if af!=0{goto cj
}
ck:gK=0
*_u8(a,uint32(af+bB))=uint8(gK)
d=O
goto S
ci:dy= *_i32(a,uint32(b)+224)
gz=0
ae=Fn37997(m,dy)
a=m.M
h=Fn38022(m,20)
a=m.M
*_u8(a,uint32(h)+16)=uint8(gz)
dz=1
*_i32(a,uint32(h)+12)=dz
dA=ae+dz
*_i32(a,uint32(h)+4)=dA
*_i32(a,uint32(h))=ae
bw=Fn38022(m,dA)
a=m.M
*_i32(a,uint32(h)+8)=bw
if ae!=0{goto cl
}
cm:gA=0
*_u8(a,uint32(ae+bw))=uint8(gA)
gB= *_i32(a,uint32(b)+220)
dB=gB+1
N=Fn37997(m,dB)
a=m.M
bx= *_i32(a,uint32(h)+4)
if bx==0{goto o
}
by= *_i32(a,uint32(h))
if by==0{goto o
}
if uint32(bx-1)<uint32(N+by){goto o
}
gC= *_i32(a,uint32(h)+8)
bz=gC
bA=by
X:if N!=0{goto cn
}
co:gF= *_i32(a,uint32(h)+8)
gG= *_i32(a,uint32(h))
gH=0
*_u8(a,uint32(gF+gG+N))=uint8(gH)
gI= *_i32(a,uint32(h))
*_i32(a,uint32(h))=gI+N
d=h
goto S
cl:base.MemoryCopy(m,bw,dy,ae)
goto cm
o:gD= *_i32(a,uint32(h)+8)
dC=N+1024
ax=Fn38025(m,gD,bx+dC)
a=m.M
*_i32(a,uint32(h)+8)=ax
gE= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=gE+dC
dD= *_i32(a,uint32(h))
if dD!=0{bz=ax
bA=dD
goto X
}
dE=0
*_u8(a,uint32(ax))=uint8(dE)
bz=ax
bA=dE
goto X
cn:base.MemoryCopy(m,bz+bA,dB,N)
goto co
cj:base.MemoryCopy(m,bB,aw,af)
goto ck
b6:bC=1
goto b7
b8:bD=gx
goto b9
ca:bE=ad
goto cb
T:bN= *_i32(a,uint32(d)+4)
if bN==0{goto p
}
bO= *_i32(a,uint32(d))
if bO==0{goto p
}
if uint32(bN-1)<uint32(x+bO){goto p
}
g2= *_i32(a,uint32(d)+8)
bP=g2
bQ=bO
Y:if x!=0{goto cp
}
cq:g5= *_i32(a,uint32(d)+8)
g6= *_i32(a,uint32(d))
g7=0
*_u8(a,uint32(g5+g6+x))=uint8(g7)
g8= *_i32(a,uint32(d))
*_i32(a,uint32(d))=g8+x
f=d
s=bC
l=bE
y=bD
goto j
m:gP= *_i32(a,uint32(d)+8)
dI=P+1024
az=Fn38025(m,gP,bF+dI)
a=m.M
*_i32(a,uint32(d)+8)=az
gQ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=gQ+dI
dJ= *_i32(a,uint32(d))
if dJ!=0{bH=az
bI=dJ
goto U
}
dK=0
*_u8(a,uint32(az))=uint8(dK)
bH=az
bI=dK
goto U
cc:base.MemoryCopy(m,bH+bI,dH,P)
goto cd
n:gW= *_i32(a,uint32(d)+8)
dM=Q+1024
aA=Fn38025(m,gW,bJ+dM)
a=m.M
*_i32(a,uint32(d)+8)=aA
gX= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=gX+dM
dN= *_i32(a,uint32(d))
if dN!=0{bL=aA
bM=dN
goto V
}
dO=0
*_u8(a,uint32(aA))=uint8(dO)
bL=aA
bM=dO
goto V
ce:base.MemoryCopy(m,bL+bM,k+dL,Q)
goto cf
p:g3= *_i32(a,uint32(d)+8)
dP=x+1024
aB=Fn38025(m,g3,bN+dP)
a=m.M
*_i32(a,uint32(d)+8)=aB
g4= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=g4+dP
dQ= *_i32(a,uint32(d))
if dQ!=0{bP=aB
bQ=dQ
goto Y
}
dR=0
*_u8(a,uint32(aB))=uint8(dR)
bP=aB
bQ=dR
goto Y
cp:base.MemoryCopy(m,bP+bQ,k,x)
goto cq
bq:bV=aD+1
goto G
F:dU=1
z=z+dU
bR=bR-dU
goto bm
bn:g9=Fn37993(m,9844351)
a=m.M
j=g9
goto bt
bo:bV=z+bT
goto G
br:base.MemoryCopy(m,bW,z,aE)
goto bs
Z:ja= *_i32(a,uint32(g)+12)
fb=ja-1
*_i32(a,uint32(g)+12)=fb
if fb==0{goto cr
}
cs:goto c
ct:e1=1
t=Fn38024(m,e1,16)
a=m.M
*_i32(a,uint32(t)+4)=e1
*_i32(a,uint32(t))=s
if s&15==3{goto cu
}
e2=0
cv: *_i32(a,uint32(t)+12)=e2
*_i32(a,uint32(t)+8)=f
if s==3{goto cw
}
i3= *_i32(a,uint32(t))
*_i32(a,uint32(t))=i3|V
if g==0{goto aa
}
i4= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=i4+1
*_i32(a,uint32(t)+12)=g
aa:i5= *_i32(a,uint32(b)+236)
i6= *_i32(a,uint32(f)+8)
i7= *_i32(a,uint32(f))
i8=Fn9887(m,i5,i6,i7,t)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
if g==0{goto c
}
goto Z
ab:eS=cF+1
cG= *_i32(a,uint32(q))
if uint32(eS)<=uint32(cG){goto cx
}
if cG!=0{goto cy
}
cH=32
cz: *_i32(a,uint32(q))=cH
iV= *_i32(a,uint32(q)+12)
iW= *_i32(a,uint32(q)+8)
eT=Fn38025(m,iV,iW*cH)
a=m.M
*_i32(a,uint32(q)+12)=eT
eU= *_i32(a,uint32(q)+4)
eV=eU
eW=eU+1
eX=eT
cA: *_i32(a,uint32(q)+4)=eW
cI= *_i32(a,uint32(q)+8)
G=eX+cI*eV
if cI!=0{goto cB
}
cC: *_i32(a,uint32(G)+8)=V
*_i32(a,uint32(G)+4)=y
*_i32(a,uint32(G))=l
if g!=0{goto cD
}
eY=0
cE: *_i32(a,uint32(G)+20)=aj
*_i32(a,uint32(G)+16)=F
*_i32(a,uint32(G)+12)=eY
iY= *_i32(a,uint32(f)+12)
eZ=iY-1
*_i32(a,uint32(f)+12)=eZ
if eZ==0{goto cF
}
cG:if g!=0{goto Z
}
goto c
ac:eP= *_i32(a,uint32(W)+4)
if l<=eP{goto cH
}
eQ= *_i32(a,uint32(W)+20)
if F<=eQ{goto aZ
}
iS= *_i32(a,uint32(b)+2288)
eR= *_i32(a,uint32(iS)+12)
iT= *_i32(a,uint32(eR)+4)
q=eR
cF=iT
goto ab
ad:eM= *_i32(a,uint32(b)+208)
if eM!=0{goto cI
}
cJ:iN=Fn37997(m,aO)
a=m.M
cD=iN+1
cE=Fn38022(m,cD)
a=m.M
if cE==0{goto ae
}
if cD==0{goto ae
}
base.MemoryCopy(m,cE,aO,cD)
ae: *_i32(a,uint32(b)+208)=cE
Fn38023(m,aO)
a=m.M
iO= *_i32(a,uint32(f)+12)
eN=iO-1
*_i32(a,uint32(f)+12)=eN
if eN==0{goto cK
}
cL:am=eL
goto z
h:aL= *_i32(a,uint32(b)+236)
ak= *_i32(a,uint32(f)+8)
cq= *_i32(a,uint32(f))
if ak!=0{goto cM
}
im= *_i32(a,uint32(aL))
in= *_i32(a,uint32(aL)+12)
io=base.I32_rem_u_s(int32(-1237862857),in)
cs=0
aM=0
ez=im+io<<2
cN:ct=0
ip= *_i32(a,uint32(ez))
eA= *_i32(a,uint32(ip))
if eA==ct{cv=ct
goto af
}
cu=eA
cO:al= *_i32(a,uint32(cu))
eB= *_i32(a,uint32(al)+12)
if ak==0{goto cP
}
if eB==1{goto d
}
ir= *_i32(a,uint32(al)+8)
if cs!=ir{goto d
}
is=int32(*_u8(a,uint32(aM)))
eC= *_i32(a,uint32(al)+4)
it=int32(*_u8(a,uint32(eC)))
if is!=it{goto d
}
iu=Fn37983(m,aM,eC,cs)
a=m.M
if iu!=0{goto d
}
cQ:iv= *_i32(a,uint32(al))
*_i32(a,uint32(b+2288))=iv
cv=1
af:if cv==0{goto ct
}
eE= *_i32(a,uint32(b)+2288)
iw= *_i32(a,uint32(eE))
if iw!=3{goto cR
}
aN= *_i32(a,uint32(eE)+12)
cw= *_i32(a,uint32(aN)+4)
if cw!=0{goto cS
}
W=0
cT:if dY==0{q=aN
cF=cw
goto ab
}
iC=int32(*_u8(a,uint32(W)+8))
if iC&16!=0{goto ac
}
eF= *_i32(a,uint32(W)+12)
cx= *_i32(a,uint32(eF))
iD= *_i32(a,uint32(g))
if cx==iD{goto cU
}
eK=1
cV:if eK==0{goto ac
}
iG= *_i32(a,uint32(g)+8)
iH= *_i32(a,uint32(W)+12)
iI= *_i32(a,uint32(iH)+8)
iJ= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+40)=iJ
*_i32(a,uint32(b)+36)=iI
*_i32(a,uint32(b)+32)=iG
iK=Fn9949(m,9521161,b+32)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
*_i32(a,uint32(b)+200)=16
iM= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=iM
aO=iK
eL=g
goto ad
bu: *_i32(a,uint32(b)+200)=5
hb= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=hb
dW= *_i32(a,uint32(b)+208)
if dW!=0{goto cW
}
cX:dX=8394428
hc=Fn37997(m,dX)
a=m.M
bY=hc+1
bZ=Fn38022(m,bY)
a=m.M
if bZ==0{goto ag
}
if bY==0{goto ag
}
base.MemoryCopy(m,bZ,dX,bY)
ag: *_i32(a,uint32(b)+208)=bZ
goto l
cW:Fn38023(m,dW)
a=m.M
goto cX
bv:Fn38023(m,j)
a=m.M
dZ= -1
g=0
F=dZ
aj=dZ
V=16
goto h
g:hn=Fn10010(m,b+200,j,b+2300,b+2296,b+2292,1)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if hn==0{goto l
}
ag= *_i32(a,uint32(b)+2296)
hp=base.B2i32(0<ag)
if 0<ag{goto cY
}
d5=2
cZ:A= *_i32(a,uint32(b)+2300)
hq=int32(*_u8(a,uint32(j+A-1)))
hr= *_i32(a,uint32(b)+2292)
aF= *_i32(a,uint32(b)+216)
if aF!=0{goto c0
}
hF=0
aH=Fn38022(m,20)
a=m.M
*_u8(a,uint32(aH)+16)=uint8(hF)
*_i64(a,uint32(aH)+8)=4294967296
*_i64(a,uint32(aH))=0
c=aH
ah:if hq==47{goto c1
}
cc=d5
c2:hG=int32(*_u8(a,uint32(j)))
if hG!=46{goto ai
}
hH=int32(*_u8(a,uint32(j)+1))
if hH!=47{goto ai
}
ef= *_i32(a,uint32(b)+224)
T=Fn37997(m,ef)
a=m.M
cd= *_i32(a,uint32(c)+4)
if cd==0{goto q
}
ce= *_i32(a,uint32(c))
if ce==0{goto q
}
if uint32(cd-1)<uint32(T+ce){goto q
}
hI= *_i32(a,uint32(c)+8)
cf=hI
cg=ce
aj:if T!=0{goto c3
}
c4:hL= *_i32(a,uint32(c)+8)
hM= *_i32(a,uint32(c))
hN=0
*_u8(a,uint32(hL+hM+T))=uint8(hN)
hO= *_i32(a,uint32(c))
*_i32(a,uint32(c))=hO+T
ej=1
U=A-ej
ch= *_i32(a,uint32(c)+4)
if ch==0{goto r
}
ci= *_i32(a,uint32(c))
if ci==0{goto r
}
if uint32(ch-1)<uint32(U+ci){goto r
}
hP= *_i32(a,uint32(c)+8)
cj=hP
ck=ci
ak:if U!=0{goto c5
}
c6:hS= *_i32(a,uint32(c)+8)
hT= *_i32(a,uint32(c))
hU=0
*_u8(a,uint32(hS+hT+U))=uint8(hU)
hV= *_i32(a,uint32(c))
*_i32(a,uint32(c))=hV+U
c7:Fn38023(m,j)
a=m.M
if s!=cc{goto c8
}
if 0<ag{goto c9
}
B=0
da:if 0<ag{goto db
}
n=0
dc:cp=0
if s!=3{g=c
F=n
aj=B
V=cp
goto h
}
if l==1073741824{E=B
goto s
}
if y!=1073741824{E=B
goto s
}
if n==B{E=B
goto s
}
if B!=1073741824{goto dd
}
E=n-l+1073741824
s:if n==E{goto de
}
er=y-l
es=E-n
if er==es{g=c
F=n
aj=E
V=cp
goto h
}
*_i32(a,uint32(b+84))=es
*_i32(a,uint32(b+80))=E
*_i32(a,uint32(b)+76)=n
*_i32(a,uint32(b)+72)=er
*_i32(a,uint32(b)+68)=y
*_i32(a,uint32(b)+64)=l
id=Fn9949(m,9537471,b- -64)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
*_i32(a,uint32(b)+200)=16
ig= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=ig
I=id
X=c
goto e
k:d3=Fn37997(m,D)
a=m.M
if d1!=47{goto g
}
if d3==0{goto g
}
hi=int32(*_u8(a,uint32(D+d3-1)))
if hi!=47{goto g
}
*_i32(a,uint32(b)+132)=D
*_i32(a,uint32(b)+136)=j
hj= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+128)=hj
b3=Fn9949(m,9557937,b+128)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
*_i32(a,uint32(b)+200)=7
hl= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=hl
d4= *_i32(a,uint32(b)+208)
if d4!=0{goto df
}
dg:hm=Fn37997(m,b3)
a=m.M
b4=hm+1
b5=Fn38022(m,b4)
a=m.M
if b5==0{goto al
}
if b4==0{goto al
}
base.MemoryCopy(m,b5,b3,b4)
al: *_i32(a,uint32(b)+208)=b5
Fn38023(m,b3)
a=m.M
goto l
bw:Fn38023(m,d2)
a=m.M
goto bx
df:Fn38023(m,d4)
a=m.M
goto dg
cY:d5=3
goto cZ
c0:hs=int32(*_u8(a,uint32(aF)))
if hs==46{goto dh
}
hD=0
ai=Fn37997(m,aF)
a=m.M
S=Fn38022(m,20)
a=m.M
*_u8(a,uint32(S)+16)=uint8(hD)
ed=1
*_i32(a,uint32(S)+12)=ed
ee=ai+ed
*_i32(a,uint32(S)+4)=ee
*_i32(a,uint32(S))=ai
cb=Fn38022(m,ee)
a=m.M
*_i32(a,uint32(S)+8)=cb
if ai!=0{goto di
}
dj:hE=0
*_u8(a,uint32(ai+cb))=uint8(hE)
c=S
goto ah
dh:d6= *_i32(a,uint32(b)+224)
ht=0
ah=Fn37997(m,d6)
a=m.M
i=Fn38022(m,20)
a=m.M
*_u8(a,uint32(i)+16)=uint8(ht)
d7=1
*_i32(a,uint32(i)+12)=d7
d8=ah+d7
*_i32(a,uint32(i)+4)=d8
*_i32(a,uint32(i))=ah
b6=Fn38022(m,d8)
a=m.M
*_i32(a,uint32(i)+8)=b6
if ah!=0{goto dk
}
dl:hu=0
*_u8(a,uint32(ah+b6))=uint8(hu)
hv= *_i32(a,uint32(b)+216)
d9=hv+1
R=Fn37997(m,d9)
a=m.M
b7= *_i32(a,uint32(i)+4)
if b7==0{goto t
}
b8= *_i32(a,uint32(i))
if b8==0{goto t
}
if uint32(b7-1)<uint32(R+b8){goto t
}
hw= *_i32(a,uint32(i)+8)
b9=hw
ca=b8
am:if R!=0{goto dm
}
dn:hz= *_i32(a,uint32(i)+8)
hA= *_i32(a,uint32(i))
hB=0
*_u8(a,uint32(hz+hA+R))=uint8(hB)
hC= *_i32(a,uint32(i))
*_i32(a,uint32(i))=hC+R
c=i
goto ah
dk:base.MemoryCopy(m,b6,d6,ah)
goto dl
t:hx= *_i32(a,uint32(i)+8)
ea=R+1024
aG=Fn38025(m,hx,b7+ea)
a=m.M
*_i32(a,uint32(i)+8)=aG
hy= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=hy+ea
eb= *_i32(a,uint32(i))
if eb!=0{b9=aG
ca=eb
goto am
}
ec=0
*_u8(a,uint32(aG))=uint8(ec)
b9=aG
ca=ec
goto am
dm:base.MemoryCopy(m,b9+ca,d9,R)
goto dn
di:base.MemoryCopy(m,cb,aF,ai)
goto dj
c1:cc=1
goto c2
ai:cl= *_i32(a,uint32(c)+4)
if cl==0{goto u
}
cm= *_i32(a,uint32(c))
if cm==0{goto u
}
if uint32(cl-1)<uint32(A+cm){goto u
}
hW= *_i32(a,uint32(c)+8)
cn=hW
co=cm
an:if A!=0{goto do
}
dp:hZ= *_i32(a,uint32(c)+8)
h0= *_i32(a,uint32(c))
h1=0
*_u8(a,uint32(hZ+h0+A))=uint8(h1)
h2= *_i32(a,uint32(c))
*_i32(a,uint32(c))=h2+A
goto c7
q:hJ= *_i32(a,uint32(c)+8)
eg=T+1024
aI=Fn38025(m,hJ,cd+eg)
a=m.M
*_i32(a,uint32(c)+8)=aI
hK= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=hK+eg
eh= *_i32(a,uint32(c))
if eh!=0{cf=aI
cg=eh
goto aj
}
ei=0
*_u8(a,uint32(aI))=uint8(ei)
cf=aI
cg=ei
goto aj
c3:base.MemoryCopy(m,cf+cg,ef,T)
goto c4
r:hQ= *_i32(a,uint32(c)+8)
ek=U+1024
aJ=Fn38025(m,hQ,ch+ek)
a=m.M
*_i32(a,uint32(c)+8)=aJ
hR= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=hR+ek
el= *_i32(a,uint32(c))
if el!=0{cj=aJ
ck=el
goto ak
}
em=0
*_u8(a,uint32(aJ))=uint8(em)
cj=aJ
ck=em
goto ak
c5:base.MemoryCopy(m,cj+ck,j+ej,U)
goto c6
u:hX= *_i32(a,uint32(c)+8)
en=A+1024
aK=Fn38025(m,hX,cl+en)
a=m.M
*_i32(a,uint32(c)+8)=aK
hY= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=hY+en
eo= *_i32(a,uint32(c))
if eo!=0{cn=aK
co=eo
goto an
}
ep=0
*_u8(a,uint32(aK))=uint8(ep)
cn=aK
co=ep
goto an
do:base.MemoryCopy(m,cn+co,j,A)
goto dp
c8:eq=2
h3= *_i32(a,uint32(s<<(uint(eq)%32))+uint32(_consts[3]))
h4= *_i32(a,uint32(f)+8)
h5= *_i32(a,uint32(c)+8)
h6= *_i32(a,uint32(cc<<(uint(eq)%32))+uint32(_consts[3]))
*_i32(a,uint32(b)+124)=h6
*_i32(a,uint32(b)+120)=h5
*_i32(a,uint32(b)+116)=h3
*_i32(a,uint32(b)+112)=h4
h7=Fn9949(m,9521458,b+112)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
*_i32(a,uint32(b)+200)=9
h9= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=h9
aO=h7
eL=c
goto ad
c9:B=hr
goto da
db:n=ag
goto dc
dd: *_i32(a,uint32(b)+100)=B
*_i32(a,uint32(b)+96)=n
ia=Fn9949(m,9576612,b+96)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
*_i32(a,uint32(b)+200)=16
ic= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=ic
I=ia
X=c
goto e
de:g=c
F=n
aj=n
V=cp
goto h
by:eu= *_i32(a,uint32(f)+8)
if eu!=0{goto dq
}
dr:Fn38023(m,f)
a=m.M
goto bz
dq:Fn38023(m,eu)
a=m.M
goto dr
cM:if cq==0{goto ds
}
ev=5381
cr=ak
dt:ii=int32(*_i8(a,uint32(cr)))
ew=ii^ev*33
ex=cr+1
if uint32(ex)<uint32(ak+cq){ev=ew
cr=ex
goto dt
}
ey=ew
du:ij= *_i32(a,uint32(aL))
ik= *_i32(a,uint32(aL)+12)
il=base.I32_rem_u_s(ey,ik)
cs=cq
aM=ak
ez=ij+il<<2
goto cN
ds:ey=5381
goto du
dv:cv=ct
goto af
d:eD= *_i32(a,uint32(cu)+8)
if eD!=0{cu=eD
goto cO
}
goto dv
cP:if eB==0{goto d
}
iq= *_i32(a,uint32(al)+4)
if iq==aM{goto cQ
}
goto d
cR: *_i32(a,uint32(b)+48)=f
ix=Fn9949(m,8779843,b+48)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
*_i32(a,uint32(b)+200)=19
iz= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=iz
I=ix
X=g
goto e
cS:iA= *_i32(a,uint32(aN)+12)
iB= *_i32(a,uint32(aN)+8)
W=iA+iB*(cw-1)
goto cT
cU:iE= *_i32(a,uint32(eF)+8)
iF= *_i32(a,uint32(g)+8)
cy=0
if cx==cy{cC=cy
goto ao
}
cz=iE
cA=iF
eG=cx
dw:eH=int32(*_u8(a,uint32(cz)))
eI=int32(*_u8(a,uint32(cA)))
if eH==eI{goto dx
}
cC=eH-eI
ao:eK=cC
goto cV
dx:cB=1
eJ=eG-cB
if eJ!=0{cz=cz+cB
cA=cA+cB
eG=eJ
goto dw
}
cC=cy
goto ao
cI:Fn38023(m,eM)
a=m.M
goto cJ
cK:eO= *_i32(a,uint32(f)+8)
if eO!=0{goto dy
}
dz:Fn38023(m,f)
a=m.M
goto cL
dy:Fn38023(m,eO)
a=m.M
goto dz
cH: *_i32(a,uint32(b)+20)=eP
*_i32(a,uint32(b)+16)=l
iP=Fn9949(m,9537355,b+16)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
*_i32(a,uint32(b)+200)=16
iR= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=iR
I=iP
X=g
goto e
cx:iU= *_i32(a,uint32(q)+12)
eV=cF
eW=eS
eX=iU
goto cA
cy:cH=int32(uint32(cG*3)>>1)
goto cz
cB:base.MemoryFill(m,G,int32(0),cI)
goto cC
cD:iX=Fn9955(m,g)
a=m.M
eY=iX
goto cE
cF:e0= *_i32(a,uint32(f)+8)
if e0!=0{goto dA
}
dB:Fn38023(m,f)
a=m.M
goto cG
dA:Fn38023(m,e0)
a=m.M
goto dB
cu:aP=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aP)+16)=7684
*_i64(a,uint32(aP))=0
*_i64(a,uint32(aP)+8)=24
e2=aP
goto cv
cw:r= *_i32(a,uint32(t)+12)
e3= *_i32(a,uint32(r)+4)
e4=e3+1
cJ= *_i32(a,uint32(r))
if uint32(e4)<=uint32(cJ){goto dC
}
if cJ!=0{goto dD
}
cK=32
dE: *_i32(a,uint32(r))=cK
i0= *_i32(a,uint32(r)+12)
i1= *_i32(a,uint32(r)+8)
e5=Fn38025(m,i0,i1*cK)
a=m.M
*_i32(a,uint32(r)+12)=e5
e6= *_i32(a,uint32(r)+4)
e7=e6
e8=e6+1
e9=e5
dF: *_i32(a,uint32(r)+4)=e8
cL= *_i32(a,uint32(r)+8)
H=e9+cL*e7
if cL!=0{goto dG
}
dH: *_i32(a,uint32(H)+8)=V
*_i32(a,uint32(H)+4)=y
*_i32(a,uint32(H))=l
if g!=0{goto dI
}
fa=0
dJ: *_i32(a,uint32(H)+20)=aj
*_i32(a,uint32(H)+16)=F
*_i32(a,uint32(H)+12)=fa
goto aa
dC:iZ= *_i32(a,uint32(r)+12)
e7=e3
e8=e4
e9=iZ
goto dF
dD:cK=int32(uint32(cJ*3)>>1)
goto dE
dG:base.MemoryFill(m,H,int32(0),cL)
goto dH
dI:i2=Fn9955(m,g)
a=m.M
fa=i2
goto dJ
cr:fc= *_i32(a,uint32(g)+8)
if fc!=0{goto dK
}
dL:Fn38023(m,g)
a=m.M
goto cs
dK:Fn38023(m,fc)
a=m.M
goto dL
aD: *_i32(a,uint32(b)+200)=2
jf= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+204)=jf
fe= *_i32(a,uint32(b)+208)
if fe!=0{goto dM
}
dN:ff=8576331
jg=Fn37997(m,ff)
a=m.M
cM=jg+1
cN=Fn38022(m,cM)
a=m.M
if cN==0{goto ap
}
if cM==0{goto ap
}
base.MemoryCopy(m,cN,ff,cM)
ap: *_i32(a,uint32(b)+208)=cN
goto b
dM:Fn38023(m,fe)
a=m.M
goto dN
aV:Fn38023(m,fh)
a=m.M
goto aW
aX:fj= *_i32(a,uint32(f)+8)
if fj!=0{goto dO
}
dP:Fn38023(m,f)
a=m.M
goto aY
dO:Fn38023(m,fj)
a=m.M
goto dP
aT:fl= *_i32(a,uint32(am)+8)
if fl!=0{goto dQ
}
dR:Fn38023(m,am)
a=m.M
goto aU
dQ:Fn38023(m,fl)
a=m.M
goto dR
aF:Fn38023(m,fo)
a=m.M
goto aG
aH:Fn38023(m,fp)
a=m.M
*_i32(a,uint32(o)+16)=0
goto aI
aJ:Fn38023(m,fq)
a=m.M
*_i32(a,uint32(o)+20)=0
goto aK
aL:Fn38023(m,fr)
a=m.M
*_i32(a,uint32(o)+24)=0
goto aM
aN:jz=Fn37923(m,fs)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
*_i32(a,uint32(o)+28)=0
goto aO
aP:Fn9893(m,ft)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
goto aQ
aR:jC= *_i32(a,uint32(e)+128)
jD= *_i32(a,uint32(jC+Z))
*_i32(a,uint32(e)+16)=jD
jE= *_i32(a,uint32(e)+104)
*_i32(a,uint32(e)+20)=jE
jF= *_i32(a,uint32(e)+100)
*_i32(a,uint32(e)+24)=jF
Fn9927(m,8,3,9303053,8631276,e+16)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
goto aS
au:fv= *_i32(a,uint32(p))
if fv!=0{goto dS
}
fy=cS
dT:Fn38023(m,fy)
a=m.M
*_i32(a,uint32(p)+16)=0
goto av
dS:jI= *_i32(a,uint32(p)+8)
cT=cS+jI<<2
fw=fv
dU:jJ= *_i32(a,uint32(cT))
Fn38023(m,jJ)
a=m.M
fx=fw-1
if fx!=0{cT=cT+4
fw=fx
goto dU
}
jK= *_i32(a,uint32(p)+16)
fy=jK
goto dT
aw:jL= *_i32(a,uint32(p))
if jL!=0{goto dV
}
fD=fz
dW:Fn38023(m,fD)
a=m.M
*_i32(a,uint32(p)+20)=0
goto ax
dV:fA=0
cU=fA
fB=fA
dX:jM= *_i32(a,uint32(p)+20)
jN= *_i32(a,uint32(jM+cU))
Fn38023(m,jN)
a=m.M
fC=fB+1
jO= *_i32(a,uint32(p))
if uint32(fC)<uint32(jO){cU=cU+4
fB=fC
goto dX
}
jP= *_i32(a,uint32(p)+20)
fD=jP
goto dW
}
func Fn10906(m*base.Module){a:=m.M
var s,bX,aF,b,aG,q,d,e,f,h,i,j,k,r,aH,bY int32
var bZ,b0,ad,b1,b2,b3,b4,b5,b6,b7,b8,aI,aJ,aK,ae,af int32
var b9,ca,aL,aM,aN,F,P,cb,cc,cd,ce,cf,cg,aO,aP,aQ int32
var v,Q,R,ch,ci,cj,ck,cl,aR,aS,aT,aU,w,G,H,I int32
var cm,cn,co,cp,cq,cr,aV,cs,ct,cu,cv,cw,aW,aX,aY,l int32
var n,o,p,S,x,cx,cy,cz,cA,cB,cC,ag,cD,cE,aZ,cF int32
var a0,cG,cH,a1,a2,a3,ah,ai,aj,ak,al,am,a4,cI,cJ,a5 int32
var J,a6,a7,a8,cK,cL,a9,cM,cN,ba,y,cO,cP,bb,cQ,cR int32
var cS,cT,bc,cU,cV,bd,an,cW,t,T,be,cX,ao,cY,U,cZ int32
var c0,V,bf,ap,c1,aq,bg,ar,as,c2,c3,bh,c4,c5,bi,c6 int32
var c7,c8,bj,bk,c9,da,bl,bm,bn,bo,bp,db,dc,bq,br,bs int32
var bt,at,dd,de,df,bu,bv,bw,bx,z,K,L,N,O,W,dg int32
var dh,by,di,dj,bz,dk,bA,dl,bB,dm,dn,do,bC,bD,bE,u int32
var A,B,C,D,E,X,dp,bF,dq,dr,ds,bG,dt,du,dv,bH int32
var dw,dx,dy,bI,Y,dz,bJ,Z,dA,dB,au,dC,dD,bK,bL,aa int32
var bM,dE,dF,dG,bN,dH,dI,av,aw,bO,dJ,dK,dL,dM,dN,bP int32
var bQ,g,bR,ab,ax,ay,az,aA,aB,aC,ac,bS,dO,dP,dQ,dR int32
var dS,dT,dU,c,dV,bT,bU,aD,bV,bW,dW,aE,dX,dY,dZ,d0 int32
var d1,d2,d3,d4,d5,d6 int32
var d7 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=bY,b7,cf,cv,cG,cM,cQ,cU,c7,de,dn,dz,dM,dT
s=0
bX=m.G0
aF=bX-1632
m.G0=aF
b=aF
aG= -1
q=s
d=s
e=s
f=s
h=s
i=s
j=s
k=s
r=s
l:switch aG-1{case 0:g=b
bR=q
ab=d
ax=e
ay=f
az=h
aA=i
aB=j
aC=k
ac=r
goto m
case 1:bE=q
u=e
A=f
B=h
C=i
D=j
E=k
X=r
goto n
case 2:bx=q
z=f
K=h
L=i
N=j
O=k
W=r
goto o
case 3:a3=q
ah=f
ai=h
aj=i
ak=j
al=k
am=r
goto p
case 4:aY=q
l=h
n=i
o=j
p=k
S=r
goto q
case 5:aU=q
w=i
G=j
H=k
I=r
goto r
case 6:aQ=q
v=j
Q=k
R=r
goto s
case 7:aN=q
F=k
P=r
goto t
case 8:aK=q
ae=k
af=r
goto u
default:}
aH=0
*(*int32)(unsafe.Add(a,_consts[4]))=aH
*(*int32)(unsafe.Add(a,_consts[5]))=aH
bY=28089921
bZ=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
b0=bZ|1
*(*uint8)(unsafe.Add(a,_consts[6]))=uint8(b0)
ad=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
b1= *(*int32)(unsafe.Add(a,_consts[8]))
if b1!= -1{goto v
}
w:b4=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if b4==1{goto x
}
y:b7=28089328
b8= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[10]))=b+1424
aI=b+1424
aJ=b+12
if aJ==0{goto z
}
*_i32(a,uint32(aI)+4)=9
*_i32(a,uint32(aI))=aJ
aK=0
ae=b8
af=ad
u:if aK==0{goto A
}
B: *(*int32)(unsafe.Add(a,_consts[10]))=b+1248
aL=b+1248
aM=b+12
if aM==0{goto C
}
*_i32(a,uint32(aL)+4)=8
*_i32(a,uint32(aL))=aM
aN=0
F=ae
P=af
t:if aN==0{goto D
}
E: *(*int32)(unsafe.Add(a,_consts[10]))=F
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=i
*_i32(a,uint32(b)+1620)=j
*_i32(a,uint32(b)+1624)=F
cd=P&1
*_u8(a,uint32(b)+1631)=uint8(cd)
Fn13518(m,28086332)
a=m.M
ce=m.ExcPending
if ce!=0{c=b
goto a
}
cf=28089328
cg= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[10]))=b+1072
aO=b+1072
aP=b+12
if aP==0{goto F
}
*_i32(a,uint32(aO)+4)=7
*_i32(a,uint32(aO))=aP
aQ=0
v=cg
Q=F
R=P
s:if aQ==0{goto G
}
H: *(*int32)(unsafe.Add(a,_consts[10]))=v
ci=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if ci==1{goto I
}
aR=v
J: *(*int32)(unsafe.Add(a,_consts[10]))=b+896
aS=b+896
aT=b+12
if aT==0{goto K
}
*_i32(a,uint32(aS)+4)=6
*_i32(a,uint32(aS))=aT
aU=0
w=aR
G=v
H=Q
I=R
r:if aU==0{goto L
}
M: *(*int32)(unsafe.Add(a,_consts[10]))=w
co=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if co==1{goto N
}
O: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=w
*_i32(a,uint32(b)+1620)=G
*_i32(a,uint32(b)+1624)=H
cr=I&1
*_u8(a,uint32(b)+1631)=uint8(cr)
aV= *(*int32)(unsafe.Add(a,_consts[11]))
if aV!=0{goto P
}
Q:cv=28089328
cw= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[10]))=b+720
aW=b+720
aX=b+12
if aX==0{goto R
}
*_i32(a,uint32(aW)+4)=5
*_i32(a,uint32(aW))=aX
aY=0
l=cw
n=w
o=G
p=H
S=I
q:if aY==0{goto S
}
T: *(*int32)(unsafe.Add(a,_consts[10]))=l
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
ag=S&1
*_u8(a,uint32(b)+1631)=uint8(ag)
Fn13862(m)
a=m.M
cD=m.ExcPending
if cD!=0{c=b
goto a
}
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
*_u8(a,uint32(b)+1631)=uint8(ag)
Fn10907(m)
a=m.M
cE=m.ExcPending
if cE!=0{c=b
goto a
}
aZ= *(*int32)(unsafe.Add(a,_consts[12]))
if aZ!=0{goto U
}
V: *(*int64)(unsafe.Add(a,_consts[13]))= -1
a0=0
*(*int32)(unsafe.Add(a,_consts[14]))=a0
cG=28089328
cH= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[10]))=b+544
a1=b+544
a2=b+12
if a2==0{goto W
}
*_i32(a,uint32(a1)+4)=4
*_i32(a,uint32(a1))=a2
a3=a0
ah=cH
ai=l
aj=n
ak=o
al=p
am=S
p:if a3==0{goto X
}
Y: *(*int32)(unsafe.Add(a,_consts[10]))=b+368
bv=b+368
bw=b+12
if bw==0{goto Z
}
*_i32(a,uint32(bv)+4)=3
*_i32(a,uint32(bv))=bw
bx=0
z=ah
K=ai
L=aj
N=ak
O=al
W=am
o:if bx==0{goto aa
}
ab: *(*int32)(unsafe.Add(a,_consts[10]))=z
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=z
*_i32(a,uint32(b)+1612)=K
*_i32(a,uint32(b)+1616)=L
*_i32(a,uint32(b)+1620)=N
*_i32(a,uint32(b)+1624)=O
by=W&1
*_u8(a,uint32(b)+1631)=uint8(by)
di= *(*int32)(unsafe.Add(a,_consts[15]))
if di!=0{goto ac
}
ad:bz= *(*int32)(unsafe.Add(a,_consts[16]))
if bz!=0{goto ae
}
af:bA= *(*int32)(unsafe.Add(a,_consts[17]))
if bA!=0{goto ag
}
ah:bB=0
*(*uint16)(unsafe.Add(a,_consts[18]))=uint16(bB)
*(*int64)(unsafe.Add(a,_consts[19]))=0
*(*uint8)(unsafe.Add(a,_consts[20]))=uint8(bB)
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=z
*_i32(a,uint32(b)+1612)=K
*_i32(a,uint32(b)+1616)=L
*_i32(a,uint32(b)+1620)=N
*_i32(a,uint32(b)+1624)=O
*_u8(a,uint32(b)+1631)=uint8(by)
Fn13810(m)
a=m.M
dm=m.ExcPending
if dm!=0{c=b
goto a
}
dn=28089328
do= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[10]))=b+192
bC=b+192
bD=b+12
if bD==0{goto ai
}
*_i32(a,uint32(bC)+4)=2
*_i32(a,uint32(bC))=bD
bE=0
u=do
A=z
B=K
C=L
D=N
E=O
X=W
n:if bE==0{goto aj
}
ak: *(*int32)(unsafe.Add(a,_consts[10]))=u
dI= *(*int32)(unsafe.Add(a,_consts[21]))
av=dI
al: *_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=u
*_i32(a,uint32(b)+1608)=A
*_i32(a,uint32(b)+1612)=B
*_i32(a,uint32(b)+1616)=C
*_i32(a,uint32(b)+1620)=D
*_i32(a,uint32(b)+1624)=E
aw=X&1
*_u8(a,uint32(b)+1631)=uint8(aw)
bO= *_i32(a,uint32(av)+8)
Fn11415(m,av)
a=m.M
dJ=m.ExcPending
if dJ!=0{c=b
goto a
}
if bO!=0{av=bO
goto al
}
*_i32(a,uint32(b)+1604)=u
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=A
*_i32(a,uint32(b)+1612)=B
*_i32(a,uint32(b)+1616)=C
*_i32(a,uint32(b)+1620)=D
*_i32(a,uint32(b)+1624)=E
*_u8(a,uint32(b)+1631)=uint8(aw)
Fn13313(m,28088824)
a=m.M
dK=m.ExcPending
if dK!=0{c=b
goto a
}
*_i32(a,uint32(b)+1604)=u
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=A
*_i32(a,uint32(b)+1612)=B
*_i32(a,uint32(b)+1616)=C
*_i32(a,uint32(b)+1620)=D
*_i32(a,uint32(b)+1624)=E
*_u8(a,uint32(b)+1631)=uint8(aw)
Fn10907(m)
a=m.M
dL=m.ExcPending
if dL!=0{c=b
goto a
}
dM=28089328
dN= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[10]))=b+16
bP=b+16
bQ=b+12
if bQ==0{goto am
}
*_i32(a,uint32(bP)+4)=1
*_i32(a,uint32(bP))=bQ
g=b
bR=0
ab=dN
ax=u
ay=A
az=B
aA=C
aB=D
aC=E
ac=X
m:if bR==0{goto an
}
ao: *(*int32)(unsafe.Add(a,_consts[10]))=ab
*(*int32)(unsafe.Add(a,_consts[4]))=0
*_i32(a,uint32(g)+1600)=ab
*_i32(a,uint32(g)+1604)=ax
*_i32(a,uint32(g)+1608)=ay
*_i32(a,uint32(g)+1612)=az
*_i32(a,uint32(g)+1616)=aA
*_i32(a,uint32(g)+1620)=aB
*_i32(a,uint32(g)+1624)=aC
dR=ac&1
*_u8(a,uint32(g)+1631)=uint8(dR)
dS= *(*int32)(unsafe.Add(a,_consts[22]))
dT=Fn11480(m,dS)
a=m.M
dU=m.ExcPending
if dU!=0{c=g
goto a
}
d6=0
*(*uint8)(unsafe.Add(a,_consts[9]))=uint8(d6)
m.G0=g+1632
return
a:dV=int32(m.ExcTag)
d7=int64(m.ExcVals[0])
m.ExcPending=0
if dV==0{goto ap
}
m.ExcPending=1
aq:return
v: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=i
*_i32(a,uint32(b)+1620)=j
*_i32(a,uint32(b)+1624)=k
b2=ad&1
*_u8(a,uint32(b)+1631)=uint8(b2)
Fn13610(m)
a=m.M
b3=m.ExcPending
if b3!=0{c=b
goto a
}
goto w
x: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=i
*_i32(a,uint32(b)+1620)=j
*_i32(a,uint32(b)+1624)=k
b5=ad&1
*_u8(a,uint32(b)+1631)=uint8(b5)
Fn8718(m)
a=m.M
b6=m.ExcPending
if b6!=0{c=b
goto a
}
goto y
z:base.Wasm_trap_unreachable()
for{}
A: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=i
*_i32(a,uint32(b)+1620)=j
*_i32(a,uint32(b)+1624)=ae
b9=af&1
*_u8(a,uint32(b)+1631)=uint8(b9)
Fn13861(m)
a=m.M
ca=m.ExcPending
if ca!=0{c=b
goto a
}
goto B
C:base.Wasm_trap_unreachable()
for{}
D: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=i
*_i32(a,uint32(b)+1620)=j
*_i32(a,uint32(b)+1624)=F
cb=P&1
*_u8(a,uint32(b)+1631)=uint8(cb)
Fn10968(m)
a=m.M
cc=m.ExcPending
if cc!=0{c=b
goto a
}
goto E
F:base.Wasm_trap_unreachable()
for{}
G: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=i
*_i32(a,uint32(b)+1620)=v
*_i32(a,uint32(b)+1624)=Q
ch=R&1
*_u8(a,uint32(b)+1631)=uint8(ch)
Fn12034(m)
a=m.M
goto H
I: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=i
*_i32(a,uint32(b)+1620)=v
*_i32(a,uint32(b)+1624)=Q
cj=R&1
*_u8(a,uint32(b)+1631)=uint8(cj)
Fn11594(m)
a=m.M
ck=m.ExcPending
if ck!=0{c=b
goto a
}
cl= *(*int32)(unsafe.Add(a,_consts[10]))
aR=cl
goto J
K:base.Wasm_trap_unreachable()
for{}
L: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=w
*_i32(a,uint32(b)+1620)=G
*_i32(a,uint32(b)+1624)=H
cm=I&1
*_u8(a,uint32(b)+1631)=uint8(cm)
Fn10956(m)
a=m.M
cn=m.ExcPending
if cn!=0{c=b
goto a
}
goto M
N: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=h
*_i32(a,uint32(b)+1616)=w
*_i32(a,uint32(b)+1620)=G
*_i32(a,uint32(b)+1624)=H
cp=I&1
*_u8(a,uint32(b)+1631)=uint8(cp)
Fn8720(m)
a=m.M
cq=m.ExcPending
if cq!=0{c=b
goto a
}
goto O
P:Fn13313(m,aV)
a=m.M
cs=m.ExcPending
if cs!=0{c=b
goto a
}
ct= *(*int32)(unsafe.Add(a,_consts[11]))
Fn11459(m,ct)
a=m.M
cu=m.ExcPending
if cu!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[11]))=0
goto Q
R:base.Wasm_trap_unreachable()
for{}
S: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
x=S&1
*_u8(a,uint32(b)+1631)=uint8(x)
Fn13803(m,28086360)
a=m.M
cx=m.ExcPending
if cx!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[23]))=0
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
*_u8(a,uint32(b)+1631)=uint8(x)
Fn13803(m,28086376)
a=m.M
cy=m.ExcPending
if cy!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=0
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
*_u8(a,uint32(b)+1631)=uint8(x)
Fn13803(m,28086392)
a=m.M
cz=m.ExcPending
if cz!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[25]))=0
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
*_u8(a,uint32(b)+1631)=uint8(x)
Fn13803(m,28086408)
a=m.M
cA=m.ExcPending
if cA!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[26]))=0
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
*_u8(a,uint32(b)+1631)=uint8(x)
Fn13803(m,28086424)
a=m.M
cB=m.ExcPending
if cB!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[27]))=0
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
*_u8(a,uint32(b)+1631)=uint8(x)
Fn13803(m,28086440)
a=m.M
cC=m.ExcPending
if cC!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[28]))=0
goto T
U: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=f
*_i32(a,uint32(b)+1612)=l
*_i32(a,uint32(b)+1616)=n
*_i32(a,uint32(b)+1620)=o
*_i32(a,uint32(b)+1624)=p
*_u8(a,uint32(b)+1631)=uint8(ag)
Fn11415(m,aZ)
a=m.M
cF=m.ExcPending
if cF!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[12]))=0
goto V
W:base.Wasm_trap_unreachable()
for{}
X: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=ah
*_i32(a,uint32(b)+1612)=ai
*_i32(a,uint32(b)+1616)=aj
*_i32(a,uint32(b)+1620)=ak
*_i32(a,uint32(b)+1624)=al
a4=1
cI=am&a4
*_u8(a,uint32(b)+1631)=uint8(cI)
cJ=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if cJ==a4{goto ar
}
br= *(*int32)(unsafe.Add(a,_consts[30]))
bs= *_i32(a,uint32(br))
if bs!=0{goto as
}
c:goto Y
ar:a5= *(*int32)(unsafe.Add(a,_consts[31]))
if a5==0{goto d
}
J= *(*int32)(unsafe.Add(a,_consts[32]))
a6=a5<<5
a7=32
a8=a6-a7
if a8&a7==0{goto at
}
ba=J
au:if a8!=0{goto av
}
aw:an= *(*int32)(unsafe.Add(a,_consts[31]))
if an==0{goto d
}
cW= *(*int32)(unsafe.Add(a,_consts[32]))
t=cW+an<<5
T=an
ax:be=t-32
cX=int32(*_u8(a,uint32(t-24)))
if cX==0{goto e
}
ao= *_i32(a,uint32(be))
cY=int32(*_u8(a,uint32(ao)+76))
if cY!=2{goto ay
}
U= *_i32(a,uint32(t-8))
Fn11592(m,ao)
a=m.M
cZ=m.ExcPending
if cZ!=0{c=b
goto a
}
c0= *_i32(a,uint32(ao)+80)
if c0==0{goto b
}
V=9220443
Fn37763(m)
a=m.M
bf=Fn37989(m,V,61)
a=m.M
if V==bf{goto b
}
ap=bf-V
c1=int32(*_u8(a,uint32(ap)+uint32(_consts[33])))
if c1!=0{goto b
}
aq= *(*int32)(unsafe.Add(a,_consts[34]))
if aq==0{goto b
}
bg= *_i32(a,uint32(aq))
if bg==0{goto b
}
ar=bg
as=aq+4
az:c2=Fn38000(m,V,ar,ap)
a=m.M
if c2==0{goto aA
}
aB:bh= *_i32(a,uint32(as))
if bh!=0{ar=bh
as=as+4
goto az
}
b:c4=int32(*_u8(a,uint32(U)+4))
if c4&64!=0{goto f
}
c5= *_i32(a,uint32(U))
bi=c5-1
*_i32(a,uint32(U))=bi
if bi!=0{goto f
}
Fn11415(m,U)
a=m.M
c6=m.ExcPending
if c6!=0{c=b
goto a
}
f:c7=28088200
c8= *(*int32)(unsafe.Add(a,_consts[35]))
*(*int32)(unsafe.Add(a,_consts[35]))=c8-1
bj=T<<5-32
bk= *(*int32)(unsafe.Add(a,_consts[32]))
c9= *(*int32)(unsafe.Add(a,_consts[36]))
da= *_i32(a,uint32(t-16))
bl=bk+(c9|da)<<2
bm= *_i32(a,uint32(bl))
if bj!=bm{goto aC
}
dc= *_i32(a,uint32(t-20))
*_i32(a,uint32(bl))=dc
e:bq=T-1
if bq!=0{t=be
T=bq
goto ax
}
d: *(*int32)(unsafe.Add(a,_consts[31]))=0
goto c
at:cK=int32(*_u8(a,uint32(J)+8))
if cK==0{goto g
}
cL= *_i32(a,uint32(J))
a9= *_i32(a,uint32(cL)+68)
if a9==0{goto g
}
cM=m.T0[a9].(func(*base.Module)int32)(m)
a=m.M
cN=m.ExcPending
if cN!=0{c=b
goto a
}
g:ba=J+32
goto au
av:y=ba
aD:cO=int32(*_u8(a,uint32(y+8)))
if cO==0{goto h
}
cP= *_i32(a,uint32(y))
bb= *_i32(a,uint32(cP)+68)
if bb==0{goto h
}
cQ=m.T0[bb].(func(*base.Module)int32)(m)
a=m.M
cR=m.ExcPending
if cR!=0{c=b
goto a
}
h:cS=int32(*_u8(a,uint32(y+40)))
if cS==0{goto i
}
cT= *_i32(a,uint32(y+32))
bc= *_i32(a,uint32(cT)+68)
if bc==0{goto i
}
cU=m.T0[bc].(func(*base.Module)int32)(m)
a=m.M
cV=m.ExcPending
if cV!=0{c=b
goto a
}
i:bd=y- -64
if bd!=a6+J{y=bd
goto aD
}
goto aw
ay: *(*int32)(unsafe.Add(a,_consts[31]))=T
goto c
aA:c3=int32(*_u8(a,uint32(ar+ap)))
if c3==61{goto b
}
goto aB
aC:bn=bm
aE:bo=bn+bk
bp= *_i32(a,uint32(bo)+12)
if bp!=bj{bn=bp
goto aE
}
db= *_i32(a,uint32(t-20))
*_i32(a,uint32(bo)+12)=db
goto e
as:bt=bs
at=br+4
aF:dd= *_i32(a,uint32(bt)+68)
de=m.T0[dd].(func(*base.Module)int32)(m)
a=m.M
df=m.ExcPending
if df!=0{c=b
goto a
}
bu= *_i32(a,uint32(at))
if bu!=0{bt=bu
at=at+4
goto aF
}
goto c
Z:base.Wasm_trap_unreachable()
for{}
aa: *_i32(a,uint32(b)+1604)=e
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=z
*_i32(a,uint32(b)+1612)=K
*_i32(a,uint32(b)+1616)=L
*_i32(a,uint32(b)+1620)=N
*_i32(a,uint32(b)+1624)=O
dg=W&1
*_u8(a,uint32(b)+1631)=uint8(dg)
Fn11070(m)
a=m.M
dh=m.ExcPending
if dh!=0{c=b
goto a
}
goto ab
ac:Fn11052(m)
a=m.M
dj=m.ExcPending
if dj!=0{c=b
goto a
}
goto ad
ae:Fn11415(m,bz)
a=m.M
dk=m.ExcPending
if dk!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[16]))=0
goto af
ag:Fn11415(m,bA)
a=m.M
dl=m.ExcPending
if dl!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=0
goto ah
ai:base.Wasm_trap_unreachable()
for{}
aj: *_i32(a,uint32(b)+1604)=u
*_i32(a,uint32(b)+1600)=d
*_i32(a,uint32(b)+1608)=A
*_i32(a,uint32(b)+1612)=B
*_i32(a,uint32(b)+1616)=C
*_i32(a,uint32(b)+1620)=D
*_i32(a,uint32(b)+1624)=E
dp=X&1
*_u8(a,uint32(b)+1631)=uint8(dp)
*(*int32)(unsafe.Add(a,_consts[37]))=0
bF= *(*int32)(unsafe.Add(a,_consts[38]))
if bF!=0{goto aG
}
aH:bG= *(*int32)(unsafe.Add(a,_consts[39]))
if bG!=0{goto aI
}
aJ:bH= *(*int32)(unsafe.Add(a,_consts[40]))
if bH!=0{goto aK
}
aL: *(*int64)(unsafe.Add(a,_consts[41]))=0
bI= *(*int32)(unsafe.Add(a,_consts[42]))
if bI!=0{goto aM
}
aN:bL= *(*int32)(unsafe.Add(a,_consts[43]))
if bL!=0{goto aO
}
aP: *(*int32)(unsafe.Add(a,_consts[44]))=0
*(*int64)(unsafe.Add(a,_consts[43]))=0
bN= *(*int32)(unsafe.Add(a,_consts[45]))
if bN!=0{goto aQ
}
aR:goto ak
aG:Fn13313(m,bF)
a=m.M
dq=m.ExcPending
if dq!=0{c=b
goto a
}
dr= *(*int32)(unsafe.Add(a,_consts[38]))
Fn11415(m,dr)
a=m.M
ds=m.ExcPending
if ds!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[38]))=0
goto aH
aI:Fn13313(m,bG)
a=m.M
dt=m.ExcPending
if dt!=0{c=b
goto a
}
du= *(*int32)(unsafe.Add(a,_consts[39]))
Fn11415(m,du)
a=m.M
dv=m.ExcPending
if dv!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[39]))=0
goto aJ
aK:Fn13313(m,bH)
a=m.M
dw=m.ExcPending
if dw!=0{c=b
goto a
}
dx= *(*int32)(unsafe.Add(a,_consts[40]))
Fn11415(m,dx)
a=m.M
dy=m.ExcPending
if dy!=0{c=b
goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=0
goto aL
aM:Y=bI
aS:dz=28009968
bJ= *(*int32)(unsafe.Add(a,_consts[44]))
Z=bJ-1
*(*int32)(unsafe.Add(a,_consts[44]))=Z
dA= *(*int32)(unsafe.Add(a,_consts[41]))
if uint32(Z)<=uint32(dA){au=0
goto j
}
if uint32(Z)<=8{au=Z*12+28009976
goto j
}
dB= *(*int32)(unsafe.Add(a,_consts[45]))
au=dB+bJ*12-120
j: *(*int32)(unsafe.Add(a,_consts[42]))=au
dC= *_i32(a,uint32(Y))
Fn11183(m,dC)
a=m.M
dD=m.ExcPending
if dD!=0{c=b
goto a
}
*_i32(a,uint32(Y)+8)=0
*_i64(a,uint32(Y))=0
bK= *(*int32)(unsafe.Add(a,_consts[42]))
if bK!=0{Y=bK
goto aS
}
goto aN
aO:aa=bL
aT:bM= *_i32(a,uint32(aa)+8)
dE= *_i32(a,uint32(aa))
Fn11183(m,dE)
a=m.M
dF=m.ExcPending
if dF!=0{c=b
goto a
}
Fn11415(m,aa)
a=m.M
dG=m.ExcPending
if dG!=0{c=b
goto a
}
if bM!=0{aa=bM
goto aT
}
goto aP
aQ:Fn11415(m,bN)
a=m.M
dH=m.ExcPending
if dH!=0{c=b
goto a
}
*(*int64)(unsafe.Add(a,_consts[45]))=0
goto aR
am:base.Wasm_trap_unreachable()
for{}
an: *_i32(a,uint32(g)+1600)=ab
*_i32(a,uint32(g)+1604)=ax
*_i32(a,uint32(g)+1608)=ay
*_i32(a,uint32(g)+1612)=az
*_i32(a,uint32(g)+1616)=aA
*_i32(a,uint32(g)+1620)=aB
*_i32(a,uint32(g)+1624)=aC
bS=1
dO=ac&bS
*_u8(a,uint32(g)+1631)=uint8(dO)
dP=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
Fn11484(m,(dP|(ac^-1))&bS,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{c=g
goto a
}
goto ao
ap:bT=int32(d7)
m.G0=c
bU= *_i32(a,uint32(bT+4))
aD= *_i32(a,uint32(bT))
bV=c+12
bW= *_i32(a,uint32(aD)+4)
if bW==0{goto k
}
if bV==0{goto k
}
dW= *_i32(a,uint32(aD))
if dW==bV{goto aU
}
aE=0
aV:if aE!=0{goto aW
}
Fn14365(m,aD,bU)
a=m.M
d5=m.ExcPending
if d5!=0{goto aq
}
base.Wasm_trap_unreachable()
for{}
k:base.Wasm_trap_unreachable()
for{}
aU:aE=bW
goto aV
aW:dX=int32(*_u8(a,uint32(c)+1631))
dY= *_i32(a,uint32(c)+1624)
dZ= *_i32(a,uint32(c)+1620)
d0= *_i32(a,uint32(c)+1616)
d1= *_i32(a,uint32(c)+1612)
d2= *_i32(a,uint32(c)+1608)
d3= *_i32(a,uint32(c)+1604)
d4= *_i32(a,uint32(c)+1600)
b=c
aG=aE
q=bU
d=d4
e=d3
f=d2
h=d1
i=d0
j=dZ
k=dY
r=dX
goto l
}
func Fn15463(m*base.Module,l0 int32)int32{a:=m.M
var aj,d4,d5,d6,b,d7,ak,d8,aD,bx,by,J,K,bz,p,bA int32
var bB,bC,bD,aE,d9,bE,ea,eb,bF,n,bG,al,bH,q,bI,bJ int32
var bK,bL,aF,ec,bM,ed,am,an,ee,d,e,aG,bN,bO,L,N int32
var aH,bP,r,bQ,bR,bS,bT,aI,ef,bU,eg,eh,s,O,P,aJ int32
var ei,bV,bW,ej,bX,ek,aK,bY,bZ,el,em,t,b0,b1,b2,b3 int32
var aL,en,b4,eo,Q,ep,aM,aN,b5,b6,R,S,aO,b7,u,b8 int32
var b9,ca,cb,aP,eq,cc,er,es,v,T,aQ,aR,et,cd,ce,eu int32
var cf,ev,aS,cg,ch,ao,ap,ew,ci,ex,aT,ey,aq,ar,aU,cj int32
var aV,as,U,ck,w,cl,cm,cn,co,aW,ez,cp,eA,eB,at,cq int32
var cr,cs,ct,cu,o,x,cv,cw,cx,eC,eD,eE,cy,cz,aX,eF int32
var eG,eH,eI,cA,eJ,au,eK,cB,cC,cD,cE,V,W,aY,cF,y int32
var cG,cH,cI,cJ,aZ,eL,cK,eM,eN,z,X,a0,a1,eO,cL,cM int32
var eP,cN,eQ,a2,cO,cP,eR,eS,cQ,eT,g,f,i,av,cR,eU int32
var eV,cS,a3,a4,cT,eW,cU,aw,cV,eX,cW,eY,a5,a6,eZ,e0 int32
var e1,cX,cY,a7,e2,a8,a9,ba,cZ,c0,Y,Z,bb,c1,A,c2 int32
var c3,c4,c5,bc,e3,c6,e4,e5,B,aa,bd,be,e6,c7,c8,e7 int32
var c9,e8,bf,da,db,l,k,e9,bg,fa,dc,fb,ax,fc,dd,de int32
var bh,ab,df,bi,bj,C,dg,dh,di,dj,bk,fd,dk,fe,ff,ay int32
var dl,dm,dn,fg,fh,do,fi,az,fj,dp,dq,dr,ds,ac,ad,bl int32
var dt,D,du,dv,dw,dx,bm,fk,dy,fl,fm,E,ae,bn,bo,fn int32
var dz,dA,fo,dB,fp,bp,dC,dD,j,h,fq,F,dE,dF,dG,dH int32
var bq,fr,dI,fs,aA,ft,dJ,dK,dL,dM,af,ag,br,dN,G,dO int32
var dP,dQ,dR,bs,fu,dS,fv,fw,H,ah,bt,bu,fx,dT,dU,fy int32
var dV,fz,bv,dW,dX,aB,I,ai,dY,dZ,d0,d1,d2,fA,d3,fB int32
var bw,fC,c,fD,fE,aC int32
aj=0
d4=m.G0
d5=m.G4
if d4-d5<65536{goto s
}
d6=m.G0
b=d6-16
m.G0=b
if l0==0{goto t
}
*_i32(a,uint32(b)+12)=80
d7= *(*int32)(unsafe.Add(a,_consts[47]))
ak=m.T0[d7].(func(*base.Module,int32)int32)(m,81)
a=m.M
d8=m.ExcPending
if d8!=0{goto b
}
if ak==0{aC=aj
goto g
}
aD= *_i32(a,uint32(l0))
if aD!=0{goto u
}
d=ak
e=0
v:aG= *_i32(a,uint32(l0)+4)
if aG!=0{goto w
}
el= *_i32(a,uint32(l0)+12)
if el==0{goto x
}
y:t= *_i32(a,uint32(b)+12)
if e+3<t{goto z
}
if t<=0{goto A
}
if 1048575<uint32(t){c=d
goto a
}
b0=1048576
b1=1
b2=int32(uint32(t+b1)>>(uint(b1)%32))
if uint32(b0-b2)<uint32(t){goto B
}
b3=b2+t
C:aL=b3
D:en= *(*int32)(unsafe.Add(a,_consts[48]))
b4=m.T0[en].(func(*base.Module,int32,int32)int32)(m,d,aL+1)
a=m.M
eo=m.ExcPending
if eo!=0{goto b
}
if b4==0{c=d
goto a
}
*_i32(a,uint32(b)+12)=aL
Q=b4
E:ep=12079
*_u16(a,uint32(e+Q))=uint16(ep)
aM=e+2
aN= *_i32(a,uint32(l0)+16)
if aN!=0{goto F
}
aq=aM
ar=Q
G:aU= *_i32(a,uint32(l0)+12)
if aU==0{goto H
}
cj=int32(*_u8(a,uint32(aU)))
if cj==0{goto I
}
aV=aU
as=aq
U=ar
ck=cj
J:w= *_i32(a,uint32(b)+12)
if w<=as{goto K
}
at=U
cq=ck
L: *_u8(a,uint32(as+at))=uint8(cq)
cr=1
cs=as+cr
ct=aV+cr
cu=int32(*_u8(a,uint32(ct)))
if cu!=0{aV=ct
as=cs
U=at
ck=cu
goto J
}
o=cs
x=at
n:cv= *_i32(a,uint32(l0)+20)
if cv<=0{goto M
}
cw= *_i32(a,uint32(b)+12)
if o+10<cw{goto N
}
cx=Fn15464(m,x,b+12)
a=m.M
eC=m.ExcPending
if eC!=0{goto b
}
if cx==0{c=x
goto a
}
eD= *_i32(a,uint32(l0)+20)
eE= *_i32(a,uint32(b)+12)
cy=eD
cz=eE
aX=cx
O: *_i32(a,uint32(b))=cy
eF=Fn37958(m,o+aX,cz-o,9094993,b)
a=m.M
eG=m.ExcPending
if eG!=0{goto b
}
g=eF+o
f=aX
c:i= *_i32(a,uint32(l0)+24)
if i==0{goto P
}
av= *_i32(a,uint32(l0))
if av==0{goto e
}
cR=int32(*_u8(a,uint32(i)))
if cR!=47{goto Q
}
eU=int32(*_u8(a,uint32(i)+1))
if 25<uint32((eU&223-65)&255){goto e
}
eV=int32(*_u8(a,uint32(i)+2))
if eV!=58{goto e
}
cS=8947381
if av==cS{goto R
}
if av==0{goto S
}
a3=av
a4=cS
T:cT=int32(*_u8(a,uint32(a3)))
eW=int32(*_u8(a,uint32(a4)))
if cT!=eW{goto U
}
cU=1
if cT!=0{a3=a3+cU
a4=a4+cU
goto T
}
aw=1
h:if aw==0{goto e
}
cV=g+3
eX= *_i32(a,uint32(b)+12)
if eX<=cV{goto V
}
a5=f
W:a6=g+a5
eZ=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(a6))=uint8(eZ)
e0=int32(*_u8(a,uint32(i)+1))
*_u8(a,uint32(a6+1))=uint8(e0)
e1=int32(*_u8(a,uint32(i)+2))
*_u8(a,uint32(a6+2))=uint8(e1)
cX=cV
cY=a5
a7=i+3
X:e2=int32(*_u8(a,uint32(a7)))
a8=e2
a9=cX
ba=cY
cZ=a7
Y:if a8&255==0{goto Z
}
c0=a8
Y=a9
Z=ba
bb=cZ
aa:c1=Y+3
A= *_i32(a,uint32(b)+12)
if A<=c1{goto ab
}
B=c0
aa=Z
ac:if uint32((B-48)&255)<10{goto i
}
if uint32((B&-33-65)&255)<26{goto i
}
bd=B&255
switch bd-33{case 0,3,5,6,7,8,9,10,11,12,13,14,26,28,31,62,93:goto i
default:}
be=Y+aa
e6=37
*_u8(a,uint32(be))=uint8(e6)
c7=B&15
if 9<uint32(c7){goto ad
}
c8=48
ae:e7=c8+c7
*_u8(a,uint32(be+2))=uint8(e7)
if 159<uint32(bd){goto af
}
c9=48
ag:e8=int32(uint32(bd)>>4)+c9
*_u8(a,uint32(be+1))=uint8(e8)
bf=c1
ah:da=bb+1
db=int32(*_u8(a,uint32(da)))
if db!=0{c0=db
Y=bf
Z=aa
bb=da
goto aa
}
l=bf
k=aa
o:e9= *_i32(a,uint32(l0)+40)
if e9!=0{goto ai
}
fg= *_i32(a,uint32(l0)+28)
if fg==0{goto aj
}
fh= *_i32(a,uint32(b)+12)
if l+3<fh{goto ak
}
do=Fn15464(m,k,b+12)
a=m.M
fi=m.ExcPending
if fi!=0{goto b
}
if do==0{c=k
goto a
}
az=do
al:fj=63
*_u8(a,uint32(l+az))=uint8(fj)
dp=l+1
dq= *_i32(a,uint32(l0)+28)
dr=int32(*_u8(a,uint32(dq)))
if dr==0{goto am
}
ds=dr
ac=dp
ad=az
bl=dq
an:dt=ac+3
D= *_i32(a,uint32(b)+12)
if D<=dt{goto ao
}
E=ds
ae=ad
ap:if uint32((E-48)&255)<10{goto j
}
if uint32((E&-33-65)&255)<26{goto j
}
bn=E&255
switch bn-33{case 0,3,5,6,7,8,9,10,11,12,13,14,25,26,28,30,31,58,60,62,93:goto j
default:}
bo=ac+ae
fn=37
*_u8(a,uint32(bo))=uint8(fn)
dz=E&15
if 9<uint32(dz){goto aq
}
dA=48
ar:fo=dA+dz
*_u8(a,uint32(bo+2))=uint8(fo)
if 159<uint32(bn){goto as
}
dB=48
at:fp=int32(uint32(bn)>>4)+dB
*_u8(a,uint32(bo+1))=uint8(fp)
bp=dt
au:dC=bl+1
dD=int32(*_u8(a,uint32(dC)))
if dD!=0{ds=dD
ac=bp
ad=ae
bl=dC
goto an
}
j=bp
h=ae
d:fq= *_i32(a,uint32(l0)+32)
if fq==0{aB=j
I=h
goto p
}
F= *_i32(a,uint32(b)+12)
if j+3<F{goto av
}
if F<=0{goto aw
}
if 1048575<uint32(F){c=h
goto a
}
dE=1048576
dF=1
dG=int32(uint32(F+dF)>>(uint(dF)%32))
if uint32(dE-dG)<uint32(F){goto ax
}
dH=dG+F
ay:bq=dH
az:fr= *(*int32)(unsafe.Add(a,_consts[48]))
dI=m.T0[fr].(func(*base.Module,int32,int32)int32)(m,h,bq+1)
a=m.M
fs=m.ExcPending
if fs!=0{goto b
}
if dI==0{c=h
goto a
}
*_i32(a,uint32(b)+12)=bq
aA=dI
aA:ft=35
*_u8(a,uint32(aA+j))=uint8(ft)
dJ=j+1
dK= *_i32(a,uint32(l0)+32)
dL=int32(*_u8(a,uint32(dK)))
if dL==0{goto aB
}
dM=dL
af=dJ
ag=aA
br=dK
aC:dN=af+3
G= *_i32(a,uint32(b)+12)
if G<=dN{goto aD
}
H=dM
ah=ag
aE:if uint32((H-48)&255)<10{goto k
}
if uint32((H&-33-65)&255)<26{goto k
}
bt=H&255
switch bt-33{case 0,3,5,6,7,8,9,10,11,12,13,14,25,26,28,30,31,58,60,62,93:goto k
default:}
bu=af+ah
fx=37
*_u8(a,uint32(bu))=uint8(fx)
dT=H&15
if 9<uint32(dT){goto aF
}
dU=48
aG:fy=dU+dT
*_u8(a,uint32(bu+2))=uint8(fy)
if 159<uint32(bt){goto aH
}
dV=48
aI:fz=int32(uint32(bt)>>4)+dV
*_u8(a,uint32(bu+1))=uint8(fz)
bv=dN
aJ:dW=br+1
dX=int32(*_u8(a,uint32(dW)))
if dX!=0{dM=dX
af=bv
ag=ah
br=dW
goto aC
}
aB=bv
I=ah
p:ai= *_i32(a,uint32(b)+12)
if aB<ai{goto aK
}
if ai<=0{goto aL
}
if 1048575<uint32(ai){c=I
goto a
}
dY=1
dZ=ai+dY
d0=int32(uint32(dZ)>>(uint(dY)%32))
if uint32(1048576-d0)<uint32(ai){goto aM
}
d1=dZ+d0
aN:d2=d1
aO:fA= *(*int32)(unsafe.Add(a,_consts[48]))
d3=m.T0[fA].(func(*base.Module,int32,int32)int32)(m,I,d2)
a=m.M
fB=m.ExcPending
if fB!=0{goto b
}
if d3==0{c=I
goto a
}
bw=d3
aP:fC=0
*_u8(a,uint32(bw+aB))=uint8(fC)
aC=bw
g:m.G0=b+16
return aC
s:base.Wasm_trap_unreachable()
for{}
t:aC=aj
goto g
b:return 0
a:fD= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[fD].(func(*base.Module,int32))(m,c)
a=m.M
fE=m.ExcPending
if fE!=0{goto b
}
aC=0
goto g
u:bx=int32(*_u8(a,uint32(aD)))
if bx==0{goto aQ
}
by=bx
J=aj
K=ak
aR:bz=J+aD
p= *_i32(a,uint32(b)+12)
if p<=J{goto aS
}
bF=by
n=K
aT: *_u8(a,uint32(J+n))=uint8(bF)
bG=1
al=J+bG
bH=int32(*_u8(a,uint32(bz+bG)))
if bH!=0{by=bH
J=al
K=n
goto aR
}
q= *_i32(a,uint32(b)+12)
if al<q{am=al
an=n
goto q
}
if q<=0{goto aU
}
if 1048575<uint32(q){c=n
goto a
}
bI=1048576
bJ=1
bK=int32(uint32(q+bJ)>>(uint(bJ)%32))
if uint32(bI-bK)<uint32(q){goto aV
}
bL=bK+q
aW:aF=bL
aX:ec= *(*int32)(unsafe.Add(a,_consts[48]))
bM=m.T0[ec].(func(*base.Module,int32,int32)int32)(m,n,aF+1)
a=m.M
ed=m.ExcPending
if ed!=0{goto b
}
if bM==0{c=n
goto a
}
*_i32(a,uint32(b)+12)=aF
am=al
an=bM
q:ee=58
*_u8(a,uint32(am+an))=uint8(ee)
d=an
e=am+1
goto v
aQ:am=aj
an=ak
goto q
aS:if p<=0{goto aY
}
if 1048575<uint32(p){c=K
goto a
}
bA=1048576
bB=1
bC=int32(uint32(p+bB)>>(uint(bB)%32))
if uint32(bA-bC)<uint32(p){goto aZ
}
bD=bC+p
a0:aE=bD
a1:d9= *(*int32)(unsafe.Add(a,_consts[48]))
bE=m.T0[d9].(func(*base.Module,int32,int32)int32)(m,K,aE+1)
a=m.M
ea=m.ExcPending
if ea!=0{goto b
}
if bE==0{c=K
goto a
}
*_i32(a,uint32(b)+12)=aE
eb=int32(*_u8(a,uint32(bz)))
bF=eb
n=bE
goto aT
aY:aE=80
goto a1
aZ:bD=bA
goto a0
aU:aF=80
goto aX
aV:bL=bI
goto aW
w:bN=int32(*_u8(a,uint32(aG)))
if bN==0{j=e
h=d
goto d
}
bO=bN
L=e
N=d
aH=aG
a2:bP=L+3
r= *_i32(a,uint32(b)+12)
if r<=bP{goto a3
}
s=bO
O=N
a4:P=s&255
switch P-36{case 0,2,7,8,11,22,23,25,27,28,55,57:goto f
default:}
if uint32((s-48)&255)<10{goto f
}
if uint32((s&-33-65)&255)<26{goto f
}
switch P-33{case 0,6,7,8,9,12,13,62:goto f
case 1,2,3,4,5,10,11,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61:goto r
default:}
if P!=126{goto r
}
f: *_u8(a,uint32(L+O))=uint8(s)
aK=L+1
a5:bY=aH+1
bZ=int32(*_u8(a,uint32(bY)))
if bZ!=0{bO=bZ
L=aK
N=O
aH=bY
goto a2
}
j=aK
h=O
goto d
a3:if r<=0{goto a6
}
if 1048575<uint32(r){c=N
goto a
}
bQ=1048576
bR=1
bS=int32(uint32(r+bR)>>(uint(bR)%32))
if uint32(bQ-bS)<uint32(r){goto a7
}
bT=bS+r
a8:aI=bT
a9:ef= *(*int32)(unsafe.Add(a,_consts[48]))
bU=m.T0[ef].(func(*base.Module,int32,int32)int32)(m,N,aI+1)
a=m.M
eg=m.ExcPending
if eg!=0{goto b
}
if bU==0{c=N
goto a
}
*_i32(a,uint32(b)+12)=aI
eh=int32(*_u8(a,uint32(aH)))
s=eh
O=bU
goto a4
a6:aI=80
goto a9
a7:bT=bQ
goto a8
r:aJ=L+O
ei=37
*_u8(a,uint32(aJ))=uint8(ei)
bV=s&15
if 9<uint32(bV){goto ba
}
bW=48
bb:ej=bW+bV
*_u8(a,uint32(aJ+2))=uint8(ej)
if 159<uint32(P){goto bc
}
bX=48
bd:ek=int32(uint32(P)>>4)+bX
*_u8(a,uint32(aJ+1))=uint8(ek)
aK=bP
goto a5
ba:bW=55
goto bb
bc:bX=55
goto bd
be:eH= *_i32(a,uint32(l0)+8)
if eH!=0{goto bf
}
eR= *_i32(a,uint32(l0))
if eR==0{goto bg
}
eS= *_i32(a,uint32(b)+12)
if e+3<eS{goto bh
}
cQ=Fn15464(m,d,b+12)
a=m.M
eT=m.ExcPending
if eT!=0{goto b
}
if cQ==0{c=d
goto a
}
g=e
f=cQ
goto c
x:em= *_i32(a,uint32(l0)+20)
if em==0{goto be
}
goto y
z:Q=d
goto E
A:aL=80
goto D
B:b3=b0
goto C
F:b5=int32(*_u8(a,uint32(aN)))
if b5==0{goto bi
}
b6=b5
R=aM
S=Q
aO=aN
bj:b7=R+3
u= *_i32(a,uint32(b)+12)
if u<=b7{goto bk
}
v=b6
T=S
bl:if uint32((v-48)&255)<10{goto l
}
if uint32((v&-33-65)&255)<26{goto l
}
aQ=v&255
switch aQ-33{case 0,3,5,6,7,8,9,10,11,12,13,25,26,28,62,93:goto l
default:}
aR=R+T
et=37
*_u8(a,uint32(aR))=uint8(et)
cd=v&15
if 9<uint32(cd){goto bm
}
ce=48
bn:eu=ce+cd
*_u8(a,uint32(aR+2))=uint8(eu)
if 159<uint32(aQ){goto bo
}
cf=48
bp:ev=int32(uint32(aQ)>>4)+cf
*_u8(a,uint32(aR+1))=uint8(ev)
aS=b7
bq:cg=aO+1
ch=int32(*_u8(a,uint32(cg)))
if ch!=0{b6=ch
R=aS
S=T
aO=cg
goto bj
}
ao=aS
ap=T
br:ew= *_i32(a,uint32(b)+12)
if ao+3<ew{goto bs
}
ci=Fn15464(m,ap,b+12)
a=m.M
ex=m.ExcPending
if ex!=0{goto b
}
if ci==0{c=ap
goto a
}
aT=ci
bt:ey=64
*_u8(a,uint32(ao+aT))=uint8(ey)
aq=ao+1
ar=aT
goto G
bi:ao=aM
ap=Q
goto br
bk:if u<=0{goto bu
}
if 1048575<uint32(u){c=S
goto a
}
b8=1048576
b9=1
ca=int32(uint32(u+b9)>>(uint(b9)%32))
if uint32(b8-ca)<uint32(u){goto bv
}
cb=ca+u
bw:aP=cb
bx:eq= *(*int32)(unsafe.Add(a,_consts[48]))
cc=m.T0[eq].(func(*base.Module,int32,int32)int32)(m,S,aP+1)
a=m.M
er=m.ExcPending
if er!=0{goto b
}
if cc==0{c=S
goto a
}
*_i32(a,uint32(b)+12)=aP
es=int32(*_u8(a,uint32(aO)))
v=es
T=cc
goto bl
bu:aP=80
goto bx
bv:cb=b8
goto bw
l: *_u8(a,uint32(R+T))=uint8(v)
aS=R+1
goto bq
bm:ce=55
goto bn
bo:cf=55
goto bp
bs:aT=ap
goto bt
H:o=aq
x=ar
goto n
I:o=aq
x=ar
goto n
K:if w<=0{goto by
}
if 1048575<uint32(w){c=U
goto a
}
cl=1048576
cm=1
cn=int32(uint32(w+cm)>>(uint(cm)%32))
if uint32(cl-cn)<uint32(w){goto bz
}
co=cn+w
bA:aW=co
bB:ez= *(*int32)(unsafe.Add(a,_consts[48]))
cp=m.T0[ez].(func(*base.Module,int32,int32)int32)(m,U,aW+1)
a=m.M
eA=m.ExcPending
if eA!=0{goto b
}
if cp==0{c=U
goto a
}
*_i32(a,uint32(b)+12)=aW
eB=int32(*_u8(a,uint32(aV)))
at=cp
cq=eB
goto L
by:aW=80
goto bB
bz:co=cl
goto bA
M:g=o
f=x
goto c
N:cy=cv
cz=cw
aX=x
goto O
bf:eI= *_i32(a,uint32(b)+12)
if e+3<eI{goto bC
}
cA=Fn15464(m,d,b+12)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto b
}
if cA==0{c=d
goto a
}
au=cA
bD:eK=12079
*_u16(a,uint32(e+au))=uint16(eK)
cB=e+2
cC= *_i32(a,uint32(l0)+8)
cD=int32(*_u8(a,uint32(cC)))
if cD==0{g=cB
f=au
goto c
}
cE=cD
V=cB
W=au
aY=cC
bE:cF=V+3
y= *_i32(a,uint32(b)+12)
if y<=cF{goto bF
}
z=cE
X=W
bG:if uint32((z-48)&255)<10{goto m
}
if uint32((z&-33-65)&255)<26{goto m
}
a0=z&255
switch a0-33{case 0,3,5,6,7,8,9,10,11,12,13,25,26,28,31,62,93:goto m
default:}
a1=V+X
eO=37
*_u8(a,uint32(a1))=uint8(eO)
cL=z&15
if 9<uint32(cL){goto bH
}
cM=48
bI:eP=cM+cL
*_u8(a,uint32(a1+2))=uint8(eP)
if 159<uint32(a0){goto bJ
}
cN=48
bK:eQ=int32(uint32(a0)>>4)+cN
*_u8(a,uint32(a1+1))=uint8(eQ)
a2=cF
bL:cO=aY+1
cP=int32(*_u8(a,uint32(cO)))
if cP!=0{cE=cP
V=a2
W=X
aY=cO
goto bE
}
g=a2
f=X
goto c
bC:au=d
goto bD
bF:if y<=0{goto bM
}
if 1048575<uint32(y){c=W
goto a
}
cG=1048576
cH=1
cI=int32(uint32(y+cH)>>(uint(cH)%32))
if uint32(cG-cI)<uint32(y){goto bN
}
cJ=cI+y
bO:aZ=cJ
bP:eL= *(*int32)(unsafe.Add(a,_consts[48]))
cK=m.T0[eL].(func(*base.Module,int32,int32)int32)(m,W,aZ+1)
a=m.M
eM=m.ExcPending
if eM!=0{goto b
}
if cK==0{c=W
goto a
}
*_i32(a,uint32(b)+12)=aZ
eN=int32(*_u8(a,uint32(aY)))
z=eN
X=cK
goto bG
bM:aZ=80
goto bP
bN:cJ=cG
goto bO
m: *_u8(a,uint32(V+X))=uint8(z)
a2=V+1
goto bL
bH:cM=55
goto bI
bJ:cN=55
goto bK
bg:g=e
f=d
goto c
bh:g=e
f=d
goto c
P:l=g
k=f
goto o
e:cX=g
cY=f
a7=i
goto X
Q:a8=cR
a9=g
ba=f
cZ=i
goto Y
R:aw=1
goto h
S:aw=0
goto h
U:aw=0
goto h
V:cW=Fn15464(m,f,b+12)
a=m.M
eY=m.ExcPending
if eY!=0{goto b
}
if cW==0{c=f
goto a
}
a5=cW
goto W
Z:l=a9
k=ba
goto o
ab:if A<=0{goto bQ
}
if 1048575<uint32(A){c=Z
goto a
}
c2=1048576
c3=1
c4=int32(uint32(A+c3)>>(uint(c3)%32))
if uint32(c2-c4)<uint32(A){goto bR
}
c5=c4+A
bS:bc=c5
bT:e3= *(*int32)(unsafe.Add(a,_consts[48]))
c6=m.T0[e3].(func(*base.Module,int32,int32)int32)(m,Z,bc+1)
a=m.M
e4=m.ExcPending
if e4!=0{goto b
}
if c6==0{c=Z
goto a
}
*_i32(a,uint32(b)+12)=bc
e5=int32(*_u8(a,uint32(bb)))
B=e5
aa=c6
goto ac
bQ:bc=80
goto bT
bR:c5=c2
goto bS
i: *_u8(a,uint32(Y+aa))=uint8(B)
bf=Y+1
goto ah
ad:c8=55
goto ae
af:c9=55
goto ag
ai:bg=l+1
fa= *_i32(a,uint32(b)+12)
if bg<fa{goto bU
}
dc=Fn15464(m,k,b+12)
a=m.M
fb=m.ExcPending
if fb!=0{goto b
}
if dc==0{c=k
goto a
}
ax=dc
bV:fc=63
*_u8(a,uint32(l+ax))=uint8(fc)
dd= *_i32(a,uint32(l0)+40)
de=int32(*_u8(a,uint32(dd)))
if de==0{goto bW
}
bh=bg
ab=ax
df=de
bi=dd
bX:bj=bh+1
C= *_i32(a,uint32(b)+12)
if C<=bj{goto bY
}
ay=ab
dl=df
bZ: *_u8(a,uint32(bh+ay))=uint8(dl)
dm=bi+1
dn=int32(*_u8(a,uint32(dm)))
if dn!=0{bh=bj
ab=ay
df=dn
bi=dm
goto bX
}
j=bj
h=ay
goto d
bU:ax=k
goto bV
bW:j=bg
h=ax
goto d
bY:if C<=0{goto b0
}
if 1048575<uint32(C){c=ab
goto a
}
dg=1048576
dh=1
di=int32(uint32(C+dh)>>(uint(dh)%32))
if uint32(dg-di)<uint32(C){goto b1
}
dj=di+C
b2:bk=dj
b3:fd= *(*int32)(unsafe.Add(a,_consts[48]))
dk=m.T0[fd].(func(*base.Module,int32,int32)int32)(m,ab,bk+1)
a=m.M
fe=m.ExcPending
if fe!=0{goto b
}
if dk==0{c=ab
goto a
}
*_i32(a,uint32(b)+12)=bk
ff=int32(*_u8(a,uint32(bi)))
ay=dk
dl=ff
goto bZ
b0:bk=80
goto b3
b1:dj=dg
goto b2
aj:j=l
h=k
goto d
ak:az=k
goto al
am:j=dp
h=az
goto d
ao:if D<=0{goto b4
}
if 1048575<uint32(D){c=ad
goto a
}
du=1048576
dv=1
dw=int32(uint32(D+dv)>>(uint(dv)%32))
if uint32(du-dw)<uint32(D){goto b5
}
dx=dw+D
b6:bm=dx
b7:fk= *(*int32)(unsafe.Add(a,_consts[48]))
dy=m.T0[fk].(func(*base.Module,int32,int32)int32)(m,ad,bm+1)
a=m.M
fl=m.ExcPending
if fl!=0{goto b
}
if dy==0{c=ad
goto a
}
*_i32(a,uint32(b)+12)=bm
fm=int32(*_u8(a,uint32(bl)))
E=fm
ae=dy
goto ap
b4:bm=80
goto b7
b5:dx=du
goto b6
j: *_u8(a,uint32(ac+ae))=uint8(E)
bp=ac+1
goto au
aq:dA=55
goto ar
as:dB=55
goto at
av:aA=h
goto aA
aw:bq=80
goto az
ax:dH=dE
goto ay
aB:aB=dJ
I=aA
goto p
aD:if G<=0{goto b8
}
if 1048575<uint32(G){c=ag
goto a
}
dO=1048576
dP=1
dQ=int32(uint32(G+dP)>>(uint(dP)%32))
if uint32(dO-dQ)<uint32(G){goto b9
}
dR=dQ+G
ca:bs=dR
cb:fu= *(*int32)(unsafe.Add(a,_consts[48]))
dS=m.T0[fu].(func(*base.Module,int32,int32)int32)(m,ag,bs+1)
a=m.M
fv=m.ExcPending
if fv!=0{goto b
}
if dS==0{c=ag
goto a
}
*_i32(a,uint32(b)+12)=bs
fw=int32(*_u8(a,uint32(br)))
H=fw
ah=dS
goto aE
b8:bs=80
goto cb
b9:dR=dO
goto ca
k: *_u8(a,uint32(af+ah))=uint8(H)
bv=af+1
goto aJ
aF:dU=55
goto aG
aH:dV=55
goto aI
aK:bw=I
goto aP
aL:d2=81
goto aO
aM:d1=1048577
goto aN
}
func Fn20711(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cp,b,cq,cr,cs,ct,cu,cv,cw,cx,d,bh,r,u,as,av int32
var aB,aC,aL,aM,g,aN,p,c,bi,cy,cz,cA,aO,cB,bj,cC int32
var cD,cE,cF,bk,cG,cH,cI,cJ,bl,aP,bm,aQ,bn,aR,bo,aS int32
var bp,aT,bq,aU,br,aV,bs,aW,bt,aX,bu,aY,bv,aZ,bw,a0 int32
var bx,i,j,k,by,l,n,o,z,V,bz,A,W,bA,B,X int32
var bB,C,Y,bC,D,Z,bD,E,aa,bE,F,ab,bF,G,ac,bG int32
var H,ad,bH,I,ae,bI,J,af,bJ,K,ag,bK,L,ah,bL,at int32
var aw,bM,aD,aE,bN,v,aG,bO,aH,ax,N,w,aF,bP,f,a1 int32
var h,cK,bQ,bR,aI,e,cL,a2,bS,q,a3,ai,s,O,x,aJ int32
var t,bT,bU,cM,a4,cN,cO,aK,ay,a5,bV,bW,cP,a6,cQ,a7 int32
var a8,bX,bY,cR,cS,a9,ba,bZ,b0,cT,bb,bc,b1,b2,cU,bd int32
var be,b3,P,b4,cV,bf,bg,b5,cW,aj,ak,b6,al,am,Q,cX int32
var an,b7,R,cY,ao,b8,S,cZ,ap,b9,T,c0,aq,ca,y,c1 int32
var U,cb,ar,c2,au,cc,az,c3,aA,cd,ce,cf,cg,ch,ci,cj int32
var ck,cl,cm,cn,co int32
cp=m.G0
b=cp+ -64
cq= *_i32(a,uint32(l0)+28)
cr= *_i32(a,uint32(l0)+24)
cs= *_i32(a,uint32(l0)+20)
ct= *_i32(a,uint32(l0)+16)
cu= *_i32(a,uint32(l0)+12)
cv= *_i32(a,uint32(l0)+8)
cw= *_i32(a,uint32(l0)+4)
cx= *_i32(a,uint32(l0))
d=l1
bh=l2
r=cx
u=ct
as=cw
av=cs
aB=cr
aC=cv
aL=cq
aM=cu
for{g=16
aN= *_i32(a,uint32(d))
p= -16711936
c=8
bi=int32(uint32((aN^base.I32_rotr(aN,g))&p)>>(uint(c)%32))^base.I32_rotr(aN,c)
*_i32(a,uint32(b))=bi
cy=int32(*_u8(a,uint32(d)+7))
cz=int32(*_u8(a,uint32(d)+5))
cA=int32(*_u8(a,uint32(d)+4))
aO=24
cB=int32(*_u8(a,uint32(d)+6))
bj=cy|(cz<<(uint(g)%32)|cA<<(uint(aO)%32)|cB<<(uint(c)%32))
*_i32(a,uint32(b)+4)=bj
cC=int32(*_u8(a,uint32(d)+11))
cD=int32(*_u8(a,uint32(d)+9))
cE=int32(*_u8(a,uint32(d)+8))
cF=int32(*_u8(a,uint32(d)+10))
bk=cC|(cD<<(uint(g)%32)|cE<<(uint(aO)%32)|cF<<(uint(c)%32))
*_i32(a,uint32(b)+8)=bk
cG=int32(*_u8(a,uint32(d)+15))
cH=int32(*_u8(a,uint32(d)+13))
cI=int32(*_u8(a,uint32(d)+12))
cJ=int32(*_u8(a,uint32(d)+14))
bl=cG|(cH<<(uint(g)%32)|cI<<(uint(aO)%32)|cJ<<(uint(c)%32))
*_i32(a,uint32(b)+12)=bl
aP= *_i32(a,uint32(d)+16)
bm=int32(uint32((aP^base.I32_rotr(aP,g))&p)>>(uint(c)%32))^base.I32_rotr(aP,c)
*_i32(a,uint32(b)+16)=bm
aQ= *_i32(a,uint32(d)+20)
bn=int32(uint32((aQ^base.I32_rotr(aQ,g))&p)>>(uint(c)%32))^base.I32_rotr(aQ,c)
*_i32(a,uint32(b)+20)=bn
aR= *_i32(a,uint32(d)+24)
bo=int32(uint32((aR^base.I32_rotr(aR,g))&p)>>(uint(c)%32))^base.I32_rotr(aR,c)
*_i32(a,uint32(b)+24)=bo
aS= *_i32(a,uint32(d)+28)
bp=int32(uint32((aS^base.I32_rotr(aS,g))&p)>>(uint(c)%32))^base.I32_rotr(aS,c)
*_i32(a,uint32(b)+28)=bp
aT= *_i32(a,uint32(d)+32)
bq=int32(uint32((aT^base.I32_rotr(aT,g))&p)>>(uint(c)%32))^base.I32_rotr(aT,c)
*_i32(a,uint32(b)+32)=bq
aU= *_i32(a,uint32(d)+36)
br=int32(uint32((aU^base.I32_rotr(aU,g))&p)>>(uint(c)%32))^base.I32_rotr(aU,c)
*_i32(a,uint32(b)+36)=br
aV= *_i32(a,uint32(d)+40)
bs=int32(uint32((aV^base.I32_rotr(aV,g))&p)>>(uint(c)%32))^base.I32_rotr(aV,c)
*_i32(a,uint32(b)+40)=bs
aW= *_i32(a,uint32(d)+44)
bt=int32(uint32((aW^base.I32_rotr(aW,g))&p)>>(uint(c)%32))^base.I32_rotr(aW,c)
*_i32(a,uint32(b)+44)=bt
aX= *_i32(a,uint32(d)+48)
bu=int32(uint32((aX^base.I32_rotr(aX,g))&p)>>(uint(c)%32))^base.I32_rotr(aX,c)
*_i32(a,uint32(b)+48)=bu
aY= *_i32(a,uint32(d)+52)
bv=int32(uint32((aY^base.I32_rotr(aY,g))&p)>>(uint(c)%32))^base.I32_rotr(aY,c)
*_i32(a,uint32(b)+52)=bv
aZ= *_i32(a,uint32(d)+56)
bw=int32(uint32((aZ^base.I32_rotr(aZ,g))&p)>>(uint(c)%32))^base.I32_rotr(aZ,c)
*_i32(a,uint32(b)+56)=bw
a0= *_i32(a,uint32(d)+60)
bx=int32(uint32((a0^base.I32_rotr(a0,g))&p)>>(uint(c)%32))^base.I32_rotr(a0,c)
*_i32(a,uint32(b)+60)=bx
i=26
j=21
k=7
by=base.I32_rotl(u,i)^base.I32_rotl(u,j)^base.I32_rotl(u,k)+aL+((av^aB)&u^aB)+bi+1116352408
l=30
n=19
o=10
z=by+((as^aC)&r^as&aC+(base.I32_rotl(r,l)^base.I32_rotl(r,n)^base.I32_rotl(r,o)))
V=by+aM
bz=aB+(V&(u^av)^av)+(base.I32_rotl(V,i)^base.I32_rotl(V,j)^base.I32_rotl(V,k))+bj+1899447441
A=base.I32_rotl(z,l)^base.I32_rotl(z,n)^base.I32_rotl(z,o)+(z&(r^as)^r&as)+bz
W=bz+aC
bA=bk+av+(W&(V^u)^u)+(base.I32_rotl(W,i)^base.I32_rotl(W,j)^base.I32_rotl(W,k))-1245643825
B=base.I32_rotl(A,l)^base.I32_rotl(A,n)^base.I32_rotl(A,o)+(A&(z^r)^z&r)+bA
X=bA+as
bB=bl+u+(X&(V^W)^V)+(base.I32_rotl(X,i)^base.I32_rotl(X,j)^base.I32_rotl(X,k))-373957723
C=base.I32_rotl(B,l)^base.I32_rotl(B,n)^base.I32_rotl(B,o)+(B&(z^A)^z&A)+bB
Y=r+bB
bC=V+bm+(Y&(W^X)^W)+(base.I32_rotl(Y,i)^base.I32_rotl(Y,j)^base.I32_rotl(Y,k))+961987163
D=base.I32_rotl(C,l)^base.I32_rotl(C,n)^base.I32_rotl(C,o)+(C&(A^B)^A&B)+bC
Z=z+bC
bD=W+bn+(Z&(Y^X)^X)+(base.I32_rotl(Z,i)^base.I32_rotl(Z,j)^base.I32_rotl(Z,k))+1508970993
E=base.I32_rotl(D,l)^base.I32_rotl(D,n)^base.I32_rotl(D,o)+(D&(C^B)^C&B)+bD
aa=A+bD
bE=X+bo+(aa&(Y^Z)^Y)+(base.I32_rotl(aa,i)^base.I32_rotl(aa,j)^base.I32_rotl(aa,k))-1841331548
F=base.I32_rotl(E,l)^base.I32_rotl(E,n)^base.I32_rotl(E,o)+(E&(D^C)^D&C)+bE
ab=B+bE
bF=Y+bp+(ab&(Z^aa)^Z)+(base.I32_rotl(ab,i)^base.I32_rotl(ab,j)^base.I32_rotl(ab,k))-1424204075
G=base.I32_rotl(F,l)^base.I32_rotl(F,n)^base.I32_rotl(F,o)+(F&(E^D)^E&D)+bF
ac=C+bF
bG=Z+bq+(ac&(ab^aa)^aa)+(base.I32_rotl(ac,i)^base.I32_rotl(ac,j)^base.I32_rotl(ac,k))-670586216
H=base.I32_rotl(G,l)^base.I32_rotl(G,n)^base.I32_rotl(G,o)+(G&(E^F)^E&F)+bG
ad=D+bG
bH=aa+br+(ad&(ac^ab)^ab)+(base.I32_rotl(ad,i)^base.I32_rotl(ad,j)^base.I32_rotl(ad,k))+310598401
I=base.I32_rotl(H,l)^base.I32_rotl(H,n)^base.I32_rotl(H,o)+(H&(F^G)^F&G)+bH
ae=E+bH
bI=ab+bs+(ae&(ad^ac)^ac)+(base.I32_rotl(ae,i)^base.I32_rotl(ae,j)^base.I32_rotl(ae,k))+607225278
J=base.I32_rotl(I,l)^base.I32_rotl(I,n)^base.I32_rotl(I,o)+(I&(H^G)^H&G)+bI
af=F+bI
bJ=ac+bt+(af&(ad^ae)^ad)+(base.I32_rotl(af,i)^base.I32_rotl(af,j)^base.I32_rotl(af,k))+1426881987
K=base.I32_rotl(J,l)^base.I32_rotl(J,n)^base.I32_rotl(J,o)+(J&(H^I)^H&I)+bJ
ag=bJ+G
bK=ad+bu+(ag&(af^ae)^ae)+(base.I32_rotl(ag,i)^base.I32_rotl(ag,j)^base.I32_rotl(ag,k))+1925078388
L=base.I32_rotl(K,l)^base.I32_rotl(K,n)^base.I32_rotl(K,o)+(K&(J^I)^J&I)+bK
ah=bK+H
bL=ae+bv+(ah&(af^ag)^af)+(base.I32_rotl(ah,i)^base.I32_rotl(ah,j)^base.I32_rotl(ah,k))-2132889090
at=base.I32_rotl(L,l)^base.I32_rotl(L,n)^base.I32_rotl(L,o)+(L&(J^K)^J&K)+bL
aw=bL+I
bM=af+bw+(aw&(ag^ah)^ag)+(base.I32_rotl(aw,i)^base.I32_rotl(aw,j)^base.I32_rotl(aw,k))-1680079193
aD=base.I32_rotl(at,l)^base.I32_rotl(at,n)^base.I32_rotl(at,o)+(at&(L^K)^L&K)+bM
aE=J+bM
bN=ag+bx+(aE&(aw^ah)^ah)+(base.I32_rotl(aE,i)^base.I32_rotl(aE,j)^base.I32_rotl(aE,k))-1046744716
v=base.I32_rotl(aD,l)^base.I32_rotl(aD,n)^base.I32_rotl(aD,o)+(aD&(at^L)^at&L)+bN
aG=at
bO=L
aH=aw
ax=aD
N=bN+K
w=24440832
aF=aE
bP=ah
f=g
for{a1=9
h=2
cK= *_i32(a,uint32(b+(f+a1)&a1<<(uint(h)%32)))
bQ=1
bR=b+(f+bQ)&a1<<(uint(h)%32)
aI= *_i32(a,uint32(bR))
e=10
cL= *_i32(a,uint32(b+(f+e)&e<<(uint(h)%32)))
a2=8
bS=f&a2
q=b+bS<<(uint(h)%32)
a3= *_i32(a,uint32(q)+8)
ai=25
s=14
O=3
x=15
aJ= *_i32(a,uint32(b+(f-bQ)&x<<(uint(h)%32)))
t=13
bT=aI+cL+(base.I32_rotl(a3,ai)^base.I32_rotl(a3,s)^int32(uint32(a3)>>(uint(O)%32)))+(base.I32_rotl(aJ,x)^base.I32_rotl(aJ,t)^int32(uint32(aJ)>>(uint(e)%32)))
*_i32(a,uint32(bR))=bT
bU=b+(f+h)&e<<(uint(h)%32)
cM= *_i32(a,uint32(bU))
a4=11
cN= *_i32(a,uint32(b+(f+a4)&a4<<(uint(h)%32)))
cO= *_i32(a,uint32(q))
aK= *_i32(a,uint32(b+(f+s)&s<<(uint(h)%32)))
ay=cO+(cK+(base.I32_rotl(aI,ai)^base.I32_rotl(aI,s)^int32(uint32(aI)>>(uint(O)%32))))+(base.I32_rotl(aK,x)^base.I32_rotl(aK,t)^int32(uint32(aK)>>(uint(e)%32)))
a5= *_i32(a,uint32(q)+12)
bV=cM+(cN+(base.I32_rotl(ay,x)^base.I32_rotl(ay,t)^int32(uint32(ay)>>(uint(e)%32))))+(base.I32_rotl(a5,ai)^base.I32_rotl(a5,s)^int32(uint32(a5)>>(uint(O)%32)))
*_i32(a,uint32(bU))=bV
bW=b+(f+O)&a4<<(uint(h)%32)
cP= *_i32(a,uint32(bW))
a6=12
cQ= *_i32(a,uint32(b+(f+a6)&a6<<(uint(h)%32)))
a7= *_i32(a,uint32(q)+16)
a8= *_i32(a,uint32(q)+4)
bX=cP+(cQ+(base.I32_rotl(a7,ai)^base.I32_rotl(a7,s)^int32(uint32(a7)>>(uint(O)%32))))+(base.I32_rotl(a8,x)^base.I32_rotl(a8,t)^int32(uint32(a8)>>(uint(e)%32)))
*_i32(a,uint32(bW))=bX
*_i32(a,uint32(q))=ay
bY=b+(f+4)&a6<<(uint(h)%32)
cR= *_i32(a,uint32(bY))
cS= *_i32(a,uint32(b+(f+t)&t<<(uint(h)%32)))
a9= *_i32(a,uint32(q)+20)
ba= *_i32(a,uint32(q)+8)
bZ=cR+(cS+(base.I32_rotl(a9,ai)^base.I32_rotl(a9,s)^int32(uint32(a9)>>(uint(O)%32))))+(base.I32_rotl(ba,x)^base.I32_rotl(ba,t)^int32(uint32(ba)>>(uint(e)%32)))
*_i32(a,uint32(bY))=bZ
b0=b+(f+5)&t<<(uint(h)%32)
cT= *_i32(a,uint32(b0))
bb= *_i32(a,uint32(q)+24)
bc= *_i32(a,uint32(q)+12)
b1=aK+cT+(base.I32_rotl(bb,ai)^base.I32_rotl(bb,s)^int32(uint32(bb)>>(uint(O)%32)))+(base.I32_rotl(bc,x)^base.I32_rotl(bc,t)^int32(uint32(bc)>>(uint(e)%32)))
*_i32(a,uint32(b0))=b1
b2=b+(f+6)&s<<(uint(h)%32)
cU= *_i32(a,uint32(b2))
bd= *_i32(a,uint32(q)+28)
be= *_i32(a,uint32(q)+16)
b3=aJ+cU+(base.I32_rotl(bd,ai)^base.I32_rotl(bd,s)^int32(uint32(bd)>>(uint(O)%32)))+(base.I32_rotl(be,x)^base.I32_rotl(be,t)^int32(uint32(be)>>(uint(e)%32)))
*_i32(a,uint32(b2))=b3
P=7
b4=b+(f+P)&x<<(uint(h)%32)
cV= *_i32(a,uint32(b4))
bf= *_i32(a,uint32(b+(bS^a2)<<(uint(h)%32)))
bg= *_i32(a,uint32(q)+20)
b5=cV+ay+(base.I32_rotl(bf,ai)^base.I32_rotl(bf,s)^int32(uint32(bf)>>(uint(O)%32)))+(base.I32_rotl(bg,x)^base.I32_rotl(bg,t)^int32(uint32(bg)>>(uint(e)%32)))
*_i32(a,uint32(b4))=b5
cW= *_i32(a,uint32(w- -64))
aj=26
ak=21
b6=cW+(bP+(base.I32_rotl(N,aj)^base.I32_rotl(N,ak)^base.I32_rotl(N,P))+((aH^aF)&N^aH))+ay
al=30
am=19
Q=b6+(base.I32_rotl(v,al)^base.I32_rotl(v,am)^base.I32_rotl(v,e)+(v&(aG^ax)^aG&ax))
cX= *_i32(a,uint32(w+68))
an=bO+b6
b7=cX+aH+(an&(N^aF)^aF)+(base.I32_rotl(an,aj)^base.I32_rotl(an,ak)^base.I32_rotl(an,P))+bT
R=base.I32_rotl(Q,al)^base.I32_rotl(Q,am)^base.I32_rotl(Q,e)+(Q&(v^ax)^v&ax)+b7
cY= *_i32(a,uint32(w+72))
ao=aG+b7
b8=cY+aF+bV+(ao&(an^N)^N)+(base.I32_rotl(ao,aj)^base.I32_rotl(ao,ak)^base.I32_rotl(ao,P))
S=base.I32_rotl(R,al)^base.I32_rotl(R,am)^base.I32_rotl(R,e)+(R&(Q^v)^Q&v)+b8
cZ= *_i32(a,uint32(w+76))
ap=ax+b8
b9=cZ+N+bX+(ap&(ao^an)^an)+(base.I32_rotl(ap,aj)^base.I32_rotl(ap,ak)^base.I32_rotl(ap,P))
T=base.I32_rotl(S,al)^base.I32_rotl(S,am)^base.I32_rotl(S,e)+(S&(Q^R)^Q&R)+b9
c0= *_i32(a,uint32(w+80))
aq=v+b9
ca=c0+an+bZ+(aq&(ao^ap)^ao)+(base.I32_rotl(aq,aj)^base.I32_rotl(aq,ak)^base.I32_rotl(aq,P))
y=base.I32_rotl(T,al)^base.I32_rotl(T,am)^base.I32_rotl(T,e)+(T&(R^S)^R&S)+ca
c1= *_i32(a,uint32(w+84))
U=Q+ca
cb=c1+ao+b1+(U&(aq^ap)^ap)+(base.I32_rotl(U,aj)^base.I32_rotl(U,ak)^base.I32_rotl(U,P))
ar=base.I32_rotl(y,al)^base.I32_rotl(y,am)^base.I32_rotl(y,e)+(y&(T^S)^T&S)+cb
c2= *_i32(a,uint32(w+88))
au=cb+R
cc=c2+ap+b3+(au&(aq^U)^aq)+(base.I32_rotl(au,aj)^base.I32_rotl(au,ak)^base.I32_rotl(au,P))
az=base.I32_rotl(ar,al)^base.I32_rotl(ar,am)^base.I32_rotl(ar,e)+(ar&(y^T)^y&T)+cc
c3= *_i32(a,uint32(w+92))
aA=cc+S
cd=c3+aq+b5+(aA&(au^U)^U)+(base.I32_rotl(aA,aj)^base.I32_rotl(aA,ak)^base.I32_rotl(aA,P))
ce=base.I32_rotl(az,al)^base.I32_rotl(az,am)^base.I32_rotl(az,e)+(az&(ar^y)^ar&y)+cd
cf=cd+T
if uint32(f)<56{v=ce
aG=ar
bO=y
aH=au
ax=az
N=cf
w=w+32
aF=aA
bP=U
f=f+a2
continue
}
break
break
}
cg=U+aL
*_i32(a,uint32(l0)+28)=cg
ch=au+aB
*_i32(a,uint32(l0)+24)=ch
ci=aA+av
*_i32(a,uint32(l0)+20)=ci
cj=cf+u
*_i32(a,uint32(l0)+16)=cj
ck=y+aM
*_i32(a,uint32(l0)+12)=ck
cl=ar+aC
*_i32(a,uint32(l0)+8)=cl
cm=az+as
*_i32(a,uint32(l0)+4)=cm
cn=ce+r
*_i32(a,uint32(l0))=cn
co=bh-1
if co!=0{d=d- -64
bh=co
r=cn
u=cj
as=cm
av=ci
aB=ch
aC=cl
aL=cg
aM=ck
continue
}
break
break
}
return
}
func Fn23271(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bO,dH,b,o,bP,dI,bQ,aU,S,dJ,bR,dK,aV,dL,dM,bS int32
var dN,dO,aW,dP,bT,dQ,bU,dR,bV,dS,D,dT,dU,dV,dW,bW int32
var dX,dY,dZ,d0,d1,d2,E,an,d3,aX,bX,d4,d5,bY,d6,d7 int32
var d8,bZ,d9,ea,eb,ec,aY,aZ,ed,b0,b1,ee,ef,eg,eh,ei int32
var ej,ao,ek,b2,el,a0,em,ap,en,a1,b3,eo,ep,b4,eq,er int32
var es,et,eu,c,ev,ew,b5,ex,a2,ey,a3,f,b6,ez,eA,z int32
var b7,eB,eC,eD,eE,eF,eG,eH,a4,b8,eI,eJ,b9,F,eK,a5 int32
var aq,eL,p,i,eM,eN,eO,T,U,a6,ar,eP,a7,a8,eQ,eR int32
var ca,cb,G,a9,as,cc,eS,cd,ce,eT,eU,eV,cf,at,cg,ch int32
var ba,bb,ci,eW,bc,cj,bd,u,eX,eY,eZ,e0,e1,e2,e3,e4 int32
var ck,be,au,g,cl,e5,e6,e7,V,W,bf,av,e8,bg,bh,e9 int32
var fa,cm,cn,H,bi,aw,co,fb,cp,cq,fc,fd,fe,cr,ax,cs int32
var ct,bj,bk,cu,ff,bl,cv,bm,v,fg,fh,fi,fj,fk,fl,fm int32
var fn,cw,fo,bn,h,cx,fp,fq,fr,X,Y,bo,ay,fs,bp,bq int32
var ft,fu,cy,cz,I,br,az,cA,fv,cB,cC,fw,fx,fy,cD,aA int32
var cE,cF,bs,bt,cG,fz,bu,cH,bv,w,fA,fB,fC,fD,fE,fF int32
var fG,fH,cI,aB,q,J,x,Z,aC,cJ,cK,fI,bw,cL,bx,r int32
var fJ,fK,cM,by,cN,bz,aa,ab,s,K,ac,A,cO,l,n,bA int32
var cP,cQ,cR,aD,fL,cS,L,aE,bB,cT,fM,fN,fO,cU,fP,fQ int32
var cV,cW,fR,fS,cX,cY,aF,fT,fU,cZ,c0,fV,aG,c1,ad,fW int32
var aH,fX,fY,fZ,aI,c2,ae,f0,aJ,f1,f2,f3,N,af,f4,aK int32
var f5,f6,f7,bC,c3,f8,c4,f9,ag,ga,aL,gb,gc,gd,ge,e int32
var c5,B,c6,gf,c7,gg,O,ah,gh,gi,gj,gk,gl,gm,c8,gn int32
var gp,gq,gr,gs,gt,aM,gu,gv,gw,c9,gx,gy,P,gz,gA,gB int32
var gC,gD,gE,gF,gG,da,gH,gI,db,gJ,gK,gL,gM,gN,gO,gP int32
var dc,gQ,gR,dd,gS,gT,de,gU,df,gV,gW,Q,aN,gX,bD,dg int32
var gY,R,ai,gZ,g0,g1,g2,g3,g4,dh,g5,g6,g7,g8,g9,ha int32
var aO,hb,aj,hc,hd,ak,C,he,hf,aP,di,dj,hg,hh,hi,hj int32
var al,hk,hl,dk,hm,bE,dl,dm,hn,dn,do,dp,ho,hp,hq,dq int32
var dr,aQ,bF,hr,bG,ds,hs,ht,dt,aR,hu,du,hv,dv,hw,hx int32
var dw,hy,bH,hz,dx,hA,hB,hC,hD,hE,dy,dz,hF,bI,dA,hG int32
var y,hH,hI,hJ,bJ,hK,hL,hM,dB,hN,aS,hO,bK,hP,dC,hQ int32
var aT,hR,d int32
var hS,hT,hU,hV,hW,hX,dD,hY,t,bL,dE,j,bM,dF,am,k int64
var bN,dG,hZ,h0 int64
bO=0
dH=m.G0
b=dH-192
m.G0=b
*_i32(a,uint32(b)+176)=l3
o= *_i32(a,uint32(l0)+8)
bP=int32(*_u8(a,uint32(l0)+1))
if bP&32==bO{goto g
}
dI= *_i32(a,uint32(o)+4)
bQ= *_i32(a,uint32(dI)+8)
if bQ!=0{goto F
}
G:dK=bP&223
*_u8(a,uint32(l0)+1)=uint8(dK)
H: *_i32(a,uint32(b)+180)=0
I:if l3==0{goto g
}
dM=int32(*_i8(a,uint32(l0)+68))
if 0<=dM{goto g
}
*_i32(a,uint32(b)+120)=9116851
*_i32(a,uint32(b)+116)=82672
*_i32(a,uint32(b)+112)=8713303
bS=11
Fn22847(m,bS,9158234,b+112)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
d=bS
b:m.G0=b+192
return d
g:dO=int32(*_u8(a,uint32(l0)))
if 3<=uint32(dO){goto J
}
K:bT= *_i32(a,uint32(l0)+112)
if bT==0{goto L
}
if l3|l2&2!=0{goto M
}
b0=int32(*_u16(a,uint32(l1)+24))
if b0!=0{goto N
}
eh= *_i32(a,uint32(l1))
hX= *_i64(a,uint32(l1)+8)
ei=Fn23298(m,l0,eh,hX,int32(uint32(l2)>>3)&1,b+176)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ao=ei
O: *_i32(a,uint32(b)+180)=ao
if ao!=0{d=ao
goto b
}
ek= *_i32(a,uint32(b)+176)
b2=ek
P:if b2!=0{goto e
}
Fn23008(m,l0)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
dD= *_i64(a,uint32(l0)+32)
hY= *_i64(a,uint32(l1)+8)
if dD!=hY{goto e
}
*_i32(a,uint32(b)+168)=0
a0=base.I32_wrap_i64(dD)
*_i32(a,uint32(b)+164)=a0
em= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+152)=em
ap= *_i32(a,uint32(l0)+116)
en= *_i32(a,uint32(ap)+60)
a1= *_i32(a,uint32(l0)+40)
b3=int32(*_u16(a,uint32(l0)+48))
if uint32(a1+b3)<=uint32(en){goto Q
}
R: *_i32(a,uint32(b)+104)=9116851
*_i32(a,uint32(b)+100)=82591
*_i32(a,uint32(b)+96)=8713303
b4=11
Fn22847(m,b4,9158234,b+96)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
d=b4
goto b
r:aV=Fn22964(m,S,aU,l0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
*_i32(a,uint32(b)+180)=aV
if aV!=0{d=aV
goto b
}
goto I
F:aU= *_i32(a,uint32(l0)+64)
S=bQ
S:if l0!=S{goto T
}
U:bR= *_i32(a,uint32(S)+24)
if bR!=0{S=bR
goto S
}
if l0==0{goto H
}
goto G
T:if aU==0{goto r
}
dJ= *_i32(a,uint32(S)+64)
if dJ==aU{goto r
}
goto U
a:return 0
J:aW=Fn23274(m,l0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
*_i32(a,uint32(b)+180)=aW
if aW&-17!=0{d=aW
goto b
}
goto K
e:c= *_i32(a,uint32(l0)+116)
ev= *_i32(a,uint32(c)+20)
if ev<0{goto V
}
W:a3= *_i32(a,uint32(o)+4)
f= *_i32(a,uint32(a3)+84)
if 128<=uint32(l2){goto X
}
F=int32(*_u8(a,uint32(c)+10))
eK=int32(*_u8(a,uint32(c)+1))
if eK!=0{goto Y
}
fo= *_i32(a,uint32(l1))
am= *_i64(a,uint32(l1)+8)
bn=base.I32_wrap_i64(am)
if uint32(bn)<=127{goto Z
}
h=F+f
k=base.I64_extend32_s(am)
if uint64(k)<=127{goto aa
}
if uint64(k)<=16383{goto ab
}
if uint64(k)<=72057594037927935{goto ac
}
*_u8(a,uint32(h)+8)=uint8(k)
bv=base.I32_wrap_i64(k)
w=128
fA=int32(uint32(bv)>>8)|w
*_u8(a,uint32(h)+7)=uint8(fA)
fB=int32(uint32(bv)>>15)|w
*_u8(a,uint32(h)+6)=uint8(fB)
fC=int32(uint32(bv)>>22)|w
*_u8(a,uint32(h)+5)=uint8(fC)
fD=base.I32_wrap_i64(int64(uint64(k)>>29))|w
*_u8(a,uint32(h)+4)=uint8(fD)
fE=base.I32_wrap_i64(int64(uint64(k)>>36))|w
*_u8(a,uint32(h)+3)=uint8(fE)
fF=base.I32_wrap_i64(int64(uint64(k)>>43))|w
*_u8(a,uint32(h)+2)=uint8(fF)
fG=base.I32_wrap_i64(int64(uint64(k)>>50))|w
*_u8(a,uint32(h)+1)=uint8(fG)
fH=base.I32_wrap_i64(int64(uint64(k)>>57))|w
*_u8(a,uint32(h))=uint8(fH)
cI=9
ad:aB=cI&255
h:q=bn
J=aB+F
x=bn
Z=fo
i:aC=J+f
cJ=int32(*_u16(a,uint32(c)+14))
if q<=cJ{goto ae
}
*_i32(a,uint32(b)+188)=0
bx=int32(*_u16(a,uint32(c)+16))
r= *_i32(a,uint32(c)+52)
fJ= *_i32(a,uint32(r)+40)
fK=base.I32_rem_u_s(q-bx,fJ-4)
cM=bx+fK
if cJ<cM{goto af
}
by=cM
ag:cN=by+J
bz=cN+4
aa=q
ab=by
s=x
K=aC
ac=Z
A=bO
cO=f+cN
s:if aa<ab{goto ah
}
l=ab
ai:if l<=s{goto aj
}
if 0<s{goto ak
}
if l==0{n=l
goto f
}
base.MemoryFill(m,K,int32(0),l)
n=l
f:bA=aa-n
if 0<bA{goto al
}
if A==0{e=bz
goto c
}
ag= *_i32(a,uint32(A)+72)
ga=int32(*_u8(a,uint32(ag)+28))
if ga&32==0{goto am
}
aL= *_i32(a,uint32(ag)+20)
gb= *_i32(a,uint32(aL)+144)
*_i32(a,uint32(aL)+144)=ag
*_i32(a,uint32(ag)+16)=gb
gc= *_i32(a,uint32(aL)+128)
*_i32(a,uint32(aL)+128)=gc-1
e=bz
c:c5=0
*_u16(a,uint32(l0)+50)=uint16(c5)
B=int32(*_u16(a,uint32(l0)+70))
c6= *_i32(a,uint32(b)+176)
if c6==c5{goto an
}
if 0<=c6{Q=B
goto j
}
gU=int32(*_u16(a,uint32(c)+24))
if gU==0{Q=B
goto j
}
df=B+1
*_u16(a,uint32(l0)+70)=uint16(df)
gV=int32(*_u8(a,uint32(l0)+1))
gW=gV&249
*_u8(a,uint32(l0)+1)=uint8(gW)
Q=df&65535
j:aN=e+2
gX= *_i32(a,uint32(c)+20)
if gX<aN{goto ao
}
R= *_i32(a,uint32(c)+72)
ai= *_i32(a,uint32(R)+20)
gZ=int32(*_u8(a,uint32(R)+28))
if gZ&4==0{goto t
}
g0= *_i32(a,uint32(ai)+28)
g1= *_i32(a,uint32(R)+24)
if uint32(g0)<uint32(g1){goto t
}
g2= *_i32(a,uint32(ai)+104)
if g2==0{goto ap
}
g3=Fn22942(m,R)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
aO=g3
u:if aO!=0{y=aO
goto d
}
ap:hb=int32(*_u8(a,uint32(c)+9))
aj= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+136)=0
hc=int32(*_u16(a,uint32(c)+18))
hd=int32(*_u16(a,uint32(c)+24))
ak=hc+hd<<1
C=hb+aj
he=int32(*_u8(a,uint32(C)+5))
hf=int32(*_u8(a,uint32(C)+6))
aP=he<<8|hf
if uint32(aP)<uint32(ak){goto aq
}
hi= *_i32(a,uint32(c)+52)
hj= *_i32(a,uint32(hi)+40)
if hj<aP{bI=75077
goto k
}
al=aP
ar:hk=int32(*_u8(a,uint32(C)+2))
if hk==0{goto as
}
if uint32(al)<uint32(ak+2){goto l
}
at:dk=Fn23304(m,c,e,b+136)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
if dk!=0{goto au
}
dl= *_i32(a,uint32(b)+136)
if dl!=0{y=dl
goto d
}
l:if al<aN+ak{goto av
}
dr=al
aw:aQ=dr-e
bF=8
hr=aQ<<(uint(bF)%32)|int32(uint32(aQ&65280)>>(uint(bF)%32))
*_u16(a,uint32(C)+5)=uint16(hr)
bG=aQ
ds=int32(uint32(aQ)>>(uint(bF)%32))
ax:hs= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=hs-aN&65535
if e!=0{goto ay
}
az:ht= *_i32(a,uint32(c)+64)
dt=1
aR=ht+Q<<(uint(dt)%32)
hu=int32(*_u16(a,uint32(c)+24))
du=(hu-Q)<<(uint(dt)%32)
if du!=0{goto aA
}
aB: *_u8(a,uint32(aR)+1)=uint8(bG)
*_u8(a,uint32(aR))=uint8(ds)
hv=int32(*_u16(a,uint32(c)+24))
dv=1
hw=hv+dv
*_u16(a,uint32(c)+24)=uint16(hw)
hx=int32(*_u8(a,uint32(c)+9))
dw=aj+hx
hy=int32(*_u8(a,uint32(dw)+4))
bH=hy+dv
*_u8(a,uint32(dw)+4)=uint8(bH)
if bH!=bH&255{goto aC
}
aD:hC= *_i32(a,uint32(c)+52)
hD=int32(*_u8(a,uint32(hC)+17))
if hD==0{goto v
}
*_i32(a,uint32(b)+136)=0
Fn23222(m,c,c,f,b+136)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
dy= *_i32(a,uint32(b)+136)
if dy!=0{y=dy
goto d
}
v:y=0
d:hH=int32(*_u8(a,uint32(c)+12))
if hH==0{d=y
goto b
}
hI=int32(*_u8(a,uint32(l0)+1))
hJ=hI&249
*_u8(a,uint32(l0)+1)=uint8(hJ)
bJ=Fn23306(m,l0)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
hL=1
*_u8(a,uint32(l0))=uint8(hL)
hM= *_i32(a,uint32(l0)+116)
dB=0
*_u8(a,uint32(hM)+12)=uint8(dB)
if l2&2==dB{d=bJ
goto b
}
if bJ!=0{d=bJ
goto b
}
Fn23215(m,l0)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
aS=0
hO= *_i32(a,uint32(l0)+112)
if hO==aS{aT=aS
goto m
}
hZ= *_i64(a,uint32(l1)+8)
bK=Fn22859(m,hZ)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
*_i32(a,uint32(l0)+16)=bK
if bK==0{goto aE
}
dC= *_i32(a,uint32(l1)+8)
if dC==0{aT=aS
goto m
}
hQ= *_i32(a,uint32(l1))
base.MemoryCopy(m,bK,hQ,dC)
aT=aS
m:hR=3
*_u8(a,uint32(l0))=uint8(hR)
h0= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+56)=h0
d=aT
goto b
L:dQ=int32(*_u8(a,uint32(o)+11))
if dQ==0{goto w
}
bU=0
*_u8(a,uint32(o)+11)=uint8(bU)
dR= *_i32(a,uint32(o)+4)
bV= *_i32(a,uint32(dR)+8)
if bV==bU{goto w
}
hS= *_i64(a,uint32(l1)+8)
dS= *_i32(a,uint32(l0)+64)
D=bV
aF:dT=int32(*_u8(a,uint32(D)+1))
if dT&16==0{goto n
}
dU=1
*_u8(a,uint32(o)+11)=uint8(dU)
dV= *_i32(a,uint32(D)+64)
if dV!=dS{goto n
}
hT= *_i64(a,uint32(D)+32)
if hT!=hS{goto n
}
dW=1
*_u8(a,uint32(D))=uint8(dW)
n:bW= *_i32(a,uint32(D)+24)
if bW!=0{D=bW
goto aF
}
w:dX=int32(*_u8(a,uint32(l0)+1))
if dX&2==0{goto x
}
hU= *_i64(a,uint32(l1)+8)
hV= *_i64(a,uint32(l0)+32)
if hU!=hV{goto x
}
dY=int32(*_u16(a,uint32(l0)+50))
if dY==0{goto e
}
dZ= *_i32(a,uint32(l0)+44)
d0= *_i32(a,uint32(l1)+32)
d1= *_i32(a,uint32(l1)+28)
if dZ!=d0+d1{goto e
}
d2=m.G0
E=d2-16
m.G0=E
an= *_i32(a,uint32(l0)+116)
d3= *_i32(a,uint32(an)+60)
aX= *_i32(a,uint32(l0)+40)
bX=int32(*_u16(a,uint32(l0)+48))
if uint32(aX+bX)<=uint32(d3){goto aG
}
aH: *_i32(a,uint32(E)+8)=9116851
*_i32(a,uint32(E)+4)=82591
*_i32(a,uint32(E))=8713303
bY=11
Fn22847(m,bY,9158234,E)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
aY=bY
y:m.G0=E+16
d=aY
goto b
x:if l3!=0{goto e
}
hW= *_i64(a,uint32(l1)+8)
aZ=Fn23284(m,l0,hW,int32(uint32(l2)>>3)&1,b+176)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(b)+180)=aZ
if aZ!=0{d=aZ
goto b
}
goto e
aI:d7= *_i32(a,uint32(l1)+32)
d8= *_i32(a,uint32(l1)+28)
bZ=d7+d8
if bX==bZ{goto aJ
}
eb=Fn23300(m,l0,l1)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
aY=eb
goto y
aG:d4= *_i32(a,uint32(an)+56)
d5=int32(*_u16(a,uint32(an)+18))
if uint32(d4+d5)<=uint32(aX){goto aI
}
goto aH
aJ:d9=Fn23299(m,an,aX,l1,0,bZ)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
aY=d9
goto y
M:b2=l3
goto P
N: *_i32(a,uint32(b)+136)=bT
b1=0
*_u8(a,uint32(b)+162)=uint8(b1)
*_u8(a,uint32(b)+158)=uint8(b1)
*_u16(a,uint32(b)+156)=uint16(b0)
ee= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+140)=ee
ef=Fn23268(m,l0,b+136,b+176)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
ao=ef
goto O
aK:if a0==b3{goto aL
}
et=Fn23300(m,l0,b+136)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
d=et
goto b
Q:eo= *_i32(a,uint32(ap)+56)
ep=int32(*_u16(a,uint32(ap)+18))
if uint32(eo+ep)<=uint32(a1){goto aK
}
goto R
aL:er=Fn23299(m,ap,a1,b+136,0,a0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
d=er
goto b
V:ew=int32(*_u8(a,uint32(l0)))
if 2<=uint32(ew){goto aM
}
a2=Fn23301(m,c)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(b)+180)=a2
if a2!=0{d=a2
goto b
}
goto W
aM: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=82795
*_i32(a,uint32(b))=8713303
b5=11
Fn22847(m,b5,9158234,b)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
d=b5
goto b
X: *_i32(a,uint32(b)+180)=0
b6= *_i32(a,uint32(a3)+88)
if b6<=3{goto aN
}
z=b6
b7=a3
aO:eB=int32(*_u8(a,uint32(b7)+17))
if eB==0{e=z
goto c
}
eC=int32(*_u16(a,uint32(c)+14))
if uint32(z)<=uint32(eC){e=z
goto c
}
eD= *_i32(a,uint32(c)+80)
m.T0[eD].(func(*base.Module,int32,int32,int32))(m,c,f,b+136)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
eF= *_i32(a,uint32(b)+148)
eG=int32(*_u16(a,uint32(b)+152))
if eF==eG{e=z
goto c
}
eH= *_i32(a,uint32(o)+4)
a4= *_i32(a,uint32(z+f-4))
b8=8
eI= *_i32(a,uint32(c)+4)
Fn23220(m,eH,int32(uint32((a4^base.I32_rotr(a4,int32(16)))&-16711936)>>(uint(b8)%32))^base.I32_rotr(a4,b8),3,eI,b+180)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
b9= *_i32(a,uint32(b)+180)
if b9==0{e=z
goto c
}
d=b9
goto b
aN:ez=0
*_u8(a,uint32(f)+3)=uint8(ez)
eA= *_i32(a,uint32(o)+4)
z=4
b7=eA
goto aO
Y:a5= *_i32(a,uint32(l1)+16)
aq= *_i32(a,uint32(l1)+28)
eL= *_i32(a,uint32(l1)+32)
p=aq+eL
if uint32(p)<=127{goto aP
}
i=F+f
if uint32(p)<=16383{goto aQ
}
t=base.I64_extend_i32_s(p)
if uint64(t)<=72057594037927935{goto aR
}
*_u8(a,uint32(i)+8)=uint8(t)
bd=base.I32_wrap_i64(t)
u=128
eX=int32(uint32(bd)>>8)|u
*_u8(a,uint32(i)+7)=uint8(eX)
eY=int32(uint32(bd)>>15)|u
*_u8(a,uint32(i)+6)=uint8(eY)
eZ=int32(uint32(bd)>>22)|u
*_u8(a,uint32(i)+5)=uint8(eZ)
e0=base.I32_wrap_i64(int64(uint64(t)>>29))|u
*_u8(a,uint32(i)+4)=uint8(e0)
e1=base.I32_wrap_i64(int64(uint64(t)>>36))|u
*_u8(a,uint32(i)+3)=uint8(e1)
e2=base.I32_wrap_i64(int64(uint64(t)>>43))|u
*_u8(a,uint32(i)+2)=uint8(e2)
e3=base.I32_wrap_i64(int64(uint64(t)>>50))|u
*_u8(a,uint32(i)+1)=uint8(e3)
e4=base.I32_wrap_i64(int64(uint64(t)>>57))|u
*_u8(a,uint32(i))=uint8(e4)
ck=9
aS:be=ck&255
z:au=be+F
g=f+au
j= *_i64(a,uint32(l1)+8)
if uint64(j)<=127{goto aT
}
if uint64(j)<=16383{goto aU
}
if uint64(j)<=72057594037927935{goto aV
}
*_u8(a,uint32(g)+8)=uint8(j)
bm=base.I32_wrap_i64(j)
v=128
fg=int32(uint32(bm)>>8)|v
*_u8(a,uint32(g)+7)=uint8(fg)
fh=int32(uint32(bm)>>15)|v
*_u8(a,uint32(g)+6)=uint8(fh)
fi=int32(uint32(bm)>>22)|v
*_u8(a,uint32(g)+5)=uint8(fi)
fj=base.I32_wrap_i64(int64(uint64(j)>>29))|v
*_u8(a,uint32(g)+4)=uint8(fj)
fk=base.I32_wrap_i64(int64(uint64(j)>>36))|v
*_u8(a,uint32(g)+3)=uint8(fk)
fl=base.I32_wrap_i64(int64(uint64(j)>>43))|v
*_u8(a,uint32(g)+2)=uint8(fl)
fm=base.I32_wrap_i64(int64(uint64(j)>>50))|v
*_u8(a,uint32(g)+1)=uint8(fm)
fn=base.I32_wrap_i64(int64(uint64(j)>>57))|v
*_u8(a,uint32(g))=uint8(fn)
cw=9
aW:q=p
J=cw+au
x=aq
Z=a5
goto i
aP: *_u8(a,uint32(F+f))=uint8(p)
be=1
goto z
aQ:eM=p&127
*_u8(a,uint32(i)+1)=uint8(eM)
eN=int32(uint32(p)>>7)|128
*_u8(a,uint32(i))=uint8(eN)
be=2
goto z
aR:eO=m.G0
T=eO-16
bL=t
U=1
a6=T+3
ar=0
aX:eP=base.I32_wrap_i64(bL)|128
*_u8(a,uint32(ar+(T+6)))=uint8(eP)
a7=1
a8=ar+a7
dE=int64(uint64(bL)>>7)
if dE!=0{bL=dE
U=U+a7
a6=a6+a7
ar=a8
goto aX
}
eQ=int32(*_u8(a,uint32(T)+6))
eR=eQ&127
*_u8(a,uint32(T)+6)=uint8(eR)
ca=U&3
cb=0
if 4<=uint32(U){goto aY
}
cg=ar
ch=cb
aZ:ba=i+ch
bb=T+6+cg
ci=ca
a0:eW=int32(*_u8(a,uint32(bb)))
*_u8(a,uint32(ba))=uint8(eW)
bc=1
cj=ci-bc
if cj!=0{ba=ba+bc
bb=bb-bc
ci=cj
goto a0
}
a1:ck=a8
goto aS
aY:G=a6
a9=cb
a2:as=i+a9
cc=3
eS=int32(*_u8(a,uint32(G+cc)))
*_u8(a,uint32(as))=uint8(eS)
cd=1
ce=2
eT=int32(*_u8(a,uint32(G+ce)))
*_u8(a,uint32(as+cd))=uint8(eT)
eU=int32(*_u8(a,uint32(G+cd)))
*_u8(a,uint32(as+ce))=uint8(eU)
eV=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(as+cc))=uint8(eV)
cf=4
at=a9+cf
if U&-4!=at{G=G-cf
a9=at
goto a2
}
if ca==0{goto a1
}
cg=at^ -1+a8
ch=at
goto aZ
aT: *_u8(a,uint32(g))=uint8(j)
q=p
J=au+1
x=aq
Z=a5
goto i
aU:cl=base.I32_wrap_i64(j)
e5=cl&127
*_u8(a,uint32(g)+1)=uint8(e5)
e6=int32(uint32(cl)>>7)|128
*_u8(a,uint32(g))=uint8(e6)
q=p
J=au+2
x=aq
Z=a5
goto i
aV:e7=m.G0
V=e7-16
bM=j
W=1
bf=V+3
av=0
a3:e8=base.I32_wrap_i64(bM)|128
*_u8(a,uint32(av+(V+6)))=uint8(e8)
bg=1
bh=av+bg
dF=int64(uint64(bM)>>7)
if dF!=0{bM=dF
W=W+bg
bf=bf+bg
av=bh
goto a3
}
e9=int32(*_u8(a,uint32(V)+6))
fa=e9&127
*_u8(a,uint32(V)+6)=uint8(fa)
cm=W&3
cn=0
if 4<=uint32(W){goto a4
}
cs=av
ct=cn
a5:bj=g+ct
bk=V+6+cs
cu=cm
a6:ff=int32(*_u8(a,uint32(bk)))
*_u8(a,uint32(bj))=uint8(ff)
bl=1
cv=cu-bl
if cv!=0{bj=bj+bl
bk=bk-bl
cu=cv
goto a6
}
a7:cw=bh
goto aW
a4:H=bf
bi=cn
a8:aw=g+bi
co=3
fb=int32(*_u8(a,uint32(H+co)))
*_u8(a,uint32(aw))=uint8(fb)
cp=1
cq=2
fc=int32(*_u8(a,uint32(H+cq)))
*_u8(a,uint32(aw+cp))=uint8(fc)
fd=int32(*_u8(a,uint32(H+cp)))
*_u8(a,uint32(aw+cq))=uint8(fd)
fe=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(aw+co))=uint8(fe)
cr=4
ax=bi+cr
if W&-4!=ax{H=H-cr
bi=ax
goto a8
}
if cm==0{goto a7
}
cs=ax^ -1+bh
ct=ax
goto a5
Z: *_u8(a,uint32(F+f))=uint8(am)
aB=1
goto h
aa: *_u8(a,uint32(h))=uint8(am)
aB=1
goto h
ab:cx=base.I32_wrap_i64(am)
fp=cx&127
*_u8(a,uint32(h)+1)=uint8(fp)
fq=int32(uint32(cx)>>7)|128
*_u8(a,uint32(h))=uint8(fq)
aB=2
goto h
ac:fr=m.G0
X=fr-16
bN=k
Y=1
bo=X+3
ay=0
a9:fs=base.I32_wrap_i64(bN)|128
*_u8(a,uint32(ay+(X+6)))=uint8(fs)
bp=1
bq=ay+bp
dG=int64(uint64(bN)>>7)
if dG!=0{bN=dG
Y=Y+bp
bo=bo+bp
ay=bq
goto a9
}
ft=int32(*_u8(a,uint32(X)+6))
fu=ft&127
*_u8(a,uint32(X)+6)=uint8(fu)
cy=Y&3
cz=0
if 4<=uint32(Y){goto ba
}
cE=ay
cF=cz
bb:bs=h+cF
bt=X+6+cE
cG=cy
bc:fz=int32(*_u8(a,uint32(bt)))
*_u8(a,uint32(bs))=uint8(fz)
bu=1
cH=cG-bu
if cH!=0{bs=bs+bu
bt=bt-bu
cG=cH
goto bc
}
bd:cI=bq
goto ad
ba:I=bo
br=cz
be:az=h+br
cA=3
fv=int32(*_u8(a,uint32(I+cA)))
*_u8(a,uint32(az))=uint8(fv)
cB=1
cC=2
fw=int32(*_u8(a,uint32(I+cC)))
*_u8(a,uint32(az+cB))=uint8(fw)
fx=int32(*_u8(a,uint32(I+cB)))
*_u8(a,uint32(az+cC))=uint8(fx)
fy=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(az+cA))=uint8(fy)
cD=4
aA=br+cD
if Y&-4!=aA{I=I-cD
br=aA
goto be
}
if cy==0{goto bd
}
cE=aA^ -1+bq
cF=aA
goto bb
ae:cK=q+J
if cK<=3{goto bf
}
bw=cK
bg:if x!=0{goto bh
}
bi:cL=q-x
if cL==0{e=bw
goto c
}
base.MemoryFill(m,x+aC,int32(0),cL)
e=bw
goto c
bf:fI=0
*_u8(a,uint32(q+aC))=uint8(fI)
bw=4
goto bg
bh:base.MemoryCopy(m,aC,Z,x)
goto bi
af:by=bx
goto ag
am:Fn22906(m,ag)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
e=bz
goto c
bj:Fn22906(m,af)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
d=N
goto b
ah:l=aa
goto ai
aj:if l==0{n=l
goto f
}
base.MemoryCopy(m,K,ac,l)
n=l
goto f
ak:if s==0{n=s
goto f
}
base.MemoryCopy(m,K,ac,s)
n=s
goto f
al:cP=s-n
cQ=n+ac
cR=ab-n
if cR!=0{aa=bA
ab=cR
s=cP
K=n+K
ac=cQ
goto s
}
*_i32(a,uint32(b)+184)=0
aD= *_i32(a,uint32(b)+188)
fL=int32(*_u8(a,uint32(r)+17))
if fL!=0{goto bk
}
cY=aD
bl:aF=Fn23211(m,r,b+184,b+188,cY,0)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
*_i32(a,uint32(b)+136)=aF
fU=int32(*_u8(a,uint32(r)+17))
if fU==0{goto A
}
if aF!=0{goto A
}
cZ= *_i32(a,uint32(b)+188)
if aD!=0{goto bm
}
c0=3
bn:Fn23220(m,r,cZ,c0,aD,b+136)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
aG= *_i32(a,uint32(b)+136)
if aG==0{aI=cZ
goto B
}
c1= *_i32(a,uint32(b)+184)
if c1==0{N=aG
goto o
}
ad= *_i32(a,uint32(c1)+72)
fW=int32(*_u8(a,uint32(ad)+28))
if fW&32==0{goto bo
}
aH= *_i32(a,uint32(ad)+20)
fX= *_i32(a,uint32(aH)+144)
*_i32(a,uint32(aH)+144)=ad
*_i32(a,uint32(ad)+16)=fX
fY= *_i32(a,uint32(aH)+128)
*_i32(a,uint32(aH)+128)=fY-1
N=aG
o:if A==0{d=N
goto b
}
af= *_i32(a,uint32(A)+72)
f4=int32(*_u8(a,uint32(af)+28))
if f4&32==0{goto bj
}
aK= *_i32(a,uint32(af)+20)
f5= *_i32(a,uint32(aK)+144)
*_i32(a,uint32(aK)+144)=af
*_i32(a,uint32(af)+16)=f5
f6= *_i32(a,uint32(aK)+128)
*_i32(a,uint32(aK)+128)=f6-1
d=N
goto b
bk:cS= *(*int32)(unsafe.Add(a,_consts[50]))
L=aD
C:aE=L+1
if 2<=uint32(aE){goto bp
}
cW=0
bq:if cW==aE{L=aE
goto C
}
fR= *_i32(a,uint32(r)+36)
fS=base.I32_div_u_s(cS,fR)
if L==fS{L=aE
goto C
}
cX=L+1
*_i32(a,uint32(b)+188)=cX
cY=cX
goto bl
bp:bB=1
cT=L-bB
fM= *_i32(a,uint32(r)+40)
fN=base.I32_div_u_s(fM,int32(5))
fO=base.I32_rem_u_s(cT,fN+bB)
cU=cT-fO
fP= *_i32(a,uint32(r)+36)
fQ=base.I32_div_u_s(cS,fP)
if cU+bB==fQ{goto br
}
cV=2
bs:cW=cV+cU
goto bq
br:cV=3
goto bs
p:bC= *_i32(a,uint32(b)+184)
c3= *_i32(a,uint32(bC)+56)
*_i32(a,uint32(c3))=0
f8= *_i32(a,uint32(r)+40)
c4=4
f9= *_i32(a,uint32(bC)+56)
aa=bA
ab=f8-c4
s=cP
K=f9+c4
ac=cQ
A=bC
cO=c3
goto s
bt:Fn22906(m,ae)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
goto p
bo:Fn22906(m,ad)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
N=aG
goto o
B:c2=8
*_i32(a,uint32(cO))=int32(uint32((aI^base.I32_rotr(aI,int32(16)))&-16711936)>>(uint(c2)%32))^base.I32_rotr(aI,c2)
if A==0{goto p
}
ae= *_i32(a,uint32(A)+72)
f0=int32(*_u8(a,uint32(ae)+28))
if f0&32==0{goto bt
}
aJ= *_i32(a,uint32(ae)+20)
f1= *_i32(a,uint32(aJ)+144)
*_i32(a,uint32(aJ)+144)=ae
*_i32(a,uint32(ae)+16)=f1
f2= *_i32(a,uint32(aJ)+128)
*_i32(a,uint32(aJ)+128)=f2-1
goto p
A:if aF!=0{N=aF
goto o
}
fZ= *_i32(a,uint32(b)+188)
aI=fZ
goto B
bm:c0=4
goto bn
an:gf=int32(*_u16(a,uint32(c)+24))
if uint32(gf)<=uint32(B){goto bu
}
O= *_i32(a,uint32(c)+72)
ah= *_i32(a,uint32(O)+20)
gh=int32(*_u8(a,uint32(O)+28))
if gh&4==0{goto D
}
gi= *_i32(a,uint32(ah)+28)
gj= *_i32(a,uint32(O)+24)
if uint32(gi)<uint32(gj){goto D
}
gk= *_i32(a,uint32(ah)+104)
if gk==0{goto bv
}
gl=Fn22942(m,O)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
aM=gl
E:if aM!=0{d=aM
goto b
}
bv:gu= *_i32(a,uint32(c)+56)
gv=int32(*_u16(a,uint32(c)+26))
gw= *_i32(a,uint32(c)+64)
c9=gw+B<<1
gx=int32(*_u8(a,uint32(c9)))
gy=int32(*_u8(a,uint32(c9)+1))
P=gu+gv&(gx<<8|gy)
gz=int32(*_u8(a,uint32(c)+8))
if gz==0{goto bw
}
bx:gB= *_i32(a,uint32(c)+80)
m.T0[gB].(func(*base.Module,int32,int32,int32))(m,c,P,b+136)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD= *_i32(a,uint32(b)+148)
gE=int32(*_u16(a,uint32(b)+152))
if gD!=gE{goto by
}
da=0
bz:gH=int32(*_u8(a,uint32(l0)+1))
gI=gH&251
*_u8(a,uint32(l0)+1)=uint8(gI)
*_i32(a,uint32(b)+180)=da
db=int32(*_u16(a,uint32(b)+154))
if e!=db{goto q
}
gJ= *_i32(a,uint32(b)+148)
gK=int32(*_u16(a,uint32(b)+152))
if gJ!=gK{goto q
}
gL= *_i32(a,uint32(o)+4)
gM=int32(*_u8(a,uint32(gL)+17))
if gM!=0{goto bA
}
bB:gO= *_i32(a,uint32(c)+56)
gP=int32(*_u8(a,uint32(c)+9))
if uint32(P)<uint32(gO+gP+10){goto bC
}
gR= *_i32(a,uint32(c)+60)
if uint32(gR)<uint32(P+e){goto bD
}
if e!=0{goto bE
}
bF:d=0
goto b
bu: *_i32(a,uint32(b)+88)=9116851
*_i32(a,uint32(b)+84)=82837
*_i32(a,uint32(b)+80)=8713303
c7=11
Fn22847(m,c7,9158234,b+80)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
d=c7
goto b
D:c8= *_i32(a,uint32(ah)+44)
if c8!=0{d=c8
goto b
}
gn= *_i32(a,uint32(ah)+156)
gp= *_i32(a,uint32(ah)+168)
if uint32(gp)<uint32(gn){goto bG
}
gs=Fn22944(m,O)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
aM=gs
goto E
bG:gq=Fn22943(m,O)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
aM=gq
goto E
bw:gA= *_i32(a,uint32(P))
*_i32(a,uint32(f))=gA
goto bx
by:gF=Fn23302(m,c,P,b+136)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
da=gF
goto bz
q:Fn23303(m,c,B,db,b+180)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
de= *_i32(a,uint32(b)+180)
if de==0{Q=B
goto j
}
d=de
goto b
bA:gN=int32(*_u16(a,uint32(c)+16))
if uint32(gN)<=uint32(e){goto q
}
goto bB
bC: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=82864
*_i32(a,uint32(b)+16)=8713303
dc=11
Fn22847(m,dc,9158234,b+16)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
d=dc
goto b
bD: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=82867
*_i32(a,uint32(b)+32)=8713303
dd=11
Fn22847(m,dd,9158234,b+32)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
d=dd
goto b
bE:base.MemoryCopy(m,P,f,e)
goto bF
k: *_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=bI
*_i32(a,uint32(b)+64)=8713303
dA=11
Fn22847(m,dA,9158234,b- -64)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
y=dA
goto d
bH: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=75094
*_i32(a,uint32(b)+48)=8713303
dz=11
Fn22847(m,dz,9158234,b+48)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
y=dz
goto d
ao:bD=int32(*_u8(a,uint32(c)+12))
dg=1
gY=bD+dg
*_u8(a,uint32(c)+12)=uint8(gY)
*_i32(a,uint32(c+bD<<2)+36)=f
*_u16(a,uint32(c+bD<<(uint(dg)%32))+28)=uint16(Q)
goto v
t:dh= *_i32(a,uint32(ai)+44)
if dh!=0{y=dh
goto d
}
g5= *_i32(a,uint32(ai)+156)
g6= *_i32(a,uint32(ai)+168)
if uint32(g6)<uint32(g5){goto bI
}
g9=Fn22944(m,R)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
aO=g9
goto u
bI:g7=Fn22943(m,R)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
aO=g7
goto u
aq:di=75074
if aP!=0{bI=di
goto k
}
dj=65536
hg= *_i32(a,uint32(c)+52)
hh= *_i32(a,uint32(hg)+40)
if hh==dj{al=dj
goto ar
}
bI=di
goto k
as:hl=int32(*_u8(a,uint32(C)+1))
if hl==0{goto l
}
if uint32(ak+2)<=uint32(al){goto at
}
goto l
au:bE=dk-aj
if bE<=ak{goto bH
}
bG=bE
ds=int32(uint32(bE)>>8)
goto ax
av:dm=4
hn= *_i32(a,uint32(c)+20)
dn=hn-aN
if dm<=dn{goto bJ
}
do=dn
bK:dp=Fn23305(m,c,do)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if dp!=0{y=dp
goto d
}
hp=int32(*_u8(a,uint32(C)+6))
hq=int32(*_u8(a,uint32(C)+5))
dq=1
dr=(hp|hq<<8-dq)&65535+dq
goto aw
bJ:do=dm
goto bK
ay:base.MemoryCopy(m,bG+aj,f,e)
goto az
aA:base.MemoryCopy(m,aR+2,aR,du)
goto aB
aC:hz=int32(*_u8(a,uint32(c)+9))
dx=aj+hz
hA=int32(*_u8(a,uint32(dx)+3))
hB=hA+1
*_u8(a,uint32(dx)+3)=uint8(hB)
goto aD
aE:aT=7
goto m
}
func Fn23715(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,fa,aG,T,t,fb,cC,fc,fd,fe,ff,cD,fg,ap,U,cE int32
var fh,aH,fi,cF,ac,aq,ad,fj,cG,fk,fl,fm,ar,cH,cI,fn int32
var fo,aI,aJ,cJ,cK,cL,cM,a9,cN,cO,cP,cQ,ba,bb,ae,fp int32
var fq,cR,as,cS,fr,cT,L,cU,fs,V,ft,cV,af,fu,bc,cW int32
var cX,F,cY,bd,be,bf,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8 int32
var c9,da,aK,db,dc,dd,de,bg,aL,bh,aM,bi,aN,df,dg,dh int32
var di,ag,bj,dj,bk,dk,dl,dm,dn,do,bl,dp,dq,dr,aO,bm int32
var bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,ds,W,ah,i,G int32
var fv,fw,at,au,fx,fy,c,av,aP,j,dt,fz,fA,aw,n,fB int32
var du,k,fC,dv,dw,dx,dy,fD,dz,dA,fE,bO,dB,fF,u,v int32
var fG,fH,z,X,A,fI,fJ,d,fK,dC,fL,fM,fN,fO,H,dD int32
var dE,fP,fQ,fR,aQ,dF,dG,dH,bP,dI,dJ,dK,dL,bQ,fS,dM int32
var dN,aR,dO,dP,dQ,bR,dR,dS,dT,dU,bS,fT,dV,bT,dW,dX int32
var dY,dZ,d0,d1,d2,aS,aT,fU,d3,bU,d4,d5,d6,fV,d7,d8 int32
var ax,Y,Z,fW,fX,bV,N,I,bW,o,d9,fY,ea,fZ,eb,bX int32
var ec,ed,ee,ef,f0,f1,f2,eg,eh,f3,f4,f5,f6,f7,f8,bY int32
var p,B,f9,ga,gb,ei,ej,ek,O,aU,ay,aV,bZ,b0,gc,el int32
var em,en,ai,az,aW,eo,b1,b2,ep,eq,gd,er,aj,aA,aX,aY int32
var es,aZ,et,eu,ge,e,f,g,h,ev,P,aB,ew,ak,J,al int32
var am,b3,an,a0,b4,b5,b6,b7,b8,b9,ex,ca,cb,ey,cc,ez int32
var cd,ce,cf,cg,ch,eA,eB,eC,eD,eE,ci,eF,eG,a1,Q,eH int32
var eI,eJ,eK,eL,eM,gf,gg,cj,ck,cl,eN,eO,gh,b,cm,q int32
var R,w,l,cn,gi,gj,gk,eP,gl,gm,gn,gp,gq,gr,gs,eQ int32
var gt,r,a2,x,gu,gv,eR,gw,eS,eT,eU,eV,gx,gy,eW,gz int32
var gA,gB,gC,gD,C,y,gE,gF,eX,gG,gH,gI,gJ,gK,gL,gM int32
var gN,gO,D,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1 int32
var g2,g3,g4,g5,s,ao,a3,g6,E,g7,g8,g9,ha,hb,hc,hd int32
var he,hf,hg,hh,hi,hj,hk,hl,hm,hn,K int32
var a4,aC,aa,ab,ho,eY,aD,aE,eZ,co,hp,aF,a5,hq,cp,e0 int64
var hr,cq,cr,e1,a6,cs,e2,ct,e3,cu,cv,cw,e4,a7,cx,e5 int64
var cy,e6,cz,cA,e7,a8,cB,e8,e9,hs,ht,hu,hv,hw,hx,hy int64
_,_,_,_,_=fU,g0,g2,hi,hk
S=0
fa=m.G0
aG=fa-16
m.G0=aG
T= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(l0)+44))
if uint32(t)<2{L=1
goto m
}
if t==2{L=5
goto m
}
fb= *_i32(a,uint32(T)+40)
if fb!=0{L=1
goto m
}
if uint32(t)<4{goto h
}
cC=int32(*_u8(a,uint32(l0)+48))
if cC&16!=0{goto h
}
fc= *_i32(a,uint32(T))
fd=int32(*_u8(a,uint32(fc)+83))
if fd&32!=0{goto h
}
fe=cC|16
*_u8(a,uint32(l0)+48)=uint8(fe)
ff= *_i32(a,uint32(l0)+4)
cD=ff+8
fg= *_i32(a,uint32(l0)+60)
ap=fg
U=S
a4=1
aC=0
H:cE=cD+U*48
fh=int32(*_u8(a,uint32(cE)+12))
if fh&34!=0{goto I
}
if ap!=0{ac=ap
goto r
}
as=0
aF=aC
i:cS=U+1
if cS!=t{ap=as
U=cS
a4=a4<<1
aC=aF
goto H
}
h:fr=int32(*_u8(a,uint32(l0)+48))
if fr&32!=0{goto J
}
cT=12
K:L=cT
m:if l1==0{V=S
goto s
}
cU= *_i32(a,uint32(l0)+8)
if cU==0{V=S
goto s
}
fs= *_i32(a,uint32(cU))
V=fs
s:ft= *_i32(a,uint32(T))
cV=t<<2
af=Fn22872(m,ft,base.I64_extend_i32_s((V+L*(cV+32))<<1))
a=m.M
fu=m.ExcPending
if fu!=0{goto b
}
if af==0{K=aG
goto d
}
bc=1
cW=V<<(uint(bc)%32)
cX=L<<5
F=af+cX
a5=0
*_i64(a,uint32(F)+24)=a5
*_i64(a,uint32(F)+16)=a5
*_i64(a,uint32(F)+8)=a5
*_i64(a,uint32(F))=a5
cY=L<<(uint(bc)%32)|bc
bd=af+24
be=cX+F
L: *_i32(a,uint32(bd))=be
bf=cV+be
cZ=1
c0=cY-cZ
if uint32(cZ)<uint32(c0){cY=c0
bd=bd+32
be=bf
goto L
}
if V==0{goto M
}
if cW!=0{goto N
}
O:if t!=0{goto P
}
c4=V
Q: *_u8(a,uint32(F)+22)=uint8(c4)
c5=48
c6=int32(*_i16(a,uint32(T)+16))
if c5<=c6{goto R
}
c7=c6
S:c8=bf
c9=c7
T: *_u16(a,uint32(F)+16)=uint16(c9)
if t==0{goto U
}
da=10
aK=1
db=L-aK
dc=t-aK
dd=l0
de=l1
bg=af
aL=af
bh=t
aM=aG
bi=F
aN=T
df=L
dg=V
dh=S
di=c8
ag=S
bj=dc
dj=S
bk=aK
dk=S
dl=l1-da
dm=db& -2
dn=db&aK
do=base.B2i32(da<l1)
bl=dc
V:if bk<=0{goto W
}
dr=0
aO=dd
bm=de
bn=bi
bo=aL
bp=bh
bq=bg
br=aM
bs=bi
bt=aN
bu=dr
bv=df
bw=dg
bx=dh
by=di
bz=ag
bA=bj
bB=ag<<2
bC=dj
bD=bk
bE=base.B2i32(ag==bl)
bF=dk
bG=dr
bH=dl
bI=dm
bJ=dn
bK=do
bL=bl
bM=bg+84
bN=ag&65535
X:ds= *_i32(a,uint32(aO)+60)
if ds!=0{goto Y
}
P=aO
aB=bm
ew=bn
ak=bo
J=bp
al=bq
am=br
b3=bs
an=bt
a0=bu
b4=bv
b5=bw
b6=bx
b7=by
b8=bz
b9=bA
ex=bB
ca=bC
cb=bD
ey=bE
cc=bF
ez=bG
cd=bH
ce=bI
cf=bJ
cg=bK
ch=bL
eA=bM
eB=bN
Z:eC=ez+1
if eC!=cb{aO=P
bm=aB
bn=ew+32
bo=ak
bp=J
bq=al
br=am
bs=b3
bt=an
bu=a0
bv=b4
bw=b5
bx=b6
by=b7
bz=b8
bA=b9
bB=ex
bC=ca
bD=cb
bE=ey
bF=cc
bG=eC
bH=cd
bI=ce
bJ=cf
bK=cg
bL=ch
bM=eA
bN=eB
goto X
}
eD=1
eE=b8+eD
if eE!=J{dd=P
de=aB
bg=b3
aL=ak
bh=J
aM=am
bi=al
aN=an
df=b4
dg=b5
dh=b6
di=b7
ag=eE
bj=b9-eD
dj=ca
bk=a0
dk=cc
dl=cd
dm=ce
dn=cf
do=cg
bl=ch
goto V
}
if a0==0{s=ak
ao=am
a3=an
goto n
}
ci= *_i32(a,uint32(P)+4)
eF= *_i32(a,uint32(al)+24)
eG=0
if J!=1{goto aa
}
ck=eG
ab:cl=P+760+ck*96
eN= *_i32(a,uint32(eF+ck<<2))
*_i32(a,uint32(cl)+84)=eN
eO=int32(*_u8(a,uint32(eN)+16))
*_u8(a,uint32(cl)+64)=uint8(eO)
gh= *_i32(a,uint32(ci+eO*48)+24)
*_i32(a,uint32(cl)+4)=gh
b=P
cm=aB
q=ak
R=J
w=al
l=am
cn=an
t:gi=int32(*_u16(a,uint32(b)+40))
if gi&384!=256{goto j
}
if cm==0{goto j
}
gj=int32(*_u8(a,uint32(b)+47))
if gj!=0{goto j
}
gk= *_i32(a,uint32(b)+12)
eP=R-1
gl= *_i32(a,uint32(w)+24)
gm= *_i32(a,uint32(gl+eP<<2))
gn=Fn23737(m,b,gk,w,128,eP&65535,gm,l+8)
a=m.M
gp=m.ExcPending
if gp!=0{goto b
}
gq= *_i32(a,uint32(b)+12)
gr= *_i32(a,uint32(gq))
if gn!=gr{goto j
}
gs=2
*_u8(a,uint32(b)+47)=uint8(gs)
j:eQ=int32(*_u8(a,uint32(b)+48))
gt=eQ&251
*_u8(a,uint32(b)+48)=uint8(gt)
r= *_i32(a,uint32(b)+8)
if r==0{goto f
}
a2=int32(*_i8(a,uint32(w)+22))
*_u8(a,uint32(b)+45)=uint8(a2)
x=int32(*_u16(a,uint32(b)+40))
if x&128!=0{goto ac
}
hw= *_i64(a,uint32(w)+8)
*_i64(a,uint32(b)+72)=hw
if a2<=0{goto ad
}
if a2!=1{C=x
y=r
goto c
}
if x&3==0{C=x
y=r
goto c
}
if R==0{C=x
y=r
goto c
}
gD=eQ|4
*_u8(a,uint32(b)+48)=uint8(gD)
C=x
y=r
c:if C&512==0{goto f
}
if R==0{goto f
}
gE= *_i32(a,uint32(y))
gF=int32(*_i8(a,uint32(b)+45))
if gE!=gF{goto f
}
*_i64(a,uint32(l)+8)=0
eX=R-1
gG= *_i32(a,uint32(w)+24)
gH= *_i32(a,uint32(gG+eX<<2))
gI=Fn23737(m,b,y,w,0,eX,gH,l+8)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto b
}
gK= *_i32(a,uint32(b)+8)
gL= *_i32(a,uint32(gK))
if gI!=gL{goto f
}
hy= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+72)=hy
gM=int32(*_u8(a,uint32(b)+48))
gN=gM|8
*_u8(a,uint32(b)+48)=uint8(gN)
f:gO=int32(*_u16(a,uint32(w)+16))
*_u16(a,uint32(b)+50)=uint16(gO)
D= *_i32(a,uint32(cn))
if D==0{goto u
}
gP= *_i32(a,uint32(D)+356)
if uint32(gP)<=uint32(q){goto v
}
gQ= *_i32(a,uint32(D)+348)
if uint32(gQ)<=uint32(q){goto ae
}
gS= *_i32(a,uint32(D)+352)
if uint32(q)<uint32(gS){goto v
}
gT= *_i32(a,uint32(D)+336)
*_i32(a,uint32(q))=gT
*_i32(a,uint32(D)+336)=q
K=l
d:m.G0=K+16
return
r:aq=ac
ad=0
aa=0
ab=aC
af:fj=int32(*_u8(a,uint32(aq)+16))
cG=cD+fj*48
fk=int32(*_u8(a,uint32(cG)+12))
if fk&34==0{goto ag
}
cI=ad
eZ=aa
co=ab
ah:if cI<3{as=ac
aF=co
goto i
}
fn=int32(*_u8(a,uint32(l0)+48))
fo=fn|32
*_u8(a,uint32(l0)+48)=uint8(fo)
aI=ac
aJ=32768
ai:cJ=int32(*_u8(a,uint32(aI)+16))
if uint32(U)<=uint32(cJ){goto aj
}
a9=aJ
ak:cN= *_i32(a,uint32(aI)+56)
if cN!=0{aI=cN
aJ=a9
goto ai
}
cO=a9
al:cP=32767
cQ=base.I32_extend16_s(cO)+1
if cP<=cQ{goto am
}
ba=cQ
an:if ba<= -32768{goto ao
}
bb=ba
ap:ae=ac
aq:hp= *_i64(a,uint32(ae)+8)
if hp&eZ==0{goto o
}
fp=int32(*_u16(a,uint32(ae)+44))
if fp!=0{goto o
}
fq=int32(*_i16(a,uint32(ae)+20))
if base.I32_extend16_s(bb)<=fq{goto o
}
*_u16(a,uint32(ae)+20)=uint16(bb)
o:cR= *_i32(a,uint32(ae)+56)
if cR!=0{ae=cR
goto aq
}
as=ac
aF=co
goto i
I:if uint32(t)<uint32(U+3){goto h
}
if ap==0{goto ar
}
aH=ap
as:fi=int32(*_u8(a,uint32(aH)+16))
if uint32(U&255)<uint32(fi){ac=aH
goto r
}
cF= *_i32(a,uint32(aH)+56)
if cF!=0{aH=cF
goto as
}
as=0
aF=aC
goto i
ar:as=0
aF=aC
goto i
ag:ho= *_i64(a,uint32(aq))
if ho&a4==0{ar=ad
aD=aa
aE=ab
goto p
}
eY= *_i64(a,uint32(aq)+8)
if eY&(aa|ab)!=0{ar=ad
aD=aa
aE=ab
goto p
}
fl= *_i32(a,uint32(cG)+8)
fm= *_i32(a,uint32(cE)+8)
if fl==fm{goto at
}
ar=ad+1
aD=eY|aa
aE=ab
p:cH= *_i32(a,uint32(aq)+56)
if cH!=0{aq=cH
ad=ar
aa=aD
ab=aE
goto af
}
cI=ar
eZ=aD
co=aE
goto ah
at:ar=ad
aD=aa
aE=a4|ab
goto p
aj:if uint32(U)<uint32(cJ){cO=aJ
goto al
}
cK=int32(*_i16(a,uint32(aI)+20))
cL=base.I32_extend16_s(aJ)
if cL<cK{goto au
}
cM=cL
av:a9=cM
goto ak
au:cM=cK
goto av
am:ba=cP
goto an
ao:bb= -32768
goto ap
J:cT=18
goto K
b:return
M:c1=48
c2=int32(*_i16(a,uint32(T)+16))
if c1<=c2{goto aw
}
c3=c2
ax:c8=0
c9=c3
goto T
aw:c3=c1
goto ax
N:base.MemoryFill(m,bf,int32(0),cW)
goto O
P:c4= -1
goto Q
R:c7=c5
goto S
n:Fn22913(m,a3,8712459,0)
a=m.M
g6=m.ExcPending
if g6!=0{goto b
}
E= *_i32(a,uint32(a3))
if E==0{goto w
}
g7= *_i32(a,uint32(E)+356)
if uint32(g7)<=uint32(s){goto x
}
g8= *_i32(a,uint32(E)+348)
if uint32(g8)<=uint32(s){goto ay
}
ha= *_i32(a,uint32(E)+352)
if uint32(s)<uint32(ha){goto x
}
hb= *_i32(a,uint32(E)+336)
*_i32(a,uint32(s))=hb
*_i32(a,uint32(E)+336)=s
K=ao
goto d
U:b=l0
cm=l1
q=af
R=t
w=F
l=aG
cn=T
goto t
W:if ag+1==bh{s=aL
ao=aM
a3=aN
goto n
}
dp=bj
az:dq=dp-1
if dq!=0{dp=dq
goto az
}
s=aL
ao=aM
a3=aN
goto n
Y:W=aO
ah=bm
i=ds
G=bn
fv=bo
fw=bp
at=bq
au=br
fx=bs
fy=bt
c=bu
av=bv
aP=bw
j=bx
dt=by
fz=bz
fA=bA
aw=bB
n=bC
fB=bD
du=bE
k=bF
fC=bG
dv=bH
dw=bI
dx=bJ
dy=bK
fD=bL
dz=bM
dA=bN
aA:hq= *_i64(a,uint32(i))
cp= *_i64(a,uint32(G))
if hq&(cp^-1)!=0{e=c
f=j
g=n
h=k
goto a
}
e0= *_i64(a,uint32(i)+8)
if e0&cp!=0{e=c
f=j
g=n
h=k
goto a
}
fE=int32(*_u8(a,uint32(i)+41))
bO=int32(*_i16(a,uint32(G)+16))
if bO<3{goto aB
}
dB=0
aC:if dB!=0{e=c
f=j
g=n
h=k
goto a
}
fF=int32(*_u16(a,uint32(i)+20))
u=base.I32_extend16_s(bO+fF)
v=int32(*_i16(a,uint32(i)+18))
if v==0{z=u
goto e
}
if u<=v{goto aD
}
if v+49<u{z=u
goto e
}
if v+31<u{goto aE
}
fH=int32(*_u8(a,uint32(u-v)+uint32(_consts[51])))
z=u+fH
e:X=base.I32_extend16_s(z)
A=int32(*_i16(a,uint32(G)+20))
if A<=X{goto aF
}
if X+49<A{d=A
goto g
}
if X+31<A{goto aG
}
fJ=int32(*_u8(a,uint32(A-X)+uint32(_consts[51])))
d=A+fJ
g:fK=int32(*_u16(a,uint32(i)+22))
dC=int32(*_i8(a,uint32(G)+22))
if dC<0{goto aH
}
hr= *_i64(a,uint32(G)+8)
*_i64(a,uint32(au)+8)=hr
H=dC
aI:if H<0{goto y
}
if aP<=H{goto y
}
dD=dt+H<<1
dE=int32(*_u16(a,uint32(dD)))
if dE!=0{ax=dE
goto aJ
}
fP= *_i32(a,uint32(W)+16)
fQ= *_i32(a,uint32(fP)+20)
fR= *_i32(a,uint32(fQ))
aQ=base.I32_div_s(fR+59,int32(30))
cq=base.I64_extend_i32_s(aQ)
if 8<=uint32(aQ){goto aK
}
if uint32(aQ)<2{dM=0
goto aL
}
dK=40
ct=cq
aM:e3=ct<<1
dL=dK-10
if uint64(ct)<4{dK=dL
ct=e3
goto aM
}
bQ=dL
cu=e3
z:fS=int32(*_u16(a,uint32(base.I32_wrap_i64(cu)&7<<1)+uint32(_consts[52])))
dM=bQ+fS-10
aL:dN=dM+ah
if H!=0{goto aN
}
bT=dN
aO:dW=int32(*_u16(a,uint32(W)+40))
if dW&16384!=0{goto aP
}
if int32(uint32(dW&256)>>8)!=0{goto aQ
}
d0=ah
aR:if dy!=0{goto aS
}
d1=ah
aT:d2=bT
aS=d1
aU:if base.I32_extend16_s(aS)<11{d7=0
goto aV
}
cA=base.I64_extend_i32_u(aS)&65535
aT=aS&65535
if 255<uint32(aT){goto aW
}
bU=40
a8=cA
aX:if 16<=uint64(a8){goto aY
}
d6=bU
e9=a8
aZ:fV=int32(*_u16(a,uint32(base.I32_wrap_i64(e9)&7<<1)+uint32(_consts[52])))
d7=d6+fV-43
aV:d8=d7+d2
*_u16(a,uint32(dD))=uint16(d8)
ax=d8
aJ:Y=base.I32_extend16_s(d)
Z=base.I32_extend16_s(ax)
if Z<=Y{goto a0
}
if Y+49<Z{bV=ax
goto A
}
if Y+31<Z{goto a1
}
fX=int32(*_u8(a,uint32(Z-Y)+uint32(_consts[51])))
bV=ax+fX
A:N=d
I=bV+3
k:bW=base.I32_extend16_s(bO+fK)
if 0<c{goto a2
}
a3:fZ=base.B2i32(c<av)
if c<av{bX=c
goto B
}
if base.I32_extend16_s(j)<base.I32_extend16_s(I){e=c
f=j
g=n
h=k
goto a
}
eb=65535
if I&eb!=j&eb{bX=k
goto B
}
if base.I32_extend16_s(n)<=base.I32_extend16_s(N){e=c
f=j
g=n
h=k
goto a
}
bX=k
B:p=at+bX<<5
B=fZ+c
l:ht= *_i64(a,uint32(i)+8)
hu= *_i64(a,uint32(G))
*_i64(a,uint32(p))=ht|hu
*_u8(a,uint32(p)+22)=uint8(H)
*_u16(a,uint32(p)+20)=uint16(N)
*_u16(a,uint32(p)+18)=uint16(I)
*_u16(a,uint32(p)+16)=uint16(bW)
hv= *_i64(a,uint32(au)+8)
*_i64(a,uint32(p)+8)=hv
if aw!=0{goto a4
}
a5:gb= *_i32(a,uint32(p)+24)
*_i32(a,uint32(gb+aw))=i
if B<av{e=B
f=j
g=n
h=k
goto a
}
ei=int32(*_u16(a,uint32(at)+16))
ej=int32(*_u16(a,uint32(at)+18))
if uint32(av)<2{goto a6
}
ek=0
O=dz
aU=ek
ay=ej
aV=ei
bZ=ek
a7:b0=int32(*_i16(a,uint32(O-34)))
if base.I32_extend16_s(ay)<b0{goto a8
}
el=65535
if b0&el!=ay&el{ai=ay
az=aV
aW=bZ
goto C
}
em=int32(*_i16(a,uint32(O-32)))
if em<=base.I32_extend16_s(aV){ai=ay
az=aV
aW=bZ
goto C
}
en=em
a9:ai=b0
az=en
aW=aU+1
C:eo=2
b1=aU+eo
b2=int32(*_i16(a,uint32(O-eo)))
if b2<=base.I32_extend16_s(ai){goto ba
}
gd=int32(*_u16(a,uint32(O)))
er=gd
bb:aj=b2
aA=er
aX=b1
D:aY=O- -64
if b1!=dw{O=aY
aU=b1
ay=aj
aV=aA
bZ=aX
goto a7
}
if dx==0{goto q
}
es=aU+3
aZ=int32(*_i16(a,uint32(aY-34)))
if aZ<=base.I32_extend16_s(aj){goto bc
}
ge=int32(*_i16(a,uint32(aY-32)))
e=B
f=aZ
g=ge
h=es
a:ev= *_i32(a,uint32(i)+56)
if ev!=0{i=ev
c=e
j=f
n=g
k=h
goto aA
}
P=W
aB=ah
ew=G
ak=fv
J=fw
al=at
am=au
b3=fx
an=fy
a0=e
b4=av
b5=aP
b6=f
b7=dt
b8=fz
b9=fA
ex=aw
ca=g
cb=fB
ey=du
cc=h
ez=fC
cd=dv
ce=dw
cf=dx
cg=dy
ch=fD
eA=dz
eB=dA
goto Z
aB:dB=fE&64
goto aC
aD:if u+49<v{goto bd
}
if u+31<v{goto be
}
fG=int32(*_u8(a,uint32(v-u)+uint32(_consts[51])))
z=v+fG
goto e
bd:z=v
goto e
be:z=v+1
goto e
aE:z=u+1
goto e
aF:if A+49<X{goto bf
}
if A+31<X{goto bg
}
fI=int32(*_u8(a,uint32(X-A)+uint32(_consts[51])))
d=z+fI
goto g
bf:d=z
goto g
bg:d=z+1
goto g
aG:d=A+1
goto g
aH: *_i64(a,uint32(au)+8)=0
fL= *_i32(a,uint32(W)+8)
fM=int32(*_u16(a,uint32(W)+40))
fN=Fn23737(m,W,fL,G,fM,dA,i,au+8)
a=m.M
fO=m.ExcPending
if fO!=0{goto b
}
H=fN
goto aI
aW:fU=base.B2i32(4095<uint32(aT))
if 4095<uint32(aT){goto bh
}
e7=int64(uint64(cA)>>4)
bi:if 4095<uint32(aT){goto bj
}
d3=80
bk:bU=d3
a8=e7
goto aX
y:N=d-2
I=d
goto k
aK:dF=40
if 256<=uint32(aQ){goto bl
}
bP=dF
a6=cq
bm:if uint64(a6)<16{bQ=bP
cu=a6
goto z
}
dI=bP
cs=a6
bn:e2=int64(uint64(cs)>>1)
dJ=dI+10
if 31<uint64(cs){dI=dJ
cs=e2
goto bn
}
bQ=dJ
cu=e2
goto z
bl:dG=dF
cr=cq
bo:e1=int64(uint64(cr)>>4)
dH=dG+40
if 4095<uint64(cr){dG=dH
cr=e1
goto bo
}
bP=dH
a6=e1
goto bm
aN:aR=base.I32_div_s((aP-H)*100,aP)
cv=base.I64_extend_i32_s(aR)
if 8<=uint32(aR){goto bp
}
if uint32(aR)<2{dV=65470
goto bq
}
dT=40
cy=cv
br:e6=cy<<1
dU=dT-10
if uint64(cy)<4{dT=dU
cy=e6
goto br
}
bS=dU
cz=e6
E:fT=int32(*_u16(a,uint32(base.I32_wrap_i64(cz)&7<<1)+uint32(_consts[52])))
dV=bS+fT-76
bq:bT=dV+dN
goto aO
bp:dO=40
if 256<=uint32(aR){goto bs
}
bR=dO
a7=cv
bt:if uint64(a7)<16{bS=bR
cz=a7
goto E
}
dR=bR
cx=a7
bu:e5=int64(uint64(cx)>>1)
dS=dR+10
if 31<uint64(cx){dR=dS
cx=e5
goto bu
}
bS=dS
cz=e5
goto E
bs:dP=dO
cw=cv
bv:e4=int64(uint64(cw)>>4)
dQ=dP+40
if 4095<uint64(cw){dP=dQ
cw=e4
goto bv
}
bR=dQ
a7=e4
goto bt
aP:if H!=0{goto bw
}
dX=10
bx:dY=int32(*_i16(a,uint32(W)+42))
if dY<ah{goto by
}
dZ=ah
bz:d2=bT+dX
aS=dZ
goto aU
bw:dX=16
goto bx
by:dZ=dY
goto bz
aQ:d0=dv
goto aR
aS:d1=d0
goto aT
bh:e7=int64(uint64(cA)>>8)
goto bi
bj:d3=120
goto bk
aY:d4=bU
cB=a8
bA:d5=d4+10
e8=int64(uint64(cB)>>1)
if 31<uint64(cB){d4=d5
cB=e8
goto bA
}
d6=d5
e9=e8
goto aZ
a0:if Z+49<Y{bV=d
goto A
}
if!(Z+31<Y){fW=int32(*_u8(a,uint32(Y-Z)+uint32(_consts[51])))
N=d
I=d+fW+3
goto k
}
N=d
I=d+4
goto k
a1:N=d
I=ax+4
goto k
F:ec=int32(*_i16(a,uint32(o+18)))
if ec<base.I32_extend16_s(I){e=c
f=j
g=n
h=k
goto a
}
ed=65535
if ec&ed!=I&ed{p=o
B=c
goto l
}
ee=int32(*_i16(a,uint32(o+16)))
if ee<bW{e=c
f=j
g=n
h=k
goto a
}
if ee!=bW{p=o
B=c
goto l
}
ef=o+20
f0=int32(*_i16(a,uint32(ef)))
if f0<base.I32_extend16_s(N){e=c
f=j
g=n
h=k
goto a
}
f1=int32(*_u16(a,uint32(ef)))
if f1!=N&65535{p=o
B=c
goto l
}
f2= *_i32(a,uint32(o+24))
eg= *_i32(a,uint32(f2+aw))
eh=1
f3=int32(*_u8(a,uint32(i)+41))
if f3&2==0{bY=eh
goto G
}
f4=int32(*_u8(a,uint32(eg)+41))
if f4&2==0{bY=eh
goto G
}
f5= *_i32(a,uint32(i)+32)
f6=int32(*_i16(a,uint32(f5)+48))
f7= *_i32(a,uint32(eg)+32)
f8=int32(*_i16(a,uint32(f7)+48))
bY=base.B2i32(f8<=f6)
G:if bY!=0{e=c
f=j
g=n
h=k
goto a
}
p=o
B=c
goto l
a2:o=at
d9=c
bB:hs= *_i64(a,uint32(o))
if cp|e0==hs{goto bC
}
bD:ea=d9-1
if ea!=0{o=o+32
d9=ea
goto bB
}
goto a3
bC:fY=int32(*_u8(a,uint32(o+22)))
if 0<=base.I32_extend8_s(fY^H){goto F
}
if du!=0{goto F
}
goto bD
a4:f9= *_i32(a,uint32(p)+24)
ga= *_i32(a,uint32(G)+24)
base.MemoryCopy(m,f9,ga,aw)
goto a5
a6:e=B
f=ej
g=ei
h=0
goto a
a8:gc=int32(*_u16(a,uint32(O-32)))
en=gc
goto a9
ba:ep=65535
if b2&ep!=ai&ep{aj=ai
aA=az
aX=aW
goto D
}
eq=int32(*_i16(a,uint32(O)))
if eq<=base.I32_extend16_s(az){aj=ai
aA=az
aX=aW
goto D
}
er=eq
goto bb
q:e=B
f=aj
g=aA
h=aX
goto a
bc:et=65535
if aZ&et!=aj&et{goto q
}
eu=int32(*_i16(a,uint32(aY-32)))
if eu<=base.I32_extend16_s(aA){goto q
}
e=B
f=aZ
g=eu
h=es
goto a
aa:a1=eF
Q=P
eH=eG
bE:eI= *_i32(a,uint32(a1))
*_i32(a,uint32(Q+844))=eI
eJ=int32(*_u8(a,uint32(eI)+16))
*_u8(a,uint32(Q+824))=uint8(eJ)
eK= *_i32(a,uint32(a1+4))
*_i32(a,uint32(Q+940))=eK
eL=int32(*_u8(a,uint32(eK)+16))
*_u8(a,uint32(Q+920))=uint8(eL)
eM=48
gf= *_i32(a,uint32(ci+eJ*eM)+24)
*_i32(a,uint32(Q+764))=gf
gg= *_i32(a,uint32(ci+eL*eM)+24)
*_i32(a,uint32(Q+860))=gg
cj=eH+2
if J&254!=cj{a1=a1+8
Q=Q+192
eH=cj
goto bE
}
if J&1==0{b=P
cm=aB
q=ak
R=J
w=al
l=am
cn=an
goto t
}
ck=cj
goto ab
ac:gu= *_i32(a,uint32(r))
if gu!=a2{C=x
y=r
goto c
}
gv=2
*_u8(a,uint32(b)+47)=uint8(gv)
C=x
y=r
goto c
ad:eR=0
*_u8(a,uint32(b)+45)=uint8(eR)
if R==eR{C=x
y=r
goto c
}
gw= *_i32(a,uint32(w)+24)
eS=R-1
eT= *_i32(a,uint32(gw+eS<<2))
eU= *_i32(a,uint32(eT)+40)
if eU&4096!=0{C=x
y=r
goto c
}
eV=260
if eU&eV==eV{C=x
y=r
goto c
}
*_i64(a,uint32(l)+8)=0
gx=Fn23737(m,b,r,w,2048,eS,eT,l+8)
a=m.M
gy=m.ExcPending
if gy!=0{goto b
}
eW= *_i32(a,uint32(b)+8)
gz= *_i32(a,uint32(eW))
if gx==gz{goto bF
}
bG:gC=int32(*_u16(a,uint32(b)+40))
C=gC
y=eW
goto c
bF:hx= *_i64(a,uint32(l)+8)
*_i64(a,uint32(b)+72)=hx
gA=int32(*_u8(a,uint32(b)+48))
gB=gA|4
*_u8(a,uint32(b)+48)=uint8(gB)
goto bG
u:gW= *(*int32)(unsafe.Add(a,_consts[53]))
if gW!=0{goto bH
}
bI:g4= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[g4].(func(*base.Module,int32))(m,q)
a=m.M
g5=m.ExcPending
if g5!=0{goto b
}
K=l
goto d
v:gU= *_i32(a,uint32(D)+528)
if gU==0{goto u
}
Fn22852(m,D,q)
a=m.M
gV=m.ExcPending
if gV!=0{goto b
}
K=l
goto d
ae:gR= *_i32(a,uint32(D)+344)
*_i32(a,uint32(q))=gR
*_i32(a,uint32(D)+344)=q
K=l
goto d
bH:gX= *(*int32)(unsafe.Add(a,_consts[55]))
gY=m.T0[gX].(func(*base.Module,int32)int32)(m,q)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto b
}
g0=28166848
g1= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=g1-gY
g2=28166884
g3= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=g3-1
goto bI
w:he= *(*int32)(unsafe.Add(a,_consts[53]))
if he!=0{goto bJ
}
bK:hm= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[hm].(func(*base.Module,int32))(m,s)
a=m.M
hn=m.ExcPending
if hn!=0{goto b
}
K=ao
goto d
x:hc= *_i32(a,uint32(E)+528)
if hc==0{goto w
}
Fn22852(m,E,s)
a=m.M
hd=m.ExcPending
if hd!=0{goto b
}
K=ao
goto d
ay:g9= *_i32(a,uint32(E)+344)
*_i32(a,uint32(s))=g9
*_i32(a,uint32(E)+344)=s
K=ao
goto d
bJ:hf= *(*int32)(unsafe.Add(a,_consts[55]))
hg=m.T0[hf].(func(*base.Module,int32)int32)(m,s)
a=m.M
hh=m.ExcPending
if hh!=0{goto b
}
hi=28166848
hj= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=hj-hg
hk=28166884
hl= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=hl-1
goto bK
}
func Fn24218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var hy,hz,hA,b,dA,hB,hC,hD,dB,hE,hF,hG,hH,hI,ay,hJ int32
var J,dC,hK,hL,bi,g,hM,bj,bk,bl,hN,dD,dE,hO,dF,hP int32
var hQ,hR,dG,hS,hT,p,hU,h,d,Y,hV,dH,bm,hW,dI,hX int32
var hY,bn,hZ,h0,h1,dJ,az,dK,h2,dL,h3,h4,h5,h6,h7,dM int32
var h8,dN,h9,dO,dP,ia,ib,ic,bo,bp,id,bq,dQ,br,ie,dR int32
var dS,bs,ig,bt,aA,dT,ih,ii,dU,ij,ik,bu,dV,il,im,in int32
var dW,dX,dY,aB,bv,io,ip,iq,bw,bx,ir,is,dZ,d0,it,iu int32
var d1,by,d2,iv,bz,bA,iw,ix,bB,iy,iz,aC,aD,Z,d3,d4 int32
var d5,iA,d6,bC,aa,bD,bE,d7,bF,bG,d8,bH,d9,ab,ea,eb int32
var ec,iB,bI,bJ,ac,iC,bK,iD,iE,iF,ed,bL,ee,c,iG,ef int32
var iH,i,e,ad,iI,eg,bM,iJ,eh,iK,iL,bN,iM,iN,iO,ei int32
var aE,ej,iP,ek,iQ,iR,iS,iT,iU,el,iV,em,iW,en,eo,iX int32
var iY,iZ,bO,bP,i0,bQ,ep,bR,i1,eq,er,bS,i2,bT,aF,es int32
var i3,i4,et,i5,i6,bU,eu,i7,i8,i9,ev,ew,ex,aG,bV,ja int32
var jb,jc,bW,bX,jd,je,ey,ez,jf,jg,eA,bY,eB,jh,bZ,b0 int32
var ji,jj,b1,jk,jl,aH,aI,ae,eC,eD,eE,jm,eF,b2,af,b3 int32
var b4,eG,b5,b6,eH,b7,eI,ag,eJ,eK,eL,jn,b8,b9,ah,jo int32
var ca,jp,jq,jr,js,jt,f,ai,ju,eM,cb,jv,eN,jw,jx,cc int32
var jy,jz,jA,eO,aJ,eP,jB,eQ,jC,jD,jE,jF,jG,eR,jH,eS int32
var jI,eT,eU,jJ,jK,jL,cd,ce,jM,cf,eV,cg,jN,eW,eX,ch int32
var jO,ci,aK,eY,jP,jQ,eZ,jR,jS,cj,e0,jT,jU,jV,e1,e2 int32
var e3,aL,ck,jW,jX,jY,cl,cm,jZ,j0,e4,e5,j1,j2,e6,cn int32
var e7,j3,co,cp,j4,j5,cq,j6,j7,aM,aN,aj,e8,e9,fa,j8 int32
var fb,cr,ak,cs,ct,fc,cu,cv,fd,cw,fe,al,ff,fg,fh,j9 int32
var cx,cy,am,ka,cz,kb,kc,kd,ke,fi,fj,kf,cA,fk,kg,fl int32
var kh,ki,kj,kk,kl,an,km,kn,ko,kp,kq,kr,ks,kt,ku,kv int32
var fm,kw,kx,ky,fn,fo,kz,kA,cB,kB,kC,kD,kE,kF,kG,kH int32
var kI,kJ,kK,aO,fp,fq,cC,kL,kM,fr,ao,kN,fs,ft,kO,cD int32
var kP,kQ,kR,kS,cE,fu,kT,kU,fv,fw,kV,K,kW,fx,fy,kX int32
var cF,kY,kZ,k0,k1,fz,k2,k3,k4,k5,k6,L,N,k7,k8,k9 int32
var la,ap,aq,lb,lc,ld,le,lf,lg,lh,li,lj,lk,y,z,o int32
var ll,lm,ln,cG,lo,fA,lp,lq,lr,ls,lt,cH,fB,lu,fC,lv int32
var lw,lx,ly,lz,ar,lA,lB,lC,lD,lE,lF,lG,lH,lI,lJ,cI int32
var fD,lK,lL,lM,lN,lO,lP,lQ,lR,lS,lT,lU,lV,aP,lW,q int32
var cJ,as,aQ,fE,cK,lX,lY,cL,lZ,l7,cM,fF,cN,l8,l9,fG int32
var ma,mb,mc,fH,fI,md,me,aR,fJ,cO,cP,mf,mg,mh,fK,mi int32
var fL,mj,fM,mk,fN,fO,fP,fQ,fR,fS,r,ml,mm,mn,mo,mp int32
var mq,mr,ms,mt,mu,mv,mw,mx,my,mz,mA,mB,fT,mC,cQ,aS int32
var fU,fV,mD,s,mE,mF,mG,mH,mI,mJ,mK,mL,mM,mN,mO,mP int32
var mQ,mR,mS,mT,mU,mV,mW,mX,aT,aU,mY,fW,fX,mZ,cR,m0 int32
var m1,m2,m3,m4,cS,m5,m6,m7,m8,m9,na,nb,nc,nd,ne,fY int32
var aV,aW,nf,ng,fZ,aX,nh,f0,ni,cT,nj,nk,nl,nm,nn,no int32
var np,nq,nr,ns,nt,O,nu,f1,nv,n,nw,nx,ny,nz,nA,aY int32
var f2,f3,nB,nC,nD,nE,nF,f4,nG,nH,f5,nI,f6,nJ,nK,nL int32
var nM,nN,at,nO,nP,nQ,nR,nS,nT,nU,nV,nW,nX,f7,nY,nZ int32
var n0,n1,n2,n3,n4,n5,n6,n7,n8,n9,aZ,t,oa,ob,f8,f9 int32
var oc,od,u,oe,ga,gb,au int32
var a0,av,gc,gd,cU,ge,a1,gf,gg,cV,a2,gh,cW,gi,cX,cY int64
var gj,gk,gl,A,P,cZ,gm,gn,gp,c0,c1,a3,c2,gq,gr,v int64
var of,og,oh,oi,gs,gt,gu,a4,gv,c3,gw,gx,B,gy,gz,a5 int64
var c4,c5,gA,c6,Q,c7,C,gB,gC,R,j,a6,aw,gD,gE,c8 int64
var gF,a7,gG,gH,c9,a8,gI,da,gJ,db,dc,gK,gL,gM,D,S int64
var dd,gN,gO,gP,de,df,a9,dg,gQ,gR,w,oj,ok,ol,om,gS int64
var gT,gU,ba,gV,dh,gW,gX,E,gY,gZ,bb,di,dj,g0,dk,T int64
var dl,F,g1,g2,U,k,bc,ax,g3,g4,dm,g5,bd,g6,g7,dn int64
var be,g8,do,g9,dp,dq,ha,hb,hc,G,V,dr,hd,he,hf,ds int64
var dt,bf,du,hg,hh,x,on,oo,op,oq,hi,hj,hk,bg,hl,dv int64
var hm,hn,H,ho,hp,bh,dw,dx,hq,dy,W,dz,I,hr,hs,X int64
var l,or,ht,hu,hv,hw,hx int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hE,hG,kq,ks,kF,kH,lf,lh,lE,lG,lP,lR,mw,my,mP,mR
_,_,_,_,_,_,_,_=m9,nb,no,nq,nS,nU,n4,n6
hy=m.G0
hz=m.G4
if hy-hz<65536{goto aM
}
hA=m.G0
b=hA-400
m.G0=b
if uint32(l2-104)<=4294967197{goto aN
}
dB=1
*_i32(a,uint32(b)+336)=dB
hE=Fn23079(m,l0,dB,b+336)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
hG=Fn23079(m,l0,2,0)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
hI= *_i32(a,uint32(l3)+4)
ay=Fn37997(m,hI)
a=m.M
hJ= *_i32(a,uint32(l3)+8)
J=Fn37997(m,hJ)
a=m.M
dC=7
hK=Fn22857(m)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
if hK!=0{au=dC
goto t
}
bi=ay+J<<1+512
g=Fn22859(m,base.I64_extend_i32_u(bi))
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if g==0{au=dC
goto t
}
if bi!=0{goto aO
}
aP:bj=g+504
*_i32(a,uint32(g)+32)=bj
bk=1
bl=bj+ay+bk
*_i32(a,uint32(g)+36)=bl
*_i32(a,uint32(g)+40)=J+bl+bk
*_i32(a,uint32(g))=27920416
*_i32(a,uint32(g)+44)=bk
*_u8(a,uint32(g)+22)=uint8(base.B2i32(l1!=0))
if ay!=0{goto aQ
}
aR:dD=0
dE=base.B2i32(J==dD)
if dE==dD{goto aS
}
aT:dF=0
if dE==dF{goto aU
}
aV:hR= *_i32(a,uint32(g)+40)
dG=hR+J
hS=int32(*(*uint16)(unsafe.Add(a,_consts[58])))
*_u16(a,uint32(dG)+4)=uint16(hS)
hT= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(dG))=hT
p=Fn22876(m,l0)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
h= *_i32(a,uint32(l3)+12)
d=b+352
a0=0
av=1
Y=int32(*_u8(a,uint32(h)))
hV=int32(*_u8(a,uint32(Y)+uint32(_consts[60])))
switch hV{case 0:goto aW
case 1:goto aX
case 2,27:B=av
goto i
case 3:goto L
case 4,5:goto aY
case 6:goto aZ
case 7:goto a0
case 8:goto a1
case 9:goto a2
case 10:goto a3
case 11:goto a4
case 12:goto a5
case 13:goto a6
case 14:goto a7
case 15:goto a8
case 16:goto a9
case 17:goto ba
case 18:goto bb
case 19:goto bc
case 20:goto bd
case 21:goto be
case 22:goto bf
case 23:goto bg
case 24:goto bh
case 25:goto bi
case 26:goto bj
default:case 29:goto bk
case 30:goto bl
}
*_i32(a,uint32(d))=186
e:R=1
m:j=R
b: *_u32(a,uint32(b)+320)=uint32(j)
*_i32(a,uint32(b)+324)=h
Fn22868(m,p,9188113,b+320)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
ed=l2-4
bL=l3+16
bm:ee=int32(*_u16(a,uint32(g)+26))
c= *_i32(a,uint32(bL))
iG=int32(*_u8(a,uint32(c)))
if iG==43{goto bn
}
if ee&65535!=0{fj=1
goto bo
}
js=int32(*_u8(a,uint32(g)+21))
jt=js+1
*_u8(a,uint32(g)+21)=uint8(jt)
f=b+352
bc=0
ax=1
ai=int32(*_u8(a,uint32(c)))
ju=int32(*_u8(a,uint32(ai)+uint32(_consts[60])))
switch ju{case 0:goto bp
case 1:goto bq
case 2,27:H=ax
goto j
case 3:goto M
case 4,5:goto br
case 6:goto bs
case 7:goto bt
case 8:goto bu
case 9:goto bv
case 10:goto bw
case 11:goto bx
case 12:goto by
case 13:goto bz
case 14:goto bA
case 15:goto bB
case 16:goto bC
case 17:goto bD
case 18:goto bE
case 19:goto bF
case 20:goto bG
case 21:goto bH
case 22:goto bI
case 23:goto bJ
case 24:goto bK
case 25:goto bL
case 26:goto bM
default:case 29:goto bN
case 30:goto bO
}
*_i32(a,uint32(f))=186
f:X=1
n:l=X
c: *_u32(a,uint32(b)+304)=uint32(l)
*_i32(a,uint32(b)+308)=c
kd= *_i32(a,uint32(base.B2i32(l1!=dF)<<2)+uint32(_consts[61]))
Fn22868(m,p,kd,b+304)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
bP:fi=ed-1
if fi!=0{ed=fi
bL=bL+4
goto bm
}
fj=0
bo:Fn22868(m,p,9359906,0)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
cA=7
if p==0{u=cA
goto k
}
if p==27912880{u=cA
goto k
}
fk= *_i32(a,uint32(p)+4)
if fk==0{goto z
}
kg= *_i32(a,uint32(p)+16)
fl=0
*_u8(a,uint32(fk+kg))=uint8(fl)
kh= *_i32(a,uint32(p)+12)
if kh==fl{goto z
}
ki=int32(*_u8(a,uint32(p)+21))
if ki&4!=0{goto z
}
kj=Fn22875(m,p)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
an=kj
bQ:km= *(*int32)(unsafe.Add(a,_consts[53]))
if km!=0{goto bR
}
bS:ku= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[ku].(func(*base.Module,int32))(m,p)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
if an==0{u=cA
goto k
}
if fj!=0{goto bT
}
fm=Fn23075(m,l0,an)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
if fm==0{goto bU
}
kx=Fn22924(m,l0)
a=m.M
ky=m.ExcPending
if ky!=0{goto a
}
fn=fm
fo=kx
bV: *_i32(a,uint32(b)+272)=fo
kz=Fn22877(m,8635152,b+272)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
*_i32(a,uint32(l5))=kz
cB=fn
bW:kB= *(*int32)(unsafe.Add(a,_consts[53]))
if kB!=0{goto bX
}
bY:kJ= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[kJ].(func(*base.Module,int32))(m,an)
a=m.M
kK=m.ExcPending
if kK!=0{goto a
}
if cB!=0{u=cB
goto k
}
aO=int32(*_u8(a,uint32(g)+21))
fp=int32(uint32(aO)>>1)
*_u8(a,uint32(g)+20)=uint8(fp)
if fp==0{cC=2
goto N
}
if 10<uint32(aO){cC=3
goto N
}
fq=1
if aO&fq==0{goto bZ
}
cC=fq
N:kL= *_i32(a,uint32(cC<<2)+uint32(_consts[62]))
f8=kL
f9=0
b0: *_i32(a,uint32(b)+16)=f8
oc=Fn22877(m,8635152,b+16)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
*_i32(a,uint32(l5))=oc
u=f9
k:Fn24222(m,g)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
ga=1
if uint32(u)<=uint32(ga){goto b1
}
gb=u
b2:au=gb
t:m.G0=b+400
return au
aM:base.Wasm_trap_unreachable()
for{}
aN:if 5<l2{goto b3
}
dA=8
b4:hB= *_i32(a,uint32(dA)+uint32(_consts[62]))
*_i32(a,uint32(b))=hB
hC=Fn22877(m,8635152,b)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
*_i32(a,uint32(l5))=hC
au=1
goto t
b3:dA=12
goto b4
a:return 0
aO:base.MemoryFill(m,g,int32(0),bi)
goto aP
aQ:hN= *_i32(a,uint32(l3)+4)
base.MemoryCopy(m,bj,hN,ay)
goto aR
aS:hO= *_i32(a,uint32(l3)+8)
base.MemoryCopy(m,bl,hO,J)
goto aT
aU:hP= *_i32(a,uint32(g)+40)
hQ= *_i32(a,uint32(l3)+8)
base.MemoryCopy(m,hP,hQ,J)
goto aV
o:iC=int32(*_u8(a,uint32(ac&255)+uint32(_consts[63])))
if iC&70==0{R=C
goto m
}
*_i32(a,uint32(d))=186
bK=base.I32_wrap_i64(C)+h+1
gB=C
b5:gC=gB+1
iD=int32(*_u8(a,uint32(bK)))
iE=int32(*_u8(a,uint32(iD)+uint32(_consts[63])))
if iE&70!=0{bK=bK+1
gB=gC
goto b5
}
R=gC
goto m
A:aC=0
a5=a0
aD=dP
Z=dO
b6:if uint32((aD-58)&255)<=245{goto b7
}
d5=Z
b8:iA=int32(*_u8(a,uint32(aC+(h+1))))
aC=aC+1
a5=a5+1
aD=iA
Z=d5
goto b6
i:bB=h+base.I32_wrap_i64(B)
gy=B-1
b9:gz=gy+1
iy=int32(*_u8(a,uint32(bB)))
iz=int32(*_u8(a,uint32(iy)+uint32(_consts[63])))
if iz&70!=0{bB=bB+1
gy=gz
goto b9
}
*_i32(a,uint32(d))=60
j=gz
goto b
O: *_i32(a,uint32(d))=110
goto e
bk: *_i32(a,uint32(d))=186
j=0
goto b
bl:iw=int32(*_u8(a,uint32(h)+1))
if iw!=187{B=av
goto i
}
ix=int32(*_u8(a,uint32(h)+2))
if ix!=191{B=av
goto i
}
*_i32(a,uint32(d))=184
j=3
goto b
aW:iu=int32(*_u8(a,uint32(h)+1))
if iu!=39{B=av
goto i
}
*_i32(a,uint32(d))=155
d1=h+1
gu=1
ca:a4=gu+1
by=d1+1
d2=int32(*_u8(a,uint32(by)))
iv=int32(*_u8(a,uint32(d2)+uint32(_consts[63])))
if iv&8!=0{d1=by
gu=a4
goto ca
}
if d2==39{goto cb
}
cc: *_i32(a,uint32(d))=186
bz=by
c3=a4
cd:bA=int32(*_u8(a,uint32(bz)))
if bA==0{goto P
}
if bA==39{goto P
}
bz=bz+1
c3=c3+1
goto cd
aX:ij=int32(*_u8(a,uint32(h)+1))
ik=int32(*_u8(a,uint32(ij)+uint32(_consts[60])))
if 2<uint32(ik){B=av
goto i
}
bu=h+2
gr=1
ce:v=gr+1
dV=int32(*_u8(a,uint32(bu)))
il=int32(*_u8(a,uint32(dV)+uint32(_consts[60])))
if uint32(il)<3{bu=bu+1
gr=v
goto ce
}
im=int32(*_u8(a,uint32(dV)+uint32(_consts[63])))
if im&70!=0{goto cf
}
*_i32(a,uint32(d))=60
in=int32(*_u8(a,uint32(h+base.I32_wrap_i64(v)-1)))
of=int64(*_u8(a,uint32(in)+uint32(_consts[64])))
dW=int32(*_u8(a,uint32(h)))
og=int64(*_u8(a,uint32(dW)+uint32(_consts[64])))
oh=base.I64_rem_s(v^(of*3^og<<2),int64(127))
dX=int32(*_u8(a,uint32(base.I32_wrap_i64(oh))+uint32(_consts[65])))
if dX!=0{goto cg
}
Q:j=v
goto b
aY: *_i32(a,uint32(d))=157
dR=int32(*_u8(a,uint32(h)+1))
if dR==0{goto ch
}
dS=dR
A=1
P=a0
ci:bs=dS&255
ig=int32(*_u8(a,uint32(bs)+uint32(_consts[63])))
if ig&70!=0{goto cj
}
if bs!=40{goto R
}
if P<=0{goto R
}
bt=h+base.I32_wrap_i64(A)+1
cZ=A+1
ck:aA=int32(*_u8(a,uint32(bt)))
if aA==0{goto cl
}
gm=cZ+1
if aA!=41{goto cm
}
cn:if aA==41{R=gm
goto m
}
cl: *_i32(a,uint32(d))=186
j=cZ
goto b
aZ: *_i32(a,uint32(d))=157
br=h+1
gk=a0
co:gl=gk+1
ie=int32(*_u8(a,uint32(br)))
if 246<=uint32((ie-58)&255){br=br+1
gk=gl
goto co
}
R=gl
goto m
cp:bq=h+1
cY=1
cq:dQ=int32(*_u8(a,uint32(bq)))
if dQ==0{goto cr
}
gj=cY+1
if dQ!=93{bq=bq+1
cY=gj
goto cq
}
*_i32(a,uint32(d))=60
j=gj
goto b
L:dO=156
*_i32(a,uint32(d))=dO
dP=int32(*_u8(a,uint32(h)))
if dP!=48{goto A
}
ia=int32(*_u8(a,uint32(h)+1))
if ia|32!=120{goto A
}
ib=int32(*_u8(a,uint32(h)+2))
ic=int32(*_u8(a,uint32(ib)+uint32(_consts[63])))
if ic&8==0{goto A
}
bo=h+3
cX=3
cs:bp=int32(*_u8(a,uint32(bo)))
id=int32(*_u8(a,uint32(bp)+uint32(_consts[63])))
if id&8==0{goto ct
}
cu:bo=bo+1
cX=cX+1
goto cs
bj:h9=int32(*_u8(a,uint32(h)+1))
if 245<uint32((h9-58)&255){goto L
}
*_i32(a,uint32(d))=142
goto e
cv:if Y==39{goto cw
}
*_i32(a,uint32(d))=60
j=a2
goto b
S: *_i32(a,uint32(d))=186
j=gi
goto b
cx:cV=1
dM=dH
cy:if Y==dM&255{goto cz
}
gh=cV
cA:cW=gh+1
dN=int32(*_u8(a,uint32(h+base.I32_wrap_i64(cW))))
if dN!=0{cV=cW
dM=dN
goto cy
}
gi=cW
goto S
bi: *_i32(a,uint32(d))=115
goto e
bh: *_i32(a,uint32(d))=103
goto e
bg: *_i32(a,uint32(d))=25
goto e
a3:h7=int32(*_u8(a,uint32(h)+1))
if h7!=124{goto cB
}
*_i32(a,uint32(d))=112
j=2
goto b
a8:h6=int32(*_u8(a,uint32(h)+1))
if h6!=61{goto cC
}
*_i32(a,uint32(d))=53
j=2
goto b
a6:h5=int32(*_u8(a,uint32(h)+1))
switch h5-61{case 0:goto cD
case 1:goto cE
default:}
*_i32(a,uint32(d))=55
goto e
a5:h4=int32(*_u8(a,uint32(h)+1))
switch h4-60{case 0:goto cF
case 1:goto cG
case 2:goto cH
default:}
*_i32(a,uint32(d))=57
goto e
a7: *_i32(a,uint32(d))=54
h3=int32(*_u8(a,uint32(h)+1))
if h3==61{goto cI
}
gg=1
cJ:j=gg
goto b
bf: *_i32(a,uint32(d))=111
goto e
a9:h1=int32(*_u8(a,uint32(h)+1))
if h1!=42{goto O
}
dJ=int32(*_u8(a,uint32(h)+2))
if dJ==0{goto O
}
az=h+3
a1=3
dK=dJ
cK:if dK&255==42{goto cL
}
cM:dL=int32(*_u8(a,uint32(az)))
if dL==0{gf=a1
goto T
}
az=az+1
a1=a1+1
dK=dL
goto cK
be: *_i32(a,uint32(d))=109
goto e
bd: *_i32(a,uint32(d))=107
goto e
bc: *_i32(a,uint32(d))=1
goto e
bb: *_i32(a,uint32(d))=23
goto e
ba: *_i32(a,uint32(d))=22
goto e
a4:hY=int32(*_u8(a,uint32(h)+1))
switch hY-45{case 0:goto cN
default:case 17:goto cO
}
*_i32(a,uint32(d))=108
goto e
a0:bm=h+1
gc=a0
cP:gd=gc+1
hW=int32(*_u8(a,uint32(bm)))
dI=1
hX=int32(*_u8(a,uint32(hW)+uint32(_consts[63])))
if hX&dI!=0{bm=bm+dI
gc=gd
goto cP
}
*_i32(a,uint32(d))=184
j=gd
goto b
a1:dH=int32(*_u8(a,uint32(h)+1))
if dH!=0{goto cx
}
gi=1
goto S
a2:if Y!=93{goto cp
}
*_i32(a,uint32(d))=60
j=1
goto b
cO: *_i32(a,uint32(d))=113
h0=int32(*_u8(a,uint32(h)+2))
if h0==62{goto cQ
}
ge=2
cR:j=ge
goto b
cN:bn=h+2
cU=2
cS:hZ=int32(*_u8(a,uint32(bn)))
switch hZ{case 0,10:goto cT
default:}
bn=bn+1
cU=cU+1
goto cS
cT: *_i32(a,uint32(d))=185
j=cU
goto b
cQ:ge=3
goto cR
T: *_i32(a,uint32(d))=185
j=gf
goto b
cU:gf=a1+1
goto T
cL:h2=int32(*_u8(a,uint32(az)))
if h2==47{goto cU
}
goto cM
cI:gg=2
goto cJ
cF: *_i32(a,uint32(d))=105
j=2
goto b
cH: *_i32(a,uint32(d))=53
j=2
goto b
cG: *_i32(a,uint32(d))=56
j=2
goto b
cE: *_i32(a,uint32(d))=106
j=2
goto b
cD: *_i32(a,uint32(d))=58
j=2
goto b
cC: *_i32(a,uint32(d))=186
goto e
cB: *_i32(a,uint32(d))=104
goto e
cz:a2=cV+1
h8=int32(*_u8(a,uint32(h+base.I32_wrap_i64(a2))))
if h8!=Y{goto cv
}
gh=a2
goto cA
cw: *_i32(a,uint32(d))=118
j=a2
goto b
ct:if bp!=95{C=cX
ac=bp
goto o
}
*_i32(a,uint32(d))=183
goto cu
cr: *_i32(a,uint32(d))=186
j=cY
goto b
U: *_i32(a,uint32(d))=186
j=gq
goto b
ch:gq=1
goto U
cV:if c2!=0{R=a3
goto m
}
gq=a3
goto U
B:goto cV
V:c1=gp+1
dU=int32(*_u8(a,uint32(h+base.I32_wrap_i64(c1))))
if dU!=0{dS=dU
A=c1
P=c0
goto ci
}
a3=c1
c2=c0
goto B
cj:gp=A
c0=P+1
goto V
R:if bs!=58{a3=A
c2=P
goto B
}
gn=A+1
ii=int32(*_u8(a,uint32(h+base.I32_wrap_i64(gn))))
if ii!=58{a3=A
c2=P
goto B
}
gp=gn
c0=P
goto V
cm:dT=1
ih=int32(*_u8(a,uint32(aA)+uint32(_consts[63])))
if ih&dT==0{bt=bt+dT
cZ=gm
goto ck
}
goto cn
cf:B=v+1
goto i
W:it=int32(*_u8(a,uint32(aB)+uint32(_consts[66])))
*_i32(a,uint32(d))=it
goto Q
cg:dY=dX
cW:aB=dY&255
oi=int64(*_u8(a,uint32(aB)+uint32(_consts[67])))
if v!=oi{goto u
}
bv=int32(*_u16(a,uint32(aB<<1)+uint32(_consts[68])))
io=int32(*_u8(a,uint32(bv)+uint32(_consts[69])))
if dW&223!=io{goto u
}
ip=int32(*_u8(a,uint32(bv)+uint32(_consts[70])))
iq=int32(*_u8(a,uint32(h)+1))
if ip!=iq&223{goto u
}
if v<3{goto W
}
gs=v-2
bw=h+2
bx=bv+24560834
cX:ir=int32(*_u8(a,uint32(bx)))
is=int32(*_u8(a,uint32(bw)))
if ir!=is&223{goto u
}
dZ=1
gt=gs-1
if gt!=0{gs=gt
bw=bw+dZ
bx=bx+dZ
goto cX
}
goto W
u:d0=int32(*_u8(a,uint32(aB)+uint32(_consts[71])))
if d0!=0{dY=d0
goto cW
}
goto Q
X:j=gx+gw
goto b
cb:gv=1
if a4&gv==0{gw=a4
gx=gv
goto X
}
goto cc
cY:gw=c3
gx=base.I64_extend_i32_u(base.B2i32(bA!=0))
goto X
P:goto cY
Y:if(ab|32)&255!=101{C=Q
ac=ab
goto o
}
eb=h+d9
ec=int32(*_u8(a,uint32(eb+1)))
if uint32((ec-58)&255)<=245{goto cZ
}
c0:if ea==156{goto c1
}
c2:bI=base.I32_wrap_i64(Q)+h+2
c7=Q+2
c3:bJ=int32(*_u8(a,uint32(bI)))
if uint32((bJ-58)&255)<=245{goto c4
}
c5:bI=bI+1
c7=c7+1
goto c3
Z:aa=d6
c5=a5
bE=154
bF=Z
bC=aa
c4=c5
bD=bE
d7=bF
aa:if bC==0{goto c6
}
bG=base.I32_wrap_i64(c4)
gA=c4
c7:d8=bG+1
c6=gA+1
bH=int32(*_u8(a,uint32(bG+(h+1))))
if 245<uint32((bH-58)&255){bG=d8
gA=c6
goto c7
}
if bH&255!=95{d9=d8
Q=c6
ab=bH
ea=d7
goto Y
}
aa=0
c5=c6
bE=183
bC=aa
c4=c5
bD=bE
goto aa
c8:d6=1
goto Z
b7:d3=aD&255
if d3==95{d4=183
*_i32(a,uint32(d))=d4
d5=d4
goto b8
}
if d3!=46{d9=aC
Q=a5
ab=aD
ea=Z
goto Y
}
if Z!=156{goto c8
}
d6=0
goto Z
c6: *_i32(a,uint32(d))=bD
aa=1
bF=bD
bC=aa
d7=bF
goto aa
cZ:switch ec-43{case 0,2:default:C=Q
ac=ab
goto o
}
iB=int32(*_u8(a,uint32(eb+2)))
if uint32((iB-58)&255)<246{C=Q
ac=ab
goto o
}
goto c0
c1: *_i32(a,uint32(d))=154
goto c2
c4:if bJ&255==95{*_i32(a,uint32(d))=183
goto c5
}
C=c7
ac=bJ
goto o
bn:ef=1
iH=ee+ef
*_u16(a,uint32(g)+26)=uint16(iH)
i=c+ef
e=b+352
a6=0
aw=1
ad=int32(*_u8(a,uint32(i)))
iI=int32(*_u8(a,uint32(ad)+uint32(_consts[60])))
switch iI{case 0:goto c9
case 1:goto da
case 2,27:E=aw
goto l
case 3:goto ab
case 4,5:goto db
case 6:goto dc
case 7:goto dd
case 8:goto de
case 9:goto df
case 10:goto dg
case 11:goto dh
case 12:goto di
case 13:goto dj
case 14:goto dk
case 15:goto dl
case 16:goto dm
case 17:goto dn
case 18:goto do
case 19:goto dp
case 20:goto dq
case 21:goto dr
case 22:goto ds
case 23:goto dt
case 24:goto du
case 25:goto dv
case 26:goto dw
default:case 29:goto dx
case 30:goto dy
}
*_i32(a,uint32(e))=186
g:U=1
p:k=U
d: *_u32(a,uint32(b)+288)=uint32(k)
*_i32(a,uint32(b)+292)=i
Fn22868(m,p,8604718,b+288)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
goto bP
q:jo=int32(*_u8(a,uint32(ah&255)+uint32(_consts[63])))
if jo&70==0{U=F
goto p
}
*_i32(a,uint32(e))=186
ca=base.I32_wrap_i64(F)+i+1
g1=F
dz:g2=g1+1
jp=int32(*_u8(a,uint32(ca)))
jq=int32(*_u8(a,uint32(jp)+uint32(_consts[63])))
if jq&70!=0{ca=ca+1
g1=g2
goto dz
}
U=g2
goto p
C:aH=0
bb=a6
aI=eo
ae=en
dA:if uint32((aI-58)&255)<=245{goto dB
}
eE=ae
dC:jm=int32(*_u8(a,uint32(aH+(c+2))))
aH=aH+1
bb=bb+1
aI=jm
ae=eE
goto dA
l:b1=i+base.I32_wrap_i64(E)
gY=E-1
dD:gZ=gY+1
jk=int32(*_u8(a,uint32(b1)))
jl=int32(*_u8(a,uint32(jk)+uint32(_consts[63])))
if jl&70!=0{b1=b1+1
gY=gZ
goto dD
}
*_i32(a,uint32(e))=60
k=gZ
goto d
ac: *_i32(a,uint32(e))=110
goto g
dx: *_i32(a,uint32(e))=186
k=0
goto d
dy:ji=int32(*_u8(a,uint32(i)+1))
if ji!=187{E=aw
goto l
}
jj=int32(*_u8(a,uint32(i)+2))
if jj!=191{E=aw
goto l
}
*_i32(a,uint32(e))=184
k=3
goto d
c9:jg=int32(*_u8(a,uint32(i)+1))
if jg!=39{E=aw
goto l
}
*_i32(a,uint32(e))=155
eA=c+2
gU=1
dE:ba=gU+1
bY=eA+1
eB=int32(*_u8(a,uint32(bY)))
jh=int32(*_u8(a,uint32(eB)+uint32(_consts[63])))
if jh&8!=0{eA=bY
gU=ba
goto dE
}
if eB==39{goto dF
}
dG: *_i32(a,uint32(e))=186
bZ=bY
dh=ba
dH:b0=int32(*_u8(a,uint32(bZ)))
if b0==0{goto ad
}
if b0==39{goto ad
}
bZ=bZ+1
dh=dh+1
goto dH
da:i5=int32(*_u8(a,uint32(i)+1))
i6=int32(*_u8(a,uint32(i5)+uint32(_consts[60])))
if 2<uint32(i6){E=aw
goto l
}
bU=c+3
gR=1
dI:w=gR+1
eu=int32(*_u8(a,uint32(bU)))
i7=int32(*_u8(a,uint32(eu)+uint32(_consts[60])))
if uint32(i7)<3{bU=bU+1
gR=w
goto dI
}
i8=int32(*_u8(a,uint32(eu)+uint32(_consts[63])))
if i8&70!=0{goto dJ
}
*_i32(a,uint32(e))=60
i9=int32(*_u8(a,uint32(i+base.I32_wrap_i64(w)-1)))
oj=int64(*_u8(a,uint32(i9)+uint32(_consts[64])))
ev=int32(*_u8(a,uint32(i)))
ok=int64(*_u8(a,uint32(ev)+uint32(_consts[64])))
ol=base.I64_rem_s(w^(oj*3^ok<<2),int64(127))
ew=int32(*_u8(a,uint32(base.I32_wrap_i64(ol))+uint32(_consts[65])))
if ew!=0{goto dK
}
ae:k=w
goto d
db: *_i32(a,uint32(e))=157
eq=int32(*_u8(a,uint32(i)+1))
if eq==0{goto dL
}
er=eq
D=1
S=a6
dM:bS=er&255
i2=int32(*_u8(a,uint32(bS)+uint32(_consts[63])))
if i2&70!=0{goto dN
}
if bS!=40{goto af
}
if S<=0{goto af
}
bT=i+base.I32_wrap_i64(D)+1
dd=D+1
dO:aF=int32(*_u8(a,uint32(bT)))
if aF==0{goto dP
}
gN=dd+1
if aF!=41{goto dQ
}
dR:if aF==41{U=gN
goto p
}
dP: *_i32(a,uint32(e))=186
k=dd
goto d
dc: *_i32(a,uint32(e))=157
bR=c+2
gL=a6
dS:gM=gL+1
i1=int32(*_u8(a,uint32(bR)))
if 246<=uint32((i1-58)&255){bR=bR+1
gL=gM
goto dS
}
U=gM
goto p
dT:bQ=c+2
dc=1
dU:ep=int32(*_u8(a,uint32(bQ)))
if ep==0{goto dV
}
gK=dc+1
if ep!=93{bQ=bQ+1
dc=gK
goto dU
}
*_i32(a,uint32(e))=60
k=gK
goto d
ab:en=156
*_i32(a,uint32(e))=en
eo=int32(*_u8(a,uint32(i)))
if eo!=48{goto C
}
iX=int32(*_u8(a,uint32(i)+1))
if iX|32!=120{goto C
}
iY=int32(*_u8(a,uint32(i)+2))
iZ=int32(*_u8(a,uint32(iY)+uint32(_consts[63])))
if iZ&8==0{goto C
}
bO=c+4
db=3
dW:bP=int32(*_u8(a,uint32(bO)))
i0=int32(*_u8(a,uint32(bP)+uint32(_consts[63])))
if i0&8==0{goto dX
}
dY:bO=bO+1
db=db+1
goto dW
dw:iW=int32(*_u8(a,uint32(i)+1))
if 245<uint32((iW-58)&255){goto ab
}
*_i32(a,uint32(e))=142
goto g
dZ:if ad==39{goto d0
}
*_i32(a,uint32(e))=60
k=a8
goto d
ag: *_i32(a,uint32(e))=186
k=gJ
goto d
d1:c9=1
el=eg
d2:if ad==el&255{goto d3
}
gI=c9
d4:da=gI+1
em=int32(*_u8(a,uint32(i+base.I32_wrap_i64(da))))
if em!=0{c9=da
el=em
goto d2
}
gJ=da
goto ag
dv: *_i32(a,uint32(e))=115
goto g
du: *_i32(a,uint32(e))=103
goto g
dt: *_i32(a,uint32(e))=25
goto g
dg:iU=int32(*_u8(a,uint32(i)+1))
if iU!=124{goto d5
}
*_i32(a,uint32(e))=112
k=2
goto d
dl:iT=int32(*_u8(a,uint32(i)+1))
if iT!=61{goto d6
}
*_i32(a,uint32(e))=53
k=2
goto d
dj:iS=int32(*_u8(a,uint32(i)+1))
switch iS-61{case 0:goto d7
case 1:goto d8
default:}
*_i32(a,uint32(e))=55
goto g
di:iR=int32(*_u8(a,uint32(i)+1))
switch iR-60{case 0:goto d9
case 1:goto ea
case 2:goto eb
default:}
*_i32(a,uint32(e))=57
goto g
dk: *_i32(a,uint32(e))=54
iQ=int32(*_u8(a,uint32(i)+1))
if iQ==61{goto ec
}
gH=1
ed:k=gH
goto d
ds: *_i32(a,uint32(e))=111
goto g
dm:iO=int32(*_u8(a,uint32(i)+1))
if iO!=42{goto ac
}
ei=int32(*_u8(a,uint32(i)+2))
if ei==0{goto ac
}
aE=c+4
a7=3
ej=ei
ee:if ej&255==42{goto ef
}
eg:ek=int32(*_u8(a,uint32(aE)))
if ek==0{gG=a7
goto ah
}
aE=aE+1
a7=a7+1
ej=ek
goto ee
dr: *_i32(a,uint32(e))=109
goto g
dq: *_i32(a,uint32(e))=107
goto g
dp: *_i32(a,uint32(e))=1
goto g
do: *_i32(a,uint32(e))=23
goto g
dn: *_i32(a,uint32(e))=22
goto g
dh:iL=int32(*_u8(a,uint32(i)+1))
switch iL-45{case 0:goto eh
default:case 17:goto ei
}
*_i32(a,uint32(e))=108
goto g
dd:bM=c+2
gD=a6
ej:gE=gD+1
iJ=int32(*_u8(a,uint32(bM)))
eh=1
iK=int32(*_u8(a,uint32(iJ)+uint32(_consts[63])))
if iK&eh!=0{bM=bM+eh
gD=gE
goto ej
}
*_i32(a,uint32(e))=184
k=gE
goto d
de:eg=int32(*_u8(a,uint32(i)+1))
if eg!=0{goto d1
}
gJ=1
goto ag
df:if ad!=93{goto dT
}
*_i32(a,uint32(e))=60
k=1
goto d
ei: *_i32(a,uint32(e))=113
iN=int32(*_u8(a,uint32(i)+2))
if iN==62{goto ek
}
gF=2
el:k=gF
goto d
eh:bN=c+3
c8=2
em:iM=int32(*_u8(a,uint32(bN)))
switch iM{case 0,10:goto en
default:}
bN=bN+1
c8=c8+1
goto em
en: *_i32(a,uint32(e))=185
k=c8
goto d
ek:gF=3
goto el
ah: *_i32(a,uint32(e))=185
k=gG
goto d
eo:gG=a7+1
goto ah
ef:iP=int32(*_u8(a,uint32(aE)))
if iP==47{goto eo
}
goto eg
ec:gH=2
goto ed
d9: *_i32(a,uint32(e))=105
k=2
goto d
eb: *_i32(a,uint32(e))=53
k=2
goto d
ea: *_i32(a,uint32(e))=56
k=2
goto d
d8: *_i32(a,uint32(e))=106
k=2
goto d
d7: *_i32(a,uint32(e))=58
k=2
goto d
d6: *_i32(a,uint32(e))=186
goto g
d5: *_i32(a,uint32(e))=104
goto g
d3:a8=c9+1
iV=int32(*_u8(a,uint32(i+base.I32_wrap_i64(a8))))
if iV!=ad{goto dZ
}
gI=a8
goto d4
d0: *_i32(a,uint32(e))=118
k=a8
goto d
dX:if bP!=95{F=db
ah=bP
goto q
}
*_i32(a,uint32(e))=183
goto dY
dV: *_i32(a,uint32(e))=186
k=dc
goto d
ai: *_i32(a,uint32(e))=186
k=gQ
goto d
dL:gQ=1
goto ai
ep:if dg!=0{U=a9
goto p
}
gQ=a9
goto ai
D:goto ep
aj:df=gP+1
et=int32(*_u8(a,uint32(i+base.I32_wrap_i64(df))))
if et!=0{er=et
D=df
S=de
goto dM
}
a9=df
dg=de
goto D
dN:gP=D
de=S+1
goto aj
af:if bS!=58{a9=D
dg=S
goto D
}
gO=D+1
i4=int32(*_u8(a,uint32(i+base.I32_wrap_i64(gO))))
if i4!=58{a9=D
dg=S
goto D
}
gP=gO
de=S
goto aj
dQ:es=1
i3=int32(*_u8(a,uint32(aF)+uint32(_consts[63])))
if i3&es==0{bT=bT+es
dd=gN
goto dO
}
goto dR
dJ:E=w+1
goto l
ak:jf=int32(*_u8(a,uint32(aG)+uint32(_consts[66])))
*_i32(a,uint32(e))=jf
goto ae
dK:ex=ew
eq:aG=ex&255
om=int64(*_u8(a,uint32(aG)+uint32(_consts[67])))
if w!=om{goto v
}
bV=int32(*_u16(a,uint32(aG<<1)+uint32(_consts[68])))
ja=int32(*_u8(a,uint32(bV)+uint32(_consts[69])))
if ev&223!=ja{goto v
}
jb=int32(*_u8(a,uint32(bV)+uint32(_consts[70])))
jc=int32(*_u8(a,uint32(i)+1))
if jb!=jc&223{goto v
}
if w<3{goto ak
}
gS=w-2
bW=c+3
bX=bV+24560834
er:jd=int32(*_u8(a,uint32(bX)))
je=int32(*_u8(a,uint32(bW)))
if jd!=je&223{goto v
}
ey=1
gT=gS-1
if gT!=0{gS=gT
bW=bW+ey
bX=bX+ey
goto er
}
goto ak
v:ez=int32(*_u8(a,uint32(aG)+uint32(_consts[71])))
if ez!=0{ex=ez
goto eq
}
goto ae
al:k=gX+gW
goto d
dF:gV=1
if ba&gV==0{gW=ba
gX=gV
goto al
}
goto dG
es:gW=dh
gX=base.I64_extend_i32_u(base.B2i32(b0!=0))
goto al
ad:goto es
am:if(ag|32)&255!=101{F=T
ah=ag
goto q
}
eK=i+eI
eL=int32(*_u8(a,uint32(eK+1)))
if uint32((eL-58)&255)<=245{goto et
}
eu:if eJ==156{goto ev
}
ew:b8=base.I32_wrap_i64(T)+i+2
dl=T+2
ex:b9=int32(*_u8(a,uint32(b8)))
if uint32((b9-58)&255)<=245{goto ey
}
ez:b8=b8+1
dl=dl+1
goto ex
an:af=eF
dj=bb
b4=154
b5=ae
b2=af
di=dj
b3=b4
eG=b5
ao:if b2==0{goto eA
}
b6=base.I32_wrap_i64(di)
g0=di
eB:eH=b6+1
dk=g0+1
b7=int32(*_u8(a,uint32(b6+(c+2))))
if 245<uint32((b7-58)&255){b6=eH
g0=dk
goto eB
}
if b7&255!=95{eI=eH
T=dk
ag=b7
eJ=eG
goto am
}
af=0
dj=dk
b4=183
b2=af
di=dj
b3=b4
goto ao
eC:eF=1
goto an
dB:eC=aI&255
if eC==95{eD=183
*_i32(a,uint32(e))=eD
eE=eD
goto dC
}
if eC!=46{eI=aH
T=bb
ag=aI
eJ=ae
goto am
}
if ae!=156{goto eC
}
eF=0
goto an
eA: *_i32(a,uint32(e))=b3
af=1
b5=b3
b2=af
eG=b5
goto ao
et:switch eL-43{case 0,2:default:F=T
ah=ag
goto q
}
jn=int32(*_u8(a,uint32(eK+2)))
if uint32((jn-58)&255)<246{F=T
ah=ag
goto q
}
goto eu
ev: *_i32(a,uint32(e))=154
goto ew
ey:if b9&255==95{*_i32(a,uint32(e))=183
goto ez
}
F=dl
ah=b9
goto q
r:ka=int32(*_u8(a,uint32(am&255)+uint32(_consts[63])))
if ka&70==0{X=I
goto n
}
*_i32(a,uint32(f))=186
cz=base.I32_wrap_i64(I)+c+1
hr=I
eD:hs=hr+1
kb=int32(*_u8(a,uint32(cz)))
kc=int32(*_u8(a,uint32(kb)+uint32(_consts[63])))
if kc&70!=0{cz=cz+1
hr=hs
goto eD
}
X=hs
goto n
E:aM=0
bh=bc
aN=eU
aj=eT
eE:if uint32((aN-58)&255)<=245{goto eF
}
fa=aj
eG:j8=int32(*_u8(a,uint32(aM+(c+1))))
aM=aM+1
bh=bh+1
aN=j8
aj=fa
goto eE
j:cq=c+base.I32_wrap_i64(H)
ho=H-1
eH:hp=ho+1
j6=int32(*_u8(a,uint32(cq)))
j7=int32(*_u8(a,uint32(j6)+uint32(_consts[63])))
if j7&70!=0{cq=cq+1
ho=hp
goto eH
}
*_i32(a,uint32(f))=60
l=hp
goto c
ap: *_i32(a,uint32(f))=110
goto f
bN: *_i32(a,uint32(f))=186
l=0
goto c
bO:j4=int32(*_u8(a,uint32(c)+1))
if j4!=187{H=ax
goto j
}
j5=int32(*_u8(a,uint32(c)+2))
if j5!=191{H=ax
goto j
}
*_i32(a,uint32(f))=184
l=3
goto c
bp:j2=int32(*_u8(a,uint32(c)+1))
if j2!=39{H=ax
goto j
}
*_i32(a,uint32(f))=155
e6=c+1
hk=1
eI:bg=hk+1
cn=e6+1
e7=int32(*_u8(a,uint32(cn)))
j3=int32(*_u8(a,uint32(e7)+uint32(_consts[63])))
if j3&8!=0{e6=cn
hk=bg
goto eI
}
if e7==39{goto eJ
}
eK: *_i32(a,uint32(f))=186
co=cn
dv=bg
eL:cp=int32(*_u8(a,uint32(co)))
if cp==0{goto aq
}
if cp==39{goto aq
}
co=co+1
dv=dv+1
goto eL
bq:jR=int32(*_u8(a,uint32(c)+1))
jS=int32(*_u8(a,uint32(jR)+uint32(_consts[60])))
if 2<uint32(jS){H=ax
goto j
}
cj=c+2
hh=1
eM:x=hh+1
e0=int32(*_u8(a,uint32(cj)))
jT=int32(*_u8(a,uint32(e0)+uint32(_consts[60])))
if uint32(jT)<3{cj=cj+1
hh=x
goto eM
}
jU=int32(*_u8(a,uint32(e0)+uint32(_consts[63])))
if jU&70!=0{goto eN
}
*_i32(a,uint32(f))=60
jV=int32(*_u8(a,uint32(c+base.I32_wrap_i64(x)-1)))
on=int64(*_u8(a,uint32(jV)+uint32(_consts[64])))
e1=int32(*_u8(a,uint32(c)))
oo=int64(*_u8(a,uint32(e1)+uint32(_consts[64])))
op=base.I64_rem_s(x^(on*3^oo<<2),int64(127))
e2=int32(*_u8(a,uint32(base.I32_wrap_i64(op))+uint32(_consts[65])))
if e2!=0{goto eO
}
ar:l=x
goto c
br: *_i32(a,uint32(f))=157
eW=int32(*_u8(a,uint32(c)+1))
if eW==0{goto eP
}
eX=eW
G=1
V=bc
eQ:ch=eX&255
jO=int32(*_u8(a,uint32(ch)+uint32(_consts[63])))
if jO&70!=0{goto eR
}
if ch!=40{goto as
}
if V<=0{goto as
}
ci=c+base.I32_wrap_i64(G)+1
dr=G+1
eS:aK=int32(*_u8(a,uint32(ci)))
if aK==0{goto eT
}
hd=dr+1
if aK!=41{goto eU
}
eV:if aK==41{X=hd
goto n
}
eT: *_i32(a,uint32(f))=186
l=dr
goto c
bs: *_i32(a,uint32(f))=157
cg=c+1
hb=bc
eW:hc=hb+1
jN=int32(*_u8(a,uint32(cg)))
if 246<=uint32((jN-58)&255){cg=cg+1
hb=hc
goto eW
}
X=hc
goto n
eX:cf=c+1
dq=1
eY:eV=int32(*_u8(a,uint32(cf)))
if eV==0{goto eZ
}
ha=dq+1
if eV!=93{cf=cf+1
dq=ha
goto eY
}
*_i32(a,uint32(f))=60
l=ha
goto c
M:eT=156
*_i32(a,uint32(f))=eT
eU=int32(*_u8(a,uint32(c)))
if eU!=48{goto E
}
jJ=int32(*_u8(a,uint32(c)+1))
if jJ|32!=120{goto E
}
jK=int32(*_u8(a,uint32(c)+2))
jL=int32(*_u8(a,uint32(jK)+uint32(_consts[63])))
if jL&8==0{goto E
}
cd=c+3
dp=3
e0:ce=int32(*_u8(a,uint32(cd)))
jM=int32(*_u8(a,uint32(ce)+uint32(_consts[63])))
if jM&8==0{goto e1
}
e2:cd=cd+1
dp=dp+1
goto e0
bM:jI=int32(*_u8(a,uint32(c)+1))
if 245<uint32((jI-58)&255){goto M
}
*_i32(a,uint32(f))=142
goto f
e3:if ai==39{goto e4
}
*_i32(a,uint32(f))=60
l=be
goto c
at: *_i32(a,uint32(f))=186
l=g9
goto c
e5:dn=1
eR=eM
e6:if ai==eR&255{goto e7
}
g8=dn
e8:do=g8+1
eS=int32(*_u8(a,uint32(c+base.I32_wrap_i64(do))))
if eS!=0{dn=do
eR=eS
goto e6
}
g9=do
goto at
bL: *_i32(a,uint32(f))=115
goto f
bK: *_i32(a,uint32(f))=103
goto f
bJ: *_i32(a,uint32(f))=25
goto f
bw:jG=int32(*_u8(a,uint32(c)+1))
if jG!=124{goto e9
}
*_i32(a,uint32(f))=112
l=2
goto c
bB:jF=int32(*_u8(a,uint32(c)+1))
if jF!=61{goto fa
}
*_i32(a,uint32(f))=53
l=2
goto c
bz:jE=int32(*_u8(a,uint32(c)+1))
switch jE-61{case 0:goto fb
case 1:goto fc
default:}
*_i32(a,uint32(f))=55
goto f
by:jD=int32(*_u8(a,uint32(c)+1))
switch jD-60{case 0:goto fd
case 1:goto fe
case 2:goto ff
default:}
*_i32(a,uint32(f))=57
goto f
bA: *_i32(a,uint32(f))=54
jC=int32(*_u8(a,uint32(c)+1))
if jC==61{goto fg
}
g7=1
fh:l=g7
goto c
bI: *_i32(a,uint32(f))=111
goto f
bC:jA=int32(*_u8(a,uint32(c)+1))
if jA!=42{goto ap
}
eO=int32(*_u8(a,uint32(c)+2))
if eO==0{goto ap
}
aJ=c+3
bd=3
eP=eO
fi:if eP&255==42{goto fj
}
fk:eQ=int32(*_u8(a,uint32(aJ)))
if eQ==0{g6=bd
goto au
}
aJ=aJ+1
bd=bd+1
eP=eQ
goto fi
bH: *_i32(a,uint32(f))=109
goto f
bG: *_i32(a,uint32(f))=107
goto f
bF: *_i32(a,uint32(f))=1
goto f
bE: *_i32(a,uint32(f))=23
goto f
bD: *_i32(a,uint32(f))=22
goto f
bx:jx=int32(*_u8(a,uint32(c)+1))
switch jx-45{case 0:goto fl
default:case 17:goto fm
}
*_i32(a,uint32(f))=108
goto f
bt:cb=c+1
g3=bc
fn:g4=g3+1
jv=int32(*_u8(a,uint32(cb)))
eN=1
jw=int32(*_u8(a,uint32(jv)+uint32(_consts[63])))
if jw&eN!=0{cb=cb+eN
g3=g4
goto fn
}
*_i32(a,uint32(f))=184
l=g4
goto c
bu:eM=int32(*_u8(a,uint32(c)+1))
if eM!=0{goto e5
}
g9=1
goto at
bv:if ai!=93{goto eX
}
*_i32(a,uint32(f))=60
l=1
goto c
fm: *_i32(a,uint32(f))=113
jz=int32(*_u8(a,uint32(c)+2))
if jz==62{goto fo
}
g5=2
fp:l=g5
goto c
fl:cc=c+2
dm=2
fq:jy=int32(*_u8(a,uint32(cc)))
switch jy{case 0,10:goto fr
default:}
cc=cc+1
dm=dm+1
goto fq
fr: *_i32(a,uint32(f))=185
l=dm
goto c
fo:g5=3
goto fp
au: *_i32(a,uint32(f))=185
l=g6
goto c
fs:g6=bd+1
goto au
fj:jB=int32(*_u8(a,uint32(aJ)))
if jB==47{goto fs
}
goto fk
fg:g7=2
goto fh
fd: *_i32(a,uint32(f))=105
l=2
goto c
ff: *_i32(a,uint32(f))=53
l=2
goto c
fe: *_i32(a,uint32(f))=56
l=2
goto c
fc: *_i32(a,uint32(f))=106
l=2
goto c
fb: *_i32(a,uint32(f))=58
l=2
goto c
fa: *_i32(a,uint32(f))=186
goto f
e9: *_i32(a,uint32(f))=104
goto f
e7:be=dn+1
jH=int32(*_u8(a,uint32(c+base.I32_wrap_i64(be))))
if jH!=ai{goto e3
}
g8=be
goto e8
e4: *_i32(a,uint32(f))=118
l=be
goto c
e1:if ce!=95{I=dp
am=ce
goto r
}
*_i32(a,uint32(f))=183
goto e2
eZ: *_i32(a,uint32(f))=186
l=dq
goto c
av: *_i32(a,uint32(f))=186
l=hg
goto c
eP:hg=1
goto av
ft:if du!=0{X=bf
goto n
}
hg=bf
goto av
F:goto ft
aw:dt=hf+1
eZ=int32(*_u8(a,uint32(c+base.I32_wrap_i64(dt))))
if eZ!=0{eX=eZ
G=dt
V=ds
goto eQ
}
bf=dt
du=ds
goto F
eR:hf=G
ds=V+1
goto aw
as:if ch!=58{bf=G
du=V
goto F
}
he=G+1
jQ=int32(*_u8(a,uint32(c+base.I32_wrap_i64(he))))
if jQ!=58{bf=G
du=V
goto F
}
hf=he
ds=V
goto aw
eU:eY=1
jP=int32(*_u8(a,uint32(aK)+uint32(_consts[63])))
if jP&eY==0{ci=ci+eY
dr=hd
goto eS
}
goto eV
eN:H=x+1
goto j
ax:j1=int32(*_u8(a,uint32(aL)+uint32(_consts[66])))
*_i32(a,uint32(f))=j1
goto ar
eO:e3=e2
fu:aL=e3&255
oq=int64(*_u8(a,uint32(aL)+uint32(_consts[67])))
if x!=oq{goto w
}
ck=int32(*_u16(a,uint32(aL<<1)+uint32(_consts[68])))
jW=int32(*_u8(a,uint32(ck)+uint32(_consts[69])))
if e1&223!=jW{goto w
}
jX=int32(*_u8(a,uint32(ck)+uint32(_consts[70])))
jY=int32(*_u8(a,uint32(c)+1))
if jX!=jY&223{goto w
}
if x<3{goto ax
}
hi=x-2
cl=c+2
cm=ck+24560834
fv:jZ=int32(*_u8(a,uint32(cm)))
j0=int32(*_u8(a,uint32(cl)))
if jZ!=j0&223{goto w
}
e4=1
hj=hi-1
if hj!=0{hi=hj
cl=cl+e4
cm=cm+e4
goto fv
}
goto ax
w:e5=int32(*_u8(a,uint32(aL)+uint32(_consts[71])))
if e5!=0{e3=e5
goto fu
}
goto ar
ay:l=hn+hm
goto c
eJ:hl=1
if bg&hl==0{hm=bg
hn=hl
goto ay
}
goto eK
fw:hm=dv
hn=base.I64_extend_i32_u(base.B2i32(cp!=0))
goto ay
aq:goto fw
az:if(al|32)&255!=101{I=W
am=al
goto r
}
fg=c+fe
fh=int32(*_u8(a,uint32(fg+1)))
if uint32((fh-58)&255)<=245{goto fx
}
fy:if ff==156{goto fz
}
fA:cx=base.I32_wrap_i64(W)+c+2
dz=W+2
fB:cy=int32(*_u8(a,uint32(cx)))
if uint32((cy-58)&255)<=245{goto fC
}
fD:cx=cx+1
dz=dz+1
goto fB
aA:ak=fb
dx=bh
ct=154
cu=aj
cr=ak
dw=dx
cs=ct
fc=cu
aB:if cr==0{goto fE
}
cv=base.I32_wrap_i64(dw)
hq=dw
fF:fd=cv+1
dy=hq+1
cw=int32(*_u8(a,uint32(cv+(c+1))))
if 245<uint32((cw-58)&255){cv=fd
hq=dy
goto fF
}
if cw&255!=95{fe=fd
W=dy
al=cw
ff=fc
goto az
}
ak=0
dx=dy
ct=183
cr=ak
dw=dx
cs=ct
goto aB
fG:fb=1
goto aA
eF:e8=aN&255
if e8==95{e9=183
*_i32(a,uint32(f))=e9
fa=e9
goto eG
}
if e8!=46{fe=aM
W=bh
al=aN
ff=aj
goto az
}
if aj!=156{goto fG
}
fb=0
goto aA
fE: *_i32(a,uint32(f))=cs
ak=1
cu=cs
cr=ak
fc=cu
goto aB
fx:switch fh-43{case 0,2:default:I=W
am=al
goto r
}
j9=int32(*_u8(a,uint32(fg+2)))
if uint32((j9-58)&255)<246{I=W
am=al
goto r
}
goto fy
fz: *_i32(a,uint32(f))=154
goto fA
fC:if cy&255==95{*_i32(a,uint32(f))=183
goto fD
}
I=dz
am=cy
goto r
fH: *_i32(a,uint32(l4))=g
au=0
goto t
z:kl= *_i32(a,uint32(p)+4)
an=kl
goto bQ
bR:kn= *(*int32)(unsafe.Add(a,_consts[55]))
ko=m.T0[kn].(func(*base.Module,int32)int32)(m,p)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
kq=28166848
kr= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=kr-ko
ks=28166884
kt= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=kt-1
goto bS
bT:fn=1
fo=8465552
goto bV
bU:cB=0
goto bW
bX:kC= *(*int32)(unsafe.Add(a,_consts[55]))
kD=m.T0[kC].(func(*base.Module,int32)int32)(m,an)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
kF=28166848
kG= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=kG-kD
kH=28166884
kI= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=kI-1
goto bY
bZ:kM=aO<<2+8
*_u8(a,uint32(g)+23)=uint8(kM)
fr= *_i32(a,uint32(g)+32)
if l6!=0{goto fI
}
kV= *_i32(a,uint32(g)+36)
*_i32(a,uint32(b)+244)=kV
*_i32(a,uint32(b)+240)=fr
K=Fn22877(m,9426620,b+240)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
if K==0{goto aC
}
fx=0
fy=Fn22900(m,l0,K,-1,128,fx,b+352,fx)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
if fy!=0{L=K
N=fy
goto s
}
cF= *_i32(a,uint32(b)+352)
kY=Fn22901(m,cF)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
if kY==100{goto fJ
}
fK:fz=Fn22907(m,cF)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
if fz!=0{L=K
N=fz
goto s
}
k3= *_i32(a,uint32(g)+16)
if 447<k3{ap=K
aq=0
goto G
}
k4= *_i32(a,uint32(g)+36)
*_i32(a,uint32(b)+224)=k4
k5=Fn22877(m,9595092,b+224)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
*_i32(a,uint32(l5))=k5
ap=K
aq=267
G:lb= *(*int32)(unsafe.Add(a,_consts[53]))
if lb!=0{goto fL
}
fM:lj= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[lj].(func(*base.Module,int32))(m,ap)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
if aq!=0{u=aq
goto k
}
y= *_i32(a,uint32(l3)+8)
z= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(g)+12)=l0
if l6!=0{goto fN
}
fO: *_i32(a,uint32(b)+380)=g+104
*_i32(a,uint32(b)+376)=g+100
*_i32(a,uint32(b)+372)=g+96
*_i32(a,uint32(b)+368)=g+92
*_i32(a,uint32(b)+364)=g+88
*_i32(a,uint32(b)+360)=g+84
*_i32(a,uint32(b)+356)=g+80
*_i32(a,uint32(b)+352)=g+76
lV= *_i32(a,uint32(g)+32)
aP=0
lW=m.G0
q=lW-32
m.G0=q
*_i32(a,uint32(q)+28)=aP
cJ= *_i32(a,uint32(l0)+16)
as= *_i32(a,uint32(l0)+20)
if as<=aP{goto H
}
if as!=1{goto fP
}
fF=aP
fQ:cN= *_i32(a,uint32(cJ+fF<<4)+4)
if cN==0{goto H
}
l8= *_i32(a,uint32(cN)+4)
l9= *_i32(a,uint32(cN))
*_i32(a,uint32(l8)+4)=l9
H:fG= *_i32(a,uint32(cJ)+12)
ma=int32(*_u8(a,uint32(fG)+77))
*_u8(a,uint32(l0)+84)=uint8(ma)
mb= *_i32(a,uint32(l0)+24)
mc=int32(*_u8(a,uint32(fG)+78))
if mc&1==0{goto fR
}
aR=as
fS:if 2<=aR{goto fT
}
fU:if mb&1==0{goto fV
}
fW:fM=Fn23050(m,l0,9413803,lV)
a=m.M
if fM==0{goto aD
}
mk=int32(*_u8(a,uint32(fM)+43))
if mk==2{goto aD
}
fR=1
fS=0
fX:r= *_i32(a,uint32(q)+28)
if fR==0{goto fY
}
cQ=r
aS=fS
fZ: *_i32(a,uint32(q))=cQ
fU=0
if cQ!=0{goto f0
}
fV=fU
f1:Fn22926(m,l0,aS,fV,q)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
s= *_i32(a,uint32(q)+28)
if s==0{goto x
}
if l0==0{goto aE
}
mE= *_i32(a,uint32(l0)+356)
if uint32(mE)<=uint32(s){goto aF
}
mF= *_i32(a,uint32(l0)+348)
if uint32(mF)<=uint32(s){goto f2
}
mH= *_i32(a,uint32(l0)+352)
if uint32(s)<uint32(mH){goto aF
}
mI= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(s))=mI
*_i32(a,uint32(l0)+336)=s
x:if aS==0{goto f3
}
f4:mW=Fn22912(m,l0,aS)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
aT=mW
f5:m.G0=q+32
if aT!=0{goto f6
}
or= *_i64(a,uint32(g)+32)
*_i64(a,uint32(b)+112)=or
aU=Fn22877(m,9574642,b+112)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
if aU==0{goto f7
}
ht=100
fW=0
fX=Fn22900(m,l0,aU,-1,128,fW,b+396,fW)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
if fX==0{goto f8
}
cS=fX
hx=ht
f9:m5= *(*int32)(unsafe.Add(a,_consts[53]))
if m5!=0{goto ga
}
gb:nd= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[nd].(func(*base.Module,int32))(m,aU)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
*_i64(a,uint32(g)+48)=hx
if cS!=0{O=cS
goto I
}
gc:fY=0
aV=fY
aW=fY
gd:if aW==3{goto ge
}
gf:ng= *_i32(a,uint32(aV)+uint32(_consts[72]))
fZ=ng
gg: *_i32(a,uint32(b)+100)=y
*_i32(a,uint32(b)+96)=z
aX=Fn22877(m,fZ,b+96)
a=m.M
nh=m.ExcPending
if nh!=0{goto a
}
if aX==0{goto gh
}
f0=0
ni= *_i32(a,uint32(b+352+aV))
cT=Fn22900(m,l0,aX,-1,133,f0,ni,f0)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
nk= *(*int32)(unsafe.Add(a,_consts[53]))
if nk!=0{goto gi
}
gj:ns= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[ns].(func(*base.Module,int32))(m,aX)
a=m.M
nt=m.ExcPending
if nt!=0{goto a
}
if 6<uint32(aW){O=cT
goto I
}
if cT==0{aV=aV+4
aW=aW+1
goto gd
}
O=cT
I:nu=int32(*_u16(a,uint32(g)+26))
if nu==0{aZ=O
goto aG
}
if O==7{aZ=O
goto aG
}
*_i32(a,uint32(b)+84)=y
*_i32(a,uint32(b)+80)=z
f1=Fn22877(m,9420362,b+80)
a=m.M
nv=m.ExcPending
if nv!=0{goto a
}
*_i32(a,uint32(g)+64)=f1
if f1==0{goto gk
}
n=Fn22876(m,l0)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
*_i32(a,uint32(b)+68)=y
*_i32(a,uint32(b)+64)=z
Fn22868(m,n,9607892,b- -64)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
ny=int32(*_u16(a,uint32(g)+26))
if ny==0{goto aH
}
*_i64(a,uint32(b)+48)=8589934592
Fn22868(m,n,9092008,b+48)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
nA=int32(*_u16(a,uint32(g)+26))
if uint32(nA)<2{goto aH
}
aY=1
gl:f2= *_i32(a,uint32(n)+16)
f3=f2+1
nB= *_i32(a,uint32(n)+8)
if uint32(nB)<=uint32(f3){goto gm
}
*_i32(a,uint32(n)+16)=f3
nD= *_i32(a,uint32(n)+4)
nE=44
*_u8(a,uint32(nD+f2))=uint8(nE)
gn: *_i32(a,uint32(b)+32)=aY
*_i32(a,uint32(b)+36)=aY+2
Fn22868(m,n,9092008,b+32)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
f4=aY+1
nG=int32(*_u16(a,uint32(g)+26))
if uint32(f4)<uint32(nG){aY=f4
goto gl
}
aH:Fn22868(m,n,9420391,0)
a=m.M
nH=m.ExcPending
if nH!=0{goto a
}
if n==0{goto gp
}
if n==27912880{goto gq
}
f5= *_i32(a,uint32(n)+4)
if f5==0{goto J
}
nI= *_i32(a,uint32(n)+16)
f6=0
*_u8(a,uint32(f5+nI))=uint8(f6)
nJ= *_i32(a,uint32(n)+12)
if nJ==f6{goto J
}
nK=int32(*_u8(a,uint32(n)+21))
if nK&4!=0{goto J
}
nL=Fn22875(m,n)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
at=nL
gr:nO= *(*int32)(unsafe.Add(a,_consts[53]))
if nO!=0{goto gs
}
gt:nW= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[nW].(func(*base.Module,int32))(m,n)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
if at==0{t=7
goto h
}
f7=0
nY=Fn22900(m,l0,at,-1,133,f7,g+108,f7)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
n0= *(*int32)(unsafe.Add(a,_consts[53]))
if n0!=0{goto gu
}
gv:n8= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[n8].(func(*base.Module,int32))(m,at)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
aZ=nY
aG:if aZ==0{goto fH
}
t=aZ
h:oa=Fn22924(m,l0)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
f8=oa
f9=t
goto b0
s:k7=Fn22924(m,l0)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
*_i32(a,uint32(b)+208)=k7
k9=Fn22877(m,8635152,b+208)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
*_i32(a,uint32(l5))=k9
if L==0{u=N
goto k
}
ap=L
aq=N
goto G
aC:L=0
N=7
goto s
fI: *_i32(a,uint32(b)+256)=fr
ao=Fn22877(m,8870541,b+256)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
if ao==0{goto aC
}
fs=0
ft=Fn22900(m,l0,ao,-1,128,fs,b+352,fs)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
if ft!=0{L=ao
N=ft
goto s
}
cD= *_i32(a,uint32(b)+352)
kP=Fn22901(m,cD)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
if kP==100{goto gw
}
cE= -64
gx:fu=Fn22907(m,cD)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
if fu!=0{L=ao
N=fu
goto s
}
kU=int32(*_u8(a,uint32(g)+23))
fv=kU*51+4
if fv<cE{goto gy
}
fw=cE
gz: *_i32(a,uint32(g)+16)=fw
ap=ao
aq=0
goto G
gw:kR=Fn22905(m,cD,0)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
cE=kR+ -64
goto gx
gy:fw=fv
goto gz
fJ:k0=Fn22905(m,cF,0)
a=m.M
k1=m.ExcPending
if k1!=0{goto a
}
*_i32(a,uint32(g)+16)=k0
goto fK
fL:lc= *(*int32)(unsafe.Add(a,_consts[55]))
ld=m.T0[lc].(func(*base.Module,int32)int32)(m,ap)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
lf=28166848
lg= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=lg-ld
lh=28166884
li= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=li-1
goto fM
fN:o=Fn22876(m,l0)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
*_i32(a,uint32(b)+196)=y
*_i32(a,uint32(b)+192)=z
Fn22868(m,o,8699541,b+192)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
ln=int32(*_u16(a,uint32(g)+26))
if ln!=0{goto gA
}
gB: *_i32(a,uint32(b)+164)=y
*_i32(a,uint32(b)+160)=z
Fn22868(m,o,9359481,b+160)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
*_i32(a,uint32(b)+148)=y
*_i32(a,uint32(b)+144)=z
Fn22868(m,o,9359411,b+144)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
ls= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+136)=ls
*_i32(a,uint32(b)+132)=y
*_i32(a,uint32(b)+128)=z
Fn22868(m,o,9549887,b+128)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
cH=7
if o==0{t=cH
goto h
}
if o==27912880{t=cH
goto h
}
fB= *_i32(a,uint32(o)+4)
if fB==0{goto K
}
lu= *_i32(a,uint32(o)+16)
fC=0
*_u8(a,uint32(fB+lu))=uint8(fC)
lv= *_i32(a,uint32(o)+12)
if lv==fC{goto K
}
lw=int32(*_u8(a,uint32(o)+21))
if lw&4!=0{goto K
}
lx=Fn22875(m,o)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
ar=lx
gC:lA= *(*int32)(unsafe.Add(a,_consts[53]))
if lA!=0{goto gD
}
gE:lI= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[lI].(func(*base.Module,int32))(m,o)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
if ar==0{t=cH
goto h
}
cI=0
fD=Fn22904(m,l0,ar,cI,cI,cI)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
lL= *(*int32)(unsafe.Add(a,_consts[53]))
if lL!=0{goto gF
}
gG:lT= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[lT].(func(*base.Module,int32))(m,ar)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
if fD!=0{t=fD
goto h
}
goto fO
gA:cG=0
gH: *_i32(a,uint32(b)+176)=cG
Fn22868(m,o,9091818,b+176)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
fA=cG+1
lp=int32(*_u16(a,uint32(g)+26))
if uint32(fA)<uint32(lp){cG=fA
goto gH
}
goto gB
K:lz= *_i32(a,uint32(o)+4)
ar=lz
goto gC
gD:lB= *(*int32)(unsafe.Add(a,_consts[55]))
lC=m.T0[lB].(func(*base.Module,int32)int32)(m,o)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
lE=28166848
lF= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=lF-lC
lG=28166884
lH= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=lH-1
goto gE
gF:lM= *(*int32)(unsafe.Add(a,_consts[55]))
lN=m.T0[lM].(func(*base.Module,int32)int32)(m,ar)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
lP=28166848
lQ= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=lQ-lN
lR=28166884
lS= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=lS-1
goto gG
fP:aQ=cJ+20
fE=aP
gI:cK= *_i32(a,uint32(aQ-16))
if cK!=0{goto gJ
}
gK:cL= *_i32(a,uint32(aQ))
if cL!=0{goto gL
}
gM:cM=fE+2
if as&2147483646!=cM{aQ=aQ+32
fE=cM
goto gI
}
if as&1==0{goto H
}
fF=cM
goto fQ
gJ:lX= *_i32(a,uint32(cK)+4)
lY= *_i32(a,uint32(cK))
*_i32(a,uint32(lX)+4)=lY
goto gK
gL:lZ= *_i32(a,uint32(cL)+4)
l7= *_i32(a,uint32(cL))
*_i32(a,uint32(lZ)+4)=l7
goto gM
aI:fR=fQ
fS=fP
goto fX
aJ:fP=fO
fQ=1
goto aI
fR:fH=0
fI=Fn23049(m,l0,fH,q+28,fH)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
if fI!=0{fO=fI
goto aJ
}
me= *_i32(a,uint32(l0)+20)
aR=me
goto fS
fT:fJ=4
cO=aR<<(uint(fJ)%32)-fJ
cP=aR+1
gN:mf= *_i32(a,uint32(l0)+16)
mg= *_i32(a,uint32(mf+cO))
mh=int32(*_u8(a,uint32(mg)+78))
if mh&1==0{goto gO
}
gP:fL=cP-1
if 2<uint32(fL){cO=cO-16
cP=fL
goto gN
}
goto fU
gO:fK=Fn23049(m,l0,cP-2,q+28,0)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
if fK!=0{fO=fK
goto aJ
}
goto gP
fV:mj= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=mj& -2
goto fW
aD:fN=0
fP=fN
fQ=fN
goto aI
fY:if r==0{goto y
}
if l0==0{goto aK
}
ml= *_i32(a,uint32(l0)+356)
if uint32(ml)<=uint32(r){goto aL
}
mm= *_i32(a,uint32(l0)+348)
if uint32(mm)<=uint32(r){goto gQ
}
mo= *_i32(a,uint32(l0)+352)
if uint32(r)<uint32(mo){goto aL
}
mp= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(r))=mp
*_i32(a,uint32(l0)+336)=r
y: *_i32(a,uint32(q)+20)=0
*_i32(a,uint32(q)+16)=9413803
fT=Fn23042(m,l0,8610042,q+16)
a=m.M
mC=m.ExcPending
if mC!=0{goto a
}
*_i32(a,uint32(q)+28)=fT
cQ=fT
aS=1
goto fZ
aK:ms= *(*int32)(unsafe.Add(a,_consts[53]))
if ms!=0{goto gR
}
gS:mA= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[mA].(func(*base.Module,int32))(m,r)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
goto y
aL:mq= *_i32(a,uint32(l0)+528)
if mq==0{goto aK
}
Fn22852(m,l0,r)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
goto y
gQ:mn= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(r))=mn
*_i32(a,uint32(l0)+344)=r
goto y
gR:mt= *(*int32)(unsafe.Add(a,_consts[55]))
mu=m.T0[mt].(func(*base.Module,int32)int32)(m,r)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
mw=28166848
mx= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=mx-mu
my=28166884
mz= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=mz-1
goto gS
f0:fV=8635152
goto f1
aE:mL= *(*int32)(unsafe.Add(a,_consts[53]))
if mL!=0{goto gT
}
gU:mT= *(*int32)(unsafe.Add(a,_consts[54]))
m.T0[mT].(func(*base.Module,int32))(m,s)
a=m.M
mU=m.ExcPending
if mU!=0{goto a
}
goto x
aF:mJ= *_i32(a,uint32(l0)+528)
if mJ==0{goto aE
}
Fn22852(m,l0,s)
a=m.M
mK=m.ExcPending
if mK!=0{goto a
}
goto x
f2:mG= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(s))=mG
*_i32(a,uint32(l0)+344)=s
goto x
gT:mM= *(*int32)(unsafe.Add(a,_consts[55]))
mN=m.T0[mM].(func(*base.Module,int32)int32)(m,s)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
mP=28166848
mQ= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=mQ-mN
mR=28166884
mS= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=mS-1
goto gU
f3:mV=int32(*_u8(a,uint32(l0)+87))
if mV==0{aT=fU
goto f5
}
goto f4
f6: *_i64(a,uint32(g)+48)=1048576
if aT==1{goto gc
}
O=aT
goto I
f7: *_i64(a,uint32(g)+48)=100
t=7
goto h
f8:cR= *_i32(a,uint32(b)+396)
m0=Fn22901(m,cR)
a=m.M
m1=m.ExcPending
if m1!=0{goto a
}
if m0==100{goto gV
}
hw=ht
gW:m3=Fn22907(m,cR)
a=m.M
m4=m.ExcPending
if m4!=0{goto a
}
cS=m3
hx=hw
goto f9
gV:hu=Fn22902(m,cR,0)
a=m.M
m2=m.ExcPending
if m2!=0{goto a
}
if hu<=100{goto gX
}
hv=hu
gY:hw=hv
goto gW
gX:hv=100
goto gY
ga:m6= *(*int32)(unsafe.Add(a,_consts[55]))
m7=m.T0[m6].(func(*base.Module,int32)int32)(m,aU)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
m9=28166848
na= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=na-m7
nb=28166884
nc= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=nc-1
goto gb
ge:nf=int32(*_u16(a,uint32(g)+26))
if nf!=0{fZ=8699433
goto gg
}
goto gf
gh:t=7
goto h
gi:nl= *(*int32)(unsafe.Add(a,_consts[55]))
nm=m.T0[nl].(func(*base.Module,int32)int32)(m,aX)
a=m.M
nn=m.ExcPending
if nn!=0{goto a
}
no=28166848
np= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=np-nm
nq=28166884
nr= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=nr-1
goto gj
gk:t=7
goto h
gm:Fn22863(m,n,9510910,1)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
goto gn
gp:t=7
goto h
gq:t=7
goto h
J:nN= *_i32(a,uint32(n)+4)
at=nN
goto gr
gs:nP= *(*int32)(unsafe.Add(a,_consts[55]))
nQ=m.T0[nP].(func(*base.Module,int32)int32)(m,n)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
nS=28166848
nT= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=nT-nQ
nU=28166884
nV= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=nV-1
goto gt
gu:n1= *(*int32)(unsafe.Add(a,_consts[55]))
n2=m.T0[n1].(func(*base.Module,int32)int32)(m,at)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
n4=28166848
n5= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[56]))=n5-n2
n6=28166884
n7= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[57]))=n7-1
goto gv
b1:gb=ga
goto b2
}
func Fn24737(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b6,b7,b8,e,i,b9,ca,b,cb,cc,cd,ay,N,ce,az,cf int32
var O,cg,P,ch,g,d,ci,cj,ck,c,f,cl,aA,C,cm,aB int32
var cn,Q,R,co,cp,cq,cr,aC,S,r,T,u,aD,U,aE,aF int32
var D,E,aG,aH,cs,aI,ct,V,aJ,aK,aL,aM,F,aN,aO,cu int32
var cv,cw,cx,k,aP,cy,W,cz,aQ,aR,j,aS,aT,G,aU,l int32
var X,n,aV,v,aW,o,Y,p,aX,w,aY,s,Z,x,aa,cA int32
var aZ,cB,cC,ab,a0,cD,a1,cE,a2,a3,a4,a5,a6,a7,a8,H int32
var a9,ba,ac,bb,ad,cF,bc,cG,cH,ae,bd,cI,cJ,cK,be,cL int32
var cM,af,bf,cN,cO,cP,bg,cQ,cR,ag,bh,cS,bi,cT,ah,bj int32
var cU,y,bk,bl,bm,bn,bo,bp,I,bq,br,ai,bs,cV,cW,aj int32
var cX,bt,cY,cZ,ak,c0,c1,bu,c2,c3,bv,bw,c4,c5,c6,c7 int32
var z,bx,by,c8,al,bz,c9,da,db,dc,dd,de,bA,df,dg,dh int32
var J,am,di,an,dj,dk,dl,dm,bB,dn,do,dp,bC,bD,dq,dr int32
var ds,dt,du,dv,dw,q,A,h,ao,dx,dy,ap,bE,dz,bF,bG int32
var dA,dB,aq,bH,dC,bI,dD,bJ,dE,dF,ar,bK,dG,B,bL,bM int32
var bN,bO,bP,bQ,K,bR,bS,as,bT,bU,at,dH,dI,au,dJ,dK int32
var dL,dM,dN,dO,dP,bV,t,bW,dQ,L int32
var bX,bY,av,bZ,dR,b0,dS,aw,b1,dT,b2,b3,ax,b4,dU,b5 int64
b6=m.G0
b7=m.G4
if b6-b7<65536{goto E
}
b8=m.G0
e=b8-32
m.G0=e
i=l1*l2
b9= *_i32(a,uint32(l3)+2168)
ca= *_i32(a,uint32(b9)+24)
b= *_i32(a,uint32(ca))
cb= *_i32(a,uint32(b)+12)
if cb!=0{t=i
goto g
}
if i==0{goto n
}
cc= *_i32(a,uint32(b))
if cc!=0{goto n
}
cd=int32(*_u8(a,uint32(l0)))
if uint32((cd-48)&255)<10{goto F
}
ay=1
G: *_i32(a,uint32(b))=ay
H:N=0
I:ce=int32(*_u8(a,uint32(l0+N)))
*_u8(a,uint32(e)+15)=uint8(ce)
az= *_i32(a,uint32(b)+16)
if az==0{goto J
}
g=az
K:d=g+96
ci=Fn25394(m,d,e+15,1)
a=m.M
cj=m.ExcPending
if cj!=0{goto d
}
if ci!=0{goto L
}
ck= *_i32(a,uint32(b))
switch ck-1{case 0:goto M
case 1:goto N
default:}
t=i+1
g:bW= *_i32(a,uint32(b)+16)
if bW==0{L=t
goto j
}
Fn24732(m,bW)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto d
}
*_i32(a,uint32(b)+16)=0
L=t
j:m.G0=e+32
return L
E:base.Wasm_trap_unreachable()
for{}
n:if i!=0{goto H
}
L=0
goto j
F:ay=2
goto G
O:L=i
goto j
J:cf= *(*int32)(unsafe.Add(a,_consts[73]))
O=m.T0[cf].(func(*base.Module,int32,int32)int32)(m,1,112)
a=m.M
cg=m.ExcPending
if cg!=0{goto d
}
*_i32(a,uint32(b)+16)=O
if O==0{goto P
}
bX=0
*_i64(a,uint32(b)+20)=bX
P=O+96
*_i32(a,uint32(P)+12)=10000
*_i32(a,uint32(P)+8)=0
*_i64(a,uint32(P))=bX
ch= *_i32(a,uint32(b)+16)
g=ch
goto K
d:return 0
P: *_i32(a,uint32(b)+12)=27
t=i
goto g
L: *_i32(a,uint32(b)+12)=27
t=i
goto g
a:bV=N+1
if bV!=i{N=bV
goto I
}
goto O
o:Fn24738(m,l3,g)
a=m.M
dP=m.ExcPending
if dP!=0{goto d
}
*_i32(a,uint32(b)+4)=1
goto a
b: *_i32(a,uint32(b)+12)=87
t=i
goto g
Q:if 10<=uint32((c-48)&255){goto b
}
goto a
R:if uint32((c-48)&255)<10{goto a
}
goto b
S:dI= *_i32(a,uint32(b)+8)
switch dI{case 0:goto T
case 1:goto U
case 2:goto V
default:goto a
}
p: *_i32(a,uint32(b)+20)=0
*_i64(a,uint32(b)+4)=3
goto a
N:q= *_i32(a,uint32(d)+4)
A= *_i32(a,uint32(d))
h=int32(*_i8(a,uint32(e)+15))
ao=h&255
dx= *_i32(a,uint32(b)+4)
switch dx{case 0:goto W
case 1:goto X
case 2:goto Y
case 3:goto S
default:goto a
}
M:c=int32(*_i8(a,uint32(e)+15))
f=c&255
cl= *_i32(a,uint32(b)+4)
switch cl{case 0:goto Z
case 1:goto k
case 2:goto aa
case 3:goto ab
case 4:goto ac
case 5:goto ad
case 6:goto ae
case 7:goto af
case 8:goto ag
case 9:default:goto a
}
J= *_i32(a,uint32(d)+4)
am= *_i32(a,uint32(d))
di= *_i32(a,uint32(b)+8)
switch di{case 0:goto ah
case 1:goto ai
case 2:goto aj
case 3:goto ak
case 4:goto al
case 5:goto am
case 6:goto an
case 7:goto ao
default:goto a
}
ag:bx= *_i32(a,uint32(d)+4)
by= *_i32(a,uint32(d))
c8= *_i32(a,uint32(b)+8)
switch c8{case 0:goto ap
case 1:goto aq
case 2:goto ar
default:goto a
}
af:bt= *_i32(a,uint32(d)+4)
cY= *_i32(a,uint32(d))
cZ= *_i32(a,uint32(b)+8)
switch cZ{case 0:goto as
case 1:goto at
case 2:goto au
case 3:goto av
case 4:goto aw
case 5:goto ax
default:goto a
}
ae:bg= *_i32(a,uint32(d)+4)
cQ= *_i32(a,uint32(d))
cR= *_i32(a,uint32(b)+8)
switch cR{case 0:goto ay
case 1:goto az
default:goto a
}
ad:be= *_i32(a,uint32(d)+4)
cL= *_i32(a,uint32(d))
cM= *_i32(a,uint32(b)+8)
switch cM{case 0:goto aA
case 1:goto aB
default:goto a
}
ac:bc= *_i32(a,uint32(d)+4)
cG= *_i32(a,uint32(d))
cH= *_i32(a,uint32(b)+8)
switch cH{case 0:goto aC
case 1:goto aD
default:goto a
}
ab:aZ= *_i32(a,uint32(d)+4)
cB= *_i32(a,uint32(d))
cC= *_i32(a,uint32(b)+8)
switch cC{case 0:goto aE
case 1:goto aF
default:goto a
}
aa:aP= *_i32(a,uint32(d))
cy= *_i32(a,uint32(b)+20)
W=cy+1
*_i32(a,uint32(b)+20)=W
if uint32(W)<=9{goto aG
}
if W!=10{goto a
}
if c!=32{goto b
}
aQ=0
*_u8(a,uint32(aP)+10)=uint8(aQ)
aR= *_i32(a,uint32(b)+24)
j=aP+aR
aS=int32(*_u8(a,uint32(j)))
if aS!=45{goto aH
}
aT=aQ
aI:if aS==114{goto aJ
}
G=aT
aK:aU=int32(*_u8(a,uint32(j)+1))
if aU==45{l=G
goto q
}
if aU==119{goto aL
}
l=G|16777216
q:X=int32(*_u8(a,uint32(j)+2))
switch X-115{case 0:goto aM
case 1,2,3,4:goto r
case 5:goto aN
default:}
if X==45{n=l
goto h
}
if X!=83{goto r
}
n=l|2048
h:aV=int32(*_u8(a,uint32(j)+3))
if aV==45{v=n
goto s
}
if aV==114{goto aO
}
v=n|16777216
s:aW=int32(*_u8(a,uint32(j)+4))
if aW==45{o=v
goto t
}
if aW==119{goto aP
}
o=v|16777216
t:Y=int32(*_u8(a,uint32(j)+5))
switch Y-115{case 0:goto aQ
case 1,2,3,4:goto u
case 5:goto aR
default:}
if Y==45{p=o
goto i
}
if Y!=83{goto u
}
p=o|1024
i:aX=int32(*_u8(a,uint32(j)+6))
if aX==45{w=p
goto v
}
if aX==114{goto aS
}
w=p|16777216
v:aY=int32(*_u8(a,uint32(j)+7))
if aY==45{s=w
goto w
}
if aY==119{goto aT
}
s=w|16777216
w:Z=int32(*_u8(a,uint32(j)+8))
switch Z-116{case 0:goto aU
case 1,2,3:goto b
case 4:goto aV
default:}
if Z==45{x=s
goto l
}
if Z!=84{goto b
}
x=s|512
l:if 16777215<uint32(x){goto b
}
aa= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aa)+16)=x
cA= *_i32(a,uint32(aa)+64)
*_i32(a,uint32(aa)+64)=cA|8
*_i32(a,uint32(b)+44)=aR
goto p
k:switch f-45{case 0:k=0
goto c
default:goto b
case 23:goto aW
case 53:goto aX
case 54:goto aY
case 55:goto aZ
case 63:goto a0
case 67:goto a1
case 70:goto a2
}
Z:aA= *_i32(a,uint32(d)+4)
C= *_i32(a,uint32(d))
cm= *_i32(a,uint32(b)+8)
switch cm{case 0:goto a3
case 1:goto a4
default:}
e:cx= *_i32(a,uint32(b)+4)
if cx!=1{goto a
}
goto k
a4:Q= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=Q+1
switch f-10{case 0:goto a5
default:goto e
case 3:goto a6
}
a3:if c!=116{*_i32(a,uint32(b)+4)=1
goto k
}
aB=1
*_i32(a,uint32(b)+8)=aB
cn= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=cn+aB
goto e
a5:cr=0
*_u8(a,uint32(Q+C))=uint8(cr)
aC=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if aC==0{goto a7
}
S=9605796
r=C
T=5
u=aC
a8:aD=int32(*_u8(a,uint32(r)))
if u!=aD{D=r
E=u
goto m
}
if aD==0{D=r
E=u
goto m
}
if T==0{D=r
E=u
goto m
}
U=1
aE=r+U
aF=int32(*_u8(a,uint32(S)))
if aF!=0{S=S+U
r=aE
T=T-U
u=aF
goto a8
}
D=aE
E=0
m:aG=D
aH=E
a9:cs=int32(*_u8(a,uint32(aG)))
if aH-cs!=0{goto b
}
*_i32(a,uint32(e)+16)=C+6
aI=e+16
ct= *_i32(a,uint32(aI))
V=ct
ba:aJ=int32(*_u8(a,uint32(V)))
if base.B2i32(aJ!=32)&base.B2i32(aJ!=9)==0{goto bb
}
aL= *_i32(a,uint32(e)+16)
aM=int32(*_u8(a,uint32(aL)))
if uint32((aM-48)&255)<=9{goto bc
}
aO=aM
bd:if aO&255!=0{goto b
}
*_i32(a,uint32(b)+4)=1
cu= *_i32(a,uint32(d)+4)
if cu!=0{goto be
}
bf: *_i32(a,uint32(d)+4)=0
goto e
a6: *_i32(a,uint32(b)+20)=Q
if aA==0{goto e
}
R=aA-1
co= *_i32(a,uint32(d)+4)
if uint32(R)<=uint32(co){goto bg
}
bh:goto e
bg: *_i32(a,uint32(d)+4)=R
cp= *_i32(a,uint32(d))
cq=0
*_u8(a,uint32(cp+R))=uint8(cq)
goto bh
a7:aG=C
aH=0
goto a9
bb:aK=V+1
*_i32(a,uint32(aI))=aK
V=aK
goto ba
bc:F=aL+1
bi: *_i32(a,uint32(e)+16)=F
aN=int32(*_u8(a,uint32(F)))
if uint32((aN-48)&255)<10{F=F+1
goto bi
}
aO=aN
goto bd
be:cv= *_i32(a,uint32(d))
cw=0
*_u8(a,uint32(cv))=uint8(cw)
goto bf
c: *_i32(a,uint32(g)+4)=k
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+4)=2
goto a
aW:k=7
goto c
aX:k=3
goto c
aY:k=4
goto c
a2:k=6
goto c
a1:k=5
goto c
a0:k=2
goto c
aZ:k=1
goto c
aG:cz=Fn37982(m,9198481,c,9)
a=m.M
if cz==0{goto b
}
goto a
aH:aT=16777216
goto aI
aJ:G=256
goto aK
aL:l=G|128
goto q
r:n=l|16777216
goto h
aM:n=l|2112
goto h
aN:n=l|64
goto h
aO:v=n|32
goto s
aP:o=v|16
goto t
u:p=o|16777216
goto i
aQ:p=o|1032
goto i
aR:p=o|8
goto i
aS:w=p|4
goto v
aT:s=w|2
goto w
aU:x=s|513
goto l
aV:x=s|1
goto l
aF:a0= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=a0+1
if c!=32{goto Q
}
cD= *_i32(a,uint32(b)+24)
a1=cB+cD
*_i32(a,uint32(e)+28)=a1
cE=0
*_u8(a,uint32(a1+a0))=uint8(cE)
a2=e+28
a3=e+16
bY=0
*_i64(a,uint32(a3))=bY
a4=8
a5= *_i32(a,uint32(a2))
a6=int32(*_u8(a,uint32(a5)))
if uint32((a6-58)&255)<246{ac=a4
goto x
}
a7=int32(*_u8(a,uint32(a6)+uint32(_consts[75])))
if a7==0{ac=a4
goto x
}
a8=a7
H=a5+1
av=bY
bj:bZ=base.I64_extend_i32_u(a8)&15
dR=base.I64_div_s(2147483647-bZ,int64(10))
if dR<av{goto bk
}
b0=av*10+bZ
a9=int32(*_u8(a,uint32(H)))
if uint32((a9-58)&255)<246{goto bl
}
ba=int32(*_u8(a,uint32(a9)+uint32(_consts[75])))
if ba!=0{a8=ba
H=H+1
av=b0
goto bj
}
bl: *_i32(a,uint32(a2))=H
*_i64(a,uint32(a3))=b0
ac=0
x:bb=ac
bm:if bb==0{goto bn
}
bo: *_i64(a,uint32(b)+4)=4
*_i64(a,uint32(b)+20)=0
goto a
aE:if c==32{goto a
}
if 9<uint32((c-48)&255){goto b
}
if aZ==0{goto b
}
ab=1
*_i32(a,uint32(b)+20)=ab
*_i32(a,uint32(b)+8)=ab
*_i32(a,uint32(b)+24)=aZ-ab
goto a
bk:bb=7
goto bm
bn:ad= *_i32(a,uint32(b)+16)
dS= *_i64(a,uint32(e)+16)
*_u32(a,uint32(ad)+40)=uint32(dS)
cF= *_i32(a,uint32(ad)+64)
*_i32(a,uint32(ad)+64)=cF|128
goto bo
aD:bd= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bd+1
if c!=32{goto a
}
cI= *_i32(a,uint32(b)+24)
cJ=0
*_u8(a,uint32(cG+cI+bd))=uint8(cJ)
*_i64(a,uint32(b)+4)=5
cK= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+32)=cK
*_i64(a,uint32(b)+20)=0
goto a
aC:if c==32{goto a
}
if bc==0{goto a
}
ae=1
*_i32(a,uint32(b)+20)=ae
*_i32(a,uint32(b)+8)=ae
*_i32(a,uint32(b)+24)=bc-ae
goto a
aB:bf= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bf+1
if c!=32{goto a
}
cN= *_i32(a,uint32(b)+24)
cO=0
*_u8(a,uint32(cL+cN+bf))=uint8(cO)
*_i64(a,uint32(b)+4)=6
cP= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+36)=cP
*_i64(a,uint32(b)+20)=0
goto a
aA:if c==32{goto a
}
if be==0{goto a
}
af=1
*_i32(a,uint32(b)+20)=af
*_i32(a,uint32(b)+8)=af
*_i32(a,uint32(b)+24)=be-af
goto a
az:bh= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bh+1
if c!=32{goto R
}
cS= *_i32(a,uint32(b)+24)
bi=cQ+cS
*_i32(a,uint32(e)+28)=bi
cT=0
*_u8(a,uint32(bi+bh))=uint8(cT)
ah=e+28
bj=e+16
cU= *_i32(a,uint32(ah))
y=cU
bp:bk=int32(*_u8(a,uint32(y)))
if base.B2i32(bk!=32)&base.B2i32(bk!=9)==0{goto bq
}
*_i64(a,uint32(bj))=0
bm=8
bn=int32(*_u8(a,uint32(y)))
if uint32((bn-58)&255)<246{ai=bm
goto y
}
bo=int32(*_u8(a,uint32(bn)+uint32(_consts[75])))
if bo==0{ai=bm
goto y
}
bp=bo
I=y+1
aw=0
br:b1=base.I64_extend_i32_u(bp)&15
dT=base.I64_div_u_s(b1^9223372036854775806,int64(10))
if dT<aw{goto bs
}
b2=aw*10+b1
bq=int32(*_u8(a,uint32(I)))
if 246<=uint32((bq-58)&255){goto bt
}
bu: *_i32(a,uint32(ah))=I
*_i64(a,uint32(bj))=b2
ai=0
y:bs=ai
bv:if bs!=0{goto a
}
cV= *_i32(a,uint32(e)+28)
cW=int32(*_u8(a,uint32(cV)))
if cW!=0{goto z
}
b3= *_i64(a,uint32(e)+16)
if b3==9223372036854775807{goto z
}
aj= *_i32(a,uint32(b)+16)
*_i64(a,uint32(aj)+32)=b3
cX= *_i32(a,uint32(aj)+64)
*_i32(a,uint32(aj)+64)=cX|64
z: *_i64(a,uint32(b)+4)=7
*_i64(a,uint32(b)+20)=0
goto a
ay:if c==32{goto a
}
if 9<uint32((c-48)&255){goto b
}
if bg==0{goto b
}
ag=1
*_i32(a,uint32(b)+20)=ag
*_i32(a,uint32(b)+8)=ag
*_i32(a,uint32(b)+24)=bg-ag
goto a
bq:bl=y+1
*_i32(a,uint32(ah))=bl
y=bl
goto bp
bs:bs=7
goto bv
bt:br=int32(*_u8(a,uint32(bq)+uint32(_consts[75])))
if br!=0{bp=br
I=I+1
aw=b2
goto br
}
goto bu
f: *_i32(a,uint32(b)+8)=z
goto a
ax:bw= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bw+1
if c==32{goto bw
}
if 245<uint32((c-58)&255){goto a
}
if 229<uint32((c&-33-91)&255){goto a
}
switch f-46{case 0,12:goto a
default:goto b
}
aw:c3= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c3+1
if c==32{goto a
}
bv=5
if uint32((c-48)&255)<10{z=bv
goto f
}
if uint32((c&-33-65)&255)<26{z=bv
goto f
}
goto b
av:c2= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c2+1
if c==32{goto bx
}
if uint32((c-48)&255)<10{goto a
}
if uint32((c-97)&255)<26{goto a
}
if c==46{goto a
}
if uint32((c-91)&255)<230{goto b
}
goto a
au:c1= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c1+1
if c==32{goto a
}
bu=3
if uint32((c-48)&255)<10{z=bu
goto f
}
if uint32((c&-33-65)&255)<26{z=bu
goto f
}
goto b
at:c0= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c0+1
if c==32{goto by
}
if uint32((c-48)&255)<10{goto a
}
if uint32((c-97)&255)<26{goto a
}
if c==46{goto a
}
if uint32((c-91)&255)<230{goto b
}
goto a
as:if c==32{goto a
}
if uint32((c-48)&255)<10{goto A
}
if uint32((c-97)&255)<26{goto A
}
if 25<uint32((c-65)&255){goto b
}
A:if bt==0{goto b
}
ak=1
*_i32(a,uint32(b)+20)=ak
*_i32(a,uint32(b)+24)=bt-ak
*_i32(a,uint32(b)+8)=ak
goto a
by: *_i32(a,uint32(b)+8)=2
goto a
bx: *_i32(a,uint32(b)+8)=4
goto a
B:z=0
goto f
bz: *_i32(a,uint32(b)+4)=8
goto B
bw:c4= *_i32(a,uint32(b)+24)
c5=0
*_u8(a,uint32(cY+c4+bw))=uint8(c5)
c6= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+40)=c6
c7= *_i32(a,uint32(g)+4)
if c7!=2{goto bz
}
*_i32(a,uint32(b)+4)=9
goto B
ar:if c!=10{goto b
}
dd= *_i32(a,uint32(b)+20)
de= *_i32(a,uint32(b)+24)
bA=1
df=0
*_u8(a,uint32(dd+(by+de)-bA))=uint8(df)
*_i32(a,uint32(b)+4)=bA
dg= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+28)=dg
Fn24738(m,l3,g)
a=m.M
dh=m.ExcPending
if dh!=0{goto d
}
goto a
aq:bz= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bz+1
switch f-10{case 0:goto bA
default:goto a
case 3:goto bB
}
ap:if c==32{goto a
}
if bx==0{goto a
}
al=1
*_i32(a,uint32(b)+20)=al
*_i32(a,uint32(b)+8)=al
*_i32(a,uint32(b)+24)=bx-al
goto a
bA:c9= *_i32(a,uint32(b)+24)
da=0
*_u8(a,uint32(by+c9+bz))=uint8(da)
*_i32(a,uint32(b)+4)=1
db= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+28)=db
Fn24738(m,l3,g)
a=m.M
dc=m.ExcPending
if dc!=0{goto d
}
goto a
bB: *_i32(a,uint32(b)+8)=2
goto a
ao:if c!=10{goto b
}
dt= *_i32(a,uint32(b)+20)
du= *_i32(a,uint32(b)+24)
dv=0
*_u8(a,uint32(dt+(am+du)-1))=uint8(dv)
dw= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+48)=dw
goto o
an:bD= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bD+1
switch f-10{case 0:goto bC
default:goto a
case 3:goto bD
}
am:if J==0{goto b
}
switch f-10{case 0,3:goto b
default:}
*_i32(a,uint32(b)+8)=6
bC=1
*_i32(a,uint32(b)+20)=bC
*_i32(a,uint32(b)+24)=J-bC
goto a
al:dm= *_i32(a,uint32(b)+20)
bB=dm+1
*_i32(a,uint32(b)+20)=bB
switch f-10{case 0,3:goto b
default:case 22:goto bE
}
*_i32(a,uint32(b)+8)=1
goto a
ak:dl= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=dl+1
if f!=62{goto bF
}
*_i32(a,uint32(b)+8)=4
goto a
aj:dk= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=dk+1
if f!=45{goto bG
}
*_i32(a,uint32(b)+8)=3
goto a
ai:dj= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=dj+1
switch f-10{case 0,3:goto b
default:goto a
case 22:goto bH
}
ah:if c==32{goto a
}
if J==0{goto a
}
an=1
*_i32(a,uint32(b)+20)=an
*_i32(a,uint32(b)+8)=an
*_i32(a,uint32(b)+24)=J-an
goto a
bH: *_i32(a,uint32(b)+8)=2
goto a
bI: *_i32(a,uint32(b)+8)=1
goto a
bG:switch f-10{case 0,3:goto b
default:goto bI
}
bJ: *_i32(a,uint32(b)+8)=1
goto a
bF:switch f-10{case 0,3:goto b
default:goto bJ
}
bE: *_i32(a,uint32(b)+8)=5
dn= *_i32(a,uint32(b)+24)
do=0
*_u8(a,uint32(am+dn+bB-4))=uint8(do)
dp= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+28)=dp
*_i64(a,uint32(b)+20)=0
goto a
bC:dq= *_i32(a,uint32(b)+24)
dr=0
*_u8(a,uint32(am+dq+bD))=uint8(dr)
ds= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+48)=ds
goto o
bD: *_i32(a,uint32(b)+8)=7
goto a
Y:dB= *_i32(a,uint32(b)+8)
switch dB{case 0:goto bK
case 1:goto bL
default:goto a
}
X:bE= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bE+1
dz= *_i32(a,uint32(b)+8)
switch dz{case 0:goto bM
case 1:goto bN
default:goto a
}
W:dy= *_i32(a,uint32(b)+20)
ap=dy+1
*_i32(a,uint32(b)+20)=ap
if uint32(ap)<=8{goto bO
}
if h!=32{goto b
}
if ap!=9{goto b
}
*_i64(a,uint32(b)+4)=1
goto a
bO:if 63<uint32(h){goto b
}
if int64(1)<<(uint(base.I64_extend_i32_u(h))%64)&287984085547089921==0{goto b
}
goto a
bN:if h==32{goto bP
}
dA=Fn37982(m,9362341,h,15)
a=m.M
if dA==0{goto b
}
goto a
bM:if ao==9{goto a
}
if ao==32{goto a
}
*_i32(a,uint32(b)+8)=1
goto a
bP:bF= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+40)=bF
bG=0
*_u8(a,uint32(bF+A+bE))=uint8(bG)
*_i32(a,uint32(b)+20)=bG
*_i64(a,uint32(b)+4)=2
goto a
bL:bH= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bH+1
if h!=32{goto a
}
dC= *_i32(a,uint32(b)+24)
bI=0
*_u8(a,uint32(A+dC+bH))=uint8(bI)
dD= *_i32(a,uint32(b)+24)
bJ=A+dD
dE=Fn37990(m,9357608,bJ)
a=m.M
if dE==bI{goto bQ
}
*_i32(a,uint32(e)+16)=bJ
ar=e+16
bK=g+32
dG= *_i32(a,uint32(ar))
B=dG
bR:bL=int32(*_u8(a,uint32(B)))
if base.B2i32(bL!=32)&base.B2i32(bL!=9)==0{goto bS
}
*_i64(a,uint32(bK))=0
bN=8
bO=int32(*_u8(a,uint32(B)))
if uint32((bO-58)&255)<246{as=bN
goto C
}
bP=int32(*_u8(a,uint32(bO)+uint32(_consts[75])))
if bP==0{as=bN
goto C
}
bQ=bP
K=B+1
ax=0
bT:b4=base.I64_extend_i32_u(bQ)&15
dU=base.I64_div_u_s(b4^9223372036854775806,int64(10))
if dU<ax{goto bU
}
b5=ax*10+b4
bR=int32(*_u8(a,uint32(K)))
if 246<=uint32((bR-58)&255){goto bV
}
bW: *_i32(a,uint32(ar))=K
*_i64(a,uint32(bK))=b5
as=0
C:bT=as
bX:if bT!=0{goto b
}
bU= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bU)+4)=0
at=bU
bY:dH= *_i32(a,uint32(at)+64)
*_i32(a,uint32(at)+64)=dH|64
goto p
bK:if h==32{goto a
}
if q==0{goto a
}
aq=1
*_i32(a,uint32(b)+20)=aq
*_i32(a,uint32(b)+8)=aq
*_i32(a,uint32(b)+24)=q-aq
goto a
bQ: *_i64(a,uint32(g)+32)=0
*_i32(a,uint32(g)+4)=1
dF= *_i32(a,uint32(b)+16)
at=dF
goto bY
bS:bM=B+1
*_i32(a,uint32(ar))=bM
B=bM
goto bR
bU:bT=7
goto bX
bV:bS=int32(*_u8(a,uint32(bR)+uint32(_consts[75])))
if bS!=0{bQ=bS
K=K+1
ax=b5
goto bT
}
goto bW
D:Fn24738(m,l3,g)
a=m.M
dO=m.ExcPending
if dO!=0{goto d
}
*_i64(a,uint32(b)+4)=0
goto a
V:if h!=10{goto b
}
dN= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+28)=dN
goto D
U:dJ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=dJ+1
if q==0{goto b
}
switch ao-10{case 0:goto bZ
default:goto a
case 3:goto b0
}
T:if h==32{goto a
}
if q==0{goto a
}
au=1
*_i32(a,uint32(b)+20)=au
*_i32(a,uint32(b)+8)=au
*_i32(a,uint32(b)+24)=q-au
goto a
bZ:dL= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+28)=dL
dM=0
*_u8(a,uint32(q+A-1))=uint8(dM)
goto D
b0: *_i32(a,uint32(b)+8)=2
dK=0
*_u8(a,uint32(q+A-1))=uint8(dK)
goto a
}
func Fn25690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var dN,iX,b,iY,iZ,g,i0,i1,i2,ap,i3,i4,i5,i6,i7,i8 int32
var i9,ja,aq,ar,as,jb,dO,jc,at,L,dP,dQ,dR,au,dS,dT int32
var av,aw,dU,dV,ax,ay,dW,az,aA,dX,aB,aC,dY,dZ,d0,d1 int32
var d2,d3,d4,d5,jd,aD,d6,d7,aE,d8,aF,aG,d9,aH,aI,ea int32
var aJ,aK,eb,ec,aL,je,jf,jg,jh,aM,ji,jj,jk,jl,jm,jn int32
var r,aN,aO,aP,jo,ed,jp,aQ,N,ee,ef,eg,aR,eh,ei,aS int32
var aT,ej,ek,aU,aV,el,aW,aX,em,aY,aZ,en,eo,ep,eq,er int32
var es,et,eu,jq,a0,ev,ew,a1,ex,a2,a3,ey,a4,a5,ez,a6 int32
var a7,eA,eB,a8,jr,s,a9,ba,bb,js,eC,jt,bc,O,eD,eE int32
var eF,bd,eG,eH,be,bf,eI,eJ,bg,bh,eK,bi,bj,eL,bk,bl int32
var eM,eN,eO,eP,eQ,eR,eS,eT,ju,bm,eU,eV,bn,eW,bo,bp int32
var eX,bq,br,eY,bs,bt,eZ,e0,bu,e1,e2,e3,jv,bv,jw,jx int32
var jy,jz,jA,bw,e4,t,bx,by,bz,jB,e5,jC,bA,P,e6,e7 int32
var e8,bB,e9,fa,bC,bD,fb,fc,bE,bF,fd,bG,bH,fe,bI,bJ int32
var ff,fg,fh,fi,fj,fk,fl,fm,jD,bK,fn,fo,bL,fp,bM,bN int32
var fq,bO,bP,fr,bQ,bR,fs,ft,bS,Q,jE,fu,fv,bT,u,fw int32
var fx,fy,jF,fz,bU,v,bV,fA,fB,jG,jH,fC,fD,fE,fF,fG int32
var R,jI,jJ,jK,bW,S,jL,fH,bX,w,fI,fJ,fK,jM,fL,bY int32
var x,bZ,fM,fN,jN,jO,fO,fP,fQ,fR,fS,T,jP,jQ,jR,jS int32
var fT,U,jT,jU,jV,jW,jX,f,V,jY,y,fU,fV,jZ,fW,fX int32
var fY,b0,fZ,j0,b1,j1,j2,f0,f1,f2,j3,j4,j5,j6,z,j7 int32
var b2,j8,j9,ka,kb,kc,kd,h,f3,f4,f5,ke,f6,kf,kg,f7 int32
var kh,ki,f8,f9,kj,kk,kl,km,kn,ko,kp,kq,kr,ks,kt,ku int32
var kv,kw,kx,ga,ky,kz,kA,kB,kC,kD,kE,kF,gb,kG,kH,kI int32
var kJ,kK,kL,kM,kN,gc,kO,kP,gd,kQ,kR,kS,kT,kU,kV,i int32
var ge,A,b3,kW,gf,b4,gg,b5,b6,gh,gi,b7,kX,b8,j,kY int32
var kZ,k0,k1,k2,k3,k4,k5,k6,k,gj,b9,B,ca,k7,gk,cb int32
var gl,cc,cd,gm,gn,ce,k8,cf,l,k9,la,lb,lc,ld,le,lf int32
var lg,C,cg,ch,ci,lh,gp,li,cj,W,gq,gr,gs,ck,gt,gu int32
var cl,cm,gv,gw,cn,co,gx,cp,cq,gy,cr,cs,gz,gA,gB,gC int32
var gD,gE,gF,gG,lj,ct,gH,gI,cu,gJ,cv,cw,gK,cx,cy,gL int32
var cz,cA,gM,gN,cB,lk,D,cC,cD,cE,ll,gO,lm,cF,X,gP int32
var gQ,gR,cG,gS,gT,cH,cI,gU,gV,cJ,cK,gW,cL,cM,gX,cN int32
var cO,gY,gZ,g0,g1,g2,g3,g4,g5,ln,cP,g6,g7,cQ,g8,cR int32
var cS,g9,cT,cU,ha,cV,cW,hb,hc,cX,hd,he,hf,lo,cY,lp int32
var lq,lr,ls,cZ,hg,E,c0,c1,c2,lt,hh,lu,c3,Y,hi,hj int32
var hk,c4,hl,hm,c5,c6,hn,ho,c7,c8,hp,c9,da,hq,db,dc int32
var hr,hs,ht,hu,hv,hw,hx,hy,lv,dd,hz,hA,de,hB,df,dg int32
var hC,dh,di,hD,dj,dk,hE,hF,dl,Z,lw,hG,hH,dm,F,hI int32
var hJ,hK,lx,hL,dn,G,do,hM,hN,ly,lz,hO,hP,hQ,hR,hS int32
var aa,lA,lB,lC,dp,ab,lD,hT,dq,H,hU,hV,hW,lE,hX,dr int32
var I,ds,hY,hZ,lF,lG,h0,h1,h2,h3,h4,ac,lH,lI,ad,h5 int32
var lJ,lK,lL,lM,lN,lO,lP,lQ,dt,ae,lR,lS,af,h6,lT,du int32
var h7,lU,lV,lW,lX,h8,lY,lZ,ma,dv,h9,mb,mc,md,me,mf int32
var mg,ia,ib,e,mh,dw,ic,mi,mj,mk,ml,id,mm,mn,mo,dx int32
var ie,mp,mq,mr,ms,mt,mu,mv,mw,dy,ig,mx,my,mz,mA,mB int32
var mC,mD,mE,dz,ih,mF,mG,mH,mI,mJ,mK,mL,mM,ii,dA,ij int32
var dB,ik,dC,il,mN,mO,mP,dD,mQ,mR,mS,im,mT,mU,in,mV int32
var mW,mX,dE,io,mY,mZ,m0,m1,m2,m3,m4,m5,m6,m7,m8,m9 int32
var na,ag,ip,nb,nc,nd,ne,nf,ng,nh,ni,dF,ah,nj,nk,nl int32
var nm,nn,no,np,nq,nr,ns,nt,iq,ai,nu,nv,nw,ir,aj,nx int32
var ny,nz,nA,nB,nC,nD,nE,nF,dG,nG,nH,nI,is,it,nJ,nK int32
var nL,dH,nM,ak,nN,nO,n,nP,nQ,nR,J,iu,nS,nT,nU,nV int32
var nW,iv,nX,nY,nZ,n0,iw,n1,n2,n3,n4,ix,n5,n6,iy,iz int32
var n7,n8,n9,dI,oa,al,ob,oc,o,od,oe,of,K,iA,og,oh int32
var oi,oj,ok,iB,ol,om,on,oo,iC,op,oq,or,os,iD,ot,ou int32
var iE,iF,ov,ow,ox,dJ,oy,iG,oz,oA,am,oB,oC,oD,oE,oF int32
var oG,iH,oH,oI,iI,iJ,oJ,oK,oL,dK,oM,iK,oN,oO,an,oP int32
var oQ,oR,oS,oT,oU,iL,oV,oW,dL,iM,oX,oY,iN,iO,iP,oZ int32
var o0,ao,dM,iQ,o1,o2,iR,iS,iT,iU,o3,o4,iV,c,d,o5 int32
var p,q int32
var iW int64
_,_,_,_,_,_,_,_,_,_,_=jj,jm,lf,nJ,n7,ov,oD,oJ,oR,oX,o1
dN=l6
iX=m.G0
b=iX-32
m.G0=b
*_i32(a,uint32(b)+28)=l5
if l4<=383{goto P
}
if l4==512{g=64
goto h
}
if l4!=384{goto s
}
g=48
h:i0= *_i32(a,uint32(l10))
switch i0{case 0:goto Q
default:c=0
d=b
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
}
b:Fn25691(m,l0,l10)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
p=c
q=d
e:m.G0=q+32
return p
R:g=20
goto h
s:iY=Fn25714(m,l0,-14,9035118)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
c=iY
d=b
goto b
P:if l4==1{goto R
}
if l4!=256{goto s
}
g=32
goto h
a:return 0
x:ir=l10+12
aj=Fn25734(m,l0,21,ir,l10+92,l10+144)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
if aj== -37{p=aj
q=b
goto e
}
if aj!=0{goto S
}
nA= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=nA|4
nB= *_i32(a,uint32(ir))
nC= *_i32(a,uint32(l0)+12)
m.T0[nC].(func(*base.Module,int32,int32))(m,nB,l0)
a=m.M
nD=m.ExcPending
if nD!=0{goto a
}
nE= *_i32(a,uint32(l0)+88)
if nE==0{goto T
}
U:is= *_i32(a,uint32(l0)+280)
it= *_i32(a,uint32(is)+40)
if it!=0{goto V
}
dH=is
W:nM= *_i32(a,uint32(dH)+28)
if nM==0{goto i
}
ak=0
*_i32(a,uint32(b)+16)=ak
*_i32(a,uint32(b)+12)=ak
*_i32(a,uint32(b)+8)=ak
*_i32(a,uint32(b)+4)=ak
nN= *_i32(a,uint32(dH)+12)
Fn25694(m,l4,l0,l10,b+16,nN,9332724)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
n= *_i32(a,uint32(b)+16)
if n==0{goto X
}
nP= *_i32(a,uint32(l0)+280)
nQ= *_i32(a,uint32(nP)+16)
Fn25694(m,l4,l0,l10,b+12,nQ,9324597)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
J= *_i32(a,uint32(b)+12)
if J==0{goto Y
}
iu= *_i32(a,uint32(l0)+280)
nS= *_i32(a,uint32(iu)+28)
nT=m.T0[nS].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,iu,n,b+8,J,b+4,1,l0+284)
a=m.M
nU=m.ExcPending
if nU!=0{goto a
}
if nT==0{goto Z
}
nV= *_i32(a,uint32(l0)+12)
m.T0[nV].(func(*base.Module,int32,int32))(m,n,l0)
a=m.M
nW=m.ExcPending
if nW!=0{goto a
}
iv=J
aa:nX= *_i32(a,uint32(l0)+12)
m.T0[nX].(func(*base.Module,int32,int32))(m,iv,l0)
a=m.M
nY=m.ExcPending
if nY!=0{goto a
}
c= -5
d=b
goto b
w:iq=0
ai=Fn25764(m,l0,l10+80,1,iq,iq)
a=m.M
nu=m.ExcPending
if nu!=0{goto a
}
if ai== -37{p=ai
q=b
goto e
}
if ai!=0{goto ab
}
*_i32(a,uint32(l10))=6
goto x
v:f3=l10+8
f4=l10+88
f5=Fn25734(m,l0,l7,f3,f4,l10+144)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
if f5!=0{goto ac
}
f7= *_i32(a,uint32(f4))
if uint32(f7)<=4{goto ad
}
*_i32(a,uint32(b)+24)=f7
f8= *_i32(a,uint32(f3))
*_i32(a,uint32(b)+16)=f8
*_i32(a,uint32(b)+20)=f8+1
f9= *_i32(a,uint32(l0)+112)
if f9!=0{goto ae
}
af:kl=Fn25730(m,l0,b+16,l0+112,b+12)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
if kl!=0{goto ag
}
kp= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+116)=kp
kq=Fn25629(m,b+8)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
if kq==0{goto y
}
ks= *_i32(a,uint32(l0)+112)
kt= *_i32(a,uint32(l0)+116)
ku=Fn25624(m,b+8,ks,kt)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
if ku==0{goto y
}
kw=Fn25625(m,b+8,l0+120)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
if kw!=0{ga=1
goto ah
}
y:ga=0
ah: *_i32(a,uint32(l0)+136)=ga
ky=Fn25623(m,b+8)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
if ky==0{goto z
}
kA= *_i32(a,uint32(l0)+112)
kB= *_i32(a,uint32(l0)+116)
kC=Fn25624(m,b+8,kA,kB)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
if kC==0{goto z
}
kE=Fn25625(m,b+8,l0+140)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
if kE!=0{gb=1
goto ai
}
z:gb=0
ai: *_i32(a,uint32(l0)+160)=gb
kG=Fn25626(m,b+8)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
if kG==0{goto A
}
kI= *_i32(a,uint32(l0)+112)
kJ= *_i32(a,uint32(l0)+116)
kK=Fn25624(m,b+8,kI,kJ)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if kK==0{goto A
}
kM=Fn25625(m,b+8,l0+164)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
if kM!=0{gc=1
goto aj
}
A:gc=0
aj: *_i32(a,uint32(l0)+196)=gc
kO= *_i32(a,uint32(l0)+112)
kP= *_i32(a,uint32(l0)+116)
gd=l0+108
kQ= *_i32(a,uint32(l0)+104)
kR= *_i32(a,uint32(kQ)+8)
kS=m.T0[kR].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,kO,kP,gd)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
if kS!=0{goto ak
}
i=b+16
ge=l10+128
A= -1
if i==0{j=A
goto c
}
b3= *_i32(a,uint32(i)+8)
kW= *_i32(a,uint32(i))
gf=b3+kW
b4= *_i32(a,uint32(i)+4)
gg=gf-b4
if uint32(gg)<4{j=A
goto c
}
if uint32(b3)<uint32(gg){j=A
goto c
}
b5= *_i32(a,uint32(b4))
b6=b4+4
*_i32(a,uint32(i)+4)=b6
gh=gf-b6
if uint32(b3)<uint32(gh){j=A
goto c
}
gi=8
b7=int32(uint32((b5^base.I32_rotr(b5,int32(16)))&-16711936)>>(uint(gi)%32))^base.I32_rotr(b5,gi)
if uint32(gh)<uint32(b7){j=A
goto c
}
*_i32(a,uint32(l10+116))=b6
kX= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=kX+b7
b8=0
if ge==b8{j=b8
goto c
}
*_i32(a,uint32(ge))=b7
j=b8
c:if j!=0{goto al
}
k0= *_i32(a,uint32(l10)+108)
k1= *_i32(a,uint32(l10)+128)
k2= *_i32(a,uint32(l10)+116)
k3=Fn25633(m,k0,k1,k2)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
if k3!=0{goto am
}
k=b+16
gj=l10+124
b9=l10+136
B= -1
if k==0{l=B
goto d
}
ca= *_i32(a,uint32(k)+8)
k7= *_i32(a,uint32(k))
gk=ca+k7
cb= *_i32(a,uint32(k)+4)
gl=gk-cb
if uint32(gl)<4{l=B
goto d
}
if uint32(ca)<uint32(gl){l=B
goto d
}
cc= *_i32(a,uint32(cb))
cd=cb+4
*_i32(a,uint32(k)+4)=cd
gm=gk-cd
if uint32(ca)<uint32(gm){l=B
goto d
}
gn=8
ce=int32(uint32((cc^base.I32_rotr(cc,int32(16)))&-16711936)>>(uint(gn)%32))^base.I32_rotr(cc,gn)
if uint32(gm)<uint32(ce){l=B
goto d
}
*_i32(a,uint32(gj))=cd
k8= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=k8+ce
cf=0
if b9==cf{l=cf
goto d
}
*_i32(a,uint32(b9))=ce
l=cf
d:if l!=0{goto an
}
lb= *_i32(a,uint32(l10)+112)
lc= *_i32(a,uint32(l10)+108)
ld= *_i32(a,uint32(l10+100))
le= *_i32(a,uint32(l10)+96)
lf=Fn17298(m,lb,lc,ld,l2,le)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
C= *_i32(a,uint32(l10)+112)
cg=0
ch= *_i32(a,uint32(C)+4)
ci=ch-1
lh=int32(*_u8(a,uint32(C)+16))
if lh&4!=0{goto ao
}
if ch==0{goto ap
}
lj= *_i32(a,uint32(C))
ct= *_i32(a,uint32(lj+ci<<2))
gH=0
gI=16
cu=int32(uint32(ct)>>(uint(gI)%32))
if cu!=0{goto aq
}
gJ=gH
ar:if cu!=0{goto as
}
cv=ct
at:cw=int32(uint32(cv)>>8)
if cw!=0{goto au
}
gK=0
av:if cw!=0{goto aw
}
cx=cv
ax:cy=int32(uint32(cx)>>4)
if cy!=0{goto ay
}
gL=0
az:if cy!=0{goto aA
}
cz=cx
aB:cA=int32(uint32(cz)>>2)
if cA!=0{goto aC
}
gM=0
aD:if cA!=0{goto aE
}
gN=cz
aF:cB=ci<<5|base.B2i32(ct!=gH)|gJ|gK|gL|gM+base.B2i32(1<uint32(gN))
B:lk=base.I32_div_s(cB+7,int32(8))
*_i32(a,uint32(l10)+132)=lk+5
D= *_i32(a,uint32(l10)+112)
cC=0
cD= *_i32(a,uint32(D)+4)
cE=cD-1
ll=int32(*_u8(a,uint32(D)+16))
if ll&4!=0{goto aG
}
if cD==0{goto aH
}
ln= *_i32(a,uint32(D))
cP= *_i32(a,uint32(ln+cE<<2))
g6=0
g7=16
cQ=int32(uint32(cP)>>(uint(g7)%32))
if cQ!=0{goto aI
}
g8=g6
aJ:if cQ!=0{goto aK
}
cR=cP
aL:cS=int32(uint32(cR)>>8)
if cS!=0{goto aM
}
g9=0
aN:if cS!=0{goto aO
}
cT=cR
aP:cU=int32(uint32(cT)>>4)
if cU!=0{goto aQ
}
ha=0
aR:if cU!=0{goto aS
}
cV=cT
aT:cW=int32(uint32(cV)>>2)
if cW!=0{goto aU
}
hb=0
aV:if cW!=0{goto aW
}
hc=cV
aX:cX=cE<<5|base.B2i32(cP!=g6)|g8|g9|ha|hb+base.B2i32(1<uint32(hc))
C:hd= *_i32(a,uint32(l10)+132)
if cX&7!=0{goto aY
}
hf=hd
aZ:lo= *_i32(a,uint32(l0)+4)
cY=m.T0[lo].(func(*base.Module,int32,int32)int32)(m,hf,l0)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
*_i32(a,uint32(l10)+120)=cY
if cY==0{goto a0
}
ls= *_i32(a,uint32(l10)+132)
cZ=ls-4
hg=8
*_i32(a,uint32(cY))=int32(uint32((cZ^base.I32_rotr(cZ,int32(16)))&-16711936)>>(uint(hg)%32))^base.I32_rotr(cZ,hg)
E= *_i32(a,uint32(l10)+112)
c0=0
c1= *_i32(a,uint32(E)+4)
c2=c1-1
lt=int32(*_u8(a,uint32(E)+16))
if lt&4!=0{goto a1
}
if c1==0{goto a2
}
lv= *_i32(a,uint32(E))
dd= *_i32(a,uint32(lv+c2<<2))
hz=0
hA=16
de=int32(uint32(dd)>>(uint(hA)%32))
if de!=0{goto a3
}
hB=hz
a4:if de!=0{goto a5
}
df=dd
a6:dg=int32(uint32(df)>>8)
if dg!=0{goto a7
}
hC=0
a8:if dg!=0{goto a9
}
dh=df
ba:di=int32(uint32(dh)>>4)
if di!=0{goto bb
}
hD=0
bc:if di!=0{goto bd
}
dj=dh
be:dk=int32(uint32(dj)>>2)
if dk!=0{goto bf
}
hE=0
bg:if dk!=0{goto bh
}
hF=dj
bi:dl=c2<<5|base.B2i32(dd!=hz)|hB|hC|hD|hE+base.B2i32(1<uint32(hF))
D:if dl&7!=0{goto bj
}
lC= *_i32(a,uint32(l10)+120)
dp=0
*_u8(a,uint32(lC)+4)=uint8(dp)
ab= *_i32(a,uint32(l10)+112)
lD= *_i32(a,uint32(l10)+120)
hT=lD+5
dq=Fn17304(m,ab)
a=m.M
H=base.I32_div_s(dq+7,int32(8))
hU= *_i32(a,uint32(ab)+8)
if hU==dp{goto bk
}
if uint32(dq+14)<15{goto bl
}
hV=1
hW=0
lE= *_i32(a,uint32(ab)+4)
hX=2
dr=hW-lE<<(uint(hX)%32)
I=hW
ds=H
hY=dp
bm:hZ=31
lF= *_i32(a,uint32(ab))
lG= *_i32(a,uint32(lF+I&-4))
h0=255
h1=dr>>(uint(hZ)%32)&int32(uint32(lG)>>(uint(I<<3)%32))&h0
h2=h1+hY
*_u8(a,uint32(ds+(hT-hV)))=uint8(h2)
h3=1
h4=ds-h3
if h4!=0{dr=dr+h3
I=int32(uint32(I+(hV-hU<<(uint(hX)%32)))>>(uint(hZ)%32))+I
ds=h4
hY=base.B2i32(uint32(h2&h0)<uint32(h1))
goto bm
}
bn:ac=H
j:if 0<ac{goto E
}
lH=Fn25714(m,l0,-41,8813395)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
c=lH
d=b
goto b
u:jW= *_i32(a,uint32(l0)+84)
if jW!=0{goto bo
}
bp: *_i32(a,uint32(l10))=4
goto v
t:jR= *_i32(a,uint32(l10)+4)
jS= *_i32(a,uint32(l10)+84)
fT=0
U=Fn25764(m,l0,jR,jS,fT,fT)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
if U== -37{p=U
q=b
goto e
}
if U!=0{goto bq
}
*_i32(a,uint32(l10))=3
goto u
Q: *_i32(a,uint32(l10)+120)=0
*_i64(a,uint32(l10)+4)=0
i1=Fn17282(m)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
*_i32(a,uint32(l10)+96)=i1
ap=l10+100
i3=Fn17308(m)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
*_i32(a,uint32(ap))=i3
i5=Fn17308(m)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
*_i32(a,uint32(l10)+104)=i5
i7=Fn17308(m)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
*_i32(a,uint32(l10)+108)=i7
i9=Fn17308(m)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
iW=0
*_i64(a,uint32(l10)+144)=iW
*_i32(a,uint32(l10)+112)=i9
*_i64(a,uint32(l10)+152)=iW
aq=0
ar= *_i32(a,uint32(l2)+4)
as=ar-1
jb=int32(*_u8(a,uint32(l2)+16))
if jb&4!=0{goto br
}
if ar==0{goto bs
}
jd= *_i32(a,uint32(l2))
aD= *_i32(a,uint32(jd+as<<2))
d6=0
d7=16
aE=int32(uint32(aD)>>(uint(d7)%32))
if aE!=0{goto bt
}
d8=d6
bu:if aE!=0{goto bv
}
aF=aD
bw:aG=int32(uint32(aF)>>8)
if aG!=0{goto bx
}
d9=0
by:if aG!=0{goto bz
}
aH=aF
bA:aI=int32(uint32(aH)>>4)
if aI!=0{goto bB
}
ea=0
bC:if aI!=0{goto bD
}
aJ=aH
bE:aK=int32(uint32(aJ)>>2)
if aK!=0{goto bF
}
eb=0
bG:if aK!=0{goto bH
}
ec=aJ
bI:aL=as<<5|base.B2i32(aD!=d6)|d8|d9|ea|eb+base.B2i32(1<uint32(ec))
F:if 16385<=aL{goto bJ
}
jg= *_i32(a,uint32(l10)+104)
jh= *_i32(a,uint32(l10)+96)
aM=0
ji= *_i32(a,uint32(ap))
jj=Fn17647(m,aM,ji,l3<<3-1,aM,-1,aM)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
jl= *_i32(a,uint32(ap))
jm=Fn17298(m,jg,l1,jl,l2,jh)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
r= *_i32(a,uint32(l10)+104)
aN=0
aO= *_i32(a,uint32(r)+4)
aP=aO-1
jo=int32(*_u8(a,uint32(r)+16))
if jo&4!=0{goto bK
}
if aO==0{goto bL
}
jq= *_i32(a,uint32(r))
a0= *_i32(a,uint32(jq+aP<<2))
ev=0
ew=16
a1=int32(uint32(a0)>>(uint(ew)%32))
if a1!=0{goto bM
}
ex=ev
bN:if a1!=0{goto bO
}
a2=a0
bP:a3=int32(uint32(a2)>>8)
if a3!=0{goto bQ
}
ey=0
bR:if a3!=0{goto bS
}
a4=a2
bT:a5=int32(uint32(a4)>>4)
if a5!=0{goto bU
}
ez=0
bV:if a5!=0{goto bW
}
a6=a4
bX:a7=int32(uint32(a6)>>2)
if a7!=0{goto bY
}
eA=0
bZ:if a7!=0{goto b0
}
eB=a6
b1:a8=aP<<5|base.B2i32(a0!=ev)|ex|ey|ez|eA+base.B2i32(1<uint32(eB))
G:jr=base.I32_div_s(a8+7,int32(8))
*_i32(a,uint32(l10)+84)=jr+6
s= *_i32(a,uint32(l10)+104)
a9=0
ba= *_i32(a,uint32(s)+4)
bb=ba-1
js=int32(*_u8(a,uint32(s)+16))
if js&4!=0{goto b2
}
if ba==0{goto b3
}
ju= *_i32(a,uint32(s))
bm= *_i32(a,uint32(ju+bb<<2))
eU=0
eV=16
bn=int32(uint32(bm)>>(uint(eV)%32))
if bn!=0{goto b4
}
eW=eU
b5:if bn!=0{goto b6
}
bo=bm
b7:bp=int32(uint32(bo)>>8)
if bp!=0{goto b8
}
eX=0
b9:if bp!=0{goto ca
}
bq=bo
cb:br=int32(uint32(bq)>>4)
if br!=0{goto cc
}
eY=0
cd:if br!=0{goto ce
}
bs=bq
cf:bt=int32(uint32(bs)>>2)
if bt!=0{goto cg
}
eZ=0
ch:if bt!=0{goto ci
}
e0=bs
cj:bu=bb<<5|base.B2i32(bm!=eU)|eW|eX|eY|eZ+base.B2i32(1<uint32(e0))
H:e1= *_i32(a,uint32(l10)+84)
if bu&7!=0{goto ck
}
e3=e1
cl:jv= *_i32(a,uint32(l0)+4)
bv=m.T0[jv].(func(*base.Module,int32,int32)int32)(m,e3,l0)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
*_i32(a,uint32(l10)+4)=bv
if bv==0{goto cm
}
*_u8(a,uint32(bv))=uint8(dN)
jz= *_i32(a,uint32(l10)+4)
jA= *_i32(a,uint32(l10)+84)
bw=jA-5
e4=8
*_i32(a,uint32(jz+1))=int32(uint32((bw^base.I32_rotr(bw,int32(16)))&-16711936)>>(uint(e4)%32))^base.I32_rotr(bw,e4)
t= *_i32(a,uint32(l10)+104)
bx=0
by= *_i32(a,uint32(t)+4)
bz=by-1
jB=int32(*_u8(a,uint32(t)+16))
if jB&4!=0{goto cn
}
if by==0{goto co
}
jD= *_i32(a,uint32(t))
bK= *_i32(a,uint32(jD+bz<<2))
fn=0
fo=16
bL=int32(uint32(bK)>>(uint(fo)%32))
if bL!=0{goto cp
}
fp=fn
cq:if bL!=0{goto cr
}
bM=bK
cs:bN=int32(uint32(bM)>>8)
if bN!=0{goto ct
}
fq=0
cu:if bN!=0{goto cv
}
bO=bM
cw:bP=int32(uint32(bO)>>4)
if bP!=0{goto cx
}
fr=0
cy:if bP!=0{goto cz
}
bQ=bO
cA:bR=int32(uint32(bQ)>>2)
if bR!=0{goto cB
}
fs=0
cC:if bR!=0{goto cD
}
ft=bQ
cE:bS=bz<<5|base.B2i32(bK!=fn)|fp|fq|fr|fs+base.B2i32(1<uint32(ft))
I:if bS&7!=0{goto cF
}
jK= *_i32(a,uint32(l10)+4)
bW=0
*_u8(a,uint32(jK)+5)=uint8(bW)
S= *_i32(a,uint32(l10)+104)
jL= *_i32(a,uint32(l10)+4)
fH=jL+6
bX=Fn17304(m,S)
a=m.M
w=base.I32_div_s(bX+7,int32(8))
fI= *_i32(a,uint32(S)+8)
if fI==bW{goto cG
}
if uint32(bX+14)<15{goto cH
}
fJ=1
fK=0
jM= *_i32(a,uint32(S)+4)
fL=2
bY=fK-jM<<(uint(fL)%32)
x=fK
bZ=w
fM=bW
cI:fN=31
jN= *_i32(a,uint32(S))
jO= *_i32(a,uint32(jN+x&-4))
fO=255
fP=bY>>(uint(fN)%32)&int32(uint32(jO)>>(uint(x<<3)%32))&fO
fQ=fP+fM
*_u8(a,uint32(bZ+(fH-fJ)))=uint8(fQ)
fR=1
fS=bZ-fR
if fS!=0{bY=bY+fR
x=int32(uint32(x+(fJ-fI<<(uint(fL)%32)))>>(uint(fN)%32))+x
bZ=fS
fM=base.B2i32(uint32(fQ&fO)<uint32(fP))
goto cI
}
cJ:T=w
k:if 0<T{goto J
}
jP=Fn25714(m,l0,-41,8996351)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
c=jP
d=b
goto b
br:dO= *_i32(a,uint32(l2)+8)
if 0<dO{goto cK
}
d4=aq
cL:if ar!=0{goto cM
}
d5=0
cN:aL=d5
goto F
cK:jc= *_i32(a,uint32(l2))
at=jc
L=as
dP=aq
dQ=dO
dR=aq
cO:if L!=0{goto cP
}
au= -1
cQ:dS=0
dT=16
av= *_i32(a,uint32(at))
aw=int32(uint32(av)>>(uint(dT)%32))
if aw!=0{goto cR
}
dU=dS
cS:dV=0
if aw!=0{goto cT
}
ax=av
cU:ay=int32(uint32(ax)>>8)
if ay!=0{goto cV
}
dW=dV
cW:if ay!=0{goto cX
}
az=ax
cY:aA=int32(uint32(az)>>4)
if aA!=0{goto cZ
}
dX=0
c0:if aA!=0{goto c1
}
aB=az
c2:aC=int32(uint32(aB)>>2)
if aC!=0{goto c3
}
dY=0
c4:if aC!=0{goto c5
}
dZ=aB
c6:if L!=0{goto c7
}
d0=dU|base.B2i32(av!=dV)|dW|dX|dY+base.B2i32(1<uint32(dZ))
c8:d1=(au^-1)&32+dP+d0
d2=1
d3=dQ-d2
if d3!=0{at=at+4
L=L-d2
dP=d1
dQ=d3
dR=au
goto cO
}
d4=d1
goto cL
cP:au=dR
goto cQ
cR:dU=dT
goto cS
cT:ax=aw
goto cU
cV:dW=8
goto cW
cX:az=ay
goto cY
cZ:dX=4
goto c0
c1:aB=aA
goto c2
c3:dY=2
goto c4
c5:dZ=aC
goto c6
c7:d0=dS
goto c8
cM:d5=d4
goto cN
bs:aL=0
goto F
bt:d8=d7
goto bu
bv:aF=aE
goto bw
bx:d9=8
goto by
bz:aH=aG
goto bA
bB:ea=4
goto bC
bD:aJ=aI
goto bE
bF:eb=2
goto bG
bH:ec=aK
goto bI
bJ:je=Fn25714(m,l0,-34,8959629)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
c=je
d=b
goto b
bK:ed= *_i32(a,uint32(r)+8)
if 0<ed{goto c9
}
et=aN
da:if aO!=0{goto db
}
eu=0
dc:a8=eu
goto G
c9:jp= *_i32(a,uint32(r))
aQ=jp
N=aP
ee=aN
ef=ed
eg=aN
dd:if N!=0{goto de
}
aR= -1
df:eh=0
ei=16
aS= *_i32(a,uint32(aQ))
aT=int32(uint32(aS)>>(uint(ei)%32))
if aT!=0{goto dg
}
ej=eh
dh:ek=0
if aT!=0{goto di
}
aU=aS
dj:aV=int32(uint32(aU)>>8)
if aV!=0{goto dk
}
el=ek
dl:if aV!=0{goto dm
}
aW=aU
dn:aX=int32(uint32(aW)>>4)
if aX!=0{goto do
}
em=0
dp:if aX!=0{goto dq
}
aY=aW
dr:aZ=int32(uint32(aY)>>2)
if aZ!=0{goto ds
}
en=0
dt:if aZ!=0{goto du
}
eo=aY
dv:if N!=0{goto dw
}
ep=ej|base.B2i32(aS!=ek)|el|em|en+base.B2i32(1<uint32(eo))
dx:eq=(aR^-1)&32+ee+ep
er=1
es=ef-er
if es!=0{aQ=aQ+4
N=N-er
ee=eq
ef=es
eg=aR
goto dd
}
et=eq
goto da
de:aR=eg
goto df
dg:ej=ei
goto dh
di:aU=aT
goto dj
dk:el=8
goto dl
dm:aW=aV
goto dn
do:em=4
goto dp
dq:aY=aX
goto dr
ds:en=2
goto dt
du:eo=aZ
goto dv
dw:ep=eh
goto dx
db:eu=et
goto dc
bL:a8=0
goto G
bM:ex=ew
goto bN
bO:a2=a1
goto bP
bQ:ey=8
goto bR
bS:a4=a3
goto bT
bU:ez=4
goto bV
bW:a6=a5
goto bX
bY:eA=2
goto bZ
b0:eB=a7
goto b1
b2:eC= *_i32(a,uint32(s)+8)
if 0<eC{goto dy
}
eS=a9
dz:if ba!=0{goto dA
}
eT=0
dB:bu=eT
goto H
dy:jt= *_i32(a,uint32(s))
bc=jt
O=bb
eD=a9
eE=eC
eF=a9
dC:if O!=0{goto dD
}
bd= -1
dE:eG=0
eH=16
be= *_i32(a,uint32(bc))
bf=int32(uint32(be)>>(uint(eH)%32))
if bf!=0{goto dF
}
eI=eG
dG:eJ=0
if bf!=0{goto dH
}
bg=be
dI:bh=int32(uint32(bg)>>8)
if bh!=0{goto dJ
}
eK=eJ
dK:if bh!=0{goto dL
}
bi=bg
dM:bj=int32(uint32(bi)>>4)
if bj!=0{goto dN
}
eL=0
dO:if bj!=0{goto dP
}
bk=bi
dQ:bl=int32(uint32(bk)>>2)
if bl!=0{goto dR
}
eM=0
dS:if bl!=0{goto dT
}
eN=bk
dU:if O!=0{goto dV
}
eO=eI|base.B2i32(be!=eJ)|eK|eL|eM+base.B2i32(1<uint32(eN))
dW:eP=(bd^-1)&32+eD+eO
eQ=1
eR=eE-eQ
if eR!=0{bc=bc+4
O=O-eQ
eD=eP
eE=eR
eF=bd
goto dC
}
eS=eP
goto dz
dD:bd=eF
goto dE
dF:eI=eH
goto dG
dH:bg=bf
goto dI
dJ:eK=8
goto dK
dL:bi=bh
goto dM
dN:eL=4
goto dO
dP:bk=bj
goto dQ
dR:eM=2
goto dS
dT:eN=bl
goto dU
dV:eO=eG
goto dW
dA:eT=eS
goto dB
b3:bu=0
goto H
b4:eW=eV
goto b5
b6:bo=bn
goto b7
b8:eX=8
goto b9
ca:bq=bp
goto cb
cc:eY=4
goto cd
ce:bs=br
goto cf
cg:eZ=2
goto ch
ci:e0=bt
goto cj
ck:e2=e1-1
*_i32(a,uint32(l10)+84)=e2
e3=e2
goto cl
cm:jx=Fn25714(m,l0,-6,8644531)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
c=jx
d=b
goto b
J: *_i32(a,uint32(l10))=2
goto t
cn:e5= *_i32(a,uint32(t)+8)
if 0<e5{goto dX
}
fl=bx
dY:if by!=0{goto dZ
}
fm=0
d0:bS=fm
goto I
dX:jC= *_i32(a,uint32(t))
bA=jC
P=bz
e6=bx
e7=e5
e8=bx
d1:if P!=0{goto d2
}
bB= -1
d3:e9=0
fa=16
bC= *_i32(a,uint32(bA))
bD=int32(uint32(bC)>>(uint(fa)%32))
if bD!=0{goto d4
}
fb=e9
d5:fc=0
if bD!=0{goto d6
}
bE=bC
d7:bF=int32(uint32(bE)>>8)
if bF!=0{goto d8
}
fd=fc
d9:if bF!=0{goto ea
}
bG=bE
eb:bH=int32(uint32(bG)>>4)
if bH!=0{goto ec
}
fe=0
ed:if bH!=0{goto ee
}
bI=bG
ef:bJ=int32(uint32(bI)>>2)
if bJ!=0{goto eg
}
ff=0
eh:if bJ!=0{goto ei
}
fg=bI
ej:if P!=0{goto ek
}
fh=fb|base.B2i32(bC!=fc)|fd|fe|ff+base.B2i32(1<uint32(fg))
el:fi=(bB^-1)&32+e6+fh
fj=1
fk=e7-fj
if fk!=0{bA=bA+4
P=P-fj
e6=fi
e7=fk
e8=bB
goto d1
}
fl=fi
goto dY
d2:bB=e8
goto d3
d4:fb=fa
goto d5
d6:bE=bD
goto d7
d8:fd=8
goto d9
ea:bG=bF
goto eb
ec:fe=4
goto ed
ee:bI=bH
goto ef
eg:ff=2
goto eh
ei:fg=bJ
goto ej
ek:fh=e9
goto el
dZ:fm=fl
goto d0
co:bS=0
goto I
cp:fp=fo
goto cq
cr:bM=bL
goto cs
ct:fq=8
goto cu
cv:bO=bN
goto cw
cx:fr=4
goto cy
cz:bQ=bP
goto cA
cB:fs=2
goto cC
cD:ft=bR
goto cE
cF:Q= *_i32(a,uint32(l10)+104)
jE= *_i32(a,uint32(l10)+4)
fu=jE+5
fv=0
bT=Fn17304(m,Q)
a=m.M
u=base.I32_div_s(bT+7,int32(8))
fw= *_i32(a,uint32(Q)+8)
if fw==fv{goto em
}
if uint32(bT+14)<15{goto en
}
fx=1
fy=0
jF= *_i32(a,uint32(Q)+4)
fz=2
bU=fy-jF<<(uint(fz)%32)
v=fy
bV=u
fA=fv
eo:fB=31
jG= *_i32(a,uint32(Q))
jH= *_i32(a,uint32(jG+v&-4))
fC=255
fD=bU>>(uint(fB)%32)&int32(uint32(jH)>>(uint(v<<3)%32))&fC
fE=fD+fA
*_u8(a,uint32(bV+(fu-fx)))=uint8(fE)
fF=1
fG=bV-fF
if fG!=0{bU=bU+fF
v=int32(uint32(v+(fx-fw<<(uint(fz)%32)))>>(uint(fB)%32))+v
bV=fG
fA=base.B2i32(uint32(fE&fC)<uint32(fD))
goto eo
}
ep:R=u
l:if 0<R{goto J
}
jI=Fn25714(m,l0,-41,8996351)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
c=jI
d=b
goto b
em:if uint32(bT+14)<15{goto eq
}
if u==0{goto ep
}
base.MemoryFill(m,fu,int32(0),u)
R=u
goto l
eq:R=0
goto l
en:R=0
goto l
cG:if uint32(bX+14)<15{goto er
}
if w==0{goto cJ
}
base.MemoryFill(m,fH,int32(0),w)
T=w
goto k
er:T=0
goto k
cH:T=0
goto k
bq:jU=Fn25714(m,l0,U,8964809)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
c=jU
d=b
goto b
bo:jX=m.G0
f=jX-272
m.G0=f
V=l10+160
jY= *_i32(a,uint32(V))
if jY==0{goto es
}
et:j6= *_i32(a,uint32(l0)+356)
if j6!=0{goto eu
}
ev:z=Fn25763(m,l0)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
if z== -37{h= -37
goto f
}
if z<0{goto ew
}
if z==0{goto K
}
b2=0
j8=Fn25733(m,l0,z&255,f+268,f+264,b2,b2,b2)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
if j8!=0{goto K
}
ka= *_i32(a,uint32(f)+268)
kb= *_i32(a,uint32(l0)+12)
m.T0[kb].(func(*base.Module,int32,int32))(m,ka,l0)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
*_i32(a,uint32(V))=0
ex:h=z
f:m.G0=f+272
if h== -37{p= -37
q=b
goto e
}
if h<=0{c=h
d=b
goto b
}
*_i32(a,uint32(l0)+84)=0
goto bp
es:y=1
ey:fU=y+f
fV=1
jZ=y+fV
*_u8(a,uint32(fU))=uint8(jZ)
*_u8(a,uint32(fU-fV))=uint8(y)
fW=y+2
if fW!=255{y=fW
goto ey
}
fX=0
*_u8(a,uint32(f)+254)=uint8(fX)
fY=Fn37997(m,f)
a=m.M
if fY==fX{goto L
}
b0=f
fZ=fY
ez:j0=int32(*_u8(a,uint32(b0)))
b1=0
j1=Fn25733(m,l0,j0,f+268,f+264,b1,b1,b1)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
if j1!=0{goto eA
}
f2= *_i32(a,uint32(f)+268)
j3=int32(*_u8(a,uint32(f2)))
j4= *_i32(a,uint32(l0)+12)
m.T0[j4].(func(*base.Module,int32,int32))(m,f2,l0)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
h=j3
goto f
L: *_i32(a,uint32(V))=2
goto et
eA:f0=1
f1=fZ-f0
if f1!=0{b0=b0+f0
fZ=f1
goto ez
}
goto L
eu:h= -13
goto f
eB:h= -13
goto f
K:kd= *_i32(a,uint32(l0)+356)
if kd==0{goto ev
}
goto eB
ew: *_i32(a,uint32(V))=0
goto ex
ac:f6= -37
if f5==f6{p=f6
q=b
goto e
}
kf=Fn25714(m,l0,-9,8406887)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
c=kf
d=b
goto b
ad:kh=Fn25714(m,l0,-14,9331064)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
c=kh
d=b
goto b
ae:kj= *_i32(a,uint32(l0)+12)
m.T0[kj].(func(*base.Module,int32,int32))(m,f9,l0)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
*_i64(a,uint32(l0)+112)=0
goto af
ag:kn=Fn25714(m,l0,-6,8414323)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
c=kn
d=b
goto b
ak:kU=Fn25714(m,l0,-10,9331019)
a=m.M
kV=m.ExcPending
if kV!=0{goto a
}
c=kU
d=b
goto b
al:kY=Fn25714(m,l0,-10,8883825)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
c=kY
d=b
goto b
am:k5=Fn25714(m,l0,-10,8883854)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
c=k5
d=b
goto b
an:k9=Fn25714(m,l0,-10,8860497)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
c=k9
d=b
goto b
ao:gp= *_i32(a,uint32(C)+8)
if 0<gp{goto eC
}
gF=cg
eD:if ch!=0{goto eE
}
gG=0
eF:cB=gG
goto B
eC:li= *_i32(a,uint32(C))
cj=li
W=ci
gq=cg
gr=gp
gs=cg
eG:if W!=0{goto eH
}
ck= -1
eI:gt=0
gu=16
cl= *_i32(a,uint32(cj))
cm=int32(uint32(cl)>>(uint(gu)%32))
if cm!=0{goto eJ
}
gv=gt
eK:gw=0
if cm!=0{goto eL
}
cn=cl
eM:co=int32(uint32(cn)>>8)
if co!=0{goto eN
}
gx=gw
eO:if co!=0{goto eP
}
cp=cn
eQ:cq=int32(uint32(cp)>>4)
if cq!=0{goto eR
}
gy=0
eS:if cq!=0{goto eT
}
cr=cp
eU:cs=int32(uint32(cr)>>2)
if cs!=0{goto eV
}
gz=0
eW:if cs!=0{goto eX
}
gA=cr
eY:if W!=0{goto eZ
}
gB=gv|base.B2i32(cl!=gw)|gx|gy|gz+base.B2i32(1<uint32(gA))
e0:gC=(ck^-1)&32+gq+gB
gD=1
gE=gr-gD
if gE!=0{cj=cj+4
W=W-gD
gq=gC
gr=gE
gs=ck
goto eG
}
gF=gC
goto eD
eH:ck=gs
goto eI
eJ:gv=gu
goto eK
eL:cn=cm
goto eM
eN:gx=8
goto eO
eP:cp=co
goto eQ
eR:gy=4
goto eS
eT:cr=cq
goto eU
eV:gz=2
goto eW
eX:gA=cs
goto eY
eZ:gB=gt
goto e0
eE:gG=gF
goto eF
ap:cB=0
goto B
aq:gJ=gI
goto ar
as:cv=cu
goto at
au:gK=8
goto av
aw:cx=cw
goto ax
ay:gL=4
goto az
aA:cz=cy
goto aB
aC:gM=2
goto aD
aE:gN=cA
goto aF
aG:gO= *_i32(a,uint32(D)+8)
if 0<gO{goto e1
}
g4=cC
e2:if cD!=0{goto e3
}
g5=0
e4:cX=g5
goto C
e1:lm= *_i32(a,uint32(D))
cF=lm
X=cE
gP=cC
gQ=gO
gR=cC
e5:if X!=0{goto e6
}
cG= -1
e7:gS=0
gT=16
cH= *_i32(a,uint32(cF))
cI=int32(uint32(cH)>>(uint(gT)%32))
if cI!=0{goto e8
}
gU=gS
e9:gV=0
if cI!=0{goto fa
}
cJ=cH
fb:cK=int32(uint32(cJ)>>8)
if cK!=0{goto fc
}
gW=gV
fd:if cK!=0{goto fe
}
cL=cJ
ff:cM=int32(uint32(cL)>>4)
if cM!=0{goto fg
}
gX=0
fh:if cM!=0{goto fi
}
cN=cL
fj:cO=int32(uint32(cN)>>2)
if cO!=0{goto fk
}
gY=0
fl:if cO!=0{goto fm
}
gZ=cN
fn:if X!=0{goto fo
}
g0=gU|base.B2i32(cH!=gV)|gW|gX|gY+base.B2i32(1<uint32(gZ))
fp:g1=(cG^-1)&32+gP+g0
g2=1
g3=gQ-g2
if g3!=0{cF=cF+4
X=X-g2
gP=g1
gQ=g3
gR=cG
goto e5
}
g4=g1
goto e2
e6:cG=gR
goto e7
e8:gU=gT
goto e9
fa:cJ=cI
goto fb
fc:gW=8
goto fd
fe:cL=cK
goto ff
fg:gX=4
goto fh
fi:cN=cM
goto fj
fk:gY=2
goto fl
fm:gZ=cO
goto fn
fo:g0=gS
goto fp
e3:g5=g4
goto e4
aH:cX=0
goto C
aI:g8=g7
goto aJ
aK:cR=cQ
goto aL
aM:g9=8
goto aN
aO:cT=cS
goto aP
aQ:ha=4
goto aR
aS:cV=cU
goto aT
aU:hb=2
goto aV
aW:hc=cW
goto aX
aY:he=hd-1
*_i32(a,uint32(l10)+132)=he
hf=he
goto aZ
a0:lq=Fn25714(m,l0,-6,9269598)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
c=lq
d=b
goto b
E: *_i32(a,uint32(l10)+140)=b+28
ad= *_i32(a,uint32(b)+28)
h5=0
if l4<=383{goto fq
}
if l4!=384{goto fr
}
lN=Fn25627(m,ad)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
ae=lN
m:if ae==0{goto fs
}
af=l10+16
h6= *_i32(a,uint32(l0)+268)
if h6!=0{goto ft
}
dv=22
h9=8
*_i32(a,uint32(af))=int32(uint32((dv^base.I32_rotr(dv,int32(16)))&-16711936)>>(uint(h9)%32))^base.I32_rotr(dv,h9)
mb= *_i32(a,uint32(b)+28)
mc=Fn25693(m,l4,mb,af,4)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
me= *_i32(a,uint32(b)+28)
mf=Fn25693(m,l4,me,9425266,22)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
ia=mc&mf&1
fu:ib=16
e=l10+ib
mh= *_i32(a,uint32(l0)+212)
dw=Fn37997(m,mh)
a=m.M
ic=8
*_i32(a,uint32(e))=int32(uint32((dw^base.I32_rotr(dw,ib))&-16711936)>>(uint(ic)%32))^base.I32_rotr(dw,ic)
mi= *_i32(a,uint32(b)+28)
mj=Fn25693(m,l4,mi,e,4)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
ml= *_i32(a,uint32(b)+28)
id= *_i32(a,uint32(l0)+212)
mm=Fn37997(m,id)
a=m.M
mn=Fn25693(m,l4,ml,id,mm)
a=m.M
mo=m.ExcPending
if mo!=0{goto a
}
dx= *_i32(a,uint32(l0)+276)
ie=8
*_i32(a,uint32(e))=int32(uint32((dx^base.I32_rotr(dx,int32(16)))&-16711936)>>(uint(ie)%32))^base.I32_rotr(dx,ie)
mp= *_i32(a,uint32(b)+28)
mq=Fn25693(m,l4,mp,e,4)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
ms= *_i32(a,uint32(b)+28)
mt= *_i32(a,uint32(l0)+272)
mu= *_i32(a,uint32(l0)+276)
mv=Fn25693(m,l4,ms,mt,mu)
a=m.M
mw=m.ExcPending
if mw!=0{goto a
}
dy= *_i32(a,uint32(l0)+220)
ig=8
*_i32(a,uint32(e))=int32(uint32((dy^base.I32_rotr(dy,int32(16)))&-16711936)>>(uint(ig)%32))^base.I32_rotr(dy,ig)
mx= *_i32(a,uint32(b)+28)
my=Fn25693(m,l4,mx,e,4)
a=m.M
mz=m.ExcPending
if mz!=0{goto a
}
mA= *_i32(a,uint32(b)+28)
mB= *_i32(a,uint32(l0)+216)
mC= *_i32(a,uint32(l0)+220)
mD=Fn25693(m,l4,mA,mB,mC)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
dz= *_i32(a,uint32(l0)+116)
ih=8
*_i32(a,uint32(e))=int32(uint32((dz^base.I32_rotr(dz,int32(16)))&-16711936)>>(uint(ih)%32))^base.I32_rotr(dz,ih)
mF= *_i32(a,uint32(b)+28)
mG=Fn25693(m,l4,mF,e,4)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
mI= *_i32(a,uint32(b)+28)
mJ= *_i32(a,uint32(l0)+112)
mK= *_i32(a,uint32(l0)+116)
mL=Fn25693(m,l4,mI,mJ,mK)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
ii=mG&(mD&(my&(mv&(mq&(mn&(ia&mj))))))&mL
if dN==32{goto fv
}
dD=ii
fw:if l8!=0{goto fx
}
im=dD
fy:mT= *_i32(a,uint32(b)+28)
mU= *_i32(a,uint32(l10)+4)
in=1
mV= *_i32(a,uint32(l10)+84)
mW=Fn25693(m,l4,mT,mU+in,mV-in)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
dE= *_i32(a,uint32(l10)+128)
io=8
*_i32(a,uint32(e))=int32(uint32((dE^base.I32_rotr(dE,int32(16)))&-16711936)>>(uint(io)%32))^base.I32_rotr(dE,io)
mY= *_i32(a,uint32(b)+28)
mZ=Fn25693(m,l4,mY,e,4)
a=m.M
m0=m.ExcPending
if m0!=0{goto a
}
m1= *_i32(a,uint32(b)+28)
m2= *_i32(a,uint32(l10)+116)
m3= *_i32(a,uint32(l10)+128)
m4=Fn25693(m,l4,m1,m2,m3)
a=m.M
m5=m.ExcPending
if m5!=0{goto a
}
m6= *_i32(a,uint32(b)+28)
m7= *_i32(a,uint32(l10)+120)
m8= *_i32(a,uint32(l10)+132)
m9=Fn25693(m,l4,m6,m7,m8)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
if mZ&(im&mW)&m4&m9!=0{goto fz
}
fA:nj=Fn25714(m,l0,-54,8830031)
a=m.M
nk=m.ExcPending
if nk!=0{goto a
}
c=nj
d=b
goto b
a1:hh= *_i32(a,uint32(E)+8)
if 0<hh{goto fB
}
hx=c0
fC:if c1!=0{goto fD
}
hy=0
fE:dl=hy
goto D
fB:lu= *_i32(a,uint32(E))
c3=lu
Y=c2
hi=c0
hj=hh
hk=c0
fF:if Y!=0{goto fG
}
c4= -1
fH:hl=0
hm=16
c5= *_i32(a,uint32(c3))
c6=int32(uint32(c5)>>(uint(hm)%32))
if c6!=0{goto fI
}
hn=hl
fJ:ho=0
if c6!=0{goto fK
}
c7=c5
fL:c8=int32(uint32(c7)>>8)
if c8!=0{goto fM
}
hp=ho
fN:if c8!=0{goto fO
}
c9=c7
fP:da=int32(uint32(c9)>>4)
if da!=0{goto fQ
}
hq=0
fR:if da!=0{goto fS
}
db=c9
fT:dc=int32(uint32(db)>>2)
if dc!=0{goto fU
}
hr=0
fV:if dc!=0{goto fW
}
hs=db
fX:if Y!=0{goto fY
}
ht=hn|base.B2i32(c5!=ho)|hp|hq|hr+base.B2i32(1<uint32(hs))
fZ:hu=(c4^-1)&32+hi+ht
hv=1
hw=hj-hv
if hw!=0{c3=c3+4
Y=Y-hv
hi=hu
hj=hw
hk=c4
goto fF
}
hx=hu
goto fC
fG:c4=hk
goto fH
fI:hn=hm
goto fJ
fK:c7=c6
goto fL
fM:hp=8
goto fN
fO:c9=c8
goto fP
fQ:hq=4
goto fR
fS:db=da
goto fT
fU:hr=2
goto fV
fW:hs=dc
goto fX
fY:ht=hl
goto fZ
fD:hy=hx
goto fE
a2:dl=0
goto D
a3:hB=hA
goto a4
a5:df=de
goto a6
a7:hC=8
goto a8
a9:dh=dg
goto ba
bb:hD=4
goto bc
bd:dj=di
goto be
bf:hE=2
goto bg
bh:hF=dk
goto bi
bj:Z= *_i32(a,uint32(l10)+112)
lw= *_i32(a,uint32(l10)+120)
hG=lw+4
hH=0
dm=Fn17304(m,Z)
a=m.M
F=base.I32_div_s(dm+7,int32(8))
hI= *_i32(a,uint32(Z)+8)
if hI==hH{goto f0
}
if uint32(dm+14)<15{goto f1
}
hJ=1
hK=0
lx= *_i32(a,uint32(Z)+4)
hL=2
dn=hK-lx<<(uint(hL)%32)
G=hK
do=F
hM=hH
f2:hN=31
ly= *_i32(a,uint32(Z))
lz= *_i32(a,uint32(ly+G&-4))
hO=255
hP=dn>>(uint(hN)%32)&int32(uint32(lz)>>(uint(G<<3)%32))&hO
hQ=hP+hM
*_u8(a,uint32(do+(hG-hJ)))=uint8(hQ)
hR=1
hS=do-hR
if hS!=0{dn=dn+hR
G=int32(uint32(G+(hJ-hI<<(uint(hL)%32)))>>(uint(hN)%32))+G
do=hS
hM=base.B2i32(uint32(hQ&hO)<uint32(hP))
goto f2
}
f3:aa=F
n:if 0<aa{goto E
}
lA=Fn25714(m,l0,-41,8813395)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
c=lA
d=b
goto b
f0:if uint32(dm+14)<15{goto f4
}
if F==0{goto f3
}
base.MemoryFill(m,hG,int32(0),F)
aa=F
goto n
f4:aa=0
goto n
f1:aa=0
goto n
bk:if uint32(dq+14)<15{goto f5
}
if H==0{goto bn
}
base.MemoryFill(m,hT,int32(0),H)
ac=H
goto j
f5:ac=0
goto j
bl:ac=0
goto j
o:ae=dt
goto m
f6:lP=Fn25623(m,ad)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
dt=lP
goto o
fq:if l4==1{goto f6
}
if l4!=256{dt=h5
goto o
}
lJ=Fn25626(m,ad)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
ae=lJ
goto m
fr:if l4!=512{dt=h5
goto o
}
lL=Fn25628(m,ad)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
ae=lL
goto m
fs:lR=Fn25714(m,l0,-53,8449394)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
c=lR
d=b
goto b
ft:lT=Fn37997(m,h6)
a=m.M
du=lT-2
h7=8
*_i32(a,uint32(af))=int32(uint32((du^base.I32_rotr(du,int32(16)))&-16711936)>>(uint(h7)%32))^base.I32_rotr(du,h7)
lU= *_i32(a,uint32(b)+28)
lV=Fn25693(m,l4,lU,af,4)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
lX= *_i32(a,uint32(b)+28)
h8= *_i32(a,uint32(l0)+268)
lY=Fn37997(m,h8)
a=m.M
lZ=Fn25693(m,l4,lX,h8,lY-2)
a=m.M
ma=m.ExcPending
if ma!=0{goto a
}
ia=lZ&lV&1
goto fu
fv:dA=2048
ij=8
*_i32(a,uint32(e))=int32(uint32((dA^base.I32_rotr(dA,int32(16)))&-16711936)>>(uint(ij)%32))^base.I32_rotr(dA,ij)
dB=4096
ik=8
*_i32(a,uint32(l10+20))=int32(uint32((dB^base.I32_rotr(dB,int32(16)))&-16711936)>>(uint(ik)%32))^base.I32_rotr(dB,ik)
dC=8192
il=8
*_i32(a,uint32(l10+24))=int32(uint32((dC^base.I32_rotr(dC,int32(16)))&-16711936)>>(uint(il)%32))^base.I32_rotr(dC,il)
mN= *_i32(a,uint32(b)+28)
mO=Fn25693(m,l4,mN,e,12)
a=m.M
mP=m.ExcPending
if mP!=0{goto a
}
dD=mO&ii
goto fw
fx:mQ= *_i32(a,uint32(b)+28)
mR=Fn25693(m,l4,mQ,l8,l9)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
im=mR&dD
goto fy
f7:nl= *_i32(a,uint32(gj))
nm= *_i32(a,uint32(b9))
nn= *_i32(a,uint32(l0)+104)
no= *_i32(a,uint32(nn)+20)
np=m.T0[no].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,nl,nm,e,g,gd)
a=m.M
nq=m.ExcPending
if nq!=0{goto a
}
if np!=0{goto f8
}
*_i32(a,uint32(l10))=5
nt=21
*_u8(a,uint32(l10)+80)=uint8(nt)
goto w
fz:ag= *_i32(a,uint32(b)+28)
ip=0
if l4<=383{goto f9
}
if l4!=384{goto ga
}
nf=Fn25625(m,ag,e)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
ah=nf
p:if ah!=0{goto f7
}
goto fA
q:ah=dF
goto p
gb:nh=Fn25625(m,ag,e)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
dF=nh
goto q
f9:if l4==1{goto gb
}
if l4!=256{dF=ip
goto q
}
nb=Fn25625(m,ag,e)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
ah=nb
goto p
ga:if l4!=512{dF=ip
goto q
}
nd=Fn25625(m,ag,e)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
ah=nd
goto p
f8:nr=Fn25714(m,l0,-11,9331096)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
c=nr
d=b
goto b
ab:nv=Fn25714(m,l0,ai,9331138)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
c=nv
d=b
goto b
S:ny=Fn25714(m,l0,aj,9331176)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
c=ny
d=b
goto b
T:nF= *_i32(a,uint32(l0)+4)
dG=m.T0[nF].(func(*base.Module,int32,int32)int32)(m,g,l0)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
*_i32(a,uint32(l0)+88)=dG
if dG==0{goto gc
}
if g!=0{goto gd
}
ge: *_i32(a,uint32(l0)+92)=g
goto U
gc:nH=Fn25714(m,l0,-6,8464788)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
c=nH
d=b
goto b
gd:base.MemoryCopy(m,dG,l10+16,g)
goto ge
V:nJ=m.T0[it].(func(*base.Module,int32,int32)int32)(m,l0,l0+284)
a=m.M
nK=m.ExcPending
if nK!=0{goto a
}
nL= *_i32(a,uint32(l0)+280)
dH=nL
goto W
i:iy= *_i32(a,uint32(l0)+224)
iz= *_i32(a,uint32(iy)+40)
if iz!=0{goto gf
}
dI=iy
gg:oa= *_i32(a,uint32(dI)+28)
if oa==0{goto r
}
al=0
*_i32(a,uint32(b)+16)=al
*_i32(a,uint32(b)+12)=al
*_i32(a,uint32(b)+8)=al
*_i32(a,uint32(b)+4)=al
ob= *_i32(a,uint32(dI)+12)
Fn25694(m,l4,l0,l10,b+16,ob,9327178)
a=m.M
oc=m.ExcPending
if oc!=0{goto a
}
o= *_i32(a,uint32(b)+16)
if o!=0{goto gh
}
gi:c= -5
d=b
goto b
X:c= -1
d=b
goto b
Z:nZ= *_i32(a,uint32(b)+8)
if nZ!=0{goto gj
}
gk:n3= *_i32(a,uint32(b)+4)
if n3==0{goto i
}
n4= *_i32(a,uint32(l0)+280)
ix= *_i32(a,uint32(n4)+16)
if ix!=0{goto gl
}
gm:n5= *_i32(a,uint32(l0)+12)
m.T0[n5].(func(*base.Module,int32,int32))(m,J,l0)
a=m.M
n6=m.ExcPending
if n6!=0{goto a
}
goto i
Y:iv=n
goto aa
gj:n0= *_i32(a,uint32(l0)+280)
iw= *_i32(a,uint32(n0)+12)
if iw!=0{goto gn
}
gp:n1= *_i32(a,uint32(l0)+12)
m.T0[n1].(func(*base.Module,int32,int32))(m,n,l0)
a=m.M
n2=m.ExcPending
if n2!=0{goto a
}
goto gk
gn:base.MemoryFill(m,n,int32(0),iw)
goto gp
gl:base.MemoryFill(m,J,int32(0),ix)
goto gm
gf:n7=m.T0[iz].(func(*base.Module,int32,int32)int32)(m,l0,l0+228)
a=m.M
n8=m.ExcPending
if n8!=0{goto a
}
n9= *_i32(a,uint32(l0)+224)
dI=n9
goto gg
r:iE= *_i32(a,uint32(l0)+288)
iF= *_i32(a,uint32(iE)+20)
if iF!=0{goto gq
}
dJ=iE
gr:oy= *_i32(a,uint32(dJ)+12)
if oy==0{goto M
}
iG=0
*_i32(a,uint32(b)+16)=iG
*_i32(a,uint32(b)+12)=iG
oz= *_i32(a,uint32(dJ)+8)
Fn25694(m,l4,l0,l10,b+16,oz,9309678)
a=m.M
oA=m.ExcPending
if oA!=0{goto a
}
am= *_i32(a,uint32(b)+16)
if am==0{goto N
}
oB= *_i32(a,uint32(l0)+288)
oC= *_i32(a,uint32(oB)+12)
oD=m.T0[oC].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,am,b+12,l0+296)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
oF= *_i32(a,uint32(b)+12)
if oF==0{goto M
}
oG= *_i32(a,uint32(l0)+288)
iH= *_i32(a,uint32(oG)+8)
if iH!=0{goto gs
}
gt:oH= *_i32(a,uint32(l0)+12)
m.T0[oH].(func(*base.Module,int32,int32))(m,am,l0)
a=m.M
oI=m.ExcPending
if oI!=0{goto a
}
M:iI= *_i32(a,uint32(l0)+232)
iJ= *_i32(a,uint32(iI)+20)
if iJ!=0{goto gu
}
dK=iI
gv:oM= *_i32(a,uint32(dK)+12)
if oM==0{goto O
}
iK=0
*_i32(a,uint32(b)+16)=iK
*_i32(a,uint32(b)+12)=iK
oN= *_i32(a,uint32(dK)+8)
Fn25694(m,l4,l0,l10,b+16,oN,9286865)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
an= *_i32(a,uint32(b)+16)
if an==0{goto N
}
oP= *_i32(a,uint32(l0)+232)
oQ= *_i32(a,uint32(oP)+12)
oR=m.T0[oQ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,an,b+12,l0+240)
a=m.M
oS=m.ExcPending
if oS!=0{goto a
}
oT= *_i32(a,uint32(b)+12)
if oT==0{goto O
}
oU= *_i32(a,uint32(l0)+232)
iL= *_i32(a,uint32(oU)+8)
if iL!=0{goto gw
}
gx:oV= *_i32(a,uint32(l0)+12)
m.T0[oV].(func(*base.Module,int32,int32))(m,an,l0)
a=m.M
oW=m.ExcPending
if oW!=0{goto a
}
O:dL= *_i32(a,uint32(l0)+300)
if dL==0{goto g
}
iM= *_i32(a,uint32(dL)+24)
if iM!=0{goto gy
}
iO=dL
gz:iP= *_i32(a,uint32(iO)+12)
if iP==0{goto g
}
oZ=m.T0[iP].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,l0+304)
a=m.M
o0=m.ExcPending
if o0!=0{goto a
}
if oZ==0{goto g
}
c= -5
d=b
goto b
gA:on= *_i32(a,uint32(b)+8)
if on!=0{goto gB
}
gC:or= *_i32(a,uint32(b)+4)
if or==0{goto r
}
os= *_i32(a,uint32(l0)+224)
iD= *_i32(a,uint32(os)+16)
if iD!=0{goto gD
}
gE:ot= *_i32(a,uint32(l0)+12)
m.T0[ot].(func(*base.Module,int32,int32))(m,K,l0)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
goto r
gh:od= *_i32(a,uint32(l0)+224)
oe= *_i32(a,uint32(od)+16)
Fn25694(m,l4,l0,l10,b+12,oe,9320218)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
K= *_i32(a,uint32(b)+12)
if K==0{goto gF
}
iA= *_i32(a,uint32(l0)+224)
og= *_i32(a,uint32(iA)+28)
oh=m.T0[og].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,iA,o,b+8,K,b+4,0,l0+228)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
if oh==0{goto gA
}
oj= *_i32(a,uint32(l0)+12)
m.T0[oj].(func(*base.Module,int32,int32))(m,o,l0)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
iB=K
gG:ol= *_i32(a,uint32(l0)+12)
m.T0[ol].(func(*base.Module,int32,int32))(m,iB,l0)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
goto gi
gF:iB=o
goto gG
gB:oo= *_i32(a,uint32(l0)+224)
iC= *_i32(a,uint32(oo)+12)
if iC!=0{goto gH
}
gI:op= *_i32(a,uint32(l0)+12)
m.T0[op].(func(*base.Module,int32,int32))(m,o,l0)
a=m.M
oq=m.ExcPending
if oq!=0{goto a
}
goto gC
gH:base.MemoryFill(m,o,int32(0),iC)
goto gI
gD:base.MemoryFill(m,K,int32(0),iD)
goto gE
gq:ov=m.T0[iF].(func(*base.Module,int32,int32)int32)(m,l0,l0+296)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
ox= *_i32(a,uint32(l0)+288)
dJ=ox
goto gr
N:c= -5
d=b
goto b
gs:base.MemoryFill(m,am,int32(0),iH)
goto gt
gu:oJ=m.T0[iJ].(func(*base.Module,int32,int32)int32)(m,l0,l0+240)
a=m.M
oK=m.ExcPending
if oK!=0{goto a
}
oL= *_i32(a,uint32(l0)+232)
dK=oL
goto gv
gw:base.MemoryFill(m,an,int32(0),iL)
goto gx
g:ao=0
dM= *_i32(a,uint32(l0)+244)
if dM==ao{c=ao
d=b
goto b
}
iQ= *_i32(a,uint32(dM)+24)
if iQ!=0{goto gJ
}
iS=dM
gK:iT= *_i32(a,uint32(iS)+12)
if iT==0{c=ao
d=b
goto b
}
iU=0
o3=m.T0[iT].(func(*base.Module,int32,int32,int32)int32)(m,l0,iU,l0+248)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
if o3!=0{goto gL
}
iV=iU
gM:c=iV
d=b
goto b
gy:oX=m.T0[iM].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,l0+304)
a=m.M
oY=m.ExcPending
if oY!=0{goto a
}
iN= *_i32(a,uint32(l0)+300)
if iN==0{goto g
}
iO=iN
goto gz
gJ:o1=m.T0[iQ].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l0+248)
a=m.M
o2=m.ExcPending
if o2!=0{goto a
}
iR= *_i32(a,uint32(l0)+244)
if iR==0{c=ao
d=b
goto b
}
iS=iR
goto gK
gL:iV= -5
goto gM
}
func Fn27229(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bm,bn,d,bo,bp,bq,br,bs,bt,bu,S,T,U,bv,c,bw int32
var bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM int32
var bN,bO,V,bP,bQ,bR,bS,bT,bU,W,X,Y,Z,aa,v,w int32
var bV,bW,bX,ab,bY,ac,ad,ae,af,ag,ah,ai,bZ,aj,b0,b1 int32
var b2,b3,ak,b4,b5,b6,b7,b8,x,b9,ca,cb,cc,cd,ce,cf int32
var al,cg,y,am,ch,an,ci,ao,cj,ck,cl,ap,cm,cn,e,co int32
var cp,aq,cq,cr,ar,cs,ct,z,cu,cv,cw,n,cx,cy,cz,cA int32
var as,cB,cC,cD,at,au,cE,av,A,cF,aw,cG,cH,ax,cI,B int32
var ay,az,aA,o,cJ,cK,cL,cM,C,cN,cO,aB,cP,cQ,cR,cS int32
var aC,cT,cU,cV,D,E,aD,cW,cX,cY,cZ,h,c0,aE,aF,aG int32
var aH,aI,p,aJ,c1,aK,aL,aM,c2,q,c3,c4,F,aN,G,H int32
var aO,aP,i,c5,c6,c7,c8,c9,da,db,dc,dd,aQ,de,df,aR int32
var aS,dg,dh,aT,di,aU,I,dj,aV,dk,J,dl,dm,r,s,aW int32
var K,aX,aY,L,aZ,dn,N,O,a0,a1,a2,a3,t,a4,a5,u int32
var P,a6,j,Q,a7,k,do,a8,dp,dq,dr,f,ds,dt,du,dv int32
var a9,dw,dx,dy,dz,dA,dB,dC,dD,b,dE,dF,dG,dH,dI,dJ int32
var dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,R,dX,dY int32
var dZ,d0,ba,d1,bb,d2,bc,d3,d4,d5,d6,d7,d8,d9,ea,eb int32
var bd,g,ec,ed,ee,l,be,bf,ef,eg,bg,bh,eh,ei,ej,ek int32
var el,em,en,bi,bj,bk,eo,ep,eq,er,es int32
var et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI int64
var eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS int64
var bl,eT float64
var eU float32
_=dn
bm= *_i32(a,uint32(l1)+744)
if bm!=0{goto l
}
m:eu= *_i64(a,uint32(l2)+232)
*_i64(a,uint32(l0)+40)=eu
ev= *_i64(a,uint32(l1)+12)
*_i64(a,uint32(l0)+24)=ev
ew= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+32)=ew
bS= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+1076)=uint8(bS)
bT= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+1032)=bT
bU= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+8)=bU
W=2
X= *_i32(a,uint32(l1))
if X==W{goto n
}
Y=0
o:if X==1{goto p
}
Z=Y
q: *_u8(a,uint32(l0)+1096)=uint8(Z)
aa= *_i32(a,uint32(l1)+44)
v= *_i32(a,uint32(l1)+40)
bl=base.F64_div(base.F64_convert_i32_s(aa),base.F64_convert_i32_s(v))
*_f64(a,uint32(l0))=bl
w= *_i32(a,uint32(l1)+52)
if 2<=uint32(w){goto r
}
bX= *_i32(a,uint32(l1)+20)
ab=bX
s: *_i32(a,uint32(l0)+12)=ab
ex= *_i64(a,uint32(l2)+432)
*_i64(a,uint32(l0)+16)=ex
if base.F64_gt(bl,float64(180))!=0{goto t
}
u:ac= *_i32(a,uint32(l2)+176)
ad=1
ae=ac-ad
if uint32(ae)<=uint32(ad){goto v
}
ag=0
w: *_u8(a,uint32(l0)+946)=uint8(ag)
switch ae{case 0:ah=0
ai=ac
goto g
case 1:goto x
default:}
y: *_i32(a,uint32(l0)+1080)=w
aj= *_i32(a,uint32(l2)+532)
if aj== -1{goto z
}
*_i32(a,uint32(l0)+1084)=aj
h:b0= *_i32(a,uint32(l2)+108)
*_i32(a,uint32(l0)+156)=b0
ey= *_i64(a,uint32(l2)+112)
*_i64(a,uint32(l0)+160)=ey
b1= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(l0)+196)=b1
b2= *_i32(a,uint32(l2)+504)
*_i32(a,uint32(l0)+168)=b2
b3= *_i32(a,uint32(l2)+120)
if b3!=0{goto A
}
b4= *_i32(a,uint32(l1)+120)
b5= *_i32(a,uint32(b4<<2)+uint32(_consts[76]))
*_i32(a,uint32(l0)+188)=b5
b6= *_i32(a,uint32(l2)+120)
if b6!=0{x=0
goto i
}
b7= *_i32(a,uint32(l1)+124)
b8= *_i32(a,uint32(b7<<2)+uint32(_consts[76]))
x=b8
i: *_i32(a,uint32(l0)+184)=x
b9= *_i32(a,uint32(l2)+104)
ca= *_i32(a,uint32(b9<<2)+uint32(_consts[76]))
*_i32(a,uint32(l0)+192)=ca
ez= *_i64(a,uint32(l1)+128)
*_i64(a,uint32(l0)+176)=ez
eA=int64(*_u32(a,uint32(l1)+136))
*_i64(a,uint32(l0)+136)=eA
eB=int64(*_u32(a,uint32(l1)+140))
*_i64(a,uint32(l0)+120)=eB
eC=int64(*_u32(a,uint32(l1)+144))
*_i64(a,uint32(l0)+128)=eC
cb= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+172)=cb
cc= *_i32(a,uint32(l2)+464)
*_i32(a,uint32(l0)+152)=cc
cd= *_i32(a,uint32(l1)+148)
*_i32(a,uint32(l0)+200)=cd
ce= *_i32(a,uint32(l1)+116)
*_i64(a,uint32(l0)+144)=base.I64_extend_i32_u(ce*1000)
eD= *_i64(a,uint32(l1)+152)
*_i64(a,uint32(l0)+204)=eD
cf= *_i32(a,uint32(l2)+584)
*_i32(a,uint32(l0)+216)=cf
al= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+284)=al
cg= *_i32(a,uint32(l2)+124)
*_i32(a,uint32(l0)+296)=cg
y=0
am= *_i32(a,uint32(l1))
if am!=1{goto B
}
an=y
C: *_u8(a,uint32(l0)+300)=uint8(an)
ci= *_i32(a,uint32(l2)+132)
ao=0
*_u8(a,uint32(l0)+301)=uint8(base.B2i32(ci!=ao))
cj= *_i32(a,uint32(l2)+404)
*_u8(a,uint32(l0)+312)=uint8(base.B2i32(cj!=ao))
ck= *_i32(a,uint32(l2)+328)
if ck!=0{goto D
}
ap=y
E: *_u8(a,uint32(l0)+309)=uint8(ap)
cm= *_i32(a,uint32(l2)+240)
*_i32(a,uint32(l0)+288)=cm
cn= *_i32(a,uint32(l1)+188)
e=0
*_u8(a,uint32(l0)+304)=uint8(base.B2i32(cn!=e))
co= *_i32(a,uint32(l1)+192)
*_u8(a,uint32(l0)+305)=uint8(base.B2i32(co!=e))
cp= *_i32(a,uint32(l2)+184)
*_u8(a,uint32(l0)+306)=uint8(base.B2i32(cp!=e))
aq= *_i32(a,uint32(l2)+296)
*_u8(a,uint32(l0)+307)=uint8(base.B2i32(aq!=e))
cq= *_i32(a,uint32(l2)+340)
*_u8(a,uint32(l0)+310)=uint8(base.B2i32(cq!=e))
cr= *_i32(a,uint32(l2)+324)
*_u8(a,uint32(l0)+308)=uint8(base.B2i32(aq&cr!=e))
if am==1{z=e
goto j
}
ar=0
cs= *_i32(a,uint32(l2)+360)
if cs==ar{z=ar
goto j
}
ct= *_i32(a,uint32(l1)+184)
z=base.B2i32(ct==0)
j:eE= *_i64(a,uint32(l2)+160)
*_i64(a,uint32(l0)+228)=eE
*_u8(a,uint32(l0)+311)=uint8(z)
cu= *_i32(a,uint32(l2)+460)
*_i32(a,uint32(l0)+236)=cu
cv=int32(*_u8(a,uint32(l2)+192))
*_u8(a,uint32(l0)+240)=uint8(cv)
cw= *_i32(a,uint32(l2)+180)
n=0
*_u8(a,uint32(l0)+303)=uint8(base.B2i32(cw!=n))
cx= *_i32(a,uint32(l2)+144)
*_u8(a,uint32(l0)+250)=uint8(base.B2i32(cx!=n))
cy= *_i32(a,uint32(l2)+188)
*_u8(a,uint32(l0)+248)=uint8(base.B2i32(cy!=n))
cz= *_i32(a,uint32(l2)+248)
cA= *_i32(a,uint32(l1)+48)
*_u8(a,uint32(l0)+302)=uint8(base.B2i32(cz|cA!=n))
as=int32(*_u8(a,uint32(l2)+193))
*_u8(a,uint32(l0)+241)=uint8(as)
cB= *_i32(a,uint32(l2)+196)
*_i32(a,uint32(l0)+244)=cB
cC= *_i32(a,uint32(l0)+196)
if cC==3{goto F
}
at=y
G: *_i32(a,uint32(l0)+224)=at
au=as&255
if au==5{goto H
}
A=0
*_u8(a,uint32(l0)+249)=uint8(A)
if au==A{aw=A
goto I
}
J:cF= *_i32(a,uint32(l2)+200)
aw=base.B2i32(cF!=0)
I: *_u8(a,uint32(l0)+292)=uint8(aw)
eF= *_i64(a,uint32(l2)+508)
*_i64(a,uint32(l0)+996)=eF
cG= *_i32(a,uint32(l1)+172)
if cG!=0{goto K
}
ax=3
L: *_i32(a,uint32(l0)+1004)=ax
cI= *_i32(a,uint32(l2)+520)
*_i32(a,uint32(l0)+1008)=cI
B= *_i32(a,uint32(l1)+64)
*_u8(a,uint32(l0)+252)=uint8(B)
ay= *_i32(a,uint32(l1)+68)
*_u8(a,uint32(l0)+253)=uint8(ay)
az= *_i32(a,uint32(l1)+72)
*_u8(a,uint32(l0)+254)=uint8(az)
if B&255!=1{o=B
goto b
}
if ay&255!=8{goto M
}
if az&255!=8{o=1
goto b
}
aA=0
*_u8(a,uint32(l0)+252)=uint8(aA)
o=aA
b:cJ= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(l0)+56)=cJ
cK= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l0)+48)=cK
eG= *_i64(a,uint32(l2)+56)
*_i64(a,uint32(l0)+60)=eG
cL= *_i32(a,uint32(l2)+268)
*_u8(a,uint32(l0)+68)=uint8(cL)
cM= *_i32(a,uint32(l2)+400)
C=0
*_u8(a,uint32(l0)+70)=uint8(base.B2i32(cM!=C))
cN= *_i32(a,uint32(l2)+20)
*_u8(a,uint32(l0)+52)=uint8(base.B2i32(cN!=C))
if o&255!=0{goto N
}
cO= *_i32(a,uint32(l2)+48)
aB=base.B2i32(cO!=0)
O: *_u8(a,uint32(l0)+69)=uint8(aB)
cP= *_i32(a,uint32(l2)+540)
*_i32(a,uint32(l0)+72)=cP
cQ= *_i32(a,uint32(l2)+548)
*_i32(a,uint32(l0)+80)=cQ
cR= *_i32(a,uint32(l2)+576)
*_i32(a,uint32(l0)+84)=cR
cS= *_i32(a,uint32(l2)+544)
*_u8(a,uint32(l0)+76)=uint8(base.B2i32(cS!=0))
eH= *_i64(a,uint32(l1)+100)
*_i64(a,uint32(l0)+276)=eH
aC= *_i32(a,uint32(l2)+552)
if aC!=0{goto P
}
Q:eI= *_i64(a,uint32(l1)+176)
*_i64(a,uint32(l0)+100)=eI
cT= *_i32(a,uint32(l2)+556)
*_i32(a,uint32(l0)+1092)=cT
cU= *_i32(a,uint32(l2)+52)
*_i32(a,uint32(l0)+96)=cU
cV= *_i32(a,uint32(l1)+160)
D=0
*_u8(a,uint32(l0)+116)=uint8(base.B2i32(cV!=D))
E= *_i32(a,uint32(l1)+172)
*_i32(a,uint32(l0)+92)=E
aD= *_i32(a,uint32(l1)+168)
*_i32(a,uint32(l0)+88)=aD
cW= *_i32(a,uint32(l2)+252)
*_u8(a,uint32(l0)+117)=uint8(base.B2i32(cW!=D))
cX= *_i32(a,uint32(l2)+536)
*_i32(a,uint32(l0)+112)=cX
cY= *_i32(a,uint32(l1)+164)
cZ=base.B2i32(cY==1)&base.B2i32(E!=aD)
*_u8(a,uint32(l0)+108)=uint8(cZ)
if E==D{goto R
}
S:h= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+1036)=h
c0= *_i32(a,uint32(l2)+408)
*_u8(a,uint32(l0)+118)=uint8(base.B2i32(c0!=0))
aE=int32(*_u8(a,uint32(l0)+1096))
if aE!=1{p=h
goto c
}
aF= *_i32(a,uint32(l1)+12)
aG= *_i32(a,uint32(l1)+16)
if uint32(aF)<uint32(aG){goto T
}
aH=aG
U:if uint32(aH)<1080{p=h
goto c
}
if 6<h{p=h
goto c
}
aI=7
*_i32(a,uint32(l0)+1036)=aI
p=aI
c:aJ=0
c1= *_i32(a,uint32(l1))
if c1!=0{q=aJ
goto d
}
if 2<uint32(p-1){q=0
goto d
}
aK= *_i32(a,uint32(l1)+12)
aL= *_i32(a,uint32(l1)+16)
if uint32(aK)<uint32(aL){goto V
}
aM=aL
W:if 472<uint32(aM-608){q=0
goto d
}
c2= *_i32(a,uint32(l2)+16)
q=base.B2i32(c2!=3)
d:c3= *_i32(a,uint32(l2)+428)
eJ= *_i64(a,uint32(l2)+224)
eK= *_i64(a,uint32(l2)+216)
c4= *_i32(a,uint32(l2)+212)
F= *_i32(a,uint32(l1)+56)
aN=0
if aN<F{goto X
}
G=aN
Y:if 48<=G{goto Z
}
H=G
aa:if uint32(F-32)<7{goto ab
}
aO=H
ac:if aE!=0{goto ad
}
aP=aO
ae: *_i32(a,uint32(l0)+316)=aP
*_i32(a,uint32(l0)+904)=c4
*_i64(a,uint32(l0)+908)=eK
*_i64(a,uint32(l0)+916)=eJ
i=0
*_i32(a,uint32(l0)+1040)=base.B2i32(c3!=i)&q
c5= *_i32(a,uint32(l2)+64)
*_i32(a,uint32(l0)+320)=c5
c6= *_i32(a,uint32(l2)+68)
*_i32(a,uint32(l0)+324)=c6
c7= *_i32(a,uint32(l2)+4)
*_u8(a,uint32(l0)+336)=uint8(base.B2i32(c7!=i))
c8= *_i32(a,uint32(l2)+8)
*_u8(a,uint32(l0)+337)=uint8(base.B2i32(c8!=i))
c9= *_i32(a,uint32(l2)+72)
*_i32(a,uint32(l0)+328)=c9
da= *_i32(a,uint32(l2)+76)
*_i32(a,uint32(l0)+332)=da
db= *_i32(a,uint32(l2)+80)
*_i32(a,uint32(l0)+888)=db
dc= *_i32(a,uint32(l2)+84)
*_i32(a,uint32(l0)+880)=dc
dd= *_i32(a,uint32(l2)+208)
*_i32(a,uint32(l0)+892)=dd
aQ= *_i32(a,uint32(l1)+184)
if aQ==i{goto af
}
aR=i
aS=aJ
ag:eL= *_i64(a,uint32(l2)+420)
eU= *_f32(a,uint32(l2)+416)
dg= *_i32(a,uint32(l2)+100)
dh= *_i32(a,uint32(l2)+168)
if aQ!=0{goto ah
}
aT=dh
ai: *_i32(a,uint32(l0)+340)=aT
*_i32(a,uint32(l0)+884)=aR
*_i32(a,uint32(l0)+896)=aS
*_i32(a,uint32(l0)+900)=dg
*_f32(a,uint32(l0)+1012)=eU
*_i64(a,uint32(l0)+1016)=eL
di= *_i32(a,uint32(l2)+172)
*_i32(a,uint32(l0)+344)=di
aU=0
I= *_i32(a,uint32(l1)+184)
*_u8(a,uint32(l0)+876)=uint8(base.B2i32(I!=aU))
if I!=0{goto aj
}
aV=aU
ak: *_u8(a,uint32(l0)+877)=uint8(aV)
dk= *_i32(a,uint32(l2)+44)
if dk!=0{goto al
}
eM= *_i64(a,uint32(l2)+36)
*_i64(a,uint32(l0)+348)=eM
am:a2=64
a3= *_i32(a,uint32(l1)+200)
if a2<=a3{goto an
}
t=a3
ao: *_i32(a,uint32(l0)+356)=t
a4=64
a5= *_i32(a,uint32(l1)+204)
if a4<=a5{goto ap
}
u=a5
aq: *_i32(a,uint32(l0)+360)=u
P=0
if P<t{goto ar
}
a6=P
as:j=P
at:if j==a6<<2{goto au
}
es= *_i32(a,uint32(l1+j+208))
*_i32(a,uint32(j+(l0+364)))=es
j=j+4
goto at
l:bn= *_i32(a,uint32(l1)+776)
d=0
*_i32(a,uint32(l2)+124)=base.B2i32(bn==d)
bo= *_i32(a,uint32(l1)+780)
*_i32(a,uint32(l2)+128)=base.B2i32(bo==d)
bp= *_i32(a,uint32(l1)+788)
*_i32(a,uint32(l2)+364)=base.B2i32(bp==d)
bq= *_i32(a,uint32(l1)+796)
*_i32(a,uint32(l2)+312)=base.B2i32(bq==d)
br= *_i32(a,uint32(l1)+800)
*_i32(a,uint32(l2)+348)=base.B2i32(br==d)
bs= *_i32(a,uint32(l1)+836)
*_i32(a,uint32(l2)+184)=base.B2i32(bs==d)
bt= *_i32(a,uint32(l1)+840)
*_i32(a,uint32(l2)+412)=base.B2i32(bt==d)
bu= *_i32(a,uint32(l1)+764)
*_i32(a,uint32(l2)+272)=base.B2i32(bu==d)
S= *_i32(a,uint32(l1)+748)
if S==128{goto av
}
T=2
aw:if S!=64{goto ax
}
U=0
ay: *_i32(a,uint32(l2)+240)=U
bv= *_i32(a,uint32(l1)+760)
et= *_i64(a,uint32(l1)+752)
*_i64(a,uint32(l2)+284)=base.I64_rotl(et,int64(32))
c=0
*_i32(a,uint32(l2)+276)=base.B2i32(bv==c)
bw= *_i32(a,uint32(l1)+768)
*_i32(a,uint32(l2)+280)=base.B2i32(bw==c)
bx= *_i32(a,uint32(l1)+844)
*_i32(a,uint32(l2)+292)=base.B2i32(bx==c)
by= *_i32(a,uint32(l1)+848)
*_i32(a,uint32(l2)+300)=base.B2i32(by==c)
bz= *_i32(a,uint32(l1)+772)
*_i32(a,uint32(l2)+304)=base.B2i32(bz==c)
bA= *_i32(a,uint32(l1)+808)
*_i32(a,uint32(l2)+332)=base.B2i32(bA==c)
bB= *_i32(a,uint32(l1)+804)
*_i32(a,uint32(l2)+340)=base.B2i32(bB==c)
bC= *_i32(a,uint32(l1)+852)
*_i32(a,uint32(l2)+344)=base.B2i32(bC==c)
bD= *_i32(a,uint32(l1)+856)
*_i32(a,uint32(l2)+352)=base.B2i32(bD==c)
bE= *_i32(a,uint32(l1)+860)
*_i32(a,uint32(l2)+356)=base.B2i32(bE==c)
bF= *_i32(a,uint32(l1)+868)
*_i32(a,uint32(l2)+140)=bF
bG= *_i32(a,uint32(l1)+792)
*_i32(a,uint32(l2)+360)=base.B2i32(bG==c)
bH= *_i32(a,uint32(l1)+832)
*_i32(a,uint32(l2)+372)=base.B2i32(bH==c)
bI= *_i32(a,uint32(l1)+828)
*_i32(a,uint32(l2)+376)=base.B2i32(bI==c)
bJ= *_i32(a,uint32(l1)+864)
*_i32(a,uint32(l2)+380)=base.B2i32(bJ==c)
bK= *_i32(a,uint32(l1)+824)
*_i32(a,uint32(l2)+384)=base.B2i32(bK==c)
bL= *_i32(a,uint32(l1)+784)
*_i32(a,uint32(l2)+136)=base.B2i32(bL==c)
bM= *_i32(a,uint32(l1)+816)
*_i32(a,uint32(l2)+404)=base.B2i32(bM==c)
bN= *_i32(a,uint32(l1)+820)
*_i32(a,uint32(l2)+408)=base.B2i32(bN==c)
bO= *_i32(a,uint32(l1)+872)
V=base.B2i32(bO==c)
*_i32(a,uint32(l2)+328)=V
*_i32(a,uint32(l2)+324)=V
bP= *_i32(a,uint32(l1)+812)
*_i32(a,uint32(l2)+336)=base.B2i32(bP==c)
bQ= *_i32(a,uint32(l1)+876)
*_i32(a,uint32(l2)+320)=bQ
bR= *_i32(a,uint32(l1)+880)
*_i32(a,uint32(l2)+440)=bR
goto m
av:T=1
goto aw
ax:U=T
goto ay
n:Y=W
goto o
p:Z=1
goto q
r:bV= *_i32(a,uint32(l1)+104)
bW=base.I32_div_u_s(bV,int32(240))
ab=bW-1
goto s
t:bY=0
*_u8(a,uint32(l0)+946)=uint8(bY)
*_i64(a,uint32(l0))=4629137466983448576
goto u
v:af=1
*_i32(a,uint32(l0)+936)=af
*_i32(a,uint32(l0)+928)=aa
*_i32(a,uint32(l0)+924)=v
ag=af
goto w
g:bZ=1
*_u8(a,uint32(l0)+945)=uint8(bZ)
*_u8(a,uint32(l0)+944)=uint8(ah)
*_i32(a,uint32(l0)+932)=ai
goto y
x: *_i32(a,uint32(l0)+940)=v
ah=1
ai=0
goto g
z:if w!=0{*_i32(a,uint32(l0)+1084)=2
goto h
}
*_i32(a,uint32(l0)+1084)=1
goto h
A:ak=0
*_i32(a,uint32(l0)+188)=ak
x=ak
goto i
B:ch= *_i32(a,uint32(l2)+128)
an=base.B2i32(ch!=0)
goto C
D:cl= *_i32(a,uint32(l1)+184)
ap=base.B2i32(cl==0)
goto E
F:cD= *_i32(a,uint32(l1)+720)
at=cD
goto G
H:if al==10{goto az
}
av=0
aA: *_u8(a,uint32(l0)+249)=uint8(av)
goto J
az:cE= *_i32(a,uint32(l2)+212)
av=base.B2i32(cE==9)
goto aA
K:cH= *_i32(a,uint32(l2)+516)
ax=cH
goto L
M:o=1
goto b
N:aB=C
goto O
P: *_i32(a,uint32(l0)+1088)=aC
goto Q
R: *_i32(a,uint32(l0)+96)=0
goto S
T:aH=aF
goto U
V:aM=aK
goto W
X:G=F
goto Y
Z:H=48
goto aa
ab:aO=39
goto ac
ad:aP=H
goto ae
af:de= *_i32(a,uint32(l2)+256)
df= *_i32(a,uint32(l2)+260)
aR=df
aS=de
goto ag
ah:aT=1
goto ai
aj:dj= *_i32(a,uint32(l2)+244)
aV=base.B2i32(dj!=0)
goto ak
al:J= *_i32(a,uint32(l1)+4)
if uint32(J)<=1{goto aB
}
r= *_i32(a,uint32(l1)+12)
s= *_i32(a,uint32(l1)+16)
aW=int32(uint32(r*s+16383)>>14)
if uint32(aW)<uint32(J){goto aC
}
K=J
aD:if 32<=uint32(K){goto aE
}
aX=K
aF:eT=Fn37884(m,base.F64_convert_i32_u(aX))
a=m.M
aY=base.I32_trunc_sat_f64_s(eT)
L=base.I32_div_s(aY+1,int32(2))
aZ=aY-L
dn=base.B2i32(uint32(r)<uint32(s))
if uint32(r)<uint32(s){goto aG
}
N=aZ
aH: *_i32(a,uint32(l0)+352)=N
if uint32(r)<uint32(s){goto aI
}
O=L
aJ: *_i32(a,uint32(l0)+348)=O
a0=N
a1=O
aK: *_i32(a,uint32(l2)+40)=a0
*_i32(a,uint32(l2)+36)=a1
goto am
aB:dl= *_i32(a,uint32(l0)+352)
dm= *_i32(a,uint32(l0)+348)
a0=dl
a1=dm
goto aK
aC:K=aW
goto aD
aE:aX=32
goto aF
aG:N=L
goto aH
aI:O=aZ
goto aJ
an:t=a2
goto ao
ap:u=a4
goto aq
ar:a6=t
goto as
aL:return
au:Q=0
if Q<u{goto aM
}
a7=Q
aN:k=Q
aO:if k==a7<<2{goto aP
}
er= *_i32(a,uint32(l1+k+464))
*_i32(a,uint32(k+(l0+620)))=er
k=k+4
goto aO
aM:a7=u
goto aN
aP:do= *_i32(a,uint32(l2)+524)
a8=0
*_u8(a,uint32(l0)+878)=uint8(base.B2i32(do!=a8))
if I==a8{goto k
}
dp= *_i32(a,uint32(l2)+240)
if uint32(dp)<2{goto k
}
*_i32(a,uint32(l0)+288)=0
k:dq= *_i32(a,uint32(l2)+316)
*_i32(a,uint32(l0)+948)=dq
dr= *_i32(a,uint32(l2)+320)
f=0
*_u8(a,uint32(l0)+952)=uint8(base.B2i32(dr!=f))
ds= *_i32(a,uint32(l2)+336)
*_u8(a,uint32(l0)+953)=uint8(base.B2i32(ds!=f))
dt= *_i32(a,uint32(l2)+28)
*_u8(a,uint32(l0)+1097)=uint8(base.B2i32(dt!=f))
du= *_i32(a,uint32(l2)+32)
*_u8(a,uint32(l0)+1098)=uint8(base.B2i32(du!=f))
dv= *_i32(a,uint32(l2)+136)
*_u8(a,uint32(l0)+966)=uint8(base.B2i32(dv!=f))
a9= *_i32(a,uint32(l2)+364)
*_u8(a,uint32(l0)+964)=uint8(base.B2i32(a9!=f))
dw= *_i32(a,uint32(l1))
if dw!=1{goto e
}
dx= *_i32(a,uint32(l0)+1036)
if dx<7{goto e
}
dy= *_i32(a,uint32(l0)+892)
if dy!=1{goto e
}
dz=0
*_u16(a,uint32(l0)+964)=uint16(dz)
aQ:dB= *_i32(a,uint32(l2)+284)
*_u8(a,uint32(l0)+993)=uint8(dB)
dC= *_i32(a,uint32(l2)+288)
*_u8(a,uint32(l0)+994)=uint8(dC)
dD= *_i32(a,uint32(l2)+272)
b=0
*_u8(a,uint32(l0)+990)=uint8(base.B2i32(dD!=b))
dE= *_i32(a,uint32(l2)+276)
*_u8(a,uint32(l0)+991)=uint8(base.B2i32(dE!=b))
dF= *_i32(a,uint32(l2)+280)
*_u8(a,uint32(l0)+992)=uint8(base.B2i32(dF!=b))
dG= *_i32(a,uint32(l2)+412)
*_u8(a,uint32(l0)+974)=uint8(base.B2i32(dG!=b))
dH= *_i32(a,uint32(l2)+292)
*_u8(a,uint32(l0)+967)=uint8(base.B2i32(dH!=b))
dI= *_i32(a,uint32(l2)+372)
*_u8(a,uint32(l0)+968)=uint8(base.B2i32(dI!=b))
dJ= *_i32(a,uint32(l2)+376)
*_u8(a,uint32(l0)+969)=uint8(base.B2i32(dJ!=b))
dK= *_i32(a,uint32(l2)+380)
*_u8(a,uint32(l0)+970)=uint8(base.B2i32(dK!=b))
dL= *_i32(a,uint32(l2)+384)
*_u8(a,uint32(l0)+971)=uint8(base.B2i32(dL!=b))
dM= *_i32(a,uint32(l2)+388)
*_u8(a,uint32(l0)+972)=uint8(base.B2i32(dM!=b))
dN= *_i32(a,uint32(l2)+392)
*_u8(a,uint32(l0)+973)=uint8(base.B2i32(dN!=b))
dO= *_i32(a,uint32(l2)+560)
*_u8(a,uint32(l0)+975)=uint8(base.B2i32(dO!=b))
dP= *_i32(a,uint32(l2)+300)
*_u8(a,uint32(l0)+976)=uint8(base.B2i32(dP!=b))
dQ= *_i32(a,uint32(l2)+304)
*_u8(a,uint32(l0)+977)=uint8(base.B2i32(dQ!=b))
dR= *_i32(a,uint32(l2)+308)
*_u8(a,uint32(l0)+978)=uint8(base.B2i32(dR!=b))
dS= *_i32(a,uint32(l2)+440)
*_u8(a,uint32(l0)+979)=uint8(base.B2i32(dS!=b))
dT= *_i32(a,uint32(l2)+444)
*_u8(a,uint32(l0)+980)=uint8(base.B2i32(dT!=b))
dU= *_i32(a,uint32(l2)+448)
*_u8(a,uint32(l0)+981)=uint8(base.B2i32(dU!=b))
dV= *_i32(a,uint32(l2)+452)
*_u8(a,uint32(l0)+982)=uint8(base.B2i32(dV!=b))
dW= *_i32(a,uint32(l2)+456)
*_u8(a,uint32(l0)+983)=uint8(base.B2i32(dW!=b))
R= *_i32(a,uint32(l2)+332)
*_u8(a,uint32(l0)+985)=uint8(base.B2i32(R!=b))
dX= *_i32(a,uint32(l2)+296)
dY= *_i32(a,uint32(l2)+312)
*_u8(a,uint32(l0)+984)=uint8(base.B2i32(dX&dY!=b))
dZ= *_i32(a,uint32(l2)+348)
*_u8(a,uint32(l0)+987)=uint8(base.B2i32(R&dZ!=b))
d0= *_i32(a,uint32(l2)+352)
*_u8(a,uint32(l0)+988)=uint8(base.B2i32(R&d0!=b))
ba= *_i32(a,uint32(l2)+340)
if ba!=0{goto aR
}
bb=b
aS: *_u8(a,uint32(l0)+986)=uint8(bb)
d2= *_i32(a,uint32(l2)+356)
bc=0
*_u8(a,uint32(l0)+989)=uint8(base.B2i32(d2&ba!=bc))
d3= *_i32(a,uint32(l2)+120)
if d3==bc{goto aT
}
aU:d5=2056
*_u16(a,uint32(l0)+264)=uint16(d5)
*_i32(a,uint32(l0)+268)=0
f:ef=0
*_u8(a,uint32(l0)+272)=uint8(ef)
aV:eg=2056
*_u16(a,uint32(l0)+264)=uint16(eg)
bg=0
*_i32(a,uint32(l0)+268)=bg
*_i64(a,uint32(l0)+256)=1095216660735
bh=bg
aW:eh= *_i32(a,uint32(l0)+12)
if eh==1{goto aX
}
aY:ej= *_i32(a,uint32(l2)+264)
*_i32(a,uint32(l0)+956)=ej
ek= *_i32(a,uint32(l2)+528)
*_i32(a,uint32(l0)+960)=ek
el= *_i32(a,uint32(l1)+196)
*_u8(a,uint32(l0)+1100)=uint8(base.B2i32(el!=0))
em=int32(*_u8(a,uint32(l0)+252))
if em!=0{goto aZ
}
en= *_i32(a,uint32(l0)+92)
if en!=0{goto a0
}
bi=64
a1:if bh!=0{goto a2
}
bj=bi
a3:bk=bj
a4: *_i32(a,uint32(l0)+1028)=bk
eN= *_i64(a,uint32(l2)+492)
*_i64(a,uint32(l0)+1068)=eN
eO= *_i64(a,uint32(l2)+484)
*_i64(a,uint32(l0)+1060)=eO
eP= *_i64(a,uint32(l2)+476)
*_i64(a,uint32(l0)+1052)=eP
eQ= *_i64(a,uint32(l2)+468)
*_i64(a,uint32(l0)+1044)=eQ
eR= *_i64(a,uint32(l2)+564)
*_i64(a,uint32(l0)+1116)=eR
eo= *_i32(a,uint32(l2)+500)
*_i32(a,uint32(l0)+1024)=eo
ep= *_i32(a,uint32(l2)+88)
*_i32(a,uint32(l0)+1104)=ep
eS= *_i64(a,uint32(l2)+92)
*_i64(a,uint32(l0)+1108)=eS
eq= *_i32(a,uint32(l2)+572)
*_i32(a,uint32(l0)+1124)=eq
goto aL
e:dA= *_i32(a,uint32(l2)+368)
*_u8(a,uint32(l0)+965)=uint8(base.B2i32(dA&a9!=0))
goto aQ
aR:d1= *_i32(a,uint32(l2)+344)
bb=base.B2i32(d1!=0)
goto aS
a5:d6= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+268)=d6
d7= *_i32(a,uint32(l1)+80)
*_u8(a,uint32(l0)+264)=uint8(d7)
d8= *_i32(a,uint32(l1)+84)
*_u8(a,uint32(l0)+265)=uint8(d8)
d9= *_i32(a,uint32(l1)+88)
ea= *_i32(a,uint32(d9<<2)+uint32(_consts[76]))
*_i32(a,uint32(l0)+256)=ea
eb= *_i32(a,uint32(l1)+92)
bd= *_i32(a,uint32(eb<<2)+uint32(_consts[76]))
*_i32(a,uint32(l0)+260)=bd
g= *_i32(a,uint32(l0)+268)
switch g-1{case 0:goto a6
default:case 2:goto a7
}
if g==0{goto f
}
l=g
a:be= *_i32(a,uint32(l2)+396)
bf=0
*_u8(a,uint32(l0)+272)=uint8(base.B2i32(be!=bf))
if be==bf{goto aV
}
bh=l
goto aW
aT:d4= *_i32(a,uint32(l1)+184)
if d4==0{goto a5
}
goto aU
a8: *_i32(a,uint32(l0)+268)=0
goto f
a7:ee= *_i32(a,uint32(l0)+256)
if ee!=255{l=g
goto a
}
if bd!=255{l=g
goto a
}
*_i32(a,uint32(l0)+268)=0
goto f
a6:ec=int32(*_u8(a,uint32(l0)+264))
if ec!=8{l=g
goto a
}
ed=int32(*_u8(a,uint32(l0)+265))
if ed==8{goto a8
}
l=1
goto a
aX:ei=0
*_u16(a,uint32(l0)+945)=uint16(ei)
goto aY
aZ:bk=288
goto a4
a0:bi=160
goto a1
a2:bj=288
goto a3
}
func Fn31182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,d1,d2,d3,b,j,aD,d4,e,d5,bx,d6,d7,aE,X,d8 int32
var d9,by,ea,bz,s,k,v,Y,Z,aa,eb,bA,o,aF,I,bB int32
var ec,bC,ed,ee,ef,bD,eg,bE,ab,bF,bG,eh,ei,J,K,ac int32
var bH,ej,w,ek,bI,f,ad,el,em,en,aG,bJ,eo,ep,aH,eq int32
var ae,er,es,bK,et,bL,eu,ev,ew,bM,af,ex,ey,ez,eA,L int32
var c,eB,eC,eD,eE,bN,eF,bO,eG,bP,eH,aI,eI,eJ,eK,eL int32
var eM,bQ,eN,bR,eO,bS,eP,eQ,bT,ag,eR,bU,bV,bW,i,eS int32
var x,eT,bX,eU,bY,eV,aJ,eW,bZ,eX,eY,eZ,e0,b0,l,e1 int32
var aK,p,N,e2,b1,e3,b2,b3,e4,b4,e5,b5,b6,e6,e7,y int32
var t,e8,b7,e9,b8,fa,b9,fb,ca,fc,aL,aM,g,fd,fe,cb int32
var ff,cc,fg,cd,fh,ah,ce,aN,cf,fi,cg,ai,aO,aP,ch,aj int32
var ak,al,am,ci,aQ,an,aR,u,ao,ap,aq,cj,ck,aS,aT,cl int32
var aU,aV,aW,cm,cn,co,cp,q,r,aX,aY,ar,aZ,a0,O,a1 int32
var P,a2,a3,z,fj,cq,cr,cs,a4,Q,fk,fl,ct,fm,fn,cu int32
var fo,fp,cv,fq,fr,a5,cw,as,cx,fs,ft,cy,cz,A,fu,fv int32
var a6,B,fw,fx,a7,C,fy,fz,R,cA,cB,a8,S,fA,fB,cC int32
var fC,fD,cD,fE,fF,cE,fG,fH,a9,cF,at,cG,fI,fJ,cH,cI int32
var cJ,fK,ba,cK,fL,d,fM,cL,cM,fN,cN,bb,cO,cP,cQ,cR int32
var fO,cS,bc,cT,bd,cU,cV,be,cW,fP,fQ,cX,fR,bf,cY,cZ int32
var fS,c0,fT,bg,c1,fU,bh,c2,bi,bj,c3,bk,c4,c5,fV,au int32
var c6,fW,bl,c7,c8,c9,fX,da,T,db,dc,dd,D,de,fY,df int32
var av,dg,dh,di,dj,dk,dl,dm,dn,do,aw,U,dp,bm,dq,dr int32
var ds,bn,E,F,ax,fZ,bo,bp,dt,bq,du,dv,ay,dw,f0,f1 int32
var dx,dy,dz,f2,br,f3,dA,dB,az,bs,dC,G,H,aA,dD,dE int32
var dF,dG,V,dH,dI,aB,f4,bt,f5,f6,f7,f8,dJ,f9,ga,dK int32
var gb,W,gc,dL,gd,ge,gf,bu,gg,gh,dM,gi,gj,gk,gl,gm int32
var dN,dO,gn,gp,gq,gr,dP,gs,gt,h int32
var bv,dQ,dR,gu,bw,dS,dT,dU,dV,gv,dW,aC,dX,dY,dZ,d0 int64
var gw int64
_=fZ
n=0
d1=m.G0
d2=m.G4
if d1-d2<65536{goto N
}
d3=m.G0
b=d3-32
m.G0=b
j= *_i32(a,uint32(l1)+100)
aD=Fn30803(m,l0,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
*_i32(a,uint32(b)+20)=aD
if aD!=0{h=aD
goto b
}
*_i32(a,uint32(b)+24)=0
e=Fn30728(m,j,48,b+24)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
bx= *_i32(a,uint32(b)+24)
if bx==0{goto O
}
if e==0{L=bx
c=n
goto P
}
af=n
l:ex= *_i32(a,uint32(e)+24)
Fn30730(m,j,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(e)+24)=0
Fn30730(m,j,e)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA= *_i32(a,uint32(b)+24)
L=eA
c=af
P: *_i32(a,uint32(b)+20)=L
if L&255!=176{goto Q
}
Fn31185(m,l1)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
h=2
b:m.G0=b+32
return h
N:base.Wasm_trap_unreachable()
for{}
a:return 0
O:d6=32767
*_u16(a,uint32(e)+12)=uint16(d6)
*_i32(a,uint32(e))=20480
*_i32(a,uint32(e)+40)=j
d7= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(e)+44)=d7
*_i32(a,uint32(b)+8)=19945
aE= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=0
X=Fn30775(m,aE,1024,b+28)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9= *_i32(a,uint32(b)+28)
if d9!=0{w=X
goto e
}
by=Fn30817(m,l0,X,1024)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if by==0{w=X
goto e
}
bz=1
s=by
k=X
v=1024
R:Y=bz
Z=0
S:if uint32(s)<=uint32(Z){o=Z
goto w
}
aa=Z
T:eb=int32(*_i8(a,uint32(aa+k)))
if 31<eb{o=aa
goto w
}
bA=aa+1
if s!=bA{aa=bA
goto T
}
o=s
w:if uint32(s)<=uint32(o+1){goto x
}
aF=o+k
I=1
U:bB=I+aF
ec=int32(*_i8(a,uint32(bB)))
if 31<ec{goto V
}
ed=0
*_u8(a,uint32(bB))=uint8(ed)
ee=int32(*_u8(a,uint32(aF)))
if ee!=35{goto W
}
X:bE=1
Y=Y+bE
Z=I+o+bE
goto S
e:Fn30730(m,aE,w)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
bI= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=bI
f= *_i32(a,uint32(e)+36)
if bI==0{goto Y
}
Z:Fn31184(m,f)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(e)+36)
Fn30730(m,j,ev)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
bM=0
*_i32(a,uint32(e)+36)=bM
af=bM
goto l
aa:w=K
goto e
ab:if o==0{goto ac
}
ab=s-o
if ab==0{J=ab
K=k
ac=v
goto y
}
base.MemoryCopy(m,k,o+k,ab)
J=ab
K=k
ac=v
y:bH=Fn30817(m,l0,J+K,ac-J)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if bH!=0{bz=Y
s=bH+J
k=K
v=ac
goto R
}
goto aa
x:goto ab
V:bC=I+1
if uint32(o+bC)<uint32(s){I=bC
goto U
}
goto x
W:ef= *_i32(a,uint32(b)+8)
bD=m.T0[ef].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aF,I,Y,e,b+8)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
*_i32(a,uint32(b)+28)=bD
if bD!=0{w=k
goto e
}
goto X
ad:bF=v<<2
bG=Fn30786(m,aE,1,v,bF,k,b+28)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei= *_i32(a,uint32(b)+28)
if ei!=0{w=bG
goto e
}
J=s
K=bG
ac=bF
goto y
ac:if uint32(v)<65536{goto ad
}
*_i32(a,uint32(b)+28)=3
w=k
goto e
ae: *_i32(a,uint32(b)+24)=3
af=0
goto l
Y:ad= *_i32(a,uint32(e))
if f!=0{goto af
}
if ad&1==0{goto ae
}
ag:if ad&32!=0{goto ah
}
bL=185
ai: *_i32(a,uint32(b)+24)=bL
goto Z
af:if ad&4096==0{goto m
}
el= *_i32(a,uint32(f)+48)
em= *_i32(a,uint32(f)+60)
if el|em==0{goto m
}
en=int32(*_i16(a,uint32(e)+16))
aG=int32(*_i16(a,uint32(e)+12))
bJ=en-aG
eo=int32(*_u16(a,uint32(f)+4))
if bJ!=eo{goto aj
}
ak:ep=int32(*_u16(a,uint32(f)+8))
if ep!=aG&65535{goto al
}
am:aH=int32(*_u16(a,uint32(e)+18))
eq=int32(*_u16(a,uint32(f)+12))
if aH!=eq{goto an
}
ao:ae=int32(*_u16(a,uint32(e)+20))
er=int32(*_u16(a,uint32(f)+14))
if ae!=er{goto ap
}
aq:bK=base.I32_extend16_s(aH)+base.I32_extend16_s(ae)
et=int32(*_u16(a,uint32(f)+6))
if bK==et{goto m
}
*_u16(a,uint32(f)+6)=uint16(bK)
m:if ad&1!=0{goto ag
}
af=f
goto l
aj: *_u16(a,uint32(f)+4)=uint16(bJ)
goto ak
al: *_u16(a,uint32(f)+8)=uint16(aG)
goto am
an: *_u16(a,uint32(f)+12)=uint16(aH)
goto ao
ap: *_u16(a,uint32(f)+14)=uint16(ae)
es=0-ae
*_u16(a,uint32(f)+10)=uint16(es)
goto aq
ah:bL=186
goto ai
n:z=Fn30775(m,eR,aX,b+8)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
*_i32(a,uint32(l1)+24)=z
cq= *_i32(a,uint32(b)+8)
if cq!=0{h=cq
goto b
}
if ar!=0{goto ar
}
A=z
as:if a2==0{goto at
}
B=A
au:if a0==0{goto av
}
C=B
aw:if a3!=0{goto ax
}
fy= *_i32(a,uint32(l1)+24)
if fy!=C{goto ay
}
R=C
az:if q!=0{goto aA
}
aB:if q==0{goto z
}
cA=q&3
cB=0
if 4<=uint32(q){goto aC
}
cF=cB
aD:at=R+cF
cG=cA
aE:fI=int32(*_u8(a,uint32(at)))
if fI==32{goto aF
}
aG:cH=1
cI=cG-cH
if cI!=0{at=at+cH
cG=cI
goto aE
}
z:cJ=q+R
aH:fK=0
*_u8(a,uint32(cJ))=uint8(fK)
ba= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+20)=ba
if ba!=0{h=ba
goto b
}
cK=1
*_i32(a,uint32(l1)+28)=cK
fL= *_i32(a,uint32(c)+44)
*_i32(a,uint32(l1)+16)=fL+cK
d=Fn30728(m,j,16,b+20)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
*_i32(a,uint32(l1)+32)=d
cL= *_i32(a,uint32(b)+20)
if cL!=0{h=cL
goto b
}
cM=Fn31186(m,c,9190206)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if cM==0{goto aI
}
bb= *_i32(a,uint32(cM)+12)
*_i32(a,uint32(c)+36)=bb
cO=c+36
if bb<32768{cP=bb
cQ=cO
goto A
}
*_i32(a,uint32(cO))=32767
B:cR=Fn31186(m,c,9190161)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
if cR==0{goto aJ
}
bc= *_i32(a,uint32(cR)+12)
*_i32(a,uint32(c)+40)=bc
cT=c+40
if bc<32768{bd=bc
cU=cT
goto C
}
cV=cT
be=32767
aK: *_i32(a,uint32(cV))=be
cW=be
aL:fP= *_i32(a,uint32(c)+36)
fQ=cW+fP
*_u16(a,uint32(d))=uint16(fQ)
cX=Fn31186(m,c,9273918)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if cX!=0{goto aM
}
fS=int32(*_i16(a,uint32(d)))
c0=1
fT=base.I32_div_s(fS<<(uint(c0)%32)|c0,int32(3))
bg=fT
D: *_u16(a,uint32(d)+2)=uint16(bg)
c1=Fn31186(m,c,9287354)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if c1!=0{goto aN
}
bk= *_i32(a,uint32(c)+16)
if bk!=0{goto aO
}
fV=int32(*_i16(a,uint32(d)+2))
au=fV<<6
o: *_i32(a,uint32(d)+4)=au
c6=Fn31186(m,c,9287558)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
if c6!=0{goto aP
}
aQ:c9=Fn31186(m,c,9173826)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if c9!=0{goto aR
}
da=c+20
aS:T= *_i32(a,uint32(da))
if T==0{D=0
goto E
}
if uint32(T-32768)<4294901761{D=32767
goto E
}
db=0
dc=16
if T<db{goto aT
}
dd=T
aU:D=dd
E:de=Fn31186(m,c,9166533)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if de!=0{goto aV
}
df=c+24
aW:av= *_i32(a,uint32(df))
if av!=0{goto aX
}
dk= *_i32(a,uint32(d)+12)
if dk!=0{ay=dk
goto p
}
dl= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+12)=dl
ay=dl
p: *_i32(a,uint32(d)+8)=ay
dw=Fn31186(m,c,9235438)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if dw!=0{goto aY
}
dx= -1
aZ: *_i32(a,uint32(c)+32)=dx
dy= *_i32(a,uint32(c)+52)
dz=0
f2= *_i32(a,uint32(c)+44)
br=Fn30786(m,j,8,dz,f2,dz,b+20)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
*_i32(a,uint32(l1)+144)=br
dA= *_i32(a,uint32(b)+20)
if dA!=0{h=dA
goto b
}
dB=0
*_i32(a,uint32(l1)+148)=dB
az= *_i32(a,uint32(c)+44)
if az==dB{goto q
}
bs= *_i32(a,uint32(c)+32)
if az!=1{goto a0
}
V=0
a1:dH=br+V<<3
*_u16(a,uint32(dH)+4)=uint16(V)
dI= *_i32(a,uint32(dy+V*36)+4)
*_i32(a,uint32(dH))=dI
if dI!=bs{goto q
}
*_i32(a,uint32(l1)+148)=V
q:aB=Fn31186(m,c,9167335)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
bt=Fn31186(m,c,9282012)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if aB==0{goto f
}
if bt==0{goto f
}
f6= *_i32(a,uint32(aB)+4)
if f6!=1{goto f
}
f7= *_i32(a,uint32(bt)+4)
if f7!=1{goto f
}
f8= *_i32(a,uint32(aB)+12)
if f8==0{goto f
}
dJ= *_i32(a,uint32(bt)+12)
if dJ==0{goto f
}
f9=Fn30840(m,j,dJ,b+20)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
*_i32(a,uint32(l1)+132)=f9
dK= *_i32(a,uint32(b)+20)
if dK!=0{h=dK
goto b
}
gb= *_i32(a,uint32(aB)+12)
W=Fn30840(m,j,gb,b+20)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
*_i32(a,uint32(l1)+136)=W
dL= *_i32(a,uint32(b)+20)
if dL!=0{h=dL
goto b
}
gd=int32(*_u8(a,uint32(W)))
if gd|32!=105{goto i
}
ge=int32(*_u8(a,uint32(W)+1))
if ge|32!=115{goto i
}
gf=int32(*_u8(a,uint32(W)+2))
if gf|32!=111{goto i
}
bu=W+3
gg=Fn37990(m,bu,9381354)
a=m.M
if gg==0{goto F
}
gh=Fn37990(m,bu,9363169)
a=m.M
if gh!=0{goto G
}
dM= *_i32(a,uint32(l1)+132)
gi=int32(*_u8(a,uint32(dM)))
if gi!=49{goto G
}
gj=int32(*_u8(a,uint32(dM)+1))
if gj==0{goto F
}
G:gk=Fn37990(m,bu,9421457)
a=m.M
if gk!=0{goto i
}
gl= *_i32(a,uint32(l1)+132)
gm=Fn37990(m,gl,9178472)
a=m.M
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=l1
if gm!=0{goto H
}
a2: *_i64(a,uint32(b)+12)=281489831782755
H:dP=0
gs=Fn30787(m,25738048,dP,b+8,dP)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
h=gs
goto b
I:co=0
cp=1
q=ag
r=bV
aX=bU
aY=co
ar=bW
aZ=co
a0=1
O=n
a1=n
P=n
a2=cp
a3=cp
goto n
r:cj=0
if l==cj{goto a3
}
ck=Fn37997(m,l)
a=m.M
aS=an+ck+1
aT=ck
a4:if u!=0{goto a5
}
aU=cj
aV=aS
a6:aW=0
cm=base.B2i32(l==aW)
cn=base.B2i32(u==aW)
if aV==aW{q=aU
r=bV
aX=bU
aY=l
ar=bW
aZ=u
a0=cm
O=ao
a1=ap
P=aT
a2=aq
a3=cn
goto n
}
q=aU
r=aR
aX=aV
aY=l
ar=aQ
aZ=u
a0=cm
O=ao
a1=ap
P=aT
a2=aq
a3=cn
goto n
s:if y!=0{goto a7
}
ci=Fn37997(m,t)
a=m.M
aQ=aj
an=am+ci+1
aR=ak
u=al
ao=ci
ap=t
aq=0
goto r
t:ch=0
aj=aO
ak=ch
al=aP
am=ch
goto s
j:aO=0
aP=ai
goto t
u:cg=0
aj=cg
ak=ce
al=g
am=cg
goto s
Q:if L!=0{h=L
goto b
}
*_i32(a,uint32(l1)+140)=c
if l2<=0{goto J
}
if l2&65535==0{goto J
}
Fn31185(m,l1)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
h=6
goto b
J: *_i64(a,uint32(l1))=1
eC= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=eC|18
if c==0{goto c
}
eD= *_i32(a,uint32(c)+68)
if eD==0{goto c
}
eE= *_i32(a,uint32(c)+88)
bN=Fn30744(m,9282954,eE)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if bN==0{goto c
}
bO= *_i32(a,uint32(c)+76)
if bO==0{goto c
}
eG= *_i32(a,uint32(bN))
bP= *_i32(a,uint32(bO+eG<<4)+12)
if bP==0{goto c
}
eH=int32(*_u8(a,uint32(bP)))
aI=eH-67
if 45<uint32(aI&255){goto c
}
if base.I32_wrap_i64(int64(base.Ui64(int64(39586713576449))>>(uint(base.I64_extend_i32_u(aI))%64)))&1==0{goto c
}
eI=int32(*_u8(a,uint32(aI&255)+uint32(_consts[77])))
*_i32(a,uint32(c)+28)=eI
c:eJ= *_i32(a,uint32(c)+28)
switch eJ-16{case 0,16:goto a8
default:}
a9:eL= *_i32(a,uint32(c)+68)
if eL==0{goto k
}
eM= *_i32(a,uint32(c)+88)
bQ=Fn30744(m,9299543,eM)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if bQ==0{goto k
}
bR= *_i32(a,uint32(c)+76)
if bR==0{goto k
}
eO= *_i32(a,uint32(bQ))
bS= *_i32(a,uint32(bR+eO<<4)+12)
if bS==0{goto k
}
eP=Fn30840(m,j,bS,b+20)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
*_i32(a,uint32(l1)+20)=eP
bT= *_i32(a,uint32(b)+20)
if bT==0{goto K
}
h=bT
goto b
a8:eK= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=eK|4
goto a9
K:ag=0
*_i32(a,uint32(l1)+12)=ag
*_i32(a,uint32(b)+8)=ag
eR= *_i32(a,uint32(l1)+100)
bU=8
bV=7
bW=8682731
i= *_i32(a,uint32(l1)+140)
if i==ag{goto I
}
eS= *_i32(a,uint32(i)+68)
if eS==0{goto I
}
x=0
eT= *_i32(a,uint32(i)+88)
bX=Fn30744(m,9190456,eT)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if bX==0{l=x
goto g
}
bY= *_i32(a,uint32(i)+76)
if bY==0{l=x
goto g
}
eV= *_i32(a,uint32(bX))
aJ=bY+eV<<4
eW= *_i32(a,uint32(aJ)+4)
if eW!=1{l=x
goto g
}
bZ= *_i32(a,uint32(aJ)+12)
if bZ==0{l=x
goto g
}
eX=int32(*_u8(a,uint32(bZ)))
switch eX-73{case 0,6,32,38:goto ba
default:l=x
}
g:e1= *_i32(a,uint32(i)+68)
if e1==0{goto bb
}
p=0
N=1
e2= *_i32(a,uint32(i)+88)
b1=Fn30744(m,9300315,e2)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if b1==0{y=N
t=p
goto h
}
b2=0
b3= *_i32(a,uint32(i)+76)
if b3==b2{y=N
t=b2
goto h
}
e4= *_i32(a,uint32(b1))
b4=b3+e4<<4
e5= *_i32(a,uint32(b4)+4)
if e5!=1{y=N
t=0
goto h
}
b5=0
b6= *_i32(a,uint32(b4)+12)
if b6==b5{y=N
t=b5
goto h
}
e6=int32(*_u8(a,uint32(b6)))
if e6|32!=98{y=N
t=0
goto h
}
e7= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=e7|2
y=0
t=9010400
h:e8= *_i32(a,uint32(i)+68)
if e8==0{ai=p
goto j
}
b7=0
e9= *_i32(a,uint32(i)+88)
b8=Fn30744(m,9300678,e9)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if b8==0{g=p
goto d
}
b9= *_i32(a,uint32(i)+76)
if b9==0{g=p
goto d
}
fb= *_i32(a,uint32(b8))
ca=b9+fb<<4
fc= *_i32(a,uint32(ca)+4)
if fc!=1{g=p
goto d
}
aL= *_i32(a,uint32(ca)+12)
if aL==0{g=p
goto d
}
aM=int32(*_u8(a,uint32(aL)))
if aM==0{g=p
goto d
}
if aM==78{g=p
goto d
}
if aM==110{g=p
goto d
}
g=aL
d:fd= *_i32(a,uint32(i)+68)
if fd==0{aO=b7
aP=g
goto t
}
fe= *_i32(a,uint32(i)+88)
cb=Fn30744(m,9300717,fe)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if cb==0{ai=g
goto j
}
cc= *_i32(a,uint32(i)+76)
if cc==0{ai=g
goto j
}
fg= *_i32(a,uint32(cb))
cd=cc+fg<<4
fh= *_i32(a,uint32(cd)+4)
if fh!=1{aO=b7
aP=g
goto t
}
ah= *_i32(a,uint32(cd)+12)
if ah==0{ai=g
goto j
}
ce=0
aN=int32(*_u8(a,uint32(ah)))
if aN==ce{goto u
}
if aN==78{goto u
}
if aN==110{goto u
}
cf=Fn37997(m,ah)
a=m.M
aj=ah
ak=cf
al=g
am=cf+1
goto s
k: *_i32(a,uint32(l1)+20)=0
goto K
ba:eY= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=eY|1
eZ= *_i32(a,uint32(aJ)+12)
e0=int32(*_u8(a,uint32(eZ)))
if e0&223==79{goto bc
}
b0=9114464
bd:l=b0
goto g
bc:b0=8879696
goto bd
bb:aK=0
aQ=aK
an=aK
aR=x
u=aK
ao=n
ap=n
aq=1
goto r
a7:aQ=aj
an=am
aR=ak
u=al
ao=n
ap=0
aq=1
goto r
a3:aS=an
aT=n
goto a4
a5:cl=Fn37997(m,u)
a=m.M
aU=cl
aV=aS+cl+1
goto a6
ar:if r!=0{goto be
}
bf:if r==0{goto L
}
cr=r&3
cs=0
if 4<=uint32(r){goto bg
}
cw=cs
bh:as=z+cw
cx=cr
bi:fs=int32(*_u8(a,uint32(as)))
if fs==32{goto bj
}
bk:cy=1
cz=cx-cy
if cz!=0{as=as+cy
cx=cz
goto bi
}
L:A=r+z
goto as
be:base.MemoryCopy(m,z,ar,r)
goto bf
bg:a4=cs
bl:Q=z+a4
fk=int32(*_u8(a,uint32(Q)))
if fk==32{goto bm
}
bn:ct=Q+1
fm=int32(*_u8(a,uint32(ct)))
if fm==32{goto bo
}
bp:cu=Q+2
fo=int32(*_u8(a,uint32(cu)))
if fo==32{goto bq
}
br:cv=Q+3
fq=int32(*_u8(a,uint32(cv)))
if fq==32{goto bs
}
bt:a5=a4+4
if r&-4!=a5{a4=a5
goto bl
}
if cr==0{goto L
}
cw=a5
goto bh
bm:fl=45
*_u8(a,uint32(Q))=uint8(fl)
goto bn
bo:fn=45
*_u8(a,uint32(ct))=uint8(fn)
goto bp
bq:fp=45
*_u8(a,uint32(cu))=uint8(fp)
goto br
bs:fr=45
*_u8(a,uint32(cv))=uint8(fr)
goto bt
bj:ft=45
*_u8(a,uint32(as))=uint8(ft)
goto bk
at:fu= *_i32(a,uint32(l1)+24)
if fu!=A{goto bu
}
a6=A
bv:if O!=0{goto bw
}
bx:B=a6+O
goto au
bu:fv=32
*_u8(a,uint32(A))=uint8(fv)
a6=A+1
goto bv
bw:base.MemoryCopy(m,a6,a1,O)
goto bx
av:fw= *_i32(a,uint32(l1)+24)
if fw!=B{goto by
}
a7=B
bz:if P!=0{goto bA
}
bB:C=a7+P
goto aw
by:fx=32
*_u8(a,uint32(B))=uint8(fx)
a7=B+1
goto bz
bA:base.MemoryCopy(m,a7,aY,P)
goto bB
ax:cJ=C
goto aH
ay:fz=32
*_u8(a,uint32(C))=uint8(fz)
R=C+1
goto az
aA:base.MemoryCopy(m,R,aZ,q)
goto aB
aC:a8=cB
bC:S=R+a8
fA=int32(*_u8(a,uint32(S)))
if fA==32{goto bD
}
bE:cC=S+1
fC=int32(*_u8(a,uint32(cC)))
if fC==32{goto bF
}
bG:cD=S+2
fE=int32(*_u8(a,uint32(cD)))
if fE==32{goto bH
}
bI:cE=S+3
fG=int32(*_u8(a,uint32(cE)))
if fG==32{goto bJ
}
bK:a9=a8+4
if q&-4!=a9{a8=a9
goto bC
}
if cA==0{goto z
}
cF=a9
goto aD
bD:fB=45
*_u8(a,uint32(S))=uint8(fB)
goto bE
bF:fD=45
*_u8(a,uint32(cC))=uint8(fD)
goto bG
bH:fF=45
*_u8(a,uint32(cD))=uint8(fF)
goto bI
bJ:fH=45
*_u8(a,uint32(cE))=uint8(fH)
goto bK
aF:fJ=45
*_u8(a,uint32(at))=uint8(fJ)
goto aG
A:if 0<=cP{goto B
}
*_i32(a,uint32(cQ))=0
goto B
aI:cN=int32(*_i16(a,uint32(c)+12))
*_i32(a,uint32(c)+36)=cN
cP=cN
cQ=c+36
goto A
C:if 0<=bd{cW=bd
goto aL
}
cV=cU
be=0
goto aK
aJ:cS=int32(*_i16(a,uint32(c)+14))
*_i32(a,uint32(c)+40)=cS
bd=cS
cU=c+40
goto C
aM:bf= *_i32(a,uint32(cX)+12)
if uint32(bf-327666)<4294311965{bg=32767
goto D
}
cY=base.I32_div_s(bf+5,int32(10))
if bf< -14{goto bL
}
cZ=cY
bM:bg=cZ
goto D
bL:cZ=0-cY
goto bM
aN:bh= *_i32(a,uint32(c1)+12)
if uint32(bh-328899)<4294309499{au=32767
goto o
}
c2=bh>>31
bi=bh^c2-c2
bv=base.I64_extend_i32_s(int32(72270))
if bv==0{goto bN
}
dQ=base.I64_extend_i32_s(bi)
if bi<0{goto bO
}
dR=dQ
bP:gu=base.I64_div_u_s(base.I64_extend_i32_s(int32(460800))*dR+int64(uint64(bv)>>1),bv)
bj=base.I32_wrap_i64(gu)
bQ:if bi>>31|1<0{goto bR
}
c3=bj
bS:au=c3
goto o
bN:bj=2147483647
goto bQ
bO:dR=0-dQ
goto bP
bR:c3=0-bj
goto bS
aO:c4=32767
if uint32(c4)<uint32(bk){goto bT
}
c5=bk<<6
bU:au=c5
goto o
bT:c5=c4
goto bU
aP:bl= *_i32(a,uint32(c6)+12)
c7=bl>>31
if uint32(bl-32768)<4294901761{goto bV
}
c8=(bl^c7-c7)<<6
bW: *_i32(a,uint32(d)+12)=c8
goto aQ
bV:c8=2097088
goto bW
aR:da=c9+12
goto aS
aT:dd=(db-T<<(uint(dc)%32))>>(uint(dc)%32)
goto aU
v:if D==0{ay=E
goto p
}
ax=0
dW=base.I64_extend_i32_s(F)
fZ=base.B2i32(F<ax)
if F<ax{goto bX
}
aC=dW
bY:if aC==0{goto bZ
}
dX=base.I64_extend_i32_s(D)
if D<0{goto b0
}
dY=dX
b1:dZ=base.I64_extend_i32_s(E)
if E<0{goto b2
}
d0=dZ
b3:gw=base.I64_div_u_s(dY*d0+int64(uint64(aC)>>1),aC)
bo=base.I32_wrap_i64(gw)
b4:bp=0
dt=E>>31|1
if D<bp{goto b5
}
bq=dt
b6:if F<ax{goto b7
}
du=bq
b8:if du<0{goto b9
}
dv=bo
ca:ay=dv
goto p
M:bw=base.I64_extend_i32_s(int32(72))
if bw==0{goto cb
}
dS=base.I64_extend_i32_s(U)
if U<0{goto cc
}
dT=dS
cd:dU=base.I64_extend_i32_s(aw)
if aw<0{goto ce
}
dV=dU
cf:gv=base.I64_div_u_s(dT*dV+int64(uint64(bw)>>1),bw)
bm=base.I32_wrap_i64(gv)
cg:dq=0
dr=aw>>31|1
if U<dq{goto ch
}
ds=dr
ci:if ds<0{goto cj
}
bn=bm
ck: *_i32(a,uint32(dp))=bn
E=bn
F=U
goto v
cl:dm=32767
dn= *_i32(a,uint32(d)+12)
if dn!=0{E=dn
F=dm
goto v
}
do= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+12)=do
aw=do
U=dm
dp=d+12
goto M
aV:df=de+12
goto aW
aX:if uint32(av-32768)<4294901761{goto cl
}
dg=av>>31
dh=av^dg-dg
di= *_i32(a,uint32(d)+12)
if di!=0{E=di
F=dh
goto v
}
dj= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+12)=dj
aw=dj
U=dh
dp=d+12
goto M
cb:bm=2147483647
goto cg
cc:dT=0-dS
goto cd
ce:dV=0-dU
goto cf
ch:ds=dq-dr
goto ci
cj:bn=0-bm
goto ck
bX:aC=0-dW
goto bY
bZ:bo=2147483647
goto b4
b0:dY=0-dX
goto b1
b2:d0=0-dZ
goto b3
b5:bq=bp-dt
goto b6
b7:du=bp-bq
goto b8
b9:dv=ax-bo
goto ca
aY:f1= *_i32(a,uint32(dw)+12)
dx=f1
goto aZ
a0:dC=1
G=br
H=dC
aA=dy+40
cm:dD=H-1
*_u16(a,uint32(G+4))=uint16(dD)
dE= *_i32(a,uint32(aA-36))
*_i32(a,uint32(G))=dE
if dE==bs{goto cn
}
co: *_u16(a,uint32(G+12))=uint16(H)
dF= *_i32(a,uint32(aA))
*_i32(a,uint32(G+8))=dF
if dF==bs{goto cp
}
cq:dG=H+2
if H+1!=az&-2{G=G+16
H=dG
aA=aA+72
goto cm
}
if az&dC==0{goto q
}
V=dG-1
goto a1
cn: *_i32(a,uint32(l1)+148)=dD
goto co
cp: *_i32(a,uint32(l1)+148)=H
goto cq
F: *_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=l1
goto a2
f: *_i64(a,uint32(b)+12)=31159766850
*_i32(a,uint32(b)+8)=l1
dN=0
dO=Fn30787(m,25738048,dN,b+8,dN)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp= *_i32(a,uint32(l1)+36)
if gp==0{h=dO
goto b
}
gq= *_i32(a,uint32(l1)+40)
gr= *_i32(a,uint32(gq))
*_i32(a,uint32(l1)+92)=gr
h=dO
goto b
i: *_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=l1
goto H
}
func Fn32333(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var eZ,e0,e1,b,e2,e3,bR,e4,e5,O,as,bS,bT,at,k,d int32
var P,x,y,z,f,bU,e6,l,bV,e7,au,e8,n,e9,bW,av int32
var Q,bX,bY,aw,bZ,b0,b1,ax,b2,ay,az,fa,fb,b3,fc,R int32
var b4,b5,fd,b6,fe,ff,fg,fh,fi,fj,b7,b8,fk,fl,fm,fn int32
var aA,fo,fp,fq,b9,S,fr,fs,ca,ft,fu,fv,fw,cb,fx,T int32
var cc,cd,fy,ce,fz,fA,fB,fC,fD,fE,cf,cg,fF,fG,ch,ci int32
var fH,fI,aB,aC,aD,fJ,o,fK,cj,aE,U,ck,cl,aF,cm,cn int32
var co,aG,cp,aH,aI,fL,fM,aJ,cq,fN,fO,fP,fQ,fR,g,aK int32
var aL,cr,aM,fS,V,fT,aN,aO,fU,A,cs,aP,ct,fV,aQ,W int32
var aR,cu,cv,cw,p,fW,cx,aS,fX,B,fY,aT,aU,cy,cz,aV int32
var cA,aW,cB,cC,cD,cE,cF,C,cG,cH,cI,fZ,f0,cJ,f1,cK int32
var cL,f2,f3,f4,q,f5,cM,aX,f6,aY,cN,f7,cO,f8,f9,ga int32
var gb,gc,gd,cP,cQ,ge,gf,cR,c,gg,cS,gh,gi,gj,gk,gl int32
var cT,gm,X,cU,cV,gn,cW,gp,gq,gr,gs,gt,gu,cX,cY,gv int32
var gw,cZ,i,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,aZ int32
var c0,a0,gJ,c1,Y,gK,c2,a1,gL,c3,Z,a2,c4,gM,a3,c5 int32
var c6,c7,a4,c8,aa,gN,c9,da,ab,db,a5,dc,a6,gO,dd,ac int32
var gP,de,a7,gQ,df,ad,a8,dg,gR,a9,dh,di,dj,ba,dk,ae int32
var gS,dl,dm,af,dn,gT,gU,gV,do,gW,gX,gY,dp,gZ,ag,dq int32
var dr,g0,ds,g1,g2,g3,g4,g5,g6,dt,du,g7,g8,D,dv,g9 int32
var ha,dw,dx,ah,hb,hc,dy,hd,he,hf,hg,dz,hh,ai,dA,dB int32
var hi,dC,hj,hk,hl,hm,hn,ho,dD,dE,hp,hq,hr,dF,dG,bb int32
var hs,bc,ht,hu,hv,dH,hw,dI,j,dJ,bd,dK,hx,be,hy,dL int32
var hz,hA,hB,hC,hD,hE,dM,dN,aj,dO,hF,dP,r,dQ,bf,dR int32
var dS,dT,hG,ak,bg,bh,hH,hI,hJ,hK,bi,dU,hL,bj,dV,hM int32
var dW,hN,s,dX,bk,dY,dZ,hO,t,hP,d0,d1,hQ,bl,d2,hR int32
var hS,hT,hU,bm,d3,hV,hW,hX,hY,hZ,h0,d4,h1,h2,h3,h4 int32
var h5,h6,h7,h8,h9,ia,ib,ic,id,ie,ig,d5,ih,d6,E,bn int32
var ii,h,ij,e,ik,d7,il,im,in,u,io,ip,d8,al,bo,F int32
var iq,d9,ir,bp,bq,is,br,bs,it,G,ea,bt,eb,iu,bu,am int32
var ec,ed,bv,ee,ef,eg,v,iv,eh,bw,iw,H,ix,bx,by,ei int32
var ej,bz,ek,bA,el,em,en,eo,ep,I,eq,er,J,es,iy,bB int32
var bC,iz,bD,bE,iA,K,et,bF,eu,iB,bG,an,ev,ew,bH,ex int32
var ey,ez,w,iC,eA,bI,iD,L,iE,bJ,bK,eB,eC,bL,eD,bM int32
var eE,eF,eG,eH,eI,N,eJ,eK,eL,bN,eM,eN,eO,eP,bO,iF int32
var iG,eQ,iH,iI,iJ,bP,eR,iK,iL,iM,iN,ao,ap,aq,iO,iP int32
var iQ,iR,iS,iT,iU,eS,iV,iW int32
var iX,eT,iY,eU,bQ,iZ,eV,ar,i0,i1 float64
var eW,eX,eY int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fa,fg,fk,fu,fB,fF,fL,fP,ga,ge,gj,gr,gv,gH,gU,gX
_,_,_,_,_,_,_,_,_,_,_,_,_,_=g3,g7,he,hl,hp,hB,hY,h2,h4,ia,ic,iF,iM,iV
eZ=m.G0
e0=m.G4
if eZ-e0<65536{goto B
}
e1=m.G0
b=e1-416
m.G0=b
e2= *_i32(a,uint32(l8))
if 0<e2{goto h
}
e3= *_i32(a,uint32(l0)+188)
bR=e3+l1<<4
e4= *_i32(a,uint32(bR)+4)
e5=int32(*_u16(a,uint32(bR)+8))
O=l0+76
as=120
bS=l2+as
bT=8
at=l2+bT
k=l0+as
d=l0+112
P=b+6
x=l1
y=l7
z=e4+e5
C:f=x+1
bU=f<<4
e6= *_i32(a,uint32(l0)+188)
l=bU+e6
bV= *_i32(a,uint32(l))
e7= *_i32(a,uint32(l)+4)
au=e7-z
e8=m.G0
n=e8-16
m.G0=n
e9= *_i32(a,uint32(k)+8)
bW=int32(*_u16(a,uint32(k)+4))
av=base.I32_extend16_s(bW)
if av<0{goto D
}
Q=av>>5
E:if z<Q{goto F
}
bX=Q
G:bY=0
if bY<=z{goto H
}
aw=bY
I:if bW&17==0{goto J
}
K:ay= -2
az=l0+126
k: *_i32(a,uint32(n)+12)=az+aw<<1
fa=Fn35510(m,b,0,n+12,ay)
a=m.M
fb= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+8)=fb
m.G0=n+16
b3= *_i32(a,uint32(l6))
fc= *_i32(a,uint32(b)+16)
R=int32(*_i16(a,uint32(b)+4))
if R&2!=0{goto L
}
b4=fc
M:if R&17!=0{goto N
}
b5=b4
O:fd= *_i32(a,uint32(b)+8)
if R<0{goto P
}
b6=R>>5
Q:fe= *_i32(a,uint32(b3))
ff= *_i32(a,uint32(fe)+20)
fg=m.T0[ff].(func(*base.Module,int32,int32,int32)int32)(m,b3,b5,b6)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
fi= *_i32(a,uint32(l6)+4)
fj= *_i32(a,uint32(b)+8)
b7=int32(*_i16(a,uint32(b)+4))
if b7<0{goto R
}
b8=b7>>5
S: *_i32(a,uint32(l6)+4)=fi+b8
fk=Fn35521(m,b)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if bV==1{goto h
}
fm= *_i32(a,uint32(l)+4)
fn=int32(*_u16(a,uint32(l)+8))
aA=fm+fn
switch bV-4{case 0:goto T
case 1:goto U
default:ao=f
ap=y
aq=aA
}
i:iO= *_i32(a,uint32(l8))
if iO<=0{x=ao
y=ap
z=aq
goto C
}
h:m.G0=b+416
return
B:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(l8))=eS
iV=Fn35521(m,b+352)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
goto h
m:eS=1
goto l
V:iS= *_i32(a,uint32(ah))
iT= *_i32(a,uint32(iS)+4)
m.T0[iT].(func(*base.Module,int32))(m,ah)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
W:iP= *_i32(a,uint32(S))
iQ= *_i32(a,uint32(iP)+4)
m.T0[iQ].(func(*base.Module,int32))(m,S)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:Q=e9
goto E
F:bX=z
goto G
H:aw=bX
goto I
J:bZ=Q-aw
if au<bZ{goto X
}
b0=bZ
Y:b1=0
if b1<=au{goto Z
}
ax=b1
aa:if av&2!=0{goto ab
}
b2= *_i32(a,uint32(k)+16)
if b2!=0{ay=ax
az=b2
goto k
}
goto K
X:b0=au
goto Y
Z:ax=b0
goto aa
ab:ay=ax
az=l0+126
goto k
L:b4=P
goto M
N:b5=0
goto O
P:b6=fd
goto Q
a:return
R:b8=fj
goto S
U:ch= *_i32(a,uint32(l0)+188)
ci= *_i32(a,uint32(ch+bU)+12)
fH=int32(*_i16(a,uint32(l)+10))
fI= *_i32(a,uint32(l))
aB=ch+x<<4
aC= *_i32(a,uint32(aB+36))
aD=int32(*_u16(a,uint32(aB+40)))
fJ=m.G0
o=fJ-16
m.G0=o
fK= *_i32(a,uint32(k)+8)
cj=int32(*_u16(a,uint32(k)+4))
aE=base.I32_extend16_s(cj)
if aE<0{goto ac
}
U=aE>>5
ad:if aC<U{goto ae
}
ck=U
af:cl=0
if cl<=aC{goto ag
}
aF=cl
ah:if cj&17==0{goto ai
}
aj:aH= -2
aI=l0+126
n: *_i32(a,uint32(o)+12)=aI+aF<<1
fL=Fn35510(m,b+352,0,o+12,aH)
a=m.M
fM= *_i32(a,uint32(o)+12)
*_i32(a,uint32(o)+8)=fM
m.G0=o+16
if l4==0{goto ak
}
if l5<=0{goto d
}
g=l4
aK=0
al:aL=int32(*_i16(a,uint32(g+4)))
cr=int32(*_u16(a,uint32(b)+356))
if cr&1!=0{goto am
}
aM=0
fS= *_i32(a,uint32(g+8))
if aL<aM{goto an
}
V=aL>>5
ao:fT= *_i32(a,uint32(b)+368)
aN=base.I32_extend16_s(cr)
if aN&2!=0{goto ap
}
aO=fT
aq:fU= *_i32(a,uint32(b)+360)
if aN<0{goto ar
}
A=aN>>5
as:cs=0
if cs<A{goto at
}
aP=cs
au:ct=int32(*_u16(a,uint32(g)+4))
if ct&1!=0{C=255
goto e
}
fV= *_i32(a,uint32(g)+8)
aQ=base.I32_extend16_s(ct)
if aQ<0{goto av
}
W=aQ>>5
aw:if aM<W{goto ax
}
aR=W
ay:cu=W-aR
if V<cu{goto az
}
cv=cu
aA:cw=0
if cw<=V{goto aB
}
p=cw
aC:if aO==0{goto aD
}
fW= *_i32(a,uint32(g)+16)
cx=A&(A>>31)<<1
aS=aO+cx
if aP<0{goto aE
}
B=aP
aF:fY=base.B2i32(p<B)
aT=base.B2i32(B<p)-fY
if p<B{goto aG
}
aU=B
aH:if aU<=0{C=aT
goto e
}
if aQ&2!=0{goto aI
}
cy=fW
aJ:cz=aR<<1+cy
if cz==aS{C=aT
goto e
}
aV=cz
cA=aU+1
aW=aS
aK:cB=int32(*_u16(a,uint32(aV)))
cC=int32(*_u16(a,uint32(aW)))
if cB==cC{goto aL
}
C=int32(uint32(cB-cC)>>15)|1
e:cG=base.I32_extend8_s(C)
aM:cH=cG
aN:if cH!=0{goto aO
}
if l3!=0{cR=aK
goto o
}
d:fZ=123
*_u16(a,uint32(b)+6)=uint16(fZ)
f0=34
*_u16(a,uint32(b)+4)=uint16(f0)
*_i32(a,uint32(b))=26254004
cJ=0
f1= *_i32(a,uint32(b)+360)
cK=int32(*_i16(a,uint32(b)+356))
if cK<cJ{goto aP
}
cL=cK>>5
aQ:f2=Fn35560(m,b,b+352,cJ,cL)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
f4=125
*_u16(a,uint32(b)+288)=uint16(f4)
q=Fn35502(m,f2,b+288,0,1)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
cM=int32(*_u16(a,uint32(q)+4))
aX=base.I32_extend16_s(cM)
if cM&17!=0{aY=0
goto p
}
if aX&2!=0{goto aR
}
f6= *_i32(a,uint32(q)+16)
aY=f6
p:cN= *_i32(a,uint32(l6))
f7= *_i32(a,uint32(q)+8)
if aX<0{goto aS
}
cO=aX>>5
aT:f8= *_i32(a,uint32(cN))
f9= *_i32(a,uint32(f8)+20)
ga=m.T0[f9].(func(*base.Module,int32,int32,int32)int32)(m,cN,aY,cO)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc= *_i32(a,uint32(l6)+4)
gd= *_i32(a,uint32(q)+8)
cP=int32(*_i16(a,uint32(q)+4))
if cP<0{goto aU
}
cQ=cP>>5
aV: *_i32(a,uint32(l6)+4)=gc+cQ
ge=Fn35521(m,b)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
b:iJ= *_i32(a,uint32(l0)+188)
if f<ci{goto aW
}
bP=f
aX:eR=iJ+bP<<4
iK= *_i32(a,uint32(eR)+4)
iL=int32(*_u16(a,uint32(eR)+8))
iM=Fn35521(m,b+352)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
ao=bP
ap=0
aq=iK+iL
goto i
T:fo=int32(*_u8(a,uint32(l2)+184))
if fo!=0{goto aY
}
b9= *_i32(a,uint32(l0)+236)
if b9==0{goto aZ
}
ca=b9
a0:ft=2
*_u16(a,uint32(b)+4)=uint16(ft)
*_i32(a,uint32(b))=26254004
fu=Fn32064(m,ca,at,b,l8)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
fw= *_i32(a,uint32(l8))
if fw<=0{goto a1
}
a2:fF=Fn35521(m,b)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
ao=f
ap=y
aq=aA
goto i
aY:fp= *_i32(a,uint32(l2)+116)
Fn32335(m,l6,fp,at,bS,l8)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
ao=f
ap=y
aq=aA
goto i
aZ:S=Fn32781(m,O,l8)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
*_i32(a,uint32(l0)+236)=S
fs= *_i32(a,uint32(l8))
if 0<fs{goto W
}
ca=S
goto a0
a1:cb= *_i32(a,uint32(l6))
fx= *_i32(a,uint32(b)+16)
T=int32(*_i16(a,uint32(b)+4))
if T&2!=0{goto a3
}
cc=fx
a4:if T&17!=0{goto a5
}
cd=cc
a6:fy= *_i32(a,uint32(b)+8)
if T<0{goto a7
}
ce=T>>5
a8:fz= *_i32(a,uint32(cb))
fA= *_i32(a,uint32(fz)+20)
fB=m.T0[fA].(func(*base.Module,int32,int32,int32)int32)(m,cb,cd,ce)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD= *_i32(a,uint32(l6)+4)
fE= *_i32(a,uint32(b)+8)
cf=int32(*_i16(a,uint32(b)+4))
if cf<0{goto a9
}
cg=cf>>5
ba: *_i32(a,uint32(l6)+4)=fD+cg
goto a2
a3:cc=P
goto a4
a5:cd=0
goto a6
a7:ce=fy
goto a8
a9:cg=fE
goto ba
ac:U=fK
goto ad
ae:ck=aC
goto af
ag:aF=ck
goto ah
ai:cm=U-aF
if aD<cm{goto bb
}
cn=cm
bc:co=0
if co<=aD{goto bd
}
aG=co
be:if aE&2!=0{goto bf
}
cp= *_i32(a,uint32(k)+16)
if cp!=0{aH=aG
aI=cp
goto n
}
goto aj
bb:cn=aD
goto bc
bd:aG=cn
goto be
bf:aH=aG
aI=l0+126
goto n
o:c=l3+cR*96
if l2==0{goto q
}
gg= *_i32(a,uint32(l2)+112)
if gg!=f{goto q
}
cS= *_i32(a,uint32(l2)+116)
iX= *_f64(a,uint32(l2)+104)
if base.F64_eq(iX,float64(0))!=0{goto bg
}
gi=2
*_u16(a,uint32(b)+4)=uint16(gi)
*_i32(a,uint32(b))=26254004
gj=Fn32064(m,cS,c,b,l8)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
gl= *_i32(a,uint32(l8))
if gl<=0{goto bh
}
bi:gv=Fn35521(m,b)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
goto b
ak:aJ=int32(*_i16(a,uint32(aB+42)))
if aJ<0{goto d
}
if l5<=aJ{goto d
}
if l3!=0{cR=aJ
goto o
}
cq= *_i32(a,uint32(l6))
fN= *_i32(a,uint32(cq))
fO= *_i32(a,uint32(fN)+20)
fP=m.T0[fO].(func(*base.Module,int32,int32,int32)int32)(m,cq,25852454,4)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
fR= *_i32(a,uint32(l6)+4)
*_i32(a,uint32(l6)+4)=fR+4
goto b
am:cH=(aL^ -1)&1
goto aN
an:V=fS
goto ao
ap:aO=b+358
goto aq
ar:A=fU
goto as
at:aP=A
goto au
av:W=fV
goto aw
ax:aR=aM
goto ay
az:cv=V
goto aA
aB:p=cv
goto aC
aD:cG=base.I32_extend8_s(base.B2i32(p!=0))
goto aM
aE:fX=Fn35766(m,aS+cx)
a=m.M
B=fX
goto aF
aG:aU=p
goto aH
aI:cy=g+6
goto aJ
aL:cD=2
cE=1
cF=cA-cE
if cE<cF{aV=aV+cD
cA=cF
aW=aW+cD
goto aK
}
C=aT
goto e
aO:cI=aK+1
if l5!=cI{g=g- -64
aK=cI
goto al
}
goto d
aP:cL=f1
goto aQ
aR:aY=q+6
goto p
aS:cO=f7
goto aT
aU:cQ=gd
goto aV
q:cZ= *_i32(a,uint32(l0)+244)
if cZ==0{goto j
}
i=Fn35250(m,cZ,f)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
if i==0{goto j
}
gy=Fn15043(m,i,25842296,25852404,0)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
if gy!=0{goto j
}
gA=Fn15043(m,i,25842296,25852260,0)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if gA!=0{goto r
}
gC=Fn15043(m,i,25842296,25874208,0)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if gC!=0{goto r
}
gE=Fn15043(m,i,25842296,25881896,0)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if gE==0{goto bj
}
r:gG=2
*_u16(a,uint32(b)+292)=uint16(gG)
*_i32(a,uint32(b)+288)=26254004
gH=Fn32064(m,i,c,b+288,l8)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
aZ=b+288
c0=123
a0=0
gJ= *_i32(a,uint32(b)+296)
c1=int32(*_i16(a,uint32(b)+292))
if c1<a0{goto bk
}
Y=c1>>5
bl:gK= *_i32(a,uint32(aZ)+16)
c2=int32(*_u16(a,uint32(aZ)+4))
if c2&2!=0{goto bm
}
a1=gK
bn:gL= *_i32(a,uint32(aZ)+8)
c3=base.I32_extend16_s(c2)
if c3<0{goto bo
}
Z=c3>>5
bp:if a0<Z{goto bq
}
a2=Z
br:c4=0
gM=m.G0
a3=gM-16
m.G0=a3
*_u16(a,uint32(a3)+14)=uint16(c0)
c5=Z-a2
if Y<c5{goto bs
}
c6=c5
bt:c7=0
if c7<=Y{goto bu
}
a4=c7
bv:if a4<=0{ab=c4
goto s
}
c8=a4<<1
aa=a1+a2<<1
bw:gN=int32(*_u16(a,uint32(aa)))
if c0==gN{goto bx
}
c9=2
da=c8-c9
if da!=0{c8=da
aa=aa+c9
goto bw
}
ab=c4
s:m.G0=a3+16
if ab!=0{goto by
}
db= -1
bz:if db<0{goto bA
}
bB:gU=Fn32311(m,b,b+288,O,l8)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
do=0
Fn32333(m,b,do,do,l3,l4,l5,l6,y,l8)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
gX=Fn32313(m,b)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
bC:g7=Fn35521(m,b+288)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
goto b
bg:Fn32335(m,l6,cS,at,bS,l8)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
goto b
bh:cT= *_i32(a,uint32(l6))
gm= *_i32(a,uint32(b)+16)
X=int32(*_i16(a,uint32(b)+4))
if X&2!=0{goto bD
}
cU=gm
bE:if X&17!=0{goto bF
}
cV=cU
bG:gn= *_i32(a,uint32(b)+8)
if X<0{goto bH
}
cW=X>>5
bI:gp= *_i32(a,uint32(cT))
gq= *_i32(a,uint32(gp)+20)
gr=m.T0[gq].(func(*base.Module,int32,int32,int32)int32)(m,cT,cV,cW)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
gt= *_i32(a,uint32(l6)+4)
gu= *_i32(a,uint32(b)+8)
cX=int32(*_i16(a,uint32(b)+4))
if cX<0{goto bJ
}
cY=cX>>5
bK: *_i32(a,uint32(l6)+4)=gt+cY
goto bi
bD:cU=P
goto bE
bF:cV=0
goto bG
bH:cW=gn
goto bI
bJ:cY=gu
goto bK
bj:Fn32336(m,l6,i,c,l8)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
goto b
j:if uint32(fI-5)<2{goto bL
}
D=0
bM:if D!=0{goto bN
}
bO:eW=int64(*_u32(a,uint32(c)+24))
if uint64(eW)<6{goto bP
}
dw=0
bQ:if dw&1!=0{goto bR
}
hr= *_i32(a,uint32(c)+24)
if hr==0{goto bS
}
hu= *_i32(a,uint32(c)+24)
if hu!=3{goto bT
}
dH= *_i32(a,uint32(c)+8)
if dH!=0{goto bU
}
hw= *_i32(a,uint32(l8))
if hw<=0{goto bV
}
bW:dI=c+28
bX:j=dI
bY:dJ=int32(*_u16(a,uint32(j)+4))
bd=base.I32_extend16_s(dJ)
dK= *_i32(a,uint32(l6))
if dJ&17!=0{be=0
goto t
}
if bd&2!=0{be=j+6
goto t
}
hx= *_i32(a,uint32(j)+16)
be=hx
t:hy= *_i32(a,uint32(j)+8)
if bd<0{goto bZ
}
dL=bd>>5
b0:hz= *_i32(a,uint32(dK))
hA= *_i32(a,uint32(hz)+20)
hB=m.T0[hA].(func(*base.Module,int32,int32,int32)int32)(m,dK,be,dL)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
hD= *_i32(a,uint32(l6)+4)
hE= *_i32(a,uint32(j)+8)
dM=int32(*_i16(a,uint32(j)+4))
if dM<0{goto b1
}
dN=dM>>5
b2: *_i32(a,uint32(l6)+4)=hD+dN
goto b
u:dp= *_i32(a,uint32(l6))
gZ= *_i32(a,uint32(b)+304)
ag=int32(*_i16(a,uint32(b)+292))
if ag&2!=0{goto b3
}
dq=gZ
b4:if ag&17!=0{goto b5
}
dr=dq
b6:g0= *_i32(a,uint32(b)+296)
if ag<0{goto b7
}
ds=ag>>5
b8:g1= *_i32(a,uint32(dp))
g2= *_i32(a,uint32(g1)+20)
g3=m.T0[g2].(func(*base.Module,int32,int32,int32)int32)(m,dp,dr,ds)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
g5= *_i32(a,uint32(l6)+4)
g6= *_i32(a,uint32(b)+296)
dt=int32(*_i16(a,uint32(b)+292))
if dt<0{goto b9
}
du=dt>>5
ca: *_i32(a,uint32(l6)+4)=g5+du
goto bC
bk:Y=gJ
goto bl
bm:a1=b+294
goto bn
bo:Z=gL
goto bp
bq:a2=a0
goto br
bs:c6=Y
goto bt
bu:a4=c6
goto bv
bx:ab=aa
goto s
by:db=(ab-a1)>>1
goto bz
bA:a5=b+288
dc=39
a6=0
gO= *_i32(a,uint32(b)+296)
dd=int32(*_i16(a,uint32(b)+292))
if dd<a6{goto cb
}
ac=dd>>5
cc:gP= *_i32(a,uint32(a5)+16)
de=int32(*_u16(a,uint32(a5)+4))
if de&2!=0{goto cd
}
a7=gP
ce:gQ= *_i32(a,uint32(a5)+8)
df=base.I32_extend16_s(de)
if df<0{goto cf
}
ad=df>>5
cg:if a6<ad{goto ch
}
a8=ad
ci:dg=0
gR=m.G0
a9=gR-16
m.G0=a9
*_u16(a,uint32(a9)+14)=uint16(dc)
dh=ad-a8
if ac<dh{goto cj
}
di=dh
ck:dj=0
if dj<=ac{goto cl
}
ba=dj
cm:if ba<=0{af=dg
goto v
}
dk=ba<<1
ae=a7+a8<<1
cn:gS=int32(*_u16(a,uint32(ae)))
if dc==gS{goto co
}
dl=2
dm=dk-dl
if dm!=0{dk=dm
ae=ae+dl
goto cn
}
af=dg
v:m.G0=a9+16
if af!=0{goto cp
}
dn= -1
cq:if dn<0{goto u
}
gT= *_i32(a,uint32(l0)+116)
if gT==1{goto u
}
goto bB
cb:ac=gO
goto cc
cd:a7=b+294
goto ce
cf:ad=gQ
goto cg
ch:a8=a6
goto ci
cj:di=ac
goto ck
cl:ba=di
goto cm
co:af=ae
goto v
cp:dn=(af-a7)>>1
goto cq
b3:dq=b+294
goto b4
b5:dr=0
goto b6
b7:ds=g0
goto b8
b9:du=g6
goto ca
w:aj=x+3
if D==2{goto cr
}
switch D-3{case 0,2:goto cs
case 1:goto ct
default:eS=5
goto l
}
bL:D=fH
goto bM
bN:dv= *_i32(a,uint32(l0)+244)
if dv==0{goto w
}
g9=Fn35250(m,dv,f)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
if g9==0{goto w
}
goto bO
bP:dw=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(eW<<3)%64)))
goto bQ
bR:dx= *_i32(a,uint32(l0)+236)
if dx==0{goto cu
}
dy=dx
cv:hd=2
*_u16(a,uint32(b)+4)=uint16(hd)
*_i32(a,uint32(b))=26254004
he=Fn32064(m,dy,c,b,l8)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
hg= *_i32(a,uint32(l8))
if hg<=0{goto cw
}
cx:hp=Fn35521(m,b)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
goto b
cu:ah=Fn32781(m,O,l8)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
*_i32(a,uint32(l0)+236)=ah
hc= *_i32(a,uint32(l8))
if 0<hc{goto V
}
dy=ah
goto cv
cw:dz= *_i32(a,uint32(l6))
hh= *_i32(a,uint32(b)+16)
ai=int32(*_i16(a,uint32(b)+4))
if ai&2!=0{goto cy
}
dA=hh
cz:if ai&17!=0{goto cA
}
dB=dA
cB:hi= *_i32(a,uint32(b)+8)
if ai<0{goto cC
}
dC=ai>>5
cD:hj= *_i32(a,uint32(dz))
hk= *_i32(a,uint32(hj)+20)
hl=m.T0[hk].(func(*base.Module,int32,int32,int32)int32)(m,dz,dB,dC)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
hn= *_i32(a,uint32(l6)+4)
ho= *_i32(a,uint32(b)+8)
dD=int32(*_i16(a,uint32(b)+4))
if dD<0{goto cE
}
dE=dD>>5
cF: *_i32(a,uint32(l6)+4)=hn+dE
goto cx
cy:dA=P
goto cz
cA:dB=0
goto cB
cC:dC=hi
goto cD
cE:dE=ho
goto cF
bS:dF= *_i32(a,uint32(l0)+240)
if dF!=0{bc=dF
goto x
}
dG=3
bb=Fn31858(m,dG,dG,O)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
*_i32(a,uint32(l0)+240)=bb
if bb!=0{bc=bb
goto x
}
*_i32(a,uint32(l8))=7
bc=0
x:Fn32336(m,l6,bc,c,l8)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
goto b
bT:hv= *_i32(a,uint32(l8))
if hv<=0{goto cG
}
cH:j=c+28
goto bY
cG: *_i32(a,uint32(l8))=3
goto cH
bU:dI=dH
goto bX
bV: *_i32(a,uint32(l8))=7
goto bW
bZ:dL=hy
goto b0
b1:dN=hE
goto b2
cr:eX=int64(*_u32(a,uint32(c)+24))
if uint64(eX)<6{goto cI
}
dO=0
cJ:if dO&1==0{goto m
}
eT=Fn32048(m,c,l8)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
dP= *_i32(a,uint32(d)+76)
r=x+5
dQ= *_i32(a,uint32(dP+r<<4)+12)
if r<dQ{goto cK
}
bf=r
cL:dR=bf+1
dS= *_i32(a,uint32(d)+80)
if dS<=dR{t=r
goto c
}
dT=dP+dR<<4
hG= *_i32(a,uint32(dT))
if hG==6{t=r
goto c
}
ak=dT
bg=bf
bh=r
cM:hH= *_i32(a,uint32(ak))
switch hH-12{case 0:goto cN
case 1:goto cO
default:eU=float64(-1.23456789e+08)
}
cP:bQ=eU
cQ:bi= *_i32(a,uint32(d)+76)
dU= *_i32(a,uint32(bi+bg<<4+36))
hL= *_i32(a,uint32(d)+16)
bj=int32(*_i16(a,uint32(d)+12))
if bj<0{goto cR
}
dV=bj>>5
cS:if uint32(dV)<=uint32(dU){goto y
}
hM= *_i32(a,uint32(d)+24)
if bj&2!=0{goto cT
}
dW=hM
cU:hN=int32(*_u16(a,uint32(dU<<1+dW)))
if hN!=60{goto y
}
if base.F64_lt(bQ,eT)!=0{goto z
}
t=bh
c:Fn32337(m,l0,t,0,l3,l4,l5,l6,l8)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
goto b
cI:dO=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(eX<<3)%64)))
goto cJ
cK:bf=dQ
goto cL
cV:t=s
goto c
cO:hJ= *_i32(a,uint32(d)+88)
hK=int32(*_i16(a,uint32(ak)+10))
iY= *_f64(a,uint32(hJ+hK<<3))
eU=iY
goto cP
cN:hI=int32(*_i16(a,uint32(ak)+10))
bQ=base.F64_convert_i32_s(hI)
goto cQ
z:s=bg+3
dX= *_i32(a,uint32(bi+s<<4)+12)
if s<dX{goto cW
}
bk=s
cX:dY=bk+1
if dS<=dY{t=s
goto c
}
dZ=bi+dY<<4
hO= *_i32(a,uint32(dZ))
if hO!=6{ak=dZ
bg=bk
bh=s
goto cM
}
goto cV
y:if base.F64_le(bQ,eT)==0{t=bh
goto c
}
goto z
cR:dV=hL
goto cS
cT:dW=l0+126
goto cU
cW:bk=dX
goto cX
ct:ie= *_i32(a,uint32(c)+24)
if ie!=3{goto cY
}
d5= *_i32(a,uint32(c)+8)
if d5!=0{goto cZ
}
ih= *_i32(a,uint32(l8))
if ih<=0{goto c0
}
c1:d6=c+28
c2:E=d6
c3:bn=0
ii=m.G0
h=ii-80
m.G0=h
ij= *_i32(a,uint32(l8))
if ij<=bn{goto c4
}
eQ=bn
c5:m.G0=h+80
Fn32337(m,l0,eQ,0,l3,l4,l5,l6,l8)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
goto b
cs:eY=int64(*_u32(a,uint32(c)+24))
if uint64(eY)<6{goto c6
}
d0=0
c7:if d0&1==0{goto m
}
if D==3{goto c8
}
d1=268
c9:hQ= *_i32(a,uint32(d)+76)
bl=hQ+aj<<4
d2= *_i32(a,uint32(bl))
if d2&-2==12{goto da
}
eV=float64(0)
db:ar=eV
dc:hU=m.G0
bm=hU-96
m.G0=bm
*_i32(a,uint32(b)+4)=b+352
*_i32(a,uint32(b))=aj
d3=Fn32037(m,b+8)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
hW=0
*_u8(a,uint32(b)+184)=uint8(hW)
hX=2
*_u16(a,uint32(b)+124)=uint16(hX)
*_i32(a,uint32(b)+120)=26254004
*_i64(a,uint32(b)+112)=4294967295
*_f64(a,uint32(b)+104)=ar
if base.F64_eq(ar,float64(0))!=0{goto dd
}
i0=Fn32048(m,c,l8)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
d4=Fn32038(m,bm,base.F64_sub(i0,ar))
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
h2=Fn32041(m,d3,d4)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
h4=Fn32044(m,d4)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
de:m.G0=bm+96
i1=Fn32048(m,c,l8)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
h7=Fn33092(m,d,aj,l0+d1,b,i1,l8)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
Fn32337(m,l0,h7,b,l3,l4,l5,l6,l8)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
ia=Fn35521(m,b+as)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
ic=Fn32044(m,b+bT)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
goto b
c6:d0=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(eY<<3)%64)))
goto c7
c8:d1=252
goto c9
da:if d2!=12{hS= *_i32(a,uint32(d)+88)
hT=int32(*_i16(a,uint32(bl)+10))
iZ= *_f64(a,uint32(hS+hT<<3))
eV=iZ
goto db
}
hR=int32(*_i16(a,uint32(bl)+10))
ar=base.F64_convert_i32_s(hR)
goto dc
dd:hY=Fn32041(m,d3,c)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
goto de
cY:ig= *_i32(a,uint32(l8))
if ig<=0{goto df
}
dg:E=c+28
goto c3
df: *_i32(a,uint32(l8))=3
goto dg
cZ:d6=d5
goto c2
c0: *_i32(a,uint32(l8))=7
goto c1
c4: *_i32(a,uint32(h)+12)=25881884
e=h+16
ik=8
*_u16(a,uint32(e)+4)=uint16(ik)
*_i32(a,uint32(e))=26254004
d7= *_i32(a,uint32(h+12))
if d7==0{goto dh
}
im=168
*_i32(a,uint32(e)+16)=d7
*_u16(a,uint32(e)+4)=uint16(im)
*_i32(a,uint32(e)+12)=5
di:in= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+8)=in
u=l0+120
io= *_i32(a,uint32(d)+76)
ip= *_i32(a,uint32(d)+80)
d8=io
al=bn
bo=aj
dj:F=d8+bo<<4
iq= *_i32(a,uint32(F))
if iq==6{bO=al
goto A
}
d9=int32(*_u16(a,uint32(E)+4))
if d9&1!=0{goto dk
}
bp= *_i32(a,uint32(F)+4)
bq=int32(*_u16(a,uint32(F)+8))
is= *_i32(a,uint32(E)+16)
br=base.I32_extend16_s(d9)
if br&2!=0{goto dl
}
bs=is
dm:it= *_i32(a,uint32(E)+8)
if br<0{goto dn
}
G=br>>5
do:ea=0
if ea<G{goto dp
}
bt=ea
dq:eb=int32(*_u16(a,uint32(u)+4))
if eb&1!=0{I=255
goto f
}
iu= *_i32(a,uint32(u)+8)
bu=base.I32_extend16_s(eb)
if bu<0{goto dr
}
am=bu>>5
ds:if bp<am{goto dt
}
ec=am
du:ed=0
if ed<=bp{goto dv
}
bv=ed
dw:ee=am-bv
if bq<ee{goto dx
}
ef=ee
dy:eg=0
if eg<=bq{goto dz
}
v=eg
dA:if bs==0{goto dB
}
iv= *_i32(a,uint32(u)+16)
eh=G&(G>>31)<<1
bw=bs+eh
if bt<0{goto dC
}
H=bt
dD:ix=base.B2i32(v<H)
bx=base.B2i32(H<v)-ix
if v<H{goto dE
}
by=H
dF:if by<=0{I=bx
goto f
}
if bu&2!=0{goto dG
}
ei=iv
dH:ej=bv<<1+ei
if ej==bw{I=bx
goto f
}
bz=ej
ek=by+1
bA=bw
dI:el=int32(*_u16(a,uint32(bz)))
em=int32(*_u16(a,uint32(bA)))
if el==em{goto dJ
}
I=int32(uint32(el-em)>>15)|1
f:eq=base.I32_extend8_s(I)
dK:er=eq
dL:J=bo+1
if er==0{goto dM
}
if al==0{goto dN
}
bN=al
dO:eM= *_i32(a,uint32(d)+76)
eN= *_i32(a,uint32(eM+J<<4)+12)
if J<eN{goto dP
}
eO=J
dQ:eP=eO+1
if eP<ip{d8=eM
al=bN
bo=eP
goto dj
}
bO=bN
A:iF=Fn35521(m,e)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
eQ=bO
goto c5
dh:il=2
*_u16(a,uint32(e)+4)=uint16(il)
goto di
dk:ir=int32(*_u8(a,uint32(d)+12))
er=(ir^ -1)&1
goto dL
dl:bs=E+6
goto dm
dn:G=it
goto do
dp:bt=G
goto dq
dr:am=iu
goto ds
dt:ec=bp
goto du
dv:bv=ec
goto dw
dx:ef=bq
goto dy
dz:v=ef
goto dA
dB:eq=base.I32_extend8_s(base.B2i32(v!=0))
goto dK
dC:iw=Fn35766(m,bw+eh)
a=m.M
H=iw
goto dD
dE:by=v
goto dF
dG:ei=l0+126
goto dH
dJ:en=2
eo=1
ep=ek-eo
if eo<ep{bz=bz+en
ek=ep
bA=bA+en
goto dI
}
I=bx
goto f
dM:bO=J
goto A
dN:es=int32(*_u16(a,uint32(e)+4))
if es&1!=0{goto dR
}
bB= *_i32(a,uint32(F)+4)
bC=int32(*_u16(a,uint32(F)+8))
iz= *_i32(a,uint32(e)+16)
bD=base.I32_extend16_s(es)
if bD&2!=0{goto dS
}
bE=iz
dT:iA= *_i32(a,uint32(e)+8)
if bD<0{goto dU
}
K=bD>>5
dV:et=0
if et<K{goto dW
}
bF=et
dX:eu=int32(*_u16(a,uint32(u)+4))
if eu&1!=0{N=255
goto g
}
iB= *_i32(a,uint32(u)+8)
bG=base.I32_extend16_s(eu)
if bG<0{goto dY
}
an=bG>>5
dZ:if bB<an{goto d0
}
ev=an
d1:ew=0
if ew<=bB{goto d2
}
bH=ew
d3:ex=an-bH
if bC<ex{goto d4
}
ey=ex
d5:ez=0
if ez<=bC{goto d6
}
w=ez
d7:if bE==0{goto d8
}
iC= *_i32(a,uint32(u)+16)
eA=K&(K>>31)<<1
bI=bE+eA
if bF<0{goto d9
}
L=bF
ea:iE=base.B2i32(w<L)
bJ=base.B2i32(L<w)-iE
if w<L{goto eb
}
bK=L
ec:if bK<=0{N=bJ
goto g
}
if bG&2!=0{goto ed
}
eB=iC
ee:eC=bH<<1+eB
if eC==bI{N=bJ
goto g
}
bL=eC
eD=bK+1
bM=bI
ef:eE=int32(*_u16(a,uint32(bL)))
eF=int32(*_u16(a,uint32(bM)))
if eE==eF{goto eg
}
N=int32(uint32(eE-eF)>>15)|1
g:eJ=base.I32_extend8_s(N)
eh:eK=eJ
ei:if eK!=0{goto ej
}
eL=J
ek:bN=eL
goto dO
dR:iy=int32(*_u8(a,uint32(d)+12))
eK=(iy^ -1)&1
goto ei
dS:bE=h+22
goto dT
dU:K=iA
goto dV
dW:bF=K
goto dX
dY:an=iB
goto dZ
d0:ev=bB
goto d1
d2:bH=ev
goto d3
d4:ey=bC
goto d5
d6:w=ey
goto d7
d8:eJ=base.I32_extend8_s(base.B2i32(w!=0))
goto eh
d9:iD=Fn35766(m,bI+eA)
a=m.M
L=iD
goto ea
eb:bK=w
goto ec
ed:eB=l0+126
goto ee
eg:eG=2
eH=1
eI=eD-eH
if eH<eI{bL=bL+eG
eD=eI
bM=bM+eG
goto ef
}
N=bJ
goto g
ej:eL=0
goto ek
dP:eO=eN
goto dQ
aW:bP=ci
goto aX
}
func Fn32337(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var as,b,at,au,av,aw,C,D,ax,ay,E,F,f,p,c,q int32
var G,d,H,g,h,I,az,aA,aB,J,aC,K,L,aD,aE,N int32
var i,aF,aG,O,P,r,aH,Q,aI,R,S,aJ,aK,aL,aM,aN int32
var aO,aP,T,U,s,V,aQ,aR,W,aS,X,Y,aT,aU,aV,j int32
var t,Z,aW,aa,k,aX,ab,u,aY,ac,l,v,ad,aZ,w,ae int32
var af,ag,x,ah,n,a0,ai,aj,o,ak,a1,a2,a3,a4,e,y int32
var al,am,a5,a6,a7,z,a8,a9,ba,bb,bc,an,A,ao,bd,B int32
var be,ap,bf,bg,bh,bi,bj,bk,aq,ar,bl,bm,bn,bo,bp int32
_,_,_,_,_,_,_,_,_,_=az,aD,aJ,aO,aU,a2,a9,bb,bh,bl
as=m.G0
b=as-496
m.G0=b
at= *_i32(a,uint32(l7))
if 0<at{goto b
}
au= *_i32(a,uint32(l0)+116)
if au!=1{goto g
}
aw=2
*_u16(a,uint32(b)+364)=uint16(aw)
*_i32(a,uint32(b)+360)=26254004
C= *_i32(a,uint32(l0)+188)
D=C+l1<<4
ax= *_i32(a,uint32(D)+4)
ay=int32(*_u16(a,uint32(D)+8))
E=l0+76
F=120
f=l0+F
p=l1
c=ax+ay
q=C
c:G=1
d=p+G
H=d<<4
g=q+H
h= *_i32(a,uint32(g)+4)
I= *_i32(a,uint32(g))
switch I-G{case 0:goto h
case 1,3:goto i
default:X=d
Y=c
case 4:goto j
}
k:aT= *_i32(a,uint32(l0)+188)
p=X
c=Y
q=aT
goto c
l:bn= *_i32(a,uint32(i))
bo= *_i32(a,uint32(bn)+4)
m.T0[bo].(func(*base.Module,int32))(m,i)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+496
return
g:Fn32333(m,l0,l1,l2,l3,l4,l5,l6,0,l7)
a=m.M
av=m.ExcPending
if av==0{goto b
}
a:return
h:aU=Fn35560(m,b+360,f,c,h-c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
j=0
t=b+360
Z=123
aW= *_i32(a,uint32(b)+368)
aa=int32(*_i16(a,uint32(b)+364))
if aa<j{goto m
}
k=aa>>5
n:aX= *_i32(a,uint32(t)+16)
ab=int32(*_u16(a,uint32(t)+4))
if ab&2!=0{goto o
}
u=aX
p:aY= *_i32(a,uint32(t)+8)
ac=base.I32_extend16_s(ab)
if ac<0{goto q
}
l=ac>>5
r:if j<l{goto s
}
v=l
t:ad=0
aZ=m.G0
w=aZ-16
m.G0=w
*_u16(a,uint32(w)+14)=uint16(Z)
ae=l-v
if k<ae{goto u
}
af=ae
v:ag=0
if ag<=k{goto w
}
x=ag
x:if x<=0{o=ad
goto d
}
ah=x<<1
n=u+v<<1
y:a0=int32(*_u16(a,uint32(n)))
if Z==a0{goto z
}
ai=2
aj=ah-ai
if aj!=0{ah=aj
n=n+ai
goto y
}
o=ad
d:m.G0=w+16
if o!=0{goto A
}
ak= -1
B:if 0<=ak{goto C
}
an=int32(*_u16(a,uint32(b)+364))
A=base.I32_extend16_s(an)
ao= *_i32(a,uint32(l6))
if an&17!=0{B=j
goto e
}
if A&2!=0{goto D
}
bd= *_i32(a,uint32(b)+376)
B=bd
e:be= *_i32(a,uint32(b)+368)
if A<0{goto E
}
ap=A>>5
F:bf= *_i32(a,uint32(ao))
bg= *_i32(a,uint32(bf)+20)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32)int32)(m,ao,B,ap)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l6)+4)
bk= *_i32(a,uint32(b)+368)
aq=int32(*_i16(a,uint32(b)+364))
if aq<0{goto G
}
ar=aq>>5
H: *_i32(a,uint32(l6)+4)=bj+ar
I:bl=Fn35521(m,b+360)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
j:aO=Fn35560(m,b+360,f,c,h-c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
T= *_i32(a,uint32(l0)+188)
U= *_i32(a,uint32(T+H)+12)
if d<U{goto J
}
s=d
K:V=T+s<<4
aQ= *_i32(a,uint32(V)+4)
aR=int32(*_u16(a,uint32(V)+8))
W=aQ+aR
Fn34489(m,f,h,W,b+360)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
X=s
Y=W
goto k
i:az=Fn35560(m,b+360,f,c,h-c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if I!=4{goto f
}
aB=int32(*_u8(a,uint32(l2)+184))
if aB!=0{goto L
}
N= *_i32(a,uint32(l0)+236)
if N==0{goto M
}
O=N
N:P=b+360
r=Fn32064(m,O,l2+8,P,l7)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Q=0
aI= *_i32(a,uint32(r)+8)
R=int32(*_i16(a,uint32(r)+4))
if R<Q{goto O
}
S=R>>5
P:aJ=Fn35560(m,P,r,Q,S)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f:aL= *_i32(a,uint32(g)+4)
aM=int32(*_u16(a,uint32(g)+8))
aN= *_i32(a,uint32(l0)+188)
p=d
c=aL+aM
q=aN
goto c
L:J=0
aC= *_i32(a,uint32(l2)+128)
K=int32(*_i16(a,uint32(l2)+124))
if K<J{goto Q
}
L=K>>5
R:aD=Fn35560(m,b+360,l2+F,J,L)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto f
Q:L=aC
goto R
M:i=Fn32781(m,E,l7)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+236)=i
aG= *_i32(a,uint32(l7))
if 0<aG{goto l
}
O=i
goto N
O:S=aI
goto P
J:s=U
goto K
m:k=aW
goto n
o:u=b+366
goto p
q:l=aY
goto r
s:v=j
goto t
u:af=k
goto v
w:x=af
goto x
z:o=n
goto d
A:ak=(o-u)>>1
goto B
C:a1=2
*_u16(a,uint32(b)+300)=uint16(a1)
*_i32(a,uint32(b)+296)=26254004
a2=Fn32311(m,b+12,b+296,E,l7)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+128)
if a4!=1{goto S
}
T:a5= *_i32(a,uint32(b)+12)
a6= *_i32(a,uint32(a5)+44)
m.T0[a6].(func(*base.Module,int32,int32,int32,int32))(m,b+12,b+360,b+424,l7)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
z=0
Fn32333(m,b+12,z,z,l3,l4,l5,l6,z,l7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn32313(m,b+12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn35521(m,b+296)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto I
S:e=b+124
y=0
*_i32(a,uint32(e)+92)=y
*_i32(a,uint32(e)+80)=y
*_i32(a,uint32(e)+95)=y
al=int32(*_u16(a,uint32(e)+12))
if al&1!=0{goto U
}
am=al&30
V: *_u16(a,uint32(e)+12)=uint16(am)
*_i32(a,uint32(b)+128)=1
goto T
U:am=2
goto V
D:B=b+366
goto e
E:ap=be
goto F
G:ar=bk
goto H
}
func Fn33166(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,dn,b,do,br,dp,dq,bs,q,t,dr,ds,dt,du,dv,dw int32
var dx,dy,bt,dz,l,dA,dB,dC,dD,bu,bv,bw,N,c,ar,as int32
var f,dE,dF,at,dG,g,bx,by,dH,z,au,av,O,aw,P,ax int32
var ay,Q,dI,bz,bA,az,bB,n,r,A,w,bC,dJ,aA,dK,bD int32
var R,dL,dM,bE,bF,dN,aB,S,T,dO,dP,U,dQ,o,bG,dR int32
var aC,dS,dT,aD,bH,bI,dU,bJ,dV,j,dW,bK,bL,bM,aE,dX int32
var dY,bN,u,dZ,e,bO,bP,d0,V,aF,bQ,bR,bS,d1,W,aG int32
var aH,bT,bU,bV,d2,bW,d3,aI,d4,bX,aJ,bY,aK,d5,d6,bZ int32
var b0,b1,d7,X,aL,aM,b2,d8,aN,d9,b3,b4,h,ea,eb,b5 int32
var ec,Y,ed,b6,Z,aO,ee,ef,B,s,b7,eg,b8,eh,ei,aP int32
var b9,C,ca,y,aQ,aa,ej,cb,ek,cc,el,em,cd,aR,ce,aS int32
var aT,cf,en,cg,ab,ch,aU,eo,ep,ci,aV,ac,eq,aW,cj,er int32
var D,aX,ck,cl,ad,cm,es,cn,co,aY,aZ,cp,et,cq,eu,ev int32
var a0,ae,a1,cr,cs,af,ag,E,ct,cu,ew,ah,cv,ex,ey,cw int32
var ez,a2,cx,cy,cz,a3,eA,eB,cA,eC,cB,eD,F,eE,eF,eG int32
var eH,eI,cC,v,a4,cD,ai,cE,a5,G,eJ,cF,aj,cG,cH,a6 int32
var eK,ak,al,cI,H,eL,cJ,cK,eM,eN,eO,cL,eP,eQ,eR,eS int32
var eT,cM,eU,cN,cO,eV,am,a7,cP,cQ,eW,I,k,cR,cS,cT int32
var eX,an,a8,a9,cU,cV,ba,cW,cX,cY,bb,cZ,eY,eZ,e0,e1 int32
var bc,e2,c0,e3,c1,c2,e4,x,c3,c4,e5,e6,e7,e8,c5,bd int32
var be,bf,c6,c7,c8,bg,c9,bh,e9,bi,bj,da,db,dc,bk,dd int32
var de,i,fa,ao,J,ap,df,fb,fc,dg,dh,di,fd,dj,fe,K int32
var dk,ff,bl,L,fg,fh,fi,fj,fk,dl,fl,fm,fn,fo,fp,bm int32
var bn,bo,fq,dm,aq,bp,fr,fs,ft,fu,d int32
var bq,fv,fw,fx int64
_,_,_,_=eH,eK,eN,eQ
p=0
dn=m.G0
b=dn-784
m.G0=b
do= *_i32(a,uint32(l4))
if p<do{d=b
goto a
}
if l0!=0{goto O
}
if l1==0{goto n
}
bw=l1
N=l2
P:if uint32(N)<=7{goto n
}
c=bw
ar=N
as=base.B2i32(0<=N)
Q:f= *_i32(a,uint32(c))
if 2<=f{goto R
}
S: *_i32(a,uint32(l4))=3
d=b
a:m.G0=d+784
return
T:c=bv
ar=l2
as=0
goto Q
n: *_i32(a,uint32(l4))=1
d=b
goto a
O:if 23<uint32(l2){goto U
}
br=0
V:if br==0{goto W
}
dp=int32(*_u8(a,uint32(l1)+2))
if dp!=218{goto o
}
dq=int32(*_u8(a,uint32(l1)+3))
if dq!=39{goto o
}
bs=l3+124
q=l1+4
t=0
dr=int32(*_u16(a,uint32(q)))
if uint32(dr)<20{l=t
goto c
}
ds=int32(*_u8(a,uint32(q)+4))
if ds!=0{l=t
goto c
}
dt=int32(*_u8(a,uint32(q)+5))
if dt!=0{l=t
goto c
}
du=int32(*_u8(a,uint32(q)+8))
if du!=85{l=t
goto c
}
dv=int32(*_u8(a,uint32(q)+9))
if dv!=67{l=t
goto c
}
dw=int32(*_u8(a,uint32(q)+10))
if dw!=111{l=t
goto c
}
dx=int32(*_u8(a,uint32(q)+11))
if dx!=108{l=t
goto c
}
dy=int32(*_u8(a,uint32(q)+12))
if dy!=5{l=t
goto c
}
bt=1
if bs==0{l=bt
goto c
}
dz= *_i32(a,uint32(q)+16)
*_i32(a,uint32(bs))=dz
l=bt
c:if l!=0{goto X
}
o: *_i32(a,uint32(l4))=3
d=b
goto a
U:br=l1
goto V
W: *_i32(a,uint32(l4))=1
d=b
goto a
X:dA=int32(*_u8(a,uint32(l0)+125))
dB=int32(*_u8(a,uint32(l0)+126))
dC=int32(*_u8(a,uint32(l3)+125))
dD=int32(*_u8(a,uint32(l3)+126))
if dA<<4|int32(uint32(dB)>>6)!=dC<<4|int32(uint32(dD)>>6){goto Y
}
bu=int32(*_u16(a,uint32(l1)))
bv=l1+bu
if l2<0{goto T
}
bw=bv
N=l2-bu
goto P
Y: *_i32(a,uint32(l4))=28
d=b
goto a
Z:if 20<=uint32(f){goto aa
}
if uint32(f)<6{at=0
goto p
}
dF= *_i32(a,uint32(c+f<<2-4))
at=dF
p:if base.B2i32(ar<at)&as!=0{goto ab
}
if l0!=0{goto ac
}
g=p
ad:bx= -1
if uint32(f)<6{goto ae
}
by= *_i32(a,uint32(c)+20)
if f==6{z=by
au=bx
av=p
goto q
}
dH= *_i32(a,uint32(c)+24)
z=by
au=dH
av=1
q:O=0
aw=au-z
if aw<4{n=O
r=O
A=p
w=O
goto r
}
if g==0{goto af
}
P=int32(uint32(aw)>>2)
ax=z+c
ay=z+aw&-4+c-4
Q=O
ag:dI= *_i32(a,uint32(ay))
if uint32(dI)<65536{goto ah
}
bz=Q+1
if P!=bz{ay=ay-4
Q=bz
goto ag
}
az=P
ai:bB=P-az
n=az
r=bB
A=ax
w=ax+bB<<2
r:bC= -1
if av!=0{goto aj
}
aA=bC
ak:if 8<=f{goto al
}
bD= -1
am:if 256<=bD-aA{goto an
}
R=0
ao:if g==0{goto s
}
dL= *_i32(a,uint32(g)+28)
dM=int32(*_u8(a,uint32(c)+7))
if dL==dM<<24{goto s
}
*_i32(a,uint32(l4))=3
d=b
goto a
R:if as&base.B2i32(ar<f<<2)==0{goto Z
}
goto S
aa:dE= *_i32(a,uint32(c)+76)
at=dE
goto p
ab: *_i32(a,uint32(l4))=3
d=b
goto a
ac:dG= *_i32(a,uint32(l0)+16)
g=dG
goto ad
ae:z= -1
au=bx
av=p
goto q
af: *_i32(a,uint32(l4))=3
d=b
goto a
ah:if Q!=0{az=Q
goto ai
}
bA=0
n=bA
r=P
A=ax
w=bA
goto r
aj:dJ= *_i32(a,uint32(c)+24)
aA=dJ
goto ak
al:dK= *_i32(a,uint32(c)+28)
bD=dK
goto am
an:if r!=0{R=aA+c
goto ao
}
*_i32(a,uint32(l4))=3
d=b
goto a
s:bE= -1
if f<8{aB=bE
S=bC
goto t
}
bF= *_i32(a,uint32(c)+28)
if f==8{aB=bE
S=bF
goto t
}
dN= *_i32(a,uint32(c)+32)
aB=dN
S=bF
t:T=aB-S
if 8<=T{goto ap
}
if g==0{goto aq
}
*_i32(a,uint32(l3)+16)=g
e=0
ar:bO= -1
if f<10{goto as
}
bP= *_i32(a,uint32(c)+36)
if f==10{V=bP
aF=bO
goto u
}
d0= *_i32(a,uint32(c)+40)
V=bP
aF=d0
u:bQ=aF-V
if 8<=bQ{goto at
}
au:bR= -1
if f<12{goto av
}
bS= *_i32(a,uint32(c)+44)
if f==12{W=bS
aG=bR
aH=p
goto v
}
d1= *_i32(a,uint32(c)+48)
W=bS
aG=d1
aH=1
v:bT=aG-W
if 4<=bT{goto aw
}
ax:if f<5{goto w
}
bU= *_i32(a,uint32(c)+16)
if bU<0{goto w
}
if e!=0{goto ay
}
az: *_i32(a,uint32(l4))=3
d=b
goto a
aA: *_i32(a,uint32(l4))=3
d=b
goto a
aq: *_i32(a,uint32(l4))=3
d=b
goto a
ap:dO=Fn33158(m,l3,l4)
a=m.M
dP=m.ExcPending
if dP!=0{goto b
}
if dO==0{d=b
goto a
}
U= *_i32(a,uint32(l3)+128)
*_i32(a,uint32(U)+16)=g
dQ=int32(*_u8(a,uint32(c)+7))
*_i32(a,uint32(U)+28)=dQ<<24
o=c+S
bG=0
dR= *_i32(a,uint32(l4))
if dR<=bG{goto aB
}
bN=bG
aC:u=bN
e: *_i32(a,uint32(U))=u
*_i32(a,uint32(l3)+144)=u
dZ= *_i32(a,uint32(l4))
if dZ<=0{e=U
goto ar
}
d=b
goto a
b:return
aB:aC=0
if base.B2i32(o&3==aC)&base.B2i32(aC<T)==aC{goto aD
}
if uint32(T)<=15{goto aE
}
dS= *_i32(a,uint32(o))
if dS!=1416784178{goto aF
}
dT=int32(*_u16(a,uint32(o)+4))
if dT&15!=1{goto aG
}
aD=int32(*_u16(a,uint32(o)+6))
bH=int32(*_u16(a,uint32(o)+8))
bI=aD<<1+bH<<4+16
if uint32(T)<uint32(bI){goto aH
}
dU=int32(*_u16(a,uint32(o)+14))
bJ=int32(*_u16(a,uint32(o)+12))
dV=int32(*_u16(a,uint32(o)+10))
j=Fn34278(m,56)
a=m.M
dW=m.ExcPending
if dW!=0{goto b
}
if j==0{goto aI
}
*_i64(a,uint32(j)+48)=0
bK=2
bL=bH<<(uint(bK)%32)
*_i32(a,uint32(j)+36)=bL-4
*_i32(a,uint32(j)+32)=dU<<11
*_u16(a,uint32(j)+22)=uint16(bJ)
*_u16(a,uint32(j)+20)=uint16(dV)
*_i32(a,uint32(j)+16)=bL
*_i32(a,uint32(j)+12)=aD
*_i32(a,uint32(j)+44)=bI
*_i32(a,uint32(j)+40)=o
bM=o+16
*_i32(a,uint32(j))=bM
aE=bM+aD<<1
dX= *_i32(a,uint32(aE+bJ<<(uint(bK)%32)))
dY= *_i32(a,uint32(aE)+512)
*_i32(a,uint32(j)+28)=dY
*_i32(a,uint32(j)+24)=dX
*_i32(a,uint32(j)+8)=aE
*_i32(a,uint32(j)+4)=0
bN=j
goto aC
aD: *_i32(a,uint32(l4))=1
u=0
goto e
aE: *_i32(a,uint32(l4))=3
u=0
goto e
aF: *_i32(a,uint32(l4))=3
u=0
goto e
aG: *_i32(a,uint32(l4))=3
u=0
goto e
aH: *_i32(a,uint32(l4))=3
u=0
goto e
aI: *_i32(a,uint32(l4))=7
u=0
goto e
as:V= -1
aF=bO
goto u
at:if e!=0{*_i32(a,uint32(e)+36)=int32(uint32(bQ)>>3)
*_i32(a,uint32(e)+8)=c+V
goto au
}
*_i32(a,uint32(l4))=3
d=b
goto a
av:W= -1
aG=bR
aH=p
goto v
aw:if e!=0{*_i32(a,uint32(e)+32)=int32(uint32(bT)>>2)
*_i32(a,uint32(e)+4)=c+W
goto ax
}
*_i32(a,uint32(l4))=3
d=b
goto a
x:if aH!=0{goto aJ
}
aI= -1
aK:if 14<=f{goto aL
}
bX= -1
aM:aJ=bX-aI
if aJ<4{goto y
}
if 19<uint32(aJ){goto aN
}
bY=0
aO:if bY==0{goto aP
}
*_i32(a,uint32(e)+80)=int32(uint32(aJ)>>2)
aK=c+aI
*_i32(a,uint32(e)+76)=aK
d5= *_i32(a,uint32(aK)+12)
if d5!=83887360{goto aQ
}
d6= *_i32(a,uint32(aK)+16)
if 1157627903<uint32(d6){goto y
}
*_i32(a,uint32(l4))=3
d=b
goto a
z: *_i32(a,uint32(e)+20)=bW
goto x
aR:bW=bV+bU<<2
goto z
w:if e==0{goto x
}
if g!=0{goto aS
}
*_i32(a,uint32(l4))=3
d=b
goto a
ay:bV= *_i32(a,uint32(e)+4)
if bV!=0{goto aR
}
goto az
aS:d2= *_i32(a,uint32(g)+20)
bW=d2
goto z
aJ:d3= *_i32(a,uint32(c)+48)
aI=d3
goto aK
y:bZ= -1
b0=0
if f<14{goto aT
}
b1= *_i32(a,uint32(c)+52)
if f==14{X=b1
aL=bZ
aM=b0
goto A
}
d7= *_i32(a,uint32(c)+56)
X=b1
aL=d7
aM=1
A:b2=aL-X
if 2<=b2{goto aU
}
aV:if aM!=0{goto aW
}
aN= -1
aX:if 16<=f{goto aY
}
b3= -1
aZ:b4=b3-aN
if 2<=b4{goto a0
}
if e==0{I=p
k=b
goto h
}
if g==0{goto aA
}
eT= *_i32(a,uint32(g)+48)
*_i32(a,uint32(e)+48)=eT
a1:cM=base.B2i32(g!=0)
*_i64(a,uint32(e)+52)=0
eU=int32(*_u8(a,uint32(c)+6))
if eU<<16!=131072{I=cM
k=b
goto h
}
cN= -1
if f<16{goto a2
}
cO= *_i32(a,uint32(c)+60)
if f==16{am=cO
a7=cN
goto B
}
eV= *_i32(a,uint32(c)+64)
am=cO
a7=eV
B:cP=a7-am
if 2<=cP{goto a3
}
if g==0{goto a4
}
fv= *_i64(a,uint32(g)+52)
*_i64(a,uint32(e)+52)=fv
I=1
k=b
h:cR= -1
cS=0
if f<17{goto a5
}
cT= *_i32(a,uint32(c)+64)
if f==17{an=cT
a8=cR
a9=cS
goto C
}
eX= *_i32(a,uint32(c)+68)
an=cT
a8=eX
a9=1
C:cU=a8-an
if 2<=cU{goto a6
}
if I==0{goto D
}
fw= *_i64(a,uint32(g)+60)
*_i64(a,uint32(e)+60)=fw
fx= *_i64(a,uint32(g)+68)
*_i64(a,uint32(e)+68)=fx
D:if a9!=0{goto a7
}
bc= -1
a8:if 19<=f{goto a9
}
c0= -1
ba:if 256<=c0-bc{goto bb
}
if e==0{goto E
}
if g!=0{goto bc
}
*_i32(a,uint32(l4))=3
d=k
goto a
aL:d4= *_i32(a,uint32(c)+52)
bX=d4
goto aM
aN:bY=e
goto aO
aP: *_i32(a,uint32(l4))=3
d=b
goto a
aQ: *_i32(a,uint32(l4))=3
d=b
goto a
aT:X= -1
aL=bZ
aM=b0
goto A
aU:if e!=0{*_i32(a,uint32(e)+40)=int32(uint32(b2)>>1)
*_i32(a,uint32(e)+12)=c+X
goto aV
}
*_i32(a,uint32(l4))=3
d=b
goto a
aW:d8= *_i32(a,uint32(c)+56)
aN=d8
goto aX
aY:d9= *_i32(a,uint32(c)+60)
b3=d9
goto aZ
a0:if e==0{goto bd
}
if g==0{goto be
}
eb= *_i32(a,uint32(g)+48)
b5=Fn35419(m,eb)
a=m.M
ec=m.ExcPending
if ec!=0{goto b
}
*_i32(a,uint32(l3)+148)=b5
if b5!=0{goto F
}
*_i32(a,uint32(l4))=7
d=b
goto a
bd: *_i32(a,uint32(l4))=3
d=b
goto a
F:D=c+aN
aX=int32(uint32(b4)>>1)
ck=0
if b==ck{aZ=ck
goto G
}
if D==0{goto i
}
if aX==0{goto i
}
cl=int32(*_i16(a,uint32(D)))
ad=cl&65535
if cl<0{goto bf
}
if uint32(aX)<=uint32(ad){goto i
}
*_i32(a,uint32(b)+4)=ad
cn=ad
co=D+2
bg: *_i32(a,uint32(b))=co
*_i32(a,uint32(b)+8)=cn
aZ=1
G:if aZ==0{goto bh
}
if b!=0{goto bi
}
a0=0
bj:if 0<a0{goto bk
}
bl:v=65536
a4=55296
bm:cD= *_i32(a,uint32(l3)+148)
ai= *_i32(a,uint32(cD)+8)
cE= *_i32(a,uint32(ai))
if cE<=v{goto bn
}
cJ=cE
bo:cK=base.B2i32(v+1023<cJ)
bp:if cK==0{goto bq
}
br:cL=a4+1
if cL!=56320{v=v+1024
a4=cL
goto bm
}
eP= *_i32(a,uint32(l3)+148)
eQ=Fn35455(m,eP)
a=m.M
eR=m.ExcPending
if eR!=0{goto b
}
eS= *_i32(a,uint32(l3)+148)
*_i32(a,uint32(e)+48)=eS
goto a1
bs:Y=0
bq=0
*_i64(a,uint32(h)+24)=bq
*_i64(a,uint32(h)+12)=4294967321
*_i64(a,uint32(h)+32)=bq
*_i64(a,uint32(h)+40)=bq
*_i32(a,uint32(h)+48)=Y
*_u8(a,uint32(h)+20)=uint8(Y)
*_i32(a,uint32(h)+8)=h+52
*_i32(a,uint32(h)+4)=26253776
*_i32(a,uint32(h))=26253720
ed= *_i32(a,uint32(l4))
if Y<ed{goto bt
}
Z=int32(*(*int16)(unsafe.Add(a,_consts[78])))
aO=0
ee=base.B2i32(aO<=Z)
if ee==aO{goto bu
}
B=Z
bv:s=B&65535
b7=Z&32767-s
eg=base.I32_div_s(b7,int32(2))
b8=eg+s
eh=Fn35405(m,h,b8+1)
a=m.M
ei=m.ExcPending
if ei!=0{goto b
}
if eh!=0{goto bw
}
H: *_i32(a,uint32(l3)+148)=h
er= *_i32(a,uint32(l4))
if 0<er{d=b
goto a
}
goto F
be:h=Fn34278(m,152)
a=m.M
ea=m.ExcPending
if ea!=0{goto b
}
if h!=0{goto bs
}
*_i32(a,uint32(l4))=7
*_i32(a,uint32(l3)+148)=0
d=b
goto a
bt:b6=1
*_u8(a,uint32(h)+20)=uint8(b6)
*_i32(a,uint32(h)+16)=b6
*_i32(a,uint32(h)+52)=1114112
goto H
bu:ef=int32(*(*uint16)(unsafe.Add(a,_consts[79])))
B=ef
goto bv
bw:if aO<=Z{goto bx
}
aP=2
by:b9=aP<<1+25875312
C= *_i32(a,uint32(h)+8)
if B&65535==0{goto I
}
ca=s&3
if 4<=uint32(B&65535){goto bz
}
aR=Y
bA:ce=1
aS=aP<<(uint(ce)%32)+aR<<(uint(ce)%32)+25875312
aT=C+aR<<2
cf=ca
bB:en=int32(*_u16(a,uint32(aS)))
*_i32(a,uint32(aT))=en
cg=cf-1
if cg!=0{aS=aS+2
aT=aT+4
cf=cg
goto bB
}
I:if 2<=b7{goto bC
}
if B&65535!=0{ac=s
goto J
}
aW=0
bD: *_i32(a,uint32(C+aW<<2))=1114112
cj=aW+1
bE: *_i32(a,uint32(h)+16)=cj
goto H
bx:aP=1
goto by
bz:y=C
aQ=p
bF:aa=b9+aQ
ej=int32(*_u16(a,uint32(aa)))
*_i32(a,uint32(y))=ej
cb=4
ek=int32(*_u16(a,uint32(aa+2)))
*_i32(a,uint32(y+cb))=ek
cc=8
el=int32(*_u16(a,uint32(aa+cb)))
*_i32(a,uint32(y+cc))=el
em=int32(*_u16(a,uint32(aa+6)))
*_i32(a,uint32(y+12))=em
cd=aQ+cc
if s<<1&131064!=cd{y=y+16
aQ=cd
goto bF
}
if ca==0{goto I
}
aR=s&65532
goto bA
J:eq= *_i32(a,uint32(C+ac<<2-4))
if eq==1114112{cj=ac
goto bE
}
aW=ac
goto bD
bC:ab=b9+s<<1
ch=s
aU=C+s<<2
bG:eo=int32(*_u16(a,uint32(ab+2)))
ep=int32(*_u16(a,uint32(ab)))
*_i32(a,uint32(aU))=eo|ep<<16
ci=4
aV=ch+1
if aV<b8{ab=ab+ci
ch=aV
aU=aU+ci
goto bG
}
ac=aV
goto J
i:aY=0
*_i32(a,uint32(b)+4)=aY
*_i32(a,uint32(b)+8)=aY
aZ=aY
goto G
bf:cm=ad&32767
if uint32(aX)<uint32(cm+2){goto i
}
es=int32(*_u16(a,uint32(D)+2))
*_i32(a,uint32(b)+4)=es
cn=cm
co=D+4
goto bg
bh: *_i32(a,uint32(l4))=3
d=b
goto a
bi:cp= *_i32(a,uint32(b)+4)
et= *_i32(a,uint32(b)+8)
cq=2
eu=base.I32_div_s(et-cp,cq)
ev=base.I32_div_s(cp+eu+1,cq)
a0=ev
goto bj
bk:ae=0
bH:a1=b+780
cr=b+776
if b==0{goto f
}
if ae<0{goto f
}
if a1==0{goto f
}
if cr==0{goto f
}
cs= *_i32(a,uint32(b)+8)
af= *_i32(a,uint32(b))
ag=ae<<1
E= *_i32(a,uint32(b)+4)
if ag<E{goto bI
}
a2=(ag-E)<<1
cx=cs-E
if cx<=a2{goto f
}
cy=1
cz=af+E<<(uint(cy)%32)
a3=cz+a2<<(uint(cy)%32)
eA=int32(*_u16(a,uint32(a3)))
eB=int32(*_u16(a,uint32(a3)+2))
*_i32(a,uint32(a1))=eA<<16|eB
cA=a2+2
if cx<=cA{F=1114111
goto j
}
eC=int32(*_u16(a,uint32(a3)+6))
cB=1
eD=int32(*_u16(a,uint32(cz+cA<<(uint(cB)%32))))
F=eC|eD<<16-cB
j: *_i32(a,uint32(cr))=F
f:eE= *_i32(a,uint32(l3)+148)
eF= *_i32(a,uint32(b)+780)
eG= *_i32(a,uint32(b)+776)
eH=Fn35404(m,eE,eF,eG)
a=m.M
eI=m.ExcPending
if eI!=0{goto b
}
cC=ae+1
if a0!=cC{ae=cC
goto bH
}
goto bl
bI:ct=1
cu=af+ag<<(uint(ct)%32)
ew=int32(*_u16(a,uint32(cu)))
*_i32(a,uint32(a1))=ew
ah=ag|ct
if uint32(ah)<uint32(E){goto bJ
}
if cs<=ah{F=1114111
goto j
}
ey=int32(*_u16(a,uint32(cu)+4))
cw=1
ez=int32(*_u16(a,uint32(af+ah<<(uint(cw)%32))))
F=ey|ez<<16-cw
goto j
bJ:cv=1
ex=int32(*_u16(a,uint32(af+ah<<(uint(cv)%32))))
F=ex-cv
goto j
bn:a5= *_i32(a,uint32(cD)+16)
G=a5-1
if a5<2{H=G
goto k
}
eJ= *_i32(a,uint32(ai+a5<<2-8))
if eJ<=v{H=G
goto k
}
cF=int32(uint32(G)>>1)
if cF==0{H=G
goto k
}
aj=cF
cG=0
cH=G
bK:a6= *_i32(a,uint32(ai+aj<<2))
eK=base.B2i32(v<a6)
if v<a6{goto bL
}
ak=aj
bM:if v<a6{goto bN
}
al=cH
bO:cI=int32(uint32(ak+al)>>1)
if ak!=cI{aj=cI
cG=ak
cH=al
goto bK
}
H=al
k:if H&1!=0{cK=0
goto bp
}
eL= *_i32(a,uint32(ai+H<<2))
cJ=eL
goto bo
bL:ak=cG
goto bM
bN:al=aj
goto bO
bq:eM= *_i32(a,uint32(l3)+148)
eN=Fn35407(m,eM,a4)
a=m.M
eO=m.ExcPending
if eO!=0{goto b
}
goto br
a2:am= -1
a7=cN
goto B
a3: *_i32(a,uint32(e)+56)=int32(uint32(cP)>>1)
cQ=c+am
*_i32(a,uint32(e)+52)=cQ
eW=int32(*_u8(a,uint32(cQ)+1))
if eW<<8==512{I=cM
k=b
goto h
}
*_i32(a,uint32(l4))=3
d=b
goto a
a4:I=0
k=b
goto h
a5:an= -1
a8=cR
a9=cS
goto C
a6:if e==0{goto bP
}
cV=c+an
ba=int32(*_u16(a,uint32(cV)))
*_i32(a,uint32(e)+60)=ba
cW=int32(uint32(cU)>>1)-ba
cX=cW-17
*_i32(a,uint32(e)+72)=cX
if uint32(cW-274)<=4294967041{goto bQ
}
cY=cV+2
*_i32(a,uint32(e)+64)=cY
bb=cY+ba<<1
cZ=bb+32
*_i32(a,uint32(e)+68)=cZ
eY=int32(*_u16(a,uint32(bb)+32))
if eY!=0{goto K
}
eZ=int32(*_u16(a,uint32(bb)+34))
if eZ!=768{goto K
}
e0=int32(*_u16(a,uint32(cZ+cX<<1-2)))
if e0==65280{goto D
}
K: *_i32(a,uint32(l4))=3
d=k
goto a
bP: *_i32(a,uint32(l4))=3
d=k
goto a
bQ: *_i32(a,uint32(l4))=3
d=k
goto a
a7:e1= *_i32(a,uint32(c)+68)
bc=e1
goto a8
E:c2= *_i32(a,uint32(c)+4)
e4= *_i32(a,uint32(l3)+16)
x= *_i32(a,uint32(l3)+20)
c3=Fn33162(m,e4,x,k)
a=m.M
c4=c2&65535
e5= *_i32(a,uint32(x)+16)
if c4!=e5{goto g
}
e6= *_i32(a,uint32(x)+20)
if e6==0{goto g
}
e7= *_i32(a,uint32(x)+44)
if r!=e7{goto g
}
if r!=0{goto bR
}
bS:e9= *_i32(a,uint32(x)+52)
if c3!=e9{goto g
}
if c3<0{d=k
goto a
}
bi=k
bj=x+56
da=768
bT:db=int32(*_u8(a,uint32(bi)))
dc=int32(*_u8(a,uint32(bj)))
if db==dc{goto bU
}
de=db-dc
bV:if de==0{d=k
goto a
}
g:i=Fn33168(m,l3+20)
a=m.M
fa=m.ExcPending
if fa!=0{goto b
}
if i==0{goto bW
}
*_i32(a,uint32(i)+16)=c4
ao= *_i32(a,uint32(l3)+16)
J=int32(uint32(c2)>>4)&7|4096
ap=0
if J<ap{K=ap
goto l
}
df= *_i32(a,uint32(ao)+60)
if J<df{goto bX
}
if J&2147483640!=4096{K=ap
goto l
}
fc= *_i32(a,uint32(ao)+64)
dg=1
dh=fc+df<<(uint(dg)%32)+J<<(uint(dg)%32)+ -8192
bY:di=int32(*_u16(a,uint32(dh)))
if di==0{K=ap
goto l
}
fd= *_i32(a,uint32(ao)+68)
dj=1
fe=int32(*_u16(a,uint32(fd+di<<(uint(dj)%32))+2))
K=fe<<16-dj
l: *_i32(a,uint32(i)+20)=K
if K==0{goto bZ
}
if r!=0{goto b0
}
b1:ft= *_i32(a,uint32(l3)+16)
fu=Fn33162(m,ft,i,i+56)
a=m.M
*_i32(a,uint32(i)+52)=fu
d=k
goto a
L: *_i32(a,uint32(e)+44)=c1
goto E
b2:c1=c+bc
goto L
a9:e2= *_i32(a,uint32(c)+72)
c0=e2
goto ba
bb:if e!=0{goto b2
}
*_i32(a,uint32(l4))=3
d=k
goto a
bc:e3= *_i32(a,uint32(g)+44)
c1=e3
goto L
bR:e8= *_i32(a,uint32(x)+40)
c5=r<<2
bd=0
if c5==bd{bh=bd
goto M
}
be=A
bf=e8
c6=c5
b3:c7=int32(*_u8(a,uint32(be)))
c8=int32(*_u8(a,uint32(bf)))
if c7==c8{goto b4
}
bh=c7-c8
M:if bh!=0{goto g
}
goto bS
b4:bg=1
c9=c6-bg
if c9!=0{be=be+bg
bf=bf+bg
c6=c9
goto b3
}
bh=bd
goto M
bU:bk=1
dd=da-bk
if dd!=0{bi=bi+bk
bj=bj+bk
da=dd
goto bT
}
de=0
goto bV
bW: *_i32(a,uint32(l4))=7
d=k
goto a
bX:fb= *_i32(a,uint32(ao)+64)
dh=fb+J<<1
goto bY
bZ: *_i32(a,uint32(l4))=3
d=k
goto a
b0:dk=0
ff= *_i32(a,uint32(l4))
if ff<=dk{goto b5
}
m:goto b1
d:Fn33148(m,i,g,A,r,l4)
a=m.M
fs=m.ExcPending
if fs!=0{goto b
}
goto m
b5:if R==0{goto d
}
if n==0{goto b6
}
if n<2{goto d
}
fl=int32(*_u16(a,uint32(w)))
if fl!=0{goto d
}
fm=int32(*_u16(a,uint32(w+n<<2-4)))
if fm==0{goto d
}
b7:fn= *_i32(a,uint32(i)+48)
if fn!=0{goto b8
}
b9: *_i32(a,uint32(i)+44)=r
*_i32(a,uint32(i)+40)=A
*_i32(a,uint32(i)+24)=R
bm=0
if n<=bm{aq=bm
goto N
}
bn=w
bo=bm
ca:fq=int32(*_u8(a,uint32(bn)+2))
if fq!=0{aq=bo
goto N
}
dm=bo+1
if n!=dm{bn=bn+4
bo=dm
goto ca
}
cb: *_i32(a,uint32(i)+36)=0
*_i64(a,uint32(i)+28)=0
goto m
b6:bl=dk
cc:L=bl+R
fg=int32(*_u8(a,uint32(L+1)))
if fg==0{goto d
}
fh=int32(*_u8(a,uint32(L+2)))
if fh==0{goto d
}
fi=int32(*_u8(a,uint32(L+3)))
if fi==0{goto d
}
fj=int32(*_u8(a,uint32(L+4)))
if fj==0{goto d
}
fk=int32(*_u8(a,uint32(L+5)))
if fk==0{goto d
}
dl=bl+5
if dl!=255{bl=dl
goto cc
}
goto b7
b8:fo= *_i32(a,uint32(i)+40)
Fn34280(m,fo)
a=m.M
fp=m.ExcPending
if fp!=0{goto b
}
*_i32(a,uint32(i)+48)=0
goto b9
N:if aq==n{goto cb
}
bp=2
*_i32(a,uint32(i)+32)=w+aq<<(uint(bp)%32)
fr=int32(*_u16(a,uint32(w+n<<(uint(bp)%32)-bp)))
*_i32(a,uint32(i)+36)=n-aq
*_i32(a,uint32(i)+28)=fr<<16
goto m
}
func Fn36953(m*base.Module,l0 int32,l1 int32){a:=m.M
var ao,pc,A,iV,pd,pe,pf,iW,bd,iX,aw,ax,ay,be,iY,pg int32
var bf,bg,iZ,i0,ap,i1,ph,J,az,bh,aA,i2,aB,i3,i4,i5 int32
var i6,i7,i8,i9,ja,aC,aD,jb,jc,aE,jd,je,jf,jg,jh,ji int32
var jj,bi,jk,B,jl,jm,jn,jo,jp,jq,jr,js,jt,ju,jv,jw int32
var jx,jy,jz,jA,bj,C,jB,jC,jD,jE,jF,jG,jH,jI,jJ,jK int32
var jL,jM,jN,jO,jP,jQ,jR,aF,aG,bk,jS,aH,jT,jU,jV,jW int32
var jX,jY,jZ,bl,bm,pi,K,aI,bn,aJ,j0,aK,j1,j2,j3,j4 int32
var j5,j6,j7,j8,aL,aM,j9,ka,aN,kb,kc,kd,ke,kf,kg,kh int32
var bo,ki,D,kj,kk,kl,km,kn,ko,kp,kq,kr,ks,kt,ku,kv int32
var kw,kx,ky,bp,E,kz,kA,kB,kC,kD,kE,kF,kG,kH,kI,kJ int32
var kK,kL,kM,kN,kO,kP,aO,aP,bq,kQ,aQ,kR,kS,kT,kU,kV int32
var kW,kX,kY,kZ,pj,aq,br,ar,bs,bt,am,k0,aR,k1,bu,k2 int32
var aS,pk,k3,as,k4,N,at,bv,k5,aT,pl,aU,pm,pn,k6,po int32
var pp,k7,k8,k9,la,an,pq,aV,aW,lb,lc,aX,pr,L,ld,aY int32
var bw,aZ,le,a0,lf,lg,lh,li,lj,lk,ll,lm,a1,a2,ln,lo int32
var a3,lp,lq,lr,ls,lt,lu,lv,bx,lw,F,lx,ly,lz,lA,lB int32
var lC,lD,lE,lF,lG,lH,lI,lJ,lK,lL,lM,by,G,lN,lO,lP int32
var lQ,lR,lS,lT,lU,lV,lW,lX,lY,lZ,l2,l3,l4,l5,a4,a5 int32
var bz,l6,a6,l7,l8,l9,ma,mb,mc,md,a7,a8,me,mf,a9,mg int32
var mh,mi,mj,mk,ml,mm,bA,H,mn,mo,mp,mq,mr,ms,mt,mu int32
var mv,mw,mx,my,mz,mA,mB,mC,bB,I,mD,mE,mF,mG,mH,mI int32
var mJ,mK,mL,mM,mN,mO,mP,mQ,mR,mS,mT,ba,au,bb,mU,mV int32
var mW,mX,mY,mZ,m0,bC,m1,m2 int32
var ps,pt,pu,bD,m3,pv,pw,px,py,pz,pA,pB,pC,pD,pE,pF int64
var pG,pH,pI,pJ,pK,bE,m4,b,j,k,bF,pL,O,bG,m5,bH int64
var P,bI,bJ,Q,bK,bL,m6,bM,pM,bN,m7,bO,bP,bQ,bR,bS int64
var bT,bU,m8,bV,pN,bW,m9,bX,bY,bZ,b0,b1,b2,na,b3,pO int64
var b4,nb,b5,b6,b7,b8,b9,ca,cb,nc,cc,nd,cd,ce,cf,cg int64
var ch,ci,cj,ne,ck,nf,cl,cm,cn,co,cp,cq,ng,cr,nh,cs int64
var ct,cu,cv,cw,ni,cx,nj,cy,nk,c,l,n,cz,pP,R,cA int64
var nl,cB,S,cC,cD,T,cE,cF,nm,cG,pQ,cH,nn,cI,cJ,cK int64
var cL,cM,cN,cO,no,cP,pR,cQ,np,cR,cS,cT,cU,cV,cW,nq int64
var cX,pS,cY,nr,cZ,c0,c1,c2,c3,c4,c5,ns,c6,nt,c7,c8 int64
var c9,da,db,dc,dd,nu,de,nv,df,dg,dh,di,dj,dk,nw,dl int64
var nx,dm,dn,do,dp,dq,ny,dr,nz,pT,pU,pV,pW,pX,pY,pZ int64
var p0,p1,p2,p3,p4,p5,p6,p7,p8,p9,qa,qb,qc,qd,qe,qf int64
var qg,ds,nA,d,o,p,dt,qh,U,du,nB,dv,V,dw,dx,W int64
var dy,dz,nC,dA,qi,dB,nD,dC,dD,dE,dF,dG,dH,dI,nE,dJ int64
var qj,dK,nF,dL,dM,dN,dO,dP,dQ,nG,dR,qk,dS,nH,dT,dU int64
var dV,dW,dX,dY,dZ,nI,d0,nJ,d1,d2,d3,d4,d5,d6,d7,nK int64
var d8,nL,d9,ea,eb,ec,ed,ee,nM,ef,nN,eg,eh,ei,ej,ek int64
var nO,el,nP,em,nQ,e,q,r,en,ql,X,eo,nR,ep,Y,eq int64
var er,Z,es,et,nS,eu,qm,ev,nT,ew,ex,ey,ez,eA,eB,eC int64
var nU,eD,qn,eE,nV,eF,eG,eH,eI,eJ,eK,nW,eL,qo,eM,nX int64
var eN,eO,eP,eQ,eR,eS,eT,nY,eU,nZ,eV,eW,eX,eY,eZ,e0 int64
var e1,n0,e2,n1,e3,e4,e5,e6,e7,e8,n2,e9,n3,fa,fb,fc int64
var fd,fe,n4,ff,n5,qp,qq,qr,qs,qt,qu,qv,qw,n6,qx,fg int64
var n7,bc,av,n8,n9,qy,qz,qA,qB,qC,qD,qE,qF,qG,qH,qI int64
var qJ,qK,qL,qM,qN,qO,fh,oa,f,s,t,fi,qP,aa,fj,ob int64
var fk,ab,fl,fm,ac,fn,fo,oc,fp,qQ,fq,od,fr,fs,ft,fu int64
var fv,fw,fx,oe,fy,qR,fz,of,fA,fB,fC,fD,fE,fF,og,fG int64
var qS,fH,oh,fI,fJ,fK,fL,fM,fN,fO,oi,fP,oj,fQ,fR,fS int64
var fT,fU,fV,fW,ok,fX,ol,fY,fZ,f0,f1,f2,f3,om,f4,on int64
var f5,f6,f7,f8,f9,oo,ga,op,gb,oq,g,u,v,gc,qT,ad int64
var gd,or,ge,ae,gf,gg,af,gh,gi,os,gj,qU,gk,ot,gl,gm int64
var gn,gp,gq,gr,gs,ou,gt,qV,gu,ov,gv,gw,gx,gy,gz,gA int64
var ow,gB,qW,gC,ox,gD,gE,gF,gG,gH,gI,gJ,oy,gK,oz,gL int64
var gM,gN,gO,gP,gQ,gR,oA,gS,oB,gT,gU,gV,gW,gX,gY,oC int64
var gZ,oD,g0,g1,g2,g3,g4,oE,g5,oF,qX,qY,qZ,q0,q1,q2 int64
var q3,q4,q5,q6,q7,q8,q9,ra,rb,rc,g6,oG,h,w,x,g7 int64
var rd,ag,g8,oH,g9,ah,ha,hb,ai,hc,hd,oI,he,re,hf,oJ int64
var hg,hh,hi,hj,hk,hl,hm,oK,hn,rf,ho,oL,hp,hq,hr,hs int64
var ht,hu,oM,hv,rg,hw,oN,hx,hy,hz,hA,hB,hC,hD,oO,hE int64
var oP,hF,hG,hH,hI,hJ,hK,hL,oQ,hM,oR,hN,hO,hP,hQ,hR int64
var hS,oS,hT,oT,hU,hV,hW,hX,hY,oU,hZ,oV,h0,oW,i,y int64
var z,h1,rh,aj,h2,oX,h3,ak,h4,h5,al,h6,h7,oY,h8,ri int64
var h9,oZ,ia,ib,ic,id,ie,ig,ih,o0,ii,rj,ij,o1,ik,il int64
var im,in,io,ip,o2,iq,rk,ir,o3,is,it,iu,iv,iw,ix,iy int64
var o4,iz,o5,iA,iB,iC,iD,iE,iF,iG,o6,iH,o7,iI,iJ,iK int64
var iL,iM,iN,o8,iO,o9,iP,iQ,iR,iS,iT,pa,iU,pb,rl,rm int64
var rn,ro,rp,rq,rr,rs int64
ao=0
pc=m.G0
A=pc-4096
m.G0=A
if l0==ao{goto b
}
iV= *_i32(a,uint32(l0+36))
if iV!=2{goto f
}
iW= *_i32(a,uint32(l0+4))
bd=int32(*_u8(a,uint32(l1)+8))
iX= *_i32(a,uint32(l1))
if iX!=0{goto c
}
if 2<=uint32(bd&255){goto c
}
aw=bd
ax=iW
ay=0
g:be=0
base.MemoryFill(m,A+3072,be,int32(1024))
base.MemoryFill(m,A+2104,be,int32(968))
*_i64(a,uint32(A)+2048)=base.I64_extend_i32_u(ay)
*_i64(a,uint32(A)+2064)=base.I64_extend_i32_u(aw)&255
*_i64(a,uint32(A)+2088)=base.I64_extend_i32_u(iV)
ps=int64(*_u32(a,uint32(l1)+4))
*_i64(a,uint32(A)+2056)=ps
pt=int64(*_u32(a,uint32(l0+16)))
*_i64(a,uint32(A)+2072)=pt
pu=int64(*_u32(a,uint32(l0+8)))
*_i64(a,uint32(A)+2080)=pu
iY=l0+20
pg= *_i32(a,uint32(iY))
if pg==be{aq=ao
br=aw
ar=ay
bs=ax
bt=ao
goto d
}
bf=ax
bD=0
bg=ao
h:iZ=bg&127
if iZ==0{goto i
}
n6=bD
j:qx= *_i64(a,uint32(A+1024+iZ<<3))
*_i64(a,uint32(bf))=qx
kY=bg+1
kZ= *_i32(a,uint32(iY))
if uint32(kY)<uint32(kZ){bf=bf+8
bD=n6
bg=kY
goto h
}
aq=kZ
br=aw
ar=ay
bs=ax
bt=ao
d:am=br&255
k0=ar|am
if k0!=0{goto k
}
aR=2
l:if uint32(aq)<=uint32(aR){goto b
}
k1=l0+24
bu= *_i32(a,uint32(k1))
k2= *_i32(a,uint32(l1)+4)
aS=aR+bu*k2+aq*am
pk=base.I32_rem_u_s(aS,bu)
if pk!=0{goto m
}
k3=bu-1
n:fg=base.I64_extend_i32_u(k2)
as=aq
k4=k3+aS
N=aR
at=aS
bv=aS<<10
o:k5=1
aT= *_i32(a,uint32(k1))
pl=base.I32_rem_u_s(at,aT)
if pl==k5{goto p
}
aU=k4
q:if bt!=0{goto r
}
k6=bs+N<<3
s:n7= *_i64(a,uint32(k6))
*_i32(a,uint32(l1)+12)=N
po= *_i32(a,uint32(l0+28))
pp=base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(n7)>>32)),po)
if k0==0{goto t
}
bc=base.I64_extend_i32_u(pp)
u:if ar==0{goto v
}
if bc==fg{goto w
}
if N!=0{goto x
}
k8= -1
y:k9=k8-as
z:la=k9+aT
if am==3{an=la
av=0
goto a
}
an=la
av=base.I64_extend_i32_u(as*(am+1))
a:pq= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(pq+4))
aW=10
n8=n7&4294967295
n9=32
qy=base.I64_rem_u_s(av+base.I64_extend_i32_u(an-1)-int64(uint64(base.I64_extend_i32_u(an)*int64(uint64(n8*n8)>>(uint(n9)%64)))>>(uint(n9)%64)),base.I64_extend_i32_u(aT))
lb=aV+aT*base.I32_wrap_i64(bc)<<(uint(aW)%32)+base.I32_wrap_i64(qy)<<(uint(aW)%32)
lc=aV+aU<<(uint(aW)%32)
aX=aV+at<<(uint(aW)%32)
if ar!=0{goto A
}
base.MemoryCopy(m,A+3072,lb,int32(1024))
a7= -1024
B:a8=A+3072+a7
me=1024
mf=a8+me
q5= *_i64(a,uint32(mf))
a9=a7+lc
q6= *_i64(a,uint32(a9+me))
*_i64(a,uint32(mf))=q5^q6
mg=1032
mh=a8+mg
q7= *_i64(a,uint32(mh))
q8= *_i64(a,uint32(a9+mg))
*_i64(a,uint32(mh))=q7^q8
mi=1040
mj=a8+mi
q9= *_i64(a,uint32(mj))
ra= *_i64(a,uint32(a9+mi))
*_i64(a,uint32(mj))=q9^ra
mk=1048
ml=a8+mk
rb= *_i64(a,uint32(ml))
rc= *_i64(a,uint32(a9+mk))
*_i64(a,uint32(ml))=rb^rc
mm=a7+32
if mm!=0{a7=mm
goto B
}
base.MemoryCopy(m,A+2048,A+3072,int32(1024))
bA=0
C:H=A+3072+bA
mn=H+56
g6= *_i64(a,uint32(mn))
mo=H+24
oG= *_i64(a,uint32(mo))
h=1
w=8589934590
x=4294967295
g7=g6+oG+oG<<(uint(h)%64)&w*(g6&x)
mp=H+120
rd= *_i64(a,uint32(mp))
ag=32
g8=base.I64_rotl(g7^rd,ag)
mq=H+88
oH= *_i64(a,uint32(mq))
g9=g8+oH+g8&x*(oH<<(uint(h)%64)&w)
ah=40
ha=base.I64_rotl(g9^g6,ah)
hb=ha+g7+ha&x*(g7<<(uint(h)%64)&w)
ai=48
hc=base.I64_rotl(hb^g8,ai)
mr=H+40
hd= *_i64(a,uint32(mr))
ms=H+8
oI= *_i64(a,uint32(ms))
he=hd+oI+oI<<(uint(h)%64)&w*(hd&x)
mt=H+104
re= *_i64(a,uint32(mt))
hf=base.I64_rotl(he^re,ag)
mu=H+72
oJ= *_i64(a,uint32(mu))
hg=hf+oJ+hf&x*(oJ<<(uint(h)%64)&w)
hh=base.I64_rotl(hg^hd,ah)
hi=hh+he+hh&x*(he<<(uint(h)%64)&w)
hj=base.I64_rotl(hi^hf,ai)
hk=hj+hg+hj&x*(hg<<(uint(h)%64)&w)
hl=base.I64_rotl(hk^hh,h)
mv=H+32
hm= *_i64(a,uint32(mv))
oK= *_i64(a,uint32(H))
hn=hm+oK+oK<<(uint(h)%64)&w*(hm&x)
mw=H+96
rf= *_i64(a,uint32(mw))
ho=base.I64_rotl(hn^rf,ag)
mx=H- -64
oL= *_i64(a,uint32(mx))
hp=ho+oL+ho&x*(oL<<(uint(h)%64)&w)
hq=base.I64_rotl(hp^hm,ah)
hr=hq+hn+hq&x*(hn<<(uint(h)%64)&w)
hs=hl+hr+hl&x*(hr<<(uint(h)%64)&w)
ht=base.I64_rotl(hc^hs,ag)
my=H+48
hu= *_i64(a,uint32(my))
mz=H+16
oM= *_i64(a,uint32(mz))
hv=hu+oM+oM<<(uint(h)%64)&w*(hu&x)
mA=H+112
rg= *_i64(a,uint32(mA))
hw=base.I64_rotl(hv^rg,ag)
mB=H+80
oN= *_i64(a,uint32(mB))
hx=hw+oN+hw&x*(oN<<(uint(h)%64)&w)
hy=base.I64_rotl(hx^hu,ah)
hz=hy+hv+hy&x*(hv<<(uint(h)%64)&w)
hA=base.I64_rotl(hz^hw,ai)
hB=hA+hx+hA&x*(hx<<(uint(h)%64)&w)
hC=ht+hB+ht&x*(hB<<(uint(h)%64)&w)
hD=base.I64_rotl(hC^hl,ah)
oO=hD+hs+hD&x*(hs<<(uint(h)%64)&w)
*_i64(a,uint32(H))=oO
hE=base.I64_rotl(oO^ht,ai)
*_i64(a,uint32(mp))=hE
oP=hE+hC+hE&x*(hC<<(uint(h)%64)&w)
*_i64(a,uint32(mB))=oP
*_i64(a,uint32(mr))=base.I64_rotl(hD^oP,h)
hF=base.I64_rotl(hB^hy,h)
hG=hF+hi+hF&x*(hi<<(uint(h)%64)&w)
hH=base.I64_rotl(hr^ho,ai)
hI=base.I64_rotl(hG^hH,ag)
hJ=hc+g9+hc&x*(g9<<(uint(h)%64)&w)
hK=hI+hJ+hI&x*(hJ<<(uint(h)%64)&w)
hL=base.I64_rotl(hK^hF,ah)
oQ=hL+hG+hL&x*(hG<<(uint(h)%64)&w)
hM=base.I64_rotl(oQ^hI,ai)
*_i64(a,uint32(mw))=hM
*_i64(a,uint32(ms))=oQ
oR=hM+hK+hM&x*(hK<<(uint(h)%64)&w)
*_i64(a,uint32(mq))=oR
*_i64(a,uint32(my))=base.I64_rotl(hL^oR,h)
hN=base.I64_rotl(ha^hJ,h)
hO=hN+hz+hN&x*(hz<<(uint(h)%64)&w)
hP=base.I64_rotl(hO^hj,ag)
hQ=hH+hp+hH&x*(hp<<(uint(h)%64)&w)
hR=hP+hQ+hP&x*(hQ<<(uint(h)%64)&w)
hS=base.I64_rotl(hR^hN,ah)
oS=hS+hO+hS&x*(hO<<(uint(h)%64)&w)
hT=base.I64_rotl(oS^hP,ai)
*_i64(a,uint32(mt))=hT
*_i64(a,uint32(mz))=oS
oT=hT+hR+hT&x*(hR<<(uint(h)%64)&w)
*_i64(a,uint32(mx))=oT
*_i64(a,uint32(mn))=base.I64_rotl(hS^oT,h)
hU=base.I64_rotl(hQ^hq,h)
hV=hb+hU+hb<<(uint(h)%64)&w*(hU&x)
hW=base.I64_rotl(hV^hA,ag)
hX=hW+hk+hW&x*(hk<<(uint(h)%64)&w)
hY=base.I64_rotl(hX^hU,ah)
oU=hY+hV+hY&x*(hV<<(uint(h)%64)&w)
hZ=base.I64_rotl(oU^hW,ai)
*_i64(a,uint32(mA))=hZ
*_i64(a,uint32(mo))=oU
oV=hZ+hX+hZ&x*(hX<<(uint(h)%64)&w)
*_i64(a,uint32(mu))=oV
*_i64(a,uint32(mv))=base.I64_rotl(hY^oV,h)
mC=bA+128
if mC!=1024{bA=mC
goto C
}
bB=0
D:I=A+3072+bB
mD=I+392
h0= *_i64(a,uint32(mD))
mE=I+136
oW= *_i64(a,uint32(mE))
i=1
y=8589934590
z=4294967295
h1=h0+oW+oW<<(uint(i)%64)&y*(h0&z)
mF=I+904
rh= *_i64(a,uint32(mF))
aj=32
h2=base.I64_rotl(h1^rh,aj)
mG=I+648
oX= *_i64(a,uint32(mG))
h3=h2+oX+h2&z*(oX<<(uint(i)%64)&y)
ak=40
h4=base.I64_rotl(h3^h0,ak)
h5=h4+h1+h4&z*(h1<<(uint(i)%64)&y)
al=48
h6=base.I64_rotl(h5^h2,al)
mH=I+264
h7= *_i64(a,uint32(mH))
mI=I+8
oY= *_i64(a,uint32(mI))
h8=h7+oY+oY<<(uint(i)%64)&y*(h7&z)
mJ=I+776
ri= *_i64(a,uint32(mJ))
h9=base.I64_rotl(h8^ri,aj)
mK=I+520
oZ= *_i64(a,uint32(mK))
ia=h9+oZ+h9&z*(oZ<<(uint(i)%64)&y)
ib=base.I64_rotl(ia^h7,ak)
ic=ib+h8+ib&z*(h8<<(uint(i)%64)&y)
id=base.I64_rotl(ic^h9,al)
ie=id+ia+id&z*(ia<<(uint(i)%64)&y)
ig=base.I64_rotl(ie^ib,i)
mL=I+256
ih= *_i64(a,uint32(mL))
o0= *_i64(a,uint32(I))
ii=ih+o0+o0<<(uint(i)%64)&y*(ih&z)
mM=I+768
rj= *_i64(a,uint32(mM))
ij=base.I64_rotl(ii^rj,aj)
mN=I+512
o1= *_i64(a,uint32(mN))
ik=ij+o1+ij&z*(o1<<(uint(i)%64)&y)
il=base.I64_rotl(ik^ih,ak)
im=il+ii+il&z*(ii<<(uint(i)%64)&y)
in=ig+im+ig&z*(im<<(uint(i)%64)&y)
io=base.I64_rotl(h6^in,aj)
mO=I+384
ip= *_i64(a,uint32(mO))
mP=128
mQ=I+mP
o2= *_i64(a,uint32(mQ))
iq=ip+o2+o2<<(uint(i)%64)&y*(ip&z)
mR=I+896
rk= *_i64(a,uint32(mR))
ir=base.I64_rotl(iq^rk,aj)
mS=I+640
o3= *_i64(a,uint32(mS))
is=ir+o3+ir&z*(o3<<(uint(i)%64)&y)
it=base.I64_rotl(is^ip,ak)
iu=it+iq+it&z*(iq<<(uint(i)%64)&y)
iv=base.I64_rotl(iu^ir,al)
iw=iv+is+iv&z*(is<<(uint(i)%64)&y)
ix=io+iw+io&z*(iw<<(uint(i)%64)&y)
iy=base.I64_rotl(ix^ig,ak)
o4=iy+in+iy&z*(in<<(uint(i)%64)&y)
*_i64(a,uint32(I))=o4
iz=base.I64_rotl(o4^io,al)
*_i64(a,uint32(mF))=iz
o5=iz+ix+iz&z*(ix<<(uint(i)%64)&y)
*_i64(a,uint32(mS))=o5
*_i64(a,uint32(mH))=base.I64_rotl(iy^o5,i)
iA=base.I64_rotl(iw^it,i)
iB=iA+ic+iA&z*(ic<<(uint(i)%64)&y)
iC=base.I64_rotl(im^ij,al)
iD=base.I64_rotl(iB^iC,aj)
iE=h6+h3+h6&z*(h3<<(uint(i)%64)&y)
iF=iD+iE+iD&z*(iE<<(uint(i)%64)&y)
iG=base.I64_rotl(iF^iA,ak)
o6=iG+iB+iG&z*(iB<<(uint(i)%64)&y)
iH=base.I64_rotl(o6^iD,al)
*_i64(a,uint32(mM))=iH
*_i64(a,uint32(mI))=o6
o7=iH+iF+iH&z*(iF<<(uint(i)%64)&y)
*_i64(a,uint32(mG))=o7
*_i64(a,uint32(mO))=base.I64_rotl(iG^o7,i)
iI=base.I64_rotl(h4^iE,i)
iJ=iI+iu+iI&z*(iu<<(uint(i)%64)&y)
iK=base.I64_rotl(iJ^id,aj)
iL=iC+ik+iC&z*(ik<<(uint(i)%64)&y)
iM=iK+iL+iK&z*(iL<<(uint(i)%64)&y)
iN=base.I64_rotl(iM^iI,ak)
o8=iN+iJ+iN&z*(iJ<<(uint(i)%64)&y)
iO=base.I64_rotl(o8^iK,al)
*_i64(a,uint32(mJ))=iO
*_i64(a,uint32(mQ))=o8
o9=iO+iM+iO&z*(iM<<(uint(i)%64)&y)
*_i64(a,uint32(mN))=o9
*_i64(a,uint32(mD))=base.I64_rotl(iN^o9,i)
iP=base.I64_rotl(iL^il,i)
iQ=h5+iP+h5<<(uint(i)%64)&y*(iP&z)
iR=base.I64_rotl(iQ^iv,aj)
iS=iR+ie+iR&z*(ie<<(uint(i)%64)&y)
iT=base.I64_rotl(iS^iP,ak)
pa=iT+iQ+iT&z*(iQ<<(uint(i)%64)&y)
iU=base.I64_rotl(pa^iR,al)
*_i64(a,uint32(mR))=iU
*_i64(a,uint32(mE))=pa
pb=iU+iS+iU&z*(iS<<(uint(i)%64)&y)
*_i64(a,uint32(mK))=pb
*_i64(a,uint32(mL))=base.I64_rotl(iT^pb,i)
mT=bB+16
if mT!=mP{bB=mT
goto D
}
base.MemoryCopy(m,aX,A+2048,int32(1024))
ba=0
E:au=ba+(bv+aV)
rl= *_i64(a,uint32(au))
bb=A+3072+ba
rm= *_i64(a,uint32(bb))
*_i64(a,uint32(au))=rl^rm
mU=8
mV=au+mU
rn= *_i64(a,uint32(mV))
ro= *_i64(a,uint32(bb+mU))
*_i64(a,uint32(mV))=rn^ro
mW=16
mX=au+mW
rp= *_i64(a,uint32(mX))
rq= *_i64(a,uint32(bb+mW))
*_i64(a,uint32(mX))=rp^rq
mY=24
mZ=au+mY
rr= *_i64(a,uint32(mZ))
rs= *_i64(a,uint32(bb+mY))
*_i64(a,uint32(mZ))=rr^rs
m0=ba+32
if m0!=1024{ba=m0
goto E
}
e:bC=1
m1=N+bC
m2= *_i32(a,uint32(l0+20))
if uint32(m1)<uint32(m2){as=m2
k4=aU+bC
N=m1
at=at+bC
bv=bv+1024
goto o
}
b:m.G0=A+4096
return
c:pj= *_i32(a,uint32(l0+20))
aq=pj
br=bd
ar=iX
bs=iW
bt=1
goto d
f:pd= *_i32(a,uint32(l0+4))
pe=int32(*_u8(a,uint32(l1)+8))
pf= *_i32(a,uint32(l1))
aw=pe
ax=pd
ay=pf
goto g
i:m3=bD+1
*_i64(a,uint32(A)+2096)=m3
i0=0
ap=1024
base.MemoryFill(m,A,i0,ap)
base.MemoryFill(m,A+ap,i0,ap)
i1=2048
ph=m.G0
J=ph-i1
m.G0=J
base.MemoryCopy(m,J+ap,A+i1,ap)
az= -1024
F:bh=1024
aA=J+bh+az
i2=aA+bh
pv= *_i64(a,uint32(i2))
aB=A+3072+az
pw= *_i64(a,uint32(aB+bh))
*_i64(a,uint32(i2))=pv^pw
i3=1032
i4=aA+i3
px= *_i64(a,uint32(i4))
py= *_i64(a,uint32(aB+i3))
*_i64(a,uint32(i4))=px^py
i5=1040
i6=aA+i5
pz= *_i64(a,uint32(i6))
pA= *_i64(a,uint32(aB+i5))
*_i64(a,uint32(i6))=pz^pA
i7=1048
i8=aA+i7
pB= *_i64(a,uint32(i8))
pC= *_i64(a,uint32(aB+i7))
*_i64(a,uint32(i8))=pB^pC
i9=az+32
if i9!=0{az=i9
goto F
}
ja=1024
base.MemoryCopy(m,J,J+ja,ja)
aC= -1024
G:aD=aC+J
jb=1024
jc=aD+jb
pD= *_i64(a,uint32(jc))
aE=aC+A
pE= *_i64(a,uint32(aE+jb))
*_i64(a,uint32(jc))=pD^pE
jd=1032
je=aD+jd
pF= *_i64(a,uint32(je))
pG= *_i64(a,uint32(aE+jd))
*_i64(a,uint32(je))=pF^pG
jf=1040
jg=aD+jf
pH= *_i64(a,uint32(jg))
pI= *_i64(a,uint32(aE+jf))
*_i64(a,uint32(jg))=pH^pI
jh=1048
ji=aD+jh
pJ= *_i64(a,uint32(ji))
pK= *_i64(a,uint32(aE+jh))
*_i64(a,uint32(ji))=pJ^pK
jj=aC+32
if jj!=0{aC=jj
goto G
}
bi=0
H:jk=1024
B=J+jk+bi
jl=B+56
bE= *_i64(a,uint32(jl))
jm=B+24
m4= *_i64(a,uint32(jm))
b=1
j=8589934590
k=4294967295
bF=bE+m4+m4<<(uint(b)%64)&j*(bE&k)
jn=B+120
pL= *_i64(a,uint32(jn))
O=32
bG=base.I64_rotl(bF^pL,O)
jo=B+88
m5= *_i64(a,uint32(jo))
bH=bG+m5+m5<<(uint(b)%64)&j*(bG&k)
P=40
bI=base.I64_rotl(bH^bE,P)
bJ=bI+bF+bI&k*(bF<<(uint(b)%64)&j)
Q=48
bK=base.I64_rotl(bJ^bG,Q)
jp=B+40
bL= *_i64(a,uint32(jp))
jq=B+8
m6= *_i64(a,uint32(jq))
bM=bL+m6+m6<<(uint(b)%64)&j*(bL&k)
jr=B+104
pM= *_i64(a,uint32(jr))
bN=base.I64_rotl(bM^pM,O)
js=B+72
m7= *_i64(a,uint32(js))
bO=bN+m7+m7<<(uint(b)%64)&j*(bN&k)
bP=base.I64_rotl(bO^bL,P)
bQ=bP+bM+bP&k*(bM<<(uint(b)%64)&j)
bR=base.I64_rotl(bQ^bN,Q)
bS=bR+bO+bR&k*(bO<<(uint(b)%64)&j)
bT=base.I64_rotl(bS^bP,b)
jt=B+32
bU= *_i64(a,uint32(jt))
m8= *_i64(a,uint32(B))
bV=bU+m8+m8<<(uint(b)%64)&j*(bU&k)
ju=B+96
pN= *_i64(a,uint32(ju))
bW=base.I64_rotl(bV^pN,O)
jv=B- -64
m9= *_i64(a,uint32(jv))
bX=bW+m9+m9<<(uint(b)%64)&j*(bW&k)
bY=base.I64_rotl(bX^bU,P)
bZ=bY+bV+bY&k*(bV<<(uint(b)%64)&j)
b0=bT+bZ+bT&k*(bZ<<(uint(b)%64)&j)
b1=base.I64_rotl(bK^b0,O)
jw=B+48
b2= *_i64(a,uint32(jw))
jx=B+16
na= *_i64(a,uint32(jx))
b3=b2+na+na<<(uint(b)%64)&j*(b2&k)
jy=B+112
pO= *_i64(a,uint32(jy))
b4=base.I64_rotl(b3^pO,O)
jz=B+80
nb= *_i64(a,uint32(jz))
b5=b4+nb+nb<<(uint(b)%64)&j*(b4&k)
b6=base.I64_rotl(b5^b2,P)
b7=b6+b3+b6&k*(b3<<(uint(b)%64)&j)
b8=base.I64_rotl(b7^b4,Q)
b9=b8+b5+b8&k*(b5<<(uint(b)%64)&j)
ca=b1+b9+b1&k*(b9<<(uint(b)%64)&j)
cb=base.I64_rotl(ca^bT,P)
nc=cb+b0+cb&k*(b0<<(uint(b)%64)&j)
*_i64(a,uint32(B))=nc
cc=base.I64_rotl(nc^b1,Q)
*_i64(a,uint32(jn))=cc
nd=cc+ca+cc&k*(ca<<(uint(b)%64)&j)
*_i64(a,uint32(jz))=nd
*_i64(a,uint32(jp))=base.I64_rotl(cb^nd,b)
cd=bK+bH+bK&k*(bH<<(uint(b)%64)&j)
ce=base.I64_rotl(b9^b6,b)
cf=ce+bQ+ce&k*(bQ<<(uint(b)%64)&j)
cg=base.I64_rotl(bZ^bW,Q)
ch=base.I64_rotl(cf^cg,O)
ci=cd+ch+cd<<(uint(b)%64)&j*(ch&k)
cj=base.I64_rotl(ci^ce,P)
ne=cj+cf+cj&k*(cf<<(uint(b)%64)&j)
ck=base.I64_rotl(ne^ch,Q)
*_i64(a,uint32(ju))=ck
*_i64(a,uint32(jq))=ne
nf=ck+ci+ck&k*(ci<<(uint(b)%64)&j)
*_i64(a,uint32(jo))=nf
*_i64(a,uint32(jw))=base.I64_rotl(nf^cj,b)
cl=base.I64_rotl(cd^bI,b)
cm=cl+b7+cl&k*(b7<<(uint(b)%64)&j)
cn=base.I64_rotl(cm^bR,O)
co=cg+bX+cg&k*(bX<<(uint(b)%64)&j)
cp=cn+co+cn&k*(co<<(uint(b)%64)&j)
cq=base.I64_rotl(cp^cl,P)
ng=cq+cm+cq&k*(cm<<(uint(b)%64)&j)
cr=base.I64_rotl(ng^cn,Q)
*_i64(a,uint32(jr))=cr
*_i64(a,uint32(jx))=ng
nh=cr+cp+cr&k*(cp<<(uint(b)%64)&j)
*_i64(a,uint32(jv))=nh
*_i64(a,uint32(jl))=base.I64_rotl(nh^cq,b)
cs=base.I64_rotl(co^bY,b)
ct=bJ+cs+bJ<<(uint(b)%64)&j*(cs&k)
cu=base.I64_rotl(ct^b8,O)
cv=cu+bS+cu&k*(bS<<(uint(b)%64)&j)
cw=base.I64_rotl(cv^cs,P)
ni=cw+ct+cw&k*(ct<<(uint(b)%64)&j)
cx=base.I64_rotl(ni^cu,Q)
*_i64(a,uint32(jy))=cx
*_i64(a,uint32(jm))=ni
nj=cv+cx+cx&k*(cv<<(uint(b)%64)&j)
*_i64(a,uint32(js))=nj
*_i64(a,uint32(jt))=base.I64_rotl(cw^nj,b)
jA=bi+128
if jA!=jk{bi=jA
goto H
}
bj=0
I:C=J+1024+bj
jB=C+392
cy= *_i64(a,uint32(jB))
jC=C+136
nk= *_i64(a,uint32(jC))
c=1
l=8589934590
n=4294967295
cz=cy+nk+nk<<(uint(c)%64)&l*(cy&n)
jD=C+904
pP= *_i64(a,uint32(jD))
R=32
cA=base.I64_rotl(cz^pP,R)
jE=C+648
nl= *_i64(a,uint32(jE))
cB=cA+nl+nl<<(uint(c)%64)&l*(cA&n)
S=40
cC=base.I64_rotl(cB^cy,S)
cD=cC+cz+cC&n*(cz<<(uint(c)%64)&l)
T=48
cE=base.I64_rotl(cD^cA,T)
jF=C+264
cF= *_i64(a,uint32(jF))
jG=C+8
nm= *_i64(a,uint32(jG))
cG=cF+nm+nm<<(uint(c)%64)&l*(cF&n)
jH=C+776
pQ= *_i64(a,uint32(jH))
cH=base.I64_rotl(cG^pQ,R)
jI=C+520
nn= *_i64(a,uint32(jI))
cI=cH+nn+nn<<(uint(c)%64)&l*(cH&n)
cJ=base.I64_rotl(cI^cF,S)
cK=cJ+cG+cJ&n*(cG<<(uint(c)%64)&l)
cL=base.I64_rotl(cK^cH,T)
cM=cL+cI+cL&n*(cI<<(uint(c)%64)&l)
cN=base.I64_rotl(cM^cJ,c)
jJ=C+256
cO= *_i64(a,uint32(jJ))
no= *_i64(a,uint32(C))
cP=cO+no+no<<(uint(c)%64)&l*(cO&n)
jK=C+768
pR= *_i64(a,uint32(jK))
cQ=base.I64_rotl(cP^pR,R)
jL=C+512
np= *_i64(a,uint32(jL))
cR=cQ+np+np<<(uint(c)%64)&l*(cQ&n)
cS=base.I64_rotl(cR^cO,S)
cT=cS+cP+cS&n*(cP<<(uint(c)%64)&l)
cU=cN+cT+cN&n*(cT<<(uint(c)%64)&l)
cV=base.I64_rotl(cE^cU,R)
jM=C+384
cW= *_i64(a,uint32(jM))
jN=128
jO=C+jN
nq= *_i64(a,uint32(jO))
cX=cW+nq+nq<<(uint(c)%64)&l*(cW&n)
jP=C+896
pS= *_i64(a,uint32(jP))
cY=base.I64_rotl(cX^pS,R)
jQ=C+640
nr= *_i64(a,uint32(jQ))
cZ=cY+nr+nr<<(uint(c)%64)&l*(cY&n)
c0=base.I64_rotl(cZ^cW,S)
c1=c0+cX+c0&n*(cX<<(uint(c)%64)&l)
c2=base.I64_rotl(c1^cY,T)
c3=c2+cZ+c2&n*(cZ<<(uint(c)%64)&l)
c4=cV+c3+cV&n*(c3<<(uint(c)%64)&l)
c5=base.I64_rotl(c4^cN,S)
ns=c5+cU+c5&n*(cU<<(uint(c)%64)&l)
*_i64(a,uint32(C))=ns
c6=base.I64_rotl(ns^cV,T)
*_i64(a,uint32(jD))=c6
nt=c6+c4+c6&n*(c4<<(uint(c)%64)&l)
*_i64(a,uint32(jQ))=nt
*_i64(a,uint32(jF))=base.I64_rotl(c5^nt,c)
c7=cE+cB+cE&n*(cB<<(uint(c)%64)&l)
c8=base.I64_rotl(c3^c0,c)
c9=c8+cK+c8&n*(cK<<(uint(c)%64)&l)
da=base.I64_rotl(cT^cQ,T)
db=base.I64_rotl(c9^da,R)
dc=c7+db+c7<<(uint(c)%64)&l*(db&n)
dd=base.I64_rotl(dc^c8,S)
nu=dd+c9+dd&n*(c9<<(uint(c)%64)&l)
de=base.I64_rotl(nu^db,T)
*_i64(a,uint32(jK))=de
*_i64(a,uint32(jG))=nu
nv=de+dc+de&n*(dc<<(uint(c)%64)&l)
*_i64(a,uint32(jE))=nv
*_i64(a,uint32(jM))=base.I64_rotl(nv^dd,c)
df=base.I64_rotl(c7^cC,c)
dg=df+c1+df&n*(c1<<(uint(c)%64)&l)
dh=base.I64_rotl(dg^cL,R)
di=da+cR+da&n*(cR<<(uint(c)%64)&l)
dj=dh+di+dh&n*(di<<(uint(c)%64)&l)
dk=base.I64_rotl(dj^df,S)
nw=dk+dg+dk&n*(dg<<(uint(c)%64)&l)
dl=base.I64_rotl(nw^dh,T)
*_i64(a,uint32(jH))=dl
*_i64(a,uint32(jO))=nw
nx=dl+dj+dl&n*(dj<<(uint(c)%64)&l)
*_i64(a,uint32(jL))=nx
*_i64(a,uint32(jB))=base.I64_rotl(nx^dk,c)
dm=base.I64_rotl(di^cS,c)
dn=cD+dm+cD<<(uint(c)%64)&l*(dm&n)
do=base.I64_rotl(dn^c2,R)
dp=do+cM+do&n*(cM<<(uint(c)%64)&l)
dq=base.I64_rotl(dp^dm,S)
ny=dq+dn+dq&n*(dn<<(uint(c)%64)&l)
dr=base.I64_rotl(ny^do,T)
*_i64(a,uint32(jP))=dr
*_i64(a,uint32(jC))=ny
nz=dp+dr+dr&n*(dp<<(uint(c)%64)&l)
*_i64(a,uint32(jI))=nz
*_i64(a,uint32(jJ))=base.I64_rotl(dq^nz,c)
jR=bj+16
if jR!=jN{bj=jR
goto I
}
base.MemoryCopy(m,A,J,int32(1024))
aF= -1024
J:aG=aF+A
bk=1024
jS=aG+bk
pT= *_i64(a,uint32(jS))
aH=J+bk+aF
pU= *_i64(a,uint32(aH+bk))
*_i64(a,uint32(jS))=pT^pU
jT=1032
jU=aG+jT
pV= *_i64(a,uint32(jU))
pW= *_i64(a,uint32(aH+jT))
*_i64(a,uint32(jU))=pV^pW
jV=1040
jW=aG+jV
pX= *_i64(a,uint32(jW))
pY= *_i64(a,uint32(aH+jV))
*_i64(a,uint32(jW))=pX^pY
jX=1048
jY=aG+jX
pZ= *_i64(a,uint32(jY))
p0= *_i64(a,uint32(aH+jX))
*_i64(a,uint32(jY))=pZ^p0
jZ=aF+32
if jZ!=0{aF=jZ
goto J
}
m.G0=J+2048
bl=1024
bm=A+bl
pi=m.G0
K=pi-2048
m.G0=K
base.MemoryCopy(m,K+bl,A,bl)
aI= -1024
K:bn=1024
aJ=K+bn+aI
j0=aJ+bn
p1= *_i64(a,uint32(j0))
aK=A+3072+aI
p2= *_i64(a,uint32(aK+bn))
*_i64(a,uint32(j0))=p1^p2
j1=1032
j2=aJ+j1
p3= *_i64(a,uint32(j2))
p4= *_i64(a,uint32(aK+j1))
*_i64(a,uint32(j2))=p3^p4
j3=1040
j4=aJ+j3
p5= *_i64(a,uint32(j4))
p6= *_i64(a,uint32(aK+j3))
*_i64(a,uint32(j4))=p5^p6
j5=1048
j6=aJ+j5
p7= *_i64(a,uint32(j6))
p8= *_i64(a,uint32(aK+j5))
*_i64(a,uint32(j6))=p7^p8
j7=aI+32
if j7!=0{aI=j7
goto K
}
j8=1024
base.MemoryCopy(m,K,K+j8,j8)
aL= -1024
L:aM=aL+K
j9=1024
ka=aM+j9
p9= *_i64(a,uint32(ka))
aN=aL+bm
qa= *_i64(a,uint32(aN+j9))
*_i64(a,uint32(ka))=p9^qa
kb=1032
kc=aM+kb
qb= *_i64(a,uint32(kc))
qc= *_i64(a,uint32(aN+kb))
*_i64(a,uint32(kc))=qb^qc
kd=1040
ke=aM+kd
qd= *_i64(a,uint32(ke))
qe= *_i64(a,uint32(aN+kd))
*_i64(a,uint32(ke))=qd^qe
kf=1048
kg=aM+kf
qf= *_i64(a,uint32(kg))
qg= *_i64(a,uint32(aN+kf))
*_i64(a,uint32(kg))=qf^qg
kh=aL+32
if kh!=0{aL=kh
goto L
}
bo=0
M:ki=1024
D=K+ki+bo
kj=D+56
ds= *_i64(a,uint32(kj))
kk=D+24
nA= *_i64(a,uint32(kk))
d=1
o=8589934590
p=4294967295
dt=ds+nA+nA<<(uint(d)%64)&o*(ds&p)
kl=D+120
qh= *_i64(a,uint32(kl))
U=32
du=base.I64_rotl(dt^qh,U)
km=D+88
nB= *_i64(a,uint32(km))
dv=du+nB+nB<<(uint(d)%64)&o*(du&p)
V=40
dw=base.I64_rotl(dv^ds,V)
dx=dw+dt+dw&p*(dt<<(uint(d)%64)&o)
W=48
dy=base.I64_rotl(dx^du,W)
kn=D+40
dz= *_i64(a,uint32(kn))
ko=D+8
nC= *_i64(a,uint32(ko))
dA=dz+nC+nC<<(uint(d)%64)&o*(dz&p)
kp=D+104
qi= *_i64(a,uint32(kp))
dB=base.I64_rotl(dA^qi,U)
kq=D+72
nD= *_i64(a,uint32(kq))
dC=dB+nD+nD<<(uint(d)%64)&o*(dB&p)
dD=base.I64_rotl(dC^dz,V)
dE=dD+dA+dD&p*(dA<<(uint(d)%64)&o)
dF=base.I64_rotl(dE^dB,W)
dG=dF+dC+dF&p*(dC<<(uint(d)%64)&o)
dH=base.I64_rotl(dG^dD,d)
kr=D+32
dI= *_i64(a,uint32(kr))
nE= *_i64(a,uint32(D))
dJ=dI+nE+nE<<(uint(d)%64)&o*(dI&p)
ks=D+96
qj= *_i64(a,uint32(ks))
dK=base.I64_rotl(dJ^qj,U)
kt=D- -64
nF= *_i64(a,uint32(kt))
dL=dK+nF+nF<<(uint(d)%64)&o*(dK&p)
dM=base.I64_rotl(dL^dI,V)
dN=dM+dJ+dM&p*(dJ<<(uint(d)%64)&o)
dO=dH+dN+dH&p*(dN<<(uint(d)%64)&o)
dP=base.I64_rotl(dy^dO,U)
ku=D+48
dQ= *_i64(a,uint32(ku))
kv=D+16
nG= *_i64(a,uint32(kv))
dR=dQ+nG+nG<<(uint(d)%64)&o*(dQ&p)
kw=D+112
qk= *_i64(a,uint32(kw))
dS=base.I64_rotl(dR^qk,U)
kx=D+80
nH= *_i64(a,uint32(kx))
dT=dS+nH+nH<<(uint(d)%64)&o*(dS&p)
dU=base.I64_rotl(dT^dQ,V)
dV=dU+dR+dU&p*(dR<<(uint(d)%64)&o)
dW=base.I64_rotl(dV^dS,W)
dX=dW+dT+dW&p*(dT<<(uint(d)%64)&o)
dY=dP+dX+dP&p*(dX<<(uint(d)%64)&o)
dZ=base.I64_rotl(dY^dH,V)
nI=dZ+dO+dZ&p*(dO<<(uint(d)%64)&o)
*_i64(a,uint32(D))=nI
d0=base.I64_rotl(nI^dP,W)
*_i64(a,uint32(kl))=d0
nJ=d0+dY+d0&p*(dY<<(uint(d)%64)&o)
*_i64(a,uint32(kx))=nJ
*_i64(a,uint32(kn))=base.I64_rotl(dZ^nJ,d)
d1=dy+dv+dy&p*(dv<<(uint(d)%64)&o)
d2=base.I64_rotl(dX^dU,d)
d3=d2+dE+d2&p*(dE<<(uint(d)%64)&o)
d4=base.I64_rotl(dN^dK,W)
d5=base.I64_rotl(d3^d4,U)
d6=d1+d5+d1<<(uint(d)%64)&o*(d5&p)
d7=base.I64_rotl(d6^d2,V)
nK=d7+d3+d7&p*(d3<<(uint(d)%64)&o)
d8=base.I64_rotl(nK^d5,W)
*_i64(a,uint32(ks))=d8
*_i64(a,uint32(ko))=nK
nL=d8+d6+d8&p*(d6<<(uint(d)%64)&o)
*_i64(a,uint32(km))=nL
*_i64(a,uint32(ku))=base.I64_rotl(nL^d7,d)
d9=base.I64_rotl(d1^dw,d)
ea=d9+dV+d9&p*(dV<<(uint(d)%64)&o)
eb=base.I64_rotl(ea^dF,U)
ec=d4+dL+d4&p*(dL<<(uint(d)%64)&o)
ed=eb+ec+eb&p*(ec<<(uint(d)%64)&o)
ee=base.I64_rotl(ed^d9,V)
nM=ee+ea+ee&p*(ea<<(uint(d)%64)&o)
ef=base.I64_rotl(nM^eb,W)
*_i64(a,uint32(kp))=ef
*_i64(a,uint32(kv))=nM
nN=ef+ed+ef&p*(ed<<(uint(d)%64)&o)
*_i64(a,uint32(kt))=nN
*_i64(a,uint32(kj))=base.I64_rotl(nN^ee,d)
eg=base.I64_rotl(ec^dM,d)
eh=dx+eg+dx<<(uint(d)%64)&o*(eg&p)
ei=base.I64_rotl(eh^dW,U)
ej=ei+dG+ei&p*(dG<<(uint(d)%64)&o)
ek=base.I64_rotl(ej^eg,V)
nO=ek+eh+ek&p*(eh<<(uint(d)%64)&o)
el=base.I64_rotl(nO^ei,W)
*_i64(a,uint32(kw))=el
*_i64(a,uint32(kk))=nO
nP=ej+el+el&p*(ej<<(uint(d)%64)&o)
*_i64(a,uint32(kq))=nP
*_i64(a,uint32(kr))=base.I64_rotl(ek^nP,d)
ky=bo+128
if ky!=ki{bo=ky
goto M
}
bp=0
N:E=K+1024+bp
kz=E+392
em= *_i64(a,uint32(kz))
kA=E+136
nQ= *_i64(a,uint32(kA))
e=1
q=8589934590
r=4294967295
en=em+nQ+nQ<<(uint(e)%64)&q*(em&r)
kB=E+904
ql= *_i64(a,uint32(kB))
X=32
eo=base.I64_rotl(en^ql,X)
kC=E+648
nR= *_i64(a,uint32(kC))
ep=eo+nR+nR<<(uint(e)%64)&q*(eo&r)
Y=40
eq=base.I64_rotl(ep^em,Y)
er=eq+en+eq&r*(en<<(uint(e)%64)&q)
Z=48
es=base.I64_rotl(er^eo,Z)
kD=E+264
et= *_i64(a,uint32(kD))
kE=E+8
nS= *_i64(a,uint32(kE))
eu=et+nS+nS<<(uint(e)%64)&q*(et&r)
kF=E+776
qm= *_i64(a,uint32(kF))
ev=base.I64_rotl(eu^qm,X)
kG=E+520
nT= *_i64(a,uint32(kG))
ew=ev+nT+nT<<(uint(e)%64)&q*(ev&r)
ex=base.I64_rotl(ew^et,Y)
ey=ex+eu+ex&r*(eu<<(uint(e)%64)&q)
ez=base.I64_rotl(ey^ev,Z)
eA=ez+ew+ez&r*(ew<<(uint(e)%64)&q)
eB=base.I64_rotl(eA^ex,e)
kH=E+256
eC= *_i64(a,uint32(kH))
nU= *_i64(a,uint32(E))
eD=eC+nU+nU<<(uint(e)%64)&q*(eC&r)
kI=E+768
qn= *_i64(a,uint32(kI))
eE=base.I64_rotl(eD^qn,X)
kJ=E+512
nV= *_i64(a,uint32(kJ))
eF=eE+nV+nV<<(uint(e)%64)&q*(eE&r)
eG=base.I64_rotl(eF^eC,Y)
eH=eG+eD+eG&r*(eD<<(uint(e)%64)&q)
eI=eB+eH+eB&r*(eH<<(uint(e)%64)&q)
eJ=base.I64_rotl(es^eI,X)
kK=E+384
eK= *_i64(a,uint32(kK))
kL=128
kM=E+kL
nW= *_i64(a,uint32(kM))
eL=eK+nW+nW<<(uint(e)%64)&q*(eK&r)
kN=E+896
qo= *_i64(a,uint32(kN))
eM=base.I64_rotl(eL^qo,X)
kO=E+640
nX= *_i64(a,uint32(kO))
eN=eM+nX+nX<<(uint(e)%64)&q*(eM&r)
eO=base.I64_rotl(eN^eK,Y)
eP=eO+eL+eO&r*(eL<<(uint(e)%64)&q)
eQ=base.I64_rotl(eP^eM,Z)
eR=eQ+eN+eQ&r*(eN<<(uint(e)%64)&q)
eS=eJ+eR+eJ&r*(eR<<(uint(e)%64)&q)
eT=base.I64_rotl(eS^eB,Y)
nY=eT+eI+eT&r*(eI<<(uint(e)%64)&q)
*_i64(a,uint32(E))=nY
eU=base.I64_rotl(nY^eJ,Z)
*_i64(a,uint32(kB))=eU
nZ=eU+eS+eU&r*(eS<<(uint(e)%64)&q)
*_i64(a,uint32(kO))=nZ
*_i64(a,uint32(kD))=base.I64_rotl(eT^nZ,e)
eV=es+ep+es&r*(ep<<(uint(e)%64)&q)
eW=base.I64_rotl(eR^eO,e)
eX=eW+ey+eW&r*(ey<<(uint(e)%64)&q)
eY=base.I64_rotl(eH^eE,Z)
eZ=base.I64_rotl(eX^eY,X)
e0=eV+eZ+eV<<(uint(e)%64)&q*(eZ&r)
e1=base.I64_rotl(e0^eW,Y)
n0=e1+eX+e1&r*(eX<<(uint(e)%64)&q)
e2=base.I64_rotl(n0^eZ,Z)
*_i64(a,uint32(kI))=e2
*_i64(a,uint32(kE))=n0
n1=e2+e0+e2&r*(e0<<(uint(e)%64)&q)
*_i64(a,uint32(kC))=n1
*_i64(a,uint32(kK))=base.I64_rotl(n1^e1,e)
e3=base.I64_rotl(eV^eq,e)
e4=e3+eP+e3&r*(eP<<(uint(e)%64)&q)
e5=base.I64_rotl(e4^ez,X)
e6=eY+eF+eY&r*(eF<<(uint(e)%64)&q)
e7=e5+e6+e5&r*(e6<<(uint(e)%64)&q)
e8=base.I64_rotl(e7^e3,Y)
n2=e8+e4+e8&r*(e4<<(uint(e)%64)&q)
e9=base.I64_rotl(n2^e5,Z)
*_i64(a,uint32(kF))=e9
*_i64(a,uint32(kM))=n2
n3=e9+e7+e9&r*(e7<<(uint(e)%64)&q)
*_i64(a,uint32(kJ))=n3
*_i64(a,uint32(kz))=base.I64_rotl(n3^e8,e)
fa=base.I64_rotl(e6^eG,e)
fb=er+fa+er<<(uint(e)%64)&q*(fa&r)
fc=base.I64_rotl(fb^eQ,X)
fd=fc+eA+fc&r*(eA<<(uint(e)%64)&q)
fe=base.I64_rotl(fd^fa,Y)
n4=fe+fb+fe&r*(fb<<(uint(e)%64)&q)
ff=base.I64_rotl(n4^fc,Z)
*_i64(a,uint32(kN))=ff
*_i64(a,uint32(kA))=n4
n5=fd+ff+ff&r*(fd<<(uint(e)%64)&q)
*_i64(a,uint32(kG))=n5
*_i64(a,uint32(kH))=base.I64_rotl(fe^n5,e)
kP=bp+16
if kP!=kL{bp=kP
goto N
}
base.MemoryCopy(m,bm,K,int32(1024))
aO= -1024
O:aP=aO+bm
bq=1024
kQ=aP+bq
qp= *_i64(a,uint32(kQ))
aQ=K+bq+aO
qq= *_i64(a,uint32(aQ+bq))
*_i64(a,uint32(kQ))=qp^qq
kR=1032
kS=aP+kR
qr= *_i64(a,uint32(kS))
qs= *_i64(a,uint32(aQ+kR))
*_i64(a,uint32(kS))=qr^qs
kT=1040
kU=aP+kT
qt= *_i64(a,uint32(kU))
qu= *_i64(a,uint32(aQ+kT))
*_i64(a,uint32(kU))=qt^qu
kV=1048
kW=aP+kV
qv= *_i64(a,uint32(kW))
qw= *_i64(a,uint32(aQ+kV))
*_i64(a,uint32(kW))=qv^qw
kX=aO+32
if kX!=0{aO=kX
goto O
}
m.G0=K+2048
n6=m3
goto j
k:aR=0
goto l
m:k3= -1
goto n
p:aU=at-k5
goto q
r:pm= *_i32(a,uint32(l0))
pn= *_i32(a,uint32(pm+4))
k6=pn+aU<<10
goto s
t:bc=fg
goto u
v:if am==0{goto P
}
k7=as*am
if bc==fg{goto Q
}
an=k7-base.B2i32(N==0)
av=0
goto a
P:an=N-1
av=0
goto a
Q:an=k7+N-1
av=0
goto a
w:k9=N+(as^ -1)
goto z
x:k8=0
goto y
A:pr=m.G0
L=pr-2048
m.G0=L
ld=1024
base.MemoryCopy(m,L+ld,lb,ld)
aY= -1024
R:bw=1024
aZ=L+bw+aY
le=aZ+bw
qz= *_i64(a,uint32(le))
a0=lc+aY
qA= *_i64(a,uint32(a0+bw))
*_i64(a,uint32(le))=qz^qA
lf=1032
lg=aZ+lf
qB= *_i64(a,uint32(lg))
qC= *_i64(a,uint32(a0+lf))
*_i64(a,uint32(lg))=qB^qC
lh=1040
li=aZ+lh
qD= *_i64(a,uint32(li))
qE= *_i64(a,uint32(a0+lh))
*_i64(a,uint32(li))=qD^qE
lj=1048
lk=aZ+lj
qF= *_i64(a,uint32(lk))
qG= *_i64(a,uint32(a0+lj))
*_i64(a,uint32(lk))=qF^qG
ll=aY+32
if ll!=0{aY=ll
goto R
}
lm=1024
base.MemoryCopy(m,L,L+lm,lm)
a1= -1024
S:a2=a1+L
ln=1024
lo=a2+ln
qH= *_i64(a,uint32(lo))
a3=a1+aX
qI= *_i64(a,uint32(a3+ln))
*_i64(a,uint32(lo))=qH^qI
lp=1032
lq=a2+lp
qJ= *_i64(a,uint32(lq))
qK= *_i64(a,uint32(a3+lp))
*_i64(a,uint32(lq))=qJ^qK
lr=1040
ls=a2+lr
qL= *_i64(a,uint32(ls))
qM= *_i64(a,uint32(a3+lr))
*_i64(a,uint32(ls))=qL^qM
lt=1048
lu=a2+lt
qN= *_i64(a,uint32(lu))
qO= *_i64(a,uint32(a3+lt))
*_i64(a,uint32(lu))=qN^qO
lv=a1+32
if lv!=0{a1=lv
goto S
}
bx=0
T:lw=1024
F=L+lw+bx
lx=F+56
fh= *_i64(a,uint32(lx))
ly=F+24
oa= *_i64(a,uint32(ly))
f=1
s=8589934590
t=4294967295
fi=fh+oa+oa<<(uint(f)%64)&s*(fh&t)
lz=F+120
qP= *_i64(a,uint32(lz))
aa=32
fj=base.I64_rotl(fi^qP,aa)
lA=F+88
ob= *_i64(a,uint32(lA))
fk=fj+ob+ob<<(uint(f)%64)&s*(fj&t)
ab=40
fl=base.I64_rotl(fk^fh,ab)
fm=fl+fi+fl&t*(fi<<(uint(f)%64)&s)
ac=48
fn=base.I64_rotl(fm^fj,ac)
lB=F+40
fo= *_i64(a,uint32(lB))
lC=F+8
oc= *_i64(a,uint32(lC))
fp=fo+oc+oc<<(uint(f)%64)&s*(fo&t)
lD=F+104
qQ= *_i64(a,uint32(lD))
fq=base.I64_rotl(fp^qQ,aa)
lE=F+72
od= *_i64(a,uint32(lE))
fr=fq+od+od<<(uint(f)%64)&s*(fq&t)
fs=base.I64_rotl(fr^fo,ab)
ft=fs+fp+fs&t*(fp<<(uint(f)%64)&s)
fu=base.I64_rotl(ft^fq,ac)
fv=fu+fr+fu&t*(fr<<(uint(f)%64)&s)
fw=base.I64_rotl(fv^fs,f)
lF=F+32
fx= *_i64(a,uint32(lF))
oe= *_i64(a,uint32(F))
fy=fx+oe+oe<<(uint(f)%64)&s*(fx&t)
lG=F+96
qR= *_i64(a,uint32(lG))
fz=base.I64_rotl(fy^qR,aa)
lH=F- -64
of= *_i64(a,uint32(lH))
fA=fz+of+of<<(uint(f)%64)&s*(fz&t)
fB=base.I64_rotl(fA^fx,ab)
fC=fB+fy+fB&t*(fy<<(uint(f)%64)&s)
fD=fw+fC+fw&t*(fC<<(uint(f)%64)&s)
fE=base.I64_rotl(fn^fD,aa)
lI=F+48
fF= *_i64(a,uint32(lI))
lJ=F+16
og= *_i64(a,uint32(lJ))
fG=fF+og+og<<(uint(f)%64)&s*(fF&t)
lK=F+112
qS= *_i64(a,uint32(lK))
fH=base.I64_rotl(fG^qS,aa)
lL=F+80
oh= *_i64(a,uint32(lL))
fI=fH+oh+oh<<(uint(f)%64)&s*(fH&t)
fJ=base.I64_rotl(fI^fF,ab)
fK=fJ+fG+fJ&t*(fG<<(uint(f)%64)&s)
fL=base.I64_rotl(fK^fH,ac)
fM=fL+fI+fL&t*(fI<<(uint(f)%64)&s)
fN=fE+fM+fE&t*(fM<<(uint(f)%64)&s)
fO=base.I64_rotl(fN^fw,ab)
oi=fO+fD+fO&t*(fD<<(uint(f)%64)&s)
*_i64(a,uint32(F))=oi
fP=base.I64_rotl(oi^fE,ac)
*_i64(a,uint32(lz))=fP
oj=fP+fN+fP&t*(fN<<(uint(f)%64)&s)
*_i64(a,uint32(lL))=oj
*_i64(a,uint32(lB))=base.I64_rotl(fO^oj,f)
fQ=fn+fk+fn&t*(fk<<(uint(f)%64)&s)
fR=base.I64_rotl(fM^fJ,f)
fS=fR+ft+fR&t*(ft<<(uint(f)%64)&s)
fT=base.I64_rotl(fC^fz,ac)
fU=base.I64_rotl(fS^fT,aa)
fV=fQ+fU+fQ<<(uint(f)%64)&s*(fU&t)
fW=base.I64_rotl(fV^fR,ab)
ok=fW+fS+fW&t*(fS<<(uint(f)%64)&s)
fX=base.I64_rotl(ok^fU,ac)
*_i64(a,uint32(lG))=fX
*_i64(a,uint32(lC))=ok
ol=fX+fV+fX&t*(fV<<(uint(f)%64)&s)
*_i64(a,uint32(lA))=ol
*_i64(a,uint32(lI))=base.I64_rotl(ol^fW,f)
fY=base.I64_rotl(fQ^fl,f)
fZ=fY+fK+fY&t*(fK<<(uint(f)%64)&s)
f0=base.I64_rotl(fZ^fu,aa)
f1=fT+fA+fT&t*(fA<<(uint(f)%64)&s)
f2=f0+f1+f0&t*(f1<<(uint(f)%64)&s)
f3=base.I64_rotl(f2^fY,ab)
om=f3+fZ+f3&t*(fZ<<(uint(f)%64)&s)
f4=base.I64_rotl(om^f0,ac)
*_i64(a,uint32(lD))=f4
*_i64(a,uint32(lJ))=om
on=f4+f2+f4&t*(f2<<(uint(f)%64)&s)
*_i64(a,uint32(lH))=on
*_i64(a,uint32(lx))=base.I64_rotl(on^f3,f)
f5=base.I64_rotl(f1^fB,f)
f6=fm+f5+fm<<(uint(f)%64)&s*(f5&t)
f7=base.I64_rotl(f6^fL,aa)
f8=f7+fv+f7&t*(fv<<(uint(f)%64)&s)
f9=base.I64_rotl(f8^f5,ab)
oo=f9+f6+f9&t*(f6<<(uint(f)%64)&s)
ga=base.I64_rotl(oo^f7,ac)
*_i64(a,uint32(lK))=ga
*_i64(a,uint32(ly))=oo
op=f8+ga+ga&t*(f8<<(uint(f)%64)&s)
*_i64(a,uint32(lE))=op
*_i64(a,uint32(lF))=base.I64_rotl(f9^op,f)
lM=bx+128
if lM!=lw{bx=lM
goto T
}
by=0
U:G=L+1024+by
lN=G+392
gb= *_i64(a,uint32(lN))
lO=G+136
oq= *_i64(a,uint32(lO))
g=1
u=8589934590
v=4294967295
gc=gb+oq+oq<<(uint(g)%64)&u*(gb&v)
lP=G+904
qT= *_i64(a,uint32(lP))
ad=32
gd=base.I64_rotl(gc^qT,ad)
lQ=G+648
or= *_i64(a,uint32(lQ))
ge=gd+or+or<<(uint(g)%64)&u*(gd&v)
ae=40
gf=base.I64_rotl(ge^gb,ae)
gg=gf+gc+gf&v*(gc<<(uint(g)%64)&u)
af=48
gh=base.I64_rotl(gg^gd,af)
lR=G+264
gi= *_i64(a,uint32(lR))
lS=G+8
os= *_i64(a,uint32(lS))
gj=gi+os+os<<(uint(g)%64)&u*(gi&v)
lT=G+776
qU= *_i64(a,uint32(lT))
gk=base.I64_rotl(gj^qU,ad)
lU=G+520
ot= *_i64(a,uint32(lU))
gl=gk+ot+ot<<(uint(g)%64)&u*(gk&v)
gm=base.I64_rotl(gl^gi,ae)
gn=gm+gj+gm&v*(gj<<(uint(g)%64)&u)
gp=base.I64_rotl(gn^gk,af)
gq=gp+gl+gp&v*(gl<<(uint(g)%64)&u)
gr=base.I64_rotl(gq^gm,g)
lV=G+256
gs= *_i64(a,uint32(lV))
ou= *_i64(a,uint32(G))
gt=gs+ou+ou<<(uint(g)%64)&u*(gs&v)
lW=G+768
qV= *_i64(a,uint32(lW))
gu=base.I64_rotl(gt^qV,ad)
lX=G+512
ov= *_i64(a,uint32(lX))
gv=gu+ov+ov<<(uint(g)%64)&u*(gu&v)
gw=base.I64_rotl(gv^gs,ae)
gx=gw+gt+gw&v*(gt<<(uint(g)%64)&u)
gy=gr+gx+gr&v*(gx<<(uint(g)%64)&u)
gz=base.I64_rotl(gh^gy,ad)
lY=G+384
gA= *_i64(a,uint32(lY))
lZ=128
l2=G+lZ
ow= *_i64(a,uint32(l2))
gB=gA+ow+ow<<(uint(g)%64)&u*(gA&v)
l3=G+896
qW= *_i64(a,uint32(l3))
gC=base.I64_rotl(gB^qW,ad)
l4=G+640
ox= *_i64(a,uint32(l4))
gD=gC+ox+ox<<(uint(g)%64)&u*(gC&v)
gE=base.I64_rotl(gD^gA,ae)
gF=gE+gB+gE&v*(gB<<(uint(g)%64)&u)
gG=base.I64_rotl(gF^gC,af)
gH=gG+gD+gG&v*(gD<<(uint(g)%64)&u)
gI=gz+gH+gz&v*(gH<<(uint(g)%64)&u)
gJ=base.I64_rotl(gI^gr,ae)
oy=gJ+gy+gJ&v*(gy<<(uint(g)%64)&u)
*_i64(a,uint32(G))=oy
gK=base.I64_rotl(oy^gz,af)
*_i64(a,uint32(lP))=gK
oz=gK+gI+gK&v*(gI<<(uint(g)%64)&u)
*_i64(a,uint32(l4))=oz
*_i64(a,uint32(lR))=base.I64_rotl(gJ^oz,g)
gL=gh+ge+gh&v*(ge<<(uint(g)%64)&u)
gM=base.I64_rotl(gH^gE,g)
gN=gM+gn+gM&v*(gn<<(uint(g)%64)&u)
gO=base.I64_rotl(gx^gu,af)
gP=base.I64_rotl(gN^gO,ad)
gQ=gL+gP+gL<<(uint(g)%64)&u*(gP&v)
gR=base.I64_rotl(gQ^gM,ae)
oA=gR+gN+gR&v*(gN<<(uint(g)%64)&u)
gS=base.I64_rotl(oA^gP,af)
*_i64(a,uint32(lW))=gS
*_i64(a,uint32(lS))=oA
oB=gS+gQ+gS&v*(gQ<<(uint(g)%64)&u)
*_i64(a,uint32(lQ))=oB
*_i64(a,uint32(lY))=base.I64_rotl(oB^gR,g)
gT=base.I64_rotl(gL^gf,g)
gU=gT+gF+gT&v*(gF<<(uint(g)%64)&u)
gV=base.I64_rotl(gU^gp,ad)
gW=gO+gv+gO&v*(gv<<(uint(g)%64)&u)
gX=gV+gW+gV&v*(gW<<(uint(g)%64)&u)
gY=base.I64_rotl(gX^gT,ae)
oC=gY+gU+gY&v*(gU<<(uint(g)%64)&u)
gZ=base.I64_rotl(oC^gV,af)
*_i64(a,uint32(lT))=gZ
*_i64(a,uint32(l2))=oC
oD=gZ+gX+gZ&v*(gX<<(uint(g)%64)&u)
*_i64(a,uint32(lX))=oD
*_i64(a,uint32(lN))=base.I64_rotl(oD^gY,g)
g0=base.I64_rotl(gW^gw,g)
g1=gg+g0+gg<<(uint(g)%64)&u*(g0&v)
g2=base.I64_rotl(g1^gG,ad)
g3=g2+gq+g2&v*(gq<<(uint(g)%64)&u)
g4=base.I64_rotl(g3^g0,ae)
oE=g4+g1+g4&v*(g1<<(uint(g)%64)&u)
g5=base.I64_rotl(oE^g2,af)
*_i64(a,uint32(l3))=g5
*_i64(a,uint32(lO))=oE
oF=g3+g5+g5&v*(g3<<(uint(g)%64)&u)
*_i64(a,uint32(lU))=oF
*_i64(a,uint32(lV))=base.I64_rotl(g4^oF,g)
l5=by+16
if l5!=lZ{by=l5
goto U
}
base.MemoryCopy(m,aX,L,int32(1024))
a4= -1024
V:a5=a4+aX
bz=1024
l6=a5+bz
qX= *_i64(a,uint32(l6))
a6=L+bz+a4
qY= *_i64(a,uint32(a6+bz))
*_i64(a,uint32(l6))=qX^qY
l7=1032
l8=a5+l7
qZ= *_i64(a,uint32(l8))
q0= *_i64(a,uint32(a6+l7))
*_i64(a,uint32(l8))=qZ^q0
l9=1040
ma=a5+l9
q1= *_i64(a,uint32(ma))
q2= *_i64(a,uint32(a6+l9))
*_i64(a,uint32(ma))=q1^q2
mb=1048
mc=a5+mb
q3= *_i64(a,uint32(mc))
q4= *_i64(a,uint32(a6+mb))
*_i64(a,uint32(mc))=q3^q4
md=a4+32
if md!=0{a4=md
goto V
}
m.G0=L+2048
goto e
goto e
}
func Fn36986(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var cV,cW,f,ao,n,o,cX,cY,p,q,cZ,ae,e,r,s,c0 int64
var L,c1,ap,t,u,c2,c3,P,v,c4,c5,af,w,x,c6,y int64
var c7,c8,z,A,c9,da,B,db,dc,C,dd,de,D,E,df,dg int64
var F,G,aL,c,aM,a,aN,aO,d,dh,di,H,I,dj,dk,J int64
var K,aP,aQ,aR,aS,aT,Q,g,aU,aV,aW,aX,R,h,S,i int64
var aY,aZ,a0,a1,T,j,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int64
var U,bc,bd,k,be,V,l,bf,bg,bh,bi,bj,bk,W,bl,bm int64
var bn,bo,bp,bq,br,bs,bt,bu,bv,X,bw,bx,by,bz,bA,bB int64
var bC,bD,Y,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,Z,aa,bO int64
var bP,bQ,bR,bS,bT,ab,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int64
var ac,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci int64
var cj,ck,cl,cm,cn,co,cp,cq,cr,aw,ad,aq,dl,ag,cs,dm int64
var dn,ct,ax,do,ar,ay,dp,cu,cv,dq,ah,cw,dr,ds,cx,cy int64
var dt,ai,du,cz,dv,cA,dw,as,dx,dy,aj,dz,dA,dB,at,dC int64
var dD,au,dE,dF,ak,dG,dH,dI,av,dJ,dK,cB,az,dL,dM,dN int64
var dO int64
var aA,cC,aB,cD,cE,al,O,aC,cF,am,cG,aD,cH,cI,an,aE int32
var cJ,N,aF,cK,aG,aH,aI,cL,cM,cN,cO,cP,cQ,cR,aJ,aK int32
var cS,cT,dP,dQ,cU int32
cV=int64(*(*uint16)(unsafe.Add(b,uint32(l2))))
aA=2
cC=l2+aA
cW=int64(*(*uint8)(unsafe.Add(b,uint32(cC))))
f=16
ao=2031616
n=cV|cW<<(uint(f)%64)&ao
aB=23
cD=l1+aB
cE= *(*int32)(unsafe.Add(b,uint32(cD)))
al=5
O=2097151
o=base.I64_extend_i32_u(int32(uint32(cE)>>(uint(al)%32))&O)
aC=21
cX=int64(*(*uint16)(unsafe.Add(b,uint32(l1+aC))))
cY=int64(*(*uint8)(unsafe.Add(b,uint32(cD))))
p=cX|cY<<(uint(f)%64)&ao
cF= *(*int32)(unsafe.Add(b,uint32(cC)))
q=base.I64_extend_i32_u(int32(uint32(cF)>>(uint(al)%32))&O)
am=7
cG=l2+am
cZ=int64(*(*uint32)(unsafe.Add(b,uint32(cG))))
ae=7
e=2097151
r=int64(uint64(cZ)>>(uint(ae)%64))&e
aD=15
cH=l1+aD
cI= *(*int32)(unsafe.Add(b,uint32(cH)))
an=6
s=base.I64_extend_i32_u(int32(uint32(cI)>>(uint(an)%32))&O)
aE=10
cJ= *(*int32)(unsafe.Add(b,uint32(l1+aE)))
N=24
aF=14
c0=int64(*(*uint8)(unsafe.Add(b,uint32(l1+aF))))
L=8
c1=int64(*(*uint8)(unsafe.Add(b,uint32(cH))))
ap=1
t=int64(uint64(base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(N)%32)))|c0<<(uint(L)%64)|c1<<(uint(f)%64))>>(uint(ap)%64))&e
cK= *(*int32)(unsafe.Add(b,uint32(l2+aE)))
aG=4
u=base.I64_extend_i32_u(int32(uint32(cK)>>(uint(aG)%32))&O)
c2=int64(*(*uint8)(unsafe.Add(b,uint32(l2+an))))
c3=int64(*(*uint8)(unsafe.Add(b,uint32(cG))))
P=2
v=int64(uint64(base.I64_extend_i32_u(int32(uint32(cF)>>(uint(N)%32)))|c2<<(uint(L)%64)|c3<<(uint(f)%64))>>(uint(P)%64))&e
aH=19
c4=int64(*(*uint8)(unsafe.Add(b,uint32(l1+aH))))
aI=20
c5=int64(*(*uint8)(unsafe.Add(b,uint32(l1+aI))))
af=3
w=int64(uint64(base.I64_extend_i32_u(int32(uint32(cI)>>(uint(N)%32)))|c4<<(uint(L)%64)|c5<<(uint(f)%64))>>(uint(af)%64))
cL=l2+aD
cM= *(*int32)(unsafe.Add(b,uint32(cL)))
x=base.I64_extend_i32_u(int32(uint32(cM)>>(uint(an)%32))&O)
cN=l1+am
c6=int64(*(*uint32)(unsafe.Add(b,uint32(cN))))
y=int64(uint64(c6)>>(uint(ae)%64))&e
c7=int64(*(*uint8)(unsafe.Add(b,uint32(l2+aF))))
c8=int64(*(*uint8)(unsafe.Add(b,uint32(cL))))
z=int64(uint64(base.I64_extend_i32_u(int32(uint32(cK)>>(uint(N)%32)))|c7<<(uint(L)%64)|c8<<(uint(f)%64))>>(uint(ap)%64))&e
A=base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(aG)%32))&O)
c9=int64(*(*uint8)(unsafe.Add(b,uint32(l2+aH))))
da=int64(*(*uint8)(unsafe.Add(b,uint32(l2+aI))))
B=int64(uint64(base.I64_extend_i32_u(int32(uint32(cM)>>(uint(N)%32)))|c9<<(uint(L)%64)|da<<(uint(f)%64))>>(uint(af)%64))
cO=l1+aA
cP= *(*int32)(unsafe.Add(b,uint32(cO)))
db=int64(*(*uint8)(unsafe.Add(b,uint32(l1+an))))
dc=int64(*(*uint8)(unsafe.Add(b,uint32(cN))))
C=int64(uint64(base.I64_extend_i32_u(int32(uint32(cP)>>(uint(N)%32)))|db<<(uint(L)%64)|dc<<(uint(f)%64))>>(uint(P)%64))&e
dd=int64(*(*uint16)(unsafe.Add(b,uint32(l2+aC))))
cQ=l2+aB
de=int64(*(*uint8)(unsafe.Add(b,uint32(cQ))))
D=dd|de<<(uint(f)%64)&ao
E=base.I64_extend_i32_u(int32(uint32(cP)>>(uint(al)%32))&O)
df=int64(*(*uint16)(unsafe.Add(b,uint32(l1))))
dg=int64(*(*uint8)(unsafe.Add(b,uint32(cO))))
F=df|dg<<(uint(f)%64)&ao
cR= *(*int32)(unsafe.Add(b,uint32(cQ)))
G=base.I64_extend_i32_u(int32(uint32(cR)>>(uint(al)%32))&O)
aL=p*n+w*q+r*t+u*A+s*v+x*C+z*y+B*E+D*F
c= -1048576
aM=aL-c
a=21
aN=n*o+p*q+r*s+t*u+v*w+x*y+z*A+B*C+D*E+F*G+int64(uint64(aM)>>(uint(a)%64))
aO=aN-c
d= -2097152
aJ=27
dh=int64(*(*uint8)(unsafe.Add(b,uint32(l2+aJ))))
aK=28
cS=l2+aK
di=int64(*(*uint8)(unsafe.Add(b,uint32(cS))))
H=int64(uint64(base.I64_extend_i32_u(int32(uint32(cR)>>(uint(N)%32)))|dh<<(uint(L)%64)|di<<(uint(f)%64))>>(uint(P)%64))&e
cT=l1+aK
dP= *(*int32)(unsafe.Add(b,uint32(cT)))
I=base.I64_extend_i32_u(int32(uint32(dP)>>(uint(am)%32)))
dj=int64(*(*uint8)(unsafe.Add(b,uint32(l1+aJ))))
dk=int64(*(*uint8)(unsafe.Add(b,uint32(cT))))
J=int64(uint64(base.I64_extend_i32_u(int32(uint32(cE)>>(uint(N)%32)))|dj<<(uint(L)%64)|dk<<(uint(f)%64))>>(uint(P)%64))&e
dQ= *(*int32)(unsafe.Add(b,uint32(cS)))
K=base.I64_extend_i32_u(int32(uint32(dQ)>>(uint(am)%32)))
aP=o*K+G*I+H*J
aQ=aP-c
aR=H*I+J*K+int64(uint64(aQ)>>(uint(a)%64))
aS=aR-c
aT=562949951324160
Q=aR-aS&aT
g=666643
aU=o*G+B*I+D*J+w*K+p*H
aV=aU-c
aW=D*I+G*J+p*K+o*H+int64(uint64(aV)>>(uint(a)%64))
aX=aW-c
R=aP-aQ&aT+int64(uint64(aX)>>(uint(a)%64))
h=470296
S=aW-aX&d
i=654183
aY=z*I+x*J+o*B+w*G+p*D+t*K+s*H
aZ=aY-c
a0=B*J+x*I+p*G+o*D+s*K+w*H+int64(uint64(aZ)>>(uint(a)%64))
a1=a0-c
T=aU-aV&d+int64(uint64(a1)>>(uint(a)%64))
j= -997805
a2=n*s+q*t+r*y+u*C+v*A+x*F+z*E
a3=a2-c
a4=n*w+s*q+r*A+u*y+t*v+x*E+z*C+B*F+int64(uint64(a3)>>(uint(a)%64))
a5=a4-c
a6=aL+int64(uint64(a5)>>(uint(a)%64))-aM&d+R*g+S*h+T*i
a7=a6-c
a8=aN-aO&d+Q*g+R*h+S*i+T*j+a7>>(uint(a)%64)
a9=a8-c
ba=I*K
bb=ba-c
U=ba-bb&2251799811588096+int64(uint64(aS)>>(uint(a)%64))
bc=n*J+o*q+r*w+s*u+p*v+x*A+z*t+y*B+G*E+C*D+H*F
bd=bc-c
k=136657
be=U*g+int64(uint64(aO)>>(uint(a)%64))+Q*h+bc+R*i+S*j-bd&d+T*k
V=int64(uint64(bb)>>(uint(a)%64))
l= -683901
bf=u*J+r*I+p*x+o*z+w*B+t*G+s*D+y*K+A*H
bg=bf-c
bh=o*x+u*I+z*J+p*B+s*G+w*D+A*K+t*H+int64(uint64(bg)>>(uint(a)%64))
bi=bh-c
bj=aY+V*l-aZ&d+int64(uint64(bi)>>(uint(a)%64))
bk=bj-c
W=a0-a1&d+bk>>(uint(a)%64)
bl=be-c
bm=a9>>(uint(a)%64)+be+W*l-bl&d
bn=bm-c
bo=o*r+q*I+p*u+v*J+s*x+w*z+t*B+y*G+A*D+E*K+C*H
bp=bo-c
bq=o*u+r*J+v*I+w*x+p*z+s*B+A*G+t*D+C*K+y*H+int64(uint64(bp)>>(uint(a)%64))
br=bq-c
bs=bf+V*j+U*k+Q*l-bg&d+int64(uint64(br)>>(uint(a)%64))
bt=bs-c
bu=U*l+V*k+bh-bi&d+bt>>(uint(a)%64)
bv=bu-c
X=bj-bk&d+bv>>(uint(a)%64)
bw=n*A+q*y+r*E+u*F+v*C
bx=bw-c
by=n*t+q*A+r*C+u*E+v*y+z*F+int64(uint64(bx)>>(uint(a)%64))
bz=by-c
bA=a2-a3&d+int64(uint64(bz)>>(uint(a)%64))+T*g
bB=bA-c
bC=a4-a5&d+S*g+T*h+bB>>(uint(a)%64)
bD=bC-c
Y=bu-bv&d
bE=a6-a7&d+bD>>(uint(a)%64)+W*j+X*k+Y*l
bF=bE-c
bG=a8-a9&d+W*k+X*l+bF>>(uint(a)%64)
bH=bG-c
bI=n*I+q*J+p*r+u*w+o*v+x*t+s*z+A*B+C*G+y*D+F*K+H*E+int64(uint64(bd)>>(uint(a)%64))
bJ=bI-c
bK=U*i+V*h+Q*j+bo+R*k+S*l-bp&d+int64(uint64(bJ)>>(uint(a)%64))
bL=bK-c
bM=U*j+V*i+Q*k+R*l+bq-br&d+bL>>(uint(a)%64)
bN=bM-c
Z=bs-bt&d+bN>>(uint(a)%64)
aa=bM-bN&d
bO=bA-bB&d+W*h+X*i+Y*j+Z*k+aa*l
bP=bO-c
bQ=bC-bD&d+W*i+X*j+Y*k+Z*l+bP>>(uint(a)%64)
bR=bQ-c
bS=U*h+V*g+Q*i+R*j+S*k+bI+T*l-bJ&d+bl>>(uint(a)%64)
bT=bS-c
ab=bK-bL&d+bT>>(uint(a)%64)
bU=n*C+q*E+v*F
bV=bU-c
bW=n*y+q*C+r*F+v*E+int64(uint64(bV)>>(uint(a)%64))
bX=bW-c
bY=bw-bx&d+int64(uint64(bX)>>(uint(a)%64))+X*g+Y*h+ab*k+Z*i+aa*j
bZ=bY-c
b0=by-bz&d+W*g+X*h+Y*i+ab*l+Z*j+aa*k+bZ>>(uint(a)%64)
b1=b0-c
b2=bS-bT&d+bn>>(uint(a)%64)
b3=b2-c
ac=b3>>(uint(a)%64)
b4=n*F
b5=b4-c
b6=q*F+n*E+int64(uint64(b5)>>(uint(a)%64))
b7=b6-c
b8=35184369991680
b9=bU+int64(uint64(b7)>>(uint(a)%64))-bV&b8+ab*i+Z*g+aa*h
ca=b9-c
cb=bW-bX&d+Y*g+ab*j+Z*h+aa*i+ca>>(uint(a)%64)
cc=cb-c
cd=b4-b5&8796090925056+ab*g
ce=cd-c
cf=b6-b7&b8+ab*h+aa*g+ce>>(uint(a)%64)
cg=cf-c
ch=cd-ce&d+ac*g
ci=cf+ac*h-cg&d+ch>>(uint(a)%64)
cj=b9+ac*i-ca&d+cg>>(uint(a)%64)+ci>>(uint(a)%64)
ck=cb+ac*j-cc&d+cj>>(uint(a)%64)
cl=bY+ac*k-bZ&d+cc>>(uint(a)%64)+ck>>(uint(a)%64)
cm=b0+ac*l-b1&d+cl>>(uint(a)%64)
cn=bO-bP&d+b1>>(uint(a)%64)+cm>>(uint(a)%64)
co=bQ-bR&d+cn>>(uint(a)%64)
cp=bE-bF&d+bR>>(uint(a)%64)+co>>(uint(a)%64)
cq=bG-bH&d+cp>>(uint(a)%64)
cr=bm-bn&d+bH>>(uint(a)%64)+cq>>(uint(a)%64)
aw=cr>>(uint(a)%64)+(b2-b3&d)
ad=aw>>(uint(a)%64)
aq=ad*g+ch&e
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(aq)
cU=1
dl=int64(uint64(aq)>>(uint(L)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+cU)))=uint8(dl)
ag=ad*h+ci&e+aq>>(uint(a)%64)
cs=11
dm=int64(uint64(ag)>>(uint(cs)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+aG)))=uint8(dm)
dn=int64(uint64(ag)>>(uint(af)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+3)))=uint8(dn)
ct=31
ax=5
do=int64(uint64(aq)>>(uint(f)%64))&ct|ag<<(uint(ax)%64)
*(*uint8)(unsafe.Add(b,uint32(l0+aA)))=uint8(do)
ar=ad*i+cj&e+ag>>(uint(a)%64)
ay=6
dp=int64(uint64(ar)>>(uint(ay)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+an)))=uint8(dp)
cu=1572864
cv=19
dq=ar<<(uint(P)%64)|int64(uint64(ag&cu)>>(uint(cv)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+al)))=uint8(dq)
ah=ad*j+ck&e+ar>>(uint(a)%64)
cw=9
dr=int64(uint64(ah)>>(uint(cw)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+9)))=uint8(dr)
ds=int64(uint64(ah)>>(uint(ap)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+8)))=uint8(ds)
cx=2080768
cy=14
dt=ah<<(uint(ae)%64)|int64(uint64(ar&cx)>>(uint(cy)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+am)))=uint8(dt)
ai=ad*k+cl&e+ah>>(uint(a)%64)
du=int64(uint64(ai)>>12)
*(*uint8)(unsafe.Add(b,uint32(l0+12)))=uint8(du)
cz=4
dv=int64(uint64(ai)>>(uint(cz)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+11)))=uint8(dv)
cA=17
dw=ai<<(uint(cz)%64)|int64(uint64(ah&1966080)>>(uint(cA)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+aE)))=uint8(dw)
as=ad*l+cm&e+ai>>(uint(a)%64)
dx=int64(uint64(as)>>(uint(ae)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+aF)))=uint8(dx)
dy=as<<(uint(ap)%64)|int64(uint64(ai&1048576)>>20)
*(*uint8)(unsafe.Add(b,uint32(l0+13)))=uint8(dy)
aj=cn&e+as>>(uint(a)%64)
dz=int64(uint64(aj)>>10)
*(*uint8)(unsafe.Add(b,uint32(l0+17)))=uint8(dz)
dA=int64(uint64(aj)>>(uint(P)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+16)))=uint8(dA)
dB=aj<<(uint(ay)%64)|int64(uint64(as&2064384)>>15)
*(*uint8)(unsafe.Add(b,uint32(l0+aD)))=uint8(dB)
at=co&e+aj>>(uint(a)%64)
dC=int64(uint64(at)>>13)
*(*uint8)(unsafe.Add(b,uint32(l0+aI)))=uint8(dC)
dD=int64(uint64(at)>>(uint(ax)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+aH)))=uint8(dD)
au=cp&e+at>>(uint(a)%64)
*(*uint8)(unsafe.Add(b,uint32(l0+aC)))=uint8(au)
dE=at<<(uint(af)%64)|int64(uint64(aj&1835008)>>18)
*(*uint8)(unsafe.Add(b,uint32(l0+18)))=uint8(dE)
dF=int64(uint64(au)>>(uint(L)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+22)))=uint8(dF)
ak=cq&e+au>>(uint(a)%64)
dG=int64(uint64(ak)>>(uint(cs)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+25)))=uint8(dG)
dH=int64(uint64(ak)>>(uint(af)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+N)))=uint8(dH)
dI=int64(uint64(au)>>(uint(f)%64))&ct|ak<<(uint(ax)%64)
*(*uint8)(unsafe.Add(b,uint32(l0+aB)))=uint8(dI)
av=cr&e+ak>>(uint(a)%64)
dJ=int64(uint64(av)>>(uint(ay)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+aJ)))=uint8(dJ)
dK=av<<(uint(P)%64)|int64(uint64(ak&cu)>>(uint(cv)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+26)))=uint8(dK)
cB=av>>(uint(a)%64)
az=cB+aw&e
dL=int64(uint64(az)>>(uint(cA)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+31)))=uint8(dL)
dM=int64(uint64(az)>>(uint(cw)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+30)))=uint8(dM)
dN=az<<(uint(ae)%64)|int64(uint64(av&cx)>>(uint(cy)%64))
*(*uint8)(unsafe.Add(b,uint32(l0+aK)))=uint8(dN)
dO=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(cB)+base.I32_wrap_i64(aw))>>(uint(cU)%32)))
*(*uint8)(unsafe.Add(b,uint32(l0+29)))=uint8(dO)
return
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
