//go:build !arm64 && !amd64

package p116
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p115"
"unsafe"
)
func Fn836(m*base.Module,l0 int32,l1 int32){a:=m.M
var aP,aQ,aR,aS,aT,aU,P,aV,Q,aW,aX,R,aY,S int64
var dz,dA,dB,b,T,dC,dD,dE,U,aZ,a0,dF,dG,a1,dH,V int32
var a2,dI,a3,dJ,dK,dL,dM,n,a4,D,a5,a6,dN,u,a7,dO int32
var dP,a8,a9,dQ,ba,bb,dR,dS,dT,bc,g,dU,dV,bd,E,be int32
var bf,dW,v,bg,dX,dY,bh,bi,dZ,bj,bk,d0,d1,d2,bl,h int32
var d3,d4,bm,F,bn,bo,d5,w,bp,d6,d7,bq,br,d8,bs,bt int32
var d9,ea,eb,bu,i,ec,ed,bv,G,bw,bx,ee,x,by,ef,eg int32
var bz,bA,eh,bB,bC,ei,ej,ek,bD,j,el,em,en,eo,ep,eq int32
var er,W,k,es,et,l,eu,ev,bE,ew,f,ex,ey,c,ez,H int32
var X,eA,bF,o,p,eB,Y,Z,bG,bH,bI,aa,bJ,bK,bL,bM int32
var bN,ab,e,eC,bO,eD,bP,eE,bQ,eF,bR,eG,bS,eH,bT,eI int32
var bU,eJ,bV,eK,bW,eL,bX,eM,bY,eN,bZ,eO,b0,eP,b1,eQ int32
var b2,eR,ac,b3,b4,b5,I,J,b6,ad,q,b7,b8,b9,ca,d int32
var cb,cc,cd,eS,ce,eT,cf,eU,cg,eV,ch,eW,ci,eX,cj,eY int32
var ck,eZ,cl,e0,cm,e1,cn,e2,co,e3,cp,e4,cq,e5,cr,e6 int32
var cs,ct,e7,K,ae,cu,cv,L,af,y,ag,ah,cw,cx,cy,ai int32
var cz,cA,cB,aj,cC,cD,e8,ak,cE,cF,cG,cH,al,am,cI,r int32
var cJ,cK,e9,cL,fa,cM,fb,cN,fc,an,cO,cP,cQ,z,ao,cR int32
var fd,cS,cT,ap,cU,cV,cW,aq,cX,cY,fe,ar,cZ,c0,c1,c2 int32
var as,at,c3,s,c4,c5,ff,c6,fg,c7,fh,c8,fi,au,c9,da int32
var db,av,aw,dc,fj,fk,dd,de,df,ax,dg,fl,dh,fm,ay,di int32
var fn,N,fo,O,az,aA,fp,fq,aB,A,dj,aC,aD,aE,aF,dk int32
var aG,B,aH,fr,aI,dl,fs,aJ,dm,dn,t,do,dp,C,dq,aK int32
var ft,aL,dr,fu,ds,fv,aM,dt,fw,du,dv,dw,dx,aN,aO,fx int32
var dy,fy,fz int32
_=eq
aP=0
dz=m.G0
dA=m.G4
if dz-dA<65536{goto y
}
dB=m.G0
b=dB-112
m.G0=b
T=0
*_i32(a,uint32(b)+92)=T
*_i32(a,uint32(b)+88)=T
*_i32(a,uint32(b)+84)=T
dC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+96
*_i32(a,uint32(b)+68)=b+84
dD=Fn11538(m,dC,9327180,b- -64)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if dD!=0{goto b
}
U= *_i32(a,uint32(b)+84)
if U==0{n=23707240
goto j
}
aZ=int32(*_u8(a,uint32(U)+8))
if aZ==8{goto z
}
V=U
a2=aZ
A:if a2&255==7{goto B
}
a3= *_i32(a,uint32(V))
dJ= *_i32(a,uint32(a3)+20)
dK= *_i32(a,uint32(dJ)+56)
dL=m.T0[dK].(func(*base.Module,int32)int32)(m,a3)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
n=dL
j:a4=0
*_u8(a,uint32(b)+111)=uint8(a4)
D=Fn13251(m,n,8798479,5)
a=m.M
if D==a4{goto k
}
a5=int32(*_u8(a,uint32(D)+8))
if a5==12{goto C
}
u=D
a7=a5
D:if a7&255==0{goto k
}
aQ=Fn13638(m,u,b+111)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=int32(*_u8(a,uint32(b)+111))
if dP==1{goto E
}
if 18446744073709551604<uint64(aQ-10){aR=aQ
goto l
}
Fn13880(m,9365105,0)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
b:m.G0=b+112
return
y:base.Wasm_trap_unreachable()
for{}
a:return
z:a0=0
Fn10898(m,a0,8192,9078983,a0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *(*int32)(unsafe.Add(a,_consts[0]))
if dG!=0{goto b
}
a1= *_i32(a,uint32(b)+84)
dH=int32(*_u8(a,uint32(a1)+8))
V=a1
a2=dH
goto A
B:dI= *_i32(a,uint32(V))
n=dI
goto j
l:bd=0
*_u8(a,uint32(b)+111)=uint8(bd)
E=Fn13251(m,n,8402641,6)
a=m.M
if E==bd{goto m
}
be=int32(*_u8(a,uint32(E)+8))
if be==12{goto F
}
v=E
bg=be
G:if bg&255==0{goto m
}
aS=Fn13638(m,v,b+111)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=int32(*_u8(a,uint32(b)+111))
if dY==1{goto H
}
if 18446744073709551606<uint64(aS-10){aT=aS
goto n
}
Fn13880(m,9365161,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto b
k:aR= -1
goto l
C:a6= *_i32(a,uint32(D))
dN=int32(*_u8(a,uint32(a6)+8))
u=a6
a7=dN
goto D
E:a8=int32(*_u8(a,uint32(u)+8))
if a8==10{goto I
}
ba=u
bb=a8
J:switch bb&255-2{case 0:goto K
case 1:goto L
case 2:goto M
case 3:goto N
case 4:goto O
case 5:goto P
case 6:goto Q
case 7:goto R
case 8,9,13,15:goto S
case 10:goto T
case 11:goto U
case 12:goto V
case 14:goto W
case 16:goto X
case 17:goto Y
default:bc=8793884
}
Z:g=bc
c: *_i32(a,uint32(b)+56)=g
*_i32(a,uint32(b)+52)=8798479
*_i32(a,uint32(b)+48)=5
Fn11510(m,2,8753294,b+48)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto b
X:bc=8787396
goto Z
L:g=8879606
goto c
K:g=8905609
goto c
S:base.Wasm_trap_unreachable()
for{}
Y:g=8524527
goto c
W:g=9023364
goto c
V:g=9017202
goto c
P:g=8423666
goto c
U:g=8952703
goto c
T:g=8952984
goto c
R:g=8987399
goto c
O:g=8850815
goto c
N:g=8524692
goto c
M:g=8482294
goto c
Q:dR= *_i32(a,uint32(ba))
dS= *_i32(a,uint32(dR)+16)
dT= *_i32(a,uint32(dS)+4)
g=dT+20
goto c
I:a9= *_i32(a,uint32(u))
dQ=int32(*_u8(a,uint32(a9)+16))
ba=a9+8
bb=dQ
goto J
n:bm=0
*_u8(a,uint32(b)+111)=uint8(bm)
F=Fn13251(m,n,8435963,6)
a=m.M
if F==bm{goto o
}
bn=int32(*_u8(a,uint32(F)+8))
if bn==12{goto aa
}
w=F
bp=bn
ab:if bp&255==0{goto o
}
aU=Fn13638(m,w,b+111)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
d7=int32(*_u8(a,uint32(b)+111))
if d7==1{goto ac
}
if 18446744073709551607<uint64(aU-16){P=aU
goto p
}
Fn13880(m,9387934,0)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto b
m:aT=8
goto n
F:bf= *_i32(a,uint32(E))
dW=int32(*_u8(a,uint32(bf)+8))
v=bf
bg=dW
goto G
H:bh=int32(*_u8(a,uint32(v)+8))
if bh==10{goto ad
}
bj=v
bk=bh
ae:switch bk&255-2{case 0:goto af
case 1:goto ag
case 2:goto ah
case 3:goto ai
case 4:goto aj
case 5:goto ak
case 6:goto al
case 7:goto am
case 8,9,13,15:goto an
case 10:goto ao
case 11:goto ap
case 12:goto aq
case 14:goto ar
case 16:goto as
case 17:goto at
default:bl=8793884
}
au:h=bl
d: *_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+36)=8402641
*_i32(a,uint32(b)+32)=6
Fn11510(m,2,8753294,b+32)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
goto b
as:bl=8787396
goto au
ag:h=8879606
goto d
af:h=8905609
goto d
an:base.Wasm_trap_unreachable()
for{}
at:h=8524527
goto d
ar:h=9023364
goto d
aq:h=9017202
goto d
ak:h=8423666
goto d
ap:h=8952703
goto d
ao:h=8952984
goto d
am:h=8987399
goto d
aj:h=8850815
goto d
ai:h=8524692
goto d
ah:h=8482294
goto d
al:d0= *_i32(a,uint32(bj))
d1= *_i32(a,uint32(d0)+16)
d2= *_i32(a,uint32(d1)+4)
h=d2+20
goto d
ad:bi= *_i32(a,uint32(v))
dZ=int32(*_u8(a,uint32(bi)+16))
bj=bi+8
bk=dZ
goto ae
p:bv=0
*_u8(a,uint32(b)+111)=uint8(bv)
G=Fn13251(m,n,8410212,8)
a=m.M
if G==bv{Q=aP
goto h
}
bw=int32(*_u8(a,uint32(G)+8))
if bw==12{goto av
}
x=G
by=bw
aw:if by&255==0{Q=aP
goto h
}
aV=Fn13638(m,x,b+111)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
eg=int32(*_u8(a,uint32(b)+111))
if eg==1{goto ax
}
if uint64(aV)<5{Q=aV
goto h
}
Fn13880(m,9169899,0)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto b
o:P=15
goto p
aa:bo= *_i32(a,uint32(F))
d5=int32(*_u8(a,uint32(bo)+8))
w=bo
bp=d5
goto ab
ac:bq=int32(*_u8(a,uint32(w)+8))
if bq==10{goto ay
}
bs=w
bt=bq
az:switch bt&255-2{case 0:goto aA
case 1:goto aB
case 2:goto aC
case 3:goto aD
case 4:goto aE
case 5:goto aF
case 6:goto aG
case 7:goto aH
case 8,9,13,15:goto aI
case 10:goto aJ
case 11:goto aK
case 12:goto aL
case 14:goto aM
case 16:goto aN
case 17:goto aO
default:bu=8793884
}
aP:i=bu
e: *_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+20)=8435963
*_i32(a,uint32(b)+16)=6
Fn11510(m,2,8753294,b+16)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto b
aN:bu=8787396
goto aP
aB:i=8879606
goto e
aA:i=8905609
goto e
aI:base.Wasm_trap_unreachable()
for{}
aO:i=8524527
goto e
aM:i=9023364
goto e
aL:i=9017202
goto e
aF:i=8423666
goto e
aK:i=8952703
goto e
aJ:i=8952984
goto e
aH:i=8987399
goto e
aE:i=8850815
goto e
aD:i=8524692
goto e
aC:i=8482294
goto e
aG:d9= *_i32(a,uint32(bs))
ea= *_i32(a,uint32(d9)+16)
eb= *_i32(a,uint32(ea)+4)
i=eb+20
goto e
ay:br= *_i32(a,uint32(w))
d8=int32(*_u8(a,uint32(br)+16))
bs=br+8
bt=d8
goto az
h:aW= *_i64(a,uint32(b)+96)
aX=aW-15
if 16<uint64(aX){goto aQ
}
switch base.I32_wrap_i64(aX)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto q
default:}
aR:en=Fn831(m,n,b+92,b+88)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en==0{goto b
}
ep= *(*int32)(unsafe.Add(a,_consts[1]))
eq=Fn11547(m,l1,ep)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
W= *_i32(a,uint32(l1))
*_i32(a,uint32(W-52))=435
*_i32(a,uint32(W-56))=436
R= *_i64(a,uint32(b)+96)
aY=15
if R<0{goto aS
}
S=P+R-aY
aT: *_i64(a,uint32(b)+96)=S
k=W-88
es=Fn14994(m,k,base.I32_wrap_i64(aR),8,base.I32_wrap_i64(S),base.I32_wrap_i64(aT),base.I32_wrap_i64(Q))
a=m.M
et=m.ExcPending
if et!=0{goto a
}
l= *_i32(a,uint32(b)+92)
if es!=0{goto aU
}
if l==0{goto b
}
f= *_i32(a,uint32(b)+88)
if k==0{goto g
}
ex= *_i32(a,uint32(k)+32)
if ex==0{goto g
}
ey= *_i32(a,uint32(k)+36)
if ey==0{goto g
}
c= *_i32(a,uint32(k)+28)
if c==0{goto g
}
ez= *_i32(a,uint32(c))
if ez!=k{goto g
}
H= *_i32(a,uint32(c)+4)
switch H-57{case 0,12,16,34,46,56:goto r
case 1,2,3,4,5,6,7,8,9,10,11,13,14,15,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,35,36,37,38,39,40,41,42,43,44,45,47,48,49,50,51,52,53,54,55:goto g
default:}
if H==666{goto r
}
if H!=42{goto g
}
r:if l==0{goto g
}
X= *_i32(a,uint32(c)+24)
switch X-1{case 0:goto aV
case 1:goto g
default:}
fl= *_i32(a,uint32(c)+116)
if fl!=0{goto g
}
*_i32(a,uint32(c)+24)=0
dh= *_i32(a,uint32(c)+44)
if uint32(f)<uint32(dh){goto aW
}
if X!=0{O=dh
goto s
}
fm= *_i32(a,uint32(c)+76)
ay=fm<<1-2
di= *_i32(a,uint32(c)+68)
fn=0
*_u16(a,uint32(ay+di))=uint16(fn)
if ay!=0{goto aX
}
aY:N=0
*_i32(a,uint32(c)+108)=N
*_i32(a,uint32(c)+uint32(_consts[2]))=N
*_i32(a,uint32(c)+uint32(_consts[3]))=N
*_i32(a,uint32(c)+92)=N
fo= *_i32(a,uint32(c)+44)
O=fo
s:az=O
aA=l+(f-O)
t:fp= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=az
fq= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aA
Fn14997(m,c)
a=m.M
aB= *_i32(a,uint32(c)+116)
if 3<=uint32(aB){goto aZ
}
aO=aB
a0: *_i32(a,uint32(c)+uint32(_consts[3]))=aO
*_i64(a,uint32(c)+116)=8589934592
*_i32(a,uint32(c)+104)=0
*_i32(a,uint32(c)+96)=2
*_i32(a,uint32(k)+4)=fp
*_i32(a,uint32(k))=fq
*_i32(a,uint32(c)+24)=X
fx= *_i32(a,uint32(c)+108)
dy=fx+aO
*_i32(a,uint32(c)+92)=dy
*_i32(a,uint32(c)+108)=dy
g:Fn11415(m,l)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
goto b
av:bx= *_i32(a,uint32(G))
ee=int32(*_u8(a,uint32(bx)+8))
x=bx
by=ee
goto aw
ax:bz=int32(*_u8(a,uint32(x)+8))
if bz==10{goto a1
}
bB=x
bC=bz
a2:switch bC&255-2{case 0:goto a3
case 1:goto a4
case 2:goto a5
case 3:goto a6
case 4:goto a7
case 5:goto a8
case 6:goto a9
case 7:goto ba
case 8,9,13,15:goto bb
case 10:goto bc
case 11:goto bd
case 12:goto be
case 14:goto bf
case 16:goto bg
case 17:goto bh
default:bD=8793884
}
bi:j=bD
f: *_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+4)=8410212
*_i32(a,uint32(b))=8
Fn11510(m,2,8753294,b)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto b
bg:bD=8787396
goto bi
a4:j=8879606
goto f
a3:j=8905609
goto f
bb:base.Wasm_trap_unreachable()
for{}
bh:j=8524527
goto f
bf:j=9023364
goto f
be:j=9017202
goto f
a8:j=8423666
goto f
bd:j=8952703
goto f
bc:j=8952984
goto f
ba:j=8987399
goto f
a7:j=8850815
goto f
a6:j=8524692
goto f
a5:j=8482294
goto f
a9:ei= *_i32(a,uint32(bB))
ej= *_i32(a,uint32(ei)+16)
ek= *_i32(a,uint32(ej)+4)
j=ek+20
goto f
a1:bA= *_i32(a,uint32(x))
eh=int32(*_u8(a,uint32(bA)+16))
bB=bA+8
bC=eh
goto a2
q:Fn11511(m,1,9292424,0)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
goto b
aQ:if aW== -15{goto aR
}
goto q
aS:S=R-P+aY
goto aT
aU:Fn11415(m,l)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
Fn13803(m,l1)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
bE=0
Fn10898(m,bE,2,8449807,bE)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
aV:if H!=42{goto g
}
eA= *_i32(a,uint32(c)+116)
if eA!=0{goto g
}
bF= *_i32(a,uint32(k)+48)
o=bF&65535
p=int32(uint32(bF)>>16)
if f==1{goto bj
}
if l!=0{goto bk
}
df=1
bl:ax=df
u: *_i32(a,uint32(c)+24)=0
*_i32(a,uint32(k)+48)=ax
dg= *_i32(a,uint32(c)+44)
if uint32(dg)<=uint32(f){O=dg
goto s
}
az=f
aA=l
goto t
bj:eB=int32(*_u8(a,uint32(l)))
Y=o+eB
if 65520<uint32(Y){goto bm
}
Z=Y
bn:bG=Z+p
bH=bG<<16
if 65520<uint32(bG){goto bo
}
bI=bH
bp:ax=bI|Z
goto u
bm:Z=Y-65521
goto bn
bo:bI=bH+983040
goto bp
bk:if 16<=uint32(f){goto bq
}
if f==0{z=o
ao=p
goto v
}
cx=f&3
if cx==0{goto br
}
cy=f
ai=l
cz=o
cA=p
cB=cx
bs:aj=1
cC=ai+aj
cD=cy-aj
e8=int32(*_u8(a,uint32(ai)))
ak=cz+e8
cE=ak+cA
cF=cB-aj
if cF!=0{cy=cD
ai=cC
cz=ak
cA=cE
cB=cF
goto bs
}
cG=cD
cH=cC
al=ak
am=cE
bt:if uint32(f)<4{z=al
ao=am
goto v
}
cI=cG
r=cH
cJ=al
cK=am
bu:e9=int32(*_u8(a,uint32(r)))
cL=cJ+e9
fa=int32(*_u8(a,uint32(r+1)))
cM=cL+fa
fb=int32(*_u8(a,uint32(r+2)))
cN=cM+fb
fc=int32(*_u8(a,uint32(r+3)))
an=cN+fc
cO=an+(cN+(cM+(cK+cL)))
cP=4
cQ=cI-cP
if cQ!=0{cI=cQ
r=r+cP
cJ=an
cK=cO
goto bu
}
z=an
ao=cO
v:cR=65521
fd=base.I32_rem_u_s(ao,cR)
if 65520<uint32(z){goto bv
}
cS=z
bw:ax=fd<<16|cS
goto u
w:df=de<<16|dd
goto bl
i:dc=65521
fj=base.I32_rem_u_s(aw,dc)
fk=base.I32_rem_u_s(av,dc)
dd=fk
de=fj
goto w
x:if uint32(y)<4{av=as
aw=at
goto i
}
c3=c1
s=c2
c4=as
c5=at
bx:ff=int32(*_u8(a,uint32(s)))
c6=c4+ff
fg=int32(*_u8(a,uint32(s+1)))
c7=c6+fg
fh=int32(*_u8(a,uint32(s+2)))
c8=c7+fh
fi=int32(*_u8(a,uint32(s+3)))
au=c8+fi
c9=au+(c8+(c7+(c5+c6)))
da=4
db=c3-da
if db!=0{c3=db
s=s+da
c4=au
c5=c9
goto bx
}
av=au
aw=c9
goto i
by:cT=y
ap=af
cU=ag
cV=ah
cW=cw
bz:aq=1
cX=ap+aq
cY=cT-aq
fe=int32(*_u8(a,uint32(ap)))
ar=cU+fe
cZ=ar+cV
c0=cW-aq
if c0!=0{cT=cY
ap=cX
cU=ar
cV=cZ
cW=c0
goto bz
}
c1=cY
c2=cX
as=ar
at=cZ
goto x
bq:if 5552<=uint32(f){goto bA
}
b7=l
b8=f
b9=o
ca=p
bB:d=b7
cb=b8
cc=b9
cd=ca
bC:eS=int32(*_u8(a,uint32(d)))
ce=cc+eS
eT=int32(*_u8(a,uint32(d+1)))
cf=ce+eT
eU=int32(*_u8(a,uint32(d+2)))
cg=cf+eU
eV=int32(*_u8(a,uint32(d+3)))
ch=cg+eV
eW=int32(*_u8(a,uint32(d+4)))
ci=ch+eW
eX=int32(*_u8(a,uint32(d+5)))
cj=ci+eX
eY=int32(*_u8(a,uint32(d+6)))
ck=cj+eY
eZ=int32(*_u8(a,uint32(d+7)))
cl=ck+eZ
e0=int32(*_u8(a,uint32(d+8)))
cm=cl+e0
e1=int32(*_u8(a,uint32(d+9)))
cn=cm+e1
e2=int32(*_u8(a,uint32(d+10)))
co=cn+e2
e3=int32(*_u8(a,uint32(d+11)))
cp=co+e3
e4=int32(*_u8(a,uint32(d+12)))
cq=cp+e4
e5=int32(*_u8(a,uint32(d+13)))
cr=cq+e5
e6=int32(*_u8(a,uint32(d+14)))
cs=cr+e6
ct=15
e7=int32(*_u8(a,uint32(d+ct)))
K=cs+e7
ae=ce+cd+cf+cg+ch+ci+cj+ck+cl+cm+cn+co+cp+cq+cr+cs+K
cu=16
cv=d+cu
L=cb-cu
if uint32(ct)<uint32(L){d=cv
cb=L
cc=K
cd=ae
goto bC
}
if L==0{av=K
aw=ae
goto i
}
af=cv
y=L
ag=K
ah=ae
bD:cw=y&3
if cw!=0{goto by
}
c1=y
c2=af
as=ag
at=ah
goto x
bA:aa=l
bJ=f
bK=o
bL=p
bE:bM=bK
bN=bL
ab=0
bF:e=aa+ab
eC=int32(*_u8(a,uint32(e)))
bO=bM+eC
eD=int32(*_u8(a,uint32(e+1)))
bP=bO+eD
eE=int32(*_u8(a,uint32(e+2)))
bQ=bP+eE
eF=int32(*_u8(a,uint32(e+3)))
bR=bQ+eF
eG=int32(*_u8(a,uint32(e+4)))
bS=bR+eG
eH=int32(*_u8(a,uint32(e+5)))
bT=bS+eH
eI=int32(*_u8(a,uint32(e+6)))
bU=bT+eI
eJ=int32(*_u8(a,uint32(e+7)))
bV=bU+eJ
eK=int32(*_u8(a,uint32(e+8)))
bW=bV+eK
eL=int32(*_u8(a,uint32(e+9)))
bX=bW+eL
eM=int32(*_u8(a,uint32(e+10)))
bY=bX+eM
eN=int32(*_u8(a,uint32(e+11)))
bZ=bY+eN
eO=int32(*_u8(a,uint32(e+12)))
b0=bZ+eO
eP=int32(*_u8(a,uint32(e+13)))
b1=b0+eP
eQ=int32(*_u8(a,uint32(e+14)))
b2=b1+eQ
eR=int32(*_u8(a,uint32(e+15)))
ac=b2+eR
b3=bO+bN+bP+bQ+bR+bS+bT+bU+bV+bW+bX+bY+bZ+b0+b1+b2+ac
b4=ab+16
if b4!=5552{bM=ac
bN=b3
ab=b4
goto bF
}
b5=65521
I=base.I32_rem_u_s(b3,b5)
J=base.I32_rem_u_s(ac,b5)
b6=5552
ad=aa+b6
q=bJ-b6
if 5551<uint32(q){aa=ad
bJ=q
bK=J
bL=I
goto bE
}
if q==0{dd=J
de=I
goto w
}
if uint32(q)<16{af=ad
y=q
ag=J
ah=I
goto bD
}
b7=ad
b8=q
b9=J
ca=I
goto bB
br:cG=f
cH=l
al=o
am=p
goto bt
bv:cS=z-cR
goto bw
aW:az=f
aA=l
goto t
aX:base.MemoryFill(m,di,int32(0),ay)
goto aY
aZ:A=aB
bG:dj= *_i32(a,uint32(c)+72)
aC= *_i32(a,uint32(c)+52)
aD= *_i32(a,uint32(c)+64)
aE= *_i32(a,uint32(c)+68)
aF= *_i32(a,uint32(c)+84)
dk= *_i32(a,uint32(c)+56)
aG= *_i32(a,uint32(c)+88)
B= *_i32(a,uint32(c)+108)
if A&1!=0{goto bH
}
aJ=B
dm=dj
dn=A-2
bI:if A!=3{goto bJ
}
dw=aJ
bK:dx=2
*_i32(a,uint32(c)+116)=dx
*_i32(a,uint32(c)+108)=dw
Fn14997(m,c)
a=m.M
aN= *_i32(a,uint32(c)+116)
if uint32(dx)<uint32(aN){A=aN
goto bG
}
aO=aN
goto a0
bH:aH=1
fr=int32(*_u8(a,uint32(B+dk+2)))
aI=int32(int64(fr)^int64(dj<<(uint(aG)%32)))&aF
dl=aE+aI<<(uint(aH)%32)
fs=int32(*_u16(a,uint32(dl)))
*_u16(a,uint32(aD+B&aC<<(uint(aH)%32)))=uint16(fs)
*_i32(a,uint32(c)+72)=aI
*_u16(a,uint32(dl))=uint16(B)
aJ=B+aH
dm=aI
dn=A-3
goto bI
bJ:t=aJ
do=dm
dp=dn
bL:C=1
dq=t+dk
aK=2
ft=int32(*_u8(a,uint32(dq+aK)))
aL=int32(int64(ft)^int64(do<<(uint(aG)%32)))&aF
dr=aE+aL<<(uint(C)%32)
fu=int32(*_u16(a,uint32(dr)))
*_u16(a,uint32(aD+t&aC<<(uint(C)%32)))=uint16(fu)
*_i32(a,uint32(c)+72)=aL
*_u16(a,uint32(dr))=uint16(t)
ds=t+C
fv=int32(*_u8(a,uint32(dq+3)))
aM=int32(int64(fv)^int64(aL<<(uint(aG)%32)))&aF
dt=aE+aM<<(uint(C)%32)
fw=int32(*_u16(a,uint32(dt)))
*_u16(a,uint32(aD+aC&ds<<(uint(C)%32)))=uint16(fw)
*_i32(a,uint32(c)+72)=aM
*_u16(a,uint32(dt))=uint16(ds)
du=t+aK
dv=dp-aK
if dv!=0{t=du
do=aM
dp=dv
goto bL
}
dw=du
goto bK
}
func Fn3874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bM,g,X,bN,k,e,c,b,q,Y,Z,aB,aC,aD,aE,bO int32
var bP,bQ,aF,aG,aH,bR,bS,r,s,aI,aa,aJ,ab,aK,t,bT int32
var aL,aM,bU,aN,aO,aP,bV,ac,bW,aQ,ad,u,v,aR,ae,aS int32
var af,aT,w,bX,aU,aV,bY,aW,aX,aY,aZ,bZ,a0,x,y,z int32
var a1,ag,a2,A,b0,a3,a4,b1,a5,B,a6,ah,a7,C,b2,a8 int32
var ai,b3,b4,b5,a9,ba,i,h,aj,bb,bc,D,bd,ak,be,bf int32
var j,bg,E,bh,bi,bj,bk,al,am,an,d,o,F,l,bl,ao int32
var bm,G,b6,bn,bo,b7,bp,H,bq,ap,br,I,b8,bs,aq,b9 int32
var ca,cb,bt,J,ar,K,bu,as,bv,L,cc,bw,bx,cd,by,N int32
var bz,at,bA,O,ce,bB,au,cf,cg,ch,av,P,Q,bC,p,R int32
var S,T,n,bD,aw,ax,bE,U,ci,bF,bG,cj,V,ck,cl,bH int32
var ay,bI,az,bJ,W,cm,bK,bL,cn,aA,co,f int32
bM=m.G0
g=bM-16
m.G0=g
X=l2+1
if uint32(X)<uint32(l3){goto l
}
m: *_i32(a,uint32(l1)+12)=47
*_i32(a,uint32(l1)+56)=12
*_i32(a,uint32(l1)+4)=1
f=X
b:m.G0=g+16
return f
n:k=l2+2
*_i32(a,uint32(g)+12)=k
if uint32(l3)<=uint32(k){goto o
}
e=k
c=k
p:b=0
q:q=b+e
Y=int32(*_u8(a,uint32(q)))
if Y!=42{goto r
}
Z=b+e
aB=Z+1
if uint32(l3)<=uint32(aB){goto s
}
bQ=int32(*_u8(a,uint32(aB)))
if bQ!=47{goto t
}
aH=e-c+b
if aH<=0{goto h
}
bR=Fn3875(m,l0,c,aH)
a=m.M
bS=m.ExcPending
if bS!=0{goto c
}
if bR==0{goto h
}
f=0
goto b
l:bN=int32(*_u8(a,uint32(X)))
if bN==42{goto n
}
goto m
u: *_i32(a,uint32(l0)+52)=2
f=0
goto b
v: *_i32(a,uint32(l0)+52)=2
f=0
goto b
i: *_i32(a,uint32(l1)+56)=9
ay= *_i32(a,uint32(l0)+36)
bI= *_i32(a,uint32(l0)+40)
if uint32(bI)<=uint32(ay){goto w
}
bL=ay
x:cn=0
*_u8(a,uint32(bL))=uint8(cn)
aA= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+12)=aA
co= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aA
*_i32(a,uint32(l1)+16)=co-aA
f=bH
goto b
e:ck= *_i32(a,uint32(l0)+4)
Fn3912(m,ck,V,1)
a=m.M
cl=m.ExcPending
if cl!=0{goto c
}
bH=V
goto i
f:n=S-T
if 0<n{goto y
}
z:V=S
goto e
o:S=k
T=k
goto f
A:S=p
T=R
goto f
g:if uint32(p)<uint32(l3){e=p
c=R
goto p
}
goto A
d:bC=P+1
*_i32(a,uint32(g)+12)=bC
p=bC
R=Q
goto g
B: *_i32(a,uint32(l0)+52)=2
f=0
goto b
C: *_i32(a,uint32(l0)+52)=2
f=0
goto b
D: *_i32(a,uint32(l0)+52)=2
f=0
goto b
E: *_i32(a,uint32(l0)+52)=2
f=0
goto b
F: *_i32(a,uint32(l0)+52)=2
f=0
goto b
G: *_i32(a,uint32(l0)+52)=2
f=0
goto b
H: *_i32(a,uint32(l0)+52)=2
f=0
goto b
I: *_i32(a,uint32(l0)+52)=2
f=0
goto b
J:S=aG
T=c
goto f
K:a9=b+e
*_i32(a,uint32(g)+12)=a9
if 0<=base.I32_extend8_s(Y){P=a9
Q=c
goto d
}
ba=g+12
i= *_i32(a,uint32(ba))
h=int32(*_u8(a,uint32(i)))
if uint32(h)<=223{goto L
}
if uint32(h)<=239{goto M
}
j=2097151
if 244<uint32(h){d=j
goto a
}
bg=i+3
if uint32(l3)<=uint32(bg){d=j
goto a
}
E=int32(*_i8(a,uint32(i)+1))
switch h-240{case 0:goto N
default:case 4:goto O
}
if-65<E{d=j
goto a
}
j:bh=int32(*_i8(a,uint32(i)+2))
if-65<bh{d=j
goto a
}
bi=int32(*_i8(a,uint32(bg)))
if-65<bi{d=j
goto a
}
bj=6
bk=63
al=bi
am=4
an=(h<<(uint(bj)%32)&448|E&bk)<<12|bh&bk<<(uint(bj)%32)
k: *_i32(a,uint32(ba))=am+i
d=an|al&63
a:o= *_i32(a,uint32(g)+12)
if d==2097151{goto P
}
if d&2095104!=55296{p=o
R=c
goto g
}
J= *_i32(a,uint32(l0)+36)
ar=o-c
if 4<=ar{goto Q
}
N=J
R:bz= *_i32(a,uint32(l0)+40)
if uint32(bz-N)<=3{goto S
}
au=N
T:cf=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
*_u8(a,uint32(au)+2)=uint8(cf)
cg=int32(*(*uint16)(unsafe.Add(a,_consts[5])))
*_u16(a,uint32(au))=uint16(cg)
ch= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ch+3
av=o
U:p=av
R=av
goto g
V:a0=b+e
*_i32(a,uint32(g)+12)=a0
x= *_i32(a,uint32(l0)+36)
y=e-c
z=y+b
if 0<z{goto W
}
B=x
X:a6= *_i32(a,uint32(l0)+40)
if uint32(a6-B)<=3{goto Y
}
ai=B
Z:b3=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
*_u8(a,uint32(ai)+2)=uint8(b3)
b4=int32(*(*uint16)(unsafe.Add(a,_consts[5])))
*_u16(a,uint32(ai))=uint16(b4)
b5= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=b5+3
P=a0
Q=b+e+1
goto d
aa:u= *_i32(a,uint32(l0)+36)
v=e-c
aR=v+b
if 0<=aR{goto ab
}
aX=u
ac:aY=b+e
aZ=1
bZ=10
*_u8(a,uint32(aX-aZ))=uint8(bZ)
P=aY
Q=aY+aZ
goto d
ad: *_i32(a,uint32(g)+12)=q
r= *_i32(a,uint32(l0)+36)
s=e-c
aI=s+b
if 0<=aI{goto ae
}
aO=r
af:aP=1
bV=10
*_u8(a,uint32(aO-aP))=uint8(bV)
ac=b+e+aP
if uint32(ac)<uint32(l3){goto ag
}
ad=q
ah:P=ad
Q=ad+1
goto d
r:switch Y{case 0:goto V
default:goto K
case 12:goto aa
case 13:goto ad
}
s:aC=1
aD=Z+aC
aE=e-c+b+aC
if aE<=0{V=aD
goto e
}
bO=Fn3875(m,l0,c,aE)
a=m.M
bP=m.ExcPending
if bP!=0{goto c
}
if bO==0{V=aD
goto e
}
f=0
goto b
c:return 0
t:aF=b+1
aG=e+aF
if uint32(l3)<=uint32(aG){goto J
}
b=aF
goto q
h:bH=Z+2
goto i
ae:aa=aI+1
aJ= *_i32(a,uint32(l0)+40)
if uint32(aJ-r)<=uint32(aa){goto ai
}
aM=r
aj:if aa!=0{goto ak
}
al:bU= *_i32(a,uint32(l0)+36)
aN=bU+s+b+1
*_i32(a,uint32(l0)+36)=aN
aO=aN
goto af
ai:ab= *_i32(a,uint32(l0)+32)
aK=aJ-ab
t=Fn4328(m,ab,s+aK+b+1025)
a=m.M
bT=m.ExcPending
if bT!=0{goto c
}
if t==0{goto I
}
*_i32(a,uint32(l0)+32)=t
aL=t+(r-ab)
*_i32(a,uint32(l0)+36)=aL
*_i32(a,uint32(l0)+40)=t+aK+s+b+1025
aM=aL
goto aj
ak:base.MemoryCopy(m,aM,c,aa)
goto al
ag:bW=int32(*_u8(a,uint32(ac)))
if bW==10{goto am
}
aQ=q
an:ad=aQ
goto ah
am:aQ=ac
goto an
ab:ae=aR+1
aS= *_i32(a,uint32(l0)+40)
if uint32(aS-u)<=uint32(ae){goto ao
}
aV=u
ap:if ae!=0{goto aq
}
ar:bY= *_i32(a,uint32(l0)+36)
aW=bY+v+b+1
*_i32(a,uint32(l0)+36)=aW
aX=aW
goto ac
ao:af= *_i32(a,uint32(l0)+32)
aT=aS-af
w=Fn4328(m,af,v+aT+b+1025)
a=m.M
bX=m.ExcPending
if bX!=0{goto c
}
if w==0{goto H
}
*_i32(a,uint32(l0)+32)=w
aU=w+(u-af)
*_i32(a,uint32(l0)+36)=aU
*_i32(a,uint32(l0)+40)=w+aT+v+b+1025
aV=aU
goto ap
aq:base.MemoryCopy(m,aV,c,ae)
goto ar
W:a1= *_i32(a,uint32(l0)+40)
if uint32(a1-x)<=uint32(z){goto as
}
a4=x
at:if z!=0{goto au
}
av:b1= *_i32(a,uint32(l0)+36)
a5=b1+y+b
*_i32(a,uint32(l0)+36)=a5
B=a5
goto X
as:ag= *_i32(a,uint32(l0)+32)
a2=a1-ag
A=Fn4328(m,ag,y+a2+b+1024)
a=m.M
b0=m.ExcPending
if b0!=0{goto c
}
if A==0{goto G
}
*_i32(a,uint32(l0)+32)=A
a3=A+(x-ag)
*_i32(a,uint32(l0)+36)=a3
*_i32(a,uint32(l0)+40)=A+a2+y+b+1024
a4=a3
goto at
au:base.MemoryCopy(m,a4,c,z)
goto av
Y:ah= *_i32(a,uint32(l0)+32)
a7=a6-ah+1027
C=Fn4328(m,ah,a7)
a=m.M
b2=m.ExcPending
if b2!=0{goto c
}
if C==0{goto F
}
*_i32(a,uint32(l0)+32)=C
*_i32(a,uint32(l0)+40)=C+a7
a8=C+(B-ah)
*_i32(a,uint32(l0)+36)=a8
ai=a8
goto Z
L:aj=2097151
if uint32(h)<194{d=aj
goto a
}
bb=i+1
if uint32(l3)<=uint32(bb){d=aj
goto a
}
bc=int32(*_i8(a,uint32(bb)))
if-65<bc{d=aj
goto a
}
al=bc
am=2
an=h<<6&1984
goto k
M:D=2097151
bd=i+2
if uint32(l3)<=uint32(bd){d=D
goto a
}
ak=int32(*_i8(a,uint32(i)+1))
if h==224{goto aw
}
if-65<ak{d=D
goto a
}
ax:be=int32(*_i8(a,uint32(bd)))
if-65<be{d=D
goto a
}
bf=6
al=be
am=3
an=(h<<(uint(bf)%32)&960|ak&63)<<(uint(bf)%32)
goto k
aw:if 224<=uint32((ak- -64)&255){goto ax
}
d=D
goto a
O:if E<= -113{goto j
}
d=j
goto a
N:if 208<=uint32((E- -64)&255){goto j
}
d=j
goto a
P:F= *_i32(a,uint32(l0)+36)
l=o-c
if 0<l{goto ay
}
H=F
az:bq= *_i32(a,uint32(l0)+40)
if uint32(bq-H)<=3{goto aA
}
aq=H
aB:b9=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
*_u8(a,uint32(aq)+2)=uint8(b9)
ca=int32(*(*uint16)(unsafe.Add(a,_consts[5])))
*_u16(a,uint32(aq))=uint16(ca)
cb= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cb+3
bt=o+1
*_i32(a,uint32(g)+12)=bt
av=bt
goto U
ay:bl= *_i32(a,uint32(l0)+40)
if uint32(bl-F)<=uint32(l){goto aC
}
bo=F
aD:if l!=0{goto aE
}
aF:b7= *_i32(a,uint32(l0)+36)
bp=b7+l
*_i32(a,uint32(l0)+36)=bp
H=bp
goto az
aC:ao= *_i32(a,uint32(l0)+32)
bm=l+(bl-ao)+1024
G=Fn4328(m,ao,bm)
a=m.M
b6=m.ExcPending
if b6!=0{goto c
}
if G==0{goto E
}
*_i32(a,uint32(l0)+32)=G
*_i32(a,uint32(l0)+40)=G+bm
bn=G+(F-ao)
*_i32(a,uint32(l0)+36)=bn
bo=bn
goto aD
aE:base.MemoryCopy(m,bo,c,l)
goto aF
aA:ap= *_i32(a,uint32(l0)+32)
br=bq-ap+1027
I=Fn4328(m,ap,br)
a=m.M
b8=m.ExcPending
if b8!=0{goto c
}
if I==0{goto D
}
*_i32(a,uint32(l0)+32)=I
*_i32(a,uint32(l0)+40)=I+br
bs=I+(H-ap)
*_i32(a,uint32(l0)+36)=bs
aq=bs
goto aB
Q:K=ar-3
bu= *_i32(a,uint32(l0)+40)
if uint32(bu-J)<=uint32(K){goto aG
}
bx=J
aH:if K!=0{goto aI
}
aJ:cd= *_i32(a,uint32(l0)+36)
by=cd+K
*_i32(a,uint32(l0)+36)=by
N=by
goto R
aG:as= *_i32(a,uint32(l0)+32)
bv=ar+(bu-as)+1021
L=Fn4328(m,as,bv)
a=m.M
cc=m.ExcPending
if cc!=0{goto c
}
if L==0{goto C
}
*_i32(a,uint32(l0)+32)=L
*_i32(a,uint32(l0)+40)=L+bv
bw=L+(J-as)
*_i32(a,uint32(l0)+36)=bw
bx=bw
goto aH
aI:base.MemoryCopy(m,bx,c,K)
goto aJ
S:at= *_i32(a,uint32(l0)+32)
bA=bz-at+1027
O=Fn4328(m,at,bA)
a=m.M
ce=m.ExcPending
if ce!=0{goto c
}
if O==0{goto B
}
*_i32(a,uint32(l0)+32)=O
*_i32(a,uint32(l0)+40)=O+bA
bB=O+(N-at)
*_i32(a,uint32(l0)+36)=bB
au=bB
goto T
y:bD= *_i32(a,uint32(l0)+40)
aw= *_i32(a,uint32(l0)+36)
if uint32(bD-aw)<=uint32(n){goto aK
}
bG=aw
aL:if n!=0{goto aM
}
aN:cj= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cj+n
goto z
aK:ax= *_i32(a,uint32(l0)+32)
bE=n+(bD-ax)+1024
U=Fn4328(m,ax,bE)
a=m.M
ci=m.ExcPending
if ci!=0{goto c
}
if U==0{goto v
}
*_i32(a,uint32(l0)+32)=U
*_i32(a,uint32(l0)+40)=U+bE
bF=U+(aw-ax)
*_i32(a,uint32(l0)+36)=bF
bG=bF
goto aL
aM:base.MemoryCopy(m,bG,T,n)
goto aN
w:az= *_i32(a,uint32(l0)+32)
bJ=bI-az+1024
W=Fn4328(m,az,bJ)
a=m.M
cm=m.ExcPending
if cm!=0{goto c
}
if W==0{goto u
}
*_i32(a,uint32(l0)+32)=W
*_i32(a,uint32(l0)+40)=bJ+W
bK=W+(ay-az)
*_i32(a,uint32(l0)+36)=bK
bL=bK
goto x
}
func Fn4474(m*base.Module,l0 int32,l1 int32){a:=m.M
var ah,bd,be,bf,b,ai,bg,aj,bh,ak,Q,bi,bj,al,am,bk int32
var an,ao,ap,aq,bl,D,r,E,F,ar,bm,as,c,R,at,bn int32
var v,au,av,bo,aw,ax,w,ay,s,bp,S,bq,br,az,bs,j int32
var G,H,bt,bu,aA,e,h,bv,aB,i,p,I,T,aC,bw,U int32
var aD,aE,aF,aG,aH,bx,aI,aJ,V,aK,W,X,J,K,aL,k int32
var Y,x,y,l,aM,aN,aO,by,z,aP,Z,aQ,aR,bz,aa,bA int32
var aS,aT,g,n,t,aU,bB,bC,aV,bD,aW,bE,A,aX,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,aY,ab,B,aZ,ac,L,a0,bO,bP int32
var bQ,bR,bS,C,q,bT,ad,N,a1,bU,a2,a3,a4,bV,bW,bX int32
var bY,u,ae,bZ,a5,O,af,a6,P,b0,a7,a8,ag,a9,d,f int32
var ba,b1,b2,o,bb,b3,b4,b5,b6,bc int32
ah=0
bd=m.G0
be=m.G4
if bd-be<65536{goto v
}
bf=m.G0
b=bf-576
m.G0=b
ai=1
bg= *_i32(a,uint32(l0)+28)
if bg!=ai{goto w
}
Q=l0+48
bi=int32(*_u8(a,uint32(l0)+56))
if bi==6{goto x
}
al=1
am=Fn11520(m,Q,al)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if am!=0{D=am
goto k
}
an=al
ao=Q
ap=9
aq=4
y:Fn11503(m,ap,an,0,aq,ao)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
z:m.G0=b+576
return
v:base.Wasm_trap_unreachable()
for{}
k:r= *(*int32)(unsafe.Add(a,_consts[6]))
E=D+20
*_i32(a,uint32(b)+44)=E
F= *_i32(a,uint32(D)+16)
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b)+20)=0
ar=Fn11462(m,F+21)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i64(a,uint32(b)+28)=4294967359
*_i32(a,uint32(b)+36)=ar
as=ar+20
*_i32(a,uint32(b)+12)=as
*_i32(a,uint32(b)+16)=F+as
c=F+E
if uint32(E)<uint32(c){goto A
}
B:ba=0
b1= *_i32(a,uint32(r)+36)
m.T0[b1].(func(*base.Module,int32,int32,int32,int32))(m,ba,ba,b+12,1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
o= *_i32(a,uint32(b)+36)
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
bb= *_i32(a,uint32(b)+12)
*_i32(a,uint32(o)+16)=bb-o-20
b3=0
*_u8(a,uint32(bb))=uint8(b3)
if r!=23248256{goto l
}
b4= *_i32(a,uint32(b)+32)
if b4==4{goto l
}
b5= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=b5|512
l: *_i32(a,uint32(l1))=o
b6= *_i32(a,uint32(o)+4)
if b6&64!=0{goto C
}
bc=262
D: *_i32(a,uint32(l1)+8)=bc
goto z
w:aj=1
Fn11502(m,aj,aj)
a=m.M
bh=m.ExcPending
if bh==0{ak=0
an=ak
ao=ah
ap=ai
aq=ak
goto y
}
a:return
x:bj= *_i32(a,uint32(Q))
D=bj
goto k
A:R=c-1
at=F+D
bn= *(*int32)(unsafe.Add(a,_consts[7]))
v=E
au=ah
E:av=int32(*_u8(a,uint32(v)))
if av!=61{goto c
}
bo=int32(*_u8(a,uint32(v)+1))
if bo!=63{goto c
}
aw=c-v
if aw<6{goto c
}
ax=2
w=v+ax
ay=Fn37982(m,w,63,aw-ax)
a=m.M
if ay==0{goto c
}
if c-ay<3{goto c
}
s=Fn37982(m,w,63,c-w)
a=m.M
if s==0{goto c
}
if uint32(c)<=uint32(s+2){goto c
}
bp=int32(*_u8(a,uint32(s)+2))
if bp!=63{goto c
}
S=Fn11472(m,w,s-w)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn37997(m,S)
a=m.M
az=Fn4760(m,S,br)
a=m.M
Fn11415(m,S)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if az==0{goto c
}
j=s+3
if uint32(c-j)<2{goto g
}
G=j
F:if uint32(c-2)<uint32(G){goto g
}
H=Fn37982(m,G,63,R-G)
a=m.M
if H==0{goto g
}
bt=int32(*_u8(a,uint32(H)+1))
if bt!=61{G=H+1
goto F
}
e=H
m:h=Fn11462(m,e-j)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b)+572)=h
aB=int32(*_u8(a,uint32(s)+1))
switch aB-66{case 0:goto n
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto G
case 15:goto o
default:}
switch aB-98{case 0:goto n
default:case 15:goto o
}
G:Fn11415(m,h)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
c:if au&1!=0{goto H
}
I:switch av-10{case 0,3:goto J
default:}
aY= *_i32(a,uint32(b)+44)
ab=aY+1
if uint32(c)<=uint32(ab){L=ab
goto h
}
B=ab
K:aZ=int32(*_u8(a,uint32(B)))
switch aZ-10{case 0,3:L=B
goto h
case 1,2:goto L
default:}
if aZ==61{L=B
goto h
}
L:ac=B+1
if uint32(ac)<uint32(c){B=ac
goto K
}
L=ac
h: *_i32(a,uint32(b)+572)=L-aY
M:a0=b+48
bO=m.T0[bn].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+44,b+572,a0,128,b+40)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(r)+36)
m.T0[bQ].(func(*base.Module,int32,int32,int32,int32))(m,a0,bO,b+12,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b)+572)
if bS!=0{goto M
}
J:C=0
q= *_i32(a,uint32(b)+44)
if uint32(c)<=uint32(q){d=q
f=C
goto b
}
bT=int32(*_u8(a,uint32(q)))
switch bT-10{case 0,3:goto N
default:d=q
f=C
}
b:if uint32(d)<uint32(c){v=d
au=f
goto E
}
goto B
i:Fn11415(m,h)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
u=e+2
*_i32(a,uint32(b)+44)=u
ae=0
if uint32(c)<=uint32(u){d=u
f=ae
goto b
}
bZ=int32(*_u8(a,uint32(u)))
a5=bZ-9
if 23<uint32(a5){d=u
f=ae
goto b
}
if int32(1)<<(uint(a5)%32)&8388627==0{d=u
f=ae
goto b
}
O=e+3
*_i32(a,uint32(b)+44)=O
af=1
if uint32(c)<=uint32(O){d=O
f=af
goto b
}
a6=at+17-e
P=O
O:b0=int32(*_u8(a,uint32(P)))
a7=b0-9
if 23<uint32(a7){goto p
}
if int32(1)<<(uint(a7)%32)&8388627==0{goto p
}
a8=1
ag=P+a8
*_i32(a,uint32(b)+44)=ag
a9=a6-a8
if a9!=0{a6=a9
P=ag
goto O
}
d=ag
f=af
goto b
q: *_i32(a,uint32(b)+568)=0
*_i32(a,uint32(b)+572)=h
goto i
g:if uint32(c)<=uint32(j){e=c
goto m
}
bu=int32(*_u8(a,uint32(R)))
if bu==63{goto P
}
aA=c
Q:e=aA
goto m
P:aA=R
goto Q
e: *_i32(a,uint32(b)+572)=h
*_i32(a,uint32(b)+568)=A-h
if A==h{goto i
}
R:aX=b+48
bF= *_i32(a,uint32(az)+32)
bG=m.T0[bF].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+572,b+568,aX,128,b+40)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(r)+36)
m.T0[bI].(func(*base.Module,int32,int32,int32,int32))(m,aX,bG,b+12,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(b)+568)
if bK!=0{goto R
}
goto i
n:if uint32(e)<=uint32(j){goto q
}
aL=0
k=h
Y=j
x=aL
y=aL
S:l=int32(*_u8(a,uint32(Y)))
aM=l-9
if int32(1)<<(uint(aM)%32)&8388627!=0{goto T
}
aN=0
U:if aN!=0{g=k
n=x
t=y
goto f
}
if l==61{g=k
n=x
t=y
goto f
}
aO=l-65
if uint32(aO&255)<26{z=aO
goto d
}
if uint32((l-97)&255)<=25{goto V
}
if uint32((l-48)&255)<=9{goto W
}
switch l-43{case 0:z=62
goto d
default:case 4:goto X
}
by=63
*_u8(a,uint32(k))=uint8(by)
g=k+1
n=x
t=y
f:aU=Y+1
if aU!=e{k=g
Y=aU
x=n
y=t
goto S
}
switch t-12{case 0:goto Y
default:A=g
goto e
case 6:goto Z
}
o:if uint32(e)<=uint32(j){goto q
}
i=h
p=j
aa:I=p+1
T=int32(*_u8(a,uint32(p)))
if T!=61{goto ab
}
if e-I<2{V=I
goto j
}
U=p+3
aD=int32(*_u8(a,uint32(p)+2))
aE=int32(*_u8(a,uint32(p)+1))
aF=int32(*_i8(a,uint32(aE)+uint32(_consts[8])))
if aF<0{goto r
}
aG=int32(*_i8(a,uint32(aD)+uint32(_consts[8])))
if aG<0{goto r
}
aH=i+1
*_i32(a,uint32(b)+572)=aH
bx=aG&15|aF<<4
*_u8(a,uint32(i))=uint8(bx)
W=U
X=aH
s:J=X
K=W
t:if uint32(K)<uint32(e){i=J
p=K
goto aa
}
A=J
goto e
j:aK=i+1
*_i32(a,uint32(b)+572)=aK
*_u8(a,uint32(i))=uint8(T)
W=V
X=aK
goto s
ab:if T!=95{V=I
goto j
}
aC=i+1
*_i32(a,uint32(b)+572)=aC
bw=32
*_u8(a,uint32(i))=uint8(bw)
W=I
X=aC
goto s
r:aI=p+2
switch aE-10{case 0:J=i
K=aI
goto t
default:V=U
goto j
case 3:}
if aD==10{goto ac
}
aJ=aI
ad:J=i
K=aJ
goto t
ac:aJ=U
goto ad
T:aN=base.B2i32(uint32(aM)<=23)
goto U
d:aP=6
Z=x<<(uint(aP)%32)
aQ=Z|z&255
aR=y+aP
if aR!=24{g=k
n=aQ
t=aR
goto f
}
*_i32(a,uint32(b)+572)=k+1
bz=int32(uint32(Z)>>16)
*_u8(a,uint32(k))=uint8(bz)
aa= *_i32(a,uint32(b)+572)
bA=int32(uint32(Z)>>8)
*_u8(a,uint32(aa))=uint8(bA)
aS=aa+2
*_i32(a,uint32(b)+572)=aS
*_u8(a,uint32(aa)+1)=uint8(aQ)
aT=0
g=aS
n=aT
t=aT
goto f
V:z=l-71
goto d
W:z=l+4
goto d
X:z=63
goto d
Z:aV=1
*_i32(a,uint32(b)+572)=g+aV
bD=int32(uint32(n)>>10)
*_u8(a,uint32(g))=uint8(bD)
aW= *_i32(a,uint32(b)+572)
bE=int32(uint32(n)>>2)
*_u8(a,uint32(aW))=uint8(bE)
A=aW+aV
goto e
Y: *_i32(a,uint32(b)+572)=g+1
bB=int32(uint32(n)>>4)
*_u8(a,uint32(g))=uint8(bB)
bC= *_i32(a,uint32(b)+572)
A=bC
goto e
H: *_i32(a,uint32(b)+48)=32
bM= *_i32(a,uint32(r)+36)
m.T0[bM].(func(*base.Module,int32,int32,int32,int32))(m,b+48,1,b+12,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto I
N:ad=q+1
*_i32(a,uint32(b)+44)=ad
if uint32(c)<=uint32(ad){goto ae
}
N=q+2
a1=at+19-q
af:bU=int32(*_u8(a,uint32(N-1)))
a2=bU-9
if 23<uint32(a2){goto u
}
if int32(1)<<(uint(a2)%32)&8388627==0{goto u
}
*_i32(a,uint32(b)+44)=N
a3=1
a4=a1-a3
if a4!=0{N=N+a3
a1=a4
goto af
}
d=c
f=C
goto b
ae:d=ad
f=C
goto b
u: *_i32(a,uint32(b)+48)=32
bV= *_i32(a,uint32(r)+36)
m.T0[bV].(func(*base.Module,int32,int32,int32,int32))(m,b+48,1,b+12,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(b)+44)
d=bX
f=C
goto b
ag:d=P
f=af
goto b
p:goto ag
C:bc=6
goto D
}
func Fn6613(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bo,bp,bq,b,f,br,P,g,Q,ak,R,d,h,al,am,z int32
var an,ao,k,A,B,ap,aq,S,l,T,C,ar,U,as,at,F int32
var G,au,av,bs,H,bt,bu,bv,bw,bx,by,bz,bA,c,aw,bB int32
var bC,bD,bE,bF,bG,bH,ax,ay,bI,bJ,bK,az,bL,aA,bM,bN int32
var e,bO,bP,bQ,bR,bS,bT,bU,bV,bW,V,bX,aB,n,D,bY int32
var bZ,aC,aD,aE,b0,W,b1,b2,aF,b3,aG,b4,b5,aH,b6,b7 int32
var b8,aI,b9,ca,cb,cc,o,aJ,cd,aK,ce,p,aL,cf,aM,cg int32
var q,aN,ch,aO,ci,r,aP,cj,aQ,X,ck,aR,aS,aT,cl,cm int32
var cn,Y,co,aU,aV,aW,cp,aX,aY,i,cq,aZ,Z,cr,a0,cs int32
var ct,aa,j,cu,a1,a2,ab,s,ac,t,ad,cv,cw,ae,a3,a4 int32
var a5,I,J,cx,cy,cz,a6,a7,af,u,ag,v,ah,cA,cB,ai int32
var a8,a9,ba,K,L,cC,cD,cE,aj,cF,E,cG,cH,cI,bb,N int32
var cJ,cK,cL,cM,cN,cO,cP,cQ,cR,w,bc,cS,bd,cT,x,be int32
var cU,bf,cV,y,bg,cW,bh,cX,cY,cZ,O,bi,c0,c1,bj,bk int32
var bl,c2,c3 int64
var bm,c4,bn,c5 float64
_=bI
bo=m.G0
bp=m.G4
if bo-bp<65536{goto s
}
bq=m.G0
b=bq-160
m.G0=b
f=Fn11470(m,1,28)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
P=l1+20
g=Fn37997(m,P)
a=m.M
if 0<g{goto t
}
u:c0= *_i32(a,uint32(f)+8)
if c0!=0{bj=f
bk=0
goto v
}
b:Fn6614(m,f)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
bj=0
bk= -1
v: *_i32(a,uint32(l0))=bj
m.G0=b+160
return bk
s:base.Wasm_trap_unreachable()
for{}
a:return 0
t:Q=0
w:ak=Q+1
if ak<g{goto x
}
R=ak
y:d=Q
z:h=d+P
al=int32(*_u8(a,uint32(h)))
if uint32(base.I32_extend8_s(al)-9)<5{goto q
}
switch al&255-32{case 0,12:goto q
default:}
if g<=d{goto A
}
z=d
B:an=int32(*_u8(a,uint32(z+P)))
if uint32(base.I32_extend8_s(an)-9)<5{k=z
goto r
}
switch an&255-32{case 0,12:k=z
goto r
default:}
ao=z+1
if g!=ao{z=ao
goto B
}
k=g
r:if k<=d{O=k
goto d
}
*_i32(a,uint32(b)+124)=1
*_i64(a,uint32(b)+112)=4680673776000565248
bl=0
*_i64(a,uint32(b)+104)=bl
A=0
*_i32(a,uint32(b)+100)=A
*_i32(a,uint32(b)+96)= -1
*_i64(a,uint32(b)+88)=bl
*_i32(a,uint32(b)+84)=A
*_i32(a,uint32(b)+80)=A
*_i32(a,uint32(b)+76)=A
*_i32(a,uint32(b)+72)=A
B=k-d
ap=9360562
aq=int32(*_u8(a,uint32(h)))
if aq==0{goto C
}
S=h+1
l=ap
T=4
C=aq
D:ar=int32(*_u8(a,uint32(l)))
if C!=ar{F=l
G=C
goto k
}
if ar==0{F=l
G=C
goto k
}
if T==0{F=l
G=C
goto k
}
U=1
as=l+U
at=int32(*_u8(a,uint32(S)))
if at!=0{S=S+U
l=as
T=T-U
C=at
goto D
}
F=as
G=0
k:au=F
av=G
E:bs=int32(*_u8(a,uint32(au)))
if av-bs==0{goto F
}
bz=Fn9402(m,h,B)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c=bz
G:if c==0{goto H
}
*_i32(a,uint32(b)+136)=1
bE= *_i32(a,uint32(c)+24)
if bE==0{goto l
}
bF=Fn13254(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(b)+152)=775
*_i32(a,uint32(b)+144)=bF
bH= *_i32(a,uint32(c)+24)
ax=bH+20
ay= *_i32(a,uint32(c)+28)
if ay!=0{goto I
}
az=Fn11471(m,ax)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(b)+68)=az
aA=az
J:bM= *(*int32)(unsafe.Add(a,_consts[9]))
m.T0[bM].(func(*base.Module,int32,int32,int32))(m,3,aA,b+144)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
e= *_i32(a,uint32(b)+144)
Fn6608(m,e,8504183,6,b+124)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn6604(m,e,8482596,10,b+100)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn6608(m,e,8907668,8,b+96)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn6603(m,e,8453565,7,b+112)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn6603(m,e,8453209,12,b+104)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn6607(m,e,8800604,14,b+88)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn6605(m,e,9020002,13,b+84)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn6605(m,e,8427316,6,b+80)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn6610(m,e,8822008,4,b+76,b+72)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
V=Fn13251(m,e,8783558,6)
a=m.M
if V==0{goto K
}
bX=int32(*_u8(a,uint32(V)+8))
if bX==7{goto L
}
aB=0
M:n=aB
N:if n==0{goto m
}
D= *_i32(a,uint32(n))
bY=int32(*_u8(a,uint32(n)+8))
if bY!=10{goto O
}
aD= *_i32(a,uint32(D)+8)
aE= *_i32(a,uint32(D)+16)
*_i32(a,uint32(b)+136)=aE
b0= *_i32(a,uint32(D)+12)
*_i32(a,uint32(b)+132)=b0
*_i32(a,uint32(b)+128)=aD
if aE&65280==0{goto m
}
W=aD
P:b1= *_i32(a,uint32(W))
*_i32(a,uint32(W))=b1+1
m:b2=int32(*_u8(a,uint32(b)+153))
if b2==0{goto l
}
aF= *_i32(a,uint32(b)+144)
b3= *_i32(a,uint32(aF))
aG=b3-1
*_i32(a,uint32(aF))=aG
if aG!=0{goto l
}
b4= *_i32(a,uint32(b)+144)
Fn13802(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
l:aH= *_i32(a,uint32(c)+20)
if aH==0{goto Q
}
b8= *_i32(a,uint32(b)+124)
if b8<=0{goto n
}
R:bm= *_f64(a,uint32(b)+112)
if base.F64_le(bm,float64(0))==0{goto S
}
n:aI=Fn11472(m,h,B)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(b)+20)=aI
*_i32(a,uint32(b)+16)=d
Fn10898(m,0,2,9558124,b+16)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn11415(m,aI)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn9400(m,c)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
o= *_i32(a,uint32(b)+84)
if o==0{goto e
}
aJ= *_i32(a,uint32(o)+4)
if aJ&64!=0{goto e
}
cd= *_i32(a,uint32(o))
aK=cd-1
*_i32(a,uint32(o))=aK
if aK!=0{goto e
}
if aJ&128!=0{goto T
}
Fn11415(m,o)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
e:p= *_i32(a,uint32(b)+80)
if p==0{goto f
}
aL= *_i32(a,uint32(p)+4)
if aL&64!=0{goto f
}
cf= *_i32(a,uint32(p))
aM=cf-1
*_i32(a,uint32(p))=aM
if aM!=0{goto f
}
if aL&128!=0{goto U
}
Fn11415(m,p)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
f:q= *_i32(a,uint32(b)+76)
if q==0{goto g
}
aN= *_i32(a,uint32(q)+4)
if aN&64!=0{goto g
}
ch= *_i32(a,uint32(q))
aO=ch-1
*_i32(a,uint32(q))=aO
if aO!=0{goto g
}
if aN&128!=0{goto V
}
Fn11415(m,q)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
g:r= *_i32(a,uint32(b)+72)
if r==0{goto b
}
aP= *_i32(a,uint32(r)+4)
if aP&64!=0{goto b
}
cj= *_i32(a,uint32(r))
aQ=cj-1
*_i32(a,uint32(r))=aQ
if aQ!=0{goto b
}
if aP&128==0{goto W
}
Fn38023(m,r)
a=m.M
goto b
x:R=g
goto y
d:bi=O+1
if bi<g{Q=bi
goto w
}
goto u
q:am=d+1
if R!=am{d=am
goto z
}
O=R
goto d
A:O=d
goto d
C:au=ap
av=0
goto E
F:H=Fn11472(m,h,B)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
*_u8(a,uint32(H)+4)=uint8(bu)
bv= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(H))=bv
bw=Fn9402(m,H,B)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn11415(m,H)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
c=bw
goto G
H:aw=Fn11472(m,h,B)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b)+4)=aw
*_i32(a,uint32(b))=d
Fn10898(m,0,2,9558124,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn11415(m,aw)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
I: *_i32(a,uint32(b)+48)=ax
*_i32(a,uint32(b)+52)=ay+20
bI=Fn13850(m,b+68,0,8611003,b+48)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(b)+68)
aA=bK
goto J
K:n=0
goto N
L:aB=V
goto M
O: *_i32(a,uint32(b)+128)=D
bZ= *_i32(a,uint32(n)+4)
aC= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b)+136)=aC
*_i32(a,uint32(b)+132)=bZ
if aC&65280!=0{W=D
goto P
}
goto m
c:Fn9400(m,c)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
O=k
goto d
X:Fn11415(m,y)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto c
W:Fn11415(m,r)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto b
S:X= *_i32(a,uint32(c)+12)
if X!=0{goto Y
}
Y=aH+20
*_i32(a,uint32(b)+68)=Y
co=Fn37997(m,Y)
a=m.M
aU=Y
aV=co
aW=0
bn=bm
Z:c5= *_f64(a,uint32(b)+104)
cp= *_i32(a,uint32(b)+100)
aX= *_i32(a,uint32(b)+84)
if aX!=0{goto aa
}
aY=0
ab:c2= *_i64(a,uint32(b)+88)
i=Fn6589(m,aU,aV,aW,bn,c5,cp,aY,c2)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
aZ= *_i32(a,uint32(b)+96)
if 0<=aZ{goto ac
}
ad:Z=0
cr= *(*int32)(unsafe.Add(a,_consts[12]))
a0=Fn13251(m,cr,8738847,25)
a=m.M
if a0!=0{goto ae
}
aa=0
af:if aa!=0{goto ag
}
j=0
ah:if j==0{E=Z
goto h
}
cu=int32(*_u8(a,uint32(j)))
if cu==0{E=Z
goto h
}
a1=8926596
a2=int32(*_u8(a,uint32(j)))
if a2!=0{goto ai
}
a5=a1
aj:I=a5
J=0
o:cx=Fn37838(m,J)
a=m.M
cy=int32(*_u8(a,uint32(I)))
cz=Fn37838(m,cy)
a=m.M
if cx-cz==0{E=Z
goto h
}
a6=8996862
a7=int32(*_u8(a,uint32(j)))
if a7!=0{goto ak
}
ba=a6
al:K=ba
L=0
p:cC=Fn37838(m,L)
a=m.M
cD=int32(*_u8(a,uint32(K)))
cE=Fn37838(m,cD)
a=m.M
if cC-cE==0{E=2
goto h
}
aj=0
Fn10898(m,aj,8,8853937,aj)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
E=aj
h: *_i32(a,uint32(i)+120)=E
c3=Fn13411(m,8797953,31)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_u32(a,uint32(i)+124)=uint32(c3)
cH=int32(*_u8(a,uint32(b)+136))
if cH==7{goto am
}
an:bb= *_i32(a,uint32(b)+124)
N=Fn11470(m,1,12)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(N)+4)=bb
*_i32(a,uint32(N))=i
cK= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=N
*_i32(a,uint32(N)+8)=cK
cL= *_i32(a,uint32(b)+80)
*_i32(a,uint32(i)+136)=cL
cM= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bb+cM
cN= *_i32(a,uint32(b)+76)
cO= *_i32(a,uint32(b)+72)
Fn6479(m,i,cN,cO)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if X!=0{goto ao
}
ap:w= *_i32(a,uint32(b)+84)
if w==0{goto i
}
bc= *_i32(a,uint32(w)+4)
if bc&64!=0{goto i
}
cS= *_i32(a,uint32(w))
bd=cS-1
*_i32(a,uint32(w))=bd
if bd!=0{goto i
}
if bc&128!=0{goto aq
}
Fn11415(m,w)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
i:x= *_i32(a,uint32(b)+76)
if x==0{goto j
}
be= *_i32(a,uint32(x)+4)
if be&64!=0{goto j
}
cU= *_i32(a,uint32(x))
bf=cU-1
*_i32(a,uint32(x))=bf
if bf!=0{goto j
}
if be&128!=0{goto ar
}
Fn11415(m,x)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
j:y= *_i32(a,uint32(b)+72)
if y==0{goto c
}
bg= *_i32(a,uint32(y)+4)
if bg&64!=0{goto c
}
cW= *_i32(a,uint32(y))
bh=cW-1
*_i32(a,uint32(y))=bh
if bh!=0{goto c
}
if bg&128==0{goto X
}
Fn38023(m,y)
a=m.M
goto c
Q:b6= *_i32(a,uint32(c)+12)
if b6==0{goto n
}
b7= *_i32(a,uint32(b)+124)
if 0<b7{goto R
}
goto n
T:Fn38023(m,o)
a=m.M
goto e
U:Fn38023(m,p)
a=m.M
goto f
V:Fn38023(m,q)
a=m.M
goto g
Y:ck=int32(*_u16(a,uint32(c)+16))
aR= *_i32(a,uint32(c))
aS=20
*_i32(a,uint32(b)+36)=X+aS
if aR!=0{goto as
}
aT=8694144
at: *_i32(a,uint32(b)+32)=aT
cl=Fn13850(m,b+68,0,8609711,b+32)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
c4= *_f64(a,uint32(b)+112)
cn= *_i32(a,uint32(b)+68)
aU=cn
aV=cl
aW=ck
bn=c4
goto Z
as:aT=aR+aS
goto at
aa:aY=aX+20
goto ab
ac: *_i64(a,uint32(i)+128)=base.I64_extend_i32_u(aZ)
goto ad
ae:cs= *_i32(a,uint32(a0))
ct= *_i32(a,uint32(cs)+20)
aa=ct
goto af
ag:j=aa+20
goto ah
ai:ab=j+1
s=a1
ac=3
t=a2
au:ad=int32(*_u8(a,uint32(s)))
if ad==0{I=s
J=t
goto o
}
if ac==0{I=s
J=t
goto o
}
if t!=ad{goto av
}
aw:ae=1
a3=s+ae
a4=int32(*_u8(a,uint32(ab)))
if a4!=0{ab=ab+ae
s=a3
ac=ac-ae
t=a4
goto au
}
a5=a3
goto aj
av:cv=Fn37838(m,t)
a=m.M
cw=Fn37838(m,ad)
a=m.M
if cv!=cw{I=s
J=t
goto o
}
goto aw
ak:af=j+1
u=a6
ag=3
v=a7
ax:ah=int32(*_u8(a,uint32(u)))
if ah==0{K=u
L=v
goto p
}
if ag==0{K=u
L=v
goto p
}
if v!=ah{goto ay
}
az:ai=1
a8=u+ai
a9=int32(*_u8(a,uint32(af)))
if a9!=0{af=af+ai
u=a8
ag=ag-ai
v=a9
goto ax
}
ba=a8
goto al
ay:cA=Fn37838(m,v)
a=m.M
cB=Fn37838(m,ah)
a=m.M
if cA!=cB{K=u
L=v
goto p
}
goto az
am:Fn6588(m,i,b+128)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto an
ao:cQ= *_i32(a,uint32(b)+68)
Fn11415(m,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto ap
aq:Fn38023(m,w)
a=m.M
goto i
ar:Fn38023(m,x)
a=m.M
goto j
}
func Fn9480(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aP,i,ae,j,af,J,D,ag,ah,H,K,ai,aj int32
var ak,al,aQ,am,an,ao,ap,aq,ar,as,at,L,N,O,P,Q int64
var R,S,T,k,b,c,d,e,f,g,h,l,n,o,p,q int64
var r,s,t,u,v,w,x,y,z,A,aR,aS,U,V,E,W int64
var I,X,F,Y,au,Z,B,aa,av,ab,C,ac,G,ad,aT,aU int64
var aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int64
var aM,aN,aO int64
aP=m.G0
i=aP-640
m.G0=i
ak= *_i64(a,uint32(l2)+64)
al=ak+base.I64_extend_i32_u(l1)
*_i64(a,uint32(l2)+64)=al
ae=int32(uint32(l1)>>3)
if uint64(al)<uint64(ak){aQ= *_i64(a,uint32(l2)+72)
*_i64(a,uint32(l2)+72)=aQ+1
}else{}
am= *_i64(a,uint32(l2)+56)
an= *_i64(a,uint32(l2)+48)
ao= *_i64(a,uint32(l2)+40)
ap= *_i64(a,uint32(l2)+32)
aq= *_i64(a,uint32(l2)+24)
ar= *_i64(a,uint32(l2)+16)
as= *_i64(a,uint32(l2)+8)
at= *_i64(a,uint32(l2))
if ae!=0{j=l0
L=am
N=an
O=ao
P=ap
Q=aq
R=ar
S=as
T=at
af=ae
for{k= *_i64(a,uint32(j))
b=56
c=65280
d=40
e=16711680
f=24
g=4278190080
h=8
*_i64(a,uint32(i))=k<<(uint(b)%64)|k&c<<(uint(d)%64)|(k&e<<(uint(f)%64)|k&g<<(uint(h)%64))|(int64(uint64(k)>>(uint(h)%64))&g|int64(uint64(k)>>(uint(f)%64))&e|(int64(uint64(k)>>(uint(d)%64))&c|int64(uint64(k)>>(uint(b)%64))))
l= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=l<<(uint(b)%64)|l&c<<(uint(d)%64)|(l&e<<(uint(f)%64)|l&g<<(uint(h)%64))|(int64(uint64(l)>>(uint(h)%64))&g|int64(uint64(l)>>(uint(f)%64))&e|(int64(uint64(l)>>(uint(d)%64))&c|int64(uint64(l)>>(uint(b)%64))))
n= *_i64(a,uint32(j)+16)
*_i64(a,uint32(i)+16)=n<<(uint(b)%64)|n&c<<(uint(d)%64)|(n&e<<(uint(f)%64)|n&g<<(uint(h)%64))|(int64(uint64(n)>>(uint(h)%64))&g|int64(uint64(n)>>(uint(f)%64))&e|(int64(uint64(n)>>(uint(d)%64))&c|int64(uint64(n)>>(uint(b)%64))))
o= *_i64(a,uint32(j)+24)
*_i64(a,uint32(i)+24)=o<<(uint(b)%64)|o&c<<(uint(d)%64)|(o&e<<(uint(f)%64)|o&g<<(uint(h)%64))|(int64(uint64(o)>>(uint(h)%64))&g|int64(uint64(o)>>(uint(f)%64))&e|(int64(uint64(o)>>(uint(d)%64))&c|int64(uint64(o)>>(uint(b)%64))))
p= *_i64(a,uint32(j)+32)
*_i64(a,uint32(i)+32)=p<<(uint(b)%64)|p&c<<(uint(d)%64)|(p&e<<(uint(f)%64)|p&g<<(uint(h)%64))|(int64(uint64(p)>>(uint(h)%64))&g|int64(uint64(p)>>(uint(f)%64))&e|(int64(uint64(p)>>(uint(d)%64))&c|int64(uint64(p)>>(uint(b)%64))))
q= *_i64(a,uint32(j)+40)
*_i64(a,uint32(i)+40)=q<<(uint(b)%64)|q&c<<(uint(d)%64)|(q&e<<(uint(f)%64)|q&g<<(uint(h)%64))|(int64(uint64(q)>>(uint(h)%64))&g|int64(uint64(q)>>(uint(f)%64))&e|(int64(uint64(q)>>(uint(d)%64))&c|int64(uint64(q)>>(uint(b)%64))))
r= *_i64(a,uint32(j)+48)
*_i64(a,uint32(i)+48)=r<<(uint(b)%64)|r&c<<(uint(d)%64)|(r&e<<(uint(f)%64)|r&g<<(uint(h)%64))|(int64(uint64(r)>>(uint(h)%64))&g|int64(uint64(r)>>(uint(f)%64))&e|(int64(uint64(r)>>(uint(d)%64))&c|int64(uint64(r)>>(uint(b)%64))))
s= *_i64(a,uint32(j)+56)
*_i64(a,uint32(i)+56)=s<<(uint(b)%64)|s&c<<(uint(d)%64)|(s&e<<(uint(f)%64)|s&g<<(uint(h)%64))|(int64(uint64(s)>>(uint(h)%64))&g|int64(uint64(s)>>(uint(f)%64))&e|(int64(uint64(s)>>(uint(d)%64))&c|int64(uint64(s)>>(uint(b)%64))))
t= *_i64(a,uint32(j)+64)
*_i64(a,uint32(i)+64)=t<<(uint(b)%64)|t&c<<(uint(d)%64)|(t&e<<(uint(f)%64)|t&g<<(uint(h)%64))|(int64(uint64(t)>>(uint(h)%64))&g|int64(uint64(t)>>(uint(f)%64))&e|(int64(uint64(t)>>(uint(d)%64))&c|int64(uint64(t)>>(uint(b)%64))))
u= *_i64(a,uint32(j)+72)
*_i64(a,uint32(i)+72)=u<<(uint(b)%64)|u&c<<(uint(d)%64)|(u&e<<(uint(f)%64)|u&g<<(uint(h)%64))|(int64(uint64(u)>>(uint(h)%64))&g|int64(uint64(u)>>(uint(f)%64))&e|(int64(uint64(u)>>(uint(d)%64))&c|int64(uint64(u)>>(uint(b)%64))))
v= *_i64(a,uint32(j)+80)
*_i64(a,uint32(i)+80)=v<<(uint(b)%64)|v&c<<(uint(d)%64)|(v&e<<(uint(f)%64)|v&g<<(uint(h)%64))|(int64(uint64(v)>>(uint(h)%64))&g|int64(uint64(v)>>(uint(f)%64))&e|(int64(uint64(v)>>(uint(d)%64))&c|int64(uint64(v)>>(uint(b)%64))))
w= *_i64(a,uint32(j)+88)
*_i64(a,uint32(i)+88)=w<<(uint(b)%64)|w&c<<(uint(d)%64)|(w&e<<(uint(f)%64)|w&g<<(uint(h)%64))|(int64(uint64(w)>>(uint(h)%64))&g|int64(uint64(w)>>(uint(f)%64))&e|(int64(uint64(w)>>(uint(d)%64))&c|int64(uint64(w)>>(uint(b)%64))))
x= *_i64(a,uint32(j)+96)
*_i64(a,uint32(i)+96)=x<<(uint(b)%64)|x&c<<(uint(d)%64)|(x&e<<(uint(f)%64)|x&g<<(uint(h)%64))|(int64(uint64(x)>>(uint(h)%64))&g|int64(uint64(x)>>(uint(f)%64))&e|(int64(uint64(x)>>(uint(d)%64))&c|int64(uint64(x)>>(uint(b)%64))))
y= *_i64(a,uint32(j)+104)
*_i64(a,uint32(i)+104)=y<<(uint(b)%64)|y&c<<(uint(d)%64)|(y&e<<(uint(f)%64)|y&g<<(uint(h)%64))|(int64(uint64(y)>>(uint(h)%64))&g|int64(uint64(y)>>(uint(f)%64))&e|(int64(uint64(y)>>(uint(d)%64))&c|int64(uint64(y)>>(uint(b)%64))))
z= *_i64(a,uint32(j)+112)
*_i64(a,uint32(i)+112)=z<<(uint(b)%64)|z&c<<(uint(d)%64)|(z&e<<(uint(f)%64)|z&g<<(uint(h)%64))|(int64(uint64(z)>>(uint(h)%64))&g|int64(uint64(z)>>(uint(f)%64))&e|(int64(uint64(z)>>(uint(d)%64))&c|int64(uint64(z)>>(uint(b)%64))))
A= *_i64(a,uint32(j)+120)
*_i64(a,uint32(i)+120)=A<<(uint(b)%64)|A&c<<(uint(d)%64)|(A&e<<(uint(f)%64)|A&g<<(uint(h)%64))|(int64(uint64(A)>>(uint(h)%64))&g|int64(uint64(A)>>(uint(f)%64))&e|(int64(uint64(A)>>(uint(d)%64))&c|int64(uint64(A)>>(uint(b)%64))))
J=0
for{D=i+J
aR= *_i64(a,uint32(D))
aS= *_i64(a,uint32(D+72))
U= *_i64(a,uint32(D+112))
ag=8
V= *_i64(a,uint32(D+ag))
*_i64(a,uint32(D+128))=aR+(aS+(base.I64_rotl(U,int64(45))^base.I64_rotl(U,int64(3))^int64(uint64(U)>>6)))+(base.I64_rotl(V,int64(63))^base.I64_rotl(V,int64(56))^int64(uint64(V)>>7))
ah=J+ag
if ah!=512{J=ah
continue
}
break
break
}
K=0
W=S
X=O
Y=R
Z=Q
aa=P
ab=L
ac=T
ad=N
H=K
E=W
I=X
F=Y
au=Z
B=aa
av=ab
C=ac
G=ad
for{aT= *_i64(a,uint32(H+i))
aU= *_i64(a,uint32(H)+uint32(_consts[13]))
aw=aT+(aU+(av+(G^(G^I)&B)+(base.I64_rotl(B,int64(50))^base.I64_rotl(B,int64(46))^base.I64_rotl(B,int64(23)))))
ax=aw+(base.I64_rotl(C,int64(36))^base.I64_rotl(C,int64(30))^base.I64_rotl(C,int64(25))+(C&(E^F)^E&F))
ay=aw+au
ai=H+8
if ai!=640{K=ai
W=C
X=B
Y=E
Z=F
aa=ay
ab=G
ac=ax
ad=I
H=K
E=W
I=X
F=Y
au=Z
B=aa
av=ab
C=ac
G=ad
continue
}
break
break
}
az=L+G
aA=N+I
aB=B+O
aC=ay+P
aD=F+Q
aE=E+R
aF=C+S
aG=T+ax
aj=af-16
if aj!=0{j=j+128
L=az
N=aA
O=aB
P=aC
Q=aD
R=aE
S=aF
T=aG
af=aj
continue
}
break
break
}
aH=az
aI=aA
aJ=aB
aK=aC
aL=aD
aM=aE
aN=aF
aO=aG
}else{aH=am
aI=an
aJ=ao
aK=ap
aL=aq
aM=ar
aN=as
aO=at
}
*_i64(a,uint32(l2)+56)=aH
*_i64(a,uint32(l2)+48)=aI
*_i64(a,uint32(l2)+40)=aJ
*_i64(a,uint32(l2)+32)=aK
*_i64(a,uint32(l2)+24)=aL
*_i64(a,uint32(l2)+16)=aM
*_i64(a,uint32(l2)+8)=aN
*_i64(a,uint32(l2))=aO
m.G0=i+640
return
}
func Fn12992(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bB,h,bC,c,bD,d,i,e,E,bE,ab,F,ac,r,s,ad int32
var bF,bG,ae,G,af,H,j,ag,bH,ah,bI,bJ,ai,aj,bK,bL int32
var bM,bN,bO,ak,al,bP,bQ,bR,bS,am,bT,bU,an,bV,ao,bW int32
var ap,aq,t,bX,ar,I,k,as,bY,at,bZ,b0,au,av,b1,b2 int32
var b3,b4,b5,aw,ax,b6,b7,b8,b9,J,ay,az,ca,cb,aA,cc int32
var aB,cd,aC,aD,u,ce,aE,K,l,aF,cf,aG,f,L,cg,aH int32
var N,aI,v,w,aJ,ch,ci,aK,O,aL,P,n,aM,cj,aN,ck int32
var cl,aO,aP,cm,cn,co,cp,cq,aQ,aR,cr,cs,ct,cu,cv,aS int32
var aT,cw,cx,cy,cz,cA,aU,aV,cB,cC,cD,cE,cF,cG,o,Q int32
var cH,aW,R,aX,x,y,aY,cI,cJ,aZ,S,a0,T,p,a1,cK int32
var a2,cL,cM,a3,a4,cN,cO,cP,cQ,cR,a5,a6,cS,cT,cU,a7 int32
var a8,cV,g,U,cW,a9,V,ba,z,A,bb,cX,cY,bc,W,bd int32
var X,q,be,cZ,bf,c0,c1,bg,bh,c2,c3,c4,c5,c6,bi,bj int32
var c7,c8,c9,bk,bl,da,B,bm,db,bn,dc,bo,dd,de,df,dg int32
var bp,dh,di,bq,br,dj,dk,dl,dm,bs,bt,dn,do,dp,bu,dq int32
var dr,bv,bw,ds,dt,du,dv,b int32
var bx,dw,dx,Y,dy,C,dz,dA,D,dB,dC,by,dD,dE,Z,dF int64
var bz,dG,bA,dH,dI,aa,dJ int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bI,bN,bZ,b4,ck,cp,cu,cz,cL,cQ,c0,c5,dh,dq,dw,dD
_=dH
bB=m.G0
h=bB-16
m.G0=h
bC= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(bC))
bD= *_i32(a,uint32(l1)+4)
d=l0+bD
i=int32(*_u8(a,uint32(d)+8))
if i==6{goto x
}
bS= *_i32(a,uint32(l1)+16)
if bS!=0{goto y
}
if uint32(i)<=2{goto z
}
if i!=10{bk=d
goto j
}
a7= *_i32(a,uint32(d))
a8=a7+8
cV=int32(*_u8(a,uint32(a7)+16))
if cV!=6{bk=a8
goto j
}
g= *_i32(a,uint32(a8))
bA= *_i64(a,uint32(g)+8)
if bA==0{goto A
}
aa=bA
B:U= *_i32(a,uint32(c)+16)
cW= *_i32(a,uint32(c)+12)
a9= *_i32(a,uint32(U+(cW|base.I32_wrap_i64(aa))<<2))
if a9== -1{goto C
}
V=a9+U
ba= *_i32(a,uint32(V)+24)
if ba==g{X=V
goto k
}
z=V
A=ba
D:dJ= *_i64(a,uint32(z)+16)
if dJ!=aa{goto d
}
if A==0{goto d
}
bb= *_i32(a,uint32(A)+16)
cX= *_i32(a,uint32(g)+16)
if bb!=cX{goto d
}
cY=Fn37983(m,A+20,g+20,bb)
a=m.M
if cY==0{X=z
goto k
}
d:bc= *_i32(a,uint32(z)+12)
if bc== -1{goto E
}
W=bc+U
bd= *_i32(a,uint32(W)+24)
if bd!=g{z=W
A=bd
goto D
}
X=W
k:q=X
l:be=int32(*_u8(a,uint32(l1)+27))
if be!=18{goto F
}
if q!=0{goto G
}
c0=27830836
c1= *(*int32)(unsafe.Add(a,_consts[14]))
bg=c1-1
*(*int32)(unsafe.Add(a,_consts[14]))=bg
bh= *_i32(a,uint32(l1)+36)
if bg==0{goto H
}
I:c2=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if c2!=1{b=bh
goto a
}
c3=Fn12112(m,l0,bh)
a=m.M
c4=m.ExcPending
if c4!=0{goto b
}
b=c3
a:m.G0=h+16
return b
x:e= *_i32(a,uint32(d))
bx= *_i64(a,uint32(e)+8)
if bx==0{goto J
}
Y=bx
K:E= *_i32(a,uint32(c)+16)
bE= *_i32(a,uint32(c)+12)
ab= *_i32(a,uint32(E+(bE|base.I32_wrap_i64(Y))<<2))
if ab== -1{goto L
}
F=ab+E
ac= *_i32(a,uint32(F)+24)
if ac==e{H=F
goto m
}
r=F
s=ac
M:dy= *_i64(a,uint32(r)+16)
if dy!=Y{goto e
}
if s==0{goto e
}
ad= *_i32(a,uint32(s)+16)
bF= *_i32(a,uint32(e)+16)
if ad!=bF{goto e
}
bG=Fn37983(m,s+20,e+20,ad)
a=m.M
if bG==0{H=r
goto m
}
e:ae= *_i32(a,uint32(r)+12)
if ae== -1{goto N
}
G=ae+E
af= *_i32(a,uint32(G)+24)
if af!=e{r=G
s=af
goto M
}
H=G
m:j=H
n:ag=int32(*_u8(a,uint32(l1)+27))
if ag!=18{goto O
}
if j!=0{goto P
}
bI=27830836
bJ= *(*int32)(unsafe.Add(a,_consts[14]))
ai=bJ-1
*(*int32)(unsafe.Add(a,_consts[14]))=ai
aj= *_i32(a,uint32(l1)+36)
if ai==0{goto Q
}
R:bK=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if bK!=1{b=aj
goto a
}
bL=Fn12112(m,l0,aj)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
b=bL
goto a
J:dw=Fn13772(m,e)
a=m.M
dx= *_i64(a,uint32(e)+8)
Y=dx
goto K
L:j=0
goto n
N:j=0
goto n
S:if j==0{goto T
}
bN=27830836
bO= *(*int32)(unsafe.Add(a,_consts[14]))
ak=bO-1
*(*int32)(unsafe.Add(a,_consts[14]))=ak
al= *_i32(a,uint32(l1)+36)
if ak==0{goto U
}
V:bP=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if bP!=1{b=al
goto a
}
bQ=Fn12112(m,l0,al)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
b=bQ
goto a
O:if ag==34{goto S
}
bH= *_i32(a,uint32(l1)+12)
if j!=0{goto W
}
ah=2
X: *_i32(a,uint32(l0+bH)+8)=ah
b=l1+28
goto a
W:ah=3
goto X
P:b=l1+56
goto a
Q: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto R
b:return 0
T:b=l1+56
goto a
U: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto V
c:do= *(*int32)(unsafe.Add(a,_consts[0]))
if do!=0{goto Y
}
bu=int32(*_u8(a,uint32(l1)+27))
if bu!=18{goto Z
}
dq=27830836
dr= *(*int32)(unsafe.Add(a,_consts[14]))
bv=dr-1
*(*int32)(unsafe.Add(a,_consts[14]))=bv
bw= *_i32(a,uint32(l1)+36)
if bv==0{goto aa
}
ab:ds=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if ds!=1{b=bw
goto a
}
dt=Fn12112(m,l0,bw)
a=m.M
du=m.ExcPending
if du!=0{goto b
}
b=dt
goto a
ac:Fn12084(m,l0)
a=m.M
dn=m.ExcPending
if dn!=0{goto b
}
goto c
y:if i==4{goto ad
}
*_i32(a,uint32(l0))=l1
b9=int32(*_u8(a,uint32(d)+8))
switch b9{case 0:goto ac
default:goto c
case 10:goto ae
}
ad:C= *_i64(a,uint32(d))
am=0
bT=int32(*_u8(a,uint32(c)+8))
if bT&4!=0{goto af
}
ao= *_i32(a,uint32(c)+16)
bW= *_i32(a,uint32(c)+12)
ap= *_i32(a,uint32(ao+(bW|base.I32_wrap_i64(C))<<2))
if ap== -1{I=am
goto f
}
aq=ap
ag:t=aq+ao
dA= *_i64(a,uint32(t)+16)
if dA!=C{goto o
}
bX= *_i32(a,uint32(t)+24)
if bX!=0{goto o
}
k=t
p:as=int32(*_u8(a,uint32(l1)+27))
if as!=18{goto ah
}
if k!=0{goto ai
}
bZ=27830836
b0= *(*int32)(unsafe.Add(a,_consts[14]))
au=b0-1
*(*int32)(unsafe.Add(a,_consts[14]))=au
av= *_i32(a,uint32(l1)+36)
if au==0{goto aj
}
ak:b1=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if b1!=1{b=av
goto a
}
b2=Fn12112(m,l0,av)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
b=b2
goto a
f:k=I
goto p
af:dz=int64(*_u32(a,uint32(c)+20))
if uint64(C)<uint64(dz){goto al
}
am:k=0
goto p
al:bU= *_i32(a,uint32(c)+16)
an=bU+base.I32_wrap_i64(C)<<4
bV=int32(*_u8(a,uint32(an)+8))
if bV!=0{I=an
goto f
}
goto am
an:I=am
goto f
o:ar= *_i32(a,uint32(t)+12)
if ar!= -1{aq=ar
goto ag
}
goto an
ao:if k==0{goto ap
}
b4=27830836
b5= *(*int32)(unsafe.Add(a,_consts[14]))
aw=b5-1
*(*int32)(unsafe.Add(a,_consts[14]))=aw
ax= *_i32(a,uint32(l1)+36)
if aw==0{goto aq
}
ar:b6=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if b6!=1{b=ax
goto a
}
b7=Fn12112(m,l0,ax)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
b=b7
goto a
ah:if as==34{goto ao
}
bY= *_i32(a,uint32(l1)+12)
if k!=0{goto as
}
at=2
at: *_i32(a,uint32(l0+bY)+8)=at
b=l1+28
goto a
as:at=3
goto at
ai:b=l1+56
goto a
aj: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto ak
ap:b=l1+56
goto a
aq: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto ar
ae:J= *_i32(a,uint32(d))
ay=int32(*_u8(a,uint32(J)+16))
if ay!=6{goto au
}
f= *_i32(a,uint32(J)+8)
by= *_i64(a,uint32(f)+8)
if by==0{goto av
}
Z=by
aw:L= *_i32(a,uint32(c)+16)
cg= *_i32(a,uint32(c)+12)
aH= *_i32(a,uint32(L+(cg|base.I32_wrap_i64(Z))<<2))
if aH== -1{goto ax
}
N=aH+L
aI= *_i32(a,uint32(N)+24)
if aI==f{P=N
goto q
}
v=N
w=aI
ay:dF= *_i64(a,uint32(v)+16)
if dF!=Z{goto g
}
if w==0{goto g
}
aJ= *_i32(a,uint32(w)+16)
ch= *_i32(a,uint32(f)+16)
if aJ!=ch{goto g
}
ci=Fn37983(m,w+20,f+20,aJ)
a=m.M
if ci==0{P=v
goto q
}
g:aK= *_i32(a,uint32(v)+12)
if aK== -1{goto az
}
O=aK+L
aL= *_i32(a,uint32(O)+24)
if aL!=f{v=O
w=aL
goto ay
}
P=O
q:n=P
r:aM=int32(*_u8(a,uint32(l1)+27))
if aM!=18{goto aA
}
if n!=0{goto aB
}
ck=27830836
cl= *(*int32)(unsafe.Add(a,_consts[14]))
aO=cl-1
*(*int32)(unsafe.Add(a,_consts[14]))=aO
aP= *_i32(a,uint32(l1)+36)
if aO==0{goto aC
}
aD:cm=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if cm!=1{b=aP
goto a
}
cn=Fn12112(m,l0,aP)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
b=cn
goto a
aE:if l==0{goto aF
}
cz=27830836
cA= *(*int32)(unsafe.Add(a,_consts[14]))
aU=cA-1
*(*int32)(unsafe.Add(a,_consts[14]))=aU
aV= *_i32(a,uint32(l1)+36)
if aU==0{goto aG
}
aH:cB=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if cB!=1{b=aV
goto a
}
cC=Fn12112(m,l0,aV)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
b=cC
goto a
aI:if l!=0{goto aJ
}
cu=27830836
cv= *(*int32)(unsafe.Add(a,_consts[14]))
aS=cv-1
*(*int32)(unsafe.Add(a,_consts[14]))=aS
aT= *_i32(a,uint32(l1)+36)
if aS==0{goto aK
}
aL:cw=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if cw!=1{b=aT
goto a
}
cx=Fn12112(m,l0,aT)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
b=cx
goto a
au:if ay!=4{goto c
}
D= *_i64(a,uint32(J)+8)
az=0
ca=int32(*_u8(a,uint32(c)+8))
if ca&4!=0{goto aM
}
aB= *_i32(a,uint32(c)+16)
cd= *_i32(a,uint32(c)+12)
aC= *_i32(a,uint32(aB+(cd|base.I32_wrap_i64(D))<<2))
if aC== -1{K=az
goto h
}
aD=aC
aN:u=aD+aB
dC= *_i64(a,uint32(u)+16)
if dC!=D{goto s
}
ce= *_i32(a,uint32(u)+24)
if ce!=0{goto s
}
l=u
t:aF=int32(*_u8(a,uint32(l1)+27))
if aF==18{goto aI
}
if aF==34{goto aE
}
cf= *_i32(a,uint32(l1)+12)
if l!=0{goto aO
}
aG=2
aP: *_i32(a,uint32(l0+cf)+8)=aG
b=l1+28
goto a
h:l=K
goto t
aM:dB=int64(*_u32(a,uint32(c)+20))
if uint64(D)<uint64(dB){goto aQ
}
aR:l=0
goto t
aQ:cb= *_i32(a,uint32(c)+16)
aA=cb+base.I32_wrap_i64(D)<<4
cc=int32(*_u8(a,uint32(aA)+8))
if cc!=0{K=aA
goto h
}
goto aR
aS:K=az
goto h
s:aE= *_i32(a,uint32(u)+12)
if aE!= -1{aD=aE
goto aN
}
goto aS
aO:aG=3
goto aP
av:dD=Fn13772(m,f)
a=m.M
dE= *_i64(a,uint32(f)+8)
Z=dE
goto aw
ax:n=0
goto r
az:n=0
goto r
aT:if n==0{goto aU
}
cp=27830836
cq= *(*int32)(unsafe.Add(a,_consts[14]))
aQ=cq-1
*(*int32)(unsafe.Add(a,_consts[14]))=aQ
aR= *_i32(a,uint32(l1)+36)
if aQ==0{goto aV
}
aW:cr=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if cr!=1{b=aR
goto a
}
cs=Fn12112(m,l0,aR)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
b=cs
goto a
aA:if aM==34{goto aT
}
cj= *_i32(a,uint32(l1)+12)
if n!=0{goto aX
}
aN=2
aY: *_i32(a,uint32(l0+cj)+8)=aN
b=l1+28
goto a
aX:aN=3
goto aY
aB:b=l1+56
goto a
aC: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto aD
aU:b=l1+56
goto a
aV: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto aW
aJ:b=l1+56
goto a
aK: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto aL
aF:b=l1+56
goto a
aG: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto aH
z:if i!=0{goto aZ
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
cF= *(*int32)(unsafe.Add(a,_consts[0]))
if cF!=0{cG= *_i32(a,uint32(l0))
b=cG
goto a
}
aZ:o= *(*int32)(unsafe.Add(a,_consts[16]))
Q= *_i32(a,uint32(c)+16)
cH= *_i32(a,uint32(c)+12)
bz= *_i64(a,uint32(o)+8)
aW= *_i32(a,uint32(Q+(cH|base.I32_wrap_i64(bz))<<2))
if aW== -1{goto a0
}
R=aW+Q
aX= *_i32(a,uint32(R)+24)
if aX==o{T=R
goto u
}
x=R
y=aX
a1:dG= *_i64(a,uint32(x)+16)
if dG!=bz{goto i
}
if y==0{goto i
}
aY= *_i32(a,uint32(y)+16)
cI= *_i32(a,uint32(o)+16)
if aY!=cI{goto i
}
cJ=Fn37983(m,y+20,o+20,aY)
a=m.M
if cJ==0{T=x
goto u
}
i:aZ= *_i32(a,uint32(x)+12)
if aZ== -1{goto a2
}
S=aZ+Q
a0= *_i32(a,uint32(S)+24)
if a0!=o{x=S
y=a0
goto a1
}
T=S
u:p=T
v:a1=int32(*_u8(a,uint32(l1)+27))
if a1!=18{goto a3
}
if p!=0{goto a4
}
cL=27830836
cM= *(*int32)(unsafe.Add(a,_consts[14]))
a3=cM-1
*(*int32)(unsafe.Add(a,_consts[14]))=a3
a4= *_i32(a,uint32(l1)+36)
if a3==0{goto a5
}
a6:cN=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if cN!=1{b=a4
goto a
}
cO=Fn12112(m,l0,a4)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
b=cO
goto a
a0:p=0
goto v
a2:p=0
goto v
a7:if p==0{goto a8
}
cQ=27830836
cR= *(*int32)(unsafe.Add(a,_consts[14]))
a5=cR-1
*(*int32)(unsafe.Add(a,_consts[14]))=a5
a6= *_i32(a,uint32(l1)+36)
if a5==0{goto a9
}
ba:cS=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if cS!=1{b=a6
goto a
}
cT=Fn12112(m,l0,a6)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
b=cT
goto a
a3:if a1==34{goto a7
}
cK= *_i32(a,uint32(l1)+12)
if p!=0{goto bb
}
a2=2
bc: *_i32(a,uint32(l0+cK)+8)=a2
b=l1+28
goto a
bb:a2=3
goto bc
a4:b=l1+56
goto a
a5: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto a6
a8:b=l1+56
goto a
a9: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto ba
j: *_i32(a,uint32(l0))=l1
bl= *_i32(a,uint32(c)+20)
if bl==0{goto c
}
da= *_i32(a,uint32(c)+16)
B=da+24
bm=bl<<5
bd:db=int32(*_u8(a,uint32(B-16)))
if db==0{goto w
}
bn= *_i32(a,uint32(B))
*_i32(a,uint32(h))=bn
dc= *_i32(a,uint32(bn)+4)
if dc&64!=0{goto be
}
bo=262
bf: *_i32(a,uint32(h)+8)=bo
dd=Fn13685(m,bk,h)
a=m.M
de=m.ExcPending
if de!=0{goto b
}
if dd!=0{goto w
}
df= *(*int32)(unsafe.Add(a,_consts[0]))
if df!=0{goto bg
}
bp=int32(*_u8(a,uint32(l1)+27))
if bp==18{goto bh
}
if bp==34{goto bi
}
dm= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+dm)+8)=3
b=l1+28
goto a
A:dH=Fn13772(m,g)
a=m.M
dI= *_i64(a,uint32(g)+8)
aa=dI
goto B
C:q=0
goto l
E:q=0
goto l
bj:if q==0{goto bk
}
c5=27830836
c6= *(*int32)(unsafe.Add(a,_consts[14]))
bi=c6-1
*(*int32)(unsafe.Add(a,_consts[14]))=bi
bj= *_i32(a,uint32(l1)+36)
if bi==0{goto bl
}
bm:c7=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if c7!=1{b=bj
goto a
}
c8=Fn12112(m,l0,bj)
a=m.M
c9=m.ExcPending
if c9!=0{goto b
}
b=c8
goto a
F:if be==34{goto bj
}
cZ= *_i32(a,uint32(l1)+12)
if q!=0{goto bn
}
bf=2
bo: *_i32(a,uint32(l0+cZ)+8)=bf
b=l1+28
goto a
bn:bf=3
goto bo
G:b=l1+56
goto a
H: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto I
bk:b=l1+56
goto a
bl: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto bm
bh:b=l1+56
goto a
w:bs=32
bt=bm-bs
if bt!=0{B=B+bs
bm=bt
goto bd
}
goto c
be:bo=6
goto bf
bg:dg= *_i32(a,uint32(l0))
b=dg
goto a
bi:dh=27830836
di= *(*int32)(unsafe.Add(a,_consts[14]))
bq=di-1
*(*int32)(unsafe.Add(a,_consts[14]))=bq
br= *_i32(a,uint32(l1)+36)
if bq==0{goto bp
}
bq:dj=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if dj!=1{b=br
goto a
}
dk=Fn12112(m,l0,br)
a=m.M
dl=m.ExcPending
if dl!=0{goto b
}
b=dk
goto a
bp: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto bq
Y:dp= *_i32(a,uint32(l0))
b=dp
goto a
br:dv= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+dv)+8)=2
b=l1+28
goto a
Z:if bu!=34{goto br
}
b=l1+56
goto a
aa: *(*int32)(unsafe.Add(a,_consts[14]))=65536
m.Gophper.Yield(m)
a=m.M
goto ab
}
func Fn13487(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var am,c,an,H,ao,ap,aq,j,ar,n,o,as,p,I,at,J int32
var v,K,L,q,i,N,au,O,k,P,av,Q,w,R,l,b int32
var e,S,g,aw,x,ax,ay,az,aA,aB,aC,aD,aE,T,U,aF int32
var A,V,aG,aH,aI,aJ,aK,W,X,B,C,D,Y,r,Z,aL int32
var aM,aN,aO,aa,h,aP,aQ,aR,aS,aT,aU,aV,aW,ab,ac,aX int32
var aY,aZ,E,F,a0,a1,a2,a3,ad,ae,af,G,a4,a5,s,a6 int32
var a7,a8,d,f,a9,ba,bb,bc,ag,y,bd,ah,ai,aj,ak,be int32
var bf,bg,bh,bi,t,u,bj,al,bk,bl,bm,z int32
var bn,bo int64
_,_,_,_,_=ao,aM,aS,bb,bf
am=m.G0
c=am-16
m.G0=c
if uint32(l2)<=1{goto t
}
j=Fn11462(m,(l2+28)&-8)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(j)+16)=l2
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
n=j+20
if l2!=0{goto u
}
v: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=j
o=l2+n
as=0
*_u8(a,uint32(o))=uint8(as)
p= *(*int32)(unsafe.Add(a,_consts[17]))
if l2&1!=0{goto w
}
K=p
L=n
x:q=K
i=L
y:N=int32(*_u8(a,uint32(i)))
switch N-10{case 0:goto i
case 1,2:k=q
goto c
case 3:goto z
default:}
if N!=92{k=q
goto c
}
l=i
j:if uint32(o)<=uint32(l){goto A
}
b=l
e=l
B:S=int32(*_u8(a,uint32(e)))
if S==92{goto C
}
*_u8(a,uint32(b))=uint8(S)
d=e
f=b+1
a:a9=int32(*_u8(a,uint32(d)))
switch a9-10{case 0:goto k
default:case 3:goto D
}
l:ag=d+1
if uint32(ag)<uint32(o){b=f
e=ag
goto B
}
y=f
m:bd=0
*_u8(a,uint32(y))=uint8(bd)
ah= *_i32(a,uint32(l0))
*_i32(a,uint32(ah)+16)=y-ah-20
g:ai= *(*int32)(unsafe.Add(a,_consts[18]))
if ai==0{goto E
}
aj=0
*_i32(a,uint32(c)+12)=aj
ak= *_i32(a,uint32(l0))
be= *_i32(a,uint32(ak)+16)
bf=m.T0[ai].(func(*base.Module,int32,int32,int32,int32)int32)(m,c+8,c+12,ak+20,be)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
Fn13803(m,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
bi= *_i32(a,uint32(c)+8)
t= *_i32(a,uint32(c)+12)
u=Fn11462(m,(t+28)&-8)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
al=u+20
if t!=0{goto F
}
G: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=u
bk=0
*_u8(a,uint32(t+al))=uint8(bk)
bl= *_i32(a,uint32(c)+8)
Fn11415(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
z=aj
h:m.G0=c+16
return z
t:if l2==0{goto H
}
H=int32(*_u8(a,uint32(l1)))
switch H-10{case 0,3:goto I
default:}
J:aq= *_i32(a,uint32(H<<2)+uint32(_consts[19]))
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=aq
goto g
H: *_i32(a,uint32(l0)+8)=6
an= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(l0))=an
goto g
I:ao=28088592
ap= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[17]))=ap+1
goto J
b:return 0
u:base.MemoryCopy(m,n,l1,l2)
goto v
w:I=int32(*_u8(a,uint32(n)))
switch I-10{case 0:goto n
case 1,2:v=p
goto d
case 3:goto K
default:}
if I!=92{v=p
goto d
}
l=n
goto j
d:K=v
L=j+21
goto x
n:J=p+1
*(*int32)(unsafe.Add(a,_consts[17]))=J
v=J
goto d
K:at=int32(*_u8(a,uint32(j)+21))
if at==10{v=p
goto d
}
goto n
c:P=int32(*_u8(a,uint32(i+1)))
switch P-10{case 0:goto o
case 1,2:w=k
goto e
case 3:goto L
default:}
if P!=92{w=k
goto e
}
l=i+1
goto j
i:O=q+1
*(*int32)(unsafe.Add(a,_consts[17]))=O
k=O
goto c
z:au=int32(*_u8(a,uint32(i+1)))
if au==10{k=q
goto c
}
goto i
e:R=i+2
if R!=o{q=w
i=R
goto y
}
goto g
o:Q=k+1
*(*int32)(unsafe.Add(a,_consts[17]))=Q
w=Q
goto e
L:av=int32(*_u8(a,uint32(i+2)))
if av==10{w=k
goto e
}
goto o
A:y=l
goto m
C:g=e+1
if uint32(o)<=uint32(g){goto M
}
x=int32(*_u8(a,uint32(g)))
switch x-34{case 0,62:goto N
default:case 2,58:goto p
case 54,86:goto O
case 67:goto P
case 68:goto Q
case 76:goto R
case 80:goto S
case 82:goto T
case 83:goto U
case 84:goto V
}
if x&248==48{goto W
}
a7=92
*_u8(a,uint32(b))=uint8(a7)
a8=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(b)+1)=uint8(a8)
d=g
f=b+2
goto a
M:aw=92
*_u8(a,uint32(b))=uint8(aw)
y=b+1
goto m
U:aJ=int32(*_u8(a,uint32(e)+2))
if aJ!=123{goto X
}
W=e+3
X=int32(*_u8(a,uint32(e)+3))
if X!=125{goto Y
}
r=W
Z=0
Z:if Z!=0{goto aa
}
ab:aL= *(*int32)(unsafe.Add(a,_consts[20]))
aM=Fn11970(m,aL,8988845,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
Fn13803(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(l0)+8)=0
z= -1
goto h
O:T=int32(*_u8(a,uint32(e)+2))
if uint32((T-48)&255)<10{goto q
}
switch T&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto q
default:}
aH=92
*_u8(a,uint32(b))=uint8(aH)
aI=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(b)+1)=uint8(aI)
d=g
f=b+2
goto a
p: *_u8(a,uint32(b))=uint8(x)
d=g
f=b+1
goto a
N:if x==l3&255{goto p
}
aD=92
*_u8(a,uint32(b))=uint8(aD)
aE=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(b)+1)=uint8(aE)
d=g
f=b+2
goto a
P:aC=27
*_u8(a,uint32(b))=uint8(aC)
d=g
f=b+1
goto a
V:aB=11
*_u8(a,uint32(b))=uint8(aB)
d=g
f=b+1
goto a
Q:aA=12
*_u8(a,uint32(b))=uint8(aA)
d=g
f=b+1
goto a
T:az=9
*_u8(a,uint32(b))=uint8(az)
d=g
f=b+1
goto a
S:ay=13
*_u8(a,uint32(b))=uint8(ay)
d=g
f=b+1
goto a
R:ax=10
*_u8(a,uint32(b))=uint8(ax)
d=g
f=b+1
goto a
q:U=0
*_u8(a,uint32(c)+14)=uint8(U)
*_u16(a,uint32(c)+12)=uint16(U)
aF=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(c)+12)=uint8(aF)
A=int32(*_u8(a,uint32(e)+3))
if uint32((A-48)&255)<10{goto r
}
switch A&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto r
default:V=e+2
}
ac:bn=Fn37979(m,c+12,0,16)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
*_u8(a,uint32(b))=uint8(bn)
d=V
f=b+1
goto a
r: *_u8(a,uint32(c)+13)=uint8(A)
V=e+3
goto ac
X:aK=30044
*_u16(a,uint32(b))=uint16(aK)
d=g
f=b+2
goto a
aa:aa=0
*(*int32)(unsafe.Add(a,_consts[21]))=aa
h=Fn37980(m,W,aa,16)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if uint32(h)<=1114111{goto ad
}
ae:aR= *(*int32)(unsafe.Add(a,_consts[20]))
aS=Fn11970(m,aR,8959127,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
Fn13803(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(l0)+8)=0
z= -1
goto h
Y:B= -1
C=X
af:if uint32((C-48)&255)<10{goto s
}
switch C&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto s
default:goto ab
}
ag:r=D+e+4
Z=base.B2i32(uint32(D)<4294967293)
goto Z
s:D=B+1
Y=int32(*_u8(a,uint32(B+e+5)))
if Y!=125{B=D
C=Y
goto af
}
goto ag
ah:if uint32(h)<=127{goto ai
}
if uint32(h)<=2047{goto aj
}
if uint32(h)<=65535{goto ak
}
E=63
F=128
a0=h&E|F
*_u8(a,uint32(b)+3)=uint8(a0)
a1=int32(uint32(h)>>18)|240
*_u8(a,uint32(b))=uint8(a1)
a2=int32(uint32(h)>>6)&E|F
*_u8(a,uint32(b)+2)=uint8(a2)
a3=int32(uint32(h)>>12)&E|F
*_u8(a,uint32(b)+1)=uint8(a3)
d=r
f=b+4
goto a
ad:aQ= *(*int32)(unsafe.Add(a,_consts[21]))
if aQ==0{goto ah
}
goto ae
ai: *_u8(a,uint32(b))=uint8(h)
d=r
f=b+1
goto a
aj:aV=h&63|128
*_u8(a,uint32(b)+1)=uint8(aV)
aW=int32(uint32(h)>>6)|192
*_u8(a,uint32(b))=uint8(aW)
d=r
f=b+2
goto a
ak:ab=63
ac=128
aX=h&ab|ac
*_u8(a,uint32(b)+2)=uint8(aX)
aY=int32(uint32(h)>>12)|224
*_u8(a,uint32(b))=uint8(aY)
aZ=int32(uint32(h)>>6)&ab|ac
*_u8(a,uint32(b)+1)=uint8(aZ)
d=r
f=b+3
goto a
W: *_i32(a,uint32(c)+12)=0
ad=int32(*_i8(a,uint32(e)+1))
*_u8(a,uint32(c)+12)=uint8(ad)
ae=int32(*_u8(a,uint32(e)+2))
if ae&248!=48{s=g
goto f
}
*_u8(a,uint32(c)+13)=uint8(ae)
af=int32(*_u8(a,uint32(e)+3))
if af&248!=48{goto al
}
G=e+3
*_u8(a,uint32(c)+14)=uint8(af)
if ad<52{s=G
goto f
}
a4=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if a4&1!=0{s=G
goto f
}
*_i32(a,uint32(c))=c+12
Fn13870(m,128,9372141,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
s=G
f:bo=Fn37979(m,c+12,0,8)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
*_u8(a,uint32(b))=uint8(bo)
d=s
f=b+1
goto a
al:s=e+2
goto f
k:bb=28088592
bc= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[17]))=bc+1
goto l
D:ba=int32(*_u8(a,uint32(d)+1))
if ba==10{goto l
}
goto k
E:z=0
goto h
F:base.MemoryCopy(m,al,bi,t)
goto G
}
func Fn13588(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bI,bJ,bK,b,i,bL,bM,bN,bO,aK,U,bP,aL,V,aM,w int32
var x,aN,bQ,bR,aO,W,aP,X,y,bS,bT,r,p,aQ,aR,Y int32
var Z,aa,bU,aS,ab,e,bV,z,aT,A,aU,ac,bW,bX,o,ad int32
var bY,bZ,ae,aV,aW,B,aX,C,af,aY,h,D,b0,b1,ag,aZ int32
var j,a0,E,ah,a1,b2,b3,F,G,ai,b4,a2,aj,ak,al,a3 int32
var a4,a5,am,a6,an,b5,k,b6,b7,b8,a7,b9,ca,cb,a8,cc int32
var cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,H,cn,t,u,co,cp int32
var a9,cq,ba,bb,I,ao,ap,aq,cr,bc,ar,bd,J,K,be,cs int32
var ct,bf,as,bg,at,s,cu,cv,q,bh,cw,cx,bi,cy,cz,bj int32
var L,N,au,cA,cB,cC,cD,cE,O,cF,cG,cH,cI,cJ,cK,cL int32
var cM,cN,l,cO,cP,cQ,cR,cS,bk,bl,cT,bm,cU,av,cV,cW int32
var bn,cX,aw,ax,cY,bo,ay,bp,P,Q,bq,cZ,c0,br,az,bs int32
var aA,R,bt,f,bu,c1,bv,bw,aB,c2,c3,c4,c5,c6,c7,c8 int32
var c9,da,db,aC,dc,dd,de,bx,df,dg,g,by,dh,di,bz,bA int32
var aD,dj,dk,dl,dm,dn,do,dp,dq,dr,n,ds,d,dt,du,bB int32
var dv,dw,dx,S,aE,dy,dz,v,dA,dB,dC,T,dD,bC,dE,dF int32
var dG,dH,dI,c int32
var bD,dJ,dK,aF,dL,dM,dN,bE,dO,dP,aG,dQ,dR,bF,dS,dT int64
var aH,dU,dV,dW,dX,dY int64
var aI,dZ,bG,aJ,d0,bH float64
_,_,_=dJ,dO,dS
bI=m.G0
bJ=m.G4
if bI-bJ<65536{goto M
}
bK=m.G0
b=bK-48
m.G0=b
i= *_i32(a,uint32(l0)+16)
if l3==0{goto y
}
bL= *_i32(a,uint32(l3))
if i!=bL{goto y
}
bM= *_i32(a,uint32(l3)+4)
bN= *_i32(a,uint32(l3)+8)
j=bM
a0=bN
N:if 16<=j{t=j
goto f
}
if j<0{goto O
}
if j==0{goto g
}
k=a0
z:if l2==2{goto P
}
b8= *_i32(a,uint32(k)+36)
a7= *_i32(a,uint32(b8))
if a7==0{goto Q
}
ce=Fn13555(m,k,l1,a7,l0,b+32)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{goto R
}
if l2==1{goto S
}
ck=int32(*_u8(a,uint32(b)+40))
switch ck-1{case 0:H=0
goto n
default:case 9:goto T
}
H=1
n:Fn13803(m,b+32)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
c=H
b:m.G0=b+48
return c
M:base.Wasm_trap_unreachable()
for{}
o:aE=0
dy= *_i32(a,uint32(l0)+12)
if uint32(dy)<1073741824{c=aE
goto b
}
if S!=0{goto U
}
V:v=Fn13494(m,l0)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if v==0{c=aE
goto b
}
dB= *_i32(a,uint32(v)+16)
dC= *_i32(a,uint32(dB)+252)
if dC==0{goto A
}
T=Fn13551(m,v,l1)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
bC= *_i32(a,uint32(T))
if bC&8!=0{goto A
}
*_i32(a,uint32(T))=bC|8
dE=Fn13588(m,v,l1,l2,l3)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(T))
*_i32(a,uint32(T))=dG& -9
c=dE
goto b
B:cA= *_i32(a,uint32(l0)+12)
if cA&-1073741824!=1073741824{goto p
}
cB=int32(*_u8(a,uint32(l0)+15))
if cB&64!=0{goto W
}
O=l0
X:cF= *_i32(a,uint32(O)+16)
cG=int32(*_u8(a,uint32(cF)+19))
if cG&64==0{goto p
}
cH=Fn13551(m,O,l1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=int32(*_u8(a,uint32(cH)))
if cJ&8==0{goto p
}
cK=Fn13588(m,O,l1,l2,l3)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
c=cK
goto b
h:N=L
au=0
goto B
e:bh=1
if l2==bh{goto Y
}
if 0<l2{c=bh
goto b
}
bi=int32(*_u8(a,uint32(q)+8))
if bi==10{goto Z
}
bj=bi
aa:c=base.B2i32(bj&255!=1)
goto b
q:bE= *_i64(a,uint32(l1)+8)
if bE==0{goto ab
}
aG=bE
ac:aq= *_i32(a,uint32(I)+16)
cr= *_i32(a,uint32(I)+12)
bc= *_i32(a,uint32(aq+(cr|base.I32_wrap_i64(aG))<<2))
if bc== -1{goto ad
}
ar=bc+aq
bd= *_i32(a,uint32(ar)+24)
if bd==l1{at=ar
goto C
}
J=ar
K=bd
ae:dQ= *_i64(a,uint32(J)+16)
if dQ!=aG{goto r
}
if K==0{goto r
}
be= *_i32(a,uint32(K)+16)
cs= *_i32(a,uint32(l1)+16)
if be!=cs{goto r
}
ct=Fn37983(m,K+20,l1+20,be)
a=m.M
if ct==0{at=J
goto C
}
r:bf= *_i32(a,uint32(J)+12)
if bf== -1{goto af
}
as=bf+aq
bg= *_i32(a,uint32(as)+24)
if bg!=l1{J=as
K=bg
goto ae
}
at=as
C:s=at
D:if s==0{L=ao
goto h
}
if l3==0{q=s
goto e
}
cu= *_i32(a,uint32(ap))
cv= *_i32(a,uint32(cu)+16)
*_i32(a,uint32(l3)+4)=cv-s-2
q=s
goto e
s:ba= -1
bb= *_i32(a,uint32(l0)+24)
if bb==0{L=ba
goto h
}
I=bb
ao=ba
ap=l0+24
goto q
t:if l3==0{goto s
}
*_i64(a,uint32(l3)+4)=4294967295
*_i32(a,uint32(l3))=i
goto s
g:a9=0
cq= *(*int32)(unsafe.Add(a,_consts[0]))
if cq==a9{L=a9
goto h
}
c=0
goto b
f:u=l0+t
co=int32(*_u8(a,uint32(u)+8))
if co!=0{q=u
goto e
}
cp=int32(*_u8(a,uint32(u)+12))
if cp&1==0{N=t
au=u
goto B
}
S=u
goto o
y:bO= *_i32(a,uint32(i)+128)
if bO!=0{goto ag
}
ah:bS=int32(*_u8(a,uint32(l1)+20))
if bS!=0{goto t
}
bT= *_i32(a,uint32(l1)+16)
if bT!=0{goto g
}
goto t
ai:r= *_i32(a,uint32(y))
p= *_i32(a,uint32(r)+4)
if p&14==0{goto u
}
aQ= *(*int32)(unsafe.Add(a,_consts[23]))
if aQ==0{goto aj
}
e=aQ
ak:bV= *_i32(a,uint32(r)+20)
if bV==e{goto u
}
if p&8!=0{goto al
}
am:if p&4!=0{goto an
}
bZ= *_i32(a,uint32(r)+32)
ae= *_i32(a,uint32(bZ)+20)
if e==0{goto ao
}
aV=1
if ae==e{af=aV
goto E
}
aW=ae
ap:B= *_i32(a,uint32(aW)+8)
if B!=0{goto aq
}
ar:if B!=0{af=aV
goto E
}
aX=e
as:C= *_i32(a,uint32(aX)+8)
if ae!=C{goto at
}
au:af=base.B2i32(C!=0)
E:aY=af
av:if aY==0{goto g
}
h=r
D=p
v:if D&16!=0{goto s
}
b0= *_i32(a,uint32(h)+36)
if b0!=0{goto aw
}
b1= *_i32(a,uint32(h)+28)
if b1&33554431!=0{goto ax
}
ag=0
ay:aZ= *_i32(a,uint32(h))
if l3!=0{goto az
}
aA:j=aZ
a0=ag
goto N
ag:aK=i+104
bD= *_i64(a,uint32(l1)+8)
if bD==0{goto aB
}
aF=bD
aC:U= *_i32(a,uint32(aK)+16)
bP= *_i32(a,uint32(aK)+12)
aL= *_i32(a,uint32(U+(bP|base.I32_wrap_i64(aF))<<2))
if aL== -1{goto aD
}
V=aL+U
aM= *_i32(a,uint32(V)+24)
if aM==l1{X=V
goto F
}
w=V
x=aM
aE:dL= *_i64(a,uint32(w)+16)
if dL!=aF{goto w
}
if x==0{goto w
}
aN= *_i32(a,uint32(x)+16)
bQ= *_i32(a,uint32(l1)+16)
if aN!=bQ{goto w
}
bR=Fn37983(m,x+20,l1+20,aN)
a=m.M
if bR==0{X=w
goto F
}
w:aO= *_i32(a,uint32(w)+12)
if aO== -1{goto aF
}
W=aO+U
aP= *_i32(a,uint32(W)+24)
if aP!=l1{w=W
x=aP
goto aE
}
X=W
F:y=X
G:if y!=0{goto ai
}
goto ah
aB:dJ=Fn13772(m,l1)
a=m.M
dK= *_i64(a,uint32(l1)+8)
aF=dK
goto aC
aD:y=0
goto G
aF:y=0
goto G
u:h=r
D=p
goto v
aj:aR= *(*int32)(unsafe.Add(a,_consts[24]))
if aR!=0{goto aG
}
aH:ab=0
H:e=ab
goto ak
aG:Y=aR
aI:Z= *_i32(a,uint32(Y)+12)
if Z!=0{goto aJ
}
aK:aS= *_i32(a,uint32(Y)+32)
if aS!=0{Y=aS
goto aI
}
goto aH
aJ:aa= *_i32(a,uint32(Z)+12)
bU=int32(*_u8(a,uint32(Z)))
if bU!=1{ab=aa
goto H
}
if aa!=0{ab=aa
goto H
}
goto aK
al:z=0
if e==z{o=z
goto i
}
if e==i{o=z
goto i
}
aT=i
aL:A= *_i32(a,uint32(aT)+8)
if A!=0{goto aM
}
aN:if A==0{o=z
goto i
}
aU=Fn13325(m,e+104,l1)
a=m.M
if aU==0{goto I
}
ac= *_i32(a,uint32(aU))
bW=int32(*_u8(a,uint32(ac)+4))
if bW&4==0{goto I
}
bX= *_i32(a,uint32(ac)+20)
if bX==e{o=ac
goto i
}
I:o=0
i:if o!=0{goto aO
}
aP:if p&1!=0{goto u
}
goto am
aM:if e!=A{aT=A
goto aL
}
goto aN
aO:ad= *_i32(a,uint32(o)+4)
if p&16!=0{h=o
D=ad
goto v
}
if ad&16==0{h=o
D=ad
goto v
}
goto aP
an:bY= *_i32(a,uint32(r)+20)
if bY!=i{goto t
}
goto g
ao:aY=0
goto av
aq:if e!=B{aW=B
goto ap
}
goto ar
at:if C!=0{aX=C
goto as
}
goto au
aw:if l3==0{k=h
goto z
}
*_i32(a,uint32(l3)+8)=h
*_i32(a,uint32(l3)+4)=1
*_i32(a,uint32(l3))=i
k=h
goto z
ax:ag=h
goto ay
az: *_i32(a,uint32(l3)+8)=ag
*_i32(a,uint32(l3)+4)=aZ
*_i32(a,uint32(l3))=i
goto aA
O:E= *_i32(a,uint32(l0)+24)
if E==0{L=j
goto h
}
ah=l0+24
if j== -1{goto aQ
}
a1= -2-j
b2= *_i32(a,uint32(E)+20)
if uint32(b2<<5)<=uint32(a1){goto j
}
b3= *_i32(a,uint32(E)+16)
F=b3+a1
G= *_i32(a,uint32(F)+24)
if G==l1{q=F
goto e
}
if G==0{goto j
}
dM= *_i64(a,uint32(F)+16)
dN= *_i64(a,uint32(l1)+8)
if dM!=dN{goto j
}
ai= *_i32(a,uint32(G)+16)
b4= *_i32(a,uint32(l1)+16)
if ai!=b4{goto j
}
a2=20
aj=0
if ai==aj{an=aj
goto J
}
ak=G+a2
al=l1+a2
a3=ai
aR:a4=int32(*_u8(a,uint32(ak)))
a5=int32(*_u8(a,uint32(al)))
if a4==a5{goto aS
}
an=a4-a5
J:if an==0{q=F
goto e
}
j: *_i32(a,uint32(l3)+4)= -1
b5= *_i32(a,uint32(ah))
I=b5
ao=j
ap=ah
goto q
aQ:I=E
ao= -1
ap=ah
goto q
aS:am=1
a6=a3-am
if a6!=0{ak=ak+am
al=al+am
a3=a6
goto aR
}
an=aj
goto J
P:b6=int32(*_u8(a,uint32(k)+5))
if b6&2!=0{c=1
goto b
}
b7= *_i32(a,uint32(k))
t=b7
goto f
Q:b9=int32(*_u8(a,uint32(k)+5))
if b9&2==0{cd= *_i32(a,uint32(k))
t=cd
goto f
}
ca= *_i32(a,uint32(l0)+16)
cb= *_i32(a,uint32(ca)+4)
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=cb
a8=0
Fn13876(m,a8,9199696,b)
a=m.M
cc=m.ExcPending
if cc==0{c=a8
goto b
}
a:return 0
R:cg= *(*int32)(unsafe.Add(a,_consts[0]))
if cg!=0{c=0
goto b
}
ch= *_i32(a,uint32(k))
t=ch
goto f
S:ci=Fn13668(m,b+32)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
H=ci
goto n
T:cl= *_i32(a,uint32(b)+32)
cm=int32(*_u8(a,uint32(cl)+16))
H=base.B2i32(cm!=1)
goto n
ab:dO=Fn13772(m,l1)
a=m.M
dP= *_i64(a,uint32(l1)+8)
aG=dP
goto ac
ad:s=0
goto D
af:s=0
goto D
Y:cw=Fn13668(m,q)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
c=cw
goto b
Z:cy= *_i32(a,uint32(q))
cz=int32(*_u8(a,uint32(cy)+16))
bj=cz
goto aa
p:cM= *_i32(a,uint32(l0)+16)
cN= *_i32(a,uint32(cM)+252)
if cN==0{S=au
goto o
}
if l2==2{c=0
goto b
}
l=Fn13551(m,l0,l1)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=int32(*_u8(a,uint32(l)))
if cP&8!=0{S=au
goto o
}
cQ= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=cQ+1
cR= *_i32(a,uint32(l))
*_i32(a,uint32(l))=cR|8
*_i32(a,uint32(b)+32)=l1
cS= *_i32(a,uint32(l1)+4)
if cS&64!=0{goto aT
}
bk=262
aU: *_i32(a,uint32(b)+40)=bk
bl= *_i32(a,uint32(l0)+16)
cT= *_i32(a,uint32(bl)+252)
bm=0
Fn12023(m,cT,l0,bl,b+16,1,b+32,bm,bm)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
av=Fn13668(m,b+16)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn13803(m,b+16)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if l2!=1{d=av
goto c
}
if av==0{d=av
goto c
}
if 16<=N{goto aV
}
if 0<=N{goto k
}
aw= *_i32(a,uint32(l0)+24)
if aw==0{goto k
}
bF= *_i64(a,uint32(l1)+8)
if bF==0{goto aW
}
aH=bF
aX:ax= *_i32(a,uint32(aw)+16)
cY= *_i32(a,uint32(aw)+12)
bo= *_i32(a,uint32(ax+(cY|base.I32_wrap_i64(aH))<<2))
if bo== -1{goto aY
}
ay=bo+ax
bp= *_i32(a,uint32(ay)+24)
if bp==l1{aA=ay
goto K
}
P=ay
Q=bp
aZ:dU= *_i64(a,uint32(P)+16)
if dU!=aH{goto x
}
if Q==0{goto x
}
bq= *_i32(a,uint32(Q)+16)
cZ= *_i32(a,uint32(l1)+16)
if bq!=cZ{goto x
}
c0=Fn37983(m,Q+20,l1+20,bq)
a=m.M
if c0==0{aA=P
goto K
}
x:br= *_i32(a,uint32(P)+12)
if br== -1{goto a0
}
az=br+ax
bs= *_i32(a,uint32(az)+24)
if bs!=l1{P=az
Q=bs
goto aZ
}
aA=az
K:R=aA
L:if R==0{goto k
}
bt=R
a1:f=bt
a2:bu=int32(*_u8(a,uint32(f)+8))
if bu!=10{goto a3
}
db= *_i32(a,uint32(f))
f=db+8
goto a2
W:dR=int64(*_u32(a,uint32(l0)+8))
cC=Fn13327(m,28089768,dR)
a=m.M
cD= *_i32(a,uint32(cC))
cE= *_i32(a,uint32(cD))
O=cE
goto X
aT:bk=6
goto aU
c:dt= *_i32(a,uint32(l))
*_i32(a,uint32(l))=dt& -9
du= *_i32(a,uint32(l0))
bB=du-1
*_i32(a,uint32(l0))=bB
if bB==0{goto a4
}
dw= *_i32(a,uint32(l0)+4)
if dw&-1008!=0{c=d
goto b
}
Fn13207(m,l0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
c=d
goto b
k:aC=0
dc= *(*int32)(unsafe.Add(a,_consts[0]))
if dc!=0{d=aC
goto c
}
dd= *_i32(a,uint32(l0)+16)
de= *_i32(a,uint32(dd)+240)
if de==0{d=aC
goto c
}
bx= *_i32(a,uint32(l))
if bx&1!=0{d=aC
goto c
}
*_i32(a,uint32(l))=bx|1
Fn13556(m,l0,l1,b+16)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(l))
*_i32(a,uint32(l))=dg& -2
g=b+16
a5:by=int32(*_u8(a,uint32(g)+8))
if base.B2i32(by!=10)==0{goto a6
}
switch by-3{case 0:goto l
case 1:goto a7
case 2:goto a8
case 3:goto a9
case 4:goto ba
case 5:goto bb
case 6:goto bc
default:}
bd:n=0
d:Fn13803(m,b+16)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
d=n
goto c
aV:bn=l0+N
cX=int32(*_u8(a,uint32(bn)+8))
if cX!=0{bt=bn
goto a1
}
goto k
aW:dS=Fn13772(m,l1)
a=m.M
dT= *_i64(a,uint32(l1)+8)
aH=dT
goto aX
aY:R=0
goto L
a0:R=0
goto L
a3:switch bu-3{case 0:goto m
case 1:goto be
case 2:goto bf
case 3:goto bg
case 4:goto bh
case 5:goto bi
case 6:goto bj
default:}
bk:d=0
goto c
bj:da= *_i32(a,uint32(f))
dW= *_i64(a,uint32(da)+8)
d=base.B2i32(dW!=0)
goto c
bi:c5= *_i32(a,uint32(f))
c6= *_i32(a,uint32(c5)+20)
c7= *_i32(a,uint32(c6)+72)
if c7==3658{goto bl
}
c8=Fn13669(m,f)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
d=c8
goto c
bh:c3= *_i32(a,uint32(f))
c4= *_i32(a,uint32(c3)+24)
d=base.B2i32(c4!=0)
goto c
m:d=1
goto c
bg:bv= *_i32(a,uint32(f))
bw= *_i32(a,uint32(bv)+16)
if 1<uint32(bw){goto m
}
aB=0
if bw==aB{d=aB
goto c
}
c2=int32(*_u8(a,uint32(bv)+20))
if c2==48{d=aB
goto c
}
goto m
bf:aI= *_f64(a,uint32(f))
if base.F64_ne(aI,aI)!=0{goto bm
}
bG=aI
bn:if base.F64_ne(bG,float64(0))!=0{goto m
}
goto bk
be:dV= *_i64(a,uint32(f))
d=base.B2i32(dV!=0)
goto c
bm:Fn13644(m,18)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
dZ= *_f64(a,uint32(f))
bG=dZ
goto bn
bl:d=1
goto c
a6:dh= *_i32(a,uint32(g))
g=dh+8
goto a5
bc:dr= *_i32(a,uint32(g))
dY= *_i64(a,uint32(dr)+8)
n=base.B2i32(dY!=0)
goto d
bb:dm= *_i32(a,uint32(g))
dn= *_i32(a,uint32(dm)+20)
do= *_i32(a,uint32(dn)+72)
if do==3658{goto bo
}
dp=Fn13669(m,g)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
n=dp
goto d
ba:dk= *_i32(a,uint32(g))
dl= *_i32(a,uint32(dk)+24)
n=base.B2i32(dl!=0)
goto d
l:n=1
goto d
a9:bz= *_i32(a,uint32(g))
bA= *_i32(a,uint32(bz)+16)
if 1<uint32(bA){goto l
}
aD=0
if bA==aD{n=aD
goto d
}
dj=int32(*_u8(a,uint32(bz)+20))
if dj==48{n=aD
goto d
}
goto l
a8:aJ= *_f64(a,uint32(g))
if base.F64_ne(aJ,aJ)!=0{goto bp
}
bH=aJ
bq:if base.F64_ne(bH,float64(0))!=0{goto l
}
goto bd
a7:dX= *_i64(a,uint32(g))
n=base.B2i32(dX!=0)
goto d
bp:Fn13644(m,18)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
d0= *_f64(a,uint32(g))
bH=d0
goto bq
bo:n=1
goto d
a4:Fn13596(m,l0)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
c=d
goto b
U:dz=int32(*_u8(a,uint32(S)+12))
if dz&4==0{c=aE
goto b
}
goto V
A:dH=Fn13588(m,v,l1,l2,l3)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
c=dH
goto b
}
func Fn14228(m*base.Module,l0 int32){a:=m.M
var L,N,O,P,j,Q,e,f,s,b,t,g,R,k,l,S int32
var T,u,v,w,x,y,z,A,U,V,h,n,W,c,B,i int32
var X,o,p,Y,Z,C,D,E,q,aa,F,ab,d,ac,G,ad int32
var r,H,ae,I,J,K,af int32
var ag,ah int64
L=m.G0
N=m.G4
if L-N<65536{goto e
}
O=m.G0
m.G0=O-32
Fn14231(m,l0,0)
a=m.M
P=int32(*_u8(a,uint32(l0)+12))
if P!=0{goto a
}
j= -1
f:Q= *_i32(a,uint32(l0)+4)
e=Q
g:f=int32(*_u8(a,uint32(e)))
if base.B2i32(f!=32)&base.B2i32(f!=9)==0{goto h
}
if f!=63{r=j
goto i
}
*_i32(a,uint32(l0)+4)=e+1
b= *_i32(a,uint32(l0))
t= *_i32(a,uint32(b))
g= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(b)+8)
if g==R{goto j
}
u=t
v=g
k:w=v<<4+u
*_i64(a,uint32(w))=16
*_i64(a,uint32(w)+8)=0
x= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=x+1
y=x
l:z= *_i32(a,uint32(l0)+8)
if 63<z{goto c
}
A=1
*_i32(a,uint32(l0)+8)=z+A
Fn14228(m,l0)
a=m.M
U= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=U-A
V= *_i32(a,uint32(l0)+4)
h=V
m:n=int32(*_u8(a,uint32(h)))
if n==9{goto d
}
if n==32{goto d
}
if n!=58{goto c
}
*_i32(a,uint32(l0)+4)=h+1
W=int32(*_u8(a,uint32(l0)+12))
if W!=0{goto n
}
c= *_i32(a,uint32(l0))
B= *_i32(a,uint32(c))
i= *_i32(a,uint32(c)+4)
X= *_i32(a,uint32(c)+8)
if i==X{goto o
}
C=B
D=i
p:E=D<<4+C
*_i64(a,uint32(E))=15
*_i64(a,uint32(E)+8)=base.I64_extend_i32_u(j)
q= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=q+1
aa=int32(*_u8(a,uint32(l0)+12))
if aa!=0{d=q
goto b
}
F= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(F))
ag=int64(*_u32(a,uint32(F)+4))
*_i64(a,uint32(ab+y<<4)+8)=ag
d=q
b:Fn14231(m,l0,0)
a=m.M
ac=int32(*_u8(a,uint32(l0)+12))
if ac!=1{j=d
goto f
}
r=d
i:if f==63{goto a
}
if r== -1{goto a
}
H= *_i32(a,uint32(l0))
ah=int64(*_u32(a,uint32(H)+4))
ae= *_i32(a,uint32(H))
I=r
q:J=ae+I<<4
K= *_i32(a,uint32(J)+8)
*_i64(a,uint32(J)+8)=ah
if K!= -1{I=K
goto q
}
a:af=m.G0
m.G0=af+32
return
e:base.Wasm_trap_unreachable()
for{}
r:ad=1
*_u8(a,uint32(l0)+12)=uint8(ad)
goto a
h:s=e+1
*_i32(a,uint32(l0)+4)=s
e=s
goto g
j:if g!=0{goto s
}
k=32
t:l=Fn38025(m,t,k<<4)
a=m.M
if l==0{goto u
}
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b))=l
T= *_i32(a,uint32(b)+4)
u=l
v=T
goto k
s:k=g<<1
goto t
u:S=1
*_u8(a,uint32(l0)+12)=uint8(S)
y=0
goto l
c:goto r
d:G=h+1
*_i32(a,uint32(l0)+4)=G
h=G
goto m
n:d=0
goto b
o:if i!=0{goto v
}
o=32
w:p=Fn38025(m,B,o<<4)
a=m.M
if p==0{goto x
}
*_i32(a,uint32(c)+8)=o
*_i32(a,uint32(c))=p
Z= *_i32(a,uint32(c)+4)
C=p
D=Z
goto p
v:o=i<<1
goto w
x:Y=1
*_u8(a,uint32(l0)+12)=uint8(Y)
d=0
goto b
}
func Fn14231(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,aR,aS,aT,aU,b,p,q,Z,aa,ab,l,ac,aV,aW,c int32
var ad,r,aX,z,A,aY,aZ,ae,af,ag,a0,ah,B,a1,a2,s int32
var ai,aj,a3,a4,C,a5,i,D,a6,a7,E,j,ak,al,F,am int32
var an,G,k,H,n,ao,I,ap,aq,t,u,ar,as,a8,at,au int32
var av,d,aw,v,a9,J,K,ba,bb,ax,ay,L,az,aA,bc,e int32
var N,o,bd,O,P,be,bf,aB,aC,aD,bg,bh,f,aE,w,bi int32
var Q,R,bj,bk,aF,aG,S,bl,bm,bn,g,aH,x,bo,T,U int32
var bp,bq,aI,aJ,aK,br,bs,h,aL,y,bt,V,W,bu,bv,aM int32
var aN,X,aO,bw,bx int32
var aP,by,aQ int64
Y=0
aR=m.G0
aS=m.G4
if aR-aS<65536{goto i
}
aT=m.G0
m.G0=aT-32
if 6<=uint32(l1){goto j
}
C=l1+1
Fn14231(m,l0,C)
a=m.M
a5=int32(*_u8(a,uint32(l0)+12))
if a5!=0{goto b
}
i=Y
e:D=i*12
a6= *_i32(a,uint32(D)+uint32(_consts[25]))
if l1==a6{goto k
}
l:au=i+1
if au!=13{i=au
goto e
}
b:bx=m.G0
m.G0=bx+32
return
i:base.Wasm_trap_unreachable()
for{}
a:if p==0{goto b
}
bs=int32(*_u8(a,uint32(l0)+12))
if bs!=0{goto b
}
h= *_i32(a,uint32(l0))
aL= *_i32(a,uint32(h))
y= *_i32(a,uint32(h)+4)
bt= *_i32(a,uint32(h)+8)
if y==bt{goto m
}
aM=aL
aN=y
n:X=aN<<4+aM
*_i32(a,uint32(X)+4)=0
aO=1
*_i32(a,uint32(X))=p&aO^3
*_i64(a,uint32(X)+8)=0
bw= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=bw+aO
goto b
o: *_i32(a,uint32(l0)+4)=b+1
bn=int32(*_u8(a,uint32(l0)+12))
if bn!=0{goto a
}
g= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(g))
x= *_i32(a,uint32(g)+4)
bo= *_i32(a,uint32(g)+8)
if x==bo{goto p
}
aI=aH
aJ=x
q:aK=aJ<<4+aI
*_i64(a,uint32(aK))=1
*_i64(a,uint32(aK)+8)=0
br= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=br+1
goto a
j:aU= *_i32(a,uint32(l0)+4)
b=aU
p=Y
f:q=int32(*_u8(a,uint32(b)))
switch q-9{case 0,23:goto r
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22:goto s
case 24:goto t
default:}
if q==110{goto o
}
s:if uint32((q-48)&255)<=9{goto u
}
if q!=40{goto g
}
ah= *_i32(a,uint32(l0)+8)
if 63<ah{goto g
}
B=1
*_i32(a,uint32(l0)+8)=ah+B
*_i32(a,uint32(l0)+4)=b+B
Fn14228(m,l0)
a=m.M
a1= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=a1-B
a2= *_i32(a,uint32(l0)+4)
s=a2
v:ai=int32(*_u8(a,uint32(s)))
switch ai-32{case 0:goto w
case 1,2,3,4,5,6,7,8:goto h
case 9:goto x
default:}
if ai!=9{goto h
}
w:aj=s+1
*_i32(a,uint32(l0)+4)=aj
s=aj
goto v
t:aa=1
ab=b+aa
*_i32(a,uint32(l0)+4)=ab
b=ab
p=p+aa
goto f
r:Z=b+1
*_i32(a,uint32(l0)+4)=Z
b=Z
goto f
u:l=b+1
aP=0
y: *_i32(a,uint32(l0)+4)=l
ac=1
by=int64(*_i8(a,uint32(l-ac)))
aQ=by+aP*10-48
aV=int32(*_u8(a,uint32(l)))
if uint32((aV-48)&255)<10{l=l+ac
aP=aQ
goto y
}
aW=int32(*_u8(a,uint32(l0)+12))
if aW!=0{goto a
}
c= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(c))
r= *_i32(a,uint32(c)+4)
aX= *_i32(a,uint32(c)+8)
if r==aX{goto z
}
ae=ad
af=r
A:ag=af<<4+ae
*_i64(a,uint32(ag))=0
*_i64(a,uint32(ag)+8)=aQ
a0= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a0+1
goto a
z:if r!=0{goto B
}
z=32
C:A=Fn38025(m,ad,z<<4)
a=m.M
if A==0{goto D
}
*_i32(a,uint32(c)+8)=z
*_i32(a,uint32(c))=A
aZ= *_i32(a,uint32(c)+4)
ae=A
af=aZ
goto A
B:z=r<<1
goto C
D:aY=1
*_u8(a,uint32(l0)+12)=uint8(aY)
goto a
g:a4=1
*_u8(a,uint32(l0)+12)=uint8(a4)
goto a
h:a3=1
*_u8(a,uint32(l0)+12)=uint8(a3)
goto a
x: *_i32(a,uint32(l0)+4)=s+1
goto a
E: *_i32(a,uint32(l0)+4)=j+F
if i==13{goto b
}
av= *_i32(a,uint32(D)+uint32(_consts[26]))
if uint32(i)<=1{goto F
}
Fn14231(m,l0,C)
a=m.M
bh=int32(*_u8(a,uint32(l0)+12))
if bh!=0{goto c
}
f= *_i32(a,uint32(l0))
aE= *_i32(a,uint32(f))
w= *_i32(a,uint32(f)+4)
bi= *_i32(a,uint32(f)+8)
if w==bi{goto G
}
aF=aE
aG=w
H:S=aG<<4+aF
*_i32(a,uint32(S)+4)=0
*_i32(a,uint32(S))=av
*_i64(a,uint32(S)+8)=0
bl= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bl+1
c:bm=int32(*_u8(a,uint32(l0)+12))
if bm!=1{i=0
goto e
}
goto b
k:a7= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(D)+uint32(_consts[27]))
j=a7
I:ak=int32(*_u8(a,uint32(j)))
if base.B2i32(ak!=32)&base.B2i32(ak!=9)==0{goto J
}
F=Fn37997(m,E)
a=m.M
if F==0{goto K
}
am=int32(*_u8(a,uint32(j)))
if am==0{goto L
}
an=1
G=j+an
k=E
H=F-an
n=am
M:ao=int32(*_u8(a,uint32(k)))
if n!=ao{t=k
u=n
goto d
}
if ao==0{t=k
u=n
goto d
}
if H==0{t=k
u=n
goto d
}
I=1
ap=k+I
aq=int32(*_u8(a,uint32(G)))
if aq!=0{G=G+I
k=ap
H=H-I
n=aq
goto M
}
t=ap
u=0
d:ar=t
as=u
N:a8=int32(*_u8(a,uint32(ar)))
at=as-a8
O:if at==0{goto E
}
goto l
J:al=j+1
*_i32(a,uint32(l0)+4)=al
j=al
goto I
K:at=0
goto O
L:ar=E
as=0
goto N
F:d= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(d))
v= *_i32(a,uint32(d)+4)
a9= *_i32(a,uint32(d)+8)
if v==a9{goto P
}
ax=aw
ay=v
Q:L=ay<<4+ax
*_i32(a,uint32(L)+4)=0
*_i32(a,uint32(L))=av
*_i64(a,uint32(L)+8)=0
az= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=az+1
aA=az
R:Fn14231(m,l0,C)
a=m.M
bc=int32(*_u8(a,uint32(l0)+12))
if bc!=0{goto c
}
e= *_i32(a,uint32(l0))
N= *_i32(a,uint32(e))
o= *_i32(a,uint32(e)+4)
*_i64(a,uint32(N+aA<<4)+8)=base.I64_extend_i32_u(o)
bd= *_i32(a,uint32(e)+8)
if bd==o{goto S
}
aB=N
aC=o
T:aD=aC<<4+aB
*_i64(a,uint32(aD))=3
*_i64(a,uint32(aD)+8)=0
bg= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bg+1
goto c
P:if v!=0{goto U
}
J=32
V:K=Fn38025(m,aw,J<<4)
a=m.M
if K==0{goto W
}
*_i32(a,uint32(d)+8)=J
*_i32(a,uint32(d))=K
bb= *_i32(a,uint32(d)+4)
ax=K
ay=bb
goto Q
U:J=v<<1
goto V
W:ba=1
*_u8(a,uint32(l0)+12)=uint8(ba)
aA=0
goto R
S:if o!=0{goto X
}
O=32
Y:P=Fn38025(m,N,O<<4)
a=m.M
if P==0{goto Z
}
*_i32(a,uint32(e)+8)=O
*_i32(a,uint32(e))=P
bf= *_i32(a,uint32(e)+4)
aB=P
aC=bf
goto T
X:O=o<<1
goto Y
Z:be=1
*_u8(a,uint32(l0)+12)=uint8(be)
goto c
G:if w!=0{goto aa
}
Q=32
ab:R=Fn38025(m,aE,Q<<4)
a=m.M
if R==0{goto ac
}
*_i32(a,uint32(f)+8)=Q
*_i32(a,uint32(f))=R
bk= *_i32(a,uint32(f)+4)
aF=R
aG=bk
goto H
aa:Q=w<<1
goto ab
ac:bj=1
*_u8(a,uint32(l0)+12)=uint8(bj)
goto c
p:if x!=0{goto ad
}
T=32
ae:U=Fn38025(m,aH,T<<4)
a=m.M
if U==0{goto af
}
*_i32(a,uint32(g)+8)=T
*_i32(a,uint32(g))=U
bq= *_i32(a,uint32(g)+4)
aI=U
aJ=bq
goto q
ad:T=x<<1
goto ae
af:bp=1
*_u8(a,uint32(l0)+12)=uint8(bp)
goto a
m:if y!=0{goto ag
}
V=32
ah:W=Fn38025(m,aL,V<<4)
a=m.M
if W==0{goto ai
}
*_i32(a,uint32(h)+8)=V
*_i32(a,uint32(h))=W
bv= *_i32(a,uint32(h)+4)
aM=W
aN=bv
goto n
ag:V=y<<1
goto ah
ai:bu=1
*_u8(a,uint32(l0)+12)=uint8(bu)
goto b
}
func Fn14851(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bF,ee,n,ag,o,bG,ax,aQ,bH,bI,aR,ef,bJ,bK,eg,bL int32
var p,eh,aS,ei,aT,c,aU,ah,bM,ay,bN,bO,bP,d,b,l int32
var az,bQ,ej,ek,ai,aV,bR,bS,bT,bU,aj,bV,bW,bX,bY,bZ int32
var v,ak,el,em,b0,w,aW,en,eo,b1,b2,aX,aA,h,ep,b3 int32
var b4,eq,aY,er,b5,es,b6,b7,aB,b8,et,b9,x,ca,eu,cb int32
var ev,ew,cc,cd,ce,cf,aZ,cg,a0,ch,y,z,ci,a1,cj,ex int32
var ey,ck,cl,aC,cm,a2,cn,co,cp,A,al,ez,eA,cq,B,a3 int32
var eB,eC,cr,C,D,cs,ct,a4,a5,cu,a6,aD,i,eD,cv,cw int32
var eE,a7,eF,eG,cx,cy,aE,cz,eH,cA,E,cB,cC,eI,cD,cE int32
var cF,cG,a8,cH,a9,cI,F,G,cJ,ba,cK,eJ,eK,cL,cM,aF int32
var cN,bb,cO,cP,cQ,H,am,eL,eM,cR,I,bc,eN,eO,cS,J int32
var K,cT,cU,bd,be,cV,bf,aG,j,eP,cW,cX,eQ,bg,eR,eS int32
var cY,cZ,aH,c0,eT,c1,L,c2,c3,eU,c4,c5,c6,c7,bh,c8 int32
var bi,c9,N,O,da,bj,db,eV,eW,dc,dd,aI,de,bk,df,dg int32
var dh,P,an,eX,eY,di,Q,bl,eZ,e0,dj,R,S,dk,dl,bm int32
var bn,q,dm,T,aJ,bo,ao,e1,dn,e2,bp,ap,aq,bq,k,aK int32
var br,ar,aL,r,s,aM,as,U,do,dp,dq,dr,ds,dt,at,V int32
var du,dv,dw,dx,W,bs,dy,bt,bu,dz,e3,bv,dA,dB,dC,dD int32
var dE,f,g,e4,dF,e5,dG,e6,dH,e7,dI,e8,dJ,e9,dK,fa int32
var dL,fb,dM,dN,fc,bw,fd,fe,ff,t,dO,fg,dP,fh,aN,e int32
var bx,X,by,dQ,bz,u,bA,fi,fj,au,bB,dR,dS,dT,dU,av int32
var dV,dW,dX,dY,dZ,Y,aw,fk,fl,d0,Z,bC,fm,fn,d1,aO int32
var d2,fo,aa,d3,fp,d4,fq,d5,ab,ac,ad,ae,af,d6,aP,bD int32
var d7,d8,bE,d9,ea,eb int32
var ec,fr,fs,ed,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE int64
var fF,fG,fH,fI,fJ,fK int64
_,_=eh,ei
bF=0
ee=m.G0
n=ee-16
m.G0=n
ag= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=bF
bG= *_i32(a,uint32(l0)+4)
ax= *_i32(a,uint32(l0)+12)
aQ=bG+ax
bH=base.B2i32(l3==aQ)
bI=l3+bH
aR=bI-bG
ef= *_i32(a,uint32(l0)+184)
bJ=int32(1)<<(uint(ef)%32)
if uint32(bJ)<uint32(aR-ax){goto K
}
bK=ax
L:eg= *_i32(a,uint32(l0)+24)
if eg!=0{goto M
}
bL=bK
N:p=aR-bL
eh=base.B2i32(uint32(p)<uint32(o))
if uint32(p)<uint32(o){goto O
}
aS=o
P:ei=base.B2i32(uint32(p)<uint32(ag))
if uint32(p)<uint32(ag){goto Q
}
aT=ag
R:c=l3+l4
if bH<l4-8{goto S
}
d6=l3
aP=aS
bD=aT
T:if uint32(p)<uint32(o){goto U
}
d7=0
V:if aP!=0{goto W
}
d8=d7
X: *_i32(a,uint32(l2))=d8
if uint32(p)<uint32(ag){goto Y
}
bE=0
Z:if aP!=0{goto aa
}
d9=bE
ab:if uint32(p)<uint32(o){goto ac
}
ea=bE
ad:if bD!=0{goto ae
}
eb=ea
af: *_i32(a,uint32(l2)+4)=eb
m.G0=n+16
return c-d6
K:bK=aR-bJ
goto L
M:bL=ax
goto N
O:aS=bF
goto P
Q:aT=0
goto R
S:aU=c-8
ah=c-32
bM=c-1
ay=c-3
bN=4
bO= *_i32(a,uint32(l0)+200)
if uint32(bO)<=uint32(bN){goto ag
}
bP=bO
ah:d=l3
b=bI
l=aS
az=aT
ai:if l==0{goto d
}
bQ=b+1
ej= *_i32(a,uint32(bQ-l))
ek= *_i32(a,uint32(b)+1)
if ej!=ek{goto d
}
ai=b+5
aV=0-l
bR=ai+aV
if uint32(ay)<=uint32(ai){goto aj
}
bS= *_i32(a,uint32(bR))
bT= *_i32(a,uint32(ai))
if bS!=bT{goto ak
}
bU=b+9
aj=0
al:bV=aj+bU
if uint32(ay)<=uint32(bV){goto am
}
bW=aj+4
bX= *_i32(a,uint32(aj+(bU+aV)))
bY= *_i32(a,uint32(bV))
if bX==bY{aj=bW
goto al
}
bq=int32(uint32(base.I32_ctz(bY^bX))>>3)+bW
e:k=bQ
aK=bq+4
br=1
ar=az
aL=l
f:r=k-d
s= *_i32(a,uint32(l1)+12)
if uint32(k)<=uint32(ah){goto an
}
if uint32(d)<=uint32(ah){goto ao
}
W=d
bs=s
ap:if uint32(k)<=uint32(W){goto c
}
dy=(k-W)&7
if dy==0{goto aq
}
bt=bs
bu=W
dz=dy
ar:e3=int32(*_u8(a,uint32(bu)))
*_u8(a,uint32(bt))=uint8(e3)
bv=1
dA=bt+bv
dB=bu+bv
dC=dz-bv
if dC!=0{bt=dA
bu=dB
dz=dC
goto ar
}
dD=dA
dE=dB
as:if 4294967288<uint32(W-k){goto c
}
f=dD
g=dE
at:e4=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f))=uint8(e4)
dF=1
e5=int32(*_u8(a,uint32(g+dF)))
*_u8(a,uint32(f+dF))=uint8(e5)
dG=2
e6=int32(*_u8(a,uint32(g+dG)))
*_u8(a,uint32(f+dG))=uint8(e6)
dH=3
e7=int32(*_u8(a,uint32(g+dH)))
*_u8(a,uint32(f+dH))=uint8(e7)
dI=4
e8=int32(*_u8(a,uint32(g+dI)))
*_u8(a,uint32(f+dI))=uint8(e8)
dJ=5
e9=int32(*_u8(a,uint32(g+dJ)))
*_u8(a,uint32(f+dJ))=uint8(e9)
dK=6
fa=int32(*_u8(a,uint32(g+dK)))
*_u8(a,uint32(f+dK))=uint8(fa)
dL=7
fb=int32(*_u8(a,uint32(g+dL)))
*_u8(a,uint32(f+dL))=uint8(fb)
dM=8
dN=g+dM
if dN!=k{f=f+dM
g=dN
goto at
}
c:fc= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fc+r
bw= *_i32(a,uint32(l1)+4)
if uint32(r)<65536{t=bw
goto g
}
*_i32(a,uint32(l1)+36)=1
fd= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bw-fd)>>3
t=bw
g: *_i32(a,uint32(t))=br
*_u16(a,uint32(t)+4)=uint16(r)
dO=aK-3
if 65536<=uint32(dO){goto au
}
av: *_u16(a,uint32(t)+6)=uint16(dO)
dP=t+8
*_i32(a,uint32(l1)+4)=dP
fh= *_i32(a,uint32(l0)+220)
if fh!=0{goto aw
}
ax:aN=k+aK
if ar==0{goto h
}
if uint32(aU)<uint32(aN){goto h
}
bx=aN
by=aL
bz=dP
bA=ar
e=bx
X=by
dQ=bz
u=bA
ay:fi= *_i32(a,uint32(e))
fj= *_i32(a,uint32(e-u))
if fi!=fj{goto az
}
au=e+4
bB=0-u
dR=au+bB
if uint32(ay)<=uint32(au){goto aA
}
dS= *_i32(a,uint32(dR))
dT= *_i32(a,uint32(au))
if dS!=dT{goto aB
}
dU=e+8
av=0
aC:dV=av+dU
if uint32(ay)<=uint32(dV){goto aD
}
dW=av+4
dX= *_i32(a,uint32(av+(dU+bB)))
dY= *_i32(a,uint32(dV))
if dX==dY{av=dW
goto aC
}
aO=int32(uint32(base.I32_ctz(dX^dY))>>3)+dW
i:if uint32(e)<=uint32(ah){goto aE
}
aa=dQ
aF:d3=1
*_i32(a,uint32(aa))=d3
fp=0
*_u16(a,uint32(aa)+4)=uint16(fp)
d4=aO+d3
if 65536<=uint32(d4){goto aG
}
aH: *_u16(a,uint32(aa)+6)=uint16(d4)
d5=aa+8
*_i32(a,uint32(l1)+4)=d5
ab=e+aO+4
if X==0{goto aI
}
if uint32(ab)<=uint32(aU){bx=ab
by=u
bz=d5
bA=X
e=bx
X=by
dQ=bz
u=bA
goto ay
}
ac=ab
ad=ab
ae=u
af=X
a:if uint32(ad)<uint32(aU){d=ac
b=ad
l=ae
az=af
goto ai
}
d6=ac
aP=ae
bD=af
goto T
ag:bP=bN
goto ah
ak:bq=int32(uint32(base.I32_ctz(bT^bS))>>3)
goto e
d: *_i32(a,uint32(n)+12)=999999999
switch bP-4{case 0:goto aJ
case 1:goto aK
default:}
cV= *_i32(a,uint32(l0)+188)
bf= *_i32(a,uint32(l0)+16)
aG= *_i32(a,uint32(l0)+4)
j=b-aG
eP= *_i32(a,uint32(l0)+184)
cW=int32(1)<<(uint(eP)%32)
if uint32(cW)<uint32(j-bf){goto aL
}
cX=bf
aM:eQ= *_i32(a,uint32(l0)+24)
if eQ!=0{goto aN
}
bg=cX
aO:eR= *_i32(a,uint32(l0)+196)
eS= *_i32(a,uint32(l0)+192)
ed=base.I64_extend_i32_u(64-eS)
cY= *_i32(a,uint32(l0)+92)
cZ= *_i32(a,uint32(l0)+100)
aH= *_i32(a,uint32(l0)+28)
if uint32(j)<=uint32(aH){goto j
}
c0= -1
eT= *_i32(a,uint32(l0)+220)
if uint32(j)<uint32(aH){goto aP
}
c1=j
aQ:L=aH
aR:c2=2
ft= *_i64(a,uint32(L+aG))
c3=cY+base.I32_wrap_i64(int64(uint64(ft*-3523014627193847808)>>(uint(ed)%64)))<<(uint(c2)%32)
eU= *_i32(a,uint32(c3))
*_i32(a,uint32(cZ+L&int32(int64(c0<<(uint(cV)%32))^int64(c0))<<(uint(c2)%32)))=eU
*_i32(a,uint32(c3))=L
if eT!=0{goto j
}
if L!=c1-1{L=L+1
goto aR
}
j: *_i32(a,uint32(l0)+28)=j
fu= *_i64(a,uint32(b))
c4= *_i32(a,uint32(cY+base.I32_wrap_i64(int64(uint64(fu*-3523014627193847808)>>(uint(ed)%64)))<<2))
if uint32(c4)<uint32(bg){bm=3
goto k
}
c5=int32(1)<<(uint(cV)%32)
c6=j-c5
if uint32(c6)<=uint32(j){goto aS
}
c7=0
aT:bh=1
c8=4
bi=3
c9=c-bi
N=bi
O=c4
da=bh<<(uint(eR)%32)
aU:bj=O+aG
db=3
eV= *_i32(a,uint32(bj+N-db))
eW= *_i32(a,uint32(b+N-db))
if eV!=eW{S=N
goto l
}
if uint32(c9)<=uint32(b){goto aV
}
dc= *_i32(a,uint32(bj))
dd= *_i32(a,uint32(b))
if dc==dd{goto aW
}
R=int32(uint32(base.I32_ctz(dc^dd))>>3)
m:if uint32(R)<=uint32(N){S=N
goto l
}
*_i32(a,uint32(n+12))=j+bi-O
if b+R==c{bm=R
goto k
}
S=R
l:if uint32(O)<=uint32(c7){goto aX
}
dk=da-1
if dk==0{goto aY
}
dl= *_i32(a,uint32(cZ+O&(c5-bh)<<2))
if uint32(bg)<=uint32(dl){N=S
O=dl
da=dk
goto aU
}
bm=S
k:bn=bm
n:q=bn
o:if uint32(q)<=3{goto aZ
}
T= *_i32(a,uint32(n)+12)
if uint32(T)<4{goto a0
}
if uint32(b)<=uint32(d){goto a1
}
if uint32(b-T+3)<=uint32(aQ){goto a2
}
aJ=b
bo=q
a3:ao=aJ-1
e1=int32(*_u8(a,uint32(ao)))
dn=2-T+aJ
e2=int32(*_u8(a,uint32(dn)))
if e1!=e2{goto a4
}
bp=bo+1
if uint32(ao)<=uint32(d){ap=ao
aq=bp
goto b
}
if uint32(aQ)<uint32(dn){aJ=ao
bo=bp
goto a3
}
ap=ao
aq=bp
b:k=ap
aK=aq
br=T
ar=l
aL=T-3
goto f
p:if uint32(bM)<=uint32(v){w=v
aW=ak
goto q
}
el=int32(*_u16(a,uint32(ak)))
em=int32(*_u16(a,uint32(v)))
if el!=em{w=v
aW=ak
goto q
}
b0=2
w=v+b0
aW=ak+b0
q:if uint32(w)<uint32(c){goto a5
}
b1=w
a6:bq=b1-ai
goto e
aj:v=ai
ak=bR
goto p
am:bZ=b+aj+9
v=bZ
ak=bZ+aV
goto p
a5:en=int32(*_u8(a,uint32(aW)))
eo=int32(*_u8(a,uint32(w)))
b1=w+base.B2i32(en==eo)
goto a6
aK:cu= *_i32(a,uint32(l0)+188)
a6= *_i32(a,uint32(l0)+16)
aD= *_i32(a,uint32(l0)+4)
i=b-aD
eD= *_i32(a,uint32(l0)+184)
cv=int32(1)<<(uint(eD)%32)
if uint32(cv)<uint32(i-a6){goto a7
}
cw=a6
a8:eE= *_i32(a,uint32(l0)+24)
if eE!=0{goto a9
}
a7=cw
ba:eF= *_i32(a,uint32(l0)+196)
eG= *_i32(a,uint32(l0)+192)
ec=base.I64_extend_i32_u(64-eG)
cx= *_i32(a,uint32(l0)+92)
cy= *_i32(a,uint32(l0)+100)
aE= *_i32(a,uint32(l0)+28)
if uint32(i)<=uint32(aE){goto r
}
cz= -1
eH= *_i32(a,uint32(l0)+220)
if uint32(i)<uint32(aE){goto bb
}
cA=i
bc:E=aE
bd:cB=2
fr= *_i64(a,uint32(E+aD))
cC=cx+base.I32_wrap_i64(int64(uint64(fr*-3523014627271114752)>>(uint(ec)%64)))<<(uint(cB)%32)
eI= *_i32(a,uint32(cC))
*_i32(a,uint32(cy+E&int32(int64(cz<<(uint(cu)%32))^int64(cz))<<(uint(cB)%32)))=eI
*_i32(a,uint32(cC))=E
if eH!=0{goto r
}
if E!=cA-1{E=E+1
goto bd
}
r: *_i32(a,uint32(l0)+28)=i
fs= *_i64(a,uint32(b))
cD= *_i32(a,uint32(cx+base.I32_wrap_i64(int64(uint64(fs*-3523014627271114752)>>(uint(ec)%64)))<<2))
if uint32(cD)<uint32(a7){bd=3
goto s
}
cE=int32(1)<<(uint(cu)%32)
cF=i-cE
if uint32(cF)<=uint32(i){goto be
}
cG=0
bf:a8=1
cH=4
a9=3
cI=c-a9
F=a9
G=cD
cJ=a8<<(uint(eF)%32)
bg:ba=G+aD
cK=3
eJ= *_i32(a,uint32(ba+F-cK))
eK= *_i32(a,uint32(b+F-cK))
if eJ!=eK{K=F
goto t
}
if uint32(cI)<=uint32(b){goto bh
}
cL= *_i32(a,uint32(ba))
cM= *_i32(a,uint32(b))
if cL==cM{goto bi
}
J=int32(uint32(base.I32_ctz(cL^cM))>>3)
u:if uint32(J)<=uint32(F){K=F
goto t
}
*_i32(a,uint32(n+12))=i+a9-G
if b+J==c{bd=J
goto s
}
K=J
t:if uint32(G)<=uint32(cG){goto bj
}
cT=cJ-1
if cT==0{goto bk
}
cU= *_i32(a,uint32(cy+G&(cE-a8)<<2))
if uint32(a7)<=uint32(cU){F=K
G=cU
cJ=cT
goto bg
}
bd=K
s:be=bd
v:q=be
goto o
aJ:b2= *_i32(a,uint32(l0)+188)
aX= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(l0)+4)
h=b-aA
ep= *_i32(a,uint32(l0)+184)
b3=int32(1)<<(uint(ep)%32)
if uint32(b3)<uint32(h-aX){goto bl
}
b4=aX
bm:eq= *_i32(a,uint32(l0)+24)
if eq!=0{goto bn
}
aY=b4
bo:er= *_i32(a,uint32(l0)+192)
b5=32-er
es= *_i32(a,uint32(l0)+196)
b6= *_i32(a,uint32(l0)+92)
b7= *_i32(a,uint32(l0)+100)
aB= *_i32(a,uint32(l0)+28)
if uint32(h)<=uint32(aB){goto w
}
b8= -1
et= *_i32(a,uint32(l0)+220)
if uint32(h)<uint32(aB){goto bp
}
b9=h
bq:x=aB
br:ca=2
eu= *_i32(a,uint32(x+aA))
cb=b6+int32(uint32(eu*-1640531535)>>(uint(b5)%32))<<(uint(ca)%32)
ev= *_i32(a,uint32(cb))
*_i32(a,uint32(b7+x&int32(int64(b8<<(uint(b2)%32))^int64(b8))<<(uint(ca)%32)))=ev
*_i32(a,uint32(cb))=x
if et!=0{goto w
}
if x!=b9-1{x=x+1
goto br
}
w: *_i32(a,uint32(l0)+28)=h
ew= *_i32(a,uint32(b))
cc= *_i32(a,uint32(b6+int32(uint32(ew*-1640531535)>>(uint(b5)%32))<<2))
if uint32(cc)<uint32(aY){a4=3
goto x
}
cd=int32(1)<<(uint(b2)%32)
ce=h-cd
if uint32(ce)<=uint32(h){goto bs
}
cf=0
bt:aZ=1
cg=4
a0=3
ch=c-a0
y=cc
z=a0
ci=aZ<<(uint(es)%32)
bu:a1=y+aA
cj=3
ex= *_i32(a,uint32(a1+z-cj))
ey= *_i32(a,uint32(b+z-cj))
if ex!=ey{D=z
goto y
}
if uint32(ch)<=uint32(b){goto bv
}
ck= *_i32(a,uint32(a1))
cl= *_i32(a,uint32(b))
if ck==cl{goto bw
}
C=int32(uint32(base.I32_ctz(ck^cl))>>3)
z:if uint32(C)<=uint32(z){D=z
goto y
}
*_i32(a,uint32(n+12))=h+a0-y
if b+C==c{a4=C
goto x
}
D=C
y:if uint32(y)<=uint32(cf){goto bx
}
cs=ci-1
if cs==0{goto by
}
ct= *_i32(a,uint32(b7+y&(cd-aZ)<<2))
if uint32(aY)<=uint32(ct){y=ct
z=D
ci=cs
goto bu
}
a4=D
x:a5=a4
A:q=a5
goto o
bl:b4=h-b3
goto bm
bn:aY=aX
goto bo
bp:b9=aB
goto bq
bs:cf=ce
goto bt
B:if uint32(c-aZ)<=uint32(A){B=A
a3=al
goto C
}
ez=int32(*_u16(a,uint32(al)))
eA=int32(*_u16(a,uint32(A)))
if ez!=eA{B=A
a3=al
goto C
}
cq=2
B=A+cq
a3=al+cq
C:if uint32(B)<uint32(c){goto bz
}
cr=B
bA:C=cr-b
goto z
bv:A=b
al=a1
goto B
bw:aC=0
bB:cm=aC+(y+(aA+cg))
a2=b+cg+aC
if uint32(ch)<=uint32(a2){A=a2
al=cm
goto B
}
cn=aC+4
co= *_i32(a,uint32(cm))
cp= *_i32(a,uint32(a2))
if co==cp{aC=cn
goto bB
}
C=int32(uint32(base.I32_ctz(cp^co))>>3)+cn
goto z
bz:eB=int32(*_u8(a,uint32(a3)))
eC=int32(*_u8(a,uint32(B)))
cr=B+base.B2i32(eB==eC)
goto bA
bx:a5=D
goto A
by:a5=D
goto A
a7:cw=i-cv
goto a8
a9:a7=a6
goto ba
bb:cA=aE
goto bc
be:cG=cF
goto bf
D:if uint32(c-a8)<=uint32(H){I=H
bc=am
goto E
}
eL=int32(*_u16(a,uint32(am)))
eM=int32(*_u16(a,uint32(H)))
if eL!=eM{I=H
bc=am
goto E
}
cR=2
I=H+cR
bc=am+cR
E:if uint32(I)<uint32(c){goto bC
}
cS=I
bD:J=cS-b
goto u
bh:H=b
am=ba
goto D
bi:aF=0
bE:cN=G+(aD+cH)+aF
bb=aF+(b+cH)
if uint32(cI)<=uint32(bb){H=bb
am=cN
goto D
}
cO=aF+4
cP= *_i32(a,uint32(cN))
cQ= *_i32(a,uint32(bb))
if cP==cQ{aF=cO
goto bE
}
J=int32(uint32(base.I32_ctz(cQ^cP))>>3)+cO
goto u
bC:eN=int32(*_u8(a,uint32(bc)))
eO=int32(*_u8(a,uint32(I)))
cS=I+base.B2i32(eN==eO)
goto bD
bj:be=K
goto v
bk:be=K
goto v
aL:cX=j-cW
goto aM
aN:bg=bf
goto aO
aP:c1=aH
goto aQ
aS:c7=c6
goto aT
F:if uint32(c-bh)<=uint32(P){Q=P
bl=an
goto G
}
eX=int32(*_u16(a,uint32(an)))
eY=int32(*_u16(a,uint32(P)))
if eX!=eY{Q=P
bl=an
goto G
}
di=2
Q=P+di
bl=an+di
G:if uint32(Q)<uint32(c){goto bF
}
dj=Q
bG:R=dj-b
goto m
aV:P=b
an=bj
goto F
aW:aI=0
bH:de=O+(aG+c8)+aI
bk=aI+(b+c8)
if uint32(c9)<=uint32(bk){P=bk
an=de
goto F
}
df=aI+4
dg= *_i32(a,uint32(de))
dh= *_i32(a,uint32(bk))
if dg==dh{aI=df
goto bH
}
R=int32(uint32(base.I32_ctz(dh^dg))>>3)+df
goto m
bF:eZ=int32(*_u8(a,uint32(bl)))
e0=int32(*_u8(a,uint32(Q)))
dj=Q+base.B2i32(eZ==e0)
goto bG
aX:bn=S
goto n
aY:bn=S
goto n
aZ:dm=b-d
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(dm))
ac=d
ad=b+int32(uint32(dm)>>8)+1
ae=l
af=az
goto a
a0:k=b
aK=q
br=T
ar=az
aL=l
goto f
a1:ap=b
aq=q
goto b
a2:ap=b
aq=q
goto b
a4:ap=aJ
aq=bo
goto b
H:fe= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fe+r
ff= *_i32(a,uint32(l1)+4)
t=ff
goto g
an:fv= *_i64(a,uint32(d))
fw= *_i64(a,uint32(d)+8)
*_i64(a,uint32(s)+8)=fw
*_i64(a,uint32(s))=fv
if uint32(r)<17{goto H
}
fx= *_i64(a,uint32(d)+16)
aM= *_i32(a,uint32(l1)+12)
fy= *_i64(a,uint32(d)+24)
*_i64(a,uint32(aM)+24)=fy
*_i64(a,uint32(aM)+16)=fx
if uint32(r)<33{goto H
}
as=d+48
U=aM+32
bI:do=16
dp=as-do
fz= *_i64(a,uint32(dp))
fA= *_i64(a,uint32(dp)+8)
*_i64(a,uint32(U)+8)=fA
*_i64(a,uint32(U))=fz
fB= *_i64(a,uint32(as))
fC= *_i64(a,uint32(as)+8)
*_i64(a,uint32(U+24))=fC
*_i64(a,uint32(U+do))=fB
dq=32
dr=U+dq
if uint32(dr)<uint32(aM+r){as=as+dq
U=dr
goto bI
}
goto c
ao:fD= *_i64(a,uint32(d))
fE= *_i64(a,uint32(d)+8)
*_i64(a,uint32(s)+8)=fE
*_i64(a,uint32(s))=fD
ds=ah-d
dt=s+ds
if 17<=uint32(ds){goto bJ
}
bK:W=ah
bs=dt
goto ap
bJ:at=d+32
V=s+16
bL:du=16
dv=at-du
fF= *_i64(a,uint32(dv))
fG= *_i64(a,uint32(dv)+8)
*_i64(a,uint32(V)+8)=fG
*_i64(a,uint32(V))=fF
fH= *_i64(a,uint32(at))
fI= *_i64(a,uint32(at)+8)
*_i64(a,uint32(V+24))=fI
*_i64(a,uint32(V+du))=fH
dw=32
dx=V+dw
if uint32(dx)<uint32(dt){at=at+dw
V=dx
goto bL
}
goto bK
aq:dD=bs
dE=W
goto as
au: *_i32(a,uint32(l1)+36)=2
fg= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(t-fg)>>3
goto av
aw: *_i32(a,uint32(l0)+220)=0
goto ax
h:ac=aN
ad=aN
ae=aL
af=ar
goto a
az:ac=e
ad=e
ae=X
af=u
goto a
aB:aO=int32(uint32(base.I32_ctz(dS^dT))>>3)
goto i
I:if uint32(bM)<=uint32(Y){Z=Y
bC=aw
goto J
}
fk=int32(*_u16(a,uint32(aw)))
fl=int32(*_u16(a,uint32(Y)))
if fk!=fl{Z=Y
bC=aw
goto J
}
d0=2
Z=Y+d0
bC=aw+d0
J:if uint32(Z)<uint32(c){goto bM
}
d1=Z
bN:aO=d1-au
goto i
aA:Y=au
aw=dR
goto I
aD:dZ=e+av+8
Y=dZ
aw=dZ+bB
goto I
bM:fm=int32(*_u8(a,uint32(bC)))
fn=int32(*_u8(a,uint32(Z)))
d1=Z+base.B2i32(fm==fn)
goto bN
aE:fJ= *_i64(a,uint32(e))
d2= *_i32(a,uint32(l1)+12)
fK= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d2)+8)=fK
*_i64(a,uint32(d2))=fJ
fo= *_i32(a,uint32(l1)+4)
aa=fo
goto aF
aG: *_i32(a,uint32(l1)+36)=2
fq= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aa-fq)>>3
goto aH
aI:ac=ab
ad=ab
ae=u
af=X
goto a
U:d7=o
goto V
W:d8=aP
goto X
Y:bE=ag
goto Z
aa:d9=o
goto ab
ac:ea=d9
goto ad
ae:eb=bD
goto af
}
func Fn14879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cD,f,c,b,cE,aK,af,aL,cF,g,cG,cH,aM,aN,aO,cI int32
var aP,aQ,aR,aS,ag,H,I,cJ,J,u,K,aT,aU,aV,aW,aX int32
var ah,aY,cK,aZ,a0,ai,a1,a2,cL,cM,aj,ak,h,a3,a4,a5 int32
var a6,a7,a8,al,cN,L,a9,ba,bb,N,am,an,cO,cP,v,bc int32
var bd,be,bf,ao,bg,cQ,bh,bi,ap,bj,bk,bl,cR,w,bm,bn int32
var O,bo,cS,bp,bq,P,aq,ar,br,cT,bs,Q,bt,bu,cU,bv int32
var bw,bx,x,R,by,bz,bA,S,y,z,A,bB,bC,bD,as,bE int32
var bF,at,bG,au,i,av,aw,bH,cV,cW,bI,bJ,T,bK,ax,bL int32
var bM,bN,j,B,cX,cY,bO,k,ay,cZ,c0,bP,l,U,bQ,n int32
var bR,az,aA,bS,c1,aB,bT,c2,bU,V,bV,bW,c3,bX,bY,C int32
var aC,bZ,b0,b1,W,aD,X,d,c4,b2,aE,Y,b3,aF,c5,D int32
var b4,Z,b5,b6,b7,o,b8,b9,ca,cb,cc,E,p,c6,c7,cd int32
var aG,q,c8,c9,ce,e,aa,cf,cg,ch,ci,cj,r,ck,cl,cm int32
var cn,co,F,s,da,db,cp,aH,t,dc,dd,cq,aI,cr,ab,ac int32
var cs,G,ct int32
var de,cu,cv,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,cw,aJ int64
var ad,cx,cy,cz,cA,cB,ae,cC int64
cD=m.G0
f=cD-256
m.G0=f
c= *_i32(a,uint32(l0)+4)
b=l1-c
cE= *_i32(a,uint32(l0)+184)
aK=int32(1)<<(uint(cE)%32)
af= *_i32(a,uint32(l0)+16)
if uint32(aK)<uint32(b-af){goto p
}
aL=af
q:cF= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+180)
cG= *_i32(a,uint32(g)+40)
de= *_i64(a,uint32(l1))
cu=de* -3523014627271114752
cH= *_i32(a,uint32(g)+36)
aM=base.I32_wrap_i64(int64(uint64(cu)>>(uint(base.I64_extend_i32_u(56-cH))%64)))
aN=2
aO=int32(uint32(aM)>>(uint(aN)%32))&1073741760
cI= *_i32(a,uint32(g)+92)
aP= *_i32(a,uint32(l0)+12)
aQ=6
aR= *_i32(a,uint32(l0)+196)
if uint32(aQ)<=uint32(aR){goto r
}
aS=aR
s:cv= *_i64(a,uint32(l0)+80)
ag= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l0)+92)
cJ= *_i32(a,uint32(l0)+220)
if cJ==0{goto t
}
*_i32(a,uint32(l0)+28)=b
w=base.I32_wrap_i64(int64(uint64(cu^cv)>>(uint(base.I64_extend_i32_u(56-ag))%64)))
u:if cF!=0{goto v
}
bm=aL
w:bn=cG+aO
O=c+aP
bo=int32(1)<<(uint(aS)%32)
cS= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cS+w
bp=w&255*16843009
bq=int32(uint32(w)>>2)&1073741760
P=H+bq
aq=int32(*_u8(a,uint32(P)))
ar=72
cw=0
x:br=ar+P
cT= *_i32(a,uint32(br-12))
bs=cT^bp
Q= -2139062144
bt=16843009
bu=2113665
cU= *_i32(a,uint32(br-16))
bv=cU^bp
aJ=base.I64_extend_i32_u(int32(uint32((bs|Q-bt|bs)&Q*bu)>>24)&240)|cw<<8|base.I64_extend_i32_u(int32(uint32((bv|Q-bt|bv)&Q*bu)>>28))
bw=ar-8
if 11<bw{ar=bw
cw=aJ
goto x
}
bx=I+bq<<2
if aJ== -1{goto y
}
ad=base.I64_rotr(aJ^-1,base.I64_extend_i32_u(aq))
x=0
R=bo
z:by=(base.I32_wrap_i64(base.I64_ctz(ad))+aq)&63
if by!=0{goto A
}
S=x
y=R
B:cx=(ad-1)&ad
if cx==0{z=S
A=y
goto b
}
if y!=0{ad=cx
x=S
R=y
goto z
}
z=S
A=y
b:bB=63
bC=(aq-1)&bB
if bC!=0{goto C
}
bD=bB
D:as=bD+bC
*_u8(a,uint32(P))=uint8(as)
*_u8(a,uint32(as+P))=uint8(w)
bE= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bE+1
*_i32(a,uint32(bx+as<<2))=bE
if z==0{goto E
}
bF=4
at=3
bG=l2-at
au=0
i=at
F:av= *_i32(a,uint32(f+au<<2))
aw=c+av
bH=3
cV= *_i32(a,uint32(aw+i-bH))
cW= *_i32(a,uint32(l1+i-bH))
if cV!=cW{U=i
goto d
}
if uint32(bG)<=uint32(l1){goto G
}
bI= *_i32(a,uint32(aw))
bJ= *_i32(a,uint32(l1))
if bI==bJ{goto H
}
l=int32(uint32(base.I32_ctz(bI^bJ))>>3)
e:if uint32(l)<=uint32(i){U=i
goto d
}
*_i32(a,uint32(l3))=b+at-av
if l1+l==l2{n=l
goto f
}
U=l
d:bQ=au+1
if bQ!=z{au=bQ
i=U
goto F
}
n=U
f:bR=aM&255*16843009
az=int32(*_u8(a,uint32(bn)))
aA= *_i32(a,uint32(g))
bS= *_i32(a,uint32(g)+4)
c1= *_i32(a,uint32(g)+12)
aB=72
cy=0
I:bT=aB+bn
c2= *_i32(a,uint32(bT-12))
bU=c2^bR
V= -2139062144
bV=16843009
bW=2113665
c3= *_i32(a,uint32(bT-16))
bX=c3^bR
cz=base.I64_extend_i32_u(int32(uint32((bU|V-bV|bU)&V*bW)>>24)&240)|cy<<8|base.I64_extend_i32_u(int32(uint32((bX|V-bV|bX)&V*bW)>>28))
bY=aB-8
if 11<bY{aB=bY
cy=cz
goto I
}
cA=cz^ -1
cB=cA<<(uint(base.I64_extend_i32_u(0-az))%64)|int64(uint64(cA)>>(uint(base.I64_extend_i32_u(az))%64))
if cB==0{G=n
goto a
}
if A==0{G=n
goto a
}
C=0
ae=cB
aC=A
J:bZ=(base.I32_wrap_i64(base.I64_ctz(ae))+az&63)&63
if bZ!=0{goto K
}
W=C
aD=aC
L:cC=(ae-1)&ae
if cC==0{X=W
goto g
}
if aD!=0{C=W
ae=cC
aC=aD
goto J
}
X=W
g:if X==0{G=n
goto a
}
d=l1+4
c4= *_i32(a,uint32(l1))
b2=X
aE=f
Y=n
M:b3= *_i32(a,uint32(aE))
aF=bS+b3
c5= *_i32(a,uint32(aF))
if c5!=c4{ac=Y
goto h
}
D=aF+4
b4=d+(aA-D)
if uint32(b4)<uint32(l2){goto N
}
Z=l2
O:b5=Z-3
if uint32(d)<uint32(b5){goto P
}
E=D
p=d
Q:if uint32(Z-1)<=uint32(p){aG=E
q=p
goto i
}
c6=int32(*_u16(a,uint32(E)))
c7=int32(*_u16(a,uint32(p)))
if c6!=c7{aG=E
q=p
goto i
}
cd=2
aG=E+cd
q=p+cd
i:if uint32(q)<uint32(Z){goto R
}
ce=q
S:e=ce-d
j:if aA==e+D{goto T
}
cr=e
U:ab=cr+4
if uint32(ab)<=uint32(Y){ac=Y
goto h
}
*_i32(a,uint32(l3))=aA+b+3-(b3+(bS+aP))
if l1+ab==l2{G=ab
goto a
}
ac=ab
h:cs=b2-1
if cs!=0{b2=cs
aE=aE+4
Y=ac
goto M
}
G=ac
a:m.G0=f+256
return G
p:aL=b-aK
goto q
r:aS=aQ
goto s
t:J=l0+44
u= *_i32(a,uint32(l0)+28)
if uint32(b-u)<385{goto V
}
if uint32(u)<=4294967199{goto W
}
aj=H
ak=I
X:h=b-32
a3=8
a4=1
a5=l1+a4
a6=h+c
a7=a5-a6+a4
if uint32(a3)<=uint32(a7){goto Y
}
a8=a7
Z:if uint32(a6)<=uint32(a5){goto aa
}
al=0
ab:if uint32(h+al)<=uint32(h){N=h
am=aj
an=ak
goto k
}
cN= *_i32(a,uint32(l0)+36)
di= *_i64(a,uint32(l0)+80)
L=h
a9=al
ac:dj= *_i64(a,uint32(L+c))
dk=int64(uint64(dj*-3523014627271114752^di)>>(uint(base.I64_extend_i32_u(56-cN))%64))
*_u32(a,uint32(J+L&7<<2))=uint32(dk)
ba=1
bb=a9-ba
if bb!=0{L=L+ba
a9=bb
goto ac
}
N=h
am=aj
an=ak
k:if uint32(N)<uint32(b){goto ad
}
ae: *_i32(a,uint32(l0)+28)=b
bl=J+b&7<<2
cR= *_i32(a,uint32(bl))
do= *_i64(a,uint32(b+c)+8)
dp=int64(uint64(do*-3523014627271114752^cv)>>(uint(base.I64_extend_i32_u(56-ag))%64))
*_u32(a,uint32(bl))=uint32(dp)
w=cR
goto u
V:N=u
am=H
an=I
goto k
W:K=0
af:aT=u+K
aU=2
aV=J+aT&7<<(uint(aU)%32)
aW= *_i32(a,uint32(aV))
df= *_i64(a,uint32(l0)+80)
dg= *_i64(a,uint32(K+(u+c+8)))
dh=int64(uint64(df^dg*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-ag))%64))
*_u32(a,uint32(aV))=uint32(dh)
aX=int32(uint32(aW)>>(uint(aU)%32))&1073741760
ah=H+aX
aY=63
cK=int32(*_u8(a,uint32(ah)))
aZ=(cK-1)&aY
if aZ!=0{goto ag
}
a0=aY
ah:ai=a0+aZ
*_u8(a,uint32(ah))=uint8(ai)
*_u8(a,uint32(ah+ai))=uint8(aW)
a1=2
*_i32(a,uint32(I+aX<<(uint(a1)%32)+ai<<(uint(a1)%32)))=aT
a2=K+1
if a2!=96{K=a2
goto af
}
cL= *_i32(a,uint32(l0)+92)
cM= *_i32(a,uint32(l0)+40)
aj=cM
ak=cL
goto X
ag:a0=0
goto ah
Y:a8=a3
goto Z
aa:al=a8
goto ab
ad:cO= *_i32(a,uint32(l0)+4)
cP= *_i32(a,uint32(l0)+36)
v=N
ai:bc=2
bd=J+v&7<<(uint(bc)%32)
be= *_i32(a,uint32(bd))
dl= *_i64(a,uint32(l0)+80)
dm= *_i64(a,uint32(v+(cO+8)))
dn=int64(uint64(dl^dm*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-cP))%64))
*_u32(a,uint32(bd))=uint32(dn)
bf=int32(uint32(be)>>(uint(bc)%32))&1073741760
ao=am+bf
bg=63
cQ=int32(*_u8(a,uint32(ao)))
bh=(cQ-1)&bg
if bh!=0{goto aj
}
bi=bg
ak:ap=bi+bh
*_u8(a,uint32(ao))=uint8(ap)
*_u8(a,uint32(ao+ap))=uint8(be)
bj=2
*_i32(a,uint32(an+bf<<(uint(bj)%32)+ap<<(uint(bj)%32)))=v
bk=v+1
if uint32(bk)<uint32(b){v=bk
goto ai
}
goto ae
aj:bi=0
goto ak
v:bm=af
goto w
y:z=0
A=bo
goto b
A:bz= *_i32(a,uint32(bx+by<<2))
if uint32(bz)<uint32(bm){z=x
A=R
goto b
}
*_i32(a,uint32(f+x<<2))=bz
bA=1
S=x+bA
y=R-bA
goto B
C:bD=0
goto D
E:n=3
goto f
l:if uint32(l2-1)<=uint32(j){k=j
ay=B
goto m
}
cX=int32(*_u16(a,uint32(B)))
cY=int32(*_u16(a,uint32(j)))
if cX!=cY{k=j
ay=B
goto m
}
bO=2
k=j+bO
ay=B+bO
m:if uint32(k)<uint32(l2){goto al
}
bP=k
am:l=bP-l1
goto e
G:j=l1
B=aw
goto l
H:T=0
an:bK=T+(av+(c+bF))
ax=T+(l1+bF)
if uint32(bG)<=uint32(ax){j=ax
B=bK
goto l
}
bL=T+4
bM= *_i32(a,uint32(bK))
bN= *_i32(a,uint32(ax))
if bM==bN{T=bL
goto an
}
l=int32(uint32(base.I32_ctz(bN^bM))>>3)+bL
goto e
al:cZ=int32(*_u8(a,uint32(ay)))
c0=int32(*_u8(a,uint32(k)))
bP=k+base.B2i32(cZ==c0)
goto am
K:b0= *_i32(a,uint32(aO<<(uint(aN)%32)+cI+bZ<<2))
if uint32(b0)<uint32(c1){X=C
goto g
}
*_i32(a,uint32(f+C<<2))=b0
b1=1
W=C+b1
aD=aC-b1
goto L
ao:e=int32(uint32(base.I32_ctz(b6^b7))>>3)
goto j
N:Z=b4
goto O
P:b6= *_i32(a,uint32(D))
b7= *_i32(a,uint32(d))
if b6!=b7{goto ao
}
ct=8
o=0
ap:b8=o+(l1+ct)
if uint32(b5)<=uint32(b8){goto aq
}
b9=o+4
ca= *_i32(a,uint32(o+(aF+ct)))
cb= *_i32(a,uint32(b8))
if ca==cb{o=b9
goto ap
}
e=int32(uint32(base.I32_ctz(cb^ca))>>3)+b9
goto j
aq:cc=4
E=D+o+cc
p=d+o+cc
goto Q
R:c8=int32(*_u8(a,uint32(aG)))
c9=int32(*_u8(a,uint32(q)))
ce=q+base.B2i32(c8==c9)
goto S
T:aa=d+e
cf=l2-3
if uint32(cf)<=uint32(aa){goto ar
}
cg= *_i32(a,uint32(O))
ch= *_i32(a,uint32(aa))
if cg!=ch{goto as
}
ci=4
cj=d+e
r=0
at:ck=cj+ci+r
if uint32(cf)<=uint32(ck){goto au
}
cl=r+4
cm= *_i32(a,uint32(r+(O+ci)))
cn= *_i32(a,uint32(ck))
if cm==cn{r=cl
goto at
}
aI=int32(uint32(base.I32_ctz(cm^cn))>>3)+cl
n:cr=aI+e
goto U
as:aI=int32(uint32(base.I32_ctz(cg^ch))>>3)
goto n
c:if uint32(t)<uint32(l2){goto av
}
cq=t
aw:aI=cq-aa
goto n
o:if uint32(l2-1)<=uint32(s){aH=F
t=s
goto c
}
da=int32(*_u16(a,uint32(F)))
db=int32(*_u16(a,uint32(s)))
if da!=db{aH=F
t=s
goto c
}
cp=2
aH=F+cp
t=s+cp
goto c
ar:F=O
s=aa
goto o
au:co=4
F=O+r+co
s=cj+r+co
goto o
av:dc=int32(*_u8(a,uint32(aH)))
dd=int32(*_u8(a,uint32(t)))
cq=t+base.B2i32(dc==dd)
goto aw
}
func Fn14882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cD,f,c,b,cE,aK,af,aL,cF,g,cG,cH,aM,aN,aO,cI int32
var aP,aQ,aR,aS,ag,H,I,cJ,J,u,K,aT,aU,aV,aW,aX int32
var ah,aY,cK,aZ,a0,ai,a1,a2,cL,cM,aj,ak,h,a3,a4,a5 int32
var a6,a7,a8,al,cN,L,a9,ba,bb,N,am,an,cO,cP,v,bc int32
var bd,be,bf,ao,bg,cQ,bh,bi,ap,bj,bk,bl,cR,w,bm,bn int32
var O,bo,cS,bp,bq,P,aq,ar,br,cT,bs,Q,bt,bu,cU,bv int32
var bw,bx,x,R,by,bz,bA,S,y,z,A,bB,bC,bD,as,bE int32
var bF,at,bG,au,i,av,aw,bH,cV,cW,bI,bJ,T,bK,ax,bL int32
var bM,bN,j,B,cX,cY,bO,k,ay,cZ,c0,bP,l,U,bQ,n int32
var bR,az,aA,bS,c1,aB,bT,c2,bU,V,bV,bW,c3,bX,bY,C int32
var aC,bZ,b0,b1,W,aD,X,d,c4,b2,aE,Y,b3,aF,c5,D int32
var b4,Z,b5,b6,b7,o,b8,b9,ca,cb,cc,E,p,c6,c7,cd int32
var aG,q,c8,c9,ce,e,aa,cf,cg,ch,ci,cj,r,ck,cl,cm int32
var cn,co,F,s,da,db,cp,aH,t,dc,dd,cq,aI,cr,ab,ac int32
var cs,G,ct int32
var de,cu,cv,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,cw,aJ int64
var ad,cx,cy,cz,cA,cB,ae,cC int64
cD=m.G0
f=cD-256
m.G0=f
c= *_i32(a,uint32(l0)+4)
b=l1-c
cE= *_i32(a,uint32(l0)+184)
aK=int32(1)<<(uint(cE)%32)
af= *_i32(a,uint32(l0)+16)
if uint32(aK)<uint32(b-af){goto p
}
aL=af
q:cF= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+180)
cG= *_i32(a,uint32(g)+40)
de= *_i64(a,uint32(l1))
cu=de* -3523014627193847808
cH= *_i32(a,uint32(g)+36)
aM=base.I32_wrap_i64(int64(uint64(cu)>>(uint(base.I64_extend_i32_u(56-cH))%64)))
aN=2
aO=int32(uint32(aM)>>(uint(aN)%32))&1073741760
cI= *_i32(a,uint32(g)+92)
aP= *_i32(a,uint32(l0)+12)
aQ=6
aR= *_i32(a,uint32(l0)+196)
if uint32(aQ)<=uint32(aR){goto r
}
aS=aR
s:cv= *_i64(a,uint32(l0)+80)
ag= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l0)+92)
cJ= *_i32(a,uint32(l0)+220)
if cJ==0{goto t
}
*_i32(a,uint32(l0)+28)=b
w=base.I32_wrap_i64(int64(uint64(cu^cv)>>(uint(base.I64_extend_i32_u(56-ag))%64)))
u:if cF!=0{goto v
}
bm=aL
w:bn=cG+aO
O=c+aP
bo=int32(1)<<(uint(aS)%32)
cS= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cS+w
bp=w&255*16843009
bq=int32(uint32(w)>>2)&1073741760
P=H+bq
aq=int32(*_u8(a,uint32(P)))
ar=72
cw=0
x:br=ar+P
cT= *_i32(a,uint32(br-12))
bs=cT^bp
Q= -2139062144
bt=16843009
bu=2113665
cU= *_i32(a,uint32(br-16))
bv=cU^bp
aJ=base.I64_extend_i32_u(int32(uint32((bs|Q-bt|bs)&Q*bu)>>24)&240)|cw<<8|base.I64_extend_i32_u(int32(uint32((bv|Q-bt|bv)&Q*bu)>>28))
bw=ar-8
if 11<bw{ar=bw
cw=aJ
goto x
}
bx=I+bq<<2
if aJ== -1{goto y
}
ad=base.I64_rotr(aJ^-1,base.I64_extend_i32_u(aq))
x=0
R=bo
z:by=(base.I32_wrap_i64(base.I64_ctz(ad))+aq)&63
if by!=0{goto A
}
S=x
y=R
B:cx=(ad-1)&ad
if cx==0{z=S
A=y
goto b
}
if y!=0{ad=cx
x=S
R=y
goto z
}
z=S
A=y
b:bB=63
bC=(aq-1)&bB
if bC!=0{goto C
}
bD=bB
D:as=bD+bC
*_u8(a,uint32(P))=uint8(as)
*_u8(a,uint32(as+P))=uint8(w)
bE= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bE+1
*_i32(a,uint32(bx+as<<2))=bE
if z==0{goto E
}
bF=4
at=3
bG=l2-at
au=0
i=at
F:av= *_i32(a,uint32(f+au<<2))
aw=c+av
bH=3
cV= *_i32(a,uint32(aw+i-bH))
cW= *_i32(a,uint32(l1+i-bH))
if cV!=cW{U=i
goto d
}
if uint32(bG)<=uint32(l1){goto G
}
bI= *_i32(a,uint32(aw))
bJ= *_i32(a,uint32(l1))
if bI==bJ{goto H
}
l=int32(uint32(base.I32_ctz(bI^bJ))>>3)
e:if uint32(l)<=uint32(i){U=i
goto d
}
*_i32(a,uint32(l3))=b+at-av
if l1+l==l2{n=l
goto f
}
U=l
d:bQ=au+1
if bQ!=z{au=bQ
i=U
goto F
}
n=U
f:bR=aM&255*16843009
az=int32(*_u8(a,uint32(bn)))
aA= *_i32(a,uint32(g))
bS= *_i32(a,uint32(g)+4)
c1= *_i32(a,uint32(g)+12)
aB=72
cy=0
I:bT=aB+bn
c2= *_i32(a,uint32(bT-12))
bU=c2^bR
V= -2139062144
bV=16843009
bW=2113665
c3= *_i32(a,uint32(bT-16))
bX=c3^bR
cz=base.I64_extend_i32_u(int32(uint32((bU|V-bV|bU)&V*bW)>>24)&240)|cy<<8|base.I64_extend_i32_u(int32(uint32((bX|V-bV|bX)&V*bW)>>28))
bY=aB-8
if 11<bY{aB=bY
cy=cz
goto I
}
cA=cz^ -1
cB=cA<<(uint(base.I64_extend_i32_u(0-az))%64)|int64(uint64(cA)>>(uint(base.I64_extend_i32_u(az))%64))
if cB==0{G=n
goto a
}
if A==0{G=n
goto a
}
C=0
ae=cB
aC=A
J:bZ=(base.I32_wrap_i64(base.I64_ctz(ae))+az&63)&63
if bZ!=0{goto K
}
W=C
aD=aC
L:cC=(ae-1)&ae
if cC==0{X=W
goto g
}
if aD!=0{C=W
ae=cC
aC=aD
goto J
}
X=W
g:if X==0{G=n
goto a
}
d=l1+4
c4= *_i32(a,uint32(l1))
b2=X
aE=f
Y=n
M:b3= *_i32(a,uint32(aE))
aF=bS+b3
c5= *_i32(a,uint32(aF))
if c5!=c4{ac=Y
goto h
}
D=aF+4
b4=d+(aA-D)
if uint32(b4)<uint32(l2){goto N
}
Z=l2
O:b5=Z-3
if uint32(d)<uint32(b5){goto P
}
E=D
p=d
Q:if uint32(Z-1)<=uint32(p){aG=E
q=p
goto i
}
c6=int32(*_u16(a,uint32(E)))
c7=int32(*_u16(a,uint32(p)))
if c6!=c7{aG=E
q=p
goto i
}
cd=2
aG=E+cd
q=p+cd
i:if uint32(q)<uint32(Z){goto R
}
ce=q
S:e=ce-d
j:if aA==e+D{goto T
}
cr=e
U:ab=cr+4
if uint32(ab)<=uint32(Y){ac=Y
goto h
}
*_i32(a,uint32(l3))=aA+b+3-(b3+(bS+aP))
if l1+ab==l2{G=ab
goto a
}
ac=ab
h:cs=b2-1
if cs!=0{b2=cs
aE=aE+4
Y=ac
goto M
}
G=ac
a:m.G0=f+256
return G
p:aL=b-aK
goto q
r:aS=aQ
goto s
t:J=l0+44
u= *_i32(a,uint32(l0)+28)
if uint32(b-u)<385{goto V
}
if uint32(u)<=4294967199{goto W
}
aj=H
ak=I
X:h=b-32
a3=8
a4=1
a5=l1+a4
a6=h+c
a7=a5-a6+a4
if uint32(a3)<=uint32(a7){goto Y
}
a8=a7
Z:if uint32(a6)<=uint32(a5){goto aa
}
al=0
ab:if uint32(h+al)<=uint32(h){N=h
am=aj
an=ak
goto k
}
cN= *_i32(a,uint32(l0)+36)
di= *_i64(a,uint32(l0)+80)
L=h
a9=al
ac:dj= *_i64(a,uint32(L+c))
dk=int64(uint64(dj*-3523014627193847808^di)>>(uint(base.I64_extend_i32_u(56-cN))%64))
*_u32(a,uint32(J+L&7<<2))=uint32(dk)
ba=1
bb=a9-ba
if bb!=0{L=L+ba
a9=bb
goto ac
}
N=h
am=aj
an=ak
k:if uint32(N)<uint32(b){goto ad
}
ae: *_i32(a,uint32(l0)+28)=b
bl=J+b&7<<2
cR= *_i32(a,uint32(bl))
do= *_i64(a,uint32(b+c)+8)
dp=int64(uint64(do*-3523014627193847808^cv)>>(uint(base.I64_extend_i32_u(56-ag))%64))
*_u32(a,uint32(bl))=uint32(dp)
w=cR
goto u
V:N=u
am=H
an=I
goto k
W:K=0
af:aT=u+K
aU=2
aV=J+aT&7<<(uint(aU)%32)
aW= *_i32(a,uint32(aV))
df= *_i64(a,uint32(l0)+80)
dg= *_i64(a,uint32(K+(u+c+8)))
dh=int64(uint64(df^dg*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-ag))%64))
*_u32(a,uint32(aV))=uint32(dh)
aX=int32(uint32(aW)>>(uint(aU)%32))&1073741760
ah=H+aX
aY=63
cK=int32(*_u8(a,uint32(ah)))
aZ=(cK-1)&aY
if aZ!=0{goto ag
}
a0=aY
ah:ai=a0+aZ
*_u8(a,uint32(ah))=uint8(ai)
*_u8(a,uint32(ah+ai))=uint8(aW)
a1=2
*_i32(a,uint32(I+aX<<(uint(a1)%32)+ai<<(uint(a1)%32)))=aT
a2=K+1
if a2!=96{K=a2
goto af
}
cL= *_i32(a,uint32(l0)+92)
cM= *_i32(a,uint32(l0)+40)
aj=cM
ak=cL
goto X
ag:a0=0
goto ah
Y:a8=a3
goto Z
aa:al=a8
goto ab
ad:cO= *_i32(a,uint32(l0)+4)
cP= *_i32(a,uint32(l0)+36)
v=N
ai:bc=2
bd=J+v&7<<(uint(bc)%32)
be= *_i32(a,uint32(bd))
dl= *_i64(a,uint32(l0)+80)
dm= *_i64(a,uint32(v+(cO+8)))
dn=int64(uint64(dl^dm*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-cP))%64))
*_u32(a,uint32(bd))=uint32(dn)
bf=int32(uint32(be)>>(uint(bc)%32))&1073741760
ao=am+bf
bg=63
cQ=int32(*_u8(a,uint32(ao)))
bh=(cQ-1)&bg
if bh!=0{goto aj
}
bi=bg
ak:ap=bi+bh
*_u8(a,uint32(ao))=uint8(ap)
*_u8(a,uint32(ao+ap))=uint8(be)
bj=2
*_i32(a,uint32(an+bf<<(uint(bj)%32)+ap<<(uint(bj)%32)))=v
bk=v+1
if uint32(bk)<uint32(b){v=bk
goto ai
}
goto ae
aj:bi=0
goto ak
v:bm=af
goto w
y:z=0
A=bo
goto b
A:bz= *_i32(a,uint32(bx+by<<2))
if uint32(bz)<uint32(bm){z=x
A=R
goto b
}
*_i32(a,uint32(f+x<<2))=bz
bA=1
S=x+bA
y=R-bA
goto B
C:bD=0
goto D
E:n=3
goto f
l:if uint32(l2-1)<=uint32(j){k=j
ay=B
goto m
}
cX=int32(*_u16(a,uint32(B)))
cY=int32(*_u16(a,uint32(j)))
if cX!=cY{k=j
ay=B
goto m
}
bO=2
k=j+bO
ay=B+bO
m:if uint32(k)<uint32(l2){goto al
}
bP=k
am:l=bP-l1
goto e
G:j=l1
B=aw
goto l
H:T=0
an:bK=T+(av+(c+bF))
ax=T+(l1+bF)
if uint32(bG)<=uint32(ax){j=ax
B=bK
goto l
}
bL=T+4
bM= *_i32(a,uint32(bK))
bN= *_i32(a,uint32(ax))
if bM==bN{T=bL
goto an
}
l=int32(uint32(base.I32_ctz(bN^bM))>>3)+bL
goto e
al:cZ=int32(*_u8(a,uint32(ay)))
c0=int32(*_u8(a,uint32(k)))
bP=k+base.B2i32(cZ==c0)
goto am
K:b0= *_i32(a,uint32(aO<<(uint(aN)%32)+cI+bZ<<2))
if uint32(b0)<uint32(c1){X=C
goto g
}
*_i32(a,uint32(f+C<<2))=b0
b1=1
W=C+b1
aD=aC-b1
goto L
ao:e=int32(uint32(base.I32_ctz(b6^b7))>>3)
goto j
N:Z=b4
goto O
P:b6= *_i32(a,uint32(D))
b7= *_i32(a,uint32(d))
if b6!=b7{goto ao
}
ct=8
o=0
ap:b8=o+(l1+ct)
if uint32(b5)<=uint32(b8){goto aq
}
b9=o+4
ca= *_i32(a,uint32(o+(aF+ct)))
cb= *_i32(a,uint32(b8))
if ca==cb{o=b9
goto ap
}
e=int32(uint32(base.I32_ctz(cb^ca))>>3)+b9
goto j
aq:cc=4
E=D+o+cc
p=d+o+cc
goto Q
R:c8=int32(*_u8(a,uint32(aG)))
c9=int32(*_u8(a,uint32(q)))
ce=q+base.B2i32(c8==c9)
goto S
T:aa=d+e
cf=l2-3
if uint32(cf)<=uint32(aa){goto ar
}
cg= *_i32(a,uint32(O))
ch= *_i32(a,uint32(aa))
if cg!=ch{goto as
}
ci=4
cj=d+e
r=0
at:ck=cj+ci+r
if uint32(cf)<=uint32(ck){goto au
}
cl=r+4
cm= *_i32(a,uint32(r+(O+ci)))
cn= *_i32(a,uint32(ck))
if cm==cn{r=cl
goto at
}
aI=int32(uint32(base.I32_ctz(cm^cn))>>3)+cl
n:cr=aI+e
goto U
as:aI=int32(uint32(base.I32_ctz(cg^ch))>>3)
goto n
c:if uint32(t)<uint32(l2){goto av
}
cq=t
aw:aI=cq-aa
goto n
o:if uint32(l2-1)<=uint32(s){aH=F
t=s
goto c
}
da=int32(*_u16(a,uint32(F)))
db=int32(*_u16(a,uint32(s)))
if da!=db{aH=F
t=s
goto c
}
cp=2
aH=F+cp
t=s+cp
goto c
ar:F=O
s=aa
goto o
au:co=4
F=O+r+co
s=cj+r+co
goto o
av:dc=int32(*_u8(a,uint32(aH)))
dd=int32(*_u8(a,uint32(t)))
cq=t+base.B2i32(dc==dd)
goto aw
}
func Fn14886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dh,T,c,b,di,a4,av,a5,dj,U,V,dk,a6,B,dl,a7 int32
var a8,aw,W,X,dm,Y,C,Z,a9,ba,bb,bc,dn,do,bd,ax int32
var be,dp,bf,bg,ay,bh,bi,dq,dr,az,aA,i,bj,bk,bl,bm int32
var bn,bo,aB,ds,dt,aa,bp,du,bq,br,ab,aC,aD,dv,dw,D int32
var bs,bt,bu,dx,dy,bv,aE,bw,dz,bx,by,aF,bz,bA,bB,dA int32
var dB,E,bC,bD,bE,d,bF,dC,bG,bH,ac,aG,aH,bI,dD,bJ int32
var ad,bK,bL,dE,bM,bN,bO,F,ae,bP,bQ,bR,af,G,H,ag int32
var bS,bT,bU,aI,bV,bW,bX,bY,bZ,j,aJ,aK,aL,b0,dF,dG int32
var b1,b2,ah,b3,aM,b4,b5,b6,k,I,dH,dI,b7,l,aN,dJ int32
var dK,b8,n,ai,b9,aj,J,aO,ca,dL,cb,cc,dM,ak,e,aP int32
var aQ,K,aR,cd,aS,aT,dN,dO,L,ce,al,cf,cg,ch,o,ci int32
var cj,ck,cl,cm,N,p,dP,dQ,cn,aU,q,dR,dS,co,g,am int32
var cp,cq,cr,cs,ct,r,cu,cv,cw,cx,cy,O,s,dT,dU,cz int32
var aV,t,dV,dW,cA,aW,cB,an,ao,cC,aX,cD,cE,cF,u,cG int32
var cH,cI,cJ,cK,f,dX,aY,cL,ap,cM,aZ,dY,P,cN,aq,cO int32
var cP,cQ,v,cR,cS,cT,cU,cV,Q,w,dZ,d0,cW,a0,x,d1 int32
var d2,cX,h,ar,cY,cZ,c0,c1,c2,y,c3,c4,c5,c6,c7,R int32
var z,d3,d4,c8,a1,A,d5,d6,c9,a2,da,as,at,db,S,dc int32
var dd int32
var de,df,a3,au,dg int64
dh=m.G0
T=dh-256
m.G0=T
c= *_i32(a,uint32(l0)+4)
b=l1-c
di= *_i32(a,uint32(l0)+184)
a4=int32(1)<<(uint(di)%32)
av= *_i32(a,uint32(l0)+16)
if uint32(a4)<uint32(b-av){goto u
}
a5=av
v:dj= *_i32(a,uint32(l0)+24)
U= *_i32(a,uint32(l0)+196)
V=6
dk= *_i32(a,uint32(l1))
a6=dk* -1640531535
B= *_i32(a,uint32(l0)+180)
dl= *_i32(a,uint32(B)+192)
a7= *_i32(a,uint32(l0)+12)
if uint32(V)<=uint32(U){goto w
}
a8=U
x:de= *_i64(a,uint32(l0)+80)
aw= *_i32(a,uint32(l0)+36)
W= *_i32(a,uint32(l0)+40)
X= *_i32(a,uint32(l0)+92)
dm= *_i32(a,uint32(l0)+220)
if dm==0{goto y
}
*_i32(a,uint32(l0)+28)=b
E=int32(uint32(a6^base.I32_wrap_i64(de))>>(uint(24-aw)%32))
z:if dj!=0{goto A
}
bC=a5
B:if uint32(V)<uint32(U){goto C
}
bD=0
D:bE=2
d=c+a7
bF=int32(1)<<(uint(a8)%32)
dC= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=dC+E
bG=E&255*16843009
bH=int32(uint32(E)>>(uint(bE)%32))&1073741760
ac=W+bH
aG=int32(*_u8(a,uint32(ac)))
aH=72
df=0
E:bI=aH+ac
dD= *_i32(a,uint32(bI-12))
bJ=dD^bG
ad= -2139062144
bK=16843009
bL=2113665
dE= *_i32(a,uint32(bI-16))
bM=dE^bG
a3=base.I64_extend_i32_u(int32(uint32((bJ|ad-bK|bJ)&ad*bL)>>24)&240)|df<<8|base.I64_extend_i32_u(int32(uint32((bM|ad-bK|bM)&ad*bL)>>28))
bN=aH-8
if 11<bN{aH=bN
df=a3
goto E
}
bO=X+bH<<2
if a3== -1{goto F
}
F=0
ae=bF
au=base.I64_rotr(a3^-1,base.I64_extend_i32_u(aG))
G:bP=(base.I32_wrap_i64(base.I64_ctz(au))+aG)&63
if bP!=0{goto H
}
af=F
G=ae
I:dg=(au-1)&au
if dg==0{H=af
ag=G
goto b
}
if G!=0{F=af
ae=G
au=dg
goto G
}
H=af
ag=G
b:bS=63
bT=(aG-1)&bS
if bT!=0{goto J
}
bU=bS
K:aI=bU+bT
*_u8(a,uint32(ac))=uint8(aI)
*_u8(a,uint32(aI+ac))=uint8(E)
bV= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bV+1
*_i32(a,uint32(bO+aI<<2))=bV
bW=3
if H==0{aj=bW
goto e
}
bX=4
bY=3
bZ=l2-bY
j=bW
aJ=0
L:aK= *_i32(a,uint32(T+aJ<<2))
aL=c+aK
b0=3
dF= *_i32(a,uint32(aL+j-b0))
dG= *_i32(a,uint32(l1+j-b0))
if dF!=dG{ai=j
goto f
}
if uint32(bZ)<=uint32(l1){goto M
}
b1= *_i32(a,uint32(aL))
b2= *_i32(a,uint32(l1))
if b1==b2{goto N
}
n=int32(uint32(base.I32_ctz(b1^b2))>>3)
g:if uint32(n)<=uint32(j){ai=j
goto f
}
*_i32(a,uint32(l3))=b+bY-aK
if l1+n==l2{aj=n
goto e
}
ai=n
f:b9=aJ+1
if b9!=H{j=ai
aJ=b9
goto L
}
aj=ai
e:J= *_i32(a,uint32(B))
aO= *_i32(a,uint32(B)+4)
ca=J-(a7+aO)
dL= *_i32(a,uint32(B)+92)
cb=dL+int32(uint32(a6)>>(uint(34-dl)%32))<<(uint(bE)%32)<<2
cc= *_i32(a,uint32(cb)+12)
dM= *_i32(a,uint32(B)+100)
ak=ag+bD
if ak==0{goto O
}
e=l1+4
aP=3
if uint32(aP)<=uint32(ak){goto P
}
aQ=ak
Q:K=aj
aR=cb
cd=aQ
R:aS= *_i32(a,uint32(aR))
if aS==0{goto S
}
aT=aS+aO
dN= *_i32(a,uint32(aT))
dO= *_i32(a,uint32(l1))
if dN!=dO{ao=K
goto h
}
L=aT+4
ce=e+(J-L)
if uint32(ce)<uint32(l2){goto T
}
al=l2
U:cf=al-3
if uint32(e)<uint32(cf){goto V
}
N=L
p=e
W:if uint32(al-1)<=uint32(p){aU=N
q=p
goto i
}
dP=int32(*_u16(a,uint32(N)))
dQ=int32(*_u16(a,uint32(p)))
if dP!=dQ{aU=N
q=p
goto i
}
cn=2
aU=N+cn
q=p+cn
i:if uint32(q)<uint32(al){goto X
}
co=q
Y:g=co-e
j:if J==g+L{goto Z
}
cB=g
aa:an=cB+4
if uint32(an)<=uint32(K){ao=K
goto h
}
*_i32(a,uint32(l3))=b+ca+aP-aS
if an+l1==l2{S=an
goto a
}
ao=an
h:cC=cd-1
if cC!=0{K=ao
aR=aR+4
cd=cC
goto R
}
aX=ao
cD=aQ
ab:cE=ak-cD
cF=cc&255
if uint32(cE)<uint32(cF){goto ac
}
u=cF
ad:if u==0{S=aX
goto a
}
cG=u&3
if 4<=uint32(u){goto ae
}
af:cJ=cG
ag:cK=cJ-1
if cK!=0{cJ=cK
goto ag
}
ah:f=l1+4
dX= *_i32(a,uint32(l1))
aY=dM+int32(uint32(cc)>>8)<<2
cL=u
ap=aX
ai:cM= *_i32(a,uint32(aY))
aZ=aO+cM
dY= *_i32(a,uint32(aZ))
if dY!=dX{at=ap
goto k
}
P=aZ+4
cN=f+(J-P)
if uint32(cN)<uint32(l2){goto aj
}
aq=l2
ak:cO=aq-3
if uint32(f)<uint32(cO){goto al
}
Q=P
w=f
am:if uint32(aq-1)<=uint32(w){a0=Q
x=w
goto l
}
dZ=int32(*_u16(a,uint32(Q)))
d0=int32(*_u16(a,uint32(w)))
if dZ!=d0{a0=Q
x=w
goto l
}
cW=2
a0=Q+cW
x=w+cW
l:if uint32(x)<uint32(aq){goto an
}
cX=x
ao:h=cX-f
m:if J==h+P{goto ap
}
da=h
aq:as=da+4
if uint32(as)<=uint32(ap){at=ap
goto k
}
*_i32(a,uint32(l3))=b+ca+3-cM
if l1+as==l2{S=as
goto a
}
at=as
k:db=cL-1
if db!=0{aY=aY+4
cL=db
ap=at
goto ai
}
S=at
a:m.G0=T+256
return S
u:a5=b-a4
goto v
w:a8=V
goto x
y:Y=l0+44
C= *_i32(a,uint32(l0)+28)
if uint32(b-C)<385{goto ar
}
if uint32(C)<=4294967199{goto as
}
az=X
aA=W
at:i=b-32
bj=8
bk=1
bl=l1+bk
bm=i+c
bn=bl-bm+bk
if uint32(bj)<=uint32(bn){goto au
}
bo=bn
av:if uint32(bm)<=uint32(bl){goto aw
}
aB=0
ax:if uint32(i+aB)<=uint32(i){ab=i
aC=az
aD=aA
goto n
}
ds= *_i32(a,uint32(l0)+36)
dt= *_i32(a,uint32(l0)+80)
aa=i
bp=aB
ay:du= *_i32(a,uint32(aa+c))
*_i32(a,uint32(Y+aa&7<<2))=int32(uint32(du*-1640531535^dt)>>(uint(24-ds)%32))
bq=1
br=bp-bq
if br!=0{aa=aa+bq
bp=br
goto ay
}
ab=i
aC=az
aD=aA
n:if uint32(ab)<uint32(b){goto az
}
aA: *_i32(a,uint32(l0)+28)=b
bB=Y+b&7<<2
dA= *_i32(a,uint32(bB))
dB= *_i32(a,uint32(b+c)+8)
*_i32(a,uint32(bB))=int32(uint32(base.I32_wrap_i64(de)^dB*-1640531535)>>(uint(24-aw)%32))
E=dA
goto z
ar:ab=C
aC=X
aD=W
goto n
as:Z=0
aB:a9=C+Z
ba=2
bb=Y+a9&7<<(uint(ba)%32)
bc= *_i32(a,uint32(bb))
dn= *_i32(a,uint32(l0)+80)
do= *_i32(a,uint32(Z+(C+c+8)))
*_i32(a,uint32(bb))=int32(uint32(dn^do*-1640531535)>>(uint(24-aw)%32))
bd=int32(uint32(bc)>>(uint(ba)%32))&1073741760
ax=W+bd
be=63
dp=int32(*_u8(a,uint32(ax)))
bf=(dp-1)&be
if bf!=0{goto aC
}
bg=be
aD:ay=bg+bf
*_u8(a,uint32(ax))=uint8(ay)
*_u8(a,uint32(ax+ay))=uint8(bc)
bh=2
*_i32(a,uint32(X+bd<<(uint(bh)%32)+ay<<(uint(bh)%32)))=a9
bi=Z+1
if bi!=96{Z=bi
goto aB
}
dq= *_i32(a,uint32(l0)+40)
dr= *_i32(a,uint32(l0)+92)
az=dr
aA=dq
goto at
aC:bg=0
goto aD
au:bo=bj
goto av
aw:aB=bo
goto ax
az:dv= *_i32(a,uint32(l0)+4)
dw= *_i32(a,uint32(l0)+36)
D=ab
aE:bs=2
bt=Y+D&7<<(uint(bs)%32)
bu= *_i32(a,uint32(bt))
dx= *_i32(a,uint32(l0)+80)
dy= *_i32(a,uint32(D+(dv+8)))
*_i32(a,uint32(bt))=int32(uint32(dx^dy*-1640531535)>>(uint(24-dw)%32))
bv=int32(uint32(bu)>>(uint(bs)%32))&1073741760
aE=aD+bv
bw=63
dz=int32(*_u8(a,uint32(aE)))
bx=(dz-1)&bw
if bx!=0{goto aF
}
by=bw
aG:aF=by+bx
*_u8(a,uint32(aE))=uint8(aF)
*_u8(a,uint32(aE+aF))=uint8(bu)
bz=2
*_i32(a,uint32(aC+bv<<(uint(bz)%32)+aF<<(uint(bz)%32)))=D
bA=D+1
if uint32(bA)<uint32(b){D=bA
goto aE
}
goto aA
aF:by=0
goto aG
A:bC=av
goto B
C:bD=int32(1)<<(uint(U-V)%32)
goto D
F:H=0
ag=bF
goto b
H:bQ= *_i32(a,uint32(bO+bP<<2))
if uint32(bQ)<uint32(bC){H=F
ag=ae
goto b
}
*_i32(a,uint32(T+F<<2))=bQ
bR=1
af=F+bR
G=ae-bR
goto I
J:bU=0
goto K
o:if uint32(l2-1)<=uint32(k){l=k
aN=I
goto p
}
dH=int32(*_u16(a,uint32(I)))
dI=int32(*_u16(a,uint32(k)))
if dH!=dI{l=k
aN=I
goto p
}
b7=2
l=k+b7
aN=I+b7
p:if uint32(l)<uint32(l2){goto aH
}
b8=l
aI:n=b8-l1
goto g
M:k=l1
I=aL
goto o
N:ah=0
aJ:b3=ah+(aK+(c+bX))
aM=ah+(l1+bX)
if uint32(bZ)<=uint32(aM){k=aM
I=b3
goto o
}
b4=ah+4
b5= *_i32(a,uint32(b3))
b6= *_i32(a,uint32(aM))
if b5==b6{ah=b4
goto aJ
}
n=int32(uint32(base.I32_ctz(b6^b5))>>3)+b4
goto g
aH:dJ=int32(*_u8(a,uint32(aN)))
dK=int32(*_u8(a,uint32(l)))
b8=l+base.B2i32(dJ==dK)
goto aI
O:aX=aj
cD=0
goto ab
P:aQ=aP
goto Q
S:S=K
goto a
aK:g=int32(uint32(base.I32_ctz(cg^ch))>>3)
goto j
T:al=ce
goto U
V:cg= *_i32(a,uint32(L))
ch= *_i32(a,uint32(e))
if cg!=ch{goto aK
}
dc=8
o=0
aL:ci=o+(l1+dc)
if uint32(cf)<=uint32(ci){goto aM
}
cj=o+4
ck= *_i32(a,uint32(o+(aT+dc)))
cl= *_i32(a,uint32(ci))
if ck==cl{o=cj
goto aL
}
g=int32(uint32(base.I32_ctz(cl^ck))>>3)+cj
goto j
aM:cm=4
N=L+o+cm
p=e+o+cm
goto W
X:dR=int32(*_u8(a,uint32(aU)))
dS=int32(*_u8(a,uint32(q)))
co=q+base.B2i32(dR==dS)
goto Y
Z:am=e+g
cp=l2-3
if uint32(cp)<=uint32(am){goto aN
}
cq= *_i32(a,uint32(d))
cr= *_i32(a,uint32(am))
if cq!=cr{goto aO
}
cs=4
ct=e+g
r=0
aP:cu=ct+cs+r
if uint32(cp)<=uint32(cu){goto aQ
}
cv=r+4
cw= *_i32(a,uint32(r+(d+cs)))
cx= *_i32(a,uint32(cu))
if cw==cx{r=cv
goto aP
}
aW=int32(uint32(base.I32_ctz(cw^cx))>>3)+cv
q:cB=aW+g
goto aa
aO:aW=int32(uint32(base.I32_ctz(cq^cr))>>3)
goto q
c:if uint32(t)<uint32(l2){goto aR
}
cA=t
aS:aW=cA-am
goto q
r:if uint32(l2-1)<=uint32(s){aV=O
t=s
goto c
}
dT=int32(*_u16(a,uint32(O)))
dU=int32(*_u16(a,uint32(s)))
if dT!=dU{aV=O
t=s
goto c
}
cz=2
aV=O+cz
t=s+cz
goto c
aN:O=d
s=am
goto r
aQ:cy=4
O=d+r+cy
s=ct+r+cy
goto r
aR:dV=int32(*_u8(a,uint32(aV)))
dW=int32(*_u8(a,uint32(t)))
cA=t+base.B2i32(dV==dW)
goto aS
ac:u=cE
goto ad
ae:cH=0
aT:cI=cH+4
if u&252!=cI{cH=cI
goto aT
}
if cG==0{goto ah
}
goto af
aU:h=int32(uint32(base.I32_ctz(cP^cQ))>>3)
goto m
aj:aq=cN
goto ak
al:cP= *_i32(a,uint32(P))
cQ= *_i32(a,uint32(f))
if cP!=cQ{goto aU
}
dd=8
v=0
aV:cR=v+(l1+dd)
if uint32(cO)<=uint32(cR){goto aW
}
cS=v+4
cT= *_i32(a,uint32(v+(aZ+dd)))
cU= *_i32(a,uint32(cR))
if cT==cU{v=cS
goto aV
}
h=int32(uint32(base.I32_ctz(cU^cT))>>3)+cS
goto m
aW:cV=4
Q=P+v+cV
w=f+v+cV
goto am
an:d1=int32(*_u8(a,uint32(a0)))
d2=int32(*_u8(a,uint32(x)))
cX=x+base.B2i32(d1==d2)
goto ao
ap:ar=f+h
cY=l2-3
if uint32(cY)<=uint32(ar){goto aX
}
cZ= *_i32(a,uint32(d))
c0= *_i32(a,uint32(ar))
if cZ!=c0{goto aY
}
c1=4
c2=f+h
y=0
aZ:c3=c2+c1+y
if uint32(cY)<=uint32(c3){goto a0
}
c4=y+4
c5= *_i32(a,uint32(y+(d+c1)))
c6= *_i32(a,uint32(c3))
if c5==c6{y=c4
goto aZ
}
a2=int32(uint32(base.I32_ctz(c5^c6))>>3)+c4
s:da=a2+h
goto aq
aY:a2=int32(uint32(base.I32_ctz(cZ^c0))>>3)
goto s
d:if uint32(A)<uint32(l2){goto a1
}
c9=A
a2:a2=c9-ar
goto s
t:if uint32(l2-1)<=uint32(z){a1=R
A=z
goto d
}
d3=int32(*_u16(a,uint32(R)))
d4=int32(*_u16(a,uint32(z)))
if d3!=d4{a1=R
A=z
goto d
}
c8=2
a1=R+c8
A=z+c8
goto d
aX:R=d
z=ar
goto t
a0:c7=4
R=d+y+c7
z=c2+y+c7
goto t
a1:d5=int32(*_u8(a,uint32(a1)))
d6=int32(*_u8(a,uint32(A)))
c9=A+base.B2i32(d5==d6)
goto a2
}
func Fn14894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dI,g,by,bz,b,n,c,f,aV,aE,dJ,bA,F,bB,bC,bD int32
var bE,ai,bF,aj,bG,bH,d,e,ak,aW,bI,bJ,bK,bL,aX,k int32
var dK,aF,dL,dM,o,al,aY,bM,aG,bN,bO,bP,G,bQ,bR,bS int32
var bT,bU,am,H,dN,dO,bV,aZ,I,dP,dQ,bW,t,aH,bX,bY int32
var bZ,b0,b1,J,b2,b3,b4,b5,b6,an,K,dR,dS,b7,a0,L int32
var dT,dU,b8,a1,b9,u,ca,dV,dW,dX,v,dY,aI,a2,dZ,a3 int32
var p,ao,N,O,a4,cb,P,d0,cc,a5,d1,d2,q,ap,a6,cd int32
var aJ,ce,cf,cg,Q,ch,ci,cj,ck,cl,aq,R,d3,d4,cm,a7 int32
var S,d5,d6,cn,w,aK,co,cp,cq,cr,cs,T,ct,cu,cv,cw int32
var cx,ar,U,d7,d8,cy,a8,V,d9,ea,cz,a9,ba,cA,cB,W int32
var x,y,eb,ec,ed,X,bb,cC,bc,l,z,A,cD,aL,ee,bd int32
var be,as,aM,bf,ef,eg,cE,cF,cG,aN,aO,r,bg,bh,bi,B int32
var C,aP,at,Y,cH,cI,cJ,cK,cL,cM,au,Z,cN,cO,cP,cQ int32
var aa,bj,cR,bk,bl,cS,eh,bm,cT,cU,cV,cW,cX,i,j,ei int32
var cY,ej,cZ,ek,c0,el,c1,em,c2,en,c3,eo,c4,ep,c5,c6 int32
var eq,bn,er,c7,es,et,D,c8,eu,c9,aQ,ev,h,bo,da,bp int32
var av,bq,aR,br,aw,ew,db,bs,ex,ey,dc,s,ax,bt,dd,aS int32
var de,df,dg,ab,dh,di,dj,dk,dl,ay,ac,ez,eA,dm,bu,ad int32
var eB,eC,dn,E,aT,do,dp,dq,dr,ds,ae,dt,du,dv,dw,dx int32
var az,af,eD,eE,dy,bv,ag,eF,eG,dz,bw,bx,dA,eH,ah,dB int32
var eI,dC,eJ,dD,aU,aA,aB,aC,aD,dE,dF,dG,dH int32
var eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ int64
_,_,_,_,_=dK,dY,d0,ee,ew
dI=m.G0
g=dI-16
m.G0=g
by= *_i32(a,uint32(l2)+4)
bz= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
n= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+12)
f=n+c
aV= *_i32(a,uint32(l0)+180)
aE= *_i32(a,uint32(aV)+4)
dJ= *_i32(a,uint32(aV)+12)
bA=aE+dJ
F= *_i32(a,uint32(aV))
bB=base.B2i32(l3-f==bA-F)
if bB<l4-8{goto A
}
dE=l3
dF=bz
dG=by
B: *_i32(a,uint32(l2)+4)=dG
*_i32(a,uint32(l2))=dF
m.G0=g+16
return b-dE
A:bC=4
bD= *_i32(a,uint32(l0)+200)
if uint32(bD)<=uint32(bC){goto C
}
bE=bD
D:ai=b-8
bF=1
aj=b-32
bG=aE-F+c
bH=aE-bG
d=l3
e=l3+bB
ak=bz
aW=by
E:bI=1
bJ=e+bI
bK=0
bL=ak+n
aX=e-bL
k=aX+bI
if 4294967292<uint32(k-c){u=bK
goto j
}
dK=base.B2i32(uint32(k)<uint32(c))
if uint32(k)<uint32(c){goto F
}
aF=n+k
G:dL= *_i32(a,uint32(aF))
dM= *_i32(a,uint32(bJ))
if dL!=dM{u=bK
goto j
}
o=e+5
al=aF+4
if uint32(k)<uint32(c){goto H
}
aY=b
I:bM=o+(aY-al)
if uint32(bM)<uint32(b){goto J
}
aG=b
K:bN=aG-3
if uint32(o)<uint32(bN){goto L
}
am=al
H=o
M:if uint32(aG-1)<=uint32(H){aZ=am
I=H
goto k
}
dN=int32(*_u16(a,uint32(am)))
dO=int32(*_u16(a,uint32(H)))
if dN!=dO{aZ=am
I=H
goto k
}
bV=2
aZ=am+bV
I=H+bV
k:if uint32(I)<uint32(aG){goto N
}
bW=I
O:t=bW-o
l:if aY==t+al{goto P
}
b9=t
Q:u=b9+4
j: *_i32(a,uint32(g)+12)=999999999
ca=bE-4
switch ca{case 0:goto R
case 1:goto S
default:}
dX=Fn14858(m,l0,e,b,g+12)
a=m.M
v=dX
m:dY=base.B2i32(uint32(u)<uint32(v))
if uint32(u)<uint32(v){goto T
}
aI=u
U:if 4<=uint32(aI){goto V
}
c7=e-d
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(c7))
aA=d
aB=e+int32(uint32(c7)>>8)+1
aC=ak
aD=aW
b:if uint32(aB)<uint32(ai){d=aA
e=aB
ak=aC
aW=aD
goto E
}
dE=aA
dF=aC
dG=aD
goto B
C:bE=bC
goto D
F:aF=aE+(k-bG)
goto G
H:aY=F
goto I
W:t=int32(uint32(base.I32_ctz(bO^bP))>>3)
goto l
J:aG=bM
goto K
L:bO= *_i32(a,uint32(al))
bP= *_i32(a,uint32(o))
if bO!=bP{goto W
}
G=0
X:bQ=G+(e+9)
if uint32(bN)<=uint32(bQ){goto Y
}
bR=G+4
bS= *_i32(a,uint32(G+(aF+8)))
bT= *_i32(a,uint32(bQ))
if bS==bT{G=bR
goto X
}
t=int32(uint32(base.I32_ctz(bT^bS))>>3)+bR
goto l
Y:bU=4
am=al+G+bU
H=o+G+bU
goto M
N:dP=int32(*_u8(a,uint32(aZ)))
dQ=int32(*_u8(a,uint32(I)))
bW=I+base.B2i32(dP==dQ)
goto O
P:aH=o+t
bX=b-3
if uint32(bX)<=uint32(aH){goto Z
}
bY= *_i32(a,uint32(f))
bZ= *_i32(a,uint32(aH))
if bY!=bZ{goto aa
}
b0=4
b1=o+t
J=0
ab:b2=b1+b0+J
if uint32(bX)<=uint32(b2){goto ac
}
b3=J+4
b4= *_i32(a,uint32(J+(f+b0)))
b5= *_i32(a,uint32(b2))
if b4==b5{J=b3
goto ab
}
a1=int32(uint32(base.I32_ctz(b4^b5))>>3)+b3
n:b9=a1+t
goto Q
aa:a1=int32(uint32(base.I32_ctz(bY^bZ))>>3)
goto n
c:if uint32(L)<uint32(b){goto ad
}
b8=L
ae:a1=b8-aH
goto n
o:if uint32(b-1)<=uint32(K){a0=an
L=K
goto c
}
dR=int32(*_u16(a,uint32(an)))
dS=int32(*_u16(a,uint32(K)))
if dR!=dS{a0=an
L=K
goto c
}
b7=2
a0=an+b7
L=K+b7
goto c
Z:an=f
K=aH
goto o
ac:b6=4
an=f+J+b6
K=b1+J+b6
goto o
ad:dT=int32(*_u8(a,uint32(a0)))
dU=int32(*_u8(a,uint32(L)))
b8=L+base.B2i32(dT==dU)
goto ae
d: *_i32(a,uint32(D))=A
*_u16(a,uint32(D)+4)=uint16(B)
c8=bg-3
if 65536<=uint32(c8){goto af
}
ag: *_u16(a,uint32(D)+6)=uint16(c8)
c9=D+8
*_i32(a,uint32(l1)+4)=c9
aQ=r+bg
ev= *_i32(a,uint32(l0)+220)
if ev!=0{goto ah
}
ai:if uint32(ai)<uint32(aQ){goto aj
}
bo=aQ
bp=c9
bq=bi
br=bh
h=bo
da=bp
av=bq
aR=br
ak:aw=h-(av+n)
if 4294967292<uint32(aw-c){goto p
}
ew=base.B2i32(uint32(aw)<uint32(c))
if uint32(aw)<uint32(c){goto al
}
db=n
am:bs=db+aw
ex= *_i32(a,uint32(bs))
ey= *_i32(a,uint32(h))
if ex!=ey{goto p
}
dc=4
s=h+dc
ax=bs+dc
if uint32(aw)<uint32(c){goto an
}
bt=b
ao:dd=s+(bt-ax)
if uint32(dd)<uint32(b){goto ap
}
aS=b
aq:de=aS-3
if uint32(s)<uint32(de){goto ar
}
ay=ax
ac=s
as:if uint32(aS-1)<=uint32(ac){bu=ay
ad=ac
goto q
}
ez=int32(*_u16(a,uint32(ay)))
eA=int32(*_u16(a,uint32(ac)))
if ez!=eA{bu=ay
ad=ac
goto q
}
dm=2
bu=ay+dm
ad=ac+dm
q:if uint32(ad)<uint32(aS){goto at
}
dn=ad
au:E=dn-s
r:if bt==E+ax{goto av
}
bx=E
aw:if uint32(h)<=uint32(aj){goto ax
}
ah=da
ay:dB=1
*_i32(a,uint32(ah))=dB
eI=0
*_u16(a,uint32(ah)+4)=uint16(eI)
dC=bx+dB
if 65536<=uint32(dC){goto az
}
aA: *_u16(a,uint32(ah)+6)=uint16(dC)
dD=ah+8
*_i32(a,uint32(l1)+4)=dD
aU=h+bx+4
if uint32(aU)<=uint32(ai){bo=aU
bp=dD
bq=aR
br=av
h=bo
da=bp
av=bq
aR=br
goto ak
}
aA=aU
aB=aU
aC=av
aD=aR
goto b
s:es= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=es+B
et= *_i32(a,uint32(l1)+4)
D=et
goto d
S:dW=Fn14857(m,l0,e,b,g+12)
a=m.M
v=dW
goto m
R:dV=Fn14856(m,l0,e,b,g+12)
a=m.M
v=dV
goto m
T:aI=v
goto U
V:if uint32(u)<uint32(v){goto aB
}
a2=bJ
aC:dZ= *_i32(a,uint32(g)+12)
if uint32(u)<uint32(v){goto aD
}
a3=1
aE:if uint32(ai)<=uint32(e){l=a2
z=aI
A=a3
goto e
}
p=0
ao=a2
N=aI
O=a3
aF:a4=p+e
cb=1
P=a4+cb
if 4294967292<uint32(p+(e+(0-c)-bL)+cb){W=ao
x=N
y=O
goto a
}
d0=base.B2i32(uint32(p+k)<uint32(c))
if uint32(p+k)<uint32(c){goto aG
}
cc=aX+(n+bF)
aH:a5=cc+p
d1= *_i32(a,uint32(a5))
d2= *_i32(a,uint32(P))
if d1!=d2{W=ao
x=N
y=O
goto a
}
q=a4+5
ap=a5+4
if uint32(p+k)<uint32(c){goto aI
}
a6=b
aJ:cd=q+(a6-ap)
if uint32(cd)<uint32(b){goto aK
}
aJ=b
aL:ce=aJ-3
if uint32(q)<uint32(ce){goto aM
}
aq=ap
R=q
aN:if uint32(aJ-1)<=uint32(R){a7=aq
S=R
goto t
}
d3=int32(*_u16(a,uint32(aq)))
d4=int32(*_u16(a,uint32(R)))
if d3!=d4{a7=aq
S=R
goto t
}
cm=2
a7=aq+cm
S=R+cm
t:if uint32(S)<uint32(aJ){goto aO
}
cn=S
aP:w=cn-q
u:if a6==w+ap{goto aQ
}
ba=w
aR:if 4294967291<uint32(ba){W=ao
x=N
y=O
goto a
}
cA=3
cB=ba+4
if cB*cA<=base.I32_clz(O)+N*cA-30{W=ao
x=N
y=O
goto a
}
W=P
x=cB
y=1
a: *_i32(a,uint32(g)+8)=999999999
switch ca{case 0:goto aS
case 1:goto aT
default:}
ed=Fn14858(m,l0,P,b,g+8)
a=m.M
X=ed
v:if uint32(X)<4{l=W
z=x
A=y
goto e
}
bb= *_i32(a,uint32(g)+8)
cC=2
if base.I32_clz(bb)+X<<(uint(cC)%32)-31<=base.I32_clz(y)+x<<(uint(cC)%32)-27{l=W
z=x
A=y
goto e
}
bc=p+1
if ai-e!=bc{p=bc
ao=P
N=X
O=bb
goto aF
}
l=bc+e
z=X
A=bb
e:if uint32(A)<4{goto aU
}
if uint32(l)<=uint32(d){aN=l
aO=z
goto f
}
cD=l-(A+n)
aL=cD+3
ee=base.B2i32(uint32(aL)<uint32(c))
if uint32(aL)<uint32(c){goto aV
}
bd=n
aW:if uint32(aL)<uint32(c){goto aX
}
be=f
aY:if uint32(bd+aL)<=uint32(be){aN=l
aO=z
goto f
}
as=l-1
aM=cD+bd+2
bf=z
aZ:ef=int32(*_u8(a,uint32(as)))
eg=int32(*_u8(a,uint32(aM)))
if ef!=eg{goto a0
}
cE=1
cF=as-cE
cG=bf+cE
if uint32(d)<uint32(as){goto a1
}
a2:aN=cF+1
aO=cG
f:r=aN
bg=aO
bh=A-3
bi=ak
a3:B=r-d
C= *_i32(a,uint32(l1)+12)
if uint32(r)<=uint32(aj){goto a4
}
if uint32(d)<=uint32(aj){goto a5
}
aa=d
bj=C
a6:if uint32(r)<=uint32(aa){goto g
}
cR=(r-aa)&7
if cR==0{goto a7
}
bk=bj
bl=aa
cS=cR
a8:eh=int32(*_u8(a,uint32(bl)))
*_u8(a,uint32(bk))=uint8(eh)
bm=1
cT=bk+bm
cU=bl+bm
cV=cS-bm
if cV!=0{bk=cT
bl=cU
cS=cV
goto a8
}
cW=cT
cX=cU
a9:if 4294967288<uint32(aa-r){goto g
}
i=cW
j=cX
ba:ei=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(i))=uint8(ei)
cY=1
ej=int32(*_u8(a,uint32(j+cY)))
*_u8(a,uint32(i+cY))=uint8(ej)
cZ=2
ek=int32(*_u8(a,uint32(j+cZ)))
*_u8(a,uint32(i+cZ))=uint8(ek)
c0=3
el=int32(*_u8(a,uint32(j+c0)))
*_u8(a,uint32(i+c0))=uint8(el)
c1=4
em=int32(*_u8(a,uint32(j+c1)))
*_u8(a,uint32(i+c1))=uint8(em)
c2=5
en=int32(*_u8(a,uint32(j+c2)))
*_u8(a,uint32(i+c2))=uint8(en)
c3=6
eo=int32(*_u8(a,uint32(j+c3)))
*_u8(a,uint32(i+c3))=uint8(eo)
c4=7
ep=int32(*_u8(a,uint32(j+c4)))
*_u8(a,uint32(i+c4))=uint8(ep)
c5=8
c6=j+c5
if c6!=r{i=i+c5
j=c6
goto ba
}
g:eq= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=eq+B
bn= *_i32(a,uint32(l1)+4)
if uint32(B)<65536{D=bn
goto d
}
*_i32(a,uint32(l1)+36)=1
er= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bn-er)>>3
D=bn
goto d
aB:a2=e
goto aC
aD:a3=dZ
goto aE
aG:cc=aX+(F-c+bF)
goto aH
aI:a6=F
goto aJ
bb:w=int32(uint32(base.I32_ctz(cf^cg))>>3)
goto u
aK:aJ=cd
goto aL
aM:cf= *_i32(a,uint32(ap))
cg= *_i32(a,uint32(q))
if cf!=cg{goto bb
}
Q=0
bc:ch=Q+(a4+9)
if uint32(ce)<=uint32(ch){goto bd
}
ci=Q+4
cj= *_i32(a,uint32(Q+(a5+8)))
ck= *_i32(a,uint32(ch))
if cj==ck{Q=ci
goto bc
}
w=int32(uint32(base.I32_ctz(ck^cj))>>3)+ci
goto u
bd:cl=4
aq=ap+Q+cl
R=q+Q+cl
goto aN
aO:d5=int32(*_u8(a,uint32(a7)))
d6=int32(*_u8(a,uint32(S)))
cn=S+base.B2i32(d5==d6)
goto aP
aQ:aK=q+w
co=b-3
if uint32(co)<=uint32(aK){goto be
}
cp= *_i32(a,uint32(f))
cq= *_i32(a,uint32(aK))
if cp!=cq{goto bf
}
cr=4
cs=q+w
T=0
bg:ct=cs+cr+T
if uint32(co)<=uint32(ct){goto bh
}
cu=T+4
cv= *_i32(a,uint32(T+(f+cr)))
cw= *_i32(a,uint32(ct))
if cv==cw{T=cu
goto bg
}
a9=int32(uint32(base.I32_ctz(cv^cw))>>3)+cu
w:ba=a9+w
goto aR
bf:a9=int32(uint32(base.I32_ctz(cp^cq))>>3)
goto w
h:if uint32(V)<uint32(b){goto bi
}
cz=V
bj:a9=cz-aK
goto w
x:if uint32(b-1)<=uint32(U){a8=ar
V=U
goto h
}
d7=int32(*_u16(a,uint32(ar)))
d8=int32(*_u16(a,uint32(U)))
if d7!=d8{a8=ar
V=U
goto h
}
cy=2
a8=ar+cy
V=U+cy
goto h
be:ar=f
U=aK
goto x
bh:cx=4
ar=f+T+cx
U=cs+T+cx
goto x
bi:d9=int32(*_u8(a,uint32(a8)))
ea=int32(*_u8(a,uint32(V)))
cz=V+base.B2i32(d9==ea)
goto bj
aT:ec=Fn14857(m,l0,P,b,g+8)
a=m.M
X=ec
goto v
aS:eb=Fn14856(m,l0,P,b,g+8)
a=m.M
X=eb
goto v
aU:r=l
bg=z
bh=ak
bi=aW
goto a3
aV:bd=bH
goto aW
aX:be=bA
goto aY
a0:aN=as+1
aO=bf
goto f
a1:if uint32(be)<uint32(aM){as=cF
aM=aM-1
bf=cG
goto aZ
}
goto a2
a4:eK= *_i64(a,uint32(d))
eL= *_i64(a,uint32(d)+8)
*_i64(a,uint32(C)+8)=eL
*_i64(a,uint32(C))=eK
if uint32(B)<17{goto s
}
eM= *_i64(a,uint32(d)+16)
aP= *_i32(a,uint32(l1)+12)
eN= *_i64(a,uint32(d)+24)
*_i64(a,uint32(aP)+24)=eN
*_i64(a,uint32(aP)+16)=eM
if uint32(B)<33{goto s
}
at=d+48
Y=aP+32
bk:cH=16
cI=at-cH
eO= *_i64(a,uint32(cI))
eP= *_i64(a,uint32(cI)+8)
*_i64(a,uint32(Y)+8)=eP
*_i64(a,uint32(Y))=eO
eQ= *_i64(a,uint32(at))
eR= *_i64(a,uint32(at)+8)
*_i64(a,uint32(Y+24))=eR
*_i64(a,uint32(Y+cH))=eQ
cJ=32
cK=Y+cJ
if uint32(cK)<uint32(aP+B){at=at+cJ
Y=cK
goto bk
}
goto g
a5:eS= *_i64(a,uint32(d))
eT= *_i64(a,uint32(d)+8)
*_i64(a,uint32(C)+8)=eT
*_i64(a,uint32(C))=eS
cL=aj-d
cM=C+cL
if 17<=uint32(cL){goto bl
}
bm:aa=aj
bj=cM
goto a6
bl:au=d+32
Z=C+16
bn:cN=16
cO=au-cN
eU= *_i64(a,uint32(cO))
eV= *_i64(a,uint32(cO)+8)
*_i64(a,uint32(Z)+8)=eV
*_i64(a,uint32(Z))=eU
eW= *_i64(a,uint32(au))
eX= *_i64(a,uint32(au)+8)
*_i64(a,uint32(Z+24))=eX
*_i64(a,uint32(Z+cN))=eW
cP=32
cQ=Z+cP
if uint32(cQ)<uint32(cM){au=au+cP
Z=cQ
goto bn
}
goto bm
a7:cW=bj
cX=aa
goto a9
af: *_i32(a,uint32(l1)+36)=2
eu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(D-eu)>>3
goto ag
ah: *_i32(a,uint32(l0)+220)=0
goto ai
aj:aA=aQ
aB=aQ
aC=bh
aD=bi
goto b
bo:aA=h
aB=h
aC=aR
aD=av
goto b
p:goto bo
al:db=bH
goto am
an:bt=F
goto ao
bp:E=int32(uint32(base.I32_ctz(df^dg))>>3)
goto r
ap:aS=dd
goto aq
ar:df= *_i32(a,uint32(ax))
dg= *_i32(a,uint32(s))
if df!=dg{goto bp
}
dH=8
ab=0
bq:dh=ab+(h+dH)
if uint32(de)<=uint32(dh){goto br
}
di=ab+4
dj= *_i32(a,uint32(ab+(bs+dH)))
dk= *_i32(a,uint32(dh))
if dj==dk{ab=di
goto bq
}
E=int32(uint32(base.I32_ctz(dk^dj))>>3)+di
goto r
br:dl=4
ay=ax+ab+dl
ac=s+ab+dl
goto as
at:eB=int32(*_u8(a,uint32(bu)))
eC=int32(*_u8(a,uint32(ad)))
dn=ad+base.B2i32(eB==eC)
goto au
av:aT=s+E
do=b-3
if uint32(do)<=uint32(aT){goto bs
}
dp= *_i32(a,uint32(f))
dq= *_i32(a,uint32(aT))
if dp!=dq{goto bt
}
dr=4
ds=s+E
ae=0
bu:dt=ds+dr+ae
if uint32(do)<=uint32(dt){goto bv
}
du=ae+4
dv= *_i32(a,uint32(ae+(f+dr)))
dw= *_i32(a,uint32(dt))
if dv==dw{ae=du
goto bu
}
bw=int32(uint32(base.I32_ctz(dv^dw))>>3)+du
y:bx=bw+E
goto aw
bt:bw=int32(uint32(base.I32_ctz(dp^dq))>>3)
goto y
i:if uint32(ag)<uint32(b){goto bw
}
dz=ag
bx:bw=dz-aT
goto y
z:if uint32(b-1)<=uint32(af){bv=az
ag=af
goto i
}
eD=int32(*_u16(a,uint32(az)))
eE=int32(*_u16(a,uint32(af)))
if eD!=eE{bv=az
ag=af
goto i
}
dy=2
bv=az+dy
ag=af+dy
goto i
bs:az=f
af=aT
goto z
bv:dx=4
az=f+ae+dx
af=ds+ae+dx
goto z
bw:eF=int32(*_u8(a,uint32(bv)))
eG=int32(*_u8(a,uint32(ag)))
dz=ag+base.B2i32(eF==eG)
goto bx
ax:eY= *_i64(a,uint32(h))
dA= *_i32(a,uint32(l1)+12)
eZ= *_i64(a,uint32(h)+8)
*_i64(a,uint32(dA)+8)=eZ
*_i64(a,uint32(dA))=eY
eH= *_i32(a,uint32(l1)+4)
ah=eH
goto ay
az: *_i32(a,uint32(l1)+36)=2
eJ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ah-eJ)>>3
goto aA
}
func Fn14895(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dI,g,by,bz,b,n,c,f,aV,aE,dJ,bA,F,bB,bC,bD int32
var bE,ai,bF,aj,bG,bH,d,e,ak,aW,bI,bJ,bK,bL,aX,k int32
var dK,aF,dL,dM,o,al,aY,bM,aG,bN,bO,bP,G,bQ,bR,bS int32
var bT,bU,am,H,dN,dO,bV,aZ,I,dP,dQ,bW,t,aH,bX,bY int32
var bZ,b0,b1,J,b2,b3,b4,b5,b6,an,K,dR,dS,b7,a0,L int32
var dT,dU,b8,a1,b9,u,ca,dV,dW,dX,v,dY,aI,a2,dZ,a3 int32
var p,ao,N,O,a4,cb,P,d0,cc,a5,d1,d2,q,ap,a6,cd int32
var aJ,ce,cf,cg,Q,ch,ci,cj,ck,cl,aq,R,d3,d4,cm,a7 int32
var S,d5,d6,cn,w,aK,co,cp,cq,cr,cs,T,ct,cu,cv,cw int32
var cx,ar,U,d7,d8,cy,a8,V,d9,ea,cz,a9,ba,cA,cB,W int32
var x,y,eb,ec,ed,X,bb,cC,bc,l,z,A,cD,aL,ee,bd int32
var be,as,aM,bf,ef,eg,cE,cF,cG,aN,aO,r,bg,bh,bi,B int32
var C,aP,at,Y,cH,cI,cJ,cK,cL,cM,au,Z,cN,cO,cP,cQ int32
var aa,bj,cR,bk,bl,cS,eh,bm,cT,cU,cV,cW,cX,i,j,ei int32
var cY,ej,cZ,ek,c0,el,c1,em,c2,en,c3,eo,c4,ep,c5,c6 int32
var eq,bn,er,c7,es,et,D,c8,eu,c9,aQ,ev,h,bo,da,bp int32
var av,bq,aR,br,aw,ew,db,bs,ex,ey,dc,s,ax,bt,dd,aS int32
var de,df,dg,ab,dh,di,dj,dk,dl,ay,ac,ez,eA,dm,bu,ad int32
var eB,eC,dn,E,aT,do,dp,dq,dr,ds,ae,dt,du,dv,dw,dx int32
var az,af,eD,eE,dy,bv,ag,eF,eG,dz,bw,bx,dA,eH,ah,dB int32
var eI,dC,eJ,dD,aU,aA,aB,aC,aD,dE,dF,dG,dH int32
var eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ int64
_,_,_,_,_=dK,dY,d0,ee,ew
dI=m.G0
g=dI-16
m.G0=g
by= *_i32(a,uint32(l2)+4)
bz= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
n= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+12)
f=n+c
aV= *_i32(a,uint32(l0)+180)
aE= *_i32(a,uint32(aV)+4)
dJ= *_i32(a,uint32(aV)+12)
bA=aE+dJ
F= *_i32(a,uint32(aV))
bB=base.B2i32(l3-f==bA-F)
if bB<l4-8{goto A
}
dE=l3
dF=bz
dG=by
B: *_i32(a,uint32(l2)+4)=dG
*_i32(a,uint32(l2))=dF
m.G0=g+16
return b-dE
A:bC=4
bD= *_i32(a,uint32(l0)+200)
if uint32(bD)<=uint32(bC){goto C
}
bE=bD
D:ai=b-8
bF=1
aj=b-32
bG=aE-F+c
bH=aE-bG
d=l3
e=l3+bB
ak=bz
aW=by
E:bI=1
bJ=e+bI
bK=0
bL=ak+n
aX=e-bL
k=aX+bI
if 4294967292<uint32(k-c){u=bK
goto j
}
dK=base.B2i32(uint32(k)<uint32(c))
if uint32(k)<uint32(c){goto F
}
aF=n+k
G:dL= *_i32(a,uint32(aF))
dM= *_i32(a,uint32(bJ))
if dL!=dM{u=bK
goto j
}
o=e+5
al=aF+4
if uint32(k)<uint32(c){goto H
}
aY=b
I:bM=o+(aY-al)
if uint32(bM)<uint32(b){goto J
}
aG=b
K:bN=aG-3
if uint32(o)<uint32(bN){goto L
}
am=al
H=o
M:if uint32(aG-1)<=uint32(H){aZ=am
I=H
goto k
}
dN=int32(*_u16(a,uint32(am)))
dO=int32(*_u16(a,uint32(H)))
if dN!=dO{aZ=am
I=H
goto k
}
bV=2
aZ=am+bV
I=H+bV
k:if uint32(I)<uint32(aG){goto N
}
bW=I
O:t=bW-o
l:if aY==t+al{goto P
}
b9=t
Q:u=b9+4
j: *_i32(a,uint32(g)+12)=999999999
ca=bE-4
switch ca{case 0:goto R
case 1:goto S
default:}
dX=Fn14862(m,l0,e,b,g+12)
a=m.M
v=dX
m:dY=base.B2i32(uint32(u)<uint32(v))
if uint32(u)<uint32(v){goto T
}
aI=u
U:if 4<=uint32(aI){goto V
}
c7=e-d
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(c7))
aA=d
aB=e+int32(uint32(c7)>>8)+1
aC=ak
aD=aW
b:if uint32(aB)<uint32(ai){d=aA
e=aB
ak=aC
aW=aD
goto E
}
dE=aA
dF=aC
dG=aD
goto B
C:bE=bC
goto D
F:aF=aE+(k-bG)
goto G
H:aY=F
goto I
W:t=int32(uint32(base.I32_ctz(bO^bP))>>3)
goto l
J:aG=bM
goto K
L:bO= *_i32(a,uint32(al))
bP= *_i32(a,uint32(o))
if bO!=bP{goto W
}
G=0
X:bQ=G+(e+9)
if uint32(bN)<=uint32(bQ){goto Y
}
bR=G+4
bS= *_i32(a,uint32(G+(aF+8)))
bT= *_i32(a,uint32(bQ))
if bS==bT{G=bR
goto X
}
t=int32(uint32(base.I32_ctz(bT^bS))>>3)+bR
goto l
Y:bU=4
am=al+G+bU
H=o+G+bU
goto M
N:dP=int32(*_u8(a,uint32(aZ)))
dQ=int32(*_u8(a,uint32(I)))
bW=I+base.B2i32(dP==dQ)
goto O
P:aH=o+t
bX=b-3
if uint32(bX)<=uint32(aH){goto Z
}
bY= *_i32(a,uint32(f))
bZ= *_i32(a,uint32(aH))
if bY!=bZ{goto aa
}
b0=4
b1=o+t
J=0
ab:b2=b1+b0+J
if uint32(bX)<=uint32(b2){goto ac
}
b3=J+4
b4= *_i32(a,uint32(J+(f+b0)))
b5= *_i32(a,uint32(b2))
if b4==b5{J=b3
goto ab
}
a1=int32(uint32(base.I32_ctz(b4^b5))>>3)+b3
n:b9=a1+t
goto Q
aa:a1=int32(uint32(base.I32_ctz(bY^bZ))>>3)
goto n
c:if uint32(L)<uint32(b){goto ad
}
b8=L
ae:a1=b8-aH
goto n
o:if uint32(b-1)<=uint32(K){a0=an
L=K
goto c
}
dR=int32(*_u16(a,uint32(an)))
dS=int32(*_u16(a,uint32(K)))
if dR!=dS{a0=an
L=K
goto c
}
b7=2
a0=an+b7
L=K+b7
goto c
Z:an=f
K=aH
goto o
ac:b6=4
an=f+J+b6
K=b1+J+b6
goto o
ad:dT=int32(*_u8(a,uint32(a0)))
dU=int32(*_u8(a,uint32(L)))
b8=L+base.B2i32(dT==dU)
goto ae
d: *_i32(a,uint32(D))=A
*_u16(a,uint32(D)+4)=uint16(B)
c8=bg-3
if 65536<=uint32(c8){goto af
}
ag: *_u16(a,uint32(D)+6)=uint16(c8)
c9=D+8
*_i32(a,uint32(l1)+4)=c9
aQ=r+bg
ev= *_i32(a,uint32(l0)+220)
if ev!=0{goto ah
}
ai:if uint32(ai)<uint32(aQ){goto aj
}
bo=aQ
bp=c9
bq=bi
br=bh
h=bo
da=bp
av=bq
aR=br
ak:aw=h-(av+n)
if 4294967292<uint32(aw-c){goto p
}
ew=base.B2i32(uint32(aw)<uint32(c))
if uint32(aw)<uint32(c){goto al
}
db=n
am:bs=db+aw
ex= *_i32(a,uint32(bs))
ey= *_i32(a,uint32(h))
if ex!=ey{goto p
}
dc=4
s=h+dc
ax=bs+dc
if uint32(aw)<uint32(c){goto an
}
bt=b
ao:dd=s+(bt-ax)
if uint32(dd)<uint32(b){goto ap
}
aS=b
aq:de=aS-3
if uint32(s)<uint32(de){goto ar
}
ay=ax
ac=s
as:if uint32(aS-1)<=uint32(ac){bu=ay
ad=ac
goto q
}
ez=int32(*_u16(a,uint32(ay)))
eA=int32(*_u16(a,uint32(ac)))
if ez!=eA{bu=ay
ad=ac
goto q
}
dm=2
bu=ay+dm
ad=ac+dm
q:if uint32(ad)<uint32(aS){goto at
}
dn=ad
au:E=dn-s
r:if bt==E+ax{goto av
}
bx=E
aw:if uint32(h)<=uint32(aj){goto ax
}
ah=da
ay:dB=1
*_i32(a,uint32(ah))=dB
eI=0
*_u16(a,uint32(ah)+4)=uint16(eI)
dC=bx+dB
if 65536<=uint32(dC){goto az
}
aA: *_u16(a,uint32(ah)+6)=uint16(dC)
dD=ah+8
*_i32(a,uint32(l1)+4)=dD
aU=h+bx+4
if uint32(aU)<=uint32(ai){bo=aU
bp=dD
bq=aR
br=av
h=bo
da=bp
av=bq
aR=br
goto ak
}
aA=aU
aB=aU
aC=av
aD=aR
goto b
s:es= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=es+B
et= *_i32(a,uint32(l1)+4)
D=et
goto d
S:dW=Fn14861(m,l0,e,b,g+12)
a=m.M
v=dW
goto m
R:dV=Fn14860(m,l0,e,b,g+12)
a=m.M
v=dV
goto m
T:aI=v
goto U
V:if uint32(u)<uint32(v){goto aB
}
a2=bJ
aC:dZ= *_i32(a,uint32(g)+12)
if uint32(u)<uint32(v){goto aD
}
a3=1
aE:if uint32(ai)<=uint32(e){l=a2
z=aI
A=a3
goto e
}
p=0
ao=a2
N=aI
O=a3
aF:a4=p+e
cb=1
P=a4+cb
if 4294967292<uint32(p+(e+(0-c)-bL)+cb){W=ao
x=N
y=O
goto a
}
d0=base.B2i32(uint32(p+k)<uint32(c))
if uint32(p+k)<uint32(c){goto aG
}
cc=aX+(n+bF)
aH:a5=cc+p
d1= *_i32(a,uint32(a5))
d2= *_i32(a,uint32(P))
if d1!=d2{W=ao
x=N
y=O
goto a
}
q=a4+5
ap=a5+4
if uint32(p+k)<uint32(c){goto aI
}
a6=b
aJ:cd=q+(a6-ap)
if uint32(cd)<uint32(b){goto aK
}
aJ=b
aL:ce=aJ-3
if uint32(q)<uint32(ce){goto aM
}
aq=ap
R=q
aN:if uint32(aJ-1)<=uint32(R){a7=aq
S=R
goto t
}
d3=int32(*_u16(a,uint32(aq)))
d4=int32(*_u16(a,uint32(R)))
if d3!=d4{a7=aq
S=R
goto t
}
cm=2
a7=aq+cm
S=R+cm
t:if uint32(S)<uint32(aJ){goto aO
}
cn=S
aP:w=cn-q
u:if a6==w+ap{goto aQ
}
ba=w
aR:if 4294967291<uint32(ba){W=ao
x=N
y=O
goto a
}
cA=3
cB=ba+4
if cB*cA<=base.I32_clz(O)+N*cA-30{W=ao
x=N
y=O
goto a
}
W=P
x=cB
y=1
a: *_i32(a,uint32(g)+8)=999999999
switch ca{case 0:goto aS
case 1:goto aT
default:}
ed=Fn14862(m,l0,P,b,g+8)
a=m.M
X=ed
v:if uint32(X)<4{l=W
z=x
A=y
goto e
}
bb= *_i32(a,uint32(g)+8)
cC=2
if base.I32_clz(bb)+X<<(uint(cC)%32)-31<=base.I32_clz(y)+x<<(uint(cC)%32)-27{l=W
z=x
A=y
goto e
}
bc=p+1
if ai-e!=bc{p=bc
ao=P
N=X
O=bb
goto aF
}
l=bc+e
z=X
A=bb
e:if uint32(A)<4{goto aU
}
if uint32(l)<=uint32(d){aN=l
aO=z
goto f
}
cD=l-(A+n)
aL=cD+3
ee=base.B2i32(uint32(aL)<uint32(c))
if uint32(aL)<uint32(c){goto aV
}
bd=n
aW:if uint32(aL)<uint32(c){goto aX
}
be=f
aY:if uint32(bd+aL)<=uint32(be){aN=l
aO=z
goto f
}
as=l-1
aM=cD+bd+2
bf=z
aZ:ef=int32(*_u8(a,uint32(as)))
eg=int32(*_u8(a,uint32(aM)))
if ef!=eg{goto a0
}
cE=1
cF=as-cE
cG=bf+cE
if uint32(d)<uint32(as){goto a1
}
a2:aN=cF+1
aO=cG
f:r=aN
bg=aO
bh=A-3
bi=ak
a3:B=r-d
C= *_i32(a,uint32(l1)+12)
if uint32(r)<=uint32(aj){goto a4
}
if uint32(d)<=uint32(aj){goto a5
}
aa=d
bj=C
a6:if uint32(r)<=uint32(aa){goto g
}
cR=(r-aa)&7
if cR==0{goto a7
}
bk=bj
bl=aa
cS=cR
a8:eh=int32(*_u8(a,uint32(bl)))
*_u8(a,uint32(bk))=uint8(eh)
bm=1
cT=bk+bm
cU=bl+bm
cV=cS-bm
if cV!=0{bk=cT
bl=cU
cS=cV
goto a8
}
cW=cT
cX=cU
a9:if 4294967288<uint32(aa-r){goto g
}
i=cW
j=cX
ba:ei=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(i))=uint8(ei)
cY=1
ej=int32(*_u8(a,uint32(j+cY)))
*_u8(a,uint32(i+cY))=uint8(ej)
cZ=2
ek=int32(*_u8(a,uint32(j+cZ)))
*_u8(a,uint32(i+cZ))=uint8(ek)
c0=3
el=int32(*_u8(a,uint32(j+c0)))
*_u8(a,uint32(i+c0))=uint8(el)
c1=4
em=int32(*_u8(a,uint32(j+c1)))
*_u8(a,uint32(i+c1))=uint8(em)
c2=5
en=int32(*_u8(a,uint32(j+c2)))
*_u8(a,uint32(i+c2))=uint8(en)
c3=6
eo=int32(*_u8(a,uint32(j+c3)))
*_u8(a,uint32(i+c3))=uint8(eo)
c4=7
ep=int32(*_u8(a,uint32(j+c4)))
*_u8(a,uint32(i+c4))=uint8(ep)
c5=8
c6=j+c5
if c6!=r{i=i+c5
j=c6
goto ba
}
g:eq= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=eq+B
bn= *_i32(a,uint32(l1)+4)
if uint32(B)<65536{D=bn
goto d
}
*_i32(a,uint32(l1)+36)=1
er= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bn-er)>>3
D=bn
goto d
aB:a2=e
goto aC
aD:a3=dZ
goto aE
aG:cc=aX+(F-c+bF)
goto aH
aI:a6=F
goto aJ
bb:w=int32(uint32(base.I32_ctz(cf^cg))>>3)
goto u
aK:aJ=cd
goto aL
aM:cf= *_i32(a,uint32(ap))
cg= *_i32(a,uint32(q))
if cf!=cg{goto bb
}
Q=0
bc:ch=Q+(a4+9)
if uint32(ce)<=uint32(ch){goto bd
}
ci=Q+4
cj= *_i32(a,uint32(Q+(a5+8)))
ck= *_i32(a,uint32(ch))
if cj==ck{Q=ci
goto bc
}
w=int32(uint32(base.I32_ctz(ck^cj))>>3)+ci
goto u
bd:cl=4
aq=ap+Q+cl
R=q+Q+cl
goto aN
aO:d5=int32(*_u8(a,uint32(a7)))
d6=int32(*_u8(a,uint32(S)))
cn=S+base.B2i32(d5==d6)
goto aP
aQ:aK=q+w
co=b-3
if uint32(co)<=uint32(aK){goto be
}
cp= *_i32(a,uint32(f))
cq= *_i32(a,uint32(aK))
if cp!=cq{goto bf
}
cr=4
cs=q+w
T=0
bg:ct=cs+cr+T
if uint32(co)<=uint32(ct){goto bh
}
cu=T+4
cv= *_i32(a,uint32(T+(f+cr)))
cw= *_i32(a,uint32(ct))
if cv==cw{T=cu
goto bg
}
a9=int32(uint32(base.I32_ctz(cv^cw))>>3)+cu
w:ba=a9+w
goto aR
bf:a9=int32(uint32(base.I32_ctz(cp^cq))>>3)
goto w
h:if uint32(V)<uint32(b){goto bi
}
cz=V
bj:a9=cz-aK
goto w
x:if uint32(b-1)<=uint32(U){a8=ar
V=U
goto h
}
d7=int32(*_u16(a,uint32(ar)))
d8=int32(*_u16(a,uint32(U)))
if d7!=d8{a8=ar
V=U
goto h
}
cy=2
a8=ar+cy
V=U+cy
goto h
be:ar=f
U=aK
goto x
bh:cx=4
ar=f+T+cx
U=cs+T+cx
goto x
bi:d9=int32(*_u8(a,uint32(a8)))
ea=int32(*_u8(a,uint32(V)))
cz=V+base.B2i32(d9==ea)
goto bj
aT:ec=Fn14861(m,l0,P,b,g+8)
a=m.M
X=ec
goto v
aS:eb=Fn14860(m,l0,P,b,g+8)
a=m.M
X=eb
goto v
aU:r=l
bg=z
bh=ak
bi=aW
goto a3
aV:bd=bH
goto aW
aX:be=bA
goto aY
a0:aN=as+1
aO=bf
goto f
a1:if uint32(be)<uint32(aM){as=cF
aM=aM-1
bf=cG
goto aZ
}
goto a2
a4:eK= *_i64(a,uint32(d))
eL= *_i64(a,uint32(d)+8)
*_i64(a,uint32(C)+8)=eL
*_i64(a,uint32(C))=eK
if uint32(B)<17{goto s
}
eM= *_i64(a,uint32(d)+16)
aP= *_i32(a,uint32(l1)+12)
eN= *_i64(a,uint32(d)+24)
*_i64(a,uint32(aP)+24)=eN
*_i64(a,uint32(aP)+16)=eM
if uint32(B)<33{goto s
}
at=d+48
Y=aP+32
bk:cH=16
cI=at-cH
eO= *_i64(a,uint32(cI))
eP= *_i64(a,uint32(cI)+8)
*_i64(a,uint32(Y)+8)=eP
*_i64(a,uint32(Y))=eO
eQ= *_i64(a,uint32(at))
eR= *_i64(a,uint32(at)+8)
*_i64(a,uint32(Y+24))=eR
*_i64(a,uint32(Y+cH))=eQ
cJ=32
cK=Y+cJ
if uint32(cK)<uint32(aP+B){at=at+cJ
Y=cK
goto bk
}
goto g
a5:eS= *_i64(a,uint32(d))
eT= *_i64(a,uint32(d)+8)
*_i64(a,uint32(C)+8)=eT
*_i64(a,uint32(C))=eS
cL=aj-d
cM=C+cL
if 17<=uint32(cL){goto bl
}
bm:aa=aj
bj=cM
goto a6
bl:au=d+32
Z=C+16
bn:cN=16
cO=au-cN
eU= *_i64(a,uint32(cO))
eV= *_i64(a,uint32(cO)+8)
*_i64(a,uint32(Z)+8)=eV
*_i64(a,uint32(Z))=eU
eW= *_i64(a,uint32(au))
eX= *_i64(a,uint32(au)+8)
*_i64(a,uint32(Z+24))=eX
*_i64(a,uint32(Z+cN))=eW
cP=32
cQ=Z+cP
if uint32(cQ)<uint32(cM){au=au+cP
Z=cQ
goto bn
}
goto bm
a7:cW=bj
cX=aa
goto a9
af: *_i32(a,uint32(l1)+36)=2
eu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(D-eu)>>3
goto ag
ah: *_i32(a,uint32(l0)+220)=0
goto ai
aj:aA=aQ
aB=aQ
aC=bh
aD=bi
goto b
bo:aA=h
aB=h
aC=aR
aD=av
goto b
p:goto bo
al:db=bH
goto am
an:bt=F
goto ao
bp:E=int32(uint32(base.I32_ctz(df^dg))>>3)
goto r
ap:aS=dd
goto aq
ar:df= *_i32(a,uint32(ax))
dg= *_i32(a,uint32(s))
if df!=dg{goto bp
}
dH=8
ab=0
bq:dh=ab+(h+dH)
if uint32(de)<=uint32(dh){goto br
}
di=ab+4
dj= *_i32(a,uint32(ab+(bs+dH)))
dk= *_i32(a,uint32(dh))
if dj==dk{ab=di
goto bq
}
E=int32(uint32(base.I32_ctz(dk^dj))>>3)+di
goto r
br:dl=4
ay=ax+ab+dl
ac=s+ab+dl
goto as
at:eB=int32(*_u8(a,uint32(bu)))
eC=int32(*_u8(a,uint32(ad)))
dn=ad+base.B2i32(eB==eC)
goto au
av:aT=s+E
do=b-3
if uint32(do)<=uint32(aT){goto bs
}
dp= *_i32(a,uint32(f))
dq= *_i32(a,uint32(aT))
if dp!=dq{goto bt
}
dr=4
ds=s+E
ae=0
bu:dt=ds+dr+ae
if uint32(do)<=uint32(dt){goto bv
}
du=ae+4
dv= *_i32(a,uint32(ae+(f+dr)))
dw= *_i32(a,uint32(dt))
if dv==dw{ae=du
goto bu
}
bw=int32(uint32(base.I32_ctz(dv^dw))>>3)+du
y:bx=bw+E
goto aw
bt:bw=int32(uint32(base.I32_ctz(dp^dq))>>3)
goto y
i:if uint32(ag)<uint32(b){goto bw
}
dz=ag
bx:bw=dz-aT
goto y
z:if uint32(b-1)<=uint32(af){bv=az
ag=af
goto i
}
eD=int32(*_u16(a,uint32(az)))
eE=int32(*_u16(a,uint32(af)))
if eD!=eE{bv=az
ag=af
goto i
}
dy=2
bv=az+dy
ag=af+dy
goto i
bs:az=f
af=aT
goto z
bv:dx=4
az=f+ae+dx
af=ds+ae+dx
goto z
bw:eF=int32(*_u8(a,uint32(bv)))
eG=int32(*_u8(a,uint32(ag)))
dz=ag+base.B2i32(eF==eG)
goto bx
ax:eY= *_i64(a,uint32(h))
dA= *_i32(a,uint32(l1)+12)
eZ= *_i64(a,uint32(h)+8)
*_i64(a,uint32(dA)+8)=eZ
*_i64(a,uint32(dA))=eY
eH= *_i32(a,uint32(l1)+4)
ah=eH
goto ay
az: *_i32(a,uint32(l1)+36)=2
eJ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ah-eJ)>>3
goto aA
}
func Fn16691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,av,b,aw,ax,ay,L,az,N,aA,aB,aC,aD,aE,aF,d int32
var aG,aH,aI,aJ,e,u,aK,O,aL,v,q,P,Q,aM,aN,aO int32
var aP,aQ,aR,aS,R,aT,aU,aV,aW,aX,aY,aZ,w,a0,h,a1 int32
var a2,a3,a4,x,a5,S,a6,a7,a8,T,f,r,s,U,t,n int32
var a9,y,ba,V,bb,bc,bd,be,bf,W,X,bg,bh,bi,o,bj int32
var Y,bk,Z,bl,z,bm,bn,bo,bp,bq,A,br,aa,ab,ac,i int32
var j,ad,bs,ae,bt,bu,bv,B,C,D,E,af,bw,ag,bx,by int32
var ah,ai,k,l,aj,bz,ak,bA,bB,bC,F,G,H,I,al,bD int32
var am,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,an,bO,bP,bQ,bR int32
var bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,ao,b2,ap,b3,aq,b4 int32
var b5,ar,b6,as,b7,J,b8,b9,ca,at,p,K,cb,cc,cd,ce int32
var cf,cg,ch,ci,cj,c int32
var ck,au,cl,cm int64
g=0
av=m.G0
b=av-752
m.G0=b
if l2==g{goto m
}
L= *_i32(a,uint32(l0)+2488)
if L==0{goto n
}
az= *_i32(a,uint32(L))
N=az
o:if N==0{goto f
}
aA= *_i32(a,uint32(l0)+2488)
aB=Fn18084(m,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if 0<=aB{goto f
}
Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9129159,203,8667196)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=g
b:m.G0=b+752
return c
m:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9129159,195,8667196)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
ay=m.ExcPending
if ay==0{c=g
goto b
}
a:return 0
f:d= *_i32(a,uint32(l0)+2476)
if d==0{goto p
}
if d==0{goto q
}
aJ= *_i32(a,uint32(d))
e=aJ
r:if l3==0{goto c
}
u= *_i32(a,uint32(l0)+12)
if uint32(u-770)<2{goto g
}
switch u-65277{case 0,2:goto g
case 1:goto c
default:}
if u!=256{goto c
}
g:if e==0{goto s
}
aK= *_i32(a,uint32(e)+16)
O=aK&983047
t:if O!=2{goto c
}
if e==0{goto u
}
aL= *_i32(a,uint32(e)+12)
v=aL
v:if v<2{goto c
}
q=l1+24
P=l2
w:Q= *_i32(a,uint32(q))
aM= *_i32(a,uint32(q-4))
if Q!=aM{goto x
}
aQ= *_i32(a,uint32(l0))
aR=Fn19282(m,aQ,Q,v,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<aR{goto y
}
Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9129159,232,8667196)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c=g
goto b
n:N=0
goto o
p:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9129159,209,8667196)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c=g
goto b
q:e=0
goto r
c:if e==0{goto z
}
if d==0{goto A
}
aZ= *_i32(a,uint32(d))
w=aZ
B:if w==0{goto C
}
a0= *_i32(a,uint32(w)+4)
h=a0
D:if h==0{goto E
}
if l2==1{goto h
}
if d==0{goto F
}
a4= *_i32(a,uint32(d))
x=a4
G:if x==0{goto H
}
a5= *_i32(a,uint32(x)+16)
S=a5
I:if S&8388608!=0{goto h
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9129159,258,8667196)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn16699(m,l0,80,406)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
c=g
goto b
s:O=0
goto t
u:v=0
goto v
x:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9129159,227,8667196)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=g
goto b
y:R=P-1
if R==0{goto c
}
q=q+44
P=R
goto w
z:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9129159,239,8667196)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c=g
goto b
A:w=0
goto B
C:h=0
goto D
E:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9129159,246,8667196)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn16699(m,l0,80,186)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=g
goto b
h:T=l0+2454
f=b+208
r=l1+4
s=b+624
U=l2
J:t=r+4
n= *_i32(a,uint32(t))
*_i32(a,uint32(s))=n
if d==0{goto K
}
a9= *_i32(a,uint32(d))
y=a9
L:if y==0{goto M
}
ba= *_i32(a,uint32(y)+16)
V=ba
N:if V&2097152!=0{goto O
}
if l3!=0{goto i
}
P:A=0
if n==A{c=A
goto b
}
br=base.I32_rem_u_s(n,h)
if br!=0{c=A
goto b
}
i:aa=U-1
if aa!=0{f=f+13
r=r+44
s=s+4
U=aa
goto J
}
if l2==1{goto j
}
ab=l2&3
ac=0
if 4<=uint32(l2){goto Q
}
C=ac
R:D=C*44+l1+20
E=b+80+C<<2
af=ab
S:bw= *_i32(a,uint32(D))
*_i32(a,uint32(E))=bw
ag=af-1
if ag!=0{D=D+44
E=E+4
af=ag
goto S
}
T:bx=Fn18045(m,d,34,l2,b+80)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx<=0{goto U
}
ah=l2&3
ai=0
if 4<=uint32(l2){goto V
}
G=ai
W:H=G*44+l1+24
I=b+80+G<<2
al=ah
X:bD= *_i32(a,uint32(H))
*_i32(a,uint32(I))=bD
am=al-1
if am!=0{H=H+44
I=I+4
al=am
goto X
}
Y:bE=Fn18045(m,d,35,l2,b+80)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if 0<bE{goto Z
}
aa:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9129159,340,8667196)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn16699(m,l0,80,406)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
c=0
goto b
F:x=0
goto G
H:S=0
goto I
k:o=8
bj= *_i32(a,uint32(r))
*_u8(a,uint32(f+o))=uint8(bj)
Y=int32(*_u16(a,uint32(l0)+12))
bk=Y<<(uint(o)%32)|int32(uint32(Y)>>(uint(o)%32))
*_u16(a,uint32(f+9))=uint16(bk)
Z=int32(*_u16(a,uint32(t)))
bl=Z<<(uint(o)%32)|int32(uint32(Z)>>(uint(o)%32))
*_u16(a,uint32(f+11))=uint16(bl)
z=Fn18045(m,d,22,13,f)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if z<=0{goto ab
}
if l3==0{goto P
}
*_i32(a,uint32(s))=n+z
bq= *_i32(a,uint32(t))
*_i32(a,uint32(t))=bq+z
goto i
K:y=0
goto L
M:V=0
goto N
O:if l3!=0{goto ac
}
bb= *_i32(a,uint32(l0)+2612)
bc= *_i32(a,uint32(l0)+2484)
if!(uint32(bb+bc)<=uint32(n)){c=0
goto b
}
ac:bd= *_i32(a,uint32(l0)+8)
if bd!=0{goto ad
}
ck= *_i64(a,uint32(l0)+2452)
*_i64(a,uint32(f))=ck
bh=Fn16736(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{goto k
}
c=0
goto b
ad:be= *_i32(a,uint32(T))
*_i32(a,uint32(f+2))=be
bf=int32(*_u16(a,uint32(T)+4))
*_u16(a,uint32(f+6))=uint16(bf)
W=int32(*_u16(a,uint32(l0)+32))
X=8
bg=W<<(uint(X)%32)|int32(uint32(W)>>(uint(X)%32))
*_u16(a,uint32(f))=uint16(bg)
goto k
ab:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9129159,302,8667196)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c=0
goto b
U:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9129159,327,8667196)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Fn16699(m,l0,80,406)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
c=0
goto b
j:bL= *_i32(a,uint32(l0)+8)
if bL!=0{goto e
}
bM= *_i32(a,uint32(l0)+2592)
if bM==0{goto e
}
if l3!=0{goto ae
}
an=0
af:bO=Fn18045(m,d,42,an,l0+2452)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if 0<bO{goto e
}
Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9129159,360,8667196)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
c=0
goto b
Q:i=b+80
j=l1
ad=ac
ag:bs= *_i32(a,uint32(j+20))
*_i32(a,uint32(i))=bs
ae=4
bt= *_i32(a,uint32(j- -64))
*_i32(a,uint32(i+ae))=bt
bu= *_i32(a,uint32(j+108))
*_i32(a,uint32(i+8))=bu
bv= *_i32(a,uint32(j+152))
*_i32(a,uint32(i+12))=bv
B=ad+ae
if l2&-4!=B{i=i+16
j=j+176
ad=B
goto ag
}
if ab==0{goto T
}
C=B
goto R
V:k=b+80
l=l1
aj=ai
ah:bz= *_i32(a,uint32(l+24))
*_i32(a,uint32(k))=bz
ak=4
bA= *_i32(a,uint32(l+68))
*_i32(a,uint32(k+ak))=bA
bB= *_i32(a,uint32(l+112))
*_i32(a,uint32(k+8))=bB
bC= *_i32(a,uint32(l+156))
*_i32(a,uint32(k+12))=bC
F=aj+ak
if l2&-4!=F{k=k+16
l=l+176
aj=F
goto ah
}
if ah==0{goto Y
}
G=F
goto W
Z:bG=Fn18045(m,d,36,l2,b+624)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if 0<bG{goto j
}
goto aa
e:if l2!=1{goto ai
}
bW= *_i32(a,uint32(l1)+20)
bX= *_i32(a,uint32(l1)+24)
bY= *_i32(a,uint32(b)+624)
bZ=Fn18035(m,d,bW,b+76,bX,bY)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{goto aj
}
b1= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l1)+8)=b1
ao=1
if l3!=0{c=ao
goto b
}
if e==0{goto ak
}
b2= *_i32(a,uint32(e)+16)
ap=b2&983047
al:if ap==6{goto am
}
if e==0{goto an
}
b5= *_i32(a,uint32(e)+16)
ar=b5&983047
ao:if ar==7{goto ap
}
if h==1{goto d
}
J= *_i32(a,uint32(l0)+12)
if uint32(J-770)<2{goto l
}
switch J-65277{case 0,2:goto l
case 1:goto d
default:}
if J!=256{goto d
}
l:b8= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=b8+h
b9= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=b9+h
ca= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=ca-h
d:if l4==0{c=ao
goto b
}
at=0
*_i32(a,uint32(l4)+4)=at
p=b+32
*_i32(a,uint32(p)+16)= -1
*_i32(a,uint32(p)+12)=l5
*_i32(a,uint32(p)+8)=l4
*_i32(a,uint32(p)+4)=7
*_i32(a,uint32(p))=9117987
K=b+12
*_i32(a,uint32(K)+16)=0
au=0
*_i64(a,uint32(K)+8)=au
*_i64(a,uint32(K))=au
cb= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=cb
cl= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=cl
cm= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=cm
cc=Fn18046(m,d,b+32)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc==0{goto aq
}
c=1
goto b
ae:bN= *_i32(a,uint32(l0)+2584)
an=base.B2i32(bN==0)
goto af
ai:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9129159,367,8667196)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
c=0
goto b
aj:c=0
goto b
ak:ap=0
goto al
am:b3= *_i32(a,uint32(l1)+20)
aq=8
*_i32(a,uint32(l1)+20)=b3+aq
b4= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=b4+aq
goto d
an:ar=0
goto ao
ap:b6= *_i32(a,uint32(l1)+20)
as=8
*_i32(a,uint32(l1)+20)=b6+as
b7= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=b7+as
goto d
aq:Fn17928(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn17929(m,9129159,409,8667196)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
c=at
goto b
}
func Fn16865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Q,aV,aW,aX,b,R,aY,S,T,y,aZ,a0,q,a1,a2,z int32
var a3,U,V,W,X,A,r,i,j,c,Y,a4,a5,e,Z,a6 int32
var a7,B,a8,a9,ba,C,bb,l,n,aa,bc,bd,be,bf,D,bg int32
var ab,bh,bi,E,bj,bk,f,bl,bm,bn,ac,bo,bp,bq,br,F int32
var bs,s,bt,ad,bu,bv,bw,ae,af,o,bx,by,bz,ag,bA,bB int32
var bC,ah,bD,ai,bE,aj,bF,ak,G,bG,bH,bI,al,bJ,bK,bL int32
var am,bM,bN,bO,bP,bQ,an,bR,bS,bT,ao,bU,bV,bW,bX,ap int32
var bY,H,bZ,g,k,h,b0,b1,aq,b2,p,b3,b4,ar,b5,b6 int32
var b7,as,b8,at,b9,ca,cb,cc,au,cd,av,aw,t,u,ax,ay int32
var I,az,ce,cf,aA,cg,aB,aC,J,ch,ci,v,cj,aD,K,L int32
var aE,aF,w,ck,cl,aG,cm,aH,aI,aJ,cn,co,aK,cp,aL,cq int32
var cr,cs,ct,cu,cv,cw,cx,aM,cy,cz,cA,aN,cB,cC,N,cD int32
var d int32
var cE,cF,cG,cH,aO,cI,aP,cJ,aQ,x,cK,aR,aS,aT,O,aU int64
var P int64
Q=0
aV=m.G0
aW=m.G4
if aV-aW<65536{goto q
}
aX=m.G0
b=aX-544
m.G0=b
R=0
*_i32(a,uint32(b)+540)=R
aY=int32(*_u8(a,uint32(l0)+2224))
if aY&3==R{goto r
}
S= *_i32(a,uint32(l1)+8)
if 2<=uint32(S){goto s
}
t:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9123752,1330,8805619)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
z=0
Fn16899(m,l0,50,110,z,z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
d=z
c:m.G0=b+544
return d
q:base.Wasm_trap_unreachable()
for{}
r:d=1
goto c
u:U= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(l0)+4)
W=0
*_i32(a,uint32(l0)+2132)=W
*_i32(a,uint32(l1)+8)=T-q
X=y+2
*_i32(a,uint32(l1))=X+q
A=q
r=X
i=W
j=Q
c=Q
v:switch A{case 0:goto w
case 1:goto h
default:}
Y=A-2
a4=int32(*_u8(a,uint32(r)+1))
a5=int32(*_u8(a,uint32(r)))
e=a4|a5<<8
if uint32(Y)<uint32(e){goto h
}
Z=Y-e
if 3<uint32(Z){goto x
}
h:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9123752,1342,8805619)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
B=0
Fn16899(m,l0,50,110,B,B)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
d=B
goto c
s:T=S-2
y= *_i32(a,uint32(l1))
aZ=int32(*_u8(a,uint32(y)))
a0=int32(*_u8(a,uint32(y)+1))
q=aZ<<8|a0
if uint32(q)<=uint32(T){goto u
}
goto t
a:return 0
i:Fn17928(m)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn17929(m,9123752,aN,8805619)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
N=0
Fn16899(m,l0,80,786691,N,N)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
d=N
goto c
b:cz= *_i32(a,uint32(b)+540)
Fn16556(m,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
d=0
goto c
y:if ay==0{goto z
}
ce= *_i32(a,uint32(l1)+4)
cf= *_i32(a,uint32(l1))
aA=Fn18082(m,I)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if aA<=0{goto b
}
aB= *_i32(a,uint32(l1)+8)
if uint32(aB)<2{goto j
}
aC=aB-2
J= *_i32(a,uint32(l1))
ch=int32(*_u8(a,uint32(J)))
ci=int32(*_u8(a,uint32(J)+1))
v=ch<<8|ci
if uint32(aC)<uint32(v){goto j
}
cj= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+8)=aC-v
aD=J+2
*_i32(a,uint32(l1))=aD+v
K=v
L=aD
aE=0
A:if K!=0{goto B
}
C:Fn17928(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn17929(m,9123752,1536,8805619)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aG=0
Fn16899(m,l0,50,110,aG,aG)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
k:goto y
e:ax=4
A=Z-ax
r=n+ax
i=i+1
j=t
c=u
goto v
l: *_i32(a,uint32(b)+540)=0
t=av
u=aw
goto e
d:b0= *_i32(a,uint32(k)+716)
b1= *_i32(a,uint32(b0)+52)
aq=b1&255
if uint32(aq)<=14{goto D
}
p=0
E:if p==0{goto F
}
b6= *_i32(a,uint32(l0)+608)
b7= *_i32(a,uint32(b6)+52)
as=b7&255
if uint32(as)<=14{goto G
}
at=0
H:b9=Fn18080(m,at)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=Fn18072(m,p,b9)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
au= *_i32(a,uint32(b)+540)
if cb!=0{ay=au
I=p
az=h
goto k
}
Fn16556(m,au)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(l0)+2236)=0
*_i32(a,uint32(l0)+2132)=1
av=p
aw=h
goto l
m:bS= *_i32(a,uint32(l0)+uint32(_consts[28]))
if bS==0{goto I
}
ao= *_i32(a,uint32(b)+540)
bU=int32(*_u8(a,uint32(l0)+2011))
if bU&1!=0{H=ao
goto f
}
bV= *_i32(a,uint32(l0)+2596)
bW=Fn16565(m,bV,ao)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
ap= *_i32(a,uint32(b)+540)
if bW!=0{H=ap
goto f
}
Fn16556(m,ap)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
av=j
aw=c
goto l
n:Fn18832(m,b+16,f)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn17928(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17929(m,9123752,1400,8805619)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
an=0
Fn16899(m,l0,80,786691,an,an)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
w:bN= *_i32(a,uint32(b)+540)
ay=bN
I=j
az=c
goto k
x:if e==0{goto J
}
l=r+2
n=l+e
cE=int64(*_u8(a,uint32(n)))
cF=int64(*_u8(a,uint32(n)+1))
cG=int64(*_u8(a,uint32(n)+2))
cH=int64(*_u8(a,uint32(n)+3))
aa= *_i32(a,uint32(l0)+1980)
if aa==0{goto o
}
bc=m.T0[aa].(func(*base.Module,int32,int32,int32,int32)int32)(m,U,l,e,b+540)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto o
}
Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9123752,1354,8805619)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
D=0
Fn16899(m,l0,80,110,D,D)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d=D
goto c
J:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9123752,1348,8805619)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
C=0
Fn16899(m,l0,50,110,C,C)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d=C
goto c
o:ab= *_i32(a,uint32(b)+540)
if ab==0{goto K
}
af=ab
L:o=Fn16557(m,af)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if o==0{goto M
}
bB= *_i32(a,uint32(b)+540)
Fn16556(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+540)=o
ah= *_i32(a,uint32(l0)+1860)
if ah!=0{goto N
}
O:bD= *_i32(a,uint32(l0)+1860)
*_i32(a,uint32(o)+620)=bD
if i==0{goto P
}
Q:ai=1
*_i32(a,uint32(l0)+2132)=ai
k=o
h=ai
goto d
g:aO= *_i64(a,uint32(l0)+2008)
if aO&16384==0{goto R
}
S: *_i32(a,uint32(l0)+2132)=1
if e!=32{t=j
u=c
goto e
}
aj=Fn16562(m,l0,l,32)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if aj==0{t=j
u=c
goto e
}
*_i32(a,uint32(b)+540)=aj
goto m
K:if 256<uint32(e){goto g
}
bh= *_i32(a,uint32(l0)+1976)
if bh==0{goto g
}
Fn18829(m,0,8835380,516)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
E=Fn18841(m,l,e,8835380,519)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if E==0{goto T
}
bk= *_i32(a,uint32(l0)+1976)
f=m.T0[bk].(func(*base.Module,int32,int32,int32,int32)int32)(m,U,E,b+16,512)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn18829(m,E,9123752,1372)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if 512<uint32(f){goto U
}
if f!=0{goto V
}
W:ae= *_i32(a,uint32(b)+540)
if ae==0{goto g
}
af=ae
goto L
T:aN=1367
goto i
U:aN=1374
goto i
V:bn=275
*_u16(a,uint32(b)+14)=uint16(bn)
ac=Fn16405(m,l0,b+14)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if ac==0{goto X
}
s=Fn16555(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(b)+540)=s
if s==0{goto n
}
if uint32(f)<=512{goto Y
}
ad=0
Z:if ad==0{goto n
}
bu= *_i32(a,uint32(b)+540)
*_i32(a,uint32(bu)+716)=ac
bv= *_i32(a,uint32(b)+540)
*_i32(a,uint32(bv))=772
Fn18832(m,b+16,f)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto W
X:Fn18832(m,b+16,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9123752,1388,8805619)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
F=0
Fn16899(m,l0,80,786691,F,F)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
d=F
goto c
Y:if f!=0{goto aa
}
ab: *_i32(a,uint32(s)+4)=f
ad=1
goto Z
aa:base.MemoryCopy(m,s+72,b+16,f)
goto ab
M:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9123752,1413,8805619)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ag=0
Fn16899(m,l0,80,786691,ag,ag)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
N:base.MemoryCopy(m,o+624,l0+1864,ah)
goto O
P: *_i32(a,uint32(l0)+2236)=1
goto Q
p:ak=0
G=Fn16620(m,l0,l,e,ak,ak,b+540)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if G==3{goto ac
}
if uint32(G)<=1{goto ad
}
switch G-2{case 0,2:t=j
u=c
goto e
default:goto m
}
R:if aO&16777216!=0{goto p
}
bE= *_i32(a,uint32(l0)+uint32(_consts[28]))
if bE==0{goto p
}
goto S
ac:Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn17929(m,9123752,1448,8805619)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
al=0
Fn16899(m,l0,50,110,al,al)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto b
ad:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9123752,1454,8805619)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
am=0
Fn16899(m,l0,80,786691,am,am)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
f:cI=int64(*_u32(a,uint32(H)+752))
aP=Fn19039(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
g= *_i32(a,uint32(b)+540)
if i!=0{k=g
h=c
goto d
}
cJ= *_i64(a,uint32(g)+696)
aQ=aP-cJ
if uint64(aQ)<=uint64(aP){goto ae
}
x=0
af:cK= *_i64(a,uint32(g)+688)
if uint64(cK)<uint64(x){k=g
h=c
goto d
}
aR=1000000
aS=(cF<<16|cE<<24|cG<<8|cH)*aR
aT=aS-cI*aR
if uint64(aT)<=uint64(aS){goto ag
}
O=0
ah:aU=x+1000000000
if uint64(aU)<uint64(x){goto ai
}
P=aU
aj:if uint64(P)<uint64(O){k=g
h=c
goto d
}
if uint64(O+10000000000)<uint64(P){k=g
h=c
goto d
}
*_i32(a,uint32(l0)+2236)=1
k=g
h=c
goto d
I:bT= *_i32(a,uint32(b)+540)
H=bT
goto f
ae:x=aQ
goto af
ag:O=aT
goto ah
ai:P= -1
goto aj
D:b2= *_i32(a,uint32(V+aq<<2)+840)
p=b2
goto E
F:Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9123752,1500,8805619)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ar=0
Fn16899(m,l0,80,786691,ar,ar)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
G:b8= *_i32(a,uint32(V+as<<2)+840)
at=b8
goto H
z:d=1
goto c
j:Fn17928(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn17929(m,9123752,1530,8805619)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aM=0
Fn16899(m,l0,50,110,aM,aM)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
ak:if w!=aA{goto al
}
aL=0
cq= *_i32(a,uint32(b)+540)
cr=Fn16754(m,l0,I,cj,cf-ce,aI,aL,cq,aL,az)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr!=1{goto b
}
*_i32(a,uint32(l0)+2256)=i
ct= *_i32(a,uint32(l0)+1896)
Fn16556(m,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(b)+540)
*_i32(a,uint32(l0)+1896)=cv
d=1
goto c
am:aH=1
aI=L+aH
aJ=aE+aH
if uint32(aJ)<=uint32(i){K=aF-w
L=aI+w
aE=aJ
goto A
}
goto ak
B:aF=K-1
w=int32(*_u8(a,uint32(L)))
if uint32(w)<=uint32(aF){goto am
}
goto C
al:Fn17928(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn17929(m,9123752,1542,8805619)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aK=0
Fn16899(m,l0,50,110,aK,aK)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
goto b
}
func Fn18942(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var T,bR,bS,bT,az,bU,aA,aB,aC,aD,aE,D,bV,bW,bX,bY int32
var aF,U,aG,bZ,aH,aI,E,b0,b1,b2,b3,b4,g,b5,aJ,aK int32
var x,b6,aL,k,b7,aM,b8,b9,ca,cb,cc,cd,aN,ce,cf,V int32
var cg,ch,d,aO,aP,aQ,aR,ci,cj,ck,cl,cm,cn,W,co,cp int32
var aS,F,cq,cr,aT,cs,aU,ct,cu,cv,aV,aW,cw,cx,X,cy int32
var aX,c,cz,cA,cB,Y,cC,cD,aY,cE,cF,cG,cH,aZ,cI,h int32
var a0,a1,cJ,cK,cL,cM,cN,cO,cP,a2,cQ,a3,b,e,cR,G int32
var H,a4,a5,a6,I,Z,aa,cS,a7,cT,J,a8,q,a9,cU,ba int32
var bb,r,bc,bd,ab,ac,ad,cV,ae,cW,y,be,s,bf,cX,bg int32
var bh,K,bi,bj,bk,L,af,ag,cY,ah,cZ,bl,t,bm,c0,bn int32
var bo,N,bp,bq,br,O,ai,aj,c1,ak,c2,z,bs,u,bt,c3 int32
var bu,bv,P,bw,bx,by,Q,al,am,c4,an,c5,v,c6,c7,ao int32
var c8,i,f,c9,bz,bA,da,db,dc,bB,dd,R,de,bC,bD,bE int32
var bF,df,dg,dh,di,bG,dj,A,dk,dl,dm,dn,ap,do,dp,dq int32
var aq,dr,B,ds,dt,bH,du,bI,dv,bJ,dw,dx,bK,dy,ar,S int32
var dz,dA,dB,C,dC,bL,dD,bM,w,dE,dF,as,dG,l,n,j int32
var o,dH,dI,dJ,dK,at,dL,au,dM,av,dN,dO,aw,bN,bO,bP int32
var ax,dP,dQ,dR,dS,ay,bQ,dT,dU,dV,dW,p,dX int32
_,_,_,_,_=cT,cW,cZ,c2,c5
T=0
bR=m.G0
bS=m.G4
if bR-bS<65536{goto B
}
bT=m.G0
m.G0=bT-32
az= *_i32(a,uint32(l5))
if az!=1{goto C
}
aB= *_i32(a,uint32(l5)+4)
if aB==0{goto g
}
aC=aB
aD=l5+8
D:aE= *_i32(a,uint32(aD))
if uint32(aE)<uint32(l1){goto E
}
D=l1
F:if D!=0{goto G
}
H: *_i32(a,uint32(l2))=D
p=1
c:dX=m.G0
m.G0=dX+32
return p
B:base.Wasm_trap_unreachable()
for{}
h:if au==0{goto I
}
dM=int32(*_u8(a,uint32(l5)+12))
if dM&1!=0{goto J
}
K:p=au
goto c
g:if l3==0{goto i
}
aF= *_i32(a,uint32(l3))
if aF==0{goto i
}
U=l3
aG=aF
L:bZ=Fn37990(m,8702808,aG)
a=m.M
if bZ==0{goto M
}
aH=U+20
aI= *_i32(a,uint32(aH))
if aI!=0{U=aH
aG=aI
goto L
}
i:E=0
N:if E!=0{goto O
}
g=0
P:b5= *_i32(a,uint32(l5))
switch b5-2{case 0:goto Q
default:case 2:goto R
}
S:Fn17928(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn17929(m,9131314,275,8906053)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn17930(m,15,524550,9070371,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
p=0
goto c
j:if az!=3{goto g
}
bV= *_i32(a,uint32(l5)+8)
bW= *_i32(a,uint32(l5)+4)
bX=m.T0[bW].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,bV)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
au=bX
goto h
C:bU=int32(*_u8(a,uint32(l5)+12))
if bU&1==0{goto j
}
aA= *_i32(a,uint32(l5)+16)
if aA==0{goto j
}
aC=aA
aD=l5+20
goto D
E:D=aE
goto F
G:base.MemoryCopy(m,l0,aC,D)
goto H
a:return 0
M:E=U
goto N
O:b0= *_i32(a,uint32(E)+4)
if b0==4{b4= *_i32(a,uint32(E)+8)
g=b4
goto P
}
Fn17928(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17929(m,9131314,251,8906053)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17930(m,15,524550,8518423,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
p=0
goto c
k:if l0==0{goto l
}
if l1==0{goto l
}
if l2!=0{goto T
}
l:Fn17928(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn17929(m,9131314,124,8906076)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
X=0
Fn17930(m,15,786690,X,X)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
at=X
m:Fn19494(m,aV)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
au=at
goto h
R:aU= *_i32(a,uint32(l5)+4)
if aU!=0{aV=0
aW=aU
goto k
}
goto S
Q:aJ= *_i32(a,uint32(l5)+4)
aK=0
x=Fn18827(m,8,9127807,148)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if x==0{W=aK
goto n
}
aL=0
k=Fn18827(m,44,9133983,606)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if k!=0{goto U
}
V:Fn18829(m,k,9133983,620)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
d=0
W:if d==0{W=aK
goto n
}
if d!=0{goto X
}
aO= -1
Y:if aO<0{goto d
}
if d!=0{goto Z
}
aP= -1
aa:if aP<0{goto d
}
if d!=0{goto ab
}
aQ= -1
ac:if aQ<0{goto d
}
if d!=0{goto ad
}
aR= -1
ae:if aR<0{goto d
}
ci=Fn19032(m,28164268,11948)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto d
}
ck=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if ck&1==0{goto d
}
cl= *(*int32)(unsafe.Add(a,_consts[30]))
cm=Fn18788(m,d+36,cl,x)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm!=0{goto af
}
d:W=d
n:Fn19494(m,W)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn18829(m,x,9127807,157)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
F=0
ag:if F!=0{aV=F
aW=F
goto k
}
Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9131314,266,8906053)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aT=0
Fn17930(m,15,524328,aT,aT)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
p=0
goto c
af: *_i32(a,uint32(x)+4)=l4
if aJ!=0{goto ah
}
aS=11779
ai: *_i32(a,uint32(x))=aS
F=d
goto ag
U:aM=Fn18840(m,8661951,9133983,607)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(k))=aM
if aM==0{V=aL
goto o
}
b9=Fn18786(m,14,k,k+36)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!=0{d=k
goto W
}
cb= *_i32(a,uint32(k))
if cb==0{V=aL
goto o
}
Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9133983,617,9000840)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aN=0
Fn17930(m,40,524303,aN,aN)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(k))
V=cf
o:Fn18829(m,V,9133983,618)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto V
X: *_i32(a,uint32(d)+4)=11944
aO=0
goto Y
Z: *_i32(a,uint32(d)+16)=11945
aP=0
goto aa
ab: *_i32(a,uint32(d)+8)=11946
aQ=0
goto ac
ad: *_i32(a,uint32(d)+20)=11947
aR=0
goto ae
ah:aS=aJ
goto ai
T:aX= *_i32(a,uint32(l5)+8)
c=Fn19486(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if c==0{goto aj
}
*_i32(a,uint32(c))=aW
if aX!=0{goto ak
}
al:cI=m.G0
h=cI-32
m.G0=h
if c==0{goto e
}
a0= *_i32(a,uint32(c))
if a0==0{goto e
}
a1= *_i32(a,uint32(a0)+32)
if a1==0{goto e
}
cJ=m.T0[a1].(func(*base.Module,int32,int32,int32)int32)(m,c,8906201,g)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
v=cJ
p:m.G0=h+32
if v==0{goto am
}
i=l1+1
f=Fn18827(m,i,9131314,147)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if f==0{goto an
}
bA=Fn19489(m,c,v,2,f,0,l1)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if bA<=0{goto ao
}
if l4==0{A=T
goto q
}
R=Fn18827(m,i,9131314,162)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if R!=0{goto ap
}
bC=f
bD=i
aq:bE=0
l=bE
n=bC
j=bD
o=bE
b:Fn18831(m,o,j,9131314,196)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn18831(m,n,j,9131314,197)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn18829(m,v,9131314,198)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
Fn19488(m,c)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
at=l
goto m
aj:Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9131314,129,8906076)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Y=0
Fn17930(m,15,524328,Y,Y)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
at=Y
goto m
ak:cD= *_i32(a,uint32(c)+8)
aY= *_i32(a,uint32(c)+20)
if aY&2!=0{goto ar
}
aZ=aY
as: *_i32(a,uint32(c)+8)=aX
*_i32(a,uint32(c)+20)=aZ& -3
goto al
ar:cE= *_i32(a,uint32(c))
cF= *_i32(a,uint32(cE)+28)
m.T0[cF].(func(*base.Module,int32,int32))(m,c,cD)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(c)+20)
aZ=cH
goto as
e:cL= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(h)+27)=cL
cM= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(h)+24)=cM
cN=int32(*(*uint16)(unsafe.Add(a,_consts[33])))
*_u16(a,uint32(h)+20)=uint16(cN)
cO= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(h)+16)=cO
cP=58
*_u16(a,uint32(h)+14)=uint16(cP)
a2=Fn37997(m,8906201)
a=m.M
if g!=0{goto at
}
a3=a2+6
au:b=a3+2
e=Fn18826(m,b,9133983,383)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if e!=0{goto av
}
v=0
goto p
at:cQ=Fn37997(m,g)
a=m.M
a3=cQ+a2+11
goto au
av:G=h+24
if 2<=uint32(b){goto aw
}
if b==0{a7=G
goto ax
}
Z=e
aa=G
r:cS=0
*_u8(a,uint32(Z))=uint8(cS)
a7=aa
ax:cT=Fn37997(m,a7)
a=m.M
J=8906201
a8=0
if b==a8{goto ay
}
q=a8
az:a9=e+q
cU=int32(*_u8(a,uint32(a9)))
if cU==0{goto aA
}
ba=q+1
if b!=ba{q=ba
goto az
}
ae=J
s:cW=Fn37997(m,ae)
a=m.M
if g!=0{goto aB
}
aC:z=h+14
bs=0
if b==bs{goto aD
}
u=bs
aE:bt=e+u
c3=int32(*_u8(a,uint32(bt)))
if c3==0{goto aF
}
bu=u+1
if b!=bu{u=bu
goto aE
}
an=z
t:c5=Fn37997(m,an)
a=m.M
v=e
goto p
aw:H=0
aG:a4=e+H
a5=G+H
a6=int32(*_u8(a,uint32(a5)))
if a6==0{goto aH
}
*_u8(a,uint32(a4))=uint8(a6)
I=H+1
if b-1!=I{H=I
goto aG
}
Z=e+I
aa=G+I
goto r
aH:Z=a4
aa=a5
goto r
ay:ae=J
goto s
aA:if q==b-1{goto aI
}
bb=e+q
r=0
aJ:bc=r+bb
bd=int32(*_u8(a,uint32(r)+uint32(_consts[35])))
if bd==0{goto aK
}
*_u8(a,uint32(bc))=uint8(bd)
ab=r+1
if q^-1+b!=ab{r=ab
goto aJ
}
ac=r+8906202
ad=ab+bb
u:cV=0
*_u8(a,uint32(ad))=uint8(cV)
ae=ac
goto s
aI:ac=J
ad=a9
goto u
aK:ac=J+r
ad=bc
goto u
aB:y=h+16
be=0
if b==be{goto aL
}
s=be
aM:bf=e+s
cX=int32(*_u8(a,uint32(bf)))
if cX==0{goto aN
}
bg=s+1
if b!=bg{s=bg
goto aM
}
ah=y
v:cZ=Fn37997(m,ah)
a=m.M
bl=0
if b==bl{goto aO
}
t=bl
aP:bm=e+t
c0=int32(*_u8(a,uint32(bm)))
if c0==0{goto aQ
}
bn=t+1
if b!=bn{t=bn
goto aP
}
ak=g
w:c2=Fn37997(m,ak)
a=m.M
goto aC
aL:ah=y
goto v
aN:if s==b-1{goto aR
}
bh=e+s
K=0
aS:bi=K+bh
bj=y+K
bk=int32(*_u8(a,uint32(bj)))
if bk==0{goto aT
}
*_u8(a,uint32(bi))=uint8(bk)
L=K+1
if s^-1+b!=L{K=L
goto aS
}
af=y+L
ag=L+bh
x:cY=0
*_u8(a,uint32(ag))=uint8(cY)
ah=af
goto v
aR:af=y
ag=bf
goto x
aT:af=bj
ag=bi
goto x
aO:ak=g
goto w
aQ:if t==b-1{goto aU
}
bo=e+t
N=0
aV:bp=N+bo
bq=g+N
br=int32(*_u8(a,uint32(bq)))
if br==0{goto aW
}
*_u8(a,uint32(bp))=uint8(br)
O=N+1
if t^-1+b!=O{N=O
goto aV
}
ai=g+O
aj=O+bo
y:c1=0
*_u8(a,uint32(aj))=uint8(c1)
ak=ai
goto w
aU:ai=g
aj=bm
goto y
aW:ai=bq
aj=bp
goto y
aD:an=z
goto t
aF:if u==b-1{goto aX
}
bv=e+u
P=0
aY:bw=P+bv
bx=z+P
by=int32(*_u8(a,uint32(bx)))
if by==0{goto aZ
}
*_u8(a,uint32(bw))=uint8(by)
Q=P+1
if u^-1+b!=Q{P=Q
goto aY
}
al=z+Q
am=Q+bv
z:c4=0
*_u8(a,uint32(am))=uint8(c4)
an=al
goto t
aX:al=z
am=bt
goto z
aZ:al=bx
am=bw
goto z
q:dk=Fn19492(m,c)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
switch dk+2{case 0:goto a0
case 1:goto a1
default:}
B=bA-1
if B<0{goto a2
}
bI= *_i32(a,uint32(c)+4)
if bI==0{goto a3
}
dv= *_i32(a,uint32(bI))
bJ=dv
a4:if bJ<=B{goto a5
}
ar= *_i32(a,uint32(c)+4)
S=0
if ar==S{C=S
goto f
}
if B<0{C=S
goto f
}
dz= *_i32(a,uint32(ar))
if dz<=B{C=S
goto f
}
dA= *_i32(a,uint32(ar)+4)
dB= *_i32(a,uint32(dA+B<<2))
C=dB
f:dC= *_i32(a,uint32(C))
bL=1
if uint32(dC-bL)<=uint32(bL){goto a6
}
bM= -1
a7:w=bM
A:if w<0{goto a8
}
*_i32(a,uint32(l2))=w
if w!=0{goto a9
}
ba:l=1
n=f
j=i
o=A
goto b
ap:bF=0
df=Fn19491(m,c,v,2,R,bF,l1,f)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if 0<df{A=R
goto q
}
Fn17928(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn17929(m,9131314,171,8906076)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
bG=0
Fn17930(m,15,524328,bG,bG)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
l=bF
n=f
j=i
o=R
goto b
am:Fn17928(m)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn17929(m,9131314,142,8906076)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
ao=0
Fn17930(m,15,524328,ao,ao)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
bC=ao
bD=l1+1
goto aq
an:bz=0
l=bz
n=bz
j=i
o=T
goto b
ao:Fn17928(m)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn17929(m,9131314,156,8906076)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
bB=0
Fn17930(m,15,524328,bB,bB)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
l=0
n=f
j=i
o=T
goto b
a1:Fn17928(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn17929(m,9131314,181,8906076)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aq=0
Fn17930(m,15,524328,aq,aq)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
l=aq
n=f
j=i
o=A
goto b
a0:Fn17928(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn17929(m,9131314,178,8906076)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
ap=0
Fn17930(m,15,524553,ap,ap)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
l=ap
n=f
j=i
o=A
goto b
a2:Fn17928(m)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn17929(m,9133983,452,8823815)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
bH=0
Fn17930(m,40,103,bH,bH)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
w= -1
goto A
a3:bJ= -1
goto a4
a5:Fn17928(m)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn17929(m,9133983,456,8823815)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bK=0
Fn17930(m,40,102,bK,bK)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
w= -1
goto A
a6:dD= *_i32(a,uint32(C)+16)
bM=dD
goto a7
a8:Fn17928(m)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn17929(m,9131314,186,8906076)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
as=0
Fn17930(m,15,524328,as,as)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
l=as
n=f
j=i
o=A
goto b
a9:base.MemoryCopy(m,l0,f,w)
goto ba
I:p=0
goto c
J:av= *_i32(a,uint32(l5)+16)
if av==0{goto bb
}
aw= *_i32(a,uint32(l2))
bN= *_i32(a,uint32(l5)+20)
if uint32(aw)<=uint32(bN){ay=aw
bQ=av
goto bc
}
bO=aw
bP=bN
bd:ax=Fn18830(m,av,bP,bO+1,9131314,291)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if ax==0{goto be
}
*_i32(a,uint32(l5)+16)=ax
dS= *_i32(a,uint32(l2))
ay=dS
bQ=ax
bc:if ay!=0{goto bf
}
bg:dT= *_i32(a,uint32(l5)+16)
dU= *_i32(a,uint32(l2))
dV=0
*_u8(a,uint32(dT+dU))=uint8(dV)
dW= *_i32(a,uint32(l2))
*_i32(a,uint32(l5)+20)=dW
goto K
bb:dN= *_i32(a,uint32(l2))
dO= *_i32(a,uint32(l5)+20)
bO=dN
bP=dO
goto bd
be:dQ= *_i32(a,uint32(l2))
Fn18832(m,l0,dQ)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
p=0
goto c
bf:base.MemoryCopy(m,bQ,l0,ay)
goto bg
}
func Fn19523(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,ax,c,ay,az,aA,aB,p,aC,aD,aE,aF,aG,e,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,N,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,O,bf,bg,bh,bi,P,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,Q,bv,bw,bx,by,bz,bA,R,S,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,j,q,h,T,bP,U int32
var bQ,bR,bS,V,l,r,bT,bU,bV,i,bW,W,bX,bY,bZ,b0 int32
var b1,X,Y,Z,b2,b3,b4,b5,b6,b7,aa,b8,b9,ca,cb,ab int32
var ac,cc,ad,k,ae,af,cd,ce,cf,cg,ch,b,ci,ag,cj,f int32
var ah,ck,g,ai,cl,cm,aj,cn,ak,s,co,cp,cq,B,cr,cs int32
var ct,cu,cv,al,n,cw,cx,C,t,cy,cz,cA,u,cB,cC,cD int32
var cE,cF,am,cG,cH,cI,cJ,an,cK,cL,ao,cM,ap,v,cN,cO int32
var cP,D,cQ,cR,cS,cT,cU,aq,o,cV,cW,E,w,cX,cY,cZ int32
var x,c0,c1,c2,c3,c4,ar,c5,c6,c7,c8,as,F,at,G,c9 int32
var da,y,db,dc,dd,au,H,av,I,de,df,z,dg,dh,J,di int32
var K,dj,aw,dk,dl,dm,L,dn,do,dp,d int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bw,bz,bQ,bZ,b6,b8,cl,cr,ct,cw,cB,cD,cG,cI,cK,cQ
_,_,_,_,_,_,_,_,_,_=cS,cV,c0,c2,c5,c7,dc,dg,dk,do
A=0
ax=m.G0
c=ax-128
m.G0=c
ay=Fn17210(m,l0,9792470,13)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<=0{d=A
goto b
}
aA=Fn17210(m,l0,9792802,10)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA<=0{d=A
goto b
}
p=Fn19871(m,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if uint32(p)<=2{goto q
}
*_i32(a,uint32(c)+116)=p
*_i32(a,uint32(c)+112)=9844351
aF=Fn17237(m,l0,9824977,c+112)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if 0<aF{goto h
}
d=0
b:m.G0=c+128
return d
a:return 0
h:e=0
aH=Fn17210(m,l0,9361193,22)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH<=0{d=e
goto b
}
aJ=Fn19524(m,l0,l1+4,12)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{d=e
goto b
}
aL=Fn17213(m,l0,9843598)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<=0{d=e
goto b
}
aN=Fn17213(m,l0,9718051)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN<=0{d=e
goto b
}
aP=Fn19525(m,l0,l1+20,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP<=0{d=e
goto b
}
*_i32(a,uint32(c)+80)=32
aR=Fn17237(m,l0,9135915,c+80)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR<=0{d=e
goto b
}
aT= *_i32(a,uint32(l1)+28)
N=0
aU=Fn17025(m,l0,aT,N,N)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<=0{d=e
goto b
}
aW=Fn17210(m,l0,9843598,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<=0{d=e
goto b
}
aY=Fn17210(m,l0,9722168,17)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY<=0{d=e
goto b
}
a0=Fn17210(m,l0,9613853,24)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0<=0{d=e
goto b
}
a2= *_i32(a,uint32(l1)+32)
a3=Fn17495(m,l0,a2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{d=e
goto b
}
a5=Fn17210(m,l0,9614774,25)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5<=0{d=e
goto b
}
a7= *_i32(a,uint32(l1)+36)
a8=Fn17495(m,l0,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{d=e
goto b
}
ba=Fn17210(m,l0,9843598,1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba<=0{d=e
goto b
}
*_i32(a,uint32(c)+64)=32
bc=Fn17237(m,l0,9135896,c- -64)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc<=0{d=e
goto b
}
be= *_i32(a,uint32(l1)+40)
O=0
bf=Fn17025(m,l0,be,O,O)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf<=0{d=e
goto b
}
bh=Fn17210(m,l0,9843598,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh<=0{d=e
goto b
}
P=c+124
bj= *_i32(a,uint32(l1)+44)
if P!=0{goto r
}
s:bm=Fn17210(m,l0,9792323,33)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm<=0{d=e
goto b
}
*_i32(a,uint32(c)+48)=9844351
bo=Fn17237(m,l0,9613403,c+48)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo<=0{d=e
goto b
}
bq= *_i32(a,uint32(c)+124)
br=Fn17011(m,l0,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br<=0{d=e
goto b
}
bt=Fn17213(m,l0,9843598)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt<=0{d=e
goto b
}
Q=Fn19828(m,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if Q==0{goto t
}
bz=Fn18589(m,l0,Q)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
u:R=c+120
S=c+124
if S!=0{goto v
}
w:if R!=0{goto x
}
y:bD= *_i32(a,uint32(c)+124)
if bD!=0{goto z
}
A:bJ= *_i32(a,uint32(c)+120)
if bJ==0{goto i
}
*_i32(a,uint32(c))=9844351
bK=Fn17237(m,l0,9614666,c)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK<=0{goto d
}
bM= *_i32(a,uint32(c)+120)
bN=Fn19526(m,l0,bM,12)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto i
}
d:d=0
goto b
q: *_i32(a,uint32(c)+96)=9844351
*_i32(a,uint32(c)+104)=p
*_i32(a,uint32(c)+100)=p+1
aD=Fn17237(m,l0,9823332,c+96)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if 0<aD{goto h
}
d=0
goto b
r:bk= *_i32(a,uint32(bj))
bl= *_i32(a,uint32(bk))
*_i32(a,uint32(P))=bl
goto s
t: *_i32(a,uint32(c)+32)=9844351
bw=Fn17237(m,l0,9722974,c+32)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn19484(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto u
v:bB= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(S))=bB
goto w
x:bC= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(R))=bC
goto y
i:j= *_i32(a,uint32(l1)+56)
q=m.G0
h=q+ -64
m.G0=h
T=1
if j==0{goto B
}
bP= *_i32(a,uint32(j))
U=bP
C:if U<=0{k=T
goto c
}
*_i32(a,uint32(h)+56)=8564831
*_i32(a,uint32(h)+52)=9844351
*_i32(a,uint32(h)+48)=8
bQ=Fn17237(m,l0,9792191,q+-16)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if j==0{goto D
}
bS= *_i32(a,uint32(j))
V=bS
E:if V<=0{k=T
goto c
}
l=A
F:r=0
if j==r{i=r
goto e
}
if l<0{i=r
goto e
}
bT= *_i32(a,uint32(j))
if bT<=l{i=r
goto e
}
bU= *_i32(a,uint32(j)+4)
bV= *_i32(a,uint32(bU+l<<2))
i=bV
e:if i==0{goto G
}
bW= *_i32(a,uint32(i))
W=bW
H: *_i32(a,uint32(h)+36)=9844351
*_i32(a,uint32(h)+32)=12
bX=Fn17237(m,l0,8605332,q+-32)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX<=0{goto I
}
bZ=Fn17011(m,l0,W)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if i==0{goto J
}
b1= *_i32(a,uint32(i)+4)
X=base.B2i32(0<b1)
K:if X!=0{goto L
}
Y=9844351
M: *_i32(a,uint32(h)+16)=Y
Z=0
b2=Fn17237(m,l0,9741790,q+-48)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2<=0{k=Z
goto c
}
b4=Fn19713(m,l0,i,16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{goto N
}
O:ca=Fn17210(m,l0,9843598,1)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca<=0{k=Z
goto c
}
ab=1
ac=l+ab
if j==0{goto P
}
cc= *_i32(a,uint32(j))
ad=cc
Q:if ac<ad{l=ac
goto F
}
k=ab
c:m.G0=h- -64
if k==0{goto R
}
ae=c+120
af=c+124
if ae!=0{goto S
}
T:if af!=0{goto U
}
V:cd= *_i32(a,uint32(c)+124)
ce= *_i32(a,uint32(c)+120)
cf=Fn19525(m,l0,cd,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf<=0{goto W
}
ch=m.G0
b=ch-208
m.G0=b
ci= *_i32(a,uint32(l1)+200)
if ci==0{goto j
}
ag= *_i32(a,uint32(l1)+200)
if ag!=0{goto X
}
f=0
Y:ah= *_i32(a,uint32(l1)+200)
if ah!=0{goto Z
}
g=0
aa:if f!=0{goto ab
}
*_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=0
cI=Fn17237(m,l0,9800265,b+80)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
ac:if g!=0{goto ad
}
*_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=0
c7=Fn17237(m,l0,9800286,b+48)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
ae:as=b+120
F=0
at= *_i32(a,uint32(l1)+200)
if at==F{y=F
goto k
}
G= *_i32(a,uint32(at)+8)
if G==0{y=F
goto k
}
if as!=0{goto af
}
ag:da= *_i32(a,uint32(G)+8)
y=da
k:if y!=0{goto ah
}
ai:au=b+124
H=0
av= *_i32(a,uint32(l1)+200)
if av==H{z=H
goto l
}
I= *_i32(a,uint32(av)+12)
if I==0{z=H
goto l
}
if au!=0{goto aj
}
ak:df= *_i32(a,uint32(I)+8)
z=df
l:if z==0{goto j
}
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=0
dg=Fn17237(m,l0,9614429,b+16)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
J=0
*_i32(a,uint32(b)+120)=J
di= *_i32(a,uint32(b)+124)
if J<di{goto al
}
am:do=Fn17210(m,l0,9843598,1)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
j:m.G0=b+208
d=1
goto b
z: *_i32(a,uint32(c)+16)=9844351
bE=Fn17237(m,l0,9614689,c+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE<=0{goto d
}
bG= *_i32(a,uint32(c)+124)
bH=Fn19526(m,l0,bG,12)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto d
}
goto A
B:U= -1
goto C
D:V= -1
goto E
G:W=0
goto H
I:k=0
goto c
J:X=0
goto K
L:Y=8804891
goto M
N: *_i32(a,uint32(h)+4)=9844351
*_i32(a,uint32(h))=16
b6=Fn17237(m,l0,8605332,h)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if i!=0{goto an
}
aa=0
ao:b8=Fn19520(m,l0,aa)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto O
an:aa=i+8
goto ao
P:ad= -1
goto Q
R:d=0
goto b
S: *_i32(a,uint32(ae))=l1+80
goto T
U: *_i32(a,uint32(af))=l1+72
goto V
W:d=0
goto b
X:cj= *_i32(a,uint32(ag))
f=cj
goto Y
Z:ck= *_i32(a,uint32(ah)+4)
g=ck
goto aa
ab:ai=9844351
*_i32(a,uint32(b)+108)=ai
*_i32(a,uint32(b)+100)=ai
*_i32(a,uint32(b)+96)=0
*_i32(a,uint32(b)+104)=2
cl=Fn17237(m,l0,8605260,b+96)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aj=0
*_i32(a,uint32(b)+120)=aj
if f==aj{goto ap
}
cn= *_i32(a,uint32(f))
ak=cn
aq:if ak<=0{goto m
}
s=0
if f==s{B=s
goto n
}
co= *_i32(a,uint32(f))
if co<=s{B=s
goto n
}
cp= *_i32(a,uint32(f)+4)
cq= *_i32(a,uint32(cp+0))
B=cq
n:cr=Fn19064(m,b+128,80,B,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn17213(m,l0,b+128)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(b)+120)=1
if f==0{goto ar
}
cv= *_i32(a,uint32(f))
al=cv
as:if al<2{goto m
}
n=2
at:cw=Fn17213(m,l0,9716809)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
C=n-1
t=0
if f==t{u=t
goto f
}
if C<0{u=t
goto f
}
cy= *_i32(a,uint32(f))
if cy<=C{u=t
goto f
}
cz= *_i32(a,uint32(f)+4)
cA= *_i32(a,uint32(cz+C<<2))
u=cA
f:cB=Fn19064(m,b+128,80,u,0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn17213(m,l0,b+128)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(b)+120)=n
if f==0{goto au
}
cF= *_i32(a,uint32(f))
am=cF
av:if n<am{n=n+1
goto at
}
m:cG=Fn17213(m,l0,9843598)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto ac
ap:ak= -1
goto aq
ar:al= -1
goto as
au:am= -1
goto av
ad:an=9844351
*_i32(a,uint32(b)+76)=an
*_i32(a,uint32(b)+68)=an
*_i32(a,uint32(b)+64)=0
*_i32(a,uint32(b)+72)=2
cK=Fn17237(m,l0,8605281,b- -64)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
ao=0
*_i32(a,uint32(b)+120)=ao
if g==ao{goto aw
}
cM= *_i32(a,uint32(g))
ap=cM
ax:if ap<=0{goto o
}
v=0
if g==v{D=v
goto p
}
cN= *_i32(a,uint32(g))
if cN<=v{D=v
goto p
}
cO= *_i32(a,uint32(g)+4)
cP= *_i32(a,uint32(cO+0))
D=cP
p:cQ=Fn19064(m,b+128,80,D,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS=Fn17213(m,l0,b+128)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(b)+120)=1
if g==0{goto ay
}
cU= *_i32(a,uint32(g))
aq=cU
az:if aq<2{goto o
}
o=2
aA:cV=Fn17213(m,l0,9716809)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
E=o-1
w=0
if g==w{x=w
goto g
}
if E<0{x=w
goto g
}
cX= *_i32(a,uint32(g))
if cX<=E{x=w
goto g
}
cY= *_i32(a,uint32(g)+4)
cZ= *_i32(a,uint32(cY+E<<2))
x=cZ
g:c0=Fn19064(m,b+128,80,x,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn17213(m,l0,b+128)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(b)+120)=o
if g==0{goto aB
}
c4= *_i32(a,uint32(g))
ar=c4
aC:if o<ar{o=o+1
goto aA
}
o:c5=Fn17213(m,l0,9843598)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto ae
aw:ap= -1
goto ax
ay:aq= -1
goto az
aB:ar= -1
goto aC
af:c9= *_i32(a,uint32(G))
*_i32(a,uint32(as))=c9
goto ag
ah: *_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+36)=9844351
db= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+40)=db
*_i32(a,uint32(b)+44)=y
dc=Fn17237(m,l0,9732364,b+32)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto ai
aj:de= *_i32(a,uint32(I))
*_i32(a,uint32(au))=de
goto ak
al:K=J
aD:dj=int32(*_u8(a,uint32(K+z)))
*_i32(a,uint32(b)+4)=dj
if K!=0{goto aE
}
aw=9844351
aF: *_i32(a,uint32(b))=aw
dk=Fn17237(m,l0,9176474,b)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(b)+120)
L=dm+1
*_i32(a,uint32(b)+120)=L
dn= *_i32(a,uint32(b)+124)
if L<dn{K=L
goto aD
}
goto am
aE:aw=9362624
goto aF
}
func Fn20715(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,ai,ax,aj,am,ak,an,ao,ay,Z,ap,al int32
var i,aa,ab,ac,ad,ae,af,ag,j,k,J,L,K,N,O,P int64
var Q,l,n,ah,az,aA,aB,aC,o,b,c,d,e,f,g,h int64
var p,q,r,s,t,u,v,w,x,y,z,A,B,C,D,E int64
var F,R,S,T,U,V,W,X,G,H,I,aq,ar,as,at,au int64
var av,aw int64
Y=l1+80
ai= *_i32(a,uint32(l1)+208)
ax=128
*_u8(a,uint32(Y+ai))=uint8(ax)
aj=ai+1
if uint32(aj)<113{goto c
}
am=127-ai
if am!=0{goto d
}
e:Fn20716(m,l1,Y,1)
a=m.M
ak=0
f:an=0
ao=112-ak
if ao!=0{goto g
}
h:i= *_i64(a,uint32(l1)+72)
aa=56
ab=65280
ac=40
ad=16711680
ae=24
af=4278190080
ag=8
*_i64(a,uint32(l1)+192)=i<<(uint(aa)%64)|i&ab<<(uint(ac)%64)|(i&ad<<(uint(ae)%64)|i&af<<(uint(ag)%64))|(int64(uint64(i)>>(uint(ag)%64))&af|int64(uint64(i)>>(uint(ae)%64))&ad|(int64(uint64(i)>>(uint(ac)%64))&ab|int64(uint64(i)>>(uint(aa)%64))))
j= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(l1)+200)=j<<(uint(aa)%64)|j&ab<<(uint(ac)%64)|(j&ad<<(uint(ae)%64)|j&af<<(uint(ag)%64))|(int64(uint64(j)>>(uint(ag)%64))&af|int64(uint64(j)>>(uint(ae)%64))&ad|(int64(uint64(j)>>(uint(ac)%64))&ab|int64(uint64(j)>>(uint(aa)%64))))
Fn20716(m,l1,Y,1)
a=m.M
if l0==0{al=an
goto b
}
ay= *_i32(a,uint32(l1)+212)
switch ay-24{case 0:goto i
default:al=an
case 4:goto j
case 8:goto k
case 24:goto l
case 40:goto m
}
b:return al
c:ak=aj
goto f
d:base.MemoryFill(m,Y+aj,int32(0),am)
goto e
g:base.MemoryFill(m,Y+ak,int32(0),ao)
goto h
a:al=1
goto b
m:Z=0
n:I= *_i64(a,uint32(l1+Z))
aq=56
ar=65280
as=40
at=16711680
au=24
av=4278190080
aw=8
*_i64(a,uint32(l0+Z))=I<<(uint(aq)%64)|I&ar<<(uint(as)%64)|(I&at<<(uint(au)%64)|I&av<<(uint(aw)%64))|(int64(uint64(I)>>(uint(aw)%64))&av|int64(uint64(I)>>(uint(au)%64))&at|(int64(uint64(I)>>(uint(as)%64))&ar|int64(uint64(I)>>(uint(aq)%64))))
ap=Z+8
if ap!=64{Z=ap
goto n
}
goto a
i:F= *_i64(a,uint32(l1))
R=56
S=65280
T=40
U=16711680
V=24
W=4278190080
X=8
*_i64(a,uint32(l0))=F<<(uint(R)%64)|F&S<<(uint(T)%64)|(F&U<<(uint(V)%64)|F&W<<(uint(X)%64))|(int64(uint64(F)>>(uint(X)%64))&W|int64(uint64(F)>>(uint(V)%64))&U|(int64(uint64(F)>>(uint(T)%64))&S|int64(uint64(F)>>(uint(R)%64))))
G= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=G<<(uint(R)%64)|G&S<<(uint(T)%64)|(G&U<<(uint(V)%64)|G&W<<(uint(X)%64))|(int64(uint64(G)>>(uint(X)%64))&W|int64(uint64(G)>>(uint(V)%64))&U|(int64(uint64(G)>>(uint(T)%64))&S|int64(uint64(G)>>(uint(R)%64))))
H= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=H<<(uint(R)%64)|H&S<<(uint(T)%64)|(H&U<<(uint(V)%64)|H&W<<(uint(X)%64))|(int64(uint64(H)>>(uint(X)%64))&W|int64(uint64(H)>>(uint(V)%64))&U|(int64(uint64(H)>>(uint(T)%64))&S|int64(uint64(H)>>(uint(R)%64))))
goto a
k:u= *_i64(a,uint32(l1))
v=56
w=65280
x=40
y=16711680
z=24
A=4278190080
B=8
*_i64(a,uint32(l0))=u<<(uint(v)%64)|u&w<<(uint(x)%64)|(u&y<<(uint(z)%64)|u&A<<(uint(B)%64))|(int64(uint64(u)>>(uint(B)%64))&A|int64(uint64(u)>>(uint(z)%64))&y|(int64(uint64(u)>>(uint(x)%64))&w|int64(uint64(u)>>(uint(v)%64))))
C= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=C<<(uint(v)%64)|C&w<<(uint(x)%64)|(C&y<<(uint(z)%64)|C&A<<(uint(B)%64))|(int64(uint64(C)>>(uint(B)%64))&A|int64(uint64(C)>>(uint(z)%64))&y|(int64(uint64(C)>>(uint(x)%64))&w|int64(uint64(C)>>(uint(v)%64))))
D= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=D<<(uint(v)%64)|D&w<<(uint(x)%64)|(D&y<<(uint(z)%64)|D&A<<(uint(B)%64))|(int64(uint64(D)>>(uint(B)%64))&A|int64(uint64(D)>>(uint(z)%64))&y|(int64(uint64(D)>>(uint(x)%64))&w|int64(uint64(D)>>(uint(v)%64))))
E= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=E<<(uint(v)%64)|E&w<<(uint(x)%64)|(E&y<<(uint(z)%64)|E&A<<(uint(B)%64))|(int64(uint64(E)>>(uint(B)%64))&A|int64(uint64(E)>>(uint(z)%64))&y|(int64(uint64(E)>>(uint(x)%64))&w|int64(uint64(E)>>(uint(v)%64))))
goto a
l:o= *_i64(a,uint32(l1))
b=56
c=65280
d=40
e=16711680
f=24
g=4278190080
h=8
*_i64(a,uint32(l0))=o<<(uint(b)%64)|o&c<<(uint(d)%64)|(o&e<<(uint(f)%64)|o&g<<(uint(h)%64))|(int64(uint64(o)>>(uint(h)%64))&g|int64(uint64(o)>>(uint(f)%64))&e|(int64(uint64(o)>>(uint(d)%64))&c|int64(uint64(o)>>(uint(b)%64))))
p= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=p<<(uint(b)%64)|p&c<<(uint(d)%64)|(p&e<<(uint(f)%64)|p&g<<(uint(h)%64))|(int64(uint64(p)>>(uint(h)%64))&g|int64(uint64(p)>>(uint(f)%64))&e|(int64(uint64(p)>>(uint(d)%64))&c|int64(uint64(p)>>(uint(b)%64))))
q= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=q<<(uint(b)%64)|q&c<<(uint(d)%64)|(q&e<<(uint(f)%64)|q&g<<(uint(h)%64))|(int64(uint64(q)>>(uint(h)%64))&g|int64(uint64(q)>>(uint(f)%64))&e|(int64(uint64(q)>>(uint(d)%64))&c|int64(uint64(q)>>(uint(b)%64))))
r= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=r<<(uint(b)%64)|r&c<<(uint(d)%64)|(r&e<<(uint(f)%64)|r&g<<(uint(h)%64))|(int64(uint64(r)>>(uint(h)%64))&g|int64(uint64(r)>>(uint(f)%64))&e|(int64(uint64(r)>>(uint(d)%64))&c|int64(uint64(r)>>(uint(b)%64))))
s= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=s<<(uint(b)%64)|s&c<<(uint(d)%64)|(s&e<<(uint(f)%64)|s&g<<(uint(h)%64))|(int64(uint64(s)>>(uint(h)%64))&g|int64(uint64(s)>>(uint(f)%64))&e|(int64(uint64(s)>>(uint(d)%64))&c|int64(uint64(s)>>(uint(b)%64))))
t= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+40)=t<<(uint(b)%64)|t&c<<(uint(d)%64)|(t&e<<(uint(f)%64)|t&g<<(uint(h)%64))|(int64(uint64(t)>>(uint(h)%64))&g|int64(uint64(t)>>(uint(f)%64))&e|(int64(uint64(t)>>(uint(d)%64))&c|int64(uint64(t)>>(uint(b)%64))))
goto a
j:k= *_i64(a,uint32(l1))
J=56
L=65280
K=40
N=16711680
O=24
P=4278190080
Q=8
*_i64(a,uint32(l0))=k<<(uint(J)%64)|k&L<<(uint(K)%64)|(k&N<<(uint(O)%64)|k&P<<(uint(Q)%64))|(int64(uint64(k)>>(uint(Q)%64))&P|int64(uint64(k)>>(uint(O)%64))&N|(int64(uint64(k)>>(uint(K)%64))&L|int64(uint64(k)>>(uint(J)%64))))
l= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=l<<(uint(J)%64)|l&L<<(uint(K)%64)|(l&N<<(uint(O)%64)|l&P<<(uint(Q)%64))|(int64(uint64(l)>>(uint(Q)%64))&P|int64(uint64(l)>>(uint(O)%64))&N|(int64(uint64(l)>>(uint(K)%64))&L|int64(uint64(l)>>(uint(J)%64))))
n= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=n<<(uint(J)%64)|n&L<<(uint(K)%64)|(n&N<<(uint(O)%64)|n&P<<(uint(Q)%64))|(int64(uint64(n)>>(uint(Q)%64))&P|int64(uint64(n)>>(uint(O)%64))&N|(int64(uint64(n)>>(uint(K)%64))&L|int64(uint64(n)>>(uint(J)%64))))
ah= *_i64(a,uint32(l1)+24)
az=int64(uint64(ah)>>32)
*_u8(a,uint32(l0)+27)=uint8(az)
aA=int64(uint64(ah)>>(uint(K)%64))
*_u8(a,uint32(l0)+26)=uint8(aA)
aB=int64(uint64(ah)>>48)
*_u8(a,uint32(l0)+25)=uint8(aB)
aC=int64(uint64(ah)>>(uint(J)%64))
*_u8(a,uint32(l0)+24)=uint8(aC)
goto a
}
func Fn22454(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,aF,b,X,v,l,w,n,o,p,q,r,aG,aH,aI,aJ int32
var aK,aL,A,aM,aN,aO,s,c,f,h,i,j,Y,Z,aP,aQ int32
var aR,aS,aa,aT,aU,y,g,I,t,d,e,J,aV,aW,K,aX int32
var ab,aY,aZ,a0,a1,a2,a3,C,a4,a5,a6,a7,x,a8,a9,ac int32
var ba,bb,bc,bd,ad,be,ae,bf,bg,bh,af,bi,bj,ag,bk,bl int32
var bm,ah,bn,L,D,bo,N,bp,bq,br,ai,bs,bt,bu,bv,O int32
var bw,bx,aj,by,bz,bA,bB,ak,P,al,am,B,bC,bD,an,bE int32
var bF,bG,bH,bI,bJ,E,bK,ao,ap,bL,aq,ar,bM,as,at,au int32
var Q,R,F,bN,bO,bP,bQ,av,bR,bS,bT,bU,bV,bW,G,bX int32
var bY,aw,bZ,b0,b1,b2,b3,b4,b5,b6,ax,b7,z,S,ay,az int32
var aA,T,b8,b9,ca,cb,U,V,cc,cd,ce,cf,aB,cg,aC,W int32
var ch,ci,aD,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,H,cu int32
var cv,cw,cx,cy,aE,cz,cA,cB,cC,k int32
var cD,cE,cF,cG,cH,cI int64
u=0
aF=m.G0
b=aF-256
m.G0=b
if l0==u{k=u
goto c
}
if l1==0{goto f
}
X= *_i32(a,uint32(l1))
if X==0{goto f
}
v=l1
l=u
w=X
n=u
o=u
p=u
q=u
r=u
r:aG=int32(*_u8(a,uint32(w)))
switch aG-97{case 0:goto s
default:s=l
c=n
f=o
h=p
i=q
j=r
case 3:goto t
case 12:goto u
case 15:goto v
case 18:goto w
}
d:Y=v+20
Z= *_i32(a,uint32(Y))
if Z!=0{v=Y
l=s
w=Z
n=c
o=f
p=h
q=i
r=j
goto r
}
if j==0{goto m
}
aP=Fn18863(m,b+228,b+80,128)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto x
}
aU= *_i32(a,uint32(l0)+84)
switch aU-1{case 0:goto y
default:case 5:goto z
}
Fn17928(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17929(m,9129927,367,9019908)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b)+16)=b2
Fn17930(m,57,524556,9105635,b+16)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
e:Fn18876(m,b+228)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
k=0
c:m.G0=b+256
return k
f:k=1
goto c
h:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9111320,A,8675265)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+64)=w
Fn17930(m,57,252,9040380,b- -64)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
k=0
goto c
w:aL=Fn37990(m,8762680,w+1)
a=m.M
if aL!=0{s=l
c=n
f=o
h=p
i=q
j=r
goto d
}
if n==0{s=l
c=v
f=o
h=p
i=q
j=r
goto d
}
A=121
goto h
v:aK=Fn37990(m,8970432,w+1)
a=m.M
if aK!=0{s=l
c=n
f=o
h=p
i=q
j=r
goto d
}
if o==0{s=l
c=n
f=v
h=p
i=q
j=r
goto d
}
A=110
goto h
u:aJ=Fn37990(m,8464514,w+1)
a=m.M
if aJ!=0{s=l
c=n
f=o
h=p
i=q
j=r
goto d
}
if p==0{s=l
c=n
f=o
h=v
i=q
j=r
goto d
}
A=99
goto h
t:aI=Fn37990(m,8464904,w+1)
a=m.M
if aI!=0{s=l
c=n
f=o
h=p
i=q
j=r
goto d
}
if q==0{s=l
c=n
f=o
h=p
i=v
j=r
goto d
}
A=75
goto h
s:aH=Fn37990(m,9021161,w+1)
a=m.M
if aH!=0{s=l
c=n
f=o
h=p
i=q
j=r
goto d
}
if l==0{s=v
c=n
f=o
h=p
i=q
j=v
goto d
}
A=64
goto h
a:return 0
m:if f==0{goto i
}
aB= *_i32(a,uint32(l0)+84)
cg= *_i32(a,uint32(f)+4)
if cg==4{goto A
}
ck=Fn18897(m,f,aB)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck!=0{goto i
}
k=0
goto c
x:Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9129927,331,9019908)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aa=0
Fn17930(m,57,524303,aa,aa)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
k=0
goto c
B:ax=b+76
if ax==0{goto C
}
b7= *_i32(a,uint32(b+228)+12)
*_i32(a,uint32(ax))=b7
C:z=b+228
S=0
ay= *_i32(a,uint32(z)+4)
if ay==S{goto D
}
T=ay
E:b8=int32(*_u8(a,uint32(z)+24))
if b8&1!=0{goto F
}
cb= *_i32(a,uint32(z)+8)
U=T+cb
n:V=U
G:Fn18876(m,b+228)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if V!=0{goto H
}
I:k=0
goto c
o:b4=Fn18868(m,b+228)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=0{goto B
}
goto e
z:ad= *_i32(a,uint32(l0)+148)
switch ad+4{case 0:goto J
default:L=ad
case 3:goto K
}
L:if 1<uint32(L+3){B=L
goto M
}
D= -1
N:bo= *_i32(a,uint32(l0)+20)
N=Fn18082(m,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if N<=0{goto O
}
bt= *_i32(a,uint32(l0)+8)
bu= *_i32(a,uint32(bt)+16)
bv=Fn17304(m,bu)
a=m.M
O=base.I32_div_s(bv+7,int32(8))
if base.B2i32(3<=O)&base.B2i32(N<=O-2)==0{goto P
}
bz= *_i32(a,uint32(l0)+8)
bA= *_i32(a,uint32(bz)+16)
bB=Fn17304(m,bA)
a=m.M
if bB&7==1{goto Q
}
ak= -2
R:P=O-N+ak
if P<D{goto S
}
al=D
T:if D<0{goto U
}
am=al
V:B=am
M:if B<0{goto W
}
bF= *_i32(a,uint32(l0)+152)
if B<bF{goto X
}
E=b+208
if E==0{goto Y
}
bK= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(E)+16)=bK
cD= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(E)+8)=cD
cE= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(E))=cE
ao=1
Z:if ao==0{goto j
}
ap=b+208
bL= *_i32(a,uint32(l0)+28)
if ap==0{goto aa
}
*_i32(a,uint32(ap))=bL
aq=1
ab:if aq==0{goto j
}
ar=b+208
bM= *_i32(a,uint32(l0)+92)
if ar==0{goto ac
}
*_i32(a,uint32(ar)+8)=bM
as=1
ad:if as==0{goto j
}
at=b+208
if at==0{goto ae
}
*_i32(a,uint32(at)+12)=B
au=1
af:if au==0{goto j
}
Q=b+208
R=0
F=b+228
bN=Fn21668(m,F)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{G=R
goto k
}
if Q==0{goto ag
}
bP= *_i32(a,uint32(b+224))
bQ= *(*int32)(unsafe.Add(a,_consts[39]))
cF= *_i64(a,uint32(Q))
cG= *(*int64)(unsafe.Add(a,_consts[40]))
cH= *_i64(a,uint32(b+216))
cI= *(*int64)(unsafe.Add(a,_consts[41]))
av=base.B2i32(base.I64_extend_i32_u(bP^bQ)|(cF^cG|(cH^cI))==0)
ah:if av!=0{goto p
}
bR=Fn22814(m,F,Q)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!=0{goto p
}
G=R
k:if G!=0{goto o
}
j:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9129927,362,9019908)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aw=0
Fn17930(m,57,786691,aw,aw)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto e
y:y=b+228
g=11
I= -1
t= *_i32(a,uint32(l0)+28)
if t<=256{goto ai
}
switch t-1094{case 0:goto aj
case 1:goto ak
case 2:goto al
case 3:goto am
case 4:goto an
case 5:goto ao
default:}
switch t-672{case 0:goto ap
case 1:goto aq
case 2:goto ar
case 3:goto as
default:}
if t!=257{x=I
goto g
}
d=24558161
e=g
b:J=0
aV=Fn21668(m,y)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{x=J
goto g
}
K=0
aX=m.G0
ab=aX-16
m.G0=ab
aY=Fn18869(m,y)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{C=K
goto l
}
a0=Fn18860(m,y)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{C=K
goto l
}
a2=Fn18870(m,y,5,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{C=K
goto l
}
C=1
l:m.G0=ab+16
if C==0{x=J
goto g
}
a4=Fn21663(m,y,-1,d,e)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{x=J
goto g
}
a6=Fn21669(m,y)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
x=base.B2i32(a6!=0)
g:if 0<x{goto o
}
Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if x==0{goto at
}
Fn17929(m,9129927,346,9019908)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=bc
Fn17930(m,57,524556,9106120,b+32)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto e
ao:d=24558150
e=g
goto b
an:d=24558139
e=g
goto b
am:d=24558128
e=g
goto b
al:d=24558117
e=g
goto b
ak:d=24558106
e=g
goto b
aj:d=24558095
e=g
goto b
ar:d=24558084
e=g
goto b
aq:d=24558073
e=g
goto b
ap:d=24558062
e=g
goto b
as:d=24558051
e=g
goto b
au:if t!=64{x=I
goto g
}
d=24558040
e=g
goto b
av:d=24558180
e=7
goto b
aw:d=24558029
e=g
goto b
ai:if t<=94{goto ax
}
if t==95{goto av
}
if t!=117{x=I
goto g
}
d=24558172
e=8
goto b
ax:switch t-3{case 0:d=24558018
e=g
goto b
case 1:goto aw
default:goto au
}
at:Fn17929(m,9129927,343,9019908)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ac=0
Fn17930(m,57,786691,ac,ac)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto e
J:bj= *_i32(a,uint32(l0)+20)
ag=Fn18082(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if 0<ag{D=ag
goto N
}
Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9129927,286,8762643)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ah=0
Fn17930(m,57,122,ah,ah)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto e
K:be= *_i32(a,uint32(l0)+20)
ae=Fn18082(m,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<ae{L=ae
goto L
}
Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9129927,280,8762643)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
af=0
Fn17930(m,57,122,af,af)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto e
O:Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9129927,294,8762643)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ai=0
Fn17930(m,57,122,ai,ai)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto e
P:Fn17928(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn17929(m,9129927,298,8762643)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aj=0
Fn17930(m,57,158,aj,aj)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto e
Q:ak= -3
goto R
S:al=P
goto T
U:am=P
goto V
W:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9129927,308,8762643)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
an=0
Fn17930(m,57,786691,an,an)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto e
X:Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9129927,311,8762643)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(b)+52)=B
*_i32(a,uint32(b)+48)=bI
Fn17930(m,57,172,9105090,b+48)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto e
Y:ao=0
goto Z
aa:aq=0
goto ab
ac:as=0
goto ad
ae:au=0
goto af
p:bT=Fn21663(m,F,-1,24558007,11)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{G=R
goto k
}
bV=Fn21669(m,F)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
G=base.B2i32(bV!=0)
goto k
ag:av=1
goto ah
D:az= *_i32(a,uint32(z))
if az==0{U=S
goto n
}
aA= *_i32(a,uint32(az)+4)
if aA==0{U=S
goto n
}
T=aA
goto E
F:b9= *_i32(a,uint32(z)+16)
ca= *_i32(a,uint32(z)+8)
V=T+b9-ca
goto G
H:cd= *_i32(a,uint32(b)+76)
ce=Fn18917(m,j,V,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto m
}
goto I
i:if i==0{goto q
}
cq=Fn18915(m,i,l0+32)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq!=0{goto q
}
k=0
goto c
ay:cm= *_i32(a,uint32(W<<2)+uint32(_consts[42]))
cn= *_i32(a,uint32(cm)+4)
co=Fn18915(m,f,cn)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co!=0{goto i
}
k=0
goto c
A:aC=1
W=aB-aC
if base.B2i32(uint32(W)<=5)&(int32(base.Ui32(int32(53))>>(uint(W)%32))&aC)!=0{goto ay
}
Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9129927,1460,8568968)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aD=0
Fn17930(m,57,786691,aD,aD)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto i
q:if h==0{goto az
}
cs=Fn18915(m,h,l0+96)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{k=0
goto c
}
az:if c==0{goto f
}
H= *_i32(a,uint32(l0)+148)
cu= *_i32(a,uint32(c)+4)
if cu!=4{goto aA
}
if uint32(H)<=4294967291{goto aB
}
cA= *_i32(a,uint32(H<<2)+uint32(_consts[43]))
cB=Fn18915(m,c,cA)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB!=0{goto f
}
k=0
goto c
aA:cv=Fn18897(m,c,H)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=0{goto f
}
k=0
goto c
aC: *_i32(a,uint32(c)+16)=aE
goto f
aB:cx= *_i32(a,uint32(c)+12)
cy= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b))=H
aE=Fn17239(m,cy,cx,9106399,b)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if 0<aE{goto aC
}
k=0
goto c
}
func Fn24754(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,bR,b,bS,bT,B,al,am,an,C,bU,c,ao,bV,bW,s int32
var D,t,bX,bY,bZ,b0,b1,b2,ap,b3,u,aq,b4,b5,b6,ar int32
var as,b7,at,au,b8,b9,ca,av,aw,cb,ax,ay,cc,az,cd,ce int32
var cf,aA,aB,cg,aC,aD,ch,aE,ci,cj,ck,aF,cl,cm,aG,cn int32
var co,cp,E,aH,cq,aI,cr,cs,ct,aJ,aK,cu,cv,cw,F,cx int32
var aL,cy,e,cz,h,cA,cB,cC,G,f,cD,i,cE,cF,cG,H int32
var cH,n,aM,cI,I,J,cJ,aN,cK,cL,aO,aP,aQ,cM,aR,cN int32
var K,L,cO,cP,cQ,aS,aT,aU,cR,cS,o,aV,cT,N,O,cU int32
var aW,cV,cW,aX,aY,aZ,cX,a0,cY,P,Q,cZ,c0,c1,a1,a2 int32
var a3,c2,v,k,c3,c4,a4,c5,R,S,c6,a5,c7,c8,a6,a7 int32
var c9,da,db,dc,a8,dd,T,U,de,a9,df,dg,ba,bb,dh,di int32
var dj,bc,dk,dl,dm,dn,bd,V,w,x,do,dp,be,dq,j,W int32
var dr,ds,d,dt,X,du,g,dv,dw,dx,bf,bg,bh,bi,bj,p int32
var bk,dy,dz,dA,dB,dC,dD,bl,dE,dF,bm,bn,dG,dH,bo,bp int32
var bq,dI,dJ,br,bs,bt,bu,bv,dK,dL,dM,dN,bw,dO,dP,dQ int32
var dR,y,dS,bx,dT,dU,dV,by,dW,bz,bA,bB,Y,dX,bC,dY int32
var dZ,d0,d1,bD int32
var d2,d3,d4,bE,d5,Z,aa,d6,d7,ab,bF,bG,d8,ac,bH,ad int64
var z,ae,bI,bJ,d9,l,ea,eb,ec,bK,ed,af,ag,ee,ef,ah int64
var bL,bM,eg,ai,bN,aj,A,ak,bO,bP,eh,q,bQ,ei,ej,ek int64
r=0
bR=m.G0
b=bR-112
m.G0=b
*_i32(a,uint32(l1)+8)=r
bS= *_i32(a,uint32(l1)+12)
if bS!=0{goto z
}
C=r
A:if C!=0{goto B
}
C:c= *_i32(a,uint32(l0)+16)
if c==0{goto i
}
ao= *_i32(a,uint32(l0)+8)
switch ao{case 0,1,2,3,12,13,14,15:goto i
case 4:goto D
case 5,6:goto E
case 7,8:goto F
case 9:goto G
case 10,11:goto H
default:}
*_i32(a,uint32(b)+80)=ao
Fn24486(m,l0,9100227,b+80)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
i:X=0
du=int32(*_u8(a,uint32(l0)+1075))
if du&64==X{goto d
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto I
}
dx= *(*int32)(unsafe.Add(a,_consts[44]))
if dx<=0{goto d
}
J:bf=int32(*_u8(a,uint32(l0)+1908))
if uint32(bf)<=11{goto K
}
p=X
L:bk= *_i32(a,uint32(l1)+8)
switch bk{case 0:goto M
case 1:goto N
case 2:goto O
default:}
if g!=0{goto P
}
Q: *_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=bk
Fn24494(m,l0,8438785,b)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
f:dN=int32(*_u8(a,uint32(l0)+1075))
if dN&64==0{goto d
}
bw= *_i32(a,uint32(l0)+2064)
if bw!=0{goto R
}
dQ= *(*int32)(unsafe.Add(a,_consts[45]))
if dQ<=0{goto d
}
S:dR=m.G0
y=dR-16
m.G0=y
if l0==0{goto e
}
dS=int32(*_u8(a,uint32(l0)+1075))
if dS&64==0{goto e
}
bx= *_i32(a,uint32(l0)+2064)
if bx!=0{goto T
}
dV= *(*int32)(unsafe.Add(a,_consts[45]))
if dV<=0{goto e
}
U:by= *_i32(a,uint32(l0)+20)
if by==0{goto e
}
dW=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(dW){goto e
}
bz=l0+1096
Fn25425(m,bz)
a=m.M
ej=Fn25427(m,bz,by+216)
a=m.M
bA=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(bA){goto e
}
bB=bA
V:Y=bB&255
dX=int32(*_u8(a,uint32(l0)+1075))
if dX&64==0{goto h
}
bC= *_i32(a,uint32(l0)+2064)
if bC!=0{goto W
}
d0= *(*int32)(unsafe.Add(a,_consts[45]))
if d0<=0{goto h
}
X:ek= *_i64(a,uint32(l0+1800+Y<<3))
*_i64(a,uint32(y))=ek-ej
Fn24492(m,l0,Y,8531179,y)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
h:bD=int32(*_u8(a,uint32(Y+(l0+1896))))
if uint32(bD)<12{bB=bD
goto V
}
e:m.G0=y+16
d:m.G0=b+112
return
z:bT= *_i32(a,uint32(l1))
B=bT
al=r
Y: *_i32(a,uint32(B))= -1
am=al+1
an= *_i32(a,uint32(l1)+12)
if uint32(am)<uint32(an){B=B+4
al=am
goto Y
}
C=an
goto A
B:bU= *_i32(a,uint32(l1)+4)
base.MemoryFill(m,bU,int32(0),C)
goto C
c:if d==0{goto i
}
if d==27{goto d
}
*_i32(a,uint32(b)+96)=d
Fn24486(m,l0,9104679,b+96)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto d
o:dr=Fn24332(m,l0,c,l1)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
d=dr
goto c
b:aL=0
cy= *_i32(a,uint32(l1)+8)
if cy==aL{W=aL
goto Z
}
e=l0+1256
cz=m.G0
h=cz-16
m.G0=h
cA=int32(*_u8(a,uint32(e)+72))
if cA&1!=0{l=0
goto p
}
d2= *_i64(a,uint32(e)+16)
if d2==0{l=9223372036854775807
goto p
}
Fn25425(m,h)
a=m.M
d3= *_i64(a,uint32(e)+56)
d4= *_i64(a,uint32(h))
if d3==d4{goto aa
}
ab:G=l0+1312
bE=Fn25427(m,h,G)
a=m.M
if bE<0{goto k
}
d5= *_i64(a,uint32(e)+48)
Z=d5+bE
aa= *_i64(a,uint32(e)+32)
if Z<aa{goto k
}
d6= *_i64(a,uint32(h)+8)
*_i64(a,uint32(G)+8)=d6
d7= *_i64(a,uint32(h))
*_i64(a,uint32(G))=d7
ab=base.I64_div_s(Z,aa)
*_i64(a,uint32(e)+48)=Z-ab*aa
bF=9223372036854775807
bG= *_i64(a,uint32(e)+16)
d8=base.I64_div_s(bF,ab)
if d8<bG{goto ac
}
ac=bG*ab
ad:bH= *_i64(a,uint32(e)+40)
ad=ac+bH
if base.B2i32(bH<0)^base.B2i32(ad<ac)!=0{goto ae
}
z=ad
af:ae= *_i64(a,uint32(e)+24)
if z<ae{goto ag
}
bI=ae
ah:if ae==0{goto ai
}
bJ=bI
aj: *_i64(a,uint32(e)+40)=bJ
k:d9= *_i64(a,uint32(e)+40)
l=d9
p:m.G0=h+16
f=l0+1152
cD=m.G0
i=cD-16
m.G0=i
cE=int32(*_u8(a,uint32(f)+72))
if cE&1!=0{q=0
goto q
}
ea= *_i64(a,uint32(f)+16)
if ea==0{q=9223372036854775807
goto q
}
Fn25425(m,i)
a=m.M
eb= *_i64(a,uint32(f)+56)
ec= *_i64(a,uint32(i))
if eb==ec{goto ak
}
al:H=l0+1208
bK=Fn25427(m,i,H)
a=m.M
if bK<0{goto l
}
ed= *_i64(a,uint32(f)+48)
af=ed+bK
ag= *_i64(a,uint32(f)+32)
if af<ag{goto l
}
ee= *_i64(a,uint32(i)+8)
*_i64(a,uint32(H)+8)=ee
ef= *_i64(a,uint32(i))
*_i64(a,uint32(H))=ef
ah=base.I64_div_s(af,ag)
*_i64(a,uint32(f)+48)=af-ah*ag
bL=9223372036854775807
bM= *_i64(a,uint32(f)+16)
eg=base.I64_div_s(bL,ah)
if eg<bM{goto am
}
ai=bM*ah
an:bN= *_i64(a,uint32(f)+40)
aj=ai+bN
if base.B2i32(bN<0)^base.B2i32(aj<ai)!=0{goto ao
}
A=aj
ap:ak= *_i64(a,uint32(f)+24)
if A<ak{goto aq
}
bO=ak
ar:if ak==0{goto as
}
bP=bO
at: *_i64(a,uint32(f)+40)=bP
l:eh= *_i64(a,uint32(f)+40)
q=eh
q:m.G0=i+16
bQ=0
if base.B2i32(bQ<q)&base.B2i32(bQ<l)==0{goto au
}
k=r
av:c3= *_i32(a,uint32(l0)+16)
c4= *_i32(a,uint32(c3)+216)
a4= *_i32(a,uint32(l1)+8)
if a4!=0{goto aw
}
ax:a7=0
ay:if a7!=0{goto az
}
aA:db= *_i32(a,uint32(l0)+16)
dc= *_i32(a,uint32(db)+220)
a8= *_i32(a,uint32(l1)+8)
if a8!=0{goto aB
}
aC:bb=0
aD:if bb==0{j=k
goto g
}
dh=Fn24329(m,l0,1)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{j=k
goto g
}
aE:dj=int32(*_u8(a,uint32(l0)+1075))
if dj&64==0{goto j
}
bc= *_i32(a,uint32(l0)+2064)
if bc!=0{goto aF
}
dm= *(*int32)(unsafe.Add(a,_consts[44]))
if dm<=0{goto j
}
aG:Fn24494(m,l0,8392564,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
j:bd= *_i32(a,uint32(l0)+20)
if bd==0{j=k
goto g
}
V= *_i32(a,uint32(l0)+4)
if V== -1{j=k
goto g
}
w=bd+48
x=int32(uint32(V)>>6)
do= *_i32(a,uint32(w)+4)
if uint32(do)<=uint32(x){goto r
}
dp= *_i32(a,uint32(w))
be=dp+x<<3
ei= *_i64(a,uint32(be))
*_i64(a,uint32(be))=ei|int64(1)<<(uint(base.I64_extend_i32_u(V))%64)
dq= *_i32(a,uint32(w)+8)
if uint32(dq)<=uint32(x){goto r
}
*_i32(a,uint32(w)+8)=x
r:j=k
g:W=j
Z:if W!=0{d=W
goto c
}
goto o
H:cj= *_i32(a,uint32(c)+36)
ck= *_i32(a,uint32(cj)+4)
aF= *_i32(a,uint32(ck)+40)
if aF!=0{goto aH
}
aG=0
cn=int32(*_u8(a,uint32(l0)+277))
if cn&2!=0{E=aG
goto s
}
co=int32(*_u8(a,uint32(l0+1256)+72))
if co&1!=0{E=aG
goto s
}
cp=int32(*_u8(a,uint32(l0)+199))
E=cp
s:if E&1==0{goto t
}
aH=int32(*_u8(a,uint32(c)+456))
if 1<uint32(aH){goto t
}
cq= *_i32(a,uint32(c+aH<<2)+216)
aI=Fn24996(m,l0,l1,cq,1,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if aI!=0{d=aI
goto c
}
t:cs=Fn24974(m,l0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{goto b
}
aJ=int32(*_u8(a,uint32(c)+457))
if 1<uint32(aJ){goto b
}
aK=2
cu= *_i32(a,uint32(c+aJ<<(uint(aK)%32))+216)
cv=Fn24996(m,l0,l1,cu,aK,0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
F=cv
aI:if F==0{goto b
}
d=F
goto c
G:ce= *_i32(a,uint32(c)+36)
cf= *_i32(a,uint32(ce)+4)
aA= *_i32(a,uint32(cf)+36)
if aA!=0{goto aJ
}
aC=int32(*_u8(a,uint32(c)+457))
if 1<uint32(aC){goto b
}
aD=2
ch= *_i32(a,uint32(c+aC<<(uint(aD)%32))+216)
aE=Fn24996(m,l0,l1,ch,aD,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if aE==0{goto b
}
d=aE
goto c
F:b9= *_i32(a,uint32(c)+36)
ca= *_i32(a,uint32(b9)+4)
av= *_i32(a,uint32(ca)+32)
if av!=0{goto aK
}
ax=int32(*_u8(a,uint32(c)+457))
if 1<uint32(ax){goto b
}
ay=2
cc= *_i32(a,uint32(c+ax<<(uint(ay)%32))+216)
az=Fn24996(m,l0,l1,cc,ay,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if az==0{goto b
}
d=az
goto c
E:b5= *_i32(a,uint32(c)+36)
b6= *_i32(a,uint32(b5)+4)
ar= *_i32(a,uint32(b6)+28)
if ar!=0{goto aL
}
at= *_i32(a,uint32(c)+216)
if at== -1{goto b
}
au=Fn24996(m,l0,l1,at,1,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if au==0{goto b
}
d=au
goto c
D:bV=Fn24960(m,l0+1256)
a=m.M
if bV!=0{goto i
}
bW=m.G0
s=bW-16
m.G0=s
D= *_i32(a,uint32(l0)+16)
if D==0{u= -1
goto u
}
t= *_i32(a,uint32(D)+192)
if t==0{goto v
}
bX=int32(*_u8(a,uint32(t)+17))
if bX&1!=0{goto v
}
bY= *_i32(a,uint32(t))
bZ= *_i32(a,uint32(bY)+52)
b0=m.T0[bZ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,t,l0,3,0,s+12)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(s)+12)
if b0!=0{goto aM
}
ap=b2
aN:u=ap
u:m.G0=s+16
if u== -1{goto o
}
aq=Fn24996(m,l0,l1,u,1,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if aq!=0{d=aq
goto c
}
goto b
v:b3= *_i32(a,uint32(D)+216)
u=b3
goto u
a:return
aM:ap= -1
goto aN
aL:as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if as==0{goto b
}
d=as
goto c
aK:aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aw==0{goto b
}
d=aw
goto c
aJ:aB=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if aB==0{goto b
}
d=aB
goto c
aH:cl=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
F=cl
goto aI
aa:cB= *_i32(a,uint32(e)+64)
cC= *_i32(a,uint32(h)+8)
if cB==cC{goto k
}
goto ab
ac:ac=bF
goto ad
ae:z=ad>>63^int64(-9223372036854775807-1)
goto af
ag:bI=z
goto ah
ai:bJ=z
goto aj
ak:cF= *_i32(a,uint32(f)+64)
cG= *_i32(a,uint32(i)+8)
if cF==cG{goto l
}
goto al
am:ai=bL
goto an
ao:A=aj>>63^int64(-9223372036854775807-1)
goto ap
aq:bO=A
goto ar
as:bP=A
goto at
au:cH= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(cH)+216)
if n== -1{goto m
}
if 0<l{goto w
}
aM= *_i32(a,uint32(l1)+8)
if aM!=0{goto aO
}
aP:aP=0
aQ:if aP==0{goto w
}
aQ=Fn24996(m,l0,l1,n,0,1)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if aQ!=0{j=aQ
goto g
}
w:if 0<q{goto m
}
aR= *_i32(a,uint32(l1)+8)
if aR!=0{goto aR
}
aS:aT=0
aT:if aT==0{goto m
}
aU=Fn24996(m,l0,l1,n,0,2)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if aU!=0{v=aU
goto x
}
m:cS= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(cS)+220)
if o== -1{goto n
}
if 0<l{goto y
}
aV= *_i32(a,uint32(l1)+8)
if aV!=0{goto aU
}
aV:aY=0
aW:if aY==0{goto y
}
aZ=Fn24996(m,l0,l1,o,0,1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if aZ!=0{j=aZ
goto g
}
y:if 0<q{goto n
}
a0= *_i32(a,uint32(l1)+8)
if a0!=0{goto aX
}
aY:a2=0
aZ:if a2==0{goto n
}
a3=Fn24996(m,l0,l1,o,0,2)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if a3!=0{v=a3
goto x
}
n:v=0
x:if l<=0{j=v
goto g
}
k=v
goto av
aO:cI= *_i32(a,uint32(l1))
I=cI
J=0
a0:cJ= *_i32(a,uint32(I))
if n==cJ{goto a1
}
a2:aO=J+1
if aM!=aO{I=I+4
J=aO
goto a0
}
goto aP
a1:aN=1
cK= *_i32(a,uint32(l1)+4)
cL=int32(*_u8(a,uint32(cK+J)))
if cL&aN!=0{aP=aN
goto aQ
}
goto a2
aR:cN= *_i32(a,uint32(l1))
K=cN
L=0
a3:cO= *_i32(a,uint32(K))
if cO!=n{goto a4
}
cP= *_i32(a,uint32(l1)+4)
cQ=int32(*_u8(a,uint32(cP+L)))
if cQ&2!=0{aT=1
goto aT
}
a4:aS=L+1
if aR!=aS{K=K+4
L=aS
goto a3
}
goto aS
aU:cT= *_i32(a,uint32(l1))
N=cT
O=0
a5:cU= *_i32(a,uint32(N))
if o==cU{goto a6
}
a7:aX=O+1
if aV!=aX{N=N+4
O=aX
goto a5
}
goto aV
a6:aW=1
cV= *_i32(a,uint32(l1)+4)
cW=int32(*_u8(a,uint32(cV+O)))
if cW&aW!=0{aY=aW
goto aW
}
goto a7
aX:cY= *_i32(a,uint32(l1))
P=cY
Q=0
a8:cZ= *_i32(a,uint32(P))
if cZ!=o{goto a9
}
c0= *_i32(a,uint32(l1)+4)
c1=int32(*_u8(a,uint32(c0+Q)))
if c1&2!=0{a2=1
goto aZ
}
a9:a1=Q+1
if a0!=a1{P=P+4
Q=a1
goto a8
}
goto aY
aw:c5= *_i32(a,uint32(l1))
R=c5
S=0
ba:c6= *_i32(a,uint32(R))
if c4==c6{goto bb
}
bc:a6=S+1
if a4!=a6{R=R+4
S=a6
goto ba
}
goto ax
bb:a5=1
c7= *_i32(a,uint32(l1)+4)
c8=int32(*_u8(a,uint32(c7+S)))
if c8&a5!=0{a7=a5
goto ay
}
goto bc
az:c9=Fn24329(m,l0,0)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9!=0{goto aE
}
goto aA
aB:dd= *_i32(a,uint32(l1))
T=dd
U=0
bd:de= *_i32(a,uint32(T))
if dc==de{goto be
}
bf:ba=U+1
if a8!=ba{T=T+4
U=ba
goto bd
}
goto aC
be:a9=1
df= *_i32(a,uint32(l1)+4)
dg=int32(*_u8(a,uint32(df+U)))
if dg&a9!=0{bb=a9
goto aD
}
goto bf
aF:dk= *_i32(a,uint32(bc)+4)
if dk<=0{goto j
}
dl= *(*int32)(unsafe.Add(a,_consts[44]))
if 0<dl{goto aG
}
goto j
I:dv= *_i32(a,uint32(g)+4)
if dv<=0{goto d
}
dw= *(*int32)(unsafe.Add(a,_consts[44]))
if 0<dw{goto J
}
goto d
K:bg=bf
bh=X
bg:bi=bh+1
bj=int32(*_u8(a,uint32(l0+1896+bg&255)))
if uint32(bj)<12{bg=bj
bh=bi
goto bg
}
p=bi
goto L
O:if g!=0{goto bh
}
bi:bo= *_i32(a,uint32(l1)+4)
bp=int32(*_u8(a,uint32(bo)))
bq= *_i32(a,uint32(l1))
dI= *_i32(a,uint32(bq))
dJ= *_i32(a,uint32(bq)+4)
br=int32(*_u8(a,uint32(bo)+1))
*_i32(a,uint32(b+72))=p
if br&2!=0{goto bj
}
bs=9844351
bk: *_i32(a,uint32(b+68))=bs
if br&1!=0{goto bl
}
bt=9844351
bm: *_i32(a,uint32(b- -64))=bt
*_i32(a,uint32(b)+60)=dJ
*_i32(a,uint32(b)+48)=dI
if bp&2!=0{goto bn
}
bu=9844351
bo: *_i32(a,uint32(b)+56)=bu
if bp&1!=0{goto bp
}
bv=9844351
bq: *_i32(a,uint32(b)+52)=bv
Fn24494(m,l0,8438849,b+48)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto f
N:if g!=0{goto br
}
bs:dD= *_i32(a,uint32(l1)+4)
bl=int32(*_u8(a,uint32(dD)))
dE= *_i32(a,uint32(l1))
dF= *_i32(a,uint32(dE))
*_i32(a,uint32(b)+44)=p
*_i32(a,uint32(b)+32)=dF
if bl&2!=0{goto bt
}
bm=9844351
bu: *_i32(a,uint32(b)+40)=bm
if bl&1!=0{goto bv
}
bn=9844351
bw: *_i32(a,uint32(b)+36)=bn
Fn24494(m,l0,8438815,b+32)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto f
M:if g!=0{goto bx
}
by:dz=Fn24960(m,l0+1152)
a=m.M
dA=Fn24960(m,l0+1256)
a=m.M
*_i32(a,uint32(b)+24)=dA
*_i32(a,uint32(b)+20)=dz
*_i32(a,uint32(b)+16)=p
Fn24494(m,l0,9513090,b+16)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
goto f
bx:dy= *_i32(a,uint32(g)+4)
if dy<=0{goto f
}
goto by
br:dC= *_i32(a,uint32(g)+4)
if dC<=0{goto f
}
goto bs
bt:bm=9181724
goto bu
bv:bn=9249839
goto bw
bh:dH= *_i32(a,uint32(g)+4)
if dH<=0{goto f
}
goto bi
bj:bs=9181724
goto bk
bl:bt=9249839
goto bm
bn:bu=9181724
goto bo
bp:bv=9249839
goto bq
P:dL= *_i32(a,uint32(g)+4)
if dL<=0{goto f
}
goto Q
R:dO= *_i32(a,uint32(bw)+4)
if dO<=0{goto d
}
dP= *(*int32)(unsafe.Add(a,_consts[45]))
if 0<dP{goto S
}
goto d
T:dT= *_i32(a,uint32(bx)+4)
if dT<=0{goto e
}
dU= *(*int32)(unsafe.Add(a,_consts[45]))
if 0<dU{goto U
}
goto e
W:dY= *_i32(a,uint32(bC)+4)
if dY<=0{goto h
}
dZ= *(*int32)(unsafe.Add(a,_consts[45]))
if 0<dZ{goto X
}
goto h
goto h
}
func Fn29224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,aK,l,b,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,n,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,o,p,q,r,s,t,u,v,w,bh,e int32
var g,bi,x,i,bj,y,bk,z,A,B,C,bl,D,E,F,G int32
var H,I,J,K,L,N,O,P,Q,R,bm,S,T,h,U,k int32
var j,bn,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,aC,aD,aE,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int32
var by,bz,bA,bB,bC,bD int32
var bE,d,aF,c,bF,bG,aG,bH,bI,aH,bJ,bK,aI,bL,bM,bN int64
var bO,bP,bQ,bR,bS,bT,aJ,bU,bV,bW,bX,bY,bZ,b0,b1,b2 int64
var b3,b4,b5,b6,b7,b8,b9 int64
f=0
aK=m.G0
l= -64
b=aK+l
m.G0=b
aL= *_i32(a,uint32(l0)+60)
aM= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=aL+aM
aN= *_i32(a,uint32(l0)+56)
aO= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=aN+aO
aP= *_i32(a,uint32(l0)+52)
aQ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=aP+aQ
aR= *_i32(a,uint32(l0)+48)
aS= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=aR+aS
aT= *_i32(a,uint32(l0)+44)
aU= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+16)=aT+aU
aV= *_i32(a,uint32(l0)+40)
aW= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=aV+aW
aX= *_i32(a,uint32(l0)+36)
aY= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+24)=aX+aY
aZ= *_i32(a,uint32(l0)+32)
a0= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=aZ+a0
a1= *_i32(a,uint32(l0)+28)
a2= *_i32(a,uint32(l0)+32)
n=a1-a2
*_i32(a,uint32(l1)+32)=n
a3= *_i32(a,uint32(l0)+24)
a4= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+36)=a3-a4
a5= *_i32(a,uint32(l0)+20)
a6= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+40)=a5-a6
a7= *_i32(a,uint32(l0)+16)
a8= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+44)=a7-a8
a9= *_i32(a,uint32(l0)+12)
ba= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+48)=a9-ba
bb= *_i32(a,uint32(l0)+8)
bc= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+52)=bb-bc
bd= *_i32(a,uint32(l0)+4)
be= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+56)=bd-be
bf= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+60)=bf-bg
*_i32(a,uint32(b)+32)=n
o= *_i32(a,uint32(l1)+28)
p= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=o+p
q= *_i32(a,uint32(l1)+24)
r= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=q+r
s= *_i32(a,uint32(l1)+20)
t= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=s+t
*_i32(a,uint32(b)+28)=p-o
*_i32(a,uint32(b)+24)=r-q
*_i32(a,uint32(b)+20)=t-s
u= *_i32(a,uint32(l1)+12)
v= *_i32(a,uint32(l1)+16)
w=u-v
*_i32(a,uint32(b)+16)=w
*_i32(a,uint32(b)+12)=v+u
bh= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+36)=bh
bE= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(b)+56)=bE
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
e=l2<<8+25277216
g= *_i32(a,uint32(e-2432))
bi= *_i32(a,uint32(l1)+52)
aF=d+base.I64_extend_i32_s(g*bi)
x= *_i32(a,uint32(l1)+40)
i=f-g
c=base.I64_extend_i32_u(l2)
bF=(aF+base.I64_extend_i32_s(x*i))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(bF)
bG=(aF+base.I64_extend_i32_s(g*x))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(bG)
bj= *_i32(a,uint32(l1)+48)
aG=d+base.I64_extend_i32_s(g*bj)
y= *_i32(a,uint32(l1)+44)
bH=(aG+base.I64_extend_i32_s(g*y))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(bH)
bI=(aG+base.I64_extend_i32_s(y*i))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(bI)
*_i32(a,uint32(l1)+16)=w
bk= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=bk
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=z+A
*_i32(a,uint32(l1)+12)=A-z
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=B-C
*_i32(a,uint32(l1)+4)=B+C
bl= *_i32(a,uint32(b)+24)
aH=d+base.I64_extend_i32_s(g*bl)
D= *_i32(a,uint32(b)+20)
bJ=(aH+base.I64_extend_i32_s(g*D))>>(uint(c)%64)
*_u32(a,uint32(l1)+24)=uint32(bJ)
bK=(aH+base.I64_extend_i32_s(D*i))>>(uint(c)%64)
*_u32(a,uint32(l1)+20)=uint32(bK)
E= *_i32(a,uint32(b)+44)
F= *_i32(a,uint32(b)+32)
G=E+F
*_i32(a,uint32(l1)+32)=G
*_i32(a,uint32(l1)+44)=F-E
H= *_i32(a,uint32(b)+36)
I= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+40)=H-I
*_i32(a,uint32(l1)+36)=H+I
J= *_i32(a,uint32(b)+60)
K= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+48)=J-K
*_i32(a,uint32(l1)+60)=J+K
L= *_i32(a,uint32(b)+56)
N= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1)+56)=L+N
*_i32(a,uint32(l1)+52)=L-N
*_i32(a,uint32(b)+32)=G
O= *_i32(a,uint32(l1)+16)
P= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+20)=O-P
*_i32(a,uint32(b)+16)=O+P
Q= *_i32(a,uint32(l1)+28)
R= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+28)=Q+R
*_i32(a,uint32(b)+24)=Q-R
bm= *_i32(a,uint32(l1))
aI=d+base.I64_extend_i32_s(g*bm)
S= *_i32(a,uint32(l1)+4)
bL=(aI+base.I64_extend_i32_s(S*i))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(bL)
bM=(aI+base.I64_extend_i32_s(g*S))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(bM)
T= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(e-2368))
U= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(e-2496))
j=f-k
bN=(base.I64_extend_i32_s(T*h)+(d+base.I64_extend_i32_s(U*j)))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(bN)
bO=(base.I64_extend_i32_s(k*T)+(d+base.I64_extend_i32_s(h*U)))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(bO)
bP= *_i64(a,uint32(l1)+44)
*_i64(a,uint32(b)+44)=bP
bn= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b)+60)=bn
V= *_i32(a,uint32(l1)+56)
W= *_i32(a,uint32(l1)+36)
bQ=(base.I64_extend_i32_s(h*V)+(d+base.I64_extend_i32_s(W*j)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(bQ)
X= *_i32(a,uint32(l1)+52)
Y= *_i32(a,uint32(l1)+40)
bR=(base.I64_extend_i32_s(h*X)+(d+base.I64_extend_i32_s(Y*j)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(bR)
bS=(base.I64_extend_i32_s(k*V)+(d+base.I64_extend_i32_s(h*W)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(bS)
bT=(base.I64_extend_i32_s(j*X)+(d+base.I64_extend_i32_s(f-h*Y)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(bT)
aJ= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=aJ
bU= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1)+8)=bU
Z= *_i32(a,uint32(b)+32)
aa= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+36)=Z-aa
*_i32(a,uint32(l1)+32)=Z+aa
ab= *_i32(a,uint32(b)+28)
ac= *_i32(a,uint32(e-2528))
ad= *_i32(a,uint32(b)+16)
ae= *_i32(a,uint32(e-2336))
bV=(base.I64_extend_i32_s(ab*ac)+(d+base.I64_extend_i32_s(ad*ae)))>>(uint(c)%64)
*_u32(a,uint32(l1)+16)=uint32(bV)
af= *_i32(a,uint32(b)+24)
ag= *_i32(a,uint32(e-2400))
ah= *_i32(a,uint32(b)+20)
ai= *_i32(a,uint32(e-2464))
bW=(base.I64_extend_i32_s(af*ag)+(d+base.I64_extend_i32_s(ah*ai)))>>(uint(c)%64)
*_u32(a,uint32(l1)+20)=uint32(bW)
bX=(base.I64_extend_i32_s(ae*ab)+(d+base.I64_extend_i32_s(f-ad*ac)))>>(uint(c)%64)
*_u32(a,uint32(l1)+28)=uint32(bX)
bY=(base.I64_extend_i32_s(ai*af)+(d+base.I64_extend_i32_s(f-ah*ag)))>>(uint(c)%64)
*_u32(a,uint32(l1)+24)=uint32(bY)
aj= *_i32(a,uint32(b)+44)
ak= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+44)=aj+ak
*_i32(a,uint32(l1)+40)=aj-ak
al= *_i32(a,uint32(b)+48)
am= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1)+52)=al-am
*_i32(a,uint32(l1)+48)=al+am
an= *_i32(a,uint32(b)+60)
ao= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l1)+60)=an+ao
*_i32(a,uint32(l1)+56)=an-ao
*_i64(a,uint32(b))=aJ
bZ= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=bZ
b0= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=b0
b1= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=b1
ap= *_i32(a,uint32(l1)+60)
aq= *_i32(a,uint32(e-2544))
ar= *_i32(a,uint32(l1)+32)
as= *_i32(a,uint32(e-2320))
b2=(base.I64_extend_i32_s(ap*aq)+(d+base.I64_extend_i32_s(ar*as)))>>(uint(c)%64)
*_u32(a,uint32(b)+32)=uint32(b2)
at= *_i32(a,uint32(l1)+56)
au= *_i32(a,uint32(e-2416))
av= *_i32(a,uint32(l1)+36)
aw= *_i32(a,uint32(e-2448))
b3=(base.I64_extend_i32_s(at*au)+(d+base.I64_extend_i32_s(av*aw)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(b3)
ax= *_i32(a,uint32(l1)+52)
ay= *_i32(a,uint32(e-2480))
az= *_i32(a,uint32(l1)+40)
aA= *_i32(a,uint32(e-2384))
b4=(base.I64_extend_i32_s(ax*ay)+(d+base.I64_extend_i32_s(az*aA)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(b4)
b5=(base.I64_extend_i32_s(ax*aA)+(d+base.I64_extend_i32_s(f-ay*az)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(b5)
b6=(base.I64_extend_i32_s(aw*at)+(d+base.I64_extend_i32_s(f-av*au)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(b6)
b7=(base.I64_extend_i32_s(as*ap)+(d+base.I64_extend_i32_s(f-ar*aq)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(b7)
aB= *_i32(a,uint32(l1)+44)
aC= *_i32(a,uint32(e-2512))
aD= *_i32(a,uint32(l1)+48)
aE= *_i32(a,uint32(e-2352))
b8=(d+base.I64_extend_i32_s(aB*aC)+base.I64_extend_i32_s(aD*aE))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(b8)
b9=(base.I64_extend_i32_s(aC*aD)+(d+base.I64_extend_i32_s(f-aB*aE)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(b9)
bo= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=bo
bp= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+4)=bp
bq= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=bq
br= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+12)=br
bs= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+16)=bs
bt= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+20)=bt
bu= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+24)=bu
bv= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l1)+28)=bv
bw= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+32)=bw
bx= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+36)=bx
by= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+40)=by
bz= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1)+44)=bz
bA= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+48)=bA
bB= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l1)+52)=bB
bC= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+56)=bC
bD= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+60)=bD
m.G0=b-l
return
}
func Fn29971(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var E,cJ,F,s,cK,cL,G,h,cM,cN,i,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,j int32
var ac,ad,cO,ae,t,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,d,ay,k,e,l,n,o,p int32
var b,u,az,cP,aA,v,cQ,cR,aB,f,cS,cT,g,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,cU,w,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,c,x,bk,cV,bl int32
var y,bm,bn,bo,bp,bq,br,bs,cW,bt,z,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,A,B,b2 int32
var q,b3,cX,b4,C,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ci,cj,ck,cl,cm,cn,r,co,cY,cp,D,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI int32
E=255
*_u8(a,uint32(l6)+3)=uint8(E)
cJ=int32(*_u8(a,uint32(l0)))
F=8
s=int32(uint32(cJ*19077)>>(uint(F)%32))
cK=int32(*_u8(a,uint32(l4)))
cL=int32(*_u8(a,uint32(l5)))
G=16
h=cK|cL<<(uint(G)%32)
cM=int32(*_u8(a,uint32(l2)))
cN=int32(*_u8(a,uint32(l3)))
i=cM|cN<<(uint(G)%32)
H=h+i*3+131074
I=int32(uint32(H)>>18)
J=s+int32(uint32(I*26149)>>(uint(F)%32))
K=14234
L=J-K
if uint32(K)<=uint32(J){N=E
}else{N=0
}
if uint32(L)<16384{O=int32(uint32(L)>>6)
}else{O=N
}
*_u8(a,uint32(l6)+2)=uint8(O)
P=255
Q=int32(uint32(H)>>2)&P
R=int32(uint32(Q*33050)>>8)+s
S=17685
T=R-S
if uint32(S)<=uint32(R){U=P
}else{U=0
}
if uint32(T)<16384{V=int32(uint32(T)>>6)
}else{V=U
}
*_u8(a,uint32(l6))=uint8(V)
W=8
X=s-(int32(uint32(I*13320)>>(uint(W)%32))+int32(uint32(Q*6419)>>(uint(W)%32)))
Y=X+8708
if-8708<=X{Z=255
}else{Z=0
}
if uint32(Y)<16384{aa=int32(uint32(Y)>>6)
}else{aa=Z
}
*_u8(a,uint32(l6)+1)=uint8(aa)
ab=1
j=l8-ab
ac=j>>(uint(ab)%32)
if l1!=0{ad=255
*_u8(a,uint32(l7)+3)=uint8(ad)
cO=int32(*_u8(a,uint32(l1)))
ae=8
t=int32(uint32(cO*19077)>>(uint(ae)%32))
af=i+h*3+131074
ag=int32(uint32(af)>>18)
ah=t+int32(uint32(ag*26149)>>(uint(ae)%32))
ai=14234
aj=ah-ai
if uint32(ai)<=uint32(ah){ak=ad
}else{ak=0
}
if uint32(aj)<16384{al=int32(uint32(aj)>>6)
}else{al=ak
}
*_u8(a,uint32(l7)+2)=uint8(al)
am=255
an=int32(uint32(af)>>2)&am
ao=t+int32(uint32(an*33050)>>8)
ap=17685
aq=ao-ap
if uint32(ap)<=uint32(ao){ar=am
}else{ar=0
}
if uint32(aq)<16384{as=int32(uint32(aq)>>6)
}else{as=ar
}
*_u8(a,uint32(l7))=uint8(as)
at=8
au=t-(int32(uint32(an*6419)>>(uint(at)%32))+int32(uint32(ag*13320)>>(uint(at)%32)))
av=au+8708
if-8708<=au{aw=255
}else{aw=0
}
if uint32(av)<16384{ax=int32(uint32(av)>>6)
}else{ax=aw
}
*_u8(a,uint32(l7)+1)=uint8(ax)
}else{}
if ac<=0{A=h
B=i
}else{d=1
ay=0
k=ay
e=ay
l=i
n=l0+d
o=h
p=l1+d
for{b=k+l6
u=255
*_u8(a,uint32(b+7))=uint8(u)
*_u8(a,uint32(b+11))=uint8(u)
az=6
cP=int32(*_u8(a,uint32(n)))
aA=8
v=int32(uint32(cP*19077)>>(uint(aA)%32))
cQ=int32(*_u8(a,uint32(e+(l4+d))))
cR=int32(*_u8(a,uint32(e+(l5+d))))
aB=16
f=cQ|cR<<(uint(aB)%32)
cS=int32(*_u8(a,uint32(e+(l2+d))))
cT=int32(*_u8(a,uint32(e+(l3+d))))
g=cS|cT<<(uint(aB)%32)
aC=f+(g+(l+o))+524296
aD=int32(uint32(aC+(g+o)<<1)>>3)
aE=aD+l
aF=int32(uint32(aE)>>17)
aG=v+int32(uint32(aF*26149)>>(uint(aA)%32))
aH=14234
aI=aG-aH
if uint32(aH)<=uint32(aG){aJ=u
}else{aJ=0
}
if uint32(aI)<16384{aK=int32(uint32(aI)>>(uint(az)%32))
}else{aK=aJ
}
*_u8(a,uint32(b+az))=uint8(aK)
aL=1
aM=int32(uint32(aC+(f+l)<<(uint(aL)%32))>>3)
aN=aM+g
aO=int32(uint32(aN)>>17)
aP=8
cU=int32(*_u8(a,uint32(n+aL)))
w=int32(uint32(cU*19077)>>(uint(aP)%32))
aQ=int32(uint32(aO*26149)>>(uint(aP)%32))+w
aR=14234
aS=aQ-aR
if uint32(aR)<=uint32(aQ){aT=255
}else{aT=0
}
if uint32(aS)<16384{aU=int32(uint32(aS)>>6)
}else{aU=aT
}
*_u8(a,uint32(b+10))=uint8(aU)
aV=255
aW=int32(uint32(aE)>>1)&aV
aX=int32(uint32(aW*33050)>>8)+v
aY=17685
aZ=aX-aY
if uint32(aY)<=uint32(aX){a0=aV
}else{a0=0
}
if uint32(aZ)<16384{a1=int32(uint32(aZ)>>6)
}else{a1=a0
}
*_u8(a,uint32(b+4))=uint8(a1)
a2=8
a3=255
a4=int32(uint32(aN)>>1)&a3
a5=int32(uint32(a4*33050)>>(uint(a2)%32))+w
a6=17685
a7=a5-a6
if uint32(a6)<=uint32(a5){a8=a3
}else{a8=0
}
if uint32(a7)<16384{a9=int32(uint32(a7)>>6)
}else{a9=a8
}
*_u8(a,uint32(b+a2))=uint8(a9)
ba=8
bb=v-(int32(uint32(aF*13320)>>(uint(ba)%32))+int32(uint32(aW*6419)>>(uint(ba)%32)))
bc=bb+8708
if-8708<=bb{bd=255
}else{bd=0
}
if uint32(bc)<16384{be=int32(uint32(bc)>>6)
}else{be=bd
}
*_u8(a,uint32(b+5))=uint8(be)
bf=8
bg=w-(int32(uint32(aO*13320)>>(uint(bf)%32))+int32(uint32(a4*6419)>>(uint(bf)%32)))
bh=bg+8708
if-8708<=bg{bi=255
}else{bi=0
}
if uint32(bh)<16384{bj=int32(uint32(bh)>>6)
}else{bj=bi
}
*_u8(a,uint32(b+9))=uint8(bj)
if l1!=0{c=k+l7
x=255
*_u8(a,uint32(c+7))=uint8(x)
*_u8(a,uint32(c+11))=uint8(x)
bk=6
cV=int32(*_u8(a,uint32(p)))
bl=8
y=int32(uint32(cV*19077)>>(uint(bl)%32))
bm=o+aM
bn=int32(uint32(bm)>>17)
bo=y+int32(uint32(bn*26149)>>(uint(bl)%32))
bp=14234
bq=bo-bp
if uint32(bp)<=uint32(bo){br=x
}else{br=0
}
if uint32(bq)<16384{bs=int32(uint32(bq)>>(uint(bk)%32))
}else{bs=br
}
*_u8(a,uint32(c+bk))=uint8(bs)
cW=int32(*_u8(a,uint32(p+1)))
bt=8
z=int32(uint32(cW*19077)>>(uint(bt)%32))
bu=f+aD
bv=int32(uint32(bu)>>17)
bw=z+int32(uint32(bv*26149)>>(uint(bt)%32))
bx=14234
by=bw-bx
if uint32(bx)<=uint32(bw){bz=255
}else{bz=0
}
if uint32(by)<16384{bA=int32(uint32(by)>>6)
}else{bA=bz
}
*_u8(a,uint32(c+10))=uint8(bA)
bB=255
bC=int32(uint32(bm)>>1)&bB
bD=y+int32(uint32(bC*33050)>>8)
bE=17685
bF=bD-bE
if uint32(bE)<=uint32(bD){bG=bB
}else{bG=0
}
if uint32(bF)<16384{bH=int32(uint32(bF)>>6)
}else{bH=bG
}
*_u8(a,uint32(c+4))=uint8(bH)
bI=8
bJ=255
bK=int32(uint32(bu)>>1)&bJ
bL=z+int32(uint32(bK*33050)>>(uint(bI)%32))
bM=17685
bN=bL-bM
if uint32(bM)<=uint32(bL){bO=bJ
}else{bO=0
}
if uint32(bN)<16384{bP=int32(uint32(bN)>>6)
}else{bP=bO
}
*_u8(a,uint32(c+bI))=uint8(bP)
bQ=8
bR=y-(int32(uint32(bC*6419)>>(uint(bQ)%32))+int32(uint32(bn*13320)>>(uint(bQ)%32)))
bS=bR+8708
if-8708<=bR{bT=255
}else{bT=0
}
if uint32(bS)<16384{bU=int32(uint32(bS)>>6)
}else{bU=bT
}
*_u8(a,uint32(c+5))=uint8(bU)
bV=8
bW=z-(int32(uint32(bK*6419)>>(uint(bV)%32))+int32(uint32(bv*13320)>>(uint(bV)%32)))
bX=bW+8708
if-8708<=bW{bY=255
}else{bY=0
}
if uint32(bX)<16384{bZ=int32(uint32(bX)>>6)
}else{bZ=bY
}
*_u8(a,uint32(c+9))=uint8(bZ)
}else{}
b0=2
b1=e+1
if ac!=b1{k=k+8
e=b1
l=g
n=n+b0
o=f
p=p+b0
continue
}
break
break
}
A=f
B=g
}
if l8&1!=0{}else{b2=j<<2
q=l6+b2
b3=255
*_u8(a,uint32(q)+3)=uint8(b3)
cX=int32(*_u8(a,uint32(l0+j)))
b4=8
C=int32(uint32(cX*19077)>>(uint(b4)%32))
b5=A+B*3+131074
b6=int32(uint32(b5)>>18)
b7=C+int32(uint32(b6*26149)>>(uint(b4)%32))
b8=14234
b9=b7-b8
if uint32(b8)<=uint32(b7){ca=b3
}else{ca=0
}
if uint32(b9)<16384{cb=int32(uint32(b9)>>6)
}else{cb=ca
}
*_u8(a,uint32(q)+2)=uint8(cb)
cc=255
cd=int32(uint32(b5)>>2)&cc
ce=C+int32(uint32(cd*33050)>>8)
cf=17685
cg=ce-cf
if uint32(cf)<=uint32(ce){ch=cc
}else{ch=0
}
if uint32(cg)<16384{ci=int32(uint32(cg)>>6)
}else{ci=ch
}
*_u8(a,uint32(q))=uint8(ci)
cj=8
ck=C-(int32(uint32(cd*6419)>>(uint(cj)%32))+int32(uint32(b6*13320)>>(uint(cj)%32)))
cl=ck+8708
if-8708<=ck{cm=255
}else{cm=0
}
if uint32(cl)<16384{cn=int32(uint32(cl)>>6)
}else{cn=cm
}
*_u8(a,uint32(q)+1)=uint8(cn)
if l1==0{}else{r=l7+b2
co=255
*_u8(a,uint32(r)+3)=uint8(co)
cY=int32(*_u8(a,uint32(l1+j)))
cp=8
D=int32(uint32(cY*19077)>>(uint(cp)%32))
cq=B+A*3+131074
cr=int32(uint32(cq)>>18)
cs=D+int32(uint32(cr*26149)>>(uint(cp)%32))
ct=14234
cu=cs-ct
if uint32(ct)<=uint32(cs){cv=co
}else{cv=0
}
if uint32(cu)<16384{cw=int32(uint32(cu)>>6)
}else{cw=cv
}
*_u8(a,uint32(r)+2)=uint8(cw)
cx=255
cy=int32(uint32(cq)>>2)&cx
cz=D+int32(uint32(cy*33050)>>8)
cA=17685
cB=cz-cA
if uint32(cA)<=uint32(cz){cC=cx
}else{cC=0
}
if uint32(cB)<16384{cD=int32(uint32(cB)>>6)
}else{cD=cC
}
*_u8(a,uint32(r))=uint8(cD)
cE=8
cF=D-(int32(uint32(cy*6419)>>(uint(cE)%32))+int32(uint32(cr*13320)>>(uint(cE)%32)))
cG=cF+8708
if-8708<=cF{cH=255
}else{cH=0
}
if uint32(cG)<16384{cI=int32(uint32(cG)>>6)
}else{cI=cH
}
*_u8(a,uint32(r)+1)=uint8(cI)
}
}
return
}
func Fn29972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var G,cH,H,s,cI,cJ,I,h,cK,cL,i,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,j int32
var ae,af,cM,ag,t,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,d,aA,k,e,l,n,o,p int32
var b,u,cN,aB,v,cO,cP,aC,f,cQ,cR,g,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,w,aM,aN,aO,aP,cS,x,aQ,aR,aS,aT int32
var aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj,c,y,cT,bk,z,bl int32
var bm,bn,bo,bp,bq,br,A,cU,B,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,C,D,b0,q,b1 int32
var cV,b2,E,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ci,cj,ck,cl,r,cm,cW,cn,F,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG int32
G=255
*_u8(a,uint32(l6)+3)=uint8(G)
cH=int32(*_u8(a,uint32(l0)))
H=8
s=int32(uint32(cH*19077)>>(uint(H)%32))
cI=int32(*_u8(a,uint32(l4)))
cJ=int32(*_u8(a,uint32(l5)))
I=16
h=cI|cJ<<(uint(I)%32)
cK=int32(*_u8(a,uint32(l2)))
cL=int32(*_u8(a,uint32(l3)))
i=cK|cL<<(uint(I)%32)
J=h+i*3+131074
K=int32(uint32(J)>>18)
L=s+int32(uint32(K*26149)>>(uint(H)%32))
N=14234
O=L-N
if uint32(N)<=uint32(L){P=G
}else{P=0
}
if uint32(O)<16384{Q=int32(uint32(O)>>6)
}else{Q=P
}
*_u8(a,uint32(l6))=uint8(Q)
R=255
S=int32(uint32(J)>>2)&R
T=int32(uint32(S*33050)>>8)+s
U=17685
V=T-U
if uint32(U)<=uint32(T){W=R
}else{W=0
}
if uint32(V)<16384{X=int32(uint32(V)>>6)
}else{X=W
}
*_u8(a,uint32(l6)+2)=uint8(X)
Y=8
Z=s-(int32(uint32(K*13320)>>(uint(Y)%32))+int32(uint32(S*6419)>>(uint(Y)%32)))
aa=Z+8708
if-8708<=Z{ab=255
}else{ab=0
}
if uint32(aa)<16384{ac=int32(uint32(aa)>>6)
}else{ac=ab
}
*_u8(a,uint32(l6)+1)=uint8(ac)
ad=1
j=l8-ad
ae=j>>(uint(ad)%32)
if l1!=0{af=255
*_u8(a,uint32(l7)+3)=uint8(af)
cM=int32(*_u8(a,uint32(l1)))
ag=8
t=int32(uint32(cM*19077)>>(uint(ag)%32))
ah=i+h*3+131074
ai=int32(uint32(ah)>>18)
aj=t+int32(uint32(ai*26149)>>(uint(ag)%32))
ak=14234
al=aj-ak
if uint32(ak)<=uint32(aj){am=af
}else{am=0
}
if uint32(al)<16384{an=int32(uint32(al)>>6)
}else{an=am
}
*_u8(a,uint32(l7))=uint8(an)
ao=255
ap=int32(uint32(ah)>>2)&ao
aq=t+int32(uint32(ap*33050)>>8)
ar=17685
as=aq-ar
if uint32(ar)<=uint32(aq){at=ao
}else{at=0
}
if uint32(as)<16384{au=int32(uint32(as)>>6)
}else{au=at
}
*_u8(a,uint32(l7)+2)=uint8(au)
av=8
aw=t-(int32(uint32(ap*6419)>>(uint(av)%32))+int32(uint32(ai*13320)>>(uint(av)%32)))
ax=aw+8708
if-8708<=aw{ay=255
}else{ay=0
}
if uint32(ax)<16384{az=int32(uint32(ax)>>6)
}else{az=ay
}
*_u8(a,uint32(l7)+1)=uint8(az)
}else{}
if ae<=0{C=h
D=i
}else{d=1
aA=0
k=aA
e=aA
l=i
n=l0+d
o=h
p=l1+d
for{b=k+l6
u=255
*_u8(a,uint32(b+7))=uint8(u)
*_u8(a,uint32(b+11))=uint8(u)
cN=int32(*_u8(a,uint32(n)))
aB=8
v=int32(uint32(cN*19077)>>(uint(aB)%32))
cO=int32(*_u8(a,uint32(e+(l4+d))))
cP=int32(*_u8(a,uint32(e+(l5+d))))
aC=16
f=cO|cP<<(uint(aC)%32)
cQ=int32(*_u8(a,uint32(e+(l2+d))))
cR=int32(*_u8(a,uint32(e+(l3+d))))
g=cQ|cR<<(uint(aC)%32)
aD=f+(g+(l+o))+524296
aE=int32(uint32(aD+(g+o)<<1)>>3)
aF=aE+l
aG=int32(uint32(aF)>>17)
aH=v+int32(uint32(aG*26149)>>(uint(aB)%32))
aI=14234
aJ=aH-aI
if uint32(aI)<=uint32(aH){aK=u
}else{aK=0
}
if uint32(aJ)<16384{aL=int32(uint32(aJ)>>6)
}else{aL=aK
}
*_u8(a,uint32(b+4))=uint8(aL)
w=8
aM=1
aN=int32(uint32(aD+(f+l)<<(uint(aM)%32))>>3)
aO=aN+g
aP=int32(uint32(aO)>>17)
cS=int32(*_u8(a,uint32(n+aM)))
x=int32(uint32(cS*19077)>>(uint(w)%32))
aQ=int32(uint32(aP*26149)>>(uint(w)%32))+x
aR=14234
aS=aQ-aR
if uint32(aR)<=uint32(aQ){aT=255
}else{aT=0
}
if uint32(aS)<16384{aU=int32(uint32(aS)>>6)
}else{aU=aT
}
*_u8(a,uint32(b+w))=uint8(aU)
aV=6
aW=255
aX=int32(uint32(aF)>>1)&aW
aY=int32(uint32(aX*33050)>>8)+v
aZ=17685
a0=aY-aZ
if uint32(aZ)<=uint32(aY){a1=aW
}else{a1=0
}
if uint32(a0)<16384{a2=int32(uint32(a0)>>(uint(aV)%32))
}else{a2=a1
}
*_u8(a,uint32(b+aV))=uint8(a2)
a3=255
a4=int32(uint32(aO)>>1)&a3
a5=int32(uint32(a4*33050)>>8)+x
a6=17685
a7=a5-a6
if uint32(a6)<=uint32(a5){a8=a3
}else{a8=0
}
if uint32(a7)<16384{a9=int32(uint32(a7)>>6)
}else{a9=a8
}
*_u8(a,uint32(b+10))=uint8(a9)
ba=8
bb=v-(int32(uint32(aG*13320)>>(uint(ba)%32))+int32(uint32(aX*6419)>>(uint(ba)%32)))
bc=bb+8708
if-8708<=bb{bd=255
}else{bd=0
}
if uint32(bc)<16384{be=int32(uint32(bc)>>6)
}else{be=bd
}
*_u8(a,uint32(b+5))=uint8(be)
bf=8
bg=x-(int32(uint32(aP*13320)>>(uint(bf)%32))+int32(uint32(a4*6419)>>(uint(bf)%32)))
bh=bg+8708
if-8708<=bg{bi=255
}else{bi=0
}
if uint32(bh)<16384{bj=int32(uint32(bh)>>6)
}else{bj=bi
}
*_u8(a,uint32(b+9))=uint8(bj)
if l1!=0{c=k+l7
y=255
*_u8(a,uint32(c+7))=uint8(y)
*_u8(a,uint32(c+11))=uint8(y)
cT=int32(*_u8(a,uint32(p)))
bk=8
z=int32(uint32(cT*19077)>>(uint(bk)%32))
bl=o+aN
bm=int32(uint32(bl)>>17)
bn=z+int32(uint32(bm*26149)>>(uint(bk)%32))
bo=14234
bp=bn-bo
if uint32(bo)<=uint32(bn){bq=y
}else{bq=0
}
if uint32(bp)<16384{br=int32(uint32(bp)>>6)
}else{br=bq
}
*_u8(a,uint32(c+4))=uint8(br)
A=8
cU=int32(*_u8(a,uint32(p+1)))
B=int32(uint32(cU*19077)>>(uint(A)%32))
bs=f+aE
bt=int32(uint32(bs)>>17)
bu=B+int32(uint32(bt*26149)>>(uint(A)%32))
bv=14234
bw=bu-bv
if uint32(bv)<=uint32(bu){bx=255
}else{bx=0
}
if uint32(bw)<16384{by=int32(uint32(bw)>>6)
}else{by=bx
}
*_u8(a,uint32(c+A))=uint8(by)
bz=6
bA=255
bB=int32(uint32(bl)>>1)&bA
bC=z+int32(uint32(bB*33050)>>8)
bD=17685
bE=bC-bD
if uint32(bD)<=uint32(bC){bF=bA
}else{bF=0
}
if uint32(bE)<16384{bG=int32(uint32(bE)>>(uint(bz)%32))
}else{bG=bF
}
*_u8(a,uint32(c+bz))=uint8(bG)
bH=255
bI=int32(uint32(bs)>>1)&bH
bJ=B+int32(uint32(bI*33050)>>8)
bK=17685
bL=bJ-bK
if uint32(bK)<=uint32(bJ){bM=bH
}else{bM=0
}
if uint32(bL)<16384{bN=int32(uint32(bL)>>6)
}else{bN=bM
}
*_u8(a,uint32(c+10))=uint8(bN)
bO=8
bP=z-(int32(uint32(bB*6419)>>(uint(bO)%32))+int32(uint32(bm*13320)>>(uint(bO)%32)))
bQ=bP+8708
if-8708<=bP{bR=255
}else{bR=0
}
if uint32(bQ)<16384{bS=int32(uint32(bQ)>>6)
}else{bS=bR
}
*_u8(a,uint32(c+5))=uint8(bS)
bT=8
bU=B-(int32(uint32(bI*6419)>>(uint(bT)%32))+int32(uint32(bt*13320)>>(uint(bT)%32)))
bV=bU+8708
if-8708<=bU{bW=255
}else{bW=0
}
if uint32(bV)<16384{bX=int32(uint32(bV)>>6)
}else{bX=bW
}
*_u8(a,uint32(c+9))=uint8(bX)
}else{}
bY=2
bZ=e+1
if ae!=bZ{k=k+8
e=bZ
l=g
n=n+bY
o=f
p=p+bY
continue
}
break
break
}
C=f
D=g
}
if l8&1!=0{}else{b0=j<<2
q=l6+b0
b1=255
*_u8(a,uint32(q)+3)=uint8(b1)
cV=int32(*_u8(a,uint32(l0+j)))
b2=8
E=int32(uint32(cV*19077)>>(uint(b2)%32))
b3=C+D*3+131074
b4=int32(uint32(b3)>>18)
b5=E+int32(uint32(b4*26149)>>(uint(b2)%32))
b6=14234
b7=b5-b6
if uint32(b6)<=uint32(b5){b8=b1
}else{b8=0
}
if uint32(b7)<16384{b9=int32(uint32(b7)>>6)
}else{b9=b8
}
*_u8(a,uint32(q))=uint8(b9)
ca=255
cb=int32(uint32(b3)>>2)&ca
cc=E+int32(uint32(cb*33050)>>8)
cd=17685
ce=cc-cd
if uint32(cd)<=uint32(cc){cf=ca
}else{cf=0
}
if uint32(ce)<16384{cg=int32(uint32(ce)>>6)
}else{cg=cf
}
*_u8(a,uint32(q)+2)=uint8(cg)
ch=8
ci=E-(int32(uint32(cb*6419)>>(uint(ch)%32))+int32(uint32(b4*13320)>>(uint(ch)%32)))
cj=ci+8708
if-8708<=ci{ck=255
}else{ck=0
}
if uint32(cj)<16384{cl=int32(uint32(cj)>>6)
}else{cl=ck
}
*_u8(a,uint32(q)+1)=uint8(cl)
if l1==0{}else{r=l7+b0
cm=255
*_u8(a,uint32(r)+3)=uint8(cm)
cW=int32(*_u8(a,uint32(l1+j)))
cn=8
F=int32(uint32(cW*19077)>>(uint(cn)%32))
co=D+C*3+131074
cp=int32(uint32(co)>>18)
cq=F+int32(uint32(cp*26149)>>(uint(cn)%32))
cr=14234
cs=cq-cr
if uint32(cr)<=uint32(cq){ct=cm
}else{ct=0
}
if uint32(cs)<16384{cu=int32(uint32(cs)>>6)
}else{cu=ct
}
*_u8(a,uint32(r))=uint8(cu)
cv=255
cw=int32(uint32(co)>>2)&cv
cx=F+int32(uint32(cw*33050)>>8)
cy=17685
cz=cx-cy
if uint32(cy)<=uint32(cx){cA=cv
}else{cA=0
}
if uint32(cz)<16384{cB=int32(uint32(cz)>>6)
}else{cB=cA
}
*_u8(a,uint32(r)+2)=uint8(cB)
cC=8
cD=F-(int32(uint32(cw*6419)>>(uint(cC)%32))+int32(uint32(cp*13320)>>(uint(cC)%32)))
cE=cD+8708
if-8708<=cD{cF=255
}else{cF=0
}
if uint32(cE)<16384{cG=int32(uint32(cE)>>6)
}else{cG=cF
}
*_u8(a,uint32(r)+1)=uint8(cG)
}
}
return
}
func Fn29974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var G,cH,H,s,cI,cJ,I,h,cK,cL,i,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,j int32
var ae,af,cM,ag,t,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,d,aA,k,e,l,n,o,p int32
var b,u,v,cN,w,cO,cP,aB,f,cQ,cR,g,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,cS,x,aQ,aR,aS,aT int32
var aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj,c,y,z,cT,A,bk int32
var bl,bm,bn,bo,bp,bq,cU,br,B,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,C,D,b0,q,b1 int32
var cV,b2,E,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ci,cj,ck,cl,r,cm,cW,cn,F,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG int32
G=255
*_u8(a,uint32(l6))=uint8(G)
cH=int32(*_u8(a,uint32(l0)))
H=8
s=int32(uint32(cH*19077)>>(uint(H)%32))
cI=int32(*_u8(a,uint32(l4)))
cJ=int32(*_u8(a,uint32(l5)))
I=16
h=cI|cJ<<(uint(I)%32)
cK=int32(*_u8(a,uint32(l2)))
cL=int32(*_u8(a,uint32(l3)))
i=cK|cL<<(uint(I)%32)
J=h+i*3+131074
K=int32(uint32(J)>>18)
L=s+int32(uint32(K*26149)>>(uint(H)%32))
N=14234
O=L-N
if uint32(N)<=uint32(L){P=G
}else{P=0
}
if uint32(O)<16384{Q=int32(uint32(O)>>6)
}else{Q=P
}
*_u8(a,uint32(l6)+1)=uint8(Q)
R=255
S=int32(uint32(J)>>2)&R
T=int32(uint32(S*33050)>>8)+s
U=17685
V=T-U
if uint32(U)<=uint32(T){W=R
}else{W=0
}
if uint32(V)<16384{X=int32(uint32(V)>>6)
}else{X=W
}
*_u8(a,uint32(l6)+3)=uint8(X)
Y=8
Z=s-(int32(uint32(K*13320)>>(uint(Y)%32))+int32(uint32(S*6419)>>(uint(Y)%32)))
aa=Z+8708
if-8708<=Z{ab=255
}else{ab=0
}
if uint32(aa)<16384{ac=int32(uint32(aa)>>6)
}else{ac=ab
}
*_u8(a,uint32(l6)+2)=uint8(ac)
ad=1
j=l8-ad
ae=j>>(uint(ad)%32)
if l1!=0{af=255
*_u8(a,uint32(l7))=uint8(af)
cM=int32(*_u8(a,uint32(l1)))
ag=8
t=int32(uint32(cM*19077)>>(uint(ag)%32))
ah=i+h*3+131074
ai=int32(uint32(ah)>>18)
aj=t+int32(uint32(ai*26149)>>(uint(ag)%32))
ak=14234
al=aj-ak
if uint32(ak)<=uint32(aj){am=af
}else{am=0
}
if uint32(al)<16384{an=int32(uint32(al)>>6)
}else{an=am
}
*_u8(a,uint32(l7)+1)=uint8(an)
ao=255
ap=int32(uint32(ah)>>2)&ao
aq=t+int32(uint32(ap*33050)>>8)
ar=17685
as=aq-ar
if uint32(ar)<=uint32(aq){at=ao
}else{at=0
}
if uint32(as)<16384{au=int32(uint32(as)>>6)
}else{au=at
}
*_u8(a,uint32(l7)+3)=uint8(au)
av=8
aw=t-(int32(uint32(ap*6419)>>(uint(av)%32))+int32(uint32(ai*13320)>>(uint(av)%32)))
ax=aw+8708
if-8708<=aw{ay=255
}else{ay=0
}
if uint32(ax)<16384{az=int32(uint32(ax)>>6)
}else{az=ay
}
*_u8(a,uint32(l7)+2)=uint8(az)
}else{}
if ae<=0{C=h
D=i
}else{d=1
aA=0
k=aA
e=aA
l=i
n=l0+d
o=h
p=l1+d
for{b=k+l6
u=255
*_u8(a,uint32(b+4))=uint8(u)
v=8
*_u8(a,uint32(b+v))=uint8(u)
cN=int32(*_u8(a,uint32(n)))
w=int32(uint32(cN*19077)>>(uint(v)%32))
cO=int32(*_u8(a,uint32(e+(l4+d))))
cP=int32(*_u8(a,uint32(e+(l5+d))))
aB=16
f=cO|cP<<(uint(aB)%32)
cQ=int32(*_u8(a,uint32(e+(l2+d))))
cR=int32(*_u8(a,uint32(e+(l3+d))))
g=cQ|cR<<(uint(aB)%32)
aC=f+(g+(l+o))+524296
aD=int32(uint32(aC+(g+o)<<1)>>3)
aE=aD+l
aF=int32(uint32(aE)>>17)
aG=w+int32(uint32(aF*26149)>>(uint(v)%32))
aH=14234
aI=aG-aH
if uint32(aH)<=uint32(aG){aJ=u
}else{aJ=0
}
if uint32(aI)<16384{aK=int32(uint32(aI)>>6)
}else{aK=aJ
}
*_u8(a,uint32(b+5))=uint8(aK)
aL=1
aM=int32(uint32(aC+(f+l)<<(uint(aL)%32))>>3)
aN=aM+g
aO=int32(uint32(aN)>>17)
aP=8
cS=int32(*_u8(a,uint32(n+aL)))
x=int32(uint32(cS*19077)>>(uint(aP)%32))
aQ=int32(uint32(aO*26149)>>(uint(aP)%32))+x
aR=14234
aS=aQ-aR
if uint32(aR)<=uint32(aQ){aT=255
}else{aT=0
}
if uint32(aS)<16384{aU=int32(uint32(aS)>>6)
}else{aU=aT
}
*_u8(a,uint32(b+9))=uint8(aU)
aV=255
aW=int32(uint32(aE)>>1)&aV
aX=int32(uint32(aW*33050)>>8)+w
aY=17685
aZ=aX-aY
if uint32(aY)<=uint32(aX){a0=aV
}else{a0=0
}
if uint32(aZ)<16384{a1=int32(uint32(aZ)>>6)
}else{a1=a0
}
*_u8(a,uint32(b+7))=uint8(a1)
a2=255
a3=int32(uint32(aN)>>1)&a2
a4=int32(uint32(a3*33050)>>8)+x
a5=17685
a6=a4-a5
if uint32(a5)<=uint32(a4){a7=a2
}else{a7=0
}
if uint32(a6)<16384{a8=int32(uint32(a6)>>6)
}else{a8=a7
}
*_u8(a,uint32(b+11))=uint8(a8)
a9=6
ba=8
bb=w-(int32(uint32(aF*13320)>>(uint(ba)%32))+int32(uint32(aW*6419)>>(uint(ba)%32)))
bc=bb+8708
if-8708<=bb{bd=255
}else{bd=0
}
if uint32(bc)<16384{be=int32(uint32(bc)>>(uint(a9)%32))
}else{be=bd
}
*_u8(a,uint32(b+a9))=uint8(be)
bf=8
bg=x-(int32(uint32(aO*13320)>>(uint(bf)%32))+int32(uint32(a3*6419)>>(uint(bf)%32)))
bh=bg+8708
if-8708<=bg{bi=255
}else{bi=0
}
if uint32(bh)<16384{bj=int32(uint32(bh)>>6)
}else{bj=bi
}
*_u8(a,uint32(b+10))=uint8(bj)
if l1!=0{c=k+l7
y=255
*_u8(a,uint32(c+4))=uint8(y)
z=8
*_u8(a,uint32(c+z))=uint8(y)
cT=int32(*_u8(a,uint32(p)))
A=int32(uint32(cT*19077)>>(uint(z)%32))
bk=o+aM
bl=int32(uint32(bk)>>17)
bm=A+int32(uint32(bl*26149)>>(uint(z)%32))
bn=14234
bo=bm-bn
if uint32(bn)<=uint32(bm){bp=y
}else{bp=0
}
if uint32(bo)<16384{bq=int32(uint32(bo)>>6)
}else{bq=bp
}
*_u8(a,uint32(c+5))=uint8(bq)
cU=int32(*_u8(a,uint32(p+1)))
br=8
B=int32(uint32(cU*19077)>>(uint(br)%32))
bs=f+aD
bt=int32(uint32(bs)>>17)
bu=B+int32(uint32(bt*26149)>>(uint(br)%32))
bv=14234
bw=bu-bv
if uint32(bv)<=uint32(bu){bx=255
}else{bx=0
}
if uint32(bw)<16384{by=int32(uint32(bw)>>6)
}else{by=bx
}
*_u8(a,uint32(c+9))=uint8(by)
bz=255
bA=int32(uint32(bk)>>1)&bz
bB=A+int32(uint32(bA*33050)>>8)
bC=17685
bD=bB-bC
if uint32(bC)<=uint32(bB){bE=bz
}else{bE=0
}
if uint32(bD)<16384{bF=int32(uint32(bD)>>6)
}else{bF=bE
}
*_u8(a,uint32(c+7))=uint8(bF)
bG=255
bH=int32(uint32(bs)>>1)&bG
bI=B+int32(uint32(bH*33050)>>8)
bJ=17685
bK=bI-bJ
if uint32(bJ)<=uint32(bI){bL=bG
}else{bL=0
}
if uint32(bK)<16384{bM=int32(uint32(bK)>>6)
}else{bM=bL
}
*_u8(a,uint32(c+11))=uint8(bM)
bN=6
bO=8
bP=A-(int32(uint32(bA*6419)>>(uint(bO)%32))+int32(uint32(bl*13320)>>(uint(bO)%32)))
bQ=bP+8708
if-8708<=bP{bR=255
}else{bR=0
}
if uint32(bQ)<16384{bS=int32(uint32(bQ)>>(uint(bN)%32))
}else{bS=bR
}
*_u8(a,uint32(c+bN))=uint8(bS)
bT=8
bU=B-(int32(uint32(bH*6419)>>(uint(bT)%32))+int32(uint32(bt*13320)>>(uint(bT)%32)))
bV=bU+8708
if-8708<=bU{bW=255
}else{bW=0
}
if uint32(bV)<16384{bX=int32(uint32(bV)>>6)
}else{bX=bW
}
*_u8(a,uint32(c+10))=uint8(bX)
}else{}
bY=2
bZ=e+1
if ae!=bZ{k=k+8
e=bZ
l=g
n=n+bY
o=f
p=p+bY
continue
}
break
break
}
C=f
D=g
}
if l8&1!=0{}else{b0=j<<2
q=l6+b0
b1=255
*_u8(a,uint32(q))=uint8(b1)
cV=int32(*_u8(a,uint32(l0+j)))
b2=8
E=int32(uint32(cV*19077)>>(uint(b2)%32))
b3=C+D*3+131074
b4=int32(uint32(b3)>>18)
b5=E+int32(uint32(b4*26149)>>(uint(b2)%32))
b6=14234
b7=b5-b6
if uint32(b6)<=uint32(b5){b8=b1
}else{b8=0
}
if uint32(b7)<16384{b9=int32(uint32(b7)>>6)
}else{b9=b8
}
*_u8(a,uint32(q)+1)=uint8(b9)
ca=255
cb=int32(uint32(b3)>>2)&ca
cc=E+int32(uint32(cb*33050)>>8)
cd=17685
ce=cc-cd
if uint32(cd)<=uint32(cc){cf=ca
}else{cf=0
}
if uint32(ce)<16384{cg=int32(uint32(ce)>>6)
}else{cg=cf
}
*_u8(a,uint32(q)+3)=uint8(cg)
ch=8
ci=E-(int32(uint32(cb*6419)>>(uint(ch)%32))+int32(uint32(b4*13320)>>(uint(ch)%32)))
cj=ci+8708
if-8708<=ci{ck=255
}else{ck=0
}
if uint32(cj)<16384{cl=int32(uint32(cj)>>6)
}else{cl=ck
}
*_u8(a,uint32(q)+2)=uint8(cl)
if l1==0{}else{r=l7+b0
cm=255
*_u8(a,uint32(r))=uint8(cm)
cW=int32(*_u8(a,uint32(l1+j)))
cn=8
F=int32(uint32(cW*19077)>>(uint(cn)%32))
co=D+C*3+131074
cp=int32(uint32(co)>>18)
cq=F+int32(uint32(cp*26149)>>(uint(cn)%32))
cr=14234
cs=cq-cr
if uint32(cr)<=uint32(cq){ct=cm
}else{ct=0
}
if uint32(cs)<16384{cu=int32(uint32(cs)>>6)
}else{cu=ct
}
*_u8(a,uint32(r)+1)=uint8(cu)
cv=255
cw=int32(uint32(co)>>2)&cv
cx=F+int32(uint32(cw*33050)>>8)
cy=17685
cz=cx-cy
if uint32(cy)<=uint32(cx){cA=cv
}else{cA=0
}
if uint32(cz)<16384{cB=int32(uint32(cz)>>6)
}else{cB=cA
}
*_u8(a,uint32(r)+3)=uint8(cB)
cC=8
cD=F-(int32(uint32(cw*6419)>>(uint(cC)%32))+int32(uint32(cp*13320)>>(uint(cC)%32)))
cE=cD+8708
if-8708<=cD{cF=255
}else{cF=0
}
if uint32(cE)<16384{cG=int32(uint32(cE)>>6)
}else{cG=cF
}
*_u8(a,uint32(r)+2)=uint8(cG)
}
}
return
}
func Fn31296(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var w,aj,b,g,j,I,J,K,L,x,ak,al,am,an,ao,y int32
var h,k,z,ap,l,aq,ar,as,N,at,O,c,d,P,A,e int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,B,o,aF,aG,Q int32
var aH,aI,aJ,R,i,S,aK,aL,T,p,aM,aN,q,aO,aP,U int32
var aQ,aR,aS,V,n,aT,aU,aV,aW,aX,aY,aZ,r,a0,a1,f int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,W int32
var C,X,bh,Y,bi,Z,bj,bk,bl,bm,s,t,aa,ab,u,v int32
var ac,bn,bo,bp,bq,D,E,br,ad,bs,bt,bu,bv,bw,bx,F int32
var by,bz,bA,bB,bC,ae,af,ag,G,ah,ai,bD,H,bE,bF,bG int32
var bH,bI int32
var bJ int64
w=0
aj=m.G0
b=aj-96
m.G0=b
g=l0+76
j=l3
I=w
J= -1
K=w
L=w
n:if J!=1{goto o
}
c=j
d=I
P=K
A=L
p:if P!=0{goto q
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
e=A&1
*_u8(a,uint32(b)+91)=uint8(e)
au= *_i32(a,uint32(b)+36)
Fn25838(m,au,b+40,19972)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
aw= *_i32(a,uint32(b)+36)
Fn25831(m,aw,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
ay= *_i32(a,uint32(b)+36)
Fn25821(m,ay,c,b+28,b+24,b+20,b+16,b+12)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+80)
if aA!=0{goto b
}
if e!=0{goto r
}
B= *_i32(a,uint32(b)+24)
if uint32(B)<=32767{goto s
}
t: *_i32(a,uint32(b)+80)=10
b: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
F=A&1
*_u8(a,uint32(b)+91)=uint8(F)
by= *_i32(a,uint32(b)+8)
Fn30730(m,l5,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(F)
Fn25835(m,b+36,b+32)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(F)
Fn30749(m,b+40)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
c:bI= *_i32(a,uint32(b)+80)
m.G0=b+96
return bI
a:bC=int32(m.ExcTag)
bJ=int64(m.ExcVals[0])
m.ExcPending=0
if bC==0{goto u
}
m.ExcPending=1
v:return 0
o:x=0
*_i32(a,uint32(b)+80)=x
*_i32(a,uint32(b)+8)=x
if l1|l2<x{goto w
}
if l8!=0{goto g
}
ak= *_i32(a,uint32(l0)+80)
al=int32(*_u16(a,uint32(l4)+2))
if uint32(ak)<uint32(l1+al){goto d
}
if l3!=32{goto d
}
am= *_i32(a,uint32(g))
an=int32(*_u16(a,uint32(l4)))
if uint32(am)<uint32(l2+an){goto d
}
ao=int32(*_u8(a,uint32(l0)+94))
if ao==7{goto g
}
d: *_i32(a,uint32(b)+80)=6
goto c
w: *_i32(a,uint32(b)+80)=6
goto c
g:y=0
h=base.B2i32(l8==y)
*_u8(a,uint32(b)+91)=uint8(h)
*_i32(a,uint32(b)+84)=j
*_i32(a,uint32(b)+92)=g
k=b+40
*_i32(a,uint32(k)+32)=y
*_i32(a,uint32(k)+8)=y
*_i32(a,uint32(k)+4)=l7
*_i32(a,uint32(k))=l6
*_i64(a,uint32(k)+20)=0
*_u8(a,uint32(b)+91)=uint8(h)
*_i32(a,uint32(b)+84)=j
*_i32(a,uint32(b)+92)=g
z=Fn25830(m,b+80,19970,19971)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+36)=z
if z==0{goto x
}
*_u8(a,uint32(b)+91)=uint8(h)
*_i32(a,uint32(b)+84)=j
*_i32(a,uint32(b)+92)=g
l=Fn25789(m,z)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+32)=l
if l==0{goto y
}
*_i32(a,uint32(b)+84)=l
*_u8(a,uint32(b)+91)=uint8(h)
*_i32(a,uint32(b)+92)=g
as= *_i32(a,uint32(b)+36)
N=Fn25818(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
O=b+4
if O==0{goto z
}
*_i32(a,uint32(N)+4)=1
*_i32(a,uint32(N))=O
c=l
d=g
P=0
A=h
goto p
x: *_i32(a,uint32(b)+80)=64
goto c
y: *_i32(a,uint32(b)+84)=l
*_i32(a,uint32(b)+80)=64
*_u8(a,uint32(b)+91)=uint8(h)
*_i32(a,uint32(b)+92)=g
Fn25835(m,b+36,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
z:base.Wasm_trap_unreachable()
for{}
q: *_i32(a,uint32(b)+80)=3
goto b
h:Q= *_i32(a,uint32(b)+16)
if Q==3{goto A
}
R=Q
B:if R==0{goto C
}
D: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
T= *_i32(a,uint32(b)+36)
p=0
if T==p{q=p
goto e
}
if c==0{q=p
goto e
}
aM=int32(*_u16(a,uint32(T)+432))
if aM==0{q=p
goto e
}
aN= *_i32(a,uint32(c)+8)
q=aN&16
e:if q!=0{goto E
}
F:U= *_i32(a,uint32(b)+20)
if U==16{goto G
}
V=U
H:if V<=7{goto I
}
J:aW= *_i32(a,uint32(b)+16)
if aW&-5==0{goto K
}
L:aZ= *_i32(a,uint32(b)+12)
if aZ!=0{goto M
}
N: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
f= *_i32(a,uint32(b)+36)
if f!=0{goto O
}
P: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
bc= *_i32(a,uint32(b)+36)
Fn25832(m,bc,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
be= *_i32(a,uint32(b)+36)
Fn25821(m,be,c,b+28,b+24,b+20,b+16,b+12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(b)+20)
if bg!=8{goto Q
}
W= *_i32(a,uint32(b)+16)
switch W-2{case 0,4:goto R
default:}
Q: *_i32(a,uint32(b)+80)=3
goto b
r:aB= *_i32(a,uint32(b)+28)
aC=int32(*_u16(a,uint32(l4)+2))
if aB!=aC{goto b
}
aD= *_i32(a,uint32(b)+24)
aE=int32(*_u16(a,uint32(l4)))
if aD==aE{goto h
}
goto b
S: *_u16(a,uint32(l4))=uint16(B)
*_u16(a,uint32(l4)+2)=uint16(o)
*_i32(a,uint32(l0)+80)=o
*_i32(a,uint32(d))=B
aF=7
*_u8(a,uint32(l0)+94)=uint8(aF)
aG=256
*_u16(a,uint32(l0)+92)=uint16(aG)
*_i32(a,uint32(l0)+84)=o<<2
goto h
s:o= *_i32(a,uint32(b)+28)
if uint32(o)<32768{goto S
}
goto t
A: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
aH= *_i32(a,uint32(b)+36)
Fn25840(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+16)
R=aJ
goto B
C: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
i= *_i32(a,uint32(b)+36)
if i!=0{goto T
}
U:goto D
T:S= *_i32(a,uint32(i)+220)
if S&64!=0{goto V
}
*_i32(a,uint32(i)+220)=S|16384
aL= *_i32(a,uint32(i)+224)
*_i32(a,uint32(i)+224)=aL|4096
W:goto U
V:Fn25815(m,i,8702279)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto W
E: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
aO= *_i32(a,uint32(b)+36)
Fn25840(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto F
G: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
aQ= *_i32(a,uint32(b)+36)
Fn25839(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+20)
V=aS
goto H
I: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
n= *_i32(a,uint32(b)+36)
if n==0{goto i
}
aT=int32(*_u8(a,uint32(n)+440))
if 7<uint32(aT){goto i
}
aU=8
*_u8(a,uint32(n)+441)=uint8(aU)
aV= *_i32(a,uint32(n)+224)
*_i32(a,uint32(n)+224)=aV|4
i:goto J
K: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
aX= *_i32(a,uint32(b)+36)
Fn25841(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto L
M: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
r= *_i32(a,uint32(b)+36)
if r==0{goto j
}
a0=int32(*_u8(a,uint32(r)+436))
if a0==0{goto j
}
a1= *_i32(a,uint32(r)+224)
*_i32(a,uint32(r)+224)=a1|2
j:goto N
O:a2=int32(*_u8(a,uint32(f)+217))
if a2&128!=0{goto X
}
a4=int32(*_u8(a,uint32(f)+439))
switch a4{case 0:goto Y
default:case 2:goto Z
}
Fn25815(m,f,8918981)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
k:goto P
f:ba= *_i32(a,uint32(f)+224)
*_i32(a,uint32(f)+224)=ba|32768
bb= *_i32(a,uint32(f)+220)
*_i32(a,uint32(f)+220)=bb|128
goto k
X:a3=255
*_u16(a,uint32(f)+450)=uint16(a3)
goto f
Z:a9=4
*_u8(a,uint32(f)+444)=uint8(a9)
goto f
Y:a5=int32(*_u8(a,uint32(f)+440))
if 8<=uint32(a5){goto aa
}
Fn25815(m,f,8452057)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto k
aa:a6=2
*_u8(a,uint32(f)+444)=uint8(a6)
goto f
R:if l9!=0{goto b
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
C= *_i32(a,uint32(b)+36)
if W==2{goto ab
}
X=19974
ac: *_i32(a,uint32(C)+200)=X
bh= *_i32(a,uint32(C)+224)
*_i32(a,uint32(C)+224)=bh|1048576
if e==0{goto ad
}
ae: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
Z=0
bj= *_i32(a,uint32(b)+24)
bk=Fn30786(m,l5,4,Z,bj,Z,b+80)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+8)=bk
bm= *_i32(a,uint32(b)+80)
if bm==0{goto af
}
*_i32(a,uint32(b)+80)=64
goto b
ab:X=19973
goto ac
ad: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
Y=Fn30755(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+80)=Y
if Y!=0{goto b
}
goto ae
af:s= *_i32(a,uint32(b)+24)
if s<=0{goto l
}
t= *_i32(a,uint32(l0)+84)
aa=0
if s!=1{goto ag
}
E=aa
ah:br= *_i32(a,uint32(b)+8)
ad=2
bs= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(br+E<<(uint(ad)%32)))=bs+t*(l2+E)+l1<<(uint(ad)%32)
l: *_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
bt= *_i32(a,uint32(b)+36)
bu= *_i32(a,uint32(b)+8)
Fn25833(m,bt,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+92)=d
*_u8(a,uint32(b)+91)=uint8(e)
bw= *_i32(a,uint32(b)+36)
Fn25834(m,bw,c)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
ag:ab=1
u=l1<<2
v=4
ac=aa
ai:bn= *_i32(a,uint32(b)+8)
bo= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(bn+v-4))=bo+l2*t+u
bp= *_i32(a,uint32(b)+8)
bq= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(bp+v))=bq+t*(l2+1)+u
D=ac+2
if s&2147483646!=D{u=u+t<<(uint(ab)%32)
v=v+8
ac=D
goto ai
}
if s&ab==0{goto l
}
E=D
goto ah
u:ae=int32(bJ)
m.G0=b
af=4
ag= *_i32(a,uint32(ae+af))
G= *_i32(a,uint32(ae))
ah=b+af
ai= *_i32(a,uint32(G)+4)
if ai==0{goto m
}
if ah==0{goto m
}
bD= *_i32(a,uint32(G))
if bD==ah{goto aj
}
H=0
ak:if H!=0{goto al
}
Fn14365(m,G,ag)
a=m.M
bH=m.ExcPending
if bH!=0{goto v
}
base.Wasm_trap_unreachable()
for{}
m:base.Wasm_trap_unreachable()
for{}
aj:H=ai
goto ak
al:bE= *_i32(a,uint32(b)+92)
bF=int32(*_u8(a,uint32(b)+91))
bG= *_i32(a,uint32(b)+84)
j=bG
I=bE
J=H
K=ag
L=bF
goto n
}
func Fn31572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a5,dq,b,C,dr,an,a6,ao,Q,a7,ap,a8,aq,R,a9,ba int32
var bb,bc,bd,be,S,ar,bf,bg,bh,bi,as,at,au,ds,av,bj int32
var aw,T,ax,U,ay,az,bk,dt,bl,bm,V,bn,du,bo,bp,W int32
var bq,dv,br,bs,bt,j,bu,dw,bv,bw,bx,k,dx,by,bz,bA int32
var dy,bB,bC,D,E,l,dz,c,e,bD,dA,F,aA,X,aB,aC int32
var dB,bE,G,Y,aD,dC,bF,bG,bH,dD,bI,aE,dE,dF,aF,dG int32
var Z,bJ,dH,bK,bL,dI,dJ,f,bM,dK,H,aG,aa,aH,aI,dL int32
var bN,I,ab,aJ,dM,bO,bP,bQ,dN,bR,aK,dO,dP,aL,dQ,ac int32
var dR,g,bS,dS,J,aM,ad,aN,aO,dT,bT,K,ae,aP,dU,bU int32
var bV,bW,dV,bX,aQ,dW,dX,aR,dY,af,dZ,h,bY,d0,L,aS int32
var ag,aT,aU,d1,bZ,N,ah,aV,d2,b0,b1,b2,d3,b3,aW,d4 int32
var d5,aX,d6,ai,d7,b4,d8,d9,d,i,b5,ea,O,aY,aj,aZ int32
var a0,eb,b6,P,ak,a1,ec,b7,b8,b9,ed,ca,a2,ee,ef,a3 int32
var eg,al,cb,eh,cc,ei,ej,cd,ek,el int32
var ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,am,co,cp,em,cq,cr int64
var cs,ct,cu,cv,a4,en,eo,ep,eq,cw,er,cx,es,cy,cz,n int64
var o,p,cA,cB,et,cC,cD,eu,cE,ev,cF,ew,cG,ex,ey,ez int64
var eA,eB,cH,eC,cI,eD,cJ,cK,eE,cL,q,r,s,cM,cN,cO int64
var eF,cP,eG,cQ,eH,cR,eI,eJ,eK,eL,cS,eM,cT,eN,cU,cV int64
var eO,cW,t,u,v,cX,cY,cZ,eP,c0,eQ,c1,eR,c2,eS,eT int64
var eU,eV,c3,eW,c4,eX,c5,c6,eY,c7,w,x,y,c8,c9,da int64
var eZ,db,e0,dc,e1,dd,e2,de,e3,e4,e5,e6,df,e7,dg,e8 int64
var dh,di,z,A,B,dj,dk,e9,dl,dm,fa,dn,fb,do,fc,dp int64
var fd,fe int64
_=dr
a5=0
dq=m.G0
b=dq-48
m.G0=b
C= *_i32(a,uint32(l0)+uint32(_consts[46]))
dr=base.B2i32(C==2)
if C==2{goto v
}
an=l0+11772
w:a6= *_i32(a,uint32(an)+4)
ao= *_i32(a,uint32(l2)+4)
Q=1
if C==2{goto x
}
a7=11772
y:ap=l0+a7
a8= *_i32(a,uint32(ap))
aq= *_i32(a,uint32(l2))
if a8!=aq{goto c
}
if ao!=a6{goto c
}
D=0
E=a5
l=Q
a:a4= *_i64(a,uint32(l0)+uint32(_consts[47]))
*_i64(a,uint32(b)+8)=a4
dz= *_i32(a,uint32(l0)+uint32(_consts[46]))
switch dz-2{case 0:goto z
default:case 2:goto A
}
d:if l4|l==0{goto e
}
e3=int64(*_i32(a,uint32(l2)))
e4=int64(*_i32(a,uint32(l0)+uint32(_consts[48])))
e5=int64(*_i32(a,uint32(l0)+uint32(_consts[49])))
if l4!=0{goto B
}
d=l1
C:i= *_i32(a,uint32(l2)+4)
b5= *_i32(a,uint32(d)+20)
if b5!=0{goto D
}
E:e6=int64(*_i32(a,uint32(d)+16))
df=e6*base.I64_extend_i32_s(i)
a3=base.I32_wrap_i64(int64(uint64(df+df>>63+32768)>>16))
f:eg= *_i32(a,uint32(l0)+uint32(_consts[50]))
di=e5*base.I64_extend_i32_s(i)
z=63
A=32768
B=16
dj=e3*e4
dk=base.I64_extend32_s(int64(uint64(di+di>>(uint(z)%64)+A)>>(uint(B)%64))+int64(uint64(dj+dj>>(uint(z)%64)+A)>>(uint(B)%64)))
al= *_i32(a,uint32(l0))
e9=int64(*_i32(a,uint32(al)+68))
dl=dk*e9
dm=base.I64_extend_i32_s(a3)
fa=int64(*_i32(a,uint32(al)+76))
dn=dm*fa
cb=eg+base.I32_wrap_i64(int64(uint64(dl+dl>>(uint(z)%64)+A)>>(uint(B)%64)))+base.I32_wrap_i64(int64(uint64(dn+dn>>(uint(z)%64)+A)>>(uint(B)%64)))
*_i32(a,uint32(b)+20)=cb
fb=int64(*_i32(a,uint32(al)+64))
do=dk*fb
eh= *_i32(a,uint32(l0)+uint32(_consts[51]))
fc=int64(*_i32(a,uint32(al)+72))
dp=fc*dm
cc=base.I32_wrap_i64(int64(uint64(do+do>>(uint(z)%64)+A)>>(uint(B)%64)))+(eh+base.I32_wrap_i64(int64(uint64(dp+dp>>(uint(z)%64)+A)>>(uint(B)%64))))
*_i32(a,uint32(b)+16)=cc
ei= *_i32(a,uint32(l0)+uint32(_consts[47]))
if ei==cc{goto F
}
G:fd= *_i64(a,uint32(l0)+uint32(_consts[47]))
*_i64(a,uint32(b)+8)=fd
*_i32(a,uint32(b)+40)=2
cd= *_i32(a,uint32(l0)+4)
ek= *_i32(a,uint32(cd)+4)
m.T0[ek].(func(*base.Module,int32,int32))(m,cd,b+8)
a=m.M
el=m.ExcPending
if el!=0{goto b
}
fe= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+uint32(_consts[47]))=fe
e:if l==0{goto H
}
I:m.G0=b+48
return
v:an=l0+11756
goto w
c:R= *_i32(a,uint32(l3)+4)
ce=base.I64_extend_i32_s((R-ao+16)>>5)
if C==2{goto J
}
a9=11764
K:ba=l0+a9
bb= *_i32(a,uint32(ba))
bc=16
bd=5
cf=ce*base.I64_extend_i32_s((a8-bb+bc)>>(uint(bd)%32))
be=base.I32_wrap_i64(int64(uint64(cf+cf>>63+32768)>>16))
S= *_i32(a,uint32(l3))
cg=base.I64_extend_i32_s((S-aq+bc)>>(uint(bd)%32))
if C==2{goto L
}
ar=l0+11764
M:bf= *_i32(a,uint32(ar)+4)
ch=cg*base.I64_extend_i32_s((a6-bf+16)>>5)
bg=base.I32_wrap_i64(int64(uint64(ch+ch>>63+32768)>>16))
if be==bg{goto N
}
bh=16
bi=5
ci=ce*base.I64_extend_i32_s((aq-bb+bh)>>(uint(bi)%32))
cj=63
ck=32768
cl=16
cm=base.I64_extend_i32_s((ao-bf+bh)>>(uint(bi)%32))*cg
as=base.I32_wrap_i64(int64(uint64(ci+ci>>(uint(cj)%64)+ck)>>(uint(cl)%64)))-base.I32_wrap_i64(int64(uint64(cm+cm>>(uint(cj)%64)+ck)>>(uint(cl)%64)))
at=be-bg
au=0
cn=base.I64_extend_i32_s(at)
ds=base.B2i32(at<au)
if at<au{goto O
}
am=cn
P:if am==0{goto Q
}
co=base.I64_extend_i32_s(as)
if as<0{goto R
}
cp=co
S:em=base.I64_div_u_s(cp<<16+int64(uint64(am)>>1),am)
av=base.I32_wrap_i64(em)
T:if base.B2i32(as<0)^ds!=0{goto U
}
bj=av
V:cq=base.I64_extend_i32_s(bj)
aw= *_i32(a,uint32(an)+4)
T= *_i32(a,uint32(ar)+4)
cr=cq*base.I64_extend_i32_s(aw-T)
cs=63
ct=32768
cu=16
ax=base.I32_wrap_i64(int64(uint64(cr+cr>>(uint(cs)%64)+ct)>>(uint(cu)%64)))
U= *_i32(a,uint32(ba))
ay= *_i32(a,uint32(ap))
cv=base.I64_extend_i32_s(ay-U)*cq
az=base.I32_wrap_i64(int64(uint64(cv+cv>>(uint(cs)%64)+ct)>>(uint(cu)%64)))
bk=U+az
if U==ay{goto W
}
V=bk
X:bn=T+ax
if T==aw{goto Y
}
W=bn
Z:bq= *_i32(a,uint32(l2))
if S==bq{goto aa
}
j=V
ab:bu= *_i32(a,uint32(l2)+4)
if R==bu{goto ac
}
k=W
ad:dx=base.I32_div_s(bq+ay,int32(-2))
by=j+dx
bz=by>>31
bA= *_i32(a,uint32(l0)+uint32(_consts[52]))
if bA<by^bz-bz{D=j
E=k
l=Q
goto a
}
dy=base.I32_div_s(bu+aw,int32(-2))
bB=k+dy
bC=bB>>31
if bA<bB^bC-bC{D=j
E=k
l=Q
goto a
}
*_i64(a,uint32(ap))=base.I64_extend_i32_u(j)|base.I64_extend_i32_u(k)<<32
D=j
E=k
l=0
goto a
x:a7=11756
goto y
J:a9=11748
goto K
L:ar=l0+11748
goto M
N:D=0
E=a5
l=Q
goto a
O:am=0-cn
goto P
Q:av=2147483647
goto T
R:cp=0-co
goto S
U:bj=au-av
goto V
W:dt= *_i32(a,uint32(l0)+uint32(_consts[53]))
bl=az>>31
if az^bl-bl<dt{goto ae
}
bm=bk
af:V=bm
goto X
ae:bm=U
goto af
Y:du= *_i32(a,uint32(l0)+uint32(_consts[53]))
bo=ax>>31
if ax^bo-bo<du{goto ag
}
bp=bn
ah:W=bp
goto Z
ag:bp=T
goto ah
aa:dv= *_i32(a,uint32(l0)+uint32(_consts[53]))
br=V-S
bs=br>>31
if br^bs-bs<dv{goto ai
}
bt=V
aj:j=bt
goto ab
ai:bt=S
goto aj
ac:dw= *_i32(a,uint32(l0)+uint32(_consts[53]))
bv=W-R
bw=bv>>31
if bv^bw-bw<dw{goto ak
}
bx=W
al:k=bx
goto ad
ak:bx=R
goto al
g: *_i64(a,uint32(l0)+uint32(_consts[47]))=de
goto d
A: *_i32(a,uint32(b)+40)=4
ey=int64(*_i32(a,uint32(l0)+uint32(_consts[54])))
ez=int64(*_i32(a,uint32(l0)+uint32(_consts[48])))
eA=int64(*_i32(a,uint32(l0)+uint32(_consts[49])))
f= *_i32(a,uint32(l0)+uint32(_consts[55]))
bM= *_i32(a,uint32(l1)+20)
if bM!=0{goto am
}
an:eB=int64(*_i32(a,uint32(l1)+16))
cH=eB*base.I64_extend_i32_s(f)
aL=base.I32_wrap_i64(int64(uint64(cH+cH>>63+32768)>>16))
h:dQ= *_i32(a,uint32(l0)+uint32(_consts[51]))
cK=base.I64_extend_i32_s(aL)
ac= *_i32(a,uint32(l0))
eE=int64(*_i32(a,uint32(ac)+72))
cL=cK*eE
q=63
r=32768
s=16
cM=eA*base.I64_extend_i32_s(f)
cN=ey*ez
cO=base.I64_extend32_s(int64(uint64(cM+cM>>(uint(q)%64)+r)>>(uint(s)%64))+int64(uint64(cN+cN>>(uint(q)%64)+r)>>(uint(s)%64)))
eF=int64(*_i32(a,uint32(ac)+64))
cP=cO*eF
*_i32(a,uint32(b)+16)=dQ+base.I32_wrap_i64(int64(uint64(cL+cL>>(uint(q)%64)+r)>>(uint(s)%64)))+base.I32_wrap_i64(int64(uint64(cP+cP>>(uint(q)%64)+r)>>(uint(s)%64)))
dR= *_i32(a,uint32(l0)+uint32(_consts[50]))
eG=int64(*_i32(a,uint32(ac)+68))
cQ=cO*eG
eH=int64(*_i32(a,uint32(ac)+76))
cR=eH*cK
*_i32(a,uint32(b)+20)=dR+base.I32_wrap_i64(int64(uint64(cQ+cQ>>(uint(q)%64)+r)>>(uint(s)%64)))+base.I32_wrap_i64(int64(uint64(cR+cR>>(uint(q)%64)+r)>>(uint(s)%64)))
eI=int64(*_i32(a,uint32(l0)+uint32(_consts[56])))
eJ=int64(*_i32(a,uint32(l0)+uint32(_consts[48])))
eK=int64(*_i32(a,uint32(l0)+uint32(_consts[49])))
g= *_i32(a,uint32(l0)+uint32(_consts[57]))
bS= *_i32(a,uint32(l1)+20)
if bS!=0{goto ao
}
ap:eL=int64(*_i32(a,uint32(l1)+16))
cS=eL*base.I64_extend_i32_s(g)
aR=base.I32_wrap_i64(int64(uint64(cS+cS>>63+32768)>>16))
i:dY= *_i32(a,uint32(l0)+uint32(_consts[51]))
cV=base.I64_extend_i32_s(aR)
af= *_i32(a,uint32(l0))
eO=int64(*_i32(a,uint32(af)+72))
cW=cV*eO
t=63
u=32768
v=16
cX=eK*base.I64_extend_i32_s(g)
cY=eI*eJ
cZ=base.I64_extend32_s(int64(uint64(cX+cX>>(uint(t)%64)+u)>>(uint(v)%64))+int64(uint64(cY+cY>>(uint(t)%64)+u)>>(uint(v)%64)))
eP=int64(*_i32(a,uint32(af)+64))
c0=cZ*eP
*_i32(a,uint32(b)+24)=dY+base.I32_wrap_i64(int64(uint64(cW+cW>>(uint(t)%64)+u)>>(uint(v)%64)))+base.I32_wrap_i64(int64(uint64(c0+c0>>(uint(t)%64)+u)>>(uint(v)%64)))
dZ= *_i32(a,uint32(l0)+uint32(_consts[50]))
eQ=int64(*_i32(a,uint32(af)+68))
c1=cZ*eQ
eR=int64(*_i32(a,uint32(af)+76))
c2=eR*cV
*_i32(a,uint32(b)+28)=dZ+base.I32_wrap_i64(int64(uint64(c1+c1>>(uint(t)%64)+u)>>(uint(v)%64)))+base.I32_wrap_i64(int64(uint64(c2+c2>>(uint(t)%64)+u)>>(uint(v)%64)))
eS=int64(*_i32(a,uint32(l0)+uint32(_consts[58])))
eT=int64(*_i32(a,uint32(l0)+uint32(_consts[48])))
eU=int64(*_i32(a,uint32(l0)+uint32(_consts[49])))
h= *_i32(a,uint32(l0)+uint32(_consts[59]))
bY= *_i32(a,uint32(l1)+20)
if bY!=0{goto aq
}
ar:eV=int64(*_i32(a,uint32(l1)+16))
c3=eV*base.I64_extend_i32_s(h)
aX=base.I32_wrap_i64(int64(uint64(c3+c3>>63+32768)>>16))
j:d6= *_i32(a,uint32(l0)+uint32(_consts[51]))
c6=base.I64_extend_i32_s(aX)
ai= *_i32(a,uint32(l0))
eY=int64(*_i32(a,uint32(ai)+72))
c7=c6*eY
w=63
x=32768
y=16
c8=eU*base.I64_extend_i32_s(h)
c9=eS*eT
da=base.I64_extend32_s(int64(uint64(c8+c8>>(uint(w)%64)+x)>>(uint(y)%64))+int64(uint64(c9+c9>>(uint(w)%64)+x)>>(uint(y)%64)))
eZ=int64(*_i32(a,uint32(ai)+64))
db=da*eZ
*_i32(a,uint32(b)+32)=d6+base.I32_wrap_i64(int64(uint64(c7+c7>>(uint(w)%64)+x)>>(uint(y)%64)))+base.I32_wrap_i64(int64(uint64(db+db>>(uint(w)%64)+x)>>(uint(y)%64)))
d7= *_i32(a,uint32(l0)+uint32(_consts[50]))
e0=int64(*_i32(a,uint32(ai)+68))
dc=da*e0
e1=int64(*_i32(a,uint32(ai)+76))
dd=e1*c6
*_i32(a,uint32(b)+36)=d7+base.I32_wrap_i64(int64(uint64(dc+dc>>(uint(w)%64)+x)>>(uint(y)%64)))+base.I32_wrap_i64(int64(uint64(dd+dd>>(uint(w)%64)+x)>>(uint(y)%64)))
b4= *_i32(a,uint32(l0)+4)
d8= *_i32(a,uint32(b4)+12)
m.T0[d8].(func(*base.Module,int32,int32))(m,b4,b+8)
a=m.M
d9=m.ExcPending
if d9!=0{goto b
}
e2= *_i64(a,uint32(b)+32)
de=e2
goto g
z: *_i32(a,uint32(b)+40)=2
en=int64(*_i32(a,uint32(l0)+uint32(_consts[54])))
eo=int64(*_i32(a,uint32(l0)+uint32(_consts[48])))
ep=int64(*_i32(a,uint32(l0)+uint32(_consts[49])))
if l4!=0{goto as
}
c=l1
at:e= *_i32(a,uint32(l0)+uint32(_consts[55]))
bD= *_i32(a,uint32(c)+20)
if bD!=0{goto au
}
av:eq=int64(*_i32(a,uint32(c)+16))
cw=eq*base.I64_extend_i32_s(e)
aF=base.I32_wrap_i64(int64(uint64(cw+cw>>63+32768)>>16))
k:dG= *_i32(a,uint32(l0)+uint32(_consts[50]))
cz=ep*base.I64_extend_i32_s(e)
n=63
o=32768
p=16
cA=en*eo
cB=base.I64_extend32_s(int64(uint64(cz+cz>>(uint(n)%64)+o)>>(uint(p)%64))+int64(uint64(cA+cA>>(uint(n)%64)+o)>>(uint(p)%64)))
Z= *_i32(a,uint32(l0))
et=int64(*_i32(a,uint32(Z)+68))
cC=cB*et
cD=base.I64_extend_i32_s(aF)
eu=int64(*_i32(a,uint32(Z)+76))
cE=cD*eu
bJ=dG+base.I32_wrap_i64(int64(uint64(cC+cC>>(uint(n)%64)+o)>>(uint(p)%64)))+base.I32_wrap_i64(int64(uint64(cE+cE>>(uint(n)%64)+o)>>(uint(p)%64)))
*_i32(a,uint32(b)+20)=bJ
ev=int64(*_i32(a,uint32(Z)+64))
cF=cB*ev
dH= *_i32(a,uint32(l0)+uint32(_consts[51]))
ew=int64(*_i32(a,uint32(Z)+72))
cG=ew*cD
bK=base.I32_wrap_i64(int64(uint64(cF+cF>>(uint(n)%64)+o)>>(uint(p)%64)))+(dH+base.I32_wrap_i64(int64(uint64(cG+cG>>(uint(n)%64)+o)>>(uint(p)%64))))
*_i32(a,uint32(b)+16)=bK
if base.B2i32(base.I32_wrap_i64(a4)==bK)&base.B2i32(bJ==base.I32_wrap_i64(int64(uint64(a4)>>32)))!=0{goto d
}
bL= *_i32(a,uint32(l0)+4)
dI= *_i32(a,uint32(bL)+4)
m.T0[dI].(func(*base.Module,int32,int32))(m,bL,b+8)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto b
}
ex= *_i64(a,uint32(b)+16)
de=ex
goto g
as:c=l0+3876
goto at
aw:F= *_i32(a,uint32(c)+24)
aA=bD-1
if uint32(aA)<uint32(F){goto ax
}
X=aA
ay:if uint32(aA)<=uint32(F){G=X
goto l
}
aB=F*20+c+56
aC=F
az:dB= *_i32(a,uint32(aB))
if dB<=e{goto aA
}
G=aC
l:if G!=0{goto aB
}
aC:bG=0
*_i32(a,uint32(c)+24)=bG
bH= *_i32(a,uint32(c)+36)
if bH<=e{bI=bG
goto m
}
dD= *_i32(a,uint32(c)+40)
er=int64(*_i32(a,uint32(c)+16))
cx=er*base.I64_extend_i32_s(e-bH)
aF=dD+base.I32_wrap_i64(int64(uint64(cx+cx>>63+32768)>>16))
goto k
au:dA=int32(*_u8(a,uint32(c)+13))
if dA!=0{goto aw
}
goto av
ax:X=F
goto ay
aA:bE=aC+1
if bE!=X{aB=aB+20
aC=bE
goto az
}
G=X
goto l
m:aE=c+bI*20
dE= *_i32(a,uint32(aE)+40)
es=int64(*_i32(a,uint32(aE)+44))
dF= *_i32(a,uint32(aE)+36)
cy=es*base.I64_extend_i32_s(e-dF)
aF=dE+base.I32_wrap_i64(int64(uint64(cy+cy>>63+32768)>>16))
goto k
aD: *_i32(a,uint32(c)+24)=Y
bI=Y
goto m
aB:Y=G
aD=G*20+c+36
aE:dC= *_i32(a,uint32(aD))
if dC<=e{goto aD
}
bF=Y-1
if bF!=0{Y=bF
aD=aD-20
goto aE
}
goto aC
b:return
aF:H= *_i32(a,uint32(l1)+24)
aG=bM-1
if uint32(aG)<uint32(H){goto aG
}
aa=aG
aH:if uint32(aG)<=uint32(H){I=aa
goto n
}
aH=H*20+l1+56
aI=H
aI:dL= *_i32(a,uint32(aH))
if dL<=f{goto aJ
}
I=aI
n:if I!=0{goto aK
}
aL:bP=0
*_i32(a,uint32(l1)+24)=bP
bQ= *_i32(a,uint32(l1)+36)
if bQ<=f{bR=bP
goto o
}
dN= *_i32(a,uint32(l1)+40)
eC=int64(*_i32(a,uint32(l1)+16))
cI=eC*base.I64_extend_i32_s(f-bQ)
aL=dN+base.I32_wrap_i64(int64(uint64(cI+cI>>63+32768)>>16))
goto h
am:dK=int32(*_u8(a,uint32(l1)+13))
if dK!=0{goto aF
}
goto an
aG:aa=H
goto aH
aJ:bN=aI+1
if bN!=aa{aH=aH+20
aI=bN
goto aI
}
I=aa
goto n
o:aK=l1+bR*20
dO= *_i32(a,uint32(aK)+40)
eD=int64(*_i32(a,uint32(aK)+44))
dP= *_i32(a,uint32(aK)+36)
cJ=eD*base.I64_extend_i32_s(f-dP)
aL=dO+base.I32_wrap_i64(int64(uint64(cJ+cJ>>63+32768)>>16))
goto h
aM: *_i32(a,uint32(l1)+24)=ab
bR=ab
goto o
aK:ab=I
aJ=I*20+l1+36
aN:dM= *_i32(a,uint32(aJ))
if dM<=f{goto aM
}
bO=ab-1
if bO!=0{ab=bO
aJ=aJ-20
goto aN
}
goto aL
aO:J= *_i32(a,uint32(l1)+24)
aM=bS-1
if uint32(aM)<uint32(J){goto aP
}
ad=aM
aQ:if uint32(aM)<=uint32(J){K=ad
goto p
}
aN=J*20+l1+56
aO=J
aR:dT= *_i32(a,uint32(aN))
if dT<=g{goto aS
}
K=aO
p:if K!=0{goto aT
}
aU:bV=0
*_i32(a,uint32(l1)+24)=bV
bW= *_i32(a,uint32(l1)+36)
if bW<=g{bX=bV
goto q
}
dV= *_i32(a,uint32(l1)+40)
eM=int64(*_i32(a,uint32(l1)+16))
cT=eM*base.I64_extend_i32_s(g-bW)
aR=dV+base.I32_wrap_i64(int64(uint64(cT+cT>>63+32768)>>16))
goto i
ao:dS=int32(*_u8(a,uint32(l1)+13))
if dS!=0{goto aO
}
goto ap
aP:ad=J
goto aQ
aS:bT=aO+1
if bT!=ad{aN=aN+20
aO=bT
goto aR
}
K=ad
goto p
q:aQ=l1+bX*20
dW= *_i32(a,uint32(aQ)+40)
eN=int64(*_i32(a,uint32(aQ)+44))
dX= *_i32(a,uint32(aQ)+36)
cU=eN*base.I64_extend_i32_s(g-dX)
aR=dW+base.I32_wrap_i64(int64(uint64(cU+cU>>63+32768)>>16))
goto i
aV: *_i32(a,uint32(l1)+24)=ae
bX=ae
goto q
aT:ae=K
aP=K*20+l1+36
aW:dU= *_i32(a,uint32(aP))
if dU<=g{goto aV
}
bU=ae-1
if bU!=0{ae=bU
aP=aP-20
goto aW
}
goto aU
aX:L= *_i32(a,uint32(l1)+24)
aS=bY-1
if uint32(aS)<uint32(L){goto aY
}
ag=aS
aZ:if uint32(aS)<=uint32(L){N=ag
goto r
}
aT=L*20+l1+56
aU=L
a0:d1= *_i32(a,uint32(aT))
if d1<=h{goto a1
}
N=aU
r:if N!=0{goto a2
}
a3:b1=0
*_i32(a,uint32(l1)+24)=b1
b2= *_i32(a,uint32(l1)+36)
if b2<=h{b3=b1
goto s
}
d3= *_i32(a,uint32(l1)+40)
eW=int64(*_i32(a,uint32(l1)+16))
c4=eW*base.I64_extend_i32_s(h-b2)
aX=d3+base.I32_wrap_i64(int64(uint64(c4+c4>>63+32768)>>16))
goto j
aq:d0=int32(*_u8(a,uint32(l1)+13))
if d0!=0{goto aX
}
goto ar
aY:ag=L
goto aZ
a1:bZ=aU+1
if bZ!=ag{aT=aT+20
aU=bZ
goto a0
}
N=ag
goto r
s:aW=l1+b3*20
d4= *_i32(a,uint32(aW)+40)
eX=int64(*_i32(a,uint32(aW)+44))
d5= *_i32(a,uint32(aW)+36)
c5=eX*base.I64_extend_i32_s(h-d5)
aX=d4+base.I32_wrap_i64(int64(uint64(c5+c5>>63+32768)>>16))
goto j
a4: *_i32(a,uint32(l1)+24)=ah
b3=ah
goto s
a2:ah=N
aV=N*20+l1+36
a5:d2= *_i32(a,uint32(aV))
if d2<=h{goto a4
}
b0=ah-1
if b0!=0{ah=b0
aV=aV-20
goto a5
}
goto a3
B:d=l0+3876
goto C
a6:O= *_i32(a,uint32(d)+24)
aY=b5-1
if uint32(aY)<uint32(O){goto a7
}
aj=aY
a8:if uint32(aY)<=uint32(O){P=aj
goto t
}
aZ=O*20+d+56
a0=O
a9:eb= *_i32(a,uint32(aZ))
if eb<=i{goto ba
}
P=a0
t:if P!=0{goto bb
}
bc:b8=0
*_i32(a,uint32(d)+24)=b8
b9= *_i32(a,uint32(d)+36)
if b9<=i{ca=b8
goto u
}
ed= *_i32(a,uint32(d)+40)
e7=int64(*_i32(a,uint32(d)+16))
dg=e7*base.I64_extend_i32_s(i-b9)
a3=ed+base.I32_wrap_i64(int64(uint64(dg+dg>>63+32768)>>16))
goto f
D:ea=int32(*_u8(a,uint32(d)+13))
if ea!=0{goto a6
}
goto E
a7:aj=O
goto a8
ba:b6=a0+1
if b6!=aj{aZ=aZ+20
a0=b6
goto a9
}
P=aj
goto t
u:a2=d+ca*20
ee= *_i32(a,uint32(a2)+40)
e8=int64(*_i32(a,uint32(a2)+44))
ef= *_i32(a,uint32(a2)+36)
dh=e8*base.I64_extend_i32_s(i-ef)
a3=ee+base.I32_wrap_i64(int64(uint64(dh+dh>>63+32768)>>16))
goto f
bd: *_i32(a,uint32(d)+24)=ak
ca=ak
goto u
bb:ak=P
a1=P*20+d+36
be:ec= *_i32(a,uint32(a1))
if ec<=i{goto bd
}
b7=ak-1
if b7!=0{ak=b7
a1=a1-20
goto be
}
goto bc
F:ej= *_i32(a,uint32(l0)+uint32(_consts[60]))
if cb==ej{goto e
}
goto G
H: *_i64(a,uint32(l2))=base.I64_extend_i32_u(D)|base.I64_extend_i32_u(E)<<32
goto I
}
func Fn32920(m*base.Module,l0 int32,l1 int32,l2 float64,l3 float64,l4 int32,l5 int32)int32{base.Wasm_trap_unreachable()
for{}
}
func Fn33608(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var fB,fC,fD,au,fE,fF,b,c,fG,V,fH,b6,e,f,fI,b7 int32
var bc,b8,fJ,fK,b9,ca,cb,cc,fL,fM,bd,fN,fO,fP,fQ,fR int32
var fS,fT,fU,cd,fV,fW,fX,fY,ce,fZ,f0,f1,cf,cg,ch,ci int32
var cj,f2,aG,f3,ck,f4,f5,f6,f7,f8,f9,cl,ga,gb,cm,gc int32
var gd,ge,gf,gg,cn,co,be,J,cp,cq,cr,aH,cs,aI,ct,d int32
var gh,bf,gi,aJ,cu,cv,gj,z,gk,gl,cw,aK,aL,bg,aM,gm int32
var bh,gn,aN,cx,cy,bi,cz,cA,cB,cC,cD,cE,W,gp,gq,bj int32
var gr,X,gs,cF,bk,aO,bl,cG,cH,cI,bm,cJ,bn,bo,gt,gu int32
var gv,gw,gx,bp,cK,gy,Y,gz,cL,bq,aP,cM,cN,br,cO,bs int32
var cP,bt,bu,gA,gB,gC,gD,gE,gF,gG,gH,cQ,cR,cS,cT,bv int32
var cU,cV,aQ,cW,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT int32
var gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,Z,g4,g5,g6,g7,g8 int32
var bw,cX,cY,g9,cZ,c0,ha,c1,aR,bx,c2,c3,hb,by,c4,hc int32
var bz,bA,hd,bB,K,c5,av,c6,aa,bC,he,c7,c8,ab,c9,hf int32
var aS,A,da,hg,db,dc,aw,hh,dd,aT,de,df,g,hi,bD,bE int32
var hj,bF,dg,h,dh,di,dj,L,dk,ac,hk,dl,dm,ad,dn,do int32
var dp,hl,aU,B,dq,hm,dr,ds,ax,hn,dt,aV,du,dv,i,ho int32
var bG,bH,hp,bI,dw,j,dx,dy,dz,N,dA,ae,hq,dB,dC,af int32
var dD,dE,dF,hr,aW,C,dG,hs,dH,dI,ay,ht,dJ,aX,dK,dL int32
var k,hu,bJ,bK,hv,bL,dM,l,dN,dO,dP,O,dQ,ag,hw,dR int32
var dS,ah,dT,dU,dV,hx,aY,D,dW,hy,dX,dY,az,hz,dZ,aZ int32
var d0,d1,n,hA,bM,bN,hB,bO,d2,o,d3,d4,d5,P,d6,ai int32
var hC,d7,d8,aj,d9,ea,eb,hD,a0,E,ec,hE,ed,ee,aA,hF int32
var ef,a1,eg,eh,p,hG,bP,bQ,hH,bR,ei,q,ej,ek,el,Q int32
var em,ak,hI,en,eo,al,ep,eq,er,hJ,a2,F,es,hK,et,eu int32
var aB,hL,ev,a3,ew,ex,r,hM,bS,bT,hN,bU,ey,s,ez,eA int32
var eB,R,eC,am,hO,eD,eE,an,eF,eG,eH,hP,a4,G,eI,hQ int32
var eJ,eK,aC,hR,eL,a5,eM,eN,t,hS,bV,bW,hT,bX,eO,u int32
var eP,eQ,eR,S,eS,ao,hU,eT,eU,ap,eV,eW,eX,hV,a6,H int32
var eY,hW,eZ,e0,aD,hX,e1,a7,e2,e3,v,hY,bY,bZ,hZ,b0 int32
var e4,w,e5,e6,e7,T,e8,aq,h0,e9,fa,ar,fb,fc,fd,h1 int32
var a8,I,fe,h2,ff,fg,aE,h3,fh,a9,fi,fj,x,h4,b1,b2 int32
var h5,b3,fk,y,fl,fm,fn,U,fo,b4,h6,fp,fq,as,fr,fs int32
var ft,h7,ba,at,fu,h8,fv,fw,aF,h9,fx,b5,fy,fz,ia,ib int32
var ic,id,ie,ig,ih,ii,ij,ik,il,fA,im int32
var bb,in,io,ip,iq,ir,is,it,iu,iv,iw int64
_,_,_,_,_,_,_,_,_=fV,gp,gt,gw,gA,gD,gF,ia,ic
fB=m.G0
fC=m.G4
if fB-fC<65536{goto R
}
fD=m.G0
m.G0=fD-32
au=Fn34278(m,840)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if au!=0{goto S
}
T:fA=0
U:im=m.G0
m.G0=im+32
return fA
R:base.Wasm_trap_unreachable()
for{}
a:return 0
S:fF=m.G0
b=fF-160
m.G0=b
c=Fn32060(m,au)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
*_i32(a,uint32(c))=25885452
V=Fn34402(m,c+76,l0)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
b6=0
*_i32(a,uint32(c)+836)=b6
e=2
*_u16(a,uint32(c)+748)=uint16(e)
f=26254004
*_i32(a,uint32(c)+744)=f
*_u16(a,uint32(c)+684)=uint16(e)
*_i32(a,uint32(c)+680)=f
*_i32(a,uint32(c)+676)=b6
*_u16(a,uint32(c)+616)=uint16(e)
*_i32(a,uint32(c)+612)=f
*_u16(a,uint32(c)+512)=uint16(e)
*_i32(a,uint32(c)+508)=f
*_u16(a,uint32(c)+448)=uint16(e)
*_i32(a,uint32(c)+444)=f
*_u16(a,uint32(c)+384)=uint16(e)
*_i32(a,uint32(c)+380)=f
*_u16(a,uint32(c)+320)=uint16(e)
*_i32(a,uint32(c)+316)=f
*_u16(a,uint32(c)+256)=uint16(e)
*_i32(a,uint32(c)+252)=f
*_u16(a,uint32(c)+192)=uint16(e)
*_i32(a,uint32(c)+188)=f
*_u16(a,uint32(c)+128)=uint16(e)
*_i32(a,uint32(c)+124)=f
bb=0
*_i64(a,uint32(c)+116)=bb
*_i64(a,uint32(c)+824)=bb
*_i64(a,uint32(c)+816)=bb
*_i64(a,uint32(c)+808)=bb
fI=int32(*_u8(a,uint32(V)+4))
switch fI{case 0:b7=9844351
goto n
case 1:goto V
case 2:goto W
default:}
base.Wasm_trap_unreachable()
for{}
k:fX=Fn33672(m,l0,l1)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
*_i32(a,uint32(c)+116)=fX
ce=0
fZ= *_i32(a,uint32(l1))
if ce<fZ{goto m
}
f0=int32(*_u8(a,uint32(l0)+4))
switch f0{case 0:ch=9844351
goto o
case 1:goto X
case 2:goto Y
default:}
base.Wasm_trap_unreachable()
for{}
p:b8=Fn37997(m,bc)
a=m.M
if b8==0{goto Z
}
cd=c+112
if b8<=3{goto aa
}
fW=0
*_u8(a,uint32(cd))=uint8(fW)
goto k
n:bc=b7
goto p
V:b7=V+14
goto n
W:bc=V+23
goto p
Z: *_i32(a,uint32(b)+156)=0
fJ=int32(*_u8(a,uint32(V)+4))
switch fJ{case 0:cb=9844351
goto q
case 1:goto ab
case 2:goto ac
default:}
base.Wasm_trap_unreachable()
for{}
r:Fn34443(m,b+88,cc,b+156)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
fM= *_i32(a,uint32(b)+88)
bd=c+112
fN=Fn35313(m,fM,bd,4,b+156)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP= *_i32(a,uint32(b)+156)
if fP<=0{goto ad
}
fR=0
*_u8(a,uint32(bd))=uint8(fR)
ae:fS=int32(*_u8(a,uint32(b)+96))
if fS==0{goto k
}
fT= *_i32(a,uint32(b)+88)
Fn34280(m,fT)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto k
q:cc=cb
goto r
ab:cb=V+19
goto q
ac:fK= *_i32(a,uint32(V)+28)
b9= *_i32(a,uint32(fK)+4)
if b9!=0{goto af
}
ca=9844351
ag:cc=ca
goto r
af:ca=b9
goto ag
ad:fQ=0
*_u8(a,uint32(fN+bd))=uint8(fQ)
goto ae
aa:fV=Fn37985(m,cd,bc)
a=m.M
goto k
m:m.G0=b+160
ii= *_i32(a,uint32(l1))
if ii<=0{goto ah
}
ij= *_i32(a,uint32(au))
ik= *_i32(a,uint32(ij)+4)
m.T0[ik].(func(*base.Module,int32))(m,au)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
goto T
s:cj=Fn35658(m,8926265,ci,l1)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
aG=Fn35660(m,cj,25885492,0,l1)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
ck=0
f4= *_i32(a,uint32(l1))
if f4<=ck{goto ai
}
be=ck
J=ce
aj:cp=c+508
cq=c+444
cr=c+380
aH=c+316
cs=c+252
aI=c+188
if be!=0{goto ak
}
ct=25885540
al: *_i32(a,uint32(b)+84)=ct
d=b+88
gh=8
*_u16(a,uint32(d)+4)=uint16(gh)
*_i32(a,uint32(d))=26254004
bf= *_i32(a,uint32(b+84))
if bf==0{goto am
}
aJ=Fn35766(m,bf)
a=m.M
cu=int32(*_u16(a,uint32(d)+4))
if aJ<=1023{goto an
}
*_i32(a,uint32(d)+8)=aJ
cv=cu| -32
ao: *_i32(a,uint32(d)+16)=bf
*_u16(a,uint32(d)+4)=uint16(cv)
*_i32(a,uint32(d)+12)=aJ+1
ap:gj=m.G0
z=gj+ -64
m.G0=z
gk= *_i32(a,uint32(l1))
if 0<gk{goto t
}
gl= *_i32(a,uint32(d)+8)
cw=int32(*_i16(a,uint32(d)+4))
if cw<0{goto aq
}
aK=cw>>5
ar:aL=aK&(aK>>31)
bg=aK-aL
aM=int32(*_i16(a,uint32(d)+4))
if aM&1!=0{W= -1
goto as
}
gm= *_i32(a,uint32(d)+16)
if aM&2!=0{goto at
}
bh=gm
au:gn= *_i32(a,uint32(d)+8)
if aM<0{goto av
}
aN=aM>>5
aw:if aL<aN{goto ax
}
cx=aN
ay:cy=0
if cy<=aL{goto az
}
bi=cy
aA:cz=aN-bi
if bg<cz{goto aB
}
cA=cz
aC:cB=0
if cB<=bg{goto aD
}
cC=cB
aE:cD=Fn35764(m,bh+bi<<1,cC,25885852,3)
a=m.M
if cD!=0{goto aF
}
cE= -1
aG:W=cE
as:if W<0{goto aH
}
gp=Fn35515(m,c+124,d,0)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
bj=0
gr=m.G0
X=gr-16
m.G0=X
gs= *_i32(a,uint32(d)+8)
cF=int32(*_u16(a,uint32(d)+4))
bk=base.I32_extend16_s(cF)
if bk<bj{goto aI
}
aO=bk>>5
aJ:if bj<aO{goto aK
}
bl=aO
aL:if cF&17==0{goto aM
}
aN:bn= -2
bo=b+94
u: *_i32(a,uint32(X)+12)=bo+bl<<1
gt=Fn35510(m,z,0,X+12,bn)
a=m.M
gu= *_i32(a,uint32(X)+12)
*_i32(a,uint32(X)+8)=gu
m.G0=X+16
Fn33601(m,z,c+680)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
gw=Fn35521(m,z)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
bp=W+3
cK=2147483647
gy=m.G0
Y=gy-16
m.G0=Y
gz= *_i32(a,uint32(d)+8)
cL=int32(*_u16(a,uint32(d)+4))
bq=base.I32_extend16_s(cL)
if bq<0{goto aO
}
aP=bq>>5
aP:if bp<aP{goto aQ
}
cM=aP
aR:cN=0
if cN<=bp{goto aS
}
br=cN
aT:if cL&17==0{goto aU
}
aV:bt= -2
bu=b+94
v: *_i32(a,uint32(Y)+12)=bu+br<<1
gA=Fn35510(m,z,0,Y+12,bt)
a=m.M
gB= *_i32(a,uint32(Y)+12)
*_i32(a,uint32(Y)+8)=gB
m.G0=Y+16
Fn33601(m,z,c+744)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD=Fn35521(m,z)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
t:m.G0=z- -64
gF=Fn35521(m,d)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
gH= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+44)=gH
if J==0{goto w
}
cQ=59
cR=int32(*_u16(a,uint32(J)))
if cR==cQ{cV=J
goto aW
}
cS=J
cT=cR
aX:if cT==0{goto aY
}
bv=cS+2
cU=int32(*_u16(a,uint32(bv)))
if cU!=cQ{cS=bv
cT=cU
goto aX
}
cV=bv
aW:aQ=cV
aZ:if aQ==0{goto w
}
cW=0
*_i32(a,uint32(b)+88)=cW
*_i32(a,uint32(b)+80)=J
Fn35513(m,aI,cW,b+80,(aQ-J)>>1)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
gJ= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+40)=gJ
*_i32(a,uint32(b)+76)=aQ+2
Fn35513(m,aH,1,b+76,-1)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
gL= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+36)=gL
Fn33598(m,aI,cs,b+88)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
Fn33598(m,aH,cr,b+88)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
Fn33599(m,aI,cq,b+88)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
Fn33599(m,aH,cp,b+88)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
gQ= *_i32(a,uint32(b)+88)
if gQ<=0{goto a0
}
w: *_i32(a,uint32(b)+72)=25885554
Fn35513(m,cq,1,b+72,-1)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
gS= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+32)=gS
*_i32(a,uint32(b)+68)=25885560
Fn35513(m,aI,1,b+68,-1)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+28)=gU
*_i32(a,uint32(b)+64)=25885584
Fn35513(m,cs,1,b- -64,-1)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
gW= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+24)=gW
*_i32(a,uint32(b)+60)=25885602
Fn35513(m,cp,1,b+60,-1)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
gY= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+20)=gY
*_i32(a,uint32(b)+56)=25885608
Fn35513(m,aH,1,b+56,-1)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
g0= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+16)=g0
*_i32(a,uint32(b)+52)=25885632
Fn35513(m,cr,1,b+52,-1)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+12)=g2
a0:Fn33600(m,c,l1)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
Z=Fn32906(m,l0,l1)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if Z!=0{goto a1
}
is= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(c)+604)=is
it= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(c)+596)=it
iu= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(c)+588)=iu
iv= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(c)+580)=iv
iw= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(c)+572)=iw
goto m
o:ci=ch
goto s
X:ch=l0+19
goto o
Y:f1= *_i32(a,uint32(l0)+28)
cf= *_i32(a,uint32(f1)+4)
if cf!=0{goto a2
}
cg=9844351
a3:ci=cg
goto s
a2:cg=cf
goto a3
ai:f5=Fn35659(m,aG,25885504,b+88,l1)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7= *_i32(a,uint32(b)+88)
f8=Fn35659(m,aG,25885514,b+88,l1)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
cl= *_i32(a,uint32(b)+88)
if 0<cl{goto a4
}
a5:if 0<f7{goto a6
}
cm=0
a7:gc=Fn35659(m,aG,25885528,b+88,l1)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
ge= *_i32(a,uint32(b)+88)
Fn35641(m,aG)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
Fn35641(m,cj)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
cn=0
if cn<ge{goto a8
}
co=cn
a9:be=cm
J=co
goto aj
a4: *_i32(a,uint32(b)+152)=f8
Fn35513(m,c+612,1,b+152,cl)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
gb= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+48)=gb
goto a5
a6:cm=f5
goto a7
a8:co=gc
goto a9
ak:ct=be
goto al
am:gi=2
*_u16(a,uint32(d)+4)=uint16(gi)
goto ap
an:cv=cu&31|aJ<<5
goto ao
aq:aK=gl
goto ar
at:bh=b+94
goto au
av:aN=gn
goto aw
ax:cx=aL
goto ay
az:bi=cx
goto aA
aB:cA=bg
goto aC
aD:cC=cA
goto aE
aF:cE=(cD-bh)>>1
goto aG
aH: *_i32(a,uint32(l1))=1
goto t
aI:aO=gs
goto aJ
aK:bl=bj
goto aL
aM:cG=aO-bl
if W<cG{goto ba
}
cH=cG
bb:cI=0
if cI<=W{goto bc
}
bm=cI
bd:if bk&2!=0{goto be
}
cJ= *_i32(a,uint32(d)+16)
if cJ!=0{bn=bm
bo=cJ
goto u
}
goto aN
ba:cH=W
goto bb
bc:bm=cH
goto bd
be:bn=bm
bo=b+94
goto u
aO:aP=gz
goto aP
aQ:cM=bp
goto aR
aS:br=cM
goto aT
aU:cO=aP-br
if cK<cO{goto bf
}
bs=cO
bg:if bq&2!=0{goto bh
}
cP= *_i32(a,uint32(d)+16)
if cP!=0{bt=bs
bu=cP
goto v
}
goto aV
bf:bs=cK
goto bg
bh:bt=bs
bu=b+94
goto v
aY:aQ=0
goto aZ
a1:g5=int32(*_i8(a,uint32(Z)+72))
if g5==0{goto bi
}
bj:in= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(c)+604)=in
io= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(c)+596)=io
ip= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(c)+588)=ip
iq= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(c)+580)=iq
ir= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(c)+572)=ir
bk:ie= *_i32(a,uint32(Z))
ig= *_i32(a,uint32(ie)+4)
m.T0[ig].(func(*base.Module,int32))(m,Z)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
goto m
bi:g6= *_i32(a,uint32(Z))
g7= *_i32(a,uint32(g6)+12)
m.T0[g7].(func(*base.Module,int32,int32))(m,b+88,Z)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
bw=b+88
cX=0
cY=2147483647
g9= *_i32(a,uint32(bw)+16)
cZ=int32(*_u16(a,uint32(bw)+4))
if cZ&2!=0{goto bl
}
c0=g9
bm:ha= *_i32(a,uint32(bw)+8)
c1=base.I32_extend16_s(cZ)
if c1<0{goto bn
}
aR=c1>>5
bo:if cX<aR{goto bp
}
bx=aR
bq:c2=aR-bx
if cY<c2{goto br
}
c3=c2
bs:hb=Fn35775(m,c0+bx<<1,c3)
a=m.M
if hb==10{goto bt
}
ic=Fn35521(m,b+88)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
goto bj
bl:c0=b+94
goto bm
bn:aR=ha
goto bo
bp:bx=cX
goto bq
br:c3=cY
goto bs
bt:by=b+88
c4=0
hc= *_i32(a,uint32(by)+8)
bz=int32(*_i16(a,uint32(by)+4))
if bz<c4{goto bu
}
bA=bz>>5
bv:if uint32(bA)<=uint32(c4){av=65535
goto l
}
hd= *_i32(a,uint32(by)+16)
if bz&2!=0{goto bw
}
bB=hd
bx:K=int32(*_u16(a,uint32(bB+0)))
if K&63488!=55296{av=K
goto l
}
if K&1024==0{goto by
}
av=K
l:c6=av
bz: *_i32(a,uint32(c)+572)=c6
aa=b+88
bC=0
he= *_i32(a,uint32(aa)+8)
c7=int32(*_u16(a,uint32(aa)+4))
c8=base.I32_extend16_s(c7)
if c8<bC{goto bA
}
ab=c8>>5
bB:if bC<ab{goto bC
}
c9=ab
bD:hf= *_i32(a,uint32(aa)+16)
if c7&2!=0{goto bE
}
aS=hf
bF:A=c9
da=2
bG:if A<ab{goto bH
}
if 0<=ab{g=A
goto x
}
db=int32(*_u16(a,uint32(aS+A<<1)))
if db==0{g=A
goto x
}
dc=db
bI:aw=A+1
if dc&64512!=55296{aT=aw
goto y
}
if aw==ab{aT=aw
goto y
}
hh=int32(*_u16(a,uint32(aS+aw<<1)))
if hh&64512==56320{goto bJ
}
dd=aw
bK:aT=dd
y:de=1
df=da-de
if de<df{A=aT
da=df
goto bG
}
g=aT
x:hi= *_i32(a,uint32(aa)+8)
bD=int32(*_i16(a,uint32(aa)+4))
if bD<0{goto bL
}
bE=bD>>5
bM:if uint32(bE)<=uint32(g){L=65535
goto b
}
hj= *_i32(a,uint32(aa)+16)
if bD&2!=0{goto bN
}
bF=hj
bO:dg=bF+g<<1
h=int32(*_u16(a,uint32(dg)))
if h&63488!=55296{L=h
goto b
}
if h&1024==0{goto bP
}
if g<=0{L=h
goto b
}
dj=int32(*_u16(a,uint32(dg-2)))
if dj&64512!=55296{L=h
goto b
}
L=h+dj<<10-56613888
b:dk=L
bQ: *_i32(a,uint32(c)+576)=dk
ac=b+88
hk= *_i32(a,uint32(ac)+8)
dl=int32(*_u16(a,uint32(ac)+4))
dm=base.I32_extend16_s(dl)
if dm<0{goto bR
}
ad=dm>>5
bS:if g<ad{goto bT
}
dn=ad
bU:do=0
if do<=g{goto bV
}
dp=do
bW:hl= *_i32(a,uint32(ac)+16)
if dl&2!=0{goto bX
}
aU=hl
bY:B=dp
dq=2
bZ:if B<ad{goto b0
}
if 0<=ad{i=B
goto z
}
dr=int32(*_u16(a,uint32(aU+B<<1)))
if dr==0{i=B
goto z
}
ds=dr
b1:ax=B+1
if ds&64512!=55296{aV=ax
goto A
}
if ax==ad{aV=ax
goto A
}
hn=int32(*_u16(a,uint32(aU+ax<<1)))
if hn&64512==56320{goto b2
}
dt=ax
b3:aV=dt
A:du=1
dv=dq-du
if du<dv{B=aV
dq=dv
goto bZ
}
i=aV
z:ho= *_i32(a,uint32(ac)+8)
bG=int32(*_i16(a,uint32(ac)+4))
if bG<0{goto b4
}
bH=bG>>5
b5:if uint32(bH)<=uint32(i){N=65535
goto c
}
hp= *_i32(a,uint32(ac)+16)
if bG&2!=0{goto b6
}
bI=hp
b7:dw=bI+i<<1
j=int32(*_u16(a,uint32(dw)))
if j&63488!=55296{N=j
goto c
}
if j&1024==0{goto b8
}
if i<=0{N=j
goto c
}
dz=int32(*_u16(a,uint32(dw-2)))
if dz&64512!=55296{N=j
goto c
}
N=j+dz<<10-56613888
c:dA=N
b9: *_i32(a,uint32(c)+580)=dA
ae=b+88
hq= *_i32(a,uint32(ae)+8)
dB=int32(*_u16(a,uint32(ae)+4))
dC=base.I32_extend16_s(dB)
if dC<0{goto ca
}
af=dC>>5
cb:if i<af{goto cc
}
dD=af
cd:dE=0
if dE<=i{goto ce
}
dF=dE
cf:hr= *_i32(a,uint32(ae)+16)
if dB&2!=0{goto cg
}
aW=hr
ch:C=dF
dG=2
ci:if C<af{goto cj
}
if 0<=af{k=C
goto B
}
dH=int32(*_u16(a,uint32(aW+C<<1)))
if dH==0{k=C
goto B
}
dI=dH
ck:ay=C+1
if dI&64512!=55296{aX=ay
goto C
}
if ay==af{aX=ay
goto C
}
ht=int32(*_u16(a,uint32(aW+ay<<1)))
if ht&64512==56320{goto cl
}
dJ=ay
cm:aX=dJ
C:dK=1
dL=dG-dK
if dK<dL{C=aX
dG=dL
goto ci
}
k=aX
B:hu= *_i32(a,uint32(ae)+8)
bJ=int32(*_i16(a,uint32(ae)+4))
if bJ<0{goto cn
}
bK=bJ>>5
co:if uint32(bK)<=uint32(k){O=65535
goto d
}
hv= *_i32(a,uint32(ae)+16)
if bJ&2!=0{goto cp
}
bL=hv
cq:dM=bL+k<<1
l=int32(*_u16(a,uint32(dM)))
if l&63488!=55296{O=l
goto d
}
if l&1024==0{goto cr
}
if k<=0{O=l
goto d
}
dP=int32(*_u16(a,uint32(dM-2)))
if dP&64512!=55296{O=l
goto d
}
O=l+dP<<10-56613888
d:dQ=O
cs: *_i32(a,uint32(c)+584)=dQ
ag=b+88
hw= *_i32(a,uint32(ag)+8)
dR=int32(*_u16(a,uint32(ag)+4))
dS=base.I32_extend16_s(dR)
if dS<0{goto ct
}
ah=dS>>5
cu:if k<ah{goto cv
}
dT=ah
cw:dU=0
if dU<=k{goto cx
}
dV=dU
cy:hx= *_i32(a,uint32(ag)+16)
if dR&2!=0{goto cz
}
aY=hx
cA:D=dV
dW=2
cB:if D<ah{goto cC
}
if 0<=ah{n=D
goto D
}
dX=int32(*_u16(a,uint32(aY+D<<1)))
if dX==0{n=D
goto D
}
dY=dX
cD:az=D+1
if dY&64512!=55296{aZ=az
goto E
}
if az==ah{aZ=az
goto E
}
hz=int32(*_u16(a,uint32(aY+az<<1)))
if hz&64512==56320{goto cE
}
dZ=az
cF:aZ=dZ
E:d0=1
d1=dW-d0
if d0<d1{D=aZ
dW=d1
goto cB
}
n=aZ
D:hA= *_i32(a,uint32(ag)+8)
bM=int32(*_i16(a,uint32(ag)+4))
if bM<0{goto cG
}
bN=bM>>5
cH:if uint32(bN)<=uint32(n){P=65535
goto e
}
hB= *_i32(a,uint32(ag)+16)
if bM&2!=0{goto cI
}
bO=hB
cJ:d2=bO+n<<1
o=int32(*_u16(a,uint32(d2)))
if o&63488!=55296{P=o
goto e
}
if o&1024==0{goto cK
}
if n<=0{P=o
goto e
}
d5=int32(*_u16(a,uint32(d2-2)))
if d5&64512!=55296{P=o
goto e
}
P=o+d5<<10-56613888
e:d6=P
cL: *_i32(a,uint32(c)+588)=d6
ai=b+88
hC= *_i32(a,uint32(ai)+8)
d7=int32(*_u16(a,uint32(ai)+4))
d8=base.I32_extend16_s(d7)
if d8<0{goto cM
}
aj=d8>>5
cN:if n<aj{goto cO
}
d9=aj
cP:ea=0
if ea<=n{goto cQ
}
eb=ea
cR:hD= *_i32(a,uint32(ai)+16)
if d7&2!=0{goto cS
}
a0=hD
cT:E=eb
ec=2
cU:if E<aj{goto cV
}
if 0<=aj{p=E
goto F
}
ed=int32(*_u16(a,uint32(a0+E<<1)))
if ed==0{p=E
goto F
}
ee=ed
cW:aA=E+1
if ee&64512!=55296{a1=aA
goto G
}
if aA==aj{a1=aA
goto G
}
hF=int32(*_u16(a,uint32(a0+aA<<1)))
if hF&64512==56320{goto cX
}
ef=aA
cY:a1=ef
G:eg=1
eh=ec-eg
if eg<eh{E=a1
ec=eh
goto cU
}
p=a1
F:hG= *_i32(a,uint32(ai)+8)
bP=int32(*_i16(a,uint32(ai)+4))
if bP<0{goto cZ
}
bQ=bP>>5
c0:if uint32(bQ)<=uint32(p){Q=65535
goto f
}
hH= *_i32(a,uint32(ai)+16)
if bP&2!=0{goto c1
}
bR=hH
c2:ei=bR+p<<1
q=int32(*_u16(a,uint32(ei)))
if q&63488!=55296{Q=q
goto f
}
if q&1024==0{goto c3
}
if p<=0{Q=q
goto f
}
el=int32(*_u16(a,uint32(ei-2)))
if el&64512!=55296{Q=q
goto f
}
Q=q+el<<10-56613888
f:em=Q
c4: *_i32(a,uint32(c)+592)=em
ak=b+88
hI= *_i32(a,uint32(ak)+8)
en=int32(*_u16(a,uint32(ak)+4))
eo=base.I32_extend16_s(en)
if eo<0{goto c5
}
al=eo>>5
c6:if p<al{goto c7
}
ep=al
c8:eq=0
if eq<=p{goto c9
}
er=eq
da:hJ= *_i32(a,uint32(ak)+16)
if en&2!=0{goto db
}
a2=hJ
dc:F=er
es=2
dd:if F<al{goto de
}
if 0<=al{r=F
goto H
}
et=int32(*_u16(a,uint32(a2+F<<1)))
if et==0{r=F
goto H
}
eu=et
df:aB=F+1
if eu&64512!=55296{a3=aB
goto I
}
if aB==al{a3=aB
goto I
}
hL=int32(*_u16(a,uint32(a2+aB<<1)))
if hL&64512==56320{goto dg
}
ev=aB
dh:a3=ev
I:ew=1
ex=es-ew
if ew<ex{F=a3
es=ex
goto dd
}
r=a3
H:hM= *_i32(a,uint32(ak)+8)
bS=int32(*_i16(a,uint32(ak)+4))
if bS<0{goto di
}
bT=bS>>5
dj:if uint32(bT)<=uint32(r){R=65535
goto g
}
hN= *_i32(a,uint32(ak)+16)
if bS&2!=0{goto dk
}
bU=hN
dl:ey=bU+r<<1
s=int32(*_u16(a,uint32(ey)))
if s&63488!=55296{R=s
goto g
}
if s&1024==0{goto dm
}
if r<=0{R=s
goto g
}
eB=int32(*_u16(a,uint32(ey-2)))
if eB&64512!=55296{R=s
goto g
}
R=s+eB<<10-56613888
g:eC=R
dn: *_i32(a,uint32(c)+596)=eC
am=b+88
hO= *_i32(a,uint32(am)+8)
eD=int32(*_u16(a,uint32(am)+4))
eE=base.I32_extend16_s(eD)
if eE<0{goto do
}
an=eE>>5
dp:if r<an{goto dq
}
eF=an
dr:eG=0
if eG<=r{goto ds
}
eH=eG
dt:hP= *_i32(a,uint32(am)+16)
if eD&2!=0{goto du
}
a4=hP
dv:G=eH
eI=2
dw:if G<an{goto dx
}
if 0<=an{t=G
goto J
}
eJ=int32(*_u16(a,uint32(a4+G<<1)))
if eJ==0{t=G
goto J
}
eK=eJ
dy:aC=G+1
if eK&64512!=55296{a5=aC
goto K
}
if aC==an{a5=aC
goto K
}
hR=int32(*_u16(a,uint32(a4+aC<<1)))
if hR&64512==56320{goto dz
}
eL=aC
dA:a5=eL
K:eM=1
eN=eI-eM
if eM<eN{G=a5
eI=eN
goto dw
}
t=a5
J:hS= *_i32(a,uint32(am)+8)
bV=int32(*_i16(a,uint32(am)+4))
if bV<0{goto dB
}
bW=bV>>5
dC:if uint32(bW)<=uint32(t){S=65535
goto h
}
hT= *_i32(a,uint32(am)+16)
if bV&2!=0{goto dD
}
bX=hT
dE:eO=bX+t<<1
u=int32(*_u16(a,uint32(eO)))
if u&63488!=55296{S=u
goto h
}
if u&1024==0{goto dF
}
if t<=0{S=u
goto h
}
eR=int32(*_u16(a,uint32(eO-2)))
if eR&64512!=55296{S=u
goto h
}
S=u+eR<<10-56613888
h:eS=S
dG: *_i32(a,uint32(c)+600)=eS
ao=b+88
hU= *_i32(a,uint32(ao)+8)
eT=int32(*_u16(a,uint32(ao)+4))
eU=base.I32_extend16_s(eT)
if eU<0{goto dH
}
ap=eU>>5
dI:if t<ap{goto dJ
}
eV=ap
dK:eW=0
if eW<=t{goto dL
}
eX=eW
dM:hV= *_i32(a,uint32(ao)+16)
if eT&2!=0{goto dN
}
a6=hV
dO:H=eX
eY=2
dP:if H<ap{goto dQ
}
if 0<=ap{v=H
goto L
}
eZ=int32(*_u16(a,uint32(a6+H<<1)))
if eZ==0{v=H
goto L
}
e0=eZ
dR:aD=H+1
if e0&64512!=55296{a7=aD
goto M
}
if aD==ap{a7=aD
goto M
}
hX=int32(*_u16(a,uint32(a6+aD<<1)))
if hX&64512==56320{goto dS
}
e1=aD
dT:a7=e1
M:e2=1
e3=eY-e2
if e2<e3{H=a7
eY=e3
goto dP
}
v=a7
L:hY= *_i32(a,uint32(ao)+8)
bY=int32(*_i16(a,uint32(ao)+4))
if bY<0{goto dU
}
bZ=bY>>5
dV:if uint32(bZ)<=uint32(v){T=65535
goto i
}
hZ= *_i32(a,uint32(ao)+16)
if bY&2!=0{goto dW
}
b0=hZ
dX:e4=b0+v<<1
w=int32(*_u16(a,uint32(e4)))
if w&63488!=55296{T=w
goto i
}
if w&1024==0{goto dY
}
if v<=0{T=w
goto i
}
e7=int32(*_u16(a,uint32(e4-2)))
if e7&64512!=55296{T=w
goto i
}
T=w+e7<<10-56613888
i:e8=T
dZ: *_i32(a,uint32(c)+604)=e8
aq=b+88
h0= *_i32(a,uint32(aq)+8)
e9=int32(*_u16(a,uint32(aq)+4))
fa=base.I32_extend16_s(e9)
if fa<0{goto d0
}
ar=fa>>5
d1:if v<ar{goto d2
}
fb=ar
d3:fc=0
if fc<=v{goto d4
}
fd=fc
d5:h1= *_i32(a,uint32(aq)+16)
if e9&2!=0{goto d6
}
a8=h1
d7:I=fd
fe=2
d8:if I<ar{goto d9
}
if 0<=ar{x=I
goto N
}
ff=int32(*_u16(a,uint32(a8+I<<1)))
if ff==0{x=I
goto N
}
fg=ff
ea:aE=I+1
if fg&64512!=55296{a9=aE
goto O
}
if aE==ar{a9=aE
goto O
}
h3=int32(*_u16(a,uint32(a8+aE<<1)))
if h3&64512==56320{goto eb
}
fh=aE
ec:a9=fh
O:fi=1
fj=fe-fi
if fi<fj{I=a9
fe=fj
goto d8
}
x=a9
N:h4= *_i32(a,uint32(aq)+8)
b1=int32(*_i16(a,uint32(aq)+4))
if b1<0{goto ed
}
b2=b1>>5
ee:if uint32(b2)<=uint32(x){U=65535
goto j
}
h5= *_i32(a,uint32(aq)+16)
if b1&2!=0{goto ef
}
b3=h5
eg:fk=b3+x<<1
y=int32(*_u16(a,uint32(fk)))
if y&63488!=55296{U=y
goto j
}
if y&1024==0{goto eh
}
if x<=0{U=y
goto j
}
fn=int32(*_u16(a,uint32(fk-2)))
if fn&64512!=55296{U=y
goto j
}
U=y+fn<<10-56613888
j:fo=U
ei: *_i32(a,uint32(c)+608)=fo
b4=b+88
h6= *_i32(a,uint32(b4)+8)
fp=int32(*_u16(a,uint32(b4)+4))
fq=base.I32_extend16_s(fp)
if fq<0{goto ej
}
as=fq>>5
ek:if x<as{goto el
}
fr=as
em:fs=0
if fs<=x{goto en
}
ft=fs
eo:h7= *_i32(a,uint32(b4)+16)
if fp&2!=0{goto ep
}
ba=h7
eq:at=ft
fu=2
er:if at<as{goto es
}
if 0<=as{goto P
}
fv=int32(*_u16(a,uint32(ba+at<<1)))
if fv==0{goto P
}
fw=fv
et:aF=at+1
if fw&64512!=55296{b5=aF
goto Q
}
if aF==as{b5=aF
goto Q
}
h9=int32(*_u16(a,uint32(ba+aF<<1)))
if h9&64512==56320{goto eu
}
fx=aF
ev:b5=fx
Q:fy=1
fz=fu-fy
if fy<fz{at=b5
fu=fz
goto er
}
P:ia=Fn35521(m,b+88)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
goto bk
bu:bA=hc
goto bv
bw:bB=b+94
goto bx
by:if 1==bA{av=K
goto l
}
c5=int32(*_u16(a,uint32(bB+2)))
if c5&64512!=56320{av=K
goto l
}
c6=K<<10+c5-56613888
goto bz
bA:ab=he
goto bB
bC:c9=bC
goto bD
bE:aS=b+94
goto bF
bH:hg=int32(*_u16(a,uint32(aS+A<<1)))
dc=hg
goto bI
bJ:dd=A+2
goto bK
bL:bE=hi
goto bM
bN:bF=b+94
goto bO
bP:dh=g+1
if dh==bE{L=h
goto b
}
di=int32(*_u16(a,uint32(bF+dh<<1)))
if di&64512!=56320{L=h
goto b
}
dk=h<<10+di-56613888
goto bQ
bR:ad=hk
goto bS
bT:dn=g
goto bU
bV:dp=dn
goto bW
bX:aU=b+94
goto bY
b0:hm=int32(*_u16(a,uint32(aU+B<<1)))
ds=hm
goto b1
b2:dt=B+2
goto b3
b4:bH=ho
goto b5
b6:bI=b+94
goto b7
b8:dx=i+1
if dx==bH{N=j
goto c
}
dy=int32(*_u16(a,uint32(bI+dx<<1)))
if dy&64512!=56320{N=j
goto c
}
dA=j<<10+dy-56613888
goto b9
ca:af=hq
goto cb
cc:dD=i
goto cd
ce:dF=dD
goto cf
cg:aW=b+94
goto ch
cj:hs=int32(*_u16(a,uint32(aW+C<<1)))
dI=hs
goto ck
cl:dJ=C+2
goto cm
cn:bK=hu
goto co
cp:bL=b+94
goto cq
cr:dN=k+1
if dN==bK{O=l
goto d
}
dO=int32(*_u16(a,uint32(bL+dN<<1)))
if dO&64512!=56320{O=l
goto d
}
dQ=l<<10+dO-56613888
goto cs
ct:ah=hw
goto cu
cv:dT=k
goto cw
cx:dV=dT
goto cy
cz:aY=b+94
goto cA
cC:hy=int32(*_u16(a,uint32(aY+D<<1)))
dY=hy
goto cD
cE:dZ=D+2
goto cF
cG:bN=hA
goto cH
cI:bO=b+94
goto cJ
cK:d3=n+1
if d3==bN{P=o
goto e
}
d4=int32(*_u16(a,uint32(bO+d3<<1)))
if d4&64512!=56320{P=o
goto e
}
d6=o<<10+d4-56613888
goto cL
cM:aj=hC
goto cN
cO:d9=n
goto cP
cQ:eb=d9
goto cR
cS:a0=b+94
goto cT
cV:hE=int32(*_u16(a,uint32(a0+E<<1)))
ee=hE
goto cW
cX:ef=E+2
goto cY
cZ:bQ=hG
goto c0
c1:bR=b+94
goto c2
c3:ej=p+1
if ej==bQ{Q=q
goto f
}
ek=int32(*_u16(a,uint32(bR+ej<<1)))
if ek&64512!=56320{Q=q
goto f
}
em=q<<10+ek-56613888
goto c4
c5:al=hI
goto c6
c7:ep=p
goto c8
c9:er=ep
goto da
db:a2=b+94
goto dc
de:hK=int32(*_u16(a,uint32(a2+F<<1)))
eu=hK
goto df
dg:ev=F+2
goto dh
di:bT=hM
goto dj
dk:bU=b+94
goto dl
dm:ez=r+1
if ez==bT{R=s
goto g
}
eA=int32(*_u16(a,uint32(bU+ez<<1)))
if eA&64512!=56320{R=s
goto g
}
eC=s<<10+eA-56613888
goto dn
do:an=hO
goto dp
dq:eF=r
goto dr
ds:eH=eF
goto dt
du:a4=b+94
goto dv
dx:hQ=int32(*_u16(a,uint32(a4+G<<1)))
eK=hQ
goto dy
dz:eL=G+2
goto dA
dB:bW=hS
goto dC
dD:bX=b+94
goto dE
dF:eP=t+1
if eP==bW{S=u
goto h
}
eQ=int32(*_u16(a,uint32(bX+eP<<1)))
if eQ&64512!=56320{S=u
goto h
}
eS=u<<10+eQ-56613888
goto dG
dH:ap=hU
goto dI
dJ:eV=t
goto dK
dL:eX=eV
goto dM
dN:a6=b+94
goto dO
dQ:hW=int32(*_u16(a,uint32(a6+H<<1)))
e0=hW
goto dR
dS:e1=H+2
goto dT
dU:bZ=hY
goto dV
dW:b0=b+94
goto dX
dY:e5=v+1
if e5==bZ{T=w
goto i
}
e6=int32(*_u16(a,uint32(b0+e5<<1)))
if e6&64512!=56320{T=w
goto i
}
e8=w<<10+e6-56613888
goto dZ
d0:ar=h0
goto d1
d2:fb=v
goto d3
d4:fd=fb
goto d5
d6:a8=b+94
goto d7
d9:h2=int32(*_u16(a,uint32(a8+I<<1)))
fg=h2
goto ea
eb:fh=I+2
goto ec
ed:b2=h4
goto ee
ef:b3=b+94
goto eg
eh:fl=x+1
if fl==b2{U=y
goto j
}
fm=int32(*_u16(a,uint32(b3+fl<<1)))
if fm&64512!=56320{U=y
goto j
}
fo=y<<10+fm-56613888
goto ei
ej:as=h6
goto ek
el:fr=x
goto em
en:ft=fr
goto eo
ep:ba=b+94
goto eq
es:h8=int32(*_u16(a,uint32(ba+at<<1)))
fw=h8
goto et
eu:fx=at+2
goto ev
ah:fA=au
goto U
}
func Fn36576(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,ao,ap,aq,ar,as,at,au,aY,c,F,av,aw,d,ax,ay int32
var e,az,f,aA,aB,g,h,aC,i,j,aD,k,l,aE,n,o int32
var aF,G,H,aG,aH,p,b,aZ,q,a0,I,aI,r,aJ,s,aK int32
var t,aL,u,v,w,x,y,z,A,B,C,D,E,aM,aN,a1 int32
var aO,J,aP,K,aQ,L,aR,N,O,P,Q,R,S,T,U,V int32
var W,X,Y,Z,aS,aa,aT,ab,aU,ac,aV,ad,ae,af,ag,ah int32
var ai,aj,ak,al,am,aW,aX int32
an= *_i32(a,uint32(l1)+16)
ao= *_i32(a,uint32(l1)+32)
ap= *_i32(a,uint32(l1)+48)
aq= *_i32(a,uint32(l1))
ar= *_i32(a,uint32(l1)+36)
as= *_i32(a,uint32(l1)+52)
at= *_i32(a,uint32(l1)+4)
au= *_i32(a,uint32(l1)+20)
aY= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(l0)+8)
av= *_i32(a,uint32(l0)+12)
aw=7
d=base.I32_rotl(aq+aY+(c&(F^av)^av)-680876936,aw)+c
ax= *_i32(a,uint32(l1)+8)
ay=12
e=base.I32_rotl(at+av+((c^F)&d^F)-389564586,ay)+d
az=17
f=base.I32_rotl(F+ax+(e&(d^c)^c)+606105819,az)+e
aA= *_i32(a,uint32(l1)+12)
aB=22
g=base.I32_rotl(c+aA+((d^e)&f^d)-1044525330,aB)+f
h=base.I32_rotl(an+d+((f^e)&g^e)-176418897,aw)+g
aC= *_i32(a,uint32(l1)+24)
i=base.I32_rotl(e+au+((g^f)&h^f)+1200080426,ay)+h
j=base.I32_rotl(aC+f+(i&(g^h)^g)-1473231341,az)+i
aD= *_i32(a,uint32(l1)+28)
k=base.I32_rotl(aD+g+((i^h)&j^h)-45705983,aB)+j
l=base.I32_rotl(ao+h+((j^i)&k^i)+1770035416,aw)+k
aE= *_i32(a,uint32(l1)+40)
n=base.I32_rotl(i+ar+((k^j)&l^j)-1958414417,ay)+l
o=base.I32_rotl(aE+j+(n&(k^l)^k)-42063,az)+n
aF= *_i32(a,uint32(l1)+44)
G=base.I32_rotl(aF+k+((n^l)&o^l)-1990404162,aB)+o
H=base.I32_rotl(ap+l+((o^n)&G^n)+1804603682,aw)+G
aG= *_i32(a,uint32(l1)+60)
aH= *_i32(a,uint32(l1)+56)
p=base.I32_rotl(n+as+((G^o)&H^o)-40341101,ay)+H
b= -1
aZ=p^b
q=base.I32_rotl(aH+o+(p&H|G&aZ)-1502002290,az)+p
a0=q^b
I=base.I32_rotl(aG+G+(q&p|H&a0)+1236535329,aB)+q
aI=5
r=base.I32_rotl(at+H+(I&p|q&aZ)-165796510,aI)+I
aJ=9
s=base.I32_rotl(p+aC+(q&r|I&a0)-1069501632,aJ)+r
aK=14
t=base.I32_rotl(q+aF+((s^r)&I^r)+643717713,aK)+s
aL=20
u=base.I32_rotl(I+aq+((t^s)&r^s)-373897302,aL)+t
v=base.I32_rotl(au+r+((u^t)&s^t)-701558691,aI)+u
w=base.I32_rotl(s+aE+((u^v)&t^u)+38016083,aJ)+v
x=base.I32_rotl(t+aG+((w^v)&u^v)-660478335,aK)+w
y=base.I32_rotl(u+an+((x^w)&v^w)-405537848,aL)+x
z=base.I32_rotl(ar+v+((y^x)&w^x)+568446438,aI)+y
A=base.I32_rotl(w+aH+((y^z)&x^y)-1019803690,aJ)+z
B=base.I32_rotl(x+aA+((A^z)&y^z)-187363961,aK)+A
C=base.I32_rotl(y+ao+((B^A)&z^A)+1163531501,aL)+B
D=base.I32_rotl(as+z+((C^B)&A^B)-1444681467,aI)+C
E=base.I32_rotl(A+ax+((C^D)&B^C)-51403784,aJ)+D
aM=base.I32_rotl(B+aD+((E^D)&C^D)+1735328473,aK)+E
aN=base.I32_rotl(C+ap+((aM^E)&D^E)-1926607734,aL)+aM
a1=aN^aM
aO=4
J=base.I32_rotl(au+D+(a1^E)-378558,aO)+aN
aP=11
K=base.I32_rotl(E+ao+(J^a1)-2022574463,aP)+J
aQ=16
L=base.I32_rotl(aM+aF+(K^(J^aN))+1839030562,aQ)+K
aR=23
N=base.I32_rotl(aN+aH+(K^J^L)-35309556,aR)+L
O=base.I32_rotl(at+J+(L^K^N)-1530992060,aO)+N
P=base.I32_rotl(K+an+(N^L^O)+1272893353,aP)+O
Q=base.I32_rotl(L+aD+(P^(N^O))-155497632,aQ)+P
R=base.I32_rotl(N+aE+(P^O^Q)-1094730640,aR)+Q
S=base.I32_rotl(as+O+(Q^P^R)+681279174,aO)+R
T=base.I32_rotl(P+aq+(R^Q^S)-358537222,aP)+S
U=base.I32_rotl(Q+aA+(T^(R^S))-722521979,aQ)+T
V=base.I32_rotl(R+aC+(T^S^U)+76029189,aR)+U
W=base.I32_rotl(ar+S+(U^T^V)-640364487,aO)+V
X=base.I32_rotl(T+ap+(V^U^W)-421815835,aP)+W
Y=base.I32_rotl(U+aG+(V^W^X)+530742520,aQ)+X
Z=base.I32_rotl(V+ax+(X^W^Y)-995338651,aR)+Y
aS=6
aa=base.I32_rotl(aq+W+(Z|(X^b)^Y)-198630844,aS)+Z
aT=10
ab=base.I32_rotl(X+aD+(aa|(Y^b)^Z)+1126891415,aT)+aa
aU=15
ac=base.I32_rotl(Y+aH+(ab|(Z^b)^aa)-1416354905,aU)+ab
aV=21
ad=base.I32_rotl(Z+au+(ac|(aa^b)^ab)-57434055,aV)+ac
ae=base.I32_rotl(ap+aa+(ad|(ab^b)^ac)+1700485571,aS)+ad
af=base.I32_rotl(ab+aA+(ae|(ac^b)^ad)-1894986606,aT)+ae
ag=base.I32_rotl(ac+aE+(af|(ad^b)^ae)-1051523,aU)+af
ah=base.I32_rotl(ad+at+(ag|(ae^b)^af)-2054922799,aV)+ag
ai=base.I32_rotl(ao+ae+(ah|(af^b)^ag)+1873313359,aS)+ah
aj=base.I32_rotl(af+aG+(ai|(ag^b)^ah)-30611744,aT)+ai
ak=base.I32_rotl(ag+aC+(aj|(ah^b)^ai)-1560198380,aU)+aj
al=base.I32_rotl(ah+as+(ak|(ai^b)^aj)+1309151649,aV)+ak
am=base.I32_rotl(an+ai+(al|(aj^b)^ak)-145523070,aS)+al
*_i32(a,uint32(l0))=am+aY
aW=base.I32_rotl(aj+aF+(am|(ak^b)^al)-1120210379,aT)+am
*_i32(a,uint32(l0)+12)=av+aW
aX=base.I32_rotl(ak+ax+(aW|(al^b)^am)+718787259,aU)+aW
*_i32(a,uint32(l0)+8)=F+aX
*_i32(a,uint32(l0)+4)=aX+c+base.I32_rotl(al+ar+(aX|(am^b)^aW)-343485551,aV)
return
}
func Fn37660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var dc,dd,de,c,df,a6,a7,e,b,dg,a8,dh,aj,a9,ak,ba int32
var w,di,dj,bb,dk,dl,bc,dm,dn,bd,do,be,dp,bf,al,dq int32
var o,dr,am,an,ds,dt,du,d,bg,dv,ao,dw,O,bh,bi,D int32
var ap,P,E,bj,aq,dx,bk,ar,Q,dy,dz,as,dA,R,bl,bm int32
var F,at,S,G,bn,au,dB,bo,av,T,dC,dD,bp,aw,bq,dE int32
var br,bs,dF,bt,bu,dG,bv,bw,dH,dI,U,dJ,dK,bx,by,bz int32
var dL,dM,ax,bA,dN,bB,dO,ay,bC,dP,dQ,az,bD,dR,dS,aA int32
var bE,dT,dU,aB,bF,dV,dW,aC,bG,dX,dY,aD,bH,bI,dZ,d0 int32
var aE,p,q,n,bJ,bK,V,d1,W,bL,x,d2,bM,bN,d3,bO int32
var d4,bP,d5,X,d6,d7,d8,d9,bQ,aF,bR,bS,Y,y,H,ea int32
var eb,bT,bU,aG,bV,Z,aH,bW,ec,ed,bX,aa,ee,bY,bZ,ef int32
var b0,b1,aI,l,b2,eg,eh,ei,ej,aJ,ek,h,el,aK,aL,em int32
var aM,f,t,en,b3,b4,b5,b6,b7,b8,b9,ca,cb,I,cc,cd int32
var ce,cf,cg,ch,ci,cj,eo,ck,ep,eq,g,er,cl,es,cm,et int32
var ab,eu,cn,aN,co,cp,cq,cr,cs,ct,cu,cv,aO,cw,cx,cy int32
var ev,ew,ex,ey,ez,eA,eB,cz,cA,v,z,aP,aQ,J,eC,cB int32
var r,aR,eD,ac,eE,cC,eF,cD,cE,cF,cG,cH,eG,cI,ad,eH int32
var aS,eI,cJ,eJ,ae,aT,cK,eK,eL,cL,af,eM,cM,cN,eN,cO int32
var cP,eO,K,cQ,ag,aU,eP,aV,i,j int32
var cR,A,ah,aW,cS,cT,s,eQ,aX,L,aY,N,eR,eS,eT,eU int64
var eV,B,ai,aZ,cU,cV,k,a0,C,eW,eX,a1,a2,cW,cX,cY int64
var cZ,eY,a3,eZ,e0,e1,c0,a4,c1,e2,e3,c2,c3,c4,e4,e5 int64
var c5,c6,c7,e6,e7,c8,e8,e9,fa,fb,fc,u,fd,c9,da,db int64
var a5 int64
dc=m.G0
dd=m.G4
if dc-dd<65536{goto u
}
de=m.G0
c=de+ -64
m.G0=c
df= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(df){aV=c
goto i
}
a6=l0+380
a7=l0+72
e=l0+56
b=l0+388
dg= *_i32(a,uint32(l0))
a8=dg
v:switch a8{case 0,2,5:goto w
case 1:goto x
case 3:goto y
case 4:goto z
default:i=11
j=c
}
a:m.G0=j- -64
return i
u:base.Wasm_trap_unreachable()
for{}
i:i=0
j=aV
goto a
A:aV=c
goto i
j:eP= *_i32(a,uint32(l6))
if uint32(eP)<uint32(l7){a8=aU
goto v
}
goto A
k: *_i32(a,uint32(l0))=ag
aU=ag
goto j
B: *_i32(a,uint32(l0)+380)=0
ag=bb+1
goto k
z:eD= *_i32(a,uint32(l0)+328)
ac=0
eE= *_i32(a,uint32(l0)+348)
cC=m.T0[eE].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,eD,l1,ac,ac,ac,l5,l6,l7,ac)
a=m.M
eF=m.ExcPending
if eF!=0{goto c
}
if cC!=1{i=cC
j=c
goto a
}
u=0
*_i64(a,uint32(c)+56)=u
*_i64(a,uint32(c)+48)=u
*_i64(a,uint32(c)+40)=u
*_i64(a,uint32(c)+32)=u
*_i64(a,uint32(c)+24)=u
*_i64(a,uint32(c)+16)=u
*_i64(a,uint32(c)+8)=u
cD= *_i32(a,uint32(l0)+376)
fd= *_i64(a,uint32(cD)+64)
c9= *_i64(a,uint32(cD)+56)
cE=0
if u<=c9{goto C
}
cH=cE
D: *_i64(a,uint32(c)+16)=(fd+base.I64_extend_i32_u(cH+1)+7)& -4
eG= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(c)+24)=eG
cI=8
ad=c+cI
eH= *_i32(a,uint32(ad))
if eH!=0{K=cI
goto h
}
aS=11
a5= *_i64(a,uint32(ad)+8)
if 17179869180<uint64(a5-4){K=aS
goto h
}
if a5&3!=0{K=aS
goto h
}
*_i32(a,uint32(b)+4)=base.I32_wrap_i64(int64(uint64(a5)>>2))-1
eI= *_i32(a,uint32(ad)+16)
if 15<uint32(eI){K=aS
goto h
}
cJ=0
*_u8(a,uint32(b)+8)=uint8(cJ)
eJ= *_i32(a,uint32(ad)+16)
*_u8(a,uint32(b)+9)=uint8(eJ)
ae=b+4
aT= -1
cK=6
E:eK=int32(*_u8(a,uint32(ae+1)))
eL=int32(*_u8(a,uint32(ae)))
cL=255
af=2
eM= *_i32(a,uint32((eL^aT&cL)<<(uint(af)%32))+uint32(_consts[66]))
cM=8
cN=eM^int32(uint32(aT)>>(uint(cM)%32))
eN= *_i32(a,uint32((eK^cN&cL)<<(uint(af)%32))+uint32(_consts[66]))
cO=eN^int32(uint32(cN)>>(uint(cM)%32))
cP=cK-af
if cP!=0{ae=ae+af
aT=cO
cK=cP
goto E
}
eO=int32(*(*uint16)(unsafe.Add(a,_consts[67])))
*_u16(a,uint32(b)+10)=uint16(eO)
*_i32(a,uint32(b))=cO^ -1
K=cJ
h:if K==0{goto F
}
i=11
j=c
goto a
y:eh= *_i32(a,uint32(l0)+8)
ei= *_i32(a,uint32(l8<<2)+uint32(_consts[68]))
ej= *_i32(a,uint32(l0)+28)
aJ=m.T0[ej].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,eh,l1,l2,l3,l4,l5,l6,l7,ei)
a=m.M
ek=m.ExcPending
if ek!=0{goto c
}
if l8==1{i=aJ
j=c
goto a
}
if aJ!=1{i=aJ
j=c
goto a
}
h= *_i32(a,uint32(l0)+376)
B=0
if e==0{k=B
goto d
}
el= *_i32(a,uint32(e))
if 1<uint32(el){k=B
goto d
}
aK= *_i32(a,uint32(e)+4)
if 1016<uint32(aK-8){k=B
goto d
}
if aK&3!=0{k=B
goto d
}
ai= *_i64(a,uint32(e)+16)
if ai< -1{k=B
goto d
}
if ai==0{k=B
goto d
}
aL= *_i32(a,uint32(e)+8)
if uint32(aL)<16{goto G
}
aZ=0
H:if ai== -1{k=aZ
goto d
}
if 15<uint32(aL){k=aZ
goto d
}
em=Fn37648(m,aL)
a=m.M
cU=base.I64_extend_i32_u(em)+(ai+base.I64_extend_i32_u(aK))
if uint64(cU)<=9223372036854775804{goto I
}
cV=0
J:k=cV
d:a0=0
aM=11
C= *_i64(a,uint32(l0)+80)
if C<a0{r=aM
goto e
}
if h==0{r=aM
goto e
}
if uint64(k-9223372036854775805)<9223372036854775816{r=aM
goto e
}
f= *_i32(a,uint32(h)+8)
t= *_i32(a,uint32(f)+56)
if t!=0{goto K
}
a1=a0
a2=a0
L:b4=0
if 0<=k{goto M
}
b7=b4
N:b8=0
if 0<=C{goto O
}
cb=b8
P:I=9
eY= *_i64(a,uint32(h)+40)
if eY+C<0{r=I
goto e
}
a3=k+a2
if 9223372036854775804<uint64(a3){r=I
goto e
}
eZ= *_i64(a,uint32(f)+136)
e0= *_i64(a,uint32(f)+8)
e1= *_i64(a,uint32(h)+24)
c0=eZ+(e0+(a3+3)&9223372036854775804-e1)+24
if c0<0{r=I
goto e
}
a4=base.I64_extend_i32_u(b7+cb)
c1=a4+7
e2= *_i64(a,uint32(f)+72)
e3= *_i64(a,uint32(f)+64)
c2=e3+1
cc=0
if 0<=c2{goto Q
}
cf=cc
R:if c0+(c1+e2+base.I64_extend_i32_u(cf+1))&-4<0{r=I
goto e
}
e4= *_i64(a,uint32(h)+64)
e5= *_i64(a,uint32(h)+56)
c5=e5+1
cg=0
if 0<=c5{goto S
}
cj=cg
T:if 17179869184<uint64((c1+e4+base.I64_extend_i32_u(cj+1))&-4){r=I
goto e
}
if t==0{goto p
}
eo= *_i32(a,uint32(t)+44)
ck=eo+1
ep= *_i32(a,uint32(t)+40)
if uint32(ep)<=uint32(ck){goto p
}
*_i32(a,uint32(t)+44)=ck
J=t
l:e7= *_i64(a,uint32(f)+64)
c8=1
*_i64(a,uint32(f)+64)=e7+c8
e8= *_i64(a,uint32(f)+72)
*_i64(a,uint32(f)+72)=e8+a4
e9= *_i64(a,uint32(h)+40)
*_i64(a,uint32(h)+40)=e9+C
fa= *_i64(a,uint32(h)+56)
*_i64(a,uint32(h)+56)=fa+c8
fb= *_i64(a,uint32(h)+64)
*_i64(a,uint32(h)+64)=fb+a4
eC= *_i32(a,uint32(J)+44)
cB=J+eC<<4
*_i64(a,uint32(cB)+56)=a3
*_i64(a,uint32(cB)+48)=a1+C
fc= *_i64(a,uint32(h)+48)
*_i64(a,uint32(h)+48)=fc+(k+3)&9223372036854775804
r=0
e:aR=r
U:if aR!=0{i=aR
j=c
goto a
}
ag=1
goto k
x:dk= *_i32(a,uint32(l3))
if l4==dk{goto V
}
dn=int32(*_u8(a,uint32(l0)+4))
if dn==0{goto W
}
X:bf=0
*_u8(a,uint32(l0)+4)=uint8(bf)
al=11
dq=m.G0
o=dq-16
m.G0=o
A=0
if e==bf{s=A
goto f
}
dr= *_i32(a,uint32(e))
if 1<uint32(dr){s=A
goto f
}
am= *_i32(a,uint32(e)+4)
if 1016<uint32(am-8){s=A
goto f
}
if am&3!=0{s=A
goto f
}
ah= *_i64(a,uint32(e)+16)
if ah< -1{s=A
goto f
}
if ah==0{s=A
goto f
}
an= *_i32(a,uint32(e)+8)
if uint32(an)<16{goto Y
}
aW=0
Z:if ah== -1{s=aW
goto f
}
if 15<uint32(an){s=aW
goto f
}
ds=Fn37648(m,an)
a=m.M
cS=base.I64_extend_i32_u(ds)+(ah+base.I64_extend_i32_u(am))
if uint64(cS)<=9223372036854775804{goto aa
}
cT=0
ab:s=cT
f:if s==0{l=al
goto b
}
eQ= *_i64(a,uint32(e)+24)
if eQ< -1{l=al
goto b
}
dt= *_i32(a,uint32(e)+4)
du=0
*_u8(a,uint32(b)+1)=uint8(du)
d=dt-4
bg=2
dv=int32(uint32(d)>>(uint(bg)%32))
*_u8(a,uint32(b))=uint8(dv)
*_i32(a,uint32(o)+12)=bg
aX= *_i64(a,uint32(e)+16)
if aX!= -1{goto ac
}
ad:aY= *_i64(a,uint32(e)+24)
if aY!= -1{goto ae
}
af:bp=11
aw= *_i32(a,uint32(e)+32)
if aw==0{l=bp
goto b
}
eR= *_i64(a,uint32(aw))
if eR== -1{l=bp
goto b
}
bq=Fn37645(m,aw,b,o+12,d)
a=m.M
dE=m.ExcPending
if dE!=0{goto c
}
if bq!=0{l=bq
goto b
}
br= *_i32(a,uint32(e)+32)
eS= *_i64(a,uint32(br)+16)
if eS== -1{U=0
goto m
}
bs=Fn37645(m,br+16,b,o+12,d)
a=m.M
dF=m.ExcPending
if dF!=0{goto c
}
if bs!=0{l=bs
goto b
}
bt= *_i32(a,uint32(e)+32)
eT= *_i64(a,uint32(bt)+32)
if eT== -1{U=1
goto m
}
bu=Fn37645(m,bt+32,b,o+12,d)
a=m.M
dG=m.ExcPending
if dG!=0{goto c
}
if bu!=0{l=bu
goto b
}
bv= *_i32(a,uint32(e)+32)
eU= *_i64(a,uint32(bv)+48)
if eU== -1{U=2
goto m
}
bw=Fn37645(m,bv+48,b,o+12,d)
a=m.M
dH=m.ExcPending
if dH!=0{goto c
}
if bw!=0{l=bw
goto b
}
dI= *_i32(a,uint32(e)+32)
eV= *_i64(a,uint32(dI)+64)
if eV!= -1{l=11
goto b
}
U=3
m:dJ=int32(*_u8(a,uint32(b)+1))
dK=U|dJ
*_u8(a,uint32(b)+1)=uint8(dK)
bx= *_i32(a,uint32(o)+12)
by=d-bx
if by!=0{goto ag
}
ah:bz= -1
if 9<=uint32(d){goto ai
}
Y=b
y=d
H=bz
aj:if y==0{aI=H
goto q
}
if y&1!=0{goto ak
}
bU=Y
aG=H
bV=y
al:if y==1{aI=aG
goto q
}
Z=bU
aH=aG
bW=bV
am:ec=int32(*_u8(a,uint32(Z+1)))
ed=int32(*_u8(a,uint32(Z)))
bX=255
aa=2
ee= *_i32(a,uint32((ed^aH&bX)<<(uint(aa)%32))+uint32(_consts[66]))
bY=8
bZ=ee^int32(uint32(aH)>>(uint(bY)%32))
ef= *_i32(a,uint32((ec^bZ&bX)<<(uint(aa)%32))+uint32(_consts[66]))
b0=ef^int32(uint32(bZ)>>(uint(bY)%32))
b1=bW-aa
if b1!=0{Z=Z+aa
aH=b0
bW=b1
goto am
}
aI=b0
q: *_i32(a,uint32(d+b))=aI^ -1
l=0
b:m.G0=o+16
if l!=0{i=al
j=c
goto a
}
b2=2
*_i32(a,uint32(l0))=b2
eg= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+384)=eg
aU=b2
goto j
w:dh= *_i32(a,uint32(l0)+384)
aj= *_i32(a,uint32(a6))
a9=dh-aj
ak= *_i32(a,uint32(l6))
ba=l7-ak
if uint32(a9)<uint32(ba){goto an
}
w=ba
ao:if w==0{goto r
}
if w==0{goto r
}
base.MemoryCopy(m,ak+l5,b+aj,w)
r: *_i32(a,uint32(l6))=ak+w
*_i32(a,uint32(a6))=w+aj
di= *_i32(a,uint32(l0)+380)
dj= *_i32(a,uint32(l0)+384)
if uint32(di)<uint32(dj){aV=c
goto i
}
bb= *_i32(a,uint32(l0))
if bb!=5{goto B
}
i=1
j=c
goto a
an:w=a9
goto ao
V:if base.B2i32(l8==3)==0{goto ap
}
dl= *_i32(a,uint32(l0)+376)
bc=Fn37592(m,l0+328,l1,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto c
}
if bc!=0{i=bc
j=c
goto a
}
ag=4
goto k
ap:i=base.B2i32(l8!=0)
j=c
goto a
c:return 0
W:cR= -1
*_i64(a,uint32(a7)+8)=cR
*_i64(a,uint32(a7))=cR
bd=Fn37653(m,e)
a=m.M
do=m.ExcPending
if do!=0{goto c
}
if bd!=0{i=bd
j=c
goto a
}
be=Fn37654(m,l0+8,l1,e)
a=m.M
dp=m.ExcPending
if dp!=0{goto c
}
if be!=0{i=be
j=c
goto a
}
goto X
Y:aW= -1
goto Z
aa:cT=cS
goto ab
ac:ao=o+12
dw=m.G0
O=dw-16
*_i32(a,uint32(O)+12)=0
bh=11
bi= *_i32(a,uint32(ao))
if uint32(d)<=uint32(bi){goto aq
}
if aX<0{ar=bh
goto n
}
D=O+12
ap= *_i32(a,uint32(D))
if 8<uint32(ap){ar=bh
goto n
}
L=int64(uint64(aX)>>(uint(base.I64_extend_i32_u(ap*7))%64))
P=ap+1
E=bi
ar:if uint64(L)<128{goto as
}
*_i32(a,uint32(D))=P
bj=1
aq=E+bj
*_i32(a,uint32(ao))=aq
dx=base.I32_wrap_i64(L)|128
*_u8(a,uint32(b+E))=uint8(dx)
if aq!=d{L=int64(uint64(L)>>7)
P=P+bj
E=aq
goto ar
}
if D==O+12{goto at
}
bk=0
au:Q=bk
s:if Q!=0{l=Q
goto b
}
dy=int32(*_u8(a,uint32(b)+1))
dz=dy|64
*_u8(a,uint32(b)+1)=uint8(dz)
goto ad
aq:Q=11
goto s
n:Q=ar
goto s
as: *_i32(a,uint32(D))=P
*_i32(a,uint32(ao))=E+1
*_u8(a,uint32(b+E))=uint8(L)
ar=base.B2i32(D!=O+12)
goto n
at:bk=11
goto au
ae:as=o+12
dA=m.G0
R=dA-16
*_i32(a,uint32(R)+12)=0
bl=11
bm= *_i32(a,uint32(as))
if uint32(d)<=uint32(bm){goto av
}
if aY<0{av=bl
goto o
}
F=R+12
at= *_i32(a,uint32(F))
if 8<uint32(at){av=bl
goto o
}
N=int64(uint64(aY)>>(uint(base.I64_extend_i32_u(at*7))%64))
S=at+1
G=bm
aw:if uint64(N)<128{goto ax
}
*_i32(a,uint32(F))=S
bn=1
au=G+bn
*_i32(a,uint32(as))=au
dB=base.I32_wrap_i64(N)|128
*_u8(a,uint32(b+G))=uint8(dB)
if au!=d{N=int64(uint64(N)>>7)
S=S+bn
G=au
goto aw
}
if F==R+12{goto ay
}
bo=0
az:T=bo
t:if T!=0{l=T
goto b
}
dC=int32(*_u8(a,uint32(b)+1))
dD=dC|128
*_u8(a,uint32(b)+1)=uint8(dD)
goto af
av:T=11
goto t
o:T=av
goto t
ax: *_i32(a,uint32(F))=S
*_i32(a,uint32(as))=G+1
*_u8(a,uint32(b+G))=uint8(N)
av=base.B2i32(F!=R+12)
goto o
ay:bo=11
goto az
ag:base.MemoryFill(m,bx+b,int32(0),by)
goto ah
ai:if b&7==0{goto aA
}
dL=int32(*_u8(a,uint32(b)))
dM= *_i32(a,uint32((dL^255)<<2)+uint32(_consts[66]))
ax=dM^16777215
bA=b+1
if bA&7==0{goto aB
}
dN=int32(*_u8(a,uint32(b)+1))
bB=2
dO= *_i32(a,uint32((dN^ax&255)<<(uint(bB)%32))+uint32(_consts[66]))
ay=dO^int32(uint32(ax)>>8)
bC=b+bB
if bC&7==0{goto aC
}
dP=int32(*_u8(a,uint32(b)+2))
dQ= *_i32(a,uint32((dP^ay&255)<<2)+uint32(_consts[66]))
az=dQ^int32(uint32(ay)>>8)
bD=b+3
if bD&7==0{goto aD
}
dR=int32(*_u8(a,uint32(b)+3))
dS= *_i32(a,uint32((dR^az&255)<<2)+uint32(_consts[66]))
aA=dS^int32(uint32(az)>>8)
bE=b+4
if bE&7==0{goto aE
}
dT=int32(*_u8(a,uint32(b)+4))
dU= *_i32(a,uint32((dT^aA&255)<<2)+uint32(_consts[66]))
aB=dU^int32(uint32(aA)>>8)
bF=b+5
if bF&7==0{goto aF
}
dV=int32(*_u8(a,uint32(b)+5))
dW= *_i32(a,uint32((dV^aB&255)<<2)+uint32(_consts[66]))
aC=dW^int32(uint32(aB)>>8)
bG=b+6
if bG&7==0{goto aG
}
dX=int32(*_u8(a,uint32(b)+6))
dY= *_i32(a,uint32((dX^aC&255)<<2)+uint32(_consts[66]))
aD=dY^int32(uint32(aC)>>8)
bH=7
bI=b+bH
if bI&bH==0{goto aH
}
dZ=int32(*_u8(a,uint32(b)+7))
d0= *_i32(a,uint32((dZ^aD&255)<<2)+uint32(_consts[66]))
aE=8
p=d-aE
q=d0^int32(uint32(aD)>>(uint(aE)%32))
n=b+aE
g:bJ=p& -8
if bJ!=0{goto aI
}
bR=q
bS=n
aJ:Y=bS
y=p&7
H=bR
goto aj
aA:p=d
q=bz
n=b
goto g
aB:p=d-1
q=ax
n=bA
goto g
aC:p=d-2
q=ay
n=bC
goto g
aD:p=d-3
q=az
n=bD
goto g
aE:p=d-4
q=aA
n=bE
goto g
aF:p=d-5
q=aB
n=bF
goto g
aG:p=d-6
q=aC
n=bG
goto g
aH:p=d-7
q=aD
n=bI
goto g
aI:bK=q
V=n
aK:d1= *_i32(a,uint32(V))
W=d1^bK
bL=6
x=1020
d2= *_i32(a,uint32(int32(uint32(W)>>(uint(bL)%32))&x)+uint32(_consts[69]))
bM=255
bN=2
d3= *_i32(a,uint32(W&bM<<(uint(bN)%32))+uint32(_consts[70]))
bO=14
d4= *_i32(a,uint32(int32(uint32(W)>>(uint(bO)%32))&x)+uint32(_consts[71]))
bP=22
d5= *_i32(a,uint32(int32(uint32(W)>>(uint(bP)%32))&x)+uint32(_consts[72]))
X= *_i32(a,uint32(V+4))
d6= *_i32(a,uint32(X&bM<<(uint(bN)%32))+uint32(_consts[73]))
d7= *_i32(a,uint32(int32(uint32(X)>>(uint(bL)%32))&x)+uint32(_consts[74]))
d8= *_i32(a,uint32(int32(uint32(X)>>(uint(bO)%32))&x)+uint32(_consts[75]))
d9= *_i32(a,uint32(int32(uint32(X)>>(uint(bP)%32))&x)+uint32(_consts[66]))
bQ=d2^d3^d4^d5^d6^d7^d8^d9
aF=V+8
if uint32(aF)<uint32(bJ+n){bK=bQ
V=aF
goto aK
}
bR=bQ
bS=aF
goto aJ
ak:ea=int32(*_u8(a,uint32(Y)))
eb= *_i32(a,uint32((ea^H&255)<<2)+uint32(_consts[66]))
bT=1
bU=Y+bT
aG=eb^int32(uint32(H)>>8)
bV=y-bT
goto al
G:aZ= -1
goto H
I:cV=cU
goto J
K:en= *_i32(a,uint32(t)+44)
b3=t+en<<4
eW= *_i64(a,uint32(b3)+56)
eX= *_i64(a,uint32(b3)+48)
a1=eX
a2=(eW+3)& -4
goto L
M:cW=k
b5=b4
aL:b6=b5+1
cX=int64(uint64(cW)>>7)
if cX!=0{cW=cX
b5=b6
goto aL
}
b7=b6
goto N
O:cY=C
b9=b8
aM:ca=b9+1
cZ=int64(uint64(cY)>>7)
if cZ!=0{cY=cZ
b9=ca
goto aM
}
cb=ca
goto P
Q:c3=c2
cd=cc
aN:ce=cd+1
c4=int64(uint64(c3)>>7)
if c4!=0{c3=c4
cd=ce
goto aN
}
cf=ce
goto R
S:c6=c5
ch=cg
aO:ci=ch+1
c7=int64(uint64(c6)>>7)
if c7!=0{c6=c7
ch=ci
goto aO
}
cj=ci
goto T
p:eq= *_i32(a,uint32(h)+72)
g=Fn37541(m,eq<<4+48,l1)
a=m.M
er=m.ExcPending
if er!=0{goto c
}
if g==0{aR=5
goto U
}
cl=0
*_i32(a,uint32(g)+44)=cl
es= *_i32(a,uint32(h)+72)
*_i32(a,uint32(g)+40)=es
*_i32(a,uint32(h)+72)=512
*_i64(a,uint32(g)+8)=a2
*_i64(a,uint32(g))=a1
cm= *_i32(a,uint32(f)+56)
*_i32(a,uint32(g)+16)=cm
e6= *_i64(a,uint32(f)+64)
*_i64(a,uint32(g)+32)=e6+1
et= *_i32(a,uint32(f)+60)
ab=et+1
*_i32(a,uint32(f)+60)=ab
*_i64(a,uint32(g)+20)=0
eu= *_i32(a,uint32(f)+48)
if eu==cl{goto aP
}
*_i32(a,uint32(f)+56)=g
*_i32(a,uint32(cm)+24)=g
if ab==int32(1)<<(uint(base.I32_clz(ab)^31)%32){J=g
goto l
}
cn=base.I32_ctz(ab)
aN=cn+2
co=aN&7
if co==0{goto aQ
}
cp=g
cq=aN
cr=co
aR:cs=1
ct=cq-cs
cu= *_i32(a,uint32(cp)+16)
cv=cr-cs
if cv!=0{cp=cu
cq=ct
cr=cv
goto aR
}
aO=cu
cw=ct
aS:if 6<=uint32(cn){goto aT
}
v=aO
aU:z= *_i32(a,uint32(v)+24)
aP= *_i32(a,uint32(v)+16)
if aP!=0{goto aV
}
*_i32(a,uint32(f)+48)=z
aW: *_i32(a,uint32(z)+16)=aP
aQ= *_i32(a,uint32(z)+20)
*_i32(a,uint32(v)+24)=aQ
if aQ!=0{goto aX
}
aY: *_i32(a,uint32(v)+16)=z
*_i32(a,uint32(z)+20)=v
J=g
goto l
aP: *_i32(a,uint32(f)+56)=g
*_i32(a,uint32(f)+52)=g
*_i32(a,uint32(f)+48)=g
J=g
goto l
aQ:aO=g
cw=aN
goto aS
aT:cx=aO
cy=cw
aZ:ev= *_i32(a,uint32(cx)+16)
ew= *_i32(a,uint32(ev)+16)
ex= *_i32(a,uint32(ew)+16)
ey= *_i32(a,uint32(ex)+16)
ez= *_i32(a,uint32(ey)+16)
eA= *_i32(a,uint32(ez)+16)
eB= *_i32(a,uint32(eA)+16)
cz= *_i32(a,uint32(eB)+16)
cA=cy-8
if cA!=0{cx=cz
cy=cA
goto aZ
}
v=cz
goto aU
aV: *_i32(a,uint32(aP)+24)=z
goto aW
aX: *_i32(a,uint32(aQ)+16)=v
goto aY
C:da=c9
cF=cE
a0:cG=cF+1
db=int64(uint64(da)>>7)
if db!=0{da=db
cF=cG
goto a0
}
cH=cG
goto D
F:cQ=5
*_i32(a,uint32(l0))=cQ
*_i32(a,uint32(l0)+384)=12
aU=cQ
goto j
}
func Fn37821(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aY,cr,cs,ct,e,aZ,w,h,ab,a0,a1,B,cu,ac,K,ad int32
var a2,C,cv,cw,cx,cy,ae,t,a3,af,a4,x,cz,a5,a6,f int32
var cA,d,c,g,a7,a8,a9,ba,bb,bc,bd,L,be,bf,N,cB int32
var cC,ag,cD,ah,ai,cE,cF,bg,bh,cG,cH,cI,aj,ak,bi,cJ int32
var cK,o,bj,O,bk,bl,P,cL,cM,al,cN,am,an,cO,cP,bm int32
var bn,cQ,cR,cS,ao,ap,bo,cT,cU,p,bp,bq,aq,cV,cW,cX int32
var br,ar,cY,Q,bs,y,R,as,bt,S,bu,at,au,av,bv,bw int32
var bx,aw,by,l,cZ,bz,D,E,ax,ay,bA,bB,bC,az,bD,bE int32
var aA,aB,aC,aD,c0,bF,bG,c1,bH,bI,c2,c3,bJ,c4,c5,c6 int32
var aE,c7,c8,T,bK,bL,U,c9,da,aF,db,aG,aH,dc,dd,bM int32
var bN,de,df,dg,aI,aJ,bO,dh,di,q,bP,dj,dk,dl,bQ,bR int32
var bS,bT,dm,dn,do,dp,dq,i,r,u,aK,dr,ds,dt,du,dv int32
var dw,F,dx,dy,v,dz,V,dA,dB,G,bU,dC,bV,b,dD,bW int32
var dE,dF,bX,dG,aL,bY,aM,aN,aO,aP,bZ,b0,z,j,aQ,b1 int32
var dH,H,dI,dJ,b2,b3,b4,W,s,b5,b6,b7,aR,X,A,I int32
var b8,J,b9,Y,aS,ca,cb,cc,cd,dK,ce int32
var dL,dM,dN,aT,aU,cf,cg,Z,dO,ch,ci,dP,cj,aa,aV,ck int64
var cl,aW,cm,dQ,dR,dS,dT,dU,dV,aX,dW,cn,co,cp,cq,dX int64
var k,n int64
aY=0
cr=m.G0
cs=m.G4
if cr-cs<65536{goto D
}
ct=m.G0
e=ct-128
m.G0=e
if l1!=0{goto E
}
ce=aY
F:m.G0=e+128
return ce
D:base.Wasm_trap_unreachable()
for{}
E:aZ=l1-1
w=l2
h=aY
G:ab=int32(*_u8(a,uint32(w)))
if ab!=37{goto H
}
a0=0
a1=1
B=int32(*_u8(a,uint32(w)+1))
switch B-45{case 0,3:goto I
case 1,2:ac=a1
K=a0
ad=B
goto o
default:}
if B!=95{ac=a1
K=a0
ad=B
goto o
}
I:cu=int32(*_u8(a,uint32(w)+2))
ac=2
K=B
ad=cu
o:a2=ad&255
C=w+ac+base.B2i32(a2==43)
cv=int32(*_i8(a,uint32(C)))
if uint32(cv-48)<=9{goto J
}
*_i32(a,uint32(e)+12)=C
ae=0
t=C
K:a3=0
af=int32(*_u8(a,uint32(t)))
a4=af-67
if 22<uint32(a4){x=a3
goto l
}
if int32(1)<<(uint(a4)%32)&4194329==0{x=a3
goto l
}
if ae!=0{x=ae
goto l
}
x=base.B2i32(C!=t)
l:switch af-69{case 0,10:goto L
default:a5=t
a6=af
}
M:f=e+16
cA=m.G0
d=cA-80
m.G0=d
c=48
g=e+124
a7=base.I32_extend8_s(a6)
switch a7-37{case 0:goto N
default:b=0
case 28:goto O
case 29:goto P
case 30:goto Q
case 31:G=8424930
goto i
case 33:goto R
case 34,66:goto S
case 35:goto T
case 36:goto U
case 40:goto V
case 45:goto W
case 46:goto X
case 47:goto Y
case 48:goto Z
case 49:goto aa
case 50:goto ab
case 51:goto ac
case 52:goto ad
case 53:goto ae
case 60:goto af
case 61,67:goto ag
case 62:V=131112
goto k
case 63:bc=c
goto p
case 64:goto ah
case 69:goto ai
case 72:goto aj
case 73:goto ak
case 75:goto al
case 77:goto am
case 78:goto an
case 79:goto ao
case 80:goto ap
case 82:goto aq
case 83:goto ar
case 84:goto as
case 85:goto at
}
a:m.G0=d+80
if b==0{aS=h
ca=aZ
goto au
}
if x==0{goto av
}
bW=int32(*_u8(a,uint32(b)))
switch bW-43{case 0,2:goto aw
default:}
dE= *_i32(a,uint32(e)+124)
aL=b
bY=bW
aM=dE
ax:if bY&255!=48{z=aL
j=aM
goto q
}
aN=aL
aO=aM
ay:aP=aN+1
bZ=int32(*_i8(a,uint32(aP)))
if 9<uint32(bZ-48){goto az
}
b0=aO-1
if bZ==48{aN=aP
aO=b0
goto ay
}
z=aP
j=b0
q: *_i32(a,uint32(e)+124)=j
aQ=0
aA:b1=aQ+1
dH=int32(*_i8(a,uint32(z+aQ)))
if uint32(dH-48)<10{aQ=b1
goto aA
}
if uint32(j)<uint32(x){goto aB
}
H=j
aC:dI= *_i32(a,uint32(l3)+20)
if dI< -1900{goto aD
}
if a2!=43{W=H
s=h
goto r
}
dJ=int32(*_u8(a,uint32(t)))
if dJ==67{goto aE
}
b2=5
aF:if uint32(j^-1+H+b1)<uint32(b2){W=H
s=h
goto r
}
b3=43
aG: *_u8(a,uint32(l0+h))=uint8(b3)
b4=1
W=H-b4
s=h+b4
r:if uint32(W)<=uint32(j){X=z
A=s
I=j
goto m
}
if uint32(l1)<=uint32(s){X=z
A=s
I=j
goto m
}
b5=W+(j^ -1)
b6=aZ-s
if uint32(b5)<uint32(b6){goto aH
}
b7=b6
aI:aR=b7+1
if aR!=0{goto aJ
}
aK:X=z
A=aR+s
I=j
m:b8=l1-A
if uint32(I)<uint32(b8){goto aL
}
J=b8
aM: *_i32(a,uint32(e)+124)=J
if J!=0{goto aN
}
aO:b9=a5
Y=J+A
aP:if uint32(Y)<uint32(l1){w=b9+1
h=Y
goto G
}
aS=Y
ca=l1-1
au:if l1==aS{goto aQ
}
cb=aS
aR:cc=cb
cd=0
aS:dK=0
*_u8(a,uint32(l0+cc))=uint8(dK)
ce=cd
goto F
aT:cc=h
cd=h
goto aS
H:if ab==0{goto aT
}
*_u8(a,uint32(l0+h))=uint8(ab)
b9=w
Y=h+1
goto aP
J:cw=Fn37980(m,C,e+12,10)
a=m.M
cx=m.ExcPending
if cx==0{cy= *_i32(a,uint32(e)+12)
ae=cw
t=cy
goto K
}
c:return 0
L:cz=int32(*_u8(a,uint32(t)+1))
a5=t+1
a6=cz
goto M
i:bU=Fn37821(m,f,100,G,l3,l4)
a=m.M
dC=m.ExcPending
if dC!=0{goto c
}
*_i32(a,uint32(g))=bU
if bU!=0{goto aU
}
bV=0
aV:b=bV
goto a
k:dA=Fn14218(m,V,l4)
a=m.M
dB=m.ExcPending
if dB!=0{goto c
}
G=dA
goto i
am:V=131115
goto k
h:dz=Fn37997(m,v)
a=m.M
*_i32(a,uint32(g))=dz
b=v
goto a
j:dx=Fn14218(m,F,l4)
a=m.M
dy=m.ExcPending
if dy!=0{goto c
}
v=dx
goto h
aW:F=a8|131072
goto j
d:if K!=0{goto aX
}
aK=u
aY:if aK!=95{goto aZ
}
*_i64(a,uint32(d)+40)=n
*_i32(a,uint32(d)+32)=r
dt=Fn37958(m,f,100,9010572,d+32)
a=m.M
du=m.ExcPending
if du!=0{goto c
}
*_i32(a,uint32(g))=dt
b=f
goto a
b:r=2
n=k
u=i
goto d
a0:dX=base.I64_rem_s(Z,int64(100))
i=c
k=dX
goto b
N: *_i32(a,uint32(g))=1
b=9582496
goto a
ae:dp= *_i32(a,uint32(l3)+32)
if dp<0{goto a1
}
dq= *_i32(a,uint32(l3)+40)
v=dq
goto h
at:dl= *_i32(a,uint32(l3)+32)
if dl<0{goto a2
}
bQ= *_i32(a,uint32(l3)+36)
bR=3600
bS=base.I32_div_s(bQ,bR)
bT=100
dm=base.I32_div_s(base.I32_extend16_s(bQ-bS*bR),int32(60))
*_i32(a,uint32(d)+64)=bS*bT+base.I32_extend16_s(dm)
dn=Fn37958(m,f,bT,9090948,d- -64)
a=m.M
do=m.ExcPending
if do!=0{goto c
}
*_i32(a,uint32(g))=dn
b=f
goto a
ad:cp=int64(*_i32(a,uint32(l3)+20))
cq=cp+1900
if cp<8100{goto a3
}
*_i64(a,uint32(d)+48)=cq
dj=Fn37958(m,f,100,9010880,d+48)
a=m.M
dk=m.ExcPending
if dk!=0{goto c
}
*_i32(a,uint32(g))=dj
b=f
goto a
as:dW=int64(*_i32(a,uint32(l3)+20))
cn=base.I64_rem_s(dW+1900,int64(100))
co=cn>>63
i=c
k=cn^co-co
goto b
ac:V=131114
goto k
ar:V=131113
goto k
n:r=1
n=aX
u=c
goto d
aq:dV=int64(*_i32(a,uint32(l3)+24))
aX=dV
goto n
aa:T=53
bK= *_i32(a,uint32(l3)+28)
bL= *_i32(a,uint32(l3)+24)
U=7
c9=base.I32_rem_u_s(bL+6,U)
da=base.I32_div_u_s(bK-c9+U,U)
aF=bL-bK
db=base.I32_rem_u_s(aF+369,U)
aG=da+base.B2i32(uint32(db)<3)
if aG!=T{goto a4
}
dg=base.I32_rem_u_s(aF+371,int32(7))
switch dg-3{case 0:goto a5
case 1:q=T
goto e
default:}
s:q=1
e:bP=q
a6:i=c
k=base.I64_extend_i32_u(bP)
goto b
ab:c5= *_i32(a,uint32(l3)+28)
c6= *_i32(a,uint32(l3)+24)
aE=7
c7=base.I32_rem_u_s(c6+6,aE)
c8=base.I32_div_u_s(c5-c7+aE,aE)
i=c
k=base.I64_extend_i32_u(c8)
goto b
Z:c2= *_i32(a,uint32(l3)+28)
c3= *_i32(a,uint32(l3)+24)
bJ=7
c4=base.I32_div_u_s(c2-c3+bJ,bJ)
i=c
k=base.I64_extend_i32_u(c4)
goto b
ap:bH= *_i32(a,uint32(l3)+24)
if bH!=0{goto a7
}
bI=7
a8:aX=base.I64_extend_i32_s(bI)
goto n
Y:G=9222818
goto i
ao: *_i32(a,uint32(g))=1
b=9844189
goto a
X:dU=int64(*_i32(a,uint32(l3)))
i=c
k=dU
goto b
an:ar=0
cY=m.G0
Q=cY-16
m.G0=Q
cj=int64(*_i32(a,uint32(l3)+20))
bs=12
y=Q+bs
R= *_i32(a,uint32(l3)+16)
if uint32(bs)<=uint32(R){goto a9
}
aa=cj
at=R
ba:if uint64(aa-2)<=136{goto bb
}
aV=aa-100
ck=400
cl=base.I64_div_s(aV,ck)
aW=aV-cl*ck
by=base.I32_wrap_i64(aW)
if aW<0{goto bc
}
l=by
bd:if l!=0{goto be
}
ax=ar
ay=1
bf:if y!=0{az=ay
bD=ax
bE=ar
goto t
}
aA=ay
aB=ax
aC=ar
u:cm=aV*31536000+base.I64_extend_i32_s(aC+(aB*24+(base.I32_wrap_i64(aW>>63)+base.I32_wrap_i64(cl))*97)-aA)*86400+946771200
bg:aD= *_i32(a,uint32(at<<2)+uint32(_consts[76]))
c0= *_i32(a,uint32(Q)+12)
if c0!=0{goto bh
}
bF=aD
bi:if 1<at{goto bj
}
bG=aD
bk:c1= *_i32(a,uint32(l3)+12)
dQ=int64(*_i32(a,uint32(l3)+8))
dR=int64(*_i32(a,uint32(l3)+4))
dS=int64(*_i32(a,uint32(l3)))
m.G0=Q+16
dT=int64(*_i32(a,uint32(l3)+36))
aX=dS+(cm+base.I64_extend_i32_s(bG)+base.I64_extend_i32_s(c1-1)*86400+dQ*3600+dR*60)-dT
goto n
W:G=9255864
goto i
al:cX= *_i32(a,uint32(l3)+8)
if 11<cX{goto bl
}
br=131110
bm:F=br
goto j
ak: *_i32(a,uint32(g))=1
b=9843598
goto a
V:dP=int64(*_i32(a,uint32(l3)+4))
i=c
k=dP
goto b
aj:cW= *_i32(a,uint32(l3)+16)
i=c
k=base.I64_extend_i32_s(cW+1)
goto b
ai:cV= *_i32(a,uint32(l3)+28)
r=3
n=base.I64_extend_i32_s(cV+1)
u=c
goto d
U:bq=2
aq= *_i32(a,uint32(l3)+8)
if aq==0{goto bn
}
ch=base.I64_extend_i32_s(aq)
if 12<aq{goto bo
}
ci=ch
bp:r=bq
n=ci
u=c
goto d
T:dO=int64(*_i32(a,uint32(l3)+8))
i=c
k=dO
goto b
S:aT=int64(*_i32(a,uint32(l3)+20))
aU=aT+1900
bd= *_i32(a,uint32(l3)+28)
if bd<=2{goto bq
}
if uint32(bd)<361{Z=aU
goto v
}
O=53
bk= *_i32(a,uint32(l3)+28)
bl= *_i32(a,uint32(l3)+24)
P=7
cL=base.I32_rem_u_s(bl+6,P)
cM=base.I32_div_u_s(bk-cL+P,P)
al=bl-bk
cN=base.I32_rem_u_s(al+369,P)
am=cM+base.B2i32(uint32(cN)<3)
if am!=O{goto br
}
cS=base.I32_rem_u_s(al+371,int32(7))
switch cS-3{case 0:goto bs
case 1:p=O
goto f
default:}
w:p=1
f:bp=p
bt:if bp==1{goto bu
}
cg=aU
bv:Z=cg
v:if a7==103{goto a0
}
r=4
n=Z
u=c
goto d
R:G=9095445
goto i
p:dN=int64(*_i32(a,uint32(l3)+12))
i=bc
k=dN
goto b
ah:bc=95
goto p
Q:dL=int64(*_i32(a,uint32(l3)+20))
dM=base.I64_div_s(dL+1900,int64(100))
i=c
k=dM
goto b
P:bb= *_i32(a,uint32(l3)+16)
if 11<uint32(bb){v=9510599
goto h
}
F=bb+131098
goto j
ag:ba= *_i32(a,uint32(l3)+16)
if 11<uint32(ba){v=9510599
goto h
}
F=ba+131086
goto j
O:a9= *_i32(a,uint32(l3)+24)
if 6<uint32(a9){v=9510599
goto h
}
F=a9+131079
goto j
af:a8= *_i32(a,uint32(l3)+24)
if uint32(a8)<=6{goto aW
}
v=9510599
goto h
bq:L=53
be= *_i32(a,uint32(l3)+28)
bf= *_i32(a,uint32(l3)+24)
N=7
cB=base.I32_rem_u_s(bf+6,N)
cC=base.I32_div_u_s(be-cB+N,N)
ag=bf-be
cD=base.I32_rem_u_s(ag+369,N)
ah=cC+base.B2i32(uint32(cD)<3)
if ah!=L{goto bw
}
cI=base.I32_rem_u_s(ag+371,int32(7))
switch cI-3{case 0:goto bx
case 1:o=L
goto g
default:}
x:o=1
g:bj=o
by:if bj==1{goto bz
}
cf=aT+1899
bA:Z=cf
goto v
bw:if ah!=0{o=ah
goto g
}
ai=52
cE=base.I32_rem_u_s(ag+6,int32(7))
switch cE-4{case 0:case 1:goto bB
default:o=ai
goto g
}
y:bj=53
goto by
bB:cF= *_i32(a,uint32(l3)+20)
bg=base.I32_rem_s(cF,int32(400))
if bg&3!=1{o=ai
goto g
}
bh=(bg+1899)&65535
cG=base.I32_rem_u_s(bh,int32(400))
cH=base.I32_rem_u_s(bh,int32(100))
if cH!=0{goto y
}
if cG!=0{o=ai
goto g
}
goto y
bx:aj= *_i32(a,uint32(l3)+20)
if 2147481747<aj{goto bC
}
ak=aj
bD:if ak&3!=0{goto x
}
bi=ak+1900
cJ=base.I32_rem_s(bi,int32(400))
cK=base.I32_rem_s(bi,int32(100))
if cK!=0{o=L
goto g
}
if cJ==0{o=L
goto g
}
goto x
bC:ak=aj-2000
goto bD
bz:cf=aU
goto bA
br:if am!=0{p=am
goto f
}
an=52
cO=base.I32_rem_u_s(al+6,int32(7))
switch cO-4{case 0:case 1:goto bE
default:p=an
goto f
}
z:bp=53
goto bt
bE:cP= *_i32(a,uint32(l3)+20)
bm=base.I32_rem_s(cP,int32(400))
if bm&3!=1{p=an
goto f
}
bn=(bm+1899)&65535
cQ=base.I32_rem_u_s(bn,int32(400))
cR=base.I32_rem_u_s(bn,int32(100))
if cR!=0{goto z
}
if cQ!=0{p=an
goto f
}
goto z
bs:ao= *_i32(a,uint32(l3)+20)
if 2147481747<ao{goto bF
}
ap=ao
bG:if ap&3!=0{goto w
}
bo=ap+1900
cT=base.I32_rem_s(bo,int32(400))
cU=base.I32_rem_s(bo,int32(100))
if cU!=0{p=O
goto f
}
if cT==0{p=O
goto f
}
goto w
bF:ap=ao-2000
goto bG
bu:cg=aT+1901
goto bv
bn:r=bq
n=12
u=c
goto d
bo:ci=ch-12
goto bp
bl:br=131111
goto bm
a9:as=12
bt=base.I32_div_s(R,as)
S=R-bt*as
if S<0{goto bH
}
bu=S
bI:aa=base.I64_extend_i32_s(bt+S>>31)+cj
at=bu
goto ba
bH:bu=S+as
goto bI
bb:au=base.I32_wrap_i64(aa)
av=(au-68)>>2
if au&3==0{goto bJ
}
if y==0{aw=av
goto A
}
bw=av
bx=0
bK: *_i32(a,uint32(y))=bx
aw=bw
A:cm=base.I64_extend_i32_s(au*31536000+aw*86400+2087447296)
goto bg
bJ:bv=av-1
if y==0{aw=bv
goto A
}
bw=bv
bx=1
goto bK
t: *_i32(a,uint32(y))=az
aA=az
aB=bD
aC=bE
goto u
bL:bA=int32(uint32(E)>>2)
bB=0
bC=base.B2i32(E&3==bB)
if y==bB{aA=bC
aB=D
aC=bA
goto u
}
az=bC
bD=D
bE=bA
goto t
bc:l=by+400
goto bd
be:if 200<=l{goto bM
}
cZ=base.B2i32(99<l)
if 99<l{goto bN
}
bz=l
bO:D=cZ
E=bz
B:if E!=0{goto bL
}
ax=D
ay=0
goto bf
bM:if!(300<=uint32(l)){D=2
E=l-200
goto B
}
D=3
E=l-300
goto B
bN:bz=l-100
goto bO
bh:bF=aD+86400
goto bi
bj:bG=bF
goto bk
a7:bI=bH
goto a8
a4:if aG!=0{q=aG
goto e
}
aH=52
dc=base.I32_rem_u_s(aF+6,int32(7))
switch dc-4{case 0:case 1:goto bP
default:q=aH
goto e
}
C:bP=53
goto a6
bP:dd= *_i32(a,uint32(l3)+20)
bM=base.I32_rem_s(dd,int32(400))
if bM&3!=1{q=aH
goto e
}
bN=(bM+1899)&65535
de=base.I32_rem_u_s(bN,int32(400))
df=base.I32_rem_u_s(bN,int32(100))
if df!=0{goto C
}
if de!=0{q=aH
goto e
}
goto C
a5:aI= *_i32(a,uint32(l3)+20)
if 2147481747<aI{goto bQ
}
aJ=aI
bR:if aJ&3!=0{goto s
}
bO=aJ+1900
dh=base.I32_rem_s(bO,int32(400))
di=base.I32_rem_s(bO,int32(100))
if di!=0{q=T
goto e
}
if dh==0{q=T
goto e
}
goto s
bQ:aJ=aI-2000
goto bR
a3:r=4
n=cq
u=c
goto d
a2: *_i32(a,uint32(g))=0
b=9844351
goto a
a1: *_i32(a,uint32(g))=0
b=9844351
goto a
bS: *_i64(a,uint32(d)+8)=n
*_i32(a,uint32(d))=r
dv=Fn37958(m,f,100,9010565,d)
a=m.M
dw=m.ExcPending
if dw!=0{goto c
}
*_i32(a,uint32(g))=dv
b=f
goto a
aX:aK=K
goto aY
aZ:if aK!=45{goto bS
}
*_i64(a,uint32(d)+16)=n
dr=Fn37958(m,f,100,9012999,d+16)
a=m.M
ds=m.ExcPending
if ds!=0{goto c
}
*_i32(a,uint32(g))=dr
b=f
goto a
aU:bV=f
goto aV
av:dD= *_i32(a,uint32(e)+124)
X=b
A=h
I=dD
goto m
aw:dF=int32(*_u8(a,uint32(b)+1))
bX=1
dG= *_i32(a,uint32(e)+124)
aL=b+bX
bY=dF
aM=dG-bX
goto ax
az:z=aN
j=aO
goto q
aB:H=x
goto aC
aD:b3=45
goto aG
aE:b2=3
goto aF
aH:b7=b5
goto aI
aJ:base.MemoryFill(m,l0+s,int32(48),aR)
goto aK
aL:J=I
goto aM
aN:base.MemoryCopy(m,l0+A,X,J)
goto aO
aQ:cb=ca
goto aR
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
