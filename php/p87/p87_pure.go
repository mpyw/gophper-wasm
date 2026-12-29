//go:build !arm64 && !amd64

package p87
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p86"
"unsafe"
)
func Fn639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bj,df,dg,dh,e,bk,bl,N,bm,X,av,k,ae,bn,di,dj int32
var dk,af,dl,dm,aw,bo,s,O,bp,ax,ay,dn,bq,ag,do,dp int32
var az,dq,dr,ds,Y,dt,du,dv,br,dw,dx,dy,dz,dA,dB,dC int32
var bs,dD,bt,bu,dE,Z,bv,dF,bw,dG,dH,bx,dI,dJ,d,dK int32
var B,aA,by,bz,P,bA,bB,bC,E,bD,bE,bF,bG,aa,j,bH int32
var p,aB,v,dL,dM,ah,dN,dO,bI,dP,dQ,aC,bJ,dR,bK,dS int32
var bL,dT,bM,I,J,ai,l,aD,w,dU,dV,aj,dW,dX,bN,dY int32
var dZ,aE,bO,d0,bP,d1,bQ,d2,bR,t,G,d3,d4,d5,d6,aF int32
var bS,d7,d8,bT,Q,bU,bV,bW,bX,bY,bZ,b0,b1,d9,ea,H int32
var eb,b2,b3,ec,ed,b4,b5,ab,ee,ef,o,n,q,eg,b6,eh int32
var ei,b7,aG,aH,aI,aJ,ej,b8,aK,ek,b9,el,ca,em,cb,en int32
var aL,ak,aM,al,cc,eo,cd,ep,ce,eq,er,cf,es,aN,ac,am int32
var an,et,ao,eu,cg,ev,ew,ch,ex,ey,ci,ez,eA,cj,eB,eC int32
var ck,aO,cl,eD,eE,ad,eF,cm,eG,eH,eI,cn,eJ,co,eK,eL int32
var eM,eN,cp,eO,eP,eQ,eR,cq,cr,aP,aQ,eS,eT,eU,cs,aR int32
var aS,eV,eW,eX,aT,eY,ct,aU,aV,eZ,aW,e0,e1,e2,e3,aX int32
var e4,cu,aY,aZ,e5,a0,e6,e7,e8,e9,a1,fa,cv,fb,fc,cw int32
var a2,fd,cx,a3,a4,K,cy,a5,cz,fe,b,a6,x,ff,cA,a7 int32
var cB,fg,cC,a8,cD,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr int32
var fs,cE,a9,ft,fu,C,fv,R,fw,cF,fx,fy,fz,fA,fB,fC int32
var fD,fE,fF,cG,fG,fH,fI,fJ,fK,ba,cH,fL,fM,fN,ap,g int32
var cI,cJ,fO,fP,bb,cK,cL,cM,cN,cO,cP,f,F,cQ,y,fQ int32
var fR,aq,fS,fT,cR,fU,fV,bc,cS,fW,cT,fX,cU,cV,fY,S int32
var T,cW,z,fZ,f0,ar,f1,f2,cX,f3,f4,bd,cY,f5,cZ,f6 int32
var c0,c1,f7,U,i,c2,A,f8,f9,as,ga,gb,c3,gc,gd,be int32
var c4,ge,c5,gf,c6,gg,c7,L,V,r,gh,gi,u,gj,c8,gk int32
var gl,gm,gn,gp,gq,gr,bf,gs,gt,gu,gv,c9,bg,da,gw,gx int32
var gy,db,gz,at,dc,gA,W,bh,gB,bi,gC,dd,gD,gE,au,h int32
var de,gF,D,c int32
bj=0
df=m.G0
dg=m.G4
if df-dg<65536{goto Z
}
dh=m.G0
e=dh-32
m.G0=e
bk= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=bk-1
if bk<2{goto aa
}
bl=12
N=l4+bl
bm=8
X=l4+bm
av=e|bm
k=l0
ae=bj
e:bn=int32(*_u8(a,uint32(k)))
switch bn-118{case 0:goto ab
case 1:goto ac
case 2:goto ad
default:s=k
O=bn
}
ae:bp=O-121
if 31<uint32(bp){goto I
}
ax=int32(1)<<(uint(bp)%32)
if ax&86016==0{goto af
}
dB=int32(*_u8(a,uint32(s)+1))
dC=int32(*_u8(a,uint32(s)+2))
bs=1
dD=int32(*_u8(a,uint32(O)+uint32(_consts[0])))
bt=s+dD
bu=s+dB<<8+dC
dE=int32(*_u8(a,uint32(bu)))
if dE!=120{k=bt
ae=bs
goto e
}
Z=bu
bv=bt
ag:dF=Fn639(m,bv,l1,l2,l3,l4,l5,l6)
a=m.M
if dF==0{goto ah
}
bw=Z+3
dG=int32(*_u8(a,uint32(Z)+2))
dH=int32(*_u8(a,uint32(Z)+1))
bx=dG+(Z+dH<<8)
dI=int32(*_u8(a,uint32(bx)))
if dI==120{Z=bx
bv=bw
goto ag
}
k=bw
ae=bs
goto e
Z:base.Wasm_trap_unreachable()
for{}
a:m.G0=e+32
return c
aa:c=bj
goto a
ai:c=1
goto a
ad:af=k
aj:dl=int32(*_u8(a,uint32(af)+2))
dm=int32(*_u8(a,uint32(af)+1))
aw=dl+(af+dm<<8)
bo=int32(*_u8(a,uint32(aw)))
if bo==120{af=aw
goto aj
}
s=aw
O=bo
goto ae
ac:dj=int32(*_u8(a,uint32(k)+6))
dk=int32(*_u8(a,uint32(k)+5))
k=dj+(k+dk<<8)
goto e
ab:di=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
k=k+di
goto e
I:if O==0{goto ak
}
d=0
dK= *_i32(a,uint32(l3)+8)
B=int32(*_u8(a,uint32(s)))
*_i32(a,uint32(e)+4)=d
*_i32(a,uint32(e))=B
aA=s+1
if 64<uint32((B-33)&255){aa=B
j=aA
goto r
}
if 84<uint32(B){P=85
goto x
}
if 71<uint32(B){P=72
goto x
}
if 58<uint32(B){P=59
goto x
}
by=46
if uint32(B)<uint32(by){goto al
}
bz=by
am:P=bz
x:bA=B-P+33
bB=bA&255
bC=bB-39
if 6<uint32(bC){E=aA
goto J
}
if int32(1)<<(uint(bC)%32)&71==0{E=aA
goto J
}
E=s+3
J:bD=bB-35
if uint32(bD)<=6{goto an
}
ao:bE=base.B2i32(bA&255!=43)
ap: *_i32(a,uint32(e)+4)=bE
bF=29
switch P-46{case 0:ai=bF
l=E
goto s
case 1,2,3,4,5,6,7,8,9,10,11,12,14,15,16,17,18,19,20,21,22,23,24,25,27,28,29,30,31,32,33,34,35,36,37,38:aa=B
j=E
goto r
case 13:goto aq
case 26:goto ar
case 39:goto as
default:}
if P!=33{aa=B
j=E
goto r
}
bH=bF
at: *_i32(a,uint32(e))=bH
p=E
au:aB=p+1
v=int32(*_u8(a,uint32(p)))
if l1==0{I=v
J=aB
goto i
}
if uint32(v)<192{I=v
J=aB
goto i
}
if v&32==0{goto av
}
dM=int32(*_u8(a,uint32(aB)))
ah=dM&63
if v&16==0{goto aw
}
if v&8==0{goto ax
}
dQ=int32(*_u8(a,uint32(p)+4))
aC=63
bJ=dQ&aC
dR=int32(*_u8(a,uint32(p)+3))
bK=dR&aC
dS=int32(*_u8(a,uint32(p)+2))
bL=dS&aC
if v&4==0{goto ay
}
dT=int32(*_u8(a,uint32(p)+5))
bM=6
I=dT&63|(v<<30&1073741824|ah<<24|bL<<18|bK<<12|bJ<<(uint(bM)%32))
J=p+bM
i: *_i32(a,uint32(e)+12)= -1
*_i32(a,uint32(e)+8)=I
o=J
h:if o==0{c=d
goto a
}
n= *_i32(a,uint32(l4))
if n==29{a3=X
a4=e
K=av
cy=e|bl
goto K
}
q= *_i32(a,uint32(e))
if q==29{a3=av
a4=l4
K=X
cy=N
goto K
}
eg=base.B2i32(n==110)
if n==110{goto y
}
if q==110{goto y
}
if l1!=0{goto L
}
if n==111{goto y
}
if q!=111{goto L
}
y:if eg==0{goto az
}
aA:eh= *_i32(a,uint32(X))
aG=av
aH=q
aI=l5-eh
aJ=o
aB:switch aH-6{case 0:goto aC
case 1:b9=d
goto M
case 2:goto aD
case 3:ca=d
goto N
case 4:goto aE
case 5:cb=d
goto O
default:}
switch aH-110{case 0,1:goto aF
case 2:goto aG
default:c=d
goto a
}
af:if ax&9==0{goto aH
}
Y=0
dt= *_i32(a,uint32(l4)+4)
if dt==Y{c=Y
goto a
}
du=int32(*_u8(a,uint32(s)+2))
dv=int32(*_u8(a,uint32(s)+1))
br=s-(du|dv<<8)
dw=int32(*_u8(a,uint32(br)))
switch dw-127{case 0,1,6:goto aI
case 2,3:goto aJ
case 4,5:c=Y
goto a
case 7:goto aK
default:case 10,11,15,16:goto aL
}
P:dA=int32(*_u8(a,uint32(O)+uint32(_consts[0])))
k=s+dA
goto e
aH:if ax&-1073741824==0{goto I
}
ay=0
dn=int32(*_u8(a,uint32(s)+1))
bq=dn-133
if 4<uint32(bq){c=ay
goto a
}
if int32(1)<<(uint(bq)%32)&21==0{c=ay
goto a
}
ag=s+1
aM:do=int32(*_u8(a,uint32(ag)+2))
dp=int32(*_u8(a,uint32(ag)+1))
az=do+(ag+dp<<8)
dq=int32(*_u8(a,uint32(az)))
if dq==120{ag=az
goto aM
}
dr=Fn639(m,az+3,l1,l2,l3,l4,l5,l6)
a=m.M
if dr==0{c=ay
goto a
}
ds=int32(*_u8(a,uint32(O)+uint32(_consts[0])))
k=s+ds
goto e
aL:dz= *_i32(a,uint32(l3)+180)
if dz!=0{c=Y
goto a
}
goto P
aJ:dy=int32(*_u8(a,uint32(br)+3))
c=base.B2i32(ae==0)&base.B2i32(dy!=126)
goto a
aI:c=base.B2i32(ae==0)
goto a
aK:dx= *_i32(a,uint32(l4))
if uint32(dx-29)<2{goto P
}
c=Y
goto a
ah:c=0
goto a
ak:dJ= *_i32(a,uint32(l4)+4)
c=base.B2i32(dJ!=0)
goto a
aN:ee=int32(*_u8(a,uint32(j)+2))
*_i32(a,uint32(e)+8)=ee
ef=int32(*_u8(a,uint32(j)+3))
*_i32(a,uint32(e)+12)=ef
o=bV
goto h
t: *_i32(a,uint32(e)+8)=ab-j
o=ab
goto h
aO:b5=1
*_i32(a,uint32(e)+4)=b5
ab=H+b5
goto t
Q:o=b4
goto h
aP:b4=0
goto Q
R:eb=int32(*_u8(a,uint32(H)))
b2=eb-98
if 11<uint32(b2){ab=H
goto t
}
b3=int32(1)<<(uint(b2)%32)
if b3&1331!=0{goto aO
}
if b3&524!=0{goto aQ
}
ec=int32(*_u8(a,uint32(H)+2))
ed=int32(*_u8(a,uint32(H)+1))
*_i32(a,uint32(e)+4)=base.B2i32(ec|ed==0)
ab=H+5
goto t
aR:H=j+32
goto R
aS:d9=int32(*_u8(a,uint32(j)+1))
ea=int32(*_u8(a,uint32(j)))
H=d9+(j+ea<<8)-1
goto R
aT:bS=int32(*_u8(a,uint32(j)))
if bS!=10{goto aU
}
d8=int32(*_u8(a,uint32(j)+1))
bT=2
Q=d8<<(uint(bT)%32)
bU= *_i32(a,uint32(Q)+uint32(_consts[2]))
*_i32(a,uint32(e)+8)=bU
bV=j+bT
if bU== -1{goto l
}
bW= *_i32(a,uint32(Q)+uint32(_consts[3]))
*_i32(a,uint32(e)+12)=bW
if bW== -1{goto l
}
bX= *_i32(a,uint32(Q)+uint32(_consts[4]))
*_i32(a,uint32(e)+16)=bX
if bX== -1{goto l
}
bY= *_i32(a,uint32(Q)+uint32(_consts[5]))
*_i32(a,uint32(e)+20)=bY
if bY== -1{goto l
}
bZ= *_i32(a,uint32(Q)+uint32(_consts[6]))
*_i32(a,uint32(e)+24)=bZ
if bZ== -1{goto l
}
b0= *_i32(a,uint32(Q)+uint32(_consts[7]))
*_i32(a,uint32(e)+28)=b0
if b0!= -1{goto aN
}
l:if aa==16{goto aV
}
b1=31
aW: *_i32(a,uint32(e))=b1
o=bV
goto h
s: *_i32(a,uint32(e))=ai
aD=l+1
w=int32(*_u8(a,uint32(l)))
if l1==0{t=w
G=aD
goto j
}
if uint32(w)<192{t=w
G=aD
goto j
}
if w&32==0{goto aX
}
dV=int32(*_u8(a,uint32(aD)))
aj=dV&63
if w&16==0{goto aY
}
if w&8==0{goto aZ
}
dZ=int32(*_u8(a,uint32(l)+4))
aE=63
bO=dZ&aE
d0=int32(*_u8(a,uint32(l)+3))
bP=d0&aE
d1=int32(*_u8(a,uint32(l)+2))
bQ=d1&aE
if w&4==0{goto a0
}
d2=int32(*_u8(a,uint32(l)+5))
bR=6
t=d2&63|(w<<30&1073741824|aj<<24|bQ<<18|bP<<12|bO<<(uint(bR)%32))
G=l+bR
j: *_i32(a,uint32(e)+8)=t
if 128<=uint32(t){goto a1
}
a2:d3=int32(*_u8(a,uint32(dK+t)))
aF=d3
a3: *_i32(a,uint32(e)+12)=aF
if aF==t{goto a4
}
*_i32(a,uint32(e)+16)= -1
o=G
goto h
a5:ai=29
l=j
goto s
aq:bH=31
goto at
r:switch aa-6{case 0,1,2,3,4,5,6,7,11,12,13,14,15,16,17,18,19,20:b4=j
goto Q
default:goto aP
case 9,10:goto aT
case 23,25:p=j
goto au
case 24:goto a5
case 26:ai=31
l=j
goto s
case 104,105:goto aR
case 106:goto aS
}
al:bz=33
goto am
an:if int32(1)<<(uint(bD)%32)&67!=0{bE=0
goto ap
}
goto ao
as:bG=int32(*_u8(a,uint32(E)))
*_i32(a,uint32(e))=bG
aa=bG
j=E+1
goto r
ar:ai=31
l=E
goto s
av:dL=int32(*_u8(a,uint32(p)+1))
I=v<<6&1984|dL&63
J=p+2
goto i
aw:dN=int32(*_u8(a,uint32(p)+2))
I=dN&63|(v<<12&61440|ah<<6)
J=p+3
goto i
ax:dO=int32(*_u8(a,uint32(p)+3))
bI=63
dP=int32(*_u8(a,uint32(p)+2))
I=dO&bI|(v<<18&1835008|ah<<12|dP&bI<<6)
J=p+4
goto i
ay:I=v<<24&50331648|ah<<18|bL<<12|bK<<6|bJ
J=p+5
goto i
aX:dU=int32(*_u8(a,uint32(l)+1))
t=w<<6&1984|dU&63
G=l+2
goto j
aY:dW=int32(*_u8(a,uint32(l)+2))
t=dW&63|(w<<12&61440|aj<<6)
G=l+3
goto j
aZ:dX=int32(*_u8(a,uint32(l)+3))
bN=63
dY=int32(*_u8(a,uint32(l)+2))
t=dX&bN|(w<<18&1835008|aj<<12|dY&bN<<6)
G=l+4
goto j
a0:t=w<<24&50331648|aj<<18|bQ<<12|bP<<6|bO
G=l+5
goto j
S:d4=int32(*_u16(a,uint32(int32(uint32(t)>>6)&33554430)+uint32(_consts[8])))
d5=int32(*_u16(a,uint32(d4<<8+10300960+t&127<<1)))
d6= *_i32(a,uint32(d5*12)+uint32(_consts[9]))
aF=d6+t
goto a3
a1:if l1|l2!=0{goto S
}
if 255<uint32(t){goto S
}
goto a2
a4: *_i32(a,uint32(e)+12)= -1
o=G
goto h
aU: *_i32(a,uint32(e)+8)=bS
d7=int32(*_u8(a,uint32(j)+1))
*_i32(a,uint32(e)+12)=d7
o=j+2
goto h
aV:b1=29
goto aW
aQ:ab=H+1
goto t
u:goto ai
g:if D==3{k=o
goto e
}
goto u
K:if e==a4{goto a6
}
a5=l5
a7:cz=K+4
fe= *_i32(a,uint32(a3))
b=fe
a6=a3
a8:x= *_i32(a,uint32(a4))
switch x-6{case 0:goto a9
case 1:goto ba
case 2:goto bb
case 3:goto bc
case 4:goto bd
case 5:goto be
default:c=d
goto a
case 9,10:goto bf
case 11,15:goto bg
case 12:goto bh
case 13:goto bi
case 14:goto bj
case 17,19:goto bk
case 18:goto b
case 23:goto bl
case 25:goto bm
case 104:goto bn
case 105:goto bo
case 106:goto bp
}
L:if uint32(n-15)<=1{goto bq
}
if 16<uint32(n-6){c=d
goto a
}
if 20<uint32(q-6){c=d
goto a
}
fb=int32(*_u8(a,uint32(n*21+q)+uint32(_consts[10])))
if fb==0{c=d
goto a
}
fc= *_i32(a,uint32(e)+4)
if fc!=0{goto br
}
cw=1
bs:D=cw
goto g
bt:ei= *_i32(a,uint32(e)+8)
if l4==e{goto bu
}
b7=l5
bv:aG=X
aH=n
aI=o-ei
aJ=b7
goto aB
az:b6=0
if base.B2i32(l1==b6)&base.B2i32(n==111)==b6{goto bt
}
goto aA
bu:b7=o
goto bv
T:eB= *_i32(a,uint32(e)+4)
if eB!=0{k=o
goto e
}
goto u
z:ac=0
am=ac
bw:an=am+aN
et=int32(*_u8(a,uint32(an)))
ao=am+aI
eu=int32(*_u8(a,uint32(ao)))
if et&eu!=0{c=ac
goto a
}
cg=1
ev=int32(*_u8(a,uint32(an+cg)))
ew=int32(*_u8(a,uint32(ao+cg)))
if ev&ew!=0{c=ac
goto a
}
ch=2
ex=int32(*_u8(a,uint32(an+ch)))
ey=int32(*_u8(a,uint32(ao+ch)))
if ex&ey!=0{c=ac
goto a
}
ci=3
ez=int32(*_u8(a,uint32(an+ci)))
eA=int32(*_u8(a,uint32(ao+ci)))
if ez&eA!=0{c=ac
goto a
}
cj=am+4
if cj!=32{am=cj
goto bw
}
goto T
aF:es= *_i32(a,uint32(aG))
aN=aJ-es
goto z
A:if aL==0{aN=ak
goto z
}
aM=0
al=aM
bx:cc=al+aI
eo=int32(*_u8(a,uint32(cc)))
cd=al+ak
ep=int32(*_u8(a,uint32(cd)))
if eo&(ep^-1)!=0{c=aM
goto a
}
ce=1
eq=int32(*_u8(a,uint32(cc+ce)))
er=int32(*_u8(a,uint32(cd+ce)))
if eq&(er^-1)!=0{c=aM
goto a
}
cf=al+2
if cf!=32{al=cf
goto bx
}
goto T
O:en= *_i32(a,uint32(l3)+12)
aL=cb
ak=en+160
goto A
aE:cb=1
goto O
N:em= *_i32(a,uint32(l3)+12)
aL=ca
ak=em
goto A
aD:ca=1
goto N
M:el= *_i32(a,uint32(l3)+12)
aL=b9
ak=el- -64
goto A
aC:b9=1
goto M
aG:ej= *_i32(a,uint32(aG))
b8=aJ-ej
aK=int32(*_u8(a,uint32(b8)+2))
if aK&4!=0{c=d
goto a
}
if aK&2!=0{aN=b8+3
goto z
}
ek= *_i32(a,uint32(e)+4)
if ek!=0{k=o
goto e
}
c=(aK^ -1)&1
goto a
B:if a2!=cl{c=d
goto a
}
fd= *_i32(a,uint32(e)+4)
if fd!=0{goto by
}
cx=1
bz:D=cx
goto g
bq:if q==24{goto bA
}
if 1<uint32(q-15){c=d
goto a
}
ck=16
aO=base.B2i32(q==ck)
cl=base.B2i32(n==ck)
eD= *_i32(a,uint32(e)+8)
eE= *_i32(a,uint32(X))
ad=int32(*_u8(a,uint32(eD+eE*14)+uint32(_consts[11])))
switch ad-1{case 0:goto bB
case 1:goto bC
case 2:goto bD
case 3:goto bE
case 4:goto bF
case 5,6,7:goto bG
case 8,9,10:goto bH
case 11,12,13:goto bI
case 14,15,16:goto bJ
default:c=d
goto a
}
bA:eC= *_i32(a,uint32(e)+4)
if eC!=0{k=o
goto e
}
goto u
bJ:if n!=16{c=d
goto a
}
aY=0
aZ=ad<<2+10245426
e5=int32(*_u8(a,uint32(aZ-60)))
a0= *_i32(a,uint32(N))
e6=int32(*_u8(a,uint32(e5*30+a0)+uint32(_consts[12])))
if e6==aY{a1=aY
goto C
}
e7=int32(*_u8(a,uint32(aZ-59)))
e8=int32(*_u8(a,uint32(e7*30+a0)+uint32(_consts[12])))
if e8==0{a1=aY
goto C
}
e9=int32(*_u8(a,uint32(aZ-57)))
if a0!=e9{a1=1
goto C
}
c=d
goto a
bI:if q!=16{c=d
goto a
}
aU=0
aV=ad<<2+10245426
eZ=int32(*_u8(a,uint32(aV-48)))
aW= *_i32(a,uint32(e)+12)
e0=int32(*_u8(a,uint32(eZ*30+aW)+uint32(_consts[12])))
if e0==aU{aX=aU
goto D
}
e1=int32(*_u8(a,uint32(aV-47)))
e2=int32(*_u8(a,uint32(e1*30+aW)+uint32(_consts[12])))
if e2==0{aX=aU
goto D
}
e3=int32(*_u8(a,uint32(aV-45)))
if aW!=e3{aX=1
goto D
}
c=d
goto a
bH:if n!=16{c=d
goto a
}
cs=0
aR= *_i32(a,uint32(N))
aS=ad<<2+10245426
eV=int32(*_u8(a,uint32(aS-36)))
if aR==eV{aT=cs
goto E
}
eW=int32(*_u8(a,uint32(aS-35)))
if aR==eW{aT=cs
goto E
}
eX=int32(*_u8(a,uint32(aS-34)))
if aR!=eX{aT=1
goto E
}
c=d
goto a
bG:if q!=16{c=d
goto a
}
cr=0
aP= *_i32(a,uint32(e)+12)
aQ=ad<<2+10245426
eS=int32(*_u8(a,uint32(aQ-24)))
if aP==eS{a2=cr
goto B
}
eT=int32(*_u8(a,uint32(aQ-23)))
if aP==eT{a2=cr
goto B
}
eU=int32(*_u8(a,uint32(aQ-22)))
if aP!=eU{a2=1
goto B
}
c=d
goto a
bF:if n!=16{c=d
goto a
}
eO= *_i32(a,uint32(N))
eP= *_i32(a,uint32(e)+12)
eQ=int32(*_u8(a,uint32(eO+eP*30)+uint32(_consts[12])))
if eQ!=base.B2i32(n==q){c=d
goto a
}
eR= *_i32(a,uint32(e)+4)
if eR!=0{goto bK
}
cq=1
bL:D=cq
goto g
bE:if q!=16{c=d
goto a
}
eK= *_i32(a,uint32(e)+12)
eL= *_i32(a,uint32(N))
eM=int32(*_u8(a,uint32(eK+eL*30)+uint32(_consts[12])))
if eM!=base.B2i32(n==q){c=d
goto a
}
eN= *_i32(a,uint32(e)+4)
if eN!=0{goto bM
}
cp=1
bN:D=cp
goto g
bD:if n==q{c=d
goto a
}
eJ= *_i32(a,uint32(e)+4)
if eJ!=0{goto bO
}
co=1
bP:D=co
goto g
bC:eG= *_i32(a,uint32(N))
eH= *_i32(a,uint32(e)+12)
if base.B2i32(n==q)^base.B2i32(eG==eH)==0{c=d
goto a
}
eI= *_i32(a,uint32(e)+4)
if eI!=0{goto bQ
}
cn=1
bR:D=cn
goto g
bB:if n!=16{c=d
goto a
}
if aO==0{c=d
goto a
}
eF= *_i32(a,uint32(e)+4)
if eF!=0{goto bS
}
cm=1
bT:D=cm
goto g
bS:cm=3
goto bT
bQ:cn=3
goto bR
bO:co=3
goto bP
bM:cp=3
goto bN
bK:cq=3
goto bL
E:if aT!=aO{c=d
goto a
}
eY= *_i32(a,uint32(e)+4)
if eY!=0{goto bU
}
ct=1
bV:D=ct
goto g
bU:ct=3
goto bV
D:if aX!=cl{c=d
goto a
}
e4= *_i32(a,uint32(e)+4)
if e4!=0{goto bW
}
cu=1
bX:D=cu
goto g
bW:cu=3
goto bX
C:if a1!=aO{c=d
goto a
}
fa= *_i32(a,uint32(e)+4)
if fa!=0{goto bY
}
cv=1
bZ:D=cv
goto g
bY:cv=3
goto bZ
br:cw=3
goto bs
by:cx=3
goto bz
a6:a5=o
goto a7
b0:gF= *_i32(a,uint32(e)+4)
if gF!=0{k=o
goto e
}
goto u
b:de= *_i32(a,uint32(a6)+4)
if de!= -1{b=de
a6=a6+4
goto a8
}
goto b0
bp:fN= *_i32(a,uint32(K))
ap=a5-fN+2
g=int32(*_u8(a,uint32(ap)))
cI=g&1
if 255<uint32(b){goto F
}
cJ=g&2
if g&4==0{goto b1
}
if cJ==0{goto F
}
fP=int32(*_u8(a,uint32(ap+int32(uint32(b)>>3))+1))
if int32(uint32(fP)>>(uint(b&7)%32))&1==0{goto F
}
au=(g^ -1)&1
G:h=au
d:if h!=0{c=d
goto a
}
goto b
U:fL= *_i32(a,uint32(K))
fM=int32(*_u8(a,uint32(a5-fL+int32(uint32(b)>>3))))
if int32(uint32(fM)>>(uint(b&7)%32))&1==0{goto b
}
c=d
goto a
bn:if 255<uint32(b){goto b
}
goto U
bo:if uint32(b)<=255{goto U
}
c=d
goto a
bf:cE=base.I32_div_s(b,int32(128))
a9=1
ft=int32(*_u16(a,uint32(cE<<(uint(a9)%32))+uint32(_consts[8])))
fu=int32(*_u16(a,uint32(ft<<8+10300960+(b-cE<<7)<<(uint(a9)%32))))
C=fu*12
fv=base.B2i32(x==15)
R= *_i32(a,uint32(cy))
fw= *_i32(a,uint32(K))
switch fw-a9{case 0:goto b2
case 1:goto b3
case 2:goto b4
case 3:goto b5
case 4:goto b6
case 5:goto b7
case 6,7:goto b8
case 8:goto b9
case 9:goto ca
default:c=d
goto a
}
bk:if uint32(b-10)<4{c=d
goto a
}
if uint32(b-8232)<2{c=d
goto a
}
if b!=133{goto b
}
c=d
goto a
bj:if uint32(b-10)<4{goto b
}
if uint32(b-8232)<2{goto b
}
if b==133{goto b
}
c=d
goto a
bg:if uint32(b-10)<4{c=d
goto a
}
if uint32(b-8232)<2{c=d
goto a
}
if b!=133{goto b
}
c=d
goto a
bh:if b<=6157{goto cb
}
switch b+ -8192{case 0,1,2,3,4,5,6,7,8,9,10,47,95:goto b
case 11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:c=d
goto a
default:}
if b==6158{goto b
}
if b==12288{goto b
}
c=d
goto a
bi:if b<=6157{goto cc
}
switch b+ -8192{case 0,1,2,3,4,5,6,7,8,9,10,47,95:c=d
goto a
case 11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:goto b
default:}
if b==6158{c=d
goto a
}
if b!=12288{goto b
}
c=d
goto a
bd:if 255<uint32(b){c=d
goto a
}
fr= *_i32(a,uint32(l3)+16)
fs=int32(*_u8(a,uint32(fr+b)))
if fs&16!=0{goto b
}
c=d
goto a
be:if 254<uint32(b){goto b
}
fp= *_i32(a,uint32(l3)+16)
fq=int32(*_u8(a,uint32(fp+b)))
if fq&16==0{goto b
}
c=d
goto a
bb:if 255<uint32(b){c=d
goto a
}
fn= *_i32(a,uint32(l3)+16)
fo=int32(*_u8(a,uint32(fn+b)))
if fo&1!=0{goto b
}
c=d
goto a
bc:if 255<uint32(b){goto b
}
fl= *_i32(a,uint32(l3)+16)
fm=int32(*_u8(a,uint32(fl+b)))
if fm&1==0{goto b
}
c=d
goto a
a9:if 255<uint32(b){c=d
goto a
}
fj= *_i32(a,uint32(l3)+16)
fk=int32(*_u8(a,uint32(fj+b)))
if fk&8!=0{goto b
}
c=d
goto a
ba:if 255<uint32(b){goto b
}
fh= *_i32(a,uint32(l3)+16)
fi=int32(*_u8(a,uint32(fh+b)))
if fi&8==0{goto b
}
c=d
goto a
bm:fg= *_i32(a,uint32(K))
cC=fg
a8=cz
cd:if b!=cC{goto ce
}
if b!= -1{goto b
}
c=d
goto a
bl:ff= *_i32(a,uint32(K))
cA=ff
a7=cz
cf:if b==cA{c=d
goto a
}
cB= *_i32(a,uint32(a7))
if cB!= -1{cA=cB
a7=a7+4
goto cf
}
goto b
ce:cD= *_i32(a,uint32(a8))
if cD!= -1{cC=cD
a8=a8+4
goto cd
}
c=d
goto a
cc:if b<=159{goto cg
}
if b==160{c=d
goto a
}
if b!=5760{goto b
}
c=d
goto a
cg:if b==9{c=d
goto a
}
if b!=32{goto b
}
c=d
goto a
cb:if b<=159{goto ch
}
if b==160{goto b
}
if b==5760{goto b
}
c=d
goto a
ch:if b==9{goto b
}
if b==32{goto b
}
c=d
goto a
f:if x==15{goto b
}
c=d
goto a
ca:fK=int32(*_u8(a,uint32(C)+uint32(_consts[13])))
ba=fK<<2+10263536
ci:cH= *_i32(a,uint32(ba))
if uint32(b)<uint32(cH){goto cj
}
if b!=cH{ba=ba+4
goto ci
}
goto f
b9:fI=int32(*_u8(a,uint32(C)+uint32(_consts[14])))
fJ= *_i32(a,uint32(fI<<2)+uint32(_consts[15]))
switch fJ-1{case 0,2:goto f
default:}
if base.B2i32(x==15)^base.B2i32(b!=95)!=0{goto b
}
c=d
goto a
b8:if b<=6157{goto ck
}
switch b+ -8192{case 0,1,2,3,4,5,6,7,8,9,10,40,41,47,95:goto f
case 11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,42,43,44,45,46,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:goto v
default:}
if b==6158{goto f
}
if b==12288{goto f
}
v:fG=int32(*_u8(a,uint32(C)+uint32(_consts[14])))
fH= *_i32(a,uint32(fG<<2)+uint32(_consts[15]))
if base.B2i32(x==15)^base.B2i32(fH!=6)!=0{goto b
}
c=d
goto a
b7:fE=int32(*_u8(a,uint32(C)+uint32(_consts[14])))
fF= *_i32(a,uint32(fE<<2)+uint32(_consts[15]))
if base.B2i32(x==15)^base.B2i32(fF&-3!=1)!=0{goto b
}
c=d
goto a
b6:fB=int32(*_u8(a,uint32(C)+uint32(_consts[16])))
if R==fB{goto f
}
fC=int32(*_u16(a,uint32(C)+uint32(_consts[17])))
fD= *_i32(a,uint32(fC&1023<<2+10264272+int32(uint32(R)>>3)&536870908))
if(int32(uint32(fD)>>(uint(R)%32))^base.B2i32(x==15)^-1)&1!=0{goto b
}
c=d
goto a
b5:fA=int32(*_u8(a,uint32(C)+uint32(_consts[16])))
if base.B2i32(x==15)^base.B2i32(R!=fA)!=0{goto b
}
c=d
goto a
b4:fz=int32(*_u8(a,uint32(C)+uint32(_consts[14])))
if base.B2i32(x==15)^base.B2i32(R!=fz)!=0{goto b
}
c=d
goto a
b3:fx=int32(*_u8(a,uint32(C)+uint32(_consts[14])))
fy= *_i32(a,uint32(fx<<2)+uint32(_consts[15]))
if base.B2i32(x==15)^base.B2i32(R!=fy)!=0{goto b
}
c=d
goto a
b2:cF=int32(*_u8(a,uint32(C)+uint32(_consts[14])))
switch cF-5{case 0,4:goto f
default:}
if base.B2i32(x==15)^base.B2i32(cF!=8)!=0{goto b
}
c=d
goto a
ck:if b<=132{goto cl
}
if b==133{goto f
}
if b==160{goto f
}
if b!=5760{goto v
}
goto f
cl:cG=b-9
if 23<uint32(cG){goto v
}
if int32(1)<<(uint(cG)%32)&8388639==0{goto v
}
goto f
cj:if fv==0{goto b
}
c=d
goto a
F:bb= -6
cK= -10
cL=base.B2i32(uint32(b-8298)<4294967292)
cM=base.I32_div_s(b,int32(128))
cN=1
if g&2!=0{goto cm
}
cO=cN
cn:cP=b-9
f=ap+cO
w:F=int32(*_u8(a,uint32(f)))
switch F{case 0:au=cI
goto G
case 1:goto co
case 2:goto cp
default:}
r=base.B2i32(F==3)
gh=int32(*_u16(a,uint32(cM<<(uint(cN)%32))+uint32(_consts[8])))
gi=int32(*_u16(a,uint32((b-cM<<7)<<1+10300960+gh<<8)))
u=gi*12
gj=int32(*_u8(a,uint32(f)+1))
switch gj{case 0:goto cq
case 1:goto cr
case 2:goto cs
case 3:goto ct
case 4:goto cu
case 5:goto cv
case 6:goto cw
case 7,8:goto cx
case 9:goto cy
default:au=0
goto G
case 11:goto cz
case 12:goto cA
case 13:goto cB
case 14:goto cC
case 15:goto cD
case 16:goto cE
case 17:goto cF
}
b1:if cJ==0{au=cI
goto G
}
fO=int32(*_u8(a,uint32(ap+int32(uint32(b)>>3))+1))
h=int32(uint32(fO)>>(uint(b&7)%32))&1
goto d
cm:cO=33
goto cn
cG:h=(g^ -1)&1
goto d
cp:cW=f+2
z=int32(*_u8(a,uint32(f)+1))
if uint32(z)<192{U=z
i=cW
goto m
}
if z&32==0{goto cH
}
f0=int32(*_u8(a,uint32(cW)))
ar=f0&63
if z&16==0{goto cI
}
if z&8==0{goto cJ
}
f4=int32(*_u8(a,uint32(f)+5))
bd=63
cY=f4&bd
f5=int32(*_u8(a,uint32(f)+4))
cZ=f5&bd
f6=int32(*_u8(a,uint32(f)+3))
c0=f6&bd
if z&4==0{goto cK
}
f7=int32(*_u8(a,uint32(f)+6))
U=f7&63|(z<<30&1073741824|ar<<24|c0<<18|cZ<<12|cY<<6)
i=f+7
m:c2=i+1
A=int32(*_u8(a,uint32(i)))
if uint32(A)<192{L=c2
V=A
goto n
}
if A&32==0{goto cL
}
f9=int32(*_u8(a,uint32(c2)))
as=f9&63
if A&16==0{goto cM
}
if A&8==0{goto cN
}
gd=int32(*_u8(a,uint32(i)+4))
be=63
c4=gd&be
ge=int32(*_u8(a,uint32(i)+3))
c5=ge&be
gf=int32(*_u8(a,uint32(i)+2))
c6=gf&be
if A&4==0{goto cO
}
gg=int32(*_u8(a,uint32(i)+5))
c7=6
L=i+c7
V=gg&63|(A<<30&1073741824|as<<24|c6<<18|c5<<12|c4<<(uint(c7)%32))
n:if uint32(b)<uint32(U){f=L
goto w
}
if uint32(V)<uint32(b){f=L
goto w
}
h=(g^ -1)&1
goto d
co:cQ=f+2
y=int32(*_u8(a,uint32(f)+1))
if uint32(y)<192{S=y
T=cQ
goto o
}
if y&32==0{goto cP
}
fR=int32(*_u8(a,uint32(cQ)))
aq=fR&63
if y&16==0{goto cQ
}
if y&8==0{goto cR
}
fV=int32(*_u8(a,uint32(f)+5))
bc=63
cS=fV&bc
fW=int32(*_u8(a,uint32(f)+4))
cT=fW&bc
fX=int32(*_u8(a,uint32(f)+3))
cU=fX&bc
if y&4==0{goto cS
}
fY=int32(*_u8(a,uint32(f)+6))
S=fY&63|(y<<30&1073741824|aq<<24|cU<<18|cT<<12|cS<<6)
T=f+7
o:if b!=S{f=T
goto w
}
h=(g^ -1)&1
goto d
cP:fQ=int32(*_u8(a,uint32(f)+2))
S=y<<6&1984|fQ&63
T=f+3
goto o
cQ:fS=int32(*_u8(a,uint32(f)+3))
S=fS&63|(y<<12&61440|aq<<6)
T=f+4
goto o
cR:fT=int32(*_u8(a,uint32(f)+4))
cR=63
fU=int32(*_u8(a,uint32(f)+3))
S=fT&cR|(y<<18&1835008|aq<<12|fU&cR<<6)
T=f+5
goto o
cS:cV=6
S=y<<24&50331648|aq<<18|cU<<12|cT<<(uint(cV)%32)|cS
T=f+cV
goto o
cH:fZ=int32(*_u8(a,uint32(f)+2))
U=z<<6&1984|fZ&63
i=f+3
goto m
cI:f1=int32(*_u8(a,uint32(f)+3))
U=f1&63|(z<<12&61440|ar<<6)
i=f+4
goto m
cJ:f2=int32(*_u8(a,uint32(f)+4))
cX=63
f3=int32(*_u8(a,uint32(f)+3))
U=f2&cX|(z<<18&1835008|ar<<12|f3&cX<<6)
i=f+5
goto m
cK:c1=6
U=z<<24&50331648|ar<<18|c0<<12|cZ<<(uint(c1)%32)|cY
i=f+c1
goto m
cL:f8=int32(*_u8(a,uint32(i)+1))
L=i+2
V=A<<6&1984|f8&63
goto n
cM:ga=int32(*_u8(a,uint32(i)+2))
L=i+3
V=ga&63|(A<<12&61440|as<<6)
goto n
cN:gb=int32(*_u8(a,uint32(i)+3))
c3=63
gc=int32(*_u8(a,uint32(i)+2))
L=i+4
V=gb&c3|(A<<18&1835008|as<<12|gc&c3<<6)
goto n
cO:L=i+5
V=A<<24&50331648|as<<18|c6<<12|c5<<6|c4
goto n
V:goto cG
c:f=f+3
goto w
p:gD=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
gE= *_i32(a,uint32(gD<<2)+uint32(_consts[15]))
if r==base.B2i32(gE!=6){goto c
}
h=(g^ -1)&1
goto d
cT:if r^base.B2i32(c8!=8)!=0{goto V
}
goto c
cF:if r==base.B2i32(uint32(b-65319)<uint32(bb))&base.B2i32(uint32(b-65351)<uint32(bb))&(base.B2i32(uint32(b-58)<uint32(cK))&base.B2i32(uint32(b&-33-71)<uint32(bb))&base.B2i32(uint32(b-65306)<uint32(cK))){goto c
}
h=(g^ -1)&1
goto d
cE:gC=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
dd= *_i32(a,uint32(gC<<2)+uint32(_consts[15]))
if base.B2i32(dd!=4)&(base.B2i32(127<uint32(b))|base.B2i32(dd!=5))==r{goto c
}
h=(g^ -1)&1
goto d
cD:bh=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
if 253<uint32((bh-29)&255){bi=0
goto W
}
gB= *_i32(a,uint32(bh<<2)+uint32(_consts[15]))
if gB!=0{bi=1
goto W
}
bi=base.B2i32(bh==1)&(cL&base.B2i32(b!=1564))
W:if bi!=r{goto c
}
h=(g^ -1)&1
goto d
cC:at=0
dc=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
gA= *_i32(a,uint32(dc<<2)+uint32(_consts[15]))
switch gA{case 0:goto cU
default:case 6:W=at
goto q
}
W=1
q:if W!=r{goto c
}
h=(g^ -1)&1
goto d
cB:gy=int32(*_u16(a,uint32(u)+uint32(_consts[18])))
db=int32(*_u8(a,uint32(f)+2))
gz= *_i32(a,uint32(gy&4095<<2+10265040+int32(uint32(db)>>3)&28))
if(r^int32(uint32(gz)>>(uint(db)%32)))&1!=0{goto c
}
h=(g^ -1)&1
goto d
cA:gw=int32(*_u8(a,uint32(f)+2))
gx=int32(*_u16(a,uint32(u)+uint32(_consts[17])))
if r==base.B2i32(gw!=int32(uint32(gx)>>11)){goto c
}
h=(g^ -1)&1
goto d
cz:if base.B2i32(159<uint32(b))==0{goto cV
}
if r==base.B2i32(b&-2048==55296){goto c
}
h=(g^ -1)&1
goto d
cy:bg=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
da= *_i32(a,uint32(bg<<2)+uint32(_consts[15]))
if da==1{goto H
}
if bg==12{goto H
}
if da==3{goto H
}
if r^base.B2i32(bg!=16)!=0{goto X
}
goto c
cx:if base.B2i32(6157<b)==0{goto cW
}
switch b+ -8192{case 0,1,2,3,4,5,6,7,8,9,10,40,41,47,95:goto k
case 11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,42,43,44,45,46,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:goto p
default:}
if b==12288{goto k
}
if b!=6158{goto p
}
k:if F!=3{goto c
}
h=(g^ -1)&1
goto d
cw:gv=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
c9= *_i32(a,uint32(gv<<2)+uint32(_consts[15]))
if c9!=1{goto cX
}
if F!=3{goto c
}
cY:h=(g^ -1)&1
goto d
cv:bf=int32(*_u8(a,uint32(f)+2))
gs=int32(*_u8(a,uint32(u)+uint32(_consts[16])))
if bf!=gs{goto cZ
}
if F!=3{goto c
}
c0:h=(g^ -1)&1
goto d
cu:gq=int32(*_u8(a,uint32(f)+2))
gr=int32(*_u8(a,uint32(u)+uint32(_consts[16])))
if r==base.B2i32(gq!=gr){goto c
}
h=(g^ -1)&1
goto d
ct:gn=int32(*_u8(a,uint32(f)+2))
gp=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
if r==base.B2i32(gn!=gp){goto c
}
h=(g^ -1)&1
goto d
cs:gk=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
gl= *_i32(a,uint32(gk<<2)+uint32(_consts[15]))
gm=int32(*_u8(a,uint32(f)+2))
if r==base.B2i32(gl!=gm){goto c
}
h=(g^ -1)&1
goto d
cr:c8=int32(*_u8(a,uint32(u)+uint32(_consts[14])))
switch c8-5{case 0,4:goto c1
default:goto cT
}
cq:if F!=3{goto c
}
h=(g^ -1)&1
goto d
c1:if F!=3{goto c
}
goto V
cZ:gt=int32(*_u16(a,uint32(u)+uint32(_consts[17])))
gu= *_i32(a,uint32(gt&1023<<2+10264272+int32(uint32(bf)>>3)&28))
if(r^int32(uint32(gu)>>(uint(bf)%32)))&1==0{goto c0
}
goto c
cX:if r^base.B2i32(c9!=3)!=0{goto cY
}
goto c
cW:if base.B2i32(132<b)==0{goto c2
}
if b==133{goto k
}
if b==160{goto k
}
if base.B2i32(b==5760)==0{goto p
}
goto k
c2:if 23<uint32(cP){goto p
}
if int32(1)<<(uint(cP)%32)&8388639!=0{goto k
}
goto p
X:h=(g^ -1)&1
goto d
H:if F!=3{goto c
}
goto X
cV:if b==36{goto Y
}
if b==64{goto Y
}
if r^base.B2i32(b!=96)==0{goto c
}
c3:h=(g^ -1)&1
goto d
Y:if F!=3{goto c
}
goto c3
cU:if dc&255!=1{W=at
goto q
}
if b==1564{W=at
goto q
}
if b==6158{W=at
goto q
}
W=cL
goto q
}
func Fn761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,aR,b,L,ao,T,C,U,V,p,u,W,D,X,Y,ap int32
var Z,aS,aT,aU,aV,aq,ar,as,at,aa,au,av,N,aW,q,v int32
var s,w,t,aw,x,ax,aX,y,n,A,aY,aZ,a0,ay,ab,ac int32
var a1,a2,z,O,E,a3,a4,a5,P,az,F,ad,a6,a7,a8,a9 int32
var ba,bb,bc,G,bd,H,be,aA,bf,Q,aB,bg,bh,aC,aD,d int32
var c,e,f,g,h,I,i,J,R,ae,aE,bi,af,bj,bk,bl int32
var S,bm,bn,ag,bo,bp,aF,ah,ai,bq,br,bs,bt,bu,aG,bv int32
var j,k,bw,l,aH,bx,by,o,aj,bz,aI,bA,aJ,bB,bC,bD int32
var bE,aK,bF,bG,B,bH,bI,bJ,bK,bL,aL,bM,bN,bO,bP,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,aM,aN,ak,aO,aP,bZ,al,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb int32
var cc,aQ,cd,ce,am,K,cf,cg int64
var an,ch,ci float64
_=bg
r=0
aR=m.G0
b=aR-256
m.G0=b
L=r
ao= -1
T=r
C=r
U=r
V=r
p=r
u=r
W=r
D=r
X=r
Y=r
ap=r
j:if ao==1{goto k
}
*_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+220)=C
*_i32(a,uint32(b)+224)=L
*_i32(a,uint32(b)+228)=D
*_i32(a,uint32(b)+236)=T
*_i32(a,uint32(b)+240)=V
*_i32(a,uint32(b)+248)=U
Z=1
aS=W&Z
*_u8(a,uint32(b)+235)=uint8(aS)
aT=X&Z
*_u8(a,uint32(b)+247)=uint8(aT)
aU=Y&Z
*_u8(a,uint32(b)+255)=uint8(aU)
aV= *_i32(a,uint32(l3)+4)
aq= *_i32(a,uint32(aV)+8)
if aq==0{goto l
}
at=0
if l4!=0{goto m
}
aa=at
n:au=0
av=base.B2i32(l4!=au)
N= *_i32(a,uint32(aq)+72)
if N==au{q=aa
v=at
s=av
w=1
goto f
}
aW= *_i32(a,uint32(N))
*_i32(a,uint32(N))=aW+1
q=aa
v=N
s=av
w=0
f:t=l1+q
aw=0
x=base.B2i32(t==aw)
if t!=0{goto o
}
y=D
n=0
p:if s!=0{goto q
}
z=aw
r:if l1!=0{goto s
}
t:bg=28089328
bh= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=b+16
aC=b+16
aD=b+12
if aD==0{goto u
}
*_i32(a,uint32(aC)+4)=1
*_i32(a,uint32(aC))=aD
d=n
c=z
e=t
f=q
g=v
h=bh
I=x
i=y
J=s
R=w
ae=0
v:if ae==0{goto w
}
j=p
x: *(*int32)(unsafe.Add(a,_consts[19]))=h
k=R&1
if k==0{goto y
}
z:l=J&1
if l!=0{goto A
}
B:o=I&1
if o==0{goto C
}
D:aJ=0
if base.B2i32(l2!=aJ)&J==aJ{goto E
}
if c==0{goto g
}
bQ=int32(*_u8(a,uint32(c)+8))
if bQ==0{goto g
}
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn13803(m,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
g:bS= *_i32(a,uint32(b)+200)
*_i32(a,uint32(c)+8)=bS
bT= *_i32(a,uint32(b)+196)
*_i32(a,uint32(c)+4)=bT
bU= *_i32(a,uint32(b)+192)
*_i32(a,uint32(c))=bU
*_i32(a,uint32(b)+200)=0
d:bV=int32(*_u8(a,uint32(b)+200))
if bV!=0{goto F
}
G:if ae==0{goto H
}
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn13860(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
H:m.G0=b+256
return
a:bY=int32(m.ExcTag)
cg=int64(m.ExcVals[0])
m.ExcPending=0
if bY==0{goto I
}
m.ExcPending=1
J:return
k:d=L
c=C
e=T
f=U
g=V
h=u
I=W
i=D
J=X
R=Y
ae=ap
goto v
l:ar=0
if l4!=0{goto K
}
as=ar
L:q=as
v=ar
s=base.B2i32(l4!=0)
w=1
goto f
K:as=2
goto L
m:aa=2
goto n
o: *_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+220)=C
*_i32(a,uint32(b)+224)=L
*_i32(a,uint32(b)+228)=D
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
ax=Fn11465(m,t,16,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
y=ax
n=ax
goto p
q: *_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+220)=C
*_i32(a,uint32(b)+224)=n
*_i32(a,uint32(b)+228)=y
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
A=Fn23011(m,l3)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(A)+8))
if aZ!=0{goto M
}
ay=1
*_i32(a,uint32(A)+8)=ay
ab=ay
N:ac= *_i32(a,uint32(A))
a1= *_i32(a,uint32(A)+4)
*_i32(a,uint32(n)+8)=ab
*_i32(a,uint32(n)+4)=a1
*_i32(a,uint32(n))=ac
if ab&65280!=0{goto O
}
P:cc= *_i64(a,uint32(A)+16)
*_i32(a,uint32(n)+24)=4
*_i64(a,uint32(n)+16)=cc
z=A
goto r
M:a0= *_i32(a,uint32(A)+8)
ab=a0
goto N
O:a2= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=a2+1
goto P
s:O=0
Q: *_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+220)=z
*_i32(a,uint32(b)+224)=n
*_i32(a,uint32(b)+228)=y
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
E=l2+O<<2
a3= *_i32(a,uint32(E))
a4=int32(*_u16(a,uint32(a3)+16))
a5=int32(*_u8(a,uint32(a4&63)+uint32(_consts[20])))
P=n+q<<4+O<<4
az=1
switch a5-az{case 0:goto R
case 1:goto S
default:case 4:Q=az
goto e
}
*_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+220)=z
*_i32(a,uint32(b)+224)=n
*_i32(a,uint32(b)+228)=y
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
a9= *_i32(a,uint32(E))
ba=Fn22981(m,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+220)=z
*_i32(a,uint32(b)+224)=n
*_i32(a,uint32(b)+228)=y
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
bc= *_i32(a,uint32(E))
G=Fn22982(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+220)=z
*_i32(a,uint32(b)+224)=n
*_i32(a,uint32(b)+228)=y
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
H=Fn11462(m,(G+28)&-8)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(H)+16)=G
*_i64(a,uint32(H)+8)=0
*_i64(a,uint32(H))=94489280513
aA=H+20
if G!=0{goto T
}
U: *_i32(a,uint32(P))=H
bf=0
*_u8(a,uint32(G+aA))=uint8(bf)
Q=262
e: *_i32(a,uint32(P)+8)=Q
aB=O+1
if aB!=l1{O=aB
goto Q
}
goto t
S: *_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+220)=z
*_i32(a,uint32(b)+224)=n
*_i32(a,uint32(b)+228)=y
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
a7= *_i32(a,uint32(E))
ch=Fn22984(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_f64(a,uint32(P))=ch
Q=5
goto e
R: *_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+216)=u
*_i32(a,uint32(b)+220)=z
*_i32(a,uint32(b)+224)=n
*_i32(a,uint32(b)+228)=y
*_u8(a,uint32(b)+235)=uint8(x)
*_i32(a,uint32(b)+236)=t
*_i32(a,uint32(b)+240)=v
*_u8(a,uint32(b)+247)=uint8(s)
*_i32(a,uint32(b)+248)=q
*_u8(a,uint32(b)+255)=uint8(w)
F= *_i32(a,uint32(E))
aQ=0
ad=int32(*_u16(a,uint32(F)+16))
if ad&36!=0{goto V
}
if ad&8!=0{goto W
}
if ad&18==0{am=aQ
goto h
}
a6= *_i32(a,uint32(F)+8)
if a6==0{am=aQ
goto h
}
ce=Fn22864(m,F)
a=m.M
am=ce
h:K=am
c: *_i64(a,uint32(P))=K
Q=4
goto e
V:cd= *_i64(a,uint32(F))
K=cd
goto c
W:an= *_f64(a,uint32(F))
if base.F64_lt(an,float64(-9.223372036854775e+18))!=0{goto X
}
if base.F64_gt(an,float64(9.223372036854775e+18))!=0{goto Y
}
K=base.I64_trunc_sat_f64_s(an)
goto c
X:K=int64(-9223372036854775807-1)
goto c
Y:K=9223372036854775807
goto c
T:base.MemoryCopy(m,aA,ba,G)
goto U
u:base.Wasm_trap_unreachable()
for{}
w:aE= *_i32(a,uint32(l0))
bi=int32(*_u8(a,uint32(aE)+6))
if bi&4!=0{goto Z
}
aF=aE
ah=p
aa: *_i32(a,uint32(b)+212)=ah
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
ai=1
bq=I&ai
*_u8(a,uint32(b)+235)=uint8(bq)
br=J&ai
*_u8(a,uint32(b)+247)=uint8(br)
bs=R&ai
*_u8(a,uint32(b)+255)=uint8(bs)
bt= *_i32(a,uint32(l0)+12)
bu= *_i32(a,uint32(l0)+8)
aG=0
Fn12023(m,aF,bt,bu,b+192,e,d,aG,aG)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
j=ah
goto x
Z: *_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=p
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
af=1
bj=I&af
*_u8(a,uint32(b)+235)=uint8(bj)
bk=J&af
*_u8(a,uint32(b)+247)=uint8(bk)
bl=R&af
*_u8(a,uint32(b)+255)=uint8(bl)
S=Fn11446(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0))
base.MemoryCopy(m,S,bn,int32(156))
ag= *_i32(a,uint32(S)+8)
bo=int32(*_u8(a,uint32(ag)+4))
if bo&64==0{goto ab
}
ac:aF=S
ah=S
goto aa
ab:bp= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=bp+1
goto ac
y:bw= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bw-1
goto z
A: *_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
aH=I&1
*_u8(a,uint32(b)+235)=uint8(aH)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn13803(m,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(aH)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
*_i32(a,uint32(b)+224)=d
Fn13803(m,d+16)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto B
C:if uint32(f)<uint32(e){goto ad
}
ae: *_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn11415(m,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto D
ad:aj=f
af: *_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
*_i32(a,uint32(b)+224)=d
Fn13803(m,d+aj<<4)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
aI=aj+1
if aI!=e{aj=aI
goto af
}
goto ae
E:bB=int32(*_u8(a,uint32(b)+200))
switch bB{case 0:goto ag
case 1:goto ah
default:case 4:goto ai
case 5:goto aj
case 6:goto ak
}
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
B=Fn13649(m,b+192)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if B==0{goto b
}
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
bI= *_i32(a,uint32(B)+16)
Fn22999(m,l3,B+20,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=int32(*_u8(a,uint32(B)+4))
if bK&64!=0{goto b
}
bL= *_i32(a,uint32(B))
aL=bL-1
*_i32(a,uint32(B))=aL
if aL!=0{goto b
}
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn11415(m,B)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
b:if c==0{goto d
}
bO=int32(*_u8(a,uint32(c)+8))
if bO==0{goto d
}
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn13803(m,c)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto d
ag: *_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn22996(m,l3)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
ak: *_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
aK= *_i32(a,uint32(b)+192)
bF= *_i32(a,uint32(aK)+16)
Fn22999(m,l3,aK+20,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
aj: *_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
ci= *_f64(a,uint32(b)+192)
Fn22995(m,l3,ci)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
ah: *_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn22998(m,l3)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
ai: *_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
cf= *_i64(a,uint32(b)+192)
Fn22997(m,l3,cf)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto b
F: *_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+212)=j
*_i32(a,uint32(b)+220)=c
*_i32(a,uint32(b)+224)=d
*_i32(a,uint32(b)+228)=i
*_i32(a,uint32(b)+236)=e
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=f
*_u8(a,uint32(b)+235)=uint8(o)
*_u8(a,uint32(b)+247)=uint8(l)
*_u8(a,uint32(b)+255)=uint8(k)
Fn13803(m,b+192)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto G
I:aM=int32(cg)
m.G0=b
aN= *_i32(a,uint32(aM+4))
ak= *_i32(a,uint32(aM))
aO=b+12
aP= *_i32(a,uint32(ak)+4)
if aP==0{goto i
}
if aO==0{goto i
}
bZ= *_i32(a,uint32(ak))
if bZ==aO{goto al
}
al=0
am:if al!=0{goto an
}
Fn14365(m,ak,aN)
a=m.M
cb=m.ExcPending
if cb!=0{goto J
}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
al:al=aP
goto am
an:b0=int32(*_u8(a,uint32(b)+255))
b1= *_i32(a,uint32(b)+248)
b2=int32(*_u8(a,uint32(b)+247))
b3= *_i32(a,uint32(b)+240)
b4= *_i32(a,uint32(b)+236)
b5=int32(*_u8(a,uint32(b)+235))
b6= *_i32(a,uint32(b)+228)
b7= *_i32(a,uint32(b)+224)
b8= *_i32(a,uint32(b)+220)
b9= *_i32(a,uint32(b)+216)
ca= *_i32(a,uint32(b)+212)
L=b7
ao=al
T=b4
C=b8
U=b1
V=b3
p=ca
u=b9
W=b5
D=b6
X=b2
Y=b0
ap=aN
goto j
}
func Fn9011(m*base.Module,l0 int32){a:=m.M
var ag,b,ah,ai,aj,ak,i,d,al,am,an,ao,ap,c,aq,j int32
var u,ar,e,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,v,aJ,aK,aL,w,x,aM,y,z,aN,A,B int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,a5,a6,a7,C,a8,a9,D,E,ba,bb,bc,bd,F,be,G int32
var bf,bg,bh,bi,bj,bk,H,I,bl,bm,J,K,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,L,N,O,bz,bA,P,bB,bC int32
var bD,bE,bF,Q,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,R,b4,f,S int32
var b5,k,b6,b7,b8,T,U,b9,ca,cb,cc,cd,ce,cf,cg,ch int32
var ci,V,cj,g,W,ck,l,cl,cm,cn,X,Y,co,cp,cq,cr int32
var cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,n,Z,aa,o,p,cC int32
var ab,ac,cD,h,cE,cF,cG,ad,cH,cI,cJ,cK,cL,cM,cN,cO int32
var cP,cQ,cR,cS,cT,q,cU,cV,cW,r,cX,cY,cZ,s,c0,c1 int32
var c2,t,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg int32
var dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw int32
var dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM int32
var dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei int32
var ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey int32
var ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO int32
var eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4 int32
var e5,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,fk int32
var fl,fm,fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy,fz,fA int32
var fB int32
var ae,fC,fD,af,fE int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aj,aq,as,aw,ay,aP,aS,aV,a0,bb,bp,bt,bv,bx,bz,bC
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bK,bP,bS,bX,ca,cf,cp,ct,cy,cI,cL,cQ,de,dj,dm,do
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dq,ds,du,dw,dy,dA,dC,dE,dG,dI,dK,dM,dO,dQ,dS,dU
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dW,dY,d0,d2,d4,d6,d8,ea,ec,ee,eg,ei,ek,em,eo,eq
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=et,ev,ex,ez,eB,eD,eF,eH,eJ,eL,eN,eP,eR,eT,eV,eX
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eZ,e1,e3,e5,e7,e9,fb,fd,ff,fh,fj,fl,fn,fp,fr,ft
_,_,_=fv,fx,fA
ag=m.G0
b=ag-784
m.G0=b
ah= *(*int32)(unsafe.Add(a,_consts[21]))
if ah==0{goto v
}
aj=Fn10962(m,9825613,10)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
w:if l0&1==0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[22]))
d=Fn9009(m,97)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[21]))
if am!=0{goto c
}
Fn9012(m,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[21]))
if ao!=0{goto c
}
ap=m.G0
c=ap-16
m.G0=c
*_i64(a,uint32(c)+8)=0
ae=1000000000
aq=Fn37745(m,0,ae,c+8)
a=m.M
fC= *_i64(a,uint32(c)+8)
fD=base.I64_div_u_s(fC,ae)
m.G0=c+16
*_i64(a,uint32(b)+776)=fD
j=b+720
af= *_i64(a,uint32(b+776))
if 18310926899920143615<=uint64(af-67908586878892801){goto x
}
y: *(*int32)(unsafe.Add(a,_consts[23]))=61
e=0
z:as=Fn10962(m,9596883,41)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if e==0{goto d
}
au= *_i32(a,uint32(e)+16)
if au!=3{goto d
}
av= *_i32(a,uint32(e)+12)
if av!=1{goto d
}
aw=Fn10962(m,9348577,9009)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
A:aA= *(*int32)(unsafe.Add(a,_consts[21]))
if aA!=0{goto c
}
*_i32(a,uint32(b)+688)=9432964
Fn9004(m,9790333,b+688)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
B:Fn9013(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn9005(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+676)=d+20
*_i32(a,uint32(b)+672)=8778417
Fn9007(m,2,b+672)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+660)=23668816
*_i32(a,uint32(b)+656)=8900688
Fn9007(m,2,b+656)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+644)=9407438
*_i32(a,uint32(b)+640)=8778411
Fn9007(m,2,b+640)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+612)=9577325
*_i32(a,uint32(b)+608)=9008400
Fn9007(m,2,b+608)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[24]))
if v!=0{goto C
}
D: *_i32(a,uint32(b)+580)=9065878
*_i32(a,uint32(b)+576)=8467144
Fn9007(m,2,b+576)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+564)=8662101
*_i32(a,uint32(b)+560)=8828252
Fn9007(m,2,b+560)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+544)=8947847
w= *(*int32)(unsafe.Add(a,_consts[25]))
if w!=0{goto E
}
x=9529276
F: *_i32(a,uint32(b)+548)=x
Fn9007(m,2,b+544)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b)+528)=8592328
y= *(*int32)(unsafe.Add(a,_consts[26]))
if y!=0{goto G
}
z=9529276
H: *_i32(a,uint32(b)+532)=z
Fn9007(m,2,b+528)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+512)=9047439
A= *(*int32)(unsafe.Add(a,_consts[27]))
if A!=0{goto I
}
B=9529276
J: *_i32(a,uint32(b)+516)=B
Fn9007(m,2,b+512)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+496)=20261112
aP=Fn11088(m,b+720,10,9106399,b+496)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+480)=9271589
*_i32(a,uint32(b)+484)=b+720
Fn9007(m,2,b+480)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(b)+464)=20261112
aS=Fn11088(m,b+720,10,9106399,b+464)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b)+448)=8745055
*_i32(a,uint32(b)+452)=b+720
Fn9007(m,2,b+448)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+432)=420261112
aV=Fn11088(m,b+720,10,9106399,b+432)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(b)+416)=8745040
*_i32(a,uint32(b)+420)=b+720
Fn9007(m,2,b+416)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+404)=9206800
*_i32(a,uint32(b)+400)=9013059
Fn9007(m,2,b+400)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+388)=9206784
*_i32(a,uint32(b)+384)=9013080
Fn9007(m,2,b+384)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(b)+368)=64
a0=Fn11088(m,b+720,10,8541513,b+368)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+352)=8873204
*_i32(a,uint32(b)+356)=b+720
Fn9007(m,2,b+352)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+340)=8699616
*_i32(a,uint32(b)+336)=9013100
Fn9007(m,2,b+336)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+324)=9065878
*_i32(a,uint32(b)+320)=8398360
Fn9007(m,2,b+320)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+308)=9065878
*_i32(a,uint32(b)+304)=8853776
Fn9007(m,2,b+304)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[28]))
a7= *_i32(a,uint32(a6))
*_i32(a,uint32(b)+288)=8669073
if a7==0{goto K
}
C=9065878
L: *_i32(a,uint32(b)+292)=C
Fn9007(m,2,b+288)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=27831372
D= *(*int32)(unsafe.Add(a,_consts[29]))
if D!=0{goto M
}
E=0
N:if D!=0{goto O
}
F=Fn11471(m,9065878)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+776)=F
G=F
P: *_i32(a,uint32(b)+260)=G
*_i32(a,uint32(b)+256)=8467409
Fn9007(m,2,b+256)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(b)+776)
Fn11415(m,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b)+240)=8554720
*_i32(a,uint32(b)+244)=9065878
Fn9007(m,2,b+240)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+228)=9066992
*_i32(a,uint32(b)+224)=8467872
Fn9007(m,2,b+224)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+212)=9065878
*_i32(a,uint32(b)+208)=8467527
Fn9007(m,2,b+208)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[30]))
if H!=0{goto Q
}
I=28087856
R:Fn9014(m,8570319,I)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn9014(m,8533747,28087912)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[31]))
if J!=0{goto S
}
K=28087776
T:Fn9014(m,8551855,K)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *(*int32)(unsafe.Add(a,_consts[21]))
if bo==0{goto U
}
V:Fn9012(m,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *(*int32)(unsafe.Add(a,_consts[21]))
if bs==0{goto W
}
X:bx=Fn10962(m,9361773,61)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[21]))
if L!=0{goto Y
}
N=9357855
Z:if L!=0{goto aa
}
O=6
ab:bz=Fn10962(m,N,O)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
P=Fn37997(m,i)
a=m.M
bB= *(*int32)(unsafe.Add(a,_consts[21]))
if bB!=0{goto ac
}
Fn13346(m,i,P)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ad:Fn9013(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Q= *_i32(a,uint32(d)+4)
if Q&64!=0{goto b
}
if Q&128!=0{goto ae
}
Fn11415(m,d)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
b:Fn13404(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if l0&4!=0{goto af
}
if l0&8==0{goto f
}
ag:b0= *(*int32)(unsafe.Add(a,_consts[32]))
Fn13253(m,b+720,b0,0,1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn13322(m,b+720,28088176,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn13340(m,b+720,309,7269,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
R= *_i32(a,uint32(b)+740)
if R!=0{goto ah
}
ai:b9= *(*int32)(unsafe.Add(a,_consts[21]))
if b9==0{goto aj
}
Fn9005(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(b)+160)=8591428
Fn9006(m,1,b+160)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[21]))
if ce!=0{goto g
}
cf=Fn10962(m,9783798,9)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
g:Fn9005(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(b)+144)=8941031
Fn9006(m,1,b+144)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
V= *_i32(a,uint32(b)+740)
if V!=0{goto ak
}
al:co= *(*int32)(unsafe.Add(a,_consts[21]))
if co==0{goto am
}
an:Fn13313(m,b+720)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
f:if l0&16==0{goto h
}
cs= *(*int32)(unsafe.Add(a,_consts[21]))
if cs==0{goto ao
}
Fn9005(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(b)+128)=8488933
Fn9006(m,1,b+128)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *(*int32)(unsafe.Add(a,_consts[21]))
if cx!=0{goto i
}
cy=Fn10962(m,9783798,9)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
i:Fn9005(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(b)+116)=8885630
*_i32(a,uint32(b)+112)=8955423
Fn9006(m,2,b+112)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[33]))
if n==0{goto j
}
Z= *_i32(a,uint32(n))
if Z==0{goto j
}
aa=Z
o=n+4
ap:p=Fn11471(m,aa)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
ab=61
ac=Fn37989(m,p,ab)
a=m.M
cD=int32(*_u8(a,uint32(ac)))
if cD==ab{goto aq
}
h=0
ar:if h!=0{goto as
}
at:Fn11415(m,p)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
ad= *_i32(a,uint32(o))
if ad!=0{aa=ad
o=o+4
goto ap
}
j:cH= *(*int32)(unsafe.Add(a,_consts[21]))
if cH!=0{goto h
}
cI=Fn10962(m,9783798,9)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
h:if l0&32==0{goto k
}
cK= *(*int32)(unsafe.Add(a,_consts[21]))
if cK==0{goto au
}
Fn9005(m)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(b)+80)=8593326
Fn9006(m,1,b+80)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *(*int32)(unsafe.Add(a,_consts[21]))
if cP!=0{goto l
}
cQ=Fn10962(m,9783798,9)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
l:Fn9005(m)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(b)+68)=8885630
*_i32(a,uint32(b)+64)=8955423
Fn9006(m,2,b- -64)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
q=Fn13251(m,28089216,9285385,8)
a=m.M
if q==0{goto m
}
cU=int32(*_u8(a,uint32(q)+8))
if cU!=6{goto m
}
cV= *_i32(a,uint32(q))
*_i32(a,uint32(b)+48)=9285385
*_i32(a,uint32(b)+52)=cV+20
Fn9007(m,2,b+48)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
m:r=Fn13251(m,28089216,9296439,13)
a=m.M
if r==0{goto n
}
cX=int32(*_u8(a,uint32(r)+8))
if cX!=6{goto n
}
cY= *_i32(a,uint32(r))
*_i32(a,uint32(b)+32)=9296439
*_i32(a,uint32(b)+36)=cY+20
Fn9007(m,2,b+32)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
n:s=Fn13251(m,28089216,9231732,13)
a=m.M
if s==0{goto o
}
c0=int32(*_u8(a,uint32(s)+8))
if c0!=6{goto o
}
c1= *_i32(a,uint32(s))
*_i32(a,uint32(b)+16)=9231732
*_i32(a,uint32(b)+20)=c1+20
Fn9007(m,2,b+16)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
o:t=Fn13251(m,28089216,9176928,11)
a=m.M
if t==0{goto p
}
c3=int32(*_u8(a,uint32(t)+8))
if c3!=6{goto p
}
c4= *_i32(a,uint32(t))
*_i32(a,uint32(b))=9176928
*_i32(a,uint32(b)+4)=c4+20
Fn9007(m,2,b)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
p:Fn9017(m,9183299,8)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn9017(m,9195895,4)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
Fn9017(m,9182097,5)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn9017(m,9220544,6)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn9017(m,9304530,7)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn9017(m,9230287,7)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn9017(m,9178821,4)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *(*int32)(unsafe.Add(a,_consts[21]))
if dd!=0{goto k
}
de=Fn10962(m,9783798,9)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
k:if l0&2!=0{goto av
}
aw:if l0&64==0{goto q
}
di= *(*int32)(unsafe.Add(a,_consts[21]))
if di==0{goto ax
}
et=Fn10962(m,9843598,1)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev=Fn10962(m,9759856,8)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex=Fn10962(m,9843598,1)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
ez=Fn10962(m,9762118,73)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB=Fn10962(m,9819170,75)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD=Fn10962(m,9843598,1)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
eF=Fn10962(m,9797723,45)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH=Fn10962(m,9757061,61)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ=Fn10962(m,9816048,28)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL=Fn10962(m,9843598,1)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=Fn10962(m,9724933,67)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
eP=Fn10962(m,9791502,76)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR=Fn10962(m,9843598,1)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT=Fn10962(m,9731094,79)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV=Fn10962(m,9802236,52)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
eX=Fn10962(m,9843598,1)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ=Fn10962(m,9823093,77)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
e1=Fn10962(m,9745000,77)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3=Fn10962(m,9804726,58)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5=Fn10962(m,9843598,1)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7=Fn10962(m,9729862,65)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9=Fn10962(m,9747597,72)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
fb=Fn10962(m,9804971,60)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
fd=Fn10962(m,9843598,1)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
ff=Fn10962(m,9830276,76)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
fh=Fn10962(m,9776872,74)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
fj=Fn10962(m,9776685,79)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
fl=Fn10962(m,9776794,77)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
fn=Fn10962(m,9776192,75)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
fp=Fn10962(m,9774659,75)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
fr=Fn10962(m,9774751,75)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft=Fn10962(m,9823171,78)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv=Fn10962(m,9776606,78)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
fx=Fn10962(m,9817514,69)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
q:fz= *(*int32)(unsafe.Add(a,_consts[21]))
if fz==0{goto ay
}
r:m.G0=b+784
return
v:Fn9010(m,9554881)
a=m.M
ai=m.ExcPending
if ai==0{goto w
}
a:return
c: *_i32(a,uint32(b)+708)=9432964
*_i32(a,uint32(b)+704)=8743583
Fn9007(m,2,b+704)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto B
x:u=0
Fn37816(m,b+752,b+756,u,b+760)
a=m.M
fE=int64(*_i32(a,uint32(j)+36))
ar=Fn37813(m,af+fE,j)
a=m.M
if u<=ar{e=j
goto z
}
goto y
d:ay=Fn10962(m,9343115,5461)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto A
C: *_i32(a,uint32(b)+596)=v
*_i32(a,uint32(b)+592)=9271557
Fn9007(m,2,b+592)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto D
E:x=w
goto F
G:z=y
goto H
I:B=A
goto J
K:C=9066992
goto L
M:E=a9
goto N
O:ba= *_i32(a,uint32(E))
*_i32(a,uint32(b)+272)=ba
bb=Fn13850(m,b+776,0,8611325,b+272)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(b)+776)
G=bd
goto P
Q:I=H
goto R
S:K=J
goto T
U:bp=Fn10962(m,9783798,9)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto V
W:bt=Fn10962(m,9596925,42)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn10962(m,9783891,6107)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto X
Y:N=9843598
goto Z
aa:O=1
goto ab
ac:bC=Fn10962(m,i,P)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto ad
ae:Fn38023(m,d)
a=m.M
goto b
af:Fn9015(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *(*int32)(unsafe.Add(a,_consts[21]))
if bJ==0{goto az
}
Fn9005(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+192)=8730025
Fn9006(m,1,b+192)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *(*int32)(unsafe.Add(a,_consts[21]))
if bO!=0{goto s
}
bP=Fn10962(m,9783798,9)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
s:if l0&8!=0{goto ag
}
bR= *(*int32)(unsafe.Add(a,_consts[21]))
if bR==0{goto aA
}
Fn9005(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(b)+176)=8913233
Fn9006(m,1,b+176)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[21]))
if bW!=0{goto t
}
bX=Fn10962(m,9783798,9)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
t:Fn11006(m,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto f
az:bK=Fn10962(m,9790368,23)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto s
aA:bS=Fn10962(m,9790235,18)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto t
ah:b4= *_i32(a,uint32(b)+736)
f=b4
S=R<<5
aB:b5=int32(*_u8(a,uint32(f+8)))
if b5==0{goto u
}
k= *_i32(a,uint32(f))
b6= *_i32(a,uint32(k)+44)
if b6==0{goto aC
}
aD:Fn9003(m,k)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
u:T=32
U=S-T
if U!=0{f=f+T
S=U
goto aB
}
goto ai
aC:b7= *_i32(a,uint32(k)+48)
if b7==0{goto u
}
goto aD
aj:ca=Fn10962(m,9790164,28)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto g
ak:cj= *_i32(a,uint32(b)+736)
g=cj
W=V<<5
aE:ck=int32(*_u8(a,uint32(g+8)))
if ck==0{goto e
}
l= *_i32(a,uint32(g))
cl= *_i32(a,uint32(l)+44)
if cl!=0{goto e
}
cm= *_i32(a,uint32(l)+48)
if cm!=0{goto e
}
Fn9003(m,l)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
e:X=32
Y=W-X
if Y!=0{g=g+X
W=Y
goto aE
}
goto al
am:cp=Fn10962(m,9783798,9)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto an
ao:ct=Fn10962(m,9790142,21)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto i
aq:h=ac
goto ar
as:cE=0
*_u8(a,uint32(h))=uint8(cE)
*_i32(a,uint32(b)+100)=h+1
*_i32(a,uint32(b)+96)=p
Fn9007(m,2,b+96)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto at
au:cL=Fn10962(m,9790193,23)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto l
av:Fn9015(m)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn8766(m,-33)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto aw
ax:dj=Fn10962(m,9790217,17)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
Fn9012(m,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm=Fn10962(m,9782764,4)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do=Fn10962(m,9606684,73)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq=Fn10962(m,9819170,75)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds=Fn10962(m,9783417,5)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du=Fn10962(m,9782764,4)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw=Fn10962(m,9782710,53)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
dy=Fn10962(m,9815958,89)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=Fn10962(m,9783417,5)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC=Fn10962(m,9782764,4)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE=Fn10962(m,9604105,67)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=Fn10962(m,9791502,76)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=Fn10962(m,9783417,5)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK=Fn10962(m,9783423,5)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM=Fn10962(m,9604575,80)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO=Fn10962(m,9783458,54)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ=Fn10962(m,9716556,78)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=Fn10962(m,9605361,74)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=Fn10962(m,9783513,60)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW=Fn10962(m,9604494,66)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=Fn10962(m,9605573,69)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0=Fn10962(m,9783574,62)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2=Fn10962(m,9783429,6)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4=Fn10962(m,9782764,4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6=Fn10962(m,9717670,76)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8=Fn10962(m,9609156,74)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=Fn10962(m,9608973,79)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=Fn10962(m,9609078,77)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee=Fn10962(m,9608627,75)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
eg=Fn10962(m,9608001,75)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=Fn10962(m,9608077,75)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn10962(m,9716719,78)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em=Fn10962(m,9608886,78)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo=Fn10962(m,9817514,69)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=Fn10962(m,9783417,5)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn9013(m)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto q
ay:fA=Fn10962(m,9338785,20)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto r
goto r
}
func Fn14981(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var eS,eT,eU,e,eV,eW,av,aw,ax,ay,az,a3,a4,eX,eY,a5 int32
var eZ,e0,e1,aa,A,k,b,f,b0,d,g,b1,e2,e3,e4,b2 int32
var e5,l,a6,e6,G,n,b3,b4,e7,e8,b5,b6,e9,b7,b8,a7 int32
var b9,fa,ca,fb,cb,cc,a8,ab,a9,ba,v,cd,fc,fd,fe,aA int32
var B,ce,cf,H,i,ac,aB,aC,cg,t,ff,bb,fg,I,o,ch int32
var ci,fh,fi,cj,ck,fj,cl,cm,bc,cn,fk,co,fl,cp,cq,bd int32
var ad,be,bf,w,cr,fm,fn,fo,aD,C,cs,ct,J,u,fp,bg int32
var cu,fq,ae,fr,bh,bi,fs,ft,cv,cw,cx,cy,bj,bk,fu,cz int32
var cA,fv,cB,cC,af,ag,cD,fw,cE,aE,aF,D,fx,cF,cG,cH int32
var cI,h,fy,K,p,cJ,cK,fz,fA,cL,cM,fB,cN,cO,bl,cP int32
var fC,cQ,fD,cR,cS,bm,ah,bn,bo,x,cT,fE,fF,fG,aG,E int32
var cU,cV,L,q,cW,bp,cX,bq,fH,br,bs,cY,bt,cZ,bu,aH int32
var c0,c1,bv,aI,bw,bx,ai,fI,fJ,c2,by,fK,bz,bA,c3,bB int32
var c4,bC,aJ,bD,bE,fL,fM,fN,c5,fO,c6,c7,bF,c8,c9,fP int32
var fQ,fR,fS,fT,da,fU,aj,fV,fW,fX,j,bG,db,dc,dd,fY int32
var fZ,de,f0,df,f1,dg,f2,f3,f4,f5,dh,di,dj,f6,ak,f7 int32
var f8,y,f9,N,r,dk,dl,ga,gb,dm,dn,gc,do,dp,bH,dq int32
var gd,dr,ge,ds,dt,bI,al,bJ,bK,z,du,gf,gg,gh,aK,F int32
var dv,dw,O,s,dx,gi,gj,dy,dz,dA,bL,bM,bN,am,dB,an int32
var bO,gk,dC,dD,dE,aL,dF,dG,aM,gl,bP,dH,bQ,dI,gm,gn int32
var dJ,dK,gp,gq,gr,gs,aN,gt,dL,bR,ao,gu,aO,gv,bS,dM int32
var bT,gw,bU,bV,P,gx,gy,dN,dO,ap,dP,gz,aP,dQ,aq,gA int32
var gB,gC,gD,dR,dS,dT,gE,aQ,gF,dU,aR,dV,dW,dX,dY,dZ int32
var aS,d0,aT,Q,gG,d1,ar,gH,gI,d2,bW,aU,d3,d4,aV,d5 int32
var bX,gJ,d6,gK,gL,gM,d7,d8,d9,gN,aW,gO,ea,aX,eb,ec int32
var ed,ee,ef,as,at,gP,gQ,eg,eh,ei,ej,gR,gS,bY,ek,gT int32
var el,em,gU,gV,en,gW,eo,c int32
var ep,gX,R,gY,eq,er,gZ,g0,g1,g2,S,aY,es,et,T,g3 int64
var eu,ev,g4,g5,g6,g7,U,aZ,ew,ex,g8,g9,a0,ey,ez,eA int64
var V,ha,eB,eC,hb,hc,hd,he,W,a1,eD,eE,hf,eF,eG,eH int64
var au,hg,X,hh,eI,eJ,hi,hj,hk,hl,Y,a2,eK,eL,hm,eM int64
var eN,Z,hn,eO,eP,eQ,eR,bZ,ho,hp int64
eS=m.G0
eT=m.G4
if eS-eT<65536{goto ag
}
eU=m.G0
e=eU-16
m.G0=e
eV= *_i32(a,uint32(l0)+uint32(_consts[34]))
if eV!=0{goto ah
}
av=0
ai:aw= *_i32(a,uint32(l2)+4)
ax= *_i32(a,uint32(l2)+8)
if uint32(aw)<uint32(ax){goto aj
}
ay= *_i32(a,uint32(l1)+8)
az= *_i32(a,uint32(l1)+4)
if uint32(az)<uint32(ay){goto ak
}
a3= *_i32(a,uint32(l1))
a4= *_i32(a,uint32(l2))
eX= *_i32(a,uint32(l0)+uint32(_consts[35]))
if eX!=1{goto A
}
eY= *_i32(a,uint32(l0)+uint32(_consts[36]))
if eY==0{goto A
}
a5= -104
eZ= *_i32(a,uint32(l0)+uint32(_consts[37]))
if eZ!=a3{c=a5
goto a
}
e0= *_i32(a,uint32(l0)+uint32(_consts[38]))
if e0!=ay{c=a5
goto a
}
e1= *_i32(a,uint32(l0)+uint32(_consts[39]))
if e1!=az{c=a5
goto a
}
A:aa=a3+az
A=aw+a4
k=aw-ax
b=l0+95784
f=ax+a4
b0=a3+ay
d=b0
g=f
b:b1= *_i32(a,uint32(l0)+uint32(_consts[36]))
if b1!=4{goto al
}
bT=aa-d
gw= *_i32(a,uint32(l0)+uint32(_consts[40]))
bU= *_i32(a,uint32(l0)+uint32(_consts[41]))
bV=gw-bU
if uint32(bT)<uint32(bV){goto am
}
P=bV
an:if P!=0{goto ao
}
dN=bU
ap:dO=P+dN
*_i32(a,uint32(l0)+uint32(_consts[41]))=dO
if d!=0{goto aq
}
ap=0
ar:if uint32(bT)<uint32(bV){as=ap
at=g
goto m
}
*_i32(a,uint32(l0)+uint32(_consts[36]))=2
ho= *_i64(a,uint32(l0)+uint32(_consts[42]))
dP= *_i32(a,uint32(l0)+uint32(_consts[43]))
if uint64(ho)<=uint64(base.I64_extend_i32_u(dP)){d=ap
goto b
}
gz= *_i32(a,uint32(l0)+uint32(_consts[44]))
if uint32(gz+dO)<=uint32(dP){d=ap
goto b
}
*_i64(a,uint32(l0)+uint32(_consts[41]))=0
d=ap
goto b
ag:base.Wasm_trap_unreachable()
for{}
ah:eW= *_i32(a,uint32(l0)+uint32(_consts[45]))
av=base.B2i32(eW!=0)
goto ai
a:m.G0=e+16
return c
aj:c= -72
goto a
ak:c= -70
goto a
m:gP= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+8)=at-gP
gQ= *_i32(a,uint32(l1))
eg=as-gQ
*_i32(a,uint32(l1)+8)=eg
*_i32(a,uint32(l0)+uint32(_consts[38]))=eg
hp= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+uint32(_consts[37]))=hp
if at!=f{goto B
}
if as!=b0{goto B
}
eh= *_i32(a,uint32(l0)+uint32(_consts[46]))
*_i32(a,uint32(l0)+uint32(_consts[46]))=eh+1
if eh<15{goto u
}
if ay==az{goto as
}
if aw!=ax{goto u
}
c= -82
goto a
at: *_i32(a,uint32(l0)+uint32(_consts[36]))=0
as=ee
at=ef
goto m
C:goto at
D:aT= *_i32(a,uint32(l0)+uint32(_consts[47]))
Q=aS-aT
if d0!=7{goto au
}
d2=A-g
if uint32(Q)<uint32(d2){goto av
}
bW=d2
aw:if bW!=0{aU=bW
d3=aT
goto E
}
ax:d4=0
aV=g
ay:if uint32(d4)<uint32(Q){as=d
at=aV
goto m
}
d5=0
*_i32(a,uint32(l0)+uint32(_consts[47]))=d5
bX= *_i32(a,uint32(l0)+uint32(_consts[48]))
gJ=base.B2i32(bX==7)
d6= *_i32(a,uint32(l0)+uint32(_consts[49]))
gK= *_i32(a,uint32(l0)+uint32(_consts[35]))
if gK==d5{goto az
}
if bX==7{goto aA
}
ea=aa-d
aB:aX=Fn14979(m,l0,d,ea,d6,aS)
a=m.M
if 4294967176<uint32(aX){c=aX
goto a
}
eb=0
if eb<aX{goto aC
}
ec=eb
aD:ed=d+ec
aE: *_i32(a,uint32(l0)+uint32(_consts[36]))=2
d=ed
g=aV
goto b
F:if uint32(aq)<=uint32(bR){goto aF
}
if g==A{goto aG
}
*_i32(a,uint32(l0)+uint32(_consts[36]))=3
aS=dQ
d0=ao
goto D
G:if aP==0{ee=d
ef=g
goto C
}
dQ=aP
aq=aP
goto F
aH:c= -1
goto a
al:switch b1{case 0:goto aI
case 1:goto aJ
case 2:case 3:goto aK
default:goto aH
}
aL:bR=A-g
ao= *_i32(a,uint32(l0)+uint32(_consts[48]))
if 2<=uint32(ao-3){goto aM
}
aO= *_i32(a,uint32(l0)+uint32(_consts[50]))
gv= *_i32(a,uint32(l0)+uint32(_consts[51]))
if gv!=0{aP=aO
goto G
}
if uint32(bR)<uint32(aO){goto aN
}
bS=aO
aO:if uint32(bS)<=1{goto aP
}
dM=bS
aQ:dQ=aO
aq=dM
goto F
H:a6= *_i32(a,uint32(l0)+uint32(_consts[52]))
e6=m.G0
G=e6-16
if b!=0{goto I
}
if l==0{goto I
}
i= -1
c:if 4294967176<uint32(i){goto aR
}
if i!=0{goto aS
}
ae=0
if av==ae{ag=ae
goto n
}
fr= *_i32(a,uint32(l0)+uint32(_consts[53]))
if fr!=0{ag=ae
goto n
}
bh= *_i32(a,uint32(l0)+uint32(_consts[45]))
bi= *_i32(a,uint32(l0)+uint32(_consts[54]))
*_i32(a,uint32(e))=bi
fs= *_i32(a,uint32(bh))
ft= *_i32(a,uint32(bh)+4)
cv=ft-1
cw=4
if e&7==0{goto aT
}
if e==0{goto J
}
g9=int64(*_u32(a,uint32(e)))
a0=base.I64_rotl(g9*-7046029288634856825^(base.I64_extend_i32_u(cw)+2870177450012600261),int64(23))*-4417276706812531889+1609587929392839161
K:ey=(int64(uint64(a0)>>33)^a0)* -4417276706812531889
ez=(int64(uint64(ey)>>29)^ey)*1609587929392839161
cx=cv&base.I32_wrap_i64(int64(uint64(ez)>>32)^ez)
cy= *_i32(a,uint32(fs+cx<<2))
if cy==0{af=ae
goto L
}
bj=cx
bk=cy
aU:if bk==0{goto aV
}
fu= *_i32(a,uint32(bk)+uint32(_consts[55]))
cz=fu
aW:cA= *_i32(a,uint32(bh))
if cz==bi{goto aX
}
cB=(bj+1)&cv
cC= *_i32(a,uint32(cA+cB<<2))
if cC!=0{bj=cB
bk=cC
goto aU
}
af=ae
L:if bi==0{ag=af
goto n
}
if af!=0{ag=af
goto n
}
c= -32
goto a
aI:b2=0
*_i32(a,uint32(l0)+uint32(_consts[47]))=b2
*_i32(a,uint32(l0)+uint32(_consts[36]))=1
ep=0
*_i64(a,uint32(l0)+uint32(_consts[41]))=ep
*_i64(a,uint32(l0)+uint32(_consts[56]))=ep
gX= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+uint32(_consts[37]))=gX
e5= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+uint32(_consts[38]))=e5
l=b2
goto H
aK:e3= *_i32(a,uint32(l0)+uint32(_consts[48]))
e4= *_i32(a,uint32(l0)+uint32(_consts[50]))
aS=e4
d0=e3
goto D
aJ:e2= *_i32(a,uint32(l0)+uint32(_consts[56]))
l=e2
goto H
I:if a6!=0{goto aY
}
n=5
aZ:if uint32(l)<uint32(n){goto a0
}
R=0
*_i64(a,uint32(l0)+uint32(_consts[57]))=R
*_i64(a,uint32(l0)+uint32(_consts[58]))=R
*_i64(a,uint32(l0)+uint32(_consts[59]))=R
*_i64(a,uint32(l0)+uint32(_consts[44]))=R
*_i64(a,uint32(l0)+uint32(_consts[60]))=R
*_i64(a,uint32(l0)+uint32(_consts[42]))=R
if a6==1{goto M
}
b5= *_i32(a,uint32(l0)+uint32(_consts[61]))
if b5== -47205080{goto M
}
if b5&-16!=407710288{goto a1
}
b6=8
if uint32(l)<uint32(b6){H=b6
goto g
}
*_i32(a,uint32(l0)+uint32(_consts[53]))=1
e9= *_i32(a,uint32(l0)+uint32(_consts[61]))
*_i32(a,uint32(l0)+uint32(_consts[59]))=8
*_i32(a,uint32(l0)+uint32(_consts[54]))=e9-407710288
gY=int64(*_u32(a,uint32(l0)+uint32(_consts[62])))
*_i64(a,uint32(l0)+uint32(_consts[42]))=gY
i=0
goto c
g:i=H
goto c
aY:n=1
goto aZ
a0:if l==0{H=n
goto g
}
if a6==1{H=n
goto g
}
*_i32(a,uint32(G)+12)= -47205080
b3=0
b4=base.B2i32(l==b3)
if b4==b3{goto a2
}
a3:e7= *_i32(a,uint32(G)+12)
if e7== -47205080{H=n
goto g
}
*_i32(a,uint32(G)+12)=407710288
if b4==0{goto a4
}
a5:e8= *_i32(a,uint32(G)+12)
if e8&-16==407710288{H=n
goto g
}
i= -10
goto c
a2:base.MemoryCopy(m,G+12,b,l)
goto a3
a4:base.MemoryCopy(m,G+12,b,l)
goto a5
M:b7=b+n
b8=b7-1
a7=int32(*_u8(a,uint32(b8)))
b9=2
fa= *_i32(a,uint32(a7&3<<(uint(b9)%32))+uint32(_consts[63]))
ca=int32(uint32(a7)>>6)
fb= *_i32(a,uint32(ca<<(uint(b9)%32))+uint32(_consts[64]))
cb=int32(uint32(a7&32)>>5)
cc=0
a8=fa+n+fb+base.B2i32(cb==cc)+cb&base.B2i32(ca==cc)
if uint32(l)<uint32(a8){goto a6
}
*_i32(a,uint32(l0)+uint32(_consts[59]))=a8
ab=int32(*_u8(a,uint32(b8)))
if ab&8!=0{goto a7
}
a9=ab&32
if a9==0{goto a8
}
v=n
er=0
a9:cd=ab&3
switch cd-1{case 0:goto ba
case 1:goto bb
case 2:goto bc
default:aA=cd
B=v
}
v:ce=1
switch int32(uint32(ab)>>6)-ce{case 0:goto bd
case 1:goto be
case 2:goto bf
default:}
if a9==0{S= -1
goto o
}
gZ=int64(*_u8(a,uint32(b+B)))
S=gZ
o: *_i32(a,uint32(l0)+uint32(_consts[58]))=int32(uint32(ab)>>2)&ce
*_i32(a,uint32(l0)+uint32(_consts[54]))=aA
*_i64(a,uint32(l0)+uint32(_consts[42]))=S
cf=0
*_i32(a,uint32(l0)+uint32(_consts[53]))=cf
if a9!=0{goto bg
}
aY=er
bh: *_i64(a,uint32(l0)+uint32(_consts[60]))=aY
es=131072
if uint64(es)<=uint64(aY){goto bi
}
et=aY
bj: *_u32(a,uint32(l0)+uint32(_consts[44]))=uint32(et)
H=cf
goto g
a1:i= -10
goto c
a6:i=a8
goto c
a7:i= -14
goto c
a8:ba=int32(*_u8(a,uint32(b7)))
if!(167<uint32(ba)){eq=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(ba)>>3)+10))%64)
v=n+1
er=base.I64_extend_i32_u(ba&7)*int64(uint64(eq)>>3)+eq
goto a9
}
i= -16
goto c
bc:fe= *_i32(a,uint32(b+v))
aA=fe
B=v+4
goto v
bb:fd=int32(*_u16(a,uint32(b+v)))
aA=fd
B=v+2
goto v
ba:fc=int32(*_u8(a,uint32(b+v)))
aA=fc
B=v+1
goto v
bf:g2= *_i64(a,uint32(b+B))
S=g2
goto o
be:g1=int64(*_u32(a,uint32(b+B)))
S=g1
goto o
bd:g0=int64(*_u16(a,uint32(b+B)))
S=g0+256
goto o
bg:aY=S
goto bh
bi:et=es
goto bj
aR:c=i
goto a
aS:ac= *_i32(a,uint32(l0)+uint32(_consts[56]))
aB=i-ac
aC=A-g
if uint32(aC)<uint32(aB){goto bk
}
if aB!=0{goto bl
}
bm: *_i32(a,uint32(l0)+uint32(_consts[56]))=i
g=aB+g
goto b
bk:if g!=A{goto bn
}
t=ac
bo:ff= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+8)=ff
bb= *_i32(a,uint32(l0)+uint32(_consts[52]))
fg=m.G0
I=fg-16
if b!=0{goto N
}
if t==0{goto N
}
u= -1
d:if 4294967176<uint32(u){c=u
goto a
}
fp= *_i32(a,uint32(l0)+uint32(_consts[52]))
if fp!=0{goto bp
}
bg=6
bq:if uint32(i)<uint32(bg){goto br
}
cu=i
bs:fq= *_i32(a,uint32(l0)+uint32(_consts[56]))
c=cu-fq+3
goto a
bn:if aC!=0{goto bt
}
bu:cg=ac+aC
*_i32(a,uint32(l0)+uint32(_consts[56]))=cg
t=cg
goto bo
bt:base.MemoryCopy(m,ac+b,g,aC)
goto bu
N:if bb!=0{goto bv
}
o=5
bw:if uint32(t)<uint32(o){goto bx
}
T=0
*_i64(a,uint32(l0)+uint32(_consts[57]))=T
*_i64(a,uint32(l0)+uint32(_consts[58]))=T
*_i64(a,uint32(l0)+uint32(_consts[59]))=T
*_i64(a,uint32(l0)+uint32(_consts[44]))=T
*_i64(a,uint32(l0)+uint32(_consts[60]))=T
*_i64(a,uint32(l0)+uint32(_consts[42]))=T
if bb==1{goto O
}
cj= *_i32(a,uint32(l0)+uint32(_consts[61]))
if cj== -47205080{goto O
}
if cj&-16!=407710288{goto by
}
ck=8
if uint32(t)<uint32(ck){J=ck
goto h
}
*_i32(a,uint32(l0)+uint32(_consts[53]))=1
fj= *_i32(a,uint32(l0)+uint32(_consts[61]))
*_i32(a,uint32(l0)+uint32(_consts[59]))=8
*_i32(a,uint32(l0)+uint32(_consts[54]))=fj-407710288
g3=int64(*_u32(a,uint32(l0)+uint32(_consts[62])))
*_i64(a,uint32(l0)+uint32(_consts[42]))=g3
u=0
goto d
h:u=J
goto d
bv:o=1
goto bw
bx:if t==0{J=o
goto h
}
if bb==1{J=o
goto h
}
*_i32(a,uint32(I)+12)= -47205080
ch=0
ci=base.B2i32(t==ch)
if ci==ch{goto bz
}
bA:fh= *_i32(a,uint32(I)+12)
if fh== -47205080{J=o
goto h
}
*_i32(a,uint32(I)+12)=407710288
if ci==0{goto bB
}
bC:fi= *_i32(a,uint32(I)+12)
if fi&-16==407710288{J=o
goto h
}
u= -10
goto d
bz:base.MemoryCopy(m,I+12,b,t)
goto bA
bB:base.MemoryCopy(m,I+12,b,t)
goto bC
O:cl=b+o
cm=cl-1
bc=int32(*_u8(a,uint32(cm)))
cn=2
fk= *_i32(a,uint32(bc&3<<(uint(cn)%32))+uint32(_consts[63]))
co=int32(uint32(bc)>>6)
fl= *_i32(a,uint32(co<<(uint(cn)%32))+uint32(_consts[64]))
cp=int32(uint32(bc&32)>>5)
cq=0
bd=fk+o+fl+base.B2i32(cp==cq)+cp&base.B2i32(co==cq)
if uint32(t)<uint32(bd){goto bD
}
*_i32(a,uint32(l0)+uint32(_consts[59]))=bd
ad=int32(*_u8(a,uint32(cm)))
if ad&8!=0{goto bE
}
be=ad&32
if be==0{goto bF
}
w=o
ev=0
bG:cr=ad&3
switch cr-1{case 0:goto bH
case 1:goto bI
case 2:goto bJ
default:aD=cr
C=w
}
w:cs=1
switch int32(uint32(ad)>>6)-cs{case 0:goto bK
case 1:goto bL
case 2:goto bM
default:}
if be==0{U= -1
goto p
}
g4=int64(*_u8(a,uint32(b+C)))
U=g4
p: *_i32(a,uint32(l0)+uint32(_consts[58]))=int32(uint32(ad)>>2)&cs
*_i32(a,uint32(l0)+uint32(_consts[54]))=aD
*_i64(a,uint32(l0)+uint32(_consts[42]))=U
ct=0
*_i32(a,uint32(l0)+uint32(_consts[53]))=ct
if be!=0{goto bN
}
aZ=ev
bO: *_i64(a,uint32(l0)+uint32(_consts[60]))=aZ
ew=131072
if uint64(ew)<=uint64(aZ){goto bP
}
ex=aZ
bQ: *_u32(a,uint32(l0)+uint32(_consts[44]))=uint32(ex)
J=ct
goto h
by:u= -10
goto d
bD:u=bd
goto d
bE:u= -14
goto d
bF:bf=int32(*_u8(a,uint32(cl)))
if!(167<uint32(bf)){eu=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(bf)>>3)+10))%64)
w=o+1
ev=base.I64_extend_i32_u(bf&7)*int64(uint64(eu)>>3)+eu
goto bG
}
u= -16
goto d
bJ:fo= *_i32(a,uint32(b+w))
aD=fo
C=w+4
goto w
bI:fn=int32(*_u16(a,uint32(b+w)))
aD=fn
C=w+2
goto w
bH:fm=int32(*_u8(a,uint32(b+w)))
aD=fm
C=w+1
goto w
bM:g7= *_i64(a,uint32(b+C))
U=g7
goto p
bL:g6=int64(*_u32(a,uint32(b+C)))
U=g6
goto p
bK:g5=int64(*_u16(a,uint32(b+C)))
U=g5+256
goto p
bN:aZ=U
goto bO
bP:ex=ew
goto bQ
bp:bg=2
goto bq
br:cu=bg
goto bs
bl:base.MemoryCopy(m,ac+b,g,aB)
goto bm
n:cD=0
if base.B2i32(g-f==l)&base.B2i32(a4!=cD)==cD{goto k
}
eA= *_i64(a,uint32(l0)+uint32(_consts[42]))
if eA== -1{goto k
}
fw= *_i32(a,uint32(l0)+uint32(_consts[53]))
if fw==1{goto k
}
cE=aa-d
if uint64(base.I64_extend_i32_u(cE))<uint64(eA){goto k
}
aE= *_i32(a,uint32(l0)+uint32(_consts[52]))
aF=m.G0
D=aF+ -64
m.G0=D
if uint32(k)<8{goto x
}
if aE!=0{goto x
}
fx= *_i32(a,uint32(f))
if fx&-16!=407710288{goto x
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=0
cF= *_i32(a,uint32(f)+4)
cG=cF+8
if uint32(k)<uint32(cG){goto bR
}
cH=cG
bS:if 4294967287<uint32(cF){goto bT
}
cI=cH
bU: *_i32(a,uint32(e)+4)=cI
l:m.G0=D- -64
bE= *_i32(a,uint32(e)+4)
if uint32(k)<uint32(bE){goto k
}
if av!=0{goto bV
}
fL= *_i32(a,uint32(l0)+uint32(_consts[65]))
switch fL+1{case 0:goto P
default:case 2:goto bW
}
fM= *_i32(a,uint32(l0)+uint32(_consts[66]))
Fn14966(m,fM)
a=m.M
fN=m.ExcPending
if fN!=0{goto q
}
c5=0
*_i32(a,uint32(l0)+uint32(_consts[65]))=c5
*_i64(a,uint32(l0)+uint32(_consts[66]))=0
c6=c5
bX:c7=c6
bY:bF=Fn14977(m,l0,d,cE,f,bE,c7,0)
a=m.M
if 4294967176<uint32(bF){c=bF
goto a
}
c8=0
*_i32(a,uint32(l0)+uint32(_consts[50]))=c8
if d!=0{goto bZ
}
c9=c8
b0:ee=c9
ef=bE+f
goto C
J:a0=2870177450012600261
goto K
aT:if e==0{goto J
}
g8=int64(*_u32(a,uint32(e)))
a0=base.I64_rotl(g8*-7046029288634856825^(base.I64_extend_i32_u(cw)+2870177450012600261),int64(23))*-4417276706812531889+1609587929392839161
goto K
aV:cz=0
goto aW
aX:fv= *_i32(a,uint32(cA+bj<<2))
af=fv
goto L
k:fP= *_i32(a,uint32(l0)+uint32(_consts[35]))
if fP!=1{goto r
}
fQ= *_i32(a,uint32(l0)+uint32(_consts[53]))
if fQ==1{goto r
}
eH= *_i64(a,uint32(l0)+uint32(_consts[42]))
if eH== -1{goto r
}
if uint64(eH)<=uint64(base.I64_extend_i32_u(aa-d)){goto r
}
c= -70
goto a
x:h=aF+ -48
fy=m.G0
K=fy-16
if f!=0{goto Q
}
if k==0{goto Q
}
q= -1
e:if 4294967177<=uint32(q){goto b1
}
if q!=0{goto b2
}
cW= *_i32(a,uint32(D)+40)
bp=f+cW
cX=k-cW
bq=aF+ -60
if uint32(cX)<3{bu= -72
goto R
}
fH=int32(*_u8(a,uint32(bp)+2))
br=int32(*_u16(a,uint32(bp)))
bs=1
*_i32(a,uint32(bq)+4)=br&bs
cY=3
bt=int32(uint32(br)>>(uint(bs)%32))&cY
*_i32(a,uint32(bq))=bt
cZ=int32(uint32(br|fH<<16)>>(uint(cY)%32))
*_i32(a,uint32(bq)+8)=cZ
switch bt-bs{case 0:bu=bt
goto R
default:case 2:goto b3
}
bu=cZ
R:aH=bu
b4:if 4294967176<uint32(aH){bD=aH
goto S
}
c0=bp
c1=aH
bv=cX
aI=1
b5:bw=c1+3
if uint32(bv)<uint32(bw){goto b6
}
bx=bv-bw
ai=c0+bw
fI= *_i32(a,uint32(D)+8)
if fI!=0{goto b7
}
by=aF+ -60
if uint32(bx)<3{bC= -72
goto T
}
fK=int32(*_u8(a,uint32(ai)+2))
bz=int32(*_u16(a,uint32(ai)))
bA=1
*_i32(a,uint32(by)+4)=bz&bA
c3=3
bB=int32(uint32(bz)>>(uint(bA)%32))&c3
*_i32(a,uint32(by))=bB
c4=int32(uint32(bz|fK<<16)>>(uint(c3)%32))
*_i32(a,uint32(by)+8)=c4
switch bB-bA{case 0:bC=bB
goto T
default:case 2:goto b8
}
bC=c4
T:aJ=bC
b9:if uint32(aJ)<4294967177{c0=ai
c1=aJ
bv=bx
aI=aI+1
goto b5
}
bD=aJ
S: *_i64(a,uint32(e)+8)= -2
*_i32(a,uint32(e)+4)=bD
goto l
bR:cH= -72
goto bS
bT:cI= -14
goto bU
Q:if aE!=0{goto ca
}
p=5
cb:if uint32(k)<uint32(p){goto cc
}
V=0
*_i64(a,uint32(h)+40)=V
*_i64(a,uint32(h)+32)=V
*_i64(a,uint32(h)+24)=V
*_i64(a,uint32(h)+16)=V
*_i64(a,uint32(h)+8)=V
*_i64(a,uint32(h))=V
if aE==1{goto U
}
cL= *_i32(a,uint32(f))
if cL== -47205080{goto U
}
if cL&-16!=407710288{goto cd
}
cM=8
if uint32(k)<uint32(cM){L=cM
goto i
}
*_i32(a,uint32(h)+20)=1
fB= *_i32(a,uint32(f))
*_i32(a,uint32(h)+24)=8
*_i32(a,uint32(h)+28)=fB-407710288
ha=int64(*_u32(a,uint32(f)+4))
*_i64(a,uint32(h))=ha
q=0
goto e
i:q=L
goto e
ca:p=1
goto cb
cc:if k==0{L=p
goto i
}
if aE==1{L=p
goto i
}
*_i32(a,uint32(K)+12)= -47205080
cJ=0
cK=base.B2i32(k==cJ)
if cK==cJ{goto ce
}
cf:fz= *_i32(a,uint32(K)+12)
if fz== -47205080{L=p
goto i
}
*_i32(a,uint32(K)+12)=407710288
if cK==0{goto cg
}
ch:fA= *_i32(a,uint32(K)+12)
if fA&-16==407710288{L=p
goto i
}
q= -10
goto e
ce:base.MemoryCopy(m,K+12,f,k)
goto cf
cg:base.MemoryCopy(m,K+12,f,k)
goto ch
U:cN=f+p
cO=cN-1
bl=int32(*_u8(a,uint32(cO)))
cP=2
fC= *_i32(a,uint32(bl&3<<(uint(cP)%32))+uint32(_consts[63]))
cQ=int32(uint32(bl)>>6)
fD= *_i32(a,uint32(cQ<<(uint(cP)%32))+uint32(_consts[64]))
cR=int32(uint32(bl&32)>>5)
cS=0
bm=fC+p+fD+base.B2i32(cR==cS)+cR&base.B2i32(cQ==cS)
if uint32(k)<uint32(bm){goto ci
}
*_i32(a,uint32(h)+24)=bm
ah=int32(*_u8(a,uint32(cO)))
if ah&8!=0{goto cj
}
bn=ah&32
if bn==0{goto ck
}
x=p
eC=0
cl:cT=ah&3
switch cT-1{case 0:goto cm
case 1:goto cn
case 2:goto co
default:aG=cT
E=x
}
y:cU=1
switch int32(uint32(ah)>>6)-cU{case 0:goto cp
case 1:goto cq
case 2:goto cr
default:}
if bn==0{W= -1
goto s
}
hb=int64(*_u8(a,uint32(f+E)))
W=hb
s: *_i32(a,uint32(h)+32)=int32(uint32(ah)>>2)&cU
*_i32(a,uint32(h)+28)=aG
*_i64(a,uint32(h))=W
cV=0
*_i32(a,uint32(h)+20)=cV
if bn!=0{goto cs
}
a1=eC
ct: *_i64(a,uint32(h)+8)=a1
eD=131072
if uint64(eD)<=uint64(a1){goto cu
}
eE=a1
cv: *_u32(a,uint32(h)+16)=uint32(eE)
L=cV
goto i
cd:q= -10
goto e
ci:q=bm
goto e
cj:q= -14
goto e
ck:bo=int32(*_u8(a,uint32(cN)))
if!(167<uint32(bo)){eB=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(bo)>>3)+10))%64)
x=p+1
eC=base.I64_extend_i32_u(bo&7)*int64(uint64(eB)>>3)+eB
goto cl
}
q= -16
goto e
co:fG= *_i32(a,uint32(f+x))
aG=fG
E=x+4
goto y
cn:fF=int32(*_u16(a,uint32(f+x)))
aG=fF
E=x+2
goto y
cm:fE=int32(*_u8(a,uint32(f+x)))
aG=fE
E=x+1
goto y
cr:he= *_i64(a,uint32(f+E))
W=he
goto s
cq:hd=int64(*_u32(a,uint32(f+E)))
W=hd
goto s
cp:hc=int64(*_u16(a,uint32(f+E)))
W=hc+256
goto s
cs:a1=W
goto ct
cu:eE=eD
goto cv
b1: *_i64(a,uint32(e)+8)= -2
*_i32(a,uint32(e)+4)=q
goto l
b2: *_i64(a,uint32(e)+8)= -2
*_i32(a,uint32(e)+4)= -72
goto l
b3:aH= -20
goto b4
b6:bD= -72
goto S
b7:fJ= *_i32(a,uint32(D)+48)
if fJ!=0{goto cw
}
c2=ai
cx: *_i32(a,uint32(e))=aI
*_i32(a,uint32(e)+4)=c2-f
hf=int64(*_u32(a,uint32(D)+32))
eF= *_i64(a,uint32(D)+16)
if eF== -1{goto cy
}
eG=eF
cz: *_i64(a,uint32(e)+8)=eG
goto l
cw:if!(uint32(bx)<=3){c2=ai+4
goto cx
}
*_i64(a,uint32(e)+8)= -2
*_i32(a,uint32(e)+4)= -72
goto l
cy:eG=hf*base.I64_extend_i32_u(aI)
goto cz
b8:aJ= -20
goto b9
bV:c7=ag
goto bY
P:fO= *_i32(a,uint32(l0)+uint32(_consts[67]))
c6=fO
goto bX
bW: *_i32(a,uint32(l0)+uint32(_consts[65]))=0
goto P
q:return 0
bZ:c9=bF+d
goto b0
r:if av==0{goto cA
}
aj=ag
cB:if aj==0{goto cC
}
fV= *_i32(a,uint32(l0)+uint32(_consts[68]))
fW= *_i32(a,uint32(aj)+4)
fX= *_i32(a,uint32(aj)+8)
*_i32(a,uint32(l0)+uint32(_consts[69]))=base.B2i32(fV!=fW+fX)
j=aj
bG=0
V:au=0
*_i64(a,uint32(l0)+uint32(_consts[70]))=au
*_i64(a,uint32(l0)+uint32(_consts[71]))=au
*_i64(a,uint32(l0)+uint32(_consts[72]))=au
*_i64(a,uint32(l0)+uint32(_consts[73]))=au
*_i32(a,uint32(l0)+uint32(_consts[74]))=201326604
*_i32(a,uint32(l0)+uint32(_consts[75]))=0
*_i64(a,uint32(l0)+uint32(_consts[76]))=au
db=1
*_i32(a,uint32(l0)+uint32(_consts[77]))=db
*_i64(a,uint32(l0)+uint32(_consts[51]))=3
*_i32(a,uint32(l0))=l0+16
*_i32(a,uint32(l0)+4)=l0+6176
*_i32(a,uint32(l0)+8)=l0+4120
*_i32(a,uint32(l0)+12)=l0+10280
dc= *_i32(a,uint32(l0)+uint32(_consts[52]))
if dc!=0{goto cD
}
dd=5
cE: *_i32(a,uint32(l0)+uint32(_consts[50]))=dd
hg= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(l0)+uint32(_consts[79]))=hg
fY= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(l0)+uint32(_consts[81]))=fY
if bG==0{goto cF
}
ak=dc
cG:if ak!=0{goto W
}
f7= *_i32(a,uint32(l0)+uint32(_consts[61]))
if f7&-16!=407710288{goto W
}
f8= *_i32(a,uint32(l0)+uint32(_consts[62]))
dz=f8
dA=7
cH: *_i32(a,uint32(l0)+uint32(_consts[48]))=dA
*_i32(a,uint32(l0)+uint32(_consts[50]))=dz
eM=1024
eN= *_i64(a,uint32(l0)+uint32(_consts[60]))
if uint64(eN)<=uint64(eM){goto cI
}
Z=eN
cJ: *_i64(a,uint32(l0)+uint32(_consts[60]))=Z
hn=int64(*_u32(a,uint32(l0)+uint32(_consts[82])))
if uint64(hn)<uint64(Z){goto cK
}
bL= *_i32(a,uint32(l0)+uint32(_consts[44]))
bM= *_i32(a,uint32(l0)+uint32(_consts[83]))
if bM!=0{goto cL
}
am=bL
cM:dB=4
if uint32(am)<=uint32(dB){goto cN
}
an=am
cO:bO=0
gk= *_i32(a,uint32(l0)+uint32(_consts[35]))
if gk==bO{goto cP
}
aL=bO
cQ:dF= *_i32(a,uint32(l0)+uint32(_consts[43]))
dG= *_i32(a,uint32(l0)+uint32(_consts[84]))
aM=aL+an
if uint32(aM*3)<=uint32(dF+dG){goto cR
}
bP=bO
cS: *_i32(a,uint32(l0)+uint32(_consts[85]))=bP
if uint32(dG)<uint32(an){goto X
}
if uint32(dF)<uint32(aL){goto X
}
if uint32(bP)<128{goto Y
}
X:dH= *_i32(a,uint32(l0)+uint32(_consts[86]))
if dH!=0{goto cT
}
bQ= *_i32(a,uint32(l0)+uint32(_consts[49]))
if bQ==0{goto Z
}
dI= *_i32(a,uint32(l0)+uint32(_consts[87]))
if dI!=0{goto cU
}
Fn38023(m,bQ)
a=m.M
Z:dJ=0
*_i32(a,uint32(l0)+uint32(_consts[43]))=dJ
*_i32(a,uint32(l0)+uint32(_consts[84]))=dJ
dK= *_i32(a,uint32(l0)+uint32(_consts[88]))
if dK!=0{goto cV
}
gs=Fn38022(m,aM)
a=m.M
aN=gs
cW: *_i32(a,uint32(l0)+uint32(_consts[49]))=aN
if aN!=0{dL=aN
goto aa
}
c= -64
goto a
cA:fR= *_i32(a,uint32(l0)+uint32(_consts[65]))
switch fR+1{case 0:goto ab
default:case 2:goto cX
}
fS= *_i32(a,uint32(l0)+uint32(_consts[66]))
Fn14966(m,fS)
a=m.M
fT=m.ExcPending
if fT!=0{goto q
}
da=0
*_i32(a,uint32(l0)+uint32(_consts[65]))=da
*_i64(a,uint32(l0)+uint32(_consts[66]))=0
j=da
bG=1
goto V
ab:fU= *_i32(a,uint32(l0)+uint32(_consts[67]))
aj=fU
goto cB
cX: *_i32(a,uint32(l0)+uint32(_consts[65]))=0
goto ab
cC:j=0
bG=1
goto V
cD:dd=db
goto cE
cF:fZ= *_i32(a,uint32(j)+uint32(_consts[55]))
*_i32(a,uint32(l0)+uint32(_consts[75]))=fZ
de= *_i32(a,uint32(j)+4)
f0= *_i32(a,uint32(j)+12)
df=de+f0
*_i32(a,uint32(l0)+uint32(_consts[71]))=df
*_i32(a,uint32(l0)+uint32(_consts[89]))=df
f1= *_i32(a,uint32(j)+8)
dg=de+f1
*_i32(a,uint32(l0)+uint32(_consts[68]))=dg
*_i32(a,uint32(l0)+uint32(_consts[70]))=dg
f2= *_i32(a,uint32(j)+uint32(_consts[90]))
if f2!=0{goto cY
}
dh=0
*_i32(a,uint32(l0)+uint32(_consts[76]))=dh
di=29964
dj=dh
cZ: *_i32(a,uint32(l0+di))=dj
f6= *_i32(a,uint32(l0)+uint32(_consts[52]))
ak=f6
goto cG
cY: *_i64(a,uint32(l0)+uint32(_consts[76]))=4294967297
f3= *_i32(a,uint32(j)+uint32(_consts[79]))
*_i32(a,uint32(l0)+uint32(_consts[79]))=f3
f4= *_i32(a,uint32(j)+uint32(_consts[91]))
*_i32(a,uint32(l0)+uint32(_consts[91]))=f4
*_i32(a,uint32(l0)+12)=j+10280
*_i32(a,uint32(l0)+8)=j+4120
*_i32(a,uint32(l0)+4)=j+6176
*_i32(a,uint32(l0))=j+16
f5= *_i32(a,uint32(j)+uint32(_consts[81]))
di=26676
dj=f5
goto cZ
W:y= *_i32(a,uint32(l0)+uint32(_consts[56]))
f9=m.G0
N=f9-16
if b!=0{goto ac
}
if y==0{goto ac
}
s= -1
f:if 4294967176<uint32(s){c=s
goto a
}
if s!=0{goto c0
}
dx= *_i32(a,uint32(l0)+uint32(_consts[54]))
if dx==0{goto ad
}
gi= *_i32(a,uint32(l0)+uint32(_consts[75]))
if gi==dx{goto ad
}
c= -32
goto a
ac:if ak!=0{goto c1
}
r=5
c2:if uint32(y)<uint32(r){goto c3
}
X=0
*_i64(a,uint32(l0)+uint32(_consts[57]))=X
*_i64(a,uint32(l0)+uint32(_consts[58]))=X
*_i64(a,uint32(l0)+uint32(_consts[59]))=X
*_i64(a,uint32(l0)+uint32(_consts[44]))=X
*_i64(a,uint32(l0)+uint32(_consts[60]))=X
*_i64(a,uint32(l0)+uint32(_consts[42]))=X
if ak==1{goto ae
}
dm= *_i32(a,uint32(l0)+uint32(_consts[61]))
if dm== -47205080{goto ae
}
if dm&-16!=407710288{goto c4
}
dn=8
if uint32(y)<uint32(dn){O=dn
goto j
}
*_i32(a,uint32(l0)+uint32(_consts[53]))=1
gc= *_i32(a,uint32(l0)+uint32(_consts[61]))
*_i32(a,uint32(l0)+uint32(_consts[59]))=8
*_i32(a,uint32(l0)+uint32(_consts[54]))=gc-407710288
hh=int64(*_u32(a,uint32(l0)+uint32(_consts[62])))
*_i64(a,uint32(l0)+uint32(_consts[42]))=hh
s=0
goto f
j:s=O
goto f
c1:r=1
goto c2
c3:if y==0{O=r
goto j
}
if ak==1{O=r
goto j
}
*_i32(a,uint32(N)+12)= -47205080
dk=0
dl=base.B2i32(y==dk)
if dl==dk{goto c5
}
c6:ga= *_i32(a,uint32(N)+12)
if ga== -47205080{O=r
goto j
}
*_i32(a,uint32(N)+12)=407710288
if dl==0{goto c7
}
c8:gb= *_i32(a,uint32(N)+12)
if gb&-16==407710288{O=r
goto j
}
s= -10
goto f
c5:base.MemoryCopy(m,N+12,b,y)
goto c6
c7:base.MemoryCopy(m,N+12,b,y)
goto c8
ae:do=b+r
dp=do-1
bH=int32(*_u8(a,uint32(dp)))
dq=2
gd= *_i32(a,uint32(bH&3<<(uint(dq)%32))+uint32(_consts[63]))
dr=int32(uint32(bH)>>6)
ge= *_i32(a,uint32(dr<<(uint(dq)%32))+uint32(_consts[64]))
ds=int32(uint32(bH&32)>>5)
dt=0
bI=gd+r+ge+base.B2i32(ds==dt)+ds&base.B2i32(dr==dt)
if uint32(y)<uint32(bI){goto c9
}
*_i32(a,uint32(l0)+uint32(_consts[59]))=bI
al=int32(*_u8(a,uint32(dp)))
if al&8!=0{goto da
}
bJ=al&32
if bJ==0{goto db
}
z=r
eJ=0
dc:du=al&3
switch du-1{case 0:goto dd
case 1:goto de
case 2:goto df
default:aK=du
F=z
}
z:dv=1
switch int32(uint32(al)>>6)-dv{case 0:goto dg
case 1:goto dh
case 2:goto di
default:}
if bJ==0{Y= -1
goto t
}
hi=int64(*_u8(a,uint32(b+F)))
Y=hi
t: *_i32(a,uint32(l0)+uint32(_consts[58]))=int32(uint32(al)>>2)&dv
*_i32(a,uint32(l0)+uint32(_consts[54]))=aK
*_i64(a,uint32(l0)+uint32(_consts[42]))=Y
dw=0
*_i32(a,uint32(l0)+uint32(_consts[53]))=dw
if bJ!=0{goto dj
}
a2=eJ
dk: *_i64(a,uint32(l0)+uint32(_consts[60]))=a2
eK=131072
if uint64(eK)<=uint64(a2){goto dl
}
eL=a2
dm: *_u32(a,uint32(l0)+uint32(_consts[44]))=uint32(eL)
O=dw
goto j
c4:s= -10
goto f
c9:s=bI
goto f
da:s= -14
goto f
db:bK=int32(*_u8(a,uint32(do)))
if!(167<uint32(bK)){eI=int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(bK)>>3)+10))%64)
z=r+1
eJ=base.I64_extend_i32_u(bK&7)*int64(uint64(eI)>>3)+eI
goto dc
}
s= -16
goto f
df:gh= *_i32(a,uint32(b+z))
aK=gh
F=z+4
goto z
de:gg=int32(*_u16(a,uint32(b+z)))
aK=gg
F=z+2
goto z
dd:gf=int32(*_u8(a,uint32(b+z)))
aK=gf
F=z+1
goto z
di:hl= *_i64(a,uint32(b+F))
Y=hl
goto t
dh:hk=int64(*_u32(a,uint32(b+F)))
Y=hk
goto t
dg:hj=int64(*_u16(a,uint32(b+F)))
Y=hj+256
goto t
dj:a2=Y
goto dk
dl:eL=eK
goto dm
c0:c= -72
goto a
ad:gj= *_i32(a,uint32(l0)+uint32(_consts[58]))
if gj!=0{goto dn
}
*_i32(a,uint32(l0)+uint32(_consts[92]))=0
af:hm=int64(*_u32(a,uint32(l0)+uint32(_consts[56])))
*_i64(a,uint32(l0)+uint32(_consts[72]))=hm
dz=3
dA=2
goto cH
dn:dy= *_i32(a,uint32(l0)+uint32(_consts[93]))
*_i32(a,uint32(l0)+uint32(_consts[92]))=base.B2i32(dy==0)
if dy!=0{goto af
}
base.MemoryFill(m,l0+29968,int32(0),int32(88))
*_i64(a,uint32(l0)+uint32(_consts[94]))=7046029288634856825
*_i64(a,uint32(l0)+uint32(_consts[95]))=0
*_i64(a,uint32(l0)+uint32(_consts[96]))= -4417276706812531889
*_i64(a,uint32(l0)+uint32(_consts[97]))=6983438078262162902
goto af
cI:Z=eM
goto cJ
cK:c= -16
goto a
cL:if uint32(bL)<uint32(bM){goto do
}
bN=bM
dp: *_i32(a,uint32(l0)+uint32(_consts[44]))=bN
am=bN
goto cM
do:bN=bL
goto dp
cN:an=dB
goto cO
cP:eO= *_i64(a,uint32(l0)+uint32(_consts[42]))
eP=131072
if uint64(eP)<=uint64(Z){goto dq
}
eQ=Z
dr:dC=base.I32_wrap_i64(eQ)
if uint32(am)<uint32(dC){goto ds
}
dD=dC
dt:eR=Z+base.I64_extend_i32_u(dD<<1)- -64
if uint64(eO)<uint64(eR){goto du
}
bZ=eR
dv:if 4294967296<=uint64(bZ){goto dw
}
dE=base.I32_wrap_i64(bZ)
dx:aL=dE
goto cQ
dq:eQ=eP
goto dr
ds:dD=am
goto dt
du:bZ=eO
goto dv
dw:dE= -16
goto dx
cR:gl= *_i32(a,uint32(l0)+uint32(_consts[85]))
bP=gl+1
goto cS
Y: *_i32(a,uint32(l0)+uint32(_consts[36]))=2
goto aL
aa: *_i32(a,uint32(l0)+uint32(_consts[43]))=aL
*_i32(a,uint32(l0)+uint32(_consts[84]))=an
*_i32(a,uint32(l0)+uint32(_consts[98]))=dL+an
goto Y
dy:gt= *_i32(a,uint32(l0)+uint32(_consts[49]))
dL=gt
goto aa
cT:if uint32(aM)<=uint32(dH-95808){goto dy
}
c= -64
goto a
cU:gm= *_i32(a,uint32(l0)+uint32(_consts[99]))
m.T0[dI].(func(*base.Module,int32,int32))(m,gm,bQ)
a=m.M
gn=m.ExcPending
if gn!=0{goto q
}
goto Z
cV:gp= *_i32(a,uint32(l0)+uint32(_consts[99]))
gq=m.T0[dK].(func(*base.Module,int32,int32)int32)(m,gp,aM)
a=m.M
gr=m.ExcPending
if gr!=0{goto q
}
aN=gq
goto cW
aM:gu= *_i32(a,uint32(l0)+uint32(_consts[50]))
aP=gu
goto G
aN:bS=bR
goto aO
aP:dM=1
goto aQ
am:P=bT
goto an
ao:if P!=0{goto dz
}
dA:gy= *_i32(a,uint32(l0)+uint32(_consts[41]))
dN=gy
goto ap
dz:gx= *_i32(a,uint32(l0)+uint32(_consts[98]))
base.MemoryCopy(m,d,gx+bU,P)
goto dA
aq:ap=P+d
goto ar
aF:gA=base.B2i32(ao==7)
gB= *_i32(a,uint32(l0)+uint32(_consts[35]))
if gB==0{goto dB
}
if ao==7{goto dC
}
dU=aa-d
dD:aR=Fn14979(m,l0,d,dU,g,aq)
a=m.M
if 4294967176<uint32(aR){c=aR
goto a
}
dV=0
if dV<aR{goto dE
}
dW=dV
dF:dX=d+dW
dG:dY=dX
dZ=2
dH: *_i32(a,uint32(l0)+uint32(_consts[36]))=dZ
d=dY
g=aq+g
goto b
dB:if ao==7{goto dI
}
gD= *_i32(a,uint32(l0)+uint32(_consts[43]))
dR= *_i32(a,uint32(l0)+uint32(_consts[41]))
dS=dR
dT=gD-dR
dJ:gE= *_i32(a,uint32(l0)+uint32(_consts[98]))
aQ=Fn14979(m,l0,gE+dS,dT,g,aq)
a=m.M
if 4294967176<uint32(aQ){c=aQ
goto a
}
if aQ|gA==0{dX=d
goto dG
}
gF= *_i32(a,uint32(l0)+uint32(_consts[41]))
*_i32(a,uint32(l0)+uint32(_consts[40]))=gF+aQ
dY=d
dZ=4
goto dH
dI:gC= *_i32(a,uint32(l0)+uint32(_consts[41]))
dS=gC
dT=0
goto dJ
dC:dU=0
goto dD
dE:dW=aR
goto dF
aG:as=d
at=A
goto m
E: *_i32(a,uint32(l0)+uint32(_consts[47]))=aU+d3
d4=aU
aV=aU+g
goto ay
au:gG= *_i32(a,uint32(l0)+uint32(_consts[84]))
if uint32(gG-aT)<uint32(Q){goto dK
}
d1=A-g
if uint32(Q)<uint32(d1){goto dL
}
ar=d1
dM:if ar==0{goto ax
}
if ar!=0{goto dN
}
dO:gI= *_i32(a,uint32(l0)+uint32(_consts[47]))
aU=ar
d3=gI
goto E
dK:c= -20
goto a
dL:ar=Q
goto dM
dN:gH= *_i32(a,uint32(l0)+uint32(_consts[49]))
base.MemoryCopy(m,gH+aT,g,ar)
goto dO
av:bW=Q
goto aw
az:if bX==7{goto dP
}
gM= *_i32(a,uint32(l0)+uint32(_consts[43]))
d7= *_i32(a,uint32(l0)+uint32(_consts[41]))
d8=d7
d9=gM-d7
dQ:gN= *_i32(a,uint32(l0)+uint32(_consts[98]))
aW=Fn14979(m,l0,gN+d8,d9,d6,aS)
a=m.M
if 4294967176<uint32(aW){c=aW
goto a
}
if aW|gJ==0{ed=d
goto aE
}
gO= *_i32(a,uint32(l0)+uint32(_consts[41]))
*_i32(a,uint32(l0)+uint32(_consts[40]))=gO+aW
*_i32(a,uint32(l0)+uint32(_consts[36]))=4
g=aV
goto b
dP:gL= *_i32(a,uint32(l0)+uint32(_consts[41]))
d8=gL
d9=0
goto dQ
aA:ea=0
goto aB
aC:ec=aX
goto aD
u:ei= *_i32(a,uint32(l0)+uint32(_consts[50]))
if ei==0{goto dR
}
gV= *_i32(a,uint32(l0)+uint32(_consts[47]))
en=3
gW= *_i32(a,uint32(l0)+uint32(_consts[48]))
if gW==en{goto dS
}
eo=0
dT:c=ei-gV+eo
goto a
B: *_i32(a,uint32(l0)+uint32(_consts[46]))=0
goto u
as:c= -80
goto a
dR:ej= *_i32(a,uint32(l0)+uint32(_consts[100]))
gR= *_i32(a,uint32(l0)+uint32(_consts[40]))
gS= *_i32(a,uint32(l0)+uint32(_consts[41]))
if gR==gS{goto dU
}
el=1
if ej!=0{c=el
goto a
}
em=1
*_i32(a,uint32(l0)+uint32(_consts[100]))=em
gU= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=gU-em
c=el
goto a
dU:bY=0
if ej==bY{c=bY
goto a
}
ek= *_i32(a,uint32(l2)+8)
gT= *_i32(a,uint32(l2)+4)
if!(uint32(gT)<=uint32(ek)){*_i32(a,uint32(l2)+8)=ek+1
c=bY
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[36]))=2
c=1
goto a
dS:eo=en
goto dT
}
func Fn17792(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,ad,fp,lv,lw,lx,fq,ly,lz,fr,fs,lA,lB,ft,lC,lD int32
var lE,lF,bC,lG,d,o,lH,q,lI,x,lJ,Q,lK,s,lL,lM int32
var lN,lO,fu,lP,lQ,lR,lS,lT,lU,lV,lW,lX,lY,lZ,l5,l6 int32
var l7,l8,l9,ma,mb,mc,md,me,mf,mg,mh,fv,fw,mi,mj,mk int32
var ml,mm,mn,mo,mp,mq,mr,ms,mt,mu,fx,mv,fy,mw,mx,my int32
var mz,mA,mB,mC,mD,mE,mF,f,mG,mH,mI,fz,bD,mJ,mK,mL int32
var fA,fB,mM,mN,mO,fC,fD,mP,ae,fE,mQ,mR,mS,fF,mT,mU int32
var mV,mW,mX,fG,mY,mZ,fH,m0,m1,m2,m3,bE,fI,m4,af,fJ int32
var m5,m6,m7,m8,bF,m9,na,nb,nc,B,nd,D,ne,A,nf,j int32
var ng,r,nh,k,ni,fK,nj,e,nk,nl,fL,R,bG,fM,nm,nn int32
var no,bH,np,nq,nr,ns,nt,nu,nv,nw,nx,ny,nz,nA,nB,nC int32
var nD,nE,nF,nG,nH,nI,nJ,nK,nL,nM,nN,nO,ag,nP,nQ,bI int32
var bJ,bK,nR,fN,nS,bL,ar,fO,fP,fQ,bM,fR,fS,bN,bO,fT int32
var fU,bP,bQ,fV,bR,bS,fW,bT,bU,fX,fY,fZ,f0,f1,f2,f3 int32
var f4,nT,bV,f5,f6,bW,f7,bX,bY,f8,bZ,b0,f9,b1,b2,ga int32
var gb,b3,gc,nU,nV,b4,nW,t,gd,ge,as,at,nX,nY,X,Y int32
var H,b5,gf,b6,gg,ah,ai,gh,gi,b7,gj,gk,b8,gl,gm,gn int32
var gp,gq,au,nZ,gr,b9,gs,ca,gt,cb,gu,gv,gw,gx,gy,av int32
var gz,n0,aw,gA,gB,cc,cd,ax,gC,gD,n1,ay,gE,gF,n2,az int32
var gG,gH,gI,gJ,aj,gK,n3,aA,gL,ce,cf,aB,gM,gN,n4,aC int32
var gO,gP,n5,aD,gQ,gR,gS,S,gT,n6,n7,n8,n9,oa,gU,ob int32
var oc,od,cg,oe,gV,gW,gX,of,og,oh,oi,gY,oj,ok,ol,om int32
var ch,on,oo,op,oq,or,os,ot,ou,ov,ow,ox,oy,oz,oA,oB int32
var oC,oD,Z,gZ,oE,oF,oG,oH,ci,cj,ck,oI,oJ,g0,g1,oK int32
var oL,oM,oN,cl,cm,oO,oP,g2,oQ,oR,oS,oT,cn,g3,oU,oV int32
var aE,oW,oX,g4,oY,oZ,g5,o0,o1,o2,o3,o4,o5,g6,o6,o7 int32
var g7,g8,co,aF,o8,ak,g9,ha,hb,o9,pa,cp,cq,hc,hd,he int32
var hf,hg,aG,aH,N,O,pb,pc,hh,pd,g,h,pe,hi,aI,hj int32
var pf,hk,cr,pg,aJ,hl,aK,cs,ct,hm,hn,ph,pi,cu,cv,cw int32
var ho,pj,pk,cx,pl,pm,hp,hq,aL,y,C,E,aa,pn,po,pp int32
var pq,pr,ps,hr,pt,pu,pv,pw,px,hs,py,pz,pA,pB,pC,pD int32
var ht,hu,pE,hv,pF,pG,pH,pI,hw,pJ,pK,pL,hx,pM,pN,pO int32
var pP,pQ,pR,hy,pS,pT,hz,pU,pV,pW,i,l,n,hA,pX,hB int32
var cy,pY,aM,hC,aN,cz,cA,hD,hE,pZ,p0,cB,cC,cD,hF,p1 int32
var p2,cE,p3,p4,hG,hH,p5,hI,cF,p6,b,hJ,p7,P,p8,T int32
var p9,K,qa,L,qb,p,qc,qd,qe,cG,cH,qf,hK,qg,F,qh int32
var qi,qj,qk,ql,qm,qn,cI,qo,qp,qq,hL,qr,qs,qt,U,qu int32
var qv,qw,cJ,cK,cL,qx,hM,qy,cM,aO,hN,hO,hP,cN,hQ,hR int32
var cO,cP,hS,hT,cQ,cR,hU,cS,cT,hV,cU,cV,hW,hX,hY,hZ int32
var h0,h1,h2,h3,qz,cW,h4,h5,cX,h6,cY,cZ,h7,c0,c1,h8 int32
var c2,c3,h9,ia,aP,ib,qA,qB,al,c4,ic,qC,qD,qE,c5,qF int32
var qG,qH,qI,am,id,qJ,ie,c6,qK,aQ,ig,aR,c7,c8,ih,ii int32
var qL,qM,c9,da,db,ij,qN,qO,dc,qP,qQ,ik,il,dd,de,im int32
var qR,in,df,qS,aS,io,aT,dg,dh,ip,iq,qT,qU,di,dj,dk int32
var ir,qV,qW,dl,qX,qY,is,it,iu,qZ,q0,q1,q2,q3,q4,q5 int32
var q6,q7,q8,q9,ra,rb,rc,rd,re,rf,iv,rg,I,rh,u,ri int32
var z,rj,rk,rl,rm,iw,ix,rn,iy,dm,ro,aU,iz,aV,dn,do int32
var iA,iB,rp,rq,dp,dq,dr,iC,rr,rs,ds,rt,ru,iD,iE,rv int32
var rw,rx,ry,iF,rz,rA,iG,rB,iH,dt,rC,aW,iI,aX,du,dv int32
var iJ,iK,rD,rE,dw,dx,dy,iL,rF,rG,dz,rH,rI,iM,iN,rJ int32
var rK,iO,rL,iP,dA,rM,aY,iQ,aZ,dB,dC,iR,iS,rN,rO,dD int32
var dE,dF,iT,rP,rQ,dG,rR,rS,iU,iV,rT,rU,iW,iX,rV,rW int32
var iY,rX,iZ,dH,rY,a0,i0,a1,dI,dJ,i1,i2,rZ,r0,dK,dL int32
var dM,i3,r1,r2,dN,r3,r4,i4,i5,an,r5,dO,r6,dP,r7,dQ int32
var r8,i6,r9,sa,i7,sb,i8,dR,sc,a2,i9,a3,dS,dT,ja,jb int32
var sd,se,dU,dV,dW,jc,sf,sg,dX,sh,si,jd,je,sj,sk,jf int32
var sl,jg,dY,sm,a4,jh,a5,dZ,d0,ji,jj,sn,so,d1,d2,d3 int32
var jk,sp,sq,d4,sr,ss,jl,jm,jn,st,su,jo,sv,jp,d5,sw int32
var a6,jq,a7,d6,d7,jr,js,sx,sy,d8,d9,ea,jt,sz,sA,eb int32
var sB,sC,ju,jv,sD,jw,sE,sF,jx,sG,jy,ec,sH,a8,jz,a9 int32
var ed,ee,jA,jB,sI,sJ,ef,eg,eh,jC,sK,sL,ei,sM,sN,jD int32
var jE,sO,sP,jF,sQ,jG,ej,sR,ba,jH,bb,ek,el,jI,jJ,sS int32
var sT,em,en,eo,jK,sU,sV,ep,sW,sX,jL,jM,sY,sZ,jN,s0 int32
var jO,eq,s1,bc,jP,bd,er,es,jQ,jR,s2,s3,et,eu,ev,jS int32
var s4,s5,ew,s6,s7,jT,jU,s8,s9,jV,ta,jW,ex,tb,be,jX int32
var bf,ey,ez,jY,jZ,tc,td,eA,eB,eC,j0,te,tf,eD,tg,th int32
var j1,j2,ti,tj,j3,tk,j4,tl,j5,eE,tm,bg,j6,bh,eF,eG int32
var j7,j8,tn,to,eH,eI,eJ,j9,tp,tq,eK,tr,ts,ka,kb,tt int32
var tu,tv,tw,kc,tx,kd,ty,ke,eL,tz,bi,kf,bj,eM,eN,kg int32
var kh,tA,tB,eO,eP,eQ,ki,tC,tD,eR,tE,tF,kj,kk,tG,tH int32
var tI,tJ,eS,tK,v,kl,km,bk,bl,tL,tM,ab,ac,J,eT,kn int32
var eU,ko,ao,ap,kp,kq,eV,kr,ks,eW,kt,ku,kv,kw,kx,bm int32
var tN,ky,eX,kz,eY,kA,eZ,kB,kC,kD,kE,kF,bn,kG,tO,bo int32
var kH,kI,e0,e1,bp,kJ,kK,tP,bq,kL,kM,tQ,br,kN,kO,kP int32
var kQ,aq,kR,tR,bs,kS,e2,e3,bt,kT,kU,tS,bu,kV,kW,tT int32
var bv,kX,kY,kZ,V,k0,tU,tV,k1,tW,k2,tX,k3,e4,tY,bw int32
var k4,bx,e5,e6,k5,k6,tZ,t0,e7,e8,e9,k7,t1,t2,fa,t3 int32
var t4,k8,k9,t5,t6,W,la,t7,lb,fb,t8,by,lc,bz,fc,fd int32
var ld,le,t9,ua,fe,ff,fg,lf,ub,uc,fh,ud,ue,lg,lh,w int32
var uf,ug,uh,ui,uj,uk,li,ul,um,un,uo,up,lj,uq,ur,us int32
var ut,uu,uv,lk,uw,ux,uy,uz,ll,uA,uB,uC,uD,G,lm,uE int32
var ln,fi,uF,bA,lo,bB,fj,fk,lp,lq,uG,uH,fl,fm,fn,lr int32
var uI,uJ,fo,uK,uL,ls,lt,uM,lu,uN,uO int32
_,_,_,_,_,_,_,_=mE,pp,pu,pz,rd,uh,um,ur
c=0
ad= *_i32(a,uint32(l0))
fp= *_i32(a,uint32(ad)+72)
if fp!=0{goto s
}
lv=int32(*_u8(a,uint32(ad)))
if lv&1!=0{goto s
}
Fn17928(m)
a=m.M
lw=m.ExcPending
if lw!=0{goto a
}
Fn17929(m,9122508,29,8586334)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
fq=0
Fn17930(m,16,786689,fq,fq)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
return 0
s:lz= *_i32(a,uint32(l1))
if lz==ad{goto aZ
}
a0:Fn17928(m)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
Fn17929(m,9122508,33,8586334)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
ft=0
Fn17930(m,16,101,ft,ft)
a=m.M
lC=m.ExcPending
if lC==0{return 0
}
a:return 0
o:lD=int32(*_u8(a,uint32(ad)))
if lD&1!=0{goto a1
}
uN=m.T0[fp].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
uO=m.ExcPending
if uO!=0{goto a
}
return uN
aZ:fr= *_i32(a,uint32(l0)+16)
if fr==0{goto o
}
fs= *_i32(a,uint32(l1)+4)
if fs==0{goto o
}
if fs==fr{goto o
}
goto a0
a1:lE= *_i32(a,uint32(ad)+4)
if lE==406{goto a2
}
if l4!=0{b=l4
hJ=c
goto t
}
cF=Fn17282(m)
a=m.M
p6=m.ExcPending
if p6!=0{goto a
}
if cF!=0{b=cF
hJ=cF
goto t
}
lu=0
a3:return lu
a2:if l4!=0{d=l4
o=c
goto u
}
lF= *_i32(a,uint32(l0)+104)
bC=Fn17281(m,lF)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
if bC!=0{d=bC
o=bC
goto u
}
hI=0
a4:return hI
u:Fn17286(m,d)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
q=Fn17288(m,d)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
x=Fn17288(m,d)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
Q=Fn17288(m,d)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
s=Fn17288(m,d)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
if s==0{i=d
l=o
n=c
goto c
}
lM= *_i32(a,uint32(l0)+40)
lN=Fn17352(m,Q,l2,lM,d)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
if lN==0{i=d
l=o
n=c
goto c
}
fu= *_i32(a,uint32(l0))
lP= *_i32(a,uint32(fu)+148)
if lP==0{goto a5
}
lX= *_i32(a,uint32(l0)+40)
lY=Fn17360(m,x,l2,lX,d)
a=m.M
lZ=m.ExcPending
if lZ!=0{goto a
}
if lY==0{i=d
l=o
n=c
goto c
}
l5= *_i32(a,uint32(l0)+40)
l6=Fn17359(m,q,x,l2,l5,d)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
if l6==0{i=d
l=o
n=c
goto c
}
a6:l8= *_i32(a,uint32(l0)+76)
if l8!=0{goto a7
}
fv= *_i32(a,uint32(l0))
fw= *_i32(a,uint32(fv)+148)
if fw!=0{goto a8
}
mo= *_i32(a,uint32(l0)+68)
mp= *_i32(a,uint32(fv)+128)
mq=m.T0[mp].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,x,mo,Q,d)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
if mq==0{i=d
l=o
n=c
goto c
}
a9:ms= *_i32(a,uint32(l0)+40)
mt=Fn17355(m,q,q,x,ms)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
if mt==0{i=d
l=o
n=c
goto c
}
ba:fx= *_i32(a,uint32(l0)+72)
mv= *_i32(a,uint32(l0))
fy= *_i32(a,uint32(mv)+148)
if fy!=0{goto bb
}
mB= *_i32(a,uint32(l0)+40)
mC=Fn17355(m,q,q,fx,mB)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
if mC==0{i=d
l=o
n=c
goto c
}
bc:mE=Fn17932(m)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
f= *_i32(a,uint32(l0)+40)
mG= *_i32(a,uint32(f)+4)
if mG<=0{goto bd
}
mH= *_i32(a,uint32(f))
mI= *_i32(a,uint32(mH))
fz=mI&1
be:if fz!=0{goto bf
}
bg:fB=1
mM= *_i32(a,uint32(f)+4)
if mM==fB{goto bh
}
bi:fC=0
bj:if fC!=0{goto bk
}
Fn17928(m)
a=m.M
mW=m.ExcPending
if mW!=0{goto a
}
Fn17929(m,9121083,43,8465746)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
fG=0
Fn17930(m,3,112,fG,fG)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
y=d
C=o
E=c
aa=0
j:if aa==0{goto bl
}
pz=Fn17935(m)
a=m.M
pA=m.ExcPending
if pA!=0{goto a
}
pB= *_i32(a,uint32(s)+4)
if pB<=0{goto bm
}
pC= *_i32(a,uint32(s))
pD= *_i32(a,uint32(pC))
ht=pD&1
bn:hu=base.B2i32(l3!=0)
if ht!=hu{goto bo
}
bp:pP= *_i32(a,uint32(s)+4)
if pP<=0{goto bq
}
pQ= *_i32(a,uint32(s))
pR= *_i32(a,uint32(pQ))
hy=pR&1
br:if hy!=hu{goto bs
}
pV=Fn17774(m,l0,l1,Q,s,y)
a=m.M
pW=m.ExcPending
if pW!=0{goto a
}
i=y
l=C
n=base.B2i32(pV!=0)
c:if i!=0{goto bt
}
v:Fn17285(m,l)
a=m.M
p5=m.ExcPending
if p5!=0{goto a
}
hI=n
goto a4
a5:lQ= *_i32(a,uint32(fu)+132)
lR=m.T0[lQ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,x,l2,d)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
if lR==0{i=d
l=o
n=c
goto c
}
lT= *_i32(a,uint32(l0))
lU= *_i32(a,uint32(lT)+128)
lV=m.T0[lU].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q,x,l2,d)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
if lV!=0{goto a6
}
i=d
l=o
n=c
goto c
a7:l9= *_i32(a,uint32(l0)+40)
ma=Fn17361(m,x,Q,l9)
a=m.M
mb=m.ExcPending
if mb!=0{goto a
}
if ma==0{i=d
l=o
n=c
goto c
}
mc= *_i32(a,uint32(l0)+40)
md=Fn17355(m,x,x,Q,mc)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
if md==0{i=d
l=o
n=c
goto c
}
mf= *_i32(a,uint32(l0)+40)
mg=Fn17358(m,q,q,x,mf)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
if mg!=0{goto ba
}
i=d
l=o
n=c
goto c
a8:mi= *_i32(a,uint32(l0)+68)
mj=m.T0[fw].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,x,mi,d)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
if mj==0{i=d
l=o
n=c
goto c
}
ml= *_i32(a,uint32(l0)+40)
mm=Fn17359(m,x,x,Q,ml,d)
a=m.M
mn=m.ExcPending
if mn!=0{goto a
}
if mm!=0{goto a9
}
i=d
l=o
n=c
goto c
bb:mw=m.T0[fy].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,x,fx,d)
a=m.M
mx=m.ExcPending
if mx!=0{goto a
}
if mw==0{i=d
l=o
n=c
goto c
}
my= *_i32(a,uint32(l0)+40)
mz=Fn17355(m,q,q,x,my)
a=m.M
mA=m.ExcPending
if mA!=0{goto a
}
if mz!=0{goto bc
}
i=d
l=o
n=c
goto c
k:y=d
C=o
E=c
aa=aL
goto j
l:if d!=0{goto bu
}
w:aL=aI
goto k
b:if s!=g{goto bv
}
bw:hi=0
if h!=0{aL=hi
goto k
}
aI=hi
goto l
x:g=c
h=1
goto b
bx:mZ= *_i32(a,uint32(q)+4)
if base.B2i32(mZ==0)==0{goto by
}
bz:if s==0{goto bA
}
af=s
bB:fJ=0
m5= *_i32(a,uint32(q)+4)
if m5!=1{bF=fJ
goto y
}
m6= *_i32(a,uint32(q))
m7= *_i32(a,uint32(m6))
if m7!=1{bF=fJ
goto y
}
m8= *_i32(a,uint32(q)+12)
bF=base.B2i32(m8==0)
y:m9=Fn17316(m,af,bF)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
if m9!=0{y=d
C=o
E=c
aa=af
goto j
}
if s==af{aL=c
goto k
}
Fn17307(m,af)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
y=d
C=o
E=c
aa=0
goto j
bd:fz=0
goto be
bf:bD=1
mJ= *_i32(a,uint32(f)+4)
if mJ==bD{goto bC
}
bD:fA=0
bE:if fA==0{goto bx
}
goto bg
bC:mK= *_i32(a,uint32(f))
mL= *_i32(a,uint32(mK))
if mL==bD{fA=bD
goto bE
}
goto bD
bh:mN= *_i32(a,uint32(f))
mO= *_i32(a,uint32(mN))
if mO==2{fC=fB
goto bj
}
goto bi
bk:if s==0{goto bF
}
ae=s
bG:fE=0
mQ= *_i32(a,uint32(q)+4)
if mQ<=0{fF=fE
goto bH
}
mR= *_i32(a,uint32(q))
mS= *_i32(a,uint32(mR+0))
fF=int32(uint32(mS)>>(uint(fE)%32))&1
bH:mT=Fn17316(m,ae,fF)
a=m.M
mU=m.ExcPending
if mU!=0{goto a
}
if mT!=0{y=d
C=o
E=c
aa=ae
goto j
}
if s==ae{aL=c
goto k
}
Fn17307(m,ae)
a=m.M
mV=m.ExcPending
if mV!=0{goto a
}
y=d
C=o
E=c
aa=0
goto j
bF:fD=Fn17308(m)
a=m.M
mP=m.ExcPending
if mP!=0{goto a
}
if fD==0{goto x
}
ae=fD
goto bG
bI:Fn17286(m,d)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
B=Fn17288(m,d)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
D=Fn17288(m,d)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
A=Fn17288(m,d)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
j=Fn17288(m,d)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
r=Fn17288(m,d)
a=m.M
nh=m.ExcPending
if nh!=0{goto a
}
k=Fn17288(m,d)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
if k==0{aI=c
goto l
}
if s!=0{e=s
goto z
}
fK=Fn17308(m)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
if fK!=0{e=fK
goto z
}
g=0
h=c
goto b
by:fH=0
m0= *_i32(a,uint32(q)+4)
if m0!=1{bE=fH
goto A
}
m1= *_i32(a,uint32(q))
m2= *_i32(a,uint32(m1))
if m2!=1{bE=fH
goto A
}
m3= *_i32(a,uint32(q)+12)
bE=base.B2i32(m3==0)
A:if bE==0{goto bI
}
goto bz
bA:fI=Fn17308(m)
a=m.M
m4=m.ExcPending
if m4!=0{goto a
}
if fI==0{goto x
}
af=fI
goto bB
z:nk=Fn17352(m,B,q,f,d)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
if nk==0{g=e
h=c
goto b
}
fL=0
bJ:R=fL+1
bG=0
if R<bG{bH=bG
goto B
}
fM=int32(uint32(R)>>5)
nm= *_i32(a,uint32(f)+4)
if nm<=fM{bH=bG
goto B
}
nn= *_i32(a,uint32(f))
no= *_i32(a,uint32(nn+fM<<2))
bH=int32(uint32(no)>>(uint(R)%32))&1
B:if bH==0{fL=R
goto bJ
}
switch R-1{case 0:goto bK
case 1:goto bL
default:}
nN=Fn17312(m,A,f)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
if nN==0{g=e
h=c
goto b
}
*_i32(a,uint32(A)+12)=0
ag=2
bM:if uint32(ag)<=21{goto bN
}
bI=0
bJ= *_i32(a,uint32(f)+4)
bK=bJ-1
nR=int32(*_u8(a,uint32(f)+16))
if nR&4!=0{goto bO
}
if bJ==0{goto bP
}
nT= *_i32(a,uint32(f))
bV= *_i32(a,uint32(nT+bK<<2))
f5=0
f6=16
bW=int32(uint32(bV)>>(uint(f6)%32))
if bW!=0{goto bQ
}
f7=f5
bR:if bW!=0{goto bS
}
bX=bV
bT:bY=int32(uint32(bX)>>8)
if bY!=0{goto bU
}
f8=0
bV:if bY!=0{goto bW
}
bZ=bX
bX:b0=int32(uint32(bZ)>>4)
if b0!=0{goto bY
}
f9=0
bZ:if b0!=0{goto b0
}
b1=bZ
b1:b2=int32(uint32(b1)>>2)
if b2!=0{goto b2
}
ga=0
b3:if b2!=0{goto b4
}
gb=b1
b5:b3=bK<<5|base.B2i32(bV!=f5)|f7|f8|f9|ga+base.B2i32(1<uint32(gb))
C:gc=0
nU=Fn17648(m,k,b3,gc,gc,d)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
if nU==0{g=e
h=c
goto b
}
b4=0
nW=m.G0
t=nW-16
if f!=0{goto b6
}
gd=b4
b7:if gd==0{goto b8
}
as= *_i32(a,uint32(f))
at= *_i32(a,uint32(k))
nX=int32(*_u8(a,uint32(k)+16))
if nX&4==0{goto b9
}
ca:X= *_i32(a,uint32(k)+4)
Y= *_i32(a,uint32(f)+4)
if X<Y{goto cb
}
H=Y
cc:if H<=0{av=b4
goto cd
}
b5=at
gf=b4
b6=as
gg=H
ce:ah= *_i32(a,uint32(b5))
ai= *_i32(a,uint32(b6))
gh=ah^ai
gi=31
b7=(ah-ai^ai|gh^ah)>>(uint(gi)%32)
*_i32(a,uint32(t)+12)=b7
gj= -1
gk=b7^gj
*_i32(a,uint32(t)+12)=gk
b8=(ai^(ah^(ai-ah)|gh))>>(uint(gi)%32)
*_i32(a,uint32(t)+12)=b8
gl=b8^gj
*_i32(a,uint32(t)+12)=gl
gm=1
gn=gl&(b7|gf&gk)|b8&gm
gp=4
gq=gg-gm
if gq!=0{b5=b5+gp
gf=gn
b6=b6+gp
gg=gq
goto ce
}
av=gn
cd:if X<=Y{aj=av
goto D
}
gz=X-H
if gz&1!=0{goto cf
}
cc=av
cd=H
cg:if gz==1{aj=cc
goto D
}
ax=at+cd<<2
gC=X-cd
gD=cc
ch:n1= *_i32(a,uint32(ax))
if n1!=0{goto ci
}
ay= -1
cj: *_i32(a,uint32(t)+12)=ay
gE= -1
gF=ay^gE
*_i32(a,uint32(t)+12)=gF
n2= *_i32(a,uint32(ax+4))
if n2!=0{goto ck
}
az=gE
cl: *_i32(a,uint32(t)+12)=az
gG=az^ -1
*_i32(a,uint32(t)+12)=gG
gH=1
gI=gG&gH|az&(gF&gH|gD&ay)
gJ=gC-2
if gJ!=0{ax=ax+8
gC=gJ
gD=gI
goto ch
}
aj=gI
D:if Y<=X{S=aj
goto h
}
gK=Y-H
if gK&1!=0{goto cm
}
ce=aj
cf=H
cn:if gK==1{S=ce
goto h
}
aB=as+cf<<2
gM=Y-cf
gN=ce
co:n4= *_i32(a,uint32(aB))
if n4!=0{goto cp
}
aC= -1
cq: *_i32(a,uint32(t)+12)=aC
gO= -1
gP=aC^gO
*_i32(a,uint32(t)+12)=gP
n5= *_i32(a,uint32(aB+4))
if n5!=0{goto cr
}
aD=gO
cs: *_i32(a,uint32(t)+12)=aD
gQ=aD^ -1
*_i32(a,uint32(t)+12)=gQ
gR=gQ|aD&(gP|gN&aC)
gS=gM-2
if gS!=0{aB=aB+8
gM=gS
gN=gR
goto co
}
S=gR
h:gT=S
ct:if 0<=gT{goto cu
}
cv:ob= *_i32(a,uint32(k)+4)
if base.B2i32(ob==0)==0{goto E
}
oc=Fn17316(m,k,ag)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
if oc==0{g=e
h=c
goto b
}
E:cg=Fn17824(m,k,A,d)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
if cg< -1{g=e
h=c
goto b
}
gV=113
gW=214
if cg!=1{goto cw
}
gX=ag+1
if gX!=82{ag=gX
goto bM
}
N=gV
O=gW
f:Fn17928(m)
a=m.M
pb=m.ExcPending
if pb!=0{goto a
}
Fn17929(m,9121083,O,8465746)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
hh=0
Fn17930(m,3,N,hh,hh)
a=m.M
pd=m.ExcPending
if pd!=0{goto a
}
g=e
h=c
goto b
p:o6=Fn17360(m,r,e,f,d)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
if o6==0{g=e
h=c
goto b
}
if B!=0{goto cx
}
g7=0
cy:if g7==0{goto cz
}
co= *_i32(a,uint32(r)+12)
if co!=0{goto cA
}
aF=1
cB:o8= *_i32(a,uint32(B)+12)
if co!=o8{aG=aF
goto m
}
ak= *_i32(a,uint32(r)+4)
g9= *_i32(a,uint32(B)+4)
if g9<ak{aG=aF
goto m
}
if co!=0{goto cC
}
ha= -1
cD:if ak<g9{goto F
}
if ak<=0{goto cE
}
hb=ak<<2-4
o9= *_i32(a,uint32(r))
pa= *_i32(a,uint32(B))
cp=hb+o9
cq=pa+hb
hc=ak+1
cF:hd= *_i32(a,uint32(cp))
he= *_i32(a,uint32(cq))
if uint32(he)<uint32(hd){aG=aF
goto m
}
if uint32(hd)<uint32(he){goto F
}
hf=4
hg=hc-1
if 2<=hg{cp=cp-hf
cq=cq-hf
hc=hg
goto cF
}
aH=0
q:if aH==0{aI=e
goto l
}
N=111
O=352
goto f
bL:nv=Fn17361(m,j,B,f)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
if nv==0{g=e
h=c
goto b
}
nx=Fn17389(m,A,f,3)
a=m.M
ny=m.ExcPending
if ny!=0{goto a
}
if nx==0{g=e
h=c
goto b
}
*_i32(a,uint32(A)+12)=0
nz=Fn17298(m,D,j,A,f,d)
a=m.M
nA=m.ExcPending
if nA!=0{goto a
}
if nz==0{g=e
h=c
goto b
}
nB=Fn17360(m,k,D,f,d)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
if nB==0{g=e
h=c
goto b
}
nD=Fn17359(m,j,j,k,f,d)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
if nD==0{g=e
h=c
goto b
}
nF=Fn17398(m,j,1)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
if nF==0{g=e
h=c
goto b
}
nH=Fn17359(m,r,B,D,f,d)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
if nH==0{g=e
h=c
goto b
}
nJ=Fn17359(m,r,r,j,f,d)
a=m.M
nK=m.ExcPending
if nK!=0{goto a
}
if nJ==0{g=e
h=c
goto b
}
nL=Fn17312(m,e,r)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
if nL==0{g=e
h=c
goto b
}
goto p
bK:np=Fn17389(m,A,f,2)
a=m.M
nq=m.ExcPending
if nq!=0{goto a
}
if np==0{g=e
h=c
goto b
}
*_i32(a,uint32(A)+12)=0
nr=Fn17397(m,A,1)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
if nr==0{g=e
h=c
goto b
}
nt=Fn17298(m,e,B,A,f,d)
a=m.M
nu=m.ExcPending
if nu!=0{goto a
}
if nt!=0{goto p
}
g=e
h=c
goto b
G:g6=0
*_i32(a,uint32(e)+4)=g6
*_i32(a,uint32(e)+12)=g6
aI=e
goto l
cG:N=112
O=203
goto f
cH:of=Fn17389(m,A,A,R)
a=m.M
og=m.ExcPending
if og!=0{goto a
}
if of==0{g=e
h=c
goto b
}
oh=Fn17298(m,k,k,A,f,d)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
if oh==0{g=e
h=c
goto b
}
gY=0
oj= *_i32(a,uint32(k)+4)
if oj!=1{ch=gY
goto H
}
ok= *_i32(a,uint32(k))
ol= *_i32(a,uint32(ok))
if ol!=1{ch=gY
goto H
}
om= *_i32(a,uint32(k)+12)
ch=base.B2i32(om==0)
H:if ch!=0{goto cI
}
on=Fn17386(m,j,A)
a=m.M
oo=m.ExcPending
if oo!=0{goto a
}
if on==0{g=e
h=c
goto b
}
op= *_i32(a,uint32(j)+4)
if op==0{goto cJ
}
ov=Fn17298(m,r,B,j,f,d)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
if ov==0{g=e
h=c
goto b
}
ox= *_i32(a,uint32(r)+4)
if ox==0{goto G
}
cK:oy=Fn17360(m,D,r,f,d)
a=m.M
oz=m.ExcPending
if oz!=0{goto a
}
if oy==0{g=e
h=c
goto b
}
oA=Fn17359(m,D,D,B,f,d)
a=m.M
oB=m.ExcPending
if oB!=0{goto a
}
if oA==0{g=e
h=c
goto b
}
oC=Fn17359(m,r,r,B,f,d)
a=m.M
oD=m.ExcPending
if oD!=0{goto a
}
if oC==0{g=e
h=c
goto b
}
Z=R
cL:gZ=0
oE= *_i32(a,uint32(D)+4)
if oE!=1{ci=gZ
goto I
}
oF= *_i32(a,uint32(D))
oG= *_i32(a,uint32(oF))
if oG!=1{ci=gZ
goto I
}
oH= *_i32(a,uint32(D)+12)
ci=base.B2i32(oH==0)
I:if ci==0{goto cM
}
oU=Fn17312(m,e,r)
a=m.M
oV=m.ExcPending
if oV!=0{goto a
}
if oU!=0{goto p
}
g=e
h=c
goto b
bN:nP=Fn17316(m,k,ag)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
if nP!=0{goto E
}
g=e
h=c
goto b
bO:fN= *_i32(a,uint32(f)+8)
if 0<fN{goto cN
}
f3=bI
cO:if bJ!=0{goto cP
}
f4=0
cQ:b3=f4
goto C
cN:nS= *_i32(a,uint32(f))
bL=nS
ar=bK
fO=bI
fP=fN
fQ=bI
cR:if ar!=0{goto cS
}
bM= -1
cT:fR=0
fS=16
bN= *_i32(a,uint32(bL))
bO=int32(uint32(bN)>>(uint(fS)%32))
if bO!=0{goto cU
}
fT=fR
cV:fU=0
if bO!=0{goto cW
}
bP=bN
cX:bQ=int32(uint32(bP)>>8)
if bQ!=0{goto cY
}
fV=fU
cZ:if bQ!=0{goto c0
}
bR=bP
c1:bS=int32(uint32(bR)>>4)
if bS!=0{goto c2
}
fW=0
c3:if bS!=0{goto c4
}
bT=bR
c5:bU=int32(uint32(bT)>>2)
if bU!=0{goto c6
}
fX=0
c7:if bU!=0{goto c8
}
fY=bT
c9:if ar!=0{goto da
}
fZ=fT|base.B2i32(bN!=fU)|fV|fW|fX+base.B2i32(1<uint32(fY))
db:f0=(bM^-1)&32+fO+fZ
f1=1
f2=fP-f1
if f2!=0{bL=bL+4
ar=ar-f1
fO=f0
fP=f2
fQ=bM
goto cR
}
f3=f0
goto cO
cS:bM=fQ
goto cT
cU:fT=fS
goto cV
cW:bP=bO
goto cX
cY:fV=8
goto cZ
c0:bR=bQ
goto c1
c2:fW=4
goto c3
c4:bT=bS
goto c5
c6:fX=2
goto c7
c8:fY=bU
goto c9
da:fZ=fR
goto db
cP:f4=f3
goto cQ
bP:b3=0
goto C
bQ:f7=f6
goto bR
bS:bX=bW
goto bT
bU:f8=8
goto bV
bW:bZ=bY
goto bX
bY:f9=4
goto bZ
b0:b1=b0
goto b1
b2:ga=2
goto b3
b4:gb=b2
goto b5
b6:gd=k
goto b7
b8:ge=0
gT=base.B2i32(f==ge)-base.B2i32(k==ge)
goto ct
dc:au= *_i32(a,uint32(k)+4)
nZ= *_i32(a,uint32(f)+4)
gr=au-nZ
if gr!=0{S=gr
goto h
}
b9=0
if au<=b9{S=b9
goto h
}
gs=au<<2-4
ca=gs+as
gt=au+1
cb=at+gs
dd:gu= *_i32(a,uint32(cb))
gv= *_i32(a,uint32(ca))
if gu==gv{goto de
}
if uint32(gv)<uint32(gu){goto df
}
gy= -1
dg:S=gy
goto h
b9:nY=int32(*_u8(a,uint32(f)+16))
if nY&4==0{goto dc
}
goto ca
cb:H=X
goto cc
de:gw=4
gx=gt-1
if 2<=gx{ca=ca-gw
gt=gx
cb=cb-gw
goto dd
}
S=b9
goto h
df:gy=1
goto dg
cf:n0= *_i32(a,uint32(at+H<<2))
if n0!=0{goto dh
}
aw= -1
di: *_i32(a,uint32(t)+12)=aw
gA=aw^ -1
*_i32(a,uint32(t)+12)=gA
gB=1
cc=gA&gB|aw&av
cd=H+gB
goto cg
dh:aw=0
goto di
ci:ay=0
goto cj
ck:az=0
goto cl
cm:n3= *_i32(a,uint32(as+H<<2))
if n3!=0{goto dj
}
aA= -1
dk: *_i32(a,uint32(t)+12)=aA
gL=aA^ -1
*_i32(a,uint32(t)+12)=gL
ce=gL|aA&aj
cf=H+1
goto cn
dj:aA=0
goto dk
cp:aC=0
goto cq
cr:aD=0
goto cs
cu:n6= *_i32(a,uint32(f)+12)
if n6!=0{goto dl
}
n9=Fn17351(m,k,k,f)
a=m.M
oa=m.ExcPending
if oa!=0{goto a
}
gU=n9
dm:if gU==0{g=e
h=c
goto b
}
goto cv
dl:n7=Fn17348(m,k,k,f)
a=m.M
n8=m.ExcPending
if n8!=0{goto a
}
gU=n7
goto dm
cw:switch cg+1{case 0:goto cH
case 1:goto cG
default:N=gV
O=gW
goto f
}
cI:N=112
O=229
goto f
cJ:oq=Fn17352(m,j,B,f,d)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
if oq==0{g=e
h=c
goto b
}
os= *_i32(a,uint32(j)+4)
if os==0{goto G
}
ot=Fn17316(m,r,1)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
if ot!=0{goto cK
}
g=e
h=c
goto b
dn:g=e
h=c
goto b
J:oW=Fn17312(m,j,k)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
if oW==0{g=e
h=c
goto b
}
if 0<Z+(aE^-1){goto do
}
dp:o0=Fn17359(m,k,j,j,f,d)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
if o0==0{g=e
h=c
goto b
}
o2=Fn17359(m,r,r,j,f,d)
a=m.M
o3=m.ExcPending
if o3!=0{goto a
}
if o2==0{g=e
h=c
goto b
}
o4=Fn17359(m,D,D,k,f,d)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
if o4!=0{Z=aE
goto cL
}
goto dn
cM:cj=111
ck=321
if uint32(Z)<2{N=cj
O=ck
goto f
}
oI=Fn17360(m,j,D,f,d)
a=m.M
oJ=m.ExcPending
if oJ!=0{goto a
}
if oI==0{g=e
h=c
goto b
}
g0=1
g1=0
oK= *_i32(a,uint32(j)+4)
if oK!=g0{cl=g1
goto K
}
oL= *_i32(a,uint32(j))
oM= *_i32(a,uint32(oL))
if oM!=1{cl=g1
goto K
}
oN= *_i32(a,uint32(j)+12)
cl=base.B2i32(oN==0)
K:if cl!=0{aE=g0
goto J
}
if Z==2{N=cj
O=ck
goto f
}
cm=2
dq:oO=Fn17359(m,j,j,j,f,d)
a=m.M
oP=m.ExcPending
if oP!=0{goto a
}
if oO==0{g=e
h=c
goto b
}
g2=0
oQ= *_i32(a,uint32(j)+4)
if oQ!=1{cn=g2
goto L
}
oR= *_i32(a,uint32(j))
oS= *_i32(a,uint32(oR))
if oS!=1{cn=g2
goto L
}
oT= *_i32(a,uint32(j)+12)
cn=base.B2i32(oT==0)
L:if cn!=0{aE=cm
goto J
}
g3=cm+1
if Z!=g3{cm=g3
goto dq
}
N=cj
O=ck
goto f
do:g4=Z-aE
dr:oY=Fn17360(m,j,j,f,d)
a=m.M
oZ=m.ExcPending
if oZ!=0{goto a
}
if oY==0{g=e
h=c
goto b
}
g5=g4-1
if 2<=g5{g4=g5
goto dr
}
goto dp
cx:g7=r
goto cy
cz:if r!=0{goto ds
}
g8=base.B2i32(B!=0)
dt:aH=g8
goto q
ds:g8= -1
goto dt
cA:aF= -1
goto cB
m:aH=aG
goto q
cC:ha=1
goto cD
F:aG=ha
goto m
cE:aH=0
goto q
bv:Fn17305(m,g)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
goto bw
bu:hj= *_i32(a,uint32(d)+36)
if hj!=0{goto du
}
pf= *_i32(a,uint32(d)+24)
hk=pf-1
*_i32(a,uint32(d)+24)=hk
cr= *_i32(a,uint32(d)+32)
pg= *_i32(a,uint32(d)+20)
aJ= *_i32(a,uint32(pg+hk<<2))
if uint32(cr)<=uint32(aJ){goto M
}
hl= *_i32(a,uint32(d)+12)
aK=cr-aJ
*_i32(a,uint32(d)+12)=hl-aK
cs=1
ct=(hl-cs)&15
if aK&cs==0{cu=aK
cv=ct
goto N
}
hm=1
hn=aK-hm
if ct!=0{cu=hn
cv=ct-hm
goto N
}
ph= *_i32(a,uint32(d)+4)
pi= *_i32(a,uint32(ph)+320)
*_i32(a,uint32(d)+4)=pi
cu=hn
cv=15
N:if cr==aJ+cs{goto M
}
cw=cv
ho=cu
dv:if cw==0{goto dw
}
cx=cw-1
dx:if cx!=0{goto dy
}
pl= *_i32(a,uint32(d)+4)
pm= *_i32(a,uint32(pl)+320)
*_i32(a,uint32(d)+4)=pm
hp=15
dz:hq=ho-2
if hq!=0{cw=hp
ho=hq
goto dv
}
M: *_i32(a,uint32(d)+40)=0
*_i32(a,uint32(d)+32)=aJ
goto w
du: *_i32(a,uint32(d)+36)=hj-1
goto w
dw:pj= *_i32(a,uint32(d)+4)
pk= *_i32(a,uint32(pj)+320)
*_i32(a,uint32(d)+4)=pk
cx=15
goto dx
dy:hp=cx-1
goto dz
bl:pn=Fn17921(m)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
if pn==25165935{goto dA
}
pu=Fn17935(m)
a=m.M
pv=m.ExcPending
if pv!=0{goto a
}
Fn17928(m)
a=m.M
pw=m.ExcPending
if pw!=0{goto a
}
Fn17929(m,9122488,117,8586241)
a=m.M
px=m.ExcPending
if px!=0{goto a
}
hs=0
Fn17930(m,16,524291,hs,hs)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
i=y
l=C
n=E
goto c
dA:pp=Fn17933(m)
a=m.M
pq=m.ExcPending
if pq!=0{goto a
}
Fn17928(m)
a=m.M
pr=m.ExcPending
if pr!=0{goto a
}
Fn17929(m,9122488,112,8586241)
a=m.M
ps=m.ExcPending
if ps!=0{goto a
}
hr=0
Fn17930(m,16,110,hr,hr)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
i=y
l=C
n=E
goto c
bm:ht=0
goto bn
bo:pE= *_i32(a,uint32(s)+4)
hv= *_i32(a,uint32(l0)+40)
if pE==0{goto dB
}
pN=Fn17349(m,s,hv,s)
a=m.M
pO=m.ExcPending
if pO!=0{goto a
}
if pN==0{i=y
l=C
n=E
goto c
}
goto bp
dB:pF=Fn17824(m,Q,hv,y)
a=m.M
pG=m.ExcPending
if pG!=0{goto a
}
switch pF+2{case 0:i=y
l=C
n=E
goto c
default:case 3:goto dC
}
Fn17928(m)
a=m.M
pK=m.ExcPending
if pK!=0{goto a
}
Fn17929(m,9122488,137,8586241)
a=m.M
pL=m.ExcPending
if pL!=0{goto a
}
hx=0
Fn17930(m,16,110,hx,hx)
a=m.M
pM=m.ExcPending
if pM!=0{goto a
}
i=y
l=C
n=E
goto c
dC:Fn17928(m)
a=m.M
pH=m.ExcPending
if pH!=0{goto a
}
Fn17929(m,9122488,132,8586241)
a=m.M
pI=m.ExcPending
if pI!=0{goto a
}
hw=0
Fn17930(m,16,109,hw,hw)
a=m.M
pJ=m.ExcPending
if pJ!=0{goto a
}
i=y
l=C
n=E
goto c
bq:hy=0
goto br
bs:Fn17928(m)
a=m.M
pS=m.ExcPending
if pS!=0{goto a
}
Fn17929(m,9122488,144,8586241)
a=m.M
pT=m.ExcPending
if pT!=0{goto a
}
hz=0
Fn17930(m,16,786691,hz,hz)
a=m.M
pU=m.ExcPending
if pU!=0{goto a
}
i=y
l=C
n=E
goto c
bt:hA= *_i32(a,uint32(i)+36)
if hA!=0{goto dD
}
pX= *_i32(a,uint32(i)+24)
hB=pX-1
*_i32(a,uint32(i)+24)=hB
cy= *_i32(a,uint32(i)+32)
pY= *_i32(a,uint32(i)+20)
aM= *_i32(a,uint32(pY+hB<<2))
if uint32(cy)<=uint32(aM){goto O
}
hC= *_i32(a,uint32(i)+12)
aN=cy-aM
*_i32(a,uint32(i)+12)=hC-aN
cz=1
cA=(hC-cz)&15
if aN&cz==0{cB=aN
cC=cA
goto P
}
hD=1
hE=aN-hD
if cA!=0{cB=hE
cC=cA-hD
goto P
}
pZ= *_i32(a,uint32(i)+4)
p0= *_i32(a,uint32(pZ)+320)
*_i32(a,uint32(i)+4)=p0
cB=hE
cC=15
P:if cy==aM+cz{goto O
}
cD=cC
hF=cB
dE:if cD==0{goto dF
}
cE=cD-1
dG:if cE!=0{goto dH
}
p3= *_i32(a,uint32(i)+4)
p4= *_i32(a,uint32(p3)+320)
*_i32(a,uint32(i)+4)=p4
hG=15
dI:hH=hF-2
if hH!=0{cD=hG
hF=hH
goto dE
}
O: *_i32(a,uint32(i)+40)=0
*_i32(a,uint32(i)+32)=aM
goto v
dD: *_i32(a,uint32(i)+36)=hA-1
goto v
dF:p1= *_i32(a,uint32(i)+4)
p2= *_i32(a,uint32(p1)+320)
*_i32(a,uint32(i)+4)=p2
cE=15
goto dG
dH:hG=cE-1
goto dI
t:Fn17286(m,b)
a=m.M
p7=m.ExcPending
if p7!=0{goto a
}
P=Fn17288(m,b)
a=m.M
p8=m.ExcPending
if p8!=0{goto a
}
T=Fn17288(m,b)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
K=Fn17288(m,b)
a=m.M
qa=m.ExcPending
if qa!=0{goto a
}
L=Fn17288(m,b)
a=m.M
qb=m.ExcPending
if qb!=0{goto a
}
if L==0{G=c
goto e
}
p=l0+44
qc=Fn17653(m,T,l2,p)
a=m.M
qd=m.ExcPending
if qd!=0{goto a
}
if qc==0{G=c
goto e
}
qe= *_i32(a,uint32(T)+4)
if qe==0{goto dJ
}
qZ= *_i32(a,uint32(l0))
q0= *_i32(a,uint32(qZ)+132)
q1=m.T0[q0].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,P,T,b)
a=m.M
q2=m.ExcPending
if q2!=0{goto a
}
if q1==0{G=c
goto e
}
q3= *_i32(a,uint32(l0)+72)
q4= *_i32(a,uint32(l0))
q5= *_i32(a,uint32(q4)+136)
q6=m.T0[q5].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,P,q3,P,b)
a=m.M
q7=m.ExcPending
if q7!=0{goto a
}
if q6==0{G=c
goto e
}
q8= *_i32(a,uint32(l0)+68)
q9=Fn17652(m,P,q8,P)
a=m.M
ra=m.ExcPending
if ra!=0{goto a
}
if q9==0{G=c
goto e
}
rb=Fn17652(m,P,T,P)
a=m.M
rc=m.ExcPending
if rc!=0{goto a
}
if rb==0{G=c
goto e
}
rd=Fn17932(m)
a=m.M
re=m.ExcPending
if re!=0{goto a
}
rf= *_i32(a,uint32(p))
if rf==0{goto dK
}
Fn17286(m,b)
a=m.M
rg=m.ExcPending
if rg!=0{goto a
}
I=Fn17288(m,b)
a=m.M
rh=m.ExcPending
if rh!=0{goto a
}
u=Fn17288(m,b)
a=m.M
ri=m.ExcPending
if ri!=0{goto a
}
z=Fn17288(m,b)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
if z==0{W=c
goto g
}
rk=Fn17653(m,I,P,p)
a=m.M
rl=m.ExcPending
if rl!=0{goto a
}
if rk==0{W=c
goto g
}
rm= *_i32(a,uint32(I)+4)
if rm==0{goto dL
}
rv=int32(*_u8(a,uint32(p)))
if rv&1!=0{goto dM
}
an=Fn17288(m,b)
a=m.M
r5=m.ExcPending
if r5!=0{goto a
}
dO=Fn17288(m,b)
a=m.M
r6=m.ExcPending
if r6!=0{goto a
}
dP=Fn17288(m,b)
a=m.M
r7=m.ExcPending
if r7!=0{goto a
}
if dP==0{W=c
goto g
}
dQ=c
dN:r8= *_i32(a,uint32(p))
i6=0
r9=Fn17648(m,an,r8,i6,i6,b)
a=m.M
sa=m.ExcPending
if sa!=0{goto a
}
if r9==0{goto dO
}
sj=Fn17653(m,an,an,p)
a=m.M
sk=m.ExcPending
if sk!=0{goto a
}
if sj==0{goto dP
}
jn=0
*_i32(a,uint32(u)+4)=jn
*_i32(a,uint32(u)+12)=jn
st=Fn17312(m,z,an)
a=m.M
su=m.ExcPending
if su!=0{goto a
}
if st==0{goto dQ
}
sD= *_i32(a,uint32(p))
if sD<2{goto Q
}
jw=1
dR:sE=Fn17655(m,u,u,p,b)
a=m.M
sF=m.ExcPending
if sF!=0{goto a
}
if sE==0{goto dS
}
sO=Fn17655(m,dO,z,p,b)
a=m.M
sP=m.ExcPending
if sP!=0{goto a
}
if sO==0{goto dT
}
sY=Fn17654(m,dP,dO,I,p,b)
a=m.M
sZ=m.ExcPending
if sZ!=0{goto a
}
if sY==0{goto dU
}
s8=Fn17652(m,u,u,dP)
a=m.M
s9=m.ExcPending
if s9!=0{goto a
}
if s8==0{goto dV
}
ti=Fn17652(m,z,dO,an)
a=m.M
tj=m.ExcPending
if tj!=0{goto a
}
if ti!=0{goto dW
}
if b!=0{goto dX
}
R:w=0
d:if w==0{goto dY
}
ur=Fn17935(m)
a=m.M
us=m.ExcPending
if us!=0{goto a
}
ut= *_i32(a,uint32(L)+4)
if ut<=0{goto dZ
}
uu= *_i32(a,uint32(L))
uv= *_i32(a,uint32(uu))
lk=uv&1
d0:uw= *_i32(a,uint32(l0))
ux= *_i32(a,uint32(uw)+128)
uy=m.T0[ux].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,K,T,L,b)
a=m.M
uz=m.ExcPending
if uz!=0{goto a
}
if uy==0{G=c
goto e
}
ll=0
if base.B2i32(l3==ll)^base.B2i32(lk!=ll)!=0{goto S
}
uA=Fn17652(m,K,K,T)
a=m.M
uB=m.ExcPending
if uB!=0{goto a
}
if uA==0{G=c
goto e
}
S:uC=Fn17774(m,l0,l1,T,K,b)
a=m.M
uD=m.ExcPending
if uD!=0{goto a
}
G=base.B2i32(uC!=0)
e:if b!=0{goto d1
}
T:Fn17285(m,hJ)
a=m.M
uM=m.ExcPending
if uM!=0{goto a
}
lu=G
goto a3
dJ:cG= *_i32(a,uint32(l0)+72)
cH=0
qf= *_i32(a,uint32(p))
if qf==cH{goto d2
}
Fn17286(m,b)
a=m.M
qg=m.ExcPending
if qg!=0{goto a
}
F=Fn17288(m,b)
a=m.M
qh=m.ExcPending
if qh!=0{goto a
}
if F==0{de=cH
goto U
}
qi= *_i32(a,uint32(p))
qj=Fn17327(m,F,qi-1)
a=m.M
qk=m.ExcPending
if qk!=0{goto a
}
if qj==0{de=cH
goto U
}
ql= *_i32(a,uint32(F)+4)
if ql==0{goto d3
}
cI=1
qo= *_i32(a,uint32(F)+4)
if qo==cI{goto d4
}
d5:hL=0
d6:if hL!=0{goto d7
}
Fn17286(m,b)
a=m.M
qt=m.ExcPending
if qt!=0{goto a
}
U=Fn17288(m,b)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
if U==0{am=c
goto n
}
qv=Fn17653(m,U,cG,p)
a=m.M
qw=m.ExcPending
if qw!=0{goto a
}
if qv==0{am=c
goto n
}
cJ=0
cK= *_i32(a,uint32(F)+4)
cL=cK-1
qx=int32(*_u8(a,uint32(F)+16))
if qx&4!=0{goto d8
}
if cK==0{goto d9
}
qz= *_i32(a,uint32(F))
cW= *_i32(a,uint32(qz+cL<<2))
h4=0
h5=16
cX=int32(uint32(cW)>>(uint(h5)%32))
if cX!=0{goto ea
}
h6=h4
eb:if cX!=0{goto ec
}
cY=cW
ed:cZ=int32(uint32(cY)>>8)
if cZ!=0{goto ee
}
h7=0
ef:if cZ!=0{goto eg
}
c0=cY
eh:c1=int32(uint32(c0)>>4)
if c1!=0{goto ei
}
h8=0
ej:if c1!=0{goto ek
}
c2=c0
el:c3=int32(uint32(c2)>>2)
if c3!=0{goto em
}
h9=0
en:if c3!=0{goto eo
}
ia=c2
ep:aP=cL<<5|base.B2i32(cW!=h4)|h6|h7|h8|h9+base.B2i32(1<uint32(ia))
V:if 2<=aP{goto eq
}
er:qH=Fn17312(m,K,U)
a=m.M
qI=m.ExcPending
if qI!=0{goto a
}
am=base.B2i32(qH!=0)
n:if b!=0{goto es
}
W:dd=am
X:de=dd
U:if b!=0{goto et
}
Y:iu=de
eu:if iu!=0{goto S
}
G=c
goto e
d2:hK=0
*_i32(a,uint32(K)+4)=hK
*_i32(a,uint32(K)+12)=hK
iu=1
goto eu
d3:qm=Fn17316(m,K,1)
a=m.M
qn=m.ExcPending
if qn!=0{goto a
}
dd=qm
goto X
d4:qp= *_i32(a,uint32(F))
qq= *_i32(a,uint32(qp))
if qq==cI{hL=cI
goto d6
}
goto d5
d7:qr=Fn17312(m,K,cG)
a=m.M
qs=m.ExcPending
if qs!=0{goto a
}
dd=base.B2i32(qr!=0)
goto X
d8:hM= *_i32(a,uint32(F)+8)
if 0<hM{goto ev
}
h2=cJ
ew:if cK!=0{goto ex
}
h3=0
ey:aP=h3
goto V
ev:qy= *_i32(a,uint32(F))
cM=qy
aO=cL
hN=cJ
hO=hM
hP=cJ
ez:if aO!=0{goto eA
}
cN= -1
eB:hQ=0
hR=16
cO= *_i32(a,uint32(cM))
cP=int32(uint32(cO)>>(uint(hR)%32))
if cP!=0{goto eC
}
hS=hQ
eD:hT=0
if cP!=0{goto eE
}
cQ=cO
eF:cR=int32(uint32(cQ)>>8)
if cR!=0{goto eG
}
hU=hT
eH:if cR!=0{goto eI
}
cS=cQ
eJ:cT=int32(uint32(cS)>>4)
if cT!=0{goto eK
}
hV=0
eL:if cT!=0{goto eM
}
cU=cS
eN:cV=int32(uint32(cU)>>2)
if cV!=0{goto eO
}
hW=0
eP:if cV!=0{goto eQ
}
hX=cU
eR:if aO!=0{goto eS
}
hY=hS|base.B2i32(cO!=hT)|hU|hV|hW+base.B2i32(1<uint32(hX))
eT:hZ=(cN^-1)&32+hN+hY
h0=1
h1=hO-h0
if h1!=0{cM=cM+4
aO=aO-h0
hN=hZ
hO=h1
hP=cN
goto ez
}
h2=hZ
goto ew
eA:cN=hP
goto eB
eC:hS=hR
goto eD
eE:cQ=cP
goto eF
eG:hU=8
goto eH
eI:cS=cR
goto eJ
eK:hV=4
goto eL
eM:cU=cT
goto eN
eO:hW=2
goto eP
eQ:hX=cV
goto eR
eS:hY=hQ
goto eT
ex:h3=h2
goto ey
d9:aP=0
goto V
ea:h6=h5
goto eb
ec:cY=cX
goto ed
ee:h7=8
goto ef
eg:c0=cZ
goto eh
ei:h8=4
goto ej
ek:c2=c1
goto el
em:h9=2
goto en
eo:ia=c3
goto ep
eq:ib=aP-1
eU:qA=Fn17655(m,U,U,p,b)
a=m.M
qB=m.ExcPending
if qB!=0{goto a
}
if qA==0{am=c
goto n
}
al=ib-1
c4=0
if al<c4{c5=c4
goto Z
}
ic=int32(uint32(al)>>5)
qC= *_i32(a,uint32(F)+4)
if qC<=ic{c5=c4
goto Z
}
qD= *_i32(a,uint32(F))
qE= *_i32(a,uint32(qD+ic<<2))
c5=int32(uint32(qE)>>(uint(al)%32))&1
Z:if c5!=0{goto eV
}
eW:if 0<al{ib=al
goto eU
}
goto er
eV:qF=Fn17654(m,U,U,cG,p,b)
a=m.M
qG=m.ExcPending
if qG!=0{goto a
}
if qF==0{am=c
goto n
}
goto eW
es:id= *_i32(a,uint32(b)+36)
if id!=0{goto eX
}
qJ= *_i32(a,uint32(b)+24)
ie=qJ-1
*_i32(a,uint32(b)+24)=ie
c6= *_i32(a,uint32(b)+32)
qK= *_i32(a,uint32(b)+20)
aQ= *_i32(a,uint32(qK+ie<<2))
if uint32(c6)<=uint32(aQ){goto aa
}
ig= *_i32(a,uint32(b)+12)
aR=c6-aQ
*_i32(a,uint32(b)+12)=ig-aR
c7=1
c8=(ig-c7)&15
if aR&c7==0{c9=aR
da=c8
goto ab
}
ih=1
ii=aR-ih
if c8!=0{c9=ii
da=c8-ih
goto ab
}
qL= *_i32(a,uint32(b)+4)
qM= *_i32(a,uint32(qL)+320)
*_i32(a,uint32(b)+4)=qM
c9=ii
da=15
ab:if c6==aQ+c7{goto aa
}
db=da
ij=c9
eY:if db==0{goto eZ
}
dc=db-1
e0:if dc!=0{goto e1
}
qP= *_i32(a,uint32(b)+4)
qQ= *_i32(a,uint32(qP)+320)
*_i32(a,uint32(b)+4)=qQ
ik=15
e2:il=ij-2
if il!=0{db=ik
ij=il
goto eY
}
aa: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aQ
goto W
eX: *_i32(a,uint32(b)+36)=id-1
goto W
eZ:qN= *_i32(a,uint32(b)+4)
qO= *_i32(a,uint32(qN)+320)
*_i32(a,uint32(b)+4)=qO
dc=15
goto e0
e1:ik=dc-1
goto e2
et:im= *_i32(a,uint32(b)+36)
if im!=0{goto e3
}
qR= *_i32(a,uint32(b)+24)
in=qR-1
*_i32(a,uint32(b)+24)=in
df= *_i32(a,uint32(b)+32)
qS= *_i32(a,uint32(b)+20)
aS= *_i32(a,uint32(qS+in<<2))
if uint32(df)<=uint32(aS){goto ac
}
io= *_i32(a,uint32(b)+12)
aT=df-aS
*_i32(a,uint32(b)+12)=io-aT
dg=1
dh=(io-dg)&15
if aT&dg==0{di=aT
dj=dh
goto ad
}
ip=1
iq=aT-ip
if dh!=0{di=iq
dj=dh-ip
goto ad
}
qT= *_i32(a,uint32(b)+4)
qU= *_i32(a,uint32(qT)+320)
*_i32(a,uint32(b)+4)=qU
di=iq
dj=15
ad:if df==aS+dg{goto ac
}
dk=dj
ir=di
e4:if dk==0{goto e5
}
dl=dk-1
e6:if dl!=0{goto e7
}
qX= *_i32(a,uint32(b)+4)
qY= *_i32(a,uint32(qX)+320)
*_i32(a,uint32(b)+4)=qY
is=15
e8:it=ir-2
if it!=0{dk=is
ir=it
goto e4
}
ac: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aS
goto Y
e3: *_i32(a,uint32(b)+36)=im-1
goto Y
e5:qV= *_i32(a,uint32(b)+4)
qW= *_i32(a,uint32(qV)+320)
*_i32(a,uint32(b)+4)=qW
dl=15
goto e6
e7:is=dl-1
goto e8
dK:iv=0
*_i32(a,uint32(L)+4)=iv
*_i32(a,uint32(L)+12)=iv
w=1
goto d
g:if b!=0{goto e9
}
ae:w=W
goto d
dL:iw=0
*_i32(a,uint32(L)+4)=iw
*_i32(a,uint32(L)+12)=iw
if b!=0{goto fa
}
af:w=1
goto d
fa:ix= *_i32(a,uint32(b)+36)
if ix!=0{goto fb
}
rn= *_i32(a,uint32(b)+24)
iy=rn-1
*_i32(a,uint32(b)+24)=iy
dm= *_i32(a,uint32(b)+32)
ro= *_i32(a,uint32(b)+20)
aU= *_i32(a,uint32(ro+iy<<2))
if uint32(dm)<=uint32(aU){goto ag
}
iz= *_i32(a,uint32(b)+12)
aV=dm-aU
*_i32(a,uint32(b)+12)=iz-aV
dn=1
do=(iz-dn)&15
if aV&dn==0{dp=aV
dq=do
goto ah
}
iA=1
iB=aV-iA
if do!=0{dp=iB
dq=do-iA
goto ah
}
rp= *_i32(a,uint32(b)+4)
rq= *_i32(a,uint32(rp)+320)
*_i32(a,uint32(b)+4)=rq
dp=iB
dq=15
ah:if dm==aU+dn{goto ag
}
dr=dq
iC=dp
fc:if dr==0{goto fd
}
ds=dr-1
fe:if ds!=0{goto ff
}
rt= *_i32(a,uint32(b)+4)
ru= *_i32(a,uint32(rt)+320)
*_i32(a,uint32(b)+4)=ru
iD=15
fg:iE=iC-2
if iE!=0{dr=iD
iC=iE
goto fc
}
ag: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aU
goto af
fb: *_i32(a,uint32(b)+36)=ix-1
goto af
fd:rr= *_i32(a,uint32(b)+4)
rs= *_i32(a,uint32(rr)+320)
*_i32(a,uint32(b)+4)=rs
ds=15
goto fe
ff:iD=ds-1
goto fg
r:tG=Fn17655(m,z,u,p,b)
a=m.M
tH=m.ExcPending
if tH!=0{goto a
}
if tG==0{W=c
goto g
}
tI=Fn17652(m,z,u,z)
a=m.M
tJ=m.ExcPending
if tJ!=0{goto a
}
if tI==0{W=c
goto g
}
eS=0
tK=m.G0
v=tK-16
if I!=0{goto fh
}
kl=eS
fi:if kl==0{goto fj
}
bk= *_i32(a,uint32(I))
bl= *_i32(a,uint32(z))
tL=int32(*_u8(a,uint32(z)+16))
if tL&4==0{goto fk
}
fl:ab= *_i32(a,uint32(z)+4)
ac= *_i32(a,uint32(I)+4)
if ab<ac{goto fm
}
J=ac
fn:if J<=0{bn=eS
goto fo
}
eT=bl
kn=eS
eU=bk
ko=J
fp:ao= *_i32(a,uint32(eT))
ap= *_i32(a,uint32(eU))
kp=ao^ap
kq=31
eV=(ao-ap^ap|kp^ao)>>(uint(kq)%32)
*_i32(a,uint32(v)+12)=eV
kr= -1
ks=eV^kr
*_i32(a,uint32(v)+12)=ks
eW=(ap^(ao^(ap-ao)|kp))>>(uint(kq)%32)
*_i32(a,uint32(v)+12)=eW
kt=eW^kr
*_i32(a,uint32(v)+12)=kt
ku=1
kv=kt&(eV|kn&ks)|eW&ku
kw=4
kx=ko-ku
if kx!=0{eT=eT+kw
kn=kv
eU=eU+kw
ko=kx
goto fp
}
bn=kv
fo:if ab<=ac{aq=bn
goto ai
}
kG=ab-J
if kG&1!=0{goto fq
}
e0=bn
e1=J
fr:if kG==1{aq=e0
goto ai
}
bp=bl+e1<<2
kJ=ab-e1
kK=e0
fs:tP= *_i32(a,uint32(bp))
if tP!=0{goto ft
}
bq= -1
fu: *_i32(a,uint32(v)+12)=bq
kL= -1
kM=bq^kL
*_i32(a,uint32(v)+12)=kM
tQ= *_i32(a,uint32(bp+4))
if tQ!=0{goto fv
}
br=kL
fw: *_i32(a,uint32(v)+12)=br
kN=br^ -1
*_i32(a,uint32(v)+12)=kN
kO=1
kP=kN&kO|br&(kM&kO|kK&bq)
kQ=kJ-2
if kQ!=0{bp=bp+8
kJ=kQ
kK=kP
goto fs
}
aq=kP
ai:if ac<=ab{V=aq
goto i
}
kR=ac-J
if kR&1!=0{goto fx
}
e2=aq
e3=J
fy:if kR==1{V=e2
goto i
}
bt=bk+e3<<2
kT=ac-e3
kU=e2
fz:tS= *_i32(a,uint32(bt))
if tS!=0{goto fA
}
bu= -1
fB: *_i32(a,uint32(v)+12)=bu
kV= -1
kW=bu^kV
*_i32(a,uint32(v)+12)=kW
tT= *_i32(a,uint32(bt+4))
if tT!=0{goto fC
}
bv=kV
fD: *_i32(a,uint32(v)+12)=bv
kX=bv^ -1
*_i32(a,uint32(v)+12)=kX
kY=kX|bv&(kW|kU&bu)
kZ=kT-2
if kZ!=0{bt=bt+8
kT=kZ
kU=kY
goto fz
}
V=kY
i:k0=V
fE:if k0!=0{goto fF
}
t5=Fn17312(m,L,u)
a=m.M
t6=m.ExcPending
if t6!=0{goto a
}
W=base.B2i32(t5!=0)
goto g
dM:rw=Fn17312(m,u,I)
a=m.M
rx=m.ExcPending
if rx!=0{goto a
}
if rw==0{W=c
goto g
}
ry= *_i32(a,uint32(p))
if ry<3{goto r
}
iF=0
fG:rz=Fn17655(m,u,u,p,b)
a=m.M
rA=m.ExcPending
if rA!=0{goto a
}
if rz==0{goto fH
}
rJ=Fn17655(m,u,u,p,b)
a=m.M
rK=m.ExcPending
if rK!=0{goto a
}
if rJ==0{goto fI
}
rT=Fn17652(m,u,u,I)
a=m.M
rU=m.ExcPending
if rU!=0{goto a
}
if rT!=0{goto fJ
}
if b!=0{goto fK
}
aj:w=0
goto d
fH:if b!=0{goto fL
}
ak:w=0
goto d
fL:iG= *_i32(a,uint32(b)+36)
if iG!=0{goto fM
}
rB= *_i32(a,uint32(b)+24)
iH=rB-1
*_i32(a,uint32(b)+24)=iH
dt= *_i32(a,uint32(b)+32)
rC= *_i32(a,uint32(b)+20)
aW= *_i32(a,uint32(rC+iH<<2))
if uint32(dt)<=uint32(aW){goto al
}
iI= *_i32(a,uint32(b)+12)
aX=dt-aW
*_i32(a,uint32(b)+12)=iI-aX
du=1
dv=(iI-du)&15
if aX&du==0{dw=aX
dx=dv
goto am
}
iJ=1
iK=aX-iJ
if dv!=0{dw=iK
dx=dv-iJ
goto am
}
rD= *_i32(a,uint32(b)+4)
rE= *_i32(a,uint32(rD)+320)
*_i32(a,uint32(b)+4)=rE
dw=iK
dx=15
am:if dt==aW+du{goto al
}
dy=dx
iL=dw
fN:if dy==0{goto fO
}
dz=dy-1
fP:if dz!=0{goto fQ
}
rH= *_i32(a,uint32(b)+4)
rI= *_i32(a,uint32(rH)+320)
*_i32(a,uint32(b)+4)=rI
iM=15
fR:iN=iL-2
if iN!=0{dy=iM
iL=iN
goto fN
}
al: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aW
goto ak
fM: *_i32(a,uint32(b)+36)=iG-1
goto ak
fO:rF= *_i32(a,uint32(b)+4)
rG= *_i32(a,uint32(rF)+320)
*_i32(a,uint32(b)+4)=rG
dz=15
goto fP
fQ:iM=dz-1
goto fR
fI:if b!=0{goto fS
}
an:w=0
goto d
fS:iO= *_i32(a,uint32(b)+36)
if iO!=0{goto fT
}
rL= *_i32(a,uint32(b)+24)
iP=rL-1
*_i32(a,uint32(b)+24)=iP
dA= *_i32(a,uint32(b)+32)
rM= *_i32(a,uint32(b)+20)
aY= *_i32(a,uint32(rM+iP<<2))
if uint32(dA)<=uint32(aY){goto ao
}
iQ= *_i32(a,uint32(b)+12)
aZ=dA-aY
*_i32(a,uint32(b)+12)=iQ-aZ
dB=1
dC=(iQ-dB)&15
if aZ&dB==0{dD=aZ
dE=dC
goto ap
}
iR=1
iS=aZ-iR
if dC!=0{dD=iS
dE=dC-iR
goto ap
}
rN= *_i32(a,uint32(b)+4)
rO= *_i32(a,uint32(rN)+320)
*_i32(a,uint32(b)+4)=rO
dD=iS
dE=15
ap:if dA==aY+dB{goto ao
}
dF=dE
iT=dD
fU:if dF==0{goto fV
}
dG=dF-1
fW:if dG!=0{goto fX
}
rR= *_i32(a,uint32(b)+4)
rS= *_i32(a,uint32(rR)+320)
*_i32(a,uint32(b)+4)=rS
iU=15
fY:iV=iT-2
if iV!=0{dF=iU
iT=iV
goto fU
}
ao: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aY
goto an
fT: *_i32(a,uint32(b)+36)=iO-1
goto an
fV:rP= *_i32(a,uint32(b)+4)
rQ= *_i32(a,uint32(rP)+320)
*_i32(a,uint32(b)+4)=rQ
dG=15
goto fW
fX:iU=dG-1
goto fY
fJ:iW=1
iX=iF+iW
rV= *_i32(a,uint32(p))
rW=base.I32_div_s(rV-iW,int32(2))
if rW<=iX{goto r
}
iF=iX
goto fG
fK:iY= *_i32(a,uint32(b)+36)
if iY!=0{goto fZ
}
rX= *_i32(a,uint32(b)+24)
iZ=rX-1
*_i32(a,uint32(b)+24)=iZ
dH= *_i32(a,uint32(b)+32)
rY= *_i32(a,uint32(b)+20)
a0= *_i32(a,uint32(rY+iZ<<2))
if uint32(dH)<=uint32(a0){goto aq
}
i0= *_i32(a,uint32(b)+12)
a1=dH-a0
*_i32(a,uint32(b)+12)=i0-a1
dI=1
dJ=(i0-dI)&15
if a1&dI==0{dK=a1
dL=dJ
goto ar
}
i1=1
i2=a1-i1
if dJ!=0{dK=i2
dL=dJ-i1
goto ar
}
rZ= *_i32(a,uint32(b)+4)
r0= *_i32(a,uint32(rZ)+320)
*_i32(a,uint32(b)+4)=r0
dK=i2
dL=15
ar:if dH==a0+dI{goto aq
}
dM=dL
i3=dK
f0:if dM==0{goto f1
}
dN=dM-1
f2:if dN!=0{goto f3
}
r3= *_i32(a,uint32(b)+4)
r4= *_i32(a,uint32(r3)+320)
*_i32(a,uint32(b)+4)=r4
i4=15
f4:i5=i3-2
if i5!=0{dM=i4
i3=i5
goto f0
}
aq: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=a0
goto aj
fZ: *_i32(a,uint32(b)+36)=iY-1
goto aj
f1:r1= *_i32(a,uint32(b)+4)
r2= *_i32(a,uint32(r1)+320)
*_i32(a,uint32(b)+4)=r2
dN=15
goto f2
f3:i4=dN-1
goto f4
f5:tu= *_i32(a,uint32(z)+4)
if base.B2i32(tu==0)==0{goto r
}
Fn17928(m)
a=m.M
tv=m.ExcPending
if tv!=0{goto a
}
Fn17929(m,9127058,1065,8637324)
a=m.M
tw=m.ExcPending
if tw!=0{goto a
}
kc=0
Fn17930(m,3,113,kc,kc)
a=m.M
tx=m.ExcPending
if tx!=0{goto a
}
if b!=0{goto f6
}
as:w=0
goto d
dO:if b!=0{goto f7
}
at:w=0
goto d
f7:i7= *_i32(a,uint32(b)+36)
if i7!=0{goto f8
}
sb= *_i32(a,uint32(b)+24)
i8=sb-1
*_i32(a,uint32(b)+24)=i8
dR= *_i32(a,uint32(b)+32)
sc= *_i32(a,uint32(b)+20)
a2= *_i32(a,uint32(sc+i8<<2))
if uint32(dR)<=uint32(a2){goto au
}
i9= *_i32(a,uint32(b)+12)
a3=dR-a2
*_i32(a,uint32(b)+12)=i9-a3
dS=1
dT=(i9-dS)&15
if a3&dS==0{dU=a3
dV=dT
goto av
}
ja=1
jb=a3-ja
if dT!=0{dU=jb
dV=dT-ja
goto av
}
sd= *_i32(a,uint32(b)+4)
se= *_i32(a,uint32(sd)+320)
*_i32(a,uint32(b)+4)=se
dU=jb
dV=15
av:if dR==a2+dS{goto au
}
dW=dV
jc=dU
f9:if dW==0{goto ga
}
dX=dW-1
gb:if dX!=0{goto gc
}
sh= *_i32(a,uint32(b)+4)
si= *_i32(a,uint32(sh)+320)
*_i32(a,uint32(b)+4)=si
jd=15
gd:je=jc-2
if je!=0{dW=jd
jc=je
goto f9
}
au: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=a2
goto at
f8: *_i32(a,uint32(b)+36)=i7-1
goto at
ga:sf= *_i32(a,uint32(b)+4)
sg= *_i32(a,uint32(sf)+320)
*_i32(a,uint32(b)+4)=sg
dX=15
goto gb
gc:jd=dX-1
goto gd
dP:if b!=0{goto ge
}
aw:w=0
goto d
ge:jf= *_i32(a,uint32(b)+36)
if jf!=0{goto gf
}
sl= *_i32(a,uint32(b)+24)
jg=sl-1
*_i32(a,uint32(b)+24)=jg
dY= *_i32(a,uint32(b)+32)
sm= *_i32(a,uint32(b)+20)
a4= *_i32(a,uint32(sm+jg<<2))
if uint32(dY)<=uint32(a4){goto ax
}
jh= *_i32(a,uint32(b)+12)
a5=dY-a4
*_i32(a,uint32(b)+12)=jh-a5
dZ=1
d0=(jh-dZ)&15
if a5&dZ==0{d1=a5
d2=d0
goto ay
}
ji=1
jj=a5-ji
if d0!=0{d1=jj
d2=d0-ji
goto ay
}
sn= *_i32(a,uint32(b)+4)
so= *_i32(a,uint32(sn)+320)
*_i32(a,uint32(b)+4)=so
d1=jj
d2=15
ay:if dY==a4+dZ{goto ax
}
d3=d2
jk=d1
gg:if d3==0{goto gh
}
d4=d3-1
gi:if d4!=0{goto gj
}
sr= *_i32(a,uint32(b)+4)
ss= *_i32(a,uint32(sr)+320)
*_i32(a,uint32(b)+4)=ss
jl=15
gk:jm=jk-2
if jm!=0{d3=jl
jk=jm
goto gg
}
ax: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=a4
goto aw
gf: *_i32(a,uint32(b)+36)=jf-1
goto aw
gh:sp= *_i32(a,uint32(b)+4)
sq= *_i32(a,uint32(sp)+320)
*_i32(a,uint32(b)+4)=sq
d4=15
goto gi
gj:jl=d4-1
goto gk
dQ:if b!=0{goto gl
}
az:w=0
goto d
gl:jo= *_i32(a,uint32(b)+36)
if jo!=0{goto gm
}
sv= *_i32(a,uint32(b)+24)
jp=sv-1
*_i32(a,uint32(b)+24)=jp
d5= *_i32(a,uint32(b)+32)
sw= *_i32(a,uint32(b)+20)
a6= *_i32(a,uint32(sw+jp<<2))
if uint32(d5)<=uint32(a6){goto aA
}
jq= *_i32(a,uint32(b)+12)
a7=d5-a6
*_i32(a,uint32(b)+12)=jq-a7
d6=1
d7=(jq-d6)&15
if a7&d6==0{d8=a7
d9=d7
goto aB
}
jr=1
js=a7-jr
if d7!=0{d8=js
d9=d7-jr
goto aB
}
sx= *_i32(a,uint32(b)+4)
sy= *_i32(a,uint32(sx)+320)
*_i32(a,uint32(b)+4)=sy
d8=js
d9=15
aB:if d5==a6+d6{goto aA
}
ea=d9
jt=d8
gn:if ea==0{goto gp
}
eb=ea-1
gq:if eb!=0{goto gr
}
sB= *_i32(a,uint32(b)+4)
sC= *_i32(a,uint32(sB)+320)
*_i32(a,uint32(b)+4)=sC
ju=15
gs:jv=jt-2
if jv!=0{ea=ju
jt=jv
goto gn
}
aA: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=a6
goto az
gm: *_i32(a,uint32(b)+36)=jo-1
goto az
gp:sz= *_i32(a,uint32(b)+4)
sA= *_i32(a,uint32(sz)+320)
*_i32(a,uint32(b)+4)=sA
eb=15
goto gq
gr:ju=eb-1
goto gs
Q:tt= *_i32(a,uint32(z)+4)
if tt==0{goto gt
}
gu:goto f5
dS:if b!=0{goto gv
}
aC:w=0
goto d
gv:jx= *_i32(a,uint32(b)+36)
if jx!=0{goto gw
}
sG= *_i32(a,uint32(b)+24)
jy=sG-1
*_i32(a,uint32(b)+24)=jy
ec= *_i32(a,uint32(b)+32)
sH= *_i32(a,uint32(b)+20)
a8= *_i32(a,uint32(sH+jy<<2))
if uint32(ec)<=uint32(a8){goto aD
}
jz= *_i32(a,uint32(b)+12)
a9=ec-a8
*_i32(a,uint32(b)+12)=jz-a9
ed=1
ee=(jz-ed)&15
if a9&ed==0{ef=a9
eg=ee
goto aE
}
jA=1
jB=a9-jA
if ee!=0{ef=jB
eg=ee-jA
goto aE
}
sI= *_i32(a,uint32(b)+4)
sJ= *_i32(a,uint32(sI)+320)
*_i32(a,uint32(b)+4)=sJ
ef=jB
eg=15
aE:if ec==a8+ed{goto aD
}
eh=eg
jC=ef
gx:if eh==0{goto gy
}
ei=eh-1
gz:if ei!=0{goto gA
}
sM= *_i32(a,uint32(b)+4)
sN= *_i32(a,uint32(sM)+320)
*_i32(a,uint32(b)+4)=sN
jD=15
gB:jE=jC-2
if jE!=0{eh=jD
jC=jE
goto gx
}
aD: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=a8
goto aC
gw: *_i32(a,uint32(b)+36)=jx-1
goto aC
gy:sK= *_i32(a,uint32(b)+4)
sL= *_i32(a,uint32(sK)+320)
*_i32(a,uint32(b)+4)=sL
ei=15
goto gz
gA:jD=ei-1
goto gB
dT:if b!=0{goto gC
}
aF:w=0
goto d
gC:jF= *_i32(a,uint32(b)+36)
if jF!=0{goto gD
}
sQ= *_i32(a,uint32(b)+24)
jG=sQ-1
*_i32(a,uint32(b)+24)=jG
ej= *_i32(a,uint32(b)+32)
sR= *_i32(a,uint32(b)+20)
ba= *_i32(a,uint32(sR+jG<<2))
if uint32(ej)<=uint32(ba){goto aG
}
jH= *_i32(a,uint32(b)+12)
bb=ej-ba
*_i32(a,uint32(b)+12)=jH-bb
ek=1
el=(jH-ek)&15
if bb&ek==0{em=bb
en=el
goto aH
}
jI=1
jJ=bb-jI
if el!=0{em=jJ
en=el-jI
goto aH
}
sS= *_i32(a,uint32(b)+4)
sT= *_i32(a,uint32(sS)+320)
*_i32(a,uint32(b)+4)=sT
em=jJ
en=15
aH:if ej==ba+ek{goto aG
}
eo=en
jK=em
gE:if eo==0{goto gF
}
ep=eo-1
gG:if ep!=0{goto gH
}
sW= *_i32(a,uint32(b)+4)
sX= *_i32(a,uint32(sW)+320)
*_i32(a,uint32(b)+4)=sX
jL=15
gI:jM=jK-2
if jM!=0{eo=jL
jK=jM
goto gE
}
aG: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=ba
goto aF
gD: *_i32(a,uint32(b)+36)=jF-1
goto aF
gF:sU= *_i32(a,uint32(b)+4)
sV= *_i32(a,uint32(sU)+320)
*_i32(a,uint32(b)+4)=sV
ep=15
goto gG
gH:jL=ep-1
goto gI
dU:if b!=0{goto gJ
}
aI:w=0
goto d
gJ:jN= *_i32(a,uint32(b)+36)
if jN!=0{goto gK
}
s0= *_i32(a,uint32(b)+24)
jO=s0-1
*_i32(a,uint32(b)+24)=jO
eq= *_i32(a,uint32(b)+32)
s1= *_i32(a,uint32(b)+20)
bc= *_i32(a,uint32(s1+jO<<2))
if uint32(eq)<=uint32(bc){goto aJ
}
jP= *_i32(a,uint32(b)+12)
bd=eq-bc
*_i32(a,uint32(b)+12)=jP-bd
er=1
es=(jP-er)&15
if bd&er==0{et=bd
eu=es
goto aK
}
jQ=1
jR=bd-jQ
if es!=0{et=jR
eu=es-jQ
goto aK
}
s2= *_i32(a,uint32(b)+4)
s3= *_i32(a,uint32(s2)+320)
*_i32(a,uint32(b)+4)=s3
et=jR
eu=15
aK:if eq==bc+er{goto aJ
}
ev=eu
jS=et
gL:if ev==0{goto gM
}
ew=ev-1
gN:if ew!=0{goto gO
}
s6= *_i32(a,uint32(b)+4)
s7= *_i32(a,uint32(s6)+320)
*_i32(a,uint32(b)+4)=s7
jT=15
gP:jU=jS-2
if jU!=0{ev=jT
jS=jU
goto gL
}
aJ: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=bc
goto aI
gK: *_i32(a,uint32(b)+36)=jN-1
goto aI
gM:s4= *_i32(a,uint32(b)+4)
s5= *_i32(a,uint32(s4)+320)
*_i32(a,uint32(b)+4)=s5
ew=15
goto gN
gO:jT=ew-1
goto gP
dV:if b!=0{goto gQ
}
aL:w=0
goto d
gQ:jV= *_i32(a,uint32(b)+36)
if jV!=0{goto gR
}
ta= *_i32(a,uint32(b)+24)
jW=ta-1
*_i32(a,uint32(b)+24)=jW
ex= *_i32(a,uint32(b)+32)
tb= *_i32(a,uint32(b)+20)
be= *_i32(a,uint32(tb+jW<<2))
if uint32(ex)<=uint32(be){goto aM
}
jX= *_i32(a,uint32(b)+12)
bf=ex-be
*_i32(a,uint32(b)+12)=jX-bf
ey=1
ez=(jX-ey)&15
if bf&ey==0{eA=bf
eB=ez
goto aN
}
jY=1
jZ=bf-jY
if ez!=0{eA=jZ
eB=ez-jY
goto aN
}
tc= *_i32(a,uint32(b)+4)
td= *_i32(a,uint32(tc)+320)
*_i32(a,uint32(b)+4)=td
eA=jZ
eB=15
aN:if ex==be+ey{goto aM
}
eC=eB
j0=eA
gS:if eC==0{goto gT
}
eD=eC-1
gU:if eD!=0{goto gV
}
tg= *_i32(a,uint32(b)+4)
th= *_i32(a,uint32(tg)+320)
*_i32(a,uint32(b)+4)=th
j1=15
gW:j2=j0-2
if j2!=0{eC=j1
j0=j2
goto gS
}
aM: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=be
goto aL
gR: *_i32(a,uint32(b)+36)=jV-1
goto aL
gT:te= *_i32(a,uint32(b)+4)
tf= *_i32(a,uint32(te)+320)
*_i32(a,uint32(b)+4)=tf
eD=15
goto gU
gV:j1=eD-1
goto gW
dW:j3=jw+1
tk= *_i32(a,uint32(p))
if tk<=j3{goto Q
}
jw=j3
goto dR
dX:j4= *_i32(a,uint32(b)+36)
if j4!=0{goto gX
}
tl= *_i32(a,uint32(b)+24)
j5=tl-1
*_i32(a,uint32(b)+24)=j5
eE= *_i32(a,uint32(b)+32)
tm= *_i32(a,uint32(b)+20)
bg= *_i32(a,uint32(tm+j5<<2))
if uint32(eE)<=uint32(bg){goto aO
}
j6= *_i32(a,uint32(b)+12)
bh=eE-bg
*_i32(a,uint32(b)+12)=j6-bh
eF=1
eG=(j6-eF)&15
if bh&eF==0{eH=bh
eI=eG
goto aP
}
j7=1
j8=bh-j7
if eG!=0{eH=j8
eI=eG-j7
goto aP
}
tn= *_i32(a,uint32(b)+4)
to= *_i32(a,uint32(tn)+320)
*_i32(a,uint32(b)+4)=to
eH=j8
eI=15
aP:if eE==bg+eF{goto aO
}
eJ=eI
j9=eH
gY:if eJ==0{goto gZ
}
eK=eJ-1
g0:if eK!=0{goto g1
}
tr= *_i32(a,uint32(b)+4)
ts= *_i32(a,uint32(tr)+320)
*_i32(a,uint32(b)+4)=ts
ka=15
g2:kb=j9-2
if kb!=0{eJ=ka
j9=kb
goto gY
}
aO: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=bg
goto R
gX: *_i32(a,uint32(b)+36)=j4-1
goto R
gZ:tp= *_i32(a,uint32(b)+4)
tq= *_i32(a,uint32(tp)+320)
*_i32(a,uint32(b)+4)=tq
eK=15
goto g0
g1:ka=eK-1
goto g2
gt:if uint32(dQ)<49{dQ=dQ+1
goto dN
}
goto gu
f6:kd= *_i32(a,uint32(b)+36)
if kd!=0{goto g3
}
ty= *_i32(a,uint32(b)+24)
ke=ty-1
*_i32(a,uint32(b)+24)=ke
eL= *_i32(a,uint32(b)+32)
tz= *_i32(a,uint32(b)+20)
bi= *_i32(a,uint32(tz+ke<<2))
if uint32(eL)<=uint32(bi){goto aQ
}
kf= *_i32(a,uint32(b)+12)
bj=eL-bi
*_i32(a,uint32(b)+12)=kf-bj
eM=1
eN=(kf-eM)&15
if bj&eM==0{eO=bj
eP=eN
goto aR
}
kg=1
kh=bj-kg
if eN!=0{eO=kh
eP=eN-kg
goto aR
}
tA= *_i32(a,uint32(b)+4)
tB= *_i32(a,uint32(tA)+320)
*_i32(a,uint32(b)+4)=tB
eO=kh
eP=15
aR:if eL==bi+eM{goto aQ
}
eQ=eP
ki=eO
g4:if eQ==0{goto g5
}
eR=eQ-1
g6:if eR!=0{goto g7
}
tE= *_i32(a,uint32(b)+4)
tF= *_i32(a,uint32(tE)+320)
*_i32(a,uint32(b)+4)=tF
kj=15
g8:kk=ki-2
if kk!=0{eQ=kj
ki=kk
goto g4
}
aQ: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=bi
goto as
g3: *_i32(a,uint32(b)+36)=kd-1
goto as
g5:tC= *_i32(a,uint32(b)+4)
tD= *_i32(a,uint32(tC)+320)
*_i32(a,uint32(b)+4)=tD
eR=15
goto g6
g7:kj=eR-1
goto g8
fh:kl=z
goto fi
fj:km=0
k0=base.B2i32(I==km)-base.B2i32(z==km)
goto fE
g9:bm= *_i32(a,uint32(z)+4)
tN= *_i32(a,uint32(I)+4)
ky=bm-tN
if ky!=0{V=ky
goto i
}
eX=0
if bm<=eX{V=eX
goto i
}
kz=bm<<2-4
eY=kz+bk
kA=bm+1
eZ=bl+kz
ha:kB= *_i32(a,uint32(eZ))
kC= *_i32(a,uint32(eY))
if kB==kC{goto hb
}
if uint32(kC)<uint32(kB){goto hc
}
kF= -1
hd:V=kF
goto i
fk:tM=int32(*_u8(a,uint32(I)+16))
if tM&4==0{goto g9
}
goto fl
fm:J=ab
goto fn
hb:kD=4
kE=kA-1
if 2<=kE{eY=eY-kD
kA=kE
eZ=eZ-kD
goto ha
}
V=eX
goto i
hc:kF=1
goto hd
fq:tO= *_i32(a,uint32(bl+J<<2))
if tO!=0{goto he
}
bo= -1
hf: *_i32(a,uint32(v)+12)=bo
kH=bo^ -1
*_i32(a,uint32(v)+12)=kH
kI=1
e0=kH&kI|bo&bn
e1=J+kI
goto fr
he:bo=0
goto hf
ft:bq=0
goto fu
fv:br=0
goto fw
fx:tR= *_i32(a,uint32(bk+J<<2))
if tR!=0{goto hg
}
bs= -1
hh: *_i32(a,uint32(v)+12)=bs
kS=bs^ -1
*_i32(a,uint32(v)+12)=kS
e2=kS|bs&aq
e3=J+1
goto fy
hg:bs=0
goto hh
fA:bu=0
goto fB
fC:bv=0
goto fD
fF:Fn17928(m)
a=m.M
tU=m.ExcPending
if tU!=0{goto a
}
Fn17929(m,9127058,1075,8637324)
a=m.M
tV=m.ExcPending
if tV!=0{goto a
}
k1=0
Fn17930(m,3,116,k1,k1)
a=m.M
tW=m.ExcPending
if tW!=0{goto a
}
if b!=0{goto hi
}
aS:w=0
goto d
hi:k2= *_i32(a,uint32(b)+36)
if k2!=0{goto hj
}
tX= *_i32(a,uint32(b)+24)
k3=tX-1
*_i32(a,uint32(b)+24)=k3
e4= *_i32(a,uint32(b)+32)
tY= *_i32(a,uint32(b)+20)
bw= *_i32(a,uint32(tY+k3<<2))
if uint32(e4)<=uint32(bw){goto aT
}
k4= *_i32(a,uint32(b)+12)
bx=e4-bw
*_i32(a,uint32(b)+12)=k4-bx
e5=1
e6=(k4-e5)&15
if bx&e5==0{e7=bx
e8=e6
goto aU
}
k5=1
k6=bx-k5
if e6!=0{e7=k6
e8=e6-k5
goto aU
}
tZ= *_i32(a,uint32(b)+4)
t0= *_i32(a,uint32(tZ)+320)
*_i32(a,uint32(b)+4)=t0
e7=k6
e8=15
aU:if e4==bw+e5{goto aT
}
e9=e8
k7=e7
hk:if e9==0{goto hl
}
fa=e9-1
hm:if fa!=0{goto hn
}
t3= *_i32(a,uint32(b)+4)
t4= *_i32(a,uint32(t3)+320)
*_i32(a,uint32(b)+4)=t4
k8=15
ho:k9=k7-2
if k9!=0{e9=k8
k7=k9
goto hk
}
aT: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=bw
goto aS
hj: *_i32(a,uint32(b)+36)=k2-1
goto aS
hl:t1= *_i32(a,uint32(b)+4)
t2= *_i32(a,uint32(t1)+320)
*_i32(a,uint32(b)+4)=t2
fa=15
goto hm
hn:k8=fa-1
goto ho
e9:la= *_i32(a,uint32(b)+36)
if la!=0{goto hp
}
t7= *_i32(a,uint32(b)+24)
lb=t7-1
*_i32(a,uint32(b)+24)=lb
fb= *_i32(a,uint32(b)+32)
t8= *_i32(a,uint32(b)+20)
by= *_i32(a,uint32(t8+lb<<2))
if uint32(fb)<=uint32(by){goto aV
}
lc= *_i32(a,uint32(b)+12)
bz=fb-by
*_i32(a,uint32(b)+12)=lc-bz
fc=1
fd=(lc-fc)&15
if bz&fc==0{fe=bz
ff=fd
goto aW
}
ld=1
le=bz-ld
if fd!=0{fe=le
ff=fd-ld
goto aW
}
t9= *_i32(a,uint32(b)+4)
ua= *_i32(a,uint32(t9)+320)
*_i32(a,uint32(b)+4)=ua
fe=le
ff=15
aW:if fb==by+fc{goto aV
}
fg=ff
lf=fe
hq:if fg==0{goto hr
}
fh=fg-1
hs:if fh!=0{goto ht
}
ud= *_i32(a,uint32(b)+4)
ue= *_i32(a,uint32(ud)+320)
*_i32(a,uint32(b)+4)=ue
lg=15
hu:lh=lf-2
if lh!=0{fg=lg
lf=lh
goto hq
}
aV: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=by
goto ae
hp: *_i32(a,uint32(b)+36)=la-1
goto ae
hr:ub= *_i32(a,uint32(b)+4)
uc= *_i32(a,uint32(ub)+320)
*_i32(a,uint32(b)+4)=uc
fh=15
goto hs
ht:lg=fh-1
goto hu
dY:uf=Fn17921(m)
a=m.M
ug=m.ExcPending
if ug!=0{goto a
}
if uf==25165940{goto hv
}
um=Fn17935(m)
a=m.M
un=m.ExcPending
if un!=0{goto a
}
Fn17928(m)
a=m.M
uo=m.ExcPending
if uo!=0{goto a
}
Fn17929(m,9122527,93,8586287)
a=m.M
up=m.ExcPending
if up!=0{goto a
}
lj=0
Fn17930(m,16,524291,lj,lj)
a=m.M
uq=m.ExcPending
if uq!=0{goto a
}
G=c
goto e
hv:uh=Fn17933(m)
a=m.M
ui=m.ExcPending
if ui!=0{goto a
}
Fn17928(m)
a=m.M
uj=m.ExcPending
if uj!=0{goto a
}
Fn17929(m,9122527,88,8586287)
a=m.M
uk=m.ExcPending
if uk!=0{goto a
}
li=0
Fn17930(m,16,110,li,li)
a=m.M
ul=m.ExcPending
if ul!=0{goto a
}
G=c
goto e
dZ:lk=0
goto d0
d1:lm= *_i32(a,uint32(b)+36)
if lm!=0{goto hw
}
uE= *_i32(a,uint32(b)+24)
ln=uE-1
*_i32(a,uint32(b)+24)=ln
fi= *_i32(a,uint32(b)+32)
uF= *_i32(a,uint32(b)+20)
bA= *_i32(a,uint32(uF+ln<<2))
if uint32(fi)<=uint32(bA){goto aX
}
lo= *_i32(a,uint32(b)+12)
bB=fi-bA
*_i32(a,uint32(b)+12)=lo-bB
fj=1
fk=(lo-fj)&15
if bB&fj==0{fl=bB
fm=fk
goto aY
}
lp=1
lq=bB-lp
if fk!=0{fl=lq
fm=fk-lp
goto aY
}
uG= *_i32(a,uint32(b)+4)
uH= *_i32(a,uint32(uG)+320)
*_i32(a,uint32(b)+4)=uH
fl=lq
fm=15
aY:if fi==bA+fj{goto aX
}
fn=fm
lr=fl
hx:if fn==0{goto hy
}
fo=fn-1
hz:if fo!=0{goto hA
}
uK= *_i32(a,uint32(b)+4)
uL= *_i32(a,uint32(uK)+320)
*_i32(a,uint32(b)+4)=uL
ls=15
hB:lt=lr-2
if lt!=0{fn=ls
lr=lt
goto hx
}
aX: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=bA
goto T
hw: *_i32(a,uint32(b)+36)=lm-1
goto T
hy:uI= *_i32(a,uint32(b)+4)
uJ= *_i32(a,uint32(uI)+320)
*_i32(a,uint32(b)+4)=uJ
fo=15
goto hz
hA:ls=fo-1
goto hB
}
func Fn18379(m*base.Module,l0 int32)int32{return 114
}
func Fn24080(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d8,b6,b7,ak,aV,d9,aW,aX,b8,ea,aY,b9,eb,ec,ca,al int32
var aZ,D,am,ed,ee,cb,a0,a1,a2,ef,a3,a4,R,eg,a5,a6 int32
var cc,eh,a7,cd,a8,ce,j,ei,cf,cg,ej,ek,ch,el,em,en int32
var ci,eo,ep,cj,eq,S,ck,a9,ba,cl,er,an,cm,cn,co,g int32
var bb,es,et,cp,eu,ev,ew,cq,ex,ey,cr,cs,ez,E,ct,eA int32
var eB,ao,bc,cu,cv,T,bd,be,eC,eD,F,c,r,l,bf,eE int32
var b,U,eF,eG,eH,eI,cw,eJ,eK,cx,eL,eM,bg,bh,k,cy int32
var cz,cA,ap,cB,cC,bi,eN,cD,bj,eO,V,eP,eQ,eR,eS,eT int32
var eU,eV,eW,eX,eY,eZ,cE,e0,bk,cF,bl,s,cG,cH,cI,e1 int32
var e2,e3,cJ,cK,cL,h,bm,aq,cM,cN,w,cO,e4,e5,e6,e7 int32
var e8,e9,bn,W,cP,cQ,fa,cR,bo,cS,fb,cT,fc,fd,cU,fe int32
var cV,ff,bp,cW,fg,fh,fi,ar,cX,fj,fk,fl,bq,fm,cY,cZ int32
var fn,as,c0,fo,fp,fq,br,fr,fs,bs,t,c1,ft,fu,fv,fw int32
var fx,c2,c3,G,fy,c4,at,c5,bt,fz,bu,fA,fB,fC,fD,fE int32
var fF,fG,fH,fI,fJ,fK,au,c6,fL,fM,fN,fO,fP,fQ,fR,fS int32
var fT,fU,av,c7,H,fV,bv,fW,c8,fX,fY,fZ,bw,f0,f1,c9 int32
var da,f2,aw,db,n,o,f,p,ax,f3,ay,f4,f5,bx,f6,f7 int32
var f8,e,by,q,bz,dc,az,dd,de,I,df,bA,dg,f9,ga,gb int32
var gc,dh,gd,ge,bB,di,dj,aA,u,gf,dk,gg,gh,gi,gj,J int32
var bC,dl,x,dm,dn,i,gk,gl,bD,do,gm,gn,gp,aB,dp,gq int32
var gr,gs,bE,gt,dq,dr,gu,aC,ds,gv,gw,gx,bF,gy,gz,y int32
var dt,du,dv,K,dw,L,gA,gB,gC,gD,dx,dy,dz,aD,bG,bH int32
var dA,bI,dB,bJ,dC,gE,bK,dD,dE,bL,bM,N,gF,gG,dF,gH int32
var gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT,dG,dH,bN,bO int32
var aE,bP,gU,gV,dI,X,dJ,z,A,v,B,bQ,bR int32
var aF,dK,aG,gW,dL,bS,bT,d,aH,dM,aI,dN,dO,aJ,dP,aK int64
var aL,dQ,gX,O,aM,bU,gY,dR,gZ,bV,Y,aN,bW,g0,bX,dS int64
var aO,dT,C,Z,bY,dU,dV,aa,dW,ab,ac,bZ,g1,dX,dY,g2 int64
var dZ,P,b0,g3,g4,d0,aP,g5,d1,d2,b1,Q,g6,b2,d3,d4 int64
var ad,d5,ae,b3,af,aQ,aR,aS,aT,ag,ah,ai,b4,d6,aj,aU int64
var d7,g7,g8,b5,g9,ha int64
_,_,_,_,_,_,_,_,_,_,_,_,_=eT,eV,fE,fG,fP,fR,gA,gB,gC,gD,gE,gO,gQ
d8=m.G0
b6=d8-224
m.G0=b6
b7= *_i32(a,uint32(l0)+12)
ak= *_i32(a,uint32(l1)+32)
aV= *_i32(a,uint32(ak)+12)
d9= *_i32(a,uint32(aV)+40)
if d9!=0{goto H
}
eb= *_i32(a,uint32(aV)+36)
gW= *_i64(a,uint32(eb))
dL=gW
I:ec= *_i32(a,uint32(ak)+8)
ca=l0
al=l1
aZ=ec
bS=dL
D=b7
am=b6
ed=ak+12
ee=ak
J:if 0<aZ{goto K
}
cv=ca
T=al
bU=bS
bd=am
L: *_i64(a,uint32(T)+24)=bU
be= *_i32(a,uint32(T)+32)
eC= *_i32(a,uint32(cv)+4)
eD= *_i32(a,uint32(eC)+68)
if eD!=0{goto M
}
F=T
c=bd
r=0
l=be
bf=be+12
N:eE= *_i32(a,uint32(l)+8)
if eE<=r{goto O
}
b= *_i32(a,uint32(bf+r<<2))
U= *_i32(a,uint32(b)+16)
if U<=1{goto P
}
*_i64(a,uint32(c)+24)=0
*_i32(a,uint32(b)+8)=0
cw=int32(*_u8(a,uint32(b)+21))
if uint32(U)<5{bg=cw
bh=U
k=c+32
goto l
}
eJ=Fn22857(m)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if eJ!=0{goto m
}
cx=Fn22859(m,base.I64_extend_i32_u(U*24))
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
if cx==0{goto m
}
eM= *_i32(a,uint32(b)+16)
bg=cw
bh=eM
k=cx
l:cy=bh*24
if cy!=0{goto Q
}
R:cz= *_i32(a,uint32(b)+16)
if 0<cz{goto S
}
cL=cz
T:h=b+4
bm=cL
n:gZ= *_i64(a,uint32(k)+16)
aq=bm
bV=gZ
U:if 0<aq{goto V
}
cP=aq
C=bV
W:if C&2147483647!=0{goto X
}
cQ=0
Y:if cQ==0{goto Z
}
bs=cP
aa:if bs<=0{bm=bs
goto n
}
t=k
c1=0
ab:ft= *_i32(a,uint32(t))
fu= *_i32(a,uint32(t+4))
fv=Fn24092(m,ft,fu,t+8,t+16)
a=m.M
if fv!=0{goto ac
}
fx=int32(*_u8(a,uint32(t+13)))
if fx!=0{goto c
}
c2=c1+1
c3= *_i32(a,uint32(b)+16)
if c2<c3{t=t+24
c1=c2
goto ab
}
bm=c3
goto n
H:aW=aV+20
aX=0
aF=0
ad:b8= *_i32(a,uint32(aW)+16)
ea=int32(*_u8(a,uint32(b8)+16))
if ea!=0{aY=aX
aG=aF
goto o
}
dK= *_i64(a,uint32(b8))
if aX!=0{goto ae
}
af:aY=1
aG=dK
o:b9= *_i32(a,uint32(aW)+20)
if b9!=0{aW=b9
aX=aY
aF=aG
goto ad
}
dL=aG
goto I
ae:if b7==base.B2i32(dK<aF){aY=1
aG=aF
goto o
}
goto af
i:m.G0=bR+224
return bQ
b: *_i32(a,uint32(z)+8)=base.B2i32(A|v==0)
bQ=v
bR=B
goto i
M:dH=0
bN= *_i32(a,uint32(be)+12)
*_i32(a,uint32(bN)+8)=dH
bO=bN+20
aE=dH
ag:bP= *_i32(a,uint32(bO)+16)
gU=int32(*_u8(a,uint32(bP)+16))
if gU!=0{X=aE
goto j
}
ha= *_i64(a,uint32(bP))
if ha!=bU{X=aE
goto j
}
gV= *_i32(a,uint32(bP)+12)
if gV<=0{X=aE
goto j
}
dI=1
*_i32(a,uint32(bN)+8)=dI
X=dI
j:dJ= *_i32(a,uint32(bO)+20)
if dJ!=0{bO=dJ
aE=X
goto ag
}
z=T
A=X
v=0
B=bd
goto b
d:ax=0
f3= *_i32(a,uint32(l)+8)
if p!=f3{z=n
A=ax
v=o
B=f
goto b
}
if p==1{goto ah
}
if 5<=p{goto ai
}
base.MemoryFill(m,f+32,int32(0),int32(192))
if o!=0{z=n
A=ax
v=o
B=f
goto b
}
e=f+32
by=p
p:if 0<by{goto aj
}
q:ge= *_i32(a,uint32(l)+8)
g2= *_i64(a,uint32(e)+16)
bB=ge
dZ=g2
ak:if bB<=0{goto r
}
di=bB
dj=1
aA=0
P=dZ
al:u=e+aA*48
b0= *_i64(a,uint32(u)+16)
gf= *_i32(a,uint32(bf+aA<<2))
g3=int64(*_i32(a,uint32(gf)+16))
g4=int64(*_i32(a,uint32(l)))
d0=P-(g3+g4)
if base.B2i32(b0<=P)&base.B2i32(d0<=b0)==0{goto am
}
J=di
bC=dj
b1=P
an:dl=aA+1
if dl<J{di=J
dj=bC
aA=dl
P=b1
goto al
}
if bC==0{bB=J
dZ=b1
goto ak
}
if J<=0{goto r
}
x=e+32
dm=J
dn=0
ao:Q= *_i64(a,uint32(x-16))
i= *_i32(a,uint32(x+8))
gk= *_i32(a,uint32(i)+4)
if gk!=0{goto ap
}
aq:b2= *_i64(a,uint32(x))
if b2<=Q{goto ar
}
as:gz= *_i32(a,uint32(l)+8)
y=gz
at:dt=dn+1
if dt<y{x=x+48
dm=y
dn=dt
goto ao
}
b3= *_i64(a,uint32(e)+24)
if y<=0{goto au
}
du=y&3
dv=0
if uint32(y)<4{goto av
}
K=dv
dw=0
L=e+168
af=b3
aw:aQ= *_i64(a,uint32(L))
aR= *_i64(a,uint32(L-48))
aS= *_i64(a,uint32(L-96))
aT= *_i64(a,uint32(L-144))
gA=base.B2i32(aT<af)
if aT<af{goto ax
}
ag=af
ay:gB=base.B2i32(aS<ag)
if aS<ag{goto az
}
ah=ag
aA:gC=base.B2i32(aR<ah)
if aR<ah{goto aB
}
ai=ah
aC:gD=base.B2i32(aQ<ai)
if aQ<ai{goto aD
}
b4=ai
aE:if aT<af{goto aF
}
dx=dw
aG:if aS<ag{goto aH
}
dy=dx
aI:if aR<ah{goto aJ
}
dz=dy
aK:if aQ<ai{goto aL
}
aD=dz
aM:bG=K+4
if bG!=y&2147483644{K=bG
dw=aD
L=L+192
af=b4
goto aw
}
if du==0{bL=aD
goto aN
}
bH=bG
dA=aD
d6=b4
aO:bI=bH
dB=dA
bJ=e+24+bH*48
aj=d6
dC=du
aP:aU= *_i64(a,uint32(bJ))
gE=base.B2i32(aU<aj)
if aU<aj{goto aQ
}
d7=aj
aR:if aU<aj{goto aS
}
bK=dB
aT:dD=1
dE=dC-dD
if dE!=0{bI=bI+dD
dB=bK
bJ=bJ+48
aj=d7
dC=dE
goto aP
}
bL=bK
aN:g7= *_i64(a,uint32(e+bL*48)+24)
bM=bL
b5=g7
s:N=e+bM*48
*_i64(a,uint32(N)+16)=b5
gF= *_i32(a,uint32(N))
gG= *_i32(a,uint32(N)+4)
dF=N+24
gH=Fn24092(m,gF,gG,N+8,dF)
a=m.M
if gH!=0{goto aU
}
aV:g9= *_i64(a,uint32(N)+16)
if g9!=4611686018427387904{goto q
}
aW:gI= *_i32(a,uint32(e)+40)
gJ= *_i32(a,uint32(gI)+4)
if f+32!=e{goto aX
}
aY:dG=0
z=n
A=base.B2i32(dG<gJ)
v=dG
B=f
goto b
t:n=F
o=7
f=c
p=r+1
goto d
m:n=F
o=7
f=c
p=r
goto d
u: *_i32(a,uint32(al)+4)=1
bQ=cs
bR=am
goto i
K:cb=aZ
bT=bS
a0=1
a1=0
aZ:a2= *_i32(a,uint32(ed+a1<<2))
ef= *_i32(a,uint32(a2)+16)
if 0<ef{goto a0
}
ao=cb
aM=bT
bc=a0
a1:cu=a1+1
if cu<ao{cb=ao
bT=aM
a0=bc
a1=cu
goto aZ
}
if bc==0{aZ=ao
bS=aM
goto J
}
cv=ca
T=al
bU=aM
bd=am
goto L
a0:d=bT
a3=a0
a4=0
a2:R=a2+20+a4*24
eg= *_i32(a,uint32(R)+20)
if eg!=0{goto a3
}
g= *_i32(a,uint32(R)+16)
aL= *_i64(a,uint32(g))
if aL==d{O=d
E=a3
goto f
}
bb=0
if base.B2i32(D==bb)&base.B2i32(aL<d)!=0{goto v
}
if base.B2i32(D!=0)&base.B2i32(d<aL)!=0{goto v
}
O=aL
E=bb
f:ct=a4+1
eA= *_i32(a,uint32(a2)+16)
if ct<eA{d=O
a3=E
a4=ct
goto a2
}
eB= *_i32(a,uint32(ee)+8)
ao=eB
aM=O
bc=E
goto a1
a3:a5=R
a6=0
aH=0
a4:cc= *_i32(a,uint32(a5)+16)
eh=int32(*_u8(a,uint32(cc)+16))
if eh!=0{a7=a6
aI=aH
goto w
}
dM= *_i64(a,uint32(cc))
if a6!=0{goto a5
}
a6:a7=1
aI=dM
w:cd= *_i32(a,uint32(a5)+20)
if cd!=0{a5=cd
a6=a7
aH=aI
goto a4
}
if d==aI{O=d
E=a3
goto f
}
a8=R
a7:ce=0
j= *_i32(a,uint32(a8)+16)
ei=int32(*_u8(a,uint32(j)+16))
if ei!=0{S=ce
goto x
}
cf=0
dN= *_i64(a,uint32(j))
if base.B2i32(D==cf)&base.B2i32(dN<d)==cf{goto a8
}
a9:ej= *_i32(a,uint32(j)+52)
if ej==0{goto ba
}
ch= *_i32(a,uint32(j)+28)
y:Fn24078(m,ch,j,1,d)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em= *_i32(a,uint32(ch)+44)
if em!=0{goto g
}
en=int32(*_u8(a,uint32(j)+16))
if en!=0{goto g
}
ci= *_i32(a,uint32(j)+56)
eo= *_i32(a,uint32(j)+72)
ep=int32(*_u16(a,uint32(eo)+4))
dO= *_i64(a,uint32(j+ep*104)+168)
if base.B2i32(ci==0)&base.B2i32(d<=dO)!=0{goto g
}
if ci==0{goto y
}
if d<dO{goto y
}
g:cj= *_i32(a,uint32(j)+28)
eq= *_i32(a,uint32(cj)+44)
*_i32(a,uint32(cj)+44)=0
S=eq
x:if S==0{goto bb
}
bc:if S==0{goto bd
}
co=S
be: *_i64(a,uint32(al)+4)=1
bQ=co
bR=am
goto i
a5:if D==base.B2i32(dM<aH){a7=1
aI=aH
goto w
}
goto a6
a8:cg=0
if base.B2i32(D!=cg)&base.B2i32(d<dN)==cg{S=ce
goto x
}
goto a9
ba:Fn24077(m,j,d)
a=m.M
ek=m.ExcPending
if ek==0{goto g
}
a:return 0
bb:ck= *_i32(a,uint32(a8)+20)
if ck!=0{a8=ck
goto a7
}
goto bc
bd:a9=R
ba=0
aJ=0
bf:cl= *_i32(a,uint32(a9)+16)
er=int32(*_u8(a,uint32(cl)+16))
if er!=0{an=ba
aK=aJ
goto z
}
dP= *_i64(a,uint32(cl))
if ba!=0{goto bg
}
bh:an=1
aK=dP
z:cm= *_i32(a,uint32(a9)+20)
if cm!=0{a9=cm
ba=an
aJ=aK
goto bf
}
cn=0
if an!=0{O=aK
E=cn
goto f
}
co=cn
goto be
bg:if D==base.B2i32(dP<aJ){an=1
aK=aJ
goto z
}
goto bh
v:es= *_i32(a,uint32(g)+52)
if es==0{goto bi
}
cp= *_i32(a,uint32(g)+28)
A:Fn24078(m,cp,g,1,d)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(cp)+44)
if ev!=0{goto h
}
ew=int32(*_u8(a,uint32(g)+16))
if ew!=0{goto h
}
cq= *_i32(a,uint32(g)+56)
ex= *_i32(a,uint32(g)+72)
ey=int32(*_u16(a,uint32(ex)+4))
dQ= *_i64(a,uint32(g+ey*104)+168)
if base.B2i32(cq==0)&base.B2i32(d<=dQ)!=0{goto h
}
if cq==0{goto A
}
if d<dQ{goto A
}
h:cr= *_i32(a,uint32(g)+28)
cs= *_i32(a,uint32(cr)+44)
*_i32(a,uint32(cr)+44)=0
if cs!=0{goto u
}
ez=int32(*_u8(a,uint32(g)+16))
if ez!=0{goto u
}
gX= *_i64(a,uint32(g))
O=gX
E=bb
goto f
bi:Fn24077(m,g,d)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto h
bj:n=F
o=aw
f=c
p=db
goto d
O:n=F
o=0
f=c
p=r
goto d
k:db=r+1
if aw==0{r=db
goto N
}
goto bj
bk:av=0
*_i32(a,uint32(b)+8)=av
c7= *_i32(a,uint32(b)+36)
H= *_i32(a,uint32(c7)+12)
if H==av{aw=av
goto k
}
fV= *_i32(a,uint32(c7)+8)
bv= *_i32(a,uint32(b)+12)
if uint32(H)<=uint32(bv){goto bl
}
if bv!=0{goto bm
}
c8=64
bn:ac=base.I64_extend_i32_s(c8)
bo:if uint64(ac)<uint64(base.I64_extend_i32_u(H)){ac=ac<<1
goto bo
}
fX= *_i32(a,uint32(b)+4)
fY=Fn22857(m)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if fY!=0{goto t
}
bw=Fn22861(m,fX,ac)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if bw==0{goto t
}
*_i32(a,uint32(b)+4)=bw
*_u32(a,uint32(b)+12)=uint32(ac)
f1= *_i32(a,uint32(b)+8)
c9=bw
da=f1
bp:if H!=0{goto bq
}
br:f2= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=f2+H
aw=av
goto k
P:eF= *_i32(a,uint32(b)+40)
if eF!=0{goto B
}
eG= *_i32(a,uint32(l)+4)
if eG!=0{goto B
}
eH=int32(*_u8(a,uint32(b)+21))
if eH==0{goto bk
}
B: *_i64(a,uint32(c)+24)=0
*_i32(a,uint32(b)+8)=0
eI=int32(*_u8(a,uint32(b)+21))
bg=eI
bh=U
k=c+32
goto l
Q:base.MemoryFill(m,k,int32(0),cy)
goto R
e:fy= *_i32(a,uint32(b)+8)
c4= *_i32(a,uint32(b)+16)
if 0<c4{goto bs
}
bt:if c+32!=k{goto bu
}
bv:if 0<fy{aw=G
goto k
}
n=F
o=G
f=c
p=r
goto d
c:G=0
goto e
S:cA=0
ap=cA
cB=cA
bw:cC=0
*_i32(a,uint32(c)+20)=cC
*_i32(a,uint32(c)+16)=cC
bi=ap+b
eN= *_i32(a,uint32(bi+40))
if eN!=0{goto bx
}
cE= *_i32(a,uint32(bi+36))
e0= *_i32(a,uint32(cE)+8)
bk=e0
cF=cE+12
bl=0
by:s=ap+k
*_i32(a,uint32(s))=bk
cG= *_i32(a,uint32(cF))
cH=s+16
dR=0
*_i64(a,uint32(cH))=dR
cI=s+8
*_i64(a,uint32(cI))=dR
*_i32(a,uint32(s+4))=cG
e1=Fn24092(m,bk,cG,cI,cH)
a=m.M
if e1!=0{goto bz
}
*_u8(a,uint32(s+12))=uint8(bl)
e3=int32(*_u8(a,uint32(s+13)))
if e3!=0{goto c
}
cJ=cB+1
cK= *_i32(a,uint32(b)+16)
if cJ<cK{ap=ap+24
cB=cJ
goto bw
}
cL=cK
goto T
bx: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
cD=20
gY= *_i64(a,uint32(F)+24)
bj=Fn24006(m,bi+cD,gY,c,c+16,c+cD)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
V= *_i32(a,uint32(c)+16)
if bj==0{eZ= *_i32(a,uint32(c))
bk=V
cF=c+20
bl=base.B2i32(V==eZ)
goto by
}
if V==0{G=bj
goto e
}
eP= *(*int32)(unsafe.Add(a,_consts[101]))
if eP!=0{goto bA
}
bB:eX= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[eX].(func(*base.Module,int32))(m,V)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
G=bj
goto e
bA:eQ= *(*int32)(unsafe.Add(a,_consts[103]))
eR=m.T0[eQ].(func(*base.Module,int32)int32)(m,V)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT=28166848
eU= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=eU-eR
eV=28166884
eW= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=eW-1
goto bB
bz: *_u8(a,uint32(s+12))=uint8(bl)
e2=1
*_u8(a,uint32(s+13))=uint8(e2)
goto c
V:cM=1
cN=aq
Y=0
aN=bV
bC:bW=Y+aN
w=k+base.I32_wrap_i64(Y)*24
g0= *_i64(a,uint32(w)+16)
if bW!=g0{goto bD
}
bn=cM
W=cN
aO=aN
bE:dT=Y+1
if dT<base.I64_extend_i32_s(W){cM=bn
cN=W
Y=dT
aN=aO
goto bC
}
if bn==0{aq=W
bV=aO
goto U
}
cP=W
C=aO
goto W
bD:cO=w+16
bF:bX= *_i64(a,uint32(cO))
if bX<bW{goto bG
}
if bW<bX{goto bH
}
dS=aN
bI:e9= *_i32(a,uint32(b)+16)
bn=0
W=e9
aO=dS
goto bE
bG:e4= *_i32(a,uint32(w))
e5= *_i32(a,uint32(w)+4)
e6=Fn24092(m,e4,e5,w+8,cO)
a=m.M
if e6!=0{goto bJ
}
e8=int32(*_u8(a,uint32(w)+13))
if e8==0{goto bF
}
goto c
bJ:e7=1
*_u8(a,uint32(w)+13)=uint8(e7)
goto c
bH:dS=bX-Y
goto bI
X:cQ=bg&255
goto Y
Z:fa= *_i32(a,uint32(b)+8)
cR=fa+15
bo= *_i32(a,uint32(b)+12)
if uint32(bo)<uint32(cR){goto bK
}
bL:cV=c+24
bY= *_i64(a,uint32(cV))
if bY<=C{goto bM
}
bN:fs= *_i32(a,uint32(b)+16)
bs=fs
goto aa
bK:if bo!=0{goto bO
}
cS=64
bP:Z=base.I64_extend_i32_s(cS)
bQ:if uint64(Z)<uint64(base.I64_extend_i32_u(cR)){Z=Z<<1
goto bQ
}
fb= *_i32(a,uint32(h))
cT=7
fc=Fn22857(m)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc!=0{G=cT
goto e
}
cU=Fn22861(m,fb,Z)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if cU==0{G=cT
goto e
}
*_i32(a,uint32(b)+4)=cU
*_u32(a,uint32(b)+12)=uint32(Z)
goto bL
bO:cS=bo
goto bP
bM:dU=9223372032559808512
dV=C&dU
if dV==bY&dU{goto bR
}
bp=1
cW= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=cW+bp
fg= *_i32(a,uint32(h))
*_u8(a,uint32(cW+fg))=uint8(bp)
fh= *_i32(a,uint32(h))
fi= *_i32(a,uint32(h)+4)
ar=fh+fi
aa=C>>32
if uint64(aa)<=127{goto bS
}
if uint64(aa)<=16383{goto bT
}
fl=Fn23282(m,ar,aa)
a=m.M
bq=fl
C:fm= *_i32(a,uint32(h)+4)
cY=fm+bq
*_i32(a,uint32(h)+4)=cY
cZ=cY
dW=dV
bU:fn= *_i32(a,uint32(h))
as=fn+cZ
ab=C-dW+2
if uint64(ab)<=127{goto bV
}
if uint64(ab)<=16383{goto bW
}
fq=Fn23282(m,as,ab)
a=m.M
br=fq
D: *_i64(a,uint32(cV))=C
fr= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=fr+br
goto bN
bR:ff= *_i32(a,uint32(h)+4)
cZ=ff
dW=bY
goto bU
bS: *_u8(a,uint32(ar))=uint8(aa)
bq=bp
goto C
bT:cX=base.I32_wrap_i64(aa)
fj=cX&127
*_u8(a,uint32(ar)+1)=uint8(fj)
fk=int32(uint32(cX)>>7)|128
*_u8(a,uint32(ar))=uint8(fk)
bq=2
goto C
bV: *_u8(a,uint32(as))=uint8(ab)
br=1
goto D
bW:c0=base.I32_wrap_i64(ab)
fo=c0&127
*_u8(a,uint32(as)+1)=uint8(fo)
fp=int32(uint32(c0)>>7)|128
*_u8(a,uint32(as))=uint8(fp)
br=2
goto D
ac:fw=1
*_u8(a,uint32(t+13))=uint8(fw)
goto c
bs:at=k
c5=0
bt=c4
bX:fz=int32(*_u8(a,uint32(at+12)))
if fz==0{au=bt
goto E
}
bu= *_i32(a,uint32(at))
if bu==0{au=bt
goto E
}
fA= *(*int32)(unsafe.Add(a,_consts[101]))
if fA!=0{goto bY
}
bZ:fI= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[fI].(func(*base.Module,int32))(m,bu)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
fK= *_i32(a,uint32(b)+16)
au=fK
E:c6=c5+1
if c6<au{at=at+24
c5=c6
bt=au
goto bX
}
goto bt
bY:fB= *(*int32)(unsafe.Add(a,_consts[103]))
fC=m.T0[fB].(func(*base.Module,int32)int32)(m,bu)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
fE=28166848
fF= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=fF-fC
fG=28166884
fH= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=fH-1
goto bZ
bu:fL= *(*int32)(unsafe.Add(a,_consts[101]))
if fL!=0{goto b0
}
b1:fT= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[fT].(func(*base.Module,int32))(m,k)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto bv
b0:fM= *(*int32)(unsafe.Add(a,_consts[103]))
fN=m.T0[fM].(func(*base.Module,int32)int32)(m,k)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP=28166848
fQ= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=fQ-fN
fR=28166884
fS= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=fS-1
goto b1
bl:fW= *_i32(a,uint32(b)+4)
c9=fW
da=0
goto bp
bm:c8=bv
goto bn
bq:base.MemoryCopy(m,c9+da,fV,H)
goto br
ah:z=n
A=1
v=o
B=f
goto b
ai:if o!=0{z=n
A=ax
v=o
B=f
goto b
}
ay=p*48
f4=Fn22857(m)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if f4==0{goto b2
}
b3:if ay!=0{z=n
A=ax
v=7
B=f
goto b
}
f7= *_i32(a,uint32(l)+8)
e=0
by=f7
goto p
b4:if ay!=0{goto b5
}
b6:f8= *_i32(a,uint32(l)+8)
e=bx
by=f8
goto p
b2:bx=Fn22859(m,base.I64_extend_i32_u(ay))
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
if bx!=0{goto b4
}
goto b3
b5:base.MemoryFill(m,bx,int32(0),ay)
goto b6
aj:q=e
bz=bf
dc=0
b7:az= *_i32(a,uint32(bz))
dd= *_i32(a,uint32(az)+4)
de= *_i32(a,uint32(az)+8)
I=q+24
bZ=0
*_i64(a,uint32(I))=bZ
df=q+16
*_i64(a,uint32(df))=bZ
bA=q+8
*_i64(a,uint32(bA))=bZ
dg=q+4
*_i32(a,uint32(dg))=de
*_i32(a,uint32(q))=dd
f9=Fn24092(m,dd,de,bA,I)
a=m.M
if f9==0{goto b8
}
dX=4611686018427387904
*_i64(a,uint32(I))=dX
dY=dX
b9: *_i64(a,uint32(df))=dY
ga= *_i32(a,uint32(q))
gb= *_i32(a,uint32(dg))
gc=Fn24092(m,ga,gb,bA,I)
a=m.M
if gc!=0{goto ca
}
cb: *_i32(a,uint32(az)+8)=0
*_i32(a,uint32(q+40))=az+4
dh=dc+1
gd= *_i32(a,uint32(l)+8)
if dh<gd{q=q+48
bz=bz+4
dc=dh
goto b7
}
goto q
b8:g1= *_i64(a,uint32(I))
dY=g1
goto b9
ca: *_i64(a,uint32(I))=4611686018427387904
goto cb
r:g8= *_i64(a,uint32(e)+24)
bM=0
b5=g8
goto s
am:dk=u+24
aP=b0
cc:if aP<d0{goto cd
}
if P<aP{goto ce
}
d2=P
cf:gj= *_i32(a,uint32(l)+8)
J=gj
bC=0
b1=d2
goto an
cd:g5= *_i64(a,uint32(u)+24)
*_i64(a,uint32(u)+16)=g5
gg= *_i32(a,uint32(u))
gh= *_i32(a,uint32(u)+4)
gi=Fn24092(m,gg,gh,u+8,dk)
a=m.M
if gi!=0{goto cg
}
ch:d1= *_i64(a,uint32(u)+16)
if d1!=4611686018427387904{aP=d1
goto cc
}
goto aW
cg: *_i64(a,uint32(dk))=4611686018427387904
goto ch
ce:d2=aP
goto cf
ap:g6= *_i64(a,uint32(x))
if Q==g6{y=dm
goto at
}
goto aq
ar:d3=9223372032559808512
d4=Q&d3
if d4==b2&d3{goto ci
}
bD=1
do= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=do+bD
gm= *_i32(a,uint32(i))
*_u8(a,uint32(do+gm))=uint8(bD)
gn= *_i32(a,uint32(i))
gp= *_i32(a,uint32(i)+4)
aB=gn+gp
ad=Q>>32
if uint64(ad)<=127{goto cj
}
if uint64(ad)<=16383{goto ck
}
gs=Fn23282(m,aB,ad)
a=m.M
bE=gs
F:gt= *_i32(a,uint32(i)+4)
dq=gt+bE
*_i32(a,uint32(i)+4)=dq
dr=dq
d5=d4
cl:gu= *_i32(a,uint32(i))
aC=gu+dr
ae=Q-d5+2
if uint64(ae)<=127{goto cm
}
if uint64(ae)<=16383{goto cn
}
gx=Fn23282(m,aC,ae)
a=m.M
bF=gx
G: *_i64(a,uint32(x))=Q
gy= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=gy+bF
goto as
ci:gl= *_i32(a,uint32(i)+4)
dr=gl
d5=b2
goto cl
cj: *_u8(a,uint32(aB))=uint8(ad)
bE=bD
goto F
ck:dp=base.I32_wrap_i64(ad)
gq=dp&127
*_u8(a,uint32(aB)+1)=uint8(gq)
gr=int32(uint32(dp)>>7)|128
*_u8(a,uint32(aB))=uint8(gr)
bE=2
goto F
cm: *_u8(a,uint32(aC))=uint8(ae)
bF=1
goto G
cn:ds=base.I32_wrap_i64(ae)
gv=ds&127
*_u8(a,uint32(aC)+1)=uint8(gv)
gw=int32(uint32(ds)>>7)|128
*_u8(a,uint32(aC))=uint8(gw)
bF=2
goto G
au:bM=0
b5=b3
goto s
av:bH=dv
dA=0
d6=b3
goto aO
ax:ag=aT
goto ay
az:ah=aS
goto aA
aB:ai=aR
goto aC
aD:b4=aQ
goto aE
aF:dx=K
goto aG
aH:dy=K+1
goto aI
aJ:dz=K+2
goto aK
aL:aD=K+3
goto aM
aQ:d7=aU
goto aR
aS:bK=bI
goto aT
aU: *_i64(a,uint32(dF))=4611686018427387904
goto aV
aX:gK= *(*int32)(unsafe.Add(a,_consts[101]))
if gK!=0{goto co
}
cp:gS= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[gS].(func(*base.Module,int32))(m,e)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
goto aY
co:gL= *(*int32)(unsafe.Add(a,_consts[103]))
gM=m.T0[gL].(func(*base.Module,int32)int32)(m,e)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO=28166848
gP= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=gP-gM
gQ=28166884
gR= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=gR-1
goto cp
}
func Fn24266(m*base.Module,l0 int32)int32{a:=m.M
var c7,c8,c9,c,da,db,dc,dd,q,de,df,aa,dg,dh,di,dj int32
var dk,dl,dm,dn,do,dp,r,ab,aO,dq,dr,ds,dt,du,dv,dw int32
var f,ac,dx,aP,dy,ad,dz,dA,dB,dC,dD,aQ,aR,dE,aS,dF int32
var aT,dG,aU,aV,dH,g,ae,dI,aW,dJ,af,dK,dL,dM,dN,dO int32
var d,dP,aX,dQ,aY,dR,t,dS,dT,aZ,a0,a1,dU,dV,a2,dW int32
var dX,dY,a3,a4,dZ,a5,a6,a7,a8,d0,d1,d2,d3,d4,a9,ba int32
var bb,d5,ag,d6,G,bc,bd,be,d7,d8,d9,ea,eb,ec,bf,ed int32
var bg,bh,bi,ah,bj,ee,bk,ef,bl,eg,bm,eh,ei,ej,ai,bn int32
var ek,bo,el,em,bp,en,bq,br,eo,aj,ep,bs,eq,er,es,b int32
var H,u,et,bt,i,bu,ak,al,eu,ev,bv,I,ew,ex,ey,J int32
var ez,eA,am,bw,v,K,L,eB,bx,eC,by,eD,eE,N,an,bz int32
var bA,eF,w,eG,eH,bB,ao,eI,ap,eJ,bC,bD,eK,aq,ar,bE int32
var eL,O,bF,eM,eN,A,eO,s,as,bG,at,B,h,P,bH,bI int32
var bJ,j,au,bK,av,bL,bM,C,bN,Q,bO,aw,bP,bQ,ax,R int32
var bR,bS,bT,bU,bV,bW,eP,bX,k,bY,l,S,ay,n,o,az int32
var bZ,aA,b0,b1,D,b2,T,b3,aB,b4,b5,aC,U,b6,b7,b8 int32
var b9,ca,cb,eQ,cc,p,cd,eR,eS,ce,eT,aD,eU,cf,cg,x int32
var ch,E,ci,eV,eW,aE,eX,aF,cj,V,ck,eY,eZ,cl,e0,cm int32
var e1,cn,e2,e3,y,e4,aG,co,e5,W,e6,e7,e8,cp,cq,e9 int32
var cr,cs,ct,aH,cu,cv,fa,aI,fb,fc,fd,fe,ff,fg,fh,fi int32
var fj,fk,fl,aJ,cw,cx,aK,fm,fn,fo,fp,fq,fr,fs,ft,fu int32
var fv,cy,cz,fw,fx,fy,cA,cB,fz,cC,cD,cE,fA,fB,fC,fD int32
var fE,cF,cG,fF,cH,fG,cI,cJ,fH,cK,fI,cL,fJ,fK,cM,fL int32
var cN,fM,F,cO,cP,cQ,X,z,cR,cS,fN,fO,fP,fQ,aL,aM int32
var cT,cU,aN,cV,cW,fR,cX,cY,cZ,fS,e int32
var Y,fT,fU,c0,fV,c1,Z,fW,fX,c2,fY,fZ,f0,c3,f1,f2 int64
var f3,c4,f4,f5,c5,f6,f7,f8,f9,ga,c6,gb int64
_,_,_,_,_,_,_,_=dk,dm,et,eS,ff,fh,fq,fs
c7=m.G0
c8=m.G4
if c7-c8<65536{goto q
}
c9=m.G0
c=c9-80
m.G0=c
da= *_i32(a,uint32(l0))
db= *_i32(a,uint32(da)+12)
dc= *_i32(a,uint32(db)+16)
dd= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(dc+dd<<4)+4)
de= *_i32(a,uint32(q)+4)
df= *_i32(a,uint32(de))
aa= *_i32(a,uint32(l0)+1308)
if aa!=0{goto r
}
s: *_i32(a,uint32(l0)+1308)=0
r=l0+1316
ab=l0+16
g:aO= *_i32(a,uint32(l0)+1296)
if aO<0{goto t
}
d=ab+aO*40
dP=int32(*_u8(a,uint32(l0)+9))
if dP==0{goto u
}
v:aX= *_i32(a,uint32(d)+8)
dQ= *_i32(a,uint32(d)+20)
if aX<dQ{goto w
}
bh= *_i32(a,uint32(d)+32)
if bh==0{goto j
}
bi=bh
x:ah= *_i32(a,uint32(d)+8)
bj= *_i32(a,uint32(d)+20)
if ah<=bj{goto y
}
j:Fn24268(m,d)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
bk= *_i32(a,uint32(l0)+1296)
*_i32(a,uint32(l0)+1296)=bk-1
ef=int32(*_u8(a,uint32(l0)+9))
if ef==0{goto g
}
if 0<bk{goto g
}
e=0
b:m.G0=c+80
return e
q:base.Wasm_trap_unreachable()
for{}
r:dg= *(*int32)(unsafe.Add(a,_consts[101]))
if dg!=0{goto z
}
A:do= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[do].(func(*base.Module,int32))(m,aa)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto s
z:dh= *(*int32)(unsafe.Add(a,_consts[103]))
di=m.T0[dh].(func(*base.Module,int32)int32)(m,aa)
a=m.M
dj=m.ExcPending
if dj==0{dk=28166848
dl= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=dl-di
dm=28166884
dn= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=dn-1
goto A
}
a:return 0
k:if aj!=0{e=aj
goto b
}
ep= *_i32(a,uint32(l0)+1296)
bs=0
eq= *_i32(a,uint32(l0)+4)
er=Fn22923(m,eq,bs)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(l0)+1304)=er
b=ab+ep*40
H= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+1300)=H
u= *_i32(a,uint32(b)+4)
et=base.B2i32(H==1)
if H==1{goto B
}
bt=0
C:i=u+bt
bu=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(b)+16)=uint8(bu)
switch bu-2{case 0,3:goto D
default:case 8,11:ak=8
al=bs
goto l
}
e:cr=0
*_u8(a,uint32(b)+16)=uint8(cr)
cs= *_i32(a,uint32(b)+28)
if cs==cr{goto m
}
ct= *_i32(a,uint32(b)+20)
if 0<ct{goto E
}
aK=cs
F:fm= *(*int32)(unsafe.Add(a,_consts[101]))
if fm!=0{goto G
}
H:fu= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[fu].(func(*base.Module,int32))(m,aK)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
m:cy=0
*_i32(a,uint32(b)+28)=cy
*_i32(a,uint32(b)+20)=cy
h:cz= *_i32(a,uint32(l0))
fw= *_i32(a,uint32(cz)+12)
fx= *_i32(a,uint32(fw)+16)
fy= *_i32(a,uint32(cz)+16)
cA= *_i32(a,uint32(fx+fy<<4)+4)
cB= *_i32(a,uint32(cA)+4)
fz= *_i32(a,uint32(cB))
cC= *_i32(a,uint32(l0)+1300)
*_i64(a,uint32(c)+64)=base.I64_extend_i32_u(cC)
cD= *_i32(a,uint32(fz)+64)
cE= *_i32(a,uint32(cD))
if cE!=0{goto I
}
cF=cB
cG=cC
J:f4= *_i64(a,uint32(l0)+1352)
f5=int64(*_i32(a,uint32(cF)+36))
c5=f4+f5
*_i64(a,uint32(l0)+1352)=c5
*_i64(a,uint32(l0)+1344)=c5*base.I64_extend_i32_u(cG-1)
K:fF=int32(*_u8(a,uint32(b)+16))
cH=(fF-2)&255
if uint32(cH)<=11{goto L
}
cI=9034549
M: *_i32(a,uint32(l0)+1312)=cI
cJ= *_i32(a,uint32(b)+20)
fH= *_i32(a,uint32(l0)+1320)
*_i32(a,uint32(l0)+1320)=cJ+fH
f9= *_i64(a,uint32(l0)+1328)
ga=int64(*_i32(a,uint32(b)+24))
*_i64(a,uint32(l0)+1328)=f9+ga
cK= *_i32(a,uint32(b)+36)
fI= *_i32(a,uint32(l0)+1324)
if fI<cK{goto N
}
O:cL=0
fJ=int32(*_u8(a,uint32(l0)+9))
if fJ==cL{goto P
}
F=cJ
cO=cL
Q:if F<=0{goto R
}
cP=F&3
cQ= *_i32(a,uint32(b)+28)
X=0
if 4<=uint32(F){goto S
}
cT=X
cU=X
T:aN=cQ+cU*24
cV=cT
cW=cP
U:fR= *_i32(a,uint32(aN))
cX=fR+cV
cY=cW-1
if cY!=0{aN=aN+24
cV=cX
cW=cY
goto U
}
cZ=cX
V:c6=base.I64_extend_i32_s(cZ)
W:gb= *_i64(a,uint32(l0)+1336)
*_i64(a,uint32(l0)+1336)=c6+gb
fS=int32(*_u8(a,uint32(l0)+9))
if fS!=0{goto g
}
e=cO
goto b
t:Y=0
*_i64(a,uint32(r))=Y
*_i64(a,uint32(l0)+1352)=Y
*_i64(a,uint32(r)+8)=Y
*_i64(a,uint32(r)+16)=Y
*_i32(a,uint32(r)+24)=0
dq= *_i32(a,uint32(l0)+4)
dr=Fn22901(m,dq)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr==100{goto X
}
dH=1
*_u8(a,uint32(l0)+8)=uint8(dH)
g= *_i32(a,uint32(l0)+4)
if g==0{goto Y
}
ae= *_i32(a,uint32(g))
fV= *_i64(a,uint32(g)+136)
if 0<fV{goto Z
}
aa:aW=Fn22911(m,g)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
af=0
*_i32(a,uint32(g)+36)=af
dK=1
*_u8(a,uint32(g)+151)=uint8(dK)
c1=0
*_i64(a,uint32(g)+40)=c1
dL=65282
*_u16(a,uint32(g)+148)=uint16(dL)
*_i64(a,uint32(g)+28)= -4294967295
*_i64(a,uint32(g)+64)=c1
*_i32(a,uint32(g)+48)=af
if aW==af{goto ab
}
ac:dN=Fn22912(m,ae,aW)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
e=dN
goto b
X:dt= *_i32(a,uint32(l0)+4)
fT=Fn22902(m,dt,1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv= *_i32(a,uint32(df)+28)
if dv==0{goto ad
}
aQ=base.I32_wrap_i64(fT)
aR=Fn24267(m,q,aQ,ab)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
aS=0
*_i32(a,uint32(l0)+24)=aS
*_i32(a,uint32(l0)+16)=aQ
dF=int32(*_u8(a,uint32(l0)+9))
if dF==aS{goto ae
}
aV=aR
af: *_i32(a,uint32(l0)+1316)=1
*_i32(a,uint32(l0)+1296)=0
aj=aV
goto k
ad:dw=1
*_u8(a,uint32(l0)+8)=uint8(dw)
f= *_i32(a,uint32(l0)+4)
if f==0{goto ag
}
ac= *_i32(a,uint32(f))
fU= *_i64(a,uint32(f)+136)
if 0<fU{goto ah
}
ai:aP=Fn22911(m,f)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
ad=0
*_i32(a,uint32(f)+36)=ad
dz=1
*_u8(a,uint32(f)+151)=uint8(dz)
c0=0
*_i64(a,uint32(f)+40)=c0
dA=65282
*_u16(a,uint32(f)+148)=uint16(dA)
*_i64(a,uint32(f)+28)= -4294967295
*_i64(a,uint32(f)+64)=c0
*_i32(a,uint32(f)+48)=ad
if aP==ad{goto aj
}
ak:dC=Fn22912(m,ac,aP)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
e=dC
goto b
ag:e=0
goto b
ah:Fn22910(m,ac,f)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto ai
aj:dB=int32(*_u8(a,uint32(ac)+87))
if dB==0{e=0
goto b
}
goto ak
ae:aT=Fn22877(m,9440401,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*_i32(a,uint32(l0)+28)=aT
if aT!=0{goto al
}
aU=7
am:aV=aU
goto af
al:aU=aR
goto am
Y:e=0
goto b
Z:Fn22910(m,ae,g)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto aa
ab:dM=int32(*_u8(a,uint32(ae)+87))
if dM==0{e=0
goto b
}
goto ac
u:Z=0
*_i64(a,uint32(r))=Z
*_i64(a,uint32(l0)+1352)=Z
*_i64(a,uint32(r)+8)=Z
*_i64(a,uint32(r)+16)=Z
*_i32(a,uint32(r)+24)=0
goto v
y:bl= *_i32(a,uint32(l0)+1296)
*_i32(a,uint32(l0)+1296)=bl+1
if 31<=bl{goto an
}
if ah!=bj{goto ao
}
ai=bi
ap: *_i32(a,uint32(d)+40)=ai
bn=Fn24267(m,q,ai,d+40)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
bo=0
*_i32(a,uint32(d)+48)=bo
el= *_i32(a,uint32(l0)+1316)
*_i32(a,uint32(l0)+1316)=el+1
em=int32(*_u8(a,uint32(l0)+9))
if em==bo{goto aq
}
br=bn
ar:eo= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=eo+1
aj=br
goto k
w:aY=aX
as:dR= *_i32(a,uint32(d)+28)
t=dR+aY*24
dS= *_i32(a,uint32(t)+8)
dT= *_i32(a,uint32(t)+20)
aZ=dS
a0=dT
at:if a0<aZ{goto au
}
bb= *_i32(a,uint32(d)+32)
if bb!=0{bi=bb
goto x
}
d5= *_i32(a,uint32(d)+8)
ag=d5+1
*_i32(a,uint32(d)+8)=ag
d6= *_i32(a,uint32(d)+20)
if ag<d6{aY=ag
goto as
}
goto j
av:d8= *_i32(a,uint32(l0)+4)
d9=Fn22923(m,d8,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
*_i32(a,uint32(l0)+1304)=d9
*_i32(a,uint32(l0)+1312)=8435649
eb= *_i32(a,uint32(t)+12)
ec= *_i32(a,uint32(eb+G<<2))
*_i32(a,uint32(l0)+1300)=ec
f2= *_i64(a,uint32(d)+8)
*_i32(a,uint32(c)+24)=G
*_i64(a,uint32(c)+16)=base.I64_rotl(f2,int64(32))
bf=Fn22877(m,8432104,c+16)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(l0)+1308)=bf
if bf!=0{goto aw
}
bg=7
ax:e=bg
goto b
n:c3= *_i64(a,uint32(l0)+1336)
G= *_i32(a,uint32(t)+20)
bc= *_i32(a,uint32(t)+8)
if G<bc-1{goto ay
}
bd= *_i32(a,uint32(t)+16)
*_i64(a,uint32(l0)+1336)=c3+base.I64_extend_i32_s(bd)
f1= *_i64(a,uint32(l0)+1328)
*_i64(a,uint32(l0)+1328)=f1+base.I64_extend_i32_s(a5-bd-4)
az:be=G+1
*_i32(a,uint32(t)+20)=be
d7=int32(*_u8(a,uint32(l0)+9))
if d7!=0{aZ=bc
a0=be
goto at
}
goto av
aA:fY= *_i64(a,uint32(c)+64)
*_i64(a,uint32(l0)+1344)=fY
fZ= *_i64(a,uint32(l0)+1352)
f0= *_i64(a,uint32(c)+72)
*_i64(a,uint32(l0)+1352)=fZ+f0
goto n
au:a1= *_i32(a,uint32(q)+4)
dU= *_i32(a,uint32(q))
*_i32(a,uint32(a1)+4)=dU
dV= *_i32(a,uint32(l0)+1316)
*_i32(a,uint32(l0)+1316)=dV+1
a2= *_i32(a,uint32(l0))
dW= *_i32(a,uint32(a2)+12)
dX= *_i32(a,uint32(dW)+16)
dY= *_i32(a,uint32(a2)+16)
a3= *_i32(a,uint32(dX+dY<<4)+4)
a4= *_i32(a,uint32(a3)+4)
dZ= *_i32(a,uint32(a4))
a5= *_i32(a,uint32(a1)+40)
a6= *_i32(a,uint32(l0)+1300)
*_i64(a,uint32(c)+64)=base.I64_extend_i32_u(a6)
a7= *_i32(a,uint32(dZ)+64)
a8= *_i32(a,uint32(a7))
if a8!=0{goto aB
}
a9=a4
ba=a6
aC:fW= *_i64(a,uint32(l0)+1352)
fX=int64(*_i32(a,uint32(a9)+36))
c2=fW+fX
*_i64(a,uint32(l0)+1352)=c2
*_i64(a,uint32(l0)+1344)=c2*base.I64_extend_i32_u(ba-1)
goto n
aB:d0= *_i32(a,uint32(a8)+40)
d1=m.T0[d0].(func(*base.Module,int32,int32,int32)int32)(m,a7,230440,c- -64)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if d1==0{goto aA
}
d3= *_i32(a,uint32(l0)+1300)
d4= *_i32(a,uint32(a3)+4)
a9=d4
ba=d3
goto aC
ay: *_i64(a,uint32(l0)+1336)=c3+base.I64_extend_i32_s(a5-4)
goto az
aw:bg=0
goto ax
an:Fn24264(m,l0)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
*_i32(a,uint32(c)+40)=9116851
*_i32(a,uint32(c)+36)=232435
*_i32(a,uint32(c)+32)=8713303
bm=11
Fn22847(m,bm,9158234,c+32)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
e=bm
goto b
ao:ei= *_i32(a,uint32(d)+28)
ej= *_i32(a,uint32(ei+ah*24)+4)
ai=ej
goto ap
aq:f3= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+48)=base.I64_rotl(f3,int64(32))
bp=Fn22877(m,9436913,c+48)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(d)+52)=bp
if bp!=0{goto aD
}
bq=7
aE:br=bq
goto ar
aD:bq=bn
goto aE
B:bt=100
goto C
l:eu=int32(*_u8(a,uint32(i)+4))
ev=int32(*_u8(a,uint32(i)+3))
*_i32(a,uint32(b)+36)=0
bv=8
I=eu|ev<<(uint(bv)%32)
*_i32(a,uint32(b)+20)=I
ew=int32(*_u8(a,uint32(i)+7))
ex=int32(*_u8(a,uint32(i)+6))
ey=int32(*_u8(a,uint32(i)+5))
if H==1{goto aF
}
J=ak
aG:ez=int32(*_u8(a,uint32(i)+2))
eA=int32(*_u8(a,uint32(i)+1))
am= *_i32(a,uint32(q)+4)
bw= *_i32(a,uint32(am)+36)
v=ez|eA<<8
K=ew+(ex|ey<<(uint(bv)%32)-(J+I<<1))
o:if v!=0{goto aH
}
*_i32(a,uint32(b)+24)=K
if al!=0{goto aI
}
bA=0
aJ: *_i32(a,uint32(b)+32)=bA
if I==0{goto h
}
eF= *_i32(a,uint32(q))
*_i32(a,uint32(am)+4)=eF
w= *_i32(a,uint32(am)+40)
eG=Fn22857(m)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if eG!=0{goto aK
}
bB=24
ao=Fn22859(m,base.I64_extend_i32_u(I*bB+bB))
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
*_i32(a,uint32(b)+28)=ao
ap=7
if ao==0{e=ap
goto b
}
eJ= *_i32(a,uint32(b)+20)
bC=24
bD=eJ*bC+bC
if bD!=0{goto aL
}
aM:eK= *_i32(a,uint32(b)+20)
if eK<=0{goto h
}
aq=5
ar=w-4
bE=w-12
eL=base.I32_div_s(bE<<6,int32(255))
O=0
aN:bF=u+J+O<<1
eM=int32(*_u8(a,uint32(bF)))
eN=int32(*_u8(a,uint32(bF)+1))
A=eM<<8|eN
if uint32(A)<uint32(J){goto e
}
if bw<=A{goto e
}
eO= *_i32(a,uint32(b)+28)
s=eO+O*24
if al!=0{goto aO
}
at=A
aP:B=int32(*_u8(a,uint32(b)+16))
if B==5{goto f
}
h=at+u
P=int32(*_i8(a,uint32(h)))
if 0<=P{goto aQ
}
bH=int32(*_i8(a,uint32(h)+1))
bI=bH&255
if 0<=bH{goto aR
}
bJ=int32(*_i8(a,uint32(h)+2))
if 0<=bJ{goto aS
}
j=c- -64
au=int32(*_u8(a,uint32(h)))
bK=base.I32_extend8_s(au)
if 0<=bK{goto aT
}
av=int32(*_i8(a,uint32(h)+1))
if 0<=av{goto aU
}
bL=av&255
bM=int32(*_i8(a,uint32(h)+2))
C=(bM&127|au<<14)&2080895
if 0<=bM{goto aV
}
bN=int32(*_i8(a,uint32(h)+3))
Q=(bN&127|bL<<14)&2080895
if 0<=bN{goto aW
}
bO=int32(*_u8(a,uint32(h)+4))
aw=bO|C<<14
bP=base.I32_extend8_s(bO)
if 0<=bP{goto aX
}
bQ=int32(*_i8(a,uint32(h)+5))
ax=bQ&255|Q<<14
R=Q|C<<7
if 0<=bQ{goto aY
}
bR=int32(*_i8(a,uint32(h)+6))
bS=bR&255|aw<<14
if 0<=bR{goto aZ
}
bU=int32(*_i8(a,uint32(h)+7))
bV=bU&255|ax<<14
bW=bS&2080895
if 0<=bU{goto a0
}
eP=int32(*_u8(a,uint32(h)+8))
bX=15
*_i64(a,uint32(j))=base.I64_extend_i32_u(bV<<8&532709120|(eP|bW<<(uint(bX)%32)))|base.I64_extend_i32_u(int32(uint32(bP)>>3)&bX|R<<4)<<32
k=9
c:c4= *_i64(a,uint32(c)+64)
if 4294967296<=uint64(c4){goto a1
}
bY=base.I32_wrap_i64(c4)
a2:l=bY
S=k
i:ay=at+S
if B==13{goto a3
}
cd=ay
a4:eR= *_i32(a,uint32(b)+36)
if uint32(eR)<uint32(l){goto a5
}
a6:eS=base.B2i32(B==13)
if B==13{goto a7
}
ce=bE<<(uint(aq)%32)
a8:eT=base.I32_div_s(ce,int32(255))
aD=eT-23
eU=base.I32_rem_s(l-aD,ar)
cf=aD+eU
if B==13{goto a9
}
cg=eL-23
ba:if cg<cf{goto bb
}
x=cf
bc:if x<0{goto e
}
*_i32(a,uint32(s))=x
if uint32(l)<=uint32(x){goto f
}
ch=l-x
E=base.I32_div_u_s(w-aq+ch,ar)
if l<0{goto e
}
ci=x+cd
if w<ci+4{goto e
}
*_i32(a,uint32(s)+8)=E
*_i32(a,uint32(s)+16)=ch-(E-1)*ar
eV=Fn22857(m)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV!=0{goto bd
}
aE=Fn22859(m,base.I64_extend_i32_u(E<<2))
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
*_i32(a,uint32(s)+12)=aE
if aE==0{e=ap
goto b
}
aF= *_i32(a,uint32(ci+u))
cj=8
*_i32(a,uint32(aE))=int32(uint32((aF^base.I32_rotr(aF,int32(16)))&-16711936)>>(uint(cj)%32))^base.I32_rotr(aF,cj)
if E<2{goto f
}
V=4
ck=1
be:eY= *_i32(a,uint32(s)+12)
eZ= *_i32(a,uint32(eY+V-4))
cl=0
*_i32(a,uint32(c)+64)=cl
e0= *_i32(a,uint32(q)+4)
cm= *_i32(a,uint32(e0))
e1= *_i32(a,uint32(cm)+220)
cn=m.T0[e1].(func(*base.Module,int32,int32,int32,int32)int32)(m,cm,eZ,c- -64,cl)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if cn==0{goto bf
}
e=cn
goto b
D:ak=12
al=1
goto l
aF:J=ak+100
goto aG
aH:if bw<=v{goto e
}
L=v+u
eB=int32(*_u8(a,uint32(L)+2))
bx=8
eC=int32(*_u8(a,uint32(L)+3))
by=eB<<(uint(bx)%32)|eC+K
eD=int32(*_u8(a,uint32(L)+1))
eE=int32(*_u8(a,uint32(L)))
N=eD|eE<<(uint(bx)%32)
if uint32(v+4)<=uint32(N){v=N
K=by
goto o
}
if N==0{v=N
K=by
goto o
}
goto e
aI:an= *_i32(a,uint32(i)+8)
bz=8
bA=int32(uint32((an^base.I32_rotr(an,int32(16)))&-16711936)>>(uint(bz)%32))^base.I32_rotr(an,bz)
goto aJ
aK: *_i32(a,uint32(b)+28)=0
e=7
goto b
aL:base.MemoryFill(m,ao,int32(0),bD)
goto aM
aO:as= *_i32(a,uint32(A+u))
bG=8
*_i32(a,uint32(s)+4)=int32(uint32((as^base.I32_rotr(as,int32(16)))&-16711936)>>(uint(bG)%32))^base.I32_rotr(as,bG)
at=A+4
goto aP
f:cq=O+1
e9= *_i32(a,uint32(b)+20)
if cq<e9{O=cq
goto aN
}
goto h
aQ:l=P
S=1
goto i
aR:l=P&127<<7|bI
S=2
goto i
aS:l=bI<<7&16256|P&127<<14|bJ
S=3
goto i
aT: *_i64(a,uint32(j))=base.I64_extend_i32_u(au)
k=1
goto c
aU: *_i64(a,uint32(j))=base.I64_extend_i32_u(av)&255|base.I64_extend_i32_u(bK)&127<<7
k=2
goto c
aV: *_i64(a,uint32(j))=base.I64_extend_i32_u(C|bL<<7&16256)
k=3
goto c
aW: *_i64(a,uint32(j))=base.I64_extend_i32_u(Q|C<<7)
k=4
goto c
aX: *_i64(a,uint32(j))=base.I64_extend_i32_u(aw|Q<<7)|base.I64_extend_i32_u(int32(uint32(C)>>18))<<32
k=5
goto c
aY: *_i64(a,uint32(j))=base.I64_extend_i32_u(ax|aw<<7&266354560)|base.I64_extend_i32_u(int32(uint32(R)>>18))<<32
k=6
goto c
aZ:bT=7
*_i64(a,uint32(j))=base.I64_extend_i32_u(bS&-266354561|ax<<(uint(bT)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(R)>>11))<<32
k=bT
goto c
a0: *_i64(a,uint32(j))=base.I64_extend_i32_u(bV&-266354561|bW<<7)|base.I64_extend_i32_u(int32(uint32(R)>>4))<<32
k=8
goto c
a1:bY= -1
goto a2
a3:n=ay+u
o=c- -64
az=int32(*_u8(a,uint32(n)))
bZ=base.I32_extend8_s(az)
if 0<=bZ{goto bg
}
aA=int32(*_i8(a,uint32(n)+1))
if 0<=aA{goto bh
}
b0=aA&255
b1=int32(*_i8(a,uint32(n)+2))
D=(b1&127|az<<14)&2080895
if 0<=b1{goto bi
}
b2=int32(*_i8(a,uint32(n)+3))
T=(b2&127|b0<<14)&2080895
if 0<=b2{goto bj
}
b3=int32(*_u8(a,uint32(n)+4))
aB=b3|D<<14
b4=base.I32_extend8_s(b3)
if 0<=b4{goto bk
}
b5=int32(*_i8(a,uint32(n)+5))
aC=b5&255|T<<14
U=T|D<<7
if 0<=b5{goto bl
}
b6=int32(*_i8(a,uint32(n)+6))
b7=b6&255|aB<<14
if 0<=b6{goto bm
}
b9=int32(*_i8(a,uint32(n)+7))
ca=b9&255|aC<<14
cb=b7&2080895
if 0<=b9{goto bn
}
eQ=int32(*_u8(a,uint32(n)+8))
cc=15
*_i64(a,uint32(o))=base.I64_extend_i32_u(ca<<8&532709120|(eQ|cb<<(uint(cc)%32)))|base.I64_extend_i32_u(int32(uint32(b4)>>3)&cc|U<<4)<<32
p=9
d:cd=p+ay
goto a4
bg: *_i64(a,uint32(o))=base.I64_extend_i32_u(az)
p=1
goto d
bh: *_i64(a,uint32(o))=base.I64_extend_i32_u(aA)&255|base.I64_extend_i32_u(bZ)&127<<7
p=2
goto d
bi: *_i64(a,uint32(o))=base.I64_extend_i32_u(D|b0<<7&16256)
p=3
goto d
bj: *_i64(a,uint32(o))=base.I64_extend_i32_u(T|D<<7)
p=4
goto d
bk: *_i64(a,uint32(o))=base.I64_extend_i32_u(aB|T<<7)|base.I64_extend_i32_u(int32(uint32(D)>>18))<<32
p=5
goto d
bl: *_i64(a,uint32(o))=base.I64_extend_i32_u(aC|aB<<7&266354560)|base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
p=6
goto d
bm:b8=7
*_i64(a,uint32(o))=base.I64_extend_i32_u(b7&-266354561|aC<<(uint(b8)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(U)>>11))<<32
p=b8
goto d
bn: *_i64(a,uint32(o))=base.I64_extend_i32_u(ca&-266354561|cb<<7)|base.I64_extend_i32_u(int32(uint32(U)>>4))<<32
p=8
goto d
a5: *_i32(a,uint32(b)+36)=l
goto a6
a7:ce=w<<(uint(aq)%32)-384
goto a8
a9:cg=w-35
goto ba
bb:x=aD
goto bc
bd: *_i32(a,uint32(s)+12)=0
e=ap
goto b
p:cp=ck+1
if cp<E{V=V+4
ck=cp
goto be
}
goto f
bo:Fn22906(m,y)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
goto p
bf:e3= *_i32(a,uint32(s)+12)
y= *_i32(a,uint32(c)+64)
e4= *_i32(a,uint32(y)+4)
aG= *_i32(a,uint32(e4))
co=8
*_i32(a,uint32(e3+V))=int32(uint32((aG^base.I32_rotr(aG,int32(16)))&-16711936)>>(uint(co)%32))^base.I32_rotr(aG,co)
e5=int32(*_u8(a,uint32(y)+28))
if e5&32==0{goto bo
}
W= *_i32(a,uint32(y)+20)
e6= *_i32(a,uint32(W)+144)
*_i32(a,uint32(W)+144)=y
*_i32(a,uint32(y)+16)=e6
e7= *_i32(a,uint32(W)+128)
*_i32(a,uint32(W)+128)=e7-1
goto p
E:aH=12
cu=0
cv=ct
bp:fa= *_i32(a,uint32(b)+28)
aI= *_i32(a,uint32(fa+aH))
if aI!=0{goto bq
}
aJ=cv
br:cw=cu+1
if cw<aJ{aH=aH+24
cu=cw
cv=aJ
goto bp
}
cx= *_i32(a,uint32(b)+28)
if cx==0{goto m
}
aK=cx
goto F
bq:fb= *(*int32)(unsafe.Add(a,_consts[101]))
if fb!=0{goto bs
}
bt:fj= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[fj].(func(*base.Module,int32))(m,aI)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
fl= *_i32(a,uint32(b)+20)
aJ=fl
goto br
bs:fc= *(*int32)(unsafe.Add(a,_consts[103]))
fd=m.T0[fc].(func(*base.Module,int32)int32)(m,aI)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
ff=28166848
fg= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=fg-fd
fh=28166884
fi= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=fi-1
goto bt
G:fn= *(*int32)(unsafe.Add(a,_consts[103]))
fo=m.T0[fn].(func(*base.Module,int32)int32)(m,aK)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq=28166848
fr= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=fr-fo
fs=28166884
ft= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=ft-1
goto H
bu:f6= *_i64(a,uint32(c)+64)
*_i64(a,uint32(l0)+1344)=f6
f7= *_i64(a,uint32(l0)+1352)
f8= *_i64(a,uint32(c)+72)
*_i64(a,uint32(l0)+1352)=f7+f8
goto K
I:fA= *_i32(a,uint32(cE)+40)
fB=m.T0[fA].(func(*base.Module,int32,int32,int32)int32)(m,cD,230440,c- -64)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if fB==0{goto bu
}
fD= *_i32(a,uint32(cA)+4)
fE= *_i32(a,uint32(l0)+1300)
cF=fD
cG=fE
goto J
L:fG= *_i32(a,uint32(cH<<2)+uint32(_consts[106]))
cI=fG
goto M
N: *_i32(a,uint32(l0)+1324)=cK
goto O
P:fK= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=fK
cM=Fn22877(m,8635152,c)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
*_i32(a,uint32(l0)+1308)=cM
if cM!=0{goto bv
}
cN=7
bw:fM= *_i32(a,uint32(b)+20)
F=fM
cO=cN
goto Q
bv:cN=0
goto bw
R:c6=0
goto W
S:z=cQ
cR=X
cS=X
bx:fN= *_i32(a,uint32(z+72))
fO= *_i32(a,uint32(z+48))
fP= *_i32(a,uint32(z+24))
fQ= *_i32(a,uint32(z))
aL=fN+(fO+(fP+(fQ+cR)))
aM=cS+4
if F&2147483644!=aM{z=z+96
cR=aL
cS=aM
goto bx
}
if cP==0{cZ=aL
goto V
}
cT=aL
cU=aM
goto T
}
func Fn24457(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cF,cG,cH,w,cI,cJ,aD,a4,cK,bv,cL,cM,cN,cO,bw,cP int32
var cQ,bx,cR,cS,by,cT,bz,cU,cV,cW,cX,p,cY,cZ,bA,c0 int32
var c1,ai,aj,aE,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd int32
var aq,de,d,b,k,c,e,f,h,r,s,A,B,df,dg,dh int32
var di,bB,dj,dk,dl,dm,dn,do,dp,dq,bC,dr,ds,bD,dt,du int32
var dv,dw,ad,dx,dy,dz,K,a5,bE,bF,bG,bH,bI,bJ,bK,dA int32
var aF,dB,ae,dC,a6,bL,dD,aG,dE,dF,dG,dH,bM,dI,bN,dJ int32
var aH,dK,dL,aI,bO,dM,a7,dN,a8,bP,dO,dP,dQ,bQ,dR,dS int32
var dT,dU,bR,dV,dW,dX,ar,dY,bS,dZ,d0,d1,d2,as,d3,a9 int32
var ba,bT,bU,d4,d5,bb,d6,bV,d7,d8,d9,ea,eb,bW,ec,ed int32
var ee,ef,eg,bX,eh,ei,ej,ek,el,em,bc,en,bY,eo,bZ,ep int32
var b0,b1,eq,er,b2,b3,es,et,eu,ev,ew,b4,ex,ey,bd,ez int32
var b5,b6,eA,eB,eC,b7,eD,eE,b8,be,aJ,b9,bf,eF,ca,cb int32
var cc,aK,cd,ce,aL,eG,eH,eI,eJ,cf,eK,eL,cg,ch,ci,cj int32
var eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,ck,eY,eZ,bg int32
var cl,e0,e1,e2,e3,e4,e5,e6,at,t,l,C,u,D,v,au int32
var E,F,av,aw,ax,ay,e7,cm,e8,e9,fa,fb,Z,x,ak,aa int32
var al,bh,am,an,ao,aM,aN,aO,bi,fc,fd,fe,cn,ff,fg,fh int32
var fi,y,j,L,q,N,af,ag,az,aP,aA,aB,fj,co,fk,fl int32
var fm,fn,fo,fp,fq,fr,fs,aQ,ft,aR,fu,fv,fw,fx,fy,fz int32
var bj,cp,fA,fB,fC,fD,cq,fE,fF,fG,fH,fI,fJ,fK,fL,fM int32
var fN,fO,fP,aS,aC,aT,aU,aV,bk,bl,aW,bm,bn,bo,fQ,z int32
var i,ab,aX,n,ap,cr,cs,fR,fS,fT,fU,fV,fW,fX,fY,fZ int32
var f0,f1,f2,f3,f4,ct,f5,f6,cu,cv,f7,cw,cx,f8,aY,f9 int32
var ga,aZ,a0,a1,a2,bp,a3,bq,br,bs,O,o,P,Q,R,S int32
var G,H,gb,gc,cy,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn int32
var gp,gq,I,g,T,J,ac,bt,gr,gs,gt,cz,cA,gu,cB,cC int32
var gv,gw,gx,gy,gz,gA,gB,gC,U,V,W,gD,X,Y int32
var cD,gE,bu,cE,ah int64
_,_=fp,gx
cF=m.G0
cG=m.G4
if cF-cG<65536{goto M
}
cH=m.G0
w=cH-80
m.G0=w
cI=int32(*_u8(a,uint32(l0)+17))
if cI&1!=0{goto N
}
aD= *_i32(a,uint32(l0)+8)
a4= *_i32(a,uint32(aD))
if l1==0{goto j
}
cK=int32(*_u8(a,uint32(l1)+1075))
if cK&64==0{goto j
}
bv= *_i32(a,uint32(l1)+2064)
if bv!=0{goto O
}
P:cM= *_i32(a,uint32(l0))
cN= *_i32(a,uint32(cM)+8)
if cN<=0{goto j
}
Fn24491(m,l1,l0,8519623,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
j:bw= *_i32(a,uint32(l0)+4)
cP= *_i32(a,uint32(bw))
cQ= *_i32(a,uint32(cP)+16)
bx=m.T0[cQ].(func(*base.Module,int32,int32,int32)int32)(m,bw,l1,l2)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if bx!=0{X=bx
Y=w
goto c
}
cS=int32(*_u8(a,uint32(l2)))
if cS!=1{goto Q
}
by=0
*_u8(a,uint32(l2))=uint8(by)
if a4==by{goto R
}
dd= *_i32(a,uint32(a4)+120)
switch dd-4{case 0:I=l0
g=l1
T=l2
J=w
ac=aD
goto d
case 1:U=l2
V=56
W=w
goto e
default:aq=a4
}
S:de= *_i32(a,uint32(l0)+12)
d=l0
b=l1
k=l2
c=aq
e=w
f=aq+4
h=aq+20
r=aD
s=aq+48
A=l1+120
B=de
T:df=Fn24802(m,b)
a=m.M
gE=Fn24396(m,b,df)
a=m.M
if gE<0{goto U
}
dh= *_i32(a,uint32(c)+120)
switch dh{case 0:goto V
case 1:goto W
case 2:goto r
case 3:y=d
j=b
L=k
q=c
N=e
af=f
ag=h
az=r
aP=s
aA=A
aB=B
goto s
default:aS=d
aC=b
aT=k
aU=c
aV=e
bk=f
bl=h
aW=r
bm=s
bn=A
bo=B
}
F:fQ= *_i32(a,uint32(aC)+260)
if fQ!=0{d=aS
b=aC
k=aT
c=aU
e=aV
f=bk
h=bl
r=aW
s=bm
A=bn
B=bo
goto T
}
z=aS
i=aC
ab=aT
aX=aU
n=aV
ap=aW
X:cr= *_i32(a,uint32(i)+2336)
cs=cr-200
fR= *_i32(a,uint32(z)+8)
fS=int32(*_u8(a,uint32(fR)+4))
if fS&1!=0{goto Y
}
if uint32(cs)<100{goto t
}
fY= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[fY].(func(*base.Module,int32))(m,0)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
*_i32(a,uint32(i)+260)=0
Fn24459(m,z,aX,5,i)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
f1= *_i32(a,uint32(i)+192)
*_i32(a,uint32(n)+32)=f1
Fn24486(m,i,9100320,n+32)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
U=ab
V=7
W=n
e:gD=0
*_u8(a,uint32(U))=uint8(gD)
X=V
Y=W
c:m.G0=Y+80
return X
M:base.Wasm_trap_unreachable()
for{}
N:cJ=1
*_u8(a,uint32(l2))=uint8(cJ)
X=0
Y=w
goto c
O:cL= *_i32(a,uint32(bv)+4)
if cL<=0{goto j
}
goto P
a:return 0
Q:X=0
Y=w
goto c
d:bt=0
gr= *_i32(a,uint32(g)+268)
gs= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[gs].(func(*base.Module,int32))(m,gr)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
cz=0
*_i32(a,uint32(g)+268)=cz
cA= *_i32(a,uint32(ac))
if cA==cz{goto Z
}
cB= *_i32(a,uint32(cA)+120)
cC=4
*_u8(a,uint32(T))=uint8(base.B2i32(cB==cC))
if cB!=cC{X=bt
Y=J
goto c
}
gv=int32(*_u8(a,uint32(I)+17))
gw=gv|1
*_u8(a,uint32(I)+17)=uint8(gw)
gx=Fn24966(m,g+120,g)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
Fn25014(m,g)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
ah=0
*_i64(a,uint32(g)+1128)=ah
*_i64(a,uint32(g)+1240)=ah
*_i64(a,uint32(g)+1136)=ah
*_i64(a,uint32(g)+1232)=ah
*_i32(a,uint32(g)+1560)=0
*_i64(a,uint32(g)+1584)=ah
*_i64(a,uint32(g)+1336)=ah
*_i64(a,uint32(g)+1592)=ah
gA=int32(*_u8(a,uint32(g)+1564))
gB=gA&249
*_u8(a,uint32(g)+1564)=uint8(gB)
Fn24456(m,I,g)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
X=bt
Y=J
goto c
R:cT= *_i32(a,uint32(l0)+12)
bz= *_i32(a,uint32(cT)+36)
cU=int32(*_u8(a,uint32(bz)+25))
if cU&64!=0{goto aa
}
cX= *(*int32)(unsafe.Add(a,_consts[108]))
p=m.T0[cX].(func(*base.Module,int32,int32)int32)(m,1,128)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if p==0{goto ab
}
if l1==0{goto u
}
cZ=int32(*_u8(a,uint32(l1)+1075))
if cZ&64==0{goto u
}
bA= *_i32(a,uint32(l1)+2064)
if bA!=0{goto ac
}
ad:Fn24489(m,l1,8670213,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
u:ai=p+4
*_i32(a,uint32(ai)+12)=16384
*_i32(a,uint32(ai)+8)=0
*_i64(a,uint32(ai))=0
aj=p+20
*_i32(a,uint32(aj)+12)=1048576
*_i32(a,uint32(aj)+8)=0
*_i64(a,uint32(aj))=0
aE=p+48
*_i64(a,uint32(aE)+8)=0
c2=0
*_u8(a,uint32(aE)+32)=uint8(c2)
Fn25391(m,p+64,4096)
a=m.M
c3=int32(*_u8(a,uint32(aE)+50))
c4=c3&252|3
*_u8(a,uint32(aE)+50)=uint8(c4)
c5= *_i32(a,uint32(ai)+4)
if c5!=0{goto ae
}
af: *_i32(a,uint32(ai)+4)=0
c8= *_i32(a,uint32(aj)+4)
if c8!=0{goto ag
}
ah: *_i32(a,uint32(aj)+4)=0
db=int32(*_u8(a,uint32(p)+124))
dc=db&241
*_u8(a,uint32(p)+124)=uint8(dc)
cD=0
*_i64(a,uint32(p)+112)=cD
*_i32(a,uint32(p)+108)=1
*_i32(a,uint32(p)+120)=0
*_i64(a,uint32(p)+36)=cD
*_i32(a,uint32(aD))=p
aq=p
goto S
aa:cV= *_i32(a,uint32(bz))
*_i32(a,uint32(w)+64)=cV
Fn24486(m,l1,9196766,w- -64)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
X=1
Y=w
goto c
ab:X=27
Y=w
goto c
ac:c0= *_i32(a,uint32(bA)+4)
if c0<=0{goto u
}
goto ad
ae:c6= *_i32(a,uint32(ai))
c7=0
*_u8(a,uint32(c6))=uint8(c7)
goto af
ag:c9= *_i32(a,uint32(aj))
da=0
*_u8(a,uint32(c9))=uint8(da)
goto ah
f:gb= *_i32(a,uint32(R)+120)
if gb==5{U=P
V=Q
W=S
goto e
}
if o==0{goto k
}
gc=int32(*_u8(a,uint32(o)+1075))
if gc&64==0{goto k
}
cy= *_i32(a,uint32(o)+2064)
if cy!=0{goto ai
}
aj:ge= *_i32(a,uint32(O))
gf= *_i32(a,uint32(ge)+8)
if gf<=0{goto k
}
Fn24491(m,o,O,9575067,0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
k: *_i32(a,uint32(R)+120)=5
gh= *_i32(a,uint32(G)+4)
if gh!=0{goto ak
}
al: *_i32(a,uint32(G)+4)=0
gk= *_i32(a,uint32(H)+4)
if gk!=0{goto am
}
an: *_i32(a,uint32(H)+4)=0
*_i32(a,uint32(o)+2332)=0
gn= *_i32(a,uint32(o)+268)
gp= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[gp].(func(*base.Module,int32))(m,gn)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
*_i32(a,uint32(o)+268)=0
U=P
V=Q
W=S
goto e
v:if a2==0{I=aZ
g=a0
T=a1
J=a3
ac=bs
goto d
}
O=aZ
o=a0
P=a1
Q=a2
R=bp
S=a3
G=bq
H=br
goto f
U:Fn24486(m,b,8453316,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
O=d
o=b
P=k
Q=28
R=c
S=e
G=f
H=h
goto f
s:if j==0{goto l
}
fj=int32(*_u8(a,uint32(j)+1075))
if fj&64==0{goto l
}
co= *_i32(a,uint32(j)+2064)
if co!=0{goto ao
}
ap:fl= *_i32(a,uint32(y))
fm= *_i32(a,uint32(fl)+8)
if fm<=0{goto l
}
Fn24491(m,j,y,8904486,0)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
l:fo= *_i32(a,uint32(j)+260)
if fo==0{z=y
i=j
ab=L
aX=q
n=N
ap=az
goto X
}
fp=Fn24966(m,aA,j)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
fr=int32(*_u8(a,uint32(q)+124))
if fr&2==0{goto aq
}
ar:aQ=81
ft=int32(*_u8(a,uint32(j)+1075))
if ft&64==0{U=L
V=aQ
W=N
goto e
}
aR= *_i32(a,uint32(j)+2064)
if aR!=0{goto as
}
at:fv= *_i32(a,uint32(y))
fw= *_i32(a,uint32(fv)+8)
if 0<fw{goto au
}
bj=aR
av:if bj==0{goto aw
}
cp=bj
ax:fA= *_i32(a,uint32(cp)+4)
if fA<=0{U=L
V=aQ
W=N
goto e
}
aw:Fn24489(m,j,8906349,0)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
U=L
V=aQ
W=N
goto e
w:bi=Fn24805(m,x)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if bh==0{aZ=Z
a0=x
a1=ak
a2=bi
bp=aa
a3=al
bq=am
br=an
bs=ao
goto v
}
if bi!=0{aZ=Z
a0=x
a1=ak
a2=bi
bp=aa
a3=al
bq=am
br=an
bs=ao
goto v
}
fd= *_i32(a,uint32(aa)+120)
if fd==3{y=Z
j=x
L=ak
q=aa
N=al
af=am
ag=an
az=ao
aP=aM
aA=aN
aB=aO
goto s
}
if x==0{goto m
}
fe=int32(*_u8(a,uint32(x)+1075))
if fe&64==0{goto m
}
cn= *_i32(a,uint32(x)+2064)
if cn!=0{goto ay
}
az:fg= *_i32(a,uint32(Z))
fh= *_i32(a,uint32(fg)+8)
if fh<=0{goto m
}
Fn24491(m,x,Z,9573281,0)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
m: *_i32(a,uint32(aa)+120)=3
y=Z
j=x
L=ak
q=aa
N=al
af=am
ag=an
az=ao
aP=aM
aA=aN
aB=aO
goto s
g:if l==0{goto G
}
if u==0{goto G
}
e7=int32(*_u8(a,uint32(l)+1075))
if e7&64==0{O=t
o=l
P=C
Q=u
R=D
S=v
G=E
H=F
goto f
}
cm= *_i32(a,uint32(l)+2064)
if cm!=0{goto aA
}
aB:e9= *_i32(a,uint32(t))
fa= *_i32(a,uint32(e9)+8)
if fa<=0{O=t
o=l
P=C
Q=u
R=D
S=v
G=E
H=F
goto f
}
*_i32(a,uint32(v)+48)=u
Fn24491(m,l,t,9105342,v+48)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
O=t
o=l
P=C
Q=u
R=D
S=v
G=E
H=F
goto f
h:t=d
l=b
C=k
u=at
D=c
v=e
au=0
E=f
F=h
av=r
aw=s
ax=A
ay=B
goto g
H:Fn24486(m,b,8959791,0)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
t=d
l=b
C=k
u=56
D=c
v=e
au=0
E=f
F=h
av=r
aw=s
ax=A
ay=B
goto g
aC:Fn24486(m,b,8392164,0)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
aZ=d
a0=b
a1=k
a2=bb
bp=c
a3=e
bq=f
br=h
bs=r
goto v
r:if b==0{goto n
}
eg=int32(*_u8(a,uint32(b)+1075))
if eg&64==0{goto n
}
bX= *_i32(a,uint32(b)+2064)
if bX!=0{goto aD
}
aE:ei= *_i32(a,uint32(d))
ej= *_i32(a,uint32(ei)+8)
if ej<=0{goto n
}
Fn24491(m,b,d,8879205,0)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
n:el= *_i32(a,uint32(c)+108)
if el==0{goto o
}
aF:em=int32(*_i8(a,uint32(d)+16))
bc=Fn24340(m,b,em,e+75,1,e+76)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if bc!=0{goto aG
}
bY=Fn24805(m,b)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if bY==0{goto aH
}
bZ=bY
aI: *_i32(a,uint32(c)+108)=0
t=d
l=b
C=k
u=bZ
D=c
v=e
au=1
E=f
F=h
av=r
aw=s
ax=A
ay=B
goto g
i:d3= *_i32(a,uint32(h))
a9= *_i32(a,uint32(h)+4)
ba= *_i32(a,uint32(c)+36)
if uint32(a9)<=uint32(ba){goto I
}
bT= *_i32(a,uint32(d)+4)
bU=ba+d3
d4= *_i32(a,uint32(bT))
d5= *_i32(a,uint32(d4)+32)
bb=m.T0[d5].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bT,b,bU,a9-ba,0,e+76)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if bb==81{goto I
}
if bb!=0{goto aC
}
bV= *_i32(a,uint32(e)+76)
d7= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=bV+d7
Fn24485(m,b,2,bU,bV)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
I:d9= *_i32(a,uint32(c)+36)
if uint32(d9)<uint32(a9){I=d
g=b
T=k
J=e
ac=r
goto d
}
ea= *_i32(a,uint32(c)+120)
if ea==2{goto r
}
if as!=0{goto p
}
eb=int32(*_u8(a,uint32(b)+1075))
if eb&64==0{goto p
}
bW= *_i32(a,uint32(b)+2064)
if bW!=0{goto aJ
}
aK:ed= *_i32(a,uint32(d))
ee= *_i32(a,uint32(ed)+8)
if ee<=0{goto p
}
Fn24491(m,b,d,9573249,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
p: *_i32(a,uint32(c)+120)=2
goto r
x:ar=0
dY=int32(*_u8(a,uint32(b)+1075))
if dY&64==ar{as=ar
goto i
}
bS= *_i32(a,uint32(b)+2064)
if bS!=0{goto aL
}
aM:d0= *_i32(a,uint32(d))
d1= *_i32(a,uint32(d0)+8)
if d1<=0{as=ar
goto i
}
Fn24491(m,b,d,9006508,0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
as=ar
goto i
W:if b!=0{goto x
}
as=1
goto i
V:if b==0{goto q
}
di=int32(*_u8(a,uint32(b)+1075))
if di&64==0{goto q
}
bB= *_i32(a,uint32(b)+2064)
if bB!=0{goto aN
}
aO:dk= *_i32(a,uint32(d))
dl= *_i32(a,uint32(dk)+8)
if dl<=0{goto q
}
Fn24491(m,b,d,8471663,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
q: *_i32(a,uint32(e)+76)=0
dn= *_i32(a,uint32(b)+260)
do= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[do].(func(*base.Module,int32))(m,dn)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(b)+260)=0
dq= *_i32(a,uint32(c))
bC=1
dr= *_i32(a,uint32(d)+8)
ds=int32(*_u8(a,uint32(dr)+4))
bD=Fn24669(m,e+76,d,b,dq,bC,ds&bC)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if bD!=0{a7=bD
goto y
}
du= *_i32(a,uint32(h)+4)
if du!=0{goto aP
}
aQ: *_i32(a,uint32(h)+4)=0
*_i64(a,uint32(c)+36)=0
ad= *_i32(a,uint32(e)+76)
dx= *_i32(a,uint32(c)+104)
dy=base.I32_rem_s(dx,int32(10))
dz=m.G0
K=dz-32
m.G0=K
a5= *_i32(a,uint32(ad)+56)
bE= *_i32(a,uint32(ad)+60)
bF= *_i32(a,uint32(ad)+64)
*_i32(a,uint32(K+20))=dy
if bF!=0{goto aR
}
bG=9844351
aS: *_i32(a,uint32(K+16))=bG
*_i32(a,uint32(K))=ad+68
if bE!=0{goto aT
}
bH=9844351
aU: *_i32(a,uint32(K)+12)=bH
if a5!=0{goto aV
}
bI=9844351
aW: *_i32(a,uint32(K)+8)=bI
if a5!=0{goto aX
}
bJ=9844351
aY: *_i32(a,uint32(K)+4)=bJ
bK=Fn25396(m,h,9835371,K)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if bK!=0{aI=bK
goto J
}
aF=0
dB=m.G0
ae=dB-16
m.G0=ae
dC= *_i32(a,uint32(ad)+4)
if dC==aF{aH=aF
goto K
}
a6=aF
bL=aF
aZ:dD= *_i32(a,uint32(ad))
aG= *_i32(a,uint32(dD+a6))
dE= *_i32(a,uint32(aG)+8)
dF= *_i32(a,uint32(aG))
dG= *_i32(a,uint32(aG)+12)
dH= *_i32(a,uint32(aG)+4)
*_i32(a,uint32(ae)+12)=dH
*_i32(a,uint32(ae)+8)=dG
*_i32(a,uint32(ae)+4)=dF
*_i32(a,uint32(ae))=dE
bM=Fn25396(m,h,9834596,ae)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if bM!=0{aH=bM
goto K
}
bN=bL+1
dJ= *_i32(a,uint32(ad)+4)
if uint32(bN)<uint32(dJ){a6=a6+4
bL=bN
goto aZ
}
aH=0
K:m.G0=ae+16
if aH!=0{aI=aH
goto J
}
dK=Fn25394(m,h,9836296,2)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
aI=dK
J:m.G0=K+32
if aI!=0{a7=aI
goto y
}
bO=Fn25036(m,b)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if bO!=0{a7=bO
goto y
}
a8=0
a0:bP= *_i32(a,uint32(e)+76)
if bP!=0{goto a1
}
a2:if a8!=0{O=d
o=b
P=k
Q=a8
R=c
S=e
G=f
H=h
goto f
}
dP= *_i32(a,uint32(c)+120)
if dP==1{goto x
}
dQ=int32(*_u8(a,uint32(b)+1075))
if dQ&64==0{goto z
}
bQ= *_i32(a,uint32(b)+2064)
if bQ!=0{goto a3
}
a4:dS= *_i32(a,uint32(d))
dT= *_i32(a,uint32(dS)+8)
if dT<=0{goto z
}
Fn24491(m,b,d,9561374,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
z:bR=1
*_i32(a,uint32(c)+108)=bR
*_i32(a,uint32(c)+120)=bR
dV= *_i32(a,uint32(f)+4)
if dV!=0{goto a5
}
a6: *_i32(a,uint32(f)+4)=0
goto x
aN:dj= *_i32(a,uint32(bB)+4)
if dj<=0{goto q
}
goto aO
y:Fn24486(m,b,8392164,0)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
a8=a7
goto a0
aP:dv= *_i32(a,uint32(h))
dw=0
*_u8(a,uint32(dv))=uint8(dw)
goto aQ
aR:bG=bF
goto aS
aT:bH=bE
goto aU
aV:bI=9439340
goto aW
aX:bJ=a5
goto aY
a1:Fn24597(m,bP)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto a2
a3:dR= *_i32(a,uint32(bQ)+4)
if dR<=0{goto z
}
goto a4
a5:dW= *_i32(a,uint32(f))
dX=0
*_u8(a,uint32(dW))=uint8(dX)
goto a6
aL:dZ= *_i32(a,uint32(bS)+4)
if dZ<=0{as=ar
goto i
}
goto aM
aJ:ec= *_i32(a,uint32(bW)+4)
if ec<=0{goto p
}
goto aK
aD:eh= *_i32(a,uint32(bX)+4)
if eh<=0{goto n
}
goto aE
A:Fn24486(m,b,9033532,0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
*_i32(a,uint32(c)+108)=0
t=d
l=b
C=k
u=56
D=c
v=e
au=1
E=f
F=h
av=r
aw=s
ax=A
ay=B
goto g
o:bg=1
cl= *_i32(a,uint32(b)+2336)
if uint32(cl-200)<100{Z=d
x=b
ak=k
aa=c
al=e
bh=bg
am=f
an=h
ao=r
aM=s
aN=A
aO=B
goto w
}
if cl==101{goto a7
}
a8:e2=Fn24572(m,b)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
t=d
l=b
C=k
u=e2
D=c
v=e
au=bg
E=f
F=h
av=r
aw=s
ax=A
ay=B
goto g
aH:ep= *_i32(a,uint32(e)+76)
if ep==0{goto a9
}
bd=int32(*_u8(a,uint32(c)+124))
ez= *_i32(a,uint32(c)+108)
if ez!=2{goto ba
}
if bd&1!=0{goto bb
}
bu= *_i64(a,uint32(c)+112)
if bu==0{goto b
}
*_i64(a,uint32(c)+112)=bu-1
if 2<=bu{goto b
}
L: *_i32(a,uint32(c)+108)=0
goto o
aG:if bc!=81{bZ=bc
goto aI
}
at=0
goto h
b:eZ= *_i32(a,uint32(c)+108)
if eZ!=0{goto aF
}
goto o
ba:if bd&4!=0{goto bc
}
ci=bd
bd:if ci&8!=0{goto be
}
bf:eQ=Fn25394(m,f,e+75,1)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if eQ!=0{goto H
}
eS=int32(*_u8(a,uint32(e)+75))
if eS!=10{goto b
}
eT= *_i32(a,uint32(f))
eU= *_i32(a,uint32(f)+4)
if eU==0{goto bg
}
eV=int32(*_u8(a,uint32(eT)))
switch eV-10{case 0,3:goto bh
default:}
bg:eW=int32(*_u8(a,uint32(c)+124))
eX=eW|4
*_u8(a,uint32(c)+124)=uint8(eX)
goto b
a9:b0=int32(*_u8(a,uint32(c)+124))
if b0&4!=0{goto bi
}
b3=b0
bj:es= *_i32(a,uint32(b)+308)
if es==0{goto A
}
et= *_i32(a,uint32(b)+1736)
if et==0{goto A
}
eu= *_i32(a,uint32(b)+268)
if eu==0{goto A
}
ev=b3|2
*_u8(a,uint32(c)+124)=uint8(ev)
ew=int32(*_u8(a,uint32(b)+1075))
if ew&64==0{goto L
}
b4= *_i32(a,uint32(b)+2064)
if b4!=0{goto bk
}
bl:Fn24489(m,b,9048731,0)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(c)+108)=0
goto o
bi:b1=Fn24458(m,d,b,c)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if b1!=0{at=b1
goto h
}
er=int32(*_u8(a,uint32(c)+124))
b2=er& -5
*_u8(a,uint32(c)+124)=uint8(b2)
b3=b2
goto bj
bk:ex= *_i32(a,uint32(b4)+4)
if ex<=0{goto L
}
goto bl
bb:b5=0
*_i32(a,uint32(e)+68)=b5
b6=Fn24655(m,b,s,b5,e+75,1,e+68)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if b6!=0{at=b6
goto h
}
eB= *_i32(a,uint32(s)+8)
if eB!=8{goto b
}
if b==0{goto B
}
eC=int32(*_u8(a,uint32(b)+1075))
if eC&64==0{goto B
}
b7= *_i32(a,uint32(b)+2064)
if b7!=0{goto bm
}
bn:Fn24489(m,b,9298320,0)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
B: *_i32(a,uint32(c)+108)=0
goto b
bm:eD= *_i32(a,uint32(b7)+4)
if eD<=0{goto B
}
goto bn
bc:b8=int32(*_u8(a,uint32(e)+75))
if base.B2i32(b8!=32)&base.B2i32(b8!=9)==0{goto bo
}
cf=Fn24458(m,d,b,c)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if cf!=0{at=cf
goto h
}
eL=int32(*_u8(a,uint32(c)+124))
cg=eL
bp:ch=cg&251
*_u8(a,uint32(c)+124)=uint8(ch)
ci=ch
goto bd
bo:be= *_i32(a,uint32(f))
aJ= *_i32(a,uint32(f)+4)
if aJ==0{goto C
}
b9=int32(*_u8(a,uint32(aJ+be-1)))
if b9==10{goto bq
}
ca=aJ
cb=b9
br:cc=ca-base.B2i32(cb&255==13)
if cc==0{goto C
}
aK=cc
bs:cd=int32(*_u8(a,uint32(aK+(be-1))))
if base.B2i32(cd!=32)&base.B2i32(cd!=9)!=0{aL=aK
goto bt
}
ce=aK-1
if ce!=0{aK=ce
goto bs
}
C:aL=0
bt:eG= *_i32(a,uint32(f)+4)
if uint32(aL)<=uint32(eG){goto bu
}
bv:eJ=int32(*_u8(a,uint32(c)+124))
cg=eJ|8
goto bp
bq:bf=aJ-1
if bf==0{goto C
}
eF=int32(*_u8(a,uint32(bf+be-1)))
ca=bf
cb=eF
goto br
bu: *_i32(a,uint32(f)+4)=aL
eH= *_i32(a,uint32(f))
eI=0
*_u8(a,uint32(eH+aL))=uint8(eI)
goto bv
be:cj=int32(*_u8(a,uint32(e)+75))
if cj==9{goto b
}
if cj==32{goto b
}
eM=Fn25394(m,f,9718121,1)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if eM!=0{goto H
}
eO=int32(*_u8(a,uint32(c)+124))
eP=eO&247
*_u8(a,uint32(c)+124)=uint8(eP)
goto bf
bh:ck=Fn24458(m,d,b,c)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if ck!=0{at=ck
goto h
}
goto b
a7:e0= *_i32(a,uint32(d)+8)
e1=int32(*_u8(a,uint32(e0)+4))
if e1&1!=0{Z=d
x=b
ak=k
aa=c
al=e
bh=bg
am=f
an=h
ao=r
aM=s
aN=A
aO=B
goto w
}
goto a8
G:if u!=0{O=t
o=l
P=C
Q=u
R=D
S=v
G=E
H=F
goto f
}
Z=t
x=l
ak=C
aa=D
al=v
bh=au
am=E
an=F
ao=av
aM=aw
aN=ax
aO=ay
goto w
aA:e8= *_i32(a,uint32(cm)+4)
if e8<=0{O=t
o=l
P=C
Q=u
R=D
S=v
G=E
H=F
goto f
}
goto aB
ay:ff= *_i32(a,uint32(cn)+4)
if ff<=0{goto m
}
goto az
ao:fk= *_i32(a,uint32(co)+4)
if fk<=0{goto l
}
goto ap
bw:fC= *_i32(a,uint32(q)+120)
if fC==0{aS=y
aC=j
aT=L
aU=q
aV=N
bk=af
bl=ag
aW=az
bm=aP
bn=aA
bo=aB
goto F
}
fD=int32(*_u8(a,uint32(j)+1075))
if fD&64==0{goto D
}
cq= *_i32(a,uint32(j)+2064)
if cq!=0{goto bx
}
by:fF= *_i32(a,uint32(y))
fG= *_i32(a,uint32(fF)+8)
if fG<=0{goto D
}
Fn24491(m,j,y,9561308,0)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
D:fI= *_i32(a,uint32(af)+4)
if fI!=0{goto bz
}
bA: *_i32(a,uint32(af)+4)=0
fL= *_i32(a,uint32(ag)+4)
if fL!=0{goto bB
}
bC: *_i32(a,uint32(ag)+4)=0
cE=0
*_i64(a,uint32(q)+112)=cE
*_i32(a,uint32(q)+108)=1
*_i32(a,uint32(q)+120)=0
*_i64(a,uint32(q)+36)=cE
fO=int32(*_u8(a,uint32(q)+124))
fP=fO&241
*_u8(a,uint32(q)+124)=uint8(fP)
aS=y
aC=j
aT=L
aU=q
aV=N
bk=af
bl=ag
aW=az
bm=aP
bn=aA
bo=aB
goto F
aq:fs=int32(*_u8(a,uint32(aB)+440))
if fs&4==0{goto bw
}
goto ar
as:fu= *_i32(a,uint32(aR)+4)
if fu<=0{cp=aR
goto ax
}
goto at
au:Fn24491(m,j,y,8761794,0)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy=int32(*_u8(a,uint32(j)+1075))
if fy&64==0{U=L
V=aQ
W=N
goto e
}
fz= *_i32(a,uint32(j)+2064)
bj=fz
goto av
bx:fE= *_i32(a,uint32(cq)+4)
if fE<=0{goto D
}
goto by
bz:fJ= *_i32(a,uint32(af))
fK=0
*_u8(a,uint32(fJ))=uint8(fK)
goto bA
bB:fM= *_i32(a,uint32(ag))
fN=0
*_u8(a,uint32(fM))=uint8(fN)
goto bC
t:Fn24459(m,z,aX,4,i)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
f4= *_i32(a,uint32(i)+1072)
ct=f4&1073741824
f5= *_i32(a,uint32(z)+8)
f6=int32(*_u8(a,uint32(f5)+4))
if f6&1!=0{goto bD
}
if ct==0{I=z
g=i
T=ab
J=n
ac=ap
goto d
}
cw=9100394
cx= *_i32(a,uint32(i)+2064)
if cx==0{aY=cw
goto E
}
f8= *_i32(a,uint32(cx)+4)
if f8<=0{I=z
g=i
T=ab
J=n
ac=ap
goto d
}
aY=cw
E:f9= *_i32(a,uint32(i)+2336)
*_i32(a,uint32(n))=f9
Fn24489(m,i,aY,n)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
I=z
g=i
T=ab
J=n
ac=ap
goto d
Y:if cr==101{goto t
}
if uint32(cs)<100{goto t
}
fT= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[fT].(func(*base.Module,int32))(m,0)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
*_i32(a,uint32(i)+260)=0
Fn24459(m,z,aX,5,i)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW= *_i32(a,uint32(i)+192)
*_i32(a,uint32(n)+16)=fW
Fn24486(m,i,9100355,n+16)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
U=ab
V=7
W=n
goto e
bD:if ct==0{I=z
g=i
T=ab
J=n
ac=ap
goto d
}
cu=9100434
cv= *_i32(a,uint32(i)+2064)
if cv==0{aY=cu
goto E
}
f7= *_i32(a,uint32(cv)+4)
if 0<f7{aY=cu
goto E
}
I=z
g=i
T=ab
J=n
ac=ap
goto d
ai:gd= *_i32(a,uint32(cy)+4)
if gd<=0{goto k
}
goto aj
ak:gi= *_i32(a,uint32(G))
gj=0
*_u8(a,uint32(gi))=uint8(gj)
goto al
am:gl= *_i32(a,uint32(H))
gm=0
*_u8(a,uint32(gl))=uint8(gm)
goto an
Z:gu=0
*_u8(a,uint32(T))=uint8(gu)
X=bt
Y=J
goto c
}
func Fn24521(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,a6,i,a7,a8,a9,ba,f,j,T,U,V,W,p,X,Y int32
var Z,bb,aa,ab,ac,bc,bd,v,ad,ae,be,w,x,af,bf,ag int32
var y,z,bg,bh,ah,bi,bj,bk,bl,bm,q,ai,aj,ak,bn,al int32
var am,an,bo,bp,A,ao,ap,bq,B,C,aq,br,ar,D,as,bs int32
var bt,e,at,au,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,av,bT,bU int32
var aw,bV,b,ax,ay,bW,bX,az,aA,bY,bZ,d,aB,n,b0,aC int32
var b1,b2,aD,E,b3,h,b4,F,b5,b6,G,H,b7,aE,r,I int32
var k,J,K,b8,aF,aG,aH,aI,aJ,b9,aK,aL,aM,aN,L,ca int32
var aO,cb,cc,cd,ce,N,aP,O,aQ,s,cf,aR,aS,aT,aU,t int32
var P,cg,aV,aW,ch,ci,cj,ck,o,cl,cm,aX,aY,aZ,cn,co int32
var c,a0,Q,u,cp,cq,cr,cs int32
var R,a1,a2,a3,a4,a5,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC int64
var cD,cE,cF,cG,S,cH int64
var g float64
l=0
a6=m.G0
i=a6-32
m.G0=i
a7=Fn24343(m,i+24,l0,2,i+20)
a=m.M
a8=m.ExcPending
if a8!=0{goto f
}
if l0==0{goto k
}
if a7==0{goto k
}
*_i32(a,uint32(i)+16)=l2+4
a9= *_i32(a,uint32(l2))
*_i32(a,uint32(i))=a9
ba=m.G0
f=ba-16
m.G0=f
if l0==0{goto o
}
*_i32(a,uint32(f)+12)=i
j=48
switch int32(uint32(l1)>>20)&15-1{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
default:c=j
}
b:m.G0=f+16
*_i32(a,uint32(i)+20)=c
k:a0=i+24
Q=int32(*_u16(a,uint32(a0)+4))
if Q==0{goto g
}
u= *_i32(a,uint32(a0))
if u==0{goto g
}
cp= *_i32(a,uint32(u))
if cp!= -1059136595{goto g
}
cq=int32(*_u16(a,uint32(u)+24))
if uint32(cq)<uint32(Q){goto g
}
cr=Q-1
*_u16(a,uint32(u)+24)=uint16(cr)
g:cs= *_i32(a,uint32(i)+20)
m.G0=i+32
return cs
f:return 0
o:c=43
goto b
t:aX= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=aX+4
aY= *_i32(a,uint32(aX))
if aY==0{goto v
}
if l1!=5242924{c=j
goto b
}
aZ=0
cn=Fn24400(m,l0,aZ)
a=m.M
co=m.ExcPending
if co!=0{goto f
}
*_i32(a,uint32(aY))=cn
c=aZ
goto b
s:aB= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=aB+4
n= *_i32(a,uint32(aB))
if n==0{goto w
}
switch l1-4194331{case 0:goto x
case 1:goto y
default:c=j
goto b
case 7:goto z
case 16,18:goto A
}
u:az= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=az+4
aA= *_i32(a,uint32(az))
if aA==0{goto B
}
switch l1-6291463{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
default:c=j
goto b
case 7:d=2288
goto c
case 8:goto G
case 9:goto H
case 43:goto I
case 44:goto J
case 45:goto K
case 46:goto L
case 47:goto M
case 48:goto N
case 49:goto O
case 50:goto P
case 56:goto Q
case 57:goto R
case 58:goto S
case 60:goto T
case 61:goto U
case 64:goto V
}
r:ax= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=ax+4
ay= *_i32(a,uint32(ax))
if ay==0{goto W
}
switch l1-3145731{case 0:goto X
case 1:goto Y
case 2:goto Z
case 3:goto aa
case 4:goto ab
case 5:goto ac
case 6:goto ad
case 7:goto ae
default:c=j
goto b
case 12:goto af
case 13:goto ag
case 14:goto ah
case 16:goto ai
case 30:goto aj
}
q:at= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=at+4
au= *_i32(a,uint32(at))
if au==0{goto ak
}
switch l1-2097154{case 0:goto al
default:c=j
goto b
case 9:goto am
case 10:goto an
case 11:goto ao
case 12:goto ap
case 18:goto aq
case 20:goto ar
case 21:goto as
case 22:goto at
case 23:goto au
case 24:goto av
case 27:goto aw
case 33:goto ax
case 35:goto ay
case 36:goto az
case 37:goto aA
case 38:goto aB
case 40:goto aC
case 44:goto aD
case 45:goto aE
case 46:goto aF
case 57:goto aG
case 64:goto aH
case 67:goto aI
case 68:goto aJ
}
p:T= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=T+4
U= *_i32(a,uint32(T))
if U==0{goto aK
}
switch l1-1048577{case 0:goto aL
default:c=j
goto b
case 17:goto aM
case 20:goto aN
case 29:goto aO
case 30:goto aP
case 31:goto aQ
case 35:goto aR
case 40:goto aS
case 48:goto aT
case 57:goto aU
case 59:goto aV
case 60:goto aW
case 61:e=0
goto d
}
aK:c=43
goto b
d: *_i32(a,uint32(U))=e
c=0
goto b
aX:bt= *_i32(a,uint32(ah<<2)+uint32(_consts[109]))
e=bt
goto d
aW:e=8779494
goto d
aT:bs= *_i32(a,uint32(l0)+2328)
e=bs
goto d
aR:q=l0+804
ai=51
aj=0
ak= *_i32(a,uint32(q))
bn=int32(*_u8(a,uint32(q)+62))
al=int32(*_u8(a,uint32(bn)+uint32(_consts[110])))
am=al&ai
an= *_i32(a,uint32(ak+am<<2))
if an==aj{goto aY
}
bo= *_i32(a,uint32(q)+4)
bp= *_i32(a,uint32(q)+8)
A=am
ao=an
ap=aj
aZ:bq=int32(*_u8(a,uint32(A+bo)))
if bq==ai{D=ao
goto l
}
B=0
C=(A+1)&al
aq= *_i32(a,uint32(ak+C<<2))
if aq==B{D=B
goto l
}
br=int32(*_u8(a,uint32(C+bp)))
ar=ap+1
if uint32(ar&255)<=uint32(br){A=C
ao=aq
ap=ar
goto aZ
}
D=B
l:as=D
a0:e=as
goto d
aS:e=l0+2222
goto d
aQ:e=l0+2176
goto d
aV:bm= *_i32(a,uint32(l0+1972)+4)
e=bm
goto d
aP:bl= *_i32(a,uint32(l0)+2316)
e=bl
goto d
aO:bk= *_i32(a,uint32(l0)+1912)
e=bk
goto d
aN:bj= *_i32(a,uint32(l0)+744)
e=bj
goto d
aM:bi= *_i32(a,uint32(l0)+2312)
e=bi
goto d
aU:p=l0+804
X=28
Y=0
Z= *_i32(a,uint32(p))
bb=int32(*_u8(a,uint32(p)+62))
aa=int32(*_u8(a,uint32(bb)+uint32(_consts[110])))
ab=aa&X
ac= *_i32(a,uint32(Z+ab<<2))
if ac==Y{goto a1
}
bc= *_i32(a,uint32(p)+4)
bd= *_i32(a,uint32(p)+8)
v=ab
ad=ac
ae=Y
a2:be=int32(*_u8(a,uint32(v+bc)))
if be==X{y=ad
goto m
}
w=0
x=(v+1)&aa
af= *_i32(a,uint32(Z+x<<2))
if af==w{y=w
goto m
}
bf=int32(*_u8(a,uint32(x+bd)))
ag=ae+1
if uint32(ag&255)<=uint32(bf){v=x
ad=af
ae=ag
goto a2
}
y=w
m:z=y
a3:if z!=0{e=z
goto d
}
bg=int32(*_u8(a,uint32(l0)+1075))
if bg&32!=0{goto a4
}
bh=int32(*_u8(a,uint32(l0)+2163))
ah=(bh-1)&255
if uint32(ah)<5{goto aX
}
e=9196094
goto d
aL:V= *_i32(a,uint32(l0+1960)+4)
if V!=0{goto a5
}
W=9844351
a6:e=W
goto d
a5:W=V
goto a6
a1:z=0
goto a3
a4:e=9319906
goto d
aY:as=0
goto a0
ak:c=43
goto b
a: *_i32(a,uint32(au))=b
c=0
goto b
a7:bV=int32(*_u8(a,uint32(av)+uint32(_consts[111])))
b=bV
goto a
aH:bU=int32(*_u8(a,uint32(l0)+2369))
aw=1
b=int32(uint32(bU)>>(uint(aw)%32))&aw
goto a
aF:bT= *_i32(a,uint32(l0)+2344)
b=bT
goto a
aD:bS= *_i32(a,uint32(l0)+2340)
av=bS-10
if uint32(av)<21{goto a7
}
b=0
goto a
aA:bR= *_i32(a,uint32(l0)+2152)
b=bR
goto a
az:bQ= *_i32(a,uint32(l0)+2148)
b=bQ
goto a
ay:bP= *_i32(a,uint32(l0)+2144)
b=bP
goto a
ax:bN= *_i32(a,uint32(l0)+2332)
if bN==304{b=1
goto a
}
bO=int32(*_u8(a,uint32(l0)+2369))
b=bO&1
goto a
aG:bM=int32(*_u8(a,uint32(l0)+2368))
b=bM
goto a
aC:bK=int32(*_u8(a,uint32(l0)+2272))
if 2<uint32((bK-3)&255){b= -1
goto a
}
bL=int32(*_u16(a,uint32(l0)+2270))
b=bL
goto a
aB:bI=int32(*_u8(a,uint32(l0)+2272))
if 2<uint32((bI-3)&255){b= -1
goto a
}
bJ=int32(*_u16(a,uint32(l0)+2268))
b=bJ
goto a
aw:bG=Fn24400(m,l0,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto f
}
b=bG
goto a
av:a3=2147483647
a4= *_i64(a,uint32(l0)+2304)
if a3<=a4{goto a8
}
a5=a4
a9:b=base.I32_wrap_i64(a5)
goto a
au:bF= *_i32(a,uint32(l0)+1620)
b=bF
goto a
aJ:bE= *_i32(a,uint32(l0)+2356)
b=bE
goto a
aI:bD= *_i32(a,uint32(l0)+2360)
b=bD
goto a
at:bC= *_i32(a,uint32(l0)+2348)
b=bC
goto a
as:bB= *_i32(a,uint32(l0)+2352)
b=bB
goto a
aq:bA=int32(*_u16(a,uint32(l0)+2160))
b=bA
goto a
aE:bz= *_i32(a,uint32(l0)+696)
b=bz
goto a
ao:by= *_i32(a,uint32(l0)+600)
b=by
goto a
an:bx= *_i32(a,uint32(l0)+2296)
b=bx
goto a
am:bw= *_i32(a,uint32(l0)+2364)
b=bw
goto a
ap:R= *_i64(a,uint32(l0)+2288)
if 2147483647<R{b=2147483647
goto a
}
a1= -2147483648
if R<=a1{goto ba
}
a2=R
bb:b=base.I32_wrap_i64(a2)
goto a
ar:bv= *_i32(a,uint32(l0)+2336)
b=bv
goto a
al:bu= *_i32(a,uint32(l0)+2332)
b=bu
goto a
ba:a2=a1
goto bb
a8:a5=a3
goto a9
W:c=43
goto b
e: *_f64(a,uint32(ay))=g
c=0
goto b
ai:cF= *_i64(a,uint32(l0)+1384)
g=base.F64_div(base.F64_convert_i64_s(cF),float64(1e+06))
goto e
ag:bX=int32(*_u8(a,uint32(l0)+1564))
if bX&2==0{g=float64(-1)
goto e
}
cE= *_i64(a,uint32(l0)+1128)
g=base.F64_convert_i64_s(cE)
goto e
af:bW=int32(*_u8(a,uint32(l0)+1564))
if bW&4==0{g=float64(-1)
goto e
}
cD= *_i64(a,uint32(l0)+1232)
g=base.F64_convert_i64_s(cD)
goto e
ae:cC= *_i64(a,uint32(l0)+1144)
g=base.F64_convert_i64_s(cC)
goto e
ad:cB= *_i64(a,uint32(l0)+1248)
g=base.F64_convert_i64_s(cB)
goto e
ac:cA= *_i64(a,uint32(l0)+1240)
g=base.F64_convert_i64_s(cA)
goto e
ab:cz= *_i64(a,uint32(l0)+1136)
g=base.F64_convert_i64_s(cz)
goto e
ah:cy= *_i64(a,uint32(l0)+1448)
g=base.F64_div(base.F64_convert_i64_s(cy),float64(1e+06))
goto e
aa:cx= *_i64(a,uint32(l0)+1440)
g=base.F64_div(base.F64_convert_i64_s(cx),float64(1e+06))
goto e
aj:cw= *_i64(a,uint32(l0)+1432)
g=base.F64_div(base.F64_convert_i64_s(cw),float64(1e+06))
goto e
Z:cv= *_i64(a,uint32(l0)+1424)
g=base.F64_div(base.F64_convert_i64_s(cv),float64(1e+06))
goto e
Y:cu= *_i64(a,uint32(l0)+1416)
g=base.F64_div(base.F64_convert_i64_s(cu),float64(1e+06))
goto e
X:ct= *_i64(a,uint32(l0)+1400)
g=base.F64_div(base.F64_convert_i64_s(ct),float64(1e+06))
goto e
B:c=43
goto b
i: *_i64(a,uint32(aA))=S
c=0
goto b
c:cG= *_i64(a,uint32(l0+d))
S=cG
goto i
U:d=1352
goto c
R:d=1568
goto c
Q:d=80
goto c
P:d=2320
goto c
N:d=1384
goto c
S:d=1408
goto c
M:d=1448
goto c
T:d=1456
goto c
L:d=1440
goto c
O:d=1432
goto c
K:d=1424
goto c
J:d=1416
goto c
I:d=1400
goto c
H:bZ=int32(*_u8(a,uint32(l0)+1564))
if bZ&2!=0{goto bc
}
S= -1
goto i
G:bY=int32(*_u8(a,uint32(l0)+1564))
if bY&4==0{S= -1
goto i
}
d=1232
goto c
F:d=1144
goto c
E:d=1248
goto c
D:d=1240
goto c
C:d=1136
goto c
V:d=1336
goto c
bc:d=1128
goto c
w:c=43
goto b
A:aR=l0+2376
*_i32(a,uint32(n))=aR
aS=0
if l1==4194349{goto bd
}
aT=13
be:aU= *_i32(a,uint32(l0)+16)
if aU==0{o=l
goto h
}
t= *_i32(a,uint32(aU)+192)
if t==0{o=l
goto h
}
P=t
bf:cg= *_i32(a,uint32(P))
aV= *_i32(a,uint32(cg)+4)
if aV&10!=2{goto bg
}
ch= *_i32(a,uint32(t))
ci= *_i32(a,uint32(ch)+52)
cj=m.T0[ci].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,t,l0,aT,0,aR)
a=m.M
ck=m.ExcPending
if ck!=0{goto f
}
o=base.B2i32(cj==0)
h:if o!=0{c=aS
goto b
}
cl=Fn25304(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto f
}
*_i32(a,uint32(l0)+2380)=0
*_i32(a,uint32(l0)+2376)=cl
c=aS
goto b
z: *_i32(a,uint32(n))=l0+2276
c=0
goto b
y:E=0
b3=m.G0
h=b3-48
m.G0=h
Fn24447(m,l0,2)
a=m.M
b4=m.ExcPending
if b4!=0{goto f
}
F= *_i32(a,uint32(l0)+1080)
if F==0{s=E
goto j
}
b5= *_i32(a,uint32(F)+1016)
if b5==0{s=E
goto j
}
Fn24433(m,F)
a=m.M
b6=m.ExcPending
if b6!=0{goto f
}
G=E
H=l
bh:b7= *_i32(a,uint32(l0)+1080)
aE= *_i32(a,uint32(b7+H<<4))
if aE!=0{goto bi
}
O=G
bj:aQ=H+1
if aQ!=63{G=O
H=aQ
goto bh
}
s=O
j:Fn24449(m,l0,2)
a=m.M
cf=m.ExcPending
if cf!=0{goto f
}
m.G0=h+48
*_i32(a,uint32(n))=s
c=0
goto b
x:b0= *(*int32)(unsafe.Add(a,_consts[112]))
aC= *_i32(a,uint32(b0)+72)
if aC!=0{goto bk
}
aD=0
bl: *_i32(a,uint32(n))=aD
c=0
goto b
bk:b1=m.T0[aC].(func(*base.Module,int32)int32)(m,l0)
a=m.M
b2=m.ExcPending
if b2!=0{goto f
}
aD=b1
goto bl
bi:r=G
I=aE
bm:k= *_i32(a,uint32(I)+4)
J= *_i32(a,uint32(k)+44)
if J==0{goto bn
}
K=int32(*_u8(a,uint32(k)+60))
if K&1==0{goto bo
}
b8=int32(*_u8(a,uint32(J)))
if b8==46{goto bp
}
aF=9510092
bq:aG=aF
aH=9289887
br:aI= *_i32(a,uint32(k)+40)
aJ= *_i32(a,uint32(k)+36)
cH= *_i64(a,uint32(k)+48)
b9= *_i32(a,uint32(k)+32)
*_i32(a,uint32(h+32))=b9
*_i64(a,uint32(h+24))=cH
if aJ!=0{goto bs
}
aK=9844351
bt: *_i32(a,uint32(h+36))=aK
if K&2!=0{goto bu
}
aL=9294062
bv: *_i32(a,uint32(h+20))=aL
if aI!=0{goto bw
}
aM=9440401
bx: *_i32(a,uint32(h+16))=aM
*_i32(a,uint32(h)+12)=aH
*_i32(a,uint32(h)+8)=J
*_i32(a,uint32(h)+4)=aG
if K&8!=0{goto by
}
aN=9844351
bz: *_i32(a,uint32(h))=aN
L=Fn24729(m,8635128,h)
a=m.M
ca=m.ExcPending
if ca!=0{goto f
}
if L!=0{goto bA
}
bB:Fn25070(m,r)
a=m.M
ce=m.ExcPending
if ce!=0{goto f
}
s=0
goto j
bC:O=N
goto bj
n:aP= *_i32(a,uint32(I)+12)
if aP!=0{r=N
I=aP
goto bm
}
goto bC
bn:N=r
goto n
bo:aG=9844351
aH=9294062
goto br
bp:aF=9844351
goto bq
bs:aK=aJ
goto bt
bu:aL=9289887
goto bv
bw:aM=aI
goto bx
by:aN=9155305
goto bz
bA:aO=Fn25067(m,r,L)
a=m.M
cb=m.ExcPending
if cb!=0{goto f
}
if aO!=0{N=aO
goto n
}
cc= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[cc].(func(*base.Module,int32))(m,L)
a=m.M
cd=m.ExcPending
if cd!=0{goto f
}
goto bB
bd:aT=12
goto be
bg:if aV&1!=0{o=l
goto h
}
aW= *_i32(a,uint32(P)+4)
if aW!=0{P=aW
goto bf
}
o=l
goto h
v:c=43
goto b
}
func Fn24919(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ca,cb,cc,b,e,cd,ce,r,cf,cg,ch,ci,cj,aD,ck,s int32
var cl,cm,aE,cn,co,cp,O,aF,aG,cq,cr,cs,ct,P,cu,cv int32
var cw,cx,aH,cy,cz,cA,aI,cB,cC,cD,cE,aJ,aK,aL,cF,cG int32
var cH,cI,aM,cJ,Q,cK,aN,cL,t,A,cM,aO,aP,cN,aQ,aR int32
var R,cO,cP,aS,aT,aU,S,aV,aW,aX,T,U,u,V,aY,W int32
var X,Y,aZ,Z,aa,a0,ab,ac,a1,a2,j,k,ad,a3,ae,a4 int32
var a5,a6,cQ,cR,a7,af,cS,ag,cT,cU,a8,cV,a9,cW,ba,cX int32
var cY,cZ,ah,c0,bb,ai,c1,bc,c2,c3,c4,c5,c6,bd,c7,c8 int32
var l,aj,c9,be,da,bf,db,B,ak,dc,bg,bh,dd,de,df,dg int32
var dh,q,di,v,dj,d,al,bi,dk,dl,bj,dm,bk,dn,bl,bm int32
var do,bn,dp,n,am,bo,dq,an,bp,dr,ao,bq,ds,br,dt,h int32
var du,o,dv,dw,bs,dx,dy,dz,bt,bu,dA,dB,bv,bw,dC,dD int32
var dE,w,x,dF,dG,dH,dI,dJ,C,dK,dL,dM,bx,ap,dN,g int32
var dO,y,dP,by,dQ,bz,dR,bA,bB,dS,bC,dT,D,aq,bD,dU int32
var ar,bE,dV,z,E,bF,dW,p,dX,dY,dZ,bG,d0,F,d1,d2 int32
var d3,d4,bH,bI,d5,d6,d7,d8,d9,G,H,ea,eb,ec,ed,ee int32
var as,bJ,ef,bK,eg,eh,bL,ei,i,ej,bM,ek,el,em,at,en int32
var bN,eo,I,ep,bO,eq,er,es,et,bP,eu,ev,bQ,ew,ex,ey int32
var ez,eA,eB,eC,au,bR,bS,av,eD,eE,bT,eF,eG,eH,aw,eI int32
var bU,eJ,eK,ax,eL,bV,eM,bW,bX,ay,eN,bY,eO,bZ,eP,eQ int32
var az,eR,eS,b0,eT,b1,eU,b2,eV,J,K,eW,b3,eX,b4,eY int32
var eZ,e0,e1,e2,e3,b5,e4,b6,e5,c,b7,f int32
var e6,e7,e8,e9,fa,aA,aB,fb,fc,fd,L,aC,b8,N,b9,fe int64
var ff int64
ca=m.G0
cb=m.G4
if ca-cb<65536{goto B
}
cc=m.G0
b=cc-4176
m.G0=b
e=Fn24524(m,l0,8398516)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(l0)+16)
r=Fn25192(m,ce,8746116)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if r==0{goto C
}
if e==0{goto D
}
cg=0
*_u8(a,uint32(l1))=uint8(cg)
ch= *_i32(a,uint32(e)+4)
if ch!=0{goto E
}
F:s=Fn24524(m,l0,8398516)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(l0)+16)
aE=Fn25192(m,cm,8746116)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if aE==0{goto G
}
if s==0{f=2
goto c
}
co= *_i32(a,uint32(aE))
if co!=0{goto e
}
cp=int32(*_u8(a,uint32(s)+65))
if cp&1!=0{goto e
}
e6= *_i64(a,uint32(l0)+1000)
if e6<=0{goto e
}
O=l0+1096
Fn25425(m,O)
a=m.M
e7= *_i64(a,uint32(O)+8)
*_i64(a,uint32(b)+72)=e7
e8= *_i64(a,uint32(O))
*_i64(a,uint32(b)+64)=e8
aF=b- -64
aG=s+48
e9= *_i64(a,uint32(aF))
fa= *_i64(a,uint32(aG))
aA=e9-fa
if 9223372036854774<aA{goto H
}
if aA< -9223372036854774{goto I
}
cq= *_i32(a,uint32(aF)+8)
cr= *_i32(a,uint32(aG)+8)
cs=base.I32_div_s(cq-cr,int32(1000))
aB=base.I64_extend_i32_s(cs)+aA*1000
l:fb= *_i64(a,uint32(l0)+1000)
if aB<=fb{goto e
}
ct=192
*_u16(a,uint32(b)+uint32(_consts[113]))=uint16(ct)
P=Fn24916(m,l0,b+4172,2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if P==0{goto J
}
K:cx=int32(*_u8(a,uint32(l0)+1075))
if cx&64==0{goto m
}
aH= *_i32(a,uint32(l0)+2064)
if aH!=0{goto L
}
M:Fn24489(m,l0,9444222,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
m:if P!=0{f=P
goto c
}
e:cA=int32(*_u8(a,uint32(l0)+1075))
if cA&64==0{goto n
}
aI= *_i32(a,uint32(l0)+2064)
if aI!=0{goto N
}
O:cC= *_i32(a,uint32(r))
*_i32(a,uint32(b)+48)=cC
Fn24489(m,l0,9160655,b+48)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
n:cE= *_i32(a,uint32(r))
switch cE{case 0:goto P
case 1:goto i
case 2:goto Q
case 3,5,6:goto R
default:}
bZ=0
Fn24486(m,l0,8505771,bZ)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ=1
*_u8(a,uint32(l1))=uint8(eQ)
f=bZ
c:m.G0=b+4176
return f
B:base.Wasm_trap_unreachable()
for{}
a:return 0
C:f=2
goto c
D:f=2
goto c
E:ci= *_i32(a,uint32(e))
cj= *_i32(a,uint32(e)+4)
aD=Fn24916(m,l0,ci,cj)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if aD!=0{f=aD
goto c
}
goto F
G:f=2
goto c
H:aB=9223372036854775807
goto l
I:aB=int64(-9223372036854775807-1)
goto l
J:cv=int32(*_u8(a,uint32(s)+65))
cw=cv|1
*_u8(a,uint32(s)+65)=uint8(cw)
goto K
L:cy= *_i32(a,uint32(aH)+4)
if cy<=0{goto m
}
goto M
N:cB= *_i32(a,uint32(aI)+4)
if cB<=0{goto n
}
goto O
b:if c!=81{goto S
}
b7=0
T:f=b7
goto c
j:az=Fn24524(m,l0,8398516)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS= *_i32(a,uint32(l0)+16)
b0=Fn25192(m,eS,8746116)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
if b0==0{goto U
}
if az==0{c=2
goto b
}
b1= *_i32(a,uint32(az)+36)
if b1!=3{goto V
}
b2=Fn24920(m,l0,3)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if b2!=0{c=b2
goto b
}
J=az+16
K= *_i32(a,uint32(J))
Fn24485(m,l0,1,K,3)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
b3=8
eX=int32(*_u8(a,uint32(K)))
b4= *_i32(a,uint32(b0)+8)
if eX!=int32(uint32(b4)>>(uint(b3)%32))&255{goto o
}
eY=int32(*_u8(a,uint32(K)+1))
if eY!=b4&255{goto o
}
eZ=int32(*_u8(a,uint32(K)+2))
if eZ==0{goto W
}
o:e0= *_i32(a,uint32(J)+4)
if e0!=0{goto X
}
Y: *_i32(a,uint32(J)+4)=0
c=b3
goto b
R:eh= *_i32(a,uint32(l0)+16)
bL=Fn25192(m,eh,8746116)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
i=Fn24524(m,l0,8398516)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if bL==0{goto Z
}
if i==0{goto aa
}
bM=8
ek= *_i32(a,uint32(bL))
switch ek-3{case 0,2:goto ab
case 1:goto j
case 3:goto ac
default:c=bM
goto b
}
Q:c8=m.G0
l=c8-32
m.G0=l
aj=Fn24524(m,l0,8398516)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if aj==0{goto ad
}
be= *_i32(a,uint32(aj)+36)
if be!=2{goto ae
}
bf=Fn24920(m,l0,2)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if bf!=0{q=bf
goto f
}
B=aj+16
ak= *_i32(a,uint32(B))
Fn24485(m,l0,1,ak,2)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
bg=int32(*_u8(a,uint32(ak)))
bh=int32(*_u8(a,uint32(ak)+1))
if bg|bh!=0{goto af
}
Fn24921(m,l0,2)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
q=0
f:m.G0=l+32
if q!=0{c=q
goto b
}
di=int32(*_u8(a,uint32(l0)+2163))
if di==1{goto ag
}
ap=0
dN=m.G0
g=dN-16
m.G0=g
*_i32(a,uint32(g)+12)=ap
dO= *_i32(a,uint32(l0)+16)
y=Fn25192(m,dO,8746116)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if y==0{goto ah
}
by= *_i32(a,uint32(l0)+1952)
dQ=Fn37997(m,by)
a=m.M
if uint32(dQ)<2{goto ai
}
bz=Fn24527(m,by+1,0,g+12,g+8,3)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if bz!=0{G=bz
H=ap
goto k
}
bA= *_i32(a,uint32(g)+8)
if uint32(bA)<65536{goto aj
}
bB=9113910
ak:Fn24486(m,l0,bB,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
G=3
H=ap
k:ea= *_i32(a,uint32(g)+12)
eb= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[eb].(func(*base.Module,int32))(m,ea)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[ed].(func(*base.Module,int32))(m,H)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
as=G
al:m.G0=g+16
if as!=0{c=as
goto b
}
bJ=0
ef= *_i32(a,uint32(l0)+16)
bK=Fn25192(m,ef,8746116)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if bK==0{f=bJ
goto c
}
*_i64(a,uint32(bK))=12884901888
f=bJ
goto c
i:t=e+40
am:A=Fn25146(m,l0,b+4172,1,b- -64)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
aO= *_i32(a,uint32(b)+64)
if A!=0{goto p
}
if aO==0{goto p
}
aP=1
Fn24485(m,l0,aP,b+4172,aP)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aQ= *_i32(a,uint32(e)+32)
aR=aQ+1
*_i32(a,uint32(e)+32)=aR
R=int32(*_i8(a,uint32(b)+uint32(_consts[113])))
*_u8(a,uint32(aQ+t))=uint8(R)
if base.B2i32(R<0)&base.B2i32(uint32(aR)<=3)!=0{goto am
}
cO= *_i32(a,uint32(b)+64)
aS=cO
aT=R
aU=1
an:S=8
aV=0
if base.I32_extend8_s(aT)<aV{goto ao
}
aW=aV
ap:if aS!=0{goto aq
}
aX=A
ar:if aU!=0{goto as
}
T=A
at:if T!=0{c=T
goto b
}
U=e+36
u= *_i32(a,uint32(e)+32)
if u==0{a3=1
goto au
}
V=int32(*_i8(a,uint32(t)))
aY=base.B2i32(V<0)
W=V&127
X=1
if u==X{j=W
k=aY
goto d
}
if 0<=V{j=W
k=aY
goto d
}
Y=int32(*_i8(a,uint32(t)+1))
aZ=base.B2i32(Y<0)
Z=Y&127<<7|W
if uint32(u)<3{j=Z
k=aZ
goto d
}
if 0<=Y{j=Z
k=aZ
goto d
}
aa=int32(*_i8(a,uint32(t)+2))
a0=base.B2i32(aa<0)
ab=aa&127<<14|Z
if uint32(u)<4{j=ab
k=a0
goto d
}
if 0<=aa{j=ab
k=a0
goto d
}
ac=int32(*_i8(a,uint32(t)+3))
a1=base.B2i32(ac<0)
a2=ac&127<<21|ab
if uint32(u)<5{j=a2
k=a1
goto d
}
if ac<0{ad=X
goto q
}
j=a2
k=a1
d:if k!=0{ad=X
goto q
}
*_i32(a,uint32(U))=j
ad=0
q:a3=ad
au:if a3!=0{f=S
goto c
}
*_i32(a,uint32(e)+32)=0
ae=int32(*_u8(a,uint32(e)+64))
a4=ae&240
switch a4-208{case 0,16:goto av
default:}
cR= *_i32(a,uint32(U))
if cR==0{goto r
}
a7= *_i32(a,uint32(r)+4)
af=0
cS= *_i32(a,uint32(l0)+16)
ag=Fn25192(m,cS,8746116)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if ag==0{f=af
goto c
}
*_i32(a,uint32(ag))=a7
if a7!=0{f=af
goto c
}
*_i32(a,uint32(ag)+4)=7
f=af
goto c
P:aJ= -64
aK=e-aJ
aL=Fn25146(m,l0,aK,1,b-aJ)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if aL!=0{c=aL
goto b
}
cG= *_i32(a,uint32(b)+64)
if cG==0{goto aw
}
aM=1
Fn24485(m,l0,aM,aK,aM)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Q=l0+1096
Fn25425(m,Q)
a=m.M
fc= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(e)+56)=fc
fd= *_i64(a,uint32(Q))
*_i64(a,uint32(e)+48)=fd
*_i32(a,uint32(e)+32)=0
cK= *_i32(a,uint32(l0)+16)
aN=Fn25192(m,cK,8746116)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if aN==0{goto i
}
*_i32(a,uint32(aN))=1
goto i
aw:Fn24486(m,l0,9039131,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=1
*_u8(a,uint32(l1))=uint8(cI)
f=56
goto c
p:cP=int32(*_u8(a,uint32(b)+uint32(_consts[113])))
aS=aO
aT=cP
aU=base.B2i32(A==0)
goto an
ao:aW=S
goto ap
aq:aX=aW
goto ar
as:T=aX
goto at
r:cU= *_i32(a,uint32(l0)+16)
a8=Fn25192(m,cU,8746116)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if a8!=0{goto ax
}
ay:a9=int32(*_u8(a,uint32(e)+64))
if a9==224{goto az
}
bb=a9
aA:ai=0
if bb&255!=208{f=ai
goto c
}
c1=int32(*_u8(a,uint32(l0)+1075))
if c1&64==0{goto s
}
bc= *_i32(a,uint32(l0)+2064)
if bc!=0{goto aB
}
aC:Fn24489(m,l0,9472424,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
s:c4=int32(*_u8(a,uint32(e)+65))
c5=c4&254
*_u8(a,uint32(e)+65)=uint8(c5)
c6= *_i32(a,uint32(l0)+16)
bd=Fn25192(m,c6,8746116)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if bd==0{f=ai
goto c
}
*_i64(a,uint32(bd))=21474836480
f=ai
goto c
av:a5= *_i32(a,uint32(U))
if a5|ae&15==0{goto r
}
*_i32(a,uint32(b)+8)=ae
*_i32(a,uint32(b)+4)=a5
if a4==224{goto aD
}
a6=9237499
aE: *_i32(a,uint32(b))=a6
Fn24486(m,l0,9513017,b)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
f=S
goto c
aD:a6=9196674
goto aE
ax: *_i64(a,uint32(a8))=0
goto ay
az:cW=int32(*_u8(a,uint32(l0)+1075))
if cW&64==0{ah=224
goto t
}
ba= *_i32(a,uint32(l0)+2064)
if ba!=0{goto aF
}
aG:Fn24489(m,l0,9196670,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ=int32(*_u8(a,uint32(e)+64))
ah=cZ
t:c0=1
*_u8(a,uint32(l1))=uint8(c0)
bb=ah
goto aA
aF:cX= *_i32(a,uint32(ba)+4)
if cX<=0{ah=224
goto t
}
goto aG
aB:c2= *_i32(a,uint32(bc)+4)
if c2<=0{goto s
}
goto aC
ad:q=2
goto f
ae: *_i32(a,uint32(l)+16)=be
Fn24486(m,l0,8439484,l+16)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
q=8
goto f
af: *_i32(a,uint32(l)+12)=bh
*_i32(a,uint32(l)+8)=bg
*_i64(a,uint32(l))=0
Fn24486(m,l0,8432218,l)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *_i32(a,uint32(B)+4)
if de!=0{goto aH
}
aI: *_i32(a,uint32(B)+4)=0
q=8
goto f
aH:df= *_i32(a,uint32(B))
dg=0
*_u8(a,uint32(df))=uint8(dg)
goto aI
ag:v=0
dj=m.G0
d=dj-16
m.G0=d
al= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(d)+8)=v
bi=43
if al==v{C=bi
goto u
}
L= *_i64(a,uint32(l0)+328)
aC=4294967296
dk=base.B2i32(uint64(L)<uint64(aC))
if uint64(L)<uint64(aC){goto aJ
}
b8=aC
aK: *_u32(a,uint32(d+12))=uint32(b8)
if dk==0{goto aL
}
aM:bj= *_i32(a,uint32(l0)+1952)
dm=Fn37997(m,bj)
a=m.M
if uint32(dm)<2{goto aN
}
bk=Fn24527(m,bj+1,0,d+8,d+4,3)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if bk!=0{w=bk
x=v
goto g
}
bl= *_i32(a,uint32(d)+4)
if uint32(bl)<65536{goto aO
}
bm=9113910
aP:Fn24486(m,l0,bm,0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
w=3
x=v
g:dF= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[dF].(func(*base.Module,int32))(m,x)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH= *_i32(a,uint32(d)+8)
dI= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[dI].(func(*base.Module,int32))(m,dH)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
C=w
u:m.G0=d+16
if C==0{goto aQ
}
bx=C
aR: *_i32(a,uint32(r)+4)=0
c=bx
goto b
aJ:b8=L
goto aK
aL:if 0<L{C=bi
goto u
}
dl=Fn37997(m,al)
a=m.M
*_i32(a,uint32(d)+12)=dl
goto aM
aO:bn=0
dp= *_i32(a,uint32(d)+12)
n=dp+bl+2
if n==bn{h=bn
goto h
}
am=int32(uint32(n)>>7)
if am!=0{goto aS
}
bo=0
aT:dq=n&127|bo
*_u8(a,uint32(d))=uint8(dq)
if am==0{h=1
goto h
}
an=int32(uint32(n)>>14)
if an!=0{goto aU
}
bp=0
aV:dr=am&127|bp
*_u8(a,uint32(d)+1)=uint8(dr)
if an==0{h=2
goto h
}
ao=int32(uint32(n)>>21)
if ao!=0{goto aW
}
bq=0
aX:ds=an&127|bq
*_u8(a,uint32(d)+2)=uint8(ds)
if ao==0{h=3
goto h
}
if 268435456<=uint32(n){goto aY
}
br=0
aZ:dt=ao&127|br
*_u8(a,uint32(d)+3)=uint8(dt)
h=4
h:if uint32(268435454-h)<uint32(n){goto a0
}
du= *(*int32)(unsafe.Add(a,_consts[114]))
o=m.T0[du].(func(*base.Module,int32)int32)(m,h+n+1)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if o==0{goto a1
}
dw=48
*_u8(a,uint32(o))=uint8(dw)
if h!=0{goto a2
}
a3:bs=h+o
dx= *_i32(a,uint32(d)+4)
dy=int32(uint32(dx)>>8)
*_u8(a,uint32(bs+1))=uint8(dy)
dz= *_i32(a,uint32(d)+4)
*_u8(a,uint32(bs+2))=uint8(dz)
bt=h+3
bu= *_i32(a,uint32(d)+4)
if bu!=0{goto a4
}
a5:dB= *_i32(a,uint32(d)+4)
bv=dB+bt
bw= *_i32(a,uint32(d)+12)
if bw!=0{goto a6
}
a7:dC= *_i32(a,uint32(d)+12)
dD=Fn24916(m,l0,o,dC+bv)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
w=dD
x=o
goto g
aN:bm=9332826
goto aP
aS:bo= -128
goto aT
aU:bp= -128
goto aV
aW:bq= -128
goto aX
aY:br= -128
goto aZ
a0:w=100
x=v
goto g
a1:w=27
x=0
goto g
a2:base.MemoryCopy(m,o+1,d,h)
goto a3
a4:dA= *_i32(a,uint32(d)+8)
base.MemoryCopy(m,bt+o,dA,bu)
goto a5
a6:base.MemoryCopy(m,bv+o,al,bw)
goto a7
aQ:dK=Fn24916(m,l0,24603341,2)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM=1
*_u8(a,uint32(l1))=uint8(dM)
bx=dK
goto aR
ah:as=2
goto al
aj:bC=1
dT= *_i32(a,uint32(y)+8)
*_i32(a,uint32(y)+8)=dT+bC
D=bA+5
aq=int32(uint32(D)>>7)
if aq!=0{goto a8
}
bD=0
a9:dU=bD|D&127
*_u8(a,uint32(g)+4)=uint8(dU)
if aq==0{z=bC
E=2
goto v
}
ar=int32(uint32(D)>>14)
if ar!=0{goto ba
}
bE=0
bb:dV=aq&127|bE
*_u8(a,uint32(g)+5)=uint8(dV)
if ar==0{goto bc
}
*_u8(a,uint32(g)+6)=uint8(ar)
z=3
E=4
v:bF=D+E
dW= *(*int32)(unsafe.Add(a,_consts[114]))
p=m.T0[dW].(func(*base.Module,int32)int32)(m,bF)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if p==0{goto bd
}
dY=130
*_u8(a,uint32(p))=uint8(dY)
if z!=0{goto be
}
bf:dZ= *_i32(a,uint32(y)+8)
bG=8
d0=int32(uint32(dZ)>>(uint(bG)%32))
*_u8(a,uint32(E+p))=uint8(d0)
F=p+z
d1= *_i32(a,uint32(y)+8)
*_u8(a,uint32(F+2))=uint8(d1)
d2= *_i32(a,uint32(g)+8)
d3=int32(uint32(d2)>>(uint(bG)%32))
*_u8(a,uint32(F+3))=uint8(d3)
d4= *_i32(a,uint32(g)+8)
*_u8(a,uint32(F+4))=uint8(d4)
bH=F+5
bI= *_i32(a,uint32(g)+8)
if bI!=0{goto bg
}
bh:d6= *_i32(a,uint32(g)+8)
d7=0
*_u8(a,uint32(bH+d6))=uint8(d7)
d8=Fn24916(m,l0,p,bF)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
G=d8
H=p
goto k
ai:bB=9332826
goto ak
a8:bD= -128
goto a9
ba:bE= -128
goto bb
bc:z=2
E=3
goto v
bd:G=27
H=0
goto k
be:base.MemoryCopy(m,p+1,g+4,z)
goto bf
bg:d5= *_i32(a,uint32(g)+12)
base.MemoryCopy(m,bH,d5,bI)
goto bh
Z:c=2
goto b
aa:c=2
goto b
w:bR=4096
if uint32(bR)<=uint32(au){goto bi
}
bS=au
bj:av=Fn25146(m,l0,b- -64,bS,b+4172)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if av!=0{goto bk
}
eH= *_i32(a,uint32(b)+uint32(_consts[113]))
if eH==0{goto bl
}
ax=l0+1096
Fn25425(m,ax)
a=m.M
fe= *_i64(a,uint32(ax)+8)
*_i64(a,uint32(i)+56)=fe
ff= *_i64(a,uint32(ax))
*_i64(a,uint32(i)+48)=ff
eL= *_i32(a,uint32(b)+uint32(_consts[113]))
bV=Fn25019(m,l0,1,b- -64,eL)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if bV!=0{c=bV
goto b
}
bW= *_i32(a,uint32(i)+32)
bX= *_i32(a,uint32(b)+uint32(_consts[113]))
*_i32(a,uint32(i)+32)=bW-bX
ay=0
if bX!=bW{c=ay
goto b
}
eN= *_i32(a,uint32(l0)+16)
bY=Fn25192(m,eN,8746116)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if bY==0{c=ay
goto b
}
*_i64(a,uint32(bY))=21474836480
c=ay
goto b
ab:em=int32(*_u8(a,uint32(i)+64))
at=em&240
if at!=224{goto bm
}
ev=int32(*_u8(a,uint32(l0)+1075))
if ev&64==0{goto x
}
bQ= *_i32(a,uint32(l0)+2064)
if bQ!=0{goto bn
}
bo:Fn24489(m,l0,9196670,0)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
x:ey=1
*_u8(a,uint32(l1))=uint8(ey)
c=0
goto b
ac:el= *_i32(a,uint32(i)+32)
au=el
goto w
y:if 0<=N{goto bp
}
*_i64(a,uint32(l0)+1232)=0
eB=int32(*_u8(a,uint32(l0)+1564))
eC=eB& -5
*_u8(a,uint32(l0)+1564)=uint8(eC)
bq: *_i64(a,uint32(l0)+120)=N
*_i64(a,uint32(l0)+136)=0
*_i32(a,uint32(i)+32)=I
au=I
goto w
bm:if at!=144{goto br
}
et= *_i32(a,uint32(l0)+16)
bP=Fn25192(m,et,8746116)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if bP==0{goto j
}
*_i32(a,uint32(bP))=4
goto j
br:if at!=48{c=bM
goto b
}
en= *_i32(a,uint32(l0)+16)
bN=Fn25192(m,en,8746116)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if bN!=0{goto bs
}
bt:I= *_i32(a,uint32(i)+36)
ep=int32(*_u8(a,uint32(l0)+1075))
if ep&64==0{goto z
}
bO= *_i32(a,uint32(l0)+2064)
if bO!=0{goto bu
}
bv: *_i32(a,uint32(b)+32)=I
Fn24489(m,l0,8581663,b+32)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
z:N=base.I64_extend_i32_u(I)
b9= *_i64(a,uint32(l0)+752)
if b9==0{goto y
}
if N<=b9{goto y
}
Fn24486(m,l0,9075283,0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
c=63
goto b
bs: *_i32(a,uint32(bN))=6
goto bt
bu:eq= *_i32(a,uint32(bO)+4)
if eq<=0{goto z
}
goto bv
bn:ew= *_i32(a,uint32(bQ)+4)
if ew<=0{goto x
}
goto bo
bp: *_i64(a,uint32(l0)+1232)=N
ez=int32(*_u8(a,uint32(l0)+1564))
eA=ez|4
*_u8(a,uint32(l0)+1564)=uint8(eA)
goto bq
bi:bS=bR
goto bj
bk:if av!=81{c=av
goto b
}
eE=int32(*_u8(a,uint32(l0)+1075))
if eE&64==0{goto bw
}
bT= *_i32(a,uint32(l0)+2064)
if bT==0{goto A
}
eF= *_i32(a,uint32(bT)+4)
if 0<eF{goto A
}
c=81
goto b
bw:c=81
goto b
A:Fn24489(m,l0,9249828,0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
c=81
goto b
bl:aw=18
eI=int32(*_u8(a,uint32(l0)+1075))
if eI&64==0{c=aw
goto b
}
bU= *_i32(a,uint32(l0)+2064)
if bU!=0{goto bx
}
by:Fn24489(m,l0,9039111,0)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
c=aw
goto b
bx:eJ= *_i32(a,uint32(bU)+4)
if eJ<=0{c=aw
goto b
}
goto by
U:c=2
goto b
V: *_i32(a,uint32(b)+16)=b1
Fn24486(m,l0,8439440,b+16)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
c=8
goto b
W:Fn24921(m,l0,3)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
b5=0
e4= *_i32(a,uint32(l0)+16)
b6=Fn25192(m,e4,8746116)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if b6==0{c=b5
goto b
}
*_i64(a,uint32(b6))=21474836480
c=b5
goto b
X:e1= *_i32(a,uint32(J))
e2=0
*_u8(a,uint32(e1))=uint8(e2)
goto Y
S:b7=c
goto T
}
func Fn29350(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var c,bz,ek,el,em,b,en,eo,ai,ep,eq,er,aj,ak,es,bA int32
var bB,bC,bD,et,bE,bF,al,eu,y,N,O,n,o,bG,bH,bI int32
var ev,bJ,bK,ew,bL,bM,ex,ey,ez,eA,bN,bO,eB,g,h,P int32
var am,bP,eC,d,eD,bQ,bR,an,eE,eF,eG,eH,Q,eI,eJ,eK int32
var eL,eM,ao,bS,e,bT,bU,bV,z,A,ap,R,aq,ar,as,at int32
var bW,bX,eN,bY,bZ,b0,b1,eO,b2,b3,eP,eQ,eR,eS,eT,au int32
var eU,b4,eV,b5,eW,eX,b6,b7,eY,b8,b9,av,ca,cb,aw,cc int32
var cd,ax,ce,cf,ay,az,aA,aB,aC,aD,cg,ch,ci,cj,aE,eZ int32
var ck,e0,e1,aF,i,e2,cl,e3,e4,aG,cm,cn,co,e5,e6,e7 int32
var cp,e8,cq,e9,cr,fa,aH,cs,fb,aI,ct,cu,cv,B,C,aJ int32
var S,aK,aL,aM,aN,cw,cx,fc,cy,cz,cA,cB,fd,cC,cD,cE int32
var fe,ff,fg,f,cF,aO,T,U,p,fh,fi,fj,fk,cG,cH,V int32
var fl,cI,fm,aP,cJ,fn,cK,fo,fp,fq,fr,cL,fs,cM,cN,cO int32
var cP,ft,fu,fv,fw,cQ,W,X,fx,cR,fy,aQ,cS,fz,cT,fA int32
var fB,fC,cU,fD,cV,fE,cW,cX,cY,cZ,fF,fG,fH,fI,c0,fJ int32
var c1,Y,q,aR,c2,c3,fK,aS,c4,fL,fM,c5,fN,fO,c6,fP int32
var c7,c8,fQ,fR,fS,fT,fU,r,k,fV,c9,fW,fX,da,db,dc int32
var fY,Z,aT,dd,de,df,D,E,aU,aa,aV,aW,aX,aY,dg,dh int32
var fZ,di,dj,dk,dl,f0,dm,dn,do,f1,f2,f3,dp,dq,s,t int32
var u,aZ,f4,dr,a0,f5,ds,dt,du,dv,F,G,a1,ab,a2,a3 int32
var a4,a5,dw,dx,f6,dy,dz,dA,dB,f7,dC,dD,f8,f9,dE,ga int32
var dF,a6,gb,gc,gd,ge,gf,gg,a7,gh,a8,dG,dH,dI,H,I int32
var a9,ac,ba,bb,bc,bd,dJ,dK,gi,dL,dM,dN,dO,gj,dP,dQ int32
var dR,gk,gl,dS,gm,gn,gp,be,dT,gq,dU,v,ad,gr,gs,bf int32
var gt,gu,gv,bg,bh,dV,dW,dX,J,K,bi,ae,bj,bk,bl,bm int32
var dY,dZ,gw,d0,d1,d2,d3,gx,d4,d5,d6,gy,gz,gA,gB,d7 int32
var d8,gC int32
var bn,j,gD,gE,gF,af,d9,bo,gG,gH,gI,ea,eb,ag,ec,bp int64
var gJ,gK,gL,ed,ee,bq,ef,br,eg,gM,bs,bt,bu,gN,gO,w int64
var l,gP,eh,bv,gQ,x,ah,L,ei,gR,bw,ej,bx,gS,by int64
c=l7
bz=0
ek=m.G0
el=m.G4
if ek-el<65536{goto u
}
em=m.G0
b=em-768
m.G0=b
en= *_i32(a,uint32(l0)+uint32(_consts[115]))
eo=int32(*_u8(a,uint32(en)+77))
ai=int32(*_u8(a,uint32(c)+uint32(_consts[116])))
if 3<=uint32(c){goto v
}
h=bz
P=bz
w:am=255
if h==am{d=am
goto j
}
bP=Fn29358(m,c)
a=m.M
if 5<uint32(bP){d=am
goto j
}
eC=int32(*_u8(a,uint32(h*6+bP)+uint32(_consts[117])))
d=eC
j: *_i32(a,uint32(l1)+uint32(_consts[118]))=0
eD= *_i32(a,uint32(l3))
bQ=int32(*_u8(a,uint32(eD)))
bR= *_i32(a,uint32(l11)+4)
if bR!=0{Q=bR
goto k
}
an=Fn27545(m,l0,c,l1+153028)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
*_i32(a,uint32(l11)+4)=an
if an!=0{Q=an
goto k
}
eF= *_i32(a,uint32(l1)+uint32(_consts[119]))
Fn26098(m,eF,2,9180508,0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH= *_i32(a,uint32(l11)+4)
Q=eH
k:eI= *_i32(a,uint32(l0)+uint32(_consts[120]))
if eI<=l5{goto g
}
eJ= *_i32(a,uint32(l0)+uint32(_consts[121]))
if eJ<=l6{goto g
}
*_u8(a,uint32(l11))=uint8(h)
bn=2147483647
*_i64(a,uint32(b)+360)=bn
eK= *_i32(a,uint32(l0)+uint32(_consts[122]))
eL= *_i32(a,uint32(l2)+16)
eM= *_i32(a,uint32(eK+eL<<2))
*_i32(a,uint32(l1)+uint32(_consts[123]))=l1+l5&31+4484
*_i32(a,uint32(l1)+uint32(_consts[124]))=l6+eM
ao=0
*_u8(a,uint32(b)+432)=uint8(ao)
j=9223372036854775807
*_i64(a,uint32(b)+424)=j
*_i64(a,uint32(b)+416)=j
*_i64(a,uint32(b)+408)=j
*_i64(a,uint32(b)+400)=bn
*_u8(a,uint32(b)+392)=uint8(ao)
*_i64(a,uint32(b)+384)=j
*_i64(a,uint32(b)+376)=j
*_i64(a,uint32(b)+368)=j
*_u8(a,uint32(b)+352)=uint8(ao)
*_i64(a,uint32(b)+344)=j
*_i64(a,uint32(b)+336)=j
*_i64(a,uint32(b)+328)=j
*_i64(a,uint32(b)+320)=bn
bS=b+440
if eo!=0{goto x
}
e=3
y:bT=0
if bT<e{goto z
}
bU=bT
A:bV=l5&31
z=int32(*_u8(a,uint32(c)+uint32(_consts[125])))
A=int32(*_u8(a,uint32(c)+uint32(_consts[126])))
ap=bS
R=l1+248
aq=bU
ar=l1+4344
as=b+536
at=l1+4332
B:if aq!=0{goto C
}
b0=0
b1=base.B2i32(A==b0)
if b1==b0{goto D
}
E:b2=0
b3=base.B2i32(z==b2)
if b3==b2{goto F
}
G:if b1==0{goto H
}
I:if b3==0{goto J
}
K:gD= *_i64(a,uint32(l1)+uint32(_consts[124]))
*_i64(a,uint32(bS)+256)=gD
if c!=6{goto l
}
eR= *_i32(a,uint32(l0)+uint32(_consts[127]))
if eR==0{goto l
}
eS=6
Fn29348(m,l0,l2,l1,l5,l6,eS)
a=m.M
eT= *_i32(a,uint32(l1)+uint32(_consts[128]))
au= *_i32(a,uint32(eT))
eU=int32(*_u16(a,uint32(au)+155))
b4=eU& -8
*_u16(a,uint32(au)+155)=uint16(b4)
eV=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
if eV!=0{goto L
}
M:e0=Fn27436(m,l0,l1,6)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
*_i32(a,uint32(l1)+uint32(_consts[130]))=e0
l:aF=l1+12776
i=int32(uint32(ai)>>1)
e2= *_i32(a,uint32(l1)+uint32(_consts[131]))
cl=0
Fn29354(m,l0,l1,l5,l6,c,cl,cl)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if h==0{f=1
goto d
}
e4=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
if e4!=2{f=1
goto d
}
aG= *_i32(a,uint32(l0)+uint32(_consts[133]))
if aG==0{f=1
goto d
}
if 2<aG{f=1
goto d
}
if 10<=uint32(c){goto N
}
O:e6= *_i32(a,uint32(l0)+uint32(_consts[120]))
if e6<=l5+i{f=1
goto d
}
e7= *_i32(a,uint32(l0)+uint32(_consts[121]))
if e7<=l6+i{f=1
goto d
}
cp=0
*_u8(a,uint32(l11))=uint8(cp)
*_i32(a,uint32(l1)+uint32(_consts[118]))=1
e8= *_i32(a,uint32(l3))
*_u8(a,uint32(e8))=uint8(c)
cq=b+240
base.MemoryCopy(m,cq,b+320,int32(40))
Fn29355(m,l0,l2,l1,l5,l6,b+360,cp,c,Q,cq)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
cr= *_i32(a,uint32(b)+360)
if cr!=2147483647{goto P
}
cs=1
Q:fb=int32(*_u8(a,uint32(b)+392))
aI=b+440
ct=0
if ct<e{goto R
}
cu=ct
S:cv=l5&31
B=int32(*_u8(a,uint32(c)+uint32(_consts[125])))
C=int32(*_u8(a,uint32(c)+uint32(_consts[126])))
aJ=aI
S=l1+248
aK=cu
aL=b+536
aM=l1+4344
aN=l1+4332
T:if aK!=0{goto U
}
cA=0
cB=base.B2i32(C==cA)
if cB==cA{goto V
}
W:cC=0
cD=base.B2i32(B==cC)
if cD==cC{goto X
}
Y:cE= *_i32(a,uint32(aI)+256)
*_i32(a,uint32(l1)+uint32(_consts[124]))=cE
fe= *_i32(a,uint32(aI)+260)
*_i32(a,uint32(l1)+uint32(_consts[123]))=fe
if cB==0{goto Z
}
aa:if cD==0{goto ab
}
ac: *_u8(a,uint32(l11))=uint8(h)
fg= *_i32(a,uint32(l3))
*_u8(a,uint32(fg))=uint8(bQ)
f=cs|base.B2i32(fb!=1)
d:cF=b+408
aO=l11+104
T=0
U=aO
ad:if T==4{goto ae
}
p=Fn26113(m,1,124)
a=m.M
if p!=0{goto af
}
ag: *_i32(a,uint32(U))=p
if p!=0{goto ah
}
fi= *_i32(a,uint32(l1)+uint32(_consts[119]))
Fn26098(m,fi,2,9306008,0)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk= *_i32(a,uint32(U))
cG=fk
ai: *_i32(a,uint32(cG)+120)=T
T=T+1
U=U+4
goto ad
u:base.Wasm_trap_unreachable()
for{}
v:ep= *_i32(a,uint32(l1)+uint32(_consts[134]))
eq=int32(*_i8(a,uint32(ep+l6)))
er=int32(*_u8(a,uint32(c)+uint32(_consts[135])))
aj=1
ak=er-aj
es=int32(*_i8(a,uint32(l1+224+l5&31)+uint32(_consts[136])))
bA=2
bB=255
bC= *_i32(a,uint32(l0)+uint32(_consts[120]))
if bC<=l5{g=bB
goto b
}
bD= *_i32(a,uint32(l0)+uint32(_consts[121]))
if bD<=l6{g=bB
goto b
}
et= *_i32(a,uint32(l0)+uint32(_consts[137]))
bE= *_i32(a,uint32(l0)+uint32(_consts[138]))
bF=2
al=et+bE*l5<<(uint(bF)%32)+l6<<(uint(bF)%32)
eu= *_i32(a,uint32(al))
y=int32(*_u8(a,uint32(eu)))
if c==y{goto aj
}
N=int32(*_u8(a,uint32(y)+uint32(_consts[116])))
O=int32(*_u8(a,uint32(y)+uint32(_consts[139])))
n=int32(*_u8(a,uint32(c)+uint32(_consts[116])))
o=int32(*_u8(a,uint32(c)+uint32(_consts[139])))
if uint32(c)<4{goto h
}
bG=int32(uint32(n)>>1)
if bC<=bG+l5{goto h
}
bH=int32(uint32(o)>>1)
if bD<=bH+l6{goto h
}
bI= *_i32(a,uint32(al+bH*bE<<2))
if n==N{goto ak
}
bK= *_i32(a,uint32(al+bG<<2))
if o==O{goto al
}
bM=3
if N<<1!=n{g=bM
goto b
}
if O<<1!=o{g=bM
goto b
}
ex=int32(*_u8(a,uint32(bI)))
ey=int32(*_u8(a,uint32(ex)+uint32(_consts[116])))
if n==ey{goto am
}
ez=int32(*_u8(a,uint32(bK)))
eA=int32(*_u8(a,uint32(ez)+uint32(_consts[139])))
if eA==o{goto an
}
bN=3
ao:g=bN
b:h=g&255
P=int32(uint32(eq)>>(uint(ak)%32))&aj|int32(uint32(es)>>(uint(ak)%32))<<(uint(aj)%32)&bA|ak<<(uint(bA)%32)
goto w
aj:g=0
goto b
h:if uint32(N)<uint32(n){goto ap
}
bO=0
aq:eB=int32(*_u8(a,uint32(base.B2i32(uint32(O)<uint32(o))|bO)+uint32(_consts[140])))
g=eB
goto b
ak:if o==O<<2{goto ar
}
ev=int32(*_u8(a,uint32(bI)))
if ev==y{goto as
}
bJ=5
at:g=bJ
goto b
ar:g=8
goto b
as:bJ=1
goto at
al:if n==N<<2{goto au
}
ew=int32(*_u8(a,uint32(bK)))
if ew==y{goto av
}
bL=7
aw:g=bL
goto b
au:g=9
goto b
av:bL=2
goto aw
am:g=4
goto b
an:bN=6
goto ao
ap:bO=2
goto aq
a:return
g:m.G0=b+768
return
x:e=1
goto y
z:bU=e
goto A
C:bW= *_i32(a,uint32(R-4))
bX=int32(uint32(A)>>(uint(bW)%32))
if bX!=0{goto ax
}
ay:bY= *_i32(a,uint32(R))
bZ=int32(uint32(z)>>(uint(bY)%32))
if bZ!=0{goto az
}
aA:ap=ap+A
R=R+1336
aq=aq-1
ar=ar+32
as=z+as
at=at+4
goto B
ax:eN= *_i32(a,uint32(at))
base.MemoryCopy(m,ap,eN+l6>>(uint(bW)%32),bX)
goto ay
az:base.MemoryCopy(m,as,ar+int32(uint32(bV)>>(uint(bY)%32)),bZ)
goto aA
D:eO= *_i32(a,uint32(l1)+uint32(_consts[134]))
base.MemoryCopy(m,b+632,eO+l6,A)
goto E
F:base.MemoryCopy(m,b+664,l1+bV+4444,z)
goto G
H:eP= *_i32(a,uint32(l1)+uint32(_consts[124]))
base.MemoryCopy(m,b+704,eP,A)
goto I
J:eQ= *_i32(a,uint32(l1)+uint32(_consts[123]))
base.MemoryCopy(m,b+736,eQ,z)
goto K
L:b5=0
eW= *_i32(a,uint32(l0)+uint32(_consts[127]))
if eW==b5{goto aB
}
ck=b5
aC:Fn27462(m,l0,l1,ck,0)
a=m.M
goto M
aB:eX=int32(*_u8(a,uint32(l0)+uint32(_consts[141])))
if eX!=0{goto aD
}
b6=253708
aE:b7= *_i32(a,uint32(l0+b6))
if b7!=0{goto aF
}
aE=0
aG:eZ=b4|aE
*_u16(a,uint32(au)+155)=uint16(eZ)
ck=aE
goto aC
aD:b6=442776
goto aE
aF:eY= *_i32(a,uint32(l0)+uint32(_consts[120]))
b8=eY-l5
b9=int32(*(*uint8)(unsafe.Add(a,_consts[142])))
if b8<b9{goto aH
}
av=b9
aI:ca=0
if ca<av{goto aJ
}
cb=ca
aK:aw= *_i32(a,uint32(l0)+uint32(_consts[121]))
cc=aw-l6
cd=int32(*(*uint8)(unsafe.Add(a,_consts[143])))
if cc<cd{goto aL
}
ax=cd
aM:ce=0
if ce<ax{goto aN
}
cf=ce
aO:ay=8
az=b7+l5*aw+l6
aA=0
aP:if aA!=cb{goto aQ
}
aE=ay&7
goto aG
aH:av=b8
goto aI
aJ:cb=av
goto aK
aL:ax=cc
goto aM
aN:cf=ax
goto aO
aQ:aB=ay
aC=az
aD=cf
aR:if aD==0{ay=aB
az=az+aw
aA=aA+1
goto aP
}
cg=aB&255
ch=int32(*_u8(a,uint32(aC)))
if uint32(cg)<uint32(ch){goto aS
}
ci=ch
aT:cj=1
aB=ci
aC=aC+cj
aD=aD-cj
goto aR
aS:ci=cg
goto aT
N:if aG!=2{f=1
goto d
}
if c!=12{f=1
goto d
}
cm= *_i32(a,uint32(l0)+uint32(_consts[144]))
cn= *_i32(a,uint32(l0)+uint32(_consts[145]))
if cm<cn{goto aU
}
co=cn
aV:if co<360{f=1
goto d
}
e5= *_i32(a,uint32(l0)+uint32(_consts[146]))
if e5<191{f=1
goto d
}
goto O
aU:co=cm
goto aV
P:gE= *_i64(a,uint32(b)+368)
fa= *_i32(a,uint32(aF+P*40))
aH=fa+cr
*_i32(a,uint32(b)+360)=aH
gF=int64(*_i32(a,uint32(l1)+uint32(_consts[131])))
*_i64(a,uint32(b)+376)=gE<<7+(gF*base.I64_extend_i32_s(aH)+256)>>9
cs=base.B2i32(aH==2147483647)
goto Q
R:cu=e
goto S
U:cw= *_i32(a,uint32(S-4))
cx=int32(uint32(C)>>(uint(cw)%32))
if cx!=0{goto aW
}
aX:cy= *_i32(a,uint32(S))
cz=int32(uint32(B)>>(uint(cy)%32))
if cz!=0{goto aY
}
aZ:aJ=aJ+C
S=S+1336
aK=aK-1
aL=B+aL
aM=aM+32
aN=aN+4
goto T
aW:fc= *_i32(a,uint32(aN))
base.MemoryCopy(m,fc+l6>>(uint(cw)%32),aJ,cx)
goto aX
aY:base.MemoryCopy(m,aM+int32(uint32(cv)>>(uint(cy)%32)),aL,cz)
goto aZ
V:fd= *_i32(a,uint32(l1)+uint32(_consts[134]))
base.MemoryCopy(m,fd+l6,b+632,C)
goto W
X:base.MemoryCopy(m,l1+cv+4444,b+664,B)
goto Y
Z:base.MemoryCopy(m,cE,b+704,C)
goto aa
ab:ff= *_i32(a,uint32(l1)+uint32(_consts[123]))
base.MemoryCopy(m,ff,b+736,B)
goto ac
f:k=2147483647
if r!=k{goto a0
}
a1:w=9223372036854775807
fW=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
if fW!=2{v=k
x=w
goto e
}
if uint32(c)<4{v=k
x=w
goto e
}
if h==3{v=k
x=w
goto e
}
fX= *_i32(a,uint32(l0)+uint32(_consts[133]))
if fX<3{v=k
x=w
goto e
}
da= *_i32(a,uint32(l0)+uint32(_consts[120]))
if base.B2i32(da<=l5+ai)&base.B2i32(l5+i!=da)!=0{v=k
x=w
goto e
}
db= *_i32(a,uint32(l0)+uint32(_consts[121]))
if db<=l6+ai{goto a2
}
a3:dc=Fn29358(m,c)
a=m.M
if 5<uint32(dc){Z=255
goto a4
}
fY=int32(*_u8(a,uint32(dc)+uint32(_consts[147])))
Z=fY
a4:aT=b+440
dd=0
if dd<e{goto a5
}
de=dd
a6:df=l5&31
D=int32(*_u8(a,uint32(c)+uint32(_consts[125])))
E=int32(*_u8(a,uint32(c)+uint32(_consts[126])))
aU=aT
aa=l1+248
aV=de
aW=b+536
aX=l1+4344
aY=l1+4332
a7:if aV!=0{goto a8
}
dk=0
dl=base.B2i32(E==dk)
if dl==dk{goto a9
}
ba:dm=0
dn=base.B2i32(D==dm)
if dn==dm{goto bb
}
bc:do= *_i32(a,uint32(aT)+256)
*_i32(a,uint32(l1)+uint32(_consts[124]))=do
f1= *_i32(a,uint32(aT)+260)
*_i32(a,uint32(l1)+uint32(_consts[123]))=f1
if dl==0{goto bd
}
be:if dn==0{goto bf
}
bg:f3=3
*_u8(a,uint32(l11))=uint8(f3)
dp=aF+P*40
dq=0
s=dq
l=0
t=dq
u=aO
bh:if s!=4{goto bi
}
dT=2147483647
if t==dT{ad=dT
ah=l
L=9223372036854775807
goto i
}
gQ=int64(*_i32(a,uint32(l1)+uint32(_consts[131])))
gq= *_i32(a,uint32(dp)+12)
dU=gq+t
ad=dU
ah=l
L=l<<7+(gQ*base.I64_extend_i32_s(dU)+256)>>9
i:ei= *_i64(a,uint32(b)+416)
if ei<L{goto bj
}
bf=ad
bw=ah
ej=L
bk:bx= *_i64(a,uint32(b)+376)
if bx==9223372036854775807{bg=bf
by=bw
goto m
}
if ej<=bx-bx>>9{bg=bf
by=bw
goto m
}
gt= *_i32(a,uint32(l3))
*_u8(a,uint32(gt))=uint8(c)
if 3<=uint32(c){goto bl
}
bm:gS= *_i64(a,uint32(b)+368)
gv= *_i32(a,uint32(b)+360)
bg=gv
by=gS
m:bh=b+440
dV=0
if dV<e{goto bn
}
dW=dV
bo:dX=l5&31
J=int32(*_u8(a,uint32(c)+uint32(_consts[125])))
K=int32(*_u8(a,uint32(c)+uint32(_consts[126])))
bi=bh
ae=l1+248
bj=dW
bk=b+536
bl=l1+4344
bm=l1+4332
bp:if bj!=0{goto bq
}
d2=0
d3=base.B2i32(K==d2)
if d3==d2{goto br
}
bs:d4=0
d5=base.B2i32(J==d4)
if d5==d4{goto bt
}
bu:d6= *_i32(a,uint32(bh)+256)
*_i32(a,uint32(l1)+uint32(_consts[124]))=d6
gy= *_i32(a,uint32(bh)+260)
*_i32(a,uint32(l1)+uint32(_consts[123]))=gy
if d3==0{goto bv
}
bw:if d5==0{goto bx
}
by:if l10!=0{goto bz
}
bA: *_i32(a,uint32(l8))=bg
*_i64(a,uint32(l9))=by
*_i32(a,uint32(l1)+uint32(_consts[131]))=e2
goto g
c:fU= *_i32(a,uint32(b)+400)
r=fU
goto f
n:fT=0
*_u8(a,uint32(b)+432)=uint8(fT)
bu=9223372036854775807
*_i64(a,uint32(b)+424)=bu
*_i64(a,uint32(b)+416)=bu
*_i64(a,uint32(b)+408)=bu
*_i64(a,uint32(b)+400)=2147483647
goto c
bB:fS=0
*_u8(a,uint32(b)+432)=uint8(fS)
bt=9223372036854775807
*_i64(a,uint32(b)+424)=bt
*_i64(a,uint32(b)+416)=bt
*_i64(a,uint32(b)+408)=bt
*_i64(a,uint32(b)+400)=2147483647
goto c
bC:fR=0
*_u8(a,uint32(b)+432)=uint8(fR)
bs=9223372036854775807
*_i64(a,uint32(b)+424)=bs
*_i64(a,uint32(b)+416)=bs
*_i64(a,uint32(b)+408)=bs
*_i64(a,uint32(b)+400)=2147483647
goto c
bD:c7=40
c8=b+c7
base.MemoryCopy(m,c8,b+320,c7)
Fn29355(m,l0,l2,l1,l5,l6,b+400,0,c,Q,c8)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
goto c
bE:if f==0{goto bF
}
ef=0
*_i64(a,uint32(cF))=ef
*_i64(a,uint32(cF)+8)=ef
c1=0
*_i32(a,uint32(b)+400)=c1
Y=b+288
q=c1
aR=aO
bG:if q==4{goto c
}
c2=int32(uint32(q)>>1)*i
c3=c2+l5
fK= *_i32(a,uint32(l0)+uint32(_consts[120]))
if fK<=c3{goto o
}
if q&1!=0{goto bH
}
aS=0
bI:c4=aS+l6
fL= *_i32(a,uint32(l0)+uint32(_consts[121]))
if fL<=c4{goto o
}
br=0
*_i64(a,uint32(Y))=br
*_i64(a,uint32(Y)+8)=br
*_i64(a,uint32(Y)+16)=br
*_i32(a,uint32(b)+280)=0
fM= *_i32(a,uint32(l0)+uint32(_consts[138]))
c5=2
fN= *_i32(a,uint32(aR))
Fn29350(m,l0,l1,l2,l3+fM*c2<<(uint(c5)%32)+aS<<(uint(c5)%32),l4,c3,c4,d,b+280,Y,base.B2i32(q!=3),fN)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
c6= *_i32(a,uint32(b)+280)
if c6==2147483647{goto n
}
eg= *_i64(a,uint32(b)+288)
if eg==9223372036854775807{goto n
}
fP= *_i32(a,uint32(b)+400)
*_i32(a,uint32(b)+400)=fP+c6
gM= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+408)=gM+eg
o:q=q+1
aR=aR+4
goto bG
bJ:if f==0{goto bB
}
W=l11+16
X=0
bK:if X==8{goto bL
}
cZ=Fn27545(m,l0,d,l1+153028)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
*_i32(a,uint32(X+W))=cZ
if cZ==0{goto bM
}
bN:X=X+4
goto bK
bO:if f==0{goto bC
}
cH=l11+8
V=0
bP:if V==8{goto bQ
}
cP=Fn27545(m,l0,d,l1+153028)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
*_i32(a,uint32(V+cH))=cP
if cP==0{goto bR
}
bS:V=V+4
goto bP
ae:switch h{case 0:goto bD
case 1:goto bO
case 2:goto bJ
case 3:goto bE
default:goto c
}
af: *_u8(a,uint32(p)+1)=uint8(d)
fh=0
*_u8(a,uint32(p))=uint8(fh)
goto ag
ah:cG=p
goto ai
p: *_i64(a,uint32(b)+416)=eb
*_i64(a,uint32(b)+408)=ea
*_i32(a,uint32(b)+400)=cQ
goto c
bT:gG= *_i64(a,uint32(b)+408)
fw= *_i32(a,uint32(b)+400)
gH= *_i64(a,uint32(b)+416)
gI= *_i64(a,uint32(b)+296)
cQ=fw+cN
ea=gG+d9
eb=gH+gI
goto p
bQ:fl= *_i32(a,uint32(cH))
cI=b+120
base.MemoryCopy(m,cI,b+320,int32(40))
Fn29355(m,l0,l2,l1,l5,l6,b+400,1,d,fl,cI)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
aP= *_i32(a,uint32(b)+400)
if uint32(c)<3{r=aP
goto f
}
if aP==2147483647{r=aP
goto f
}
cJ=l5+i
fn= *_i32(a,uint32(l0)+uint32(_consts[120]))
if fn<=cJ{goto c
}
af=0
*_i64(a,uint32(b)+288)=af
*_i64(a,uint32(b)+296)=af
*_i64(a,uint32(b)+304)=af
cK=1
*_u8(a,uint32(b)+312)=uint8(cK)
*_i64(a,uint32(b)+280)=af
fo= *_i32(a,uint32(l11+8))
Fn27576(m,l0,l1,fo,l5,l6,d,cK)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
Fn29356(m,l0,l2,l1,l4,1,d)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
fr= *_i32(a,uint32(l11)+12)
cL=b+80
base.MemoryCopy(m,cL,b+320,int32(40))
Fn29355(m,l0,l2,l1,cJ,l6,b+280,1,d,fr,cL)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
cM=2147483647
cN= *_i32(a,uint32(b)+280)
if cN!=cM{goto bU
}
bV:cO=0
*_u8(a,uint32(b)+432)=uint8(cO)
bo=9223372036854775807
*_i64(a,uint32(b)+424)=bo
*_i32(a,uint32(b)+404)=cO
cQ=cM
ea=bo
eb=bo
goto p
bU:d9= *_i64(a,uint32(b)+288)
if d9!=9223372036854775807{goto bT
}
goto bV
bR:fu= *_i32(a,uint32(l1)+uint32(_consts[119]))
Fn26098(m,fu,2,9180508,0)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto bS
q: *_i64(a,uint32(b)+416)=ee
*_i64(a,uint32(b)+408)=ed
*_i32(a,uint32(b)+400)=c0
goto c
bW:gJ= *_i64(a,uint32(b)+408)
fI= *_i32(a,uint32(b)+400)
gK= *_i64(a,uint32(b)+416)
gL= *_i64(a,uint32(b)+296)
c0=fI+cX
ed=gJ+ec
ee=gK+gL
goto q
bL:fx= *_i32(a,uint32(W))
cR=b+200
base.MemoryCopy(m,cR,b+320,int32(40))
Fn29355(m,l0,l2,l1,l5,l6,b+400,2,d,fx,cR)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
aQ= *_i32(a,uint32(b)+400)
if uint32(c)<3{r=aQ
goto f
}
if aQ==2147483647{r=aQ
goto f
}
cS=l6+i
fz= *_i32(a,uint32(l0)+uint32(_consts[121]))
if fz<=cS{goto c
}
ag=0
*_i64(a,uint32(b)+288)=ag
*_i64(a,uint32(b)+296)=ag
*_i64(a,uint32(b)+304)=ag
cT=1
*_u8(a,uint32(b)+312)=uint8(cT)
*_i64(a,uint32(b)+280)=ag
fA= *_i32(a,uint32(W))
Fn27576(m,l0,l1,fA,l5,l6,d,cT)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
Fn29356(m,l0,l2,l1,l4,1,d)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
cU=2
fD= *_i32(a,uint32(W+base.B2i32(3<uint32(c))<<(uint(cU)%32)))
cV=b+160
base.MemoryCopy(m,cV,b+320,int32(40))
Fn29355(m,l0,l2,l1,l5,cS,b+280,cU,d,fD,cV)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
cW=2147483647
cX= *_i32(a,uint32(b)+280)
if cX!=cW{goto bX
}
bY:cY=0
*_u8(a,uint32(b)+432)=uint8(cY)
bp=9223372036854775807
*_i64(a,uint32(b)+424)=bp
*_i32(a,uint32(b)+404)=cY
c0=cW
ed=bp
ee=bp
goto q
bX:ec= *_i64(a,uint32(b)+288)
if ec!=9223372036854775807{goto bW
}
goto bY
bM:fG= *_i32(a,uint32(l1)+uint32(_consts[119]))
Fn26098(m,fG,2,9180508,0)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
goto bN
bF:fJ=0
*_u8(a,uint32(b)+432)=uint8(fJ)
bq=9223372036854775807
*_i64(a,uint32(b)+424)=bq
*_i64(a,uint32(b)+416)=bq
*_i64(a,uint32(b)+408)=bq
*_i64(a,uint32(b)+400)=2147483647
goto c
bH:aS=i
goto bI
a0:fV= *_i32(a,uint32(aF+P*40+h<<2))
c9=fV+r
*_i32(a,uint32(b)+400)=c9
gN= *_i64(a,uint32(b)+408)
gO=int64(*_i32(a,uint32(l1)+uint32(_consts[131])))
*_i64(a,uint32(b)+416)=gN<<7+(gO*base.I64_extend_i32_s(c9)+256)>>9
goto a1
e:ad=v
ah=9223372036854775807
L=x
goto i
a2:if l6+i!=db{ad=k
ah=9223372036854775807
L=w
goto i
}
goto a3
a5:de=e
goto a6
a8:dg= *_i32(a,uint32(aa-4))
dh=int32(uint32(E)>>(uint(dg)%32))
if dh!=0{goto bZ
}
b0:di= *_i32(a,uint32(aa))
dj=int32(uint32(D)>>(uint(di)%32))
if dj!=0{goto b1
}
b2:aU=aU+E
aa=aa+1336
aV=aV-1
aW=D+aW
aX=aX+32
aY=aY+4
goto a7
bZ:fZ= *_i32(a,uint32(aY))
base.MemoryCopy(m,fZ+l6>>(uint(dg)%32),aU,dh)
goto b0
b1:base.MemoryCopy(m,aX+int32(uint32(df)>>(uint(di)%32)),aW,dj)
goto b2
a9:f0= *_i32(a,uint32(l1)+uint32(_consts[134]))
base.MemoryCopy(m,f0+l6,b+632,E)
goto ba
bb:base.MemoryCopy(m,l1+df+4444,b+664,D)
goto bc
bd:base.MemoryCopy(m,do,b+704,E)
goto be
bf:f2= *_i32(a,uint32(l1)+uint32(_consts[123]))
base.MemoryCopy(m,f2,b+736,D)
goto bg
r:v=2147483647
x=9223372036854775807
goto e
bi:aZ=int32(uint32(s)>>1)*i+l5
f4= *_i32(a,uint32(l0)+uint32(_consts[120]))
if f4<=aZ{bv=l
be=t
goto s
}
if s&1!=0{goto b3
}
dr=0
b4:a0=dr+l6
f5= *_i32(a,uint32(l0)+uint32(_consts[121]))
if f5<=a0{bv=l
be=t
goto s
}
ds=b+440
dt=0
if dt<e{goto b5
}
du=dt
b6:dv=l5&31
F=int32(*_u8(a,uint32(c)+uint32(_consts[125])))
G=int32(*_u8(a,uint32(c)+uint32(_consts[126])))
a1=ds
ab=l1+248
a2=du
a3=l1+4344
a4=b+536
a5=l1+4332
b7:if a2!=0{goto b8
}
dA=0
dB=base.B2i32(G==dA)
if dB==dA{goto b9
}
ca:dC=0
dD=base.B2i32(F==dC)
if dD==dC{goto cb
}
cc:if dB==0{goto cd
}
ce:if dD==0{goto cf
}
cg:gP= *_i64(a,uint32(l1)+uint32(_consts[124]))
*_i64(a,uint32(ds)+256)=gP
dE= *_i32(a,uint32(u))
ga=0
*_u8(a,uint32(dE))=uint8(ga)
dF= *_i32(a,uint32(dE)+4)
if dF!=0{a7=dF
goto t
}
a6=Fn27545(m,l0,Z,l1+153028)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc= *_i32(a,uint32(u))
*_i32(a,uint32(gc)+4)=a6
if a6!=0{a7=a6
goto t
}
gd= *_i32(a,uint32(l1)+uint32(_consts[119]))
Fn26098(m,gd,2,9180508,0)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
gf= *_i32(a,uint32(u))
gg= *_i32(a,uint32(gf)+4)
a7=gg
t:base.MemoryCopy(m,b,b+320,int32(40))
Fn29355(m,l0,l2,l1,aZ,a0,b+280,3,Z,a7,b)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
a8=b+440
dG=0
if dG<e{goto ch
}
dH=dG
ci:dI=l5&31
H=int32(*_u8(a,uint32(c)+uint32(_consts[125])))
I=int32(*_u8(a,uint32(c)+uint32(_consts[126])))
a9=a8
ac=l1+248
ba=dH
bb=b+536
bc=l1+4344
bd=l1+4332
cj:if ba!=0{goto ck
}
dN=0
dO=base.B2i32(I==dN)
if dO==dN{goto cl
}
cm:dP=0
dQ=base.B2i32(H==dP)
if dQ==dP{goto cn
}
co:dR= *_i32(a,uint32(a8)+256)
*_i32(a,uint32(l1)+uint32(_consts[124]))=dR
gk= *_i32(a,uint32(a8)+260)
*_i32(a,uint32(l1)+uint32(_consts[123]))=gk
if dO==0{goto cp
}
cq:if dQ==0{goto cr
}
cs:dS= *_i32(a,uint32(b)+280)
if dS==2147483647{goto r
}
eh= *_i64(a,uint32(b)+288)
if eh==9223372036854775807{goto r
}
if s!=3{goto ct
}
cu:gp= *_i32(a,uint32(dp))
bv=l+eh
be=dS+t+gp
s:s=s+1
l=bv
t=be
u=u+4
goto bh
b3:dr=i
goto b4
b5:du=e
goto b6
b8:dw= *_i32(a,uint32(ab-4))
dx=int32(uint32(G)>>(uint(dw)%32))
if dx!=0{goto cv
}
cw:dy= *_i32(a,uint32(ab))
dz=int32(uint32(F)>>(uint(dy)%32))
if dz!=0{goto cx
}
cy:a1=a1+G
ab=ab+1336
a2=a2-1
a3=a3+32
a4=F+a4
a5=a5+4
goto b7
cv:f6= *_i32(a,uint32(a5))
base.MemoryCopy(m,a1,f6+l6>>(uint(dw)%32),dx)
goto cw
cx:base.MemoryCopy(m,a4,a3+int32(uint32(dv)>>(uint(dy)%32)),dz)
goto cy
b9:f7= *_i32(a,uint32(l1)+uint32(_consts[134]))
base.MemoryCopy(m,b+632,f7+l6,G)
goto ca
cb:base.MemoryCopy(m,b+664,l1+dv+4444,F)
goto cc
cd:f8= *_i32(a,uint32(l1)+uint32(_consts[124]))
base.MemoryCopy(m,b+704,f8,G)
goto ce
cf:f9= *_i32(a,uint32(l1)+uint32(_consts[123]))
base.MemoryCopy(m,b+736,f9,F)
goto cg
ch:dH=e
goto ci
ck:dJ= *_i32(a,uint32(ac-4))
dK=int32(uint32(I)>>(uint(dJ)%32))
if dK!=0{goto cz
}
cA:dL= *_i32(a,uint32(ac))
dM=int32(uint32(H)>>(uint(dL)%32))
if dM!=0{goto cB
}
cC:a9=a9+I
ac=ac+1336
ba=ba-1
bb=H+bb
bc=bc+32
bd=bd+4
goto cj
cz:gi= *_i32(a,uint32(bd))
base.MemoryCopy(m,gi+l6>>(uint(dJ)%32),a9,dK)
goto cA
cB:base.MemoryCopy(m,bc+int32(uint32(dI)>>(uint(dL)%32)),bb,dM)
goto cC
cl:gj= *_i32(a,uint32(l1)+uint32(_consts[134]))
base.MemoryCopy(m,gj+l6,b+632,I)
goto cm
cn:base.MemoryCopy(m,l1+dI+4444,b+664,H)
goto co
cp:base.MemoryCopy(m,dR,b+704,I)
goto cq
cr:gl= *_i32(a,uint32(l1)+uint32(_consts[123]))
base.MemoryCopy(m,gl,b+736,H)
goto cs
ct:gm= *_i32(a,uint32(u))
Fn29357(m,l0,l1,l2,l4,aZ,a0,0,Z,gm)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
goto cu
bj:gr= *_i32(a,uint32(l3))
*_u8(a,uint32(gr))=uint8(bQ)
if 3<=uint32(c){goto cD
}
cE:gR= *_i64(a,uint32(b)+408)
gs= *_i32(a,uint32(b)+400)
bf=gs
bw=gR
ej=ei
goto bk
cD: *_u8(a,uint32(l11))=uint8(h)
goto cE
bl:gu=0
*_u8(a,uint32(l11))=uint8(gu)
goto bm
bn:dW=e
goto bo
bq:dY= *_i32(a,uint32(ae-4))
dZ=int32(uint32(K)>>(uint(dY)%32))
if dZ!=0{goto cF
}
cG:d0= *_i32(a,uint32(ae))
d1=int32(uint32(J)>>(uint(d0)%32))
if d1!=0{goto cH
}
cI:bi=bi+K
ae=ae+1336
bj=bj-1
bk=J+bk
bl=bl+32
bm=bm+4
goto bp
cF:gw= *_i32(a,uint32(bm))
base.MemoryCopy(m,gw+l6>>(uint(dY)%32),bi,dZ)
goto cG
cH:base.MemoryCopy(m,bl+int32(uint32(dX)>>(uint(d0)%32)),bk,d1)
goto cI
br:gx= *_i32(a,uint32(l1)+uint32(_consts[134]))
base.MemoryCopy(m,gx+l6,b+632,K)
goto bs
bt:base.MemoryCopy(m,l1+dX+4444,b+664,J)
goto bu
bv:base.MemoryCopy(m,d6,b+704,K)
goto bw
bx:gz= *_i32(a,uint32(l1)+uint32(_consts[123]))
base.MemoryCopy(m,gz,b+736,J)
goto by
bz:gA= *_i32(a,uint32(l0)+uint32(_consts[115]))
gB=int32(*_u8(a,uint32(gA)+28))
if gB==c{goto cJ
}
d8=1
cK:Fn29357(m,l0,l1,l2,l4,l5,l6,d8,c,l11)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
goto bA
cJ:d7=0
*_i32(a,uint32(l1)+uint32(_consts[148]))=d7
d8=d7
goto cK
}
func Fn30134(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,ex,b,R,S,aE,h,i,d,s,bL,ey,ez,T,bM,eA int32
var e,eB,bN,A,bO,aF,aG,bP,bQ,bR,bS,bT,bU,bV,aH,aI int32
var bW,bX,U,bY,bZ,b0,b1,b2,b3,b4,b5,eC,k,b6,c,n int32
var V,b7,o,aJ,aK,b8,aL,b9,ca,B,cb,cc,cd,aM,C,ce int32
var cf,aN,W,aO,X,cg,aP,aQ,ch,aR,ci,aS,D,cj,ck,cl int32
var cm,j,cn,r,t,co,Y,aT,aU,aV,cp,cq,cr,cs,Z,ct int32
var cu,cv,aW,u,v,aa,aX,aY,cw,cx,E,cy,aZ,cz,cA,cB int32
var F,cC,cD,cE,cF,a0,cG,a1,eD,eE,a2,cH,cI,ab,ac,ad int32
var cJ,cK,cL,eF,cM,eG,eH,eI,cN,cO,eJ,eK,ae,af,ag,cP int32
var cQ,eL,cR,eM,eN,eO,cS,cT,cU,cV,a3,G,eP,ah,eQ,cW int32
var eR,eS,cX,eT,eU,cY,eV,eW,a4,cZ,ai,c0,eX,eY,c1,c2 int32
var c3,w,c4,c5,c6,eZ,x,c7,c8,c9,da,db,aj,dc,a5,a6 int32
var ak,e0,al,H,e1,e2,e3,a7,dd,de,a8,e4,a9,df,dg,dh int32
var ba,di,am,e5,an,e6,e7,e8,bb,dj,e9,dk,p,ao,bc,dl int32
var bd,be,bf,fa,I,bg,dm,J,K,dn,bh,do,bi,dp,dq,dr int32
var ds,dt,du,dv,dw,fb,dx,dy,bj,dz,dA,dB,ap,dC,bk,dD int32
var L,bl,bm,dE,f,fc,dF,fd,bn,fe,dG,dH,ff,dI,dJ,fg int32
var dK,dL,fh,dM,dN,fi,dO,dP,fj,dQ,dR,fk,dS,dT,fl,dU int32
var dV,fm,dW,dX,fn,dY,dZ,fo,d0,d1,fp,d2,d3,fq,d4,aq int32
var fr,d5,bo,d6,d7,y,d8,d9,N,ea,eb,fs,ft,O,ec,q int32
var ed,fu,P,z,bp,bq,ee,br,fv,fw,fx,fy,fz,ar,ef,eg int32
var l,fA,fB,fC,fD,fE,bs,as,bt,at,bu,bv,au,bw,fF,bx int32
var by,bz,bA,bB,bC,Q,av,aw,ax,ay,eh int32
var bD,bE,fG,ei,bF,ej,ek,el,bG,fH,em,az,aA,fI,fJ,fK int64
var fL,aB,fM int64
var bH,bI,aC,bJ,en,fN,fO,fP,fQ,eo,fR,ep,fS,eq,fT,fU float64
var er,bK,es,fV,et,fW,eu,ev,aD,fX,fY,ew,fZ float64
_=fr
g=0
bD=0
ex=m.G0
b=ex-496
m.G0=b
R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+48)
aE= *_i32(a,uint32(R)+8)
h= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(h)+12)
d= *_i32(a,uint32(h)+8)
s= *_i32(a,uint32(R)+56)
bL= *_i32(a,uint32(R)+52)
*_i64(a,uint32(b)+8)=bD
if 101<=uint32(s){goto r
}
if 2<=uint32(S){goto s
}
bE=1
T=d*i
bM=0
fG=base.I64_div_u_s(int64(2147418112),bE)
ei=base.I64_extend_i32_u(T)
if 4294967295<uint64(bE*ei){e=bM
goto d
}
if uint64(fG)<uint64(ei){e=bM
goto d
}
eA=Fn38022(m,T*base.I32_wrap_i64(bE))
a=m.M
e=eA
d:if e==0{goto t
}
bN= *_i32(a,uint32(h)+36)
A= *_i32(a,uint32(h)+40)
if i<=0{goto e
}
bO=i&3
if bO==0{goto u
}
aF=bN
aG=e
bP=bO
v:if d!=0{goto w
}
x:bQ=aG+d
bR=aF+A
bS=bP-1
if bS!=0{aF=bR
aG=bQ
bP=bS
goto v
}
bT=bR
bU=bQ
bV=i& -4
y:if uint32(i)<4{goto e
}
aH=bT
aI=bU
bW=bV+4
z:bX=0
U=base.B2i32(d==bX)
if U==bX{goto A
}
B:bY=aH+A
bZ=aI+d
if U==0{goto C
}
D:b0=bY+A
b1=bZ+d
if U==0{goto E
}
F:b2=b0+A
b3=b1+d
if U==0{goto G
}
H:b4=4
b5=bW-b4
if b4<b5{aH=b2+A
aI=b3+d
bW=b5
goto z
}
e:if 99<s{goto f
}
if uint32(s)<=70{goto I
}
k=s<<3-544
J:b6=b+8
c=m.G0
n=c+ -8192
m.G0=n
V=0
b7=1024
base.MemoryFill(m,c+-1024,V,b7)
base.MemoryFill(m,c+-2048,V,b7)
base.MemoryFill(m,c+-4096,V,int32(2048))
if e==V{w=g
goto a
}
if d<=0{w=g
goto a
}
if i<=0{w=g
goto a
}
if uint32(k-257)<4294967041{w=g
goto a
}
o=d*i
if o==0{bF=bD
goto g
}
if o==1{goto K
}
aJ=0
aK=255
b8=g
aL=g
L:b9=c+ -1024
ca=aJ+e
B=int32(*_u8(a,uint32(ca)))
cb=2
cc=b9+B<<(uint(cb)%32)
cd= *_i32(a,uint32(cc))
aM=1
*_i32(a,uint32(cc))=cd+aM
C=int32(*_u8(a,uint32(ca+aM)))
ce=b9+C<<(uint(cb)%32)
cf= *_i32(a,uint32(ce))
*_i32(a,uint32(ce))=cf+aM
if uint32(B)<uint32(aL){goto M
}
aN=B
N:if uint32(C)<uint32(aN){goto O
}
W=C
P:if uint32(aK)<uint32(B){goto Q
}
aO=B
R:if uint32(aO)<uint32(C){goto S
}
X=C
T:cg=0
aP=base.B2i32(cf==cg)+(b8+base.B2i32(cd==cg))
aQ=aJ+2
if o&-2!=aQ{aJ=aQ
aK=X
b8=aP
aL=W
goto L
}
if o&1==0{j=X
cn=aP
r=W
goto U
}
ch=aQ
aR=X
ci=aP
aS=W
V:D=int32(*_u8(a,uint32(ch+e)))
cj=c+ -1024+D<<2
ck= *_i32(a,uint32(cj))
*_i32(a,uint32(cj))=ck+1
if uint32(D)<uint32(aS){goto W
}
cl=D
X:if uint32(aR)<uint32(D){goto Y
}
cm=D
Z:j=cm
cn=ci+base.B2i32(ck==0)
r=cl
U:if cn<=k{bF=bD
goto g
}
t=k-1
bH=base.F64_convert_i32_u(t)
co=r-j
bI=base.F64_convert_i32_s(co)
aC=base.F64_convert_i32_u(j)
if t==0{goto aa
}
Y=c+ -4096
aT=0
bJ=float64(0)
ab: *_f64(a,uint32(Y))=base.F64_add(base.F64_div(base.F64_mul(bI,bJ),bH),aC)
*_f64(a,uint32(Y+8))=base.F64_add(base.F64_div(base.F64_mul(bI,base.F64_convert_i32_u(aT+1)),bH),aC)
aU=aT+2
if k&510!=aU{Y=Y+16
aT=aU
bJ=base.F64_add(bJ,float64(2))
goto ab
}
if k&1==0{goto ac
}
aV=aU
ad: *_f64(a,uint32(c+-4096+aV<<3))=base.F64_add(base.F64_div(base.F64_mul(bI,base.F64_convert_i32_u(aV)),bH),aC)
ac:cp=2
cq=j<<(uint(cp)%32)
cr=c+ -2048
cs=cq+cr
*_i32(a,uint32(cs))=0
*_i32(a,uint32(cr+r<<(uint(cp)%32)))=t
Z=1
ct=co+Z
en=float64(1e+38)
cu=g
ae:cv=2048
aW=0
base.MemoryFill(m,c+-6144,aW,cv)
base.MemoryFill(m,n,aW,cv)
u=aW
v=j
af:if t<u{goto ag
}
aa=t
ah:if t<=u{goto ai
}
aX=c+ -4096+u<<3
aY=u
aj:fN= *_f64(a,uint32(aX))
cw=aX+8
fO= *_f64(a,uint32(cw))
if base.F64_lt(base.F64_add(fN,fO),base.F64_convert_i32_u(v<<1))==0{E=aY
goto h
}
cx=aY+1
if aa!=cx{aX=cw
aY=cx
goto aj
}
E=aa
h:cy=v<<2
aZ= *_i32(a,uint32(cy+(c+-1024)))
if 0<aZ{goto ak
}
al: *_i32(a,uint32(c+-2048+cy))=E
if v!=r{u=E
v=v+1
goto af
}
if uint32(k)<3{goto b
}
if k!=3{goto am
}
cG=1
an:a1=cG<<3
eq= *_f64(a,uint32(n+a1))
if base.F64_gt(eq,float64(0))==0{goto b
}
fT= *_f64(a,uint32(c+-6144+a1))
*_f64(a,uint32(c+-4096+a1))=base.F64_div(fT,eq)
b:if ct&Z!=0{goto ao
}
a2=j
bK=float64(0)
ap:cH=base.B2i32(j==r)
if cH==0{goto aq
}
aD=bK
ar:if base.F64_lt(base.F64_sub(en,aD),base.F64_mul(base.F64_convert_i32_u(o),float64(0.0001)))==0{goto as
}
at:if ct&1!=0{goto au
}
ae=j
av:if cH==0{goto aw
}
ax:cU=o&3
cV=0
if 4<=uint32(o){goto ay
}
cZ=cV
az:ai=cZ+e
c0=cU
aA:eX=int32(*_u8(a,uint32(ai)))
eY=int32(*_u8(a,uint32(eX+(c+-6144))))
*_u8(a,uint32(ai))=uint8(eY)
c1=1
c2=c0-c1
if c2!=0{ai=ai+c1
c0=c2
goto aA
}
aB:bF=base.I64_trunc_sat_f64_u(aD)
g:c3=1
if b6==0{w=c3
goto a
}
*_i64(a,uint32(b6))=bF
w=c3
a:m.G0=n- -8192
if w!=0{goto f
}
c4=0
bx=l0
by=c4
bz=c4
bA=b
bB=g
bC=e
i:Fn38023(m,bC)
a=m.M
Q=bx
av=by
aw=bz
ax=bA
ay=bB
c:if aw!=0{goto aC
}
eh=0
aD:m.G0=ax+496
return eh
r:ey= *_i32(a,uint32(h)+92)
if ey==0{goto aE
}
aF:Q=l0
av=0
aw=0
ax=b
ay=g
goto c
aE: *_i32(a,uint32(h)+92)=4
goto aF
s:ez= *_i32(a,uint32(h)+92)
if ez==0{goto aG
}
aH:Q=l0
av=0
aw=0
ax=b
ay=g
goto c
aG: *_i32(a,uint32(h)+92)=4
goto aH
t:eB= *_i32(a,uint32(h)+92)
if eB==0{goto aI
}
aJ:Q=l0
av=0
aw=0
ax=b
ay=g
goto c
aI: *_i32(a,uint32(h)+92)=1
goto aJ
u:bT=bN
bU=e
bV=i
goto y
w:base.MemoryCopy(m,aG,aF,d)
goto x
A:base.MemoryCopy(m,aI,aH,d)
goto B
C:base.MemoryCopy(m,bZ,bY,d)
goto D
E:base.MemoryCopy(m,b1,b0,d)
goto F
G:base.MemoryCopy(m,b3,b2,d)
goto H
f:c5=base.B2i32(s<100)
c6= *(*int32)(unsafe.Add(a,_consts[149]))
eZ= *(*int32)(unsafe.Add(a,_consts[150]))
if c6!=eZ{goto aK
}
aL:x= *_i32(a,uint32(h)+88)
if bL==1{goto aM
}
c7=5
aN:if bL!=0{goto aO
}
c8=0
aP:if S!=0{goto aQ
}
c9=0
aR:switch c9{case 0:goto aS
default:case 6:goto aT
}
*_i32(a,uint32(b)+16)= -1
O=b+20
el=0
*_i64(a,uint32(O)+16)=el
*_i64(a,uint32(O)+8)= -34359738368
*_i64(a,uint32(O))=254
*_i64(a,uint32(O)+24)=el
ec=15
q=O
aU:bG=1
ed=0
fH=base.I64_div_u_s(int64(2147418112),bG)
em=base.I64_extend_i32_u(T)
if 4294967295<uint64(bG*em){P=ed
goto j
}
if uint64(fH)<uint64(em){P=ed
goto j
}
fu=Fn38022(m,T*base.I32_wrap_i64(bG))
a=m.M
P=fu
j:if P==0{goto k
}
z=b+244
bp=ec
bq=0
aV:ee=1
if bp&ee==0{ar=ee
goto l
}
br=Fn30135(m,e,d,i,S,bq,c5,aE,P,b+240)
a=m.M
fv=m.ExcPending
if fv!=0{goto m
}
if br==0{goto n
}
fw= *_i32(a,uint32(b)+240)
fx= *_i32(a,uint32(b)+16)
if uint32(fx)<=uint32(fw){goto n
}
if q!=0{goto aW
}
aX:base.MemoryCopy(m,b+16,b+240,int32(224))
ar=br
l:ef=int32(uint32(bp)>>1)
if ef!=0{goto aY
}
aZ:Fn38023(m,P)
a=m.M
eg=ar
l=q
a0:if eg!=0{goto a1
}
if l!=0{goto a2
}
k:fE= *_i32(a,uint32(h)+92)
if fE==0{goto a3
}
a4:bs=0
as=l0
bt=bs
at=b
bu=bs
bv=e
au=bs
a5:bw= *_i32(a,uint32(h)+88)
if bw==0{bx=as
by=au
bz=bt
bA=at
bB=bu
bC=bv
goto i
}
fM= *_i64(a,uint32(at)+8)
*_i64(a,uint32(as)+uint32(_consts[151]))=fM
fF= *_i32(a,uint32(bw))
*_i32(a,uint32(bw))=fF+au
bx=as
by=au
bz=bt
bA=at
bB=bu
bC=bv
goto i
I:eC=base.I32_div_u_s(s&255,int32(5))
k=eC+2
goto J
K:ch=0
aR=255
ci=g
aS=g
goto V
M:aN=aL
goto N
O:W=aN
goto P
Q:aO=aK
goto R
S:X=aO
goto T
W:cl=aS
goto X
Y:cm=aR
goto Z
aa:aV=0
goto ad
ag:aa=u
goto ah
ai:E=aa
goto h
ak:cz=E<<3
cA=cz+(c+ -6144)
fP= *_f64(a,uint32(cA))
*_f64(a,uint32(cA))=base.F64_add(fP,base.F64_convert_i32_s(aZ*v))
cB=n+cz
fQ= *_f64(a,uint32(cB))
*_f64(a,uint32(cB))=base.F64_add(fQ,base.F64_convert_i32_u(aZ))
goto al
am:F=0
cC=2
a6:cD=F+n
eo= *_f64(a,uint32(cD+8))
if base.F64_gt(eo,float64(0))!=0{goto a7
}
a8:ep= *_f64(a,uint32(cD+16))
if base.F64_gt(ep,float64(0))!=0{goto a9
}
ba:a0=cC+2
if k&510!=a0{F=F+16
cC=a0
goto a6
}
if k&Z==0{goto b
}
cG=a0-1
goto an
a7:cE=F+n
fR= *_f64(a,uint32(cE+2056))
*_f64(a,uint32(cE)+uint32(_consts[152]))=base.F64_div(fR,eo)
goto a8
a9:cF=F+n
fS= *_f64(a,uint32(cF+2064))
*_f64(a,uint32(cF)+uint32(_consts[153]))=base.F64_div(fS,ep)
goto ba
ao:eD= *_i32(a,uint32(cs))
fU= *_f64(a,uint32(c+-4096+eD<<3))
er=base.F64_sub(aC,fU)
eE= *_i32(a,uint32(c+-1024+cq))
a2=j+Z
bK=base.F64_add(base.F64_mul(base.F64_mul(er,base.F64_convert_i32_s(eE)),er),float64(0))
goto ap
aq:cI=a2<<2
ab=a2
ac=cI+(c+ -2048)
ad=c+ -1024+cI
es=bK
bb:cJ=ab+1
cK=c+ -4096
cL=4
eF= *_i32(a,uint32(ac+cL))
cM=3
fV= *_f64(a,uint32(cK+eF<<(uint(cM)%32)))
et=base.F64_sub(base.F64_convert_i32_u(cJ),fV)
eG= *_i32(a,uint32(ad+cL))
eH= *_i32(a,uint32(ac))
fW= *_f64(a,uint32(cK+eH<<(uint(cM)%32)))
eu=base.F64_sub(base.F64_convert_i32_u(ab),fW)
eI= *_i32(a,uint32(ad))
ev=base.F64_add(base.F64_mul(base.F64_mul(et,base.F64_convert_i32_s(eG)),et),base.F64_add(base.F64_mul(base.F64_mul(eu,base.F64_convert_i32_s(eI)),eu),es))
cN=8
if cJ!=r{ab=ab+2
ac=ac+cN
ad=ad+cN
es=ev
goto bb
}
aD=ev
goto ar
as:cO=cu+1
if cO!=6{en=aD
cu=cO
goto ae
}
goto at
au:eJ= *_i32(a,uint32(c+-2048+j<<2))
fX= *_f64(a,uint32(c+-4096+eJ<<3))
eK=base.I32_trunc_sat_f64_u(base.F64_add(fX,float64(0.5)))
*_u8(a,uint32(c+-6144+j))=uint8(eK)
ae=j+1
goto av
aw:af=c+ -2048+ae<<2
ag=c+ -6144+ae
cP=r-ae+1
bc:cQ=c+ -4096
eL= *_i32(a,uint32(af))
cR=3
fY= *_f64(a,uint32(cQ+eL<<(uint(cR)%32)))
ew=float64(0.5)
eM=base.I32_trunc_sat_f64_u(base.F64_add(fY,ew))
*_u8(a,uint32(ag))=uint8(eM)
eN= *_i32(a,uint32(af+4))
fZ= *_f64(a,uint32(cQ+eN<<(uint(cR)%32)))
eO=base.I32_trunc_sat_f64_u(base.F64_add(fZ,ew))
*_u8(a,uint32(ag+1))=uint8(eO)
cS=2
cT=cP-cS
if cT!=0{af=af+8
ag=ag+cS
cP=cT
goto bc
}
goto ax
ay:a3=cV
bd:G=a3+e
eP=int32(*_u8(a,uint32(G)))
ah=c+ -6144
eQ=int32(*_u8(a,uint32(eP+ah)))
*_u8(a,uint32(G))=uint8(eQ)
cW=G+1
eR=int32(*_u8(a,uint32(cW)))
eS=int32(*_u8(a,uint32(eR+ah)))
*_u8(a,uint32(cW))=uint8(eS)
cX=G+2
eT=int32(*_u8(a,uint32(cX)))
eU=int32(*_u8(a,uint32(eT+ah)))
*_u8(a,uint32(cX))=uint8(eU)
cY=G+3
eV=int32(*_u8(a,uint32(cY)))
eW=int32(*_u8(a,uint32(eV+ah)))
*_u8(a,uint32(cY))=uint8(eW)
a4=a3+4
if o&-4!=a4{a3=a4
goto bd
}
if cU==0{goto aB
}
cZ=a4
goto az
aK: *(*int32)(unsafe.Add(a,_consts[154]))=18883
*(*int32)(unsafe.Add(a,_consts[155]))=18884
*(*int32)(unsafe.Add(a,_consts[156]))=18885
*(*int32)(unsafe.Add(a,_consts[157]))=18886
*(*int32)(unsafe.Add(a,_consts[158]))=18887
*(*int32)(unsafe.Add(a,_consts[159]))=18888
*(*int32)(unsafe.Add(a,_consts[160]))=18889
*(*int32)(unsafe.Add(a,_consts[150]))=c6
*(*int32)(unsafe.Add(a,_consts[161]))=0
goto aL
o:eb=0
fs=Fn30135(m,e,d,i,S,eb,c5,aE,eb,b+16)
a=m.M
ft=m.ExcPending
if ft!=0{goto m
}
eg=fs
l=ea
goto a0
aS: *_i32(a,uint32(b)+16)= -1
N=b+20
ek=0
*_i64(a,uint32(N)+16)=ek
*_i64(a,uint32(N)+8)= -34359738368
*_i64(a,uint32(N))=254
*_i64(a,uint32(N)+24)=ek
ea=N
goto o
aT:da=0
base.MemoryFill(m,b+240,da,int32(256))
if d<=da{goto p
}
if i<=0{goto p
}
db=d&3
aj=e
dc=g
be:a5=0
if base.B2i32(uint32(d)<4)==a5{goto bf
}
dd=a5
bg:de=db
a8=dd+aj
bh:e4=int32(*_u8(a,uint32(a8)))
a9=1
*_u8(a,uint32(e4+(b+240)))=uint8(a9)
df=de-a9
if df!=0{de=df
a8=a8+a9
goto bh
}
bi:dg=dc+1
if dg!=i{aj=d+aj
dc=dg
goto be
}
p:dh=0
ba=dh
di=dh
bj:am=b+240+ba
e5=int32(*_u8(a,uint32(am)))
an=0
e6=int32(*_u8(a,uint32(am+1)))
e7=int32(*_u8(a,uint32(am+2)))
e8=int32(*_u8(a,uint32(am+3)))
bb=di+base.B2i32(e5!=an)+base.B2i32(e6!=an)+base.B2i32(e7!=an)+base.B2i32(e8!=an)
dj=ba+4
if dj!=256{ba=dj
di=bb
goto bj
}
if 17<=uint32(bb){goto bk
}
d7=0
bl: *_i32(a,uint32(b)+16)= -1
y=b+20
ej=0
*_i64(a,uint32(y)+16)=ej
*_i64(a,uint32(y)+8)= -34359738368
*_i64(a,uint32(y))=254
*_i64(a,uint32(y)+24)=ej
d8=1
d9=int32(int64(base.B2i32(3<aE)|base.B2i32(192<uint32(bb)))|int64(d8<<(uint(d7)%32)))
if d9==d8{ea=y
goto o
}
ec=d9
q=y
goto aU
aM:c7=6
goto aN
aO:c8=c7
goto aP
aQ:c9=c8
goto aR
bf:a6=a5
bm:ak=a6+aj
e0=int32(*_u8(a,uint32(ak)))
al=b+240
H=1
*_u8(a,uint32(e0+al))=uint8(H)
e1=int32(*_u8(a,uint32(ak+H)))
*_u8(a,uint32(e1+al))=uint8(H)
e2=int32(*_u8(a,uint32(ak+2)))
*_u8(a,uint32(e2+al))=uint8(H)
e3=int32(*_u8(a,uint32(ak+3)))
*_u8(a,uint32(e3+al))=uint8(H)
a7=a6+4
if d&2147483644!=a7{a6=a7
goto bm
}
if db==0{goto bi
}
dd=a7
goto bg
bk:e9=m.G0
dk=256
p=e9-dk
m.G0=p
base.MemoryFill(m,p,int32(0),dk)
if i<4{goto q
}
if d<4{goto q
}
ao=1
bc=d<<(uint(ao)%32)
dl=bc|ao
bd=e+dl
be=e+(dl-d)
bf=2
bn:fa=int32(*_u8(a,uint32(e+bf*d)))
I=0
bg=fa
bo:dm=I+bd
J=1
K=int32(*_u8(a,uint32(dm+J)))
dn=K-bg
bh=31
do=dn>>(uint(bh)%32)
bi=2
*_i32(a,uint32(p+int32(uint32(dn^do-do)>>(uint(bi)%32))&1073741820))=J
dp=int32(*_u8(a,uint32(dm)))
dq=K-dp
dr=dq>>(uint(bh)%32)
ds=60
*_i32(a,uint32(p- -64+int32(uint32(dq^dr-dr)>>(uint(bi)%32))&ds))=J
dt=I+be
du=int32(*_u8(a,uint32(dt+J)))
dv=K-du
dw=dv>>(uint(bh)%32)
*_i32(a,uint32(p+128+int32(uint32(dv^dw-dw)>>(uint(bi)%32))&ds))=J
fb=int32(*_u8(a,uint32(dt)))
dx=dp+du-fb
dy=0
if dy<dx{goto bp
}
bj=dy
bq:if 255<=bj{goto br
}
dz=bj
bs:dA=K-dz
dB=dA>>31
ap=2
*_i32(a,uint32(p+192+int32(uint32(dA^dB-dB)>>(uint(ap)%32))&252))=1
if I+4<d-ao{I=I+ap
bg=int32(uint32(K+bg*3+ap)>>(uint(ap)%32))
goto bo
}
dC=bf+2
if dC<i-ao{bd=bd+bc
be=be+bc
bf=dC
goto bn
}
q:bk=0
dD=bk
L=2147483647
bl=bk
bm=bk
bt:dE=0
f=bm+p
fc= *_i32(a,uint32(f+60))
if dE<fc{goto bu
}
dF=dE
bv:fd= *_i32(a,uint32(f+4))
bn=0
fe= *_i32(a,uint32(f+8))
if bn<fe{goto bw
}
dG=bn
bx:dH=0
ff= *_i32(a,uint32(f+12))
if dH<ff{goto by
}
dI=dH
bz:dJ=0
fg= *_i32(a,uint32(f+16))
if dJ<fg{goto bA
}
dK=dJ
bB:dL=0
fh= *_i32(a,uint32(f+20))
if dL<fh{goto bC
}
dM=dL
bD:dN=0
fi= *_i32(a,uint32(f+24))
if dN<fi{goto bE
}
dO=dN
bF:dP=0
fj= *_i32(a,uint32(f+28))
if dP<fj{goto bG
}
dQ=dP
bH:dR=0
fk= *_i32(a,uint32(f+32))
if dR<fk{goto bI
}
dS=dR
bJ:dT=0
fl= *_i32(a,uint32(f+36))
if dT<fl{goto bK
}
dU=dT
bL:dV=0
fm= *_i32(a,uint32(f+40))
if dV<fm{goto bM
}
dW=dV
bN:dX=0
fn= *_i32(a,uint32(f+44))
if dX<fn{goto bO
}
dY=dX
bP:dZ=0
fo= *_i32(a,uint32(f+48))
if dZ<fo{goto bQ
}
d0=dZ
bR:d1=0
fp= *_i32(a,uint32(f+52))
if d1<fp{goto bS
}
d2=d1
bT:d3=0
fq= *_i32(a,uint32(f+56))
if d3<fq{goto bU
}
d4=d3
bV:aq=dF+(base.B2i32(bn<fd)|dG+dI+dK+dM+dO+dQ+dS+dU+dW+dY+d0+d2+d4)
fr=base.B2i32(aq<L)
if aq<L{goto bW
}
d5=L
bX:if aq<L{goto bY
}
bo=dD
bZ:d6=bm- -64
if d6!=256{dD=bo
L=d5
bl=bl+1
bm=d6
goto bt
}
m.G0=p+256
d7=bo
goto bl
bp:bj=dx
goto bq
br:dz=255
goto bs
bu:dF=15
goto bv
bw:dG=2
goto bx
by:dI=3
goto bz
bA:dK=4
goto bB
bC:dM=5
goto bD
bE:dO=6
goto bF
bG:dQ=7
goto bH
bI:dS=8
goto bJ
bK:dU=9
goto bL
bM:dW=10
goto bN
bO:dY=11
goto bP
bQ:d0=12
goto bR
bS:d2=13
goto bT
bU:d4=14
goto bV
bW:d5=aq
goto bX
bY:bo=bl
goto bZ
m:return 0
n:if z!=0{goto b0
}
b1:ar=br
goto l
aW:fy= *_i32(a,uint32(q)+16)
Fn38023(m,fy)
a=m.M
az=0
*_i64(a,uint32(q)+24)=az
*_i64(a,uint32(q)+16)=az
*_i64(a,uint32(q)+8)=az
*_i64(a,uint32(q))=az
goto aX
b0:fz= *_i32(a,uint32(z)+16)
Fn38023(m,fz)
a=m.M
aA=0
*_i64(a,uint32(z)+24)=aA
*_i64(a,uint32(z)+16)=aA
*_i64(a,uint32(z)+8)=aA
*_i64(a,uint32(z))=aA
goto b1
aY:if ar!=0{bp=ef
bq=bq+1
goto aV
}
goto aZ
a1:if x!=0{goto b2
}
b3:fB= *_i32(a,uint32(l)+16)
fC= *_i32(a,uint32(l)+20)
as=l0
bt=1
at=b
bu=fB
bv=e
au=fC
goto a5
b2:fI= *_i64(a,uint32(b)+200)
*_i64(a,uint32(x)+148)=fI
fA= *_i32(a,uint32(b)+232)
*_i32(a,uint32(x)+180)=fA
fJ= *_i64(a,uint32(b)+208)
*_i64(a,uint32(x)+156)=fJ
fK= *_i64(a,uint32(b)+216)
*_i64(a,uint32(x)+164)=fK
fL= *_i64(a,uint32(b)+224)
*_i64(a,uint32(x)+172)=fL
goto b3
a2:fD= *_i32(a,uint32(l)+16)
Fn38023(m,fD)
a=m.M
aB=0
*_i64(a,uint32(l)+24)=aB
*_i64(a,uint32(l)+16)=aB
*_i64(a,uint32(l)+8)=aB
*_i64(a,uint32(l))=aB
goto k
a3: *_i32(a,uint32(h)+92)=1
goto a4
aC: *_i32(a,uint32(Q)+376)=ay
*_i32(a,uint32(Q)+380)=av
eh=1
goto aD
}
func Fn30500(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a0,eZ,e0,e1,b,j,cD,e2,e3,a1,e4,e5,e6,e7,e8,e9 int32
var a2,cE,cF,fa,fb,fc,y,aj,ak,fd,fe,K,c,cG,cH,ff int32
var fg,fh,a3,q,al,am,an,fi,L,N,k,ao,cI,cJ,cK,ap int32
var cL,a4,cM,fj,a5,cN,O,a6,a7,cO,cP,a8,l,g,z,p int32
var cQ,cR,A,a9,cS,ba,cT,fk,bb,cU,cV,fl,bc,bd,cW,be int32
var bf,bg,cX,fm,fn,fo,P,Q,cY,cZ,c0,aq,c1,bh,c2,fp int32
var c3,R,bi,bj,bk,c4,c5,bl,S,ar,as,at,bm,c6,c7,c8 int32
var c9,au,av,aw,ax,bn,fq,fr,da,fs,db,ft,bo,r,ay,az int32
var dc,dd,de,df,aA,dg,bp,dh,fu,bq,di,T,br,bs,dj,dk int32
var bt,h,e,B,n,dl,dm,C,bu,dn,bv,do,fv,bw,dp,dq int32
var fw,bx,by,dr,bz,bA,bB,ds,fx,fy,fz,D,bC,dt,aB,du int32
var dv,dw,aC,dx,bD,dy,fA,dz,U,bE,bF,bG,dA,dB,bH,dC int32
var dD,dE,dF,V,W,X,Y,dG,bI,s,aD,aE,bJ,dH,dI,dJ int32
var aF,dK,bK,dL,fB,bL,dM,Z,bM,bN,dN,dO,bO,i,f,E int32
var o,dP,dQ,F,bP,dR,bQ,dS,fC,bR,dT,dU,fD,bS,bT,dV int32
var bU,bV,bW,dW,fE,fF,fG,G,bX,dX,aG,dY,dZ,d0,d1,aH int32
var d2,bY,d3,fH,d4,aa,bZ,b0,b1,d5,d6,b2,ab,aI,aJ,aK int32
var fI,b3,b4,d7,d8,d9,fJ,b5,b6,b7,b8,b9,t,u,v,w int32
var ea,d,aL,eb,ec,aM,ca,aN,fK,ac,ad,aO,ed,fL,fM,ee int32
var cb,aP,aQ,cc,ef,cd,eg,eh,ei,ej,fN,fO,fP,x,aR,ae int32
var fQ,fR,fS,fT,ek,ce,cf,el,em,en,eo,cg,ch,ep,fU,fV int32
var eq,fW,er,fX,aS,ci,es,fY,fZ,et,cj,aT,aU,ck,eu,cl int32
var ev,ew,ex,ey,f0,f1,f2,cm,af,H,ez,aV,f3,f4,f5,f6 int32
var eA,eB,cn,co,eC,aW,cp,cq,f7,f8,eD,cr,aX,aY,cs,eE int32
var ct,eF,eG,eH,eI,f9,ga,gb,cu,ag,I,eJ,J,gc,gd,ge int32
var gf,eK,cv,eL,gg,cw,cx,eM,eN,eO,gh,cy,cz,cA,ah,ai int32
var eP,gi,gj,gk,gl,eQ,eR,eS,cB,eT,eU,eV,cC,eW,eX,eY int32
var gm,gn,aZ int32
var gp,gq,gr,gs,gt,gu,gv,gw int64
a0=0
eZ=m.G0
e0=m.G4
if eZ-e0<65536{goto v
}
e1=m.G0
b=e1-48
m.G0=b
j= *_i32(a,uint32(l0)+444)
cD= *_i32(a,uint32(l0)+276)
if cD==0{goto d
}
e2= *_i32(a,uint32(j)+44)
if e2!=0{goto d
}
e3= *_i32(a,uint32(j)+24)
*_i32(a,uint32(j)+24)=0
a1= *_i32(a,uint32(l0)+440)
e4= *_i32(a,uint32(a1)+24)
e5=base.I32_div_s(e3,int32(8))
*_i32(a,uint32(a1)+24)=e4+e5
e6= *_i32(a,uint32(a1)+8)
e7=m.T0[e6].(func(*base.Module,int32)int32)(m,l0)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if e7==0{aZ=a0
goto e
}
e9= *_i32(a,uint32(l0)+328)
if 0<e9{goto w
}
x:fb= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(j)+44)=fb
fc= *_i32(a,uint32(l0)+416)
if fc!=0{goto d
}
*_i32(a,uint32(j)+16)=0
d:y= *_i32(a,uint32(l0)+24)
aj= *_i32(a,uint32(y)+4)
ak= *_i32(a,uint32(l0)+356)
if uint32(aj)<uint32(ak<<9){goto o
}
fd= *_i32(a,uint32(l0)+416)
if fd!=0{goto o
}
fe= *_i32(a,uint32(j)+16)
if fe!=0{goto f
}
K= *_i32(a,uint32(y))
c= *_i32(a,uint32(l0)+444)
if cD!=0{d=c
aL=K
goto g
}
gp= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b)+24)=gp
gq= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b)+32)=gq
cG= *_i32(a,uint32(c)+24)
cH= *_i32(a,uint32(c)+20)
if 0<ak{goto y
}
eV=cH
cC=K
eW=cG
z: *_i32(a,uint32(y))=cC
*_i32(a,uint32(y)+4)=K+aj-cC
*_i32(a,uint32(c)+24)=eW
*_i32(a,uint32(c)+20)=eV
eX=c+28
gv= *_i64(a,uint32(b)+24)
*_i64(a,uint32(eX))=gv
gw= *_i64(a,uint32(b)+32)
*_i64(a,uint32(eX)+8)=gw
f:eY=1
gm= *_i32(a,uint32(l0)+276)
if gm==0{aZ=eY
goto e
}
gn= *_i32(a,uint32(j)+44)
*_i32(a,uint32(j)+44)=gn-1
aZ=eY
e:m.G0=b+48
return aZ
v:base.Wasm_trap_unreachable()
for{}
a:return 0
w:a2=j+28
cE=0
A: *_i32(a,uint32(a2))=0
cF=cE+1
fa= *_i32(a,uint32(l0)+328)
if cF<fa{a2=a2+4
cE=cF
goto A
}
goto x
g: *_i32(a,uint32(b)+40)=l0
*_i32(a,uint32(b)+28)=aj
*_i32(a,uint32(b)+24)=aL
gr= *_i64(a,uint32(d)+28)
*_i64(a,uint32(b)+8)=gr
gs= *_i64(a,uint32(d)+36)
*_i64(a,uint32(b)+16)=gs
eb= *_i32(a,uint32(d)+24)
ec= *_i32(a,uint32(d)+20)
if 0<ak{goto B
}
eQ=eb
eR=ec
eS=aL
cB=y
eT=aj
C: *_i32(a,uint32(cB)+4)=eT
*_i32(a,uint32(cB))=eS
*_i32(a,uint32(d)+24)=eQ
*_i32(a,uint32(d)+20)=eR
eU=d+28
gt= *_i64(a,uint32(b)+8)
*_i64(a,uint32(eU))=gt
gu= *_i64(a,uint32(b)+16)
*_i64(a,uint32(eU)+8)=gu
goto f
y:a3=cH
q=K
al=cG
am=a0
an=a0
D:if l1!=0{goto E
}
L=0
F:N=an<<2
k= *_i32(a,uint32(c+120+N))
ao= *_i32(a,uint32(N+(c+80)))
if 16<al{goto G
}
cI=a3<<8
cJ=int32(*_u8(a,uint32(q)))
cK=cI|cJ
ap=int32(*_u8(a,uint32(q)+1))
if cJ!=255{goto H
}
if ap==0{goto I
}
*_i32(a,uint32(l0)+416)=ap
cL=cI
a4=q
cM=ap
J:fj=int32(*_u8(a,uint32(a4)))
a5=fj
cN=cL
O=a4
a6=cM
K:a7=al+16
cO=cN<<8
cP=cO|a5
if a5!=255{goto L
}
a8=int32(*_u8(a,uint32(O)+1))
if a8==0{goto M
}
*_i32(a,uint32(l0)+416)=a8
l=cO
g=O
z=a7
p=a8
h:cQ=8
cR= *_i32(a,uint32(ao+int32(uint32(l)>>(uint(z-cQ)%32))&255<<2)+148)
A=cR>>(uint(cQ)%32)
a9=z-A
if A<9{goto N
}
cS= -1
ba=int32(int64(cS<<(uint(A)%32))^int64(cS))&int32(uint32(l)>>(uint(a9)%32))
cT=ao+A<<2
fk= *_i32(a,uint32(cT))
if fk<ba{goto O
}
bf=A
bg=a9
cX=ba
P:if 16<bf{au=l
av=g
aw=bg
ax=p
bn=0
goto p
}
fm= *_i32(a,uint32(ao)+144)
fn= *_i32(a,uint32(ao+bf<<2)+72)
fo=int32(*_u8(a,uint32(fm+(fn+cX)&255)+17))
P=bg
Q=fo
Q:if Q==0{au=l
av=g
aw=P
ax=p
bn=0
goto p
}
if 16<P{S=l
ar=g
as=P
at=p
goto i
}
cY=l<<8
cZ=int32(*_u8(a,uint32(g)))
c0=cY|cZ
aq=int32(*_u8(a,uint32(g)+1))
if cZ!=255{goto R
}
if aq==0{goto S
}
*_i32(a,uint32(l0)+416)=aq
c1=cY
bh=g
c2=aq
T:fp=int32(*_u8(a,uint32(bh)))
c3=c1
R=bh
bi=fp
bj=c2
U:bk=P+16
c4=c3<<8
c5=c4|bi
if bi!=255{goto V
}
bl=int32(*_u8(a,uint32(R)+1))
if bl==0{goto W
}
*_i32(a,uint32(l0)+416)=bl
S=c4
ar=R
as=bk
at=bl
i:bm= -1
c6=bm<<(uint(Q)%32)
c7=as-Q
c8=int32(int64(c6)^int64(bm))&int32(uint32(S)>>(uint(c7)%32))
c9=1
au=S
av=ar
aw=c7
ax=at
bn=int32(int64(c8)+int64(bm<<(uint(Q-c9)%32)))>>31&int32(int64(c6)+int64(c9))+c8
p:fq= *_i32(a,uint32(N+(c+160)))
if fq!=0{goto X
}
Y:ft= *_i32(a,uint32(N+(c+200)))
if ft==0{goto q
}
if L!=0{goto Z
}
q:bo=au
r=av
ay=aw
az=ax
dc=1
aa:if 16<ay{goto ab
}
dd=bo<<8
de=int32(*_u8(a,uint32(r)))
df=dd|de
aA=int32(*_u8(a,uint32(r)+1))
if de!=255{goto ac
}
if aA==0{goto ad
}
*_i32(a,uint32(l0)+416)=aA
dg=dd
bp=r
dh=aA
ae:fu=int32(*_u8(a,uint32(bp)))
bq=fu
di=dg
T=bp
br=dh
af:bs=ay+16
dj=di<<8
dk=dj|bq
if bq!=255{goto ag
}
bt=int32(*_u8(a,uint32(T)+1))
if bt==0{goto ah
}
*_i32(a,uint32(l0)+416)=bt
h=dj
e=T
B=bs
n=bt
j:dl=8
dm= *_i32(a,uint32(k+148+int32(uint32(h)>>(uint(B-dl)%32))&255<<2))
C=dm>>(uint(dl)%32)
bu=B-C
if C<9{goto ai
}
dn= -1
bv=int32(int64(dn<<(uint(C)%32))^int64(dn))&int32(uint32(h)>>(uint(bu)%32))
do=C<<2
fv= *_i32(a,uint32(k+do))
if fv<bv{goto aj
}
bA=C
bB=bu
ds=bv
ak:if 16<bA{t=h
u=e
v=bB
w=n
goto c
}
fx= *_i32(a,uint32(k)+144)
fy= *_i32(a,uint32(k+72+bA<<2))
fz=int32(*_u8(a,uint32(fx+(fy+ds)&255)+17))
D=bB
bC=fz
al:dt=int32(uint32(bC)>>4)
aB=bC&15
if aB!=0{goto am
}
if dt!=15{t=h
u=e
v=D
w=n
goto c
}
V=h
W=e
X=D
Y=n
k:dG=dt+dc+1
if dG<64{bo=V
r=W
ay=X
az=Y
dc=dG
goto aa
}
t=V
u=W
v=X
w=Y
c:ea=an+1
if ea!=ak{a3=t
q=u
al=v
am=w
an=ea
goto D
}
if w==0{eV=t
cC=u
eW=v
goto z
}
*_i32(a,uint32(l0)+416)=0
d=c
aL=K
goto g
o:ff= *_i32(a,uint32(j)+16)
if ff!=0{goto f
}
fg= *_i32(a,uint32(y))
fh= *_i32(a,uint32(l0)+444)
d=fh
aL=fg
goto g
E:fi= *_i32(a,uint32(l1+an<<2))
L=fi
goto F
G:l=a3
g=q
z=al
p=am
goto h
H:a5=ap
cN=cK
O=q+1
a6=am
goto K
I:cL=cK
a4=q+2
cM=am
goto J
L:l=cP
g=O+1
z=a7
p=a6
goto h
M:l=cP
g=O+2
z=a7
p=a6
goto h
N:P=a9
Q=cR&255
goto Q
O:bb=cT+4
cU=ba
cV=0-A
an:fl= *_i32(a,uint32(bb))
bc=1
bd=cV-bc
cW=bd+z
be=int32(uint32(l)>>(uint(cW)%32))&bc|cU<<(uint(bc)%32)
if fl<be{bb=bb+4
cU=be
cV=bd
goto an
}
bf=0-bd
bg=cW
cX=be
goto P
R:c3=c0
R=g+1
bi=aq
bj=p
goto U
S:c1=c0
bh=g+2
c2=p
goto T
V:S=c5
ar=R+1
as=bk
at=bj
goto i
W:S=c5
ar=R+2
as=bk
at=bj
goto i
Z:bI=au
s=av
aD=aw
aE=ax
bJ=1
ao:if 16<aD{goto ap
}
dH=bI<<8
dI=int32(*_u8(a,uint32(s)))
dJ=dH|dI
aF=int32(*_u8(a,uint32(s)+1))
if dI!=255{goto aq
}
if aF==0{goto ar
}
*_i32(a,uint32(l0)+416)=aF
dK=dH
bK=s
dL=aF
as:fB=int32(*_u8(a,uint32(bK)))
bL=fB
dM=dK
Z=bK
bM=dL
at:bN=aD+16
dN=dM<<8
dO=dN|bL
if bL!=255{goto au
}
bO=int32(*_u8(a,uint32(Z)+1))
if bO==0{goto av
}
*_i32(a,uint32(l0)+416)=bO
i=dN
f=Z
E=bN
o=bO
l:dP=8
dQ= *_i32(a,uint32(k+148+int32(uint32(i)>>(uint(E-dP)%32))&255<<2))
F=dQ>>(uint(dP)%32)
bP=E-F
if F<9{goto aw
}
dR= -1
bQ=int32(int64(dR<<(uint(F)%32))^int64(dR))&int32(uint32(i)>>(uint(bP)%32))
dS=F<<2
fC= *_i32(a,uint32(k+dS))
if fC<bQ{goto ax
}
bV=F
bW=bP
dW=bQ
ay:if 16<bV{t=i
u=f
v=bW
w=o
goto c
}
fE= *_i32(a,uint32(k)+144)
fF= *_i32(a,uint32(k+72+bV<<2))
fG=int32(*_u8(a,uint32(fE+(fF+dW)&255)+17))
G=bW
bX=fG
az:dX=int32(uint32(bX)>>4)
aG=bX&15
if aG!=0{goto aA
}
if dX!=15{t=i
u=f
v=G
w=o
goto c
}
b5=bJ+15
b6=i
b7=f
b8=G
b9=o
aB:if b5<63{bI=b6
s=b7
aD=b8
aE=b9
bJ=b5+1
goto ao
}
t=b6
u=b7
v=b8
w=b9
goto c
X:fr= *_i32(a,uint32(N+(l0+360)))
da=b+24+fr<<2
fs= *_i32(a,uint32(da))
db=fs+bn
*_i32(a,uint32(da))=db
if L==0{goto q
}
*_u16(a,uint32(L))=uint16(db)
goto Y
ab:h=bo
e=r
B=ay
n=az
goto j
ac:bq=aA
di=df
T=r+1
br=az
goto af
ad:dg=df
bp=r+2
dh=az
goto ae
ag:h=dk
e=T+1
B=bs
n=br
goto j
ah:h=dk
e=T+2
B=bs
n=br
goto j
ai:D=bu
bC=dm&255
goto al
aj:bw=do+(k+4)
dp=bv
dq=0-C
aC:fw= *_i32(a,uint32(bw))
bx=1
by=dq-bx
dr=by+B
bz=int32(uint32(h)>>(uint(dr)%32))&bx|dp<<(uint(bx)%32)
if fw<bz{bw=bw+4
dp=bz
dq=by
goto aC
}
bA=0-by
bB=dr
ds=bz
goto ak
am:if D<=16{goto aD
}
dC=h
dD=e
dE=D
dF=n
aE:V=dC
W=dD
X=dE-aB
Y=dF
goto k
aD:du=h<<8
dv=int32(*_u8(a,uint32(e)))
dw=du|dv
aC=int32(*_u8(a,uint32(e)+1))
if dv!=255{goto aF
}
if aC==0{goto aG
}
*_i32(a,uint32(l0)+416)=aC
dx=du
bD=e
dy=aC
aH:fA=int32(*_u8(a,uint32(bD)))
dz=dx
U=bD
bE=fA
bF=dy
aI:bG=D+16
dA=dz<<8
dB=dA|bE
if bE!=255{goto aJ
}
bH=int32(*_u8(a,uint32(U)+1))
if bH==0{goto aK
}
*_i32(a,uint32(l0)+416)=bH
dC=dA
dD=U
dE=bG
dF=bH
goto aE
aF:dz=dw
U=e+1
bE=aC
bF=n
goto aI
aG:dx=dw
bD=e+2
dy=n
goto aH
aJ:V=dB
W=U+1
X=bG-aB
Y=bF
goto k
aK:V=dB
W=U+2
X=bG-aB
Y=bF
goto k
ap:i=bI
f=s
E=aD
o=aE
goto l
aq:bL=aF
dM=dJ
Z=s+1
bM=aE
goto at
ar:dK=dJ
bK=s+2
dL=aE
goto as
au:i=dO
f=Z+1
E=bN
o=bM
goto l
av:i=dO
f=Z+2
E=bN
o=bM
goto l
aw:G=bP
bX=dQ&255
goto az
ax:bR=dS+(k+4)
dT=bQ
dU=0-F
aL:fD= *_i32(a,uint32(bR))
bS=1
bT=dU-bS
dV=bT+E
bU=int32(uint32(i)>>(uint(dV)%32))&bS|dT<<(uint(bS)%32)
if fD<bU{bR=bR+4
dT=bU
dU=bT
goto aL
}
bV=0-bT
bW=dV
dW=bU
goto ay
aA:dY=dX+bJ
if 16<G{ab=i
aI=f
aJ=G
aK=o
goto m
}
dZ=i<<8
d0=int32(*_u8(a,uint32(f)))
d1=dZ|d0
aH=int32(*_u8(a,uint32(f)+1))
if d0!=255{goto aM
}
if aH==0{goto aN
}
*_i32(a,uint32(l0)+416)=aH
d2=dZ
bY=f
d3=aH
aO:fH=int32(*_u8(a,uint32(bY)))
d4=d2
aa=bY
bZ=fH
b0=d3
aP:b1=G+16
d5=d4<<8
d6=d5|bZ
if bZ!=255{goto aQ
}
b2=int32(*_u8(a,uint32(aa)+1))
if b2==0{goto aR
}
*_i32(a,uint32(l0)+416)=b2
ab=d5
aI=aa
aJ=b1
aK=b2
m:fI= *_i32(a,uint32(dY<<2)+uint32(_consts[162]))
b3=1
b4= -1
d7=b4<<(uint(aG)%32)
d8=aJ-aG
d9=int32(int64(d7)^int64(b4))&int32(uint32(ab)>>(uint(d8)%32))
fJ=int32(int64(d9)+int64(b4<<(uint(aG-b3)%32)))>>31&int32(int64(d7)|int64(b3))+d9
*_u16(a,uint32(L+fI<<(uint(b3)%32)))=uint16(fJ)
b5=dY
b6=ab
b7=aI
b8=d8
b9=aK
goto aB
aM:d4=d1
aa=f+1
bZ=aH
b0=o
goto aP
aN:d2=d1
bY=f+2
d3=o
goto aO
aQ:ab=d6
aI=aa+1
aJ=b1
aK=b0
goto m
aR:ab=d6
aI=aa+2
aJ=b1
aK=b0
goto m
b:aZ=0
goto e
B:aM=eb
ca=ec
aN=0
aS:if l1!=0{goto aT
}
ac=0
aU:ad=aN<<2
aO= *_i32(a,uint32(d+120+ad))
ed= *_i32(a,uint32(ad+(d+80)))
if aM<=7{goto aV
}
aP=aM
aQ=ca
aW:cc=8
ef= *_i32(a,uint32(ed+int32(uint32(aQ)>>(uint(aP-cc)%32))&255<<2)+148)
cd=ef>>(uint(cc)%32)
if cc<cd{eg=aP
eh=aQ
ei=cd
goto r
}
x=ef&255
aR=aQ
ae=aP-cd
aX:if x!=0{goto aY
}
cg=ae
ch=aR
ep=0
aZ:fU= *_i32(a,uint32(ad+(d+160)))
if fU!=0{goto a0
}
a1:fX= *_i32(a,uint32(ad+(d+200)))
if fX==0{goto s
}
if ac!=0{goto a2
}
s:aS=cg
ci=ch
es=1
a3:if aS<=7{goto a4
}
aT=aS
aU=ci
a5:ck=8
eu= *_i32(a,uint32(aO+148+int32(uint32(aU)>>(uint(aT-ck)%32))&255<<2))
cl=eu>>(uint(ck)%32)
if ck<cl{ev=aT
ew=aU
ex=cl
goto t
}
cm=eu&255
af=aU
H=aT-cl
a6:ez=int32(uint32(cm)>>4)
aV=cm&15
if aV!=0{goto a7
}
if ez!=15{ah=H
ai=af
goto n
}
cn=H
co=af
a8:eC=ez+es+1
if eC<64{aS=cn
ci=co
es=eC
goto a3
}
ah=cn
ai=co
n:eP=aN+1
gi= *_i32(a,uint32(l0)+356)
if eP<gi{aM=ah
ca=ai
aN=eP
goto aS
}
gj= *_i32(a,uint32(l0)+24)
gk= *_i32(a,uint32(b)+28)
gl= *_i32(a,uint32(b)+24)
eQ=ah
eR=ai
eS=gl
cB=gj
eT=gk
goto C
aT:fK= *_i32(a,uint32(l1+aN<<2))
ac=fK
goto aU
r:ej=Fn30499(m,b+24,eh,eg,ed,ei)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if ej<0{goto b
}
fO= *_i32(a,uint32(b)+32)
fP= *_i32(a,uint32(b)+36)
x=ej
aR=fO
ae=fP
goto aX
aV:fL=Fn30498(m,b+24,ca,aM,0)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if fL==0{goto b
}
ee= *_i32(a,uint32(b)+32)
cb= *_i32(a,uint32(b)+36)
if cb<8{eg=cb
eh=ee
ei=1
goto r
}
aP=cb
aQ=ee
goto aW
aY:if ae<x{goto a9
}
ek=ae
ce=aR
ba:cf= -1
el=cf<<(uint(x)%32)
em=ek-x
en=int32(int64(el)^int64(cf))&int32(uint32(ce)>>(uint(em)%32))
eo=1
cg=em
ch=ce
ep=int32(int64(en)+int64(cf<<(uint(x-eo)%32)))>>31&int32(int64(el)+int64(eo))+en
goto aZ
a9:fQ=Fn30498(m,b+24,aR,ae,x)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if fQ==0{goto b
}
fS= *_i32(a,uint32(b)+36)
fT= *_i32(a,uint32(b)+32)
ek=fS
ce=fT
goto ba
a2:aW=cg
cp=ch
cq=1
bb:if aW<=7{goto bc
}
aX=aW
aY=cp
bd:cs=8
eE= *_i32(a,uint32(aO+148+int32(uint32(aY)>>(uint(aX-cs)%32))&255<<2))
ct=eE>>(uint(cs)%32)
if cs<ct{eF=aX
eG=aY
eH=ct
goto u
}
cu=eE&255
ag=aY
I=aX-ct
be:eJ=int32(uint32(cu)>>4)
J=cu&15
if J!=0{goto bf
}
if eJ!=15{ah=I
ai=ag
goto n
}
cy=I
cz=ag
cA=cq+15
bg:if cA<63{aW=cy
cp=cz
cq=cA+1
goto bb
}
ah=cy
ai=cz
goto n
a0:fV= *_i32(a,uint32(ad+(l0+360)))
eq=b+8+fV<<2
fW= *_i32(a,uint32(eq))
er=fW+ep
*_i32(a,uint32(eq))=er
if ac==0{goto s
}
*_u16(a,uint32(ac))=uint16(er)
goto a1
t:ey=Fn30499(m,b+24,ew,ev,aO,ex)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if ey<0{goto b
}
f1= *_i32(a,uint32(b)+32)
f2= *_i32(a,uint32(b)+36)
cm=ey
af=f1
H=f2
goto a6
a4:fY=Fn30498(m,b+24,ci,aS,0)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if fY==0{goto b
}
et= *_i32(a,uint32(b)+32)
cj= *_i32(a,uint32(b)+36)
if cj<8{ev=cj
ew=et
ex=1
goto t
}
aT=cj
aU=et
goto a5
a7:if H<aV{goto bh
}
eA=H
eB=af
bi:cn=eA-aV
co=eB
goto a8
bh:f3=Fn30498(m,b+24,af,H,aV)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
if f3==0{goto b
}
f5= *_i32(a,uint32(b)+36)
f6= *_i32(a,uint32(b)+32)
eA=f5
eB=f6
goto bi
u:eI=Fn30499(m,b+24,eG,eF,aO,eH)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if eI<0{goto b
}
ga= *_i32(a,uint32(b)+32)
gb= *_i32(a,uint32(b)+36)
cu=eI
ag=ga
I=gb
goto be
bc:f7=Fn30498(m,b+24,cp,aW,0)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7==0{goto b
}
eD= *_i32(a,uint32(b)+32)
cr= *_i32(a,uint32(b)+36)
if cr<8{eF=cr
eG=eD
eH=1
goto u
}
aX=cr
aY=eD
goto bd
bf:if I<J{goto bj
}
eK=I
cv=ag
bk:eL=eJ+cq
gg= *_i32(a,uint32(eL<<2)+uint32(_consts[162]))
cw=1
cx= -1
eM=cx<<(uint(J)%32)
eN=eK-J
eO=int32(int64(eM)^int64(cx))&int32(uint32(cv)>>(uint(eN)%32))
gh=int32(int64(eO)+int64(cx<<(uint(J-cw)%32)))>>31&int32(int64(eM)|int64(cw))+eO
*_u16(a,uint32(ac+gg<<(uint(cw)%32)))=uint16(gh)
cy=eN
cz=cv
cA=eL
goto bg
bj:gc=Fn30498(m,b+24,ag,I,J)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
if gc==0{goto b
}
ge= *_i32(a,uint32(b)+36)
gf= *_i32(a,uint32(b)+32)
eK=ge
cv=gf
goto bk
}
func Fn31183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var H,eA,c,d,e,b8,b9,ar,f,as,z,ca,at,cb,cc,I int32
var J,cd,ce,eB,cf,eC,eD,b,cg,ch,au,g,av,A,ci,aw int32
var cj,ck,K,L,cl,cm,eE,eF,ax,N,cn,co,eG,cp,eH,cq int32
var eI,cr,eJ,eK,eL,ay,cs,ct,az,h,aA,B,cu,aB,cv,cw int32
var O,P,cx,cy,eM,i,cz,eN,cA,aC,cB,aD,cC,eO,aE,cD int32
var aF,aG,eP,aH,cE,eQ,cF,cG,Q,cH,eR,cI,cJ,eS,eT,eU int32
var cK,eV,eW,cL,eX,cM,cN,eY,aI,aJ,eZ,cO,e0,cP,e1,cQ int32
var cR,aK,j,aL,C,cS,aM,cT,cU,R,S,cV,cW,e2,k,cX int32
var e3,cY,aN,aO,aP,cZ,e4,aQ,c0,aR,c1,aS,c2,e5,c3,e6 int32
var aT,l,c4,e7,c5,aU,aV,aW,c6,e8,aX,c7,aY,c8,aZ,c9 int32
var e9,da,fa,a0,n,db,fb,dc,dd,T,a1,a2,fc,de,a3,fd int32
var a4,df,a5,fe,dg,a6,dh,ff,U,di,o,dj,fg,dk,a7,a8 int32
var dl,a9,fh,dm,dn,ba,fi,do,bb,bc,fj,dp,bd,dq,fk,V int32
var W,fl,fm,fn,fo,dr,ds,be,p,bf,D,dt,bg,du,dv,X int32
var Y,dw,dx,fp,q,dy,fq,dz,dA,Z,fr,fs,ft,fu,fv,fw int32
var aa,bh,ab,bi,dB,ac,bj,dC,ad,bk,dD,ae,bl,dE,af,bm int32
var dF,ag,bn,dG,ah,bo,dH,ai,bp,dI,aj,bq,dJ,ak,br,dK int32
var fx,dL,fy,dM,fz,dN,dO,bs,r,bt,E,dP,bu,dQ,dR,al int32
var am,dS,dT,fA,s,dU,fB,dV,bv,bw,bx,dW,fC,by,dX,bz int32
var fD,dY,bA,dZ,fE,bB,t,d0,fF,d1,bC,bD,bE,d2,bF,fG int32
var bG,d3,bH,fH,d4,bI,d5,fI,bJ,u,d6,fJ,d7,bK,bL,bM int32
var d8,bN,fK,bO,d9,bP,fL,ea,bQ,eb,fM,bR,v,ec,fN,ed int32
var bS,ee,bT,bU,fO,bV,bW,ef,eg,fP,bX,bY,eh,fQ,ei,ej int32
var F,fR,ek,el,bZ,w,b0,G,em,b1,en,eo,an,ao,ep,eq int32
var fS,x,er,fT,es,b2,b3,fU,et,b4,fV,b5,eu,b6,fW,ev int32
var b7,ew,fX,y,fY,ap,aq,ex,ey,ez,fZ,f0,f1,f2,f3 int32
H=0
eA=m.G0
c=eA-16
m.G0=c
d= *_i32(a,uint32(l3)+40)
*_i32(a,uint32(c)+8)=H
e= *_i32(a,uint32(l3))
if e&1==H{goto x
}
b= *_i32(a,uint32(l3)+36)
cg=9188654
ch=int32(*_u8(a,uint32(l0)))
if ch==0{goto y
}
au=l0+1
g=cg
av=6
A=ch
z:ci=int32(*_u8(a,uint32(g)))
if A!=ci{K=g
L=A
goto d
}
if ci==0{K=g
L=A
goto d
}
if av==0{K=g
L=A
goto d
}
aw=1
cj=g+aw
ck=int32(*_u8(a,uint32(au)))
if ck!=0{au=au+aw
g=cj
av=av-aw
A=ck
goto z
}
K=cj
L=0
d:cl=K
cm=L
A:eE=int32(*_u8(a,uint32(cl)))
if cm-eE==0{goto B
}
if e&16!=0{goto k
}
cs=9607950
ct=int32(*_u8(a,uint32(l0)))
if ct==0{goto C
}
az=l0+1
h=cs
aA=15
B=ct
D:cu=int32(*_u8(a,uint32(h)))
if B!=cu{O=h
P=B
goto e
}
if cu==0{O=h
P=B
goto e
}
if aA==0{O=h
P=B
goto e
}
aB=1
cv=h+aB
cw=int32(*_u8(a,uint32(az)))
if cw!=0{az=az+aB
h=cv
aA=aA-aB
B=cw
goto D
}
O=cv
P=0
e:cx=O
cy=P
E:eM=int32(*_u8(a,uint32(cx)))
if cy-eM!=0{goto k
}
i=l0
F:cz=int32(*_u8(a,uint32(i)))
if cz==0{cA=i
goto G
}
if cz!=32{goto H
}
eN=0
*_u8(a,uint32(i))=uint8(eN)
cA=i+1
G:aC=cA
I:cB=aC+1
aD=int32(*_i8(a,uint32(aC)))
cC=aD&255
if cC==32{aC=cB
goto I
}
eO=int32(*_u8(a,uint32(int32(uint32(cC)>>3))+uint32(_consts[163])))
if int32(uint32(eO)>>(uint(aD&7)%32))&1!=0{goto J
}
Q=2
K: *_i32(a,uint32(b)+68)=Q
cH=b+68
eR= *_i32(a,uint32(l3)+44)
if uint32(Q)<=uint32(int32(uint32(eR)>>2)){goto L
}
cI=cH
M: *_i32(a,uint32(cI))=0
*_i32(a,uint32(c)+8)=6
a:f3= *_i32(a,uint32(c)+8)
m.G0=c+16
return f3
x:b8=9187620
b9=int32(*_u8(a,uint32(l0)))
if b9==0{goto N
}
ar=l0+1
f=b8
as=8
z=b9
O:ca=int32(*_u8(a,uint32(f)))
if z!=ca{I=f
J=z
goto f
}
if ca==0{I=f
J=z
goto f
}
if as==0{I=f
J=z
goto f
}
at=1
cb=f+at
cc=int32(*_u8(a,uint32(ar)))
if cc!=0{ar=ar+at
f=cb
as=as-at
z=cc
goto O
}
I=cb
J=0
f:cd=I
ce=J
P:eB=int32(*_u8(a,uint32(cd)))
if ce-eB!=0{goto Q
}
*_i32(a,uint32(l3))=e|1
cf=Fn30728(m,d,132,c+8)
a=m.M
eC=m.ExcPending
if eC!=0{goto b
}
*_i32(a,uint32(l3)+36)=cf
eD= *_i32(a,uint32(c)+8)
if eD!=0{goto a
}
*_i32(a,uint32(cf)+96)=d
goto a
N:cd=b8
ce=0
goto P
Q: *_i32(a,uint32(c)+8)=176
goto a
b:return 0
y:cl=cg
cm=0
goto A
B:if e&8192==0{goto a
}
eF= *_i32(a,uint32(b)+96)
ax=0
*_i32(a,uint32(c)+12)=ax
N=l1-7
if N==ax{ay=ax
goto l
}
cn= *_i32(a,uint32(b)+84)
co=l1-6
eG= *_i32(a,uint32(b)+80)
cp=Fn30786(m,eF,1,cn,cn+co,eG,c+12)
a=m.M
eH=m.ExcPending
if eH!=0{goto b
}
*_i32(a,uint32(b)+80)=cp
cq= *_i32(a,uint32(c)+12)
if cq!=0{ay=cq
goto l
}
eI= *_i32(a,uint32(b)+84)
cr=cp+eI
if N!=0{goto R
}
S:eJ=0
*_u8(a,uint32(cr+N))=uint8(eJ)
eK= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=eK+co
eL= *_i32(a,uint32(c)+12)
ay=eL
l: *_i32(a,uint32(c)+8)=ay
goto a
R:base.MemoryCopy(m,cr,l0+7,N)
goto S
k:cQ=9607765
cR=int32(*_u8(a,uint32(l0)))
if cR==0{goto T
}
aK=l0+1
j=cQ
aL=15
C=cR
U:cS=int32(*_u8(a,uint32(j)))
if C!=cS{R=j
S=C
goto g
}
if cS==0{R=j
S=C
goto g
}
if aL==0{R=j
S=C
goto g
}
aM=1
cT=j+aM
cU=int32(*_u8(a,uint32(aK)))
if cU!=0{aK=aK+aM
j=cT
aL=aL-aM
C=cU
goto U
}
R=cT
S=0
g:cV=R
cW=S
V:e2=int32(*_u8(a,uint32(cV)))
if cW-e2==0{goto W
}
dr=9607869
ds=int32(*_u8(a,uint32(l0)))
if ds==0{goto X
}
be=l0+1
p=dr
bf=4
D=ds
Y:dt=int32(*_u8(a,uint32(p)))
if D!=dt{X=p
Y=D
goto h
}
if dt==0{X=p
Y=D
goto h
}
if bf==0{X=p
Y=D
goto h
}
bg=1
du=p+bg
dv=int32(*_u8(a,uint32(be)))
if dv!=0{be=be+bg
p=du
bf=bf-bg
D=dv
goto Y
}
X=du
Y=0
h:dw=X
dx=Y
Z:fp=int32(*_u8(a,uint32(dw)))
if dx-fp==0{goto aa
}
dN=9608839
dO=int32(*_u8(a,uint32(l0)))
if dO==0{goto ab
}
bs=l0+1
r=dN
bt=4
E=dO
ac:dP=int32(*_u8(a,uint32(r)))
if E!=dP{al=r
am=E
goto i
}
if dP==0{al=r
am=E
goto i
}
if bt==0{al=r
am=E
goto i
}
bu=1
dQ=r+bu
dR=int32(*_u8(a,uint32(bs)))
if dR!=0{bs=bs+bu
r=dQ
bt=bt-bu
E=dR
goto ac
}
al=dQ
am=0
i:dS=al
dT=am
ad:fA=int32(*_u8(a,uint32(dS)))
if dT-fA==0{goto ae
}
ek=9607943
el=int32(*_u8(a,uint32(l0)))
if el==0{goto af
}
bZ=l0+1
w=ek
b0=5
G=el
ag:em=int32(*_u8(a,uint32(w)))
if G!=em{an=w
ao=G
goto j
}
if em==0{an=w
ao=G
goto j
}
if b0==0{an=w
ao=G
goto j
}
b1=1
en=w+b1
eo=int32(*_u8(a,uint32(bZ)))
if eo!=0{bZ=bZ+b1
w=en
b0=b0-b1
G=eo
goto ag
}
an=en
ao=0
j:ep=an
eq=ao
ah:fS=int32(*_u8(a,uint32(ep)))
if eq-fS==0{goto ai
}
*_i32(a,uint32(c)+8)=3
goto a
C:cx=cs
cy=0
goto E
H:i=i+1
goto F
L:cJ=0
eS=Fn30732(m,d,16,cJ,Q,cJ,c+8)
a=m.M
eT=m.ExcPending
if eT!=0{goto b
}
*_i32(a,uint32(b)+76)=eS
eU= *_i32(a,uint32(c)+8)
if eU!=0{goto aj
}
cK=Fn30775(m,d,24,c+8)
a=m.M
eV=m.ExcPending
if eV!=0{goto b
}
*_i32(a,uint32(b)+88)=cK
eW= *_i32(a,uint32(c)+8)
if eW!=0{goto a
}
cL=Fn30736(m,cK,d)
a=m.M
eX=m.ExcPending
if eX!=0{goto b
}
*_i32(a,uint32(c)+8)=cL
if cL!=0{goto a
}
cM=b+108
cN=Fn30736(m,cM,d)
a=m.M
eY=m.ExcPending
if eY!=0{goto b
}
*_i32(a,uint32(c)+8)=cN
if cN!=0{goto a
}
aI=25738096
aJ=0
ak:eZ= *_i32(a,uint32(aI))
cO=Fn30743(m,eZ,aJ,cM,d)
a=m.M
e0=m.ExcPending
if e0!=0{goto b
}
*_i32(a,uint32(c)+8)=cO
if cO!=0{goto a
}
cP=aJ+1
if cP!=82{aI=aI+16
aJ=cP
goto ak
}
*_i32(a,uint32(l4))=19946
e1= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=e1|16
goto a
J:aE=cB
cD=aD
aF=0
al:if 429496728<=uint32(aF){goto am
}
aG=int32(*_i8(a,uint32(aE)))
eP=int32(*_u8(a,uint32(cD)+uint32(_consts[164])))
aH=eP+aF*10
cE=1
eQ=int32(*_u8(a,uint32(int32(uint32(aG&248)>>3))+uint32(_consts[163])))
if int32(uint32(eQ)>>(uint(aG&7)%32))&cE!=0{aE=aE+cE
cD=aG
aF=aH
goto al
}
cF=2
if uint32(aH)<=uint32(cF){goto an
}
cG=aH
ao:Q=cG
goto K
am: *_i32(a,uint32(b)+68)= -1
cI=b+68
goto M
an:cG=cF
goto ao
aj: *_i32(a,uint32(cH))=0
goto a
T:cV=cQ
cW=0
goto V
W:k=l0
ap:cX=int32(*_u8(a,uint32(k)))
if cX==0{cY=k
goto aq
}
if cX!=32{goto ar
}
e3=0
*_u8(a,uint32(k))=uint8(e3)
cY=k+1
aq:aN=cY
as:aO=aN+1
aP=int32(*_i8(a,uint32(aN)))
cZ=aP&255
if cZ==32{aN=aO
goto as
}
e4=int32(*_u8(a,uint32(int32(uint32(cZ)>>3))+uint32(_consts[163])))
if int32(uint32(e4)>>(uint(aP&7)%32))&1==0{goto at
}
aQ=0
c0=aP
aR=aO
au:c1=65535
if 6551<uint32(aQ&c1){aT=c1
goto m
}
aS=int32(*_i8(a,uint32(aR)))
c2=1
e5=int32(*_u8(a,uint32(c0)+uint32(_consts[164])))
c3=e5+aQ*10
e6=int32(*_u8(a,uint32(int32(uint32(aS&248)>>3))+uint32(_consts[163])))
if int32(uint32(e6)>>(uint(aS&7)%32))&c2!=0{aQ=c3
c0=aS
aR=aR+c2
goto au
}
aT=c3
m: *_u16(a,uint32(b)+4)=uint16(aT)
l=aO-1
av:c4=int32(*_u8(a,uint32(l)))
if c4==0{c5=l
goto aw
}
if c4!=32{goto ax
}
e7=0
*_u8(a,uint32(l))=uint8(e7)
c5=l+1
aw:aU=c5
ay:aV=aU+1
aW=int32(*_i8(a,uint32(aU)))
c6=aW&255
if c6==32{aU=aV
goto ay
}
e8=int32(*_u8(a,uint32(int32(uint32(c6)>>3))+uint32(_consts[163])))
if int32(uint32(e8)>>(uint(aW&7)%32))&1==0{goto az
}
aX=0
c7=aW
aY=aV
aA:c8=65535
if 6551<uint32(aX&c8){a0=c8
goto n
}
aZ=int32(*_i8(a,uint32(aY)))
c9=1
e9=int32(*_u8(a,uint32(c7)+uint32(_consts[164])))
da=e9+aX*10
fa=int32(*_u8(a,uint32(int32(uint32(aZ&248)>>3))+uint32(_consts[163])))
if int32(uint32(fa)>>(uint(aZ&7)%32))&c9!=0{aX=da
c7=aZ
aY=aY+c9
goto aA
}
a0=da
n: *_u16(a,uint32(b)+6)=uint16(a0)
n=aV-1
aB:db=int32(*_u8(a,uint32(n)))
if db==0{dc=n
goto aC
}
if db!=32{goto aD
}
fb=0
*_u8(a,uint32(n))=uint8(fb)
dc=n+1
aC:dd=dc-1
aE:T=dd+1
a1=int32(*_u8(a,uint32(T)))
if a1==32{dd=T
goto aE
}
a2=0
fc=base.B2i32(a1==45)
de=T+fc
a3=int32(*_i8(a,uint32(de)))
fd=int32(*_u8(a,uint32(int32(uint32(a3&248)>>3))+uint32(_consts[163])))
if int32(uint32(fd)>>(uint(a3&7)%32))&1==a2{U=a2
goto o
}
a4=a2
df=a3
a5=de+1
aF:if 3274<base.I32_extend16_s(a4){goto aG
}
fe=int32(*_u8(a,uint32(df)+uint32(_consts[164])))
dg=fe+a4*10
a6=int32(*_i8(a,uint32(a5)))
dh=1
ff=int32(*_u8(a,uint32(int32(uint32(a6&248)>>3))+uint32(_consts[163])))
if int32(uint32(ff)>>(uint(a6&7)%32))&dh!=0{a4=dg
df=a6
a5=a5+dh
goto aF
}
U=dg
o:if a1==45{goto aH
}
di=U
aI: *_u16(a,uint32(b)+8)=uint16(di)
o=T
aJ:dj=int32(*_u8(a,uint32(o)))
if dj==0{dk=o
goto aK
}
if dj!=32{goto aL
}
fg=0
*_u8(a,uint32(o))=uint8(fg)
dk=o+1
aK:a7=dk
aM:a8=int32(*_u8(a,uint32(a7)))
dl=a7+1
if a8==32{a7=dl
goto aM
}
a9=0
fh=base.B2i32(a8==45)
dm=dl+fh
dn=1
ba=int32(*_i8(a,uint32(dm-dn)))
fi=int32(*_u8(a,uint32(int32(uint32(ba&248)>>3))+uint32(_consts[163])))
if int32(uint32(fi)>>(uint(ba&7)%32))&dn==a9{V=a9
goto p
}
do=ba
bb=a9
bc=dm
aN:if 3274<base.I32_extend16_s(bb){goto aO
}
fj=int32(*_u8(a,uint32(do)+uint32(_consts[164])))
dp=fj+bb*10
bd=int32(*_i8(a,uint32(bc)))
dq=1
fk=int32(*_u8(a,uint32(int32(uint32(bd&248)>>3))+uint32(_consts[163])))
if int32(uint32(fk)>>(uint(bd&7)%32))&dq!=0{do=bd
bb=dp
bc=bc+dq
goto aN
}
V=dp
p:if a8==45{goto aP
}
W=V
aQ: *_u16(a,uint32(b)+10)=uint16(W)
fl= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=fl|8
fm=0-W
*_u16(a,uint32(b)+14)=uint16(fm)
fn=int32(*_u16(a,uint32(b)+6))
fo=fn+W
*_u16(a,uint32(b)+12)=uint16(fo)
goto a
ar:k=k+1
goto ap
at:aT=0
goto m
ax:l=l+1
goto av
az:a0=0
goto n
aD:n=n+1
goto aB
aG:U=32767
goto o
aH:di=0-U
goto aI
aL:o=o+1
goto aJ
aO:V=32767
goto p
aP:W=0-V
goto aQ
X:dw=dr
dx=0
goto Z
aa:q=l0
aR:dy=int32(*_u8(a,uint32(q)))
if dy==0{dz=q
goto aS
}
if dy!=32{goto aT
}
fq=0
*_u8(a,uint32(q))=uint8(fq)
dz=q+1
aS:dA=dz-1
aU:Z=dA+1
fr=int32(*_u8(a,uint32(Z)))
if fr==32{dA=Z
goto aU
}
fs= *_i32(a,uint32(b))
Fn30730(m,d,fs)
a=m.M
ft=m.ExcPending
if ft!=0{goto b
}
*_i32(a,uint32(b))=0
fu=Fn30840(m,d,Z,c+8)
a=m.M
fv=m.ExcPending
if fv!=0{goto b
}
*_i32(a,uint32(b))=fu
fw= *_i32(a,uint32(c)+8)
if fw!=0{goto a
}
aa=Z
aV:bh=int32(*_u8(a,uint32(aa)))
if bh==0{goto q
}
if bh==45{goto q
}
aa=aa+1
goto aV
aT:q=q+1
goto aR
aW:ab=aa+base.B2i32(bh!=0)
aX:bi=int32(*_u8(a,uint32(ab)))
if bi!=0{goto aY
}
dB=0
aZ:if dB!=0{goto a0
}
ac=ab+base.B2i32(bi!=0)
a1:bj=int32(*_u8(a,uint32(ac)))
if bj!=0{goto a2
}
dC=0
a3:if dC!=0{goto a4
}
ad=ac+base.B2i32(bj!=0)
a5:bk=int32(*_u8(a,uint32(ad)))
if bk!=0{goto a6
}
dD=0
a7:if dD!=0{goto a8
}
ae=ad+base.B2i32(bk!=0)
a9:bl=int32(*_u8(a,uint32(ae)))
if bl!=0{goto ba
}
dE=0
bb:if dE!=0{goto bc
}
af=ae+base.B2i32(bl!=0)
bd:bm=int32(*_u8(a,uint32(af)))
if bm!=0{goto be
}
dF=0
bf:if dF!=0{goto bg
}
ag=af+base.B2i32(bm!=0)
bh:bn=int32(*_u8(a,uint32(ag)))
if bn!=0{goto bi
}
dG=0
bj:if dG!=0{goto bk
}
ah=ag+base.B2i32(bn!=0)
bl:bo=int32(*_u8(a,uint32(ah)))
if bo!=0{goto bm
}
dH=0
bn:if dH!=0{goto bo
}
ai=ah+base.B2i32(bo!=0)
bp:bp=int32(*_u8(a,uint32(ai)))
if bp!=0{goto bq
}
dI=0
br:if dI!=0{goto bs
}
aj=ai+base.B2i32(bp!=0)
bt:bq=int32(*_u8(a,uint32(aj)))
if bq!=0{goto bu
}
dJ=0
bv:if dJ!=0{goto bw
}
ak=aj+base.B2i32(bq!=0)
bx:br=int32(*_u8(a,uint32(ak)))
if br!=0{goto by
}
dK=0
bz:if dK!=0{goto bA
}
fx=int32(*_i8(a,uint32(ak+base.B2i32(br!=0))))
dL=base.I32_rotl(fx-67,int32(31))
if uint32(dL)<22{goto bB
}
dM=8
bC: *_i32(a,uint32(b)+28)=dM
fz= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=fz|2
goto a
q:goto aW
aY:dB=base.B2i32(bi!=45)
goto aZ
a0:ab=ab+1
goto aX
a2:dC=base.B2i32(bj!=45)
goto a3
a4:ac=ac+1
goto a1
a6:dD=base.B2i32(bk!=45)
goto a7
a8:ad=ad+1
goto a5
ba:dE=base.B2i32(bl!=45)
goto bb
bc:ae=ae+1
goto a9
be:dF=base.B2i32(bm!=45)
goto bf
bg:af=af+1
goto bd
bi:dG=base.B2i32(bn!=45)
goto bj
bk:ag=ag+1
goto bh
bm:dH=base.B2i32(bo!=45)
goto bn
bo:ah=ah+1
goto bl
bq:dI=base.B2i32(bp!=45)
goto br
bs:ai=ai+1
goto bp
bu:dJ=base.B2i32(bq!=45)
goto bv
bw:aj=aj+1
goto bt
by:dK=base.B2i32(br!=45)
goto bz
bA:ak=ak+1
goto bx
bB:fy=int32(*_u8(a,uint32(dL)+uint32(_consts[165])))
dM=fy
goto bC
ab:dS=dN
dT=0
goto ad
ae:s=l0
bD:dU=int32(*_u8(a,uint32(s)))
if dU==0{dV=s
goto bE
}
if dU!=32{goto bF
}
fB=0
*_u8(a,uint32(s))=uint8(fB)
dV=s+1
bE:bv=dV
bG:bw=bv+1
bx=int32(*_i8(a,uint32(bv)))
dW=bx&255
if dW==32{bv=bw
goto bG
}
fC=int32(*_u8(a,uint32(int32(uint32(dW)>>3))+uint32(_consts[163])))
if int32(uint32(fC)>>(uint(bx&7)%32))&1==0{bB=H
goto r
}
by=bw
dX=bx
bz=H
bH:if 429496727<uint32(bz){goto bI
}
fD=int32(*_u8(a,uint32(dX)+uint32(_consts[164])))
dY=fD+bz*10
bA=int32(*_i8(a,uint32(by)))
dZ=1
fE=int32(*_u8(a,uint32(int32(uint32(bA&248)>>3))+uint32(_consts[163])))
if int32(uint32(fE)>>(uint(bA&7)%32))&dZ!=0{by=by+dZ
dX=bA
bz=dY
goto bH
}
bB=dY
r: *_i32(a,uint32(b)+16)=bB
t=bw-1
bJ:d0=int32(*_u8(a,uint32(t)))
if d0==0{d1=t
goto bK
}
if d0!=32{goto bL
}
fF=0
*_u8(a,uint32(t))=uint8(fF)
d1=t+1
bK:bC=d1
bM:bD=bC+1
bE=int32(*_i8(a,uint32(bC)))
d2=bE&255
if d2==32{bC=bD
goto bM
}
bF=0
fG=int32(*_u8(a,uint32(int32(uint32(d2)>>3))+uint32(_consts[163])))
if int32(uint32(fG)>>(uint(bE&7)%32))&1==bF{bJ=bF
goto s
}
bG=bD
d3=bE
bH=bF
bN:if 429496727<uint32(bH){goto bO
}
fH=int32(*_u8(a,uint32(d3)+uint32(_consts[164])))
d4=fH+bH*10
bI=int32(*_i8(a,uint32(bG)))
d5=1
fI=int32(*_u8(a,uint32(int32(uint32(bI&248)>>3))+uint32(_consts[163])))
if int32(uint32(fI)>>(uint(bI&7)%32))&d5!=0{bG=bG+d5
d3=bI
bH=d4
goto bN
}
bJ=d4
s: *_i32(a,uint32(b)+20)=bJ
u=bD-1
bP:d6=int32(*_u8(a,uint32(u)))
if d6==0{d7=u
goto bQ
}
if d6!=32{goto bR
}
fJ=0
*_u8(a,uint32(u))=uint8(fJ)
d7=u+1
bQ:bK=d7
bS:bL=bK+1
bM=int32(*_i8(a,uint32(bK)))
d8=bM&255
if d8==32{bK=bL
goto bS
}
bN=0
fK=int32(*_u8(a,uint32(int32(uint32(d8)>>3))+uint32(_consts[163])))
if int32(uint32(fK)>>(uint(bM&7)%32))&1==bN{bR=bN
goto t
}
bO=bL
d9=bM
bP=bN
bT:if 429496727<uint32(bP){goto bU
}
fL=int32(*_u8(a,uint32(d9)+uint32(_consts[164])))
ea=fL+bP*10
bQ=int32(*_i8(a,uint32(bO)))
eb=1
fM=int32(*_u8(a,uint32(int32(uint32(bQ&248)>>3))+uint32(_consts[163])))
if int32(uint32(fM)>>(uint(bQ&7)%32))&eb!=0{bO=bO+eb
d9=bQ
bP=ea
goto bT
}
bR=ea
t: *_i32(a,uint32(b)+24)=bR
v=bL-1
bV:ec=int32(*_u8(a,uint32(v)))
if ec==0{ed=v
goto bW
}
if ec!=32{goto bX
}
fN=0
*_u8(a,uint32(v))=uint8(fN)
ed=v+1
bW:bS=ed
bY:ee=bS+1
bT=int32(*_i8(a,uint32(bS)))
bU=bT&255
if bU==32{bS=ee
goto bY
}
if bU==0{goto u
}
fO=int32(*_u8(a,uint32(int32(uint32(bU)>>3))+uint32(_consts[163])))
if int32(uint32(fO)>>(uint(bT&7)%32))&1==0{goto u
}
bV=ee
bW=0
ef=bT
bZ:eg=8
if 6551<uint32(bW&65535){F=eg
goto c
}
fP=int32(*_u8(a,uint32(ef)+uint32(_consts[164])))
bX=fP+bW*10
bY=int32(*_i8(a,uint32(bV)))
eh=1
fQ=int32(*_u8(a,uint32(int32(uint32(bY&248)>>3))+uint32(_consts[163])))
if int32(uint32(fQ)>>(uint(bY&7)%32))&eh!=0{bV=bV+eh
bW=bX
ef=bY
goto bZ
}
ei=bX&65535
if 4<uint32(ei){F=eg
goto c
}
if 2<uint32(ei){F=4
goto c
}
ej=2
if bX&65535==ej{F=ej
goto c
}
u:F=1
c: *_u16(a,uint32(b)+92)=uint16(F)
fR= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=fR|4
goto a
bF:s=s+1
goto bD
bI:bB= -1
goto r
bL:t=t+1
goto bJ
bO:bJ= -1
goto s
bR:u=u+1
goto bP
bU:bR= -1
goto t
bX:v=v+1
goto bV
v:ez=0
fZ=Fn30732(m,d,36,ez,ey,ez,c+8)
a=m.M
f0=m.ExcPending
if f0!=0{goto b
}
*_i32(a,uint32(b)+52)=fZ
f1= *_i32(a,uint32(c)+8)
if f1!=0{goto a
}
*_i32(a,uint32(l4))=19947
f2= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=f2|32
goto a
b0: *_i32(a,uint32(c)+8)=179
goto a
af:ep=ek
eq=0
goto ah
ai:if e&2==0{goto b1
}
if e&4==0{goto b2
}
if e&8==0{goto b0
}
x=l0
b3:er=int32(*_u8(a,uint32(x)))
if er==0{es=x
goto b4
}
if er!=32{goto b5
}
fT=0
*_u8(a,uint32(x))=uint8(fT)
es=x+1
b4:b2=es-1
b6:b3=b2+1
fU=int32(*_u8(a,uint32(b3)))
if fU==32{b2=b3
goto b6
}
et=0
b4=int32(*_i8(a,uint32(b3)))
fV=int32(*_u8(a,uint32(int32(uint32(b4&248)>>3))+uint32(_consts[163])))
if int32(uint32(fV)>>(uint(b4&7)%32))&1==et{y=et
goto w
}
b5=0
eu=b4
b6=b2+2
b7:if 429496727<uint32(b5){y= -1
goto w
}
fW=int32(*_u8(a,uint32(eu)+uint32(_consts[164])))
ev=fW+b5*10
b7=int32(*_i8(a,uint32(b6)))
ew=1
fX=int32(*_u8(a,uint32(int32(uint32(b7&248)>>3))+uint32(_consts[163])))
if int32(uint32(fX)>>(uint(b7&7)%32))&ew!=0{b5=ev
eu=b7
b6=b6+ew
goto b7
}
y=ev
w: *_i32(a,uint32(l3)+4)=y
*_i32(a,uint32(b)+44)=y
fY= *_i32(a,uint32(l3)+44)
ap=base.I32_div_u_s(fY,int32(20))
if uint32(ap)<uint32(y){goto b8
}
aq=y
b9:if aq==0{goto ca
}
if uint32(aq)<1114112{ey=aq
goto v
}
*_i32(a,uint32(c)+8)=6
goto a
b1: *_i32(a,uint32(c)+8)=177
goto a
b2: *_i32(a,uint32(c)+8)=178
goto a
b5:x=x+1
goto b3
b8: *_i32(a,uint32(l3)+4)=ap
*_i32(a,uint32(b)+44)=ap
aq=ap
goto b9
ca:ex=64
*_i32(a,uint32(b)+44)=ex
ey=ex
goto v
}
func Fn32506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var aj,bp,c,ak,bq,al,br,e,f,bs,bt,am,bu,bv,bw,an int32
var bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM int32
var bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b int32
var b2,w,ao,b3,b4,b5,b6,b7,I,ap,b8,J,aq,ar,b9,ca int32
var as,cb,cc,cd,at,au,K,av,aw,ce,ax,cf,cg,L,ay,ch int32
var ci,cj,r,ck,g,h,az,cl,cm,cn,aA,co,cp,cq,i,j int32
var aB,cr,cs,ct,aC,cu,cv,cw,cx,cy,cz,cA,N,aD,cB,cC int32
var O,cD,cE,cF,cG,cH,cI,P,aE,Q,cJ,R,cK,aF,aG,cL int32
var cM,x,aH,cN,q,S,y,cO,l,cP,aI,cQ,cR,cS,z,aJ int32
var cT,cU,n,cV,aK,cW,cX,cY,A,aL,cZ,s,T,U,o,c0 int32
var aM,c1,c2,c3,B,aN,c4,aO,V,aP,aQ,p,c5,aR,c6,c7 int32
var c8,C,aS,c9,aT,W,D,X,k,E,da,Y,db,dc,dd,de int32
var u,Z,aU,df,aV,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq int32
var dr,ds,dt,du,dv,dw,dx,aW,aX,dy,aa,dz,dA,d,dB,aY int32
var dC,dD,F,aZ,t,ab,ac,G,dE,a0,dF,dG,a1,a2,dH,dI int32
var dJ,a3,a4,dK,dL,dM,dN,dO,dP,dQ,v,dR,dS,dT,dU,dV int32
var dW,dX,dY,dZ,d0,d1,d2,d3,d4,a5,d5,d6,d7,d8,d9,ea int32
var eb,ec,ed,ee,ef,eg,a6,eh,ei,ej,ek,el,em,en,eo,ep int32
var eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF int32
var eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV int32
var eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb int32
var fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr int32
var fs,ft,fu,fv,fw,fx,a7,a8,ad,a9,ba,fy,bb,fz,fA,ae int32
var bc,fB,fC,fD,fE,fF,bd,be,af,bf,bg,fG,bh,fH,fI,ag int32
var bi,fJ,fK,fL,fM,fN,bj,bk,ah,bl,bm,fO,bn,fP,fQ,ai int32
var bo,fR,fS,fT int32
var H,fU,fV,fW,fX,fY,fZ,f0 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bB,bD,bF,bH,bJ,bL,bN,bP,bR,bT,bV,bX,bZ,b9,cp,cv
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cz,di,dl,dn,dp,dr,dt,dv,dF,dK,dU,dX,dZ,d1,d3,d5
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=d7,d9,eb,ed,ef,em,eo,eq,es,eu,ew,ey,eA,eC,eE,eG
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eI,eK,eM,eO,eQ,eS,eU,eW,eY,e0,e2,e4,e6,e8,fa,fc
_,_,_,_,_,_=fe,fg,fi,fk,fm,fo
aj=0
bp=m.G0
c=bp-832
m.G0=c
ak=int32(*_i8(a,uint32(l1)+10))
if ak== -1{goto s
}
bq= *_i32(a,uint32(ak<<2)+uint32(_consts[166]))
al=bq
t:br=int32(*_u8(a,uint32(al)))
if br!=0{goto u
}
b1=m.G0
b=b1-2592
m.G0=b
b2= *_i32(a,uint32(l7))
if 0<b2{goto b
}
if l6==0{goto v
}
H=0
*_i64(a,uint32(b)+2584)=H
w=0
*_i32(a,uint32(b)+2580)=w
*_u8(a,uint32(b)+2544)=uint8(w)
ao=8
*_i32(a,uint32(b)+2540)=ao
*_i64(a,uint32(b)+2528)=H
*_i32(a,uint32(b)+2536)=b+2548
*_i64(a,uint32(b)+2520)=H
*_i32(a,uint32(b)+2516)=w
*_u8(a,uint32(b)+2480)=uint8(w)
*_i32(a,uint32(b)+2476)=ao
*_i32(a,uint32(b)+2472)=b+2484
*_i64(a,uint32(b)+2464)=H
fU=Fn32479(m,l1,l7)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if fU!=0{goto w
}
x:Fn32474(m,b+1568,l1,l7)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(l7))
if b6<=0{goto y
}
fw= *_i32(a,uint32(b)+1620)
Fn33742(m,fw)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
a7= *_i32(a,uint32(b)+1572)
if 0<a7{goto z
}
A:fB=int32(*_u8(a,uint32(b)+1584))
if fB==0{goto c
}
fC= *_i32(a,uint32(b)+1576)
Fn34280(m,fC)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
c:fE= *_i32(a,uint32(b)+2516)
Fn33742(m,fE)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
bd= *_i32(a,uint32(b)+2468)
if 0<bd{goto B
}
C:fJ=int32(*_u8(a,uint32(b)+2480))
if fJ!=0{goto D
}
E:fM= *_i32(a,uint32(b)+2580)
Fn33742(m,fM)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
bj= *_i32(a,uint32(b)+2532)
if 0<bj{goto F
}
G:fR=int32(*_u8(a,uint32(b)+2544))
if fR==0{goto b
}
fS= *_i32(a,uint32(b)+2536)
Fn34280(m,fS)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
b:m.G0=b+2592
*_i32(a,uint32(l6)+780)=l5
*_i32(a,uint32(l6)+776)=l4
H:m.G0=c+832
return
s:al=9844351
goto t
u:e=2
*_u16(a,uint32(c)+772)=uint16(e)
*_u16(a,uint32(c)+708)=uint16(e)
*_u16(a,uint32(c)+644)=uint16(e)
*_u16(a,uint32(c)+580)=uint16(e)
*_u16(a,uint32(c)+516)=uint16(e)
*_u16(a,uint32(c)+452)=uint16(e)
*_u16(a,uint32(c)+388)=uint16(e)
*_u16(a,uint32(c)+324)=uint16(e)
*_u16(a,uint32(c)+260)=uint16(e)
*_u16(a,uint32(c)+196)=uint16(e)
*_u16(a,uint32(c)+132)=uint16(e)
*_u16(a,uint32(c)+68)=uint16(e)
f=26254004
*_i32(a,uint32(c)+768)=f
*_i32(a,uint32(c)+704)=f
*_i32(a,uint32(c)+640)=f
*_i32(a,uint32(c)+576)=f
*_i32(a,uint32(c)+512)=f
*_i32(a,uint32(c)+448)=f
*_i32(a,uint32(c)+384)=f
*_i32(a,uint32(c)+320)=f
*_i32(a,uint32(c)+256)=f
*_i32(a,uint32(c)+192)=f
*_i32(a,uint32(c)+128)=f
*_i32(a,uint32(c)+64)=f
Fn32507(m,l0,l1,l2,l3,c- -64,l7)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn32508(m,l0,l1,c- -64,l7)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
am=c+704
bu= *_i32(a,uint32(l7))
if 0<bu{goto j
}
*_i32(a,uint32(l6)+780)=l5
*_i32(a,uint32(l6)+776)=l4
Fn32509(m,l6,c- -64,43,l7)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=int32(*_u8(a,uint32(c)+708))
if bw&1!=0{goto j
}
an=Fn35514(m,c,am)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l7))
bz=Fn32510(m,an,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(l6)+784)=bz
bB=Fn35521(m,an)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
j:bD=Fn35521(m,c+768)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn35521(m,am)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn35521(m,c+640)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn35521(m,c+576)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn35521(m,c+512)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn35521(m,c+448)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn35521(m,c+384)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=Fn35521(m,c+320)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn35521(m,c+256)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn35521(m,c+192)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn35521(m,c+128)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn35521(m,c- -64)
a=m.M
b0=m.ExcPending
if b0==0{goto H
}
a:return
v: *_i32(a,uint32(l7))=5
goto b
w:fV=Fn32479(m,l1,l7)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i64(a,uint32(b)+2520)=fV
goto x
y:b7= *_i32(a,uint32(b)+1572)
if 0<b7{goto I
}
J:cc= *_i32(a,uint32(b)+1620)
Fn33742(m,cc)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
at= *_i32(a,uint32(b)+1572)
if 0<at{goto K
}
L:ch=int32(*_u8(a,uint32(b)+1584))
if ch!=0{goto M
}
N:r=Fn32514(m,b+2344,l0,8907198,8662110)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
g=2
*_u16(a,uint32(b)+2276)=uint16(g)
h=26254004
*_i32(a,uint32(b)+2272)=h
*_u16(a,uint32(b)+2212)=uint16(g)
*_i32(a,uint32(b)+2208)=h
*_u16(a,uint32(b)+2148)=uint16(g)
*_i32(a,uint32(b)+2144)=h
*_u16(a,uint32(b)+2084)=uint16(g)
*_i32(a,uint32(b)+2080)=h
*_u16(a,uint32(b)+2020)=uint16(g)
*_i32(a,uint32(b)+2016)=h
*_u16(a,uint32(b)+1956)=uint16(g)
*_i32(a,uint32(b)+1952)=h
*_u16(a,uint32(b)+1892)=uint16(g)
*_i32(a,uint32(b)+1888)=h
*_u16(a,uint32(b)+1828)=uint16(g)
*_i32(a,uint32(b)+1824)=h
*_u16(a,uint32(b)+1764)=uint16(g)
*_i32(a,uint32(b)+1760)=h
*_u16(a,uint32(b)+1700)=uint16(g)
*_i32(a,uint32(b)+1696)=h
*_u16(a,uint32(b)+1636)=uint16(g)
*_i32(a,uint32(b)+1632)=h
*_u16(a,uint32(b)+1572)=uint16(g)
*_i32(a,uint32(b)+1568)=h
az=Fn34402(m,b+1532,l0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(r)+8)
cn=int32(*_u8(a,uint32(r)+4))
if cn!=0{goto O
}
aA=cm
P:Fn32515(m,b+2528,az,l2,aA,b+1568,l7)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=Fn34397(m,az)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
i=2
*_u16(a,uint32(b)+1460)=uint16(i)
j=26254004
*_i32(a,uint32(b)+1456)=j
*_u16(a,uint32(b)+1396)=uint16(i)
*_i32(a,uint32(b)+1392)=j
*_u16(a,uint32(b)+1332)=uint16(i)
*_i32(a,uint32(b)+1328)=j
*_u16(a,uint32(b)+1268)=uint16(i)
*_i32(a,uint32(b)+1264)=j
*_u16(a,uint32(b)+1204)=uint16(i)
*_i32(a,uint32(b)+1200)=j
*_u16(a,uint32(b)+1140)=uint16(i)
*_i32(a,uint32(b)+1136)=j
*_u16(a,uint32(b)+1076)=uint16(i)
*_i32(a,uint32(b)+1072)=j
*_u16(a,uint32(b)+1012)=uint16(i)
*_i32(a,uint32(b)+1008)=j
*_u16(a,uint32(b)+948)=uint16(i)
*_i32(a,uint32(b)+944)=j
*_u16(a,uint32(b)+884)=uint16(i)
*_i32(a,uint32(b)+880)=j
*_u16(a,uint32(b)+820)=uint16(i)
*_i32(a,uint32(b)+816)=j
*_u16(a,uint32(b)+756)=uint16(i)
*_i32(a,uint32(b)+752)=j
aB=Fn34402(m,b+716,l0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(r)+64)
ct=int32(*_u8(a,uint32(r)+5))
if ct!=0{goto Q
}
aC=cs
R:Fn32515(m,b+2464,aB,l2,aC,b+752,l7)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn34397(m,aB)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=2
*_u16(a,uint32(b)+656)=uint16(cx)
*_i32(a,uint32(b)+652)=26254004
cy=int32(*_u8(a,uint32(b)+1332))
if cy&1==0{goto S
}
N=b+580
aD=8662110
*_i32(a,uint32(N))=aD
cB=Fn37997(m,aD)
a=m.M
*_i32(a,uint32(N)+4)=cB
fW= *_i64(a,uint32(N))
*_i64(a,uint32(b)+8)=fW
Fn32516(m,b+588,b+8,l0,l2,l7)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
O=2
*_u16(a,uint32(b)+520)=uint16(O)
*_i32(a,uint32(b)+516)=26254004
Fn34828(m,b+512,b+588,O,O,l7)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *_i32(a,uint32(l7))
if 0<cE{goto T
}
Fn32517(m,b+448,b+752,1,l7)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=2
*_u16(a,uint32(b)+388)=uint16(cG)
*_i32(a,uint32(b)+384)=26254004
Fn34828(m,b+380,b+448,0,1,l7)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(l7))
if 0<cI{goto U
}
P=b+380
aE=int32(*_u16(a,uint32(P)+8))
Q=base.I32_extend16_s(aE)
if aE&17!=0{R=0
goto k
}
if Q&2!=0{R=b+390
goto k
}
cJ= *_i32(a,uint32(P)+20)
R=cJ
k:cK= *_i32(a,uint32(P)+12)
if Q<0{goto V
}
aF=Q>>5
W:aG=0
Fn34833(m,b+316,R,aF,aG,aG)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(b)+324)
x=int32(*_i16(a,uint32(b)+320))
if x<0{goto X
}
aH=x>>5
Y: *_i32(a,uint32(b)+312)=aH
if x&17!=0{q=0
goto l
}
if x&2!=0{q=b+322
goto l
}
cN= *_i32(a,uint32(b)+332)
q=cN
l:S=0
y=b+312
cO= *_i32(a,uint32(y))
if cO<=S{X=q
goto m
}
l=int32(*_u16(a,uint32(q)))
if uint32(l)<=55295{goto Z
}
if uint32(l)<=65535{goto aa
}
if 1114111<uint32(l){z=4756
goto d
}
cR=int32(*_u16(a,uint32(int32(uint32(l)>>10)&4194302)+uint32(_consts[167])))
cS=int32(*_u16(a,uint32(int32(uint32(l)>>4)&126+cR<<1)+uint32(_consts[168])))
z=l&31+cS<<2
d:aJ=1
cT=int32(*_u16(a,uint32(z<<(uint(aJ)%32))+uint32(_consts[168])))
if int32(base.Ui32(int32(28672))>>(uint(cT)%32))&aJ==0{goto ab
}
ac:s= *_i32(a,uint32(y))
if s<=0{W=s
D=S
goto n
}
T=q
U=S
ad:o=int32(*_u16(a,uint32(T)))
if uint32(o)<=55295{goto ae
}
if uint32(o)<=65535{goto af
}
if 1114111<uint32(o){B=4756
goto e
}
c2=int32(*_u16(a,uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[167])))
c3=int32(*_u16(a,uint32(int32(uint32(o)>>4)&126+c2<<1)+uint32(_consts[168])))
B=o&31+c3<<2
e:aN=1
c4=int32(*_u16(a,uint32(B<<(uint(aN)%32))+uint32(_consts[168])))
if int32(base.Ui32(int32(28672))>>(uint(c4)%32))&aN==0{goto ag
}
aT=U+1
if s!=aT{T=T+2
U=aT
goto ad
}
W=s
D=s
n: *_i32(a,uint32(y))=W-D
X=q+D<<1
m: *_i32(a,uint32(b)+244)=X
k=b+248
E= *_i32(a,uint32(b)+312)
da=8
*_u16(a,uint32(k)+4)=uint16(da)
*_i32(a,uint32(k))=26254004
Y= *_i32(a,uint32(b+244))
if Y==0{goto ah
}
if E< -1{goto o
}
if 1&base.B2i32(E== -1)!=0{goto o
}
if E!= -1{u=E
Z=8
goto ai
}
dd=Fn35766(m,Y)
a=m.M
de=int32(*_u16(a,uint32(k)+4))
u=dd
Z=de
ai:if u<=1023{goto aj
}
*_i32(a,uint32(k)+8)=u
aU=Z| -32
ak: *_i32(a,uint32(k)+16)=Y
*_u16(a,uint32(k)+4)=uint16(aU)
*_i32(a,uint32(k)+12)=u+0
p:df= *_i32(a,uint32(b)+244)
*_i32(a,uint32(b)+4)=df
aV=Fn32518(m,b+180,25856446)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn34831(m,b+512,aV,k,b+652,l7)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di=Fn35521(m,aV)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(l7))
dl=Fn35521(m,k)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=Fn35521(m,b+316)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp=Fn34827(m,b+380)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr=Fn35521(m,b+448)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
dt=Fn34827(m,b+512)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv=Fn35521(m,b+588)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if 0<dk{goto f
}
al:dx= *_i32(a,uint32(b)+660)
aW=int32(*_i16(a,uint32(b)+656))
if aW<0{goto am
}
aX=aW>>5
an:if aX==0{goto ao
}
aa=Fn35514(m,b+116,b+652)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=m.G0
d=dA-384
m.G0=d
dB=2
*_u16(a,uint32(d)+324)=uint16(dB)
*_i32(a,uint32(d)+320)=26254004
aY=1
Fn34828(m,d+316,aa,aY,aY,l7)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(l7))
if 0<dD{goto q
}
F=d+92
aZ=d+28
t=l6+76
ab=b+1568
ac=aj
ap:G=Fn35514(m,d+252,ab)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
a0=int32(*_u16(a,uint32(d)+256))
if a0&1==0{a2=a0
goto r
}
dF=Fn35527(m,G,b+1888)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
a1=int32(*_u16(a,uint32(d)+256))
if a1&1==0{a2=a1
goto r
}
*_i32(a,uint32(l7))=5
g:eb=Fn35521(m,G)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
q:ed=Fn34827(m,d+316)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
m.G0=d+384
ef=Fn35521(m,aa)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
aq:a6=Fn34402(m,b+16,l0)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
Fn32519(m,b+52,a6,8662110,b+1568,b+752,l7)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej= *_i32(a,uint32(l7))
ek=Fn32510(m,b+52,ej)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
*_i32(a,uint32(l6)+784)=ek
em=Fn35521(m,b+52)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo=Fn34397(m,a6)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
f:eC=Fn35521(m,b+652)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=Fn35521(m,b+1456)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG=Fn35521(m,b+1392)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
eI=Fn35521(m,b+1328)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
eK=Fn35521(m,b+1264)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
eM=Fn35521(m,b+1200)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO=Fn35521(m,b+1136)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ=Fn35521(m,b+1072)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS=Fn35521(m,b+1008)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU=Fn35521(m,b+944)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=Fn35521(m,b+880)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY=Fn35521(m,b+816)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e0=Fn35521(m,b+752)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2=Fn35521(m,b+2272)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4=Fn35521(m,b+2208)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6=Fn35521(m,b+2144)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8=Fn35521(m,b+2080)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
fa=Fn35521(m,b+2016)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc=Fn35521(m,b+1952)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe=Fn35521(m,b+1888)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg=Fn35521(m,b+1824)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
fi=Fn35521(m,b+1760)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk=Fn35521(m,b+1696)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm=Fn35521(m,b+1632)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo=Fn35521(m,b+1568)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq=int32(*_u8(a,uint32(r)+72))
if fq!=0{goto ar
}
as:ft=int32(*_u8(a,uint32(r)+16))
if ft==0{goto c
}
fu= *_i32(a,uint32(r)+8)
Fn34280(m,fu)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto c
I:I=0
ap=aj
at:b8= *_i32(a,uint32(b)+1576)
J= *_i32(a,uint32(b8+I))
aq= *_i32(a,uint32(J)+8)
if aq<=0{goto au
}
ar=b+2528
av:b9=Fn32463(m,ar,J,l7)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
as=ap+1
cb= *_i32(a,uint32(b)+1572)
if as<cb{I=I+4
ap=as
goto at
}
goto J
au: *_i32(a,uint32(J)+8)=0-aq
ar=b+2464
goto av
K:au=0
K=au
av=at
aw=au
aw:ce= *_i32(a,uint32(b)+1576)
ax= *_i32(a,uint32(ce+K))
if ax!=0{goto ax
}
L=av
ay:ay=aw+1
if ay<L{K=K+4
av=L
aw=ay
goto aw
}
goto L
ax:Fn33742(m,ax)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(b)+1572)
L=cg
goto ay
M:ci= *_i32(a,uint32(b)+1576)
Fn34280(m,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto N
O:aA=l3
goto P
Q:aC=l3
goto R
U:eu=Fn34827(m,b+380)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=Fn35521(m,b+448)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey=Fn34827(m,b+512)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA=Fn35521(m,b+588)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
goto f
T:eq=Fn34827(m,b+512)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es=Fn35521(m,b+588)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto f
S:cz=Fn35527(m,b+652,b+1328)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto al
V:aF=cK
goto W
X:aH=cM
goto Y
Z:cP=int32(*_u16(a,uint32(int32(uint32(l)>>4)&268435454)+uint32(_consts[168])))
z=l&31+cP<<2
goto d
aa:if uint32(l)<56320{goto az
}
aI=0
aA:cQ=int32(*_u16(a,uint32(int32(uint32(l)>>4)&268435454+aI)+uint32(_consts[168])))
z=l&31+cQ<<2
goto d
az:aI=640
goto aA
ab:cU= *_i32(a,uint32(y))
n=int32(*_u16(a,uint32(q+cU<<1-2)))
if uint32(n)<=55295{goto aB
}
if uint32(n)<=65535{goto aC
}
if 1114111<uint32(n){A=4756
goto h
}
cX=int32(*_u16(a,uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[167])))
cY=int32(*_u16(a,uint32(int32(uint32(n)>>4)&126+cX<<1)+uint32(_consts[168])))
A=n&31+cY<<2
h:aL=1
cZ=int32(*_u16(a,uint32(A<<(uint(aL)%32))+uint32(_consts[168])))
if int32(base.Ui32(int32(28672))>>(uint(cZ)%32))&aL==0{X=q
goto m
}
goto ac
aB:cV=int32(*_u16(a,uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[168])))
A=n&31+cV<<2
goto h
aC:if uint32(n)<56320{goto aD
}
aK=0
aE:cW=int32(*_u16(a,uint32(int32(uint32(n)>>4)&268435454+aK)+uint32(_consts[168])))
A=n&31+cW<<2
goto h
aD:aK=640
goto aE
ae:c0=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[168])))
B=o&31+c0<<2
goto e
af:if uint32(o)<56320{goto aF
}
aM=0
aG:c1=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454+aM)+uint32(_consts[168])))
B=o&31+c1<<2
goto e
aF:aM=640
goto aG
ag:aO=1
V=s<<(uint(aO)%32)+q-2
aP=s+aO
aH:aQ=aP-1
p=int32(*_u16(a,uint32(V)))
if uint32(p)<=55295{goto aI
}
if uint32(p)<=65535{goto aJ
}
if 1114111<uint32(p){C=4756
goto i
}
c7=int32(*_u16(a,uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[167])))
c8=int32(*_u16(a,uint32(int32(uint32(p)>>4)&126+c7<<1)+uint32(_consts[168])))
C=p&31+c8<<2
i:aS=1
c9=int32(*_u16(a,uint32(C<<(uint(aS)%32))+uint32(_consts[168])))
if int32(base.Ui32(int32(28672))>>(uint(c9)%32))&aS!=0{V=V-2
aP=aQ
goto aH
}
W=aQ
D=U
goto n
aI:c5=int32(*_u16(a,uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[168])))
C=p&31+c5<<2
goto i
aJ:if uint32(p)<56320{goto aK
}
aR=0
aL:c6=int32(*_u16(a,uint32(int32(uint32(p)>>4)&268435454+aR)+uint32(_consts[168])))
C=p&31+c6<<2
goto i
aK:aR=640
goto aL
ah:db=2
*_u16(a,uint32(k)+4)=uint16(db)
goto p
o:dc=1
*_u16(a,uint32(k)+4)=uint16(dc)
*_i64(a,uint32(k)+12)=0
goto p
aj:aU=Z&31|u<<5
goto ak
am:aX=dx
goto an
ao:Fn32509(m,l6,b+1568,43,l7)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto aq
aM:d7=Fn34827(m,d+120)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9=Fn35521(m,d+188)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto g
aN:d5=Fn35521(m,d+188)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto g
r:dH= *_i32(a,uint32(l7))
if 0<dH{goto g
}
dI=2
*_u16(a,uint32(d)+192)=uint16(dI)
*_i32(a,uint32(d)+188)=26254004
dJ= *_i32(a,uint32(d)+260)
a3=base.I32_extend16_s(a2)
if a3<0{goto aO
}
a4=a3>>5
aP:if a4==0{goto aQ
}
Fn34829(m,d+316,G,d+188,l7)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
dN= *_i32(a,uint32(l7))
if 0<dN{goto aN
}
aR:dO=2
*_u16(a,uint32(d)+128)=uint16(dO)
*_i32(a,uint32(d)+124)=26254004
Fn34828(m,d+120,d+188,0,1,l7)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ= *_i32(a,uint32(l7))
if 0<dQ{goto aM
}
v=d+12
*_i32(a,uint32(v)+8)=ac
*_i32(a,uint32(v)+4)=2
*_i32(a,uint32(v))=l6+4
dR= *_i32(a,uint32(v)+8)
*_i32(a,uint32(d)+8)=dR
fX= *_i64(a,uint32(v))
*_i64(a,uint32(d))=fX
dS=Fn32577(m,d+24,d+120,43,d)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=Fn35529(m,t+-64,aZ)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
*_i32(a,uint32(dS))=25857368
dW= *_i32(a,uint32(F)+24)
*_i32(a,uint32(t)+24)=dW
fY= *_i64(a,uint32(F)+16)
*_i64(a,uint32(t)+16)=fY
fZ= *_i64(a,uint32(F)+8)
*_i64(a,uint32(t)+8)=fZ
f0= *_i64(a,uint32(F))
*_i64(a,uint32(t))=f0
dX=Fn35521(m,aZ)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ=Fn34827(m,d+120)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1=Fn35521(m,d+188)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
d3=Fn35521(m,G)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
a5=ac+1
if a5!=8{t=t+96
ab=ab- -64
ac=a5
goto ap
}
goto q
aO:a4=dJ
goto aP
aQ:dK=Fn35527(m,d+188,aa)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto aR
ar:fr= *_i32(a,uint32(r)+64)
Fn34280(m,fr)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto as
z:a8=0
ad=a8
a9=a8
ba=a7
aS:fy= *_i32(a,uint32(b)+1576)
bb= *_i32(a,uint32(fy+ad))
if bb!=0{goto aT
}
ae=ba
aU:bc=a9+1
if bc<ae{ad=ad+4
a9=bc
ba=ae
goto aS
}
goto A
aT:Fn33742(m,bb)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
fA= *_i32(a,uint32(b)+1572)
ae=fA
goto aU
B:be=0
af=be
bf=be
bg=bd
aV:fG= *_i32(a,uint32(b)+2472)
bh= *_i32(a,uint32(fG+af))
if bh!=0{goto aW
}
ag=bg
aX:bi=bf+1
if bi<ag{af=af+4
bf=bi
bg=ag
goto aV
}
goto C
aW:Fn33742(m,bh)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
fI= *_i32(a,uint32(b)+2468)
ag=fI
goto aX
D:fK= *_i32(a,uint32(b)+2472)
Fn34280(m,fK)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto E
F:bk=0
ah=bk
bl=bk
bm=bj
aY:fO= *_i32(a,uint32(b)+2536)
bn= *_i32(a,uint32(fO+ah))
if bn!=0{goto aZ
}
ai=bm
a0:bo=bl+1
if bo<ai{ah=ah+4
bl=bo
bm=ai
goto aY
}
goto G
aZ:Fn33742(m,bn)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ= *_i32(a,uint32(b)+2532)
ai=fQ
goto a0
}
func Fn36591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var br,fl,b,Y,cE,fm,fn,fo,bs,fp,fq,fr,Z,o,bt,cF int32
var p,aD,fs,aa,bu,ft,fu,fv,fw,ab,j,aE,cG,fx,fy,fz int32
var cH,fA,aF,fB,cI,aG,cJ,bv,fC,cK,fD,fE,z,cL,aH,fF int32
var fG,fH,fI,cM,fJ,fK,fL,fM,fN,A,fO,fP,fQ,fR,fS,cN int32
var fT,fU,B,fV,fW,fX,fY,fZ,cO,f0,f1,f2,f3,f4,f5,f6 int32
var bw,cP,f7,bx,aI,f8,by,ac,bz,cQ,aJ,f9,bA,cR,ga,q int32
var gb,bB,aK,gc,C,gd,ge,gf,gg,D,E,cS,gh,ad,gi,bC int32
var ae,af,aL,cT,cU,gj,cV,gk,cW,gl,gm,bD,bE,bF,cX,gn int32
var gp,cY,cZ,gq,gr,bG,aM,gs,gt,gu,gv,gw,ag,F,c0,gx int32
var c1,gy,G,t,gz,c2,aN,c3,bH,ah,ai,u,aj,H,I,aO int32
var c4,c5,c6,bI,c7,c8,aP,bJ,bK,bL,bM,c9,bN,aQ,bO,aR int32
var bP,da,db,ak,dc,aS,gA,dd,de,gB,al,df,dg,bQ,bR,bS int32
var dh,di,dj,bT,gC,gD,J,dk,bU,gE,gF,gG,gH,dl,K,dm int32
var gI,dn,aT,do,gJ,gK,gL,bV,gM,gN,gO,gP,L,dp,aU,dq int32
var bW,gQ,dr,gR,gS,am,an,gT,g,ds,bX,bY,gU,gV,gW,bZ int32
var gX,gY,dt,gZ,g0,g1,g2,g3,du,g4,g5,dv,g6,aV,b0,dw int32
var g7,h,b1,dx,N,dy,aW,g8,g9,ha,hb,dz,hc,hd,aX,b2 int32
var i,e,he,O,b3,b4,dA,dB,dC,dD,dE,dF,aY,hf,dG,b5 int32
var dH,dI,dJ,dK,dL,dM,aZ,hg,hh,v,b6,dN,r,a0,hi,ao int32
var b7,hj,hk,hl,hm,ap,k,a1,dO,dP,hn,ho,hp,dQ,hq,a2 int32
var b8,dR,P,dS,a3,hr,hs,ht,hu,dT,hv,hw,hx,dU,hy,hz int32
var hA,hB,hC,Q,dV,a4,hD,hE,hF,hG,dW,hH,hI,R,dX,a5 int32
var hJ,hK,hL,hM,dY,hN,hO,hP,hQ,hR,hS,dZ,hT,b9,S,hU int32
var c,hV,hW,aq,hX,hY,hZ,h0,h1,h2,d0,h3,h4,h5,h6,h7 int32
var h8,h9,ia,ib,ic,id,ie,ig,d1,ih,ii,ij,ik,il,d2,im int32
var in,io,ip,iq,ir,is,it,iu,iv,iw,a6,d3,ar,d4,d5,ix int32
var d6,iy,iz,ca,iA,iB,iC,cb,a7,iD,iE,iF,iG,T,d7,a8 int32
var iH,iI,iJ,iK,d8,iL,iM,f,iN,d9,iO,U,cc,cd,ea,eb int32
var ec,ed,ee,ef,a9,iP,eg,ce,eh,ei,ej,ek,el,em,ba,en int32
var eo,iQ,iR,w,cf,ep,s,bb,iS,as,cg,iT,iU,iV,iW,at int32
var l,bc,eq,er,iX,iY,iZ,es,i0,bd,ch,et,i1,eu,ev,ew int32
var ex,ey,ez,i2,ci,eA,i3,i4,i5,eB,i6,eC,eD,i7,cj,au int32
var ck,eE,i8,cl,eF,i9,eG,x,ja,cm,be,jb,eH,jc,eI,bf int32
var eJ,jd,je,jf,eK,jg,jh,ji,bg,av,eL,eM,jj,jk,jl,V int32
var n,jm,eN,bh,eO,cn,aw,ax,y,ay,W,X,bi,eP,eQ,eR int32
var co,eS,eT,bj,cp,cq,cr,cs,eU,ct,bk,cu,bl,cv,eV,eW int32
var az,eX,bm,jn,eY,eZ,jo,aA,e0,e1,cw,cx,cy,e2,e3,e4 int32
var bn,jp,jq,cz,jr,d,js,jt,aB,ju,jv,jw,jx,jy,jz,jA int32
var e5,jB,jC,jD,jE,jF,e6,jG,jH,jI,jJ,jK,e7,jL,jM,jN int32
var jO,jP,jQ,e8,e9,fa,fb,fc,fd,jR,jS,jT,jU,fe,bo,aC int32
var bp,ff,fg,jV,fh,jW,fi,jX,jY,cA,cB,cC,fj,jZ,j0,fk int32
var cD,j1,j2,j3,j4,bq int32
var j5,j6,j7,j8,j9,ka,kb,kc,kd,ke,kf int64
br=0
fl=m.G0
b=fl-336
m.G0=b
Y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l4))=br
*_i32(a,uint32(l5))=br
*_i32(a,uint32(b)+184)=br
cE= *_i32(a,uint32(l0))
if cE!=0{goto V
}
bs= *_i32(a,uint32(l0)+4)
fp=Fn36859(m,b+304,18)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if fp==0{goto W
}
fr=base.I32_div_s(int32(20),int32(3))
Z=fr<<2
o=Fn38022(m,Z+1)
a=m.M
*_i32(a,uint32(l0)+56)=o
if o==0{goto X
}
bt=b+304
cF=0
p=o
aD=2
Y:fs=int32(*_u8(a,uint32(bt)))
aa=int32(int64(fs<<(uint(aD<<3)%32))|int64(cF))
if 0<aD{goto Z
}
if Z<p+(4-o){goto v
}
bu=63
ft=int32(*_u8(a,uint32(aa&bu)+uint32(_consts[169])))
*_u8(a,uint32(p)+3)=uint8(ft)
fu=int32(*_u8(a,uint32(int32(uint32(aa)>>18))+uint32(_consts[169])))
*_u8(a,uint32(p))=uint8(fu)
fv=int32(*_u8(a,uint32(int32(uint32(aa)>>6)&bu)+uint32(_consts[169])))
*_u8(a,uint32(p)+2)=uint8(fv)
fw=int32(*_u8(a,uint32(int32(uint32(aa)>>12)&bu)+uint32(_consts[169])))
*_u8(a,uint32(p)+1)=uint8(fw)
ab=0
j=p+4
aE=2
aa:cG=bt+1
if uint32(cG)<uint32(b+322){bt=cG
cF=ab
p=j
aD=aE
goto Y
}
if aE!=2{goto ab
}
aF=j-o
w:if aF<0{goto ac
}
fB= *_i32(a,uint32(l0)+56)
cI=0
*_u8(a,uint32(fB+aF))=uint8(cI)
aG=b+272
cJ=256
bv=Fn38022(m,cJ)
a=m.M
*_i32(a,uint32(aG))=bv
if bv==cI{goto ad
}
fC=0
*_u8(a,uint32(bv))=uint8(fC)
cK=cJ
ae: *_i32(a,uint32(aG)+4)=0
*_i32(a,uint32(aG)+8)=cK
fD= *_i32(a,uint32(l0)+12)
fE=Fn37990(m,fD,9205723)
a=m.M
if fE==0{goto af
}
fL= *_i32(a,uint32(bs)+60)
fM=int32(*_u8(a,uint32(fL)))
if fM==100{goto x
}
fN=int32(*_u8(a,uint32(bs)+867))
if fN!=1{goto x
}
A=b+272
fO=121
fP=Fn36743(m,A,1)
a=m.M
if fP!=0{goto ag
}
k:f2= *_i32(a,uint32(b)+280)
if f2==0{goto l
}
f3= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b))=f3
f4= *_i32(a,uint32(b)+276)
Fn36745(m,b+272,8607499,b)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
f6= *_i32(a,uint32(b)+280)
if f6==0{goto l
}
bw= *_i32(a,uint32(b)+272)
cP=bw+f4+2
f7=Fn37997(m,cP)
a=m.M
bx=f7+1
aI=Fn38022(m,bx)
a=m.M
if aI==0{goto y
}
if bx==0{goto y
}
base.MemoryCopy(m,aI,cP,bx)
y: *_i32(a,uint32(l0)+60)=aI
if aI==0{goto l
}
f8=Fn37997(m,bw)
a=m.M
by=f8+1
ac=Fn38022(m,by)
a=m.M
if ac==0{goto z
}
if by==0{goto z
}
base.MemoryCopy(m,ac,bw,by)
z:if ac!=0{goto ah
}
l:bz=b+272
cQ= *_i32(a,uint32(bz))
if cQ!=26626304{goto ai
}
aj: *_i64(a,uint32(bz)+4)=0
*_i32(a,uint32(bz))=26626304
aJ=8402340
m:Fn36713(m,bs,aJ,0)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
*_i32(a,uint32(l4))=0
b:bq=1
n:m.G0=b+336
return bq
ak:Fn36713(m,Y,8892394,0)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
goto b
al:x= *_i32(a,uint32(l0)+4)
ja=Fn37997(m,l2)
a=m.M
cm=ja+1
be=Fn38022(m,cm)
a=m.M
if be==0{goto A
}
if cm==0{goto A
}
base.MemoryCopy(m,be,l2,cm)
A: *_i32(a,uint32(l0)+88)=be
if be==0{goto am
}
eH=int32(*_u8(a,uint32(l2)))
if eH==101{goto an
}
eK=x+884
if eH!=118{goto ao
}
jh=int32(*_u8(a,uint32(l2)+1))
if jh!=61{goto ap
}
bg=l2+2
av=l2+3
aq:eL=int32(*_u8(a,uint32(av-1)))
if eL==0{goto B
}
if eL!=44{goto ar
}
eM=0
*_u8(a,uint32(av-1))=uint8(eM)
jj=int32(*_u8(a,uint32(av)))
if jj==eM{goto B
}
Fn36713(m,x,9529941,0)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
B:jl=Fn37997(m,bg)
a=m.M
V=jl*3>>2
n=Fn38022(m,V)
a=m.M
if n==0{goto as
}
eN=Fn37997(m,bg)
a=m.M
bh=0
if bh<eN{goto at
}
e4=n
au:bn=e4-n
av:jp= *_i32(a,uint32(l0)+20)
if bn!=jp{goto aw
}
cz=l0+92
if bn!=0{goto ax
}
ay:Fn38023(m,n)
a=m.M
jr= *_i32(a,uint32(l0)+16)
d=Fn36851(m,jr)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
if d==0{goto az
}
jt= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(jt)+716)
if aB!=0{goto aA
}
ju= *_i32(a,uint32(l0)+16)
jv= *_i32(a,uint32(l0)+20)
jw=Fn36794(m,l0+24,ju,jv,b+272,b+184)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
if jw<0{goto aB
}
aC:jy= *_i32(a,uint32(l0)+20)
jz=Fn36852(m,d,b+272,jy)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
if jz<0{goto g
}
e5= *_i32(a,uint32(l0)+60)
jB=Fn37997(m,e5)
a=m.M
jC=Fn36853(m,d,e5,jB)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
if jC<0{goto g
}
jE=Fn36853(m,d,9510910,1)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
if jE<0{goto g
}
e6= *_i32(a,uint32(l0)+68)
jG=Fn37997(m,e6)
a=m.M
jH=Fn36853(m,d,e6,jG)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
if jH<0{goto g
}
jJ=Fn36853(m,d,9510910,1)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
if jJ<0{goto g
}
e7= *_i32(a,uint32(l0)+64)
jL=Fn37997(m,e7)
a=m.M
jM=Fn36853(m,d,e7,jL)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
if jM<0{goto g
}
jO= *_i32(a,uint32(l0)+20)
jP=Fn36854(m,d,b+304,jO)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
if 0<=jP{goto aD
}
g:if d==0{goto aE
}
e8= *_i32(a,uint32(d)+12)
if e8!=0{goto aF
}
e9= *_i32(a,uint32(d)+8)
if e9==1{goto aG
}
fa=8546690
aH:if e9==2{goto aI
}
fb=fa
aJ:fc=fb
aK:fd=fc
aL: *_i32(a,uint32(b)+184)=fd
aB:Fn36855(m,d)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
aM:jS= *_i32(a,uint32(b)+184)
*_i32(a,uint32(b)+48)=jS
Fn36713(m,Y,8626875,b+48)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
goto b
aN:q= *_i32(a,uint32(l0)+4)
gb=Fn37997(m,l2)
a=m.M
bB=gb+1
aK=Fn38022(m,bB)
a=m.M
if aK==0{goto C
}
if bB==0{goto C
}
base.MemoryCopy(m,aK,l2,bB)
C: *_i32(a,uint32(l0)+68)=aK
if aK==0{goto aO
}
C=q+884
gd=int32(*_u8(a,uint32(l2)))
if gd!=114{goto aP
}
gf=int32(*_u8(a,uint32(l2)+1))
if gf!=61{goto aQ
}
D=l2+2
E=D
aR:cS=int32(*_u8(a,uint32(E)))
if cS==0{ad=E
goto aS
}
if cS!=44{goto aT
}
gh=0
*_u8(a,uint32(E))=uint8(gh)
ad=E+1
aS: *_i32(a,uint32(b)+304)=ad
gi=Fn37997(m,D)
a=m.M
bC= *_i32(a,uint32(l0)+56)
ae=Fn37997(m,bC)
a=m.M
if uint32(ae)<=uint32(gi){goto aU
}
aV:Fn36713(m,q,9527265,0)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
goto b
V:if l3==0{goto aW
}
fn=Fn37997(m,l2)
a=m.M
if fn!=l3{goto aX
}
switch cE-1{case 0:goto aN
case 1:goto al
default:goto ak
}
aW:Fn36713(m,Y,9530006,0)
a=m.M
fm=m.ExcPending
if fm==0{goto b
}
a:return 0
aX:Fn36713(m,Y,9527223,0)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
goto b
ah:bA=b+272
cR= *_i32(a,uint32(bA))
if cR!=26626304{goto aY
}
aZ: *_i64(a,uint32(bA)+4)=0
*_i32(a,uint32(bA))=26626304
*_i32(a,uint32(l4))=ac
ga=Fn37997(m,ac)
a=m.M
*_i32(a,uint32(l5))=ga
*_i32(a,uint32(l0))=1
bq=2
goto n
W:aJ=8987972
goto m
X:aJ=8402340
goto m
v:if Z!=0{goto a0
}
a1:aF= -1
goto w
ab:if Z<j-o+4{goto v
}
fx=int32(*_u8(a,uint32(int32(uint32(ab)>>18))+uint32(_consts[169])))
*_u8(a,uint32(j))=uint8(fx)
fy=int32(*_u8(a,uint32(int32(uint32(ab)>>12)&63)+uint32(_consts[169])))
*_u8(a,uint32(j)+1)=uint8(fy)
if aE==0{goto a2
}
cH=61
a3:fA=61
*_u8(a,uint32(j)+3)=uint8(fA)
*_u8(a,uint32(j)+2)=uint8(cH)
aF=j+4-o
goto w
Z:ab=aa
j=p
aE=aD-1
goto aa
a2:fz=int32(*_u8(a,uint32(int32(uint32(ab)>>6)&63)+uint32(_consts[169])))
cH=fz
goto a3
a0:base.MemoryFill(m,o,int32(0),Z)
goto a1
ac:aJ=8987997
goto m
ad: *_i32(a,uint32(aG))=26626304
cK=0
goto ae
af:z=b+272
cL=8479852
aH=Fn37997(m,cL)
a=m.M
fF=Fn36743(m,z,aH)
a=m.M
if fF!=0{goto a4
}
a5:goto k
a4:if aH!=0{goto a6
}
a7:fI= *_i32(a,uint32(z)+4)
cM=fI+aH
*_i32(a,uint32(z)+4)=cM
fJ= *_i32(a,uint32(z))
fK=0
*_u8(a,uint32(fJ+cM))=uint8(fK)
goto a5
a6:fG= *_i32(a,uint32(z))
fH= *_i32(a,uint32(z)+4)
base.MemoryCopy(m,fG+fH,cL,aH)
goto a7
x:B=b+272
fV=110
fW=Fn36743(m,B,1)
a=m.M
if fW!=0{goto a8
}
a9:goto k
ag:fQ= *_i32(a,uint32(A))
fR= *_i32(a,uint32(A)+4)
*_u8(a,uint32(fQ+fR))=uint8(fO)
fS= *_i32(a,uint32(A)+4)
cN=fS+1
*_i32(a,uint32(A)+4)=cN
fT= *_i32(a,uint32(A))
fU=0
*_u8(a,uint32(fT+cN))=uint8(fU)
goto k
a8:fX= *_i32(a,uint32(B))
fY= *_i32(a,uint32(B)+4)
*_u8(a,uint32(fX+fY))=uint8(fV)
fZ= *_i32(a,uint32(B)+4)
cO=fZ+1
*_i32(a,uint32(B)+4)=cO
f0= *_i32(a,uint32(B))
f1=0
*_u8(a,uint32(f0+cO))=uint8(f1)
goto a9
ai:Fn38023(m,cQ)
a=m.M
goto aj
aY:Fn38023(m,cR)
a=m.M
goto aZ
aO:Fn36713(m,q,8402340,0)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
goto b
aP: *_i32(a,uint32(b)+176)=114
Fn36718(m,C,9533338,b+176)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto b
aQ: *_i32(a,uint32(b)+160)=114
Fn36718(m,C,9560098,b+160)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
goto b
aT:E=E+1
goto aR
ba:gr=Fn37997(m,D)
a=m.M
bG=gr+1
aM=Fn38022(m,bG)
a=m.M
if aM==0{goto D
}
if bG==0{goto D
}
base.MemoryCopy(m,aM,D,bG)
D: *_i32(a,uint32(l0)+84)=aM
if aM==0{goto bb
}
gt=int32(*_u8(a,uint32(ad)))
if gt!=115{goto bc
}
gv=int32(*_u8(a,uint32(ad)+1))
if gv!=61{goto bd
}
ag=ad+2
F=ag
be:c0=int32(*_u8(a,uint32(F)))
if c0==0{c1=F
goto bf
}
if c0!=44{goto bg
}
gx=0
*_u8(a,uint32(F))=uint8(gx)
c1=F+1
bf: *_i32(a,uint32(b)+304)=c1
gy=Fn37997(m,ag)
a=m.M
G=gy*3>>2
t=Fn38022(m,G)
a=m.M
*_i32(a,uint32(l0)+72)=t
if t==0{goto bh
}
c2=Fn37997(m,ag)
a=m.M
aN=0
if aN<c2{goto bi
}
dj=t
bj:bT=dj-t
bk: *_i32(a,uint32(l0)+76)=bT
if bT<0{goto bl
}
gD=m.G0
J=gD-32
m.G0=J
dk=b+304
bU= *_i32(a,uint32(dk))
gE=int32(*_u8(a,uint32(bU)))
if gE!=105{goto bm
}
gG=int32(*_u8(a,uint32(bU)+1))
if gG!=61{goto bn
}
dl=bU+2
K=dl
bo:dm=int32(*_u8(a,uint32(K)))
if dm==0{dn=K
goto bp
}
if dm!=44{goto bq
}
gI=0
*_u8(a,uint32(K))=uint8(gI)
dn=K+1
bp: *_i32(a,uint32(dk))=dn
aT=dl
E:m.G0=J+32
if aT==0{goto b
}
do=Fn37981(m,aT,b+272,10)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
*_i32(a,uint32(l0)+80)=do
gK= *_i32(a,uint32(b)+272)
gL=int32(*_u8(a,uint32(gK)))
bV=0
if base.B2i32(gL==bV)&base.B2i32(bV<do)==bV{goto br
}
gN= *_i32(a,uint32(b)+304)
gO=int32(*_u8(a,uint32(gN)))
if gO!=0{goto bs
}
bt:L= *_i32(a,uint32(l0)+4)
dp=0
*_i32(a,uint32(b)+188)=dp
aU=b+228
dq=256
bW=Fn38022(m,dq)
a=m.M
*_i32(a,uint32(aU))=bW
if bW==dp{goto bu
}
gQ=0
*_u8(a,uint32(bW))=uint8(gQ)
dr=dq
bv: *_i32(a,uint32(aU)+4)=0
*_i32(a,uint32(aU)+8)=dr
gR= *_i32(a,uint32(l0)+12)
gS=Fn37990(m,gR,9205723)
a=m.M
if gS==0{goto bw
}
hA= *_i32(a,uint32(L)+60)
hB=int32(*_u8(a,uint32(hA)))
if hB==100{goto F
}
hC=int32(*_u8(a,uint32(L)+867))
if hC!=1{goto F
}
Q=b+228
dV=8529528
a4=Fn37997(m,dV)
a=m.M
hD=Fn36743(m,Q,a4)
a=m.M
if hD!=0{goto bx
}
o:hP= *_i32(a,uint32(b)+236)
if hP==0{goto e
}
hQ= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b)+112)=hQ
Fn36745(m,b+228,8607503,b+112)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
hS= *_i32(a,uint32(b)+236)
if hS==0{goto e
}
dZ= *_i32(a,uint32(b)+228)
hT=Fn37997(m,dZ)
a=m.M
b9=hT+1
S=Fn38022(m,b9)
a=m.M
if S==0{goto G
}
if b9==0{goto G
}
base.MemoryCopy(m,S,dZ,b9)
G: *_i32(a,uint32(l0)+64)=S
if S==0{goto e
}
hU= *_i32(a,uint32(l0)+16)
c=Fn36851(m,hU)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
if c==0{goto by
}
hW= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(hW)+708)
if aq!=0{goto bz
}
hX= *_i32(a,uint32(l0)+8)
hY= *_i32(a,uint32(l0)+16)
hZ= *_i32(a,uint32(l0)+20)
h0= *_i32(a,uint32(l0)+72)
h1= *_i32(a,uint32(l0)+76)
h2= *_i32(a,uint32(l0)+80)
d0=l0+24
h3=Fn36791(m,hX,hY,hZ,h0,h1,h2,d0,b+188)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if h3<0{goto i
}
h5= *_i32(a,uint32(l0)+16)
h6= *_i32(a,uint32(l0)+20)
h7=Fn36793(m,d0,h5,h6,b+272,b+188)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
if h7<0{goto i
}
bA:h9= *_i32(a,uint32(l0)+16)
ia= *_i32(a,uint32(l0)+20)
ib=Fn36792(m,b+272,h9,ia,b+304,b+188)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
if ib<0{goto i
}
id= *_i32(a,uint32(l0)+20)
ie=Fn36852(m,c,b+304,id)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
if ie<0{goto f
}
d1= *_i32(a,uint32(l0)+60)
ih=Fn37997(m,d1)
a=m.M
ii=Fn36853(m,c,d1,ih)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
if ii<0{goto f
}
ik=Fn36853(m,c,9510910,1)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
if ik<0{goto f
}
d2= *_i32(a,uint32(l0)+68)
im=Fn37997(m,d2)
a=m.M
in=Fn36853(m,c,d2,im)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
if in<0{goto f
}
ip=Fn36853(m,c,9510910,1)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
if ip<0{goto f
}
ir=Fn37997(m,S)
a=m.M
is=Fn36853(m,c,S,ir)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
if is<0{goto f
}
iu= *_i32(a,uint32(l0)+20)
iv=Fn36854(m,c,b+240,iu)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
if iv<0{goto f
}
a6= *_i32(a,uint32(l0)+20)
if a6<=0{goto H
}
d3=0
if a6!=1{goto bB
}
a7=d3
bC:iD=int32(*_u8(a,uint32(b+240+a7)))
iE=int32(*_u8(a,uint32(b+272+a7)))
iF=iD^iE
*_u8(a,uint32(b+192+a7))=uint8(iF)
H:Fn36855(m,c)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
T=b+228
d7=9358469
a8=Fn37997(m,d7)
a=m.M
iH=Fn36743(m,T,a8)
a=m.M
if iH!=0{goto bD
}
bE:f=b+228
iN= *_i32(a,uint32(l0)+20)
d9=2
iO=base.I32_div_s(iN+d9,int32(3))
U=iO<<(uint(d9)%32)
cc=0
if f==cc{ba=cc
goto p
}
cd= *_i32(a,uint32(f)+8)
if cd==0{ba=cc
goto p
}
ea= *_i32(a,uint32(f)+4)
if uint32(ea^2147483647)<=uint32(U){goto bF
}
ed=1
ee=U+ea+ed
if uint32(ee)<=uint32(cd){ba=ed
goto p
}
ef=cd
bG:a9=ef<<1
if uint32(a9)<uint32(ee){ef=a9
goto bG
}
iP= *_i32(a,uint32(f))
eg=2147483647
if uint32(eg)<=uint32(a9){goto bH
}
ce=a9
bI:eh=Fn38025(m,iP,ce)
a=m.M
if eh!=0{goto bJ
}
ei= *_i32(a,uint32(f))
if ei!=26626304{goto bK
}
bL:ej=0
*_i32(a,uint32(f)+4)=ej
*_i32(a,uint32(f))=26626304
ek=ej
bM:el=ek
em=0
bN: *_i32(a,uint32(f)+8)=el
ba=em
p:if ba==0{goto e
}
en=b+192
eo= *_i32(a,uint32(l0)+20)
iQ= *_i32(a,uint32(b)+228)
iR= *_i32(a,uint32(b)+232)
w=iQ+iR
if 0<eo{goto bO
}
er=w
bP:bd=er-w
I:if 0<=bd{goto bQ
}
ch=b+228
et= *_i32(a,uint32(ch))
if et!=26626304{goto bR
}
bS: *_i64(a,uint32(ch)+4)=0
*_i32(a,uint32(ch))=26626304
Fn36713(m,L,8864668,0)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
j: *_i32(a,uint32(l4))=0
goto b
aU:af=0
if ae==af{goto bT
}
if ae!=1{goto bU
}
bF=af
cX=af
bV:gn=int32(*_u8(a,uint32(D+bF)))
gp=int32(*_u8(a,uint32(bC+bF)))
cY=cX|(gn^gp)
bW:cZ=cY
bX:if cZ==0{goto ba
}
goto aV
bT:cZ=0
goto bX
bU:aL=af
cT=af
bY:cU=D+aL
gj=int32(*_u8(a,uint32(cU)))
cV=bC+aL
gk=int32(*_u8(a,uint32(cV)))
cW=1
gl=int32(*_u8(a,uint32(cU+cW)))
gm=int32(*_u8(a,uint32(cV+cW)))
bD=cT|(gj^gk)|(gl^gm)
bE=aL+2
if ae&-2!=bE{aL=bE
cT=bD
goto bY
}
if ae&1==0{cY=bD
goto bW
}
bF=bE
cX=bD
goto bV
bb:Fn36713(m,q,8402340,0)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
goto b
bc: *_i32(a,uint32(b)+144)=115
Fn36718(m,C,9533338,b+144)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
goto b
bd: *_i32(a,uint32(b)+128)=115
Fn36718(m,C,9560098,b+128)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
goto b
bg:F=F+1
goto be
bh:Fn36713(m,q,8402340,0)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
goto b
c:if G!=0{goto bZ
}
b0:bT= -1
goto bk
bi:c3=ag+c2
bH=1-t
ah=ag
ai=aN
u=t
aj=aN
H=aN
b1:I=ah+1
aO=int32(*_u8(a,uint32(ah)))
if aO!=61{goto b2
}
c5=0
if aj!=0{bN=ai
aQ=aj
bO=H
aR=I
bP=c5
goto q
}
switch ai-2{case 0:goto b3
case 1:goto b4
default:goto c
}
b5:if bR!=0{goto c
}
dj=bS
goto bj
J:if uint32(bQ)<uint32(c3){ah=bQ
ai=bR
u=bS
aj=dh
H=di
goto b1
}
goto b5
K:if G<u+bH{goto c
}
gA=int32(uint32(aS)>>16)
*_u8(a,uint32(u))=uint8(gA)
dd=u+1
if uint32(ak)<2{goto b6
}
de=0
b7:if de==0{goto b8
}
al=dd
b9:if ak!=0{goto ca
}
if G<al+bH{goto c
}
*_u8(a,uint32(al))=uint8(aS)
df=al+1
dg=0
cb:bQ=dc
bR=0
bS=df
dh=dg
di=0
goto J
b4:ak=2
dc=I
aS=H<<6
goto K
q:da=bP+bO<<6
db=bN+1
if db==4{ak=aQ
dc=aR
aS=da
goto K
}
bQ=aR
bR=db
bS=u
dh=aQ
di=da
goto J
cc:bN=3
aQ=1
bO=c6
aR=ah+2
bP=c5
goto q
r:if 125<uint32((aP-1)&255){goto c
}
c9=int32(*_i8(a,uint32(aP)+uint32(_consts[170])))
if c9<0{goto c
}
bN=bJ
aQ=bK
bO=bL
aR=bM
bP=c9
goto q
b2:c4=aO-9
if 23<uint32(c4){aP=aO
bJ=ai
bK=aj
bL=H
bM=I
goto r
}
if int32(1)<<(uint(c4)%32)&8388627==0{aP=aO
bJ=ai
bK=aj
bL=H
bM=I
goto r
}
goto c
b3:if uint32(c3)<=uint32(I){goto c
}
c6=H<<6
bI=int32(*_u8(a,uint32(I)))
if bI==61{goto cc
}
c7=bI-9
if int32(1)<<(uint(c7)%32)&8388627!=0{goto cd
}
c8=0
ce:if c8!=0{goto c
}
aP=bI
bJ=3
bK=1
bL=c6
bM=ah+2
goto r
cd:c8=base.B2i32(uint32(c7)<=23)
goto ce
b6:de=ak
goto b7
b8:if G<dd+bH{goto c
}
gB=int32(uint32(aS)>>8)
*_u8(a,uint32(u)+1)=uint8(gB)
al=u+2
goto b9
ca:df=al
dg=ak
goto cb
bZ:base.MemoryFill(m,t,int32(0),G)
goto b0
bl:Fn36713(m,q,9515894,0)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
goto b
bm: *_i32(a,uint32(J)+16)=105
Fn36718(m,C,9533338,J+16)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
aT=0
goto E
bn: *_i32(a,uint32(J))=105
Fn36718(m,C,9560098,J)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
aT=0
goto E
bq:K=K+1
goto bo
br:Fn36713(m,q,9515576,0)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
goto b
bs:Fn36713(m,q,9529876,0)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto bt
bu: *_i32(a,uint32(aU))=26626304
dr=0
goto bv
cf:cl=b+228
eF= *_i32(a,uint32(cl))
if eF!=26626304{goto cg
}
ch: *_i64(a,uint32(cl)+4)=0
*_i32(a,uint32(cl))=26626304
*_i32(a,uint32(l4))=au
i9=Fn37997(m,au)
a=m.M
*_i32(a,uint32(l5))=i9
eG=2
*_i32(a,uint32(l0))=eG
bq=eG
goto n
e:ck=b+228
eE= *_i32(a,uint32(ck))
if eE!=26626304{goto ci
}
cj: *_i64(a,uint32(ck)+4)=0
*_i32(a,uint32(ck))=26626304
Fn36713(m,L,8402340,0)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
goto j
bw:am=0
*_i32(a,uint32(b)+304)=am
an= *_i32(a,uint32(l0)+4)
gT=m.G0
g=gT-80
m.G0=g
ds=b+304
*_i32(a,uint32(ds))=am
bX= *_i32(a,uint32(an)+876)
if bX==am{h=am
goto h
}
bY=0
gU=Fn19873(m,bX,g+8,bY,bY,bY)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
if gU==0{goto ck
}
bZ= *_i32(a,uint32(g)+8)
if base.B2i32(bZ!=64)&base.B2i32(bZ!=4)==0{goto cl
}
gX=Fn19057(m,bZ)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
dt=Fn18477(m,gX)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
if dt!=0{du=dt
goto L
}
g0= *_i32(a,uint32(g)+8)
g1=Fn19057(m,g0)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
*_i32(a,uint32(g))=g1
Fn36713(m,an,8620471,g)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
h=0
h:m.G0=g+80
if h==0{goto cm
}
N=b+228
dy=9358845
aW=Fn37997(m,dy)
a=m.M
g8=Fn36743(m,N,aW)
a=m.M
if g8!=0{goto cn
}
co:aX= *_i32(a,uint32(b)+304)
b2=aX+24
i=Fn38022(m,b2)
a=m.M
if i==0{goto cp
}
j5= *(*int64)(unsafe.Add(a,_consts[171]))
*_i64(a,uint32(i)+16)=j5
j6= *(*int64)(unsafe.Add(a,_consts[172]))
*_i64(a,uint32(i)+8)=j6
j7= *(*int64)(unsafe.Add(a,_consts[173]))
*_i64(a,uint32(i))=j7
if aX!=0{goto cq
}
cr:e=b+228
he=base.I32_div_s(aX+26,int32(3))
O=he<<2
b3=0
if e==b3{aZ=b3
goto s
}
b4= *_i32(a,uint32(e)+8)
if b4==0{aZ=b3
goto s
}
dA= *_i32(a,uint32(e)+4)
if uint32(dA^2147483647)<=uint32(O){goto cs
}
dD=1
dE=O+dA+dD
if uint32(dE)<=uint32(b4){aZ=dD
goto s
}
dF=b4
ct:aY=dF<<1
if uint32(aY)<uint32(dE){dF=aY
goto ct
}
hf= *_i32(a,uint32(e))
dG=2147483647
if uint32(dG)<=uint32(aY){goto cu
}
b5=aY
cv:dH=Fn38025(m,hf,b5)
a=m.M
if dH!=0{goto cw
}
dI= *_i32(a,uint32(e))
if dI!=26626304{goto cx
}
cy:dJ=0
*_i32(a,uint32(e)+4)=dJ
*_i32(a,uint32(e))=26626304
dK=dJ
cz:dL=dK
dM=0
cA: *_i32(a,uint32(e)+8)=dL
aZ=dM
s:if aZ==0{goto cB
}
hg= *_i32(a,uint32(b)+228)
hh= *_i32(a,uint32(b)+232)
v=hg+hh
if 0<b2{goto cC
}
dP=v
cD:a2=dP-v
M:if a2<0{goto cE
}
hx= *_i32(a,uint32(b)+232)
dU=hx+a2
*_i32(a,uint32(b)+232)=dU
hy= *_i32(a,uint32(b)+228)
hz=0
*_u8(a,uint32(hy+dU))=uint8(hz)
Fn38023(m,h)
a=m.M
Fn38023(m,i)
a=m.M
goto o
ck:Fn36713(m,an,8776741,0)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
h=am
goto h
L:g4=Fn19956(m,bX,du,g+16,g+12)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if g4==0{goto cF
}
aV= *_i32(a,uint32(g)+12)
b0=Fn38022(m,aV)
a=m.M
if b0==0{goto cG
}
if aV!=0{goto cH
}
cI: *_i32(a,uint32(ds))=aV
h=b0
goto h
cl:du=24236444
goto L
cF:dv=0
Fn36713(m,an,8830061,dv)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
h=dv
goto h
cG:dw=0
Fn36713(m,an,8402340,dw)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
h=dw
goto h
cH:base.MemoryCopy(m,b0,g+16,aV)
goto cI
cm:b1=b+228
dx= *_i32(a,uint32(b1))
if dx!=26626304{goto cJ
}
cK: *_i64(a,uint32(b1)+4)=0
*_i32(a,uint32(b1))=26626304
goto j
cJ:Fn38023(m,dx)
a=m.M
goto cK
cn:if aW!=0{goto cL
}
cM:hb= *_i32(a,uint32(N)+4)
dz=hb+aW
*_i32(a,uint32(N)+4)=dz
hc= *_i32(a,uint32(N))
hd=0
*_u8(a,uint32(hc+dz))=uint8(hd)
goto co
cL:g9= *_i32(a,uint32(N))
ha= *_i32(a,uint32(N)+4)
base.MemoryCopy(m,g9+ha,dy,aW)
goto cM
cp:Fn38023(m,h)
a=m.M
goto e
cq:base.MemoryCopy(m,i+24,h,aX)
goto cr
cs:dB= *_i32(a,uint32(e))
if dB!=26626304{goto cN
}
cO:dC=0
*_i32(a,uint32(e)+4)=dC
*_i32(a,uint32(e))=26626304
dK=dC
goto cz
cN:Fn38023(m,dB)
a=m.M
goto cO
cu:b5=dG
goto cv
cw: *_i32(a,uint32(e))=dH
dL=b5
dM=1
goto cA
cx:Fn38023(m,dI)
a=m.M
goto cy
cB:Fn38023(m,h)
a=m.M
Fn38023(m,i)
a=m.M
goto e
N:if O!=0{goto cP
}
cQ:a2= -1
goto M
cR:if O<k-v+4{goto N
}
hn=int32(*_u8(a,uint32(int32(uint32(ap)>>18))+uint32(_consts[169])))
*_u8(a,uint32(k))=uint8(hn)
ho=int32(*_u8(a,uint32(int32(uint32(ap)>>12)&63)+uint32(_consts[169])))
*_u8(a,uint32(k)+1)=uint8(ho)
if a1==0{goto cS
}
dQ=61
cT:hq=61
*_u8(a,uint32(k)+3)=uint8(hq)
*_u8(a,uint32(k)+2)=uint8(dQ)
a2=k+4-v
goto M
cC:b6=i
dN=0
r=v
a0=2
cU:hi=int32(*_u8(a,uint32(b6)))
ao=int32(int64(hi<<(uint(a0<<3)%32))|int64(dN))
if 0<a0{goto cV
}
if O<r+(4-v){goto N
}
b7=63
hj=int32(*_u8(a,uint32(ao&b7)+uint32(_consts[169])))
*_u8(a,uint32(r)+3)=uint8(hj)
hk=int32(*_u8(a,uint32(int32(uint32(ao)>>18))+uint32(_consts[169])))
*_u8(a,uint32(r))=uint8(hk)
hl=int32(*_u8(a,uint32(int32(uint32(ao)>>6)&b7)+uint32(_consts[169])))
*_u8(a,uint32(r)+2)=uint8(hl)
hm=int32(*_u8(a,uint32(int32(uint32(ao)>>12)&b7)+uint32(_consts[169])))
*_u8(a,uint32(r)+1)=uint8(hm)
ap=0
k=r+4
a1=2
cW:dO=b6+1
if uint32(dO)<uint32(i+b2){b6=dO
dN=ap
r=k
a0=a1
goto cU
}
if a1!=2{goto cR
}
dP=k
goto cD
cV:ap=ao
k=r
a1=a0-1
goto cW
cS:hp=int32(*_u8(a,uint32(int32(uint32(ap)>>6)&63)+uint32(_consts[169])))
dQ=hp
goto cT
cP:base.MemoryFill(m,v,int32(0),O)
goto cQ
cE:Fn38023(m,h)
a=m.M
Fn38023(m,i)
a=m.M
b8=b+228
dR= *_i32(a,uint32(b8))
if dR!=26626304{goto cX
}
cY: *_i64(a,uint32(b8)+4)=0
*_i32(a,uint32(b8))=26626304
P=L+884
dS=9756839
a3=Fn37997(m,dS)
a=m.M
hr=Fn36743(m,P,a3)
a=m.M
if hr!=0{goto cZ
}
c0:goto j
cX:Fn38023(m,dR)
a=m.M
goto cY
cZ:if a3!=0{goto c1
}
c2:hu= *_i32(a,uint32(P)+4)
dT=hu+a3
*_i32(a,uint32(P)+4)=dT
hv= *_i32(a,uint32(P))
hw=0
*_u8(a,uint32(hv+dT))=uint8(hw)
goto c0
c1:hs= *_i32(a,uint32(P))
ht= *_i32(a,uint32(P)+4)
base.MemoryCopy(m,hs+ht,dS,a3)
goto c2
F:R=b+228
dX=8529471
a5=Fn37997(m,dX)
a=m.M
hJ=Fn36743(m,R,a5)
a=m.M
if hJ!=0{goto c3
}
c4:goto o
bx:if a4!=0{goto c5
}
c6:hG= *_i32(a,uint32(Q)+4)
dW=hG+a4
*_i32(a,uint32(Q)+4)=dW
hH= *_i32(a,uint32(Q))
hI=0
*_u8(a,uint32(hH+dW))=uint8(hI)
goto o
c5:hE= *_i32(a,uint32(Q))
hF= *_i32(a,uint32(Q)+4)
base.MemoryCopy(m,hE+hF,dV,a4)
goto c6
c3:if a5!=0{goto c7
}
c8:hM= *_i32(a,uint32(R)+4)
dY=hM+a5
*_i32(a,uint32(R)+4)=dY
hN= *_i32(a,uint32(R))
hO=0
*_u8(a,uint32(hN+dY))=uint8(hO)
goto c4
c7:hK= *_i32(a,uint32(R))
hL= *_i32(a,uint32(R)+4)
base.MemoryCopy(m,hK+hL,dX,a5)
goto c8
bQ:i5= *_i32(a,uint32(b)+232)
eB=i5+bd
*_i32(a,uint32(b)+232)=eB
i6= *_i32(a,uint32(b)+228)
eC=0
*_u8(a,uint32(i6+eB))=uint8(eC)
eD= *_i32(a,uint32(b)+228)
i7=Fn37997(m,eD)
a=m.M
cj=i7+1
au=Fn38022(m,cj)
a=m.M
if au==eC{goto O
}
if cj==0{goto O
}
base.MemoryCopy(m,au,eD,cj)
O:if au!=0{goto cf
}
goto e
P:ci=b+228
eA= *_i32(a,uint32(ci))
if eA!=26626304{goto c9
}
da: *_i64(a,uint32(ci)+4)=0
*_i32(a,uint32(ci))=26626304
i3= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+96)=i3
Fn36713(m,L,8626288,b+96)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
goto j
by: *_i32(a,uint32(b)+188)=8402340
goto P
i:Fn36855(m,c)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
goto P
bz:j8= *_i64(a,uint32(aq)+24)
*_i64(a,uint32(b)+296)=j8
j9= *_i64(a,uint32(aq)+16)
*_i64(a,uint32(b)+288)=j9
ka= *_i64(a,uint32(aq)+8)
*_i64(a,uint32(b)+280)=ka
kb= *_i64(a,uint32(aq))
*_i64(a,uint32(b)+272)=kb
goto bA
f:if c==0{goto db
}
eu= *_i32(a,uint32(c)+12)
if eu!=0{goto dc
}
ev= *_i32(a,uint32(c)+8)
if ev==1{goto dd
}
ew=8546690
de:if ev==2{goto df
}
ex=ew
dg:ey=ex
dh:ez=ey
di: *_i32(a,uint32(b)+188)=ez
goto i
bB:ar=d3
dj:d4=b+192+ar
d5=b+240+ar
ix=int32(*_u8(a,uint32(d5)))
d6=b+272+ar
iy=int32(*_u8(a,uint32(d6)))
iz=ix^iy
*_u8(a,uint32(d4))=uint8(iz)
ca=1
iA=int32(*_u8(a,uint32(d5+ca)))
iB=int32(*_u8(a,uint32(d6+ca)))
iC=iA^iB
*_u8(a,uint32(d4+ca))=uint8(iC)
cb=ar+2
if a6&2147483646!=cb{ar=cb
goto dj
}
if a6&1==0{goto H
}
a7=cb
goto bC
bD:if a8!=0{goto dk
}
dl:iK= *_i32(a,uint32(T)+4)
d8=iK+a8
*_i32(a,uint32(T)+4)=d8
iL= *_i32(a,uint32(T))
iM=0
*_u8(a,uint32(iL+d8))=uint8(iM)
goto bE
dk:iI= *_i32(a,uint32(T))
iJ= *_i32(a,uint32(T)+4)
base.MemoryCopy(m,iI+iJ,d7,a8)
goto dl
bF:eb= *_i32(a,uint32(f))
if eb!=26626304{goto dm
}
dn:ec=0
*_i32(a,uint32(f)+4)=ec
*_i32(a,uint32(f))=26626304
ek=ec
goto bM
dm:Fn38023(m,eb)
a=m.M
goto dn
bH:ce=eg
goto bI
bJ: *_i32(a,uint32(f))=eh
el=ce
em=1
goto bN
bK:Fn38023(m,ei)
a=m.M
goto bL
Q:if U!=0{goto do
}
dp:bd= -1
goto I
dq:if U<l-w+4{goto Q
}
iX=int32(*_u8(a,uint32(int32(uint32(at)>>18))+uint32(_consts[169])))
*_u8(a,uint32(l))=uint8(iX)
iY=int32(*_u8(a,uint32(int32(uint32(at)>>12)&63)+uint32(_consts[169])))
*_u8(a,uint32(l)+1)=uint8(iY)
if bc==0{goto dr
}
es=61
ds:i0=61
*_u8(a,uint32(l)+3)=uint8(i0)
*_u8(a,uint32(l)+2)=uint8(es)
bd=l+4-w
goto I
bO:cf=en
ep=0
s=w
bb=2
dt:iS=int32(*_u8(a,uint32(cf)))
as=int32(int64(iS<<(uint(bb<<3)%32))|int64(ep))
if 0<bb{goto du
}
if U<s+(4-w){goto Q
}
cg=63
iT=int32(*_u8(a,uint32(as&cg)+uint32(_consts[169])))
*_u8(a,uint32(s)+3)=uint8(iT)
iU=int32(*_u8(a,uint32(int32(uint32(as)>>18))+uint32(_consts[169])))
*_u8(a,uint32(s))=uint8(iU)
iV=int32(*_u8(a,uint32(int32(uint32(as)>>6)&cg)+uint32(_consts[169])))
*_u8(a,uint32(s)+2)=uint8(iV)
iW=int32(*_u8(a,uint32(int32(uint32(as)>>12)&cg)+uint32(_consts[169])))
*_u8(a,uint32(s)+1)=uint8(iW)
at=0
l=s+4
bc=2
dv:eq=cf+1
if uint32(eq)<uint32(en+eo){cf=eq
ep=at
s=l
bb=bc
goto dt
}
if bc!=2{goto dq
}
er=l
goto bP
du:at=as
l=s
bc=bb-1
goto dv
dr:iZ=int32(*_u8(a,uint32(int32(uint32(at)>>6)&63)+uint32(_consts[169])))
es=iZ
goto ds
do:base.MemoryFill(m,w,int32(0),U)
goto dp
bR:Fn38023(m,et)
a=m.M
goto bS
db:ez=8402340
goto di
dc:ey=eu
goto dh
dd:ew=8795351
goto de
df:ex=8911985
goto dg
c9:Fn38023(m,eA)
a=m.M
goto da
ci:Fn38023(m,eE)
a=m.M
goto cj
cg:Fn38023(m,eF)
a=m.M
goto ch
am:Fn36713(m,x,8402340,0)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
goto b
an:jc=int32(*_u8(a,uint32(l2)+1))
if jc==61{goto dw
}
*_i32(a,uint32(b)+32)=101
Fn36718(m,x+884,9560098,b+32)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
goto b
R: *_i32(a,uint32(b)+16)=eI
Fn36713(m,x,8627961,b+16)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
goto b
dx:je=0
*_u8(a,uint32(bf))=uint8(je)
goto R
dw:eI=l2+2
bf=eI
dy:eJ=int32(*_u8(a,uint32(bf)))
if eJ==0{goto R
}
if eJ==44{goto dx
}
bf=bf+1
goto dy
ao: *_i32(a,uint32(b)+80)=118
Fn36718(m,eK,9533338,b+80)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
goto b
ap: *_i32(a,uint32(b)+64)=118
Fn36718(m,eK,9560098,b- -64)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
goto b
ar:av=av+1
goto aq
as:Fn36713(m,x,8402340,0)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
goto b
d:if V!=0{goto dz
}
dA:bn= -1
goto av
at:eO=bg+eN
cn=1-n
aw=bg
ax=bh
y=n
ay=bh
W=bh
dB:X=aw+1
bi=int32(*_u8(a,uint32(aw)))
if bi!=61{goto dC
}
eQ=0
if ay!=0{ct=ax
bk=ay
cu=W
bl=X
cv=eQ
goto t
}
switch ax-2{case 0:goto dD
case 1:goto dE
default:goto d
}
dF:if cx!=0{goto d
}
e4=cy
goto au
S:if uint32(cw)<uint32(eO){aw=cw
ax=cx
y=cy
ay=e2
W=e3
goto dB
}
goto dF
T:if V<y+cn{goto d
}
jn=int32(uint32(bm)>>16)
*_u8(a,uint32(y))=uint8(jn)
eY=y+1
if uint32(az)<2{goto dG
}
eZ=0
dH:if eZ==0{goto dI
}
aA=eY
dJ:if az!=0{goto dK
}
if V<aA+cn{goto d
}
*_u8(a,uint32(aA))=uint8(bm)
e0=aA+1
e1=0
dL:cw=eX
cx=0
cy=e0
e2=e1
e3=0
goto S
dE:az=2
eX=X
bm=W<<6
goto T
t:eV=cv+cu<<6
eW=ct+1
if eW==4{az=bk
eX=bl
bm=eV
goto T
}
cw=bl
cx=eW
cy=y
e2=bk
e3=eV
goto S
dM:ct=3
bk=1
cu=eR
bl=aw+2
cv=eQ
goto t
u:if 125<uint32((bj-1)&255){goto d
}
eU=int32(*_i8(a,uint32(bj)+uint32(_consts[170])))
if eU<0{goto d
}
ct=cp
bk=cq
cu=cr
bl=cs
cv=eU
goto t
dC:eP=bi-9
if 23<uint32(eP){bj=bi
cp=ax
cq=ay
cr=W
cs=X
goto u
}
if int32(1)<<(uint(eP)%32)&8388627==0{bj=bi
cp=ax
cq=ay
cr=W
cs=X
goto u
}
goto d
dD:if uint32(eO)<=uint32(X){goto d
}
eR=W<<6
co=int32(*_u8(a,uint32(X)))
if co==61{goto dM
}
eS=co-9
if int32(1)<<(uint(eS)%32)&8388627!=0{goto dN
}
eT=0
dO:if eT!=0{goto d
}
bj=co
cp=3
cq=1
cr=eR
cs=aw+2
goto u
dN:eT=base.B2i32(uint32(eS)<=23)
goto dO
dG:eZ=az
goto dH
dI:if V<eY+cn{goto d
}
jo=int32(uint32(bm)>>8)
*_u8(a,uint32(y)+1)=uint8(jo)
aA=y+2
goto dJ
dK:e0=aA
e1=az
goto dL
dz:base.MemoryFill(m,n,int32(0),V)
goto dA
aw:Fn38023(m,n)
a=m.M
Fn36713(m,x,9529071,0)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
goto b
ax:base.MemoryCopy(m,cz,n,bn)
goto ay
aD:Fn36855(m,d)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
fe=b+304
bo= *_i32(a,uint32(l0)+20)
aC=0
if bo==aC{goto dP
}
if bo!=1{goto dQ
}
cC=aC
fj=aC
dR:jZ=int32(*_u8(a,uint32(fe+cC)))
j0=int32(*_u8(a,uint32(cz+cC)))
fk=fj|(jZ^j0)
dS:cD=fk
dT:if cD!=0{goto dU
}
U: *_i32(a,uint32(l0))=3
j2= *_i32(a,uint32(l0)+4)
j3=1
*_u8(a,uint32(j2)+660)=uint8(j3)
bq=base.B2i32(cD!=0)
goto n
az: *_i32(a,uint32(b)+184)=8402340
goto aM
aA:kc= *_i64(a,uint32(aB)+24)
*_i64(a,uint32(b)+296)=kc
kd= *_i64(a,uint32(aB)+16)
*_i64(a,uint32(b)+288)=kd
ke= *_i64(a,uint32(aB)+8)
*_i64(a,uint32(b)+280)=ke
kf= *_i64(a,uint32(aB))
*_i64(a,uint32(b)+272)=kf
goto aC
aE:fd=8402340
goto aL
aF:fc=e8
goto aK
aG:fa=8795351
goto aH
aI:fb=8911985
goto aJ
dP:cD=0
goto dT
dQ:bp=aC
ff=aC
dV:fg=fe+bp
jV=int32(*_u8(a,uint32(fg)))
fh=cz+bp
jW=int32(*_u8(a,uint32(fh)))
fi=1
jX=int32(*_u8(a,uint32(fg+fi)))
jY=int32(*_u8(a,uint32(fh+fi)))
cA=ff|(jV^jW)|(jX^jY)
cB=bp+2
if bo&-2!=cB{bp=cB
ff=cA
goto dV
}
if bo&1==0{fk=cA
goto dS
}
cC=cB
fj=cA
goto dR
dU:Fn36713(m,Y,8909386,0)
a=m.M
j1=m.ExcPending
if j1!=0{goto a
}
goto U
goto U
}
func Fn36931(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aw,j6,b,j7,j8,j,bm,bn,ax,cF,cG,j9,cH,bo,cI,cJ int32
var ay,ka,cK,cL,cM,cN,bp,c,kb,s,bq,kc,kd,cO,ke,br int32
var bs,y,cP,cQ,cR,d,k,kf,cS,kg,cT,kh,cU,cV,ki,cW int32
var kj,bt,kk,cX,kl,km,cY,kn,ko,t,bu,kp,kq,cZ,kr,bv int32
var bw,z,c0,c1,c2,e,l,ks,c3,kt,c4,ku,c5,c6,kv,c7 int32
var kw,bx,kx,c8,ky,kz,c9,kA,kB,u,by,kC,kD,da,kE,bz int32
var bA,A,db,dc,dd,f,n,kF,de,kG,df,kH,dg,dh,kI,di int32
var kJ,bB,kK,dj,kL,kM,dk,kN,kO,v,bC,kP,kQ,dl,kR,bD int32
var bE,B,dm,dn,do,g,o,kS,dp,kT,dq,kU,dr,ds,kV,dt int32
var kW,bF,kX,du,kY,kZ,dv,k0,k1,w,bG,k2,k3,dw,k4,bH int32
var bI,C,dx,dy,dz,h,p,k5,dA,k6,dB,k7,dC,dD,k8,dE int32
var k9,bJ,la,dF,lb,lc,dG,ld,le,x,bK,lf,lg,dH,lh,bL int32
var bM,D,dI,dJ,dK,i,q,li,dL,lj,dM,lk,dN,dO,ll,dP int32
var lm,bN,ln,dQ,lo,lp,dR,E,dS,az,bO,dT,lq,F,dU,dV int32
var lr,ls,dW,dX,dY,lt,lu,lv,bP,dZ,d0,G,d1,aA,bQ,d2 int32
var lw,H,d3,d4,lx,ly,d5,d6,d7,lz,lA,lB,bR,d8,d9,I int32
var ea,aB,bS,eb,lC,J,ec,ed,lD,lE,ee,ef,eg,lF,lG,lH int32
var bT,eh,ei,K,ej,aC,bU,ek,lI,L,el,em,lJ,lK,en,eo int32
var ep,lL,lM,lN,bV,eq,er,N,es,aD,bW,et,lO,O,eu,ev int32
var lP,lQ,ew,ex,ey,lR,lS,lT,bX,ez,eA,P,eB,aE,bY,eC int32
var lU,Q,eD,eE,lV,lW,eF,eG,eH,lX,lY,lZ,bZ,eI,eJ,aF int32
var l3,R,aG,aH,eK,eL,aI,l4,l5,l6,eM,eN,l7,l8,l9,eO int32
var eP,ma,mb,mc,eQ,eR,md,me,mf,eS,aJ,aK,eT,eU,aL,mg int32
var mh,mi,eV,eW,mj,mk,ml,eX,eY,mm,mn,mo,eZ,e0,mp,mq int32
var mr,e1,b0,b1,e2,e3,e4,e5,ms,e6,e7,mt,e8,b2,b3,e9 int32
var fa,aM,fb,fc,mu,fd,fe,mv,ff,aN,mw,S,aO,aP,fg,fh int32
var aQ,mx,my,mz,fi,fj,mA,mB,mC,fk,fl,mD,mE,mF,fm,fn int32
var mG,mH,mI,fo,aR,aS,fp,fq,aT,mJ,mK,mL,fr,fs,mM,mN int32
var mO,ft,fu,mP,mQ,mR,fv,fw,mS,mT,mU,fx,b4,b5,fy,fz int32
var fA,fB,mV,fC,fD,mW,fE,b6,fF,fG,fH,fI,fJ,aU,fK,fL int32
var mX,fM,fN,mY,fO,aV,mZ,T,aW,aX,fP,fQ,aY,m0,m1,m2 int32
var fR,fS,m3,m4,m5,fT,fU,m6,m7,m8,fV,fW,m9,na,nb,fX int32
var aZ,a0,fY,fZ,a1,nc,nd,ne,f0,f1,nf,ng,nh,f2,f3,ni int32
var nj,nk,f4,f5,nl,nm,nn,f6,b7,b8,f7,f8,f9,ga,no,gb int32
var gc,np,gd,b9,ge,gf,gg,gh,a2,gi,gj,nq,gk,gl,nr,gm int32
var a3,a4,gn,gp,a5,ns,nt,nu,gq,gr,nv,nw,nx,gs,gt,ny int32
var nz,nA,gu,gv,nB,nC,nD,gw,a6,a7,gx,gy,a8,nE,nF,nG int32
var gz,gA,nH,nI,nJ,gB,gC,nK,nL,nM,gD,gE,nN,nO,nP,gF int32
var a9,ba,gG,gH,bb,nQ,nR,nS,gI,gJ,nT,nU,nV,gK,gL,nW int32
var nX,nY,gM,gN,nZ,n0,n1,gO,ca,cb,gP,gQ,gR,gS,n2,gT int32
var gU,n3,gV,cc,gW,gX,gY,gZ,g0,g1,g2,n4,g3,g4,n5,g5 int32
var cd,g6,g7,g8,g9,ha,hb,n6,hc,hd,n7,he,ce,al,hf,hg int32
var hh,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,hs,ht,hu,cf,bc int32
var hv,hw,hx,hy,hz,hA,hB,hC,hD,hE,hF,hG,hH,hI,hJ,hK int32
var hL,cg,bd,hM,hN,hO,hP,hQ,hR,hS,hT,hU,hV,hW,hX,hY int32
var hZ,h0,h1,h2,ch,ci,h3,h4,h5,h6,n8,h7,h8,n9,h9,cj int32
var ia,ib,ic,id,ie,ig,ih,oa,ii,ij,ob,ik,ck,il,im,in int32
var io,ip,iq,oc,ir,is,od,it,cl,am,iu,iv,iw,ix,iy,iz int32
var iA,iB,iC,iD,iE,iF,iG,iH,iI,iJ,cm,be,iK,iL,iM,iN int32
var iO,iP,iQ,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0,cn,bf,i1 int32
var i2,i3,i4,i5,i6,i7,i8,i9,ja,jb,jc,jd,je,jf,jg,jh int32
var co,U,V,ji,an,jj,jk,oe,jl,jm,of,cp,og,oh,jn,cq int32
var W,X,jo,jp,jq,ao,oi,jr,js,oj,cr,ok,ol,jt,cs,Y int32
var Z,ju,jv,jw,ap,om,jx,jy,on,ct,oo,op,jz,cu,aa,ab int32
var jA,aq,jB,jC,oq,jD,jE,or,cv,os,ot,jF,cw,ac,ad,jG int32
var jH,jI,ar,ou,jJ,jK,ov,cx,ow,ox,jL,cy,ae,af,jM,jN int32
var jO,as,oy,jP,jQ,oz,cz,oA,oB,jR,oC,at,ag,oD,bg,oE int32
var oF,oG,jS,oH,au,ah,oI,bh,oJ,oK,oL,jT,oM,av,ai,oN int32
var bi,oO,oP,oQ,jU,oR,aj,ak,oS,bj,oT,oU,oV,cA,cB,jV int32
var oW,oX,jW,jX,cC,oY,r,cD,bk,jY,jZ,oZ,j0,cE,j1,j2 int32
var bl,o0,j3,j4,j5 int32
var o1,o2,o3,o4,o5,o6,o7,o8,o9,pa,pb,pc,pd,pe,pf,pg int64
var ph,pi,pj,pk,pl,pm,pn,po,pp,pq,pr,ps,pt,pu,pv,pw int64
var px,py,pz,pA int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=kc,kd,ke,kp,kq,kr,kC,kD,kE,kP,kQ,kR,k2,k3,k4,lf
_,_=lg,lh
aw=0
j6=m.G0
b=j6-9328
m.G0=b
j7=3
*_u8(a,uint32(b)+32)=uint8(j7)
o1= *_i64(a,uint32(l2)+24)
*_i64(a,uint32(b)+24)=o1
o2= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(b)+16)=o2
o3= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=o3
o4= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=o4
j8=m.G0
j=j8-256
m.G0=j
Fn2843(m,j)
a=m.M
*_u8(a,uint32(j)+236)=uint8(aw)
*_i32(a,uint32(j)+232)=64
*_i64(a,uint32(j)+224)=309237645312
bm=base.I32_wrap_i64(int64(33))
if bm!=0{bn=aw
ax=aw
for{cF= *_i32(a,uint32(j)+228)
if cF==bn{Fn36922(m,j)
a=m.M
cG=0
*_i32(a,uint32(j)+224)=cG
j9= *_i32(a,uint32(j)+228)
cH=j9
bo=cG
}else{cH=cF
bo=bn
}
cI=cH-bo
cJ=bm-ax
if uint32(cI)<uint32(cJ){ay=cI
}else{ay=cJ
}
Fn36923(m,j,b+ax,bo,ay)
a=m.M
ka= *_i32(a,uint32(j)+224)
cK=ka+ay
*_i32(a,uint32(j)+224)=cK
cL=ay+ax
if uint32(cL)<uint32(bm){bn=cK
ax=cL
continue
}
break
break
}
}else{}
Fn36928(m,j,b+48)
a=m.M
cM=256
Fn37037(m,j,cM)
a=m.M
m.G0=j+cM
cN=48
bp=0
Fn36932(m,b+4720,b+cN,bp)
a=m.M
c=b+80
kb=m.G0
s=kb-432
m.G0=s
*_u8(a,uint32(s)+32)=uint8(bp)
o5= *_i64(a,uint32(c)+24)
*_i64(a,uint32(s)+24)=o5
o6= *_i64(a,uint32(c)+16)
*_i64(a,uint32(s)+16)=o6
o7= *_i64(a,uint32(c)+8)
*_i64(a,uint32(s)+8)=o7
o8= *_i64(a,uint32(c))
*_i64(a,uint32(s))=o8
bq=s+cN
kc=Fn37020(m,bq)
a=m.M
kd=Fn37023(m,bq,s,33)
a=m.M
cO=s+304
ke=Fn37024(m,bq,cO,128)
a=m.M
br=cO
bs=bp
for{y=b+112+bs
cP=14
cQ= *_i32(a,uint32(br))
cR=1431655765
d=int32(uint32(cQ)>>1)&cR+cQ&cR
k=3
kf=int32(uint32(d)>>28)&k-int32(uint32(d)>>30)
*_u16(a,uint32(y+cP))=uint16(kf)
cS=12
kg=int32(uint32(d)>>24)&k-int32(uint32(d)>>26)&k
*_u16(a,uint32(y+cS))=uint16(kg)
cT=10
kh=int32(uint32(d)>>20)&k-int32(uint32(d)>>22)&k
*_u16(a,uint32(y+cT))=uint16(kh)
cU=8
cV=16
ki=int32(uint32(d)>>(uint(cV)%32))&k-int32(uint32(d)>>18)&k
*_u16(a,uint32(y+cU))=uint16(ki)
cW=6
kj=int32(uint32(d)>>(uint(cS)%32))&k-int32(uint32(d)>>(uint(cP)%32))&k
*_u16(a,uint32(y+cW))=uint16(kj)
bt=4
kk=int32(uint32(d)>>(uint(cU)%32))&k-int32(uint32(d)>>(uint(cT)%32))&k
*_u16(a,uint32(y+bt))=uint16(kk)
cX=2
kl=int32(uint32(d)>>(uint(bt)%32))&k-int32(uint32(d)>>(uint(cW)%32))&k
*_u16(a,uint32(y+cX))=uint16(kl)
km=d&k-int32(uint32(d)>>(uint(cX)%32))&k
*_u16(a,uint32(y))=uint16(km)
cY=bs+cV
if cY!=512{br=br+bt
bs=cY
continue
}
break
break
}
Fn37037(m,s+48,256)
a=m.M
Fn37037(m,s+304,128)
a=m.M
m.G0=s+432
kn=1
ko=m.G0
t=ko-432
m.G0=t
*_u8(a,uint32(t)+32)=uint8(kn)
o9= *_i64(a,uint32(c)+24)
*_i64(a,uint32(t)+24)=o9
pa= *_i64(a,uint32(c)+16)
*_i64(a,uint32(t)+16)=pa
pb= *_i64(a,uint32(c)+8)
*_i64(a,uint32(t)+8)=pb
pc= *_i64(a,uint32(c))
*_i64(a,uint32(t))=pc
bu=t+48
kp=Fn37020(m,bu)
a=m.M
kq=Fn37023(m,bu,t,33)
a=m.M
cZ=t+304
kr=Fn37024(m,bu,cZ,128)
a=m.M
bv=cZ
bw=0
for{z=b+624+bw
c0=14
c1= *_i32(a,uint32(bv))
c2=1431655765
e=int32(uint32(c1)>>1)&c2+c1&c2
l=3
ks=int32(uint32(e)>>28)&l-int32(uint32(e)>>30)
*_u16(a,uint32(z+c0))=uint16(ks)
c3=12
kt=int32(uint32(e)>>24)&l-int32(uint32(e)>>26)&l
*_u16(a,uint32(z+c3))=uint16(kt)
c4=10
ku=int32(uint32(e)>>20)&l-int32(uint32(e)>>22)&l
*_u16(a,uint32(z+c4))=uint16(ku)
c5=8
c6=16
kv=int32(uint32(e)>>(uint(c6)%32))&l-int32(uint32(e)>>18)&l
*_u16(a,uint32(z+c5))=uint16(kv)
c7=6
kw=int32(uint32(e)>>(uint(c3)%32))&l-int32(uint32(e)>>(uint(c0)%32))&l
*_u16(a,uint32(z+c7))=uint16(kw)
bx=4
kx=int32(uint32(e)>>(uint(c5)%32))&l-int32(uint32(e)>>(uint(c4)%32))&l
*_u16(a,uint32(z+bx))=uint16(kx)
c8=2
ky=int32(uint32(e)>>(uint(bx)%32))&l-int32(uint32(e)>>(uint(c7)%32))&l
*_u16(a,uint32(z+c8))=uint16(ky)
kz=e&l-int32(uint32(e)>>(uint(c8)%32))&l
*_u16(a,uint32(z))=uint16(kz)
c9=bw+c6
if c9!=512{bv=bv+bx
bw=c9
continue
}
break
break
}
Fn37037(m,t+48,256)
a=m.M
Fn37037(m,t+304,128)
a=m.M
m.G0=t+432
kA=2
kB=m.G0
u=kB-432
m.G0=u
*_u8(a,uint32(u)+32)=uint8(kA)
pd= *_i64(a,uint32(c)+24)
*_i64(a,uint32(u)+24)=pd
pe= *_i64(a,uint32(c)+16)
*_i64(a,uint32(u)+16)=pe
pf= *_i64(a,uint32(c)+8)
*_i64(a,uint32(u)+8)=pf
pg= *_i64(a,uint32(c))
*_i64(a,uint32(u))=pg
by=u+48
kC=Fn37020(m,by)
a=m.M
kD=Fn37023(m,by,u,33)
a=m.M
da=u+304
kE=Fn37024(m,by,da,128)
a=m.M
bz=da
bA=0
for{A=b+1136+bA
db=14
dc= *_i32(a,uint32(bz))
dd=1431655765
f=int32(uint32(dc)>>1)&dd+dc&dd
n=3
kF=int32(uint32(f)>>28)&n-int32(uint32(f)>>30)
*_u16(a,uint32(A+db))=uint16(kF)
de=12
kG=int32(uint32(f)>>24)&n-int32(uint32(f)>>26)&n
*_u16(a,uint32(A+de))=uint16(kG)
df=10
kH=int32(uint32(f)>>20)&n-int32(uint32(f)>>22)&n
*_u16(a,uint32(A+df))=uint16(kH)
dg=8
dh=16
kI=int32(uint32(f)>>(uint(dh)%32))&n-int32(uint32(f)>>18)&n
*_u16(a,uint32(A+dg))=uint16(kI)
di=6
kJ=int32(uint32(f)>>(uint(de)%32))&n-int32(uint32(f)>>(uint(db)%32))&n
*_u16(a,uint32(A+di))=uint16(kJ)
bB=4
kK=int32(uint32(f)>>(uint(dg)%32))&n-int32(uint32(f)>>(uint(df)%32))&n
*_u16(a,uint32(A+bB))=uint16(kK)
dj=2
kL=int32(uint32(f)>>(uint(bB)%32))&n-int32(uint32(f)>>(uint(di)%32))&n
*_u16(a,uint32(A+dj))=uint16(kL)
kM=f&n-int32(uint32(f)>>(uint(dj)%32))&n
*_u16(a,uint32(A))=uint16(kM)
dk=bA+dh
if dk!=512{bz=bz+bB
bA=dk
continue
}
break
break
}
Fn37037(m,u+48,256)
a=m.M
Fn37037(m,u+304,128)
a=m.M
m.G0=u+432
kN=3
kO=m.G0
v=kO-432
m.G0=v
*_u8(a,uint32(v)+32)=uint8(kN)
ph= *_i64(a,uint32(c)+24)
*_i64(a,uint32(v)+24)=ph
pi= *_i64(a,uint32(c)+16)
*_i64(a,uint32(v)+16)=pi
pj= *_i64(a,uint32(c)+8)
*_i64(a,uint32(v)+8)=pj
pk= *_i64(a,uint32(c))
*_i64(a,uint32(v))=pk
bC=v+48
kP=Fn37020(m,bC)
a=m.M
kQ=Fn37023(m,bC,v,33)
a=m.M
dl=v+304
kR=Fn37024(m,bC,dl,128)
a=m.M
bD=dl
bE=0
for{B=b+3184+bE
dm=14
dn= *_i32(a,uint32(bD))
do=1431655765
g=int32(uint32(dn)>>1)&do+dn&do
o=3
kS=int32(uint32(g)>>28)&o-int32(uint32(g)>>30)
*_u16(a,uint32(B+dm))=uint16(kS)
dp=12
kT=int32(uint32(g)>>24)&o-int32(uint32(g)>>26)&o
*_u16(a,uint32(B+dp))=uint16(kT)
dq=10
kU=int32(uint32(g)>>20)&o-int32(uint32(g)>>22)&o
*_u16(a,uint32(B+dq))=uint16(kU)
dr=8
ds=16
kV=int32(uint32(g)>>(uint(ds)%32))&o-int32(uint32(g)>>18)&o
*_u16(a,uint32(B+dr))=uint16(kV)
dt=6
kW=int32(uint32(g)>>(uint(dp)%32))&o-int32(uint32(g)>>(uint(dm)%32))&o
*_u16(a,uint32(B+dt))=uint16(kW)
bF=4
kX=int32(uint32(g)>>(uint(dr)%32))&o-int32(uint32(g)>>(uint(dq)%32))&o
*_u16(a,uint32(B+bF))=uint16(kX)
du=2
kY=int32(uint32(g)>>(uint(bF)%32))&o-int32(uint32(g)>>(uint(dt)%32))&o
*_u16(a,uint32(B+du))=uint16(kY)
kZ=g&o-int32(uint32(g)>>(uint(du)%32))&o
*_u16(a,uint32(B))=uint16(kZ)
dv=bE+ds
if dv!=512{bD=bD+bF
bE=dv
continue
}
break
break
}
Fn37037(m,v+48,256)
a=m.M
Fn37037(m,v+304,128)
a=m.M
m.G0=v+432
k0=4
k1=m.G0
w=k1-432
m.G0=w
*_u8(a,uint32(w)+32)=uint8(k0)
pl= *_i64(a,uint32(c)+24)
*_i64(a,uint32(w)+24)=pl
pm= *_i64(a,uint32(c)+16)
*_i64(a,uint32(w)+16)=pm
pn= *_i64(a,uint32(c)+8)
*_i64(a,uint32(w)+8)=pn
po= *_i64(a,uint32(c))
*_i64(a,uint32(w))=po
bG=w+48
k2=Fn37020(m,bG)
a=m.M
k3=Fn37023(m,bG,w,33)
a=m.M
dw=w+304
k4=Fn37024(m,bG,dw,128)
a=m.M
bH=dw
bI=0
for{C=b+3696+bI
dx=14
dy= *_i32(a,uint32(bH))
dz=1431655765
h=int32(uint32(dy)>>1)&dz+dy&dz
p=3
k5=int32(uint32(h)>>28)&p-int32(uint32(h)>>30)
*_u16(a,uint32(C+dx))=uint16(k5)
dA=12
k6=int32(uint32(h)>>24)&p-int32(uint32(h)>>26)&p
*_u16(a,uint32(C+dA))=uint16(k6)
dB=10
k7=int32(uint32(h)>>20)&p-int32(uint32(h)>>22)&p
*_u16(a,uint32(C+dB))=uint16(k7)
dC=8
dD=16
k8=int32(uint32(h)>>(uint(dD)%32))&p-int32(uint32(h)>>18)&p
*_u16(a,uint32(C+dC))=uint16(k8)
dE=6
k9=int32(uint32(h)>>(uint(dA)%32))&p-int32(uint32(h)>>(uint(dx)%32))&p
*_u16(a,uint32(C+dE))=uint16(k9)
bJ=4
la=int32(uint32(h)>>(uint(dC)%32))&p-int32(uint32(h)>>(uint(dB)%32))&p
*_u16(a,uint32(C+bJ))=uint16(la)
dF=2
lb=int32(uint32(h)>>(uint(bJ)%32))&p-int32(uint32(h)>>(uint(dE)%32))&p
*_u16(a,uint32(C+dF))=uint16(lb)
lc=h&p-int32(uint32(h)>>(uint(dF)%32))&p
*_u16(a,uint32(C))=uint16(lc)
dG=bI+dD
if dG!=512{bH=bH+bJ
bI=dG
continue
}
break
break
}
Fn37037(m,w+48,256)
a=m.M
Fn37037(m,w+304,128)
a=m.M
m.G0=w+432
ld=5
le=m.G0
x=le-432
m.G0=x
*_u8(a,uint32(x)+32)=uint8(ld)
pp= *_i64(a,uint32(c)+24)
*_i64(a,uint32(x)+24)=pp
pq= *_i64(a,uint32(c)+16)
*_i64(a,uint32(x)+16)=pq
pr= *_i64(a,uint32(c)+8)
*_i64(a,uint32(x)+8)=pr
ps= *_i64(a,uint32(c))
*_i64(a,uint32(x))=ps
bK=x+48
lf=Fn37020(m,bK)
a=m.M
lg=Fn37023(m,bK,x,33)
a=m.M
dH=x+304
lh=Fn37024(m,bK,dH,128)
a=m.M
bL=dH
bM=0
for{D=b+4208+bM
dI=14
dJ= *_i32(a,uint32(bL))
dK=1431655765
i=int32(uint32(dJ)>>1)&dK+dJ&dK
q=3
li=int32(uint32(i)>>28)&q-int32(uint32(i)>>30)
*_u16(a,uint32(D+dI))=uint16(li)
dL=12
lj=int32(uint32(i)>>24)&q-int32(uint32(i)>>26)&q
*_u16(a,uint32(D+dL))=uint16(lj)
dM=10
lk=int32(uint32(i)>>20)&q-int32(uint32(i)>>22)&q
*_u16(a,uint32(D+dM))=uint16(lk)
dN=8
dO=16
ll=int32(uint32(i)>>(uint(dO)%32))&q-int32(uint32(i)>>18)&q
*_u16(a,uint32(D+dN))=uint16(ll)
dP=6
lm=int32(uint32(i)>>(uint(dL)%32))&q-int32(uint32(i)>>(uint(dI)%32))&q
*_u16(a,uint32(D+dP))=uint16(lm)
bN=4
ln=int32(uint32(i)>>(uint(dN)%32))&q-int32(uint32(i)>>(uint(dM)%32))&q
*_u16(a,uint32(D+bN))=uint16(ln)
dQ=2
lo=int32(uint32(i)>>(uint(bN)%32))&q-int32(uint32(i)>>(uint(dP)%32))&q
*_u16(a,uint32(D+dQ))=uint16(lo)
lp=i&q-int32(uint32(i)>>(uint(dQ)%32))&q
*_u16(a,uint32(D))=uint16(lp)
dR=bM+dO
if dR!=512{bL=bL+bN
bM=dR
continue
}
break
break
}
Fn37037(m,x+48,256)
a=m.M
Fn37037(m,x+304,128)
a=m.M
m.G0=x+432
E=128
dS=1
for{az=0
bO=dS
for{dT=1
lq=int32(*_i16(a,uint32(bO<<(uint(dT)%32))+uint32(_consts[174])))
F=b+112+az<<(uint(dT)%32)
dU=az
for{dV=F+E<<1
lr=int32(*_u16(a,uint32(F)))
ls=int32(*_i16(a,uint32(dV)))
dW=ls*lq
dX=16
dY=int32(uint32(dW*-218038272>>(uint(dX)%32)*-3329+dW)>>(uint(dX)%32))
lt=lr-dY
*_u16(a,uint32(dV))=uint16(lt)
lu=int32(*_u16(a,uint32(F)))
lv=lu+dY
*_u16(a,uint32(F))=uint16(lv)
bP=dU+1
if uint32(bP)<uint32(E+az){F=F+2
dU=bP
continue
}
break
break
}
dZ=bO+1
d0=E+bP
if uint32(d0)<256{az=d0
bO=dZ
continue
}
break
break
}
if 3<uint32(E){E=int32(uint32(E)>>1)
dS=dZ
continue
}
break
break
}
G=128
d1=1
for{aA=0
bQ=d1
for{d2=1
lw=int32(*_i16(a,uint32(bQ<<(uint(d2)%32))+uint32(_consts[174])))
H=b+624+aA<<(uint(d2)%32)
d3=aA
for{d4=H+G<<1
lx=int32(*_u16(a,uint32(H)))
ly=int32(*_i16(a,uint32(d4)))
d5=ly*lw
d6=16
d7=int32(uint32(d5*-218038272>>(uint(d6)%32)*-3329+d5)>>(uint(d6)%32))
lz=lx-d7
*_u16(a,uint32(d4))=uint16(lz)
lA=int32(*_u16(a,uint32(H)))
lB=lA+d7
*_u16(a,uint32(H))=uint16(lB)
bR=d3+1
if uint32(bR)<uint32(G+aA){H=H+2
d3=bR
continue
}
break
break
}
d8=bQ+1
d9=G+bR
if uint32(d9)<256{aA=d9
bQ=d8
continue
}
break
break
}
if 3<uint32(G){G=int32(uint32(G)>>1)
d1=d8
continue
}
break
break
}
I=128
ea=1
for{aB=0
bS=ea
for{eb=1
lC=int32(*_i16(a,uint32(bS<<(uint(eb)%32))+uint32(_consts[174])))
J=b+1136+aB<<(uint(eb)%32)
ec=aB
for{ed=J+I<<1
lD=int32(*_u16(a,uint32(J)))
lE=int32(*_i16(a,uint32(ed)))
ee=lE*lC
ef=16
eg=int32(uint32(ee*-218038272>>(uint(ef)%32)*-3329+ee)>>(uint(ef)%32))
lF=lD-eg
*_u16(a,uint32(ed))=uint16(lF)
lG=int32(*_u16(a,uint32(J)))
lH=lG+eg
*_u16(a,uint32(J))=uint16(lH)
bT=ec+1
if uint32(bT)<uint32(I+aB){J=J+2
ec=bT
continue
}
break
break
}
eh=bS+1
ei=I+bT
if uint32(ei)<256{aB=ei
bS=eh
continue
}
break
break
}
if 3<uint32(I){I=int32(uint32(I)>>1)
ea=eh
continue
}
break
break
}
K=128
ej=1
for{aC=0
bU=ej
for{ek=1
lI=int32(*_i16(a,uint32(bU<<(uint(ek)%32))+uint32(_consts[174])))
L=b+3184+aC<<(uint(ek)%32)
el=aC
for{em=L+K<<1
lJ=int32(*_u16(a,uint32(L)))
lK=int32(*_i16(a,uint32(em)))
en=lK*lI
eo=16
ep=int32(uint32(en*-218038272>>(uint(eo)%32)*-3329+en)>>(uint(eo)%32))
lL=lJ-ep
*_u16(a,uint32(em))=uint16(lL)
lM=int32(*_u16(a,uint32(L)))
lN=lM+ep
*_u16(a,uint32(L))=uint16(lN)
bV=el+1
if uint32(bV)<uint32(K+aC){L=L+2
el=bV
continue
}
break
break
}
eq=bU+1
er=K+bV
if uint32(er)<256{aC=er
bU=eq
continue
}
break
break
}
if 3<uint32(K){K=int32(uint32(K)>>1)
ej=eq
continue
}
break
break
}
N=128
es=1
for{aD=0
bW=es
for{et=1
lO=int32(*_i16(a,uint32(bW<<(uint(et)%32))+uint32(_consts[174])))
O=b+3696+aD<<(uint(et)%32)
eu=aD
for{ev=O+N<<1
lP=int32(*_u16(a,uint32(O)))
lQ=int32(*_i16(a,uint32(ev)))
ew=lQ*lO
ex=16
ey=int32(uint32(ew*-218038272>>(uint(ex)%32)*-3329+ew)>>(uint(ex)%32))
lR=lP-ey
*_u16(a,uint32(ev))=uint16(lR)
lS=int32(*_u16(a,uint32(O)))
lT=lS+ey
*_u16(a,uint32(O))=uint16(lT)
bX=eu+1
if uint32(bX)<uint32(N+aD){O=O+2
eu=bX
continue
}
break
break
}
ez=bW+1
eA=N+bX
if uint32(eA)<256{aD=eA
bW=ez
continue
}
break
break
}
if 3<uint32(N){N=int32(uint32(N)>>1)
es=ez
continue
}
break
break
}
P=128
eB=1
for{aE=0
bY=eB
for{eC=1
lU=int32(*_i16(a,uint32(bY<<(uint(eC)%32))+uint32(_consts[174])))
Q=b+4208+aE<<(uint(eC)%32)
eD=aE
for{eE=Q+P<<1
lV=int32(*_u16(a,uint32(Q)))
lW=int32(*_i16(a,uint32(eE)))
eF=lW*lU
eG=16
eH=int32(uint32(eF*-218038272>>(uint(eG)%32)*-3329+eF)>>(uint(eG)%32))
lX=lV-eH
*_u16(a,uint32(eE))=uint16(lX)
lY=int32(*_u16(a,uint32(Q)))
lZ=lY+eH
*_u16(a,uint32(Q))=uint16(lZ)
bZ=eD+1
if uint32(bZ)<uint32(P+aE){Q=Q+2
eD=bZ
continue
}
break
break
}
eI=bY+1
eJ=P+bZ
if uint32(eJ)<256{aE=eJ
bY=eI
continue
}
break
break
}
if 3<uint32(P){P=int32(uint32(P)>>1)
eB=eI
continue
}
break
break
}
aF=b+1648
l3=m.G0
R=l3-512
m.G0=R
Fn36940(m,aF,b+4720,b+112)
a=m.M
Fn36940(m,R,b+5232,b+624)
a=m.M
aG= -512
for{aH=aF+aG
eK=512
eL=aH+eK
aI=aG+R
l4=int32(*_u16(a,uint32(aI+eK)))
l5=int32(*_u16(a,uint32(eL)))
l6=l4+l5
*_u16(a,uint32(eL))=uint16(l6)
eM=514
eN=aH+eM
l7=int32(*_u16(a,uint32(aI+eM)))
l8=int32(*_u16(a,uint32(eN)))
l9=l7+l8
*_u16(a,uint32(eN))=uint16(l9)
eO=516
eP=aH+eO
ma=int32(*_u16(a,uint32(aI+eO)))
mb=int32(*_u16(a,uint32(eP)))
mc=ma+mb
*_u16(a,uint32(eP))=uint16(mc)
eQ=518
eR=aH+eQ
md=int32(*_u16(a,uint32(aI+eQ)))
me=int32(*_u16(a,uint32(eR)))
mf=md+me
*_u16(a,uint32(eR))=uint16(mf)
eS=aG+8
if eS!=0{aG=eS
continue
}
break
break
}
Fn36940(m,R,b+5744,b+1136)
a=m.M
aJ= -512
for{aK=aF+aJ
eT=512
eU=aK+eT
aL=aJ+R
mg=int32(*_u16(a,uint32(aL+eT)))
mh=int32(*_u16(a,uint32(eU)))
mi=mg+mh
*_u16(a,uint32(eU))=uint16(mi)
eV=514
eW=aK+eV
mj=int32(*_u16(a,uint32(aL+eV)))
mk=int32(*_u16(a,uint32(eW)))
ml=mj+mk
*_u16(a,uint32(eW))=uint16(ml)
eX=516
eY=aK+eX
mm=int32(*_u16(a,uint32(aL+eX)))
mn=int32(*_u16(a,uint32(eY)))
mo=mm+mn
*_u16(a,uint32(eY))=uint16(mo)
eZ=518
e0=aK+eZ
mp=int32(*_u16(a,uint32(aL+eZ)))
mq=int32(*_u16(a,uint32(e0)))
mr=mp+mq
*_u16(a,uint32(e0))=uint16(mr)
e1=aJ+8
if e1!=0{aJ=e1
continue
}
break
break
}
b0=0
for{b1=aF+b0
e2=int32(*_i16(a,uint32(b1)))
e3=20159
e4=26
e5= -3329
ms=e2*e3>>(uint(e4)%32)*e5+e2
*_u16(a,uint32(b1))=uint16(ms)
e6=b1+2
e7=int32(*_i16(a,uint32(e6)))
mt=e7*e3>>(uint(e4)%32)*e5+e7
*_u16(a,uint32(e6))=uint16(mt)
e8=b0+4
if e8!=512{b0=e8
continue
}
break
break
}
m.G0=R+512
b2=aw
for{b3=b+1648+b2
e9=int32(*_i16(a,uint32(b3)))
fa=1346961408
aM=16
fb= -3329
fc=1353
mu=int32(uint32(e9*fa>>(uint(aM)%32)*fb+e9*fc)>>(uint(aM)%32))
*_u16(a,uint32(b3))=uint16(mu)
fd=b3+2
fe=int32(*_i16(a,uint32(fd)))
mv=int32(uint32(fe*fa>>(uint(aM)%32)*fb+fe*fc)>>(uint(aM)%32))
*_u16(a,uint32(fd))=uint16(mv)
ff=b2+4
if ff!=512{b2=ff
continue
}
break
break
}
aN=b+2160
mw=m.G0
S=mw-512
m.G0=S
Fn36940(m,aN,b+6256,b+112)
a=m.M
Fn36940(m,S,b+6768,b+624)
a=m.M
aO= -512
for{aP=aN+aO
fg=512
fh=aP+fg
aQ=aO+S
mx=int32(*_u16(a,uint32(aQ+fg)))
my=int32(*_u16(a,uint32(fh)))
mz=mx+my
*_u16(a,uint32(fh))=uint16(mz)
fi=514
fj=aP+fi
mA=int32(*_u16(a,uint32(aQ+fi)))
mB=int32(*_u16(a,uint32(fj)))
mC=mA+mB
*_u16(a,uint32(fj))=uint16(mC)
fk=516
fl=aP+fk
mD=int32(*_u16(a,uint32(aQ+fk)))
mE=int32(*_u16(a,uint32(fl)))
mF=mD+mE
*_u16(a,uint32(fl))=uint16(mF)
fm=518
fn=aP+fm
mG=int32(*_u16(a,uint32(aQ+fm)))
mH=int32(*_u16(a,uint32(fn)))
mI=mG+mH
*_u16(a,uint32(fn))=uint16(mI)
fo=aO+8
if fo!=0{aO=fo
continue
}
break
break
}
Fn36940(m,S,b+7280,b+1136)
a=m.M
aR= -512
for{aS=aN+aR
fp=512
fq=aS+fp
aT=aR+S
mJ=int32(*_u16(a,uint32(aT+fp)))
mK=int32(*_u16(a,uint32(fq)))
mL=mJ+mK
*_u16(a,uint32(fq))=uint16(mL)
fr=514
fs=aS+fr
mM=int32(*_u16(a,uint32(aT+fr)))
mN=int32(*_u16(a,uint32(fs)))
mO=mM+mN
*_u16(a,uint32(fs))=uint16(mO)
ft=516
fu=aS+ft
mP=int32(*_u16(a,uint32(aT+ft)))
mQ=int32(*_u16(a,uint32(fu)))
mR=mP+mQ
*_u16(a,uint32(fu))=uint16(mR)
fv=518
fw=aS+fv
mS=int32(*_u16(a,uint32(aT+fv)))
mT=int32(*_u16(a,uint32(fw)))
mU=mS+mT
*_u16(a,uint32(fw))=uint16(mU)
fx=aR+8
if fx!=0{aR=fx
continue
}
break
break
}
b4=0
for{b5=aN+b4
fy=int32(*_i16(a,uint32(b5)))
fz=20159
fA=26
fB= -3329
mV=fy*fz>>(uint(fA)%32)*fB+fy
*_u16(a,uint32(b5))=uint16(mV)
fC=b5+2
fD=int32(*_i16(a,uint32(fC)))
mW=fD*fz>>(uint(fA)%32)*fB+fD
*_u16(a,uint32(fC))=uint16(mW)
fE=b4+4
if fE!=512{b4=fE
continue
}
break
break
}
m.G0=S+512
b6=0
for{fF=b+1648+b6
fG=512
fH=fF+fG
fI=int32(*_i16(a,uint32(fH)))
fJ=1346961408
aU=16
fK= -3329
fL=1353
mX=int32(uint32(fI*fJ>>(uint(aU)%32)*fK+fI*fL)>>(uint(aU)%32))
*_u16(a,uint32(fH))=uint16(mX)
fM=fF+514
fN=int32(*_i16(a,uint32(fM)))
mY=int32(uint32(fN*fJ>>(uint(aU)%32)*fK+fN*fL)>>(uint(aU)%32))
*_u16(a,uint32(fM))=uint16(mY)
fO=b6+4
if fO!=fG{b6=fO
continue
}
break
break
}
aV=b+2672
mZ=m.G0
T=mZ-512
m.G0=T
Fn36940(m,aV,b+7792,b+112)
a=m.M
Fn36940(m,T,b+8304,b+624)
a=m.M
aW= -512
for{aX=aV+aW
fP=512
fQ=aX+fP
aY=aW+T
m0=int32(*_u16(a,uint32(aY+fP)))
m1=int32(*_u16(a,uint32(fQ)))
m2=m0+m1
*_u16(a,uint32(fQ))=uint16(m2)
fR=514
fS=aX+fR
m3=int32(*_u16(a,uint32(aY+fR)))
m4=int32(*_u16(a,uint32(fS)))
m5=m3+m4
*_u16(a,uint32(fS))=uint16(m5)
fT=516
fU=aX+fT
m6=int32(*_u16(a,uint32(aY+fT)))
m7=int32(*_u16(a,uint32(fU)))
m8=m6+m7
*_u16(a,uint32(fU))=uint16(m8)
fV=518
fW=aX+fV
m9=int32(*_u16(a,uint32(aY+fV)))
na=int32(*_u16(a,uint32(fW)))
nb=m9+na
*_u16(a,uint32(fW))=uint16(nb)
fX=aW+8
if fX!=0{aW=fX
continue
}
break
break
}
Fn36940(m,T,b+8816,b+1136)
a=m.M
aZ= -512
for{a0=aV+aZ
fY=512
fZ=a0+fY
a1=aZ+T
nc=int32(*_u16(a,uint32(a1+fY)))
nd=int32(*_u16(a,uint32(fZ)))
ne=nc+nd
*_u16(a,uint32(fZ))=uint16(ne)
f0=514
f1=a0+f0
nf=int32(*_u16(a,uint32(a1+f0)))
ng=int32(*_u16(a,uint32(f1)))
nh=nf+ng
*_u16(a,uint32(f1))=uint16(nh)
f2=516
f3=a0+f2
ni=int32(*_u16(a,uint32(a1+f2)))
nj=int32(*_u16(a,uint32(f3)))
nk=ni+nj
*_u16(a,uint32(f3))=uint16(nk)
f4=518
f5=a0+f4
nl=int32(*_u16(a,uint32(a1+f4)))
nm=int32(*_u16(a,uint32(f5)))
nn=nl+nm
*_u16(a,uint32(f5))=uint16(nn)
f6=aZ+8
if f6!=0{aZ=f6
continue
}
break
break
}
b7=0
for{b8=aV+b7
f7=int32(*_i16(a,uint32(b8)))
f8=20159
f9=26
ga= -3329
no=f7*f8>>(uint(f9)%32)*ga+f7
*_u16(a,uint32(b8))=uint16(no)
gb=b8+2
gc=int32(*_i16(a,uint32(gb)))
np=gc*f8>>(uint(f9)%32)*ga+gc
*_u16(a,uint32(gb))=uint16(np)
gd=b7+4
if gd!=512{b7=gd
continue
}
break
break
}
m.G0=T+512
b9=0
for{ge=b+1648+b9
gf=ge+1024
gg=int32(*_i16(a,uint32(gf)))
gh=1346961408
a2=16
gi= -3329
gj=1353
nq=int32(uint32(gg*gh>>(uint(a2)%32)*gi+gg*gj)>>(uint(a2)%32))
*_u16(a,uint32(gf))=uint16(nq)
gk=ge+1026
gl=int32(*_i16(a,uint32(gk)))
nr=int32(uint32(gl*gh>>(uint(a2)%32)*gi+gl*gj)>>(uint(a2)%32))
*_u16(a,uint32(gk))=uint16(nr)
gm=b9+4
if gm!=512{b9=gm
continue
}
break
break
}
a3= -512
for{a4=b+1648+a3
gn=512
gp=a4+gn
a5=b+3184+a3
ns=int32(*_u16(a,uint32(a5+gn)))
nt=int32(*_u16(a,uint32(gp)))
nu=ns+nt
*_u16(a,uint32(gp))=uint16(nu)
gq=514
gr=a4+gq
nv=int32(*_u16(a,uint32(a5+gq)))
nw=int32(*_u16(a,uint32(gr)))
nx=nv+nw
*_u16(a,uint32(gr))=uint16(nx)
gs=516
gt=a4+gs
ny=int32(*_u16(a,uint32(a5+gs)))
nz=int32(*_u16(a,uint32(gt)))
nA=ny+nz
*_u16(a,uint32(gt))=uint16(nA)
gu=518
gv=a4+gu
nB=int32(*_u16(a,uint32(a5+gu)))
nC=int32(*_u16(a,uint32(gv)))
nD=nB+nC
*_u16(a,uint32(gv))=uint16(nD)
gw=a3+8
if gw!=0{a3=gw
continue
}
break
break
}
a6= -512
for{a7=b+1648+a6
gx=1024
gy=a7+gx
a8=b+3184+a6
nE=int32(*_u16(a,uint32(a8+gx)))
nF=int32(*_u16(a,uint32(gy)))
nG=nE+nF
*_u16(a,uint32(gy))=uint16(nG)
gz=1026
gA=a7+gz
nH=int32(*_u16(a,uint32(a8+gz)))
nI=int32(*_u16(a,uint32(gA)))
nJ=nH+nI
*_u16(a,uint32(gA))=uint16(nJ)
gB=1028
gC=a7+gB
nK=int32(*_u16(a,uint32(a8+gB)))
nL=int32(*_u16(a,uint32(gC)))
nM=nK+nL
*_u16(a,uint32(gC))=uint16(nM)
gD=1030
gE=a7+gD
nN=int32(*_u16(a,uint32(a8+gD)))
nO=int32(*_u16(a,uint32(gE)))
nP=nN+nO
*_u16(a,uint32(gE))=uint16(nP)
gF=a6+8
if gF!=0{a6=gF
continue
}
break
break
}
a9= -512
for{ba=b+1648+a9
gG=1536
gH=ba+gG
bb=b+3184+a9
nQ=int32(*_u16(a,uint32(bb+gG)))
nR=int32(*_u16(a,uint32(gH)))
nS=nQ+nR
*_u16(a,uint32(gH))=uint16(nS)
gI=1538
gJ=ba+gI
nT=int32(*_u16(a,uint32(bb+gI)))
nU=int32(*_u16(a,uint32(gJ)))
nV=nT+nU
*_u16(a,uint32(gJ))=uint16(nV)
gK=1540
gL=ba+gK
nW=int32(*_u16(a,uint32(bb+gK)))
nX=int32(*_u16(a,uint32(gL)))
nY=nW+nX
*_u16(a,uint32(gL))=uint16(nY)
gM=1542
gN=ba+gM
nZ=int32(*_u16(a,uint32(bb+gM)))
n0=int32(*_u16(a,uint32(gN)))
n1=nZ+n0
*_u16(a,uint32(gN))=uint16(n1)
gO=a9+8
if gO!=0{a9=gO
continue
}
break
break
}
ca=0
for{cb=b+1648+ca
gP=int32(*_i16(a,uint32(cb)))
gQ=20159
gR=26
gS= -3329
n2=gP*gQ>>(uint(gR)%32)*gS+gP
*_u16(a,uint32(cb))=uint16(n2)
gT=cb+2
gU=int32(*_i16(a,uint32(gT)))
n3=gU*gQ>>(uint(gR)%32)*gS+gU
*_u16(a,uint32(gT))=uint16(n3)
gV=ca+4
if gV!=512{ca=gV
continue
}
break
break
}
cc=0
for{gW=b+1648+cc
gX=512
gY=gW+gX
gZ=int32(*_i16(a,uint32(gY)))
g0=20159
g1=26
g2= -3329
n4=gZ*g0>>(uint(g1)%32)*g2+gZ
*_u16(a,uint32(gY))=uint16(n4)
g3=gW+514
g4=int32(*_i16(a,uint32(g3)))
n5=g4*g0>>(uint(g1)%32)*g2+g4
*_u16(a,uint32(g3))=uint16(n5)
g5=cc+4
if g5!=gX{cc=g5
continue
}
break
break
}
cd=0
for{g6=b+1648+cd
g7=g6+1024
g8=int32(*_i16(a,uint32(g7)))
g9=20159
ha=26
hb= -3329
n6=g8*g9>>(uint(ha)%32)*hb+g8
*_u16(a,uint32(g7))=uint16(n6)
hc=g6+1026
hd=int32(*_i16(a,uint32(hc)))
n7=hd*g9>>(uint(ha)%32)*hb+hd
*_u16(a,uint32(hc))=uint16(n7)
he=cd+4
if he!=512{cd=he
continue
}
break
break
}
ce=0
for{al=b+1648+ce
hf=int32(*_u16(a,uint32(al)))
hg=hf-3329
if base.I32_extend16_s(hg)<0{hh=hf
}else{hh=hg
}
*_u16(a,uint32(al))=uint16(hh)
hi=al+2
hj=int32(*_u16(a,uint32(hi)))
hk=hj-3329
if base.I32_extend16_s(hk)<0{hl=hj
}else{hl=hk
}
*_u16(a,uint32(hi))=uint16(hl)
hm=al+4
hn=int32(*_u16(a,uint32(hm)))
ho=hn-3329
if base.I32_extend16_s(ho)<0{hp=hn
}else{hp=ho
}
*_u16(a,uint32(hm))=uint16(hp)
hq=al+6
hr=int32(*_u16(a,uint32(hq)))
hs=hr-3329
if base.I32_extend16_s(hs)<0{ht=hr
}else{ht=hs
}
*_u16(a,uint32(hq))=uint16(ht)
hu=ce+8
if hu!=512{ce=hu
continue
}
break
break
}
cf=0
for{bc=b+1648+cf
hv=bc+512
hw=int32(*_u16(a,uint32(hv)))
hx=hw-3329
if base.I32_extend16_s(hx)<0{hy=hw
}else{hy=hx
}
*_u16(a,uint32(hv))=uint16(hy)
hz=bc+514
hA=int32(*_u16(a,uint32(hz)))
hB=hA-3329
if base.I32_extend16_s(hB)<0{hC=hA
}else{hC=hB
}
*_u16(a,uint32(hz))=uint16(hC)
hD=bc+516
hE=int32(*_u16(a,uint32(hD)))
hF=hE-3329
if base.I32_extend16_s(hF)<0{hG=hE
}else{hG=hF
}
*_u16(a,uint32(hD))=uint16(hG)
hH=bc+518
hI=int32(*_u16(a,uint32(hH)))
hJ=hI-3329
if base.I32_extend16_s(hJ)<0{hK=hI
}else{hK=hJ
}
*_u16(a,uint32(hH))=uint16(hK)
hL=cf+8
if hL!=512{cf=hL
continue
}
break
break
}
cg=0
for{bd=b+1648+cg
hM=bd+1024
hN=int32(*_u16(a,uint32(hM)))
hO=hN-3329
if base.I32_extend16_s(hO)<0{hP=hN
}else{hP=hO
}
*_u16(a,uint32(hM))=uint16(hP)
hQ=bd+1026
hR=int32(*_u16(a,uint32(hQ)))
hS=hR-3329
if base.I32_extend16_s(hS)<0{hT=hR
}else{hT=hS
}
*_u16(a,uint32(hQ))=uint16(hT)
hU=bd+1028
hV=int32(*_u16(a,uint32(hU)))
hW=hV-3329
if base.I32_extend16_s(hW)<0{hX=hV
}else{hX=hW
}
*_u16(a,uint32(hU))=uint16(hX)
hY=bd+1030
hZ=int32(*_u16(a,uint32(hY)))
h0=hZ-3329
if base.I32_extend16_s(h0)<0{h1=hZ
}else{h1=h0
}
*_u16(a,uint32(hY))=uint16(h1)
h2=cg+8
if h2!=512{cg=h2
continue
}
break
break
}
ch=0
for{ci=b+112+ch
h3=int32(*_i16(a,uint32(ci)))
h4=20159
h5=26
h6= -3329
n8=h3*h4>>(uint(h5)%32)*h6+h3
*_u16(a,uint32(ci))=uint16(n8)
h7=ci+2
h8=int32(*_i16(a,uint32(h7)))
n9=h8*h4>>(uint(h5)%32)*h6+h8
*_u16(a,uint32(h7))=uint16(n9)
h9=ch+4
if h9!=512{ch=h9
continue
}
break
break
}
cj=0
for{ia=b+112+cj
ib=512
ic=ia+ib
id=int32(*_i16(a,uint32(ic)))
ie=20159
ig=26
ih= -3329
oa=id*ie>>(uint(ig)%32)*ih+id
*_u16(a,uint32(ic))=uint16(oa)
ii=ia+514
ij=int32(*_i16(a,uint32(ii)))
ob=ij*ie>>(uint(ig)%32)*ih+ij
*_u16(a,uint32(ii))=uint16(ob)
ik=cj+4
if ik!=ib{cj=ik
continue
}
break
break
}
ck=0
for{il=b+112+ck
im=il+1024
in=int32(*_i16(a,uint32(im)))
io=20159
ip=26
iq= -3329
oc=in*io>>(uint(ip)%32)*iq+in
*_u16(a,uint32(im))=uint16(oc)
ir=il+1026
is=int32(*_i16(a,uint32(ir)))
od=is*io>>(uint(ip)%32)*iq+is
*_u16(a,uint32(ir))=uint16(od)
it=ck+4
if it!=512{ck=it
continue
}
break
break
}
cl=0
for{am=b+112+cl
iu=int32(*_u16(a,uint32(am)))
iv=iu-3329
if base.I32_extend16_s(iv)<0{iw=iu
}else{iw=iv
}
*_u16(a,uint32(am))=uint16(iw)
ix=am+2
iy=int32(*_u16(a,uint32(ix)))
iz=iy-3329
if base.I32_extend16_s(iz)<0{iA=iy
}else{iA=iz
}
*_u16(a,uint32(ix))=uint16(iA)
iB=am+4
iC=int32(*_u16(a,uint32(iB)))
iD=iC-3329
if base.I32_extend16_s(iD)<0{iE=iC
}else{iE=iD
}
*_u16(a,uint32(iB))=uint16(iE)
iF=am+6
iG=int32(*_u16(a,uint32(iF)))
iH=iG-3329
if base.I32_extend16_s(iH)<0{iI=iG
}else{iI=iH
}
*_u16(a,uint32(iF))=uint16(iI)
iJ=cl+8
if iJ!=512{cl=iJ
continue
}
break
break
}
cm=0
for{be=b+112+cm
iK=be+512
iL=int32(*_u16(a,uint32(iK)))
iM=iL-3329
if base.I32_extend16_s(iM)<0{iN=iL
}else{iN=iM
}
*_u16(a,uint32(iK))=uint16(iN)
iO=be+514
iP=int32(*_u16(a,uint32(iO)))
iQ=iP-3329
if base.I32_extend16_s(iQ)<0{iR=iP
}else{iR=iQ
}
*_u16(a,uint32(iO))=uint16(iR)
iS=be+516
iT=int32(*_u16(a,uint32(iS)))
iU=iT-3329
if base.I32_extend16_s(iU)<0{iV=iT
}else{iV=iU
}
*_u16(a,uint32(iS))=uint16(iV)
iW=be+518
iX=int32(*_u16(a,uint32(iW)))
iY=iX-3329
if base.I32_extend16_s(iY)<0{iZ=iX
}else{iZ=iY
}
*_u16(a,uint32(iW))=uint16(iZ)
i0=cm+8
if i0!=512{cm=i0
continue
}
break
break
}
cn=0
for{bf=b+112+cn
i1=bf+1024
i2=int32(*_u16(a,uint32(i1)))
i3=i2-3329
if base.I32_extend16_s(i3)<0{i4=i2
}else{i4=i3
}
*_u16(a,uint32(i1))=uint16(i4)
i5=bf+1026
i6=int32(*_u16(a,uint32(i5)))
i7=i6-3329
if base.I32_extend16_s(i7)<0{i8=i6
}else{i8=i7
}
*_u16(a,uint32(i5))=uint16(i8)
i9=bf+1028
ja=int32(*_u16(a,uint32(i9)))
jb=ja-3329
if base.I32_extend16_s(jb)<0{jc=ja
}else{jc=jb
}
*_u16(a,uint32(i9))=uint16(jc)
jd=bf+1030
je=int32(*_u16(a,uint32(jd)))
jf=je-3329
if base.I32_extend16_s(jf)<0{jg=je
}else{jg=jf
}
*_u16(a,uint32(jd))=uint16(jg)
jh=cn+8
if jh!=512{cn=jh
continue
}
break
break
}
co= -384
U=b+112
for{V=l1+co
ji=int32(*_u16(a,uint32(U)))
*_u8(a,uint32(V+384))=uint8(ji)
an=4
jj=int32(*_u16(a,uint32(U+an)))
*_u8(a,uint32(V+387))=uint8(jj)
jk=int32(*_u16(a,uint32(U+2)))
oe=int32(uint32(jk)>>(uint(an)%32))
*_u8(a,uint32(V+386))=uint8(oe)
jl=6
jm=int32(*_u16(a,uint32(U+jl)))
of=int32(uint32(jm)>>(uint(an)%32))
*_u8(a,uint32(V+389))=uint8(of)
cp=8
og=jk<<(uint(an)%32)|int32(uint32(ji)>>(uint(cp)%32))
*_u8(a,uint32(V+385))=uint8(og)
oh=jm<<(uint(an)%32)|int32(uint32(jj)>>(uint(cp)%32))
*_u8(a,uint32(V+388))=uint8(oh)
jn=co+jl
if jn!=0{co=jn
U=U+cp
continue
}
break
break
}
cq= -384
W=b+630
for{X=l1+cq
jo=6
jp=int32(*_u16(a,uint32(W-jo)))
*_u8(a,uint32(X+768))=uint8(jp)
jq=int32(*_u16(a,uint32(W)))
ao=4
oi=int32(uint32(jq)>>(uint(ao)%32))
*_u8(a,uint32(X+773))=uint8(oi)
jr=int32(*_u16(a,uint32(W-2)))
*_u8(a,uint32(X+771))=uint8(jr)
js=int32(*_u16(a,uint32(W-ao)))
oj=int32(uint32(js)>>(uint(ao)%32))
*_u8(a,uint32(X+770))=uint8(oj)
cr=8
ok=js<<(uint(ao)%32)|int32(uint32(jp)>>(uint(cr)%32))
*_u8(a,uint32(X+769))=uint8(ok)
ol=jq<<(uint(ao)%32)|int32(uint32(jr)>>(uint(cr)%32))
*_u8(a,uint32(X+772))=uint8(ol)
jt=cq+jo
if jt!=0{cq=jt
W=W+cr
continue
}
break
break
}
cs= -384
Y=b+1142
for{Z=l1+cs
ju=6
jv=int32(*_u16(a,uint32(Y-ju)))
*_u8(a,uint32(Z+1152))=uint8(jv)
jw=int32(*_u16(a,uint32(Y)))
ap=4
om=int32(uint32(jw)>>(uint(ap)%32))
*_u8(a,uint32(Z+1157))=uint8(om)
jx=int32(*_u16(a,uint32(Y-2)))
*_u8(a,uint32(Z+1155))=uint8(jx)
jy=int32(*_u16(a,uint32(Y-ap)))
on=int32(uint32(jy)>>(uint(ap)%32))
*_u8(a,uint32(Z+1154))=uint8(on)
ct=8
oo=jy<<(uint(ap)%32)|int32(uint32(jv)>>(uint(ct)%32))
*_u8(a,uint32(Z+1153))=uint8(oo)
op=jw<<(uint(ap)%32)|int32(uint32(jx)>>(uint(ct)%32))
*_u8(a,uint32(Z+1156))=uint8(op)
jz=cs+ju
if jz!=0{cs=jz
Y=Y+ct
continue
}
break
break
}
cu= -384
aa=b+1648
for{ab=l0+cu
jA=int32(*_u16(a,uint32(aa)))
*_u8(a,uint32(ab+384))=uint8(jA)
aq=4
jB=int32(*_u16(a,uint32(aa+aq)))
*_u8(a,uint32(ab+387))=uint8(jB)
jC=int32(*_u16(a,uint32(aa+2)))
oq=int32(uint32(jC)>>(uint(aq)%32))
*_u8(a,uint32(ab+386))=uint8(oq)
jD=6
jE=int32(*_u16(a,uint32(aa+jD)))
or=int32(uint32(jE)>>(uint(aq)%32))
*_u8(a,uint32(ab+389))=uint8(or)
cv=8
os=jC<<(uint(aq)%32)|int32(uint32(jA)>>(uint(cv)%32))
*_u8(a,uint32(ab+385))=uint8(os)
ot=jE<<(uint(aq)%32)|int32(uint32(jB)>>(uint(cv)%32))
*_u8(a,uint32(ab+388))=uint8(ot)
jF=cu+jD
if jF!=0{cu=jF
aa=aa+cv
continue
}
break
break
}
cw= -384
ac=b+2166
for{ad=l0+cw
jG=6
jH=int32(*_u16(a,uint32(ac-jG)))
*_u8(a,uint32(ad+768))=uint8(jH)
jI=int32(*_u16(a,uint32(ac)))
ar=4
ou=int32(uint32(jI)>>(uint(ar)%32))
*_u8(a,uint32(ad+773))=uint8(ou)
jJ=int32(*_u16(a,uint32(ac-2)))
*_u8(a,uint32(ad+771))=uint8(jJ)
jK=int32(*_u16(a,uint32(ac-ar)))
ov=int32(uint32(jK)>>(uint(ar)%32))
*_u8(a,uint32(ad+770))=uint8(ov)
cx=8
ow=jK<<(uint(ar)%32)|int32(uint32(jH)>>(uint(cx)%32))
*_u8(a,uint32(ad+769))=uint8(ow)
ox=jI<<(uint(ar)%32)|int32(uint32(jJ)>>(uint(cx)%32))
*_u8(a,uint32(ad+772))=uint8(ox)
jL=cw+jG
if jL!=0{cw=jL
ac=ac+cx
continue
}
break
break
}
cy= -384
ae=b+2678
for{af=l0+cy
jM=6
jN=int32(*_u16(a,uint32(ae-jM)))
*_u8(a,uint32(af+1152))=uint8(jN)
jO=int32(*_u16(a,uint32(ae)))
as=4
oy=int32(uint32(jO)>>(uint(as)%32))
*_u8(a,uint32(af+1157))=uint8(oy)
jP=int32(*_u16(a,uint32(ae-2)))
*_u8(a,uint32(af+1155))=uint8(jP)
jQ=int32(*_u16(a,uint32(ae-as)))
oz=int32(uint32(jQ)>>(uint(as)%32))
*_u8(a,uint32(af+1154))=uint8(oz)
cz=8
oA=jQ<<(uint(as)%32)|int32(uint32(jN)>>(uint(cz)%32))
*_u8(a,uint32(af+1153))=uint8(oA)
oB=jO<<(uint(as)%32)|int32(uint32(jP)>>(uint(cz)%32))
*_u8(a,uint32(af+1156))=uint8(oB)
jR=cy+jM
if jR!=0{cy=jR
ae=ae+cz
continue
}
break
break
}
pt= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l0+1176))=pt
pu= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l0+1168))=pu
pv= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0+1160))=pv
pw= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0+1152))=pw
oC=m.G0
at=oC-16
*_i32(a,uint32(at)+12)=b+48
ag=0
for{oD= *_i32(a,uint32(at)+12)
bg=0
*_u8(a,uint32(oD+ag))=uint8(bg)
oE= *_i32(a,uint32(at)+12)
*_u8(a,uint32(oE+ag+1))=uint8(bg)
oF= *_i32(a,uint32(at)+12)
*_u8(a,uint32(oF+ag+2))=uint8(bg)
oG= *_i32(a,uint32(at)+12)
*_u8(a,uint32(oG+ag+3))=uint8(bg)
jS=ag+4
if 64!=jS{ag=jS
continue
}
break
break
}
oH=m.G0
au=oH-16
*_i32(a,uint32(au)+12)=b+112
ah=0
for{oI= *_i32(a,uint32(au)+12)
bh=0
*_u8(a,uint32(oI+ah))=uint8(bh)
oJ= *_i32(a,uint32(au)+12)
*_u8(a,uint32(oJ+ah+1))=uint8(bh)
oK= *_i32(a,uint32(au)+12)
*_u8(a,uint32(oK+ah+2))=uint8(bh)
oL= *_i32(a,uint32(au)+12)
*_u8(a,uint32(oL+ah+3))=uint8(bh)
jT=ah+4
if 1536!=jT{ah=jT
continue
}
break
break
}
oM=m.G0
av=oM-16
*_i32(a,uint32(av)+12)=b+3184
ai=0
for{oN= *_i32(a,uint32(av)+12)
bi=0
*_u8(a,uint32(oN+ai))=uint8(bi)
oO= *_i32(a,uint32(av)+12)
*_u8(a,uint32(oO+ai+1))=uint8(bi)
oP= *_i32(a,uint32(av)+12)
*_u8(a,uint32(oP+ai+2))=uint8(bi)
oQ= *_i32(a,uint32(av)+12)
*_u8(a,uint32(oQ+ai+3))=uint8(bi)
jU=ai+4
if 1536!=jU{ai=jU
continue
}
break
break
}
oR=m.G0
aj=oR-16
*_i32(a,uint32(aj)+12)=b
ak=0
for{oS= *_i32(a,uint32(aj)+12)
bj=0
*_u8(a,uint32(oS+ak))=uint8(bj)
oT= *_i32(a,uint32(aj)+12)
*_u8(a,uint32(oT+ak+1))=uint8(bj)
oU= *_i32(a,uint32(aj)+12)
*_u8(a,uint32(oU+ak+2))=uint8(bj)
oV= *_i32(a,uint32(aj)+12)
*_u8(a,uint32(oV+ak+3))=uint8(bj)
cA=ak+4
if 32!=cA{ak=cA
continue
}
break
break
}
cB=cA
jV=1
for{oW= *_i32(a,uint32(aj)+12)
oX=0
*_u8(a,uint32(oW+cB))=uint8(oX)
jW=1
jX=jV-jW
if jX!=0{cB=cB+jW
jV=jX
continue
}
break
break
}
base.MemoryCopy(m,l1+1152,l0,int32(1184))
cC=0
oY=m.G0
r=oY-256
m.G0=r
Fn2843(m,r)
a=m.M
*_u8(a,uint32(r)+236)=uint8(cC)
*_i32(a,uint32(r)+232)=32
*_i64(a,uint32(r)+224)=584115552256
cD=cC
bk=cC
for{jY= *_i32(a,uint32(r)+228)
if jY==cD{Fn36922(m,r)
a=m.M
jZ=0
*_i32(a,uint32(r)+224)=jZ
oZ= *_i32(a,uint32(r)+228)
j0=oZ
cE=jZ
}else{j0=jY
cE=cD
}
j1=j0-cE
j2=1184-bk
if uint32(j1)<uint32(j2){bl=j1
}else{bl=j2
}
Fn36923(m,r,l0+bk,cE,bl)
a=m.M
o0= *_i32(a,uint32(r)+224)
j3=o0+bl
*_i32(a,uint32(r)+224)=j3
j4=bl+bk
if uint32(j4)<1184{cD=j3
bk=j4
continue
}
break
break
}
Fn36928(m,r,l1+2336)
a=m.M
j5=256
Fn37037(m,r,j5)
a=m.M
m.G0=r+j5
px= *_i64(a,uint32(l2+56))
*_i64(a,uint32(l1+2392))=px
py= *_i64(a,uint32(l2+48))
*_i64(a,uint32(l1+2384))=py
pz= *_i64(a,uint32(l2+40))
*_i64(a,uint32(l1+2376))=pz
pA= *_i64(a,uint32(l2+32))
*_i64(a,uint32(l1+2368))=pA
m.G0=b+9328
return 0
}
func Fn37697(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var ij,ik,il,j,f,Y,k,c,im,R,O,bK,dh,bL,di,Z int32
var in,io,ip,iq,ir,dj,aY,bM,dk,is,it,dl,aZ,iu,dm,dn int32
var iv,do,dp,iw,dq,ix,iy,dr,iz,bN,aA,iA,ds,iB,dt,a0 int32
var iC,iD,iE,du,iF,iG,P,aB,s,aC,iH,iI,iJ,iK,d,iL int32
var dv,iM,iN,bO,dw,iO,iP,bP,dx,iQ,iR,bQ,dy,iS,iT,bR int32
var dz,iU,iV,bS,dA,iW,iX,bT,dB,iY,iZ,bU,dC,i0,i1,dD int32
var A,B,t,dE,dF,a1,i2,a2,dG,aa,i3,dH,dI,i4,dJ,i5 int32
var dK,i6,a3,i7,i8,i9,ja,dL,bV,dM,dN,a4,ab,aD,jb,jc int32
var dO,dP,bW,dQ,a5,bX,dR,jd,je,dS,a6,jf,dT,dU,jg,dV int32
var dW,bY,jh,dX,aE,dY,a7,ji,bZ,ac,aF,dZ,d0,d1,S,b0 int32
var d2,d3,d4,d5,d6,d7,d8,ad,jj,b1,b2,jk,aG,jl,d9,a8 int32
var jm,b3,ae,aH,ea,eb,ec,T,b4,ed,ee,ef,eg,eh,ei,ej int32
var af,jn,b5,jo,H,jp,ek,aI,b6,u,jq,b7,ag,aJ,el,em int32
var en,U,b8,eo,ep,eq,er,es,et,eu,ah,a9,ev,jr,b9,ai int32
var aK,ew,ex,ey,V,ca,ez,eA,eB,eC,eD,eE,eF,aj,eG,eH int32
var cb,eI,eJ,r,eK,js,jt,cc,eL,ju,jv,ak,eM,eN,ba,eO int32
var bb,jw,eP,eQ,jx,jy,n,jz,jA,cd,ce,eR,eS,cf,eT,eU int32
var al,o,cg,jB,eV,jC,jD,I,bc,eW,p,eX,jE,jF,eY,jG int32
var eZ,jH,jI,jJ,jK,e0,jL,l,jM,ch,ci,jN,jO,aL,bd,jP int32
var e1,e2,e3,e4,e5,e6,e7,e8,cj,e9,fa,fb,fc,J,fd,fe int32
var jQ,jR,ff,fg,fh,ck,fi,cl,fj,am,jS,jT,fk,jU,b,jV int32
var aM,W,Q,cm,v,jW,cn,co,jX,fl,jY,fm,jZ,cp,fn,be int32
var fo,an,aN,ao,fp,fq,aO,cq,fr,fs,ft,fu,fv,cr,fw,fx int32
var K,X,fy,j0,cs,fz,bf,fA,ap,aP,aq,fB,fC,aQ,ct,fD int32
var fE,fF,fG,fH,cu,fI,fJ,L,j1,fK,fL,fM,fN,fO,fP,fQ int32
var fR,cv,fS,j2,fT,fU,fV,fW,fX,cw,fY,fZ,j3,bg,f0,f1 int32
var f2,cx,cy,cz,f3,f4,f5,cA,f6,cB,g,j4,w,j5,bh,j6 int32
var j7,cC,f7,j8,f8,j9,cD,f9,ka,kb,cE,ga,kc,kd,cF,gb int32
var ke,kf,cG,gc,kg,kh,cH,gd,ki,kj,cI,ge,gf,kk,kl,cJ int32
var C,D,x,gg,gh,bi,km,bj,gi,ar,kn,gj,gk,ko,gl,kp int32
var gm,kq,bk,kr,ks,kt,ku,gn,cK,gp,gq,bl,as,aR,kv,kw int32
var gr,gs,cL,gt,bm,cM,gu,kx,ky,gv,bn,kz,gw,gx,kA,gy int32
var gz,cN,cO,kB,kC,kD,gA,kE,gB,gC,aS,gD,gE,bo,gF,h int32
var y,kF,bp,kG,kH,cP,gG,kI,gH,kJ,cQ,gI,kK,kL,cR,gJ int32
var kM,kN,cS,gK,kO,kP,cT,gL,kQ,kR,cU,gM,kS,kT,cV,gN int32
var gO,kU,kV,cW,E,F,z,gP,gQ,bq,kW,br,gR,at,kX,gS int32
var gT,kY,gU,kZ,gV,k0,bs,k1,k2,k3,k4,gW,cX,gX,gY,bt int32
var au,aT,k5,k6,gZ,g0,cY,g1,bu,cZ,g2,k7,k8,g3,bv,k9 int32
var g4,g5,la,g6,g7,c0,i,g8,c1,g9,c2,ha,av,lb,lc,ld int32
var bw,c3,hb,le,lf,hc,bx,lg,hd,he,lh,hf,hg,li,hh,lj int32
var lk,hi,ll,c4,aU,hj,hk,hl,hm,hn,ho,hp,lm,ln,aw,hq int32
var hr,G,c5,lo,hs,ht,by,lp,hu,c6,lq,lr,hv,ls,lt,hw int32
var lu,c7,e int32
var aV,hx,bz,ax,bA,c8,hy,hz,N,hA,bB,hB,bC,lv,hC,bD int64
var hD,hE,hF,hG,c9,hH,da,hI,hJ,hK,lw,db,dc,hL,hM,hN int64
var dd,hO,ay,lx,az,bE,de,hP,hQ,q,aW,ly,lz,hR,hS,hT int64
var hU,lA,lB,hV,lC,lD,hW,hX,hY,hZ,h0,lE,df,h1,h2,bF int64
var h3,lF,h4,lG,dg,h5,h6,bG,aX,bH,lH,lI,h7,h8,h9,ia int64
var lJ,lK,lL,lM,lN,lO,lP,lQ,lR,ib,ic,id,ie,lS,lT,lU int64
var lV,lW,lX,lY,lZ,ig,ih,ii,l9,bI,bJ int64
ij=m.G0
ik=m.G4
if ij-ik<65536{goto W
}
il=m.G0
j=il-80
m.G0=j
f=l0+56
Y=l0+248
k=l0+336
c=l0+340
im= *_i32(a,uint32(l0))
switch im{case 0:goto X
case 1:goto Y
case 2:goto Z
case 3:goto aa
case 4:goto ab
case 5:goto ac
case 6:goto ad
default:e=11
}
a:m.G0=j+80
return e
W:base.Wasm_trap_unreachable()
for{}
o:O=R
p:switch O{case 0:goto ae
case 1:goto af
case 2:goto ag
case 3:goto ah
case 4:goto ai
case 5:goto aj
default:}
ht= *_i32(a,uint32(l3))
if uint32(ht)<uint32(l4){goto ak
}
al:if l8!=3{goto am
}
lr= *_i32(a,uint32(k))
if lr!=0{goto an
}
hv=1
ao:e=hv
goto a
ad:R=6
goto o
ac:R=5
goto o
ab:R=4
goto o
aa:R=2
goto o
Z:R=1
goto o
Y:R=3
goto o
X:R=0
goto o
ap:e=5
goto a
aj:c1= *_i32(a,uint32(l3))
g9=l4-c1
c2= *_i32(a,uint32(k))
ha=12-c2
if uint32(g9)<uint32(ha){goto aq
}
av=ha
ar:if av==0{goto C
}
if av==0{goto C
}
base.MemoryCopy(m,c2+c,l2+c1,av)
C: *_i32(a,uint32(k))=c2+av
*_i32(a,uint32(l3))=av+c1
lb= *_i32(a,uint32(k))
if uint32(lb)<12{goto as
}
*_i32(a,uint32(k))=0
lc=int32(*_u16(a,uint32(c)+10))
ld=int32(*(*uint16)(unsafe.Add(a,_consts[175])))
if lc!=ld{aU=7
goto D
}
bw=l0+344
c3= -1
hb=6
at:le=int32(*_u8(a,uint32(bw+1)))
lf=int32(*_u8(a,uint32(bw)))
hc=255
bx=2
lg= *_i32(a,uint32((lf^c3&hc)<<(uint(bx)%32))+uint32(_consts[176]))
hd=8
he=lg^int32(uint32(c3)>>(uint(hd)%32))
lh= *_i32(a,uint32((le^he&hc)<<(uint(bx)%32))+uint32(_consts[176]))
hf=lh^int32(uint32(he)>>(uint(hd)%32))
hg=hb-bx
if hg!=0{bw=bw+bx
c3=hf
hb=hg
goto at
}
li= *_i32(a,uint32(c))
if hf^-1!=li{aU=9
goto D
}
hh=8
lj=int32(*_u8(a,uint32(c)+8))
if lj!=0{c4=hh
goto E
}
lk=int32(*_u8(a,uint32(c)+9))
if 15<uint32(lk){c4=hh
goto E
}
hi=0
*_i32(a,uint32(j))=hi
ll=int32(*_u8(a,uint32(c)+9))
*_i32(a,uint32(j)+16)=ll&15
lY=int64(*_u32(a,uint32(c)+4))
*_i64(a,uint32(j)+8)=lY<<2+4
c4=hi
E:aU=c4
D:if aU!=0{goto au
}
hk= *_i32(a,uint32(l0)+304)
lZ= *_i64(a,uint32(hk)+32)
ig= *_i64(a,uint32(hk)+24)
hl=0
if 0<=ig{goto av
}
ho=hl
aw:l9= *_i64(a,uint32(j)+8)
if(lZ+base.I64_extend_i32_u(ho+1)+7)&-4!=l9{goto ax
}
hp=8
lm= *_i32(a,uint32(Y))
if lm!=0{G=hp
goto g
}
ln= *_i32(a,uint32(j))
if ln!=0{G=hp
goto g
}
aw=11
hq= *_i32(a,uint32(Y)+16)
if 15<uint32(hq){G=aw
goto g
}
hr= *_i32(a,uint32(j)+16)
if 15<uint32(hr){G=aw
goto g
}
if hq!=hr{c5=9
goto ay
}
bI= *_i64(a,uint32(Y)+8)
if bI== -1{goto F
}
bJ= *_i64(a,uint32(j)+8)
if bJ== -1{goto F
}
if 17179869180<uint64(bI-4){G=aw
goto g
}
if bI&3!=0{G=aw
goto g
}
if 17179869180<uint64(bJ-4){G=aw
goto g
}
if bJ&3!=0{G=aw
goto g
}
if bI!=bJ{G=9
goto g
}
F:G=0
g:c5=G
ay:if c5!=0{e=c5
goto a
}
lo=int32(*_u8(a,uint32(l0)+332))
if lo==0{goto az
}
hs=6
*_i32(a,uint32(l0))=hs
O=hs
goto p
ai:jU= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(jU){goto aA
}
b= *_i32(a,uint32(l0)+304)
jV=m.G0
aM=jV-16
m.G0=aM
W= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(W){goto aB
}
Q=b+280
cm=b+176
v=b+304
jW= *_i32(a,uint32(b))
cn=jW
co=W
aC:switch cn{case 0:goto aD
case 1:goto aE
case 2,3:goto aF
case 4:goto aG
case 5:goto aH
case 6:goto z
default:i=11
}
b:m.G0=aM+16
if i!=1{e=i
goto a
}
g8=5
*_i32(a,uint32(l0))=g8
O=g8
goto p
ah:fd=0
fe= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(fe){e=fd
goto a
}
jQ= *_i32(a,uint32(k))
if jQ!=0{goto aI
}
ff=int32(*_u8(a,uint32(l2+fe)))
if ff==0{goto aJ
}
fg=ff<<2+4
*_i32(a,uint32(l0)+60)=fg
fh=fg
aK:ck= *_i32(a,uint32(l3))
fi=l4-ck
cl= *_i32(a,uint32(k))
fj=fh-cl
if uint32(fi)<uint32(fj){goto aL
}
am=fj
aM:if am==0{goto G
}
if am==0{goto G
}
base.MemoryCopy(m,cl+c,l2+ck,am)
G: *_i32(a,uint32(k))=cl+am
*_i32(a,uint32(l3))=am+ck
jS= *_i32(a,uint32(l0)+336)
jT= *_i32(a,uint32(l0)+60)
if uint32(jS)<uint32(jT){e=fd
goto a
}
*_i32(a,uint32(l0))=2
*_i32(a,uint32(l0)+336)=0
O=1
goto p
H:O=3
goto p
ag:jJ= *_i32(a,uint32(l0)+8)
jK= *_i32(a,uint32(l0)+28)
e0=m.T0[jK].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,jJ,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
jL=m.ExcPending
if jL!=0{goto h
}
if e0!=1{e=e0
goto a
}
l= *_i32(a,uint32(l0)+304)
az=0
if f==0{q=az
goto i
}
jM= *_i32(a,uint32(f))
if 1<uint32(jM){q=az
goto i
}
ch= *_i32(a,uint32(f)+4)
if 1016<uint32(ch-8){q=az
goto i
}
if ch&3!=0{q=az
goto i
}
bE= *_i64(a,uint32(f)+16)
if bE< -1{q=az
goto i
}
if bE==0{q=az
goto i
}
ci= *_i32(a,uint32(f)+8)
if uint32(ci)<16{goto aN
}
de=0
aO:if bE== -1{q=de
goto i
}
if 15<uint32(ci){q=de
goto i
}
jN=Fn37648(m,ci)
a=m.M
hP=base.I64_extend_i32_u(jN)+(bE+base.I64_extend_i32_u(ch))
if uint64(hP)<=9223372036854775804{goto aP
}
hQ=0
aQ:q=hQ
i:aW= *_i64(a,uint32(l0)+80)
jO=m.G0
aL=jO-16
m.G0=aL
bd=11
if l==0{J=bd
goto q
}
if aW<0{J=bd
goto q
}
if uint64(q-9223372036854775805)<9223372036854775816{J=bd
goto q
}
jP= *_i32(a,uint32(l))
if jP!=0{J=bd
goto q
}
ly= *_i64(a,uint32(l)+16)
*_i64(a,uint32(l)+16)=ly+aW
lz= *_i64(a,uint32(l)+8)
*_i64(a,uint32(l)+8)=lz+(q+3)&9223372036854775804
e1=0
if 0<=q{goto aR
}
e4=e1
aS:e5=0
if 0<=aW{goto aT
}
e8=e5
aU:lA= *_i64(a,uint32(l)+24)
*_i64(a,uint32(l)+24)=lA+1
lB= *_i64(a,uint32(l)+32)
*_i64(a,uint32(l)+32)=lB+base.I64_extend_i32_u(e4+e8)
*_i64(a,uint32(aL)+8)=aW
*_i64(a,uint32(aL))=q
Fn37650(m,l+40,10,aL,16)
a=m.M
cj=9
hV= *_i64(a,uint32(l)+8)
if hV<0{J=cj
goto q
}
lC= *_i64(a,uint32(l)+16)
if lC<0{J=cj
goto q
}
lD= *_i64(a,uint32(l)+32)
hW= *_i64(a,uint32(l)+24)
e9=0
if 0<=hW{goto aV
}
fc=e9
aW:hZ=(lD+base.I64_extend_i32_u(fc+1)+7)& -4
if 17179869184<uint64(hZ){J=cj
goto q
}
J=base.I32_wrap_i64((hZ+hV+24)>>63)&9
q:m.G0=aL+16
if J!=0{e=J
goto a
}
*_i32(a,uint32(l0))=1
goto H
af: *_i32(a,uint32(l0)+56)=1
*_i32(a,uint32(l0)+88)=j
iG=m.G0
P=iG-16
m.G0=P
aB=11
if f==0{n=aB
goto c
}
if c==0{n=aB
goto c
}
s= *_i32(a,uint32(f)+32)
if s==0{n=aB
goto c
}
aC=0
*_i32(a,uint32(s)+72)=aC
aV= -1
*_i64(a,uint32(s)+64)=aV
*_i32(a,uint32(s)+56)=aC
*_i64(a,uint32(s)+48)=aV
*_i32(a,uint32(s)+40)=aC
*_i64(a,uint32(s)+32)=aV
*_i32(a,uint32(s)+24)=aC
*_i64(a,uint32(s)+16)=aV
*_i32(a,uint32(s)+8)=aC
*_i64(a,uint32(s))=aV
iH= *_i32(a,uint32(f))
if 2<=uint32(iH){goto aX
}
aY:iI=0
*_u8(a,uint32(f)+184)=uint8(iI)
iJ= *_i32(a,uint32(f)+4)
iK=int32(*_u8(a,uint32(c)))
d=iK<<2
if iJ!=d+4{n=aB
goto c
}
iL= *_i32(a,uint32(f)+8)
if 15<uint32(iL){n=aB
goto c
}
dv= -1
if 9<=uint32(d){goto aZ
}
a4=c
ab=d
aD=dv
a0:if ab==0{bY=aD
goto I
}
if ab&1!=0{goto a1
}
dP=a4
bW=aD
dQ=ab
a2:if ab==1{bY=bW
goto I
}
a5=dP
bX=bW
dR=dQ
a3:jd=int32(*_u8(a,uint32(a5+1)))
je=int32(*_u8(a,uint32(a5)))
dS=255
a6=2
jf= *_i32(a,uint32((je^bX&dS)<<(uint(a6)%32))+uint32(_consts[176]))
dT=8
dU=jf^int32(uint32(bX)>>(uint(dT)%32))
jg= *_i32(a,uint32((jd^dU&dS)<<(uint(a6)%32))+uint32(_consts[176]))
dV=jg^int32(uint32(dU)>>(uint(dT)%32))
dW=dR-a6
if dW!=0{a5=a5+a6
bX=dV
dR=dW
goto a3
}
bY=dV
I:jh= *_i32(a,uint32(d+c))
if bY^-1!=jh{goto a4
}
dX=int32(*_u8(a,uint32(c)+1))
if dX&60!=0{goto a5
}
*_i32(a,uint32(P)+12)=2
aE=l0+72
if dX&64!=0{goto a6
}
*_i64(a,uint32(aE))= -1
a7:aG=l0+80
jl=int32(*_i8(a,uint32(c)+1))
if jl<0{goto a8
}
*_i64(a,uint32(aG))= -1
a9:jn=int32(*_u8(a,uint32(c)+1))
b5=0
ba:jo= *_i32(a,uint32(f)+32)
H=jo+b5
jp=m.G0
ek=16
aI=jp-ek
m.G0=aI
b6=0
*_i32(a,uint32(H)+8)=b6
u=P+12
jq=m.G0
b7=jq-ek
*_i64(a,uint32(H))=0
ag= *_i32(a,uint32(u))
if uint32(ag)<uint32(d){goto bb
}
ah=9
t:if ah!=0{ak=ah
goto u
}
lv= *_i64(a,uint32(H))
if 4611686018427387903<uint64(lv){ak=9
goto u
}
a9=aI+8
ev=0
jr=m.G0
b9=jr-16
*_i64(a,uint32(a9))=0
ai= *_i32(a,uint32(u))
if uint32(ai)<uint32(d){goto bc
}
aj=9
v:if aj!=0{ak=aj
goto u
}
hD= *_i64(a,uint32(aI)+8)
eG= *_i32(a,uint32(u))
if uint64(base.I64_extend_i32_u(d-eG))<uint64(hD){ak=9
goto u
}
eH=0
*_i32(a,uint32(H)+8)=eH
cb=8
eI=base.I32_wrap_i64(hD)
if eI!=0{goto bd
}
eJ=eH
be:hE= *_i64(a,uint32(H))
hF=hE-3
if 30<uint64(hF){goto bf
}
switch base.I32_wrap_i64(hF)-1{case 0:goto bg
case 1:goto bh
case 2:goto bi
case 3:goto bj
case 4:goto bk
case 5:goto bl
case 6:goto bm
case 7:goto bn
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:cc=cb
goto J
case 29:goto bo
default:}
r=26781752
d:eK= *_i32(a,uint32(r)+16)
if eK==0{eL=eJ
goto bp
}
js=m.T0[eK].(func(*base.Module,int32,int32,int32,int32)int32)(m,H+8,l1,c+eG,eI)
a=m.M
jt=m.ExcPending
if jt!=0{goto h
}
cc=js
J:eL=cc
bp:ju= *_i32(a,uint32(u))
jv= *_i32(a,uint32(aI)+8)
*_i32(a,uint32(u))=ju+jv
ak=eL
u:m.G0=aI+16
if ak!=0{eQ=ak
goto bq
}
eM=b5+16
if jn&3<<4+16!=eM{b5=eM
goto ba
}
eN=0
ba= *_i32(a,uint32(P)+12)
if uint32(d)<=uint32(ba){n=eN
goto c
}
if uint32(d)<uint32(ba){goto br
}
eO=d
bs:bb=ba
bt:jw=int32(*_u8(a,uint32(bb+c)))
if jw==0{goto bu
}
*_i32(a,uint32(P)+12)=bb+1
eQ=8
bq:jx= *_i32(a,uint32(f)+32)
Fn37595(m,jx,l1)
a=m.M
jy=m.ExcPending
if jy!=0{goto h
}
n=eQ
c:m.G0=P+16
if n!=0{e=n
goto a
}
jz=int32(*_u8(a,uint32(l0)+331))
*_u8(a,uint32(l0)+240)=uint8(jz)
jA=m.G0
cd=jA-16
m.G0=cd
c9= -1
ce=0
eR=11
if j==ce{I=eR
goto j
}
hH= *_i64(a,uint32(j))
if hH== -1{I=eR
goto j
}
da=hH
eS=ce
cf=j+16
eT=ce
eU=1
bv:al=8
hI=da-3
if 30<uint64(hI){goto bw
}
switch base.I32_wrap_i64(hI)-1{case 0:goto bx
case 1:goto by
case 2:goto bz
case 3:goto bA
case 4:goto bB
case 5:goto bC
case 6:goto bD
case 7:goto bE
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:I=al
goto j
case 29:goto bF
default:}
o=26772384
e:if eU&1==0{I=al
goto j
}
cg=eS+1
jB=int32(*_u8(a,uint32(o)+14))
eV=eT+jB
hK= *_i64(a,uint32(cf))
jC=int32(*_u8(a,uint32(o)+12))
if hK!= -1{da=hK
eS=cg
cf=cf+16
eT=eV
eU=jC
goto bv
}
if 4<uint32(cg){I=al
goto j
}
jD=int32(*_u8(a,uint32(o)+13))
if jD&1==0{I=al
goto j
}
if 3<uint32(eV){I=al
goto j
}
*_i32(a,uint32(cd+12))=cg
I=0
j:if I!=0{ay=c9
goto A
}
lw= *_i64(a,uint32(j))
bc=j+16
db=lw
dc=0
bG:hL=db-3
if 30<uint64(hL){goto bH
}
switch base.I32_wrap_i64(hL)-1{case 0:goto bI
case 1:goto bJ
case 2:goto bK
case 3:goto bL
case 4:goto bM
case 5:goto bN
case 6:goto bO
case 7:goto bP
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:goto K
case 29:goto bQ
default:}
eW=26781752
bR:p=eW
f:if p==0{ay=c9
goto A
}
eX= *_i32(a,uint32(p)+12)
if eX!=0{goto bS
}
dd=dc+1024
bT:hO= *_i64(a,uint32(bc))
if hO!= -1{bc=bc+16
db=hO
dc=dd
goto bG
}
ay=dd+32768
A:m.G0=cd+16
if ay== -1{goto bU
}
*_i64(a,uint32(l0)+320)=ay
lx= *_i64(a,uint32(l0)+312)
if uint64(ay)<=uint64(lx){goto bV
}
eY=6
bW:Fn37595(m,j,l1)
a=m.M
jG=m.ExcPending
if jG!=0{goto h
}
*_i32(a,uint32(l0)+88)=0
e=eY
goto a
ae:bK= *_i32(a,uint32(l3))
dh=l4-bK
bL= *_i32(a,uint32(k))
di=12-bL
if uint32(dh)<uint32(di){goto bX
}
Z=di
bY:if Z==0{goto L
}
if Z==0{goto L
}
base.MemoryCopy(m,bL+c,l2+bK,Z)
L: *_i32(a,uint32(k))=bL+Z
*_i32(a,uint32(l3))=Z+bK
in= *_i32(a,uint32(k))
if uint32(in)<12{goto bZ
}
*_i32(a,uint32(k))=0
io= *_i32(a,uint32(c))
ip= *(*int32)(unsafe.Add(a,_consts[177]))
iq=int32(*_u16(a,uint32(l0+344)))
ir=int32(*(*uint16)(unsafe.Add(a,_consts[178])))
if io^ip|(iq^ir)!=0{aA=7
goto M
}
dj=l0+346
aY=dj
bM= -1
dk=2
b0:is=int32(*_u8(a,uint32(aY+1)))
it=int32(*_u8(a,uint32(aY)))
dl=255
aZ=2
iu= *_i32(a,uint32((it^bM&dl)<<(uint(aZ)%32))+uint32(_consts[176]))
dm=8
dn=iu^int32(uint32(bM)>>(uint(dm)%32))
iv= *_i32(a,uint32((is^dn&dl)<<(uint(aZ)%32))+uint32(_consts[176]))
do=iv^int32(uint32(dn)>>(uint(dm)%32))
dp=dk-aZ
if dp!=0{aY=aY+aZ
bM=do
dk=dp
goto b0
}
iw= *_i32(a,uint32(c)+8)
if do^-1!=iw{aA=9
goto M
}
dq=8
ix=int32(*_u8(a,uint32(dj)))
if ix!=0{bN=dq
goto N
}
iy=int32(*_u8(a,uint32(c)+7))
if 15<uint32(iy){bN=dq
goto N
}
dr=0
*_i32(a,uint32(Y))=dr
iz=int32(*_u8(a,uint32(c)+7))
*_i64(a,uint32(Y)+8)= -1
*_i32(a,uint32(Y)+16)=iz&15
bN=dr
N:aA=bN
M:if aA!=0{goto b1
}
iB=0
*_u8(a,uint32(l0)+333)=uint8(iB)
dt=1
*_i32(a,uint32(l0))=dt
a0= *_i32(a,uint32(l0)+264)
*_i32(a,uint32(l0)+64)=a0
iC=int32(*_u8(a,uint32(l0)+328))
if iC!=dt{goto O
}
if a0!=0{goto O
}
e=2
goto a
bX:Z=dh
goto bY
bZ:e=0
goto a
b1:if aA!=7{e=aA
goto a
}
iA=int32(*_u8(a,uint32(l0)+333))
if iA!=0{goto b2
}
ds=9
b3:e=ds
goto a
b2:ds=7
goto b3
O:iD=int32(*_u8(a,uint32(l0)+329))
if iD!=1{goto b4
}
if uint32(a0)<=15{goto b5
}
du=0
b6:if du==0{e=3
goto a
}
b4:iF=int32(*_u8(a,uint32(l0)+330))
if iF==0{goto H
}
e=4
goto a
b5:iE=int32(*_u8(a,uint32(a0)+uint32(_consts[179])))
du=iE
goto b6
aX: *_i32(a,uint32(f))=1
goto aY
aZ:if c&7==0{goto b7
}
iM=int32(*_u8(a,uint32(c)))
iN= *_i32(a,uint32((iM^255)<<2)+uint32(_consts[176]))
bO=iN^16777215
dw=l0+341
if dw&7==0{goto b8
}
iO=int32(*_u8(a,uint32(c)+1))
iP= *_i32(a,uint32((iO^bO&255)<<2)+uint32(_consts[176]))
bP=iP^int32(uint32(bO)>>8)
dx=l0+342
if dx&7==0{goto b9
}
iQ=int32(*_u8(a,uint32(c)+2))
iR= *_i32(a,uint32((iQ^bP&255)<<2)+uint32(_consts[176]))
bQ=iR^int32(uint32(bP)>>8)
dy=l0+343
if dy&7==0{goto ca
}
iS=int32(*_u8(a,uint32(c)+3))
iT= *_i32(a,uint32((iS^bQ&255)<<2)+uint32(_consts[176]))
bR=iT^int32(uint32(bQ)>>8)
dz=l0+344
if dz&7==0{goto cb
}
iU=int32(*_u8(a,uint32(c)+4))
iV= *_i32(a,uint32((iU^bR&255)<<2)+uint32(_consts[176]))
bS=iV^int32(uint32(bR)>>8)
dA=l0+345
if dA&7==0{goto cc
}
iW=int32(*_u8(a,uint32(c)+5))
iX= *_i32(a,uint32((iW^bS&255)<<2)+uint32(_consts[176]))
bT=iX^int32(uint32(bS)>>8)
dB=l0+346
if dB&7==0{goto cd
}
iY=int32(*_u8(a,uint32(c)+6))
iZ= *_i32(a,uint32((iY^bT&255)<<2)+uint32(_consts[176]))
bU=iZ^int32(uint32(bT)>>8)
dC=l0+347
if dC&7==0{goto ce
}
i0=int32(*_u8(a,uint32(c)+7))
i1= *_i32(a,uint32((i0^bU&255)<<2)+uint32(_consts[176]))
dD=8
A=d-dD
B=i1^int32(uint32(bU)>>(uint(dD)%32))
t=l0+348
k:dE=A& -8
if dE!=0{goto cf
}
dM=B
dN=t
cg:a4=dN
ab=A&7
aD=dM
goto a0
b7:A=d
B=dv
t=c
goto k
b8:A=d-1
B=bO
t=dw
goto k
b9:A=d-2
B=bP
t=dx
goto k
ca:A=d-3
B=bQ
t=dy
goto k
cb:A=d-4
B=bR
t=dz
goto k
cc:A=d-5
B=bS
t=dA
goto k
cd:A=d-6
B=bT
t=dB
goto k
ce:A=d-7
B=bU
t=dC
goto k
cf:dF=B
a1=t
ch:i2= *_i32(a,uint32(a1))
a2=i2^dF
dG=6
aa=1020
i3= *_i32(a,uint32(int32(uint32(a2)>>(uint(dG)%32))&aa)+uint32(_consts[180]))
dH=255
dI=2
i4= *_i32(a,uint32(a2&dH<<(uint(dI)%32))+uint32(_consts[181]))
dJ=14
i5= *_i32(a,uint32(int32(uint32(a2)>>(uint(dJ)%32))&aa)+uint32(_consts[182]))
dK=22
i6= *_i32(a,uint32(int32(uint32(a2)>>(uint(dK)%32))&aa)+uint32(_consts[183]))
a3= *_i32(a,uint32(a1+4))
i7= *_i32(a,uint32(a3&dH<<(uint(dI)%32))+uint32(_consts[184]))
i8= *_i32(a,uint32(int32(uint32(a3)>>(uint(dG)%32))&aa)+uint32(_consts[185]))
i9= *_i32(a,uint32(int32(uint32(a3)>>(uint(dJ)%32))&aa)+uint32(_consts[186]))
ja= *_i32(a,uint32(int32(uint32(a3)>>(uint(dK)%32))&aa)+uint32(_consts[176]))
dL=i3^i4^i5^i6^i7^i8^i9^ja
bV=a1+8
if uint32(bV)<uint32(dE+t){dF=dL
a1=bV
goto ch
}
dM=dL
dN=bV
goto cg
a1:jb=int32(*_u8(a,uint32(a4)))
jc= *_i32(a,uint32((jb^aD&255)<<2)+uint32(_consts[176]))
dO=1
dP=a4+dO
bW=jc^int32(uint32(aD)>>8)
dQ=ab-dO
goto a2
a4:n=9
goto c
a5:n=8
goto c
a6:dY=0
a7=P+12
ji=m.G0
bZ=ji-16
*_i64(a,uint32(aE))=0
ac= *_i32(a,uint32(a7))
if uint32(ac)<uint32(d){goto ci
}
ad=9
w:if ad!=0{n=ad
goto c
}
ax=0
if f==0{N=ax
goto l
}
jj= *_i32(a,uint32(f))
if 1<uint32(jj){N=ax
goto l
}
b1= *_i32(a,uint32(f)+4)
if 1016<uint32(b1-8){N=ax
goto l
}
if b1&3!=0{N=ax
goto l
}
bA= *_i64(a,uint32(f)+16)
if bA< -1{N=ax
goto l
}
if bA==0{N=ax
goto l
}
b2= *_i32(a,uint32(f)+8)
if uint32(b2)<16{goto cj
}
c8=0
ck:if bA== -1{N=c8
goto l
}
if 15<uint32(b2){N=c8
goto l
}
jk=Fn37648(m,b2)
a=m.M
hy=base.I64_extend_i32_u(jk)+(bA+base.I64_extend_i32_u(b1))
if uint64(hy)<=9223372036854775804{goto cl
}
hz=0
cm:N=hz
l:if N!=0{goto a7
}
n=9
goto c
cn:dZ=ac+1
if uint32(dZ)<uint32(d){goto co
}
d0=dZ
cp:d1=0
S=d1
b0=d1
hx=0
cq:d2=int32(*_u8(a,uint32(S+(c+ac))))
bz=base.I64_extend_i32_u(d2&127)<<(uint(base.I64_extend_i32_u(b0))%64)+hx
d3=base.I32_extend8_s(d2)
if 0<=d3{goto cr
}
if S+dY==8{goto cs
}
d6=S+1
if uint32(ac+d6)<uint32(d){S=d6
b0=b0+7
hx=bz
goto cq
}
*_i32(a,uint32(a7))=d0
*_i64(a,uint32(aE))=bz
*_i32(a,uint32(aF))=S+1
if aF==bZ+12{goto ct
}
d7=0
cu:ad=d7
goto w
ci:aF=bZ+12
goto cn
co:d0=d
goto cp
cs:d8=9
*_i32(a,uint32(aF))=d8
*_i32(a,uint32(a7))=ac-dY+9
*_i64(a,uint32(aE))=bz
ad=d8
goto w
cr: *_i64(a,uint32(aE))=bz
d4=1
d5=S+d4
*_i32(a,uint32(aF))=d5
*_i32(a,uint32(a7))=S+ac+d4
if d3!=0{goto cv
}
if!(uint32(d5)<=1){ad=9
goto w
}
cv:ad=base.B2i32(aF!=bZ+12)
goto w
ct:d7=9
goto cu
cj:c8= -1
goto ck
cl:hz=hy
goto cm
a8:d9=0
a8=P+12
jm=m.G0
b3=jm-16
*_i64(a,uint32(aG))=0
ae= *_i32(a,uint32(a8))
if uint32(ae)<uint32(d){goto cw
}
af=9
x:if af==0{goto a9
}
n=af
goto c
cx:ea=ae+1
if uint32(ea)<uint32(d){goto cy
}
eb=ea
cz:ec=0
T=ec
b4=ec
hA=0
cA:ed=int32(*_u8(a,uint32(T+(c+ae))))
bB=base.I64_extend_i32_u(ed&127)<<(uint(base.I64_extend_i32_u(b4))%64)+hA
ee=base.I32_extend8_s(ed)
if 0<=ee{goto cB
}
if T+d9==8{goto cC
}
eh=T+1
if uint32(ae+eh)<uint32(d){T=eh
b4=b4+7
hA=bB
goto cA
}
*_i32(a,uint32(a8))=eb
*_i64(a,uint32(aG))=bB
*_i32(a,uint32(aH))=T+1
if aH==b3+12{goto cD
}
ei=0
cE:af=ei
goto x
cw:aH=b3+12
goto cx
cy:eb=d
goto cz
cC:ej=9
*_i32(a,uint32(aH))=ej
*_i32(a,uint32(a8))=ae-d9+9
*_i64(a,uint32(aG))=bB
af=ej
goto x
cB: *_i64(a,uint32(aG))=bB
ef=1
eg=T+ef
*_i32(a,uint32(aH))=eg
*_i32(a,uint32(a8))=T+ae+ef
if ee!=0{goto cF
}
if!(uint32(eg)<=1){af=9
goto x
}
cF:af=base.B2i32(aH!=b3+12)
goto x
cD:ei=9
goto cE
cG:el=ag+1
if uint32(el)<uint32(d){goto cH
}
em=el
cI:en=0
U=en
b8=en
hB=0
cJ:eo=int32(*_u8(a,uint32(U+(c+ag))))
bC=base.I64_extend_i32_u(eo&127)<<(uint(base.I64_extend_i32_u(b8))%64)+hB
ep=base.I32_extend8_s(eo)
if 0<=ep{goto cK
}
if U+b6==8{goto cL
}
es=U+1
if uint32(ag+es)<uint32(d){U=es
b8=b8+7
hB=bC
goto cJ
}
*_i32(a,uint32(u))=em
*_i64(a,uint32(H))=bC
*_i32(a,uint32(aJ))=U+1
if aJ==b7+12{goto cM
}
et=0
cN:ah=et
goto t
bb:aJ=b7+12
goto cG
cH:em=d
goto cI
cL:eu=9
*_i32(a,uint32(aJ))=eu
*_i32(a,uint32(u))=ag-b6+9
*_i64(a,uint32(H))=bC
ah=eu
goto t
cK: *_i64(a,uint32(H))=bC
eq=1
er=U+eq
*_i32(a,uint32(aJ))=er
*_i32(a,uint32(u))=U+ag+eq
if ep!=0{goto cO
}
if!(uint32(er)<=1){ah=9
goto t
}
cO:ah=base.B2i32(aJ!=b7+12)
goto t
cM:et=9
goto cN
cP:ew=ai+1
if uint32(ew)<uint32(d){goto cQ
}
ex=ew
cR:ey=0
V=ey
ca=ey
hC=0
cS:ez=int32(*_u8(a,uint32(V+(c+ai))))
bD=base.I64_extend_i32_u(ez&127)<<(uint(base.I64_extend_i32_u(ca))%64)+hC
eA=base.I32_extend8_s(ez)
if 0<=eA{goto cT
}
if V+ev==8{goto cU
}
eD=V+1
if uint32(ai+eD)<uint32(d){V=eD
ca=ca+7
hC=bD
goto cS
}
*_i32(a,uint32(u))=ex
*_i64(a,uint32(a9))=bD
*_i32(a,uint32(aK))=V+1
if aK==b9+12{goto cV
}
eE=0
cW:aj=eE
goto v
bc:aK=b9+12
goto cP
cQ:ex=d
goto cR
cU:eF=9
*_i32(a,uint32(aK))=eF
*_i32(a,uint32(u))=ai-ev+9
*_i64(a,uint32(a9))=bD
aj=eF
goto v
cT: *_i64(a,uint32(a9))=bD
eB=1
eC=V+eB
*_i32(a,uint32(aK))=eC
*_i32(a,uint32(u))=V+ai+eB
if eA!=0{goto cX
}
if!(uint32(eC)<=1){aj=9
goto v
}
cX:aj=base.B2i32(aK!=b9+12)
goto v
cV:eE=9
goto cW
bd:eJ=cb
goto be
bf:hG=hE-4611686018427387905
if 1<uint64(hG){cc=cb
goto J
}
if base.I32_wrap_i64(hG)-1!=0{r=26781488
goto d
}
r=26781512
goto d
bo:r=26781536
goto d
bg:r=26781560
goto d
bh:r=26781584
goto d
bi:r=26781608
goto d
bj:r=26781632
goto d
bk:r=26781656
goto d
bm:r=26781680
goto d
bl:r=26781704
goto d
bn:r=26781728
goto d
h:return 0
br:eO=ba
goto bs
bu:eP=bb+1
if eP!=eO{bb=eP
goto bt
}
n=eN
goto c
bw:hJ=da-4611686018427387905
if 1<uint64(hJ){I=al
goto j
}
if base.I32_wrap_i64(hJ)-1!=0{o=26772208
goto e
}
o=26772224
goto e
bF:o=26772240
goto e
bx:o=26772256
goto e
by:o=26772272
goto e
bz:o=26772288
goto e
bA:o=26772304
goto e
bB:o=26772320
goto e
bD:o=26772336
goto e
bC:o=26772352
goto e
bE:o=26772368
goto e
K:p=0
goto f
bQ:p=26781536
goto f
bI:p=26781560
goto f
bJ:p=26781584
goto f
bK:p=26781608
goto f
bL:p=26781632
goto f
bM:p=26781656
goto f
bO:p=26781680
goto f
bN:p=26781704
goto f
bP:p=26781728
goto f
bH:hM=db-4611686018427387905
if 1<uint64(hM){goto K
}
if base.I32_wrap_i64(hM)-1!=0{eW=26781488
goto bR
}
p=26781512
goto f
bS:jE= *_i32(a,uint32(bc-8))
hN=m.T0[eX].(func(*base.Module,int32)int64)(m,jE)
a=m.M
jF=m.ExcPending
if jF!=0{goto h
}
if hN== -1{ay=c9
goto A
}
dd=hN+dc
goto bT
bV:eZ=Fn37690(m,l0+8,l1,f)
a=m.M
jH=m.ExcPending
if jH!=0{goto h
}
Fn37595(m,j,l1)
a=m.M
jI=m.ExcPending
if jI!=0{goto h
}
*_i32(a,uint32(l0)+88)=0
if eZ!=0{e=eZ
goto a
}
*_i32(a,uint32(l0))=3
O=2
goto p
bU:eY=8
goto bW
aN:de= -1
goto aO
aP:hQ=hP
goto aQ
aR:hR=q
e2=e1
cY:e3=e2+1
hS=int64(uint64(hR)>>7)
if hS!=0{hR=hS
e2=e3
goto cY
}
e4=e3
goto aS
aT:hT=aW
e6=e5
cZ:e7=e6+1
hU=int64(uint64(hT)>>7)
if hU!=0{hT=hU
e6=e7
goto cZ
}
e8=e7
goto aU
aV:hX=hW
fa=e9
c0:fb=fa+1
hY=int64(uint64(hX)>>7)
if hY!=0{hX=hY
fa=fb
goto c0
}
fc=fb
goto aW
aJ:fk=4
*_i32(a,uint32(l0))=fk
O=fk
goto p
aI:jR= *_i32(a,uint32(l0)+60)
fh=jR
goto aK
aL:am=fi
goto aM
aA:e=0
goto a
aB:i=10
goto b
B:gF= *_i32(a,uint32(l3))
if gF==W{i=bo
goto b
}
h=l2+W
y=gF-W
kF= *_i32(a,uint32(b)+308)
bp=kF^ -1
if 9<=uint32(y){goto c1
}
bt=h
au=y
aT=bp
c2:if au==0{c0=aT
goto P
}
if au&1!=0{goto c3
}
g0=bt
cY=aT
g1=au
c4:if au==1{c0=cY
goto P
}
bu=g0
cZ=cY
g2=g1
c5:k7=int32(*_u8(a,uint32(bu+1)))
k8=int32(*_u8(a,uint32(bu)))
g3=255
bv=2
k9= *_i32(a,uint32((k8^cZ&g3)<<(uint(bv)%32))+uint32(_consts[176]))
g4=8
g5=k9^int32(uint32(cZ)>>(uint(g4)%32))
la= *_i32(a,uint32((k7^g5&g3)<<(uint(bv)%32))+uint32(_consts[176]))
g6=la^int32(uint32(g5)>>(uint(g4)%32))
g7=g2-bv
if g7!=0{bu=bu+bv
cZ=g6
g2=g7
goto c5
}
c0=g6
P: *_i32(a,uint32(b)+308)=c0^ -1
i=bo
goto b
c6:bo=0
goto B
Q:gE= *_i32(a,uint32(l3))
if uint32(gE)<uint32(l4){cn=gD
co=gE
goto aC
}
goto c6
y: *_i32(a,uint32(b))=aS
gD=aS
goto Q
c7: *_i32(a,uint32(v))=0
if h3==0{goto c8
}
gC=2
c9:aS=gC
goto y
z:cO= *_i32(a,uint32(l3))
if l4==cO{goto da
}
kB= *_i32(a,uint32(b)+304)
*_i32(a,uint32(l3))=cO+1
kC=int32(*_u8(a,uint32(l2+cO)))
kD= *_i32(a,uint32(b)+308)
if kC!=int32(uint32(kD)>>(uint(kB<<3)%32))&255{goto db
}
gA=1
kE= *_i32(a,uint32(v))
gB=kE+gA
*_i32(a,uint32(v))=gB
if uint32(gB)<4{goto z
}
i=gA
goto b
R:if cw!=0{goto dc
}
bg=9
lS= *_i64(a,uint32(b)+8)
lT= *_i64(a,uint32(b)+144)
if lS!=lT{i=bg
goto b
}
lU= *_i64(a,uint32(b)+16)
lV= *_i64(a,uint32(b)+152)
if lU!=lV{i=bg
goto b
}
lW= *_i64(a,uint32(b)+32)
lX= *_i64(a,uint32(b)+168)
if lW!=lX{i=bg
goto b
}
f0=b+40
f1=10
Fn37651(m,f0,f1)
a=m.M
Fn37651(m,cm,f1)
a=m.M
f2=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
cx=0
if f2==cx{cB=cx
goto S
}
cy=f0
cz=cm
f3=f2
dd:f4=int32(*_u8(a,uint32(cy)))
f5=int32(*_u8(a,uint32(cz)))
if f4==f5{goto de
}
cB=f4-f5
S:if cB!=0{i=bg
goto b
}
g=l2+W
j4= *_i32(a,uint32(l3))
w=j4-W
j5= *_i32(a,uint32(b)+308)
bh=j5^ -1
if 9<=uint32(w){goto df
}
bl=g
as=w
aR=bh
dg:if as==0{cN=aR
goto T
}
if as&1!=0{goto dh
}
gs=bl
cL=aR
gt=as
di:if as==1{cN=cL
goto T
}
bm=gs
cM=cL
gu=gt
dj:kx=int32(*_u8(a,uint32(bm+1)))
ky=int32(*_u8(a,uint32(bm)))
gv=255
bn=2
kz= *_i32(a,uint32((ky^cM&gv)<<(uint(bn)%32))+uint32(_consts[176]))
gw=8
gx=kz^int32(uint32(cM)>>(uint(gw)%32))
kA= *_i32(a,uint32((kx^gx&gv)<<(uint(bn)%32))+uint32(_consts[176]))
gy=kA^int32(uint32(gx)>>(uint(gw)%32))
gz=gu-bn
if gz!=0{bm=bm+bn
cM=gy
gu=gz
goto dj
}
cN=gy
T: *_i32(a,uint32(b))=6
*_i32(a,uint32(b)+308)=cN^ -1
goto z
aG:j2= *_i32(a,uint32(b)+168)
ic= *_i64(a,uint32(b)+160)
fT=0
if 0<=ic{goto dk
}
fW=fT
dl: *_i32(a,uint32(b))=5
fX=(j2+fW^ -1)&3
*_i32(a,uint32(b)+304)=fX
cw=fX
goto R
aF:if cn==2{goto dm
}
X=b+296
dn:fy=0
j0=m.G0
cs=j0-16
if v==fy{goto do
}
bf= *_i32(a,uint32(v))
if bf==0{goto dp
}
if 8<uint32(bf){goto dq
}
lG= *_i64(a,uint32(X))
dg=lG
dr:if int64(uint64(dg)>>(uint(base.I64_extend_i32_u(bf*7))%64))!=0{goto ds
}
fA= *_i32(a,uint32(l3))
if uint32(fA)<uint32(l4){ap=v
aP=bf
h5=dg
aq=fA
goto U
}
L=10
r:if L!=1{bo=L
goto B
}
*_i32(a,uint32(b)+304)=0
aX= *_i64(a,uint32(b)+288)
j1= *_i32(a,uint32(b))
if j1==2{goto dt
}
bH= *_i64(a,uint32(b)+296)
lH= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+152)=bH+lH
lI= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+144)=lI+(aX+3)&-4
fK=0
if 0<=aX{goto du
}
fN=fK
dv:fO=0
if 0<=bH{goto dw
}
fR=fO
dx:lJ= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+160)=lJ+1
lK= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+168)=lK+base.I64_extend_i32_u(fN+fR)
*_i64(a,uint32(aM)+8)=bH
*_i64(a,uint32(aM))=aX
Fn37650(m,cm,10,aM,16)
a=m.M
cv=9
lL= *_i64(a,uint32(b)+8)
lM= *_i64(a,uint32(b)+144)
if uint64(lL)<uint64(lM){i=cv
goto b
}
lN= *_i64(a,uint32(b)+16)
lO= *_i64(a,uint32(b)+152)
if uint64(lN)<uint64(lO){i=cv
goto b
}
lP= *_i64(a,uint32(b)+32)
lQ= *_i64(a,uint32(b)+168)
if uint64(lP)<uint64(lQ){i=cv
goto b
}
lR= *_i64(a,uint32(Q))
ib=lR-1
*_i64(a,uint32(Q))=ib
if ib==0{goto dy
}
fS=2
dz:aS=fS
goto y
aE:fm=0
jZ=m.G0
cp=jZ-16
if v==fm{goto dA
}
be= *_i32(a,uint32(v))
if be==0{goto dB
}
if 8<uint32(be){goto dC
}
lE= *_i64(a,uint32(Q))
df=lE
dD:if int64(uint64(df)>>(uint(base.I64_extend_i32_u(be*7))%64))!=0{goto dE
}
fo= *_i32(a,uint32(l3))
if uint32(fo)<uint32(l4){an=v
aN=be
h1=df
ao=fo
goto V
}
K=10
s:if K!=1{bo=K
goto B
}
h3= *_i64(a,uint32(b)+280)
lF= *_i64(a,uint32(b)+24)
if h3==lF{goto c7
}
i=9
goto b
aD:fl=1
*_i32(a,uint32(l3))=co+fl
jY=int32(*_u8(a,uint32(l2+co)))
if jY==0{aS=fl
goto y
}
i=9
goto b
aH:jX= *_i32(a,uint32(v))
cw=jX
goto R
V:fp=ao+1
if uint32(fp)<uint32(l4){goto dF
}
fq=fp
dG:aO=0
cq=aN*7
h2=h1
dH:fr=aO+aN
fs=int32(*_u8(a,uint32(aO+(l2+ao))))
bF=base.I64_extend_i32_u(fs&127)<<(uint(base.I64_extend_i32_u(cq))%64)+h2
ft=base.I32_extend8_s(fs)
if 0<=ft{goto dI
}
if fr==8{goto dJ
}
cr=aO+1
if uint32(ao+cr)<uint32(l4){aO=cr
cq=cq+7
h2=bF
goto dH
}
*_i32(a,uint32(l3))=fq
*_i64(a,uint32(Q))=bF
*_i32(a,uint32(an))=cr+aN
if an==cp+12{goto dK
}
fw=0
dL:K=fw
goto s
dM:an=cp+12
aN=fm
h1=0
ao=fn
goto V
dA: *_i64(a,uint32(Q))=0
fn= *_i32(a,uint32(l3))
if uint32(fn)<uint32(l4){goto dM
}
K=9
goto s
dB:h0=0
*_i64(a,uint32(Q))=h0
df=h0
goto dD
dC:K=11
goto s
dE:K=11
goto s
dF:fq=l4
goto dG
dJ:fx=9
*_i32(a,uint32(an))=fx
*_i32(a,uint32(l3))=ao-aN+9
*_i64(a,uint32(Q))=bF
K=fx
goto s
dI: *_i64(a,uint32(Q))=bF
fu=1
fv=fr+fu
*_i32(a,uint32(an))=fv
*_i32(a,uint32(l3))=aO+ao+fu
if ft!=0{goto dN
}
if!(uint32(fv)<=1){K=9
goto s
}
dN:K=base.B2i32(an!=cp+12)
goto s
dK:fw=9
goto dL
dm:X=b+288
goto dn
U:fB=aq+1
if uint32(fB)<uint32(l4){goto dO
}
fC=fB
dP:aQ=0
ct=aP*7
h6=h5
dQ:fD=aQ+aP
fE=int32(*_u8(a,uint32(aQ+(l2+aq))))
bG=base.I64_extend_i32_u(fE&127)<<(uint(base.I64_extend_i32_u(ct))%64)+h6
fF=base.I32_extend8_s(fE)
if 0<=fF{goto dR
}
if fD==8{goto dS
}
cu=aQ+1
if uint32(aq+cu)<uint32(l4){aQ=cu
ct=ct+7
h6=bG
goto dQ
}
*_i32(a,uint32(l3))=fC
*_i64(a,uint32(X))=bG
*_i32(a,uint32(ap))=cu+aP
if ap==cs+12{goto dT
}
fI=0
dU:L=fI
goto r
dV:ap=cs+12
aP=fy
h5=0
aq=fz
goto U
do: *_i64(a,uint32(X))=0
fz= *_i32(a,uint32(l3))
if uint32(fz)<uint32(l4){goto dV
}
L=9
goto r
dp:h4=0
*_i64(a,uint32(X))=h4
dg=h4
goto dr
dq:L=11
goto r
ds:L=11
goto r
dO:fC=l4
goto dP
dS:fJ=9
*_i32(a,uint32(ap))=fJ
*_i32(a,uint32(l3))=aq-aP+9
*_i64(a,uint32(X))=bG
L=fJ
goto r
dR: *_i64(a,uint32(X))=bG
fG=1
fH=fD+fG
*_i32(a,uint32(ap))=fH
*_i32(a,uint32(l3))=aQ+aq+fG
if fF!=0{goto dW
}
if!(uint32(fH)<=1){L=9
goto r
}
dW:L=base.B2i32(ap!=cs+12)
goto r
dT:fI=9
goto dU
dt:if 9223372036854775816<=uint64(aX-9223372036854775805){aS=3
goto y
}
i=9
goto b
du:h7=aX
fL=fK
dX:fM=fL+1
h8=int64(uint64(h7)>>7)
if h8!=0{h7=h8
fL=fM
goto dX
}
fN=fM
goto dv
dw:h9=bH
fP=fO
dY:fQ=fP+1
ia=int64(uint64(h9)>>7)
if ia!=0{h9=ia
fP=fQ
goto dY
}
fR=fQ
goto dx
dy:fS=4
goto dz
dk:id=ic
fU=fT
dZ:fV=fU+1
ie=int64(uint64(id)>>7)
if ie!=0{id=ie
fU=fV
goto dZ
}
fW=fV
goto dl
dc:fY=1
*_i32(a,uint32(v))=cw-fY
fZ= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=fZ+fY
j3=int32(*_u8(a,uint32(l2+fZ)))
if j3==0{gD=5
goto Q
}
i=9
goto b
de:cA=1
f6=f3-cA
if f6!=0{cy=cy+cA
cz=cz+cA
f3=f6
goto dd
}
cB=cx
goto S
df:if g&7==0{goto d0
}
j6=int32(*_u8(a,uint32(g)))
j7= *_i32(a,uint32((j6^bh&255)<<2)+uint32(_consts[176]))
cC=j7^int32(uint32(bh)>>8)
f7=g+1
if f7&7==0{goto d1
}
j8=int32(*_u8(a,uint32(g)+1))
f8=2
j9= *_i32(a,uint32((j8^cC&255)<<(uint(f8)%32))+uint32(_consts[176]))
cD=j9^int32(uint32(cC)>>8)
f9=g+f8
if f9&7==0{goto d2
}
ka=int32(*_u8(a,uint32(g)+2))
kb= *_i32(a,uint32((ka^cD&255)<<2)+uint32(_consts[176]))
cE=kb^int32(uint32(cD)>>8)
ga=g+3
if ga&7==0{goto d3
}
kc=int32(*_u8(a,uint32(g)+3))
kd= *_i32(a,uint32((kc^cE&255)<<2)+uint32(_consts[176]))
cF=kd^int32(uint32(cE)>>8)
gb=g+4
if gb&7==0{goto d4
}
ke=int32(*_u8(a,uint32(g)+4))
kf= *_i32(a,uint32((ke^cF&255)<<2)+uint32(_consts[176]))
cG=kf^int32(uint32(cF)>>8)
gc=g+5
if gc&7==0{goto d5
}
kg=int32(*_u8(a,uint32(g)+5))
kh= *_i32(a,uint32((kg^cG&255)<<2)+uint32(_consts[176]))
cH=kh^int32(uint32(cG)>>8)
gd=g+6
if gd&7==0{goto d6
}
ki=int32(*_u8(a,uint32(g)+6))
kj= *_i32(a,uint32((ki^cH&255)<<2)+uint32(_consts[176]))
cI=kj^int32(uint32(cH)>>8)
ge=7
gf=g+ge
if gf&ge==0{goto d7
}
kk=int32(*_u8(a,uint32(g)+7))
kl= *_i32(a,uint32((kk^cI&255)<<2)+uint32(_consts[176]))
cJ=8
C=w-cJ
D=kl^int32(uint32(cI)>>(uint(cJ)%32))
x=g+cJ
m:gg=C& -8
if gg!=0{goto d8
}
gp=D
gq=x
d9:bl=gq
as=C&7
aR=gp
goto dg
d0:C=w
D=bh
x=g
goto m
d1:C=w-1
D=cC
x=f7
goto m
d2:C=w-2
D=cD
x=f9
goto m
d3:C=w-3
D=cE
x=ga
goto m
d4:C=w-4
D=cF
x=gb
goto m
d5:C=w-5
D=cG
x=gc
goto m
d6:C=w-6
D=cH
x=gd
goto m
d7:C=w-7
D=cI
x=gf
goto m
d8:gh=D
bi=x
ea:km= *_i32(a,uint32(bi))
bj=km^gh
gi=6
ar=1020
kn= *_i32(a,uint32(int32(uint32(bj)>>(uint(gi)%32))&ar)+uint32(_consts[180]))
gj=255
gk=2
ko= *_i32(a,uint32(bj&gj<<(uint(gk)%32))+uint32(_consts[181]))
gl=14
kp= *_i32(a,uint32(int32(uint32(bj)>>(uint(gl)%32))&ar)+uint32(_consts[182]))
gm=22
kq= *_i32(a,uint32(int32(uint32(bj)>>(uint(gm)%32))&ar)+uint32(_consts[183]))
bk= *_i32(a,uint32(bi+4))
kr= *_i32(a,uint32(bk&gj<<(uint(gk)%32))+uint32(_consts[184]))
ks= *_i32(a,uint32(int32(uint32(bk)>>(uint(gi)%32))&ar)+uint32(_consts[185]))
kt= *_i32(a,uint32(int32(uint32(bk)>>(uint(gl)%32))&ar)+uint32(_consts[186]))
ku= *_i32(a,uint32(int32(uint32(bk)>>(uint(gm)%32))&ar)+uint32(_consts[176]))
gn=kn^ko^kp^kq^kr^ks^kt^ku
cK=bi+8
if uint32(cK)<uint32(gg+x){gh=gn
bi=cK
goto ea
}
gp=gn
gq=cK
goto d9
dh:kv=int32(*_u8(a,uint32(bl)))
kw= *_i32(a,uint32((kv^aR&255)<<2)+uint32(_consts[176]))
gr=1
gs=bl+gr
cL=kw^int32(uint32(aR)>>8)
gt=as-gr
goto di
da:i=0
goto b
db:i=9
goto b
c8:gC=4
goto c9
c1:if h&7==0{goto eb
}
kG=int32(*_u8(a,uint32(h)))
kH= *_i32(a,uint32((kG^bp&255)<<2)+uint32(_consts[176]))
cP=kH^int32(uint32(bp)>>8)
gG=h+1
if gG&7==0{goto ec
}
kI=int32(*_u8(a,uint32(h)+1))
gH=2
kJ= *_i32(a,uint32((kI^cP&255)<<(uint(gH)%32))+uint32(_consts[176]))
cQ=kJ^int32(uint32(cP)>>8)
gI=h+gH
if gI&7==0{goto ed
}
kK=int32(*_u8(a,uint32(h)+2))
kL= *_i32(a,uint32((kK^cQ&255)<<2)+uint32(_consts[176]))
cR=kL^int32(uint32(cQ)>>8)
gJ=h+3
if gJ&7==0{goto ee
}
kM=int32(*_u8(a,uint32(h)+3))
kN= *_i32(a,uint32((kM^cR&255)<<2)+uint32(_consts[176]))
cS=kN^int32(uint32(cR)>>8)
gK=h+4
if gK&7==0{goto ef
}
kO=int32(*_u8(a,uint32(h)+4))
kP= *_i32(a,uint32((kO^cS&255)<<2)+uint32(_consts[176]))
cT=kP^int32(uint32(cS)>>8)
gL=h+5
if gL&7==0{goto eg
}
kQ=int32(*_u8(a,uint32(h)+5))
kR= *_i32(a,uint32((kQ^cT&255)<<2)+uint32(_consts[176]))
cU=kR^int32(uint32(cT)>>8)
gM=h+6
if gM&7==0{goto eh
}
kS=int32(*_u8(a,uint32(h)+6))
kT= *_i32(a,uint32((kS^cU&255)<<2)+uint32(_consts[176]))
cV=kT^int32(uint32(cU)>>8)
gN=7
gO=h+gN
if gO&gN==0{goto ei
}
kU=int32(*_u8(a,uint32(h)+7))
kV= *_i32(a,uint32((kU^cV&255)<<2)+uint32(_consts[176]))
cW=8
E=y-cW
F=kV^int32(uint32(cV)>>(uint(cW)%32))
z=h+cW
n:gP=E& -8
if gP!=0{goto ej
}
gX=F
gY=z
ek:bt=gY
au=E&7
aT=gX
goto c2
eb:E=y
F=bp
z=h
goto n
ec:E=y-1
F=cP
z=gG
goto n
ed:E=y-2
F=cQ
z=gI
goto n
ee:E=y-3
F=cR
z=gJ
goto n
ef:E=y-4
F=cS
z=gK
goto n
eg:E=y-5
F=cT
z=gL
goto n
eh:E=y-6
F=cU
z=gM
goto n
ei:E=y-7
F=cV
z=gO
goto n
ej:gQ=F
bq=z
el:kW= *_i32(a,uint32(bq))
br=kW^gQ
gR=6
at=1020
kX= *_i32(a,uint32(int32(uint32(br)>>(uint(gR)%32))&at)+uint32(_consts[180]))
gS=255
gT=2
kY= *_i32(a,uint32(br&gS<<(uint(gT)%32))+uint32(_consts[181]))
gU=14
kZ= *_i32(a,uint32(int32(uint32(br)>>(uint(gU)%32))&at)+uint32(_consts[182]))
gV=22
k0= *_i32(a,uint32(int32(uint32(br)>>(uint(gV)%32))&at)+uint32(_consts[183]))
bs= *_i32(a,uint32(bq+4))
k1= *_i32(a,uint32(bs&gS<<(uint(gT)%32))+uint32(_consts[184]))
k2= *_i32(a,uint32(int32(uint32(bs)>>(uint(gR)%32))&at)+uint32(_consts[185]))
k3= *_i32(a,uint32(int32(uint32(bs)>>(uint(gU)%32))&at)+uint32(_consts[186]))
k4= *_i32(a,uint32(int32(uint32(bs)>>(uint(gV)%32))&at)+uint32(_consts[176]))
gW=kX^kY^kZ^k0^k1^k2^k3^k4
cX=bq+8
if uint32(cX)<uint32(gP+z){gQ=gW
bq=cX
goto el
}
gX=gW
gY=cX
goto ek
c3:k5=int32(*_u8(a,uint32(bt)))
k6= *_i32(a,uint32((k5^aT&255)<<2)+uint32(_consts[176]))
gZ=1
g0=bt+gZ
cY=k6^int32(uint32(aT)>>8)
g1=au-gZ
goto c4
aq:av=g9
goto ar
as:e=0
goto a
au:if aU==7{goto em
}
hj=aU
en:e=hj
goto a
em:hj=9
goto en
av:ih=ig
hm=hl
eo:hn=hm+1
ii=int64(uint64(ih)>>7)
if ii!=0{ih=ii
hm=hn
goto eo
}
ho=hn
goto aw
ax:e=9
goto a
az:e=1
goto a
ep:ls= *_i32(a,uint32(k))
if ls!=0{goto eq
}
lt= *_i32(a,uint32(l0)+304)
hw=Fn37678(m,lt,l1)
a=m.M
lu=m.ExcPending
if lu!=0{goto h
}
*_i32(a,uint32(l0)+304)=hw
if hw!=0{goto er
}
goto ap
ak:by=ht
es:lp=int32(*_u8(a,uint32(l2+by)))
if lp!=0{goto ep
}
hu=1
c6=by+hu
*_i32(a,uint32(l3))=c6
lq= *_i32(a,uint32(k))
*_i32(a,uint32(k))=(lq+hu)&3
if l4!=c6{by=c6
goto es
}
goto al
am:e=0
goto a
an:hv=9
goto ao
eq: *_i32(a,uint32(l3))=by+1
e=9
goto a
er:c7=0
*_i32(a,uint32(l0)+336)=c7
*_i32(a,uint32(l0))=c7
O=c7
goto p
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
