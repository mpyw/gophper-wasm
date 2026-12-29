//go:build !arm64 && !amd64

package p94
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p93"
"unsafe"
)
func Fn515(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b7,b,b8,b9,ca,cb,cc,cd,Z,aF,aG,ce,aH,aI,cf int32
var aa,aJ,cg,ab,ch,ci,cj,aK,ck,c,cl,cm,aL,cn,d,q int32
var co,cp,aM,cq,cr,j,cs,ct,cu,cv,cw,aN,cx,cy,cz,cA int32
var aO,cB,k,cC,cD,aP,cE,cF,cG,cH,aQ,f,cI,ac,aR,cJ int32
var l,aS,aT,cK,cL,E,aU,cM,aV,ad,cN,cO,ae,aW,cP,F int32
var aX,cQ,cR,cS,cT,aY,aZ,cU,cV,cW,a0,cX,cY,a1,w,G int32
var cZ,c0,c1,t,af,a2,ag,c2,a3,H,c3,x,a4,a5,c4,a6 int32
var I,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,a7,a8,a9 int32
var ba,bb,dh,di,bc,dj,bd,dk,dl,be,dm,dn,do,ah,bf,dp int32
var bg,n,bh,dq,dr,J,bi,ds,bj,dt,bk,ai,du,dv,y,dw int32
var dx,bl,dy,e,dz,dA,dB,dC,dD,bm,aj,dE,bn,dF,bo,dG int32
var bp,dH,dI,bq,dJ,br,z,K,dK,dL,dM,r,dN,dO,dP,dQ int32
var dR,dS,bs,dT,ak,dU,dV,bt,dW,dX,L,al,dY,dZ,d0,d1 int32
var am,d2,d3,d4,d5,d6,an,bu,bv,ao,d7,d8,bw,d9,bx,N int32
var ea,eb,ec,by,ed,u,o,ap,bz,aq,ee,ar,bA,bB,as,ef int32
var g,eg,eh,at,bC,au,bD,O,ei,ej,bE,ek,av,bF,aw,P int32
var el,em,Q,ax,bG,ay,en,bH,bI,eo,i,ep,bJ,eq,bK,er int32
var es,bL,et,bM,h,eu,ev,bN,ew,ex,bO,bP,ey,ez,bQ,eA int32
var R,S,eB,az,eC,bR,bS,bT,bU,eD,T,U,V,eE,eF,bV int32
var eG,eH,eI,eJ,aA,eK,eL,A,eM,eN,eO,eP,eQ,eR,eS,bW int32
var eT,eU,bX,eV,p,eW,eX,aB,B,W,eY,eZ,e0,X,e1,e2 int32
var bY,e3,bZ,e4,e5,e6,e7,e8,e9,aC,fa,fb,fc,fd,fe,b0 int32
var ff,aD,fg,fh,fi,fj,b1,fk,fl,C,fm,fn,fo,fp,b2,fq int32
var b3,b4,fr,v,b5,fs,Y,ft,fu,b6,fv,aE,fw,fx int32
var s,fy,fz int64
_,_,_,_,_=ch,cv,cy,fb,fi
D=0
b7=m.G0
b=b7-160
m.G0=b
*_i32(a,uint32(b)+92)=D
*_i32(a,uint32(b)+84)=D
b8= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+84
*_i32(a,uint32(b)+24)=b+92
*_i32(a,uint32(b)+20)=b+80
*_i32(a,uint32(b)+16)=b+88
b9=Fn11538(m,b8,9602862,b+16)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!= -1{goto E
}
F:m.G0=b+160
return
a:return
E: *_i32(a,uint32(l1)+8)=2
s=0
*_i64(a,uint32(b)+96)=s
*_i64(a,uint32(b)+104)=s
*_i64(a,uint32(b)+112)=s
*_i64(a,uint32(b)+120)=s
*_i64(a,uint32(b)+128)=s
*_i64(a,uint32(b)+136)=s
*_i64(a,uint32(b)+144)=s
*_i32(a,uint32(b)+152)=0
cb= *_i32(a,uint32(b)+92)
cc=Fn564(m,b+96,cb)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc!=0{goto d
}
Z= *_i32(a,uint32(b)+80)
aF=int32(*_u8(a,uint32(Z)+8))
if aF==10{goto G
}
aH=Z
aI=aF
H:if aI&255==1{goto I
}
aa=0
aJ=Fn577(m,aH,aa,aa,aa,2)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(b)+148)=aJ
ab=aJ
J:if ab!=0{goto p
}
ch=Fn580(m,b+96)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(b)+148)
if cj!=0{goto p
}
aK=0
Fn10898(m,aK,2,8415858,aK)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
d:Fn565(m,b+96)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
goto F
G:aG= *_i32(a,uint32(Z))
ce=int32(*_u8(a,uint32(aG)+16))
aH=aG+8
aI=ce
goto H
I:cf= *_i32(a,uint32(b)+148)
ab=cf
goto J
p:c=Fn17099(m,24363356)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if c!=0{goto K
}
b2=Fn17917(m)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if b2==0{goto d
}
b3= *(*int32)(unsafe.Add(a,_consts[0]))
if b3==0{goto L
}
v=b3
M:b5=b2
N:fs= *_i32(a,uint32(v)+64)
Y=base.I32_rem_s(fs+1,int32(16))
*_i32(a,uint32(v)+64)=Y
ft= *_i32(a,uint32(v)+68)
if ft==Y{goto O
}
P: *_i32(a,uint32(v+Y<<2))=b5
b6=Fn17917(m)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
if b6!=0{b5=b6
goto N
}
goto d
j:Fn20017(m,aE)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
goto d
K:cm= *_i32(a,uint32(b)+88)
aL= *_i32(a,uint32(b)+84)
cn=m.G0
d=cn-288
m.G0=d
q=b+96
co= *_i32(a,uint32(q)+4)
cp= *_i32(a,uint32(q)+16)
aM=Fn17592(m,co,cp,8936196)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if aM==0{goto e
}
cr= *_i32(a,uint32(q)+4)
j=Fn17591(m,cr,aM)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if j==0{goto e
}
ct= *_i32(a,uint32(q)+16)
cu= *_i32(a,uint32(q)+4)
cv=Fn17932(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aN=Fn17592(m,cu,ct,8585601)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=Fn17933(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if aN!=0{goto Q
}
k=D
R:if c==0{goto S
}
*_i32(a,uint32(c)+8)=1
cF= *_i32(a,uint32(c)+12)
cG=Fn17000(m,cF,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aQ=cG
T:if aQ==0{goto e
}
f=Fn17099(m,24362904)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if f==0{goto e
}
ac= *_i32(a,uint32(cm))
aR= *_i32(a,uint32(ac)+20)
if aR==0{goto U
}
cJ= *_i32(a,uint32(ac)+16)
l=cJ
aS=D
aT=aR
V:cK=int32(*_u8(a,uint32(ac)+8))
if cK&4!=0{goto W
}
cL= *_i32(a,uint32(l)+24)
E=cL
aU=l+32
X:cM=int32(*_u8(a,uint32(l)+8))
if cM==0{goto f
}
if E==0{goto f
}
aV=E+20
ad=Fn19066(m,aV)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if ad!=0{goto Y
}
*_i32(a,uint32(d)+64)=aV
Fn10898(m,0,2,8939264,d- -64)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
f:a0=aT-1
if a0!=0{l=aU
aS=E
aT=a0
goto V
}
U:if j==0{goto Z
}
cY= *_i32(a,uint32(j))
a1=cY
aa:if 0<a1{goto ab
}
ac:if c!=0{goto ad
}
be=0
ae:if be!=0{goto af
}
Fn492(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
q:Fn19982(m,f)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
b:u= -1
g:m.G0=d+288
if u!=0{aE=c
goto j
}
o=b+48
ap=0
if o!=0{goto ag
}
ah:aq=b+48
ee= *_i32(a,uint32(b)+100)
if aq!=0{goto ai
}
aj:ar= *_i32(a,uint32(b)+128)
if ar==0{goto r
}
bA= *_i32(a,uint32(b)+100)
bB=b+48
as=0
ef=m.G0
g=ef-16
m.G0=g
*_i32(a,uint32(g)+8)=as
if c==as{goto ak
}
at= *(*int32)(unsafe.Add(a,_consts[1]))
bC= *_i32(a,uint32(at))
if bC==0{aw=as
P=at
goto s
}
au=at
bD=bC
al:O=Fn19866(m,c,bD)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if O==0{goto am
}
ej= *_i32(a,uint32(O))
bE=ej
an:if 0<bE{aw=O
P=au
goto s
}
Fn19439(m,O)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
av=au+4
bF= *_i32(a,uint32(av))
if bF!=0{au=av
bD=bF
goto al
}
aw=0
P=av
s: *_i32(a,uint32(g)+8)=aw
el=Fn19529(m,bA,bB,ar,g+8)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el==0{goto ao
}
Q= *_i32(a,uint32(g)+8)
ax=0
*_i32(a,uint32(g)+12)=ax
bG= *_i32(a,uint32(P))
if bG==ax{goto ap
}
bH=bG
bI=P
aq:eo= *_i32(a,uint32(c)+24)
i=Fn19807(m,eo,bH,-1)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if Q==0{bK=ax
goto t
}
bJ=Fn17089(m,Q,g+12,24362780)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if 0<bJ{bK=bJ
goto t
}
A=0
h:eM= *_i32(a,uint32(g)+8)
Fn19451(m,eM,10593)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
m.G0=g+16
if A!=0{goto r
}
Fn492(m)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
eP= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b))=eP
Fn10898(m,0,2,8615333,b)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
aE=c
goto j
af:Fn19982(m,f)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if aL==0{goto k
}
ah= *_i32(a,uint32(aL))
bf= *_i32(a,uint32(ah)+20)
if bf!=0{goto ar
}
as:if k==0{goto at
}
dJ= *_i32(a,uint32(k))
br=dJ
au:if br<=0{goto k
}
z=0
av:K=0
if k==K{r=K
goto l
}
if z<0{r=K
goto l
}
dK= *_i32(a,uint32(k))
if dK<=z{r=K
goto l
}
dL= *_i32(a,uint32(k)+4)
dM= *_i32(a,uint32(dL+z<<2))
r=dM
l:dN= *_i32(a,uint32(r)+4)
dO=Fn19066(m,dN)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ= *_i32(a,uint32(c)+24)
dR=Fn19807(m,dQ,dO,-1)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if 0<=dR{goto u
}
bs= *_i32(a,uint32(r)+4)
dT= *_i32(a,uint32(r)+8)
ak=0
if c==ak{goto aw
}
dX=m.G0
L=dX-16
m.G0=L
al=Fn19059(m,bs,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if al==0{goto ax
}
am=Fn19811(m,al,4096,dT,-1)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn17014(m,al)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if am==0{an=ak
goto v
}
d4=Fn19810(m,c+24,am)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn19961(m,am)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
an=d4
v:m.G0=L+16
bu=0
if an==bu{ao=bu
goto w
}
bv=1
*_i32(a,uint32(c)+8)=bv
ao=bv
w:if ao!=0{goto u
}
Fn492(m)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
fy= *_i64(a,uint32(r)+4)
*_i64(a,uint32(d))=fy
Fn10898(m,0,2,9532952,d)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto b
e:Fn492(m)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto b
Q:cA= *_i32(a,uint32(q)+4)
aO=Fn17591(m,cA,aN)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if aO==0{goto e
}
k=aO
goto R
S:Fn17928(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn17929(m,9122340,21,8740388)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aP=0
Fn17930(m,11,524550,aP,aP)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aQ=0
goto T
W:E=aS
aU=l+16
goto X
Y:cO=int32(*_u8(a,uint32(l)+8))
if cO==7{goto ay
}
cU=Fn575(m,l,f,ad)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU!= -1{goto f
}
goto q
ay:ae= *_i32(a,uint32(l))
aW= *_i32(a,uint32(ae)+20)
if aW==0{goto f
}
cP= *_i32(a,uint32(ae)+16)
F=cP
aX=aW
az:cQ=int32(*_u8(a,uint32(ae)+8))
cR=int32(*_u8(a,uint32(F)+8))
if cR!=0{goto aA
}
aB:if cQ&4!=0{goto aC
}
aY=32
aD:aZ=aX-1
if aZ!=0{F=F+aY
aX=aZ
goto az
}
goto f
aA:cS=Fn575(m,F,f,ad)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if cS== -1{goto q
}
goto aB
aC:aY=16
goto aD
Z:a1= -1
goto aa
ab:w=0
aE:G=0
if j==G{t=G
goto m
}
if w<0{t=G
goto m
}
cZ= *_i32(a,uint32(j))
if cZ<=w{t=G
goto m
}
c0= *_i32(a,uint32(j)+4)
c1= *_i32(a,uint32(c0+w<<2))
t=c1
m:af= *_i32(a,uint32(t)+4)
a2=Fn37997(m,af)
a=m.M
if uint32(a2)<9{goto i
}
ag=a2-8
c2=Fn37990(m,8496983,af+ag)
a=m.M
if c2!=0{goto i
}
a3=200
if uint32(a3)<=uint32(ag){goto aF
}
H=ag
aG:if H!=0{goto aH
}
aI:c3=0
*_u8(a,uint32(d+80+H))=uint8(c3)
x=d+80|1
aJ:a4=int32(*_u8(a,uint32(x-1)))
a5=a4-44
if 14<uint32(a5){goto x
}
if int32(1)<<(uint(a5)%32)&16389==0{goto x
}
c4=int32(*_u8(a,uint32(x)))
if c4!=0{goto aK
}
a6=d+80
aL:I=a6
aM:c5=Fn19066(m,I)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7=Fn19948(m,f,c5,-1)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if 0<=c7{goto i
}
c9= *_i32(a,uint32(t)+8)
da=Fn19951(m,f,I,4096,c9,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da==0{goto aN
}
if f==0{goto aO
}
dg= *_i32(a,uint32(f))
a7=Fn19452(m,dg)
a=m.M
a8=0
if a8<a7{goto aP
}
a9=a8
aQ:ba=a9
aR:if ba!=0{goto i
}
bb=0
Fn10898(m,bb,2,8945960,bb)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn19982(m,f)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto b
i:bc=w+1
if j==0{goto aS
}
dj= *_i32(a,uint32(j))
bd=dj
aT:if bc<bd{w=bc
goto aE
}
goto ac
aF:H=a3
goto aG
aH:base.MemoryCopy(m,d+80,af,H)
goto aI
aU:I=d+80
goto aM
x:if a4!=0{goto aV
}
goto aU
aK:a6=x
goto aL
aV:x=x+1
goto aJ
aN:Fn492(m)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *_i32(a,uint32(t)+8)
*_i32(a,uint32(d)+52)=dd
*_i32(a,uint32(d)+48)=I
Fn10898(m,0,2,9533600,d+48)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn19982(m,f)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto b
aO:ba=0
goto aR
aP:a9=a7
goto aQ
aS:bd= -1
goto aT
ad: *_i32(a,uint32(c)+8)=1
dk=Fn19984(m,c+16,f)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
be=dk
goto ae
k:N=0
ea= *_i32(a,uint32(q)+52)
if c==N{by=N
goto aW
}
*_i32(a,uint32(c)+8)=1
eb=Fn20000(m,c+20,ea)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
by=eb
aW:if by!=0{u=N
goto g
}
Fn492(m)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
u=N
goto g
ar:dp= *_i32(a,uint32(ah)+16)
bg=0
n=dp
bh=bf
aX:dq=int32(*_u8(a,uint32(ah)+8))
if dq&4!=0{goto aY
}
dr= *_i32(a,uint32(n)+24)
J=dr
bi=n+32
aZ:ds=int32(*_u8(a,uint32(n)+8))
if ds==0{goto c
}
if J==0{goto a0
}
bk=J+20
ai=Fn19066(m,bk)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if ai!=0{goto a1
}
*_i32(a,uint32(d)+16)=bk
Fn10898(m,0,2,8938760,d+16)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
c:bq=bh-1
if bq!=0{bg=J
n=bi
bh=bq
goto aX
}
goto as
aY:J=bg
bi=n+16
goto aZ
a0:bj=0
Fn10898(m,bj,2,9031682,bj)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto c
a1:dv=int32(*_u8(a,uint32(n)+8))
if dv==6{goto a2
}
bl=Fn13649(m,n)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if bl==0{goto b
}
e=bl
y:dz= *_i32(a,uint32(e)+16)
dA=Fn19867(m,c,ai,4096,e+20,dz)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA==0{goto a3
}
bo= *_i32(a,uint32(e)+4)
if bo&64!=0{goto c
}
dG= *_i32(a,uint32(e))
bp=dG-1
*_i32(a,uint32(e))=bp
if bp!=0{goto c
}
if bo&128!=0{goto a4
}
Fn11415(m,e)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto c
a2:y= *_i32(a,uint32(n))
dw=int32(*_u8(a,uint32(y)+4))
if dw&64!=0{e=y
goto y
}
dx= *_i32(a,uint32(y))
*_i32(a,uint32(y))=dx+1
e=y
goto y
a3:Fn492(m)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i32(a,uint32(d)+32)=ai
*_i32(a,uint32(d)+36)=e+20
Fn10898(m,0,2,9533635,d+32)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
bm= *_i32(a,uint32(e)+4)
if bm&64!=0{goto b
}
aj= -1
dE= *_i32(a,uint32(e))
bn=dE-1
*_i32(a,uint32(e))=bn
if bn!=0{u=aj
goto g
}
if bm&128!=0{goto a5
}
Fn11415(m,e)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
u=aj
goto g
a5:Fn38023(m,e)
a=m.M
u=aj
goto g
a4:Fn38023(m,e)
a=m.M
goto c
at:br= -1
goto au
u:bw=z+1
if k==0{goto a6
}
d9= *_i32(a,uint32(k))
bx=d9
a7:if bw<bx{z=bw
goto av
}
goto k
aw:Fn17928(m)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn17929(m,9124577,296,8447753)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
bt=0
Fn17930(m,11,786690,bt,bt)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
ao=0
goto w
ax:Fn17928(m)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
Fn17929(m,9120913,327,8447809)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
*_i32(a,uint32(L))=bs
Fn17930(m,11,119,8607885,L)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
an=ak
goto v
a6:bx= -1
goto a7
ag:bz=0
*_i32(a,uint32(o)+28)=bz
*_i64(a,uint32(o)+20)=0
*_i32(a,uint32(o)+16)=bz
*_i32(a,uint32(o)+12)=c
*_i32(a,uint32(o)+8)=ap
*_i32(a,uint32(o)+4)=ap
*_i32(a,uint32(o))=ap
goto ah
ai: *_i32(a,uint32(aq)+24)=ee
*_i32(a,uint32(aq)+20)=27911248
goto aj
r: *_i32(a,uint32(l1)+8)=3
eR= *_i32(a,uint32(b)+148)
eS= *_i32(a,uint32(b)+108)
bW=0
if c==bW{goto a8
}
p=Fn19866(m,c,172)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if p!=0{goto a9
}
bZ=0
ba:Fn19451(m,bZ,10593)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
*_i32(a,uint32(c)+8)=1
e5= *_i32(a,uint32(c)+36)
e6= *_i32(a,uint32(c)+52)
e7= *_i32(a,uint32(c)+56)
e8=Fn17549(m,24363208,c+28,0,e5,c,eR,eS,e6,e7)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
aC=e8
z:if aC!=0{goto bb
}
Fn492(m)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
b0=0
Fn10898(m,b0,2,8462965,b0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
aD=c
bc:if ab==0{goto bd
}
be:if aD!=0{aE=aD
goto j
}
goto d
ak:eg=Fn19529(m,bA,bB,ar,g+8)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
A=eg
goto h
am:bE= -1
goto an
ao:A=0
goto h
ap:ay= *(*int32)(unsafe.Add(a,_consts[1]))
if ay!=0{en= *_i32(a,uint32(ay))
bH=en
bI=ay
goto aq
}
A=0
goto h
t:if i!= -1{goto bf
}
bg:if Q==0{goto bh
}
eF= *_i32(a,uint32(Q))
bV=eF
bi:if bV<=0{aA=1
goto A
}
eG= *_i32(a,uint32(bI))
eH= *_i32(a,uint32(g)+12)
eI=Fn19867(m,c,eG,16,eH,bK)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
aA=eI
A:eK= *_i32(a,uint32(g)+12)
Fn18829(m,eK,9130474,433)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
A=aA
goto h
bf:if c==0{goto bj
}
bM=0
h= *_i32(a,uint32(c)+24)
if h==bM{goto bk
}
if h==0{goto bl
}
ex= *_i32(a,uint32(h))
bO=ex
bm:bP=0
if base.B2i32(i<bO)&base.B2i32(bP<=i)==bP{goto bn
}
R=0
if h==R{T=R
goto n
}
if i<0{T=R
goto n
}
S= *_i32(a,uint32(h))
if S<=i{T=R
goto n
}
eB= *_i32(a,uint32(h)+4)
az=eB+i<<2
eC= *_i32(a,uint32(az))
if S-1!=i{goto bo
}
bT=S
bU=i
bp: *_i32(a,uint32(h))=bU
eD= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+8)=base.B2i32(eD!=0)|base.B2i32(bT<3)
T=eC
n:U=T
B:if U==0{V=bM
goto C
}
*_i32(a,uint32(c)+8)=1
V=U
C:if V==0{goto bq
}
Fn19961(m,V)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto bg
bj:Fn17928(m)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn17929(m,9124577,240,8635639)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
bL=0
Fn17930(m,11,786690,bL,bL)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
V=0
goto C
bk:Fn17928(m)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
Fn17929(m,9120913,72,8635620)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
bN=0
Fn17930(m,11,786690,bN,bN)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
U=0
goto B
bl:bO= -1
goto bm
bn:Fn17928(m)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn17929(m,9120913,76,8635620)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
bQ=0
Fn17930(m,11,524550,bQ,bQ)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
U=0
goto B
bo:bR=(S+(i^ -1))<<2
if bR!=0{goto br
}
bs:bS= *_i32(a,uint32(h))
bT=bS
bU=bS-1
goto bp
br:base.MemoryCopy(m,az,az+4,bR)
goto bs
bq:aA=0
goto A
bh:bV= -1
goto bi
a8:Fn17928(m)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
Fn17929(m,9127754,170,8750543)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
bX=0
Fn17930(m,11,786690,bX,bX)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
aC=0
goto z
a9:if p==0{goto bt
}
eX= *_i32(a,uint32(p))
aB=eX
bu:if aB<=0{goto D
}
B=bW
bv:W=0
if p==W{X=W
goto o
}
if B<0{X=W
goto o
}
eY= *_i32(a,uint32(p))
if eY<=B{X=W
goto o
}
eZ= *_i32(a,uint32(p)+4)
e0= *_i32(a,uint32(eZ+B<<2))
X=e0
o:e1=Fn19681(m,X,0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1==0{goto bw
}
Fn19451(m,p,10593)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
aC=0
goto z
D:bZ=p
goto ba
bt:aB= -1
goto bu
bw:bY=B+1
if bY!=aB{B=bY
goto bv
}
goto D
bb:fa= *(*int32)(unsafe.Add(a,_consts[2]))
fb=Fn11547(m,l1,fa)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
fd= *_i32(a,uint32(l1))
*_i32(a,uint32(fd-8))=c
aD=0
goto bc
bd:fg= *_i32(a,uint32(b)+148)
fh= *(*int32)(unsafe.Add(a,_consts[3]))
fi=Fn11547(m,b+32,fh)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
b1= *_i32(a,uint32(b)+32)
fk=1
*_u8(a,uint32(b1-4))=uint8(fk)
*_i32(a,uint32(b1-8))=fg
fl= *_i32(a,uint32(b)+80)
C= *_i32(a,uint32(fl))
fm= *_i32(a,uint32(C)+24)
if fm!=0{goto bx
}
Fn13804(m,C+8)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
fz= *_i64(a,uint32(b)+36)
*_i64(a,uint32(C)+12)=fz
fp= *_i32(a,uint32(b)+32)
*_i32(a,uint32(C)+8)=fp
by: *_i32(a,uint32(b)+148)=0
goto be
bx:Fn11613(m,C,b+32)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto by
L:b4=Fn11492(m,1,72)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=b4
v=b4
goto M
O:fu=base.I32_rem_s(base.I32_extend8_s(Y+1),int32(16))
*_i32(a,uint32(v)+68)=fu
goto P
}
func Fn2736(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var x,aO,b6,b7,b8,b9,ca,cb,a8,cc,cd,a9,ce,cf,H,W int32
var i,cg,ch,ci,cj,ck,cl,cm,cn,co,I,cp,cq,cr,ba,cs int32
var e,ct,bb,an,cu,cv,cw,cx,cy,cz,bc,cA,cB,cC,cD,cE int32
var X,ao,cF,cG,bd,s,be,cH,ap,bf,bg,J,bh,Y,y,Z int32
var b,bi,aP,bj,f,t,aq,aQ,cI,ar,cJ,cK,cL,cM,cN,cO int32
var cP,cQ,cR,cS,cT,K,g,cU,as,at,cV,au,cW,cX,cY,cZ int32
var c0,c1,bk,c2,c3,c4,c5,c6,j,c7,c8,bl,c9,av,bm,da int32
var db,dc,dd,aR,de,aw,df,dg,dh,di,dj,bn,aa,bo,ab,aS int32
var dk,dl,bp,dm,bq,ac,ad,br,bs,bt,bu,bv,bw,aT,w,aU int32
var o,L,ax,q,aV,dn,ay,do,dp,dq,dr,ds,dt,du,dv,dw int32
var dx,dy,N,h,dz,az,aA,dA,aB,dB,dC,dD,dE,dF,dG,bx int32
var dH,dI,dJ,dK,dL,k,dM,dN,by,dO,aC,bz,dP,dQ,dR,dS int32
var aW,dT,aD,dU,dV,dW,dX,dY,bA,ae,bB,aX,aE,D,dZ,d0 int32
var bC,d1,bD,bE,l,bF,af,aY,aZ,ag,O,d2,aF,d3,d4,d5 int32
var d6,d7,d8,d9,ea,eb,ec,ed,P,bG,ee,ef,eg,eh,ei,ej int32
var bH,ek,el,em,en,eo,u,ah,E,z,F,a0,aG,ep,eq,er int32
var es,et,eu,ev,ew,ex,ey,ez,Q,eA,bI,eB,bJ,eC,eD,eE int32
var eF,eG,eH,eI,eJ,eK,bK,eL,d,eM,bL,eN,eO,bM,v,bN int32
var eP,aH,bO,R,bP,bQ,ai,A,aj,c,bR,aI,bS,B,a1,C int32
var aJ,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,S,aK,a2,e1 int32
var e2,bT,e3,ak,bU,bV,bW,bX,bY,r,a3,p,a4,G,a5,aL int32
var e4,e5,e6,e7,e8,e9,fa,fb,fc,fd,fe,T,bZ,U,ff,fg int32
var b0,fh,b1,b2,n,b3,al,b4,fi,a6,am,a7,aM,fj,fk,fl int32
var fm,fn,fo,fp,fq,fr,fs,V,b5,aN,ft int32
x=0
aO= *_i32(a,uint32(l0)+uint32(_consts[4]))
if aO==x{goto K
}
L:b7= *_i32(a,uint32(l0)+uint32(_consts[5]))
*_i32(a,uint32(l0)+uint32(_consts[5]))=0
if l3== -5{goto M
}
ef= *_i32(a,uint32(l0)+uint32(_consts[6]))
if l2<ef{u=x
goto c
}
eg= *_i32(a,uint32(l0)+uint32(_consts[7]))
if eg<l2{u=x
goto c
}
eh= *_i32(a,uint32(l0)+uint32(_consts[8]))
if l1<eh{u=x
goto c
}
ei= *_i32(a,uint32(l0)+uint32(_consts[9]))
if ei<l1{u=x
goto c
}
if aO!=0{goto N
}
em= *_i32(a,uint32(l0))
en= *_i32(a,uint32(em+l2<<2))
eo=int32(*_u8(a,uint32(en+l1)))
u=eo
c:if l1<0{goto a
}
if l3==u{goto a
}
if l2<0{goto a
}
ah= *_i32(a,uint32(l0)+4)
if ah<l1{goto a
}
E= *_i32(a,uint32(l0)+8)
if E<l2{goto a
}
if uint32(ah)<=3{goto O
}
eC=Fn2686(m,E,ah)
a=m.M
eD=m.ExcPending
if eD!=0{goto b
}
if eC!=0{goto d
}
eE= *_i32(a,uint32(l0)+4)
eF= *_i32(a,uint32(l0)+8)
eG=base.I32_div_s(eE*eF,int32(4))
eH=Fn2686(m,16,eG)
a=m.M
eI=m.ExcPending
if eI!=0{goto b
}
if eH!=0{goto d
}
eJ= *_i32(a,uint32(l0)+4)
eK= *_i32(a,uint32(l0)+8)
bK=4
eL=base.I32_div_s(eJ*eK,bK)
d=Fn11474(m,eL<<(uint(bK)%32))
a=m.M
eM=m.ExcPending
if eM!=0{goto b
}
if d==0{goto d
}
bL=l2+1
eN= *_i32(a,uint32(l0)+4)
eO= *_i32(a,uint32(l0)+8)
bM=eN*eO
if bM<4{v=d
goto z
}
if E<=bL{v=d
goto z
}
*_i32(a,uint32(d)+12)=1
*_i32(a,uint32(d)+8)=l1
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=l2
v=d+16
z:bN=4
eP=base.I32_div_s(bM,bN)
if uint32(d+eP<<(uint(bN)%32))<=uint32(v){aH=v
goto A
}
if E<=l2{aH=v
goto A
}
*_i32(a,uint32(v)+12)= -1
*_i32(a,uint32(v)+8)=l1
*_i32(a,uint32(v)+4)=l1
*_i32(a,uint32(v))=bL
aH=v+16
A:if uint32(aH)<=uint32(d){aN=d
goto o
}
bO=ah+1
R=aH
bP=x
P:bQ=R-4
ai= *_i32(a,uint32(bQ))
A=R-16
aj= *_i32(a,uint32(A))
c=ai+aj
bR=R-8
aI= *_i32(a,uint32(bR))
bS=R-12
B= *_i32(a,uint32(bS))
if B<0{goto Q
}
a1=B<<2
C=B
R:aJ=0
eQ= *_i32(a,uint32(l0)+uint32(_consts[6]))
if c<eQ{S=aJ
goto e
}
eR= *_i32(a,uint32(l0)+uint32(_consts[7]))
if eR<c{S=aJ
goto e
}
eS= *_i32(a,uint32(l0)+uint32(_consts[8]))
if C<eS{S=aJ
goto e
}
eT= *_i32(a,uint32(l0)+uint32(_consts[9]))
if eT<C{S=aJ
goto e
}
eU= *_i32(a,uint32(l0)+uint32(_consts[4]))
if eU!=0{goto S
}
eY= *_i32(a,uint32(l0))
eZ= *_i32(a,uint32(eY+c<<2))
e0=int32(*_u8(a,uint32(eZ+C)))
S=e0
e:if u!=S{goto T
}
Fn2721(m,l0,C,c,l3)
a=m.M
if 0<C{a1=a1-4
C=C-1
goto R
}
aK= -1
U:if B<=aK{goto V
}
a2=aK+1
if uint32(B)<=uint32(a2){goto W
}
e1= *_i32(a,uint32(l0)+4)
e2= *_i32(a,uint32(l0)+8)
bT=4
e3=base.I32_div_s(e1*e2,bT)
if uint32(d+e3<<(uint(bT)%32))<=uint32(A){goto X
}
if aj<0{goto Y
}
if E<=aj{goto Z
}
*_i32(a,uint32(bS))=a2
*_i32(a,uint32(A))=c
*_i32(a,uint32(bR))=B-1
*_i32(a,uint32(bQ))=0-ai
ak=R
p:bV=B+1
bW=ak
bX=a2
bY=0
aa:r=bV
a3=bY
p=bW
a4=bX
B:if a3==0{goto ab
}
if aI<=r{goto C
}
if aI<r{goto ac
}
b4=aI
ad:fi= *_i32(a,uint32(l0)+uint32(_consts[6]))
a6=r<<2+4
am=r
ae:a7=am+1
aM=0
if c<fi{V=aM
goto f
}
fj= *_i32(a,uint32(l0)+uint32(_consts[7]))
if fj<c{V=aM
goto f
}
fk= *_i32(a,uint32(l0)+uint32(_consts[8]))
if a7<fk{V=aM
goto f
}
fl= *_i32(a,uint32(l0)+uint32(_consts[9]))
if fl<=am{V=aM
goto f
}
fm= *_i32(a,uint32(l0)+uint32(_consts[4]))
if fm!=0{goto af
}
fq= *_i32(a,uint32(l0))
fr= *_i32(a,uint32(fq+c<<2))
fs=int32(*_u8(a,uint32(fr+am+1)))
V=fs
f:if u!=V{goto ag
}
b5=am+1
r=b5
a3=0
a4=b5
goto B
d:return
K:b6= *_i32(a,uint32(l0)+12)
if b6<=l3{goto d
}
goto L
a: *_i32(a,uint32(l0)+uint32(_consts[5]))=b7
goto d
o:Fn11415(m,aN)
a=m.M
ft=m.ExcPending
if ft!=0{goto b
}
goto a
M:b8= *_i32(a,uint32(l0)+uint32(_consts[10]))
if b8==0{goto a
}
b9= *_i32(a,uint32(l0)+uint32(_consts[6]))
if l2<b9{H=0
goto g
}
ca= *_i32(a,uint32(l0)+uint32(_consts[7]))
if ca<l2{H=0
goto g
}
cb= *_i32(a,uint32(l0)+uint32(_consts[8]))
if l1<cb{H=0
goto g
}
a8=0
if aO==a8{H=a8
goto g
}
cc= *_i32(a,uint32(l0)+uint32(_consts[9]))
if cc<l1{H=0
goto g
}
cd= *_i32(a,uint32(l0)+uint32(_consts[11]))
a9=2
ce= *_i32(a,uint32(cd+l2<<(uint(a9)%32)))
cf= *_i32(a,uint32(ce+l1<<(uint(a9)%32)))
H=base.B2i32(cf== -5)
g:if l1<0{goto a
}
if H!=0{goto a
}
if l2<0{goto a
}
W= *_i32(a,uint32(l0)+4)
if W<l1{goto a
}
i= *_i32(a,uint32(l0)+8)
if i<l2{goto a
}
cg=Fn2686(m,i,W)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
if cg!=0{goto a
}
ci= *_i32(a,uint32(l0)+4)
cj= *_i32(a,uint32(l0)+8)
ck=base.I32_div_s(ci*cj,int32(4))
cl=Fn2686(m,16,ck)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
if cl!=0{goto a
}
cn= *_i32(a,uint32(l0)+4)
co= *_i32(a,uint32(l0)+8)
I=Fn11475(m,cn*co,1)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if I==0{goto a
}
cq= *_i32(a,uint32(l0)+4)
cr= *_i32(a,uint32(l0)+8)
ba=4
cs=base.I32_div_s(cq*cr,ba)
e=Fn11474(m,cs<<(uint(ba)%32))
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
if e==0{goto ah
}
bb=l2+1
an=0
cu= *_i32(a,uint32(l0)+uint32(_consts[6]))
if l2<cu{X=an
goto q
}
cv= *_i32(a,uint32(l0)+uint32(_consts[7]))
if cv<l2{X=an
goto q
}
cw= *_i32(a,uint32(l0)+uint32(_consts[8]))
if l1<cw{X=an
goto q
}
cx= *_i32(a,uint32(l0)+uint32(_consts[9]))
if cx<l1{X=an
goto q
}
cy= *_i32(a,uint32(l0)+uint32(_consts[4]))
if cy!=0{goto ai
}
cC= *_i32(a,uint32(l0))
cD= *_i32(a,uint32(cC+l2<<2))
cE=int32(*_u8(a,uint32(cD+l1)))
X=cE
q:ao=X
aj:cF= *_i32(a,uint32(l0)+4)
cG= *_i32(a,uint32(l0)+8)
bd=cF*cG
if bd<4{s=e
goto D
}
if i<=bb{s=e
goto D
}
*_i32(a,uint32(e)+12)=1
*_i32(a,uint32(e)+8)=l1
*_i32(a,uint32(e)+4)=l1
*_i32(a,uint32(e))=l2
s=e+16
D:be=4
cH=base.I32_div_s(bd,be)
if uint32(e+cH<<(uint(be)%32))<=uint32(s){ap=s
goto E
}
if i<=l2{ap=s
goto E
}
*_i32(a,uint32(s)+12)= -1
*_i32(a,uint32(s)+8)=l1
*_i32(a,uint32(s)+4)=l1
*_i32(a,uint32(s))=bb
ap=s+16
E:if uint32(e)<uint32(ap){goto ak
}
al:Fn11415(m,I)
a=m.M
ee=m.ExcPending
if ee==0{aN=e
goto o
}
b:return
ah:aN=I
goto o
ai:cz= *_i32(a,uint32(l0)+uint32(_consts[11]))
bc=2
cA= *_i32(a,uint32(cz+l2<<(uint(bc)%32)))
cB= *_i32(a,uint32(cA+l1<<(uint(bc)%32)))
ao=cB
goto aj
ak:bf=x
bg=x
J=ap
am:bh=J-4
Y= *_i32(a,uint32(bh))
y=J-16
Z= *_i32(a,uint32(y))
b=Y+Z
bi=J-8
aP= *_i32(a,uint32(bi))
bj=J-12
f= *_i32(a,uint32(bj))
if f<0{goto an
}
t=f
aq=I+(b+f*i)
aQ=f<<2
ao:cI=int32(*_u8(a,uint32(aq)))
if cI!=0{goto ap
}
ar=0
cJ= *_i32(a,uint32(l0)+uint32(_consts[6]))
if b<cJ{K=ar
goto h
}
cK= *_i32(a,uint32(l0)+uint32(_consts[7]))
if cK<b{K=ar
goto h
}
cL= *_i32(a,uint32(l0)+uint32(_consts[8]))
if t<cL{K=ar
goto h
}
cM= *_i32(a,uint32(l0)+uint32(_consts[9]))
if cM<t{K=ar
goto h
}
cN= *_i32(a,uint32(l0)+uint32(_consts[4]))
if cN!=0{goto aq
}
cR= *_i32(a,uint32(l0))
cS= *_i32(a,uint32(cR+b<<2))
cT=int32(*_u8(a,uint32(cS+t)))
K=cT
h:if K!=ao{goto ar
}
g= *_i32(a,uint32(l0)+uint32(_consts[10]))
if g==0{goto as
}
cU= *_i32(a,uint32(g)+4)
as=base.I32_rem_s(t,cU)
at=0
cV= *_i32(a,uint32(g)+8)
au=base.I32_rem_s(b,cV)
cW= *_i32(a,uint32(g)+uint32(_consts[6]))
if au<cW{j=at
goto i
}
cX= *_i32(a,uint32(g)+uint32(_consts[7]))
if cX<au{j=at
goto i
}
cY= *_i32(a,uint32(g)+uint32(_consts[8]))
if as<cY{j=at
goto i
}
cZ= *_i32(a,uint32(g)+uint32(_consts[9]))
if cZ<as{j=at
goto i
}
c0= *_i32(a,uint32(g)+uint32(_consts[4]))
if c0!=0{goto at
}
c4= *_i32(a,uint32(g))
c5= *_i32(a,uint32(c4+au<<2))
c6=int32(*_u8(a,uint32(c5+as)))
j=c6
i:c7= *_i32(a,uint32(g)+uint32(_consts[12]))
if c7==j{goto au
}
bl= *_i32(a,uint32(g)+uint32(_consts[4]))
c9= *_i32(a,uint32(l0)+uint32(_consts[4]))
if c9!=0{goto av
}
if bl!=0{goto aw
}
aw=g+j<<2
df= *_i32(a,uint32(aw+16))
dg= *_i32(a,uint32(aw+1040))
dh= *_i32(a,uint32(aw+2064))
di= *_i32(a,uint32(aw)+uint32(_consts[13]))
dj=Fn2718(m,l0,df,dg,dh,di)
a=m.M
bn=dj
ax:aa=bn
r:bo=1
*_u8(a,uint32(aq))=uint8(bo)
Fn2721(m,l0,t,b,aa)
a=m.M
if 0<t{t=t-bo
aq=aq+(0-i)
aQ=aQ-4
goto ao
}
ab= -1
F:if f<=ab{goto ay
}
aS=ab+1
if uint32(f)<=uint32(aS){goto az
}
dk= *_i32(a,uint32(l0)+4)
dl= *_i32(a,uint32(l0)+8)
bp=4
dm=base.I32_div_s(dk*dl,bp)
if uint32(e+dm<<(uint(bp)%32))<=uint32(y){goto aA
}
if Z<0{goto aB
}
if i<=Z{goto aC
}
*_i32(a,uint32(bj))=aS
*_i32(a,uint32(y))=b
bq=1
*_i32(a,uint32(bi))=f-bq
*_i32(a,uint32(bh))=0-Y
ac=J
ad=f+bq
s:bs=ad
bt=aS
bu=ac
bv=f
bw=0
aD:aT=bw
w=bs
aU=bt
o=bu
L=bv
G:if aT==0{goto aE
}
if aP<=L{bG=w
goto aF
}
aY=I+(b+i*(L+1))
aZ=L<<2+4
ag=L
aG:O=ag+1
d2=int32(*_u8(a,uint32(aY)))
if d2==0{goto aH
}
aI:if aP!=O{aY=aY+i
aZ=aZ+4
ag=O
goto aG
}
bG=O
aF:if uint32(e)<uint32(o){bf=bG
bg=aU
J=o
goto am
}
goto al
H:bs=bf
bt=bg
bu=y
bv=br
bw=1
goto aD
an:br=f
goto H
ap:ab=t
goto F
aq:cO= *_i32(a,uint32(l0)+uint32(_consts[11]))
cP= *_i32(a,uint32(cO+b<<2))
cQ= *_i32(a,uint32(cP+aQ))
K=cQ
goto h
ar:ab=t
goto F
as:aa= -1
goto r
at:c1= *_i32(a,uint32(g)+uint32(_consts[11]))
bk=2
c2= *_i32(a,uint32(c1+au<<(uint(bk)%32)))
c3= *_i32(a,uint32(c2+as<<(uint(bk)%32)))
j=c3
goto i
au:c8= *_i32(a,uint32(l0)+uint32(_consts[12]))
aa=c8
goto r
av:if bl!=0{bn=j
goto ax
}
av=g+j<<2
bm=16
da= *_i32(a,uint32(av+bm))
db= *_i32(a,uint32(av)+uint32(_consts[13]))
dc= *_i32(a,uint32(av+1040))
dd= *_i32(a,uint32(av+2064))
aa=da<<(uint(bm)%32)+db<<24+dc<<8+dd
goto r
aw:aR=255
de=Fn2718(m,l0,int32(uint32(j)>>16)&aR,int32(uint32(j)>>8)&aR,j&aR,int32(uint32(j)>>24)&127)
a=m.M
aa=de
goto r
ay:br=ab
goto H
az:ac=y
ad=f+1
goto s
aA:ac=y
ad=f+1
goto s
aB:ac=y
ad=f+1
goto s
aC:ac=y
ad=f+1
goto s
aE:if W<=w{aE=w
D=w
goto w
}
ax=I+(b+w*i)
q=w
aV=w<<2
aJ:dn=int32(*_u8(a,uint32(ax)))
if dn!=0{aE=q
D=q
goto w
}
ay=0
do= *_i32(a,uint32(l0)+uint32(_consts[6]))
if b<do{N=ay
goto j
}
dp= *_i32(a,uint32(l0)+uint32(_consts[7]))
if dp<b{N=ay
goto j
}
dq= *_i32(a,uint32(l0)+uint32(_consts[8]))
if q<dq{N=ay
goto j
}
dr= *_i32(a,uint32(l0)+uint32(_consts[9]))
if dr<q{N=ay
goto j
}
ds= *_i32(a,uint32(l0)+uint32(_consts[4]))
if ds!=0{goto aK
}
dw= *_i32(a,uint32(l0))
dx= *_i32(a,uint32(dw+b<<2))
dy=int32(*_u8(a,uint32(dx+q)))
N=dy
j:if N!=ao{aE=q
D=q
goto w
}
h= *_i32(a,uint32(l0)+uint32(_consts[10]))
if h==0{goto aL
}
dz= *_i32(a,uint32(h)+4)
az=base.I32_rem_s(q,dz)
aA=0
dA= *_i32(a,uint32(h)+8)
aB=base.I32_rem_s(b,dA)
dB= *_i32(a,uint32(h)+uint32(_consts[6]))
if aB<dB{k=aA
goto k
}
dC= *_i32(a,uint32(h)+uint32(_consts[7]))
if dC<aB{k=aA
goto k
}
dD= *_i32(a,uint32(h)+uint32(_consts[8]))
if az<dD{k=aA
goto k
}
dE= *_i32(a,uint32(h)+uint32(_consts[9]))
if dE<az{k=aA
goto k
}
dF= *_i32(a,uint32(h)+uint32(_consts[4]))
if dF!=0{goto aM
}
dJ= *_i32(a,uint32(h))
dK= *_i32(a,uint32(dJ+aB<<2))
dL=int32(*_u8(a,uint32(dK+az)))
k=dL
k:dM= *_i32(a,uint32(h)+uint32(_consts[12]))
if dM==k{goto aN
}
by= *_i32(a,uint32(h)+uint32(_consts[4]))
dO= *_i32(a,uint32(l0)+uint32(_consts[4]))
if dO!=0{goto aO
}
if by!=0{goto aP
}
aD=h+k<<2
dU= *_i32(a,uint32(aD+16))
dV= *_i32(a,uint32(aD+1040))
dW= *_i32(a,uint32(aD+2064))
dX= *_i32(a,uint32(aD)+uint32(_consts[13]))
dY=Fn2718(m,l0,dU,dV,dW,dX)
a=m.M
bA=dY
aQ:ae=bA
t:bB=1
*_u8(a,uint32(ax))=uint8(bB)
Fn2721(m,l0,q,b,ae)
a=m.M
aX=q+bB
if W!=aX{ax=ax+i
q=aX
aV=aV+4
goto aJ
}
aE=aX
D=W
w:dZ= *_i32(a,uint32(l0)+4)
d0= *_i32(a,uint32(l0)+8)
bC=4
d1=base.I32_div_s(dZ*d0,bC)
bD=e+d1<<(uint(bC)%32)
if uint32(bD)<=uint32(o){l=o
goto x
}
bE=b+Y
if bE<0{l=o
goto x
}
if i<=bE{l=o
goto x
}
*_i32(a,uint32(o)+12)=Y
*_i32(a,uint32(o)+4)=aU
*_i32(a,uint32(o))=b
*_i32(a,uint32(o)+8)=D-1
l=o+16
x:bF=aP+1
if D<=bF{af=l
goto u
}
if uint32(bD)<=uint32(l){af=l
goto u
}
if Z<0{af=l
goto u
}
if i<=Z{af=l
goto u
}
*_i32(a,uint32(l)+4)=bF
*_i32(a,uint32(l))=b
*_i32(a,uint32(l)+12)=0-Y
*_i32(a,uint32(l)+8)=D-1
af=l+16
u:aT=1
w=aE
o=af
L=D
goto G
aK:dt= *_i32(a,uint32(l0)+uint32(_consts[11]))
du= *_i32(a,uint32(dt+b<<2))
dv= *_i32(a,uint32(du+aV))
N=dv
goto j
aL:ae= -1
goto t
aM:dG= *_i32(a,uint32(h)+uint32(_consts[11]))
bx=2
dH= *_i32(a,uint32(dG+aB<<(uint(bx)%32)))
dI= *_i32(a,uint32(dH+az<<(uint(bx)%32)))
k=dI
goto k
aN:dN= *_i32(a,uint32(l0)+uint32(_consts[12]))
ae=dN
goto t
aO:if by!=0{bA=k
goto aQ
}
aC=h+k<<2
bz=16
dP= *_i32(a,uint32(aC+bz))
dQ= *_i32(a,uint32(aC)+uint32(_consts[13]))
dR= *_i32(a,uint32(aC+1040))
dS= *_i32(a,uint32(aC+2064))
ae=dP<<(uint(bz)%32)+dQ<<24+dR<<8+dS
goto t
aP:aW=255
dT=Fn2718(m,l0,int32(uint32(k)>>16)&aW,int32(uint32(k)>>8)&aW,k&aW,int32(uint32(k)>>24)&127)
a=m.M
ae=dT
goto t
aR:aT=0
w=O
aU=O
L=ag
goto G
aH:aF=0
d3= *_i32(a,uint32(l0)+uint32(_consts[6]))
if b<d3{P=aF
goto l
}
d4= *_i32(a,uint32(l0)+uint32(_consts[7]))
if d4<b{P=aF
goto l
}
d5= *_i32(a,uint32(l0)+uint32(_consts[8]))
if O<d5{P=aF
goto l
}
d6= *_i32(a,uint32(l0)+uint32(_consts[9]))
if d6<=ag{P=aF
goto l
}
d7= *_i32(a,uint32(l0)+uint32(_consts[4]))
if d7!=0{goto aS
}
eb= *_i32(a,uint32(l0))
ec= *_i32(a,uint32(eb+b<<2))
ed=int32(*_u8(a,uint32(ec+ag+1)))
P=ed
l:if P==ao{goto aR
}
goto aI
aS:d8= *_i32(a,uint32(l0)+uint32(_consts[11]))
d9= *_i32(a,uint32(d8+b<<2))
ea= *_i32(a,uint32(d9+aZ))
P=ea
goto l
N:ej= *_i32(a,uint32(l0)+uint32(_consts[11]))
bH=2
ek= *_i32(a,uint32(ej+l2<<(uint(bH)%32)))
el= *_i32(a,uint32(ek+l1<<(uint(bH)%32)))
u=el
goto c
O:z=l2
aT:F=l1
a0=l1<<2
aU:aG=0
ep= *_i32(a,uint32(l0)+uint32(_consts[6]))
if z<ep{Q=aG
goto m
}
eq= *_i32(a,uint32(l0)+uint32(_consts[7]))
if eq<z{Q=aG
goto m
}
er= *_i32(a,uint32(l0)+uint32(_consts[8]))
if F<er{Q=aG
goto m
}
es= *_i32(a,uint32(l0)+uint32(_consts[9]))
if es<F{Q=aG
goto m
}
et= *_i32(a,uint32(l0)+uint32(_consts[4]))
if et!=0{goto aV
}
ex= *_i32(a,uint32(l0))
ey= *_i32(a,uint32(ex+z<<2))
ez=int32(*_u8(a,uint32(ey+F)))
Q=ez
m:if Q!=u{goto a
}
Fn2721(m,l0,F,z,l3)
a=m.M
eA= *_i32(a,uint32(l0)+4)
bI=1
if F<eA-bI{F=F+bI
a0=a0+4
goto aU
}
eB= *_i32(a,uint32(l0)+8)
bJ=1
if z<eB-bJ{z=z+bJ
goto aT
}
goto a
aV:eu= *_i32(a,uint32(l0)+uint32(_consts[11]))
ev= *_i32(a,uint32(eu+z<<2))
ew= *_i32(a,uint32(ev+a0))
Q=ew
goto m
aW:aN=d
goto o
I:bV=bU
bW=A
bX=bP
bY=1
goto aa
Q:bU=B
goto I
S:eV= *_i32(a,uint32(l0)+uint32(_consts[11]))
eW= *_i32(a,uint32(eV+c<<2))
eX= *_i32(a,uint32(eW+a1))
S=eX
goto e
T:aK=C
goto U
V:bU=aK
goto I
W:ak=A
goto p
X:ak=A
goto p
Y:ak=A
goto p
Z:ak=A
goto p
aX:if uint32(d)<uint32(p){R=p
bP=a4
goto P
}
goto aW
ab:if ah<r{U=r
goto J
}
G=r
a5=r<<2
aY:aL=0
e4= *_i32(a,uint32(l0)+uint32(_consts[6]))
if c<e4{T=aL
goto n
}
e5= *_i32(a,uint32(l0)+uint32(_consts[7]))
if e5<c{T=aL
goto n
}
e6= *_i32(a,uint32(l0)+uint32(_consts[8]))
if G<e6{T=aL
goto n
}
e7= *_i32(a,uint32(l0)+uint32(_consts[9]))
if e7<G{T=aL
goto n
}
e8= *_i32(a,uint32(l0)+uint32(_consts[4]))
if e8!=0{goto aZ
}
fc= *_i32(a,uint32(l0))
fd= *_i32(a,uint32(fc+c<<2))
fe=int32(*_u8(a,uint32(fd+G)))
T=fe
n:if T!=u{U=G
goto J
}
Fn2721(m,l0,G,c,l3)
a=m.M
bZ=G+1
if bO!=bZ{G=bZ
a5=a5+4
goto aY
}
U=bO
J:ff= *_i32(a,uint32(l0)+4)
fg= *_i32(a,uint32(l0)+8)
b0=4
fh=base.I32_div_s(ff*fg,b0)
b1=d+fh<<(uint(b0)%32)
if uint32(b1)<=uint32(p){n=p
goto y
}
b2=c+ai
if b2<0{n=p
goto y
}
if E<=b2{n=p
goto y
}
*_i32(a,uint32(p)+12)=ai
*_i32(a,uint32(p)+4)=a4
*_i32(a,uint32(p))=c
*_i32(a,uint32(p)+8)=U-1
n=p+16
y:b3=aI+1
if U<=b3{al=n
goto v
}
if uint32(b1)<=uint32(n){al=n
goto v
}
if aj<0{al=n
goto v
}
if E<=aj{al=n
goto v
}
*_i32(a,uint32(n)+4)=b3
*_i32(a,uint32(n))=c
*_i32(a,uint32(n)+12)=0-ai
*_i32(a,uint32(n)+8)=U-1
al=n+16
v:r=U
a3=1
p=al
goto B
aZ:e9= *_i32(a,uint32(l0)+uint32(_consts[11]))
fa= *_i32(a,uint32(e9+c<<2))
fb= *_i32(a,uint32(fa+a5))
T=fb
goto n
C:goto aX
ac:b4=r
goto ad
af:fn= *_i32(a,uint32(l0)+uint32(_consts[11]))
fo= *_i32(a,uint32(fn+c<<2))
fp= *_i32(a,uint32(fo+a6))
V=fp
goto f
ag:if b4==a7{goto C
}
a6=a6+4
am=a7
goto ae
}
func Fn4433(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,cI,cJ,cK,b,Q,cL,cM,R,cN,cO,bd,be,cP,c,S int32
var cQ,bf,cR,cS,T,cT,bg,cU,cV,U,cW,cX,bh,bi,cY,q int32
var V,bj,bk,bl,cZ,c0,e,r,d,c1,c2,bm,c3,c4,c5,c6 int32
var W,bn,bo,X,c7,bp,bq,br,B,bs,c8,c9,da,bt,db,s int32
var bu,dc,bv,dd,C,bw,Y,de,bx,df,by,bz,Z,aa,ab,ac int32
var ad,ae,bA,dg,dh,af,ag,ah,bB,ai,di,aj,t,dj,dk,bC int32
var dl,ak,k,u,dm,bD,dn,do,dp,dq,dr,ds,g,bE,bF,al int32
var dt,bG,du,bH,bI,am,an,ao,ap,aq,ar,bJ,dv,dw,as,at int32
var au,bK,av,dx,bL,dy,v,bM,bN,l,aw,D,ax,ay,bO,dz int32
var E,dA,az,bP,aA,bQ,F,aB,aC,aD,bR,dB,dC,aE,aF,G int32
var bS,bT,aG,aH,dD,bU,dE,bV,bW,aI,aJ,aK,aL,aM,aN,bX int32
var dF,dG,aO,aP,aQ,bY,aR,dH,aS,dI,dJ,aT,bZ,dK,b0,b1 int32
var dL,b2,aU,aV,i,w,dM,dN,dO,H,aW,aX,aY,aZ,a0,b3 int32
var dP,dQ,a1,a2,I,b4,b5,b6,dR,dS,dT,dU,a3,x,b7,b8 int32
var b9,ca,cb,cc,cd,a4,dV,dW,ce,cf,dX,dY,a5,J,a6,y int32
var dZ,h,cg,d0,d1,d2,ch,ci,cj,ck,cl,a7,cm,cn,d3,d4 int32
var d5,K,d6,d7,a8,a9,d8,co,cp,cq,n,z,d9,cr,ea,eb int32
var ec,ed,ee,ef,eg,eh,p,f,ei,cs,ej,ct,cu,cv,cw,L int32
var N,O,P,ek int32
var el,em,A,en,j,cx,cy,ba,cz,cA,cB,eo,cC,cD,cE,ep int64
var eq,bb,er,cF,bc,cG,cH,es int64
o=0
cI=m.G0
cJ=m.G4
if cI-cJ<65536{goto v
}
cK=m.G0
b=cK-1104
m.G0=b
Q= *_i32(a,uint32(l0)+28)
if uint32(Q-6)<=4294967292{goto w
}
cM= *(*int32)(unsafe.Add(a,_consts[14]))
R=l0+48
cN=int32(*_u8(a,uint32(l0)+56))
if cN==6{goto x
}
bd=1
be=Fn11520(m,R,bd)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if be==0{cv=R
cw=bd
goto i
}
c=be
y:S=l0- -64
cQ=int32(*_u8(a,uint32(l0)+72))
if cQ==4{goto z
}
bf=2
cR=Fn11526(m,S,b+16,bf)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{ct=S
cu=bf
goto j
}
A:T=l0+80
cT=int32(*_u8(a,uint32(l0)+88))
if cT==4{goto B
}
bg=3
cU=Fn11526(m,T,b+8,bg)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU==0{ct=T
cu=bg
goto j
}
C:if Q==3{e=cM
r=o
goto e
}
U=l0+96
cW=int32(*_u8(a,uint32(l0)+104))
if cW==6{goto D
}
bh=4
bi=Fn11520(m,U,bh)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if bi==0{cv=U
cw=bh
goto i
}
q=bi
E:if Q!=5{e=q
r=o
goto e
}
V=l0+112
bj=int32(*_u8(a,uint32(l0)+120))
if bj!=6{goto F
}
c0= *_i32(a,uint32(V))
e=q
r=c0
e:d=Fn4414(m,r,5)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if d==0{goto c
}
A= *_i64(a,uint32(b)+16)
if A==0{goto G
}
c2= *_i32(a,uint32(d)+20)
bm=c2&7
if bm!=0{goto H
}
c5= *_i32(a,uint32(d))
if 4<uint32(c5-21){goto k
}
c6=int32(*_u8(a,uint32(c)+5))
if c6&2==0{goto k
}
W= *_i32(a,uint32(c)+16)
if W==0{goto I
}
bn=c+20
bo=W
X=bn
J:c7=int32(*_i8(a,uint32(X)))
bp=bo-base.B2i32(c7< -64)
bq=X+1
if uint32(bq)<uint32(bn+W){bo=bp
X=bq
goto J
}
s=bp
j=A
f:cx=base.I64_extend_i32_u(s)
if 0<=j{goto K
}
cy=j+cx
*_i64(a,uint32(b)+16)=cy
ba=cy
bu=0
L:if base.B2i32(bu==0)&base.B2i32(0<=ba)!=0{cz=ba
goto l
}
Fn11511(m,2,8961243,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
c:m.G0=b+1104
return
v:base.Wasm_trap_unreachable()
for{}
g:Fn11503(m,P,O,0,N,L)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto c
w:Fn11502(m,3,5)
a=m.M
cL=m.ExcPending
if cL==0{L=o
N=0
O=o
P=1
goto g
}
a:return
i:L=cv
N=4
O=cw
P=9
goto g
x:cO= *_i32(a,uint32(R))
c=cO
goto y
j:L=ct
N=0
O=cu
P=9
goto g
z:el= *_i64(a,uint32(S))
*_i64(a,uint32(b)+16)=el
goto A
B:em= *_i64(a,uint32(T))
*_i64(a,uint32(b)+8)=em
goto C
D:cX= *_i32(a,uint32(U))
q=cX
goto E
F:if bj==1{e=q
r=o
goto e
}
bk=5
bl=Fn11520(m,V,bk)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if bl!=0{e=q
r=bl
goto e
}
L=V
N=5
O=bk
P=9
goto g
l:cA= *_i64(a,uint32(b)+8)
if cA<0{goto M
}
cF=cz
bc=cA
N:v=c+20
*_i32(a,uint32(b)+60)=v
bM= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+56)=bM
bN=0
*_i32(a,uint32(b)+52)=bN
l=base.I32_wrap_i64(cF)
if bM!=0{goto O
}
P:if l==0{goto Q
}
K= *_i32(a,uint32(c)+16)
if d==22922128{goto m
}
if uint32(l)<uint32(K){goto m
}
d6= *(*int32)(unsafe.Add(a,_consts[14]))
p=d6
h:if p==0{goto c
}
f=p
b: *_i32(a,uint32(l1))=f
ei= *_i32(a,uint32(f)+4)
if ei&64!=0{goto R
}
cs=262
S: *_i32(a,uint32(l1)+8)=cs
goto c
G:cz=0
goto l
H:c3= *_i32(a,uint32(c)+16)
c4=base.I32_div_u_s(c3,bm)
s=c4
j=A
goto f
k: *_i32(a,uint32(b)+64)=c+20
br= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+24)=br
B=0
*_i32(a,uint32(b)+588)=B
if br==B{s=B
j=A
goto f
}
bs=B
T:c8= *_i32(a,uint32(d)+32)
c9=m.T0[c8].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b- -64,b+24,b+592,128,b+588)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bt=c9+bs
db= *_i32(a,uint32(b)+24)
if db!=0{bs=bt
goto T
}
en= *_i64(a,uint32(b)+16)
s=bt
j=en
goto f
I:s=0
j=A
goto f
K:ba=j
bu=base.B2i32(uint64(cx)<uint64(j))
goto L
U:Fn11511(m,3,8961243,0)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
goto c
M:bv=0
Fn10898(m,bv,8192,9045221,bv)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
C=c+20
*_i32(a,uint32(b)+64)=C
bw= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+24)=bw
*_i32(a,uint32(b)+588)=0
if bw!=0{goto V
}
cB=0
W:eo= *_i64(a,uint32(b)+8)
cC=cB+eo
*_i64(a,uint32(b)+8)=cC
cD= *_i64(a,uint32(b)+16)
if 0<cD{goto X
}
bb=cC
Y:if bb<0{goto U
}
er= *_i64(a,uint32(b)+16)
cF=er
bc=bb
goto N
V:Y=o
Z:de= *_i32(a,uint32(d)+32)
bx=m.T0[de].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b- -64,b+24,b+592,128,b+588)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if bx!=0{goto aa
}
ai=Y
ab:di= *_i32(a,uint32(b)+24)
if di!=0{Y=ai
goto Z
}
cB=base.I64_extend_i32_u(ai)
goto W
aa:by=bx
bz=Y
ac:Z=1
aa=by-Z
ab= *_i32(a,uint32(b+592+aa<<2))
if uint32(ab)<4352{ah=Z
goto n
}
ac=126
ad=0
ad:ae=int32(uint32(ac+ad)>>1)
bA=ae<<3
dg= *_i32(a,uint32(bA)+uint32(_consts[15]))
if uint32(ab)<uint32(dg){goto ae
}
dh= *_i32(a,uint32(bA)+uint32(_consts[16]))
if uint32(ab)<=uint32(dh){goto af
}
af=ac
ag=ae+1
ag:if uint32(ag)<uint32(af){ac=af
ad=ag
goto ad
}
ah=Z
n:bB=ah+bz
if aa!=0{by=aa
bz=bB
goto ac
}
ai=bB
goto ab
ae:af=ae
ag=ad
goto ag
af:ah=2
goto n
X:aj=base.I32_wrap_i64(cD)
if aj!=0{goto ah
}
ai:dj= *(*int32)(unsafe.Add(a,_consts[14]))
g=dj
d: *_i32(a,uint32(b)+64)=g+20
bE= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+24)=bE
bF=0
*_i32(a,uint32(b)+588)=bF
if bE!=0{goto aj
}
cE=0
ak:ep= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=ep-cE
bL= *_i32(a,uint32(g)+4)
if bL&64!=0{goto o
}
if bL&128!=0{goto al
}
Fn11415(m,g)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
o:eq= *_i64(a,uint32(b)+8)
bb=eq
goto Y
p:dk= *_i32(a,uint32(d)+20)
bC=dk&7
if bC!=0{goto am
}
dr=Fn4424(m,C,t,0,aj,d)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
g=dr
goto d
ah:t= *_i32(a,uint32(c)+16)
if d==22922128{goto p
}
if t!=0{goto p
}
goto ai
am:if t==0{goto an
}
ak=aj*bC
if uint32(ak)<uint32(t){goto ao
}
k=t
ap:if 2<=uint32(k){goto aq
}
if ak==0{goto ar
}
dp=int32(*_u8(a,uint32(C)))
dq= *_i32(a,uint32(dp<<2)+uint32(_consts[17]))
g=dq
goto d
an:dl= *(*int32)(unsafe.Add(a,_consts[14]))
g=dl
goto d
ao:k=ak
goto ap
aq:u=Fn11465(m,k,1,24)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i32(a,uint32(u)+16)=k
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
bD=u+20
if k!=0{goto as
}
at:dn=0
*_u8(a,uint32(k+bD))=uint8(dn)
g=u
goto d
as:base.MemoryCopy(m,bD,C,k)
goto at
ar:do= *(*int32)(unsafe.Add(a,_consts[14]))
g=do
goto d
aj:al=bF
au:dt= *_i32(a,uint32(d)+32)
bG=m.T0[dt].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b- -64,b+24,b+592,128,b+588)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if bG!=0{goto av
}
av=al
aw:dx= *_i32(a,uint32(b)+24)
if dx!=0{al=av
goto au
}
cE=base.I64_extend_i32_u(av)
goto ak
av:bH=bG
bI=al
ax:am=1
an=bH-am
ao= *_i32(a,uint32(b+592+an<<2))
if uint32(ao)<4352{au=am
goto q
}
ap=126
aq=0
ay:ar=int32(uint32(ap+aq)>>1)
bJ=ar<<3
dv= *_i32(a,uint32(bJ)+uint32(_consts[15]))
if uint32(ao)<uint32(dv){goto az
}
dw= *_i32(a,uint32(bJ)+uint32(_consts[16]))
if uint32(ao)<=uint32(dw){goto aA
}
as=ap
at=ar+1
aB:if uint32(at)<uint32(as){ap=as
aq=at
goto ay
}
au=am
q:bK=au+bI
if an!=0{bH=an
bI=bK
goto ax
}
av=bK
goto aw
az:as=ar
at=aq
goto aB
aA:au=2
goto q
al:Fn38023(m,g)
a=m.M
goto o
aC:eg=int32(*_u8(a,uint32(co)))
eh= *_i32(a,uint32(eg<<2)+uint32(_consts[17]))
p=eh
goto h
aD:ed= *_i32(a,uint32(c)+16)
ee=Fn4424(m,v,ed,l,-1,d)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
p=ee
goto h
O:cG=4026531840
if uint64(cG)<=uint64(bc){goto aE
}
cH=bc
aF:aw=base.I32_wrap_i64(cH)
D=l
ax=bN
ay=aw
bO=1
aG:dz= *_i32(a,uint32(d)+32)
E=m.T0[dz].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+60,b+56,b- -64,128,b+52)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if uint32(E)<=uint32(D){goto aH
}
az=D
bP=ax
aA=ay
aI:bQ=1
F= *_i32(a,uint32(b- -64+az<<2))
if uint32(F)<4352{G=bQ
goto r
}
aB=126
aC=0
aJ:aD=int32(uint32(aB+aC)>>1)
bR=aD<<3
dB= *_i32(a,uint32(bR)+uint32(_consts[15]))
if uint32(F)<uint32(dB){goto aK
}
dC= *_i32(a,uint32(bR)+uint32(_consts[16]))
if uint32(F)<=uint32(dC){goto aL
}
aE=aB
aF=aD+1
aM:if uint32(aF)<uint32(aE){aB=aE
aC=aF
goto aJ
}
G=bQ
r:if uint32(aA)<uint32(G){goto aN
}
cj=aA-G
ck=bP|base.B2i32(F== -1)
cl=az+1
if cl!=E{az=cl
bP=ck
aA=cj
goto aI
}
a7=ck
cm=cj
cn=0
aO:d3= *_i32(a,uint32(b)+56)
if d3!=0{D=cn
ax=a7
ay=cm
bO=0
goto aG
}
if a7&1!=0{goto aD
}
goto P
aE:cH=cG
goto aF
aH:a7=ax
cm=ay
cn=D-E
goto aO
aK:aE=aD
aF=aC
goto aM
aL:G=2
goto r
aN:bS=e+20
*_i32(a,uint32(b)+588)=bS
bT= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+584)=bT
aG=0
*_i32(a,uint32(b)+580)=aG
if bT!=0{goto aP
}
aS=aG
aQ:if uint32(aw)<=uint32(aS){goto aR
}
*_i64(a,uint32(b)+32)=0
es= *(*int64)(unsafe.Add(a,_consts[18]))
aT=aw-aS
bZ=Fn11462(m,aT+21)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
*_i64(a,uint32(b)+40)=base.I64_rotl(es,int64(32))
*_i32(a,uint32(b)+48)=bZ
b0=bZ+20
*_i32(a,uint32(b)+24)=b0
*_i32(a,uint32(b)+28)=b0+aT
if bO==0{goto aS
}
b2=1
aT:aU=b2
aV=aT
i=l
w=E
s:if aU==0{goto aU
}
if uint32(i)<uint32(w){goto aV
}
ch=aV
ci=i-w
aW:aU=0
aV=ch
i=ci
goto s
aP:aH=aG
aX:dD= *_i32(a,uint32(d)+32)
bU=m.T0[dD].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+588,b+584,b+592,128,b+580)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if bU!=0{goto aY
}
aR=aH
aZ:dH= *_i32(a,uint32(b)+584)
if dH!=0{aH=aR
goto aX
}
aS=aR
goto aQ
aY:bV=bU
bW=aH
a0:aI=1
aJ=bV-aI
aK= *_i32(a,uint32(b+592+aJ<<2))
if uint32(aK)<4352{aQ=aI
goto t
}
aL=126
aM=0
a1:aN=int32(uint32(aL+aM)>>1)
bX=aN<<3
dF= *_i32(a,uint32(bX)+uint32(_consts[15]))
if uint32(aK)<uint32(dF){goto a2
}
dG= *_i32(a,uint32(bX)+uint32(_consts[16]))
if uint32(aK)<=uint32(dG){goto a3
}
aO=aL
aP=aN+1
a4:if uint32(aP)<uint32(aO){aL=aO
aM=aP
goto a1
}
aQ=aI
t:bY=aQ+bW
if aJ!=0{bV=aJ
bW=bY
goto a0
}
aR=bY
goto aZ
a2:aO=aN
aP=aM
goto a4
a3:aQ=2
goto t
aR:dI=int32(*_u8(a,uint32(e)+4))
if dI&64!=0{f=e
goto b
}
dJ= *_i32(a,uint32(e))
*_i32(a,uint32(e))=dJ+1
f=e
goto b
aS: *_i32(a,uint32(b)+60)=v
b1=0
*_i32(a,uint32(b)+52)=b1
dL= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+56)=dL
b2=b1
goto aT
aU:dM= *_i32(a,uint32(d)+32)
dN=m.T0[dM].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+60,b+56,b- -64,128,b+52)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
aU=1
w=dN
goto s
aV:H=i
aW=aV
a5:aX= *_i32(a,uint32(b- -64+H<<2))
if uint32(aX)<4352{I=1
goto u
}
aY=126
aZ=0
a6:a0=int32(uint32(aY+aZ)>>1)
b3=a0<<3
dP= *_i32(a,uint32(b3)+uint32(_consts[15]))
if uint32(aX)<uint32(dP){goto a7
}
dQ= *_i32(a,uint32(b3)+uint32(_consts[16]))
if uint32(aX)<=uint32(dQ){I=2
goto u
}
a1=aY
a2=a0+1
a8:if uint32(a2)<uint32(a1){aY=a1
aZ=a2
goto a6
}
I=1
u:if uint32(aW)<uint32(I){goto a9
}
b4=aW-I
b5=H+1
if b5!=w{H=b5
aW=b4
goto a5
}
b6=0
dR= *_i32(a,uint32(d)+36)
m.T0[dR].(func(*base.Module,int32,int32,int32,int32))(m,i<<2+(b- -64),w-i,b+24,b6)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
ch=b4
ci=b6
goto aW
a9:dT= *_i32(a,uint32(d)+36)
m.T0[dT].(func(*base.Module,int32,int32,int32,int32))(m,b- -64+i<<2,H-i,b+24,1)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
a3= *_i32(a,uint32(b)+24)
x= *_i32(a,uint32(e)+16)
if x!=0{goto ba
}
a6=a3
bb:y= *_i32(a,uint32(b)+48)
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=94489280513
*_i32(a,uint32(y)+16)=a6-y-20
dZ=0
*_u8(a,uint32(a6))=uint8(dZ)
f=y
goto b
a7:a1=a0
a2=aZ
goto a8
bc:h= *_i32(a,uint32(b)+48)
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
cg= *_i32(a,uint32(b)+24)
*_i32(a,uint32(h)+16)=cg-h-20
d0=0
*_u8(a,uint32(cg))=uint8(d0)
if d!=23248256{f=h
goto b
}
d1= *_i32(a,uint32(b)+44)
if d1==4{f=h
goto b
}
d2= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=d2|512
f=h
goto b
ba:b7= *_i32(a,uint32(b)+28)
if uint32(b7-a3)<uint32(x){goto bd
}
a5=a3
J=x
be:if J!=0{goto bf
}
bg:a6=a5+J
goto bb
bd:b8= *_i32(a,uint32(b)+48)
b9=1
ca=b7-b8-20
cb=int32(uint32(ca)>>(uint(b9)%32))
if uint32(x)<uint32(cb){goto bh
}
cc=x
bi:cd=cc+ca
a4=Fn11479(m,b8,b9,cd,21)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if a4==0{goto bc
}
dW= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=a4
ce=20
cf=a4+ce
*_i32(a,uint32(b)+28)=cf+cd
dX= *_i32(a,uint32(e)+16)
dY= *_i32(a,uint32(b)+24)
a5=dY-dW+cf-ce
J=dX
goto be
bh:cc=cb
goto bi
bf:base.MemoryCopy(m,a5,bS,J)
goto bg
Q:d4=int32(*_u8(a,uint32(c)+4))
if d4&64==0{d5= *_i32(a,uint32(c))
*_i32(a,uint32(c))=d5+1
f=c
goto b
}
f=c
goto b
m:d7= *_i32(a,uint32(d)+20)
a8=d7&7
if a8!=0{goto bj
}
eb=Fn4424(m,v,K,l,-1,d)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
p=eb
goto h
bj:a9=a8*l
if uint32(K)<=uint32(a9){goto bk
}
co=a9+v
cp=0-a8
cq=K-a9
if uint32(cp)<uint32(cq){goto bl
}
n=cq
bm:if uint32(n)<2{goto aC
}
z=Fn11465(m,n,1,24)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(z)+16)=n
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
cr=z+20
if n!=0{goto bn
}
bo:ea=0
*_u8(a,uint32(n+cr))=uint8(ea)
f=z
goto b
bk:d8= *(*int32)(unsafe.Add(a,_consts[14]))
p=d8
goto h
bl:n=cp
goto bm
bn:base.MemoryCopy(m,cr,co,n)
goto bo
R:cs=6
goto S
}
func Fn5026(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b3,b4,b5,b,L,b6,aD,e,b7,b8,b9,ca,aE,cb,cc int32
var k,aF,cd,ce,N,cf,cg,aG,ch,ci,w,aH,O,aI,cj,ck int32
var cl,cm,aJ,cn,co,cp,x,y,cq,cr,cs,ct,cu,cv,cw,aK int32
var cx,cy,cz,cA,c,i,P,cB,cC,cD,cE,cF,Q,aL,cG,cH int32
var cI,aM,cJ,aN,z,cK,aO,cL,cM,g,R,aP,cN,aQ,aR,aS int32
var S,l,T,n,U,cO,cP,V,aT,aU,aV,A,B,cQ,cR,cS int32
var aW,cT,aX,cU,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,f,cV int32
var cW,W,cX,a8,X,a9,C,D,ba,cY,cZ,bb,Y,bc,Z,E int32
var c0,bd,c1,u,c2,aa,c3,c4,c5,c6,c7,be,c8,ab,c9,bf int32
var bg,da,db,dc,dd,de,df,dg,dh,ac,ad,di,dj,dk,dl,dm int32
var bh,dn,do,dp,dq,dr,bi,ds,dt,ae,du,bj,dv,af,dw,dx int32
var dy,ag,dz,ah,bk,bl,bm,dA,dB,bn,dC,dD,dE,bo,ai,aj int32
var bp,dF,dG,bq,dH,dI,dJ,br,ak,al,bs,bt,dK,dL,bu,dM int32
var dN,dO,bv,am,an,bw,dP,dQ,bx,dR,dS,dT,by,ao,bz,bA int32
var dU,dV,dW,F,ap,aq,ar,as,at,bB,dX,dY,dZ,d0,au,j int32
var d1,d2,d3,d4,d5,d6,bC,bD,bE,bF,o,h,p,q,r,s int32
var G,d7,d8,av,aw,d9,bG,bH,ea,eb,ec,ed,ee,ef,eg,eh int32
var ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,bI,ew int32
var ex,ey,ez,eA,bJ,eB,eC,t,eD,H,eE,ax,eF,eG,eH,ay int32
var eI,bK,eJ,eK,eL,eM,eN,bL,eO,eP,eQ,eR,eS,bM,eT,eU int32
var eV,eW,eX,bN,eY,eZ,e0,e1,e2,az,e3,e4,e5,aA,aB,e6 int32
var e7,bO,e8,e9,fa,fb,bP,fc,fd,fe,bQ,ff,fg,fh,fi,fj int32
var I,J,bR,fk,K,fl,fm,bS,fn,fo,bT,fp,v,fq,fr,bU int32
var fs,bV,ft int32
var bW,fu,fv,fw,fx,fy,bX,fz,fA,aC,fB,fC,fD,bY,bZ,b0 int64
var b1,fE,fF,b2,fG,fH int64
_,_,_,_,_,_,_,_,_,_,_,_,_=cW,c5,c9,dl,dZ,d5,ec,e0,fa,fi,fl,fm,fz
d=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto y
}
b5=m.G0
b=b5-320
m.G0=b
L=l0+16
b6=int32(*_u8(a,uint32(l0)+24))
if b6==8{goto z
}
aD=0
A: *_i32(a,uint32(b)+316)=aD
e=0
*_i32(a,uint32(b)+312)=e
*_i32(a,uint32(b)+308)=e
*_i32(a,uint32(b)+304)=e
*_i32(a,uint32(b)+300)=e
*_i32(a,uint32(b)+296)=e
*_i32(a,uint32(b)+292)=e
*_i32(a,uint32(b)+288)=e
*_i32(a,uint32(b)+284)=e
*_i32(a,uint32(b)+280)=e
*_i32(a,uint32(b)+276)=e
bW=0
*_i64(a,uint32(b)+264)=bW
*_i64(a,uint32(b)+256)=bW
b7=1
*_u8(a,uint32(b)+255)=uint8(b7)
if l3==e{goto j
}
b8= *_i32(a,uint32(l0)+28)
if b8!=0{goto j
}
b9= *_i32(a,uint32(L))
ca= *_i32(a,uint32(b9-8))
if ca!=0{goto B
}
Fn4972(m,l0,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
b:m.G0=b+320
return
y:base.Wasm_trap_unreachable()
for{}
z:aD=L
goto A
j:k=0
*_i32(a,uint32(b)+304)=k
*_i32(a,uint32(b)+296)=k
*_i32(a,uint32(b)+300)=k
*_i32(a,uint32(b)+308)=k
*_i32(a,uint32(b)+312)=k
aF= *_i32(a,uint32(l0)+28)
if l2==k{goto C
}
cl=int32(*_u8(a,uint32(l0)+24))
cm= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+132)=cm
*_i32(a,uint32(b+144))=b+308
*_i32(a,uint32(b+148))=b+288
*_i32(a,uint32(b+152))=b+304
*_i32(a,uint32(b+156))=b+284
*_i32(a,uint32(b+160))=b+300
*_i32(a,uint32(b+164))=b+280
*_i32(a,uint32(b+168))=b+264
*_i32(a,uint32(b+172))=b+255
*_i32(a,uint32(b+176))=b+296
*_i32(a,uint32(b+180))=b+276
*_i32(a,uint32(b+184))=b+256
*_i32(a,uint32(b)+128)=b+316
*_i32(a,uint32(b)+136)=b+312
*_i32(a,uint32(b)+140)=b+292
if cl==8{goto D
}
aJ=0
E:cn=Fn11539(m,aF,aJ,8805188,b+128)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn== -1{goto b
}
cp= *_i32(a,uint32(b)+316)
x= *_i32(a,uint32(cp))
y= *_i32(a,uint32(x-8))
if y==0{goto F
}
ct= *_i32(a,uint32(y)+8)
if ct==0{goto G
}
aK= *_i32(a,uint32(y))
cx= *_i32(a,uint32(aK))
if cx==0{goto H
}
fu= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b)+256)=fu&4294901759
c=aK
i=y
P=d
k:fv= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b)+256)=fv|131072
cB= *_i32(a,uint32(b)+276)
if cB!=0{goto I
}
J:cD= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+296)=cD
K:cE=int32(*_u8(a,uint32(b)+255))
if cE==0{goto L
}
M:fx=int64(*(*uint16)(unsafe.Add(a,_consts[21])))
*_i64(a,uint32(b)+264)=fx
N:cF= *_i32(a,uint32(b)+304)
if cF==0{goto O
}
P:cH= *_i32(a,uint32(b)+308)
if cH==0{goto Q
}
R:aM= *_i32(a,uint32(b)+312)
if aM!=0{goto S
}
T:aN= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(b)+312)=aN
z=aN
U:if i==0{g=z
goto e
}
cK= *_i32(a,uint32(c))
if cK==0{g=z
goto e
}
aO= *_i32(a,uint32(i)+8)
if uint32(aO)<2{g=z
goto e
}
Fn4943(m,c,1,aO)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(i)+8)=1
cM= *_i32(a,uint32(b)+312)
g=cM
e:R=0
if g!=0{goto V
}
aP=9844351
W:cN=Fn37997(m,aP)
a=m.M
if uint32(cN)<3{o=d
h=R
p=d
q=d
r=d
s=d
G=d
goto f
}
aQ=9361258
aR=int32(*_u8(a,uint32(g)))
if aR!=0{goto X
}
aV=aQ
Y:A=aV
B=0
g:cQ=Fn37838(m,B)
a=m.M
cR=int32(*_u8(a,uint32(A)))
cS=Fn37838(m,cR)
a=m.M
if cQ-cS!=0{o=d
h=R
p=d
q=d
r=d
s=d
G=d
goto f
}
aW=g+2
*_i32(a,uint32(b)+312)=aW
cT=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if cT==0{goto Z
}
aY=1
*_u8(a,uint32(c)+12)=uint8(aY)
aZ= *_i32(a,uint32(b)+308)
if aZ!=0{goto aa
}
a0=9844351
ab: *_i32(a,uint32(b+112))=a0
a1= *_i32(a,uint32(b)+300)
if a1!=0{goto ac
}
a2=9844351
ad: *_i32(a,uint32(b+116))=a2
a3= *_i32(a,uint32(b)+304)
if a3!=0{goto ae
}
a4=9844351
af: *_i32(a,uint32(b+120))=a4
*_i32(a,uint32(b)+96)=aW
a5= *_i32(a,uint32(b)+296)
if a5!=0{goto ag
}
a6=9844351
ah: *_i32(a,uint32(b)+100)=a6
fy= *_i64(a,uint32(b)+264)
*_i64(a,uint32(b)+104)=fy
a7=0
f=Fn13852(m,a7,8605795,b+96)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(c)+4)=f
cW=28089568
bX= *_i64(a,uint32(f)+8)
if bX==0{goto ai
}
aC=bX
aj:W= *(*int32)(unsafe.Add(a,_consts[24]))
cX= *(*int32)(unsafe.Add(a,_consts[25]))
a8= *_i32(a,uint32(W+(cX|base.I32_wrap_i64(aC))<<2))
if a8== -1{goto ak
}
X=a8+W
a9= *_i32(a,uint32(X)+24)
if a9==f{Z=X
goto l
}
C=X
D=a9
al:fB= *_i64(a,uint32(C)+16)
if fB!=aC{goto h
}
if D==0{goto h
}
ba= *_i32(a,uint32(D)+16)
cY= *_i32(a,uint32(f)+16)
if ba!=cY{goto h
}
cZ=Fn37983(m,D+20,f+20,ba)
a=m.M
if cZ==0{Z=C
goto l
}
h:bb= *_i32(a,uint32(C)+12)
if bb== -1{goto am
}
Y=bb+W
bc= *_i32(a,uint32(Y)+24)
if bc!=f{C=Y
D=bc
goto al
}
Z=Y
l:E=Z
m:if E!=0{goto an
}
au=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(20)))
j=Fn38022(m,au)
a=m.M
if j==0{goto i
}
d1=int32(*_u8(a,uint32(j-4)))
if d1&3==0{goto i
}
if au==0{goto i
}
base.MemoryFill(m,j,int32(0),au)
i:bY=0
*_i64(a,uint32(j)+8)=bY
*_i64(a,uint32(j))=bY
d2=1
*_u8(a,uint32(j)+16)=uint8(d2)
d3= *_i32(a,uint32(f)+16)
d4= *(*int32)(unsafe.Add(a,_consts[26]))
d5=Fn13514(m,f+20,d3,j,d4)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
ao:bC=0
ap:bD=bC
bE=aY
bF=0
aq:o=bD
h=bE
p=bF
q=d
r=d
s=d
G=d
f:bZ= *(*int64)(unsafe.Add(a,_consts[27]))
if bZ== -1{goto n
}
b0= *(*int64)(unsafe.Add(a,_consts[28]))
if b0<bZ{goto n
}
*_i64(a,uint32(b)+80)=b0
Fn10898(m,0,2,9531767,b+80)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
c:v= *_i32(a,uint32(c)+4)
if v!=0{goto ar
}
as:if P!=0{goto at
}
o: *_i32(a,uint32(l1)+8)=2
goto b
B:aE=0
Fn13876(m,aE,8992082,aE)
a=m.M
cb=m.ExcPending
if cb==0{goto b
}
a:return
C: *_i32(a,uint32(b+236))=b+276
*_i32(a,uint32(b+232))=b+296
*_i32(a,uint32(b+228))=b+255
*_i32(a,uint32(b+224))=b+264
*_i32(a,uint32(b+220))=b+280
*_i32(a,uint32(b+216))=b+300
*_i32(a,uint32(b+212))=b+284
*_i32(a,uint32(b+208))=b+304
*_i32(a,uint32(b)+204)=b+288
*_i32(a,uint32(b)+200)=b+308
*_i32(a,uint32(b)+196)=b+292
*_i32(a,uint32(b)+192)=b+312
cd=Fn11538(m,aF,9600402,b+192)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd== -1{goto b
}
N= *_i32(a,uint32(b)+316)
if l3!=0{goto au
}
if N!=0{goto p
}
O=0
q:aI=1
cj=Fn11470(m,aI,20)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
c=cj
i=O
P=aI
goto k
p:ci= *_i32(a,uint32(N))
w= *_i32(a,uint32(ci-8))
if w==0{goto av
}
aH= *_i32(a,uint32(w))
if aH!=0{c=aH
i=w
P=d
goto k
}
O=w
goto q
au:cf= *_i32(a,uint32(N))
cg= *_i32(a,uint32(cf-8))
if cg==0{goto p
}
aG=0
Fn13876(m,aG,8992082,aG)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
av:O=0
goto q
D:aJ=L
goto E
F:cq= *_i32(a,uint32(x)+16)
cr= *_i32(a,uint32(cq)+4)
*_i32(a,uint32(b))=cr
Fn13876(m,0,9048228,b)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
G:cu= *_i32(a,uint32(x)+16)
cv= *_i32(a,uint32(cu)+4)
*_i32(a,uint32(b)+16)=cv
Fn13876(m,0,9022407,b+16)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto b
H:cy= *_i32(a,uint32(x)+16)
cz= *_i32(a,uint32(cy)+4)
*_i32(a,uint32(b)+32)=cz
Fn13876(m,0,9022407,b+32)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto b
I:cC= *_i32(a,uint32(b)+296)
if cC!=0{goto K
}
goto J
L:fw= *_i64(a,uint32(b)+264)
if fw!=0{goto N
}
goto M
O:Q= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+304)=Q
if Q!=0{goto aw
}
aL=9844351
ax:cG=Fn37997(m,aL)
a=m.M
*_i32(a,uint32(b)+284)=cG
goto P
aw:aL=Q
goto ax
Q:cI= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+308)=cI
goto R
S:cJ= *_i32(a,uint32(b)+292)
if cJ!=0{z=aM
goto U
}
goto T
d:if i==0{goto ay
}
K=i
az: *_i32(a,uint32(K)+8)=2
if J&(l2|I)==1{goto aA
}
aB: *_i32(a,uint32(c)+8)=0
fm=27985424
fH= *(*int64)(unsafe.Add(a,_consts[28]))
*(*int64)(unsafe.Add(a,_consts[28]))=fH+1
bS= *_i32(a,uint32(b)+316)
if bS!=0{goto aC
}
fo= *(*int32)(unsafe.Add(a,_consts[19]))
bT=Fn5112(m,fo)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=bT
*_i32(a,uint32(bT-8))=K
goto b
V:aP=g
goto W
X:aS=1
S=g+aS
l=aQ
T=aS
n=aR
aD:U=int32(*_u8(a,uint32(l)))
if U==0{A=l
B=n
goto g
}
if T==0{A=l
B=n
goto g
}
if n!=U{goto aE
}
aF:V=1
aT=l+V
aU=int32(*_u8(a,uint32(S)))
if aU!=0{S=S+V
l=aT
T=T-V
n=aU
goto aD
}
aV=aT
goto Y
aE:cO=Fn37838(m,n)
a=m.M
cP=Fn37838(m,U)
a=m.M
if cO!=cP{A=l
B=n
goto g
}
goto aF
Z:aX=0
Fn10898(m,aX,2,8803793,aX)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
bD=d
bE=R
bF=0
goto aq
aa:a0=aZ
goto ab
ac:a2=a1
goto ad
ae:a4=a3
goto af
ag:a6=a5
goto ah
ai:fz=Fn13772(m,f)
a=m.M
fA= *_i64(a,uint32(f)+8)
aC=fA
goto aj
ak:E=0
goto m
am:E=0
goto m
an:c0= *(*int32)(unsafe.Add(a,_consts[26]))
bd= *_i32(a,uint32(E))
c1= *_i32(a,uint32(bd)+16)
if c0!=c1{bC=a7
goto ap
}
u= *_i32(a,uint32(bd)+20)
c2= *_i32(a,uint32(u))
if c2==0{goto ao
}
aa= *_i32(a,uint32(c))
if aa!=0{goto aG
}
aH:c7= *_i32(a,uint32(u)+12)
be=c7-4
*_i32(a,uint32(u)+12)=be
c8= *_i32(a,uint32(u))
ab=1
*_i32(a,uint32(u))=c8-ab
c9=27985448
fC= *(*int64)(unsafe.Add(a,_consts[31]))
*(*int64)(unsafe.Add(a,_consts[31]))=fC-1
bf= *_i32(a,uint32(be))
*_i32(a,uint32(c))=bf
bg= *_i32(a,uint32(bf))
da= *_i32(a,uint32(b)+308)
db= *_i32(a,uint32(b)+304)
dc= *_i32(a,uint32(b)+300)
dd= *_i32(a,uint32(b)+284)
de= *_i32(a,uint32(bg)+864)
df= *_i32(a,uint32(de)+64)
dg=m.T0[df].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bg,da,db,dc,ab,dd)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
ac= *_i32(a,uint32(c))
ad= *_i32(a,uint32(ac))
if dg==0{goto aI
}
dz= *_i32(a,uint32(ad)+4)
ah= *_i32(a,uint32(dz))
bk=int32(*_u8(a,uint32(ah)+4))
if bk!=1{goto aJ
}
bm= *_i32(a,uint32(ah)+24)
if bm!=0{goto aK
}
bo=ac
ai=ah
aj=d
aL:bp= *_i32(a,uint32(ai)+28)
if bp!=0{goto aM
}
br=bo
ak=ai
al=d
aN:bs=0
bt= *_i32(a,uint32(ak)+32)
if bt!=0{goto aO
}
bv=br
am=bs
an=ak
aP:bw= *_i32(a,uint32(an)+36)
if bw!=0{goto aQ
}
by=bv
ao=bs
bz=an
aR:bA= *_i32(a,uint32(bz)+40)
if bA==0{goto aS
}
dU=Fn11471(m,bA)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(c))
F=dW
ap=am
aq=ao
ar=dU
as=aj
at=al
r:bB=1
dX= *_i32(a,uint32(F)+8)
dY= *_i32(a,uint32(dX)+12)
dZ=m.T0[dY].(func(*base.Module,int32,int32)int32)(m,F,bB)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
*_i32(a,uint32(c))=0
o=ap
h=bB
p=aq
q=ar
r=as
s=at
G=bk
goto f
aG:c3= *_i32(a,uint32(aa)+8)
c4= *_i32(a,uint32(c3)+12)
c5=m.T0[c4].(func(*base.Module,int32,int32)int32)(m,aa,1)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto aH
aI:di= *_i32(a,uint32(ad)+864)
dj= *_i32(a,uint32(di)+172)
m.T0[dj].(func(*base.Module,int32))(m,ad)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=27985440
fD= *(*int64)(unsafe.Add(a,_consts[32]))
*(*int64)(unsafe.Add(a,_consts[32]))=fD+1
dm= *_i32(a,uint32(c))
bh= *_i32(a,uint32(dm))
dn= *_i32(a,uint32(bh)+864)
do= *_i32(a,uint32(dn)+68)
dp=m.T0[do].(func(*base.Module,int32)int32)(m,bh)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(c))
bi= *_i32(a,uint32(dr))
ds= *_i32(a,uint32(bi)+864)
dt= *_i32(a,uint32(ds)+72)
ae=m.T0[dt].(func(*base.Module,int32)int32)(m,bi)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[33]))=base.I64_extend_i32_u(dp)
bj= *(*int32)(unsafe.Add(a,_consts[34]))
if bj!=0{goto aT
}
aU:af=0
if ae==af{ag=af
goto s
}
dw=int32(*_u8(a,uint32(ae)))
if dw==0{ag=af
goto s
}
dx=Fn11471(m,ae)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
ag=dx
s: *(*int32)(unsafe.Add(a,_consts[34]))=ag
I=0
J=ab
goto d
aT:Fn11415(m,bj)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto aU
aJ:bl=0
F=ac
ap=bl
aq=bl
ar=d
as=d
at=d
goto r
aK:dA=Fn11471(m,bm)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
bn= *_i32(a,uint32(c))
dC= *_i32(a,uint32(bn))
dD= *_i32(a,uint32(dC)+4)
dE= *_i32(a,uint32(dD))
bo=bn
ai=dE
aj=dA
goto aL
aM:dF=Fn11471(m,bp)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
bq= *_i32(a,uint32(c))
dH= *_i32(a,uint32(bq))
dI= *_i32(a,uint32(dH)+4)
dJ= *_i32(a,uint32(dI))
br=bq
ak=dJ
al=dF
goto aN
aO:dK=Fn11471(m,bt)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bu= *_i32(a,uint32(c))
dM= *_i32(a,uint32(bu))
dN= *_i32(a,uint32(dM)+4)
dO= *_i32(a,uint32(dN))
bv=bu
am=dK
an=dO
goto aP
aQ:dP=Fn11471(m,bw)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bx= *_i32(a,uint32(c))
dR= *_i32(a,uint32(bx))
dS= *_i32(a,uint32(dR)+4)
dT= *_i32(a,uint32(dS))
by=bx
ao=dP
bz=dT
goto aR
aS:F=by
ap=am
aq=ao
ar=0
as=aj
at=al
goto r
n:b1= *(*int64)(unsafe.Add(a,_consts[35]))
if h&base.B2i32(b1!= -1)==0{goto t
}
fE= *(*int64)(unsafe.Add(a,_consts[31]))
fF= *(*int64)(unsafe.Add(a,_consts[32]))
b2=fE+fF
if b2<b1{goto t
}
*_i64(a,uint32(b)+64)=b2
Fn10898(m,0,2,9531705,b- -64)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto c
t:av= *_i32(a,uint32(c))
if av==0{goto aV
}
bG=av
aW:if G==0{goto u
}
bH= *_i32(a,uint32(bG))
ea= *_i32(a,uint32(bH)+864)
eb= *_i32(a,uint32(ea)+184)
ec=m.T0[eb].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bH,r,s,o,p,q)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if r!=0{goto aX
}
aY:if s!=0{goto aZ
}
a0:if o!=0{goto a1
}
a2:if p!=0{goto a3
}
a4:if q==0{goto u
}
Fn11415(m,q)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
u:ej= *_i32(a,uint32(c))
ek= *_i32(a,uint32(b)+312)
el= *_i32(a,uint32(b)+308)
em= *_i32(a,uint32(b)+304)
en= *_i32(a,uint32(b)+284)
eo= *_i32(a,uint32(b)+300)
ep= *_i32(a,uint32(b)+280)
eq= *_i32(a,uint32(b)+264)
er= *_i32(a,uint32(b)+296)
es= *_i32(a,uint32(b)+256)
et=Fn10648(m,ej,ek,el,em,en,eo,ep,eq,er,es)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(c))
bI= *_i32(a,uint32(ev))
ew= *_i32(a,uint32(bI)+864)
ex= *_i32(a,uint32(ew)+68)
ey=m.T0[ex].(func(*base.Module,int32)int32)(m,bI)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA= *_i32(a,uint32(c))
bJ= *_i32(a,uint32(eA))
eB= *_i32(a,uint32(bJ)+864)
eC= *_i32(a,uint32(eB)+72)
t=m.T0[eC].(func(*base.Module,int32)int32)(m,bJ)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[33]))=base.I64_extend_i32_u(ey)
H= *(*int32)(unsafe.Add(a,_consts[34]))
if et==0{goto a5
}
if H!=0{goto a6
}
a7:az=0
if t==az{aA=az
goto v
}
e3=int32(*_u8(a,uint32(t)))
if e3==0{aA=az
goto v
}
e4=Fn11471(m,t)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
aA=e4
v:aB=base.B2i32(av==0)
*(*int32)(unsafe.Add(a,_consts[34]))=aA
e6=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
*_i32(a,uint32(b)+248)=e6
e7= *_i32(a,uint32(c))
bO= *_i32(a,uint32(e7))
e8= *_i32(a,uint32(bO)+864)
e9= *_i32(a,uint32(e8)+144)
fa=m.T0[e9].(func(*base.Module,int32,int32,int32)int32)(m,bO,8,b+248)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
bP= *(*int32)(unsafe.Add(a,_consts[37]))
if bP==0{I=aB
J=h
goto d
}
fc=Fn10881(m,bP)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc!=0{I=aB
J=h
goto d
}
fe= *_i32(a,uint32(c))
bQ= *_i32(a,uint32(fe))
ff= *(*int32)(unsafe.Add(a,_consts[37]))
fg= *_i32(a,uint32(bQ)+864)
fh= *_i32(a,uint32(fg)+144)
fi=m.T0[fh].(func(*base.Module,int32,int32,int32)int32)(m,bQ,43,ff)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
I=aB
J=h
goto d
aV:aw=Fn10649(m,h)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(c))=aw
if aw==0{goto c
}
bG=aw
goto aW
aX:Fn11415(m,r)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto aY
aZ:Fn11415(m,s)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto a0
a1:Fn11415(m,o)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto a2
a3:Fn11415(m,p)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto a4
a5:if H!=0{goto a8
}
a9:ax=0
if t==ax{ay=ax
goto w
}
eF=int32(*_u8(a,uint32(t)))
if eF==0{ay=ax
goto w
}
eG=Fn11471(m,t)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
ay=eG
w: *(*int32)(unsafe.Add(a,_consts[34]))=ay
eI= *_i32(a,uint32(c))
bK= *_i32(a,uint32(eI))
eJ= *_i32(a,uint32(bK)+864)
eK= *_i32(a,uint32(eJ)+76)
eL=m.T0[eK].(func(*base.Module,int32)int32)(m,bK)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN= *_i32(a,uint32(c))
bL= *_i32(a,uint32(eN))
eO= *_i32(a,uint32(bL)+864)
eP= *_i32(a,uint32(eO)+68)
eQ=m.T0[eP].(func(*base.Module,int32)int32)(m,bL)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS= *_i32(a,uint32(c))
bM= *_i32(a,uint32(eS))
eT= *_i32(a,uint32(bM)+864)
eU= *_i32(a,uint32(eT)+72)
eV=m.T0[eU].(func(*base.Module,int32)int32)(m,bM)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
*_i32(a,uint32(b)+48)=eV
Fn5024(m,eL,eQ,8635152,b+48)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if l2!=0{goto c
}
bN= *_i32(a,uint32(c))
eY= *_i32(a,uint32(bN)+8)
eZ= *_i32(a,uint32(eY)+12)
e0=m.T0[eZ].(func(*base.Module,int32,int32)int32)(m,bN,2)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
*_i32(a,uint32(c))=0
goto c
a8:Fn11415(m,H)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto a9
a6:Fn11415(m,H)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
goto a7
ay:bR=Fn11470(m,1,12)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
*_i32(a,uint32(bR))=c
K=bR
goto az
aA:fl=27985440
fG= *(*int64)(unsafe.Add(a,_consts[32]))
*(*int64)(unsafe.Add(a,_consts[32]))=fG+1
goto aB
aC:fn= *_i32(a,uint32(bS))
*_i32(a,uint32(fn-8))=K
*_i32(a,uint32(l1)+8)=3
goto b
ar:fq=int32(*_u8(a,uint32(v)+4))
if fq&64!=0{goto x
}
fr= *_i32(a,uint32(v))
bU=fr-1
*_i32(a,uint32(v))=bU
if bU!=0{goto x
}
Fn11415(m,v)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
x:bV=0
*_u8(a,uint32(c)+12)=uint8(bV)
*_i32(a,uint32(c)+4)=bV
goto as
at:Fn11415(m,c)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
goto o
goto o
}
func Fn5247(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,bv,b,r,az,A,j,k,aA,l,n,bw,bx,by,bz,E int32
var bA,bB,aB,bC,bD,S,bE,bF,aC,B,bG,T,bH,bI,aD,bJ int32
var bK,bL,bM,U,aE,bN,aF,aG,bO,bP,bQ,bR,bS,aH,aI,bT int32
var bU,bV,aJ,aK,bW,bX,bY,bZ,b0,b1,b2,b3,aL,aM,f,d int32
var e,aN,g,h,b4,V,b5,b6,F,b7,c,b8,s,b9,W,ca int32
var aO,cb,cc,aP,cd,ce,X,G,cf,Y,cg,ch,aQ,p,aR,ci int32
var C,cj,ck,cl,cm,cn,co,aS,cp,cq,cr,cs,ct,aT,t,cu int32
var Z,cv,aU,cw,cx,aV,cy,cz,aa,H,cA,ab,cB,cC,aW,q int32
var aX,cD,D,cE,cF,cG,cH,cI,cJ,aY,cK,cL,cM,cN,cO,aZ int32
var cP,cQ,cR,cS,cT,u,ac,cU,a0,ad,a1,I,J,a2,cV,cW int32
var a3,ae,a4,af,ag,cX,cY,v,ah,cZ,a5,ai,a6,K,L,a7 int32
var c0,c1,a8,aj,a9,ak,al,c2,c3,w,am,c4,ba,an,bb,N int32
var O,bc,c5,c6,bd,ao,be,ap,aq,bf,ar,bg,c7,P,c8,bh int32
var c9,da,as,db,Q,dc,x,dd,de,df,dg,dh,bi,bj,at,bk int32
var bl,di,au,dj,dk,dl,dm,dn,do,y int32
var o,dp,dq,bm,dr,bn,R,bo,ds,bp,dt,du,av,i,dv,dw int64
var bq,dx,dy,br,bs,dz,dA,aw,dB,bt,dC,dD,ax,dE,bu,dF int64
var dG,ay,dH,dI,dJ,dK,dL,dM,dN int64
_,_,_,_,_,_,_,_=bX,b4,cS,cX,c2,dz,dC,dF
z=0
bv=m.G0
b=bv-224
m.G0=b
r=l0+24
az= -1
A=z
j=z
k=z
aA=z
l=z
n=z
o=0
y:if az==1{goto z
}
bw=int32(*_u8(a,uint32(l0)+28))
if bw!=0{goto k
}
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=A
bx= *(*int32)(unsafe.Add(a,_consts[38]))
by=m.T0[bx].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{goto k
}
E=0
*_i32(a,uint32(l2))=E
bA= *(*int32)(unsafe.Add(a,_consts[39]))
if bA!=0{y=E
goto b
}
bB= *_i32(a,uint32(l0)+20)
aB=bB+20
if base.B2i32(l1!=8)==0{goto A
}
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=A
Fn13863(m,1,aB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
y=E
b:m.G0=b+224
return y
l:y=0
goto b
B: *_i32(a,uint32(l2))=df
goto l
a:dh=int32(m.ExcTag)
dM=int64(m.ExcVals[0])
m.ExcPending=0
if dh==0{goto C
}
m.ExcPending=1
D:return 0
c: *_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
de= *(*int32)(unsafe.Add(a,_consts[40]))
df=m.T0[de].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto B
m:if aN==0{goto E
}
*(*int32)(unsafe.Add(a,_consts[41]))=d
bh=0
*(*int32)(unsafe.Add(a,_consts[42]))=bh
*(*int32)(unsafe.Add(a,_consts[43]))=e
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(bh)
*_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
Fn13875(m)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
Fn13860(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:f=A
d=j
e=k
aN=aA
g=l
h=n
i=o
goto m
k:S= *_i32(a,uint32(l0)+24)
if S==0{goto n
}
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
bE= *_i32(a,uint32(S)+16)
bF= *(*int32)(unsafe.Add(a,_consts[45]))
aC= *(*int32)(unsafe.Add(a,_consts[46]))
if aC!=0{goto F
}
G:aE=0
H:if aE==0{goto n
}
bN=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if bN==0{goto I
}
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
aG= *(*int32)(unsafe.Add(a,_consts[48]))
dq= *_i64(a,uint32(aG)+16)
*_i64(a,uint32(aG)+16)=dq+1
bO=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if bO!=1{goto o
}
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
o: *_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
bP= *(*int32)(unsafe.Add(a,_consts[40]))
bQ=m.T0[bP].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l2))=bQ
y=0
goto b
A: *_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=A
Fn13863(m,2,aB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
y=E
goto b
n:bm= *(*int64)(unsafe.Add(a,_consts[49]))
bS=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if bS!=0{goto p
}
dr= *(*int64)(unsafe.Add(a,_consts[51]))
if dr!=0{goto p
}
bn=0
if bm<=bn{av=bn
goto d
}
p: *_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
aH=0
*_i32(a,uint32(b)+188)=aH
if 0<bm{goto J
}
aI=aH
K:R=Fn5234(m,l0,aI)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if R==0{goto c
}
bo= *(*int64)(unsafe.Add(a,_consts[51]))
if bo!=0{goto L
}
M:bp= *(*int64)(unsafe.Add(a,_consts[49]))
if bp<=0{av=R
goto d
}
bU= *_i32(a,uint32(b)+188)
if uint32(bU)<=uint32(base.I32_wrap_i64(bp)){av=R
goto d
}
bV=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if bV==0{goto N
}
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
aK= *(*int32)(unsafe.Add(a,_consts[48]))
du= *_i64(a,uint32(aK)+16)
*_i64(a,uint32(aK)+16)=du+1
bW=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if bW!=1{goto c
}
*_i32(a,uint32(b)+196)=l
*_i32(a,uint32(b)+192)=j
*_i32(a,uint32(b)+200)=n
*_i32(a,uint32(b)+204)=k
*_i64(a,uint32(b)+208)=o
*_i32(a,uint32(b)+220)=r
goto c
F:B=aC
O:bG= *_i32(a,uint32(B))
T=Fn695(m,0,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if T!=0{goto P
}
U=B
Q:if U!=0{B=U
goto O
}
goto G
P:bI= *_i32(a,uint32(B))
aD=0
bJ=Fn675(m,bI,S+20,bE,aD,aD,T,bF)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn696(m,T)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if 0<=bJ{aE=1
goto H
}
bM= *_i32(a,uint32(B)+4)
U=bM
goto Q
I:aF= *(*int32)(unsafe.Add(a,_consts[48]))
dp= *_i64(a,uint32(aF)+16)
*_i64(a,uint32(aF)+16)=dp+1
goto o
d:bX=28089328
bY= *(*int32)(unsafe.Add(a,_consts[41]))
*(*int32)(unsafe.Add(a,_consts[41]))=b+16
bZ= *(*int32)(unsafe.Add(a,_consts[43]))
b0= *(*int32)(unsafe.Add(a,_consts[52]))
b1= *_i32(a,uint32(b0)+20)
b2= *(*int32)(unsafe.Add(a,_consts[53]))
b3= *_i32(a,uint32(b2)+20)
aL=b+16
aM=b+12
if aM==0{goto R
}
*_i32(a,uint32(aL)+4)=1
*_i32(a,uint32(aL))=aM
f=r
d=bY
e=bZ
aN=0
g=b1
h=b3
i=av
goto m
J:aI=b+188
goto K
L:ds= *(*int64)(unsafe.Add(a,_consts[54]))
if ds-bo<R{goto c
}
goto M
N:aJ= *(*int32)(unsafe.Add(a,_consts[48]))
dt= *_i64(a,uint32(aJ)+16)
*_i64(a,uint32(aJ)+16)=dt+1
goto c
R:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(c))=x
dK= *_i64(a,uint32(x)+8)
if dK!=0{y=c
goto b
}
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
dd= *_i32(a,uint32(x)+16)
dL=Fn13773(m,x+20,dd)
a=m.M
*_i64(a,uint32(x)+8)=dL
y=c
goto b
q:dc= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=dc+1
x=Q
goto e
S:as= *_i32(a,uint32(l0)+20)
db=int32(*_u8(a,uint32(as)+4))
if db&64!=0{x=as
goto e
}
Q=as
goto q
E:b4=28088664
V= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[42]))=V|270436
b5= *(*int32)(unsafe.Add(a,_consts[55]))
if b5!=0{goto T
}
U: *_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
b6= *(*int32)(unsafe.Add(a,_consts[40]))
F=m.T0[b6].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l2))=F
*(*int32)(unsafe.Add(a,_consts[42]))=V
*(*int32)(unsafe.Add(a,_consts[41]))=d
*(*int32)(unsafe.Add(a,_consts[43]))=e
if F==0{goto l
}
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
c=Fn5162(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
base.MemoryCopy(m,c+4,F,int32(156))
*_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
*_i32(a,uint32(b)+200)=h
s= *(*int32)(unsafe.Add(a,_consts[56]))
b9= *_i32(a,uint32(s)+20)
W=b9-h
if W!=0{goto V
}
W: *_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
*_i32(a,uint32(b)+196)=g
t= *(*int32)(unsafe.Add(a,_consts[57]))
cu= *_i32(a,uint32(t)+20)
Z=cu-g
if Z!=0{goto X
}
Y: *_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
Fn5165(m,c)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
Fn11415(m,F)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if cR==1{goto Z
}
aa:c7=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if c7==1{goto ab
}
ac:P= *_i32(a,uint32(f))
if P==0{goto S
}
c8=int32(*_u8(a,uint32(P)+4))
if c8&64==0{Q=P
goto q
}
x=P
goto e
T: *(*int32)(unsafe.Add(a,_consts[42]))=V|274548
goto U
V:ca= *_i32(a,uint32(s)+48)
aO=0
*_i32(a,uint32(s)+48)=aO
cb= *_i32(a,uint32(c)+108)
Fn13270(m,c+160,W,aO)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
aP=0-W<<5
if aP!=0{goto ad
}
ae: *_i32(a,uint32(s)+48)=ca
goto W
ad:cd= *_i32(a,uint32(s)+16)
ce= *_i32(a,uint32(s)+20)
X=aP
af:G=X+(cd+ce<<5)
cf=int32(*_u8(a,uint32(G+8)))
if cf==0{goto f
}
Y= *_i32(a,uint32(G))
cg=int32(*_u8(a,uint32(Y)))
if cg!=2{goto f
}
ch= *_i32(a,uint32(Y)+104)
if ch!=cb{goto f
}
aQ= *_i32(a,uint32(c)+180)
*_i32(a,uint32(c)+180)=aQ+1
p= *_i32(a,uint32(G+24))
aR=aQ<<5
ci= *_i32(a,uint32(c)+176)
C=aR+ci
*_i32(a,uint32(C)+8)=13
*_i32(a,uint32(C))=Y
cj=int32(*_u8(a,uint32(p)+4))
if cj&64!=0{goto ag
}
ck= *_i32(a,uint32(c)+168)
*_i32(a,uint32(c)+168)=ck& -17
cl=int32(*_u8(a,uint32(p)+4))
if cl&64==0{goto ah
}
ai:dv= *_i64(a,uint32(p)+8)
if dv==0{cn= *_i32(a,uint32(p)+16)
dw=Fn13773(m,p+20,cn)
a=m.M
*_i64(a,uint32(p)+8)=dw
}
ag: *_i32(a,uint32(C)+24)=p
bq= *_i64(a,uint32(p)+8)
*_i64(a,uint32(C)+16)=bq
co= *_i32(a,uint32(c)+172)
aS=(co|base.I32_wrap_i64(bq))<<2
cp= *_i32(a,uint32(c)+176)
cq= *_i32(a,uint32(aS+cp))
*_i32(a,uint32(C)+12)=cq
cr= *_i32(a,uint32(c)+176)
*_i32(a,uint32(cr+aS))=aR
cs= *_i32(a,uint32(c)+184)
*_i32(a,uint32(c)+184)=cs+1
Fn13308(m,s,G)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
f:aT=X+32
if aT!=0{X=aT
goto af
}
goto ae
ah:cm= *_i32(a,uint32(p))
*_i32(a,uint32(p))=cm+1
goto ai
X:cv= *_i32(a,uint32(t)+48)
aU=0
*_i32(a,uint32(t)+48)=aU
cw= *_i32(a,uint32(c)+108)
Fn13270(m,c+216,Z,aU)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aV=0-Z<<5
if aV!=0{goto aj
}
ak: *_i32(a,uint32(t)+48)=cv
goto Y
aj:cy= *_i32(a,uint32(t)+16)
cz= *_i32(a,uint32(t)+20)
aa=aV
al:H=aa+(cy+cz<<5)
cA=int32(*_u8(a,uint32(H+8)))
if cA==0{goto g
}
ab= *_i32(a,uint32(H))
cB=int32(*_u8(a,uint32(ab)))
if cB!=2{goto g
}
cC= *_i32(a,uint32(ab)+360)
if cC!=cw{goto g
}
aW= *_i32(a,uint32(c)+236)
*_i32(a,uint32(c)+236)=aW+1
q= *_i32(a,uint32(H+24))
aX=aW<<5
cD= *_i32(a,uint32(c)+232)
D=aX+cD
*_i32(a,uint32(D)+8)=13
*_i32(a,uint32(D))=ab
cE=int32(*_u8(a,uint32(q)+4))
if cE&64!=0{goto am
}
cF= *_i32(a,uint32(c)+224)
*_i32(a,uint32(c)+224)=cF& -17
cG=int32(*_u8(a,uint32(q)+4))
if cG&64==0{goto an
}
ao:dx= *_i64(a,uint32(q)+8)
if dx==0{cI= *_i32(a,uint32(q)+16)
dy=Fn13773(m,q+20,cI)
a=m.M
*_i64(a,uint32(q)+8)=dy
}
am: *_i32(a,uint32(D)+24)=q
br= *_i64(a,uint32(q)+8)
*_i64(a,uint32(D)+16)=br
cJ= *_i32(a,uint32(c)+228)
aY=(cJ|base.I32_wrap_i64(br))<<2
cK= *_i32(a,uint32(c)+232)
cL= *_i32(a,uint32(aY+cK))
*_i32(a,uint32(D)+12)=cL
cM= *_i32(a,uint32(c)+232)
*_i32(a,uint32(cM+aY))=aX
cN= *_i32(a,uint32(c)+240)
*_i32(a,uint32(c)+240)=cN+1
Fn13308(m,t,H)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
g:aZ=aa+32
if aZ!=0{aa=aZ
goto al
}
goto ak
an:cH= *_i32(a,uint32(q))
*_i32(a,uint32(q))=cH+1
goto ao
Z: *_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
cS=28089216
cT= *(*int32)(unsafe.Add(a,_consts[59]))
u= *_i32(a,uint32(cT)+292)
bs= *_i64(a,uint32(u)+8)
if bs==0{goto ap
}
aw=bs
aq:ac= *(*int32)(unsafe.Add(a,_consts[60]))
cU= *(*int32)(unsafe.Add(a,_consts[61]))
a0= *_i32(a,uint32(ac+(cU|base.I32_wrap_i64(aw))<<2))
if a0== -1{goto ar
}
ad=a0+ac
a1= *_i32(a,uint32(ad)+24)
if a1==u{af=ad
goto r
}
I=ad
J=a1
as:dB= *_i64(a,uint32(I)+16)
if dB!=aw{goto h
}
if J==0{goto h
}
a2= *_i32(a,uint32(J)+16)
cV= *_i32(a,uint32(u)+16)
if a2!=cV{goto h
}
cW=Fn37983(m,J+20,u+20,a2)
a=m.M
if cW==0{af=I
goto r
}
h:a3= *_i32(a,uint32(I)+12)
if a3== -1{goto at
}
ae=a3+ac
a4= *_i32(a,uint32(ae)+24)
if a4!=u{I=ae
J=a4
goto as
}
af=ae
r:ag=af
s: *_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
cX=28089216
cY= *(*int32)(unsafe.Add(a,_consts[59]))
v= *_i32(a,uint32(cY)+296)
bt= *_i64(a,uint32(v)+8)
if bt==0{goto au
}
ax=bt
av:ah= *(*int32)(unsafe.Add(a,_consts[60]))
cZ= *(*int32)(unsafe.Add(a,_consts[61]))
a5= *_i32(a,uint32(ah+(cZ|base.I32_wrap_i64(ax))<<2))
if a5== -1{goto aw
}
ai=a5+ah
a6= *_i32(a,uint32(ai)+24)
if a6==v{ak=ai
goto t
}
K=ai
L=a6
ax:dE= *_i64(a,uint32(K)+16)
if dE!=ax{goto i
}
if L==0{goto i
}
a7= *_i32(a,uint32(L)+16)
c0= *_i32(a,uint32(v)+16)
if a7!=c0{goto i
}
c1=Fn37983(m,L+20,v+20,a7)
a=m.M
if c1==0{ak=K
goto t
}
i:a8= *_i32(a,uint32(K)+12)
if a8== -1{goto ay
}
aj=a8+ah
a9= *_i32(a,uint32(aj)+24)
if a9!=v{K=aj
L=a9
goto ax
}
ak=aj
t:al=ak
u: *_i32(a,uint32(b)+192)=d
*_i32(a,uint32(b)+196)=g
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+204)=e
*_i64(a,uint32(b)+208)=i
*_i32(a,uint32(b)+220)=f
c2=28089216
c3= *(*int32)(unsafe.Add(a,_consts[59]))
w= *_i32(a,uint32(c3)+300)
bu= *_i64(a,uint32(w)+8)
if bu==0{goto az
}
ay=bu
aA:am= *(*int32)(unsafe.Add(a,_consts[60]))
c4= *(*int32)(unsafe.Add(a,_consts[61]))
ba= *_i32(a,uint32(am+(c4|base.I32_wrap_i64(ay))<<2))
if ba== -1{goto aB
}
an=ba+am
bb= *_i32(a,uint32(an)+24)
if bb==w{ap=an
goto v
}
N=an
O=bb
aC:dH= *_i64(a,uint32(N)+16)
if dH!=ay{goto j
}
if O==0{goto j
}
bc= *_i32(a,uint32(O)+16)
c5= *_i32(a,uint32(w)+16)
if bc!=c5{goto j
}
c6=Fn37983(m,O+20,w+20,bc)
a=m.M
if c6==0{ap=N
goto v
}
j:bd= *_i32(a,uint32(N)+12)
if bd== -1{goto aD
}
ao=bd+am
be= *_i32(a,uint32(ao)+24)
if be!=w{N=ao
O=be
goto aC
}
ap=ao
v:aq=ap
w:bf=base.B2i32(ag!=0)
if al!=0{goto aE
}
ar=bf
aF:if aq!=0{goto aG
}
bg=ar
aH: *_i32(a,uint32(c)+280)=bg
goto aa
ap:dz=Fn13772(m,u)
a=m.M
dA= *_i64(a,uint32(u)+8)
aw=dA
goto aq
ar:ag=0
goto s
at:ag=0
goto s
au:dC=Fn13772(m,v)
a=m.M
dD= *_i64(a,uint32(v)+8)
ax=dD
goto av
aw:al=0
goto u
ay:al=0
goto u
az:dF=Fn13772(m,w)
a=m.M
dG= *_i64(a,uint32(w)+8)
ay=dG
goto aA
aB:aq=0
goto w
aD:aq=0
goto w
aE:ar=bf|2
goto aF
aG:bg=ar|4
goto aH
ab: *_i64(a,uint32(c)+288)=i
dI= *(*int64)(unsafe.Add(a,_consts[62]))
dJ= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(c)+352)=dI+dJ
goto ac
C:bi=int32(dM)
m.G0=b
bj= *_i32(a,uint32(bi+4))
at= *_i32(a,uint32(bi))
bk=b+12
bl= *_i32(a,uint32(at)+4)
if bl==0{goto x
}
if bk==0{goto x
}
di= *_i32(a,uint32(at))
if di==bk{goto aI
}
au=0
aJ:if au!=0{goto aK
}
Fn14365(m,at,bj)
a=m.M
do=m.ExcPending
if do!=0{goto D
}
base.Wasm_trap_unreachable()
for{}
x:base.Wasm_trap_unreachable()
for{}
aI:au=bl
goto aJ
aK:dj= *_i32(a,uint32(b)+220)
dN= *_i64(a,uint32(b)+208)
dk= *_i32(a,uint32(b)+204)
dl= *_i32(a,uint32(b)+200)
dm= *_i32(a,uint32(b)+196)
dn= *_i32(a,uint32(b)+192)
az=au
A=dj
j=dn
k=dk
aA=bj
l=dm
n=dl
o=dN
goto y
}
func Fn5761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,c2,b,aU,c3,c4,c5,c6,c,c7,c8,aV,c9,aW,aa,ab int32
var da,aX,db,aY,dc,dd,de,df,dg,dh,aZ,a0,di,a1,dj,a2 int32
var I,dk,a3,J,dl,dm,a4,dn,do,a5,dp,dq,dr,a6,a7,a8 int32
var a9,ds,dt,du,dv,ba,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF int32
var dG,dH,dI,ac,dJ,dK,dL,bb,dM,bc,bd,dN,be,dO,dP,ad int32
var ae,bf,bg,af,bh,t,x,bi,ag,bj,k,bk,bl,bm,bn,ah int32
var n,bo,ai,aj,ak,al,am,bp,K,dQ,dR,bq,dS,dT,dU,dV int32
var dW,dX,an,br,dY,dZ,bs,bt,bu,bv,L,bw,d0,d1,d2,d3 int32
var d4,d5,d6,d7,N,ao,bx,by,bz,bA,d8,l,ap,d9,ea,eb int32
var d,f,ec,bB,bC,bD,ed,bE,bF,ee,ef,bG,bH,bI,O,P int32
var eg,bJ,bK,y,aq,eh,ei,ej,ek,el,bL,bM,Q,bN,bO,bP int32
var u,v,em,bQ,bR,en,q,bS,bT,bU,eo,ep,eq,er,es,bV int32
var z,h,et,eu,R,ar,as,S,ev,bW,T,bX,ew,bY,A,B int32
var ex,at,bZ,C,b0,au,av,aw,b1,b2,b3,ax,b4,ay,b5,ey int32
var b6,b7,ez,az,eA,b8,b9,ca,eB,eC,eD,eE,cb,eF,eG,g int32
var eH,eI,eJ,eK,eL,eM,eN,eO,eP,aA,eQ,cc,aB,cd,U,V int32
var ce,eR,eS,cf,aC,cg,aD,aE,eT,eU,eV,eW,eX,aF,eY,ch int32
var aG,ci,W,X,cj,eZ,e0,ck,aH,cl,aI,D,j,aJ,Y,aK int32
var e1,cm,aL,aM,aN,cn,co,cp,aO,cq,aP,e2,e3,e4,cr,e5 int32
var cs,e6,e7,e8,ct,e9,fa,fb,o,E,F,e,G,cu,fc,fd int32
var fe,ff,fg,cv,cw,fh,aQ,fi,fj,fk,fl,fm,fn,fo,fp,fq int32
var cx,cy,fr,fs,ft,fu,cz,fv,fw,fx,fy,fz,cA,fA,fB,fC int32
var fD,fE,fF,fG,fH,fI,cB,fJ,fK,fL,fM,fN,fO,fP,fQ,fR int32
var fS,fT,fU,fV,cC,fW,cD,fX,cE,fY,cF,fZ,cG,f0,f1,f2 int32
var cH,f3,f4,f5,r,cI,f6,cJ,f7,i,aR,f8,f9,ga,gb,cK int32
var gc,gd,w,ge,cL,gf,cM,gg,gh,H int32
var gi,cN,cO,gj,gk,gl,gm,gn,gp,gq,gr,s,cP,p,gs,cQ int64
var gt,cR,gu,cS,gv,cT,gw,cU,gx,cV,gy,cW,gz,cX,cY,cZ int64
var c0,gA,gB,aS,gC,c1,gD,gE,aT,gF int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=c5,ds,dw,dH,d0,d5,eg,ep,er,eB,eP,eV,eX,ff,fn,fy
_,_,_,_,_,_,_,_,_=fF,fJ,fL,fO,fS,f4,gc,gA,gD
Z=0
c2=m.G0
b=c2-4512
m.G0=b
*(*int64)(unsafe.Add(a,_consts[63]))=0
*(*int32)(unsafe.Add(a,_consts[64]))=Z
aU=Fn11160(m,Z)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if aU==0{goto O
}
c=Fn11470(m,1,272)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
*_i32(a,uint32(c)+208)=l3
c8=int32(*_u16(a,uint32(c)+268))
aV=c8& -129
c9=int32(*_u16(a,uint32(l0)+268))
aW=aV|c9&128
switch l1-2{case 0:goto P
case 1:goto Q
default:aa=aV
}
v: *_u16(a,uint32(c)+268)=uint16(aa)
ab=c+40
Fn13253(m,ab,128,4334,0)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
aX=0
Fn13253(m,c+152,4,aX,aX)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
aY=0
Fn13253(m,c+96,4,aY,aY)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(c)+220)=aU
dd= *_i32(a,uint32(l0))
*_i32(a,uint32(c))=dd
de= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(c)+12)=de
df=int32(*_u16(a,uint32(c)+268))
dg=int32(*_u16(a,uint32(l0)+268))
dh=df&65534|dg&1
*_u16(a,uint32(c)+268)=uint16(dh)
aZ=240
a0=c+aZ
Fn5837(m,a0,l0+aZ)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
a1= *_i32(a,uint32(l0)+60)
if a1!=0{goto R
}
S: *_i32(a,uint32(b)+uint32(_consts[65]))=l2
bu=0
*_i32(a,uint32(b)+uint32(_consts[66]))=bu
*_i32(a,uint32(b)+uint32(_consts[67]))=bu
if l2!=0{goto T
}
bv=0
*_i32(a,uint32(b)+uint32(_consts[68]))=bv
L=int32(*_u16(a,uint32(c)+268))
if L&32==bv{goto U
}
if L&128!=0{goto V
}
bw=8692109
W:z=bw
h: *_i32(a,uint32(b)+uint32(_consts[65]))=z
X:h= *_i32(a,uint32(c))
et=int32(*_u8(a,uint32(h)+4))
if et&64==0{goto Y
}
Z:R=h+20
ar= *_i32(a,uint32(h)+16)
as=0
if ar==as{T=as
goto w
}
S=ar
aa:ev=int32(*_u8(a,uint32(S+(R-1))))
if 47!=ev{goto ab
}
T=R+S-1
w:if T!=0{goto ac
}
bY=R
A=ar
ad:B=Fn11472(m,bY,A)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
at= -48
ae:bZ= *_i32(a,uint32(at)+uint32(_consts[69]))
C=Fn37997(m,bZ)
a=m.M
if C==0{goto x
}
if uint32(A)<=uint32(C){goto x
}
b0=B+(A-C)
au=0
if C==au{ay=au
goto y
}
av=bZ
aw=b0
b1=C
af:b2=int32(*_u8(a,uint32(av)))
b3=int32(*_u8(a,uint32(aw)))
if b2==b3{goto ag
}
ay=b2-b3
y:if ay==0{b7=b0
goto ah
}
x:b5=at+4
if b5!=0{at=b5
goto ae
}
ey=Fn37997(m,B)
a=m.M
b6=Fn37984(m,B,46,ey+1)
a=m.M
if b6==0{goto ai
}
b7=b6
ah:ez=0
*_u8(a,uint32(b7))=uint8(ez)
ai:az= *_i32(a,uint32(b)+uint32(_consts[65]))
eA=int32(*_u8(a,uint32(az)))
if eA==46{goto aj
}
b9=az
ak: *_i32(a,uint32(b)+116)=b9
*_i32(a,uint32(b)+112)=B
ca=0
eB=Fn13850(m,b+4488,ca,8610122,b+112)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
Fn11415(m,B)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE= *_i32(a,uint32(h)+16)
cb=Fn11472(m,R,eE-A)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
*_i32(a,uint32(b)+96)=cb
eG= *_i32(a,uint32(b)+uint32(_consts[66]))
*_i32(a,uint32(b)+100)=eG
g=Fn13852(m,0,8606821,b+96)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
eI= *_i32(a,uint32(g)+16)
eJ= *_i32(a,uint32(b)+uint32(_consts[65]))
eK=Fn37997(m,eJ)
a=m.M
*_i32(a,uint32(c))=g
*_i32(a,uint32(c)+8)=g+eI-eK+19
Fn11415(m,cb)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
eM= *_i32(a,uint32(b)+uint32(_consts[66]))
Fn11415(m,eM)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if eO!=1{goto z
}
eP=27992888
c0= *_i64(a,uint32(g)+8)
if c0==0{goto al
}
aS=c0
am:aA= *(*int32)(unsafe.Add(a,_consts[71]))
eQ= *(*int32)(unsafe.Add(a,_consts[72]))
cc= *_i32(a,uint32(aA+(eQ|base.I32_wrap_i64(aS))<<2))
if cc== -1{goto an
}
aB=cc+aA
cd= *_i32(a,uint32(aB)+24)
if cd==g{aD=aB
goto A
}
U=aB
V=cd
ao:gC= *_i64(a,uint32(U)+16)
if gC!=aS{goto l
}
if V==0{goto l
}
ce= *_i32(a,uint32(V)+16)
eR= *_i32(a,uint32(g)+16)
if ce!=eR{goto l
}
eS=Fn37983(m,V+20,g+20,ce)
a=m.M
if eS==0{aD=U
goto A
}
l:cf= *_i32(a,uint32(U)+12)
if cf== -1{goto ap
}
aC=cf+aA
cg= *_i32(a,uint32(aC)+24)
if cg!=g{U=aC
V=cg
goto ao
}
aD=aC
A:aE=aD
B:if aE==0{goto z
}
eT= *_i32(a,uint32(c))
*_i32(a,uint32(b)+80)=eT
eU= *(*int32)(unsafe.Add(a,_consts[73]))
eV=Fn11991(m,eU,0,8459545,b+80)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
r=c
i:cI= *_i32(a,uint32(h)+4)
if cI&64!=0{i=r
goto e
}
f6= *_i32(a,uint32(h))
cJ=f6-1
*_i32(a,uint32(h))=cJ
if cJ!=0{i=r
goto e
}
if cI&128!=0{goto aq
}
Fn11415(m,h)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
i=r
e:aR=0
if i==aR{H=aR
goto j
}
Fn5827(m,i+240)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
Fn13313(m,i+40)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
Fn13313(m,i+152)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
Fn13313(m,i+96)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
cK= *_i32(a,uint32(i)+220)
if cK!=0{goto ar
}
as:w= *_i32(a,uint32(i))
ge= *_i32(a,uint32(l0))
if w==ge{goto k
}
cL= *_i32(a,uint32(w)+4)
if cL&64!=0{goto k
}
gf= *_i32(a,uint32(w))
cM=gf-1
*_i32(a,uint32(w))=cM
if cM!=0{goto k
}
if cL&128!=0{goto at
}
Fn11415(m,w)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
k:Fn11415(m,i)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
H=aR
j:m.G0=b+4512
return H
a:return 0
O:c4= *(*int32)(unsafe.Add(a,_consts[74]))
c5=Fn11991(m,c4,0,8944468,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
H=Z
goto j
Q:aa=aW|32
goto v
P:aa=aW|64
goto v
au:if ao!=0{goto av
}
bV=9402893
aw:z=bV
goto h
T:d8=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[68]))=d8
l= *_i32(a,uint32(b)+uint32(_consts[65]))
ap= *_i32(a,uint32(b)+uint32(_consts[68]))
switch ap-1{case 0:goto ax
case 1:goto ay
default:}
m:d=l
c:f=int32(*_u8(a,uint32(d)))
if uint32(f)<=91{goto az
}
if 236<uint32(f){goto aA
}
if 193<uint32(f){goto aB
}
if f==92{goto aC
}
if base.I32_extend8_s(f)<0{goto b
}
n:d=d+1
goto c
U:N= *_i32(a,uint32(c)+208)
if L&64!=0{goto aD
}
if N==2097152{goto aE
}
bz=8683553
aF:if N==1048576{goto aG
}
bA=bz
aH:z=bA
goto h
o:Fn5827(m,a0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn13313(m,ab)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(c)+220)
d5=Fn11207(m,d4,3)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn11415(m,c)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
H=0
goto j
aI: *_i32(a,uint32(b)+164)=a8
*_i32(a,uint32(b)+160)=a6
d0=Fn11991(m,a7,0,8535984,b+160)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
goto o
R:dj= *_i32(a,uint32(l0)+56)
a2=a1<<5
I=dj
aJ:dk=int32(*_u8(a,uint32(I+8)))
if dk!=0{goto aK
}
aL:bs=32
bt=a2-bs
if bt!=0{a2=bt
I=I+bs
goto aJ
}
goto S
aK:a3= *_i32(a,uint32(I))
base.MemoryCopy(m,b+208,a3,int32(128))
J= *_i32(a,uint32(b)+316)
if J!=0{goto aM
}
a4= *_i32(a,uint32(b)+308)
if a4!=0{goto aN
}
a5= *_i32(a,uint32(c)+220)
dp=Fn5897(m,b+208,b+336,1)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if dp== -1{goto aO
}
ba=0
dw=Fn5888(m,b+208,ba,ba)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
gi= *_i64(a,uint32(a5)+120)
dy=Fn5886(m,b+208,0)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA= *_i32(a,uint32(b)+208)
dB=Fn11230(m,dy,a5,dA,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if dB!=0{goto aP
}
*_i64(a,uint32(b)+272)=gi
*_i32(a,uint32(b)+296)=0
p: *_i64(a,uint32(b)+288)=0
ac= *_i32(a,uint32(b)+256)
dJ=int32(*_u8(a,uint32(ac)+4))
if dJ&64==0{goto aQ
}
aR:Fn5838(m,b+232)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bb=int32(*_u16(a,uint32(c)+268))
dM=int32(*_u16(a,uint32(b)+330))
bc=bb&64
bd=bb<<2&128|dM&-193|bc
*_u16(a,uint32(b)+330)=uint16(bd)
if bc!=0{goto aS
}
aT: *_i64(a,uint32(b)+280)=0
dO=bd|2
*_u16(a,uint32(b)+330)=uint16(dO)
dP= *_i32(a,uint32(b)+224)
*_i32(a,uint32(b)+228)=dP& -61441
*_i32(a,uint32(b)+312)=c
ad= *_i32(a,uint32(c))
if ad!=0{goto aU
}
K= *_i32(a,uint32(b)+256)
cX= *_i64(a,uint32(K)+8)
if cX==0{goto aV
}
cZ=cX
aW: *_u16(a,uint32(b)+328)=uint16(cZ)
aX:dR= *_i32(a,uint32(b)+256)
*_i32(a,uint32(b)+344)=13
*_i32(a,uint32(b)+336)=0
bq=Fn13284(m,ab,dR,b+336)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if bq!=0{goto aY
}
aZ:br= *_i32(a,uint32(b)+256)
dY= *_i32(a,uint32(br)+16)
Fn5902(m,c,br+20,dY)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto aL
aM:dl=int32(*_u8(a,uint32(J)+4))
if dl&64!=0{goto p
}
dm= *_i32(a,uint32(J))
*_i32(a,uint32(J))=dm+1
goto p
aN:dn=Fn11471(m,a4)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(b)+308)=dn
goto p
aO:dr= *_i32(a,uint32(b)+312)
a6= *_i32(a,uint32(dr))
a7= *(*int32)(unsafe.Add(a,_consts[75]))
a8= *_i32(a,uint32(b)+256)
a9= *_i32(a,uint32(b)+336)
if a9==0{goto aI
}
*_i32(a,uint32(b)+184)=a9
*_i32(a,uint32(b)+180)=a8
*_i32(a,uint32(b)+176)=a6
ds=Fn11991(m,a7,0,8622207,b+176)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du= *_i32(a,uint32(b)+336)
Fn11415(m,du)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto o
aP:dD= *_i32(a,uint32(b)+312)
dE= *_i32(a,uint32(dD))
*_i32(a,uint32(b)+192)=dE
dF= *_i32(a,uint32(b)+256)
*_i32(a,uint32(b)+196)=dF
dG= *(*int32)(unsafe.Add(a,_consts[75]))
dH=Fn11991(m,dG,0,8535913,b+192)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto o
aQ:dK= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=dK+1
goto aR
aS:dN=int32(*_u16(a,uint32(a3)+122))
if dN&8!=0{goto a0
}
be=48
a1: *_u8(a,uint32(b)+320)=uint8(be)
goto aT
a0:be=53
goto a1
aU:ae= *_i32(a,uint32(ad)+16)
bf=4096
bg= *_i32(a,uint32(b)+256)
af= *_i32(a,uint32(bg)+16)
bh=ae+af
if uint32(bf)<=uint32(bh){goto a2
}
t=bh
a3:if uint32(ae)<uint32(t){goto a4
}
x=t
a5:if x!=0{goto a6
}
a7:bi=t-x
if uint32(bi)<uint32(af){goto a8
}
ag=af
a9:if ag!=0{goto ba
}
bb:bj=b+336
cN=5381
if 8<=uint32(t){goto bc
}
n=bj
bo=t
p=cN
bd:switch bo-1{case 0:bp=n
cV=p
goto C
case 1:am=n
cU=p
goto D
case 2:al=n
cT=p
goto E
case 3:ak=n
cS=p
goto F
case 4:aj=n
cR=p
goto G
case 5:ai=n
cQ=p
goto H
case 6:goto be
default:cW=p
}
bf:gz=cW|int64(-9223372036854775807-1)
*_u16(a,uint32(b)+328)=uint16(gz)
goto aX
a2:t=bf
goto a3
a4:x=ae
goto a5
a6:base.MemoryCopy(m,b+336,ad+20,x)
goto a7
a8:ag=bi
goto a9
ba:base.MemoryCopy(m,b+336+x,bg,ag)
goto bb
bc:k=bj
bk=t
cO=cN
bg:bl=7
gj=int64(*_i8(a,uint32(k+bl)))
gk=int64(*_i8(a,uint32(k+6)))
gl=int64(*_i8(a,uint32(k+5)))
gm=int64(*_i8(a,uint32(k+4)))
gn=int64(*_i8(a,uint32(k+3)))
gp=int64(*_i8(a,uint32(k+2)))
gq=int64(*_i8(a,uint32(k+1)))
gr=int64(*_i8(a,uint32(k)))
s=33
cP=gj+(gk+(gl+(gm+(gn+(gp+(gq+(gr+cO*s)*s)*s)*s)*s)*s)*s)*s
bm=8
bn=k+bm
ah=bk-bm
if uint32(bl)<uint32(ah){k=bn
bk=ah
cO=cP
goto bg
}
n=bn
bo=ah
p=cP
goto bd
C:gy=int64(*_i8(a,uint32(bp)))
cW=gy+cV*33
goto bf
D:gx=int64(*_i8(a,uint32(am)))
bp=am+1
cV=gx+cU*33
goto C
E:gw=int64(*_i8(a,uint32(al)))
am=al+1
cU=gw+cT*33
goto D
F:gv=int64(*_i8(a,uint32(ak)))
al=ak+1
cT=gv+cS*33
goto E
G:gu=int64(*_i8(a,uint32(aj)))
ak=aj+1
cS=gu+cR*33
goto F
H:gt=int64(*_i8(a,uint32(ai)))
aj=ai+1
cR=gt+cQ*33
goto G
be:gs=int64(*_i8(a,uint32(n)))
ai=n+1
cQ=gs+p*33
goto H
aV:dQ= *_i32(a,uint32(K)+16)
cY=Fn13773(m,K+20,dQ)
a=m.M
*_i64(a,uint32(K)+8)=cY
cZ=cY
goto aW
aY:dT=int32(*_u8(a,uint32(c)+44))
if dT&128!=0{goto bh
}
dW=Fn11445(m)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
an=dW
bi: *_i32(a,uint32(bq))=an
base.MemoryCopy(m,an,b+208,int32(128))
goto aZ
bh:dU=Fn11413(m,128)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
an=dU
goto bi
V:bw=8692988
goto W
aD:ao=L&128
if N==2097152{goto au
}
if ao!=0{goto bj
}
bx=8391783
bk:if N==1048576{z=bx
goto h
}
if ao!=0{goto bl
}
by=8682552
bm:z=by
goto h
bj:bx=8391788
goto bk
bl:by=8682575
goto bm
aE:bz=9402907
goto aF
aG:bA=8391796
goto aH
d:if uint32(q)<2{goto X
}
bS= *_i32(a,uint32(c))
bT= *(*int32)(unsafe.Add(a,_consts[73]))
bU= *_i32(a,uint32(b)+uint32(_consts[65]))
eo=int32(*_u8(a,uint32(c)+268))
if eo&128!=0{goto bn
}
*_i32(a,uint32(b)+132)=bU
*_i32(a,uint32(b)+128)=bS
er=Fn11991(m,bT,0,8615476,b+128)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
i=c
goto e
ay:ea=int32(*_u8(a,uint32(l)))
if ea!=46{goto m
}
eb=int32(*_u8(a,uint32(l)+1))
if eb!=46{goto m
}
*_i32(a,uint32(b)+uint32(_consts[76]))=8989741
q=3
goto d
ax:d9=int32(*_u8(a,uint32(l)))
if d9!=46{goto m
}
*_i32(a,uint32(b)+uint32(_consts[76]))=8989713
q=4
goto d
bo: *_i32(a,uint32(b)+uint32(_consts[76]))=8660619
q=7
goto d
b:goto bo
I:bR=bQ+d
en=int32(*_i8(a,uint32(bR)+1))
if-64<=en{goto b
}
d=bR+2
goto c
q:em=int32(*_i8(a,uint32(d)+2))
if-64<=em{goto b
}
bQ=2
goto I
r:bQ=1
goto I
f: *_i32(a,uint32(b)+uint32(_consts[76]))=v
q=u
goto d
bp:bL=4
bM=8989713
Q=int32(*_u8(a,uint32(d)+2))
if Q==0{u=bL
v=bM
goto f
}
if uint32(Q)<46{d=y
goto c
}
if Q!=46{goto bq
}
bN=3
bO=8989741
bP=int32(*_u8(a,uint32(d)+3))
if bP==47{u=bN
v=bO
goto f
}
if bP!=0{d=y
goto c
}
u=bN
v=bO
goto f
br:el=int32(*_i8(a,uint32(d)+1))
if-64<=el{goto b
}
goto q
bs:ek=int32(*_u8(a,uint32(d)+1))
if 48<=uint32((ek+112)&255){goto b
}
goto q
bt:ej=int32(*_i8(a,uint32(d)+1))
if-96<=ej{goto b
}
goto r
J:ei=int32(*_i8(a,uint32(d)+1))
if-64<=ei{goto b
}
goto r
bu:eh=int32(*_i8(a,uint32(d)+1))
if-64<=eh{goto b
}
d=d+2
goto c
bv:y=d+1
aq=int32(*_u8(a,uint32(d)+1))
if uint32(aq)<46{d=y
goto c
}
if aq==46{goto bp
}
if 48<=uint32(aq){d=y
goto c
}
*_i32(a,uint32(b)+uint32(_consts[76]))=8829350
q=2
goto d
bw:ef=int32(*_u8(a,uint32(l)))
if ef==47{goto bx
}
O=l
P=ap
by:eg=base.B2i32(O^-1+(d+1)==P)
if O^-1+(d+1)==P{goto bz
}
bJ=8660619
bA: *_i32(a,uint32(b)+uint32(_consts[76]))=bJ
if O^-1+(d+1)==P{goto bB
}
bK=7
bC:q=bK
goto d
aA:if uint32(f)<=240{goto bD
}
if uint32(f)<244{goto br
}
bE=7
bF=8660619
if f!=244{u=bE
v=bF
goto f
}
ee=int32(*_i8(a,uint32(d)+1))
if-112<=ee{u=bE
v=bF
goto f
}
goto q
aB:if uint32(f)<224{goto bu
}
if f!=224{goto J
}
ed=int32(*_u8(a,uint32(d)+1))
if ed&224!=160{goto b
}
goto r
az:if uint32(f)<=41{goto bE
}
if uint32(f)<=47{goto bF
}
if f!=63{goto n
}
ec=int32(*_u8(a,uint32(l)))
if ec==47{goto bG
}
bC=l
bH: *_i32(a,uint32(b)+uint32(_consts[68]))=bC^ -1+(d+1)
bD=0
*_i32(a,uint32(b)+uint32(_consts[76]))=bD
q=bD
goto d
bE:if uint32(f)<=12{goto bI
}
if uint32(f)<26{goto b
}
goto n
bI:if f==0{goto bw
}
goto b
bF:switch f-42{case 0:u=6
v=8682449
goto f
default:goto n
case 5:goto bv
}
bG:bB=l+1
*_i32(a,uint32(b)+uint32(_consts[65]))=bB
bC=bB
goto bH
aC: *_i32(a,uint32(b)+uint32(_consts[76]))=8829299
q=5
goto d
bD:switch f-237{case 0:goto bt
default:goto J
case 3:goto bs
}
bx:bG=1
bH=ap-bG
*_i32(a,uint32(b)+uint32(_consts[68]))=bH
bI=l+bG
*_i32(a,uint32(b)+uint32(_consts[65]))=bI
O=bI
P=bH
goto by
bz:bJ=0
goto bA
bB:bK=1
goto bC
bq:if 48<=uint32(Q){d=y
goto c
}
u=bL
v=bM
goto f
bn: *_i32(a,uint32(b)+148)=bU
*_i32(a,uint32(b)+144)=bS
ep=Fn11991(m,bT,0,8615471,b+144)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
i=c
goto e
av:bV=9402898
goto aw
Y:eu= *_i32(a,uint32(h))
*_i32(a,uint32(h))=eu+1
goto Z
ab:bW=S-1
if bW!=0{S=bW
goto aa
}
T=as
goto w
ac:bX=T+1
ew=Fn37997(m,bX)
a=m.M
bY=bX
A=ew
goto ad
ag:ax=1
b4=b1-ax
if b4!=0{av=av+ax
aw=aw+ax
b1=b4
goto af
}
ay=au
goto y
aj:b8=az+1
*_i32(a,uint32(b)+uint32(_consts[65]))=b8
b9=b8
goto ak
z:eX=27992512
c1= *_i64(a,uint32(g)+8)
if c1==0{goto bJ
}
aT=c1
bK:aF= *(*int32)(unsafe.Add(a,_consts[77]))
eY= *(*int32)(unsafe.Add(a,_consts[78]))
ch= *_i32(a,uint32(aF+(eY|base.I32_wrap_i64(aT))<<2))
if ch== -1{goto bL
}
aG=ch+aF
ci= *_i32(a,uint32(aG)+24)
if ci==g{aI=aG
goto K
}
W=aG
X=ci
bM:gF= *_i64(a,uint32(W)+16)
if gF!=aT{goto s
}
if X==0{goto s
}
cj= *_i32(a,uint32(X)+16)
eZ= *_i32(a,uint32(g)+16)
if cj!=eZ{goto s
}
e0=Fn37983(m,X+20,g+20,cj)
a=m.M
if e0==0{aI=W
goto K
}
s:ck= *_i32(a,uint32(W)+12)
if ck== -1{goto bN
}
aH=ck+aF
cl= *_i32(a,uint32(aH)+24)
if cl!=g{W=aH
X=cl
goto bM
}
aI=aH
K:D=aI
L:if D!=0{goto bO
}
o=g
E=ca
F=c
e=c
bP:G=o+20
cu=0
fc=Fn11238(m,G,cu,b+336,cu)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc==0{goto bQ
}
cv=e+8
cw= *_i32(a,uint32(o)+16)
fh=int32(*_u8(a,uint32(e)+268))
if fh&128==0{goto bR
}
cA=1
fA=Fn5841(m,G,cw,cv,b+4444,0,cA,cA)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA==0{goto bS
}
fC= *_i32(a,uint32(e))
*_i32(a,uint32(b)+48)=fC
fD= *_i32(a,uint32(b)+uint32(_consts[65]))
*_i32(a,uint32(b)+52)=fD
fE= *(*int32)(unsafe.Add(a,_consts[73]))
fF=Fn11991(m,fE,0,8615430,b+48)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
M:if E!=e{r=F
goto i
}
fH= *_i32(a,uint32(e)+216)
*_i32(a,uint32(e)+216)=fH-1
r=F
goto i
al:gA=Fn13772(m,g)
a=m.M
gB= *_i64(a,uint32(g)+8)
aS=gB
goto am
an:aE=0
goto B
ap:aE=0
goto B
t: *_i32(a,uint32(b)+64)=Y
f3= *(*int32)(unsafe.Add(a,_consts[73]))
f4=Fn11991(m,f3,0,8532521,b- -64)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
r=c
goto i
bJ:gD=Fn13772(m,g)
a=m.M
gE= *_i64(a,uint32(g)+8)
aT=gE
goto bK
bL:D=0
goto L
bN:D=0
goto L
bO:j= *_i32(a,uint32(D))
aJ= *_i32(a,uint32(j))
Y= *_i32(a,uint32(c))
if aJ!=Y{goto bT
}
bU:e2= *_i32(a,uint32(c)+64)
if e2!=0{goto t
}
e3=int32(*_u16(a,uint32(j)+268))
e4=int32(*_u16(a,uint32(c)+268))
cr=e3&-65|e4&64
*_u16(a,uint32(j)+268)=uint16(cr)
e5=int32(*_u16(a,uint32(c)+268))
cs=cr&-33|e5&32
*_u16(a,uint32(j)+268)=uint16(cs)
e6=int32(*_u16(a,uint32(c)+268))
e7=cs&65407|e6&128
*_u16(a,uint32(j)+268)=uint16(e7)
e8= *_i32(a,uint32(c)+220)
*_i32(a,uint32(j)+220)=e8
ct=0
*_i32(a,uint32(c)+12)=ct
e9= *_i32(a,uint32(c)+208)
*_i32(a,uint32(j)+208)=e9
*_i32(a,uint32(c)+220)=ct
Fn5826(m,c)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
fb= *_i32(a,uint32(j)+216)
*_i32(a,uint32(j)+216)=fb+1
o=h
E=j
F=0
e=j
goto bP
bT:aK= *_i32(a,uint32(aJ)+16)
e1= *_i32(a,uint32(Y)+16)
if aK!=e1{goto t
}
cm=20
aL=0
if aK==aL{aP=aL
goto N
}
aM=aJ+cm
aN=Y+cm
cn=aK
bV:co=int32(*_u8(a,uint32(aM)))
cp=int32(*_u8(a,uint32(aN)))
if co==cp{goto bW
}
aP=co-cp
N:if aP!=0{goto t
}
goto bU
bW:aO=1
cq=cn-aO
if cq!=0{aM=aM+aO
aN=aN+aO
cn=cq
goto bV
}
aP=aL
goto N
g:if E!=e{goto bX
}
cB=0
bY:if cB==0{goto bZ
}
b0:fL=Fn5832(m,e,0,1,b+4452)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN= *_i32(a,uint32(b)+uint32(_consts[67]))
if fN!=0{goto b1
}
cC= *_i32(a,uint32(h)+4)
if cC&64!=0{goto u
}
fW= *_i32(a,uint32(h))
cD=fW-1
*_i32(a,uint32(h))=cD
if cD!=0{goto u
}
if cC&128!=0{goto b2
}
Fn11415(m,h)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
u:cE= *_i32(a,uint32(e))
*_i32(a,uint32(b)+uint32(_consts[79]))=cE
fY= *_i32(a,uint32(cE)+4)
if fY&64!=0{goto b3
}
cF=262
b4: *_i32(a,uint32(b)+uint32(_consts[80]))=cF
fZ=int32(*_u16(a,uint32(e)+268))
if fZ&128!=0{goto b5
}
cG=27992452
b6:f0= *_i32(a,uint32(cG))
f1=Fn11548(m,b+4472,f0,1,b+4456,0)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
if f1!=0{i=F
goto e
}
cH= *_i32(a,uint32(b)+uint32(_consts[81]))
if cH==0{i=F
goto e
}
H=cH
goto j
bS:fI= *_i32(a,uint32(b)+uint32(_consts[68]))
*_i32(a,uint32(e)+4)=fI
if E==e{goto g
}
*_i64(a,uint32(e)+12)=0
goto g
bQ: *_i32(a,uint32(b))=o
fe= *(*int32)(unsafe.Add(a,_consts[73]))
ff=Fn11991(m,fe,0,8739899,b)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
goto M
bR:aQ=1
fi=Fn5841(m,G,cw,cv,b+4444,aQ,aQ,aQ)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi!=0{goto b7
}
fp= *_i32(a,uint32(b)+uint32(_consts[68]))
*_i32(a,uint32(e)+4)=fp
if E==e{goto g
}
fq= *_i32(a,uint32(e)+12)
if fq==0{goto g
}
cx=int32(*_u16(a,uint32(e)+268))
if cx&1!=0{goto b8
}
cy= *_i32(a,uint32(o)+16)
if cx&256!=0{goto b9
}
ft=Fn11472(m,G,cy)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
cz=ft
ca: *_i32(a,uint32(e)+12)=cz
fv= *_i32(a,uint32(o)+16)
*_i32(a,uint32(e)+16)=fv
fw=int32(*_u16(a,uint32(e)+268))
fx=fw|1
*_u16(a,uint32(e)+268)=uint16(fx)
*_i32(a,uint32(b)+uint32(_consts[82]))=13
*_i32(a,uint32(b)+uint32(_consts[83]))=e
fy=Fn13286(m,27992576,o,b+4496)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
goto g
b7:fk= *_i32(a,uint32(e))
*_i32(a,uint32(b)+32)=fk
fl= *_i32(a,uint32(b)+uint32(_consts[65]))
*_i32(a,uint32(b)+36)=fl
fm= *(*int32)(unsafe.Add(a,_consts[73]))
fn=Fn11991(m,fm,0,8615435,b+32)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
goto M
b8: *_i64(a,uint32(e)+12)=0
goto g
b9:fr=Fn11473(m,G,cy)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
cz=fr
goto ca
bX:cB=D
goto bY
bZ: *_i32(a,uint32(b)+uint32(_consts[82]))=13
*_i32(a,uint32(b)+uint32(_consts[83]))=e
fJ=Fn13286(m,27992512,o,b+4496)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
goto b0
b1:fO=Fn13309(m,27992512,o)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ= *_i32(a,uint32(b)+uint32(_consts[67]))
*_i32(a,uint32(b)+16)=fQ
fR= *(*int32)(unsafe.Add(a,_consts[73]))
fS=Fn11991(m,fR,0,8635152,b+16)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
fU= *_i32(a,uint32(b)+uint32(_consts[67]))
Fn11415(m,fU)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
r=0
goto i
b2:Fn38023(m,h)
a=m.M
goto u
b3:cF=6
goto b4
b5:cG=27992444
goto b6
aq:Fn38023(m,h)
a=m.M
i=r
goto e
ar:gc=Fn11207(m,cK,3)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
goto as
at:Fn38023(m,w)
a=m.M
goto k
}
func Fn14827(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var c,f9,cq,cr,az,f,Y,ga,cs,ct,gb,gc,gd,bt,aA,x int32
var Z,aa,bu,D,cu,cv,cw,ge,gf,gg,bv,aB,y,ab,ac,bw int32
var cx,cy,ad,gh,gi,cz,gj,r,gk,gl,gm,e,bx,cA,by,cB int32
var E,cC,F,bz,z,ae,o,k,aC,gn,cD,cE,cF,gp,cG,cH int32
var cI,gq,cJ,cK,bA,cL,gr,cM,cN,aD,aE,aF,gs,cO,cP,cQ int32
var af,cR,bB,cS,gt,cT,gu,p,bC,G,bD,ag,aG,cU,aH,cV int32
var cW,cX,cY,aI,cZ,c0,c1,bE,c2,c3,aJ,aK,c4,H,aL,c5 int32
var c6,c7,aM,c8,c9,da,I,bF,ah,aN,db,aO,dc,dd,de,df int32
var aP,dg,dh,di,bG,dj,dk,aQ,aR,dl,J,aS,dm,dn,do,aT int32
var dp,dq,dr,ds,dt,du,gv,dv,dw,dx,gw,dy,dz,gx,dA,gy int32
var dB,dC,gz,dD,gA,dE,bH,dF,aU,bI,dG,gB,aV,bJ,bK,dH int32
var dI,dJ,K,dK,bL,bM,b,ai,gC,L,gD,N,dL,gE,gF,O int32
var dM,gG,dN,bN,bO,P,d,gH,aj,gI,ak,dO,gJ,gK,al,dP int32
var gL,dQ,dR,aW,bP,bQ,dS,dT,dU,dV,Q,dW,dX,gM,R,l int32
var gN,S,dY,dZ,d0,d1,d2,d3,gO,d4,d5,gP,d6,d7,gQ,A int32
var s,gR,am,d8,d9,gS,ea,eb,gT,ec,gU,bR,q,an,aX,ed int32
var T,n,bS,gV,ee,gW,bT,U,ef,g,gX,eg,ao,bU,ap,gY int32
var gZ,V,g0,eh,aq,aY,ei,bV,bW,bX,h,ej,bY,bZ,b0,ek int32
var g1,t,el,W,b1,b2,em,en,eo,ep,g2,eq,er,B,C,es int32
var et,X,aZ,a0,eu,g3,ev,ew,g4,ex,ey,g5,ez,eA,a1,ar int32
var g6,g7,as,eB,b3,eC,g8,g9,eD,ha,eE,eF,b4,eG,eH,b5 int32
var b6,eI,hb,hc,eJ,eK,eL,eM,a2,b7,hd,a3,eN,b8,he,eO int32
var eP,b9,eQ,eR,eS,hf,eT,eU,eV,ca,eW,hg,hh,at,au,hi int32
var av,eX,hj,eY,eZ,e0,a4,hk,cb,hl,e1,hm int32
var e2,aw,e3,e4,hn,cc,ho,cd,hp,ce,hq,a5,cf,e5,hr,cg int64
var e6,e7,e8,e9,fa,fb,hs,a6,a7,fc,a8,fd,ht,fe,ff,hu int64
var fg,fh,hv,fi,fj,a9,ba,u,bb,bc,hw,fk,ch,fl,hx,fm int64
var fn,bd,fo,fp,hy,fq,fr,ci,hz,be,hA,cj,fs,hB,ft,hC int64
var fu,fv,fw,fx,fy,fz,fA,hD,bf,bg,fB,bh,fC,hE,fD,fE int64
var hF,fF,fG,hG,fH,fI,bi,bj,v,bk,bl,hH,fJ,ck,fK,hI int64
var fL,fM,bm,fN,fO,hJ,fP,fQ,cl,hK,bn,hL,cm,fR,hM,fS int64
var hN,fT,fU,fV,w,fW,fX,fY,i,hO,hP,hQ,hR,hS,hT,hU int64
var hV,hW,hX,hY,hZ,j,h0,h1,h2,h3,h4,h5,h6,h7,h8,h9 int64
var ia,ib,cn,bo,fZ,f0,f1,f2,ic,ax,id,ie,co,bp,f3,f4 int64
var f5,f6,ig,ay,ih,ii,bq,ij,ik,il,im,f7,br,in,io,ip int64
var iq,ir,f8,cp,is,it,bs,iu,iv,iw,ix int64
c=l4+l5
f9= *_i32(a,uint32(l3)+28)
cq=base.B2i32(l7!=0)&base.B2i32(uint32(f9-1)<2)
if cq!=0{goto G
}
cr= -2097151998
H:if cq!=0{goto I
}
az=2097151998
J:if uint32(az)<uint32(l5){goto K
}
f=l4
L:if uint32(l5)<uint32(az){goto M
}
Y=az
N:ga= *_i32(a,uint32(l3)+84)
cs=base.B2i32(ga==1)&base.B2i32(l1!=0)
if l5!=0{goto O
}
if cs==0{goto t
}
p:ad=l3+84
gh= *_i32(a,uint32(l3)+48)
if gh!=0{goto P
}
gi= *_i32(a,uint32(l1)+4)
cz=c-gi
Q: *_i32(a,uint32(l1)+28)=cz
gj=m.G0
r=gj-32
m.G0=r
gk= *_i32(a,uint32(l1)+4)
gl= *_i32(a,uint32(ad)+4)
gm= *_i32(a,uint32(ad)+8)
e= *_i32(a,uint32(ad)+12)
*_i64(a,uint32(r)+16)=4294967295
e2= -1
bx= *_i32(a,uint32(ad)+16)
cA=64
if uint32(cA)<=uint32(e){goto R
}
by=e
S:if uint32(bx-1)<uint32(by){goto T
}
cB=0
U: *_i64(a,uint32(r)+24)=(e2<<(uint(base.I64_extend_i32_u(bx))%64)^e2)<<(uint(base.I64_extend_i32_u(cB))%64)
if uint32(f)<uint32(c){goto V
}
W:m.G0=r+32
t:gx= *_i32(a,uint32(l3)+144)
*_i32(a,uint32(l0)+104)=gx
dA= *_i32(a,uint32(l0)+4)
gy= *_i32(a,uint32(l3)+48)
if gy!=0{goto X
}
dB=c-dA
Y: *_i32(a,uint32(l0)+24)=dB
dC=1
gz= *_i32(a,uint32(l3)+12)
dD=gz+3
gA= *_i32(a,uint32(l3)+8)
dE=gA+dC
if uint32(dE)<uint32(dD){goto Z
}
bH=dE
aa:if 31<=uint32(bH){goto ab
}
dF=bH
ac:aU=dC<<(uint(dF)%32)
if uint32(aU)<uint32(Y){goto ad
}
bI=f
ae: *_i32(a,uint32(l0)+28)=bI-dA
if uint32(Y)<uint32(aU){goto af
}
dG=aU
ag:if 9<=uint32(dG){goto ah
}
ai:return
G:cr= -16777214
goto H
I:az=16777214
goto J
K:f=c+cr
goto L
M:Y=l5
goto N
O:ct= *_i32(a,uint32(l0))
if ct==f{goto aj
}
bt= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=bt
aA= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+8)=aA
x=ct-aA
*_i32(a,uint32(l0)+12)=x
*_i32(a,uint32(l0)+4)=f-x
if 7<uint32(x-bt){Z=x
aa=aA
bu=bt
goto u
}
*_i32(a,uint32(l0)+16)=x
Z=x
aa=aA
bu=x
u:D=f+Y
*_i32(a,uint32(l0))=D
if uint32(D)<=uint32(aa+bu){goto v
}
if uint32(Z+aa)<=uint32(f){goto v
}
cu=D-aa
if uint32(cu)<uint32(Z){goto ak
}
cv=Z
al: *_i32(a,uint32(l0)+16)=cv
v:if cs==0{goto t
}
cw= *_i32(a,uint32(l1))
if cw==f{goto am
}
bv= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+16)=bv
aB= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+8)=aB
y=cw-aB
*_i32(a,uint32(l1)+12)=y
*_i32(a,uint32(l1)+4)=f-y
if 7<uint32(y-bv){ab=y
ac=aB
bw=bv
goto w
}
*_i32(a,uint32(l1)+16)=y
ab=y
ac=aB
bw=y
w: *_i32(a,uint32(l1))=D
if uint32(D)<=uint32(ac+bw){goto p
}
if uint32(ab+ac)<=uint32(f){goto p
}
cx=D-ac
if uint32(cx)<uint32(ab){goto an
}
cy=ab
ao: *_i32(a,uint32(l1)+16)=cy
goto p
aj:gb= *_i32(a,uint32(l0)+12)
gc= *_i32(a,uint32(l0)+16)
gd= *_i32(a,uint32(l0)+8)
Z=gb
aa=gd
bu=gc
goto u
ak:cv=cu
goto al
am:ge= *_i32(a,uint32(l1)+12)
gf= *_i32(a,uint32(l1)+16)
gg= *_i32(a,uint32(l1)+8)
ab=ge
ac=gg
bw=gf
goto w
an:cy=cx
goto ao
P:cz=0
goto Q
R:by=cA
goto S
T:cB=by-bx
goto U
V:E=l1+36
cC= -1
F=f
ap:bz=0
*_i32(a,uint32(r)+12)=bz
z=r+16
ae=c-F
o=r+12
aw= *_i64(a,uint32(z)+8)
e3= *_i64(a,uint32(z))
if 4<=uint32(ae){goto aq
}
aD=bz
cf=e3
ar:if uint32(ae)<=uint32(aD){cQ=aD
e6=cf
goto x
}
aE=aD
e5=cf
as:aF=aE+1
gs=int32(*_u8(a,uint32(F+aE)))
hr= *_i64(a,uint32(gs<<3)+uint32(_consts[84]))
cg=hr+e5<<1
if cg&aw==0{goto at
}
if uint32(ae)<=uint32(aF){goto q
}
au:aE=aF
e5=cg
goto as
d:cR= *_i32(a,uint32(r)+12)
if cR!=0{goto av
}
aw:dz=F+af
if uint32(dz)<uint32(c){F=dz
goto ap
}
goto W
q: *_i64(a,uint32(z))=cg
af=aE+1
goto d
x: *_i64(a,uint32(z))=e6
af=cQ
goto d
ax:cQ=k+4
e6=a5
goto x
ay: *_i64(a,uint32(z))=ce
af=k+3
goto d
az: *_i64(a,uint32(z))=cc
af=k+1
goto d
aA: *_i64(a,uint32(z))=cd
af=k+2
goto d
aq:e4=e3
k=bz
aB:aC=F+k
gn=int32(*_u8(a,uint32(aC)))
hn= *_i64(a,uint32(gn<<3)+uint32(_consts[84]))
cc=hn+e4<<1
if cc&aw==0{goto aC
}
aD:gp=int32(*_u8(a,uint32(aC+1)))
ho= *_i64(a,uint32(gp<<3)+uint32(_consts[84]))
cd=ho+cc<<1
if cd&aw==0{goto aE
}
aF:gq=int32(*_u8(a,uint32(aC+2)))
hp= *_i64(a,uint32(gq<<3)+uint32(_consts[84]))
ce=hp+cd<<1
if ce&aw==0{goto aG
}
aH:bA=k+4
cL=3
gr=int32(*_u8(a,uint32(aC+cL)))
hq= *_i64(a,uint32(gr<<(uint(cL)%32))+uint32(_consts[84]))
a5=hq+ce<<1
if a5&aw==0{goto aI
}
aJ:if uint32(k+7)<uint32(ae){e4=a5
k=bA
goto aB
}
aD=bA
cf=a5
goto ar
aC:cD= *_i32(a,uint32(o))
cE=1
cF=cD+cE
*_i32(a,uint32(o))=cF
*_i32(a,uint32(E+cD<<2))=k+cE
if cF==64{goto az
}
goto aD
aE:cG= *_i32(a,uint32(o))
cH=cG+1
*_i32(a,uint32(o))=cH
cI=2
*_i32(a,uint32(E+cG<<(uint(cI)%32)))=k+cI
if cH==64{goto aA
}
goto aF
aG:cJ= *_i32(a,uint32(o))
cK=cJ+1
*_i32(a,uint32(o))=cK
*_i32(a,uint32(E+cJ<<2))=k+3
if cK==64{goto ay
}
goto aH
aI:cM= *_i32(a,uint32(o))
cN=cM+1
*_i32(a,uint32(o))=cN
*_i32(a,uint32(E+cM<<2))=bA
if cN==64{goto ax
}
goto aJ
at:cO= *_i32(a,uint32(o))
cP=cO+1
*_i32(a,uint32(o))=cP
*_i32(a,uint32(E+cO<<2))=aF
if cP==64{goto q
}
if uint32(aF)<uint32(ae){goto au
}
goto q
av:bB=E
cS=cR
aK:gt= *_i32(a,uint32(bB))
cT=F+gt
if uint32(f+e)<=uint32(cT){goto aL
}
aM:dy=cS-1
if dy!=0{bB=bB+4
cS=dy
goto aK
}
goto aw
aL:gu= *_i32(a,uint32(l1)+24)
p=cT+(0-e)
e7=0
bC=0
if p&7==bC{goto aN
}
if p==0{goto y
}
if 32<=uint32(e){goto aO
}
ah=p
bl=base.I64_extend_i32_u(e)+2870177450012600261
aP:aN=e&31
if 8<=uint32(aN){goto aQ
}
dj=ah
fQ=bl
dk=aN
aR:aQ=dk
cl=fQ
aR=dj
aS:if uint32(aQ)<4{goto aT
}
dl=4
hK=int64(*_u32(a,uint32(aR)))
J=aQ-dl
bn=base.I64_rotl(hK*-7046029288634856825^cl,int64(23))*-4417276706812531889+1609587929392839161
aS=aR+dl
aU:if J==0{w=bn
goto a
}
if J&1==0{goto aV
}
dm=1
hL=int64(*_u8(a,uint32(aS)))
cm=base.I64_rotl(hL*2870177450012600261^bn,int64(11))* -7046029288634856825
dn=J-dm
do=aS+dm
aW:if J==1{w=cm
goto a
}
aT=do
fR=cm
dp=dn
aX:hM=int64(*_u8(a,uint32(aT+1)))
fS=2870177450012600261
hN=int64(*_u8(a,uint32(aT)))
fT=11
fU= -7046029288634856825
fV=base.I64_rotl(hM*fS^base.I64_rotl(hN*fS^fR,fT)*fU,fT)*fU
dq=2
dr=dp-dq
if dr!=0{aT=aT+dq
fR=fV
dp=dr
goto aX
}
w=fV
a:fW=(int64(uint64(w)>>33)^w)* -4417276706812531889
fX=(int64(uint64(fW)>>29)^fW)*1609587929392839161
fY=int64(uint64(fX)>>32)^fX
ds=base.I32_wrap_i64(fY)&int32(int64(cC<<(uint(gl-gm)%32))^int64(cC))
dt= *_i32(a,uint32(ad)+8)
du=3
gv= *_i32(a,uint32(l1)+32)
dv=gv+ds
dw=int32(*_u8(a,uint32(dv)))
*_i64(a,uint32(gu+ds<<(uint(dt)%32)<<(uint(du)%32)+dw<<(uint(du)%32)))=base.I64_extend_i32_u(p-gk)|fY&-4294967296
dx= -1
gw=(dw+1)&int32(int64(dx<<(uint(dt)%32))^int64(dx))
*_u8(a,uint32(dv))=uint8(gw)
goto aM
y:w=2870177450012600261
goto a
aN:if p==0{goto y
}
if 32<=uint32(e){goto aY
}
ag=p
bc=base.I64_extend_i32_u(e)+2870177450012600261
aZ:aG=e&31
if 8<=uint32(aG){goto a0
}
c2=ag
fr=bc
c3=aG
a1:aJ=c3
ci=fr
aK=c2
a2:if uint32(aJ)<4{goto a3
}
c4=4
hz=int64(*_u32(a,uint32(aK)))
H=aJ-c4
be=base.I64_rotl(hz*-7046029288634856825^ci,int64(23))*-4417276706812531889+1609587929392839161
aL=aK+c4
a4:if H==0{w=be
goto a
}
if H&1==0{goto a5
}
c5=1
hA=int64(*_u8(a,uint32(aL)))
cj=base.I64_rotl(hA*2870177450012600261^be,int64(11))* -7046029288634856825
c6=H-c5
c7=aL+c5
a6:if H==1{w=cj
goto a
}
aM=c7
fs=cj
c8=c6
a7:hB=int64(*_u8(a,uint32(aM+1)))
ft=2870177450012600261
hC=int64(*_u8(a,uint32(aM)))
fu=11
fv= -7046029288634856825
fw=base.I64_rotl(hB*ft^base.I64_rotl(hC*ft^fs,fu)*fv,fu)*fv
c9=2
da=c8-c9
if da!=0{aM=aM+c9
fs=fw
c8=da
goto a7
}
w=fw
goto a
aY:G=p
e8=e7
e9=7046029288634856825
fa= -4417276706812531889
fb=6983438078262162902
a8:hs= *_i64(a,uint32(G))
a6= -4417276706812531889
a7=31
fc=base.I64_rotl(hs*a6+fb,a7)
a8= -7046029288634856825
fd=fc*a8
ht= *_i64(a,uint32(G+24))
fe=base.I64_rotl(ht*a6+e9,a7)
ff=fe*a8
hu= *_i64(a,uint32(G+16))
fg=base.I64_rotl(hu*a6+e8,a7)
fh=fg*a8
hv= *_i64(a,uint32(G+8))
fi=base.I64_rotl(hv*a6+fa,a7)
fj=fi*a8
bD=G+32
if uint32(bD)<uint32(p+e-31){G=bD
e8=fh
e9=ff
fa=fj
fb=fd
goto a8
}
a9= -2381459717836149591
ba=31
u= -7046029288634856825
bb=8796714831421723037
ag=bD
bc=base.I64_extend_i32_u(e)+((((base.I64_rotl(fj,int64(7))+base.I64_rotl(fd,int64(1))+base.I64_rotl(fh,int64(12))+base.I64_rotl(ff,int64(18))^base.I64_rotl(fc*a9,ba)*u)*u-bb^base.I64_rotl(fi*a9,ba)*u)*u-bb^base.I64_rotl(fg*a9,ba)*u)*u-bb^base.I64_rotl(fe*a9,ba)*u)*u-bb
goto aZ
a0:cU=8
aH=aG-cU
if aH&cU==0{goto a9
}
cW=ag
ch=bc
cX=aG
cY=bC
ba:if uint32(aH)<8{aJ=aH
ci=ch
aK=cY
goto a2
}
aI=cW
fl=ch
cZ=cX
bb:hx= *_i64(a,uint32(aI))
fm= -4417276706812531889
fn=31
bd= -7046029288634856825
fo=27
fp=8796714831421723037
hy= *_i64(a,uint32(aI+8))
fq=base.I64_rotl(base.I64_rotl(base.I64_rotl(hx*fm,fn)*bd^fl,fo)*bd-fp^base.I64_rotl(hy*fm,fn)*bd,fo)*bd-fp
c0=16
c1=aI+c0
bE=cZ-c0
if 7<uint32(bE){aI=c1
fl=fq
cZ=bE
goto bb
}
c2=c1
fr=fq
c3=bE
goto a1
a9:hw= *_i64(a,uint32(ag))
fk= -7046029288634856825
cV=ag+8
cW=cV
ch=base.I64_rotl(base.I64_rotl(hw*-4417276706812531889,int64(31))*fk^bc,int64(27))*fk-8796714831421723037
cX=aH
cY=cV
goto ba
a3:H=aJ
be=ci
aL=aK
goto a4
a5:cj=be
c6=H
c7=aL
goto a6
aO:I=p
fx=e7
fy=7046029288634856825
fz= -4417276706812531889
fA=6983438078262162902
bc:hD= *_i64(a,uint32(I))
bf= -4417276706812531889
bg=31
fB=base.I64_rotl(hD*bf+fA,bg)
bh= -7046029288634856825
fC=fB*bh
hE= *_i64(a,uint32(I+24))
fD=base.I64_rotl(hE*bf+fy,bg)
fE=fD*bh
hF= *_i64(a,uint32(I+16))
fF=base.I64_rotl(hF*bf+fx,bg)
fG=fF*bh
hG= *_i64(a,uint32(I+8))
fH=base.I64_rotl(hG*bf+fz,bg)
fI=fH*bh
bF=I+32
if uint32(bF)<uint32(p+e-31){I=bF
fx=fG
fy=fE
fz=fI
fA=fC
goto bc
}
bi= -2381459717836149591
bj=31
v= -7046029288634856825
bk=8796714831421723037
ah=bF
bl=base.I64_extend_i32_u(e)+((((base.I64_rotl(fI,int64(7))+base.I64_rotl(fC,int64(1))+base.I64_rotl(fG,int64(12))+base.I64_rotl(fE,int64(18))^base.I64_rotl(fB*bi,bj)*v)*v-bk^base.I64_rotl(fH*bi,bj)*v)*v-bk^base.I64_rotl(fF*bi,bj)*v)*v-bk^base.I64_rotl(fD*bi,bj)*v)*v-bk
goto aP
aQ:db=8
aO=aN-db
if aO&db==0{goto bd
}
dd=ah
ck=bl
de=aN
df=bC
be:if uint32(aO)<8{aQ=aO
cl=ck
aR=df
goto aS
}
aP=dd
fK=ck
dg=de
bf:hI= *_i64(a,uint32(aP))
fL= -4417276706812531889
fM=31
bm= -7046029288634856825
fN=27
fO=8796714831421723037
hJ= *_i64(a,uint32(aP+8))
fP=base.I64_rotl(base.I64_rotl(base.I64_rotl(hI*fL,fM)*bm^fK,fN)*bm-fO^base.I64_rotl(hJ*fL,fM)*bm,fN)*bm-fO
dh=16
di=aP+dh
bG=dg-dh
if 7<uint32(bG){aP=di
fK=fP
dg=bG
goto bf
}
dj=di
fQ=fP
dk=bG
goto aR
bd:hH= *_i64(a,uint32(ah))
fJ= -7046029288634856825
dc=ah+8
dd=dc
ck=base.I64_rotl(base.I64_rotl(hH*-4417276706812531889,int64(31))*fJ^bl,int64(27))*fJ-8796714831421723037
de=aO
df=dc
goto be
aT:J=aQ
bn=cl
aS=aR
goto aU
aV:cm=bn
dn=J
do=aS
goto aW
X:dB=0
goto Y
Z:bH=dD
goto aa
ab:dF=31
goto ac
ad:bI=c-aU
goto ae
af:dG=Y
goto ag
ah:Fn14820(m,l0,l2,l3,bI,c)
a=m.M
gB= *_i32(a,uint32(l3)+28)
switch gB-1{case 0:goto bg
case 1:goto bh
case 2,3,4:goto bi
case 5,6,7,8:goto bj
default:}
b:hm= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+28)=c-hm
goto ai
bj:eZ= *_i32(a,uint32(l0)+28)
e0= *_i32(a,uint32(l0)+4)
a4=c-8-e0
if uint32(eZ)<uint32(a4){goto bk
}
z: *_i32(a,uint32(l0)+28)=a4
goto b
bi:gU= *_i32(a,uint32(l0)+108)
if gU!=0{goto bl
}
g8= *_i32(a,uint32(l3)+140)
if g8==1{goto bm
}
eS= *_i32(a,uint32(l0)+192)
hf= *_i32(a,uint32(l0)+92)
eT= *_i32(a,uint32(l0)+200)
eU= *_i32(a,uint32(l0)+28)
eV= *_i32(a,uint32(l0)+4)
ca=c-8-eV
if uint32(eU)<uint32(ca){goto bn
}
bo: *_i32(a,uint32(l0)+28)=ca
switch eT-5{case 0:case 1:case 2:case 3:default:}
goto b
bh:aW=c-8
bP= *_i32(a,uint32(l0)+4)
bQ= *_i32(a,uint32(l0)+28)
dS=bP+bQ
dT=dS+2
dU= *_i32(a,uint32(l0)+100)
dV= *_i32(a,uint32(l0)+200)
Q= *_i32(a,uint32(l0)+92)
if l7==1{goto bp
}
if uint32(aW)<uint32(dT){goto r
}
d6= *_i32(a,uint32(l0)+188)
d7=64
gQ= *_i32(a,uint32(l0)+192)
co=base.I64_extend_i32_u(d7-gQ)
bp=base.I64_extend_i32_u(d7-d6)
A=bQ
bq:s=A+bP
switch dV-5{case 0:goto br
case 1:goto bs
case 2:goto bt
case 3:goto bu
default:}
ig= *_i64(a,uint32(s))
gR= *_i32(a,uint32(s))
ay=ig
am=int32(uint32(gR*-1640531535)>>(uint(32-d6)%32))
e:d8=2
*_i32(a,uint32(dU+am<<(uint(d8)%32)))=A
*_i32(a,uint32(Q+base.I32_wrap_i64(int64(uint64(ay*-3523014627327384477)>>(uint(co)%64)))<<(uint(d8)%32)))=A
if l6==0{goto A
}
ih= *_i64(a,uint32(s+1))
d9=Q+base.I32_wrap_i64(int64(uint64(ih*-3523014627327384477)>>(uint(co)%64)))<<2
gS= *_i32(a,uint32(d9))
if gS==0{goto bv
}
bw:ea=2
ii= *_i64(a,uint32(s+ea))
eb=Q+base.I32_wrap_i64(int64(uint64(ii*-3523014627327384477)>>(uint(co)%64)))<<(uint(ea)%32)
gT= *_i32(a,uint32(eb))
if gT!=0{goto A
}
*_i32(a,uint32(eb))=A+2
A:ec=A+3
if uint32(bP+ec+2)<=uint32(aW){A=ec
goto bq
}
r:goto b
bg:aV=c-6
bJ= *_i32(a,uint32(l0)+4)
bK= *_i32(a,uint32(l0)+28)
dH=bJ+bK
dI=dH+3
dJ= *_i32(a,uint32(l0)+200)
K= *_i32(a,uint32(l0)+92)
if l7==1{goto bx
}
if uint32(aV)<=uint32(dI){goto s
}
dN= *_i32(a,uint32(l0)+192)
bN=32-dN
j=base.I64_extend_i32_u(64-dN)
bO=dJ-5
P=bK
by:d=P+bJ
switch bO{case 0:goto bz
case 1:goto bA
case 2:goto bB
case 3:goto bC
default:}
gH= *_i32(a,uint32(d))
aj=int32(uint32(gH*-1640531535)>>(uint(bN)%32))
f: *_i32(a,uint32(K+aj<<2))=P
if l6==0{goto B
}
switch bO{case 0:goto bD
case 1:goto bE
case 2:goto bF
case 3:goto bG
default:}
gI= *_i32(a,uint32(d+1))
ak=int32(uint32(gI*-1640531535)>>(uint(bN)%32))
g:dO=K+ak<<2
gJ= *_i32(a,uint32(dO))
if gJ==0{goto bH
}
bI:switch bO{case 0:goto bJ
case 1:goto bK
case 2:goto bL
case 3:goto bM
default:}
gK= *_i32(a,uint32(d+2))
al=int32(uint32(gK*-1640531535)>>(uint(bN)%32))
h:dP=K+al<<2
gL= *_i32(a,uint32(dP))
if gL!=0{goto B
}
*_i32(a,uint32(dP))=P+2
B:dQ=3
dR=P+dQ
if uint32(bJ+dR+dQ)<uint32(aV){P=dR
goto by
}
s:goto b
bx:if uint32(aV)<=uint32(dI){goto s
}
dK= *_i32(a,uint32(l0)+192)
bL=24-dK
i=base.I64_extend_i32_u(56-dK)
bM=dJ-5
b=dH
ai=bK<<8
bN:switch bM{case 0:goto bO
case 1:goto bP
case 2:goto bQ
case 3:goto bR
default:}
gC= *_i32(a,uint32(b))
L=int32(uint32(gC*-1640531535)>>(uint(bL)%32))
i: *_i32(a,uint32(K+int32(uint32(L)>>6)&67108860))=ai+L&255
if l6==0{goto C
}
switch bM{case 0:goto bS
case 1:goto bT
case 2:goto bU
case 3:goto bV
default:}
gD= *_i32(a,uint32(b+1))
N=int32(uint32(gD*-1640531535)>>(uint(bL)%32))
j:dL=K+int32(uint32(N)>>6)&67108860
gE= *_i32(a,uint32(dL))
if gE==0{goto bW
}
bX:switch bM{case 0:goto bY
case 1:goto bZ
case 2:goto b0
case 3:goto b1
default:}
gF= *_i32(a,uint32(b+2))
O=int32(uint32(gF*-1640531535)>>(uint(bL)%32))
k:dM=K+int32(uint32(O)>>6)&67108860
gG= *_i32(a,uint32(dM))
if gG!=0{goto C
}
*_i32(a,uint32(dM))=ai+O&255+512
C:if uint32(b+6)<uint32(aV){b=b+3
ai=ai+768
goto bN
}
goto s
bR:hR= *_i64(a,uint32(b))
L=base.I32_wrap_i64(int64(uint64(hR*-3523014627327384477)>>(uint(i)%64)))
goto i
bQ:hQ= *_i64(a,uint32(b))
L=base.I32_wrap_i64(int64(uint64(hQ*-3523014627193167104)>>(uint(i)%64)))
goto i
bP:hP= *_i64(a,uint32(b))
L=base.I32_wrap_i64(int64(uint64(hP*-3523014627193847808)>>(uint(i)%64)))
goto i
bO:hO= *_i64(a,uint32(b))
L=base.I32_wrap_i64(int64(uint64(hO*-3523014627271114752)>>(uint(i)%64)))
goto i
bV:hV= *_i64(a,uint32(b+1))
N=base.I32_wrap_i64(int64(uint64(hV*-3523014627327384477)>>(uint(i)%64)))
goto j
bU:hU= *_i64(a,uint32(b+1))
N=base.I32_wrap_i64(int64(uint64(hU*-3523014627193167104)>>(uint(i)%64)))
goto j
bT:hT= *_i64(a,uint32(b+1))
N=base.I32_wrap_i64(int64(uint64(hT*-3523014627193847808)>>(uint(i)%64)))
goto j
bS:hS= *_i64(a,uint32(b+1))
N=base.I32_wrap_i64(int64(uint64(hS*-3523014627271114752)>>(uint(i)%64)))
goto j
bW: *_i32(a,uint32(dL))=ai+N&255+256
goto bX
b1:hZ= *_i64(a,uint32(b+2))
O=base.I32_wrap_i64(int64(uint64(hZ*-3523014627327384477)>>(uint(i)%64)))
goto k
bY:hY= *_i64(a,uint32(b+2))
O=base.I32_wrap_i64(int64(uint64(hY*-3523014627271114752)>>(uint(i)%64)))
goto k
bZ:hX= *_i64(a,uint32(b+2))
O=base.I32_wrap_i64(int64(uint64(hX*-3523014627193847808)>>(uint(i)%64)))
goto k
b0:hW= *_i64(a,uint32(b+2))
O=base.I32_wrap_i64(int64(uint64(hW*-3523014627193167104)>>(uint(i)%64)))
goto k
bC:h3= *_i64(a,uint32(d))
aj=base.I32_wrap_i64(int64(uint64(h3*-3523014627327384477)>>(uint(j)%64)))
goto f
bB:h2= *_i64(a,uint32(d))
aj=base.I32_wrap_i64(int64(uint64(h2*-3523014627193167104)>>(uint(j)%64)))
goto f
bA:h1= *_i64(a,uint32(d))
aj=base.I32_wrap_i64(int64(uint64(h1*-3523014627193847808)>>(uint(j)%64)))
goto f
bz:h0= *_i64(a,uint32(d))
aj=base.I32_wrap_i64(int64(uint64(h0*-3523014627271114752)>>(uint(j)%64)))
goto f
bG:h7= *_i64(a,uint32(d+1))
ak=base.I32_wrap_i64(int64(uint64(h7*-3523014627327384477)>>(uint(j)%64)))
goto g
bF:h6= *_i64(a,uint32(d+1))
ak=base.I32_wrap_i64(int64(uint64(h6*-3523014627193167104)>>(uint(j)%64)))
goto g
bE:h5= *_i64(a,uint32(d+1))
ak=base.I32_wrap_i64(int64(uint64(h5*-3523014627193847808)>>(uint(j)%64)))
goto g
bD:h4= *_i64(a,uint32(d+1))
ak=base.I32_wrap_i64(int64(uint64(h4*-3523014627271114752)>>(uint(j)%64)))
goto g
bH: *_i32(a,uint32(dO))=P+1
goto bI
bM:ib= *_i64(a,uint32(d+2))
al=base.I32_wrap_i64(int64(uint64(ib*-3523014627327384477)>>(uint(j)%64)))
goto h
bJ:ia= *_i64(a,uint32(d+2))
al=base.I32_wrap_i64(int64(uint64(ia*-3523014627271114752)>>(uint(j)%64)))
goto h
bK:h9= *_i64(a,uint32(d+2))
al=base.I32_wrap_i64(int64(uint64(h9*-3523014627193847808)>>(uint(j)%64)))
goto h
bL:h8= *_i64(a,uint32(d+2))
al=base.I32_wrap_i64(int64(uint64(h8*-3523014627193167104)>>(uint(j)%64)))
goto h
bp:if uint32(aW)<uint32(dT){goto r
}
dW= *_i32(a,uint32(l0)+188)
dX=56
gM= *_i32(a,uint32(l0)+192)
cn=base.I64_extend_i32_u(dX-gM)
bo=base.I64_extend_i32_u(dX-dW)
R=bQ<<8
l=dS
b2:switch dV-5{case 0:goto b3
case 1:goto b4
case 2:goto b5
case 3:goto b6
default:}
ic= *_i64(a,uint32(l))
gN= *_i32(a,uint32(l))
ax=ic
S=int32(uint32(gN*-1640531535)>>(uint(24-dW)%32))
l:dY=6
dZ=67108860
d0=255
*_i32(a,uint32(dU+int32(uint32(S)>>(uint(dY)%32))&dZ))=R+S&d0
d1=base.I32_wrap_i64(int64(uint64(ax*-3523014627327384477)>>(uint(cn)%64)))
*_i32(a,uint32(Q+int32(uint32(d1)>>(uint(dY)%32))&dZ))=R+d1&d0
if l6==0{goto D
}
id= *_i64(a,uint32(l+1))
d2=base.I32_wrap_i64(int64(uint64(id*-3523014627327384477)>>(uint(cn)%64)))
d3=Q+int32(uint32(d2)>>6)&67108860
gO= *_i32(a,uint32(d3))
if gO==0{goto b7
}
b8:ie= *_i64(a,uint32(l+2))
d4=base.I32_wrap_i64(int64(uint64(ie*-3523014627327384477)>>(uint(cn)%64)))
d5=Q+int32(uint32(d4)>>6)&67108860
gP= *_i32(a,uint32(d5))
if gP!=0{goto D
}
*_i32(a,uint32(d5))=R+d4&255+512
D:if uint32(l+5)<=uint32(aW){R=R+768
l=l+3
goto b2
}
goto r
b6:f2= *_i64(a,uint32(l))
ax=f2
S=base.I32_wrap_i64(int64(uint64(f2*-3523014627327384477)>>(uint(bo)%64)))
goto l
b3:f1= *_i64(a,uint32(l))
ax=f1
S=base.I32_wrap_i64(int64(uint64(f1*-3523014627271114752)>>(uint(bo)%64)))
goto l
b4:f0= *_i64(a,uint32(l))
ax=f0
S=base.I32_wrap_i64(int64(uint64(f0*-3523014627193847808)>>(uint(bo)%64)))
goto l
b5:fZ= *_i64(a,uint32(l))
ax=fZ
S=base.I32_wrap_i64(int64(uint64(fZ*-3523014627193167104)>>(uint(bo)%64)))
goto l
b7: *_i32(a,uint32(d3))=R+d2&255+256
goto b8
bu:f6= *_i64(a,uint32(s))
ay=f6
am=base.I32_wrap_i64(int64(uint64(f6*-3523014627327384477)>>(uint(bp)%64)))
goto e
br:f5= *_i64(a,uint32(s))
ay=f5
am=base.I32_wrap_i64(int64(uint64(f5*-3523014627271114752)>>(uint(bp)%64)))
goto e
bs:f4= *_i64(a,uint32(s))
ay=f4
am=base.I32_wrap_i64(int64(uint64(f4*-3523014627193847808)>>(uint(bp)%64)))
goto e
bt:f3= *_i64(a,uint32(s))
ay=f3
am=base.I32_wrap_i64(int64(uint64(f3*-3523014627193167104)>>(uint(bp)%64)))
goto e
bv: *_i32(a,uint32(d9))=A+1
goto bw
bl:bR= *_i32(a,uint32(l0)+4)
q=c-8-bR
an= *_i32(a,uint32(l0)+192)
aX=an-2
ed=int32(3)<<(uint(aX)%32)
T= *_i32(a,uint32(l0)+28)
if uint32(ed)<uint32(q){goto b9
}
n=T
ca:bS=1
gV= *_i32(a,uint32(l0)+188)
ee=bS<<(uint(gV)%32)
gW= *_i32(a,uint32(l0)+196)
bT=bS<<(uint(gW)%32)-3
U=bS<<(uint(aX)%32)
ef=U<<2
g= *_i32(a,uint32(l0)+92)
gX= *_i32(a,uint32(l0)+100)
if uint32(T)<uint32(q){goto cb
}
cc:if uint32(ee)<uint32(q-T){goto cd
}
aq=T
ce:aY=ef+g
ei=1
if uint32(bT)<=uint32(ei){goto cf
}
bV=bT
cg:if 255<=uint32(bV){goto ch
}
bW=bV
ci:bX=0
h=0
cj:ej=g+bX<<2
bY= *_i32(a,uint32(ej))
if uint32(bY)<uint32(n){goto ck
}
bZ= *_i32(a,uint32(aY+(bY-n)<<2))
if uint32(bZ)<uint32(n){goto cl
}
b0= *_i32(a,uint32(aY+(bZ-n)<<2))
if uint32(b0)<uint32(n){goto cm
}
if bT==0{goto cn
}
ek=2
g1= *_i32(a,uint32(aY+(b0-n)<<(uint(ek)%32)))
t=0
el=bW*255
W=g1
b1=gX+h<<(uint(ek)%32)
b2=base.B2i32(uint32(bY)<uint32(aq))+base.B2i32(uint32(bZ)<uint32(aq))+base.B2i32(uint32(b0)<uint32(aq))
co:if uint32(W)<uint32(aq){goto cp
}
en=b2
cq: *_i32(a,uint32(b1))=W
if uint32(W)<uint32(n){goto cr
}
ep=el-256
g2= *_i32(a,uint32(aY+(W-n)<<2))
eq=t-1
if 0-bW!=eq{t=eq
el=ep
W=g2
b1=b1+4
b2=en
goto co
}
B=h<<8-ep
C=h-t+1
c: *_i32(a,uint32(ej))=B
es=bX+1
if es!=U{bX=es
h=C
goto cj
}
et=int32(16)<<(uint(aX)%32)
if aX!=0{goto cs
}
g5= *_i32(a,uint32(g+U<<2-4))
ez=g+(et-16)
*_i32(a,uint32(ez)+8)=0
*_i64(a,uint32(ez))=0
*_i32(a,uint32(g)+12)=g5
ct:eA= *_i32(a,uint32(l0)+28)
if uint32(eA)<uint32(q){goto cu
}
cv: *_i32(a,uint32(l0)+28)=q
goto b
b9:n=q-ed
goto ca
cb:eg=2
bq=base.I64_extend_i32_u(66-an)
ao=T
bU=g+(T<<(uint(eg)%32)+ef-n<<(uint(eg)%32))
cw:ap=ao+bR
gY= *_i32(a,uint32(l0)+200)
switch gY-5{case 0:goto cx
case 1:goto cy
case 2:goto cz
case 3:goto cA
default:}
gZ= *_i32(a,uint32(ap))
V=int32(uint32(gZ*-1640531535)>>(uint(34-an)%32))
m:if uint32(n)<=uint32(ao){goto cB
}
cC: *_i32(a,uint32(g+V<<2))=ao
eh=ao+1
if uint32(eh)<uint32(q){ao=eh
bU=bU+4
goto cw
}
goto cc
cA:im= *_i64(a,uint32(ap))
V=base.I32_wrap_i64(int64(uint64(im*-3523014627327384477)>>(uint(bq)%64)))
goto m
cz:il= *_i64(a,uint32(ap))
V=base.I32_wrap_i64(int64(uint64(il*-3523014627193167104)>>(uint(bq)%64)))
goto m
cy:ik= *_i64(a,uint32(ap))
V=base.I32_wrap_i64(int64(uint64(ik*-3523014627193847808)>>(uint(bq)%64)))
goto m
cx:ij= *_i64(a,uint32(ap))
V=base.I32_wrap_i64(int64(uint64(ij*-3523014627271114752)>>(uint(bq)%64)))
goto m
cB:g0= *_i32(a,uint32(g+V<<2))
*_i32(a,uint32(bU))=g0
goto cC
cd:aq=q-ee
goto ce
cf:bV=ei
goto cg
ch:bW=255
goto ci
ck:B=0
C=h
goto c
cl:B=0
C=h
goto c
cm:B=0
C=h
goto c
cn:B=0
C=h
goto c
E:if t!=0{goto cD
}
er=0
cE:B=er
C=h-t
goto c
cp:if W==0{goto E
}
em=b2+1
if 3<uint32(em){goto E
}
en=em
goto cq
cr:eo=1
B=h<<8-t+eo
C=h-t+eo
goto c
cD:er=h<<8-t
goto cE
cs:X=int32(int64(et)+int64(g))-32
aZ=U<<2+g-8
a0=U<<4+g-20
eu=U& -2
cF:g3= *_i32(a,uint32(aZ+4))
ev=0
*_i32(a,uint32(X+24))=ev
ew=16
f7=0
*_i64(a,uint32(X+ew))=f7
*_i32(a,uint32(a0+ew))=g3
g4= *_i32(a,uint32(aZ))
*_i32(a,uint32(X)+8)=ev
*_i64(a,uint32(X))=f7
*_i32(a,uint32(a0))=g4
ex=32
ey=eu-2
if ey!=0{X=X-ex
aZ=aZ-8
a0=a0-ex
eu=ey
goto cF
}
goto ct
cu:br=base.I64_extend_i32_u(66-an)
a1=eA
cG:ar=a1+bR
g6= *_i32(a,uint32(l0)+200)
switch g6-5{case 0:goto cH
case 1:goto cI
case 2:goto cJ
case 3:goto cK
default:}
g7= *_i32(a,uint32(ar))
as=int32(uint32(g7*-1640531535)>>(uint(34-an)%32))
n:eB=4
b3=g+as<<(uint(eB)%32)
ir= *_i64(a,uint32(b3))
*_i32(a,uint32(b3))=a1
*_i64(a,uint32(b3+eB))=ir
eC=a1+1
if uint32(eC)<uint32(q){a1=eC
goto cG
}
goto cv
cK:iq= *_i64(a,uint32(ar))
as=base.I32_wrap_i64(int64(uint64(iq*-3523014627327384477)>>(uint(br)%64)))
goto n
cJ:ip= *_i64(a,uint32(ar))
as=base.I32_wrap_i64(int64(uint64(ip*-3523014627193167104)>>(uint(br)%64)))
goto n
cI:io= *_i64(a,uint32(ar))
as=base.I32_wrap_i64(int64(uint64(io*-3523014627193847808)>>(uint(br)%64)))
goto n
cH:in= *_i64(a,uint32(ar))
as=base.I32_wrap_i64(int64(uint64(in*-3523014627271114752)>>(uint(br)%64)))
goto n
bm:g9= *_i32(a,uint32(l3)+12)
eD=int32(1)<<(uint(g9)%32)
if eD!=0{goto cL
}
cM:eE= *_i32(a,uint32(l0)+28)
eF= *_i32(a,uint32(l0)+4)
b4=c-8-eF
if uint32(eE)<uint32(b4){goto cN
}
cO: *_i32(a,uint32(l0)+28)=b4
goto b
cL:ha= *_i32(a,uint32(l0)+40)
base.MemoryFill(m,ha,int32(0),eD)
goto cM
cN:eG=4
eH= *_i32(a,uint32(l0)+196)
if uint32(eH)<=uint32(eG){goto cP
}
b5=eH
cQ:if 6<=uint32(b5){goto cR
}
b6=b5
cS:eI=int32(int64(int32(-1)<<(uint(b6)%32))^int64(int32(-1)))
hb= *_i32(a,uint32(l0)+40)
hc= *_i32(a,uint32(l0)+92)
eJ= *_i32(a,uint32(l0)+36)
f8=base.I64_extend_i32_u(56-eJ)
eK=6
eL= *_i32(a,uint32(l0)+200)
if uint32(eK)<=uint32(eL){goto cT
}
eM=eL
cU:a2=eE
cV:b7=eF+a2
cp= *_i64(a,uint32(l0)+80)
switch eM-5{case 0:goto cW
case 1:goto cX
default:}
hd= *_i32(a,uint32(b7))
a3=int32(uint32(base.I32_wrap_i64(cp)^hd*-1640531535)>>(uint(24-eJ)%32))
F:eN=int32(uint32(a3)>>8)<<(uint(b6)%32)
b8=int32(int64(hb)+int64(eN))
he=int32(*_u8(a,uint32(b8)))
eO=(he+63)&eI
if eO!=0{goto cY
}
eP=eI
cZ:b9=eP+eO
*_u8(a,uint32(b8))=uint8(b9)
*_u8(a,uint32(b8+b9))=uint8(a3)
eQ=2
*_i32(a,uint32(hc+eN<<(uint(eQ)%32)+b9<<(uint(eQ)%32)))=a2
eR=a2+1
if uint32(eR)<uint32(b4){a2=eR
goto cV
}
goto cO
cP:b5=eG
goto cQ
cR:b6=6
goto cS
cT:eM=eK
goto cU
cX:it= *_i64(a,uint32(b7))
a3=base.I32_wrap_i64(int64(uint64(it*-3523014627193847808^cp)>>(uint(f8)%64)))
goto F
cW:is= *_i64(a,uint32(b7))
a3=base.I32_wrap_i64(int64(uint64(is*-3523014627271114752^cp)>>(uint(f8)%64)))
goto F
cY:eP=0
goto cZ
bn:eW= -1
hg= *_i32(a,uint32(l0)+188)
hh= *_i32(a,uint32(l0)+100)
bs=base.I64_extend_i32_u(64-eS)
at=eU
c0:au=eV+at
switch eT-5{case 0:goto c1
case 1:goto c2
case 2:goto c3
case 3:goto c4
default:}
hi= *_i32(a,uint32(au))
av=int32(uint32(hi*-1640531535)>>(uint(32-eS)%32))
o:eX=hf+av<<2
hj= *_i32(a,uint32(eX))
*_i32(a,uint32(hh+at&int32(int64(eW<<(uint(hg)%32))^int64(eW))<<2))=hj
*_i32(a,uint32(eX))=at
eY=at+1
if uint32(eY)<uint32(ca){at=eY
goto c0
}
goto bo
c4:ix= *_i64(a,uint32(au))
av=base.I32_wrap_i64(int64(uint64(ix*-3523014627327384477)>>(uint(bs)%64)))
goto o
c3:iw= *_i64(a,uint32(au))
av=base.I32_wrap_i64(int64(uint64(iw*-3523014627193167104)>>(uint(bs)%64)))
goto o
c2:iv= *_i64(a,uint32(au))
av=base.I32_wrap_i64(int64(uint64(iv*-3523014627193847808)>>(uint(bs)%64)))
goto o
c1:iu= *_i64(a,uint32(au))
av=base.I32_wrap_i64(int64(uint64(iu*-3523014627271114752)>>(uint(bs)%64)))
goto o
bk:hk= *_i32(a,uint32(l0)+200)
cb=eZ
c5:hl=Fn14939(m,l0,e0+cb,c,a4,hk,0)
a=m.M
e1=hl+cb
if uint32(e1)<uint32(a4){cb=e1
goto c5
}
goto z
goto z
}
func Fn14903(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e3,c,cg,ch,ci,bp,cj,aZ,bq,i,d,f,br,Q,e4,ck int32
var R,cl,a0,cm,b,cn,co,cp,cq,w,bs,cr,a1,cs,bt,e5 int32
var bu,ct,cu,r,aA,a2,cv,g,e,aB,bv,cw,cx,bw,S,e6 int32
var a3,e7,e8,x,aC,bx,cy,a4,cz,cA,cB,T,cC,cD,cE,cF int32
var cG,aD,U,e9,fa,cH,by,V,fb,fc,cI,E,a5,cJ,cK,cL int32
var cM,cN,W,cO,cP,cQ,cR,cS,aE,X,fd,fe,cT,bz,Y,ff int32
var fg,cU,bA,cV,F,bB,fh,fi,fj,fk,fl,fm,fn,fo,fp,j int32
var fq,a6,bC,fr,bD,G,Z,aF,aa,h,ab,fs,a7,ft,fu,y int32
var aG,bE,cW,a8,cX,cY,cZ,ac,c0,c1,c2,c3,c4,aH,ad,fv int32
var fw,c5,bF,ae,fx,fy,c6,H,a9,c7,c8,c9,da,db,af,dc int32
var dd,de,df,dg,aI,ag,fz,fA,dh,bG,ah,fB,fC,di,bH,bI int32
var dj,dk,l,v,n,fD,fE,fF,fG,fH,fI,fJ,fK,fL,o,dl int32
var dm,k,ai,fM,ba,fN,fO,z,aJ,bJ,dn,bb,do,dp,dq,aj int32
var dr,ds,dt,du,dv,aK,ak,fP,fQ,dw,bK,al,fR,fS,dx,I int32
var bc,dy,dz,dA,dB,dC,am,dD,dE,dF,dG,dH,aL,an,fT,fU int32
var dI,bL,ao,fV,fW,dJ,bM,bN,dK,dL,J,ap,K,fX,fY,fZ int32
var f0,f1,f2,f3,f4,f5,p,dM,dN,bO,bP,aM,A,s,B,dO int32
var bd,f6,bQ,bR,aN,be,bS,f7,f8,dP,dQ,dR,bf,bg,bT,C int32
var bU,bV,L,N,bh,aO,aq,dS,dT,dU,dV,dW,dX,aP,ar,dY int32
var dZ,d0,d1,as,bW,d2,bX,bY,d3,f9,bZ,d4,d5,d6,d7,d8 int32
var t,u,ga,d9,gb,ea,gc,eb,gd,ec,ge,ed,gf,ee,gg,ef int32
var gh,eg,eh,gi,b0,gj,gk,gl,ei,O,ej,gm,ek,bi,gn,bj int32
var el,em,en,eo,b1,ep,bk,eq,b2,gp,b3,er,es,q,b4,et int32
var b5,aQ,b6,bl,b7,aR,gq,eu,b8,gr,gs,ev,D,aS,b9,ew int32
var bm,ex,ey,ez,at,eA,eB,eC,eD,eE,aT,au,gt,gu,eF,ca int32
var av,gv,gw,eG,P,bn,eH,eI,eJ,eK,eL,aw,eM,eN,eO,eP int32
var eQ,aU,ax,gx,gy,eR,cb,ay,gz,gA,eS,cc,cd,eT,gB,az int32
var eU,gC,eV,gD,eW,bo,aV,aW,aX,aY,eX,eY,eZ,e0 int32
var e1,ce,gE,gF,gG,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR int64
var gS,gT,e2,cf,gU,gV,gW,gX int64
_,_,_,_,_,_=e6,fq,fs,fM,f6,gq
e3=m.G0
c=e3-16
m.G0=c
cg= *_i32(a,uint32(l2)+4)
ch= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
ci= *_i32(a,uint32(l0)+196)
bp=4
cj= *_i32(a,uint32(l0)+200)
if uint32(cj)<=uint32(bp){goto K
}
aZ=cj
L:if 6<=uint32(aZ){goto M
}
bq=aZ
N:i= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
f=i+d
br= *_i32(a,uint32(l0)+180)
Q= *_i32(a,uint32(br)+4)
e4= *_i32(a,uint32(br)+12)
ck=Q+e4
R= *_i32(a,uint32(br))
cl=base.B2i32(l3-f==ck-R)
a0= *_i32(a,uint32(l0)+28)
cm=8
b=l3+l4
cn=b-15
co=a0+i
cp=cn-co
if uint32(cm)<=uint32(cp){goto O
}
cq=cp
P:w=b-16
if uint32(co)<=uint32(w){goto Q
}
bs=0
R:if uint32(a0)<uint32(a0+bs){goto S
}
T:if cl<l4-16{goto U
}
eX=l3
eY=ch
eZ=cg
V: *_i32(a,uint32(l2)+4)=eZ
*_i32(a,uint32(l2))=eY
m.G0=c+16
return b-eX
K:aZ=bp
goto L
M:bq=6
goto N
O:cq=cm
goto P
Q:bs=cq
goto R
S:cr= *_i32(a,uint32(l0)+36)
e1=base.I64_extend_i32_u(56-cr)
ce= *_i64(a,uint32(l0)+80)
a1=a0
cs=bs
W:bt=a1+i
switch bq-5{case 0:goto X
case 1:goto Y
default:}
e5= *_i32(a,uint32(bt))
bu=int32(uint32(e5*-1640531535^base.I32_wrap_i64(ce))>>(uint(24-cr)%32))
o: *_i32(a,uint32(l0+44+a1&7<<2))=bu
ct=1
cu=cs-ct
if cu!=0{a1=a1+ct
cs=cu
goto W
}
goto T
Y:gF= *_i64(a,uint32(bt))
bu=base.I32_wrap_i64(int64(uint64(gF*-3523014627193847808^ce)>>(uint(e1)%64)))
goto o
X:gE= *_i64(a,uint32(bt))
bu=base.I32_wrap_i64(int64(uint64(gE*-3523014627271114752^ce)>>(uint(e1)%64)))
goto o
U:if uint32(bp)<uint32(ci){goto Z
}
r=4
aa:aA=b-32
a2=Q-R+d
cv=Q-a2
g=l3
e=l3+cl
aB=ch
bv=cg
ab:cw=1
cx=e+cw
bw=aB+i
S=e-bw+cw
if 4294967292<uint32(S-d){F=0
goto p
}
e6=base.B2i32(uint32(S)<uint32(d))
if uint32(S)<uint32(d){goto ac
}
a3=S+i
ad:e7= *_i32(a,uint32(a3))
e8= *_i32(a,uint32(cx))
if e7!=e8{F=0
goto p
}
x=e+5
aC=a3+4
if uint32(S)<uint32(d){goto ae
}
bx=b
af:cy=x+(bx-aC)
if uint32(cy)<uint32(b){goto ag
}
a4=b
ah:cz=a4-3
if uint32(x)<uint32(cz){goto ai
}
aD=aC
U=x
aj:if uint32(a4-1)<=uint32(U){by=aD
V=U
goto q
}
e9=int32(*_u16(a,uint32(aD)))
fa=int32(*_u16(a,uint32(U)))
if e9!=fa{by=aD
V=U
goto q
}
cH=2
by=aD+cH
V=U+cH
q:if uint32(V)<uint32(a4){goto ak
}
cI=V
al:E=cI-x
r:if bx==E+aC{goto am
}
cV=E
an:F=cV+4
p: *_i32(a,uint32(c)+12)=999999999
bB=aZ-4
switch bB{case 0:goto ao
case 1:goto ap
default:}
switch r-4{case 0:goto aq
case 1:goto ar
default:}
fp=Fn14882(m,l0,e,b,c+12)
a=m.M
j=fp
a:fq=base.B2i32(uint32(F)<uint32(j))
if uint32(F)<uint32(j){goto as
}
a6=F
at:if 4<=uint32(a6){goto au
}
ei=e-g
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(ei))
aV=g
aW=e+int32(uint32(ei)>>8)+1
aX=aB
aY=bv
g:if uint32(aW)<uint32(w){g=aV
e=aW
aB=aX
bv=aY
goto ab
}
eX=aV
eY=aX
eZ=aY
goto V
Z:r=ci
goto aa
ac:a3=Q+(S-a2)
goto ad
ae:bx=R
goto af
av:E=int32(uint32(base.I32_ctz(cA^cB))>>3)
goto r
ag:a4=cy
goto ah
ai:cA= *_i32(a,uint32(aC))
cB= *_i32(a,uint32(x))
if cA!=cB{goto av
}
T=0
aw:cC=T+(e+9)
if uint32(cz)<=uint32(cC){goto ax
}
cD=T+4
cE= *_i32(a,uint32(T+(a3+8)))
cF= *_i32(a,uint32(cC))
if cE==cF{T=cD
goto aw
}
E=int32(uint32(base.I32_ctz(cF^cE))>>3)+cD
goto r
ax:cG=4
aD=aC+T+cG
U=x+T+cG
goto aj
ak:fb=int32(*_u8(a,uint32(by)))
fc=int32(*_u8(a,uint32(V)))
cI=V+base.B2i32(fb==fc)
goto al
am:a5=x+E
cJ=b-3
if uint32(cJ)<=uint32(a5){goto ay
}
cK= *_i32(a,uint32(f))
cL= *_i32(a,uint32(a5))
if cK!=cL{goto az
}
cM=4
cN=x+E
W=0
aA:cO=cN+cM+W
if uint32(cJ)<=uint32(cO){goto aB
}
cP=W+4
cQ= *_i32(a,uint32(W+(f+cM)))
cR= *_i32(a,uint32(cO))
if cQ==cR{W=cP
goto aA
}
bA=int32(uint32(base.I32_ctz(cQ^cR))>>3)+cP
s:cV=bA+E
goto an
az:bA=int32(uint32(base.I32_ctz(cK^cL))>>3)
goto s
h:if uint32(Y)<uint32(b){goto aC
}
cU=Y
aD:bA=cU-a5
goto s
t:if uint32(b-1)<=uint32(X){bz=aE
Y=X
goto h
}
fd=int32(*_u16(a,uint32(aE)))
fe=int32(*_u16(a,uint32(X)))
if fd!=fe{bz=aE
Y=X
goto h
}
cT=2
bz=aE+cT
Y=X+cT
goto h
ay:aE=f
X=a5
goto t
aB:cS=4
aE=f+W+cS
X=cN+W+cS
goto t
aC:ff=int32(*_u8(a,uint32(bz)))
fg=int32(*_u8(a,uint32(Y)))
cU=Y+base.B2i32(ff==fg)
goto aD
i: *_i32(a,uint32(O))=B
*_u16(a,uint32(O)+4)=uint16(L)
ej=bT-3
if 65536<=uint32(ej){goto aE
}
aF: *_u16(a,uint32(O)+6)=uint16(ej)
ek=O+8
*_i32(a,uint32(l1)+4)=ek
bi=bT+C
gn= *_i32(a,uint32(l0)+220)
if gn!=0{goto aG
}
aH:if uint32(w)<uint32(bi){goto aI
}
b4=bi
b5=ek
b6=bV
b7=bU
q=b4
et=b5
aQ=b6
bl=b7
aJ:aR=q-(aQ+i)
if 4294967292<uint32(aR-d){goto u
}
gq=base.B2i32(uint32(aR)<uint32(d))
if uint32(aR)<uint32(d){goto aK
}
eu=i
aL:b8=eu+aR
gr= *_i32(a,uint32(b8))
gs= *_i32(a,uint32(q))
if gr!=gs{goto u
}
ev=4
D=q+ev
aS=b8+ev
if uint32(aR)<uint32(d){goto aM
}
b9=b
aN:ew=D+(b9-aS)
if uint32(ew)<uint32(b){goto aO
}
bm=b
aP:ex=bm-3
if uint32(D)<uint32(ex){goto aQ
}
aT=aS
au=D
aR:if uint32(bm-1)<=uint32(au){ca=aT
av=au
goto v
}
gt=int32(*_u16(a,uint32(aT)))
gu=int32(*_u16(a,uint32(au)))
if gt!=gu{ca=aT
av=au
goto v
}
eF=2
ca=aT+eF
av=au+eF
v:if uint32(av)<uint32(bm){goto aS
}
eG=av
aT:P=eG-D
w:if b9==P+aS{goto aU
}
cd=P
aV:if uint32(q)<=uint32(aA){goto aW
}
az=et
aX:eU=1
*_i32(a,uint32(az))=eU
gC=0
*_u16(a,uint32(az)+4)=uint16(gC)
eV=cd+eU
if 65536<=uint32(eV){goto aY
}
aZ: *_u16(a,uint32(az)+6)=uint16(eV)
eW=az+8
*_i32(a,uint32(l1)+4)=eW
bo=q+cd+4
if uint32(bo)<=uint32(w){b4=bo
b5=eW
b6=bl
b7=aQ
q=b4
et=b5
aQ=b6
bl=b7
goto aJ
}
aV=bo
aW=bo
aX=aQ
aY=bl
goto g
ap:switch r-4{case 0:goto a0
case 1:goto a1
default:}
fm=Fn14879(m,l0,e,b,c+12)
a=m.M
j=fm
goto a
ao:switch r-4{case 0:goto a2
case 1:goto a3
default:}
fj=Fn14876(m,l0,e,b,c+12)
a=m.M
j=fj
goto a
a3:fi=Fn14875(m,l0,e,b,c+12)
a=m.M
j=fi
goto a
a2:fh=Fn14874(m,l0,e,b,c+12)
a=m.M
j=fh
goto a
a1:fl=Fn14878(m,l0,e,b,c+12)
a=m.M
j=fl
goto a
a0:fk=Fn14877(m,l0,e,b,c+12)
a=m.M
j=fk
goto a
ar:fo=Fn14881(m,l0,e,b,c+12)
a=m.M
j=fo
goto a
aq:fn=Fn14880(m,l0,e,b,c+12)
a=m.M
j=fn
goto a
as:a6=j
goto at
au:if uint32(F)<uint32(j){goto a4
}
bC=cx
a5:fr= *_i32(a,uint32(c)+12)
if uint32(F)<uint32(j){goto a6
}
bD=1
a7:if uint32(w)<=uint32(e){A=a6
s=bC
B=bD
goto d
}
G=e
Z=a6
aF=bC
aa=bD
a8:h=G+1
ab=h-bw
if 4294967292<uint32(ab-d){l=Z
v=aF
n=aa
goto e
}
fs=base.B2i32(uint32(ab)<uint32(d))
if uint32(ab)<uint32(d){goto a9
}
a7=ab+i
ba:ft= *_i32(a,uint32(a7))
fu= *_i32(a,uint32(h))
if ft!=fu{l=Z
v=aF
n=aa
goto e
}
y=G+5
aG=a7+4
if uint32(ab)<uint32(d){goto bb
}
bE=b
bc:cW=y+(bE-aG)
if uint32(cW)<uint32(b){goto bd
}
a8=b
be:cX=a8-3
if uint32(y)<uint32(cX){goto bf
}
aH=aG
ad=y
bg:if uint32(a8-1)<=uint32(ad){bF=aH
ae=ad
goto x
}
fv=int32(*_u16(a,uint32(aH)))
fw=int32(*_u16(a,uint32(ad)))
if fv!=fw{bF=aH
ae=ad
goto x
}
c5=2
bF=aH+c5
ae=ad+c5
x:if uint32(ae)<uint32(a8){goto bh
}
c6=ae
bi:H=c6-y
y:if bE==H+aG{goto bj
}
bI=H
bk:if 4294967291<uint32(bI){l=Z
v=aF
n=aa
goto e
}
dj=3
dk=bI+4
if dk*dj<=base.I32_clz(aa)+Z*dj-30{l=Z
v=aF
n=aa
goto e
}
l=dk
v=h
n=1
e: *_i32(a,uint32(c)+8)=999999999
switch bB{case 0:goto bl
case 1:goto bm
default:}
switch r-4{case 0:goto bn
case 1:goto bo
default:}
fL=Fn14882(m,l0,h,b,c+8)
a=m.M
o=fL
b:if uint32(o)<4{goto z
}
dl= *_i32(a,uint32(c)+8)
dm=2
if base.I32_clz(dl)+o<<(uint(dm)%32)-31<=base.I32_clz(n)+l<<(uint(dm)%32)-27{goto z
}
bO=o
bP=dl
aM=h
bp:if uint32(aM)<uint32(w){G=aM
Z=bO
aF=aM
aa=bP
goto a8
}
A=bO
s=aM
B=bP
d:if uint32(B)<4{goto bq
}
if uint32(s)<=uint32(g){bf=A
bg=s
goto j
}
dO=s-(B+i)
bd=dO+3
f6=base.B2i32(uint32(bd)<uint32(d))
if uint32(bd)<uint32(d){goto br
}
bQ=i
bs:if uint32(bd)<uint32(d){goto bt
}
bR=f
bu:if uint32(bQ+bd)<=uint32(bR){bf=A
bg=s
goto j
}
aN=s-1
be=dO+bQ+2
bS=A
bv:f7=int32(*_u8(a,uint32(aN)))
f8=int32(*_u8(a,uint32(be)))
if f7!=f8{goto bw
}
dP=1
dQ=aN-dP
dR=bS+dP
if uint32(g)<uint32(aN){goto bx
}
by:bf=dR
bg=dQ+1
j:bT=bf
C=bg
bU=B-3
bV=aB
bz:L=C-g
N= *_i32(a,uint32(l1)+12)
if uint32(C)<=uint32(aA){goto bA
}
if uint32(g)<=uint32(aA){goto bB
}
as=g
bW=N
bC:if uint32(C)<=uint32(as){goto k
}
d2=(C-as)&7
if d2==0{goto bD
}
bX=bW
bY=as
d3=d2
bE:f9=int32(*_u8(a,uint32(bY)))
*_u8(a,uint32(bX))=uint8(f9)
bZ=1
d4=bX+bZ
d5=bY+bZ
d6=d3-bZ
if d6!=0{bX=d4
bY=d5
d3=d6
goto bE
}
d7=d4
d8=d5
bF:if 4294967288<uint32(as-C){goto k
}
t=d7
u=d8
bG:ga=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(ga)
d9=1
gb=int32(*_u8(a,uint32(u+d9)))
*_u8(a,uint32(t+d9))=uint8(gb)
ea=2
gc=int32(*_u8(a,uint32(u+ea)))
*_u8(a,uint32(t+ea))=uint8(gc)
eb=3
gd=int32(*_u8(a,uint32(u+eb)))
*_u8(a,uint32(t+eb))=uint8(gd)
ec=4
ge=int32(*_u8(a,uint32(u+ec)))
*_u8(a,uint32(t+ec))=uint8(ge)
ed=5
gf=int32(*_u8(a,uint32(u+ed)))
*_u8(a,uint32(t+ed))=uint8(gf)
ee=6
gg=int32(*_u8(a,uint32(u+ee)))
*_u8(a,uint32(t+ee))=uint8(gg)
ef=7
gh=int32(*_u8(a,uint32(u+ef)))
*_u8(a,uint32(t+ef))=uint8(gh)
eg=8
eh=u+eg
if eh!=C{t=t+eg
u=eh
goto bG
}
k:gi= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=gi+L
b0= *_i32(a,uint32(l1)+4)
if uint32(L)<65536{O=b0
goto i
}
*_i32(a,uint32(l1)+36)=1
gj= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(b0-gj)>>3
O=b0
goto i
a4:bC=e
goto a5
a6:bD=fr
goto a7
a9:a7=Q+(ab-a2)
goto ba
bb:bE=R
goto bc
bH:H=int32(uint32(base.I32_ctz(cY^cZ))>>3)
goto y
bd:a8=cW
goto be
bf:cY= *_i32(a,uint32(aG))
cZ= *_i32(a,uint32(y))
if cY!=cZ{goto bH
}
ac=0
bI:c0=ac+(G+9)
if uint32(cX)<=uint32(c0){goto bJ
}
c1=ac+4
c2= *_i32(a,uint32(ac+(a7+8)))
c3= *_i32(a,uint32(c0))
if c2==c3{ac=c1
goto bI
}
H=int32(uint32(base.I32_ctz(c3^c2))>>3)+c1
goto y
bJ:c4=4
aH=aG+ac+c4
ad=y+ac+c4
goto bg
bh:fx=int32(*_u8(a,uint32(bF)))
fy=int32(*_u8(a,uint32(ae)))
c6=ae+base.B2i32(fx==fy)
goto bi
bj:a9=y+H
c7=b-3
if uint32(c7)<=uint32(a9){goto bK
}
c8= *_i32(a,uint32(f))
c9= *_i32(a,uint32(a9))
if c8!=c9{goto bL
}
da=4
db=y+H
af=0
bM:dc=db+da+af
if uint32(c7)<=uint32(dc){goto bN
}
dd=af+4
de= *_i32(a,uint32(af+(f+da)))
df= *_i32(a,uint32(dc))
if de==df{af=dd
goto bM
}
bH=int32(uint32(base.I32_ctz(de^df))>>3)+dd
A:bI=bH+H
goto bk
bL:bH=int32(uint32(base.I32_ctz(c8^c9))>>3)
goto A
l:if uint32(ah)<uint32(b){goto bO
}
di=ah
bP:bH=di-a9
goto A
B:if uint32(b-1)<=uint32(ag){bG=aI
ah=ag
goto l
}
fz=int32(*_u16(a,uint32(aI)))
fA=int32(*_u16(a,uint32(ag)))
if fz!=fA{bG=aI
ah=ag
goto l
}
dh=2
bG=aI+dh
ah=ag+dh
goto l
bK:aI=f
ag=a9
goto B
bN:dg=4
aI=f+af+dg
ag=db+af+dg
goto B
bO:fB=int32(*_u8(a,uint32(bG)))
fC=int32(*_u8(a,uint32(ah)))
di=ah+base.B2i32(fB==fC)
goto bP
z:if uint32(w)<=uint32(h){A=l
s=v
B=n
goto d
}
k=G+2
ai=k-bw
if 4294967292<uint32(ai-d){J=l
ap=v
K=n
goto f
}
fM=base.B2i32(uint32(ai)<uint32(d))
if uint32(ai)<uint32(d){goto bQ
}
ba=ai+i
bR:fN= *_i32(a,uint32(ba))
fO= *_i32(a,uint32(k))
if fN!=fO{J=l
ap=v
K=n
goto f
}
z=G+6
aJ=ba+4
if uint32(ai)<uint32(d){goto bS
}
bJ=b
bT:dn=z+(bJ-aJ)
if uint32(dn)<uint32(b){goto bU
}
bb=b
bV:do=bb-3
if uint32(z)<uint32(do){goto bW
}
aK=aJ
ak=z
bX:if uint32(bb-1)<=uint32(ak){bK=aK
al=ak
goto C
}
fP=int32(*_u16(a,uint32(aK)))
fQ=int32(*_u16(a,uint32(ak)))
if fP!=fQ{bK=aK
al=ak
goto C
}
dw=2
bK=aK+dw
al=ak+dw
C:if uint32(al)<uint32(bb){goto bY
}
dx=al
bZ:I=dx-z
D:if bJ==I+aJ{goto b0
}
bN=I
b1:if 4294967291<uint32(bN){J=l
ap=v
K=n
goto f
}
dK=2
dL=bN+4
if dL<<(uint(dK)%32)<=base.I32_clz(n)+l<<(uint(dK)%32)-30{J=l
ap=v
K=n
goto f
}
J=dL
ap=k
K=1
f: *_i32(a,uint32(c)+4)=999999999
switch bB{case 0:goto b2
case 1:goto b3
default:}
switch r-4{case 0:goto b4
case 1:goto b5
default:}
f5=Fn14882(m,l0,k,b,c+4)
a=m.M
p=f5
c:if uint32(p)<4{A=J
s=ap
B=K
goto d
}
dM= *_i32(a,uint32(c)+4)
dN=2
if base.I32_clz(dM)+p<<(uint(dN)%32)-31<=base.I32_clz(K)+J<<(uint(dN)%32)-24{A=J
s=ap
B=K
goto d
}
bO=p
bP=dM
aM=k
goto bp
bm:switch r-4{case 0:goto b6
case 1:goto b7
default:}
fI=Fn14879(m,l0,h,b,c+8)
a=m.M
o=fI
goto b
bl:switch r-4{case 0:goto b8
case 1:goto b9
default:}
fF=Fn14876(m,l0,h,b,c+8)
a=m.M
o=fF
goto b
b9:fE=Fn14875(m,l0,h,b,c+8)
a=m.M
o=fE
goto b
b8:fD=Fn14874(m,l0,h,b,c+8)
a=m.M
o=fD
goto b
b7:fH=Fn14878(m,l0,h,b,c+8)
a=m.M
o=fH
goto b
b6:fG=Fn14877(m,l0,h,b,c+8)
a=m.M
o=fG
goto b
bo:fK=Fn14881(m,l0,h,b,c+8)
a=m.M
o=fK
goto b
bn:fJ=Fn14880(m,l0,h,b,c+8)
a=m.M
o=fJ
goto b
bQ:ba=Q+(ai-a2)
goto bR
bS:bJ=R
goto bT
ca:I=int32(uint32(base.I32_ctz(dp^dq))>>3)
goto D
bU:bb=dn
goto bV
bW:dp= *_i32(a,uint32(aJ))
dq= *_i32(a,uint32(z))
if dp!=dq{goto ca
}
aj=0
cb:dr=aj+(G+10)
if uint32(do)<=uint32(dr){goto cc
}
ds=aj+4
dt= *_i32(a,uint32(aj+(ba+8)))
du= *_i32(a,uint32(dr))
if dt==du{aj=ds
goto cb
}
I=int32(uint32(base.I32_ctz(du^dt))>>3)+ds
goto D
cc:dv=4
aK=aJ+aj+dv
ak=z+aj+dv
goto bX
bY:fR=int32(*_u8(a,uint32(bK)))
fS=int32(*_u8(a,uint32(al)))
dx=al+base.B2i32(fR==fS)
goto bZ
b0:bc=z+I
dy=b-3
if uint32(dy)<=uint32(bc){goto cd
}
dz= *_i32(a,uint32(f))
dA= *_i32(a,uint32(bc))
if dz!=dA{goto ce
}
dB=4
dC=z+I
am=0
cf:dD=dC+dB+am
if uint32(dy)<=uint32(dD){goto cg
}
dE=am+4
dF= *_i32(a,uint32(am+(f+dB)))
dG= *_i32(a,uint32(dD))
if dF==dG{am=dE
goto cf
}
bM=int32(uint32(base.I32_ctz(dF^dG))>>3)+dE
E:bN=bM+I
goto b1
ce:bM=int32(uint32(base.I32_ctz(dz^dA))>>3)
goto E
m:if uint32(ao)<uint32(b){goto ch
}
dJ=ao
ci:bM=dJ-bc
goto E
F:if uint32(b-1)<=uint32(an){bL=aL
ao=an
goto m
}
fT=int32(*_u16(a,uint32(aL)))
fU=int32(*_u16(a,uint32(an)))
if fT!=fU{bL=aL
ao=an
goto m
}
dI=2
bL=aL+dI
ao=an+dI
goto m
cd:aL=f
an=bc
goto F
cg:dH=4
aL=f+am+dH
an=dC+am+dH
goto F
ch:fV=int32(*_u8(a,uint32(bL)))
fW=int32(*_u8(a,uint32(ao)))
dJ=ao+base.B2i32(fV==fW)
goto ci
b3:switch r-4{case 0:goto cj
case 1:goto ck
default:}
f2=Fn14879(m,l0,k,b,c+4)
a=m.M
p=f2
goto c
b2:switch r-4{case 0:goto cl
case 1:goto cm
default:}
fZ=Fn14876(m,l0,k,b,c+4)
a=m.M
p=fZ
goto c
cm:fY=Fn14875(m,l0,k,b,c+4)
a=m.M
p=fY
goto c
cl:fX=Fn14874(m,l0,k,b,c+4)
a=m.M
p=fX
goto c
ck:f1=Fn14878(m,l0,k,b,c+4)
a=m.M
p=f1
goto c
cj:f0=Fn14877(m,l0,k,b,c+4)
a=m.M
p=f0
goto c
b5:f4=Fn14881(m,l0,k,b,c+4)
a=m.M
p=f4
goto c
b4:f3=Fn14880(m,l0,k,b,c+4)
a=m.M
p=f3
goto c
bq:bT=A
C=s
bU=aB
bV=bv
goto bz
br:bQ=cv
goto bs
bt:bR=ck
goto bu
bw:bf=bS
bg=aN+1
goto j
bx:if uint32(bR)<uint32(be){aN=dQ
be=be-1
bS=dR
goto bv
}
goto by
G:gk= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=gk+L
gl= *_i32(a,uint32(l1)+4)
O=gl
goto i
bA:gG= *_i64(a,uint32(g))
gH= *_i64(a,uint32(g)+8)
*_i64(a,uint32(N)+8)=gH
*_i64(a,uint32(N))=gG
if uint32(L)<17{goto G
}
gI= *_i64(a,uint32(g)+16)
bh= *_i32(a,uint32(l1)+12)
gJ= *_i64(a,uint32(g)+24)
*_i64(a,uint32(bh)+24)=gJ
*_i64(a,uint32(bh)+16)=gI
if uint32(L)<33{goto G
}
aO=g+48
aq=bh+32
cn:dS=16
dT=aO-dS
gK= *_i64(a,uint32(dT))
gL= *_i64(a,uint32(dT)+8)
*_i64(a,uint32(aq)+8)=gL
*_i64(a,uint32(aq))=gK
gM= *_i64(a,uint32(aO))
gN= *_i64(a,uint32(aO)+8)
*_i64(a,uint32(aq+24))=gN
*_i64(a,uint32(aq+dS))=gM
dU=32
dV=aq+dU
if uint32(dV)<uint32(bh+L){aO=aO+dU
aq=dV
goto cn
}
goto k
bB:gO= *_i64(a,uint32(g))
gP= *_i64(a,uint32(g)+8)
*_i64(a,uint32(N)+8)=gP
*_i64(a,uint32(N))=gO
dW=aA-g
dX=N+dW
if 17<=uint32(dW){goto co
}
cp:as=aA
bW=dX
goto bC
co:aP=g+32
ar=N+16
cq:dY=16
dZ=aP-dY
gQ= *_i64(a,uint32(dZ))
gR= *_i64(a,uint32(dZ)+8)
*_i64(a,uint32(ar)+8)=gR
*_i64(a,uint32(ar))=gQ
gS= *_i64(a,uint32(aP))
gT= *_i64(a,uint32(aP)+8)
*_i64(a,uint32(ar+24))=gT
*_i64(a,uint32(ar+dY))=gS
d0=32
d1=ar+d0
if uint32(d1)<uint32(dX){aP=aP+d0
ar=d1
goto cq
}
goto cp
bD:d7=bW
d8=as
goto bF
aE: *_i32(a,uint32(l1)+36)=2
gm= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(O-gm)>>3
goto aF
aG:bj= *_i32(a,uint32(l0)+28)
el=8
em=bj+i
en=cn-em
if uint32(el)<=uint32(en){goto cr
}
eo=en
cs:if uint32(em)<=uint32(w){goto ct
}
b1=0
cu:if uint32(bj)<uint32(bj+b1){goto cv
}
cw: *_i32(a,uint32(l0)+220)=0
goto aH
cr:eo=el
goto cs
ct:b1=eo
goto cu
cv:ep= *_i32(a,uint32(l0)+36)
e2=base.I64_extend_i32_u(56-ep)
cf= *_i64(a,uint32(l0)+80)
bk=bj
eq=b1
cx:b2=bk+i
switch bq-5{case 0:goto cy
case 1:goto cz
default:}
gp= *_i32(a,uint32(b2))
b3=int32(uint32(gp*-1640531535^base.I32_wrap_i64(cf))>>(uint(24-ep)%32))
H: *_i32(a,uint32(l0+44+bk&7<<2))=b3
er=1
es=eq-er
if es!=0{bk=bk+er
eq=es
goto cx
}
goto cw
cz:gV= *_i64(a,uint32(b2))
b3=base.I32_wrap_i64(int64(uint64(gV*-3523014627193847808^cf)>>(uint(e2)%64)))
goto H
cy:gU= *_i64(a,uint32(b2))
b3=base.I32_wrap_i64(int64(uint64(gU*-3523014627271114752^cf)>>(uint(e2)%64)))
goto H
aI:aV=bi
aW=bi
aX=bU
aY=bV
goto g
cA:aV=q
aW=q
aX=bl
aY=aQ
goto g
u:goto cA
aK:eu=cv
goto aL
aM:b9=R
goto aN
cB:P=int32(uint32(base.I32_ctz(ey^ez))>>3)
goto w
aO:bm=ew
goto aP
aQ:ey= *_i32(a,uint32(aS))
ez= *_i32(a,uint32(D))
if ey!=ez{goto cB
}
e0=8
at=0
cC:eA=at+(q+e0)
if uint32(ex)<=uint32(eA){goto cD
}
eB=at+4
eC= *_i32(a,uint32(at+(b8+e0)))
eD= *_i32(a,uint32(eA))
if eC==eD{at=eB
goto cC
}
P=int32(uint32(base.I32_ctz(eD^eC))>>3)+eB
goto w
cD:eE=4
aT=aS+at+eE
au=D+at+eE
goto aR
aS:gv=int32(*_u8(a,uint32(ca)))
gw=int32(*_u8(a,uint32(av)))
eG=av+base.B2i32(gv==gw)
goto aT
aU:bn=D+P
eH=b-3
if uint32(eH)<=uint32(bn){goto cE
}
eI= *_i32(a,uint32(f))
eJ= *_i32(a,uint32(bn))
if eI!=eJ{goto cF
}
eK=4
eL=D+P
aw=0
cG:eM=eL+eK+aw
if uint32(eH)<=uint32(eM){goto cH
}
eN=aw+4
eO= *_i32(a,uint32(aw+(f+eK)))
eP= *_i32(a,uint32(eM))
if eO==eP{aw=eN
goto cG
}
cc=int32(uint32(base.I32_ctz(eO^eP))>>3)+eN
I:cd=cc+P
goto aV
cF:cc=int32(uint32(base.I32_ctz(eI^eJ))>>3)
goto I
n:if uint32(ay)<uint32(b){goto cI
}
eS=ay
cJ:cc=eS-bn
goto I
J:if uint32(b-1)<=uint32(ax){cb=aU
ay=ax
goto n
}
gx=int32(*_u16(a,uint32(aU)))
gy=int32(*_u16(a,uint32(ax)))
if gx!=gy{cb=aU
ay=ax
goto n
}
eR=2
cb=aU+eR
ay=ax+eR
goto n
cE:aU=f
ax=bn
goto J
cH:eQ=4
aU=f+aw+eQ
ax=eL+aw+eQ
goto J
cI:gz=int32(*_u8(a,uint32(cb)))
gA=int32(*_u8(a,uint32(ay)))
eS=ay+base.B2i32(gz==gA)
goto cJ
aW:gW= *_i64(a,uint32(q))
eT= *_i32(a,uint32(l1)+12)
gX= *_i64(a,uint32(q)+8)
*_i64(a,uint32(eT)+8)=gX
*_i64(a,uint32(eT))=gW
gB= *_i32(a,uint32(l1)+4)
az=gB
goto aX
aY: *_i32(a,uint32(l1)+36)=2
gD= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(az-gD)>>3
goto aZ
}
func Fn14904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e3,c,cg,ch,ci,bp,cj,aZ,bq,i,d,f,br,Q,e4,ck int32
var R,cl,a0,cm,b,cn,co,cp,cq,w,bs,cr,a1,cs,bt,e5 int32
var bu,ct,cu,r,aA,a2,cv,g,e,aB,bv,cw,cx,bw,S,e6 int32
var a3,e7,e8,x,aC,bx,cy,a4,cz,cA,cB,T,cC,cD,cE,cF int32
var cG,aD,U,e9,fa,cH,by,V,fb,fc,cI,E,a5,cJ,cK,cL int32
var cM,cN,W,cO,cP,cQ,cR,cS,aE,X,fd,fe,cT,bz,Y,ff int32
var fg,cU,bA,cV,F,bB,fh,fi,fj,fk,fl,fm,fn,fo,fp,j int32
var fq,a6,bC,fr,bD,G,Z,aF,aa,h,ab,fs,a7,ft,fu,y int32
var aG,bE,cW,a8,cX,cY,cZ,ac,c0,c1,c2,c3,c4,aH,ad,fv int32
var fw,c5,bF,ae,fx,fy,c6,H,a9,c7,c8,c9,da,db,af,dc int32
var dd,de,df,dg,aI,ag,fz,fA,dh,bG,ah,fB,fC,di,bH,bI int32
var dj,dk,l,v,n,fD,fE,fF,fG,fH,fI,fJ,fK,fL,o,dl int32
var dm,k,ai,fM,ba,fN,fO,z,aJ,bJ,dn,bb,do,dp,dq,aj int32
var dr,ds,dt,du,dv,aK,ak,fP,fQ,dw,bK,al,fR,fS,dx,I int32
var bc,dy,dz,dA,dB,dC,am,dD,dE,dF,dG,dH,aL,an,fT,fU int32
var dI,bL,ao,fV,fW,dJ,bM,bN,dK,dL,J,ap,K,fX,fY,fZ int32
var f0,f1,f2,f3,f4,f5,p,dM,dN,bO,bP,aM,A,s,B,dO int32
var bd,f6,bQ,bR,aN,be,bS,f7,f8,dP,dQ,dR,bf,bg,bT,C int32
var bU,bV,L,N,bh,aO,aq,dS,dT,dU,dV,dW,dX,aP,ar,dY int32
var dZ,d0,d1,as,bW,d2,bX,bY,d3,f9,bZ,d4,d5,d6,d7,d8 int32
var t,u,ga,d9,gb,ea,gc,eb,gd,ec,ge,ed,gf,ee,gg,ef int32
var gh,eg,eh,gi,b0,gj,gk,gl,ei,O,ej,gm,ek,bi,gn,bj int32
var el,em,en,eo,b1,ep,bk,eq,b2,gp,b3,er,es,q,b4,et int32
var b5,aQ,b6,bl,b7,aR,gq,eu,b8,gr,gs,ev,D,aS,b9,ew int32
var bm,ex,ey,ez,at,eA,eB,eC,eD,eE,aT,au,gt,gu,eF,ca int32
var av,gv,gw,eG,P,bn,eH,eI,eJ,eK,eL,aw,eM,eN,eO,eP int32
var eQ,aU,ax,gx,gy,eR,cb,ay,gz,gA,eS,cc,cd,eT,gB,az int32
var eU,gC,eV,gD,eW,bo,aV,aW,aX,aY,eX,eY,eZ,e0 int32
var e1,ce,gE,gF,gG,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR int64
var gS,gT,e2,cf,gU,gV,gW,gX int64
_,_,_,_,_,_=e6,fq,fs,fM,f6,gq
e3=m.G0
c=e3-16
m.G0=c
cg= *_i32(a,uint32(l2)+4)
ch= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
ci= *_i32(a,uint32(l0)+196)
bp=4
cj= *_i32(a,uint32(l0)+200)
if uint32(cj)<=uint32(bp){goto K
}
aZ=cj
L:if 6<=uint32(aZ){goto M
}
bq=aZ
N:i= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
f=i+d
br= *_i32(a,uint32(l0)+180)
Q= *_i32(a,uint32(br)+4)
e4= *_i32(a,uint32(br)+12)
ck=Q+e4
R= *_i32(a,uint32(br))
cl=base.B2i32(l3-f==ck-R)
a0= *_i32(a,uint32(l0)+28)
cm=8
b=l3+l4
cn=b-15
co=a0+i
cp=cn-co
if uint32(cm)<=uint32(cp){goto O
}
cq=cp
P:w=b-16
if uint32(co)<=uint32(w){goto Q
}
bs=0
R:if uint32(a0)<uint32(a0+bs){goto S
}
T:if cl<l4-16{goto U
}
eX=l3
eY=ch
eZ=cg
V: *_i32(a,uint32(l2)+4)=eZ
*_i32(a,uint32(l2))=eY
m.G0=c+16
return b-eX
K:aZ=bp
goto L
M:bq=6
goto N
O:cq=cm
goto P
Q:bs=cq
goto R
S:cr= *_i32(a,uint32(l0)+36)
e1=base.I64_extend_i32_u(56-cr)
ce= *_i64(a,uint32(l0)+80)
a1=a0
cs=bs
W:bt=a1+i
switch bq-5{case 0:goto X
case 1:goto Y
default:}
e5= *_i32(a,uint32(bt))
bu=int32(uint32(e5*-1640531535^base.I32_wrap_i64(ce))>>(uint(24-cr)%32))
o: *_i32(a,uint32(l0+44+a1&7<<2))=bu
ct=1
cu=cs-ct
if cu!=0{a1=a1+ct
cs=cu
goto W
}
goto T
Y:gF= *_i64(a,uint32(bt))
bu=base.I32_wrap_i64(int64(uint64(gF*-3523014627193847808^ce)>>(uint(e1)%64)))
goto o
X:gE= *_i64(a,uint32(bt))
bu=base.I32_wrap_i64(int64(uint64(gE*-3523014627271114752^ce)>>(uint(e1)%64)))
goto o
U:if uint32(bp)<uint32(ci){goto Z
}
r=4
aa:aA=b-32
a2=Q-R+d
cv=Q-a2
g=l3
e=l3+cl
aB=ch
bv=cg
ab:cw=1
cx=e+cw
bw=aB+i
S=e-bw+cw
if 4294967292<uint32(S-d){F=0
goto p
}
e6=base.B2i32(uint32(S)<uint32(d))
if uint32(S)<uint32(d){goto ac
}
a3=S+i
ad:e7= *_i32(a,uint32(a3))
e8= *_i32(a,uint32(cx))
if e7!=e8{F=0
goto p
}
x=e+5
aC=a3+4
if uint32(S)<uint32(d){goto ae
}
bx=b
af:cy=x+(bx-aC)
if uint32(cy)<uint32(b){goto ag
}
a4=b
ah:cz=a4-3
if uint32(x)<uint32(cz){goto ai
}
aD=aC
U=x
aj:if uint32(a4-1)<=uint32(U){by=aD
V=U
goto q
}
e9=int32(*_u16(a,uint32(aD)))
fa=int32(*_u16(a,uint32(U)))
if e9!=fa{by=aD
V=U
goto q
}
cH=2
by=aD+cH
V=U+cH
q:if uint32(V)<uint32(a4){goto ak
}
cI=V
al:E=cI-x
r:if bx==E+aC{goto am
}
cV=E
an:F=cV+4
p: *_i32(a,uint32(c)+12)=999999999
bB=aZ-4
switch bB{case 0:goto ao
case 1:goto ap
default:}
switch r-4{case 0:goto aq
case 1:goto ar
default:}
fp=Fn14892(m,l0,e,b,c+12)
a=m.M
j=fp
a:fq=base.B2i32(uint32(F)<uint32(j))
if uint32(F)<uint32(j){goto as
}
a6=F
at:if 4<=uint32(a6){goto au
}
ei=e-g
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(ei))
aV=g
aW=e+int32(uint32(ei)>>8)+1
aX=aB
aY=bv
g:if uint32(aW)<uint32(w){g=aV
e=aW
aB=aX
bv=aY
goto ab
}
eX=aV
eY=aX
eZ=aY
goto V
Z:r=ci
goto aa
ac:a3=Q+(S-a2)
goto ad
ae:bx=R
goto af
av:E=int32(uint32(base.I32_ctz(cA^cB))>>3)
goto r
ag:a4=cy
goto ah
ai:cA= *_i32(a,uint32(aC))
cB= *_i32(a,uint32(x))
if cA!=cB{goto av
}
T=0
aw:cC=T+(e+9)
if uint32(cz)<=uint32(cC){goto ax
}
cD=T+4
cE= *_i32(a,uint32(T+(a3+8)))
cF= *_i32(a,uint32(cC))
if cE==cF{T=cD
goto aw
}
E=int32(uint32(base.I32_ctz(cF^cE))>>3)+cD
goto r
ax:cG=4
aD=aC+T+cG
U=x+T+cG
goto aj
ak:fb=int32(*_u8(a,uint32(by)))
fc=int32(*_u8(a,uint32(V)))
cI=V+base.B2i32(fb==fc)
goto al
am:a5=x+E
cJ=b-3
if uint32(cJ)<=uint32(a5){goto ay
}
cK= *_i32(a,uint32(f))
cL= *_i32(a,uint32(a5))
if cK!=cL{goto az
}
cM=4
cN=x+E
W=0
aA:cO=cN+cM+W
if uint32(cJ)<=uint32(cO){goto aB
}
cP=W+4
cQ= *_i32(a,uint32(W+(f+cM)))
cR= *_i32(a,uint32(cO))
if cQ==cR{W=cP
goto aA
}
bA=int32(uint32(base.I32_ctz(cQ^cR))>>3)+cP
s:cV=bA+E
goto an
az:bA=int32(uint32(base.I32_ctz(cK^cL))>>3)
goto s
h:if uint32(Y)<uint32(b){goto aC
}
cU=Y
aD:bA=cU-a5
goto s
t:if uint32(b-1)<=uint32(X){bz=aE
Y=X
goto h
}
fd=int32(*_u16(a,uint32(aE)))
fe=int32(*_u16(a,uint32(X)))
if fd!=fe{bz=aE
Y=X
goto h
}
cT=2
bz=aE+cT
Y=X+cT
goto h
ay:aE=f
X=a5
goto t
aB:cS=4
aE=f+W+cS
X=cN+W+cS
goto t
aC:ff=int32(*_u8(a,uint32(bz)))
fg=int32(*_u8(a,uint32(Y)))
cU=Y+base.B2i32(ff==fg)
goto aD
i: *_i32(a,uint32(O))=B
*_u16(a,uint32(O)+4)=uint16(L)
ej=bT-3
if 65536<=uint32(ej){goto aE
}
aF: *_u16(a,uint32(O)+6)=uint16(ej)
ek=O+8
*_i32(a,uint32(l1)+4)=ek
bi=bT+C
gn= *_i32(a,uint32(l0)+220)
if gn!=0{goto aG
}
aH:if uint32(w)<uint32(bi){goto aI
}
b4=bi
b5=ek
b6=bV
b7=bU
q=b4
et=b5
aQ=b6
bl=b7
aJ:aR=q-(aQ+i)
if 4294967292<uint32(aR-d){goto u
}
gq=base.B2i32(uint32(aR)<uint32(d))
if uint32(aR)<uint32(d){goto aK
}
eu=i
aL:b8=eu+aR
gr= *_i32(a,uint32(b8))
gs= *_i32(a,uint32(q))
if gr!=gs{goto u
}
ev=4
D=q+ev
aS=b8+ev
if uint32(aR)<uint32(d){goto aM
}
b9=b
aN:ew=D+(b9-aS)
if uint32(ew)<uint32(b){goto aO
}
bm=b
aP:ex=bm-3
if uint32(D)<uint32(ex){goto aQ
}
aT=aS
au=D
aR:if uint32(bm-1)<=uint32(au){ca=aT
av=au
goto v
}
gt=int32(*_u16(a,uint32(aT)))
gu=int32(*_u16(a,uint32(au)))
if gt!=gu{ca=aT
av=au
goto v
}
eF=2
ca=aT+eF
av=au+eF
v:if uint32(av)<uint32(bm){goto aS
}
eG=av
aT:P=eG-D
w:if b9==P+aS{goto aU
}
cd=P
aV:if uint32(q)<=uint32(aA){goto aW
}
az=et
aX:eU=1
*_i32(a,uint32(az))=eU
gC=0
*_u16(a,uint32(az)+4)=uint16(gC)
eV=cd+eU
if 65536<=uint32(eV){goto aY
}
aZ: *_u16(a,uint32(az)+6)=uint16(eV)
eW=az+8
*_i32(a,uint32(l1)+4)=eW
bo=q+cd+4
if uint32(bo)<=uint32(w){b4=bo
b5=eW
b6=bl
b7=aQ
q=b4
et=b5
aQ=b6
bl=b7
goto aJ
}
aV=bo
aW=bo
aX=aQ
aY=bl
goto g
ap:switch r-4{case 0:goto a0
case 1:goto a1
default:}
fm=Fn14889(m,l0,e,b,c+12)
a=m.M
j=fm
goto a
ao:switch r-4{case 0:goto a2
case 1:goto a3
default:}
fj=Fn14886(m,l0,e,b,c+12)
a=m.M
j=fj
goto a
a3:fi=Fn14885(m,l0,e,b,c+12)
a=m.M
j=fi
goto a
a2:fh=Fn14884(m,l0,e,b,c+12)
a=m.M
j=fh
goto a
a1:fl=Fn14888(m,l0,e,b,c+12)
a=m.M
j=fl
goto a
a0:fk=Fn14887(m,l0,e,b,c+12)
a=m.M
j=fk
goto a
ar:fo=Fn14891(m,l0,e,b,c+12)
a=m.M
j=fo
goto a
aq:fn=Fn14890(m,l0,e,b,c+12)
a=m.M
j=fn
goto a
as:a6=j
goto at
au:if uint32(F)<uint32(j){goto a4
}
bC=cx
a5:fr= *_i32(a,uint32(c)+12)
if uint32(F)<uint32(j){goto a6
}
bD=1
a7:if uint32(w)<=uint32(e){A=a6
s=bC
B=bD
goto d
}
G=e
Z=a6
aF=bC
aa=bD
a8:h=G+1
ab=h-bw
if 4294967292<uint32(ab-d){l=Z
v=aF
n=aa
goto e
}
fs=base.B2i32(uint32(ab)<uint32(d))
if uint32(ab)<uint32(d){goto a9
}
a7=ab+i
ba:ft= *_i32(a,uint32(a7))
fu= *_i32(a,uint32(h))
if ft!=fu{l=Z
v=aF
n=aa
goto e
}
y=G+5
aG=a7+4
if uint32(ab)<uint32(d){goto bb
}
bE=b
bc:cW=y+(bE-aG)
if uint32(cW)<uint32(b){goto bd
}
a8=b
be:cX=a8-3
if uint32(y)<uint32(cX){goto bf
}
aH=aG
ad=y
bg:if uint32(a8-1)<=uint32(ad){bF=aH
ae=ad
goto x
}
fv=int32(*_u16(a,uint32(aH)))
fw=int32(*_u16(a,uint32(ad)))
if fv!=fw{bF=aH
ae=ad
goto x
}
c5=2
bF=aH+c5
ae=ad+c5
x:if uint32(ae)<uint32(a8){goto bh
}
c6=ae
bi:H=c6-y
y:if bE==H+aG{goto bj
}
bI=H
bk:if 4294967291<uint32(bI){l=Z
v=aF
n=aa
goto e
}
dj=3
dk=bI+4
if dk*dj<=base.I32_clz(aa)+Z*dj-30{l=Z
v=aF
n=aa
goto e
}
l=dk
v=h
n=1
e: *_i32(a,uint32(c)+8)=999999999
switch bB{case 0:goto bl
case 1:goto bm
default:}
switch r-4{case 0:goto bn
case 1:goto bo
default:}
fL=Fn14892(m,l0,h,b,c+8)
a=m.M
o=fL
b:if uint32(o)<4{goto z
}
dl= *_i32(a,uint32(c)+8)
dm=2
if base.I32_clz(dl)+o<<(uint(dm)%32)-31<=base.I32_clz(n)+l<<(uint(dm)%32)-27{goto z
}
bO=o
bP=dl
aM=h
bp:if uint32(aM)<uint32(w){G=aM
Z=bO
aF=aM
aa=bP
goto a8
}
A=bO
s=aM
B=bP
d:if uint32(B)<4{goto bq
}
if uint32(s)<=uint32(g){bf=A
bg=s
goto j
}
dO=s-(B+i)
bd=dO+3
f6=base.B2i32(uint32(bd)<uint32(d))
if uint32(bd)<uint32(d){goto br
}
bQ=i
bs:if uint32(bd)<uint32(d){goto bt
}
bR=f
bu:if uint32(bQ+bd)<=uint32(bR){bf=A
bg=s
goto j
}
aN=s-1
be=dO+bQ+2
bS=A
bv:f7=int32(*_u8(a,uint32(aN)))
f8=int32(*_u8(a,uint32(be)))
if f7!=f8{goto bw
}
dP=1
dQ=aN-dP
dR=bS+dP
if uint32(g)<uint32(aN){goto bx
}
by:bf=dR
bg=dQ+1
j:bT=bf
C=bg
bU=B-3
bV=aB
bz:L=C-g
N= *_i32(a,uint32(l1)+12)
if uint32(C)<=uint32(aA){goto bA
}
if uint32(g)<=uint32(aA){goto bB
}
as=g
bW=N
bC:if uint32(C)<=uint32(as){goto k
}
d2=(C-as)&7
if d2==0{goto bD
}
bX=bW
bY=as
d3=d2
bE:f9=int32(*_u8(a,uint32(bY)))
*_u8(a,uint32(bX))=uint8(f9)
bZ=1
d4=bX+bZ
d5=bY+bZ
d6=d3-bZ
if d6!=0{bX=d4
bY=d5
d3=d6
goto bE
}
d7=d4
d8=d5
bF:if 4294967288<uint32(as-C){goto k
}
t=d7
u=d8
bG:ga=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(ga)
d9=1
gb=int32(*_u8(a,uint32(u+d9)))
*_u8(a,uint32(t+d9))=uint8(gb)
ea=2
gc=int32(*_u8(a,uint32(u+ea)))
*_u8(a,uint32(t+ea))=uint8(gc)
eb=3
gd=int32(*_u8(a,uint32(u+eb)))
*_u8(a,uint32(t+eb))=uint8(gd)
ec=4
ge=int32(*_u8(a,uint32(u+ec)))
*_u8(a,uint32(t+ec))=uint8(ge)
ed=5
gf=int32(*_u8(a,uint32(u+ed)))
*_u8(a,uint32(t+ed))=uint8(gf)
ee=6
gg=int32(*_u8(a,uint32(u+ee)))
*_u8(a,uint32(t+ee))=uint8(gg)
ef=7
gh=int32(*_u8(a,uint32(u+ef)))
*_u8(a,uint32(t+ef))=uint8(gh)
eg=8
eh=u+eg
if eh!=C{t=t+eg
u=eh
goto bG
}
k:gi= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=gi+L
b0= *_i32(a,uint32(l1)+4)
if uint32(L)<65536{O=b0
goto i
}
*_i32(a,uint32(l1)+36)=1
gj= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(b0-gj)>>3
O=b0
goto i
a4:bC=e
goto a5
a6:bD=fr
goto a7
a9:a7=Q+(ab-a2)
goto ba
bb:bE=R
goto bc
bH:H=int32(uint32(base.I32_ctz(cY^cZ))>>3)
goto y
bd:a8=cW
goto be
bf:cY= *_i32(a,uint32(aG))
cZ= *_i32(a,uint32(y))
if cY!=cZ{goto bH
}
ac=0
bI:c0=ac+(G+9)
if uint32(cX)<=uint32(c0){goto bJ
}
c1=ac+4
c2= *_i32(a,uint32(ac+(a7+8)))
c3= *_i32(a,uint32(c0))
if c2==c3{ac=c1
goto bI
}
H=int32(uint32(base.I32_ctz(c3^c2))>>3)+c1
goto y
bJ:c4=4
aH=aG+ac+c4
ad=y+ac+c4
goto bg
bh:fx=int32(*_u8(a,uint32(bF)))
fy=int32(*_u8(a,uint32(ae)))
c6=ae+base.B2i32(fx==fy)
goto bi
bj:a9=y+H
c7=b-3
if uint32(c7)<=uint32(a9){goto bK
}
c8= *_i32(a,uint32(f))
c9= *_i32(a,uint32(a9))
if c8!=c9{goto bL
}
da=4
db=y+H
af=0
bM:dc=db+da+af
if uint32(c7)<=uint32(dc){goto bN
}
dd=af+4
de= *_i32(a,uint32(af+(f+da)))
df= *_i32(a,uint32(dc))
if de==df{af=dd
goto bM
}
bH=int32(uint32(base.I32_ctz(de^df))>>3)+dd
A:bI=bH+H
goto bk
bL:bH=int32(uint32(base.I32_ctz(c8^c9))>>3)
goto A
l:if uint32(ah)<uint32(b){goto bO
}
di=ah
bP:bH=di-a9
goto A
B:if uint32(b-1)<=uint32(ag){bG=aI
ah=ag
goto l
}
fz=int32(*_u16(a,uint32(aI)))
fA=int32(*_u16(a,uint32(ag)))
if fz!=fA{bG=aI
ah=ag
goto l
}
dh=2
bG=aI+dh
ah=ag+dh
goto l
bK:aI=f
ag=a9
goto B
bN:dg=4
aI=f+af+dg
ag=db+af+dg
goto B
bO:fB=int32(*_u8(a,uint32(bG)))
fC=int32(*_u8(a,uint32(ah)))
di=ah+base.B2i32(fB==fC)
goto bP
z:if uint32(w)<=uint32(h){A=l
s=v
B=n
goto d
}
k=G+2
ai=k-bw
if 4294967292<uint32(ai-d){J=l
ap=v
K=n
goto f
}
fM=base.B2i32(uint32(ai)<uint32(d))
if uint32(ai)<uint32(d){goto bQ
}
ba=ai+i
bR:fN= *_i32(a,uint32(ba))
fO= *_i32(a,uint32(k))
if fN!=fO{J=l
ap=v
K=n
goto f
}
z=G+6
aJ=ba+4
if uint32(ai)<uint32(d){goto bS
}
bJ=b
bT:dn=z+(bJ-aJ)
if uint32(dn)<uint32(b){goto bU
}
bb=b
bV:do=bb-3
if uint32(z)<uint32(do){goto bW
}
aK=aJ
ak=z
bX:if uint32(bb-1)<=uint32(ak){bK=aK
al=ak
goto C
}
fP=int32(*_u16(a,uint32(aK)))
fQ=int32(*_u16(a,uint32(ak)))
if fP!=fQ{bK=aK
al=ak
goto C
}
dw=2
bK=aK+dw
al=ak+dw
C:if uint32(al)<uint32(bb){goto bY
}
dx=al
bZ:I=dx-z
D:if bJ==I+aJ{goto b0
}
bN=I
b1:if 4294967291<uint32(bN){J=l
ap=v
K=n
goto f
}
dK=2
dL=bN+4
if dL<<(uint(dK)%32)<=base.I32_clz(n)+l<<(uint(dK)%32)-30{J=l
ap=v
K=n
goto f
}
J=dL
ap=k
K=1
f: *_i32(a,uint32(c)+4)=999999999
switch bB{case 0:goto b2
case 1:goto b3
default:}
switch r-4{case 0:goto b4
case 1:goto b5
default:}
f5=Fn14892(m,l0,k,b,c+4)
a=m.M
p=f5
c:if uint32(p)<4{A=J
s=ap
B=K
goto d
}
dM= *_i32(a,uint32(c)+4)
dN=2
if base.I32_clz(dM)+p<<(uint(dN)%32)-31<=base.I32_clz(K)+J<<(uint(dN)%32)-24{A=J
s=ap
B=K
goto d
}
bO=p
bP=dM
aM=k
goto bp
bm:switch r-4{case 0:goto b6
case 1:goto b7
default:}
fI=Fn14889(m,l0,h,b,c+8)
a=m.M
o=fI
goto b
bl:switch r-4{case 0:goto b8
case 1:goto b9
default:}
fF=Fn14886(m,l0,h,b,c+8)
a=m.M
o=fF
goto b
b9:fE=Fn14885(m,l0,h,b,c+8)
a=m.M
o=fE
goto b
b8:fD=Fn14884(m,l0,h,b,c+8)
a=m.M
o=fD
goto b
b7:fH=Fn14888(m,l0,h,b,c+8)
a=m.M
o=fH
goto b
b6:fG=Fn14887(m,l0,h,b,c+8)
a=m.M
o=fG
goto b
bo:fK=Fn14891(m,l0,h,b,c+8)
a=m.M
o=fK
goto b
bn:fJ=Fn14890(m,l0,h,b,c+8)
a=m.M
o=fJ
goto b
bQ:ba=Q+(ai-a2)
goto bR
bS:bJ=R
goto bT
ca:I=int32(uint32(base.I32_ctz(dp^dq))>>3)
goto D
bU:bb=dn
goto bV
bW:dp= *_i32(a,uint32(aJ))
dq= *_i32(a,uint32(z))
if dp!=dq{goto ca
}
aj=0
cb:dr=aj+(G+10)
if uint32(do)<=uint32(dr){goto cc
}
ds=aj+4
dt= *_i32(a,uint32(aj+(ba+8)))
du= *_i32(a,uint32(dr))
if dt==du{aj=ds
goto cb
}
I=int32(uint32(base.I32_ctz(du^dt))>>3)+ds
goto D
cc:dv=4
aK=aJ+aj+dv
ak=z+aj+dv
goto bX
bY:fR=int32(*_u8(a,uint32(bK)))
fS=int32(*_u8(a,uint32(al)))
dx=al+base.B2i32(fR==fS)
goto bZ
b0:bc=z+I
dy=b-3
if uint32(dy)<=uint32(bc){goto cd
}
dz= *_i32(a,uint32(f))
dA= *_i32(a,uint32(bc))
if dz!=dA{goto ce
}
dB=4
dC=z+I
am=0
cf:dD=dC+dB+am
if uint32(dy)<=uint32(dD){goto cg
}
dE=am+4
dF= *_i32(a,uint32(am+(f+dB)))
dG= *_i32(a,uint32(dD))
if dF==dG{am=dE
goto cf
}
bM=int32(uint32(base.I32_ctz(dF^dG))>>3)+dE
E:bN=bM+I
goto b1
ce:bM=int32(uint32(base.I32_ctz(dz^dA))>>3)
goto E
m:if uint32(ao)<uint32(b){goto ch
}
dJ=ao
ci:bM=dJ-bc
goto E
F:if uint32(b-1)<=uint32(an){bL=aL
ao=an
goto m
}
fT=int32(*_u16(a,uint32(aL)))
fU=int32(*_u16(a,uint32(an)))
if fT!=fU{bL=aL
ao=an
goto m
}
dI=2
bL=aL+dI
ao=an+dI
goto m
cd:aL=f
an=bc
goto F
cg:dH=4
aL=f+am+dH
an=dC+am+dH
goto F
ch:fV=int32(*_u8(a,uint32(bL)))
fW=int32(*_u8(a,uint32(ao)))
dJ=ao+base.B2i32(fV==fW)
goto ci
b3:switch r-4{case 0:goto cj
case 1:goto ck
default:}
f2=Fn14889(m,l0,k,b,c+4)
a=m.M
p=f2
goto c
b2:switch r-4{case 0:goto cl
case 1:goto cm
default:}
fZ=Fn14886(m,l0,k,b,c+4)
a=m.M
p=fZ
goto c
cm:fY=Fn14885(m,l0,k,b,c+4)
a=m.M
p=fY
goto c
cl:fX=Fn14884(m,l0,k,b,c+4)
a=m.M
p=fX
goto c
ck:f1=Fn14888(m,l0,k,b,c+4)
a=m.M
p=f1
goto c
cj:f0=Fn14887(m,l0,k,b,c+4)
a=m.M
p=f0
goto c
b5:f4=Fn14891(m,l0,k,b,c+4)
a=m.M
p=f4
goto c
b4:f3=Fn14890(m,l0,k,b,c+4)
a=m.M
p=f3
goto c
bq:bT=A
C=s
bU=aB
bV=bv
goto bz
br:bQ=cv
goto bs
bt:bR=ck
goto bu
bw:bf=bS
bg=aN+1
goto j
bx:if uint32(bR)<uint32(be){aN=dQ
be=be-1
bS=dR
goto bv
}
goto by
G:gk= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=gk+L
gl= *_i32(a,uint32(l1)+4)
O=gl
goto i
bA:gG= *_i64(a,uint32(g))
gH= *_i64(a,uint32(g)+8)
*_i64(a,uint32(N)+8)=gH
*_i64(a,uint32(N))=gG
if uint32(L)<17{goto G
}
gI= *_i64(a,uint32(g)+16)
bh= *_i32(a,uint32(l1)+12)
gJ= *_i64(a,uint32(g)+24)
*_i64(a,uint32(bh)+24)=gJ
*_i64(a,uint32(bh)+16)=gI
if uint32(L)<33{goto G
}
aO=g+48
aq=bh+32
cn:dS=16
dT=aO-dS
gK= *_i64(a,uint32(dT))
gL= *_i64(a,uint32(dT)+8)
*_i64(a,uint32(aq)+8)=gL
*_i64(a,uint32(aq))=gK
gM= *_i64(a,uint32(aO))
gN= *_i64(a,uint32(aO)+8)
*_i64(a,uint32(aq+24))=gN
*_i64(a,uint32(aq+dS))=gM
dU=32
dV=aq+dU
if uint32(dV)<uint32(bh+L){aO=aO+dU
aq=dV
goto cn
}
goto k
bB:gO= *_i64(a,uint32(g))
gP= *_i64(a,uint32(g)+8)
*_i64(a,uint32(N)+8)=gP
*_i64(a,uint32(N))=gO
dW=aA-g
dX=N+dW
if 17<=uint32(dW){goto co
}
cp:as=aA
bW=dX
goto bC
co:aP=g+32
ar=N+16
cq:dY=16
dZ=aP-dY
gQ= *_i64(a,uint32(dZ))
gR= *_i64(a,uint32(dZ)+8)
*_i64(a,uint32(ar)+8)=gR
*_i64(a,uint32(ar))=gQ
gS= *_i64(a,uint32(aP))
gT= *_i64(a,uint32(aP)+8)
*_i64(a,uint32(ar+24))=gT
*_i64(a,uint32(ar+dY))=gS
d0=32
d1=ar+d0
if uint32(d1)<uint32(dX){aP=aP+d0
ar=d1
goto cq
}
goto cp
bD:d7=bW
d8=as
goto bF
aE: *_i32(a,uint32(l1)+36)=2
gm= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(O-gm)>>3
goto aF
aG:bj= *_i32(a,uint32(l0)+28)
el=8
em=bj+i
en=cn-em
if uint32(el)<=uint32(en){goto cr
}
eo=en
cs:if uint32(em)<=uint32(w){goto ct
}
b1=0
cu:if uint32(bj)<uint32(bj+b1){goto cv
}
cw: *_i32(a,uint32(l0)+220)=0
goto aH
cr:eo=el
goto cs
ct:b1=eo
goto cu
cv:ep= *_i32(a,uint32(l0)+36)
e2=base.I64_extend_i32_u(56-ep)
cf= *_i64(a,uint32(l0)+80)
bk=bj
eq=b1
cx:b2=bk+i
switch bq-5{case 0:goto cy
case 1:goto cz
default:}
gp= *_i32(a,uint32(b2))
b3=int32(uint32(gp*-1640531535^base.I32_wrap_i64(cf))>>(uint(24-ep)%32))
H: *_i32(a,uint32(l0+44+bk&7<<2))=b3
er=1
es=eq-er
if es!=0{bk=bk+er
eq=es
goto cx
}
goto cw
cz:gV= *_i64(a,uint32(b2))
b3=base.I32_wrap_i64(int64(uint64(gV*-3523014627193847808^cf)>>(uint(e2)%64)))
goto H
cy:gU= *_i64(a,uint32(b2))
b3=base.I32_wrap_i64(int64(uint64(gU*-3523014627271114752^cf)>>(uint(e2)%64)))
goto H
aI:aV=bi
aW=bi
aX=bU
aY=bV
goto g
cA:aV=q
aW=q
aX=bl
aY=aQ
goto g
u:goto cA
aK:eu=cv
goto aL
aM:b9=R
goto aN
cB:P=int32(uint32(base.I32_ctz(ey^ez))>>3)
goto w
aO:bm=ew
goto aP
aQ:ey= *_i32(a,uint32(aS))
ez= *_i32(a,uint32(D))
if ey!=ez{goto cB
}
e0=8
at=0
cC:eA=at+(q+e0)
if uint32(ex)<=uint32(eA){goto cD
}
eB=at+4
eC= *_i32(a,uint32(at+(b8+e0)))
eD= *_i32(a,uint32(eA))
if eC==eD{at=eB
goto cC
}
P=int32(uint32(base.I32_ctz(eD^eC))>>3)+eB
goto w
cD:eE=4
aT=aS+at+eE
au=D+at+eE
goto aR
aS:gv=int32(*_u8(a,uint32(ca)))
gw=int32(*_u8(a,uint32(av)))
eG=av+base.B2i32(gv==gw)
goto aT
aU:bn=D+P
eH=b-3
if uint32(eH)<=uint32(bn){goto cE
}
eI= *_i32(a,uint32(f))
eJ= *_i32(a,uint32(bn))
if eI!=eJ{goto cF
}
eK=4
eL=D+P
aw=0
cG:eM=eL+eK+aw
if uint32(eH)<=uint32(eM){goto cH
}
eN=aw+4
eO= *_i32(a,uint32(aw+(f+eK)))
eP= *_i32(a,uint32(eM))
if eO==eP{aw=eN
goto cG
}
cc=int32(uint32(base.I32_ctz(eO^eP))>>3)+eN
I:cd=cc+P
goto aV
cF:cc=int32(uint32(base.I32_ctz(eI^eJ))>>3)
goto I
n:if uint32(ay)<uint32(b){goto cI
}
eS=ay
cJ:cc=eS-bn
goto I
J:if uint32(b-1)<=uint32(ax){cb=aU
ay=ax
goto n
}
gx=int32(*_u16(a,uint32(aU)))
gy=int32(*_u16(a,uint32(ax)))
if gx!=gy{cb=aU
ay=ax
goto n
}
eR=2
cb=aU+eR
ay=ax+eR
goto n
cE:aU=f
ax=bn
goto J
cH:eQ=4
aU=f+aw+eQ
ax=eL+aw+eQ
goto J
cI:gz=int32(*_u8(a,uint32(cb)))
gA=int32(*_u8(a,uint32(ay)))
eS=ay+base.B2i32(gz==gA)
goto cJ
aW:gW= *_i64(a,uint32(q))
eT= *_i32(a,uint32(l1)+12)
gX= *_i64(a,uint32(q)+8)
*_i64(a,uint32(eT)+8)=gX
*_i64(a,uint32(eT))=gW
gB= *_i32(a,uint32(l1)+4)
az=gB
goto aX
aY: *_i32(a,uint32(l1)+36)=2
gD= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(az-gD)>>3
goto aZ
}
func Fn15203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var v,bL,bM,w,g,bN,aC,Q,bO,bP,bQ,bR,R,S,bS,bT int32
var aD,Y,aE,aF,aG,Z,aH,E,aI,bU,aJ,bV,bW,aK,aa,aL int32
var aM,T,bX,bY,aN,b,e,s,F,aO,ab,bZ,b0,x,b1,G int32
var ac,b2,b3,b4,ad,b5,aP,b6,aQ,aR,ae,b7,af,b8,b9,aS int32
var aT,ca,i,cb,aU,cc,cd,ce,aV,cf,cg,aW,aX,ag,ch,ah int32
var ci,cj,ck,aY,aZ,cl,a0,a1,j,k,cm,a2,cn,co,cp,a3 int32
var cq,cr,a4,a5,ai,cs,aj,ct,cu,a6,a7,cv,a8,cw,a9,cx int32
var cy,H,ba,cz,cA,cB,bb,cC,cD,bc,bd,ak,cE,al,cF,cG int32
var be,bf,cH,y,d,cI,cJ,cK,bg,cL,I,cM,bh,cN,cO,cP int32
var bi,cQ,cR,bj,bk,am,cS,an,cT,cU,bl,bm,cV,bn,cW,cX int32
var J,ao,cY,cZ,c0,ap,c1,c2,bo,bp,aq,c3,ar,c4,c5,bq int32
var br,f,z,c6,as,at,au,K,c7,c8,c9,da,U,V,bs,db int32
var dc,L,bt,dd,de,df,bu,dg,dh,bv,bw,av,di,aw,dj,dk int32
var bx,by,dl,l,ax,dm,dn,do,A,dp,dq,dr,N,ds,bz,W int32
var dt,o,du,O,dv,dw,dx,dy,bA,bB,ay,dz,bC,dA,dB,az int32
var dC,dD,bD,dE,dF,dG,dH,dI,dJ,X,p,bE,bF,bG,t,u int32
var B,C,D,q,r,dK,h,n,dL,P,dM,dN,dO,dP,dQ,dR int32
var bH,bI,aA,dS,aB,dT,dU,bJ,bK,dV,c int32
_=c6
v=0
bL=m.G0
bM=m.G4
if bL-bM<65536{goto x
}
w=m.G0
g=w+ -64
m.G0=g
*_i32(a,uint32(g)+60)=l2
if l2==0{c=v
goto b
}
bN=int32(*_u8(a,uint32(l0)+362))
if bN&8!=0{goto y
}
aC=20
z:if aC<=l6{goto A
}
if l3==0{goto e
}
bP=int32(*_u8(a,uint32(l3)+72))
if bP&8!=0{goto B
}
if l7==0{goto e
}
bR= *_i32(a,uint32(l3)+44)
R= *_i32(a,uint32(l0)+36)
S= *_i32(a,uint32(R)+64)
if S!=0{goto C
}
D:bT= *_i32(a,uint32(l0)+444)
aD= *_i32(a,uint32(R)+36)
if S!=0{goto E
}
Y=l0+468
F:aE= -1
aF= *_i32(a,uint32(Y))
aG=aF+bR
if uint32(aG)<uint32(aF){goto G
}
Z=aG
H:aH=Z+20
if uint32(aH)<uint32(Z){goto I
}
E=aH
J: *_i32(a,uint32(Y))=E
aI= *_i32(a,uint32(l0)+480)
if aI==0{goto e
}
if uint32(E)<1000001{goto e
}
if E!= -1{goto K
}
L: *_i32(a,uint32(g)+32)=9804892
T=0
Fn15275(m,l0,1,114,3,T,T,T,T,8635152,w+-32)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
c=v
b:m.G0=g- -64
return c
x:base.Wasm_trap_unreachable()
for{}
y:aC=40
goto z
A: *_i32(a,uint32(g)+48)=9075175
Q=0
Fn15275(m,l0,1,114,3,Q,Q,Q,Q,8635152,w+-16)
a=m.M
bO=m.ExcPending
if bO==0{c=v
goto b
}
a:return 0
e:bY= *_i32(a,uint32(l0)+212)
if 1<bY{c=v
goto b
}
aN=l6+1
b=0
e=v
M:s= *_i32(a,uint32(g)+60)
F=int32(*_u8(a,uint32(s)))
if F!=38{goto N
}
cx=int32(*_u8(a,uint32(s)+1))
if cx==35{goto O
}
if b<=0{l=b
goto h
}
dc= *_i32(a,uint32(l1)+12)
L= *_i32(a,uint32(l1)+4)
if uint32(dc-L)<uint32(b){goto P
}
de= *_i32(a,uint32(l1)+8)
if uint32(b)<uint32(de-L){goto Q
}
if uint32(L^2147483647)<=uint32(b){goto R
}
dh= *_i32(a,uint32(l1))
bv=240
bw=(b+L)<<1
if uint32(bw)<=uint32(bv){goto S
}
av=bw
T:di= *(*int32)(unsafe.Add(a,_consts[85]))
aw=m.T0[di].(func(*base.Module,int32,int32)int32)(m,dh,av)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if aw==0{goto U
}
*_i32(a,uint32(l1)+8)=av
*_i32(a,uint32(l1))=aw
dk= *_i32(a,uint32(l1)+4)
bx=dk
by=aw
V:if b!=0{goto W
}
X:dl= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=dl+b
Y:l=0
h:ax=Fn15212(m,l0,w+-4)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if ax==0{goto Z
}
A=Fn15213(m,l0,ax,1)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[dq].(func(*base.Module,int32))(m,ax)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if A==0{goto aa
}
N= *_i32(a,uint32(A)+40)
ds= *_i32(a,uint32(A)+48)
if ds==6{goto ab
}
if N==0{goto ac
}
if l3==0{goto ad
}
dG= *_i32(a,uint32(l3)+72)
*_i32(a,uint32(l3)+72)=dG|8
dH=Fn15203(m,l0,l1,N,A,l4,l5,aN,l7)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(l3)+72)
*_i32(a,uint32(l3)+72)=dJ& -9
q=l
r=dH|e
f:dK= *_i32(a,uint32(l0)+212)
if dK<2{b=q
e=r
goto M
}
h=q
n=r
o:if h<=0{c=n
goto b
}
dL= *_i32(a,uint32(l1)+12)
P= *_i32(a,uint32(l1)+4)
if uint32(dL-P)<uint32(h){goto ae
}
dN= *_i32(a,uint32(g)+60)
dO= *_i32(a,uint32(l1)+8)
if uint32(h)<uint32(dO-P){goto af
}
if uint32(P^2147483647)<=uint32(h){goto ag
}
dR= *_i32(a,uint32(l1))
bH=240
bI=(P+h)<<1
if uint32(bI)<=uint32(bH){goto ah
}
aA=bI
ai:dS= *(*int32)(unsafe.Add(a,_consts[85]))
aB=m.T0[dS].(func(*base.Module,int32,int32)int32)(m,dR,aA)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if aB==0{goto aj
}
*_i32(a,uint32(l1)+8)=aA
*_i32(a,uint32(l1))=aB
dU= *_i32(a,uint32(l1)+4)
bJ=dU
bK=aB
ak:if h!=0{goto al
}
am:dV= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=dV+h
c=n
goto b
B:Fn15278(m,l0,89,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
c=v
goto b
C:bS=int32(*_u8(a,uint32(S)+72))
if bS&2!=0{goto e
}
goto D
E:Y=S+76
goto F
G:Z=aE
goto H
I:E=aE
goto J
K:bU=base.I32_div_u_s(E,aI)
aJ= -1
bV= *_i32(a,uint32(R)+16)
bW= *_i32(a,uint32(R)+12)
aK=aD+(bV-bW)
if uint32(aK)<uint32(aD){goto an
}
aa=aK
ao:aL=aa+bT
if uint32(aL)<uint32(aa){goto ap
}
aM=aL
aq:if uint32(bU)<=uint32(aM){goto e
}
goto L
an:aa=aJ
goto ao
ap:aM=aJ
goto aq
g: *_i32(a,uint32(l5))=C
*_i32(a,uint32(g)+60)=s+1
q=B
r=D
goto f
p:B=0
C=x
D=1
goto g
d:B=t
C=u
D=e
goto g
q: *_i32(a,uint32(l1)+16)=114
t=j
u=bG
goto d
N:if F==0{goto ar
}
if l3==0{goto r
}
if F!=60{goto r
}
aO= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(g))=aO
ab=0
Fn15275(m,l0,1,38,3,aO,ab,ab,ab,9731365,g)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
h=b
n=e
goto o
ar:h=b
n=e
goto o
r:if!(uint32(F)<=32){t=b+1
u=0
goto d
}
if l4==0{goto s
}
b0= *_i32(a,uint32(l5))
if b0==0{goto s
}
x=1
if b<=0{B=b
C=x
D=x
goto g
}
b1= *_i32(a,uint32(l1)+12)
G= *_i32(a,uint32(l1)+4)
if uint32(b1-G)<uint32(b){goto as
}
b3= *_i32(a,uint32(l1)+8)
if uint32(b)<uint32(b3-G){goto at
}
if uint32(b)<uint32(G^2147483647){goto au
}
ad=0
b5= *_i32(a,uint32(l1)+16)
if b5==ad{aP=ad
goto t
}
B=ad
C=x
D=1
goto g
s:if F!=32{goto av
}
a9=1
t=b+a9
u=a9
goto d
u:if b!=0{goto aw
}
ax:ca= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ca+b
goto p
au:b6= *_i32(a,uint32(l1))
aQ=240
aR=(b+G)<<1
if uint32(aR)<=uint32(aQ){goto ay
}
ae=aR
az:b7= *(*int32)(unsafe.Add(a,_consts[85]))
af=m.T0[b7].(func(*base.Module,int32,int32)int32)(m,b6,ae)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if af==0{goto aA
}
*_i32(a,uint32(l1)+8)=ae
*_i32(a,uint32(l1))=af
b9= *_i32(a,uint32(l1)+4)
aS=b9
aT=af
goto u
t: *_i32(a,uint32(l1)+16)=114
B=aP
C=x
D=1
goto g
as:ac=0
b2= *_i32(a,uint32(l1)+16)
if b2==ac{aP=ac
goto t
}
B=ac
C=x
D=1
goto g
at:b4= *_i32(a,uint32(l1))
aS=G
aT=b4
goto u
ay:ae=aQ
goto az
aA: *_i32(a,uint32(l1)+16)=2
goto p
aw:base.MemoryCopy(m,aS+aT,s-b,b)
goto ax
av:i= *_i32(a,uint32(l1)+4)
if b<=0{j=b
k=i
goto i
}
cb= *_i32(a,uint32(l1)+12)
if uint32(cb-i)<uint32(b){goto aB
}
cd= *_i32(a,uint32(l1)+8)
if uint32(b)<uint32(cd-i){goto aC
}
if uint32(i^2147483647)<=uint32(b){goto aD
}
cg= *_i32(a,uint32(l1))
aW=240
aX=(b+i)<<1
if uint32(aX)<=uint32(aW){goto aE
}
ag=aX
aF:ch= *(*int32)(unsafe.Add(a,_consts[85]))
ah=m.T0[ch].(func(*base.Module,int32,int32)int32)(m,cg,ag)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ah==0{goto aG
}
*_i32(a,uint32(l1)+8)=ag
*_i32(a,uint32(l1))=ah
ck= *_i32(a,uint32(l1)+4)
aY=ck
aZ=ah
aH:if b!=0{goto aI
}
aJ:cl= *_i32(a,uint32(l1)+4)
a0=cl+b
*_i32(a,uint32(l1)+4)=a0
a1=a0
aK:j=0
k=a1
i:cm= *_i32(a,uint32(l1)+12)
if k==cm{goto aL
}
co= *_i32(a,uint32(l1)+8)
if 2<=uint32(co-k){goto aM
}
if k&-2==2147483646{goto aN
}
cr= *_i32(a,uint32(l1))
a4=240
a5=k<<1+2
if uint32(a5)<=uint32(a4){goto aO
}
ai=a5
aP:cs= *(*int32)(unsafe.Add(a,_consts[85]))
aj=m.T0[cs].(func(*base.Module,int32,int32)int32)(m,cr,ai)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if aj==0{goto aQ
}
*_i32(a,uint32(l1)+8)=ai
*_i32(a,uint32(l1))=aj
cu= *_i32(a,uint32(l1)+4)
a6=cu
a7=aj
aR:cv=32
*_u8(a,uint32(a6+a7))=uint8(cv)
a8=1
cw= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cw+a8
t=j
u=a8
goto d
aB:aU=0
cc= *_i32(a,uint32(l1)+16)
if cc!=0{j=aU
k=i
goto i
}
*_i32(a,uint32(l1)+16)=114
j=aU
k=i
goto i
aC:ce= *_i32(a,uint32(l1))
aY=i
aZ=ce
goto aH
aD:aV=0
cf= *_i32(a,uint32(l1)+16)
if cf!=0{j=aV
k=i
goto i
}
*_i32(a,uint32(l1)+16)=114
j=aV
k=i
goto i
aE:ag=aW
goto aF
aG: *_i32(a,uint32(l1)+16)=2
cj= *_i32(a,uint32(l1)+4)
a1=cj
goto aK
aI:base.MemoryCopy(m,aY+aZ,s-b,b)
goto aJ
aL:a2=1
cn= *_i32(a,uint32(l1)+16)
if cn!=0{t=j
u=a2
goto d
}
bG=a2
goto q
aM:cp= *_i32(a,uint32(l1))
a6=k
a7=cp
goto aR
aN:a3=1
cq= *_i32(a,uint32(l1)+16)
if cq==0{bG=a3
goto q
}
t=j
u=a3
goto d
aO:ai=a4
goto aP
aQ: *_i32(a,uint32(l1)+16)=2
t=j
u=1
goto d
v: *_i32(a,uint32(l5))=bE
q=y
r=bF
goto f
c:bE=p
bF=e
goto v
l: *_i32(a,uint32(l1)+16)=114
p=X
goto c
O:if b<=0{y=b
goto j
}
cy= *_i32(a,uint32(l1)+12)
H= *_i32(a,uint32(l1)+4)
if uint32(cy-H)<uint32(b){goto aS
}
cA= *_i32(a,uint32(l1)+8)
if uint32(b)<uint32(cA-H){goto aT
}
if uint32(H^2147483647)<=uint32(b){goto aU
}
cD= *_i32(a,uint32(l1))
bc=240
bd=(b+H)<<1
if uint32(bd)<=uint32(bc){goto aV
}
ak=bd
aW:cE= *(*int32)(unsafe.Add(a,_consts[85]))
al=m.T0[cE].(func(*base.Module,int32,int32)int32)(m,cD,ak)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if al==0{goto aX
}
*_i32(a,uint32(l1)+8)=ak
*_i32(a,uint32(l1))=al
cG= *_i32(a,uint32(l1)+4)
be=cG
bf=al
aY:if b!=0{goto aZ
}
a0:cH= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cH+b
a1:y=0
j:d=Fn15211(m,l0,w+-4)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if d!=32{goto a2
}
if l4!=0{goto a3
}
a4:I= *_i32(a,uint32(l1)+4)
cM= *_i32(a,uint32(l1)+12)
if I==cM{goto a5
}
cO= *_i32(a,uint32(l1)+8)
if 2<=uint32(cO-I){goto a6
}
if I&-2==2147483646{goto a7
}
cR= *_i32(a,uint32(l1))
bj=240
bk=I<<1+2
if uint32(bk)<=uint32(bj){goto a8
}
am=bk
a9:cS= *(*int32)(unsafe.Add(a,_consts[85]))
an=m.T0[cS].(func(*base.Module,int32,int32)int32)(m,cR,am)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if an==0{goto ba
}
*_i32(a,uint32(l1)+8)=am
*_i32(a,uint32(l1))=an
cU= *_i32(a,uint32(l1)+4)
bl=an
bm=cU
bb:cV=32
*_u8(a,uint32(bl+bm))=uint8(cV)
bn=1
cW= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=cW+bn
p=bn
goto c
aS:ba=0
cz= *_i32(a,uint32(l1)+16)
if cz!=0{y=ba
goto j
}
*_i32(a,uint32(l1)+16)=114
y=ba
goto j
aT:cB= *_i32(a,uint32(l1))
be=H
bf=cB
goto aY
aU:bb=0
cC= *_i32(a,uint32(l1)+16)
if cC!=0{y=bb
goto j
}
*_i32(a,uint32(l1)+16)=114
y=bb
goto j
aV:ak=bc
goto aW
aX: *_i32(a,uint32(l1)+16)=2
goto a1
aZ:base.MemoryCopy(m,be+bf,s-b,b)
goto a0
bc:cX= *_i32(a,uint32(l1)+12)
J= *_i32(a,uint32(l1)+4)
if uint32(cX-J)<=3{goto bd
}
cZ= *_i32(a,uint32(l1)+8)
if 5<=uint32(cZ-J){goto be
}
if 2147483643<=J{goto bf
}
c2= *_i32(a,uint32(l1))
bo=240
bp=J<<1+8
if uint32(bp)<=uint32(bo){goto bg
}
aq=bp
bh:c3= *(*int32)(unsafe.Add(a,_consts[85]))
ar=m.T0[c3].(func(*base.Module,int32,int32)int32)(m,c2,aq)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if ar==0{goto bi
}
*_i32(a,uint32(l1)+8)=aq
*_i32(a,uint32(l1))=ar
c5= *_i32(a,uint32(l1)+4)
bq=c5
br=ar
bj:f=bq+br
if uint32(d)<=127{goto bk
}
z=0
if f==z{U=z
goto m
}
if d<0{U=z
goto m
}
if 128<=uint32(d){goto bl
}
*_u8(a,uint32(f))=uint8(d)
U=1
m:V=U
n:bs=V
bm:db= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bs+db
bn:p=0
goto c
a2:if d!=0{goto bc
}
if l3!=0{cJ= *_i32(a,uint32(l3)+40)
cK=0
*_u8(a,uint32(cJ))=uint8(cK)
c=e
goto b
}
c=e
goto b
a3:bg=1
cL= *_i32(a,uint32(l5))
if cL!=0{bE=bg
bF=bg
goto v
}
goto a4
a5:bh=1
cN= *_i32(a,uint32(l1)+16)
if cN!=0{p=bh
goto c
}
X=bh
goto l
a6:cP= *_i32(a,uint32(l1))
bl=cP
bm=I
goto bb
a7:bi=1
cQ= *_i32(a,uint32(l1)+16)
if cQ==0{X=bi
goto l
}
p=bi
goto c
a8:am=bj
goto a9
ba: *_i32(a,uint32(l1)+16)=2
p=1
goto c
bd:ao=0
cY= *_i32(a,uint32(l1)+16)
if cY==ao{X=ao
goto l
}
p=ao
goto c
be:c0= *_i32(a,uint32(l1))
bq=J
br=c0
goto bj
bf:ap=0
c1= *_i32(a,uint32(l1)+16)
if c1==ap{X=ap
goto l
}
p=ap
goto c
bg:aq=bo
goto bh
bi: *_i32(a,uint32(l1)+16)=2
goto bn
bk: *_u8(a,uint32(f))=uint8(d)
bs=1
goto bm
bl:c6=base.B2i32(uint32(d)<2048)
if uint32(d)<2048{goto bo
}
if uint32(d)<65536{goto bp
}
if 1114111<uint32(d){U=z
goto m
}
as=1
at=240
au=18
K=12
w:c7=at|int32(uint32(d)>>(uint(au)%32))
*_u8(a,uint32(f))=uint8(c7)
c8=int32(uint32(d)>>(uint(K)%32))&63|128
*_u8(a,uint32(f)+1)=uint8(c8)
if uint32(d)<2048{goto bq
}
c9=int32(uint32(d)>>(uint(K-6)%32))&63|128
*_u8(a,uint32(f)+2)=uint8(c9)
if as==0{goto br
}
da=int32(uint32(d)>>(uint(K-12)%32))&63|128
*_u8(a,uint32(f)+3)=uint8(da)
V=f+4-f
goto n
bo:as=z
at=192
au=6
K=0
goto w
bp:as=z
at=224
au=12
K=6
goto w
bq:V=f+2-f
goto n
br:V=f+3-f
goto n
P:bt=0
dd= *_i32(a,uint32(l1)+16)
if dd!=0{l=bt
goto h
}
*_i32(a,uint32(l1)+16)=114
l=bt
goto h
Q:df= *_i32(a,uint32(l1))
bx=L
by=df
goto V
R:bu=0
dg= *_i32(a,uint32(l1)+16)
if dg!=0{l=bu
goto h
}
*_i32(a,uint32(l1)+16)=114
l=bu
goto h
S:av=bv
goto T
U: *_i32(a,uint32(l1)+16)=2
goto Y
W:base.MemoryCopy(m,bx+by,s-b,b)
goto X
Z:if l3!=0{dn= *_i32(a,uint32(l3)+40)
do=0
*_u8(a,uint32(dn))=uint8(do)
c=e
goto b
}
c=e
goto b
aa:q=l
r=e
goto f
ab:if N==0{goto bs
}
o= *_i32(a,uint32(A)+44)
du= *_i32(a,uint32(l1)+12)
O= *_i32(a,uint32(l1)+4)
if uint32(du-O)<uint32(o){goto bt
}
dw= *_i32(a,uint32(l1)+8)
if uint32(dw-O)<=uint32(o){goto bu
}
az=O
bv:if o!=0{goto bw
}
bD=az
bx: *_i32(a,uint32(l1)+4)=bD+o
k: *_i32(a,uint32(l5))=0
q=l
r=e
goto f
bs: *_i32(a,uint32(g)+16)=9725768
bz=1
W=0
Fn15275(m,l0,bz,bz,3,W,W,W,W,8635152,w+-48)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
c=e
goto b
bt:dv= *_i32(a,uint32(l1)+16)
if dv!=0{goto k
}
*_i32(a,uint32(l1)+16)=114
goto k
bu:if uint32(O^2147483647)<=uint32(o){goto by
}
dy= *_i32(a,uint32(l1))
bA=240
bB=(o+O)<<1
if uint32(bB)<=uint32(bA){goto bz
}
ay=bB
bA:dz= *(*int32)(unsafe.Add(a,_consts[85]))
bC=m.T0[dz].(func(*base.Module,int32,int32)int32)(m,dy,ay)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if bC==0{goto bB
}
*_i32(a,uint32(l1)+8)=ay
*_i32(a,uint32(l1))=bC
dB= *_i32(a,uint32(l1)+4)
az=dB
goto bv
by:dx= *_i32(a,uint32(l1)+16)
if dx!=0{goto k
}
*_i32(a,uint32(l1)+16)=114
goto k
bz:ay=bA
goto bA
bB: *_i32(a,uint32(l1)+16)=2
goto k
bw:if o!=0{goto bC
}
bD:dD= *_i32(a,uint32(l1)+4)
bD=dD
goto bx
bC:dC= *_i32(a,uint32(l1))
base.MemoryCopy(m,dC+az,N,o)
goto bD
ac:q=l
r=e
goto f
ad:dE=Fn15203(m,l0,l1,N,A,l4,l5,aN,l7)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
q=l
r=dE|e
goto f
ae:dM= *_i32(a,uint32(l1)+16)
if dM!=0{c=n
goto b
}
*_i32(a,uint32(l1)+16)=114
c=n
goto b
af:dP= *_i32(a,uint32(l1))
bJ=P
bK=dP
goto ak
ag:dQ= *_i32(a,uint32(l1)+16)
if dQ!=0{c=n
goto b
}
*_i32(a,uint32(l1)+16)=114
c=n
goto b
ah:aA=bH
goto ai
aj: *_i32(a,uint32(l1)+16)=2
c=n
goto b
al:base.MemoryCopy(m,bJ+bK,dN-h,h)
goto am
}
func Fn19770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,bM,b,ax,bN,bO,bP,bQ,bR,bS,bT,bU,bV,ay,j,bW int32
var bX,bY,h,az,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca int32
var cb,cc,cd,ce,aA,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp int32
var cq,cr,cs,ct,aB,cu,aC,g,i,cv,cw,U,u,cx,cy,cz int32
var c,cA,cB,cC,cD,cE,aD,cF,aE,k,V,v,cG,cH,cI,l int32
var cJ,cK,aF,cL,cM,cN,cO,cP,cQ,aG,cR,cS,cT,cU,cV,cW int32
var aH,aI,cX,aJ,aK,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8 int32
var c9,w,da,aL,db,aM,dc,W,x,dd,de,df,X,dg,dh,di int32
var dj,dk,dl,dm,dn,do,aN,dp,aO,n,dq,Y,y,dr,ds,dt int32
var z,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,aP,dE,aQ,dF,aR int32
var dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV int32
var dW,Z,dX,dY,dZ,d0,d1,d2,d3,aS,d4,d5,d6,d7,d8,aT int32
var d9,ea,eb,ec,ed,ee,ef,eg,eh,aa,ei,aU,ej,aV,ek,ab int32
var A,el,em,en,ac,eo,ep,eq,er,es,aW,et,aX,eu,ev,o int32
var ew,ad,B,ex,ey,ez,C,eA,eB,eC,eD,eE,eF,aY,eG,aZ int32
var eH,a0,d,ae,a1,eI,a2,eJ,D,eK,eL,af,a3,eM,a4,eN int32
var E,eO,eP,ag,a5,eQ,a6,eR,F,ah,a7,eS,a8,eT,G,ai int32
var a9,eU,ba,eV,H,aj,bb,eW,bc,eX,I,eY,eZ,ak,bd,e0 int32
var be,e1,J,e2,e3,e4,e5,al,bf,e6,bg,e7,K,e8,e9,fa int32
var fb,am,bh,fc,bi,fd,L,fe,ff,fg,fh,fi,fj,fk,fl,fm int32
var an,fn,bj,fo,bk,fp,ao,N,fq,fr,fs,ap,ft,fu,fv,fw int32
var fx,fy,bl,fz,bm,fA,fB,p,fC,aq,O,fD,fE,fF,P,fG int32
var fH,fI,fJ,fK,fL,fM,bn,fN,bo,fO,bp,ar,bq,Q,q,as int32
var r,br,fP,bs,fQ,s,fR,fS,fT,fU,fV,bt,bu,at,fW,fX int32
var fY,fZ,f0,bv,f1,bw,au,R,f2,f3,f4,av,f5,f6,f7,f8 int32
var bx,f9,by,t,aw,S,ga,gb,gc,T,gd,ge,gf,gg,gh,gi int32
var bz,bA,gj,bB,bC,bD,gk,bE,gl,gm,e int32
var gn,bF,bG,bH,bI,gp,bJ,gq,gr,gs,bK,gt,bL,gu,gv int64
f=0
bM=m.G0
b=bM-400
m.G0=b
ax= *_i32(a,uint32(l1)+8)
if ax!=0{goto O
}
P:bR= *_i32(a,uint32(l1)+4)
if 0<bR{goto Q
}
*_i32(a,uint32(b)+356)=9844351
*_i32(a,uint32(b)+352)=l3
bU=Fn17237(m,l2,9792503,b+352)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if 0<bU{goto B
}
e=f
c:m.G0=b+400
return e
O:bN=Fn16997(m,b+384,ax)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=1{e=f
goto c
}
*_i32(a,uint32(b)+368)=l3
*_i32(a,uint32(b)+372)=9844351
gn= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+376)=gn
bP=Fn17237(m,l2,9793695,b+368)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP<=0{e=f
goto c
}
goto P
a:return 0
B:ay=l3+4
j= *_i32(a,uint32(l1))
bW= *_i32(a,uint32(j))
switch bW{case 0:goto R
case 1:goto S
default:e=f
goto c
}
Q: *_i32(a,uint32(b)+340)=9844351
*_i32(a,uint32(b)+336)=l3
bS=Fn17237(m,l2,9792484,b+336)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if 0<bS{goto B
}
e=f
goto c
S: *_i32(a,uint32(b)+324)=9844351
*_i32(a,uint32(b)+320)=ay
cs=Fn17237(m,l2,9792779,b+320)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs<=0{e=f
goto c
}
aB= *_i32(a,uint32(j)+4)
if aB==0{goto T
}
cu= *_i32(a,uint32(aB))
aC=cu
U:if 0<aC{goto V
}
W:gl=Fn17213(m,l2,9843598)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
e=gl
goto c
R: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=ay
bX=Fn17237(m,l2,9613792,b+16)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX<=0{e=f
goto c
}
h= *_i32(a,uint32(j)+4)
az= *_i32(a,uint32(h)+4)
bZ= *_i32(a,uint32(h))
if bZ!=0{goto X
}
if az!=0{goto Y
}
co=Fn17213(m,l2,9539122)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co<=0{e=f
goto c
}
j:cq=Fn17213(m,l2,9843598)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
e=cq
goto c
X:if az!=0{goto Z
}
ca=Fn17213(m,l2,9604913)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{e=f
goto c
}
cc= *_i32(a,uint32(h))
cd=Fn17495(m,l2,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{e=f
goto c
}
aA= *_i32(a,uint32(h))
cf= *_i32(a,uint32(aA))
cg= *_i32(a,uint32(aA)+8)
*_i32(a,uint32(b)+4)=cg
*_i32(a,uint32(b))=cf
ch=Fn17237(m,l2,8605243,b)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if 0<ch{goto j
}
e=f
goto c
Z:b0=Fn17213(m,l2,9605502)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0==0{e=f
goto c
}
b2= *_i32(a,uint32(h))
b3=Fn17495(m,l2,b2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{e=f
goto c
}
b5=Fn17213(m,l2,9606936)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5==0{e=f
goto c
}
b7= *_i32(a,uint32(h)+4)
b8=Fn17495(m,l2,b7)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{goto j
}
e=f
goto c
Y:cj=Fn17213(m,l2,9605779)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{e=f
goto c
}
cl= *_i32(a,uint32(h)+4)
cm=Fn17495(m,l2,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm!=0{goto j
}
e=f
goto c
T:aC= -1
goto U
V:g=l3+12
i=0
aa:if i==0{goto ab
}
cv=Fn17213(m,l2,9843598)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv==0{e=0
goto c
}
ab:U= *_i32(a,uint32(j)+4)
u=0
if U==u{c=u
goto k
}
if i<0{c=u
goto k
}
cx= *_i32(a,uint32(U))
if cx<=i{c=u
goto k
}
cy= *_i32(a,uint32(U)+4)
cz= *_i32(a,uint32(cy+i<<2))
c=cz
k: *_i32(a,uint32(b)+304)=l3+8
*_i32(a,uint32(b)+308)=9844351
cA=Fn17237(m,l2,9792617,b+304)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA<=0{goto b
}
cC= *_i32(a,uint32(c))
if cC==0{goto C
}
*_i32(a,uint32(b)+292)=9844351
*_i32(a,uint32(b)+288)=g
cD=Fn17237(m,l2,9792147,b+288)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD<=0{goto b
}
aD= *_i32(a,uint32(c))
if aD==0{goto ac
}
cF= *_i32(a,uint32(aD))
aE=cF
ad:if aE<=0{goto C
}
k=0
ae:V= *_i32(a,uint32(c))
v=0
if V==v{l=v
goto l
}
if k<0{l=v
goto l
}
cG= *_i32(a,uint32(V))
if cG<=k{l=v
goto l
}
cH= *_i32(a,uint32(V)+4)
cI= *_i32(a,uint32(cH+k<<2))
l=cI
l: *_i32(a,uint32(b)+276)=9844351
*_i32(a,uint32(b)+272)=l3+16
cJ=Fn17237(m,l2,8605332,b+272)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ<=0{goto b
}
aF= *_i32(a,uint32(l))
if aF!=0{goto af
}
cN=Fn17213(m,l2,9431389)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{goto b
}
ag:cP=Fn17213(m,l2,9716481)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP==0{goto b
}
aG= *_i32(a,uint32(l)+4)
if aG!=0{goto ah
}
cT=Fn17213(m,l2,9363156)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT==0{goto b
}
ai:cV=Fn17213(m,l2,9843598)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{goto b
}
aH=k+1
aI= *_i32(a,uint32(c))
if aI==0{goto aj
}
cX= *_i32(a,uint32(aI))
aJ=cX
ak:if aH<aJ{k=aH
goto ae
}
C:aK= *_i32(a,uint32(c)+4)
if aK!=0{goto al
}
am:aT= *_i32(a,uint32(c)+8)
if aT!=0{goto an
}
ao:fk= *_i32(a,uint32(c)+12)
if fk!=0{goto ap
}
aq:fY= *_i32(a,uint32(c)+16)
if fY==0{goto m
}
*_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=g
fZ=Fn17237(m,l2,9612470,b- -64)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if fZ<=0{goto b
}
bv= *_i32(a,uint32(c)+16)
if bv==0{goto ar
}
f1= *_i32(a,uint32(bv))
bw=f1
as:if bw<=0{goto m
}
au= *_i32(a,uint32(c)+16)
R=0
if au==R{av=R
goto D
}
f2= *_i32(a,uint32(au))
if f2<=R{av=R
goto D
}
f3= *_i32(a,uint32(au)+4)
f4= *_i32(a,uint32(f3+0))
av=f4
D:f5=Fn16997(m,b+392,av)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
if f5==0{goto b
}
gu= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+48)=gu
f7=Fn17237(m,l2,9010502,b+48)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7<=0{goto b
}
bx= *_i32(a,uint32(c)+16)
if bx==0{goto at
}
f9= *_i32(a,uint32(bx))
by=f9
au:if by<2{goto m
}
t=1
av:aw= *_i32(a,uint32(c)+16)
S=0
if aw==S{T=S
goto n
}
if t<0{T=S
goto n
}
ga= *_i32(a,uint32(aw))
if ga<=t{T=S
goto n
}
gb= *_i32(a,uint32(aw)+4)
gc= *_i32(a,uint32(gb+t<<2))
T=gc
n:gd=Fn16997(m,b+392,T)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
if gd==0{goto b
}
gf=Fn17213(m,l2,9716809)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if gf==0{goto b
}
gv= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+32)=gv
gh=Fn17237(m,l2,9010502,b+32)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if gh<=0{goto b
}
bz=t+1
bA= *_i32(a,uint32(c)+16)
if bA==0{goto aw
}
gj= *_i32(a,uint32(bA))
bB=gj
ax:if bz<bB{t=bz
goto av
}
m:bC=i+1
bD= *_i32(a,uint32(j)+4)
if bD==0{goto ay
}
gk= *_i32(a,uint32(bD))
bE=gk
az:if bC<bE{i=bC
goto aa
}
goto W
b:e=0
goto c
ac:aE= -1
goto ad
af:cL=Fn19771(m,aF,l2)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto ag
}
goto b
ah:cR=Fn19771(m,aG,l2)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR!=0{goto ai
}
goto b
aj:aJ= -1
goto ak
al:cY= *_i32(a,uint32(aK))
if cY==0{goto aA
}
*_i32(a,uint32(b)+260)=9844351
*_i32(a,uint32(b)+256)=g
c8=Fn17237(m,l2,9612451,b+256)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8<=0{goto b
}
h:w= *_i32(a,uint32(c)+4)
da= *_i32(a,uint32(w))
switch da{case 0:goto aB
case 1:goto aC
case 2:goto aD
default:goto b
}
aA:cZ= *_i32(a,uint32(c)+8)
if cZ!=0{goto aE
}
c2= *_i32(a,uint32(c)+12)
if c2!=0{goto aF
}
c5= *_i32(a,uint32(c)+16)
if c5==0{goto h
}
*_i32(a,uint32(b)+212)=9844351
*_i32(a,uint32(b)+208)=g
c6=Fn17237(m,l2,9613016,b+208)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if 0<c6{goto h
}
goto b
aE: *_i32(a,uint32(b)+244)=9844351
*_i32(a,uint32(b)+240)=g
c0=Fn17237(m,l2,9613554,b+240)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if 0<c0{goto h
}
goto b
aF: *_i32(a,uint32(b)+228)=9844351
*_i32(a,uint32(b)+224)=g
c3=Fn17237(m,l2,9613588,b+224)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if 0<c3{goto h
}
goto b
e:d7=Fn17213(m,l2,9843598)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if d7==0{goto b
}
goto am
aD:dJ= *_i32(a,uint32(w)+4)
dK= *_i32(a,uint32(dJ))
switch dK{case 0:goto aG
case 1:goto aH
case 2:goto aI
case 3:goto aJ
case 4:goto aK
default:goto b
}
aC:dG= *_i32(a,uint32(w)+4)
dH=Fn19772(m,l2,dG)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH!=0{goto e
}
goto b
aB:aL= *_i32(a,uint32(w)+4)
if aL==0{goto aL
}
db= *_i32(a,uint32(aL))
aM=db
aM:if aM<=0{goto e
}
dc= *_i32(a,uint32(c)+4)
W= *_i32(a,uint32(dc)+4)
x=0
if W==x{X=x
goto E
}
dd= *_i32(a,uint32(W))
if dd<=x{X=x
goto E
}
de= *_i32(a,uint32(W)+4)
df= *_i32(a,uint32(de+0))
X=df
E:dg=Fn16997(m,b+392,X)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg==0{goto b
}
bF= *_i64(a,uint32(b)+392)
di= *_i32(a,uint32(c)+8)
if di!=0{goto aN
}
*_i64(a,uint32(b)+192)=bF
dm=Fn17237(m,l2,9012999,b+192)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm<=0{goto b
}
aO:do= *_i32(a,uint32(c)+4)
aN= *_i32(a,uint32(do)+4)
if aN==0{goto aP
}
dp= *_i32(a,uint32(aN))
aO=dp
aQ:if aO<2{goto e
}
n=1
aR:dq= *_i32(a,uint32(c)+4)
Y= *_i32(a,uint32(dq)+4)
y=0
if Y==y{z=y
goto o
}
if n<0{z=y
goto o
}
dr= *_i32(a,uint32(Y))
if dr<=n{z=y
goto o
}
ds= *_i32(a,uint32(Y)+4)
dt= *_i32(a,uint32(ds+n<<2))
z=dt
o:du=Fn16997(m,b+392,z)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du==0{goto b
}
dw=Fn17213(m,l2,9716809)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if dw==0{goto b
}
bH= *_i64(a,uint32(b)+392)
dy= *_i32(a,uint32(c)+8)
if dy!=0{goto aS
}
*_i64(a,uint32(b)+176)=bH
dC=Fn17237(m,l2,9012999,b+176)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if dC<=0{goto b
}
aT:aP=n+1
dE= *_i32(a,uint32(c)+4)
aQ= *_i32(a,uint32(dE)+4)
if aQ==0{goto aU
}
dF= *_i32(a,uint32(aQ))
aR=dF
aV:if aP<aR{n=aP
goto aR
}
goto e
aL:aM= -1
goto aM
aN:bG=bF-1
if 6<uint64(bG){goto b
}
dj= *_i32(a,uint32(base.I32_wrap_i64(bG)<<2)+uint32(_consts[87]))
dk=Fn17213(m,l2,dj)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk!=0{goto aO
}
goto b
aP:aO= -1
goto aQ
aS:bI=bH-1
if 6<uint64(bI){goto b
}
dz= *_i32(a,uint32(base.I32_wrap_i64(bI)<<2)+uint32(_consts[87]))
dA=Fn17213(m,l2,dz)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA!=0{goto aT
}
goto b
aU:aR= -1
goto aV
f:dV= *_i32(a,uint32(c)+4)
dW= *_i32(a,uint32(dV)+4)
Z= *_i32(a,uint32(dW)+4)
dX= *_i32(a,uint32(Z))
switch dX{case 0:goto aW
case 1:goto aX
default:goto b
}
aK:dT=Fn17213(m,l2,9608768)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if dT==0{goto b
}
goto f
aJ:dR=Fn17213(m,l2,9608760)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR!=0{goto f
}
goto b
aI:dP=Fn17213(m,l2,9609238)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP!=0{goto f
}
goto b
aH:dN=Fn17213(m,l2,9609245)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{goto f
}
goto b
aG:dL=Fn17213(m,l2,9607837)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if dL!=0{goto f
}
goto b
aX:d4= *_i32(a,uint32(Z)+4)
d5=Fn19772(m,l2,d4)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if d5==0{goto b
}
goto e
aW:dY= *_i32(a,uint32(Z)+4)
dZ=Fn16997(m,b+392,dY)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{goto b
}
gp= *_i64(a,uint32(b)+392)
bJ=gp-1
if uint64(bJ)<=6{goto aY
}
aS=0
aZ:if aS!=0{goto e
}
goto b
aY:d1= *_i32(a,uint32(base.I32_wrap_i64(bJ)<<2)+uint32(_consts[87]))
d2=Fn17213(m,l2,d1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
aS=d2
goto aZ
an:d9= *_i32(a,uint32(aT))
if d9==1{goto a0
}
*_i32(a,uint32(b)+164)=9844351
*_i32(a,uint32(b)+160)=g
eg=Fn17237(m,l2,9612520,b+160)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg<=0{goto b
}
p:aa= *_i32(a,uint32(c)+8)
ei= *_i32(a,uint32(aa))
switch ei{case 0:goto a1
case 1:goto a2
case 2:goto a3
default:goto b
}
a0:ea= *_i32(a,uint32(c)+12)
if ea!=0{goto a4
}
ed= *_i32(a,uint32(c)+16)
if ed==0{goto p
}
*_i32(a,uint32(b)+132)=9844351
*_i32(a,uint32(b)+128)=g
ee=Fn17237(m,l2,9613038,b+128)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if 0<ee{goto p
}
goto b
a4: *_i32(a,uint32(b)+148)=9844351
*_i32(a,uint32(b)+144)=g
eb=Fn17237(m,l2,9613611,b+144)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if 0<eb{goto p
}
goto b
d:fi=Fn17213(m,l2,9843598)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi==0{goto b
}
goto ao
a3:d= *_i32(a,uint32(aa)+4)
ae=0
if d==0{D=ae
goto q
}
a1=0
eI= *_i32(a,uint32(d))
if eI<=a1{D=ae
goto q
}
a2= *_i32(a,uint32(d)+8)
if a2==0{D=ae
goto q
}
eJ=int32(*_u8(a,uint32(a2+a1)))
D=base.B2i32(eJ&128!=0)
q:if D!=0{goto a5
}
ag=0
if d==0{F=ag
goto r
}
a5=0
eQ= *_i32(a,uint32(d))
if eQ<=a5{F=ag
goto r
}
a6= *_i32(a,uint32(d)+8)
if a6==0{F=ag
goto r
}
eR=int32(*_u8(a,uint32(a6+a5)))
F=base.B2i32(eR&64!=0)
r:if F!=0{goto F
}
ah=0
if d==0{G=ah
goto s
}
a7=0
eS= *_i32(a,uint32(d))
if eS<=a7{G=ah
goto s
}
a8= *_i32(a,uint32(d)+8)
if a8==0{G=ah
goto s
}
eT=int32(*_u8(a,uint32(a8+a7)))
G=base.B2i32(eT&32!=0)
s:if G!=0{goto G
}
ai=0
if d==0{H=ai
goto t
}
a9=0
eU= *_i32(a,uint32(d))
if eU<=a9{H=ai
goto t
}
ba= *_i32(a,uint32(d)+8)
if ba==0{H=ai
goto t
}
eV=int32(*_u8(a,uint32(ba+a9)))
H=base.B2i32(eV&16!=0)
t:if H!=0{goto H
}
aj=0
if d==0{I=aj
goto u
}
bb=0
eW= *_i32(a,uint32(d))
if eW<=bb{I=aj
goto u
}
bc= *_i32(a,uint32(d)+8)
if bc==0{I=aj
goto u
}
eX=int32(*_u8(a,uint32(bc+bb)))
I=base.B2i32(eX&8!=0)
u:if I==0{goto d
}
a6:fg=Fn17213(m,l2,8803499)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if fg==0{goto b
}
goto d
a7:o=1
a8:ew= *_i32(a,uint32(c)+8)
ad= *_i32(a,uint32(ew)+4)
B=0
if ad==B{C=B
goto v
}
if o<0{C=B
goto v
}
ex= *_i32(a,uint32(ad))
if ex<=o{C=B
goto v
}
ey= *_i32(a,uint32(ad)+4)
ez= *_i32(a,uint32(ey+o<<2))
C=ez
v:eA=Fn16997(m,b+392,C)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if eA==0{goto b
}
eC=Fn17213(m,l2,9716809)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
if eC==0{goto b
}
gr= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+96)=gr
eE=Fn17237(m,l2,9012999,b+96)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if eE==0{goto b
}
aY=o+1
eG= *_i32(a,uint32(c)+8)
aZ= *_i32(a,uint32(eG)+4)
if aZ==0{goto a9
}
eH= *_i32(a,uint32(aZ))
a0=eH
ba:if aY<a0{o=aY
goto a8
}
goto d
a1:eu=Fn17213(m,l2,9262615)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if eu!=0{goto d
}
goto b
a2:aU= *_i32(a,uint32(aa)+4)
if aU==0{goto bb
}
ej= *_i32(a,uint32(aU))
aV=ej
bc:if aV<=0{goto d
}
ek= *_i32(a,uint32(c)+8)
ab= *_i32(a,uint32(ek)+4)
A=0
if ab==A{ac=A
goto I
}
el= *_i32(a,uint32(ab))
if el<=A{ac=A
goto I
}
em= *_i32(a,uint32(ab)+4)
en= *_i32(a,uint32(em+0))
ac=en
I:eo=Fn16997(m,b+392,ac)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if eo==0{goto b
}
gq= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+112)=gq
eq=Fn17237(m,l2,9012999,b+112)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq==0{goto b
}
es= *_i32(a,uint32(c)+8)
aW= *_i32(a,uint32(es)+4)
if aW==0{goto bd
}
et= *_i32(a,uint32(aW))
aX=et
be:if aX<2{goto d
}
goto a7
bb:aV= -1
goto bc
bd:aX= -1
goto be
a9:a0= -1
goto ba
J:am=0
if d==0{L=am
goto w
}
bh=0
fc= *_i32(a,uint32(d))
if fc<=bh{L=am
goto w
}
bi= *_i32(a,uint32(d)+8)
if bi==0{L=am
goto w
}
fd=int32(*_u8(a,uint32(bi+bh)))
L=base.B2i32(fd&8!=0)
w:if L==0{goto d
}
fe=Fn17213(m,l2,9716809)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe==0{goto b
}
goto a6
H:fa=Fn17213(m,l2,8822113)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa==0{goto b
}
goto J
K:al=0
if d==0{K=al
goto x
}
bf=0
e6= *_i32(a,uint32(d))
if e6<=bf{K=al
goto x
}
bg= *_i32(a,uint32(d)+8)
if bg==0{K=al
goto x
}
e7=int32(*_u8(a,uint32(bg+bf)))
K=base.B2i32(e7&16!=0)
x:if K==0{goto J
}
e8=Fn17213(m,l2,9716809)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if e8==0{goto b
}
goto H
G:e4=Fn17213(m,l2,8999636)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if e4==0{goto b
}
goto K
L:ak=0
if d==0{J=ak
goto y
}
bd=0
e0= *_i32(a,uint32(d))
if e0<=bd{J=ak
goto y
}
be= *_i32(a,uint32(d)+8)
if be==0{J=ak
goto y
}
e1=int32(*_u8(a,uint32(be+bd)))
J=base.B2i32(e1&32!=0)
y:if J==0{goto K
}
e2=Fn17213(m,l2,9716809)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if e2==0{goto b
}
goto G
F:eY=Fn17213(m,l2,9005990)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if eY==0{goto b
}
goto L
a5:eK=Fn17213(m,l2,8454669)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
if eK==0{goto b
}
af=0
if d==0{E=af
goto z
}
a3=0
eM= *_i32(a,uint32(d))
if eM<=a3{E=af
goto z
}
a4= *_i32(a,uint32(d)+8)
if a4==0{E=af
goto z
}
eN=int32(*_u8(a,uint32(a4+a3)))
E=base.B2i32(eN&64!=0)
z:if E==0{goto L
}
eO=Fn17213(m,l2,9716809)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if eO==0{goto b
}
goto F
ap: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=g
fl=Fn17237(m,l2,9612531,b+80)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if fl<=0{goto b
}
an= *_i32(a,uint32(c)+12)
fn= *_i32(a,uint32(an))
switch fn{case 0:goto bf
case 1:goto bg
case 2:goto bh
default:goto b
}
g:fW=Fn17213(m,l2,9843598)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if fW==0{goto b
}
goto aq
bh:ar= *_i32(a,uint32(an)+4)
bq=0
Q=bq
q=bq
as=24359584
bi:r=0
if q<r{s=r
goto i
}
if ar==0{s=r
goto i
}
br=int32(uint32(q)>>3)
fP= *_i32(a,uint32(ar))
if fP<=br{s=r
goto i
}
bs= *_i32(a,uint32(ar)+8)
if bs==0{s=r
goto i
}
fQ=int32(*_u8(a,uint32(bs+br)))
s=base.B2i32(fQ&int32(base.Ui32(int32(128))>>(uint(q&7)%32))!=0)
i:if s!=0{goto bj
}
bt=Q
bk:bu=q+1
if bu!=12{Q=bt
q=bu
as=as+4
goto bi
}
at=1
M:if at==0{goto b
}
goto g
bl:p=1
bm:fC= *_i32(a,uint32(c)+12)
aq= *_i32(a,uint32(fC)+4)
O=0
if aq==O{P=O
goto A
}
if p<0{P=O
goto A
}
fD= *_i32(a,uint32(aq))
if fD<=p{P=O
goto A
}
fE= *_i32(a,uint32(aq)+4)
fF= *_i32(a,uint32(fE+p<<2))
P=fF
A:fG=Fn16997(m,b+392,P)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
if fG==0{goto b
}
fI=Fn17213(m,l2,9716809)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if fI==0{goto b
}
gt= *_i64(a,uint32(b)+392)
bL=gt-1
if 11<uint64(bL){goto b
}
fK= *_i32(a,uint32(base.I32_wrap_i64(bL)<<2)+uint32(_consts[88]))
fL=Fn17213(m,l2,fK)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if fL==0{goto b
}
bn=p+1
fN= *_i32(a,uint32(c)+12)
bo= *_i32(a,uint32(fN)+4)
if bo==0{goto bn
}
fO= *_i32(a,uint32(bo))
bp=fO
bo:if bn<bp{p=bn
goto bm
}
goto g
bf:fA=Fn17213(m,l2,9262615)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA!=0{goto g
}
goto b
bg:bj= *_i32(a,uint32(an)+4)
if bj==0{goto bp
}
fo= *_i32(a,uint32(bj))
bk=fo
bq:if bk<=0{goto g
}
fp= *_i32(a,uint32(c)+12)
ao= *_i32(a,uint32(fp)+4)
N=0
if ao==N{ap=N
goto N
}
fq= *_i32(a,uint32(ao))
if fq<=N{ap=N
goto N
}
fr= *_i32(a,uint32(ao)+4)
fs= *_i32(a,uint32(fr+0))
ap=fs
N:ft=Fn16997(m,b+392,ap)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if ft==0{goto b
}
gs= *_i64(a,uint32(b)+392)
bK=gs-1
if 11<uint64(bK){goto b
}
fv= *_i32(a,uint32(base.I32_wrap_i64(bK)<<2)+uint32(_consts[88]))
fw=Fn17213(m,l2,fv)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
if fw==0{goto b
}
fy= *_i32(a,uint32(c)+12)
bl= *_i32(a,uint32(fy)+4)
if bl==0{goto br
}
fz= *_i32(a,uint32(bl))
bm=fz
bs:if bm<2{goto g
}
goto bl
bp:bk= -1
goto bq
br:bm= -1
goto bs
bn:bp= -1
goto bo
bt:at=0
goto M
bj:if Q<=0{goto bu
}
fR=Fn17213(m,l2,9716809)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if fR==0{at=0
goto M
}
bu:fT= *_i32(a,uint32(as))
fU=Fn17213(m,l2,fT)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if fU==0{goto bt
}
bt=Q+1
goto bk
ar:bw= -1
goto as
at:by= -1
goto au
aw:bB= -1
goto ax
ay:bE= -1
goto az
}
func Fn21521(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var V,tM,aK,tN,tO,tP,tQ,tR,lt,tS,tT,tU,tV,tW,tX,tY int32
var lu,tZ,t0,t1,t2,t3,t4,t5,t6,lv,t7,t8,t9,ua,ub,lw int32
var uc,ud,aR,ue,uf,ug,lx,uh,ui,uj,uk,ul,um,un,uo,up int32
var ly,lz,uq,ur,us,aS,ut,lA,lB,bG,uu,b,bH,uv,uw,ux int32
var uy,uz,bI,uA,uB,lC,uC,uD,uE,uF,uG,uH,uI,uJ,I,uK int32
var uL,uM,uN,uO,uP,uQ,uR,uS,uT,uU,uV,lD,uW,uX,uY,uZ int32
var u0,u1,lE,u2,u3,u4,u5,u6,u7,u8,u9,va,vb,lF,vc,vd int32
var ve,vf,vg,vh,lG,vi,vj,vk,vl,vm,vn,vo,vp,vq,vr,lH int32
var vs,vt,vu,vv,vw,vx,vy,vz,lI,aT,bJ,vA,vB,vC,vD,aU int32
var aV,lJ,aW,lK,lL,lM,lN,vE,vF,vG,vH,aX,aY,aZ,lO,lP int32
var vI,vJ,vK,a0,vL,H,lQ,vM,vN,vO,bK,lR,lS,bL,bM,lT int32
var lU,bN,lV,lW,lX,lY,lZ,bO,l4,l5,vP,X,a1,bP,a2,l6 int32
var a3,l7,l8,l9,ma,mb,mc,md,me,bQ,mf,J,mg,mh,mi,mj int32
var mk,ml,mm,mn,mo,mp,mq,mr,ms,mt,mu,mv,bR,K,mw,mx int32
var my,mz,mA,mB,mC,mD,mE,mF,mG,mH,mI,mJ,mK,mL,mM,a4 int32
var a5,bS,mN,a6,mO,mP,mQ,mR,mS,mT,mU,mV,bT,vQ,Y,mW int32
var a7,bU,a8,mX,a9,mY,mZ,m0,m1,m2,m3,m4,m5,bV,m6,L int32
var m7,m8,m9,na,nb,nc,nd,ne,nf,ng,nh,ni,nj,nk,nl,nm int32
var bW,N,nn,no,np,nq,nr,ns,nt,nu,nv,nw,nx,ny,nz,nA int32
var nB,nC,nD,ba,bb,bX,nE,bc,nF,nG,nH,nI,nJ,nK,nL,aL int32
var bd,be,nM,vR,nN,nO,ac,nP,bf,bY,nQ,nR,aN,vS,bg,vT int32
var nS,bZ,nT,nU,vU,Z,bh,b0,bi,nV,bj,nW,nX,nY,nZ,n0 int32
var n1,n2,n3,b1,n4,O,n5,n6,n7,n8,n9,oa,ob,oc,od,oe int32
var of,og,oh,oi,oj,ok,b2,P,ol,om,on,oo,op,oq,or,os int32
var ot,ou,ov,ow,ox,oy,oz,oA,oB,bk,bl,b3,oC,bm,oD,oE int32
var oF,oG,oH,oI,oJ,oK,b4,vV,aa,oL,bn,b5,bo,oM,bp,oN int32
var oO,oP,oQ,oR,oS,oT,oU,b6,oV,Q,oW,oX,oY,oZ,o0,o1 int32
var o2,o3,o4,o5,o6,o7,o8,o9,pa,pb,b7,R,pc,pd,pe,pf int32
var pg,ph,pi,pj,pk,pl,pm,pn,po,pp,pq,pr,ps,bq,br,b8 int32
var pt,bs,pu,pv,pw,px,py,pz,pA,vW,pB,vX,vY,pC,pD,pE int32
var aM,b9,ca,cb,vZ,v0,W,pF,bt,cc,bu,pG,bv,pH,pI,pJ int32
var pK,pL,pM,pN,pO,bw,bx,pP,pQ,by,pR,pS,pT,pU,pV,pW int32
var pX,cd,pY,S,pZ,p0,p1,p2,p3,p4,p5,p6,p7,p8,p9,qa int32
var qb,qc,qd,qe,ce,T,qf,qg,qh,qi,qj,qk,ql,qm,qn,qo int32
var qp,qq,qr,qs,qt,qu,qv,bz,bA,cf,qw,bB,qx,qy,qz,qA int32
var qB,qC,qD,qE,qF,qG,v1,aO,cg,qH,ch,v2,ad,ci,qI,qJ int32
var qK,qL,cj,qM,bC,qN,aP,bD,qO,qP,qQ,qR,qS,qT,qU,qV int32
var ck,v3,v4,v5,qW,v6,v7,v8,qX,qY,v9,wa,wb,U int32
var wc,wd,we,wf,wg,wh,wi,wj,aI,qZ,ab,cl,q0,q1,q2,aJ int64
var wk,wl,cm,q3,wm,wn,wo,wp,wq,wr,ws,wt,cn,q4,c,n int64
var o,co,wu,ae,cp,q5,cq,af,cr,cs,ag,ct,cu,q6,cv,wv int64
var cw,q7,cx,cy,cz,cA,cB,cC,cD,q8,cE,ww,cF,q9,cG,cH int64
var cI,cJ,cK,cL,ra,cM,wx,cN,rb,cO,cP,cQ,cR,cS,cT,cU int64
var rc,cV,rd,cW,cX,cY,cZ,c0,c1,c2,re,c3,rf,c4,c5,c6 int64
var c7,c8,c9,rg,da,rh,db,dc,dd,de,df,ri,dg,rj,dh,rk int64
var d,p,q,di,wy,ah,dj,rl,dk,ai,dl,dm,aj,dn,do,rm int64
var dp,wz,dq,rn,dr,ds,dt,du,dv,dw,dx,ro,dy,wA,dz,rp int64
var dA,dB,dC,dD,dE,dF,rq,dG,wB,dH,rr,dI,dJ,dK,dL,dM int64
var dN,dO,rs,dP,rt,dQ,dR,dS,dT,dU,dV,dW,ru,dX,rv,dY int64
var dZ,d0,d1,d2,d3,rw,d4,rx,d5,d6,d7,d8,d9,ry,ea,rz int64
var wC,wD,wE,wF,wG,wH,wI,wJ,wK,wL,wM,wN,wO,wP,wQ,wR int64
var eb,rA,e,r,s,ec,wS,ak,ed,rB,ee,al,ef,eg,am,eh int64
var ei,rC,ej,wT,ek,rD,el,em,en,eo,ep,eq,er,rE,es,wU int64
var et,rF,eu,ev,ew,ex,ey,ez,rG,eA,wV,eB,rH,eC,eD,eE int64
var eF,eG,eH,eI,rI,eJ,rJ,eK,eL,eM,eN,eO,eP,eQ,rK,eR int64
var rL,eS,eT,eU,eV,eW,eX,rM,eY,rN,eZ,e0,e1,e2,e3,rO int64
var e4,rP,e5,rQ,f,t,u,e6,wW,an,e7,rR,e8,ao,e9,fa int64
var ap,fb,fc,rS,fd,wX,fe,rT,ff,fg,fh,fi,fj,fk,fl,rU int64
var fm,wY,fn,rV,fo,fp,fq,fr,fs,ft,rW,fu,wZ,fv,rX,fw int64
var fx,fy,fz,fA,fB,fC,rY,fD,rZ,fE,fF,fG,fH,fI,fJ,fK int64
var r0,fL,r1,fM,fN,fO,fP,fQ,fR,r2,fS,r3,fT,fU,fV,fW int64
var fX,r4,fY,r5,w0,w1,w2,w3,w4,w5,w6,w7,fZ,bE,r6,w8 int64
var w9,xa,xb,xc,xd,xe,xf,f0,r7,g,v,w,f1,xg,aq,f2 int64
var r8,f3,ar,f4,f5,as,f6,f7,r9,f8,xh,f9,sa,ga,gb,gc int64
var gd,ge,gf,gg,sb,gh,xi,gi,sc,gj,gk,gl,gm,gn,gp,sd int64
var gq,xj,gr,se,gs,gt,gu,gv,gw,gx,gy,sf,gz,sg,gA,gB int64
var gC,gD,gE,gF,gG,sh,gH,si,gI,gJ,gK,gL,gM,gN,sj,gO int64
var sk,gP,gQ,gR,gS,gT,sl,gU,sm,gV,sn,h,x,y,gW,xk int64
var at,gX,so,gY,au,gZ,g0,av,g1,g2,sp,g3,xl,g4,sq,g5 int64
var g6,g7,g8,g9,ha,hb,sr,hc,xm,hd,ss,he,hf,hg,hh,hi int64
var hj,st,hk,xn,hl,su,hm,hn,ho,hp,hq,hr,hs,sv,ht,sw int64
var hu,hv,hw,hx,hy,hz,hA,sx,hB,sy,hC,hD,hE,hF,hG,hH int64
var sz,hI,sA,hJ,hK,hL,hM,hN,sB,hO,sC,xo,xp,xq,xr,xs int64
var xt,xu,xv,xw,xx,xy,xz,xA,xB,xC,xD,hP,sD,i,z,A int64
var hQ,xE,aw,hR,sE,hS,ax,hT,hU,ay,hV,hW,sF,hX,xF,hY int64
var sG,hZ,h0,h1,h2,h3,h4,h5,sH,h6,xG,h7,sI,h8,h9,ia int64
var ib,ic,id,sJ,ie,xH,ig,sK,ih,ii,ij,ik,il,im,in,sL int64
var io,sM,ip,iq,ir,is,it,iu,iv,sN,iw,sO,ix,iy,iz,iA int64
var iB,iC,sP,iD,sQ,iE,iF,iG,iH,iI,sR,iJ,sS,iK,sT,j int64
var B,C,iL,xI,az,iM,sU,iN,aA,iO,iP,aB,iQ,iR,sV,iS int64
var xJ,iT,sW,iU,iV,iW,iX,iY,iZ,i0,sX,i1,xK,i2,sY,i3 int64
var i4,i5,i6,i7,i8,sZ,i9,xL,ja,s0,jb,jc,jd,je,jf,jg int64
var jh,s1,ji,s2,jj,jk,jl,jm,jn,jo,jp,s3,jq,s4,jr,js int64
var jt,ju,jv,jw,s5,jx,s6,jy,jz,jA,jB,jC,s7,jD,s8,xM int64
var xN,xO,xP,xQ,xR,xS,xT,s9,ta,tb,bF,aQ,tc,td,xU,xV int64
var xW,xX,xY,xZ,x0,x1,x2,x3,x4,x5,x6,x7,x8,x9,ya,jE int64
var te,k,D,E,jF,yb,aC,jG,tf,jH,aD,jI,jJ,aE,jK,jL int64
var tg,jM,yc,jN,th,jO,jP,jQ,jR,jS,jT,jU,ti,jV,yd,jW int64
var tj,jX,jY,jZ,j0,j1,j2,tk,j3,ye,j4,tl,j5,j6,j7,j8 int64
var j9,ka,kb,tm,kc,tn,kd,ke,kf,kg,kh,ki,kj,to,kk,tp int64
var kl,km,kn,ko,kp,kq,tq,kr,tr,ks,kt,ku,kv,kw,ts,kx int64
var tt,ky,tu,l,F,G,kz,yf,aF,kA,tv,kB,aG,kC,kD,aH int64
var kE,kF,tw,kG,yg,kH,tx,kI,kJ,kK,kL,kM,kN,kO,ty,kP int64
var yh,kQ,tz,kR,kS,kT,kU,kV,kW,tA,kX,yi,kY,tB,kZ,k0 int64
var k1,k2,k3,k4,k5,tC,k6,tD,k7,k8,k9,la,lb,lc,ld,tE int64
var le,tF,lf,lg,lh,li,lj,lk,tG,ll,tH,lm,ln,lo,lp,lq int64
var tI,lr,tJ,yj,yk,yl,ym,yn,yo,yp,yq,tK,ls,tL,yr,ys int64
var yt,yu,yv,yw,yx,yy,yz int64
_=vv
V=0
tM=m.G0
aK=tM-16
m.G0=aK
tN=Fn21522(m,l0,l3,aK+12)
a=m.M
tO=m.ExcPending
if tO!=0{goto a
}
if tN==0{U=V
goto c
}
tP= *_i32(a,uint32(l0)+96)
if tP!=0{goto g
}
tQ= *_i32(a,uint32(l0)+88)
tR= *_i32(a,uint32(l0)+100)
lt=Fn18468(m,tQ,9117782,tR)
a=m.M
tS=m.ExcPending
if tS!=0{goto a
}
*_i32(a,uint32(l0)+96)=lt
if lt!=0{goto g
}
Fn17928(m)
a=m.M
tT=m.ExcPending
if tT!=0{goto a
}
Fn17929(m,9135325,1030,8877783)
a=m.M
tU=m.ExcPending
if tU!=0{goto a
}
Fn17930(m,57,150,9117769,0)
a=m.M
tV=m.ExcPending
if tV!=0{goto a
}
U=V
c:m.G0=aK+16
return U
a:return 0
g:tW= *_i32(a,uint32(l0)+92)
if tW!=0{goto h
}
tX= *_i32(a,uint32(l0)+88)
tY= *_i32(a,uint32(l0)+100)
lu=Fn18003(m,tX,9408789,tY)
a=m.M
tZ=m.ExcPending
if tZ!=0{goto a
}
*_i32(a,uint32(l0)+92)=lu
if lu!=0{goto h
}
Fn17928(m)
a=m.M
t0=m.ExcPending
if t0!=0{goto a
}
Fn17929(m,9135325,1038,8877783)
a=m.M
t1=m.ExcPending
if t1!=0{goto a
}
Fn17930(m,57,129,9408776,0)
a=m.M
t2=m.ExcPending
if t2!=0{goto a
}
U=V
goto c
h:t3= *_i32(a,uint32(l0)+16)
if t3!=0{goto p
}
q:Fn17928(m)
a=m.M
t5=m.ExcPending
if t5!=0{goto a
}
Fn17929(m,9135325,1044,8877783)
a=m.M
t6=m.ExcPending
if t6!=0{goto a
}
lv=0
Fn17930(m,57,131,lv,lv)
a=m.M
t7=m.ExcPending
if t7!=0{goto a
}
U=V
goto c
r:t8= *_i32(a,uint32(l0)+4)
if t8!=l2{goto s
}
t:uh= *_i32(a,uint32(l0)+64)
if 3<=uint32(uh){goto u
}
ul= *_i32(a,uint32(l0)+52)
if 2<=uint32(ul){goto v
}
ly= *_i32(a,uint32(l0)+44)
lz= *_i32(a,uint32(l0)+48)
if uint32(ly)<uint32(lz<<3){goto w
}
aS=0
*_i32(a,uint32(l0)+68)=aS
ut= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+72)=ut
lA=2
lB=lz<<(uint(lA)%32)
bG=base.I32_div_u_s(ly,lB)
*_i32(a,uint32(l0)+80)=bG
*_i32(a,uint32(l0)+76)=lB*bG
*_i32(a,uint32(l0)+84)=bG<<(uint(lA)%32)
uu=m.G0
b=uu-1104
m.G0=b
if l0==aS{a0=aS
goto e
}
bH= *_i32(a,uint32(l0)+76)
if 4194303<uint32(bH){a0=aS
goto e
}
uv= *_i32(a,uint32(l0)+64)
if uv!=0{goto x
}
uy=Fn18721(m,bH,1024,9135325,737)
a=m.M
uz=m.ExcPending
if uz!=0{goto a
}
bI=uy
y: *_i32(a,uint32(l0)+68)=bI
if bI==0{goto z
}
uD= *_i32(a,uint32(l0)+12)
uE= *_i32(a,uint32(l0)+64)
uF= *_i32(a,uint32(l0)+56)
uG= *_i32(a,uint32(l0)+40)
uH= *_i32(a,uint32(l0)+44)
uI= *_i32(a,uint32(l0)+4)
uJ= *_i32(a,uint32(l0)+48)
I=Fn17984(m)
a=m.M
uK=m.ExcPending
if uK!=0{goto a
}
if I==0{goto b
}
uL= *_i32(a,uint32(l0)+92)
uM=Fn17991(m,I,uL)
a=m.M
uN=m.ExcPending
if uN!=0{goto a
}
if uM!=1{goto b
}
*_i32(a,uint32(b)+80)=uJ
*_i32(a,uint32(b)+76)=0
uO=Fn17992(m,I,b+80,4)
a=m.M
uP=m.ExcPending
if uP!=0{goto a
}
if uO!=1{goto b
}
*_i32(a,uint32(b)+80)=uI
*_i32(a,uint32(b)+76)=1
uQ=Fn17992(m,I,b+80,4)
a=m.M
uR=m.ExcPending
if uR!=0{goto a
}
if uQ!=1{goto b
}
*_i32(a,uint32(b)+80)=uH
*_i32(a,uint32(b)+76)=2
uS=Fn17992(m,I,b+80,4)
a=m.M
uT=m.ExcPending
if uT!=0{goto a
}
if uS!=1{goto b
}
*_i32(a,uint32(b)+80)=uG
*_i32(a,uint32(b)+76)=3
uU=Fn17992(m,I,b+80,4)
a=m.M
uV=m.ExcPending
if uV!=0{goto a
}
if uU!=1{goto b
}
*_i32(a,uint32(b)+80)=uF
lD=4
*_i32(a,uint32(b)+76)=lD
uW=Fn17992(m,I,b+80,lD)
a=m.M
uX=m.ExcPending
if uX!=0{goto a
}
if uW!=1{goto b
}
*_i32(a,uint32(b)+80)=uE
*_i32(a,uint32(b)+76)=5
uY=Fn17992(m,I,b+80,4)
a=m.M
uZ=m.ExcPending
if uZ!=0{goto a
}
if uY!=1{goto b
}
*_i32(a,uint32(b)+80)=uD
*_i32(a,uint32(b)+76)=6
u0=Fn17992(m,I,b+80,4)
a=m.M
u1=m.ExcPending
if u1!=0{goto a
}
if u0!=1{goto b
}
*_i32(a,uint32(b)+76)=7
lE= *_i32(a,uint32(l0)+8)
if lE==0{goto i
}
u2= *_i32(a,uint32(l0)+12)
u3=Fn17992(m,I,lE,u2)
a=m.M
u4=m.ExcPending
if u4!=0{goto a
}
if u3!=1{goto b
}
u5= *_i32(a,uint32(l0)+60)
if u5==0{goto i
}
u6= *_i32(a,uint32(l0)+8)
u7= *_i32(a,uint32(l0)+12)
Fn18832(m,u6,u7)
a=m.M
u8=m.ExcPending
if u8!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
i:u9= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+80)=u9
va=Fn17992(m,I,b+80,4)
a=m.M
vb=m.ExcPending
if vb!=0{goto a
}
if va!=1{goto b
}
lF= *_i32(a,uint32(l0)+16)
if lF!=0{goto A
}
B:vf= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=vf
vg=Fn17992(m,I,b+80,4)
a=m.M
vh=m.ExcPending
if vh!=0{goto a
}
if vg!=1{goto b
}
lG= *_i32(a,uint32(l0)+24)
if lG==0{goto j
}
vi= *_i32(a,uint32(l0)+28)
vj=Fn17992(m,I,lG,vi)
a=m.M
vk=m.ExcPending
if vk!=0{goto a
}
if vj!=1{goto b
}
vl= *_i32(a,uint32(l0)+60)
if vl==0{goto j
}
vm= *_i32(a,uint32(l0)+24)
vn= *_i32(a,uint32(l0)+28)
Fn18832(m,vm,vn)
a=m.M
vo=m.ExcPending
if vo!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
j:vp= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+80)=vp
vq=Fn17992(m,I,b+80,4)
a=m.M
vr=m.ExcPending
if vr!=0{goto a
}
if vq!=1{goto b
}
lH= *_i32(a,uint32(l0)+32)
if lH!=0{goto C
}
D: *_i32(a,uint32(b)+76)=64
vv=Fn17994(m,I,b,b+76)
a=m.M
vw=m.ExcPending
if vw!=0{goto a
}
b:Fn17985(m,I)
a=m.M
vx=m.ExcPending
if vx!=0{goto a
}
Fn18832(m,b- -64,8)
a=m.M
vy=m.ExcPending
if vy!=0{goto a
}
vz= *_i32(a,uint32(l0)+48)
if vz!=0{goto E
}
F:Fn18832(m,b+80,1024)
a=m.M
vJ=m.ExcPending
if vJ!=0{goto a
}
Fn18832(m,b,72)
a=m.M
vK=m.ExcPending
if vK!=0{goto a
}
a0=1
e:m.G0=b+1104
if a0==0{U=V
goto c
}
vL=m.G0
H=vL-3072
m.G0=H
lQ=1
vM= *_i32(a,uint32(l0)+52)
if vM!=lQ{goto G
}
vN= *_i32(a,uint32(l0)+72)
if vN==0{ch=lQ
goto k
}
vO= *_i32(a,uint32(l0)+48)
bK=vO
aI=0
H:qZ=0
lR=base.B2i32(aI!=qZ)
lS=bK
bL=bK
bM=0
ab=qZ
I:if lS==0{goto J
}
cl=0
q0=1
q1=(ab|aI)&4294967295
q2=ab+q0
lT=base.I32_wrap_i64(ab)
lU=bL
bN=0
aJ=cl
K:lV=1024
base.MemoryFill(m,H+lV,int32(0),lV)
lW= *_i32(a,uint32(l0)+64)
lX=lW-1
switch lX{case 0:goto l
case 1:goto L
default:}
m:cm=0
if q1!=cm{aL=0
fZ=cm
goto n
}
lZ=2
if 1<uint32(lX){aL=lZ
fZ=cm
goto n
}
q3=1
*_i64(a,uint32(H)+1072)=q3
bO=1024
l4=2048
l5=H+l4
vP=m.G0
X=vP-l4
m.G0=X
base.MemoryCopy(m,X+bO,H+bO,bO)
a1= -1024
M:bP=1024
a2=X+bP+a1
l6=a2+bP
wm= *_i64(a,uint32(l6))
a3=H+a1
wn= *_i64(a,uint32(a3+bP))
*_i64(a,uint32(l6))=wm^wn
l7=1032
l8=a2+l7
wo= *_i64(a,uint32(l8))
wp= *_i64(a,uint32(a3+l7))
*_i64(a,uint32(l8))=wo^wp
l9=1040
ma=a2+l9
wq= *_i64(a,uint32(ma))
wr= *_i64(a,uint32(a3+l9))
*_i64(a,uint32(ma))=wq^wr
mb=1048
mc=a2+mb
ws= *_i64(a,uint32(mc))
wt= *_i64(a,uint32(a3+mb))
*_i64(a,uint32(mc))=ws^wt
md=a1+32
if md!=0{a1=md
goto M
}
me=1024
base.MemoryCopy(m,X,X+me,me)
bQ=0
N:mf=1024
J=X+mf+bQ
mg=J+56
cn= *_i64(a,uint32(mg))
mh=J+24
q4= *_i64(a,uint32(mh))
c=1
n=8589934590
o=4294967295
co=cn+q4+q4<<(uint(c)%64)&n*(cn&o)
mi=J+120
wu= *_i64(a,uint32(mi))
ae=32
cp=base.I64_rotl(co^wu,ae)
mj=J+88
q5= *_i64(a,uint32(mj))
cq=cp+q5+q5<<(uint(c)%64)&n*(cp&o)
af=40
cr=base.I64_rotl(cq^cn,af)
cs=cr+co+co<<(uint(c)%64)&n*(cr&o)
ag=48
ct=base.I64_rotl(cs^cp,ag)
mk=J+40
cu= *_i64(a,uint32(mk))
ml=J+8
q6= *_i64(a,uint32(ml))
cv=cu+q6+q6<<(uint(c)%64)&n*(cu&o)
mm=J+104
wv= *_i64(a,uint32(mm))
cw=base.I64_rotl(cv^wv,ae)
mn=J+72
q7= *_i64(a,uint32(mn))
cx=cw+q7+q7<<(uint(c)%64)&n*(cw&o)
cy=base.I64_rotl(cx^cu,af)
cz=cy+cv+cv<<(uint(c)%64)&n*(cy&o)
cA=base.I64_rotl(cz^cw,ag)
cB=cA+cx+cx<<(uint(c)%64)&n*(cA&o)
cC=base.I64_rotl(cB^cy,c)
mo=J+32
cD= *_i64(a,uint32(mo))
q8= *_i64(a,uint32(J))
cE=cD+q8+q8<<(uint(c)%64)&n*(cD&o)
mp=J+96
ww= *_i64(a,uint32(mp))
cF=base.I64_rotl(cE^ww,ae)
mq=J- -64
q9= *_i64(a,uint32(mq))
cG=cF+q9+q9<<(uint(c)%64)&n*(cF&o)
cH=base.I64_rotl(cG^cD,af)
cI=cH+cE+cE<<(uint(c)%64)&n*(cH&o)
cJ=cC+cI+cI<<(uint(c)%64)&n*(cC&o)
cK=base.I64_rotl(ct^cJ,ae)
mr=J+48
cL= *_i64(a,uint32(mr))
ms=J+16
ra= *_i64(a,uint32(ms))
cM=cL+ra+ra<<(uint(c)%64)&n*(cL&o)
mt=J+112
wx= *_i64(a,uint32(mt))
cN=base.I64_rotl(cM^wx,ae)
mu=J+80
rb= *_i64(a,uint32(mu))
cO=cN+rb+rb<<(uint(c)%64)&n*(cN&o)
cP=base.I64_rotl(cO^cL,af)
cQ=cP+cM+cM<<(uint(c)%64)&n*(cP&o)
cR=base.I64_rotl(cQ^cN,ag)
cS=cR+cO+cO<<(uint(c)%64)&n*(cR&o)
cT=cK+cS+cS<<(uint(c)%64)&n*(cK&o)
cU=base.I64_rotl(cT^cC,af)
rc=cU+cJ+cJ<<(uint(c)%64)&n*(cU&o)
*_i64(a,uint32(J))=rc
cV=base.I64_rotl(rc^cK,ag)
*_i64(a,uint32(mi))=cV
rd=cV+cT+cT<<(uint(c)%64)&n*(cV&o)
*_i64(a,uint32(mu))=rd
*_i64(a,uint32(mk))=base.I64_rotl(cU^rd,c)
cW=ct+cq+cq<<(uint(c)%64)&n*(ct&o)
cX=base.I64_rotl(cS^cP,c)
cY=cX+cz+cz<<(uint(c)%64)&n*(cX&o)
cZ=base.I64_rotl(cI^cF,ag)
c0=base.I64_rotl(cY^cZ,ae)
c1=cW+c0+c0<<(uint(c)%64)&n*(cW&o)
c2=base.I64_rotl(c1^cX,af)
re=c2+cY+cY<<(uint(c)%64)&n*(c2&o)
c3=base.I64_rotl(re^c0,ag)
*_i64(a,uint32(mp))=c3
*_i64(a,uint32(ml))=re
rf=c3+c1+c1<<(uint(c)%64)&n*(c3&o)
*_i64(a,uint32(mj))=rf
*_i64(a,uint32(mr))=base.I64_rotl(rf^c2,c)
c4=base.I64_rotl(cW^cr,c)
c5=c4+cQ+cQ<<(uint(c)%64)&n*(c4&o)
c6=base.I64_rotl(c5^cA,ae)
c7=cZ+cG+cG<<(uint(c)%64)&n*(cZ&o)
c8=c6+c7+c7<<(uint(c)%64)&n*(c6&o)
c9=base.I64_rotl(c8^c4,af)
rg=c9+c5+c5<<(uint(c)%64)&n*(c9&o)
da=base.I64_rotl(rg^c6,ag)
*_i64(a,uint32(mm))=da
*_i64(a,uint32(ms))=rg
rh=da+c8+c8<<(uint(c)%64)&n*(da&o)
*_i64(a,uint32(mq))=rh
*_i64(a,uint32(mg))=base.I64_rotl(rh^c9,c)
db=base.I64_rotl(c7^cH,c)
dc=cs+db+db<<(uint(c)%64)&n*(cs&o)
dd=base.I64_rotl(dc^cR,ae)
de=dd+cB+cB<<(uint(c)%64)&n*(dd&o)
df=base.I64_rotl(de^db,af)
ri=df+dc+dc<<(uint(c)%64)&n*(df&o)
dg=base.I64_rotl(ri^dd,ag)
*_i64(a,uint32(mt))=dg
*_i64(a,uint32(mh))=ri
rj=de+dg+de<<(uint(c)%64)&n*(dg&o)
*_i64(a,uint32(mn))=rj
*_i64(a,uint32(mo))=base.I64_rotl(df^rj,c)
mv=bQ+128
if mv!=mf{bQ=mv
goto N
}
bR=0
O:K=X+1024+bR
mw=K+392
dh= *_i64(a,uint32(mw))
mx=K+136
rk= *_i64(a,uint32(mx))
d=1
p=8589934590
q=4294967295
di=dh+rk+rk<<(uint(d)%64)&p*(dh&q)
my=K+904
wy= *_i64(a,uint32(my))
ah=32
dj=base.I64_rotl(di^wy,ah)
mz=K+648
rl= *_i64(a,uint32(mz))
dk=dj+rl+rl<<(uint(d)%64)&p*(dj&q)
ai=40
dl=base.I64_rotl(dk^dh,ai)
dm=dl+di+di<<(uint(d)%64)&p*(dl&q)
aj=48
dn=base.I64_rotl(dm^dj,aj)
mA=K+264
do= *_i64(a,uint32(mA))
mB=K+8
rm= *_i64(a,uint32(mB))
dp=do+rm+rm<<(uint(d)%64)&p*(do&q)
mC=K+776
wz= *_i64(a,uint32(mC))
dq=base.I64_rotl(dp^wz,ah)
mD=K+520
rn= *_i64(a,uint32(mD))
dr=dq+rn+rn<<(uint(d)%64)&p*(dq&q)
ds=base.I64_rotl(dr^do,ai)
dt=ds+dp+dp<<(uint(d)%64)&p*(ds&q)
du=base.I64_rotl(dt^dq,aj)
dv=du+dr+dr<<(uint(d)%64)&p*(du&q)
dw=base.I64_rotl(dv^ds,d)
mE=K+256
dx= *_i64(a,uint32(mE))
ro= *_i64(a,uint32(K))
dy=dx+ro+ro<<(uint(d)%64)&p*(dx&q)
mF=K+768
wA= *_i64(a,uint32(mF))
dz=base.I64_rotl(dy^wA,ah)
mG=K+512
rp= *_i64(a,uint32(mG))
dA=dz+rp+rp<<(uint(d)%64)&p*(dz&q)
dB=base.I64_rotl(dA^dx,ai)
dC=dB+dy+dy<<(uint(d)%64)&p*(dB&q)
dD=dw+dC+dC<<(uint(d)%64)&p*(dw&q)
dE=base.I64_rotl(dn^dD,ah)
mH=K+384
dF= *_i64(a,uint32(mH))
mI=128
mJ=K+mI
rq= *_i64(a,uint32(mJ))
dG=dF+rq+rq<<(uint(d)%64)&p*(dF&q)
mK=K+896
wB= *_i64(a,uint32(mK))
dH=base.I64_rotl(dG^wB,ah)
mL=K+640
rr= *_i64(a,uint32(mL))
dI=dH+rr+rr<<(uint(d)%64)&p*(dH&q)
dJ=base.I64_rotl(dI^dF,ai)
dK=dJ+dG+dG<<(uint(d)%64)&p*(dJ&q)
dL=base.I64_rotl(dK^dH,aj)
dM=dL+dI+dI<<(uint(d)%64)&p*(dL&q)
dN=dE+dM+dM<<(uint(d)%64)&p*(dE&q)
dO=base.I64_rotl(dN^dw,ai)
rs=dO+dD+dD<<(uint(d)%64)&p*(dO&q)
*_i64(a,uint32(K))=rs
dP=base.I64_rotl(rs^dE,aj)
*_i64(a,uint32(my))=dP
rt=dP+dN+dN<<(uint(d)%64)&p*(dP&q)
*_i64(a,uint32(mL))=rt
*_i64(a,uint32(mA))=base.I64_rotl(dO^rt,d)
dQ=dn+dk+dk<<(uint(d)%64)&p*(dn&q)
dR=base.I64_rotl(dM^dJ,d)
dS=dR+dt+dt<<(uint(d)%64)&p*(dR&q)
dT=base.I64_rotl(dC^dz,aj)
dU=base.I64_rotl(dS^dT,ah)
dV=dQ+dU+dU<<(uint(d)%64)&p*(dQ&q)
dW=base.I64_rotl(dV^dR,ai)
ru=dW+dS+dS<<(uint(d)%64)&p*(dW&q)
dX=base.I64_rotl(ru^dU,aj)
*_i64(a,uint32(mF))=dX
*_i64(a,uint32(mB))=ru
rv=dX+dV+dV<<(uint(d)%64)&p*(dX&q)
*_i64(a,uint32(mz))=rv
*_i64(a,uint32(mH))=base.I64_rotl(rv^dW,d)
dY=base.I64_rotl(dQ^dl,d)
dZ=dY+dK+dK<<(uint(d)%64)&p*(dY&q)
d0=base.I64_rotl(dZ^du,ah)
d1=dT+dA+dA<<(uint(d)%64)&p*(dT&q)
d2=d0+d1+d1<<(uint(d)%64)&p*(d0&q)
d3=base.I64_rotl(d2^dY,ai)
rw=d3+dZ+dZ<<(uint(d)%64)&p*(d3&q)
d4=base.I64_rotl(rw^d0,aj)
*_i64(a,uint32(mC))=d4
*_i64(a,uint32(mJ))=rw
rx=d4+d2+d2<<(uint(d)%64)&p*(d4&q)
*_i64(a,uint32(mG))=rx
*_i64(a,uint32(mw))=base.I64_rotl(rx^d3,d)
d5=base.I64_rotl(d1^dB,d)
d6=dm+d5+d5<<(uint(d)%64)&p*(dm&q)
d7=base.I64_rotl(d6^dL,ah)
d8=d7+dv+dv<<(uint(d)%64)&p*(d7&q)
d9=base.I64_rotl(d8^d5,ai)
ry=d9+d6+d6<<(uint(d)%64)&p*(d9&q)
ea=base.I64_rotl(ry^d7,aj)
*_i64(a,uint32(mK))=ea
*_i64(a,uint32(mx))=ry
rz=d8+ea+d8<<(uint(d)%64)&p*(ea&q)
*_i64(a,uint32(mD))=rz
*_i64(a,uint32(mE))=base.I64_rotl(d9^rz,d)
mM=bR+16
if mM!=mI{bR=mM
goto O
}
base.MemoryCopy(m,l5,X,int32(1024))
a4= -1024
P:a5=a4+l5
bS=1024
mN=a5+bS
wC= *_i64(a,uint32(mN))
a6=X+bS+a4
wD= *_i64(a,uint32(a6+bS))
*_i64(a,uint32(mN))=wC^wD
mO=1032
mP=a5+mO
wE= *_i64(a,uint32(mP))
wF= *_i64(a,uint32(a6+mO))
*_i64(a,uint32(mP))=wE^wF
mQ=1040
mR=a5+mQ
wG= *_i64(a,uint32(mR))
wH= *_i64(a,uint32(a6+mQ))
*_i64(a,uint32(mR))=wG^wH
mS=1048
mT=a5+mS
wI= *_i64(a,uint32(mT))
wJ= *_i64(a,uint32(a6+mS))
*_i64(a,uint32(mT))=wI^wJ
mU=a4+32
if mU!=0{a4=mU
goto P
}
m.G0=X+2048
mV=2048
bT=H+mV
vQ=m.G0
Y=vQ-mV
m.G0=Y
mW=1024
base.MemoryCopy(m,Y+mW,bT,mW)
a7= -1024
Q:bU=1024
a8=Y+bU+a7
mX=a8+bU
wK= *_i64(a,uint32(mX))
a9=H+a7
wL= *_i64(a,uint32(a9+bU))
*_i64(a,uint32(mX))=wK^wL
mY=1032
mZ=a8+mY
wM= *_i64(a,uint32(mZ))
wN= *_i64(a,uint32(a9+mY))
*_i64(a,uint32(mZ))=wM^wN
m0=1040
m1=a8+m0
wO= *_i64(a,uint32(m1))
wP= *_i64(a,uint32(a9+m0))
*_i64(a,uint32(m1))=wO^wP
m2=1048
m3=a8+m2
wQ= *_i64(a,uint32(m3))
wR= *_i64(a,uint32(a9+m2))
*_i64(a,uint32(m3))=wQ^wR
m4=a7+32
if m4!=0{a7=m4
goto Q
}
m5=1024
base.MemoryCopy(m,Y,Y+m5,m5)
bV=0
R:m6=1024
L=Y+m6+bV
m7=L+56
eb= *_i64(a,uint32(m7))
m8=L+24
rA= *_i64(a,uint32(m8))
e=1
r=8589934590
s=4294967295
ec=eb+rA+rA<<(uint(e)%64)&r*(eb&s)
m9=L+120
wS= *_i64(a,uint32(m9))
ak=32
ed=base.I64_rotl(ec^wS,ak)
na=L+88
rB= *_i64(a,uint32(na))
ee=ed+rB+rB<<(uint(e)%64)&r*(ed&s)
al=40
ef=base.I64_rotl(ee^eb,al)
eg=ef+ec+ec<<(uint(e)%64)&r*(ef&s)
am=48
eh=base.I64_rotl(eg^ed,am)
nb=L+40
ei= *_i64(a,uint32(nb))
nc=L+8
rC= *_i64(a,uint32(nc))
ej=ei+rC+rC<<(uint(e)%64)&r*(ei&s)
nd=L+104
wT= *_i64(a,uint32(nd))
ek=base.I64_rotl(ej^wT,ak)
ne=L+72
rD= *_i64(a,uint32(ne))
el=ek+rD+rD<<(uint(e)%64)&r*(ek&s)
em=base.I64_rotl(el^ei,al)
en=em+ej+ej<<(uint(e)%64)&r*(em&s)
eo=base.I64_rotl(en^ek,am)
ep=eo+el+el<<(uint(e)%64)&r*(eo&s)
eq=base.I64_rotl(ep^em,e)
nf=L+32
er= *_i64(a,uint32(nf))
rE= *_i64(a,uint32(L))
es=er+rE+rE<<(uint(e)%64)&r*(er&s)
ng=L+96
wU= *_i64(a,uint32(ng))
et=base.I64_rotl(es^wU,ak)
nh=L- -64
rF= *_i64(a,uint32(nh))
eu=et+rF+rF<<(uint(e)%64)&r*(et&s)
ev=base.I64_rotl(eu^er,al)
ew=ev+es+es<<(uint(e)%64)&r*(ev&s)
ex=eq+ew+ew<<(uint(e)%64)&r*(eq&s)
ey=base.I64_rotl(eh^ex,ak)
ni=L+48
ez= *_i64(a,uint32(ni))
nj=L+16
rG= *_i64(a,uint32(nj))
eA=ez+rG+rG<<(uint(e)%64)&r*(ez&s)
nk=L+112
wV= *_i64(a,uint32(nk))
eB=base.I64_rotl(eA^wV,ak)
nl=L+80
rH= *_i64(a,uint32(nl))
eC=eB+rH+rH<<(uint(e)%64)&r*(eB&s)
eD=base.I64_rotl(eC^ez,al)
eE=eD+eA+eA<<(uint(e)%64)&r*(eD&s)
eF=base.I64_rotl(eE^eB,am)
eG=eF+eC+eC<<(uint(e)%64)&r*(eF&s)
eH=ey+eG+eG<<(uint(e)%64)&r*(ey&s)
eI=base.I64_rotl(eH^eq,al)
rI=eI+ex+ex<<(uint(e)%64)&r*(eI&s)
*_i64(a,uint32(L))=rI
eJ=base.I64_rotl(rI^ey,am)
*_i64(a,uint32(m9))=eJ
rJ=eJ+eH+eH<<(uint(e)%64)&r*(eJ&s)
*_i64(a,uint32(nl))=rJ
*_i64(a,uint32(nb))=base.I64_rotl(eI^rJ,e)
eK=eh+ee+ee<<(uint(e)%64)&r*(eh&s)
eL=base.I64_rotl(eG^eD,e)
eM=eL+en+en<<(uint(e)%64)&r*(eL&s)
eN=base.I64_rotl(ew^et,am)
eO=base.I64_rotl(eM^eN,ak)
eP=eK+eO+eO<<(uint(e)%64)&r*(eK&s)
eQ=base.I64_rotl(eP^eL,al)
rK=eQ+eM+eM<<(uint(e)%64)&r*(eQ&s)
eR=base.I64_rotl(rK^eO,am)
*_i64(a,uint32(ng))=eR
*_i64(a,uint32(nc))=rK
rL=eR+eP+eP<<(uint(e)%64)&r*(eR&s)
*_i64(a,uint32(na))=rL
*_i64(a,uint32(ni))=base.I64_rotl(rL^eQ,e)
eS=base.I64_rotl(eK^ef,e)
eT=eS+eE+eE<<(uint(e)%64)&r*(eS&s)
eU=base.I64_rotl(eT^eo,ak)
eV=eN+eu+eu<<(uint(e)%64)&r*(eN&s)
eW=eU+eV+eV<<(uint(e)%64)&r*(eU&s)
eX=base.I64_rotl(eW^eS,al)
rM=eX+eT+eT<<(uint(e)%64)&r*(eX&s)
eY=base.I64_rotl(rM^eU,am)
*_i64(a,uint32(nd))=eY
*_i64(a,uint32(nj))=rM
rN=eY+eW+eW<<(uint(e)%64)&r*(eY&s)
*_i64(a,uint32(nh))=rN
*_i64(a,uint32(m7))=base.I64_rotl(rN^eX,e)
eZ=base.I64_rotl(eV^ev,e)
e0=eg+eZ+eZ<<(uint(e)%64)&r*(eg&s)
e1=base.I64_rotl(e0^eF,ak)
e2=e1+ep+ep<<(uint(e)%64)&r*(e1&s)
e3=base.I64_rotl(e2^eZ,al)
rO=e3+e0+e0<<(uint(e)%64)&r*(e3&s)
e4=base.I64_rotl(rO^e1,am)
*_i64(a,uint32(nk))=e4
*_i64(a,uint32(m8))=rO
rP=e2+e4+e2<<(uint(e)%64)&r*(e4&s)
*_i64(a,uint32(ne))=rP
*_i64(a,uint32(nf))=base.I64_rotl(e3^rP,e)
nm=bV+128
if nm!=m6{bV=nm
goto R
}
bW=0
S:N=Y+1024+bW
nn=N+392
e5= *_i64(a,uint32(nn))
no=N+136
rQ= *_i64(a,uint32(no))
f=1
t=8589934590
u=4294967295
e6=e5+rQ+rQ<<(uint(f)%64)&t*(e5&u)
np=N+904
wW= *_i64(a,uint32(np))
an=32
e7=base.I64_rotl(e6^wW,an)
nq=N+648
rR= *_i64(a,uint32(nq))
e8=e7+rR+rR<<(uint(f)%64)&t*(e7&u)
ao=40
e9=base.I64_rotl(e8^e5,ao)
fa=e9+e6+e6<<(uint(f)%64)&t*(e9&u)
ap=48
fb=base.I64_rotl(fa^e7,ap)
nr=N+264
fc= *_i64(a,uint32(nr))
ns=N+8
rS= *_i64(a,uint32(ns))
fd=fc+rS+rS<<(uint(f)%64)&t*(fc&u)
nt=N+776
wX= *_i64(a,uint32(nt))
fe=base.I64_rotl(fd^wX,an)
nu=N+520
rT= *_i64(a,uint32(nu))
ff=fe+rT+rT<<(uint(f)%64)&t*(fe&u)
fg=base.I64_rotl(ff^fc,ao)
fh=fg+fd+fd<<(uint(f)%64)&t*(fg&u)
fi=base.I64_rotl(fh^fe,ap)
fj=fi+ff+ff<<(uint(f)%64)&t*(fi&u)
fk=base.I64_rotl(fj^fg,f)
nv=N+256
fl= *_i64(a,uint32(nv))
rU= *_i64(a,uint32(N))
fm=fl+rU+rU<<(uint(f)%64)&t*(fl&u)
nw=N+768
wY= *_i64(a,uint32(nw))
fn=base.I64_rotl(fm^wY,an)
nx=N+512
rV= *_i64(a,uint32(nx))
fo=fn+rV+rV<<(uint(f)%64)&t*(fn&u)
fp=base.I64_rotl(fo^fl,ao)
fq=fp+fm+fm<<(uint(f)%64)&t*(fp&u)
fr=fk+fq+fq<<(uint(f)%64)&t*(fk&u)
fs=base.I64_rotl(fb^fr,an)
ny=N+384
ft= *_i64(a,uint32(ny))
nz=128
nA=N+nz
rW= *_i64(a,uint32(nA))
fu=ft+rW+rW<<(uint(f)%64)&t*(ft&u)
nB=N+896
wZ= *_i64(a,uint32(nB))
fv=base.I64_rotl(fu^wZ,an)
nC=N+640
rX= *_i64(a,uint32(nC))
fw=fv+rX+rX<<(uint(f)%64)&t*(fv&u)
fx=base.I64_rotl(fw^ft,ao)
fy=fx+fu+fu<<(uint(f)%64)&t*(fx&u)
fz=base.I64_rotl(fy^fv,ap)
fA=fz+fw+fw<<(uint(f)%64)&t*(fz&u)
fB=fs+fA+fA<<(uint(f)%64)&t*(fs&u)
fC=base.I64_rotl(fB^fk,ao)
rY=fC+fr+fr<<(uint(f)%64)&t*(fC&u)
*_i64(a,uint32(N))=rY
fD=base.I64_rotl(rY^fs,ap)
*_i64(a,uint32(np))=fD
rZ=fD+fB+fB<<(uint(f)%64)&t*(fD&u)
*_i64(a,uint32(nC))=rZ
*_i64(a,uint32(nr))=base.I64_rotl(fC^rZ,f)
fE=fb+e8+e8<<(uint(f)%64)&t*(fb&u)
fF=base.I64_rotl(fA^fx,f)
fG=fF+fh+fh<<(uint(f)%64)&t*(fF&u)
fH=base.I64_rotl(fq^fn,ap)
fI=base.I64_rotl(fG^fH,an)
fJ=fE+fI+fI<<(uint(f)%64)&t*(fE&u)
fK=base.I64_rotl(fJ^fF,ao)
r0=fK+fG+fG<<(uint(f)%64)&t*(fK&u)
fL=base.I64_rotl(r0^fI,ap)
*_i64(a,uint32(nw))=fL
*_i64(a,uint32(ns))=r0
r1=fL+fJ+fJ<<(uint(f)%64)&t*(fL&u)
*_i64(a,uint32(nq))=r1
*_i64(a,uint32(ny))=base.I64_rotl(r1^fK,f)
fM=base.I64_rotl(fE^e9,f)
fN=fM+fy+fy<<(uint(f)%64)&t*(fM&u)
fO=base.I64_rotl(fN^fi,an)
fP=fH+fo+fo<<(uint(f)%64)&t*(fH&u)
fQ=fO+fP+fP<<(uint(f)%64)&t*(fO&u)
fR=base.I64_rotl(fQ^fM,ao)
r2=fR+fN+fN<<(uint(f)%64)&t*(fR&u)
fS=base.I64_rotl(r2^fO,ap)
*_i64(a,uint32(nt))=fS
*_i64(a,uint32(nA))=r2
r3=fS+fQ+fQ<<(uint(f)%64)&t*(fS&u)
*_i64(a,uint32(nx))=r3
*_i64(a,uint32(nn))=base.I64_rotl(r3^fR,f)
fT=base.I64_rotl(fP^fp,f)
fU=fa+fT+fT<<(uint(f)%64)&t*(fa&u)
fV=base.I64_rotl(fU^fz,an)
fW=fV+fj+fj<<(uint(f)%64)&t*(fV&u)
fX=base.I64_rotl(fW^fT,ao)
r4=fX+fU+fU<<(uint(f)%64)&t*(fX&u)
fY=base.I64_rotl(r4^fV,ap)
*_i64(a,uint32(nB))=fY
*_i64(a,uint32(no))=r4
r5=fW+fY+fW<<(uint(f)%64)&t*(fY&u)
*_i64(a,uint32(nu))=r5
*_i64(a,uint32(nv))=base.I64_rotl(fX^r5,f)
nD=bW+16
if nD!=nz{bW=nD
goto S
}
base.MemoryCopy(m,bT,Y,int32(1024))
ba= -1024
T:bb=ba+bT
bX=1024
nE=bb+bX
w0= *_i64(a,uint32(nE))
bc=Y+bX+ba
w1= *_i64(a,uint32(bc+bX))
*_i64(a,uint32(nE))=w0^w1
nF=1032
nG=bb+nF
w2= *_i64(a,uint32(nG))
w3= *_i64(a,uint32(bc+nF))
*_i64(a,uint32(nG))=w2^w3
nH=1040
nI=bb+nH
w4= *_i64(a,uint32(nI))
w5= *_i64(a,uint32(bc+nH))
*_i64(a,uint32(nI))=w4^w5
nJ=1048
nK=bb+nJ
w6= *_i64(a,uint32(nK))
w7= *_i64(a,uint32(bc+nJ))
*_i64(a,uint32(nK))=w6^w7
nL=ba+32
if nL!=0{ba=nL
goto T
}
m.G0=Y+2048
aL=lZ
fZ=q3
n:bd= *_i32(a,uint32(l0)+80)
if uint32(aL)<uint32(bd){goto U
}
aO=lU
V:tK=aJ+1
if uint64(tK)<uint64(base.I64_extend_i32_u(aO)){lU=aO
bN=bN+1
aJ=tK
goto K
}
cg=aO
ls=q2
qH=aO
W:if ls!=4{lS=qH
bL=cg
bM=bM+1
ab=ls
goto I
}
tL=aI+1
yr=int64(*_u32(a,uint32(l0)+72))
if uint64(tL)<uint64(yr){bK=cg
aI=tL
goto H
}
ch=1
k:m.G0=H+3072
if ch==0{U=V
goto c
}
v2=m.G0
ad=v2-2048
m.G0=ad
if l0==0{goto f
}
ci=1024
qI= *_i32(a,uint32(l0)+68)
qJ= *_i32(a,uint32(l0)+84)
qK=qJ<<10
base.MemoryCopy(m,ad+ci,qI+qK-ci,ci)
qL= *_i32(a,uint32(l0)+48)
if 2<=uint32(qL){goto X
}
Y:ck=1024
base.MemoryCopy(m,ad,ad+ck,ck)
v3= *_i32(a,uint32(l0)+92)
v4= *_i32(a,uint32(l0)+4)
Fn21529(m,v3,l1,v4,ad,ck)
a=m.M
v5=m.ExcPending
if v5!=0{goto a
}
qW=1024
Fn18832(m,ad+qW,qW)
a=m.M
v6=m.ExcPending
if v6!=0{goto a
}
Fn18832(m,ad,1024)
a=m.M
v7=m.ExcPending
if v7!=0{goto a
}
v8= *_i32(a,uint32(l0)+76)
qX=v8<<10
qY= *_i32(a,uint32(l0)+68)
v9= *_i32(a,uint32(l0)+64)
if v9!=0{goto Z
}
Fn18831(m,qY,qX,9135325,784)
a=m.M
wb=m.ExcPending
if wb!=0{goto a
}
f:m.G0=ad+2048
U=1
goto c
p:t4= *_i32(a,uint32(l0)+20)
if t4!=0{goto r
}
goto q
s:t9= *_i32(a,uint32(aK)+12)
if t9!=0{goto aa
}
ud=m.G0
aR=ud-16
m.G0=aR
if uint32(l2)<=3{goto ab
}
*_i32(a,uint32(l0)+4)=l2
lx=1
ac:m.G0=aR+16
if lx==0{U=V
goto c
}
goto t
aa:Fn17928(m)
a=m.M
ua=m.ExcPending
if ua!=0{goto a
}
Fn17929(m,9135325,1051,8877783)
a=m.M
ub=m.ExcPending
if ub!=0{goto a
}
lw=0
Fn17930(m,57,106,lw,lw)
a=m.M
uc=m.ExcPending
if uc!=0{goto a
}
U=V
goto c
ab:Fn17928(m)
a=m.M
ue=m.ExcPending
if ue!=0{goto a
}
Fn17929(m,9135325,1226,8823739)
a=m.M
uf=m.ExcPending
if uf!=0{goto a
}
*_i32(a,uint32(aR))=4
Fn17930(m,57,217,8447390,aR)
a=m.M
ug=m.ExcPending
if ug!=0{goto a
}
lx=0
goto ac
u:Fn17928(m)
a=m.M
ui=m.ExcPending
if ui!=0{goto a
}
Fn17929(m,9135325,1064,8877783)
a=m.M
uj=m.ExcPending
if uj!=0{goto a
}
Fn17930(m,57,125,8922761,0)
a=m.M
uk=m.ExcPending
if uk!=0{goto a
}
U=V
goto c
v:Fn17928(m)
a=m.M
um=m.ExcPending
if um!=0{goto a
}
Fn17929(m,9135325,1070,8877783)
a=m.M
un=m.ExcPending
if un!=0{goto a
}
uo= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(aK))=uo
Fn17930(m,57,234,8408502,aK)
a=m.M
up=m.ExcPending
if up!=0{goto a
}
U=V
goto c
w:Fn17928(m)
a=m.M
uq=m.ExcPending
if uq!=0{goto a
}
Fn17929(m,9135325,1091,8877783)
a=m.M
ur=m.ExcPending
if ur!=0{goto a
}
Fn17930(m,57,235,8589756,0)
a=m.M
us=m.ExcPending
if us!=0{goto a
}
U=V
goto c
x:uw=Fn18721(m,bH,1024,9135325,735)
a=m.M
ux=m.ExcPending
if ux!=0{goto a
}
bI=uw
goto y
z:Fn17928(m)
a=m.M
uA=m.ExcPending
if uA!=0{goto a
}
Fn17929(m,9135325,740,8872486)
a=m.M
uB=m.ExcPending
if uB!=0{goto a
}
lC=0
Fn17930(m,57,235,8402616,lC)
a=m.M
uC=m.ExcPending
if uC!=0{goto a
}
a0=lC
goto e
A:vc= *_i32(a,uint32(l0)+20)
vd=Fn17992(m,I,lF,vc)
a=m.M
ve=m.ExcPending
if ve!=0{goto a
}
if vd!=1{goto b
}
goto B
C:vs= *_i32(a,uint32(l0)+36)
vt=Fn17992(m,I,lH,vs)
a=m.M
vu=m.ExcPending
if vu!=0{goto a
}
if vt!=1{goto b
}
goto D
E:lI=0
aT=lI
bJ=lI
ad: *_i32(a,uint32(b)+68)=bJ
*_i32(a,uint32(b)+64)=0
vA= *_i32(a,uint32(l0)+92)
Fn21529(m,vA,b+80,1024,b,72)
a=m.M
vB=m.ExcPending
if vB!=0{goto a
}
vC= *_i32(a,uint32(l0)+68)
vD= *_i32(a,uint32(l0)+84)
aU= -1024
ae:aV=aU+(vC+vD*aT)
lJ=1024
aW=b+80+aU
wc= *_i64(a,uint32(aW+lJ))
*_i64(a,uint32(aV+lJ))=wc
lK=1032
wd= *_i64(a,uint32(aW+lK))
*_i64(a,uint32(aV+lK))=wd
lL=1040
we= *_i64(a,uint32(aW+lL))
*_i64(a,uint32(aV+lL))=we
lM=1048
wf= *_i64(a,uint32(aW+lM))
*_i64(a,uint32(aV+lM))=wf
lN=aU+32
if lN!=0{aU=lN
goto ae
}
*_i32(a,uint32(b)+64)=1
vE= *_i32(a,uint32(l0)+92)
Fn21529(m,vE,b+80,1024,b,72)
a=m.M
vF=m.ExcPending
if vF!=0{goto a
}
vG= *_i32(a,uint32(l0)+68)
vH= *_i32(a,uint32(l0)+84)
aX= -1024
af:aY=aX+(vG+vH*aT)
aZ=b+80+aX
wg= *_i64(a,uint32(aZ+1024))
*_i64(a,uint32(aY+2048))=wg
wh= *_i64(a,uint32(aZ+1032))
*_i64(a,uint32(aY+2056))=wh
wi= *_i64(a,uint32(aZ+1040))
*_i64(a,uint32(aY+2064))=wi
wj= *_i64(a,uint32(aZ+1048))
*_i64(a,uint32(aY+2072))=wj
lO=aX+32
if lO!=0{aX=lO
goto af
}
lP=bJ+1
vI= *_i32(a,uint32(l0)+48)
if uint32(lP)<uint32(vI){aT=aT+1024
bJ=lP
goto ad
}
goto F
G:ch=0
goto k
J:cg=bL
ls=ab+1
qH=0
goto W
l:lY=0
base.MemoryFill(m,H,lY,int32(1024))
base.MemoryFill(m,H+1072,lY,int32(976))
*_i64(a,uint32(H)+1040)=ab
*_i64(a,uint32(H)+1032)=aJ
*_i64(a,uint32(H)+1024)=aI
*_i64(a,uint32(H)+1064)=base.I64_extend_i32_u(lW)
wk=int64(*_u32(a,uint32(l0)+76))
*_i64(a,uint32(H)+1048)=wk
wl=int64(*_u32(a,uint32(l0)+72))
*_i64(a,uint32(H)+1056)=wl
goto m
L:if base.B2i32(aI!=cl)|base.B2i32(uint64(q0)<uint64(ab))!=0{goto m
}
goto l
U:be= *_i32(a,uint32(l0)+84)
nM=bd*lT+aL+be*base.I32_wrap_i64(aJ)
vR=base.I32_rem_u_s(nM,be)
if vR!=0{goto ag
}
nN=be-1
ah:nO=bd*bM+be*bN
ac=aL
nP=nN+nM
bf=bd
bY=(nO+aL)<<10
bE=fZ
ai:nQ=ac+nO
nR=1
aN= *_i32(a,uint32(l0)+84)
vS=base.I32_rem_u_s(nQ,aN)
if vS==nR{goto aj
}
bg=nP
ak:vT= *_i32(a,uint32(l0)+64)
switch vT-1{case 0:goto o
case 1:goto al
default:}
am:vW= *_i32(a,uint32(l0)+68)
ta=bE
pB=vW+bg<<10
an:tb= *_i64(a,uint32(pB))
vX= *_i32(a,uint32(l0)+48)
vY=base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(tb)>>32)),vX)
if q1==0{goto ao
}
bF=base.I64_extend_i32_u(vY)
ap:if lR==0{goto aq
}
if aJ==bF{goto ar
}
pD=aN-base.B2i32(ac==0)
as:pE=pD-bf
if ab==3{aM=pE
aQ=0
goto d
}
aM=pE
aQ=base.I64_extend_i32_u(bf*base.I32_wrap_i64(q2))
d:b9= *_i32(a,uint32(l0)+68)
ca=10
tc=tb&4294967295
td=32
xU=base.I64_rem_u_s(aQ+base.I64_extend_i32_u(aM-1)-int64(uint64(base.I64_extend_i32_u(aM)*int64(uint64(tc*tc)>>(uint(td)%64)))>>(uint(td)%64)),base.I64_extend_i32_u(aN))
cb=b9+bY
vZ= *_i32(a,uint32(l0)+56)
v0=m.G0
W=v0-2048
m.G0=W
pF=1024
base.MemoryCopy(m,W+pF,b9+aN*base.I32_wrap_i64(bF)<<(uint(ca)%32)+base.I32_wrap_i64(xU)<<(uint(ca)%32),pF)
bt= -1024
at:cc=1024
bu=W+cc+bt
pG=bu+cc
xV= *_i64(a,uint32(pG))
bv=b9+bg<<(uint(ca)%32)+bt
xW= *_i64(a,uint32(bv+cc))
*_i64(a,uint32(pG))=xV^xW
pH=1032
pI=bu+pH
xX= *_i64(a,uint32(pI))
xY= *_i64(a,uint32(bv+pH))
*_i64(a,uint32(pI))=xX^xY
pJ=1040
pK=bu+pJ
xZ= *_i64(a,uint32(pK))
x0= *_i64(a,uint32(bv+pJ))
*_i64(a,uint32(pK))=xZ^x0
pL=1048
pM=bu+pL
x1= *_i64(a,uint32(pM))
x2= *_i64(a,uint32(bv+pL))
*_i64(a,uint32(pM))=x1^x2
pN=bt+32
if pN!=0{bt=pN
goto at
}
pO=1024
base.MemoryCopy(m,W,W+pO,pO)
if base.B2i32(vZ!=16)&lR!=0{goto au
}
av:cd=0
aw:pY=1024
S=W+pY+cd
pZ=S+56
jE= *_i64(a,uint32(pZ))
p0=S+24
te= *_i64(a,uint32(p0))
k=1
D=8589934590
E=4294967295
jF=jE+te+te<<(uint(k)%64)&D*(jE&E)
p1=S+120
yb= *_i64(a,uint32(p1))
aC=32
jG=base.I64_rotl(jF^yb,aC)
p2=S+88
tf= *_i64(a,uint32(p2))
jH=jG+tf+tf<<(uint(k)%64)&D*(jG&E)
aD=40
jI=base.I64_rotl(jH^jE,aD)
jJ=jI+jF+jF<<(uint(k)%64)&D*(jI&E)
aE=48
jK=base.I64_rotl(jJ^jG,aE)
p3=S+40
jL= *_i64(a,uint32(p3))
p4=S+8
tg= *_i64(a,uint32(p4))
jM=jL+tg+tg<<(uint(k)%64)&D*(jL&E)
p5=S+104
yc= *_i64(a,uint32(p5))
jN=base.I64_rotl(jM^yc,aC)
p6=S+72
th= *_i64(a,uint32(p6))
jO=jN+th+th<<(uint(k)%64)&D*(jN&E)
jP=base.I64_rotl(jO^jL,aD)
jQ=jP+jM+jM<<(uint(k)%64)&D*(jP&E)
jR=base.I64_rotl(jQ^jN,aE)
jS=jR+jO+jO<<(uint(k)%64)&D*(jR&E)
jT=base.I64_rotl(jS^jP,k)
p7=S+32
jU= *_i64(a,uint32(p7))
ti= *_i64(a,uint32(S))
jV=jU+ti+ti<<(uint(k)%64)&D*(jU&E)
p8=S+96
yd= *_i64(a,uint32(p8))
jW=base.I64_rotl(jV^yd,aC)
p9=S- -64
tj= *_i64(a,uint32(p9))
jX=jW+tj+tj<<(uint(k)%64)&D*(jW&E)
jY=base.I64_rotl(jX^jU,aD)
jZ=jY+jV+jV<<(uint(k)%64)&D*(jY&E)
j0=jT+jZ+jZ<<(uint(k)%64)&D*(jT&E)
j1=base.I64_rotl(jK^j0,aC)
qa=S+48
j2= *_i64(a,uint32(qa))
qb=S+16
tk= *_i64(a,uint32(qb))
j3=j2+tk+tk<<(uint(k)%64)&D*(j2&E)
qc=S+112
ye= *_i64(a,uint32(qc))
j4=base.I64_rotl(j3^ye,aC)
qd=S+80
tl= *_i64(a,uint32(qd))
j5=j4+tl+tl<<(uint(k)%64)&D*(j4&E)
j6=base.I64_rotl(j5^j2,aD)
j7=j6+j3+j3<<(uint(k)%64)&D*(j6&E)
j8=base.I64_rotl(j7^j4,aE)
j9=j8+j5+j5<<(uint(k)%64)&D*(j8&E)
ka=j1+j9+j9<<(uint(k)%64)&D*(j1&E)
kb=base.I64_rotl(ka^jT,aD)
tm=kb+j0+j0<<(uint(k)%64)&D*(kb&E)
*_i64(a,uint32(S))=tm
kc=base.I64_rotl(tm^j1,aE)
*_i64(a,uint32(p1))=kc
tn=kc+ka+ka<<(uint(k)%64)&D*(kc&E)
*_i64(a,uint32(qd))=tn
*_i64(a,uint32(p3))=base.I64_rotl(kb^tn,k)
kd=jK+jH+jH<<(uint(k)%64)&D*(jK&E)
ke=base.I64_rotl(j9^j6,k)
kf=ke+jQ+jQ<<(uint(k)%64)&D*(ke&E)
kg=base.I64_rotl(jZ^jW,aE)
kh=base.I64_rotl(kf^kg,aC)
ki=kd+kh+kh<<(uint(k)%64)&D*(kd&E)
kj=base.I64_rotl(ki^ke,aD)
to=kj+kf+kf<<(uint(k)%64)&D*(kj&E)
kk=base.I64_rotl(to^kh,aE)
*_i64(a,uint32(p8))=kk
*_i64(a,uint32(p4))=to
tp=kk+ki+ki<<(uint(k)%64)&D*(kk&E)
*_i64(a,uint32(p2))=tp
*_i64(a,uint32(qa))=base.I64_rotl(tp^kj,k)
kl=base.I64_rotl(kd^jI,k)
km=kl+j7+j7<<(uint(k)%64)&D*(kl&E)
kn=base.I64_rotl(km^jR,aC)
ko=kg+jX+jX<<(uint(k)%64)&D*(kg&E)
kp=kn+ko+ko<<(uint(k)%64)&D*(kn&E)
kq=base.I64_rotl(kp^kl,aD)
tq=kq+km+km<<(uint(k)%64)&D*(kq&E)
kr=base.I64_rotl(tq^kn,aE)
*_i64(a,uint32(p5))=kr
*_i64(a,uint32(qb))=tq
tr=kr+kp+kp<<(uint(k)%64)&D*(kr&E)
*_i64(a,uint32(p9))=tr
*_i64(a,uint32(pZ))=base.I64_rotl(tr^kq,k)
ks=base.I64_rotl(ko^jY,k)
kt=jJ+ks+ks<<(uint(k)%64)&D*(jJ&E)
ku=base.I64_rotl(kt^j8,aC)
kv=ku+jS+jS<<(uint(k)%64)&D*(ku&E)
kw=base.I64_rotl(kv^ks,aD)
ts=kw+kt+kt<<(uint(k)%64)&D*(kw&E)
kx=base.I64_rotl(ts^ku,aE)
*_i64(a,uint32(qc))=kx
*_i64(a,uint32(p0))=ts
tt=kv+kx+kv<<(uint(k)%64)&D*(kx&E)
*_i64(a,uint32(p6))=tt
*_i64(a,uint32(p7))=base.I64_rotl(kw^tt,k)
qe=cd+128
if qe!=pY{cd=qe
goto aw
}
ce=0
ax:T=W+1024+ce
qf=T+392
ky= *_i64(a,uint32(qf))
qg=T+136
tu= *_i64(a,uint32(qg))
l=1
F=8589934590
G=4294967295
kz=ky+tu+tu<<(uint(l)%64)&F*(ky&G)
qh=T+904
yf= *_i64(a,uint32(qh))
aF=32
kA=base.I64_rotl(kz^yf,aF)
qi=T+648
tv= *_i64(a,uint32(qi))
kB=kA+tv+tv<<(uint(l)%64)&F*(kA&G)
aG=40
kC=base.I64_rotl(kB^ky,aG)
kD=kC+kz+kz<<(uint(l)%64)&F*(kC&G)
aH=48
kE=base.I64_rotl(kD^kA,aH)
qj=T+264
kF= *_i64(a,uint32(qj))
qk=T+8
tw= *_i64(a,uint32(qk))
kG=kF+tw+tw<<(uint(l)%64)&F*(kF&G)
ql=T+776
yg= *_i64(a,uint32(ql))
kH=base.I64_rotl(kG^yg,aF)
qm=T+520
tx= *_i64(a,uint32(qm))
kI=kH+tx+tx<<(uint(l)%64)&F*(kH&G)
kJ=base.I64_rotl(kI^kF,aG)
kK=kJ+kG+kG<<(uint(l)%64)&F*(kJ&G)
kL=base.I64_rotl(kK^kH,aH)
kM=kL+kI+kI<<(uint(l)%64)&F*(kL&G)
kN=base.I64_rotl(kM^kJ,l)
qn=T+256
kO= *_i64(a,uint32(qn))
ty= *_i64(a,uint32(T))
kP=kO+ty+ty<<(uint(l)%64)&F*(kO&G)
qo=T+768
yh= *_i64(a,uint32(qo))
kQ=base.I64_rotl(kP^yh,aF)
qp=T+512
tz= *_i64(a,uint32(qp))
kR=kQ+tz+tz<<(uint(l)%64)&F*(kQ&G)
kS=base.I64_rotl(kR^kO,aG)
kT=kS+kP+kP<<(uint(l)%64)&F*(kS&G)
kU=kN+kT+kT<<(uint(l)%64)&F*(kN&G)
kV=base.I64_rotl(kE^kU,aF)
qq=T+384
kW= *_i64(a,uint32(qq))
qr=128
qs=T+qr
tA= *_i64(a,uint32(qs))
kX=kW+tA+tA<<(uint(l)%64)&F*(kW&G)
qt=T+896
yi= *_i64(a,uint32(qt))
kY=base.I64_rotl(kX^yi,aF)
qu=T+640
tB= *_i64(a,uint32(qu))
kZ=kY+tB+tB<<(uint(l)%64)&F*(kY&G)
k0=base.I64_rotl(kZ^kW,aG)
k1=k0+kX+kX<<(uint(l)%64)&F*(k0&G)
k2=base.I64_rotl(k1^kY,aH)
k3=k2+kZ+kZ<<(uint(l)%64)&F*(k2&G)
k4=kV+k3+k3<<(uint(l)%64)&F*(kV&G)
k5=base.I64_rotl(k4^kN,aG)
tC=k5+kU+kU<<(uint(l)%64)&F*(k5&G)
*_i64(a,uint32(T))=tC
k6=base.I64_rotl(tC^kV,aH)
*_i64(a,uint32(qh))=k6
tD=k6+k4+k4<<(uint(l)%64)&F*(k6&G)
*_i64(a,uint32(qu))=tD
*_i64(a,uint32(qj))=base.I64_rotl(k5^tD,l)
k7=kE+kB+kB<<(uint(l)%64)&F*(kE&G)
k8=base.I64_rotl(k3^k0,l)
k9=k8+kK+kK<<(uint(l)%64)&F*(k8&G)
la=base.I64_rotl(kT^kQ,aH)
lb=base.I64_rotl(k9^la,aF)
lc=k7+lb+lb<<(uint(l)%64)&F*(k7&G)
ld=base.I64_rotl(lc^k8,aG)
tE=ld+k9+k9<<(uint(l)%64)&F*(ld&G)
le=base.I64_rotl(tE^lb,aH)
*_i64(a,uint32(qo))=le
*_i64(a,uint32(qk))=tE
tF=le+lc+lc<<(uint(l)%64)&F*(le&G)
*_i64(a,uint32(qi))=tF
*_i64(a,uint32(qq))=base.I64_rotl(tF^ld,l)
lf=base.I64_rotl(k7^kC,l)
lg=lf+k1+k1<<(uint(l)%64)&F*(lf&G)
lh=base.I64_rotl(lg^kL,aF)
li=la+kR+kR<<(uint(l)%64)&F*(la&G)
lj=lh+li+li<<(uint(l)%64)&F*(lh&G)
lk=base.I64_rotl(lj^lf,aG)
tG=lk+lg+lg<<(uint(l)%64)&F*(lk&G)
ll=base.I64_rotl(tG^lh,aH)
*_i64(a,uint32(ql))=ll
*_i64(a,uint32(qs))=tG
tH=ll+lj+lj<<(uint(l)%64)&F*(ll&G)
*_i64(a,uint32(qp))=tH
*_i64(a,uint32(qf))=base.I64_rotl(tH^lk,l)
lm=base.I64_rotl(li^kS,l)
ln=kD+lm+lm<<(uint(l)%64)&F*(kD&G)
lo=base.I64_rotl(ln^k2,aF)
lp=lo+kM+kM<<(uint(l)%64)&F*(lo&G)
lq=base.I64_rotl(lp^lm,aG)
tI=lq+ln+ln<<(uint(l)%64)&F*(lq&G)
lr=base.I64_rotl(tI^lo,aH)
*_i64(a,uint32(qt))=lr
*_i64(a,uint32(qg))=tI
tJ=lp+lr+lp<<(uint(l)%64)&F*(lr&G)
*_i64(a,uint32(qm))=tJ
*_i64(a,uint32(qn))=base.I64_rotl(lq^tJ,l)
qv=ce+16
if qv!=qr{ce=qv
goto ax
}
base.MemoryCopy(m,cb,W,int32(1024))
bz= -1024
ay:bA=bz+cb
cf=1024
qw=bA+cf
yj= *_i64(a,uint32(qw))
bB=W+cf+bz
yk= *_i64(a,uint32(bB+cf))
*_i64(a,uint32(qw))=yj^yk
qx=1032
qy=bA+qx
yl= *_i64(a,uint32(qy))
ym= *_i64(a,uint32(bB+qx))
*_i64(a,uint32(qy))=yl^ym
qz=1040
qA=bA+qz
yn= *_i64(a,uint32(qA))
yo= *_i64(a,uint32(bB+qz))
*_i64(a,uint32(qA))=yn^yo
qB=1048
qC=bA+qB
yp= *_i64(a,uint32(qC))
yq= *_i64(a,uint32(bB+qB))
*_i64(a,uint32(qC))=yp^yq
qD=bz+32
if qD!=0{bz=qD
goto ay
}
m.G0=W+2048
qE=1
qF=ac+qE
qG= *_i32(a,uint32(l0)+80)
if uint32(qF)<uint32(qG){ac=qF
nP=bg+qE
bf=qG
bY=bY+1024
bE=ta
goto ai
}
v1= *_i32(a,uint32(l0)+48)
aO=v1
goto V
ag:nN= -1
goto ah
aj:bg=nQ-nR
goto ak
o:nS=ac&127
if nS==0{goto az
}
s9=bE
aA:ta=s9
pB=H+2048+nS<<3
goto an
al:if base.B2i32(aI==cl)&base.B2i32(uint64(ab)<2)==0{goto am
}
goto o
az:r6=bE+1
*_i64(a,uint32(H)+1072)=r6
bZ=1024
nT=2048
nU=H+nT
vU=m.G0
Z=vU-nT
m.G0=Z
base.MemoryCopy(m,Z+bZ,H+bZ,bZ)
bh= -1024
aB:b0=1024
bi=Z+b0+bh
nV=bi+b0
w8= *_i64(a,uint32(nV))
bj=H+bh
w9= *_i64(a,uint32(bj+b0))
*_i64(a,uint32(nV))=w8^w9
nW=1032
nX=bi+nW
xa= *_i64(a,uint32(nX))
xb= *_i64(a,uint32(bj+nW))
*_i64(a,uint32(nX))=xa^xb
nY=1040
nZ=bi+nY
xc= *_i64(a,uint32(nZ))
xd= *_i64(a,uint32(bj+nY))
*_i64(a,uint32(nZ))=xc^xd
n0=1048
n1=bi+n0
xe= *_i64(a,uint32(n1))
xf= *_i64(a,uint32(bj+n0))
*_i64(a,uint32(n1))=xe^xf
n2=bh+32
if n2!=0{bh=n2
goto aB
}
n3=1024
base.MemoryCopy(m,Z,Z+n3,n3)
b1=0
aC:n4=1024
O=Z+n4+b1
n5=O+56
f0= *_i64(a,uint32(n5))
n6=O+24
r7= *_i64(a,uint32(n6))
g=1
v=8589934590
w=4294967295
f1=f0+r7+r7<<(uint(g)%64)&v*(f0&w)
n7=O+120
xg= *_i64(a,uint32(n7))
aq=32
f2=base.I64_rotl(f1^xg,aq)
n8=O+88
r8= *_i64(a,uint32(n8))
f3=f2+r8+r8<<(uint(g)%64)&v*(f2&w)
ar=40
f4=base.I64_rotl(f3^f0,ar)
f5=f4+f1+f1<<(uint(g)%64)&v*(f4&w)
as=48
f6=base.I64_rotl(f5^f2,as)
n9=O+40
f7= *_i64(a,uint32(n9))
oa=O+8
r9= *_i64(a,uint32(oa))
f8=f7+r9+r9<<(uint(g)%64)&v*(f7&w)
ob=O+104
xh= *_i64(a,uint32(ob))
f9=base.I64_rotl(f8^xh,aq)
oc=O+72
sa= *_i64(a,uint32(oc))
ga=f9+sa+sa<<(uint(g)%64)&v*(f9&w)
gb=base.I64_rotl(ga^f7,ar)
gc=gb+f8+f8<<(uint(g)%64)&v*(gb&w)
gd=base.I64_rotl(gc^f9,as)
ge=gd+ga+ga<<(uint(g)%64)&v*(gd&w)
gf=base.I64_rotl(ge^gb,g)
od=O+32
gg= *_i64(a,uint32(od))
sb= *_i64(a,uint32(O))
gh=gg+sb+sb<<(uint(g)%64)&v*(gg&w)
oe=O+96
xi= *_i64(a,uint32(oe))
gi=base.I64_rotl(gh^xi,aq)
of=O- -64
sc= *_i64(a,uint32(of))
gj=gi+sc+sc<<(uint(g)%64)&v*(gi&w)
gk=base.I64_rotl(gj^gg,ar)
gl=gk+gh+gh<<(uint(g)%64)&v*(gk&w)
gm=gf+gl+gl<<(uint(g)%64)&v*(gf&w)
gn=base.I64_rotl(f6^gm,aq)
og=O+48
gp= *_i64(a,uint32(og))
oh=O+16
sd= *_i64(a,uint32(oh))
gq=gp+sd+sd<<(uint(g)%64)&v*(gp&w)
oi=O+112
xj= *_i64(a,uint32(oi))
gr=base.I64_rotl(gq^xj,aq)
oj=O+80
se= *_i64(a,uint32(oj))
gs=gr+se+se<<(uint(g)%64)&v*(gr&w)
gt=base.I64_rotl(gs^gp,ar)
gu=gt+gq+gq<<(uint(g)%64)&v*(gt&w)
gv=base.I64_rotl(gu^gr,as)
gw=gv+gs+gs<<(uint(g)%64)&v*(gv&w)
gx=gn+gw+gw<<(uint(g)%64)&v*(gn&w)
gy=base.I64_rotl(gx^gf,ar)
sf=gy+gm+gm<<(uint(g)%64)&v*(gy&w)
*_i64(a,uint32(O))=sf
gz=base.I64_rotl(sf^gn,as)
*_i64(a,uint32(n7))=gz
sg=gz+gx+gx<<(uint(g)%64)&v*(gz&w)
*_i64(a,uint32(oj))=sg
*_i64(a,uint32(n9))=base.I64_rotl(gy^sg,g)
gA=f6+f3+f3<<(uint(g)%64)&v*(f6&w)
gB=base.I64_rotl(gw^gt,g)
gC=gB+gc+gc<<(uint(g)%64)&v*(gB&w)
gD=base.I64_rotl(gl^gi,as)
gE=base.I64_rotl(gC^gD,aq)
gF=gA+gE+gE<<(uint(g)%64)&v*(gA&w)
gG=base.I64_rotl(gF^gB,ar)
sh=gG+gC+gC<<(uint(g)%64)&v*(gG&w)
gH=base.I64_rotl(sh^gE,as)
*_i64(a,uint32(oe))=gH
*_i64(a,uint32(oa))=sh
si=gH+gF+gF<<(uint(g)%64)&v*(gH&w)
*_i64(a,uint32(n8))=si
*_i64(a,uint32(og))=base.I64_rotl(si^gG,g)
gI=base.I64_rotl(gA^f4,g)
gJ=gI+gu+gu<<(uint(g)%64)&v*(gI&w)
gK=base.I64_rotl(gJ^gd,aq)
gL=gD+gj+gj<<(uint(g)%64)&v*(gD&w)
gM=gK+gL+gL<<(uint(g)%64)&v*(gK&w)
gN=base.I64_rotl(gM^gI,ar)
sj=gN+gJ+gJ<<(uint(g)%64)&v*(gN&w)
gO=base.I64_rotl(sj^gK,as)
*_i64(a,uint32(ob))=gO
*_i64(a,uint32(oh))=sj
sk=gO+gM+gM<<(uint(g)%64)&v*(gO&w)
*_i64(a,uint32(of))=sk
*_i64(a,uint32(n5))=base.I64_rotl(sk^gN,g)
gP=base.I64_rotl(gL^gk,g)
gQ=f5+gP+gP<<(uint(g)%64)&v*(f5&w)
gR=base.I64_rotl(gQ^gv,aq)
gS=gR+ge+ge<<(uint(g)%64)&v*(gR&w)
gT=base.I64_rotl(gS^gP,ar)
sl=gT+gQ+gQ<<(uint(g)%64)&v*(gT&w)
gU=base.I64_rotl(sl^gR,as)
*_i64(a,uint32(oi))=gU
*_i64(a,uint32(n6))=sl
sm=gS+gU+gS<<(uint(g)%64)&v*(gU&w)
*_i64(a,uint32(oc))=sm
*_i64(a,uint32(od))=base.I64_rotl(gT^sm,g)
ok=b1+128
if ok!=n4{b1=ok
goto aC
}
b2=0
aD:P=Z+1024+b2
ol=P+392
gV= *_i64(a,uint32(ol))
om=P+136
sn= *_i64(a,uint32(om))
h=1
x=8589934590
y=4294967295
gW=gV+sn+sn<<(uint(h)%64)&x*(gV&y)
on=P+904
xk= *_i64(a,uint32(on))
at=32
gX=base.I64_rotl(gW^xk,at)
oo=P+648
so= *_i64(a,uint32(oo))
gY=gX+so+so<<(uint(h)%64)&x*(gX&y)
au=40
gZ=base.I64_rotl(gY^gV,au)
g0=gZ+gW+gW<<(uint(h)%64)&x*(gZ&y)
av=48
g1=base.I64_rotl(g0^gX,av)
op=P+264
g2= *_i64(a,uint32(op))
oq=P+8
sp= *_i64(a,uint32(oq))
g3=g2+sp+sp<<(uint(h)%64)&x*(g2&y)
or=P+776
xl= *_i64(a,uint32(or))
g4=base.I64_rotl(g3^xl,at)
os=P+520
sq= *_i64(a,uint32(os))
g5=g4+sq+sq<<(uint(h)%64)&x*(g4&y)
g6=base.I64_rotl(g5^g2,au)
g7=g6+g3+g3<<(uint(h)%64)&x*(g6&y)
g8=base.I64_rotl(g7^g4,av)
g9=g8+g5+g5<<(uint(h)%64)&x*(g8&y)
ha=base.I64_rotl(g9^g6,h)
ot=P+256
hb= *_i64(a,uint32(ot))
sr= *_i64(a,uint32(P))
hc=hb+sr+sr<<(uint(h)%64)&x*(hb&y)
ou=P+768
xm= *_i64(a,uint32(ou))
hd=base.I64_rotl(hc^xm,at)
ov=P+512
ss= *_i64(a,uint32(ov))
he=hd+ss+ss<<(uint(h)%64)&x*(hd&y)
hf=base.I64_rotl(he^hb,au)
hg=hf+hc+hc<<(uint(h)%64)&x*(hf&y)
hh=ha+hg+hg<<(uint(h)%64)&x*(ha&y)
hi=base.I64_rotl(g1^hh,at)
ow=P+384
hj= *_i64(a,uint32(ow))
ox=128
oy=P+ox
st= *_i64(a,uint32(oy))
hk=hj+st+st<<(uint(h)%64)&x*(hj&y)
oz=P+896
xn= *_i64(a,uint32(oz))
hl=base.I64_rotl(hk^xn,at)
oA=P+640
su= *_i64(a,uint32(oA))
hm=hl+su+su<<(uint(h)%64)&x*(hl&y)
hn=base.I64_rotl(hm^hj,au)
ho=hn+hk+hk<<(uint(h)%64)&x*(hn&y)
hp=base.I64_rotl(ho^hl,av)
hq=hp+hm+hm<<(uint(h)%64)&x*(hp&y)
hr=hi+hq+hq<<(uint(h)%64)&x*(hi&y)
hs=base.I64_rotl(hr^ha,au)
sv=hs+hh+hh<<(uint(h)%64)&x*(hs&y)
*_i64(a,uint32(P))=sv
ht=base.I64_rotl(sv^hi,av)
*_i64(a,uint32(on))=ht
sw=ht+hr+hr<<(uint(h)%64)&x*(ht&y)
*_i64(a,uint32(oA))=sw
*_i64(a,uint32(op))=base.I64_rotl(hs^sw,h)
hu=g1+gY+gY<<(uint(h)%64)&x*(g1&y)
hv=base.I64_rotl(hq^hn,h)
hw=hv+g7+g7<<(uint(h)%64)&x*(hv&y)
hx=base.I64_rotl(hg^hd,av)
hy=base.I64_rotl(hw^hx,at)
hz=hu+hy+hy<<(uint(h)%64)&x*(hu&y)
hA=base.I64_rotl(hz^hv,au)
sx=hA+hw+hw<<(uint(h)%64)&x*(hA&y)
hB=base.I64_rotl(sx^hy,av)
*_i64(a,uint32(ou))=hB
*_i64(a,uint32(oq))=sx
sy=hB+hz+hz<<(uint(h)%64)&x*(hB&y)
*_i64(a,uint32(oo))=sy
*_i64(a,uint32(ow))=base.I64_rotl(sy^hA,h)
hC=base.I64_rotl(hu^gZ,h)
hD=hC+ho+ho<<(uint(h)%64)&x*(hC&y)
hE=base.I64_rotl(hD^g8,at)
hF=hx+he+he<<(uint(h)%64)&x*(hx&y)
hG=hE+hF+hF<<(uint(h)%64)&x*(hE&y)
hH=base.I64_rotl(hG^hC,au)
sz=hH+hD+hD<<(uint(h)%64)&x*(hH&y)
hI=base.I64_rotl(sz^hE,av)
*_i64(a,uint32(or))=hI
*_i64(a,uint32(oy))=sz
sA=hI+hG+hG<<(uint(h)%64)&x*(hI&y)
*_i64(a,uint32(ov))=sA
*_i64(a,uint32(ol))=base.I64_rotl(sA^hH,h)
hJ=base.I64_rotl(hF^hf,h)
hK=g0+hJ+hJ<<(uint(h)%64)&x*(g0&y)
hL=base.I64_rotl(hK^hp,at)
hM=hL+g9+g9<<(uint(h)%64)&x*(hL&y)
hN=base.I64_rotl(hM^hJ,au)
sB=hN+hK+hK<<(uint(h)%64)&x*(hN&y)
hO=base.I64_rotl(sB^hL,av)
*_i64(a,uint32(oz))=hO
*_i64(a,uint32(om))=sB
sC=hM+hO+hM<<(uint(h)%64)&x*(hO&y)
*_i64(a,uint32(os))=sC
*_i64(a,uint32(ot))=base.I64_rotl(hN^sC,h)
oB=b2+16
if oB!=ox{b2=oB
goto aD
}
base.MemoryCopy(m,nU,Z,int32(1024))
bk= -1024
aE:bl=bk+nU
b3=1024
oC=bl+b3
xo= *_i64(a,uint32(oC))
bm=Z+b3+bk
xp= *_i64(a,uint32(bm+b3))
*_i64(a,uint32(oC))=xo^xp
oD=1032
oE=bl+oD
xq= *_i64(a,uint32(oE))
xr= *_i64(a,uint32(bm+oD))
*_i64(a,uint32(oE))=xq^xr
oF=1040
oG=bl+oF
xs= *_i64(a,uint32(oG))
xt= *_i64(a,uint32(bm+oF))
*_i64(a,uint32(oG))=xs^xt
oH=1048
oI=bl+oH
xu= *_i64(a,uint32(oI))
xv= *_i64(a,uint32(bm+oH))
*_i64(a,uint32(oI))=xu^xv
oJ=bk+32
if oJ!=0{bk=oJ
goto aE
}
m.G0=Z+2048
oK=2048
b4=H+oK
vV=m.G0
aa=vV-oK
m.G0=aa
oL=1024
base.MemoryCopy(m,aa+oL,b4,oL)
bn= -1024
aF:b5=1024
bo=aa+b5+bn
oM=bo+b5
xw= *_i64(a,uint32(oM))
bp=H+bn
xx= *_i64(a,uint32(bp+b5))
*_i64(a,uint32(oM))=xw^xx
oN=1032
oO=bo+oN
xy= *_i64(a,uint32(oO))
xz= *_i64(a,uint32(bp+oN))
*_i64(a,uint32(oO))=xy^xz
oP=1040
oQ=bo+oP
xA= *_i64(a,uint32(oQ))
xB= *_i64(a,uint32(bp+oP))
*_i64(a,uint32(oQ))=xA^xB
oR=1048
oS=bo+oR
xC= *_i64(a,uint32(oS))
xD= *_i64(a,uint32(bp+oR))
*_i64(a,uint32(oS))=xC^xD
oT=bn+32
if oT!=0{bn=oT
goto aF
}
oU=1024
base.MemoryCopy(m,aa,aa+oU,oU)
b6=0
aG:oV=1024
Q=aa+oV+b6
oW=Q+56
hP= *_i64(a,uint32(oW))
oX=Q+24
sD= *_i64(a,uint32(oX))
i=1
z=8589934590
A=4294967295
hQ=hP+sD+sD<<(uint(i)%64)&z*(hP&A)
oY=Q+120
xE= *_i64(a,uint32(oY))
aw=32
hR=base.I64_rotl(hQ^xE,aw)
oZ=Q+88
sE= *_i64(a,uint32(oZ))
hS=hR+sE+sE<<(uint(i)%64)&z*(hR&A)
ax=40
hT=base.I64_rotl(hS^hP,ax)
hU=hT+hQ+hQ<<(uint(i)%64)&z*(hT&A)
ay=48
hV=base.I64_rotl(hU^hR,ay)
o0=Q+40
hW= *_i64(a,uint32(o0))
o1=Q+8
sF= *_i64(a,uint32(o1))
hX=hW+sF+sF<<(uint(i)%64)&z*(hW&A)
o2=Q+104
xF= *_i64(a,uint32(o2))
hY=base.I64_rotl(hX^xF,aw)
o3=Q+72
sG= *_i64(a,uint32(o3))
hZ=hY+sG+sG<<(uint(i)%64)&z*(hY&A)
h0=base.I64_rotl(hZ^hW,ax)
h1=h0+hX+hX<<(uint(i)%64)&z*(h0&A)
h2=base.I64_rotl(h1^hY,ay)
h3=h2+hZ+hZ<<(uint(i)%64)&z*(h2&A)
h4=base.I64_rotl(h3^h0,i)
o4=Q+32
h5= *_i64(a,uint32(o4))
sH= *_i64(a,uint32(Q))
h6=h5+sH+sH<<(uint(i)%64)&z*(h5&A)
o5=Q+96
xG= *_i64(a,uint32(o5))
h7=base.I64_rotl(h6^xG,aw)
o6=Q- -64
sI= *_i64(a,uint32(o6))
h8=h7+sI+sI<<(uint(i)%64)&z*(h7&A)
h9=base.I64_rotl(h8^h5,ax)
ia=h9+h6+h6<<(uint(i)%64)&z*(h9&A)
ib=h4+ia+ia<<(uint(i)%64)&z*(h4&A)
ic=base.I64_rotl(hV^ib,aw)
o7=Q+48
id= *_i64(a,uint32(o7))
o8=Q+16
sJ= *_i64(a,uint32(o8))
ie=id+sJ+sJ<<(uint(i)%64)&z*(id&A)
o9=Q+112
xH= *_i64(a,uint32(o9))
ig=base.I64_rotl(ie^xH,aw)
pa=Q+80
sK= *_i64(a,uint32(pa))
ih=ig+sK+sK<<(uint(i)%64)&z*(ig&A)
ii=base.I64_rotl(ih^id,ax)
ij=ii+ie+ie<<(uint(i)%64)&z*(ii&A)
ik=base.I64_rotl(ij^ig,ay)
il=ik+ih+ih<<(uint(i)%64)&z*(ik&A)
im=ic+il+il<<(uint(i)%64)&z*(ic&A)
in=base.I64_rotl(im^h4,ax)
sL=in+ib+ib<<(uint(i)%64)&z*(in&A)
*_i64(a,uint32(Q))=sL
io=base.I64_rotl(sL^ic,ay)
*_i64(a,uint32(oY))=io
sM=io+im+im<<(uint(i)%64)&z*(io&A)
*_i64(a,uint32(pa))=sM
*_i64(a,uint32(o0))=base.I64_rotl(in^sM,i)
ip=hV+hS+hS<<(uint(i)%64)&z*(hV&A)
iq=base.I64_rotl(il^ii,i)
ir=iq+h1+h1<<(uint(i)%64)&z*(iq&A)
is=base.I64_rotl(ia^h7,ay)
it=base.I64_rotl(ir^is,aw)
iu=ip+it+it<<(uint(i)%64)&z*(ip&A)
iv=base.I64_rotl(iu^iq,ax)
sN=iv+ir+ir<<(uint(i)%64)&z*(iv&A)
iw=base.I64_rotl(sN^it,ay)
*_i64(a,uint32(o5))=iw
*_i64(a,uint32(o1))=sN
sO=iw+iu+iu<<(uint(i)%64)&z*(iw&A)
*_i64(a,uint32(oZ))=sO
*_i64(a,uint32(o7))=base.I64_rotl(sO^iv,i)
ix=base.I64_rotl(ip^hT,i)
iy=ix+ij+ij<<(uint(i)%64)&z*(ix&A)
iz=base.I64_rotl(iy^h2,aw)
iA=is+h8+h8<<(uint(i)%64)&z*(is&A)
iB=iz+iA+iA<<(uint(i)%64)&z*(iz&A)
iC=base.I64_rotl(iB^ix,ax)
sP=iC+iy+iy<<(uint(i)%64)&z*(iC&A)
iD=base.I64_rotl(sP^iz,ay)
*_i64(a,uint32(o2))=iD
*_i64(a,uint32(o8))=sP
sQ=iD+iB+iB<<(uint(i)%64)&z*(iD&A)
*_i64(a,uint32(o6))=sQ
*_i64(a,uint32(oW))=base.I64_rotl(sQ^iC,i)
iE=base.I64_rotl(iA^h9,i)
iF=hU+iE+iE<<(uint(i)%64)&z*(hU&A)
iG=base.I64_rotl(iF^ik,aw)
iH=iG+h3+h3<<(uint(i)%64)&z*(iG&A)
iI=base.I64_rotl(iH^iE,ax)
sR=iI+iF+iF<<(uint(i)%64)&z*(iI&A)
iJ=base.I64_rotl(sR^iG,ay)
*_i64(a,uint32(o9))=iJ
*_i64(a,uint32(oX))=sR
sS=iH+iJ+iH<<(uint(i)%64)&z*(iJ&A)
*_i64(a,uint32(o3))=sS
*_i64(a,uint32(o4))=base.I64_rotl(iI^sS,i)
pb=b6+128
if pb!=oV{b6=pb
goto aG
}
b7=0
aH:R=aa+1024+b7
pc=R+392
iK= *_i64(a,uint32(pc))
pd=R+136
sT= *_i64(a,uint32(pd))
j=1
B=8589934590
C=4294967295
iL=iK+sT+sT<<(uint(j)%64)&B*(iK&C)
pe=R+904
xI= *_i64(a,uint32(pe))
az=32
iM=base.I64_rotl(iL^xI,az)
pf=R+648
sU= *_i64(a,uint32(pf))
iN=iM+sU+sU<<(uint(j)%64)&B*(iM&C)
aA=40
iO=base.I64_rotl(iN^iK,aA)
iP=iO+iL+iL<<(uint(j)%64)&B*(iO&C)
aB=48
iQ=base.I64_rotl(iP^iM,aB)
pg=R+264
iR= *_i64(a,uint32(pg))
ph=R+8
sV= *_i64(a,uint32(ph))
iS=iR+sV+sV<<(uint(j)%64)&B*(iR&C)
pi=R+776
xJ= *_i64(a,uint32(pi))
iT=base.I64_rotl(iS^xJ,az)
pj=R+520
sW= *_i64(a,uint32(pj))
iU=iT+sW+sW<<(uint(j)%64)&B*(iT&C)
iV=base.I64_rotl(iU^iR,aA)
iW=iV+iS+iS<<(uint(j)%64)&B*(iV&C)
iX=base.I64_rotl(iW^iT,aB)
iY=iX+iU+iU<<(uint(j)%64)&B*(iX&C)
iZ=base.I64_rotl(iY^iV,j)
pk=R+256
i0= *_i64(a,uint32(pk))
sX= *_i64(a,uint32(R))
i1=i0+sX+sX<<(uint(j)%64)&B*(i0&C)
pl=R+768
xK= *_i64(a,uint32(pl))
i2=base.I64_rotl(i1^xK,az)
pm=R+512
sY= *_i64(a,uint32(pm))
i3=i2+sY+sY<<(uint(j)%64)&B*(i2&C)
i4=base.I64_rotl(i3^i0,aA)
i5=i4+i1+i1<<(uint(j)%64)&B*(i4&C)
i6=iZ+i5+i5<<(uint(j)%64)&B*(iZ&C)
i7=base.I64_rotl(iQ^i6,az)
pn=R+384
i8= *_i64(a,uint32(pn))
po=128
pp=R+po
sZ= *_i64(a,uint32(pp))
i9=i8+sZ+sZ<<(uint(j)%64)&B*(i8&C)
pq=R+896
xL= *_i64(a,uint32(pq))
ja=base.I64_rotl(i9^xL,az)
pr=R+640
s0= *_i64(a,uint32(pr))
jb=ja+s0+s0<<(uint(j)%64)&B*(ja&C)
jc=base.I64_rotl(jb^i8,aA)
jd=jc+i9+i9<<(uint(j)%64)&B*(jc&C)
je=base.I64_rotl(jd^ja,aB)
jf=je+jb+jb<<(uint(j)%64)&B*(je&C)
jg=i7+jf+jf<<(uint(j)%64)&B*(i7&C)
jh=base.I64_rotl(jg^iZ,aA)
s1=jh+i6+i6<<(uint(j)%64)&B*(jh&C)
*_i64(a,uint32(R))=s1
ji=base.I64_rotl(s1^i7,aB)
*_i64(a,uint32(pe))=ji
s2=ji+jg+jg<<(uint(j)%64)&B*(ji&C)
*_i64(a,uint32(pr))=s2
*_i64(a,uint32(pg))=base.I64_rotl(jh^s2,j)
jj=iQ+iN+iN<<(uint(j)%64)&B*(iQ&C)
jk=base.I64_rotl(jf^jc,j)
jl=jk+iW+iW<<(uint(j)%64)&B*(jk&C)
jm=base.I64_rotl(i5^i2,aB)
jn=base.I64_rotl(jl^jm,az)
jo=jj+jn+jn<<(uint(j)%64)&B*(jj&C)
jp=base.I64_rotl(jo^jk,aA)
s3=jp+jl+jl<<(uint(j)%64)&B*(jp&C)
jq=base.I64_rotl(s3^jn,aB)
*_i64(a,uint32(pl))=jq
*_i64(a,uint32(ph))=s3
s4=jq+jo+jo<<(uint(j)%64)&B*(jq&C)
*_i64(a,uint32(pf))=s4
*_i64(a,uint32(pn))=base.I64_rotl(s4^jp,j)
jr=base.I64_rotl(jj^iO,j)
js=jr+jd+jd<<(uint(j)%64)&B*(jr&C)
jt=base.I64_rotl(js^iX,az)
ju=jm+i3+i3<<(uint(j)%64)&B*(jm&C)
jv=jt+ju+ju<<(uint(j)%64)&B*(jt&C)
jw=base.I64_rotl(jv^jr,aA)
s5=jw+js+js<<(uint(j)%64)&B*(jw&C)
jx=base.I64_rotl(s5^jt,aB)
*_i64(a,uint32(pi))=jx
*_i64(a,uint32(pp))=s5
s6=jx+jv+jv<<(uint(j)%64)&B*(jx&C)
*_i64(a,uint32(pm))=s6
*_i64(a,uint32(pc))=base.I64_rotl(s6^jw,j)
jy=base.I64_rotl(ju^i4,j)
jz=iP+jy+jy<<(uint(j)%64)&B*(iP&C)
jA=base.I64_rotl(jz^je,az)
jB=jA+iY+iY<<(uint(j)%64)&B*(jA&C)
jC=base.I64_rotl(jB^jy,aA)
s7=jC+jz+jz<<(uint(j)%64)&B*(jC&C)
jD=base.I64_rotl(s7^jA,aB)
*_i64(a,uint32(pq))=jD
*_i64(a,uint32(pd))=s7
s8=jB+jD+jB<<(uint(j)%64)&B*(jD&C)
*_i64(a,uint32(pj))=s8
*_i64(a,uint32(pk))=base.I64_rotl(jC^s8,j)
ps=b7+16
if ps!=po{b7=ps
goto aH
}
base.MemoryCopy(m,b4,aa,int32(1024))
bq= -1024
aI:br=bq+b4
b8=1024
pt=br+b8
xM= *_i64(a,uint32(pt))
bs=aa+b8+bq
xN= *_i64(a,uint32(bs+b8))
*_i64(a,uint32(pt))=xM^xN
pu=1032
pv=br+pu
xO= *_i64(a,uint32(pv))
xP= *_i64(a,uint32(bs+pu))
*_i64(a,uint32(pv))=xO^xP
pw=1040
px=br+pw
xQ= *_i64(a,uint32(px))
xR= *_i64(a,uint32(bs+pw))
*_i64(a,uint32(px))=xQ^xR
py=1048
pz=br+py
xS= *_i64(a,uint32(pz))
xT= *_i64(a,uint32(bs+py))
*_i64(a,uint32(pz))=xS^xT
pA=bq+32
if pA!=0{bq=pA
goto aI
}
m.G0=aa+2048
s9=r6
goto aA
ao:bF=aJ
goto ap
aq:if ab==0{goto aJ
}
pC=bf*lT
if aJ==bF{goto aK
}
aM=pC-base.B2i32(ac==0)
aQ=0
goto d
aJ:aM=ac-1
aQ=0
goto d
aK:aM=ac+pC-1
aQ=0
goto d
ar:pD=ac+aN-1
goto as
au:bw= -1024
aL:bx=bw+W
pP=1024
pQ=bx+pP
x3= *_i64(a,uint32(pQ))
by=bw+cb
x4= *_i64(a,uint32(by+pP))
*_i64(a,uint32(pQ))=x3^x4
pR=1032
pS=bx+pR
x5= *_i64(a,uint32(pS))
x6= *_i64(a,uint32(by+pR))
*_i64(a,uint32(pS))=x5^x6
pT=1040
pU=bx+pT
x7= *_i64(a,uint32(pU))
x8= *_i64(a,uint32(by+pT))
*_i64(a,uint32(pU))=x7^x8
pV=1048
pW=bx+pV
x9= *_i64(a,uint32(pW))
ya= *_i64(a,uint32(by+pV))
*_i64(a,uint32(pW))=x9^ya
pX=bw+32
if pX!=0{bw=pX
goto aL
}
goto av
X:cj=qJ<<11+qI-1024
qM=1
aM:bC=0
aN:qN=1024
aP=ad+qN+bC
ys= *_i64(a,uint32(aP))
bD=bC+cj
yt= *_i64(a,uint32(bD))
*_i64(a,uint32(aP))=ys^yt
qO=8
qP=aP+qO
yu= *_i64(a,uint32(qP))
yv= *_i64(a,uint32(bD+qO))
*_i64(a,uint32(qP))=yu^yv
qQ=16
qR=aP+qQ
yw= *_i64(a,uint32(qR))
yx= *_i64(a,uint32(bD+qQ))
*_i64(a,uint32(qR))=yw^yx
qS=24
qT=aP+qS
yy= *_i64(a,uint32(qT))
yz= *_i64(a,uint32(bD+qS))
*_i64(a,uint32(qT))=yy^yz
qU=bC+32
if qU!=qN{bC=qU
goto aN
}
qV=qM+1
if qV!=qL{cj=cj+qK
qM=qV
goto aM
}
goto Y
Z:Fn18836(m,qY,qX,9135325,781)
a=m.M
wa=m.ExcPending
if wa!=0{goto a
}
goto f
goto f
}
func Fn22762(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var av,bj,bk,bl,bm,bn,bo,aw,d,bp,k,bq,e,br,c,ax int32
var ay,bs,bt,az,bu,T,aA,l,f,b,bv,g,h,bw,i,bx int32
var j,by,aB,U,n,bz,bA,bB,bC,aC,V,aD,o,bD,bE,bF int32
var bG,aE,W,p,bH,bI,bJ,bK,aF,X,aG,q,bL,bM,bN,bO int32
var aH,Y,r,bP,bQ,bR,bS,aI,Z,aJ,s,bT,bU,bV,bW,aK int32
var aa,t,bX,bY,bZ,b0,aL,ab,aM,u,b1,b2,b3,b4,aN,ac int32
var v,b5,b6,b7,b8,aO,ad,aP,w,b9,ca,cb,cc,aQ,ae,x int32
var cd,ce,cf,cg,aR,af,aS,y,ch,ci,cj,ck,aT,ag,z,cl int32
var cm,cn,co,aU,ah,aV,A,cp,cq,cr,cs,aW,ai,B,ct,cu int32
var cv,cw,aX,aj,aY,C,cx,cy,cz,cA,aZ,ak,D,cB,cC,cD int32
var cE,a0,al,a1,E,cF,cG,cH,cI,a2,am,F,cJ,cK,cL,cM int32
var a3,an,a4,G,cN,cO,cP,cQ,a5,ao,H,cR,cS,cT,cU,a6 int32
var ap,a7,I,cV,cW,cX,cY,a8,aq,J,cZ,c0,c1,c2,a9,ar int32
var ba,K,c3,c4,c5,c6,bb,as,L,c7,c8,c9,da,bc,at,bd int32
var N,db,dc,dd,de,be,au,O,df,dg,dh,di,bf,bg,P,dj int32
var dk,dl,dm,bh,Q,dn,do,dp,dq,bi,R,dr,ds,dt,du,S int32
var dv,dw,dx,dy int32
av=int32(*_u8(a,uint32(l1)+3))
bj=int32(*_u8(a,uint32(l1)+2))
bk=int32(*_u8(a,uint32(l1)+1))
bl=int32(*_u8(a,uint32(l1)))
bm=int32(*_u8(a,uint32(l1)+10))
bn=int32(*_u8(a,uint32(l1)+11))
bo=int32(*_u8(a,uint32(l1)+9))
aw=int32(*_u8(a,uint32(l1)+8))
d=l0+128
bp=int32(*_u8(a,uint32(l1)+5))
k=16
bq=int32(*_u8(a,uint32(l1)+4))
e=24
br=int32(*_u8(a,uint32(l1)+6))
c=8
ax=bp<<(uint(k)%32)|bq<<(uint(e)%32)|br<<(uint(c)%32)
ay=int32(*_u8(a,uint32(l1)+7))
bs=int32(*_u8(a,uint32(l1)+15))
bt=int32(*_u8(a,uint32(l1)+13))
az=int32(*_u8(a,uint32(l1)+12))
bu=int32(*_u8(a,uint32(l1)+14))
T=bs|(bt<<(uint(k)%32)|az<<(uint(e)%32))|bu<<(uint(c)%32)
aA=1640531527
l=ax|ay-T-aA
f=6
b=1020
bv= *_i32(a,uint32(int32(uint32(l)>>(uint(f)%32))&b)+uint32(_consts[89]))
g=255
h=2
bw= *_i32(a,uint32(l&g<<(uint(h)%32))+uint32(_consts[90]))
i=14
bx= *_i32(a,uint32(int32(uint32(l)>>(uint(i)%32))&b)+uint32(_consts[91]))
j=22
by= *_i32(a,uint32(int32(uint32(l)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+4)=bv^bw^bx^by
aB=bk<<(uint(k)%32)|bl<<(uint(e)%32)|bj<<(uint(c)%32)
U=bn|(bo<<(uint(k)%32)|aw<<(uint(e)%32))|bm<<(uint(c)%32)
n=av|aB+U+aA
bz= *_i32(a,uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[89]))
bA= *_i32(a,uint32(n&g<<(uint(h)%32))+uint32(_consts[90]))
bB= *_i32(a,uint32(int32(uint32(n)>>(uint(i)%32))&b)+uint32(_consts[91]))
bC= *_i32(a,uint32(int32(uint32(n)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d))=bz^bA^bB^bC
aC=int32(uint32(ax)>>(uint(c)%32))
V=aC|av<<(uint(e)%32)
aD=1013904243
o=V-T+aD
bD= *_i32(a,uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[89]))
bE= *_i32(a,uint32(o&g<<(uint(h)%32))+uint32(_consts[90]))
bF= *_i32(a,uint32(int32(uint32(o)>>(uint(i)%32))&b)+uint32(_consts[91]))
bG= *_i32(a,uint32(int32(uint32(o)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+12)=bD^bE^bF^bG
aE=int32(uint32(aB)>>(uint(c)%32))
W=aE|ay<<(uint(e)%32)
p=W+U-aD
bH= *_i32(a,uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[89]))
bI= *_i32(a,uint32(p&g<<(uint(h)%32))+uint32(_consts[90]))
bJ= *_i32(a,uint32(int32(uint32(p)>>(uint(i)%32))&b)+uint32(_consts[91]))
bK= *_i32(a,uint32(int32(uint32(p)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+8)=bH^bI^bJ^bK
aF=T<<(uint(c)%32)
X=aw|aF
aG=2027808486
q=V-X+aG
bL= *_i32(a,uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[89]))
bM= *_i32(a,uint32(q&g<<(uint(h)%32))+uint32(_consts[90]))
bN= *_i32(a,uint32(int32(uint32(q)>>(uint(i)%32))&b)+uint32(_consts[91]))
bO= *_i32(a,uint32(int32(uint32(q)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+20)=bL^bM^bN^bO
aH=U<<(uint(c)%32)
Y=az|aH
r=W+Y-aG
bP= *_i32(a,uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[89]))
bQ= *_i32(a,uint32(r&g<<(uint(h)%32))+uint32(_consts[90]))
bR= *_i32(a,uint32(int32(uint32(r)>>(uint(i)%32))&b)+uint32(_consts[91]))
bS= *_i32(a,uint32(int32(uint32(r)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+16)=bP^bQ^bR^bS
aI=int32(uint32(V)>>(uint(c)%32))
Z=aE<<(uint(e)%32)|aI
aJ=239350324
s=Z-X-aJ
bT= *_i32(a,uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[89]))
bU= *_i32(a,uint32(s&g<<(uint(h)%32))+uint32(_consts[90]))
bV= *_i32(a,uint32(int32(uint32(s)>>(uint(i)%32))&b)+uint32(_consts[91]))
bW= *_i32(a,uint32(int32(uint32(s)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+28)=bT^bU^bV^bW
aK=int32(uint32(W)>>(uint(c)%32))
aa=aK|aC<<(uint(e)%32)
t=aa+Y+aJ
bX= *_i32(a,uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[89]))
bY= *_i32(a,uint32(t&g<<(uint(h)%32))+uint32(_consts[90]))
bZ= *_i32(a,uint32(int32(uint32(t)>>(uint(i)%32))&b)+uint32(_consts[91]))
b0= *_i32(a,uint32(int32(uint32(t)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+24)=bX^bY^bZ^b0
aL=X<<(uint(c)%32)
ab=aL|int32(uint32(aH)>>(uint(e)%32))
aM=478700647
u=Z-ab-aM
b1= *_i32(a,uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[89]))
b2= *_i32(a,uint32(u&g<<(uint(h)%32))+uint32(_consts[90]))
b3= *_i32(a,uint32(int32(uint32(u)>>(uint(i)%32))&b)+uint32(_consts[91]))
b4= *_i32(a,uint32(int32(uint32(u)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+36)=b1^b2^b3^b4
aN=Y<<(uint(c)%32)
ac=aN|int32(uint32(aF)>>(uint(e)%32))
v=aa+ac+aM
b5= *_i32(a,uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[89]))
b6= *_i32(a,uint32(v&g<<(uint(h)%32))+uint32(_consts[90]))
b7= *_i32(a,uint32(int32(uint32(v)>>(uint(i)%32))&b)+uint32(_consts[91]))
b8= *_i32(a,uint32(int32(uint32(v)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+32)=b5^b6^b7^b8
aO=int32(uint32(Z)>>(uint(c)%32))
ad=aK<<(uint(e)%32)|aO
aP=957401293
w=ad-ab-aP
b9= *_i32(a,uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[89]))
ca= *_i32(a,uint32(w&g<<(uint(h)%32))+uint32(_consts[90]))
cb= *_i32(a,uint32(int32(uint32(w)>>(uint(i)%32))&b)+uint32(_consts[91]))
cc= *_i32(a,uint32(int32(uint32(w)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+44)=b9^ca^cb^cc
aQ=int32(uint32(aa)>>(uint(c)%32))
ae=aI<<(uint(e)%32)|aQ
x=ae+ac+aP
cd= *_i32(a,uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[89]))
ce= *_i32(a,uint32(x&g<<(uint(h)%32))+uint32(_consts[90]))
cf= *_i32(a,uint32(int32(uint32(x)>>(uint(i)%32))&b)+uint32(_consts[91]))
cg= *_i32(a,uint32(int32(uint32(x)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+40)=cd^ce^cf^cg
aR=ab<<(uint(c)%32)
af=aR|int32(uint32(aN)>>(uint(e)%32))
aS=1914802585
y=ad-af-aS
ch= *_i32(a,uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[89]))
ci= *_i32(a,uint32(y&g<<(uint(h)%32))+uint32(_consts[90]))
cj= *_i32(a,uint32(int32(uint32(y)>>(uint(i)%32))&b)+uint32(_consts[91]))
ck= *_i32(a,uint32(int32(uint32(y)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+52)=ch^ci^cj^ck
aT=ac<<(uint(c)%32)
ag=aT|int32(uint32(aL)>>(uint(e)%32))
z=ae+ag+aS
cl= *_i32(a,uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[89]))
cm= *_i32(a,uint32(z&g<<(uint(h)%32))+uint32(_consts[90]))
cn= *_i32(a,uint32(int32(uint32(z)>>(uint(i)%32))&b)+uint32(_consts[91]))
co= *_i32(a,uint32(int32(uint32(z)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+48)=cl^cm^cn^co
aU=int32(uint32(ad)>>(uint(c)%32))
ah=aU|aQ<<(uint(e)%32)
aV=465362127
A=ah-af+aV
cp= *_i32(a,uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[89]))
cq= *_i32(a,uint32(A&g<<(uint(h)%32))+uint32(_consts[90]))
cr= *_i32(a,uint32(int32(uint32(A)>>(uint(i)%32))&b)+uint32(_consts[91]))
cs= *_i32(a,uint32(int32(uint32(A)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+60)=cp^cq^cr^cs
aW=int32(uint32(ae)>>(uint(c)%32))
ai=aO<<(uint(e)%32)|aW
B=ai+ag-aV
ct= *_i32(a,uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[89]))
cu= *_i32(a,uint32(B&g<<(uint(h)%32))+uint32(_consts[90]))
cv= *_i32(a,uint32(int32(uint32(B)>>(uint(i)%32))&b)+uint32(_consts[91]))
cw= *_i32(a,uint32(int32(uint32(B)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+56)=ct^cu^cv^cw
aX=af<<(uint(c)%32)
aj=aX|int32(uint32(aT)>>(uint(e)%32))
aY=930724254
C=ah-aj+aY
cx= *_i32(a,uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[89]))
cy= *_i32(a,uint32(C&g<<(uint(h)%32))+uint32(_consts[90]))
cz= *_i32(a,uint32(int32(uint32(C)>>(uint(i)%32))&b)+uint32(_consts[91]))
cA= *_i32(a,uint32(int32(uint32(C)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+68)=cx^cy^cz^cA
aZ=ag<<(uint(c)%32)
ak=aZ|int32(uint32(aR)>>(uint(e)%32))
D=ai+ak-aY
cB= *_i32(a,uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[89]))
cC= *_i32(a,uint32(D&g<<(uint(h)%32))+uint32(_consts[90]))
cD= *_i32(a,uint32(int32(uint32(D)>>(uint(i)%32))&b)+uint32(_consts[91]))
cE= *_i32(a,uint32(int32(uint32(D)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+64)=cB^cC^cD^cE
a0=int32(uint32(ah)>>(uint(c)%32))
al=aW<<(uint(e)%32)|a0
a1=1861448508
E=al-aj+a1
cF= *_i32(a,uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[89]))
cG= *_i32(a,uint32(E&g<<(uint(h)%32))+uint32(_consts[90]))
cH= *_i32(a,uint32(int32(uint32(E)>>(uint(i)%32))&b)+uint32(_consts[91]))
cI= *_i32(a,uint32(int32(uint32(E)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+76)=cF^cG^cH^cI
a2=int32(uint32(ai)>>(uint(c)%32))
am=aU<<(uint(e)%32)|a2
F=am+ak-a1
cJ= *_i32(a,uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[89]))
cK= *_i32(a,uint32(F&g<<(uint(h)%32))+uint32(_consts[90]))
cL= *_i32(a,uint32(int32(uint32(F)>>(uint(i)%32))&b)+uint32(_consts[91]))
cM= *_i32(a,uint32(int32(uint32(F)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+72)=cJ^cK^cL^cM
a3=aj<<(uint(c)%32)
an=a3|int32(uint32(aZ)>>(uint(e)%32))
a4=572070280
G=al-an-a4
cN= *_i32(a,uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[89]))
cO= *_i32(a,uint32(G&g<<(uint(h)%32))+uint32(_consts[90]))
cP= *_i32(a,uint32(int32(uint32(G)>>(uint(i)%32))&b)+uint32(_consts[91]))
cQ= *_i32(a,uint32(int32(uint32(G)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+84)=cN^cO^cP^cQ
a5=ak<<(uint(c)%32)
ao=a5|int32(uint32(aX)>>(uint(e)%32))
H=am+ao+a4
cR= *_i32(a,uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[89]))
cS= *_i32(a,uint32(H&g<<(uint(h)%32))+uint32(_consts[90]))
cT= *_i32(a,uint32(int32(uint32(H)>>(uint(i)%32))&b)+uint32(_consts[91]))
cU= *_i32(a,uint32(int32(uint32(H)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+80)=cR^cS^cT^cU
a6=int32(uint32(al)>>(uint(c)%32))
ap=a2<<(uint(e)%32)|a6
a7=1144140559
I=ap-an-a7
cV= *_i32(a,uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[89]))
cW= *_i32(a,uint32(I&g<<(uint(h)%32))+uint32(_consts[90]))
cX= *_i32(a,uint32(int32(uint32(I)>>(uint(i)%32))&b)+uint32(_consts[91]))
cY= *_i32(a,uint32(int32(uint32(I)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+92)=cV^cW^cX^cY
a8=int32(uint32(am)>>(uint(c)%32))
aq=a0<<(uint(e)%32)|a8
J=aq+ao+a7
cZ= *_i32(a,uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[89]))
c0= *_i32(a,uint32(J&g<<(uint(h)%32))+uint32(_consts[90]))
c1= *_i32(a,uint32(int32(uint32(J)>>(uint(i)%32))&b)+uint32(_consts[91]))
c2= *_i32(a,uint32(int32(uint32(J)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+88)=cZ^c0^c1^c2
a9=an<<(uint(c)%32)
ar=a9|int32(uint32(a5)>>(uint(e)%32))
ba=2006686179
K=ap-ar+ba
c3= *_i32(a,uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[89]))
c4= *_i32(a,uint32(K&g<<(uint(h)%32))+uint32(_consts[90]))
c5= *_i32(a,uint32(int32(uint32(K)>>(uint(i)%32))&b)+uint32(_consts[91]))
c6= *_i32(a,uint32(int32(uint32(K)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+100)=c3^c4^c5^c6
bb=ao<<(uint(c)%32)
as=bb|int32(uint32(a3)>>(uint(e)%32))
L=aq+as-ba
c7= *_i32(a,uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[89]))
c8= *_i32(a,uint32(L&g<<(uint(h)%32))+uint32(_consts[90]))
c9= *_i32(a,uint32(int32(uint32(L)>>(uint(i)%32))&b)+uint32(_consts[91]))
da= *_i32(a,uint32(int32(uint32(L)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+96)=c7^c8^c9^da
bc=int32(uint32(ap)>>(uint(c)%32))
at=a8<<(uint(e)%32)|bc
bd=281594938
N=at-ar-bd
db= *_i32(a,uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[89]))
dc= *_i32(a,uint32(N&g<<(uint(h)%32))+uint32(_consts[90]))
dd= *_i32(a,uint32(int32(uint32(N)>>(uint(i)%32))&b)+uint32(_consts[91]))
de= *_i32(a,uint32(int32(uint32(N)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+108)=db^dc^dd^de
be=int32(uint32(aq)>>(uint(c)%32))
au=a6<<(uint(e)%32)|be
O=au+as+bd
df= *_i32(a,uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[89]))
dg= *_i32(a,uint32(O&g<<(uint(h)%32))+uint32(_consts[90]))
dh= *_i32(a,uint32(int32(uint32(O)>>(uint(i)%32))&b)+uint32(_consts[91]))
di= *_i32(a,uint32(int32(uint32(O)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+104)=df^dg^dh^di
bf=ar<<(uint(c)%32)|int32(uint32(bb)>>(uint(e)%32))
bg=563189875
P=at-bf-bg
dj= *_i32(a,uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[89]))
dk= *_i32(a,uint32(P&g<<(uint(h)%32))+uint32(_consts[90]))
dl= *_i32(a,uint32(int32(uint32(P)>>(uint(i)%32))&b)+uint32(_consts[91]))
dm= *_i32(a,uint32(int32(uint32(P)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+116)=dj^dk^dl^dm
bh=as<<(uint(c)%32)|int32(uint32(a9)>>(uint(e)%32))
Q=au+bh+bg
dn= *_i32(a,uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[89]))
do= *_i32(a,uint32(Q&g<<(uint(h)%32))+uint32(_consts[90]))
dp= *_i32(a,uint32(int32(uint32(Q)>>(uint(i)%32))&b)+uint32(_consts[91]))
dq= *_i32(a,uint32(int32(uint32(Q)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+112)=dn^do^dp^dq
bi=1126379749
R=be<<(uint(e)%32)|int32(uint32(at)>>(uint(c)%32))-bf-bi
dr= *_i32(a,uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[89]))
ds= *_i32(a,uint32(R&g<<(uint(h)%32))+uint32(_consts[90]))
dt= *_i32(a,uint32(int32(uint32(R)>>(uint(i)%32))&b)+uint32(_consts[91]))
du= *_i32(a,uint32(int32(uint32(R)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+124)=dr^ds^dt^du
S=bc<<(uint(e)%32)|int32(uint32(au)>>(uint(c)%32))+bh+bi
dv= *_i32(a,uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[89]))
dw= *_i32(a,uint32(S&g<<(uint(h)%32))+uint32(_consts[90]))
dx= *_i32(a,uint32(int32(uint32(S)>>(uint(i)%32))&b)+uint32(_consts[91]))
dy= *_i32(a,uint32(int32(uint32(S)>>(uint(j)%32))&b)+uint32(_consts[92]))
*_i32(a,uint32(d)+120)=dv^dw^dx^dy
return 1
}
func Fn23040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bn,bo,bp,e,d,aD,bq,br,aE,bs,aF,bt,aG,aH,bu,H int32
var aI,I,J,bv,bw,bx,aJ,by,aK,bz,bA,bB,t,bC,bD,aL int32
var aM,K,aN,aO,aP,L,aQ,bE,bF,aR,aS,aT,aU,aV,aW,aX int32
var u,bG,bH,N,O,P,aY,bI,bJ,aZ,a0,Q,a1,h,v,R int32
var S,T,U,V,W,k,l,bK,i,j,bL,bM,X,Y,Z,aa int32
var bN,w,ab,a2,bO,bP,bQ,x,y,bR,ac,ad,bS,bT,a3,ae int32
var bU,af,q,a4,ag,ah,ai,z,A,bV,r,s,bW,bX,B,aj int32
var a5,bY,bZ,C,ak,a6,b0,b1,D,al,a7,b2,b3,E,am,a8 int32
var b4,b5,F,a9,b6,b7,an,g,ao,ba,b,bb,b8,b9,ca,cb int32
var cc,bc,cd,ce,cf,G,cg,ch,ci,cj,ck,ap,cl,cm,cn,aq int32
var co,cp,cq,cr,ar,c,as,cs,at,ct,cu,cv,cw,o,bd,cx int32
var cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN int32
var au,cO,cP,cQ,cR,cS,av,aw,cT,cU,ax,cV,ay,cW,az,aA int32
var cX,aB,cY,cZ,c0,be,c1,c2,c3,f,c4,c5,c6,c7,c8,c9 int32
var da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,p,dm,dn,do int32
var bf,dp,bg,dq,dr,bh,ds,dt,du,aC,dv,dw,n int32
var bi,bj,bk,bl,bm int64
_,_,_,_,_,_=bR,cm,cI,cK,dg,di
bn=m.G0
bo=m.G4
if bn-bo<65536{goto B
}
bp=m.G0
e=bp-48
m.G0=e
d= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(d)+24)
if aD&16!=0{goto j
}
bq=int32(*_u8(a,uint32(d)+181))
if bq!=0{goto j
}
br= *_i32(a,uint32(d)+16)
aE= *_i32(a,uint32(br)+12)
bs=int32(*_u8(a,uint32(aE)+77))
*_u8(a,uint32(d)+84)=uint8(bs)
aF=l0+4
bt=int32(*_u8(a,uint32(aE)+78))
if bt&1==0{goto C
}
D:H= *_i32(a,uint32(d)+20)
if 2<=H{goto E
}
F:if aD&1==0{goto G
}
H:bA=int32(*_u8(a,uint32(d)+95))
if bA==0{goto j
}
bB= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=bB|16
j:t=Fn23050(m,d,l2,l3)
a=m.M
if t==0{goto I
}
dq=int32(*_u8(a,uint32(t)+43))
if dq!=1{n=t
goto d
}
dr=int32(*_u8(a,uint32(l0)+22))
if dr&4==0{n=t
goto d
}
J:if l1&1!=0{goto K
}
aC=8951825
L:if l3!=0{goto M
}
*_i32(a,uint32(e)+4)=l2
*_i32(a,uint32(e))=aC
Fn22913(m,l0,8623275,e)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
f:n=0
d:m.G0=e+48
return n
B:base.Wasm_trap_unreachable()
for{}
b:if 1<uint32(l1){n=0
goto d
}
dt=int32(*_u16(a,uint32(l0)+27))
du=dt|256
*_u16(a,uint32(l0)+27)=uint16(du)
goto J
o: *_i32(a,uint32(l0)+12)=bh
ds= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=ds+1
goto f
C:aG=0
aH=Fn23049(m,d,aG,aF,aG)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if aH!=0{bh=aH
goto o
}
goto D
a:return 0
E:aI=4
I=H<<(uint(aI)%32)-aI
J=H+1
N:bv= *_i32(a,uint32(d)+16)
bw= *_i32(a,uint32(bv+I))
bx=int32(*_u8(a,uint32(bw)+78))
if bx&1==0{goto O
}
P:aK=J-1
if 2<uint32(aK){I=I-16
J=aK
goto N
}
goto F
O:aJ=Fn23049(m,d,J-2,aF,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if aJ!=0{bh=aJ
goto o
}
goto P
G:bz= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=bz& -2
goto H
I:bC=int32(*_u8(a,uint32(l0)+22))
if bC&4!=0{goto b
}
bD=int32(*_u8(a,uint32(d)+181))
if bD!=0{goto b
}
aL=int32(*_u8(a,uint32(l2)))
if aL==0{goto Q
}
aM=aL
K=l2+1
aN=0
R:aO=(aN+aM&223)* -1640531535
aP=int32(*_u8(a,uint32(K)))
if aP!=0{aM=aP
K=K+1
aN=aO
goto R
}
L=aO
S:aQ= *_i32(a,uint32(d)+400)
if aQ!=0{goto T
}
aS=d+392
aT=d+396
U:aU=28167332
aV= *_i32(a,uint32(aS))
if aV==0{Q=aU
goto k
}
aW=aT
aX=aV
V:u= *_i32(a,uint32(aW))
bG= *_i32(a,uint32(u)+16)
if L!=bG{goto p
}
bH= *_i32(a,uint32(u)+12)
N=bH
O=l2
W:P=int32(*_u8(a,uint32(N)))
aY=int32(*_u8(a,uint32(O)))
if P==aY{goto X
}
bI=int32(*_u8(a,uint32(P)+uint32(_consts[93])))
bJ=int32(*_u8(a,uint32(aY)+uint32(_consts[93])))
if bI!=bJ{goto p
}
Y:aZ=1
N=N+aZ
O=O+aZ
goto W
Q:L=0
goto S
T:bE= *_i32(a,uint32(d)+388)
bF=base.I32_rem_u_s(L,bE)
aR=aQ+bF<<3
aS=aR
aT=aR+4
goto U
k:a1= *_i32(a,uint32(Q)+8)
if a1!=0{g=a1
goto l
}
h=0
v=int32(*_u8(a,uint32(l2)))
if v==h{goto Z
}
if v&223!=80{goto aa
}
R=int32(*_u8(a,uint32(l2)+1))
if R==0{goto ab
}
if R&223!=82{goto ac
}
S=int32(*_u8(a,uint32(l2)+2))
if S==0{goto ad
}
if S&223!=65{goto ae
}
T=int32(*_u8(a,uint32(l2)+3))
if T==0{goto af
}
if T&223!=71{goto ag
}
U=int32(*_u8(a,uint32(l2)+4))
if U==0{goto ah
}
if U&223!=77{goto ai
}
V=int32(*_u8(a,uint32(l2)+5))
if V==0{goto aj
}
if V&223!=65{goto ak
}
W=int32(*_u8(a,uint32(l2)+6))
if W==0{goto al
}
if W==95{goto am
}
k=W+24560192
l=9155398
e:bK=int32(*_u8(a,uint32(k)))
i=l
j=bK
c:bL=int32(*_u8(a,uint32(i)))
bM=int32(*_u8(a,uint32(bL)+uint32(_consts[93])))
if j!=bM{af=v
goto q
}
am:X=65
Y=0
an:Z=int32(uint32(X+Y)>>1)
aa=Z<<4
bN= *_i32(a,uint32(aa)+uint32(_consts[94]))
w=0
ao:ab=int32(*_u8(a,uint32(l2+w+7)))
a2=int32(*_u8(a,uint32(w+bN)))
if ab==a2{goto ap
}
bP=int32(*_u8(a,uint32(ab)+uint32(_consts[93])))
bQ=int32(*_u8(a,uint32(a2)+uint32(_consts[93])))
x=bP-bQ
if x!=0{goto aq
}
ar:w=w+1
goto ao
as:Q=aU
goto k
p:a0=aX-1
if a0!=0{aW=u
aX=a0
goto V
}
goto as
X:if P!=0{goto Y
}
Q=u
goto k
l:ao= *_i32(a,uint32(g))
*_i32(a,uint32(e)+44)=0
ba= *_i32(a,uint32(g)+20)
if ba!=0{n=ba
goto d
}
b= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(ao)+4)
if bb!=0{goto at
}
au:if b!=0{goto av
}
cb= *(*int32)(unsafe.Add(a,_consts[95]))
if cb!=0{goto aw
}
cp= *(*int32)(unsafe.Add(a,_consts[96]))
cq=m.T0[cp].(func(*base.Module,int32)int32)(m,80)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
ar=cq
ax:if ar==0{goto b
}
c=ar
r:base.MemoryFill(m,c,int32(0),int32(80))
as= *_i32(a,uint32(g)+4)
if as!=0{goto ay
}
az:bd=0
*_i32(a,uint32(c))=bd
if b==bd{goto s
}
cx= *_i32(a,uint32(b)+356)
if uint32(cx)<=uint32(c){goto t
}
cy= *_i32(a,uint32(b)+348)
if uint32(cy)<=uint32(c){goto aA
}
cA= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(cA){goto t
}
cB= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=cB
*_i32(a,uint32(b)+336)=c
goto b
q:q=0
a4=af&255
if a4==q{goto aB
}
if af&223!=74{goto aC
}
ag=int32(*_u8(a,uint32(l2)+1))
if ag==0{goto aD
}
if ag&223!=83{goto aE
}
ah=int32(*_u8(a,uint32(l2)+2))
if ah==0{goto aF
}
if ah&223!=79{goto aG
}
ai=int32(*_u8(a,uint32(l2)+3))
if ai==0{goto aH
}
if ai&223==78{goto aI
}
z=ai+24560192
A=8711139
m:bV=int32(*_u8(a,uint32(z)))
r=A
s=bV
g:bW=int32(*_u8(a,uint32(r)))
bX=int32(*_u8(a,uint32(bW)+uint32(_consts[93])))
if s!=bX{goto b
}
aI:B=0
aJ:aj=int32(*_u8(a,uint32(B)+uint32(_consts[97])))
a5=int32(*_u8(a,uint32(l2+B)))
if aj==a5{goto aK
}
bY=int32(*_u8(a,uint32(aj)+uint32(_consts[93])))
bZ=int32(*_u8(a,uint32(a5)+uint32(_consts[93])))
if bY==bZ{goto u
}
C=0
aL:ak=int32(*_u8(a,uint32(C)+uint32(_consts[98])))
a6=int32(*_u8(a,uint32(l2+C)))
if ak!=a6{goto aM
}
if ak==0{goto aN
}
aO:C=C+1
goto aL
Z:i=9155392
j=h
goto c
aa:k=v+24560192
l=9155392
goto e
ab:i=9155393
j=h
goto c
ac:k=R+24560192
l=9155393
goto e
ad:i=9155394
j=h
goto c
ae:k=S+24560192
l=9155394
goto e
af:i=9155395
j=h
goto c
ag:k=T+24560192
l=9155395
goto e
ah:i=9155396
j=h
goto c
ai:k=U+24560192
l=9155396
goto e
aj:i=9155397
j=h
goto c
ak:k=V+24560192
l=9155397
goto e
al:i=9155398
j=h
goto c
v:if ae!=0{g=ae
goto l
}
bU=int32(*_u8(a,uint32(l2)))
af=bU
goto q
w:ae=a3
goto v
aP:bS=Fn23074(m,d,l2,24565184,aa+24565296,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
a3=bS
goto w
aq:y=0
bR=base.B2i32(x<y)
if x<y{goto aQ
}
ac=Z+1
aR:if x<y{goto aS
}
ad=X
aT:if ac<=ad{X=ad
Y=ac
goto an
}
a3=y
goto w
ap:if ab!=0{goto ar
}
bO=int32(*_u8(a,uint32(aa)+uint32(_consts[99])))
if bO&48!=0{goto aP
}
ae=0
goto v
aQ:ac=Y
goto aR
aS:ad=Z-1
goto aT
aB:r=8711136
s=q
goto g
aC:z=a4+24560192
A=8711136
goto m
aD:r=8711137
s=q
goto g
aE:z=ag+24560192
A=8711137
goto m
aF:r=8711138
s=q
goto g
aG:z=ah+24560192
A=8711138
goto m
aH:r=8711139
s=q
goto g
x:if an==0{goto b
}
g=an
goto l
h:a9=0
b6=Fn23074(m,d,F,27913408,a9,a9)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
an=b6
goto x
u:B=B+1
goto aJ
aK:if aj!=0{goto u
}
F=8835221
goto h
aU:D=0
aV:al=int32(*_u8(a,uint32(D)+uint32(_consts[100])))
a7=int32(*_u8(a,uint32(l2+D)))
if al!=a7{goto aW
}
if al==0{goto aX
}
aY:D=D+1
goto aV
aN:F=8967393
goto h
aM:b0=int32(*_u8(a,uint32(ak)+uint32(_consts[93])))
b1=int32(*_u8(a,uint32(a6)+uint32(_consts[93])))
if b0==b1{goto aO
}
goto aU
aZ:E=0
a0:am=int32(*_u8(a,uint32(E)+uint32(_consts[101])))
a8=int32(*_u8(a,uint32(l2+E)))
if am!=a8{goto a1
}
if am==0{goto a2
}
a3:E=E+1
goto a0
aX:F=8835231
goto h
aW:b2=int32(*_u8(a,uint32(al)+uint32(_consts[93])))
b3=int32(*_u8(a,uint32(a7)+uint32(_consts[93])))
if b2==b3{goto aY
}
goto aZ
a2:F=8967403
goto h
a1:b4=int32(*_u8(a,uint32(am)+uint32(_consts[93])))
b5=int32(*_u8(a,uint32(a8)+uint32(_consts[93])))
if b4==b5{goto a3
}
an=0
goto x
at:b8= *_i32(a,uint32(ao)+8)
if bb!=b8{goto b
}
goto au
av:b9=Fn22872(m,b,80)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
ar=b9
goto ax
aw:cc= *(*int32)(unsafe.Add(a,_consts[102]))
bc=m.T0[cc].(func(*base.Module,int32)int32)(m,80)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[103]))
if uint32(ce)<=79{goto a4
}
a5:bi= *(*int64)(unsafe.Add(a,_consts[104]))
if bi<=0{goto n
}
bj=base.I64_extend_i32_s(bc)
bk=int64(*(*uint32)(unsafe.Add(a,_consts[105])))
if bi-bj<=bk{goto a6
}
*(*int32)(unsafe.Add(a,_consts[106]))=0
n:cf= *(*int32)(unsafe.Add(a,_consts[96]))
G=m.T0[cf].(func(*base.Module,int32)int32)(m,bc)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if G==0{goto b
}
ch= *(*int32)(unsafe.Add(a,_consts[107]))
ci=m.T0[ch].(func(*base.Module,int32)int32)(m,G)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *(*int32)(unsafe.Add(a,_consts[105]))
ap=ci+ck
*(*int32)(unsafe.Add(a,_consts[105]))=ap
cl= *(*int32)(unsafe.Add(a,_consts[108]))
if uint32(cl)<uint32(ap){goto a7
}
a8:cm=28166884
cn= *(*int32)(unsafe.Add(a,_consts[109]))
aq=cn+1
*(*int32)(unsafe.Add(a,_consts[109]))=aq
co= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(aq)<=uint32(co){c=G
goto r
}
*(*int32)(unsafe.Add(a,_consts[110]))=aq
c=G
goto r
a4: *(*int32)(unsafe.Add(a,_consts[103]))=80
goto a5
a6: *(*int32)(unsafe.Add(a,_consts[106]))=1
bl= *(*int64)(unsafe.Add(a,_consts[111]))
if bl==0{goto n
}
if bk<bl-bj{goto n
}
goto b
a7: *(*int32)(unsafe.Add(a,_consts[108]))=ap
goto a8
a9:if at!=0{goto ba
}
bb: *_i32(a,uint32(g)+20)=c
*_i32(a,uint32(c))=o
au=1
*_u8(a,uint32(c)+43)=uint8(au)
*_i32(a,uint32(c)+24)=au
cO=65535
*_u16(a,uint32(c)+32)=uint16(cO)
cP= *_i32(a,uint32(b)+16)
cQ= *_i32(a,uint32(cP)+12)
*_i32(a,uint32(c)+60)=cQ
cR= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=cR|32768
cS=Fn37997(m,o)
a=m.M
av=cS+au
aw=Fn22872(m,b,base.I64_extend_i32_u(av))
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if aw==0{goto y
}
if av==0{goto y
}
base.MemoryCopy(m,aw,o,av)
y:Fn23051(m,l0,c,aw)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
ax=0
Fn23051(m,l0,c,ax)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
ay= *_i32(a,uint32(c))
if ay==0{aB=ax
goto z
}
cW=Fn37997(m,ay)
a=m.M
az=cW+1
aA=Fn22872(m,b,base.I64_extend_i32_u(az))
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if aA==0{aB=ax
goto z
}
if az!=0{goto bc
}
bd:aB=aA
z:Fn23051(m,l0,c,aB)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=cZ+1
c0= *_i32(a,uint32(ao)+8)
be=Fn23052(m,b,c,g,c0,e+44)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=c2-1
if be==0{goto be
}
f= *_i32(a,uint32(e)+44)
*_i32(a,uint32(e)+32)=f
Fn22913(m,l0,8635152,e+32)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(l0)+12)=be
if f==0{goto i
}
c5= *_i32(a,uint32(b)+356)
if uint32(c5)<=uint32(f){goto A
}
c6= *_i32(a,uint32(b)+348)
if uint32(c6)<=uint32(f){goto bf
}
c8= *_i32(a,uint32(b)+352)
if uint32(f)<uint32(c8){goto A
}
c9= *_i32(a,uint32(b)+336)
*_i32(a,uint32(f))=c9
*_i32(a,uint32(b)+336)=f
i:p= *_i32(a,uint32(g)+20)
if p==0{goto f
}
dm= *_i32(a,uint32(p)+28)
*_i32(a,uint32(p)+28)=dm|16384
dn= *_i32(a,uint32(b)+528)
if dn==0{goto bg
}
bh:Fn22849(m,b,p)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bi:bg=0
*_i32(a,uint32(g)+20)=bg
n=bg
goto d
ay:cs=Fn37997(m,as)
a=m.M
at=cs+1
bm=base.I64_extend_i32_u(at)
if b!=0{goto bj
}
cv=Fn22859(m,bm)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
o=cv
bk:if o!=0{goto a9
}
goto az
bj:ct=Fn22872(m,b,bm)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
o=ct
goto bk
s:cE= *(*int32)(unsafe.Add(a,_consts[95]))
if cE!=0{goto bl
}
bm:cM= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[cM].(func(*base.Module,int32))(m,c)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto b
t:cC= *_i32(a,uint32(b)+528)
if cC==0{goto s
}
Fn22852(m,b,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto b
aA:cz= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=cz
*_i32(a,uint32(b)+344)=c
goto b
bl:cF= *(*int32)(unsafe.Add(a,_consts[107]))
cG=m.T0[cF].(func(*base.Module,int32)int32)(m,c)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=28166848
cJ= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=cJ-cG
cK=28166884
cL= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=cL-1
goto bm
ba:base.MemoryCopy(m,o,as,at)
goto bb
bc:base.MemoryCopy(m,aA,ay,az)
goto bd
be:c3= *_i32(a,uint32(g)+20)
n=c3
goto d
A:da= *_i32(a,uint32(b)+528)
if da!=0{goto bn
}
dc= *(*int32)(unsafe.Add(a,_consts[95]))
if dc!=0{goto bo
}
bp:dk= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[dk].(func(*base.Module,int32))(m,f)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto i
bf:c7= *_i32(a,uint32(b)+344)
*_i32(a,uint32(f))=c7
*_i32(a,uint32(b)+344)=f
goto i
bn:Fn22852(m,b,f)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto i
bo:dd= *(*int32)(unsafe.Add(a,_consts[107]))
de=m.T0[dd].(func(*base.Module,int32)int32)(m,f)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg=28166848
dh= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=dh-de
di=28166884
dj= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=dj-1
goto bp
bg:do= *_i32(a,uint32(p)+24)
bf=do-1
*_i32(a,uint32(p)+24)=bf
if bf!=0{goto bi
}
goto bh
K:aC=8436689
goto L
M: *_i32(a,uint32(e)+24)=l2
*_i32(a,uint32(e)+20)=l3
*_i32(a,uint32(e)+16)=aC
Fn22913(m,l0,8610032,e+16)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto f
goto f
}
func Fn27050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,i7,b,r,s,i8,i9,ja,jb,jc,jd,je,jf,jg,jh,ji int32
var jj,jk,jl,e,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU int32
var bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca int32
var cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq int32
var cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG int32
var cH,cI,k,l,cJ,n,cK,cL,o,cM,p,cN,cO,cP,cQ,cR int32
var cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7 int32
var c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn int32
var do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD int32
var dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,jm int32
var dT,t,i,dU,j,dV,dW,dX,dY,jn,dZ,d0,d1,d2,d3,d4 int32
var d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek int32
var el,em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA int32
var eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ int32
var eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,g,jo int32
var e5,h,q,jp,e6,jq,e7,jr,e8,js,jt,ju,jv,jw,jx,jy int32
var jz,jA,jB,jC,jD,jE,jF,jG,jH int32
var d,c,jI,jJ,jK,jL,jM,jN,jO,jP,jQ,jR,jS,jT,jU,jV int64
var jW,jX,u,e9,fa,v,fb,fc,fd,w,fe,ff,x,fg,fh,fi int64
var y,fj,fk,z,fl,fm,fn,A,fo,fp,B,fq,fr,fs,C,ft int64
var fu,D,fv,fw,fx,E,fy,fz,F,fA,fB,fC,G,fD,fE,H int64
var fF,fG,fH,I,fI,fJ,J,fK,fL,fM,K,fN,fO,L,fP,fQ int64
var fR,N,fS,fT,O,fU,fV,fW,P,fX,fY,Q,fZ,f0,f1,R int64
var f2,f3,S,f4,f5,f6,T,f7,f8,U,f9,ga,gb,V,gc,gd int64
var W,ge,gf,gg,X,gh,gi,Y,gj,gk,gl,Z,gm,gn,aa,gp int64
var gq,gr,jY,jZ,j0,j1,j2,j3,j4,j5,j6,j7,j8,j9,ab,gs int64
var gt,ac,gu,gv,gw,ad,gx,gy,ae,gz,gA,gB,af,gC,gD,ag int64
var gE,gF,gG,ah,gH,gI,ai,gJ,gK,gL,aj,gM,gN,ak,gO,gP int64
var gQ,al,gR,gS,am,gT,gU,gV,an,gW,gX,ao,gY,gZ,g0,ap int64
var g1,g2,aq,g3,g4,g5,ar,g6,g7,as,g8,g9,ha,at,hb,hc int64
var au,hd,he,hf,av,hg,hh,aw,hi,hj,hk,ax,hl,hm,ay,hn int64
var ho,hp,az,hq,hr,aA,hs,ht,hu,aB,hv,hw,aC,hx,hy,hz int64
var aD,hA,hB,aE,hC,hD,hE,aF,hF,hG,aG,hH,hI,hJ,ka,kb int64
var kc,kd,ke,kf,kg,kh,ki,kj,kk,aH,hK,hL,aI,hM,hN,hO int64
var aJ,hP,hQ,aK,hR,hS,hT,aL,hU,hV,aM,hW,hX,hY,aN,hZ int64
var h0,aO,h1,h2,h3,aP,h4,h5,aQ,h6,h7,h8,aR,h9,ia,aS int64
var ib,ic,id,aT,ie,ig,aU,ih,ii,ij,aV,ik,il,aW,im,in int64
var io,aX,ip,iq,aY,ir,is,it,aZ,iu,iv,a0,iw,ix,iy,a1 int64
var iz,iA,a2,iB,iC,iD,a3,iE,iF,a4,iG,iH,iI,a5,iJ,iK int64
var a6,iL,iM,iN,a7,iO,iP,a8,iQ,iR,iS,a9,iT,iU,ba,iV int64
var iW,iX,bb,iY,iZ,bc,i0,i1,i2,kl,km,kn,i3,ko,kp,i4 int64
var kq,kr,i5,ks,kt,ku,i6,kv,kw int64
f=0
i7=m.G0
b=i7+ -64
m.G0=b
r= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1))=r
s= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+4)=s
i8= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+8)=i8
i9= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+12)=i9
ja= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+16)=ja
jb= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+20)=jb
jc= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+24)=jc
jd= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+28)=jd
je= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+32)=je
jf= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+36)=jf
jg= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+40)=jg
jh= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+44)=jh
ji= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+48)=ji
jj= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+52)=jj
jk= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+56)=jk
jl= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+60)=jl
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
e=l2<<8+25277216
bd= *_i32(a,uint32(e-2312))
be= *_i32(a,uint32(e-2552))
c=base.I64_extend_i32_u(l2)
jI=(d+base.I64_extend_i32_s(bd*r)+base.I64_extend_i32_s(f-be*s))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(jI)
jJ=(base.I64_extend_i32_s(bd*s)+(d+base.I64_extend_i32_s(r*be)))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(jJ)
bf= *_i32(a,uint32(e-2520))
bg= *_i32(a,uint32(l1)+12)
bh= *_i32(a,uint32(e-2344))
bi= *_i32(a,uint32(l1)+8)
jK=(base.I64_extend_i32_s(f-bf*bg)+(d+base.I64_extend_i32_s(bh*bi)))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(jK)
jL=(base.I64_extend_i32_s(bh*bg)+(d+base.I64_extend_i32_s(bi*bf)))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(jL)
bj= *_i32(a,uint32(e-2488))
bk= *_i32(a,uint32(l1)+20)
bl= *_i32(a,uint32(e-2376))
bm= *_i32(a,uint32(l1)+16)
jM=(base.I64_extend_i32_s(f-bj*bk)+(d+base.I64_extend_i32_s(bl*bm)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(jM)
jN=(base.I64_extend_i32_s(bl*bk)+(d+base.I64_extend_i32_s(bm*bj)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(jN)
bn= *_i32(a,uint32(e-2456))
bo= *_i32(a,uint32(l1)+28)
bp= *_i32(a,uint32(e-2408))
bq= *_i32(a,uint32(l1)+24)
jO=(base.I64_extend_i32_s(f-bn*bo)+(d+base.I64_extend_i32_s(bp*bq)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(jO)
jP=(base.I64_extend_i32_s(bp*bo)+(d+base.I64_extend_i32_s(bq*bn)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(jP)
br= *_i32(a,uint32(e-2424))
bs= *_i32(a,uint32(l1)+36)
bt= *_i32(a,uint32(e-2440))
bu= *_i32(a,uint32(l1)+32)
jQ=(base.I64_extend_i32_s(f-br*bs)+(d+base.I64_extend_i32_s(bt*bu)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(jQ)
jR=(base.I64_extend_i32_s(bt*bs)+(d+base.I64_extend_i32_s(bu*br)))>>(uint(c)%64)
*_u32(a,uint32(b)+32)=uint32(jR)
bv= *_i32(a,uint32(l1)+44)
bw= *_i32(a,uint32(e-2472))
bx= *_i32(a,uint32(l1)+40)
by= *_i32(a,uint32(e-2392))
jS=(base.I64_extend_i32_s(bv*bw)+(d+base.I64_extend_i32_s(bx*by)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(jS)
jT=(base.I64_extend_i32_s(f-by*bv)+(d+base.I64_extend_i32_s(bx*bw)))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(jT)
bz= *_i32(a,uint32(l1)+52)
bA= *_i32(a,uint32(e-2504))
bB= *_i32(a,uint32(l1)+48)
bC= *_i32(a,uint32(e-2360))
jU=(base.I64_extend_i32_s(bz*bA)+(d+base.I64_extend_i32_s(bB*bC)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(jU)
jV=(base.I64_extend_i32_s(f-bC*bz)+(d+base.I64_extend_i32_s(bB*bA)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(jV)
bD= *_i32(a,uint32(l1)+60)
bE= *_i32(a,uint32(e-2536))
bF= *_i32(a,uint32(l1)+56)
bG= *_i32(a,uint32(e-2328))
jW=(base.I64_extend_i32_s(bD*bE)+(d+base.I64_extend_i32_s(bF*bG)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(jW)
jX=(base.I64_extend_i32_s(f-bG*bD)+(d+base.I64_extend_i32_s(bF*bE)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(jX)
bH= *_i32(a,uint32(b)+32)
bI= *_i32(a,uint32(b))
bJ=bH+bI
bK=int32(*_i8(a,uint32(l3)+3))
if f<bK{u=1
e9=u<<(uint(base.I64_extend_i32_u(bK)-u)%64)
fa=0-e9
v=base.I64_extend_i32_s(bJ)
fb=e9-u
if v<fb{fc=v
}else{fc=fb
}
if v<fa{fd=fa
}else{fd=fc
}
bL=base.I32_wrap_i64(fd)
}else{bL=bJ
}
*_i32(a,uint32(l1))=bL
bM= *_i32(a,uint32(b)+36)
bN= *_i32(a,uint32(b)+4)
bO=bM+bN
bP=int32(*_i8(a,uint32(l3)+3))
if 0<bP{w=1
fe=w<<(uint(base.I64_extend_i32_u(bP)-w)%64)
ff=0-fe
x=base.I64_extend_i32_s(bO)
fg=fe-w
if x<fg{fh=x
}else{fh=fg
}
if x<ff{fi=ff
}else{fi=fh
}
bQ=base.I32_wrap_i64(fi)
}else{bQ=bO
}
*_i32(a,uint32(l1)+4)=bQ
bR= *_i32(a,uint32(b)+40)
bS= *_i32(a,uint32(b)+8)
bT=bR+bS
bU=int32(*_i8(a,uint32(l3)+3))
if 0<bU{y=1
fj=y<<(uint(base.I64_extend_i32_u(bU)-y)%64)
fk=0-fj
z=base.I64_extend_i32_s(bT)
fl=fj-y
if z<fl{fm=z
}else{fm=fl
}
if z<fk{fn=fk
}else{fn=fm
}
bV=base.I32_wrap_i64(fn)
}else{bV=bT
}
*_i32(a,uint32(l1)+8)=bV
bW= *_i32(a,uint32(b)+44)
bX= *_i32(a,uint32(b)+12)
bY=bW+bX
bZ=int32(*_i8(a,uint32(l3)+3))
if 0<bZ{A=1
fo=A<<(uint(base.I64_extend_i32_u(bZ)-A)%64)
fp=0-fo
B=base.I64_extend_i32_s(bY)
fq=fo-A
if B<fq{fr=B
}else{fr=fq
}
if B<fp{fs=fp
}else{fs=fr
}
b0=base.I32_wrap_i64(fs)
}else{b0=bY
}
*_i32(a,uint32(l1)+12)=b0
b1= *_i32(a,uint32(b)+48)
b2= *_i32(a,uint32(b)+16)
b3=b1+b2
b4=int32(*_i8(a,uint32(l3)+3))
if 0<b4{C=1
ft=C<<(uint(base.I64_extend_i32_u(b4)-C)%64)
fu=0-ft
D=base.I64_extend_i32_s(b3)
fv=ft-C
if D<fv{fw=D
}else{fw=fv
}
if D<fu{fx=fu
}else{fx=fw
}
b5=base.I32_wrap_i64(fx)
}else{b5=b3
}
*_i32(a,uint32(l1)+16)=b5
b6= *_i32(a,uint32(b)+52)
b7= *_i32(a,uint32(b)+20)
b8=b6+b7
b9=int32(*_i8(a,uint32(l3)+3))
if 0<b9{E=1
fy=E<<(uint(base.I64_extend_i32_u(b9)-E)%64)
fz=0-fy
F=base.I64_extend_i32_s(b8)
fA=fy-E
if F<fA{fB=F
}else{fB=fA
}
if F<fz{fC=fz
}else{fC=fB
}
ca=base.I32_wrap_i64(fC)
}else{ca=b8
}
*_i32(a,uint32(l1)+20)=ca
cb= *_i32(a,uint32(b)+56)
cc= *_i32(a,uint32(b)+24)
cd=cb+cc
ce=int32(*_i8(a,uint32(l3)+3))
if 0<ce{G=1
fD=G<<(uint(base.I64_extend_i32_u(ce)-G)%64)
fE=0-fD
H=base.I64_extend_i32_s(cd)
fF=fD-G
if H<fF{fG=H
}else{fG=fF
}
if H<fE{fH=fE
}else{fH=fG
}
cf=base.I32_wrap_i64(fH)
}else{cf=cd
}
*_i32(a,uint32(l1)+24)=cf
cg= *_i32(a,uint32(b)+60)
ch= *_i32(a,uint32(b)+28)
ci=cg+ch
cj=int32(*_i8(a,uint32(l3)+3))
if 0<cj{I=1
fI=I<<(uint(base.I64_extend_i32_u(cj)-I)%64)
fJ=0-fI
J=base.I64_extend_i32_s(ci)
fK=fI-I
if J<fK{fL=J
}else{fL=fK
}
if J<fJ{fM=fJ
}else{fM=fL
}
ck=base.I32_wrap_i64(fM)
}else{ck=ci
}
*_i32(a,uint32(l1)+28)=ck
cl=bI-bH
cm=int32(*_i8(a,uint32(l3)+3))
if 0<cm{K=1
fN=K<<(uint(base.I64_extend_i32_u(cm)-K)%64)
fO=0-fN
L=base.I64_extend_i32_s(cl)
fP=fN-K
if L<fP{fQ=L
}else{fQ=fP
}
if L<fO{fR=fO
}else{fR=fQ
}
cn=base.I32_wrap_i64(fR)
}else{cn=cl
}
*_i32(a,uint32(l1)+32)=cn
co=bN-bM
cp=int32(*_i8(a,uint32(l3)+3))
if 0<cp{N=1
fS=N<<(uint(base.I64_extend_i32_u(cp)-N)%64)
fT=0-fS
O=base.I64_extend_i32_s(co)
fU=fS-N
if O<fU{fV=O
}else{fV=fU
}
if O<fT{fW=fT
}else{fW=fV
}
cq=base.I32_wrap_i64(fW)
}else{cq=co
}
*_i32(a,uint32(l1)+36)=cq
cr=bS-bR
cs=int32(*_i8(a,uint32(l3)+3))
if 0<cs{P=1
fX=P<<(uint(base.I64_extend_i32_u(cs)-P)%64)
fY=0-fX
Q=base.I64_extend_i32_s(cr)
fZ=fX-P
if Q<fZ{f0=Q
}else{f0=fZ
}
if Q<fY{f1=fY
}else{f1=f0
}
ct=base.I32_wrap_i64(f1)
}else{ct=cr
}
*_i32(a,uint32(l1)+40)=ct
cu=bX-bW
cv=int32(*_i8(a,uint32(l3)+3))
if 0<cv{R=1
f2=R<<(uint(base.I64_extend_i32_u(cv)-R)%64)
f3=0-f2
S=base.I64_extend_i32_s(cu)
f4=f2-R
if S<f4{f5=S
}else{f5=f4
}
if S<f3{f6=f3
}else{f6=f5
}
cw=base.I32_wrap_i64(f6)
}else{cw=cu
}
*_i32(a,uint32(l1)+44)=cw
cx=b2-b1
cy=int32(*_i8(a,uint32(l3)+3))
if 0<cy{T=1
f7=T<<(uint(base.I64_extend_i32_u(cy)-T)%64)
f8=0-f7
U=base.I64_extend_i32_s(cx)
f9=f7-T
if U<f9{ga=U
}else{ga=f9
}
if U<f8{gb=f8
}else{gb=ga
}
cz=base.I32_wrap_i64(gb)
}else{cz=cx
}
*_i32(a,uint32(l1)+48)=cz
cA=b7-b6
cB=int32(*_i8(a,uint32(l3)+3))
if 0<cB{V=1
gc=V<<(uint(base.I64_extend_i32_u(cB)-V)%64)
gd=0-gc
W=base.I64_extend_i32_s(cA)
ge=gc-V
if W<ge{gf=W
}else{gf=ge
}
if W<gd{gg=gd
}else{gg=gf
}
cC=base.I32_wrap_i64(gg)
}else{cC=cA
}
*_i32(a,uint32(l1)+52)=cC
cD=cc-cb
cE=int32(*_i8(a,uint32(l3)+3))
if 0<cE{X=1
gh=X<<(uint(base.I64_extend_i32_u(cE)-X)%64)
gi=0-gh
Y=base.I64_extend_i32_s(cD)
gj=gh-X
if Y<gj{gk=Y
}else{gk=gj
}
if Y<gi{gl=gi
}else{gl=gk
}
cF=base.I32_wrap_i64(gl)
}else{cF=cD
}
*_i32(a,uint32(l1)+56)=cF
cG=ch-cg
cH=int32(*_i8(a,uint32(l3)+3))
if 0<cH{Z=1
gm=Z<<(uint(base.I64_extend_i32_u(cH)-Z)%64)
gn=0-gm
aa=base.I64_extend_i32_s(cG)
gp=gm-Z
if aa<gp{gq=aa
}else{gq=gp
}
if aa<gn{gr=gn
}else{gr=gq
}
cI=base.I32_wrap_i64(gr)
}else{cI=cG
}
*_i32(a,uint32(l1)+60)=cI
jY= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=jY
jZ= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=jZ
j0= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=j0
j1= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=j1
k=0
l= *_i32(a,uint32(e-2528))
cJ= *_i32(a,uint32(l1)+36)
n= *_i32(a,uint32(e-2336))
cK= *_i32(a,uint32(l1)+32)
j2=(base.I64_extend_i32_s(k-l*cJ)+(d+base.I64_extend_i32_s(n*cK)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(j2)
j3=(base.I64_extend_i32_s(n*cJ)+(d+base.I64_extend_i32_s(l*cK)))>>(uint(c)%64)
*_u32(a,uint32(b)+32)=uint32(j3)
cL= *_i32(a,uint32(l1)+44)
o= *_i32(a,uint32(e-2464))
cM= *_i32(a,uint32(l1)+40)
p= *_i32(a,uint32(e-2400))
j4=(base.I64_extend_i32_s(cL*o)+(d+base.I64_extend_i32_s(cM*p)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(j4)
j5=(base.I64_extend_i32_s(k-p*cL)+(d+base.I64_extend_i32_s(o*cM)))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(j5)
cN= *_i32(a,uint32(l1)+52)
cO= *_i32(a,uint32(l1)+48)
j6=(base.I64_extend_i32_s(n*cN)+(d+base.I64_extend_i32_s(l*cO)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(j6)
j7=(base.I64_extend_i32_s(l*cN)+(d+base.I64_extend_i32_s(k-n*cO)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(j7)
cP= *_i32(a,uint32(l1)+60)
cQ= *_i32(a,uint32(l1)+56)
j8=(base.I64_extend_i32_s(o*cP)+(d+base.I64_extend_i32_s(p*cQ)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(j8)
j9=(base.I64_extend_i32_s(cP*p)+(d+base.I64_extend_i32_s(k-cQ*o)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(j9)
cR= *_i32(a,uint32(b)+16)
cS= *_i32(a,uint32(b))
cT=cR+cS
cU=int32(*_i8(a,uint32(l3)+5))
if k<cU{ab=1
gs=ab<<(uint(base.I64_extend_i32_u(cU)-ab)%64)
gt=0-gs
ac=base.I64_extend_i32_s(cT)
gu=gs-ab
if ac<gu{gv=ac
}else{gv=gu
}
if ac<gt{gw=gt
}else{gw=gv
}
cV=base.I32_wrap_i64(gw)
}else{cV=cT
}
*_i32(a,uint32(l1))=cV
cW= *_i32(a,uint32(b)+20)
cX= *_i32(a,uint32(b)+4)
cY=cW+cX
cZ=int32(*_i8(a,uint32(l3)+5))
if 0<cZ{ad=1
gx=ad<<(uint(base.I64_extend_i32_u(cZ)-ad)%64)
gy=0-gx
ae=base.I64_extend_i32_s(cY)
gz=gx-ad
if ae<gz{gA=ae
}else{gA=gz
}
if ae<gy{gB=gy
}else{gB=gA
}
c0=base.I32_wrap_i64(gB)
}else{c0=cY
}
*_i32(a,uint32(l1)+4)=c0
c1= *_i32(a,uint32(b)+24)
c2= *_i32(a,uint32(b)+8)
c3=c1+c2
c4=int32(*_i8(a,uint32(l3)+5))
if 0<c4{af=1
gC=af<<(uint(base.I64_extend_i32_u(c4)-af)%64)
gD=0-gC
ag=base.I64_extend_i32_s(c3)
gE=gC-af
if ag<gE{gF=ag
}else{gF=gE
}
if ag<gD{gG=gD
}else{gG=gF
}
c5=base.I32_wrap_i64(gG)
}else{c5=c3
}
*_i32(a,uint32(l1)+8)=c5
c6= *_i32(a,uint32(b)+28)
c7= *_i32(a,uint32(b)+12)
c8=c6+c7
c9=int32(*_i8(a,uint32(l3)+5))
if 0<c9{ah=1
gH=ah<<(uint(base.I64_extend_i32_u(c9)-ah)%64)
gI=0-gH
ai=base.I64_extend_i32_s(c8)
gJ=gH-ah
if ai<gJ{gK=ai
}else{gK=gJ
}
if ai<gI{gL=gI
}else{gL=gK
}
da=base.I32_wrap_i64(gL)
}else{da=c8
}
*_i32(a,uint32(l1)+12)=da
db=cS-cR
dc=int32(*_i8(a,uint32(l3)+5))
if 0<dc{aj=1
gM=aj<<(uint(base.I64_extend_i32_u(dc)-aj)%64)
gN=0-gM
ak=base.I64_extend_i32_s(db)
gO=gM-aj
if ak<gO{gP=ak
}else{gP=gO
}
if ak<gN{gQ=gN
}else{gQ=gP
}
dd=base.I32_wrap_i64(gQ)
}else{dd=db
}
*_i32(a,uint32(l1)+16)=dd
de=cX-cW
df=int32(*_i8(a,uint32(l3)+5))
if 0<df{al=1
gR=al<<(uint(base.I64_extend_i32_u(df)-al)%64)
gS=0-gR
am=base.I64_extend_i32_s(de)
gT=gR-al
if am<gT{gU=am
}else{gU=gT
}
if am<gS{gV=gS
}else{gV=gU
}
dg=base.I32_wrap_i64(gV)
}else{dg=de
}
*_i32(a,uint32(l1)+20)=dg
dh=c2-c1
di=int32(*_i8(a,uint32(l3)+5))
if 0<di{an=1
gW=an<<(uint(base.I64_extend_i32_u(di)-an)%64)
gX=0-gW
ao=base.I64_extend_i32_s(dh)
gY=gW-an
if ao<gY{gZ=ao
}else{gZ=gY
}
if ao<gX{g0=gX
}else{g0=gZ
}
dj=base.I32_wrap_i64(g0)
}else{dj=dh
}
*_i32(a,uint32(l1)+24)=dj
dk=c7-c6
dl=int32(*_i8(a,uint32(l3)+5))
if 0<dl{ap=1
g1=ap<<(uint(base.I64_extend_i32_u(dl)-ap)%64)
g2=0-g1
aq=base.I64_extend_i32_s(dk)
g3=g1-ap
if aq<g3{g4=aq
}else{g4=g3
}
if aq<g2{g5=g2
}else{g5=g4
}
dm=base.I32_wrap_i64(g5)
}else{dm=dk
}
*_i32(a,uint32(l1)+28)=dm
dn= *_i32(a,uint32(b)+48)
do= *_i32(a,uint32(b)+32)
dp=dn+do
dq=int32(*_i8(a,uint32(l3)+5))
if 0<dq{ar=1
g6=ar<<(uint(base.I64_extend_i32_u(dq)-ar)%64)
g7=0-g6
as=base.I64_extend_i32_s(dp)
g8=g6-ar
if as<g8{g9=as
}else{g9=g8
}
if as<g7{ha=g7
}else{ha=g9
}
dr=base.I32_wrap_i64(ha)
}else{dr=dp
}
*_i32(a,uint32(l1)+32)=dr
ds= *_i32(a,uint32(b)+52)
dt= *_i32(a,uint32(b)+36)
du=ds+dt
dv=int32(*_i8(a,uint32(l3)+5))
if 0<dv{at=1
hb=at<<(uint(base.I64_extend_i32_u(dv)-at)%64)
hc=0-hb
au=base.I64_extend_i32_s(du)
hd=hb-at
if au<hd{he=au
}else{he=hd
}
if au<hc{hf=hc
}else{hf=he
}
dw=base.I32_wrap_i64(hf)
}else{dw=du
}
*_i32(a,uint32(l1)+36)=dw
dx= *_i32(a,uint32(b)+56)
dy= *_i32(a,uint32(b)+40)
dz=dx+dy
dA=int32(*_i8(a,uint32(l3)+5))
if 0<dA{av=1
hg=av<<(uint(base.I64_extend_i32_u(dA)-av)%64)
hh=0-hg
aw=base.I64_extend_i32_s(dz)
hi=hg-av
if aw<hi{hj=aw
}else{hj=hi
}
if aw<hh{hk=hh
}else{hk=hj
}
dB=base.I32_wrap_i64(hk)
}else{dB=dz
}
*_i32(a,uint32(l1)+40)=dB
dC= *_i32(a,uint32(b)+60)
dD= *_i32(a,uint32(b)+44)
dE=dC+dD
dF=int32(*_i8(a,uint32(l3)+5))
if 0<dF{ax=1
hl=ax<<(uint(base.I64_extend_i32_u(dF)-ax)%64)
hm=0-hl
ay=base.I64_extend_i32_s(dE)
hn=hl-ax
if ay<hn{ho=ay
}else{ho=hn
}
if ay<hm{hp=hm
}else{hp=ho
}
dG=base.I32_wrap_i64(hp)
}else{dG=dE
}
*_i32(a,uint32(l1)+44)=dG
dH=do-dn
dI=int32(*_i8(a,uint32(l3)+5))
if 0<dI{az=1
hq=az<<(uint(base.I64_extend_i32_u(dI)-az)%64)
hr=0-hq
aA=base.I64_extend_i32_s(dH)
hs=hq-az
if aA<hs{ht=aA
}else{ht=hs
}
if aA<hr{hu=hr
}else{hu=ht
}
dJ=base.I32_wrap_i64(hu)
}else{dJ=dH
}
*_i32(a,uint32(l1)+48)=dJ
dK=dt-ds
dL=int32(*_i8(a,uint32(l3)+5))
if 0<dL{aB=1
hv=aB<<(uint(base.I64_extend_i32_u(dL)-aB)%64)
hw=0-hv
aC=base.I64_extend_i32_s(dK)
hx=hv-aB
if aC<hx{hy=aC
}else{hy=hx
}
if aC<hw{hz=hw
}else{hz=hy
}
dM=base.I32_wrap_i64(hz)
}else{dM=dK
}
*_i32(a,uint32(l1)+52)=dM
dN=dy-dx
dO=int32(*_i8(a,uint32(l3)+5))
if 0<dO{aD=1
hA=aD<<(uint(base.I64_extend_i32_u(dO)-aD)%64)
hB=0-hA
aE=base.I64_extend_i32_s(dN)
hC=hA-aD
if aE<hC{hD=aE
}else{hD=hC
}
if aE<hB{hE=hB
}else{hE=hD
}
dP=base.I32_wrap_i64(hE)
}else{dP=dN
}
*_i32(a,uint32(l1)+56)=dP
dQ=dD-dC
dR=int32(*_i8(a,uint32(l3)+5))
if 0<dR{aF=1
hF=aF<<(uint(base.I64_extend_i32_u(dR)-aF)%64)
hG=0-hF
aG=base.I64_extend_i32_s(dQ)
hH=hF-aF
if aG<hH{hI=aG
}else{hI=hH
}
if aG<hG{hJ=hG
}else{hJ=hI
}
dS=base.I32_wrap_i64(hJ)
}else{dS=dQ
}
*_i32(a,uint32(l1)+60)=dS
ka= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ka
kb= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=kb
kc= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=kc
jm= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+40)=jm
dT= *_i32(a,uint32(l1)+20)
t=0
i= *_i32(a,uint32(e-2496))
dU=t-i
j= *_i32(a,uint32(e-2368))
dV= *_i32(a,uint32(l1)+16)
kd=(base.I64_extend_i32_s(dT*dU)+(d+base.I64_extend_i32_s(j*dV)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(kd)
ke=(base.I64_extend_i32_s(j*dT)+(d+base.I64_extend_i32_s(i*dV)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(ke)
dW= *_i32(a,uint32(l1)+28)
dX= *_i32(a,uint32(l1)+24)
kf=(base.I64_extend_i32_s(j*dW)+(d+base.I64_extend_i32_s(i*dX)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(kf)
dY=t-j
kg=(base.I64_extend_i32_s(i*dW)+(d+base.I64_extend_i32_s(dX*dY)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(kg)
jn= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+44)=jn
dZ= *_i32(a,uint32(l1)+52)
d0= *_i32(a,uint32(l1)+48)
kh=(base.I64_extend_i32_s(dZ*dU)+(d+base.I64_extend_i32_s(j*d0)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(kh)
ki=(base.I64_extend_i32_s(j*dZ)+(d+base.I64_extend_i32_s(i*d0)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(ki)
d1= *_i32(a,uint32(l1)+60)
d2= *_i32(a,uint32(l1)+56)
kj=(base.I64_extend_i32_s(j*d1)+(d+base.I64_extend_i32_s(i*d2)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(kj)
kk=(base.I64_extend_i32_s(i*d1)+(d+base.I64_extend_i32_s(d2*dY)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(kk)
d3= *_i32(a,uint32(b)+8)
d4= *_i32(a,uint32(b))
d5=d3+d4
d6=int32(*_i8(a,uint32(l3)+7))
if t<d6{aH=1
hK=aH<<(uint(base.I64_extend_i32_u(d6)-aH)%64)
hL=0-hK
aI=base.I64_extend_i32_s(d5)
hM=hK-aH
if aI<hM{hN=aI
}else{hN=hM
}
if aI<hL{hO=hL
}else{hO=hN
}
d7=base.I32_wrap_i64(hO)
}else{d7=d5
}
*_i32(a,uint32(l1))=d7
d8= *_i32(a,uint32(b)+12)
d9= *_i32(a,uint32(b)+4)
ea=d8+d9
eb=int32(*_i8(a,uint32(l3)+7))
if 0<eb{aJ=1
hP=aJ<<(uint(base.I64_extend_i32_u(eb)-aJ)%64)
hQ=0-hP
aK=base.I64_extend_i32_s(ea)
hR=hP-aJ
if aK<hR{hS=aK
}else{hS=hR
}
if aK<hQ{hT=hQ
}else{hT=hS
}
ec=base.I32_wrap_i64(hT)
}else{ec=ea
}
*_i32(a,uint32(l1)+4)=ec
ed=d4-d3
ee=int32(*_i8(a,uint32(l3)+7))
if 0<ee{aL=1
hU=aL<<(uint(base.I64_extend_i32_u(ee)-aL)%64)
hV=0-hU
aM=base.I64_extend_i32_s(ed)
hW=hU-aL
if aM<hW{hX=aM
}else{hX=hW
}
if aM<hV{hY=hV
}else{hY=hX
}
ef=base.I32_wrap_i64(hY)
}else{ef=ed
}
*_i32(a,uint32(l1)+8)=ef
eg=d9-d8
eh=int32(*_i8(a,uint32(l3)+7))
if 0<eh{aN=1
hZ=aN<<(uint(base.I64_extend_i32_u(eh)-aN)%64)
h0=0-hZ
aO=base.I64_extend_i32_s(eg)
h1=hZ-aN
if aO<h1{h2=aO
}else{h2=h1
}
if aO<h0{h3=h0
}else{h3=h2
}
ei=base.I32_wrap_i64(h3)
}else{ei=eg
}
*_i32(a,uint32(l1)+12)=ei
ej= *_i32(a,uint32(b)+24)
ek= *_i32(a,uint32(b)+16)
el=ej+ek
em=int32(*_i8(a,uint32(l3)+7))
if 0<em{aP=1
h4=aP<<(uint(base.I64_extend_i32_u(em)-aP)%64)
h5=0-h4
aQ=base.I64_extend_i32_s(el)
h6=h4-aP
if aQ<h6{h7=aQ
}else{h7=h6
}
if aQ<h5{h8=h5
}else{h8=h7
}
en=base.I32_wrap_i64(h8)
}else{en=el
}
*_i32(a,uint32(l1)+16)=en
eo= *_i32(a,uint32(b)+28)
ep= *_i32(a,uint32(b)+20)
eq=eo+ep
er=int32(*_i8(a,uint32(l3)+7))
if 0<er{aR=1
h9=aR<<(uint(base.I64_extend_i32_u(er)-aR)%64)
ia=0-h9
aS=base.I64_extend_i32_s(eq)
ib=h9-aR
if aS<ib{ic=aS
}else{ic=ib
}
if aS<ia{id=ia
}else{id=ic
}
es=base.I32_wrap_i64(id)
}else{es=eq
}
*_i32(a,uint32(l1)+20)=es
et=ek-ej
eu=int32(*_i8(a,uint32(l3)+7))
if 0<eu{aT=1
ie=aT<<(uint(base.I64_extend_i32_u(eu)-aT)%64)
ig=0-ie
aU=base.I64_extend_i32_s(et)
ih=ie-aT
if aU<ih{ii=aU
}else{ii=ih
}
if aU<ig{ij=ig
}else{ij=ii
}
ev=base.I32_wrap_i64(ij)
}else{ev=et
}
*_i32(a,uint32(l1)+24)=ev
ew=ep-eo
ex=int32(*_i8(a,uint32(l3)+7))
if 0<ex{aV=1
ik=aV<<(uint(base.I64_extend_i32_u(ex)-aV)%64)
il=0-ik
aW=base.I64_extend_i32_s(ew)
im=ik-aV
if aW<im{in=aW
}else{in=im
}
if aW<il{io=il
}else{io=in
}
ey=base.I32_wrap_i64(io)
}else{ey=ew
}
*_i32(a,uint32(l1)+28)=ey
ez= *_i32(a,uint32(b)+40)
eA= *_i32(a,uint32(b)+32)
eB=ez+eA
eC=int32(*_i8(a,uint32(l3)+7))
if 0<eC{aX=1
ip=aX<<(uint(base.I64_extend_i32_u(eC)-aX)%64)
iq=0-ip
aY=base.I64_extend_i32_s(eB)
ir=ip-aX
if aY<ir{is=aY
}else{is=ir
}
if aY<iq{it=iq
}else{it=is
}
eD=base.I32_wrap_i64(it)
}else{eD=eB
}
*_i32(a,uint32(l1)+32)=eD
eE= *_i32(a,uint32(b)+44)
eF= *_i32(a,uint32(b)+36)
eG=eE+eF
eH=int32(*_i8(a,uint32(l3)+7))
if 0<eH{aZ=1
iu=aZ<<(uint(base.I64_extend_i32_u(eH)-aZ)%64)
iv=0-iu
a0=base.I64_extend_i32_s(eG)
iw=iu-aZ
if a0<iw{ix=a0
}else{ix=iw
}
if a0<iv{iy=iv
}else{iy=ix
}
eI=base.I32_wrap_i64(iy)
}else{eI=eG
}
*_i32(a,uint32(l1)+36)=eI
eJ=eA-ez
eK=int32(*_i8(a,uint32(l3)+7))
if 0<eK{a1=1
iz=a1<<(uint(base.I64_extend_i32_u(eK)-a1)%64)
iA=0-iz
a2=base.I64_extend_i32_s(eJ)
iB=iz-a1
if a2<iB{iC=a2
}else{iC=iB
}
if a2<iA{iD=iA
}else{iD=iC
}
eL=base.I32_wrap_i64(iD)
}else{eL=eJ
}
*_i32(a,uint32(l1)+40)=eL
eM=eF-eE
eN=int32(*_i8(a,uint32(l3)+7))
if 0<eN{a3=1
iE=a3<<(uint(base.I64_extend_i32_u(eN)-a3)%64)
iF=0-iE
a4=base.I64_extend_i32_s(eM)
iG=iE-a3
if a4<iG{iH=a4
}else{iH=iG
}
if a4<iF{iI=iF
}else{iI=iH
}
eO=base.I32_wrap_i64(iI)
}else{eO=eM
}
*_i32(a,uint32(l1)+44)=eO
eP= *_i32(a,uint32(b)+56)
eQ= *_i32(a,uint32(b)+48)
eR=eP+eQ
eS=int32(*_i8(a,uint32(l3)+7))
if 0<eS{a5=1
iJ=a5<<(uint(base.I64_extend_i32_u(eS)-a5)%64)
iK=0-iJ
a6=base.I64_extend_i32_s(eR)
iL=iJ-a5
if a6<iL{iM=a6
}else{iM=iL
}
if a6<iK{iN=iK
}else{iN=iM
}
eT=base.I32_wrap_i64(iN)
}else{eT=eR
}
*_i32(a,uint32(l1)+48)=eT
eU= *_i32(a,uint32(b)+60)
eV= *_i32(a,uint32(b)+52)
eW=eU+eV
eX=int32(*_i8(a,uint32(l3)+7))
if 0<eX{a7=1
iO=a7<<(uint(base.I64_extend_i32_u(eX)-a7)%64)
iP=0-iO
a8=base.I64_extend_i32_s(eW)
iQ=iO-a7
if a8<iQ{iR=a8
}else{iR=iQ
}
if a8<iP{iS=iP
}else{iS=iR
}
eY=base.I32_wrap_i64(iS)
}else{eY=eW
}
*_i32(a,uint32(l1)+52)=eY
eZ=eQ-eP
e0=int32(*_i8(a,uint32(l3)+7))
if 0<e0{a9=1
iT=a9<<(uint(base.I64_extend_i32_u(e0)-a9)%64)
iU=0-iT
ba=base.I64_extend_i32_s(eZ)
iV=iT-a9
if ba<iV{iW=ba
}else{iW=iV
}
if ba<iU{iX=iU
}else{iX=iW
}
e1=base.I32_wrap_i64(iX)
}else{e1=eZ
}
*_i32(a,uint32(l1)+56)=e1
e2=eV-eU
e3=int32(*_i8(a,uint32(l3)+7))
if 0<e3{bb=1
iY=bb<<(uint(base.I64_extend_i32_u(e3)-bb)%64)
iZ=0-iY
bc=base.I64_extend_i32_s(e2)
i0=iY-bb
if bc<i0{i1=bc
}else{i1=i0
}
if bc<iZ{i2=iZ
}else{i2=i1
}
e4=base.I32_wrap_i64(i2)
}else{e4=e2
}
*_i32(a,uint32(l1)+60)=e4
kl= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=kl
km= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=km
kn= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=kn
g= *_i32(a,uint32(e-2432))
jo= *_i32(a,uint32(l1)+8)
i3=d+base.I64_extend_i32_s(g*jo)
e5= *_i32(a,uint32(l1)+12)
h=0
q=h-g
ko=(i3+base.I64_extend_i32_s(e5*q))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(ko)
kp=(i3+base.I64_extend_i32_s(e5*g))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(kp)
jp= *_i32(a,uint32(l1)+24)
i4=d+base.I64_extend_i32_s(g*jp)
e6= *_i32(a,uint32(l1)+28)
kq=(i4+base.I64_extend_i32_s(e6*q))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(kq)
kr=(i4+base.I64_extend_i32_s(e6*g))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(kr)
jq= *_i32(a,uint32(l1)+40)
i5=d+base.I64_extend_i32_s(g*jq)
e7= *_i32(a,uint32(l1)+44)
ks=(i5+base.I64_extend_i32_s(e7*q))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(ks)
kt=(i5+base.I64_extend_i32_s(e7*g))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(kt)
ku= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+48)=ku
jr= *_i32(a,uint32(l1)+56)
i6=d+base.I64_extend_i32_s(g*jr)
e8= *_i32(a,uint32(l1)+60)
kv=(i6+base.I64_extend_i32_s(e8*q))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(kv)
kw=(i6+base.I64_extend_i32_s(e8*g))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(kw)
js= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=js
jt= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+8)=jt
ju= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+16)=ju
jv= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+24)=jv
jw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+32)=jw
jx= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+4)=h-jx
jy= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+12)=h-jy
jz= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l1)+20)=h-jz
jA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+28)=h-jA
jB= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l1)+36)=h-jB
jC= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+40)=jC
jD= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+48)=jD
jE= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+56)=jE
jF= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+44)=h-jF
jG= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1)+52)=h-jG
jH= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+60)=h-jH
m.G0=b- -64
return
}
func Fn28542(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,ad,f,g,h,i,j,k,l,n,o,p,q,r,s,t float32
var G,H,I,J,K,L,N,O,P,Q,R,S,T,U,ae,af float32
var V,W,X,Y,Z,aa,ag,ah,ab,ac,ai,aj,ak,al,am,an float32
var ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,b,aB,aC float32
var aD,aE,aF,aG,u,aH,aI,v,d,aJ,aK,aL,aM,e,aN,aO float32
var aP,aQ,aR,aS,aT,w,aU,aV,x,aW,aX,aY,aZ,a0,a1,y float32
var a2,a3,z,a4,a5,a6,a7,a8,a9,ba,A,bb,bc,bd,be,bf float32
var bg,bh,B,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu float32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,C,bG,bH,bI,bJ float32
var D,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY float32
var bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce float32
var cf,cg,ch,E,ci,cj,ck,cl,cm,cn,F,co,cp,cq,cr,cs float32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI float32
var cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY float32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de float32
var df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq float32
var dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG int32
var dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV int32
c=float32(0)
dr=l2*96
ad= *_f32(a,uint32(l0+dr))
ds=l2*80
f= *_f32(a,uint32(l0+ds))
dt=l2*112
g= *_f32(a,uint32(l0+dt))
du=l2*104
h= *_f32(a,uint32(l0+du))
dv=l2*88
i= *_f32(a,uint32(l0+dv))
dw=l2*72
j= *_f32(a,uint32(l0+dw))
dx=l2*120
k= *_f32(a,uint32(l0+dx))
dy=l2*116
l= *_f32(a,uint32(l0+dy))
dz=l2*76
n= *_f32(a,uint32(l0+dz))
dA=l2*84
o= *_f32(a,uint32(l0+dA))
dB=l2*108
p= *_f32(a,uint32(l0+dB))
dC=l2*100
q= *_f32(a,uint32(l0+dC))
dD=l2*92
r= *_f32(a,uint32(l0+dD))
dE=l2*68
s= *_f32(a,uint32(l0+dE))
dF=l2*124
t= *_f32(a,uint32(l0+dF))
dG=l2*20
G= *_f32(a,uint32(l0+dG))
dH=l2*44
H= *_f32(a,uint32(l0+dH))
I=base.F32_add(G,H)
dI=l2*12
J= *_f32(a,uint32(l0+dI))
dJ=l2*52
K= *_f32(a,uint32(l0+dJ))
L=base.F32_add(J,K)
N=base.F32_add(I,L)
dK=l2*28
O= *_f32(a,uint32(l0+dK))
dL=l2*36
P= *_f32(a,uint32(l0+dL))
Q=base.F32_add(O,P)
dM=l2<<2
R= *_f32(a,uint32(l0+dM))
dN=l2*60
S= *_f32(a,uint32(l0+dN))
T=base.F32_add(R,S)
U=base.F32_add(Q,T)
ae=base.F32_add(N,U)
af=base.F32_add(ae,ae)
dO=l2*24
V= *_f32(a,uint32(l0+dO))
dP=l2*40
W= *_f32(a,uint32(l0+dP))
X=base.F32_add(V,W)
dQ=l2<<3
Y= *_f32(a,uint32(l0+dQ))
dR=l2*56
Z= *_f32(a,uint32(l0+dR))
aa=base.F32_add(Y,Z)
ag=base.F32_add(X,aa)
ah=base.F32_add(ag,ag)
dS=l2<<4
ab= *_f32(a,uint32(l0+dS))
dT=l2*48
ac= *_f32(a,uint32(l0+dT))
ai=base.F32_add(ab,ac)
aj=base.F32_add(ai,ai)
dU=l2<<5
ak= *_f32(a,uint32(l0+dU))
al=base.F32_add(ak,ak)
am= *_f32(a,uint32(l0))
dV=l2<<6
an= *_f32(a,uint32(l0+dV))
ao=base.F32_add(am,an)
ap=base.F32_add(al,ao)
aq=base.F32_add(aj,ap)
ar=base.F32_add(ah,aq)
*_f32(a,uint32(l1))=base.F32_add(af,ar)
as=base.F32_sub(am,an)
at=base.F32_sub(base.F32_sub(c,ad),ad)
au=base.F32_add(as,at)
av=base.F32_sub(base.F32_sub(c,f),g)
aw=base.F32_sub(ac,ab)
ax=base.F32_sub(av,aw)
ay=base.F32_sub(ab,ac)
az=base.F32_sub(base.F32_sub(c,g),f)
aA=base.F32_add(ay,az)
b=float32(0.707107)
aB=base.F32_add(au,base.F32_mul(base.F32_add(ax,aA),b))
aC=base.F32_sub(Y,Z)
aD=base.F32_sub(base.F32_sub(c,h),i)
aE=base.F32_add(aC,aD)
aF=base.F32_sub(base.F32_sub(c,i),h)
aG=base.F32_sub(Z,Y)
u=base.F32_sub(aF,aG)
aH=base.F32_sub(V,W)
aI=base.F32_sub(base.F32_sub(c,k),j)
v=base.F32_add(aH,aI)
d=float32(0.92388)
aJ=base.F32_mul(base.F32_add(aE,base.F32_mul(base.F32_add(u,v),b)),d)
aK=base.F32_sub(base.F32_sub(c,j),k)
aL=base.F32_sub(W,V)
aM=base.F32_sub(aK,aL)
e=float32(0.382683)
aN=base.F32_mul(base.F32_add(aM,base.F32_mul(base.F32_sub(u,v),b)),e)
aO=base.F32_add(aB,base.F32_add(aJ,aN))
aP=base.F32_sub(R,S)
aQ=base.F32_sub(base.F32_sub(c,q),r)
aR=base.F32_add(aP,aQ)
aS=base.F32_sub(base.F32_sub(c,o),p)
aT=base.F32_sub(K,J)
w=base.F32_sub(aS,aT)
aU=base.F32_sub(G,H)
aV=base.F32_sub(base.F32_sub(c,l),n)
x=base.F32_add(aU,aV)
aW=base.F32_add(aR,base.F32_mul(base.F32_add(w,x),b))
aX=base.F32_sub(J,K)
aY=base.F32_sub(base.F32_sub(c,p),o)
aZ=base.F32_add(aX,aY)
a0=base.F32_sub(base.F32_sub(c,r),q)
a1=base.F32_sub(S,R)
y=base.F32_sub(a0,a1)
a2=base.F32_sub(O,P)
a3=base.F32_sub(base.F32_sub(c,t),s)
z=base.F32_add(a2,a3)
a4=base.F32_add(aZ,base.F32_mul(base.F32_add(y,z),b))
a5=base.F32_mul(a4,d)
a6=base.F32_sub(base.F32_sub(c,n),l)
a7=base.F32_sub(H,G)
a8=base.F32_sub(a6,a7)
a9=base.F32_add(a8,base.F32_mul(base.F32_sub(y,z),b))
ba=base.F32_mul(a9,e)
A=float32(0.980785)
bb=base.F32_mul(base.F32_add(aW,base.F32_add(a5,ba)),A)
bc=base.F32_sub(base.F32_sub(c,s),t)
bd=base.F32_sub(P,O)
be=base.F32_sub(bc,bd)
bf=base.F32_add(be,base.F32_mul(base.F32_sub(w,x),b))
bg=base.F32_mul(a9,d)
bh=base.F32_mul(a4,e)
B=float32(0.19509)
bi=base.F32_mul(base.F32_add(bf,base.F32_sub(bg,bh)),B)
*_f32(a,uint32(l1+dM))=base.F32_add(aO,base.F32_add(bb,bi))
bj=base.F32_sub(ao,al)
bk=base.F32_sub(base.F32_sub(g,f),base.F32_sub(f,g))
bl=base.F32_add(bj,bk)
bm=base.F32_sub(aa,X)
bn=base.F32_sub(h,i)
bo=base.F32_sub(j,k)
bp=base.F32_sub(bn,bo)
bq=base.F32_add(bm,bp)
br=base.F32_sub(k,j)
bs=base.F32_sub(i,h)
bt=base.F32_sub(br,bs)
bu=base.F32_sub(X,aa)
bv=base.F32_sub(bt,bu)
bw=base.F32_add(bl,base.F32_mul(base.F32_add(bq,bv),b))
bx=base.F32_sub(T,Q)
by=base.F32_sub(p,o)
bz=base.F32_sub(n,l)
bA=base.F32_sub(by,bz)
bB=base.F32_add(bx,bA)
bC=base.F32_sub(l,n)
bD=base.F32_sub(o,p)
bE=base.F32_sub(bC,bD)
bF=base.F32_sub(Q,T)
C=base.F32_sub(bE,bF)
bG=base.F32_sub(L,I)
bH=base.F32_sub(q,r)
bI=base.F32_sub(s,t)
bJ=base.F32_sub(bH,bI)
D=base.F32_add(bG,bJ)
bK=base.F32_mul(base.F32_add(bB,base.F32_mul(base.F32_add(C,D),b)),d)
bL=base.F32_sub(t,s)
bM=base.F32_sub(r,q)
bN=base.F32_sub(bL,bM)
bO=base.F32_sub(I,L)
bP=base.F32_sub(bN,bO)
bQ=base.F32_mul(base.F32_add(bP,base.F32_mul(base.F32_sub(C,D),b)),e)
*_f32(a,uint32(l1+dQ))=base.F32_add(bw,base.F32_add(bK,bQ))
bR=base.F32_sub(as,at)
bS=base.F32_mul(base.F32_sub(base.F32_sub(ay,az),base.F32_add(aw,av)),b)
bT=base.F32_sub(bR,bS)
bU=base.F32_sub(aC,aD)
bV=base.F32_sub(aH,aI)
bW=base.F32_add(aG,aF)
bX=base.F32_mul(base.F32_sub(bV,bW),b)
bY=base.F32_mul(base.F32_sub(bU,bX),e)
bZ=base.F32_add(aL,aK)
b0=base.F32_mul(base.F32_add(bW,bV),b)
b1=base.F32_mul(base.F32_sub(bZ,b0),d)
b2=base.F32_add(bT,base.F32_add(bY,b1))
b3=base.F32_sub(aP,aQ)
b4=base.F32_sub(aU,aV)
b5=base.F32_add(aT,aS)
b6=base.F32_mul(base.F32_sub(b4,b5),b)
b7=base.F32_sub(b3,b6)
b8=base.F32_sub(aX,aY)
b9=base.F32_sub(a2,a3)
ca=base.F32_add(a1,a0)
cb=base.F32_mul(base.F32_sub(b9,ca),b)
cc=base.F32_sub(b8,cb)
cd=base.F32_mul(cc,e)
ce=base.F32_add(a7,a6)
cf=base.F32_mul(base.F32_add(ca,b9),b)
cg=base.F32_sub(ce,cf)
ch=base.F32_mul(cg,d)
E=float32(0.83147)
ci=base.F32_mul(base.F32_add(b7,base.F32_add(cd,ch)),E)
cj=base.F32_add(bd,bc)
ck=base.F32_mul(base.F32_add(b5,b4),b)
cl=base.F32_sub(cj,ck)
cm=base.F32_mul(cg,e)
cn=base.F32_mul(cc,d)
F=float32(0.55557)
co=base.F32_mul(base.F32_add(cl,base.F32_sub(cm,cn)),F)
*_f32(a,uint32(l1+dI))=base.F32_add(b2,base.F32_add(ci,co))
cp=base.F32_sub(ap,aj)
cq=base.F32_sub(base.F32_add(bs,br),base.F32_add(bn,bo))
cr=base.F32_add(cp,cq)
cs=base.F32_sub(U,N)
ct=base.F32_add(bD,bC)
cu=base.F32_add(bH,bI)
cv=base.F32_sub(ct,cu)
cw=base.F32_add(cs,cv)
cx=base.F32_add(bM,bL)
cy=base.F32_add(by,bz)
cz=base.F32_sub(cx,cy)
cA=base.F32_sub(N,U)
cB=base.F32_sub(cz,cA)
*_f32(a,uint32(l1+dS))=base.F32_add(cr,base.F32_mul(base.F32_add(cw,cB),b))
cC=base.F32_add(au,base.F32_sub(base.F32_sub(c,base.F32_mul(aA,b)),base.F32_mul(ax,b)))
cD=base.F32_sub(base.F32_mul(base.F32_add(aE,base.F32_sub(base.F32_sub(c,base.F32_mul(v,b)),base.F32_mul(u,b))),e),base.F32_mul(base.F32_add(aM,base.F32_mul(base.F32_sub(v,u),b)),d))
cE=base.F32_sub(cC,cD)
cF=base.F32_add(aR,base.F32_sub(base.F32_sub(c,base.F32_mul(x,b)),base.F32_mul(w,b)))
cG=base.F32_add(aZ,base.F32_sub(base.F32_sub(c,base.F32_mul(z,b)),base.F32_mul(y,b)))
cH=base.F32_add(a8,base.F32_mul(base.F32_sub(z,y),b))
cI=base.F32_sub(base.F32_mul(cG,e),base.F32_mul(cH,d))
cJ=base.F32_mul(base.F32_sub(cF,cI),F)
cK=base.F32_add(be,base.F32_mul(base.F32_sub(x,w),b))
cL=base.F32_mul(cH,e)
cM=base.F32_mul(cG,d)
cN=base.F32_mul(base.F32_add(cK,base.F32_sub(base.F32_sub(c,cL),cM)),E)
*_f32(a,uint32(l1+dG))=base.F32_add(cE,base.F32_add(cJ,cN))
cO=base.F32_sub(bj,bk)
cP=base.F32_mul(base.F32_sub(base.F32_sub(bm,bp),base.F32_add(bu,bt)),b)
cQ=base.F32_sub(cO,cP)
cR=base.F32_sub(bx,bA)
cS=base.F32_sub(bG,bJ)
cT=base.F32_add(bF,bE)
cU=base.F32_mul(base.F32_sub(cS,cT),b)
cV=base.F32_mul(base.F32_sub(cR,cU),e)
cW=base.F32_add(bO,bN)
cX=base.F32_mul(base.F32_add(cT,cS),b)
cY=base.F32_mul(base.F32_sub(cW,cX),d)
*_f32(a,uint32(l1+dO))=base.F32_add(cQ,base.F32_add(cV,cY))
cZ=base.F32_add(bR,bS)
c0=base.F32_sub(base.F32_mul(base.F32_add(bU,bX),d),base.F32_mul(base.F32_add(bZ,b0),e))
c1=base.F32_sub(cZ,c0)
c2=base.F32_add(b3,b6)
c3=base.F32_add(b8,cb)
c4=base.F32_add(ce,cf)
c5=base.F32_sub(base.F32_mul(c3,d),base.F32_mul(c4,e))
c6=base.F32_mul(base.F32_sub(c2,c5),B)
c7=base.F32_add(cj,ck)
c8=base.F32_mul(c4,d)
c9=base.F32_mul(c3,e)
da=base.F32_mul(base.F32_add(c7,base.F32_sub(base.F32_sub(c,c8),c9)),A)
*_f32(a,uint32(l1+dK))=base.F32_add(c1,base.F32_add(c6,da))
db=base.F32_sub(aq,ah)
dc=base.F32_sub(base.F32_add(cy,cx),base.F32_add(ct,cu))
*_f32(a,uint32(l1+dU))=base.F32_add(db,dc)
dd=base.F32_add(aB,base.F32_sub(base.F32_sub(c,aJ),aN))
de=base.F32_sub(base.F32_mul(base.F32_add(aW,base.F32_sub(base.F32_sub(c,a5),ba)),B),base.F32_mul(base.F32_add(bf,base.F32_sub(bh,bg)),A))
*_f32(a,uint32(l1+dL))=base.F32_sub(dd,de)
df=base.F32_add(bl,base.F32_sub(base.F32_sub(c,base.F32_mul(bq,b)),base.F32_mul(bv,b)))
dg=base.F32_sub(base.F32_mul(base.F32_add(bB,base.F32_sub(base.F32_sub(c,base.F32_mul(D,b)),base.F32_mul(C,b))),e),base.F32_mul(base.F32_add(bP,base.F32_mul(base.F32_sub(D,C),b)),d))
*_f32(a,uint32(l1+dP))=base.F32_sub(df,dg)
dh=base.F32_add(bT,base.F32_sub(base.F32_sub(c,bY),b1))
di=base.F32_sub(base.F32_mul(base.F32_add(b7,base.F32_sub(base.F32_sub(c,cd),ch)),F),base.F32_mul(base.F32_add(cl,base.F32_sub(cn,cm)),E))
*_f32(a,uint32(l1+dH))=base.F32_sub(dh,di)
dj=base.F32_sub(cp,cq)
dk=base.F32_mul(base.F32_sub(base.F32_sub(cs,cv),base.F32_add(cA,cz)),b)
*_f32(a,uint32(l1+dT))=base.F32_sub(dj,dk)
dl=base.F32_add(cC,cD)
dm=base.F32_sub(base.F32_mul(base.F32_add(cF,cI),E),base.F32_mul(base.F32_add(cK,base.F32_add(cL,cM)),F))
*_f32(a,uint32(l1+dJ))=base.F32_sub(dl,dm)
dn=base.F32_add(cO,cP)
do=base.F32_sub(base.F32_mul(base.F32_add(cR,cU),d),base.F32_mul(base.F32_add(cW,cX),e))
*_f32(a,uint32(l1+dR))=base.F32_sub(dn,do)
dp=base.F32_add(cZ,c0)
dq=base.F32_sub(base.F32_mul(base.F32_add(c2,c5),A),base.F32_mul(base.F32_add(c7,base.F32_add(c8,c9)),B))
*_f32(a,uint32(l1+dN))=base.F32_sub(dp,dq)
*_f32(a,uint32(l1+dV))=base.F32_sub(ar,af)
*_f32(a,uint32(l1+dE))=base.F32_add(aO,base.F32_sub(base.F32_sub(c,bb),bi))
*_f32(a,uint32(l1+dw))=base.F32_add(bw,base.F32_sub(base.F32_sub(c,bK),bQ))
*_f32(a,uint32(l1+dz))=base.F32_add(b2,base.F32_sub(base.F32_sub(c,ci),co))
*_f32(a,uint32(l1+ds))=base.F32_add(cr,base.F32_sub(base.F32_sub(c,base.F32_mul(cw,b)),base.F32_mul(cB,b)))
*_f32(a,uint32(l1+dA))=base.F32_add(cE,base.F32_sub(base.F32_sub(c,cJ),cN))
*_f32(a,uint32(l1+dv))=base.F32_add(cQ,base.F32_sub(base.F32_sub(c,cV),cY))
*_f32(a,uint32(l1+dD))=base.F32_add(c1,base.F32_sub(base.F32_sub(c,c6),da))
*_f32(a,uint32(l1+dr))=base.F32_sub(db,dc)
*_f32(a,uint32(l1+dC))=base.F32_add(dd,de)
*_f32(a,uint32(l1+du))=base.F32_add(df,dg)
*_f32(a,uint32(l1+dB))=base.F32_add(dh,di)
*_f32(a,uint32(l1+dt))=base.F32_add(dj,dk)
*_f32(a,uint32(l1+dy))=base.F32_add(dl,dm)
*_f32(a,uint32(l1+dx))=base.F32_add(dn,do)
*_f32(a,uint32(l1+dF))=base.F32_add(dp,dq)
return
}
func Fn29060(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dy,dz,b,bd,be,bf,ac,bg,C,dA,dB,bh,dC,bi,ad,bj int32
var dD,dE,dF,bk,dG,dH,dI,bl,bm,bn,dJ,bo,bp,dK,dL,ae int32
var dM,dN,o,dO,dP,dQ,bq,br,af,ag,bs,ah,dR,dS,dT,dU int32
var dV,dW,bt,ai,bu,aj,dX,dY,dZ,d0,d1,d2,d3,d4,ak,bv int32
var d5,d6,d7,c,d8,bw,d9,bx,by,ea,bz,D,al,eb,E,bA int32
var ec,bB,bC,bD,bE,ed,bF,F,am,ee,ef,bG,eg,bH,an,ao int32
var eh,ei,ej,e,ap,ek,el,aq,bI,em,en,bJ,bK,ar,G,bL int32
var bM,as,at,au,bN,av,bO,aw,bP,h,k,v,eo,ax,ep,eq int32
var er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,H int32
var bQ,bR,ay,eG,eH,eI,eJ,w,eK,eL,eM,eN,eO,eP,eQ,az int32
var bS,eR,eS,eT,eU,eV,bT,eW,bU,eX,x,eY,f,bV,bW,y int32
var bX,aA,bY,aB,eZ,e0,d,g,bZ,aC,b0,b1,p,b2,e1,e2 int32
var e3,e4,b3,b4,e5,j,b5,q,b6,b7,e6,e7,e8,e9,fa,aD int32
var b8,b9,ca,cb,cc,aE,cd,ce,fb,fc,fd,z,aF,cf,aG,cg int32
var aH,aI,I,fe,ff,A,aJ,ch,fg,fh,fi,fj,fk,J,fl,fm int32
var fn,aK,fo,l,ci,fp,i,fq,fr,fs,ft,fu,K,L,cj,aL int32
var ck,N,fv,cl,aM,cm,O,fw,cn,aN,co,P,fx,cp,aO,cq int32
var Q,fy,R,fz,fA,fB,fC,fD,cr,fE,aP,cs,fF,aQ,S,ct int32
var fG,aR,aS,cu,fH,fI,fJ,fK,fL,fM,fN,fO,T,fP,fQ,fR int32
var cv,cw,fS,fT,r,cx,fU,aT,aU,cy,fV,fW,fX,fY,fZ,f0 int32
var cz,f1,aV,aW,cA,f2,f3,f4,f5,f6,f7,aX,cB,cC,cD,f8 int32
var f9,ga,U,cE,gb,gc,aY,aZ,cF,s,a0,cG,cH,B,V,a1 int32
var cI,a2,cJ,n,t,W,cK,gd,cL,cM,cN,cO,cP,ge,gf,cQ int32
var a3,a4,gg,X,Y,gh,gi,gj,gk,gl,gm,gn,a5,gp,gq,gr int32
var gs,gt,cR,gu,gv,gw,gx,gy,gz,gA,cS,cT,cU,a6,cV,cW int32
var gB,a7,gC,Z int32
var gD,cX,cY,gE,cZ,gF,c0,c1,gG,c2,c3,c4,c5,c6,a8,c7 float64
var c8,c9,a9,da,db,gH,gI,dc,dd,de,ba,df,dg,gJ,gK,dh float64
var di,dj,dk,bb,gL,gM,gN float64
var gO,bc,dl,aa,ab,gP,gQ,gR,dm,gS,dn,do,gT,dp,dq,dr int64
var gU,ds,dt,gV,du,dv,u,dw,dx,gW int64
dy=l3
dz=m.G0
b=dz-16
m.G0=b
bd=0
be= -1
t:if be!=1{goto u
}
bn=bd
v:dJ= *_i32(a,uint32(b)+8)
bo= *_i32(a,uint32(dJ)+44)
if bn!=0{goto w
}
ae=1
*_i32(a,uint32(bo)+208)=ae
dM= *_i32(a,uint32(b)+12)
*_u8(a,uint32(dM)+uint32(_consts[113]))=uint8(dy)
dN= *_i32(a,uint32(b)+12)
*_u8(a,uint32(dN)+uint32(_consts[114]))=uint8(ae)
o= *_i32(a,uint32(b)+8)
*_i32(a,uint32(o)+524)=18707
*_i32(a,uint32(o)+520)=18708
dO= *_i32(a,uint32(l1)+1080)
if dO!=ae{goto x
}
br=18709
y:af=0
*_u8(a,uint32(o)+500)=uint8(af)
*_i32(a,uint32(o)+528)=br
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(21244))){ah=af
goto e
}
ag=Fn38022(m,21279)
a=m.M
if ag==0{ah=af
goto e
}
bs=(ag+35)& -32
*_i32(a,uint32(bs-4))=ag
ah=bs
e:dR= *_i32(a,uint32(b)+8)
*_i32(a,uint32(dR)+uint32(_consts[115]))=ah
dS= *_i32(a,uint32(b)+8)
dT= *_i32(a,uint32(dS)+uint32(_consts[115]))
if dT==0{goto z
}
A:bt=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(21244))){aj=bt
goto f
}
ai=Fn38022(m,21279)
a=m.M
if ai==0{aj=bt
goto f
}
bu=(ai+35)& -32
*_i32(a,uint32(bu-4))=ai
aj=bu
f:dX= *_i32(a,uint32(b)+8)
*_i32(a,uint32(dX)+uint32(_consts[116]))=aj
dY= *_i32(a,uint32(b)+8)
dZ= *_i32(a,uint32(dY)+uint32(_consts[116]))
if dZ==0{goto B
}
C:d3= *_i32(a,uint32(b)+8)
d4= *_i32(a,uint32(d3)+uint32(_consts[115]))
ak=0
bv=21244
base.MemoryFill(m,d4,ak,bv)
d5= *_i32(a,uint32(b)+8)
d6= *_i32(a,uint32(d5)+uint32(_consts[116]))
base.MemoryFill(m,d6,ak,bv)
d7= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d7)+uint32(_consts[117]))=l2
c= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,c+259776,l1,int32(1128))
*_u8(a,uint32(c)+uint32(_consts[118]))=uint8(ak)
gD= *_f64(a,uint32(l1))
*_f64(a,uint32(c)+uint32(_consts[119]))=gD
gO= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(c)+uint32(_consts[120]))=gO
Fn29048(m,c)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
bw= *_i32(a,uint32(l1)+32)
if bw!=0{goto D
}
d9= *_i32(a,uint32(c)+uint32(_consts[120]))
bx=d9
E: *_i32(a,uint32(c)+uint32(_consts[121]))=bx
by= *_i32(a,uint32(l1)+36)
if by==0{goto F
}
bz=by
G:D=0
*_u8(a,uint32(c)+uint32(_consts[122]))=uint8(D)
*_i32(a,uint32(c)+uint32(_consts[123]))=bz
*_i64(a,uint32(c)+uint32(_consts[124]))=4294967297
*_i32(a,uint32(c)+uint32(_consts[125]))=D
bc=0
*_i64(a,uint32(c)+uint32(_consts[126]))=bc
*_i32(a,uint32(c)+uint32(_consts[127]))=c+243520
al= *_i32(a,uint32(c))
*_i32(a,uint32(al)+uint32(_consts[128]))=D
*_i64(a,uint32(al)+uint32(_consts[129]))=bc
*_i64(a,uint32(al)+uint32(_consts[130]))=bc
Fn29047(m,c,l1,D)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
*_i64(a,uint32(c)+uint32(_consts[131]))=0
*_i32(a,uint32(c)+uint32(_consts[132]))=0
E=1
bA=2
ec=base.I32_div_s(E,bA)
bB=16384
bC=base.I32_div_s(ec+bB,E)
bD=8
bE=4
*_i32(a,uint32(c)+uint32(_consts[133]))=(bC+bD)>>(uint(bE)%32)
ed=base.I32_div_s(E,bA)
bF=base.I32_div_s(ed+bB,E)
*_i32(a,uint32(c)+uint32(_consts[134]))=(bF+bD)>>(uint(bE)%32)
*_i32(a,uint32(c)+uint32(_consts[135]))=bC
*_i32(a,uint32(c)+uint32(_consts[136]))=bF
F=0
am=c+243964
H:if F!=8{goto I
}
dl=0
*_i64(a,uint32(c)+uint32(_consts[137]))=dl
ee= *_i32(a,uint32(c)+uint32(_consts[120]))
ef= *_i32(a,uint32(c)+uint32(_consts[138]))
bG=0
*_i32(a,uint32(c)+uint32(_consts[139]))=bG
*_i32(a,uint32(c)+uint32(_consts[140]))=bG
*_i64(a,uint32(c)+uint32(_consts[141]))=dl
*_i64(a,uint32(c)+uint32(_consts[142]))=386547056640
aa=base.I64_extend_i32_s(ef)*base.I64_extend_i32_s(ee)
eg=base.B2i32(921599<aa)
*_i32(a,uint32(c)+uint32(_consts[143]))=eg
if 921599<aa{goto J
}
if aa<230400{ao=90
goto K
}
an=115
L: *_i32(a,uint32(c)+uint32(_consts[144]))=an
ao=an
K: *_i32(a,uint32(c)+uint32(_consts[145]))=15
*_i32(a,uint32(c)+uint32(_consts[146]))=int32(uint32(ao)>>1)+ao
eh= *_i32(a,uint32(b)+12)
ei=int32(*_u8(a,uint32(eh)+uint32(_consts[113])))
if ei==1{goto M
}
N:e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+uint32(_consts[147]))=8
ap=0
*_i32(a,uint32(e)+uint32(_consts[148]))=ap
*_i32(a,uint32(e)+uint32(_consts[149]))=ap
ek= *_i32(a,uint32(e)+uint32(_consts[150]))
*_i32(a,uint32(e)+uint32(_consts[151]))=ek
el= *_i32(a,uint32(e)+uint32(_consts[152]))
*_i32(a,uint32(e)+uint32(_consts[153]))=el
aq= *_i32(a,uint32(e)+uint32(_consts[154]))
*_i32(a,uint32(e)+uint32(_consts[155]))=aq
bI= *_i32(a,uint32(e)+uint32(_consts[156]))
*_i32(a,uint32(e)+uint32(_consts[157]))=bI
if aq==ap{goto O
}
at=aq
P:if bI==0{goto Q
}
R:h=0
*_i32(a,uint32(e)+uint32(_consts[158]))=h
*_i32(a,uint32(e)+uint32(_consts[159]))=h
*_i32(a,uint32(e)+uint32(_consts[160]))=h
ab=0
*_i64(a,uint32(e)+uint32(_consts[161]))=ab
*_i32(a,uint32(e)+uint32(_consts[162]))=h
*_i64(a,uint32(e)+uint32(_consts[163]))=ab
*_i32(a,uint32(e)+uint32(_consts[164]))=h
*_i64(a,uint32(e)+uint32(_consts[165]))=ab
*_i64(a,uint32(e)+uint32(_consts[166]))=ab
k= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(b)+8)
gP= *_i64(a,uint32(v)+468)
*_i64(a,uint32(k)+uint32(_consts[167]))=gP
gQ= *_i64(a,uint32(v)+480)
*_i64(a,uint32(k)+uint32(_consts[168]))=gQ
gR= *_i64(a,uint32(v)+48)
*_i64(a,uint32(k)+uint32(_consts[169]))=gR
eo= *_i32(a,uint32(v)+476)
*_i32(a,uint32(k)+uint32(_consts[170]))=eo
ax= *_i32(a,uint32(v)+uint32(_consts[171]))
ep= *_i32(a,uint32(ax)+72)
*_i32(a,uint32(k)+uint32(_consts[172]))=ep
eq= *_i32(a,uint32(ax)+96)
*_i32(a,uint32(k)+uint32(_consts[173]))=eq
er= *_i32(a,uint32(ax)+100)
*_i32(a,uint32(k)+uint32(_consts[174]))=er
es= *_i32(a,uint32(b)+12)
*_i32(a,uint32(es)+uint32(_consts[175]))=h
et= *_i32(a,uint32(b)+8)
*_i32(a,uint32(et)+16)=h
eu= *_i32(a,uint32(b)+12)
*_i32(a,uint32(eu)+uint32(_consts[176]))=h
ev= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ev)+uint32(_consts[177]))=h
ew= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ew)+uint32(_consts[178]))=2147483647
ex= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ex)+uint32(_consts[179]))=h
ey= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ey)+uint32(_consts[180]))= -1
ez= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ez)+uint32(_consts[181]))=h
eA= *_i32(a,uint32(b)+12)
*_i32(a,uint32(eA)+uint32(_consts[182]))=h
eB= *_i32(a,uint32(b)+12)
Fn29049(m,eB)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD= *_i32(a,uint32(b)+12)
eE=0
*_u8(a,uint32(eD)+uint32(_consts[183]))=uint8(eE)
eF= *_i32(a,uint32(b)+12)
*_i64(a,uint32(eF)+uint32(_consts[184]))=9223372036854775807
H= *_i32(a,uint32(b)+12)
bQ=1
bR= *_i32(a,uint32(H)+uint32(_consts[185]))
if uint32(bQ)<uint32(bR){w=bQ
goto b
}
ay=0
if bR!=0{w=ay
goto b
}
eG=int32(*_u8(a,uint32(H)+uint32(_consts[113])))
if eG!=0{w=ay
goto b
}
eH= *_i32(a,uint32(H))
eI= *_i32(a,uint32(eH)+uint32(_consts[186]))
if eI==0{w=ay
goto b
}
eJ=int32(*_u8(a,uint32(H)+uint32(_consts[187])))
w=base.B2i32(eJ!=1)
b:if w==0{goto d
}
eK= *_i32(a,uint32(l1)+280)
eL= *_i32(a,uint32(b)+12)
eM= *_i32(a,uint32(eL))
eN= *_i32(a,uint32(eM)+uint32(_consts[186]))
if eN==0{goto S
}
fo= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(fo))
*_i32(a,uint32(l)+uint32(_consts[188]))=49
*_i32(a,uint32(l)+uint32(_consts[189]))=l+24416
ci=0
base.MemoryFill(m,l+36208,ci,int32(240))
*_i32(a,uint32(l)+uint32(_consts[190]))=ci
dv=0
*_i64(a,uint32(l)+uint32(_consts[191]))=dv
*_i64(a,uint32(l)+uint32(_consts[192]))=dv
fp= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(fp))
fq= *_i32(a,uint32(i)+uint32(_consts[193]))
fr= *_i32(a,uint32(fq)+4)
if fr!=0{goto T
}
d:fs= *_i32(a,uint32(b)+12)
ft= *_i32(a,uint32(fs)+uint32(_consts[194]))
if ft==0{goto g
}
fu= *_i32(a,uint32(b)+8)
K= *_i32(a,uint32(fu)+44)
L= *_i32(a,uint32(b)+12)
cj=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(65536))){N=cj
goto h
}
aL=Fn38022(m,65555)
a=m.M
if aL==0{N=cj
goto h
}
ck=(aL+19)& -16
*_i32(a,uint32(ck-4))=aL
N=ck
h: *_i32(a,uint32(L)+uint32(_consts[195]))=N
if N==0{goto U
}
V:cl=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(65536))){O=cl
goto i
}
aM=Fn38022(m,65555)
a=m.M
if aM==0{O=cl
goto i
}
cm=(aM+19)& -16
*_i32(a,uint32(cm-4))=aM
O=cm
i: *_i32(a,uint32(L)+uint32(_consts[196]))=O
if O==0{goto W
}
X:cn=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(49152))){P=cn
goto j
}
aN=Fn38022(m,49171)
a=m.M
if aN==0{P=cn
goto j
}
co=(aN+19)& -16
*_i32(a,uint32(co-4))=aN
P=co
j: *_i32(a,uint32(L)+uint32(_consts[197]))=P
if P==0{goto Y
}
Z:cp=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(49152))){Q=cp
goto k
}
aO=Fn38022(m,49171)
a=m.M
if aO==0{Q=cp
goto k
}
cq=(aO+19)& -16
*_i32(a,uint32(cq-4))=aO
Q=cq
k: *_i32(a,uint32(L)+uint32(_consts[198]))=Q
if Q!=0{goto g
}
Fn26098(m,K,2,9049872,0)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
g:R=0
aa:if R==2{goto ab
}
gt=Fn26111(m,8,16384)
a=m.M
cR=R<<2
gu= *_i32(a,uint32(b)+12)
*_i32(a,uint32(cR+gu)+uint32(_consts[199]))=gt
gv= *_i32(a,uint32(b)+12)
gw= *_i32(a,uint32(gv+cR)+uint32(_consts[199]))
if gw==0{goto ac
}
ad:R=R+1
goto aa
ae:m.G0=b+16
return Z
c:goto ae
a:gA=int32(m.ExcTag)
gW=int64(m.ExcVals[0])
m.ExcPending=0
if gA==0{goto af
}
m.ExcPending=1
ag:return 0
u:bf=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(591072))){C=bf
goto l
}
ac=Fn38022(m,591107)
a=m.M
if ac==0{C=bf
goto l
}
bg=(ac+35)& -32
*_i32(a,uint32(bg-4))=ac
C=bg
l: *_i32(a,uint32(b)+12)=C
if C==0{goto ah
}
dA= *_i32(a,uint32(b)+12)
base.MemoryFill(m,dA,int32(0),int32(591072))
dB= *_i32(a,uint32(b)+12)
*_i32(a,uint32(dB))=l0
bh= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=bh+243744
*_i32(a,uint32(bh)+uint32(_consts[200]))=l0+49808
dC=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(dC)<376{goto m
}
bi=376
ad=Fn26112(m,bi)
a=m.M
if ad==0{goto m
}
base.MemoryFill(m,ad,int32(0),bi)
bj=ad
ai:dD= *_i32(a,uint32(b)+8)
*_i32(a,uint32(dD)+44)=bj
dE= *_i32(a,uint32(b)+8)
dF= *_i32(a,uint32(dE)+44)
if dF==0{goto aj
}
dH= *_i32(a,uint32(b)+8)
dI= *_i32(a,uint32(dH)+44)
bl=dI+212
bm=b+4
if bm==0{goto ak
}
*_i32(a,uint32(bl)+4)=1
*_i32(a,uint32(bl))=bm
bn=0
goto v
ah:Z=0
goto c
m:bj=0
goto ai
aj:bk= *_i32(a,uint32(b)+12)
if bk!=0{goto al
}
am:Z=0
goto c
al:dG= *_i32(a,uint32(bk-4))
Fn38023(m,dG)
a=m.M
goto am
ak:base.Wasm_trap_unreachable()
for{}
w:bp=0
*_i32(a,uint32(bo)+208)=bp
dK= *_i32(a,uint32(b)+12)
Fn29061(m,dK)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
Z=bp
goto c
x:dP= *_i32(a,uint32(b)+12)
dQ=int32(*_u8(a,uint32(dP)+uint32(_consts[113])))
if dQ==1{goto an
}
bq=18710
ao:br=bq
goto y
an:bq=18709
goto ao
z:dU= *_i32(a,uint32(b)+8)
dV= *_i32(a,uint32(dU)+44)
Fn26098(m,dV,2,9115664,0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto A
B:d0= *_i32(a,uint32(b)+8)
d1= *_i32(a,uint32(d0)+44)
Fn26098(m,d1,2,8448123,0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto C
D:bx=bw
goto E
F:ea= *_i32(a,uint32(c)+uint32(_consts[138]))
bz=ea
goto G
I: *_i32(a,uint32(am))=F
F=F+1
am=am+4
goto H
J:if 2073599<aa{goto ap
}
bH=140
aq:an=bH
goto L
ap:bH=200
goto aq
M:ej= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ej)+uint32(_consts[201]))=l4
goto N
O:em= *_i32(a,uint32(e)+uint32(_consts[202]))
en= *_i32(a,uint32(e)+uint32(_consts[203]))
cX= *_f64(a,uint32(e)+uint32(_consts[204]))
bJ=4
bK=base.I32_trunc_sat_f64_s(base.F64_mul(cX,float64(0.125)))
if bK<=bJ{goto ar
}
ar=bK
as:if 32<=ar{goto at
}
G=ar
au:cY=base.F64_mul(cX,base.F64_mul(base.F64_convert_i32_s(em),base.F64_convert_i32_s(en)))
if base.F64_le(cY,float64(1.65888e+08))!=0{goto av
}
bL=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(cY,float64(4)),float64(1.65888e+08)),float64(0.5)))
if bL<G{goto aw
}
bM=bL
ax:as=bM
ay: *_i32(a,uint32(e)+uint32(_consts[155]))=as
at=as
goto P
ar:ar=bJ
goto as
at:G=32
goto au
av:as=G
goto ay
aw:bM=G
goto ax
Q:au=32
gE= *_f64(a,uint32(e)+uint32(_consts[204]))
bN=base.I32_trunc_sat_f64_s(base.F64_mul(gE,float64(0.75)))
if au<=bN{goto az
}
av=bN
aA:bO=av&1+av
if at<bO{goto aB
}
aw=at
aC:if aw<=32{goto aD
}
bP=aw
aE: *_i32(a,uint32(e)+uint32(_consts[157]))=bP
goto R
az:av=au
goto aA
aB:aw=bO
goto aC
aD:bP=au
goto aE
S:eO= *_i32(a,uint32(b)+12)
eP= *_i32(a,uint32(eO))
eQ= *_i32(a,uint32(eP)+uint32(_consts[193]))
az= *_i32(a,uint32(l1)+276)
*_i32(a,uint32(eQ))=az
bS= *_i32(a,uint32(b)+12)
eR= *_i32(a,uint32(bS))
eS= *_i32(a,uint32(eR)+uint32(_consts[193]))
eT= *_i32(a,uint32(eS))
*_i32(a,uint32(bS)+uint32(_consts[205]))=eT
eU= *_i32(a,uint32(b)+12)
eV= *_i32(a,uint32(eU))
bT= *_i32(a,uint32(eV)+uint32(_consts[193]))
eW= *_i32(a,uint32(bT))
bU=240
eX=base.I32_div_u_s(eK,bU)
x=eX-1
*_i32(a,uint32(bT)+4)=eW+x*bU
eY= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(eY))
bV=0
if az==bV{goto aF
}
y=0
*_i32(a,uint32(f)+uint32(_consts[191]))=y
*_i32(a,uint32(f)+uint32(_consts[192]))=y
*_i32(a,uint32(f)+uint32(_consts[188]))=x
*_i32(a,uint32(f)+uint32(_consts[189]))=az
*_i32(a,uint32(f)+uint32(_consts[190]))=y
*_i32(a,uint32(f)+uint32(_consts[206]))=x
*_i32(a,uint32(f)+uint32(_consts[207]))=x
bX=f+36208
base.MemoryFill(m,bX,y,int32(240))
aA=y
bY=x
aB=bV
aG:if bY<=aA{goto n
}
eZ= *_i32(a,uint32(f)+uint32(_consts[189]))
Fn29161(m,bX,eZ+aB)
a=m.M
e0= *_i32(a,uint32(f)+uint32(_consts[207]))
aA=aA+1
bY=e0
aB=aB+240
goto aG
aH:d= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(d))
bZ= *_i32(a,uint32(g)+uint32(_consts[193]))
aC= *_i32(a,uint32(bZ)+4)
if aC!=0{goto aI
}
aJ:goto d
n:goto aH
aF: *_i32(a,uint32(f)+uint32(_consts[188]))=49
*_i32(a,uint32(f)+uint32(_consts[189]))=f+24416
bW=0
base.MemoryFill(m,f+36208,bW,int32(240))
*_i32(a,uint32(f)+uint32(_consts[190]))=bW
dm=0
*_i64(a,uint32(f)+uint32(_consts[191]))=dm
*_i64(a,uint32(f)+uint32(_consts[192]))=dm
goto n
aI:b0= *_i32(a,uint32(bZ))
b1=aC-240
p=b0
aK:if base.B2i32(uint32(b1)<=uint32(p))==0{goto aL
}
if uint32(b0)<=uint32(b1){goto aM
}
aN:b2= *_i32(a,uint32(g)+uint32(_consts[193]))
e1= *_i32(a,uint32(b2))
e2= *_i32(a,uint32(b2)+4)
e3= *_i32(a,uint32(d)+uint32(_consts[208]))
Fn29443(m,e1,e2,e3)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
b3= *_i32(a,uint32(g)+uint32(_consts[193]))
b4= *_i32(a,uint32(b3))
e5= *_i32(a,uint32(b3)+4)
j=b4+240
aO:if base.B2i32(uint32(e5)<=uint32(j))==0{goto aP
}
*_i64(a,uint32(b4)+216)=4607182418800017408
b5= *_i32(a,uint32(g)+uint32(_consts[193]))
q= *_i32(a,uint32(b5)+12)
b6= *_i32(a,uint32(b5)+4)
b7=240
base.MemoryCopy(m,q,b6,b7)
e6= *_i32(a,uint32(g)+uint32(_consts[193]))
e7= *_i32(a,uint32(e6)+16)
base.MemoryCopy(m,e7,b6,b7)
gH= *_f64(a,uint32(q)+184)
gI= *_f64(a,uint32(q)+176)
dc=base.F64_div(base.F64_mul(gH,float64(1e+07)),gI)
if base.F64_lt(dc,float64(0.1))!=0{goto aQ
}
dd=dc
aR: *_f64(a,uint32(d)+uint32(_consts[119]))=dd
e8= *_i32(a,uint32(d)+uint32(_consts[120]))
e9= *_i32(a,uint32(d)+uint32(_consts[138]))
fa=Fn26207(m,e8,e9)
a=m.M
aD= *_i32(a,uint32(d)+uint32(_consts[156]))
*_i32(a,uint32(d)+uint32(_consts[157]))=aD
de=float64(2.147483647e+09)
gS= *_i64(a,uint32(d)+uint32(_consts[209]))
ba= *_f64(a,uint32(d)+uint32(_consts[119]))
df=Fn37889(m,base.F64_div(base.F64_convert_i64_s(gS),ba))
a=m.M
if base.F64_ge(df,de)!=0{goto aS
}
dg=df
aT:b8=base.I32_trunc_sat_f64_s(dg)
*_i32(a,uint32(d)+uint32(_consts[210]))=b8
dn=2147483647
do=base.I64_extend_i32_s(b8)
gT=int64(*_i32(a,uint32(d)+uint32(_consts[211])))
dp=base.I64_div_s(do*gT,int64(100))
if dn<=dp{goto aU
}
dq=dp
aV:b9=base.I32_wrap_i64(dq)
if b9<=200{goto aW
}
ca=b9
aX: *_i32(a,uint32(d)+uint32(_consts[212]))=ca
cb=fa*250
dr=2147483647
gU=int64(*_i32(a,uint32(d)+uint32(_consts[213])))
ds=base.I64_div_s(do*gU,int64(100))
if dr<=ds{goto aY
}
dt=ds
aZ:cc=base.I32_wrap_i64(dt)
if cc<cb{goto a0
}
aE=cc
a1:if aE<=2025000{goto a2
}
cd=aE
a3: *_i32(a,uint32(d)+uint32(_consts[214]))=cd
ce= *_i32(a,uint32(d)+uint32(_consts[154]))
if ce==0{goto a4
}
z=ce
a5:if aD==0{goto a6
}
I=aD
a7:fe= *_i32(a,uint32(d))
ff= *_i32(a,uint32(fe)+uint32(_consts[186]))
if ff!=0{goto a8
}
A=250
a9: *_i32(a,uint32(d)+uint32(_consts[215]))=A
if A<I{goto ba
}
aJ=I
bb:if z<aJ{goto bc
}
ch=aJ
bd: *_i32(a,uint32(d)+uint32(_consts[155]))=ch
*_i32(a,uint32(g)+uint32(_consts[216]))=1
gJ= *_f64(a,uint32(q)+176)
gV= *_i64(a,uint32(d)+uint32(_consts[209]))
*_i64(a,uint32(g)+uint32(_consts[217]))=base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(gJ,base.F64_convert_i64_s(gV)),float64(1e+07)))
gK= *_f64(a,uint32(q)+32)
dh= *_f64(a,uint32(q)+184)
if base.F64_lt(dh,float64(0))!=0{goto be
}
di=float64(1e-06)
bf:dj=base.F64_div(gK,base.F64_add(dh,di))
fg= *_i32(a,uint32(d)+uint32(_consts[211]))
dk=float64(100)
*_f64(a,uint32(g)+uint32(_consts[218]))=base.F64_div(base.F64_mul(dj,base.F64_convert_i32_s(fg)),dk)
fh= *_i32(a,uint32(d)+uint32(_consts[213]))
*_f64(a,uint32(g)+uint32(_consts[219]))=base.F64_div(base.F64_mul(dj,base.F64_convert_i32_s(fh)),dk)
fi= *_i32(a,uint32(d)+uint32(_consts[205]))
fj= *_i32(a,uint32(g)+uint32(_consts[193]))
fk= *_i32(a,uint32(fj)+4)
J=fi
bb=float64(0)
bg:if uint32(J)<uint32(fk){goto bh
}
*_f64(a,uint32(g)+uint32(_consts[220]))=bb
aK= *_i32(a,uint32(d))
du=0
*_i64(a,uint32(aK)+uint32(_consts[221]))=du
*_i64(a,uint32(aK)+uint32(_consts[222]))=du
*_i32(a,uint32(aK)+uint32(_consts[223]))=0
*_i64(a,uint32(g)+uint32(_consts[224]))=4607182418800017408
*_i64(a,uint32(g)+uint32(_consts[225]))=4294967297
*_i64(a,uint32(g)+uint32(_consts[226]))=429496729700
goto aJ
aL:cZ= *_f64(a,uint32(p+312))
gF= *_f64(a,uint32(p+296))
*_i64(a,uint32(p+200))=base.I64_extend_i32_u(base.F64_ge(cZ,float64(0.5))&base.F64_gt(cZ,gF))
p=p+240
goto aK
aM: *_i64(a,uint32(aC-40))=0
goto aN
aP:c0= *_f64(a,uint32(j-224))
c1= *_f64(a,uint32(j+16))
gG= *_f64(a,uint32(j+32))
c2=base.F64_mul(c0,base.F64_sub(c1,gG))
if base.F64_gt(c2,float64(0.001))!=0{goto bi
}
c3=float64(0.03162277660168379)
bj:c4= *_f64(a,uint32(j+208))
c5=base.F64_sub(c0,c4)
c6=float64(0.001)
if base.F64_gt(c5,c6)!=0{goto bk
}
a8=c6
bl:c7=base.F64_sub(c1,c4)
c8=float64(0.001)
if base.F64_gt(c7,c8)!=0{goto bm
}
c9=c8
bn:a9=base.F64_mul(base.F64_div(c3,a8),base.F64_sqrt(base.F64_div(a8,c9)))
if base.F64_gt(a9,float64(1))!=0{goto bo
}
da=a9
bp:if base.F64_lt(a9,float64(0))!=0{goto bq
}
db=da
br: *_f64(a,uint32(j+216))=db
j=j+240
goto aO
bi:c3=base.F64_sqrt(c2)
goto bj
bk:a8=c5
goto bl
bm:c9=c7
goto bn
bo:da=float64(1)
goto bp
bq:db=float64(0)
goto br
aQ:dd=float64(30)
goto aR
aS:dg=de
goto aT
aU:dq=dn
goto aV
aW:ca=200
goto aX
aY:dt=dr
goto aZ
a0:aE=cb
goto a1
a2:cd=2025000
goto a3
a4:fb= *_i32(a,uint32(d)+uint32(_consts[202]))
fc= *_i32(a,uint32(d)+uint32(_consts[203]))
fd=Fn29488(m,fb,fc,ba)
a=m.M
z=fd
goto a5
a6:aF=32
cf=base.I32_trunc_sat_f64_s(base.F64_mul(ba,float64(0.75)))
if aF<=cf{goto bs
}
aG=cf
bt:cg=aG&1+aG
if z<cg{goto bu
}
aH=z
bv:if aH<=32{goto bw
}
aI=aH
bx: *_i32(a,uint32(d)+uint32(_consts[157]))=aI
I=aI
goto a7
bs:aG=aF
goto bt
bu:aH=cg
goto bv
bw:aI=aF
goto bx
a8:A=I+1
goto a9
ba: *_i32(a,uint32(d)+uint32(_consts[157]))=A
aJ=A
goto bb
bc:ch=z
goto bd
be:di=float64(-1e-06)
goto bf
bh:fl= *_i32(a,uint32(g)+uint32(_consts[193]))
fm= *_i32(a,uint32(fl)+12)
fn= *_i32(a,uint32(d)+uint32(_consts[227]))
gL= *_f64(a,uint32(g)+uint32(_consts[218]))
gM= *_f64(a,uint32(g)+uint32(_consts[219]))
gN=Fn29439(m,d+442808,fm,J,fn,gL,gM)
a=m.M
J=J+240
bb=base.F64_add(bb,gN)
goto bg
T: *_i32(a,uint32(i)+uint32(_consts[223]))=0
*_i64(a,uint32(i)+uint32(_consts[216]))=429496729601
u=0
*_i64(a,uint32(i)+uint32(_consts[217]))=u
*_i64(a,uint32(i)+uint32(_consts[218]))=u
*_i64(a,uint32(i)+uint32(_consts[219]))=u
*_i64(a,uint32(i)+uint32(_consts[220]))=u
*_i64(a,uint32(i)+uint32(_consts[221]))=u
*_i64(a,uint32(i)+uint32(_consts[222]))=u
*_i32(a,uint32(i)+uint32(_consts[228]))=100
*_i64(a,uint32(i)+uint32(_consts[225]))=4294967297
*_i64(a,uint32(i)+uint32(_consts[224]))=4607182418800017408
goto d
U:Fn26098(m,K,2,9106997,0)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto V
W:Fn26098(m,K,2,8806041,0)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
goto X
Y:Fn26098(m,K,2,9049914,0)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
goto Z
ab:fz= *_i32(a,uint32(b)+12)
*_i32(a,uint32(fz)+uint32(_consts[229]))=0
fA= *_i32(a,uint32(b)+12)
fB= *_i32(a,uint32(l1)+1036)
Fn29673(m,fA,fB)
a=m.M
fC= *_i32(a,uint32(b)+12)
fD= *_i32(a,uint32(l1)+1036)
Fn29671(m,fC,fD)
a=m.M
cr= *_i32(a,uint32(l1)+36)
fE= *_i32(a,uint32(o)+480)
if cr!=0{goto by
}
aP=fE
bz:cs= *_i32(a,uint32(l1)+32)
fF= *_i32(a,uint32(o)+484)
if cs!=0{goto bA
}
aQ=fF
bB:S=aP*aQ>>2
ct=1
if S!=0{goto bC
}
bD:aR=S*ct
aS=Fn26112(m,aR)
a=m.M
if aS==0{goto o
}
if aR!=0{goto bE
}
bF:cu=aS
bG:fH= *_i32(a,uint32(b)+12)
*_i32(a,uint32(fH)+uint32(_consts[230]))=cu
fI= *_i32(a,uint32(b)+12)
fJ= *_i32(a,uint32(fI)+uint32(_consts[230]))
if fJ==0{goto bH
}
bI:fN= *_i32(a,uint32(b)+12)
*_i32(a,uint32(fN)+uint32(_consts[231]))=S
fO= *_i32(a,uint32(b)+12)
T=0
*_i32(a,uint32(fO)+uint32(_consts[232]))=T
fP= *_i32(a,uint32(b)+12)
*_i32(a,uint32(fP)+uint32(_consts[233]))=T
fQ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(fQ)+uint32(_consts[234]))=T
fR= *_i32(a,uint32(b)+12)
*_i32(a,uint32(fR)+uint32(_consts[235]))=T
cv=3
cw=4
fS=base.I32_div_s(aP+cv,cw)
fT=base.I32_div_s(aQ+cv,cw)
r=fS*fT
cx=8
if r!=0{goto bJ
}
bK:aT=r*cx
aU=Fn26112(m,aT)
a=m.M
if aU==0{goto p
}
if aT!=0{goto bL
}
bM:cy=aU
bN:fV= *_i32(a,uint32(b)+12)
*_i32(a,uint32(fV)+uint32(_consts[236]))=cy
fW= *_i32(a,uint32(b)+12)
fX= *_i32(a,uint32(fW)+uint32(_consts[236]))
if fX==0{goto bO
}
bP:cz=8
if r!=0{goto bQ
}
bR:aV=r*cz
aW=Fn26112(m,aV)
a=m.M
if aW==0{goto q
}
if aV!=0{goto bS
}
bT:cA=aW
bU:f2= *_i32(a,uint32(b)+12)
*_i32(a,uint32(f2)+uint32(_consts[237]))=cA
f3= *_i32(a,uint32(b)+12)
f4= *_i32(a,uint32(f3)+uint32(_consts[237]))
if f4==0{goto bV
}
bW:aX= *_i32(a,uint32(b)+12)
dw=9223372034707292159
*_i64(a,uint32(aX)+uint32(_consts[238]))=dw
*_i32(a,uint32(aX)+uint32(_consts[239]))=2147483647
*_i64(a,uint32(aX)+uint32(_consts[240]))=dw
cB= *_i32(a,uint32(b)+12)
cC= *_i32(a,uint32(b)+8)
cD=532
f8= *_i32(a,uint32(cC)+uint32(_consts[171]))
f9= *_i32(a,uint32(f8)+72)
ga= *_i32(a,uint32(cB)+uint32(_consts[241]))
Fn27461(m,cB+16,cC+cD,f9,ga)
a=m.M
U= *_i32(a,uint32(b)+8)
cE=U+cD
gb= *_i32(a,uint32(U)+uint32(_consts[171]))
gc=int32(*_u8(a,uint32(gb)+77))
if gc!=0{goto bX
}
aY=3
bY:aZ=0
if aZ<aY{goto bZ
}
cF=aZ
b0:s=aZ
a0=cE
b1:if s!=16{goto b2
}
a4= *_i32(a,uint32(b)+8)
gg= *_i32(a,uint32(a4)+uint32(_consts[242]))
Fn26861(m,a4+9968,gg)
a=m.M
X=0
Y=a4+10000
b3:if base.B2i32(X==64)==0{goto b4
}
gh= *_i32(a,uint32(b)+8)
gi=8
*_u8(a,uint32(gh)+72)=uint8(gi)
gj= *_i32(a,uint32(b)+8)
gk= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(gj)+64)=gk
gl= *_i32(a,uint32(b)+8)
gm= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(gl)+68)=gm
gn= *_i32(a,uint32(b)+12)
a5=0
*_i32(a,uint32(gn)+uint32(_consts[243]))=a5
gp= *_i32(a,uint32(b)+12)
*_i32(a,uint32(gp)+uint32(_consts[244]))=a5
gq= *_i32(a,uint32(b)+8)
gr= *_i32(a,uint32(gq)+44)
*_i32(a,uint32(gr)+208)=a5
gs= *_i32(a,uint32(b)+12)
Z=gs
goto c
by:aP=(cr+7)>>2& -2
goto bz
bA:aQ=(cs+7)>>2& -2
goto bB
o:cu=0
goto bG
bC:fG=base.I32_div_u_s(int32(2147418101),S)
if uint32(fG)<uint32(ct){goto o
}
goto bD
bE:base.MemoryFill(m,aS,int32(0),aR)
goto bF
bH:fK= *_i32(a,uint32(b)+8)
fL= *_i32(a,uint32(fK)+44)
Fn26098(m,fL,2,8437910,0)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
goto bI
p:cy=0
goto bN
bJ:fU=base.I32_div_u_s(int32(2147418101),r)
if uint32(fU)<uint32(cx){goto p
}
goto bK
bL:base.MemoryFill(m,aU,int32(0),aT)
goto bM
bO:fY= *_i32(a,uint32(b)+8)
fZ= *_i32(a,uint32(fY)+44)
Fn26098(m,fZ,2,8549868,0)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
goto bP
q:cA=0
goto bU
bQ:f1=base.I32_div_u_s(int32(2147418101),r)
if uint32(f1)<uint32(cz){goto q
}
goto bR
bS:base.MemoryFill(m,aW,int32(0),aV)
goto bT
bV:f5= *_i32(a,uint32(b)+8)
f6= *_i32(a,uint32(f5)+44)
Fn26098(m,f6,2,8549920,0)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
goto bW
bX:aY=1
goto bY
bZ:cF=aY
goto b0
b5:s=s+1
a0=a0+228
goto b1
b2:cG=s*6688
cH=s*228
B=0
V=a0
a1=cE
b6:if B==cF{goto b5
}
cI=B*76
a2=0
cJ=base.B2i32(B!=a2)*3344
n= -76
t=a2
W=a2
b7:if n==0{goto b8
}
gd= *_i32(a,uint32(n)+uint32(_consts[245]))
cL=Fn27033(m,W)
a=m.M
if base.B2i32(s!=15)==0{goto b9
}
if cL!=W{goto ca
}
cQ=n+V
*_i32(a,uint32(cQ+200))=t+(cG+25176896+cJ)
*_i32(a,uint32(cQ+3848))=t+(cJ+(cG+25076576))
a3=t+gd
r:n=n+4
t=a3
W=W+1
goto b7
b8:cK=76
B=B+1
V=V+cK
a1=a1+cK
goto b6
b9:cM=n+a1
cN=0
*_i32(a,uint32(cM+3620))=cN
*_i32(a,uint32(cM)+uint32(_consts[246]))=cN
a3=t
goto r
ca:cO=n+V
cP=cL<<2
ge= *_i32(a,uint32(cI+(cH+(U+4304))+cP))
*_i32(a,uint32(cO+3848))=ge
gf= *_i32(a,uint32(cP+(U+656+cH+cI)))
*_i32(a,uint32(cO+200))=gf
a3=t
goto r
b4:dx=base.I64_extend_i32_u(int32(uint32(X)>>4))*72340172838076673
*_i64(a,uint32(Y)+8)=dx
*_i64(a,uint32(Y))=dx
X=X+1
Y=Y+48
goto b3
ac:gx= *_i32(a,uint32(b)+8)
gy= *_i32(a,uint32(gx)+44)
Fn26098(m,gy,2,9155741,0)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
goto ad
af:cS=int32(gW)
m.G0=b
cT=4
cU= *_i32(a,uint32(cS+cT))
a6= *_i32(a,uint32(cS))
cV=b+cT
cW= *_i32(a,uint32(a6)+4)
if cW==0{goto s
}
if cV==0{goto s
}
gB= *_i32(a,uint32(a6))
if gB==cV{goto cb
}
a7=0
cc:if a7==0{goto cd
}
bd=cU
be=a7
goto t
s:base.Wasm_trap_unreachable()
for{}
cb:a7=cW
goto cc
cd:Fn14365(m,a6,cU)
a=m.M
gC=m.ExcPending
if gC!=0{goto ag
}
base.Wasm_trap_unreachable()
for{}
}
func Fn31578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var cJ,cK,cL,b,c,a5,cM,cN,cO,cP,cQ,cR,o,af,cS,cT int32
var a6,cU,cV,p,a7,a8,cW,cX,cY,u,cZ,c0,a9,ba,q,d int32
var v,c1,ag,ah,c2,w,ai,c3,x,bb,bc,y,aj,bd,ak,be int32
var bf,bg,z,al,c4,bh,bi,am,bj,bk,A,k,B,an,C,ao int32
var c5,D,E,bl,ap,aq,bm,bn,bo,F,c6,ar,c7,bp,bq,br int32
var as,bs,r,G,H,bt,I,f,bu,bv,c8,c9,bw,da,db,at int32
var dc,dd,bx,by,bz,de,df,dg,au,dh,di,bA,bB,av,aw,bC int32
var J,ax,dj,dk,K,dl,bD,bE,e,ay,az,dm,aA,aB,dn,L int32
var aC,do,N,bF,bG,O,aD,bH,aE,bI,bJ,aF,bK,dp,dq,bL int32
var aG,P,aH,dr,Q,R,bM,aI,aJ,bN,bO,aK,ds,bP,dt,du int32
var bQ,S,dv,bR,bS,bT,dw,dx,bU,dy,dz,bV,bW,dA,bX,bY int32
var bZ,aL,aM,i,b0,b1,g,b2,aN,T,h,b3,U,b4,V,b5 int32
var aO,W,b6,b7,b8,j,l,aP,dB,dC,b9,dD,aQ,dE,dF,dG int32
var s,ca,cb,dH,dI,aR,aS,aT,dJ,aU,cc,cd,ce,dK,dL,aV int32
var aW,aX,dM,aY,cf,cg,ch,X,aZ,a0,ci,dN,Y,cj,dO,t int32
var dP,ck,dQ,cl,dR,cm,dS,cn,n,co,cp,Z,cq,dT,aa,a1 int32
var dU,dV,ab,ac,dW,dX,cr,cs,dY,dZ,d0,a2,ct,d1,d2 int32
var a3,d3,d4,d5,cu,cv,cw,cx,cy,cz,cA,d6,cB,cC,d7,a4 int64
var cD,ad,cE,cF,d8,cG,ae,cH,cI,d9 int64
_,_=c2,dn
cJ=m.G0
cK=m.G4
if cJ-cK<65536{goto D
}
cL=m.G0
b=cL-80
m.G0=b
c= *_i32(a,uint32(l0))
if l5!=0{goto l
}
a5= *_i32(a,uint32(l0)+4)
cM=int32(*_u8(a,uint32(a5)+12))
if cM!=0{goto l
}
a3=0
*_i64(a,uint32(b)+52)=a3
*_i64(a,uint32(b)+60)=a3
*_i64(a,uint32(b)+68)=a3
cN= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+48)=cN
Fn31578(m,a5,l1,l2,b+48,l4,1)
a=m.M
cO=m.ExcPending
if cO!=0{goto m
}
l:cP=int32(*_u8(a,uint32(l3)+4))
if cP!=0{goto n
}
cQ= *_i32(a,uint32(l2)+16)
cR= *_i32(a,uint32(l1)+16)
o=cQ+cR
if 97<=uint32(o){goto E
}
*_i32(a,uint32(l3)+8)=o
cV=257
*_u16(a,uint32(l3)+4)=uint16(cV)
p=int32(uint32(o+7)>>3)
*_i32(a,uint32(l3)+12)=p
if o==0{goto n
}
a7=0
if p==a7{goto o
}
if p==0{goto o
}
base.MemoryFill(m,l3+16,int32(255),p)
o:a8=l3+p+15
cW=int32(*_u8(a,uint32(a8)))
cX=cW&(int32(-1)<<(uint((a7-o)&7)%32))
*_u8(a,uint32(a8))=uint8(cX)
n: *_i64(a,uint32(l0)+20)=0
d3= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+48)=d3
d4= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+56)=d4
d5= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(b)+64)=d5
cY= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(b)+72)=cY
u= *_i32(a,uint32(l1)+16)
cZ= *_i32(a,uint32(l3)+8)
if uint32(cZ)<uint32(u){goto c
}
c0=int32(*_u8(a,uint32(c)+249))
if c0!=0{goto F
}
G:if u!=0{goto H
}
if l5==0{goto I
}
J:bT= *_i32(a,uint32(l0)+20)
if bT==0{goto p
}
dw= *_i32(a,uint32(l0)+36)
if 0<dw{goto p
}
dx= *_i32(a,uint32(l0+bT*20+16))
if 0<=dx{goto q
}
p:a4=0
*_i64(a,uint32(b)+28)=a4
bU=0
*_i32(a,uint32(b)+36)=bU
*_i32(a,uint32(b)+24)=49
*_i64(a,uint32(b))=a4
*_i64(a,uint32(b)+8)=a4
*_i32(a,uint32(b)+16)=bU
dy= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+40)=dy
Fn31586(m,l0,b+24,b)
a=m.M
q:dz= *_i32(a,uint32(l0)+8)
bV=0
*_i32(a,uint32(dz)+16)=bV
bW= *_i32(a,uint32(l0)+20)
if bW==bV{goto b
}
bZ=bW
aL=l0+8
K:aM=l0+28
i=0
b0=bZ
L:b1=i+1
g=aM+i*20
b2= *_i32(a,uint32(g))
aN=b2&12
if aN!=0{goto M
}
T=i
N:h=aM+T*20
if b2&16!=0{goto r
}
b3=65536
U= *_i32(a,uint32(g)+12)
b4=65535
V=U&b4
b5=b3-V
aO= *_i32(a,uint32(h)+12)
W=aO&b4
b6=b3-W
if uint32(b5)<uint32(b6){goto O
}
b7=b6
P:if W!=0{goto Q
}
b8=0
R:if V!=0{goto S
}
j=0
T:if uint32(V)<uint32(W){goto U
}
l=W
V:aP=0-l
if uint32(T)<uint32(b0-1){goto W
}
X:if i==0{goto s
}
dC= *_i32(a,uint32(g-8))
if dC<=U-l-32768{goto s
}
s=j
d: *_i32(a,uint32(g)+12)=s+U
if aN==0{goto r
}
*_i32(a,uint32(h)+12)=aO+s
r:if i==0{goto t
}
ca= *_i32(a,uint32(g)+8)
cb= *_i32(a,uint32(g-12))
if ca==cb{goto t
}
dH= *_i32(a,uint32(g)+12)
dI= *_i32(a,uint32(g-8))
aR=dH-dI
aS=ca-cb
aT=0
cD=base.I64_extend_i32_s(aS)
dJ=base.B2i32(aS<aT)
if aS<aT{goto Y
}
ad=cD
Z:if ad==0{goto aa
}
cE=base.I64_extend_i32_s(aR)
if aR<0{goto ab
}
cF=cE
ac:d8=base.I64_div_u_s(cF<<16+int64(uint64(ad)>>1),ad)
aU=base.I32_wrap_i64(d8)
ad:if base.B2i32(aR<0)^dJ!=0{goto ae
}
cc=aU
af: *_i32(a,uint32(g-4))=cc
t:if aN!=0{goto ag
}
cg=i
ah:ch=cg+1
X= *_i32(a,uint32(l0)+20)
if uint32(ch)<uint32(X){i=ch
b0=X
goto L
}
aZ= *_i32(a,uint32(aL))
a0= *_i32(a,uint32(aZ)+16)
if a0!=0{goto ai
}
aj:if l5!=0{goto b
}
if X==0{goto b
}
n=l0+28
co=0
cp=X
ak:Z= *_i32(a,uint32(n))
if Z&32==0{goto al
}
a2=cp
am:ct=co+1
if uint32(ct)<uint32(a2){n=n+20
co=ct
cp=a2
goto ak
}
b:d1=0
*_u8(a,uint32(l3)+5)=uint8(d1)
d2=1
*_u8(a,uint32(l0)+12)=uint8(d2)
c:m.G0=b+80
return
D:base.Wasm_trap_unreachable()
for{}
m:return
E:af= *_i32(a,uint32(l3))
if af==0{goto u
}
cS= *_i32(a,uint32(af))
if cS!=0{goto u
}
*_i32(a,uint32(af))=18
u:cT=int32(*_u8(a,uint32(c)+8))
if cT==0{goto c
}
a6=0
*_u8(a,uint32(l0)+13)=uint8(a6)
cU= *_i32(a,uint32(l3))
*_i32(a,uint32(cU))=a6
goto c
F: *_i32(a,uint32(b)+40)=0
cu=0
*_i64(a,uint32(b)+32)=cu
*_i64(a,uint32(b)+24)=cu
a9=b+24
Fn31586(m,l0,c+288,a9)
a=m.M
Fn31586(m,l0,a9,c+268)
a=m.M
goto G
I:dA= *_i32(a,uint32(l0)+8)
bX=0
*_i32(a,uint32(dA)+16)=bX
bY= *_i32(a,uint32(l0)+20)
if bY==bX{goto b
}
bZ=bY
aL=l0+8
goto K
H:ba=b- -64
q=ba
d=0
v=128
an:c1=int32(*_u8(a,uint32(q)))
if v&c1==0{goto e
}
cv=0
*_i64(a,uint32(b)+24)=cv
*_i64(a,uint32(b)+32)=cv
*_i32(a,uint32(b)+40)=0
ag= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(l1)+16)
c2=base.B2i32(uint32(d)<uint32(ah))
if uint32(d)<uint32(ah){x=d
goto f
}
w=0
ai= *_i32(a,uint32(l1)+4)
if ai==w{x=w
goto f
}
c3= *_i32(a,uint32(ai))
if c3!=0{x=w
goto f
}
*_i32(a,uint32(ai))=130
x=w
f:bb= *_i32(a,uint32(l1)+24)
bc= *_i32(a,uint32(l1)+8)
y=bb+bc*x
aj= *_i32(a,uint32(y)+8)
bd= *_i32(a,uint32(y)+4)
ak=aj-bd
if ak== -1376256{goto ao
}
if ak== -1310720{goto ap
}
if ak<0{goto aq
}
bf=bd
ar:bg=bf
z=4
as: *_i32(a,uint32(b)+40)=ag
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+28)=d
al=l4+bg
*_i32(a,uint32(b)+32)=al
c4=int32(*_u8(a,uint32(y)))
if c4==0{am=al
bj=z
goto v
}
bh= *_i32(a,uint32(y)+12)
*_i32(a,uint32(b)+36)=bh
bi=z|16
*_i32(a,uint32(b)+24)=bi
A=al
k=bi
B=bh
at:cx=0
*_i64(a,uint32(b))=cx
*_i64(a,uint32(b)+8)=cx
*_i32(a,uint32(b)+16)=0
an= *_i32(a,uint32(l0)+16)
if uint32(d)<uint32(ah){D=d
goto g
}
C=0
ao= *_i32(a,uint32(l1)+4)
if ao==C{D=C
goto g
}
c5= *_i32(a,uint32(ao))
if c5!=0{D=C
goto g
}
*_i32(a,uint32(ao))=130
D=C
g:E=bb+D*bc
bl= *_i32(a,uint32(E)+8)
ap= *_i32(a,uint32(E)+4)
aq=bl-ap
if aq== -1310720{goto au
}
if aq== -1376256{goto av
}
if aq<0{goto aw
}
bn=bl
ax:bo=bn
F=8
ay: *_i32(a,uint32(b))=F
*_i32(a,uint32(b)+16)=an
*_i32(a,uint32(b)+4)=d
c6= *_i32(a,uint32(c)+232)
ar=l4+bo+c6<<1
*_i32(a,uint32(b)+8)=ar
c7=int32(*_u8(a,uint32(E)))
if c7==0{br=F
as=ar
goto w
}
bp= *_i32(a,uint32(E)+16)
*_i32(a,uint32(b)+12)=bp
bq=F|16
*_i32(a,uint32(b))=bq
r=bq
G=ar
H=bp
az:if(r|k)&16!=0{goto x
}
bt= *_i32(a,uint32(c)+244)
if bt==0{goto e
}
I= *_i32(a,uint32(c)+260)
f=c+324
bu=bt
aA:bv=f-16
c8=int32(*_u8(a,uint32(f)))
if c8!=0{goto aB
}
if r&10==0{goto a
}
bz= *_i32(a,uint32(bv))
if G<bz-I{goto a
}
de= *_i32(a,uint32(f-12))
if de+I<G{goto a
}
df=int32(*_u8(a,uint32(c)+248))
if df!=0{goto aC
}
au=(H+32768)& -65536
dh= *_i32(a,uint32(c)+256)
if G-bz<dh{av=au
goto y
}
di= *_i32(a,uint32(f-4))
bA=di+65536
if bA<au{goto aD
}
bB=bA
aE:av=bB
y:aw=av-H
if k==0{ax=aw
goto z
}
*_i32(a,uint32(b)+24)=k|16
*_i32(a,uint32(b)+36)=aw+B
ax=aw
z: *_i32(a,uint32(b))=r|16
*_i32(a,uint32(b)+12)=ax+H
x:Fn31586(m,l0,b+24,b)
a=m.M
dj=int32(*_u8(a,uint32(q)))
dk=dj&(v^ -1)
*_u8(a,uint32(q))=uint8(dk)
e:K=7
dl=base.B2i32(d&K==K)
if d&K==K{goto aF
}
bD=int32(uint32(v)>>1)&127
aG:bE=d+1
if bE!=u{q=dl+q
d=bE
v=bD
goto an
}
if l5!=0{goto J
}
e=0
ay=128
az=ba
aH:dm=int32(*_u8(a,uint32(az)))
if ay&dm!=0{goto aI
}
aJ:S=7
dv=base.B2i32(e&S==S)
if e&S==S{goto aK
}
bR=int32(uint32(ay)>>1)&127
aL:bS=e+1
if u!=bS{e=bS
ay=bR
az=dv+az
goto aH
}
goto q
v:cw=base.I64_extend_i32_s(am)*base.I64_extend_i32_s(ag)
bk=base.I32_wrap_i64(int64(uint64(cw+cw>>63+32768)>>16))
*_i32(a,uint32(b)+36)=bk
A=am
k=bj
B=bk
goto at
ao:bg=aj
z=1
goto as
ap: *_i32(a,uint32(b)+40)=ag
*_i32(a,uint32(b)+32)=l4
be=0
*_i32(a,uint32(b)+24)=be
*_i32(a,uint32(b)+28)=d
am=l4
bj=be
goto v
aq:bf=aj
goto ar
w:cy=base.I64_extend_i32_s(as)*base.I64_extend_i32_s(an)
bs=base.I32_wrap_i64(int64(uint64(cy+cy>>63+32768)>>16))
*_i32(a,uint32(b)+12)=bs
r=br
G=as
H=bs
goto az
au:bo=ap
F=2
goto ay
av: *_i32(a,uint32(b)+16)=an
*_i32(a,uint32(b)+8)=l4
bm=0
*_i32(a,uint32(b))=bm
*_i32(a,uint32(b)+4)=d
br=bm
as=l4
goto w
aw:bn=ap
goto ax
aM: *_i32(a,uint32(b)+24)=k|16
*_i32(a,uint32(b)+36)=J
if r==0{goto x
}
ax=J-B
goto z
h:goto aM
a:bC=bu-1
if bC!=0{f=f+20
bu=bC
goto aA
}
goto e
aB:if k&5==0{goto a
}
c9= *_i32(a,uint32(bv))
if A<c9-I{goto a
}
bw= *_i32(a,uint32(f-12))
if bw+I<A{goto a
}
da=int32(*_u8(a,uint32(c)+248))
if da!=0{goto aN
}
at=(B+32768)& -65536
dc= *_i32(a,uint32(c)+256)
if bw-A<dc{J=at
goto h
}
dd= *_i32(a,uint32(f-4))
bx=dd-65536
if at<bx{goto aO
}
by=bx
aP:J=by
goto h
aN:db= *_i32(a,uint32(f-4))
J=db
goto h
aO:by=at
goto aP
aC:dg= *_i32(a,uint32(f-4))
av=dg
goto y
aD:bB=au
goto aE
aF:bD=128
goto aG
aI:cz=0
*_i64(a,uint32(b)+24)=cz
*_i64(a,uint32(b)+32)=cz
*_i32(a,uint32(b)+40)=0
aA= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(l1)+16)
dn=base.B2i32(uint32(e)<uint32(aB))
if uint32(e)<uint32(aB){N=e
goto i
}
L=0
aC= *_i32(a,uint32(l1)+4)
if aC==L{N=L
goto i
}
do= *_i32(a,uint32(aC))
if do!=0{N=L
goto i
}
*_i32(a,uint32(aC))=130
N=L
i:bF= *_i32(a,uint32(l1)+24)
bG= *_i32(a,uint32(l1)+8)
O=bF+bG*N
aD= *_i32(a,uint32(O)+8)
bH= *_i32(a,uint32(O)+4)
aE=aD-bH
if aE== -1376256{goto aQ
}
if aE== -1310720{goto aR
}
if aE<0{goto aS
}
bI=bH
aT:bJ=bI
aF=4
aU: *_i32(a,uint32(b)+40)=aA
*_i32(a,uint32(b)+24)=aF
*_i32(a,uint32(b)+28)=e
bK=l4+bJ
*_i32(a,uint32(b)+32)=bK
dp=int32(*_u8(a,uint32(O)))
if dp==0{bL=bK
goto A
}
dq= *_i32(a,uint32(O)+12)
*_i32(a,uint32(b)+36)=dq
*_i32(a,uint32(b)+24)=aF|16
aV:cB=0
*_i64(a,uint32(b))=cB
*_i64(a,uint32(b)+8)=cB
*_i32(a,uint32(b)+16)=0
aG= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(aB){Q=e
goto j
}
P=0
aH= *_i32(a,uint32(l1)+4)
if aH==P{Q=P
goto j
}
dr= *_i32(a,uint32(aH))
if dr!=0{Q=P
goto j
}
*_i32(a,uint32(aH))=130
Q=P
j:R=bF+Q*bG
bM= *_i32(a,uint32(R)+8)
aI= *_i32(a,uint32(R)+4)
aJ=bM-aI
if aJ== -1310720{goto aW
}
if aJ== -1376256{goto aX
}
if aJ<0{goto aY
}
bN=bM
aZ:bO=bN
aK=8
a0: *_i32(a,uint32(b))=aK
*_i32(a,uint32(b)+16)=aG
*_i32(a,uint32(b)+4)=e
ds= *_i32(a,uint32(c)+232)
bP=l4+bO+ds<<1
*_i32(a,uint32(b)+8)=bP
dt=int32(*_u8(a,uint32(R)))
if dt==0{bQ=bP
goto B
}
du= *_i32(a,uint32(R)+16)
*_i32(a,uint32(b)+12)=du
*_i32(a,uint32(b))=aK|16
a1:Fn31586(m,l0,b+24,b)
a=m.M
goto aJ
A:cA=base.I64_extend_i32_s(bL)*base.I64_extend_i32_s(aA)
d6=int64(uint64(cA+cA>>63+32768)>>16)
*_u32(a,uint32(b)+36)=uint32(d6)
goto aV
aQ:bJ=aD
aF=1
goto aU
aR: *_i32(a,uint32(b)+40)=aA
*_i32(a,uint32(b)+32)=l4
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+28)=e
bL=l4
goto A
aS:bI=aD
goto aT
B:cC=base.I64_extend_i32_s(bQ)*base.I64_extend_i32_s(aG)
d7=int64(uint64(cC+cC>>63+32768)>>16)
*_u32(a,uint32(b)+12)=uint32(d7)
goto a1
aW:bO=aI
aK=2
goto a0
aX: *_i32(a,uint32(b)+16)=aG
*_i32(a,uint32(b)+8)=l4
*_i32(a,uint32(b))=0
*_i32(a,uint32(b)+4)=e
bQ=l4
goto B
aY:bN=aI
goto aZ
aK:bR=128
goto aL
M:T=b1
goto N
O:b7=b5
goto P
Q:b8=b7
goto R
S:j=b8
goto T
U:l=V
goto V
a2:if i!=0{goto a3
}
a4:if uint32(l)<=uint32(j){s=aP
goto d
}
aQ=aP
a5:dE=int32(*_u8(a,uint32(h+20)))
if dE&16==0{goto a6
}
a7:s=aQ
goto d
W:dB= *_i32(a,uint32(h+32))
if dB<aO+j+32768{goto a2
}
goto X
s:if uint32(l)<uint32(j){goto a8
}
b9=j
a9:s=b9
goto d
a8:b9=aP
goto a9
a3:dD= *_i32(a,uint32(g-8))
if U-l-32768<dD{aQ=0
goto a5
}
goto a4
a6: *_i32(a,uint32(b)+24)=T
*_i32(a,uint32(b)+28)=j-aQ
dF= *_i32(a,uint32(aL))
Fn31583(m,dF,b+24)
a=m.M
dG=m.ExcPending
if dG!=0{goto m
}
goto a7
Y:ad=0-cD
goto Z
aa:aU=2147483647
goto ad
ab:cF=0-cE
goto ac
ae:cc=aT-aU
goto af
ag:cd= *_i32(a,uint32(h)+8)
ce= *_i32(a,uint32(h-12))
if cd!=ce{goto ba
}
bb:cg=b1
goto ah
ba:dK= *_i32(a,uint32(h)+12)
dL= *_i32(a,uint32(h-8))
aV=dK-dL
aW=cd-ce
aX=0
cG=base.I64_extend_i32_s(aW)
dM=base.B2i32(aW<aX)
if aW<aX{goto bc
}
ae=cG
bd:if ae==0{goto be
}
cH=base.I64_extend_i32_s(aV)
if aV<0{goto bf
}
cI=cH
bg:d9=base.I64_div_u_s(cI<<16+int64(uint64(ae)>>1),ae)
aY=base.I32_wrap_i64(d9)
bh:if base.B2i32(aV<0)^dM!=0{goto bi
}
cf=aY
bj: *_i32(a,uint32(h-4))=cf
goto bb
bc:ae=0-cG
goto bd
be:aY=2147483647
goto bh
bf:cI=0-cH
goto bg
bi:cf=aX-aY
goto bj
ai:ci= *_i32(a,uint32(aZ)+8)
dN= *_i32(a,uint32(aZ)+24)
Y=dN+ci*(a0-1)
cj=a0
bk:dO= *_i32(a,uint32(Y))
t=aM+dO*20
dP= *_i32(a,uint32(t+32))
ck= *_i32(a,uint32(Y+4))
dQ= *_i32(a,uint32(t)+12)
cl=ck+dQ
if dP<cl+32768{goto C
}
*_i32(a,uint32(t)+12)=cl
dR=int32(*_u8(a,uint32(t)))
if dR&12==0{goto C
}
cm=t-8
dS= *_i32(a,uint32(cm))
*_i32(a,uint32(cm))=dS+ck
C:cn=cj-1
if cn!=0{Y=Y+(0-ci)
cj=cn
goto bk
}
goto aj
al:cq= *_i32(a,uint32(n+4))
dT= *_i32(a,uint32(l1)+16)
if uint32(cq)<uint32(dT){ab=Z
ac=cq
goto k
}
aa=0
a1= *_i32(a,uint32(l1)+4)
if a1==aa{ab=Z
ac=aa
goto k
}
dU= *_i32(a,uint32(a1))
if dU!=0{ab=Z
ac=aa
goto k
}
*_i32(a,uint32(a1))=130
dV= *_i32(a,uint32(n))
ab=dV
ac=aa
k:dW= *_i32(a,uint32(l1)+24)
dX= *_i32(a,uint32(l1)+8)
cr=dW+dX*ac
if ab&10!=0{goto bl
}
cs=12
bm:dY= *_i32(a,uint32(n+12))
*_i32(a,uint32(cr+cs))=dY
dZ=1
*_u8(a,uint32(cr))=uint8(dZ)
d0= *_i32(a,uint32(l0)+20)
a2=d0
goto am
bl:cs=16
goto bm
}
func Fn32582(m*base.Module,l0 int32,l1 int32)int32{base.Wasm_trap_unreachable()
for{}
}
func Fn33247(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,dC,J,dD,d,bo,bp,f,bq,g,ae,br,b,w,K,n int32
var af,ag,ah,L,bs,bt,bu,ai,aj,N,bv,O,x,o,ak,al int32
var P,bw,am,bx,by,bz,an,e,ao,ap,aq,ar,as,at,bA,p int32
var bB,y,bC,z,au,bD,bE,bF,dE,bG,bH,bI,dF,Q,R,av int32
var aw,bJ,bK,dG,bL,bM,bN,dH,ax,ay,bO,az,bP,bQ,bR,bS int32
var bT,dI,bU,aA,bV,bW,aB,aC,bX,bY,bZ,aD,b0,q,r,b1 int32
var h,b2,b3,b4,b5,b6,b7,b8,b9,ca,aE,cb,cc,aF,s,S int32
var cd,ce,cf,A,B,aG,cg,dJ,ch,dK,ci,aH,dL,cj,dM,ck int32
var aI,cl,cm,cn,aJ,co,dN,C,c,T,D,U,cp,cq,cr,aK int32
var dO,cs,E,aL,aM,aN,V,dP,dQ,ct,cu,i,F,aO,cv,aP int32
var cw,aQ,dR,cx,aR,dS,aS,cy,aT,aU,cz,cA,t,aV,aW,aX int32
var cB,cC,aY,W,cD,cE,aZ,X,cF,a0,a1,cG,cH,cI,cJ,cK int32
var cL,j,u,G,a2,cM,cN,a3,Y,dT,a4,a5,a6,cO,cP,cQ int32
var dU,cR,dV,dW,dX,H,v,a7,cS,cT,cU,Z,cV,a8,cW,aa int32
var cX,a9,cY,ba,cZ,c0,c1,c2,c3,c4,c5,bb,bc,bd,be,c6 int32
var c7,c8,c9,da,ab,db,dY,bf,bg,ac,ad,dc,dd,dZ,de,df int32
var dg,d0,bh,bi,dh,di,dj,bj,dk,dl,dm,dn,do,d1,bk,dp int32
var d2,d3,d4,dq,dr,I,bl,ds,dt,du,bm,dv,k,dw,dx,dy int32
var d5,d6,d7,dz,d8,d9,ea,eb,ec,dA,dB,bn int32
var ed,ee,ef,eg int64
l=0
dC=m.G0
J=dC-16
m.G0=J
dD=m.G0
d=dD-160
m.G0=d
bo=1
if l1&16777215==l{f=bo
goto f
}
if l1&65535==0{f=2
goto f
}
if l1&255!=0{goto m
}
bp=3
n:f=bp
f:if l2&16777215==0{g=bo
goto g
}
if l2&65535==0{goto o
}
if l2&255!=0{goto p
}
bq=3
q:g=bq
g:if uint32(l2)<=uint32(l1){aJ=l
goto h
}
if uint32(f)<uint32(g){goto r
}
s:ae=80
br=0
base.MemoryFill(m,d+ae,br,ae)
base.MemoryFill(m,d,br,ae)
b= *_i32(a,uint32(l0))
if b<f{goto t
}
ai=l1
u:aj=32-b<<3
if 4278190080<=uint32(ai){goto v
}
N=int32(int64(int32(1)<<(uint(aj)%32))+int64(ai))
w:if b<g{goto x
}
bz=l2
y:an=int32(int64(bz)+int64(int32(-1)<<(uint(aj)%32)))
if uint32(an)<uint32(N){goto z
}
aE=0
*_i32(a,uint32(l0)+160)=aE
cb=l0+160
cc=int32(uint32(an-N)>>(uint(aj)%32))
if cc<aE{s=cb
S=aE
goto i
}
aF=1
*_i32(a,uint32(l0)+160)=aF
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+48)=an
*_i32(a,uint32(l0)+44)=N
*_i32(a,uint32(l0)+56)=cc+aF
s=cb
S=aF
i:if b<=3{goto A
}
cn=S
B:aJ=base.B2i32(0<cn)
h:m.G0=d+160
if aJ==0{bn=l
goto c
}
co=l0+56
dN= *_i32(a,uint32(l0)+160)
C=dN
d:c= *_i32(a,uint32(l0)+52)
if C<=0{goto j
}
T=l3
D=co
U=0
C:cp= *_i32(a,uint32(D-4))
if c+1<cp{goto j
}
cq= *_i32(a,uint32(D))
if T<=cq{goto D
}
cs=U+1
if C!=cs{T=T-cq
D=D+16
U=cs
goto C
}
j:if c==4{bn=l
goto c
}
E=0
aL= *_i32(a,uint32(l0)+160)
if aL<=E{i=E
F=E
goto k
}
aM=E
aN=E
V=l0+56
E:dP= *_i32(a,uint32(V-4))
if dP!=c{i=aM
F=aN
goto k
}
dQ= *_i32(a,uint32(V))
ct=dQ+aM
cu=aN+1
if aL!=cu{aM=ct
aN=cu
V=V+16
goto E
}
i=ct
F=aL
k:aO=l0+24
cv=1
aP=c+cv
cw=aP<<2
aQ=aO+cw
dR= *_i32(a,uint32(aQ))
cx=l0+4
aR=cx+cw
dS= *_i32(a,uint32(aR))
aS=dR-dS+cv
if l3<=aS*i{goto F
}
dr=0
G:if dr!=0{goto e
}
I= *_i32(a,uint32(l0)+160)
if I<=0{C=I
goto d
}
bl=c+1
ds=bl<<2
dt=l0+24+ds
du=ds+(l0+4)
bm=32-bl<<3
dv=int32(-256)<<(uint(bm)%32)
k=co
dw=I
H:dx=k-12
dy=k-4
d5= *_i32(a,uint32(dy))
if d5!=c{C=I
goto d
}
d6= *_i32(a,uint32(dx))
d7= *_i32(a,uint32(du))
*_i32(a,uint32(dx))=int32(int64(d6&dv)|int64(d7<<(uint(bm)%32)))
dz=k-8
d8= *_i32(a,uint32(dz))
d9= *_i32(a,uint32(dt))
*_i32(a,uint32(dz))=int32(int64(d8&dv)|int64(d9<<(uint(bm)%32)))
ea= *_i32(a,uint32(du))
eb= *_i32(a,uint32(dt))
*_i32(a,uint32(dy))=bl
ec= *_i32(a,uint32(k))
dA=1
*_i32(a,uint32(k))=ec*(eb-ea+dA)
dB=dw-dA
if dB!=0{k=k+16
dw=dB
goto H
}
C=I
goto d
m:bp=4
goto n
o:g=2
goto g
p:bq=4
goto q
r:if l1==int32(-1)<<(uint(32-f<<3)%32)&l2{aJ=l
goto h
}
goto s
t:w=l1
K=40-f<<3
n=d+80+f<<4
af=f<<2+l0+24
ag=f
I:ah= *_i32(a,uint32(af))
L=K-8
bs=int32(uint32(w)>>(uint(L)%32))&255
if uint32(bs)<uint32(ah){goto J
}
K:bt=int32(-1)<<(uint(K)%32)&w
bu=ag-1
if b<bu{w=bt
K=K+8
n=n-16
af=af-4
ag=bu
goto I
}
ai=bt
goto u
J: *_i32(a,uint32(n+12))=ah-bs
*_i32(a,uint32(n+8))=ag
*_i32(a,uint32(n))=int32(int64(int32(1)<<(uint(L)%32))+int64(w))
*_i32(a,uint32(n+4))=int32(int64(int32(-256)<<(uint(L)%32)&w)|int64(ah<<(uint(L)%32)))
goto K
v:N= -1
goto w
x:bv=4
O=40-g<<3
x=l2
o=d+g<<(uint(bv)%32)
ak=g<<2+l0+bv
al=g
L:P=O-8
bw=int32(uint32(x)>>(uint(P)%32))&255
am= *_i32(a,uint32(ak))
if uint32(am)<uint32(bw){goto M
}
N:bx=int32(-1)<<(uint(O)%32)&x
by=al-1
if b<by{O=O+8
x=bx
o=o-16
ak=ak-4
al=by
goto L
}
bz=bx
goto y
M: *_i32(a,uint32(o+12))=bw-am
*_i32(a,uint32(o+8))=al
*_i32(a,uint32(o+4))=int32(int64(int32(-1)<<(uint(P)%32))+int64(x))
*_i32(a,uint32(o))=int32(int64(int32(-256)<<(uint(P)%32)&x)|int64(am<<(uint(P)%32)))
goto N
z:if 3<b{goto a
}
e=4
ao=l
ap=l0+36
aq=d+60
ar=d+140
as=b^3
at=32
O:bA=e<<4
p=bA+(d+80)
bB= *_i32(a,uint32(p)+12)
if bB<=0{goto b
}
y=bA+d
bC= *_i32(a,uint32(y)+12)
if bC<=0{goto b
}
z= *_i32(a,uint32(p)+4)
au= *_i32(a,uint32(y))
if uint32(au)<uint32(z){goto P
}
if z==au{goto b
}
bG=e<<3
bH=32-bG
bI=int32(uint32(z)>>(uint(bH)%32))&255
dF= *_i32(a,uint32(l0+24+e<<2))
if uint32(bI)<uint32(dF){goto Q
}
Q=ao
R=ap
av=at
aw=e
bJ=z
R:bK=4
dG= *_i32(a,uint32(R))
bL=av-8
bM=aw-1
if aw<bK{goto S
}
bN=0
T:dH= *_i32(a,uint32(R-16))
ax=int32(int64(int32(int64(int32(-256)<<(uint(Q)%32))|int64(bN))&bJ)|int64(dH<<(uint(Q)%32)))
ay=Q+8
bO=int32(uint32(ax)>>(uint(ay)%32))&255
if uint32(dG)<=uint32(bO){Q=ay
R=R-bK
av=bL
aw=bM
bJ=ax
goto R
}
az=ay
bP=bL
bQ=bM
bR=bO
bS=ax
U:if bQ<4{goto V
}
bT=0
W:if int32(int64(int32(int64(int32(-256)<<(uint(az)%32))|int64(bT))&bS)|int64((bR+1)<<(uint(az)%32)))!=au{goto b
}
dI= *_i32(a,uint32(y)+4)
*_i32(a,uint32(p)+4)=dI
bU=bB+bC
X: *_i32(a,uint32(y)+12)=0
*_i32(a,uint32(p)+12)=bU
aA=e-1
if aA<=b{goto a
}
bV=(e+(b^ -1))&3
if bV!=0{goto Y
}
aD=aA
Z:if uint32(e-b-2)<3{goto a
}
b0=aD<<4|12
q=d+b0
r=d+80+b0
b1=aD
aa:h=0
*_i32(a,uint32(r))=h
*_i32(a,uint32(q))=h
b2=16
*_i32(a,uint32(q-b2))=h
*_i32(a,uint32(r-b2))=h
b3=32
*_i32(a,uint32(q-b3))=h
*_i32(a,uint32(r-b3))=h
b4=48
*_i32(a,uint32(q-b4))=h
*_i32(a,uint32(r-b4))=h
b5= -64
b6=b1-4
if b<b6{q=q+b5
r=r+b5
b1=b6
goto aa
}
a:ca=0
*_i32(a,uint32(l0)+160)=ca
s=l0+160
S=ca
goto i
b:b7=8
b8=16
b9=e-1
if b<b9{e=b9
ao=ao+b7
ap=ap-4
aq=aq-b8
ar=ar-b8
as=as+3
at=at-b7
goto O
}
goto a
P:bD= *_i32(a,uint32(y)+4)
*_i32(a,uint32(p)+4)=bD
bE=32-e<<3
bF=255
dE= *_i32(a,uint32(p))
bU=int32(uint32(bD)>>(uint(bE)%32))&bF-int32(uint32(dE)>>(uint(bE)%32))&bF+1
goto X
Q:az=bH
bP=bG
bQ=e
bR=bI
bS=z
goto U
S:bN=int32(base.Ui32(int32(-1))>>(uint(av)%32))
goto T
V:bT=int32(base.Ui32(int32(-1))>>(uint(bP)%32))
goto W
Y:bW=as&3
aB=aq
aC=ar
ab:bX=0
*_i32(a,uint32(aC))=bX
*_i32(a,uint32(aB))=bX
bY=16
bZ=bW-1
if bZ!=0{bW=bZ
aB=aB-bY
aC=aC-bY
goto ab
}
aD=aA-bV
goto Z
A:cd=4
ce=l0+44
cf=b<<(uint(cd)%32)+16
A=d+cf
B=d+80+cf
aG=S
cg=b-cd
ac:dJ= *_i32(a,uint32(A+12))
if 0<dJ{goto ad
}
aH=aG
ae:dL= *_i32(a,uint32(B+12))
if 0<dL{goto af
}
aI=aH
ag:cl=16
cm=cg+1
if cm!=0{A=A+cl
B=B+cl
aG=aI
cg=cm
goto ac
}
cn=aI
goto B
ad:ch=ce+aG<<4
ed= *_i64(a,uint32(A)+8)
*_i64(a,uint32(ch)+8)=ed
ee= *_i64(a,uint32(A))
*_i64(a,uint32(ch))=ee
dK= *_i32(a,uint32(s))
ci=dK+1
*_i32(a,uint32(s))=ci
aH=ci
goto ae
af:cj=ce+aH<<4
ef= *_i64(a,uint32(B)+8)
*_i64(a,uint32(cj)+8)=ef
eg= *_i64(a,uint32(B))
*_i64(a,uint32(cj))=eg
dM= *_i32(a,uint32(s))
ck=dM+1
*_i32(a,uint32(s))=ck
aI=ck
goto ag
c:m.G0=J+16
return bn
ah: *_i32(a,uint32(l0)+156)=0
bn=1
goto c
e:goto ah
D:if c<cp{goto ai
}
aj:cr=U+1
*_i32(a,uint32(l0)+160)=cr
if U==0{goto e
}
aK=0
*_i32(a,uint32(J)+12)=aK
Fn34868(m,l0+44,cr,16,21519,aK,aK,J+12)
a=m.M
dO=m.ExcPending
if dO!=0{goto ak
}
goto e
ai: *_i32(a,uint32(D))=T
goto aj
ak:return 0
F:cy=l0+44
aT= *_i32(a,uint32(l0)+48)
aU= *_i32(a,uint32(l0)+44)
if uint32(F)<2{j=aU
u=aT
goto l
}
if F!=2{goto al
}
a0=aU
a1=aT
cG=1
am:cH=cy+cG<<4
cI= *_i32(a,uint32(cH)+4)
if uint32(a1)<uint32(cI){goto an
}
cJ=a1
ao:cK= *_i32(a,uint32(cH))
if uint32(cK)<uint32(a0){goto ap
}
cL=a0
aq:j=cL
u=cJ
l:G=base.I32_div_s(l3-i,aS-1)
a2=i-G
if l3<=a2+aS*G{goto ar
}
cM=0
as:if cM==0{goto at
}
a3=G
Y=a2
au: *_i32(a,uint32(cy))=j
if Y==0{goto av
}
H=c<<3
v=32-H
a7=int32(uint32(j)>>(uint(v)%32))&255+Y-1
cS=c<<2
cT=aO+cS
cU= *_i32(a,uint32(cT))
if uint32(a7)<=uint32(cU){goto aw
}
Z=v
cV=j
a8=c
cW=cU
aa=l0+cS+20
cX=a7
a9=H
ax:cY=4
ba= *_i32(a,uint32(aa-16))
cZ= *_i32(a,uint32(aa))
c0=a9-8
c1=a8-1
if a8<cY{goto ay
}
c2=0
az:c3=cX-ba
c4=cW-ba+1
c5=base.I32_div_s(c3,c4)
bb=int32(int64(int32(int64(int32(-256)<<(uint(Z)%32))|int64(c2))&cV)|int64((c3-c5*c4+ba)<<(uint(Z)%32)))
bc=Z+8
bd=int32(uint32(bb)>>(uint(bc)%32))&255+c5
if uint32(cZ)<uint32(bd){Z=bc
cV=bb
a8=c1
cW=cZ
aa=aa-cY
cX=bd
a9=c0
goto ax
}
be=bc
c6=bb
c7=c1
c8=bd
c9=c0
aA: *_i32(a,uint32(l0)+56)=Y
if c7<4{goto aB
}
da=0
aC:ab=int32(int64(int32(int64(int32(-256)<<(uint(be)%32))|int64(da))&c6)|int64(c8<<(uint(be)%32)))
*_i32(a,uint32(l0)+48)=ab
db=int32(uint32(ab)>>(uint(v)%32))&255
dY= *_i32(a,uint32(cT))
if uint32(db)<uint32(dY){goto aD
}
bf=c
bg=H
ac=v
ad=c<<2+l0+20
dc=ab
aE:dd=4
dZ= *_i32(a,uint32(ad))
de=bg-8
df=bf-1
if bf<dd{goto aF
}
dg=0
aG:d0= *_i32(a,uint32(ad-16))
bh=int32(int64(int32(int64(int32(-256)<<(uint(ac)%32))|int64(dg))&dc)|int64(d0<<(uint(ac)%32)))
bi=ac+8
dh=int32(uint32(bh)>>(uint(bi)%32))&255
if uint32(dZ)<=uint32(dh){bf=df
bg=de
ac=bi
ad=ad-dd
dc=bh
goto aE
}
di=df
dj=de
bj=bi
dk=dh
dl=bh
aH: *_i32(a,uint32(l0)+72)=a3
*_i32(a,uint32(l0)+68)=c
*_i32(a,uint32(l0)+64)=u
if di<4{goto aI
}
dm=0
aJ:dn=1
do=int32(int64(int32(int64(int32(-256)<<(uint(bj)%32))|int64(dm))&dl)|int64((dk+dn)<<(uint(bj)%32)))
*_i32(a,uint32(l0)+60)=do
d1= *_i32(a,uint32(aR))
bk=32-aP<<3
dp=int32(-256)<<(uint(bk)%32)
*_i32(a,uint32(l0)+60)=int32(int64(d1<<(uint(bk)%32))|int64(do&dp))
d2= *_i32(a,uint32(aQ))
*_i32(a,uint32(l0)+64)=int32(int64(dp&u)|int64(d2<<(uint(bk)%32)))
d3= *_i32(a,uint32(aR))
d4= *_i32(a,uint32(aQ))
*_i32(a,uint32(l0)+68)=aP
*_i32(a,uint32(l0)+72)=a3*(d4-d3+dn)
dq=2
aK: *_i32(a,uint32(l0)+160)=dq
dr=1
goto G
al:cz=1
cA=F-cz
t=l0+80
aV=aU
aW=0
aX=aT
aL:cB= *_i32(a,uint32(t))
cC= *_i32(a,uint32(t-16))
if uint32(aX)<uint32(cC){goto aM
}
aY=aX
aN:if uint32(aY)<uint32(cB){goto aO
}
W=aY
aP:cD= *_i32(a,uint32(t-4))
cE= *_i32(a,uint32(t-20))
if uint32(cE)<uint32(aV){goto aQ
}
aZ=aV
aR:if uint32(cD)<uint32(aZ){goto aS
}
X=aZ
aT:cF=aW+2
if cA&-2!=cF{t=t+32
aV=X
aW=cF
aX=W
goto aL
}
if cA&cz==0{j=X
u=W
goto l
}
a0=X
a1=W
cG=aW+3
goto am
aM:aY=cC
goto aN
aO:W=cB
goto aP
aQ:aZ=cE
goto aR
aS:X=cD
goto aT
an:cJ=cI
goto ao
ap:cL=cK
goto aq
ar:cM=G
goto as
at:cN=1
a3=G+cN
Y=a2-cN
goto au
av: *_i32(a,uint32(l0)+56)=i
*_i32(a,uint32(l0)+48)=u
dT= *_i32(a,uint32(l0)+52)
a4=1
a5=dT+a4
a6=32-a5<<3
cO=int32(-256)<<(uint(a6)%32)
cP=a5<<2
cQ=cx+cP
dU= *_i32(a,uint32(cQ))
*_i32(a,uint32(l0)+44)=int32(int64(cO&j)|int64(dU<<(uint(a6)%32)))
cR=cP+aO
dV= *_i32(a,uint32(cR))
*_i32(a,uint32(l0)+48)=int32(int64(cO&u)|int64(dV<<(uint(a6)%32)))
dW= *_i32(a,uint32(cQ))
dX= *_i32(a,uint32(cR))
*_i32(a,uint32(l0)+52)=a5
*_i32(a,uint32(l0)+56)=i*(dX-dW+a4)
dq=a4
goto aK
aw:be=v
c6=j
c7=c
c8=a7
c9=H
goto aA
ay:c2=int32(base.Ui32(int32(-1))>>(uint(a9)%32))
goto az
aB:da=int32(base.Ui32(int32(-1))>>(uint(c9)%32))
goto aC
aD:di=c
dj=H
bj=v
dk=db
dl=ab
goto aH
aF:dg=int32(base.Ui32(int32(-1))>>(uint(bg)%32))
goto aG
aI:dm=int32(base.Ui32(int32(-1))>>(uint(dj)%32))
goto aJ
}
func Fn33886(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,dg,c,dh,ae,di,dj,dk,aX,dl,dm,aY,af,dn,aZ,do int32
var dp,a0,dq,a1,a2,dr,ds,dt,du,dv,dw,dx,ag,dy,dz,dA int32
var a3,dB,dC,a4,a5,dD,a6,dE,a7,a8,dF,dG,ah,dH,dI,dJ int32
var a9,dK,dL,ba,dM,dN,dO,dP,dQ,dR,h,bb,bc,bd,dS,f int32
var dT,dU,dV,dW,dX,dY,dZ,b,d0,ai,d1,d2,be,bf,w,aj int32
var d3,d4,d5,d6,d7,O,d8,bg,d9,bh,ak,bi,bj,bk,bl,ea int32
var eb,bm,ec,ed,ee,al,ef,eg,eh,ei,x,am,bn,bo,an,ej int32
var ek,el,em,bp,en,bq,eo,br,bs,bt,ep,eq,er,bu,bv,es int32
var bw,e,p,P,bx,by,bz,ao,bA,et,eu,bB,ev,bC,ew,bD int32
var bE,ap,aq,Q,ar,as,R,i,S,ex,T,bF,bG,ey,U,at int32
var ez,bH,eA,eB,bI,bJ,eC,bK,au,eD,y,bL,bM,bN,bO,bP int32
var bQ,av,aw,bR,bS,bT,z,A,B,eE,bU,ax,bV,ay,az,bW int32
var bX,aA,eF,eG,eH,bY,bZ,eI,eJ,b0,aB,g,aC,eK,b1,b2 int32
var b3,C,aD,eL,eM,eN,eO,eP,V,eQ,b4,eR,b5,aE,b6,b7 int32
var b8,b9,eS,eT,ca,eU,eV,eW,aF,eX,eY,cb,cc,eZ,e0,W int32
var q,cd,ce,aG,e1,e2,e3,e4,cf,e5,cg,e6,e7,ch,D,d int32
var ci,cj,aH,r,E,e8,e9,fa,fb,ck,cl,cm,F,cn,co,G int32
var fc,fd,fe,ff,cp,fg,fh,cq,cr,H,cs,X,ct,fi,fj,fk int32
var fl,j,fm,cu,cv,cw,I,aI,fn,fo,fp,fq,fr,Y,fs,cx int32
var ft,cy,aJ,cz,cA,cB,cC,fu,fv,cD,fw,fx,fy,aK,fz,fA int32
var s,cE,cF,fB,cG,k,Z,fC,cH,cI,cJ,J,aL,fD,fE,fF int32
var fG,fH,aa,fI,cK,fJ,cL,aM,cM,cN,cO,cP,fK,fL,cQ,fM int32
var fN,fO,aN,fP,fQ,aO,fR,cR,cS,cT,K,aP,fS,fT,fU,fV int32
var fW,ab,fX,cU,fY,cV,aQ,cW,cX,cY,cZ,fZ,f0,c0,f1,f2 int32
var f3,aR,f4,f5,ac,c1,c2,aS,t,f6,f7,aT,aU,l,n,o int32
var c3,f8,c4,c5,c6,L,c7,c8,u,c9,f9,ad,da,db,ga,aV int32
var gb,gc,gd,dc,ge,gf,dd int32
var gg,gh,gi,aW,gj,de,N,df,gk,gl,gm,gn int64
v=0
dg=m.G0
c=dg-16
m.G0=c
dh= *_i32(a,uint32(l1))
if v<dh{goto N
}
af= *_i32(a,uint32(l0))
dn=int32(*_u8(a,uint32(af)+8))
if dn!=0{goto O
}
dP= *_i32(a,uint32(l0)+3120)
dQ=Fn33060(m,dP)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
h=dQ
A:bb= -1
*_i32(a,uint32(c)+8)=bb
*_i32(a,uint32(c)+4)=bb
bc=c+8
bd=c+4
dS=m.G0
f=dS-1568
m.G0=f
dT= *_i32(a,uint32(l1))
if 0<dT{ad=v
goto i
}
if h<0{goto j
}
dU= *_i32(a,uint32(l0)+16)
if dU==0{goto j
}
dV= *_i32(a,uint32(l0))
dW= *_i32(a,uint32(dV)+4)
if dW<h{goto j
}
dX= *_i32(a,uint32(l0)+20)
if dX!=0{goto P
}
j: *_i32(a,uint32(l1))=1
ad=v
i:m.G0=f+1568
if ad!=0{goto Q
}
aV= *_i32(a,uint32(l0))
*_i64(a,uint32(aV)+20)=4294967295
*_i32(a,uint32(c)+12)=0
gb= *_i32(a,uint32(l0)+3120)
gc=int32(*_u8(a,uint32(aV)+28))
if gc!=0{goto R
}
dc=0
S:Fn33879(m,gb,dc,c+12)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
gf= *_i32(a,uint32(l1))
if 0<gf{goto b
}
dd= *_i32(a,uint32(c)+12)
if dd<=0{goto b
}
*_i32(a,uint32(l1))=dd
b:m.G0=c+16
return
N:ae= *_i32(a,uint32(l0))
*_i64(a,uint32(ae)+20)=4294967295
*_i32(a,uint32(c)+12)=0
di= *_i32(a,uint32(l0)+3120)
dj=int32(*_u8(a,uint32(ae)+28))
if dj!=0{goto T
}
aX=0
U:Fn33879(m,di,aX,c+12)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(l1))
if 0<dm{goto b
}
aY= *_i32(a,uint32(c)+12)
if aY<=0{goto b
}
*_i32(a,uint32(l1))=aY
goto b
T:dk= *_i32(a,uint32(ae)+4)
aX=dk
goto U
a:return
O:aZ= *_i32(a,uint32(af)+20)
if aZ!= -1{goto V
}
Fn33887(m,l0,l1)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
a0=0
dq= *_i32(a,uint32(l1))
if dq<=a0{goto W
}
X:ag= *_i32(a,uint32(l0))
*_i64(a,uint32(ag)+20)=4294967295
*_i32(a,uint32(c)+12)=0
dy= *_i32(a,uint32(l0)+3120)
dz=int32(*_u8(a,uint32(ag)+28))
if dz!=0{goto Y
}
a3=0
Z:Fn33879(m,dy,a3,c+12)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC= *_i32(a,uint32(l1))
if 0<dC{goto b
}
a4= *_i32(a,uint32(c)+12)
if a4<=0{goto b
}
*_i32(a,uint32(l1))=a4
goto b
V:do= *_i32(a,uint32(af)+24)
h=aZ+do-1
goto A
k:dG= *_i32(a,uint32(l1))
if 0<dG{goto aa
}
dM= *_i32(a,uint32(l0)+3120)
dN=Fn33060(m,dM)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
h=dN
goto A
ab:a5=a0
ac:dD= *_i32(a,uint32(l0)+3124)
a6=0
gg=Fn33876(m,dD,a6,a6,l1)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if gg==9223372036854775807{goto k
}
a7=1
a8=a5+a7
dF= *_i32(a,uint32(l0)+1048)
if a8<dF-a7{a5=a8
goto ac
}
goto k
W:a1= *_i32(a,uint32(l0)+3124)
if a1==0{goto ad
}
dv= *_i32(a,uint32(l0)+3120)
Fn33871(m,a1,dv)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
ae:dx= *_i32(a,uint32(l0)+1048)
if dx<2{goto k
}
goto ab
af: *_i32(a,uint32(l1))=7
*_i32(a,uint32(l0)+3124)=0
goto X
ad:a2=Fn34278(m,288)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if a2==0{goto af
}
ds= *_i32(a,uint32(l0)+3120)
dt=Fn33870(m,a2,ds)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(l0)+3124)=dt
goto ae
Y:dA= *_i32(a,uint32(ag)+4)
a3=dA
goto Z
aa:ah= *_i32(a,uint32(l0))
*_i64(a,uint32(ah)+20)=4294967295
*_i32(a,uint32(c)+12)=0
dH= *_i32(a,uint32(l0)+3120)
dI=int32(*_u8(a,uint32(ah)+28))
if dI!=0{goto ag
}
a9=0
ah:Fn33879(m,dH,a9,c+12)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL= *_i32(a,uint32(l1))
if 0<dL{goto b
}
ba= *_i32(a,uint32(c)+12)
if ba<=0{goto b
}
*_i32(a,uint32(l1))=ba
goto b
ag:dJ= *_i32(a,uint32(ah)+4)
a9=dJ
goto ah
P:dY= *_i32(a,uint32(l0)+1052)
if dY==0{goto ai
}
aj:b=Fn33888(m,f,l0,l1)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
ai= *_i32(a,uint32(l0))
d1= *_i32(a,uint32(ai)+4)
if h<d1{goto ak
}
eq= *_i32(a,uint32(l0)+3120)
Fn33879(m,eq,h,l1)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
bu=0
al:bv=0
es= *_i32(a,uint32(l1))
if bv<es{u=bv
goto g
}
bw= -1
e=bu
p=bw
P=bw
am:bx= *_i32(a,uint32(b)+1540)
by=base.I32_rem_s(e,bx)
bz= *_i32(a,uint32(b)+1548)
ao= *_i32(a,uint32(b)+1544)
if base.B2i32(e<bz)&base.B2i32(ao<=e)==0{goto an
}
ap= *_i32(a,uint32(b)+1536)
if ap==0{goto B
}
aq=ap
Q=ap+by<<4
ao:ar=0
as= *_i32(a,uint32(l0)+1048)
if ar<as{goto ap
}
bU=ar
ax=aq
bV=as
aq:ay=bV+e+bU
az=ay-1
bW= *_i32(a,uint32(b)+1540)
bX=base.I32_rem_s(az,bW)
aA= *_i32(a,uint32(b)+1544)
if az<aA{goto C
}
eF= *_i32(a,uint32(b)+1548)
if eF<=az{goto C
}
aB=ax+bX<<4
ar:g= *_i32(a,uint32(aB)+8)
aC=1
eK= *_i32(a,uint32(l1))
if 0<eK{l=aC
n=p
o=g
goto c
}
b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1)+16)
if b2!=0{aF=b2
goto l
}
b3= *_i32(a,uint32(b1)+12)
if b3!=0{aF=b3
goto l
}
C= *_i32(a,uint32(l0)+3112)
aD=0
eL= *_i32(a,uint32(l1))
if eL<=aD{goto as
}
b7=0
at:b8=b7
au:b9= *_i32(a,uint32(l0))
eS= *_i32(a,uint32(b9))
eT= *_i32(a,uint32(b9)+4)
ca=Fn34893(m,b8,eS,eT,l1)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV= *_i32(a,uint32(l0))
*_i32(a,uint32(eV)+12)=ca
eW= *_i32(a,uint32(l1))
if eW<=0{aF=ca
goto l
}
l=aC
n=p
o=g
c:c3=0
f8= *_i32(a,uint32(l1))
if f8<=c3{goto av
}
c4=c3
aw:c5=n
c6=o
L=c4
ax:if bc!=0{goto ay
}
az:if bd==0{u=L
goto g
}
if L!=0{goto aA
}
c8= -1
aB: *_i32(a,uint32(bd))=c8
u=L
g:c9= *_i32(a,uint32(b)+1536)
if c9==b{ad=u
goto i
}
Fn34280(m,c9)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ad=u
goto i
ai:Fn33887(m,l0,l1)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto aj
ak:d2= *_i32(a,uint32(l1))
if 0<d2{u=v
goto g
}
be= *_i32(a,uint32(ai)+16)
if be!=0{al=be
goto D
}
bf= *_i32(a,uint32(ai)+12)
if bf!=0{al=bf
goto D
}
w= *_i32(a,uint32(l0)+3112)
aj=0
d3= *_i32(a,uint32(l1))
if d3<=aj{goto aC
}
bj=0
aD:bk=bj
aE:bl= *_i32(a,uint32(l0))
ea= *_i32(a,uint32(bl))
eb= *_i32(a,uint32(bl)+4)
bm=Fn34893(m,bk,ea,eb,l1)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *_i32(a,uint32(l0))
*_i32(a,uint32(ed)+12)=bm
ee= *_i32(a,uint32(l1))
if 0<ee{u=v
goto g
}
al=bm
D:ef=Fn34900(m,al,h)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh= *_i32(a,uint32(l0)+3120)
Fn33879(m,eh,ef,l1)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
x=1
aF:am=x-1
bn= *_i32(a,uint32(b)+1540)
bo=base.I32_rem_s(am,bn)
an= *_i32(a,uint32(b)+1544)
if am<an{goto E
}
ej= *_i32(a,uint32(b)+1548)
if ej<=am{goto E
}
ek= *_i32(a,uint32(b)+1536)
bs=ek
aG:bt=x+1
ep= *_i32(a,uint32(bs+bo<<4)+8)
if h<=ep{x=bt
goto aF
}
bu=bt-2
goto al
aC:d4= *_i32(a,uint32(w))
if d4!=25880872{goto aH
}
d5= *_i32(a,uint32(l1))
if 0<d5{ak=aj
goto m
}
switch int32(1){case 0:goto aI
case 1:goto aJ
default:}
*_i32(a,uint32(l1))=1
bi=0
aK:bj=bi
goto aD
aH: *_i32(a,uint32(l1))=16
bk=0
goto aE
m:bi=ak
goto aK
n:d8=int32(*_u8(a,uint32(O)+4))
if d8==0{ak=aj
goto m
}
bg=Fn34391(m,O)
a=m.M
d9=int32(*_u8(a,uint32(bg)))
if d9!=0{goto aL
}
bh=8476035
aM:ak=bh
goto m
aN:d7= *_i32(a,uint32(w)+12)
O=d7+88
goto n
aJ:O=w+20
goto n
aI:d6=int32(*_u8(a,uint32(w)+60))
if d6==0{goto aN
}
O=w+20
goto n
aL:bh=bg
goto aM
E: *_i32(a,uint32(b)+1548)=x
if bn<=x-an{goto aO
}
aP: *_i32(a,uint32(f)+1564)=0
el= *_i32(a,uint32(b)+1556)
em= *_i32(a,uint32(el)+3124)
bp=bo<<4
en= *_i32(a,uint32(b)+1536)
bq=bp+en
gh=Fn33877(m,em,bq+8,bq+12,f+1564)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
br= *_i32(a,uint32(b)+1536)
*_i64(a,uint32(br+bp))=gh
bs=br
goto aG
aO: *_i32(a,uint32(b)+1544)=an+1
goto aP
aQ: *_i32(a,uint32(l1))=5
c5=p
c6=P
L=0
goto ax
B:goto aQ
an:if bz!=e{goto B
}
bA=e+1
*_i32(a,uint32(b)+1548)=bA
if bx<=bA-ao{goto aR
}
aS: *_i32(a,uint32(f)+1564)=0
et= *_i32(a,uint32(b)+1556)
eu= *_i32(a,uint32(et)+3124)
bB=by<<4
ev= *_i32(a,uint32(b)+1536)
bC=bB+ev
gi=Fn33877(m,eu,bC+8,bC+12,f+1564)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
bD= *_i32(a,uint32(b)+1536)
bE=bD+bB
*_i64(a,uint32(bE))=gi
aq=bD
Q=bE
goto ao
aR: *_i32(a,uint32(b)+1544)=ao+1
goto aS
o:e=e+1
p=aT
P=aU
goto am
ap:R=as
i=ar
S=aq
aT:ex= *_i32(a,uint32(l0)+1048)
T=ex+(i+e-R)
bF= *_i32(a,uint32(b)+1540)
bG=base.I32_rem_s(T,bF)
ey= *_i32(a,uint32(l0)+1052)
U=R-1
aW= *_i64(a,uint32(ey+U<<3))
at= *_i32(a,uint32(b)+1544)
if T<at{goto F
}
ez= *_i32(a,uint32(b)+1548)
if ez<=T{goto F
}
gj= *_i64(a,uint32(S+bG<<4))
N=gj
au=S
aU:if N==aW{z=i
goto e
}
eD= *_i32(a,uint32(l0))
y=int32(*_u16(a,uint32(eD)+10))
if y==0{goto f
}
df=32
bL=base.I32_wrap_i64(int64(uint64(N)>>(uint(df)%64)))
bM= -65536
bN=bL&bM
bO=base.I32_wrap_i64(int64(uint64(aW)>>(uint(df)%64)))
bP=bO&bM
if bN!=bP{goto aV
}
bQ=65535
av=bL&bQ
aw=bO&bQ
if av!=aw{goto aW
}
bR= -65536
bS=base.I32_wrap_i64(N)&bR
bT=base.I32_wrap_i64(aW)&bR
if bS==bT{z=i
goto e
}
if bT==327680{z=i
goto e
}
if base.B2i32(y==4)&base.B2i32(bS==327680)==0{goto f
}
A=U
B=i
p:if 0<A{R=A
i=B
S=au
goto aT
}
eE= *_i32(a,uint32(l0)+1048)
bU=B
ax=au
bV=eE
goto aq
F:bH=T+1
*_i32(a,uint32(b)+1548)=bH
if bF<=bH-at{goto aX
}
aY: *_i32(a,uint32(f)+1564)=0
eA= *_i32(a,uint32(b)+1556)
eB= *_i32(a,uint32(eA)+3124)
bI=bG<<4
bJ=S+bI
de=Fn33877(m,eB,bJ+8,bJ+12,f+1564)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
bK= *_i32(a,uint32(b)+1536)
*_i64(a,uint32(bK+bI))=de
N=de
au=bK
goto aU
aX: *_i32(a,uint32(b)+1544)=at+1
goto aY
e:A=U
B=z
goto p
G:z=i-1
goto e
f:if N!=9223372036854775807{aT=p
aU=P
goto o
}
l=0
n=p
o=P
goto c
H:A=R
B=i+1
goto p
aV:if bN==0{goto H
}
if bP!=0{goto f
}
if y!=4{goto f
}
goto G
aW:if av==0{goto H
}
if base.B2i32(aw==0)&base.B2i32(y==4)!=0{goto G
}
if aw==5{z=i
goto e
}
if base.B2i32(y==4)&base.B2i32(av==5)!=0{A=U
B=i
goto p
}
goto f
C: *_i32(a,uint32(b)+1548)=ay
if bW<=ay-aA{goto aZ
}
a0: *_i32(a,uint32(f)+1564)=0
eG= *_i32(a,uint32(b)+1556)
eH= *_i32(a,uint32(eG)+3124)
bY=bX<<4
bZ=ax+bY
gk=Fn33877(m,eH,bZ+8,bZ+12,f+1564)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ= *_i32(a,uint32(b)+1536)
b0=eJ+bY
*_i64(a,uint32(b0))=gk
aB=b0
goto ar
aZ: *_i32(a,uint32(b)+1544)=aA+1
goto a0
l:eX=Fn34901(m,aF,g)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
cb=0
cc=base.B2i32(eX&255!=cb)
eZ= *_i32(a,uint32(l1))
if cb<eZ{goto a1
}
e0= *_i32(a,uint32(aB)+12)
if g!=e0{goto a2
}
W=0
a3:q= *_i32(a,uint32(Q)+8)
if e!=0{goto a4
}
cR= *_i32(a,uint32(l0))
cS= *_i32(a,uint32(cR)+16)
if cS!=0{aR=cS
goto I
}
cT= *_i32(a,uint32(cR)+12)
if cT!=0{aR=cT
goto I
}
K= *_i32(a,uint32(l0)+3112)
aP=0
fS= *_i32(a,uint32(l1))
if fS<=aP{goto a5
}
cX=0
a6:cY=cX
a7:cZ= *_i32(a,uint32(l0))
fZ= *_i32(a,uint32(cZ))
f0= *_i32(a,uint32(cZ)+4)
c0=Fn34893(m,cY,fZ,f0,l1)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
f2= *_i32(a,uint32(l0))
*_i32(a,uint32(f2)+12)=c0
f3= *_i32(a,uint32(l1))
if 0<f3{ac=q
goto a8
}
aR=c0
I:f4=Fn34900(m,aR,q)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
ac=f4
a8:if h<ac{goto a9
}
c1=ac
ba:if 0<ac{goto bb
}
c2=h
bc:aS=W
t=c2
J:f6=Fn33891(m,l0,g,t)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
if f6==0{aT=t
aU=g
goto o
}
if aS!=0{l=aC
n=t
o=g
goto c
}
aT=t
aU=g
goto o
as:eM= *_i32(a,uint32(C))
if eM!=25880872{goto bd
}
eN= *_i32(a,uint32(l1))
if 0<eN{aE=aD
goto q
}
switch int32(1){case 0:goto be
case 1:goto bf
default:}
*_i32(a,uint32(l1))=1
b6=0
bg:b7=b6
goto at
bd: *_i32(a,uint32(l1))=16
b8=0
goto au
q:b6=aE
goto bg
r:eQ=int32(*_u8(a,uint32(V)+4))
if eQ==0{aE=aD
goto q
}
b4=Fn34391(m,V)
a=m.M
eR=int32(*_u8(a,uint32(b4)))
if eR!=0{goto bh
}
b5=8476035
bi:aE=b5
goto q
bj:eP= *_i32(a,uint32(C)+12)
V=eP+88
goto r
bf:V=C+20
goto r
be:eO=int32(*_u8(a,uint32(C)+60))
if eO==0{goto bj
}
V=C+20
goto r
bh:b5=b4
goto bi
a1:l=cc
n=p
o=g
goto c
a2:W=cc
goto a3
a4:cd= *_i32(a,uint32(b)+1540)
ce=base.I32_rem_s(e-1,cd)
aG= *_i32(a,uint32(b)+1544)
if e<=aG{goto K
}
e1= *_i32(a,uint32(b)+1548)
if e1<e{goto K
}
e2= *_i32(a,uint32(b)+1536)
D=e2+ce<<4
bk:d= *_i32(a,uint32(D)+8)
ci= *_i32(a,uint32(D)+12)
if d==ci{goto bl
}
aH=W
bm:r=1
E= *_i32(a,uint32(l0))
e8= *_i32(a,uint32(E))
if e8==0{j=r
goto d
}
e9= *_i32(a,uint32(E)+4)
if e9<=d{j=r
goto d
}
fa= *_i32(a,uint32(E)+16)
if fa!=0{j=r
goto d
}
gn= *_i64(a,uint32(D))
if uint64(gn)<281474976710656{j=r
goto d
}
if ci<=d{j=r
goto d
}
fb= *_i32(a,uint32(Q)+12)
if d<fb{j=r
goto d
}
ck= *_i32(a,uint32(l0)+3116)
cl= *_i32(a,uint32(E)+4)
if cl<=d{G= -1
goto h
}
cm= *_i32(a,uint32(E))
F=int32(*_u16(a,uint32(cm+d<<1)))
if F&64512!=55296{G=F
goto h
}
cn=d+1
if cn==cl{G=F
goto h
}
co=int32(*_u16(a,uint32(cm+cn<<1)))
if co&64512!=56320{G=F
goto h
}
G=F<<10+co-56613888
h:fc= *_i32(a,uint32(ck))
fd= *_i32(a,uint32(fc)+60)
fe=m.T0[fd].(func(*base.Module,int32,int32)int32)(m,ck,G)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe!=0{j=0
goto d
}
cp= *_i32(a,uint32(l0)+3116)
fg= *_i32(a,uint32(l0))
if d<=0{goto bn
}
fh= *_i32(a,uint32(fg))
cq=1
cr=fh+d<<(uint(cq)%32)
H=int32(*_u16(a,uint32(cr-2)))
if d==cq{X=H
goto s
}
if H&64512!=56320{X=H
goto s
}
cs=int32(*_u16(a,uint32(cr-4)))
if cs&64512!=55296{X=H
goto s
}
X=H+cs<<10-56613888
s:ct=X
bo:fi= *_i32(a,uint32(cp))
fj= *_i32(a,uint32(fi)+64)
fk=m.T0[fj].(func(*base.Module,int32,int32)int32)(m,cp,ct)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
j=base.B2i32(fk==0)
d:if q<d{goto bp
}
k=d
bq:if j==0{aS=aH
t=k
goto J
}
if k<=d{goto br
}
Z=0
bs:fC= *_i32(a,uint32(l1))
if 0<fC{goto bt
}
cH= *_i32(a,uint32(l0))
cI= *_i32(a,uint32(cH)+16)
if cI!=0{aN=cI
goto t
}
cJ= *_i32(a,uint32(cH)+12)
if cJ!=0{aN=cJ
goto t
}
J= *_i32(a,uint32(l0)+3112)
aL=0
fD= *_i32(a,uint32(l1))
if fD<=aL{goto bu
}
cN=0
bv:cO=cN
bw:cP= *_i32(a,uint32(l0))
fK= *_i32(a,uint32(cP))
fL= *_i32(a,uint32(cP)+4)
cQ=Fn34893(m,cO,fK,fL,l1)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN= *_i32(a,uint32(l0))
*_i32(a,uint32(fN)+12)=cQ
fO= *_i32(a,uint32(l1))
if fO<=0{aN=cQ
goto t
}
l=Z
n=k
o=g
goto c
K: *_i32(a,uint32(b)+1548)=e
if cd<=e-aG{goto bx
}
by: *_i32(a,uint32(f)+1564)=0
e3= *_i32(a,uint32(b)+1556)
e4= *_i32(a,uint32(e3)+3124)
cf=ce<<4
e5= *_i32(a,uint32(b)+1536)
cg=cf+e5
gl=Fn33877(m,e4,cg+8,cg+12,f+1564)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7= *_i32(a,uint32(b)+1536)
ch=e7+cf
*_i64(a,uint32(ch))=gl
D=ch
goto bk
bx: *_i32(a,uint32(b)+1544)=aG+1
goto by
bl:gm= *_i64(a,uint32(D))
if gm==9223372036854775807{goto bz
}
cj=0
bA:aH=cj
goto bm
bz:cj=W
goto bA
bn:ct= -1
goto bo
bp:fm= *_i32(a,uint32(l1))
if 0<fm{s=q
goto L
}
cu= *_i32(a,uint32(l0))
cv= *_i32(a,uint32(cu)+16)
if cv!=0{aK=cv
goto M
}
cw= *_i32(a,uint32(cu)+12)
if cw!=0{aK=cw
goto M
}
I= *_i32(a,uint32(l0)+3112)
aI=0
fn= *_i32(a,uint32(l1))
if fn<=aI{goto bB
}
cA=0
bC:cB=cA
bD:cC= *_i32(a,uint32(l0))
fu= *_i32(a,uint32(cC))
fv= *_i32(a,uint32(cC)+4)
cD=Fn34893(m,cB,fu,fv,l1)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
fx= *_i32(a,uint32(l0))
*_i32(a,uint32(fx)+12)=cD
fy= *_i32(a,uint32(l1))
if 0<fy{s=q
goto L
}
aK=cD
M:fz=Fn34900(m,aK,q)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
s=fz
L:if s<d{goto bE
}
cE=d
bF:if j!=0{goto bG
}
cF=cE
bH:fB= *_i32(a,uint32(Q)+12)
if fB<=s{goto bI
}
cG=d
bJ:k=cG
goto bq
bB:fo= *_i32(a,uint32(I))
if fo!=25880872{goto bK
}
fp= *_i32(a,uint32(l1))
if 0<fp{aJ=aI
goto u
}
switch int32(1){case 0:goto bL
case 1:goto bM
default:}
*_i32(a,uint32(l1))=1
cz=0
bN:cA=cz
goto bC
bK: *_i32(a,uint32(l1))=16
cB=0
goto bD
u:cz=aJ
goto bN
v:fs=int32(*_u8(a,uint32(Y)+4))
if fs==0{aJ=aI
goto u
}
cx=Fn34391(m,Y)
a=m.M
ft=int32(*_u8(a,uint32(cx)))
if ft!=0{goto bO
}
cy=8476035
bP:aJ=cy
goto u
bQ:fr= *_i32(a,uint32(I)+12)
Y=fr+88
goto v
bM:Y=I+20
goto v
bL:fq=int32(*_u8(a,uint32(I)+60))
if fq==0{goto bQ
}
Y=I+20
goto v
bO:cy=cx
goto bP
bE:cE=s
goto bF
bG:cF=s
goto bH
bI:cG=cF
goto bJ
br:Z=aH
goto bs
bt:l=Z
n=k
o=g
goto c
t:fP=Fn34901(m,aN,k)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if fP&255!=0{goto bR
}
aO=0
bS:fR= *_i32(a,uint32(l1))
if fR<=0{aS=aO
t=k
goto J
}
l=aO
n=k
o=g
goto c
bu:fE= *_i32(a,uint32(J))
if fE!=25880872{goto bT
}
fF= *_i32(a,uint32(l1))
if 0<fF{aM=aL
goto w
}
switch int32(1){case 0:goto bU
case 1:goto bV
default:}
*_i32(a,uint32(l1))=1
cM=0
bW:cN=cM
goto bv
bT: *_i32(a,uint32(l1))=16
cO=0
goto bw
w:cM=aM
goto bW
x:fI=int32(*_u8(a,uint32(aa)+4))
if fI==0{aM=aL
goto w
}
cK=Fn34391(m,aa)
a=m.M
fJ=int32(*_u8(a,uint32(cK)))
if fJ!=0{goto bX
}
cL=8476035
bY:aM=cL
goto w
bZ:fH= *_i32(a,uint32(J)+12)
aa=fH+88
goto x
bV:aa=J+20
goto x
bU:fG=int32(*_u8(a,uint32(J)+60))
if fG==0{goto bZ
}
aa=J+20
goto x
bX:cL=cK
goto bY
bR:aO=Z
goto bS
a5:fT= *_i32(a,uint32(K))
if fT!=25880872{goto b0
}
fU= *_i32(a,uint32(l1))
if 0<fU{aQ=aP
goto y
}
switch int32(1){case 0:goto b1
case 1:goto b2
default:}
*_i32(a,uint32(l1))=1
cW=0
b3:cX=cW
goto a6
b0: *_i32(a,uint32(l1))=16
cY=0
goto a7
y:cW=aQ
goto b3
z:fX=int32(*_u8(a,uint32(ab)+4))
if fX==0{aQ=aP
goto y
}
cU=Fn34391(m,ab)
a=m.M
fY=int32(*_u8(a,uint32(cU)))
if fY!=0{goto b4
}
cV=8476035
b5:aQ=cV
goto y
b6:fW= *_i32(a,uint32(K)+12)
ab=fW+88
goto z
b2:ab=K+20
goto z
b1:fV=int32(*_u8(a,uint32(K)+60))
if fV==0{goto b6
}
ab=K+20
goto z
b4:cV=cU
goto b5
a9:c1=h
goto ba
bb:c2=c1
goto bc
av:c4=l
goto aw
ay:if L!=0{goto b7
}
c7= -1
b8: *_i32(a,uint32(bc))=c7
goto az
b7:c7=c6
goto b8
aA:c8=c5
goto aB
Q:da= *_i32(a,uint32(l0))
db= *_i32(a,uint32(c)+8)
*_i32(a,uint32(da)+20)=db
ga= *_i32(a,uint32(c)+4)
*_i32(a,uint32(da)+24)=ga-db
goto b
R:gd= *_i32(a,uint32(aV)+4)
dc=gd
goto S
}
func Fn37052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ap,aK,aV,aW,X,Y,Z,aa,ab,ac,ad,c,bC,bD,b,aX int32
var bE,R,d,e,f,aq,aL,aY,bF,C,D,g,h,i,aM,ae int32
var q,bG,aZ,bH,a0,E,r,bI,a1,bJ,a2,F,s,bK,a3,bL int32
var a4,G,t,bM,a5,bN,a6,u,H,bO,a7,bP,a8,v,I,bQ int32
var a9,bR,ba,w,J,bS,bb,bT,bc,x,K,bU,bd,bV,be,y int32
var L,bW,aN,bX,bf,z,N,bY,aO,bZ,bg,A,O,b0,aP,b1 int32
var bh,B,P,b2,aQ,b3,bi,Q,S,b4,aR,b5,bj,U,W,b6 int32
var aS,b7,bk,af,ag,b8,aT,b9,bl,bm,ca,bn,ar,j,k,l int32
var as,n,o,p,T,at,V,au,ah,av,aw,ai,ax,ay,aj,az int32
var aA,ak,aB,aC,al,aD,aE,am,an,aF,aU,ao,cb,aG,cc,aH int32
var cd,aI,ce,aJ,cf,cg,bo,bp,ch,ci,bq,br,cj,ck,bs,bt int32
var cl,cm,bu,bv,cn,co,bw,bx,cp,cq,by,bz,cr,cs,bA,bB int32
var ct,cu int32
var cv,cw,cx,cy int64
ap=0
for{aK= *_i32(a,uint32(l1+ap))
aV=8
*_i32(a,uint32(l2+ap))=int32(uint32((aK^base.I32_rotr(aK,int32(16)))&-16711936)>>(uint(aV)%32))^base.I32_rotr(aK,aV)
aW=ap+4
if aW!=64{ap=aW
continue
}
break
break
}
cv= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l3)+24)=cv
cw= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l3)+16)=cw
cx= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l3)+8)=cx
cy= *_i64(a,uint32(l0))
*_i64(a,uint32(l3))=cy
X=l3+20
Y=l3+24
Z=l3+16
aa=l3+28
ab=l3+12
ac=l3+4
ad=l3+8
c= -192
for{bC= *_i32(a,uint32(aa))
bD= *_i32(a,uint32(c)+uint32(_consts[247]))
b=l2+c
aX=b+192
bE= *_i32(a,uint32(aX))
R= *_i32(a,uint32(Z))
d=26
e=21
f=7
aq= *_i32(a,uint32(X))
aL= *_i32(a,uint32(Y))
aY=bC+(bD+(bE+(base.I32_rotl(R,d)^base.I32_rotl(R,e)^base.I32_rotl(R,f)))+(R&(aq^aL)^aL))
bF= *_i32(a,uint32(ab))
C=aY+bF
*_i32(a,uint32(ab))=C
D= *_i32(a,uint32(l3))
g=30
h=19
i=10
aM= *_i32(a,uint32(ad))
ae= *_i32(a,uint32(ac))
q=base.I32_rotl(D,g)^base.I32_rotl(D,h)^base.I32_rotl(D,i)+aY+((aM|ae)&D|aM&ae)
*_i32(a,uint32(aa))=q
bG= *_i32(a,uint32(c)+uint32(_consts[248]))
aZ=b+196
bH= *_i32(a,uint32(aZ))
a0=bG+(bH+(aL+(aq^C&(aq^R))+(base.I32_rotl(C,d)^base.I32_rotl(C,e)^base.I32_rotl(C,f))))
E=aM+a0
*_i32(a,uint32(ad))=E
r=q&(D|ae)|D&ae+a0+(base.I32_rotl(q,g)^base.I32_rotl(q,h)^base.I32_rotl(q,i))
*_i32(a,uint32(Y))=r
bI= *_i32(a,uint32(c)+uint32(_consts[249]))
a1=b+200
bJ= *_i32(a,uint32(a1))
a2=bI+(aq+bJ)+(R^E&(R^C))+(base.I32_rotl(E,d)^base.I32_rotl(E,e)^base.I32_rotl(E,f))
F=ae+a2
*_i32(a,uint32(ac))=F
s=r&(q|D)|q&D+(base.I32_rotl(r,g)^base.I32_rotl(r,h)^base.I32_rotl(r,i))+a2
*_i32(a,uint32(X))=s
bK= *_i32(a,uint32(c)+uint32(_consts[250]))
a3=b+204
bL= *_i32(a,uint32(a3))
a4=bK+(R+bL)+(F&(E^C)^C)+(base.I32_rotl(F,d)^base.I32_rotl(F,e)^base.I32_rotl(F,f))
G=D+a4
*_i32(a,uint32(l3))=G
t=s&(q|r)|q&r+(base.I32_rotl(s,g)^base.I32_rotl(s,h)^base.I32_rotl(s,i))+a4
*_i32(a,uint32(Z))=t
bM= *_i32(a,uint32(c)+uint32(_consts[251]))
a5=b+208
bN= *_i32(a,uint32(a5))
a6=bM+(bN+C)+(G&(E^F)^E)+(base.I32_rotl(G,d)^base.I32_rotl(G,e)^base.I32_rotl(G,f))
u=a6+(t&(s|r)|s&r+(base.I32_rotl(t,g)^base.I32_rotl(t,h)^base.I32_rotl(t,i)))
*_i32(a,uint32(ab))=u
H=q+a6
*_i32(a,uint32(aa))=H
bO= *_i32(a,uint32(c)+uint32(_consts[252]))
a7=b+212
bP= *_i32(a,uint32(a7))
a8=bO+(bP+E)+(H&(G^F)^F)+(base.I32_rotl(H,d)^base.I32_rotl(H,e)^base.I32_rotl(H,f))
v=a8+(u&(s|t)|s&t+(base.I32_rotl(u,g)^base.I32_rotl(u,h)^base.I32_rotl(u,i)))
*_i32(a,uint32(ad))=v
I=a8+r
*_i32(a,uint32(Y))=I
bQ= *_i32(a,uint32(c)+uint32(_consts[253]))
a9=b+216
bR= *_i32(a,uint32(a9))
ba=bQ+(bR+F)+(I&(G^H)^G)+(base.I32_rotl(I,d)^base.I32_rotl(I,e)^base.I32_rotl(I,f))
w=ba+(v&(t|u)|t&u+(base.I32_rotl(v,g)^base.I32_rotl(v,h)^base.I32_rotl(v,i)))
*_i32(a,uint32(ac))=w
J=s+ba
*_i32(a,uint32(X))=J
bS= *_i32(a,uint32(c)+uint32(_consts[254]))
bb=b+220
bT= *_i32(a,uint32(bb))
bc=bS+(bT+G)+(J&(I^H)^H)+(base.I32_rotl(J,d)^base.I32_rotl(J,e)^base.I32_rotl(J,f))
x=bc+(w&(v|u)|v&u+(base.I32_rotl(w,g)^base.I32_rotl(w,h)^base.I32_rotl(w,i)))
*_i32(a,uint32(l3))=x
K=t+bc
*_i32(a,uint32(Z))=K
bU= *_i32(a,uint32(c)+uint32(_consts[255]))
bd=b+224
bV= *_i32(a,uint32(bd))
be=bU+(bV+H)+(K&(I^J)^I)+(base.I32_rotl(K,d)^base.I32_rotl(K,e)^base.I32_rotl(K,f))
y=be+(x&(v|w)|v&w+(base.I32_rotl(x,g)^base.I32_rotl(x,h)^base.I32_rotl(x,i)))
*_i32(a,uint32(aa))=y
L=u+be
*_i32(a,uint32(ab))=L
bW= *_i32(a,uint32(c)+uint32(_consts[256]))
aN=b+228
bX= *_i32(a,uint32(aN))
bf=bW+(bX+I)+(L&(K^J)^J)+(base.I32_rotl(L,d)^base.I32_rotl(L,e)^base.I32_rotl(L,f))
z=bf+(y&(x|w)|x&w+(base.I32_rotl(y,g)^base.I32_rotl(y,h)^base.I32_rotl(y,i)))
*_i32(a,uint32(Y))=z
N=v+bf
*_i32(a,uint32(ad))=N
bY= *_i32(a,uint32(c)+uint32(_consts[257]))
aO=b+232
bZ= *_i32(a,uint32(aO))
bg=bY+(J+bZ)+(N&(K^L)^K)+(base.I32_rotl(N,d)^base.I32_rotl(N,e)^base.I32_rotl(N,f))
A=bg+(z&(x|y)|x&y+(base.I32_rotl(z,g)^base.I32_rotl(z,h)^base.I32_rotl(z,i)))
*_i32(a,uint32(X))=A
O=w+bg
*_i32(a,uint32(ac))=O
b0= *_i32(a,uint32(c)+uint32(_consts[258]))
aP=b+236
b1= *_i32(a,uint32(aP))
bh=b0+b1+K+(O&(N^L)^L)+(base.I32_rotl(O,d)^base.I32_rotl(O,e)^base.I32_rotl(O,f))
B=bh+(A&(y|z)|y&z+(base.I32_rotl(A,g)^base.I32_rotl(A,h)^base.I32_rotl(A,i)))
*_i32(a,uint32(Z))=B
P=x+bh
*_i32(a,uint32(l3))=P
b2= *_i32(a,uint32(c)+uint32(_consts[259]))
aQ=b+240
b3= *_i32(a,uint32(aQ))
bi=b2+b3+L+(P&(N^O)^N)+(base.I32_rotl(P,d)^base.I32_rotl(P,e)^base.I32_rotl(P,f))
Q=bi+(B&(A|z)|A&z+(base.I32_rotl(B,g)^base.I32_rotl(B,h)^base.I32_rotl(B,i)))
*_i32(a,uint32(ab))=Q
S=y+bi
*_i32(a,uint32(aa))=S
b4= *_i32(a,uint32(c)+uint32(_consts[260]))
aR=b+244
b5= *_i32(a,uint32(aR))
bj=b4+b5+N+(S&(P^O)^O)+(base.I32_rotl(S,d)^base.I32_rotl(S,e)^base.I32_rotl(S,f))
U=bj+(Q&(A|B)|A&B+(base.I32_rotl(Q,g)^base.I32_rotl(Q,h)^base.I32_rotl(Q,i)))
*_i32(a,uint32(ad))=U
W=z+bj
*_i32(a,uint32(Y))=W
b6= *_i32(a,uint32(c)+uint32(_consts[261]))
aS=b+248
b7= *_i32(a,uint32(aS))
bk=b6+b7+O+(W&(P^S)^P)+(base.I32_rotl(W,d)^base.I32_rotl(W,e)^base.I32_rotl(W,f))
af=bk+(U&(Q|B)|Q&B+(base.I32_rotl(U,g)^base.I32_rotl(U,h)^base.I32_rotl(U,i)))
*_i32(a,uint32(ac))=af
ag=A+bk
*_i32(a,uint32(X))=ag
b8= *_i32(a,uint32(c)+uint32(_consts[262]))
aT=b+252
b9= *_i32(a,uint32(aT))
bl=b8+b9+P+(ag&(S^W)^S)+(base.I32_rotl(ag,d)^base.I32_rotl(ag,e)^base.I32_rotl(ag,f))
bm=bl+(af&(U|Q)|U&Q+(base.I32_rotl(af,g)^base.I32_rotl(af,h)^base.I32_rotl(af,i)))
*_i32(a,uint32(l3))=bm
*_i32(a,uint32(Z))=B+bl
if c!=0{ca= *_i32(a,uint32(aX))
bn= *_i32(a,uint32(aN))
ar= *_i32(a,uint32(aS))
j=15
k=13
l=10
as= *_i32(a,uint32(aZ))
n=25
o=14
p=3
T=ca+(bn+(base.I32_rotl(ar,j)^base.I32_rotl(ar,k)^int32(uint32(ar)>>(uint(l)%32))))+(base.I32_rotl(as,n)^base.I32_rotl(as,o)^int32(uint32(as)>>(uint(p)%32)))
*_i32(a,uint32(b+256))=T
at= *_i32(a,uint32(aO))
V= *_i32(a,uint32(aT))
au= *_i32(a,uint32(a1))
ah=as+at+(base.I32_rotl(V,j)^base.I32_rotl(V,k)^int32(uint32(V)>>(uint(l)%32)))+(base.I32_rotl(au,n)^base.I32_rotl(au,o)^int32(uint32(au)>>(uint(p)%32)))
*_i32(a,uint32(b+260))=ah
av= *_i32(a,uint32(aP))
aw= *_i32(a,uint32(a3))
ai=au+(av+(base.I32_rotl(T,j)^base.I32_rotl(T,k)^int32(uint32(T)>>(uint(l)%32))))+(base.I32_rotl(aw,n)^base.I32_rotl(aw,o)^int32(uint32(aw)>>(uint(p)%32)))
*_i32(a,uint32(b+264))=ai
ax= *_i32(a,uint32(aQ))
ay= *_i32(a,uint32(a5))
aj=aw+(ax+(base.I32_rotl(ah,j)^base.I32_rotl(ah,k)^int32(uint32(ah)>>(uint(l)%32))))+(base.I32_rotl(ay,n)^base.I32_rotl(ay,o)^int32(uint32(ay)>>(uint(p)%32)))
*_i32(a,uint32(b+268))=aj
az= *_i32(a,uint32(aR))
aA= *_i32(a,uint32(a7))
ak=ay+(az+(base.I32_rotl(ai,j)^base.I32_rotl(ai,k)^int32(uint32(ai)>>(uint(l)%32))))+(base.I32_rotl(aA,n)^base.I32_rotl(aA,o)^int32(uint32(aA)>>(uint(p)%32)))
*_i32(a,uint32(b+272))=ak
aB= *_i32(a,uint32(aS))
aC= *_i32(a,uint32(a9))
al=aA+(aB+(base.I32_rotl(aj,j)^base.I32_rotl(aj,k)^int32(uint32(aj)>>(uint(l)%32))))+(base.I32_rotl(aC,n)^base.I32_rotl(aC,o)^int32(uint32(aC)>>(uint(p)%32)))
*_i32(a,uint32(b+276))=al
aD= *_i32(a,uint32(bb))
aE= *_i32(a,uint32(bd))
am=aD+T+(base.I32_rotl(al,j)^base.I32_rotl(al,k)^int32(uint32(al)>>(uint(l)%32)))+(base.I32_rotl(aE,n)^base.I32_rotl(aE,o)^int32(uint32(aE)>>(uint(p)%32)))
*_i32(a,uint32(b+284))=am
an=aC+(V+(base.I32_rotl(ak,j)^base.I32_rotl(ak,k)^int32(uint32(ak)>>(uint(l)%32))))+(base.I32_rotl(aD,n)^base.I32_rotl(aD,o)^int32(uint32(aD)>>(uint(p)%32)))
*_i32(a,uint32(b+280))=an
aF=bn+(base.I32_rotl(at,n)^base.I32_rotl(at,o)^int32(uint32(at)>>(uint(p)%32)))+ai+(base.I32_rotl(am,j)^base.I32_rotl(am,k)^int32(uint32(am)>>(uint(l)%32)))
*_i32(a,uint32(b+292))=aF
aU= *_i32(a,uint32(aN))
ao=ah+aE+(base.I32_rotl(an,j)^base.I32_rotl(an,k)^int32(uint32(an)>>(uint(l)%32)))+(base.I32_rotl(aU,n)^base.I32_rotl(aU,o)^int32(uint32(aU)>>(uint(p)%32)))
*_i32(a,uint32(b+288))=ao
cb= *_i32(a,uint32(aP))
aG=cb+(ak+(base.I32_rotl(ax,n)^base.I32_rotl(ax,o)^int32(uint32(ax)>>(uint(p)%32))))+(base.I32_rotl(aF,j)^base.I32_rotl(aF,k)^int32(uint32(aF)>>(uint(l)%32)))
*_i32(a,uint32(b+300))=aG
cc= *_i32(a,uint32(aO))
aH=cc+(aj+(base.I32_rotl(av,n)^base.I32_rotl(av,o)^int32(uint32(av)>>(uint(p)%32))))+(base.I32_rotl(ao,j)^base.I32_rotl(ao,k)^int32(uint32(ao)>>(uint(l)%32)))
*_i32(a,uint32(b+296))=aH
cd= *_i32(a,uint32(aQ))
aI=cd+(al+(base.I32_rotl(az,n)^base.I32_rotl(az,o)^int32(uint32(az)>>(uint(p)%32))))+(base.I32_rotl(aH,j)^base.I32_rotl(aH,k)^int32(uint32(aH)>>(uint(l)%32)))
*_i32(a,uint32(b+304))=aI
ce= *_i32(a,uint32(aR))
aJ=ce+(an+(base.I32_rotl(aB,n)^base.I32_rotl(aB,o)^int32(uint32(aB)>>(uint(p)%32))))+(base.I32_rotl(aG,j)^base.I32_rotl(aG,k)^int32(uint32(aG)>>(uint(l)%32)))
*_i32(a,uint32(b+308))=aJ
*_i32(a,uint32(b+312))=ar+(base.I32_rotl(V,n)^base.I32_rotl(V,o)^int32(uint32(V)>>(uint(p)%32)))+am+(base.I32_rotl(aI,j)^base.I32_rotl(aI,k)^int32(uint32(aI)>>(uint(l)%32)))
cf= *_i32(a,uint32(aT))
*_i32(a,uint32(b+316))=cf+(ao+(base.I32_rotl(T,n)^base.I32_rotl(T,o)^int32(uint32(T)>>(uint(p)%32))))+(base.I32_rotl(aJ,j)^base.I32_rotl(aJ,k)^int32(uint32(aJ)>>(uint(l)%32)))
c=c- -64
continue
}
break
break
}
cg= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=cg+bm
bo=4
bp=l0+bo
ch= *_i32(a,uint32(bp))
ci= *_i32(a,uint32(l3+bo))
*_i32(a,uint32(bp))=ch+ci
bq=8
br=l0+bq
cj= *_i32(a,uint32(br))
ck= *_i32(a,uint32(l3+bq))
*_i32(a,uint32(br))=cj+ck
bs=12
bt=l0+bs
cl= *_i32(a,uint32(bt))
cm= *_i32(a,uint32(l3+bs))
*_i32(a,uint32(bt))=cl+cm
bu=16
bv=l0+bu
cn= *_i32(a,uint32(bv))
co= *_i32(a,uint32(l3+bu))
*_i32(a,uint32(bv))=cn+co
bw=20
bx=l0+bw
cp= *_i32(a,uint32(bx))
cq= *_i32(a,uint32(l3+bw))
*_i32(a,uint32(bx))=cp+cq
by=24
bz=l0+by
cr= *_i32(a,uint32(bz))
cs= *_i32(a,uint32(l3+by))
*_i32(a,uint32(bz))=cr+cs
bA=28
bB=l0+bA
ct= *_i32(a,uint32(bB))
cu= *_i32(a,uint32(l3+bA))
*_i32(a,uint32(bB))=ct+cu
return
}
func _f32(a unsafe.Pointer,x uint32)*float32{return(*float32)(unsafe.Add(a,x))}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
