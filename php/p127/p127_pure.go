//go:build !arm64 && !amd64

package p127
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p126"
"unsafe"
)
func Fn1143(m*base.Module,l0 int32)int32{a:=m.M
var r,bL,bM,bN,h,bO,bP,i,bQ,an,I,bR,ao,t,J,bS int32
var ap,bT,bU,aq,u,ar,bV,j,k,as,bW,K,at,au,bX,av int32
var bY,aw,ax,ay,v,az,w,aA,aB,aC,aD,aE,aF,e,f,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,d,bZ,x,b0,b1,b2,b,b3 int32
var b4,l,aP,y,z,A,B,b5,b6,aQ,L,aR,b7,aS,N,c int32
var b8,O,b9,C,aT,aU,ca,cb,cc,D,aV,cd,ce,g,cf,cg int32
var P,ch,E,Q,ci,cj,ck,R,cl,cm,cn,aW,co,cp,cq,S int32
var T,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF int32
var cG,cH,cI,cJ,cK,cL,cM,cN,cO,U,cP,cQ,cR,cS,cT,F int32
var cU,cV,n,cW,cX,cY,cZ,c0,c1,c2,c3,c4,aX,c5,c6,aY int32
var c7,c8,aZ,c9,da,a0,a1,db,a2,dc,dd,de,df,dg,dh,di int32
var a3,dj,dk,dl,dm,dn,do,dp,a4,a5,a6,dq,a7,a8,a9,dr int32
var ds,V,ba,bb,dt,W,X,bc,du,bd,Y,Z,dv,dw,dx,be int32
var dy,bf,bg,bh,dz,bi,bj,bk,dA,dB,aa,bl,bm,dC,ab,ac int32
var bn,dD,bo,ad,ae,dE,dF,dG,dH,bp,dI,bq,br,bs,dJ,bt int32
var bu,bv,dK,dL,af,bw,bx,dM,ag,ah,by,dN,bz,ai,aj,dO int32
var dP,dQ,dR,dS,dT,dU,dV,dW,s,dX,bA,ak,al,bB,dY,dZ int32
var bC,d0,bD,bE,d1,d2,d3,d4,d5,d6,d7,d8,d9,o,bF,am int32
var G,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek int32
var el,em,en,eo,ep,eq,er,es,et,eu,bG,p,H,q,bH,bI int64
var bJ,ev,ew,bK int64
_,_,_,_,_=dF,dP,dS,dX,ei
r=0
bL=m.G0
bM=m.G4
if bL-bM<65536{goto o
}
bN=m.G0
m.G0=bN-32
h= *(*int32)(unsafe.Add(a,_consts[0]))
bO= *_i32(a,uint32(h)+24)
bP= *_i32(a,uint32(h)+16)
i=Fn11462(m,(bO-int32(uint32(bP^-1)>>30)&1)<<4+552)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
an=504
base.MemoryFill(m,i,int32(0),an)
I=i+an
Fn13598(m,I,h)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ao=0
*_i32(a,uint32(I)+24)=ao
t= *_i32(a,uint32(h)+24)
if t==ao{goto e
}
J=i+536
bS=int32(*_u8(a,uint32(h)+19))
if bS&2==0{goto f
}
ap= *_i32(a,uint32(h)+216)
if ap==0{goto f
}
bT= *(*int32)(unsafe.Add(a,_consts[1]))
bU= *_i32(a,uint32(bT+ap))
aq=bU
p:u= *_i32(a,uint32(aq))
ar=u+t<<4
bV=int32(*_u8(a,uint32(h)))
if bV!=1{goto q
}
ay=t&3
if ay!=0{goto r
}
aE=J
aF=u
s:if uint32((t-1)&268435455)<3{goto e
}
e=aE
f=aF
t:en= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=en
eo= *_i64(a,uint32(f))
*_i64(a,uint32(e))=eo
aG=24
ep= *_i64(a,uint32(f+aG))
*_i64(a,uint32(e+aG))=ep
aH=16
eq= *_i64(a,uint32(f+aH))
*_i64(a,uint32(e+aH))=eq
aI=40
er= *_i64(a,uint32(f+aI))
*_i64(a,uint32(e+aI))=er
aJ=32
es= *_i64(a,uint32(f+aJ))
*_i64(a,uint32(e+aJ))=es
aK=48
et= *_i64(a,uint32(f+aK))
*_i64(a,uint32(e+aK))=et
aL=56
eu= *_i64(a,uint32(f+aL))
*_i64(a,uint32(e+aL))=eu
aM= -64
aN=f-aM
if aN!=ar{e=e-aM
f=aN
goto t
}
e:aO=l0-504
d= *_i32(a,uint32(aO))
bZ=m.G0
x=bZ-16
m.G0=x
b0=Fn24343(m,x+8,d,1,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if d==0{o=r
goto c
}
if b0==0{o=r
goto c
}
b2= *(*int32)(unsafe.Add(a,_consts[2]))
b=m.T0[b2].(func(*base.Module,int32,int32)int32)(m,1,2384)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b==0{o=r
goto c
}
b4= *_i32(a,uint32(d)+736)
*_i32(a,uint32(b)+736)=b4
l=b+96
aP=0
*_i32(a,uint32(l)+20)=aP
*_i32(a,uint32(l)+12)=16187
*_i32(a,uint32(l)+8)=16149
*_i32(a,uint32(l)+4)=16148
*_i32(a,uint32(l))=aP
*_i32(a,uint32(l)+16)=23
y=b+1600
*_i32(a,uint32(y)+12)=102400
*_i32(a,uint32(y)+8)=0
*_i64(a,uint32(y))=0
z=b+1960
*_i32(a,uint32(z)+8)=0
*_i64(a,uint32(z))=0
A=b+1972
*_i32(a,uint32(A)+8)=0
*_i64(a,uint32(A))=0
B=b+2068
Fn25391(m,B,131072)
a=m.M
*_i32(a,uint32(B)+16)=0
b5=int32(*_u8(a,uint32(B)+20))
b6=b5&254
*_u8(a,uint32(B)+20)=uint8(b6)
bG= -1
*_i64(a,uint32(b)+80)=bG
*_i64(a,uint32(b)+1568)=bG
aQ= -1
*_i32(a,uint32(b)+88)=aQ
*_i32(a,uint32(b)+4)=aQ
L=b+1996
aR=0
*_i32(a,uint32(L)+8)=aR
*_i32(a,uint32(L)+12)=aR
*_i64(a,uint32(L))=0
Fn24530(m,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aS=280
base.MemoryCopy(m,b+aS,d+aS,int32(800))
N=0
*_i32(a,uint32(b)+316)=N
*_i32(a,uint32(b)+496)=N
c=b+804
*_i32(a,uint32(c)+60)=N
p=0
*_i64(a,uint32(c)+52)=p
*_i64(a,uint32(c)+44)=p
*_i64(a,uint32(c)+36)=p
*_i64(a,uint32(c)+28)=p
*_i64(a,uint32(c)+20)=p
*_i64(a,uint32(c)+12)=p
b8=3
*_u8(a,uint32(c)+62)=uint8(b8)
*_i32(a,uint32(c)+8)=b+856
*_i32(a,uint32(c)+4)=b+848
*_i32(a,uint32(c))=b+816
H=0
*_i64(a,uint32(b)+892)=H
*_i64(a,uint32(b)+884)=H
*_i64(a,uint32(b)+876)=H
*_i64(a,uint32(b)+868)=H
O=d+804
b9= *_i32(a,uint32(c))
C=r
aT= -1
aU=b9
u:ca= *_i32(a,uint32(C+aU))
cb= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[cb].(func(*base.Module,int32))(m,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
D= *_i32(a,uint32(c))
*_i32(a,uint32(D+C))=0
aV=aT+1
cd=int32(*_u8(a,uint32(c)+62))
ce=int32(*_u8(a,uint32(cd)+uint32(_consts[4])))
if uint32(aV)<uint32(ce){C=C+4
aT=aV
aU=D
goto u
}
g=b+816
if g!=D{goto v
}
w:P=0
*_i32(a,uint32(g)+48)=P
q=0
*_i64(a,uint32(g)+40)=q
*_i64(a,uint32(g)+32)=q
*_i64(a,uint32(g)+24)=q
*_i64(a,uint32(g)+16)=q
*_i64(a,uint32(g)+8)=q
*_i64(a,uint32(g))=q
*_i32(a,uint32(c))=g
ch=3
*_u8(a,uint32(c)+62)=uint8(ch)
*_i32(a,uint32(c)+8)=b+856
*_i32(a,uint32(c)+4)=b+848
E=P
Q=P
x:ci=int32(*_u8(a,uint32(O)+62))
cj=int32(*_u8(a,uint32(ci)+uint32(_consts[4])))
if uint32(cj)<uint32(E){T=0
goto g
}
ck= *_i32(a,uint32(O))
R= *_i32(a,uint32(ck+Q))
if R!=0{goto y
}
S=0
z:if S==0{E=E+1
Q=Q+4
goto x
}
T=S
g:if T!=0{goto b
}
cr= *_i32(a,uint32(d)+868)
cs=Fn25059(m,b+868,cr)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs!=0{goto b
}
cu= *_i32(a,uint32(d)+872)
cv=Fn25059(m,b+872,cu)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=0{goto b
}
cx= *_i32(a,uint32(d)+876)
cy=Fn25059(m,b+876,cx)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{goto b
}
cA= *_i32(a,uint32(d)+880)
cB=Fn25059(m,b+880,cA)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB!=0{goto b
}
cD= *_i32(a,uint32(d)+884)
cE=Fn25059(m,b+884,cD)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE!=0{goto b
}
cG= *_i32(a,uint32(d)+888)
cH=Fn25059(m,b+888,cG)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto b
}
cJ= *_i32(a,uint32(d)+892)
cK=Fn25059(m,b+892,cJ)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK!=0{goto b
}
cM= *_i32(a,uint32(d)+896)
cN=Fn25059(m,b+896,cM)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN!=0{goto b
}
U= *_i32(a,uint32(d)+316)
if U!=0{goto A
}
B:cU= *_i32(a,uint32(d)+496)
if cU!=0{goto C
}
D:c1= *_i32(a,uint32(d)+504)
if c1!=0{goto E
}
F:c3=int32(*_u8(a,uint32(b)+1564))
c4=int32(*_u8(a,uint32(d)+1564))
aX=c3&-2|c4&1
*_u8(a,uint32(b)+1564)=uint8(aX)
c5=int32(*_u8(a,uint32(d)+1564))
c6=aX&239|c5&16
*_u8(a,uint32(b)+1564)=uint8(c6)
aY=0
*_i32(a,uint32(b)+2060)=aY
c7= *_i32(a,uint32(d)+1080)
if c7==aY{goto h
}
c8=int32(*_u8(a,uint32(d)+2165))
if c8&16==0{goto h
}
aZ=Fn24435(m)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+1080)=aZ
if aZ==0{goto b
}
da= *_i32(a,uint32(b)+2164)
*_i32(a,uint32(b)+2164)=da|4096
h:a0= *_i32(a,uint32(d)+2060)
if a0!=0{goto G
}
H:a2=d+1960
dc= *_i32(a,uint32(a2)+4)
if dc!=0{goto I
}
J:a3=d+1972
dj= *_i32(a,uint32(a3)+4)
if dj!=0{goto K
}
L:a4=44
a5=0
a6= *_i32(a,uint32(c))
dq=int32(*_u8(a,uint32(c)+62))
a7=int32(*_u8(a,uint32(dq)+uint32(_consts[4])))
a8=a7&a4
a9= *_i32(a,uint32(a6+a8<<2))
if a9==a5{goto M
}
dr= *_i32(a,uint32(c)+4)
ds= *_i32(a,uint32(c)+8)
V=a8
ba=a9
bb=a5
N:dt=int32(*_u8(a,uint32(V+dr)))
if dt==a4{Y=ba
goto i
}
W=0
X=(V+1)&a7
bc= *_i32(a,uint32(a6+X<<2))
if bc==W{Y=W
goto i
}
du=int32(*_u8(a,uint32(X+ds)))
bd=bb+1
if uint32(bd&255)<=uint32(du){V=X
ba=bc
bb=bd
goto N
}
Y=W
i:Z=Y
O:if Z!=0{goto P
}
Q:dx= *_i32(a,uint32(d)+1088)
if dx==0{goto j
}
be=Fn24515(m)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*_i32(a,uint32(b)+1088)=be
if be==0{goto b
}
bf=65
bg=0
bh= *_i32(a,uint32(c))
dz=int32(*_u8(a,uint32(c)+62))
bi=int32(*_u8(a,uint32(dz)+uint32(_consts[4])))
bj=bi&bf
bk= *_i32(a,uint32(bh+bj<<2))
if bk==bg{goto R
}
dA= *_i32(a,uint32(c)+4)
dB= *_i32(a,uint32(c)+8)
aa=bj
bl=bk
bm=bg
S:dC=int32(*_u8(a,uint32(aa+dA)))
if dC==bf{ad=bl
goto k
}
ab=0
ac=(aa+1)&bi
bn= *_i32(a,uint32(bh+ac<<2))
if bn==ab{ad=ab
goto k
}
dD=int32(*_u8(a,uint32(ac+dB)))
bo=bm+1
if uint32(bo&255)<=uint32(dD){aa=ac
bl=bn
bm=bo
goto S
}
ad=ab
k:ae=ad
T:if ae==0{goto j
}
dE= *_i32(a,uint32(b)+1088)
dF=Fn24516(m,dE,ae)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
j:dH= *_i32(a,uint32(d)+1084)
if dH!=0{goto U
}
V: *_i32(a,uint32(b))= -1059136595
o=b
c:bF=x+8
am=int32(*_u16(a,uint32(bF)+4))
if am==0{goto d
}
G= *_i32(a,uint32(bF))
if G==0{goto d
}
ea= *_i32(a,uint32(G))
if ea!= -1059136595{goto d
}
eb=int32(*_u16(a,uint32(G)+24))
if uint32(eb)<uint32(am){goto d
}
ec=am-1
*_u16(a,uint32(G)+24)=uint16(ec)
d:m.G0=x+16
if o!=0{goto W
}
l:ei=Fn11970(m,0,8949056,0)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
m:ek=m.G0
m.G0=ek+32
return I
o:base.Wasm_trap_unreachable()
for{}
a:return 0
f:aq=h+32
goto p
q:j=J
k=u
X:as=4
bW= *_i32(a,uint32(k+as))
K= *_i32(a,uint32(k))
at=8
au= *_i32(a,uint32(k+at))
*_i32(a,uint32(j+at))=au
*_i32(a,uint32(j+as))=bW
*_i32(a,uint32(j))=K
if au&65280!=0{goto Y
}
Z:av=12
bY= *_i32(a,uint32(k+av))
*_i32(a,uint32(j+av))=bY
aw=16
ax=k+aw
if ax!=ar{j=j+aw
k=ax
goto X
}
goto e
Y:bX= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bX+1
goto Z
r:v=J
az=ay
w=u
aa:el= *_i64(a,uint32(w)+8)
*_i64(a,uint32(v)+8)=el
em= *_i64(a,uint32(w))
*_i64(a,uint32(v))=em
aA=16
aB=v+aA
aC=w+aA
aD=az-1
if aD!=0{v=aB
az=aD
w=aC
goto aa
}
aE=aB
aF=aC
goto s
b:d1= *_i32(a,uint32(b)+1080)
d2= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[d2].(func(*base.Module,int32))(m,d1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn25153(m,y)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Fn24517(m,b+1088)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn24543(m,b+1084)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn25179(m,b)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[d8].(func(*base.Module,int32))(m,b)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
o=r
goto c
v:cf= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[cf].(func(*base.Module,int32))(m,D)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto w
y:cl= *_i32(a,uint32(O)+4)
cm=int32(*_u8(a,uint32(cl+E)))
cn=Fn37997(m,R)
a=m.M
aW=Fn25405(m,R,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if aW==0{T=27
goto g
}
cp=Fn25164(m,c,cm,aW)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
S=cp
goto z
A:bH= *_i64(a,uint32(d)+328)
if bH== -1{goto ab
}
cS=Fn25404(m,U,base.I32_wrap_i64(bH))
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
F=cS
ac: *_i32(a,uint32(b)+316)=F
if F==0{goto b
}
*_i32(a,uint32(b)+312)=F
goto B
ab:cP= *(*int32)(unsafe.Add(a,_consts[5]))
cQ=m.T0[cP].(func(*base.Module,int32)int32)(m,U)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
F=cQ
goto ac
C:cV= *(*int32)(unsafe.Add(a,_consts[6]))
n=m.T0[cV].(func(*base.Module,int32)int32)(m,368)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(b)+496)=n
if n==0{goto b
}
base.MemoryFill(m,n,int32(0),int32(368))
bI=0
*_i64(a,uint32(n)+72)=bI
*_i32(a,uint32(n)+360)=1
*_i64(a,uint32(n)+80)=bI
cX= *_i32(a,uint32(b)+496)
cY= *_i32(a,uint32(d)+496)
cZ=Fn24683(m,b,cX,cY)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ!=0{goto b
}
goto D
E:c2= *_i32(a,uint32(b)+504)
*_i32(a,uint32(b)+1984)=c2
goto F
G:a1=Fn25069(m,a0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(b)+2060)=a1
if a1==0{goto b
}
goto H
I:dd= *_i32(a,uint32(a2)+4)
de= *(*int32)(unsafe.Add(a,_consts[5]))
df=m.T0[de].(func(*base.Module,int32)int32)(m,dd)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn24513(m,z,df,0,16188)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *_i32(a,uint32(z)+4)
if di==0{goto b
}
goto J
K:dk= *_i32(a,uint32(a3)+4)
dl= *(*int32)(unsafe.Add(a,_consts[5]))
dm=m.T0[dl].(func(*base.Module,int32)int32)(m,dk)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
Fn24513(m,A,dm,0,16188)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(A)+4)
if dp==0{goto b
}
goto L
M:Z=0
goto O
P:dv=Fn25307(m,b,Z)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if dv!=0{goto b
}
goto Q
R:ae=0
goto T
U:bp=Fn24542(m)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(b)+1084)=bp
if bp==0{goto b
}
bq=66
br=0
bs= *_i32(a,uint32(c))
dJ=int32(*_u8(a,uint32(c)+62))
bt=int32(*_u8(a,uint32(dJ)+uint32(_consts[4])))
bu=bt&bq
bv= *_i32(a,uint32(bs+bu<<2))
if bv==br{goto ad
}
dK= *_i32(a,uint32(c)+4)
dL= *_i32(a,uint32(c)+8)
af=bu
bw=bv
bx=br
ae:dM=int32(*_u8(a,uint32(af+dK)))
if dM==bq{ai=bw
goto n
}
ag=0
ah=(af+1)&bt
by= *_i32(a,uint32(bs+ah<<2))
if by==ag{ai=ag
goto n
}
dN=int32(*_u8(a,uint32(ah+dL)))
bz=bx+1
if uint32(bz&255)<=uint32(dN){af=ah
bw=by
bx=bz
goto ae
}
ai=ag
n:aj=ai
af:if aj!=0{goto ag
}
ah:dR= *_i32(a,uint32(b)+1084)
dS=Fn24548(m,b,dR)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU= *_i32(a,uint32(b)+1084)
dV= *_i32(a,uint32(d)+1084)
dW=m.G0
s=dW-16
m.G0=s
*_i64(a,uint32(s)+8)=0
bJ=1000000000
dX=Fn37745(m,0,bJ,s+8)
a=m.M
ev= *_i64(a,uint32(s)+8)
ew=base.I64_div_u_s(ev,bJ)
m.G0=s+16
bA= *_i32(a,uint32(dV))
if bA!=0{goto ai
}
aj:bE=0
ak:if bE!=0{goto b
}
goto V
ad:aj=0
goto af
ag:dO= *_i32(a,uint32(b)+1084)
dP=Fn24546(m,dO,aj)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto ah
ai:ak=bA
al:al= *_i32(a,uint32(ak)+4)
bK= *_i64(a,uint32(al)+16)
if ew<bK{goto am
}
an:bD= *_i32(a,uint32(ak)+12)
if bD!=0{ak=bD
goto al
}
goto aj
am:bB=al+25
dY=Fn37997(m,bB)
a=m.M
dZ=int32(*_u8(a,uint32(al)+24))
bC=Fn24544(m,dU,bB,dY,dZ&1,bK)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if bC!=0{bE=bC
goto ak
}
goto an
W:Fn1148(m,i)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(i))=o
Fn1149(m,i,aO)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef=int32(*_u8(a,uint32(l0-32)))
if ef==0{goto m
}
eg=Fn1150(m,i,l0-40)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg!= -1{goto m
}
goto l
goto l
}
func Fn2227(m*base.Module,l0 int32){a:=m.M
var z,aU,aV,N,aW,aX,n,q,O,l,P,Q,aY,R,aZ,a0 int32
var S,T,a1,a2,a3,U,V,A,B,W,X,Y,a4,a5,a6,Z int32
var aa,f,a7,k,a8,ab,a9,ba,C,ac,ad,ae,af,ag,bb,bc int32
var bd,be,c,g,D,bf,d,bg,bh,o,ah,ai,aj,ak,al,am int32
var an,bi,bj,bk,E,ao,ap,aq,ar,r,bl,as,s,i,at,bm int32
var bn,bo,p,au,j,bp,av,aw,F,bq,br,bs,ax,ay,b,az int32
var G,aA,bt,e,bu,H,aB,aC,aD,t,aE,I,aF,aG,aH,u int32
var aI,v,aJ,aK,w,J,bv,x,aL,aM,y,K,bw,bx,h,aN int32
var by,bz,bA,aO,bB,aP,bC,L,aQ,aR,bD,aS int32
var aT,bE int64
z=0
aU= *_i32(a,uint32(l0)+348)
if aU==z{goto b
}
aV= *_i32(a,uint32(l0)+168)
if aV==0{goto b
}
N= *_i32(a,uint32(l0)+164)
if N==0{goto b
}
aW= *(*int32)(unsafe.Add(a,_consts[7]))
if aW!=0{goto b
}
aX= *_i32(a,uint32(l0)+152)
if 1<uint32(aX-7){goto b
}
n= *_i32(a,uint32(l0)+228)
q=n*12+14
if n<=0{f=q
goto f
}
O= *_i32(a,uint32(l0)+236)
if n!=1{goto i
}
W=z
X=q
j:Y=O+W*24
a4= *_i32(a,uint32(Y)+4)
a5=int32(*_u16(a,uint32(Y)+2))
a6= *_i32(a,uint32(a5<<2)+uint32(_consts[8]))
Z=a4*a6
if 4<Z{goto k
}
aa=0
l:f=aa+X
f:a7= *_i32(a,uint32(l0)+172)
k=Fn11467(m,a7,1,N,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto e
}
*_i32(a,uint32(l0)+172)=k
ab= *_i32(a,uint32(l0)+164)
if ab!=0{goto m
}
n:a9= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=a9+f
ba= *_i32(a,uint32(l0)+92)
if ba!=0{goto o
}
aT=34362509641
p: *_i64(a,uint32(k))=aT
C= *_i32(a,uint32(l0)+228)
ac=int32(uint32(C)>>8)
ad= *_i32(a,uint32(l0)+92)
if ad!=0{goto q
}
ae=C
r: *_u8(a,uint32(k)+8)=uint8(ae)
if ad!=0{goto s
}
af=ac
t: *_u8(a,uint32(k)+9)=uint8(af)
ag=k+10
bb= *_i32(a,uint32(l0)+228)
if 0<bb{goto u
}
aS=ag
v: *_i32(a,uint32(aS))=0
b:return
i:l=O+28
P=z
Q=q
w:aY= *_i32(a,uint32(l))
R=2
aZ=int32(*_u16(a,uint32(l-R)))
a0= *_i32(a,uint32(aZ<<(uint(R)%32))+uint32(_consts[8]))
S=aY*a0
if 4<S{goto x
}
T=0
y:a1= *_i32(a,uint32(l-24))
a2=int32(*_u16(a,uint32(l-26)))
a3= *_i32(a,uint32(a2<<2)+uint32(_consts[8]))
U=a1*a3
if 4<U{goto z
}
V=0
A:A=T+(V+Q)
B=P+2
if n&2147483646!=B{l=l+48
P=B
Q=A
goto w
}
if n&1==0{f=A
goto f
}
W=B
X=A
goto j
x:T=S
goto y
z:V=U
goto A
k:aa=Z
goto l
e:return
m:base.MemoryCopy(m,k+f,k,ab)
goto n
o:aT=576460753008086349
goto p
q:ae=ac
goto r
s:af=C
goto t
u:bc=int32(uint32(f)>>8)
bd=int32(uint32(f)>>16)
be=int32(uint32(f)>>24)
c=ag
g=q
D=0
B:bf= *_i32(a,uint32(l0)+236)
d=bf+D*24
bg= *_i32(a,uint32(d)+4)
bh=int32(*_u16(a,uint32(d)+2))
o=int32(*_u16(a,uint32(d)))
ah=int32(uint32(o)>>8)
ai= *_i32(a,uint32(l0)+92)
if ai!=0{goto C
}
aj=o
D: *_u8(a,uint32(c))=uint8(aj)
if ai!=0{goto E
}
ak=ah
F: *_u8(a,uint32(c)+1)=uint8(ak)
if base.B2i32(o!=513)&base.B2i32(o!=273)==0{goto G
}
bk= *_i32(a,uint32(bh<<2)+uint32(_consts[8]))
E=int32(*_u16(a,uint32(d)+2))
ao=int32(uint32(E)>>8)
ap= *_i32(a,uint32(l0)+92)
if ap!=0{goto H
}
aq=E
I: *_u8(a,uint32(c)+2)=uint8(aq)
if ap!=0{goto J
}
ar=ao
K: *_u8(a,uint32(c)+3)=uint8(ar)
r= *_i32(a,uint32(d)+4)
bl= *_i32(a,uint32(l0)+92)
if bl!=0{goto L
}
*_i32(a,uint32(c)+4)=r
M:s=bg*bk
i= *_i32(a,uint32(l0)+92)
at=4
bm= *_i32(a,uint32(d)+4)
bn=int32(*_u16(a,uint32(d)+2))
bo= *_i32(a,uint32(bn<<2)+uint32(_consts[8]))
p=bm*bo
if uint32(p)<=uint32(at){goto N
}
au=p
O:j=Fn11465(m,au,1,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto e
}
av=0
*_i32(a,uint32(j))=av
aw= *_i32(a,uint32(d)+4)
if aw==av{goto c
}
F=int32(*_u16(a,uint32(d)+2))
switch F-2{case 0,5:goto g
default:}
if uint32(p)<2{goto P
}
switch F-1{case 0,5:goto g
default:}
Q:ax=d+16
ay=0
b=j
az=base.B2i32(aw==1)
G=ay
aA=ay
R:if az&1==0{goto S
}
e=ax
T:bu=int32(*_u16(a,uint32(d)+2))
switch bu-3{case 0:goto U
case 1:goto V
case 2:goto W
default:h=b
case 5:goto X
case 6:goto Y
case 7:goto Z
case 8:goto aa
case 9:goto ab
}
a:aN=aA+1
by= *_i32(a,uint32(d)+4)
if uint32(aN)<uint32(by){b=h
az=0
G=G+8
aA=aN
goto R
}
c:if s<=4{goto ac
}
bA= *_i32(a,uint32(l0)+92)
if bA!=0{goto ad
}
*_i32(a,uint32(c)+8)=g
ae:if s!=0{goto af
}
ag:aP=s+g
ah:Fn11415(m,j)
a=m.M
bC=m.ExcPending
if bC!=0{goto e
}
L=aP
h:aQ=c+12
aR=D+1
bD= *_i32(a,uint32(l0)+228)
if aR<bD{c=aQ
g=L
D=aR
goto B
}
aS=aQ
goto v
C:aj=ah
goto D
E:ak=o
goto F
G:al= *_i32(a,uint32(l0)+92)
if al!=0{goto ai
}
am=4
aj: *_u8(a,uint32(c)+2)=uint8(am)
if al!=0{goto ak
}
an=0
al: *_u8(a,uint32(c)+3)=uint8(an)
bi= *_i32(a,uint32(l0)+92)
if bi!=0{goto am
}
*_i32(a,uint32(c)+4)=1
an:bj= *_i32(a,uint32(l0)+92)
if bj!=0{goto ao
}
*_i32(a,uint32(c)+8)=f
L=g
goto h
ai:am=0
goto aj
ak:an=4
goto al
am: *_i32(a,uint32(c)+4)=16777216
goto an
ao: *_u8(a,uint32(c)+11)=uint8(f)
*_u8(a,uint32(c)+10)=uint8(bc)
*_u8(a,uint32(c)+9)=uint8(bd)
*_u8(a,uint32(c)+8)=uint8(be)
L=g
goto h
H:aq=ao
goto I
J:ar=E
goto K
L:as=8
*_i32(a,uint32(c)+4)=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(as)%32))^base.I32_rotr(r,as)
goto M
N:au=at
goto O
P:switch F-1{case 0:goto ap
default:goto Q
case 5:goto aq
}
g:if p==0{goto c
}
bq= *_i32(a,uint32(d)+16)
base.MemoryCopy(m,j,bq,p)
goto c
aq:bs= *_i32(a,uint32(d)+16)
*_u8(a,uint32(j))=uint8(bs)
goto c
ap:br= *_i32(a,uint32(d)+16)
*_u8(a,uint32(j))=uint8(br)
goto c
S:bt= *_i32(a,uint32(ax))
e=bt+G
goto T
d:h=b+8
goto a
ab:bE= *_i64(a,uint32(e))
*_i64(a,uint32(b))=bE
goto d
aa:bx= *_i32(a,uint32(e))
*_i32(a,uint32(b))=bx
h=b+4
goto a
Z:x= *_i32(a,uint32(e))
if i!=0{goto ar
}
*_i32(a,uint32(b))=x
bw= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=bw
goto d
W:v= *_i32(a,uint32(e))
if i!=0{goto as
}
*_i32(a,uint32(b))=v
bv= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=bv
goto d
Y:u= *_i32(a,uint32(e))
if i!=0{goto at
}
*_i32(a,uint32(b))=u
h=b+4
goto a
X:I= *_i32(a,uint32(e))
aF=int32(uint32(I)>>8)
if i!=0{goto au
}
aG=I
av: *_u8(a,uint32(b))=uint8(aG)
if i!=0{goto aw
}
aH=aF
ax: *_u8(a,uint32(b)+1)=uint8(aH)
h=b+2
goto a
V:t= *_i32(a,uint32(e))
if i!=0{goto ay
}
*_i32(a,uint32(b))=t
h=b+4
goto a
U:H= *_i32(a,uint32(e))
aB=int32(uint32(H)>>8)
if i!=0{goto az
}
aC=H
aA: *_u8(a,uint32(b))=uint8(aC)
if i!=0{goto aB
}
aD=aB
aC: *_u8(a,uint32(b)+1)=uint8(aD)
h=b+2
goto a
az:aC=aB
goto aA
aB:aD=H
goto aC
ay:aE=8
*_i32(a,uint32(b))=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(aE)%32))^base.I32_rotr(t,aE)
h=b+4
goto a
au:aG=aF
goto av
aw:aH=I
goto ax
at:aI=8
*_i32(a,uint32(b))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(aI)%32))^base.I32_rotr(u,aI)
h=b+4
goto a
as:aJ=16
aK= -16711936
w=8
*_i32(a,uint32(b))=int32(uint32((v^base.I32_rotr(v,aJ))&aK)>>(uint(w)%32))^base.I32_rotr(v,w)
J= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=int32(uint32((J^base.I32_rotr(J,aJ))&aK)>>(uint(w)%32))^base.I32_rotr(J,w)
goto d
ar:aL=16
aM= -16711936
y=8
*_i32(a,uint32(b))=int32(uint32((x^base.I32_rotr(x,aL))&aM)>>(uint(y)%32))^base.I32_rotr(x,y)
K= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=int32(uint32((K^base.I32_rotr(K,aL))&aM)>>(uint(y)%32))^base.I32_rotr(K,y)
goto d
ac:bz= *_i32(a,uint32(j))
*_i32(a,uint32(c)+8)=bz
aP=g
goto ah
ad:aO=8
*_i32(a,uint32(c)+8)=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(aO)%32))^base.I32_rotr(g,aO)
goto ae
af:bB= *_i32(a,uint32(l0)+172)
base.MemoryCopy(m,bB+g,j,s)
goto ag
}
func Fn2324(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,c,f,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,i,aw,j,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,bw,bx,by,bz,bA,k,d,bB,l,n,o,bC int32
var p,bD,b,bE,g,q,bF,bG,bH,e,bI,h,r,bJ,s,bK int32
var bL,bM,t,bN,bO,bP,bQ,bR,bS,bT,u,v,bU,bV,bW,bX int32
var w,bY,bZ int32
var b0,b1,b2,b3 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=B,D,F,H,J,L,O,Q,S,U,W,Y,aa,ac,ae,ag
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ai,ak,am,ao,aq,as,au,ay,aA,aC,aE,aG,aI,aK,aM,aO
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aQ,aS,aU,aW,aY,a0,a2,a4,a6,a8,ba,bc,be,bg,bi,bk
_,_,_,_,_,_=bm,bo,bq,bs,bu,bw
x=m.G0
y=m.G4
if x-y<65536{goto c
}
z=m.G0
c=z-384
m.G0=c
*(*int64)(unsafe.Add(a,_consts[9]))=516
f=0
*(*int32)(unsafe.Add(a,_consts[10]))=f
*(*int32)(unsafe.Add(a,_consts[11]))=f
*(*int32)(unsafe.Add(a,_consts[12]))=f
*(*int32)(unsafe.Add(a,_consts[13]))=f
*(*int32)(unsafe.Add(a,_consts[14]))=f
Fn13406(m,21238448,l1,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9182038,10,0,1,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9195890,9,1,1,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11936(m,9304452,12,2,1,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9178816,9,4,1,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9229936,12,5,1,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn11936(m,9298062,16,0,1,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn11936(m,9235393,21,33554432,1,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn11936(m,9173051,20,16777216,1,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn11936(m,9173093,18,67108864,1,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn11936(m,9294747,22,134217728,1,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn11936(m,9294723,23,268435456,1,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn11936(m,9187834,19,257,1,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn11936(m,9252466,23,258,1,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn11936(m,9257540,20,258,1,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn11936(m,9197708,21,259,1,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn11936(m,9236655,22,272,1,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn11936(m,9249554,22,277,1,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn11936(m,9256749,19,273,1,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn11936(m,9262825,21,274,1,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn11936(m,9238856,18,275,1,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn11936(m,9323907,19,276,1,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn11936(m,9191220,14,516,1,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn11936(m,9178191,17,516,1,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
i=Fn11936(m,9280277,22,513,5,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
j=Fn11936(m,9317089,24,513,5,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn11936(m,9318321,23,514,1,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=Fn11936(m,9210397,29,515,1,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn11936(m,9210362,34,522,1,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn11936(m,9262803,21,517,1,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn11936(m,9256706,19,518,1,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn11936(m,9187797,26,519,1,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn11936(m,9197669,28,520,1,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn11936(m,9220931,27,523,1,l1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn11936(m,9269166,15,1024,1,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn11936(m,9264346,23,1,1,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn11936(m,9174759,21,2,1,l1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn11936(m,9177235,21,4,1,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn11936(m,9275308,22,8,1,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=Fn11936(m,9268582,26,512,1,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn11936(m,9177257,22,16,1,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn11936(m,9275349,23,32,1,l1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn11936(m,9238599,22,64,1,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn11936(m,9219750,28,128,1,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn11936(m,9259478,29,256,1,l1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn11936(m,9245852,26,4096,1,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=Fn11936(m,9312157,26,8192,1,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn11936(m,9322553,28,16384,1,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=Fn11936(m,9316784,25,262144,1,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn11936(m,9316702,26,524288,1,l1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn11936(m,9389532,16,1048576,1,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn11936(m,9374495,16,2097152,1,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=Fn11936(m,9305124,24,4194304,1,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn11936(m,9305084,25,8388608,1,l1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=Fn11936(m,9305149,24,536870912,1,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn11936(m,9300951,20,1048576,1,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn11936(m,9307384,25,1048576,1,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *(*int32)(unsafe.Add(a,_consts[15]))
bz= *_i32(a,uint32(by)+336)
bA= *_i32(a,uint32(i)+12)
k=0
d=Fn11708(m,i+24,bz,2,base.B2i32(bA&-256!=2147483392),k,k)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[15]))
n= *_i32(a,uint32(l)+360)
*_i32(a,uint32(d)+40)=n
o=6
bC= *_i32(a,uint32(n)+4)
if bC&64!=0{goto d
}
p=262
e: *_i32(a,uint32(d)+48)=p
bD= *_i32(a,uint32(l)+340)
*_i32(a,uint32(d)+32)=bD
b=Fn11413(m,56)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(b)+16)=30
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
g=0
*_u8(a,uint32(b)+50)=uint8(g)
b0= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(b)+20)=b0
b1= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(b)+28)=b1
b2= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(b)+36)=b2
b3= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(b)+42)=b3
*_i32(a,uint32(d)+64)=b
*_i32(a,uint32(d)+72)=262
q= *(*int32)(unsafe.Add(a,_consts[15]))
bF= *_i32(a,uint32(q)+112)
*_i32(a,uint32(d)+56)=bF
bG= *_i32(a,uint32(q)+336)
bH= *_i32(a,uint32(j)+12)
e=Fn11708(m,j+24,bG,2,base.B2i32(bH&-256!=2147483392),g,g)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[15]))
r= *_i32(a,uint32(h)+360)
*_i32(a,uint32(e)+40)=r
bJ= *_i32(a,uint32(r)+4)
if bJ&64!=0{goto f
}
s=262
g: *_i32(a,uint32(e)+48)=s
bK= *_i32(a,uint32(h)+340)
*_i32(a,uint32(e)+32)=bK
*_i32(a,uint32(e)+64)=b
bL=int32(*_u8(a,uint32(b)+4))
if bL&64!=0{goto h
}
bM= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bM+1
t=262
i: *_i32(a,uint32(e)+72)=t
bN= *_i32(a,uint32(h)+112)
*_i32(a,uint32(e)+56)=bN
bO=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if bO==1{goto j
}
b: *(*int32)(unsafe.Add(a,_consts[21]))=1519
*(*int32)(unsafe.Add(a,_consts[22]))=1518
k:bQ= *(*int32)(unsafe.Add(a,_consts[23]))
base.MemoryFill(m,c+8,int32(0),int32(376))
bR= *(*int32)(unsafe.Add(a,_consts[24]))
bS=m.T0[bR].(func(*base.Module,int32,int32,int32)int32)(m,8715939,22,1)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
u=0
*_i32(a,uint32(c)+368)=u
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=bS
v=Fn11597(m,c+8,bQ,u)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[25]))=v
base.MemoryFill(m,c+8,int32(0),int32(376))
bV= *(*int32)(unsafe.Add(a,_consts[24]))
bW=m.T0[bV].(func(*base.Module,int32,int32,int32)int32)(m,8716773,28,1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
w=0
*_i32(a,uint32(c)+368)=w
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=bW
bY=Fn11597(m,c+8,v,w)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[26]))=bY
m.G0=c+384
return 0
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:p=o
goto e
f:s=6
goto g
h:t=o
goto i
j:bP= *(*int32)(unsafe.Add(a,_consts[27]))
if bP!=0{goto k
}
goto b
goto b
}
func Fn3224(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,a2,a3,a4,b,o,a5,y,a6,l,aj,a7,Q,ak,al,am int32
var a8,an,R,a9,S,p,T,U,ba,ao,bb,bc,V,bd,ap,be int32
var bf,z,aq,bg,ar,as,bh,bi,e,f,q,W,at,au,av,A int32
var n,bj,aw,bk,X,Y,ax,ay,az,B,aA,C,aB,bl,bm,aC int32
var aD,aE,aF,bn,bo,g,h,Z,aG,aH,aI,aJ,bp,aK,aa,bq int32
var br,bs,aL,aM,D,E,F,G,aN,ab,H,I,ac,J,K,i int32
var L,bt,N,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var r,O,bH,P,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT int32
var aO,bU,aP,bV,j,ad,aQ,aR,bW,aS,bX,bY,bZ,b0,b1,ae int32
var aT,b2,b3,b4,b5,aU,b6,aV,s,aW,aX,b7,b8,b9,ca,cb int32
var cc,cd,ce,cf,cg,ch,ci,cj,d,ck,aY,cl,cm,cn,co,cp int32
var af,cq,cr,cs,ct,cu,aZ,a0,a1,t,u,v,w,x,cv,k int32
var cw,cx int32
var ag,cy,cz,cA,ah,ai,cB,cC,cD,cE int64
_,_,_,_=bz,bJ,bL,cw
c=0
a2=m.G0
a3=m.G4
if a2-a3<65536{goto y
}
a4=m.G0
b=a4-144
m.G0=b
o=Fn34399(m,b+108)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ag=0
*_i64(a,uint32(b)+96)=ag
*_i64(a,uint32(b)+88)=ag
*_i64(a,uint32(b)+80)=ag
y=0
*_i32(a,uint32(b)+76)=y
*_i32(a,uint32(b)+68)=y
*_i32(a,uint32(b)+64)=y
Fn3096(m,y)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
l= *_i32(a,uint32(l0)+28)
if uint32(l-7)<=4294967289{goto z
}
Q=l0+48
ak=int32(*_u8(a,uint32(l0)+56))
if ak!=6{goto A
}
an= *_i32(a,uint32(Q))
if an!=0{R=an
goto k
}
S=c
p=0
l:T=1
if l==T{goto g
}
U=l0- -64
ba=int32(*_u8(a,uint32(l0)+72))
if ba==4{goto B
}
ao=2
bb=Fn11526(m,U,b+96,ao)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{aL=U
aM=ao
goto m
}
C:if uint32(l)<3{goto g
}
V=l0+80
bd=int32(*_u8(a,uint32(l0)+88))
if bd==4{goto D
}
ap=3
be=Fn11526(m,V,b+88,ap)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{aL=V
aM=ap
goto m
}
E:if l==3{goto g
}
z=l0+96
aq=int32(*_u8(a,uint32(l0)+104))
if aq!=8{goto F
}
bi= *_i32(a,uint32(z))
e=bi
f=c
h:if uint32(l)<5{goto G
}
q=l0+112
W=0
at=int32(*_u8(a,uint32(l0)+120))
if at==8{goto H
}
aC=at
I:aD=aC&255
if aD!=4{goto J
}
cA= *_i64(a,uint32(q))
*_i64(a,uint32(b)+80)=cA
g=0
h=W
e:if l!=6{D=g
E=e
F=h
G=f
goto f
}
Z=l0+128
aG=int32(*_u8(a,uint32(l0)+136))
if aG!=6{goto K
}
aK= *_i32(a,uint32(Z))
if aK==0{D=g
E=e
F=h
G=f
goto f
}
aa=aK
L:bq= *_i32(a,uint32(aa)+16)
ab=g
H=aa+20
I=e
ac=h
J=f
K=bq
n:i= *_i32(a,uint32(l1))
L=i-32
Fn3096(m,L)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
N=i-24
bu= *_i32(a,uint32(N))
if bu!=0{goto M
}
ah= *_i64(a,uint32(b)+96)
if 18446744073709551613<uint64(ah){goto o
}
if ah&-132==0{goto o
}
Fn3101(m,1,8941282)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
k= -1
b:cw=Fn34397(m,o)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
m.G0=b+144
return k
y:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn11503(m,t,v,w,x,u)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
k= -1
goto b
z:aj=1
Fn11502(m,aj,6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
t=aj
u=c
v=c
w=c
x=0
goto d
p:t=9
u=a0
v=a1
w=0
x=5
goto d
k:a9= *_i32(a,uint32(R)+16)
S=R+20
p=a9
goto l
A:al=1
if ak==al{S=c
p=0
goto l
}
am=Fn11520(m,Q,1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if am!=0{R=am
goto k
}
a0=Q
a1=al
goto p
f:aN=0
ab=D
H=aN
I=E
ac=F
J=G
K=aN
goto n
g:D=T
E=c
F=c
G=c
goto f
m:t=9
u=aL
v=aM
w=c
x=0
goto d
B:cy= *_i64(a,uint32(U))
*_i64(a,uint32(b)+96)=cy
goto C
D:cz= *_i64(a,uint32(V))
*_i64(a,uint32(b)+88)=cz
goto E
F:switch aq-1{case 0:e=c
f=c
goto h
default:case 5:goto N
}
ar=4
as=Fn11520(m,z,ar)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if as!=0{e=c
f=as
goto h
}
t=9
u=z
v=ar
w=c
x=35
goto d
N:bg= *_i32(a,uint32(z))
e=c
f=bg
goto h
G:D=T
E=e
F=0
G=f
goto f
O:br= *(*int32)(unsafe.Add(a,_consts[28]))
bs= *_i32(a,uint32(br)+4)
t=8
u=q
v=aF
w=bs+20
x=0
goto d
H:au=0
av= *_i32(a,uint32(q))
A= *_i32(a,uint32(av)+16)
n= *(*int32)(unsafe.Add(a,_consts[28]))
if A==n{goto P
}
bj=int32(*_u8(a,uint32(n)+16))
if bj&1!=0{goto Q
}
az=A
R:B= *_i32(a,uint32(az)+8)
aA=base.B2i32(B==n)
if B==n{C=aA
goto i
}
if B!=0{az=B
goto R
}
C=aA
i:aB=C
S:if aB!=0{goto T
}
bm=int32(*_u8(a,uint32(l0)+120))
aC=bm
goto I
P:g=au
h=av
goto e
Q:aw= *_i32(a,uint32(A)+312)
if aw==0{goto U
}
bk= *_i32(a,uint32(A)+328)
X=bk
Y=aw-1
V:ax= *_i32(a,uint32(X))
ay=base.B2i32(ax==n)
if ax==n{C=ay
goto i
}
if Y!=0{X=X+4
Y=Y-1
goto V
}
C=ay
goto i
U:aB=0
goto S
T:bl= *_i32(a,uint32(q))
g=au
h=bl
goto e
J:aE=1
if aD==aE{g=aE
h=W
goto e
}
aF=5
bn=Fn11526(m,q,b+80,aF)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto O
}
g=0
h=W
goto e
K:aH=0
if aG==1{ab=g
H=aH
I=e
ac=h
J=f
K=aH
goto n
}
aI=6
aJ=Fn11520(m,Z,aI)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if aJ==0{a0=Z
a1=aI
goto p
}
aa=aJ
goto L
M:Fn3102(m,L,1,8992052)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
k= -1
goto b
o:ai= *_i64(a,uint32(b)+88)
if 18446744073709551613<uint64(ai){goto q
}
if ai&-132==0{goto q
}
Fn3101(m,1,8941308)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
k= -1
goto b
q:if ah!= -2{goto r
}
if ai== -2{goto r
}
Fn3101(m,1,9243480)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
k= -1
goto b
r:if 157<=uint32(p){goto W
}
if p==0{goto X
}
r=S
Y:O=Fn3108(m,r)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if O!=0{goto Z
}
P=r
aa:Fn34412(m,b+24,P)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn34405(m,o,b+24)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn34397(m,b+24)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=int32(*_u8(a,uint32(o)+4))
if bN==0{goto s
}
switch p{case 0:goto j
case 1:goto ab
default:}
bO=Fn34414(m,o)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=int32(*_u8(a,uint32(bO)))
if bQ!=0{goto j
}
s: *_i32(a,uint32(b)+16)=r
Fn11511(m,1,9018444,b+16)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
d=0
c:if O!=0{goto ac
}
ad:aY= *_i32(a,uint32(b)+68)
if aY!=0{goto ae
}
af:if d==0{goto t
}
cm= *_i32(a,uint32(N))
if cm!=0{goto t
}
cn= *_i32(a,uint32(d))
co= *_i32(a,uint32(cn)+4)
m.T0[co].(func(*base.Module,int32))(m,d)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
t:af= *_i32(a,uint32(b)+76)
if af==0{goto u
}
cq=int32(*_u8(a,uint32(b)+75))
if cq&1==0{goto u
}
cr= *_i32(a,uint32(af))
cs= *_i32(a,uint32(cr)+4)
m.T0[cs].(func(*base.Module,int32))(m,af)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
u:cu= *(*int32)(unsafe.Add(a,_consts[29]))
if 0<cu{goto ag
}
aZ=0
ah:k=aZ
goto b
W: *_i32(a,uint32(b))=156
bz=Fn13850(m,b+24,0,8553833,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+24)
Fn3101(m,1,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(b)+24)
Fn11415(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
k= -1
goto b
X:bF=Fn3107(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
r=bF
goto Y
Z:P=O
goto aa
j:cB= *_i64(a,uint32(b)+80)
bS=Fn3230(m,ac,cB,ab,o,L,b+76,b+24,b+75)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS== -1{goto ai
}
if I!=0{goto v
}
if J!=0{goto v
}
aO=0
bU=int32(*_u8(a,uint32(b)+75))
if bU&1==aO{j=aO
goto w
}
v:aP=Fn3284(m,I,J,L,4)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if aP!=0{j=aP
goto w
}
d=0
goto c
ab:bR=int32(*_u8(a,uint32(r)))
if bR!=67{goto s
}
goto j
ai:d=0
goto c
w:ad=0
aQ=base.B2i32(H!=ad)&base.B2i32(K!=ad)
if aQ==ad{goto x
}
aR=i-28
Fn3088(m,b+68,b- -64,H,K,aR)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aS= *_i32(a,uint32(aR))
if aS<=0{goto x
}
Fn3101(m,aS,9382704)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
d=j
goto c
x:bY= *_i32(a,uint32(b)+88)
bZ= *_i32(a,uint32(b)+96)
b0= *_i32(a,uint32(b)+68)
b1= *_i32(a,uint32(b)+64)
ae=i-28
aT=Fn33813(m,bY,bZ,P,b0,b1,ae)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(N))=aT
if aQ!=0{goto aj
}
aV= *_i32(a,uint32(ae))
if 0<aV{goto ak
}
al:s= *_i32(a,uint32(N))
aW= *_i32(a,uint32(s))
aX= *_i32(a,uint32(b)+76)
b7=int32(*_u8(a,uint32(b)+75))
if b7==1{goto am
}
cb= *_i32(a,uint32(aW)+72)
m.T0[cb].(func(*base.Module,int32,int32))(m,s,aX)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
an:if j!=0{goto ao
}
ap:cC= *_i64(a,uint32(b)+96)
*_u32(a,uint32(i-20))=uint32(cC)
cD= *_i64(a,uint32(b)+88)
*_u32(a,uint32(i-16))=uint32(cD)
cE= *_i64(a,uint32(b)+24)
*_u32(a,uint32(i-12))=uint32(cE)
cg=Fn11471(m,P)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(i-8))=cg
d=j
goto c
ak:Fn3101(m,aV,9060780)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
d=j
goto c
aj:b3= *_i32(a,uint32(b)+68)
b4= *_i32(a,uint32(b)+64)
Fn33819(m,aT,1,b3,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aU= *_i32(a,uint32(ae))
if aU<=0{goto al
}
Fn3101(m,aU,8709606)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
d=j
goto c
am:b8= *_i32(a,uint32(aW)+68)
m.T0[b8].(func(*base.Module,int32,int32))(m,s,aX)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=0
*_u8(a,uint32(b)+75)=uint8(ca)
goto an
ao:cd= *_i32(a,uint32(s))
ce= *_i32(a,uint32(cd)+92)
m.T0[ce].(func(*base.Module,int32,int32))(m,s,j)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto ap
ac:Fn11415(m,O)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto ad
ae:Fn11415(m,aY)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto af
ag:aZ= -1
goto ah
}
func Fn3881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bc,e,g,c,ak,K,bd,k,al,L,N,am,r,be,an,ao int32
var bf,O,ap,P,bg,s,l,aq,Q,ar,t,bh,as,at,bi,au int32
var u,av,R,aw,v,bj,ax,S,bk,bl,bm,ay,az,i,h,T int32
var aA,aB,w,aC,U,aD,aE,j,aF,x,aG,aH,aI,aJ,V,W int32
var X,b,y,aK,n,aL,Y,aM,z,bn,aN,aO,bo,aP,A,aQ int32
var Z,aR,B,bp,aS,aa,bq,br,bs,aT,C,aU,ab,D,aV,ac int32
var aW,E,bt,aX,aY,bu,aZ,F,a0,ad,a1,G,bv,a2,ae,bw int32
var bx,by,bz,d,af,o,p,q,bA,a3,ag,ah,a4,H,bB,a5 int32
var a6,bC,a7,I,a8,ai,a9,J,bD,ba,bb,bE,aj,bF,f int32
bc=m.G0
e=bc-16
m.G0=e
*_i32(a,uint32(e)+12)=l2
if uint32(l3)<=uint32(l2){goto j
}
g=l2
c=l2
k:ak=int32(*_i8(a,uint32(g)))
if 0<=ak{goto l
}
az=e+12
i= *_i32(a,uint32(az))
h=int32(*_u8(a,uint32(i)))
if uint32(h)<=223{goto m
}
if uint32(h)<=239{goto n
}
j=2097151
if 244<uint32(h){b=j
goto a
}
aF=i+3
if uint32(l3)<=uint32(aF){b=j
goto a
}
x=int32(*_i8(a,uint32(i)+1))
switch h-240{case 0:goto o
default:case 4:goto p
}
if-65<x{b=j
goto a
}
g:aG=int32(*_i8(a,uint32(i)+2))
if-65<aG{b=j
goto a
}
aH=int32(*_i8(a,uint32(aF)))
if-65<aH{b=j
goto a
}
aI=6
aJ=63
V=aH
W=4
X=(h<<(uint(aI)%32)&448|x&aJ)<<12|aG&aJ<<(uint(aI)%32)
h: *_i32(a,uint32(az))=W+i
b=X|V&63
a:if b==2097151{goto q
}
if b&2095104==55296{goto r
}
if uint32(b)<=12271{goto s
}
if uint32(b)<12289{goto e
}
if uint32(b)<=64975{goto t
}
if uint32(b)<65008{goto e
}
if uint32(b)<65534{d=c
goto b
}
if uint32(b-65536)<1048576{d=c
goto b
}
e:if uint32(b-8204)<2{d=c
goto b
}
if uint32(b-8255)<2{d=c
goto b
}
bz= *_i32(a,uint32(e)+12)
o=bz
p=c
f:q=o-p
if q<=0{goto u
}
a3= *_i32(a,uint32(l0)+40)
ag= *_i32(a,uint32(l0)+36)
if uint32(a3-ag)<=uint32(q){goto v
}
a6=ag
w:if q!=0{goto x
}
y:bC= *_i32(a,uint32(l0)+36)
a7=bC+q
*_i32(a,uint32(l0)+36)=a7
I=a7
z:a8= *_i32(a,uint32(l0)+40)
if uint32(a8)<=uint32(I){goto A
}
bb=I
B:bE=0
*_u8(a,uint32(bb))=uint8(bE)
aj= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+12)=aj
bF= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aj
*_i32(a,uint32(l1)+16)=bF-aj
f=o
c:m.G0=e+16
return f
j:o=l2
p=l2
goto f
C:o=af
p=d
goto f
b:af= *_i32(a,uint32(e)+12)
if uint32(af)<uint32(l3){g=af
c=d
goto k
}
goto C
D: *_i32(a,uint32(l0)+52)=2
f=0
goto c
E: *_i32(a,uint32(l0)+52)=2
f=0
goto c
F: *_i32(a,uint32(l0)+52)=2
f=0
goto c
G: *_i32(a,uint32(l0)+52)=2
f=0
goto c
H: *_i32(a,uint32(l0)+52)=2
f=0
goto c
I: *_i32(a,uint32(l0)+52)=2
f=0
goto c
l:K=ak&255
bd=int32(*_u8(a,uint32(K)+uint32(_consts[30])))
if bd==0{goto J
}
ay=c
K: *_i32(a,uint32(e)+12)=g+1
d=ay
goto b
J:if K!=0{goto L
}
s= *_i32(a,uint32(l0)+36)
l=g-c
if 0<l{goto M
}
u=s
N:av= *_i32(a,uint32(l0)+40)
if uint32(av-u)<=3{goto O
}
S=u
P:bk=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
*_u8(a,uint32(S)+2)=uint8(bk)
bl=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(S))=uint16(bl)
bm= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bm+3
ay=g+1
goto K
L:if K!=92{o=g
p=c
goto f
}
k=g-c
if 0<k{goto Q
}
R:O=g+1
if uint32(l3)<=uint32(O){goto i
}
ap=int32(*_u8(a,uint32(O)))
if 13<uint32(ap){goto i
}
if int32(1)<<(uint(ap)%32)&13312!=0{o=g
p=g
goto f
}
i:P=Fn3879(m,l0,O,l3)
a=m.M
bg=m.ExcPending
if bg!=0{goto d
}
*_i32(a,uint32(e)+12)=P
if P!=0{d=P
goto b
}
f=0
goto c
Q:al= *_i32(a,uint32(l0)+40)
L= *_i32(a,uint32(l0)+36)
if uint32(al-L)<=uint32(k){goto S
}
ao=L
T:if k!=0{goto U
}
V:bf= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bf+k
goto R
S:N= *_i32(a,uint32(l0)+32)
am=k+(al-N)+1024
r=Fn4328(m,N,am)
a=m.M
be=m.ExcPending
if be!=0{goto d
}
if r==0{goto I
}
*_i32(a,uint32(l0)+32)=r
*_i32(a,uint32(l0)+40)=r+am
an=r+(L-N)
*_i32(a,uint32(l0)+36)=an
ao=an
goto T
d:return 0
U:base.MemoryCopy(m,ao,c,k)
goto V
M:aq= *_i32(a,uint32(l0)+40)
if uint32(aq-s)<=uint32(l){goto W
}
at=s
X:if l!=0{goto Y
}
Z:bi= *_i32(a,uint32(l0)+36)
au=bi+l
*_i32(a,uint32(l0)+36)=au
u=au
goto N
W:Q= *_i32(a,uint32(l0)+32)
ar=l+(aq-Q)+1024
t=Fn4328(m,Q,ar)
a=m.M
bh=m.ExcPending
if bh!=0{goto d
}
if t==0{goto H
}
*_i32(a,uint32(l0)+32)=t
*_i32(a,uint32(l0)+40)=t+ar
as=t+(s-Q)
*_i32(a,uint32(l0)+36)=as
at=as
goto X
Y:base.MemoryCopy(m,at,c,l)
goto Z
O:R= *_i32(a,uint32(l0)+32)
aw=av-R+1027
v=Fn4328(m,R,aw)
a=m.M
bj=m.ExcPending
if bj!=0{goto d
}
if v==0{goto G
}
*_i32(a,uint32(l0)+32)=v
*_i32(a,uint32(l0)+40)=v+aw
ax=v+(u-R)
*_i32(a,uint32(l0)+36)=ax
S=ax
goto P
m:T=2097151
if uint32(h)<194{b=T
goto a
}
aA=i+1
if uint32(l3)<=uint32(aA){b=T
goto a
}
aB=int32(*_i8(a,uint32(aA)))
if-65<aB{b=T
goto a
}
V=aB
W=2
X=h<<6&1984
goto h
n:w=2097151
aC=i+2
if uint32(l3)<=uint32(aC){b=w
goto a
}
U=int32(*_i8(a,uint32(i)+1))
if h==224{goto aa
}
if-65<U{b=w
goto a
}
ab:aD=int32(*_i8(a,uint32(aC)))
if-65<aD{b=w
goto a
}
aE=6
V=aD
W=3
X=(h<<(uint(aE)%32)&960|U&63)<<(uint(aE)%32)
goto h
aa:if 224<=uint32((U- -64)&255){goto ab
}
b=w
goto a
p:if x<= -113{goto g
}
b=j
goto a
o:if 208<=uint32((x- -64)&255){goto g
}
b=j
goto a
q:y= *_i32(a,uint32(l0)+36)
aK= *_i32(a,uint32(e)+12)
n=aK-c
if 0<n{goto ac
}
A=y
ad:aQ= *_i32(a,uint32(l0)+40)
if uint32(aQ-A)<=3{goto ae
}
aa=A
af:bq=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
*_u8(a,uint32(aa)+2)=uint8(bq)
br=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(aa))=uint16(br)
bs= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bs+3
aT=aK+1
*_i32(a,uint32(e)+12)=aT
d=aT
goto b
ac:aL= *_i32(a,uint32(l0)+40)
if uint32(aL-y)<=uint32(n){goto ag
}
aO=y
ah:if n!=0{goto ai
}
aj:bo= *_i32(a,uint32(l0)+36)
aP=bo+n
*_i32(a,uint32(l0)+36)=aP
A=aP
goto ad
ag:Y= *_i32(a,uint32(l0)+32)
aM=n+(aL-Y)+1024
z=Fn4328(m,Y,aM)
a=m.M
bn=m.ExcPending
if bn!=0{goto d
}
if z==0{goto F
}
*_i32(a,uint32(l0)+32)=z
*_i32(a,uint32(l0)+40)=z+aM
aN=z+(y-Y)
*_i32(a,uint32(l0)+36)=aN
aO=aN
goto ah
ai:base.MemoryCopy(m,aO,c,n)
goto aj
ae:Z= *_i32(a,uint32(l0)+32)
aR=aQ-Z+1027
B=Fn4328(m,Z,aR)
a=m.M
bp=m.ExcPending
if bp!=0{goto d
}
if B==0{goto E
}
*_i32(a,uint32(l0)+32)=B
*_i32(a,uint32(l0)+40)=B+aR
aS=B+(A-Z)
*_i32(a,uint32(l0)+36)=aS
aa=aS
goto af
r:C= *_i32(a,uint32(l0)+36)
aU= *_i32(a,uint32(e)+12)
ab=aU-c
if 4<=ab{goto ak
}
F=C
al:a0= *_i32(a,uint32(l0)+40)
if uint32(a0-F)<=3{goto am
}
ae=F
an:bw=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
*_u8(a,uint32(ae)+2)=uint8(bw)
bx=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(ae))=uint16(bx)
by= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=by+3
d=aU
goto b
ak:D=ab-3
aV= *_i32(a,uint32(l0)+40)
if uint32(aV-C)<=uint32(D){goto ao
}
aY=C
ap:if D!=0{goto aq
}
ar:bu= *_i32(a,uint32(l0)+36)
aZ=bu+D
*_i32(a,uint32(l0)+36)=aZ
F=aZ
goto al
ao:ac= *_i32(a,uint32(l0)+32)
aW=ab+(aV-ac)+1021
E=Fn4328(m,ac,aW)
a=m.M
bt=m.ExcPending
if bt!=0{goto d
}
if E==0{goto D
}
*_i32(a,uint32(l0)+32)=E
*_i32(a,uint32(l0)+40)=E+aW
aX=E+(C-ac)
*_i32(a,uint32(l0)+36)=aX
aY=aX
goto ap
aq:base.MemoryCopy(m,aY,c,D)
goto ar
as: *_i32(a,uint32(l0)+52)=2
f=0
goto c
am:ad= *_i32(a,uint32(l0)+32)
a1=a0-ad+1027
G=Fn4328(m,ad,a1)
a=m.M
bv=m.ExcPending
if bv!=0{goto d
}
if G==0{goto as
}
*_i32(a,uint32(l0)+32)=G
*_i32(a,uint32(l0)+40)=G+a1
a2=G+(F-ad)
*_i32(a,uint32(l0)+36)=a2
ae=a2
goto an
s:if uint32(b)<=8191{goto at
}
if uint32(b)<8304{goto e
}
if uint32(b-11264)<4294964624{d=c
goto b
}
goto e
at:if 894<uint32(b){d=c
goto b
}
if uint32(b-248)<645{d=c
goto b
}
goto e
t:if uint32(b-63744)<4294960896{d=c
goto b
}
goto e
au: *_i32(a,uint32(l0)+52)=2
f=0
goto c
av: *_i32(a,uint32(l0)+52)=2
f=0
goto c
u:bA= *_i32(a,uint32(l0)+36)
I=bA
goto z
v:ah= *_i32(a,uint32(l0)+32)
a4=q+(a3-ah)+1024
H=Fn4328(m,ah,a4)
a=m.M
bB=m.ExcPending
if bB!=0{goto d
}
if H==0{goto av
}
*_i32(a,uint32(l0)+32)=H
*_i32(a,uint32(l0)+40)=H+a4
a5=H+(ag-ah)
*_i32(a,uint32(l0)+36)=a5
a6=a5
goto w
x:base.MemoryCopy(m,a6,p,q)
goto y
A:ai= *_i32(a,uint32(l0)+32)
a9=a8-ai+1024
J=Fn4328(m,ai,a9)
a=m.M
bD=m.ExcPending
if bD!=0{goto d
}
if J==0{goto au
}
*_i32(a,uint32(l0)+32)=J
*_i32(a,uint32(l0)+40)=J+a9
ba=J+(I-ai)
*_i32(a,uint32(l0)+36)=ba
bb=ba
goto B
}
func Fn4413(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,ax,ay,az,b,x,L,aA,y,aB,aC,N,O,aD,k,z int32
var aE,P,aF,aG,Q,R,S,A,T,U,V,aH,B,C,D,E int32
var aI,aJ,l,aK,aL,c,aM,r,aN,W,e,X,s,aO,t,aP int32
var Y,aQ,aR,aS,aT,u,Z,aa,aU,aV,ab,aW,ac,d,aX,ad int32
var aY,aZ,a0,n,F,a1,a2,o,v,ae,a3,a4,af,a5,a6,a7 int32
var ag,ah,a8,p,a9,ba,i,bb,ai,bc,bd,be,f,aj,bf,bg int32
var bh,bi,bj,G,w,bk,ak,al,bl,am,an,ao,H,bm,g,ap int32
var bn,bo,aq,bp,bq,br,bs,bt,q,bu,h,ar,bv,bw,bx,by int32
var bz,I,as,J,bA,at,bB,au,K,bC,av,bD,aw int64
_=a8
j=0
ax=m.G0
ay=m.G4
if ax-ay<65536{goto m
}
az=m.G0
b=az-576
m.G0=b
*_i64(a,uint32(b)+568)=1
x= *_i32(a,uint32(l0)+28)
if uint32(x-4)<=4294967292{goto n
}
y=l0+48
aB=int32(*_u8(a,uint32(l0)+56))
if aB==6{goto o
}
N=1
O=Fn11520(m,y,N)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if O!=0{k=O
goto e
}
B=9
C=y
D=N
E=4
f:Fn11503(m,B,D,0,E,C)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:m.G0=b+576
return
m:base.Wasm_trap_unreachable()
for{}
c:I= *_i64(a,uint32(b)+568)
if I<=0{goto p
}
if 1073741824<=uint64(I){goto q
}
as=int64(*_u32(a,uint32(k)+16))
if uint64(as)<uint64(I){goto r
}
s:c=Fn4414(m,l,3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if c==0{goto b
}
r= *_i32(a,uint32(k)+16)
if r==0{goto t
}
aN= *_i32(a,uint32(c)+20)
W=k+20
*_i32(a,uint32(b)+564)=W
e=r+W
X=aN&7
if X!=0{goto u
}
ac= *_i32(a,uint32(c)+16)
at= *_i64(a,uint32(b)+568)
bB=base.I64_div_s(at+base.I64_extend_i32_u(r)-1,at)
d=Fn13258(m,base.I32_wrap_i64(bB))
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if ac!=0{goto v
}
if d==0{goto w
}
af=1
a5=Fn13262(m,d,af,af)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5== -1{goto x
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
ag= *_i32(a,uint32(k)+16)
*_i32(a,uint32(b)+44)=ag
ah=0
*_i32(a,uint32(b)+40)=ah
if ag==ah{goto b
}
a8=base.B2i32(c!=23248256)
p=0
y:a9= *(*int32)(unsafe.Add(a,_consts[7]))
if a9!=0{goto b
}
ba= *_i32(a,uint32(c)+32)
i=m.T0[ba].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+564,b+44,b+48,128,b+40)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if p!=0{goto z
}
G=0
A:if uint32(i)<=uint32(G){goto B
}
w=G
C:bk= *(*int32)(unsafe.Add(a,_consts[7]))
if bk!=0{goto b
}
*_i64(a,uint32(b)+20)=0
bD= *(*int64)(unsafe.Add(a,_consts[33]))
ak= *_i32(a,uint32(b)+568)
al=Fn11462(m,ak+21)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i64(a,uint32(b)+28)=base.I64_rotl(bD,int64(32))
*_i32(a,uint32(b)+36)=al
am=al+20
*_i32(a,uint32(b)+12)=am
*_i32(a,uint32(b)+16)=am+ak
an=b+48+w<<2
ao= *_i32(a,uint32(c)+36)
aw= *_i64(a,uint32(b)+568)
H=i-w
if base.I64_extend_i32_u(H)<aw{goto D
}
m.T0[ao].(func(*base.Module,int32,int32,int32,int32))(m,an,base.I32_wrap_i64(aw),b+12,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
g= *_i32(a,uint32(b)+36)
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
ap= *_i32(a,uint32(b)+12)
*_i32(a,uint32(g)+16)=ap-g-20
bn= *_i32(a,uint32(b)+568)
bo=0
*_u8(a,uint32(ap))=uint8(bo)
aq=w+bn
if c!=23248256{goto g
}
bp= *_i32(a,uint32(b)+32)
if bp==4{goto g
}
bq= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=bq|512
g:Fn11570(m,l1,g)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if uint32(aq)<uint32(i){w=aq
goto C
}
q=0
d:bu= *_i32(a,uint32(b)+44)
if bu!=0{p=q
goto y
}
if q==0{goto b
}
h= *_i32(a,uint32(b)+36)
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
ar= *_i32(a,uint32(b)+12)
*_i32(a,uint32(h)+16)=ar-h-20
bv=0
*_u8(a,uint32(ar))=uint8(bv)
if c!=23248256{goto h
}
bw= *_i32(a,uint32(b)+32)
if bw==4{goto h
}
bx= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=bx|512
h:Fn11570(m,l1,h)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
E:aJ= *_i32(a,uint32(A))
l=aJ
goto c
i:if x!=3{l=j
goto c
}
A=l0+80
T=int32(*_u8(a,uint32(l0)+88))
if T==6{goto E
}
if T==1{l=j
goto c
}
U=3
V=Fn11520(m,A,U)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if V!=0{l=V
goto c
}
B=9
C=A
D=U
E=5
goto f
j:B=Q
C=R
D=S
E=0
goto f
n:L=1
Fn11502(m,L,3)
a=m.M
aA=m.ExcPending
if aA==0{Q=L
R=j
S=j
goto j
}
a:return
e:if x==1{l=j
goto c
}
z=l0- -64
aE=int32(*_u8(a,uint32(l0)+72))
if aE==4{goto F
}
P=2
aF=Fn11526(m,z,b+568,P)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto i
}
Q=9
R=z
S=P
goto j
o:aC= *_i32(a,uint32(y))
k=aC
goto e
F:bz= *_i64(a,uint32(z))
*_i64(a,uint32(b)+568)=bz
goto i
p:Fn11511(m,2,9435437,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
q:Fn11511(m,2,8959646,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
r: *_i64(a,uint32(b)+568)=as
goto s
t: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
u:J= *_i64(a,uint32(b)+568)
s=X*base.I32_wrap_i64(J)
aO=base.I32_div_u_s(r,s)
bA=base.I64_div_s(J+base.I64_extend_i32_u(aO)-1,J)
t=Fn13258(m,base.I32_wrap_i64(bA))
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if t==0{goto G
}
Y=1
aQ=Fn13262(m,t,Y,Y)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ== -1{goto H
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=t
aT= *_i32(a,uint32(b)+564)
u=aT
I:if uint32(e)<=uint32(u){goto b
}
Z=e-u
if uint32(s)<uint32(Z){goto J
}
aa=Z
K:Fn11572(m,l1,u,aa)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b)+564)
ab=aV+s
*_i32(a,uint32(b)+564)=ab
aW= *(*int32)(unsafe.Add(a,_consts[7]))
if aW==0{u=ab
goto I
}
goto b
G: *_i32(a,uint32(l1)+8)=1
goto b
H:Fn11415(m,t)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
J:aa=s
goto K
v:if d==0{goto L
}
ad=1
aY=Fn13262(m,d,ad,ad)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY== -1{goto M
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
N:n= *_i32(a,uint32(b)+564)
if uint32(e)<=uint32(n){goto b
}
au= *_i64(a,uint32(b)+568)
if au<=0{v=n
goto k
}
F=n
K=1
O:a1=int32(*_u8(a,uint32(F)))
a2=int32(*_u8(a,uint32(ac+a1)))
o=F+a2
*_i32(a,uint32(b)+564)=o
if au<=K{v=o
goto k
}
if uint32(o)<uint32(e){F=o
K=K+1
goto O
}
v=o
k:if uint32(e)<uint32(v){goto P
}
ae=v
Q:Fn11572(m,l1,n,ae-n)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[7]))
if a4==0{goto N
}
goto b
L: *_i32(a,uint32(l1)+8)=1
goto b
M:Fn11415(m,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
P: *_i32(a,uint32(b)+564)=e
ae=e
goto Q
w: *_i32(a,uint32(l1)+8)=1
goto b
x:Fn11415(m,d)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
z:ai= *_i32(a,uint32(c)+36)
bC= *_i64(a,uint32(b)+568)
av=bC-base.I64_extend_i32_u(p)
if base.I64_extend_i32_u(i)<av{goto R
}
m.T0[ai].(func(*base.Module,int32,int32,int32,int32))(m,b+48,base.I32_wrap_i64(av),b+12,1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
f= *_i32(a,uint32(b)+36)
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
aj= *_i32(a,uint32(b)+12)
*_i32(a,uint32(f)+16)=aj-f-20
bf= *_i32(a,uint32(b)+568)
bg=0
*_u8(a,uint32(aj))=uint8(bg)
if c!=23248256{goto l
}
bh= *_i32(a,uint32(b)+32)
if bh==4{goto l
}
bi= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bi|512
l:Fn11570(m,l1,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
G=bf-p
goto A
R:bc= *_i32(a,uint32(b)+44)
m.T0[ai].(func(*base.Module,int32,int32,int32,int32))(m,b+48,i,b+12,base.B2i32(bc==0))
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
q=i+p
goto d
B:q=0
goto d
D:bs= *_i32(a,uint32(b)+44)
m.T0[ao].(func(*base.Module,int32,int32,int32,int32))(m,an,H,b+12,base.B2i32(bs==0))
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
q=H
goto d
}
func Fn4460(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,aP,aQ,aR,b,ad,aS,H,aT,aU,ae,af,aV,I,ag,ah int32
var aW,aX,J,ai,aj,ak,aY,z,A,B,C,aZ,a0,D,q,a1 int32
var r,a2,K,E,L,a3,N,al,s,a4,a5,a6,am,an,t,O int32
var n,a7,a8,a9,ba,ao,ap,F,d,j,k,bb,aq,e,u,l int32
var ar,as,P,Q,R,at,S,au,av,aw,v,bc,T,bd,be,ax int32
var ay,bf,az,aA,aB,U,aC,aD,bg,c,G,h,aE,V,W,bh int32
var aF,aG,aH,w,bi,X,bj,bk,aI,aJ,bl,aK,g,f,Y,aL int32
var x,bm,Z,aM,aa,ab,o,p,bn,bo,aN,bp,bq,br,i,ac int32
var bs,bt,bu,bv,aO,bw int32
var bx int64
y=0
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto o
}
aR=m.G0
b=aR-1072
m.G0=b
ad= *_i32(a,uint32(l0)+28)
if ad&-2!=2{goto p
}
H=l0+48
aT=int32(*_u8(a,uint32(l0)+56))
if aT==6{goto q
}
ae=1
af=Fn11520(m,H,ae)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if af!=0{I=af
goto h
}
z=H
A=9
B=ae
C=4
e:Fn11503(m,A,B,0,C,z)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
f:m.G0=b+1072
return
o:base.Wasm_trap_unreachable()
for{}
d:q=Fn4414(m,D,3)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if q==0{goto f
}
r=Fn4459(m,aX,b+4)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if r==0{goto f
}
K= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+44)=0
*_i32(a,uint32(b)+40)=I+20
E= *_i32(a,uint32(I)+16)
*_i32(a,uint32(b)+36)=E
*_i64(a,uint32(b)+16)=0
bx= *(*int64)(unsafe.Add(a,_consts[33]))
L=Fn11462(m,E+21)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
*_i64(a,uint32(b)+24)=base.I64_rotl(bx,int64(32))
*_i32(a,uint32(b)+32)=L
N=L+20
*_i32(a,uint32(b)+8)=N
*_i32(a,uint32(b)+12)=N+E
if E!=0{goto r
}
i=L
ac=N
s: *_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
*_i32(a,uint32(i)+16)=ac-i-20
bs=0
*_u8(a,uint32(ac))=uint8(bs)
if q!=23248256{goto i
}
bt= *_i32(a,uint32(b)+28)
if bt==4{goto i
}
bu= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=bu|512
i: *_i32(a,uint32(l1))=i
bv= *_i32(a,uint32(i)+4)
if bv&64!=0{goto t
}
aO=262
u: *_i32(a,uint32(l1)+8)=aO
Fn11415(m,r)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
goto f
v:a0= *_i32(a,uint32(J))
D=a0
goto d
p:Fn11502(m,2,3)
a=m.M
aS=m.ExcPending
if aS==0{z=y
A=1
B=y
C=0
goto e
}
b:return
h:ag=l0- -64
ah=9
aW=int32(*_u8(a,uint32(l0)+72))
if aW!=7{goto w
}
aX= *_i32(a,uint32(ag))
if ad==2{D=y
goto d
}
J=l0+80
ai=int32(*_u8(a,uint32(l0)+88))
if ai==6{goto v
}
if ai==1{D=y
goto d
}
aj=3
ak=Fn11520(m,J,aj)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if ak!=0{D=ak
goto d
}
z=J
A=ah
B=aj
C=5
goto e
q:aU= *_i32(a,uint32(H))
I=aU
goto h
w:z=ag
A=ah
B=2
C=6
goto e
r:al=r+K<<2
s=0
x:a4= *_i32(a,uint32(q)+32)
a5=m.T0[a4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+40,b+36,b+560+s<<2,127-s,b+44)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
am=a5+s
an=am<<2
t=an+(b+560)
*_i32(a,uint32(t))=38
if s!=0{goto y
}
O= -4
z:n=O+4
a7= *_i32(a,uint32(O+b+564))
if a7!=38{O=n
goto z
}
if an==n{goto A
}
if n!=0{goto B
}
C:ao=n
ap=b+560+n
D:F= *_i32(a,uint32(b)+36)
d=ap
j=ao
E:k=b+48+j
bb= *_i32(a,uint32(d)+4)
if bb==35{goto F
}
ay=d+4
if ay!=t{goto j
}
if F==0{goto j
}
*_i32(a,uint32(b)+560)=38
o=1
p=j
c:bn= *_i32(a,uint32(q)+36)
m.T0[bn].(func(*base.Module,int32,int32,int32,int32))(m,b+48,p>>2,b+8,base.B2i32(F==0))
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
aN=o
G:bp= *_i32(a,uint32(b)+36)
if bp!=0{s=aN
goto x
}
bq= *_i32(a,uint32(b)+8)
br= *_i32(a,uint32(b)+32)
i=br
ac=bq
goto s
y:ao=0
ap=b+560
goto D
A:a8= *_i32(a,uint32(b)+36)
a9= *_i32(a,uint32(q)+36)
m.T0[a9].(func(*base.Module,int32,int32,int32,int32))(m,b+560,am,b+8,base.B2i32(a8==0))
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
aN=0
goto G
B:base.MemoryCopy(m,b+48,b+560,n)
goto C
H:o=0
p=ab
goto c
a:Y= -4
I:aL=4
x=Y+aL
bm= *_i32(a,uint32(Y+f+aL))
if bm!=38{Y=x
goto I
}
Z=g+j
aM=f+x
if uint32(aM)<=uint32(f){goto J
}
if x!=0{goto K
}
L:aa=aM
ab=Z+x
M:if uint32(aa)<uint32(t){d=aa
j=ab
goto E
}
goto H
N:aB=8
if uint32(aq-48)<=9{goto O
}
c=aB
P:G=c>>2
h=c+d
if h!=t{goto g
}
if F==0{goto g
}
if 13<=G{goto g
}
if c==0{o=G
p=j
goto c
}
base.MemoryCopy(m,b+560,d,c)
o=G
p=j
goto c
Q:if e==0{g=e
f=l
goto a
}
base.MemoryCopy(m,k,d,e)
g=e
f=l
goto a
k:g=4
f=aA
goto a
R: *_i32(a,uint32(k))=T
bf= *_i32(a,uint32(l))
if bf==59{goto S
}
az=0
T:aA=d+az+e
goto k
F:aq= *_i32(a,uint32(d)+8)
if aq!=120{goto N
}
e=12
u=3
U:l=e+d
ar= *_i32(a,uint32(l))
if uint32(ar-48)<10{goto l
}
switch ar-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto l
default:}
if l!=t{goto m
}
if F==0{goto m
}
if uint32(e)<48{goto V
}
m:if uint32(u-12)<4294967288{goto Q
}
as=0
if 13<=uint32(e){goto W
}
aw=as
X:if K!=0{goto Y
}
Z:if e==0{g=e
f=l
goto a
}
base.MemoryCopy(m,k,d,e)
g=e
f=l
goto a
l:e=e+4
u=u+1
goto U
V:if e==0{o=u
p=j
goto c
}
base.MemoryCopy(m,b+560,d,e)
o=u
p=j
goto c
W:P=d+12
Q=as
aa:R= *_i32(a,uint32(P))
if uint32(R)<=57{S=Q<<4-48
goto n
}
at=Q<<4
if 97<=uint32(R){S=at-87
goto n
}
S=at-55
n:au=S+R
av=P+4
if uint32(av)<uint32(l){P=av
Q=au
goto aa
}
aw=au
goto X
Y:v=r
ab:bc= *_i32(a,uint32(v+8))
T=aw-bc
bd= *_i32(a,uint32(v))
if uint32(bd)<=uint32(T){goto ac
}
ad:ax=v+16
if uint32(ax)<uint32(al){v=ax
goto ab
}
goto Z
ac:be= *_i32(a,uint32(v+4))
if uint32(T)<=uint32(be){goto R
}
goto ad
j: *_i32(a,uint32(k))=38
aA=ay
goto k
S:az=4
goto T
O:U=aB
ae:aC=4
aD=U+aC
bg= *_i32(a,uint32(U+d+aC))
if uint32(bg-48)<10{U=aD
goto ae
}
c=aD
goto P
g:if 4294967286<=uint32(G-13){goto af
}
if c==0{g=c
f=h
goto a
}
base.MemoryCopy(m,k,d,c)
g=c
f=h
goto a
af:aE=0
if 9<=c{goto ag
}
aH=aE
ah:if K!=0{goto ai
}
aj:if c==0{g=c
f=h
goto a
}
base.MemoryCopy(m,k,d,c)
g=c
f=h
goto a
ag:V=d+8
W=aE
ak:if 429496730<=uint32(W){goto al
}
bh= *_i32(a,uint32(V))
aF=bh+W*10-48
aG=V+4
if uint32(aG)<uint32(h){V=aG
W=aF
goto ak
}
aH=aF
goto ah
al:if c==0{g=c
f=h
goto a
}
base.MemoryCopy(m,k,d,c)
g=c
f=h
goto a
am: *_i32(a,uint32(k))=X
aJ=4
bl= *_i32(a,uint32(h))
if bl==59{goto an
}
aK=0
ao:g=aJ
f=h+aK
goto a
ai:w=r
ap:bi= *_i32(a,uint32(w+8))
X=aH-bi
bj= *_i32(a,uint32(w))
if uint32(bj)<=uint32(X){goto aq
}
ar:aI=w+16
if uint32(aI)<uint32(al){w=aI
goto ap
}
goto aj
aq:bk= *_i32(a,uint32(w+4))
if uint32(X)<=uint32(bk){goto am
}
goto ar
an:aK=aJ
goto ao
J:aa=f
ab=Z
goto M
K:base.MemoryCopy(m,b+48+Z,f,x)
goto L
t:aO=6
goto u
}
func Fn4816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,a9,b,f,U,ba,A,bb,bc,V,W,bd,be,B,bf,bg int32
var X,Y,bh,k,C,bi,bj,Z,aa,bk,l,D,bl,ab,bm,bn int32
var E,bo,ac,bp,bq,F,br,ad,bs,bt,G,H,ae,af,ag,ah int32
var ai,aj,ak,al,am,bu,n,I,bv,an,bw,bx,J,by,ao,bz int32
var bA,K,bB,ap,bC,bD,aq,ar,as,c,e,L,g,N,at,bE int32
var bF,au,O,av,aw,ax,s,ay,az,bG,q,bH,bI,P,bJ,bK int32
var aA,bL,bM,o,Q,aB,aC,R,bN,aD,aE,bO,h,aF,bP,aG int32
var t,aH,aI,aJ,aK,bQ,bR,bS,bT,u,bU,bV,bW,bX,aL,aM int32
var p,bY,bZ,v,aN,aO,b0,b1,b2,b3,w,b4,b5,b6,b7,i int32
var aP,b8,aQ,aR,b9,ca,j,aS,aT,S,aU,cb,T,x,y,z int32
var aV,aW,aX,aY,cc int32
var aZ,cd,ce,cf,cg,ch,ci,cj,r,ck,a0,cl,a1,a2,a3,a4 int64
var a5,a6,a7,a8 int64
d=0
aZ=0
a9=m.G0
b=a9-48
m.G0=b
*_i64(a,uint32(b)+32)=1
*_i64(a,uint32(b)+24)=aZ
*_i64(a,uint32(b)+16)=aZ
*_i64(a,uint32(b)+8)= -1
f= *_i32(a,uint32(l0)+28)
if l2==d{goto s
}
if uint32(f-6)<=4294967291{goto t
}
B=l0+48
bf=int32(*_u8(a,uint32(l0)+56))
if bf==6{goto u
}
X=1
Y=Fn11520(m,B,X)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if Y==0{ae=B
af=X
goto j
}
k=Y
v:C=l0- -64
bi=int32(*_u8(a,uint32(l0)+72))
if bi==6{goto w
}
Z=2
aa=Fn11520(m,C,Z)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if aa==0{ae=C
af=Z
goto j
}
l=aa
x:if f==2{c=l
e=k
goto b
}
D=l0+80
bl=int32(*_u8(a,uint32(l0)+88))
if bl==4{goto y
}
ab=3
bm=Fn11526(m,D,b+32,ab)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{G=D
H=ab
goto k
}
z:if uint32(f)<4{c=l
e=k
goto b
}
E=l0+96
bo=int32(*_u8(a,uint32(l0)+104))
if bo==4{goto A
}
ac=4
bp=Fn11526(m,E,b+16,ac)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{G=E
H=ac
goto k
}
B:if f!=5{c=l
e=k
goto b
}
F=l0+112
br=int32(*_u8(a,uint32(l0)+120))
if br==4{aq=F
ar=l
as=k
goto l
}
ad=5
bs=Fn11526(m,F,b+24,ad)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{c=l
e=k
goto b
}
G=F
H=ad
k:ag=G
ah=H
ai=0
C:aj=ai
ak=ag
al=ah
am=9
D:Fn11503(m,am,al,0,aj,ak)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
c:m.G0=b+48
return
m:Fn11503(m,aV,aX,0,aY,aW)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto c
f:aV=9
aW=x
aX=y
aY=z
goto m
b:L= *_i32(a,uint32(l0)+16)
g=L-16
N= *_i32(a,uint32(g))
if N==0{goto E
}
if N==0{goto F
}
bF= *_i32(a,uint32(N)+104)
au=bF
G:O=L-8
*_i64(a,uint32(O))=0
av= *_i32(a,uint32(c)+16)
if av==0{goto e
}
aw=250
ax= *_i32(a,uint32(g))
s=b+44
if ax==0{goto H
}
if s!=0{goto I
}
J:az= *_i32(a,uint32(ax)+544)
if az==0{goto K
}
bG=Fn1794(m,az)
a=m.M
q=bG
h:bH= *_i32(a,uint32(b)+44)
if bH!=0{P=aw
goto n
}
if q==0{P=aw
goto n
}
bI=Fn37997(m,q)
a=m.M
P=250-bI
n:if uint32(P)<uint32(av){goto e
}
bJ= *_i32(a,uint32(g))
ci=Fn36448(m,bJ,18)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if ci==0{goto L
}
aE= *_i32(a,uint32(c)+16)
bO=Fn37982(m,c+20,10,aE)
a=m.M
if bO==0{h=aE
goto g
}
e: *_i32(a,uint32(O))=33
*_i32(a,uint32(l1)+8)=2
goto c
l:ch= *_i64(a,uint32(aq))
*_i64(a,uint32(b)+24)=ch
c=ar
e=as
goto b
o:if f==1{c=n
e=d
goto b
}
I=l0- -64
bv=int32(*_u8(a,uint32(l0)+72))
if bv==4{goto M
}
an=2
bw=Fn11526(m,I,b+32,an)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{x=I
y=an
z=d
goto f
}
N:if uint32(f)<3{c=n
e=d
goto b
}
J=l0+80
by=int32(*_u8(a,uint32(l0)+88))
if by==4{goto O
}
ao=3
bz=Fn11526(m,J,b+16,ao)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{x=J
y=ao
z=d
goto f
}
P:if f!=4{c=n
e=d
goto b
}
K=l0+96
bB=int32(*_u8(a,uint32(l0)+104))
if bB==4{aq=K
ar=n
as=d
goto l
}
ap=4
bC=Fn11526(m,K,b+24,ap)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC!=0{c=n
e=d
goto b
}
x=K
y=ap
z=d
goto f
s:if uint32(f-5)<=4294967291{goto Q
}
A=l0+48
bb=int32(*_u8(a,uint32(l0)+56))
if bb==6{goto R
}
V=1
W=Fn11520(m,A,V)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if W!=0{n=W
goto o
}
x=A
y=V
z=4
goto f
Q:U=1
Fn11502(m,U,4)
a=m.M
ba=m.ExcPending
if ba==0{aV=U
aW=d
aX=d
aY=d
goto m
}
a:return
R:bc= *_i32(a,uint32(A))
n=bc
goto o
t:Fn11502(m,2,5)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
aj=0
ak=d
al=d
am=1
goto D
j:ag=ae
ah=af
ai=4
goto C
u:bg= *_i32(a,uint32(B))
k=bg
goto v
w:bj= *_i32(a,uint32(C))
l=bj
goto x
y:cd= *_i64(a,uint32(D))
*_i64(a,uint32(b)+32)=cd
goto z
A:ce= *_i64(a,uint32(E))
*_i64(a,uint32(b)+16)=ce
goto B
M:cf= *_i64(a,uint32(I))
*_i64(a,uint32(b)+32)=cf
goto N
O:cg= *_i64(a,uint32(J))
*_i64(a,uint32(b)+16)=cg
goto P
E:at=0
Fn13876(m,at,9058008,at)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto c
F:au=0
goto G
g:r= *_i64(a,uint32(b)+32)
if r<0{goto S
}
if l2!=0{goto T
}
aG=3
U:if f<aG{goto V
}
aL=20
aM=e+aL
p=c+aL
ck= *_i64(a,uint32(au)+32)
a0=ck+1
W:bY= *_i32(a,uint32(g))
cl=Fn36448(m,bY,18)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if cl!=0{goto X
}
aR=0
Fn10898(m,aR,2,8787669,aR)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
p:h=0
goto g
Y:q=ay
goto h
H:ay=0
if s==ay{goto Y
}
*_i32(a,uint32(s))=38
q=0
goto h
I: *_i32(a,uint32(s))=0
goto J
K:q=0
goto h
L:aA=c+20
bL= *_i32(a,uint32(g))
cj=Fn36448(m,bL,13)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
o= *_i32(a,uint32(c)+16)
if cj!=0{goto Z
}
if o==0{goto p
}
Q=0
aa:aB=int32(*_i8(a,uint32(Q+aA)))
if aB==32{goto e
}
if 4294967291<=uint32(aB-14){goto e
}
aC=Q+1
if aC!=o{Q=aC
goto aa
}
h=o
goto g
ab:R=0
ac:bN=int32(*_i8(a,uint32(R+aA)))
if 94<=uint32(bN-33){goto e
}
aD=R+1
if aD!=o{R=aD
goto ac
}
h=o
goto g
Z:if o!=0{goto ab
}
goto p
S:aF=0
Fn10898(m,aF,2,8883977,aF)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
d:aS=L-4
*_i32(a,uint32(aS))=0
*_i32(a,uint32(O))=j
switch j{case 0,15,21,22,24,32:goto ad
default:}
aT= *_i32(a,uint32(g))
S=0
if aT==S{T=S
goto q
}
aU= *_i32(a,uint32(aT)+540)
if aU==0{T=S
goto q
}
cb= *_i32(a,uint32(aU)+24)
T=cb
q: *_i32(a,uint32(aS))=T
*_i32(a,uint32(l1)+8)=2
goto c
T:aG=4
goto U
V:t= *_i32(a,uint32(g))
if l2!=0{goto ae
}
u=c+20
if l3!=0{goto af
}
bW=Fn36439(m,t,u,h,u,h,r,b+8)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
j=bW
goto d
ae:aH=20
aI=c+aH
aJ=e+aH
aK= *_i32(a,uint32(e)+16)
if l3!=0{goto ag
}
bS=Fn36439(m,t,aJ,aK,aI,h,r,b+8)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
j=bS
goto d
ag:bQ=Fn36438(m,t,aJ,aK,aI,h,r,b+8)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
j=bQ
goto d
af:bU=Fn36438(m,t,u,h,u,h,r,b+8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
j=bU
goto d
ah:j=i
goto d
r:a7=a0-1
if 0<a7{a0=a7
goto W
}
goto ah
ai:if base.I32_wrap_i64(int64(base.Ui64(int64(4318068737))>>(uint(base.I64_extend_i32_u(i))%64)))&1==0{goto r
}
ca=int32(*_u8(a,uint32(i)+uint32(_consts[34])))
j=ca
goto d
X:v= *_i32(a,uint32(g))
if l2!=0{goto aj
}
w= *_i32(a,uint32(c)+16)
a4= *_i64(a,uint32(b)+24)
a5= *_i64(a,uint32(b)+16)
a6= *_i64(a,uint32(b)+32)
if l3!=0{goto ak
}
b6=Fn36442(m,6,v,p,w,p,w,a6,a5,a4,b+8)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
i=b6
i:aP= *_i32(a,uint32(g))
if aP==0{goto al
}
b8= *_i32(a,uint32(aP)+36)
aQ=b8
am:if aQ==0{j=i
goto d
}
if uint32(i)<33{goto ai
}
goto r
aj:aN= *_i32(a,uint32(c)+16)
aO= *_i32(a,uint32(e)+16)
a1= *_i64(a,uint32(b)+24)
a2= *_i64(a,uint32(b)+16)
a3= *_i64(a,uint32(b)+32)
if l3!=0{goto an
}
b2=Fn36442(m,6,v,aM,aO,p,aN,a3,a2,a1,b+8)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
i=b2
goto i
an:b0=Fn36442(m,5,v,aM,aO,p,aN,a3,a2,a1,b+8)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
i=b0
goto i
ak:b4=Fn36442(m,5,v,p,w,p,w,a6,a5,a4,b+8)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
i=b4
goto i
al:aQ=0
goto am
ad:a8= *_i64(a,uint32(b)+8)
if a8!= -1{*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=a8
goto c
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn5265(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,aV,b,aW,aX,aY,aZ,a0,a1,N,O,P,Q,R,a2,a3 int32
var a4,a5,a6,a7,a8,a9,S,T,t,U,V,W,X,ba,bb,bc int32
var bd,be,u,v,Y,bf,Z,d,bg,bh,bi,aa,w,x,ab,bj int32
var bk,ac,ad,ae,bl,y,j,af,ag,ah,bm,ai,bn,aj,bo,z int32
var ak,bp,A,bq,br,bs,bt,bu,al,bv,bw,bx,am,by,bz,bA int32
var B,bB,C,an,ao,k,ap,aq,bC,ar,bD,bE,bF,as,bG,bH int32
var at,bI,bJ,bK,D,bL,au,av,l,bM,aw,bN,bO,bP,bQ,bR int32
var bS,bT,bU,bV,c,bW,bX,h,g,ax,ay,az,n,aA,o,p int32
var bY,aB,bZ,b0,b1,E,aC,aD,F,G,aE,b2,aF,aG,H,aH int32
var aI,aJ,aK,aL,e,q,aM,b3,aN,b4,b5,r,b6,aO,b7,b8 int32
var I,aP,aQ,s,aR,b9,aS,ca,cb,J,cc,cd,aT,ce,cf,cg int32
var ch,ci,cj,ck,cl,cm,K,L,cn,aU,co,cp,cq,cr,f int32
_,_=bb,bV
i=0
aV=m.G0
b=aV-400
m.G0=b
aW=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if aW!=1{f=i
goto b
}
aX= *(*int32)(unsafe.Add(a,_consts[36]))
aY=int32(*_u8(a,uint32(aX)+113))
if aY==1{goto i
}
j:if l3==0{goto c
}
if l4==0{goto c
}
S= *_i32(a,uint32(l1)+312)
T= *_i32(a,uint32(l1)+316)
if S==0-T{goto c
}
t=l3
U=i
V=S
W=T
k:X= *_i32(a,uint32(t))
if X!=0{goto l
}
u=V
v=W
m:Y=U+1
if uint32(Y)<uint32(u+v){t=t+4
U=Y
V=u
W=v
goto k
}
c:Fn5224(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Z= *_i32(a,uint32(l1)+220)
if Z!=0{goto n
}
o:Fn5225(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
base.MemoryFill(m,b+40,int32(0),int32(360))
bw= *_i32(a,uint32(l1)+312)
bx= *_i32(a,uint32(l1)+316)
am=(bw+bx)<<2&-8+32
*_i32(a,uint32(b)+360)=am
if l4!=0{goto p
}
q: *(*int32)(unsafe.Add(a,_consts[37]))=b+40
Fn5194(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[38]))
B= *(*int32)(unsafe.Add(a,_consts[37]))
bB= *_i32(a,uint32(B)+320)
C= *(*int32)(unsafe.Add(a,_consts[39]))
an=bB+(C<<2+4)&-8
*_i32(a,uint32(B)+320)=an
if C!=0{goto r
}
s:l= *_i32(a,uint32(b)+360)
Fn13316(m,27990280)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aw=Fn5217(m,l)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=aw
if aw==0{goto t
}
bQ= *(*int32)(unsafe.Add(a,_consts[36]))
bR= *_i32(a,uint32(bQ)+68)
Fn13885(m,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn5202(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if l!=0{goto u
}
v:bV=27990356
c= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(c)+8)=l2
bW= *_i32(a,uint32(l1)+312)
bX= *_i32(a,uint32(l1)+316)
h=bW+bX
g=c+h<<2&-8+32
*(*int32)(unsafe.Add(a,_consts[40]))=g
if h==0{goto f
}
ax=3
ay=h&ax
az=0
if uint32(ax)<=uint32(h-1){goto w
}
aC=az
x:aD=aC<<2
F=l3+aD
G=aD+c+28
aE=ay
y:b2= *_i32(a,uint32(F))
*_i32(a,uint32(G))=b2
aF=4
aG=aE-1
if aG!=0{F=F+aF
G=G+aF
aE=aG
goto y
}
f:if l4==0{goto g
}
H= *_i32(a,uint32(l4)+24)
if H==0{goto g
}
*_i32(a,uint32(c)+12)=g
*_i32(a,uint32(c)+16)=H
aH= *_i32(a,uint32(l4)+20)
if aH==0{goto d
}
aI= *_i32(a,uint32(l4)+16)
aJ=134217727
aK=aH+aJ
aL=aK&aJ
if aL==0{goto z
}
e=aI
q=0
aM=(aL+1)&268435454
A:b3=int32(*_u8(a,uint32(e+8)))
if b3!=0{goto B
}
r=q
C:b6=int32(*_u8(a,uint32(e+40)))
if b6!=0{goto D
}
I=r
E:aP=e- -64
aQ=aM-2
if aQ!=0{e=aP
q=I
aM=aQ
goto A
}
if aK&1!=0{goto d
}
s=aP
aR=I
F:b9=int32(*_u8(a,uint32(s)+8))
if b9==0{goto d
}
aS=g+aR<<3
ca= *_i32(a,uint32(s))
*_i32(a,uint32(aS)+4)=ca
cb= *_i32(a,uint32(s)+24)
*_i32(a,uint32(aS))=cb
d: *(*int32)(unsafe.Add(a,_consts[40]))=g+H<<3
g:J=Fn5206(m,l0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(c)+4)=J
Fn5214(m,J)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(c)+20)=aT
ce= *(*int32)(unsafe.Add(a,_consts[38]))
cf=Fn5215(m,aT,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(c)+24)=cf
ch= *_i32(a,uint32(l1)+220)
*_i32(a,uint32(l1)+220)=c
*_i32(a,uint32(c))=ch
ci= *(*int32)(unsafe.Add(a,_consts[36]))
cj= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(ci)+68)=cj
Fn5204(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn13313(m,27990280)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn5223(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
K=c+l
L= *(*int32)(unsafe.Add(a,_consts[40]))
if K!=L{goto G
}
H:cp= *(*int32)(unsafe.Add(a,_consts[36]))
cq= *_i32(a,uint32(cp)+68)
Fn13885(m,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
f=J
b:m.G0=b+400
return f
i: *_i64(a,uint32(b)+56)=1
*_i64(a,uint32(b)+48)=2
*_i32(a,uint32(b)+40)=1
*_i32(a,uint32(b)+32)=b+40
aZ= *(*int32)(unsafe.Add(a,_consts[42]))
a0=Fn14043(m,aZ,7,b+32)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0== -1{goto I
}
a7=int32(*_u16(a,uint32(b)+40))
if a7!=2{f=i
goto b
}
a8= *(*int32)(unsafe.Add(a,_consts[36]))
a9=0
*_u8(a,uint32(a8)+113)=uint8(a9)
goto j
a:return 0
I:N= *(*int32)(unsafe.Add(a,_consts[43]))
O= *(*int32)(unsafe.Add(a,_consts[44]))
if O==0{goto J
}
Q=O
K:if uint32(N)<=76{goto L
}
R=0
M:a2=int32(*_u16(a,uint32(R<<1)+uint32(_consts[45])))
a3= *_i32(a,uint32(Q)+20)
a4=Fn37851(m,a2+26781896,a3)
a=m.M
*_i32(a,uint32(b))=a4
a5= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+4)=a5
Fn5134(m,4,9536933,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
f=i
goto b
J:P=28255024
*(*int32)(unsafe.Add(a,_consts[44]))=P
Q=P
goto K
L:R=N
goto M
l:ba= *_i32(a,uint32(X)+4)
bb=Fn13309(m,l4,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(l1)+316)
be= *_i32(a,uint32(l1)+312)
u=be
v=bd
goto m
n:d=Z
N:bg= *_i32(a,uint32(d)+8)
if bg!=l2{goto e
}
bh= *_i32(a,uint32(l1)+312)
bi= *_i32(a,uint32(l1)+316)
aa=bh+bi
if aa!=0{goto O
}
P:ae= *_i32(a,uint32(d)+12)
if ae==0{goto Q
}
bl= *_i32(a,uint32(d)+16)
if bl==0{goto R
}
y=0
j=y
af=ae
ag=y
ah=y
S:bm= *_i32(a,uint32(j+af))
ai=Fn12027(m,bm,0,128)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aj= *_i32(a,uint32(d)+12)
bo= *_i32(a,uint32(aj+j+4))
if ai!=bo{goto T
}
z=ah
U:ak=ag+1
bp= *_i32(a,uint32(d)+16)
if uint32(ak)<uint32(bp){j=j+8
af=aj
ag=ak
ah=z
goto S
}
A=z
h:Fn5223(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if A&1!=0{f=0
goto b
}
br= *(*int32)(unsafe.Add(a,_consts[36]))
bs= *_i32(a,uint32(br)+68)
Fn13885(m,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(d)+4)
f=bu
goto b
e:al= *_i32(a,uint32(d))
if al!=0{d=al
goto N
}
goto o
O:w=d+28
x=l3
ab=aa
V:bj= *_i32(a,uint32(w))
bk= *_i32(a,uint32(x))
if bj!=bk{goto e
}
ac=4
ad=ab-1
if ad!=0{w=w+ac
x=x+ac
ab=ad
goto V
}
goto P
Q:A=0
goto h
R:A=0
goto h
T:if ai!=0{goto e
}
z=1
goto U
p:by= *_i32(a,uint32(l4)+24)
*_i32(a,uint32(b)+360)=by<<3+am
goto q
r:ao=B
k=bA
ap=an
aq=C
W: *_i32(a,uint32(ao)+320)=ap+16
bC= *_i32(a,uint32(k))
ar= *_i32(a,uint32(bC)+8)
bD= *_i32(a,uint32(ar)+16)
bE=Fn5218(m,ar,bD+21)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[37]))
bG= *_i32(a,uint32(as)+320)
*_i32(a,uint32(as)+320)=bE+bG
bH= *_i32(a,uint32(k))
at= *_i32(a,uint32(bH)+12)
bI= *_i32(a,uint32(at)+16)
bJ=Fn5218(m,at,bI+21)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[37]))
bL= *_i32(a,uint32(D)+320)
au=bJ+bL
*_i32(a,uint32(D)+320)=au
av=aq-1
if av!=0{ao=D
k=k+4
ap=au
aq=av
goto W
}
goto s
t:Fn13313(m,27990280)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn5223(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
f=0
goto b
u:bU= *(*int32)(unsafe.Add(a,_consts[40]))
base.MemoryFill(m,bU,int32(0),l)
goto v
w:n=0
aA=az
X:o=n+c
p=l3+n
bY= *_i32(a,uint32(p))
*_i32(a,uint32(o+28))=bY
aB=4
bZ= *_i32(a,uint32(p+aB))
*_i32(a,uint32(o+32))=bZ
b0= *_i32(a,uint32(p+8))
*_i32(a,uint32(o+36))=b0
b1= *_i32(a,uint32(p+12))
*_i32(a,uint32(o+40))=b1
E=aA+aB
if h&-4!=E{n=n+16
aA=E
goto X
}
if ay==0{goto f
}
aC=E
goto x
z:s=aI
aR=0
goto F
B:aN=g+q<<3
b4= *_i32(a,uint32(e))
*_i32(a,uint32(aN)+4)=b4
b5= *_i32(a,uint32(e+24))
*_i32(a,uint32(aN))=b5
r=q+1
goto C
D:aO=g+r<<3
b7= *_i32(a,uint32(e+32))
*_i32(a,uint32(aO)+4)=b7
b8= *_i32(a,uint32(e+56))
*_i32(a,uint32(aO))=b8
I=r+1
goto E
G:cn= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=cn+20
*_i32(a,uint32(b)+24)=K
*_i32(a,uint32(b)+28)=L
if uint32(K)<uint32(L){goto Y
}
aU=2
Z:Fn5134(m,aU,9723040,b+16)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto H
Y:aU=1
goto Z
}
func Fn6304(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,V,b,W,p,x,y,X,Y,Z,aa,z,ab,ac,c,ad int32
var ae,af,ag,ah,ai,aj,A,ak,al,am,B,an,ao,ap,aq,q int32
var ar,as,at,C,D,au,av,E,aw,F,ax,ay,az,aA,r,s int32
var t,k,aB,u,G,H,I,J,K,L,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,g,l,aN,N,aO,O,aP,aQ,aR,v,P int32
var aS,aT,aU,aV,aW,d,aX,aY,Q,n,aZ,a0,h,i,R,a1 int32
var S,a2,j,a3,T,a4,o,a5,a6,a7,a8,w,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,U,bi,bj,e,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA int64
_=ae
f=0
V=m.G0
b=V-144
m.G0=b
*_i32(a,uint32(b)+116)=f
*_i32(a,uint32(b)+112)=f
*_i32(a,uint32(b)+108)=f
*_i32(a,uint32(b)+104)=f
*_i32(a,uint32(b)+100)=f
*_i64(a,uint32(b)+88)=0
W=int32(*_u8(a,uint32(l0)+24))
if W==8{goto k
}
p=f
l:x= *(*int32)(unsafe.Add(a,_consts[46]))
y= *_i32(a,uint32(l0)+28)
if l2!=0{goto m
}
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b+24))=b+100
*_i32(a,uint32(b+20))=b+88
*_i32(a,uint32(b+16))=b+104
*_i32(a,uint32(b)+12)=b+116
*_i32(a,uint32(b)+8)=b+120
*_i32(a,uint32(b))=b+124
Z=Fn11539(m,y,p,9602900,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!= -1{goto e
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b+144
return
k:p=l0+16
goto l
e:z= *_i32(a,uint32(b)+124)
ab=int32(*_u8(a,uint32(z)+8))
if ab==8{goto n
}
o:ad= *(*int32)(unsafe.Add(a,_consts[47]))
ae=Fn11970(m,ad,8421528,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p: *_i32(a,uint32(l1)+8)=2
goto c
m: *_i32(a,uint32(b)+36)=x
*_i32(a,uint32(b+60))=b+88
*_i32(a,uint32(b+56))=b+104
*_i32(a,uint32(b+52))=b+116
*_i32(a,uint32(b+48))=b+120
*_i32(a,uint32(b)+44)=b+108
*_i32(a,uint32(b)+40)=b+112
*_i32(a,uint32(b)+32)=b+124
X=Fn11539(m,y,p,8805167,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!= -1{goto e
}
*_i32(a,uint32(l1)+8)=2
goto c
a:return
q:aj=int32(*_u16(a,uint32(c)+148))
if aj!=0{goto r
}
al= *_i32(a,uint32(b)+120)
bv=Fn6612(m,al,b+87)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i64(a,uint32(b)+72)=bv
B=1
an=int32(*_u8(a,uint32(b)+87))
if an==B{goto s
}
ao= *_i32(a,uint32(b)+108)
if ao!=0{goto t
}
q=B
u:ar=int32(*_u8(a,uint32(c)+180))
if ar&2!=0{goto v
}
C=1
w:D=c+164
x:au=int32(*_u8(a,uint32(l1)+8))
if au==7{goto y
}
z:az= *_i32(a,uint32(b)+116)
bw= *_i64(a,uint32(b)+72)
aA= *_i32(a,uint32(b)+112)
r= *_i32(a,uint32(b)+88)
s= *_i32(a,uint32(b)+104)
t= *_i32(a,uint32(b)+108)
k= *_i32(a,uint32(b)+100)
*_i64(a,uint32(b)+128)=0
*_i32(a,uint32(b)+136)=0
if uint32(l2)<=2{goto A
}
u=9252635
B:G=0
if G<s{goto C
}
H=G
D:if t<=0{goto E
}
I=2
F:J=0
if J<r{goto G
}
K=J
H:if k!=0{goto I
}
L=0
J:aC=Fn37997(m,u)
a=m.M
Fn6483(m,b+128,H+I+K+L,u,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if t!=0{goto K
}
L:Fn6522(m,b+128,bw)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if r!=0{goto M
}
N:if s!=0{goto O
}
P:if k!=0{goto Q
}
R:g= *_i32(a,uint32(b)+132)
l= *_i32(a,uint32(b)+128)
aN=int32(*_u8(a,uint32(c)+148))
if aN&2!=0{goto S
}
aS=Fn6489(m,c,l,g)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if 0<=aS{goto f
}
Fn11415(m,l)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
T:ag=Fn6590(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if 0<=ag{goto q
}
Fn6055(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto p
n:ac= *_i32(a,uint32(z))
c= *_i32(a,uint32(ac-8))
if c!=0{goto T
}
goto o
r:A=0
Fn10898(m,A,1,9601482,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
s: *_i32(a,uint32(l1)+8)=2
goto c
t:ap=Fn6516(m,c,b+112,b+108)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
q=base.B2i32(ap==0)
goto u
v:as=Fn6516(m,c,b+116,b+104)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
C=base.B2i32(as==0)
goto w
U:if C==0{goto V
}
W:if q==0{goto X
}
g:bt= *_i32(a,uint32(b)+120)
bA= *_i64(a,uint32(b)+72)
Fn6611(m,bt,bA)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto c
y:av=int32(*_u8(a,uint32(l1)+9))
if av==0{goto h
}
E= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(E))
F=aw-1
*_i32(a,uint32(E))=F
if F!=0{goto h
}
ax= *_i32(a,uint32(l1))
Fn13802(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=1
goto z
A:aB= *_i32(a,uint32(l2<<2)+uint32(_consts[48]))
u=aB
goto B
C:H=2
goto D
E:I=1
goto F
G:K=2
goto H
I:L=2
goto J
K:Fn6484(m,b+128,aA,t)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto L
M:Fn6484(m,b+128,9187542,5)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn6520(m,b+128,r)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto N
O:Fn6484(m,b+128,9277085,5)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn6484(m,b+128,az,s)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto P
Q:Fn6484(m,b+128,9297061,4)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(k)+16)
Fn6484(m,b+128,k+20,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto R
f:Fn11415(m,l)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=m.G0
d=aW-4128
m.G0=d
aX=Fn6494(m,c,d+4124,d+4112)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Q= *_i32(a,uint32(d)+uint32(_consts[49]))
if aX<0{goto i
}
if Q!=42{goto i
}
bx= *_i64(a,uint32(d)+uint32(_consts[50]))
if bx==2{goto Y
}
i:n= -1
if Q!=45{e=n
goto b
}
aZ=Fn6487(m,c,d+16,4096,d+12)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{e=n
goto b
}
h= *_i32(a,uint32(d)+12)
i= *_i32(a,uint32(c)+176)
if i!=0{goto Z
}
aa:if h<=0{e=n
goto b
}
j=Fn11462(m,(h+28)&-8)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(j)+16)=h
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
T=j+20
if h!=0{goto ab
}
ac: *_i32(a,uint32(c)+176)=j
a4=0
*_u8(a,uint32(T+h))=uint8(a4)
e=n
b:m.G0=d+4128
if e<0{goto ad
}
bm= *_i32(a,uint32(c)+180)
if bm&1==0{goto j
}
bz= *_i64(a,uint32(b)+72)
if bz==0{goto j
}
bn= *_i32(a,uint32(l1))
bo= *_i32(a,uint32(bn)+24)
if bo==0{goto x
}
j:goto U
S:N= *_i32(a,uint32(D))
if N!=0{goto ae
}
af:Fn13748(m,D,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(c)+164)
aR= *_i32(a,uint32(c)+168)
v=aR
P=aQ
ag:if g!=0{goto ah
}
ai: *_i32(a,uint32(c)+168)=v+g
goto f
ae:aO= *_i32(a,uint32(c)+172)
O= *_i32(a,uint32(c)+168)
if uint32(g)<uint32(aO-O){v=O
P=N
goto ag
}
goto af
ah:base.MemoryCopy(m,v+P,l,g)
goto ai
Y:o= -1
a5=Fn6494(m,c,d+4124,d+4112)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5<0{e=o
goto b
}
a7= *_i32(a,uint32(d)+uint32(_consts[49]))
if a7!=36{e=o
goto b
}
a8= *_i32(a,uint32(d)+uint32(_consts[50]))
w=Fn6495(m,c,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if w==0{e=o
goto b
}
by=Fn37978(m,w,0,10)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i64(a,uint32(b+72))=by
Fn11415(m,w)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
switch l2{case 0:goto aj
case 1:goto ak
case 2:goto al
case 3:goto am
default:e=o
goto b
}
Z:R= *_i32(a,uint32(i)+4)
if R&64!=0{goto d
}
a1= *_i32(a,uint32(i))
S=a1-1
*_i32(a,uint32(i))=S
if S!=0{goto d
}
if R&128!=0{goto an
}
Fn11415(m,i)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d: *_i32(a,uint32(c)+176)=0
goto aa
an:Fn38023(m,i)
a=m.M
goto d
ab:base.MemoryCopy(m,T,d+16,h)
goto ac
al:U=0
bi=Fn6498(m,l1,c,U,2,U)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
e=bi
goto b
am:bg=Fn6498(m,l1,c,0,1,2)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
e=bg
goto b
ak:be=Fn6497(m,d,l1,c,0,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
e=be
goto b
aj:bc=Fn6496(m,d,l1,c,0,d)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
e=bc
goto b
ad:if q==0{goto ao
}
ap: *_i32(a,uint32(l1)+8)=2
goto c
ao:bk= *_i32(a,uint32(b)+112)
Fn11415(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto ap
V:bp= *_i32(a,uint32(b)+116)
Fn11415(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto W
X:br= *_i32(a,uint32(b)+112)
Fn11415(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto g
goto g
}
func Fn7379(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,J,K,b,L,N,O,P,Q,R,S,T,U,t,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,u int32
var am,an,ao,d,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var v,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,w int32
var aP,f,aQ,aR,x,aS,k,aT,aU,y,aV,z,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,e,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,n,bi,bj,bk,bl,o,bm,bn,g,bo,bp,A,bq int32
var br,l,bs,bt,p,bu,B,bv,bw,bx,h,by,bz,C,bA,bB int32
var bC,bD,q,bE,D,bF,bG,bH,i,bI,bJ,E,bK,bL,bM,bN int32
var r,bO,bP,s,bQ,bR,bS,bT,bU,bV,bW,bX,c,F,bY,bZ int32
var b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,j,cb,cc,G,cd int32
var ce,cf,cg,ch,H int32
var ci,cj int64
_,_,_,_,_,_,_,_,_=ac,as,aE,aM,br,bB,bL,bR,b4
I=m.G0
J=m.G4
if I-J<65536{goto n
}
K=m.G0
b=K-112
m.G0=b
L=0
*_u8(a,uint32(b)+111)=uint8(L)
N= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+96)=b+111
O=Fn11538(m,N,9136266,b+96)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O== -1{goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[51]))
if Q!=2{goto o
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if S==1{goto p
}
U=int32(*_u8(a,uint32(b)+111))
if U==1{goto q
}
aj=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if aj==10{goto r
}
s:u=0
Fn10898(m,u,2,8736836,u)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
t:aq= *(*int32)(unsafe.Add(a,_consts[54]))
ar= *_i32(a,uint32(aq)+8)
as=m.T0[ar].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=1
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+112
return
n:base.Wasm_trap_unreachable()
for{}
a:return
o:Fn7367(m,2,8737204)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:Fn7365(m,8485040)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:aK= *(*int32)(unsafe.Add(a,_consts[54]))
aL= *_i32(a,uint32(aK)+8)
aM=m.T0[aL].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[51]))
if aO!=2{goto u
}
f= *(*int32)(unsafe.Add(a,_consts[55]))
if f!=0{goto v
}
w:k= *(*int32)(unsafe.Add(a,_consts[56]))
aT=int32(*_u8(a,uint32(k)+4))
if aT&64!=0{goto f
}
aU= *_i32(a,uint32(k))
y=aU-1
*_i32(a,uint32(k))=y
if y!=0{goto f
}
Fn11415(m,k)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
f: *(*int32)(unsafe.Add(a,_consts[56]))=0
z=27996956
aW= *(*int32)(unsafe.Add(a,_consts[57]))
aX= *(*int32)(unsafe.Add(a,_consts[58]))
aY= *(*int32)(unsafe.Add(a,_consts[54]))
aZ= *_i32(a,uint32(aY)+4)
a0=m.T0[aZ].(func(*base.Module,int32,int32,int32)int32)(m,z,aW,aX)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0== -1{goto x
}
a7= *(*int32)(unsafe.Add(a,_consts[54]))
a8= *_i32(a,uint32(a7)+28)
e=m.T0[a8].(func(*base.Module,int32)int32)(m,z)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[56]))=e
if e==0{goto y
}
bf=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if bf!=1{c=e
goto c
}
bg=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if bg==0{goto z
}
bj=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if bj==0{c=e
goto c
}
bk= *(*int32)(unsafe.Add(a,_consts[54]))
bl= *_i32(a,uint32(bk)+32)
o=bl
g:bm=m.T0[o].(func(*base.Module,int32,int32)int32)(m,27996956,e)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[56]))
if bm!=0{c=g
goto c
}
bo=int32(*_u8(a,uint32(g)+4))
if bo&64!=0{goto h
}
bp= *_i32(a,uint32(g))
A=bp-1
*_i32(a,uint32(g))=A
if A!=0{goto h
}
Fn11415(m,g)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
h:br=27996904
*(*int32)(unsafe.Add(a,_consts[56]))=0
l=27996956
bs= *(*int32)(unsafe.Add(a,_consts[54]))
bt= *_i32(a,uint32(bs)+28)
p=m.T0[bt].(func(*base.Module,int32)int32)(m,l)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[56]))=p
B= *(*int32)(unsafe.Add(a,_consts[54]))
if p==0{s=B
goto i
}
bv= *_i32(a,uint32(B)+32)
bw=m.T0[bv].(func(*base.Module,int32,int32)int32)(m,l,p)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
h= *(*int32)(unsafe.Add(a,_consts[56]))
if bw!=0{c=h
goto c
}
by=int32(*_u8(a,uint32(h)+4))
if by&64!=0{goto j
}
bz= *_i32(a,uint32(h))
C=bz-1
*_i32(a,uint32(h))=C
if C!=0{goto j
}
Fn11415(m,h)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
j:bB=27996904
*(*int32)(unsafe.Add(a,_consts[56]))=0
bC= *(*int32)(unsafe.Add(a,_consts[54]))
bD= *_i32(a,uint32(bC)+28)
q=m.T0[bD].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[56]))=q
D= *(*int32)(unsafe.Add(a,_consts[54]))
if q==0{s=D
goto i
}
bF= *_i32(a,uint32(D)+32)
bG=m.T0[bF].(func(*base.Module,int32,int32)int32)(m,l,q)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[56]))
if bG!=0{c=i
goto c
}
bI=int32(*_u8(a,uint32(i)+4))
if bI&64!=0{goto k
}
bJ= *_i32(a,uint32(i))
E=bJ-1
*_i32(a,uint32(i))=E
if E!=0{goto k
}
Fn11415(m,i)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
k:bL=27996904
*(*int32)(unsafe.Add(a,_consts[56]))=0
bM= *(*int32)(unsafe.Add(a,_consts[54]))
bN= *_i32(a,uint32(bM)+28)
r=m.T0[bN].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[56]))=r
if r!=0{c=r
goto c
}
bP= *(*int32)(unsafe.Add(a,_consts[54]))
s=bP
i:bQ= *_i32(a,uint32(s)+8)
bR=m.T0[bQ].(func(*base.Module,int32)int32)(m,l)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=1
bT= *(*int32)(unsafe.Add(a,_consts[62]))
if bT!=0{goto b
}
bU= *(*int32)(unsafe.Add(a,_consts[54]))
bV= *_i32(a,uint32(bU))
*_i32(a,uint32(b)+64)=bV
bW= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+68)=bW
Fn13876(m,0,9540444,b- -64)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
q:t=27996956
V= *(*int32)(unsafe.Add(a,_consts[56]))
W= *(*int32)(unsafe.Add(a,_consts[54]))
X= *_i32(a,uint32(W)+20)
Y=m.T0[X].(func(*base.Module,int32,int32)int32)(m,t,V)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!= -1{goto e
}
aa= *(*int32)(unsafe.Add(a,_consts[54]))
ab= *_i32(a,uint32(aa)+8)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=1
ae= *(*int32)(unsafe.Add(a,_consts[62]))
if ae==0{goto A
}
B: *_i32(a,uint32(l1)+8)=2
goto b
A:af= *(*int32)(unsafe.Add(a,_consts[54]))
ag= *_i32(a,uint32(af))
*_i32(a,uint32(b))=ag
ah= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+4)=ah
Fn10898(m,0,2,9540739,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto B
C:au= *(*int32)(unsafe.Add(a,_consts[56]))
ci= *(*int64)(unsafe.Add(a,_consts[63]))
av= *(*int32)(unsafe.Add(a,_consts[54]))
aw= *_i32(a,uint32(av)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32,int64)int32)(m,27996956,au,d,ci)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(d)+4))
if az&64!=0{goto l
}
aA= *_i32(a,uint32(d))
v=aA-1
*_i32(a,uint32(d))=v
if v!=0{goto l
}
Fn11415(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
l:if ax!= -1{goto e
}
aC= *(*int32)(unsafe.Add(a,_consts[54]))
aD= *_i32(a,uint32(aC)+8)
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=1
aG= *(*int32)(unsafe.Add(a,_consts[54]))
aH= *_i32(a,uint32(aG))
*_i32(a,uint32(b)+80)=aH
aI= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+84)=aI
Fn10898(m,0,2,9540793,b+80)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
D:an= *(*int32)(unsafe.Add(a,_consts[64]))
ao= *_i32(a,uint32(an)+4)
d=m.T0[ao].(func(*base.Module)int32)(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if d!=0{goto C
}
goto t
r:ak= *(*int32)(unsafe.Add(a,_consts[65]))
al=int32(*_u8(a,uint32(ak)+16))
if al==7{goto D
}
goto s
u:w=0
Fn10898(m,w,2,8737362,w)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
v:aQ=int32(*_u8(a,uint32(f)+4))
if aQ&64!=0{goto m
}
aR= *_i32(a,uint32(f))
x=aR-1
*_i32(a,uint32(f))=x
if x!=0{goto m
}
Fn11415(m,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
m: *(*int32)(unsafe.Add(a,_consts[55]))=0
goto w
x: *(*int32)(unsafe.Add(a,_consts[51]))=1
a2= *(*int32)(unsafe.Add(a,_consts[62]))
if a2!=0{goto b
}
a3= *(*int32)(unsafe.Add(a,_consts[54]))
a4= *_i32(a,uint32(a3))
*_i32(a,uint32(b)+16)=a4
a5= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+20)=a5
Fn13876(m,0,9540405,b+16)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
y: *(*int32)(unsafe.Add(a,_consts[51]))=1
ba= *(*int32)(unsafe.Add(a,_consts[62]))
if ba!=0{goto b
}
bb= *(*int32)(unsafe.Add(a,_consts[54]))
bc= *_i32(a,uint32(bb))
*_i32(a,uint32(b)+32)=bc
bd= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+36)=bd
Fn13876(m,0,9540597,b+32)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
c: *_i32(a,uint32(b)+104)=0
F=27996956
cj= *(*int64)(unsafe.Add(a,_consts[63]))
bY= *(*int32)(unsafe.Add(a,_consts[54]))
bZ= *_i32(a,uint32(bY)+12)
b0=m.T0[bZ].(func(*base.Module,int32,int32,int32,int64)int32)(m,F,c,b+104,cj)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0== -1{goto E
}
j= *_i32(a,uint32(b)+104)
if j==0{goto d
}
cb=int32(*_u8(a,uint32(j)+4))
if cb&64!=0{goto d
}
cc= *_i32(a,uint32(j))
G=cc-1
*_i32(a,uint32(j))=G
if G!=0{goto d
}
Fn11415(m,j)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
d:ce=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if ce==1{goto F
}
G:cg=Fn7364(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg!=0{goto H
}
H=3
I: *_i32(a,uint32(l1)+8)=H
goto b
z:bh= *(*int32)(unsafe.Add(a,_consts[54]))
n= *_i32(a,uint32(bh)+32)
if n!=0{o=n
goto g
}
bi=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if bi!=0{o=n
goto g
}
c=e
goto c
E:b2= *(*int32)(unsafe.Add(a,_consts[54]))
b3= *_i32(a,uint32(b2)+8)
b4=m.T0[b3].(func(*base.Module,int32)int32)(m,F)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=1
b6= *(*int32)(unsafe.Add(a,_consts[62]))
if b6!=0{goto b
}
b7= *(*int32)(unsafe.Add(a,_consts[54]))
b8= *_i32(a,uint32(b7))
*_i32(a,uint32(b)+48)=b8
b9= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+52)=b9
Fn13876(m,0,9540689,b+48)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto b
F:cf=1
*(*uint8)(unsafe.Add(a,_consts[67]))=uint8(cf)
goto G
H:H=2
goto I
}
func Fn8584(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,S,T,a3,U,V,a4,b,W,X,Y,Z,a5,p,a6,aa int32
var a7,a8,ab,e,ac,w,ad,a9,i,ae,af,ag,ah,ba,ai,aj int32
var bb,bc,ak,al,bd,f,x,am,an,be,bf,ao,j,ap,aq,ar int32
var bg,as,at,au,bh,bi,bj,bk,bl,av,k,q,bm,bn,g,y int32
var aw,ax,bo,bp,ay,l,az,aA,bq,br,aB,bs,z,h,aC,aD int32
var bt,bu,aE,n,aF,aG,bv,bw,s,t,bx,by,B,bz,aH,C int32
var D,E,aI,aJ,aK,F,aL,G,bA,bB,bC,bD,aM,bE,c,aN int32
var A,aO,bF,bG,aP,o,aQ,r,aR,u,v,bH,bI,H,bJ,aS int32
var I,J,K,aT,aU,aV,L,aW,N,bK,bL,bM,bN,bO,bP,aX int32
var bQ,bR,O,P,Q,R,bS int32
var bT,aY,bU,bV,bW,aZ,bX,a0,bY,bZ,b0,a1,b1,a2,b2,b3 int64
var b4,b5 int64
var b6,b7,b8,b9 float64
d=0
S=2
T= *_i32(a,uint32(l0)+28)
if T&-2!=S{goto p
}
V=9
a4=int32(*_u8(a,uint32(l0)+72))
if a4!=7{goto q
}
b=l0+48
if T==2{goto g
}
W=int32(*_u8(a,uint32(l0)+88))
if W==3{goto r
}
if W==2{goto g
}
X=3
Y=l0+80
Z=Fn11523(m,Y,X)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
switch Z{case 0:goto g
default:case 2:O=Y
P=Z
Q=X
R=V
goto h
}
r:p= *_i32(a,uint32(l0)+64)
a6=int32(*_u8(a,uint32(l0)+56))
if a6==4{goto s
}
al= *_i32(a,uint32(p)+20)
if al==0{goto a
}
bd= *_i32(a,uint32(p)+16)
f=bd
x=d
am=al
an=d
t:be=int32(*_u8(a,uint32(p)+8))
if be&4!=0{goto u
}
bf= *_i32(a,uint32(f)+24)
bW= *_i64(a,uint32(f)+16)
ao=x
j=bf
aZ=bW
ap=f+32
v:aq=int32(*_u8(a,uint32(f)+8))
switch aq{case 0:goto i
default:as=f
at=aq
case 10:goto w
}
x:au=at&255
bh=int32(*_u8(a,uint32(l0)+56))
if au!=bh{goto i
}
if 4<=uint32(au){goto y
}
z:if l2==0{goto A
}
if j!=0{goto B
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aZ
return
h:Fn11503(m,R,Q,0,P,O)
a=m.M
bS=m.ExcPending
if bS!=0{goto c
}
return
p:Fn11502(m,2,3)
a=m.M
a3=m.ExcPending
if a3==0{U=0
O=U
P=d
Q=U
R=1
goto h
}
c:return
q:O=l0- -64
P=6
Q=S
R=V
goto h
l:if l2==0{goto C
}
if l!=0{goto D
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=a0
return
a: *_i32(a,uint32(l1)+8)=2
return
g:k= *_i32(a,uint32(l0)+64)
q= *_i32(a,uint32(k)+20)
bm=int32(*_u8(a,uint32(l0)+56))
switch bm-4{case 0:goto E
default:case 2:goto F
}
if q==0{goto a
}
bE= *_i32(a,uint32(k)+16)
c=bE
aN=q
A=d
aO=d
G:bF=int32(*_u8(a,uint32(k)+8))
if bF&4!=0{goto H
}
bG= *_i32(a,uint32(c)+24)
b1= *_i64(a,uint32(c)+16)
aP=A
a2=b1
o=bG
aQ=c+32
I:r=int32(*_u8(a,uint32(c)+8))
if r==0{goto b
}
aR=int32(*_u8(a,uint32(l0)+56))
if aR!=4{goto J
}
if r==4{goto K
}
if r==5{goto L
}
j:bM=Fn13685(m,b,c)
a=m.M
bN=m.ExcPending
if bN!=0{goto c
}
if bM!=0{goto b
}
d:if l2==0{goto M
}
if o!=0{goto N
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=a2
return
s:aa= *_i32(a,uint32(p)+20)
if aa==0{goto a
}
a7= *_i32(a,uint32(p)+8)
a8= *_i32(a,uint32(p)+16)
ab=0
e=a8
ac=ab
w=ab
ad=aa
O:if a7&4!=0{goto P
}
a9= *_i32(a,uint32(e)+24)
bT= *_i64(a,uint32(e)+16)
i=a9
ae=w
aY=bT
af=e+32
Q:ag=int32(*_u8(a,uint32(e)+8))
switch ag{case 0:goto k
default:ai=e
aj=ag
case 10:goto R
}
S:if aj&255!=4{goto k
}
bU= *_i64(a,uint32(ai))
bV= *_i64(a,uint32(b))
if bU!=bV{goto k
}
if l2==0{goto T
}
if i!=0{goto U
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aY
return
P:i=ac
ae=w+1
aY=base.I64_extend_i32_u(w)
af=e+16
goto Q
k:ak=ad-1
if ak!=0{e=af
ac=i
w=ae
ad=ak
goto O
}
goto a
R:ah= *_i32(a,uint32(e))
ba=int32(*_u8(a,uint32(ah)+16))
ai=ah+8
aj=ba
goto S
T: *_i32(a,uint32(l1)+8)=3
return
U: *_i32(a,uint32(l1))=i
bb=int32(*_u8(a,uint32(i)+4))
if bb&64==0{bc= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bc+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
u:ao=x+1
j=an
aZ=base.I64_extend_i32_u(x)
ap=f+16
goto v
i:av=am-1
if av!=0{f=ap
x=ao
am=av
an=j
goto t
}
goto a
w:ar= *_i32(a,uint32(f))
bg=int32(*_u8(a,uint32(ar)+16))
as=ar+8
at=bg
goto x
y:bi=Fn13691(m,b,as)
a=m.M
bj=m.ExcPending
if bj!=0{goto c
}
if bi==0{goto i
}
goto z
A: *_i32(a,uint32(l1)+8)=3
return
B: *_i32(a,uint32(l1))=j
bk=int32(*_u8(a,uint32(j)+4))
if bk&64==0{bl= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bl+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
F:if q==0{goto a
}
bs= *_i32(a,uint32(k)+16)
z=d
h=bs
aC=q
aD=d
V:bt=int32(*_u8(a,uint32(k)+8))
if bt&4!=0{goto W
}
bu= *_i32(a,uint32(h)+24)
b0= *_i64(a,uint32(h)+16)
aE=z
n=bu
a1=b0
aF=h+32
X:aG=int32(*_u8(a,uint32(h)+8))
if aG!=6{goto Y
}
s= *_i32(a,uint32(b))
t= *_i32(a,uint32(h))
if s==t{goto e
}
bx=int32(*_i8(a,uint32(s)+20))
if bx<=57{goto Z
}
aa:B= *_i32(a,uint32(s)+16)
bz= *_i32(a,uint32(t)+16)
if B!=bz{goto f
}
aH=20
C=0
if B==C{G=C
goto m
}
D=s+aH
E=t+aH
aI=B
ab:aJ=int32(*_u8(a,uint32(D)))
aK=int32(*_u8(a,uint32(E)))
if aJ==aK{goto ac
}
G=aJ-aK
m:if G==0{goto e
}
f:aM=aC-1
if aM!=0{z=aE
h=aF
aC=aM
aD=n
goto V
}
goto a
E:if q==0{goto a
}
bn= *_i32(a,uint32(k)+16)
g=bn
y=0
aw=q
ax=d
ad:bo=int32(*_u8(a,uint32(k)+8))
if bo&4!=0{goto ae
}
bp= *_i32(a,uint32(g)+24)
bX= *_i64(a,uint32(g)+16)
ay=y
l=bp
a0=bX
az=g+32
af:aA=int32(*_u8(a,uint32(g)+8))
if aA!=4{goto ag
}
bY= *_i64(a,uint32(b))
bZ= *_i64(a,uint32(g))
if bY==bZ{goto l
}
n:aB=aw-1
if aB!=0{g=az
y=ay
aw=aB
ax=l
goto ad
}
goto a
ae:ay=y+1
l=ax
a0=base.I64_extend_i32_u(y)
az=g+16
goto af
ag:if aA==0{goto n
}
bq=Fn13685(m,b,g)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if bq!=0{goto n
}
goto l
W:aE=z+1
n=aD
a1=base.I64_extend_i32_u(z)
aF=h+16
goto X
e:if l2==0{goto ah
}
if n!=0{goto ai
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=a1
return
Y:if aG==0{goto f
}
bv=Fn13685(m,b,h)
a=m.M
bw=m.ExcPending
if bw!=0{goto c
}
if bv!=0{goto f
}
goto e
aj:bA=Fn13716(m,s,t)
a=m.M
bB=m.ExcPending
if bB!=0{goto c
}
if bA==0{goto f
}
goto e
Z:by=int32(*_i8(a,uint32(t)+20))
if by<58{goto aj
}
goto aa
ac:F=1
aL=aI-F
if aL!=0{D=D+F
E=E+F
aI=aL
goto ab
}
G=C
goto m
ah: *_i32(a,uint32(l1)+8)=3
return
ai: *_i32(a,uint32(l1))=n
bC=int32(*_u8(a,uint32(n)+4))
if bC&64==0{bD= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bD+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
H:aP=A+1
a2=base.I64_extend_i32_u(A)
o=aO
aQ=c+16
goto I
b:aX=aN-1
if aX!=0{c=aQ
aN=aX
A=aP
aO=o
goto G
}
goto a
ak:b8= *_f64(a,uint32(b))
b9= *_f64(a,uint32(c))
if base.F64_eq(b8,b9)!=0{goto d
}
goto b
K:b4= *_i64(a,uint32(b))
b5= *_i64(a,uint32(c))
if b4==b5{goto d
}
goto b
L:b7= *_f64(a,uint32(c))
b3= *_i64(a,uint32(b))
if base.F64_ne(b7,base.F64_convert_i64_s(b3))!=0{goto b
}
goto d
al:if r!=6{goto j
}
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(c))
if u==v{goto d
}
bH=int32(*_i8(a,uint32(u)+20))
if bH<=57{goto am
}
an:H= *_i32(a,uint32(u)+16)
bJ= *_i32(a,uint32(v)+16)
if H!=bJ{goto b
}
aS=20
I=0
if H==I{N=I
goto o
}
J=u+aS
K=v+aS
aT=H
ao:aU=int32(*_u8(a,uint32(J)))
aV=int32(*_u8(a,uint32(K)))
if aU==aV{goto ap
}
N=aU-aV
o:if N==0{goto d
}
goto b
aq:if r==5{goto ak
}
if r!=4{goto j
}
b6= *_f64(a,uint32(b))
b2= *_i64(a,uint32(c))
if base.F64_eq(b6,base.F64_convert_i64_s(b2))!=0{goto d
}
goto b
J:switch aR-5{case 0:goto aq
case 1:goto al
default:goto j
}
ar:bK=Fn13716(m,u,v)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
if bK!=0{goto d
}
goto b
am:bI=int32(*_i8(a,uint32(v)+20))
if bI<58{goto ar
}
goto an
ap:L=1
aW=aT-L
if aW!=0{J=J+L
K=K+L
aT=aW
goto ao
}
N=I
goto o
M: *_i32(a,uint32(l1)+8)=3
return
N: *_i32(a,uint32(l1))=o
bO=int32(*_u8(a,uint32(o)+4))
if bO&64==0{bP= *_i32(a,uint32(o))
*_i32(a,uint32(o))=bP+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
C: *_i32(a,uint32(l1)+8)=3
return
D: *_i32(a,uint32(l1))=l
bQ=int32(*_u8(a,uint32(l)+4))
if bQ&64==0{bR= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bR+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
}
func Fn8943(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,cO,o,z,a0,cP,aa,cQ,cR,a1,a2,cS,a3,ab,cT,cU int32
var a4,a5,cV,D,a6,a7,Q,a8,a9,cW,cX,cY,E,ac,cZ,c0 int32
var ba,bb,c1,A,ad,c2,c3,bc,bd,c4,B,be,bf,bg,bh,bi int32
var c5,C,bj,bk,bl,bm,bn,c6,bo,bp,bq,s,t,u,v,c7 int32
var ae,af,ag,br,bs,c8,c9,da,bt,db,ah,bu,bv,bw,bx,dc int32
var ai,by,dd,bz,bA,de,bB,bC,c,d,e,f,bD,p,q,r int32
var df,dg,g,bE,dh,aj,ak,al,bF,bG,di,dj,dk,bH,dl,am int32
var bI,bJ,bK,bL,dm,an,bM,dn,bN,bO,bP,ao,ap,bQ,do,bR int32
var dp,bS,aq,bT,ar,dq,dr,as,bU,bV,at,au,bW,ds,bX,dt int32
var bY,av,bZ,aw,du,ax,R,b0,ay,az,b1,dv,b2,dw,b3,aA int32
var b4,aB,b5,dx,b6,b7,dy,b8,dz,dA,F,dB,dC,dD,dE,dF int32
var dG,G,dH,dI,dJ,dK,b9,ca,aC,aD,cb,dL,cc,dM,cd,aE int32
var ce,aF,dN,dO,dP,S,T,cf,aG,aH,cg,dQ,ch,dR,ci,aI int32
var cj,aJ,dS,dT,ck,cl,aK,aL,cm,dU,cn,dV,co,aM,cp,aN int32
var dW,aO,cq,cr,aP,aQ,cs,dX,ct,dY,cu,aR,cv,aS,dZ,d0 int32
var cw,d1,cx,d2,d3,H,d4,d5,d6,d7,aT,aU,aV,cy,cz,d8 int32
var d9,ea,cA,eb,aW,cB,cC,cD,cE,ec,aX,cF,ed,ee,h,i int32
var j,k,l,n,cG,I,J,K,U,V,W,X,Y,Z,ef,eg int32
var cH,w,x,y,cI,eh,cJ,ei,cK,ej,cL,ek,cM,el,cN,em int32
var aY,aZ,L,N,O,P,en int32
var eo,ep,eq,er int64
b=0
cO=m.G0
o=cO-48
m.G0=o
*_i64(a,uint32(o)+40)=0
z= *_i32(a,uint32(l0)+28)
if uint32(z-8)<=4294967288{goto G
}
aa=l0+48
cQ=int32(*_u8(a,uint32(l0)+56))
if cQ==6{goto H
}
a1=1
a2=Fn11520(m,aa,a1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if a2==0{aY=aa
aZ=a1
goto k
}
a3=a2
I:if z==1{goto J
}
ab=l0- -64
cT=int32(*_u8(a,uint32(l0)+72))
if cT==6{goto K
}
a4=2
a5=Fn11520(m,ab,a4)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if a5==0{aY=ab
aZ=a4
goto k
}
D=a5
L:if 3<=uint32(z){goto M
}
a6=D
a7=1
N:I=b
J=b
K=b
U=b
V=b
W=a6
X=b
Y=a7
l:er= *_i64(a,uint32(o)+40)
Z=1
ef=Fn8941(m,a3,W,er,I,J,X&Z,V&Z,K,U&Z,l2^Z)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if ef!=0{goto O
}
cH=3
P: *_i32(a,uint32(l1)+8)=cH
if Y!=0{goto c
}
w=I
x=J
y=K
n:if w==0{goto f
}
cI= *_i32(a,uint32(w)+4)
if cI&64!=0{goto f
}
eh= *_i32(a,uint32(w))
cJ=eh-1
*_i32(a,uint32(w))=cJ
if cJ!=0{goto f
}
if cI&128!=0{goto Q
}
Fn11415(m,w)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
f:if x==0{goto g
}
cK= *_i32(a,uint32(x)+4)
if cK&64!=0{goto g
}
ej= *_i32(a,uint32(x))
cL=ej-1
*_i32(a,uint32(x))=cL
if cL!=0{goto g
}
if cK&128!=0{goto R
}
Fn11415(m,x)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
g:if y==0{goto c
}
cM= *_i32(a,uint32(y)+4)
if cM&64!=0{goto c
}
el= *_i32(a,uint32(y))
cN=el-1
*_i32(a,uint32(y))=cN
if cN!=0{goto c
}
if cM&128!=0{goto S
}
Fn11415(m,y)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
c:m.G0=o+48
return
e:Fn11503(m,L,O,0,P,N)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto c
G:a0=1
Fn11502(m,a0,7)
a=m.M
cP=m.ExcPending
if cP==0{L=a0
N=b
O=b
P=b
goto e
}
a:return
k:L=9
N=aY
O=aZ
P=4
goto e
H:cR= *_i32(a,uint32(aa))
a3=cR
goto I
M:Q=l0+80
a8=int32(*_u8(a,uint32(l0)+88))
if a8!=7{goto T
}
cY= *_i32(a,uint32(Q))
E=cY
U:if z==3{s=b
t=b
u=b
v=b
goto d
}
ac=l0+96
cZ=int32(*_u8(a,uint32(l0)+104))
if cZ==6{goto V
}
ba=4
bb=Fn11520(m,ac,ba)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if bb!=0{A=bb
goto o
}
L=9
N=ac
O=4
P=ba
goto e
J:a6=b
a7=1
goto N
K:cU= *_i32(a,uint32(ab))
D=cU
goto L
p:E=0
goto U
T:if a8==4{goto W
}
a9=3
cW=Fn11526(m,Q,o+40,a9)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW!=0{goto p
}
L=9
N=Q
O=a9
P=8
goto e
W:eo= *_i64(a,uint32(Q))
*_i64(a,uint32(o)+40)=eo
goto p
d:if E==0{goto X
}
c7= *_i32(a,uint32(l0)+28)
if 4<=uint32(c7){goto Y
}
bz= *_i32(a,uint32(E)+20)
if bz==0{goto Z
}
de= *_i32(a,uint32(E)+16)
bB=0
bC=bB
c=s
d=t
e=b
f=de
bD=bz
p=bB
q=u
r=v
aa:df=int32(*_u8(a,uint32(E)+8))
if df&4!=0{goto ab
}
dg= *_i32(a,uint32(f)+24)
g=dg
bE=f+32
ac:dh=int32(*_u8(a,uint32(f)+8))
if dh==0{h=c
i=d
j=e
k=p
l=q
n=r
goto b
}
if g==0{goto ad
}
bN= *_i32(a,uint32(g)+16)
if bN==7{goto ae
}
as=bN
af:if as==4{goto ag
}
ax=as
ah:if ax!=6{S=ax
goto m
}
R=g+20
b0=8749076
if R==b0{goto ai
}
ay=R
az=b0
b1=6
aj:dv=int32(*_u8(a,uint32(ay)))
b2=int32(*_u8(a,uint32(dv)+uint32(_consts[68])))
dw=int32(*_u8(a,uint32(az)))
b3=int32(*_u8(a,uint32(dw)+uint32(_consts[68])))
if b2==b3{goto ak
}
aB=b2-b3
q:if aB!=0{goto al
}
if d==0{goto h
}
b5= *_i32(a,uint32(d)+4)
if b5&64!=0{goto h
}
dx= *_i32(a,uint32(d))
b6=dx-1
*_i32(a,uint32(d))=b6
if b6!=0{goto h
}
if b5&128==0{goto am
}
Fn38023(m,d)
a=m.M
h:dG=int32(*_u8(a,uint32(f)+8))
if dG==6{goto an
}
dJ=Fn13655(m,f)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
h=c
i=dJ
j=e
k=p
l=q
n=r
b:cG=bD-1
if cG!=0{bC=g
c=h
d=i
e=j
f=bE
bD=cG
p=k
q=l
r=n
goto aa
}
I=h
J=i
K=j
U=k
V=l
W=D
X=n
Y=0
goto l
o:if uint32(z)<5{s=A
t=b
u=b
v=b
goto d
}
ad=l0+112
c2=int32(*_u8(a,uint32(l0)+120))
if c2==6{goto ao
}
bc=5
bd=Fn11520(m,ad,bc)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if bd==0{aY=ad
aZ=bc
goto k
}
B=bd
ap:if z==5{s=A
t=B
u=b
v=b
goto d
}
be=int32(*_u8(a,uint32(l0)+136))
if be==3{C=1
goto r
}
bf=2
if be!=bf{goto aq
}
C=0
r:if z!=7{s=A
t=B
u=b
v=C
goto d
}
bj=int32(*_u8(a,uint32(l0)+152))
if bj==3{goto ar
}
bk=2
if bj==bk{s=A
t=B
u=b
v=C
goto d
}
bl=7
bm=l0+144
bn=Fn11523(m,bm,bl)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if bn!=2{goto as
}
bo=bm
bp=bl
bq=bk
at:L=9
N=bo
O=bp
P=bq
goto e
V:c0= *_i32(a,uint32(ac))
A=c0
goto o
ao:c3= *_i32(a,uint32(ad))
B=c3
goto ap
as:s=A
t=B
u=base.B2i32(bn!=0)
v=C
goto d
aq:bg=6
bh=l0+128
bi=Fn11523(m,bh,bg)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if bi==2{bo=bh
bp=bg
bq=bf
goto at
}
C=base.B2i32(bi!=0)
goto r
ar:s=A
t=B
u=1
v=C
goto d
X:I=s
J=t
K=b
U=0
V=u
W=D
X=v
Y=1
goto l
Y:ae=0
af= *(*int32)(unsafe.Add(a,_consts[27]))
if af==ae{ai=ae
goto s
}
ag= *_i32(a,uint32(af)+12)
br=int32(*_u8(a,uint32(ag)))
if br==1{bx=ag
goto t
}
bs= *_i32(a,uint32(af))
c8=int32(*_u8(a,uint32(bs)+24))
if c8&252==204{goto au
}
ah=ag
bu=br
av:switch bu-1{case 0:bx=ah
goto t
case 1:goto aw
default:ai=ae
}
s:by=ai
ax: *_i32(a,uint32(o))=by
Fn13879(m,8422608,o)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto c
t:dc= *_i32(a,uint32(bx)+8)
ai=dc+20
goto s
aw:bv= *_i32(a,uint32(ah)+8)
if bv!=0{goto ay
}
bw=8749315
az:by=bw
goto ax
au:c9= *(*int32)(unsafe.Add(a,_consts[69]))
da= *_i32(a,uint32(bs)+16)
bt= *_i32(a,uint32(c9+da<<2))
db=int32(*_u8(a,uint32(bt)))
ah=bt
bu=db
goto av
ay:bw=bv+20
goto az
Z:bA=0
I=s
J=t
K=b
U=bA
V=u
W=D
X=v
Y=bA
goto l
ab:g=bC
bE=f+16
goto ac
ad:aj=0
ak= *(*int32)(unsafe.Add(a,_consts[27]))
if ak==aj{an=aj
goto u
}
al= *_i32(a,uint32(ak)+12)
bF=int32(*_u8(a,uint32(al)))
if bF==1{bL=al
goto v
}
bG= *_i32(a,uint32(ak))
di=int32(*_u8(a,uint32(bG)+24))
if di&252==204{goto aA
}
am=al
bI=bF
aB:switch bI-1{case 0:bL=am
goto v
case 1:goto aC
default:an=aj
}
u:bM=an
aD: *_i32(a,uint32(o)+16)=bM
Fn13880(m,8528595,o+16)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
w=c
x=d
y=e
goto n
v:dm= *_i32(a,uint32(bL)+8)
an=dm+20
goto u
aC:bJ= *_i32(a,uint32(am)+8)
if bJ!=0{goto aE
}
bK=8749315
aF:bM=bK
goto aD
aA:dj= *(*int32)(unsafe.Add(a,_consts[69]))
dk= *_i32(a,uint32(bG)+16)
bH= *_i32(a,uint32(dj+dk<<2))
dl=int32(*_u8(a,uint32(bH)))
am=bH
bI=dl
goto aB
aE:bK=bJ+20
goto aF
aG:eq=Fn13641(m,f,0)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
*_i64(a,uint32(o)+40)=eq
h=c
i=d
j=e
k=p
l=q
n=r
goto b
ae:bO=g+20
bP=8587883
if bO==bP{goto aH
}
ao=bO
ap=bP
bQ=7
aI:do=int32(*_u8(a,uint32(ao)))
bR=int32(*_u8(a,uint32(do)+uint32(_consts[68])))
dp=int32(*_u8(a,uint32(ap)))
bS=int32(*_u8(a,uint32(dp)+uint32(_consts[68])))
if bR==bS{goto aJ
}
ar=bR-bS
w:if ar==0{goto aK
}
dr= *_i32(a,uint32(g)+16)
as=dr
goto af
aH:ar=0
goto w
aL:ar=0
goto w
aJ:aq=1
bT=bQ-aq
if bT!=0{ao=ao+aq
ap=ap+aq
bQ=bT
goto aI
}
goto aL
aK:dq=int32(*_u8(a,uint32(f)+8))
if dq!=4{goto aG
}
ep= *_i64(a,uint32(f))
*_i64(a,uint32(o)+40)=ep
h=c
i=d
j=e
k=p
l=q
n=r
goto b
m:if S!=8{aO=S
goto x
}
T=g+20
cf=8407086
if T==cf{goto aM
}
aG=T
aH=cf
cg=8
aN:dQ=int32(*_u8(a,uint32(aG)))
ch=int32(*_u8(a,uint32(dQ)+uint32(_consts[68])))
dR=int32(*_u8(a,uint32(aH)))
ci=int32(*_u8(a,uint32(dR)+uint32(_consts[68])))
if ch==ci{goto aO
}
aJ=ch-ci
y:if aJ==0{goto aP
}
ck= *_i32(a,uint32(g)+16)
if ck!=8{aO=ck
goto x
}
cl=8889609
if T==cl{goto aQ
}
aK=T
aL=cl
cm=8
aR:dU=int32(*_u8(a,uint32(aK)))
cn=int32(*_u8(a,uint32(dU)+uint32(_consts[68])))
dV=int32(*_u8(a,uint32(aL)))
co=int32(*_u8(a,uint32(dV)+uint32(_consts[68])))
if cn==co{goto aS
}
aN=cn-co
z:if aN==0{goto aT
}
dW= *_i32(a,uint32(g)+16)
aO=dW
x:if aO!=11{goto A
}
cq=g+20
cr=9055115
if cq==cr{goto aU
}
aP=cq
aQ=cr
cs=11
aV:dX=int32(*_u8(a,uint32(aP)))
ct=int32(*_u8(a,uint32(dX)+uint32(_consts[68])))
dY=int32(*_u8(a,uint32(aQ)))
cu=int32(*_u8(a,uint32(dY)+uint32(_consts[68])))
if ct==cu{goto aW
}
aS=ct-cu
B:if aS!=0{goto A
}
dZ=Fn13668(m,f)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
h=c
i=d
j=e
k=dZ
l=q
n=r
goto b
al:b9= *_i32(a,uint32(g)+16)
if b9!=6{S=b9
goto m
}
ca=8912103
if R==ca{goto aX
}
aC=R
aD=ca
cb=6
aY:dL=int32(*_u8(a,uint32(aC)))
cc=int32(*_u8(a,uint32(dL)+uint32(_consts[68])))
dM=int32(*_u8(a,uint32(aD)))
cd=int32(*_u8(a,uint32(dM)+uint32(_consts[68])))
if cc==cd{goto aZ
}
aF=cc-cd
C:if aF==0{goto a0
}
dP= *_i32(a,uint32(g)+16)
S=dP
goto m
am:Fn11415(m,d)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto h
a1:if c==0{goto i
}
b7= *_i32(a,uint32(c)+4)
if b7&64!=0{goto i
}
dy= *_i32(a,uint32(c))
b8=dy-1
*_i32(a,uint32(c))=b8
if b8!=0{goto i
}
if b7&128!=0{goto a2
}
Fn11415(m,c)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
i:dA=int32(*_u8(a,uint32(f)+8))
if dA==6{goto a3
}
dD=Fn13655(m,f)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
h=dD
i=d
j=e
k=p
l=q
n=r
goto b
ag:bU=g+20
bV=8827907
if bU==bV{goto a4
}
at=bU
au=bV
bW=4
a5:ds=int32(*_u8(a,uint32(at)))
bX=int32(*_u8(a,uint32(ds)+uint32(_consts[68])))
dt=int32(*_u8(a,uint32(au)))
bY=int32(*_u8(a,uint32(dt)+uint32(_consts[68])))
if bX==bY{goto a6
}
aw=bX-bY
D:if aw==0{goto a1
}
du= *_i32(a,uint32(g)+16)
ax=du
goto ah
a4:aw=0
goto D
a7:aw=0
goto D
a6:av=1
bZ=bW-av
if bZ!=0{at=at+av
au=au+av
bW=bZ
goto a5
}
goto a7
ai:aB=0
goto q
a8:aB=0
goto q
ak:aA=1
b4=b1-aA
if b4!=0{ay=ay+aA
az=az+aA
b1=b4
goto aj
}
goto a8
a2:Fn38023(m,c)
a=m.M
goto i
a3:F= *_i32(a,uint32(f))
dB=int32(*_u8(a,uint32(F)+4))
if dB&64!=0{h=F
i=d
j=e
k=p
l=q
n=r
goto b
}
dC= *_i32(a,uint32(F))
*_i32(a,uint32(F))=dC+1
h=F
i=d
j=e
k=p
l=q
n=r
goto b
an:G= *_i32(a,uint32(f))
dH=int32(*_u8(a,uint32(G)+4))
if dH&64!=0{h=c
i=G
j=e
k=p
l=q
n=r
goto b
}
dI= *_i32(a,uint32(G))
*_i32(a,uint32(G))=dI+1
h=c
i=G
j=e
k=p
l=q
n=r
goto b
aX:aF=0
goto C
a9:aF=0
goto C
aZ:aE=1
ce=cb-aE
if ce!=0{aC=aC+aE
aD=aD+aE
cb=ce
goto aY
}
goto a9
a0:dN=Fn13668(m,f)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
h=c
i=d
j=e
k=p
l=q
n=dN
goto b
A:aT=0
aU= *(*int32)(unsafe.Add(a,_consts[27]))
if aU==aT{aX=aT
goto E
}
aV= *_i32(a,uint32(aU)+12)
cy=int32(*_u8(a,uint32(aV)))
if cy==1{cE=aV
goto F
}
cz= *_i32(a,uint32(aU))
d8=int32(*_u8(a,uint32(cz)+24))
if d8&252==204{goto ba
}
aW=aV
cB=cy
bb:switch cB-1{case 0:cE=aW
goto F
case 1:goto bc
default:aX=aT
}
E:cF=aX
bd: *_i32(a,uint32(o)+36)=g
*_i32(a,uint32(o)+32)=cF
Fn13880(m,9018460,o+32)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
w=c
x=d
y=e
goto n
aT:if e==0{goto j
}
cw= *_i32(a,uint32(e)+4)
if cw&64!=0{goto j
}
d1= *_i32(a,uint32(e))
cx=d1-1
*_i32(a,uint32(e))=cx
if cx!=0{goto j
}
if cw&128!=0{goto be
}
Fn11415(m,e)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
j:d3=int32(*_u8(a,uint32(f)+8))
if d3==6{goto bf
}
d6=Fn13655(m,f)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
h=c
i=d
j=d6
k=p
l=q
n=r
goto b
aM:aJ=0
goto y
bg:aJ=0
goto y
aO:aI=1
cj=cg-aI
if cj!=0{aG=aG+aI
aH=aH+aI
cg=cj
goto aN
}
goto bg
aP:dS=Fn13668(m,f)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
h=c
i=d
j=e
k=p
l=dS
n=r
goto b
aQ:aN=0
goto z
bh:aN=0
goto z
aS:aM=1
cp=cm-aM
if cp!=0{aK=aK+aM
aL=aL+aM
cm=cp
goto aR
}
goto bh
aU:aS=0
goto B
bi:aS=0
goto B
aW:aR=1
cv=cs-aR
if cv!=0{aP=aP+aR
aQ=aQ+aR
cs=cv
goto aV
}
goto bi
be:Fn38023(m,e)
a=m.M
goto j
bf:H= *_i32(a,uint32(f))
d4=int32(*_u8(a,uint32(H)+4))
if d4&64!=0{h=c
i=d
j=H
k=p
l=q
n=r
goto b
}
d5= *_i32(a,uint32(H))
*_i32(a,uint32(H))=d5+1
h=c
i=d
j=H
k=p
l=q
n=r
goto b
F:ec= *_i32(a,uint32(cE)+8)
aX=ec+20
goto E
bc:cC= *_i32(a,uint32(aW)+8)
if cC!=0{goto bj
}
cD=8749315
bk:cF=cD
goto bd
ba:d9= *(*int32)(unsafe.Add(a,_consts[69]))
ea= *_i32(a,uint32(cz)+16)
cA= *_i32(a,uint32(d9+ea<<2))
eb=int32(*_u8(a,uint32(cA)))
aW=cA
cB=eb
goto bb
bj:cD=cC+20
goto bk
O:cH=2
goto P
Q:Fn38023(m,w)
a=m.M
goto f
R:Fn38023(m,x)
a=m.M
goto g
S:Fn38023(m,y)
a=m.M
goto c
}
func Fn8952(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bt,i,V,aE,bu,bv,bw,bx,by,bz,E,A,bA,aF,aG,bB int32
var bC,u,bD,v,bE,aH,W,X,aI,F,aJ,w,t,G,g,Y int32
var d,H,aK,q,aL,aM,Z,aa,I,aN,aO,aP,B,x,aQ,n int32
var aR,aS,aT,aU,ab,o,aV,ac,ad,ae,af,ag,aW,bF,aX,aY int32
var y,aZ,bG,bH,bI,bJ,a0,a1,bK,bL,bM,bN,a2,ah,ai,a3 int32
var a4,bO,r,bP,c,aj,a5,a6,a7,ak,bQ,l,b,f,al,J int32
var am,bR,K,a8,an,ao,a9,ap,L,aq,bS,N,ba,ar,as,bb int32
var z,O,bc,at,P,au,bT,Q,bd,av,aw,be,h,e,bU,bV int32
var bW,bX,bf,bg,bY,bZ,b0,ax,ay,b1,b2,b3,b4,R,k,j int32
var b5,b6,bh,bi,b7,b8,b9,az,aA,ca,cb,cc,cd,S,aB,aC int32
var T,U,C,ce,D int32
var bj,bk,cf,cg,ch,ci,cj,ck,cl,cm,s,bl,p,cn,bm,co int64
var bn,cp,bo,cq,bp,cr,bq,cs,br,ct,bs,cu,cv,aD int64
bt=m.G0
i=bt-16
m.G0=i
V=l0+20
aE= *_i32(a,uint32(l0)+16)
bu=Fn37982(m,V,38,aE)
a=m.M
if bu==0{goto z
}
if l1==0{goto A
}
bx=Fn8953(m,l3,0)
a=m.M
by=m.ExcPending
if by!=0{goto j
}
bz= *_i32(a,uint32(l0)+16)
E=bz
A=bx
B:bA=base.I32_div_u_s(E,int32(5))
aF=bA+E
aG=aF+2
if uint32(aG)<uint32(E){goto C
}
u=Fn11462(m,(aF+30)&-8)
a=m.M
bD=m.ExcPending
if bD!=0{goto j
}
*_i32(a,uint32(u)+16)=aG
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
v=l2&48
if l1!=0{goto D
}
if v!=0{goto E
}
aH=23456628
F:W=aH
G:X=u+20
aI= *_i32(a,uint32(l0)+16)
if aI==0{C=X
goto k
}
F=aI+V
aJ=0
w=X
t=V
H:G=F-t
g=Fn37982(m,t,38,G)
a=m.M
if g==0{goto I
}
if g!=t{goto J
}
d=w
K:H=F-g
if H<=3{goto L
}
aK=0
*_i32(a,uint32(i)+8)=aK
*_i32(a,uint32(i)+4)=aK
q=g+1
aL=int32(*_u8(a,uint32(g)+1))
if aL==35{goto M
}
aN=32
aO=F-q
if aN<=aO{goto N
}
aP=aO
O:B=Fn37982(m,q,59,aP)
a=m.M
if B==0{goto a
}
if B==q{goto a
}
x=B-q
aQ=8
bj=5381
if uint32(aQ)<=uint32(x){goto P
}
o=q
p=bj
aV=x
Q:switch aV-1{case 0:aW=o
br=p
goto n
case 1:ag=o
bq=p
goto o
case 2:af=o
bp=p
goto p
case 3:ae=o
bo=p
goto q
case 4:ad=o
bn=p
goto r
case 5:ac=o
bm=p
goto s
case 6:goto R
default:bs=p
}
S:bF= *_i32(a,uint32(W)+4)
cu=int64(*_u32(a,uint32(W)))
cv=base.I64_rem_u_s(bs|int64(-9223372036854775807-1),cu)
aX= *_i32(a,uint32(bF+base.I32_wrap_i64(cv)<<2))
aY= *_i32(a,uint32(aX))
if aY!=0{goto T
}
U:a1= -1
V:if a1!= -1{goto W
}
if aL!=97{goto a
}
if v!=32{goto a
}
if x!=4{goto a
}
bL=int32(*_u8(a,uint32(g)+2))
if bL!=112{goto a
}
bM=int32(*_u8(a,uint32(g)+3))
if bM!=111{goto a
}
bN=int32(*_u8(a,uint32(g)+4))
if bN!=115{goto a
}
a2=39
*_i32(a,uint32(i)+8)=a2
l=B
b=a2
d:if base.B2i32(l2&1==aJ)&base.B2i32(b==39)!=0{goto e
}
if base.B2i32(l2&2==aJ)&base.B2i32(b==34)!=0{goto e
}
if A==0{goto X
}
f= -1
switch A-1{case 0:goto Y
case 1:goto Z
case 2:goto aa
case 3:z=23544992
O=127
goto f
case 4:goto ab
case 5:goto ac
case 6:goto ad
case 7:goto ae
case 8,9,10:goto af
case 11,12:goto ag
default:e=f
}
b:if e== -1{goto e
}
bU= *_i32(a,uint32(i)+4)
if bU!=0{goto e
}
bV= *_i32(a,uint32(i)+8)
switch A-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12:goto ah
default:aB=d
}
t:T=aB
U=l+1
u:if uint32(U)<uint32(F){w=T
t=U
goto H
}
C=T
k:ce=0
*_u8(a,uint32(C))=uint8(ce)
*_i32(a,uint32(u)+16)=C-X
D=u
g:m.G0=i+16
return D
z:bv=int32(*_u8(a,uint32(l0)+4))
if bv&64==0{bw= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bw+1
D=l0
goto g
}
D=l0
goto g
A:E=aE
A=1
goto B
j:return 0
C:bB=int32(*_u8(a,uint32(l0)+4))
if bB&64==0{bC= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bC+1
D=l0
goto g
}
D=l0
goto g
D:bE= *_i32(a,uint32(int32(uint32(v)>>2))+uint32(_consts[70]))
W=bE
goto G
E:aH=23456620
goto F
I:if G!=0{goto ai
}
aj:C=G+w
goto k
ai:base.MemoryCopy(m,w,t,G)
goto aj
J:Y=g-t
if Y!=0{goto ak
}
al:d=Y+w
goto K
ak:base.MemoryCopy(m,w,t,Y)
goto al
L:if H!=0{goto am
}
an:C=d+H
goto k
am:base.MemoryCopy(m,d,g,H)
goto an
a:bQ=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(d))=uint8(bQ)
T=d+1
U=q
goto u
v:aD=Fn37979(m,a3,i+12,a4)
a=m.M
bO=m.ExcPending
if bO!=0{goto j
}
r= *_i32(a,uint32(i)+12)
bP=int32(*_u8(a,uint32(r)))
if bP!=59{goto a
}
if 1114112<=aD{goto a
}
c=base.I32_wrap_i64(aD)
*_i32(a,uint32(i)+8)=c
if l1==0{goto ao
}
ap:aj=c-32
switch int32(uint32(v)>>4)-1{case 0,1:goto aq
case 2:goto ar
default:}
if uint32(aj)<95{l=r
b=c
goto d
}
if int32(1)<<(uint(c)%32)&9728!=0{goto as
}
a5=0
at:if a5!=0{goto h
}
if uint32(c-160)<55136{l=r
b=c
goto d
}
ak=base.B2i32(uint32(c-57344)<1056768)
w:if ak==0{goto a
}
if base.B2i32(v==48)&base.B2i32(c==13)!=0{goto a
}
l=r
b=c
goto d
l:if 9<uint32((ah-48)&255){goto a
}
a3=ai
a4=10
goto v
M:aM=int32(*_u8(a,uint32(g)+2))
Z=base.B2i32(aM|32==120)
if Z==0{goto au
}
aa=g+3
I=int32(*_u8(a,uint32(g)+3))
if Z==0{ah=I
ai=aa
goto l
}
if base.B2i32(uint32(I-48)<10)|base.B2i32(uint32(I|32-97)<6)==0{goto a
}
if Z==0{ah=I
ai=aa
goto l
}
a3=aa
a4=16
goto v
au:ah=aM
ai=g+2
goto l
N:aP=aN
goto O
P:n=q
bk=bj
aR=x
av:aS=7
cf=int64(*_i8(a,uint32(n+aS)))
cg=int64(*_i8(a,uint32(n+6)))
ch=int64(*_i8(a,uint32(n+5)))
ci=int64(*_i8(a,uint32(n+4)))
cj=int64(*_i8(a,uint32(n+3)))
ck=int64(*_i8(a,uint32(n+2)))
cl=int64(*_i8(a,uint32(n+1)))
cm=int64(*_i8(a,uint32(n)))
s=33
bl=cf+(cg+(ch+(ci+(cj+(ck+(cl+(cm+bk*s)*s)*s)*s)*s)*s)*s)*s
aT=8
aU=n+aT
ab=aR-aT
if uint32(aS)<uint32(ab){n=aU
bk=bl
aR=ab
goto av
}
o=aU
p=bl
aV=ab
goto Q
n:ct=int64(*_i8(a,uint32(aW)))
bs=ct+br*33
goto S
o:cs=int64(*_i8(a,uint32(ag)))
aW=ag+1
br=cs+bq*33
goto n
p:cr=int64(*_i8(a,uint32(af)))
ag=af+1
bq=cr+bp*33
goto o
q:cq=int64(*_i8(a,uint32(ae)))
af=ae+1
bp=cq+bo*33
goto p
r:cp=int64(*_i8(a,uint32(ad)))
ae=ad+1
bo=cp+bn*33
goto q
s:co=int64(*_i8(a,uint32(ac)))
ad=ac+1
bn=co+bm*33
goto r
R:cn=int64(*_i8(a,uint32(o)))
ac=o+1
bm=cn+p*33
goto s
T:y=aX+16
aZ=aY
aw:bG=int32(*_u16(a,uint32(y-12)))
if x!=bG{goto ax
}
bH=Fn37983(m,q,aZ,x)
a=m.M
if bH==0{bI= *_i32(a,uint32(y-8))
*_i32(a,uint32(i+aQ))=bI
bJ= *_i32(a,uint32(y-4))
*_i32(a,uint32(i+4))=bJ
a1=0
goto V
}
ax:a0= *_i32(a,uint32(y))
if a0!=0{y=y+16
aZ=a0
goto aw
}
goto U
W:bK= *_i32(a,uint32(i)+8)
l=B
b=bK
goto d
ao:if 63<uint32(c){goto a
}
if int64(1)<<(uint(aD)%64)&-5764608364847824897!=0{goto a
}
goto ap
h:if v!=48{l=r
b=c
goto d
}
if c!=13{l=r
b=c
goto d
}
goto a
aq:if uint32(aj)<55264{l=r
b=c
goto d
}
if int32(1)<<(uint(c)%32)&9728!=0{goto ay
}
a7=0
az:if a7!=0{goto h
}
ak=base.B2i32(uint32(c-65536)<4294967294)&base.B2i32(uint32(c-57344)<1056768)
goto w
ar:if uint32(aj)<95{l=r
b=c
goto d
}
if uint32(c-160)<55136{goto h
}
if base.B2i32(c!=11)&base.B2i32(uint32(c-9)<5)!=0{goto h
}
if uint32(c-1114112)<4293910528{goto a
}
a6=65534
if c&a6==a6{goto a
}
ak=base.B2i32(uint32(c-65008)<4294967264)
goto w
as:a5=base.B2i32(uint32(c)<=13)
goto at
ay:a7=base.B2i32(uint32(c)<=13)
goto az
e:aC=l-g
if aC!=0{goto aA
}
aB:T=d+aC
U=l
goto u
i:k=R+d
j= *_i32(a,uint32(i)+4)
if j==0{aB=k
goto t
}
switch A-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12:goto x
default:}
if uint32(j)<=127{goto x
}
if uint32(j)<=2047{goto aC
}
if uint32(j)<=65535{goto aD
}
az=63
aA=128
ca=j&az|aA
*_u8(a,uint32(k)+3)=uint8(ca)
cb=int32(uint32(j)>>18)|240
*_u8(a,uint32(k))=uint8(cb)
cc=int32(uint32(j)>>6)&az|aA
*_u8(a,uint32(k)+2)=uint8(cc)
cd=int32(uint32(j)>>12)&az|aA
*_u8(a,uint32(k)+1)=uint8(cd)
S=4
m:aB=S+k
goto t
y:R=1
goto i
ah: *_u8(a,uint32(d))=uint8(bV)
goto y
aE:if uint32(b)<=2047{goto aF
}
if uint32(b)<=65535{goto aG
}
ax=63
ay=128
b1=b&ax|ay
*_u8(a,uint32(d)+3)=uint8(b1)
b2=int32(uint32(b)>>18)|240
*_u8(a,uint32(d))=uint8(b2)
b3=int32(uint32(b)>>6)&ax|ay
*_u8(a,uint32(d)+2)=uint8(b3)
b4=int32(uint32(b)>>12)&ax|ay
*_u8(a,uint32(d)+1)=uint8(b4)
R=4
goto i
X:if 128<=uint32(b){goto aE
}
*_u8(a,uint32(d))=uint8(b)
goto y
c: *_i32(a,uint32(i+8))=h
e=0
goto b
af:if 93<uint32(b-32){e=f
goto b
}
h=b
goto c
ag:if b==92{e=f
goto b
}
if 4294967202<=uint32(b-126){h=b
goto c
}
e=f
goto b
f:if uint32(b)<128{h=b
goto c
}
if 65535<uint32(b){e=f
goto b
}
bc=z+O<<2-4
if uint32(bc)<uint32(z){e=f
goto b
}
at=bc
P=z
aH:au=2
bT=base.I32_div_s((at-P)>>(uint(au)%32),au)
Q=P+bT<<(uint(au)%32)
bd=int32(*_u16(a,uint32(Q)))
if b<bd{goto aI
}
if uint32(b)<=uint32(bd){goto aJ
}
av=at
aw=Q+4
aK:if uint32(aw)<=uint32(av){at=av
P=aw
goto aH
}
e=f
goto b
ac:z=23546016
O=128
goto f
ae:z=23545504
O=128
goto f
ad:if b==127{e=f
goto b
}
z=23544480
O=128
goto f
Z:if uint32(b)<128{h=b
goto c
}
if uint32(b-160)<96{h=b
goto c
}
if 65535<uint32(b){e=f
goto b
}
ap=23544472
L=23544368
aL:aq=2
bS=base.I32_div_s((ap-L)>>(uint(aq)%32),aq)
N=L+bS<<(uint(aq)%32)
ba=int32(*_u16(a,uint32(N)))
if b<ba{goto aM
}
if uint32(b)<=uint32(ba){goto aN
}
ar=ap
as=N+4
aO:if uint32(as)<=uint32(ar){ap=ar
L=as
goto aL
}
e=f
goto b
aa:if uint32(b)<164{h=b
goto c
}
if uint32(b-191)<65{h=b
goto c
}
if 65535<uint32(b){e=f
goto b
}
al=23544360
J=23544256
aP:am=2
bR=base.I32_div_s((al-J)>>(uint(am)%32),am)
K=J+bR<<(uint(am)%32)
a8=int32(*_u16(a,uint32(K)))
if b<a8{goto aQ
}
if uint32(b)<=uint32(a8){goto aR
}
an=al
ao=K+4
aS:if uint32(ao)<=uint32(an){al=an
J=ao
goto aP
}
e=f
goto b
ab:if uint32(b)<161{h=b
goto c
}
if b==173{h=b
goto c
}
if b==8470{goto aT
}
if b==167{goto aU
}
if 94<uint32(b-1025){e=f
goto b
}
switch b-1104{case 0,13:e=f
goto b
case 1,2,3,4,5,6,7,8,9,10,11,12:goto aV
default:}
if b==1037{e=f
goto b
}
aV:h=b-864
goto c
Y:if uint32(b)<=255{h=b
goto c
}
e=f
goto b
aT:h=240
goto c
aU:h=253
goto c
aR:a9=int32(*_u8(a,uint32(K)+2))
if a9!=0{h=a9
goto c
}
e=f
goto b
aQ:an=K-4
ao=J
goto aS
aN:bb=int32(*_u8(a,uint32(N)+2))
if bb!=0{h=bb
goto c
}
e=f
goto b
aM:ar=N-4
as=L
goto aO
aJ:be=int32(*_u8(a,uint32(Q)+2))
if be!=0{h=be
goto c
}
e=f
goto b
aI:av=Q-4
aw=P
goto aK
aF:bW=b&63|128
*_u8(a,uint32(d)+1)=uint8(bW)
bX=int32(uint32(b)>>6)|192
*_u8(a,uint32(d))=uint8(bX)
R=2
goto i
aG:bf=63
bg=128
bY=b&bf|bg
*_u8(a,uint32(d)+2)=uint8(bY)
bZ=int32(uint32(b)>>12)|224
*_u8(a,uint32(d))=uint8(bZ)
b0=int32(uint32(b)>>6)&bf|bg
*_u8(a,uint32(d)+1)=uint8(b0)
R=3
goto i
x: *_u8(a,uint32(k))=uint8(j)
S=1
goto m
aC:b5=j&63|128
*_u8(a,uint32(k)+1)=uint8(b5)
b6=int32(uint32(j)>>6)|192
*_u8(a,uint32(k))=uint8(b6)
S=2
goto m
aD:bh=63
bi=128
b7=j&bh|bi
*_u8(a,uint32(k)+2)=uint8(b7)
b8=int32(uint32(j)>>12)|224
*_u8(a,uint32(k))=uint8(b8)
b9=int32(uint32(j)>>6)&bh|bi
*_u8(a,uint32(k)+1)=uint8(b9)
S=3
goto m
aA:base.MemoryCopy(m,d,g,aC)
goto aB
}
func Fn10421(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bP,d,b,e,ad,ax,bQ,ay,bR,bS,x,bT,az,bU,bV,bW int32
var y,bX,bY,bZ,b0,aA,b1,s,aB,aC,aD,b2,b3,H,b4,b5 int32
var ae,b6,af,aE,aF,b7,ag,b8,b9,ca,cb,I,aG,aH,cc,z int32
var cd,aI,ce,cf,cg,A,ch,aJ,ci,cj,ah,aK,ck,J,f,K int32
var aL,ai,n,aj,aM,cl,aN,k,g,cm,aO,aP,L,aQ,cn,aR int32
var ak,t,co,aS,aT,N,aU,cp,aV,al,j,B,aW,aX,O,aY int32
var aZ,a0,l,a1,am,a2,cq,a3,o,h,cr,P,a4,a5,Q,cs int32
var a6,a7,p,ct,R,a8,S,a9,cu,ba,bb,u,cv,an,T,cw int32
var ao,q,bc,U,bd,be,bf,bg,i,bh,ap,bi,V,bj,bk,bl int32
var bm,aq,ar,as,W,bn,cx,bo,at,C,cy,X,bp,bq,Y,cz int32
var br,bs,r,bt,Z,bu,bv,bw,au,c,v,av,bx,w,cA,aa int32
var cB,cC,by,bz,cD,ab,D,cE,bA,bB,cF,cG,cH,cI,cJ,cK int32
var cL,bC,cM,bD,cN,cO,E,cP,bE,cQ,cR,cS,cT,ac,bF,bG int32
var cU,cV,aw,cW,bH,cX,cY,bI,cZ,c0,c1,c2,c3,c4,c5,bJ int32
var c6,F,c7,bK,c8,c9,da,G,db,bL,dc int32
var bM,bN,bO,dd,de,df,dg,dh int64
var di float64
bP=m.G0
d=bP-80
m.G0=d
*_i32(a,uint32(l2)+8)=1
b= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(l0)+12)
ad= *_i32(a,uint32(l0)+8)
if ad!=0{goto A
}
bS= *_i32(a,uint32(l0)+24)
if bS==0{goto m
}
n:x=Fn11462(m,(b+28)&-8)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
*_i32(a,uint32(x)+16)=b
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
az=x+20
if b!=0{goto B
}
C: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=x
bU=0
*_u8(a,uint32(az+b))=uint8(bU)
c:m.G0=d+80
return
m:if l0!=0{goto D
}
E:y=1
switch b{case 0:s=y
goto d
case 1:goto F
default:}
if e==0{goto i
}
G:bY=Fn37990(m,9260975,e)
a=m.M
if bY==0{s=y
goto d
}
bZ=Fn37990(m,8794228,e)
a=m.M
if bZ==0{s=y
goto d
}
b0=Fn37990(m,8793884,e)
a=m.M
if b0==0{s=y
goto d
}
i:aB=0
H:if aB!=0{goto c
}
aC=Fn10431(m,e,b,l0)
a=m.M
if aC!= -1{goto I
}
b2= *_i32(a,uint32(l0)+24)
if b2!=0{goto e
}
b3= *_i32(a,uint32(l0)+20)
if b3!=0{goto o
}
H= *_i32(a,uint32(l0)+8)
if H==0{goto e
}
b4=Fn37990(m,8481817,H)
a=m.M
if b4==0{goto o
}
b5=Fn37990(m,8524660,H)
a=m.M
if b5!=0{ah=H
aK=1
goto p
}
o:bM=0
*_i64(a,uint32(d)+64)=bM
*_i64(a,uint32(d)+48)=bM
ae=Fn10430(m,e,b,d- -64,d+48)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if ae!=0{goto J
}
I= *_i32(a,uint32(l0)+8)
aG= *_i32(a,uint32(l0)+20)
aH= *_i32(a,uint32(l0)+24)
if aH!=0{goto j
}
if aG!=0{goto j
}
if I==0{goto j
}
cc=Fn37990(m,8524660,I)
a=m.M
if cc==0{goto K
}
cg=Fn37990(m,8481817,I)
a=m.M
if cg!=0{goto j
}
A=Fn11462(m,(b+28)&-8)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
*_i32(a,uint32(A)+16)=b
*_i64(a,uint32(A)+8)=0
*_i64(a,uint32(A))=94489280513
aJ=A+20
if b!=0{goto L
}
M: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=A
ci=0
*_u8(a,uint32(aJ+b))=uint8(ci)
Fn13640(m,l2)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
goto c
A:ax=int32(*_u8(a,uint32(ad)))
if ax!=33{goto N
}
bQ=int32(*_u8(a,uint32(ad)+1))
ay=0-bQ
O:if ay==0{goto n
}
bR= *_i32(a,uint32(l0)+24)
if bR!=0{goto n
}
goto m
N:ay=33-ax
goto O
b:return
B:base.MemoryCopy(m,az,e,b)
goto C
d:aB=s
goto H
P:aA= *_i32(a,uint32(l0)+8)
if aA==0{goto i
}
b1=Fn37990(m,8793269,aA)
a=m.M
if b1!=0{goto i
}
s=1
goto d
D:bV= *_i32(a,uint32(l0)+24)
if bV!=0{goto i
}
bW= *_i32(a,uint32(l0)+20)
if bW==0{goto P
}
goto E
F:bX=int32(*_u8(a,uint32(e)))
if bX!=126{goto G
}
s=y
goto d
I:if aC!=0{goto Q
}
aD=2
R: *_i32(a,uint32(l2)+8)=aD
goto c
Q:aD=3
goto R
S:ac= *_i32(a,uint32(l0)+8)
bF= *_i32(a,uint32(l0)+20)
bG= *_i32(a,uint32(l0)+24)
cU=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if cU!=1{goto f
}
if bG!=0{goto f
}
if bF!=0{goto f
}
if ac==0{goto f
}
cV=Fn37990(m,8405382,ac)
a=m.M
if cV!=0{goto f
}
aw=Fn8686(m,e,b,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto b
}
if aw==0{goto T
}
*_i32(a,uint32(l2))=aw
cY= *_i32(a,uint32(aw)+4)
if cY&64!=0{goto U
}
bI=262
V: *_i32(a,uint32(l2)+8)=bI
goto c
q:av= *(*int32)(unsafe.Add(a,_consts[72]))
bx=0
bN= *(*int64)(unsafe.Add(a,_consts[73]))
bO=1
if base.B2i32(av==bx)&base.B2i32(uint64(bO)<uint64(bN-bO))==bx{goto W
}
cL=int32(*_u8(a,uint32(l2)+9))
if cL==0{goto r
}
bC= *_i32(a,uint32(l2))
cM= *_i32(a,uint32(bC))
bD=cM-1
*_i32(a,uint32(bC))=bD
if bD!=0{goto r
}
cN= *_i32(a,uint32(l2))
Fn13802(m,cN)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
r:E=Fn11462(m,(b+28)&-8)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
*_i32(a,uint32(E)+16)=b
*_i64(a,uint32(E)+8)=0
*_i64(a,uint32(E))=94489280513
bE=E+20
if b!=0{goto X
}
Y: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=E
cQ=0
*_u8(a,uint32(bE+b))=uint8(cQ)
goto c
e:J=0
if e==J{c=J
goto a
}
if b==0{c=J
goto a
}
f=e+b
K=e
Z:aL=int32(*_u8(a,uint32(K)))
if base.B2i32(aL!=32)&base.B2i32(aL!=9)==0{goto aa
}
n=K
ab:if uint32(f)<=uint32(n){c=J
goto a
}
aj=0
ac:aM=aj+n
cl=int32(*_u8(a,uint32(aM)))
if 9<uint32((cl-48)&255){k=aM
goto ad
}
aN=aj+1
if f-n!=aN{aj=aN
goto ac
}
k=f
ad:g=0
if n==k{c=g
goto a
}
if k==f{c=g
goto a
}
if k-n!=4{c=g
goto a
}
cm=int32(*_u8(a,uint32(k)))
if cm!=45{c=g
goto a
}
if uint32(f)<=uint32(k+1){c=g
goto a
}
aO=e+b
aP=aO-k
L=1
ae:aQ=L+k
cn=int32(*_u8(a,uint32(aQ)))
if 9<uint32((cn-48)&255){ak=L
t=aQ
goto af
}
aR=L+1
if aP!=aR{L=aR
goto ae
}
ak=aP
t=aO
af:if ak==1{c=g
goto a
}
if f==t{c=g
goto a
}
if 3<uint32(ak){c=g
goto a
}
co=int32(*_u8(a,uint32(t)))
if co!=45{c=g
goto a
}
if uint32(f)<=uint32(t+1){c=g
goto a
}
aS=e+b
aT=aS-t
N=1
ag:aU=N+t
cp=int32(*_u8(a,uint32(aU)))
if 9<uint32((cp-48)&255){al=N
j=aU
goto ah
}
aV=N+1
if aT!=aV{N=aV
goto ag
}
al=aT
j=aS
ah:if al==1{c=g
goto a
}
if 3<uint32(al){c=g
goto a
}
if j==f{goto ai
}
B=int32(*_u8(a,uint32(j)))
if uint32(B)<=83{goto aj
}
if base.B2i32(B!=116)&base.B2i32(B!=84)!=0{c=g
goto a
}
l=j+1
k:if uint32(f)<=uint32(l){c=g
goto a
}
a1=e+b
am=0
ak:a2=am+l
cq=int32(*_u8(a,uint32(a2)))
if 9<uint32((cq-48)&255){o=a2
goto al
}
a3=am+1
if a1-l!=a3{am=a3
goto ak
}
o=a1
al:h=0
if o==l{c=h
goto a
}
if o==f{c=h
goto a
}
if 2<o-l{c=h
goto a
}
cr=int32(*_u8(a,uint32(o)))
if cr!=58{c=h
goto a
}
P=o+1
if uint32(f)<=uint32(P){p=P
goto s
}
a4=e+b
a5=a4+(o^ -1)
Q=P
am:cs=int32(*_u8(a,uint32(Q)))
if 9<uint32((cs-48)&255){p=Q
goto s
}
a6=1
a7=a5-a6
if a7!=0{a5=a7
Q=Q+a6
goto am
}
p=a4
s:if p==f{c=h
goto a
}
if p-P!=2{c=h
goto a
}
ct=int32(*_u8(a,uint32(p)))
if ct!=58{c=h
goto a
}
R=p+1
if uint32(f)<=uint32(R){u=R
goto t
}
a8=e+b
S=R
a9=a8+(p^ -1)
an:cu=int32(*_u8(a,uint32(S)))
if 9<uint32((cu-48)&255){u=S
goto t
}
ba=1
bb=a9-ba
if bb!=0{S=S+ba
a9=bb
goto an
}
u=a8
t:if u==f{goto ao
}
cv=int32(*_u8(a,uint32(u)))
if cv!=46{q=u
goto l
}
an=u+1
if uint32(f)<=uint32(an){q=an
goto l
}
T=an
ap:cw=int32(*_u8(a,uint32(T)))
if 10<=uint32((cw-48)&255){q=T
goto l
}
ao=T+1
if uint32(ao)<uint32(f){T=ao
goto ap
}
q=ao
l:if uint32(f)<=uint32(q){i=q
goto u
}
bc=e+b
U=q
bd=bc-q
aq:be=int32(*_u8(a,uint32(U)))
if base.B2i32(be!=32)&base.B2i32(be!=9)!=0{i=U
goto u
}
bf=1
bg=bd-bf
if bg!=0{U=U+bf
bd=bg
goto aq
}
i=bc
u:if i==f{goto ar
}
bh=int32(*_u8(a,uint32(i)))
switch bh-43{case 0,2:goto as
case 1:c=h
goto a
default:}
if bh!=90{c=h
goto a
}
ap=i+1
if uint32(f)<=uint32(ap){aq=ap
goto v
}
bi=e+b-i
V=ap
bj=bi-1
at:bk=int32(*_u8(a,uint32(V)))
if base.B2i32(bk!=32)&base.B2i32(bk!=9)!=0{aq=V
goto v
}
bl=1
bm=bj-bl
if bm!=0{V=V+bl
bj=bm
goto at
}
aq=i+bi
v:v=base.B2i32(aq==f)
g:if v==0{goto S
}
goto q
p:if aK==0{goto e
}
if ah==0{goto e
}
ck=Fn37990(m,8691338,ah)
a=m.M
if ck==0{goto q
}
goto e
J:af=ae&32
if af!=0{goto au
}
aE=4
av: *_i32(a,uint32(l2)+8)=aE
if af!=0{goto aw
}
aF=d- -64
ax:di= *_f64(a,uint32(aF))
*_f64(a,uint32(l2))=di
b7= *_i32(a,uint32(l0)+20)
if b7!=0{goto c
}
ag= *_i32(a,uint32(l0)+8)
if ag==0{goto c
}
b8=Fn37990(m,8524660,ag)
a=m.M
if ae&16==0{goto w
}
if b8!=0{goto w
}
Fn13642(m,l2)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
goto c
au:aE=5
goto av
aw:aF=d+48
goto ax
w:ca=Fn37990(m,8481817,ag)
a=m.M
if af==0{goto c
}
if ca!=0{goto c
}
Fn13640(m,l2)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
goto c
j:ah=I
aK=base.B2i32(aG|aH==0)
goto p
K:z=Fn11462(m,(b+28)&-8)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
*_i32(a,uint32(z)+16)=b
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
aI=z+20
if b!=0{goto ay
}
az: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=z
ce=0
*_u8(a,uint32(aI+b))=uint8(ce)
Fn13642(m,l2)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
goto c
ay:base.MemoryCopy(m,aI,e,b)
goto az
L:base.MemoryCopy(m,aJ,e,b)
goto M
a:v=c
goto g
aa:ai=K+1
if uint32(ai)<uint32(f){K=ai
goto Z
}
n=ai
goto ab
ai:v=base.B2i32(j-n==10)
goto g
aj:if base.B2i32(B!=9)&base.B2i32(B!=32)!=0{c=g
goto a
}
if uint32(f)<=uint32(j){l=j
goto k
}
aW=e+b
aX=aW-j
O=j
aA:aY=int32(*_u8(a,uint32(O)))
if base.B2i32(aY!=32)&base.B2i32(aY!=9)!=0{l=O
goto k
}
aZ=1
a0=aX-aZ
if a0!=0{aX=a0
O=O+aZ
goto aA
}
l=aW
goto k
ao:v=base.B2i32(f-R==2)
goto g
ar:v=1
goto g
as:if uint32(f)<=uint32(i+1){c=h
goto a
}
ar=e+b
as=ar-i
W=1
aB:bn=i+W
cx=int32(*_u8(a,uint32(bn)))
if 9<uint32((cx-48)&255){at=W
C=bn
goto aC
}
bo=W+1
if as!=bo{W=bo
goto aB
}
at=as
C=i+as
aC:switch at-1{case 0,3:c=h
goto a
default:}
if 5<uint32(at){c=h
goto a
}
if f==C{goto aD
}
cy=int32(*_u8(a,uint32(C)))
if cy!=58{c=h
goto a
}
X=C+1
if uint32(f)<=uint32(X){r=X
goto x
}
bp=e+b
bq=bp+(C^ -1)
Y=X
aE:cz=int32(*_u8(a,uint32(Y)))
if 9<uint32((cz-48)&255){r=Y
goto x
}
br=1
bs=bq-br
if bs!=0{bq=bs
Y=Y+br
goto aE
}
r=bp
x:if r-X!=2{c=h
goto a
}
if uint32(f)<=uint32(r){au=r
goto y
}
bt=ar-r
Z=r
aF:bu=int32(*_u8(a,uint32(Z)))
if base.B2i32(bu!=32)&base.B2i32(bu!=9)!=0{au=Z
goto y
}
bv=1
bw=bt-bv
if bw!=0{bt=bw
Z=Z+bv
goto aF
}
au=ar
y:c=base.B2i32(au==f)
goto a
aD:v=1
goto g
z: *_i32(a,uint32(d))=e
Fn10898(m,0,2,8691366,d)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
Fn13803(m,ab)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
Fn13803(m,d+48)
a=m.M
cT=m.ExcPending
if cT!=0{goto b
}
*_i32(a,uint32(l2)+8)=1
goto c
W:if av==0{goto aG
}
ab=av
aH:D=Fn11462(m,(b+28)&-8)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
*_i32(a,uint32(D)+16)=b
*_i64(a,uint32(D)+8)=0
*_i64(a,uint32(D))=94489280513
bA=D+20
if b!=0{goto aI
}
aJ:bB=0
*_u8(a,uint32(b+bA))=uint8(bB)
*_i32(a,uint32(d)+48)=D
*_i32(a,uint32(d)+56)=262
df= *_i64(a,uint32(d)+48)
*_i64(a,uint32(d)+64)=df
dg= *_i64(a,uint32(d)+56)
*_i64(a,uint32(d)+72)=dg
cF=Fn12020(m,bB,ab,d+32,1,d- -64)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
if cF== -1{goto z
}
cH=int32(*_u8(a,uint32(d)+40))
if cH==0{goto z
}
Fn13803(m,ab)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
Fn13803(m,d+48)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
cK= *_i32(a,uint32(d)+40)
*_i32(a,uint32(l2)+8)=cK
dh= *_i64(a,uint32(d)+32)
*_i64(a,uint32(l2))=dh
goto c
aG:w=Fn11437(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
aa=w+20
if bN==2{goto aK
}
cC=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
*_u8(a,uint32(aa)+8)=uint8(cC)
de= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(aa))=de
by=9
bz=29
aL: *_i32(a,uint32(w)+16)=by
cD=0
*_u8(a,uint32(w+bz))=uint8(cD)
*_i32(a,uint32(d)+24)=262
*_i32(a,uint32(d)+16)=w
ab=d+16
goto aH
aK:cB= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(aa)+7)=cB
dd= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(aa))=dd
by=11
bz=31
goto aL
aI:base.MemoryCopy(m,bA,e,b)
goto aJ
X:base.MemoryCopy(m,bE,e,b)
goto Y
f:cZ=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
if cZ!=1{goto h
}
if bG!=0{goto h
}
if bF!=0{goto h
}
if ac==0{goto h
}
c0=Fn37990(m,8520356,ac)
a=m.M
if c0!=0{goto h
}
*_i32(a,uint32(d)+64)=e
c1=Fn9432(m)
a=m.M
c2=m.ExcPending
if c2!=0{goto b
}
*_i32(a,uint32(d)+48)=c1
c3= *_i32(a,uint32(d)+64)
c4=Fn9440(m,l2,d- -64,c3+b,d+48)
a=m.M
c5=m.ExcPending
if c5!=0{goto b
}
if c4==0{goto aM
}
aN:c9= *_i32(a,uint32(d)+48)
Fn9433(m,c9)
a=m.M
da=m.ExcPending
if da!=0{goto b
}
goto c
T:bH=0
Fn10898(m,bH,2,8405478,bH)
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
*_i32(a,uint32(l2)+8)=1
goto c
U:bI=6
goto V
h:G=Fn11462(m,(b+28)&-8)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
*_i32(a,uint32(G)+16)=b
*_i64(a,uint32(G)+8)=0
*_i64(a,uint32(G))=94489280513
bL=G+20
if b!=0{goto aO
}
aP: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=G
dc=0
*_u8(a,uint32(bL+b))=uint8(dc)
goto c
aM:bJ=0
Fn10898(m,bJ,8,8548535,bJ)
a=m.M
c6=m.ExcPending
if c6!=0{goto b
}
F=Fn11462(m,(b+28)&-8)
a=m.M
c7=m.ExcPending
if c7!=0{goto b
}
*_i32(a,uint32(F)+16)=b
*_i64(a,uint32(F)+8)=0
*_i64(a,uint32(F))=94489280513
bK=F+20
if b!=0{goto aQ
}
aR: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=F
c8=0
*_u8(a,uint32(bK+b))=uint8(c8)
goto aN
aQ:base.MemoryCopy(m,bK,e,b)
goto aR
aO:base.MemoryCopy(m,bL,e,b)
goto aP
}
func Fn14564(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aI,aJ,aK,aL,aM,ah,aN,d,F,aO,aP,aQ,aR,aS,G,n int32
var ai,w,aT,H,r,aU,aV,aW,I,aX,aY,J,s,aZ,aj,a0 int32
var a1,a2,k,K,a3,ak,a4,b,e,c,a5,a6,a7,L,o,al int32
var x,a8,N,t,a9,ba,bb,O,bc,bd,P,u,Q,R,be,bf int32
var bg,p,bh,S,bi,bj,i,y,T,am,bk,an,bl,bm,bn,bo int32
var z,U,A,V,ao,bp,ap,bq,br,aq,B,W,ar,bs,as,X int32
var at,bt,bu,bv,bw,bx,Y,by,au,v,C,Z,av,bz,aw,bA int32
var bB,ax,aa,ab,bC,bD,bE,bF,bG,bH,l,bI,ac,bJ,bK,h int32
var ay,bL,D,ad,az,aA,bM,aB,bN,bO,aC,bP,aD,bQ,bR,bS int32
var aE,bT,j,ae,E,af,aF,bU,aG,bV,bW,bX,bY,g,f,aH int32
var bZ,q,b0,ag,b1,b2 int32
_=aL
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto H
}
aK=m.G0
m.G0=aK-32
aL=Fn14597(m,l0,103,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
ah=Fn14735(m,l0,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if ah==0{goto n
}
d=ah
I:F= *_i32(a,uint32(d)+28)
if F!=0{goto J
}
K:aP= *_i32(a,uint32(l1)+28)
if F!=aP{goto o
}
aQ= *_i32(a,uint32(d)+44)
if 1<uint32(aQ-5){goto o
}
Fn14607(m,l0,l1,d,565,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn14716(m,l0,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
L:aj=Fn14735(m,l0,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aj!=0{d=aj
goto I
}
n:a1=Fn14731(m,l0,46)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
k=a1
M: *_i32(a,uint32(k))=l1
K= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(k)+4)=K
if K!=0{goto N
}
*_i32(a,uint32(l1)+12)=k
O: *_i32(a,uint32(l1)+16)=k
Fn14558(m,l0,k,k)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ak=Fn14735(m,l0,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if ak!=0{goto P
}
Q:q=Fn14731(m,l0,16)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(q))=l1
ag= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(q)+4)=ag
if ag!=0{goto R
}
*_i32(a,uint32(l1)+12)=q
S: *_i32(a,uint32(l1)+16)=q
Fn14560(m,l0,q,q)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
c:b2=m.G0
m.G0=b2+32
return
H:base.Wasm_trap_unreachable()
for{}
a:return
J:aO= *_i32(a,uint32(F))
if aO==46{k=d
goto M
}
goto K
o:G= *_i32(a,uint32(d)+44)
if 13<uint32(G){goto g
}
if int32(1)<<(uint(G)%32)&7948==0{goto T
}
*_i32(a,uint32(d))=l1
H= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+4)=H
if H==0{goto p
}
*_i32(a,uint32(H)+8)=d
q: *_i32(a,uint32(l1)+16)=d
U:s=1
d:if s!=0{goto L
}
aZ= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aZ)+12)=1
goto n
r: *_i32(a,uint32(d))=n
*_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d)+8)=w
*_i32(a,uint32(n)+12)=d
goto U
V: *_i32(a,uint32(n)+16)=d
goto r
p: *_i32(a,uint32(l1)+12)=d
goto q
g:r=0
aU= *_i32(a,uint32(d)+28)
if aU==r{s=r
goto d
}
aV=Fn14580(m,d)
a=m.M
if aV==0{s=r
goto d
}
aW=Fn14583(m,d)
a=m.M
if aW==0{s=r
goto d
}
I= *_i32(a,uint32(d)+28)
if I!=0{goto W
}
X:aY=int32(*_u8(a,uint32(I)+9))
if aY&224==0{s=r
goto d
}
*_i32(a,uint32(d))=l1
J= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+4)=J
if J==0{goto p
}
*_i32(a,uint32(J)+8)=d
goto q
T:if G!=13{goto g
}
n=l1
Y:if n==0{goto g
}
ai= *_i32(a,uint32(n))
if ai!=0{n=ai
goto Y
}
w= *_i32(a,uint32(n)+12)
if w==0{goto V
}
aT= *_i32(a,uint32(w)+44)
if aT==13{goto g
}
*_i32(a,uint32(w)+4)=d
goto r
W:aX= *_i32(a,uint32(I))
if aX!=0{s=r
goto d
}
goto X
N: *_i32(a,uint32(K)+8)=k
goto O
P:b=ak
e=0
c=0
Z:a5= *_i32(a,uint32(b)+28)
a6= *_i32(a,uint32(l1)+28)
if a5==a6{goto aa
}
L= *_i32(a,uint32(b)+44)
if 13<uint32(L){goto h
}
if int32(1)<<(uint(L)%32)&7948==0{goto ab
}
*_i32(a,uint32(b))=l1
N= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=N
if N==0{goto s
}
*_i32(a,uint32(N)+8)=b
t: *_i32(a,uint32(l1)+16)=b
ac:u=1
e:if u!=0{g=e
f=c
goto b
}
Q= *_i32(a,uint32(b)+28)
if Q==0{goto u
}
R= *_i32(a,uint32(Q))
if R!=72{goto ad
}
bt= *_i32(a,uint32(b)+44)
if bt!=5{goto f
}
if c==0{goto ae
}
if e==0{goto af
}
Fn14716(m,l0,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
au= *_i32(a,uint32(e)+28)
if au==0{g=e
f=c
goto b
}
v=e
C=au
ag:Z= *_i32(a,uint32(l0)+68)
av= *_i32(a,uint32(C)+16)
if av&1!=0{goto ah
}
if av&16!=0{goto v
}
*_i32(a,uint32(Z)+16)=0
v:aw= *_i32(a,uint32(C)+20)
if aw==0{goto j
}
bA= *_i32(a,uint32(v)+44)
if bA==7{goto j
}
*_i32(a,uint32(Z)+72)=v
m.T0[aw].(func(*base.Module,int32,int32,int32))(m,l0,v,l2)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
j:g=v
f=c
b:aH=Fn14735(m,l0,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if aH!=0{b=aH
e=g
c=f
goto Z
}
if f!=0{goto c
}
goto Q
k:Fn14716(m,l0,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
g=e
f=c
goto b
f:Fn14607(m,l0,l1,b,565,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto k
aa:a7= *_i32(a,uint32(b)+44)
if a7==5{goto k
}
if c!=0{goto k
}
goto f
w: *_i32(a,uint32(b))=o
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=x
*_i32(a,uint32(o)+12)=b
goto ac
ai: *_i32(a,uint32(o)+16)=b
goto w
s: *_i32(a,uint32(l1)+12)=b
goto t
h:t=0
a9= *_i32(a,uint32(b)+28)
if a9==t{u=t
goto e
}
ba=Fn14580(m,b)
a=m.M
if ba==0{u=t
goto e
}
bb=Fn14583(m,b)
a=m.M
if bb==0{u=t
goto e
}
O= *_i32(a,uint32(b)+28)
if O!=0{goto aj
}
ak:bd=int32(*_u8(a,uint32(O)+9))
if bd&224==0{u=t
goto e
}
*_i32(a,uint32(b))=l1
P= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=P
if P==0{goto s
}
*_i32(a,uint32(P)+8)=b
goto t
ab:if L!=13{goto h
}
o=l1
al:if o==0{goto h
}
al= *_i32(a,uint32(o))
if al!=0{o=al
goto al
}
x= *_i32(a,uint32(o)+12)
if x==0{goto ai
}
a8= *_i32(a,uint32(x)+44)
if a8==13{goto h
}
*_i32(a,uint32(x)+4)=b
goto w
aj:bc= *_i32(a,uint32(O))
if bc!=0{u=t
goto e
}
goto ak
l: *_i32(a,uint32(j))=l1
ae= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(j)+4)=ae
if ae!=0{goto am
}
*_i32(a,uint32(l1)+12)=j
an: *_i32(a,uint32(l1)+16)=j
E= *_i32(a,uint32(j)+28)
if E==0{goto c
}
af= *_i32(a,uint32(l0)+68)
aF= *_i32(a,uint32(E)+16)
if aF&1!=0{goto ao
}
if aF&16!=0{goto x
}
*_i32(a,uint32(af)+16)=0
x:aG= *_i32(a,uint32(E)+20)
if aG==0{goto c
}
bV= *_i32(a,uint32(j)+44)
if bV==7{goto c
}
*_i32(a,uint32(af)+72)=j
m.T0[aG].(func(*base.Module,int32,int32,int32))(m,l0,j,l2)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto c
y:aD=Fn14731(m,l0,16)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(l0)+96)
if bR!=1{goto ap
}
aq:aE= *_i32(a,uint32(l0)+68)
bT= *_i32(a,uint32(aE)+32)
*_i32(a,uint32(aE)+32)=bT& -1169
j=aD
goto l
z:aC= *_i32(a,uint32(l0)+68)
bP= *_i32(a,uint32(aC)+32)
*_i32(a,uint32(aC)+32)=bP& -1169
j=b
goto l
u:if b==0{goto ar
}
ax= *_i32(a,uint32(b)+44)
if ax==5{goto as
}
aa=base.B2i32(ax==7)
A:if aa==0{goto B
}
ab= *_i32(a,uint32(b)+28)
if ab==0{goto B
}
bC=int32(*_u8(a,uint32(ab)+16))
if bC&4!=0{goto at
}
if c==0{goto au
}
bF= *_i32(a,uint32(ab))
if bF==38{goto f
}
bG= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(bG)+12)=1
av:if e==0{goto aw
}
Fn14607(m,l0,l1,b,615,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(e)+44)
if bK!=7{h=e
goto m
}
*_i32(a,uint32(e)+44)=5
h=e
m:ay= *_i32(a,uint32(l0)+68)
bL= *_i32(a,uint32(ay)+32)
*_i32(a,uint32(ay)+32)=bL&58512
D= *_i32(a,uint32(h)+28)
if D==0{g=h
f=c
goto b
}
ad= *_i32(a,uint32(l0)+68)
az= *_i32(a,uint32(D)+16)
if az&1!=0{goto ax
}
if az&16!=0{goto C
}
*_i32(a,uint32(ad)+16)=0
C:aB= *_i32(a,uint32(D)+20)
if aB==0{g=h
f=c
goto b
}
bN= *_i32(a,uint32(h)+44)
if bN==7{g=h
f=c
goto b
}
*_i32(a,uint32(ad)+72)=h
m.T0[aB].(func(*base.Module,int32,int32,int32))(m,l0,h,l2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
g=h
f=c
goto b
ad:if R!=39{goto ay
}
bn= *_i32(a,uint32(b)+44)
if bn!=5{goto f
}
if c!=0{goto az
}
z=b
aA: *_i32(a,uint32(b))=l1
U= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=U
if U!=0{goto aB
}
*_i32(a,uint32(l1)+12)=b
aC: *_i32(a,uint32(l1)+16)=b
A= *_i32(a,uint32(b)+28)
if A==0{goto i
}
V= *_i32(a,uint32(l0)+68)
ao= *_i32(a,uint32(A)+16)
if ao&1!=0{goto aD
}
if ao&16!=0{goto D
}
*_i32(a,uint32(V)+16)=0
D:ap= *_i32(a,uint32(A)+20)
if ap==0{goto i
}
bq= *_i32(a,uint32(b)+44)
if bq==7{goto i
}
*_i32(a,uint32(V)+72)=b
m.T0[ap].(func(*base.Module,int32,int32,int32))(m,l0,b,l2)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
i:aq= *_i32(a,uint32(z)+12)
if aq==0{goto aE
}
B=aq
W=e
aF:ar= *_i32(a,uint32(B)+28)
if ar!=0{goto aG
}
X=W
aH:at= *_i32(a,uint32(B)+8)
if at!=0{B=at
W=X
goto aF
}
g=X
f=z
goto b
ay:if R!=16{goto u
}
be= *_i32(a,uint32(b)+44)
if be!=5{goto f
}
bf= *_i32(a,uint32(l0)+76)
if bf!=0{goto z
}
if c==0{goto z
}
bg= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(bg)+12)=1
if e==0{goto aI
}
bj= *_i32(a,uint32(e)+44)
if bj!=7{i=e
goto E
}
*_i32(a,uint32(e)+44)=5
i=e
E:y= *_i32(a,uint32(i)+28)
if y==0{g=i
f=c
goto b
}
T= *_i32(a,uint32(l0)+68)
am= *_i32(a,uint32(y)+16)
if am&1!=0{goto aJ
}
if am&16!=0{goto F
}
*_i32(a,uint32(T)+16)=0
F:an= *_i32(a,uint32(y)+20)
if an==0{g=i
f=c
goto b
}
bl= *_i32(a,uint32(i)+44)
if bl==7{g=i
f=c
goto b
}
*_i32(a,uint32(T)+72)=i
m.T0[an].(func(*base.Module,int32,int32,int32))(m,l0,i,l2)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
g=i
f=c
goto b
aI:p=Fn14731(m,l0,72)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(p))=c
S= *_i32(a,uint32(c)+16)
*_i32(a,uint32(p)+4)=S
if S!=0{goto aK
}
*_i32(a,uint32(c)+12)=p
aL: *_i32(a,uint32(c)+16)=p
Fn14607(m,l0,l1,p,583,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
i=p
goto E
aK: *_i32(a,uint32(S)+8)=p
goto aL
aJ: *_i32(a,uint32(T)+8)=0
bk= *_i32(a,uint32(y)+20)
if bk!=0{goto F
}
g=i
f=c
goto b
az:Fn14607(m,l0,l1,b,567,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
z=c
goto aA
aB: *_i32(a,uint32(U)+8)=b
goto aC
aD: *_i32(a,uint32(V)+8)=0
bp= *_i32(a,uint32(A)+20)
if bp!=0{goto D
}
goto i
aE:g=e
f=z
goto b
aG:bs= *_i32(a,uint32(ar))
if bs==72{goto aM
}
as=W
aN:X=as
goto aH
aM:as=B
goto aN
ae:Fn14607(m,l0,l1,b,565,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn14731(m,l0,16)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
j=bw
goto l
G: *_i32(a,uint32(c)+16)=b
v=b
C=Q
goto ag
aO: *_i32(a,uint32(c)+12)=b
goto G
af: *_i32(a,uint32(b))=c
Y= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=Y
if Y==0{goto aO
}
*_i32(a,uint32(Y)+8)=b
goto G
ah: *_i32(a,uint32(Z)+8)=0
bz= *_i32(a,uint32(C)+20)
if bz!=0{goto v
}
goto j
B:bH= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(bH)+12)=1
if c==0{goto y
}
goto av
ar:aa=0
goto A
as:aa=1
goto A
at:Fn14538(m,l0,l1,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
g=e
f=c
goto b
au:bE= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(bE)+12)=1
goto y
aw:l=Fn14731(m,l0,72)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(l))=c
ac= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l)+4)=ac
if ac==0{*_i32(a,uint32(c)+12)=l
*_i32(a,uint32(c)+16)=l
h=l
goto m
}
*_i32(a,uint32(ac)+8)=l
*_i32(a,uint32(c)+16)=l
h=l
goto m
ax:aA=0
*_i32(a,uint32(ad)+8)=aA
bM= *_i32(a,uint32(D)+20)
if bM==aA{g=h
f=c
goto b
}
goto C
ap:Fn14607(m,l0,l1,aD,583,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto aq
am: *_i32(a,uint32(ae)+8)=j
goto an
ao: *_i32(a,uint32(af)+8)=0
bU= *_i32(a,uint32(E)+20)
if bU!=0{goto x
}
goto c
R: *_i32(a,uint32(ag)+8)=q
goto S
}
func Fn14689(m*base.Module,l0 int32,l1 int32){a:=m.M
var es,et,eu,y,z,c,r,bD,bE,bF,ev,bG,bH,A,bI,ew int32
var bJ,bK,ex,bL,bM,ey,bN,au,bO,S,bP,bQ,ez,eA,eB,bR int32
var eC,bS,bT,T,bU,eD,bV,U,s,eE,B,bW,eF,bX,eG,av int32
var eH,eI,V,bY,bZ,aw,ax,W,b0,eJ,eK,eL,ay,az,aA,b1 int32
var aB,b2,b3,eM,eN,eO,b4,b5,b6,C,D,eP,E,b7,eQ,b8 int32
var eR,aC,eS,eT,X,b9,ca,aD,aE,Y,cb,eU,eV,eW,aF,aG int32
var aH,cc,aI,cd,ce,eX,eY,eZ,cf,cg,ch,F,e0,e1,ci,e2 int32
var cj,d,ck,e3,cl,Z,cm,e4,cn,aa,t,e5,G,co,e6,cp int32
var e7,aJ,e8,e9,ab,cq,cr,aK,aL,ac,cs,fa,fb,fc,aM,aN int32
var aO,ct,aP,cu,cv,fd,fe,ff,cw,cx,cy,H,I,fg,J,cz int32
var fh,cA,fi,aQ,fj,fk,ad,cB,cC,aR,aS,ae,cD,fl,fm,fn int32
var aT,aU,aV,cE,aW,cF,cG,fo,fp,fq,cH,cI,cJ,K,u,aX int32
var L,fr,fs,ft,v,fu,aY,aZ,fv,fw,b,a0,i,fx,N,fy int32
var fz,fA,a1,fB,fC,fD,fE,fF,fG,cK,j,cL,af,fH,a2,cM int32
var ag,cN,fI,cO,a3,ah,cP,cQ,fJ,fK,fL,cR,cS,cT,cU,a4 int32
var cV,fM,a5,fN,fO,cW,cX,fP,fQ,cY,cZ,c0,c1,a6,c2,a7 int32
var a8,c3,c4,a9,c5,c6,c7,c8,c9,da,fR,ai,ba,bb,bc,db int32
var fS,aj,bd,dc,fT,fU,dd,fV,de,fW,df,fX,dg,ak,dh,fY int32
var di,k,dj,al,dk,fZ,dl,be,am,dm,dn,f0,f1,f2,do,dp int32
var dq,dr,bf,ds,f3,bg,f4,f5,dt,du,f6,f7,dv,dw,an,dx int32
var dy,f8,f9,ga,dz,dA,dB,dC,bh,dD,gb,bi,gc,gd,dE,dF int32
var ge,gf,dG,dH,w,gg,O,dI,gh,dJ,gi,bj,gj,gk,ao,dK int32
var dL,bk,bl,ap,dM,gl,gm,gn,bm,bn,bo,dN,bp,dO,dP,gp int32
var gq,gr,dQ,dR,dS,P,aq,dT,dU,gs,gt,gu,dV,dW,dX,dY int32
var bq,dZ,gv,br,gw,gx,d0,d1,gy,gz,d2,d3,d4,h,gA,d5 int32
var gB,e,gC,gD,gE,gF,gG,gH,gI,gJ,d6,l,gK,n,gL,gM int32
var bs,d7,gN,o,gO,d8,gP,ar,bt,Q,gQ,gR,gS,bu,as,d9 int32
var ea,gT,gU,gV,eb,ec,ed,ee,bv,ef,gW,bw,gX,gY,eg,eh int32
var gZ,g0,ei,ej,x,g1,g2,g3,ek,g4,p,g5,g6,bx,el,g7 int32
var f,at,by,R,g8,g9,ha,bz,hb,hc,bA,hd,em,bB,g,q int32
var en,bC,he,eo,hf,ep,eq,hg,er,hh int32
_,_,_,_,_,_,_,_=eE,eP,e5,fg,fv,fE,gg,hb
es=m.G0
et=m.G4
if es-et<65536{goto N
}
eu=m.G0
y=eu-16
m.G0=y
if l1==0{goto b
}
z= *_i32(a,uint32(l0)+68)
c=l1
r=0
i:bD= *_i32(a,uint32(c)+28)
if bD==0{goto d
}
bE= *_i32(a,uint32(bD))
if bE==48{goto O
}
bS=bE
P:if bS!=80{goto d
}
bT= *_i32(a,uint32(c)+20)
if bT!=0{goto Q
}
R:U=0
S:if U==0{goto d
}
s= *_i32(a,uint32(U)+24)
if s==0{goto d
}
eE=9436697
B=0
if s==B{av=B
goto v
}
bW=0
eF=int32(*_u8(a,uint32(s)))
if eF==bW{av=bW
goto v
}
bX=1
eG=Fn37997(m,s+bX)
a=m.M
av=eG+bX
v:eH=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if eH==0{V=B
goto T
}
eI=Fn37997(m,9436698)
a=m.M
V=eI+1
T:bY=av-V
if bY<0{C=B
goto k
}
bZ=1
aw=s+bZ
ax=B
U:W=s+ax
b0=int32(*_i8(a,uint32(W)))
eJ=Fn14713(m,b0)
a=m.M
eK=int32(*(*int8)(unsafe.Add(a,_consts[79])))
eL=Fn14713(m,eK)
a=m.M
if eJ==eL{goto V
}
b4=V
W:if b4==0{C=W
goto k
}
b5=1
b6=ax+b5
if b6!=bY+bZ{aw=aw+b5
ax=b6
goto U
}
C=0
k:if C==0{goto d
}
D= *_i32(a,uint32(U)+24)
eP=9436711
E=0
if D==E{aC=E
goto w
}
b7=0
eQ=int32(*_u8(a,uint32(D)))
if eQ==b7{aC=b7
goto w
}
b8=1
eR=Fn37997(m,D+b8)
a=m.M
aC=eR+b8
w:eS=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if eS==0{X=E
goto X
}
eT=Fn37997(m,9436712)
a=m.M
X=eT+1
X:b9=aC-X
if b9<0{F=E
goto l
}
ca=1
aD=D+ca
aE=E
Y:Y=D+aE
cb=int32(*_i8(a,uint32(Y)))
eU=Fn14713(m,cb)
a=m.M
eV=int32(*(*int8)(unsafe.Add(a,_consts[80])))
eW=Fn14713(m,eV)
a=m.M
if eU==eW{goto Z
}
cf=X
aa:if cf==0{F=Y
goto l
}
cg=1
ch=aE+cg
if ch!=b9+ca{aD=aD+cg
aE=ch
goto Y
}
F=0
l:if F==0{goto d
}
Fn14528(m,l0,c,84,0,1)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
Fn14691(m,l0,c)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
ci= *_i32(a,uint32(c)+12)
if ci!=0{goto ab
}
ac:cj= *_i32(a,uint32(c)+8)
if cj==0{goto b
}
d=cj
ad:ck= *_i32(a,uint32(d)+28)
if ck==0{b=d
goto e
}
e3= *_i32(a,uint32(ck))
if e3!=80{b=d
goto e
}
cl= *_i32(a,uint32(d)+20)
if cl!=0{goto ae
}
af:aa=0
ag:if aa==0{b=d
goto e
}
t= *_i32(a,uint32(aa)+24)
if t==0{b=d
goto e
}
e5=9436697
G=0
if t==G{aJ=G
goto x
}
co=0
e6=int32(*_u8(a,uint32(t)))
if e6==co{aJ=co
goto x
}
cp=1
e7=Fn37997(m,t+cp)
a=m.M
aJ=e7+cp
x:e8=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if e8==0{ab=G
goto ah
}
e9=Fn37997(m,9436698)
a=m.M
ab=e9+1
ah:cq=aJ-ab
if cq<0{H=G
goto m
}
cr=1
aK=t+cr
aL=G
ai:ac=t+aL
cs=int32(*_i8(a,uint32(ac)))
fa=Fn14713(m,cs)
a=m.M
fb=int32(*(*int8)(unsafe.Add(a,_consts[79])))
fc=Fn14713(m,fb)
a=m.M
if fa==fc{goto aj
}
cw=ab
ak:if cw==0{H=ac
goto m
}
cx=1
cy=aL+cx
if cy!=cq+cr{aK=aK+cx
aL=cy
goto ai
}
H=0
m:if H==0{b=d
goto e
}
I= *_i32(a,uint32(aa)+24)
fg=9436711
J=0
if I==J{aQ=J
goto y
}
cz=0
fh=int32(*_u8(a,uint32(I)))
if fh==cz{aQ=cz
goto y
}
cA=1
fi=Fn37997(m,I+cA)
a=m.M
aQ=fi+cA
y:fj=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if fj==0{ad=J
goto al
}
fk=Fn37997(m,9436712)
a=m.M
ad=fk+1
al:cB=aQ-ad
if cB<0{K=J
goto n
}
cC=1
aR=I+cC
aS=J
am:ae=I+aS
cD=int32(*_i8(a,uint32(ae)))
fl=Fn14713(m,cD)
a=m.M
fm=int32(*(*int8)(unsafe.Add(a,_consts[80])))
fn=Fn14713(m,fm)
a=m.M
if fl==fn{goto an
}
cH=ad
ao:if cH==0{K=ae
goto n
}
cI=1
cJ=aS+cI
if cJ!=cB+cC{aR=aR+cI
aS=cJ
goto am
}
K=0
n:if K==0{b=d
goto e
}
u= *_i32(a,uint32(d)+8)
aX= *_i32(a,uint32(d)+4)
if aX!=0{goto ap
}
aq:if u!=0{goto ar
}
as:L= *_i32(a,uint32(d))
if L==0{goto z
}
fr= *_i32(a,uint32(L)+12)
if d==fr{goto at
}
au:fs= *_i32(a,uint32(L)+16)
if fs!=d{goto z
}
ft= *_i32(a,uint32(d)+4)
*_i32(a,uint32(L)+16)=ft
z: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
v=Fn14724(m,z)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
*_i32(a,uint32(v))=c
aY= *_i32(a,uint32(c)+16)
*_i32(a,uint32(v)+4)=aY
if aY!=0{goto av
}
*_i32(a,uint32(c)+12)=v
*_i32(a,uint32(c)+16)=v
aw: *_i32(a,uint32(d))=c
aZ= *_i32(a,uint32(c)+16)
*_i32(a,uint32(d)+4)=aZ
if aZ!=0{goto ax
}
*_i32(a,uint32(c)+12)=d
*_i32(a,uint32(c)+16)=d
ay:fv=Fn14692(m,l0,d)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
if u!=0{d=u
goto ad
}
b:m.G0=y+16
return
N:base.Wasm_trap_unreachable()
for{}
az:goto b
e:a0=0
i= *_i32(a,uint32(b)+28)
if i==a0{af=a0
goto A
}
fx=int32(*_u8(a,uint32(i)+16))
if fx&8==0{j=i
goto h
}
N= *_i32(a,uint32(b)+12)
if N==0{j=i
goto h
}
fy= *_i32(a,uint32(N)+8)
if fy!=0{j=i
goto h
}
fz= *_i32(a,uint32(N)+44)
if fz!=4{j=i
goto h
}
fA= *_i32(a,uint32(N)+40)
a1= *_i32(a,uint32(N)+36)
switch fA+(a1^ -1){case 0:goto aA
case 1:goto aB
default:j=i
}
h:cL= *_i32(a,uint32(j))
if cL==68{goto j
}
if cL==103{goto j
}
af=j
A:fH= *_i32(a,uint32(b)+44)
if fH==2{goto j
}
if af==0{goto o
}
a2= *_i32(a,uint32(af))
if a2==100{goto p
}
if a2!=62{goto aC
}
cM= *_i32(a,uint32(b)+20)
if cM!=0{goto aD
}
aE:a3=0
aF:if a3==0{goto o
}
ah= *_i32(a,uint32(a3)+24)
if ah==0{goto o
}
cP=8461279
cQ=int32(*_i8(a,uint32(ah)))
fJ=Fn14713(m,cQ)
a=m.M
fK=int32(*(*int8)(unsafe.Add(a,_consts[81])))
fL=Fn14713(m,fK)
a=m.M
if fJ==fL{goto aG
}
cW=ah
cX=cP
aH:fP=int32(*_i8(a,uint32(cW)))
fQ=int32(*_i8(a,uint32(cX)))
if fQ<fP{goto aI
}
cY= -1
aJ:cZ=cY
aK:if cZ==0{goto j
}
o:c0= *_i32(a,uint32(b)+28)
if c0==0{goto B
}
c1= *_i32(a,uint32(c0)+4)
a6=int32(*_u8(a,uint32(c1)))
c2=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if a6==c2{goto aL
}
c6=a6
c7=c2
aM:if base.I32_extend8_s(c7)<base.I32_extend8_s(c6){goto aN
}
c8= -1
aO:c9=c8
aP:if c9!=0{goto B
}
da=0
Fn14607(m,l0,da,b,624,da)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
ai= *_i32(a,uint32(b)+12)
if ai==0{goto j
}
ba= *_i32(a,uint32(b)+16)
bb= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ba)+8)=bb
bc= *_i32(a,uint32(b))
if bb!=0{goto aQ
}
*_i32(a,uint32(bc)+16)=ba
aR:db= *_i32(a,uint32(b)+4)
if db!=0{goto aS
}
*_i32(a,uint32(bc)+12)=ai
aT:aj= *_i32(a,uint32(b)+12)
if aj!=0{goto aU
}
aV: *_i64(a,uint32(b)+8)=0
Fn14716(m,l0,b)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
if aj!=0{c=aj
goto i
}
goto b
d:b=c
goto e
O:bF=Fn14727(m,l0)
a=m.M
if bF==0{goto C
}
ev=Fn14629(m,bF,8707415)
a=m.M
if ev==0{goto C
}
au=1
D:if au==0{goto b
}
bO= *_i32(a,uint32(c)+20)
if bO!=0{goto aW
}
aX:Fn14720(m,l0,c)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
bR= *_i32(a,uint32(c)+28)
if bR==0{goto d
}
eC= *_i32(a,uint32(bR))
bS=eC
goto P
C:bG=Fn14729(m,l0)
a=m.M
if bG==0{goto r
}
bH= *_i32(a,uint32(bG)+12)
if bH==0{goto r
}
A=bH
aY:bI= *_i32(a,uint32(A)+28)
if bI==0{goto c
}
ew= *_i32(a,uint32(bI))
if ew!=68{goto c
}
bJ=Fn14626(m,A,87)
a=m.M
if bJ==0{goto c
}
bK= *_i32(a,uint32(bJ)+24)
if bK==0{goto c
}
ex=Fn14444(m,bK,8642778)
a=m.M
if ex!=0{goto c
}
bL=Fn14626(m,A,36)
a=m.M
if bL==0{goto c
}
bM= *_i32(a,uint32(bL)+24)
if bM==0{goto c
}
ey=Fn14447(m,bM,8504967)
a=m.M
if ey==0{goto c
}
au=1
goto D
r:au=0
goto D
c:bN= *_i32(a,uint32(A)+8)
if bN!=0{A=bN
goto aY
}
goto r
aW:S=bO
aZ:bP= *_i32(a,uint32(S))
bQ= *_i32(a,uint32(S)+20)
if bQ!=0{goto a0
}
a1:Fn14611(m,l0,c,S,623)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
a2:if bP!=0{S=bP
goto aZ
}
goto aX
a0:ez=Fn37990(m,bQ,8565601)
a=m.M
if ez==0{goto a2
}
goto a1
a:return
Q:T=bT
a3:bU= *_i32(a,uint32(T)+4)
if bU==0{goto a4
}
eD= *_i32(a,uint32(bU))
if eD==145{U=T
goto S
}
a4:bV= *_i32(a,uint32(T))
if bV!=0{T=bV
goto a3
}
goto R
V:ay=V
az=aw
aA=9436698
b1=b0
a5:if b1&255==0{C=W
goto k
}
if ay==0{C=W
goto k
}
aB=1
b2=ay-aB
b3=int32(*_i8(a,uint32(az)))
eM=Fn14713(m,b3)
a=m.M
eN=int32(*_i8(a,uint32(aA)))
eO=Fn14713(m,eN)
a=m.M
if eO==eM{ay=b2
az=az+aB
aA=aA+aB
b1=b3
goto a5
}
b4=b2
goto W
Z:aF=X
aG=aD
aH=9436712
cc=cb
a6:if cc&255==0{F=Y
goto l
}
if aF==0{F=Y
goto l
}
aI=1
cd=aF-aI
ce=int32(*_i8(a,uint32(aG)))
eX=Fn14713(m,ce)
a=m.M
eY=int32(*_i8(a,uint32(aH)))
eZ=Fn14713(m,eY)
a=m.M
if eZ==eX{aF=cd
aG=aG+aI
aH=aH+aI
cc=ce
goto a6
}
cf=cd
goto aa
ab:Fn14689(m,l0,ci)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
goto ac
ae:Z=cl
a7:cm= *_i32(a,uint32(Z)+4)
if cm==0{goto a8
}
e4= *_i32(a,uint32(cm))
if e4==145{aa=Z
goto ag
}
a8:cn= *_i32(a,uint32(Z))
if cn!=0{Z=cn
goto a7
}
goto af
aj:aM=ab
aN=aK
aO=9436698
ct=cs
a9:if ct&255==0{H=ac
goto m
}
if aM==0{H=ac
goto m
}
aP=1
cu=aM-aP
cv=int32(*_i8(a,uint32(aN)))
fd=Fn14713(m,cv)
a=m.M
fe=int32(*_i8(a,uint32(aO)))
ff=Fn14713(m,fe)
a=m.M
if ff==fd{aM=cu
aN=aN+aP
aO=aO+aP
ct=cv
goto a9
}
cw=cu
goto ak
an:aT=ad
aU=aR
aV=9436712
cE=cD
ba:if cE&255==0{K=ae
goto n
}
if aT==0{K=ae
goto n
}
aW=1
cF=aT-aW
cG=int32(*_i8(a,uint32(aU)))
fo=Fn14713(m,cG)
a=m.M
fp=int32(*_i8(a,uint32(aV)))
fq=Fn14713(m,fp)
a=m.M
if fq==fo{aT=cF
aU=aU+aW
aV=aV+aW
cE=cG
goto ba
}
cH=cF
goto ao
ap: *_i32(a,uint32(aX)+8)=u
goto aq
ar: *_i32(a,uint32(u)+4)=aX
goto as
at: *_i32(a,uint32(L)+12)=u
goto au
av: *_i32(a,uint32(aY)+8)=v
*_i32(a,uint32(c)+16)=v
goto aw
ax: *_i32(a,uint32(aZ)+8)=d
*_i32(a,uint32(c)+16)=d
goto ay
p:er=Fn14692(m,l0,b)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
if er!=0{c=er
goto i
}
goto az
j:eq=Fn14530(m,l0,b)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
if eq!=0{c=eq
goto i
}
goto b
aB: *_i32(a,uint32(y)+12)=0
fD= *_i32(a,uint32(z)+84)
fE=Fn14453(m,fD+a1,y+12)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
fG= *_i32(a,uint32(y)+12)
if fG==160{goto p
}
cK= *_i32(a,uint32(b)+28)
if cK==0{af=a0
goto A
}
j=cK
goto h
aA:fB= *_i32(a,uint32(z)+84)
fC=int32(*_u8(a,uint32(fB+a1)))
if fC==32{goto p
}
j=i
goto h
aC:if a2==36{goto p
}
goto o
aD:ag=cM
bb:cN= *_i32(a,uint32(ag)+4)
if cN==0{goto bc
}
fI= *_i32(a,uint32(cN))
if fI==124{a3=ag
goto aF
}
bc:cO= *_i32(a,uint32(ag))
if cO!=0{ag=cO
goto bb
}
goto aE
aG:cR=ah
cS=cP
cT=cQ
bd:if cT&255==0{goto be
}
cU=1
a4=cR+cU
cV=int32(*_i8(a,uint32(a4)))
fM=Fn14713(m,cV)
a=m.M
a5=cS+cU
fN=int32(*_i8(a,uint32(a5)))
fO=Fn14713(m,fN)
a=m.M
if fM==fO{cR=a4
cS=a5
cT=cV
goto bd
}
cW=a4
cX=a5
goto aH
be:cZ=0
goto aK
aI:cY=1
goto aJ
B:fU= *_i32(a,uint32(b)+12)
if fU==0{goto bf
}
df= *_i32(a,uint32(b)+28)
if df==0{goto bg
}
fX= *_i32(a,uint32(df))
if fX!=80{goto bh
}
dg= *_i32(a,uint32(b)+20)
if dg!=0{goto bi
}
bj:k=0
bk:dj= *_i32(a,uint32(b)+20)
if dj!=0{goto bl
}
bm:be=0
bn:if k==0{goto s
}
am= *_i32(a,uint32(k)+24)
if am==0{goto s
}
dm=8511043
dn=int32(*_i8(a,uint32(am)))
f0=Fn14713(m,dn)
a=m.M
f1=int32(*(*int8)(unsafe.Add(a,_consts[83])))
f2=Fn14713(m,f1)
a=m.M
if f0==f2{goto bo
}
dt=am
du=dm
bp:f6=int32(*_i8(a,uint32(dt)))
f7=int32(*_i8(a,uint32(du)))
if f7<f6{goto bq
}
dv= -1
br:dw=dv
bs:if dw==0{goto t
}
an= *_i32(a,uint32(k)+24)
if an==0{goto s
}
dx=8680202
dy=int32(*_i8(a,uint32(an)))
f8=Fn14713(m,dy)
a=m.M
f9=int32(*(*int8)(unsafe.Add(a,_consts[84])))
ga=Fn14713(m,f9)
a=m.M
if f8==ga{goto bt
}
dE=an
dF=dx
bu:ge=int32(*_i8(a,uint32(dE)))
gf=int32(*_i8(a,uint32(dF)))
if gf<ge{goto bv
}
dG= -1
bw:dH=dG
bx:if dH==0{goto t
}
s:if be==0{goto u
}
w= *_i32(a,uint32(be)+24)
if w==0{goto u
}
gg=9360621
O=0
if w==O{bj=O
goto E
}
dI=0
gh=int32(*_u8(a,uint32(w)))
if gh==dI{bj=dI
goto E
}
dJ=1
gi=Fn37997(m,w+dJ)
a=m.M
bj=gi+dJ
E:gj=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if gj==0{ao=O
goto by
}
gk=Fn37997(m,9360622)
a=m.M
ao=gk+1
by:dK=bj-ao
if dK<0{P=O
goto q
}
dL=1
bk=w+dL
bl=O
bz:ap=w+bl
dM=int32(*_i8(a,uint32(ap)))
gl=Fn14713(m,dM)
a=m.M
gm=int32(*(*int8)(unsafe.Add(a,_consts[85])))
gn=Fn14713(m,gm)
a=m.M
if gl==gn{goto bA
}
dQ=ao
bB:if dQ==0{P=ap
goto q
}
dR=1
dS=bl+dR
if dS!=dK+dL{bk=bk+dR
bl=dS
goto bz
}
P=0
q:if P==0{goto u
}
if k!=0{goto t
}
h=118
F:Fn14528(m,l0,b,61,0,1)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
if r==0{goto G
}
d5= *_i32(a,uint32(r)+28)
if d5==0{goto G
}
gB= *_i32(a,uint32(d5))
if gB==h{o=r
goto bC
}
G:e=27832384
bD:gC= *_i32(a,uint32(e-96))
if gC==h{goto bE
}
gD= *_i32(a,uint32(e+-64))
if gD==h{goto bF
}
gE= *_i32(a,uint32(e-32))
if gE==h{goto bG
}
gF= *_i32(a,uint32(e))
if gF==h{d6=e
goto H
}
gG= *_i32(a,uint32(e+32))
if gG==h{goto bH
}
gH= *_i32(a,uint32(e- -64))
if gH==h{goto bI
}
gI= *_i32(a,uint32(e+96))
if gI==h{goto bJ
}
gJ= *_i32(a,uint32(e+128))
if gJ==h{goto bK
}
if uint32(e+160)<27837152{e=e+256
goto bD
}
l=0
f:gK= *_i32(a,uint32(l))
n=Fn14731(m,l0,gK)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
gM= *_i32(a,uint32(b)+4)
*_i32(a,uint32(n)+4)=gM
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(n)+8)=b
bs= *_i32(a,uint32(b))
*_i32(a,uint32(n))=bs
d7= *_i32(a,uint32(n)+4)
if d7!=0{goto bL
}
bM:gN= *_i32(a,uint32(bs)+12)
if b==gN{goto bN
}
bO:o=n
bC:Fn14691(m,l0,b)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
d8= *_i32(a,uint32(b)+12)
if d8!=0{goto bP
}
bQ:ar= *_i32(a,uint32(b)+8)
bt= *_i32(a,uint32(b)+4)
if bt!=0{goto bR
}
bS:if ar!=0{goto bT
}
bU:Q= *_i32(a,uint32(b))
if Q==0{goto I
}
gQ= *_i32(a,uint32(Q)+12)
if b==gQ{goto bV
}
bW:gR= *_i32(a,uint32(Q)+16)
if gR!=b{goto I
}
gS= *_i32(a,uint32(b)+4)
*_i32(a,uint32(Q)+16)=gS
I: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_i32(a,uint32(b))=o
bu= *_i32(a,uint32(o)+16)
*_i32(a,uint32(b)+4)=bu
if bu!=0{goto bX
}
*_i32(a,uint32(o)+12)=b
*_i32(a,uint32(o)+16)=b
bY:em=o
bB=o
bZ:if bB==0{goto b
}
g=bB
q=em
g:if g==0{goto b0
}
en= *_i32(a,uint32(g)+44)
if en==5{goto b1
}
bC=base.B2i32(en==7)
J:if bC!=0{goto b2
}
b3:eo= *_i32(a,uint32(g)+12)
if eo!=0{goto b4
}
K:ep= *_i32(a,uint32(g)+8)
if ep!=0{c=ep
r=q
goto i
}
goto b
aL:a7=c1+1
a8=8696341
c3=a6
b5:if c3==0{goto b6
}
c4=int32(*_u8(a,uint32(a8)))
a9=int32(*_u8(a,uint32(a7)))
c5=1
if a9==c4{a7=a7+c5
a8=a8+c5
c3=a9
goto b5
}
c6=a9
c7=c4
goto aM
b6:c9=0
goto aP
aN:c8=1
goto aO
aQ: *_i32(a,uint32(bb)+4)=ba
goto aR
aS: *_i32(a,uint32(ai)+4)=db
fS= *_i32(a,uint32(b)+4)
*_i32(a,uint32(fS)+8)=ai
goto aT
aU:bd=aj
b7: *_i32(a,uint32(bd))=bc
dc= *_i32(a,uint32(bd)+8)
if dc!=0{bd=dc
goto b7
}
goto aV
bf:dd= *_i32(a,uint32(b)+28)
if dd==0{goto b8
}
fV= *_i32(a,uint32(dd))
if fV!=80{goto b9
}
de=Fn14534(m,l0,b)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
if de!=0{c=de
goto i
}
goto b
b8:g=b
q=0
goto g
b9:g=b
q=0
goto g
bg:g=b
q=0
goto g
bh:g=b
q=0
goto g
bi:ak=dg
ca:dh= *_i32(a,uint32(ak)+4)
if dh==0{goto cb
}
fY= *_i32(a,uint32(dh))
if fY==26{k=ak
goto bk
}
cb:di= *_i32(a,uint32(ak))
if di!=0{ak=di
goto ca
}
goto bj
bl:al=dj
cc:dk= *_i32(a,uint32(al)+4)
if dk==0{goto cd
}
fZ= *_i32(a,uint32(dk))
if fZ==145{be=al
goto bn
}
cd:dl= *_i32(a,uint32(al))
if dl!=0{al=dl
goto cc
}
goto bm
u:if k==0{goto ce
}
as= *_i32(a,uint32(k)+24)
if as==0{goto cf
}
d9=8986117
ea=int32(*_i8(a,uint32(as)))
gT=Fn14713(m,ea)
a=m.M
gU=int32(*(*int8)(unsafe.Add(a,_consts[86])))
gV=Fn14713(m,gU)
a=m.M
if gT==gV{goto cg
}
eg=as
eh=d9
ch:gZ=int32(*_i8(a,uint32(eg)))
g0=int32(*_i8(a,uint32(eh)))
if g0<gZ{goto ci
}
ei= -1
cj:ej=ei
ck:if ej!=0{goto cl
}
x=Fn14724(m,z)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2= *_i32(a,uint32(b)+12)
Fn14688(m,z,g2)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
if r==0{goto L
}
ek= *_i32(a,uint32(r)+28)
if ek==0{goto L
}
g4= *_i32(a,uint32(ek))
if g4==84{f=r
goto cm
}
L:p=Fn14731(m,l0,84)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6= *_i32(a,uint32(b)+4)
*_i32(a,uint32(p)+4)=g6
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(p)+8)=b
bx= *_i32(a,uint32(b))
*_i32(a,uint32(p))=bx
el= *_i32(a,uint32(p)+4)
if el!=0{goto cn
}
co:g7= *_i32(a,uint32(bx)+12)
if b==g7{goto cp
}
cq:f=p
cm:at= *_i32(a,uint32(b)+8)
by= *_i32(a,uint32(b)+4)
if by!=0{goto cr
}
cs:if at!=0{goto ct
}
cu:R= *_i32(a,uint32(b))
if R==0{goto M
}
g8= *_i32(a,uint32(R)+12)
if b==g8{goto cv
}
cw:g9= *_i32(a,uint32(R)+16)
if g9!=b{goto M
}
ha= *_i32(a,uint32(b)+4)
*_i32(a,uint32(R)+16)=ha
M: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_i32(a,uint32(b))=f
bz= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+4)=bz
if bz!=0{goto cx
}
*_i32(a,uint32(f)+12)=b
*_i32(a,uint32(f)+16)=b
cy:hb=Fn14692(m,l0,b)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
*_i32(a,uint32(x))=f
bA= *_i32(a,uint32(f)+16)
*_i32(a,uint32(x)+4)=bA
if bA!=0{goto cz
}
*_i32(a,uint32(f)+12)=x
*_i32(a,uint32(f)+16)=x
cA:hd= *_i32(a,uint32(f)+8)
em=f
bB=hd
goto bZ
t:aq= *_i32(a,uint32(k)+24)
if aq==0{h=118
goto F
}
dT=8680202
dU=int32(*_i8(a,uint32(aq)))
gs=Fn14713(m,dU)
a=m.M
gt=int32(*(*int8)(unsafe.Add(a,_consts[84])))
gu=Fn14713(m,gt)
a=m.M
if gs==gu{goto cB
}
d0=aq
d1=dT
cC:gy=int32(*_i8(a,uint32(d0)))
gz=int32(*_i8(a,uint32(d1)))
if gz<gy{goto cD
}
d2= -1
cE:d3=d2
cF:if d3!=0{goto cG
}
d4=77
cH:h=d4
goto F
bo:do=am
dp=dm
dq=dn
cI:if dq&255==0{goto cJ
}
dr=1
bf=do+dr
ds=int32(*_i8(a,uint32(bf)))
f3=Fn14713(m,ds)
a=m.M
bg=dp+dr
f4=int32(*_i8(a,uint32(bg)))
f5=Fn14713(m,f4)
a=m.M
if f3==f5{do=bf
dp=bg
dq=ds
goto cI
}
dt=bf
du=bg
goto bp
cJ:dw=0
goto bs
bq:dv=1
goto br
bt:dz=an
dA=dx
dB=dy
cK:if dB&255==0{goto cL
}
dC=1
bh=dz+dC
dD=int32(*_i8(a,uint32(bh)))
gb=Fn14713(m,dD)
a=m.M
bi=dA+dC
gc=int32(*_i8(a,uint32(bi)))
gd=Fn14713(m,gc)
a=m.M
if gb==gd{dz=bh
dA=bi
dB=dD
goto cK
}
dE=bh
dF=bi
goto bu
cL:dH=0
goto bx
bv:dG=1
goto bw
bA:bm=ao
bn=bk
bo=9360622
dN=dM
cM:if dN&255==0{P=ap
goto q
}
if bm==0{P=ap
goto q
}
bp=1
dO=bm-bp
dP=int32(*_i8(a,uint32(bn)))
gp=Fn14713(m,dP)
a=m.M
gq=int32(*_i8(a,uint32(bo)))
gr=Fn14713(m,gq)
a=m.M
if gr==gp{bm=dO
bn=bn+bp
bo=bo+bp
dN=dP
goto cM
}
dQ=dO
goto bB
cB:dV=aq
dW=dT
dX=dU
cN:if dX&255==0{goto cO
}
dY=1
bq=dV+dY
dZ=int32(*_i8(a,uint32(bq)))
gv=Fn14713(m,dZ)
a=m.M
br=dW+dY
gw=int32(*_i8(a,uint32(br)))
gx=Fn14713(m,gw)
a=m.M
if gv==gx{dV=bq
dW=br
dX=dZ
goto cN
}
d0=bq
d1=br
goto cC
cO:d3=0
goto cF
cD:d2=1
goto cE
cG:d4=118
goto cH
H:l=d6
goto f
bE:d6=e-96
goto H
bF:l=e+ -64
goto f
bG:l=e-32
goto f
bH:l=e+32
goto f
bI:l=e- -64
goto f
bJ:l=e+96
goto f
bK:l=e+128
goto f
bL: *_i32(a,uint32(d7)+8)=n
goto bM
bN: *_i32(a,uint32(bs)+12)=n
goto bO
bP:Fn14689(m,l0,d8)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto bQ
bR: *_i32(a,uint32(bt)+8)=ar
goto bS
bT: *_i32(a,uint32(ar)+4)=bt
goto bU
bV: *_i32(a,uint32(Q)+12)=ar
goto bW
bX: *_i32(a,uint32(bu)+8)=b
*_i32(a,uint32(o)+16)=b
goto bY
ce:g=b
q=0
goto g
cf:g=b
q=0
goto g
cg:eb=as
ec=d9
ed=ea
cP:if ed&255==0{goto cQ
}
ee=1
bv=eb+ee
ef=int32(*_i8(a,uint32(bv)))
gW=Fn14713(m,ef)
a=m.M
bw=ec+ee
gX=int32(*_i8(a,uint32(bw)))
gY=Fn14713(m,gX)
a=m.M
if gW==gY{eb=bv
ec=bw
ed=ef
goto cP
}
eg=bv
eh=bw
goto ch
cQ:ej=0
goto ck
ci:ei=1
goto cj
cl:g=b
q=0
goto g
cn: *_i32(a,uint32(el)+8)=p
goto co
cp: *_i32(a,uint32(bx)+12)=p
goto cq
cr: *_i32(a,uint32(by)+8)=at
goto cs
ct: *_i32(a,uint32(at)+4)=by
goto cu
cv: *_i32(a,uint32(R)+12)=at
goto cw
cx: *_i32(a,uint32(bz)+8)=b
*_i32(a,uint32(f)+16)=b
goto cy
cz: *_i32(a,uint32(bA)+8)=x
*_i32(a,uint32(f)+16)=x
goto cA
b0:bC=0
goto J
b1:bC=1
goto J
b2:Fn14691(m,l0,g)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto b3
b4:Fn14689(m,l0,eo)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
goto K
goto K
}
func Fn14692(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,b,t,f,j,g,y,z,A,B,k,u,C,l,n int32
var d,o,c,p,e,q,h,D,E,F,i,G,r,s,v,H int32
var I,J int32
_=I
w= *_i32(a,uint32(l1)+12)
Fn14689(m,l0,w)
a=m.M
x=m.ExcPending
if x!=0{goto f
}
b= *_i32(a,uint32(l1)+12)
t= *_i32(a,uint32(l1)+4)
if t!=0{goto g
}
if b==0{goto h
}
f= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+4)
if j!=0{goto i
}
j:if f!=0{goto k
}
l:g= *_i32(a,uint32(b))
if g==0{goto a
}
y= *_i32(a,uint32(g)+12)
if b==y{goto m
}
n:z= *_i32(a,uint32(g)+16)
if z!=b{goto a
}
A= *_i32(a,uint32(b)+4)
*_i32(a,uint32(g)+16)=A
a: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
B= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(b)+8)=l1
k= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=k
u= *_i32(a,uint32(b)+4)
if u!=0{goto o
}
p:C= *_i32(a,uint32(k)+12)
if l1==C{goto q
}
r:l=b
n=f
s:if n==0{s=l
goto b
}
o=l
p=n
d=o
c=p
t:e= *_i32(a,uint32(c)+8)
q= *_i32(a,uint32(c)+4)
if q!=0{goto u
}
v:if e!=0{goto w
}
x:h= *_i32(a,uint32(c))
if h==0{goto c
}
D= *_i32(a,uint32(h)+12)
if c==D{goto y
}
z:E= *_i32(a,uint32(h)+16)
if E!=c{goto c
}
F= *_i32(a,uint32(c)+4)
*_i32(a,uint32(h)+16)=F
c: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
i= *_i32(a,uint32(d))
*_i32(a,uint32(c))=i
if i==0{goto d
}
G= *_i32(a,uint32(i)+16)
if G!=d{goto d
}
*_i32(a,uint32(i)+16)=c
e: *_i32(a,uint32(c)+4)=d
*_i32(a,uint32(d)+8)=c
if e!=0{o=c
p=e
d=o
c=p
goto t
}
s=c
b:v= *_i32(a,uint32(l1)+8)
if v==0{goto A
}
B: *_i32(a,uint32(l1)+12)=0
I=Fn14530(m,l0,l1)
a=m.M
J=m.ExcPending
if J==0{return v
}
f:return 0
g:l=t
n=b
goto s
h:s=0
goto b
i: *_i32(a,uint32(j)+8)=f
goto j
k: *_i32(a,uint32(f)+4)=j
goto l
m: *_i32(a,uint32(g)+12)=f
goto n
o: *_i32(a,uint32(u)+8)=b
goto p
q: *_i32(a,uint32(k)+12)=b
goto r
u: *_i32(a,uint32(q)+8)=e
goto v
w: *_i32(a,uint32(e)+4)=q
goto x
y: *_i32(a,uint32(h)+12)=e
goto z
d:r= *_i32(a,uint32(d)+8)
*_i32(a,uint32(c)+8)=r
if r==0{goto e
}
*_i32(a,uint32(r)+4)=c
goto e
A:H= *_i32(a,uint32(l1))
*_i32(a,uint32(H)+16)=s
goto B
}
func Fn14859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cD,o,a0,a1,b,p,d,g,az,af,cE,a2,ag,a3,aA,O int32
var a4,a5,a6,a7,a8,c,v,e,ah,a9,aB,w,cF,ai,cG,cH int32
var l,P,aC,ba,aj,bb,bc,bd,x,be,bf,bg,bh,bi,Q,y int32
var cI,cJ,bj,aD,z,cK,cL,bk,q,ak,bl,bm,bn,bo,bp,A int32
var bq,br,bs,bt,bu,R,B,cM,cN,bv,aE,C,cO,cP,bw,aF int32
var bx,cQ,cR,cS,j,by,al,aG,S,bz,am,cT,aH,aI,T,an int32
var aJ,cU,cV,bA,bB,bC,ao,ap,k,aq,ar,as,aK,r,s,at int32
var D,U,bD,bE,bF,bG,bH,bI,E,V,bJ,bK,bL,bM,F,aL int32
var bN,aM,aN,bO,cW,aO,bP,bQ,bR,bS,bT,h,i,cX,bU,cY int32
var bV,cZ,bW,c0,bX,c1,bY,c2,bZ,c3,b0,c4,b1,b2,c5,aP int32
var c6,c7,c8,t,b3,c9,b4,au,da,f,aQ,b5,aR,W,aS,av int32
var aT,X,db,b6,aU,dc,dd,b7,n,Y,aV,b8,aw,b9,ca,cb int32
var G,cc,cd,ce,cf,cg,Z,H,de,df,ch,aW,I,dg,dh,ci int32
var u,ax,cj,ck,cl,cm,cn,J,co,cp,cq,cr,cs,aa,K,di int32
var dj,ct,aX,L,dk,dl,cu,aY,aZ,cv,dm,N,cw,dn,cx,do int32
var cy,ay,ab,ac,ad,ae,cz,cA,cB,cC int32
var dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE int64
_,_,_=cF,cT,db
cD=m.G0
o=cD-16
m.G0=o
a0= *_i32(a,uint32(l2)+4)
a1= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
p= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
g=p+d
az= *_i32(a,uint32(l0)+180)
af= *_i32(a,uint32(az)+4)
cE= *_i32(a,uint32(az)+12)
a2=af+cE
ag= *_i32(a,uint32(az))
a3=base.B2i32(l3-g==a2-ag)
if a3<l4-8{goto t
}
cz=l3
cA=a1
cB=a0
u: *_i32(a,uint32(l2)+4)=cB
*_i32(a,uint32(l2))=cA
m.G0=o+16
return b-cz
t:aA=b-8
O=b-32
a4=af-ag+d
a5=af-a4
a6=4
a7= *_i32(a,uint32(l0)+200)
if uint32(a7)<=uint32(a6){goto v
}
a8=a7
w:c=l3
v=a1
e=l3+a3
ah=a0
x:a9=1
aB=e+a9
w=e-(v+p)+a9
if 4294967292<uint32(w-d){goto f
}
cF=base.B2i32(uint32(w)<uint32(d))
if uint32(w)<uint32(d){goto y
}
ai=w+p
z:cG= *_i32(a,uint32(ai))
cH= *_i32(a,uint32(aB))
if cG!=cH{goto f
}
l=e+5
P=ai+4
if uint32(w)<uint32(d){goto A
}
aC=b
B:ba=l+(aC-P)
if uint32(ba)<uint32(b){goto C
}
aj=b
D:bb=aj-3
if uint32(l)<uint32(bb){goto E
}
Q=P
y=l
F:if uint32(aj-1)<=uint32(y){aD=Q
z=y
goto g
}
cI=int32(*_u16(a,uint32(Q)))
cJ=int32(*_u16(a,uint32(y)))
if cI!=cJ{aD=Q
z=y
goto g
}
bj=2
aD=Q+bj
z=y+bj
g:if uint32(z)<uint32(aj){goto G
}
bk=z
H:q=bk-l
h:if aC==q+P{goto I
}
bx=q
J:k=aB
aq=v
ar=ah
as=bx+4
aK=1
i:r=k-c
s= *_i32(a,uint32(l1)+12)
if uint32(k)<=uint32(O){goto K
}
if uint32(c)<=uint32(O){goto L
}
F=c
aL=s
M:if uint32(k)<=uint32(F){goto a
}
bN=(k-F)&7
if bN==0{goto N
}
aM=aL
aN=F
bO=bN
O:cW=int32(*_u8(a,uint32(aN)))
*_u8(a,uint32(aM))=uint8(cW)
aO=1
bP=aM+aO
bQ=aN+aO
bR=bO-aO
if bR!=0{aM=bP
aN=bQ
bO=bR
goto O
}
bS=bP
bT=bQ
P:if 4294967288<uint32(F-k){goto a
}
h=bS
i=bT
Q:cX=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(h))=uint8(cX)
bU=1
cY=int32(*_u8(a,uint32(i+bU)))
*_u8(a,uint32(h+bU))=uint8(cY)
bV=2
cZ=int32(*_u8(a,uint32(i+bV)))
*_u8(a,uint32(h+bV))=uint8(cZ)
bW=3
c0=int32(*_u8(a,uint32(i+bW)))
*_u8(a,uint32(h+bW))=uint8(c0)
bX=4
c1=int32(*_u8(a,uint32(i+bX)))
*_u8(a,uint32(h+bX))=uint8(c1)
bY=5
c2=int32(*_u8(a,uint32(i+bY)))
*_u8(a,uint32(h+bY))=uint8(c2)
bZ=6
c3=int32(*_u8(a,uint32(i+bZ)))
*_u8(a,uint32(h+bZ))=uint8(c3)
b0=7
c4=int32(*_u8(a,uint32(i+b0)))
*_u8(a,uint32(h+b0))=uint8(c4)
b1=8
b2=i+b1
if b2!=k{h=h+b1
i=b2
goto Q
}
a:c5= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=c5+r
aP= *_i32(a,uint32(l1)+4)
if uint32(r)<65536{t=aP
goto j
}
*_i32(a,uint32(l1)+36)=1
c6= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aP-c6)>>3
t=aP
j: *_i32(a,uint32(t))=aK
*_u16(a,uint32(t)+4)=uint16(r)
b3=as-3
if 65536<=uint32(b3){goto R
}
S: *_u16(a,uint32(t)+6)=uint16(b3)
b4=t+8
*_i32(a,uint32(l1)+4)=b4
au=k+as
da= *_i32(a,uint32(l0)+220)
if da!=0{goto T
}
U:if uint32(aA)<uint32(au){goto V
}
aQ=au
aR=b4
aS=ar
aT=aq
f=aQ
b5=aR
W=aS
av=aT
W:X=f-(W+p)
if 4294967292<uint32(X-d){goto k
}
db=base.B2i32(uint32(X)<uint32(d))
if uint32(X)<uint32(d){goto X
}
b6=p
Y:aU=b6+X
dc= *_i32(a,uint32(aU))
dd= *_i32(a,uint32(f))
if dc!=dd{goto k
}
b7=4
n=f+b7
Y=aU+b7
if uint32(X)<uint32(d){goto Z
}
aV=b
aa:b8=n+(aV-Y)
if uint32(b8)<uint32(b){goto ab
}
aw=b
ac:b9=aw-3
if uint32(n)<uint32(b9){goto ad
}
Z=Y
H=n
ae:if uint32(aw-1)<=uint32(H){aW=Z
I=H
goto l
}
de=int32(*_u16(a,uint32(Z)))
df=int32(*_u16(a,uint32(H)))
if de!=df{aW=Z
I=H
goto l
}
ch=2
aW=Z+ch
I=H+ch
l:if uint32(I)<uint32(aw){goto af
}
ci=I
ag:u=ci-n
m:if aV==u+Y{goto ah
}
aZ=u
ai:if uint32(f)<=uint32(O){goto aj
}
N=b5
ak:cw=1
*_i32(a,uint32(N))=cw
dn=0
*_u16(a,uint32(N)+4)=uint16(dn)
cx=aZ+cw
if 65536<=uint32(cx){goto al
}
am: *_u16(a,uint32(N)+6)=uint16(cx)
cy=N+8
*_i32(a,uint32(l1)+4)=cy
ay=f+aZ+4
if uint32(ay)<=uint32(aA){aQ=ay
aR=cy
aS=av
aT=W
f=aQ
b5=aR
W=aS
av=aT
goto W
}
ab=ay
ac=W
ad=ay
ae=av
b:if uint32(ad)<uint32(aA){c=ab
v=ac
e=ad
ah=ae
goto x
}
cz=ab
cA=ac
cB=ae
goto u
v:a8=a6
goto w
f: *_i32(a,uint32(o)+12)=999999999
switch a8-4{case 0:goto an
case 1:goto ao
default:}
cS=Fn14862(m,l0,e,b,o+12)
a=m.M
j=cS
n:if uint32(j)<=3{goto ap
}
al= *_i32(a,uint32(o)+12)
if j!=0{goto aq
}
aG=1
ar:if j!=0{goto as
}
S=aB
at:if uint32(al)<4{goto au
}
if uint32(e)<=uint32(c){ao=S
ap=j
goto c
}
bz=e-(al+p)
am=bz+3
cT=base.B2i32(uint32(am)<uint32(d))
if uint32(am)<uint32(d){goto av
}
aH=p
aw:if uint32(am)<uint32(d){goto ax
}
aI=g
ay:if uint32(aH+am)<=uint32(aI){ao=S
ap=j
goto c
}
T=S-1
an=bz+aH+2
aJ=j
az:cU=int32(*_u8(a,uint32(T)))
cV=int32(*_u8(a,uint32(an)))
if cU!=cV{goto aA
}
bA=1
bB=T-bA
bC=aJ+bA
if uint32(c)<uint32(T){goto aB
}
aC:ao=bB+1
ap=bC
c:k=ao
aq=al-3
ar=v
as=ap
aK=aG
goto i
y:ai=af+(w-a4)
goto z
A:aC=ag
goto B
aD:q=int32(uint32(base.I32_ctz(bc^bd))>>3)
goto h
C:aj=ba
goto D
E:bc= *_i32(a,uint32(P))
bd= *_i32(a,uint32(l))
if bc!=bd{goto aD
}
x=0
aE:be=x+(e+9)
if uint32(bb)<=uint32(be){goto aF
}
bf=x+4
bg= *_i32(a,uint32(x+(ai+8)))
bh= *_i32(a,uint32(be))
if bg==bh{x=bf
goto aE
}
q=int32(uint32(base.I32_ctz(bh^bg))>>3)+bf
goto h
aF:bi=4
Q=P+x+bi
y=l+x+bi
goto F
G:cK=int32(*_u8(a,uint32(aD)))
cL=int32(*_u8(a,uint32(z)))
bk=z+base.B2i32(cK==cL)
goto H
I:ak=l+q
bl=b-3
if uint32(bl)<=uint32(ak){goto aG
}
bm= *_i32(a,uint32(g))
bn= *_i32(a,uint32(ak))
if bm!=bn{goto aH
}
bo=4
bp=l+q
A=0
aI:bq=bp+bo+A
if uint32(bl)<=uint32(bq){goto aJ
}
br=A+4
bs= *_i32(a,uint32(A+(g+bo)))
bt= *_i32(a,uint32(bq))
if bs==bt{A=br
goto aI
}
aF=int32(uint32(base.I32_ctz(bs^bt))>>3)+br
o:bx=aF+q
goto J
aH:aF=int32(uint32(base.I32_ctz(bm^bn))>>3)
goto o
d:if uint32(C)<uint32(b){goto aK
}
bw=C
aL:aF=bw-ak
goto o
p:if uint32(b-1)<=uint32(B){aE=R
C=B
goto d
}
cM=int32(*_u16(a,uint32(R)))
cN=int32(*_u16(a,uint32(B)))
if cM!=cN{aE=R
C=B
goto d
}
bv=2
aE=R+bv
C=B+bv
goto d
aG:R=g
B=ak
goto p
aJ:bu=4
R=g+A+bu
B=bp+A+bu
goto p
aK:cO=int32(*_u8(a,uint32(aE)))
cP=int32(*_u8(a,uint32(C)))
bw=C+base.B2i32(cO==cP)
goto aL
ao:cR=Fn14861(m,l0,e,b,o+12)
a=m.M
j=cR
goto n
an:cQ=Fn14860(m,l0,e,b,o+12)
a=m.M
j=cQ
goto n
ap:by=e-c
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(by))
ab=c
ac=v
ad=e+int32(uint32(by)>>8)+1
ae=ah
goto b
aq:aG=al
goto ar
as:S=e
goto at
au:k=S
aq=v
ar=ah
as=j
aK=aG
goto i
av:aH=a5
goto aw
ax:aI=a2
goto ay
aA:ao=T+1
ap=aJ
goto c
aB:if uint32(aI)<uint32(an){T=bB
an=an-1
aJ=bC
goto az
}
goto aC
q:c7= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=c7+r
c8= *_i32(a,uint32(l1)+4)
t=c8
goto j
K:dp= *_i64(a,uint32(c))
dq= *_i64(a,uint32(c)+8)
*_i64(a,uint32(s)+8)=dq
*_i64(a,uint32(s))=dp
if uint32(r)<17{goto q
}
dr= *_i64(a,uint32(c)+16)
at= *_i32(a,uint32(l1)+12)
ds= *_i64(a,uint32(c)+24)
*_i64(a,uint32(at)+24)=ds
*_i64(a,uint32(at)+16)=dr
if uint32(r)<33{goto q
}
D=at+32
U=c+48
aM:bD=16
bE=U-bD
dt= *_i64(a,uint32(bE))
du= *_i64(a,uint32(bE)+8)
*_i64(a,uint32(D)+8)=du
*_i64(a,uint32(D))=dt
dv= *_i64(a,uint32(U))
dw= *_i64(a,uint32(U)+8)
*_i64(a,uint32(D+24))=dw
*_i64(a,uint32(D+bD))=dv
bF=32
bG=D+bF
if uint32(bG)<uint32(at+r){D=bG
U=U+bF
goto aM
}
goto a
L:dx= *_i64(a,uint32(c))
dy= *_i64(a,uint32(c)+8)
*_i64(a,uint32(s)+8)=dy
*_i64(a,uint32(s))=dx
bH=O-c
bI=s+bH
if 17<=uint32(bH){goto aN
}
aO:F=O
aL=bI
goto M
aN:E=s+16
V=c+32
aP:bJ=16
bK=V-bJ
dz= *_i64(a,uint32(bK))
dA= *_i64(a,uint32(bK)+8)
*_i64(a,uint32(E)+8)=dA
*_i64(a,uint32(E))=dz
dB= *_i64(a,uint32(V))
dC= *_i64(a,uint32(V)+8)
*_i64(a,uint32(E+24))=dC
*_i64(a,uint32(E+bJ))=dB
bL=32
bM=E+bL
if uint32(bM)<uint32(bI){E=bM
V=V+bL
goto aP
}
goto aO
N:bS=aL
bT=F
goto P
R: *_i32(a,uint32(l1)+36)=2
c9= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(t-c9)>>3
goto S
T: *_i32(a,uint32(l0)+220)=0
goto U
V:ab=au
ac=aq
ad=au
ae=ar
goto b
aQ:ab=f
ac=av
ad=f
ae=W
goto b
k:goto aQ
X:b6=a5
goto Y
Z:aV=ag
goto aa
aR:u=int32(uint32(base.I32_ctz(ca^cb))>>3)
goto m
ab:aw=b8
goto ac
ad:ca= *_i32(a,uint32(Y))
cb= *_i32(a,uint32(n))
if ca!=cb{goto aR
}
cC=8
G=0
aS:cc=G+(f+cC)
if uint32(b9)<=uint32(cc){goto aT
}
cd=G+4
ce= *_i32(a,uint32(G+(aU+cC)))
cf= *_i32(a,uint32(cc))
if ce==cf{G=cd
goto aS
}
u=int32(uint32(base.I32_ctz(cf^ce))>>3)+cd
goto m
aT:cg=4
Z=Y+G+cg
H=n+G+cg
goto ae
af:dg=int32(*_u8(a,uint32(aW)))
dh=int32(*_u8(a,uint32(I)))
ci=I+base.B2i32(dg==dh)
goto ag
ah:ax=n+u
cj=b-3
if uint32(cj)<=uint32(ax){goto aU
}
ck= *_i32(a,uint32(g))
cl= *_i32(a,uint32(ax))
if ck!=cl{goto aV
}
cm=4
cn=n+u
J=0
aW:co=cn+cm+J
if uint32(cj)<=uint32(co){goto aX
}
cp=J+4
cq= *_i32(a,uint32(J+(g+cm)))
cr= *_i32(a,uint32(co))
if cq==cr{J=cp
goto aW
}
aY=int32(uint32(base.I32_ctz(cq^cr))>>3)+cp
r:aZ=aY+u
goto ai
aV:aY=int32(uint32(base.I32_ctz(ck^cl))>>3)
goto r
e:if uint32(L)<uint32(b){goto aY
}
cu=L
aZ:aY=cu-ax
goto r
s:if uint32(b-1)<=uint32(K){aX=aa
L=K
goto e
}
di=int32(*_u16(a,uint32(aa)))
dj=int32(*_u16(a,uint32(K)))
if di!=dj{aX=aa
L=K
goto e
}
ct=2
aX=aa+ct
L=K+ct
goto e
aU:aa=g
K=ax
goto s
aX:cs=4
aa=g+J+cs
K=cn+J+cs
goto s
aY:dk=int32(*_u8(a,uint32(aX)))
dl=int32(*_u8(a,uint32(L)))
cu=L+base.B2i32(dk==dl)
goto aZ
aj:dD= *_i64(a,uint32(f))
cv= *_i32(a,uint32(l1)+12)
dE= *_i64(a,uint32(f)+8)
*_i64(a,uint32(cv)+8)=dE
*_i64(a,uint32(cv))=dD
dm= *_i32(a,uint32(l1)+4)
N=dm
goto ak
al: *_i32(a,uint32(l1)+36)=2
do= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(N-do)>>3
goto am
}
func Fn14921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var av,b2,F,d,b,b3,W,b4,X,aw,ax,Y,G,H,b5,I int32
var t,J,ay,az,aA,aB,Z,aC,b6,aD,aE,aa,aF,aG,b7,b8 int32
var ab,ac,j,aH,aI,aJ,aK,aL,aM,ad,b9,K,aN,aO,aP,L int32
var ae,af,ca,cb,u,aQ,aR,aS,ag,aT,cc,aU,aV,ah,aW,aX int32
var aY,cd,v,ce,aZ,f,N,a0,a1,w,O,cf,a2,e,P,a3 int32
var a4,cg,a5,a6,ch,a7,ci,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var ai,x,bh,bi,bj,aj,Q,y,bk,bl,bm,ak,bn,bo,R,bp int32
var al,c,bq,am,g,z,an,br,cj,ck,bs,bt,S,bu,ao,bv int32
var bw,bx,ap,cl,cm,A,by,T,bz,bA,bB,k,bC,bD,bE,bF int32
var bG,B,l,cn,co,bH,aq,n,cp,cq,bI,h,U,bJ,bK,bL int32
var bM,bN,o,bO,bP,bQ,bR,bS,C,p,cr,cs,bT,ar,q,ct int32
var cu,bU,as,bV,r,D,cv,cw,bW,s,at,cx,cy,bX,i,E int32
var bY,au,bZ int32
var b0,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,V,b1 int64
av=0
b2=m.G0
F=b2-256
m.G0=F
d= *_i32(a,uint32(l0)+4)
b=l1-d
b3= *_i32(a,uint32(l0)+184)
W= *_i32(a,uint32(l0)+16)
b4= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+12)
aw= *_i32(a,uint32(l0)+8)
ax= *_i32(a,uint32(l0)+196)
b0= *_i64(a,uint32(l0)+80)
Y= *_i32(a,uint32(l0)+36)
G= *_i32(a,uint32(l0)+40)
H= *_i32(a,uint32(l0)+92)
b5= *_i32(a,uint32(l0)+220)
if b5==av{goto m
}
*_i32(a,uint32(l0)+28)=b
cK= *_i64(a,uint32(l1))
v=base.I32_wrap_i64(int64(uint64(cK*-3523014627271114752^b0)>>(uint(base.I64_extend_i32_u(56-Y))%64)))
n:ce= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=ce+v
aZ=int32(uint32(v)>>4)&268435440
f=G+aZ
N=int32(*_u8(a,uint32(f)))
a0=H+aZ<<2
a1=0
w=16843009
O=v&255*w
cf= *_i32(a,uint32(f)+12)
a2=O^cf
e= -2139062144
P=2113665
a3=24
a4=240
cg= *_i32(a,uint32(f)+8)
a5=cg^O
a6=28
ch= *_i32(a,uint32(f)+4)
a7=ch^O
ci= *_i32(a,uint32(f))
a8=ci^O
a9=(int32(uint32((a2|e-w|a2)&e*P)>>(uint(a3)%32))&a4|int32(uint32((a5|e-w|a5)&e*P)>>(uint(a6)%32)))<<8|int32(uint32((a7|e-w|a7)&e*P)>>(uint(a3)%32))&a4|int32(uint32((a8|e-w|a8)&e*P)>>(uint(a6)%32))
if a9==65535{y=a1
goto a
}
ba=int32(1)<<(uint(b3)%32)
if uint32(ba)<uint32(b-W){goto o
}
bb=W
p:if b4!=0{goto q
}
bc=bb
r:bd=4
if uint32(bd)<=uint32(ax){goto s
}
be=ax
t:bf=a9^ -1
bg=15
ai=int32(1)<<(uint(be)%32)
x=a1
V=base.I64_extend_i32_u(int32(int64(int32(uint32(bf&65535)>>(uint(N&bg)%32)))|int64(bf<<(uint((0-N)&bg)%32))))&65535
u:bh=(base.I32_wrap_i64(base.I64_ctz(V))+N)&15
if bh!=0{goto v
}
aj=ai
Q=x
w:b1=(V-1)&V
if b1==0{y=Q
goto a
}
if aj!=0{ai=aj
x=Q
V=b1
goto u
}
y=Q
a:bk=15
bl=(N-1)&bk
if bl!=0{goto x
}
bm=bk
y:ak=bm+bl
*_u8(a,uint32(f))=uint8(ak)
*_u8(a,uint32(ak+f))=uint8(v)
bn= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bn+1
*_i32(a,uint32(a0+ak<<2))=bn
if y==0{goto z
}
bo=X+aw
R=d+X
bp=4
al=3
c=l1+bp
bq=l2-al
am=0
g=al
A:z= *_i32(a,uint32(F+am<<2))
if uint32(X)<=uint32(z){goto B
}
ap=z+aw
cl= *_i32(a,uint32(ap))
cm= *_i32(a,uint32(l1))
if cl!=cm{E=g
goto b
}
A=ap+4
by=c+(bo-A)
if uint32(by)<uint32(l2){goto C
}
T=l2
D:bz=T-3
if uint32(c)<uint32(bz){goto E
}
B=A
l=c
F:if uint32(T-1)<=uint32(l){aq=B
n=l
goto e
}
cn=int32(*_u16(a,uint32(B)))
co=int32(*_u16(a,uint32(l)))
if cn!=co{aq=B
n=l
goto e
}
bH=2
aq=B+bH
n=l+bH
e:if uint32(n)<uint32(T){goto G
}
bI=n
H:h=bI-c
f:if bo==h+A{goto I
}
bV=h
J:i=bV+4
c:if uint32(i)<=uint32(g){E=g
goto b
}
*_i32(a,uint32(l3))=b+al-z
if l1+i==l2{au=i
goto g
}
E=i
b:bY=am+1
if bY!=y{am=bY
g=E
goto A
}
au=E
g:m.G0=F+256
return au
m:I=l0+44
t= *_i32(a,uint32(l0)+28)
if uint32(b-t)<385{goto K
}
if uint32(t)<=4294967199{goto L
}
ab=H
ac=G
M:j=b-32
aH=8
aI=1
aJ=l1+aI
aK=j+d
aL=aJ-aK+aI
if uint32(aH)<=uint32(aL){goto N
}
aM=aL
O:if uint32(aK)<=uint32(aJ){goto P
}
ad=0
Q:if uint32(j+ad)<=uint32(j){L=j
ae=ab
af=ac
goto h
}
b9= *_i32(a,uint32(l0)+36)
cC= *_i64(a,uint32(l0)+80)
K=j
aN=ad
R:cD= *_i64(a,uint32(K+d))
cE=int64(uint64(cD*-3523014627271114752^cC)>>(uint(base.I64_extend_i32_u(56-b9))%64))
*_u32(a,uint32(I+K&7<<2))=uint32(cE)
aO=1
aP=aN-aO
if aP!=0{K=K+aO
aN=aP
goto R
}
L=j
ae=ab
af=ac
h:if uint32(L)<uint32(b){goto S
}
T: *_i32(a,uint32(l0)+28)=b
aY=I+b&7<<2
cd= *_i32(a,uint32(aY))
cI= *_i64(a,uint32(b+d)+8)
cJ=int64(uint64(cI*-3523014627271114752^b0)>>(uint(base.I64_extend_i32_u(56-Y))%64))
*_u32(a,uint32(aY))=uint32(cJ)
v=cd
goto n
K:L=t
ae=H
af=G
goto h
L:J=av
U:ay=t+J
az=I+ay&7<<2
aA= *_i32(a,uint32(az))
cz= *_i64(a,uint32(l0)+80)
cA= *_i64(a,uint32(J+(t+d+8)))
cB=int64(uint64(cz^cA*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-Y))%64))
*_u32(a,uint32(az))=uint32(cB)
aB=int32(uint32(aA)>>4)&268435440
Z=G+aB
aC=15
b6=int32(*_u8(a,uint32(Z)))
aD=(b6-1)&aC
if aD!=0{goto V
}
aE=aC
W:aa=aE+aD
*_u8(a,uint32(Z))=uint8(aa)
*_u8(a,uint32(Z+aa))=uint8(aA)
aF=2
*_i32(a,uint32(H+aB<<(uint(aF)%32)+aa<<(uint(aF)%32)))=ay
aG=J+1
if aG!=96{J=aG
goto U
}
b7= *_i32(a,uint32(l0)+40)
b8= *_i32(a,uint32(l0)+92)
ab=b8
ac=b7
goto M
V:aE=0
goto W
N:aM=aH
goto O
P:ad=aM
goto Q
S:ca= *_i32(a,uint32(l0)+4)
cb= *_i32(a,uint32(l0)+36)
u=L
X:aQ=I+u&7<<2
aR= *_i32(a,uint32(aQ))
cF= *_i64(a,uint32(l0)+80)
cG= *_i64(a,uint32(u+(ca+8)))
cH=int64(uint64(cF^cG*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-cb))%64))
*_u32(a,uint32(aQ))=uint32(cH)
aS=int32(uint32(aR)>>4)&268435440
ag=af+aS
aT=15
cc=int32(*_u8(a,uint32(ag)))
aU=(cc-1)&aT
if aU!=0{goto Y
}
aV=aT
Z:ah=aV+aU
*_u8(a,uint32(ag))=uint8(ah)
*_u8(a,uint32(ag+ah))=uint8(aR)
aW=2
*_i32(a,uint32(ae+aS<<(uint(aW)%32)+ah<<(uint(aW)%32)))=u
aX=u+1
if uint32(aX)<uint32(b){u=aX
goto X
}
goto T
Y:aV=0
goto Z
o:bb=b-ba
goto p
q:bc=W
goto r
s:be=bd
goto t
v:bi= *_i32(a,uint32(a0+bh<<2))
if uint32(bi)<uint32(bc){y=x
goto a
}
*_i32(a,uint32(F+x<<2))=bi
bj=1
aj=ai-bj
Q=x+bj
goto w
x:bm=0
goto y
z:au=3
goto g
i:if uint32(l2-1)<=uint32(r){s=r
at=D
goto j
}
cv=int32(*_u16(a,uint32(D)))
cw=int32(*_u16(a,uint32(r)))
if cv!=cw{s=r
at=D
goto j
}
bW=2
s=r+bW
at=D+bW
j:if uint32(s)<uint32(l2){goto aa
}
bX=s
ab:i=bX-l1
goto c
ac:i=int32(uint32(base.I32_ctz(bs^bt))>>3)
goto c
B:an=z+d
br=3
cj= *_i32(a,uint32(an+g-br))
ck= *_i32(a,uint32(l1+g-br))
if cj!=ck{E=g
goto b
}
if uint32(bq)<=uint32(l1){goto ad
}
bs= *_i32(a,uint32(an))
bt= *_i32(a,uint32(l1))
if bs!=bt{goto ac
}
S=0
ae:bu=S+(z+(d+bp))
ao=S+c
if uint32(bq)<=uint32(ao){r=ao
D=bu
goto i
}
bv=S+4
bw= *_i32(a,uint32(bu))
bx= *_i32(a,uint32(ao))
if bw==bx{S=bv
goto ae
}
i=int32(uint32(base.I32_ctz(bx^bw))>>3)+bv
goto c
ad:r=l1
D=an
goto i
af:h=int32(uint32(base.I32_ctz(bA^bB))>>3)
goto f
C:T=by
goto D
E:bA= *_i32(a,uint32(A))
bB= *_i32(a,uint32(c))
if bA!=bB{goto af
}
bZ=8
k=0
ag:bC=k+(l1+bZ)
if uint32(bz)<=uint32(bC){goto ah
}
bD=k+4
bE= *_i32(a,uint32(k+(ap+bZ)))
bF= *_i32(a,uint32(bC))
if bE==bF{k=bD
goto ag
}
h=int32(uint32(base.I32_ctz(bF^bE))>>3)+bD
goto f
ah:bG=4
B=A+k+bG
l=c+k+bG
goto F
G:cp=int32(*_u8(a,uint32(aq)))
cq=int32(*_u8(a,uint32(n)))
bI=n+base.B2i32(cp==cq)
goto H
I:U=c+h
bJ=l2-3
if uint32(bJ)<=uint32(U){goto ai
}
bK= *_i32(a,uint32(R))
bL= *_i32(a,uint32(U))
if bK!=bL{goto aj
}
bM=4
bN=c+h
o=0
ak:bO=bN+bM+o
if uint32(bJ)<=uint32(bO){goto al
}
bP=o+4
bQ= *_i32(a,uint32(o+(R+bM)))
bR= *_i32(a,uint32(bO))
if bQ==bR{o=bP
goto ak
}
as=int32(uint32(base.I32_ctz(bQ^bR))>>3)+bP
k:bV=as+h
goto J
aj:as=int32(uint32(base.I32_ctz(bK^bL))>>3)
goto k
d:if uint32(q)<uint32(l2){goto am
}
bU=q
an:as=bU-U
goto k
l:if uint32(l2-1)<=uint32(p){ar=C
q=p
goto d
}
cr=int32(*_u16(a,uint32(C)))
cs=int32(*_u16(a,uint32(p)))
if cr!=cs{ar=C
q=p
goto d
}
bT=2
ar=C+bT
q=p+bT
goto d
ai:C=R
p=U
goto l
al:bS=4
C=R+o+bS
p=bN+o+bS
goto l
am:ct=int32(*_u8(a,uint32(ar)))
cu=int32(*_u8(a,uint32(q)))
bU=q+base.B2i32(ct==cu)
goto an
aa:cx=int32(*_u8(a,uint32(at)))
cy=int32(*_u8(a,uint32(s)))
bX=s+base.B2i32(cx==cy)
goto ab
}
func Fn14924(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var av,b2,F,d,b,b3,W,b4,X,aw,ax,Y,G,H,b5,I int32
var t,J,ay,az,aA,aB,Z,aC,b6,aD,aE,aa,aF,aG,b7,b8 int32
var ab,ac,j,aH,aI,aJ,aK,aL,aM,ad,b9,K,aN,aO,aP,L int32
var ae,af,ca,cb,u,aQ,aR,aS,ag,aT,cc,aU,aV,ah,aW,aX int32
var aY,cd,v,ce,aZ,f,N,a0,a1,w,O,cf,a2,e,P,a3 int32
var a4,cg,a5,a6,ch,a7,ci,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var ai,x,bh,bi,bj,aj,Q,y,bk,bl,bm,ak,bn,bo,R,bp int32
var al,c,bq,am,g,z,an,br,cj,ck,bs,bt,S,bu,ao,bv int32
var bw,bx,ap,cl,cm,A,by,T,bz,bA,bB,k,bC,bD,bE,bF int32
var bG,B,l,cn,co,bH,aq,n,cp,cq,bI,h,U,bJ,bK,bL int32
var bM,bN,o,bO,bP,bQ,bR,bS,C,p,cr,cs,bT,ar,q,ct int32
var cu,bU,as,bV,r,D,cv,cw,bW,s,at,cx,cy,bX,i,E int32
var bY,au,bZ int32
var b0,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,V,b1 int64
av=0
b2=m.G0
F=b2-256
m.G0=F
d= *_i32(a,uint32(l0)+4)
b=l1-d
b3= *_i32(a,uint32(l0)+184)
W= *_i32(a,uint32(l0)+16)
b4= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+12)
aw= *_i32(a,uint32(l0)+8)
ax= *_i32(a,uint32(l0)+196)
b0= *_i64(a,uint32(l0)+80)
Y= *_i32(a,uint32(l0)+36)
G= *_i32(a,uint32(l0)+40)
H= *_i32(a,uint32(l0)+92)
b5= *_i32(a,uint32(l0)+220)
if b5==av{goto m
}
*_i32(a,uint32(l0)+28)=b
cK= *_i64(a,uint32(l1))
v=base.I32_wrap_i64(int64(uint64(cK*-3523014627193847808^b0)>>(uint(base.I64_extend_i32_u(56-Y))%64)))
n:ce= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=ce+v
aZ=int32(uint32(v)>>4)&268435440
f=G+aZ
N=int32(*_u8(a,uint32(f)))
a0=H+aZ<<2
a1=0
w=16843009
O=v&255*w
cf= *_i32(a,uint32(f)+12)
a2=O^cf
e= -2139062144
P=2113665
a3=24
a4=240
cg= *_i32(a,uint32(f)+8)
a5=cg^O
a6=28
ch= *_i32(a,uint32(f)+4)
a7=ch^O
ci= *_i32(a,uint32(f))
a8=ci^O
a9=(int32(uint32((a2|e-w|a2)&e*P)>>(uint(a3)%32))&a4|int32(uint32((a5|e-w|a5)&e*P)>>(uint(a6)%32)))<<8|int32(uint32((a7|e-w|a7)&e*P)>>(uint(a3)%32))&a4|int32(uint32((a8|e-w|a8)&e*P)>>(uint(a6)%32))
if a9==65535{y=a1
goto a
}
ba=int32(1)<<(uint(b3)%32)
if uint32(ba)<uint32(b-W){goto o
}
bb=W
p:if b4!=0{goto q
}
bc=bb
r:bd=4
if uint32(bd)<=uint32(ax){goto s
}
be=ax
t:bf=a9^ -1
bg=15
ai=int32(1)<<(uint(be)%32)
x=a1
V=base.I64_extend_i32_u(int32(int64(int32(uint32(bf&65535)>>(uint(N&bg)%32)))|int64(bf<<(uint((0-N)&bg)%32))))&65535
u:bh=(base.I32_wrap_i64(base.I64_ctz(V))+N)&15
if bh!=0{goto v
}
aj=ai
Q=x
w:b1=(V-1)&V
if b1==0{y=Q
goto a
}
if aj!=0{ai=aj
x=Q
V=b1
goto u
}
y=Q
a:bk=15
bl=(N-1)&bk
if bl!=0{goto x
}
bm=bk
y:ak=bm+bl
*_u8(a,uint32(f))=uint8(ak)
*_u8(a,uint32(ak+f))=uint8(v)
bn= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bn+1
*_i32(a,uint32(a0+ak<<2))=bn
if y==0{goto z
}
bo=X+aw
R=d+X
bp=4
al=3
c=l1+bp
bq=l2-al
am=0
g=al
A:z= *_i32(a,uint32(F+am<<2))
if uint32(X)<=uint32(z){goto B
}
ap=z+aw
cl= *_i32(a,uint32(ap))
cm= *_i32(a,uint32(l1))
if cl!=cm{E=g
goto b
}
A=ap+4
by=c+(bo-A)
if uint32(by)<uint32(l2){goto C
}
T=l2
D:bz=T-3
if uint32(c)<uint32(bz){goto E
}
B=A
l=c
F:if uint32(T-1)<=uint32(l){aq=B
n=l
goto e
}
cn=int32(*_u16(a,uint32(B)))
co=int32(*_u16(a,uint32(l)))
if cn!=co{aq=B
n=l
goto e
}
bH=2
aq=B+bH
n=l+bH
e:if uint32(n)<uint32(T){goto G
}
bI=n
H:h=bI-c
f:if bo==h+A{goto I
}
bV=h
J:i=bV+4
c:if uint32(i)<=uint32(g){E=g
goto b
}
*_i32(a,uint32(l3))=b+al-z
if l1+i==l2{au=i
goto g
}
E=i
b:bY=am+1
if bY!=y{am=bY
g=E
goto A
}
au=E
g:m.G0=F+256
return au
m:I=l0+44
t= *_i32(a,uint32(l0)+28)
if uint32(b-t)<385{goto K
}
if uint32(t)<=4294967199{goto L
}
ab=H
ac=G
M:j=b-32
aH=8
aI=1
aJ=l1+aI
aK=j+d
aL=aJ-aK+aI
if uint32(aH)<=uint32(aL){goto N
}
aM=aL
O:if uint32(aK)<=uint32(aJ){goto P
}
ad=0
Q:if uint32(j+ad)<=uint32(j){L=j
ae=ab
af=ac
goto h
}
b9= *_i32(a,uint32(l0)+36)
cC= *_i64(a,uint32(l0)+80)
K=j
aN=ad
R:cD= *_i64(a,uint32(K+d))
cE=int64(uint64(cD*-3523014627193847808^cC)>>(uint(base.I64_extend_i32_u(56-b9))%64))
*_u32(a,uint32(I+K&7<<2))=uint32(cE)
aO=1
aP=aN-aO
if aP!=0{K=K+aO
aN=aP
goto R
}
L=j
ae=ab
af=ac
h:if uint32(L)<uint32(b){goto S
}
T: *_i32(a,uint32(l0)+28)=b
aY=I+b&7<<2
cd= *_i32(a,uint32(aY))
cI= *_i64(a,uint32(b+d)+8)
cJ=int64(uint64(cI*-3523014627193847808^b0)>>(uint(base.I64_extend_i32_u(56-Y))%64))
*_u32(a,uint32(aY))=uint32(cJ)
v=cd
goto n
K:L=t
ae=H
af=G
goto h
L:J=av
U:ay=t+J
az=I+ay&7<<2
aA= *_i32(a,uint32(az))
cz= *_i64(a,uint32(l0)+80)
cA= *_i64(a,uint32(J+(t+d+8)))
cB=int64(uint64(cz^cA*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-Y))%64))
*_u32(a,uint32(az))=uint32(cB)
aB=int32(uint32(aA)>>4)&268435440
Z=G+aB
aC=15
b6=int32(*_u8(a,uint32(Z)))
aD=(b6-1)&aC
if aD!=0{goto V
}
aE=aC
W:aa=aE+aD
*_u8(a,uint32(Z))=uint8(aa)
*_u8(a,uint32(Z+aa))=uint8(aA)
aF=2
*_i32(a,uint32(H+aB<<(uint(aF)%32)+aa<<(uint(aF)%32)))=ay
aG=J+1
if aG!=96{J=aG
goto U
}
b7= *_i32(a,uint32(l0)+40)
b8= *_i32(a,uint32(l0)+92)
ab=b8
ac=b7
goto M
V:aE=0
goto W
N:aM=aH
goto O
P:ad=aM
goto Q
S:ca= *_i32(a,uint32(l0)+4)
cb= *_i32(a,uint32(l0)+36)
u=L
X:aQ=I+u&7<<2
aR= *_i32(a,uint32(aQ))
cF= *_i64(a,uint32(l0)+80)
cG= *_i64(a,uint32(u+(ca+8)))
cH=int64(uint64(cF^cG*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-cb))%64))
*_u32(a,uint32(aQ))=uint32(cH)
aS=int32(uint32(aR)>>4)&268435440
ag=af+aS
aT=15
cc=int32(*_u8(a,uint32(ag)))
aU=(cc-1)&aT
if aU!=0{goto Y
}
aV=aT
Z:ah=aV+aU
*_u8(a,uint32(ag))=uint8(ah)
*_u8(a,uint32(ag+ah))=uint8(aR)
aW=2
*_i32(a,uint32(ae+aS<<(uint(aW)%32)+ah<<(uint(aW)%32)))=u
aX=u+1
if uint32(aX)<uint32(b){u=aX
goto X
}
goto T
Y:aV=0
goto Z
o:bb=b-ba
goto p
q:bc=W
goto r
s:be=bd
goto t
v:bi= *_i32(a,uint32(a0+bh<<2))
if uint32(bi)<uint32(bc){y=x
goto a
}
*_i32(a,uint32(F+x<<2))=bi
bj=1
aj=ai-bj
Q=x+bj
goto w
x:bm=0
goto y
z:au=3
goto g
i:if uint32(l2-1)<=uint32(r){s=r
at=D
goto j
}
cv=int32(*_u16(a,uint32(D)))
cw=int32(*_u16(a,uint32(r)))
if cv!=cw{s=r
at=D
goto j
}
bW=2
s=r+bW
at=D+bW
j:if uint32(s)<uint32(l2){goto aa
}
bX=s
ab:i=bX-l1
goto c
ac:i=int32(uint32(base.I32_ctz(bs^bt))>>3)
goto c
B:an=z+d
br=3
cj= *_i32(a,uint32(an+g-br))
ck= *_i32(a,uint32(l1+g-br))
if cj!=ck{E=g
goto b
}
if uint32(bq)<=uint32(l1){goto ad
}
bs= *_i32(a,uint32(an))
bt= *_i32(a,uint32(l1))
if bs!=bt{goto ac
}
S=0
ae:bu=S+(z+(d+bp))
ao=S+c
if uint32(bq)<=uint32(ao){r=ao
D=bu
goto i
}
bv=S+4
bw= *_i32(a,uint32(bu))
bx= *_i32(a,uint32(ao))
if bw==bx{S=bv
goto ae
}
i=int32(uint32(base.I32_ctz(bx^bw))>>3)+bv
goto c
ad:r=l1
D=an
goto i
af:h=int32(uint32(base.I32_ctz(bA^bB))>>3)
goto f
C:T=by
goto D
E:bA= *_i32(a,uint32(A))
bB= *_i32(a,uint32(c))
if bA!=bB{goto af
}
bZ=8
k=0
ag:bC=k+(l1+bZ)
if uint32(bz)<=uint32(bC){goto ah
}
bD=k+4
bE= *_i32(a,uint32(k+(ap+bZ)))
bF= *_i32(a,uint32(bC))
if bE==bF{k=bD
goto ag
}
h=int32(uint32(base.I32_ctz(bF^bE))>>3)+bD
goto f
ah:bG=4
B=A+k+bG
l=c+k+bG
goto F
G:cp=int32(*_u8(a,uint32(aq)))
cq=int32(*_u8(a,uint32(n)))
bI=n+base.B2i32(cp==cq)
goto H
I:U=c+h
bJ=l2-3
if uint32(bJ)<=uint32(U){goto ai
}
bK= *_i32(a,uint32(R))
bL= *_i32(a,uint32(U))
if bK!=bL{goto aj
}
bM=4
bN=c+h
o=0
ak:bO=bN+bM+o
if uint32(bJ)<=uint32(bO){goto al
}
bP=o+4
bQ= *_i32(a,uint32(o+(R+bM)))
bR= *_i32(a,uint32(bO))
if bQ==bR{o=bP
goto ak
}
as=int32(uint32(base.I32_ctz(bQ^bR))>>3)+bP
k:bV=as+h
goto J
aj:as=int32(uint32(base.I32_ctz(bK^bL))>>3)
goto k
d:if uint32(q)<uint32(l2){goto am
}
bU=q
an:as=bU-U
goto k
l:if uint32(l2-1)<=uint32(p){ar=C
q=p
goto d
}
cr=int32(*_u16(a,uint32(C)))
cs=int32(*_u16(a,uint32(p)))
if cr!=cs{ar=C
q=p
goto d
}
bT=2
ar=C+bT
q=p+bT
goto d
ai:C=R
p=U
goto l
al:bS=4
C=R+o+bS
p=bN+o+bS
goto l
am:ct=int32(*_u8(a,uint32(ar)))
cu=int32(*_u8(a,uint32(q)))
bU=q+base.B2i32(ct==cu)
goto an
aa:cx=int32(*_u8(a,uint32(at)))
cy=int32(*_u8(a,uint32(s)))
bX=s+base.B2i32(cx==cy)
goto ab
}
func Fn15749(m*base.Module,l0 int32){a:=m.M
var aw,bv,W,r,c,bw,d,bx,ax,B,by,C,bz,bA,ay,az int32
var X,bB,bC,aA,bD,D,aB,Y,aC,aD,bE,E,aE,bF,bG,bH int32
var bI,bJ,bK,bL,bM,Z,aF,bN,aa,aG,bO,bP,aH,bQ,bR,b int32
var aI,bS,aJ,F,aK,ab,G,s,bT,aL,bU,bV,aM,bW,bX,bY int32
var bZ,aN,b0,g,ac,aO,ad,i,b1,H,e,ae,b2,af,aP,t int32
var u,b3,I,b4,ag,J,b5,aQ,b6,b7,b8,b9,ca,cb,j,cc int32
var aR,aS,ah,ai,aT,cd,aU,aV,ce,cf,K,aW,cg,ch,k,l int32
var aX,n,v,L,ci,aj,aY,ak,al,N,aZ,a0,f,a1,cj,ck int32
var a2,cl,cm,cn,a3,co,am,a4,O,cp,cq,cr,a5,h,w,a6 int32
var a7,a8,o,a9,ba,bb,bc,bd,an,be,ao,bf,bg,bh,x,p int32
var ap,aq,bi,P,ar,bj,cs,y,bk,z,bl,ct,cu,Q,cv,q int32
var bm,R,as,bn,at,cw,bo,S,bp,T,bq,au,U,A,cx,br int32
var cy,cz,bs,cA,cB,cC,cD,bt,cE,V,av,bu int32
aw=0
bv= *_i32(a,uint32(l0)+56)
if bv==aw{goto l
}
W= *_i32(a,uint32(l0)+52)
if W<=0{L=W
goto g
}
r=aw
c=W
t:bw= *_i32(a,uint32(l0)+56)
d= *_i32(a,uint32(bw+r<<2))
if d==0{b=c
goto a
}
bx= *_i32(a,uint32(d)+24)
if bx!=1{b=c
goto a
}
ax= *_i32(a,uint32(d))
switch ax-2{case 0,3:b=c
goto a
default:}
B= *_i32(a,uint32(d)+28)
by= *_i32(a,uint32(B))
if by!=0{b=c
goto a
}
C= *_i32(a,uint32(B)+4)
if C<0{b=c
goto a
}
if r==C{b=c
goto a
}
bz= *_i32(a,uint32(B)+8)
if 0<=bz{b=c
goto a
}
if ax==1{b=c
goto a
}
bA= *_i32(a,uint32(B)+12)
if 0<=bA{b=c
goto a
}
ay= *_i32(a,uint32(d)+36)
if ay<=0{goto m
}
az=ay
X=0
u:bB= *_i32(a,uint32(l0)+56)
bC= *_i32(a,uint32(d)+40)
aA=2
bD= *_i32(a,uint32(bC+X<<(uint(aA)%32)))
D= *_i32(a,uint32(bB+bD<<(uint(aA)%32)))
aB= *_i32(a,uint32(D)+24)
if 0<aB{goto v
}
aa=az
w:aG=X+1
if aG<aa{az=aa
X=aG
goto u
}
bO= *_i32(a,uint32(d))
if bO!=2{goto m
}
bP= *_i32(a,uint32(l0)+56)
aH=2
bQ= *_i32(a,uint32(bP+C<<(uint(aH)%32)))
*_i32(a,uint32(bQ))=aH
m: *_i32(a,uint32(d))=5
*_i32(a,uint32(d)+24)=0
bR= *_i32(a,uint32(l0)+52)
b=bR
a:aI=r+1
if aI<b{r=aI
c=b
goto t
}
if b<=0{L=b
goto g
}
bS= *_i32(a,uint32(l0)+56)
aJ=0
F=aJ
aK=aJ
ab=b
G=bS
x:s= *_i32(a,uint32(F+G))
if s==0{g=ab
ac=G
goto n
}
bT= *_i32(a,uint32(s))
if bT!=5{g=ab
ac=G
goto n
}
aL= *_i32(a,uint32(s)+28)
if aL!=0{goto y
}
z:aM= *_i32(a,uint32(s)+40)
if aM!=0{goto A
}
B:bY= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[bY].(func(*base.Module,int32))(m,s)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
aN= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(aN+F))=0
b0= *_i32(a,uint32(l0)+52)
g=b0
ac=aN
n:aO=aK+1
if aO<g{F=F+4
aK=aO
ab=g
G=ac
goto x
}
if g<=0{L=g
goto g
}
ad=g
i=0
C:b1= *_i32(a,uint32(l0)+56)
H=ad-1
e= *_i32(a,uint32(b1+H<<2))
if e==0{n=i
goto d
}
ae= *_i32(a,uint32(e)+24)
if ae==0{goto D
}
if ae<=0{n=i
goto d
}
af=8
aP=0
t=ae
u=i
E:b3= *_i32(a,uint32(e)+28)
I=b3+af
b4= *_i32(a,uint32(I-8))
if b4!=0{k=t
l=u
goto e
}
ag=I-4
J= *_i32(a,uint32(ag))
if J<0{k=t
l=u
goto e
}
if H==J{goto F
}
b5= *_i32(a,uint32(I+4))
if 0<=b5{k=t
l=u
goto e
}
aQ=1
*_i32(a,uint32(e)+4)=aQ
*_i32(a,uint32(ag))= -2
b6= *_i32(a,uint32(I))
Fn15754(m,l0,H,J,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
b8=m.G0
b9=m.G4
if b8-b9<65536{goto G
}
ca=m.G0
m.G0=ca-32
cb= *_i32(a,uint32(l0)+56)
j= *_i32(a,uint32(cb+J<<2))
if j==0{goto h
}
cc= *_i32(a,uint32(j)+4)
if uint32(cc)<2{goto h
}
aR=0
*_i32(a,uint32(j)+4)=aR
aS= *_i32(a,uint32(j)+24)
if aS<=aR{goto h
}
ah=4
ai=aS
aT=0
H:cd= *_i32(a,uint32(j)+28)
aU=cd+ah
aV= *_i32(a,uint32(aU))
if aV<0{K=ai
goto o
}
ce= *_i32(a,uint32(aU-4))
if ce!=0{K=ai
goto o
}
Fn15755(m,l0,aV)
a=m.M
cf= *_i32(a,uint32(j)+24)
K=cf
o:aW=aT+1
if aW<K{ah=ah+20
ai=K
aT=aW
goto H
}
h:cg=m.G0
m.G0=cg+32
*_i32(a,uint32(e)+4)=0
ch= *_i32(a,uint32(e)+24)
k=ch
l=aQ
e:aX=aP+1
if aX<k{af=af+20
aP=aX
t=k
u=l
goto E
}
n=l
d:if 1<ad{ad=H
i=n
goto C
}
v= *_i32(a,uint32(l0)+52)
if n!=0{goto I
}
L=v
g:ci= *_i32(a,uint32(l0)+56)
h=L
w=ci
J:a6=0
if h<=a6{x=h
p=w
ap=a6
goto p
}
a7=h&3
a8=0
if 4<=uint32(h){goto K
}
be=a8
L:ao=w+be<<2
bf=a7
M:bg= *_i32(a,uint32(ao))
if bg!=0{goto N
}
O:bh=bf-1
if bh!=0{ao=ao+4
bf=bh
goto M
}
P:x=h
p=w
ap=1
p:aq= *_i32(a,uint32(p))
if aq==0{goto q
}
bi=1
*_i32(a,uint32(aq)+12)=bi
P=aq
Q: *_i32(a,uint32(P)+12)=2
ar=0
bj= *_i32(a,uint32(P)+24)
if ar<bj{goto R
}
R=ar
S:if R!=0{goto T
}
if x<2{S=R
goto i
}
as=p+4
bn=x-bi
U:at= *_i32(a,uint32(as))
if at!=0{goto V
}
W:bo=bn-1
if bo!=0{as=as+4
bn=bo
goto U
}
q:if ap==0{goto l
}
bp=0
T=bp
bq=bp
au=x
U=p
X:A= *_i32(a,uint32(T+U))
if A==0{V=au
av=U
goto r
}
cx= *_i32(a,uint32(A)+12)
if cx!=0{V=au
av=U
goto r
}
br= *_i32(a,uint32(A)+28)
if br!=0{goto Y
}
Z:bs= *_i32(a,uint32(A)+40)
if bs!=0{goto aa
}
s:cC= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cC].(func(*base.Module,int32))(m,A)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
bt= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(bt+T))=0
cE= *_i32(a,uint32(l0)+52)
V=cE
av=bt
r:bu=bq+1
if bu<V{T=T+4
bq=bu
au=V
U=av
goto X
}
l:return
I:aj= *_i32(a,uint32(l0)+56)
aY=0
if v<=aY{x=v
p=aj
ap=aY
goto p
}
ak=0
ab:al= *_i32(a,uint32(aj+ak<<2))
if al==0{goto c
}
N= *_i32(a,uint32(al)+24)
if N<=0{goto c
}
aZ= *_i32(a,uint32(al)+28)
a0=0
if N!=1{goto ac
}
a4=a0
ad:O=aZ+a4*20
cp= *_i32(a,uint32(O))
if cp!=0{goto c
}
cq= *_i32(a,uint32(O)+12)
if 0<=cq{goto c
}
cr= *_i32(a,uint32(O)+4)
if cr<0{goto c
}
*_i32(a,uint32(O)+4)= -1
c:a5=ak+1
if a5!=v{ak=a5
goto ab
}
h=v
w=aj
goto J
v:Y=12
aC=0
aD=aB
ae:bE= *_i32(a,uint32(D)+28)
E=bE+Y
aE=E-8
bF= *_i32(a,uint32(aE))
if r==bF{goto af
}
Z=aD
ag:aF=aC+1
if aF<Z{Y=Y+20
aC=aF
aD=Z
goto ae
}
bN= *_i32(a,uint32(d)+36)
aa=bN
goto w
af: *_i32(a,uint32(aE))= -1
bG= *_i32(a,uint32(E-12))
bH= *_i32(a,uint32(l0)+56)
bI= *_i32(a,uint32(bH+C<<2))
bJ= *_i32(a,uint32(E-4))
bK= *_i32(a,uint32(E))
Fn15753(m,l0,D,bG,bI,bJ,bK)
a=m.M
bL=m.ExcPending
if bL==0{bM= *_i32(a,uint32(D)+24)
Z=bM
goto ag
}
b:return
y:bU= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[bU].(func(*base.Module,int32))(m,aL)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
goto z
A:bW= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[bW].(func(*base.Module,int32))(m,aM)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
goto B
D:b2= *_i32(a,uint32(e))
if b2==2{n=i
goto d
}
*_i32(a,uint32(e))=4
n=i
goto d
F: *_i32(a,uint32(ag))= -1
k=t
l=u
goto e
G:base.Wasm_trap_unreachable()
for{}
ac:f=aZ
a1=a0
ah:cj= *_i32(a,uint32(f))
if cj!=0{goto j
}
ck= *_i32(a,uint32(f+12))
if 0<=ck{goto j
}
a2=f+4
cl= *_i32(a,uint32(a2))
if cl<0{goto j
}
*_i32(a,uint32(a2))= -1
j:cm= *_i32(a,uint32(f+20))
if cm!=0{goto k
}
cn= *_i32(a,uint32(f+32))
if 0<=cn{goto k
}
a3=f+24
co= *_i32(a,uint32(a3))
if co<0{goto k
}
*_i32(a,uint32(a3))= -1
k:am=a1+2
if N&2147483646!=am{f=f+40
a1=am
goto ah
}
if N&1==0{goto c
}
a4=am
goto ad
K:o=w
a9=a8
ai:ba= *_i32(a,uint32(o))
if ba!=0{goto aj
}
ak:bb= *_i32(a,uint32(o+4))
if bb!=0{goto al
}
am:bc= *_i32(a,uint32(o+8))
if bc!=0{goto an
}
ao:bd= *_i32(a,uint32(o+12))
if bd!=0{goto ap
}
aq:an=a9+4
if h&2147483644!=an{o=o+16
a9=an
goto ai
}
if a7==0{goto P
}
be=an
goto L
aj: *_i32(a,uint32(ba)+12)=0
goto ak
al: *_i32(a,uint32(bb)+12)=0
goto am
an: *_i32(a,uint32(bc)+12)=0
goto ao
ap: *_i32(a,uint32(bd)+12)=0
goto aq
N: *_i32(a,uint32(bg)+12)=0
goto O
R:cs= *_i32(a,uint32(P)+28)
y=cs
bk=bj
z=ar
ar:bl= *_i32(a,uint32(y+4))
if bl<0{q=z
goto f
}
ct= *_i32(a,uint32(y))
if ct==0{goto as
}
at:Q= *_i32(a,uint32(p+bl<<2))
if Q==0{q=z
goto f
}
cv= *_i32(a,uint32(Q)+12)
if cv!=0{q=z
goto f
}
*_i32(a,uint32(Q)+12)=1
q=Q
f:bm=bk-1
if bm!=0{y=y+20
bk=bm
z=q
goto ar
}
R=q
goto S
as:cu= *_i32(a,uint32(y+12))
if cu<0{q=z
goto f
}
goto at
i:if S!=0{P=S
goto Q
}
goto q
T:S=R
goto i
V:cw= *_i32(a,uint32(at)+12)
if cw==1{S=at
goto i
}
goto W
Y:cy= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cy].(func(*base.Module,int32))(m,br)
a=m.M
cz=m.ExcPending
if cz!=0{goto b
}
goto Z
aa:cA= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cA].(func(*base.Module,int32))(m,bs)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
goto s
goto s
}
func Fn15783(m*base.Module,l0 int32){a:=m.M
var af,ag,ah,e,f,I,C,ai,c,aj,u,ak,al,am,D,an int32
var ao,ap,J,K,L,l,aq,ar,v,as,h,N,at,O,P,Q int32
var n,au,av,w,aw,ax,E,ay,R,S,T,o,az,aA,x,aB int32
var U,aC,V,W,X,p,aD,aE,y,aF,aG,Y,F,aH,Z,aa int32
var ab,q,aI,aJ,z,aK,r,aL,b,aM,A,aN,ac,ad,aO,aP int32
var aQ,ae,aR,aS,t,s,aT,aU,aV,aW,g,G,aX,d,aY,B int32
var aZ,a0,a1,H,a2,a3,a4 int32
var i,j,k int64
_,_,_=an,aU,a2
af=m.G0
ag=m.G4
if af-ag<65536{goto i
}
ah=m.G0
e=ah-80
m.G0=e
f= *_i32(a,uint32(l0)+4)
I=int32(*_u8(a,uint32(f)))
if I!=92{goto j
}
*_i32(a,uint32(l0)+4)=f+1
h=int32(*_u8(a,uint32(f)+1))
if h!=80{goto k
}
U=f+2
*_i32(a,uint32(l0)+4)=U
aC=int32(*_u8(a,uint32(f)+2))
if aC!=123{goto l
}
*_i32(a,uint32(l0)+4)=f+3
Fn15786(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Y= *_i32(a,uint32(l0)+32)
if Y!=0{goto m
}
n:F= *_i32(a,uint32(l0)+4)
aH=int32(*_u8(a,uint32(F)))
if aH!=125{goto o
}
*_i32(a,uint32(l0)+4)=F+1
b:m.G0=e+80
return
i:base.Wasm_trap_unreachable()
for{}
j:if I==46{goto p
}
J=1450
*_i32(a,uint32(l0)+12)=J
K= *_i32(a,uint32(l0))
L=9165835
*_i32(a,uint32(e))=L
l=0
aq=Fn15158(m,l,l,l,l,l,14,J,3,l,L,K,l,f-K,9740734,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=aq{goto b
}
*_i32(a,uint32(l0)+12)=2
v=0
Fn15147(m,v,v,v,14,v)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
p:C= *_i32(a,uint32(l0)+32)
if C==0{goto q
}
al= *_i32(a,uint32(C)+4)
if al!=3{goto f
}
am= *_i32(a,uint32(l0)+16)
D=0
an=Fn15785(m,l0,C,am,6,D,D,D)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f:ap= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ap+1
goto b
q:ai= *(*int32)(unsafe.Add(a,_consts[88]))
c=m.T0[ai].(func(*base.Module,int32)int32)(m,64)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if c==0{goto r
}
i=0
*_i64(a,uint32(c)+8)=i
*_i64(a,uint32(c))=i
*_i64(a,uint32(c)+56)=i
*_i64(a,uint32(c)+48)=i
*_i64(a,uint32(c)+40)=i
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=i
*_i32(a,uint32(c)+8)=2
*_i32(a,uint32(c)+4)=6
*_i32(a,uint32(l0)+32)=c
goto f
a:return
r: *_i32(a,uint32(l0)+12)=2
u=0
Fn15147(m,u,u,u,14,u)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
goto f
s:if h&252==40{goto g
}
switch h-33{case 0,1,2,3,4,11,12,13,14,25,26,28,29,30,31,58,59,60,61,63,77,81,83,84,90,91,92,93:goto g
default:case 34:goto t
case 35:goto u
case 40:goto v
case 50:goto w
case 54:goto x
case 66:goto y
case 67:goto z
case 72:goto A
case 82:g=7
goto c
case 86:goto B
}
*_i32(a,uint32(l0)+12)=1450
Fn15752(m,l0,9575729)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
k:if h!=112{goto s
}
N=f+2
*_i32(a,uint32(l0)+4)=N
at=int32(*_u8(a,uint32(f)+2))
if at!=123{goto C
}
*_i32(a,uint32(l0)+4)=f+3
Fn15786(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
E= *_i32(a,uint32(l0)+4)
ay=int32(*_u8(a,uint32(E)))
if ay!=125{goto D
}
*_i32(a,uint32(l0)+4)=E+1
goto b
C:O=1450
*_i32(a,uint32(l0)+12)=O
P= *_i32(a,uint32(l0))
Q=9560830
*_i32(a,uint32(e)+32)=Q
n=0
au=Fn15158(m,n,n,n,n,n,14,O,3,n,Q,P,n,N-P,9740734,e+32)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if 0<=au{goto b
}
*_i32(a,uint32(l0)+12)=2
w=0
Fn15147(m,w,w,w,14,w)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
D:R=1450
*_i32(a,uint32(l0)+12)=R
S= *_i32(a,uint32(l0))
T=9560812
*_i32(a,uint32(e)+16)=T
o=0
az=Fn15158(m,o,o,o,o,o,14,R,3,o,T,S,o,E-S,9740734,e+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<=az{goto b
}
*_i32(a,uint32(l0)+12)=2
x=0
Fn15147(m,x,x,x,14,x)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
l:V=1450
*_i32(a,uint32(l0)+12)=V
W= *_i32(a,uint32(l0))
X=9560830
*_i32(a,uint32(e)+64)=X
p=0
aD=Fn15158(m,p,p,p,p,p,14,V,3,p,X,W,p,U-W,9740734,e- -64)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if 0<=aD{goto b
}
*_i32(a,uint32(l0)+12)=2
y=0
Fn15147(m,y,y,y,14,y)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
m: *_i32(a,uint32(Y)+28)=1
goto n
o:Z=1450
*_i32(a,uint32(l0)+12)=Z
aa= *_i32(a,uint32(l0))
ab=9560812
*_i32(a,uint32(e)+48)=ab
q=0
aI=Fn15158(m,q,q,q,q,q,14,Z,3,q,ab,aa,q,F-aa,9740734,e+48)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if 0<=aI{goto b
}
*_i32(a,uint32(l0)+12)=2
z=0
Fn15147(m,z,z,z,14,z)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
c: *_i32(a,uint32(l0)+4)=f+2
G= *_i32(a,uint32(l0)+32)
if G==0{goto E
}
a0= *_i32(a,uint32(G)+4)
if a0!=3{goto b
}
a1= *_i32(a,uint32(l0)+16)
H=0
a2=Fn15785(m,l0,G,a1,g,H,H,H)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
x:g=16
goto c
B:g=15
goto c
u:g=14
goto c
z:g=13
goto c
t:g=12
goto c
y:g=11
goto c
v:g=10
goto c
A:g=9
goto c
w:g=8
goto c
g:r= *_i32(a,uint32(l0)+32)
if r==0{goto F
}
aQ= *_i32(a,uint32(r)+4)
if aQ!=3{goto d
}
switch h-110{case 0:goto G
default:t=r
s=h
case 4:goto H
case 6:goto I
case 7:goto J
}
e:aT= *_i32(a,uint32(l0)+16)
aU=Fn15785(m,l0,t,aT,2,s,s,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
d:aW= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aW+1
goto b
F:aL= *(*int32)(unsafe.Add(a,_consts[88]))
b=m.T0[aL].(func(*base.Module,int32)int32)(m,64)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if b==0{goto K
}
j=0
*_i64(a,uint32(b)+8)=j
*_i64(a,uint32(b))=j
*_i64(a,uint32(b)+56)=j
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=j
*_i64(a,uint32(b)+32)=j
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=j
ac=2
*_i32(a,uint32(b)+8)=ac
*_i32(a,uint32(b)+4)=ac
*_i32(a,uint32(l0)+32)=b
switch h-110{case 0:goto L
default:case 4:goto M
case 6:goto N
case 7:goto O
}
*_i32(a,uint32(b)+32)=h
goto d
K: *_i32(a,uint32(l0)+12)=2
A=0
Fn15147(m,A,A,A,14,A)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
goto d
O:ad=Fn15787(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if ad<0{goto b
}
aP= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aP)+32)=ad
goto d
N: *_i32(a,uint32(b)+32)=9
goto d
M: *_i32(a,uint32(b)+32)=13
goto d
L: *_i32(a,uint32(b)+32)=10
goto d
J:ae=Fn15787(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ae<0{goto b
}
aS= *_i32(a,uint32(l0)+32)
t=aS
s=ae
goto e
I:t=r
s=9
goto e
H:t=r
s=13
goto e
G:t=r
s=10
goto e
E:aX= *(*int32)(unsafe.Add(a,_consts[88]))
d=m.T0[aX].(func(*base.Module,int32)int32)(m,64)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if d==0{goto P
}
k=0
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
*_i64(a,uint32(d)+56)=k
*_i64(a,uint32(d)+48)=k
*_i64(a,uint32(d)+40)=k
*_i64(a,uint32(d)+32)=k
*_i64(a,uint32(d)+24)=k
*_i32(a,uint32(d)+16)=0
*_i32(a,uint32(d)+8)=2
*_i32(a,uint32(d)+4)=g
h: *_i32(a,uint32(l0)+32)=d
goto b
P: *_i32(a,uint32(l0)+12)=2
B=0
Fn15147(m,B,B,B,14,B)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto h
goto h
}
func Fn22959(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,aE,aF,aG,r,aH,aI,aJ,z,N,aK,aL,aM,O,aN,A int32
var B,aO,P,Q,aP,aQ,aR,C,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,R,d,k,S,s,T,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,U,bc,V,bd,be,W,X,Y,bf,bg,bh,bi,o,bj int32
var bk,Z,bl,bm,bn,bo,bp,bq,D,aa,br,ab,bs,bt,bu,bv int32
var bw,t,ac,bx,by,ad,bz,ae,bA,bB,bC,bD,h,bE,bF,bG int32
var bH,af,ag,bI,bJ,bK,bL,b,bM,bN,E,bO,bP,bQ,bR,u int32
var F,bS,bT,G,ah,ai,aj,H,ak,c,l,e,bU,v,bV,bW int32
var bX,bY,bZ,b0,b1,b2,al,b3,w,am,x,b4,b5,an,b6,I int32
var b7,b8,i,b9,ca,ao,cb,cc,cd,ce,J,ap,cf,cg,ch,f int32
var aq,ar,ci,as,cj,p,n,ck,j,cl,cm,at,cn,co,cp,cq int32
var cr,cs,ct,au,av,cu,cv,cw,cx,K,cy,cz,L,cA,q,cB int32
var cC,aw,ax int32
var cD,cE,y,cF,ay,az,aA,aB,aC,aD,cG,cH int64
_,_,_,_,_,_,_=aQ,aW,aY,a6,a8,bG,cd
g=0
aE=m.G0
aF=m.G4
if aE-aF<65536{goto q
}
aG=m.G0
r=aG-16
m.G0=r
aH=int32(*_u8(a,uint32(l0)+17))
if uint32(aH)<=1{goto r
}
s:aJ= *_i32(a,uint32(l0)+104)
if 0<aJ{goto t
}
u:A= *_i32(a,uint32(l0)+72)
B= *_i32(a,uint32(A))
aO=int32(*_u8(a,uint32(l0)+4))
if aO!=0{goto v
}
if B==0{goto i
}
Q=B
w:aP= *_i32(a,uint32(Q)+4)
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,A)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(A))=0
i:C= *_i32(a,uint32(l0)+100)
if C!=0{goto x
}
y:R=0
*_i32(a,uint32(l0)+56)=R
*_i64(a,uint32(l0)+100)=0
d= *_i32(a,uint32(l0)+68)
k= *_i32(a,uint32(d))
if k==R{b=g
goto b
}
if k==24563448{goto z
}
U=int32(*_u8(a,uint32(l0)+5))
switch U-1{case 0:goto A
default:case 2:goto B
}
if 4<uint32(U){goto j
}
bj=int32(*_u8(a,uint32(l0)+4))
if bj==0{goto j
}
A:if l1==0{goto C
}
Z=1
D:cE= *_i64(a,uint32(l0)+80)
if cE==0{goto E
}
y= *_i64(a,uint32(l0)+176)
if Z|base.B2i32(y==0)==1{goto F
}
bo= *_i32(a,uint32(k)+12)
bp=m.T0[bo].(func(*base.Module,int32,int32,int32,int64)int32)(m,d,24563536,28,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
D=bp
G:if D!=0{h=D
goto c
}
aa=0
br=int32(*_u8(a,uint32(l0)+7))
if br==aa{goto H
}
t=aa
I:if t!=0{h=t
goto c
}
if y<=0{h=t
goto c
}
ac= *_i32(a,uint32(l0)+68)
bx= *_i32(a,uint32(ac))
by= *_i32(a,uint32(bx)+24)
ad=m.T0[by].(func(*base.Module,int32,int32)int32)(m,ac,r+8)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ad!=0{h=ad
goto c
}
cF= *_i64(a,uint32(r)+8)
if cF<=y{h=0
goto c
}
ae= *_i32(a,uint32(l0)+68)
bA= *_i32(a,uint32(ae))
bB= *_i32(a,uint32(bA)+16)
bC=m.T0[bB].(func(*base.Module,int32,int64)int32)(m,ae,y)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
h=bC
c: *_i64(a,uint32(l0)+80)=0
b=h
b:bM= *_i32(a,uint32(l0)+60)
Fn22962(m,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
E=0
*_i32(a,uint32(l0)+48)=E
*_i32(a,uint32(l0)+60)=E
if b==E{goto J
}
K:i= *_i32(a,uint32(l0)+232)
if i!=0{goto L
}
if l2==0{f=b
goto d
}
if b!=0{f=b
goto d
}
ap= *_i32(a,uint32(l0)+28)
cf= *_i32(a,uint32(l0)+36)
if uint32(cf)<=uint32(ap){f=0
goto d
}
cg=Fn22958(m,l0,ap)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
f=cg
d:if l2==0{p=f
goto h
}
if f!=0{p=f
goto h
}
aq= *_i32(a,uint32(l0)+64)
ar= *_i32(a,uint32(aq))
if ar!=0{goto M
}
N:p=0
h:n=0
ck=int32(*_u8(a,uint32(l0)+4))
if ck!=0{q=n
goto e
}
j= *_i32(a,uint32(l0)+232)
if j!=0{goto O
}
P:au= *_i32(a,uint32(l0)+64)
av= *_i32(a,uint32(au))
if av==0{goto Q
}
cu=int32(*_u8(a,uint32(l0)+13))
if cu==0{goto R
}
K=n
S:cy=int32(*_u8(a,uint32(l0)+18))
if cy==5{L=K
goto k
}
cz=1
*_u8(a,uint32(l0)+18)=uint8(cz)
L=K
k:cA=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(cA)
q=L
e:cB=0
*_u8(a,uint32(l0)+20)=uint8(cB)
cC=1
*_u8(a,uint32(l0)+17)=uint8(cC)
if p!=0{goto T
}
aw=q
U:ax=aw
V:m.G0=r+16
return ax
q:base.Wasm_trap_unreachable()
for{}
r:aI=int32(*_u8(a,uint32(l0)+18))
if uint32(aI)<2{ax=0
goto V
}
goto s
t:z=16
N=g
W:aK= *_i32(a,uint32(l0)+100)
aL= *_i32(a,uint32(aK+z))
Fn22962(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
O=N+1
aN= *_i32(a,uint32(l0)+104)
if O<aN{z=z+48
N=O
goto W
}
goto u
a:return 0
v:P=24563448
if B==P{Q=P
goto w
}
goto i
x:aS= *(*int32)(unsafe.Add(a,_consts[89]))
if aS!=0{goto X
}
Y:a0= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[a0].(func(*base.Module,int32))(m,C)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto y
X:aT= *(*int32)(unsafe.Add(a,_consts[91]))
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,C)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=28166848
aX= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=aX-aU
aY=28166884
aZ= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=aZ-1
goto Y
z:S= *_i32(a,uint32(d)+12)
if S!=0{goto Z
}
aa: *_i32(a,uint32(d))=0
b=g
goto b
Z:s=S
ab:T= *_i32(a,uint32(s))
a2= *(*int32)(unsafe.Add(a,_consts[89]))
if a2!=0{goto ac
}
ad:ba= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[ba].(func(*base.Module,int32))(m,s)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if T!=0{s=T
goto ab
}
goto aa
ac:a3= *(*int32)(unsafe.Add(a,_consts[91]))
a4=m.T0[a3].(func(*base.Module,int32)int32)(m,s)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=28166848
a7= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=a7-a4
a8=28166884
a9= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=a9-1
goto ad
j:bE=int32(*_u8(a,uint32(l0)+12))
bF= *_i32(a,uint32(k)+4)
bG=m.T0[bF].(func(*base.Module,int32)int32)(m,d)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(d))=0
if bE!=0{b=g
goto b
}
af= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(af)+28)
if ag==0{b=g
goto b
}
bI= *_i32(a,uint32(l0)+188)
bJ=int32(*_u8(a,uint32(l0)+9))
bK=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,af,bI,bJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b=bK
goto b
B:cD= *_i64(a,uint32(l0)+80)
if cD==0{goto ae
}
bc= *_i32(a,uint32(k)+16)
V=m.T0[bc].(func(*base.Module,int32,int64)int32)(m,d,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if V!=0{o=V
goto f
}
be=int32(*_u8(a,uint32(l0)+8))
if be==0{goto af
}
W=0
X=int32(*_u8(a,uint32(l0)+10))
if X==W{o=W
goto f
}
Y= *_i32(a,uint32(l0)+68)
bf= *_i32(a,uint32(Y))
bg= *_i32(a,uint32(bf)+20)
bh=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,Y,X)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
o=bh
f: *_i64(a,uint32(l0)+80)=0
b=o
goto b
ae:o=g
goto f
af:o=0
goto f
C:bk=int32(*_u8(a,uint32(l0)+12))
Z=base.B2i32(bk!=0)
goto D
E:h=g
goto c
F:bl= *_i32(a,uint32(k)+16)
bm=m.T0[bl].(func(*base.Module,int32,int64)int32)(m,d,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
D=bm
goto G
H:ab= *_i32(a,uint32(l0)+68)
bs=int32(*_u8(a,uint32(l0)+10))
bt= *_i32(a,uint32(ab))
bu= *_i32(a,uint32(bt)+20)
bv=m.T0[bu].(func(*base.Module,int32,int32)int32)(m,ab,bs|16)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
t=bv
goto I
J:bO=int32(*_u8(a,uint32(l0)+15))
if bO!=0{goto l
}
bP=int32(*_u8(a,uint32(l0)+12))
if bP==0{goto l
}
if l2==0{goto g
}
bQ= *_i32(a,uint32(l0)+64)
bR= *_i32(a,uint32(bQ))
if bR==0{goto g
}
u= *_i32(a,uint32(l0)+228)
F= *_i32(a,uint32(u)+24)
if F<0{goto ag
}
G=F
ah:ah= *_i32(a,uint32(u))
if ah==0{goto ai
}
ai=ah
aB=0
aj:aC=aB+100
aj= *_i32(a,uint32(ai)+40)
if aj!=0{ai=aj
aB=aC
goto aj
}
aD=aC
ak:if G==0{goto g
}
cG=base.I64_div_s(aD,base.I64_extend_i32_s(G))
if base.I32_wrap_i64(cG)<25{goto g
}
l:H= *_i32(a,uint32(l0)+228)
ak= *_i32(a,uint32(H))
if ak==0{I=H
goto m
}
c=ak
al:l= *_i32(a,uint32(c)+44)
e= *_i32(a,uint32(c)+12)
bU= *_i32(a,uint32(e)+8)
if c==bU{goto am
}
an:v= *_i32(a,uint32(c)+40)
if v==0{goto ao
}
*_i32(a,uint32(v)+44)=l
if l!=0{goto n
}
*_i32(a,uint32(e))=v
o:bW=int32(*_u16(a,uint32(c)+28))
bX=bW&65520|1
*_u16(a,uint32(c)+28)=uint16(bX)
cH= *_i64(a,uint32(c)+32)
if cH!=0{goto p
}
bY=int32(*_u8(a,uint32(e)+40))
if bY==0{goto p
}
bZ= *_i32(a,uint32(e)+52)
b0= *_i32(a,uint32(c))
b1= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[b1].(func(*base.Module,int32,int32,int32))(m,bZ,b0,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
p:al= *_i32(a,uint32(H))
if al!=0{c=al
goto al
}
b3= *_i32(a,uint32(l0)+228)
I=b3
m:b7= *_i32(a,uint32(l0)+28)
Fn23113(m,I,b7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto K
g:w= *_i32(a,uint32(l0)+228)
am= *_i32(a,uint32(w))
if am!=0{goto ap
}
aq:b6= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+8)=b6
I=w
goto m
ag:ay=1000000000
bS= *_i32(a,uint32(u)+36)
bT= *_i32(a,uint32(u)+32)
az=base.I64_div_s(0-base.I64_extend_i32_s(F)<<10,base.I64_extend_i32_s(bS+bT))
if ay<=az{goto ar
}
aA=az
as:G=base.I32_wrap_i64(aA)
goto ah
ar:aA=ay
goto as
ai:aD=0
goto ak
am: *_i32(a,uint32(e)+8)=l
goto an
n: *_i32(a,uint32(l)+40)=v
goto o
at:bV=2
*_u8(a,uint32(e)+41)=uint8(bV)
*_i32(a,uint32(e))=0
goto o
ao: *_i32(a,uint32(e)+4)=l
if l==0{goto at
}
goto n
ap:x=am
au:b4=int32(*_u16(a,uint32(x)+28))
b5=b4&65523
*_u16(a,uint32(x)+28)=uint16(b5)
an= *_i32(a,uint32(x)+40)
if an!=0{x=an
goto au
}
goto aq
L:b9=int32(*_u8(a,uint32(i)+44))
if b9==0{f=b
goto d
}
ca=int32(*_u8(a,uint32(i)+43))
if ca==0{goto av
}
aw:J=0
*_i32(a,uint32(i)+104)=J
*_u8(a,uint32(i)+44)=uint8(J)
*_u8(a,uint32(i)+47)=uint8(J)
f=b
goto d
av:ao= *_i32(a,uint32(i)+4)
cb= *_i32(a,uint32(ao))
cc= *_i32(a,uint32(cb)+56)
cd=m.T0[cc].(func(*base.Module,int32,int32,int32,int32)int32)(m,ao,0,1,9)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto aw
M:ci= *_i32(a,uint32(ar)+40)
as=m.T0[ci].(func(*base.Module,int32,int32,int32)int32)(m,aq,22,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if as!=12{p=as
goto h
}
goto N
O:cl=int32(*_u8(a,uint32(j)+43))
if cl==0{q=n
goto e
}
cm=0
*_u8(a,uint32(j)+43)=uint8(cm)
at= *_i32(a,uint32(j)+4)
cn=int32(*_i16(a,uint32(j)+40))
co= *_i32(a,uint32(at))
cp= *_i32(a,uint32(co)+56)
cq=m.T0[cp].(func(*base.Module,int32,int32,int32,int32)int32)(m,at,cn+3,1,6)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq!=0{goto ax
}
ct=int32(*_u8(a,uint32(j)+43))
if ct!=0{q=n
goto e
}
goto P
ax:cs=1
*_u8(a,uint32(j)+43)=uint8(cs)
q=n
goto e
Q:L=n
goto k
R:cv= *_i32(a,uint32(av)+32)
cw=m.T0[cv].(func(*base.Module,int32,int32)int32)(m,au,1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
K=cw
goto S
T:aw=p
goto U
}
func Fn23386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,bE,bF,bG,n,q,w,an,L,g,ao,ap,aq,ar,bH,as int32
var at,bI,bJ,au,av,bK,bL,bM,bN,aw,ax,bO,ay,bP,az,bQ int32
var aA,bR,aB,bS,bT,bU,bV,E,F,bW,aC,aD,h,u,c,d int32
var bX,v,aE,e,r,x,aF,N,i,aG,aH,aI,aJ,bY,aK,aL int32
var bZ,b0,aM,aN,b1,b2,b3,b4,aO,aP,b5,aQ,b6,aR,b7,aS int32
var b8,aT,b9,ca,cb,cc,G,H,cd,aU,aV,o,ce,O,aW,ae int32
var cf,aX,cg,j,af,P,ch,s,aY,ci,T,U,cj,ck,cl,cm int32
var cn,co,cp,cq,V,cr,cs,y,aZ,a0,a1,ct,ag,z,ah,cu int32
var Q,I,ai,A,B,W,X,f,a2,Y,a3,cv,a4,a5,aj,cw int32
var a6,R,Z,a7,a8,a9,ba,bb,cx,ak,bc,al,cy,aa,cz,cA int32
var bd,cB,am,ab,cC,be,bf,bg,ac,bh,cD,bi,k,t,C,bj int32
var S,l,bk,bl,bm,bn,cE,bo,bp,cF,cG,bq,br,cH,cI,cJ int32
var cK,bs,bt,cL,bu,cM,bv,cN,bw,cO,bx,cP,cQ,cR,cS,J int32
var K,cT,by,bz,p,cU,ad,bA,b int32
var bB,bC,bD int64
_=cg
D=0
bE=m.G0
bF=m.G4
if bE-bF<65536{goto p
}
bG=m.G0
n=bG-16
m.G0=n
if 1001<=uint32(l3){goto q
}
q=n+12
w= *_i32(a,uint32(l0)+4)
if uint32(w)<=uint32(l1){goto r
}
L= *_i32(a,uint32(l0))
g=L+l1
ao=int32(*_u8(a,uint32(g)))
ap=int32(uint32(ao)>>4)
if uint32(ao)<=191{E=ap
F=1
goto g
}
switch ap-12{case 0:goto s
case 1:goto t
case 2:goto u
default:}
aw=l1+8
if uint32(w)<=uint32(aw){goto v
}
bO=int32(*_u8(a,uint32(g+1)))
if bO!=0{goto w
}
bP=int32(*_u8(a,uint32(g+2)))
if bP!=0{goto x
}
bQ=int32(*_u8(a,uint32(g+3)))
if bQ!=0{goto y
}
bR=int32(*_u8(a,uint32(g+4)))
if bR!=0{goto z
}
bS=int32(*_u8(a,uint32(aw+L)))
bT=int32(*_u8(a,uint32(g+6)))
bU=int32(*_u8(a,uint32(g+5)))
bV=int32(*_u8(a,uint32(g+7)))
E=bS|(bT<<16|bU<<24|bV<<8)
F=9
g:bB=base.I64_extend_i32_u(F)+(base.I64_extend_i32_u(E)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(w))<uint64(bB){goto A
}
B:aC=E
aD=F
C: *_i32(a,uint32(q))=aC
h=aD
b:if h==0{goto D
}
u= *_i32(a,uint32(n)+12)
c=l1+h
if l2!=u+c{goto E
}
d= *_i32(a,uint32(l0))
bX=int32(*_u8(a,uint32(d+l1)))
v=bX&15
switch v{case 0,1,2:goto F
case 3:goto G
case 4:goto H
case 5,6:goto I
case 7:goto J
case 8,9:goto K
case 10:b=D
goto a
case 11:goto L
case 12:goto M
default:}
b=l1+1
a:m.G0=n+16
return b
p:base.Wasm_trap_unreachable()
for{}
q:b=l1+1
goto a
r:an=0
*_i32(a,uint32(q))=an
h=an
goto b
u:au=l1+4
if uint32(w)<=uint32(au){goto N
}
bK=int32(*_u8(a,uint32(au+L)))
bL=int32(*_u8(a,uint32(g+2)))
bM=int32(*_u8(a,uint32(g+1)))
bN=int32(*_u8(a,uint32(g+3)))
E=bK|(bL<<16|bM<<24|bN<<8)
F=5
goto g
t:as=l1+2
if uint32(w)<=uint32(as){goto O
}
bI=int32(*_u8(a,uint32(as+L)))
bJ=int32(*_u8(a,uint32(g+1)))
E=bI|bJ<<8
F=3
goto g
s:aq=l1+1
if!(uint32(w)<=uint32(aq)){bH=int32(*_u8(a,uint32(aq+L)))
E=bH
F=2
goto g
}
ar=0
*_i32(a,uint32(q))=ar
h=ar
goto b
O:at=0
*_i32(a,uint32(q))=at
h=at
goto b
N:av=0
*_i32(a,uint32(q))=av
h=av
goto b
v:ax=0
*_i32(a,uint32(q))=ax
h=ax
goto b
w:ay=0
*_i32(a,uint32(q))=ay
h=ay
goto b
x:az=0
*_i32(a,uint32(q))=az
h=az
goto b
y:aA=0
*_i32(a,uint32(q))=aA
h=aA
goto b
z:aB=0
*_i32(a,uint32(q))=aB
h=aB
goto b
A:bW= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(w-bW))<uint64(bB){aC=0
aD=0
goto C
}
goto B
D:b=l1+1
goto a
E:b=l1+1
goto a
L:if uint32(l2)<=uint32(c){b=D
goto a
}
k=c
P:t=n+12
C= *_i32(a,uint32(l0)+4)
if uint32(C)<=uint32(k){goto Q
}
S= *_i32(a,uint32(l0))
l=S+k
bk=int32(*_u8(a,uint32(l)))
bl=int32(uint32(bk)>>4)
if uint32(bk)<=191{J=bl
K=1
goto h
}
switch bl-12{case 0:goto R
case 1:goto S
case 2:goto T
default:}
bs=k+8
if uint32(C)<=uint32(bs){goto U
}
cL=int32(*_u8(a,uint32(l+1)))
if cL!=0{goto V
}
cM=int32(*_u8(a,uint32(l+2)))
if cM!=0{goto W
}
cN=int32(*_u8(a,uint32(l+3)))
if cN!=0{goto X
}
cO=int32(*_u8(a,uint32(l+4)))
if cO!=0{goto Y
}
cP=int32(*_u8(a,uint32(bs+S)))
cQ=int32(*_u8(a,uint32(l+6)))
cR=int32(*_u8(a,uint32(l+5)))
cS=int32(*_u8(a,uint32(l+7)))
J=cP|(cQ<<16|cR<<24|cS<<8)
K=9
h:bD=base.I64_extend_i32_u(K)+(base.I64_extend_i32_u(J)+base.I64_extend_i32_u(k))
if uint64(base.I64_extend_i32_u(C))<uint64(bD){goto Z
}
aa:by=J
bz=K
ab: *_i32(a,uint32(t))=by
p=bz
c:if p==0{goto ac
}
cU= *_i32(a,uint32(n)+12)
ad=cU+(p+k)
if uint32(l2)<uint32(ad){goto ad
}
bA=Fn23386(m,l0,k,ad,l3+1)
a=m.M
if bA!=0{b=bA
goto a
}
if uint32(ad)<uint32(l2){k=ad
goto P
}
b=0
goto a
J:if uint32(l2)<=uint32(c){b=D
goto a
}
ac=c
ae:bh=int32(*_u8(a,uint32(ac+d)))
if bh!=39{goto af
}
ag:bi=ac+1
if l2!=bi{ac=bi
goto ae
}
b=0
goto a
F:bf=1
if h+u!=bf{goto ah
}
bg=0
ai:b=bg
goto a
G:if u==0{goto aj
}
cB=int32(*_u8(a,uint32(c+d)))
if cB==45{goto ak
}
am=c
al:if uint32(l2)<=uint32(am){b=D
goto a
}
ab=am
am:cC=int32(*_u8(a,uint32(ab+d)))
if uint32((cC-58)&255)<246{goto an
}
be=ab+1
if uint32(be)<uint32(l2){ab=be
goto am
}
b=D
goto a
H:if uint32(u)<=2{goto ao
}
ba=int32(*_u8(a,uint32(c+d)))
if ba==45{goto ap
}
ak=c
bc=ba
aq:if bc&255!=48{goto ar
}
al=ak+2
cy=int32(*_u8(a,uint32(ak+d+1)))
if cy|32!=120{b=al
goto a
}
if uint32(l2)<=uint32(al){goto as
}
aa=al
at:cz=int32(*_u8(a,uint32(aa+d)))
cA=int32(*_u8(a,uint32(cz)+uint32(_consts[95])))
if cA&8==0{goto au
}
bd=aa+1
if uint32(bd)<uint32(l2){aa=bd
goto at
}
b=0
goto a
I:if uint32(u)<=1{goto av
}
a0=int32(*_u8(a,uint32(c+d)))
if a0==45{goto aw
}
ag=a0
z=c
ax:if ag&255==46{goto ay
}
Q=0
if v!=5{goto az
}
if ag&255!=48{goto aA
}
I=z+1
if uint32(l2)<uint32(z+3){b=I
goto a
}
ai=int32(*_u8(a,uint32(I+d)))
if ai==46{A=Q
B=I
goto f
}
if ai==101{A=Q
B=I
goto f
}
if ai!=69{b=I
goto a
}
A=Q
B=I
f:if uint32(B)<uint32(l2){goto aB
}
a8=A
aC:if a8&255!=0{goto aD
}
a9=l1+1
aE:b=a9
goto a
K:if uint32(l2)<=uint32(c){b=D
goto a
}
cg=base.B2i32(v!=8)
j=c
aF:af=j+d
P=int32(*_u8(a,uint32(af)))
if P==39{goto aG
}
ch=int32(*_u8(a,uint32(P)+uint32(_consts[96])))
if ch!=0{goto aH
}
if P==34{goto aI
}
if uint32(P)<=31{goto aJ
}
s=j+1
if P!=92{b=s
goto a
}
if uint32(l2)<=uint32(s){b=s
goto a
}
aY=int32(*_u8(a,uint32(s+d)))
ci=Fn37982(m,8469707,aY,9)
a=m.M
if ci!=0{y=s
goto e
}
if aY==117{goto aK
}
if v!=9{b=s
goto a
}
*_i32(a,uint32(n)+8)=0
cr=Fn23395(m,af,l2-j,n+8)
a=m.M
cs= *_i32(a,uint32(n)+8)
if cs==629145{b=s
goto a
}
y=cr+j-1
e:aZ=y+1
if uint32(aZ)<uint32(l2){j=aZ
goto aF
}
b=0
goto a
M:if uint32(l2)<=uint32(c){goto l
}
aE= -1
e=c
aL:r=n+12
x= *_i32(a,uint32(l0)+4)
if uint32(x)<=uint32(e){goto aM
}
N= *_i32(a,uint32(l0))
i=N+e
aG=int32(*_u8(a,uint32(i)))
aH=int32(uint32(aG)>>4)
if uint32(aG)<=191{G=aH
H=1
goto i
}
switch aH-12{case 0:goto aN
case 1:goto aO
case 2:goto aP
default:}
aO=e+8
if uint32(x)<=uint32(aO){goto aQ
}
b5=int32(*_u8(a,uint32(i+1)))
if b5!=0{goto aR
}
b6=int32(*_u8(a,uint32(i+2)))
if b6!=0{goto aS
}
b7=int32(*_u8(a,uint32(i+3)))
if b7!=0{goto aT
}
b8=int32(*_u8(a,uint32(i+4)))
if b8!=0{goto aU
}
b9=int32(*_u8(a,uint32(aO+N)))
ca=int32(*_u8(a,uint32(i+6)))
cb=int32(*_u8(a,uint32(i+5)))
cc=int32(*_u8(a,uint32(i+7)))
G=b9|(ca<<16|cb<<24|cc<<8)
H=9
i:bC=base.I64_extend_i32_u(H)+(base.I64_extend_i32_u(G)+base.I64_extend_i32_u(e))
if uint64(base.I64_extend_i32_u(x))<uint64(bC){goto aV
}
aW:aU=G
aV=H
aX: *_i32(a,uint32(r))=aU
o=aV
d:if o==0{goto aY
}
ce= *_i32(a,uint32(n)+12)
O=ce+(o+e)
if uint32(l2)<uint32(O){goto aZ
}
aW=1
ae=aE+aW
if ae&aW!=0{goto m
}
cf=int32(*_u8(a,uint32(e+d)))
if 4294967291<uint32(cf&15-11){goto m
}
b=e+1
goto a
l:b=0
goto a
a0:if ae&1!=0{goto l
}
b=O+1
goto a
aM:aF=0
*_i32(a,uint32(r))=aF
o=aF
goto d
aP:aM=e+4
if uint32(x)<=uint32(aM){goto a1
}
b1=int32(*_u8(a,uint32(aM+N)))
b2=int32(*_u8(a,uint32(i+2)))
b3=int32(*_u8(a,uint32(i+1)))
b4=int32(*_u8(a,uint32(i+3)))
G=b1|(b2<<16|b3<<24|b4<<8)
H=5
goto i
aO:aK=e+2
if uint32(x)<=uint32(aK){goto a2
}
bZ=int32(*_u8(a,uint32(aK+N)))
b0=int32(*_u8(a,uint32(i+1)))
G=bZ|b0<<8
H=3
goto i
aN:aI=e+1
if!(uint32(x)<=uint32(aI)){bY=int32(*_u8(a,uint32(aI+N)))
G=bY
H=2
goto i
}
aJ=0
*_i32(a,uint32(r))=aJ
o=aJ
goto d
a2:aL=0
*_i32(a,uint32(r))=aL
o=aL
goto d
a1:aN=0
*_i32(a,uint32(r))=aN
o=aN
goto d
aQ:aP=0
*_i32(a,uint32(r))=aP
o=aP
goto d
aR:aQ=0
*_i32(a,uint32(r))=aQ
o=aQ
goto d
aS:aR=0
*_i32(a,uint32(r))=aR
o=aR
goto d
aT:aS=0
*_i32(a,uint32(r))=aS
o=aS
goto d
aU:aT=0
*_i32(a,uint32(r))=aT
o=aT
goto d
aV:cd= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(x-cd))<uint64(bC){aU=0
aV=0
goto aX
}
goto aW
aY:b=e+1
goto a
aZ:b=e+1
goto a
m:aX=Fn23386(m,l0,e,O,l3+1)
a=m.M
if aX!=0{b=aX
goto a
}
if uint32(O)<uint32(l2){aE=ae
e=O
goto aL
}
goto a0
aG:y=j
goto e
aH:y=j
goto e
aI:if v==8{b=j+1
goto a
}
y=j
goto e
aJ:if v==8{b=j+1
goto a
}
y=j
goto e
aK:if uint32(l2)<=uint32(j+5){b=s
goto a
}
T=0
U=af+2
cj=int32(*_u8(a,uint32(U)))
ck=int32(*_u8(a,uint32(cj)+uint32(_consts[95])))
if ck&8==T{V=T
goto k
}
cl=int32(*_u8(a,uint32(U)+1))
cm=int32(*_u8(a,uint32(cl)+uint32(_consts[95])))
if cm&8==0{V=T
goto k
}
cn=int32(*_u8(a,uint32(U)+2))
co=int32(*_u8(a,uint32(cn)+uint32(_consts[95])))
if co&8==0{V=T
goto k
}
cp=int32(*_u8(a,uint32(U)+3))
cq=int32(*_u8(a,uint32(cp)+uint32(_consts[95])))
V=int32(uint32(cq)>>3)&1
k:if V!=0{y=s
goto e
}
b=s
goto a
av:b=l1+1
goto a
a3:b=l1+1
goto a
aw:if u==2{goto a3
}
a1=c+1
ct=int32(*_u8(a,uint32(d+a1)))
ag=ct
z=a1
goto ax
ay:ah=z+1
if v==5{b=ah
goto a
}
cu=int32(*_u8(a,uint32(ah+d)))
if uint32((cu-58)&255)<246{b=ah
goto a
}
A=1
B=z+2
goto f
az:A=Q
B=z
goto f
aA:A=Q
B=z
goto f
aB:W=l2-1
X=A
f=B
a4:a2=f+d
Y=int32(*_u8(a,uint32(a2)))
if 245<uint32((Y-58)&255){a6=X
goto n
}
if Y==101{goto o
}
if Y==69{goto o
}
if Y!=46{goto a5
}
if X&255!=0{goto a6
}
a3=1
if v!=5{a6=a3
goto n
}
if f==W{goto a7
}
cv=int32(*_u8(a,uint32(a2+1)))
if 245<uint32((cv-58)&255){R=a3
Z=f
goto j
}
a4=f
a8:b=a4+1
goto a
a9:a8=R
goto aC
j:a7=Z+1
if uint32(a7)<uint32(l2){X=R
f=a7
goto a4
}
goto a9
n:R=a6
Z=f
goto j
a5:b=f+1
goto a
o:if X&255==2{goto ba
}
if f==W{goto bb
}
a5=2
aj=f+1
cw=int32(*_u8(a,uint32(d+aj)))
switch cw-43{case 0,2:goto bc
default:R=a5
Z=f
goto j
}
a6:b=f+1
goto a
a7:a4=W
goto a8
ba:b=f+1
goto a
bb:b=l2
goto a
bc:if W!=aj{R=a5
Z=aj
goto j
}
b=f+2
goto a
aD:a9=0
goto aE
ao:b=l1+1
goto a
ap:if u!=3{bb=c+1
cx=int32(*_u8(a,uint32(d+bb)))
ak=bb
bc=cx
goto aq
}
b=l1+1
goto a
ar:b=l1+1
goto a
as:b=0
goto a
au:b=aa+1
goto a
aj:b=l1+1
goto a
bd:b=l1+1
goto a
ak:if u==1{goto bd
}
am=c+1
goto al
an:b=ab+1
goto a
ah:bg=l1+bf
goto ai
be:b=ac+1
goto a
af:cD=int32(*_u8(a,uint32(bh)+uint32(_consts[96])))
if cD==0{goto be
}
goto ag
Q:bj=0
*_i32(a,uint32(t))=bj
p=bj
goto c
T:bq=k+4
if uint32(C)<=uint32(bq){goto bf
}
cH=int32(*_u8(a,uint32(bq+S)))
cI=int32(*_u8(a,uint32(l+2)))
cJ=int32(*_u8(a,uint32(l+1)))
cK=int32(*_u8(a,uint32(l+3)))
J=cH|(cI<<16|cJ<<24|cK<<8)
K=5
goto h
S:bo=k+2
if uint32(C)<=uint32(bo){goto bg
}
cF=int32(*_u8(a,uint32(bo+S)))
cG=int32(*_u8(a,uint32(l+1)))
J=cF|cG<<8
K=3
goto h
R:bm=k+1
if!(uint32(C)<=uint32(bm)){cE=int32(*_u8(a,uint32(bm+S)))
J=cE
K=2
goto h
}
bn=0
*_i32(a,uint32(t))=bn
p=bn
goto c
bg:bp=0
*_i32(a,uint32(t))=bp
p=bp
goto c
bf:br=0
*_i32(a,uint32(t))=br
p=br
goto c
U:bt=0
*_i32(a,uint32(t))=bt
p=bt
goto c
V:bu=0
*_i32(a,uint32(t))=bu
p=bu
goto c
W:bv=0
*_i32(a,uint32(t))=bv
p=bv
goto c
X:bw=0
*_i32(a,uint32(t))=bw
p=bw
goto c
Y:bx=0
*_i32(a,uint32(t))=bx
p=bx
goto c
Z:cT= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(C-cT))<uint64(bD){by=0
bz=0
goto ab
}
goto aa
ac:b=k+1
goto a
ad:b=k+1
goto a
}
func Fn23643(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,d,av,b,h,Q,aw,ax,R,S,D,ay,az,aA,aB,aC int32
var o,T,aD,aE,t,E,aF,U,aG,aH,V,aI,u,W,X,aJ int32
var v,aK,F,aL,aM,aN,w,aO,p,aP,Y,aQ,aR,Z,aS,aT int32
var x,aa,y,i,aU,aV,ab,aW,ac,G,H,aX,aY,aZ,a0,z int32
var a1,I,a2,ad,a3,a4,a5,A,ae,af,B,a6,a7,ag,f,a8 int32
var J,a9,ba,bb,bc,bd,be,ah,bf,bg,bh,bi,c,bj,bk,g int32
var bl,bm,bn,K,bo,bp,bq,e,br,ai,bs,bt,bu,aj,L,N int32
var O,ak,bv,al,bw,bx,by,P,am,bz,bA,bB,bC,an,C,bD int32
var bE,bF,ao,ap,aq,bG,bH,bI,ar,bJ,q,as,r int32
var at,au,j,k,l,n int64
_,_,_,_,_=az,aY,a3,bf,bH
s=m.G0
d=s+ -64
m.G0=d
av= *_i32(a,uint32(l0)+40)
if av!=0{r=0
goto b
}
b= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l1)+20)
Q= *_i32(a,uint32(l1)+4)
if Q&33554432!=0{goto j
}
aE= *_i32(a,uint32(l0)+48)
t=aE+1
*_i32(a,uint32(l0)+48)=t
*_i32(a,uint32(l1)+48)=t
*_i32(a,uint32(l1)+4)=Q|33554432
E= *_i32(a,uint32(b)+108)
aF= *_i32(a,uint32(b)+112)
if aF<=E{goto k
}
V=E+1
*_i32(a,uint32(b)+108)=V
aI= *_i32(a,uint32(b)+104)
u=aI+E*20
W=0
*_i32(a,uint32(u)+16)=W
*_i32(a,uint32(u)+12)=W
*_i32(a,uint32(u)+8)=t
*_i64(a,uint32(u))=76
X=V
l: *_i32(a,uint32(l1)+44)=X
aJ=int32(*_u8(a,uint32(l1)+4))
if aJ&64!=0{p=0
goto e
}
v= *_i32(a,uint32(b)+108)
aK= *_i32(a,uint32(b)+112)
if aK<=v{goto m
}
*_i32(a,uint32(b)+108)=v+1
aN= *_i32(a,uint32(b)+104)
w=aN+v*20
at=0
*_i64(a,uint32(w)+1)=at
aO=15
*_u8(a,uint32(w))=uint8(aO)
*_i64(a,uint32(w)+9)=at
*_i32(a,uint32(w)+16)=0
p=v
e:aP= *_i32(a,uint32(h)+16)
*_i32(a,uint32(d)+20)=aP
if p!=0{goto n
}
Y=9609278
o: *_i32(a,uint32(d)+16)=Y
Fn23537(m,l0,1,9102576,s+-48)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=int32(*_u8(a,uint32(l1)))
Z=base.B2i32(aR!=139)
if Z==0{goto p
}
x=1
q:aa= *_i32(a,uint32(l0)+48)
y=aa+x
*_i32(a,uint32(l0)+48)=y
au=0
*_i64(a,uint32(d)+44)=au
*_i64(a,uint32(d)+52)=au
i=aa+1
*_i32(a,uint32(d)+40)=i
if Z==0{goto r
}
a1=1
*_u8(a,uint32(d)+36)=uint8(a1)
I= *_i32(a,uint32(b)+108)
a2= *_i32(a,uint32(b)+112)
if a2<=I{goto s
}
*_i32(a,uint32(b)+108)=I+1
a5= *_i32(a,uint32(b)+104)
A=a5+I*20
ae=0
*_i32(a,uint32(A)+16)=ae
*_i32(a,uint32(A)+12)=ae
*_i32(a,uint32(A)+8)=i
*_i64(a,uint32(A))=73
c:af= *_i32(a,uint32(h)+52)
if af!=0{goto t
}
bi= *_i32(a,uint32(l0))
c=Fn22872(m,bi,52)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if c==0{goto u
}
l=0
*_i64(a,uint32(c)+8)=l
*_i64(a,uint32(c)+32)=l
*_i64(a,uint32(c))=l
*_i64(a,uint32(c)+24)=l
*_i32(a,uint32(c)+48)=0
*_i64(a,uint32(c)+40)=l
*_i64(a,uint32(c)+16)=l
K=1
*_i32(a,uint32(c)+8)=K
bo=65535
*_u16(a,uint32(c)+34)=uint16(bo)
bp=156
*_u8(a,uint32(c))=uint8(bp)
*_i32(a,uint32(c)+4)=276826112
*_i32(a,uint32(c)+24)=K
bq= *_i32(a,uint32(l0))
e=Fn22872(m,bq,52)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if e==0{goto v
}
n=0
*_i64(a,uint32(e)+24)=n
*_i64(a,uint32(e)+32)=n
*_i64(a,uint32(e))=n
*_i64(a,uint32(e)+8)=n
ai=0
*_i32(a,uint32(e)+48)=ai
*_i64(a,uint32(e)+40)=n
*_i64(a,uint32(e)+16)=n
*_i32(a,uint32(e)+24)=1
bs=65535
*_u16(a,uint32(e)+34)=uint16(bs)
bt=149
*_u8(a,uint32(e))=uint8(bt)
*_i32(a,uint32(e)+12)=c
bu= *_i32(a,uint32(c)+4)
*_i32(a,uint32(e)+4)=bu&4194824
aj= *_i32(a,uint32(c)+24)
if aj<=ai{O=e
ak=K
goto w
}
L=e
N=aj+1
x: *_i32(a,uint32(L)+24)=N
O=L
ak=N
w:bv= *_i32(a,uint32(l0))
al= *_i32(a,uint32(bv)+132)
if ak<=al{P=O
goto f
}
*_i32(a,uint32(d))=al
Fn22913(m,l0,9538071,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
P=O
f: *_i32(a,uint32(h)+52)=P
g:am=0
*_i32(a,uint32(h)+8)=am
bz=Fn23430(m,l0,h,s+-28)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto y
}
an= *_i32(a,uint32(d)+40)
*_i32(a,uint32(l1)+28)=an
C= *_i32(a,uint32(b)+108)
if p!=0{goto z
}
A:ap= *_i32(a,uint32(l1)+44)
aq= *_i32(a,uint32(l1)+48)
bG= *_i32(a,uint32(b)+112)
if bG<=C{goto B
}
ar=1
*_i32(a,uint32(b)+108)=C+ar
bJ= *_i32(a,uint32(b)+104)
q=bJ+C*20
*_i32(a,uint32(q)+16)=0
*_i32(a,uint32(q)+12)=ar
*_i32(a,uint32(q)+8)=ap
*_i32(a,uint32(q)+4)=aq
*_i32(a,uint32(q))=69
h:as=0
*_i32(a,uint32(l0)+32)=as
*_u8(a,uint32(l0)+19)=uint8(as)
r=an
b:m.G0=d- -64
return r
j:aw= *_i32(a,uint32(h)+16)
*_i32(a,uint32(d)+32)=aw
Fn23537(m,l0,0,9102597,s+-32)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
R= *_i32(a,uint32(l1)+44)
S= *_i32(a,uint32(l1)+48)
D= *_i32(a,uint32(b)+108)
ay= *_i32(a,uint32(b)+112)
if ay<=D{goto C
}
*_i32(a,uint32(b)+108)=D+1
aC= *_i32(a,uint32(b)+104)
o=aC+D*20
T=0
*_i32(a,uint32(o)+16)=T
*_i32(a,uint32(o)+12)=T
*_i32(a,uint32(o)+8)=R
*_i32(a,uint32(o)+4)=S
*_i32(a,uint32(o))=10
aD= *_i32(a,uint32(l1)+28)
r=aD
goto b
a:return 0
C:az=Fn23055(m,b,10,S,R,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l1)+28)
r=aB
goto b
k:U=0
aG=Fn23055(m,b,76,U,t,U)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
X=aG+1
goto l
m:F=0
aL=Fn23055(m,b,15,F,F,F)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
p=aL
goto e
n:Y=9844351
goto o
p:aS= *_i32(a,uint32(h)+20)
aT= *_i32(a,uint32(aS))
x=aT
goto q
r:aU=8
*_u8(a,uint32(d)+36)=uint8(aU)
aV=int32(*_u8(a,uint32(h)+4))
if aV&1==0{goto d
}
ab= *_i32(a,uint32(h)+52)
if ab==0{goto d
}
aW= *_i32(a,uint32(ab)+16)
if aW==0{goto d
}
ac=x+y
*_i32(a,uint32(l0)+48)=ac
*_i32(a,uint32(d)+48)=y+1
G=ac
D: *_i32(a,uint32(d)+52)=x
H= *_i32(a,uint32(b)+108)
aX= *_i32(a,uint32(b)+112)
if aX<=H{goto E
}
*_i32(a,uint32(b)+108)=H+1
a0= *_i32(a,uint32(b)+104)
z=a0+H*20
*_i32(a,uint32(z)+16)=0
*_i32(a,uint32(z)+12)=G
*_i32(a,uint32(z)+8)=i
*_i64(a,uint32(z))=77
goto c
d: *_i32(a,uint32(d)+48)=i
G=y
goto D
E:aY=Fn23055(m,b,77,0,i,G)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto c
s:ad=0
a3=Fn23055(m,b,73,ad,i,ad)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto c
t:B= *_i32(a,uint32(af)+12)
a6=int32(*_u8(a,uint32(B)+5))
if a6&8!=0{goto F
}
G:ag= *_i32(a,uint32(l0))
f=Fn22872(m,ag,52)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if f!=0{goto H
}
ah=0
I:bf=Fn23516(m,l0,15642,B)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(h)+52)
*_i32(a,uint32(bh)+12)=ah
goto g
F:a7= *_i32(a,uint32(B)+8)
if uint32(a7)<2{goto g
}
goto G
H:j=0
*_i64(a,uint32(f)+32)=j
*_i64(a,uint32(f)+24)=j
*_i64(a,uint32(f))=j
J=0
*_i32(a,uint32(f)+48)=J
*_i64(a,uint32(f)+40)=j
*_i64(a,uint32(f)+16)=j
*_i64(a,uint32(f)+8)=j
a9=65535
*_u16(a,uint32(f)+34)=uint16(a9)
*_i32(a,uint32(f)+24)=1
*_i32(a,uint32(f)+4)=545261568
ba=17308
*_u16(a,uint32(f))=uint16(ba)
bb=Fn23499(m,ag,B,J,J)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn23421(m,l0,53,bb,f)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ah=bd
goto I
i:P=0
goto f
v:bx= *_i32(a,uint32(l0))
Fn22853(m,bx,c)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto i
u:bk= *_i32(a,uint32(l0))
g=Fn22872(m,bk,52)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if g==0{goto i
}
k=0
*_i64(a,uint32(g)+32)=k
*_i64(a,uint32(g))=k
*_i64(a,uint32(g)+24)=k
*_i32(a,uint32(g)+48)=0
*_i64(a,uint32(g)+40)=k
*_i64(a,uint32(g)+16)=k
*_i64(a,uint32(g)+8)=k
bm=65535
*_u16(a,uint32(g)+34)=uint16(bm)
bn=149
*_u8(a,uint32(g))=uint8(bn)
L=g
N=1
goto x
y:bB=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l1)+2)=uint8(bB)
bC=182
*_u8(a,uint32(l1))=uint8(bC)
r=am
goto b
z:bD= *_i32(a,uint32(b))
bE=int32(*_u8(a,uint32(bD)+87))
if bE!=0{goto J
}
bF= *_i32(a,uint32(b)+104)
ao=bF+p*20
K: *_i32(a,uint32(ao)+8)=C
goto A
J:ao=28167352
goto K
B:bH=Fn23055(m,b,69,aq,ap,1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto h
goto h
}
func Fn23857(m*base.Module,l0 int32)int32{a:=m.M
var aU,b,i,o,W,aV,X,F,Y,Z,aW,aa,aX,p,aY,ab int32
var aZ,a0,a1,a2,ac,j,a3,a4,ad,ae,a5,af,a6,a7,a8,G int32
var a9,ba,bb,bc,bd,be,k,ag,c,ah,bf,bg,ai,aj,H,bh int32
var bi,l,q,bj,ak,s,t,al,am,d,an,bk,u,v,bl,ao int32
var bm,bn,ap,bo,bp,aq,bq,br,I,ar,w,as,bs,at,bt,au int32
var bu,x,bv,y,av,aw,e,ax,bw,z,bx,ay,by,bz,az,bA int32
var bB,aA,bC,bD,J,aB,A,aC,bE,bF,aD,bG,aE,aF,bH,bI int32
var aG,K,bJ,L,B,N,aH,O,aI,aJ,P,aK,bK,bL,bM,bN int32
var aL,bO,Q,aM,aN,bP,R,n,r,bQ,bR,aO,S,aP,aQ,bS int32
var aR,bT,bU,bV,T,bW,bX,bY,aS,bZ,b0,b1,U,b2,f,V int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,C,g,cf,D int32
var aT,h int32
var E int64
_,_=a7,bU
aU=m.G0
b=aU-96
m.G0=b
i= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+256)
E=0
*_i64(a,uint32(b)+60)=E
*_i64(a,uint32(b)+52)=E
*_i64(a,uint32(b)+44)=E
*_i64(a,uint32(b)+36)=E
*_i32(a,uint32(b)+32)=l0
W= *_i32(a,uint32(i)+16)
aV= *_i32(a,uint32(o)+4)
X= *_i32(a,uint32(o)+24)
if X==0{goto k
}
F=W+12
Y= -1
l:Z=Y+1
aW= *_i32(a,uint32(F))
if aW!=X{F=F+16
Y=Z
goto l
}
aa=Z
m:aX= *_i32(a,uint32(W+aa<<4))
p=Fn23050(m,i,aV,aX)
a=m.M
*_i32(a,uint32(l0)+124)=p
aY=int32(*_u8(a,uint32(o)+8))
*_u8(a,uint32(l0)+25)=uint8(aY)
if p==0{goto h
}
ab=1
aZ=int32(*_u8(a,uint32(p)+43))
if aZ!=ab{goto n
}
o:a1=Fn23511(m,l0,p)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{h=ab
goto b
}
h:ac=0
j= *_i32(a,uint32(o)+12)
if j==ac{k=ac
goto d
}
*_i32(a,uint32(b)+92)=b+32
a3= *_i32(a,uint32(l0)+228)
a4= *_i32(a,uint32(j)+24)
ad=a3+a4
*_i32(a,uint32(l0)+228)=ad
ae=0
*_i32(a,uint32(b)+56)=ae
*_i32(a,uint32(b)+80)=ae
*_i32(a,uint32(b)+76)=15643
*_i32(a,uint32(b)+72)=15644
*_i32(a,uint32(b)+68)=l0
a5= *_i32(a,uint32(l0))
af= *_i32(a,uint32(a5)+132)
if af<ad{goto p
}
a7=Fn23462(m,b+68,j)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
G= *_i32(a,uint32(b)+68)
a9= *_i32(a,uint32(G)+228)
ba= *_i32(a,uint32(j)+24)
*_i32(a,uint32(G)+228)=a9-ba
bb= *_i32(a,uint32(j)+4)
bc= *_i32(a,uint32(b)+56)
*_i32(a,uint32(j)+4)=bb|bc&32784
bd= *_i32(a,uint32(b)+52)
if 0<bd{k=1
goto d
}
be= *_i32(a,uint32(G)+40)
k=base.B2i32(0<be)
d:if k!=0{h=k
goto b
}
ag= *_i32(a,uint32(o)+28)
if ag==0{h=k
goto b
}
c=ag
q:ah= *_i32(a,uint32(c)+8)
if ah==0{goto i
}
Fn23517(m,l0,ah,b+32)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l0)+40)
if bg==0{goto i
}
ai= *_i32(a,uint32(l0)+12)
if ai!=0{h=ai
goto b
}
i:aj= *_i32(a,uint32(c)+12)
if aj==0{goto r
}
H=Fn23623(m,i,aj,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if H==0{goto s
}
bi= *_i32(a,uint32(c)+20)
l=0
q=Fn23434(m,l0,bi,H,l,l,l,l,l,l)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if q==0{goto t
}
s= *_i32(a,uint32(c)+20)
if s==0{goto e
}
t= *_i32(a,uint32(s))
if t<=0{goto e
}
al=t&3
am=0
if 4<=uint32(t){goto u
}
ar=am
v:w=s+ar<<4+17
as=al
w:bs=int32(*_u16(a,uint32(w)))
at=1
bt=bs&65532|at
*_u16(a,uint32(w))=uint16(bt)
au=as-at
if au!=0{w=w+16
as=au
goto w
}
e:Fn23517(m,l0,q,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
x= *_i32(a,uint32(c)+20)
if x==0{goto x
}
y= *_i32(a,uint32(x))
if 0<y{goto y
}
bI= *_i32(a,uint32(l0)+40)
aG=base.B2i32(bI!=0)
z: *_i32(a,uint32(q)+20)=0
K=aG
j: *_i32(a,uint32(q)+24)=0
Fn23322(m,i,q,1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
L=K
B=H
A:N= *_i32(a,uint32(c)+12)
if N==0{goto f
}
aH= *_i32(a,uint32(N))
if aH<=0{goto f
}
if L!=0{goto f
}
O=52
aI=0
aJ=aH
P=N
B:aK=O+P
bK=int32(*_u8(a,uint32(aK-31)))
if bK&4!=0{goto C
}
Q=aJ
aM=P
D:aN=aI+1
if aN<Q{O=O+48
aI=aN
aJ=Q
P=aM
goto B
}
f: *_i32(a,uint32(b)+36)=B
bP=int32(*_u8(a,uint32(i)+87))
if bP!=0{goto E
}
R=L
F:if R!=0{g=R
goto c
}
n= *_i32(a,uint32(c)+16)
if n!=0{goto G
}
H:b1= *_i32(a,uint32(c)+20)
U=Fn23489(m,b+32,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
f= *_i32(a,uint32(c)+28)
if f==0{g=U
goto c
}
if U!=0{g=U
goto c
}
*_i32(a,uint32(f)+32)=B
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+56)=512
V=1
b3= *_i32(a,uint32(f))
b4=Fn23489(m,b+32,b3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=0{C=V
goto g
}
b6= *_i32(a,uint32(f)+8)
b7=Fn23489(m,b+32,b6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{C=V
goto g
}
b9= *_i32(a,uint32(f)+12)
ca=Fn23490(m,b+32,b9)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca!=0{C=V
goto g
}
cc= *_i32(a,uint32(f)+4)
cd=Fn23490(m,b+32,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
C=cd
g: *_i32(a,uint32(b)+56)=0
g=C
c: *_i32(a,uint32(b)+36)=0
Fn23321(m,i,B)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
D=g
I:if D!=0{h=D
goto b
}
aT= *_i32(a,uint32(c)+36)
if aT!=0{c=aT
goto q
}
h=D
b:m.G0=b+96
return h
k:aa= -32768
goto m
n:a0=int32(*_i16(a,uint32(p)+34))
if 0<a0{goto h
}
goto o
a:return 0
p: *_i32(a,uint32(b)+16)=af
Fn22913(m,l0,9538071,b+16)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
k=1
goto d
r:D=0
goto I
s:h=7
goto b
t:ak=0
*_i32(a,uint32(c)+20)=ak
L=7
B=ak
goto A
u:d=s+65
an=am
J:bk=int32(*_u16(a,uint32(d)))
u=65532
v=1
bl=bk&u|v
*_u16(a,uint32(d))=uint16(bl)
ao=d-48
bm=int32(*_u16(a,uint32(ao)))
bn=bm&u|v
*_u16(a,uint32(ao))=uint16(bn)
ap=d-32
bo=int32(*_u16(a,uint32(ap)))
bp=bo&u|v
*_u16(a,uint32(ap))=uint16(bp)
aq=d-16
bq=int32(*_u16(a,uint32(aq)))
br=bq&u|v
*_u16(a,uint32(aq))=uint16(br)
I=an+4
if t&2147483644!=I{d=d- -64
an=I
goto J
}
if al==0{goto e
}
ar=I
goto v
x:bv= *_i32(a,uint32(l0)+40)
K=base.B2i32(bv!=0)
goto j
y:av=y&3
aw=0
if 4<=uint32(y){goto K
}
aB=aw
L:A=x+aB<<4+17
aC=av
M:bE=int32(*_u16(a,uint32(A)))
bF=bE&65532
*_u16(a,uint32(A))=uint16(bF)
aD=aC-1
if aD!=0{A=A+16
aC=aD
goto M
}
N:bG= *_i32(a,uint32(l0)+40)
aE=0
aF=base.B2i32(bG!=aE)
bH= *_i32(a,uint32(c)+20)
if bH==aE{K=aF
goto j
}
aG=aF
goto z
K:e=x+65
ax=aw
O:bw=int32(*_u16(a,uint32(e)))
z=65532
bx=bw&z
*_u16(a,uint32(e))=uint16(bx)
ay=e-48
by=int32(*_u16(a,uint32(ay)))
bz=by&z
*_u16(a,uint32(ay))=uint16(bz)
az=e-32
bA=int32(*_u16(a,uint32(az)))
bB=bA&z
*_u16(a,uint32(az))=uint16(bB)
aA=e-16
bC=int32(*_u16(a,uint32(aA)))
bD=bC&z
*_u16(a,uint32(aA))=uint16(bD)
J=ax+4
if y&2147483644!=J{e=e- -64
ax=J
goto O
}
if av==0{goto N
}
aB=J
goto L
C:bL= *_i32(a,uint32(aK))
bM= *_i32(a,uint32(bL))
Fn23517(m,l0,bM,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aL= *_i32(a,uint32(c)+12)
bO= *_i32(a,uint32(aL))
Q=bO
aM=aL
goto D
E:R=7
goto F
G: *_i32(a,uint32(b)+92)=b+32
r= *_i32(a,uint32(b)+32)
bQ= *_i32(a,uint32(r)+228)
bR= *_i32(a,uint32(n)+24)
aO=bQ+bR
*_i32(a,uint32(r)+228)=aO
*_i32(a,uint32(b)+72)=15644
*_i32(a,uint32(b)+68)=r
S= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=S& -134254609
aP=0
*_i32(a,uint32(b)+80)=aP
if S&524288!=0{goto P
}
aQ=15643
Q: *_i32(a,uint32(b)+76)=aQ
bS= *_i32(a,uint32(r))
aR= *_i32(a,uint32(bS)+132)
if aR<aO{goto R
}
bU=Fn23462(m,b+68,n)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
T= *_i32(a,uint32(b)+68)
bW= *_i32(a,uint32(T)+228)
bX= *_i32(a,uint32(n)+24)
*_i32(a,uint32(T)+228)=bW-bX
bY= *_i32(a,uint32(n)+4)
aS= *_i32(a,uint32(b)+56)
*_i32(a,uint32(n)+4)=bY|aS&32784
*_i32(a,uint32(b)+56)=aS|S&134254608
bZ= *_i32(a,uint32(b)+52)
if 0<bZ{goto S
}
b0= *_i32(a,uint32(T)+40)
if 0<b0{g=1
goto c
}
goto H
P:aQ=aP
goto Q
R: *_i32(a,uint32(b))=aR
Fn22913(m,r,9538071,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
g=1
goto c
S:g=1
goto c
}
func Fn23979(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,bt,G,H,bu,bv,bw,N,as,bx,by,V,bz,bA,f,c int32
var b,x,e,k,n,at,W,o,I,au,bB,bC,bD,av,aw,y int32
var O,z,X,J,bE,bF,ax,ay,az,ac,Y,ad,ae,af,aA,aB int32
var bG,bH,bI,bJ,aC,aD,ag,bK,Z,bL,aE,aF,A,K,P,bM int32
var bN,aG,bO,aH,bP,bQ,bR,aI,aJ,aK,bS,aL,aM,aN,B,g int32
var h,p,i,q,C,aO,aP,ah,aQ,aR,aS,aT,ai,aU,aV,aj int32
var ak,al,l,aW,r,s,t,bT,am,bU,bV,an,aX,aY,aZ,a0 int32
var a1,bW,a2,a3,u,v,w,D,a4,bX,E,Q,F,R,j,S int32
var bY,bZ,ao,a5,b0,b1,b2,a6,b3,b4,a7,T,b5,a8,a9,ba int32
var bb,bc,bd,be,bf,U int32
var b6,ap,bg,aq,bh,bi,bj,bk,L,bl,bm int64
var bn,aa,bo,ab,ar,bp,bq,br,bs float64
d=0
bt=m.G0
G=bt-32
m.G0=G
H= *_i32(a,uint32(l0)+12)
bu= *_i32(a,uint32(H)+108)
if bu!=0{goto q
}
N= *_i32(a,uint32(H)+16)
b6=int64(*_i32(a,uint32(l1)))
as=7
bx=Fn22857(m)
a=m.M
by=m.ExcPending
if by!=0{goto c
}
if bx!=0{U=as
goto d
}
V=Fn22859(m,b6<<3|1)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
if V==0{U=as
goto d
}
*_i32(a,uint32(l1)+28)=1
*_i32(a,uint32(l1)+24)=V
bA= *_i32(a,uint32(l1))
if bA<=0{goto r
}
f=0
c=d
b=V
x=d
e=d
k=d
n=d
s:at= *_i32(a,uint32(l1)+4)
W=at+f*12
o= *_i32(a,uint32(W))
I=int32(*_u8(a,uint32(W)+4))
if I==64{A=f
K=o
P=x
goto e
}
au=base.B2i32(I!=2)
if base.B2i32(au==0)&base.B2i32(N<=o)!=0{A=f
K=o
P=x
goto e
}
bB=int32(*_u8(a,uint32(W)+5))
if bB==0{B=f
g=c
h=b
p=x
i=e
q=k
C=n
goto a
}
bC=base.B2i32(o<0)
if o<0{goto f
}
if N<=o{goto f
}
bD= *_i32(a,uint32(H)+96)
switch bD-65{case 0:goto t
case 1:goto u
default:}
f:if x!=0{goto v
}
if bC&base.B2i32(au==0)!=0{ag=f
goto l
}
av=f+1
aw= *_i32(a,uint32(l1))
if av<aw{goto w
}
az=aw
x:ac=0
if ac<az{aS=c
aT=ac
ai=b
aU=e
aV=k
goto m
}
E=0
Q=c
F=ac
R=b
j=e
S=1
g:bY=0
*_u8(a,uint32(Q+R))=uint8(bY)
bZ= *_i32(a,uint32(l1)+8)
if bZ!=1{T=d
goto h
}
ao= *_i32(a,uint32(l1)+12)
a5= *_i32(a,uint32(ao))
b0= *_i32(a,uint32(H)+16)
if base.B2i32(a5==b0+1)&base.B2i32(0<j)!=0{goto y
}
if a5!= -1{T=d
goto h
}
b1=int32(*_u8(a,uint32(ao)+4))
if b1!=0{goto z
}
a6=64
A: *_i32(a,uint32(l1)+32)=1
T=a6
h:if S==0{goto B
}
a8=E&F
if j!=0{goto C
}
if a8!=0{goto D
}
if(E|F)&1!=0{goto E
}
*_i64(a,uint32(l1)+40)=4703696862291427328
L=750000
i:bl=1
if L<=bl{goto F
}
bm=L
G: *_i64(a,uint32(l1)+48)=bm
H: *_i32(a,uint32(l1)+20)=T
U=0
d:m.G0=G+32
return U
q:bv=Fn22877(m,8951455,0)
a=m.M
bw=m.ExcPending
if bw==0{*_i32(a,uint32(l0)+8)=bv
U=1
goto d
}
c:return 0
y: *_i32(a,uint32(l1)+32)=1
b4=int32(*_u8(a,uint32(ao)+4))
if b4!=0{goto I
}
a7=32
J:T=a7
goto h
n:b3=0
*_u8(a,uint32(c+b))=uint8(b3)
U=19
goto d
r:E=d
Q=d
F=d
R=V
j=d
S=1
goto g
m:aj=0
ak=4
al=aj
l=aS
aW=aT
r=aj
s=aj
t=aV
K:bT= *_i32(a,uint32(l1)+4)
am=bT+ak
bU= *_i32(a,uint32(am-4))
if 0<=bU{u=l
v=r
w=s
D=t
goto b
}
bV=int32(*_u8(a,uint32(am+1)))
if bV==0{u=l
v=r
w=s
D=t
goto b
}
an=int32(*_u8(a,uint32(am)))
aX=an-1
aY=255
if uint32((an^aX)&aY)<=uint32(aX&aY){u=l
v=r
w=s
D=t
goto b
}
switch base.I32_ctz(an)-2{case 0,3:goto L
case 1,2:goto M
default:u=l
v=r
w=s
D=t
}
b:a4=aW+1
bX= *_i32(a,uint32(l1))
if a4<bX{ak=ak+12
al=al+8
l=u
aW=a4
r=v
s=w
t=D
goto K
}
E=base.B2i32(w!=0)
Q=u
F=v
R=ai
j=aU
S=1
goto g
N:ah=0
if p!=0{goto O
}
aR=0
if aP<=aR{E=aR
Q=g
F=ah
R=h
j=i
S=1
goto g
}
aS=g
aT=ah
ai=h
aU=i
aV=q
goto m
a:aO=B+1
aP= *_i32(a,uint32(l1))
if aO<aP{f=aO
c=g
b=h
x=p
e=i
k=q
n=C
goto s
}
goto N
e:bM=int32(*_u8(a,uint32(at+A*12)+5))
if bM==0{goto n
}
if K<0{goto n
}
if K==N+1{goto P
}
bO=77
*_u8(a,uint32(c+b))=uint8(bO)
*_i32(a,uint32(G)+16)=K
aH=c+1
bP=Fn22878(m,6,b+aH,9106399,G+16)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto c
}
bR=Fn37997(m,bP)
a=m.M
aI=bR+aH
aJ=e+1
aK=n
Q:bS= *_i32(a,uint32(l1)+16)
aL=bS+A<<3
aM=1
*_u8(a,uint32(aL)+4)=uint8(aM)
aN=k+aM
*_i32(a,uint32(aL))=aN
B=A
g=aI
h=b
p=P
i=aJ
q=aN
C=aK
goto a
l:bK=61
*_u8(a,uint32(c+b))=uint8(bK)
Z=1
bL= *_i32(a,uint32(l1)+16)
aE=bL+ag<<3
*_u8(a,uint32(aE)+4)=uint8(Z)
aF=k+Z
*_i32(a,uint32(aE))=aF
B=ag
g=c+Z
h=b
p=Z
i=e
q=aF
C=n
goto a
k:if ae==65{goto R
}
aA=71
S: *_u8(a,uint32(c+b))=uint8(aA)
*_i32(a,uint32(G))=ad
aB=c+1
bG=Fn22878(m,6,b+aB,9106399,G)
a=m.M
bH=m.ExcPending
if bH!=0{goto c
}
bI=Fn37997(m,bG)
a=m.M
bJ= *_i32(a,uint32(l1)+16)
aC=1
aD=k+aC
*_i32(a,uint32(bJ+Y<<3))=aD
B=Y
g=aB
h=bI+b
p=af
i=e+aC
q=aD
C=n
goto a
u:if I==66{Y=f
ad=o
ae=I
af=x
goto k
}
goto f
t:if 2<=uint32((I-65)&255){goto f
}
Y=f
ad=o
ae=I
af=x
goto k
v:B=f
g=c
h=b
p=1
i=e
q=k
C=n
goto a
w:y=av
O=W+17
T:z= *_i32(a,uint32(O-5))
X=0
J=int32(*_u8(a,uint32(O-1)))
if J!=2{goto U
}
if N<=z{A=y
K=z
P=X
goto e
}
V:bE=int32(*_u8(a,uint32(O)))
if bE==0{goto W
}
if z<0{goto j
}
if N<=z{goto j
}
bF= *_i32(a,uint32(H)+96)
switch bF-65{case 0:goto X
case 1:goto Y
default:}
j:if base.B2i32(J==2)&base.B2i32(z<0)!=0{ag=y
goto l
}
ax=y+1
ay= *_i32(a,uint32(l1))
if ax<ay{y=ax
O=O+12
goto T
}
az=ay
goto x
U:if J==64{A=y
K=z
P=X
goto e
}
goto V
W:B=y
g=c
h=b
p=X
i=e
q=k
C=n
goto a
o:Y=y
ad=z
ae=J
af=X
goto k
X:if 1<uint32((J-65)&255){goto j
}
goto o
Y:if J==66{goto o
}
goto j
R:aA=76
goto S
P:if n==0{bN=114
*_u8(a,uint32(c+b))=uint8(bN)
aG=1
aI=c+aG
aJ=e
aK=aG
goto Q
}
B=A
g=c
h=b
p=P
i=e
q=k
C=1
goto a
O:aQ=0
E=aQ
Q=g
F=ah
R=h
j=i
S=aQ
goto g
p: *_u8(a,uint32(l+ai))=uint8(a1)
bW= *_i32(a,uint32(l1)+16)
a2=1
a3=t+a2
*_i32(a,uint32(bW+al))=a3
u=l+a2
v=aZ
w=a0
D=a3
goto b
L:if r!=0{goto Z
}
aZ=1
a0=s
a1=62
goto p
M:if s==0{aZ=r
a0=1
a1=60
goto p
}
u=l
v=r
w=1
D=t
goto b
Z:u=l
v=1
w=s
D=t
goto b
z:b2= *_i32(a,uint32(H)+60)
if b2!=0{T=d
goto h
}
a6=192
goto A
I:a7=160
goto J
B: *_i64(a,uint32(l1)+48)=1
if j!=0{goto aa
}
bn=float64(25)
ab: *_f64(a,uint32(l1)+40)=bn
b5= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l1)+56)=b5|1
goto H
aa:bn=float64(25000)
goto ab
C:if a8!=0{goto ac
}
if(E|F)&1!=0{goto ad
}
*_i64(a,uint32(l1)+40)=4677104761256804352
ae:aa=float64(50000)
af:ap=base.I64_trunc_sat_f64_s(base.F64_div(aa,float64(40)))
if j<2{L=ap
goto i
}
a9=j-1
ba=3
bb=a9&ba
if uint32(ba)<=uint32(j-2){goto ag
}
bh=ap
bp=aa
ah:be=bb
bi=bh
bq=bp
ai:bj=base.I64_div_s(bi,int64(2))
br=base.F64_mul(bq,float64(2.5))
bf=be-1
if bf!=0{be=bf
bi=bj
bq=br
goto ai
}
bk=bj
bs=br
aj: *_f64(a,uint32(l1)+40)=bs
L=bk
goto i
ac: *_i64(a,uint32(l1)+40)=4677104761256804352
goto ae
ad: *_i64(a,uint32(l1)+40)=4675386774338404352
aa=float64(37500)
goto af
ag:bc=a9& -4
bg=ap
bo=aa
ak:aq=base.I64_div_s(bg,int64(16))
ab=float64(2.5)
ar=base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(bo,ab),ab),ab),ab)
bd=bc-4
if bd!=0{bc=bd
bg=aq
bo=ar
goto ak
}
if bb==0{bk=aq
bs=ar
goto aj
}
bh=aq
bp=ar
goto ah
D: *_i64(a,uint32(l1)+40)=4694689663036686336
L=187500
goto i
E: *_i64(a,uint32(l1)+40)=4702086249555427328
L=562500
goto i
F:bm=bl
goto G
}
func Fn25228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var k,ax,b,O,ay,az,P,q,r,y,aA,aB,Q,aC,R,aD int32
var aE,aF,S,T,s,aG,aH,U,aI,aJ,aK,aL,V,W,t,aM int32
var aN,X,aO,aP,aQ,aR,aS,u,aT,aU,Y,aV,aW,aX,aY,c int32
var aZ,n,a0,o,z,Z,A,B,aa,a1,a2,a3,ab,ac,ad,ae int32
var a4,C,af,a5,a6,a7,a8,ag,a9,ba,bb,v,D,bc,ah,bd int32
var be,bf,bg,ai,aj,bh,bi,bj,bk,bl,bm,p,bn,ak,bo,bp int32
var bq,br,bs,al,i,bt,am,bu,E,bv,an,bw,bx,j,by,l int32
var bz,ao,bA,bB,bC,bD,bE,bF,bG,F,ap,G,bH,aq,bI,bJ int32
var bK,ar,as,bL,bM,at,bN,au,bO,bP,H,I,J,av,w,K int32
var L,N,aw,e,d,f,g,h,bQ,bR,bS,bT,bU,bV,bW,bX int32
var bY int32
var x,bZ int64
k=0
ax=m.G0
b=ax-592
m.G0=b
if l1==k{goto m
}
ay= *_i32(a,uint32(l1)+4)
az= *_i32(a,uint32(l1))
P=ay
q=az
n:r=0
*_i32(a,uint32(b)+236)=r
*_i32(a,uint32(b)+232)=r
*_i32(a,uint32(l5))=r
y=b+216
*_i32(a,uint32(y)+12)=4096
*_i32(a,uint32(y)+8)=r
*_i64(a,uint32(y))=0
x=0
*_i64(a,uint32(b)+584)=x
*_i64(a,uint32(b)+576)=x
*_i64(a,uint32(b)+568)=x
*_i64(a,uint32(b)+560)=x
aA= *_i32(a,uint32(l4)+32)
if aA==0{goto o
}
p:aB= *_i32(a,uint32(l4)+12)
if aB==0{goto q
}
r:aF=int32(*_u8(a,uint32(l4)+37))
if aF&2!=0{goto s
}
t:V= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(b)+200)=P
*_i32(a,uint32(b)+192)=q
if V!=0{goto u
}
W=9844351
v: *_i32(a,uint32(b)+196)=W
t=Fn24729(m,8608502,b+192)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if t==0{goto d
}
aN=Fn37997(m,t)
a=m.M
X=m.T0[l8].(func(*base.Module,int32,int32,int32)int32)(m,b+560,t,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aP].(func(*base.Module,int32))(m,t)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if X!=0{w=X
goto c
}
m.T0[l7].(func(*base.Module,int32,int32))(m,b+560,b+400)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(l4)+36))
if aS&1!=0{goto w
}
x:c=Fn25225(m,l3)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if c==0{goto d
}
*_i32(a,uint32(b)+164)=l3
*_i32(a,uint32(b)+160)=l2
n=Fn24729(m,8608505,b+160)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if n!=0{goto y
}
z:I=c
J=0
g:av=0
e=I
d=27
f=av
g=J
h=av
b:bQ= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[bQ].(func(*base.Module,int32))(m,g)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[bS].(func(*base.Module,int32))(m,f)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[bU].(func(*base.Module,int32))(m,e)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[bW].(func(*base.Module,int32))(m,h)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if d!=0{goto A
}
h:m.G0=b+592
return d
m:O=9844351
P=O
q=O
goto n
o: *_i32(a,uint32(l4)+32)=1
goto p
e:aw=0
e=K
d=L
f=aw
g=N
h=aw
goto b
c:K=0
L=w
N=k
goto e
q:Q=Fn24955(m,l0,b+480,12)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if Q!=0{w=Q
goto c
}
R=Fn25389(m,b+480,12,b+236,b+232)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if R!=0{w=R
goto c
}
aE= *_i32(a,uint32(b)+236)
*_i32(a,uint32(l4)+12)=aE
goto r
a:return 0
s:S= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(b)+208)=q
if S!=0{goto B
}
T=9844351
C: *_i32(a,uint32(b)+212)=T
s=Fn24729(m,8608505,b+208)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if s==0{goto D
}
aH=Fn37997(m,s)
a=m.M
U=m.T0[l8].(func(*base.Module,int32,int32,int32)int32)(m,b+560,s,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aJ].(func(*base.Module,int32))(m,s)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if U!=0{e=0
d=U
f=k
g=k
h=k
goto b
}
m.T0[l7].(func(*base.Module,int32,int32))(m,b+560,b+240)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto t
B:T=S
goto C
D:w=27
goto c
u:W=V
goto v
d:I=0
J=k
goto g
w:bZ= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(b)+180)=bZ
*_i32(a,uint32(b)+176)=b+400
u=Fn24729(m,8608502,b+176)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if u==0{goto d
}
aU=Fn37997(m,u)
a=m.M
Y=m.T0[l8].(func(*base.Module,int32,int32,int32)int32)(m,b+560,u,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[aW].(func(*base.Module,int32))(m,u)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if Y!=0{e=0
d=Y
f=k
g=k
h=k
goto b
}
m.T0[l7].(func(*base.Module,int32,int32))(m,b+560,b+400)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto x
f:K=c
L=H
N=0
goto e
E:am= *_i32(a,uint32(l4)+16)
if am==0{goto F
}
an=Fn25225(m,am)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if an!=0{j=an
goto i
}
G:e=c
d=27
f=0
g=D
h=i
goto b
y:o= *_i32(a,uint32(l4)+24)
if o==0{goto j
}
z=8481839
if o==0{goto H
}
Z=int32(*_u8(a,uint32(o)))
if Z!=0{goto I
}
ae=z
J:a4=int32(*_u8(a,uint32(ae)))
C=base.B2i32(a4==0)
k:if C==0{goto j
}
af=m.T0[l8].(func(*base.Module,int32,int32,int32)int32)(m,b+560,9844351,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if af!=0{goto K
}
m.T0[l7].(func(*base.Module,int32,int32))(m,b+560,b+480)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+144)=n
*_i32(a,uint32(b)+148)=b+480
ag=Fn24729(m,8608505,b+144)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[ba].(func(*base.Module,int32))(m,n)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ag!=0{v=ag
goto l
}
H=27
goto f
l:D=0
bc=Fn37997(m,v)
a=m.M
ah=m.T0[l8].(func(*base.Module,int32,int32,int32)int32)(m,b+560,v,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[be].(func(*base.Module,int32))(m,v)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if ah!=0{K=c
L=ah
N=D
goto e
}
m.T0[l7].(func(*base.Module,int32,int32))(m,b+560,b+320)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ai= *_i32(a,uint32(l4)+8)
aj= *_i32(a,uint32(l4)+24)
if aj!=0{goto L
}
*_i32(a,uint32(b)+100)=ai
*_i32(a,uint32(b)+104)=b+320
*_i32(a,uint32(b)+96)=b+400
bl=Fn24729(m,8608502,b+96)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
p=bl
M:if p==0{I=c
J=D
goto g
}
bn=Fn37997(m,p)
a=m.M
ak=m.T0[l8].(func(*base.Module,int32,int32,int32)int32)(m,b+560,p,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[bp].(func(*base.Module,int32))(m,p)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ak!=0{H=ak
goto f
}
m.T0[l7].(func(*base.Module,int32,int32))(m,b+560,b+480)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=int32(*_u8(a,uint32(l4)+37))
if bs&2!=0{goto N
}
al=q
O:i=Fn25225(m,al)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if i!=0{goto E
}
goto z
j:v=n
goto l
H:C=base.B2i32(o|z==0)
goto k
I:A=o+1
B=z
aa=Z
P:a1=int32(*_u8(a,uint32(aa)+uint32(_consts[97])))
a2=int32(*_u8(a,uint32(B)))
a3=int32(*_u8(a,uint32(a2)+uint32(_consts[97])))
if a1!=a3{goto Q
}
ab=1
ac=B+ab
ad=int32(*_u8(a,uint32(A)))
if ad!=0{A=A+ab
B=ac
aa=ad
goto P
}
ae=ac
goto J
Q:C=0
goto k
K:a6= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[a6].(func(*base.Module,int32))(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
H=af
goto f
L:bh= *_i32(a,uint32(l4)+32)
bi= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(b+128))=aj
*_i32(a,uint32(b+132))=b+320
*_i32(a,uint32(b)+124)=bi
*_i32(a,uint32(b)+120)=bh
*_i32(a,uint32(b)+116)=ai
*_i32(a,uint32(b)+112)=b+400
bj=Fn24729(m,8608446,b+112)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
p=bj
goto M
N:al=b+240
goto O
i:by= *_i32(a,uint32(l4)+8)
l=Fn25225(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if l==0{goto R
}
ao= *_i32(a,uint32(l4)+24)
if ao!=0{goto S
}
*_i32(a,uint32(b)+44)=c
*_i32(a,uint32(b)+40)=l
*_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=i
*_i32(a,uint32(b+48))=b+480
bF=Fn25396(m,b+216,9584618,b+32)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
F=bF
T:if F!=0{e=c
d=F
f=j
g=l
h=i
goto b
}
ap= *_i32(a,uint32(l4)+20)
if ap!=0{goto U
}
V:ar= *_i32(a,uint32(l4)+28)
if ar!=0{goto W
}
X:bM=int32(*_u8(a,uint32(l4)+37))
if bM&2!=0{goto Y
}
Z:au=b+216
bO= *_i32(a,uint32(au))
*_i32(a,uint32(l5))=bO
bP= *_i32(a,uint32(au)+4)
*_i32(a,uint32(l6))=bP
e=c
d=0
f=j
g=l
h=i
goto b
aa:bx=0
*_u8(a,uint32(E))=uint8(bx)
j=E
goto i
F:bu= *(*int32)(unsafe.Add(a,_consts[6]))
E=m.T0[bu].(func(*base.Module,int32)int32)(m,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if E!=0{goto aa
}
goto G
R:e=c
d=27
f=j
g=0
h=i
goto b
S:bA= *_i32(a,uint32(l4)+12)
bB= *_i32(a,uint32(l4)+32)
*_i32(a,uint32(b+88))=ao
*_i32(a,uint32(b+84))=bB
*_i32(a,uint32(b+80))=bA
*_i32(a,uint32(b+92))=b+480
*_i32(a,uint32(b)+76)=c
*_i32(a,uint32(b)+72)=l
*_i32(a,uint32(b)+68)=j
*_i32(a,uint32(b)+64)=i
bC=Fn25396(m,b+216,9584525,b- -64)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l4)+32)
*_i32(a,uint32(l4)+32)=bE+1
F=bC
goto T
U:G=Fn25225(m,ap)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if G==0{goto ab
}
*_i32(a,uint32(b)+16)=G
aq=Fn25396(m,b+216,9584511,b+16)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *(*int32)(unsafe.Add(a,_consts[3]))
m.T0[bJ].(func(*base.Module,int32))(m,G)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if aq!=0{e=c
d=aq
f=j
g=l
h=i
goto b
}
goto V
ab:e=c
d=27
f=j
g=l
h=i
goto b
W: *_i32(a,uint32(b))=ar
as=Fn25396(m,b+216,8607637,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if as!=0{e=c
d=as
f=j
g=l
h=i
goto b
}
goto X
Y:at=Fn25395(m,b+216,8879535)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if at!=0{e=c
d=at
f=j
g=l
h=i
goto b
}
goto Z
A:Fn25153(m,b+216)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto h
goto h
}
func Fn27122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var aw,cG,b,w,x,e,ax,ay,y,cH,az,S,cI,aA,aB,cJ int32
var T,cK,aC,aD,aE,aF,aG,aH,U,cL,aI,aJ,z,aK,aL,aM int32
var V,cM,aN,aO,A,aP,cN,W,aQ,aR,cO,X,cP,aS,aT,aU int32
var cQ,Y,aV,aW,cR,Z,cS,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int32
var cT,a6,cU,a7,B,C,a8,a9,ba,cV,bb,cW,cX,bc,cY,cZ int32
var c0,aa,bd,be,c1,ab,c2,bf,bg,bh,c3,ac,bi,bj,c4,ad int32
var c5,bk,bl,bm,D,bn,bo,E,bp,F,bq,br,bs,G,H,r int32
var ae,bt,af,bu,bv,I,k,c6,c7,ag,h,i,c8,bw,bx,by int32
var J,c9,bz,d,f,bA,da,bB,g,K,bC,c,bD,bE,L,bF int32
var bG,bH,bI,bJ,bK,bL,N,bM,n,bN,ah,ai,bO,s,t,db int32
var aj,ak,bP,bQ,bR,dc,al,am,bS,bT,bU,bV,an,bW,bX,bY int32
var bZ,b0,o,b1,l,b2,b3,u,ao,v,dd,de,ap,b4,b5,b6 int32
var p,q,df,j,dg,O,P,Q,R,dh,b7,b8,b9,ca,cb,cc int32
var cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,di,cn,co,cp,cq,cr int32
var cs,ct,cu,cv,cw,cx,dj,cy int32
var aq,cz,ar,cA,as,cB,at,cC,au,cD,av,cE,cF int64
aw=0
cG=m.G0
b=cG-48
m.G0=b
w= *_i32(a,uint32(l3)+96)
x= *_i32(a,uint32(l3)+92)
e= *_i32(a,uint32(l3)+136)
ax= *_i32(a,uint32(e))
if ax== -1{y=aw
goto c
}
ay= *_i32(a,uint32(e)+4)
if ay== -1{y=aw
goto c
}
if ax!=16384{y=1
goto c
}
y=base.B2i32(ay!=16384)
c:if y!=0{goto l
}
cW= *_i32(a,uint32(l3)+104)
cX= *_i32(a,uint32(l3)+100)
bc=b+32
cY= *_i32(a,uint32(l3)+128)
cZ= *_i32(a,uint32(l3)+132)
c0= *_i32(a,uint32(l4)+4080)
aa=1-cY
bd=x<<4
be=c0<<(uint(aa)%32)-bd+ -64
c1=int32(*_u16(a,uint32(l2)+2))
ab=base.I32_extend16_s(c1<<(uint(aa)%32))
c2= *_i32(a,uint32(l4)+4084)
bf=int32(int64(bd)+int64(c2<<(uint(aa)%32)))+48
if ab<bf{goto m
}
bg=bf
n:if ab<be{goto o
}
bh=bg
p: *_u16(a,uint32(bc)+2)=uint16(bh)
c3= *_i32(a,uint32(l4)+4088)
ac=1-cZ
bi=w<<4
bj=c3<<(uint(ac)%32)-bi+ -64
c4=int32(*_u16(a,uint32(l2)))
ad=base.I32_extend16_s(c4<<(uint(ac)%32))
c5= *_i32(a,uint32(l4)+4092)
bk=int32(int64(bi)+int64(c5<<(uint(ac)%32)))+48
if ad<bk{goto q
}
bl=bk
r:if ad<bj{goto s
}
bm=bl
t: *_u16(a,uint32(bc))=uint16(bm)
*_i64(a,uint32(b)+8)=4398046512128
D=int32(*_i16(a,uint32(b)+34))
bn=6
bo=960
*_i32(a,uint32(b)+16)=D<<(uint(bn)%32)&bo
E=int32(*_i16(a,uint32(b)+32))
*_i32(a,uint32(b)+20)=E<<(uint(bn)%32)&bo
bp=15
F=4
bq=(E+cX<<(uint(F)%32))>>(uint(F)%32)
br=(D+cW<<(uint(F)%32))>>(uint(F)%32)
bs=D
G=bq
H=br
r=e
ae=bq+w
bt=E
af=br+x
bu=E&bp
bv=D&bp
u:I= *_i32(a,uint32(l3)+112)
k= *_i32(a,uint32(l3)+124)
c6= *_i32(a,uint32(l3)+160)
c7= *_i32(a,uint32(l3))
if c6|base.B2i32(c7==1)!=0{goto d
}
ag= *_i32(a,uint32(l8+l7<<2))
h= *_i32(a,uint32(l3)+120)
i= *_i32(a,uint32(l3)+116)
c8= *_i32(a,uint32(l3)+144)
bw=0
bx= *_i32(a,uint32(r))
if bx== -1{J=bw
goto e
}
by= *_i32(a,uint32(r)+4)
if by== -1{J=bw
goto e
}
if bx!=16384{J=1
goto e
}
J=base.B2i32(by!=16384)
e:if J!=0{goto b
}
if bs!=0{goto b
}
if bt!=0{goto b
}
if i&7!=0{goto b
}
if h&7==0{goto d
}
b:if bv==0{goto v
}
w:bz=3
d=H-bz
f=af+4
bA=bz
x:if bu==0{goto y
}
z:bB=3
g=G-bB
K=ae+4
bC=bB
A:if d<0{goto f
}
if i<=f{goto f
}
if g<0{goto f
}
if K<h{goto d
}
f:c=f-d
bD=g*k
bE=I+bD
if c8!=0{goto B
}
if h<=g{goto C
}
if 0<g{goto D
}
bX=I
E:bY=bX
F:if i<f{goto G
}
bZ=f
H:b0=f-bZ
if b0<c{goto I
}
o=c
J:b1=0-d&(d>>31)
if b1<c{goto K
}
l=c
L:b2=o+l
b3=c-b2
u=bY
ao=g
v=ag
M:if l==0{goto g
}
if l==0{goto g
}
dd=int32(*_u8(a,uint32(u)))
base.MemoryFill(m,v,dd,l)
g:if b2==c{goto h
}
if b3==0{goto h
}
base.MemoryCopy(m,l+v,u+d+l,b3)
h:if o==0{goto i
}
if o==0{goto i
}
de=int32(*_u8(a,uint32(u+i-1)))
base.MemoryFill(m,v+(f-(d+o)),de,o)
i:ap=ao+1
if ap<h{goto N
}
b4=0
O:b5=0
if b5<=ao{goto P
}
b6=b5
Q:if ap!=K{u=u+b6
ao=ap
v=c+v
goto M
}
R:p=c
q=ag+c*bC+bA
S:df= *_i32(a,uint32(l3)+4)
if uint32(df)<=1{goto T
}
Fn26788(m,q,p,l0,l1,l3,b+8)
a=m.M
U:m.G0=b+48
return
l:cH=int32(*_i16(a,uint32(l2)+2))
az=1
S= *_i32(a,uint32(l3)+128)
cI= *_i32(a,uint32(l3)+104)
aA=4
aB= *_i32(a,uint32(e)+4)
cJ=int32(*_i16(a,uint32(l2)))
T= *_i32(a,uint32(l3)+132)
cK= *_i32(a,uint32(l3)+100)
aq=base.I64_extend_i32_s(aB)*base.I64_extend_i32_s(int32(int64(cJ<<(uint(az-T)%32))+int64(cK<<(uint(aA)%32))))+base.I64_extend_i32_s(aB<<3-131072)
if aq<0{goto V
}
cz=int64(uint64(aq+128)>>8)
W:aC= *_i32(a,uint32(e))
ar=base.I64_extend_i32_s(aC)*base.I64_extend_i32_s(int32(int64(cH<<(uint(az-S)%32))+int64(cI<<(uint(aA)%32))))+base.I64_extend_i32_s(aC<<3-131072)
if ar<0{goto X
}
cA=int64(uint64(ar+128)>>8)
Y:aD= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+8)=aD
aE= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+12)=aE
aF=4096
aG=10
aH=aF-int32(base.Ui32(int32(288))>>(uint(T)%32))<<(uint(aG)%32)
U=base.I32_wrap_i64(cz)+32
cL= *_i32(a,uint32(l3)+120)
aI=cL<<(uint(aG)%32)+aF
if U<aI{goto Z
}
aJ=aI
aa:if U<aH{goto ab
}
z=aJ
ac: *_i32(a,uint32(b)+20)=z&1023
aK=4096
aL=10
aM=aK-int32(base.Ui32(int32(288))>>(uint(S)%32))<<(uint(aL)%32)
V=base.I32_wrap_i64(cA)+32
cM= *_i32(a,uint32(l3)+116)
aN=cM<<(uint(aL)%32)+aK
if V<aN{goto ad
}
aO=aN
ae:if V<aM{goto af
}
A=aO
ag: *_i32(a,uint32(b)+16)=A&1023
aP=b+44
cN= *_i32(a,uint32(l4)+4080)
W=1-S
aQ=x<<4
aR=cN<<(uint(W)%32)-aQ+ -64
cO=int32(*_u16(a,uint32(l2)+2))
X=base.I32_extend16_s(cO<<(uint(W)%32))
cP= *_i32(a,uint32(l4)+4084)
aS=int32(int64(aQ)+int64(cP<<(uint(W)%32)))+48
if X<aS{goto ah
}
aT=aS
ai:if X<aR{goto aj
}
aU=aT
ak: *_u16(a,uint32(aP)+2)=uint16(aU)
cQ= *_i32(a,uint32(l4)+4088)
Y=1-T
aV=w<<4
aW=cQ<<(uint(Y)%32)-aV+ -64
cR=int32(*_u16(a,uint32(l2)))
Z=base.I32_extend16_s(cR<<(uint(Y)%32))
cS= *_i32(a,uint32(l4)+4092)
aX=int32(int64(aV)+int64(cS<<(uint(Y)%32)))+48
if Z<aX{goto al
}
aY=aX
am:if Z<aW{goto an
}
aZ=aY
ao: *_u16(a,uint32(aP))=uint16(aZ)
a0=b+32
a1=b+44
a2=l5<<4
a3= *_i32(a,uint32(e))
as=base.I64_extend_i32_s(a3)*base.I64_extend_i32_s(a2)+base.I64_extend_i32_s(a3<<3-131072)
if as<0{goto ap
}
cB=int64(uint64(as+128)>>8)
aq:a4=l6<<4
a5= *_i32(a,uint32(e)+4)
at=base.I64_extend_i32_s(a5)*base.I64_extend_i32_s(a4)+base.I64_extend_i32_s(a5<<3-131072)
if at<0{goto ar
}
cC=int64(uint64(at+128)>>8)
as:cT=int32(*_i16(a,uint32(a1)))
a6= *_i32(a,uint32(e)+4)
au=base.I64_extend_i32_s(a6)*base.I64_extend_i32_s(a4+cT)+base.I64_extend_i32_s(a6<<3-131072)
if au<0{goto at
}
cD=int64(uint64(au+128)>>8)
au: *_i32(a,uint32(a0))=base.I32_wrap_i64(cD)-base.I32_wrap_i64(cC)
cU=int32(*_i16(a,uint32(a1)+2))
a7= *_i32(a,uint32(e))
av=base.I64_extend_i32_s(a7)*base.I64_extend_i32_s(a2+cU)+base.I64_extend_i32_s(a7<<3-131072)
if av<0{goto av
}
cE=int64(uint64(av+128)>>8)
aw: *_i32(a,uint32(a0)+4)=base.I32_wrap_i64(cE)-base.I32_wrap_i64(cB)
B=10
C=1
cF= *_i64(a,uint32(b)+32)
a8=32
a9=base.I32_wrap_i64(cF)+a8
ba=1023
cV= *_i32(a,uint32(l3)+136)
bb=base.I32_wrap_i64(int64(uint64(cF)>>32))+a8
bs=bb
G=z>>(uint(B)%32)
H=A>>(uint(B)%32)
r=cV
ae=(aE*(w-C)+z)>>(uint(B)%32)+C
bt=a9
af=(A+aD*(x-C))>>(uint(B)%32)+C
bu=a9&ba
bv=bb&ba
goto u
V:cz=0-int64(uint64(128-aq)>>8)
goto W
X:cA=0-int64(uint64(128-ar)>>8)
goto Y
Z:aJ=U
goto aa
ab:z=aH
goto ac
ad:aO=V
goto ae
af:A=aM
goto ag
ah:aT=X
goto ai
aj:aU=aR
goto ak
al:aY=Z
goto am
an:aZ=aW
goto ao
ap:cB=0-int64(uint64(128-as)>>8)
goto aq
ar:cC=0-int64(uint64(128-at)>>8)
goto as
at:cD=0-int64(uint64(128-au)>>8)
goto au
av:cE=0-int64(uint64(128-av)>>8)
goto aw
m:bg=ab
goto n
o:bh=be
goto p
q:bl=ad
goto r
s:bm=bj
goto t
d:p=k
q=I+k*G+H
goto S
v:c9= *_i32(a,uint32(r)+8)
if c9==16{d=H
f=af
bA=0
goto x
}
goto w
y:da= *_i32(a,uint32(r)+12)
if da==16{g=G
K=ae
bC=0
goto A
}
goto z
B:L=1
bF=(d+bE)<<(uint(L)%32)-d<<(uint(L)%32)
bG=bF-bD<<(uint(L)%32)
if h<=g{goto ax
}
if 0<g{goto ay
}
bI=bG
az:bJ=bI
aA:if i<f{goto aB
}
bK=f
aC:bL=f-bK
if bL<c{goto aD
}
N=c
aE:bM=0-d&(d>>31)
if bM<c{goto aF
}
n=c
aG:bN=N+n
ah=(c-bN)<<1
ai=g
bO=K-g
s=ag<<(uint(L)%32)
t=bJ
aH:if n==0{goto j
}
db=int32(*_u16(a,uint32(t)))
aj=s
ak=n
aI:if ak==0{goto j
}
*_u16(a,uint32(aj))=uint16(db)
aj=aj+2
ak=ak-1
goto aI
ax:bH=1
bJ=bG+(h-bH)*k<<(uint(bH)%32)
goto aA
ay:bI=bF
goto az
aB:bK=i
goto aC
aD:N=bL
goto aE
aF:n=bM
goto aG
j:if c==bN{goto k
}
if ah==0{goto k
}
bP=1
bQ=n<<(uint(bP)%32)
base.MemoryCopy(m,s+bQ,t+d<<(uint(bP)%32)+bQ,ah)
k:if N==0{goto aJ
}
bR=1
dc=int32(*_u16(a,uint32(t+i<<(uint(bR)%32)-2)))
al=s+n<<(uint(bR)%32)+ah
am=N
aK:if am!=0{*_u16(a,uint32(al))=uint16(dc)
al=al+2
am=am-1
goto aK
}
aJ:bS=ai+1
if bS<h{goto aL
}
bT=0
aM:bU=0
if bU<=ai{goto aN
}
bV=bU
aO:an=1
bW=bO-an
if bW!=0{ai=bS
bO=bW
s=s+c<<(uint(an)%32)
t=t+bV<<(uint(an)%32)
goto aH
}
goto R
aL:bT=k
goto aM
aN:bV=bT
goto aO
C:bY=I+(h-1)*k
goto F
D:bX=bE
goto E
G:bZ=i
goto H
I:o=b0
goto J
K:l=b1
goto L
N:b4=k
goto O
P:b6=b4
goto Q
T:j=b+8
dg= *_i32(a,uint32(l3))
switch dg{case 0:goto aP
case 1:goto aQ
default:}
a:goto U
aQ:cm=l3+8
di= *_i32(a,uint32(l3)+140)
cn= *_i32(a,uint32(l3)+112)
co= *_i32(a,uint32(l3)+116)
cp= *_i32(a,uint32(l3)+120)
cq= *_i32(a,uint32(l3)+124)
cr= *_i32(a,uint32(l3)+104)
cs= *_i32(a,uint32(l3)+100)
ct= *_i32(a,uint32(l3)+92)
cu= *_i32(a,uint32(l3)+96)
cv= *_i32(a,uint32(l3)+128)
cw= *_i32(a,uint32(l3)+132)
cx=l3+44
dj= *_i32(a,uint32(l3)+144)
if dj!=0{goto aR
}
Fn26224(m,cm,cn,co,cp,cq,l0,cr,cs,ct,cu,l1,cv,cw,cx)
a=m.M
aS:goto a
aP:O=l3+84
P=l3+44
Q= *_i32(a,uint32(l3)+96)
R= *_i32(a,uint32(l3)+92)
dh= *_i32(a,uint32(l3)+144)
if dh!=0{goto aT
}
cf= *_i32(a,uint32(j)+12)
cg= *_i32(a,uint32(j)+8)
ch= *_i32(a,uint32(j)+4)
ci= *_i32(a,uint32(j))
cj=1024
if base.B2i32(ci==cj)&base.B2i32(ch==cj)==0{goto aU
}
ck=6
cl=16
Fn26153(m,q,p,l0,l1,R,Q,O,cg>>(uint(ck)%32),cl,cf>>(uint(ck)%32),cl,0,P)
a=m.M
goto a
aT:b7= *_i32(a,uint32(j)+12)
b8= *_i32(a,uint32(j)+8)
b9= *_i32(a,uint32(j)+4)
ca= *_i32(a,uint32(l3)+140)
cb= *_i32(a,uint32(j))
cc=1024
if base.B2i32(cb==cc)&base.B2i32(b9==cc)!=0{cd=6
ce=16
Fn26154(m,q,p,l0,l1,R,Q,O,b8>>(uint(cd)%32),ce,b7>>(uint(cd)%32),ce,0,P,ca)
a=m.M
goto a
}
Fn26154(m,q,p,l0,l1,R,Q,O,b8,cb,b7,b9,1,P,ca)
a=m.M
goto a
aU:Fn26153(m,q,p,l0,l1,R,Q,O,cg,ci,cf,ch,1,P)
a=m.M
goto a
aR:cy=1
Fn26223(m,cm,cn<<(uint(cy)%32),co,cp,cq,l0<<(uint(cy)%32),cr,cs,ct,cu,l1,cv,cw,di,cx)
a=m.M
goto aS
}
func Fn29802(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var a0,O,a1,a2,v,P,Q,w,R,a3,S,a4,a5,e,T,a6 int32
var U,a7,V,d,a8,a9,x,y,z,ba,bb,bc,A,bd,o,W int32
var X,Y,Z,aa,B,C,be,D,p,ab,bf,E,bg,bh,bi int32
var ac,c,q,r,bj,F,ad,ae,af,ag,f,ah,bk,ai,aj,ak int64
var al,s,am,b,G,H,an,ao,ap,aq,ar,as,at,au,I,J int64
var av,aw,K,t,ax,ay,az,bl,aA,k,h,i,g,u,n,L int64
var bm,bn,aB,bo,aC,aD,aE,aF,aG,aH,aI,bp,aJ,aK,bq,aL int64
var aM,aN,aO,br,aP,aQ,aR,aS,aT,aU int64
var aV,j,aW,aX,aY,aZ,l,N float64
_,_=bg,bh
a0=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
O=a0&253
if O!=0{goto m
}
ac=120
n:a1= *_i32(a,uint32(l0)+uint32(_consts[99]))
a2= *_i32(a,uint32(a1)+72)
switch a2-8{case 0:v=25074960
goto d
default:S=65535
case 2:goto o
case 4:goto p
}
q:c=ac*base.I64_extend_i32_s(base.I32_extend16_s(S))
a4= *_i32(a,uint32(l0)+uint32(_consts[100]))
a5= *_i32(a,uint32(l0)+uint32(_consts[101]))
e=a4*a5
T= *_i32(a,uint32(l0)+uint32(_consts[102]))
if O==0{goto r
}
d= *_i32(a,uint32(l0)+uint32(_consts[103]))
if e<307201{f=c
goto b
}
if l4==0{f=c
goto b
}
a8= *_i32(a,uint32(l0)+uint32(_consts[104]))
if a8==0{f=c
goto b
}
a9= *_i32(a,uint32(l0)+uint32(_consts[105]))
if uint32(a9)<61{f=c
goto b
}
x= *_i32(a,uint32(l0)+uint32(_consts[106]))
y= *_i32(a,uint32(l0)+uint32(_consts[107]))
if y<<1<x{goto s
}
if y<x{goto t
}
z=base.B2i32(y>>1<x)
e:switch z-2{case 0:goto u
case 1:goto v
default:f=c
}
b:ah=0
bk= *_i64(a,uint32(l0)+uint32(_consts[108]))
if bk==ah{goto w
}
ai=f>>1
x:bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(bb)+uint32(_consts[109]))
if bc!=0{goto y
}
aj=0
z:ak=aj+f
A= *_i32(a,uint32(l0)+uint32(_consts[110]))
if 7<A{goto A
}
al=0
B:s=al+ak
if l5<3{b=s
goto f
}
if A<11{b=s
goto f
}
bd= *_i32(a,uint32(l0)+uint32(_consts[111]))
if bd!=0{goto C
}
am=s
D:b=am
f: *_i64(a,uint32(l1)+8)=b
G=b>>1
*_i64(a,uint32(l1))=G
H=b<<(uint(base.I64_extend_i32_u(T))%64)
*_i64(a,uint32(l1)+24)=H
if e<=921599{goto E
}
aA=1
k=H<<(uint(aA)%64)
*_i64(a,uint32(l1)+24)=k
if uint32(e)<=2073599{h=b
i=k
g=b<<(uint(aA)%64)
goto c
}
be= *_i32(a,uint32(l0)+uint32(_consts[112]))
if be==1{goto F
}
if 8<=A{h=b
i=k
g=b*6
goto c
}
h=b
i=k
g=b*3
c: *_i64(a,uint32(l1)+16)=g
u=h
n=g
L=i
G:D= *_i32(a,uint32(l0)+uint32(_consts[113]))
if 3<=D{goto H
}
if D==2{goto I
}
if D<=0{goto a
}
if 2<l5{goto J
}
aT=2
K:aY=float64(1)
if d<55{l=aY
goto g
}
if 145<uint32(d){l=float64(0)
goto g
}
if d==145{goto L
}
aZ=float64(1)
M:l=aZ
g:N=base.F64_sub(aY,l)
*_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(N,base.F64_convert_i64_s(L<<(uint(aT)%64))),base.F64_mul(l,base.F64_convert_i64_s(L)))))
aU=1
*_i64(a,uint32(l1)+16)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(N,base.F64_convert_i64_s(n<<(uint(aU)%64))),base.F64_mul(l,base.F64_convert_i64_s(n)))))
*_i64(a,uint32(l1)+8)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(N,base.F64_convert_i64_s(u<<(uint(aU)%64))),base.F64_mul(l,base.F64_convert_i64_s(u)))))
a:if 127<d{goto h
}
bi= *_i32(a,uint32(l0)+uint32(_consts[114]))
if bi==0{goto h
}
*_i64(a,uint32(l1)+24)=9223372036854775807
h:return
m:ac=1
goto n
d:P=l3+0
Q=0
if Q<P{goto N
}
w=Q
O:if 255<=w{goto P
}
R=w
Q:a3=int32(*_u16(a,uint32(v+R<<1)))
S=a3
goto q
p:v=25075984
goto d
o:v=25075472
goto d
N:w=P
goto O
P:R=255
goto Q
r:a6= *_i32(a,uint32(l0)+uint32(_consts[115]))
if a6==0{goto R
}
U=int32(*_u8(a,uint32(l0)+uint32(_consts[116])))
a7=base.B2i32(U==2)
if U==2{goto S
}
V= -8
T:q=c<<(uint(base.I64_extend_i32_u(V+T))%64)
*_i64(a,uint32(l1)+8)=q
*_i64(a,uint32(l1))=q
if 921599<e{goto U
}
r=q
V:bj=base.I64_div_s(r,int64(3))
*_i64(a,uint32(l1)+16)=bj
af=r
ag=r>>1
W: *_i64(a,uint32(l1)+24)=ag
*_i64(a,uint32(l1)+32)=af<<2
return
i:ae=F>>(uint(ad)%64)
*_i64(a,uint32(l1)+16)=ae
af=F
ag=ae
goto W
U:F=q
ad=base.I64_extend_i32_u(a7)
goto i
R: *_i64(a,uint32(l1)+8)=c
*_i64(a,uint32(l1))=c
if e<921600{r=c
goto V
}
F=c
ad=2
goto i
S:V= -7
goto T
u:ba= *_i32(a,uint32(l0)+uint32(_consts[113]))
if ba!=0{f=c
goto b
}
f=c>>2+c
goto b
v:f=c*5>>1
goto b
s:z=3
goto e
t:z=2
goto e
w:ai=ah
goto x
y:aj=ai
goto z
A:al=ak>>2
goto B
C:am=s<<4
goto D
E:if!(e<=101376){h=b
i=H
g=b>>2+b
goto c
}
o= *_i32(a,uint32(l0)+uint32(_consts[117]))
W=0
if W<o{goto X
}
X=W
Y:if l6<3{goto Z
}
Y=0
aa:if 2<o{goto ab
}
Z=Y
ac:aa=Z<<3
B= *_i32(a,uint32(aa)+uint32(_consts[118]))
if B<=d{goto ad
}
C= *_i32(a,uint32(aa)+uint32(_consts[119]))
if d<C{goto ae
}
I=base.I64_extend_i32_s(B-d)
J=base.I64_extend_i32_u(d-C)
av=5
aw=1
K=base.I64_extend_i32_u(B-C)
t=base.I64_div_s(b*I+J*(b*av>>(uint(aw)%64)),K)
ax=3
ay=t>>(uint(ax)%64)
*_i64(a,uint32(l1)+8)=ay
az=base.I64_div_s(t*(I<<(uint(ax)%64)+J<<(uint(av)%64)),K)
*_i64(a,uint32(l1)+24)=az
bl=base.I64_div_s(t>>(uint(aw)%64)*I+t*J,K)
h=ay
i=az
g=bl
goto c
X:X=o
goto Y
Z:Y=X
goto aa
ab:Z=o
goto ac
ad:an=5
ao=b*an
ap=ao>>4
*_i64(a,uint32(l1)+8)=ap
aq=ao>>1
ar=aq<<(uint(an)%64)
*_i64(a,uint32(l1)+24)=ar
h=ap
i=ar
g=aq<<2
goto c
ae: *_i64(a,uint32(l1)+16)=G
as=3
at=b<<(uint(as)%64)
*_i64(a,uint32(l1)+24)=at
au=b>>(uint(as)%64)
*_i64(a,uint32(l1)+8)=au
u=au
n=G
L=at
goto G
F:if uint32(e)<=3686399{h=b
i=k
g=b*5>>1
goto c
}
h=b
i=k
g=b*7>>1
goto c
H:if d<80{j=float64(1)
goto j
}
if 120<uint32(d){j=float64(0)
goto j
}
if d==120{goto af
}
aV=float64(1)
ag:j=aV
j:if e<307201{goto k
}
p=0
ah:if p==32{goto k
}
ab=l1+p
bm= *_i64(a,uint32(ab))
*_i64(a,uint32(ab))=bm<<1
p=p+8
goto ah
af:aV=float64(0)
goto ag
k:if e<=101376{goto ai
}
if l7!=0{goto l
}
if e<307201{goto l
}
if l5==4{goto aj
}
ak: *_i64(a,uint32(l1)+24)=9223372036854775807
aL= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=aL>>1+aL
if d<101{goto a
}
aW=base.F64_sub(float64(1),j)
aM= *_i64(a,uint32(l1)+8)
aN=1
*_i64(a,uint32(l1)+8)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aW,base.F64_convert_i64_s(aM<<(uint(aN)%64))),base.F64_mul(j,base.F64_convert_i64_s(aM)))))
aO= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aW,base.F64_convert_i64_s(aO<<(uint(aN)%64))),base.F64_mul(j,base.F64_convert_i64_s(aO)))))
goto a
ai: *_i64(a,uint32(l1)+24)=9223372036854775807
bn= *_i64(a,uint32(l1)+8)
if l7!=0{goto al
}
aB=2
am: *_i64(a,uint32(l1)+8)=bn<<(uint(aB)%64)
bo= *_i64(a,uint32(l1)+16)
if l5<3{goto an
}
aC=4
ao:if l7!=0{goto ap
}
aD=aC
aq:aE=bo<<(uint(aD)%64)
*_i64(a,uint32(l1)+16)=aE
bf= *_i32(a,uint32(l0)+uint32(_consts[120]))
if bf!=0{goto ar
}
E= *_i32(a,uint32(l0)+uint32(_consts[121]))
bg=base.B2i32(1<E)
if 1<E{goto as
}
aF=50000
at:if 1<E{goto au
}
aG=25000
av:aH=aF
aI=aG
aw:if l7!=0{goto a
}
if uint64(l2)<25001{goto a
}
bp= *_i64(a,uint32(l0)+uint32(_consts[122]))
if uint64(aI)<=uint64(bp){goto a
}
if l8!=0{goto a
}
if uint64(aH)<=uint64(l2){goto a
}
aJ=3
aK=aE*aJ>>2
*_i64(a,uint32(l1)+16)=aK
*_i64(a,uint32(l1)+24)=aK<<(uint(aJ)%64)
goto a
al:aB=1
goto am
an:aC=5
goto ao
ap:aD=3
goto aq
ar:aH=50000
aI=25000
goto aw
as:aF=70000
goto at
au:aG=40000
goto av
l:if l7!=0{goto a
}
if d<101{goto a
}
if l5==4{goto ax
}
ay: *_i64(a,uint32(l1)+24)=9223372036854775807
aX=base.F64_sub(float64(1),j)
aP= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l1)+8)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aX,base.F64_convert_i64_s(aP<<2)),base.F64_mul(j,base.F64_convert_i64_s(aP)))))
aQ= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aX,base.F64_convert_i64_s(aQ<<4)),base.F64_mul(j,base.F64_convert_i64_s(aQ)))))
goto a
aj:bq= *_i64(a,uint32(l0)+uint32(_consts[122]))
if uint64(bq)<50001{goto a
}
goto ak
ax:br= *_i64(a,uint32(l0)+uint32(_consts[122]))
if uint64(br)<50001{goto a
}
goto ay
I:bh=base.B2i32(l5<3)
if l5<3{goto az
}
aR=n
aA: *_i64(a,uint32(l1)+16)=aR
if l5<3{goto aB
}
aS=0
aC: *_i64(a,uint32(l1)+8)=u<<(uint(aS)%64)
goto a
az:aR=n*3
goto aA
aB:aS=2
goto aC
J:aT=1
goto K
L:aZ=float64(0)
goto M
}
func Fn31298(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,bh,bi,bj,h,bk,u,bl,bm,bn,q,bo,i,d,bp,J int32
var bq,br,ai,bs,b,bt,bu,bv,bw,K,bx,j,v,w,aj,x int32
var by,bz,ak,bA,al,y,z,am,an,ao,A,ap,aq,ar,as,L int32
var at,au,av,N,B,aw,ax,O,ay,P,az,aA,aB,aC,aD,aE int32
var r,bB,aF,C,Q,n,aG,g,bC,bD,R,aH,bE,e,aI,D int32
var aJ,S,bF,bG,aK,aL,E,aM,aN,T,aO,aP,s,U,V,aQ int32
var aR,W,aS,X,k,aT,aU,t,F,bH,bI,bJ,Y,bK,bL,bM int32
var o,aV,aW,aX,G,bN,bO,aY,bP,aZ,Z,l,p,a0,a1,aa int32
var bQ,a2,a3,a4,bR,a5,a6,bS,a7,a8,bT,a9,ba,ab,bb,ac int32
var bc,ad,ae,af,bd,bU,be,bf,ag,bg,bV,bW,bX,H,I,bY int32
var bZ,b0,b1,ah,b2,b3,b4,b5,b6,b7,b8,b9,ca,f int32
c=0
bh=m.G0
bi=m.G4
if bh-bi<65536{goto n
}
bj=m.G0
h=bj-16
m.G0=h
if l0==0{goto o
}
bk= *_i32(a,uint32(l0)+300)
if uint32(bk)<=uint32(l1){goto p
}
u= *_i32(a,uint32(l0)+584)
if u==0{goto q
}
bl= *_i32(a,uint32(u)+16)
bm=m.T0[bl].(func(*base.Module,int32)int32)(m,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l2))=bm
q= *_i32(a,uint32(l0)+492)
if q!=65536{goto r
}
b7= *_i32(a,uint32(l0)+300)
if b7!=258{f=c
goto b
}
b8= *_i32(a,uint32(u)+16)
b9=m.T0[b8].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(l2))=b9
f=c
b:m.G0=h+16
return f
n:base.Wasm_trap_unreachable()
for{}
o:f=35
goto b
p:f=16
goto b
q:f=7
goto b
a:return 0
r:if base.B2i32(q!=151552)&base.B2i32(q!=131072)!=0{f=c
goto b
}
bo=int32(*_u8(a,uint32(l0)+684))
if bo!=0{goto h
}
i=l0+684
d= *_i32(a,uint32(l0)+104)
bp= *_i32(a,uint32(l0)+556)
J=m.T0[bp].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1886352244,d,h+8)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if J!=0{I=J
goto e
}
br= *_i32(a,uint32(h)+8)
if uint32(br)<34{I=J
goto e
}
ai=Fn30804(m,d,32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(h)+12)=ai
if ai!=0{goto i
}
b=Fn30802(m,d,h+12)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(h)+12)
if bu!=0{goto i
}
if b==0{goto f
}
bv= *_i32(a,uint32(l0)+300)
if uint32(bv)<uint32(b){goto f
}
if q==151552{goto s
}
if q!=131072{goto f
}
bw= *_i32(a,uint32(h)+8)
K=bw-34
bx=m.G0
j=bx-16
m.G0=j
v=b<<1
if uint32(K)<uint32(v){Y=3
goto j
}
w= *_i32(a,uint32(d)+28)
aj=0
x=Fn30786(m,w,2,aj,b,aj,j+12)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(j)+12)
if bz!=0{F=c
goto c
}
ak=Fn30819(m,d,v)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(j)+12)=ak
if ak!=0{F=c
goto c
}
if b==0{r=c
goto k
}
al= *_i32(a,uint32(d)+32)
if b!=1{goto t
}
ay=al
P=c
az=c
u:aA=int32(*_u16(a,uint32(ay)))
aB=8
aC=aA<<(uint(aB)%32)|int32(uint32(aA)>>(uint(aB)%32))
*_u16(a,uint32(x+az<<1))=uint16(aC)
aD=aC&65535
if uint32(P)<uint32(aD){goto v
}
aE=P
w:r=aE
k:Fn30821(m,d)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
aF=r-257
if uint32(aF)<=uint32(r){goto x
}
C=0
y:if uint32(r)<258{t=c
goto d
}
Q=K-v
n=C&65535
aG=n<<2
g=Fn30775(m,w,Q+aG+1,j+12)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(j)+12)
if bD!=0{F=g
goto c
}
R=aG+g
aH=Fn30801(m,d,R,Q)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(j)+12)=aH
if aH!=0{F=g
goto c
}
e=Q+R
aI=0
if K!=v{goto z
}
aN=1
T=aI
A:aO=0
*_u8(a,uint32(e))=uint8(aO)
if aN==aO{t=g
goto d
}
aP=65535
s=T&aP
if uint32(C&aP)<=uint32(s){t=g
goto d
}
U=(n-T)&7
if U!=0{goto B
}
W=s
C:if 4294967288<uint32(s-n){t=g
goto d
}
aS=W
X=W<<2
D:k=g+X
*_i32(a,uint32(k))=e
*_i32(a,uint32(k+28))=e
*_i32(a,uint32(k+24))=e
*_i32(a,uint32(k+20))=e
*_i32(a,uint32(k+16))=e
*_i32(a,uint32(k+12))=e
aT=8
*_i32(a,uint32(k+aT))=e
*_i32(a,uint32(k+4))=e
aU=aS+aT
if uint32(aU)<uint32(n){aS=aU
X=X+32
goto D
}
t=g
d: *_i32(a,uint32(i)+12)=t
*_i32(a,uint32(i)+8)=x
*_u16(a,uint32(i)+4)=uint16(C)
*_u16(a,uint32(i)+2)=uint16(b)
Y=0
j:m.G0=j+16
I=Y
e:bY=1
*_u8(a,uint32(i))=uint8(bY)
if I!=0{f=c
goto b
}
h:b0=int32(*_u16(a,uint32(l0)+686))
if uint32(b0)<=uint32(l1){f=c
goto b
}
b1= *_i32(a,uint32(l0)+692)
ah=int32(*_u16(a,uint32(b1+l1<<1)))
if uint32(ah)<=257{goto E
}
b5= *_i32(a,uint32(l0)+696)
b6= *_i32(a,uint32(b5+ah<<2-1032))
*_i32(a,uint32(l2))=b6
f=c
goto b
f:bZ=1
*_u8(a,uint32(i))=uint8(bZ)
goto h
s:bL= *_i32(a,uint32(h)+8)
bM=m.G0
o=bM-16
m.G0=o
aV=3
if 386<uint32(b){H=aV
goto g
}
if uint32(bL-34)<uint32(b){H=aV
goto g
}
aW= *_i32(a,uint32(d)+28)
aX=0
G=Fn30786(m,aW,2,aX,b,aX,o+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(o)+12)
if bO!=0{goto l
}
aY=Fn30819(m,d,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(o)+12)=aY
if aY!=0{goto l
}
if b==0{goto m
}
aZ=b&3
Z= *_i32(a,uint32(d)+32)
if uint32(b)<4{goto F
}
l=3
p=G
G:a0=l+Z
a1=3
aa=a0-a1
bQ=int32(*_i8(a,uint32(aa)))
a2=l+bQ-a1
if uint32(a2)<=257{goto H
}
a3=0
I: *_u16(a,uint32(p))=uint16(a3)
a4=2
bR=int32(*_i8(a,uint32(aa+1)))
a5=l+bR-a4
if uint32(a5)<=257{goto J
}
a6=0
K: *_u16(a,uint32(p+a4))=uint16(a6)
bS=int32(*_i8(a,uint32(aa+2)))
a7=l+bS-1
if uint32(a7)<=257{goto L
}
a8=0
M: *_u16(a,uint32(p+4))=uint16(a8)
bT=int32(*_i8(a,uint32(a0)))
a9=l+bT
if uint32(a9)<=257{goto N
}
ba=0
O: *_u16(a,uint32(p+6))=uint16(ba)
ab=l+4
if 0-b&508+ab!=3{l=ab
p=p+8
goto G
}
if aZ==0{goto m
}
bb=ab-3
ac=bb
bc=bb+Z
P:ad=ac
ae=G+ac<<1
af=bc
bd=aZ
Q:bU=int32(*_i8(a,uint32(af)))
be=ad+bU
if uint32(be)<=257{goto R
}
bf=0
S: *_u16(a,uint32(ae))=uint16(bf)
ag=1
bg=bd-ag
if bg!=0{ad=ad+ag
ae=ae+2
af=af+ag
bd=bg
goto Q
}
m:Fn30821(m,d)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(i)+8)=G
*_u16(a,uint32(i)+2)=uint16(b)
H=0
g:m.G0=o+16
I=H
goto e
i:bK=1
*_u8(a,uint32(i))=uint8(bK)
f=c
goto b
c:Fn30730(m,w,F)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn30730(m,w,x)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(j)+12)
Y=bJ
goto j
t:y=al
z=x
am=c
an=c
T:ao=int32(*_u16(a,uint32(y)))
A=8
ap=ao<<(uint(A)%32)|int32(uint32(ao)>>(uint(A)%32))
*_u16(a,uint32(z))=uint16(ap)
aq=2
ar=int32(*_u16(a,uint32(y+aq)))
as=ar<<(uint(A)%32)|int32(uint32(ar)>>(uint(A)%32))
*_u16(a,uint32(z+aq))=uint16(as)
L=65535
at=as&L
au=ap&L
av=am&L
if uint32(av)<uint32(au){goto U
}
N=av
V:if uint32(N)<uint32(at){goto W
}
B=N
X:aw=4
ax=y+aw
O=an+2
if b&65534!=O{y=ax
z=z+aw
am=B
an=O
goto T
}
if b&1==0{r=B
goto k
}
ay=ax
P=B
az=O
goto u
U:N=au
goto V
W:B=at
goto X
v:aE=aD
goto w
x:C=aF
goto y
z:D=R
aJ=aI
S=g
Y:bF=int32(*_u8(a,uint32(D)))
bG=0
*_u8(a,uint32(D))=uint8(bG)
aK=1
aL=D+aK
*_i32(a,uint32(S))=aL
E=aJ+aK
aM=aL+bF
if uint32(e)<=uint32(aM){goto Z
}
if uint32(E)<uint32(n){D=aM
aJ=E
S=S+4
goto Y
}
Z:aN=base.B2i32(uint32(E)<uint32(n))
T=E
goto A
B:V=g+s<<2
aQ=U
aa: *_i32(a,uint32(V))=e
aR=aQ-1
if aR!=0{V=V+4
aQ=aR
goto aa
}
W=s+U
goto C
l:Fn30730(m,aW,G)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(o)+12)
H=bX
goto g
F:ac=0
bc=Z
goto P
H:a3=a2
goto I
J:a6=a5
goto K
L:a8=a7
goto M
N:ba=a9
goto O
R:bf=be
goto S
E:b2= *_i32(a,uint32(u)+16)
b3=m.T0[b2].(func(*base.Module,int32)int32)(m,ah)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(l2))=b3
f=c
goto b
}
func Fn31426(m*base.Module,l0 int32)int32{a:=m.M
var bc,c,F,bd,am,be,G,b,an,r,ao,s,ap,aq,ar,d int32
var as,at,H,au,I,av,aw,bf,ax,bg,bh,bi,bj,bk,x,bl int32
var j,k,bm,ay,bn,q,bo,bp,az,bq,br,aA,l,y,z,t int32
var u,J,bs,aB,aC,K,aD,aE,aF,bt,bu,bv,bw,i,n,bx int32
var v,aG,by,L,bz,aH,aI,N,aJ,aK,aL,bA,bB,bC,bD,A int32
var o,O,aM,bE,P,bF,bG,aN,aO,Q,aP,aQ,R,bH,bI,bJ int32
var aR,bK,aS,bL,B,bM,bN,aT,bO,bP,bQ,S,bR,p,C,D int32
var aU,aV,aW,T,aX,e,g,U,V,W,X,Y,Z,E,bS,w int32
var aY,bT,aZ,a0,aa,a1,a2,bU,ab,ac,a3,bV,a4,a5,ad,a6 int32
var f,h,bW,ae,af,ag,ah,ai,aj,a7,bX,bY,a8,bZ,a9,ba int32
var bb,ak,b0,al int32
bc=m.G0
c=bc-224
m.G0=c
F= *_i32(a,uint32(l0)+24)
*_i64(a,uint32(F)+8)=0
*_i64(a,uint32(F))=2147483647
bd= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+36)=bd
am=l0+48
be= *_i32(a,uint32(l0)+4)
G=be
b=F
an=1
r=c
t:ao= *_i32(a,uint32(l0)+12)
s=ao-G
if 0<s{goto u
}
ax=b
v: *_i32(a,uint32(l0)+28)=ax
*_i32(a,uint32(l0)+16)=0
bg= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+32)=bg+(s<<2+12)&-16
if an&1!=0{goto w
}
bj=Fn30794(m,am,25765420,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
x=bj
x:if x!=98{goto y
}
a9=s>>1
if a9==0{goto z
}
ba= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(r))=ba
bb=r+4
ak=a9+ba
A: *_i32(a,uint32(l0)+4)=ak
b0= *_i32(a,uint32(l0)+24)
G=ak
b=b0
an=0
r=bb
goto t
B:m.G0=c+224
return al
u:ap=s&7
aq= *_i32(a,uint32(l0)+36)
ar=0
if uint32(G-ao)<=4294967288{goto C
}
au=ar
D:I=aq+au<<2
av=ap
E: *_i32(a,uint32(I))=b
aw=av-1
if aw!=0{I=I+4
av=aw
goto E
}
F:bf= *_i32(a,uint32(l0)+24)
ax=bf
goto v
C:d=aq
as=ar
G: *_i32(a,uint32(d))=b
*_i32(a,uint32(d+28))=b
*_i32(a,uint32(d+24))=b
*_i32(a,uint32(d+20))=b
*_i32(a,uint32(d+16))=b
*_i32(a,uint32(d+12))=b
at=8
*_i32(a,uint32(d+at))=b
*_i32(a,uint32(d+4))=b
H=as+at
if s&2147483640!=H{d=d+32
as=H
goto G
}
if ap==0{goto F
}
au=H
goto D
d:goto B
w:bh=Fn30794(m,am,25765420,l0)
a=m.M
bi=m.ExcPending
if bi==0{x=bh
goto x
}
c:return 0
y:if x!=0{al=x
goto d
}
bl= *_i32(a,uint32(l0)+64)
j=bl&2
if j!=0{goto H
}
k= -2147483648
I:bm= *_i32(a,uint32(l0)+76)
if bm!=0{goto J
}
aS= *_i32(a,uint32(l0)+4)
bL= *_i32(a,uint32(l0)+12)
if bL<=aS{goto e
}
B=aS
K:bM= *_i32(a,uint32(l0)+36)
bN= *_i32(a,uint32(l0)+4)
aT= *_i32(a,uint32(bM+(B-bN)<<2))
bO= *_i32(a,uint32(l0)+24)
if aT==bO{goto a
}
bP= *_i32(a,uint32(l0)+68)
bQ= *_i32(a,uint32(l0)+72)
S=bP-B*bQ
bR= *_i32(a,uint32(l0))
p=aT
C=0
D=bR
L:if C==0{goto b
}
aU= *_i32(a,uint32(p))
if aU<=D{goto b
}
aV=C>>9
if aV&k!=0{goto M
}
aW=0
N:T=aV^aW
if j!=0{goto O
}
aX=255
P:if 255<T{goto Q
}
e=T
R:g=D+S
U=aU-D
switch U{case 0:goto b
case 1:goto S
case 2:Z=g
goto h
case 3:Y=g
goto i
case 4:X=g
goto j
case 5:W=g
goto k
case 6:V=g
goto l
case 7:goto T
default:}
if U==0{goto b
}
base.MemoryFill(m,g,e,U)
b:E= *_i32(a,uint32(p))
bS= *_i32(a,uint32(p)+4)
w=bS<<9+C
aY= *_i32(a,uint32(p)+8)
if w==aY{ab=E
goto m
}
bT= *_i32(a,uint32(l0))
if E<bT{ab=E
goto m
}
aZ=(w-aY)>>9
if aZ&k!=0{goto U
}
a0=0
V:aa=aZ^a0
if j!=0{goto W
}
a1= -1
X:if 255<aa{goto Y
}
a2=aa
Z: *_u8(a,uint32(E+S))=uint8(a2)
bU= *_i32(a,uint32(p))
ab=bU
m:ac=ab+1
a3= *_i32(a,uint32(p)+12)
bV= *_i32(a,uint32(l0)+24)
if a3!=bV{p=a3
C=w
D=ac
goto L
}
if w==0{goto a
}
a4=w>>9
if a4&k!=0{goto aa
}
a5=0
ab:ad=a4^a5
if j!=0{goto ac
}
a6=255
ad:if 255<ad{goto ae
}
f=ad
af:h=ac+S
bW= *_i32(a,uint32(l0)+8)
ae=bW-ac
switch ae{case 0:goto a
case 1:goto ag
case 2:aj=h
goto n
case 3:ai=h
goto o
case 4:ah=h
goto p
case 5:ag=h
goto q
case 6:af=h
goto r
case 7:goto ah
default:}
if ae==0{goto a
}
base.MemoryFill(m,h,f,ae)
a:a7=B+1
bX= *_i32(a,uint32(l0)+12)
if a7<bX{B=a7
goto K
}
e:if c==r{goto ai
}
bY= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+12)=bY
a8=r-4
bZ= *_i32(a,uint32(a8))
bb=a8
ak=bZ
goto A
H:k=256
goto I
J:ay= *_i32(a,uint32(l0)+4)
bn= *_i32(a,uint32(l0)+12)
if bn<=ay{goto e
}
q=ay
aj:bo= *_i32(a,uint32(l0)+36)
bp= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(bo+(q-bp)<<2))
bq= *_i32(a,uint32(l0)+24)
if az==bq{goto s
}
br= *_i32(a,uint32(l0))
aA=0
l=az
y=aA
z=br
t=aA
ak:u= *_i32(a,uint32(l))
if y==0{i=u
n=t
goto f
}
if u<=z{i=u
n=t
goto f
}
J=c+128+t*6
bs=u-z
*_u16(a,uint32(J)+2)=uint16(bs)
*_u16(a,uint32(J))=uint16(z)
aB=y>>9
if aB&k!=0{goto al
}
aC=0
am:K=aB^aC
if j!=0{goto an
}
aD= -1
ao:if 255<K{goto ap
}
aE=K
aq: *_u8(a,uint32(J)+4)=uint8(aE)
aF=t+1
if aF!=16{i=u
n=aF
goto f
}
bt= *_i32(a,uint32(l0)+80)
bu= *_i32(a,uint32(l0)+76)
m.T0[bu].(func(*base.Module,int32,int32,int32,int32))(m,q,16,c+128,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto c
}
bw= *_i32(a,uint32(l))
i=bw
n=0
f:bx= *_i32(a,uint32(l)+4)
v=bx<<9+y
aG= *_i32(a,uint32(l)+8)
if v==aG{A=i
o=n
goto g
}
by= *_i32(a,uint32(l0))
if i<by{A=i
o=n
goto g
}
L=c+128+n*6
bz=1
*_u16(a,uint32(L)+2)=uint16(bz)
*_u16(a,uint32(L))=uint16(i)
aH=(v-aG)>>9
if aH&k!=0{goto ar
}
aI=0
as:N=aH^aI
if j!=0{goto at
}
aJ= -1
au:if 255<N{goto av
}
aK=N
aw: *_u8(a,uint32(L)+4)=uint8(aK)
aL=n+1
if aL!=16{A=i
o=aL
goto g
}
bA= *_i32(a,uint32(l0)+80)
bB= *_i32(a,uint32(l0)+76)
m.T0[bB].(func(*base.Module,int32,int32,int32,int32))(m,q,16,c+128,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto c
}
bD= *_i32(a,uint32(l))
A=bD
o=0
g:O=A+1
aM= *_i32(a,uint32(l)+12)
bE= *_i32(a,uint32(l0)+24)
if aM!=bE{l=aM
y=v
z=O
t=o
goto ak
}
if v!=0{goto ax
}
R=o
ay:if R==0{goto s
}
bH= *_i32(a,uint32(l0)+80)
bI= *_i32(a,uint32(l0)+76)
m.T0[bI].(func(*base.Module,int32,int32,int32,int32))(m,q,R,c+128,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto c
}
s:aR=q+1
bK= *_i32(a,uint32(l0)+12)
if aR<bK{q=aR
goto aj
}
goto e
al:aC= -1
goto am
an:aD=K
goto ao
ap:aE=aD
goto aq
ar:aI= -1
goto as
at:aJ=N
goto au
av:aK=aJ
goto aw
ax:P=c+128+o*6
*_u16(a,uint32(P))=uint16(O)
bF= *_i32(a,uint32(l0)+8)
bG=bF-O
*_u16(a,uint32(P)+2)=uint16(bG)
aN=v>>9
if aN&k!=0{goto az
}
aO=0
aA:Q=aN^aO
if j!=0{goto aB
}
aP= -1
aC:if 255<Q{goto aD
}
aQ=Q
aE: *_u8(a,uint32(P)+4)=uint8(aQ)
R=o+1
goto ay
az:aO= -1
goto aA
aB:aP=Q
goto aC
aD:aQ=aP
goto aE
M:aW= -1
goto N
O:aX=T
goto P
Q:e=aX
goto R
h: *_u8(a,uint32(Z))=uint8(e)
*_u8(a,uint32(Z+1))=uint8(e)
goto b
i: *_u8(a,uint32(Y))=uint8(e)
Z=Y+1
goto h
j: *_u8(a,uint32(X))=uint8(e)
Y=X+1
goto i
k: *_u8(a,uint32(W))=uint8(e)
X=W+1
goto j
l: *_u8(a,uint32(V))=uint8(e)
W=V+1
goto k
T: *_u8(a,uint32(g))=uint8(e)
V=g+1
goto l
S: *_u8(a,uint32(g))=uint8(e)
goto b
U:a0= -1
goto V
W:a1=aa
goto X
Y:a2=a1
goto Z
aa:a5= -1
goto ab
ac:a6=ad
goto ad
ae:f=a6
goto af
n: *_u8(a,uint32(aj))=uint8(f)
*_u8(a,uint32(aj+1))=uint8(f)
goto a
o: *_u8(a,uint32(ai))=uint8(f)
aj=ai+1
goto n
p: *_u8(a,uint32(ah))=uint8(f)
ai=ah+1
goto o
q: *_u8(a,uint32(ag))=uint8(f)
ah=ag+1
goto p
r: *_u8(a,uint32(af))=uint8(f)
ag=af+1
goto q
ah: *_u8(a,uint32(h))=uint8(f)
af=h+1
goto r
ag: *_u8(a,uint32(h))=uint8(f)
goto a
ai:al=0
goto d
z:al=98
goto d
}
func Fn31565(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,aN,B,b,ad,c,C,ae,t,aO,d,af,aP,aQ,aR,ag int32
var D,E,F,ah,aS,ai,e,aj,f,G,u,aT,p,ak,aU,aV int32
var aW,al,H,I,J,am,aX,an,g,ao,h,K,v,aY,q,ap int32
var aZ,a0,a1,aq,L,N,O,ar,a2,as,i,at,j,P,w,a3 int32
var r,au,a4,a5,a6,av,Q,R,S,aw,a7,ax,a8,a9,ba,k int32
var ay,l,T,x,bb,az,bc,bd,be,aA,U,V,W,aB,bf,aC int32
var n,aD,o,X,y,bg,aE,bh,bi,bj,aF,Y,Z,aa,aG,bk int32
var aH,bl,bm,aI,z,ab,aJ,aK,ac,A,aL,aM int32
var bn,bo int64
s=0
aN=m.G0
B=aN-16
base.MemoryFill(m,l2,s,int32(648))
b=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(l2)+184)=uint8(b)
if b==s{goto a
}
ad=b&3
if 4<=uint32(b){goto h
}
D=s
i:E=D<<2+l2+188
F=D<<1+l1+12
ah=ad
j:aS=int32(*_u16(a,uint32(F)))
*_i32(a,uint32(E))=aS<<16
ai=ah-1
if ai!=0{E=E+4
F=F+2
ah=ai
goto j
}
a:e=int32(*_u8(a,uint32(l1)+9))
*_u8(a,uint32(l2)+185)=uint8(e)
if e==0{goto b
}
aj=e&3
if 4<=uint32(e){goto k
}
H=0
l:I=H<<2+l2+244
J=H<<1+l1+40
am=aj
m:aX=int32(*_u16(a,uint32(J)))
*_i32(a,uint32(I))=aX<<16
an=am-1
if an!=0{I=I+4
J=J+2
am=an
goto m
}
b:g=int32(*_u8(a,uint32(l1)+10))
*_u8(a,uint32(l2)+186)=uint8(g)
if g==0{goto c
}
ao=g&3
if 4<=uint32(g){goto n
}
L=0
o:N=L<<2+l2+284
O=L<<1+l1+60
ar=ao
p:a2=int32(*_u16(a,uint32(O)))
*_i32(a,uint32(N))=a2<<16
as=ar-1
if as!=0{N=N+4
O=O+2
ar=as
goto p
}
c:i=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l2)+187)=uint8(i)
if i==0{goto d
}
at=i&3
if 4<=uint32(i){goto q
}
Q=0
r:R=Q<<2+l2+340
S=Q<<1+l1+88
aw=at
s:a7=int32(*_u16(a,uint32(S)))
*_i32(a,uint32(R))=a7<<16
ax=aw-1
if ax!=0{R=R+4
S=S+2
aw=ax
goto s
}
d:a8= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(l2)+380)=a8
bn= *_i64(a,uint32(l1)+112)
*_i64(a,uint32(l2)+384)=bn
a9=int32(*_u16(a,uint32(l1)+120))
*_i32(a,uint32(l2)+392)=a9
ba=int32(*_u16(a,uint32(l1)+122))
*_i32(a,uint32(l2)+396)=ba
k=int32(*_u8(a,uint32(l1)+124))
*_u8(a,uint32(l2)+400)=uint8(k)
if k==0{goto e
}
ay=k&3
if 4<=uint32(k){goto t
}
U=0
u:V=U<<2+l2+404
W=U<<1+l1+128
aB=ay
v:bf=int32(*_i16(a,uint32(W)))
*_i32(a,uint32(V))=bf
aC=aB-1
if aC!=0{V=V+4
W=W+2
aB=aC
goto v
}
e:n=int32(*_u8(a,uint32(l1)+125))
*_u8(a,uint32(l2)+401)=uint8(n)
if n==0{goto f
}
aD=n&3
if 4<=uint32(n){goto w
}
Y=0
x:Z=Y<<2+l2+456
aa=Y<<1+l1+154
aG=aD
y:bk=int32(*_i16(a,uint32(aa)))
*_i32(a,uint32(Z))=bk
aH=aG-1
if aH!=0{Z=Z+4
aa=aa+2
aG=aH
goto y
}
f:bl=int32(*_u8(a,uint32(l1)+126))
*_u8(a,uint32(l2)+508)=uint8(bl)
bm= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+516)=bm
bo= *_i64(a,uint32(l1)+180)
*_i64(a,uint32(l2)+520)=base.I64_rotl(bo,int64(32))
*_i32(a,uint32(l2)+548)=l2
aI= *_i32(a,uint32(l0)+128)
z= *_i32(a,uint32(aI)+60)
if z== -1{goto g
}
*_i32(a,uint32(l2)+644)=z
if z==0{goto g
}
ab=z
z:aJ=ab<<13^ab
aK=int32(uint32(aJ)>>17)^aJ
ac=aK<<5^aK
if ac<0{ab=ac
goto z
}
*_i32(a,uint32(aI)+60)=ac
return
h:c=l2+200
C=s
A:ae=12
t=l1+C
aO=int32(*_u16(a,uint32(t+ae)))
d=16
*_i32(a,uint32(c-ae))=aO<<(uint(d)%32)
af=8
aP=int32(*_u16(a,uint32(t+14)))
*_i32(a,uint32(c-af))=aP<<(uint(d)%32)
aQ=int32(*_u16(a,uint32(t+d)))
*_i32(a,uint32(c-4))=aQ<<(uint(d)%32)
aR=int32(*_u16(a,uint32(t+18)))
*_i32(a,uint32(c))=aR<<(uint(d)%32)
ag=C+af
if b<<1&504!=ag{c=c+d
C=ag
goto A
}
if ad==0{goto a
}
D=b&252
goto i
k:f=l2+256
G=0
B:u=l1+G
aT=int32(*_u16(a,uint32(u+40)))
p=16
*_i32(a,uint32(f-12))=aT<<(uint(p)%32)
ak=8
aU=int32(*_u16(a,uint32(u+42)))
*_i32(a,uint32(f-ak))=aU<<(uint(p)%32)
aV=int32(*_u16(a,uint32(u+44)))
*_i32(a,uint32(f-4))=aV<<(uint(p)%32)
aW=int32(*_u16(a,uint32(u+46)))
*_i32(a,uint32(f))=aW<<(uint(p)%32)
al=G+ak
if e<<1&504!=al{f=f+p
G=al
goto B
}
if aj==0{goto b
}
H=e&252
goto l
n:h=l2+296
K=0
C:v=l1+K
aY=int32(*_u16(a,uint32(v+60)))
q=16
*_i32(a,uint32(h-12))=aY<<(uint(q)%32)
ap=8
aZ=int32(*_u16(a,uint32(v+62)))
*_i32(a,uint32(h-ap))=aZ<<(uint(q)%32)
a0=int32(*_u16(a,uint32(v- -64)))
*_i32(a,uint32(h-4))=a0<<(uint(q)%32)
a1=int32(*_u16(a,uint32(v+66)))
*_i32(a,uint32(h))=a1<<(uint(q)%32)
aq=K+ap
if g<<1&504!=aq{h=h+q
K=aq
goto C
}
if ao==0{goto c
}
L=g&252
goto o
q:j=l2+352
P=0
D:w=l1+P
a3=int32(*_u16(a,uint32(w+88)))
r=16
*_i32(a,uint32(j-12))=a3<<(uint(r)%32)
au=8
a4=int32(*_u16(a,uint32(w+90)))
*_i32(a,uint32(j-au))=a4<<(uint(r)%32)
a5=int32(*_u16(a,uint32(w+92)))
*_i32(a,uint32(j-4))=a5<<(uint(r)%32)
a6=int32(*_u16(a,uint32(w+94)))
*_i32(a,uint32(j))=a6<<(uint(r)%32)
av=P+au
if i<<1&504!=av{j=j+r
P=av
goto D
}
if at==0{goto d
}
Q=i&252
goto r
t:l=l2+416
T=0
E:x=l1+T
bb=int32(*_i16(a,uint32(x+128)))
*_i32(a,uint32(l-12))=bb
az=8
bc=int32(*_i16(a,uint32(x+130)))
*_i32(a,uint32(l-az))=bc
bd=int32(*_i16(a,uint32(x+132)))
*_i32(a,uint32(l-4))=bd
be=int32(*_i16(a,uint32(x+134)))
*_i32(a,uint32(l))=be
aA=T+az
if k<<1&504!=aA{l=l+16
T=aA
goto E
}
if ay==0{goto e
}
U=k&252
goto u
w:o=l2+468
X=0
F:y=l1+X
bg=int32(*_i16(a,uint32(y+154)))
*_i32(a,uint32(o-12))=bg
aE=8
bh=int32(*_i16(a,uint32(y+156)))
*_i32(a,uint32(o-aE))=bh
bi=int32(*_i16(a,uint32(y+158)))
*_i32(a,uint32(o-4))=bi
bj=int32(*_i16(a,uint32(y+160)))
*_i32(a,uint32(o))=bj
aF=X+aE
if n<<1&504!=aF{o=o+16
X=aF
goto F
}
if aD==0{goto f
}
Y=n&252
goto x
g:A=B+4^(B+8^(B+12))
aL=int32(uint32(A)>>10)^int32(uint32(A)>>20)
if A==aL{goto G
}
aM=aL^A
H: *_i32(a,uint32(l2)+644)=aM
return
G:aM=29572
goto H
}
func Fn33055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ae,af,ag,b,I,f,c,ah,n,ai,aj,o,ak,al,p,J int32
var am,an,ao,ap,q,aq,ar,as,r,s,at,t,K,u,g,L int32
var N,au,av,aw,ax,v,ay,az,aA,aB,w,aC,aD,aE,aF,aG int32
var x,aH,aI,aJ,aK,aL,d,aM,aN,y,aO,aP,aQ,aR,z,h int32
var aS,aT,aU,aV,O,aW,aX,aY,P,Q,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,R,S,a8,a9,e,ba,bb,A,bc,bd,be,B,i int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var j,bv,T,C,D,U,k,V,W,X,bw,bx,by,Y,bz,bA int32
var bB,bC,Z,bD,bE,bF,E,bG,bH,bI,bJ,bK,aa,F,ab,bL int32
var bM,bN,l,G,bO,bP int32
var ac,H,ad int64
_,_,_,_,_,_,_=ar,az,aI,aW,bD,bH,bM
ae=m.G0
af=m.G4
if ae-af<65536{goto g
}
ag=m.G0
b=ag-400
m.G0=b
I=192
if l3&I!=I{l=l3
goto c
}
f= *_i32(a,uint32(l0))
c=l3
h:switch c&15-1{case 0:goto i
case 1:goto j
case 2,6,12:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 7:goto o
case 8:goto p
case 9:goto q
case 10:goto r
case 11:goto s
default:}
b:m.G0=b+400
return
g:base.Wasm_trap_unreachable()
for{}
c:G= *_i32(a,uint32(l0)+12)
if G==0{goto b
}
bO= *_i32(a,uint32(G))
bP= *_i32(a,uint32(bO)+8)
m.T0[bP].(func(*base.Module,int32,int64))(m,G,base.I64_extend_i32_u(l<<8&65280)|(base.I64_extend_i32_u(l<<16&-16777216)|base.I64_extend_i32_u(l&-65536)<<32))
a=m.M
goto b
t:bM=Fn33034(m,b+8)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
u:Fn33056(m,l0,l1,l2,q)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto b
d:F= *_i32(a,uint32(aa))
ab=192
if F&ab==ab{c=F
goto h
}
l=F
goto c
q:bK= *_i32(a,uint32(f)+4)
aa=bK+int32(uint32(c)>>11)&2097148
goto d
s:bu= *_i32(a,uint32(l0)+12)
if bu!=0{goto v
}
w:bF=int32(*_u16(a,uint32(l0)+328))
if 31<uint32(bF){goto b
}
E= *_i32(a,uint32(l0)+8)
bG= *_i32(a,uint32(l0)+388)
if bG==0{goto x
}
Fn33056(m,l0,l1,l2,E)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto b
r:bt= *_i32(a,uint32(f)+4)
aa=bt
goto d
p:a9=m.G0
e=a9-112
m.G0=e
ba= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(ba)+12)
A=bb+int32(uint32(c)>>12)&1048574
if c&256==0{goto y
}
z: *_i32(a,uint32(e)+8)=A+4
B=l0+640
i=Fn34966(m,e+12,e+8,B)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+4)=bg
bh=Fn34968(m,i,B)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{goto e
}
A: *_i32(a,uint32(l0)+388)=0
Fn34967(m,i)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
m.G0=e+112
goto b
o:aL=m.G0
d=aL-112
m.G0=d
aM= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(aM)+12)
y=aN+int32(uint32(c)>>12)&1048574
aO=int32(*_u16(a,uint32(y)))
aP=int32(*_u16(a,uint32(y)+2))
Fn33055(m,l0,l1,l2,aO<<16|aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=int32(*_u8(a,uint32(l0)+16))
if aR!=0{goto B
}
C:m.G0=d+112
goto b
n:w= *_i32(a,uint32(l0)+12)
if w!=0{goto D
}
E:aG=int32(*_u16(a,uint32(l0)+328))
if 31<uint32(aG){goto b
}
x= *_i32(a,uint32(l0)+8)
aH= *_i32(a,uint32(l0)+388)
if aH==0{goto F
}
Fn33056(m,l0,l1,l2,x)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
m:r= *_i32(a,uint32(l0)+12)
if r!=0{goto G
}
H:ax=int32(*_u16(a,uint32(l0)+328))
if 31<uint32(ax){goto b
}
v= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(l0)+388)
if ay==0{goto I
}
Fn33056(m,l0,l1,l2,v)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
l:p= *_i32(a,uint32(l0)+12)
if p!=0{goto J
}
K:ap=int32(*_u16(a,uint32(l0)+328))
if 31<uint32(ap){goto b
}
q= *_i32(a,uint32(l0)+8)
aq= *_i32(a,uint32(l0)+388)
if aq!=0{goto u
}
if q==0{goto b
}
ar=Fn35404(m,q,l1,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
j:o= *_i32(a,uint32(l0)+12)
if o==0{goto b
}
ak= *_i32(a,uint32(o))
al= *_i32(a,uint32(ak)+8)
m.T0[al].(func(*base.Module,int32,int64))(m,o,base.I64_extend_i32_u(c&-256))
a=m.M
goto b
i:n= *_i32(a,uint32(l0)+12)
if n==0{goto b
}
ai= *_i32(a,uint32(n))
aj= *_i32(a,uint32(ai)+8)
m.T0[aj].(func(*base.Module,int32,int64))(m,n,base.I64_extend_i32_u(c&-256)<<32|83887360)
a=m.M
goto b
k:ah= *_i32(a,uint32(l0)+640)
if 0<ah{goto b
}
*_i32(a,uint32(l0)+640)=5
goto b
J:J= -16777216
*_i64(a,uint32(l0)+400)=base.I64_extend_i32_u(c<<16&J|1280)
*_i64(a,uint32(l0)+392)=base.I64_extend_i32_u(int32(uint32(c)>>8)&65280)|base.I64_extend_i32_u(c&J)<<32|83886080
am= *_i32(a,uint32(p))
an= *_i32(a,uint32(am)+12)
m.T0[an].(func(*base.Module,int32,int32,int32))(m,p,l0+392,2)
a=m.M
ao=m.ExcPending
if ao==0{goto K
}
a:return
G:s=int32(uint32(c)>>8)&31
if s!=0{goto L
}
M:au= *_i32(a,uint32(r))
av= *_i32(a,uint32(au)+12)
m.T0[av].(func(*base.Module,int32,int32,int32))(m,r,l0+392,s)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto H
L:at= *_i32(a,uint32(f)+4)
t=at+int32(uint32(c)>>11)&2097148
K=s
u=l0+392
N:g= *_i32(a,uint32(t))
L=g&255
if uint32(L)<=191{goto O
}
ac=base.I64_extend_i32_u(g& -256)
if g&15!=1{H=ac
goto f
}
H=ac<<32|83887360
f: *_i64(a,uint32(u))=H
N=K-1
if N!=0{t=t+4
K=N
u=u+8
goto N
}
goto M
O:H=base.I64_extend_i32_u(L<<8)|(base.I64_extend_i32_u(g<<16&-16777216)|base.I64_extend_i32_u(g&-65536)<<32)
goto f
I:if v==0{goto b
}
az=Fn35404(m,v,l1,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
D:aC= *_i32(a,uint32(f)+8)
aD= *_i32(a,uint32(w))
aE= *_i32(a,uint32(aD)+12)
m.T0[aE].(func(*base.Module,int32,int32,int32))(m,w,aC+int32(uint32(c)>>10)&4194296,int32(uint32(c)>>8)&31)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto E
F:if x==0{goto b
}
aI=Fn35404(m,x,l1,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
B: *_i32(a,uint32(d)+8)=y+4
z=l0+640
h=Fn34966(m,d+12,d+8,z)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+4)=aT
aU=Fn34968(m,h,z)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto P
}
Q:R=int32(*_u16(a,uint32(l0)+328))
if R&1!=0{goto R
}
S=R&30
S: *_u16(a,uint32(l0)+328)=uint16(S)
Fn34967(m,h)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto C
P:O=l0+324
T:aW=Fn35527(m,O,h+24)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l0)+332)
P=int32(*_i16(a,uint32(l0)+328))
if P<0{goto U
}
Q=P>>5
V:Fn35564(m,O,Q)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+4)
Fn33056(m,l0,l1,l2,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0)+8)
Fn33056(m,l0,l1,l2,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(h)+92)
Fn33055(m,l0,l1,l2,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn34968(m,h,z)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto T
}
goto Q
U:Q=aY
goto V
R:S=2
goto S
y:bc=int32(*_u16(a,uint32(A)+2))
bd=int32(*_u16(a,uint32(A)))
Fn33055(m,l0,l1,l2,bc|bd<<16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto z
e: *_i32(a,uint32(l0)+388)=i+24
bj= *_i32(a,uint32(l0)+4)
Fn33056(m,l0,l1,l2,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=int32(*_u16(a,uint32(l0)+328))
if 32<=uint32(bl){goto W
}
X:bo= *_i32(a,uint32(i)+92)
Fn33055(m,l0,l1,l2,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn34968(m,i,B)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto e
}
goto A
W:bm= *_i32(a,uint32(l0)+8)
Fn33056(m,l0,l1,l2,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto X
v:j=0
*_u8(a,uint32(b)+380)=uint8(j)
*_i32(a,uint32(b)+376)= -1
ad=0
*_i64(a,uint32(b)+368)=ad
*_u8(a,uint32(b)+40)=uint8(j)
*_i32(a,uint32(b)+24)=j
*_i32(a,uint32(b)+392)=j
*_i64(a,uint32(b)+384)=ad
*_i32(a,uint32(b)+8)=25889480
*_i32(a,uint32(b)+36)=40
*_i32(a,uint32(b)+32)=b+48
*_i32(a,uint32(b)+16)=f
bv= *_i32(a,uint32(f))
*_i32(a,uint32(b)+12)=bv
if l1<=l2{goto Y
}
Z:bD=Fn33034(m,b+8)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto w
Y:T=l0+640
C=l1
aa: *_u16(a,uint32(b)+6)=uint16(C)
D=b+8
U=0
*_i32(a,uint32(D)+360)=U
*_i32(a,uint32(D)+16)=U
k= *_i32(a,uint32(D)+364)
if k!=0{goto ab
}
ac: *_i32(a,uint32(b)+392)=b+8
X=b+6
*_i32(a,uint32(b)+384)=X
*_i32(a,uint32(b)+388)=X
bw=Fn33037(m,b+8,T)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(T))
if 0<by{goto t
}
Y= *_i32(a,uint32(l0)+12)
bz= *_i32(a,uint32(b)+32)
bA= *_i32(a,uint32(Y))
bB= *_i32(a,uint32(bA)+12)
m.T0[bB].(func(*base.Module,int32,int32,int32))(m,Y,bz,bw-1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Z=C+1
if l2+1!=Z{C=Z
goto aa
}
goto Z
ab: *_i32(a,uint32(k)+132)=0
V=int32(*_u16(a,uint32(k)+8))
if V&1!=0{goto ad
}
W=V&30
ae: *_u16(a,uint32(k)+8)=uint16(W)
goto ac
ad:W=2
goto ae
x:if E==0{goto b
}
bH=Fn35404(m,E,l1,l2)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
goto b
}
func Fn33310(m*base.Module,l0 int32,l1 int32){a:=m.M
var aO,aP,aQ,b,aR,aS,x,aT,V,W,X,Y,Z,n,g,aU int32
var aV,c,D,E,aa,ab,aW,ac,o,p,ad,aX,ae,F,aY,aZ int32
var a0,f,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,af,bb,ag,bc int32
var ah,G,bd,H,ai,aj,be,ak,bf,bg,al,bh,bi,bj,bk,bl int32
var d,am,I,an,bm,ao,ap,J,aq,bn,bo,bp,K,bq,br,bs int32
var bt,ar,as,bu,bv,bw,y,bx,by,bz,bA,q,at,bB,bC,bD int32
var L,bE,bF,bG,bH,au,bI,bJ,bK,z,bL,bM,bN,bO,s,N int32
var bP,av,bQ,bR,O,bS,bT,bU,bV,bW,h,bX,aw,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg int32
var P,ax,ay,r,ch,az,ci,cj,Q,ck,cl,cm,cn,co,cp,R int32
var aA,cq,cr,cs,t,aB,ct,cu,cv,u,cw,cx,cy,cz,cA,cB int32
var aC,cC,cD,cE,cF,cG,cH,aD,i,cI,cJ,j,cK,aE,A,v int32
var B,aF,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY int32
var cZ,S,c0,c1,c2,aG int32
var w,k,aH,e,aI,l,aJ,C,T,aK,U,aL,aM,aN,c3 float64
_,_,_,_,_,_,_=bZ,b1,b3,b5,cc,ce,cP
aO=m.G0
aP=m.G4
if aO-aP<65536{goto r
}
aQ=m.G0
b=aQ-144
m.G0=b
aR= *_i32(a,uint32(l1))
if 0<aR{goto f
}
aS=int32(*_u8(a,uint32(l0)+84))
if aS!=0{goto f
}
x= *_i32(a,uint32(l0)+76)
if x!=0{goto s
}
V= *_i32(a,uint32(l0)+72)
if V==0{goto g
}
X=V
Y=l0+72
t:Z= *_i32(a,uint32(l0)+68)
n= *_i32(a,uint32(X)+4)
if n<=0{goto u
}
g=Fn34278(m,n)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if g==0{goto v
}
if n!=0{goto w
}
x:c=Z
w=float64(-1.84303902528e+17)
y:D= *_i32(a,uint32(c)+68)
E= *_i32(a,uint32(c)+72)
aa=2
*_u16(a,uint32(b)+76)=uint16(aa)
ab=26254004
*_i32(a,uint32(b)+72)=ab
*_u16(a,uint32(b)+12)=uint16(aa)
*_i32(a,uint32(b)+8)=ab
Fn33748(m,c,b+72)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ac=0
o=ac
k=float64(1.838821689216e+17)
p=ac
z:ad=o+g
aX=int32(*_u8(a,uint32(ad)))
if aX!=0{e=k
d=p
goto c
}
ae= *_i32(a,uint32(Y))
F=0
if o<F{f=F
goto j
}
aY= *_i32(a,uint32(ae)+4)
if aY<=o{f=F
goto j
}
aZ= *_i32(a,uint32(ae)+12)
a0= *_i32(a,uint32(aZ+o<<2))
f=a0
j:a1= *_i32(a,uint32(f))
a2= *_i32(a,uint32(a1)+36)
a3=m.T0[a2].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,f,w,D,E,0,b+136)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{goto A
}
Fn33748(m,f,b+8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(f))
a8= *_i32(a,uint32(a7)+16)
a9=m.T0[a8].(func(*base.Module,int32,int32)int32)(m,f,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=0{e=k
d=p
goto c
}
af=int32(*_u16(a,uint32(b)+12))
if af&1!=0{goto B
}
ag=int32(*_u16(a,uint32(b)+76))
if ag&1!=0{goto d
}
bc= *_i32(a,uint32(b)+16)
ah=base.I32_extend16_s(af)
if ah<0{goto C
}
G=ah>>5
D:bd= *_i32(a,uint32(b)+80)
H=base.I32_extend16_s(ag)
if H<0{goto E
}
ai=H>>5
F:if G!=ai{goto d
}
aj=b+8
be= *_i32(a,uint32(b)+88)
if H&2!=0{goto G
}
ak=be
H:bf= *_i32(a,uint32(aj)+16)
bg=int32(*_u16(a,uint32(aj)+4))
if bg&2!=0{goto I
}
al=bf
J:bh=Fn37983(m,al,ak,G<<1)
a=m.M
if base.B2i32(bh==0)==0{goto d
}
K:bi= *_i32(a,uint32(f)+68)
bj= *_i32(a,uint32(c)+68)
if bi!=bj{goto d
}
bk= *_i32(a,uint32(f)+72)
bl= *_i32(a,uint32(c)+72)
if bk==bl{e=k
d=p
goto c
}
d:aH= *_f64(a,uint32(b)+136)
if base.F64_lt(aH,k)==0{e=k
d=p
goto c
}
e=aH
d=f
c:am=o+1
if n!=am{o=am
k=e
p=d
goto z
}
if d!=0{goto k
}
I=g
an=n
L:bm=int32(*_u8(a,uint32(I)))
if bm==0{goto k
}
ao=1
ap=an-ao
if ap!=0{I=I+ao
an=ap
goto L
}
M:b3=Fn35521(m,b+8)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn35521(m,b+72)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn34280(m,g)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(l0)+76)
P=b8
ax=c
aK=w
N:if P==0{goto g
}
ay=P
r=ax
U=aK
O:ch= *_i32(a,uint32(l0)+80)
if ch!=0{goto P
}
az=Fn34278(m,24)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if az==0{goto Q
}
Q=Fn35873(m,az,21562,0,l1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(l1))
if 0<cl{goto R
}
*_i32(a,uint32(l0)+80)=Q
cp= *_i32(a,uint32(l0)+76)
R=cp
S:aA=0
cq= *_i32(a,uint32(R)+4)
if cq<=aA{t=aA
goto T
}
cr= *_i32(a,uint32(R)+12)
cs= *_i32(a,uint32(cr+0))
t=cs
T:aB= *_i32(a,uint32(l0)+76)
ct= *_i32(a,uint32(aB)+4)
if ct<=1{u=0
goto U
}
cu= *_i32(a,uint32(aB)+12)
cv= *_i32(a,uint32(cu+4))
u=cv
U:cw= *_i32(a,uint32(r)+68)
cx= *_i32(a,uint32(r)+72)
cy= *_i32(a,uint32(t))
cz= *_i32(a,uint32(cy)+36)
cA=m.T0[cz].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,t,U,cw,cx,0,b+72)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aC=0
cC= *_i32(a,uint32(r)+68)
cD= *_i32(a,uint32(r)+72)
cE= *_i32(a,uint32(u))
cF= *_i32(a,uint32(cE)+36)
cG=m.T0[cF].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,u,U,cC,cD,aC,b+8)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG!=0{goto V
}
aD=aC
W:if aD==0{goto X
}
i=Fn34278(m,16)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if i!=0{goto l
}
cJ= *_i32(a,uint32(l1))
if 0<cJ{goto l
}
*_i32(a,uint32(l1))=7
l:j=Fn34278(m,16)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
aE= *_i32(a,uint32(l1))
if j!=0{goto m
}
if 0<aE{goto m
}
*_i32(a,uint32(l1))=7
n:if i==0{goto b
}
Fn33742(m,i)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
b:S= *_i32(a,uint32(l0)+80)
if S!=0{goto Y
}
o:aG=0
*_u8(a,uint32(l0)+84)=uint8(aG)
*_i32(a,uint32(l0)+80)=aG
f:m.G0=b+144
return
r:base.Wasm_trap_unreachable()
for{}
p:Fn34280(m,g)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
Z:if j==0{goto n
}
Fn33742(m,j)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto n
g:cW=1
*_u8(a,uint32(l0)+84)=uint8(cW)
goto f
aa:cg= *_i32(a,uint32(l0)+68)
ay=x
r=cg
U=float64(-1.84303902528e+17)
goto O
ab:W= *_i32(a,uint32(l0)+72)
if W==0{goto aa
}
X=W
Y=l0+72
goto t
s:aT= *_i32(a,uint32(x)+4)
if aT==2{goto ab
}
*_i32(a,uint32(l1))=27
goto f
u:P=x
ax=Z
aK=float64(-1.84303902528e+17)
goto N
a:return
v: *_i32(a,uint32(l1))=7
Fn34280(m,g)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
w:base.MemoryFill(m,g,int32(0),n)
goto x
A:a5=1
*_u8(a,uint32(ad))=uint8(a5)
e=k
d=p
goto c
B:bb=int32(*_u16(a,uint32(b)+76))
if bb&1!=0{goto K
}
goto d
C:G=bc
goto D
E:ai=bd
goto F
G:ak=b+78
goto H
I:al=b+14
goto J
ac: *_i32(a,uint32(h)+12)=N
*_i32(a,uint32(h)+8)=c
*_f64(a,uint32(h))=T
b9= *_i32(a,uint32(l0)+80)
Fn35879(m,b9,h,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(l1))
cc=Fn35521(m,b+8)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce=Fn35521(m,b+72)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if cb<=0{c=N
w=T
goto y
}
goto p
k:J= *_i32(a,uint32(l0)+76)
if J==0{C=e
s=d
goto h
}
aq=0
bn= *_i32(a,uint32(J)+4)
if bn<=aq{K=aq
goto ad
}
bo= *_i32(a,uint32(J)+12)
bp= *_i32(a,uint32(bo+0))
K=bp
ad:bq= *_i32(a,uint32(K))
br= *_i32(a,uint32(bq)+16)
bs=m.T0[br].(func(*base.Module,int32,int32)int32)(m,K,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{l=e
q=d
goto i
}
ar= *_i32(a,uint32(l0)+76)
as=0
bu= *_i32(a,uint32(ar)+4)
if bu<=as{y=as
goto ae
}
bv= *_i32(a,uint32(ar)+12)
bw= *_i32(a,uint32(bv+0))
y=bw
ae:bx= *_i32(a,uint32(y))
by= *_i32(a,uint32(bx)+36)
bz=m.T0[by].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,y,w,D,E,0,b+136)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{l=e
q=d
goto i
}
aI= *_f64(a,uint32(b)+136)
if base.F64_lt(aI,e)==0{l=e
q=d
goto i
}
l=aI
q=y
i:at= *_i32(a,uint32(l0)+76)
bB= *_i32(a,uint32(at)+4)
if bB<=1{L=0
goto af
}
bC= *_i32(a,uint32(at)+12)
bD= *_i32(a,uint32(bC+4))
L=bD
af:bE= *_i32(a,uint32(L))
bF= *_i32(a,uint32(bE)+16)
bG=m.T0[bF].(func(*base.Module,int32,int32)int32)(m,L,c)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{C=l
s=q
goto h
}
au= *_i32(a,uint32(l0)+76)
bI= *_i32(a,uint32(au)+4)
if bI<=1{z=0
goto ag
}
bJ= *_i32(a,uint32(au)+12)
bK= *_i32(a,uint32(bJ+4))
z=bK
ag:bL= *_i32(a,uint32(z))
bM= *_i32(a,uint32(bL)+36)
bN=m.T0[bM].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,z,w,D,E,0,b+136)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{C=l
s=q
goto h
}
aJ= *_f64(a,uint32(b)+136)
if base.F64_lt(aJ,l)!=0{N=z
T=aJ
goto ah
}
C=l
s=q
h:if s==0{goto M
}
N=s
T=C
ah:bP= *_i32(a,uint32(l0)+80)
if bP==0{goto ai
}
aj:h=Fn34278(m,16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aw= *_i32(a,uint32(l1))
if h!=0{goto q
}
if 0<aw{goto q
}
*_i32(a,uint32(l1))=7
e:bZ=Fn35521(m,b+8)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn35521(m,b+72)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto p
ai:av=Fn34278(m,24)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if av==0{goto ak
}
O=Fn35873(m,av,21562,0,l1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l1))
if 0<bT{goto al
}
*_i32(a,uint32(l0)+80)=O
goto aj
ak:bR= *_i32(a,uint32(l1))
if 0<bR{goto e
}
*_i32(a,uint32(l1))=7
goto e
al:bU= *_i32(a,uint32(O))
bV= *_i32(a,uint32(bU)+4)
m.T0[bV].(func(*base.Module,int32))(m,O)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto e
q:if aw<=0{goto ac
}
if h==0{goto e
}
Fn33742(m,h)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto e
P:R=ay
goto S
Q:cj= *_i32(a,uint32(l1))
if 0<cj{goto b
}
*_i32(a,uint32(l1))=7
goto b
R:cm= *_i32(a,uint32(Q))
cn= *_i32(a,uint32(cm)+4)
m.T0[cn].(func(*base.Module,int32))(m,Q)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto b
V:aD=cA
goto W
X: *_i32(a,uint32(l1))=27
goto b
m:if 0<aE{goto Z
}
*_i32(a,uint32(i)+8)=r
aL= *_f64(a,uint32(b)+72)
aM= *_f64(a,uint32(b)+8)
A=base.F64_lt(aL,aM)
if A!=0{goto am
}
v=u
an: *_i32(a,uint32(i)+12)=v
if A!=0{goto ao
}
aN=aM
ap: *_f64(a,uint32(i))=aN
if A!=0{goto aq
}
B=t
ar:if A!=0{goto as
}
aF=b+8
at:c3= *_f64(a,uint32(aF))
cL= *_i32(a,uint32(v)+68)
cM= *_i32(a,uint32(v)+72)
cN= *_i32(a,uint32(B))
cO= *_i32(a,uint32(cN)+36)
cP=m.T0[cO].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,B,c3,cL,cM,0,j)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*_i32(a,uint32(j)+12)=B
*_i32(a,uint32(j)+8)=v
cR= *_i32(a,uint32(l0)+80)
Fn35879(m,cR,i,l1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(l0)+80)
Fn35879(m,cT,j,l1)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *_i32(a,uint32(l1))
if 0<cV{goto b
}
goto g
am:v=t
goto an
ao:aN=aL
goto ap
aq:B=u
goto ar
as:aF=b+72
goto at
Y:c0= *_i32(a,uint32(S))
c1= *_i32(a,uint32(c0)+4)
m.T0[c1].(func(*base.Module,int32))(m,S)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto o
goto o
}
func Fn36880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var b7,ch,b,x,b8,y,q,r,s,t,u,z,A,ci,cj,ck int32
var cl,B,C,D,cm,E,F,c,cn,G,H,co,I,J,cp,K int32
var L,N,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD int32
var cE,cF,O,P,Q,cG,R,S,d,cH,T,U,cI,V,W,cJ int32
var X,Y,Z,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW int32
var cX,cY,cZ,aa,ab,ac,c0,ad,ae,e,c1,af,ag,c2,ah,ai int32
var c3,aj,ak,al,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df int32
var dg,dh,di,dj,am,an,ao,dk,ap,aq,f,dl,ar,as,dm,at int32
var au,dn,av,aw,ax,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy int32
var dz,dA,dB,dC,dD,ay,az,aA,dE,aB,aC,g,dF,aD,aE,dG int32
var aF,aG,dH,aH,aI,aJ,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR int32
var dS,dT,dU,dV,dW,dX,aK,aL,aM,dY,aN,aO,h,dZ,aP,aQ int32
var d0,aR,aS,d1,aT,aU,aV,d2,d3,d4,d5,d6,d7,d8,d9,ea int32
var eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,b9,ca,v,cb,em int32
var en,eo,ep,aW,aX,aY,eq,aZ,a0,i,er,a1,a2,es,a3,a4 int32
var et,a5,a6,a7,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF int32
var eG,eH,eI,eJ,a8,a9,ba,eK,bb,bc,j,eL,bd,be,eM,bf int32
var bg,eN,bh,bi,bj,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY int32
var eZ,e0,e1,e2,e3,bk,bl,bm,e4,bn,bo,k,e5,bp,bq,e6 int32
var br,bs,e7,bt,bu,bv,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh int32
var fi,fj,fk,fl,fm,fn,bw,bx,by,fo,bz,bA,l,fp,bB,bC int32
var fq,bD,bE,fr,bF,bG,bH,fs,ft,fu,fv,fw,fx,fy,fz,fA int32
var fB,fC,fD,fE,fF,fG,fH,bI,bJ,bK,fI,bL,bM,n,fJ,bN int32
var bO,fK,bP,bQ,fL,bR,bS,bT,fM,fN,fO,fP,fQ,fR,fS,fT int32
var fU,fV,fW,fX,fY,fZ,f0,f1,bU,bV,f2,bW,bX,o,f3,bY int32
var bZ,f4,b0,b1,f5,b2,b3,b4,f6,f7,f8,f9,ga,gb,gc,gd int32
var ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,cc,w,cd,b5 int32
var p,ce,b6,gr int32
var gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH int64
var gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX int64
var gY,gZ,g0,g1,cf,cg,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb int64
var hc,hd,he,hf,hg,hh,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr int64
var hs,ht,hu,hv,hw,hx int64
b7=0
ch=m.G0
b=ch-528
m.G0=b
Fn36881(m,l8,l7,b+400)
a=m.M
if 32<=uint32(l6){x=b7
for{Fn36882(m,l5+x,b+400)
a=m.M
b8=x+32
if uint32(x- -64)<=uint32(l6){x=b8
continue
}
break
break
}
y=b8
}else{y=b7
}
if uint32(y|16)<=uint32(l6){q=b+416
r=b+432
s=b+448
t=b+464
u=b+480
z=y
for{A=l5+z
ci= *_i32(a,uint32(A))
cj= *_i32(a,uint32(A+4))
ck= *_i32(a,uint32(A+8))
cl= *_i32(a,uint32(A+12))
gs= *_i64(a,uint32(u)+8)
*_i64(a,uint32(b)+520)=gs
gt= *_i64(a,uint32(u))
*_i64(a,uint32(b)+512)=gt
gu= *_i64(a,uint32(t))
*_i64(a,uint32(b)+368)=gu
gv= *_i64(a,uint32(t)+8)
*_i64(a,uint32(b)+376)=gv
gw= *_i64(a,uint32(u))
*_i64(a,uint32(b)+352)=gw
gx= *_i64(a,uint32(u)+8)
*_i64(a,uint32(b)+360)=gx
B=b+496
C=b+368
D=b+352
cm= *_i32(a,uint32(D))
E= *_i32(a,uint32(C)+12)
F=22
c=1020
cn= *_i32(a,uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[123]))
G= *_i32(a,uint32(C)+8)
H=14
co= *_i32(a,uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[124]))
I= *_i32(a,uint32(C)+4)
J=6
cp= *_i32(a,uint32(int32(uint32(I)>>(uint(J)%32))&c)+uint32(_consts[125]))
K= *_i32(a,uint32(C))
L=255
N=2
cq= *_i32(a,uint32(K&L<<(uint(N)%32))+uint32(_consts[126]))
*_i32(a,uint32(B))=cm^(cn^(co^(cp^cq)))
cr= *_i32(a,uint32(D)+4)
cs= *_i32(a,uint32(int32(uint32(K)>>(uint(F)%32))&c)+uint32(_consts[123]))
ct= *_i32(a,uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[124]))
cu= *_i32(a,uint32(int32(uint32(G)>>(uint(J)%32))&c)+uint32(_consts[125]))
cv= *_i32(a,uint32(I&L<<(uint(N)%32))+uint32(_consts[126]))
*_i32(a,uint32(B)+4)=cr^(cs^(ct^(cu^cv)))
cw= *_i32(a,uint32(D)+8)
cx= *_i32(a,uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[123]))
cy= *_i32(a,uint32(int32(uint32(K)>>(uint(H)%32))&c)+uint32(_consts[124]))
cz= *_i32(a,uint32(int32(uint32(E)>>(uint(J)%32))&c)+uint32(_consts[125]))
cA= *_i32(a,uint32(G&L<<(uint(N)%32))+uint32(_consts[126]))
*_i32(a,uint32(B)+8)=cw^(cx^(cy^(cz^cA)))
cB= *_i32(a,uint32(D)+12)
cC= *_i32(a,uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[123]))
cD= *_i32(a,uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[124]))
cE= *_i32(a,uint32(int32(uint32(K)>>(uint(J)%32))&c)+uint32(_consts[125]))
cF= *_i32(a,uint32(E&L<<(uint(N)%32))+uint32(_consts[126]))
*_i32(a,uint32(B)+12)=cB^(cC^(cD^(cE^cF)))
gy= *_i64(a,uint32(b)+504)
*_i64(a,uint32(u)+8)=gy
gz= *_i64(a,uint32(b)+496)
*_i64(a,uint32(u))=gz
gA= *_i64(a,uint32(s))
*_i64(a,uint32(b)+336)=gA
gB= *_i64(a,uint32(s)+8)
*_i64(a,uint32(b)+344)=gB
gC= *_i64(a,uint32(t))
*_i64(a,uint32(b)+320)=gC
gD= *_i64(a,uint32(t)+8)
*_i64(a,uint32(b)+328)=gD
O=b+496
P=b+336
Q=b+320
cG= *_i32(a,uint32(Q))
R= *_i32(a,uint32(P)+12)
S=22
d=1020
cH= *_i32(a,uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[123]))
T= *_i32(a,uint32(P)+8)
U=14
cI= *_i32(a,uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[124]))
V= *_i32(a,uint32(P)+4)
W=6
cJ= *_i32(a,uint32(int32(uint32(V)>>(uint(W)%32))&d)+uint32(_consts[125]))
X= *_i32(a,uint32(P))
Y=255
Z=2
cK= *_i32(a,uint32(X&Y<<(uint(Z)%32))+uint32(_consts[126]))
*_i32(a,uint32(O))=cG^(cH^(cI^(cJ^cK)))
cL= *_i32(a,uint32(Q)+4)
cM= *_i32(a,uint32(int32(uint32(X)>>(uint(S)%32))&d)+uint32(_consts[123]))
cN= *_i32(a,uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[124]))
cO= *_i32(a,uint32(int32(uint32(T)>>(uint(W)%32))&d)+uint32(_consts[125]))
cP= *_i32(a,uint32(V&Y<<(uint(Z)%32))+uint32(_consts[126]))
*_i32(a,uint32(O)+4)=cL^(cM^(cN^(cO^cP)))
cQ= *_i32(a,uint32(Q)+8)
cR= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[123]))
cS= *_i32(a,uint32(int32(uint32(X)>>(uint(U)%32))&d)+uint32(_consts[124]))
cT= *_i32(a,uint32(int32(uint32(R)>>(uint(W)%32))&d)+uint32(_consts[125]))
cU= *_i32(a,uint32(T&Y<<(uint(Z)%32))+uint32(_consts[126]))
*_i32(a,uint32(O)+8)=cQ^(cR^(cS^(cT^cU)))
cV= *_i32(a,uint32(Q)+12)
cW= *_i32(a,uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[123]))
cX= *_i32(a,uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[124]))
cY= *_i32(a,uint32(int32(uint32(X)>>(uint(W)%32))&d)+uint32(_consts[125]))
cZ= *_i32(a,uint32(R&Y<<(uint(Z)%32))+uint32(_consts[126]))
*_i32(a,uint32(O)+12)=cV^(cW^(cX^(cY^cZ)))
gE= *_i64(a,uint32(b)+504)
*_i64(a,uint32(t)+8)=gE
gF= *_i64(a,uint32(b)+496)
*_i64(a,uint32(t))=gF
gG= *_i64(a,uint32(r))
*_i64(a,uint32(b)+304)=gG
gH= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+312)=gH
gI= *_i64(a,uint32(s))
*_i64(a,uint32(b)+288)=gI
gJ= *_i64(a,uint32(s)+8)
*_i64(a,uint32(b)+296)=gJ
aa=b+496
ab=b+304
ac=b+288
c0= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(ab)+12)
ae=22
e=1020
c1= *_i32(a,uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[123]))
af= *_i32(a,uint32(ab)+8)
ag=14
c2= *_i32(a,uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[124]))
ah= *_i32(a,uint32(ab)+4)
ai=6
c3= *_i32(a,uint32(int32(uint32(ah)>>(uint(ai)%32))&e)+uint32(_consts[125]))
aj= *_i32(a,uint32(ab))
ak=255
al=2
c4= *_i32(a,uint32(aj&ak<<(uint(al)%32))+uint32(_consts[126]))
*_i32(a,uint32(aa))=c0^(c1^(c2^(c3^c4)))
c5= *_i32(a,uint32(ac)+4)
c6= *_i32(a,uint32(int32(uint32(aj)>>(uint(ae)%32))&e)+uint32(_consts[123]))
c7= *_i32(a,uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[124]))
c8= *_i32(a,uint32(int32(uint32(af)>>(uint(ai)%32))&e)+uint32(_consts[125]))
c9= *_i32(a,uint32(ah&ak<<(uint(al)%32))+uint32(_consts[126]))
*_i32(a,uint32(aa)+4)=c5^(c6^(c7^(c8^c9)))
da= *_i32(a,uint32(ac)+8)
db= *_i32(a,uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[123]))
dc= *_i32(a,uint32(int32(uint32(aj)>>(uint(ag)%32))&e)+uint32(_consts[124]))
dd= *_i32(a,uint32(int32(uint32(ad)>>(uint(ai)%32))&e)+uint32(_consts[125]))
de= *_i32(a,uint32(af&ak<<(uint(al)%32))+uint32(_consts[126]))
*_i32(a,uint32(aa)+8)=da^(db^(dc^(dd^de)))
df= *_i32(a,uint32(ac)+12)
dg= *_i32(a,uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[123]))
dh= *_i32(a,uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[124]))
di= *_i32(a,uint32(int32(uint32(aj)>>(uint(ai)%32))&e)+uint32(_consts[125]))
dj= *_i32(a,uint32(ad&ak<<(uint(al)%32))+uint32(_consts[126]))
*_i32(a,uint32(aa)+12)=df^(dg^(dh^(di^dj)))
gK= *_i64(a,uint32(b)+504)
*_i64(a,uint32(s)+8)=gK
gL= *_i64(a,uint32(b)+496)
*_i64(a,uint32(s))=gL
gM= *_i64(a,uint32(q))
*_i64(a,uint32(b)+272)=gM
gN= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+280)=gN
gO= *_i64(a,uint32(r))
*_i64(a,uint32(b)+256)=gO
gP= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+264)=gP
am=b+496
an=b+272
ao=b+256
dk= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(an)+12)
aq=22
f=1020
dl= *_i32(a,uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[123]))
ar= *_i32(a,uint32(an)+8)
as=14
dm= *_i32(a,uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[124]))
at= *_i32(a,uint32(an)+4)
au=6
dn= *_i32(a,uint32(int32(uint32(at)>>(uint(au)%32))&f)+uint32(_consts[125]))
av= *_i32(a,uint32(an))
aw=255
ax=2
do= *_i32(a,uint32(av&aw<<(uint(ax)%32))+uint32(_consts[126]))
*_i32(a,uint32(am))=dk^(dl^(dm^(dn^do)))
dp= *_i32(a,uint32(ao)+4)
dq= *_i32(a,uint32(int32(uint32(av)>>(uint(aq)%32))&f)+uint32(_consts[123]))
dr= *_i32(a,uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[124]))
ds= *_i32(a,uint32(int32(uint32(ar)>>(uint(au)%32))&f)+uint32(_consts[125]))
dt= *_i32(a,uint32(at&aw<<(uint(ax)%32))+uint32(_consts[126]))
*_i32(a,uint32(am)+4)=dp^(dq^(dr^(ds^dt)))
du= *_i32(a,uint32(ao)+8)
dv= *_i32(a,uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[123]))
dw= *_i32(a,uint32(int32(uint32(av)>>(uint(as)%32))&f)+uint32(_consts[124]))
dx= *_i32(a,uint32(int32(uint32(ap)>>(uint(au)%32))&f)+uint32(_consts[125]))
dy= *_i32(a,uint32(ar&aw<<(uint(ax)%32))+uint32(_consts[126]))
*_i32(a,uint32(am)+8)=du^(dv^(dw^(dx^dy)))
dz= *_i32(a,uint32(ao)+12)
dA= *_i32(a,uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[123]))
dB= *_i32(a,uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[124]))
dC= *_i32(a,uint32(int32(uint32(av)>>(uint(au)%32))&f)+uint32(_consts[125]))
dD= *_i32(a,uint32(ap&aw<<(uint(ax)%32))+uint32(_consts[126]))
*_i32(a,uint32(am)+12)=dz^(dA^(dB^(dC^dD)))
gQ= *_i64(a,uint32(b)+496)
*_i64(a,uint32(r))=gQ
gR= *_i64(a,uint32(b)+504)
*_i64(a,uint32(r)+8)=gR
gS= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+240)=gS
gT= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+248)=gT
gU= *_i64(a,uint32(q))
*_i64(a,uint32(b)+224)=gU
gV= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+232)=gV
ay=b+496
az=b+240
aA=b+224
dE= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(az)+12)
aC=22
g=1020
dF= *_i32(a,uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[123]))
aD= *_i32(a,uint32(az)+8)
aE=14
dG= *_i32(a,uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[124]))
aF= *_i32(a,uint32(az)+4)
aG=6
dH= *_i32(a,uint32(int32(uint32(aF)>>(uint(aG)%32))&g)+uint32(_consts[125]))
aH= *_i32(a,uint32(az))
aI=255
aJ=2
dI= *_i32(a,uint32(aH&aI<<(uint(aJ)%32))+uint32(_consts[126]))
*_i32(a,uint32(ay))=dE^(dF^(dG^(dH^dI)))
dJ= *_i32(a,uint32(aA)+4)
dK= *_i32(a,uint32(int32(uint32(aH)>>(uint(aC)%32))&g)+uint32(_consts[123]))
dL= *_i32(a,uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[124]))
dM= *_i32(a,uint32(int32(uint32(aD)>>(uint(aG)%32))&g)+uint32(_consts[125]))
dN= *_i32(a,uint32(aF&aI<<(uint(aJ)%32))+uint32(_consts[126]))
*_i32(a,uint32(ay)+4)=dJ^(dK^(dL^(dM^dN)))
dO= *_i32(a,uint32(aA)+8)
dP= *_i32(a,uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[123]))
dQ= *_i32(a,uint32(int32(uint32(aH)>>(uint(aE)%32))&g)+uint32(_consts[124]))
dR= *_i32(a,uint32(int32(uint32(aB)>>(uint(aG)%32))&g)+uint32(_consts[125]))
dS= *_i32(a,uint32(aD&aI<<(uint(aJ)%32))+uint32(_consts[126]))
*_i32(a,uint32(ay)+8)=dO^(dP^(dQ^(dR^dS)))
dT= *_i32(a,uint32(aA)+12)
dU= *_i32(a,uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[123]))
dV= *_i32(a,uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[124]))
dW= *_i32(a,uint32(int32(uint32(aH)>>(uint(aG)%32))&g)+uint32(_consts[125]))
dX= *_i32(a,uint32(aB&aI<<(uint(aJ)%32))+uint32(_consts[126]))
*_i32(a,uint32(ay)+12)=dT^(dU^(dV^(dW^dX)))
gW= *_i64(a,uint32(b)+504)
*_i64(a,uint32(q)+8)=gW
gX= *_i64(a,uint32(b)+496)
*_i64(a,uint32(q))=gX
gY= *_i64(a,uint32(b)+512)
*_i64(a,uint32(b)+208)=gY
gZ= *_i64(a,uint32(b)+520)
*_i64(a,uint32(b)+216)=gZ
g0= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+192)=g0
g1= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+200)=g1
aK=b+496
aL=b+208
aM=b+192
dY= *_i32(a,uint32(aM))
aN= *_i32(a,uint32(aL)+12)
aO=22
h=1020
dZ= *_i32(a,uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[123]))
aP= *_i32(a,uint32(aL)+8)
aQ=14
d0= *_i32(a,uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[124]))
aR= *_i32(a,uint32(aL)+4)
aS=6
d1= *_i32(a,uint32(int32(uint32(aR)>>(uint(aS)%32))&h)+uint32(_consts[125]))
aT= *_i32(a,uint32(aL))
aU=255
aV=2
d2= *_i32(a,uint32(aT&aU<<(uint(aV)%32))+uint32(_consts[126]))
*_i32(a,uint32(aK))=dY^(dZ^(d0^(d1^d2)))
d3= *_i32(a,uint32(aM)+4)
d4= *_i32(a,uint32(int32(uint32(aT)>>(uint(aO)%32))&h)+uint32(_consts[123]))
d5= *_i32(a,uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[124]))
d6= *_i32(a,uint32(int32(uint32(aP)>>(uint(aS)%32))&h)+uint32(_consts[125]))
d7= *_i32(a,uint32(aR&aU<<(uint(aV)%32))+uint32(_consts[126]))
*_i32(a,uint32(aK)+4)=d3^(d4^(d5^(d6^d7)))
d8= *_i32(a,uint32(aM)+8)
d9= *_i32(a,uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[123]))
ea= *_i32(a,uint32(int32(uint32(aT)>>(uint(aQ)%32))&h)+uint32(_consts[124]))
eb= *_i32(a,uint32(int32(uint32(aN)>>(uint(aS)%32))&h)+uint32(_consts[125]))
ec= *_i32(a,uint32(aP&aU<<(uint(aV)%32))+uint32(_consts[126]))
*_i32(a,uint32(aK)+8)=d8^(d9^(ea^(eb^ec)))
ed= *_i32(a,uint32(aM)+12)
ee= *_i32(a,uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[123]))
ef= *_i32(a,uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[124]))
eg= *_i32(a,uint32(int32(uint32(aT)>>(uint(aS)%32))&h)+uint32(_consts[125]))
eh= *_i32(a,uint32(aN&aU<<(uint(aV)%32))+uint32(_consts[126]))
*_i32(a,uint32(aK)+12)=ed^(ee^(ef^(eg^eh)))
ei= *_i32(a,uint32(b)+508)
*_i32(a,uint32(b)+412)=cl^ei
ej= *_i32(a,uint32(b)+504)
*_i32(a,uint32(b)+408)=ck^ej
ek= *_i32(a,uint32(b)+500)
*_i32(a,uint32(b)+404)=cj^ek
el= *_i32(a,uint32(b)+496)
*_i32(a,uint32(b)+400)=ci^el
b9=z+16
if uint32(z+32)<=uint32(l6){z=b9
continue
}
break
break
}
ca=b9
}else{ca=y
}
v=l6&15
if v!=0{cb=16-v
if cb!=0{base.MemoryFill(m,b+384|v,int32(0),cb)
}else{}
if v!=0{base.MemoryCopy(m,b+384,l5+ca,v)
}else{}
em= *_i32(a,uint32(b)+384)
en= *_i32(a,uint32(b)+388)
eo= *_i32(a,uint32(b)+392)
ep= *_i32(a,uint32(b)+396)
cf= *_i64(a,uint32(b)+488)
*_i64(a,uint32(b)+520)=cf
cg= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b)+512)=cg
g2= *_i64(a,uint32(b)+464)
*_i64(a,uint32(b)+176)=g2
g3= *_i64(a,uint32(b)+472)
*_i64(a,uint32(b)+184)=g3
*_i64(a,uint32(b)+160)=cg
*_i64(a,uint32(b)+168)=cf
aW=b+496
aX=b+176
aY=b+160
eq= *_i32(a,uint32(aY))
aZ= *_i32(a,uint32(aX)+12)
a0=22
i=1020
er= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[123]))
a1= *_i32(a,uint32(aX)+8)
a2=14
es= *_i32(a,uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[124]))
a3= *_i32(a,uint32(aX)+4)
a4=6
et= *_i32(a,uint32(int32(uint32(a3)>>(uint(a4)%32))&i)+uint32(_consts[125]))
a5= *_i32(a,uint32(aX))
a6=255
a7=2
eu= *_i32(a,uint32(a5&a6<<(uint(a7)%32))+uint32(_consts[126]))
*_i32(a,uint32(aW))=eq^(er^(es^(et^eu)))
ev= *_i32(a,uint32(aY)+4)
ew= *_i32(a,uint32(int32(uint32(a5)>>(uint(a0)%32))&i)+uint32(_consts[123]))
ex= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[124]))
ey= *_i32(a,uint32(int32(uint32(a1)>>(uint(a4)%32))&i)+uint32(_consts[125]))
ez= *_i32(a,uint32(a3&a6<<(uint(a7)%32))+uint32(_consts[126]))
*_i32(a,uint32(aW)+4)=ev^(ew^(ex^(ey^ez)))
eA= *_i32(a,uint32(aY)+8)
eB= *_i32(a,uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[123]))
eC= *_i32(a,uint32(int32(uint32(a5)>>(uint(a2)%32))&i)+uint32(_consts[124]))
eD= *_i32(a,uint32(int32(uint32(aZ)>>(uint(a4)%32))&i)+uint32(_consts[125]))
eE= *_i32(a,uint32(a1&a6<<(uint(a7)%32))+uint32(_consts[126]))
*_i32(a,uint32(aW)+8)=eA^(eB^(eC^(eD^eE)))
eF= *_i32(a,uint32(aY)+12)
eG= *_i32(a,uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[123]))
eH= *_i32(a,uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[124]))
eI= *_i32(a,uint32(int32(uint32(a5)>>(uint(a4)%32))&i)+uint32(_consts[125]))
eJ= *_i32(a,uint32(aZ&a6<<(uint(a7)%32))+uint32(_consts[126]))
*_i32(a,uint32(aW)+12)=eF^(eG^(eH^(eI^eJ)))
g4= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+488)=g4
g5= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+480)=g5
g6= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+144)=g6
g7= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+152)=g7
g8= *_i64(a,uint32(b)+464)
*_i64(a,uint32(b)+128)=g8
g9= *_i64(a,uint32(b)+472)
*_i64(a,uint32(b)+136)=g9
a8=b+496
a9=b+144
ba=b+128
eK= *_i32(a,uint32(ba))
bb= *_i32(a,uint32(a9)+12)
bc=22
j=1020
eL= *_i32(a,uint32(int32(uint32(bb)>>(uint(bc)%32))&j)+uint32(_consts[123]))
bd= *_i32(a,uint32(a9)+8)
be=14
eM= *_i32(a,uint32(int32(uint32(bd)>>(uint(be)%32))&j)+uint32(_consts[124]))
bf= *_i32(a,uint32(a9)+4)
bg=6
eN= *_i32(a,uint32(int32(uint32(bf)>>(uint(bg)%32))&j)+uint32(_consts[125]))
bh= *_i32(a,uint32(a9))
bi=255
bj=2
eO= *_i32(a,uint32(bh&bi<<(uint(bj)%32))+uint32(_consts[126]))
*_i32(a,uint32(a8))=eK^(eL^(eM^(eN^eO)))
eP= *_i32(a,uint32(ba)+4)
eQ= *_i32(a,uint32(int32(uint32(bh)>>(uint(bc)%32))&j)+uint32(_consts[123]))
eR= *_i32(a,uint32(int32(uint32(bb)>>(uint(be)%32))&j)+uint32(_consts[124]))
eS= *_i32(a,uint32(int32(uint32(bd)>>(uint(bg)%32))&j)+uint32(_consts[125]))
eT= *_i32(a,uint32(bf&bi<<(uint(bj)%32))+uint32(_consts[126]))
*_i32(a,uint32(a8)+4)=eP^(eQ^(eR^(eS^eT)))
eU= *_i32(a,uint32(ba)+8)
eV= *_i32(a,uint32(int32(uint32(bf)>>(uint(bc)%32))&j)+uint32(_consts[123]))
eW= *_i32(a,uint32(int32(uint32(bh)>>(uint(be)%32))&j)+uint32(_consts[124]))
eX= *_i32(a,uint32(int32(uint32(bb)>>(uint(bg)%32))&j)+uint32(_consts[125]))
eY= *_i32(a,uint32(bd&bi<<(uint(bj)%32))+uint32(_consts[126]))
*_i32(a,uint32(a8)+8)=eU^(eV^(eW^(eX^eY)))
eZ= *_i32(a,uint32(ba)+12)
e0= *_i32(a,uint32(int32(uint32(bd)>>(uint(bc)%32))&j)+uint32(_consts[123]))
e1= *_i32(a,uint32(int32(uint32(bf)>>(uint(be)%32))&j)+uint32(_consts[124]))
e2= *_i32(a,uint32(int32(uint32(bh)>>(uint(bg)%32))&j)+uint32(_consts[125]))
e3= *_i32(a,uint32(bb&bi<<(uint(bj)%32))+uint32(_consts[126]))
*_i32(a,uint32(a8)+12)=eZ^(e0^(e1^(e2^e3)))
ha= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+472)=ha
hb= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+464)=hb
hc= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+112)=hc
hd= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+120)=hd
he= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+96)=he
hf= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+104)=hf
bk=b+496
bl=b+112
bm=b+96
e4= *_i32(a,uint32(bm))
bn= *_i32(a,uint32(bl)+12)
bo=22
k=1020
e5= *_i32(a,uint32(int32(uint32(bn)>>(uint(bo)%32))&k)+uint32(_consts[123]))
bp= *_i32(a,uint32(bl)+8)
bq=14
e6= *_i32(a,uint32(int32(uint32(bp)>>(uint(bq)%32))&k)+uint32(_consts[124]))
br= *_i32(a,uint32(bl)+4)
bs=6
e7= *_i32(a,uint32(int32(uint32(br)>>(uint(bs)%32))&k)+uint32(_consts[125]))
bt= *_i32(a,uint32(bl))
bu=255
bv=2
e8= *_i32(a,uint32(bt&bu<<(uint(bv)%32))+uint32(_consts[126]))
*_i32(a,uint32(bk))=e4^(e5^(e6^(e7^e8)))
e9= *_i32(a,uint32(bm)+4)
fa= *_i32(a,uint32(int32(uint32(bt)>>(uint(bo)%32))&k)+uint32(_consts[123]))
fb= *_i32(a,uint32(int32(uint32(bn)>>(uint(bq)%32))&k)+uint32(_consts[124]))
fc= *_i32(a,uint32(int32(uint32(bp)>>(uint(bs)%32))&k)+uint32(_consts[125]))
fd= *_i32(a,uint32(br&bu<<(uint(bv)%32))+uint32(_consts[126]))
*_i32(a,uint32(bk)+4)=e9^(fa^(fb^(fc^fd)))
fe= *_i32(a,uint32(bm)+8)
ff= *_i32(a,uint32(int32(uint32(br)>>(uint(bo)%32))&k)+uint32(_consts[123]))
fg= *_i32(a,uint32(int32(uint32(bt)>>(uint(bq)%32))&k)+uint32(_consts[124]))
fh= *_i32(a,uint32(int32(uint32(bn)>>(uint(bs)%32))&k)+uint32(_consts[125]))
fi= *_i32(a,uint32(bp&bu<<(uint(bv)%32))+uint32(_consts[126]))
*_i32(a,uint32(bk)+8)=fe^(ff^(fg^(fh^fi)))
fj= *_i32(a,uint32(bm)+12)
fk= *_i32(a,uint32(int32(uint32(bp)>>(uint(bo)%32))&k)+uint32(_consts[123]))
fl= *_i32(a,uint32(int32(uint32(br)>>(uint(bq)%32))&k)+uint32(_consts[124]))
fm= *_i32(a,uint32(int32(uint32(bt)>>(uint(bs)%32))&k)+uint32(_consts[125]))
fn= *_i32(a,uint32(bn&bu<<(uint(bv)%32))+uint32(_consts[126]))
*_i32(a,uint32(bk)+12)=fj^(fk^(fl^(fm^fn)))
hg= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+456)=hg
hh= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+448)=hh
hi= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+80)=hi
hj= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+88)=hj
hk= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+64)=hk
hl= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+72)=hl
bw=b+496
bx=b+80
by=b- -64
fo= *_i32(a,uint32(by))
bz= *_i32(a,uint32(bx)+12)
bA=22
l=1020
fp= *_i32(a,uint32(int32(uint32(bz)>>(uint(bA)%32))&l)+uint32(_consts[123]))
bB= *_i32(a,uint32(bx)+8)
bC=14
fq= *_i32(a,uint32(int32(uint32(bB)>>(uint(bC)%32))&l)+uint32(_consts[124]))
bD= *_i32(a,uint32(bx)+4)
bE=6
fr= *_i32(a,uint32(int32(uint32(bD)>>(uint(bE)%32))&l)+uint32(_consts[125]))
bF= *_i32(a,uint32(bx))
bG=255
bH=2
fs= *_i32(a,uint32(bF&bG<<(uint(bH)%32))+uint32(_consts[126]))
*_i32(a,uint32(bw))=fo^(fp^(fq^(fr^fs)))
ft= *_i32(a,uint32(by)+4)
fu= *_i32(a,uint32(int32(uint32(bF)>>(uint(bA)%32))&l)+uint32(_consts[123]))
fv= *_i32(a,uint32(int32(uint32(bz)>>(uint(bC)%32))&l)+uint32(_consts[124]))
fw= *_i32(a,uint32(int32(uint32(bB)>>(uint(bE)%32))&l)+uint32(_consts[125]))
fx= *_i32(a,uint32(bD&bG<<(uint(bH)%32))+uint32(_consts[126]))
*_i32(a,uint32(bw)+4)=ft^(fu^(fv^(fw^fx)))
fy= *_i32(a,uint32(by)+8)
fz= *_i32(a,uint32(int32(uint32(bD)>>(uint(bA)%32))&l)+uint32(_consts[123]))
fA= *_i32(a,uint32(int32(uint32(bF)>>(uint(bC)%32))&l)+uint32(_consts[124]))
fB= *_i32(a,uint32(int32(uint32(bz)>>(uint(bE)%32))&l)+uint32(_consts[125]))
fC= *_i32(a,uint32(bB&bG<<(uint(bH)%32))+uint32(_consts[126]))
*_i32(a,uint32(bw)+8)=fy^(fz^(fA^(fB^fC)))
fD= *_i32(a,uint32(by)+12)
fE= *_i32(a,uint32(int32(uint32(bB)>>(uint(bA)%32))&l)+uint32(_consts[123]))
fF= *_i32(a,uint32(int32(uint32(bD)>>(uint(bC)%32))&l)+uint32(_consts[124]))
fG= *_i32(a,uint32(int32(uint32(bF)>>(uint(bE)%32))&l)+uint32(_consts[125]))
fH= *_i32(a,uint32(bz&bG<<(uint(bH)%32))+uint32(_consts[126]))
*_i32(a,uint32(bw)+12)=fD^(fE^(fF^(fG^fH)))
hm= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+440)=hm
hn= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+432)=hn
ho= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+48)=ho
hp= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+56)=hp
hq= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+32)=hq
hr= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+40)=hr
bI=b+496
bJ=b+48
bK=b+32
fI= *_i32(a,uint32(bK))
bL= *_i32(a,uint32(bJ)+12)
bM=22
n=1020
fJ= *_i32(a,uint32(int32(uint32(bL)>>(uint(bM)%32))&n)+uint32(_consts[123]))
bN= *_i32(a,uint32(bJ)+8)
bO=14
fK= *_i32(a,uint32(int32(uint32(bN)>>(uint(bO)%32))&n)+uint32(_consts[124]))
bP= *_i32(a,uint32(bJ)+4)
bQ=6
fL= *_i32(a,uint32(int32(uint32(bP)>>(uint(bQ)%32))&n)+uint32(_consts[125]))
bR= *_i32(a,uint32(bJ))
bS=255
bT=2
fM= *_i32(a,uint32(bR&bS<<(uint(bT)%32))+uint32(_consts[126]))
*_i32(a,uint32(bI))=fI^(fJ^(fK^(fL^fM)))
fN= *_i32(a,uint32(bK)+4)
fO= *_i32(a,uint32(int32(uint32(bR)>>(uint(bM)%32))&n)+uint32(_consts[123]))
fP= *_i32(a,uint32(int32(uint32(bL)>>(uint(bO)%32))&n)+uint32(_consts[124]))
fQ= *_i32(a,uint32(int32(uint32(bN)>>(uint(bQ)%32))&n)+uint32(_consts[125]))
fR= *_i32(a,uint32(bP&bS<<(uint(bT)%32))+uint32(_consts[126]))
*_i32(a,uint32(bI)+4)=fN^(fO^(fP^(fQ^fR)))
fS= *_i32(a,uint32(bK)+8)
fT= *_i32(a,uint32(int32(uint32(bP)>>(uint(bM)%32))&n)+uint32(_consts[123]))
fU= *_i32(a,uint32(int32(uint32(bR)>>(uint(bO)%32))&n)+uint32(_consts[124]))
fV= *_i32(a,uint32(int32(uint32(bL)>>(uint(bQ)%32))&n)+uint32(_consts[125]))
fW= *_i32(a,uint32(bN&bS<<(uint(bT)%32))+uint32(_consts[126]))
*_i32(a,uint32(bI)+8)=fS^(fT^(fU^(fV^fW)))
fX= *_i32(a,uint32(bK)+12)
fY= *_i32(a,uint32(int32(uint32(bN)>>(uint(bM)%32))&n)+uint32(_consts[123]))
fZ= *_i32(a,uint32(int32(uint32(bP)>>(uint(bO)%32))&n)+uint32(_consts[124]))
f0= *_i32(a,uint32(int32(uint32(bR)>>(uint(bQ)%32))&n)+uint32(_consts[125]))
f1= *_i32(a,uint32(bL&bS<<(uint(bT)%32))+uint32(_consts[126]))
*_i32(a,uint32(bI)+12)=fX^(fY^(fZ^(f0^f1)))
hs= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+424)=hs
ht= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+416)=ht
hu= *_i64(a,uint32(b)+512)
*_i64(a,uint32(b)+16)=hu
hv= *_i64(a,uint32(b)+520)
*_i64(a,uint32(b)+24)=hv
hw= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b))=hw
hx= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+8)=hx
bU=b+496
bV=b+16
f2= *_i32(a,uint32(b))
bW= *_i32(a,uint32(bV)+12)
bX=22
o=1020
f3= *_i32(a,uint32(int32(uint32(bW)>>(uint(bX)%32))&o)+uint32(_consts[123]))
bY= *_i32(a,uint32(bV)+8)
bZ=14
f4= *_i32(a,uint32(int32(uint32(bY)>>(uint(bZ)%32))&o)+uint32(_consts[124]))
b0= *_i32(a,uint32(bV)+4)
b1=6
f5= *_i32(a,uint32(int32(uint32(b0)>>(uint(b1)%32))&o)+uint32(_consts[125]))
b2= *_i32(a,uint32(bV))
b3=255
b4=2
f6= *_i32(a,uint32(b2&b3<<(uint(b4)%32))+uint32(_consts[126]))
*_i32(a,uint32(bU))=f2^(f3^(f4^(f5^f6)))
f7= *_i32(a,uint32(b)+4)
f8= *_i32(a,uint32(int32(uint32(b2)>>(uint(bX)%32))&o)+uint32(_consts[123]))
f9= *_i32(a,uint32(int32(uint32(bW)>>(uint(bZ)%32))&o)+uint32(_consts[124]))
ga= *_i32(a,uint32(int32(uint32(bY)>>(uint(b1)%32))&o)+uint32(_consts[125]))
gb= *_i32(a,uint32(b0&b3<<(uint(b4)%32))+uint32(_consts[126]))
*_i32(a,uint32(bU)+4)=f7^(f8^(f9^(ga^gb)))
gc= *_i32(a,uint32(b)+8)
gd= *_i32(a,uint32(int32(uint32(b0)>>(uint(bX)%32))&o)+uint32(_consts[123]))
ge= *_i32(a,uint32(int32(uint32(b2)>>(uint(bZ)%32))&o)+uint32(_consts[124]))
gf= *_i32(a,uint32(int32(uint32(bW)>>(uint(b1)%32))&o)+uint32(_consts[125]))
gg= *_i32(a,uint32(bY&b3<<(uint(b4)%32))+uint32(_consts[126]))
*_i32(a,uint32(bU)+8)=gc^(gd^(ge^(gf^gg)))
gh= *_i32(a,uint32(b)+12)
gi= *_i32(a,uint32(int32(uint32(bY)>>(uint(bX)%32))&o)+uint32(_consts[123]))
gj= *_i32(a,uint32(int32(uint32(b0)>>(uint(bZ)%32))&o)+uint32(_consts[124]))
gk= *_i32(a,uint32(int32(uint32(b2)>>(uint(b1)%32))&o)+uint32(_consts[125]))
gl= *_i32(a,uint32(bW&b3<<(uint(b4)%32))+uint32(_consts[126]))
*_i32(a,uint32(bU)+12)=gh^(gi^(gj^(gk^gl)))
gm= *_i32(a,uint32(b)+508)
*_i32(a,uint32(b)+412)=ep^gm
gn= *_i32(a,uint32(b)+504)
*_i32(a,uint32(b)+408)=eo^gn
gp= *_i32(a,uint32(b)+500)
*_i32(a,uint32(b)+404)=en^gp
gq= *_i32(a,uint32(b)+496)
*_i32(a,uint32(b)+400)=em^gq
}else{}
cc=0
if 16<=uint32(l4){w=cc
for{Fn36883(m,l0+w,l3+w,b+400)
a=m.M
cd=w+16
if uint32(w+32)<=uint32(l4){w=cd
continue
}
break
break
}
b5=cd
}else{b5=cc
}
p=l4&15
if p==0{}else{ce=16-p
if ce!=0{base.MemoryFill(m,b+384|p,int32(0),ce)
}else{}
b6=0
gr=base.B2i32(p==b6)
if gr==b6{base.MemoryCopy(m,b+384,l3+b5,p)
}else{}
Fn36883(m,b+512,b+384,b+400)
a=m.M
if p==b6{}else{base.MemoryCopy(m,l0+b5,b+512,p)
}
}
Fn36884(m,l1,l2,base.I64_extend_i32_u(l6),base.I64_extend_i32_u(l4),b+400)
a=m.M
m.G0=b+528
return 0
}
func Fn36979(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,r,bs,s,t,bt,u,v,bu,w,x,bv,y,z,bw,A int32
var B,bx,C,D,by,E,F,bz,G,H,bA,I,J,bB,K,L int32
var bC,N,O,bD,P,Q,bE,R,S,bF,T,U,bG,V,W,bH int32
var X,Y,bI,bJ,Z,aa,ab,bK,ac,ad,bL,ae,af,ag,ah,ai int32
var aj,ak,al,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var bZ,b0,b1,b2,b3,e,b4,b5,f,g,h,i,j,k,l,n int32
var c,o,p,am,q,b6,an,b7,ao,b8,ap,b9,aq,ca,ar,cb int32
var as,cc,at,cd,au,ce,av,cf,aw,ax,ay,az,aA,aB,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT int32
var aU,aV,aW,aX,aY,aZ,b,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo int32
var bp,bq,br int32
d=40
r=l1+d
bs= *_i32(a,uint32(r))
s=4
t=l1+s
bt= *_i32(a,uint32(t))
u=44
v=l1+u
bu= *_i32(a,uint32(v))
w=8
x=l1+w
bv= *_i32(a,uint32(x))
y=48
z=l1+y
bw= *_i32(a,uint32(z))
A=12
B=l1+A
bx= *_i32(a,uint32(B))
C=52
D=l1+C
by= *_i32(a,uint32(D))
E=16
F=l1+E
bz= *_i32(a,uint32(F))
G=56
H=l1+G
bA= *_i32(a,uint32(H))
I=20
J=l1+I
bB= *_i32(a,uint32(J))
K=60
L=l1+K
bC= *_i32(a,uint32(L))
N=24
O=l1+N
bD= *_i32(a,uint32(O))
P= -64
Q=l1-P
bE= *_i32(a,uint32(Q))
R=28
S=l1+R
bF= *_i32(a,uint32(S))
T=68
U=l1+T
bG= *_i32(a,uint32(U))
V=32
W=l1+V
bH= *_i32(a,uint32(W))
X=72
Y=l1+X
bI= *_i32(a,uint32(Y))
bJ= *_i32(a,uint32(l1))
Z=36
aa=l0+Z
ab=l1+Z
bK= *_i32(a,uint32(ab))
ac=76
ad=l1+ac
bL= *_i32(a,uint32(ad))
*_i32(a,uint32(aa))=bK+bL
ae=l0+V
*_i32(a,uint32(ae))=bH+bI
af=l0+R
*_i32(a,uint32(af))=bF+bG
ag=l0+N
*_i32(a,uint32(ag))=bD+bE
ah=l0+I
*_i32(a,uint32(ah))=bB+bC
ai=l0+E
*_i32(a,uint32(ai))=bz+bA
aj=l0+A
*_i32(a,uint32(aj))=by+bx
ak=l0+w
*_i32(a,uint32(ak))=bv+bw
al=l0+s
*_i32(a,uint32(al))=bt+bu
*_i32(a,uint32(l0))=bs+bJ
bM= *_i32(a,uint32(r))
bN= *_i32(a,uint32(t))
bO= *_i32(a,uint32(v))
bP= *_i32(a,uint32(x))
bQ= *_i32(a,uint32(z))
bR= *_i32(a,uint32(B))
bS= *_i32(a,uint32(D))
bT= *_i32(a,uint32(F))
bU= *_i32(a,uint32(H))
bV= *_i32(a,uint32(J))
bW= *_i32(a,uint32(L))
bX= *_i32(a,uint32(O))
bY= *_i32(a,uint32(Q))
bZ= *_i32(a,uint32(S))
b0= *_i32(a,uint32(U))
b1= *_i32(a,uint32(W))
b2= *_i32(a,uint32(Y))
b3= *_i32(a,uint32(l1))
e=l0+ac
b4= *_i32(a,uint32(ad))
b5= *_i32(a,uint32(ab))
*_i32(a,uint32(e))=b4-b5
f=l0+X
*_i32(a,uint32(f))=b2-b1
g=l0+T
*_i32(a,uint32(g))=b0-bZ
h=l0-P
*_i32(a,uint32(h))=bY-bX
i=l0+K
*_i32(a,uint32(i))=bW-bV
j=l0+G
*_i32(a,uint32(j))=bU-bT
k=l0+C
*_i32(a,uint32(k))=bS-bR
l=l0+y
*_i32(a,uint32(l))=bQ-bP
n=l0+u
*_i32(a,uint32(n))=bO-bN
c=l0+d
*_i32(a,uint32(c))=bM-b3
o=80
p=l0+o
Fn36970(m,p,l0,l2)
a=m.M
Fn36970(m,c,c,l2+d)
a=m.M
am=120
q=l0+am
Fn36970(m,q,l2+o,l1+am)
a=m.M
b6= *_i32(a,uint32(l1+o))
an=84
b7= *_i32(a,uint32(l1+an))
ao=88
b8= *_i32(a,uint32(l1+ao))
ap=92
b9= *_i32(a,uint32(l1+ap))
aq=96
ca= *_i32(a,uint32(l1+aq))
ar=100
cb= *_i32(a,uint32(l1+ar))
as=104
cc= *_i32(a,uint32(l1+as))
at=108
cd= *_i32(a,uint32(l1+at))
au=112
ce= *_i32(a,uint32(l1+au))
av=116
cf= *_i32(a,uint32(l1+av))
aw= *_i32(a,uint32(c))
ax= *_i32(a,uint32(p))
ay= *_i32(a,uint32(n))
az=l0+an
aA= *_i32(a,uint32(az))
aB= *_i32(a,uint32(l))
aC=l0+ao
aD= *_i32(a,uint32(aC))
aE= *_i32(a,uint32(k))
aF=l0+ap
aG= *_i32(a,uint32(aF))
aH= *_i32(a,uint32(j))
aI=l0+aq
aJ= *_i32(a,uint32(aI))
aK= *_i32(a,uint32(i))
aL=l0+ar
aM= *_i32(a,uint32(aL))
aN= *_i32(a,uint32(h))
aO=l0+as
aP= *_i32(a,uint32(aO))
aQ= *_i32(a,uint32(g))
aR=l0+at
aS= *_i32(a,uint32(aR))
aT= *_i32(a,uint32(f))
aU=l0+au
aV= *_i32(a,uint32(aU))
aW= *_i32(a,uint32(e))
aX=l0+av
aY= *_i32(a,uint32(aX))
*_i32(a,uint32(e))=aW+aY
*_i32(a,uint32(f))=aT+aV
*_i32(a,uint32(g))=aQ+aS
*_i32(a,uint32(h))=aN+aP
*_i32(a,uint32(i))=aK+aM
*_i32(a,uint32(j))=aH+aJ
*_i32(a,uint32(k))=aE+aG
*_i32(a,uint32(l))=aB+aD
*_i32(a,uint32(n))=ay+aA
*_i32(a,uint32(c))=aw+ax
*_i32(a,uint32(aa))=aY-aW
*_i32(a,uint32(ae))=aV-aT
*_i32(a,uint32(af))=aS-aQ
*_i32(a,uint32(ag))=aP-aN
*_i32(a,uint32(ah))=aM-aK
*_i32(a,uint32(ai))=aJ-aH
*_i32(a,uint32(aj))=aG-aE
*_i32(a,uint32(ak))=aD-aB
*_i32(a,uint32(al))=aA-ay
*_i32(a,uint32(l0))=ax-aw
aZ=l0+156
b=1
a0=cf<<(uint(b)%32)
a1= *_i32(a,uint32(aZ))
*_i32(a,uint32(aZ))=a0-a1
a2=l0+152
a3=ce<<(uint(b)%32)
a4= *_i32(a,uint32(a2))
*_i32(a,uint32(a2))=a3-a4
a5=l0+148
a6=cd<<(uint(b)%32)
a7= *_i32(a,uint32(a5))
*_i32(a,uint32(a5))=a6-a7
a8=l0+144
a9=cc<<(uint(b)%32)
ba= *_i32(a,uint32(a8))
*_i32(a,uint32(a8))=a9-ba
bb=l0+140
bc=cb<<(uint(b)%32)
bd= *_i32(a,uint32(bb))
*_i32(a,uint32(bb))=bc-bd
be=l0+136
bf=ca<<(uint(b)%32)
bg= *_i32(a,uint32(be))
*_i32(a,uint32(be))=bf-bg
bh=l0+132
bi=b9<<(uint(b)%32)
bj= *_i32(a,uint32(bh))
*_i32(a,uint32(bh))=bi-bj
bk=l0+128
bl=b8<<(uint(b)%32)
bm= *_i32(a,uint32(bk))
*_i32(a,uint32(bk))=bl-bm
bn=l0+124
bo=b7<<(uint(b)%32)
bp= *_i32(a,uint32(bn))
*_i32(a,uint32(bn))=bo-bp
bq=b6<<(uint(b)%32)
br= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bq-br
*_i32(a,uint32(aU))=a4+a3
*_i32(a,uint32(aR))=a7+a6
*_i32(a,uint32(aO))=ba+a9
*_i32(a,uint32(aL))=bd+bc
*_i32(a,uint32(aI))=bg+bf
*_i32(a,uint32(aF))=bj+bi
*_i32(a,uint32(aC))=bm+bl
*_i32(a,uint32(az))=bp+bo
*_i32(a,uint32(p))=bq+br
*_i32(a,uint32(aX))=a1+a0
return
}
func Fn37107(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bJ,bK,bL,b,ax,bM,s,bN,e,ay,n,az,d,bO,bP,f int32
var bQ,aA,aB,aC,E,F,aD,bR,aE,t,aF,G,H,aG,bS,aH int32
var u,bT,bU,bV,bW,bX,bY,bZ,b0,g,b1,aI,aJ,aK,I,J int32
var aL,b2,aM,v,aN,K,L,aO,b3,aP,w,b4,b5,b6,b7,b8 int32
var aQ,b9,ca,aR,cb,x,cc,cd,ce,cf,cg,ch,ci,aS,o,cj int32
var aT,ck,N,cl,p,aU,cm,aV,O,cn,c,P,Q,co,aW,aX int32
var aY,cp,cq,cr,cs,ct,y,cu,aZ,z,A,h,R,a0,cv,a1 int32
var a2,cw,cx,a3,S,cy,T,U,V,cz,a4,a5,a6,a7,W,k int32
var X,B,Y,C,Z,aa,a8,ab,cA,a9,cB,cC,ac,cD,ba,ad int32
var ae,af,ag,cE,cF,bb,bc,cG,cH,bd,ah,ai,aj,ak,cI,be int32
var bf,bg,bh,al,l,cJ,am,q,bi,cK,cL,cM,cN,an,cO,bj int32
var ao,bk,cP,bl,bm,cQ,bn,cR,bo,ap,aq,cS,ar,bp,cT,bq int32
var cU,br,bs,bt,bu,bv,as,at,r,D,au,bw,bx,cV,cW,av int32
var aw,by,cX,cY,bz,cZ,c0,bA,i int32
var j int64
var bB,bC,bD,bE,bF,bG,bH,bI float64
bJ=m.G0
bK=m.G4
if bJ-bK<65536{goto z
}
bL=m.G0
b=bL-288
m.G0=b
if l0==0{i=b
goto b
}
if l1==0{i=b
goto b
}
if uint32(l2-15)<4294967282{i=b
goto b
}
ax= *_i32(a,uint32(l1))
if ax==0{i=b
goto b
}
bM= *_i32(a,uint32(ax)+52)
if bM==0{i=b
goto b
}
s= *_i32(a,uint32(l0)+76)
if s==0{i=b
goto b
}
bN= *_i32(a,uint32(s))
if bN<2{i=b
goto b
}
e=0
ay=l2
A:n=l1+e
az= *_i32(a,uint32(n))
d= *_i32(a,uint32(az)+52)
bO= *_i32(a,uint32(d)+16)
if bO!=0{goto l
}
bP= *_i32(a,uint32(d)+20)
if bP==0{goto l
}
f=Fn37138(m,l0,az,8916780,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aA=b+160+e
aB=0
*_i32(a,uint32(aA))=aB
if f==aB{goto m
}
aC=8451051
if f==aC{goto B
}
if f==0{goto C
}
E=f
F=aC
D:aD=int32(*_u8(a,uint32(E)))
bR=int32(*_u8(a,uint32(F)))
if aD!=bR{goto E
}
aE=1
if aD!=0{E=E+aE
F=F+aE
goto D
}
t=1
g:if t!=0{goto n
}
aF=8680183
if f==aF{goto F
}
if f==0{goto G
}
G=f
H=aF
H:aG=int32(*_u8(a,uint32(G)))
bS=int32(*_u8(a,uint32(H)))
if aG!=bS{goto I
}
aH=1
if aG!=0{G=G+aH
H=H+aH
goto H
}
u=1
h:if u!=0{goto J
}
bT= *_i32(a,uint32(n))
*_i32(a,uint32(b)+16)=f
Fn37099(m,l0,0,bT,9739950,b+16)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
n:bV= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[bV].(func(*base.Module,int32))(m,f)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
m:bY= *_i32(a,uint32(d)+28)
if bY!=0{goto o
}
bZ= *_i32(a,uint32(d)+32)
if bZ==0{goto o
}
b0= *_i32(a,uint32(n))
g=Fn37138(m,l0,b0,8671881,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aI=b+96+e
aJ=0
*_i32(a,uint32(aI))=aJ
if g==aJ{goto p
}
aK=8858819
if g==aK{goto K
}
if g==0{goto L
}
I=g
J=aK
M:aL=int32(*_u8(a,uint32(I)))
b2=int32(*_u8(a,uint32(J)))
if aL!=b2{goto N
}
aM=1
if aL!=0{I=I+aM
J=J+aM
goto M
}
v=1
i:if v!=0{goto q
}
aN=8858797
if g==aN{goto O
}
if g==0{goto P
}
K=g
L=aN
Q:aO=int32(*_u8(a,uint32(K)))
b3=int32(*_u8(a,uint32(L)))
if aO!=b3{goto R
}
aP=1
if aO!=0{K=K+aP
L=L+aP
goto Q
}
w=1
j:if w!=0{goto S
}
b4= *_i32(a,uint32(n))
*_i32(a,uint32(b))=g
Fn37099(m,l0,0,b4,9743153,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
q:b6= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[b6].(func(*base.Module,int32))(m,g)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
p:aQ= *_i32(a,uint32(d)+40)
if aQ==0{goto T
}
x=aQ
U:cc= *_i32(a,uint32(d)+52)
cd= *_i32(a,uint32(l0)+284)
ce=m.T0[cd].(func(*base.Module,int32,int32)int32)(m,x,cc)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(b+32+e))=ce
cg= *_i32(a,uint32(d)+40)
if x==cg{goto r
}
ch= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[ch].(func(*base.Module,int32))(m,x)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
r:aS=ay-1
if aS!=0{e=e+4
ay=aS
goto A
}
o= *_i32(a,uint32(s))
cj= *_i32(a,uint32(l1))
aT= *_i32(a,uint32(b)+160)
ck= *_i32(a,uint32(b)+32)
N=Fn37106(m,l0,cj,aT,ck)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
j=0
*_i64(a,uint32(b)+228)=j
*_i32(a,uint32(b)+224)=N
*_i64(a,uint32(b)+236)=j
*_i64(a,uint32(b)+244)=j
*_i64(a,uint32(b)+252)=j
*_i64(a,uint32(b)+260)=j
*_i64(a,uint32(b)+268)=j
*_i64(a,uint32(b)+276)=j
if N==0{as=l0
at=l2
r=b
D=o
goto s
}
if o<2{as=l0
at=l2
r=b
D=o
goto s
}
p=4
aU=1
cm= *_i32(a,uint32(b)+96)
aV=l0
O=l2
cn=b
c=int32(uint32(o)>>(uint(aU)%32))
P=o
Q=N
co=s
aW=l1+p
aX=l2-aU
aY=b+224|p
cp=aT
cq=b+96|p
cr=b+32|p
cs=b+160|p
ct=cm
V:if c<P{goto W
}
X:bv=int32(uint32(c)>>1)
if bv!=0{c=bv
goto V
}
as=aV
at=O
r=cn
D=P
s:au=0
Y:bw=au<<2
bx= *_i32(a,uint32(bw+(r+32)))
if bx!=0{goto Z
}
aa:av= *_i32(a,uint32(r+224+bw))
if av!=0{goto ab
}
ac:bA=au+1
if bA!=at{au=bA
goto Y
}
i=r
b:m.G0=i+288
return
z:base.Wasm_trap_unreachable()
for{}
l:bX= *_i32(a,uint32(d)+24)
*_i32(a,uint32(b+160+e))=bX
goto m
a:return
B:t=1
goto g
C:t=0
goto g
E:t=0
goto g
F:u=1
goto h
G:u=0
goto h
I:u=0
goto h
J: *_i32(a,uint32(aA))=1
goto n
o:b8= *_i32(a,uint32(d)+36)
*_i32(a,uint32(b+96+e))=b8
goto p
K:v=1
goto i
L:v=0
goto i
N:v=0
goto i
O:w=1
goto j
P:w=0
goto j
R:w=0
goto j
S: *_i32(a,uint32(aI))=1
goto q
t: *_i32(a,uint32(b+32+e))=0
goto r
T:b9= *_i32(a,uint32(d)+44)
if b9==0{goto t
}
ca= *_i32(a,uint32(n))
aR=Fn37138(m,l0,ca,8859716,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aR==0{goto t
}
x=aR
goto U
W:y=c
ad:cu= *_i32(a,uint32(Q+y<<2))
if cu==0{goto c
}
aZ=y-c
if aZ<0{goto c
}
z=aZ
ae:A=z<<2
h=Q+A
R= *_i32(a,uint32(h))
if R==0{goto u
}
if cp!=0{goto af
}
S= *_i32(a,uint32(R)+24)
cy= *_i32(a,uint32(h+c<<2))
T= *_i32(a,uint32(cy)+24)
if S!=T{goto ag
}
ah:a7=0
ai:W=a7
v:k=W
d:if ct!=0{goto aj
}
X=k
ak:if X!=0{an=X
goto w
}
if O<2{goto e
}
B=cs
Y=aW
C=aY
Z=cq
aa=cr
a8=aX
al:ab= *_i32(a,uint32(Y))
if ab==0{goto e
}
cA= *_i32(a,uint32(ab)+52)
if cA==0{goto e
}
a9= *_i32(a,uint32(C))
if a9==0{goto am
}
ba=a9
an:ad=ba+A
ae=ad+c<<2
af= *_i32(a,uint32(ae))
ag= *_i32(a,uint32(ad))
if ag==0{goto ao
}
if af==0{goto c
}
cE= *_i32(a,uint32(B))
if cE!=0{goto ap
}
ah= *_i32(a,uint32(ag)+24)
ai= *_i32(a,uint32(af)+24)
if ah!=ai{goto aq
}
ar:bh=0
as:al=bh
x:l=al
f:cJ= *_i32(a,uint32(Z))
if cJ!=0{goto at
}
am=l
au:if am!=0{an=am
goto w
}
av:q=4
bi=a8-1
if bi!=0{B=B+q
Y=Y+q
C=C+q
Z=Z+q
aa=aa+q
a8=bi
goto al
}
e:cK= *_i32(a,uint32(h))
cL= *_i32(a,uint32(cK)+32)
cM= *_i32(a,uint32(h+c<<2))
cN= *_i32(a,uint32(cM)+32)
an=base.B2i32(cN<cL)
w:if an<=0{goto c
}
u:cO= *_i32(a,uint32(h))
bj=2
ao=(c+z)<<(uint(bj)%32)
bk=Q+ao
cP= *_i32(a,uint32(bk))
*_i32(a,uint32(h))=cP
bl= *_i32(a,uint32(co)+8)
bm=bl+A
cQ= *_i32(a,uint32(bm))
bn=bl+ao
cR= *_i32(a,uint32(bn))
*_i32(a,uint32(bm))=cR
*_i32(a,uint32(bk))=cO
*_i32(a,uint32(bn))=cQ
if O<bj{goto k
}
bo=aX
ap=aW
aq=aY
aw:cS= *_i32(a,uint32(ap))
if cS==0{goto k
}
ar= *_i32(a,uint32(aq))
if ar==0{goto k
}
bp=ar+A
cT= *_i32(a,uint32(bp))
bq=ar+ao
cU= *_i32(a,uint32(bq))
*_i32(a,uint32(bp))=cU
*_i32(a,uint32(bq))=cT
br=4
bs=bo-1
if bs!=0{bo=bs
ap=ap+br
aq=aq+br
goto aw
}
k:bt=z-c
if 0<=bt{z=bt
goto ae
}
c:bu=y+1
if bu!=P{y=bu
goto ad
}
goto X
af:bB= *_f64(a,uint32(R)+16)
a0=h+c<<2
cv= *_i32(a,uint32(a0))
bC= *_f64(a,uint32(cv)+16)
a1=base.F64_ne(bC,bC)
if a1!=0{goto ax
}
a2= -1
ay:if base.F64_ne(bB,bB)!=0{k=a2
goto d
}
if a1!=0{k=1
goto d
}
cw= *_i32(a,uint32(h))
bD= *_f64(a,uint32(cw)+16)
cx= *_i32(a,uint32(a0))
bE= *_f64(a,uint32(cx)+16)
if base.F64_eq(bD,bE)!=0{k=0
goto d
}
if base.F64_gt(bD,bE)!=0{goto az
}
a3= -1
aA:k=a3
goto d
ax:a2=0
goto ay
az:a3=1
goto aA
ag:if S==0{goto aB
}
if T==0{goto aC
}
U=S
V=T
aD:cz=int32(*_u8(a,uint32(U)))
a4=int32(*_u8(a,uint32(V)))
a5=cz-a4
if a5!=0{a7=a5
goto ai
}
a6=1
if a4!=0{U=U+a6
V=V+a6
goto aD
}
goto ah
aB:W= -1
goto v
aC:W=1
goto v
aj:X=0-k
goto ak
am:cB= *_i32(a,uint32(B))
cC= *_i32(a,uint32(aa))
ac=Fn37106(m,aV,ab,cB,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(C))=ac
if ac==0{goto e
}
ba=ac
goto an
ao:if af==0{goto av
}
goto u
ap:bF= *_f64(a,uint32(ag)+16)
cF= *_i32(a,uint32(ae))
bG= *_f64(a,uint32(cF)+16)
bb=base.F64_ne(bG,bG)
if bb!=0{goto aE
}
bc= -1
aF:if base.F64_ne(bF,bF)!=0{l=bc
goto f
}
if bb!=0{l=1
goto f
}
cG= *_i32(a,uint32(ad))
bH= *_f64(a,uint32(cG)+16)
cH= *_i32(a,uint32(ae))
bI= *_f64(a,uint32(cH)+16)
if base.F64_eq(bH,bI)!=0{l=0
goto f
}
if base.F64_gt(bH,bI)!=0{goto aG
}
bd= -1
aH:l=bd
goto f
aE:bc=0
goto aF
aG:bd=1
goto aH
aq:if ah==0{goto aI
}
if ai==0{goto aJ
}
aj=ah
ak=ai
aK:cI=int32(*_u8(a,uint32(aj)))
be=int32(*_u8(a,uint32(ak)))
bf=cI-be
if bf!=0{bh=bf
goto as
}
bg=1
if be!=0{aj=aj+bg
ak=ak+bg
goto aK
}
goto ar
aI:al= -1
goto x
aJ:al=1
goto x
at:am=0-l
goto au
Z:cV= *_i32(a,uint32(as)+288)
m.T0[cV].(func(*base.Module,int32))(m,bx)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto aa
ab:if 0<D{goto aL
}
y:cZ= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cZ].(func(*base.Module,int32))(m,av)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto ac
aL:aw=av
by=D
aM:cX= *_i32(a,uint32(aw))
Fn16142(m,cX)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bz=by-1
if bz!=0{aw=aw+4
by=bz
goto aM
}
goto y
goto y
}
func Fn37301(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,bx,by,bz,b,av,bA,aw,bB,ax,bC,bD,bE,B,h,bF int32
var ay,bG,bH,bI,N,bJ,az,bK,j,d,bL,n,bM,bN,aA,aB int32
var aC,aD,bO,bP,C,bQ,bR,O,aE,aF,e,l,r,P,o,bS int32
var bT,bU,Q,bV,R,aG,aH,aI,S,bW,aJ,bX,bY,T,bZ,aK int32
var U,aL,aM,aN,aO,V,W,f,D,p,b0,b1,b2,X,b3,Y int32
var aP,aQ,aR,Z,b4,b5,b6,E,b7,aS,aT,aU,aV,aW,aX,aa int32
var aY,ab,aZ,s,b8,a0,ac,g,b9,ca,cb,a1,c,k,ad,ae int32
var F,af,t,G,cc,H,cd,ag,ah,ai,aj,ce,a2,a3,ak,a4 int32
var al,cf,u,v,a5,a6,cg,ch,ci,cj,ck,cl,cm,am,a7,an int32
var I,J,ao,ap,K,cn,a8,a9,w,ba,bb,bc,bd,be,bf,co int32
var cp,aq,bg,cq,cr,cs,ct,cu,bh,x,y,cv,cw,cx,cy,cz int32
var bi,cA,bj,cB,cC,i,bk,bl,bm,q,bn,cD,cE,cF,cG,cH int32
var cI,cJ,cK,cL,cM,cN,cO,ar,bo,as,bp,cP,cQ,cR,bq,br int32
var L,bs,bt,cS,cT,bu,cU,cV,at,bv,bw,cW,cX,cY,cZ,c0 int32
var c1,c2,c3,c4,c5,z,c6,c7,c8,c9,A int32
au=0
bx=m.G0
by=m.G4
if bx-by<65536{goto u
}
bz=m.G0
b=bz-16
m.G0=b
av=0
*_i32(a,uint32(b)+4)=av
*_i32(a,uint32(b))=av
if l1!=3{goto v
}
aw= *_i32(a,uint32(l0)+16)
if aw==0{goto w
}
bB= *_i32(a,uint32(aw))
switch bB-1{case 0,8:goto x
default:}
w:ax=Fn16150(m,l0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b))=ax
B=ax
h=0
y:bF= *_i32(a,uint32(l0)+8)
if bF!=0{A=b
goto b
}
ay= *_i32(a,uint32(l0)+16)
if ay==0{goto z
}
bG= *_i32(a,uint32(ay))
switch bG-1{case 0,8:goto A
default:}
z:bH=Fn16150(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(b)+4)=bH
j=au
d=1
l:bL= *_i32(a,uint32(l0)+8)
if bL!=0{z=b
goto m
}
n=Fn16150(m,l0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l0)+8)
if bN==0{goto B
}
C:if j!=0{goto D
}
c3= *_i32(a,uint32(b)+4)
c4= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[c4].(func(*base.Module,int32))(m,c3)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
z=b
m:if h!=0{goto E
}
c7= *_i32(a,uint32(z))
c8= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[c8].(func(*base.Module,int32))(m,c7)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
A=z
b:m.G0=A+16
return
u:base.Wasm_trap_unreachable()
for{}
v:Fn16139(m,l0,12)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if l0==0{A=b
goto b
}
*_i32(a,uint32(l0)+8)=12
A=b
goto b
a:return
x:bD=Fn16153(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
B=0
h=bD
goto y
A:N=Fn16153(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if N!=0{bK= *_i32(a,uint32(N))
j=N
d=bK
goto l
}
az=0
j=az
d=az
goto l
B:if d<=0{goto F
}
if d==1{goto G
}
bP= *(*int32)(unsafe.Add(a,_consts[88]))
C=m.T0[bP].(func(*base.Module,int32)int32)(m,d<<4)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if C==0{goto H
}
O=d<<2
aE=C+O
aF=aE+O
e=aE
l=C
r=aF
P=C
o=aF+O
I:if j==0{goto J
}
bT= *_i32(a,uint32(j)+8)
bU= *_i32(a,uint32(bT))
Q=Fn15408(m,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(l))=Q
if Q==0{goto c
}
R=Q
K:if R==0{goto L
}
aG=Fn37997(m,R)
a=m.M
aH=0
if aH<aG{goto M
}
aI=aH
N:S=aI
O: *_i32(a,uint32(r))=S
if h!=0{goto P
}
*_i32(a,uint32(e))=B
aK=0
if B==aK{V=aK
goto n
}
U=B
Q:if U==0{goto R
}
aL=Fn37997(m,U)
a=m.M
aM=0
if aM<aL{goto S
}
aN=aM
T:aO=aN
U:V=aO
n:if S!=0{goto V
}
W=0
W: *_i32(a,uint32(o))=V
if d!=1{goto X
}
s=W
Y:if 0<=s{goto Z
}
ac=s
aa:g=Fn15087(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if g==0{goto ab
}
cb=int32(*_u8(a,uint32(n)))
if cb==0{goto e
}
a1=ac<<2
c=n
k=n
ac:ad=0
ae=l
F=r
af=ad
t=ad
G=ad
ad:cc=int32(*_u8(a,uint32(c)))
H= *_i32(a,uint32(ae))
cd=int32(*_u8(a,uint32(H)))
if cc!=cd{u=t
v=G
goto f
}
ag= *_i32(a,uint32(F))
if ag<=t{u=t
v=G
goto f
}
if c==H{goto g
}
if ag<=0{goto g
}
if c==0{goto ae
}
if H==0{goto af
}
ah=c
ai=H
aj=ag-1
ag:ce=int32(*_u8(a,uint32(ah)))
a2=int32(*_u8(a,uint32(ai)))
a3=ce-a2
if a3!=0{a4=a3
goto ah
}
if aj==0{goto g
}
ak=1
if a2!=0{ah=ah+ak
ai=ai+ak
aj=aj-ak
goto ag
}
g:a4=0
ah:al=a4
o:if al!=0{u=t
v=G
goto f
}
cf= *_i32(a,uint32(F))
u=cf
v=af
f:a5=4
a6=af+1
if d!=a6{ae=ae+a5
F=F+a5
af=a6
t=u
G=v
goto ad
}
if u==0{goto ai
}
if uint32(k)<uint32(c){goto aj
}
ak:aq=v<<2
bg= *_i32(a,uint32(o+aq))
if bg==0{goto p
}
cq= *_i32(a,uint32(aq+e))
cr=Fn15091(m,g,cq,bg)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr==0{goto p
}
al:Fn16139(m,l0,15)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
h:Fn15092(m,g)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
i=d
d:if j==0{goto q
}
bk=3
bl=i&bk
bm=0
if uint32(bk)<=uint32(i-1){goto am
}
bo=bm
an:as=l+bo<<2
bp=bl
ao:cP= *_i32(a,uint32(as))
cQ= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cQ].(func(*base.Module,int32))(m,cP)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
bq=bp-1
if bq!=0{as=as+4
bp=bq
goto ao
}
q:if h==0{goto c
}
br=0
if i!=1{goto ap
}
bv=br
aq:bw= *_i32(a,uint32(e+bv<<2))
if bw==0{goto c
}
cW= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cW].(func(*base.Module,int32))(m,bw)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
c:if P==0{goto i
}
cY= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cY].(func(*base.Module,int32))(m,P)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
i:c0= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[c0].(func(*base.Module,int32))(m,n)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto C
F:if n==0{goto ar
}
aA=Fn37997(m,n)
a=m.M
aB=0
if aB<aA{goto as
}
aC=aB
at:aD=aC
au:Fn37302(m,l0,n,aD)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto i
ar:aD=0
goto au
as:aC=aA
goto at
G:e=b
l=b+4
r=b+12
P=au
o=b+8
goto I
H:Fn16139(m,l0,15)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
goto i
J:bS= *_i32(a,uint32(l))
R=bS
goto K
L:S=0
goto O
M:aI=aG
goto N
P:bW= *_i32(a,uint32(h))
if bW<=0{goto av
}
bX= *_i32(a,uint32(h)+8)
bY= *_i32(a,uint32(bX))
T=Fn15408(m,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(e))=T
if T!=0{U=T
goto Q
}
i=1
goto d
av:aJ=0
*_i32(a,uint32(e))=aJ
V=aJ
goto n
R:aO=0
goto U
S:aN=aL
goto T
V:W= -1
goto W
X:f=4
D=W
p=1
aw:if j==0{goto ax
}
b1= *_i32(a,uint32(j)+8)
b2= *_i32(a,uint32(b1+f))
X=Fn15408(m,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(f+l))=X
if X!=0{Y=X
goto r
}
i=p
goto d
ay:s=ab
goto Y
r:if Y==0{goto az
}
aP=Fn37997(m,Y)
a=m.M
aQ=0
if aQ<aP{goto aA
}
aR=aQ
aB:Z=aR
aC: *_i32(a,uint32(f+r))=Z
if h!=0{goto aD
}
aT=0
*_i32(a,uint32(f+e))=aT
aa=aT
s:if Z!=0{goto aE
}
aY=p
aF:if D<0{goto aG
}
ab=D
aH: *_i32(a,uint32(f+o))=aa
aZ=p+1
if d!=aZ{f=f+4
D=ab
p=aZ
goto aw
}
goto ay
ax:b0= *_i32(a,uint32(f+l))
Y=b0
goto r
az:Z=0
goto aC
aA:aR=aP
goto aB
aI:if E==0{goto aJ
}
aU=Fn37997(m,E)
a=m.M
aV=0
if aV<aU{goto aK
}
aW=aV
aL:aX=aW
aM:aa=aX
goto s
aD:b4= *_i32(a,uint32(h))
if!(p<b4){aS=0
*_i32(a,uint32(f+e))=aS
aa=aS
goto s
}
b5= *_i32(a,uint32(h)+8)
b6= *_i32(a,uint32(b5+f))
E=Fn15408(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(f+e))=E
if E!=0{goto aI
}
i=p+1
goto d
aJ:aX=0
goto aM
aK:aW=aU
goto aL
aE:aY=D
goto aF
aG:ab=aY
goto aH
Z:b8= *_i32(a,uint32(o+s<<2))
if b8!=0{goto aN
}
a0= -1
aO:ac=a0
goto aa
aN:a0=s
goto aO
ab:Fn16139(m,l0,15)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
i=d
goto d
e:if g==0{goto aP
}
cz= *_i32(a,uint32(g))
bi=cz
aQ:if g==0{goto aR
}
cA= *_i32(a,uint32(g)+4)
bj=cA
aS:Fn37302(m,l0,bi,bj)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto h
aT:if uint32(x)<=uint32(y){goto e
}
cw=Fn15091(m,g,y,x-y)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw==0{goto e
}
Fn16139(m,l0,15)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
goto h
ae:al= -1
goto o
af:al=1
goto o
t:cv=int32(*_u8(a,uint32(x)))
if cv!=0{c=x
k=y
goto ac
}
goto aT
ai:if ac<0{am=k
goto j
}
if uint32(c)<=uint32(k){am=k
goto j
}
cg=Fn15091(m,g,k,c-k)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg==0{goto aU
}
aV:Fn16139(m,l0,15)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
goto h
j:a7=0
if c==a7{bf=a7
goto aW
}
an=1
I=c
aX:J=int32(*_u8(a,uint32(I)))
if J==0{bb=I
goto aY
}
ao=I+1
if 0<=base.I32_extend8_s(J){w=ao
goto k
}
if J&64==0{w=ao
goto k
}
ap=J
K=ao
aZ:cn=int32(*_u8(a,uint32(K)))
if cn==0{w=K
goto k
}
a8=1
a9=K+a8
if ap&32!=0{ap=ap<<(uint(a8)%32)
K=a9
goto aZ
}
w=a9
k:ba=1
if ba<an{an=an-ba
I=w
goto aX
}
bb=w
aY:bc=bb-c
bd=0
if bd<bc{goto a0
}
be=bd
a1:bf=be
aW:x=bf+c
y=am
goto t
aU:ci= *_i32(a,uint32(a1+e))
cj= *_i32(a,uint32(o+a1))
ck=Fn15091(m,g,ci,cj)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck==0{am=c
goto j
}
goto aV
a0:be=bc
goto a1
p:cu= *_i32(a,uint32(aq+r))
bh=c+cu
x=bh
y=bh
goto t
aj:co=Fn15091(m,g,k,c-k)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co!=0{goto al
}
goto ak
aP:bi=0
goto aQ
aR:bj=0
goto aS
am:q=l
bn=bm
a2:cD= *_i32(a,uint32(q))
cE= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cE].(func(*base.Module,int32))(m,cD)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(q+4))
cH= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cH].(func(*base.Module,int32))(m,cG)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(q+8))
cK= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cK].(func(*base.Module,int32))(m,cJ)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(q+12))
cN= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cN].(func(*base.Module,int32))(m,cM)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
ar=bn+4
if i&-4!=ar{q=q+16
bn=ar
goto a2
}
if bl==0{goto q
}
bo=ar
goto an
ap:L=e
bs=br
a3:bt= *_i32(a,uint32(L))
if bt!=0{goto a4
}
a5:bu= *_i32(a,uint32(L+4))
if bu!=0{goto a6
}
a7:at=bs+2
if i&-2!=at{L=L+8
bs=at
goto a3
}
if i&1==0{goto c
}
bv=at
goto aq
a4:cS= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cS].(func(*base.Module,int32))(m,bt)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto a5
a6:cU= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[cU].(func(*base.Module,int32))(m,bu)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto a7
D:Fn16157(m,j)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
z=b
goto m
E:Fn16157(m,h)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
A=z
goto b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
