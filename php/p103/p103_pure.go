//go:build !arm64 && !amd64

package p103
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p102"
"unsafe"
)
func Fn976(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,d,n,e,o,p,q,r,s,t,u,v,w,x,y int32
var f,z,g,A,h,B,i,C,j,D,k,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,b int32
c=0
if l0<=1023{goto c
}
switch l0-1024{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
switch l0-2048{case 0,1:goto b
case 2:goto h
default:}
if l0!=1536{b=c
goto a
}
switch l1{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
default:b=c
}
a:return b
n:bi= *(*int32)(unsafe.Add(a,_consts[8]))
b=bi
goto a
m:bh= *(*int32)(unsafe.Add(a,_consts[9]))
return bh
l:bg= *(*int32)(unsafe.Add(a,_consts[4]))
return bg
k:bf= *(*int32)(unsafe.Add(a,_consts[10]))
return bf
j:be= *(*int32)(unsafe.Add(a,_consts[11]))
return be
i:bd= *(*int32)(unsafe.Add(a,_consts[7]))
return bd
f:switch l1{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
default:b=c
goto a
}
e:switch l1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:b=c
goto a
}
d:switch l1{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
default:b=c
goto a
}
A:switch l1{case 0:goto B
case 1:goto C
case 2:goto D
default:b=c
goto a
}
E:switch l1{case 0:goto F
case 1:goto G
case 2:goto H
default:b=c
goto a
}
I:switch l1{case 0:goto J
case 1:goto K
case 2:goto L
default:b=c
goto a
}
M:switch l1{case 0:goto N
case 1:goto O
case 2:goto P
default:b=c
goto a
}
Q:switch l1{case 0:goto R
case 1:goto S
case 2:goto T
default:b=c
goto a
}
U:switch l1{case 0:goto V
case 1:goto W
default:b=c
goto a
}
X:switch l1{case 0:goto Y
case 1:goto Z
default:b=c
goto a
}
aa:switch l1{case 0:goto ab
case 1:goto ac
default:b=c
goto a
}
ad:switch l1{case 0:goto ae
case 1:goto af
default:b=c
goto a
}
ag:switch l1{case 0:goto ah
case 1:goto ai
default:b=c
goto a
}
aj:switch l1{case 0:goto ak
case 1:goto al
default:b=c
goto a
}
am:switch l1{case 0:goto an
case 1:goto ao
default:b=c
goto a
}
ap:switch l1{case 0:goto aq
case 1:goto ar
default:b=c
goto a
}
as:switch l1{case 0:goto at
case 1:goto au
default:b=c
goto a
}
av:switch l1{case 0:goto aw
case 1:goto ax
case 2:goto ay
default:b=c
goto a
}
az:switch l1{case 0:goto aA
case 1:goto aB
case 2:goto aC
default:b=c
goto a
}
g:switch l1{case 0:goto aD
case 1:goto aE
case 2:goto aF
case 3:goto aG
default:b=c
goto a
}
aH:switch l1{case 0:goto aI
case 1:goto aJ
default:b=c
goto a
}
aK:switch l1{case 0:goto aL
case 1:goto aM
default:b=c
goto a
}
aN:switch l1{case 0:goto aO
case 1:goto aP
default:b=c
goto a
}
aQ:switch l1{case 0:goto aR
case 1:goto aS
default:b=c
goto a
}
aT:switch l1{case 0:goto aU
case 1:goto aV
default:b=c
goto a
}
aW:switch l1{case 0:goto aX
case 1:goto aY
default:b=c
goto a
}
aZ:switch l1{case 0:goto a0
case 1:goto a1
default:b=c
goto a
}
a2:switch l1{case 0:goto a3
case 1:goto a4
default:b=c
goto a
}
a5:switch l1{case 0:goto a6
case 1:goto a7
default:b=c
goto a
}
a8:switch l1{case 0:goto a9
case 1:goto ba
default:b=c
goto a
}
bb:switch l1{case 0:goto bc
case 1:goto bd
default:b=c
goto a
}
be:switch l1{case 0:goto bf
case 1:goto bg
default:b=c
goto a
}
bh:switch l1{case 0:goto bi
case 1:goto bj
default:b=c
goto a
}
bk:switch l1{case 0:goto bl
case 1:goto bm
default:b=c
goto a
}
bn:switch l1{case 0:goto bo
case 1:goto bp
case 2:goto bq
default:b=c
goto a
}
br:D= *(*int32)(unsafe.Add(a,_consts[12]))
if l1!=0{goto bs
}
k=D
bt:return k
bu:C= *(*int32)(unsafe.Add(a,_consts[13]))
if l1!=0{goto bv
}
j=C
bw:return j
bx:B= *(*int32)(unsafe.Add(a,_consts[14]))
if l1!=0{goto by
}
i=B
bz:return i
bA:A= *(*int32)(unsafe.Add(a,_consts[15]))
if l1!=0{goto bB
}
h=A
bC:return h
bD:z= *(*int32)(unsafe.Add(a,_consts[16]))
if l1!=0{goto bE
}
g=z
bF:return g
bG:y= *(*int32)(unsafe.Add(a,_consts[17]))
if l1!=0{goto bH
}
f=y
bI:return f
bJ:switch l1{case 0:goto bK
case 1:goto bL
case 2:goto bM
case 3:goto bN
case 4:goto bO
default:b=c
goto a
}
bP:switch l1{case 0:goto bQ
case 1:goto bR
case 2:goto bS
case 3:goto bT
case 4:goto bU
default:b=c
goto a
}
h:n= *(*int32)(unsafe.Add(a,_consts[7]))
if l1!=0{goto bV
}
e=n
bW:return e
b:l= *(*int32)(unsafe.Add(a,_consts[11]))
if l1!=0{goto bX
}
d=l
bY:return d
c:switch l0-68{case 0,1,2,4,5:goto bP
case 3:goto bJ
default:b=c
goto a
case 188,189,211:goto b
case 190,193,195,198,199,200,201,206,210,214,215,219,440,441:goto bG
case 196,202,203,204,205,208,209,212:goto bD
case 207:goto br
case 213:goto bA
case 216:goto bx
case 217,218:goto bu
case 444:goto bk
case 445,446:goto bh
case 447:goto be
case 448:goto bb
case 449:goto a8
case 450,451,452:goto a5
case 453:goto a2
case 458,461:goto aZ
case 459,478:goto aW
case 460:goto aT
case 464:goto aQ
case 465,467,468,469,479:goto aN
case 466:goto aK
case 470:goto aH
case 471:goto as
case 472:goto ap
case 473:goto am
case 474:goto aj
case 475:goto ag
case 476:goto ad
case 477:goto aa
case 480:goto X
case 481:goto U
case 700,701:goto Q
case 702:goto M
case 703:goto I
case 704:goto E
case 705:goto A
case 706:goto az
case 707:goto av
case 708:goto bn
}
bX:d=0
goto bY
bV:e=0
goto bW
bU:s= *(*int32)(unsafe.Add(a,_consts[4]))
return s
bT:r= *(*int32)(unsafe.Add(a,_consts[3]))
return r
bS:q= *(*int32)(unsafe.Add(a,_consts[2]))
return q
bR:p= *(*int32)(unsafe.Add(a,_consts[1]))
return p
bQ:o= *(*int32)(unsafe.Add(a,_consts[0]))
return o
bO:x= *(*int32)(unsafe.Add(a,_consts[7]))
return x
bN:w= *(*int32)(unsafe.Add(a,_consts[4]))
return w
bM:v= *(*int32)(unsafe.Add(a,_consts[2]))
return v
bL:u= *(*int32)(unsafe.Add(a,_consts[6]))
return u
bK:t= *(*int32)(unsafe.Add(a,_consts[5]))
return t
bH:f=0
goto bI
bE:g=0
goto bF
bB:h=0
goto bC
by:i=0
goto bz
bv:j=0
goto bw
bs:k=0
goto bt
bq:G= *(*int32)(unsafe.Add(a,_consts[7]))
return G
bp:F= *(*int32)(unsafe.Add(a,_consts[4]))
return F
bo:E= *(*int32)(unsafe.Add(a,_consts[18]))
return E
bm:I= *(*int32)(unsafe.Add(a,_consts[19]))
return I
bl:H= *(*int32)(unsafe.Add(a,_consts[17]))
return H
bj:K= *(*int32)(unsafe.Add(a,_consts[20]))
return K
bi:J= *(*int32)(unsafe.Add(a,_consts[17]))
return J
bg:N= *(*int32)(unsafe.Add(a,_consts[20]))
return N
bf:L= *(*int32)(unsafe.Add(a,_consts[12]))
return L
bd:P= *(*int32)(unsafe.Add(a,_consts[21]))
return P
bc:O= *(*int32)(unsafe.Add(a,_consts[17]))
return O
ba:R= *(*int32)(unsafe.Add(a,_consts[18]))
return R
a9:Q= *(*int32)(unsafe.Add(a,_consts[12]))
return Q
a7:T= *(*int32)(unsafe.Add(a,_consts[17]))
return T
a6:S= *(*int32)(unsafe.Add(a,_consts[16]))
return S
a4:V= *(*int32)(unsafe.Add(a,_consts[22]))
return V
a3:U= *(*int32)(unsafe.Add(a,_consts[23]))
return U
a1:X= *(*int32)(unsafe.Add(a,_consts[24]))
return X
a0:W= *(*int32)(unsafe.Add(a,_consts[25]))
return W
aY:Z= *(*int32)(unsafe.Add(a,_consts[21]))
return Z
aX:Y= *(*int32)(unsafe.Add(a,_consts[12]))
return Y
aV:ab= *(*int32)(unsafe.Add(a,_consts[12]))
return ab
aU:aa= *(*int32)(unsafe.Add(a,_consts[17]))
return aa
aS:ad= *(*int32)(unsafe.Add(a,_consts[10]))
return ad
aR:ac= *(*int32)(unsafe.Add(a,_consts[16]))
return ac
aP:af= *(*int32)(unsafe.Add(a,_consts[2]))
return af
aO:ae= *(*int32)(unsafe.Add(a,_consts[26]))
return ae
aM:ah= *(*int32)(unsafe.Add(a,_consts[26]))
return ah
aL:ag= *(*int32)(unsafe.Add(a,_consts[2]))
return ag
aJ:aj= *(*int32)(unsafe.Add(a,_consts[2]))
return aj
aI:ai= *(*int32)(unsafe.Add(a,_consts[27]))
return ai
aG:an= *(*int32)(unsafe.Add(a,_consts[8]))
return an
aF:am= *(*int32)(unsafe.Add(a,_consts[9]))
return am
aE:al= *(*int32)(unsafe.Add(a,_consts[10]))
return al
aD:ak= *(*int32)(unsafe.Add(a,_consts[11]))
return ak
aC:aq= *(*int32)(unsafe.Add(a,_consts[4]))
return aq
aB:ap= *(*int32)(unsafe.Add(a,_consts[28]))
return ap
aA:ao= *(*int32)(unsafe.Add(a,_consts[7]))
return ao
ay:at= *(*int32)(unsafe.Add(a,_consts[9]))
return at
ax:as= *(*int32)(unsafe.Add(a,_consts[25]))
return as
aw:ar= *(*int32)(unsafe.Add(a,_consts[11]))
return ar
au:av= *(*int32)(unsafe.Add(a,_consts[29]))
return av
at:au= *(*int32)(unsafe.Add(a,_consts[30]))
return au
ar:ax= *(*int32)(unsafe.Add(a,_consts[31]))
return ax
aq:aw= *(*int32)(unsafe.Add(a,_consts[32]))
return aw
ao:az= *(*int32)(unsafe.Add(a,_consts[32]))
return az
an:ay= *(*int32)(unsafe.Add(a,_consts[12]))
return ay
al:aB= *(*int32)(unsafe.Add(a,_consts[2]))
return aB
ak:aA= *(*int32)(unsafe.Add(a,_consts[11]))
return aA
ai:aD= *(*int32)(unsafe.Add(a,_consts[33]))
return aD
ah:aC= *(*int32)(unsafe.Add(a,_consts[11]))
return aC
af:aF= *(*int32)(unsafe.Add(a,_consts[33]))
return aF
ae:aE= *(*int32)(unsafe.Add(a,_consts[32]))
return aE
ac:aH= *(*int32)(unsafe.Add(a,_consts[1]))
return aH
ab:aG= *(*int32)(unsafe.Add(a,_consts[34]))
return aG
Z:aJ= *(*int32)(unsafe.Add(a,_consts[17]))
return aJ
Y:aI= *(*int32)(unsafe.Add(a,_consts[26]))
return aI
W:aL= *(*int32)(unsafe.Add(a,_consts[17]))
return aL
V:aK= *(*int32)(unsafe.Add(a,_consts[11]))
return aK
T:aO= *(*int32)(unsafe.Add(a,_consts[21]))
return aO
S:aN= *(*int32)(unsafe.Add(a,_consts[32]))
return aN
R:aM= *(*int32)(unsafe.Add(a,_consts[17]))
return aM
P:aR= *(*int32)(unsafe.Add(a,_consts[21]))
return aR
O:aQ= *(*int32)(unsafe.Add(a,_consts[32]))
return aQ
N:aP= *(*int32)(unsafe.Add(a,_consts[12]))
return aP
L:aU= *(*int32)(unsafe.Add(a,_consts[35]))
return aU
K:aT= *(*int32)(unsafe.Add(a,_consts[36]))
return aT
J:aS= *(*int32)(unsafe.Add(a,_consts[26]))
return aS
H:aX= *(*int32)(unsafe.Add(a,_consts[37]))
return aX
G:aW= *(*int32)(unsafe.Add(a,_consts[38]))
return aW
F:aV= *(*int32)(unsafe.Add(a,_consts[39]))
return aV
D:a0= *(*int32)(unsafe.Add(a,_consts[2]))
return a0
C:aZ= *(*int32)(unsafe.Add(a,_consts[16]))
return aZ
B:aY= *(*int32)(unsafe.Add(a,_consts[12]))
return aY
z:a4= *(*int32)(unsafe.Add(a,_consts[2]))
return a4
y:a3= *(*int32)(unsafe.Add(a,_consts[40]))
return a3
x:a2= *(*int32)(unsafe.Add(a,_consts[26]))
return a2
w:a1= *(*int32)(unsafe.Add(a,_consts[41]))
return a1
v:a8= *(*int32)(unsafe.Add(a,_consts[2]))
return a8
u:a7= *(*int32)(unsafe.Add(a,_consts[24]))
return a7
t:a6= *(*int32)(unsafe.Add(a,_consts[25]))
return a6
s:a5= *(*int32)(unsafe.Add(a,_consts[17]))
return a5
r:bc= *(*int32)(unsafe.Add(a,_consts[4]))
return bc
q:bb= *(*int32)(unsafe.Add(a,_consts[9]))
return bb
p:ba= *(*int32)(unsafe.Add(a,_consts[17]))
return ba
o:a9= *(*int32)(unsafe.Add(a,_consts[11]))
return a9
}
func Fn1036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,d0,ak,bg,d1,d2,d3,bh,d4,al,am,bi,bj,bk,s,d5 int32
var bl,d6,d7,d8,bm,d9,an,ao,bn,bo,bp,D,ea,eb,bq,ec int32
var ed,br,ap,bs,ee,ef,bt,eg,eh,E,bu,ei,ej,ek,bv,el int32
var aq,ar,bw,bx,by,F,em,en,eo,ep,as,eq,bz,at,bA,bB int32
var i,au,c,av,bC,er,aw,bD,es,bE,bF,bG,bH,ax,et,j int32
var G,H,ay,az,eu,bI,bJ,k,aA,I,t,bK,ev,ew,ex,ey int32
var g,l,ez,eA,aB,bL,bM,bN,aC,J,n,K,bO,aD,eB,bP int32
var bQ,eC,bR,eD,L,bS,eE,eF,eG,bT,eH,aE,aF,bU,bV,bW int32
var N,eI,eJ,eK,eL,bX,bY,d,e,O,bZ,u,aG,eM,eN,b int32
var b0,aH,v,aI,P,f,b1,b2,Q,w,b3,o,R,b4,aJ,b5 int32
var p,b6,b7,q,eO,b8,eP,b9,eQ,ca,eR,aK,cb,aL,cc,cd int32
var ce,cf,cg,aM,ch,aN,ci,cj,aO,eS,ck,cl,cm,cn,aP,co int32
var aQ,cp,r,aR,S,x,cq,T,aS,aT,cr,cs,eT,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,U,y,V,aU,cC,W,aV,aW,cD,cE int32
var eU,cF,cG,cH,cI,cJ,cK,cL,cM,X,cN,cO,cP,h,Y,cQ int32
var Z,cR,eV,eW,cS,eX,eY,cT,cU,eZ,e0,z,cV,aX,e1,cW int32
var aY,cX,cY,e2,cZ,e3,c0,aZ,c1,c2,c3,c4,A,aa,c5,B int32
var e4,c6,e5,e6,c7,ab,c8,ac,c9,da,db,ad,a0,e7,dc,dd int32
var a1,e8,de,df,dg,dh,ae,di,e9,dj,dk,dl,af,dm,dn,do int32
var fa,fb,dp,dq,a2,dr,fc,ds,dt,fd,a3,fe,a4,a5,ff,fg int32
var du,dv,dw,a6,dx,dy,dz,dA,dB,a7,a8,dC,dD,dE,dF,dG int32
var dH,dI,dJ,dK,dL,dM,a9,fh,ba,bb,dN,dO,fi,dP,fj,ag int32
var dQ,fk,dR,ah,dS,bc,fl,ai,dT,fm,fn,fo,dU,fp,bd,be int32
var dV,dW,dX,aj,dY,dZ,fq,fr,fs,bf,ft int32
C=0
d0=m.G0
ak=d0-32
m.G0=ak
bg=1
d1= *(*int32)(unsafe.Add(a,_consts[42]))
if l1==d1{s=bg
goto c
}
d2= *_i32(a,uint32(l1))
d3= *_i32(a,uint32(l1)+4)
bh=d2+d3
if bh==0{s=bg
goto c
}
d4= *_i32(a,uint32(l1)+8)
al=d4
am=bh-1
p:bi=int32(*_u8(a,uint32(al)))
bj=base.B2i32(bi==0)
if bi!=0{s=bj
goto c
}
bk=1
if am!=0{al=al+bk
am=am-bk
goto p
}
s=bj
c:if s!=0{goto a
}
Fn1045(m,l2)
a=m.M
d5=m.ExcPending
if d5!=0{goto b
}
bl=1
d6= *(*int32)(unsafe.Add(a,_consts[42]))
if l0==d6{D=bl
goto d
}
d7= *_i32(a,uint32(l0))
d8= *_i32(a,uint32(l0)+4)
bm=d7+d8
if bm==0{D=bl
goto d
}
d9= *_i32(a,uint32(l0)+8)
an=d9
ao=bm-1
q:bn=int32(*_u8(a,uint32(an)))
bo=base.B2i32(bn==0)
if bn!=0{D=bo
goto d
}
bp=1
if ao!=0{an=an+bp
ao=ao-bp
goto q
}
D=bo
d:if D!=0{goto e
}
ea= *(*int32)(unsafe.Add(a,_consts[43]))
eb= *_i32(a,uint32(l1)+4)
bq=0
ec=Fn1031(m,l1,ea,eb,bq)
a=m.M
if ec==bq{goto r
}
as= *_i32(a,uint32(l1)+4)
eq= *_i32(a,uint32(l1))
bz=as+eq
at= *_i32(a,uint32(l1)+8)
bA= *_i32(a,uint32(l0)+8)
bB= *_i32(a,uint32(l0))
i=bB+l3+as
au=C
c=C
av=i
s:bC=au+bA
er=int32(*_u8(a,uint32(bC)))
if er==0{goto t
}
es=int32(*_u8(a,uint32(at)))
if es==0{goto u
}
j=bz
G=at
v:if uint32(c+i)<uint32(j){goto e
}
H=j-1
if H==0{k=C
goto j
}
ay=G
az=C
w:eu=int32(*_u8(a,uint32(ay+H)))
if eu!=0{k=az
goto j
}
bI=1
bJ=az+bI
if H!=bJ{ay=ay-bI
az=bJ
goto w
}
k=H
j:aA=1
I=i-j+c
t=I+aA
if uint32(t)<=uint32(l3){goto x
}
bK=as+bB-j+c+aA
y:ev=Fn1044(m,bK,l3)
a=m.M
ew=m.ExcPending
if ew!=0{goto b
}
*_i32(a,uint32(l2))=ev
ex= *_i32(a,uint32(l0)+4)
ey= *_i32(a,uint32(l0))
g=ex+ey+c
l=j-k
if l!=1{goto k
}
ez=int32(*_u8(a,uint32(G)))
if ez!=1{goto k
}
eA= *_i32(a,uint32(l2))
aB= *_i32(a,uint32(eA)+8)
if uint32(t)<=uint32(l3){goto z
}
J=aB
A:if uint32(t)<uint32(g){goto B
}
n=g
C:if n!=0{goto D
}
E:K= *_i32(a,uint32(l2))
bO= *_i32(a,uint32(K))
if uint32(n)<uint32(bO){goto F
}
bR= *_i32(a,uint32(K)+4)
eD= *_i32(a,uint32(K)+8)
*_i32(a,uint32(K)+4)=bR+(n+J)-(eD+bO+bR)
G:L= *_i32(a,uint32(l2))
bS=1
eE= *(*int32)(unsafe.Add(a,_consts[42]))
if L==eE{N=bS
goto f
}
eF= *_i32(a,uint32(L))
eG= *_i32(a,uint32(L)+4)
bT=eF+eG
if bT==0{N=bS
goto f
}
eH= *_i32(a,uint32(L)+8)
aE=eH
aF=bT-1
H:bU=int32(*_u8(a,uint32(aE)))
bV=base.B2i32(bU==0)
if bU!=0{N=bV
goto f
}
bW=1
if aF!=0{aE=aE+bW
aF=aF-bW
goto H
}
N=bV
f:if N!=0{goto I
}
eJ= *_i32(a,uint32(l2))
eK= *_i32(a,uint32(l0)+16)
eL= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(eJ)+16)=base.B2i32(eK!=eL)
a:m.G0=ak+32
return s^1
b:return 0
e:bf= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(l2))=bf
ft= *_i32(a,uint32(bf)+12)
*_i32(a,uint32(bf)+12)=ft+1
goto a
r:ed= *_i32(a,uint32(l0))
br= *_i32(a,uint32(l0)+4)
if uint32(br)<uint32(l3){goto J
}
ap=l3
K:bs=Fn1044(m,ed,ap)
a=m.M
ee=m.ExcPending
if ee!=0{goto b
}
*_i32(a,uint32(l2))=bs
ef= *_i32(a,uint32(l0))
bt=ef+ap
if bt!=0{goto L
}
M:E= *_i32(a,uint32(l2))
bu=1
ei= *(*int32)(unsafe.Add(a,_consts[42]))
if E==ei{F=bu
goto g
}
ej= *_i32(a,uint32(E))
ek= *_i32(a,uint32(E)+4)
bv=ej+ek
if bv==0{F=bu
goto g
}
el= *_i32(a,uint32(E)+8)
aq=el
ar=bv-1
N:bw=int32(*_u8(a,uint32(aq)))
bx=base.B2i32(bw==0)
if bw!=0{F=bx
goto g
}
by=1
if ar!=0{aq=aq+by
ar=ar-by
goto N
}
F=bx
g:if F!=0{goto O
}
en= *_i32(a,uint32(l2))
eo= *_i32(a,uint32(l0)+16)
ep= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(en)+16)=base.B2i32(eo!=ep)
goto a
J:ap=br
goto K
L:eg= *_i32(a,uint32(bs)+8)
eh= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,eg,eh,bt)
goto M
O:em= *_i32(a,uint32(l2))
*_i32(a,uint32(em)+16)=0
goto a
t:aw=1
bD=c-aw
if i+bD!=0{au=au+aw
c=bD
av=av-aw
goto s
}
goto e
u:bE=bz
bF=at
P:bG=1
bH=bE-bG
ax=bF+bG
et=int32(*_u8(a,uint32(ax)))
if et==0{bE=bH
bF=ax
goto P
}
j=bH
G=ax
goto v
x:bK=aA
goto y
k:bX=3
bY=2
d=int32(uint32(l+bX)>>(uint(bY)%32))
e=i-k+c
O=int32(uint32(e+bX)>>(uint(bY)%32))
bZ=O-d
u=bZ+1
aG=d+O+u
if 9<=uint32(aG){goto Q
}
b=ak
R:b0=av-k
if uint32(g)<uint32(b0){goto S
}
aH=b0
T:v=i-(aH+k)+c
if 4<=uint32(v){goto U
}
P=v
f=b
V:b1=2
b2=int32(uint32(I+4)>>(uint(b1)%32))
Q=bA+aH+(c^ -1)
w=e-v
if P!=0{goto W
}
co=Q
aQ=w
cp=f
X:r=O<<(uint(b1)%32)+b
if aQ!=0{goto Y
}
Z:if uint32(u)<uint32(b2){goto aa
}
cB=b2
ab:U=r+d<<2
if l==0{goto l
}
y=l
V=G+l-1
aU=0
ac:cC=4
if uint32(cC)<=uint32(y){goto ad
}
W=y
ae:if uint32(y)<=3{goto af
}
cI= *_i32(a,uint32(V-3))
cJ=983055
cK=int32(uint32(cI)>>8)&cJ+cI&cJ*10
cL=cK&255*100+int32(uint32(cK)>>16)
ag: *_i32(a,uint32(r+aU<<2))=cL
cM=y-W
if cM!=0{y=cM
V=V-W
aU=aU+1
goto ac
}
if d!=1{goto l
}
X= *_i32(a,uint32(r))
if O!=1{goto ah
}
ai:eZ= *_i32(a,uint32(b))
e0=base.I32_div_u_s(eZ,X)
*_i32(a,uint32(U))=e0
m:a4= *_i32(a,uint32(l2))
a5= *_i32(a,uint32(a4)+8)
ff= *_i32(a,uint32(a4))
fg= *_i32(a,uint32(a4)+4)
du=1
dv=a5+ff+fg-du
dw=cB-du
if dw!=0{goto aj
}
a9=dv
ak:if uint32(a5)<=uint32(a9){goto al
}
am:if 9<=uint32(aG){goto an
}
ao:ag= *_i32(a,uint32(l2))
dQ= *_i32(a,uint32(ag)+8)
fk=int32(*_u8(a,uint32(dQ)))
if fk!=0{goto h
}
dR= *_i32(a,uint32(ag))
if uint32(dR)<2{goto h
}
ah=dQ+1
dS=dR
ap: *_i32(a,uint32(ag)+8)=ah
bc=dS-1
*_i32(a,uint32(ag))=bc
fl=int32(*_u8(a,uint32(ah)))
if fl!=0{goto h
}
if 2<=uint32(bc){ah=ah+1
dS=bc
goto ap
}
h:ai= *_i32(a,uint32(l2))
dT=1
fm= *(*int32)(unsafe.Add(a,_consts[42]))
if ai==fm{aj=dT
goto i
}
fn= *_i32(a,uint32(ai))
fo= *_i32(a,uint32(ai)+4)
dU=fn+fo
if dU==0{aj=dT
goto i
}
fp= *_i32(a,uint32(ai)+8)
bd=fp
be=dU-1
aq:dV=int32(*_u8(a,uint32(bd)))
dW=base.B2i32(dV==0)
if dV!=0{aj=dW
goto i
}
dX=1
if be!=0{bd=bd+dX
be=be-dX
goto aq
}
aj=dW
i:if aj!=0{goto ar
}
fq= *_i32(a,uint32(l2))
fr= *_i32(a,uint32(l0)+16)
fs= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(fq)+16)=base.B2i32(fr!=fs)
goto a
z:bL=l3+1
bM=I+2
if uint32(bM)<uint32(bL){goto as
}
bN=bM
at:aC=bN-t
if aC!=0{goto au
}
av:J=aC+aB
goto A
as:bN=bL
goto at
au:base.MemoryFill(m,aB,int32(0),aC)
goto av
B:n=t
goto C
D:base.MemoryCopy(m,J,bC,n)
goto E
F:aD=n
aw:eB=0
*_u8(a,uint32(aD+J))=uint8(eB)
bP=aD+1
bQ= *_i32(a,uint32(l2))
eC= *_i32(a,uint32(bQ))
if uint32(bP)<uint32(eC){aD=bP
goto aw
}
*_i32(a,uint32(bQ)+4)=0
goto G
I:eI= *_i32(a,uint32(l2))
*_i32(a,uint32(eI)+16)=0
goto a
Q:eM=Fn11465(m,aG,4,0)
a=m.M
eN=m.ExcPending
if eN!=0{goto b
}
b=eM
goto R
S:aH=g
goto T
U:aI=v& -4
if aI!=0{goto ax
}
ay:P=v&3
f=aI+b
goto V
ax:base.MemoryFill(m,b,int32(0),aI)
goto ay
W:b3=0
*_i32(a,uint32(f))=b3
o=4-P
if uint32(o)<uint32(w){goto az
}
R=w
aA:if w==0{aP=Q
goto n
}
b4= *_i32(a,uint32(P<<2)+uint32(_consts[44]))
if 4<=uint32(R){goto aB
}
ce=b4
cf=b3
cg=Q
aC:if uint32(g)<uint32(e){goto aD
}
aM=e
aE:if uint32(aM)<uint32(o){goto aF
}
ch=o
aG:aN=ce
ci=cf
cj=0-ch&3
aO=cg
aH:eS=int32(*_i8(a,uint32(aO)))
ck=aN*eS+ci
*_i32(a,uint32(f))=ck
cl=1
cm=aO-cl
cn=cj+cl
if cn!=0{aN=aN*10
ci=ck
cj=cn
aO=cm
goto aH
}
aP=cm
n:co=aP
aQ=w-R
cp=f+4
goto X
az:R=o
goto aA
aB:if uint32(g)<uint32(e){goto aI
}
aJ=e
aJ:if uint32(aJ)<uint32(o){goto aK
}
b5=o
aL:p=b4
b6=0
b7=b5& -4
q=Q
aM:eO=int32(*_i8(a,uint32(q)))
b8=p*eO+b6
*_i32(a,uint32(f))=b8
eP=int32(*_i8(a,uint32(q-1)))
b9=p*eP*10+b8
*_i32(a,uint32(f))=b9
eQ=int32(*_i8(a,uint32(q-2)))
ca=p*eQ*100+b9
*_i32(a,uint32(f))=ca
eR=int32(*_i8(a,uint32(q-3)))
aK=p*eR*1000+ca
*_i32(a,uint32(f))=aK
cb=4
aL=q-cb
cc=p*10000
cd=b7-cb
if cd!=0{p=cc
b6=aK
b7=cd
q=aL
goto aM
}
if R&3==0{aP=aL
goto n
}
ce=cc
cf=aK
cg=aL
goto aC
aI:aJ=g
goto aJ
aK:b5=aJ
goto aL
aD:aM=g
goto aE
aF:ch=aM
goto aG
Y:aR=0
S=co
x=aQ
aN:cq=4
if uint32(cq)<=uint32(x){goto aO
}
T=x
aP:if uint32(x)<=3{goto aQ
}
cw= *_i32(a,uint32(S-3))
cx=983055
cy=int32(uint32(cw)>>8)&cx+cw&cx*10
cz=cy&255*100+int32(uint32(cy)>>16)
aR: *_i32(a,uint32(cp+aR<<2))=cz
cA=x-T
if cA!=0{aR=aR+1
S=S-T
x=cA
goto aN
}
goto Z
aO:T=cq
goto aP
aQ:aS=1
aT=S
cr=0
cs=T
aS:eT=int32(*_i8(a,uint32(aT)))
ct=aS*eT+cr
cu=1
cv=cs-cu
if cv!=0{aS=aS*10
aT=aT-cu
cr=ct
cs=cv
goto aS
}
cz=ct
goto aR
aa:cB=u
goto ab
l:z=d-1
cV=z<<2
aX=r+cV
e1= *_i32(a,uint32(aX))
cW=l&3
if cW!=0{goto aT
}
aY=4
aU:cX=2
cY= *_i32(a,uint32((5-aY)<<(uint(cX)%32))+uint32(_consts[44]))
e2= *_i32(a,uint32(U-8))
cZ= *_i32(a,uint32(aY<<(uint(cX)%32))+uint32(_consts[45]))
e3=base.I32_div_u_s(e2,cZ)
if u==0{goto m
}
c0=e3+e1*cY
aZ=0
c1=2
c2=d<<(uint(c1)%32)
c3=b+(e+3)&-4
c4=aZ
A=aZ
aa=aZ-c2
aV:c5=(A^ -1)<<2
B=r+c5
e4= *_i32(a,uint32(B))
c6=e4+c4*10000
e5= *_i32(a,uint32(B-4))
e6=base.I32_div_u_s(e5,cZ)
c7=c6*cY+e6
if uint32(c7)<uint32(c0){a3=0
goto o
}
*_i32(a,uint32(B))=c6
ab=base.I32_div_u_s(c7,c0)
c8=0
if z!=0{goto aW
}
dh=c8
aX:ae=r-c2-A<<2+cV
di= *_i32(a,uint32(ae))
e9= *_i32(a,uint32(aX))
dj=e9*ab+dh
dk=di-dj
*_i32(a,uint32(ae))=dk
if uint32(dj)<=uint32(di){a3=ab
goto o
}
dl=0
if z!=0{goto aY
}
ds=dl
dt=dk
aZ:fd= *_i32(a,uint32(aX))
*_i32(a,uint32(ae))=fd+(ds+dt)
a3=ab-1
o: *_i32(a,uint32(c5+(U+u<<(uint(c1)%32))))=a3
fe= *_i32(a,uint32(B))
*_i32(a,uint32(B))=0
if A!=bZ{c4=fe
A=A+1
aa=aa-4
goto aV
}
goto m
ad:W=cC
goto ae
af:aV=1
aW=V
cD=0
cE=W
a0:eU=int32(*_i8(a,uint32(aW)))
cF=aV*eU+cD
cG=1
cH=cE-cG
if cH!=0{aV=aV*10
aW=aW-cG
cD=cF
cE=cH
goto a0
}
cL=cF
goto ag
ah:cN=3
cO=e+cN
cP=int32(uint32(cO)>>2)
h=b+cO&-4-8
Y=b+cP<<(uint(cN)%32)
cQ=cP-d
a1:Z=h+4
cR= *_i32(a,uint32(Z))
if uint32(cR)<uint32(X){goto a2
}
cS=base.I32_div_u_s(cR,X)
*_i32(a,uint32(Y))=cS
eX= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=0
eY= *_i32(a,uint32(h))
*_i32(a,uint32(h))=eY+(eX-X*cS)*10000
a3:cT=4
cU=cQ-1
if cU!=0{h=h-cT
Y=Y-cT
cQ=cU
goto a1
}
goto ai
a2: *_i32(a,uint32(Y))=0
eV= *_i32(a,uint32(h))
eW= *_i32(a,uint32(Z))
*_i32(a,uint32(h))=eV+eW*10000
goto a3
aT:aY=cW
goto aU
aW:ac=c3
c9=c8
da=z
a4:db=ac+aa
ad= *_i32(a,uint32(db))
a0=10000
e7= *_i32(a,uint32(ac))
dc=e7*ab+c9
dd=base.I32_div_u_s(dc,a0)
a1=dc-dd*a0
e8=base.B2i32(uint32(ad)<uint32(a1))
if uint32(ad)<uint32(a1){goto a5
}
de=ad
a6: *_i32(a,uint32(db))=de-a1
df=dd+e8
dg=da-1
if dg!=0{ac=ac+4
c9=df
da=dg
goto a4
}
dh=df
goto aX
a5:de=ad+a0
goto a6
aY:af=c3
dm=dl
dn=z
a7:do=af+aa
fa= *_i32(a,uint32(do))
fb= *_i32(a,uint32(af))
dp=fa+(fb+dm)
dq=10000
a2=base.I32_div_u_s(dp,dq)
*_i32(a,uint32(do))=dp-a2*dq
dr=dn-1
if dr!=0{af=af+4
dm=a2
dn=dr
goto a7
}
fc= *_i32(a,uint32(ae))
ds=a2
dt=fc
goto aZ
aj:a6=2
dx=e+3
dy=1
dz=int32(uint32(I+4)>>(uint(a6)%32))
dA=int32(uint32(dx)>>(uint(a6)%32))-d+dy
if uint32(dz)<uint32(dA){goto a8
}
dB=dA
a9:a7=dv
a8=b+d<<(uint(a6)%32)+dx&-4
dC=dy-dB
ba:dD= *_i32(a,uint32(a8))
dE=100
dF=base.I32_div_u_s(dD,dE)
dG=int32(*_u8(a,uint32(dD-dF*dE)+uint32(_consts[46])))
dH=4
dI=3855
dJ=int32(*_u8(a,uint32(dF)+uint32(_consts[46])))
*_i32(a,uint32(a7-3))=(dG<<(uint(dH)%32)|dG)&dI<<16|(dJ<<(uint(dH)%32)|dJ)&dI
dK=4
dL=a7-dK
dM=dC+1
if dM!=0{a7=dL
a8=a8+dK
dC=dM
goto ba
}
a9=dL
goto ak
a8:dB=dz
goto a9
al:fh= *_i32(a,uint32(U+dw<<2))
ba=a9
bb=fh
bb:dN=10
dO=base.I32_div_u_s(bb,dN)
fi=bb-dO*dN
*_u8(a,uint32(ba))=uint8(fi)
dP=ba-1
if uint32(a5)<=uint32(dP){ba=dP
bb=dO
goto bb
}
goto am
an:Fn11415(m,b)
a=m.M
fj=m.ExcPending
if fj!=0{goto b
}
goto ao
ar:dY= *_i32(a,uint32(l2))
dZ=0
*_i32(a,uint32(dY)+16)=dZ
*_i32(a,uint32(dY)+4)=dZ
goto a
}
func Fn2459(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,fK,fL,fM,u,fN,b1,fO,X,fP,Y,o,fQ,fR,Z,fS int32
var b2,fT,aU,aV,b3,b4,b5,aa,b6,ab,b7,fU,aW,fV,fW,fX int32
var aX,fY,fZ,f0,aY,f1,f2,f3,b8,f4,f5,f6,b,C,b9,ca int32
var aZ,cb,cc,cd,ce,a0,ac,cf,cg,ch,a1,ad,ci,cj,a2,ck int32
var cl,ae,n,p,af,f7,f8,f9,ga,cm,cn,gb,gc,gd,f,g int32
var ge,gf,gg,gh,d,gi,gj,gk,gl,ag,gm,gn,co,cp,gp,a3 int32
var cq,a4,a5,gq,cr,gr,cs,gs,D,ct,cu,cv,cw,cx,cy,gt int32
var cz,cA,cB,v,a6,a7,ah,a8,gu,gv,cC,gw,cD,gx,cE,gy int32
var cF,cG,cH,cI,cJ,a9,cK,cL,cM,ai,cN,cO,cP,gz,cQ,ba int32
var cR,cS,cT,aj,cU,E,cV,ak,gA,cW,gB,cX,gC,gD,cY,cZ int32
var F,gE,c0,bb,c1,c2,gF,gG,c3,c4,c5,gH,bc,c6,al,bd int32
var be,c7,gI,gJ,gK,am,gL,gM,gN,gO,c8,c9,da,db,gP,dc int32
var bf,dd,gQ,gR,gS,gT,e,gU,gV,gW,gX,an,gY,gZ,de,df int32
var g0,bg,dg,bh,bi,g1,dh,g2,di,g3,G,dj,dk,dl,dm,dn int32
var do,g4,dp,dq,dr,w,bj,bk,ao,bl,g5,g6,ds,g7,dt,g8 int32
var du,g9,dv,dw,dx,dy,dz,bm,dA,dB,dC,ap,dD,dE,dF,ha int32
var dG,bn,dH,dI,dJ,aq,dK,H,dL,ar,hb,dM,hc,dN,hd,he int32
var dO,dP,I,hf,dQ,bo,dR,dS,hg,hh,dT,dU,dV,hi,bp,dW int32
var as,at,dX,hj,hk,hl,au,hm,hn,ho,hp,dY,dZ,d0,hq,d1 int32
var bq,d2,hr,hs,ht,hu,hv,hw,c,hx,hy,hz,hA,av,hB,hC int32
var d3,d4,hD,br,d5,bs,bt,hE,d6,hF,d7,hG,J,d8,d9,ea int32
var eb,ec,ed,hH,ee,ef,eg,x,bu,bv,aw,bw,hI,hJ,eh,hK int32
var ei,hL,ej,hM,ek,el,em,en,eo,bx,ep,eq,er,ax,es,et int32
var eu,hN,ev,by,ew,ex,ey,ay,ez,K,eA,az,hO,eB,hP,eC int32
var hQ,hR,eD,eE,L,hS,eF,bz,eG,eH,hT,hU,eI,eJ,eK,hV int32
var eL,bA,aA,eM,bB,bC,eN,hW,hX,hY,hZ,aB,h0,h1,h2,h3 int32
var eO,eP,eQ,eR,h4,bD,eS,eT,eU,h5,h6,j,eV,eW,y,eX int32
var h7,h8,eY,h9,ia,N,bE,ib,ic,O,bF,id,aC,aD,P,ie int32
var eZ,ig,ih,e0,ii,aE,ij,bG,e1,bH,bI,bJ,ik,e2,il,im int32
var Q,e3,e4,e5,in,e6,io,k,e7,e8,ip,e9,iq,ir,R,bK int32
var is,it,S,bL,iu,z,iv,aF,aG,aH,iw,fa,ix,iy,aI,bM int32
var fb,bN,fc,fd,iz,T,iA,iB,fe,ff,fg,bO,iC,aJ,l,iD int32
var iE,iF,iG int32
var iH,bP,bQ,A,aK,fh,fi,U,fj,fk,fl,fm,h,iI,aL,aM float64
var iJ,iK,iL,iM,q,iN,aN,aO,iO,iP,iQ,iR,r,fn,fo,fp float64
var i,iS,aP,aQ,iT,iU,iV,iW,s,iX,aR,aS,iY,iZ,i0,i1 float64
var t,fq,fr,fs,ft,fu,fv,fw float64
var i2,V,bR,B,fx,fy,fz,fA,bS,fB,fC,fD,bT,bU,bV,fE int64
var fF,bW,bX,aT,bY,fG,bZ,fH,fI,i3,fJ,i4 int64
var b0 float32
_,_,_,_=gc,h9,iv,iE
W=0
fK=m.G0
fL=m.G4
if fK-fL<65536{goto E
}
fM=m.G0
u=fM-16
m.G0=u
fN= *_i32(a,uint32(l0)+28)
if fN!=3{goto F
}
Y=l0+48
o= *(*int32)(unsafe.Add(a,_consts[47]))
fQ=int32(*_u8(a,uint32(l0)+56))
if fQ==8{goto G
}
aW=o
H:if aW==0{goto I
}
fW= *_i32(a,uint32(aW)+4)
Fn11503(m,3,1,fW+20,0,Y)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
c:m.G0=u+16
return
E:base.Wasm_trap_unreachable()
for{}
F:b1=3
Fn11502(m,b1,b1)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
X=0
Fn11503(m,1,X,X,X,X)
a=m.M
fP=m.ExcPending
if fP==0{goto c
}
a:return
l:aX=l0- -64
fY=int32(*_u8(a,uint32(l0)+72))
if fY==5{goto J
}
bP=Fn11529(m,aX,2)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if base.F64_eq(bP,bP)!=0{bQ=bP
goto p
}
Fn11503(m,9,2,0,20,aX)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
goto c
G:if o==0{goto l
}
fR= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(fR)+16)
if Z==o{goto l
}
fS=int32(*_u8(a,uint32(o)+16))
if fS&1!=0{goto K
}
b5=Z
L:aa= *_i32(a,uint32(b5)+8)
b6=base.B2i32(aa==o)
if aa==o{ab=b6
goto m
}
if aa!=0{b5=aa
goto L
}
ab=b6
m:b7=ab
M:if b7!=0{goto l
}
fU= *(*int32)(unsafe.Add(a,_consts[47]))
aW=fU
goto H
K:b2= *_i32(a,uint32(Z)+312)
if b2==0{goto N
}
fT= *_i32(a,uint32(Z)+328)
aU=fT
aV=b2-1
O:b3= *_i32(a,uint32(aU))
b4=base.B2i32(b3==o)
if b3==o{ab=b4
goto m
}
if aV!=0{aU=aU+4
aV=aV-1
goto O
}
ab=b4
goto m
N:b7=0
goto M
I:Fn11503(m,9,1,0,18,Y)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
goto c
p:aY=l0+80
f1=int32(*_u8(a,uint32(l0)+88))
if f1==4{goto P
}
f2=Fn11526(m,aY,u+8,3)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if f2!=0{goto q
}
b8=0
Fn11503(m,9,3,b8,b8,aY)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
goto c
J:iH= *_f64(a,uint32(aX))
bQ=iH
goto p
q:if base.F64_gt(base.F64_abs(bQ),float64(2.1474836e+07))!=0{goto Q
}
f6= *_i32(a,uint32(Y))
b= *_i32(a,uint32(f6-8))
C= *_i32(a,uint32(u)+8)
b9=0
b0=base.F32_demote_f64(bQ)
A=base.F64_convert_i32_s(base.I32_trunc_sat_f32_s(base.F32_floor(base.F32_mul(b0,float32(100)))))
aK=float64(36000)
V=base.I64_reinterpret_f64(aK)
bR=V<<1
if bR==0{goto r
}
if base.F64_ne(aK,aK)!=0{goto r
}
B=base.I64_reinterpret_f64(A)
ca=2047
aZ=base.I32_wrap_i64(int64(uint64(B)>>52))&ca
if aZ!=ca{goto R
}
r:fh=base.F64_mul(A,aK)
U=base.F64_div(fh,fh)
h:if b==0{aJ=b9
goto i
}
if C<0{aJ=b9
goto i
}
n=base.I32_trunc_sat_f64_s(U)
p= *_i32(a,uint32(b)+uint32(_consts[48]))
if p!=0{goto S
}
if uint32(C)<=255{goto T
}
cm=C
U:cn=Fn2739(m,b)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc=Fn2746(m,cn)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
f=cn
g=cm
V:if n<0{goto W
}
if 17999<n{goto X
}
if n==0{goto Y
}
if n!=9000{goto n
}
Z:if p==0{goto aa
}
ab:gf= *_i32(a,uint32(b)+uint32(_consts[48]))
gg= *_i32(a,uint32(b)+8)
gh= *_i32(a,uint32(b)+4)
d=Fn2712(m,gg,gh)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if d!=0{goto ac
}
ad:l=d
b:if l==0{goto ae
}
iD= *(*int32)(unsafe.Add(a,_consts[47]))
iE=Fn11547(m,l1,iD)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
iG= *_i32(a,uint32(l1))
*_i32(a,uint32(iG-8))=l
goto c
P:i2= *_i64(a,uint32(aY))
*_i64(a,uint32(u)+8)=i2
goto q
Q: *_i64(a,uint32(u))=92233722580455916
Fn11511(m,2,9101494,u)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
goto c
R:fx=B<<1
if uint64(fx)<=uint64(bR){goto af
}
cb=base.I32_wrap_i64(int64(uint64(V)>>52))&2047
if aZ==0{goto ag
}
ac=aZ
bS=B&4503599627370495|4503599627370496
ah:if cb==0{goto ai
}
ad=cb
bT=V&4503599627370495|4503599627370496
aj:if ad<ac{goto ak
}
bW=bS
a2=ac
al:bX=bW-bT
if bX<0{aT=bW
goto s
}
if bX!=0{aT=bX
goto s
}
U=base.F64_mul(A,float64(0))
goto h
af:if bR==fx{goto am
}
fi=A
an:U=fi
goto h
am:fi=base.F64_mul(A,float64(0))
goto an
ag:cc=0
fy=B<<12
if 0<=fy{goto ao
}
a0=cc
ap:ac=a0
bS=B<<(uint(base.I64_extend_i32_u(1-a0))%64)
goto ah
ao:fz=fy
cd=cc
aq:ce=cd-1
fA=fz<<1
if 0<=fA{fz=fA
cd=ce
goto aq
}
a0=ce
goto ap
ai:cf=0
fB=V<<12
if 0<=fB{goto ar
}
a1=cf
as:ad=a1
bT=V<<(uint(base.I64_extend_i32_u(1-a1))%64)
goto aj
ar:fC=fB
cg=cf
at:ch=cg-1
fD=fC<<1
if 0<=fD{fC=fD
cg=ch
goto at
}
a1=ch
goto as
ak:bU=bS
ci=ac
au:bV=bU-bT
if bV<0{fE=bU
goto t
}
if bV!=0{fE=bV
goto t
}
U=base.F64_mul(A,float64(0))
goto h
av:bW=fF
a2=ad
goto al
t:fF=fE<<1
cj=ci-1
if ad<cj{bU=fF
ci=cj
goto au
}
goto av
s:if uint64(aT)<=4503599627370495{goto aw
}
bZ=aT
ae=a2
ax:if 0<ae{goto ay
}
fH=int64(uint64(bZ)>>(uint(base.I64_extend_i32_u(1-ae))%64))
az:U=base.F64_reinterpret_i64(fH|B&int64(-9223372036854775807-1))
goto h
aw:bY=aT
ck=a2
aA:cl=ck-1
fG=bY<<1
if uint64(bY)<2251799813685248{bY=fG
ck=cl
goto aA
}
bZ=fG
ae=cl
goto ax
ay:fH=bZ-4503599627370496|base.I64_extend_i32_u(ae)<<52
goto az
i:l=aJ
goto b
S:f=b
g=C
goto V
T:af=b+C<<2
f7= *_i32(a,uint32(af)+16)
f8= *_i32(a,uint32(af)+uint32(_consts[49]))
f9= *_i32(a,uint32(af)+1040)
ga= *_i32(a,uint32(af)+2064)
cm=f7<<16+f8<<24+f9<<8+ga
goto U
n:eU= *_i32(a,uint32(b)+uint32(_consts[50]))
if uint32(eU-31)<=4294967265{goto aB
}
if eU==16{goto aC
}
e6=0
io=m.G0
k=io-80
m.G0=k
e7= *_i32(a,uint32(f)+4)
e8=2
ip=base.I32_div_s(e7,e8)
e9= *_i32(a,uint32(f)+8)
iq=base.I32_div_s(e9,e8)
fp=base.F64_promote_f32(b0)
i=base.F64_mul(base.F64_div(fp,float64(180)),float64(3.141592653589793))
ir=m.G0
R=ir-16
m.G0=R
bK=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32))&2147483647
if uint32(bK)<=1072243195{goto aD
}
if 2146435072<=uint32(bK){goto aE
}
is=Fn37864(m,i,R)
a=m.M
aP= *_f64(a,uint32(R)+8)
aQ= *_f64(a,uint32(R))
switch is&3-1{case 0:goto aF
case 1:goto aG
case 2:goto aH
default:}
iT=Fn37865(m,aQ,aP,1)
a=m.M
s=iT
d:m.G0=R+16
it=m.G0
S=it-16
m.G0=S
bL=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32))&2147483647
if uint32(bL)<=1072243195{goto aI
}
if 2146435072<=uint32(bL){t=base.F64_sub(i,i)
goto e
}
iu=Fn37864(m,i,S)
a=m.M
aR= *_f64(a,uint32(S)+8)
aS= *_f64(a,uint32(S))
switch iu&3-1{case 0:goto aJ
case 1:goto aK
case 2:goto aL
default:}
iY=Fn37863(m,aS,aR)
a=m.M
t=iY
e:m.G0=S+16
if g<0{bO=e6
goto u
}
z=k+16
fJ=0
*_i64(a,uint32(z)+32)=fJ
*_i64(a,uint32(z)+40)=fJ
fq=base.F64_div(base.F64_mul(fp,float64(3.141592653589793)),float64(180))
fr=Fn37866(m,fq)
a=m.M
*_f64(a,uint32(z)+24)=fr
fs=Fn37892(m,fq)
a=m.M
*_f64(a,uint32(z)+8)=fs
*_f64(a,uint32(z))=fr
*_f64(a,uint32(z)+16)=base.F64_neg(fs)
*_i64(a,uint32(k)+64)=0
i4= *_i64(a,uint32(f)+4)
*_i64(a,uint32(k)+72)=i4
iv=Fn2601(m,k- -64,k+16,k)
a=m.M
aF= *_i32(a,uint32(k)+8)
aG= *_i32(a,uint32(k)+12)
aH=Fn2712(m,aF,aG)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
if aH==0{bO=e6
goto u
}
*_i32(a,uint32(aH)+uint32(_consts[51]))=1
if aG==0{goto v
}
if aF==0{goto v
}
fa= -2
ix=base.I32_div_s(aF,fa)
iy=base.I32_div_s(aG,fa)
aI=W
aM:ft=base.F64_convert_i32_s(aI+iy)
bM=ix
fb=aF
bN=0
aN:fu=base.F64_convert_i32_s(bM)
fv=base.F64_add(base.F64_add(base.F64_mul(t,ft),base.F64_mul(s,fu)),base.F64_convert_i32_s(iq))
fc=base.I32_trunc_sat_f64_s(base.F64_floor(fv))
if fc< -1{T=g
goto j
}
fw=base.F64_add(base.F64_sub(base.F64_mul(t,fu),base.F64_mul(s,ft)),base.F64_convert_i32_s(ip))
fd=base.I32_trunc_sat_f64_s(base.F64_floor(fw))
if fd< -1{T=g
goto j
}
if e9<=fc{T=g
goto j
}
if e7<=fd{T=g
goto j
}
iz=Fn2602(m,f,fw,fv,g,0)
a=m.M
T=iz
j:iA= *_i32(a,uint32(aH)+uint32(_consts[52]))
iB= *_i32(a,uint32(iA+aI<<2))
*_i32(a,uint32(iB+bN))=T
fe=1
ff=fb-fe
if ff!=0{bM=bM+fe
fb=ff
bN=bN+4
goto aN
}
fg=aI+1
if fg!=aG{aI=fg
goto aM
}
v:bO=aH
u:m.G0=k+80
if p==0{goto aO
}
aP:aJ=bO
goto i
w:if p==0{goto aQ
}
aR:hu= *_i32(a,uint32(b)+uint32(_consts[48]))
hv= *_i32(a,uint32(b)+4)
hw= *_i32(a,uint32(b)+8)
c=Fn2712(m,hv,hw)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if c!=0{goto aS
}
aT:l=c
goto b
Y:if p==0{aJ=f
goto i
}
hr=Fn2739(m,b)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
l=hr
goto b
x:if p==0{goto aU
}
aV:gR= *_i32(a,uint32(b)+uint32(_consts[48]))
gS= *_i32(a,uint32(b)+8)
gT= *_i32(a,uint32(b)+4)
e=Fn2712(m,gS,gT)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if e!=0{goto aW
}
aX:l=e
goto b
X:if n==18000{goto w
}
if n!=27000{goto n
}
goto x
W:if n== -27000{goto Z
}
if n== -18000{goto w
}
if n== -9000{goto x
}
goto n
aa:Fn2713(m,f)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto ab
ac:gj= *_i32(a,uint32(d)+uint32(_consts[53]))
*_i64(a,uint32(d)+uint32(_consts[53]))=4294967296
gk= *_i32(a,uint32(b)+uint32(_consts[54]))
*_i32(a,uint32(d)+uint32(_consts[54]))=gk
gl=m.G0
ag=gl-1024
m.G0=ag
gm= *_i32(a,uint32(d)+uint32(_consts[48]))
if gm!=0{goto y
}
gn= *_i32(a,uint32(b)+uint32(_consts[48]))
if gn!=0{goto y
}
base.MemoryFill(m,ag,int32(255),int32(1024))
co= *_i32(a,uint32(d)+8)
if 0<co{goto aY
}
aZ:cS= *_i32(a,uint32(b)+12)
if 0<cS{goto a0
}
F=cS
a1:gE= *_i32(a,uint32(d)+12)
if F<gE{goto a2
}
c3=F
a3: *_i32(a,uint32(d)+12)=c3
y:m.G0=ag+1024
c4= *_i32(a,uint32(b)+8)
if 0<c4{goto a4
}
a5: *_i32(a,uint32(d)+uint32(_consts[53]))=gj
goto ad
aY:cp=6200
gp= *_i32(a,uint32(d)+4)
a3=gp
cq=co
a4=0
a6:if 0<a3{goto a7
}
cQ=a3
ba=cq
a8:cR=a4+1
if cR<ba{a3=cQ
cq=ba
a4=cR
goto a6
}
goto aZ
a7:a5=0
a9:gq= *_i32(a,uint32(d))
cr=2
gr= *_i32(a,uint32(gq+a4<<(uint(cr)%32)))
cs=gr+a5
gs=int32(*_u8(a,uint32(cs)))
D=gs<<(uint(cr)%32)
ct=ag+D
cu= *_i32(a,uint32(ct))
if cu== -1{goto ba
}
cN=cu
bb: *_u8(a,uint32(cs))=uint8(cN)
cO=a5+1
cP= *_i32(a,uint32(d)+4)
if cO<cP{a5=cO
goto a9
}
gz= *_i32(a,uint32(d)+8)
cQ=cP
ba=gz
goto a8
ba:cv= *_i32(a,uint32(D+(d+cp)))
cw= *_i32(a,uint32(D+(d+2064)))
cx= *_i32(a,uint32(D+(d+1040)))
cy= *_i32(a,uint32(D+(d+16)))
gt= *_i32(a,uint32(b)+uint32(_consts[48]))
if gt==0{goto bc
}
ai=cx<<8+cy<<16+cw+cv<<24
z: *_i32(a,uint32(ct))=ai
cN=ai
goto bb
bc:cz= -1
cA= *_i32(a,uint32(b)+12)
if cA<=0{ai=cz
goto z
}
cB=0
v=b+cp
a6=cB
a7=cz
ah=cB
a8=1
bd:gu= *_i32(a,uint32(v-3112))
if gu==0{goto be
}
a9=a7
cK=ah
cL=a8
bf:cM=a6+1
if cA!=cM{v=v+4
a6=cM
a7=a9
ah=cK
a8=cL
goto bd
}
ai=a9
goto z
be:gv= *_i32(a,uint32(v-5160))
cC=gv-cx
gw= *_i32(a,uint32(v-6184))
cD=gw-cy
gx= *_i32(a,uint32(v-4136))
cE=gx-cw
gy= *_i32(a,uint32(v))
cF=gy-cv
cG=cC*cC+cD*cD+cE*cE+cF*cF
cH=a8|base.B2i32(cG<ah)
if cH!=0{goto bg
}
cI=ah
bh:if cH!=0{goto bi
}
cJ=a7
bj:a9=cJ
cK=cI
cL=0
goto bf
bg:cI=cG
goto bh
bi:cJ=a6
goto bj
a0:cT=0
aj=cT
cU=cT
bk:E=d+aj
cV=16
ak=b+aj
gA= *_i32(a,uint32(ak+cV))
*_i32(a,uint32(E+cV))=gA
cW=2064
gB= *_i32(a,uint32(ak+cW))
*_i32(a,uint32(E+cW))=gB
cX=1040
gC= *_i32(a,uint32(ak+cX))
*_i32(a,uint32(E+cX))=gC
gD= *_i32(a,uint32(ak)+uint32(_consts[49]))
*_i32(a,uint32(E+3088))=0
*_i32(a,uint32(E)+uint32(_consts[49]))=gD
cY=cU+1
cZ= *_i32(a,uint32(b)+12)
if cY<cZ{aj=aj+4
cU=cY
goto bk
}
F=cZ
goto a1
a2:c0=F
bb=F<<2+d+3088
bl:c1=1
*_i32(a,uint32(bb))=c1
c2=c0+c1
gF= *_i32(a,uint32(d)+12)
if c2<gF{c0=c2
bb=bb+4
goto bl
}
gG= *_i32(a,uint32(b)+12)
c3=gG
goto a3
a4:if gf!=0{goto bm
}
c5=1752
bn:gH= *_i32(a,uint32(b)+4)
bc=gH
c6=c4
al=W
bo:if 0<bc{goto bp
}
dc=bc
bf=c6
bq:dd=al+1
if dd<bf{bc=dc
c6=bf
al=dd
goto bo
}
goto a5
bm:c5=1751
goto bn
bp:bd=0
be= -1
br:c7=m.T0[c5].(func(*base.Module,int32,int32,int32)int32)(m,b,bd,al)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
gJ= *_i32(a,uint32(d)+8)
gK= *_i32(a,uint32(b)+uint32(_consts[48]))
if gK!=0{goto bs
}
am=c7<<2
gL= *_i32(a,uint32(b+1040+am))
gM= *_i32(a,uint32(am+(b+16)))
gN= *_i32(a,uint32(am+(b+2064)))
gO= *_i32(a,uint32(am+(b+6200)))
c8=gL<<8+gM<<16+gN+gO<<24
bt:Fn2721(m,d,al,be+gJ,c8)
a=m.M
c9=1
da=bd+c9
db= *_i32(a,uint32(b)+4)
if da<db{bd=da
be=be-c9
goto br
}
gP= *_i32(a,uint32(b)+8)
dc=db
bf=gP
goto bq
bs:c8=c7
goto bt
aU:Fn2713(m,f)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
goto aV
aW:gV= *_i32(a,uint32(e)+uint32(_consts[53]))
*_i64(a,uint32(e)+uint32(_consts[53]))=4294967296
gW= *_i32(a,uint32(b)+uint32(_consts[54]))
*_i32(a,uint32(e)+uint32(_consts[54]))=gW
gX=m.G0
an=gX-1024
m.G0=an
gY= *_i32(a,uint32(e)+uint32(_consts[48]))
if gY!=0{goto A
}
gZ= *_i32(a,uint32(b)+uint32(_consts[48]))
if gZ!=0{goto A
}
base.MemoryFill(m,an,int32(255),int32(1024))
de= *_i32(a,uint32(e)+8)
if 0<de{goto bu
}
bv:dI= *_i32(a,uint32(b)+12)
if 0<dI{goto bw
}
I=dI
bx:hf= *_i32(a,uint32(e)+12)
if I<hf{goto by
}
dT=I
bz: *_i32(a,uint32(e)+12)=dT
A:m.G0=an+1024
dU= *_i32(a,uint32(b)+8)
if 0<dU{goto bA
}
bB: *_i32(a,uint32(e)+uint32(_consts[53]))=gV
goto aX
bu:df=6200
g0= *_i32(a,uint32(e)+4)
bg=g0
dg=de
bh=0
bC:if 0<bg{goto bD
}
dG=bg
bn=dg
bE:dH=bh+1
if dH<bn{bg=dG
dg=bn
bh=dH
goto bC
}
goto bv
bD:bi=0
bF:g1= *_i32(a,uint32(e))
dh=2
g2= *_i32(a,uint32(g1+bh<<(uint(dh)%32)))
di=g2+bi
g3=int32(*_u8(a,uint32(di)))
G=g3<<(uint(dh)%32)
dj=an+G
dk= *_i32(a,uint32(dj))
if dk== -1{goto bG
}
dD=dk
bH: *_u8(a,uint32(di))=uint8(dD)
dE=bi+1
dF= *_i32(a,uint32(e)+4)
if dE<dF{bi=dE
goto bF
}
ha= *_i32(a,uint32(e)+8)
dG=dF
bn=ha
goto bE
bG:dl= *_i32(a,uint32(G+(e+df)))
dm= *_i32(a,uint32(G+(e+2064)))
dn= *_i32(a,uint32(G+(e+1040)))
do= *_i32(a,uint32(G+(e+16)))
g4= *_i32(a,uint32(b)+uint32(_consts[48]))
if g4==0{goto bI
}
ap=dn<<8+do<<16+dm+dl<<24
B: *_i32(a,uint32(dj))=ap
dD=ap
goto bH
bI:dp= -1
dq= *_i32(a,uint32(b)+12)
if dq<=0{ap=dp
goto B
}
dr=0
w=b+df
bj=dr
bk=dp
ao=dr
bl=1
bJ:g5= *_i32(a,uint32(w-3112))
if g5==0{goto bK
}
bm=bk
dA=ao
dB=bl
bL:dC=bj+1
if dq!=dC{w=w+4
bj=dC
bk=bm
ao=dA
bl=dB
goto bJ
}
ap=bm
goto B
bK:g6= *_i32(a,uint32(w-5160))
ds=g6-dn
g7= *_i32(a,uint32(w-6184))
dt=g7-do
g8= *_i32(a,uint32(w-4136))
du=g8-dm
g9= *_i32(a,uint32(w))
dv=g9-dl
dw=ds*ds+dt*dt+du*du+dv*dv
dx=bl|base.B2i32(dw<ao)
if dx!=0{goto bM
}
dy=ao
bN:if dx!=0{goto bO
}
dz=bk
bP:bm=dz
dA=dy
dB=0
goto bL
bM:dy=dw
goto bN
bO:dz=bj
goto bP
bw:dJ=0
aq=dJ
dK=dJ
bQ:H=e+aq
dL=16
ar=b+aq
hb= *_i32(a,uint32(ar+dL))
*_i32(a,uint32(H+dL))=hb
dM=2064
hc= *_i32(a,uint32(ar+dM))
*_i32(a,uint32(H+dM))=hc
dN=1040
hd= *_i32(a,uint32(ar+dN))
*_i32(a,uint32(H+dN))=hd
he= *_i32(a,uint32(ar)+uint32(_consts[49]))
*_i32(a,uint32(H+3088))=0
*_i32(a,uint32(H)+uint32(_consts[49]))=he
dO=dK+1
dP= *_i32(a,uint32(b)+12)
if dO<dP{aq=aq+4
dK=dO
goto bQ
}
I=dP
goto bx
by:dQ=I
bo=I<<2+e+3088
bR:dR=1
*_i32(a,uint32(bo))=dR
dS=dQ+dR
hg= *_i32(a,uint32(e)+12)
if dS<hg{dQ=dS
bo=bo+4
goto bR
}
hh= *_i32(a,uint32(b)+12)
dT=hh
goto bz
bA:if gR!=0{goto bS
}
dV=1752
bT:hi= *_i32(a,uint32(b)+4)
bp=hi
dW=dU
as=W
bU:if 0<bp{goto bV
}
d1=bp
bq=dW
bW:d2=as+1
if d2<bq{bp=d1
dW=bq
as=d2
goto bU
}
goto bB
bS:dV=1751
goto bT
bV:at=0
bX:dX=m.T0[dV].(func(*base.Module,int32,int32,int32)int32)(m,b,at,as)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
hk= *_i32(a,uint32(e)+4)
hl= *_i32(a,uint32(b)+uint32(_consts[48]))
if hl!=0{goto bY
}
au=dX<<2
hm= *_i32(a,uint32(b+1040+au))
hn= *_i32(a,uint32(au+(b+16)))
ho= *_i32(a,uint32(au+(b+2064)))
hp= *_i32(a,uint32(au+(b+6200)))
dY=hm<<8+hn<<16+ho+hp<<24
bZ:Fn2721(m,e,hk+(as^-1),at,dY)
a=m.M
dZ=at+1
d0= *_i32(a,uint32(b)+4)
if dZ<d0{at=dZ
goto bX
}
hq= *_i32(a,uint32(b)+8)
d1=d0
bq=hq
goto bW
bY:dY=dX
goto bZ
aQ:Fn2713(m,f)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
goto aR
aS:hy= *_i32(a,uint32(c)+uint32(_consts[53]))
*_i64(a,uint32(c)+uint32(_consts[53]))=4294967296
hz= *_i32(a,uint32(b)+uint32(_consts[54]))
*_i32(a,uint32(c)+uint32(_consts[54]))=hz
hA=m.G0
av=hA-1024
m.G0=av
hB= *_i32(a,uint32(c)+uint32(_consts[48]))
if hB!=0{goto C
}
hC= *_i32(a,uint32(b)+uint32(_consts[48]))
if hC!=0{goto C
}
base.MemoryFill(m,av,int32(255),int32(1024))
d3= *_i32(a,uint32(c)+8)
if 0<d3{goto b0
}
b1:ex= *_i32(a,uint32(b)+12)
if 0<ex{goto b2
}
L=ex
b3:hS= *_i32(a,uint32(c)+12)
if L<hS{goto b4
}
eI=L
b5: *_i32(a,uint32(c)+12)=eI
C:m.G0=av+1024
eJ= *_i32(a,uint32(b)+8)
if 0<eJ{goto b6
}
b7: *_i32(a,uint32(c)+uint32(_consts[53]))=hy
goto aT
b0:d4=6200
hD= *_i32(a,uint32(c)+4)
br=hD
d5=d3
bs=0
b8:if 0<br{goto b9
}
ev=br
by=d5
ca:ew=bs+1
if ew<by{br=ev
d5=by
bs=ew
goto b8
}
goto b1
b9:bt=0
cb:hE= *_i32(a,uint32(c))
d6=2
hF= *_i32(a,uint32(hE+bs<<(uint(d6)%32)))
d7=hF+bt
hG=int32(*_u8(a,uint32(d7)))
J=hG<<(uint(d6)%32)
d8=av+J
d9= *_i32(a,uint32(d8))
if d9== -1{goto cc
}
es=d9
cd: *_u8(a,uint32(d7))=uint8(es)
et=bt+1
eu= *_i32(a,uint32(c)+4)
if et<eu{bt=et
goto cb
}
hN= *_i32(a,uint32(c)+8)
ev=eu
by=hN
goto ca
cc:ea= *_i32(a,uint32(J+(c+d4)))
eb= *_i32(a,uint32(J+(c+2064)))
ec= *_i32(a,uint32(J+(c+1040)))
ed= *_i32(a,uint32(J+(c+16)))
hH= *_i32(a,uint32(b)+uint32(_consts[48]))
if hH==0{goto ce
}
ax=ec<<8+ed<<16+eb+ea<<24
D: *_i32(a,uint32(d8))=ax
es=ax
goto cd
ce:ee= -1
ef= *_i32(a,uint32(b)+12)
if ef<=0{ax=ee
goto D
}
eg=0
x=b+d4
bu=eg
bv=ee
aw=eg
bw=1
cf:hI= *_i32(a,uint32(x-3112))
if hI==0{goto cg
}
bx=bv
ep=aw
eq=bw
ch:er=bu+1
if ef!=er{x=x+4
bu=er
bv=bx
aw=ep
bw=eq
goto cf
}
ax=bx
goto D
cg:hJ= *_i32(a,uint32(x-5160))
eh=hJ-ec
hK= *_i32(a,uint32(x-6184))
ei=hK-ed
hL= *_i32(a,uint32(x-4136))
ej=hL-eb
hM= *_i32(a,uint32(x))
ek=hM-ea
el=eh*eh+ei*ei+ej*ej+ek*ek
em=bw|base.B2i32(el<aw)
if em!=0{goto ci
}
en=aw
cj:if em!=0{goto ck
}
eo=bv
cl:bx=eo
ep=en
eq=0
goto ch
ci:en=el
goto cj
ck:eo=bu
goto cl
b2:ey=0
ay=ey
ez=ey
cm:K=c+ay
eA=16
az=b+ay
hO= *_i32(a,uint32(az+eA))
*_i32(a,uint32(K+eA))=hO
eB=2064
hP= *_i32(a,uint32(az+eB))
*_i32(a,uint32(K+eB))=hP
eC=1040
hQ= *_i32(a,uint32(az+eC))
*_i32(a,uint32(K+eC))=hQ
hR= *_i32(a,uint32(az)+uint32(_consts[49]))
*_i32(a,uint32(K+3088))=0
*_i32(a,uint32(K)+uint32(_consts[49]))=hR
eD=ez+1
eE= *_i32(a,uint32(b)+12)
if eD<eE{ay=ay+4
ez=eD
goto cm
}
L=eE
goto b3
b4:eF=L
bz=L<<2+c+3088
cn:eG=1
*_i32(a,uint32(bz))=eG
eH=eF+eG
hT= *_i32(a,uint32(c)+12)
if eH<hT{eF=eH
bz=bz+4
goto cn
}
hU= *_i32(a,uint32(b)+12)
eI=hU
goto b5
b6:if hu!=0{goto co
}
eK=1752
cp:hV= *_i32(a,uint32(b)+4)
eL=eJ
bA=hV
aA=W
cq:if 0<bA{goto cr
}
bD=eL
eS=bA
cs:eT=aA+1
if eT<bD{eL=bD
bA=eS
aA=eT
goto cq
}
goto b7
co:eK=1751
goto cp
cr:eM= -1
bB=eM
bC=0
ct:eN=m.T0[eK].(func(*base.Module,int32,int32,int32)int32)(m,b,bC,aA)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
hX= *_i32(a,uint32(c)+4)
hY= *_i32(a,uint32(c)+8)
hZ= *_i32(a,uint32(b)+uint32(_consts[48]))
if hZ!=0{goto cu
}
aB=eN<<2
h0= *_i32(a,uint32(b+1040+aB))
h1= *_i32(a,uint32(aB+(b+16)))
h2= *_i32(a,uint32(aB+(b+2064)))
h3= *_i32(a,uint32(aB+(b+6200)))
eO=h0<<8+h1<<16+h2+h3<<24
cv:Fn2721(m,c,bB+hX,hY+(aA^eM),eO)
a=m.M
eP=1
eQ=bC+eP
eR= *_i32(a,uint32(b)+4)
if eQ<eR{bB=bB-eP
bC=eQ
goto ct
}
h4= *_i32(a,uint32(b)+8)
bD=h4
eS=eR
goto cs
cu:eO=eN
goto cv
aB:if p!=0{l=0
goto b
}
Fn2713(m,f)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
l=0
goto b
aC:h6=m.G0
j=h6-80
m.G0=j
eV= *_i32(a,uint32(f)+8)
eW= *_i32(a,uint32(f)+4)
y=j+16
fj=base.F64_promote_f32(b0)
fI=0
*_i64(a,uint32(y)+32)=fI
*_i64(a,uint32(y)+40)=fI
fk=base.F64_div(base.F64_mul(fj,float64(3.141592653589793)),float64(180))
fl=Fn37866(m,fk)
a=m.M
*_f64(a,uint32(y)+24)=fl
fm=Fn37892(m,fk)
a=m.M
*_f64(a,uint32(y)+8)=fm
*_f64(a,uint32(y))=fl
*_f64(a,uint32(y)+16)=base.F64_neg(fm)
*_i64(a,uint32(j)+64)=0
i3= *_i64(a,uint32(f)+4)
*_i64(a,uint32(j)+72)=i3
eX=2
h7=base.I32_div_s(eW,eX)
h8=base.I32_div_s(eV,eX)
eY=16
h9=Fn2601(m,j- -64,j+eY,j)
a=m.M
h=base.F64_mul(base.F64_div(fj,float64(180)),float64(3.141592653589793))
ia=m.G0
N=ia-eY
m.G0=N
bE=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32))&2147483647
if uint32(bE)<=1072243195{goto cw
}
if 2146435072<=uint32(bE){goto cx
}
ib=Fn37864(m,h,N)
a=m.M
aL= *_f64(a,uint32(N)+8)
aM= *_f64(a,uint32(N))
switch ib&3-1{case 0:goto cy
case 1:goto cz
case 2:goto cA
default:}
iJ=Fn37865(m,aM,aL,1)
a=m.M
q=iJ
f:m.G0=N+16
ic=m.G0
O=ic-16
m.G0=O
bF=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32))&2147483647
if uint32(bF)<=1072243195{goto cB
}
if 2146435072<=uint32(bF){r=base.F64_sub(h,h)
goto g
}
id=Fn37864(m,h,O)
a=m.M
aN= *_f64(a,uint32(O)+8)
aO= *_f64(a,uint32(O))
switch id&3-1{case 0:goto cC
case 1:goto cD
case 2:goto cE
default:}
iO=Fn37863(m,aO,aN)
a=m.M
r=iO
g:m.G0=O+16
aC= *_i32(a,uint32(j)+8)
aD= *_i32(a,uint32(j)+12)
P=Fn2712(m,aC,aD)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
if P==0{goto o
}
*_i32(a,uint32(P)+uint32(_consts[51]))=1
if aD==0{goto o
}
if aC==0{goto o
}
eZ= -2
ig=base.I32_div_s(aC,eZ)
ih=base.I32_div_s(aD,eZ)
e0=1
ii= *_i32(a,uint32(P)+uint32(_consts[52]))
aE=0
cF:fn=base.F64_convert_i32_s(aE+ih)
ij= *_i32(a,uint32(ii+aE<<2))
bG=ig
e1=aC
bH=ij
cG:fo=base.F64_convert_i32_s(bG)
bI=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(r,fn),base.F64_mul(q,fo)),base.F64_convert_i32_s(h8)),float64(0.5))))
if bI<=0{Q=g
goto k
}
if eV-e0<=bI{Q=g
goto k
}
bJ=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_add(base.F64_sub(base.F64_mul(r,fo),base.F64_mul(q,fn)),base.F64_convert_i32_s(h7)),float64(0.5))))
if bJ<=0{Q=g
goto k
}
if eW-e0<=bJ{Q=g
goto k
}
ik= *_i32(a,uint32(f)+uint32(_consts[52]))
e2=2
il= *_i32(a,uint32(ik+bI<<(uint(e2)%32)))
im= *_i32(a,uint32(il+bJ<<(uint(e2)%32)))
Q=im
k: *_i32(a,uint32(bH))=Q
e3=1
e4=e1-e3
if e4!=0{bG=bG+e3
e1=e4
bH=bH+4
goto cG
}
e5=aE+1
if e5!=aD{aE=e5
goto cF
}
o:m.G0=j+80
if p!=0{l=P
goto b
}
Fn2713(m,f)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
l=P
goto b
cw:if uint32(bE)<1045430272{q=h
goto f
}
iI=Fn37865(m,h,float64(0),0)
a=m.M
q=iI
goto f
cx:q=base.F64_sub(h,h)
goto f
cA:iM=Fn37863(m,aM,aL)
a=m.M
q=base.F64_neg(iM)
goto f
cz:iL=Fn37865(m,aM,aL,1)
a=m.M
q=base.F64_neg(iL)
goto f
cy:iK=Fn37863(m,aM,aL)
a=m.M
q=iK
goto f
cB:if uint32(bF)<1044816030{r=float64(1)
goto g
}
iN=Fn37863(m,h,float64(0))
a=m.M
r=iN
goto g
cE:iR=Fn37865(m,aO,aN,1)
a=m.M
r=iR
goto g
cD:iQ=Fn37863(m,aO,aN)
a=m.M
r=base.F64_neg(iQ)
goto g
cC:iP=Fn37865(m,aO,aN,1)
a=m.M
r=base.F64_neg(iP)
goto g
aD:if uint32(bK)<1045430272{s=i
goto d
}
iS=Fn37865(m,i,float64(0),0)
a=m.M
s=iS
goto d
aE:s=base.F64_sub(i,i)
goto d
aH:iW=Fn37863(m,aQ,aP)
a=m.M
s=base.F64_neg(iW)
goto d
aG:iV=Fn37865(m,aQ,aP,1)
a=m.M
s=base.F64_neg(iV)
goto d
aF:iU=Fn37863(m,aQ,aP)
a=m.M
s=iU
goto d
aI:if uint32(bL)<1044816030{t=float64(1)
goto e
}
iX=Fn37863(m,i,float64(0))
a=m.M
t=iX
goto e
aL:i1=Fn37865(m,aS,aR,1)
a=m.M
t=i1
goto e
aK:i0=Fn37863(m,aS,aR)
a=m.M
t=base.F64_neg(i0)
goto e
aJ:iZ=Fn37865(m,aS,aR,1)
a=m.M
t=base.F64_neg(iZ)
goto e
aO:Fn2713(m,f)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
goto aP
ae: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn4608(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ar,as,at,c,au,I,av,aw,ax,ay,o,p,az,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI,J,aJ,aK,aL,aM,aN,aO,aP,aQ,K int32
var aR,aS,aT,aU,L,aV,aW,aX,aY,j,aZ,a0,N,O,a1,a2 int32
var a3,a4,P,Q,R,a5,a6,a7,a8,S,a9,ba,bb,bc,h,i int32
var f,q,r,s,T,U,t,u,V,bd,be,bf,bg,bh,W,k int32
var X,v,w,Y,x,Z,y,z,bi,l,bj,bk,bl,bm,bn,bo int32
var bp,bq,aa,br,bs,bt,bu,ab,ac,ad,bv,bw,bx,by,bz,bA int32
var A,ae,bB,bC,bD,bE,n,g,b,af,bF,B,ag,C,D,ah int32
var E,ai,F,G,bG,H,bH,bI,bJ,bK,aj,bL,bM,bN,bO,bP int32
var ak,al,am,bQ,bR,bS,bT,an,bU,bV,bW,bX,ao,bY,bZ,b0 int32
var b1,ap,b2,b3,b4,b5,aq,b6,b7,b8,b9,d,e,ca int32
ar=m.G0
as=m.G4
if ar-as<65536{goto q
}
at=m.G0
m.G0=at-32
c= *_i32(a,uint32(l1)+28)
switch c&15-1{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8:goto z
default:}
au= *_i32(a,uint32(l1)+36)
I= *_i32(a,uint32(au))
if uint32(l0)<=127{goto A
}
switch I-30{case 0:goto B
default:case 7:goto C
}
L= -1
aV= *_i32(a,uint32(l1)+24)
aW= *_i32(a,uint32(l1)+16)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,L,aV)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if 0<=aX{goto a
}
d=L
d:e=d
e:ca=m.G0
m.G0=ca+32
return e
q:base.Wasm_trap_unreachable()
for{}
a:d=0
goto d
z:if l0==66{goto D
}
*_i32(a,uint32(l1)+28)=c& -16
aq= -1
b6= *_i32(a,uint32(l1)+24)
b7= *_i32(a,uint32(l1)+16)
b8=m.T0[b7].(func(*base.Module,int32,int32)int32)(m,aq,b6)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
if b8<0{d=aq
goto d
}
goto a
y:switch l0-80{case 0:goto E
case 1:goto F
default:}
*_i32(a,uint32(l1)+28)=c& -16
ap= -1
b2= *_i32(a,uint32(l1)+24)
b3= *_i32(a,uint32(l1)+16)
b4=m.T0[b3].(func(*base.Module,int32,int32)int32)(m,ap,b2)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
if 0<=b4{goto a
}
d=ap
goto d
x:if l0!=40{goto G
}
*_i32(a,uint32(l1)+28)=c+1
goto a
w:switch l0-36{case 0:goto H
default:case 4:goto I
}
*_i32(a,uint32(l1)+28)=c& -16
an= -1
bU= *_i32(a,uint32(l1)+24)
bV= *_i32(a,uint32(l1)+16)
bW=m.T0[bV].(func(*base.Module,int32,int32)int32)(m,an,bU)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
if 0<=bW{goto a
}
d=an
goto d
v: *_i32(a,uint32(l1)+28)=c& -16
if 93<uint32(l0-33){goto k
}
bP= *_i32(a,uint32(l1)+32)
ak=l0+bP*94
if 7807<uint32(ak-3135){goto k
}
al=int32(*_u16(a,uint32(ak<<1)+uint32(_consts[55])))
if al!=0{am=al
goto J
}
k:am= -1
J:bQ= *_i32(a,uint32(l1)+24)
bR= *_i32(a,uint32(l1)+16)
bS=m.T0[bR].(func(*base.Module,int32,int32)int32)(m,am,bQ)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
if 0<=bS{goto a
}
e= -1
goto e
u: *_i32(a,uint32(l1)+28)=c& -16
bz= *_i32(a,uint32(l1)+36)
bA= *_i32(a,uint32(bz))
if bA==30{goto K
}
A=l0
L:if uint32(A-127)<=4294967201{goto M
}
n= *_i32(a,uint32(l1)+32)
g=n-33
if g==7{goto i
}
if base.B2i32(g!=1)&base.B2i32(uint32(g)<5)!=0{goto i
}
if n&-4==44{goto i
}
if 16<uint32(n-110){goto N
}
i:switch g{case 0,7:b=base.B2i32(g!=0)
goto c
default:case 2,3,4:goto O
case 11:goto P
case 12:goto Q
case 13:goto R
case 14:goto S
case 77:goto T
case 78:goto U
case 79:goto V
case 80:goto W
case 81:goto X
case 82:goto Y
case 83:goto Z
case 84:goto aa
case 85:goto ab
case 86:goto ac
case 87:goto ad
case 88:goto ae
case 89:goto af
case 90:goto ag
case 91:goto ah
case 92:goto ai
case 93:goto aj
}
b=26
c:af=1
bF=int32(*_u16(a,uint32(b<<(uint(af)%32))+uint32(_consts[56])))
B=(b+n-bF)*94+(A-33)+5734
ag=int32(*_u16(a,uint32(B<<(uint(af)%32))+uint32(_consts[57])))
if ag!=0{H=ag
goto l
}
C=302
D=0
ak:ah=C+D
E=int32(uint32(ah)>>1)
ai=int32(*_u16(a,uint32(ah&-2)+uint32(_consts[58])))
if B<ai{goto al
}
if uint32(B)<=uint32(ai){goto am
}
F=C
G=E+1
an:if G<=F{C=F
D=G
goto ak
}
H= -1
l:bH= *_i32(a,uint32(l1)+24)
bI= *_i32(a,uint32(l1)+16)
bJ=m.T0[bI].(func(*base.Module,int32,int32)int32)(m,H,bH)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
if 0<=bJ{goto a
}
e= -1
goto e
t:ab=l0-161
if int32(1)<<(uint(ab)%32)&157!=0{goto ao
}
ac=0
ap:if ac!=0{goto m
}
if l0&-4==172{goto m
}
if 16<uint32(l0-238){goto aq
}
m: *_i32(a,uint32(l1)+28)=c+1
*_i32(a,uint32(l1)+32)=l0-128
goto a
s: *_i32(a,uint32(l1)+28)=0
if uint32(l0-161)<=62{goto ar
}
aa= -1
br= *_i32(a,uint32(l1)+24)
bs= *_i32(a,uint32(l1)+16)
bt=m.T0[bs].(func(*base.Module,int32,int32)int32)(m,aa,br)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
if 0<=bt{goto a
}
d=aa
goto d
r: *_i32(a,uint32(l1)+28)=c& -16
j= *_i32(a,uint32(l1)+32)
aZ= *_i32(a,uint32(l1)+36)
a0= *_i32(a,uint32(aZ))
switch a0-30{case 0:goto as
default:case 7:goto at
}
if uint32(l0-33)<94{h=l0
i=j
goto h
}
S= -1
a9= *_i32(a,uint32(l1)+24)
ba= *_i32(a,uint32(l1)+16)
bb=m.T0[ba].(func(*base.Module,int32,int32)int32)(m,S,a9)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
if 0<=bb{goto a
}
d=S
goto d
A:switch I-30{case 0:goto au
default:case 7:goto av
}
if l0==27{goto aw
}
switch c-128{case 0,16:goto ax
default:}
if l0==127{goto f
}
if uint32(l0)<33{goto f
}
if c!=160{goto f
}
*_i32(a,uint32(l1)+28)=164
*_i32(a,uint32(l1)+32)=l0
goto a
av:o= *_i32(a,uint32(l1)+24)
p= *_i32(a,uint32(l1)+16)
if l0!=126{goto ay
}
aB=m.T0[p].(func(*base.Module,int32,int32)int32)(m,8254,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if 0<=aB{goto a
}
e= -1
goto e
au:av= *_i32(a,uint32(l1)+24)
aw= *_i32(a,uint32(l1)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,l0,av)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if 0<=ax{goto a
}
e= -1
goto e
b:return 0
az:aD=m.T0[p].(func(*base.Module,int32,int32)int32)(m,l0,o)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if 0<=aD{goto a
}
e= -1
goto e
ay:if l0!=92{goto az
}
az=m.T0[p].(func(*base.Module,int32,int32)int32)(m,165,o)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if 0<=az{goto a
}
e= -1
goto e
aw: *_i32(a,uint32(l1)+28)=c+6
goto a
f:aF= *_i32(a,uint32(l1)+24)
aG= *_i32(a,uint32(l1)+16)
aH=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,l0,aF)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
if 0<=aH{goto a
}
e= -1
goto e
ax:if uint32(l0)<33{goto f
}
if l0==127{goto f
}
*_i32(a,uint32(l1)+32)=l0
if c!=144{*_i32(a,uint32(l1)+28)=c+5
goto a
}
*_i32(a,uint32(l1)+28)=145
goto a
C:if uint32(l0-161)<=62{goto aA
}
if l0==160{goto n
}
if 123<uint32(l0-129){goto n
}
*_i32(a,uint32(l1)+32)=l0
*_i32(a,uint32(l1)+28)=1
goto a
B:if uint32(l0-161)<=93{goto aB
}
switch l0-142{case 0:goto aC
case 1:goto aD
default:}
J= -1
aJ= *_i32(a,uint32(l1)+24)
aK= *_i32(a,uint32(l1)+16)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,J,aJ)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if 0<=aL{goto a
}
d=J
goto d
aB: *_i32(a,uint32(l1)+32)=l0
*_i32(a,uint32(l1)+28)=1
goto a
aD: *_i32(a,uint32(l1)+28)=3
goto a
aC: *_i64(a,uint32(l1)+28)=609885356034
goto a
aA:aN= *_i32(a,uint32(l1)+24)
aO= *_i32(a,uint32(l1)+16)
aP=m.T0[aO].(func(*base.Module,int32,int32)int32)(m,l0+65216,aN)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if 0<=aP{goto a
}
e= -1
goto e
n:K= -1
aR= *_i32(a,uint32(l1)+24)
aS= *_i32(a,uint32(l1)+16)
aT=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,K,aR)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if 0<=aT{goto a
}
d=K
goto d
h:f=i<<8|h
if uint32(f-9335)<5{goto g
}
if uint32(f-9591)<8{goto g
}
if f==9848{goto g
}
if f==11076{goto g
}
if f&-8==11080{goto g
}
if 1<uint32(f-11109){goto o
}
g:q=0
r=24
aE:s=q+r
T=int32(uint32(s)>>1)
U=int32(*_u16(a,uint32(s&-2)+uint32(_consts[59])))
if f<U{goto aF
}
if uint32(f)<=uint32(U){goto aG
}
t=T+1
u=r
aH:if t<=u{q=t
r=u
goto aE
}
o:k=i*94+h-3135
if uint32(k)<=11279{goto aI
}
aJ:v=302
w=0
aK:Y=v+w
x=int32(uint32(Y)>>1)
Z=int32(*_u16(a,uint32(Y&-2)+uint32(_consts[58])))
if k<Z{goto aL
}
if uint32(k)<=uint32(Z){goto aM
}
y=v
z=x+1
aN:if z<=y{v=y
w=z
goto aK
}
l= -1
j:bj= *_i32(a,uint32(l1)+24)
bk= *_i32(a,uint32(l1)+16)
bl=m.T0[bk].(func(*base.Module,int32,int32)int32)(m,l,bj)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if 0<=bl{goto a
}
e= -1
goto e
aO:h=l0-126
i=Q+1
goto h
at:if l0==127{goto p
}
if 188<uint32(l0+-64){goto p
}
if j<160{goto aP
}
P= -353
aQ:Q=j<<1+P
if 158<uint32(l0){goto aO
}
h=l0+base.B2i32(uint32(l0)<127)-32
i=Q
goto h
as:if uint32(l0-161)<=93{goto aR
}
O= -1
a1= *_i32(a,uint32(l1)+24)
a2= *_i32(a,uint32(l1)+16)
a3=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,O,a1)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if 0<=a3{goto a
}
d=O
goto d
aR:N=128
h=l0-N
i=j-N
goto h
p:R= -1
a5= *_i32(a,uint32(l1)+24)
a6= *_i32(a,uint32(l1)+16)
a7=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,R,a5)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
if 0<=a7{goto a
}
d=R
goto d
aP:P= -225
goto aQ
aG:V=s&2147483646<<1
bd=int32(*_u16(a,uint32(V)+uint32(_consts[60])))
be= *_i32(a,uint32(l1)+24)
bf= *_i32(a,uint32(l1)+16)
bg=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,bd,be)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
if bg<0{goto aS
}
W=int32(*_u16(a,uint32(V)+uint32(_consts[61])))
if W!=0{l=W
goto j
}
goto o
aF:t=q
u=T-1
goto aH
aS:e= -1
goto e
aI:X=int32(*_u16(a,uint32(k<<1)+uint32(_consts[57])))
if X!=0{l=X
goto j
}
goto aJ
aM:bi=int32(*_u16(a,uint32(x<<1)+uint32(_consts[62])))
l=bi|131072
goto j
aL:y=x-1
z=w
goto aN
ar:bn= *_i32(a,uint32(l1)+24)
bo= *_i32(a,uint32(l1)+16)
bp=m.T0[bo].(func(*base.Module,int32,int32)int32)(m,l0+65216,bn)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if 0<=bp{goto a
}
e= -1
goto e
aq: *_i32(a,uint32(l1)+28)=0
ad= -1
bv= *_i32(a,uint32(l1)+24)
bw= *_i32(a,uint32(l1)+16)
bx=m.T0[bw].(func(*base.Module,int32,int32)int32)(m,ad,bv)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if 0<=bx{goto a
}
d=ad
goto d
ao:ac=base.B2i32(uint32(ab)<=7)
goto ap
K:A=l0-128
goto L
M:ae= -1
bB= *_i32(a,uint32(l1)+24)
bC= *_i32(a,uint32(l1)+16)
bD=m.T0[bC].(func(*base.Module,int32,int32)int32)(m,ae,bB)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
if 0<=bD{goto a
}
d=ae
goto d
N:aj= -1
bL= *_i32(a,uint32(l1)+24)
bM= *_i32(a,uint32(l1)+16)
bN=m.T0[bM].(func(*base.Module,int32,int32)int32)(m,aj,bL)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
if 0<=bN{goto a
}
d=aj
goto d
O:b=g
goto c
aj:b=25
goto c
ai:b=24
goto c
ah:b=23
goto c
ag:b=22
goto c
af:b=21
goto c
ae:b=20
goto c
ad:b=19
goto c
ac:b=18
goto c
ab:b=17
goto c
aa:b=16
goto c
Z:b=15
goto c
Y:b=14
goto c
X:b=13
goto c
W:b=12
goto c
V:b=11
goto c
U:b=10
goto c
T:b=9
goto c
S:b=8
goto c
R:b=7
goto c
Q:b=6
goto c
P:b=5
goto c
am:bG=int32(*_u16(a,uint32(E<<1)+uint32(_consts[62])))
H=bG|131072
goto l
al:F=E-1
G=D
goto an
I: *_i32(a,uint32(l1)+28)=c+3
goto a
H: *_i32(a,uint32(l1)+28)=c+1
goto a
aT: *_i32(a,uint32(l1)+28)=c& -16
ao= -1
bY= *_i32(a,uint32(l1)+24)
bZ= *_i32(a,uint32(l1)+16)
b0=m.T0[bZ].(func(*base.Module,int32,int32)int32)(m,ao,bY)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
if 0<=b0{goto a
}
d=ao
goto d
G:if l0!=66{goto aT
}
*_i32(a,uint32(l1)+28)=128
goto a
E: *_i32(a,uint32(l1)+28)=160
goto a
F: *_i32(a,uint32(l1)+28)=144
goto a
D: *_i32(a,uint32(l1)+28)=0
goto a
}
func Fn4934(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aE,bW,bX,bY,b,bZ,b0,aF,b1,b2,b3,b4,b5,b6,j,aG int32
var aH,b7,k,aI,J,x,b8,K,L,b9,aJ,N,O,P,aK,aL int32
var aM,Q,aN,R,ca,aO,S,cb,cc,cd,T,ce,cf,aP,U,V int32
var W,cg,aQ,X,aR,ch,ci,cj,ck,cl,cm,cn,c,Y,co,cp int32
var aS,cq,cr,cs,ct,l,y,cu,r,cv,aT,cw,aU,cx,aV,aW int32
var h,cy,cz,f,aX,cA,Z,aa,cB,cC,z,cD,aY,aZ,cE,a0 int32
var cF,d,cG,a1,cH,e,cI,ab,cJ,a2,ac,a3,A,B,a4,cK int32
var cL,a5,ad,a6,ae,af,cM,cN,ag,cO,a7,ah,a8,C,D,a9 int32
var cP,cQ,ba,ai,bb,aj,ak,bc,cR,cS,cT,al,cU,cV,bd,cW int32
var be,cX,bf,cY,bg,cZ,c0,c1,bh,bi,c2,c3,E,c4,c5,bj int32
var bk,c6,c7,c8,c9,da,db,bl,dc,dd,de,df,s,n,am,t int32
var dg,dh,an,ao,di,bm,dj,ap,aq,dk,bn,ar,bo,dl,bp,bq int32
var o,br,F,dm,dn,do,as,bs,bt,bu,dp,dq,dr,ds,dt,bv int32
var du,dv,bw,dw,G,i,bx,by,dx,dy,u,bz,dz,bA,dA,dB int32
var bB,dC,bC,dD,bD,bE,H,dE,bF,at,I,bG,bH,dF,bI,bJ int32
var bK,dG,dH,dI,dJ,au,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT int32
var dU,bL,bM,bN,bO,dV,dW,v,dX,av,w,dY,dZ,aw,ax,d0 int32
var bP,d1,ay,az,d2,bQ,aA,d3,d4,bR,d5,d6,d7,d8,aB,bS int32
var d9,ea,eb,ec,g int32
var q,ed,bT,ee,ef,aC,eg,bU,eh,ei,aD,ej,p,ek,el,bV int64
_,_,_,_,_,_,_=cc,cS,cU,dG,dI,ee,eh
aE=0
bW=m.G0
bX=m.G4
if bW-bX<65536{goto H
}
bY=m.G0
b=bY-192
m.G0=b
bZ=int32(*_u8(a,uint32(l1)+8))
switch bZ-6{case 0:goto I
default:case 2:goto J
}
*_i32(a,uint32(b))=8519989
Fn13870(m,1,9028436,b)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
g= -1
b:m.G0=b+192
return g
H:base.Wasm_trap_unreachable()
for{}
q:aG=int32(*_u8(a,uint32(l2)+8))
if aG==12{goto K
}
k=l2
aI=aG
L:if aI&255!=8{goto e
}
J= *_i32(a,uint32(j)+4)
x= *_i32(a,uint32(k))
b8= *_i32(a,uint32(x)+16)
K= *_i32(a,uint32(b8)+4)
if J!=K{goto M
}
N:ca= *_i32(a,uint32(k)+4)
aO= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+8)=aO
*_i32(a,uint32(l0)+4)=ca
*_i32(a,uint32(l0))=x
S=0
if aO&65280==S{g=S
goto b
}
cb= *_i32(a,uint32(x))
*_i32(a,uint32(x))=cb+1
g=S
goto b
J:b5= *_i32(a,uint32(l1))
b6= *_i32(a,uint32(b5)+16)
j=b6
goto q
I:b0= *_i32(a,uint32(l1))
aF=Fn12028(m,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if aF!=0{j=aF
goto q
}
b2= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=8519989
*_i32(a,uint32(b)+20)=b2+20
Fn13870(m,1,9002707,b+16)
a=m.M
b3=m.ExcPending
if b3==0{g= -1
goto b
}
a:return 0
e:cc=Fn11547(m,l0,j)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
T= *_i32(a,uint32(j)+228)
if T==0{goto f
}
ce=int32(*_u8(a,uint32(T)+4))
if ce&1==0{goto f
}
q=0
*_i64(a,uint32(b)+128)=q
*_i64(a,uint32(b)+160)=q
*_i64(a,uint32(b)+152)=q
*_i64(a,uint32(b)+136)=q
*_i64(a,uint32(b)+144)=q
*_i64(a,uint32(b)+168)=q
*_i32(a,uint32(b)+128)=48
*_i32(a,uint32(b)+124)=0
*_i32(a,uint32(b)+108)=T
cf= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+160)=cf
*_i32(a,uint32(b)+152)=b+176
aP= *(*int32)(unsafe.Add(a,_consts[63]))
if aP!=0{goto O
}
P:X=0
r: *_i32(a,uint32(b)+112)=X
aR= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+120)=aR
ch= *_i32(a,uint32(aR)+16)
*_i32(a,uint32(b)+116)=ch
ci=Fn12021(m,b+128,b+108)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci!= -1{goto f
}
ck=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if ck==1{goto Q
}
R:g= -1
goto b
K:aH= *_i32(a,uint32(l2))
b7=int32(*_u8(a,uint32(aH)+8))
k=aH
aI=b7
goto L
M:L= *_i32(a,uint32(J)+16)
b9= *_i32(a,uint32(K)+16)
if L!=b9{goto e
}
aJ=20
N=0
if L==N{R=N
goto s
}
O=J+aJ
P=K+aJ
aK=L
S:aL=int32(*_u8(a,uint32(O)))
aM=int32(*_u8(a,uint32(P)))
if aL==aM{goto T
}
R=aL-aM
s:if R!=0{goto e
}
goto N
T:Q=1
aN=aK-Q
if aN!=0{O=O+Q
P=P+Q
aK=aN
goto S
}
R=N
goto s
f:cn=int32(*_u8(a,uint32(k)+8))
if cn==7{goto U
}
bO= *_i32(a,uint32(l0))
dV= *_i32(a,uint32(bO)+20)
dW= *_i32(a,uint32(dV)+56)
v=m.T0[dW].(func(*base.Module,int32)int32)(m,bO)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(b)+128)=v
av=b+108
w= *_i32(a,uint32(v)+20)
dY=int32(*_u8(a,uint32(v)+8))
if dY&4!=0{goto V
}
if w!=0{goto W
}
*_i32(a,uint32(av))=0
t:d3=int32(*_u8(a,uint32(l0)+8))
switch d3-7{case 0:goto X
case 1:goto Y
default:aB=0
}
u:bS=0
d9=Fn4935(m,aB,l0,b+128,b+108,bS,k,bS)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9==0{goto g
}
eb=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if eb&1==0{goto g
}
*_i32(a,uint32(b)+80)=8519989
Fn13870(m,2,8857912,b+80)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
g:g=0
goto b
O:U=aP
Z:V= *_i32(a,uint32(U)+12)
if V!=0{goto aa
}
ab:aQ= *_i32(a,uint32(U)+32)
if aQ!=0{U=aQ
goto Z
}
goto P
aa:W= *_i32(a,uint32(V)+12)
cg=int32(*_u8(a,uint32(V)))
if cg!=1{X=W
goto r
}
if W!=0{X=W
goto r
}
goto ab
Q:cl= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+96)=8519989
*_i32(a,uint32(b)+100)=cl+20
Fn13870(m,2,9059604,b+96)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto R
U:c= *_i32(a,uint32(k))
Y=0
co=int32(*_u8(a,uint32(l0)+8))
switch co-7{case 0:goto ac
case 1:goto ad
default:l=aE
}
v:y= *_i32(a,uint32(c)+24)
if y<=0{g=Y
goto b
}
ed= *_i64(a,uint32(c)+40)
if ed==base.I64_extend_i32_u(y){goto ae
}
af: *_i32(a,uint32(b)+128)=0
r=Fn11440(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aT=0
Fn13253(m,r,y,aT,aT)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aU= *_i32(a,uint32(c)+20)
if aU!=0{goto ag
}
ah:bi= *_i32(a,uint32(l0))
c2= *_i32(a,uint32(bi)+20)
c3= *_i32(a,uint32(c2)+56)
E=m.T0[c3].(func(*base.Module,int32)int32)(m,bi)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(b)+128)=E
c5=int32(*_u8(a,uint32(l1)+8))
switch c5-7{case 0:goto ai
case 1:goto aj
default:n=E
}
h:am=b+108
t= *_i32(a,uint32(n)+20)
dg=int32(*_u8(a,uint32(n)+8))
if dg&4!=0{goto ak
}
if t!=0{goto al
}
*_i32(a,uint32(am))=0
w:bo= *_i32(a,uint32(c)+20)
if bo!=0{goto am
}
an:Fn13313(m,r)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn11459(m,r)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto g
ad:aS= *_i32(a,uint32(l0))
cq= *_i32(a,uint32(aS)+20)
cr= *_i32(a,uint32(cq)+56)
cs=m.T0[cr].(func(*base.Module,int32)int32)(m,aS)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
l=cs
goto v
ac:cp= *_i32(a,uint32(l0))
l=cp
goto v
ao:bw= *_i32(a,uint32(l)+20)
if bw==0{g=Y
goto b
}
dw= *_i32(a,uint32(l)+16)
G=0
i=dw
bx=aE
by=bw
p=0
ap:dx=int32(*_u8(a,uint32(l)+8))
if dx&4!=0{goto aq
}
dy= *_i32(a,uint32(i)+24)
u=dy
bz=i+32
ar:dz=int32(*_u8(a,uint32(i)+8))
if dz!=0{goto as
}
bM=G
bV=p
at:bN=by-1
if bN!=0{G=bM
i=bz
bx=u
by=bN
p=bV
goto ap
}
g=Y
goto b
ae:cu= *_i32(a,uint32(l)+24)
if y==cu{goto ao
}
goto af
ag:cx= *_i32(a,uint32(c)+16)
aV=0
aW=aU
h=cx
au:cy=int32(*_u8(a,uint32(c)+8))
if cy&4!=0{goto av
}
cz= *_i32(a,uint32(h)+24)
f=cz
aX=h+32
aw:cA=int32(*_u8(a,uint32(h)+8))
if cA==0{goto i
}
if f==0{goto i
}
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+16)
cB= *_i32(a,uint32(Z)+20)
cC= *_i32(a,uint32(cB)+56)
z=m.T0[cC].(func(*base.Module,int32)int32)(m,Z)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aY= *_i32(a,uint32(aa)+4)
aZ=20
cE= *_i32(a,uint32(aY)+16)
a0=f+aZ
cF= *_i32(a,uint32(f)+16)
d=Fn11836(m,aY+aZ,cE,a0,cF,1)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
a1=1
cH= *_i32(a,uint32(f)+16)
e=Fn11836(m,9511338,a1,a0,cH,a1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
bT= *_i64(a,uint32(d)+8)
if bT==0{goto ax
}
aC=bT
ay:ab= *_i32(a,uint32(z)+16)
cJ= *_i32(a,uint32(z)+12)
a2= *_i32(a,uint32(ab+(cJ|base.I32_wrap_i64(aC))<<2))
if a2== -1{goto az
}
ac=a2+ab
a3= *_i32(a,uint32(ac)+24)
if a3==d{ae=ac
goto x
}
A=ac
B=a3
aA:eg= *_i64(a,uint32(A)+16)
if eg!=aC{goto j
}
if B==0{goto j
}
a4= *_i32(a,uint32(B)+16)
cK= *_i32(a,uint32(d)+16)
if a4!=cK{goto j
}
cL=Fn37983(m,B+20,d+20,a4)
a=m.M
if cL==0{ae=A
goto x
}
j:a5= *_i32(a,uint32(A)+12)
if a5== -1{goto aB
}
ad=a5+ab
a6= *_i32(a,uint32(ad)+24)
if a6!=d{A=ad
B=a6
goto aA
}
ae=ad
x:af=ae
y:if af!=0{goto aC
}
bU= *_i64(a,uint32(e)+8)
if bU==0{goto aD
}
aD=bU
aE:ag= *_i32(a,uint32(z)+16)
cO= *_i32(a,uint32(z)+12)
a7= *_i32(a,uint32(ag+(cO|base.I32_wrap_i64(aD))<<2))
if a7== -1{goto aF
}
ah=a7+ag
a8= *_i32(a,uint32(ah)+24)
if a8==e{aj=ah
goto z
}
C=ah
D=a8
aG:ej= *_i64(a,uint32(C)+16)
if ej!=aD{goto k
}
if D==0{goto k
}
a9= *_i32(a,uint32(D)+16)
cP= *_i32(a,uint32(e)+16)
if a9!=cP{goto k
}
cQ=Fn37983(m,D+20,e+20,a9)
a=m.M
if cQ==0{aj=C
goto z
}
k:ba= *_i32(a,uint32(C)+12)
if ba== -1{goto aH
}
ai=ba+ag
bb= *_i32(a,uint32(ai)+24)
if bb!=e{C=ai
D=bb
goto aG
}
aj=ai
z:ak=aj
A:bc= *_i32(a,uint32(l0))
if ak!=0{goto aI
}
cS=Fn13558(m,bc,f,h,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
al=1
B:cU=Fn13284(m,r,f,h)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
bd= *_i32(a,uint32(d)+4)
if bd&64!=0{goto l
}
cW= *_i32(a,uint32(d))
be=cW-1
*_i32(a,uint32(d))=be
if be!=0{goto l
}
if bd&128!=0{goto aJ
}
Fn11415(m,d)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
l:bf= *_i32(a,uint32(e)+4)
if bf&64!=0{goto m
}
cY= *_i32(a,uint32(e))
bg=cY-1
*_i32(a,uint32(e))=bg
if bg!=0{goto m
}
if bf&128!=0{goto aK
}
Fn11415(m,e)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
m:c0=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if al&c0!=1{goto i
}
*_i32(a,uint32(b)+64)=8519989
Fn13870(m,2,8857912,b- -64)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
i:bh=aW-1
if bh!=0{aV=f
aW=bh
h=aX
goto au
}
goto ah
av:f=aV
aX=h+16
goto aw
ax:ee=Fn13772(m,d)
a=m.M
ef= *_i64(a,uint32(d)+8)
aC=ef
goto ay
az:af=0
goto y
aB:af=0
goto y
aC:cM= *_i32(a,uint32(l0))
Fn11630(m,aa,cM,f,h)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
al=0
goto B
aD:eh=Fn13772(m,e)
a=m.M
ei= *_i64(a,uint32(e)+8)
aD=ei
goto aE
aF:ak=0
goto A
aH:ak=0
goto A
aI:Fn11630(m,aa,bc,f,h)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
al=0
goto B
aJ:Fn38023(m,d)
a=m.M
goto l
aK:Fn38023(m,e)
a=m.M
goto m
c: *_i32(a,uint32(b)+128)=s
n=s
goto h
aj:bk= *_i32(a,uint32(l1))
c6= *_i32(a,uint32(bk)+20)
c7= *_i32(a,uint32(c6)+56)
c8=m.T0[c7].(func(*base.Module,int32)int32)(m,bk)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8==0{n=E
goto h
}
da=int32(*_u8(a,uint32(l1)+8))
switch da-7{case 0:goto aL
case 1:goto aM
default:s=0
goto c
}
ai:bj= *_i32(a,uint32(l1))
if bj!=0{s=bj
goto c
}
n=E
goto h
aM:bl= *_i32(a,uint32(l1))
dc= *_i32(a,uint32(bl)+20)
dd= *_i32(a,uint32(dc)+56)
de=m.T0[dd].(func(*base.Module,int32)int32)(m,bl)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
s=de
goto c
aL:db= *_i32(a,uint32(l1))
s=db
goto c
n: *_i32(a,uint32(am))=ar
goto w
C:ar=t
goto n
al:dj= *_i32(a,uint32(n)+16)
ap=0
aq=dj+8
aN:dk=int32(*_u8(a,uint32(aq)))
if dk!=0{ar=ap
goto n
}
bn=ap+1
if t!=bn{ap=bn
aq=aq+32
goto aN
}
goto C
aO:dh= *_i32(a,uint32(n)+16)
an=0
ao=dh+8
aP:di=int32(*_u8(a,uint32(ao)))
if di!=0{ar=an
goto n
}
bm=an+1
if t!=bm{an=bm
ao=ao+16
goto aP
}
goto C
ak:if t!=0{goto aO
}
*_i32(a,uint32(am))=0
goto w
am:dl= *_i32(a,uint32(c)+16)
bp=0
bq=bo
o=dl
br=bp
F=bp
aQ:dm=int32(*_u8(a,uint32(c)+8))
if dm&4!=0{goto aR
}
dn= *_i32(a,uint32(o)+16)
do= *_i32(a,uint32(o)+24)
as=do
bs=F
bt=dn
bu=o+32
aS:dp=int32(*_u8(a,uint32(o)+8))
if dp==0{goto d
}
if as!=0{goto d
}
dq=Fn4935(m,l,l0,b+128,b+108,bt,o,r)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq==0{goto d
}
ds=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if ds&1==0{goto d
}
*_i32(a,uint32(b)+48)=8519989
Fn13870(m,2,8857912,b+48)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
d:bv=bq-1
if bv!=0{bq=bv
o=bu
br=as
F=bs
goto aQ
}
goto an
aR:as=br
bs=F+1
bt=F
bu=o+16
goto aS
aq:u=bx
bz=i+16
goto ar
as:bA=0
dA=int32(*_u8(a,uint32(c)+8))
if dA&4!=0{goto aT
}
bC= *_i32(a,uint32(c)+16)
dD= *_i32(a,uint32(c)+12)
bD= *_i32(a,uint32(bC+(dD|base.I32_wrap_i64(p))<<2))
if bD== -1{at=bA
goto o
}
bE=bD
aU:H=bE+bC
el= *_i64(a,uint32(H)+16)
if el!=p{goto D
}
dE= *_i32(a,uint32(H)+24)
if dE!=0{goto D
}
I=H
E:bG=int32(*_u8(a,uint32(i)+8))
if bG==12{goto aV
}
bI=i
bJ=bG
aW:switch bJ&255-7{case 0:bK=3671
goto F
case 1:goto aX
default:}
dI=Fn11837(m,u,b+108,b+176,b+104)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if G==0{goto aY
}
au=G
aZ:dK=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,b+128,bI,I)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if dK!=0{goto a0
}
dO= *_i32(a,uint32(l0))
Fn11630(m,j,dO,u,b+128)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn13803(m,b+128)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bL=au
a1:bM=bL
bV=p+1
goto at
o:I=at
goto E
aT:ek=int64(*_u32(a,uint32(c)+20))
if uint64(p)<uint64(ek){goto a2
}
a3:I=0
goto E
a2:dB= *_i32(a,uint32(c)+16)
bB=dB+base.I32_wrap_i64(p)<<4
dC=int32(*_u8(a,uint32(bB)+8))
if dC!=0{at=bB
goto o
}
goto a3
a4:at=bA
goto o
D:bF= *_i32(a,uint32(H)+12)
if bF!= -1{bE=bF
goto aU
}
goto a4
aY:dR= *_i32(a,uint32(l0))
dS= *_i32(a,uint32(b)+176)
dT= *_i32(a,uint32(b)+104)
Fn11631(m,j,dR,dS,dT,I)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bL=0
goto a1
F:dG=Fn11837(m,u,b+108,b+176,b+104)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
au=bK
goto aZ
aX:bK=3672
goto F
aV:bH= *_i32(a,uint32(i))
dF=int32(*_u8(a,uint32(bH)+8))
bI=bH
bJ=dF
goto aW
a0:dM=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if dM==1{goto a5
}
a6:g= -1
goto b
a5: *_i32(a,uint32(b)+32)=8519989
Fn13870(m,2,8520012,b+32)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto a6
p: *_i32(a,uint32(av))=aA
goto t
G:aA=w
goto p
W:d1= *_i32(a,uint32(v)+16)
ay=0
az=d1+8
a7:d2=int32(*_u8(a,uint32(az)))
if d2!=0{aA=ay
goto p
}
bQ=ay+1
if w!=bQ{ay=bQ
az=az+32
goto a7
}
goto G
a8:dZ= *_i32(a,uint32(v)+16)
aw=0
ax=dZ+8
a9:d0=int32(*_u8(a,uint32(ax)))
if d0!=0{aA=aw
goto p
}
bP=aw+1
if w!=bP{aw=bP
ax=ax+16
goto a9
}
goto G
V:if w!=0{goto a8
}
*_i32(a,uint32(av))=0
goto t
Y:bR= *_i32(a,uint32(l0))
d5= *_i32(a,uint32(bR)+20)
d6= *_i32(a,uint32(d5)+56)
d7=m.T0[d6].(func(*base.Module,int32)int32)(m,bR)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
aB=d7
goto u
X:d4= *_i32(a,uint32(l0))
aB=d4
goto u
}
func Fn4935(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bJ,c,b,aM,D,p,bK,aN,O,bL,P,Q,bM,aO,R,bN int32
var S,T,bO,aP,G,aQ,bP,aR,aS,q,aT,bQ,bR,bS,bT,bU int32
var bV,n,U,bW,aU,V,aV,H,I,aW,bX,bY,aX,W,aY,X int32
var r,bZ,b0,b1,aZ,b2,b3,b4,b5,o,a0,b6,b7,a1,b8,a2 int32
var b9,a3,a4,J,ca,a5,Y,K,a6,cb,cc,cd,ce,cf,cg,d int32
var s,ch,a7,ci,Z,aa,cj,a8,ck,ab,ac,cl,a9,i,ba,cm int32
var cn,ad,ae,co,bb,af,ag,cp,bc,t,bd,cq,cr,cs,ct,e int32
var u,cu,be,cv,ah,ai,cw,bf,cx,aj,ak,cy,bg,j,bh,cz int32
var cA,al,am,cB,bi,an,ao,cC,bj,v,bk,cD,cE,cF,cG,f int32
var w,cH,bl,cI,ap,aq,cJ,bm,cK,ar,as,cL,bn,k,bo,cM int32
var cN,at,au,cO,bp,av,aw,cP,bq,x,br,cQ,cR,cS,cT,g int32
var y,cU,bs,cV,ax,ay,cW,bt,cX,az,aA,cY,bu,l,bv,cZ int32
var c0,aB,aC,c1,bw,aD,aE,c2,bx,z,by,E,A,c3,bz,aF int32
var c4,aG,aH,c5,bA,aI,c6,aJ,aK,c7,bB,L,bC,c8,bD,bE int32
var B,bF,C,c9,F,da,db,dc,bG,dd,bH,de,h int32
var df,bI,dg,dh,aL,di,N,dj,dk,dl int64
_,_,_=bR,db,dg
bJ=m.G0
c=bJ-48
m.G0=c
b= *_i32(a,uint32(l2))
if b!=0{goto B
}
C: *_i32(a,uint32(c)+40)=4
*_i64(a,uint32(c)+32)=base.I64_extend_i32_u(l4)
C=Fn13655(m,c+32)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
F=0
da= *_i32(a,uint32(l1))
db=Fn13558(m,da,C,l5,F)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
bG= *_i32(a,uint32(C)+4)
if bG&64!=0{h=F
goto b
}
dd= *_i32(a,uint32(C))
bH=dd-1
*_i32(a,uint32(C))=bH
if bH!=0{h=F
goto b
}
if bG&128!=0{goto D
}
Fn11415(m,C)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
h=F
b:m.G0=c+48
return h
B:aM=c+16
D= *_i32(a,uint32(b)+20)
p= *_i32(a,uint32(l3))
bK= *_i32(a,uint32(b)+8)
aN=bK&4
if aN!=0{goto E
}
R=3
if uint32(D)<=uint32(p){q=R
goto c
}
bN= *_i32(a,uint32(b)+16)
S=p
T=bN+p<<5+8
F:bO=int32(*_u8(a,uint32(T)))
if bO!=0{G=S
aQ=R
goto o
}
aP=S+1
if D!=aP{S=aP
T=T+32
goto F
}
q=R
c:aT=q
G:if aT==1{goto p
}
H: *_i32(a,uint32(l2))=0
goto C
o:if uint32(D)<=uint32(G){q=aQ
goto c
}
if aN!=0{goto I
}
bP= *_i32(a,uint32(b)+16)
aR=bP+G<<5
aS= *_i32(a,uint32(aR)+24)
if aS!=0{goto J
}
df= *_i64(a,uint32(aR)+16)
*_i64(a,uint32(aM))=df
K:q=2
goto c
E:O=3
if uint32(D)<=uint32(p){q=O
goto c
}
bL= *_i32(a,uint32(b)+16)
P=p
Q=bL+p<<4+8
L:bM=int32(*_u8(a,uint32(Q)))
if bM!=0{G=P
aQ=O
goto o
}
aO=P+1
if D!=aO{P=aO
Q=Q+16
goto L
}
q=O
goto c
I: *_i64(a,uint32(aM))=base.I64_extend_i32_u(G)
goto K
J: *_i32(a,uint32(c+28))=aS
aT=1
goto G
p:bQ= *_i32(a,uint32(c)+28)
bR=Fn11837(m,bQ,c+12,c+8,c+4)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if l6!=0{goto M
}
N:n= *_i32(a,uint32(c)+28)
bI= *_i64(a,uint32(n)+8)
if bI==0{goto O
}
aL=bI
P:U= *_i32(a,uint32(l0)+16)
bW= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(U+(bW|base.I32_wrap_i64(aL))<<2))
if aU== -1{goto Q
}
V=aU+U
aV= *_i32(a,uint32(V)+24)
if aV==n{X=V
goto q
}
H=V
I=aV
R:di= *_i64(a,uint32(H)+16)
if di!=aL{goto m
}
if I==0{goto m
}
aW= *_i32(a,uint32(I)+16)
bX= *_i32(a,uint32(n)+16)
if aW!=bX{goto m
}
bY=Fn37983(m,I+20,n+20,aW)
a=m.M
if bY==0{X=H
goto q
}
m:aX= *_i32(a,uint32(H)+12)
if aX== -1{goto S
}
W=aX+U
aY= *_i32(a,uint32(W)+24)
if aY!=n{H=W
I=aY
goto R
}
X=W
q:r=X
r:if r==0{goto s
}
bZ=int32(*_u8(a,uint32(r)+8))
switch bZ-7{case 0:goto T
case 1:goto U
default:}
e= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(l3))
cu= *_i32(a,uint32(b)+8)
be=cu&4
if be!=0{goto V
}
if uint32(e)<=uint32(u){goto d
}
cx= *_i32(a,uint32(b)+16)
aj=u
ak=cx+u<<5+8
W:cy=int32(*_u8(a,uint32(ak)))
if cy!=0{j=aj
goto t
}
bg=aj+1
if e!=bg{aj=bg
ak=ak+32
goto W
}
d:bk= *_i32(a,uint32(l1))
cD= *_i32(a,uint32(bk)+16)
cE= *_i32(a,uint32(c)+8)
cF= *_i32(a,uint32(c)+4)
Fn11631(m,cD,bk,cE,cF,l5)
a=m.M
cG=m.ExcPending
if cG==0{h=0
goto b
}
a:return 0
s:g= *_i32(a,uint32(b)+20)
y= *_i32(a,uint32(l3))
cU= *_i32(a,uint32(b)+8)
bs=cU&4
if bs!=0{goto X
}
if uint32(g)<=uint32(y){goto e
}
cX= *_i32(a,uint32(b)+16)
az=y
aA=cX+y<<5+8
Y:cY=int32(*_u8(a,uint32(aA)))
if cY!=0{l=az
goto u
}
bu=az+1
if g!=bu{az=bu
aA=aA+32
goto Y
}
e:by=c+16
E= *_i32(a,uint32(b)+20)
A= *_i32(a,uint32(l3))
c3= *_i32(a,uint32(b)+8)
bz=c3&4
if bz!=0{goto Z
}
aI=3
if uint32(E)<=uint32(A){B=aI
goto f
}
c6= *_i32(a,uint32(b)+16)
aJ=A
aK=c6+A<<5+8
aa:c7=int32(*_u8(a,uint32(aK)))
if c7!=0{L=aJ
bC=aI
goto v
}
bB=aJ+1
if E!=bB{aJ=bB
aK=aK+32
goto aa
}
B=aI
f:bF=B
ab:if bF==1{goto p
}
goto H
M:bT= *_i32(a,uint32(c)+8)
bU= *_i32(a,uint32(c)+4)
bV=Fn13251(m,l6,bT,bU)
a=m.M
if bV!=0{goto s
}
goto N
O:dg=Fn13772(m,n)
a=m.M
dh= *_i64(a,uint32(n)+8)
aL=dh
goto P
Q:r=0
goto r
S:r=0
goto r
ac:f= *_i32(a,uint32(b)+20)
w= *_i32(a,uint32(l3))
cH= *_i32(a,uint32(b)+8)
bl=cH&4
if bl!=0{goto ad
}
if uint32(f)<=uint32(w){goto g
}
cK= *_i32(a,uint32(b)+16)
ar=w
as=cK+w<<5+8
ae:cL=int32(*_u8(a,uint32(as)))
if cL!=0{k=ar
goto w
}
bn=ar+1
if f!=bn{ar=bn
as=as+32
goto ae
}
g:br= *_i32(a,uint32(l1))
cQ= *_i32(a,uint32(br)+16)
cR= *_i32(a,uint32(c)+8)
cS= *_i32(a,uint32(c)+4)
Fn11631(m,cQ,br,cR,cS,c+32)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
h=0
goto b
U:cf=Fn4934(m,c+32,r,l5)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{goto af
}
d= *_i32(a,uint32(b)+20)
s= *_i32(a,uint32(l3))
ch= *_i32(a,uint32(b)+8)
a7=ch&4
if a7!=0{goto ag
}
if uint32(d)<=uint32(s){goto h
}
ck= *_i32(a,uint32(b)+16)
ab=s
ac=ck+s<<5+8
ah:cl=int32(*_u8(a,uint32(ac)))
if cl!=0{i=ab
goto x
}
a9=ab+1
if d!=a9{ab=a9
ac=ac+32
goto ah
}
h:bd= *_i32(a,uint32(l1))
cq= *_i32(a,uint32(bd)+16)
cr= *_i32(a,uint32(c)+8)
cs= *_i32(a,uint32(c)+4)
Fn11631(m,cq,bd,cr,cs,c+32)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
h=0
goto b
T:b0=int32(*_u8(a,uint32(l5)+8))
switch b0-7{case 0:goto ai
case 1:goto aj
default:o=0
}
y:N= *_i64(a,uint32(c)+16)
a0=0
b6=int32(*_u8(a,uint32(o)+8))
if b6&4!=0{goto ak
}
a2= *_i32(a,uint32(o)+16)
b9= *_i32(a,uint32(o)+12)
a3= *_i32(a,uint32(a2+(b9|base.I32_wrap_i64(N))<<2))
if a3== -1{Y=a0
goto n
}
a4=a3
al:J=a4+a2
dk= *_i64(a,uint32(J)+16)
if dk!=N{goto z
}
ca= *_i32(a,uint32(J)+24)
if ca!=0{goto z
}
K=J
A:if K==0{goto am
}
cd=Fn4933(m,c+32,r,K)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto ac
}
h= -1
goto b
aj:aZ= *_i32(a,uint32(l5))
b2= *_i32(a,uint32(aZ)+20)
b3= *_i32(a,uint32(b2)+56)
b4=m.T0[b3].(func(*base.Module,int32)int32)(m,aZ)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
o=b4
goto y
ai:b1= *_i32(a,uint32(l5))
o=b1
goto y
n:K=Y
goto A
ak:dj=int64(*_u32(a,uint32(o)+20))
if uint64(N)<uint64(dj){goto an
}
ao:K=0
goto A
an:b7= *_i32(a,uint32(o)+16)
a1=b7+base.I32_wrap_i64(N)<<4
b8=int32(*_u8(a,uint32(a1)+8))
if b8!=0{Y=a1
goto n
}
goto ao
ap:Y=a0
goto n
z:a5= *_i32(a,uint32(J)+12)
if a5!= -1{a4=a5
goto al
}
goto ap
am:a6= -1
cb=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if cb!=1{h=a6
goto b
}
*_i32(a,uint32(c))=8593607
Fn13870(m,2,8428596,c)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
h=a6
goto b
af:h= -1
goto b
x:if uint32(d)<=uint32(i){goto h
}
ba=d-1
if a7!=0{goto aq
}
if i==ba{t=d
goto i
}
cn= *_i32(a,uint32(b)+16)
af=cn+i<<5+40
ag=i+1
ar:cp=int32(*_u8(a,uint32(af)))
if cp==0{goto as
}
t=ag
i: *_i32(a,uint32(l3))=t
goto h
ag:if uint32(d)<=uint32(s){goto h
}
ci= *_i32(a,uint32(b)+16)
Z=s
aa=ci+s<<4+8
at:cj=int32(*_u8(a,uint32(aa)))
if cj!=0{i=Z
goto x
}
a8=Z+1
if d!=a8{Z=a8
aa=aa+16
goto at
}
goto h
au:ad=cm+i<<4+24
ae=i+1
av:co=int32(*_u8(a,uint32(ad)))
if co==0{goto aw
}
t=ae
goto i
aq:if i==ba{t=d
goto i
}
cm= *_i32(a,uint32(b)+16)
goto au
aw:bb=ae+1
if bb!=d{ad=ad+16
ae=bb
goto av
}
t=d
goto i
as:bc=ag+1
if bc!=d{af=af+32
ag=bc
goto ar
}
t=d
goto i
t:if uint32(e)<=uint32(j){goto d
}
bh=e-1
if be!=0{goto ax
}
if j==bh{v=e
goto j
}
cA= *_i32(a,uint32(b)+16)
an=cA+j<<5+40
ao=j+1
ay:cC=int32(*_u8(a,uint32(an)))
if cC==0{goto az
}
v=ao
j: *_i32(a,uint32(l3))=v
goto d
V:if uint32(e)<=uint32(u){goto d
}
cv= *_i32(a,uint32(b)+16)
ah=u
ai=cv+u<<4+8
aA:cw=int32(*_u8(a,uint32(ai)))
if cw!=0{j=ah
goto t
}
bf=ah+1
if e!=bf{ah=bf
ai=ai+16
goto aA
}
goto d
aB:al=cz+j<<4+24
am=j+1
aC:cB=int32(*_u8(a,uint32(al)))
if cB==0{goto aD
}
v=am
goto j
ax:if j==bh{v=e
goto j
}
cz= *_i32(a,uint32(b)+16)
goto aB
aD:bi=am+1
if bi!=e{al=al+16
am=bi
goto aC
}
v=e
goto j
az:bj=ao+1
if bj!=e{an=an+32
ao=bj
goto ay
}
v=e
goto j
w:if uint32(f)<=uint32(k){goto g
}
bo=f-1
if bl!=0{goto aE
}
if k==bo{x=f
goto k
}
cN= *_i32(a,uint32(b)+16)
av=cN+k<<5+40
aw=k+1
aF:cP=int32(*_u8(a,uint32(av)))
if cP==0{goto aG
}
x=aw
k: *_i32(a,uint32(l3))=x
goto g
ad:if uint32(f)<=uint32(w){goto g
}
cI= *_i32(a,uint32(b)+16)
ap=w
aq=cI+w<<4+8
aH:cJ=int32(*_u8(a,uint32(aq)))
if cJ!=0{k=ap
goto w
}
bm=ap+1
if f!=bm{ap=bm
aq=aq+16
goto aH
}
goto g
aI:at=cM+k<<4+24
au=k+1
aJ:cO=int32(*_u8(a,uint32(at)))
if cO==0{goto aK
}
x=au
goto k
aE:if k==bo{x=f
goto k
}
cM= *_i32(a,uint32(b)+16)
goto aI
aK:bp=au+1
if bp!=f{at=at+16
au=bp
goto aJ
}
x=f
goto k
aG:bq=aw+1
if bq!=f{av=av+32
aw=bq
goto aF
}
x=f
goto k
u:if uint32(g)<=uint32(l){goto e
}
bv=g-1
if bs!=0{goto aL
}
if l==bv{z=g
goto l
}
c0= *_i32(a,uint32(b)+16)
aD=c0+l<<5+40
aE=l+1
aM:c2=int32(*_u8(a,uint32(aD)))
if c2==0{goto aN
}
z=aE
l: *_i32(a,uint32(l3))=z
goto e
X:if uint32(g)<=uint32(y){goto e
}
cV= *_i32(a,uint32(b)+16)
ax=y
ay=cV+y<<4+8
aO:cW=int32(*_u8(a,uint32(ay)))
if cW!=0{l=ax
goto u
}
bt=ax+1
if g!=bt{ax=bt
ay=ay+16
goto aO
}
goto e
aP:aB=cZ+l<<4+24
aC=l+1
aQ:c1=int32(*_u8(a,uint32(aB)))
if c1==0{goto aR
}
z=aC
goto l
aL:if l==bv{z=g
goto l
}
cZ= *_i32(a,uint32(b)+16)
goto aP
aR:bw=aC+1
if bw!=g{aB=aB+16
aC=bw
goto aQ
}
z=g
goto l
aN:bx=aE+1
if bx!=g{aD=aD+32
aE=bx
goto aM
}
z=g
goto l
v:if uint32(E)<=uint32(L){B=bC
goto f
}
if bz!=0{goto aS
}
c8= *_i32(a,uint32(b)+16)
bD=c8+L<<5
bE= *_i32(a,uint32(bD)+24)
if bE!=0{goto aT
}
dl= *_i64(a,uint32(bD)+16)
*_i64(a,uint32(by))=dl
aU:B=2
goto f
Z:aF=3
if uint32(E)<=uint32(A){B=aF
goto f
}
c4= *_i32(a,uint32(b)+16)
aG=A
aH=c4+A<<4+8
aV:c5=int32(*_u8(a,uint32(aH)))
if c5!=0{L=aG
bC=aF
goto v
}
bA=aG+1
if E!=bA{aG=bA
aH=aH+16
goto aV
}
B=aF
goto f
aS: *_i64(a,uint32(by))=base.I64_extend_i32_u(L)
goto aU
aT: *_i32(a,uint32(c+28))=bE
bF=1
goto ab
D:Fn38023(m,C)
a=m.M
h=F
goto b
}
func Fn5172(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var S,bL,T,U,b,h,V,bM,bN,bO,bP,bQ,W,f,bR,X int32
var bS,bT,bU,bV,bW,bX,C,bY,D,Y,Z,aa,E,F,bZ,ab int32
var G,ac,ad,ae,H,I,b0,af,b1,i,ag,b2,b3,b4,b5,b6 int32
var ah,j,ai,b7,b8,b9,ca,cb,aj,y,cc,ak,al,am,cd,ce int32
var J,K,an,ao,ap,z,aq,ar,as,cf,L,at,au,av,aw,k int32
var ax,l,ay,cg,ch,ci,cj,ck,az,aA,n,aB,cl,cm,cn,co int32
var cp,aC,aD,cq,cr,N,aE,aF,aG,aH,o,aI,p,aJ,cs,ct int32
var cu,cv,cw,aK,aL,q,aM,cx,cy,cz,cA,cB,aN,aO,cC,O int32
var aP,aQ,aR,aS,aT,aU,P,aV,aW,g,r,aX,cD,cE,cF,cG int32
var aY,s,aZ,cH,cI,cJ,cK,cL,a0,t,a1,cM,cN,cO,cP,cQ int32
var a2,a3,a4,Q,a5,a6,a7,a8,a9,ba,A,bb,bc,e,u,bd int32
var cR,cS,cT,cU,be,v,bf,cV,cW,cX,cY,cZ,bg,bh,w,bi int32
var R,x,bj,c0,c1,c2,c3,c4,c5,B,bk,bl,bm,c6,bn,c7 int32
var bo,c8,bp,c9,bq,da,br,db,bs,dc,bt,dd,bu,de,bv,df int32
var bw,dg,bx,dh,by,di,c,bz,dj,bA,dk,bB,dl,bC,dm,bD int32
var dn,bE,bF,d,bG,do,bH,dp,bI,dq,bJ,bK,dr int32
S= *_i32(a,uint32(l0))
if S==0{goto x
}
bL= *_i32(a,uint32(l1)+316)
T=S-bL
*_i32(a,uint32(l0))=T
U=T
y:b=l3+U
h= *_i32(a,uint32(b)+4)
if h!=0{goto z
}
A:f= *_i32(a,uint32(b)+8)
if f!=0{goto B
}
C:Fn5173(m,b+48,l1,l2,l3,3885)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
D= *_i32(a,uint32(b)+32)
if D==0{goto c
}
Y= *_i32(a,uint32(l1)+316)
Z=D-Y
*_i32(a,uint32(b)+32)=Z
aa= *_i32(a,uint32(b)+24)
if aa<=0{goto c
}
if D!=Y{goto D
}
E=0
E:F=E
F:Fn5182(m,F,l1,l2,l3)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ab=F+16
if uint32(ab)<uint32(E+aa<<4){F=ab
goto F
}
c:G= *_i32(a,uint32(b)+36)
if G==0{goto d
}
ac= *_i32(a,uint32(l1)+316)
ad=G-ac
*_i32(a,uint32(b)+36)=ad
ae= *_i32(a,uint32(b)+28)
if ae==0{goto d
}
if G!=ac{goto G
}
H=0
H:I=H
I:Fn5182(m,I,l1,l2,l3)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
af=I+16
if uint32(af)<uint32(H+ae<<4){I=af
goto I
}
d:Fn5173(m,b+160,l1,l2,l3,3886)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
i= *_i32(a,uint32(b)+360)
if i!=0{goto J
}
K:j= *_i32(a,uint32(b)+356)
if j!=0{goto L
}
M:y= *_i32(a,uint32(b)+344)
if y==0{goto e
}
cc= *_i32(a,uint32(l1)+320)
if uint32(y)<=uint32(cc){goto e
}
ak= *_i32(a,uint32(l1)+316)
al=y-ak
*_i32(a,uint32(b)+344)=al
if y!=ak{goto N
}
am=0
O:Fn5173(m,am,l1,l2,l3,3887)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
e:Fn5173(m,b+104,l1,l2,l3,3888)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
J= *_i32(a,uint32(b)+224)
if J==0{goto f
}
K= *_i32(a,uint32(l1)+316)
an=J-K
*_i32(a,uint32(b)+224)=an
ao= *_i32(a,uint32(b)+24)
if ao==0{goto f
}
if J!=K{goto P
}
ap=0
Q:z=ap
aq=ao
R:ar= *_i32(a,uint32(z))
if ar!=0{goto S
}
T:as=aq-1
if as!=0{z=z+4
aq=as
goto R
}
f:cf= *_i32(a,uint32(b)+312)
if cf!=0{goto U
}
V:cr= *_i32(a,uint32(b)+316)
if cr==0{goto b
}
N= *_i32(a,uint32(b)+332)
if N!=0{goto W
}
aH=0
X:o=aH
aI=0
Y:p= *_i32(a,uint32(o))
if p!=0{goto Z
}
aa:aL=o+4
q= *_i32(a,uint32(aL))
if q!=0{goto ab
}
ac:aO=aI+1
cC= *_i32(a,uint32(b)+316)
if uint32(aO)<uint32(cC){o=o+8
aI=aO
goto Y
}
O= *_i32(a,uint32(b)+336)
if O==0{goto g
}
aP= *_i32(a,uint32(l1)+316)
aQ=O-aP
*_i32(a,uint32(b)+336)=aQ
aR=aQ+l3
aS= *_i32(a,uint32(aR))
if aS==0{goto g
}
if O!=aP{goto ad
}
aT=0
ae:aU=aS
P=aT
af:aV= *_i32(a,uint32(l1)+316)
aW=aU-aV
*_i32(a,uint32(P))=aW
g=aW+l3
r= *_i32(a,uint32(g))
if r!=0{goto ag
}
ah:s= *_i32(a,uint32(g)+4)
if s!=0{goto ai
}
aj:t= *_i32(a,uint32(g)+8)
if t!=0{goto ak
}
al:a3=P+4
a4= *_i32(a,uint32(a3))
if a4!=0{aU=a4
P=a3
goto af
}
g:Q= *_i32(a,uint32(b)+340)
if Q==0{goto b
}
a5= *_i32(a,uint32(l1)+316)
a6=Q-a5
*_i32(a,uint32(b)+340)=a6
a7=a6+l3
a8= *_i32(a,uint32(a7))
if a8==0{goto b
}
if Q!=a5{goto am
}
a9=0
an:ba=a8
A=a9
ao:bb= *_i32(a,uint32(l1)+316)
bc=ba-bb
*_i32(a,uint32(A))=bc
e=bc+l3
u= *_i32(a,uint32(e))
if u!=0{goto ap
}
aq:v= *_i32(a,uint32(e)+4)
if v!=0{goto ar
}
as:bh= *_i32(a,uint32(e)+8)
if bh!=0{goto at
}
au:bl= *_i32(a,uint32(A)+4)
if bl!=0{ba=bl
A=A+4
goto ao
}
b:bm= *_i32(a,uint32(b)+228)
if bm!=0{goto av
}
aw:bn= *_i32(a,uint32(b)+232)
if bn!=0{goto ax
}
ay:bo= *_i32(a,uint32(b)+236)
if bo!=0{goto az
}
aA:bp= *_i32(a,uint32(b)+240)
if bp!=0{goto aB
}
aC:bq= *_i32(a,uint32(b)+244)
if bq!=0{goto aD
}
aE:br= *_i32(a,uint32(b)+256)
if br!=0{goto aF
}
aG:bs= *_i32(a,uint32(b)+272)
if bs!=0{goto aH
}
aI:bt= *_i32(a,uint32(b)+276)
if bt!=0{goto aJ
}
aK:bu= *_i32(a,uint32(b)+252)
if bu!=0{goto aL
}
aM:bv= *_i32(a,uint32(b)+248)
if bv!=0{goto aN
}
aO:bw= *_i32(a,uint32(b)+264)
if bw!=0{goto aP
}
aQ:bx= *_i32(a,uint32(b)+260)
if bx!=0{goto aR
}
aS:by= *_i32(a,uint32(b)+268)
if by!=0{goto aT
}
aU:c= *_i32(a,uint32(b)+284)
if c!=0{goto aV
}
aW:d= *_i32(a,uint32(b)+288)
if d!=0{goto aX
}
aY: *_i64(a,uint32(b)+216)=0
*_i32(a,uint32(b)+40)=0
dr= *_i32(a,uint32(b)+296)
if dr!=0{goto aZ
}
a0:return
x:U=0
goto y
z:V= *(*int32)(unsafe.Add(a,_consts[65]))
bM= *_i32(a,uint32(V)+152)
if uint32(h)<uint32(bM){goto h
}
bN= *_i32(a,uint32(V)+156)
if uint32(bN)<=uint32(h){goto h
}
bO=Fn5171(m,h,l2)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
W=bO
a1: *_i32(a,uint32(b)+4)=W
goto A
h:bQ= *_i32(a,uint32(l1)+316)
W=h-bQ
goto a1
a:return
B:bR=int32(*_u8(a,uint32(b)+16))
if bR&8==0{goto a2
}
bX= *_i32(a,uint32(l1)+316)
C=f-bX
i: *_i32(a,uint32(b)+8)=C
goto C
a2:X= *(*int32)(unsafe.Add(a,_consts[65]))
bS= *_i32(a,uint32(X)+152)
if uint32(f)<uint32(bS){goto j
}
bT= *_i32(a,uint32(X)+156)
if uint32(bT)<=uint32(f){goto j
}
bU=Fn5171(m,f,l2)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
C=bU
goto i
j:bW= *_i32(a,uint32(l1)+316)
C=f-bW
goto i
D:E=l3+Z
goto E
G:H=l3+ad
goto H
J:ag= *(*int32)(unsafe.Add(a,_consts[65]))
b2= *_i32(a,uint32(ag)+152)
if uint32(i)<uint32(b2){goto k
}
b3= *_i32(a,uint32(ag)+156)
if uint32(b3)<=uint32(i){goto k
}
b4=Fn5171(m,i,l2)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
ah=b4
a3: *_i32(a,uint32(b)+360)=ah
goto K
k:b6= *_i32(a,uint32(l1)+316)
ah=i-b6
goto a3
L:ai= *(*int32)(unsafe.Add(a,_consts[65]))
b7= *_i32(a,uint32(ai)+152)
if uint32(j)<uint32(b7){goto l
}
b8= *_i32(a,uint32(ai)+156)
if uint32(b8)<=uint32(j){goto l
}
b9=Fn5171(m,j,l2)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aj=b9
a4: *_i32(a,uint32(b)+356)=aj
goto M
l:cb= *_i32(a,uint32(l1)+316)
aj=j-cb
goto a4
N:am=l3+al
goto O
P:ap=l3+an
goto Q
S: *_i32(a,uint32(z))=ar-K
goto T
U:L= *_i32(a,uint32(b)+328)
if L!=0{goto a5
}
aw=0
a6:k=aw
ax=0
a7:l= *_i32(a,uint32(k))
if l!=0{goto a8
}
a9:aA=k+4
n= *_i32(a,uint32(aA))
if n!=0{goto ba
}
bb:aD=ax+1
cq= *_i32(a,uint32(b)+312)
if uint32(aD)<uint32(cq){k=k+8
ax=aD
goto a7
}
goto V
a5:at= *_i32(a,uint32(l1)+316)
au=L-at
*_i32(a,uint32(b)+328)=au
if at!=L{goto bc
}
av=0
bd:aw=av
goto a6
bc:av=l3+au
goto bd
a8:ay= *(*int32)(unsafe.Add(a,_consts[65]))
cg= *_i32(a,uint32(ay)+152)
if uint32(l)<uint32(cg){goto m
}
ch= *_i32(a,uint32(ay)+156)
if uint32(ch)<=uint32(l){goto m
}
ci=Fn5171(m,l,l2)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
az=ci
be: *_i32(a,uint32(k))=az
goto a9
m:ck= *_i32(a,uint32(l1)+316)
az=l-ck
goto be
ba:aB= *(*int32)(unsafe.Add(a,_consts[65]))
cl= *_i32(a,uint32(aB)+152)
if uint32(n)<uint32(cl){goto n
}
cm= *_i32(a,uint32(aB)+156)
if uint32(cm)<=uint32(n){goto n
}
cn=Fn5171(m,n,l2)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aC=cn
bf: *_i32(a,uint32(aA))=aC
goto bb
n:cp= *_i32(a,uint32(l1)+316)
aC=n-cp
goto bf
W:aE= *_i32(a,uint32(l1)+316)
aF=N-aE
*_i32(a,uint32(b)+332)=aF
if aE!=N{goto bg
}
aG=0
bh:aH=aG
goto X
bg:aG=l3+aF
goto bh
Z:aJ= *(*int32)(unsafe.Add(a,_consts[65]))
cs= *_i32(a,uint32(aJ)+152)
if uint32(p)<uint32(cs){goto o
}
ct= *_i32(a,uint32(aJ)+156)
if uint32(ct)<=uint32(p){goto o
}
cu=Fn5171(m,p,l2)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aK=cu
bi: *_i32(a,uint32(o))=aK
goto aa
o:cw= *_i32(a,uint32(l1)+316)
aK=p-cw
goto bi
ab:aM= *(*int32)(unsafe.Add(a,_consts[65]))
cx= *_i32(a,uint32(aM)+152)
if uint32(q)<uint32(cx){goto p
}
cy= *_i32(a,uint32(aM)+156)
if uint32(cy)<=uint32(q){goto p
}
cz=Fn5171(m,q,l2)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aN=cz
bj: *_i32(a,uint32(aL))=aN
goto ac
p:cB= *_i32(a,uint32(l1)+316)
aN=q-cB
goto bj
ad:aT=aR
goto ae
ag:aX= *(*int32)(unsafe.Add(a,_consts[65]))
cD= *_i32(a,uint32(aX)+152)
if uint32(r)<uint32(cD){goto q
}
cE= *_i32(a,uint32(aX)+156)
if uint32(cE)<=uint32(r){goto q
}
cF=Fn5171(m,r,l2)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
aY=cF
bk: *_i32(a,uint32(g))=aY
goto ah
q:aY=r-aV
goto bk
ai:aZ= *(*int32)(unsafe.Add(a,_consts[65]))
cH= *_i32(a,uint32(aZ)+152)
if uint32(s)<uint32(cH){goto r
}
cI= *_i32(a,uint32(aZ)+156)
if uint32(cI)<=uint32(s){goto r
}
cJ=Fn5171(m,s,l2)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a0=cJ
bl: *_i32(a,uint32(g)+4)=a0
goto aj
r:cL= *_i32(a,uint32(l1)+316)
a0=s-cL
goto bl
ak:a1= *(*int32)(unsafe.Add(a,_consts[65]))
cM= *_i32(a,uint32(a1)+152)
if uint32(t)<uint32(cM){goto s
}
cN= *_i32(a,uint32(a1)+156)
if uint32(cN)<=uint32(t){goto s
}
cO=Fn5171(m,t,l2)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
a2=cO
bm: *_i32(a,uint32(g)+8)=a2
goto al
s:cQ= *_i32(a,uint32(l1)+316)
a2=t-cQ
goto bm
am:a9=a7
goto an
ap:bd= *(*int32)(unsafe.Add(a,_consts[65]))
cR= *_i32(a,uint32(bd)+152)
if uint32(u)<uint32(cR){goto t
}
cS= *_i32(a,uint32(bd)+156)
if uint32(cS)<=uint32(u){goto t
}
cT=Fn5171(m,u,l2)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
be=cT
bn: *_i32(a,uint32(e))=be
goto aq
t:be=u-bb
goto bn
ar:bf= *(*int32)(unsafe.Add(a,_consts[65]))
cV= *_i32(a,uint32(bf)+152)
if uint32(v)<uint32(cV){goto u
}
cW= *_i32(a,uint32(bf)+156)
if uint32(cW)<=uint32(v){goto u
}
cX=Fn5171(m,v,l2)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bg=cX
bo: *_i32(a,uint32(e)+4)=bg
goto as
u:cZ= *_i32(a,uint32(l1)+316)
bg=v-cZ
goto bo
at:w=e+12
bi=0
R=bh
bp:x= *_i32(a,uint32(w))
if x==0{B=R
goto v
}
bj= *(*int32)(unsafe.Add(a,_consts[65]))
c0= *_i32(a,uint32(bj)+152)
if uint32(x)<uint32(c0){goto w
}
c1= *_i32(a,uint32(bj)+156)
if uint32(c1)<=uint32(x){goto w
}
c2=Fn5171(m,x,l2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(w))=c2
c4= *_i32(a,uint32(e)+8)
B=c4
v:bk=bi+1
if uint32(bk)<uint32(B){w=w+4
bi=bk
R=B
goto bp
}
goto au
w:c5= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(w))=x-c5
B=R
goto v
av:c6= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+228)=bm-c6
goto aw
ax:c7= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+232)=bn-c7
goto ay
az:c8= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+236)=bo-c8
goto aA
aB:c9= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+240)=bp-c9
goto aC
aD:da= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+244)=bq-da
goto aE
aF:db= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+256)=br-db
goto aG
aH:dc= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+272)=bs-dc
goto aI
aJ:dd= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+276)=bt-dd
goto aK
aL:de= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+252)=bu-de
goto aM
aN:df= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+248)=bv-df
goto aO
aP:dg= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+264)=bw-dg
goto aQ
aR:dh= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+260)=bx-dh
goto aS
aT:di= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(b)+268)=by-di
goto aU
aV:bz= *_i32(a,uint32(c))
if bz!=0{goto bq
}
br:bA= *_i32(a,uint32(c)+20)
if bA!=0{goto bs
}
bt:bB= *_i32(a,uint32(c)+4)
if bB!=0{goto bu
}
bv:bC= *_i32(a,uint32(c)+12)
if bC!=0{goto bw
}
bx:bD= *_i32(a,uint32(c)+8)
if bD!=0{goto by
}
bz:bE= *_i32(a,uint32(l1)+316)
bF= *_i32(a,uint32(c)+16)
if bF!=0{goto bA
}
bB: *_i32(a,uint32(b)+284)=c-bE
goto aW
bq:dj= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(c))=bz-dj
goto br
bs:dk= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(c)+20)=bA-dk
goto bt
bu:dl= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(c)+4)=bB-dl
goto bv
bw:dm= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(c)+12)=bC-dm
goto bx
by:dn= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(c)+8)=bD-dn
goto bz
bA: *_i32(a,uint32(c)+16)=bF-bE
goto bB
aX:bG= *_i32(a,uint32(d))
if bG!=0{goto bC
}
bD:bH= *_i32(a,uint32(d)+4)
if bH!=0{goto bE
}
bF:bI= *_i32(a,uint32(d)+8)
if bI!=0{goto bG
}
bH:bJ= *_i32(a,uint32(l1)+316)
bK= *_i32(a,uint32(d)+12)
if bK!=0{goto bI
}
bJ: *_i32(a,uint32(b)+288)=d-bJ
goto aY
bC:do= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(d))=bG-do
goto bD
bE:dp= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(d)+4)=bH-dp
goto bF
bG:dq= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(d)+8)=bI-dq
goto bH
bI: *_i32(a,uint32(d)+12)=bK-bJ
goto bJ
aZ: *_i32(a,uint32(b)+296)=1
goto a0
}
func Fn7791(m*base.Module,l0 int32,l1 int32){a:=m.M
var aP,b,aQ,Y,aR,u,aS,v,f,aT,aU,w,aV,Z,aW,G int32
var H,aa,ab,ac,x,ad,y,ae,aX,I,aY,aZ,J,a0,a1,a2 int32
var af,a3,K,a4,ag,a5,a6,ah,ai,aj,ak,a7,o,d,a8,al int32
var a9,ba,bb,bc,g,am,bd,be,L,an,bf,ao,bg,c,N,bh int32
var q,z,s,bi,bj,bk,bl,ap,aq,bm,ar,as,at,r,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,au,bw,bx,by,bz,av,bA,aw,bB int32
var A,B,bC,t,e,ax,O,bD,bE,bF,bG,h,P,bH,bI,Q int32
var ay,bJ,az,bK,aA,bL,bM,aB,C,bN,aC,bO,bP,bQ,i,bR int32
var bS,R,aD,bT,bU,bV,bW,bX,bY,bZ,j,b0,b1,S,aE,b2 int32
var b3,b4,b5,b6,b7,b8,b9,k,ca,cb,T,aF,cc,cd,aG,ce int32
var cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,l,ct int32
var cu,U,aH,cv,cw,cx,cy,cz,cA,cB,cC,n,cD,cE,V,aI int32
var cF,cG,cH,cI,aJ int32
var cJ,cK,W,aK,cL,aL,cM,cN,aM,cO,aN,cP,cQ,D,p,X int64
var aO,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,E,F int64
_=bx
aP=m.G0
b=aP-160
m.G0=b
aQ= *_i32(a,uint32(l0)+28)
if aQ!=3{goto u
}
v=l0+48
f= *(*int32)(unsafe.Add(a,_consts[66]))
aT=int32(*_u8(a,uint32(l0)+56))
if aT==8{goto v
}
I=f
w:if I==0{goto x
}
aZ= *_i32(a,uint32(I)+4)
ah=1
ai=v
aj=3
ak=aZ+20
y:Fn11503(m,aj,ah,ak,0,ai)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b:m.G0=b+160
return
u:Y=3
Fn11502(m,Y,Y)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
u=0
Fn11503(m,1,u,u,u,u)
a=m.M
aS=m.ExcPending
if aS==0{goto b
}
a:return
j:o= *_i32(a,uint32(v))
d=o-32
a8= *_i32(a,uint32(d))
if a8<0{goto z
}
W= *_i64(a,uint32(b)+144)
if W!=41{goto A
}
bC= *_i32(a,uint32(b)+136)
t=m.G0
e=t+ -64
m.G0=e
aN=0
*_i64(a,uint32(e)+56)=aN
*_i64(a,uint32(e)+48)=aN
if bC==50{goto B
}
aC=1
C:m.G0=e- -64
switch aC+1{case 0:goto D
case 1:goto b
default:}
cQ= *_i64(a,uint32(b)+144)
D=cQ
E:p= *_i64(a,uint32(b)+136)
if D!=6{goto k
}
if p!=13{goto k
}
*_i32(a,uint32(b)+156)=16
bO= *_i32(a,uint32(d))
bP=Fn14029(m,bO,6,13,b+96,b+156)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP!=0{goto F
}
bU=Fn13254(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bU
Fn11555(m,l1,8939413,4,b+96)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
d:J=l0- -64
a0=int32(*_u8(a,uint32(l0)+72))
if a0==4{goto G
}
a1=Fn11526(m,J,b+144,2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto l
}
af=0
Fn11503(m,9,2,af,af,J)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
v:if f==0{goto d
}
aU= *_i32(a,uint32(v))
w= *_i32(a,uint32(aU)+16)
if w==f{goto d
}
aV=int32(*_u8(a,uint32(f)+16))
if aV&1!=0{goto H
}
ac=w
I:x= *_i32(a,uint32(ac)+8)
ad=base.B2i32(x==f)
if x==f{y=ad
goto e
}
if x!=0{ac=x
goto I
}
y=ad
e:ae=y
J:if ae!=0{goto d
}
aX= *(*int32)(unsafe.Add(a,_consts[66]))
I=aX
goto w
H:Z= *_i32(a,uint32(w)+312)
if Z==0{goto K
}
aW= *_i32(a,uint32(w)+328)
G=aW
H=Z-1
L:aa= *_i32(a,uint32(G))
ab=base.B2i32(aa==f)
if aa==f{y=ab
goto e
}
if H!=0{G=G+4
H=H-1
goto L
}
y=ab
goto e
K:ae=0
goto J
x:Fn11503(m,9,1,0,18,v)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
l:K=l0+80
a4=int32(*_u8(a,uint32(l0)+88))
if a4==4{goto M
}
ag=3
a5=Fn11526(m,K,b+136,ag)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto j
}
ah=ag
ai=K
aj=9
ak=0
goto y
G:cJ= *_i64(a,uint32(J))
*_i64(a,uint32(b)+144)=cJ
goto l
M:cK= *_i64(a,uint32(K))
*_i64(a,uint32(b)+136)=cK
goto j
z:al=0
Fn11514(m,al,1,9049039,al)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
c: *_i32(a,uint32(b)+96)=0
*_i32(a,uint32(b)+156)=4
cA= *_i32(a,uint32(d))
cB=Fn14029(m,cA,base.I32_wrap_i64(F),base.I32_wrap_i64(E),b+96,b+156)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB!=0{goto N
}
*_i32(a,uint32(l1)+8)=4
cG=int32(*_u8(a,uint32(b)+96))
cH= *_i32(a,uint32(b)+96)
cI= *_i32(a,uint32(b)+156)
if cI==1{goto O
}
aJ=cH
P: *_i64(a,uint32(l1))=base.I64_extend_i32_s(aJ)
goto b
A:if W!=0{D=W
goto E
}
aK= *_i64(a,uint32(b)+136)
if aK!=32{E=aK
F=0
goto c
}
*_i32(a,uint32(b)+156)=4
ba= *_i32(a,uint32(d))
bb=Fn14029(m,ba,0,32,b+96,b+156)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto Q
}
ao=b+132
bg=m.G0
c=bg-128
m.G0=c
*_i64(a,uint32(c)+120)=0
N=b+96
bh= *_i32(a,uint32(N))
if bh!=0{goto R
}
*_i32(a,uint32(ao))=0
A=0
f:m.G0=c+128
if A!=0{B=2
goto g
}
cO=int64(*_u32(a,uint32(b)+132))
*_i64(a,uint32(l1))=cO
B=4
g: *_i32(a,uint32(l1)+8)=B
goto b
Q:g= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[68]))=g
*_i32(a,uint32(o-24))=g
am=2
if g==6{B=am
goto g
}
if g==26{B=am
goto g
}
if g<= -10001{goto S
}
be=Fn37789(m,g)
a=m.M
L=be
T:if L!=0{goto U
}
an=9844351
V: *_i32(a,uint32(b)+88)=an
*_i32(a,uint32(b)+84)=g
*_i32(a,uint32(b)+80)=8713908
Fn10898(m,0,2,8631619,b+80)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
S:bd=Fn14059(m,-10000-g)
a=m.M
L=bd
goto T
U:an=L
goto V
R:q=0
z=160
W:s=Fn11470(m,z,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(c)+124)=s
*_i32(a,uint32(c)+120)=z
bj= *_i32(a,uint32(d))
*_i32(a,uint32(c)+64)=c+120
bk=Fn14044(m,bj,35090,c- -64)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk== -1{goto X
}
as= *_i32(a,uint32(c)+120)
if as!=q{aw=as
goto m
}
if q<=0{goto h
}
at= *_i32(a,uint32(c)+124)
r=at
Y:cL= *_i64(a,uint32(r)+24)
*_i64(a,uint32(c)+104)=cL
aL= *_i64(a,uint32(r)+16)
*_i64(a,uint32(c)+96)=aL
cM= *_i64(a,uint32(r)+8)
*_i64(a,uint32(c)+88)=cM
cN= *_i64(a,uint32(r))
*_i64(a,uint32(c)+80)=cN
if base.I32_wrap_i64(aL)&65535!=1{goto n
}
bn= *_i32(a,uint32(c)+100)
bo= *_i32(a,uint32(N))
if bn!=bo{goto n
}
bp= *_i32(a,uint32(d))
*_i32(a,uint32(c)+48)=c+80
bq=Fn14044(m,bp,35123,c+48)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!= -1{goto Z
}
bu= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(c)+32)=bu
Fn10898(m,0,2,9097683,c+32)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
o:av= -1
if s==0{A=av
goto f
}
Fn11415(m,s)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
A=av
goto f
m:Fn11415(m,s)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
q=aw
z=z+160
goto W
h:bw=0
*_u8(a,uint32(c)+96)=uint8(bw)
aM=0
*_i64(a,uint32(c)+88)=aM
*_i64(a,uint32(c)+80)=aM
bx=Fn14060(m,1,N,c+80,17)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(c)+16)=c+80
Fn10898(m,0,2,9002064,c+16)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto o
X:ap=0
aq= *(*int32)(unsafe.Add(a,_consts[67]))
if base.B2i32(q==ap)&base.B2i32(aq==28)==ap{goto aa
}
ar= *_i32(a,uint32(c)+120)
if ar==q{goto h
}
aw=ar
goto m
aa: *_i32(a,uint32(c))=aq
Fn10898(m,0,2,9097786,c)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto o
n:au=r+32
if uint32(au)<uint32(at+q){r=au
goto Y
}
goto h
Z:bs= *_i32(a,uint32(c)+96)
*_i32(a,uint32(ao))=bs
Fn11415(m,s)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
A=0
goto f
B:ax=20
*_i32(a,uint32(e)+44)=ax
O=Fn11470(m,1,ax)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(d))
bF=Fn14029(m,bE,41,50,O,t+-20)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{goto ab
}
az=Fn7846(m,O,5944,8701473,23386000,t+-16,t+-40)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aA= *_i32(a,uint32(e)+48)
if aA!=0{goto ac
}
cP= *_i64(a,uint32(az))
bM= *_i32(a,uint32(az)+8)
*_i32(a,uint32(l1)+8)=bM
*_i64(a,uint32(l1))=cP
ad:if aA!=0{goto ae
}
aB=0
af:C=aB
i:Fn11415(m,O)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aC=C
goto C
ab:h= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(d)+8)=h
*(*int32)(unsafe.Add(a,_consts[68]))=h
P= -1
if h==6{C=P
goto i
}
if h==26{C=P
goto i
}
if h<= -10001{goto ag
}
bI=Fn37789(m,h)
a=m.M
Q=bI
ah:if Q!=0{goto ai
}
ay=9844351
aj: *_i32(a,uint32(e)+8)=ay
*_i32(a,uint32(e)+4)=h
*_i32(a,uint32(e))=8713880
Fn10898(m,0,2,8631619,e)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
C=P
goto i
ag:bH=Fn14059(m,-10000-h)
a=m.M
Q=bH
goto ah
ai:ay=Q
goto aj
ac:Fn7814(m,t+-16)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto ad
ae:aB= -1
goto af
D: *_i32(a,uint32(l1)+8)=2
goto b
k:X=2147483647
if D!=X{goto ak
}
aO=p-55
if 12<uint64(aO){goto al
}
switch base.I32_wrap_i64(aO)-1{case 0,1,2,3,4,5,6,7,8,9:E=p
F=X
goto c
case 10,11:goto am
default:}
*_i32(a,uint32(b)+156)=36
b7= *_i32(a,uint32(d))
b8=Fn14029(m,b7,2147483647,55,b+96,b+156)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{goto an
}
cd= *_i32(a,uint32(b)+156)
if cd!=36{goto ao
}
cf=Fn13257(m,9)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cf
cT=int64(*_u32(a,uint32(b)+96))
Fn11550(m,l1,9108065,10,cT)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
cU=int64(*_u32(a,uint32(b)+100))
Fn11550(m,l1,8863405,6,cU)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cV=int64(*_u32(a,uint32(b)+104))
Fn11550(m,l1,9108054,10,cV)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
cW=int64(*_u32(a,uint32(b)+108))
Fn11550(m,l1,8863575,6,cW)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cX=int64(*_u32(a,uint32(b)+112))
Fn11550(m,l1,9108096,9,cX)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cY=int64(*_u32(a,uint32(b)+116))
Fn11550(m,l1,9027199,11,cY)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cZ=int64(*_u32(a,uint32(b)+120))
Fn11550(m,l1,8779520,6,cZ)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
c0=int64(*_u32(a,uint32(b)+124))
Fn11550(m,l1,8836631,7,c0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
c1=int64(*_u32(a,uint32(b)+128))
Fn11550(m,l1,8559557,5,c1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
F:i= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[68]))=i
*_i32(a,uint32(o-24))=i
if i==6{goto p
}
if i==26{goto p
}
if i<= -10001{goto ap
}
bS=Fn37789(m,i)
a=m.M
R=bS
aq:if R!=0{goto ar
}
aD=9844351
as: *_i32(a,uint32(b)+8)=aD
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=8713908
Fn10898(m,0,2,8631619,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
p: *_i32(a,uint32(l1)+8)=2
goto b
ap:bR=Fn14059(m,-10000-i)
a=m.M
R=bR
goto aq
ar:aD=R
goto as
ak:E=p
F=D
goto c
al:if p!=13{E=p
F=X
goto c
}
*_i32(a,uint32(b)+156)=8
bX= *_i32(a,uint32(d))
bY=Fn14029(m,bX,2147483647,13,b+96,b+156)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto at
}
b3=Fn13254(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b3
cR=int64(*_i32(a,uint32(b)+96))
Fn11550(m,l1,8866794,7,cR)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
cS=int64(*_i32(a,uint32(b)+100))
Fn11550(m,l1,8667870,8,cS)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
at:j= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[68]))=j
*_i32(a,uint32(o-24))=j
if j==6{goto q
}
if j==26{goto q
}
if j<= -10001{goto au
}
b1=Fn37789(m,j)
a=m.M
S=b1
av:if S!=0{goto aw
}
aE=9844351
ax: *_i32(a,uint32(b)+40)=aE
*_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=8713908
Fn10898(m,0,2,8631619,b+32)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
q: *_i32(a,uint32(l1)+8)=2
goto b
au:b0=Fn14059(m,-10000-j)
a=m.M
S=b0
goto av
aw:aE=S
goto ax
am: *_i32(a,uint32(b)+156)=16
cq= *_i32(a,uint32(d))
cr=Fn14029(m,cq,2147483647,base.I32_wrap_i64(p),b+96,b+156)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr!=0{goto ay
}
c2= *_i64(a,uint32(b)+104)
c3= *_i64(a,uint32(b)+96)
cw=Fn13254(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cw
Fn11550(m,l1,9116008,3,c3)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn11550(m,l1,9115936,4,c2)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto b
an:k= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[68]))=k
*_i32(a,uint32(o-24))=k
if k==6{goto r
}
if k==26{goto r
}
if k<= -10001{goto az
}
cb=Fn37789(m,k)
a=m.M
T=cb
aA:if T!=0{goto aB
}
aF=9844351
aC: *_i32(a,uint32(b)+72)=aF
*_i32(a,uint32(b)+68)=k
*_i32(a,uint32(b)+64)=8713908
Fn10898(m,0,2,8631619,b- -64)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
r: *_i32(a,uint32(l1)+8)=2
goto b
az:ca=Fn14059(m,-10000-k)
a=m.M
T=ca
goto aA
aB:aF=T
goto aC
ao:aG=0
Fn10898(m,aG,2,9145435,aG)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
ay:l= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[68]))=l
*_i32(a,uint32(o-24))=l
if l==6{goto s
}
if l==26{goto s
}
if l<= -10001{goto aD
}
cu=Fn37789(m,l)
a=m.M
U=cu
aE:if U!=0{goto aF
}
aH=9844351
aG: *_i32(a,uint32(b)+56)=aH
*_i32(a,uint32(b)+52)=l
*_i32(a,uint32(b)+48)=8713908
Fn10898(m,0,2,8631619,b+48)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
s: *_i32(a,uint32(l1)+8)=2
goto b
aD:ct=Fn14059(m,-10000-l)
a=m.M
U=ct
goto aE
aF:aH=U
goto aG
N:n= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[68]))=n
*_i32(a,uint32(o-24))=n
if n==6{goto t
}
if n==26{goto t
}
if n<= -10001{goto aH
}
cE=Fn37789(m,n)
a=m.M
V=cE
aI:if V!=0{goto aJ
}
aI=9844351
aK: *_i32(a,uint32(b)+24)=aI
*_i32(a,uint32(b)+20)=n
*_i32(a,uint32(b)+16)=8713908
Fn10898(m,0,2,8631619,b+16)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
t: *_i32(a,uint32(l1)+8)=2
goto b
aH:cD=Fn14059(m,-10000-n)
a=m.M
V=cD
goto aI
aJ:aI=V
goto aK
O:aJ=cG
goto P
}
func Fn8645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var A,bg,bh,bi,b,ab,bj,av,bk,bl,ac,aw,ax,ay,az,P int32
var Q,R,B,S,bm,bn,bo,d,C,aA,i,aB,bp,bq,br,v int32
var ad,bs,l,bt,bu,c,bv,n,T,bw,bx,o,by,D,bz,aC int32
var aD,bA,aE,aF,bB,bC,bD,aG,e,bE,g,bF,aH,bG,bH,bI int32
var bJ,bK,p,aI,aJ,U,bL,bM,q,V,aK,aL,bN,bO,bP,ae int32
var af,bQ,r,s,aM,aN,bR,bS,ag,ah,aO,W,aP,bT,bU,aQ int32
var bV,bW,bX,bY,bZ,b0,b1,aR,b2,b3,aS,X,ai,aj,h,ak int32
var b4,b5,E,al,b6,aT,b7,b8,b9,F,aU,ca,cb,Y,G,am int32
var an,cc,aV,cd,ce,cf,aW,cg,ch,j,aX,ci,cj,k,aY,aZ int32
var ck,cl,cm,cn,Z,co,cp,cq,ao,cr,w,a0,cs,ct,cu,cv int32
var ap,cw,x,H,I,J,cx,f,a1,a2,aq,a3,a4,ar,as,a5 int32
var a6,cy,cz,cA,cB,a7,cC,cD,cE,at int32
var aa,t,a8,u,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ int64
var cR,cS,a9,y,z,au,cT,ba,cU,cV,cW,cX,cY,cZ,c0,c1 int64
var c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh int64
var di,dj,dk,dl,dm,K,L,N,O,bb,bc,bd,be,dn,do,dp int64
var dq,dr,ds,bf int64
_,_,_,_,_=bp,bq,br,ck,cm
A=0
bg=m.G0
bh=m.G4
if bg-bh<65536{goto r
}
bi=m.G0
b=bi-256
m.G0=b
ab=0
*_i32(a,uint32(b)+252)=ab
*_i32(a,uint32(b)+144)=ab
aa=0
*_i64(a,uint32(b)+136)=aa
*_i64(a,uint32(b)+128)=aa
*_i32(a,uint32(b)+120)=ab
*_i64(a,uint32(b)+112)=aa
*_i64(a,uint32(b)+104)=aa
if l2==1{goto s
}
aw=6630
if l3|l4==0{goto t
}
ax=8869200
ay=6629
if l3==0{goto i
}
if l4!=0{goto i
}
P=ax
Q=A
R=ay
B=aw
S=0
g:bm= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+52))=b+104
*_i32(a,uint32(b+48))=b+152
*_i32(a,uint32(b)+44)=b+128
*_i32(a,uint32(b)+40)=b+200
*_i32(a,uint32(b)+36)=b+248
*_i32(a,uint32(b)+32)=b+252
bn=Fn11538(m,bm,P,b+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn== -1{at=b
goto j
}
d=Q
C=R
aA=B
i=S
aB=B
u:bp=28000840
t= *(*int64)(unsafe.Add(a,_consts[69]))
a8=0
*(*int64)(unsafe.Add(a,_consts[69]))=a8
bq=28000848
u= *(*int64)(unsafe.Add(a,_consts[70]))
*(*int64)(unsafe.Add(a,_consts[70]))=a8
br=28000856
v= *(*int32)(unsafe.Add(a,_consts[71]))
ad=0
*(*int32)(unsafe.Add(a,_consts[71]))=ad
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(ad)
cF= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+96)=cF
cG= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+88)=cG
cH= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+80)=cH
cI= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(b)+72)=cI
cJ= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+64)=cJ
cK= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(b)+56)=cK
bs= *_i32(a,uint32(b)+248)
l=Fn11465(m,bs,4,ad)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+248)
c=Fn11465(m,bu,4,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if l2!=1{goto k
}
if l3==0{goto k
}
n=b+200
T=b+128
v:cL= *_i64(a,uint32(n)+40)
*(*int64)(unsafe.Add(a,_consts[73]))=cL
cM= *_i64(a,uint32(n)+32)
*(*int64)(unsafe.Add(a,_consts[74]))=cM
cN= *_i64(a,uint32(n)+24)
*(*int64)(unsafe.Add(a,_consts[75]))=cN
cO= *_i64(a,uint32(n)+16)
*(*int64)(unsafe.Add(a,_consts[76]))=cO
cP= *_i64(a,uint32(n)+8)
*(*int64)(unsafe.Add(a,_consts[77]))=cP
cQ= *_i64(a,uint32(n))
*(*int64)(unsafe.Add(a,_consts[78]))=cQ
cR= *_i64(a,uint32(T))
*(*int64)(unsafe.Add(a,_consts[69]))=cR
cS= *_i64(a,uint32(T)+8)
*(*int64)(unsafe.Add(a,_consts[70]))=cS
bw= *_i32(a,uint32(T)+16)
*(*int32)(unsafe.Add(a,_consts[71]))=bw
l:a9=32
y=int64(uint64(u)>>(uint(a9)%64))
z=int64(uint64(t)>>(uint(a9)%64))
bx= *_i32(a,uint32(b)+248)
if bx!=0{goto w
}
x:bW= *_i32(a,uint32(b)+252)
bX= *_i32(a,uint32(bW))
bY=Fn13279(m,bX)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bY
b0= *_i32(a,uint32(c))
b1=int32(*_u8(a,uint32(b0)+8))
if b1==0{x=b
H=c
I=l
K=t
L=u
J=v
N=y
O=z
goto d
}
aR=base.B2i32(1<uint32(l2))
y:if aR&base.B2i32(l4!=0)!=0{goto z
}
A:b3= *_i32(a,uint32(b)+248)
if uint32(b3)<2{goto m
}
aS=1
X=aS
ai=aS
B:aj=c+ai<<2
h= *_i32(a,uint32(aj))
ak=base.B2i32(l2!=1)
if ak==0{goto C
}
if uint32(l2)<2{goto D
}
b8=int32(*_u8(a,uint32(h)+8))
if b8==0{Y=h
G=X
goto e
}
b9= *_i32(a,uint32(c))
F=h
E:aU=m.T0[aB].(func(*base.Module,int32,int32)int32)(m,b9,F)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aU==0{goto F
}
cb=int32(*_u8(a,uint32(F+40)))
if cb!=0{F=F+32
goto E
}
j=aU
c:aX=ai+1
ci= *_i32(a,uint32(b)+248)
if uint32(aX)<uint32(ci){X=j
ai=aX
goto B
}
if j!=0{goto m
}
f:cj= *_i32(a,uint32(c))
k=cj
n:aY= *_i32(a,uint32(l1))
aZ= *_i32(a,uint32(k+24))
if aZ==0{goto G
}
cm=Fn13309(m,aY,aZ)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
H:Z=k+32
*_i32(a,uint32(c))=Z
co=int32(*_u8(a,uint32(k+40)))
if co==0{x=b
H=c
I=l
K=t
L=u
J=v
N=y
O=z
goto d
}
if ak==0{goto I
}
if aR==0{k=Z
goto n
}
J:ap=k+32
o:cw=int32(*_u8(a,uint32(ap)+8))
if cw!=0{goto y
}
x=b
H=c
I=l
K=t
L=u
J=v
N=y
O=z
d:cx= *_i32(a,uint32(x)+248)
f=x
a1=H
a2=cx
aq=I
bb=K
bc=L
a3=J
bd=N
be=O
K:if a2!=0{goto L
}
M:dn= *_i64(a,uint32(f)+96)
*(*int64)(unsafe.Add(a,_consts[73]))=dn
do= *_i64(a,uint32(f)+88)
*(*int64)(unsafe.Add(a,_consts[74]))=do
dp= *_i64(a,uint32(f)+80)
*(*int64)(unsafe.Add(a,_consts[75]))=dp
dq= *_i64(a,uint32(f)+72)
*(*int64)(unsafe.Add(a,_consts[76]))=dq
dr= *_i64(a,uint32(f)+64)
*(*int64)(unsafe.Add(a,_consts[77]))=dr
ds= *_i64(a,uint32(f)+56)
*(*int64)(unsafe.Add(a,_consts[78]))=ds
*(*int32)(unsafe.Add(a,_consts[71]))=a3
bf=32
*(*int64)(unsafe.Add(a,_consts[69]))=base.I64_extend_i32_u(base.I32_wrap_i64(bb))|base.I64_extend_i32_u(base.I32_wrap_i64(be))<<(uint(bf)%64)
*(*int64)(unsafe.Add(a,_consts[70]))=base.I64_extend_i32_u(base.I32_wrap_i64(bc))|base.I64_extend_i32_u(base.I32_wrap_i64(bd))<<(uint(bf)%64)
Fn11415(m,a1)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn11415(m,aq)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
at=f
j:m.G0=at+256
return
r:base.Wasm_trap_unreachable()
for{}
s:bj= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+128
*_i32(a,uint32(b)+24)=b+200
*_i32(a,uint32(b)+20)=b+248
*_i32(a,uint32(b)+16)=b+252
if l3!=0{goto N
}
av=9510954
O:bk=Fn11538(m,bj,av,b+16)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk== -1{at=b
goto j
}
if l3!=0{goto P
}
ac=6620
Q:d=A
C=ac
aA=ac
i=A
aB=6630
goto u
N:av=8869200
goto O
a:return
P:ac=6629
goto Q
t:P=9510954
Q=A
R=6620
B=aw
S=0
goto g
i:az=6631
if l3!=0{goto R
}
if l4!=0{P=ax
Q=b+200
R=6620
B=az
S=b+128
goto g
}
R:P=8867605
Q=b+152
R=ay
B=az
S=b+104
goto g
k:if uint32(l2)<2{goto l
}
if l4==0{goto l
}
n=d
T=i
goto v
w:o=A
S:by= *_i32(a,uint32(b)+252)
D=by+o<<4
bz=int32(*_u8(a,uint32(D)+8))
if bz!=7{goto T
}
g= *_i32(a,uint32(D))
bF= *_i32(a,uint32(g)+24)
aH=bF<<5+32
bG=int32(*_u8(a,uint32(g)+4))
if bG&128!=0{goto U
}
bJ=Fn11462(m,aH)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
p=bJ
V:aI=o<<2
*_i32(a,uint32(c+aI))=p
aJ=aI+l
*_i32(a,uint32(aJ))=p
U= *_i32(a,uint32(g)+20)
bL=int32(*_u8(a,uint32(g)+8))
if bL&4!=0{goto W
}
if U==0{W=p
goto h
}
bQ= *_i32(a,uint32(g)+16)
r=p
s=bQ
aM=U
aN=0
X:bR=int32(*_u8(a,uint32(s+8)))
if bR!=0{goto Y
}
ag=r
ah=aM
Z:aO=aN+1
if uint32(aO)<uint32(ah){r=ag
s=s+32
aM=ah
aN=aO
goto X
}
W=ag
h: *_i32(a,uint32(W)+8)=0
aP= *_i32(a,uint32(g)+24)
if 2<=uint32(aP){goto aa
}
ab:aQ=o+1
bV= *_i32(a,uint32(b)+248)
if uint32(aQ)<uint32(bV){o=aQ
goto S
}
goto x
T:aC=int32(*_u8(a,uint32(D)+8))
if aC==10{goto ac
}
aE=D
aF=aC
ad:switch aF&255-2{case 0:goto ae
case 1:goto af
case 2:goto ag
case 3:goto ah
case 4:goto ai
case 5:goto aj
case 6:goto ak
case 7:goto al
case 8,9,13,15:goto am
case 10:goto an
case 11:goto ao
case 12:goto ap
case 14:goto aq
case 16:goto ar
case 17:goto as
default:aG=8793884
}
at:e=aG
b: *_i32(a,uint32(b))=e
Fn11510(m,o+1,8752040,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(b)+248)=o
f=b
a1=c
a2=o
aq=l
bb=t
bc=u
a3=v
bd=y
be=z
goto K
ar:aG=8787396
goto at
af:e=8879606
goto b
ae:e=8905609
goto b
am:base.Wasm_trap_unreachable()
for{}
as:e=8524527
goto b
aq:e=9023364
goto b
ap:e=9017202
goto b
aj:e=8423666
goto b
ao:e=8952703
goto b
an:e=8952984
goto b
al:e=8987399
goto b
ai:e=8850815
goto b
ah:e=8524692
goto b
ag:e=8482294
goto b
ak:bB= *_i32(a,uint32(aE))
bC= *_i32(a,uint32(bB)+16)
bD= *_i32(a,uint32(bC)+4)
e=bD+20
goto b
ac:aD= *_i32(a,uint32(D))
bA=int32(*_u8(a,uint32(aD)+16))
aE=aD+8
aF=bA
goto ad
U:bH=Fn11413(m,aH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
p=bH
goto V
W:if U==0{W=p
goto h
}
bM= *_i32(a,uint32(g)+16)
q=p
V=bM
aK=U
au=0
au:aL=V+8
bN=int32(*_u8(a,uint32(aL)))
if bN!=0{goto av
}
ae=q
af=aK
aw:ba=au+1
if uint64(ba)<uint64(base.I64_extend_i32_u(af)){q=ae
V=V+16
aK=af
au=ba
goto au
}
W=ae
goto h
av:cT= *_i64(a,uint32(V))
bO= *_i32(a,uint32(aL))
*_i32(a,uint32(q)+8)=bO
*_i64(a,uint32(q))=cT
*_i32(a,uint32(q)+24)=0
*_i64(a,uint32(q)+16)=au
bP= *_i32(a,uint32(g)+20)
ae=q+32
af=bP
goto aw
Y:cU= *_i64(a,uint32(s)+24)
*_i64(a,uint32(r)+24)=cU
cV= *_i64(a,uint32(s)+16)
*_i64(a,uint32(r)+16)=cV
cW= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=cW
cX= *_i64(a,uint32(s))
*_i64(a,uint32(r))=cX
bS= *_i32(a,uint32(g)+20)
ag=r+32
ah=bS
goto Z
aa:bT= *_i32(a,uint32(aJ))
Fn13751(m,bT,aP,32,aA,6632)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto ab
z:cY= *_i64(a,uint32(d)+40)
*(*int64)(unsafe.Add(a,_consts[73]))=cY
cZ= *_i64(a,uint32(d)+32)
*(*int64)(unsafe.Add(a,_consts[74]))=cZ
c0= *_i64(a,uint32(d)+24)
*(*int64)(unsafe.Add(a,_consts[75]))=c0
c1= *_i64(a,uint32(d)+16)
*(*int64)(unsafe.Add(a,_consts[76]))=c1
c2= *_i64(a,uint32(d)+8)
*(*int64)(unsafe.Add(a,_consts[77]))=c2
c3= *_i64(a,uint32(d))
*(*int64)(unsafe.Add(a,_consts[78]))=c3
c4= *_i64(a,uint32(i))
*(*int64)(unsafe.Add(a,_consts[69]))=c4
c5= *_i64(a,uint32(i)+8)
*(*int64)(unsafe.Add(a,_consts[70]))=c5
b2= *_i32(a,uint32(i)+16)
*(*int32)(unsafe.Add(a,_consts[71]))=b2
goto A
m:ao= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ao+32
cr=int32(*_u8(a,uint32(ao)+40))
if cr==0{x=b
H=c
I=l
K=t
L=u
J=v
N=y
O=z
goto d
}
w=ao
ax:a0=w+32
if l2==1{goto ay
}
if 1<uint32(l2){ap=a0
goto o
}
az: *_i32(a,uint32(c))=w- -64
cv=int32(*_u8(a,uint32(w+72)))
if cv!=0{w=w+32
goto ax
}
x=b
H=c
I=l
K=t
L=u
J=v
N=y
O=z
goto d
p:if ak==0{goto aA
}
aV=0
switch l2-2{case 0:goto f
default:j=aV
goto c
case 4:goto aB
}
e:if G!=0{j=G
goto c
}
am=Y
an=h
goto p
C:b4=int32(*_u8(a,uint32(h)+8))
if b4==0{Y=h
G=X
goto e
}
b5= *_i32(a,uint32(c))
E=h
aC:al=m.T0[C].(func(*base.Module,int32,int32)int32)(m,b5,E)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if al<=0{Y=E
G=al
goto e
}
aT=E+32
*_i32(a,uint32(aj))=aT
b7=int32(*_u8(a,uint32(E+40)))
if b7!=0{E=aT
goto aC
}
j=al
goto c
D:Y=h
G=X
goto e
F:am=h
an=F
goto p
aA:cc=int32(*_u8(a,uint32(am)+8))
if cc==0{goto f
}
*_i32(a,uint32(aj))=am+32
goto f
aB:cd=int32(*_u8(a,uint32(an)+8))
if cd==0{j=aV
goto c
}
if l3!=0{goto aD
}
aE:cf= *_i32(a,uint32(c))
aW=m.T0[C].(func(*base.Module,int32,int32)int32)(m,cf,an)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if l4==0{goto q
}
if aW==0{goto q
}
de= *_i64(a,uint32(d)+40)
*(*int64)(unsafe.Add(a,_consts[73]))=de
df= *_i64(a,uint32(d)+32)
*(*int64)(unsafe.Add(a,_consts[74]))=df
dg= *_i64(a,uint32(d)+24)
*(*int64)(unsafe.Add(a,_consts[75]))=dg
dh= *_i64(a,uint32(d)+16)
*(*int64)(unsafe.Add(a,_consts[76]))=dh
di= *_i64(a,uint32(d)+8)
*(*int64)(unsafe.Add(a,_consts[77]))=di
dj= *_i64(a,uint32(d))
*(*int64)(unsafe.Add(a,_consts[78]))=dj
dk= *_i64(a,uint32(i))
*(*int64)(unsafe.Add(a,_consts[69]))=dk
dl= *_i64(a,uint32(i)+8)
*(*int64)(unsafe.Add(a,_consts[70]))=dl
ch= *_i32(a,uint32(i)+16)
*(*int32)(unsafe.Add(a,_consts[71]))=ch
j= -1
goto c
aD:c6= *_i64(a,uint32(b)+240)
*(*int64)(unsafe.Add(a,_consts[73]))=c6
c7= *_i64(a,uint32(b)+232)
*(*int64)(unsafe.Add(a,_consts[74]))=c7
c8= *_i64(a,uint32(b)+224)
*(*int64)(unsafe.Add(a,_consts[75]))=c8
c9= *_i64(a,uint32(b)+216)
*(*int64)(unsafe.Add(a,_consts[76]))=c9
da= *_i64(a,uint32(b)+208)
*(*int64)(unsafe.Add(a,_consts[77]))=da
db= *_i64(a,uint32(b)+200)
*(*int64)(unsafe.Add(a,_consts[78]))=db
dc= *_i64(a,uint32(b)+128)
*(*int64)(unsafe.Add(a,_consts[69]))=dc
dd= *_i64(a,uint32(b)+136)
*(*int64)(unsafe.Add(a,_consts[70]))=dd
ce= *_i32(a,uint32(b)+144)
*(*int32)(unsafe.Add(a,_consts[71]))=ce
goto aE
q:if aW==0{goto f
}
j= -1
goto c
G:dm= *_i64(a,uint32(k+16))
ck=Fn13312(m,aY,dm)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto H
I:cp=m.T0[C].(func(*base.Module,int32,int32)int32)(m,k,Z)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp==0{k=Z
goto n
}
goto J
ay:cs=m.T0[C].(func(*base.Module,int32,int32)int32)(m,w,a0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{goto az
}
cu= *_i32(a,uint32(c))
ap=cu
goto o
L:a4=0
ar=a4
as=aq
a5=a4
aF:a6= *_i32(a,uint32(as))
cy= *_i32(a,uint32(f)+252)
cz= *_i32(a,uint32(cy+ar))
cA=int32(*_u8(a,uint32(cz)+4))
if cA&128!=0{goto aG
}
Fn11415(m,a6)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aH:a7=a5+1
cC= *_i32(a,uint32(f)+248)
if uint32(a7)<uint32(cC){ar=ar+16
as=as+4
a5=a7
goto aF
}
goto M
aG:Fn38023(m,a6)
a=m.M
goto aH
}
func Fn11073(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,cU,cV,cW,c,cX,cY,bf,aw,cZ,bg,c0,c1,n,bh,c2 int32
var bi,c3,bj,bk,b,c4,R,c5,bl,c6,c7,c8,c9,j,ax,bm int32
var bn,bo,S,bp,bq,T,da,g,ay,db,dc,dd,de,df,dg,dh int32
var br,bs,bt,az,o,aA,p,aB,di,dj,aC,bu,bv,bw,U,V int32
var dk,dl,dm,W,dn,B,bx,do,X,C,aD,by,bz,bA,dp,bB int32
var bC,bD,bE,bF,aE,bG,bH,bI,bJ,dq,bK,aF,bL,aG,dr,ds int32
var bM,aH,bN,bO,dt,q,Y,bP,bQ,aI,D,E,aJ,du,dv,bR int32
var bS,bT,Z,aa,dw,dx,dy,aK,bU,dz,bV,bW,bX,bY,aL,dA int32
var bZ,h,dB,dC,dD,d,aM,F,b0,ab,dE,b1,b2,aN,r,aO int32
var G,b3,aP,b4,b5,ac,ad,b6,b7,dF,dG,k,aQ,aR,dH,ae int32
var dI,dJ,dK,dL,i,b8,dM,b9,dN,ca,dO,dP,dQ,dR,dS,dT int32
var af,H,dU,cb,cc,ag,dV,aS,aT,dW,dX,dY,cd,dZ,d0,ce int32
var aU,cf,aV,I,J,aW,d1,d2,cg,ch,ci,ah,ai,d3,d4,d5 int32
var e,d6,d7,d8,d9,ea,cj,eb,ck,aX,cl,aY,K,L,aZ,ec int32
var ed,cm,cn,co,aj,ak,ee,ef,eg,a0,cp,eh,ei,a1,ej,ek int32
var cq,el,cr,em,cs,a2,ct,a3,N,O,a4,en,eo,cu,cv,cw int32
var al,am,ep,eq,er,es,cx,et,eu,ev,ew,cy,ex,P,cz,ey int32
var ez,eA,cA,cB,eB,Q,eC,eD,a5,an,cC,s,t,eE,ao,eF int32
var cD,cE,a6,u,a7,v,a8,eG,eH,a9,cF,cG,cH,ap,aq,eI int32
var eJ,eK,cI,ar,eL,eM,eN,eO,eP,eQ,eR,l,cJ,cK,eS,cL int32
var eT,eU,eV,cM,eW,eX,cN,w,x,eY,as,eZ,cO,cP,ba,y int32
var bb,z,bc,e0,e1,bd,cQ,cR,cS,at,au,e2,e3,e4,cT,av int32
var e5,e6,e7,e8,e9,f int32
var be,fa,fb,fc,fd int64
_,_,_,_,_,_=c6,dW,dX,eN,eW,e7
A=0
cU=m.G0
cV=m.G4
if cU-cV<65536{goto J
}
cW=m.G0
c=cW-32
m.G0=c
cX=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if cX!=1{goto q
}
cY=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if cY&1!=0{goto q
}
bf= *(*int32)(unsafe.Add(a,_consts[81]))
if bf!=0{goto K
}
aw=0
L:cZ= *(*int32)(unsafe.Add(a,_consts[82]))
bg= *(*int32)(unsafe.Add(a,_consts[83]))
if aw!=0{goto M
}
m.T0[bg].(func(*base.Module,int32,int32,int32))(m,2,8484527,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
f= -1
c:m.G0=c+32
return f
J:base.Wasm_trap_unreachable()
for{}
q:n= -1
switch l0{case 0,1,2,3:goto N
case 4:goto O
case 5:goto P
default:f=n
goto c
}
K:aw=bf+20
goto L
M: *_i32(a,uint32(c)+4)=cZ
*_i32(a,uint32(c))=aw
m.T0[bg].(func(*base.Module,int32,int32,int32))(m,2,9534291,c)
a=m.M
c0=m.ExcPending
if c0==0{f= -1
goto c
}
a:return 0
d:f=0
goto c
r:if R!=0{goto Q
}
if l0&-2==2{l=0
goto s
}
R:bM=0
*_i32(a,uint32(c)+28)=bM
*_i32(a,uint32(c)+24)=b
aH=bM
t:bN=58
bO=Fn37989(m,b,bN)
a=m.M
dt=int32(*_u8(a,uint32(bO)))
if dt==bN{goto S
}
q=0
T:if q==0{goto u
}
Y=0
*_u8(a,uint32(q))=uint8(Y)
bP=8924402
bQ=int32(*_u8(a,uint32(b)))
if bQ==Y{Z=bP
aa=Y
goto g
}
aI=b+1
D=bP
E=bQ
U:aJ=int32(*_u8(a,uint32(D)))
if aJ==0{goto V
}
if E==aJ{goto v
}
du=Fn37838(m,E)
a=m.M
dv=Fn37838(m,aJ)
a=m.M
if du==dv{goto v
}
Z=D
aa=E
g:dw=Fn37838(m,aa)
a=m.M
dx=int32(*_u8(a,uint32(Z)))
dy=Fn37838(m,dx)
a=m.M
if dw-dy==0{goto W
}
ce=8826541
aU=0
cf=int32(*_u8(a,uint32(b)))
if cf==aU{ah=ce
ai=aU
goto h
}
aV=b+1
I=ce
J=cf
X:aW=int32(*_u8(a,uint32(I)))
if aW==0{goto Y
}
if J==aW{goto w
}
d1=Fn37838(m,J)
a=m.M
d2=Fn37838(m,aW)
a=m.M
if d1==d2{goto w
}
ah=I
ai=J
h:d3=Fn37838(m,ai)
a=m.M
d4=int32(*_u8(a,uint32(ah)))
d5=Fn37838(m,d4)
a=m.M
if d3-d5==0{goto Z
}
ck=8734771
aX=0
cl=int32(*_u8(a,uint32(b)))
if cl==aX{aj=ck
ak=aX
goto i
}
aY=b+1
K=ck
L=cl
aa:aZ=int32(*_u8(a,uint32(K)))
if aZ==0{goto ab
}
if L==aZ{goto x
}
ec=Fn37838(m,L)
a=m.M
ed=Fn37838(m,aZ)
a=m.M
if ec==ed{goto x
}
aj=K
ak=L
i:ee=Fn37838(m,ak)
a=m.M
ef=int32(*_u8(a,uint32(aj)))
eg=Fn37838(m,ef)
a=m.M
if ee-eg==0{goto ac
}
cs=8897350
a2=0
ct=int32(*_u8(a,uint32(b)))
if ct==a2{al=cs
am=a2
goto j
}
a3=b+1
N=cs
O=ct
ad:a4=int32(*_u8(a,uint32(N)))
if a4==0{goto ae
}
if O==a4{goto y
}
en=Fn37838(m,O)
a=m.M
eo=Fn37838(m,a4)
a=m.M
if en==eo{goto y
}
al=N
am=O
j:ep=Fn37838(m,am)
a=m.M
eq=int32(*_u8(a,uint32(al)))
er=Fn37838(m,eq)
a=m.M
if ep-er!=0{goto b
}
es= *(*int32)(unsafe.Add(a,_consts[84]))
if es==401{goto b
}
cx= *(*int32)(unsafe.Add(a,_consts[85]))
if cx!=0{goto af
}
ag: *(*int32)(unsafe.Add(a,_consts[84]))=401
b:eu= *_i32(a,uint32(c)+24)
if eu!=b{goto u
}
ev=58
*_u8(a,uint32(q))=uint8(ev)
u:if j==0{goto z
}
ew= *(*int32)(unsafe.Add(a,_consts[84]))
if ew==j{goto z
}
cy= *(*int32)(unsafe.Add(a,_consts[85]))
if cy!=0{goto ah
}
ai: *(*int32)(unsafe.Add(a,_consts[84]))=j
z:P=c+24
cz= *(*int32)(unsafe.Add(a,_consts[86]))
if cz!=0{goto aj
}
ak:if l0!=0{goto A
}
eA= *_i32(a,uint32(P))
cA=58
cB=Fn37989(m,eA,cA)
a=m.M
eB=int32(*_u8(a,uint32(cB)))
if eB==cA{goto al
}
Q=0
am:if Q==0{goto A
}
eC=int32(*_u8(a,uint32(Q)))
eD=0
*_u8(a,uint32(Q))=uint8(eD)
a5= *_i32(a,uint32(P))
an=Fn37997(m,a5)
a=m.M
cC= *(*int32)(unsafe.Add(a,_consts[87]))
if cC!=0{goto an
}
ao: *_u8(a,uint32(Q))=uint8(eC)
A:Fn13516(m,28087216,P)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
ap:goto d
aq:c9= *_i32(a,uint32(l1)+8)
j=c9
ax=0
goto r
O:bl= *(*int32)(unsafe.Add(a,_consts[86]))
if bl!=0{goto ar
}
as:Fn13518(m,28087216)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto d
N:bj= *_i32(a,uint32(l1))
if bj==0{f=n
goto c
}
bk= *_i32(a,uint32(l1)+4)
if bk==0{f=n
goto c
}
b=Fn11472(m,bj,bk)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
R= *_i32(a,uint32(l1)+4)
if l0!=3{goto aq
}
c5= *_i32(a,uint32(l1)+8)
j=A
ax=c5
goto r
P:bh=0
c2= *(*int32)(unsafe.Add(a,_consts[84]))
if c2==l1{f=bh
goto c
}
bi= *(*int32)(unsafe.Add(a,_consts[85]))
if bi!=0{goto at
}
au: *(*int32)(unsafe.Add(a,_consts[84]))=l1
f=bh
goto c
at:Fn11415(m,bi)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
goto au
ar:c6=m.T0[bl].(func(*base.Module,int32,int32,int32)int32)(m,c+24,4,28087216)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto as
s:if l0!=2{goto B
}
cJ=58
cK=Fn37989(m,b,cJ)
a=m.M
eS=int32(*_u8(a,uint32(cK)))
if eS==cJ{goto av
}
cL=0
aw:if cL==0{goto B
}
Fn11415(m,b)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[eU].(func(*base.Module,int32,int32,int32))(m,2,9457675,0)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
f=n
goto c
Q:bm=int32(*_u8(a,uint32(R+b-1)))
if base.B2i32(5<=uint32(bm-9))&base.B2i32(bm!=32)==0{goto ax
}
g=R
ay:if l0&-2==2{l=g
goto s
}
if g==0{goto R
}
ay=0
az:db=int32(*_u8(a,uint32(ay+b)))
switch db{case 0:goto aA
default:case 10,13:goto aB
}
br=ay+1
if g!=br{ay=br
goto az
}
*_i32(a,uint32(c)+24)=b
*_i32(a,uint32(c)+28)=g
if uint32(g)<5{aH=g
goto t
}
bs=9437747
bt=int32(*_u8(a,uint32(b)))
if bt!=0{goto aC
}
bw=bs
aD:U=bw
V=0
k:dk=Fn37838(m,V)
a=m.M
dl=int32(*_u8(a,uint32(U)))
dm=Fn37838(m,dl)
a=m.M
if dk-dm!=0{aH=g
goto t
}
W= *(*int32)(unsafe.Add(a,_consts[85]))
dn= *(*int32)(unsafe.Add(a,_consts[84]))
B=b+1
aE:bx=int32(*_u8(a,uint32(B-1)))
if bx!=32{goto aF
}
do=int32(*_u8(a,uint32(B)))
if do==32{goto C
}
X=B
D:C=X+1
aD=int32(*_i8(a,uint32(X)))
by=aD&255
if by==32{X=C
goto D
}
if 4294967290<uint32(aD-14){X=C
goto D
}
bz=1
switch by-43{case 0:bA=bz
goto E
default:case 2:goto aG
}
bB=C-1
bC=aD
bD=bz
aH:bE=0
bF=bC-48
if uint32(bF)<=9{goto aI
}
aF=bE
aJ:if bD!=0{goto aK
}
bL=aF
aL:aG=bL
aM:if dn!=aG{goto aN
}
if W==0{goto F
}
Fn11415(m,W)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
F: *(*int32)(unsafe.Add(a,_consts[85]))=b
goto d
ax:bn=0
bo=R-1
if bo==bn{T=bn
goto G
}
S=bo
aO:bp=int32(*_u8(a,uint32(S+b-1)))
if base.B2i32(5<=uint32(bp-9))&base.B2i32(bp!=32)!=0{goto aP
}
bq=S-1
if bq!=0{S=bq
goto aO
}
T=0
G:da=0
*_u8(a,uint32(b+T))=uint8(da)
g=T
goto ay
aP:T=S
goto G
aA:Fn11415(m,b)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[dg].(func(*base.Module,int32,int32,int32))(m,2,8583624,0)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
f=n
goto c
aB:Fn11415(m,b)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[dd].(func(*base.Module,int32,int32,int32))(m,2,9037534,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
f=n
goto c
aC:az=b+1
o=bs
aA=4
p=bt
aQ:aB=int32(*_u8(a,uint32(o)))
if aB==0{U=o
V=p
goto k
}
if aA==0{U=o
V=p
goto k
}
if p!=aB{goto aR
}
aS:aC=1
bu=o+aC
bv=int32(*_u8(a,uint32(az)))
if bv!=0{az=az+aC
o=bu
aA=aA-aC
p=bv
goto aQ
}
bw=bu
goto aD
aR:di=Fn37838(m,p)
a=m.M
dj=Fn37838(m,aB)
a=m.M
if di!=dj{U=o
V=p
goto k
}
goto aS
C:B=B+1
goto aE
aT:aG=200
goto aM
aF:if bx==0{goto aT
}
goto C
E:dp=int32(*_i8(a,uint32(C)))
bB=C
bC=dp
bD=bA
goto aH
aG:bA=0
goto E
aI:aE=bB+1
bG=bF
bH=bE
aU:bI=10
bJ=bH*bI-bG
dq=int32(*_i8(a,uint32(aE)))
bK=dq-48
if uint32(bK)<uint32(bI){aE=aE+1
bG=bK
bH=bJ
goto aU
}
aF=bJ
goto aJ
aK:bL=0-aF
goto aL
aN:if W!=0{goto aV
}
aW: *(*int32)(unsafe.Add(a,_consts[84]))=aG
goto F
aV:Fn11415(m,W)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto aW
S:q=bO
goto T
aX:Z=bS
aa=Y
goto g
V:Z=D
aa=E
goto g
v:bR=1
bS=D+bR
bT=int32(*_u8(a,uint32(aI)))
if bT!=0{aI=aI+bR
D=bS
E=bT
goto U
}
goto aX
W:aK=q+1
bU=aH+b-aK
dz=int32(*_u8(a,uint32(q)+1))
if dz==32{goto aY
}
bZ=aK
h=bU
aZ:dB=Fn11471(m,bZ)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i32(a,uint32(c)+20)=dB
dD=m.G0
d=dD-48
m.G0=d
aM=c+20
F= *_i32(a,uint32(aM))
if F==0{i=A
goto e
}
b0= *(*int32)(unsafe.Add(a,_consts[88]))
if b0!=0{goto a0
}
ab=9370927
a1:dE=int32(*_u8(a,uint32(ab)))
if dE==0{i=A
goto e
}
b1=9436952
b2=int32(*_u8(a,uint32(F)))
if b2==0{goto a2
}
aN=F+1
r=b1
aO=4
G=b2
a3:b3=int32(*_u8(a,uint32(r)))
if G!=b3{ac=r
ad=G
goto l
}
if b3==0{ac=r
ad=G
goto l
}
if aO==0{ac=r
ad=G
goto l
}
aP=1
b4=r+aP
b5=int32(*_u8(a,uint32(aN)))
if b5!=0{aN=aN+aP
r=b4
aO=aO-aP
G=b5
goto a3
}
ac=b4
ad=0
l:b6=ac
b7=ad
a4:dF=int32(*_u8(a,uint32(b6)))
if b7-dF!=0{i=A
goto e
}
dG=Fn38006(m,F,9358395)
a=m.M
if dG!=0{i=A
goto e
}
k=Fn37997(m,ab)
a=m.M
if 4294967287<=uint32(h){goto a5
}
aQ=h+9
be=base.I64_extend_i32_u(k)+base.I64_extend_i32_u(aQ)
if 4294967296<=uint64(be){goto a6
}
if be==4294967295{goto a7
}
aR=Fn11462(m,base.I32_wrap_i64(be)+1)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if h==0{goto H
}
if h==0{goto H
}
base.MemoryCopy(m,aR,F,h)
H:ae=h+aR
dI=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
*_u8(a,uint32(ae)+8)=uint8(dI)
fa= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(ae))=fa
if k==0{goto I
}
if k==0{goto I
}
base.MemoryCopy(m,ae+9,ab,k)
I:dJ=0
*_u8(a,uint32(k+ae+9))=uint8(dJ)
dK= *_i32(a,uint32(aM))
Fn11415(m,dK)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
*_i32(a,uint32(aM))=aR
i=k+aQ
e:m.G0=d+48
dP= *(*int32)(unsafe.Add(a,_consts[91]))
if dP==0{goto a8
}
a9:if i==0{goto ba
}
af=i+15
H=Fn11462(m,af)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
cb=14
cc=i+cb
if uint32(i)<=4294967280{goto bb
}
ag=cc
bc:if ag!=0{goto bd
}
be:dV=0
*_u8(a,uint32(ag+H))=uint8(dV)
aS= *_i32(a,uint32(c)+20)
aT=Fn36803(m,H,af)
a=m.M
if aT==af{goto bf
}
dX=Fn37996(m,H+aT,aS,af-aT)
a=m.M
bg: *_i32(a,uint32(c)+28)=cc
*_i32(a,uint32(c)+24)=H
Fn11415(m,b)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
cd=aS
bh:Fn11415(m,cd)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0=0
*(*uint8)(unsafe.Add(a,_consts[92]))=uint8(d0)
goto b
aY:bV=aK
bW=bU
bi:bX=1
bY=bW-bX
aL=bV+bX
dA=int32(*_u8(a,uint32(aL)))
if dA==32{bV=aL
bW=bY
goto bi
}
bZ=aL
h=bY
goto aZ
a7:ca=1
*_i32(a,uint32(d)+40)=ca
*_i64(a,uint32(d)+32)= -4294967295
Fn13872(m,ca,9513995,d+32)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a6: *_i32(a,uint32(d)+24)=k
*_i32(a,uint32(d)+20)=aQ
b9=1
*_i32(a,uint32(d)+16)=b9
Fn13872(m,b9,9513995,d+16)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a5: *_i32(a,uint32(d)+8)=9
*_i32(a,uint32(d)+4)=h
b8=1
*_i32(a,uint32(d))=b8
Fn13872(m,b8,9513995,d)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a0:ab=b0
goto a1
a2:b6=b1
b7=0
goto a4
a8:dQ= *_i32(a,uint32(c)+20)
dR=Fn11471(m,dQ)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[91]))=dR
goto a9
ba:dT= *_i32(a,uint32(c)+20)
cd=dT
goto bh
bb:ag=cb
goto bc
bd:base.MemoryCopy(m,H,int32(9613878),ag)
goto be
bf:dW=Fn37997(m,aS)
a=m.M
goto bg
bj:ah=ch
ai=aU
goto h
Y:ah=I
ai=J
goto h
w:cg=1
ch=I+cg
ci=int32(*_u8(a,uint32(aV)))
if ci!=0{aV=aV+cg
I=ch
J=ci
goto X
}
goto bj
Z:e=Fn11439(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*_i32(a,uint32(e)+16)=23
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
d7=0
*_u8(a,uint32(e)+43)=uint8(d7)
fb= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(e)+20)=fb
fc= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(e)+28)=fc
fd= *(*int64)(unsafe.Add(a,_consts[95]))
*_i64(a,uint32(e)+35)=fd
Fn13410(m,e,9436744)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9=int32(*_u8(a,uint32(e)+4))
if d9&64!=0{goto b
}
ea= *_i32(a,uint32(e))
cj=ea-1
*_i32(a,uint32(e))=cj
if cj!=0{goto b
}
Fn11415(m,e)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto b
bk:aj=cn
ak=aX
goto i
ab:aj=K
ak=L
goto i
x:cm=1
cn=K+cm
co=int32(*_u8(a,uint32(aY)))
if co!=0{aY=aY+cm
K=cn
L=co
goto aa
}
goto bk
ac:a0= *(*int32)(unsafe.Add(a,_consts[84]))
if a0==201{goto b
}
if 4294967195<uint32(a0-400){goto b
}
if j!=0{goto bl
}
ei= *(*int32)(unsafe.Add(a,_consts[96]))
if ei<1001{goto f
}
a1= *(*int32)(unsafe.Add(a,_consts[97]))
if a1==0{goto f
}
ej=Fn37990(m,a1,9319906)
a=m.M
if ej==0{goto f
}
ek=Fn37990(m,a1,9196094)
a=m.M
if ek==0{goto f
}
cq= *(*int32)(unsafe.Add(a,_consts[85]))
if cq!=0{goto bm
}
bn: *(*int32)(unsafe.Add(a,_consts[84]))=303
goto b
bl:if a0==j{goto b
}
cp= *(*int32)(unsafe.Add(a,_consts[85]))
if cp!=0{goto bo
}
bp: *(*int32)(unsafe.Add(a,_consts[84]))=j
goto b
bo:Fn11415(m,cp)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
goto bp
f:cr= *(*int32)(unsafe.Add(a,_consts[85]))
if cr!=0{goto bq
}
br: *(*int32)(unsafe.Add(a,_consts[84]))=302
goto b
bm:Fn11415(m,cq)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
goto bn
bq:Fn11415(m,cr)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
goto br
bs:al=cv
am=a2
goto j
ae:al=N
am=O
goto j
y:cu=1
cv=N+cu
cw=int32(*_u8(a,uint32(a3)))
if cw!=0{a3=a3+cu
N=cv
O=cw
goto ad
}
goto bs
af:Fn11415(m,cx)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
goto ag
ah:Fn11415(m,cy)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
goto ai
bt:eQ= *_i32(a,uint32(P))
Fn11415(m,eQ)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
goto ap
aj:ey=m.T0[cz].(func(*base.Module,int32,int32,int32)int32)(m,P,l0,28087216)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if ey&1==0{goto bt
}
goto ak
al:Q=cB
goto am
an:s=cC
bu:t= *_i32(a,uint32(s))
eE= *_i32(a,uint32(s)+12)
if uint32(eE)<=uint32(an){goto m
}
ao= *_i32(a,uint32(s)+8)
eF=int32(*_u8(a,uint32(ao+an)))
if eF!=58{goto m
}
if an==0{goto bv
}
cD=int32(*_u8(a,uint32(ao)))
if cD!=0{goto bw
}
cH=a5
bx:ap=cH
aq=0
n:eI=Fn37838(m,aq)
a=m.M
eJ=int32(*_u8(a,uint32(ap)))
eK=Fn37838(m,eJ)
a=m.M
cI=eI-eK
by:if cI!=0{goto m
}
ar= *_i32(a,uint32(s)+4)
if ar!=0{goto bz
}
*(*int32)(unsafe.Add(a,_consts[87]))=t
bA:if t!=0{goto bB
}
*(*int32)(unsafe.Add(a,_consts[98]))=ar
bC:Fn11415(m,ao)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
Fn11415(m,s)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=28087224
eO= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=eO-1
m:if t!=0{s=t
goto bu
}
goto ao
bv:cI=0
goto by
bw:cE=1
a6=ao+cE
u=a5
a7=an-cE
v=cD
bD:a8=int32(*_u8(a,uint32(u)))
if a8==0{ap=u
aq=v
goto n
}
if a7==0{ap=u
aq=v
goto n
}
if v!=a8{goto bE
}
bF:a9=1
cF=u+a9
cG=int32(*_u8(a,uint32(a6)))
if cG!=0{a6=a6+a9
u=cF
a7=a7-a9
v=cG
goto bD
}
cH=cF
goto bx
bE:eG=Fn37838(m,v)
a=m.M
eH=Fn37838(m,a8)
a=m.M
if eG!=eH{ap=u
aq=v
goto n
}
goto bF
bz: *_i32(a,uint32(ar))=t
goto bA
bB: *_i32(a,uint32(t)+4)=ar
goto bC
B:cM= *(*int32)(unsafe.Add(a,_consts[86]))
if cM!=0{goto bG
}
bH:cN= *(*int32)(unsafe.Add(a,_consts[87]))
if cN!=0{goto bI
}
bJ:Fn11415(m,b)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
goto d
av:cL=cK
goto aw
bG: *_i32(a,uint32(c)+28)=l
*_i32(a,uint32(c)+24)=b
eW=m.T0[cM].(func(*base.Module,int32,int32,int32)int32)(m,c+24,l0,28087216)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
goto bH
bI:w=cN
bK:x= *_i32(a,uint32(w))
eY= *_i32(a,uint32(w)+12)
if uint32(eY)<=uint32(l){goto o
}
as= *_i32(a,uint32(w)+8)
eZ=int32(*_u8(a,uint32(as+l)))
if(base.B2i32(ax!=0)&base.B2i32(uint32(ax)<uint32(l))^-1)&base.B2i32(eZ!=58)!=0{goto o
}
if l==0{goto bL
}
cO=int32(*_u8(a,uint32(as)))
if cO!=0{goto bM
}
cS=b
bN:at=cS
au=0
p:e2=Fn37838(m,au)
a=m.M
e3=int32(*_u8(a,uint32(at)))
e4=Fn37838(m,e3)
a=m.M
cT=e2-e4
bO:if cT!=0{goto o
}
av= *_i32(a,uint32(w)+4)
if av!=0{goto bP
}
*(*int32)(unsafe.Add(a,_consts[87]))=x
bQ:if x!=0{goto bR
}
*(*int32)(unsafe.Add(a,_consts[98]))=av
bS:Fn11415(m,as)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
Fn11415(m,w)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7=28087224
e8= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=e8-1
o:if x!=0{w=x
goto bK
}
goto bJ
bL:cT=0
goto bO
bM:cP=1
ba=as+cP
y=b
bb=l-cP
z=cO
bT:bc=int32(*_u8(a,uint32(y)))
if bc==0{at=y
au=z
goto p
}
if bb==0{at=y
au=z
goto p
}
if z!=bc{goto bU
}
bV:bd=1
cQ=y+bd
cR=int32(*_u8(a,uint32(ba)))
if cR!=0{ba=ba+bd
y=cQ
bb=bb-bd
z=cR
goto bT
}
cS=cQ
goto bN
bU:e0=Fn37838(m,z)
a=m.M
e1=Fn37838(m,bc)
a=m.M
if e0!=e1{at=y
au=z
goto p
}
goto bV
bP: *_i32(a,uint32(av))=x
goto bQ
bR: *_i32(a,uint32(x)+4)=av
goto bS
}
func Fn13164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var J,K,L,c,w,x,N,y,z,O,A,B,P,aH,aI,aJ int32
var aK,aL,aM,j,k,l,n,Q,R,S,T,U,V,W,X,Y int32
var o,p,f,g,Z,aN,aO,aP,aa,ab,q,r,h,i,ac,aQ int32
var aR,aS,ad,ae,s,t,C,D,u,v,E,F,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,af,ag,ah,ai,aj,ak,al,am,a4 int32
var an,a5,a6,ao,a7,ap,a8,a9,ba,bb,aq,bc,bd,ar,as,be int32
var at,au,bf,bg,bh,bi,bj,bk,bl,av,bm,aw,ax,bn,ay,az int32
var aA,aB,bo,aC,aD,b,bp,bq,br,G,bs,bt,e,bu,H,bv int32
var aE,aF,bw,bx,by,bz,aG,I,bA,bB,d,bC int32
var bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM int64
J= *(*int32)(unsafe.Add(a,_consts[100]))
K=int32(*_u8(a,uint32(l0)+24))
L=int32(*_u8(a,uint32(K)+uint32(_consts[101])))
c= *_i32(a,uint32(J+L<<2))
switch L-1{case 0:goto x
case 1:goto y
case 2:goto z
default:b=c
case 8,9,10,14:goto A
case 15:goto B
case 16:goto C
case 17:goto D
case 18:goto E
case 19:goto F
case 20:goto G
case 30:goto H
case 33:goto I
case 34:goto J
case 35:goto K
case 36:goto L
case 41:goto M
case 60:goto N
case 62:goto O
case 64:goto P
case 65:goto Q
case 77:goto R
case 80:goto S
case 115:goto T
case 116:goto U
case 149:goto V
case 189:goto W
}
a:bp= *(*int32)(unsafe.Add(a,_consts[102]))
if b&65536!=0{goto X
}
G=0
Y:if b&131072!=0{goto Z
}
e=G
aa:if uint32(b)<262144{d=e
goto c
}
if b&524288!=0{goto ab
}
if b&1048576!=0{goto ac
}
if b&262144!=0{goto ad
}
if b&16777216!=0{goto ae
}
if b&2097152!=0{goto af
}
if b&33554432==0{d=e
goto c
}
bB= *(*int32)(unsafe.Add(a,_consts[103]))
d=e<<1|base.B2i32(bB!= -1)
c:bC= *_i32(a,uint32(bp+(d+b&65535)<<2))
*_i32(a,uint32(l0))=bC
return
b:b=c
goto a
V:bo=int32(*_u8(a,uint32(J+K<<2)+2))
if bo&128==0{goto b
}
aC=int32(*_u8(a,uint32(l0)+25))
aD=int32(*_u8(a,uint32(l0)+26))
if uint32(aD)<=uint32(aC){goto b
}
*_u8(a,uint32(l0)+25)=uint8(aD)
*_u8(a,uint32(l0)+26)=uint8(aC)
bM= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bM,int64(32))
goto b
A:aA=int32(*_u8(a,uint32(l0)+25))
aB=int32(*_u8(a,uint32(l0)+26))
if uint32(aB)<=uint32(aA){goto b
}
*_u8(a,uint32(l0)+25)=uint8(aB)
*_u8(a,uint32(l0)+26)=uint8(aA)
bL= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bL,int64(32))
goto b
W:bn=int32(*_u8(a,uint32(l0)+25))
if bn!=1{goto ag
}
ay=c
ah:if l1&2047==128{goto ai
}
az=c
aj:b=az
goto a
U:bm=int32(*_u8(a,uint32(l0)+26))
if bm!=0{goto ak
}
aw=69006
al:if l1&1025!=0{goto am
}
ax=aw
an:b=ax
goto a
T:bh=int32(*_u8(a,uint32(l0)+26))
if bh!=0{goto b
}
bi= *_i32(a,uint32(l0)+8)
if 12<uint32(bi){goto b
}
bj=int32(*_u8(a,uint32(l0)+25))
if bj!=1{goto b
}
bk= *_i32(a,uint32(l0)+4)
bl=int32(*_u8(a,uint32(bk)+9))
if bl!=0{goto ao
}
av=3481
ap:b=av
goto a
S:if l2&1987!=0{goto b
}
bf=int32(*_u8(a,uint32(l0)+25))
if bf==1{goto aq
}
ar:b=200053
goto a
R:be=int32(*_u8(a,uint32(l0)+26))
if be==8{goto as
}
at=c
at:if l1&2046==128{goto au
}
au=c
av:b=au
goto a
Q:bc=int32(*_u8(a,uint32(l0)+26))
if bc!=0{goto b
}
bd= *_i32(a,uint32(l0)+8)
if uint32(bd)<13{goto aw
}
ar=c
ax:if l1&1025!=0{goto ay
}
as=ar
az:b=as
goto a
P:a8=int32(*_u8(a,uint32(l0)+25))
if a8!=1{goto b
}
a9=int32(*_u8(a,uint32(l0)+26))
if a9!=0{goto b
}
ba= *_i32(a,uint32(l0)+4)
bb=int32(*_u8(a,uint32(ba)+9))
if bb!=0{goto aA
}
aq=3480
aB:b=aq
goto a
O:a7= *_i32(a,uint32(l0)+8)
if a7==1022{goto aC
}
ap=c
aD:b=ap
goto a
N:a5= *_i32(a,uint32(l0)+8)
a6= *_i32(a,uint32(a5)+12)
if a6!=0{goto aE
}
ao=c
aF:b=ao
goto a
M:a4= *_i32(a,uint32(l0)+4)
if uint32(l0)<uint32(a4){goto aG
}
an=c
aH:b=an
goto a
L:if l3==16{goto aI
}
al=3429
aJ:if l1==16{goto aK
}
am=c
aL:b=am
goto a
K:if l3==16{goto aM
}
aj=3427
aN:if l1==16{goto aO
}
ak=c
aP:b=ak
goto a
J:if l3==16{goto aQ
}
ah=527712
aR:if l1==16{goto aS
}
ai=c
aT:b=ai
goto a
I:if l3==16{goto aU
}
af=527708
aV:if l1==16{goto aW
}
ag=c
aX:b=ag
goto a
H:switch l1-16{case 0:b=68966
goto a
default:case 16:goto aY
}
a1=int32(*_u8(a,uint32(l0)+25))
if a1==1{goto aZ
}
if l1&961!=0{b=c
goto a
}
a0:b=68976
goto a
G:if l1!=16{goto m
}
if l2!=16{goto m
}
aX=int32(*_u8(a,uint32(l0)+25))
if aX==1{goto a1
}
a2:b=2297028
goto a
F:if l1!=16{goto n
}
if l2!=16{goto n
}
aT=int32(*_u8(a,uint32(l0)+25))
if aT==1{goto a3
}
a4:b=2296878
goto a
d:b=10685395
goto a
o:if l1!=32{goto b
}
if l2!=32{goto b
}
if F!=1{goto d
}
if E==1{b=c
goto a
}
goto d
e:b=10685320
goto a
E:u=int32(*_u8(a,uint32(l0)+25))
v=int32(*_u8(a,uint32(l0)+26))
if uint32(v)<=uint32(u){goto a5
}
*_u8(a,uint32(l0)+25)=uint8(v)
*_u8(a,uint32(l0)+26)=uint8(u)
bK= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bK,int64(32))
E=u
F=v
a6:if l1!=16{goto o
}
if l2!=16{goto o
}
if F!=1{goto e
}
if E==1{b=c
goto a
}
goto e
f:b=10685245
goto a
p:if l1!=32{goto b
}
if l2!=32{goto b
}
if D!=1{goto f
}
if C==1{b=c
goto a
}
goto f
g:b=10685170
goto a
D:s=int32(*_u8(a,uint32(l0)+25))
t=int32(*_u8(a,uint32(l0)+26))
if uint32(t)<=uint32(s){goto a7
}
*_u8(a,uint32(l0)+25)=uint8(t)
*_u8(a,uint32(l0)+26)=uint8(s)
bJ= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bJ,int64(32))
C=s
D=t
a8:if l1!=16{goto p
}
if l2!=16{goto p
}
if D!=1{goto g
}
if C==1{b=c
goto a
}
goto g
C:q=int32(*_u8(a,uint32(l0)+25))
r=int32(*_u8(a,uint32(l0)+26))
if uint32(r)<=uint32(q){goto a9
}
*_u8(a,uint32(l0)+25)=uint8(r)
*_u8(a,uint32(l0)+26)=uint8(q)
bI= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bI,int64(32))
h=r
i=q
ba:if l1!=16{goto q
}
if l2!=16{goto q
}
if h!=1{goto e
}
if i!=1{goto e
}
b=c
goto a
B:o=int32(*_u8(a,uint32(l0)+25))
p=int32(*_u8(a,uint32(l0)+26))
if uint32(p)<=uint32(o){goto bb
}
*_u8(a,uint32(l0)+25)=uint8(p)
*_u8(a,uint32(l0)+26)=uint8(o)
bH= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bH,int64(32))
f=p
g=o
bc:if l1!=16{goto r
}
if l2!=16{goto r
}
if f!=1{goto g
}
if g!=1{goto g
}
b=c
goto a
z:j=int32(*_u8(a,uint32(l0)+25))
k=int32(*_u8(a,uint32(l0)+26))
if uint32(k)<=uint32(j){goto bd
}
*_u8(a,uint32(l0)+25)=uint8(k)
*_u8(a,uint32(l0)+26)=uint8(j)
bG= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bG,int64(32))
l=k
n=j
be:if l2!=16{goto h
}
if l1!=16{goto h
}
if l3!=16{goto h
}
Q=8587943
if n!=1{goto bf
}
R=c
bg:if l!=1{goto bh
}
S=R
bi:b=S
goto a
y:if l2!=16{goto i
}
if l1!=16{goto i
}
if l3!=16{goto i
}
aH=int32(*_u8(a,uint32(l0)+25))
if aH==1{goto bj
}
bk:b=199260
goto a
x:if l2!=16{goto j
}
if l1!=16{goto j
}
if l3!=16{goto j
}
w=int32(*_u8(a,uint32(l0)+26))
x=int32(*_u8(a,uint32(l0)+25))
if x==1{goto bl
}
bm:N=8587793
if uint32(w&255)<=uint32(x){b=N
goto a
}
*_u8(a,uint32(l0)+25)=uint8(w)
*_u8(a,uint32(l0)+26)=uint8(x)
bD= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bD,int64(32))
b=N
goto a
j:if l1!=16{goto s
}
if l2!=16{goto s
}
y=int32(*_u8(a,uint32(l0)+26))
z=int32(*_u8(a,uint32(l0)+25))
if z==1{goto bn
}
bo:O=8587818
if uint32(y&255)<=uint32(z){b=O
goto a
}
*_u8(a,uint32(l0)+25)=uint8(y)
*_u8(a,uint32(l0)+26)=uint8(z)
bE= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bE,int64(32))
b=O
goto a
bl:if w&255==1{b=c
goto a
}
goto bm
s:if l1!=32{goto b
}
if l2!=32{goto b
}
A=int32(*_u8(a,uint32(l0)+26))
B=int32(*_u8(a,uint32(l0)+25))
if B==1{goto bp
}
bq:P=8587843
if uint32(A&255)<=uint32(B){b=P
goto a
}
*_u8(a,uint32(l0)+25)=uint8(A)
*_u8(a,uint32(l0)+26)=uint8(B)
bF= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=base.I64_rotl(bF,int64(32))
b=P
goto a
bn:if y&255==1{b=c
goto a
}
goto bo
bp:if A&255==1{b=c
goto a
}
goto bq
i:if l1!=16{goto t
}
if l2!=16{goto t
}
aJ=int32(*_u8(a,uint32(l0)+25))
if aJ==1{goto br
}
bs:b=199285
goto a
bj:aI=int32(*_u8(a,uint32(l0)+26))
if aI==1{b=c
goto a
}
goto bk
t:if l1!=32{goto b
}
if l2!=32{goto b
}
aL=int32(*_u8(a,uint32(l0)+25))
if aL==1{goto bt
}
bu:b=199310
goto a
br:aK=int32(*_u8(a,uint32(l0)+26))
if aK==1{b=c
goto a
}
goto bs
bt:aM=int32(*_u8(a,uint32(l0)+26))
if aM==1{b=c
goto a
}
goto bu
bd:l=j
n=k
goto be
h:if l1!=16{goto u
}
if l2!=16{goto u
}
T=8587968
if n!=1{goto bv
}
U=c
bw:if l!=1{goto bx
}
V=U
by:b=V
goto a
bf:R=Q
goto bg
bh:S=Q
goto bi
u:if l1!=32{goto b
}
if l2!=32{goto b
}
W=8587993
if n!=1{goto bz
}
X=c
bA:if l!=1{goto bB
}
Y=X
bC:b=Y
goto a
bv:U=T
goto bw
bx:V=T
goto by
bz:X=W
goto bA
bB:Y=W
goto bC
bb:f=o
g=p
goto bc
r:if l1!=32{goto v
}
if l2!=32{goto v
}
if f!=1{goto f
}
if g!=1{goto f
}
b=c
goto a
v:if g!=1{goto k
}
Z= *_i32(a,uint32(l0)+8)
aN=int32(*_u8(a,uint32(Z)+8))
if aN!=7{goto k
}
aO= *_i32(a,uint32(Z))
aP= *_i32(a,uint32(aO)+24)
if aP!=0{goto k
}
if f!=1{goto bD
}
aa=c
bE:b=aa
goto a
k:if f!=8{goto b
}
if(l1|l2)&1025!=0{goto b
}
if g&9==0{goto b
}
if l1&l2&131072!=0{goto bF
}
ab=8522788
bG:b=ab
goto a
bD:aa=10488862
goto bE
bF:ab=c
goto bG
a9:h=q
i=r
goto ba
q:if l1!=32{goto w
}
if l2!=32{goto w
}
if h!=1{goto d
}
if i!=1{goto d
}
b=c
goto a
w:if i!=1{goto l
}
ac= *_i32(a,uint32(l0)+8)
aQ=int32(*_u8(a,uint32(ac)+8))
if aQ!=7{goto l
}
aR= *_i32(a,uint32(ac))
aS= *_i32(a,uint32(aR)+24)
if aS!=0{goto l
}
if h!=1{goto bH
}
ad=c
bI:b=ad
goto a
l:if h!=8{goto b
}
if(l1|l2)&1025!=0{goto b
}
if i&9==0{goto b
}
if l1&l2&131072!=0{goto bJ
}
ae=8522793
bK:b=ae
goto a
bH:ad=10488865
goto bI
bJ:ae=c
goto bK
a7:C=t
D=s
goto a8
a5:E=v
F=u
goto a6
n:if l1!=32{goto b
}
if l2!=32{goto b
}
aV=int32(*_u8(a,uint32(l0)+25))
if aV==1{goto bL
}
bM:b=2296953
goto a
a3:aU=int32(*_u8(a,uint32(l0)+26))
if aU==1{b=c
goto a
}
goto a4
bL:aW=int32(*_u8(a,uint32(l0)+26))
if aW==1{b=c
goto a
}
goto bM
m:if l1!=32{goto b
}
if l2!=32{goto b
}
aZ=int32(*_u8(a,uint32(l0)+25))
if aZ==1{goto bN
}
bO:b=2297103
goto a
a1:aY=int32(*_u8(a,uint32(l0)+26))
if aY==1{b=c
goto a
}
goto a2
bN:a0=int32(*_u8(a,uint32(l0)+26))
if a0==1{b=c
goto a
}
goto bO
aY:b=68971
goto a
aZ:a2= *_i32(a,uint32(l0)+4)
a3=int32(*_u8(a,uint32(a2)+9))
if a3==0{goto a0
}
b=c
goto a
aU:af=527706
goto aV
aW:ag=af
goto aX
aQ:ah=527710
goto aR
aS:ai=ah
goto aT
aM:aj=3426
goto aN
aO:ak=aj
goto aP
aI:al=3428
goto aJ
aK:am=al
goto aL
aG:an=2576
goto aH
aE:ao=2569
goto aF
aC:ap=2570
goto aD
aA:aq=c
goto aB
aw:ar=69011
goto ax
ay:as=c
goto az
as:at=527770
goto at
au:au=at
goto av
aq:bg=int32(*_u8(a,uint32(l0)+26))
if bg==1{b=c
goto a
}
goto ar
ao:av=c
goto ap
ak:aw=c
goto al
am:ax=c
goto an
ag:ay=68107
goto ah
ai:az=ay
goto aj
X:bq=int32(*_u8(a,uint32(l0)+25))
br= *_i32(a,uint32(bq<<2)+uint32(_consts[104]))
G=br
goto Y
Z:bs=int32(*_u8(a,uint32(l0)+26))
bt= *_i32(a,uint32(bs<<2)+uint32(_consts[104]))
e=bt+G*5
goto aa
ab:bu=int32(*_u8(a,uint32(l0)+27))
H=e<<1|base.B2i32(bu!=0)
bv= *(*int32)(unsafe.Add(a,_consts[103]))
if bv!= -1{goto bP
}
aE=H
bQ:if int32(uint32(b&33554432)>>25)!=0{goto bR
}
aF=H
bS:d=aF
goto c
bP:aE=H+2
goto bQ
bR:aF=aE
goto bS
ac:bw= *_i32(a,uint32(l0)+8)
d=e<<1|base.B2i32(uint32(bw)<13)
goto c
ad:bx=int32(*_u8(a,uint32(l0)+53))
by= *_i32(a,uint32(bx<<2)+uint32(_consts[104]))
d=by+e*5
goto c
ae:bz= *_i32(a,uint32(l0)+16)
aG=1
d=bz&aG|e<<(uint(aG)%32)
goto c
af:I=e*3
bA=int32(*_u8(a,uint32(l0)+27))
switch bA-18{case 0:goto bT
default:d=I
goto c
case 16:}
d=I+2
goto c
bT:d=I+1
goto c
}
func Fn14893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dB,hK,b8,bd,be,dC,bG,dD,dE,dF,b9,hL,dG,dH,hM,dI int32
var bH,dJ,ca,dK,cb,N,dL,dM,dN,b,f,O,g,c,w,d int32
var h,i,cc,l,k,P,Q,p,x,R,y,S,bI,T,dO,hN int32
var hO,bf,dP,dQ,dR,dS,bg,dT,dU,dV,dW,dX,bh,U,hP,hQ int32
var dY,cd,V,hR,hS,dZ,ce,C,d0,cf,bJ,q,hT,d1,d2,hU int32
var cg,hV,d3,hW,d4,d5,bK,d6,hX,d7,W,d8,hY,d9,hZ,h0 int32
var ea,eb,ec,ed,ch,ee,ci,ef,X,Y,eg,cj,eh,h1,h2,ei int32
var ej,bL,ek,ck,el,em,en,Z,bi,h3,h4,eo,aa,cl,h5,h6 int32
var ep,ab,ac,eq,er,cm,cn,es,co,bM,r,h7,et,eu,h8,cp int32
var h9,ia,ev,ew,bN,ex,ib,ey,ad,ez,eA,ic,eB,eC,eD,eE int32
var cq,eF,cr,eG,ae,af,eH,cs,eI,id,ie,eJ,eK,bO,eL,ct int32
var eM,eN,eO,ag,bj,ig,ih,eP,ah,cu,ii,ij,eQ,ai,aj,eR int32
var eS,cv,cw,eT,cx,bP,s,ik,eU,eV,il,cy,im,in,eW,eX int32
var bQ,eY,io,eZ,ak,e0,e1,ip,e2,e3,e4,e5,cz,e6,cA,e7 int32
var al,am,e8,cB,e9,iq,ir,fa,fb,bR,fc,cC,fd,fe,ff,an int32
var bk,is,it,fg,ao,cD,iu,iv,fh,ap,aq,fi,fj,cE,cF,D int32
var iw,bS,cG,ix,cH,ar,E,F,cI,as,e,iy,iz,bl,fk,fl int32
var fm,at,fn,fo,fp,fq,bm,au,iA,iB,fr,cJ,av,iC,iD,cK int32
var fs,cL,z,A,G,ft,cM,bT,t,iE,fu,fv,iF,cN,iG,fw int32
var iH,fx,fy,bU,fz,iI,fA,aw,fB,iJ,fC,iK,iL,fD,fE,fF int32
var fG,cO,cP,fH,ax,ay,fI,cQ,fJ,iM,iN,fK,fL,bV,fM,cR int32
var fN,fO,fP,az,bn,iO,iP,fQ,aA,cS,iQ,iR,fR,aB,aC,fS int32
var fT,cT,cU,fU,cV,bW,u,iS,fV,fW,iT,cW,iU,iV,fX,fY int32
var bX,fZ,iW,f0,aD,f1,f2,iX,f3,f4,f5,f6,cX,cY,f7,aE int32
var aF,f8,cZ,f9,iY,iZ,ga,gb,bY,gc,c0,gd,ge,gf,aG,bo int32
var i0,i1,gg,aH,c1,i2,i3,gh,aI,aJ,gi,gj,c2,c3,gk,c4 int32
var bZ,v,i4,gl,gm,i5,c5,i6,i7,gn,gp,b0,gq,i8,gr,aK int32
var gs,gt,i9,gu,gv,gw,gx,c6,c7,gy,aL,aM,gz,c8,gA,ja int32
var jb,gB,gC,b1,gD,c9,gE,gF,gG,aN,bp,jc,jd,gH,aO,da int32
var je,jf,gI,aP,aQ,gJ,gK,db,dc,aR,dd,gL,de,df,dg,bq int32
var H,aS,dh,b2,br,jg,gM,jh,di,bs,bt,dj,B,dk,b3,I int32
var J,b4,bu,aT,gN,gO,gP,gQ,gR,gS,bv,aU,gT,gU,gV,gW int32
var aV,dl,gX,dm,dn,gY,ji,do,gZ,g0,g1,g2,g3,n,o,jj int32
var g4,jk,g5,jl,g6,jm,g7,jn,g8,jo,g9,jp,ha,jq,hb,hc int32
var jr,dp,js,jt,ju,hd,K,he,jv,hf,jw,b5,j,dq,hg,dr int32
var L,ds,aW,dt,jx,jy,bw,du,hh,hi,hj,hk,bx,hl,hm,hn int32
var ho,hp,aX,by,jz,jA,hq,aY,dv,jB,jC,hr,b6,hs,jD,aZ int32
var ht,jE,hu,jF,hv,a0,bz,bA,a1,a2,a3,a4,a5,a6,bB,a7 int32
var a8,bC,a9,ba,bD,bE,bb,bF,bc,dw,hw,b7,hx,hy,dx,dy int32
var hz,dz,hA,hB,hC,dA,hD,hE,hF int32
var hG,jG,jH,hH,jI,jJ,hI,jK,jL,hJ,jM,jN,jO,jP,jQ,jR int64
var jS,jT,jU,jV,jW,jX,jY,jZ,j0,j1,j2,j3 int64
_=iw
dB=0
hK=m.G0
b8=hK-16
m.G0=b8
bd= *_i32(a,uint32(l2)+4)
be= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=dB
dC= *_i32(a,uint32(l0)+4)
bG= *_i32(a,uint32(l0)+12)
dD=dC+bG
dE=base.B2i32(l3==dD)
dF=l3+dE
b9=dF-dC
hL= *_i32(a,uint32(l0)+184)
dG=int32(1)<<(uint(hL)%32)
if uint32(dG)<uint32(b9-bG){goto ak
}
dH=bG
al:hM= *_i32(a,uint32(l0)+24)
if hM!=0{goto am
}
dI=dH
an:bH=b9-dI
dJ=base.B2i32(uint32(bH)<uint32(be))
if uint32(bH)<uint32(be){goto ao
}
ca=be
ap:dK=base.B2i32(uint32(bH)<uint32(bd))
if uint32(bH)<uint32(bd){goto aq
}
cb=bd
ar:N=l3+l4
if dE<l4-8{goto as
}
dw=l2
hw=l3
b7=ca
hx=N
hy=b8
dx=cb
dy=be
hz=bd
dz=dJ
hA=dK
at:if dz!=0{goto au
}
hB=0
av:if b7!=0{goto aw
}
hC=hB
ax: *_i32(a,uint32(dw))=hC
if hA!=0{goto ay
}
dA=0
az:if b7!=0{goto aA
}
hD=dA
aB:if dz!=0{goto aC
}
hE=dA
aD:if dx!=0{goto aE
}
hF=hE
aF: *_i32(a,uint32(dw)+4)=hF
m.G0=hy+16
return hx-hw
ak:dH=b9-dG
goto al
am:dI=bG
goto an
ao:ca=dB
goto ap
aq:cb=0
goto ar
as:dL=4
dM= *_i32(a,uint32(l0)+200)
if uint32(dM)<=uint32(dL){goto aG
}
dN=dM
aH:b=l0
f=l1
O=l2
g=l3
c=dF
w=ca
d=N
h=b8
i=N-3
cc=cb
l=N-8
k=N-32
P=be
Q=bd
p=N-1
x=dD
R=dJ
y=dN-4
S=dK
aI:bI=0
T=bI-w
dO=c+1
if w==bI{C=bI
goto g
}
hN= *_i32(a,uint32(dO-w))
hO= *_i32(a,uint32(c)+1)
if hN!=hO{C=bI
goto g
}
bf=c+5
dP=bf+T
if uint32(i)<=uint32(bf){goto aJ
}
dQ= *_i32(a,uint32(dP))
dR= *_i32(a,uint32(bf))
if dQ!=dR{goto aK
}
dS=c+9
bg=0
aL:dT=bg+dS
if uint32(i)<=uint32(dT){goto aM
}
dU=bg+4
dV= *_i32(a,uint32(bg+(dS+T)))
dW= *_i32(a,uint32(dT))
if dV==dW{bg=dU
goto aL
}
ce=int32(uint32(base.I32_ctz(dW^dV))>>3)+dU
h:C=ce+4
g: *_i32(a,uint32(h)+12)=999999999
switch y{case 0:goto aN
case 1:goto aO
default:}
eT= *_i32(a,uint32(b)+188)
cx= *_i32(a,uint32(b)+16)
bP= *_i32(a,uint32(b)+4)
s=c-bP
ik= *_i32(a,uint32(b)+184)
eU=int32(1)<<(uint(ik)%32)
if uint32(eU)<uint32(s-cx){goto aP
}
eV=cx
aQ:il= *_i32(a,uint32(b)+24)
if il!=0{goto aR
}
cy=eV
aS:im= *_i32(a,uint32(b)+196)
in= *_i32(a,uint32(b)+192)
hH=base.I64_extend_i32_u(64-in)
eW= *_i32(a,uint32(b)+92)
eX= *_i32(a,uint32(b)+100)
bQ= *_i32(a,uint32(b)+28)
if uint32(s)<=uint32(bQ){goto i
}
eY= -1
io= *_i32(a,uint32(b)+220)
if uint32(s)<uint32(bQ){goto aT
}
eZ=s
aU:ak=bQ
aV:e0=2
jI= *_i64(a,uint32(ak+bP))
e1=eW+base.I32_wrap_i64(int64(uint64(jI*-3523014627193847808)>>(uint(hH)%64)))<<(uint(e0)%32)
ip= *_i32(a,uint32(e1))
*_i32(a,uint32(eX+ak&int32(int64(eY<<(uint(eT)%32))^int64(eY))<<(uint(e0)%32)))=ip
*_i32(a,uint32(e1))=ak
if io!=0{goto i
}
if ak!=eZ-1{ak=ak+1
goto aV
}
i: *_i32(a,uint32(b)+28)=s
jJ= *_i64(a,uint32(c))
e2= *_i32(a,uint32(eW+base.I32_wrap_i64(int64(uint64(jJ*-3523014627193847808)>>(uint(hH)%64)))<<2))
if uint32(e2)<uint32(cy){cE=3
goto j
}
e3=int32(1)<<(uint(eT)%32)
e4=s-e3
if uint32(e4)<=uint32(s){goto aW
}
e5=0
aX:cz=1
e6=4
cA=3
e7=d-cA
al=cA
am=e2
e8=cz<<(uint(im)%32)
aY:cB=am+bP
e9=3
iq= *_i32(a,uint32(cB+al-e9))
ir= *_i32(a,uint32(c+al-e9))
if iq!=ir{aq=al
goto k
}
if uint32(e7)<=uint32(c){goto aZ
}
fa= *_i32(a,uint32(cB))
fb= *_i32(a,uint32(c))
if fa==fb{goto a0
}
ap=int32(uint32(base.I32_ctz(fa^fb))>>3)
l:if uint32(ap)<=uint32(al){aq=al
goto k
}
*_i32(a,uint32(h+12))=s+cA-am
if c+ap==d{cE=ap
goto j
}
aq=ap
k:if uint32(am)<=uint32(e5){goto a1
}
fi=e8-1
if fi==0{goto a2
}
fj= *_i32(a,uint32(eX+am&(e3-cz)<<2))
if uint32(cy)<=uint32(fj){al=aq
am=fj
e8=fi
goto aY
}
cE=aq
j:cF=cE
m:D=cF
n:iw=base.B2i32(uint32(C)<uint32(D))
if uint32(C)<uint32(D){goto a3
}
bS=C
a4:if 4<=uint32(bS){goto a5
}
hd=c-g
*_i32(a,uint32(b)+220)=base.B2i32(2047<uint32(hd))
bz=b
bA=f
a1=O
a2=g
a3=c+int32(uint32(hd)>>8)+1
a4=w
a5=d
a6=h
bB=i
a7=cc
a8=l
bC=k
a9=P
ba=Q
bD=p
bE=x
bb=R
bF=y
bc=S
b:if uint32(a3)<uint32(a8){b=bz
f=bA
O=a1
g=a2
c=a3
w=a4
d=a5
h=a6
i=bB
cc=a7
l=a8
k=bC
P=a9
Q=ba
p=bD
x=bE
R=bb
y=bF
S=bc
goto aI
}
dw=a1
hw=a2
b7=a4
hx=a5
hy=a6
dx=a7
dy=a9
hz=ba
dz=bb
hA=bc
goto at
aG:dN=dL
goto aH
aK:ce=int32(uint32(base.I32_ctz(dR^dQ))>>3)
goto h
o:if uint32(p)<=uint32(U){cd=bh
V=U
goto p
}
hP=int32(*_u16(a,uint32(bh)))
hQ=int32(*_u16(a,uint32(U)))
if hP!=hQ{cd=bh
V=U
goto p
}
dY=2
cd=bh+dY
V=U+dY
p:if uint32(V)<uint32(d){goto a6
}
dZ=V
a7:ce=dZ-bf
goto h
aJ:bh=dP
U=bf
goto o
aM:dX=bg+c+9
bh=dX+T
U=dX
goto o
a6:hR=int32(*_u8(a,uint32(cd)))
hS=int32(*_u8(a,uint32(V)))
dZ=V+base.B2i32(hR==hS)
goto a7
d: *_i32(a,uint32(K))=aS
*_u16(a,uint32(K)+4)=uint16(I)
he=dj-3
if 65536<=uint32(he){goto a8
}
a9: *_u16(a,uint32(K)+6)=uint16(he)
hf=K+8
*_i32(a,uint32(f)+4)=hf
jw= *_i32(a,uint32(b)+220)
if jw!=0{goto ba
}
bb:b5=dj+B
if b3==0{goto q
}
if uint32(l)<uint32(b5){goto q
}
dq=b5
dr=hf
ds=b3
dt=dk
j=dq
hg=dr
L=ds
aW=dt
bc:jx= *_i32(a,uint32(j))
jy= *_i32(a,uint32(j-L))
if jx!=jy{goto bd
}
bw=j+4
du=0-L
hh=bw+du
if uint32(i)<=uint32(bw){goto be
}
hi= *_i32(a,uint32(hh))
hj= *_i32(a,uint32(bw))
if hi!=hj{goto bf
}
hk=j+8
bx=0
bg:hl=bx+hk
if uint32(i)<=uint32(hl){goto bh
}
hm=bx+4
hn= *_i32(a,uint32(bx+(hk+du)))
ho= *_i32(a,uint32(hl))
if hn==ho{bx=hm
goto bg
}
b6=int32(uint32(base.I32_ctz(hn^ho))>>3)+hm
r:if uint32(j)<=uint32(k){goto bi
}
aZ=hg
bj:ht=1
*_i32(a,uint32(aZ))=ht
jE=0
*_u16(a,uint32(aZ)+4)=uint16(jE)
hu=b6+ht
if 65536<=uint32(hu){goto bk
}
bl: *_u16(a,uint32(aZ)+6)=uint16(hu)
hv=aZ+8
*_i32(a,uint32(f)+4)=hv
a0=j+b6+4
if aW==0{goto bm
}
if uint32(a0)<=uint32(l){dq=a0
dr=hv
ds=aW
dt=L
j=dq
hg=dr
L=ds
aW=dt
goto bc
}
bz=b
bA=f
a1=O
a2=a0
a3=a0
a4=L
a5=d
a6=h
bB=i
a7=aW
a8=l
bC=k
a9=P
ba=Q
bD=p
bE=x
bb=R
bF=y
bc=S
goto b
aO:es= *_i32(a,uint32(b)+188)
co= *_i32(a,uint32(b)+16)
bM= *_i32(a,uint32(b)+4)
r=c-bM
h7= *_i32(a,uint32(b)+184)
et=int32(1)<<(uint(h7)%32)
if uint32(et)<uint32(r-co){goto bn
}
eu=co
bo:h8= *_i32(a,uint32(b)+24)
if h8!=0{goto bp
}
cp=eu
bq:h9= *_i32(a,uint32(b)+196)
ia= *_i32(a,uint32(b)+192)
hG=base.I64_extend_i32_u(64-ia)
ev= *_i32(a,uint32(b)+92)
ew= *_i32(a,uint32(b)+100)
bN= *_i32(a,uint32(b)+28)
if uint32(r)<=uint32(bN){goto s
}
ex= -1
ib= *_i32(a,uint32(b)+220)
if uint32(r)<uint32(bN){goto br
}
ey=r
bs:ad=bN
bt:ez=2
jG= *_i64(a,uint32(ad+bM))
eA=ev+base.I32_wrap_i64(int64(uint64(jG*-3523014627271114752)>>(uint(hG)%64)))<<(uint(ez)%32)
ic= *_i32(a,uint32(eA))
*_i32(a,uint32(ew+ad&int32(int64(ex<<(uint(es)%32))^int64(ex))<<(uint(ez)%32)))=ic
*_i32(a,uint32(eA))=ad
if ib!=0{goto s
}
if ad!=ey-1{ad=ad+1
goto bt
}
s: *_i32(a,uint32(b)+28)=r
jH= *_i64(a,uint32(c))
eB= *_i32(a,uint32(ev+base.I32_wrap_i64(int64(uint64(jH*-3523014627271114752)>>(uint(hG)%64)))<<2))
if uint32(eB)<uint32(cp){cv=3
goto t
}
eC=int32(1)<<(uint(es)%32)
eD=r-eC
if uint32(eD)<=uint32(r){goto bu
}
eE=0
bv:cq=1
eF=4
cr=3
eG=d-cr
ae=cr
af=eB
eH=cq<<(uint(h9)%32)
bw:cs=af+bM
eI=3
id= *_i32(a,uint32(cs+ae-eI))
ie= *_i32(a,uint32(c+ae-eI))
if id!=ie{aj=ae
goto u
}
if uint32(eG)<=uint32(c){goto bx
}
eJ= *_i32(a,uint32(cs))
eK= *_i32(a,uint32(c))
if eJ==eK{goto by
}
ai=int32(uint32(base.I32_ctz(eJ^eK))>>3)
v:if uint32(ai)<=uint32(ae){aj=ae
goto u
}
*_i32(a,uint32(h+12))=r+cr-af
if c+ai==d{cv=ai
goto t
}
aj=ai
u:if uint32(af)<=uint32(eE){goto bz
}
eR=eH-1
if eR==0{goto bA
}
eS= *_i32(a,uint32(ew+af&(eC-cq)<<2))
if uint32(cp)<=uint32(eS){ae=aj
af=eS
eH=eR
goto bw
}
cv=aj
t:cw=cv
w:D=cw
goto n
aN:d0= *_i32(a,uint32(b)+188)
cf= *_i32(a,uint32(b)+16)
bJ= *_i32(a,uint32(b)+4)
q=c-bJ
hT= *_i32(a,uint32(b)+184)
d1=int32(1)<<(uint(hT)%32)
if uint32(d1)<uint32(q-cf){goto bB
}
d2=cf
bC:hU= *_i32(a,uint32(b)+24)
if hU!=0{goto bD
}
cg=d2
bE:hV= *_i32(a,uint32(b)+192)
d3=32-hV
hW= *_i32(a,uint32(b)+196)
d4= *_i32(a,uint32(b)+92)
d5= *_i32(a,uint32(b)+100)
bK= *_i32(a,uint32(b)+28)
if uint32(q)<=uint32(bK){goto x
}
d6= -1
hX= *_i32(a,uint32(b)+220)
if uint32(q)<uint32(bK){goto bF
}
d7=q
bG:W=bK
bH:d8=2
hY= *_i32(a,uint32(W+bJ))
d9=d4+int32(uint32(hY*-1640531535)>>(uint(d3)%32))<<(uint(d8)%32)
hZ= *_i32(a,uint32(d9))
*_i32(a,uint32(d5+W&int32(int64(d6<<(uint(d0)%32))^int64(d6))<<(uint(d8)%32)))=hZ
*_i32(a,uint32(d9))=W
if hX!=0{goto x
}
if W!=d7-1{W=W+1
goto bH
}
x: *_i32(a,uint32(b)+28)=q
h0= *_i32(a,uint32(c))
ea= *_i32(a,uint32(d4+int32(uint32(h0*-1640531535)>>(uint(d3)%32))<<2))
if uint32(ea)<uint32(cg){cm=3
goto y
}
eb=int32(1)<<(uint(d0)%32)
ec=q-eb
if uint32(ec)<=uint32(q){goto bI
}
ed=0
bJ:ch=1
ee=4
ci=3
ef=d-ci
X=ea
Y=ci
eg=ch<<(uint(hW)%32)
bK:cj=X+bJ
eh=3
h1= *_i32(a,uint32(cj+Y-eh))
h2= *_i32(a,uint32(c+Y-eh))
if h1!=h2{ac=Y
goto z
}
if uint32(ef)<=uint32(c){goto bL
}
ei= *_i32(a,uint32(cj))
ej= *_i32(a,uint32(c))
if ei==ej{goto bM
}
ab=int32(uint32(base.I32_ctz(ei^ej))>>3)
A:if uint32(ab)<=uint32(Y){ac=Y
goto z
}
*_i32(a,uint32(h+12))=q+ci-X
if c+ab==d{cm=ab
goto y
}
ac=ab
z:if uint32(X)<=uint32(ed){goto bN
}
eq=eg-1
if eq==0{goto bO
}
er= *_i32(a,uint32(d5+X&(eb-ch)<<2))
if uint32(cg)<=uint32(er){X=er
Y=ac
eg=eq
goto bK
}
cm=ac
y:cn=cm
B:D=cn
goto n
bB:d2=q-d1
goto bC
bD:cg=cf
goto bE
bF:d7=bK
goto bG
bI:ed=ec
goto bJ
C:if uint32(d-ch)<=uint32(Z){aa=Z
cl=bi
goto D
}
h3=int32(*_u16(a,uint32(bi)))
h4=int32(*_u16(a,uint32(Z)))
if h3!=h4{aa=Z
cl=bi
goto D
}
eo=2
aa=Z+eo
cl=bi+eo
D:if uint32(aa)<uint32(d){goto bP
}
ep=aa
bQ:ab=ep-c
goto A
bL:Z=c
bi=cj
goto C
bM:bL=0
bR:ek=bL+(X+(bJ+ee))
ck=c+ee+bL
if uint32(ef)<=uint32(ck){Z=ck
bi=ek
goto C
}
el=bL+4
em= *_i32(a,uint32(ek))
en= *_i32(a,uint32(ck))
if em==en{bL=el
goto bR
}
ab=int32(uint32(base.I32_ctz(en^em))>>3)+el
goto A
bP:h5=int32(*_u8(a,uint32(cl)))
h6=int32(*_u8(a,uint32(aa)))
ep=aa+base.B2i32(h5==h6)
goto bQ
bN:cn=ac
goto B
bO:cn=ac
goto B
bn:eu=r-et
goto bo
bp:cp=co
goto bq
br:ey=bN
goto bs
bu:eE=eD
goto bv
E:if uint32(d-cq)<=uint32(ag){ah=ag
cu=bj
goto F
}
ig=int32(*_u16(a,uint32(bj)))
ih=int32(*_u16(a,uint32(ag)))
if ig!=ih{ah=ag
cu=bj
goto F
}
eP=2
ah=ag+eP
cu=bj+eP
F:if uint32(ah)<uint32(d){goto bS
}
eQ=ah
bT:ai=eQ-c
goto v
bx:ag=c
bj=cs
goto E
by:bO=0
bU:eL=af+(bM+eF)+bO
ct=bO+(c+eF)
if uint32(eG)<=uint32(ct){ag=ct
bj=eL
goto E
}
eM=bO+4
eN= *_i32(a,uint32(eL))
eO= *_i32(a,uint32(ct))
if eN==eO{bO=eM
goto bU
}
ai=int32(uint32(base.I32_ctz(eO^eN))>>3)+eM
goto v
bS:ii=int32(*_u8(a,uint32(cu)))
ij=int32(*_u8(a,uint32(ah)))
eQ=ah+base.B2i32(ii==ij)
goto bT
bz:cw=aj
goto w
bA:cw=aj
goto w
aP:eV=s-eU
goto aQ
aR:cy=cx
goto aS
aT:eZ=bQ
goto aU
aW:e5=e4
goto aX
G:if uint32(d-cz)<=uint32(an){ao=an
cD=bk
goto H
}
is=int32(*_u16(a,uint32(bk)))
it=int32(*_u16(a,uint32(an)))
if is!=it{ao=an
cD=bk
goto H
}
fg=2
ao=an+fg
cD=bk+fg
H:if uint32(ao)<uint32(d){goto bV
}
fh=ao
bW:ap=fh-c
goto l
aZ:an=c
bk=cB
goto G
a0:bR=0
bX:fc=am+(bP+e6)+bR
cC=bR+(c+e6)
if uint32(e7)<=uint32(cC){an=cC
bk=fc
goto G
}
fd=bR+4
fe= *_i32(a,uint32(fc))
ff= *_i32(a,uint32(cC))
if fe==ff{bR=fd
goto bX
}
ap=int32(uint32(base.I32_ctz(ff^fe))>>3)+fd
goto l
bV:iu=int32(*_u8(a,uint32(cD)))
iv=int32(*_u8(a,uint32(ao)))
fh=ao+base.B2i32(iu==iv)
goto bW
a1:cF=aq
goto m
a2:cF=aq
goto m
a3:bS=D
goto a4
a5:if uint32(C)<uint32(D){goto bY
}
cG=dO
bZ:ix= *_i32(a,uint32(h)+12)
if uint32(C)<uint32(D){goto b0
}
cH=1
b1:if uint32(l)<=uint32(c){de=cH
df=bS
dg=cG
goto e
}
ar=c
E=cH
F=bS
cI=c+9
as=cG
b2:e=ar+1
if E==0{goto b3
}
if w==0{z=E
A=F
G=as
goto a
}
iy= *_i32(a,uint32(e))
iz= *_i32(a,uint32(e+T))
if iy!=iz{z=E
A=F
G=as
goto a
}
bl=ar+5
fk=bl+T
if uint32(i)<=uint32(bl){goto b4
}
fl= *_i32(a,uint32(fk))
fm= *_i32(a,uint32(bl))
if fl!=fm{goto b5
}
at=cI
b6:fn=at+T
if uint32(i)<=uint32(at){bm=fn
au=at
goto I
}
fo= *_i32(a,uint32(at))
fp=at+4
fq= *_i32(a,uint32(fn))
if fo==fq{at=fp
goto b6
}
cK=fp+int32(uint32(base.I32_ctz(fq^fo))>>3)-4
J:fs=cK-bl
if 4294967291<uint32(fs){z=E
A=F
G=as
goto a
}
cL=fs+4
b7:if cL*3<=base.I32_clz(E)+F*3-30{z=E
A=F
G=as
goto a
}
z=1
A=cL
G=e
a: *_i32(a,uint32(h)+8)=999999999
switch y{case 0:goto b8
case 1:goto b9
default:}
gk= *_i32(a,uint32(b)+188)
c4= *_i32(a,uint32(b)+16)
bZ= *_i32(a,uint32(b)+4)
v=e-bZ
i4= *_i32(a,uint32(b)+184)
gl=int32(1)<<(uint(i4)%32)
if uint32(gl)<uint32(v-c4){goto ca
}
gm=c4
cb:i5= *_i32(a,uint32(b)+24)
if i5!=0{goto cc
}
c5=gm
cd:i6= *_i32(a,uint32(b)+196)
i7= *_i32(a,uint32(b)+192)
hJ=base.I64_extend_i32_u(64-i7)
gn= *_i32(a,uint32(b)+92)
gp= *_i32(a,uint32(b)+100)
b0= *_i32(a,uint32(b)+28)
if uint32(v)<=uint32(b0){goto K
}
gq= -1
i8= *_i32(a,uint32(b)+220)
if uint32(v)<uint32(b0){goto ce
}
gr=v
cf:aK=b0
cg:gs=2
jM= *_i64(a,uint32(aK+bZ))
gt=gn+base.I32_wrap_i64(int64(uint64(jM*-3523014627193847808)>>(uint(hJ)%64)))<<(uint(gs)%32)
i9= *_i32(a,uint32(gt))
*_i32(a,uint32(gp+aK&int32(int64(gq<<(uint(gk)%32))^int64(gq))<<(uint(gs)%32)))=i9
*_i32(a,uint32(gt))=aK
if i8!=0{goto K
}
if aK!=gr-1{aK=aK+1
goto cg
}
K: *_i32(a,uint32(b)+28)=v
jN= *_i64(a,uint32(e))
gu= *_i32(a,uint32(gn+base.I32_wrap_i64(int64(uint64(jN*-3523014627193847808)>>(uint(hJ)%64)))<<2))
if uint32(gu)<uint32(c5){db=3
goto L
}
gv=int32(1)<<(uint(gk)%32)
gw=v-gv
if uint32(gw)<=uint32(v){goto ch
}
gx=0
ci:c6=1
c7=3
gy=d-c7
aL=c7
aM=gu
gz=c6<<(uint(i6)%32)
cj:c8=aM+bZ
gA=3
ja= *_i32(a,uint32(c8+aL-gA))
jb= *_i32(a,uint32(e+aL-gA))
if ja!=jb{aQ=aL
goto M
}
if uint32(gy)<=uint32(e){goto ck
}
gB= *_i32(a,uint32(c8))
gC= *_i32(a,uint32(e))
if gB==gC{goto cl
}
aP=int32(uint32(base.I32_ctz(gB^gC))>>3)
N:if uint32(aP)<=uint32(aL){aQ=aL
goto M
}
*_i32(a,uint32(h+8))=v+c7-aM
if e+aP==d{db=aP
goto L
}
aQ=aP
M:if uint32(aM)<=uint32(gx){goto cm
}
gJ=gz-1
if gJ==0{goto cn
}
gK= *_i32(a,uint32(gp+aM&(gv-c6)<<2))
if uint32(c5)<=uint32(gK){aL=aQ
aM=gK
gz=gJ
goto cj
}
db=aQ
L:dc=db
O:aR=dc
P:if uint32(aR)<4{de=z
df=A
dg=G
goto e
}
dd= *_i32(a,uint32(h)+8)
gL=2
if base.I32_clz(dd)+aR<<(uint(gL)%32)-31<=base.I32_clz(z)+A<<(uint(gL)%32)-27{de=z
df=A
dg=G
goto e
}
if uint32(e)<uint32(l){ar=e
E=dd
F=aR
cI=cI+1
as=e
goto b2
}
bq=aR
H=e
aS=dd
co:if uint32(aS)<4{goto cp
}
if uint32(H)<=uint32(g){goto cq
}
if uint32(H-aS+3)<=uint32(x){goto cr
}
dh=bq
b2=H
cs:br=b2-1
jg=int32(*_u8(a,uint32(br)))
gM=b2+(2-aS)
jh=int32(*_u8(a,uint32(gM)))
if jg!=jh{goto ct
}
di=dh+1
if uint32(br)<=uint32(g){bs=di
bt=br
goto c
}
if uint32(x)<uint32(gM){dh=di
b2=br
goto cs
}
bs=di
bt=br
c:dj=bs
B=bt
dk=aS-3
b3=w
cu:I=B-g
J= *_i32(a,uint32(f)+12)
if uint32(B)<=uint32(k){goto cv
}
if uint32(g)<=uint32(k){goto cw
}
aV=g
dl=J
cx:if uint32(B)<=uint32(aV){goto f
}
gX=(B-aV)&7
if gX==0{goto cy
}
dm=dl
dn=aV
gY=gX
cz:ji=int32(*_u8(a,uint32(dn)))
*_u8(a,uint32(dm))=uint8(ji)
do=1
gZ=dm+do
g0=dn+do
g1=gY-do
if g1!=0{dm=gZ
dn=g0
gY=g1
goto cz
}
g2=gZ
g3=g0
cA:if 4294967288<uint32(aV-B){goto f
}
n=g2
o=g3
cB:jj=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(n))=uint8(jj)
g4=1
jk=int32(*_u8(a,uint32(o+g4)))
*_u8(a,uint32(n+g4))=uint8(jk)
g5=2
jl=int32(*_u8(a,uint32(o+g5)))
*_u8(a,uint32(n+g5))=uint8(jl)
g6=3
jm=int32(*_u8(a,uint32(o+g6)))
*_u8(a,uint32(n+g6))=uint8(jm)
g7=4
jn=int32(*_u8(a,uint32(o+g7)))
*_u8(a,uint32(n+g7))=uint8(jn)
g8=5
jo=int32(*_u8(a,uint32(o+g8)))
*_u8(a,uint32(n+g8))=uint8(jo)
g9=6
jp=int32(*_u8(a,uint32(o+g9)))
*_u8(a,uint32(n+g9))=uint8(jp)
ha=7
jq=int32(*_u8(a,uint32(o+ha)))
*_u8(a,uint32(n+ha))=uint8(jq)
hb=8
hc=o+hb
if hc!=B{n=n+hb
o=hc
goto cB
}
f:jr= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=jr+I
dp= *_i32(a,uint32(f)+4)
if uint32(I)<65536{K=dp
goto d
}
*_i32(a,uint32(f)+36)=1
js= *_i32(a,uint32(f))
*_i32(a,uint32(f)+40)=(dp-js)>>3
K=dp
goto d
bY:cG=c
goto bZ
b0:cH=ix
goto b1
e:bq=df
H=dg
aS=de
goto co
b3:z=0
A=F
G=as
goto a
I:if uint32(p)<=uint32(au){cJ=bm
av=au
goto Q
}
iA=int32(*_u16(a,uint32(bm)))
iB=int32(*_u16(a,uint32(au)))
if iA!=iB{cJ=bm
av=au
goto Q
}
fr=2
cJ=bm+fr
av=au+fr
Q:if uint32(d)<=uint32(av){cK=av
goto J
}
iC=int32(*_u8(a,uint32(cJ)))
iD=int32(*_u8(a,uint32(av)))
cK=av+base.B2i32(iC==iD)
goto J
b4:bm=fk
au=bl
goto I
b5:cL=int32(uint32(base.I32_ctz(fl^fm))>>3)|4
goto b7
b9:fU= *_i32(a,uint32(b)+188)
cV= *_i32(a,uint32(b)+16)
bW= *_i32(a,uint32(b)+4)
u=e-bW
iS= *_i32(a,uint32(b)+184)
fV=int32(1)<<(uint(iS)%32)
if uint32(fV)<uint32(u-cV){goto cC
}
fW=cV
cD:iT= *_i32(a,uint32(b)+24)
if iT!=0{goto cE
}
cW=fW
cF:iU= *_i32(a,uint32(b)+196)
iV= *_i32(a,uint32(b)+192)
hI=base.I64_extend_i32_u(64-iV)
fX= *_i32(a,uint32(b)+92)
fY= *_i32(a,uint32(b)+100)
bX= *_i32(a,uint32(b)+28)
if uint32(u)<=uint32(bX){goto R
}
fZ= -1
iW= *_i32(a,uint32(b)+220)
if uint32(u)<uint32(bX){goto cG
}
f0=u
cH:aD=bX
cI:f1=2
jK= *_i64(a,uint32(aD+bW))
f2=fX+base.I32_wrap_i64(int64(uint64(jK*-3523014627271114752)>>(uint(hI)%64)))<<(uint(f1)%32)
iX= *_i32(a,uint32(f2))
*_i32(a,uint32(fY+aD&int32(int64(fZ<<(uint(fU)%32))^int64(fZ))<<(uint(f1)%32)))=iX
*_i32(a,uint32(f2))=aD
if iW!=0{goto R
}
if aD!=f0-1{aD=aD+1
goto cI
}
R: *_i32(a,uint32(b)+28)=u
jL= *_i64(a,uint32(e))
f3= *_i32(a,uint32(fX+base.I32_wrap_i64(int64(uint64(jL*-3523014627271114752)>>(uint(hI)%64)))<<2))
if uint32(f3)<uint32(cW){c2=3
goto S
}
f4=int32(1)<<(uint(fU)%32)
f5=u-f4
if uint32(f5)<=uint32(u){goto cJ
}
f6=0
cK:cX=1
cY=3
f7=d-cY
aE=cY
aF=f3
f8=cX<<(uint(iU)%32)
cL:cZ=aF+bW
f9=3
iY= *_i32(a,uint32(cZ+aE-f9))
iZ= *_i32(a,uint32(e+aE-f9))
if iY!=iZ{aJ=aE
goto T
}
if uint32(f7)<=uint32(e){goto cM
}
ga= *_i32(a,uint32(cZ))
gb= *_i32(a,uint32(e))
if ga==gb{goto cN
}
aI=int32(uint32(base.I32_ctz(ga^gb))>>3)
U:if uint32(aI)<=uint32(aE){aJ=aE
goto T
}
*_i32(a,uint32(h+8))=u+cY-aF
if e+aI==d{c2=aI
goto S
}
aJ=aI
T:if uint32(aF)<=uint32(f6){goto cO
}
gi=f8-1
if gi==0{goto cP
}
gj= *_i32(a,uint32(fY+aF&(f4-cX)<<2))
if uint32(cW)<=uint32(gj){aE=aJ
aF=gj
f8=gi
goto cL
}
c2=aJ
S:c3=c2
V:aR=c3
goto P
b8:ft= *_i32(a,uint32(b)+188)
cM= *_i32(a,uint32(b)+16)
bT= *_i32(a,uint32(b)+4)
t=e-bT
iE= *_i32(a,uint32(b)+184)
fu=int32(1)<<(uint(iE)%32)
if uint32(fu)<uint32(t-cM){goto cQ
}
fv=cM
cR:iF= *_i32(a,uint32(b)+24)
if iF!=0{goto cS
}
cN=fv
cT:iG= *_i32(a,uint32(b)+192)
fw=32-iG
iH= *_i32(a,uint32(b)+196)
fx= *_i32(a,uint32(b)+92)
fy= *_i32(a,uint32(b)+100)
bU= *_i32(a,uint32(b)+28)
if uint32(t)<=uint32(bU){goto W
}
fz= -1
iI= *_i32(a,uint32(b)+220)
if uint32(t)<uint32(bU){goto cU
}
fA=t
cV:aw=bU
cW:fB=2
iJ= *_i32(a,uint32(aw+bT))
fC=fx+int32(uint32(iJ*-1640531535)>>(uint(fw)%32))<<(uint(fB)%32)
iK= *_i32(a,uint32(fC))
*_i32(a,uint32(fy+aw&int32(int64(fz<<(uint(ft)%32))^int64(fz))<<(uint(fB)%32)))=iK
*_i32(a,uint32(fC))=aw
if iI!=0{goto W
}
if aw!=fA-1{aw=aw+1
goto cW
}
W: *_i32(a,uint32(b)+28)=t
iL= *_i32(a,uint32(e))
fD= *_i32(a,uint32(fx+int32(uint32(iL*-1640531535)>>(uint(fw)%32))<<2))
if uint32(fD)<uint32(cN){cT=3
goto X
}
fE=int32(1)<<(uint(ft)%32)
fF=t-fE
if uint32(fF)<=uint32(t){goto cX
}
fG=0
cY:cO=1
cP=3
fH=d-cP
ax=fD
ay=cP
fI=cO<<(uint(iH)%32)
cZ:cQ=ax+bT
fJ=3
iM= *_i32(a,uint32(cQ+ay-fJ))
iN= *_i32(a,uint32(e+ay-fJ))
if iM!=iN{aC=ay
goto Y
}
if uint32(fH)<=uint32(e){goto c0
}
fK= *_i32(a,uint32(cQ))
fL= *_i32(a,uint32(e))
if fK==fL{goto c1
}
aB=int32(uint32(base.I32_ctz(fK^fL))>>3)
Z:if uint32(aB)<=uint32(ay){aC=ay
goto Y
}
*_i32(a,uint32(h+8))=t+cP-ax
if e+aB==d{cT=aB
goto X
}
aC=aB
Y:if uint32(ax)<=uint32(fG){goto c2
}
fS=fI-1
if fS==0{goto c3
}
fT= *_i32(a,uint32(fy+ax&(fE-cO)<<2))
if uint32(cN)<=uint32(fT){ax=fT
ay=aC
fI=fS
goto cZ
}
cT=aC
X:cU=cT
aa:aR=cU
goto P
cQ:fv=t-fu
goto cR
cS:cN=cM
goto cT
cU:fA=bU
goto cV
cX:fG=fF
goto cY
ab:if uint32(d-cO)<=uint32(az){aA=az
cS=bn
goto ac
}
iO=int32(*_u16(a,uint32(bn)))
iP=int32(*_u16(a,uint32(az)))
if iO!=iP{aA=az
cS=bn
goto ac
}
fQ=2
aA=az+fQ
cS=bn+fQ
ac:if uint32(aA)<uint32(d){goto c4
}
fR=aA
c5:aB=fR-e
goto Z
c0:az=e
bn=cQ
goto ab
c1:bV=0
c6:fM=bV+(ax+(bT+4))
cR=ar+5+bV
if uint32(fH)<=uint32(cR){az=cR
bn=fM
goto ab
}
fN=bV+4
fO= *_i32(a,uint32(fM))
fP= *_i32(a,uint32(cR))
if fO==fP{bV=fN
goto c6
}
aB=int32(uint32(base.I32_ctz(fP^fO))>>3)+fN
goto Z
c4:iQ=int32(*_u8(a,uint32(cS)))
iR=int32(*_u8(a,uint32(aA)))
fR=aA+base.B2i32(iQ==iR)
goto c5
c2:cU=aC
goto aa
c3:cU=aC
goto aa
cC:fW=u-fV
goto cD
cE:cW=cV
goto cF
cG:f0=bX
goto cH
cJ:f6=f5
goto cK
ad:if uint32(d-cX)<=uint32(aG){aH=aG
c1=bo
goto ae
}
i0=int32(*_u16(a,uint32(bo)))
i1=int32(*_u16(a,uint32(aG)))
if i0!=i1{aH=aG
c1=bo
goto ae
}
gg=2
aH=aG+gg
c1=bo+gg
ae:if uint32(aH)<uint32(d){goto c7
}
gh=aH
c8:aI=gh-e
goto U
cM:aG=e
bo=cZ
goto ad
cN:bY=0
c9:gc=aF+(bW+4)+bY
c0=bY+(ar+5)
if uint32(f7)<=uint32(c0){aG=c0
bo=gc
goto ad
}
gd=bY+4
ge= *_i32(a,uint32(gc))
gf= *_i32(a,uint32(c0))
if ge==gf{bY=gd
goto c9
}
aI=int32(uint32(base.I32_ctz(gf^ge))>>3)+gd
goto U
c7:i2=int32(*_u8(a,uint32(c1)))
i3=int32(*_u8(a,uint32(aH)))
gh=aH+base.B2i32(i2==i3)
goto c8
cO:c3=aJ
goto V
cP:c3=aJ
goto V
ca:gm=v-gl
goto cb
cc:c5=c4
goto cd
ce:gr=b0
goto cf
ch:gx=gw
goto ci
af:if uint32(d-c6)<=uint32(aN){aO=aN
da=bp
goto ag
}
jc=int32(*_u16(a,uint32(bp)))
jd=int32(*_u16(a,uint32(aN)))
if jc!=jd{aO=aN
da=bp
goto ag
}
gH=2
aO=aN+gH
da=bp+gH
ag:if uint32(aO)<uint32(d){goto da
}
gI=aO
db:aP=gI-e
goto N
ck:aN=e
bp=c8
goto af
cl:b1=0
dc:gD=aM+(bZ+4)+b1
c9=b1+(ar+5)
if uint32(gy)<=uint32(c9){aN=c9
bp=gD
goto af
}
gE=b1+4
gF= *_i32(a,uint32(gD))
gG= *_i32(a,uint32(c9))
if gF==gG{b1=gE
goto dc
}
aP=int32(uint32(base.I32_ctz(gG^gF))>>3)+gE
goto N
da:je=int32(*_u8(a,uint32(da)))
jf=int32(*_u8(a,uint32(aO)))
gI=aO+base.B2i32(je==jf)
goto db
cm:dc=aQ
goto O
cn:dc=aQ
goto O
cp:dj=bq
B=H
dk=w
b3=cc
goto cu
cq:bs=bq
bt=H
goto c
cr:bs=bq
bt=H
goto c
ct:bs=dh
bt=b2
goto c
ah:jt= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=jt+I
ju= *_i32(a,uint32(f)+4)
K=ju
goto d
cv:jO= *_i64(a,uint32(g))
jP= *_i64(a,uint32(g)+8)
*_i64(a,uint32(J)+8)=jP
*_i64(a,uint32(J))=jO
if uint32(I)<17{goto ah
}
jQ= *_i64(a,uint32(g)+16)
b4= *_i32(a,uint32(f)+12)
jR= *_i64(a,uint32(g)+24)
*_i64(a,uint32(b4)+24)=jR
*_i64(a,uint32(b4)+16)=jQ
if uint32(I)<33{goto ah
}
bu=g+48
aT=b4+32
dd:gN=16
gO=bu-gN
jS= *_i64(a,uint32(gO))
jT= *_i64(a,uint32(gO)+8)
*_i64(a,uint32(aT)+8)=jT
*_i64(a,uint32(aT))=jS
jU= *_i64(a,uint32(bu))
jV= *_i64(a,uint32(bu)+8)
*_i64(a,uint32(aT+24))=jV
*_i64(a,uint32(aT+gN))=jU
gP=32
gQ=aT+gP
if uint32(gQ)<uint32(b4+I){bu=bu+gP
aT=gQ
goto dd
}
goto f
cw:jW= *_i64(a,uint32(g))
jX= *_i64(a,uint32(g)+8)
*_i64(a,uint32(J)+8)=jX
*_i64(a,uint32(J))=jW
gR=k-g
gS=J+gR
if 17<=uint32(gR){goto de
}
df:aV=k
dl=gS
goto cx
de:bv=g+32
aU=J+16
dg:gT=16
gU=bv-gT
jY= *_i64(a,uint32(gU))
jZ= *_i64(a,uint32(gU)+8)
*_i64(a,uint32(aU)+8)=jZ
*_i64(a,uint32(aU))=jY
j0= *_i64(a,uint32(bv))
j1= *_i64(a,uint32(bv)+8)
*_i64(a,uint32(aU+24))=j1
*_i64(a,uint32(aU+gT))=j0
gV=32
gW=aU+gV
if uint32(gW)<uint32(gS){bv=bv+gV
aU=gW
goto dg
}
goto df
cy:g2=dl
g3=aV
goto cA
a8: *_i32(a,uint32(f)+36)=2
jv= *_i32(a,uint32(f))
*_i32(a,uint32(f)+40)=(K-jv)>>3
goto a9
ba: *_i32(a,uint32(b)+220)=0
goto bb
q:bz=b
bA=f
a1=O
a2=b5
a3=b5
a4=dk
a5=d
a6=h
bB=i
a7=b3
a8=l
bC=k
a9=P
ba=Q
bD=p
bE=x
bb=R
bF=y
bc=S
goto b
bd:bz=b
bA=f
a1=O
a2=j
a3=j
a4=aW
a5=d
a6=h
bB=i
a7=L
a8=l
bC=k
a9=P
ba=Q
bD=p
bE=x
bb=R
bF=y
bc=S
goto b
bf:b6=int32(uint32(base.I32_ctz(hi^hj))>>3)
goto r
ai:if uint32(p)<=uint32(aX){aY=aX
dv=by
goto aj
}
jz=int32(*_u16(a,uint32(by)))
jA=int32(*_u16(a,uint32(aX)))
if jz!=jA{aY=aX
dv=by
goto aj
}
hq=2
aY=aX+hq
dv=by+hq
aj:if uint32(aY)<uint32(d){goto dh
}
hr=aY
di:b6=hr-bw
goto r
be:aX=bw
by=hh
goto ai
bh:hp=j+bx+8
aX=hp
by=hp+du
goto ai
dh:jB=int32(*_u8(a,uint32(dv)))
jC=int32(*_u8(a,uint32(aY)))
hr=aY+base.B2i32(jB==jC)
goto di
bi:j2= *_i64(a,uint32(j))
hs= *_i32(a,uint32(f)+12)
j3= *_i64(a,uint32(j)+8)
*_i64(a,uint32(hs)+8)=j3
*_i64(a,uint32(hs))=j2
jD= *_i32(a,uint32(f)+4)
aZ=jD
goto bj
bk: *_i32(a,uint32(f)+36)=2
jF= *_i32(a,uint32(f))
*_i32(a,uint32(f)+40)=(aZ-jF)>>3
goto bl
bm:bz=b
bA=f
a1=O
a2=a0
a3=a0
a4=L
a5=d
a6=h
bB=i
a7=aW
a8=l
bC=k
a9=P
ba=Q
bD=p
bE=x
bb=R
bF=y
bc=S
goto b
au:hB=dy
goto av
aw:hC=b7
goto ax
ay:dA=hz
goto az
aA:hD=dy
goto aB
aC:hE=hD
goto aD
aE:hF=dx
goto aF
}
func Fn15220(m*base.Module,l0 int32){a:=m.M
var aO,bR,q,F,R,bS,bT,bU,aP,aQ,bV,aR,bW,bX,aS,aT int32
var bY,G,S,aU,bZ,aV,b0,b1,b2,b3,b4,x,b5,b6,b7,b8 int32
var b9,ca,T,aW,aX,cb,y,U,af,ag,ah,ai,cc,aj,aY,ak int32
var al,cd,aZ,n,am,r,t,z,ce,d,V,an,a0,a1,cf,ao int32
var a2,W,ap,cg,a3,A,H,ch,ci,cj,ck,a4,a5,cl,a6,cm int32
var cn,a7,a8,co,a9,cp,cq,cr,cs,I,X,aq,ct,cu,ba,cv int32
var cw,g,e,B,C,bb,ar,cx,cy,bc,Y,cz,as,cA,bd,D int32
var at,cB,cC,Z,cD,au,be,bf,bg,bh,cE,bi,cF,J,bj,cG int32
var cH,cI,cJ,cK,l,o,K,cL,cM,cN,bk,cO,cP,cQ,cR,bl int32
var av,cS,bm,cT,cU,cV,cW,aw,cX,L,cY,bn,ax,cZ,bo,ay int32
var bp,bq,br,c0,b,c1,bs,c2,bt,c3,c4,N,bu,bv,bw,c5 int32
var h,az,c6,c7,c8,u,bx,c9,by,da,db,dc,bz,dd,i,aA int32
var de,df,dg,v,bA,dh,bB,di,dj,dk,bC,dl,aB,aa,ab,aC int32
var c,aD,j,aE,f,aF,s,aG,p,aH,bD,dm,aI,dn,do,aJ int32
var dp,dq,bE,bF,bG,aK,dr,bH,ds,dt,du,dv,dw,dx,bI,bJ int32
var dy,dz,dA,dB,dC,O,dD,dE,dF,ac,bK,k,E,dG,aL,aM int32
var aN,P,dH,dI,dJ,dK,ad,ae,bL,dL,bM,w,bN,dM,bO,dN int32
var dO,bP,dP,bQ,Q,dQ,dR,dS int32
_,_,_,_,_,_=bW,b2,b8,cI,cQ,dG
aO=0
bR=m.G0
q=bR-48
m.G0=q
F= *_i32(a,uint32(l0)+36)
R= *_i32(a,uint32(F)+16)
bS=int32(*_u8(a,uint32(R)))
if bS!=60{goto b
}
bT=int32(*_u8(a,uint32(R)+1))
if bT!=33{goto b
}
bU=int32(*_u8(a,uint32(l0)+362))
aP=2
aQ=R+aP
*_i32(a,uint32(F)+16)=aQ
bV= *_i32(a,uint32(F)+32)
*_i32(a,uint32(F)+32)=bV+aP
aR=int32(*_u8(a,uint32(R)+2))
if aR!=0{goto C
}
bW=Fn15280(m,l0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aS= *_i32(a,uint32(l0)+36)
aT= *_i32(a,uint32(aS)+16)
bY=int32(*_u8(a,uint32(aT)))
G=aS
S=aT
aU=bY
D:if aU&255!=45{goto b
}
bZ=int32(*_u8(a,uint32(S)+1))
if bZ!=45{goto b
}
aV=2
*_i32(a,uint32(G)+16)=S+aV
b0= *_i32(a,uint32(G)+32)
*_i32(a,uint32(G)+32)=b0+aV
b1=int32(*_u8(a,uint32(S)+2))
if b1==0{goto E
}
x=G
F:b5=int32(*_u8(a,uint32(x)+52))
if b5&64!=0{T=x
goto m
}
b6= *_i32(a,uint32(x)+20)
b7= *_i32(a,uint32(x)+16)
if 249<b6-b7{T=x
goto m
}
b8=Fn15280(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(l0)+36)
T=ca
m:if bU&8!=0{goto G
}
aW=10000000
H:aX= *_i32(a,uint32(T)+16)
cb=int32(*_u8(a,uint32(aX)))
y=T
U=aX
af=cb
ag=aO
ah=aO
ai=100
n:if af&255==10{goto I
}
aZ=U
J:n=y
am=aZ
r=ag
t=ah
z=ai
o:ce= *_i32(a,uint32(n)+32)
d=am
V=ce
p:an=int32(*_i8(a,uint32(d)))
if 45<an{goto q
}
if an==9{goto q
}
if 12<uint32((an-32)&255){goto K
}
q:a0=1
d=d+a0
V=V+a0
goto p
b:m.G0=q+48
return
C:G=F
S=aQ
aU=aR
goto D
a:return
E:b2=Fn15280(m,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(l0)+36)
x=b4
goto F
G:aW=1000000000
goto H
L:c0=m.G0
b=c0-96
m.G0=b
c1=int32(*_u8(a,uint32(l0)+362))
if e!=0{N=e
bu=C
bv=B
goto r
}
bs=100
c2= *(*int32)(unsafe.Add(a,_consts[105]))
bt=m.T0[c2].(func(*base.Module,int32)int32)(m,bs)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if bt!=0{N=bt
bu=bs
bv=0
goto r
}
Fn15273(m,l0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
d:m.G0=b+96
goto b
I:cc= *_i32(a,uint32(y)+28)
aj=cc+1
aY=U
M:ak=1
*_i32(a,uint32(y)+32)=ak
*_i32(a,uint32(y)+28)=aj
al=aY+ak
cd=int32(*_u8(a,uint32(al)))
if cd==10{aj=aj+ak
aY=al
goto M
}
aZ=al
goto J
N:if 31<K{y=l
U=o
af=K
ag=e
ah=B
ai=C
goto n
}
if uint32((K-9)&255)<2{y=l
U=o
af=K
ag=e
ah=B
ai=C
goto n
}
goto L
O:a3= *_i32(a,uint32(n)+16)
if a3==d{goto P
}
A=d-a3
if uint32(aW-t)<uint32(A){goto Q
}
if r==0{goto R
}
a7=A+t
if uint32(a7+1)<uint32(z){goto S
}
a8=a7+z+100
co= *(*int32)(unsafe.Add(a,_consts[106]))
a9=m.T0[co].(func(*base.Module,int32,int32)int32)(m,r,a8)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if a9!=0{I=a9
X=t
aq=a8
goto h
}
Fn15273(m,l0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[cr].(func(*base.Module,int32))(m,r)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
K: *_i32(a,uint32(n)+32)=V
a1=int32(*_u8(a,uint32(d)))
if a1!=10{goto O
}
cf= *_i32(a,uint32(n)+28)
ao=cf+1
a2=d
T:W=1
*_i32(a,uint32(n)+32)=W
*_i32(a,uint32(n)+28)=ao
ap=a2+W
cg=int32(*_u8(a,uint32(ap)))
if cg==10{ao=ao+W
a2=ap
goto T
}
d=ap
V=W
goto p
s: *_i32(a,uint32(g)+16)=d
bb=int32(*_u8(a,uint32(d)))
if bb!=10{goto U
}
ar=1
*_i32(a,uint32(g)+32)=ar
cx= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+28)=cx+ar
cy=int32(*_u8(a,uint32(d)+1))
bc=cy
Y=d+ar
V:if bc&255!=13{goto t
}
cz=int32(*_u8(a,uint32(Y)+1))
if cz!=10{goto t
}
as=1
*_i32(a,uint32(g)+16)=Y+as
*_i32(a,uint32(g)+32)=as
cA= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+28)=cA+as
n=g
am=Y+2
r=e
t=B
z=C
goto o
P:g=n
e=r
B=t
C=z
goto s
Q:H=0
*_i32(a,uint32(q)+32)=H
Fn15275(m,l0,1,45,3,H,H,H,H,9003879,q+32)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[ci].(func(*base.Module,int32))(m,r)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto b
h:if A!=0{goto W
}
X:ba=A+X
cv=0
*_u8(a,uint32(I+ba))=uint8(cv)
cw= *_i32(a,uint32(l0)+36)
g=cw
e=I
B=ba
C=aq
goto s
R:if a1==45{goto Y
}
Z:a4=100
aa:a5=a4+A
cl= *(*int32)(unsafe.Add(a,_consts[105]))
a6=m.T0[cl].(func(*base.Module,int32)int32)(m,a5)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if a6!=0{I=a6
X=0
aq=a5
goto h
}
Fn15273(m,l0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto b
Y:ck=int32(*_u8(a,uint32(d)+1))
if ck==45{a4=1
goto aa
}
goto Z
S:I=r
X=t
aq=z
goto h
W:ct= *_i32(a,uint32(l0)+36)
cu= *_i32(a,uint32(ct)+16)
base.MemoryCopy(m,I+X,cu,A)
goto X
U:bc=bb
Y=d
goto V
t:bd= *_i32(a,uint32(g)+52)
if bd&64!=0{goto ab
}
D= *_i32(a,uint32(l0)+36)
at= *_i32(a,uint32(D))
if at==0{goto u
}
cB= *_i32(a,uint32(D)+16)
cC= *_i32(a,uint32(D)+12)
Z=cB-cC
if uint32(Z)<81{goto u
}
cD= *_i32(a,uint32(at)+16)
au=Fn15074(m,cD,Z-80)
a=m.M
if au!=0{goto ac
}
bh=Z
ad:cE= *_i32(a,uint32(at)+16)
Fn15086(m,cE,D,bh)
a=m.M
u:bi= *_i32(a,uint32(l0)+36)
cF= *_i32(a,uint32(bi)+52)
J=bi
bj=cF
ae:if bj&64!=0{l=J
goto v
}
cG= *_i32(a,uint32(J)+20)
cH= *_i32(a,uint32(J)+16)
if 249<cG-cH{l=J
goto v
}
cI=Fn15280(m,l0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(l0)+36)
l=cK
v:o= *_i32(a,uint32(l)+16)
K=int32(*_i8(a,uint32(o)))
if K==45{goto af
}
goto N
ab:J=g
bj=bd
goto ae
ac:be= *_i32(a,uint32(D)+36)
bf=be+au
if uint32(bf)<uint32(be){goto ag
}
bg=bf
ah: *_i32(a,uint32(D)+36)=bg
bh=Z-au
goto ad
ag:bg= -1
goto ah
af:cL=int32(*_u8(a,uint32(o)+1))
if cL!=45{goto ai
}
cN=int32(*_u8(a,uint32(o)+2))
if cN==62{goto aj
}
if e!=0{goto ak
}
L=0
*_i32(a,uint32(q))=L
Fn15275(m,l0,1,80,3,L,L,L,L,9726444,q)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
al:bn=1
ax= *_i32(a,uint32(l0)+36)
cZ= *_i32(a,uint32(ax)+32)
bo=cZ+bn
*_i32(a,uint32(ax)+32)=bo
ay=ax
bp=o+bn
bq=bo
am:br=1
*_i32(a,uint32(ay)+32)=bq+br
n=ay
am=bp+br
r=e
t=B
z=C
goto o
ai:cM= *_i32(a,uint32(l)+32)
ay=l
bp=o
bq=cM
goto am
aj:bk=3
*_i32(a,uint32(l)+16)=o+bk
cO= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l)+32)=cO+bk
cP=int32(*_u8(a,uint32(o)+3))
if cP==0{goto an
}
ao:bl= *_i32(a,uint32(l0))
if bl==0{goto i
}
av= *_i32(a,uint32(bl)+80)
if av==0{goto i
}
cS= *_i32(a,uint32(l0)+212)
if cS!=0{goto i
}
bm= *_i32(a,uint32(l0)+4)
if e!=0{goto ap
}
m.T0[av].(func(*base.Module,int32,int32))(m,bm,9844351)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto b
an:cQ=Fn15280(m,l0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto ao
w:cV= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[cV].(func(*base.Module,int32))(m,e)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto b
i:if e==0{goto b
}
goto w
ap:m.T0[av].(func(*base.Module,int32,int32))(m,bm,e)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto w
ak: *_i32(a,uint32(q)+16)=e
aw=0
Fn15275(m,l0,1,80,3,e,aw,aw,aw,9732231,q+16)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto al
r:bw=Fn15284(m,l0,b+92)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if bw==2097152{goto aq
}
h=bw
ar:if h==0{goto j
}
if h<=255{goto as
}
if uint32(h)<55296{goto e
}
if uint32(h-57344)<8190{goto e
}
if uint32(h-65536)<1048576{goto e
}
x: *_i32(a,uint32(b)+80)=h
az=0
Fn15275(m,l0,1,9,3,az,az,az,h,9771419,b+80)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[c7].(func(*base.Module,int32))(m,N)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto d
j:Q=0
*_i32(a,uint32(b))=Q
Fn15275(m,l0,1,45,3,Q,Q,Q,Q,9765852,b)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
dR= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[dR].(func(*base.Module,int32))(m,N)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto d
aq:h=65533
goto ar
e:u= *_i32(a,uint32(l0)+36)
bx= *_i32(a,uint32(u)+16)
c9=int32(*_u8(a,uint32(bx)))
if c9==10{goto at
}
db= *_i32(a,uint32(u)+32)
*_i32(a,uint32(u)+32)=db+1
au:dc= *_i32(a,uint32(b)+92)
*_i32(a,uint32(u)+16)=bx+dc
bz=Fn15284(m,l0,b+88)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if bz==2097152{goto av
}
i=bz
aw:if i==0{goto j
}
if i<=255{goto ax
}
if uint32(i)<55296{goto f
}
if uint32(i-57344)<8190{goto f
}
if uint32(i-65536)<1048576{goto f
}
y: *_i32(a,uint32(b)+64)=i
aA=0
Fn15275(m,l0,1,9,3,aA,aA,aA,i,9771419,b- -64)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[df].(func(*base.Module,int32))(m,N)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto d
as:if 31<h{goto e
}
if 13<uint32(h){goto x
}
if int32(1)<<(uint(h)%32)&9728==0{goto x
}
goto e
at:by=1
*_i32(a,uint32(u)+32)=by
da= *_i32(a,uint32(u)+28)
*_i32(a,uint32(u)+28)=da+by
goto au
av:i=65533
goto aw
f:v= *_i32(a,uint32(l0)+36)
bA= *_i32(a,uint32(v)+16)
dh=int32(*_u8(a,uint32(bA)))
if dh==10{goto ay
}
dj= *_i32(a,uint32(v)+32)
*_i32(a,uint32(v)+32)=dj+1
az:dk= *_i32(a,uint32(b)+88)
*_i32(a,uint32(v)+16)=bA+dk
bC=Fn15284(m,l0,b+84)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if bC==2097152{goto aA
}
aB=bC
aB:if aB==0{goto j
}
if c1&8!=0{goto aC
}
aa=10000000
aD:aC=i
aD=h
aE=N
aF=aB
aG=bu
aH=bv
ab=aC
c=aD
j=aE
f=aF
s=aG
p=aH
aE:if f<=255{goto aF
}
if uint32(f)<55296{goto c
}
if uint32(f-57344)<8190{goto c
}
if uint32(f-65536)<1048576{goto c
}
do=0
*_u8(a,uint32(j+p))=uint8(do)
aG: *_i32(a,uint32(b)+48)=f
aJ=0
Fn15275(m,l0,1,9,3,aJ,aJ,aJ,f,9771419,b+48)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
g:dB= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[dB].(func(*base.Module,int32))(m,j)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto d
ax:if 31<i{goto f
}
if 13<uint32(i){goto y
}
if int32(1)<<(uint(i)%32)&9728==0{goto y
}
goto f
ay:bB=1
*_i32(a,uint32(v)+32)=bB
di= *_i32(a,uint32(v)+28)
*_i32(a,uint32(v)+28)=di+bB
goto az
aA:aB=65533
goto aB
aC:aa=1000000000
goto aD
z:if uint32(c)<=127{goto aH
}
k=ac+p
E=0
if k==E{ad=E
goto k
}
if c<0{ad=E
goto k
}
if 128<=uint32(c){goto aI
}
*_u8(a,uint32(k))=uint8(c)
ad=1
k:ae=ad
l:bL=ae+p
aJ:dL= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+92)=dL
bM= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+88)=bM
w= *_i32(a,uint32(l0)+36)
bN= *_i32(a,uint32(w)+16)
dM=int32(*_u8(a,uint32(bN)))
if dM==10{goto aK
}
dO= *_i32(a,uint32(w)+32)
*_i32(a,uint32(w)+32)=dO+1
aL: *_i32(a,uint32(w)+16)=bN+bM
bP=Fn15284(m,l0,b+84)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if bP==2097152{goto aM
}
bQ=bP
aN:aC=f
aD=ab
aE=ac
aF=bQ
aG=bK
aH=bL
ab=aC
c=aD
j=aE
f=aF
s=aG
p=aH
goto aE
aO:O=0
*_i32(a,uint32(b)+16)=O
Fn15275(m,l0,1,45,3,O,O,O,O,9003879,b+16)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[dE].(func(*base.Module,int32))(m,j)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto d
aP:dw=0
*_u8(a,uint32(j+p))=uint8(dw)
Fn15283(m,l0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bI= *_i32(a,uint32(l0))
if bI==0{goto g
}
bJ= *_i32(a,uint32(bI)+80)
if bJ==0{goto g
}
dy= *_i32(a,uint32(l0)+212)
if dy!=0{goto g
}
dz= *_i32(a,uint32(l0)+4)
m.T0[bJ].(func(*base.Module,int32,int32))(m,dz,j)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto g
c:if c!=45{goto A
}
if ab!=45{goto A
}
Fn15278(m,l0,80,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
A:if uint32(p+5)<uint32(s){goto aQ
}
if 0<s{goto aR
}
aK=1
aS:dr= *(*int32)(unsafe.Add(a,_consts[106]))
bH=m.T0[dr].(func(*base.Module,int32,int32)int32)(m,j,aK)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if bH!=0{ac=bH
bK=aK
goto z
}
Fn15273(m,l0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[du].(func(*base.Module,int32))(m,j)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto d
aT:if c!=45{goto c
}
if ab!=45{goto c
}
if f==62{goto aP
}
goto c
aF:if 31<f{goto aT
}
if int32(1)<<(uint(f)%32)&9728!=0{goto aU
}
bD=0
aV:if bD!=0{goto c
}
dm=0
*_u8(a,uint32(j+p))=uint8(dm)
if f!=0{goto aG
}
*_i32(a,uint32(b)+32)=j
aI=0
Fn15275(m,l0,1,45,3,j,aI,aI,aI,9732272,b+32)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto g
aU:bD=base.B2i32(uint32(f)<=13)
goto aV
aQ:ac=j
bK=s
goto z
aR:if uint32(aa)<=uint32(s){goto aO
}
bE=1
bF=int32(uint32(s+bE)>>(uint(bE)%32))
if aa-bF<s{goto aW
}
bG=bF+s
aX:aK=bG
goto aS
aW:bG=aa
goto aX
aH: *_u8(a,uint32(ac+p))=uint8(c)
bL=p+1
goto aJ
aI:dG=base.B2i32(uint32(c)<2048)
if uint32(c)<2048{goto aY
}
if uint32(c)<65536{goto aZ
}
if 1114111<uint32(c){ad=E
goto k
}
aL=1
aM=240
aN=18
P=12
B:dH=aM|int32(uint32(c)>>(uint(aN)%32))
*_u8(a,uint32(k))=uint8(dH)
dI=int32(uint32(c)>>(uint(P)%32))&63|128
*_u8(a,uint32(k)+1)=uint8(dI)
if uint32(c)<2048{goto a0
}
dJ=int32(uint32(c)>>(uint(P-6)%32))&63|128
*_u8(a,uint32(k)+2)=uint8(dJ)
if aL==0{goto a1
}
dK=int32(uint32(c)>>(uint(P-12)%32))&63|128
*_u8(a,uint32(k)+3)=uint8(dK)
ae=k+4-k
goto l
aY:aL=E
aM=192
aN=6
P=0
goto B
aZ:aL=E
aM=224
aN=12
P=6
goto B
a0:ae=k+2-k
goto l
a1:ae=k+3-k
goto l
aK:bO=1
*_i32(a,uint32(w)+32)=bO
dN= *_i32(a,uint32(w)+28)
*_i32(a,uint32(w)+28)=dN+bO
goto aL
aM:bQ=65533
goto aN
}
func Fn16036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var O,aM,e,aN,u,c,aO,k,v,aP,aQ,i,P,Q,w,aR int32
var R,x,aS,S,d,l,aT,b,h,aU,T,aV,aW,U,aX,aY int32
var V,aZ,a0,a1,a2,W,X,a3,a4,a5,a6,a7,a8,a9,ba,Y int32
var bb,bc,Z,bd,aa,be,bf,bg,bh,ab,bi,bj,bk,bl,ac,ad int32
var bm,ae,af,bn,y,bo,bp,bq,br,bs,bt,bu,bv,z,ag,ah int32
var ai,aj,A,ak,B,C,al,am,an,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,D,bG,bH,bI,bJ,bK,E,bL,bM,bN,bO,bP,F int32
var bQ,ao,bR,bS,G,bT,bU,bV,bW,bX,bY,bZ,b0,b1,n,b2 int32
var ap,b3,b4,b5,aq,b6,b7,b8,b9,ca,o,cb,ar,cc,cd,ce int32
var cf,as,cg,ch,ci,cj,ck,cl,j,cm,cn,p,at,co,cp,cq int32
var cr,q,au,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,av,f,aw,cP,cQ,ax int32
var cR,cS,ay,az,cT,cU,r,aA,aB,aC,H,s,aD,cV,aE,cW int32
var cX,cY,g,aF,cZ,c0,aG,c1,c2,c3,c4,c5,c6,I,aH,c7 int32
var c8,c9,J,t int32
var aI,aJ,aK,K,aL,L,N,da,db,dc,dd,de float64
var df float32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bp,bw,bB,bI,bN,bR,bU,bX,b3,b6,cd,ch,co,cs,cC,cG
O=0
aM=m.G0
e=aM-16
m.G0=e
*_i32(a,uint32(e)+12)=O
if l0==O{goto k
}
if l0==0{goto l
}
aN= *_i32(a,uint32(l0)+4)
u=aN
m: *_i32(a,uint32(l2))=0
c=l0
n:if c==0{goto o
}
aO= *_i32(a,uint32(c))
k=aO
p:if base.B2i32(2<=uint32(k-1))&base.B2i32(k!=46)==0{goto q
}
d=e+12
l=0
aT=m.G0
b=aT-416
m.G0=b
h= -1
if c==l{f=h
goto c
}
if d==0{f=h
goto c
}
*_i32(a,uint32(d))=0
aU= *_i32(a,uint32(c))
switch aU-1{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8:goto z
case 9:goto A
case 10:goto B
case 11:goto C
case 12:goto D
case 13:goto E
case 14:goto F
case 15,16,17,19,21,22,23,25,27,28:goto G
default:case 20:goto H
case 29,30,31,32,33,34,35,36,37,38,39,40,41:goto I
case 42:goto J
case 43:goto K
}
cK=Fn15578(m,9335120)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(d))=cK
f=1
c:m.G0=b+416
if f== -1{goto L
}
r= *_i32(a,uint32(e)+12)
if l3==0{g=r
goto d
}
if k!=3{g=r
goto d
}
if r==0{goto M
}
aA=Fn37997(m,r)
a=m.M
aB=0
if aB<aA{goto N
}
aC=aB
O:H=aC
P:s= *_i32(a,uint32(e)+12)
if H<3{g=s
goto d
}
aD=s+H
cV=int32(*_u8(a,uint32(aD-1)))
if cV!=48{g=s
goto d
}
aE=aD-2
cW=int32(*_u8(a,uint32(aE)))
if cW!=46{g=s
goto d
}
cX=0
*_u8(a,uint32(aE))=uint8(cX)
cY= *_i32(a,uint32(e)+12)
g=cY
d:aF= *_i32(a,uint32(l2))
if aF==0{goto Q
}
if g==0{goto e
}
aG=Fn15592(m,aF,9718121)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(l2))=aG
c2=Fn15592(m,aG,g)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
I=c2
g: *_i32(a,uint32(l2))=I
e:aH= *_i32(a,uint32(e)+12)
if aH!=0{goto R
}
S:if c==0{goto T
}
c9= *_i32(a,uint32(c)+4)
J=c9
U:if J!=0{c=J
goto n
}
t=0
f:m.G0=e+16
return t
k:t= -1
goto f
l:u=0
goto m
h:c5=Fn15578(m,9844351)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
I=c5
goto g
V:c4= *_i32(a,uint32(l2))
if c4|u!=0{goto e
}
goto h
o:k=0
goto p
q:v=0
if c==v{i=v
goto i
}
aP= *_i32(a,uint32(c))
switch aP-1{case 0,1,15,16,17,19,21,22,23,25,28,45:goto W
default:i=v
}
i:if i==0{goto V
}
switch l1-2{case 0:goto X
case 1:goto Y
default:}
P= *_i32(a,uint32(e)+12)
if P!=0{goto Z
}
Q=i
aa:g=Q
goto d
W:aQ= *_i32(a,uint32(c)+8)
i=aQ
goto i
X:x=Fn16060(m,i)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(e)+12)=x
if x!=0{goto ab
}
S=i
ac:g=S
goto d
Y:w=Fn16061(m,i)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(e)+12)=w
if w!=0{goto ad
}
R=i
ae:g=R
goto d
Z:Q=P
goto aa
a:return 0
ad:R=w
goto ae
ab:S=x
goto ac
b:cO= *_i32(a,uint32(d))
if cO!=0{goto af
}
av= -1
ag:f=av
goto c
ah:cM=Fn15578(m,T)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(d))=cM
goto b
E:de= *_f64(a,uint32(c)+8)
*_f64(a,uint32(b)+288)=de
cG=Fn37958(m,b+304,40,8996412,b+288)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=Fn15578(m,b+304)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(d))=cI
goto b
D:df= *_f32(a,uint32(c)+8)
*_f64(a,uint32(b)+272)=base.F64_promote_f32(df)
cC=Fn37958(m,b+304,30,8996412,b+272)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=Fn15578(m,b+304)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(d))=cE
goto b
K:cz= *_i32(a,uint32(c)+8)
cA=Fn15578(m,cz)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(d))=cA
goto b
J:cw= *_i32(a,uint32(c)+8)
cx=Fn15578(m,cw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(d))=cx
goto b
B:cl=int32(*_u8(a,uint32(c)+24))
if cl&1!=0{goto ai
}
cr= *_i32(a,uint32(c)+8)
q= *_i32(a,uint32(c)+12)
dd= *_f64(a,uint32(c)+16)
*_f64(a,uint32(b+232))=dd
*_i32(a,uint32(b+224))=int32(uint32(q)>>14)&63
*_i32(a,uint32(b)+208)=cr
*_i32(a,uint32(b)+212)=q&15
au=31
*_i32(a,uint32(b)+220)=int32(uint32(q)>>9)&au
*_i32(a,uint32(b)+216)=int32(uint32(q)>>4)&au
cs=Fn37958(m,b+304,50,8863032,b+208)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
aj:cu=Fn15578(m,b+304)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(d))=cu
goto b
A:ca=int32(*_u8(a,uint32(c)+24))
if ca&1!=0{goto ak
}
as= *_i32(a,uint32(c)+12)
cg= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+176)=cg
*_i32(a,uint32(b)+180)=as&15
*_i32(a,uint32(b)+184)=int32(uint32(as)>>4)&31
ch=Fn37958(m,b+304,30,8443305,b+176)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
al:cj=Fn15578(m,b+304)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(d))=cj
goto b
u:b1=int32(*_u8(a,uint32(c)+24))
if b1&1!=0{goto am
}
aq= *_i32(a,uint32(c)+12)
db= *_f64(a,uint32(c)+16)
*_f64(a,uint32(b)+152)=db
*_i32(a,uint32(b)+148)=int32(uint32(aq)>>14)&63
*_i32(a,uint32(b)+144)=int32(uint32(aq)>>9)&31
b6=Fn37958(m,b+304,30,8863048,b+144)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
an:b8=Fn15578(m,b+304)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(d))=b8
goto b
z:G= *_i32(a,uint32(c)+8)
if G<0{goto ao
}
bW= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+128)=G
*_i32(a,uint32(b)+132)=bW&15
bX=Fn37958(m,b+304,35,8443334,b+128)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ap:bZ=Fn15578(m,b+304)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(d))=bZ
goto b
x:bP= *(*int32)(unsafe.Add(a,_consts[105]))
F=m.T0[bP].(func(*base.Module,int32)int32)(m,8)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(d))=F
if F==0{f=h
goto c
}
ao= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+96)=ao&15
*_i32(a,uint32(b)+100)=int32(uint32(ao)>>4)&31
bR=Fn37958(m,F,8,8443321,b+96)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
v:bK= *(*int32)(unsafe.Add(a,_consts[105]))
E=m.T0[bK].(func(*base.Module,int32)int32)(m,6)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(d))=E
if E==0{f=h
goto c
}
bM= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+80)=int32(uint32(bM)>>4)&31
bN=Fn37958(m,E,6,8443345,b+80)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto b
w:bF= *(*int32)(unsafe.Add(a,_consts[105]))
D=m.T0[bF].(func(*base.Module,int32)int32)(m,6)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(d))=D
if D==0{f=h
goto c
}
bH= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+64)=bH&15
bI=Fn37958(m,D,6,8443346,b- -64)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto b
y:bA= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+48)=bA
bB=Fn37958(m,b+304,30,9016087,b+48)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn15578(m,b+304)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(d))=bD
goto b
C:z= *_i32(a,uint32(c)+8)
ag=z>>31
ah=z^ag-ag
ai=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(base.F64_convert_i32_u(ah),float64(12))))
aI=float64(0)
aJ= *_f64(a,uint32(c)+16)
aK=base.F64_abs(aJ)
aj=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(aK,float64(86400))))
K=base.F64_sub(aK,base.F64_convert_i32_u(aj*86400))
if base.F64_gt(K,aI)==0{B=l
C=l
N=aI
goto j
}
aL=float64(0)
A=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(K,float64(3600))))
L=base.F64_sub(K,base.F64_convert_i32_u(A*3600))
if base.F64_gt(L,aL)==0{B=l
C=A
N=aL
goto j
}
ak=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(L,float64(60))))
B=ak
C=A
N=base.F64_sub(L,base.F64_convert_i32_u(ak*60))
j: *_f64(a,uint32(b+40))=N
*_i32(a,uint32(b+32))=B
*_i32(a,uint32(b)+28)=C
*_i32(a,uint32(b)+24)=aj
*_i32(a,uint32(b)+20)=ai*-12+ah
*_i32(a,uint32(b)+16)=ai
al=9204987
if base.F64_lt(aJ,float64(0))!=0{goto aq
}
am=9204986
ar:if z<0{goto as
}
an=am
at:bw=Fn37958(m,b+304,100,an,b+16)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn15578(m,b+304)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(d))=by
goto b
F:br= *_i32(a,uint32(c)+8)
if br!=0{goto au
}
bu=Fn15578(m,8905609)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(d))=bu
goto b
I:bl= *_i32(a,uint32(c)+12)
ac= *_i32(a,uint32(c)+8)
ad=int32(*_u8(a,uint32(ac)))
bm=base.B2i32(ad==43)
if ad==43{goto av
}
ae=2
aw:af=bl+ae
bn= *(*int32)(unsafe.Add(a,_consts[105]))
y=m.T0[bn].(func(*base.Module,int32)int32)(m,af)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(d))=y
if y==0{goto b
}
*_i32(a,uint32(b))=ac+bm
bp=Fn37958(m,y,af,8635152,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
t:ab= *_i32(a,uint32(c)+8)
bi=int32(*_u8(a,uint32(ab)))
bj=Fn15578(m,ab+base.B2i32(bi==43))
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(d))=bj
goto b
H:a7= *_i32(a,uint32(c)+12)
if a7==0{goto ax
}
Y=Fn15578(m,8391101)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(d))=Y
bc= *_i32(a,uint32(c)+12)
Z=Fn15592(m,Y,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(d))=Z
aa=Fn15592(m,Z,8390771)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(d))=aa
bf= *_i32(a,uint32(c)+12)
bg=Fn15592(m,aa,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(d))=bg
goto b
G:W= *_i32(a,uint32(c)+8)
if W==0{f=h
goto c
}
X=Fn16061(m,W)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(d))=X
if X!=0{goto b
}
a4= *_i32(a,uint32(c)+8)
a5=Fn15578(m,a4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(d))=a5
goto b
s:U= *_i32(a,uint32(c)+8)
if U==0{goto ay
}
V=Fn16060(m,U)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(d))=V
if V!=0{goto b
}
a0= *_i32(a,uint32(c)+8)
a1=Fn15578(m,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(d))=a1
goto b
r:T= *_i32(a,uint32(c)+8)
if T!=0{goto ah
}
aV=Fn15578(m,9844351)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(d))=aV
goto b
ay:aX=Fn15578(m,9844351)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(d))=aX
goto b
ax:a8= *_i32(a,uint32(c)+8)
a9=Fn15578(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(d))=a9
f=0
goto c
av:ae=1
goto aw
au:bs=Fn15578(m,8879606)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(d))=bs
goto b
aq:am=al
goto ar
as:an=al
goto at
ao:bT= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+112)=0-G
*_i32(a,uint32(b)+116)=bT&15
bU=Fn37958(m,b+304,35,8443333,b+112)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto ap
am:n=Fn16074(m,c,float64(0))
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if n==0{f=h
goto c
}
ap= *_i32(a,uint32(n)+12)
da= *_f64(a,uint32(n)+16)
*_f64(a,uint32(b)+168)=da
*_i32(a,uint32(b)+164)=int32(uint32(ap)>>14)&63
*_i32(a,uint32(b)+160)=int32(uint32(ap)>>9)&31
b3=Fn37958(m,b+304,30,9166041,b+160)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn16058(m,n)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto an
ak:o=Fn16074(m,c,float64(0))
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if o==0{f=h
goto c
}
ar= *_i32(a,uint32(o)+12)
cc= *_i32(a,uint32(o)+8)
*_i32(a,uint32(b)+192)=cc
*_i32(a,uint32(b)+196)=ar&15
*_i32(a,uint32(b)+200)=int32(uint32(ar)>>4)&31
cd=Fn37958(m,b+304,30,9165948,b+192)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn16058(m,o)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto al
ai:j=Fn16074(m,c,float64(0))
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if j==0{f=h
goto c
}
cn= *_i32(a,uint32(j)+8)
p= *_i32(a,uint32(j)+12)
dc= *_f64(a,uint32(j)+16)
*_f64(a,uint32(b+264))=dc
*_i32(a,uint32(b+256))=int32(uint32(p)>>14)&63
*_i32(a,uint32(b)+240)=cn
*_i32(a,uint32(b)+244)=p&15
at=31
*_i32(a,uint32(b)+252)=int32(uint32(p)>>9)&at
*_i32(a,uint32(b)+248)=int32(uint32(p)>>4)&at
co=Fn37958(m,b+304,50,9166025,b+240)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn16058(m,j)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto aj
af:av=0
goto ag
L:aw= *_i32(a,uint32(e)+12)
if aw!=0{goto az
}
aA:ax= *_i32(a,uint32(l2))
if ax!=0{goto aB
}
aC:ay= -1
az= *_i32(a,uint32(e)+12)
if az==0{t=ay
goto f
}
cT= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[cT].(func(*base.Module,int32))(m,az)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
t=ay
goto f
az:cP= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[cP].(func(*base.Module,int32))(m,aw)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto aA
aB:cR= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[cR].(func(*base.Module,int32))(m,ax)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto aC
M:H=0
goto P
N:aC=aA
goto O
Q:if g==0{goto aD
}
cZ=Fn15578(m,g)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
I=cZ
goto g
aD:if u!=0{goto e
}
goto h
R:c7= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[c7].(func(*base.Module,int32))(m,aH)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(e)+12)=0
goto S
T:J=0
goto U
}
func Fn17791(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var o,ds,dt,du,t,dv,dw,dx,dy,bx,dz,dA,by,bz,dB,dC int32
var dD,S,dE,dF,ac,dG,u,dH,dI,dJ,dK,dL,bA,ad,ae,af int32
var dM,bB,dN,ag,T,bC,bD,bE,ah,bF,bG,ai,aj,bH,bI,ak int32
var al,bJ,am,an,bK,ao,ap,bL,bM,bN,bO,bP,bQ,bR,bS,dO int32
var aq,bT,bU,ar,bV,as,at,bW,au,av,bX,aw,ax,bY,bZ,ay int32
var dP,dQ,az,dR,b0,b1,b2,b3,dS,dT,aA,dU,aB,b4,b5,b6 int32
var b7,x,aC,s,I,aD,aE,aF,aG,y,d,dV,e,dW,b,dX int32
var c,dY,D,b8,E,z,J,aH,b9,dZ,d0,F,aI,aJ,aK,d1 int32
var ca,d2,aL,U,cb,cc,cd,aM,ce,cf,aN,aO,cg,ch,aP,aQ int32
var ci,aR,aS,cj,aT,aU,ck,cl,cm,cn,co,cp,cq,cr,d3,aV int32
var cs,ct,aW,cu,aX,aY,cv,aZ,a0,cw,a1,a2,cx,cy,A,cz int32
var B,cA,d4,cB,cC,cD,d5,cE,cF,cG,a3,cH,C,V,d6,d7 int32
var a4,d8,cI,d9,ea,cJ,eb,cK,v,ec,W,cL,a5,ed,cM,cN int32
var ee,ef,eg,cO,eh,ei,K,cP,a6,ej,a7,L,X,a8,a9,ba int32
var bb,cQ,ek,el,cR,em,en,cS,cT,cU,bc,eo,ep,Y,eq,er int32
var es,cV,et,eu,bd,cW,cX,cY,ev,G,N,f,ew,cZ,c0,be int32
var bf,c1,bg,bh,c2,ex,c3,bi,ey,c4,c5,c6,ez,eA,bj,eB int32
var w,p,eC,Z,bk,bl,c7,eD,eE,eF,eG,eH,c8,eI,eJ,eK int32
var bm,bn,c9,eL,eM,eN,eO,da,eP,db,eQ,eR,bo,aa,bp,eS int32
var eT,bq,H,O,P,dc,eU,eV,ab,eW,eX,br,eY,dd,de,eZ int32
var e0,df,e1,dg,e2,e3,dh,e4,e5,di,e6,dj,e7,e8,Q,R int32
var dk,bs,bt,e9,fa,fb,fc,q,r,dl,g,i,j,h,k,l int32
var n,fd,fe,ff,dm,dn,bu,fg,do,fh,dp,dq,bv,fi,dr,fj int32
var fk,bw int32
_=dZ
o=0
ds=m.G0
dt=m.G4
if ds-dt<65536{goto t
}
du=m.G0
t=du-16
m.G0=t
dv= *_i32(a,uint32(l0)+8)
dw= *_i32(a,uint32(dv)+4)
if dw==0{goto d
}
dx= *_i32(a,uint32(l0)+12)
dy= *_i32(a,uint32(dx)+4)
if dy==0{goto d
}
bx= *_i32(a,uint32(l0)+8)
if l3!=0{goto f
}
if l2==0{goto f
}
if l2==bx{goto f
}
dz=Fn17790(m,l0,l1,l2,0,l6)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
bw=dz
m:m.G0=t+16
return bw
t:base.Wasm_trap_unreachable()
for{}
b:Fn17756(m,i)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
Fn18829(m,l,9122186,813)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
Fn18829(m,n,9122186,814)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if h!=0{goto u
}
v:if g!=0{goto w
}
x:Fn18829(m,k,9122186,829)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
bw=j
goto m
g:y=l3+I
d=Fn18720(m,y,4,9122186,542)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
e=Fn18720(m,y,4,9122186,543)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
b=Fn18720(m,y+1,4,9122186,545)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
c=Fn18720(m,y,4,9122186,546)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
D=0
if b==D{goto y
}
b8=0
*_i32(a,uint32(b))=b8
if d==b8{q=D
r=b
goto c
}
if e==0{q=D
r=b
goto c
}
if c==0{q=D
r=b
goto c
}
E=l3+aG
if E!=0{goto z
}
C=o
V=o
A:if I==0{G=C
N=y
goto h
}
if x==0{goto B
}
cI=0
*_i32(a,uint32(t)+12)=cI
if aC==cI{goto C
}
cK= *_i32(a,uint32(x)+12)
*_i32(a,uint32(d+l3<<2))=cK
v=Fn17643(m,l2,cK,t+12)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if v==0{goto i
}
W= *_i32(a,uint32(t)+12)
if uint32(W)<=uint32(C){goto D
}
if uint32(W)<uint32(s*I){goto E
}
K=y
F:if uint32(l3)<uint32(K){goto G
}
cY=C
H:Fn18829(m,v,9122186,678)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
G=cY
N=K
h:f=Fn18720(m,V+1,4,9122186,688)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if f==0{goto i
}
cZ=0
c0=f+V<<2
*_i32(a,uint32(c0))=cZ
if E!=0{goto I
}
c6=f
J:if c6!=c0{goto K
}
w=0
p=Fn17759(m,l0)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if p==0{goto L
}
if E!=0{goto M
}
N:eP= *_i32(a,uint32(l0))
db= *_i32(a,uint32(eP)+112)
if db==0{g=f
i=p
j=w
h=b
k=c
l=d
n=e
goto b
}
eQ=m.T0[db].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,V,f,l6)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if eQ==0{g=f
i=p
j=w
h=b
k=c
l=d
n=e
goto b
}
if G<0{g=f
i=p
j=w
h=b
k=c
l=d
n=e
goto b
}
if G!=0{goto O
}
P:e9=Fn17773(m,l0,l1)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if e9!=0{goto j
}
g=f
i=p
j=0
h=b
k=c
l=d
n=e
goto b
n:x=o
aC=b7
s=o
I=o
aD=o
aE=o
aF=o
aG=0
goto g
d:if l2==0{goto Q
}
S= *_i32(a,uint32(l0)+4)
if S==0{goto R
}
u= *_i32(a,uint32(l0)+100)
if u==0{goto k
}
dH= *_i32(a,uint32(u)+8)
if dH==0{goto k
}
dI= *_i32(a,uint32(u)+16)
dJ= *_i32(a,uint32(dI))
dK=Fn17772(m,l0,S,dJ,l6)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if dK!=0{goto k
}
bA= *_i32(a,uint32(u)+4)
ad=0
ae= *_i32(a,uint32(l2)+4)
af=ae-1
dM=int32(*_u8(a,uint32(l2)+16))
if dM&4!=0{goto S
}
if ae==0{goto T
}
dO= *_i32(a,uint32(l2))
aq= *_i32(a,uint32(dO+af<<2))
bT=0
bU=16
ar=int32(uint32(aq)>>(uint(bU)%32))
if ar!=0{goto U
}
bV=bT
V:if ar!=0{goto W
}
as=aq
X:at=int32(uint32(as)>>8)
if at!=0{goto Y
}
bW=0
Z:if at!=0{goto aa
}
au=as
ab:av=int32(uint32(au)>>4)
if av!=0{goto ac
}
bX=0
ad:if av!=0{goto ae
}
aw=au
af:ax=int32(uint32(aw)>>2)
if ax!=0{goto ag
}
bY=0
ah:if ax!=0{goto ai
}
bZ=aw
aj:ay=af<<5|base.B2i32(aq!=bT)|bV|bW|bX|bY+base.B2i32(1<uint32(bZ))
o:dP=base.I32_div_u_s(ay,bA)
dQ= *_i32(a,uint32(u)+20)
az= *_i32(a,uint32(u)+8)
dR= *_i32(a,uint32(u)+12)
b0=dR-1
if dQ==az<<(uint(b0)%32){goto ak
}
Fn17928(m)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn17929(m,9122186,528,8784706)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
aA=0
Fn17930(m,16,786691,aA,aA)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
b5=aA
al:b6=0
g=b6
i=b5
j=o
h=b6
k=o
l=o
n=o
goto b
f:if l2!=0{goto d
}
by=1
if l3!=by{goto d
}
bz= *_i32(a,uint32(l5))
if bx==bz{b7=by
goto n
}
dB= *_i32(a,uint32(l4))
dC=Fn17790(m,l0,l1,bz,dB,l6)
a=m.M
dD=m.ExcPending
if dD==0{bw=dC
goto m
}
a:return 0
Q:b7=1
goto n
R:Fn17928(m)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn17929(m,9122186,501,8784706)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
ac=0
Fn17930(m,16,113,ac,ac)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
b5=ac
goto al
k:aB=1
b4=0
x=b4
aC=b4
s=o
I=aB
aD=aB
aE=S
aF=o
aG=aB
goto g
S:bB= *_i32(a,uint32(l2)+8)
if 0<bB{goto am
}
bR=ad
an:if ae!=0{goto ao
}
bS=0
ap:ay=bS
goto o
am:dN= *_i32(a,uint32(l2))
ag=dN
T=af
bC=ad
bD=bB
bE=ad
aq:if T!=0{goto ar
}
ah= -1
as:bF=0
bG=16
ai= *_i32(a,uint32(ag))
aj=int32(uint32(ai)>>(uint(bG)%32))
if aj!=0{goto at
}
bH=bF
au:bI=0
if aj!=0{goto av
}
ak=ai
aw:al=int32(uint32(ak)>>8)
if al!=0{goto ax
}
bJ=bI
ay:if al!=0{goto az
}
am=ak
aA:an=int32(uint32(am)>>4)
if an!=0{goto aB
}
bK=0
aC:if an!=0{goto aD
}
ao=am
aE:ap=int32(uint32(ao)>>2)
if ap!=0{goto aF
}
bL=0
aG:if ap!=0{goto aH
}
bM=ao
aI:if T!=0{goto aJ
}
bN=bH|base.B2i32(ai!=bI)|bJ|bK|bL+base.B2i32(1<uint32(bM))
aK:bO=(ah^-1)&32+bC+bN
bP=1
bQ=bD-bP
if bQ!=0{ag=ag+4
T=T-bP
bC=bO
bD=bQ
bE=ah
goto aq
}
bR=bO
goto an
ar:ah=bE
goto as
at:bH=bG
goto au
av:ak=aj
goto aw
ax:bJ=8
goto ay
az:am=al
goto aA
aB:bK=4
goto aC
aD:ao=an
goto aE
aF:bL=2
goto aG
aH:bM=ap
goto aI
aJ:bN=bF
goto aK
ao:bS=bR
goto ap
T:ay=0
goto o
U:bV=bU
goto V
W:as=ar
goto X
Y:bW=8
goto Z
aa:au=at
goto ab
ac:bX=4
goto ad
ae:aw=av
goto af
ag:bY=2
goto ah
ai:bZ=ax
goto aj
ak:b1=1
b2=dP+b1
if uint32(b2)<uint32(az){goto aL
}
b3=az
aM:x=u
aC=b1
s=bA
I=b3
aD=o
aE=S
aF=int32(1)<<(uint(b0)%32)
aG=0
goto g
aL:b3=b2
goto aM
c:dl=0
g=dl
i=q
j=dl
h=r
k=c
l=d
n=e
goto b
y:q=D
r=0
goto c
i:q=0
r=b
goto c
z:z=D
J=o
aH=o
b9=o
aN:dZ=base.B2i32(uint32(l3)<=uint32(J))
if uint32(l3)<=uint32(J){goto aO
}
d0= *_i32(a,uint32(l5+z))
F=d0
aP:aI=0
aJ= *_i32(a,uint32(F)+4)
aK=aJ-1
d1=int32(*_u8(a,uint32(F)+16))
if d1&4!=0{goto aQ
}
if aJ==0{goto aR
}
d3= *_i32(a,uint32(F))
aV= *_i32(a,uint32(d3+aK<<2))
cs=0
ct=16
aW=int32(uint32(aV)>>(uint(ct)%32))
if aW!=0{goto aS
}
cu=cs
aT:if aW!=0{goto aU
}
aX=aV
aV:aY=int32(uint32(aX)>>8)
if aY!=0{goto aW
}
cv=0
aX:if aY!=0{goto aY
}
aZ=aX
aZ:a0=int32(uint32(aZ)>>4)
if a0!=0{goto a0
}
cw=0
a1:if a0!=0{goto a2
}
a1=aZ
a3:a2=int32(uint32(a1)>>2)
if a2!=0{goto a4
}
cx=0
a5:if a2!=0{goto a6
}
cy=a1
a7:A=aK<<5|base.B2i32(aV!=cs)|cu|cv|cw|cx+base.B2i32(1<uint32(cy))
p:if 1999<uint32(A){B=6
goto e
}
if 799<uint32(A){B=5
goto e
}
if 299<uint32(A){B=4
goto e
}
if 69<uint32(A){B=3
goto e
}
if 19<uint32(A){goto a8
}
cz=1
a9:B=cz
e: *_i32(a,uint32(z+d))=B
cA=z+b
*_i32(a,uint32(cA+4))=0
if uint32(l3)<=uint32(J){goto ba
}
d4= *_i32(a,uint32(l5+z))
cB=d4
bb:cC=z+e
cD=Fn17643(m,cB,B,cC)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(cA))=cD
if cD==0{goto i
}
cE=1
cF=int32(int64(cE<<(uint(B-cE)%32))+int64(b9))
cG= *_i32(a,uint32(cC))
if uint32(aH)<uint32(cG){goto bc
}
a3=aH
bd:cH=J+1
if E!=cH{z=z+4
J=cH
aH=a3
b9=cF
goto aN
}
C=a3
V=cF
goto A
aO:F=l2
goto aP
aQ:ca= *_i32(a,uint32(F)+8)
if 0<ca{goto be
}
cq=aI
bf:if aJ!=0{goto bg
}
cr=0
bh:A=cr
goto p
be:d2= *_i32(a,uint32(F))
aL=d2
U=aK
cb=aI
cc=ca
cd=aI
bi:if U!=0{goto bj
}
aM= -1
bk:ce=0
cf=16
aN= *_i32(a,uint32(aL))
aO=int32(uint32(aN)>>(uint(cf)%32))
if aO!=0{goto bl
}
cg=ce
bm:ch=0
if aO!=0{goto bn
}
aP=aN
bo:aQ=int32(uint32(aP)>>8)
if aQ!=0{goto bp
}
ci=ch
bq:if aQ!=0{goto br
}
aR=aP
bs:aS=int32(uint32(aR)>>4)
if aS!=0{goto bt
}
cj=0
bu:if aS!=0{goto bv
}
aT=aR
bw:aU=int32(uint32(aT)>>2)
if aU!=0{goto bx
}
ck=0
by:if aU!=0{goto bz
}
cl=aT
bA:if U!=0{goto bB
}
cm=cg|base.B2i32(aN!=ch)|ci|cj|ck+base.B2i32(1<uint32(cl))
bC:cn=(aM^-1)&32+cb+cm
co=1
cp=cc-co
if cp!=0{aL=aL+4
U=U-co
cb=cn
cc=cp
cd=aM
goto bi
}
cq=cn
goto bf
bj:aM=cd
goto bk
bl:cg=cf
goto bm
bn:aP=aO
goto bo
bp:ci=8
goto bq
br:aR=aQ
goto bs
bt:cj=4
goto bu
bv:aT=aS
goto bw
bx:ck=2
goto by
bz:cl=aU
goto bA
bB:cm=ce
goto bC
bg:cr=cq
goto bh
aR:A=0
goto p
aS:cu=ct
goto aT
aU:aX=aW
goto aV
aW:cv=8
goto aX
aY:aZ=aY
goto aZ
a0:cw=4
goto a1
a2:a1=a0
goto a3
a4:cx=2
goto a5
a6:cy=a2
goto a7
a8:cz=2
goto a9
ba:cB=l2
goto bb
bc:a3=cG
goto bd
B:if aD!=0{G=C
N=y
goto h
}
Fn17928(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn17929(m,9122186,580,8784706)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
a4=0
Fn17930(m,16,786691,a4,a4)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
q=a4
r=b
goto c
C:Fn17928(m)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
Fn17929(m,9122186,589,8784706)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
cJ=0
Fn17930(m,16,786691,cJ,cJ)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
q=0
r=b
goto c
D:cL=2
a5=l3<<(uint(cL)%32)
*_i32(a,uint32(b+a5))=v
*_i32(a,uint32(a5+e))=W
ed= *_i32(a,uint32(x)+16)
*_i32(a,uint32(a5+c))=ed
cM=l3+1
*_i32(a,uint32(b+cM<<(uint(cL)%32)))=0
G=C
N=cM
goto h
E:cN=base.I32_div_u_s(W+s-1,s)
ee= *_i32(a,uint32(x)+8)
if!(uint32(ee)<uint32(cN)){K=l3+cN
goto F
}
Fn17928(m)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn17929(m,9122186,632,8784706)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
cO=0
Fn17930(m,16,786691,cO,cO)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
Fn18829(m,v,9122186,633)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
q=0
r=b
goto c
G:cP=2
a6=l3<<(uint(cP)%32)
ej= *_i32(a,uint32(x)+16)
a7=b+a6
L=a6+e
X=ej
a8=l3
a9=a6+c
ba=v
bb=C
bD:if uint32(a8)<uint32(K-1){goto bE
}
cS= *_i32(a,uint32(t)+12)
*_i32(a,uint32(L))=cS
cT=cS
bF:cU=a7+4
*_i32(a,uint32(cU))=0
bc=Fn18826(m,cT,9122186,660)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
*_i32(a,uint32(a7))=bc
if bc==0{goto bG
}
Y= *_i32(a,uint32(L))
if Y!=0{goto bH
}
bI:eq= *_i32(a,uint32(X))
if eq==0{goto bJ
}
*_i32(a,uint32(a9))=X
if uint32(bb)<uint32(Y){goto bK
}
bd=bb
bL:cW=4
cX=a8+1
if K!=cX{a7=cU
L=L+cW
X=X+aF<<(uint(cP)%32)
a8=cX
a9=a9+cW
ba=ba+s
bb=bd
goto bD
}
cY=bd
goto H
bE: *_i32(a,uint32(L))=s
cQ= *_i32(a,uint32(t)+12)
if!(uint32(cQ)<uint32(s)){*_i32(a,uint32(t)+12)=cQ-s
cT=s
goto bF
}
Fn17928(m)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
Fn17929(m,9122186,647,8784706)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
cR=0
Fn17930(m,16,786691,cR,cR)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn18829(m,v,9122186,648)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
q=0
r=b
goto c
bG:Fn18829(m,v,9122186,662)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
q=0
r=b
goto c
bH:base.MemoryCopy(m,bc,ba,Y)
goto bI
bJ:Fn17928(m)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn17929(m,9122186,670,8784706)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
cV=0
Fn17930(m,16,786691,cV,cV)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
Fn18829(m,v,9122186,671)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
q=0
r=b
goto c
bK:bd=Y
goto bL
I:be=f
bf=cZ
bM:c1=bf<<2
*_i32(a,uint32(c+c1))=be
bg=be
bh=1
bN:c2=Fn17759(m,l0)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
*_i32(a,uint32(bg))=c2
if c2==0{goto bO
}
bi=bg+4
ey= *_i32(a,uint32(c1+d))
c4=1
if int32(uint32(bh)>>(uint(ey-c4)%32))==0{bg=bi
bh=bh+c4
goto bN
}
c5=bf+1
if c5!=E{be=bi
bf=c5
goto bM
}
c6=bi
goto J
bO:c3=0
g=f
i=c3
j=c3
h=b
k=c
l=d
n=e
goto b
K:Fn17928(m)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
Fn17929(m,9122186,705,8784706)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
bj=0
Fn17930(m,16,786691,bj,bj)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
g=f
i=bj
j=0
h=b
k=c
l=d
n=e
goto b
L:g=f
i=0
j=w
h=b
k=c
l=d
n=e
goto b
M:Z=0
bP:bk=Z<<2
bl= *_i32(a,uint32(c+bk))
c7= *_i32(a,uint32(bl))
if uint32(Z)<uint32(l3){goto bQ
}
eG=Fn17760(m,c7,aE)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if eG==0{g=f
i=p
j=w
h=b
k=c
l=d
n=e
goto b
}
bR:c8= *_i32(a,uint32(bk+d))
if uint32(c8)<2{goto q
}
eI= *_i32(a,uint32(bl))
eJ=Fn17779(m,l0,p,eI,l6)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if eJ==0{g=f
i=p
j=w
h=b
k=c
l=d
n=e
goto b
}
bm=bl
bn=2
bS:c9=bm+4
eL= *_i32(a,uint32(c9))
eM= *_i32(a,uint32(bm))
eN=Fn17778(m,l0,eL,eM,p,l6)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN!=0{goto bT
}
g=f
i=p
j=w
h=b
k=c
l=d
n=e
goto b
bQ:eD= *_i32(a,uint32(l4+bk))
eE=Fn17760(m,c7,eD)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if eE!=0{goto bR
}
g=f
i=p
j=w
h=b
k=c
l=d
n=e
goto b
q:da=Z+1
if da!=E{Z=da
goto bP
}
goto N
bT:if int32(uint32(bn)>>(uint(c8-1)%32))==0{bm=c9
bn=bn+1
goto bS
}
goto q
j:g=f
i=p
j=1
h=b
k=c
l=d
n=e
goto b
bU:if bs==0{goto j
}
fb=Fn17780(m,l0,l1,l6)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if fb!=0{goto j
}
g=f
i=p
j=0
h=b
k=c
l=d
n=e
goto b
O:bo=0
aa=1
bp=G
bV:if aa!=0{goto r
}
eS=Fn17779(m,l0,l1,l1,l6)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
if eS!=0{goto r
}
g=f
i=p
j=0
h=b
k=c
l=d
n=e
goto b
bW:if bt==0{goto bU
}
goto P
r:bq=bp-1
if N!=0{goto bX
}
bs=bo
bt=aa
bY:if 2<=bp{bo=bs
aa=bt
bp=bq
goto bV
}
goto bW
bX:H=bo
O=0
P=aa
dc=N
bZ:eU= *_i32(a,uint32(O+e))
if uint32(eU)<=uint32(bq){Q=H
R=P
goto l
}
eV= *_i32(a,uint32(O+b))
ab=int32(*_u8(a,uint32(eV+bq)))
if ab==0{Q=H
R=P
goto l
}
if int32(uint32(ab)>>7)&255!=H{goto b0
}
br=H
b1:eY= *_i32(a,uint32(O+c))
dd=base.I32_extend8_s(ab)>>7
de= *_i32(a,uint32(eY+(ab^dd-dd)&254<<1))
if P!=0{goto b2
}
dj=0
e7=Fn17778(m,l0,l1,l1,de,l6)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if e7==0{g=f
i=p
j=dj
h=b
k=c
l=d
n=e
goto b
}
Q=br
R=dj
l:dk=dc-1
if dk!=0{H=Q
O=O+4
P=R
dc=dk
goto bZ
}
bs=Q
bt=R
goto bY
b0:if P!=0{goto b3
}
eW=Fn17780(m,l0,l1,l6)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if eW==0{g=f
i=p
j=0
h=b
k=c
l=d
n=e
goto b
}
b3:br=base.B2i32(H==0)
goto b1
b2:eZ=Fn17760(m,l1,de)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if eZ==0{goto b4
}
df=0
e1= *_i32(a,uint32(l0))
dg= *_i32(a,uint32(e1)+208)
if dg!=0{goto b5
}
dh=1
b6:if dh!=0{Q=br
R=df
goto l
}
Fn17928(m)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
Fn17929(m,9122186,786,8784706)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
di=0
Fn17930(m,16,163,di,di)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
g=f
i=p
j=df
h=b
k=c
l=d
n=e
goto b
b4:g=f
i=p
j=0
h=b
k=c
l=d
n=e
goto b
b5:e2=m.T0[dg].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l6)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
dh=e2
goto b6
u:dm= *_i32(a,uint32(h))
if dm!=0{goto b7
}
b8:Fn18829(m,h,9122186,821)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto v
b7:dn=dm
bu=h+4
b9:Fn18829(m,dn,9122186,819)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
do= *_i32(a,uint32(bu))
if do!=0{dn=do
bu=bu+4
goto b9
}
goto b8
w:dp= *_i32(a,uint32(g))
if dp!=0{goto ca
}
s:Fn18829(m,g,9122186,827)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
goto x
ca:dq=dp
bv=g+4
cb:Fn17757(m,dq)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
dr= *_i32(a,uint32(bv))
if dr!=0{dq=dr
bv=bv+4
goto cb
}
goto s
goto s
}
func Fn23033(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var p,i,ao,ap,A,aq,q,ar,as,B,r,at,C,au,D,E int64
var av,aw,ax,c,f,F,ay,az,aA,G,H,s,I,aB,aC,b int64
var bk,bl,bm,bn,aD,aE,aF,t,aG,J,aH,aI,d,aJ,aK,u int64
var K,L,aL,N,g,O,e,aM,aN,h int64
var j,bo,aO,P,bp,aP,bq,br,Q,bs,bt,bu,aQ,v,aR,bv int32
var aS,bw,bx,by,bz,bA,aT,bB,aU,bC,aV,aW,bD,bE,bF,R int32
var S,bG,T,aX,U,bH,aY,aZ,V,bI,W,w,a0,bJ,bK,a1 int32
var bL,bM,X,a2,bN,bO,bP,a3,a4,a5,x,Y,bQ,bR,bS,Z int32
var aa,bT,bU,a6,a7,bV,bW,a8,ab,a9,bX,ac,ad,bY,bZ,ae int32
var b0,b1,y,z,k,ba,bb,bc,b2,bd,af,l,ag,ah,be,ai int32
var aj,bf,ak,bg,n,bh,bi,bj,b3,al,am,o,b4,an,b5,b6 int32
p=0
i=1
j=int32(*_u8(a,uint32(l0)))
bo=int32(*_u8(a,uint32(j)+uint32(_consts[108])))
switch bo{case 0:goto v
case 1:goto w
case 2,27:d=i
goto b
case 3:goto h
case 4,5:goto x
case 6:goto y
case 7:goto z
case 8:goto A
case 9:goto B
case 10:goto C
case 11:goto D
case 12:goto E
case 13:goto F
case 14:goto G
case 15:goto H
case 16:goto I
case 17:goto J
case 18:goto K
case 19:goto L
case 20:goto M
case 21:goto N
case 22:goto O
case 23:goto P
case 24:goto Q
case 25:goto R
case 26:goto S
default:case 29:goto T
case 30:goto U
}
*_i32(a,uint32(l1))=186
a:h=1
c:return h
d:b4=int32(*_u8(a,uint32(o&255)+uint32(_consts[109])))
if b4&70==0{h=e
goto c
}
*_i32(a,uint32(l1))=186
an=base.I32_wrap_i64(e)+l0+1
aM=e
V:aN=aM+1
b5=int32(*_u8(a,uint32(an)))
b6=int32(*_u8(a,uint32(b5)+uint32(_consts[109])))
if b6&70!=0{an=an+1
aM=aN
goto V
}
h=aN
goto c
f:y=0
u=p
z=aW
k=aV
W:if uint32((z-58)&255)<=245{goto X
}
bc=k
Y:b2=int32(*_u8(a,uint32(y+(l0+1))))
y=y+1
u=u+1
z=b2
k=bc
goto W
b:ae=l0+base.I32_wrap_i64(d)
aJ=d-1
Z:aK=aJ+1
b0=int32(*_u8(a,uint32(ae)))
b1=int32(*_u8(a,uint32(b0)+uint32(_consts[109])))
if b1&70!=0{ae=ae+1
aJ=aK
goto Z
}
*_i32(a,uint32(l1))=60
return aK
i: *_i32(a,uint32(l1))=110
goto a
T: *_i32(a,uint32(l1))=186
return 0
U:bY=int32(*_u8(a,uint32(l0)+1))
if bY!=187{d=i
goto b
}
bZ=int32(*_u8(a,uint32(l0)+2))
if bZ!=191{d=i
goto b
}
*_i32(a,uint32(l1))=184
return 3
v:bW=int32(*_u8(a,uint32(l0)+1))
if bW!=39{d=i
goto b
}
*_i32(a,uint32(l1))=155
a8=l0+1
aF=1
aa:t=aF+1
ab=a8+1
a9=int32(*_u8(a,uint32(ab)))
bX=int32(*_u8(a,uint32(a9)+uint32(_consts[109])))
if bX&8!=0{a8=ab
aF=t
goto aa
}
if a9==39{goto ab
}
ac: *_i32(a,uint32(l1))=186
ac=ab
J=t
ad:ad=int32(*_u8(a,uint32(ac)))
if ad==0{goto j
}
if ad==39{goto j
}
ac=ac+1
J=J+1
goto ad
w:bL=int32(*_u8(a,uint32(l0)+1))
bM=int32(*_u8(a,uint32(bL)+uint32(_consts[108])))
if 2<uint32(bM){d=i
goto b
}
X=l0+2
aC=1
ae:b=aC+1
a2=int32(*_u8(a,uint32(X)))
bN=int32(*_u8(a,uint32(a2)+uint32(_consts[108])))
if uint32(bN)<3{X=X+1
aC=b
goto ae
}
bO=int32(*_u8(a,uint32(a2)+uint32(_consts[109])))
if bO&70!=0{goto af
}
*_i32(a,uint32(l1))=60
bP=int32(*_u8(a,uint32(l0+base.I32_wrap_i64(b)-1)))
bk=int64(*_u8(a,uint32(bP)+uint32(_consts[110])))
a3=int32(*_u8(a,uint32(l0)))
bl=int64(*_u8(a,uint32(a3)+uint32(_consts[110])))
bm=base.I64_rem_s(b^(bk*3^bl<<2),int64(127))
a4=int32(*_u8(a,uint32(base.I32_wrap_i64(bm))+uint32(_consts[111])))
if a4!=0{goto ag
}
k:return b
x: *_i32(a,uint32(l1))=157
aY=int32(*_u8(a,uint32(l0)+1))
if aY==0{goto ah
}
aZ=aY
c=1
f=p
ai:V=aZ&255
bI=int32(*_u8(a,uint32(V)+uint32(_consts[109])))
if bI&70!=0{goto aj
}
if V!=40{goto l
}
if f<=0{goto l
}
W=l0+base.I32_wrap_i64(c)+1
F=c+1
ak:w=int32(*_u8(a,uint32(W)))
if w==0{goto al
}
ay=F+1
if w!=41{goto am
}
an:if w==41{h=ay
goto c
}
al: *_i32(a,uint32(l1))=186
return F
y: *_i32(a,uint32(l1))=157
U=l0+1
aw=p
ao:ax=aw+1
bH=int32(*_u8(a,uint32(U)))
if 246<=uint32((bH-58)&255){U=U+1
aw=ax
goto ao
}
h=ax
goto c
ap:T=l0+1
E=1
aq:aX=int32(*_u8(a,uint32(T)))
if aX==0{goto ar
}
av=E+1
if aX!=93{T=T+1
E=av
goto aq
}
*_i32(a,uint32(l1))=60
return av
h:aV=156
*_i32(a,uint32(l1))=aV
aW=int32(*_u8(a,uint32(l0)))
if aW!=48{goto f
}
bD=int32(*_u8(a,uint32(l0)+1))
if bD|32!=120{goto f
}
bE=int32(*_u8(a,uint32(l0)+2))
bF=int32(*_u8(a,uint32(bE)+uint32(_consts[109])))
if bF&8==0{goto f
}
R=l0+3
D=3
as:S=int32(*_u8(a,uint32(R)))
bG=int32(*_u8(a,uint32(S)+uint32(_consts[109])))
if bG&8==0{goto at
}
au:R=R+1
D=D+1
goto as
S:bC=int32(*_u8(a,uint32(l0)+1))
if 245<uint32((bC-58)&255){goto h
}
*_i32(a,uint32(l1))=142
goto a
av:if j==39{goto aw
}
*_i32(a,uint32(l1))=60
return r
m: *_i32(a,uint32(l1))=186
return au
ax:B=1
aT=aO
ay:if j==aT&255{goto az
}
at=B
aA:C=at+1
aU=int32(*_u8(a,uint32(l0+base.I32_wrap_i64(C))))
if aU!=0{B=C
aT=aU
goto ay
}
au=C
goto m
R: *_i32(a,uint32(l1))=115
goto a
Q: *_i32(a,uint32(l1))=103
goto a
P: *_i32(a,uint32(l1))=25
goto a
C:bA=int32(*_u8(a,uint32(l0)+1))
if bA!=124{goto aB
}
*_i32(a,uint32(l1))=112
return 2
H:bz=int32(*_u8(a,uint32(l0)+1))
if bz!=61{goto aC
}
*_i32(a,uint32(l1))=53
return 2
F:by=int32(*_u8(a,uint32(l0)+1))
switch by-61{case 0:goto aD
case 1:goto aE
default:}
*_i32(a,uint32(l1))=55
goto a
E:bx=int32(*_u8(a,uint32(l0)+1))
switch bx-60{case 0:goto aF
case 1:goto aG
case 2:goto aH
default:}
*_i32(a,uint32(l1))=57
goto a
G: *_i32(a,uint32(l1))=54
bw=int32(*_u8(a,uint32(l0)+1))
if bw==61{goto aI
}
as=1
aJ:return as
O: *_i32(a,uint32(l1))=111
goto a
I:bu=int32(*_u8(a,uint32(l0)+1))
if bu!=42{goto i
}
aQ=int32(*_u8(a,uint32(l0)+2))
if aQ==0{goto i
}
v=l0+3
q=3
aR=aQ
aK:if aR&255==42{goto aL
}
aM:aS=int32(*_u8(a,uint32(v)))
if aS==0{ar=q
goto n
}
v=v+1
q=q+1
aR=aS
goto aK
N: *_i32(a,uint32(l1))=109
goto a
M: *_i32(a,uint32(l1))=107
goto a
L: *_i32(a,uint32(l1))=1
goto a
K: *_i32(a,uint32(l1))=23
goto a
J: *_i32(a,uint32(l1))=22
goto a
D:br=int32(*_u8(a,uint32(l0)+1))
switch br-45{case 0:goto aN
default:case 17:goto aO
}
*_i32(a,uint32(l1))=108
goto a
z:P=l0+1
ao=p
aP:ap=ao+1
bp=int32(*_u8(a,uint32(P)))
aP=1
bq=int32(*_u8(a,uint32(bp)+uint32(_consts[109])))
if bq&aP!=0{P=P+aP
ao=ap
goto aP
}
*_i32(a,uint32(l1))=184
return ap
A:aO=int32(*_u8(a,uint32(l0)+1))
if aO!=0{goto ax
}
au=1
goto m
B:if j!=93{goto ap
}
*_i32(a,uint32(l1))=60
return 1
aO: *_i32(a,uint32(l1))=113
bt=int32(*_u8(a,uint32(l0)+2))
if bt==62{goto aQ
}
aq=2
aR:return aq
aN:Q=l0+2
A=2
aS:bs=int32(*_u8(a,uint32(Q)))
switch bs{case 0,10:goto aT
default:}
Q=Q+1
A=A+1
goto aS
aT: *_i32(a,uint32(l1))=185
return A
aQ:aq=3
goto aR
n: *_i32(a,uint32(l1))=185
return ar
aU:ar=q+1
goto n
aL:bv=int32(*_u8(a,uint32(v)))
if bv==47{goto aU
}
goto aM
aI:as=2
goto aJ
aF: *_i32(a,uint32(l1))=105
return 2
aH: *_i32(a,uint32(l1))=53
return 2
aG: *_i32(a,uint32(l1))=56
return 2
aE: *_i32(a,uint32(l1))=106
return 2
aD: *_i32(a,uint32(l1))=58
return 2
aC: *_i32(a,uint32(l1))=186
goto a
aB: *_i32(a,uint32(l1))=104
goto a
az:r=B+1
bB=int32(*_u8(a,uint32(l0+base.I32_wrap_i64(r))))
if bB!=j{goto av
}
at=r
goto aA
aw: *_i32(a,uint32(l1))=118
return r
at:if S!=95{e=D
o=S
goto d
}
*_i32(a,uint32(l1))=183
goto au
ar: *_i32(a,uint32(l1))=186
return E
o: *_i32(a,uint32(l1))=186
return aB
ah:aB=1
goto o
aV:if I!=0{h=s
goto c
}
aB=s
goto o
g:goto aV
p:H=aA+1
a1=int32(*_u8(a,uint32(l0+base.I32_wrap_i64(H))))
if a1!=0{aZ=a1
c=H
f=G
goto ai
}
s=H
I=G
goto g
aj:aA=c
G=f+1
goto p
l:if V!=58{s=c
I=f
goto g
}
az=c+1
bK=int32(*_u8(a,uint32(l0+base.I32_wrap_i64(az))))
if bK!=58{s=c
I=f
goto g
}
aA=az
G=f
goto p
am:a0=1
bJ=int32(*_u8(a,uint32(w)+uint32(_consts[109])))
if bJ&a0==0{W=W+a0
F=ay
goto ak
}
goto an
af:d=b+1
goto b
q:bV=int32(*_u8(a,uint32(x)+uint32(_consts[112])))
*_i32(a,uint32(l1))=bV
goto k
ag:a5=a4
aW:x=a5&255
bn=int64(*_u8(a,uint32(x)+uint32(_consts[113])))
if b!=bn{goto e
}
Y=int32(*_u16(a,uint32(x<<1)+uint32(_consts[114])))
bQ=int32(*_u8(a,uint32(Y)+uint32(_consts[115])))
if a3&223!=bQ{goto e
}
bR=int32(*_u8(a,uint32(Y)+uint32(_consts[116])))
bS=int32(*_u8(a,uint32(l0)+1))
if bR!=bS&223{goto e
}
if b<3{goto q
}
aD=b-2
Z=l0+2
aa=Y+24560834
aX:bT=int32(*_u8(a,uint32(aa)))
bU=int32(*_u8(a,uint32(Z)))
if bT!=bU&223{goto e
}
a6=1
aE=aD-1
if aE!=0{aD=aE
Z=Z+a6
aa=aa+a6
goto aX
}
goto q
e:a7=int32(*_u8(a,uint32(x)+uint32(_consts[117])))
if a7!=0{a5=a7
goto aW
}
goto k
r:return aI+aH
ab:aG=1
if t&aG==0{aH=t
aI=aG
goto r
}
goto ac
aY:aH=J
aI=base.I64_extend_i32_u(base.B2i32(ad!=0))
goto r
j:goto aY
s:if(n|32)&255!=101{e=g
o=n
goto d
}
bi=l0+bg
bj=int32(*_u8(a,uint32(bi+1)))
if uint32((bj-58)&255)<=245{goto aZ
}
a0:if bh==156{goto a1
}
a2:al=base.I32_wrap_i64(g)+l0+2
O=g+2
a3:am=int32(*_u8(a,uint32(al)))
if uint32((am-58)&255)<=245{goto a4
}
a5:al=al+1
O=O+1
goto a3
t:l=bd
L=u
ah=154
ai=k
af=l
K=L
ag=ah
be=ai
u:if af==0{goto a6
}
aj=base.I32_wrap_i64(K)
aL=K
a7:bf=aj+1
N=aL+1
ak=int32(*_u8(a,uint32(aj+(l0+1))))
if 245<uint32((ak-58)&255){aj=bf
aL=N
goto a7
}
if ak&255!=95{bg=bf
g=N
n=ak
bh=be
goto s
}
l=0
L=N
ah=183
af=l
K=L
ag=ah
goto u
a8:bd=1
goto t
X:ba=z&255
if ba==95{bb=183
*_i32(a,uint32(l1))=bb
bc=bb
goto Y
}
if ba!=46{bg=y
g=u
n=z
bh=k
goto s
}
if k!=156{goto a8
}
bd=0
goto t
a6: *_i32(a,uint32(l1))=ag
l=1
ai=ag
af=l
be=ai
goto u
aZ:switch bj-43{case 0,2:default:e=g
o=n
goto d
}
b3=int32(*_u8(a,uint32(bi+2)))
if uint32((b3-58)&255)<246{e=g
o=n
goto d
}
goto a0
a1: *_i32(a,uint32(l1))=154
goto a2
a4:if am&255==95{*_i32(a,uint32(l1))=183
goto a5
}
e=O
o=am
goto d
}
func Fn23213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,bk,bl,bm,e,x,al,bn,b,k,bo,y,bp,bq,br,bs int32
var bt,bu,am,bv,bw,bx,by,bz,bA,D,an,ao,bB,bC,Q,ap int32
var bD,s,bE,bF,bG,bH,t,bI,z,E,bJ,bK,i,bL,bM,q int32
var bN,aq,g,ar,F,bO,bP,bQ,as,bR,bS,bT,bU,at,bV,bW int32
var n,bX,u,bY,G,bZ,au,b0,b1,b2,b3,o,H,b4,b5,I int32
var av,b6,r,R,b7,b8,b9,ca,cb,cc,J,cd,ce,cf,cg,S int32
var ch,ci,aw,ax,ay,v,p,T,az,aA,cj,aB,ck,cl,K,aC int32
var aD,U,aE,V,cm,aF,aG,aH,cn,aI,aJ,W,aK,co,aL,cp int32
var aM,j,X,Y,Z,cq,A,aa,cr,cs,aN,ct,ab,w,L,cu int32
var cv,cw,aO,cx,cy,ac,aP,aQ,cz,aR,aS,cA,aT,cB,N,c int32
var cC,cD,cE,aU,aV,aW,cF,cG,ad,cH,d,aX,ae,aY,aZ,cI int32
var a0,cJ,a1,cK,O,af,ag,ah,cL,cM,a2,cN,cO,a3,cP,P int32
var cQ,cR,cS,cT,cU,B,cV,cW,cX,a4,cY,a5,ai,a6,cZ,c0 int32
var a7,c1,aj,a8,a9,c2,c3,c4,ba,bb,c5,c6,bc,ak,bd,be int32
var c7,bf,l,c8,c9,da,h int32
var db,bg,dc,bh,C,dd,bi,de,df,bj,dg int64
f=l4
bk=m.G0
bl=m.G4
if bk-bl<65536{goto v
}
bm=m.G0
e=bm-48
m.G0=e
x= *_i32(a,uint32(l1)+4)
if uint32(x)<=2{goto w
}
b= *_i32(a,uint32(l1)+72)
k= *_i32(a,uint32(l0))
bo=int32(*_u8(a,uint32(k)+12))
if bo==0{goto i
}
y= *_i32(a,uint32(b)+20)
bp=int32(*_u8(a,uint32(b)+28))
if bp&4==0{goto j
}
bq= *_i32(a,uint32(y)+28)
br= *_i32(a,uint32(b)+24)
if uint32(bq)<uint32(br){goto j
}
bs= *_i32(a,uint32(y)+104)
if bs==0{goto i
}
bt=Fn22942(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
D=bt
k:if D!=0{h=D
goto b
}
i:an=int32(*_u16(a,uint32(b)+28))
if an&2!=0{goto x
}
Q=an
y:if l5!=0{s=0
goto l
}
ap=0
if Q&8==ap{s=ap
goto l
}
bD= *_i32(a,uint32(b)+24)
s=bD
l:bE=Q&65527
*_u16(a,uint32(b)+28)=uint16(bE)
bF= *_i32(a,uint32(k)+228)
bG= *_i32(a,uint32(bF)+52)
bH= *(*int32)(unsafe.Add(a,_consts[118]))
t=m.T0[bH].(func(*base.Module,int32,int32,int32)int32)(m,bG,f,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if t==0{goto z
}
z= *_i32(a,uint32(k)+228)
E= *_i32(a,uint32(t)+4)
bJ= *_i32(a,uint32(E))
if bJ!=0{goto A
}
bK= *_i32(a,uint32(t)+4)
i=bK
B:C=0
*_i64(a,uint32(i)+40)=C
*_i64(a,uint32(i)+32)=C
*_i64(a,uint32(i)+24)=C
*_i64(a,uint32(i)+16)=C
bL= *_i32(a,uint32(t))
*_i64(a,uint32(i)+48)=C
*_i32(a,uint32(i))=t
*_i32(a,uint32(i)+12)=z
*_i32(a,uint32(i)+8)=i+48
bM=1
*_u16(a,uint32(i)+28)=uint16(bM)
*_i32(a,uint32(i)+24)=f
*_i32(a,uint32(i)+4)=bL
q= *_i32(a,uint32(t)+4)
bN= *_i32(a,uint32(q))
if bN==0{i=q
goto B
}
dd= *_i64(a,uint32(z)+16)
bi=1
*_i64(a,uint32(z)+16)=dd+bi
de= *_i64(a,uint32(q)+32)
*_i64(a,uint32(q)+32)=de+bi
if q==0{goto C
}
df= *_i64(a,uint32(q)+32)
g=q
bj=df
D:ar=int32(*_u16(a,uint32(g)+28))
if 2<=bj{goto E
}
bS=int32(*_u16(a,uint32(b)+28))
bT=bS|ar&8
*_u16(a,uint32(b)+28)=uint16(bT)
bU=int32(*_u8(a,uint32(k)+12))
if bU!=0{goto F
}
n= *_i32(a,uint32(g)+12)
bX=int32(*_u8(a,uint32(g)+28))
if bX&2==0{goto e
}
u= *_i32(a,uint32(g)+44)
bY= *_i32(a,uint32(n)+8)
if g==bY{goto G
}
H:G= *_i32(a,uint32(g)+40)
if G==0{goto I
}
*_i32(a,uint32(G)+44)=u
if u!=0{goto m
}
*_i32(a,uint32(n))=G
e:dg= *_i64(a,uint32(n)+16)
*_i64(a,uint32(n)+16)=dg-1
au=1
b0= *_i32(a,uint32(n)+52)
b1= *_i32(a,uint32(g))
b2= *(*int32)(unsafe.Add(a,_consts[119]))
m.T0[b2].(func(*base.Module,int32,int32,int32))(m,b0,b1,au)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
o=g
H=au
f:b4= *_i32(a,uint32(b)+24)
Fn23218(m,b,f)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
I=int32(*_u16(a,uint32(b)+28))
if I&17==0{goto d
}
av=I&65519
*_u16(a,uint32(b)+28)=uint16(av)
if I&1==0{goto d
}
*_i32(a,uint32(b)+44)=0
b6=av^3
*_u16(a,uint32(b)+28)=uint16(b6)
r= *_i32(a,uint32(b)+12)
R= *_i32(a,uint32(r))
*_i32(a,uint32(b)+40)=R
if R!=0{goto J
}
*_i32(a,uint32(r)+4)=b
b7=int32(*_u8(a,uint32(r)+40))
if b7==0{goto n
}
b8=1
*_u8(a,uint32(r)+41)=uint8(b8)
n: *_i32(a,uint32(r))=b
if I&8!=0{goto d
}
b9= *_i32(a,uint32(r)+8)
if b9!=0{goto d
}
*_i32(a,uint32(r)+8)=b
d:ca=int32(*_u8(a,uint32(k)+12))
if base.B2i32(ca==0)|(H^1)!=0{goto o
}
Fn23218(m,o,b4)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=int32(*_u8(a,uint32(o)+28))
if cc&32!=0{goto K
}
Fn22906(m,o)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
o:if s==0{goto p
}
cg= *_i32(a,uint32(k)+220)
S=m.T0[cg].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,s,e+44,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if S!=0{goto L
}
j= *_i32(a,uint32(e)+44)
X=int32(*_u16(a,uint32(j)+28))
Y=X|8
*_u16(a,uint32(j)+28)=uint16(Y)
if X&17==0{ab=Y
w=j
goto q
}
Z=Y&65519
*_u16(a,uint32(j)+28)=uint16(Z)
if X&1==0{ab=Z
w=j
goto q
}
*_i32(a,uint32(j)+44)=0
cq=Z^3
*_u16(a,uint32(j)+28)=uint16(cq)
A= *_i32(a,uint32(j)+12)
aa= *_i32(a,uint32(A))
*_i32(a,uint32(j)+40)=aa
if aa!=0{goto M
}
*_i32(a,uint32(A)+4)=j
cr=int32(*_u8(a,uint32(A)+40))
if cr==0{goto r
}
cs=1
*_u8(a,uint32(A)+41)=uint8(cs)
r: *_i32(a,uint32(A))=j
aN= *_i32(a,uint32(e)+44)
ct=int32(*_u16(a,uint32(aN)+28))
ab=ct
w=aN
q:if ab&32!=0{goto N
}
Fn22906(m,w)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
p: *_i32(a,uint32(l1)+4)=f
*_i32(a,uint32(e)+40)=0
if l2&251==1{goto O
}
cy= *_i32(a,uint32(l1)+56)
ac= *_i32(a,uint32(cy))
aP=8
aQ=int32(uint32((ac^base.I32_rotr(ac,int32(16)))&-16711936)>>(uint(aP)%32))^base.I32_rotr(ac,aP)
if aQ==0{goto s
}
Fn23220(m,l0,aQ,4,f,e+40)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aR= *_i32(a,uint32(e)+40)
if aR!=0{h=aR
goto b
}
s:aS= *_i32(a,uint32(l0))
cA= *_i32(a,uint32(aS)+220)
aT=m.T0[cA].(func(*base.Module,int32,int32,int32,int32)int32)(m,aS,l3,e+44,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if aT!=0{h=aT
goto b
}
N= *_i32(a,uint32(e)+44)
c= *_i32(a,uint32(N)+8)
cC= *_i32(a,uint32(c)+4)
if cC==l3{goto P
}
*_i32(a,uint32(c)+72)=N
*_i32(a,uint32(c)+52)=l0
*_i32(a,uint32(c)+4)=l3
cE= *_i32(a,uint32(N)+4)
*_i32(a,uint32(c)+56)=cE
if l3==1{goto Q
}
aU=0
R: *_u8(a,uint32(c)+9)=uint8(aU)
aV=N
S:aW=Fn22952(m,aV)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if aW!=0{goto T
}
ad=0
cH=m.G0
d=cH-96
m.G0=d
if l2==4{goto U
}
cJ=int32(*_u8(a,uint32(c)))
if cJ==0{goto V
}
W:O=0
af=int32(*_u16(a,uint32(c)+24))
if af==O{bb=ad
goto X
}
ag=1
ah=ad
Y:cL=int32(*_u16(a,uint32(c)+26))
cM= *_i32(a,uint32(c)+64)
a2=cM+ag
cN=int32(*_u8(a,uint32(a2-1)))
cO=int32(*_u8(a,uint32(a2)))
a3=cL&(cN<<8|cO)
cP= *_i32(a,uint32(c)+56)
P=a3+cP
if base.B2i32(l2!=3)==0{goto Z
}
cZ= *_i32(a,uint32(c)+52)
c0= *_i32(a,uint32(cZ)+40)
if uint32(c0)<uint32(a3+4){goto aa
}
aj= *_i32(a,uint32(P))
a8=8
if int32(uint32((aj^base.I32_rotr(aj,int32(16)))&-16711936)>>(uint(a8)%32))^base.I32_rotr(aj,a8)!=x{goto g
}
a9=8
*_i32(a,uint32(P))=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(a9)%32))^base.I32_rotr(f,a9)
bb=ah
X:if bb!=af{l=O
goto c
}
ab:if l2==5{goto ac
}
t: *_i32(a,uint32(d)+24)=9116851
*_i32(a,uint32(d)+20)=77151
*_i32(a,uint32(d)+16)=8713303
be=11
Fn22847(m,be,9158234,d+16)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
l=be
c:m.G0=d+96
*_i32(a,uint32(e)+40)=l
Fn23212(m,c)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if l!=0{h=l
goto b
}
Fn23220(m,l0,f,l2,l3,e+40)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *_i32(a,uint32(e)+40)
h=da
b:m.G0=e+48
return h
v:base.Wasm_trap_unreachable()
for{}
w: *_i32(a,uint32(e)+8)=9116851
*_i32(a,uint32(e)+4)=77186
*_i32(a,uint32(e))=8713303
al=11
Fn22847(m,al,9158234,e)
a=m.M
bn=m.ExcPending
if bn==0{h=al
goto b
}
a:return 0
j:am= *_i32(a,uint32(y)+44)
if am!=0{h=am
goto b
}
bv= *_i32(a,uint32(y)+156)
bw= *_i32(a,uint32(y)+168)
if uint32(bw)<uint32(bv){goto ad
}
bz=Fn22944(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
D=bz
goto k
ad:bx=Fn22943(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
D=bx
goto k
x:ao=Fn22942(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if ao!=0{h=ao
goto b
}
bC=int32(*_u16(a,uint32(b)+28))
Q=bC
goto y
z:o=0
H=0
goto f
A:db= *_i64(a,uint32(z)+16)
bg=1
*_i64(a,uint32(z)+16)=db+bg
dc= *_i64(a,uint32(E)+32)
bh=dc+bg
*_i64(a,uint32(E)+32)=bh
g=E
bj=bh
goto D
C:aq=0
o=aq
H=aq
goto f
E:if ar&32!=0{goto ae
}
Fn22906(m,g)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
af: *_i32(a,uint32(e)+24)=9116851
*_i32(a,uint32(e)+20)=66912
*_i32(a,uint32(e)+16)=8713303
as=11
Fn22847(m,as,9158234,e+16)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
h=as
goto b
ae:F= *_i32(a,uint32(g)+20)
bO= *_i32(a,uint32(F)+144)
*_i32(a,uint32(F)+144)=g
*_i32(a,uint32(g)+16)=bO
bP= *_i32(a,uint32(F)+128)
*_i32(a,uint32(F)+128)=bP-1
goto af
F:at=1
bV= *_i32(a,uint32(k)+28)
Fn23218(m,g,bV+at)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
o=g
H=at
goto f
G: *_i32(a,uint32(n)+8)=u
goto H
m: *_i32(a,uint32(u)+40)=G
goto e
ag:bZ=2
*_u8(a,uint32(n)+41)=uint8(bZ)
*_i32(a,uint32(n))=0
goto e
I: *_i32(a,uint32(n)+4)=u
if u==0{goto ag
}
goto m
J: *_i32(a,uint32(R)+44)=b
goto n
K:J= *_i32(a,uint32(o)+20)
cd= *_i32(a,uint32(J)+144)
*_i32(a,uint32(J)+144)=o
*_i32(a,uint32(o)+16)=cd
ce= *_i32(a,uint32(J)+128)
*_i32(a,uint32(J)+128)=ce-1
goto o
L:ci= *_i32(a,uint32(k)+32)
if uint32(ci)<uint32(s){h=S
goto b
}
aw= *_i32(a,uint32(k)+224)
ax=0
ay= *_i32(a,uint32(k)+60)
if ay==ax{goto h
}
v=s-1
p=ay
ah:T= *_i32(a,uint32(p)+8)
if T!=0{goto ai
}
cj= *_i32(a,uint32(p))
if uint32(cj)<=4000{goto aj
}
K=p+12
aC=500
base.MemoryCopy(m,aw,K,aC)
aD=0
base.MemoryFill(m,K,aD,aC)
*_i32(a,uint32(p)+4)=aD
U=ax
ak:aE=aw+U<<2
V= *_i32(a,uint32(aE))
if V==0{goto u
}
if v+1==V{goto u
}
cm= *_i32(a,uint32(p)+4)
aF=1
*_i32(a,uint32(p)+4)=cm+aF
aG=base.I32_rem_u_s(V-aF,int32(125))
aH=K+aG<<2
cn= *_i32(a,uint32(aH))
if cn!=0{goto al
}
aL=aH
am:cp= *_i32(a,uint32(aE))
*_i32(a,uint32(aL))=cp
u:aM=U+1
if aM!=125{U=aM
goto ak
}
h:h=S
goto b
ai:az=base.I32_div_u_s(v,T)
aA= *_i32(a,uint32(p+az<<2)+12)
if aA!=0{v=v-az*T
p=aA
goto ah
}
goto h
aj:aB=p+int32(uint32(v)>>3)
ck=int32(*_u8(a,uint32(aB)+12))
cl=ck&base.I32_rotl(int32(-2),v&7)
*_u8(a,uint32(aB)+12)=uint8(cl)
goto h
al:aI=aG
an:aJ=aI+1
if uint32(aJ)<=124{goto ao
}
W=0
ap:aK=K+W<<2
co= *_i32(a,uint32(aK))
if co!=0{aI=W
goto an
}
aL=aK
goto am
ao:W=aJ
goto ap
M: *_i32(a,uint32(aa)+44)=j
goto r
N:L= *_i32(a,uint32(w)+20)
cu= *_i32(a,uint32(L)+144)
*_i32(a,uint32(L)+144)=w
*_i32(a,uint32(w)+16)=cu
cv= *_i32(a,uint32(L)+128)
*_i32(a,uint32(L)+128)=cv-1
goto p
O:aO=Fn23219(m,l1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if aO!=0{h=aO
goto b
}
if l2!=1{goto s
}
h=0
goto b
P:cD= *_i32(a,uint32(c)+72)
aV=cD
goto S
Q:aU=100
goto R
T:Fn23212(m,c)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
h=aW
goto b
U:aX= *_i32(a,uint32(c)+56)
ae= *_i32(a,uint32(aX))
aY=8
if x==int32(uint32((ae^base.I32_rotr(ae,int32(16)))&-16711936)>>(uint(aY)%32))^base.I32_rotr(ae,aY){a0=8
*_i32(a,uint32(aX))=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(a0)%32))^base.I32_rotr(f,a0)
l=ad
goto c
}
*_i32(a,uint32(d)+8)=9116851
*_i32(a,uint32(d)+4)=77111
*_i32(a,uint32(d))=8713303
aZ=11
Fn22847(m,aZ,9158234,d)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
l=aZ
goto c
V:a1=Fn23221(m,c)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if a1!=0{l=a1
goto c
}
goto W
g:ba=ah+1
if af!=ba{ag=ag+2
ah=ba
goto Y
}
goto ab
aq: *_u8(a,uint32(B-1))=uint8(f)
c2=int32(uint32(f)>>16)
*_u8(a,uint32(B-3))=uint8(c2)
c3=int32(uint32(f)>>24)
*_u8(a,uint32(a5))=uint8(c3)
c4=int32(uint32(f)>>8)
*_u8(a,uint32(B-2))=uint8(c4)
l=O
goto c
Z:cQ= *_i32(a,uint32(c)+80)
m.T0[cQ].(func(*base.Module,int32,int32,int32))(m,c,P,d+72)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(d)+84)
cT=int32(*_u16(a,uint32(d)+88))
if uint32(cS)<=uint32(cT){goto g
}
cU=int32(*_u16(a,uint32(d)+90))
B=P+cU
cV= *_i32(a,uint32(c)+56)
cW= *_i32(a,uint32(c)+52)
cX= *_i32(a,uint32(cW)+40)
if uint32(cV+cX)<uint32(B){goto ar
}
a5=B-4
ai= *_i32(a,uint32(a5))
a6=8
if x==int32(uint32((ai^base.I32_rotr(ai,int32(16)))&-16711936)>>(uint(a6)%32))^base.I32_rotr(ai,a6){goto aq
}
goto g
ar: *_i32(a,uint32(d)+40)=9116851
*_i32(a,uint32(d)+36)=77130
*_i32(a,uint32(d)+32)=8713303
a4=11
Fn22847(m,a4,9158234,d+32)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
l=a4
goto c
aa: *_i32(a,uint32(d)+56)=9116851
*_i32(a,uint32(d)+52)=77139
*_i32(a,uint32(d)+48)=8713303
a7=11
Fn22847(m,a7,9158234,d+48)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
l=a7
goto c
as:bf=8
*_i32(a,uint32(bc)+8)=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(bf)%32))^base.I32_rotr(f,bf)
l=O
goto c
ac:c5= *_i32(a,uint32(c)+56)
c6=int32(*_u8(a,uint32(c)+9))
bc=c5+c6
ak= *_i32(a,uint32(bc)+8)
bd=8
if int32(uint32((ak^base.I32_rotr(ak,int32(16)))&-16711936)>>(uint(bd)%32))^base.I32_rotr(ak,bd)==x{goto as
}
goto t
goto t
}
func Fn23862(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,bt,bu,bv,b,bw,c,aJ,u,aK,aL,bx,by,bz,bA,v int32
var w,aM,aN,bB,bC,bD,bE,k,aO,x,aP,aQ,bF,bG,bH,bI int32
var f,y,aR,aS,bJ,bK,bL,bM,z,h,ak,bN,bO,aT,A,bP int32
var bQ,bR,bS,bT,aU,G,aV,H,aW,al,bU,bV,am,bW,bX,an int32
var aX,ao,bY,bZ,aY,b0,aZ,a0,b1,I,e,a1,a2,b2,a3,b3 int32
var b4,b5,b6,b7,b8,a4,b9,ca,ap,l,n,J,K,aq,a5,L int32
var cb,ar,N,cc,B,a6,cd,a7,ce,cf,C,D,a8,as,O,at int32
var a9,cg,ch,ci,cj,P,Q,ck,cl,cm,au,R,cn,S,ba,co int32
var cp,cq,bb,av,aw,T,cr,ax,U,cs,V,bc,ct,cu,cv,bd int32
var cw,cx,W,X,Y,ay,be,cy,cz,cA,Z,cB,cC,cD,az,aa int32
var cE,ab,bf,cF,cG,cH,bg,cI,cJ,bh,cK,cL,ac,ad,aA,ae int32
var bi,aB,E,o,p,af,ag,aC,bj,ah,cM,aD,ai,cN,F,bk int32
var cO,bl,cP,cQ,cR,q,r,s,bm,aE,aF,bn,cS,cT,g,cU int32
var cV,cW,cX,cY,cZ,c0,c1,bo,aG,c2,t,c3,c4,bp,d,bq int32
var c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk int32
var dl int32
var br,dm,dn,i,aH,bs,aj,do int64
var aI float64
_,_,_,_,_,_=bS,b7,ch,cw,dg,di
j=0
br=0
bt=m.G0
bu=m.G4
if bt-bu<65536{goto B
}
bv=m.G0
b=bv-368
m.G0=b
bw= *_i32(a,uint32(l0))
c= *_i32(a,uint32(bw)+20)
aJ=0
u= *_i32(a,uint32(l2))
if u==aJ{v=aJ
goto l
}
aK=int32(*_u16(a,uint32(u)+16))
aL=514
if aK&aL!=aL{goto t
}
bx=int32(*_u8(a,uint32(u)+18))
if bx!=1{goto t
}
by= *_i32(a,uint32(u)+8)
v=by
l:w= *_i32(a,uint32(l2)+12)
if w==0{k=j
goto m
}
aM=int32(*_u16(a,uint32(w)+16))
aN=514
if aM&aN!=aN{goto u
}
bB=int32(*_u8(a,uint32(w)+18))
if bB!=1{goto u
}
bC= *_i32(a,uint32(w)+8)
k=bC
m:aO=0
x= *_i32(a,uint32(l2)+16)
if x==aO{f=aO
goto n
}
aP=int32(*_u16(a,uint32(x)+16))
aQ=514
if aP&aQ!=aQ{goto v
}
bF=int32(*_u8(a,uint32(x)+18))
if bF!=1{goto v
}
bG= *_i32(a,uint32(x)+8)
f=bG
n:y= *_i32(a,uint32(l2)+20)
if y==0{z=j
goto o
}
aR=int32(*_u16(a,uint32(y)+16))
aS=514
if aR&aS!=aS{goto w
}
bJ=int32(*_u8(a,uint32(y)+18))
if bJ!=1{goto w
}
bK= *_i32(a,uint32(y)+8)
z=bK
o:h= *_i32(a,uint32(l2)+24)
ak=int32(*_u16(a,uint32(h)+16))
if ak&36!=0{goto C
}
if ak&8!=0{goto D
}
if ak&18==0{i=br
goto c
}
bN= *_i32(a,uint32(h)+8)
if bN==0{i=br
goto c
}
bO=m.G0
aT=16
A=bO-aT
m.G0=A
*_i64(a,uint32(A)+8)=0
bP= *_i32(a,uint32(h)+8)
bQ= *_i32(a,uint32(h)+12)
bR=int32(*_u8(a,uint32(h)+18))
bS=Fn23037(m,bP,A+8,bQ,bR)
a=m.M
dn= *_i64(a,uint32(A)+8)
m.G0=A+aT
i=dn
c:if k==0{goto h
}
if f==0{goto h
}
if z==0{goto h
}
bT= *_i32(a,uint32(c)+364)
aU=0
*_i32(a,uint32(c)+364)=aU
G= *_i32(a,uint32(c)+20)
if G<=aU{goto p
}
aV= *_i32(a,uint32(c)+16)
if G!=1{goto E
}
aX=j
F:ao= *_i32(a,uint32(aV+aX<<4)+4)
if ao==0{goto p
}
bY= *_i32(a,uint32(ao)+4)
bZ= *_i32(a,uint32(ao))
*_i32(a,uint32(bY)+4)=bZ
p:aY=0
*_i32(a,uint32(b)+80)=aY
aH=0
*_i64(a,uint32(b)+72)=aH
*_i64(a,uint32(b)+64)=aH
b0=Fn23050(m,c,f,v)
a=m.M
*_i64(a,uint32(b)+48)=aH
*_i32(a,uint32(b)+76)=b0
*_i32(a,uint32(b)+56)=aY
*_i32(a,uint32(b)+44)=15683
*_i32(a,uint32(b)+40)=15684
*_i32(a,uint32(b)+60)=b- -64
aZ=b+84
*_i32(a,uint32(b)+36)=aZ
a0=Fn23854(m,aZ,v,c,k,base.I32_wrap_i64(i))
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if a0!=0{g=a0
goto i
}
bs= *_i64(a,uint32(c)+32)
I=base.I32_wrap_i64(bs)&67108864
e= *_i32(a,uint32(b)+332)
if e!=0{goto G
}
av= *_i32(a,uint32(b)+336)
if av!=0{goto H
}
W= *_i32(a,uint32(b)+340)
X= *_i32(a,uint32(W)+4)
if X==0{goto d
}
Y=0
I:ay=int32(*_u8(a,uint32(Y+X)))
be=int32(*_u8(a,uint32(Y+f)))
if ay==be{goto J
}
cC=int32(*_u8(a,uint32(ay)+uint32(_consts[110])))
cD=int32(*_u8(a,uint32(be)+uint32(_consts[110])))
if cC!=cD{goto d
}
K:Y=Y+1
goto I
B:base.Wasm_trap_unreachable()
for{}
t:if aK&1!=0{v=0
goto l
}
bz=Fn22866(m,u,1)
a=m.M
bA=m.ExcPending
if bA==0{v=bz
goto l
}
a:return
u:if aM&1!=0{k=j
goto m
}
bD=Fn22866(m,w,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
k=bD
goto m
v:if aP&1!=0{f=0
goto n
}
bH=Fn22866(m,x,1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
f=bH
goto n
w:if aR&1!=0{z=j
goto o
}
bL=Fn22866(m,y,1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
z=bL
goto o
C:dm= *_i64(a,uint32(h))
i=dm
goto c
D:aI= *_f64(a,uint32(h))
if base.F64_lt(aI,float64(-9.223372036854775e+18))!=0{goto L
}
if base.F64_gt(aI,float64(9.223372036854775e+18))!=0{goto M
}
i=base.I64_trunc_sat_f64_s(aI)
goto c
L:i=int64(-9223372036854775807-1)
goto c
M:i=9223372036854775807
goto c
h:m.G0=b+368
return
E:H=aV+20
aW=j
N:al= *_i32(a,uint32(H-16))
if al!=0{goto O
}
P:am= *_i32(a,uint32(H))
if am!=0{goto Q
}
R:an=aW+2
if G&2147483646!=an{H=H+32
aW=an
goto N
}
if G&1==0{goto p
}
aX=an
goto F
O:bU= *_i32(a,uint32(al)+4)
bV= *_i32(a,uint32(al))
*_i32(a,uint32(bU)+4)=bV
goto P
Q:bW= *_i32(a,uint32(am)+4)
bX= *_i32(a,uint32(am))
*_i32(a,uint32(bW)+4)=bX
goto R
i:switch g{case 0:goto j
case 1:goto S
default:}
T:cW= *_i32(a,uint32(b)+88)
if cW!=0{goto U
}
*_i32(a,uint32(l0)+20)=g
c0= *_i32(a,uint32(l0))
c1=int32(*_u8(a,uint32(c0)+16))
if c1&1==0{goto j
}
switch g-100{case 0:goto V
case 1:goto W
default:}
if g==516{t=9269090
goto e
}
bo=8646069
aG=g&255
if 28<uint32(aG){t=bo
goto e
}
if int32(1)<<(uint(aG)%32)&21037060!=0{t=bo
goto e
}
c2= *_i32(a,uint32(aG<<2)+uint32(_consts[120]))
t=c2
e:Fn22991(m,l0,t,-1,1,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
j:Fn23861(m,b+84)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
bp= *_i32(a,uint32(b)+64)
if bp!=0{goto X
}
Y: *_i32(a,uint32(c)+364)=bT
goto h
b:cS=Fn23859(m,l0,b- -64,k,z,1)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
g=cS
goto i
G:a1=int32(*_u8(a,uint32(e)+43))
if a1==2{goto Z
}
if bs&67125248==67108864{goto k
}
if a1==1{goto k
}
a4= *_i32(a,uint32(e)+48)
if a4==0{goto k
}
b9= *_i32(a,uint32(b)+64)
ca= *_i32(a,uint32(b)+68)
ap=a4
l=b9
n=ca
aa:J= *_i32(a,uint32(ap)+8)
if J==0{C=l
D=n
goto f
}
K=0
ab:aq=int32(*_u8(a,uint32(K+J)))
a5=int32(*_u8(a,uint32(K+f)))
if aq==a5{goto ac
}
ce=int32(*_u8(a,uint32(aq)+uint32(_consts[110])))
cf=int32(*_u8(a,uint32(a5)+uint32(_consts[110])))
if ce!=cf{C=l
D=n
goto f
}
ad:K=K+1
goto ab
ae:bb= *_i32(a,uint32(b)+96)
if bb!=0{g=bb
goto i
}
goto b
Z:if I!=0{goto b
}
a2= *_i32(a,uint32(e)+44)
aj=0
*_i64(a,uint32(b)+28)=aj
*_i64(a,uint32(b)+20)=aj
*_i64(a,uint32(b)+12)=aj
*_i64(a,uint32(b)+4)=aj
b2= *_i32(a,uint32(a2)+4)
*_i32(a,uint32(a2)+4)=b2& -2097153
a3=b+84
*_i32(a,uint32(b))=a3
b3= *_i32(a,uint32(e)+44)
Fn23517(m,a3,b3,b)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+124)
if b5!=0{goto ae
}
b6= *_i32(a,uint32(e)+44)
b7=Fn23505(m,b+36,b6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto b
k:as= *_i32(a,uint32(e))
if as==0{goto b
}
O=0
af:at=int32(*_u8(a,uint32(O+f)))
a9=int32(*_u8(a,uint32(O+as)))
if at==a9{goto ag
}
cl=int32(*_u8(a,uint32(at)+uint32(_consts[110])))
cm=int32(*_u8(a,uint32(a9)+uint32(_consts[110])))
if cl!=cm{goto b
}
ah:O=O+1
goto af
f:a8= *_i32(a,uint32(ap)+4)
if a8!=0{ap=a8
l=C
n=D
goto aa
}
goto k
ac:if aq!=0{goto ad
}
L= *_i32(a,uint32(b)+364)
if L==0{C=l
D=n
goto f
}
cb= *_i32(a,uint32(L))
if J!=cb{goto ai
}
B=L
a6=b+364
aj:cd= *_i32(a,uint32(B)+12)
*_i32(a,uint32(a6))=cd
*_i32(a,uint32(B)+12)=l
*_i32(a,uint32(b)+64)=B
a7=n+1
*_i32(a,uint32(b)+68)=a7
C=B
D=a7
goto f
ai:ar=L
ak:N= *_i32(a,uint32(ar)+12)
if N==0{C=l
D=n
goto f
}
cc= *_i32(a,uint32(N))
if cc!=J{ar=N
goto ak
}
B=N
a6=ar+12
goto aj
x:co= *_i32(a,uint32(S)+12)
*_i32(a,uint32(ba))=co
cp= *_i32(a,uint32(b)+64)
*_i32(a,uint32(S)+12)=cp
*_i32(a,uint32(b)+64)=S
cq= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=cq+1
goto b
al:au=Q
am:R= *_i32(a,uint32(au)+12)
if R==0{goto b
}
cn= *_i32(a,uint32(R))
if cn!=P{au=R
goto am
}
S=R
ba=au+12
goto x
ag:if at!=0{goto ah
}
*_i32(a,uint32(b)+76)=e
if I==0{goto an
}
P=as
ao:if P==0{goto b
}
Q= *_i32(a,uint32(b)+364)
if Q==0{goto b
}
ck= *_i32(a,uint32(Q))
if ck!=P{goto al
}
S=Q
ba=b+364
goto x
an:cg= *_i32(a,uint32(e)+16)
ch=Fn23522(m,b+36,cg)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(e))
P=cj
goto ao
H:aw= *_i32(a,uint32(av))
if aw==0{goto q
}
T= *_i32(a,uint32(b)+364)
if T==0{goto q
}
cr= *_i32(a,uint32(T))
if aw==cr{goto ap
}
ax=T
aq:U= *_i32(a,uint32(ax)+12)
if U==0{goto q
}
cs= *_i32(a,uint32(U))
if cs!=aw{ax=U
goto aq
}
V=U
bc=ax+12
ar:ct= *_i32(a,uint32(V)+12)
*_i32(a,uint32(bc))=ct
cu= *_i32(a,uint32(b)+64)
*_i32(a,uint32(V)+12)=cu
*_i32(a,uint32(b)+64)=V
cv= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=cv+1
q:if I!=0{goto b
}
bd= *_i32(a,uint32(av)+36)
if bd==0{goto b
}
cw=Fn23462(m,b+36,bd)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto b
ap:V=T
bc=b+364
goto ar
d:if I!=0{goto b
}
bg=Fn23857(m,b+84)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if bg!=0{g=bg
goto i
}
Fn23858(m,b+36,W)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
bh= *_i32(a,uint32(W)+28)
if bh==0{goto b
}
cK= *_i32(a,uint32(b)+64)
cL= *_i32(a,uint32(b)+68)
ac=cK
ad=cL
aA=bh
as:ae= *_i32(a,uint32(aA)+12)
if ae==0{aE=ac
aF=ad
goto r
}
bi= *_i32(a,uint32(ae))
if bi<=0{aE=ac
aF=ad
goto r
}
aB=0
E=bi
o=ac
p=ad
at:af= *_i32(a,uint32(ae+8+aB*48))
if af==0{q=E
r=o
s=p
goto g
}
ag=0
au:aC=int32(*_u8(a,uint32(ag+af)))
bj=int32(*_u8(a,uint32(ag+f)))
if aC==bj{goto av
}
cQ=int32(*_u8(a,uint32(aC)+uint32(_consts[110])))
cR=int32(*_u8(a,uint32(bj)+uint32(_consts[110])))
if cQ!=cR{q=E
r=o
s=p
goto g
}
aw:ag=ag+1
goto au
y:cF= *_i32(a,uint32(ab)+12)
*_i32(a,uint32(bf))=cF
cG= *_i32(a,uint32(b)+64)
*_i32(a,uint32(ab)+12)=cG
*_i32(a,uint32(b)+64)=ab
cH= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=cH+1
goto d
ax:az=Z
ay:aa= *_i32(a,uint32(az)+12)
if aa==0{goto d
}
cE= *_i32(a,uint32(aa))
if cE!=X{az=aa
goto ay
}
ab=aa
bf=az+12
goto y
J:if ay!=0{goto K
}
cy= *_i32(a,uint32(b)+76)
cz= *_i32(a,uint32(cy)+60)
cA= *_i32(a,uint32(W)+24)
if cz!=cA{goto d
}
Z= *_i32(a,uint32(b)+364)
if Z==0{goto d
}
cB= *_i32(a,uint32(Z))
if cB!=X{goto ax
}
ab=Z
bf=b+364
goto y
r:bn= *_i32(a,uint32(aA)+36)
if bn!=0{ac=aE
ad=aF
aA=bn
goto as
}
goto b
az:aE=r
aF=s
goto r
g:bm=aB+1
if bm<q{aB=bm
E=q
o=r
p=s
goto at
}
goto az
av:if aC!=0{goto aw
}
ah= *_i32(a,uint32(b)+364)
if ah==0{q=E
r=o
s=p
goto g
}
cM= *_i32(a,uint32(ah))
if af!=cM{goto aA
}
F=ah
bk=b+364
aB:cO= *_i32(a,uint32(F)+12)
*_i32(a,uint32(bk))=cO
*_i32(a,uint32(F)+12)=o
bl=p+1
*_i32(a,uint32(b)+68)=bl
*_i32(a,uint32(b)+64)=F
cP= *_i32(a,uint32(ae))
q=cP
r=F
s=bl
goto g
aA:aD=ah
aC:ai= *_i32(a,uint32(aD)+12)
if ai==0{q=E
r=o
s=p
goto g
}
cN= *_i32(a,uint32(ai))
if cN!=af{aD=ai
goto aC
}
F=ai
bk=aD+12
goto aB
S:do= *_i64(a,uint32(c)+32)
if do&268435457!=1{goto T
}
cU= *_i32(a,uint32(l2)+12)
Fn23002(m,l0,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto j
U:cX= *_i32(a,uint32(l2)+4)
cY= *_i32(a,uint32(l2)+8)
Fn23860(m,l0,9844351,cX,cY,b+84)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto j
W:t=8953956
goto e
V:t=8953370
goto e
X:d=bp
aD:bq= *_i32(a,uint32(d)+12)
if c==0{goto z
}
c5= *_i32(a,uint32(c)+356)
if uint32(c5)<=uint32(d){goto A
}
c6= *_i32(a,uint32(c)+348)
if uint32(c6)<=uint32(d){goto aE
}
c8= *_i32(a,uint32(c)+352)
if uint32(d)<uint32(c8){goto A
}
c9= *_i32(a,uint32(c)+336)
*_i32(a,uint32(d))=c9
*_i32(a,uint32(c)+336)=d
s:if bq!=0{d=bq
goto aD
}
goto Y
z:dc= *(*int32)(unsafe.Add(a,_consts[121]))
if dc!=0{goto aF
}
aG:dk= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[dk].(func(*base.Module,int32))(m,d)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto s
A:da= *_i32(a,uint32(c)+528)
if da==0{goto z
}
Fn22852(m,c,d)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto s
aE:c7= *_i32(a,uint32(c)+344)
*_i32(a,uint32(d))=c7
*_i32(a,uint32(c)+344)=d
goto s
aF:dd= *(*int32)(unsafe.Add(a,_consts[123]))
de=m.T0[dd].(func(*base.Module,int32)int32)(m,d)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg=28166848
dh= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=dh-de
di=28166884
dj= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=dj-1
goto aG
}
func Fn24005(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,c4,c5,c6,b,af,i,aB,bm,ag,c7,c8,c9,ah,da,db int32
var dc,D,bn,dd,o,N,de,E,ai,y,O,bo,df,bp,bq,dg int32
var dh,br,bs,di,dj,bt,dk,bu,aC,d,bv,dl,dm,dn,P,Q int32
var aD,aj,do,aE,aF,dp,dq,bw,bx,F,aG,ak,by,dr,bz,bA int32
var ds,dt,du,bB,al,bC,bD,aH,aI,bE,dv,aJ,bF,aK,t,dw int32
var dx,dy,dz,dA,dB,dC,dD,bG,aL,am,an,ao,G,R,aM,S int32
var ap,bH,dE,T,bI,dF,dG,bJ,dH,bK,bL,dI,dJ,dK,dL,dM int32
var H,l,bM,bN,dN,dO,bO,dP,aN,aq,e,dQ,dR,dS,U,V int32
var aO,ar,dT,aP,aQ,dU,dV,bP,bQ,I,aR,as,bR,dW,bS,bT int32
var dX,dY,dZ,bU,at,bV,bW,aS,aT,bX,d0,aU,bY,aV,u,d1 int32
var d2,d3,d4,d5,d6,d7,d8,bZ,aW,b0,b1,b2,aX,b3,au,d9 int32
var ea,eb,b4,b5,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,f int32
var en,eo,ep,av,eq,er,aY,aw,es,aZ,et,a0,a1,a2,a3,b6 int32
var b7,eu,b8,b9,ev,W,ca,ew,cb,cc,cd,ex,ey,ez,ce,eA int32
var cf,eB,eC,eD,J,eE,cg,X,a4,a5,a6,a7,ch,eF,eG,ci int32
var cj,eH,eI,ck,eJ,eK,cl,eL,cm,eM,cn,co,v,cp,eN,cq int32
var cr,eO,K,cs,eP,ct,cu,cv,eQ,eR,eS,cw,eT,eU,eV,eW int32
var cx,eX,cy,eY,eZ,e0,e1,e2,a8,a9,e3,e4,e5,e6,cz,ba int32
var cA,bb,w,n,bc,x,cB,e7,bd,cC,e8,e9,ax,fa,be,cD int32
var fb,fc,cE,fd,cF,bf,z,L,A,cG,ay,cH,az,cI,p,q int32
var bg,r,cJ,fe,Y,cK,ff,fg,fh,cL,cM,cN,cO,fi,fj,cP int32
var cQ,cR,bh,aA,fk,bi,cS,fl,fm,cT,fn,cU,bj,B,Z,aa int32
var C,cV,j,k,cW,fo,g int32
var cX,cY,cZ,fp,fq,fr,c,ab,bk,c0,c1,fs,ac,s,bl,c2 int64
var ft,fu,ad,c3,fv,ae int64
_,_=eh,ej
h=0
c4=m.G0
c5=m.G4
if c4-c5<65536{goto x
}
c6=m.G0
b=c6-32
m.G0=b
af= *_i32(a,uint32(l0))
i= *_i32(a,uint32(af)+12)
aB= *_i32(a,uint32(i)+16)
bm= *_i32(a,uint32(l0)+24)
if bm==3{goto y
}
if l2==aB{goto z
}
if aB+1==l2{goto A
}
eJ= *_i32(a,uint32(l1))
eK=int32(*_u16(a,uint32(eJ)+16))
cl=1025
if eK&cl==cl{g=h
goto b
}
eL= *_i32(a,uint32(i)+36)
if eL==1{g=h
goto b
}
*_i32(a,uint32(i)+160)=af+8
cm=Fn24007(m,l0,1)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if cm!=0{a8=cm
goto k
}
cn=l2+1
co=24564760
v= *_i32(a,uint32(l0)+48)
if v==0{K=co
goto l
}
cp= *_i32(a,uint32(v)+120)
if cp==0{goto m
}
eN=int32(*_u16(a,uint32(v)+144))
if uint32(eN)<=uint32(cn){goto m
}
K=cp+cn*40
l:cs=int32(*_u16(a,uint32(K)+16))
if cs&8192!=0{goto B
}
C:if v!=0{goto D
}
E:eT= *_i32(a,uint32(i)+64)
if eT==0{goto h
}
eU= *_i32(a,uint32(i)+36)
if eU!=2{goto h
}
eV=Fn23991(m,i,K)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV==0{goto h
}
cx=0
*_i32(a,uint32(b)+28)=cx
*_i32(a,uint32(b)+24)=cx
eX= *_i32(a,uint32(l0)+48)
cy=Fn24008(m,i,eX,l2,b+28,b+24)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if cy==0{goto F
}
G: *_i64(a,uint32(i)+100)=0
a8=cy
k: *_i32(a,uint32(i)+160)=0
g=a8
b:m.G0=b+32
return g
x:base.Wasm_trap_unreachable()
for{}
y:if l2!=aB{g=h
goto b
}
cX= *_i64(a,uint32(l0)+64)
ag= *_i32(a,uint32(l1))
c7=int32(*_u8(a,uint32(ag)+17))
if c7&144==0{c9=4
*_u16(a,uint32(ag)+16)=uint16(c9)
*_i64(a,uint32(ag))=cX
g=h
goto b
}
Fn22916(m,ag,cX)
a=m.M
c8=m.ExcPending
if c8==0{g=h
goto b
}
a:return 0
z:cY= *_i64(a,uint32(l0)+16)
ah= *_i32(a,uint32(l1))
da=int32(*_u8(a,uint32(ah)+17))
if da&144==0{dc=4
*_u16(a,uint32(ah)+16)=uint16(dc)
*_i64(a,uint32(ah))=cY
g=h
goto b
}
Fn22916(m,ah,cY)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
g=h
goto b
c:cW=0
Fn22991(m,l1,k,j,cW,15565)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
g=cW
goto b
n:if cI==0{j=ay
k=az
goto c
}
if o<=0{j=ay
k=az
goto c
}
p=ay
q=cH
bg=0
r=az
H:cJ= *_i32(a,uint32(l0)+52)
fe= *_i32(a,uint32(cJ)+20)
Y= *_i32(a,uint32(fe+bg<<2))
cK= *_i32(a,uint32(Y))
ff= *_i32(a,uint32(cK)+4)
if ff!=0{goto I
}
c3= *_i64(a,uint32(cK)+24)
fg= *_i32(a,uint32(cJ)+8)
fv= *_i64(a,uint32(fg)+24)
if c3!=fv{goto J
}
fh= *_i32(a,uint32(Y)+8)
if fh<=0{goto K
}
cL= *_i32(a,uint32(Y)+40)
if cL!=0{goto L
}
cP= *_i32(a,uint32(Y)+36)
cQ=cP+12
cR=cP+8
bh=0
M:aA= *_i32(a,uint32(cQ))
if aA==0{B=p
Z=q
aa=bh
C=r
goto e
}
fk= *_i32(a,uint32(cR))
bi=p+aA
if uint32(bi)<=uint32(q){goto N
}
if q!=0{goto O
}
cS=64
P:ae=base.I64_extend_i32_s(cS)
Q:if uint64(ae)<uint64(base.I64_extend_i32_u(bi)){ae=ae<<1
goto Q
}
fl=Fn22857(m)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if fl!=0{j=p
k=r
goto c
}
cT=Fn22861(m,r,ae)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if cT==0{j=p
k=r
goto c
}
cU=base.I32_wrap_i64(ae)
bj=cT
R:if aA!=0{goto S
}
T:B=bi
Z=cU
aa=bh
C=bj
e:if aa!=0{j=B
k=C
goto c
}
cV=bg+1
if cV<o{p=B
q=Z
bg=cV
r=C
goto H
}
j=B
k=C
goto c
o:if o<=0{j=ba
k=bb
goto c
}
w=ba
n=cA
bc=0
x=bb
U:cB= *_i32(a,uint32(l0)+52)
e7= *_i32(a,uint32(cB)+20)
bd= *_i32(a,uint32(e7+bc<<2))
cC= *_i32(a,uint32(bd))
e8= *_i32(a,uint32(cC)+4)
if e8!=0{z=w
L=n
A=x
goto d
}
ft= *_i64(a,uint32(cC)+24)
e9= *_i32(a,uint32(cB)+8)
fu= *_i64(a,uint32(e9)+24)
if ft!=fu{z=w
L=n
A=x
goto d
}
ax= *_i32(a,uint32(bd)+8)
if ax==0{z=w
L=n
A=x
goto d
}
fa= *_i32(a,uint32(bd)+4)
be=w+ax
if uint32(n)<uint32(be){goto V
}
cF=n
bf=x
W:if ax!=0{goto X
}
Y:z=be
L=cF
A=bf
d:cG=bc+1
if cG!=o{w=z
n=L
bc=cG
x=A
goto U
}
j=z
k=A
goto c
p: *_i32(a,uint32(l0)+96)=a9
e3= *_i32(a,uint32(l0)+84)
e4= *_i32(a,uint32(l0)+88)
e5= *_i32(a,uint32(a9)+12)
m.T0[e5].(func(*base.Module,int32,int32,int32,int32,int32))(m,24585268,l0,l1,e3,e4)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
cz=0
*_i32(a,uint32(l0)+96)=cz
g=cz
goto b
A:switch bm-1{case 0,3:case 1:goto Z
default:g=h
goto b
}
b2= *_i32(a,uint32(l0)+80)
if b2!=0{a9=b2
goto p
}
*_i32(a,uint32(b)+28)=0
aX= *_i32(a,uint32(l0)+72)
b3= *_i32(a,uint32(l0)+76)
if b3!=0{goto aa
}
ab:eE= *_i32(a,uint32(af)+24)
cg= *_i32(a,uint32(eE)+40)
if cg!=0{goto ac
}
ad: *_i32(a,uint32(b))=aX
eH=Fn22877(m,8624879,b)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
*_i32(a,uint32(af)+8)=eH
ck=1
ae: *_i32(a,uint32(l0)+80)=0
g=ck
goto b
Z:D=0
bn= *_i32(a,uint32(l0)+52)
if bn!=0{goto af
}
o=D
ag:N=0
de= *_i32(a,uint32(i)+68)
switch de{case 0:goto ah
default:j=N
k=D
goto c
case 2:goto ai
}
af:dd= *_i32(a,uint32(bn)+16)
o=dd
goto ag
aj:G=N
R=0
aM=h
S=D
ak:ap=1
bH= *_i32(a,uint32(l0)+52)
dE= *_i32(a,uint32(bH)+20)
T= *_i32(a,uint32(dE+aM<<2))
bI= *_i32(a,uint32(T))
dF= *_i32(a,uint32(bI)+4)
if dF!=0{H=ap
l=0
goto f
}
c1= *_i64(a,uint32(bI)+24)
dG= *_i32(a,uint32(bH)+8)
fs= *_i64(a,uint32(dG)+24)
if c1!=fs{H=ap
l=0
goto f
}
bJ=0
dH= *_i32(a,uint32(T)+8)
if dH<=bJ{H=ap
l=bJ
goto f
}
bK= *_i32(a,uint32(T)+40)
if bK!=0{goto al
}
dL= *_i32(a,uint32(T)+36)
dM= *_i32(a,uint32(dL)+12)
H=ap
l=dM
f:bM=G+9
if uint32(R)<uint32(bM){goto am
}
aN=R
aq=S
an:e=G+aq
if uint32(l)<=127{goto ao
}
if uint32(l)<=16383{goto ap
}
s=base.I64_extend_i32_s(l)
if uint64(s)<=72057594037927935{goto aq
}
*_u8(a,uint32(e)+8)=uint8(s)
aV=base.I32_wrap_i64(s)
u=128
d1=int32(uint32(aV)>>8)|u
*_u8(a,uint32(e)+7)=uint8(d1)
d2=int32(uint32(aV)>>15)|u
*_u8(a,uint32(e)+6)=uint8(d2)
d3=int32(uint32(aV)>>22)|u
*_u8(a,uint32(e)+5)=uint8(d3)
d4=base.I32_wrap_i64(int64(uint64(s)>>29))|u
*_u8(a,uint32(e)+4)=uint8(d4)
d5=base.I32_wrap_i64(int64(uint64(s)>>36))|u
*_u8(a,uint32(e)+3)=uint8(d5)
d6=base.I32_wrap_i64(int64(uint64(s)>>43))|u
*_u8(a,uint32(e)+2)=uint8(d6)
d7=base.I32_wrap_i64(int64(uint64(s)>>50))|u
*_u8(a,uint32(e)+1)=uint8(d7)
d8=base.I32_wrap_i64(int64(uint64(s)>>57))|u
*_u8(a,uint32(e))=uint8(d8)
bZ=9
ar:aW=bZ
q:b0=aW+G
b1=aM+1
if base.B2i32(b1<o-1)&H!=0{G=b0
R=aN
aM=b1
S=aq
goto ak
}
ay=b0
cH=aN
az=aq
cI=H
goto n
ah:if o<2{ba=N
cA=h
bb=D
goto o
}
E=N
ai=0
y=h
O=D
as:cZ=0
bo= *_i32(a,uint32(l0)+52)
df= *_i32(a,uint32(bo)+20)
bp= *_i32(a,uint32(df+ai<<2))
bq= *_i32(a,uint32(bp))
dg= *_i32(a,uint32(bq)+4)
if dg!=0{c=cZ
goto r
}
fp= *_i64(a,uint32(bq)+24)
dh= *_i32(a,uint32(bo)+8)
fq= *_i64(a,uint32(dh)+24)
if fp!=fq{c=cZ
goto r
}
fr=int64(*_i32(a,uint32(bp)+8))
c=fr
r:br=E+9
if uint32(y)<uint32(br){goto at
}
bu=y
aC=O
au:d=E+aC
if uint64(c)<=127{goto av
}
if uint64(c)<=16383{goto aw
}
if uint64(c)<=72057594037927935{goto ax
}
*_u8(a,uint32(d)+8)=uint8(c)
aK=base.I32_wrap_i64(c)
t=128
dw=int32(uint32(aK)>>8)|t
*_u8(a,uint32(d)+7)=uint8(dw)
dx=int32(uint32(aK)>>15)|t
*_u8(a,uint32(d)+6)=uint8(dx)
dy=int32(uint32(aK)>>22)|t
*_u8(a,uint32(d)+5)=uint8(dy)
dz=base.I32_wrap_i64(int64(uint64(c)>>29))|t
*_u8(a,uint32(d)+4)=uint8(dz)
dA=base.I32_wrap_i64(int64(uint64(c)>>36))|t
*_u8(a,uint32(d)+3)=uint8(dA)
dB=base.I32_wrap_i64(int64(uint64(c)>>43))|t
*_u8(a,uint32(d)+2)=uint8(dB)
dC=base.I32_wrap_i64(int64(uint64(c)>>50))|t
*_u8(a,uint32(d)+1)=uint8(dC)
dD=base.I32_wrap_i64(int64(uint64(c)>>57))|t
*_u8(a,uint32(d))=uint8(dD)
bG=9
ay:aL=bG
s:am=aL+E
an=bu
ao=aC
t:if ai!=o-2{E=am
ai=ai+1
y=an
O=ao
goto as
}
ba=am
cA=an
bb=ao
goto o
ai:if 2<=o{goto aj
}
ay=N
cH=0
az=D
cI=1
goto n
at:if y!=0{goto az
}
bs=64
aA:ab=base.I64_extend_i32_s(bs)
aB:if uint64(ab)<uint64(base.I64_extend_i32_u(br)){ab=ab<<1
goto aB
}
di=Fn22857(m)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di!=0{am=E
an=y
ao=O
goto t
}
bt=Fn22861(m,O,ab)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if bt==0{am=E
an=y
ao=O
goto t
}
bu=base.I32_wrap_i64(ab)
aC=bt
goto au
az:bs=y
goto aA
av: *_u8(a,uint32(d))=uint8(c)
aL=1
goto s
aw:bv=base.I32_wrap_i64(c)
dl=bv&127
*_u8(a,uint32(d)+1)=uint8(dl)
dm=int32(uint32(bv)>>7)|128
*_u8(a,uint32(d))=uint8(dm)
aL=2
goto s
ax:dn=m.G0
P=dn-16
bk=c
Q=1
aD=P+3
aj=0
aC:do=base.I32_wrap_i64(bk)|128
*_u8(a,uint32(aj+(P+6)))=uint8(do)
aE=1
aF=aj+aE
c0=int64(uint64(bk)>>7)
if c0!=0{bk=c0
Q=Q+aE
aD=aD+aE
aj=aF
goto aC
}
dp=int32(*_u8(a,uint32(P)+6))
dq=dp&127
*_u8(a,uint32(P)+6)=uint8(dq)
bw=Q&3
bx=0
if 4<=uint32(Q){goto aD
}
bC=aj
bD=bx
aE:aH=d+bD
aI=P+6+bC
bE=bw
aF:dv=int32(*_u8(a,uint32(aI)))
*_u8(a,uint32(aH))=uint8(dv)
aJ=1
bF=bE-aJ
if bF!=0{aH=aH+aJ
aI=aI-aJ
bE=bF
goto aF
}
aG:bG=aF
goto ay
aD:F=aD
aG=bx
aH:ak=d+aG
by=3
dr=int32(*_u8(a,uint32(F+by)))
*_u8(a,uint32(ak))=uint8(dr)
bz=1
bA=2
ds=int32(*_u8(a,uint32(F+bA)))
*_u8(a,uint32(ak+bz))=uint8(ds)
dt=int32(*_u8(a,uint32(F+bz)))
*_u8(a,uint32(ak+bA))=uint8(dt)
du=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(ak+by))=uint8(du)
bB=4
al=aG+bB
if Q&-4!=al{F=F-bB
aG=al
goto aH
}
if bw==0{goto aG
}
bC=al^ -1+aF
bD=al
goto aE
al:bL=24
dI=Fn24006(m,T+20,c1,bK+bL,b+28,b+bL)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK= *_i32(a,uint32(b)+24)
H=base.B2i32(dI==0)
l=dK
goto f
am:if R!=0{goto aI
}
bN=64
aJ:ac=base.I64_extend_i32_s(bN)
aK:if uint64(ac)<uint64(base.I64_extend_i32_u(bM)){ac=ac<<1
goto aK
}
dN=Fn22857(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{j=G
k=S
goto c
}
bO=Fn22861(m,S,ac)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if bO==0{j=G
k=S
goto c
}
aN=base.I32_wrap_i64(ac)
aq=bO
goto an
aI:bN=R
goto aJ
ao: *_u8(a,uint32(e))=uint8(l)
aW=1
goto q
ap:dQ=l&127
*_u8(a,uint32(e)+1)=uint8(dQ)
dR=int32(uint32(l)>>7)|128
*_u8(a,uint32(e))=uint8(dR)
aW=2
goto q
aq:dS=m.G0
U=dS-16
bl=s
V=1
aO=U+3
ar=0
aL:dT=base.I32_wrap_i64(bl)|128
*_u8(a,uint32(ar+(U+6)))=uint8(dT)
aP=1
aQ=ar+aP
c2=int64(uint64(bl)>>7)
if c2!=0{bl=c2
V=V+aP
aO=aO+aP
ar=aQ
goto aL
}
dU=int32(*_u8(a,uint32(U)+6))
dV=dU&127
*_u8(a,uint32(U)+6)=uint8(dV)
bP=V&3
bQ=0
if 4<=uint32(V){goto aM
}
bV=ar
bW=bQ
aN:aS=e+bW
aT=U+6+bV
bX=bP
aO:d0=int32(*_u8(a,uint32(aT)))
*_u8(a,uint32(aS))=uint8(d0)
aU=1
bY=bX-aU
if bY!=0{aS=aS+aU
aT=aT-aU
bX=bY
goto aO
}
aP:bZ=aQ
goto ar
aM:I=aO
aR=bQ
aQ:as=e+aR
bR=3
dW=int32(*_u8(a,uint32(I+bR)))
*_u8(a,uint32(as))=uint8(dW)
bS=1
bT=2
dX=int32(*_u8(a,uint32(I+bT)))
*_u8(a,uint32(as+bS))=uint8(dX)
dY=int32(*_u8(a,uint32(I+bS)))
*_u8(a,uint32(as+bT))=uint8(dY)
dZ=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(as+bR))=uint8(dZ)
bU=4
at=aR+bU
if V&-4!=at{I=I-bU
aR=at
goto aQ
}
if bP==0{goto aP
}
bV=at^ -1+aQ
bW=at
goto aN
aa: *_i32(a,uint32(b)+16)=b3
au=Fn23994(m,b+28,8620084,b+16)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if au==0{goto aR
}
eb= *_i32(a,uint32(i))
b4=0
b5=Fn22900(m,eb,au,-1,129,b4,b+24,b4)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *(*int32)(unsafe.Add(a,_consts[121]))
if ed!=0{goto aS
}
aT:el= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[el].(func(*base.Module,int32))(m,au)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if b5!=0{J=b5
goto g
}
f= *_i32(a,uint32(b)+24)
en=Fn22901(m,f)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en==100{goto aU
}
eC=Fn22907(m,f)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
J=eC
g:if J!=0{ck=J
goto ae
}
goto ab
aR:ea= *_i32(a,uint32(b)+28)
J=ea
goto g
aS:ee= *(*int32)(unsafe.Add(a,_consts[123]))
ef=m.T0[ee].(func(*base.Module,int32)int32)(m,au)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh=28166848
ei= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=ei-ef
ej=28166884
ek= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=ek-1
goto aT
aU:if f!=0{goto aV
}
av=0
aW: *_i32(a,uint32(l0)+84)=av
eq=Fn22857(m)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq==0{goto aX
}
aY:if av==0{goto aZ
}
*_i32(a,uint32(l0)+88)=0
*_i32(a,uint32(l0)+92)=f
J=7
goto g
aV:ep=int32(*_u16(a,uint32(f)+144))
av=ep
goto aW
i: *_i32(a,uint32(l0)+88)=aZ
et= *_i32(a,uint32(l0)+84)
if 0<et{goto a0
}
a1: *_i32(a,uint32(l0)+92)=f
J=0
goto g
a2:if aY==0{aZ=aw
goto i
}
base.MemoryFill(m,aw,int32(0),aY)
aZ=aw
goto i
aX:aY=av<<2
aw=Fn22859(m,base.I64_extend_i32_u(aY))
a=m.M
es=m.ExcPending
if es!=0{goto a
}
if aw!=0{goto a2
}
goto aY
aZ:aZ=0
goto i
a0:a0=0
a1=a0
a2=a0
a3=a0
a3:b6=24564760
if f==0{W=b6
goto u
}
b7= *_i32(a,uint32(f)+120)
if b7==0{goto v
}
eu=int32(*_u16(a,uint32(f)+144))
if uint32(eu)<=uint32(a1){goto v
}
W=a3+b7
u:ca=int32(*_u16(a,uint32(W)+16))
if ca&8192!=0{goto a4
}
a5:if f!=0{goto a6
}
a7:eA= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(eA+a2))=W
cf=a1+1
eB= *_i32(a,uint32(l0)+84)
if cf<eB{a1=cf
a2=a2+4
a3=a3+40
goto a3
}
goto a1
v:b8= *_i32(a,uint32(f))
b9=25
*_i32(a,uint32(b8)+64)=b9
Fn22921(m,b8,b9)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
W=b6
goto u
a4:ew=ca&40959|16384
*_u16(a,uint32(W)+16)=uint16(ew)
goto a5
a6:cb= *_i32(a,uint32(f))
cc= *_i32(a,uint32(f)+36)
if cc==0{goto a8
}
a9:ey=Fn22912(m,cb,cc)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
ce=ey
ba: *_i32(a,uint32(f)+36)=ce
goto a7
a8:cd=0
ex=int32(*_u8(a,uint32(cb)+87))
if ex==cd{ce=cd
goto ba
}
goto a9
ac:X=cg
bb:a4= *_i32(a,uint32(X)+4)
if aX==0{goto bc
}
if a4==0{goto j
}
a5=a4
a6=aX
bd:a7=int32(*_u8(a,uint32(a6)))
ch=int32(*_u8(a,uint32(a5)))
if a7==ch{goto be
}
eF=int32(*_u8(a,uint32(a7)+uint32(_consts[110])))
eG=int32(*_u8(a,uint32(ch)+uint32(_consts[110])))
if eF!=eG{goto j
}
bf:ci=1
a5=a5+ci
a6=a6+ci
goto bd
j:cj= *_i32(a,uint32(X)+20)
if cj!=0{X=cj
goto bb
}
goto ad
w: *_i32(a,uint32(l0)+80)=X
a9=X
goto p
bc:if a4==0{goto w
}
goto j
be:if a7!=0{goto bf
}
goto w
m:cq= *_i32(a,uint32(v))
cr=25
*_i32(a,uint32(cq)+64)=cr
Fn22921(m,cq,cr)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
K=co
goto l
B:eP=cs&40959|16384
*_u16(a,uint32(K)+16)=uint16(eP)
goto C
D:ct= *_i32(a,uint32(v))
cu= *_i32(a,uint32(v)+36)
if cu==0{goto bg
}
bh:eR=Fn22912(m,ct,cu)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
cw=eR
bi: *_i32(a,uint32(v)+36)=cw
goto E
bg:cv=0
eQ=int32(*_u8(a,uint32(ct)+87))
if eQ==cv{cw=cv
goto bi
}
goto bh
h:Fn23002(m,l1,K)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
a8=0
goto k
F:eZ= *_i32(a,uint32(b)+28)
e0= *_i32(a,uint32(b)+24)
Fn22991(m,l1,eZ,e0,1,-1)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
goto G
V:if n!=0{goto bj
}
cD=64
bk:ad=base.I64_extend_i32_s(cD)
bl:if uint64(ad)<uint64(base.I64_extend_i32_u(be)){ad=ad<<1
goto bl
}
fb=Fn22857(m)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if fb!=0{z=w
L=n
A=x
goto d
}
cE=Fn22861(m,x,ad)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if cE==0{z=w
L=n
A=x
goto d
}
cF=base.I32_wrap_i64(ad)
bf=cE
goto W
bj:cD=n
goto bk
X:base.MemoryCopy(m,w+bf,fa,ax)
goto Y
I:B=p
Z=q
aa=0
C=r
goto e
J:B=p
Z=q
aa=0
C=r
goto e
K:B=p
Z=q
aa=0
C=r
goto e
L:cM=24
cN=b+cM
cO=b+28
fi=Fn24006(m,Y+20,c3,cL+cM,cO,cN)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
cQ=cN
cR=cO
bh=fi
goto M
N:cU=q
bj=r
goto R
O:cS=q
goto P
S:base.MemoryCopy(m,p+bj,fk,aA)
goto T
}
func Fn24159(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a2,a3,a4,d,e,a5,ad,a6,a7,ae,a8,a9,L,b,ba,t int32
var bb,n,af,N,bc,bd,g,u,be,bf,bg,bh,ag,bi,bj,bk int32
var v,bl,bm,bn,bo,bp,O,bq,br,bs,P,bt,bu,ah,bv,c int32
var bw,bx,by,bz,ai,bA,bB,bC,w,bD,bE,bF,bG,bH,Q,bI int32
var bJ,bK,R,bL,bM,aj,bN,x,bO,bP,bQ,bR,ak,bS,bT,bU int32
var y,bV,bW,bX,bY,bZ,S,b0,b1,b2,T,b3,b4,al,b5,f int32
var b6,b7,b8,b9,am,ca,cb,cc,z,cd,ce,cf,cg,ch,U,ci int32
var cj,ck,V,cl,cm,an,cn,co,k,ao,cp,cq,cr,W,cs,ap int32
var ct,o,cu,cv,A,cw,cx,cy,aq,ar,as,cz,cA,cB,cC,B int32
var cD,at,C,cE,cF,D,cG,au,av,aw,E,cH,cI,F,cJ,ax int32
var ay,az,p,G,cK,cL,aA,aB,cM,cN,h,cO,aC,X,H,cP int32
var I,q,Y,cQ,J,aD,cR,cS,cT,aE,aF,i,cU,cV,Z,cW int32
var cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc int32
var dd,de,df,dg,dh,aG,di,dj,aa,dk,aH,aI,dl,j,dm,l int32
var dn,do,dp,ab,aJ,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA int32
var K int32
var dB,aK,aL,aM,aN,aO,ac,aP,aQ,aR,aS,aT,aU,aV,aW,r int64
var aX,aY,aZ,a0,a1,s,dC int64
_,_,_,_,_,_,_,_,_,_=br,bJ,b1,cj,c0,c2,da,dc,dv,dx
a2=m.G0
a3=m.G4
if a2-a3<65536{goto u
}
a4=m.G0
d=a4-16
m.G0=d
e= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(e)+12)
ad=Fn23987(m,e)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if ad!=0{K=ad
goto f
}
a7= *_i32(a,uint32(a5)+16)
ae=7
a8=Fn22857(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{K=ae
goto f
}
L=a7<<2+120
b=Fn22859(m,base.I64_extend_i32_u(L))
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if b==0{K=ae
goto f
}
t= *_i32(a,uint32(e)+24)
if L!=0{goto v
}
w: *_i32(a,uint32(b)+8)=b+120
*_i64(a,uint32(b)+40)=9223372036854775807
*_i64(a,uint32(b)+32)=int64(-9223372036854775807-1)
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b))=e
bb= *_i32(a,uint32(t)+52)
*_i32(a,uint32(t)+52)=b
*_i32(a,uint32(b)+4)=bb
dB= *_i64(a,uint32(t)+32)
aK=dB+1
*_i64(a,uint32(t)+32)=aK
*_i64(a,uint32(b)+16)=aK
n= *_i32(a,uint32(l0)+52)
af=0
*_i32(a,uint32(d)+8)=af
*_i64(a,uint32(d))=0
N=25
if l1<af{j=N
goto b
}
if n==0{j=N
goto b
}
bc= *_i32(a,uint32(n)+16)
if bc<=l1{j=N
goto b
}
bd= *_i32(a,uint32(n)+20)
g= *_i32(a,uint32(bd+l1<<2))
u=7
be=Fn22857(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{j=u
goto b
}
bg= *(*int32)(unsafe.Add(a,_consts[121]))
if bg!=0{goto x
}
bu= *(*int32)(unsafe.Add(a,_consts[126]))
ah=m.T0[bu].(func(*base.Module,int32)int32)(m,24)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if ah==0{j=u
goto b
}
c=ah
s:ac=0
*_i64(a,uint32(c)+16)=ac
*_i64(a,uint32(c)+8)=ac
*_i64(a,uint32(c))=ac
bw=Fn22857(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw!=0{goto g
}
by= *(*int32)(unsafe.Add(a,_consts[121]))
if by!=0{goto y
}
bM= *(*int32)(unsafe.Add(a,_consts[126]))
aj=m.T0[bM].(func(*base.Module,int32)int32)(m,4)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if aj!=0{x=aj
goto h
}
g: *_i32(a,uint32(c)+20)=0
i=7
c:cU= *_i32(a,uint32(c)+8)
Fn24001(m,cU)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Z= *_i32(a,uint32(c)+20)
if Z!=0{goto z
}
A:c6= *(*int32)(unsafe.Add(a,_consts[121]))
if c6!=0{goto B
}
C:de= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[de].(func(*base.Module,int32))(m,c)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(d))
Fn24059(m,dg)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*_i32(a,uint32(b)+52)=0
if i!=0{l=i
goto d
}
D:aG=Fn23996(m,e,b,0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if aG!=0{l=aG
goto d
}
E:dj=int32(*_u8(a,uint32(b)+60))
if dj&1!=0{goto F
}
aa=m.T0[l3].(func(*base.Module,int32,int32,int32)int32)(m,24585268,b,l2)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if aa!=0{goto G
}
aI=Fn24000(m,b)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if aI==0{goto E
}
l=aI
d:dn= *_i32(a,uint32(b))
Fn23989(m,b)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(dn)+24)
ab=dp+52
H:aJ= *_i32(a,uint32(ab))
if aJ!=b{ab=aJ+4
goto H
}
dq= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ab))=dq
dr= *(*int32)(unsafe.Add(a,_consts[121]))
if dr!=0{goto I
}
J:dz= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[dz].(func(*base.Module,int32))(m,b)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
K=l
f:m.G0=d+16
return K
u:base.Wasm_trap_unreachable()
for{}
a:return 0
v:base.MemoryFill(m,b,int32(0),L)
goto w
b:Fn24059(m,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i32(a,uint32(b)+52)=0
l=j
goto d
x:bh= *(*int32)(unsafe.Add(a,_consts[127]))
ag=m.T0[bh].(func(*base.Module,int32)int32)(m,24)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *(*int32)(unsafe.Add(a,_consts[128]))
if uint32(bj)<=23{goto K
}
L:aL= *(*int64)(unsafe.Add(a,_consts[129]))
if aL<=0{goto i
}
aM=base.I64_extend_i32_s(ag)
aN=int64(*(*uint32)(unsafe.Add(a,_consts[124])))
if aL-aM<=aN{goto M
}
*(*int32)(unsafe.Add(a,_consts[130]))=0
i:bk= *(*int32)(unsafe.Add(a,_consts[126]))
v=m.T0[bk].(func(*base.Module,int32)int32)(m,ag)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if v==0{j=u
goto b
}
bm= *(*int32)(unsafe.Add(a,_consts[123]))
bn=m.T0[bm].(func(*base.Module,int32)int32)(m,v)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *(*int32)(unsafe.Add(a,_consts[124]))
O=bn+bp
*(*int32)(unsafe.Add(a,_consts[124]))=O
bq= *(*int32)(unsafe.Add(a,_consts[131]))
if uint32(bq)<uint32(O){goto N
}
O:br=28166884
bs= *(*int32)(unsafe.Add(a,_consts[125]))
P=bs+1
*(*int32)(unsafe.Add(a,_consts[125]))=P
bt= *(*int32)(unsafe.Add(a,_consts[132]))
if uint32(P)<=uint32(bt){c=v
goto s
}
*(*int32)(unsafe.Add(a,_consts[132]))=P
c=v
goto s
K: *(*int32)(unsafe.Add(a,_consts[128]))=24
goto L
M: *(*int32)(unsafe.Add(a,_consts[130]))=1
aO= *(*int64)(unsafe.Add(a,_consts[133]))
if aO==0{goto i
}
if aN<aO-aM{goto i
}
j=u
goto b
N: *(*int32)(unsafe.Add(a,_consts[131]))=O
goto O
h: *_i32(a,uint32(x))=0
*_i32(a,uint32(c)+20)=x
bO=Fn22857(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto j
}
bQ= *(*int32)(unsafe.Add(a,_consts[121]))
if bQ!=0{goto P
}
b4= *(*int32)(unsafe.Add(a,_consts[126]))
al=m.T0[b4].(func(*base.Module,int32)int32)(m,44)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if al!=0{f=al
goto k
}
j: *_i32(a,uint32(c)+8)=0
i=7
goto c
y:bz= *(*int32)(unsafe.Add(a,_consts[127]))
ai=m.T0[bz].(func(*base.Module,int32)int32)(m,4)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *(*int32)(unsafe.Add(a,_consts[128]))
if uint32(bB)<=3{goto Q
}
R:aP= *(*int64)(unsafe.Add(a,_consts[129]))
if aP<=0{goto l
}
aQ=base.I64_extend_i32_s(ai)
aR=int64(*(*uint32)(unsafe.Add(a,_consts[124])))
if aP-aQ<=aR{goto S
}
*(*int32)(unsafe.Add(a,_consts[130]))=0
l:bC= *(*int32)(unsafe.Add(a,_consts[126]))
w=m.T0[bC].(func(*base.Module,int32)int32)(m,ai)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if w==0{goto g
}
bE= *(*int32)(unsafe.Add(a,_consts[123]))
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,w)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[124]))
Q=bF+bH
*(*int32)(unsafe.Add(a,_consts[124]))=Q
bI= *(*int32)(unsafe.Add(a,_consts[131]))
if uint32(bI)<uint32(Q){goto T
}
U:bJ=28166884
bK= *(*int32)(unsafe.Add(a,_consts[125]))
R=bK+1
*(*int32)(unsafe.Add(a,_consts[125]))=R
bL= *(*int32)(unsafe.Add(a,_consts[132]))
if uint32(R)<=uint32(bL){x=w
goto h
}
*(*int32)(unsafe.Add(a,_consts[132]))=R
x=w
goto h
Q: *(*int32)(unsafe.Add(a,_consts[128]))=4
goto R
S: *(*int32)(unsafe.Add(a,_consts[130]))=1
aS= *(*int64)(unsafe.Add(a,_consts[133]))
if aS==0{goto l
}
if aR<aS-aQ{goto l
}
goto g
T: *(*int32)(unsafe.Add(a,_consts[131]))=Q
goto U
k: *_i32(a,uint32(f)+40)=0
r=0
*_i64(a,uint32(f)+32)=r
*_i64(a,uint32(f)+24)=r
*_i64(a,uint32(f)+16)=r
*_i64(a,uint32(f)+8)=r
*_i64(a,uint32(f))=r
*_i32(a,uint32(c)+8)=f
b6=Fn22857(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{goto m
}
b8= *(*int32)(unsafe.Add(a,_consts[121]))
if b8!=0{goto V
}
cm= *(*int32)(unsafe.Add(a,_consts[126]))
an=m.T0[cm].(func(*base.Module,int32)int32)(m,20)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if an!=0{k=an
goto n
}
m:co= *_i32(a,uint32(c)+8)
*_i32(a,uint32(co)+32)=0
i=7
goto c
P:bR= *(*int32)(unsafe.Add(a,_consts[127]))
ak=m.T0[bR].(func(*base.Module,int32)int32)(m,44)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *(*int32)(unsafe.Add(a,_consts[128]))
if uint32(bT)<=43{goto W
}
X:aT= *(*int64)(unsafe.Add(a,_consts[129]))
if aT<=0{goto o
}
aU=base.I64_extend_i32_s(ak)
aV=int64(*(*uint32)(unsafe.Add(a,_consts[124])))
if aT-aU<=aV{goto Y
}
*(*int32)(unsafe.Add(a,_consts[130]))=0
o:bU= *(*int32)(unsafe.Add(a,_consts[126]))
y=m.T0[bU].(func(*base.Module,int32)int32)(m,ak)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if y==0{goto j
}
bW= *(*int32)(unsafe.Add(a,_consts[123]))
bX=m.T0[bW].(func(*base.Module,int32)int32)(m,y)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *(*int32)(unsafe.Add(a,_consts[124]))
S=bX+bZ
*(*int32)(unsafe.Add(a,_consts[124]))=S
b0= *(*int32)(unsafe.Add(a,_consts[131]))
if uint32(b0)<uint32(S){goto Z
}
aa:b1=28166884
b2= *(*int32)(unsafe.Add(a,_consts[125]))
T=b2+1
*(*int32)(unsafe.Add(a,_consts[125]))=T
b3= *(*int32)(unsafe.Add(a,_consts[132]))
if uint32(T)<=uint32(b3){f=y
goto k
}
*(*int32)(unsafe.Add(a,_consts[132]))=T
f=y
goto k
W: *(*int32)(unsafe.Add(a,_consts[128]))=44
goto X
Y: *(*int32)(unsafe.Add(a,_consts[130]))=1
aW= *(*int64)(unsafe.Add(a,_consts[133]))
if aW==0{goto o
}
if aV<aW-aU{goto o
}
goto j
Z: *(*int32)(unsafe.Add(a,_consts[131]))=S
goto aa
n:ao=0
*_i32(a,uint32(k)+16)=ao
a1=0
*_i64(a,uint32(k)+8)=a1
*_i64(a,uint32(k))=a1
cp= *_i32(a,uint32(c)+8)
*_i32(a,uint32(cp)+32)=k
if g==ao{goto e
}
cq= *_i32(a,uint32(g))
cr= *_i32(a,uint32(cq)+32)
W= *_i32(a,uint32(cr)+4)
if W==0{goto e
}
cs= *_i32(a,uint32(W))
ap=2
ct=base.I32_div_s(cs+ap,ap)
o=ct<<3
cu=Fn22857(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu==0{goto ab
}
ac:cx= *_i32(a,uint32(c)+8)
cy= *_i32(a,uint32(cx)+32)
aq=0
*_i32(a,uint32(cy)+4)=aq
if o==aq{goto e
}
i=7
goto c
V:b9= *(*int32)(unsafe.Add(a,_consts[127]))
am=m.T0[b9].(func(*base.Module,int32)int32)(m,20)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *(*int32)(unsafe.Add(a,_consts[128]))
if uint32(cb)<=19{goto ad
}
ae:aX= *(*int64)(unsafe.Add(a,_consts[129]))
if aX<=0{goto p
}
aY=base.I64_extend_i32_s(am)
aZ=int64(*(*uint32)(unsafe.Add(a,_consts[124])))
if aX-aY<=aZ{goto af
}
*(*int32)(unsafe.Add(a,_consts[130]))=0
p:cc= *(*int32)(unsafe.Add(a,_consts[126]))
z=m.T0[cc].(func(*base.Module,int32)int32)(m,am)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if z==0{goto m
}
ce= *(*int32)(unsafe.Add(a,_consts[123]))
cf=m.T0[ce].(func(*base.Module,int32)int32)(m,z)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *(*int32)(unsafe.Add(a,_consts[124]))
U=cf+ch
*(*int32)(unsafe.Add(a,_consts[124]))=U
ci= *(*int32)(unsafe.Add(a,_consts[131]))
if uint32(ci)<uint32(U){goto ag
}
ah:cj=28166884
ck= *(*int32)(unsafe.Add(a,_consts[125]))
V=ck+1
*(*int32)(unsafe.Add(a,_consts[125]))=V
cl= *(*int32)(unsafe.Add(a,_consts[132]))
if uint32(V)<=uint32(cl){k=z
goto n
}
*(*int32)(unsafe.Add(a,_consts[132]))=V
k=z
goto n
ad: *(*int32)(unsafe.Add(a,_consts[128]))=20
goto ae
af: *(*int32)(unsafe.Add(a,_consts[130]))=1
a0= *(*int64)(unsafe.Add(a,_consts[133]))
if a0==0{goto p
}
if aZ<a0-aY{goto p
}
goto m
ag: *(*int32)(unsafe.Add(a,_consts[131]))=U
goto ah
e:cB= *_i32(a,uint32(g)+16)
if cB!=0{goto ai
}
aA=0
aB=7
cM=Fn22857(m)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM!=0{X=aB
H=aA
goto t
}
h=Fn22859(m,44)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if h==0{X=aB
H=aA
goto t
}
aC=0
*_i32(a,uint32(h)+40)=aC
s=0
*_i64(a,uint32(h)+32)=s
*_i64(a,uint32(h)+24)=s
*_i64(a,uint32(h)+16)=s
*_i64(a,uint32(h)+8)=s
*_i64(a,uint32(h))=s
X=aC
H=h
t: *_i32(a,uint32(d))=H
I=X
q=H
aj:if I!=0{i=I
goto c
}
if q==0{i=I
goto c
}
Y=1
*_i32(a,uint32(c)+16)=Y
cQ= *_i32(a,uint32(c)+20)
*_i32(a,uint32(cQ))=q
J= *_i32(a,uint32(c)+8)
aD= *_i32(a,uint32(J)+32)
*_i32(a,uint32(aD)+8)=Y
dC= *_i64(a,uint32(n))
*_i64(a,uint32(c))=dC
*_i32(a,uint32(q))=J
*_i32(a,uint32(aD)+12)=q
cR= *_i32(a,uint32(g)+16)
if cR!=Y{goto q
}
cS= *_i32(a,uint32(g)+40)
if cS!=0{goto q
}
cT=int32(*_u8(a,uint32(g)+21))
if cT!=0{goto q
}
aE=4
aF=15701
ak: *_i32(a,uint32(J)+16)=aF
*_i32(a,uint32(J))=aE
*_i32(a,uint32(b)+52)=c
goto D
al:ar=0
as=base.B2i32(o==ar)
if as==ar{goto am
}
an:if as==0{goto ao
}
ap:cz= *_i32(a,uint32(c)+8)
cA= *_i32(a,uint32(cz)+32)
*_i32(a,uint32(cA)+4)=A
goto e
ab:A=Fn22859(m,base.I64_extend_i32_u(o))
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if A!=0{goto al
}
goto ac
am:base.MemoryFill(m,A,int32(0),o)
goto an
ao:base.MemoryCopy(m,A,W,o)
goto ap
aq:cP= *_i32(a,uint32(d))
I=0
q=cP
goto aj
ai:cC= *_i32(a,uint32(n)+4)
*_i32(a,uint32(d)+4)=cC
B=0
ar:cD= *_i32(a,uint32(g)+16)
if cD<=B{goto aq
}
at=B*24
C=g+20+at
cE= *_i32(a,uint32(C)+4)
cF= *_i32(a,uint32(C)+12)
D=Fn24076(m,d,0,cE,cF,e,e)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
au=0
av=base.B2i32(D==au)
aw= *_i32(a,uint32(C)+20)
if aw==au{p=D
G=av
goto r
}
if D!=0{p=D
G=av
goto r
}
E=aw
as:cH= *_i32(a,uint32(E)+4)
cI= *_i32(a,uint32(E)+12)
F=Fn24076(m,d,1,cH,cI,e,e)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
ax=0
ay=base.B2i32(F==ax)
az= *_i32(a,uint32(E)+20)
if az==ax{p=F
G=ay
goto r
}
if F==0{E=az
goto as
}
p=F
G=ay
r:if G!=0{goto at
}
au:if p==0{B=B+1
goto ar
}
i=p
goto c
at:cK= *_i32(a,uint32(d))
cL=int32(*_u16(a,uint32(C)))
*_u16(a,uint32(cK+at)+20)=uint16(cL)
goto au
q:aE=9
aF=15700
goto ak
z:cW= *(*int32)(unsafe.Add(a,_consts[121]))
if cW!=0{goto av
}
aw:c4= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[c4].(func(*base.Module,int32))(m,Z)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto A
av:cX= *(*int32)(unsafe.Add(a,_consts[123]))
cY=m.T0[cX].(func(*base.Module,int32)int32)(m,Z)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=28166848
c1= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=c1-cY
c2=28166884
c3= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=c3-1
goto aw
B:c7= *(*int32)(unsafe.Add(a,_consts[123]))
c8=m.T0[c7].(func(*base.Module,int32)int32)(m,c)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da=28166848
db= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=db-c8
dc=28166884
dd= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=dd-1
goto C
F:l=0
goto d
G:if aa!=101{goto ax
}
aH=0
ay:l=aH
goto d
ax:aH=aa
goto ay
I:ds= *(*int32)(unsafe.Add(a,_consts[123]))
dt=m.T0[ds].(func(*base.Module,int32)int32)(m,b)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv=28166848
dw= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=dw-dt
dx=28166884
dy= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=dy-1
goto J
}
func Fn28533(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var a0,a1,a2,b,d,az,aA,aB,j,k,z,aC,aD,aE,l,A int32
var B,aF,n,C,D,E,aG,aH,aI,aJ,aK,F,aL,G,H,I int32
var J,K,L,N,O,P,Q,R,a3,aM,o,S,a4,p,T,aN int32
var aO,q,r,U,aP,s,t,f,g,c,aQ,V,aR,aS,aT,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aU,u,aj,a5 int32
var h,v,ak,w,al,am,aV,i,x,an,y,ao,ap,e,aq,aW int32
var aX,ar,as,at,au,av,aw,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,aY,bh,ax,bi,bj,bk,aZ float32
var bl,ay,bm,bn,bo float32
a0=m.G0
a1=m.G4
if a0-a1<65536{goto d
}
a2=m.G0
m.G0=a2-32
b=base.I32_div_s(l3,int32(2))
d=b+1
az=0
if az<d{goto e
}
aA=az
f:aB=3
j=l2
k=l0
z=aA
g:if z!=0{goto h
}
aC=2
aD=3
aE=l3*d
l=l2+aE<<(uint(aC)%32)
A=d
B=l0+4
i:if l3<=A{goto j
}
aM=B+l3<<(uint(aD)%32)
bc= *_f32(a,uint32(aM))
*_f32(a,uint32(l))=bc
bd= *_f32(a,uint32(B+(l3+b)<<(uint(aD)%32)))
*_f32(a,uint32(l+4))=bd
l=l+l3<<(uint(aC)%32)
A=A+1
B=aM
goto i
d:base.Wasm_trap_unreachable()
for{}
k:a7=m.G0
m.G0=a7+32
return
e:aA=d
goto f
l:o=8
S=0
m:if S!=0{goto n
}
p=8
T=2
o:if l3<=T{goto p
}
m.T0[l5].(func(*base.Module,int32,int32,int32))(m,l2+p,l1+p,l3)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
p=p+4
T=T+1
goto o
h:a8= *_f32(a,uint32(k))
*_f32(a,uint32(j))=a8
a9= *_f32(a,uint32(k+b<<(uint(aB)%32)))
*_f32(a,uint32(j+4))=a9
j=j+l3<<2
k=k+l3<<(uint(aB)%32)
z=z-1
goto g
j:aF=0
n=aF
C=aF
q:if 2<=C{goto r
}
m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l2+n,l1+n,l3)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
n=n+4
C=C+1
goto q
r:D=0
if D<l3{goto s
}
E=D
t:aG=2
aH=l3<<(uint(aG)%32)
aI=8
aJ=l3<<3
aK=1
if b<=aK{goto u
}
F=b
v:aL=F-1
G=l0+aI
H=D
I=l0+12
J=l2+aI
K=b<<(uint(aG)%32)+l2+4
w:if E==H{goto l
}
L=aL
N=J
O=G
x:if L!=0{goto y
}
P=aL
Q=K
R=I
z:if P!=0{goto A
}
G=G+aJ
H=H+1
I=I+aJ
J=J+aH
K=K+aH
goto w
s:E=l3
goto t
u:F=aK
goto v
y:ba= *_f32(a,uint32(O))
*_f32(a,uint32(N))=ba
L=L-1
N=N+4
O=O+8
goto x
A:bb= *_f32(a,uint32(R))
*_f32(a,uint32(Q))=bb
P=P-1
Q=Q+4
R=R+8
goto z
a:return
n:m.T0[l4].(func(*base.Module,int32,int32,int32))(m,l2+o,l1+o,l3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
o=o+4
S=S-1
goto m
p:aN=2
aO=l3*b
q=l2
r=l1
U=E
B:if U!=0{goto C
}
s=4
t=l1+s
f=2
g=b<<(uint(f)%32)
c=l3<<(uint(f)%32)
aQ=aE<<(uint(f)%32)
V=1
aR=l3-V
aS=l3*aR<<(uint(f)%32)
aT=l3*(aR-b)<<(uint(f)%32)
W=8
X=l1+aS+W
Y=V
Z=t
aa=t+g
ab=t+(aS+g)
ac=t+(aT+g)
ad=l1+aT+W
ae=aO<<(uint(f)%32)+l1+W
af=aQ+g+l2+s
ag=g+c+l2+s
ah=l2+c
ai=l2+aQ
D:if Y==F{goto E
}
h=0
v=Z
ak=ah
F:if h==b+V{goto G
}
bg= *_f32(a,uint32(v+4))
aY=float32(0)
if h==0{ax=aY
goto b
}
if b<=h{ax=aY
goto b
}
bh= *_f32(a,uint32(v+b*(c+s)))
ax=bh
b: *_f32(a,uint32(ak))=base.F32_add(bg,ax)
h=h+1
v=c+v
ak=ak+4
goto F
H:aq=0
if aq<l3{goto I
}
aW=aq
J:aX=l3<<2
ar=l1
as=l2
at=aq
K:if at==aW{goto k
}
au=l3
av=as
aw=ar
L:if au!=0{goto M
}
ar=ar+4
as=as+aX
at=at+1
goto K
C:be= *_f32(a,uint32(r))
*_f32(a,uint32(q))=be
aP=4
bf= *_f32(a,uint32(r+aP))
*_f32(a,uint32(q+aO<<(uint(aN)%32)))=bf
q=q+aP
r=r+l3<<(uint(aN)%32)
U=U-1
goto B
E:aU=0
u=aU
aj=aU
N:if l3<=aj{goto H
}
m.T0[l6].(func(*base.Module,int32,int32,int32))(m,l2+u,l1+u,l3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
u=u+4
aj=aj+1
goto N
G:w=0
al=d
am=ag
O:if al<l3{goto P
}
aV=0
i=aV
x=aV
an=ai
Q:if i==d{goto R
}
bk= *_f32(a,uint32(x+aa))
aZ=float32(0)
if i==0{ay=aZ
goto c
}
if b<=i{ay=aZ
goto c
}
bl= *_f32(a,uint32(x+ae))
ay=bl
c: *_f32(a,uint32(an))=base.F32_sub(bk,ay)
i=i+1
x=c+x
an=an+4
goto Q
P:bi= *_f32(a,uint32(w+ad))
bj= *_f32(a,uint32(w+ab))
*_f32(a,uint32(am))=base.F32_sub(bi,bj)
w=w-c
al=al+1
am=am+4
goto O
R:y=0
ao=d
ap=af
S:if!(ao<l3){e=4
X=X+e
Y=Y+1
Z=Z+e
aa=aa+e
ab=ab+e
ac=ac+e
ad=ad+e
ae=ae+e
af=c+af
ag=c+ag
ah=c+ah
ai=c+ai
goto D
}
bm= *_f32(a,uint32(X+y))
bn= *_f32(a,uint32(y+ac))
*_f32(a,uint32(ap))=base.F32_add(bm,bn)
y=y-c
ao=ao+1
ap=ap+4
goto S
I:aW=l3
goto J
M:bo= *_f32(a,uint32(aw))
*_f32(a,uint32(av))=bo
au=au-1
av=av+4
aw=aw+aX
goto L
}
func Fn30034(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,ae,af,ag,ah,ai,aj,ak,al,B,am,an,ao,ap,aq,ar int32
var as,at,C,au,av,aw,ax,ay,az,aA,aB,w,D,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,d,x,aL,h,aM,E,aN,aO,aP,aQ int32
var aR,aS,aT,F,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,a7,a8,a9,G,H,ba,bb,bc,bd,be,bf,bg,bh,I,J int32
var y,b,c,K,bi,bj,bk,bl,bm,bn,bo,bp,bq,z,e,br int32
var i,bs,L,bt,bu,bv,bw,bx,by,bz,N int32
var j,bA,f,bB,k,l,O,bC,P,bD,Q,bE,R,bF,S,bG int64
var T,bH,U,bI,V,n,o,p,q,bJ,g,bK,r,s,W,bL int64
var X,bM,Y,bN,Z,bO,aa,bP,ab,bQ,ac,bR,ad,t,u,v int64
A=0
if l2!=0{goto d
}
if l1==0{w=128
goto a
}
au=int32(*_u8(a,uint32(l1)+7))
av=int32(*_u8(a,uint32(l1)+6))
aw=int32(*_u8(a,uint32(l1)+5))
ax=int32(*_u8(a,uint32(l1)+4))
ay=int32(*_u8(a,uint32(l1)+3))
az=int32(*_u8(a,uint32(l1)+2))
aA=int32(*_u8(a,uint32(l1)))
aB=int32(*_u8(a,uint32(l1)+1))
w=int32(uint32((au+(av+(aw+(ax+(ay+(az+(aA+aB)))))))<<1+8)>>4)
a:j=base.I64_extend_i32_u(w)*72340172838076673
*_i64(a,uint32(l0)+1248)=j
*_i64(a,uint32(l0)+1216)=j
*_i64(a,uint32(l0)+1184)=j
*_i64(a,uint32(l0)+1152)=j
*_i64(a,uint32(l0)+1120)=j
*_i64(a,uint32(l0)+1088)=j
*_i64(a,uint32(l0)+1056)=j
*_i64(a,uint32(l0+1024))=j
if l2!=0{goto e
}
f=9187201950435737471
f: *_i64(a,uint32(l0)+1504)=f
*_i64(a,uint32(l0)+1472)=f
*_i64(a,uint32(l0)+1440)=f
*_i64(a,uint32(l0)+1408)=f
*_i64(a,uint32(l0)+1376)=f
*_i64(a,uint32(l0)+1344)=f
*_i64(a,uint32(l0)+1312)=f
*_i64(a,uint32(l0)+1280)=f
if l1!=0{goto g
}
n= -9114861777597660799
*_i64(a,uint32(l0)+1520)=n
*_i64(a,uint32(l0)+1488)=n
*_i64(a,uint32(l0)+1456)=n
*_i64(a,uint32(l0)+1424)=n
*_i64(a,uint32(l0)+1392)=n
*_i64(a,uint32(l0)+1360)=n
*_i64(a,uint32(l0)+1328)=n
*_i64(a,uint32(l0)+1296)=n
if l2==0{goto h
}
o= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+1264)=o
*_i64(a,uint32(l0)+1232)=o
*_i64(a,uint32(l0)+1200)=o
*_i64(a,uint32(l0)+1168)=o
*_i64(a,uint32(l0)+1136)=o
*_i64(a,uint32(l0)+1104)=o
*_i64(a,uint32(l0)+1072)=o
*_i64(a,uint32(l0)+1040)=o
i:a2=int32(*_u8(a,uint32(l2)+15))
a3=int32(*_u8(a,uint32(l2)+14))
a4=int32(*_u8(a,uint32(l2)+13))
a5=int32(*_u8(a,uint32(l2)+12))
a6=int32(*_u8(a,uint32(l2)+11))
a7=int32(*_u8(a,uint32(l2)+10))
a8=int32(*_u8(a,uint32(l2)+8))
a9=int32(*_u8(a,uint32(l2)+9))
G=a2+(a3+(a4+(a5+(a6+(a7+(a8+a9))))))
if l1!=0{goto j
}
H=0
k:if l1!=0{goto l
}
I=G<<1
m:J=8
y=int32(uint32(I+J)>>4)
b=H
c=l2+J
b:q=base.I64_extend_i32_u(y)*72340172838076673
*_i64(a,uint32(l0)+1256)=q
*_i64(a,uint32(l0)+1224)=q
*_i64(a,uint32(l0)+1192)=q
*_i64(a,uint32(l0)+1160)=q
*_i64(a,uint32(l0)+1128)=q
*_i64(a,uint32(l0)+1096)=q
*_i64(a,uint32(l0)+1064)=q
*_i64(a,uint32(l0)+1032)=q
if l2!=0{goto n
}
g=9187201950435737471
o: *_i64(a,uint32(l0)+1512)=g
*_i64(a,uint32(l0)+1480)=g
*_i64(a,uint32(l0)+1448)=g
*_i64(a,uint32(l0)+1416)=g
*_i64(a,uint32(l0)+1384)=g
*_i64(a,uint32(l0)+1352)=g
*_i64(a,uint32(l0)+1320)=g
*_i64(a,uint32(l0)+1288)=g
if l1!=0{goto p
}
t= -9114861777597660799
*_i64(a,uint32(l0)+1528)=t
*_i64(a,uint32(l0)+1496)=t
*_i64(a,uint32(l0)+1464)=t
*_i64(a,uint32(l0)+1432)=t
*_i64(a,uint32(l0)+1400)=t
*_i64(a,uint32(l0)+1368)=t
*_i64(a,uint32(l0)+1336)=t
*_i64(a,uint32(l0)+1304)=t
if l2==0{goto q
}
u= *_i64(a,uint32(c))
*_i64(a,uint32(l0)+1272)=u
*_i64(a,uint32(l0)+1240)=u
*_i64(a,uint32(l0)+1208)=u
*_i64(a,uint32(l0)+1176)=u
*_i64(a,uint32(l0)+1144)=u
*_i64(a,uint32(l0)+1112)=u
*_i64(a,uint32(l0)+1080)=u
*_i64(a,uint32(l0)+1048)=u
c:return
d:ae=int32(*_u8(a,uint32(l2)+7))
af=int32(*_u8(a,uint32(l2)+6))
ag=int32(*_u8(a,uint32(l2)+5))
ah=int32(*_u8(a,uint32(l2)+4))
ai=int32(*_u8(a,uint32(l2)+3))
aj=int32(*_u8(a,uint32(l2)+2))
ak=int32(*_u8(a,uint32(l2)))
al=int32(*_u8(a,uint32(l2)+1))
B=ae+(af+(ag+(ah+(ai+(aj+(ak+al))))))
if l1!=0{goto r
}
C=B<<1
s:w=int32(uint32(C+8)>>4)
goto a
r:am=int32(*_u8(a,uint32(l1)+7))
an=int32(*_u8(a,uint32(l1)+6))
ao=int32(*_u8(a,uint32(l1)+5))
ap=int32(*_u8(a,uint32(l1)+4))
aq=int32(*_u8(a,uint32(l1)+3))
ar=int32(*_u8(a,uint32(l1)+2))
as=int32(*_u8(a,uint32(l1)+1))
at=int32(*_u8(a,uint32(l1)))
C=am+(an+(ao+(ap+(aq+(ar+(as+(B+at)))))))
goto s
e:bA= *_i64(a,uint32(l2))
f=bA
goto f
h:p= -9114861777597660799
*_i64(a,uint32(l0)+1264)=p
*_i64(a,uint32(l0)+1232)=p
*_i64(a,uint32(l0)+1200)=p
*_i64(a,uint32(l0)+1168)=p
*_i64(a,uint32(l0)+1136)=p
*_i64(a,uint32(l0)+1104)=p
*_i64(a,uint32(l0)+1072)=p
*_i64(a,uint32(l0)+1040)=p
y=128
b=A
c=0
goto b
g:bB=int64(*_u8(a,uint32(l1)))
k=255
l=72340172838076673
O=bB&k*l
*_i64(a,uint32(l0+1296))=O
bC=int64(*_u8(a,uint32(l1)+1))
P=bC&k*l
*_i64(a,uint32(l0)+1328)=P
bD=int64(*_u8(a,uint32(l1)+2))
Q=bD&k*l
*_i64(a,uint32(l0)+1360)=Q
bE=int64(*_u8(a,uint32(l1)+3))
R=bE&k*l
*_i64(a,uint32(l0)+1392)=R
bF=int64(*_u8(a,uint32(l1)+4))
S=bF&k*l
*_i64(a,uint32(l0)+1424)=S
bG=int64(*_u8(a,uint32(l1)+5))
T=bG&k*l
*_i64(a,uint32(l0)+1456)=T
bH=int64(*_u8(a,uint32(l1)+6))
U=bH&k*l
*_i64(a,uint32(l0)+1488)=U
bI=int64(*_u8(a,uint32(l1)+7))
V=bI&k*l
*_i64(a,uint32(l0)+1520)=V
D=l0+1040
if l2==0{*_i64(a,uint32(l0)+1264)=V
*_i64(a,uint32(l0)+1232)=U
*_i64(a,uint32(l0)+1200)=T
*_i64(a,uint32(l0)+1168)=S
*_i64(a,uint32(l0)+1136)=R
*_i64(a,uint32(l0)+1104)=Q
*_i64(a,uint32(l0)+1072)=P
*_i64(a,uint32(D))=O
aU=int32(*_u8(a,uint32(l1)+23))
aV=int32(*_u8(a,uint32(l1)+22))
aW=int32(*_u8(a,uint32(l1)+21))
aX=int32(*_u8(a,uint32(l1)+20))
aY=int32(*_u8(a,uint32(l1)+19))
aZ=int32(*_u8(a,uint32(l1)+18))
a0=int32(*_u8(a,uint32(l1)+16))
a1=int32(*_u8(a,uint32(l1)+17))
y=int32(uint32((aU+(aV+(aW+(aX+(aY+(aZ+(a0+a1)))))))<<1+8)>>4)
b=l1+16
c=0
goto b
}
aC=int32(*_u8(a,uint32(l1-1)))
aD=int32(*_u8(a,uint32(l2)+7))
aE=int32(*_u8(a,uint32(l2)+6))
aF=int32(*_u8(a,uint32(l2)+5))
aG=int32(*_u8(a,uint32(l2)+4))
aH=int32(*_u8(a,uint32(l2)+3))
aI=int32(*_u8(a,uint32(l2)+2))
aJ=int32(*_u8(a,uint32(l2)+1))
aK=int32(*_u8(a,uint32(l2)))
d=D
x=A
t:aL=int32(*_u8(a,uint32(l1+x)))
h=28239983-aC+aL
aM=int32(*_u8(a,uint32(h+aK)))
*_u8(a,uint32(d))=uint8(aM)
E=1
aN=int32(*_u8(a,uint32(h+aJ)))
*_u8(a,uint32(d+E))=uint8(aN)
aO=int32(*_u8(a,uint32(h+aI)))
*_u8(a,uint32(d+2))=uint8(aO)
aP=int32(*_u8(a,uint32(h+aH)))
*_u8(a,uint32(d+3))=uint8(aP)
aQ=int32(*_u8(a,uint32(h+aG)))
*_u8(a,uint32(d+4))=uint8(aQ)
aR=int32(*_u8(a,uint32(h+aF)))
*_u8(a,uint32(d+5))=uint8(aR)
aS=int32(*_u8(a,uint32(h+aE)))
*_u8(a,uint32(d+6))=uint8(aS)
aT=int32(*_u8(a,uint32(h+aD)))
*_u8(a,uint32(d+7))=uint8(aT)
F=x+E
if F!=8{d=d+32
x=F
goto t
}
goto i
j:H=l1+16
goto k
l:ba=int32(*_u8(a,uint32(l1)+23))
bb=int32(*_u8(a,uint32(l1)+22))
bc=int32(*_u8(a,uint32(l1)+21))
bd=int32(*_u8(a,uint32(l1)+20))
be=int32(*_u8(a,uint32(l1)+19))
bf=int32(*_u8(a,uint32(l1)+18))
bg=int32(*_u8(a,uint32(l1)+17))
bh=int32(*_u8(a,uint32(l1)+16))
I=ba+(bb+(bc+(bd+(be+(bf+(bg+(G+bh)))))))
goto m
n:bJ= *_i64(a,uint32(c))
g=bJ
goto o
q:v= -9114861777597660799
*_i64(a,uint32(l0)+1272)=v
*_i64(a,uint32(l0)+1240)=v
*_i64(a,uint32(l0)+1208)=v
*_i64(a,uint32(l0)+1176)=v
*_i64(a,uint32(l0)+1144)=v
*_i64(a,uint32(l0)+1112)=v
*_i64(a,uint32(l0)+1080)=v
*_i64(a,uint32(l0)+1048)=v
return
p:bK=int64(*_u8(a,uint32(b)))
r=255
s=72340172838076673
W=bK&r*s
*_i64(a,uint32(l0+1304))=W
bL=int64(*_u8(a,uint32(b)+1))
X=bL&r*s
*_i64(a,uint32(l0)+1336)=X
bM=int64(*_u8(a,uint32(b)+2))
Y=bM&r*s
*_i64(a,uint32(l0)+1368)=Y
bN=int64(*_u8(a,uint32(b)+3))
Z=bN&r*s
*_i64(a,uint32(l0)+1400)=Z
bO=int64(*_u8(a,uint32(b)+4))
aa=bO&r*s
*_i64(a,uint32(l0)+1432)=aa
bP=int64(*_u8(a,uint32(b)+5))
ab=bP&r*s
*_i64(a,uint32(l0)+1464)=ab
bQ=int64(*_u8(a,uint32(b)+6))
ac=bQ&r*s
*_i64(a,uint32(l0)+1496)=ac
bR=int64(*_u8(a,uint32(b)+7))
ad=bR&r*s
*_i64(a,uint32(l0)+1528)=ad
K=l0+1048
if l2==0{*_i64(a,uint32(l0)+1272)=ad
*_i64(a,uint32(l0)+1240)=ac
*_i64(a,uint32(l0)+1208)=ab
*_i64(a,uint32(l0)+1176)=aa
*_i64(a,uint32(l0)+1144)=Z
*_i64(a,uint32(l0)+1112)=Y
*_i64(a,uint32(l0)+1080)=X
*_i64(a,uint32(K))=W
return
}
bi=int32(*_u8(a,uint32(b-1)))
bj=int32(*_u8(a,uint32(c)+7))
bk=int32(*_u8(a,uint32(c)+6))
bl=int32(*_u8(a,uint32(c)+5))
bm=int32(*_u8(a,uint32(c)+4))
bn=int32(*_u8(a,uint32(c)+3))
bo=int32(*_u8(a,uint32(c)+2))
bp=int32(*_u8(a,uint32(c)+1))
bq=int32(*_u8(a,uint32(c)))
z=0
e=K
u:br=int32(*_u8(a,uint32(z+b)))
i=28239983-bi+br
bs=int32(*_u8(a,uint32(i+bq)))
*_u8(a,uint32(e))=uint8(bs)
L=1
bt=int32(*_u8(a,uint32(i+bp)))
*_u8(a,uint32(e+L))=uint8(bt)
bu=int32(*_u8(a,uint32(i+bo)))
*_u8(a,uint32(e+2))=uint8(bu)
bv=int32(*_u8(a,uint32(i+bn)))
*_u8(a,uint32(e+3))=uint8(bv)
bw=int32(*_u8(a,uint32(i+bm)))
*_u8(a,uint32(e+4))=uint8(bw)
bx=int32(*_u8(a,uint32(i+bl)))
*_u8(a,uint32(e+5))=uint8(bx)
by=int32(*_u8(a,uint32(i+bk)))
*_u8(a,uint32(e+6))=uint8(by)
bz=int32(*_u8(a,uint32(bj+i)))
*_u8(a,uint32(e+7))=uint8(bz)
N=z+L
if N!=8{z=N
e=e+32
goto u
}
goto c
goto c
}
func Fn31193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var eV,d,b,e,b4,b5,aC,g,aD,B,b6,aE,b7,b8,O,P int32
var b9,ca,eW,eX,aF,Q,cb,cc,eY,cd,eZ,ce,e0,cf,e1,e2 int32
var e3,R,cg,ch,aG,h,aH,C,ci,aI,cj,ck,S,T,cl,cm int32
var e4,e5,e6,e7,e8,e9,cn,co,aJ,i,aK,D,cp,aL,cq,cr int32
var U,V,cs,ct,fa,fb,fc,fd,j,cu,fe,cv,cw,aM,k,aN int32
var E,cx,aO,cy,cz,W,X,cA,cB,ff,l,cC,fg,cD,cE,aP int32
var fh,fi,fj,cF,fk,cG,cH,aQ,n,aR,F,cI,aS,cJ,cK,Y int32
var Z,cL,cM,fl,o,cN,fm,cO,cP,aa,aT,aU,fn,cQ,aV,fo int32
var aW,cR,aX,fp,cS,aY,cT,fq,ab,aZ,p,cU,fr,cV,cW,ac int32
var cX,a0,a1,cY,fs,cZ,a2,ft,c0,a3,a4,fu,c1,a5,c2,fv int32
var ad,a6,G,ae,fw,fx,fy,c3,fz,c4,fA,fB,fC,a7,c5,c6 int32
var a8,fD,c,c7,c8,a9,q,ba,H,c9,bb,da,db,af,ag,dc int32
var dd,fE,r,de,fF,df,bc,bd,fG,dg,be,fH,bf,dh,bg,di int32
var bh,dj,fI,dk,fJ,bi,fK,fL,dl,dm,bj,s,bk,I,dn,bl int32
var do,dp,ah,ai,dq,dr,fM,t,ds,fN,dt,bm,bn,fO,du,bo int32
var fP,bp,dv,bq,dw,br,dx,fQ,dy,fR,bs,aj,dz,fS,fT,ak int32
var al,fU,bt,dA,dB,dC,fV,dD,dE,dF,bu,u,bv,J,dG,bw int32
var dH,dI,am,an,dJ,dK,fW,v,dL,fX,dM,bx,ao,fY,dN,by int32
var fZ,bz,dO,bA,dP,bB,dQ,f0,dR,f1,bC,f2,w,dS,f3,dT int32
var bD,ap,f4,dU,bE,f5,bF,dV,bG,dW,bH,dX,f6,dY,f7,bI int32
var f8,x,dZ,f9,d0,d1,K,ga,bJ,d2,gb,d3,bK,gc,d4,bL int32
var bM,gd,d5,bN,d6,ge,aq,d7,gf,y,d8,gg,d9,ea,ar,gh int32
var bO,eb,gi,ec,bP,gj,ed,bQ,bR,gk,ee,bS,ef,gl,as,eg int32
var bT,eh,gm,ei,L,ej,ek,el,em,en,eo,ep,eq,er,es,et int32
var eu,ev,ew,ex,ey,bU,gn,gp,at,au,gq,bV,ez,eA,bW,gr int32
var gs,eB,eC,bX,z,bY,N,eD,bZ,eE,eF,av,aw,eG,eH,gt int32
var gu,gv,eI,eJ,eK,gw,ax,gx,gy,eL,gz,gA,ay,gB,gC,gD int32
var eM,gE,eN,gF,gG,eO,az,b0,gH,gI,gJ,b1,gK,gL,b2,f int32
var A,gM,gN,gO,gP,b3 int32
var eP,aA,eQ,eR,gQ,eS,aB,eT,eU,gR int64
_,_=fU,gq
eV=m.G0
d=eV-16
m.G0=d
b= *_i32(a,uint32(l3)+36)
e= *_i32(a,uint32(b)+96)
*_i32(a,uint32(d)+8)=0
b4=9188654
b5=int32(*_u8(a,uint32(l0)))
if b5==0{goto D
}
aC=l0+1
g=b4
aD=6
B=b5
E:b6=int32(*_u8(a,uint32(g)))
if B!=b6{O=g
P=B
goto e
}
if b6==0{O=g
P=B
goto e
}
if aD==0{O=g
P=B
goto e
}
aE=1
b7=g+aE
b8=int32(*_u8(a,uint32(aC)))
if b8!=0{aC=aC+aE
g=b7
aD=aD-aE
B=b8
goto E
}
O=b7
P=0
e:b9=O
ca=P
F:eW=int32(*_u8(a,uint32(b9)))
if ca-eW==0{goto G
}
cg=9187681
ch=int32(*_u8(a,uint32(l0)))
if ch==0{goto H
}
aG=l0+1
h=cg
aH=6
C=ch
I:ci=int32(*_u8(a,uint32(h)))
if C!=ci{S=h
T=C
goto f
}
if ci==0{S=h
T=C
goto f
}
if aH==0{S=h
T=C
goto f
}
aI=1
cj=h+aI
ck=int32(*_u8(a,uint32(aG)))
if ck!=0{aG=aG+aI
h=cj
aH=aH-aI
C=ck
goto I
}
S=cj
T=0
f:cl=S
cm=T
J:e4=int32(*_u8(a,uint32(cl)))
if cm-e4==0{goto K
}
cn=9235621
co=int32(*_u8(a,uint32(l0)))
if co==0{goto L
}
aJ=l0+1
i=cn
aK=6
D=co
M:cp=int32(*_u8(a,uint32(i)))
if D!=cp{U=i
V=D
goto g
}
if cp==0{U=i
V=D
goto g
}
if aK==0{U=i
V=D
goto g
}
aL=1
cq=i+aL
cr=int32(*_u8(a,uint32(aJ)))
if cr!=0{aJ=aJ+aL
i=cq
aK=aK-aL
D=cr
goto M
}
U=cq
V=0
g:cs=U
ct=V
N:fa=int32(*_u8(a,uint32(cs)))
if ct-fa==0{goto O
}
j= *_i32(a,uint32(l3))
cu=j&64
if cu==0{goto o
}
if j&16384!=0{goto o
}
fe= *_i32(a,uint32(l3)+28)
if fe== -1{goto a
}
o:cv=9608153
cw=int32(*_u8(a,uint32(l0)))
if cw==0{goto P
}
aM=l0+1
k=cv
aN=9
E=cw
Q:cx=int32(*_u8(a,uint32(k)))
if E!=cx{W=k
X=E
goto h
}
if cx==0{W=k
X=E
goto h
}
if aN==0{W=k
X=E
goto h
}
aO=1
cy=k+aO
cz=int32(*_u8(a,uint32(aM)))
if cz!=0{aM=aM+aO
k=cy
aN=aN-aO
E=cz
goto Q
}
W=cy
X=0
h:cA=W
cB=X
R:ff=int32(*_u8(a,uint32(cA)))
if cB-ff==0{goto S
}
cG=9608807
cH=int32(*_u8(a,uint32(l0)))
if cH==0{goto T
}
aQ=l0+1
n=cG
aR=8
F=cH
U:cI=int32(*_u8(a,uint32(n)))
if F!=cI{Y=n
Z=F
goto i
}
if cI==0{Y=n
Z=F
goto i
}
if aR==0{Y=n
Z=F
goto i
}
aS=1
cJ=n+aS
cK=int32(*_u8(a,uint32(aQ)))
if cK!=0{aQ=aQ+aS
n=cJ
aR=aR-aS
F=cK
goto U
}
Y=cJ
Z=0
i:cL=Y
cM=Z
V:fl=int32(*_u8(a,uint32(cL)))
if cM-fl==0{goto W
}
if j&128==0{goto X
}
c= *_i32(a,uint32(l3)+32)
c7=9608775
c8=int32(*_u8(a,uint32(l0)))
if c8==0{goto Y
}
a9=l0+1
q=c7
ba=6
H=c8
Z:c9=int32(*_u8(a,uint32(q)))
if H!=c9{af=q
ag=H
goto j
}
if c9==0{af=q
ag=H
goto j
}
if ba==0{af=q
ag=H
goto j
}
bb=1
da=q+bb
db=int32(*_u8(a,uint32(a9)))
if db!=0{a9=a9+bb
q=da
ba=ba-bb
H=db
goto Z
}
af=da
ag=0
j:dc=af
dd=ag
aa:fE=int32(*_u8(a,uint32(dc)))
if dd-fE==0{goto ab
}
dl=9608783
dm=int32(*_u8(a,uint32(l0)))
if dm==0{goto ac
}
bj=l0+1
s=dl
bk=6
I=dm
ad:dn=int32(*_u8(a,uint32(s)))
if I!=dn{ah=s
ai=I
goto k
}
if dn==0{ah=s
ai=I
goto k
}
if bk==0{ah=s
ai=I
goto k
}
bl=1
do=s+bl
dp=int32(*_u8(a,uint32(bj)))
if dp!=0{bj=bj+bl
s=do
bk=bk-bl
I=dp
goto ad
}
ah=do
ai=0
k:dq=ah
dr=ai
ae:fM=int32(*_u8(a,uint32(dq)))
if dr-fM==0{goto af
}
if j&2048!=0{goto a
}
dE=9607827
dF=int32(*_u8(a,uint32(l0)))
if dF==0{goto ag
}
bu=l0+1
u=dE
bv=3
J=dF
ah:dG=int32(*_u8(a,uint32(u)))
if J!=dG{am=u
an=J
goto l
}
if dG==0{am=u
an=J
goto l
}
if bv==0{am=u
an=J
goto l
}
bw=1
dH=u+bw
dI=int32(*_u8(a,uint32(bu)))
if dI!=0{bu=bu+bw
u=dH
bv=bv-bw
J=dI
goto ah
}
am=dH
an=0
l:dJ=am
dK=an
ai:fW=int32(*_u8(a,uint32(dJ)))
if dK-fW==0{goto aj
}
eB=9240490
eC=int32(*_u8(a,uint32(l0)))
if eC==0{goto ak
}
bX=l0+1
z=eB
bY=5
N=eC
al:eD=int32(*_u8(a,uint32(z)))
if N!=eD{av=z
aw=N
goto m
}
if eD==0{av=z
aw=N
goto m
}
if bY==0{av=z
aw=N
goto m
}
bZ=1
eE=z+bZ
eF=int32(*_u8(a,uint32(bX)))
if eF!=0{bX=bX+bZ
z=eE
bY=bY-bZ
N=eF
goto al
}
av=eE
aw=0
m:eG=av
eH=aw
am:gt=int32(*_u8(a,uint32(eG)))
if eH-gt!=0{goto an
}
if j&1024==0{goto ao
}
gu=int32(*_u16(a,uint32(b)+92))
gv=int32(*_u16(a,uint32(c)+12))
eI=gu*gv
eJ=int32(uint32(eI+7)>>3)
*_i32(a,uint32(c)+28)=eJ
eK=184
if 524280<uint32(eI){f=eK
goto c
}
gw=int32(*_u16(a,uint32(c)+14))
ax=eJ*gw
if 65535<uint32(ax){f=eK
goto c
}
*_u16(a,uint32(c)+32)=uint16(ax)
if ax==0{goto a
}
gx=Fn30728(m,e,ax,d+8)
a=m.M
gy=m.ExcPending
if gy!=0{goto b
}
*_i32(a,uint32(c)+24)=gx
eL= *_i32(a,uint32(d)+8)
if eL!=0{A=eL
goto d
}
*_i32(a,uint32(l3)+8)=0
*_i32(a,uint32(l4))=19950
gz= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=gz|2048
a:gL= *_i32(a,uint32(d)+8)
b2=gL
ap:if b2!=0{A=b2
goto d
}
b3=0
p:m.G0=d+16
return b3
d:gM=int32(*_u8(a,uint32(l3)))
if gM&64==0{b3=A
goto p
}
gN= *_i32(a,uint32(l3)+24)
Fn30730(m,e,gN)
a=m.M
gO=m.ExcPending
if gO!=0{goto b
}
*_i32(a,uint32(l3)+24)=0
gP= *_i32(a,uint32(d)+8)
b3=gP
goto p
c: *_i32(a,uint32(d)+8)=f
A=f
goto d
q:f=181
goto c
D:b9=b4
ca=0
goto F
G:eX=int32(*_u8(a,uint32(l3)+1))
if eX&32==0{goto a
}
aF=0
*_i32(a,uint32(d)+12)=aF
Q=l1-7
if Q==aF{R=aF
goto r
}
cb= *_i32(a,uint32(b)+84)
cc=l1-6
eY= *_i32(a,uint32(b)+80)
cd=Fn30786(m,e,1,cb,cb+cc,eY,d+12)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto b
}
*_i32(a,uint32(b)+80)=cd
ce= *_i32(a,uint32(d)+12)
if ce!=0{R=ce
goto r
}
e0= *_i32(a,uint32(b)+84)
cf=cd+e0
if Q!=0{goto aq
}
ar:e1=0
*_u8(a,uint32(cf+Q))=uint8(e1)
e2= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=e2+cc
e3= *_i32(a,uint32(d)+12)
R=e3
r: *_i32(a,uint32(d)+8)=R
b2=R
goto ap
b:return 0
aq:base.MemoryCopy(m,cf,l0+7,Q)
goto ar
H:cl=cg
cm=0
goto J
K:e5=int32(*_u16(a,uint32(l3)))
if e5&4032!=0{goto as
}
e6= *_i32(a,uint32(b)+52)
e7= *_i32(a,uint32(b)+48)
Fn37972(m,e6,e7,36,19948)
a=m.M
e8=m.ExcPending
if e8!=0{goto b
}
*_i32(a,uint32(l4))=19949
e9= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=e9& -2
goto a
as:f=186
goto c
L:cs=cn
ct=0
goto N
O:fb= *_i32(a,uint32(l3)+24)
Fn30730(m,e,fb)
a=m.M
fc=m.ExcPending
if fc!=0{goto b
}
*_i64(a,uint32(l3)+24)=0
fd= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=fd& -4033
goto a
P:cA=cv
cB=0
goto R
S:if j&4032!=0{goto q
}
l=l0
at:cC=int32(*_u8(a,uint32(l)))
if cC==0{cD=l
goto au
}
if cC!=32{goto av
}
fg=0
*_u8(a,uint32(l))=uint8(fg)
cD=l+1
au:cE=cD-1
aw:aP=cE+1
fh=int32(*_u8(a,uint32(aP)))
if fh==32{cE=aP
goto aw
}
fi=Fn30840(m,e,aP,d+8)
a=m.M
fj=m.ExcPending
if fj!=0{goto b
}
*_i32(a,uint32(l3)+24)=fi
cF= *_i32(a,uint32(d)+8)
if cF!=0{A=cF
goto d
}
fk= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=fk|64
goto a
av:l=l+1
goto at
n: *_i32(a,uint32(l3)+32)=b1
*_i32(a,uint32(l3)+24)=0
gK= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=gK|128
goto a
s:gA=int32(*_u8(a,uint32(l3)+1))
if gA&64!=0{goto ax
}
gI= *_i32(a,uint32(l3)+24)
Fn30730(m,e,gI)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto b
}
b1=0
goto n
T:cL=cG
cM=0
goto V
W:if cu==0{goto q
}
o=l0
ay:cN=int32(*_u8(a,uint32(o)))
if cN==0{cO=o
goto az
}
if cN!=32{goto aA
}
fm=0
*_u8(a,uint32(o))=uint8(fm)
cO=o+1
az:cP=cO-1
aB:aa=cP+1
aT=int32(*_u8(a,uint32(aa)))
if aT==32{cP=aa
goto aB
}
aU=0
fn=base.B2i32(aT==45)
cQ=aa+fn
aV=int32(*_i8(a,uint32(cQ)))
fo=int32(*_u8(a,uint32(int32(uint32(aV&248)>>3))+uint32(_consts[134])))
if int32(uint32(fo)>>(uint(aV&7)%32))&1==aU{ab=aU
goto t
}
aW=aU
cR=aV
aX=cQ+1
aC:if 214748362<aW{goto aD
}
fp=int32(*_u8(a,uint32(cR)+uint32(_consts[135])))
cS=fp+aW*10
aY=int32(*_i8(a,uint32(aX)))
cT=1
fq=int32(*_u8(a,uint32(int32(uint32(aY&248)>>3))+uint32(_consts[134])))
if int32(uint32(fq)>>(uint(aY&7)%32))&cT!=0{aW=cS
cR=aY
aX=aX+cT
goto aC
}
ab=cS
t:if aT==45{goto aE
}
aZ=ab
aF: *_i32(a,uint32(l3)+28)=aZ|aZ>>31
p=aa
aG:cU=int32(*_u8(a,uint32(p)))
if cU==0{cV=p
goto aH
}
if cU!=32{goto aI
}
fr=0
*_u8(a,uint32(p))=uint8(fr)
cV=p+1
aH:cW=cV-1
aJ:ac=cW+1
cX=int32(*_u8(a,uint32(ac)))
if cX==32{cW=ac
goto aJ
}
a0= *_i32(a,uint32(l3)+28)
if cX==0{G=a0
goto u
}
if a0!= -1{G=a0
goto u
}
a1=0
cY=int32(*_u8(a,uint32(ac)))
fs=base.B2i32(cY==45)
cZ=ac+fs
a2=int32(*_i8(a,uint32(cZ)))
ft=int32(*_u8(a,uint32(int32(uint32(a2&248)>>3))+uint32(_consts[134])))
if int32(uint32(ft)>>(uint(a2&7)%32))&1==a1{ad=a1
goto v
}
c0=a2
a3=a1
a4=cZ+1
aK:if 214748362<a3{goto aL
}
fu=int32(*_u8(a,uint32(c0)+uint32(_consts[135])))
c1=fu+a3*10
a5=int32(*_i8(a,uint32(a4)))
c2=1
fv=int32(*_u8(a,uint32(int32(uint32(a5&248)>>3))+uint32(_consts[134])))
if int32(uint32(fv)>>(uint(a5&7)%32))&c2!=0{c0=a5
a3=c1
a4=a4+c2
goto aK
}
ad=c1
v:if cY==45{goto aM
}
a6=ad
aN: *_i32(a,uint32(l3)+28)=a6
G=a6
u:if uint32(G-1114112)<=4293853182{goto aO
}
if G<0{goto s
}
ae= *_i32(a,uint32(b)+48)
fw= *_i32(a,uint32(b)+44)
if ae!=fw{goto aP
}
fy= *_i32(a,uint32(b)+52)
c3=Fn30732(m,e,36,ae,ae- -64,fy,d+8)
a=m.M
fz=m.ExcPending
if fz!=0{goto b
}
*_i32(a,uint32(b)+52)=c3
c4= *_i32(a,uint32(d)+8)
if c4!=0{A=c4
goto d
}
fA= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=fA- -64
fB= *_i32(a,uint32(l3)+28)
fC= *_i32(a,uint32(b)+48)
a7=fC
c5=fB
c6=c3
aQ: *_i32(a,uint32(b)+48)=a7+1
a8=c6+a7*36
*_i32(a,uint32(a8)+4)=c5
fD= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(a8))=fD
b1=a8
goto n
aA:o=o+1
goto ay
aD:ab=2147483647
goto t
aE:aZ=0-ab
goto aF
aI:p=p+1
goto aG
aL:ad=2147483647
goto v
aM:a6=0-ad
goto aN
aO: *_i32(a,uint32(l3)+28)= -1
goto s
aP:fx= *_i32(a,uint32(b)+52)
a7=ae
c5=G
c6=fx
goto aQ
X:f=182
goto c
Y:dc=c7
dd=0
goto aa
ab:r=l0
aR:de=int32(*_u8(a,uint32(r)))
if de==0{df=r
goto aS
}
if de!=32{goto aT
}
fF=0
*_u8(a,uint32(r))=uint8(fF)
df=r+1
aS:bc=df-1
aU:bd=bc+1
fG=int32(*_u8(a,uint32(bd)))
if fG==32{bc=bd
goto aU
}
dg=0
be=int32(*_i8(a,uint32(bd)))
fH=int32(*_u8(a,uint32(int32(uint32(be&248)>>3))+uint32(_consts[134])))
if int32(uint32(fH)>>(uint(be&7)%32))&1==dg{goto aV
}
bf=0
dh=be
bg=bc+2
aW:di=65535
if 6551<uint32(bf&di){bi=di
goto w
}
bh=int32(*_i8(a,uint32(bg)))
dj=1
fI=int32(*_u8(a,uint32(dh)+uint32(_consts[135])))
dk=fI+bf*10
fJ=int32(*_u8(a,uint32(int32(uint32(bh&248)>>3))+uint32(_consts[134])))
if int32(uint32(fJ)>>(uint(bh&7)%32))&dj!=0{bf=dk
dh=bh
bg=bg+dj
goto aW
}
bi=dk
w:fK=bi&65535
*_u16(a,uint32(c)+8)=uint16(fK)
fL= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=fL|256
goto a
aT:r=r+1
goto aR
aV:bi=dg
goto w
ac:dq=dl
dr=0
goto ae
af:t=l0
aX:ds=int32(*_u8(a,uint32(t)))
if ds==0{dt=t
goto aY
}
if ds!=32{goto aZ
}
fN=0
*_u8(a,uint32(t))=uint8(fN)
dt=t+1
aY:bm=dt-1
a0:bn=bm+1
fO=int32(*_u8(a,uint32(bn)))
if fO==32{bm=bn
goto a0
}
du=0
bo=int32(*_i8(a,uint32(bn)))
fP=int32(*_u8(a,uint32(int32(uint32(bo&248)>>3))+uint32(_consts[134])))
if int32(uint32(fP)>>(uint(bo&7)%32))&1==du{goto a1
}
bp=0
dv=bo
bq=bm+2
a2:dw=65535
if 6551<uint32(bp&dw){bs=dw
goto x
}
br=int32(*_i8(a,uint32(bq)))
dx=1
fQ=int32(*_u8(a,uint32(dv)+uint32(_consts[135])))
dy=fQ+bp*10
fR=int32(*_u8(a,uint32(int32(uint32(br&248)>>3))+uint32(_consts[134])))
if int32(uint32(fR)>>(uint(br&7)%32))&dx!=0{bp=dy
dv=br
bq=bq+dx
goto a2
}
bs=dy
x:aj=bs&65535
*_u16(a,uint32(c)+10)=uint16(aj)
dz= *_i32(a,uint32(l3))
if dz&256!=0{goto a3
}
fS= *_i32(a,uint32(b)+20)
fT= *_i32(a,uint32(b)+16)
ak=fS*fT
al=0
eP=base.I64_extend_i32_s(ak)
fU=base.B2i32(ak<al)
if ak<al{goto a4
}
aA=eP
a5:if aA==0{goto a6
}
eQ=base.I64_extend_i32_s(aj)
if aj<0{goto a7
}
eR=eQ
a8:gQ=base.I64_div_u_s(base.I64_extend_i32_s(int32(72000))*eR+int64(uint64(aA)>>1),aA)
bt=base.I32_wrap_i64(gQ)
a9:dA=aj>>31|1
if ak<al{goto ba
}
dB=dA
bb:if dB<0{goto bc
}
dC=bt
bd: *_u16(a,uint32(c)+8)=uint16(dC)
fV= *_i32(a,uint32(l3))
dD=fV
be: *_i32(a,uint32(l3))=dD|512
goto a
aZ:t=t+1
goto aX
a1:bs=du
goto x
a3:dD=dz
goto be
a4:aA=0-eP
goto a5
a6:bt=2147483647
goto a9
a7:eR=0-eQ
goto a8
ba:dB=0-dA
goto bb
bc:dC=al-bt
goto bd
ag:dJ=dE
dK=0
goto ai
aj:v=l0
bf:dL=int32(*_u8(a,uint32(v)))
if dL==0{dM=v
goto bg
}
if dL!=32{goto bh
}
fX=0
*_u8(a,uint32(v))=uint8(fX)
dM=v+1
bg:bx=dM-1
bi:ao=bx+1
fY=int32(*_u8(a,uint32(ao)))
if fY==32{bx=ao
goto bi
}
dN=0
by=int32(*_i8(a,uint32(ao)))
fZ=int32(*_u8(a,uint32(int32(uint32(by&248)>>3))+uint32(_consts[134])))
if int32(uint32(fZ)>>(uint(by&7)%32))&1==dN{goto bj
}
bz=0
dO=by
bA=bx+2
bk:dP=65535
if 6551<uint32(bz&dP){bC=dP
goto y
}
bB=int32(*_i8(a,uint32(bA)))
dQ=1
f0=int32(*_u8(a,uint32(dO)+uint32(_consts[135])))
dR=f0+bz*10
f1=int32(*_u8(a,uint32(int32(uint32(bB&248)>>3))+uint32(_consts[134])))
if int32(uint32(f1)>>(uint(bB&7)%32))&dQ!=0{bz=dR
dO=bB
bA=bA+dQ
goto bk
}
bC=dR
y:f2=bC&65535
*_u16(a,uint32(c)+12)=uint16(f2)
w=ao
bl:dS=int32(*_u8(a,uint32(w)))
if dS==0{dT=w
goto bm
}
if dS!=32{goto bn
}
f3=0
*_u8(a,uint32(w))=uint8(f3)
dT=w+1
bm:bD=dT-1
bo:ap=bD+1
f4=int32(*_u8(a,uint32(ap)))
if f4==32{bD=ap
goto bo
}
dU=0
bE=int32(*_i8(a,uint32(ap)))
f5=int32(*_u8(a,uint32(int32(uint32(bE&248)>>3))+uint32(_consts[134])))
if int32(uint32(f5)>>(uint(bE&7)%32))&1==dU{goto bp
}
bF=0
dV=bE
bG=bD+2
bq:dW=65535
if 6551<uint32(bF&dW){bI=dW
goto z
}
bH=int32(*_i8(a,uint32(bG)))
dX=1
f6=int32(*_u8(a,uint32(dV)+uint32(_consts[135])))
dY=f6+bF*10
f7=int32(*_u8(a,uint32(int32(uint32(bH&248)>>3))+uint32(_consts[134])))
if int32(uint32(f7)>>(uint(bH&7)%32))&dX!=0{bF=dY
dV=bH
bG=bG+dX
goto bq
}
bI=dY
z:f8=bI&65535
*_u16(a,uint32(c)+14)=uint16(f8)
x=ap
br:dZ=int32(*_u8(a,uint32(x)))
if dZ==0{d0=x
goto bs
}
if dZ!=32{goto bt
}
f9=0
*_u8(a,uint32(x))=uint8(f9)
d0=x+1
bs:d1=d0-1
bu:K=d1+1
ga=int32(*_u8(a,uint32(K)))
if ga==32{d1=K
goto bu
}
bJ=0
d2=int32(*_u8(a,uint32(K)))
gb=base.B2i32(d2==45)
d3=K+gb
bK=int32(*_i8(a,uint32(d3)))
gc=int32(*_u8(a,uint32(int32(uint32(bK&248)>>3))+uint32(_consts[134])))
if int32(uint32(gc)>>(uint(bK&7)%32))&1==bJ{aq=bJ
goto A
}
d4=bK
bL=bJ
bM=d3+1
bv:if 3274<base.I32_extend16_s(bL){goto bw
}
gd=int32(*_u8(a,uint32(d4)+uint32(_consts[135])))
d5=gd+bL*10
bN=int32(*_i8(a,uint32(bM)))
d6=1
ge=int32(*_u8(a,uint32(int32(uint32(bN&248)>>3))+uint32(_consts[134])))
if int32(uint32(ge)>>(uint(bN&7)%32))&d6!=0{d4=bN
bL=d5
bM=bM+d6
goto bv
}
aq=d5
A:if d2==45{goto bx
}
d7=aq
by:gf=base.I32_extend16_s(d7)
*_u16(a,uint32(c)+16)=uint16(gf)
y=K
bz:d8=int32(*_u8(a,uint32(y)))
if d8==0{d9=y
goto bA
}
if d8!=32{goto bB
}
gg=0
*_u8(a,uint32(y))=uint8(gg)
d9=y+1
bA:ea=d9-1
bC:ar=ea+1
gh=int32(*_u8(a,uint32(ar)))
if gh==32{ea=ar
goto bC
}
bO=0
eb=int32(*_u8(a,uint32(ar)))
gi=base.B2i32(eb==45)
ec=ar+gi
bP=int32(*_i8(a,uint32(ec)))
gj=int32(*_u8(a,uint32(int32(uint32(bP&248)>>3))+uint32(_consts[134])))
if int32(uint32(gj)>>(uint(bP&7)%32))&1==bO{as=bO
goto B
}
ed=bP
bQ=bO
bR=ec+1
bD:if 3274<base.I32_extend16_s(bQ){goto bE
}
gk=int32(*_u8(a,uint32(ed)+uint32(_consts[135])))
ee=gk+bQ*10
bS=int32(*_i8(a,uint32(bR)))
ef=1
gl=int32(*_u8(a,uint32(int32(uint32(bS&248)>>3))+uint32(_consts[134])))
if int32(uint32(gl)>>(uint(bS&7)%32))&ef!=0{ed=bS
bQ=ee
bR=bR+ef
goto bD
}
as=ee
B:if eb==45{goto bF
}
eg=as
bG:bT=base.I32_extend16_s(eg)
*_u16(a,uint32(c)+18)=uint16(bT)
eh=0-bT
*_u16(a,uint32(c)+22)=uint16(eh)
gm=int32(*_u16(a,uint32(c)+14))
ei=bT+gm
*_u16(a,uint32(c)+20)=uint16(ei)
L=int32(*_i16(a,uint32(c)+16))
ej=int32(*_u16(a,uint32(c)+12))
ek=L+ej
*_u16(a,uint32(l3)+22)=uint16(ek)
el=int32(*_i16(a,uint32(l3)+12))
if L<el{goto bH
}
em=el
bI: *_u16(a,uint32(l3)+12)=uint16(em)
en=int32(*_i16(a,uint32(l3)+14))
if en<L{goto bJ
}
eo=en
bK: *_u16(a,uint32(l3)+14)=uint16(eo)
ep=int32(*_i16(a,uint32(l3)+20))
eq=base.I32_extend16_s(eh)
if eq<ep{goto bL
}
er=eq
bM: *_u16(a,uint32(l3)+20)=uint16(er)
es=base.I32_extend16_s(ei)
et=int32(*_i16(a,uint32(l3)+18))
if et<es{goto bN
}
eu=et
bO: *_u16(a,uint32(l3)+18)=uint16(eu)
ev=base.I32_extend16_s(ek)
ew=int32(*_i16(a,uint32(l3)+16))
if ew<ev{goto bP
}
ex=ew
bQ: *_u16(a,uint32(l3)+16)=uint16(ex)
ey= *_i32(a,uint32(l3))
if ey&512==0{goto bR
}
bS:if ey&4096==0{goto C
}
bU=int32(*_u16(a,uint32(c)+10))
gn= *_i32(a,uint32(b)+20)
gp= *_i32(a,uint32(b)+16)
at=gn*gp
au=0
eS=base.I64_extend_i32_s(at)
gq=base.B2i32(at<au)
if at<au{goto bT
}
aB=eS
bU:if aB==0{goto bV
}
eT=base.I64_extend_i32_s(bU)
if bU<0{goto bW
}
eU=eT
bX:gR=base.I64_div_u_s(base.I64_extend_i32_s(int32(72000))*eU+int64(uint64(aB)>>1),aB)
bV=base.I32_wrap_i64(gR)
bY:ez=bU>>31|1
if at<au{goto bZ
}
eA=ez
b0:if eA<0{goto b1
}
bW=bV
b2:gr=int32(*_u16(a,uint32(c)+8))
if gr==bW&65535{goto C
}
*_u16(a,uint32(c)+8)=uint16(bW)
C:gs= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=gs|1024
goto a
bh:v=v+1
goto bf
bj:bC=dN
goto y
bn:w=w+1
goto bl
bp:bI=dU
goto z
bt:x=x+1
goto br
bw:aq=32767
goto A
bx:d7=0-aq
goto by
bB:y=y+1
goto bz
bE:as=32767
goto B
bF:eg=0-as
goto bG
bH:em=L
goto bI
bJ:eo=L
goto bK
bL:er=ep
goto bM
bN:eu=es
goto bO
bP:ex=ev
goto bQ
bR: *_u16(a,uint32(c)+10)=uint16(ej)
goto bS
bT:aB=0-eS
goto bU
bV:bV=2147483647
goto bY
bW:eU=0-eT
goto bX
bZ:eA=0-ez
goto b0
b1:bW=au-bV
goto b2
ak:eG=eB
eH=0
goto am
an:f=3
goto c
ao:f=183
goto c
ax:ay= *_i32(a,uint32(b)+60)
gB= *_i32(a,uint32(b)+56)
if ay!=gB{goto b3
}
gD= *_i32(a,uint32(b)+64)
eM=Fn30732(m,e,36,ay,ay+4,gD,d+8)
a=m.M
gE=m.ExcPending
if gE!=0{goto b
}
*_i32(a,uint32(b)+64)=eM
eN= *_i32(a,uint32(d)+8)
if eN!=0{A=eN
goto d
}
gF= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=gF+4
gG= *_i32(a,uint32(b)+60)
eO=eM
az=gG
b4: *_i32(a,uint32(b)+60)=az+1
b0=eO+az*36
gH= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(b0))=gH
*_i32(a,uint32(b0)+4)=az
b1=b0
goto n
b3:gC= *_i32(a,uint32(b)+64)
eO=gC
az=ay
goto b4
}
func Fn33393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var s,bu,b,t,bv,bw,ad,ae,bx,af,E,ag,ah,ai,by,A int32
var g,bz,bA,u,bB,aj,f,F,bC,bD,ak,o,v,G,h,B int32
var al,bE,am,an,bF,ao,U,bG,ap,aq,ar,as,at,au,av,bH int32
var aw,c,bI,bJ,bK,w,H,i,C,ax,bL,ay,az,bM,aA,V int32
var bN,aB,aC,aD,aE,aF,aG,aH,bO,aI,d,bP,bQ,bR,bS,W int32
var p,x,I,J,e,aJ,aK,aL,bT,aM,K,q,aN,bU,bV,aO int32
var aP,bW,aQ,X,L,bX,aR,aS,bY,bZ,b0,b1,b2,aT,k,r int32
var D,Y,j,b3,b4,aU,aV,b5,aW,b6,aX,b7,Z,b8,y,b9 int32
var aY,N,aZ,a0,aa,a1,a2,ca,cb,cc,cd,ce,cf,O,a3,z int32
var a4,P,a5,a6,a7,a8,a9,cg,ch,ci,cj,ck,cl,Q,cm,ba int32
var bb,cn,ab,bc,bd,be,ac,bf,bg,R,S,bh,bi,co,cp,bj int32
var l,bk,bl,bm,bn,bo,bp,cq,cr,cs,ct,cu,cv,n int32
var bq,br,bs,bt,T int64
_,_,_,_,_,_=cc,ce,ci,ck,cs,cu
s=0
bu=m.G0
b=bu-1008
m.G0=b
if base.B2i32(l1==l3)&base.B2i32(l2==l4)!=0{n=s
goto e
}
if 0<=l2{goto p
}
ae=int32(*_u8(a,uint32(l1)))
bx=int32(*_u8(a,uint32(l3)))
if ae!=bx{A=s
goto g
}
af=1
E=s
ag=ae
q:if ag&255==0{n=s
goto e
}
ah=E+1
ai=int32(*_u8(a,uint32(E+(l1+af))))
by=int32(*_u8(a,uint32(E+(l3+af))))
if ai==by{E=ah
ag=ai
goto q
}
A=ah
g: *_i32(a,uint32(b)+1004)=A
g=A
r:if 0<g{goto s
}
t:b1= *_i32(a,uint32(l0)+8)
b2=int32(*_u8(a,uint32(b1)+16))
aT=1
k=int32(uint32(b2)>>(uint(aT)%32))&aT
r=l0+8
f:D= *_i32(a,uint32(r))
Y= *_i32(a,uint32(D)+52)
if Y<0{y=D
goto h
}
j= *_i32(a,uint32(b)+1004)
if j!=l2{goto u
}
v:if l4!=j{goto w
}
x:aU=l1+j
aV=D+56
b5= *_i32(a,uint32(l0)+4)
aW= *_i32(a,uint32(b5)+52)
if 0<=l2{goto y
}
aX= -1
b7=Fn33165(m,aW,aV,Y,aU,aX,l3+j,aX)
a=m.M
Z=b7
z:if Z!= -2{Q=Z
goto j
}
b8= *_i32(a,uint32(r))
y=b8
h:b9=int32(*_u8(a,uint32(y)+16))
if b9&1==0{goto A
}
*_i32(a,uint32(b)+888)=l2
O= *_i32(a,uint32(b)+1004)
*_i32(a,uint32(b)+884)=O
*_i32(a,uint32(b)+880)=l1
*_u8(a,uint32(b)+876)=uint8(k)
a3= -1
*_i32(a,uint32(b)+872)=a3
br=0
*_i64(a,uint32(b)+864)=br
z=0
*_u8(a,uint32(b)+536)=uint8(z)
a4=40
*_i32(a,uint32(b)+532)=a4
*_i32(a,uint32(b)+520)=z
*_i32(a,uint32(b)+896)=O
*_i32(a,uint32(b)+892)=z
*_i32(a,uint32(b)+528)=b+544
P= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+512)=P
a5=25889740
*_i32(a,uint32(b)+504)=a5
a6= *_i32(a,uint32(P))
*_i32(a,uint32(b)+508)=a6
a7=26254004
*_i32(a,uint32(b)+908)=a7
a8= *_i32(a,uint32(P)+24)
a9=2
*_u16(a,uint32(b)+912)=uint16(a9)
*_i32(a,uint32(b)+904)=a8
*_i32(a,uint32(b)+392)=l4
*_i32(a,uint32(b)+388)=O
*_i32(a,uint32(b)+384)=l3
*_u8(a,uint32(b)+380)=uint8(k)
*_i32(a,uint32(b)+376)=a3
*_i64(a,uint32(b)+368)=br
*_u8(a,uint32(b)+40)=uint8(z)
*_i32(a,uint32(b)+36)=a4
*_i32(a,uint32(b)+32)=b+48
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+16)=P
*_i32(a,uint32(b)+12)=a6
*_u16(a,uint32(b)+416)=uint16(a9)
*_i32(a,uint32(b)+412)=a7
*_i32(a,uint32(b)+408)=a8
*_i32(a,uint32(b)+400)=O
*_i32(a,uint32(b)+396)=z
*_i32(a,uint32(b)+8)=a5
cg=Fn33360(m,b+504,b+8,y,l5)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=Fn33949(m,b+8)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck=Fn33949(m,b+504)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Q=cg
j:if Q!=0{n=Q
goto e
}
cm= *_i32(a,uint32(r))
ba= *_i32(a,uint32(cm)+16)
if ba<61440{goto B
}
bb=0
cn= *_i32(a,uint32(l5))
if bb<cn{n=bb
goto e
}
ab= *_i32(a,uint32(b)+1004)
bc=l3+ab
bd=l1+ab
be=0
if be<l2{goto C
}
ac=be
D:bf=l2-ac
bg=l4-ac
R= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(R)+24)
if ba&1==0{goto E
}
bj=25881476
*_i32(a,uint32(b)+504)=bj
bt=4294967295
*_i64(a,uint32(b)+520)=bt
*_i32(a,uint32(b)+912)=bf
l=0
*_i32(a,uint32(b)+908)=l
*_i32(a,uint32(b)+904)=bd
*_u8(a,uint32(b)+900)=uint8(l)
bk= -1
*_i32(a,uint32(b)+896)=bk
T=0
*_i64(a,uint32(b)+888)=T
*_u8(a,uint32(b)+560)=uint8(l)
bl=40
*_i32(a,uint32(b)+556)=bl
*_i32(a,uint32(b)+544)=l
*_i32(a,uint32(b)+536)=R
*_i32(a,uint32(b)+928)=S
*_i64(a,uint32(b)+916)=T
bm= *_i32(a,uint32(R))
bn=2
*_u16(a,uint32(b)+936)=uint16(bn)
*_i32(a,uint32(b)+552)=b+568
*_i32(a,uint32(b)+532)=bm
bo=26254004
*_i32(a,uint32(b)+932)=bo
bp=25889740
*_i32(a,uint32(b)+528)=bp
*_i32(a,uint32(b)+416)=bg
*_i32(a,uint32(b)+412)=l
*_i32(a,uint32(b)+408)=bc
*_u8(a,uint32(b)+404)=uint8(l)
*_i32(a,uint32(b)+400)=bk
*_i64(a,uint32(b)+392)=T
*_u8(a,uint32(b)+64)=uint8(l)
*_i32(a,uint32(b)+60)=bl
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+48)=l
*_i32(a,uint32(b)+40)=R
*_i32(a,uint32(b)+36)=bm
*_i32(a,uint32(b)+8)=bj
*_i64(a,uint32(b)+24)=bt
*_u16(a,uint32(b)+440)=uint16(bn)
*_i32(a,uint32(b)+436)=bo
*_i32(a,uint32(b)+432)=S
*_i64(a,uint32(b)+420)=T
*_i32(a,uint32(b)+32)=bp
cq=Fn33388(m,S,b+504,b+8)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(b)+8)=25881476
cs=Fn33949(m,b+32)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(b)+504)=25881476
cu=Fn33949(m,b+528)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
n=cq
e:m.G0=b+1008
return n
p:if l2!=0{goto F
}
G: *_i32(a,uint32(b)+1004)=l2
if l4!=l2{g=l2
goto r
}
n=s
goto e
F:t=s
H:if l4==t{goto I
}
bv=int32(*_u8(a,uint32(l1+t)))
bw=int32(*_u8(a,uint32(l3+t)))
if bv!=bw{A=t
goto g
}
ad=t+1
if l2!=ad{t=ad
goto H
}
goto G
I:A=l4
goto g
s:if l2!=g{goto J
}
K:if g==l4{f=l4
goto k
}
bA=int32(*_i8(a,uint32(l3+g)))
if bA<= -65{goto l
}
f=g
k:F=l0+8
bC= *_i32(a,uint32(l0)+8)
bD=int32(*_u8(a,uint32(bC)+16))
ak=1
o=int32(uint32(bD)>>(uint(ak)%32))&ak
if l2!=f{goto L
}
M:if l4==f{k=o
r=F
goto f
}
w=int32(*_i8(a,uint32(l3+f)))
H=w&255
if 0<=w{goto N
}
i=65533
C=f+1
if C==l4{d=i
goto c
}
if 4294967264<=uint32(w){goto O
}
if uint32(w)<4294967234{d=i
goto c
}
aG=C
aH=H&31
P:bO=int32(*_u8(a,uint32(l3+aG)))
aI=(bO^ -128)&255
if 63<uint32(aI){d=i
goto c
}
d=aH<<6|aI
c:bP= *_i32(a,uint32(l0)+4)
bQ=Fn33043(m,bP,d,o)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{k=o
r=F
goto f
}
m:bS= *_i32(a,uint32(b)+1004)
W=bS-1
*_i32(a,uint32(b)+1004)=W
p=int32(*_u8(a,uint32(l1+W)))
if base.I32_extend8_s(p)<0{goto Q
}
aR=p
aS=W
R:if aS<=0{k=o
r=F
goto f
}
bY= *_i32(a,uint32(l0)+4)
bZ=Fn33043(m,bY,aR,o)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{goto m
}
k=o
r=F
goto f
n: *_i32(a,uint32(b)+1004)=0
goto t
l:if g==1{goto n
}
u=g-1
S:bB=int32(*_i8(a,uint32(l1+u)))
if bB< -64{goto T
}
*_i32(a,uint32(b)+1004)=u
f=u
goto k
J:bz=int32(*_i8(a,uint32(l1+g)))
if bz< -64{goto l
}
goto K
T:aj=1
if 3<=u+aj{u=u-aj
goto S
}
goto n
L:v=int32(*_i8(a,uint32(l1+f)))
G=v&255
if 0<=v{goto U
}
h=65533
B=f+1
if B==l2{c=h
goto d
}
if 4294967264<=uint32(v){goto V
}
if uint32(v)<4294967234{c=h
goto d
}
au=B
av=G&31
W:bH=int32(*_u8(a,uint32(l1+au)))
aw=(bH^ -128)&255
if 63<uint32(aw){c=h
goto d
}
c=av<<6|aw
d:bI= *_i32(a,uint32(l0)+4)
bJ=Fn33043(m,bI,c,o)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=0{goto m
}
goto M
U:c=G
goto d
V:if uint32(v)<=4294967279{goto X
}
if 4294967284<uint32(v){c=h
goto d
}
an=int32(*_u8(a,uint32(l1+B)))
bF=int32(*_i8(a,uint32(int32(uint32(an)>>4))+uint32(_consts[136])))
ao=G-240
if int32(uint32(bF)>>(uint(ao)%32))&1==0{c=h
goto d
}
U=f+2
if U==l2{c=h
goto d
}
bG=int32(*_u8(a,uint32(l1+U)))
ap=bG^ -128
if 63<uint32(ap&255){c=h
goto d
}
aq=ap
ar=an&63|ao<<6
as=U
Y:at=as+1
if at==l2{c=h
goto d
}
au=at
av=aq&255|ar<<6
goto W
X:al=G&15
bE=int32(*_u8(a,uint32(al)+uint32(_consts[137])))
am=int32(*_u8(a,uint32(l1+B)))
if int32(uint32(bE)>>(uint(int32(uint32(am)>>5))%32))&1==0{c=h
goto d
}
aq=am&63
ar=al
as=B
goto Y
a:return 0
N:d=H
goto c
O:if uint32(w)<=4294967279{goto Z
}
if 4294967284<uint32(w){d=i
goto c
}
az=int32(*_u8(a,uint32(l3+C)))
bM=int32(*_i8(a,uint32(int32(uint32(az)>>4))+uint32(_consts[136])))
aA=H-240
if int32(uint32(bM)>>(uint(aA)%32))&1==0{d=i
goto c
}
V=f+2
if V==l4{d=i
goto c
}
bN=int32(*_u8(a,uint32(l3+V)))
aB=bN^ -128
if 63<uint32(aB&255){d=i
goto c
}
aC=aB
aD=az&63|aA<<6
aE=V
aa:aF=aE+1
if aF==l4{d=i
goto c
}
aG=aF
aH=aC&255|aD<<6
goto P
Z:ax=H&15
bL=int32(*_u8(a,uint32(ax)+uint32(_consts[137])))
ay=int32(*_u8(a,uint32(l3+C)))
if int32(uint32(bL)>>(uint(int32(uint32(ay)>>5))%32))&1==0{d=i
goto c
}
aC=ay&63
aD=ax
aE=C
goto aa
Q:x=b+1004
if p&192!=128{goto b
}
I= *_i32(a,uint32(x))
if I<=0{goto b
}
J=I-1
e=int32(*_u8(a,uint32(l1+J)))
if uint32((e+62)&255)<=50{goto ab
}
if J<=0{goto b
}
if-65<base.I32_extend8_s(e){goto b
}
aM=p&63
K=I-2
q=int32(*_u8(a,uint32(l1+K)))
if uint32((q+32)&255)<=20{goto ac
}
if K<=0{goto b
}
if-65<base.I32_extend8_s(q){goto b
}
aO=I-3
aP=int32(*_u8(a,uint32(l1+aO)))
if 4<uint32((aP+16)&255){goto b
}
bW=int32(*_u8(a,uint32(int32(uint32(q)>>4))+uint32(_consts[138])))
aQ=aP&7
if int32(uint32(bW)>>(uint(aQ)%32))&1==0{goto b
}
*_i32(a,uint32(x))=aO
X=q<<12&258048|aQ<<18|(e<<6&4032|aM)
o:L=X
i:bX= *_i32(a,uint32(b)+1004)
aR=L
aS=bX
goto R
ad:X=65533
goto o
b:goto ad
ab:if uint32(e)<=223{goto ae
}
if uint32(e)<=239{goto af
}
aK=e&7
aL=int32(uint32(p)>>4)&11+26275337
ag:bT=int32(*_u8(a,uint32(aL)))
if int32(uint32(bT)>>(uint(aK)%32))&1==0{goto b
}
*_i32(a,uint32(x))=J
L=65533
goto i
ae: *_i32(a,uint32(x))=J
L=p&63|e<<6-12288
goto i
af:aJ=5
aK=int32(uint32(p)>>(uint(aJ)%32))&aJ
aL=e&15+9432376
goto ag
ac:if uint32(q)<=239{goto ah
}
bV=int32(*_u8(a,uint32(int32(uint32(e)>>4))+uint32(_consts[138])))
if int32(uint32(bV)>>(uint(q&7)%32))&1==0{goto b
}
*_i32(a,uint32(x))=K
L=65533
goto i
ah:aN=q&15
bU=int32(*_u8(a,uint32(aN)+uint32(_consts[137])))
if int32(uint32(bU)>>(uint(int32(uint32(e)>>5))%32))&1==0{goto b
}
*_i32(a,uint32(x))=K
X=e<<6&4032|aN<<12|aM
goto o
u:b3=int32(*_u8(a,uint32(l1+j)))
if 197<uint32(b3){y=D
goto h
}
goto v
w:b4=int32(*_u8(a,uint32(l3+j)))
if 197<uint32(b4){y=D
goto h
}
goto x
y:b6=Fn33165(m,aW,aV,Y,aU,l2-j,l3+j,l4-j)
a=m.M
Z=b6
goto z
A: *_u8(a,uint32(b)+876)=uint8(k)
aY= -1
*_i32(a,uint32(b)+872)=aY
bq=0
*_i64(a,uint32(b)+864)=bq
N=0
*_u8(a,uint32(b)+536)=uint8(N)
aZ=40
*_i32(a,uint32(b)+532)=aZ
*_i32(a,uint32(b)+520)=N
*_i32(a,uint32(b)+888)=l2
a0= *_i32(a,uint32(b)+1004)
*_i32(a,uint32(b)+884)=a0
*_i32(a,uint32(b)+880)=l1
*_i32(a,uint32(b)+528)=b+544
aa= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+512)=aa
a1=25889812
*_i32(a,uint32(b)+504)=a1
a2= *_i32(a,uint32(aa))
*_i32(a,uint32(b)+508)=a2
*_u8(a,uint32(b)+380)=uint8(k)
*_i32(a,uint32(b)+376)=aY
*_i64(a,uint32(b)+368)=bq
*_u8(a,uint32(b)+40)=uint8(N)
*_i32(a,uint32(b)+36)=aZ
*_i32(a,uint32(b)+32)=b+48
*_i32(a,uint32(b)+24)=N
*_i32(a,uint32(b)+16)=aa
*_i32(a,uint32(b)+12)=a2
*_i32(a,uint32(b)+392)=l4
*_i32(a,uint32(b)+388)=a0
*_i32(a,uint32(b)+384)=l3
*_i32(a,uint32(b)+8)=a1
ca=Fn33360(m,b+504,b+8,y,l5)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=Fn33034(m,b+8)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce=Fn33034(m,b+504)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Q=ca
goto j
B:n=0
goto e
C:ac=ab
goto D
E: *_i32(a,uint32(b)+536)=bf
bh=0
*_i32(a,uint32(b)+532)=bh
*_i32(a,uint32(b)+528)=bd
bi=25881396
*_i32(a,uint32(b)+504)=bi
bs=4294967295
*_i64(a,uint32(b)+520)=bs
*_i32(a,uint32(b)+40)=bg
*_i32(a,uint32(b)+36)=bh
*_i32(a,uint32(b)+32)=bc
*_i32(a,uint32(b)+8)=bi
*_i64(a,uint32(b)+24)=bs
co=Fn33388(m,S,b+504,b+8)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
n=co
goto e
}
func Fn34850(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Y,Z,aa,A,ab,ac,ad,q,ae,af,ag,ah,o,ai,B,C int32
var aj,i,ak,D,al,E,am,an,e,ao,F,ap,aq,ar,as,at int32
var au,p,G,g,k,av,aw,ax,ay,H,az,aA,aB,aC,I,aD int32
var r,aE,J,aF,K,aG,aH,l,aI,L,s,N,aJ,aK,d,aL int32
var aM,t,aN,aO,aP,aQ,O,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,j,u,P,Q,a2,a3,a4,a5,a6,v,a7,w,a8,f int32
var a9,ba,R,x,b,bb,bc,bd,be,bf,bg,h,bh,bi,bj,bk int32
var bl,bm,S,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,T,y,bx int32
var U,V,by,c,bz,W,bA,bB,bC,bD,X,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,z,n,bP int32
_=af
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
m.G0=aa-32
A=0
ab= *_i32(a,uint32(l4))
if A<ab{z=A
goto e
}
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(ac)+12)
q=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=base.B2i32(q!=l3)
if q!=l3{goto k
}
ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(ag)+20)
o=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
B=l1+1
if B!=l2{g=B
k=o
goto g
}
C=0
aj=m.G0
i=aj-16
m.G0=i
ak= *_i32(a,uint32(l4))
if ak<=C{goto l
}
G=C
m:m.G0=i+16
n=G
c:bP=m.G0
m.G0=bP+32
return n
j:base.Wasm_trap_unreachable()
for{}
e:n=z
goto c
g:av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(av)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,l3)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
H=l2-1
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(az)+16)
aB=m.T0[aA].(func(*base.Module,int32,int32,int32)int32)(m,l0,H,l3)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
I= *_i32(a,uint32(l0))
if aB==ax{goto n
}
a6= *_i32(a,uint32(I)+28)
v=m.T0[a6].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,l2,l3)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
w=Fn34852(m,l0,g,l2,l3,v,l4)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
f=Fn34278(m,28)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if f==0{goto o
}
if w!=0{goto p
}
R=0
q:x=0
*_i32(a,uint32(f)+16)=x
*_u8(a,uint32(f)+12)=uint8(x)
*_i32(a,uint32(f)+8)=x
*_i32(a,uint32(f)+24)=w
*_i32(a,uint32(f)+20)=v
*_i32(a,uint32(f))=25989684
*_i32(a,uint32(f)+4)=v*37+R+597268342
b=f
r:if q!=l3{goto s
}
if b==0{goto t
}
bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(bb)+40)
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,l0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto u
}
h=Fn34278(m,24)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if h==0{goto v
}
bi= *_i32(a,uint32(l4))
if 0<bi{goto w
}
bm= *_i32(a,uint32(l0)+4)
S=Fn35263(m,bm,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if S==0{goto x
}
bu= *_i32(a,uint32(b))
bv= *_i32(a,uint32(bu)+4)
m.T0[bv].(func(*base.Module,int32))(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
T= *_i32(a,uint32(S)+8)
if T!=0{y=T
goto h
}
i:U=0
V= -1232566318
y: *_i32(a,uint32(h)+20)=U
*_i32(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=k
by=1
*_u8(a,uint32(h)+12)=uint8(by)
*_i32(a,uint32(h))=25989288
*_i32(a,uint32(h)+4)=V+k
c=h
b:bz= *_i32(a,uint32(l4))
if 0<bz{goto z
}
if c==0{goto A
}
bD= *_i32(a,uint32(l0)+4)
X=Fn35263(m,bD,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if X!=0{goto B
}
bJ= *_i32(a,uint32(l0)+4)
Fn35256(m,bJ,c,1,l4)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l4))
if bL<=0{goto C
}
bM= *_i32(a,uint32(c))
bN= *_i32(a,uint32(bM)+4)
m.T0[bN].(func(*base.Module,int32))(m,c)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
D:z=0
goto e
a:return 0
k:g=l1
k=0
goto g
l: *_i32(a,uint32(i)+8)=0
*_i32(a,uint32(i))=25989144
*_i32(a,uint32(i)+12)=o
D=o+41383797
*_i32(a,uint32(i)+4)=D
al= *_i32(a,uint32(l0)+4)
E=Fn35263(m,al,i)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if E!=0{goto E
}
e=Fn34278(m,16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if e==0{goto F
}
F=0
*_i32(a,uint32(e)+8)=F
*_i32(a,uint32(e)+4)=D
*_i32(a,uint32(e)+12)=o
*_i32(a,uint32(e))=25989144
ap= *_i32(a,uint32(l0)+4)
Fn35256(m,ap,e,1,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l4))
if ar<=0{goto G
}
as= *_i32(a,uint32(e))
at= *_i32(a,uint32(as)+4)
m.T0[at].(func(*base.Module,int32))(m,e)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
p=F
f:G=p
goto m
E:an= *_i32(a,uint32(E)+8)
p=an
goto f
F: *_i32(a,uint32(l4))=7
p=0
goto f
G:p=e
goto f
n:aD= *_i32(a,uint32(I)+24)
r=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,H,l3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
J=Fn34850(m,l0,g,l2,r,l4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
K=r-l3
aG= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(aG)+52)
l=m.T0[aH].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if l<K{goto H
}
P=J
Q=K
I:a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(a2)+56)
a4=m.T0[a3].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,l3,Q,P)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
b=a4
goto r
H:L=0
s=r
N=J
J:aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ)+56)
d=m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,s+(L-l),l,N)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l4))
if 0<aM{goto K
}
if d==0{goto L
}
aQ= *_i32(a,uint32(l0)+4)
O=Fn35263(m,aQ,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if O!=0{goto M
}
aW= *_i32(a,uint32(l0)+4)
Fn35256(m,aW,d,1,l4)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l4))
if aY<=0{goto N
}
aZ= *_i32(a,uint32(d))
a0= *_i32(a,uint32(aZ)+4)
m.T0[a0].(func(*base.Module,int32))(m,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
O:j=0
d:u=s-l
if l<L-l3+u{s=u
N=j
goto J
}
P=j
Q=u-l3
goto I
K:t=0
if d==t{j=t
goto d
}
aN= *_i32(a,uint32(d))
aO= *_i32(a,uint32(aN)+4)
m.T0[aO].(func(*base.Module,int32))(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
j=t
goto d
L: *_i32(a,uint32(l4))=7
goto O
M:aS= *_i32(a,uint32(d))
aT= *_i32(a,uint32(aS)+4)
m.T0[aT].(func(*base.Module,int32))(m,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(O)+8)
j=aV
goto d
N:j=d
goto d
o:c=0
goto b
p:ba= *_i32(a,uint32(w)+4)
R=ba
goto q
s:c=b
goto b
t:c=b
goto b
u: *_i32(a,uint32(b)+16)=k
bf=1
*_u8(a,uint32(b)+12)=uint8(bf)
bg= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bg*37+k
c=b
goto b
v:c=0
goto b
h:bx= *_i32(a,uint32(y)+4)
U=y
V=bx*37-1232566318
goto y
w:bj= *_i32(a,uint32(b))
bk= *_i32(a,uint32(bj)+4)
m.T0[bk].(func(*base.Module,int32))(m,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto i
x:bo= *_i32(a,uint32(l0)+4)
Fn35256(m,bo,b,1,l4)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(l4))
if bq<=0{y=b
goto h
}
br= *_i32(a,uint32(b))
bs= *_i32(a,uint32(br)+4)
m.T0[bs].(func(*base.Module,int32))(m,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto i
z:W=0
if c==W{z=W
goto e
}
bA= *_i32(a,uint32(c))
bB= *_i32(a,uint32(bA)+4)
m.T0[bB].(func(*base.Module,int32))(m,c)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
n=0
goto c
A: *_i32(a,uint32(l4))=7
goto D
B:bF= *_i32(a,uint32(c))
bG= *_i32(a,uint32(bF)+4)
m.T0[bG].(func(*base.Module,int32))(m,c)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(X)+8)
n=bI
goto c
C:n=c
goto c
}
func Fn34852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,ay,az,aA,f,aB,aC,aD,aE,aF,u,v,w,x,H,y int32
var aG,aH,l,aI,aJ,aK,aL,aM,aN,aO,I,z,aP,aQ,aR,aS int32
var J,K,i,aT,b,aU,A,L,N,n,o,p,q,e,O,aV int32
var aW,j,aX,aY,aZ,d,a0,a1,a2,a3,a4,a5,a6,P,a7,Q int32
var R,S,a8,a9,T,B,ba,U,V,W,bb,bc,X,bd,Y,Z int32
var aa,be,bf,r,bg,bh,bi,bj,bk,bl,bm,ab,bn,ac,ad,ae int32
var bo,bp,af,C,bq,ag,ah,ai,br,bs,aj,bt,ak,al,bu,bv int32
var bw,bx,by,am,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,s int32
var an,D,E,ao,t,c,bK,ap,F,bL,aq,bM,ar,as,at,au int32
var bN,bO,bP,bQ,G,bR,bS,av,bT,bU,bV,bW,bX,bY,bZ,b0 int32
var b1,b2,b3,g,aw,ax,k int32
h=0
ay=m.G0
az=m.G4
if ay-az<65536{goto h
}
aA=m.G0
f=aA-96
m.G0=f
aB= *_i32(a,uint32(l5))
if 0<aB{k=h
goto b
}
aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+44)
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE<l4{goto i
}
J=l1
K=l4
i=h
j:aT= *_i32(a,uint32(l5))
if 0<aT{k=h
goto b
}
b=Fn34278(m,72)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if b!=0{goto k
}
*_i32(a,uint32(l5))=7
k=h
b:m.G0=f+96
return k
h:base.Wasm_trap_unreachable()
for{}
a:return 0
i:u=l1
v=l4
w=f- -64
x=f
H=h
l:y=base.I32_div_s(v,int32(2))
aG= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(aG)+32)
l=m.T0[aH].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,u,l3,y)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ)+16)
aL=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,l0,l,l3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_u16(a,uint32(w))=uint16(aL)
aN=Fn34852(m,l0,u,l,l3,y,l5)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(x))=aN
I=H+1
z=v-y
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP)+44)
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR<z{u=l
v=z
w=w+2
x=x+4
H=I
goto l
}
J=l
K=z
i=I
goto j
k: *_i32(a,uint32(b)+36)=0
*_i64(a,uint32(b)+4)=4473924
*_i32(a,uint32(b))=25989444
A=1
L=K-A
if L<=A{goto m
}
N=L
n:n=b+40
o=b+16
p=b+60
q=l3+1
e=J
O=N
o:aV= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(aV)+16)
j=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,l0,e,l3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY)+36)
d=m.T0[aZ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e+1,l3,j)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if e!=d-1{goto d
}
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(a1)+12)
a3=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,l0,e)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=q{goto d
}
a5= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(a5)+20)
P=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,l0,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Q= *_i32(a,uint32(b)+36)
R=Q<<2
*_i32(a,uint32(n+R))=P
S=1
*_u16(a,uint32(p+Q<<(uint(S)%32)))=uint16(j)
*_i32(a,uint32(R+o))=0
a8= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=a8+S
a9= *_i32(a,uint32(b)+4)
T=37
Z=P+(a9*T+j)*T
p: *_i32(a,uint32(b)+4)=Z
aa=O-1
if aa!=0{e=d
O=aa
goto o
}
be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+16)
r=m.T0[bf].(func(*base.Module,int32,int32,int32)int32)(m,l0,d,l3)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if d!=l2-1{goto e
}
bh= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(bh)+12)
bj=m.T0[bi].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=q{goto e
}
bl= *_i32(a,uint32(l0))
bm= *_i32(a,uint32(bl)+20)
ab=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ac= *_i32(a,uint32(b)+36)
ad=ac<<2
*_i32(a,uint32(n+ad))=ab
ae=1
*_u16(a,uint32(p+ac<<(uint(ae)%32)))=uint16(r)
*_i32(a,uint32(ad+o))=0
bo= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=bo+ae
bp= *_i32(a,uint32(b)+4)
af=37
al=ab+(bp*af+r)*af
q: *_i32(a,uint32(b)+4)=al
bu= *_i32(a,uint32(l5))
if 0<bu{goto r
}
by= *_i32(a,uint32(l0)+4)
am=Fn35263(m,by,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if am!=0{goto s
}
bE= *_i32(a,uint32(l0)+4)
Fn35256(m,bE,b,1,l5)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l5))
if bG<=0{s=b
goto f
}
bH= *_i32(a,uint32(b))
bI= *_i32(a,uint32(bH)+4)
m.T0[bI].(func(*base.Module,int32))(m,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
t:s=0
f:if i<=0{k=s
goto b
}
an=1
D=i<<(uint(an)%32)+f+62
E=i<<2+f-4
ao=i+an
t=s
u:c=Fn34278(m,28)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if c!=0{goto v
}
G=0
bR= *_i32(a,uint32(l5))
if G<bR{g=G
goto c
}
*_i32(a,uint32(l5))=7
g=G
c:aw=1
ax=ao-aw
if uint32(aw)<uint32(ax){D=D-2
E=E-4
ao=ax
t=g
goto u
}
k=g
goto b
m:N=A
goto n
d:B=Fn34850(m,l0,e,d,q,l5)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
U= *_i32(a,uint32(b)+36)
V=U<<2
*_i32(a,uint32(n+V))=0
W=1
*_u16(a,uint32(p+U<<(uint(W)%32)))=uint16(j)
*_i32(a,uint32(V+o))=B
bb= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=bb+W
if B!=0{goto w
}
X=0
x:bd= *_i32(a,uint32(b)+4)
Y=37
Z=X+(bd*Y+j)*Y
goto p
w:bc= *_i32(a,uint32(B)+4)
X=bc
goto x
e:C=Fn34850(m,l0,d,l2,q,l5)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
ag= *_i32(a,uint32(b)+36)
ah=ag<<2
*_i32(a,uint32(n+ah))=0
ai=1
*_u16(a,uint32(p+ag<<(uint(ai)%32)))=uint16(r)
*_i32(a,uint32(ah+o))=C
br= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=br+ai
if C!=0{goto y
}
aj=0
z:bt= *_i32(a,uint32(b)+4)
ak=37
al=aj+(bt*ak+r)*ak
goto q
y:bs= *_i32(a,uint32(C)+4)
aj=bs
goto z
r:bv= *_i32(a,uint32(b))
bw= *_i32(a,uint32(bv)+4)
m.T0[bw].(func(*base.Module,int32))(m,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto t
s:bA= *_i32(a,uint32(b))
bB= *_i32(a,uint32(bA)+4)
m.T0[bB].(func(*base.Module,int32))(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(am)+8)
s=bD
goto f
g:g=0
goto c
A:bS= *_i32(a,uint32(l0)+4)
av=Fn35263(m,bS,c)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if av!=0{goto B
}
bY= *_i32(a,uint32(l0)+4)
Fn35256(m,bY,c,1,l5)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l5))
if b0<=0{goto C
}
b1= *_i32(a,uint32(c))
b2= *_i32(a,uint32(b1)+4)
m.T0[b2].(func(*base.Module,int32))(m,c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto g
v:ap=0
F= *_i32(a,uint32(E))
if F!=0{goto D
}
aq=ap
E:if t!=0{goto F
}
ar=ap
G:as=int32(*_u16(a,uint32(D)))
at=0
*_i32(a,uint32(c)+8)=at
*_i32(a,uint32(c)+24)=t
*_i32(a,uint32(c)+20)=F
*_u16(a,uint32(c)+16)=uint16(as)
*_i32(a,uint32(c))=25989592
au=37
*_i32(a,uint32(c)+4)=(as*au+aq)*au+ar-195751071
bN= *_i32(a,uint32(l5))
if bN<=at{goto A
}
bO= *_i32(a,uint32(c))
bP= *_i32(a,uint32(bO)+4)
m.T0[bP].(func(*base.Module,int32))(m,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto g
D:bL= *_i32(a,uint32(F)+4)
aq=bL
goto E
F:bM= *_i32(a,uint32(t)+4)
ar=bM
goto G
B:bU= *_i32(a,uint32(c))
bV= *_i32(a,uint32(bU)+4)
m.T0[bV].(func(*base.Module,int32))(m,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(av)+8)
g=bX
goto c
C:g=c
goto c
}
func Fn35479(m*base.Module,l0 int32,l1 int32){a:=m.M
var aO,ck,b,i,cl,aP,cm,aQ,cn,co,aR,cp,aj,cq,cr,aS int32
var S,cs,T,ct,cu,U,ak,cv,aT,e,f,cw,aU,cx,cy,cz int32
var w,V,aV,cA,cB,cC,x,aW,cD,cE,cF,cG,cH,cI,j,g int32
var r,cJ,cK,cL,cM,aX,cN,cO,aY,cP,aZ,cQ,cR,cS,a0,cT int32
var cU,a1,cV,a2,cW,cX,cY,a3,cZ,c0,a4,c1,a5,c2,c3,c4 int32
var a6,c5,c6,a7,c7,a8,c8,a9,c9,da,al,ba,db,dc,bb,bc int32
var bd,dd,W,de,be,bf,df,X,dg,bg,bh,am,Y,an,Z,y int32
var ao,bi,aa,bj,bk,ap,dh,bl,aq,di,dj,dk,bm,bn,bo,dl int32
var bp,dm,bq,dn,ar,z,as,do,dp,dq,h,br,at,bs,dr,o int32
var ds,s,A,bt,B,C,bu,c,p,dt,bv,du,dv,dw,D,E int32
var bw,bx,k,ab,by,bz,bA,dx,bB,dy,dz,au,bC,bD,bE,dA int32
var bF,dB,dC,F,t,bG,dD,dE,bH,dF,bI,bJ,bK,dG,dH,dI int32
var dJ,ac,bL,G,H,bM,d,I,dK,bN,dL,dM,dN,J,K,bO int32
var bP,l,ad,bQ,bR,bS,dO,bT,dP,dQ,av,bU,bV,bW,dR,bX int32
var dS,dT,L,N,dU,dV,dW,u,dX,dY,dZ,d0,aw,bY,bZ,d1 int32
var ax,ay,d2,az,q,b0,O,aA,b1,d3,d4,b2,d5,d6,b3,d7 int32
var aB,b4,aC,b5,d8,d9,ea,eb,ec,ed,ae,b6,aD,ee,P,n int32
var af,b7,aE,aF,aG,Q,b8,aH,aI,b9,ca,ef,cb,cc,cd,ce int32
var eg,cf,aJ,aK,R,eh,ei,cg,ej,ek,el,em,en,eo,ep,ag int32
var eq,aL,er,es,et,eu,ah,ai,ev,aM,aN,v,ch,ew,ci,cj int32
var ex,ey,ez,eA,eB,eC,eD,eE int32
_,_,_,_,_,_,_,_,_=dG,dI,dU,d9,eb,ev,ey,eB,eD
aO=0
ck=m.G0
b=ck-400
m.G0=b
i=Fn35408(m,b+248,l0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if l1!=0{goto q
}
aP= *_i32(a,uint32(i)+44)
if aP==0{goto z
}
cm= *_i32(a,uint32(aP)+4)
aQ=base.B2i32(cm!=0)
A:if aQ==0{goto q
}
cn= *_i32(a,uint32(i)+44)
Fn35875(m,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
q: *_i64(a,uint32(b)+240)=0
*_i32(a,uint32(b)+236)=22907
*_i32(a,uint32(b)+232)=22908
*_i32(a,uint32(b)+228)=22909
*_i32(a,uint32(b)+224)=i
aR=Fn35403(m,b+72,0,1114111)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
aj=Fn35480(m,l0,aR)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(aj)+16)
aS=base.I32_div_s(cr,int32(2))
if 0<aS{goto B
}
C:bo= *_i32(a,uint32(l0)+44)
if bo==0{goto D
}
dl= *_i32(a,uint32(bo)+4)
bp=base.B2i32(dl!=0)
E:if bp!=0{goto F
}
G:Fn35410(m,l0,i)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB=Fn35414(m,aR)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD=Fn35414(m,i)
a=m.M
eE=m.ExcPending
if eE==0{m.G0=b+400
return
}
a:return
z:aQ=0
goto A
B:S=aO
H:cs= *_i32(a,uint32(aj)+8)
T= *_i32(a,uint32(cs+S<<3))
ct= *_i32(a,uint32(aj)+8)
cu= *_i32(a,uint32(ct+S<<3+4))
U=cu-1
if l1==0{goto I
}
if U<T{goto n
}
e=T
J:f=b+224
if uint32(e)<=55295{goto K
}
if uint32(e)<=65535{goto L
}
if 1114111<uint32(e){w=3596
goto g
}
if 919551<uint32(e){w=13540
goto g
}
cy=int32(*_u16(a,uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[139])))
cz=int32(*_u16(a,uint32(int32(uint32(e)>>4)&126+cy<<1)+uint32(_consts[140])))
w=e&31+cz<<2
g:V=int32(*_u16(a,uint32(w<<1)+uint32(_consts[140])))
if V&8==0{goto M
}
x=int32(uint32(V)>>3)&8190
aW=int32(*_i16(a,uint32(x)+uint32(_consts[141])))
if aW<0{goto N
}
if e==305{goto b
}
if e!=105{goto r
}
cG= *_i32(a,uint32(f))
cH= *_i32(a,uint32(f)+4)
m.T0[cH].(func(*base.Module,int32,int32))(m,cG,73)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
b:bm=e+1
if U+1!=bm{e=bm
goto J
}
n:bn=S+1
if bn!=aS{S=bn
goto H
}
goto C
I:if U<T{goto n
}
ak=T
O:Fn34904(m,ak,b+224)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aT=ak+1
if U+1!=aT{ak=aT
goto O
}
goto n
K:cw=int32(*_u16(a,uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[140])))
w=e&31+cw<<2
goto g
L:if uint32(e)<56320{goto P
}
aU=0
Q:cx=int32(*_u16(a,uint32(int32(uint32(e)>>4)&268435454+aU)+uint32(_consts[140])))
w=e&31+cx<<2
goto g
P:aU=640
goto Q
M:if V&3==0{goto b
}
aV=base.I32_extend16_s(V)>>7
if aV==0{goto b
}
cA= *_i32(a,uint32(f))
cB= *_i32(a,uint32(f)+4)
m.T0[cB].(func(*base.Module,int32,int32))(m,cA,e+aV)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto b
r:j=x+26021906
g=aW&65535
r=g&256
if g&1!=0{goto R
}
S:if g&2!=0{goto T
}
U:if g&4!=0{goto V
}
W:if g&8!=0{goto X
}
Y:if g&16!=0{goto Z
}
aa:if g&64==0{goto b
}
bb=int32(*_u8(a,uint32(g&63)+uint32(_consts[142])))
if r==0{goto ab
}
be=j+bb<<2
bf=be+4
df=int32(*_u16(a,uint32(be)+2))
X=df&15
if g&128==0{Z=bf
y=X
goto h
}
if X==0{Z=bf
y=X
goto h
}
dg=int32(*_u8(a,uint32(g&127)+uint32(_consts[142])))
bg=2
bh=X
am=j+dg<<(uint(bg)%32)+bg
ac:Y=int32(*_u16(a,uint32(am)))
an=30
ao=Y&15<<1+am+int32(uint32(Y)>>3)&an+int32(uint32(Y)>>7)&an+int32(uint32(Y)>>11)&an+2
bi=bh
ad:aa=0
ae:bj=1
bk=aa+bj
ap=int32(*_u16(a,uint32(ao+aa<<(uint(bj)%32))))
if ap&64512!=55296{goto af
}
dh=int32(*_u16(a,uint32(ao+bk<<1)))
bl=dh+ap<<10-56613888
aq=aa+2
ag:di= *_i32(a,uint32(f))
dj= *_i32(a,uint32(f)+4)
m.T0[dj].(func(*base.Module,int32,int32))(m,di,bl)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if aq<bi{aa=aq
goto ae
}
goto b
N:if e==304{goto b
}
if e!=73{goto r
}
cD= *_i32(a,uint32(f))
cE= *_i32(a,uint32(f)+4)
m.T0[cE].(func(*base.Module,int32,int32))(m,cD,105)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto b
R:cJ= *_i32(a,uint32(f))
if r==0{goto ah
}
cL=int32(*_u16(a,uint32(x)+uint32(_consts[143])))
cM=int32(*_u16(a,uint32(x)+uint32(_consts[144])))
aX=cL<<16|cM
ai:cN= *_i32(a,uint32(f)+4)
m.T0[cN].(func(*base.Module,int32,int32))(m,cJ,aX)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto S
ah:cK=int32(*_u16(a,uint32(x)+uint32(_consts[143])))
aX=cK
goto ai
T:aY=int32(*_u8(a,uint32(g&1)+uint32(_consts[142])))
cP= *_i32(a,uint32(f))
if r!=0{goto aj
}
cS=int32(*_u16(a,uint32(j+aY<<1)))
a0=cS
ak:cT= *_i32(a,uint32(f)+4)
m.T0[cT].(func(*base.Module,int32,int32))(m,cP,a0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto U
aj:aZ=j+aY<<2
cQ=int32(*_u16(a,uint32(aZ)))
cR=int32(*_u16(a,uint32(aZ)+2))
a0=cQ<<16|cR
goto ak
V:a1=int32(*_u8(a,uint32(g&3)+uint32(_consts[142])))
cV= *_i32(a,uint32(f))
if r!=0{goto al
}
cY=int32(*_u16(a,uint32(j+a1<<1)))
a3=cY
am:cZ= *_i32(a,uint32(f)+4)
m.T0[cZ].(func(*base.Module,int32,int32))(m,cV,a3)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
goto W
al:a2=j+a1<<2
cW=int32(*_u16(a,uint32(a2)))
cX=int32(*_u16(a,uint32(a2)+2))
a3=cW<<16|cX
goto am
X:a4=int32(*_u8(a,uint32(g&7)+uint32(_consts[142])))
c1= *_i32(a,uint32(f))
if r!=0{goto an
}
c4=int32(*_u16(a,uint32(j+a4<<1)))
a6=c4
ao:c5= *_i32(a,uint32(f)+4)
m.T0[c5].(func(*base.Module,int32,int32))(m,c1,a6)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto Y
an:a5=j+a4<<2
c2=int32(*_u16(a,uint32(a5)))
c3=int32(*_u16(a,uint32(a5)+2))
a6=c2<<16|c3
goto ao
Z:a7=int32(*_u8(a,uint32(g&15)+uint32(_consts[142])))
c7= *_i32(a,uint32(f))
a8=0
if r==a8{goto ap
}
a9=j+a7<<2
c9=int32(*_u16(a,uint32(a9)))
da=int32(*_u16(a,uint32(a9)+2))
al=c9<<16|da
aq:if g&1024!=0{goto ar
}
ba=al
as:db= *_i32(a,uint32(f)+4)
m.T0[db].(func(*base.Module,int32,int32))(m,c7,ba+e)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto aa
ap:c8=int32(*_u16(a,uint32(j+a7<<1)))
al=c8
goto aq
ar:ba=a8-al
goto as
h:if y==0{goto b
}
ao=Z
bi=y
goto ad
ab:bc=j+bb<<1
bd=bc+2
dd=int32(*_u16(a,uint32(bc)))
W=dd&15
if g&128==0{Z=bd
y=W
goto h
}
if W==0{Z=bd
y=W
goto h
}
de=int32(*_u8(a,uint32(g&127)+uint32(_consts[142])))
bh=W
am=j+de<<1
goto ac
af:bl=ap
aq=bk
goto ag
D:bp=0
goto E
F:dm=2
*_u16(a,uint32(b)+12)=uint16(dm)
*_i32(a,uint32(b)+8)=26254004
bq= *_i32(a,uint32(l0)+44)
dn= *_i32(a,uint32(bq)+4)
if 0<dn{goto at
}
au:ey=Fn35521(m,b+8)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto G
at:ar=bq
z=aO
av:as=0
if z<as{h=as
goto s
}
do= *_i32(a,uint32(ar)+4)
if do<=z{h=as
goto s
}
dp= *_i32(a,uint32(ar)+12)
dq= *_i32(a,uint32(dp+z<<2))
h=dq
s:if l1!=0{goto aw
}
d9=Fn35527(m,b+8,h)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb=Fn35575(m,b+8)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *_i32(a,uint32(b)+24)
ae=int32(*_i16(a,uint32(b)+12))
if ae&2!=0{goto ax
}
b6=ed
ay:if ae&17!=0{goto az
}
aD=b6
aA:ee= *_i32(a,uint32(b)+16)
if ae<0{goto aB
}
P=ae>>5
aC:n=b+224
af=0
if aD==af{v=af
goto d
}
if uint32(P-4)<4294967294{v=af
goto d
}
b7=1
aE=73
aF=af
aD:aG=base.I32_div_s(aE+aF,int32(2))
Q=aG*10
b8=Q+26025258
aH=b8
aI=aD
b9=P+b7
aE:ca=int32(*_u16(a,uint32(aH)))
if ca==0{goto aF
}
ef=int32(*_u16(a,uint32(aI)))
cb=ef-ca
if cb!=0{aJ=cb
goto aG
}
cc=2
cd=1
ce=b9-cd
if uint32(cd)<uint32(ce){aH=aH+cc
aI=aI+cc
b9=ce
goto aE
}
if P==3{goto aH
}
eg=int32(*_u16(a,uint32(b8+P<<(uint(b7)%32))))
if eg!=0{goto aI
}
cf=0
aJ:aJ=cf
aG:if aJ!=0{ah=aJ
goto t
}
aH:aK=1
R=int32(*_u16(a,uint32(Q)+uint32(_consts[145])))
if R==0{v=aK
goto d
}
if R&64512==55296{goto aK
}
em= *_i32(a,uint32(n))
en= *_i32(a,uint32(n)+4)
m.T0[en].(func(*base.Module,int32,int32))(m,em,R)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
Fn34904(m,R,n)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
ag=int32(*_u16(a,uint32(Q)+uint32(_consts[146])))
if ag==0{v=aK
goto d
}
if ag&64512==55296{goto aL
}
aL=ag
aM:er= *_i32(a,uint32(n))
es= *_i32(a,uint32(n)+4)
m.T0[es].(func(*base.Module,int32,int32))(m,er,aL)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
Fn34904(m,aL,n)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
v=aK
d:ch=v
aN:if ch!=0{goto u
}
aO:Fn35440(m,i,b+8)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
u:ci=z+1
cj= *_i32(a,uint32(l0)+44)
ex= *_i32(a,uint32(cj)+4)
if ci<ex{ar=cj
z=ci
goto av
}
goto au
aw:br=int32(*_u16(a,uint32(h)+4))
at=base.I32_extend16_s(br)
bs=0
if br&17!=0{o=bs
goto v
}
if at&2!=0{o=h+6
goto v
}
dr= *_i32(a,uint32(h)+16)
o=dr
v:ds= *_i32(a,uint32(h)+8)
if at<0{goto aP
}
s=at>>5
aQ:A=bs
aR:if s<=A{goto u
}
bt=1
B=A+bt
C=int32(*_u16(a,uint32(o+A<<(uint(bt)%32))))
if C&64512!=55296{c=C
p=B
goto o
}
if B==s{c=C
p=B
goto o
}
bu=int32(*_u16(a,uint32(o+B<<1)))
if bu&64512!=56320{c=C
p=B
goto o
}
c=C<<10+bu-56613888
p=A+2
o:if uint32(c)<=55295{goto aS
}
if uint32(c)<=65535{goto aT
}
if 1114111<uint32(c){D=3596
goto i
}
if 919551<uint32(c){D=13540
goto i
}
dv=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[139])))
dw=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+dv<<1)+uint32(_consts[140])))
D=c&31+dw<<2
i:E=int32(*_u16(a,uint32(D<<1)+uint32(_consts[140])))
if E&8==0{goto aU
}
bw=int32(uint32(E)>>3)&8190
bx=int32(*_i16(a,uint32(bw)+uint32(_consts[141])))
if 0<=bx{goto aV
}
if c==73{goto aW
}
if c==304{F=c
goto e
}
aV:k=bx&65535
if k&512!=0{F=c
goto e
}
ab=bw+26021906
if k&16!=0{goto aX
}
by=0
aY:if by==0{goto aZ
}
bz=int32(*_u8(a,uint32(k&15)+uint32(_consts[142])))
bA=0
if k&256==bA{goto a0
}
bB=ab+bz<<2
dy=int32(*_u16(a,uint32(bB)))
dz=int32(*_u16(a,uint32(bB)+2))
au=dy<<16|dz
a1:if k&1024!=0{goto a2
}
bC=au
a3:t=bC+c
j:if t==c{A=p
goto aR
}
bG=b+8
dD=int32(*_u8(a,uint32(bG)+4))
if dD&1!=0{goto a4
}
a5:bH=0
dF= *_i32(a,uint32(b)+16)
bI=int32(*_i16(a,uint32(b)+12))
if bI<bH{goto a6
}
bJ=bI>>5
a7:if uint32(c)<65536{goto a8
}
bK= -2
a9:dG=Fn35518(m,b+8,bH,bJ,o,0,bK+p)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=Fn35532(m,b+8,t)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if p!=s{goto ba
}
bb:dW=m.G0
u=dW-16
m.G0=u
dX= *_i32(a,uint32(i)+24)
dY= *_i32(a,uint32(i)+48)
if dX|dY!=0{goto c
}
dZ=int32(*_u8(a,uint32(i)+20))
if dZ&1!=0{goto c
}
d0= *_i32(a,uint32(h)+8)
aw=int32(*_i16(a,uint32(h)+4))
if aw<0{goto bc
}
bY=aw>>5
bd:switch bY-1{case 0:goto be
case 1:goto bf
default:}
bg:b1= *_i32(a,uint32(i)+44)
if b1==0{goto c
}
d3=Fn35886(m,b1,h)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3==0{goto c
}
b2= *_i32(a,uint32(i)+36)
if b2==0{goto c
}
Fn34280(m,b2)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i64(a,uint32(i)+36)=0
c:m.G0=u+16
goto aO
aP:s=ds
goto aQ
e:t=F
goto j
aS:dt=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[140])))
D=c&31+dt<<2
goto i
aT:if uint32(c)<56320{goto bh
}
bv=0
bi:du=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+bv)+uint32(_consts[140])))
D=c&31+du<<2
goto i
bh:bv=640
goto bi
aU:if E&2==0{F=c
goto e
}
t=c+base.I32_extend16_s(E)>>7
goto j
aW:t=105
goto j
w:bE=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(bD)%32))^int64(int32(-1)))&k)+uint32(_consts[142])))
if k&256==0{goto bj
}
bF=ab+bE<<2
dB=int32(*_u16(a,uint32(bF)))
dC=int32(*_u16(a,uint32(bF)+2))
F=dB<<16|dC
goto e
bk:if k&1==0{F=c
goto e
}
bD=0
goto w
aX:by=E&2
goto aY
aZ:if k&2==0{goto bk
}
bD=1
goto w
a0:dx=int32(*_u16(a,uint32(ab+bz<<1)))
au=dx
goto a1
a2:bC=bA-au
goto a3
bj:dA=int32(*_u16(a,uint32(ab+bE<<1)))
t=dA
goto j
a4:dE=2
*_u16(a,uint32(bG)+4)=uint16(dE)
goto a5
a6:bJ=dF
goto a7
a8:bK= -1
goto a9
ba:ac=p
bl:bL=1
G=ac+bL
H=int32(*_u16(a,uint32(o+ac<<(uint(bL)%32))))
if H&64512!=55296{d=H
I=G
goto p
}
if G==s{d=H
I=G
goto p
}
bM=int32(*_u16(a,uint32(o+G<<1)))
if bM&64512!=56320{d=H
I=G
goto p
}
d=H<<10+bM-56613888
I=ac+2
p:if uint32(d)<=55295{goto bm
}
if uint32(d)<=65535{goto bn
}
if 1114111<uint32(d){J=3596
goto k
}
if 919551<uint32(d){J=13540
goto k
}
dM=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[139])))
dN=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+dM<<1)+uint32(_consts[140])))
J=d&31+dN<<2
k:K=int32(*_u16(a,uint32(J<<1)+uint32(_consts[140])))
if K&8==0{goto bo
}
bO=int32(uint32(K)>>3)&8190
bP=int32(*_i16(a,uint32(bO)+uint32(_consts[141])))
if 0<=bP{goto bp
}
if d==73{goto bq
}
if d==304{L=d
goto f
}
bp:l=bP&65535
if l&512!=0{L=d
goto f
}
ad=bO+26021906
if l&16!=0{goto br
}
bQ=0
bs:if bQ==0{goto bt
}
bR=int32(*_u8(a,uint32(l&15)+uint32(_consts[142])))
bS=0
if l&256==bS{goto bu
}
bT=ad+bR<<2
dP=int32(*_u16(a,uint32(bT)))
dQ=int32(*_u16(a,uint32(bT)+2))
av=dP<<16|dQ
bv:if l&1024!=0{goto bw
}
bU=av
bx:N=bU+d
l:dU=Fn35532(m,b+8,N)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if I!=s{ac=I
goto bl
}
goto bb
f:N=L
goto l
bm:dK=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[140])))
J=d&31+dK<<2
goto k
bn:if uint32(d)<56320{goto by
}
bN=0
bz:dL=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+bN)+uint32(_consts[140])))
J=d&31+dL<<2
goto k
by:bN=640
goto bz
bo:if K&2==0{L=d
goto f
}
N=d+base.I32_extend16_s(K)>>7
goto l
bq:N=105
goto l
x:bW=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(bV)%32))^int64(int32(-1)))&l)+uint32(_consts[142])))
if l&256==0{goto bA
}
bX=ad+bW<<2
dS=int32(*_u16(a,uint32(bX)))
dT=int32(*_u16(a,uint32(bX)+2))
L=dS<<16|dT
goto f
bB:if l&1==0{L=d
goto f
}
bV=0
goto x
br:bQ=K&2
goto bs
bt:if l&2==0{goto bB
}
bV=1
goto x
bu:dO=int32(*_u16(a,uint32(ad+bR<<1)))
av=dO
goto bv
bw:bU=bS-av
goto bx
bA:dR=int32(*_u16(a,uint32(ad+bW<<1)))
N=dR
goto l
y: *_i32(a,uint32(u)+12)=1114112
b4=1114111
if uint32(b4)<=uint32(aB){goto bC
}
aC=aB
bD: *_i32(a,uint32(u)+4)=aC
*_i32(a,uint32(u)+8)=aC+1
b5=2
Fn35442(m,i,u+4,b5,b5)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto c
be:d6= *_i32(a,uint32(h)+16)
if aw&2!=0{goto bE
}
b3=d6
bF:d7=int32(*_u16(a,uint32(b3)))
aB=d7
goto y
bf:bZ=0
d1= *_i32(a,uint32(h)+8)
ax=int32(*_i16(a,uint32(h)+4))
if ax<bZ{goto bG
}
ay=ax>>5
bH:if uint32(ay)<=uint32(bZ){O=65535
goto m
}
d2= *_i32(a,uint32(h)+16)
if ax&2!=0{goto bI
}
az=d2
bJ:q=int32(*_u16(a,uint32(az+0)))
if q&63488!=55296{O=q
goto m
}
if q&1024==0{goto bK
}
O=q
m:aA=O
bL:if 65535<aA{aB=aA
goto y
}
goto bg
bc:bY=d0
goto bd
bG:ay=d1
goto bH
bI:az=h+6
goto bJ
bK:if 1==ay{O=q
goto m
}
b0=int32(*_u16(a,uint32(az+2)))
if b0&64512!=56320{O=q
goto m
}
aA=q<<10+b0-56613888
goto bL
bE:b3=h+6
goto bF
bC:aC=b4
goto bD
ax:b6=b+14
goto ay
az:aD=0
goto aA
aB:P=ee
goto aC
bM:v=ai
goto d
t:ai=0
ev=base.B2i32(ah<ai)
if ah<ai{goto bN
}
aM=aG+1
bO:if ah<ai{goto bP
}
aN=aE
bQ:if aM<aN{aE=aN
aF=aM
goto aD
}
goto bM
aF:ah=1
goto t
aI:cf= -1
goto aJ
aK:eh= *_i32(a,uint32(n))
ei=int32(*_u16(a,uint32(Q)+uint32(_consts[146])))
cg=ei+R<<10-56613888
ej= *_i32(a,uint32(n)+4)
m.T0[ej].(func(*base.Module,int32,int32))(m,eh,cg)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
Fn34904(m,cg,n)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
ch=1
goto aN
aL:eq=int32(*_u16(a,uint32(Q)+uint32(_consts[147])))
aL=eq+(ag<<10-56613888)
goto aM
bN:aM=aF
goto bO
bP:aN=aG
goto bQ
}
func Fn36722(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bl,fc,fd,fe,e,ff,fg,ag,cu,bm,fh,cv,c,fi,cw,bn int32
var fj,fk,fl,cx,J,ah,fm,cy,cz,cA,ai,cB,K,fn,cC,fo int32
var bo,fp,cD,bp,p,L,cE,cF,cG,fq,cH,cI,fr,cJ,u,fs int32
var cK,bq,ft,cL,aj,fu,fv,N,j,fw,fx,fy,h,br,cM,bs int32
var cN,ak,cO,bt,bu,al,cP,cQ,bv,cR,am,cS,l,k,n,O int32
var fz,an,ao,bw,bx,cT,by,cU,cV,bz,P,Q,R,v,w,x int32
var ap,aq,cW,cX,bA,cY,cZ,c0,ar,as,fA,fB,bB,bC,fC,fD int32
var fE,c1,fF,c2,bD,fG,bE,fH,q,c3,c4,c5,bF,fI,c6,b int32
var c7,fJ,fK,d,c8,at,fL,fM,fN,fO,c9,fP,fQ,fR,au,fS int32
var av,fT,fU,fV,fW,da,fX,fY,db,aw,fZ,f0,f1,f2,dc,f3 int32
var f4,bG,dd,ax,f5,ay,f6,de,bH,df,az,f7,aA,f8,dg,dh int32
var bI,di,aB,f9,aC,ga,y,aD,bJ,dj,aE,gb,S,aF,gc,gd int32
var ge,gf,dk,gg,gh,bK,dl,aG,gi,T,dm,aH,U,bL,dn,do int32
var dp,gj,dq,dr,ds,dt,du,bM,dv,dw,dx,dy,gk,dz,bN,dA int32
var gl,dB,V,dC,aI,gm,W,bO,dD,aJ,gn,X,aK,Y,bP,dE int32
var dF,dG,gp,dH,dI,dJ,dK,dL,bQ,dM,dN,dO,dP,gq,dQ,bR int32
var dR,gr,r,z,gs,gt,gu,gv,gw,dS,gx,gy,A,gz,bS,g int32
var gA,dT,dU,B,i,aL,gB,dV,dW,bT,bU,C,aM,bV,bW,dX int32
var bX,aN,aO,D,dY,bY,gC,gD,gE,dZ,aP,aQ,bZ,d0,gF,d1 int32
var gG,gH,d2,d3,d4,d5,b0,d6,d7,b1,b2,d8,d9,ea,eb,o int32
var Z,E,ec,F,ed,gI,aR,ee,b3,ef,eg,gJ,eh,b4,b5,b6 int32
var ei,ej,ek,el,b7,em,en,eo,ep,b8,b9,ca,cb,cc,gK,gL int32
var eq,gM,er,aS,gN,gO,gP,gQ,es,gR,gS,et,gT,aT,eu,gU int32
var ev,gV,ew,ex,gW,gX,gY,ey,gZ,ez,g0,eA,aU,g1,g2,g3 int32
var g4,eB,g5,g6,eC,aV,g7,g8,g9,ha,eD,hb,hc,hd,he,hf int32
var hg,hh,eE,hi,hj,hk,eF,eG,hl,hm,hn,ho,hp,eH,hq,hr int32
var eI,hs,ht,hu,hv,hw,eJ,hx,hy,hz,hA,hB,hC,hD,eK,hE int32
var hF,cd,eL,aW,hG,aX,hH,ce,eM,aY,hI,aZ,hJ,cf,eN,a0 int32
var hK,a1,hL,hM,cg,eO,a2,hN,a3,hO,ch,eP,a4,hP,a5,hQ int32
var ci,eQ,a6,hR,a7,hS,cj,eR,a8,hT,a9,hU,ck,eS,ba,hV int32
var bb,hW,cl,eT,bc,hX,bd,hY,cm,eU,be,hZ,aa,cn,eV,bf int32
var h0,ab,co,eW,bg,h1,ac,eX,bh,h2,h3,h4,h5,eY,h6,h7 int32
var h8,h9,ia,ib,ic,id,ie,eZ,ig,ih,f,ii,cp,ij,e0,cq int32
var s,ad,e1,e2,ik,e3,G,il,e4,cr,im,e5,bi,in,io,ae int32
var t,ip,bj,iq,ir,e6,is,H,e7,bk,it,iu,iv,iw,e8,ix int32
var iy,cs,iz,iA,e9,fa,iB,iC,iD,af,I,ct,fb int32
_,_,_,_=fw,fB,fH,ip
bl=0
fc=m.G0
fd=m.G4
if fc-fd<65536{goto ae
}
fe=m.G0
e=fe-16
m.G0=e
if l1!=0{goto af
}
ag:ag=e+4
cu=256
bm=Fn38022(m,cu)
a=m.M
*_i32(a,uint32(ag))=bm
if bm==0{goto ah
}
fh=0
*_u8(a,uint32(bm))=uint8(fh)
cv=cu
ai: *_i32(a,uint32(ag)+4)=0
*_i32(a,uint32(ag)+8)=cv
c=Fn36625(m,l0,0)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if c!=0{goto aj
}
ak:bn= *_i32(a,uint32(l0)+804)
fj= *_i32(a,uint32(l0)+808)
if bn<fj{goto al
}
cx= -1
am:if cx!=0{goto r
}
J=l0+268
ah=bl
an:fm=int32(*_u8(a,uint32(e)+3))
if fm==0{goto ao
}
cy=e+4
cz= -1
cA= *_i32(a,uint32(l0)+808)
ai= *_i32(a,uint32(l0)+804)
if cA<=ai{bo=cz
goto s
}
cB= *_i32(a,uint32(l0)+792)
K=0
ap:fn=int32(*_u8(a,uint32(K+(cB+ai))))
if fn!=0{goto aq
}
Fn36742(m,cy)
a=m.M
fo= *_i32(a,uint32(l0)+804)
Fn36747(m,cy,cB+fo,K)
a=m.M
*_i32(a,uint32(l0)+804)=K+ai+1
bo=0
s:if bo!=0{goto r
}
fp=int32(*_i8(a,uint32(e)+3))
cD= *_i32(a,uint32(e)+4)
bp=Fn37997(m,cD)
a=m.M
p=bp+6
L=0
if c==L{N=L
goto d
}
if p==0{goto ar
}
cE= *_i32(a,uint32(c)+148)
cF=base.I32_rem_s(cE,int32(8))
if cF==0{goto as
}
cG=8-cF
*_i32(a,uint32(c)+148)=cG+cE
fq= *_i32(a,uint32(c)+152)
*_i32(a,uint32(c)+152)=fq-cG
as:cH= *_i32(a,uint32(c)+152)
if uint32(p)<=uint32(cH){goto at
}
if 1024<=uint32(p){goto au
}
aj=Fn38022(m,2048)
a=m.M
if aj==0{N=L
goto d
}
fu= *_i32(a,uint32(c)+144)
*_i32(a,uint32(c)+144)=aj
*_i32(a,uint32(aj))=fu
fv= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+156)=fv+2048
*_i32(a,uint32(c)+152)=2040-p
*_i32(a,uint32(c)+148)=bp+14
N=8+aj
d:j=N
e:if j!=0{goto av
}
aw:fy=int32(*_u8(a,uint32(e)+3))
switch fy-67{case 0:goto ax
default:bB=ah
case 13:goto ay
}
t:bC= *_i32(a,uint32(l0)+804)
fC= *_i32(a,uint32(l0)+808)
if bC<fC{goto az
}
c1= -1
aA:if c1==0{ah=bB
goto an
}
r:Fn36628(m,c)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
af= -1
I=e
f:ct=I+4
fb= *_i32(a,uint32(ct))
if fb!=26626304{goto aB
}
aC: *_i64(a,uint32(ct)+4)=0
*_i32(a,uint32(ct))=26626304
m.G0=I+16
return af
ae:base.Wasm_trap_unreachable()
for{}
af:ff= *_i32(a,uint32(l0)+276)
if ff!=0{goto aD
}
aE:Fn36632(m,l0)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
goto ag
aD: *_i32(a,uint32(l0)+276)=2
goto aE
a:return 0
ah: *_i32(a,uint32(ag))=26626304
cv=0
goto ai
aj:if l1!=0{goto aF
}
cw=6
aG: *_i32(a,uint32(c)+28)=cw
goto ak
aF:cw=7
goto aG
ao:if(base.B2i32(c==0)|(ah^-1))&1!=0{goto l
}
c2= *_i32(a,uint32(l0)+320)
if c2==0{goto l
}
bD= *_i32(a,uint32(c2)+4)
if bD==0{goto l
}
fG=Fn37997(m,bD)
a=m.M
bE=Fn36626(m,c,fG+1,0)
a=m.M
if bE!=0{goto aH
}
aI: *_i32(a,uint32(c)+136)=bE
l:q=e+4
if q!=0{goto aJ
}
u:b=e+4
c7= *_i32(a,uint32(l0)+760)
fJ= *_i32(a,uint32(l0)+764)
fK=m.G0
d=fK-272
m.G0=d
if c==0{goto aK
}
fR= *_i32(a,uint32(c)+132)
if fR==0{goto aL
}
bG=0
if c==bG{ay=bG
goto v
}
dd=c+132
aM:ax= *_i32(a,uint32(dd))
if ax==0{ay=bG
goto v
}
f5=int32(*_i8(a,uint32(ax)+4))
if 83!=f5{dd=ax
goto aM
}
ay=ax+5
v:if ay!=0{goto aN
}
aO:de=0
switch c7-2{case 0:goto aP
case 1:goto aQ
default:y=c7
aD=de
}
m:bJ=0
if c==bJ{S=bJ
goto w
}
dj=c+132
aR:aE= *_i32(a,uint32(dj))
if aE==0{S=bJ
goto w
}
gb=int32(*_i8(a,uint32(aE)+4))
if 77!=gb{dj=aE
goto aR
}
S=aE+5
w:if S!=0{goto aS
}
aT:bK=0
if c==bK{T=bK
goto x
}
dl=c+132
aU:aG= *_i32(a,uint32(dl))
if aG==0{T=bK
goto x
}
gi=int32(*_i8(a,uint32(aG)+4))
if 80!=gi{dl=aG
goto aU
}
T=aG+5
x:if T!=0{goto aV
}
V=0
if c==V{W=V
goto y
}
dC=c+132
aW:aI= *_i32(a,uint32(dC))
if aI==0{W=V
goto y
}
gm=int32(*_i8(a,uint32(aI)+4))
if 112!=gm{dC=aI
goto aW
}
W=aI+5
y:if W==0{goto aX
}
bO=0
if c==bO{X=bO
goto z
}
dD=c+132
aY:aJ= *_i32(a,uint32(dD))
if aJ==0{X=bO
goto z
}
gn=int32(*_i8(a,uint32(aJ)+4))
if 113!=gn{dD=aJ
goto aY
}
X=aJ+5
z:if y==0{goto A
}
if X==0{goto A
}
aK=W
B:Y=aK+1
bP=int32(*_i8(a,uint32(aK)))
dE=bP&255
if dE==32{aK=Y
goto B
}
if 4294967290<uint32(bP-14){aK=Y
goto B
}
dF=1
switch dE-43{case 0:dG=dF
goto C
default:case 2:goto aZ
}
dH=Y-1
dI=bP
dJ=dF
a0:dK=0
dL=dI-48
if uint32(dL)<=9{goto a1
}
bR=dK
a2:if dJ!=0{goto a3
}
dR=bR
a4:r=X
z=dR
g:gs=10
gt=Fn36743(m,b,1)
a=m.M
if gt!=0{goto a5
}
a6:if y==0{goto h
}
if r==0{goto n
}
if z<=0{goto n
}
A= *_i32(a,uint32(c)+124)
gz=Fn37997(m,r)
a=m.M
bS=gz+1
g=Fn38022(m,bS)
a=m.M
if g==0{goto D
}
if bS==0{goto D
}
base.MemoryCopy(m,g,r,bS)
D:if g==0{goto n
}
gA=Fn37997(m,g)
a=m.M
dT=gA+1
if 1073741823<uint32(dT){goto E
}
dU=dT<<2
B=Fn38022(m,dU)
a=m.M
if B==0{goto E
}
i=Fn38022(m,dU)
a=m.M
if i!=0{goto a7
}
a8:Fn38023(m,B)
a=m.M
E:Fn38023(m,g)
a=m.M
n:cd=0
if c==cd{aX=cd
goto F
}
eL=c+132
a9:aW= *_i32(a,uint32(eL))
if aW==0{aX=cd
goto F
}
hG=int32(*_i8(a,uint32(aW)+4))
if 68!=hG{eL=aW
goto a9
}
aX=aW+5
F:if aX!=0{goto ba
}
bb:ce=0
if c==ce{aZ=ce
goto G
}
eM=c+132
bc:aY= *_i32(a,uint32(eM))
if aY==0{aZ=ce
goto G
}
hI=int32(*_i8(a,uint32(aY)+4))
if 72!=hI{eM=aY
goto bc
}
aZ=aY+5
G:if aZ!=0{goto bd
}
be:cf=0
if c==cf{a1=cf
goto H
}
eN=c+132
bf:a0= *_i32(a,uint32(eN))
if a0==0{a1=cf
goto H
}
hK=int32(*_i8(a,uint32(a0)+4))
if 113!=hK{eN=a0
goto bf
}
a1=a0+5
H:if a1!=0{goto bg
}
bh:switch fJ-1{case 0:goto bi
case 1:goto I
default:}
h:if aD==0{f=e
goto b
}
ch=0
if c==ch{a5=ch
goto J
}
eP=c+132
bj:a4= *_i32(a,uint32(eP))
if a4==0{a5=ch
goto J
}
hP=int32(*_i8(a,uint32(a4)+4))
if 115!=hP{eP=a4
goto bj
}
a5=a4+5
J:if a5!=0{goto bk
}
bl:ci=0
if c==ci{a7=ci
goto K
}
eQ=c+132
bm:a6= *_i32(a,uint32(eQ))
if a6==0{a7=ci
goto K
}
hR=int32(*_i8(a,uint32(a6)+4))
if 116!=hR{eQ=a6
goto bm
}
a7=a6+5
K:if a7!=0{goto bn
}
bo:cj=0
if c==cj{a9=cj
goto L
}
eR=c+132
bp:a8= *_i32(a,uint32(eR))
if a8==0{a9=cj
goto L
}
hT=int32(*_i8(a,uint32(a8)+4))
if 99!=hT{eR=a8
goto bp
}
a9=a8+5
L:if a9!=0{goto bq
}
br:ck=0
if c==ck{bb=ck
goto M
}
eS=c+132
bs:ba= *_i32(a,uint32(eS))
if ba==0{bb=ck
goto M
}
hV=int32(*_i8(a,uint32(ba)+4))
if 100!=hV{eS=ba
goto bs
}
bb=ba+5
M:if bb!=0{goto bt
}
bu:cl=0
if c==cl{bd=cl
goto N
}
eT=c+132
bv:bc= *_i32(a,uint32(eT))
if bc==0{bd=cl
goto N
}
hX=int32(*_i8(a,uint32(bc)+4))
if 110!=hX{eT=bc
goto bv
}
bd=bc+5
N:if bd!=0{goto bw
}
bx:cm=0
if c==cm{aa=cm
goto O
}
eU=c+132
by:be= *_i32(a,uint32(eU))
if be==0{aa=cm
goto O
}
hZ=int32(*_i8(a,uint32(be)+4))
if 70!=hZ{eU=be
goto by
}
aa=be+5
O:cn=0
if c==cn{ab=cn
goto P
}
eV=c+132
bz:bf= *_i32(a,uint32(eV))
if bf==0{ab=cn
goto P
}
h0=int32(*_i8(a,uint32(bf)+4))
if 76!=h0{eV=bf
goto bz
}
ab=bf+5
P:co=0
if c==co{ac=co
goto Q
}
eW=c+132
bA:bg= *_i32(a,uint32(eW))
if bg==0{ac=co
goto Q
}
h1=int32(*_i8(a,uint32(bg)+4))
if 82!=h1{eW=bg
goto bA
}
ac=bg+5
Q:if ac!=0{goto R
}
if aa!=0{goto R
}
if ab==0{f=e
goto b
}
R:eX=9717821
bh=Fn37997(m,eX)
a=m.M
h2=Fn36743(m,b,bh)
a=m.M
if h2!=0{goto bB
}
bC:if ac!=0{goto bD
}
bE:if aa==0{goto S
}
if ab==0{goto S
}
*_i32(a,uint32(d)+4)=ab
*_i32(a,uint32(d))=aa
Fn36745(m,b,8608505,d)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
S:ia=10
ib=Fn36743(m,b,1)
a=m.M
if ib!=0{goto bF
}
bG:f=e
b:m.G0=d+272
if l1!=0{goto bH
}
cs=0
if c==cs{af=cs
I=f
goto f
}
iz= *_i32(a,uint32(f)+4)
iA= *_i32(a,uint32(f)+12)
if iA!=0{goto bI
}
e9=9722635
bJ: *_i32(a,uint32(c)+128)=e9
fa= *_i32(a,uint32(c)+100)
if fa!=0{goto bK
}
bL:Fn36628(m,c)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
af=cs
I=f
goto f
al: *_i32(a,uint32(l0)+804)=bn+1
fk= *_i32(a,uint32(l0)+792)
fl=int32(*_u8(a,uint32(fk+bn)))
*_u8(a,uint32(e+3))=uint8(fl)
cx=0
goto am
aq:cC=K+1
if cA-ai!=cC{K=cC
goto ap
}
bo=cz
goto s
ar:j=c+140
goto e
at: *_i32(a,uint32(c)+152)=cH-p
cI= *_i32(a,uint32(c)+148)
*_i32(a,uint32(c)+148)=cI+p
fr= *_i32(a,uint32(c)+144)
j=cI+fr
goto e
au:if 4294967287<uint32(p){N=L
goto d
}
cJ=bp+14
u=Fn38022(m,cJ)
a=m.M
if u==0{N=L
goto d
}
fs= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+156)=fs+cJ
cK=u+8
bq= *_i32(a,uint32(c)+144)
if bq==0{cL=0
*_i32(a,uint32(c)+152)=cL
*_i32(a,uint32(c)+144)=u
*_i32(a,uint32(u))=cL
j=cK
goto e
}
ft= *_i32(a,uint32(bq))
*_i32(a,uint32(u))=ft
*_i32(a,uint32(bq))=u
j=cK
goto e
av: *_u8(a,uint32(j)+4)=uint8(fp)
fw=Fn37985(m,j+5,cD)
a=m.M
fx= *_i32(a,uint32(c)+132)
*_i32(a,uint32(j))=fx
*_i32(a,uint32(c)+132)=j
goto aw
ay:bB=1
goto t
ax:h= *_i32(a,uint32(e)+4)
br=5
if(J^h)&3!=0{goto bM
}
if h&3==0{goto bN
}
cM=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(J))=uint8(cM)
if cM==0{goto bO
}
bs=l0+269
cN=4
ak=h+1
if ak&3==0{l=bs
k=ak
n=cN
O=1
goto i
}
cO=int32(*_u8(a,uint32(ak)))
*_u8(a,uint32(bs))=uint8(cO)
if cO==0{v=bs
w=ak
x=cN
goto c
}
bt=l0+270
bu=3
al=h+2
if al&bu==0{l=bt
k=al
n=bu
O=1
goto i
}
cP=int32(*_u8(a,uint32(al)))
*_u8(a,uint32(bt))=uint8(cP)
if cP==0{v=bt
w=al
x=bu
goto c
}
cQ=3
bv=l0+271
cR=2
am=h+cQ
if am&cQ==0{l=bv
k=am
n=cR
O=1
goto i
}
cS=int32(*_u8(a,uint32(am)))
*_u8(a,uint32(bv))=uint8(cS)
if cS==0{v=bv
w=am
x=cR
goto c
}
l=l0+272
k=h+4
n=1
O=1
i:if O==0{ar=l
as=k
goto o
}
fz=int32(*_u8(a,uint32(k)))
if fz==0{P=l
Q=k
R=n
goto p
}
if uint32(n)<4{P=l
Q=k
R=n
goto p
}
an=l
ao=k
bw=n
bP:bx= *_i32(a,uint32(ao))
cT= -2139062144
if(16843008-bx|bx)&cT!=cT{v=an
w=ao
x=bw
goto c
}
*_i32(a,uint32(an))=bx
by=4
cU=an+by
cV=ao+by
bz=bw-by
if 3<uint32(bz){an=cU
ao=cV
bw=bz
goto bP
}
P=cU
Q=cV
R=bz
p:if R==0{ar=P
as=Q
goto o
}
v=P
w=Q
x=R
c:ap=v
aq=w
cW=x
bQ:cX=int32(*_u8(a,uint32(aq)))
*_u8(a,uint32(ap))=uint8(cX)
if cX==0{ar=ap
as=aq
goto o
}
bA=1
cY=ap+bA
cZ=aq+bA
c0=cW-bA
if c0!=0{ap=cY
aq=cZ
cW=c0
goto bQ
}
ar=cY
as=cZ
o:fA=0
*_u8(a,uint32(ar))=uint8(fA)
fB=Fn37997(m,as)
a=m.M
bB=ah
goto t
bM:P=J
Q=h
R=br
goto p
bN:l=J
k=h
n=br
O=1
goto i
bO:v=J
w=h
x=br
goto c
az: *_i32(a,uint32(l0)+804)=bC+1
fD= *_i32(a,uint32(l0)+792)
fE=int32(*_u8(a,uint32(fD+bC)))
*_u8(a,uint32(e+3))=uint8(fE)
c1=0
goto aA
aH:fH=Fn37991(m,bE,bD)
a=m.M
goto aI
aJ:c3= *_i32(a,uint32(q))
if c3!=26626304{goto bR
}
c5=256
bF=Fn38022(m,c5)
a=m.M
*_i32(a,uint32(q))=bF
if bF==0{goto bS
}
fI=0
*_u8(a,uint32(bF))=uint8(fI)
c6=c5
bT: *_i32(a,uint32(q)+4)=0
*_i32(a,uint32(q)+8)=c6
goto u
bR:c4=0
*_i32(a,uint32(q)+4)=c4
*_u8(a,uint32(c3))=uint8(c4)
goto u
bS: *_i32(a,uint32(q))=26626304
c6=0
goto bT
aK:c8=9722635
at=Fn37997(m,c8)
a=m.M
fL=Fn36743(m,b,at)
a=m.M
if fL!=0{goto bU
}
bV:f=e
goto b
bU:if at!=0{goto bW
}
bX:fO= *_i32(a,uint32(b)+4)
c9=fO+at
*_i32(a,uint32(b)+4)=c9
fP= *_i32(a,uint32(b))
fQ=0
*_u8(a,uint32(fP+c9))=uint8(fQ)
goto bV
bW:fM= *_i32(a,uint32(b))
fN= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,fM+fN,c8,at)
goto bX
aL:au= *_i32(a,uint32(c)+128)
if au==0{goto T
}
fS=int32(*_u8(a,uint32(au)))
if fS==0{goto T
}
av=Fn37997(m,au)
a=m.M
fT=Fn36743(m,b,av)
a=m.M
if fT!=0{goto bY
}
bZ:f=e
goto b
T:db=9762090
aw=Fn37997(m,db)
a=m.M
fZ=Fn36743(m,b,aw)
a=m.M
if fZ!=0{goto b0
}
b1:f=e
goto b
bY:if av!=0{goto b2
}
b3:fW= *_i32(a,uint32(b)+4)
da=fW+av
*_i32(a,uint32(b)+4)=da
fX= *_i32(a,uint32(b))
fY=0
*_u8(a,uint32(fX+da))=uint8(fY)
goto bZ
b2:fU= *_i32(a,uint32(b))
fV= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,fU+fV,au,av)
goto b3
b0:if aw!=0{goto b4
}
b5:f2= *_i32(a,uint32(b)+4)
dc=f2+aw
*_i32(a,uint32(b)+4)=dc
f3= *_i32(a,uint32(b))
f4=0
*_u8(a,uint32(f3+dc))=uint8(f4)
goto b1
b4:f0= *_i32(a,uint32(b))
f1= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,f0+f1,db,aw)
goto b5
aN: *_i32(a,uint32(d)+256)=ay
Fn36745(m,b,9717779,d+256)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto aO
aP:dg=2
dh=1
bI=0
if c==bI{aC=bI
goto U
}
di=c+132
b6:aB= *_i32(a,uint32(di))
if aB==0{aC=bI
goto U
}
f9=int32(*_i8(a,uint32(aB)+4))
if 67!=f9{di=aB
goto b6
}
aC=aB+5
U:if aC==0{y=dg
aD=dh
goto m
}
*_i32(a,uint32(d)+240)=aC
Fn36745(m,b,9612762,d+240)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
y=dg
aD=dh
goto m
aQ:bH=0
if c==bH{aA=bH
goto V
}
df=c+132
b7:az= *_i32(a,uint32(df))
if az==0{aA=bH
goto V
}
f7=int32(*_i8(a,uint32(az)+4))
if 67!=f7{df=az
goto b7
}
aA=az+5
V:if aA==0{goto b8
}
*_i32(a,uint32(d)+224)=aA
Fn36745(m,b,9742251,d+224)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
f=e
goto b
b8:y=0
aD=de
goto m
aS:aF=Fn37997(m,S)
a=m.M
gc=Fn36743(m,b,aF)
a=m.M
if gc!=0{goto b9
}
ca:goto aT
b9:if aF!=0{goto cb
}
cc:gf= *_i32(a,uint32(b)+4)
dk=gf+aF
*_i32(a,uint32(b)+4)=dk
gg= *_i32(a,uint32(b))
gh=0
*_u8(a,uint32(gg+dk))=uint8(gh)
goto ca
cb:gd= *_i32(a,uint32(b))
ge= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,gd+ge,S,aF)
goto cc
aV:if y==0{goto W
}
dm= *_i32(a,uint32(c)+136)
if dm==0{goto W
}
aH=T
X:U=aH+1
bL=int32(*_i8(a,uint32(aH)))
dn=bL&255
if dn==32{aH=U
goto X
}
if 4294967290<uint32(bL-14){aH=U
goto X
}
do=1
switch dn-43{case 0:dp=do
goto Y
default:case 2:goto cd
}
dq=U-1
dr=bL
ds=do
ce:dt=0
du=dr-48
if uint32(du)<=9{goto cf
}
bN=dt
cg:if ds!=0{goto ch
}
dA=bN
ci:r=dm
z=dA
goto g
W: *_i32(a,uint32(d)+208)=T
Fn36745(m,b,8613745,d+208)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
dB=0
r=dB
z=dB
goto g
Y:gj=int32(*_i8(a,uint32(U)))
dq=U
dr=gj
ds=dp
goto ce
cd:dp=0
goto Y
cf:bM=dq+1
dv=du
dw=dt
cj:dx=10
dy=dw*dx-dv
gk=int32(*_i8(a,uint32(bM)))
dz=gk-48
if uint32(dz)<uint32(dx){bM=bM+1
dv=dz
dw=dy
goto cj
}
bN=dy
goto cg
ch:dA=0-bN
goto ci
aX:r=0
z=V
goto g
A: *_i32(a,uint32(d)+192)=W
Fn36745(m,b,8613745,d+192)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
r=X
z=V
goto g
C:gp=int32(*_i8(a,uint32(Y)))
dH=Y
dI=gp
dJ=dG
goto a0
aZ:dG=0
goto C
a1:bQ=dH+1
dM=dL
dN=dK
ck:dO=10
dP=dN*dO-dM
gq=int32(*_i8(a,uint32(bQ)))
dQ=gq-48
if uint32(dQ)<uint32(dO){bQ=bQ+1
dM=dQ
dN=dP
goto ck
}
bR=dP
goto a2
a3:dR=0-bR
goto a4
a5:gu= *_i32(a,uint32(b))
gv= *_i32(a,uint32(b)+4)
*_u8(a,uint32(gu+gv))=uint8(gs)
gw= *_i32(a,uint32(b)+4)
dS=gw+1
*_i32(a,uint32(b)+4)=dS
gx= *_i32(a,uint32(b))
gy=0
*_u8(a,uint32(gx+dS))=uint8(gy)
goto a6
a7:aL=z-1
if uint32(A)<=41{goto cl
}
dV=1
cm:dW=int32(*_u8(a,uint32(g)))
if dW==0{goto cn
}
bU=0
C=bU
aM=bU
bV=bU
bW=i
dX=dW
bX=B-4
aN=g
aO=bl
D=1
co: *_i32(a,uint32(bW))=aM
dY=bX+4
*_i32(a,uint32(dY))=bV
bY=dX&255
if bY==9{goto cp
}
switch bY-10{case 0,3:goto cq
default:aP=aO
aQ=D
}
Z:bZ=1
if dV!=bZ{goto cr
}
d2=bZ
d3=bZ
cs:d4=C+1
d5=aM+d3
b0=bV+d2
d6=g+b0
d7=int32(*_u8(a,uint32(d6)))
if d7!=0{C=d4
aM=d5
bV=b0
bW=bW+4
dX=d7
bX=dY
aN=d6
aO=aP
D=aQ
goto co
}
b1=d4
b2=d5
d8=b0
d9=aP
ea=aQ
ct:eb=b1<<2
*_i32(a,uint32(i+eb))=b2
*_i32(a,uint32(eb+B))=d8
o=b1
Z=b2
E=d9
ec=ea
cu:if aL<=o{goto cv
}
cw:Fn38023(m,i)
a=m.M
goto a8
cl:gB= *_i32(a,uint32(A*28)+uint32(_consts[148]))
dV=gB
goto cm
cn:bT=0
b1=bT
b2=bT
d8=bT
d9=bl
ea=1
goto ct
cp:gC=32
*_u8(a,uint32(aN))=uint8(gC)
aP=aO
aQ=D
goto Z
cq:if aL<=C{o=C
Z=aM
E=aO
ec=D
goto cu
}
if bY==13{goto aa
}
if C==0{goto aa
}
gD= *_i32(a,uint32(bX))
gE=int32(*_u8(a,uint32(g+gD)))
if gE==13{dZ=D
goto cx
}
aa:dZ=D+1
cx:aP=C+1
aQ=dZ
goto Z
cr:d0=Fn36843(m,A,aN)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if d0<=1{goto cy
}
d1=d0
cz:gG=Fn36717(m,aN,A)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
d2=gG
d3=d1
goto cs
cy:d1=1
goto cz
cv:F= *_i32(a,uint32(i+E<<2))
if Z-F<61{goto cA
}
gI= *_i32(a,uint32(i+aL<<2))
aR=gI+10
if aR<=F+60{goto cB
}
if Z<=aR{goto cC
}
eh=o
b4=o<<2+i-4
cD:b5=eh-1
b6= *_i32(a,uint32(b4))
if aR<b6{eh=b5
b4=b4-4
goto cD
}
if 61<=b6-F{ek=b5
el=b6
goto ab
}
ei=b5
ej=1
cE:b8=ei
b9=F
ca=ej
cb=0
cc=E
ac:gK= *_i32(a,uint32(B+b8<<2))
gL=0
*_u8(a,uint32(g+gK))=uint8(gL)
eq= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+176)=ec
Fn36745(m,b,9614536,d+176)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if cb!=0{goto cF
}
cG:et=0
gT= *_i32(a,uint32(b)+4)
if uint32(eq)<uint32(gT){goto cH
}
ez=et
cI:g0= *_i32(a,uint32(B+cc<<2))
eA=g+g0
aU=Fn37997(m,eA)
a=m.M
g1=Fn36743(m,b,aU)
a=m.M
if g1!=0{goto cJ
}
cK:if ca!=0{goto cL
}
cM:hd=10
he=Fn36743(m,b,1)
a=m.M
if he!=0{goto cN
}
cO:hk= *_i32(a,uint32(i+aL<<2))
eF=hk+ez-b9
if 0<eF{goto cP
}
cQ:hs=94
ht=Fn36743(m,b,1)
a=m.M
if ht!=0{goto cR
}
cS:hz=10
hA=Fn36743(m,b,1)
a=m.M
if hA!=0{goto cT
}
cU:goto cw
cA:ed=0
b8=o
b9=F
ca=ed
cb=ed
cc=E
goto ac
ab:b7=E<<2+i+4
em=E
cV:en=1
eo=em+en
ep= *_i32(a,uint32(b7))
if 60<el-ep{b7=b7+4
em=eo
goto cV
}
b8=ek
b9=ep
ca=base.B2i32(aR<Z)
cb=en
cc=eo
goto ac
cB:ee=1
b3=i+o<<2
ef=o+ee
cW:eg=ef-1
gJ= *_i32(a,uint32(b3))
if 60<gJ-F{b3=b3-4
ef=eg
goto cW
}
ei=eg
ej=ee
goto cE
cC:ek=o
el=Z
goto ab
cF:er=9490605
aS=Fn37997(m,er)
a=m.M
gN=Fn36743(m,b,aS)
a=m.M
if gN!=0{goto cX
}
cY:goto cG
cX:if aS!=0{goto cZ
}
c0:gQ= *_i32(a,uint32(b)+4)
es=gQ+aS
*_i32(a,uint32(b)+4)=es
gR= *_i32(a,uint32(b))
gS=0
*_u8(a,uint32(gR+es))=uint8(gS)
goto cY
cZ:gO= *_i32(a,uint32(b))
gP= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,gO+gP,er,aS)
goto c0
cH:aT=eq
eu=et
c1:gU= *_i32(a,uint32(b))
ev=Fn36843(m,A,gU+aT)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
if ev<=1{goto c2
}
ew=ev
c3:ex=ew+eu
gW= *_i32(a,uint32(b))
gX=Fn36717(m,gW+aT,A)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
ey=gX+aT
gZ= *_i32(a,uint32(b)+4)
if uint32(ey)<uint32(gZ){aT=ey
eu=ex
goto c1
}
ez=ex
goto cI
c2:ew=1
goto c3
cJ:if aU!=0{goto c4
}
c5:g4= *_i32(a,uint32(b)+4)
eB=g4+aU
*_i32(a,uint32(b)+4)=eB
g5= *_i32(a,uint32(b))
g6=0
*_u8(a,uint32(g5+eB))=uint8(g6)
goto cK
c4:g2= *_i32(a,uint32(b))
g3= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,g2+g3,eA,aU)
goto c5
cL:eC=9490605
aV=Fn37997(m,eC)
a=m.M
g7=Fn36743(m,b,aV)
a=m.M
if g7!=0{goto c6
}
c7:goto cM
c6:if aV!=0{goto c8
}
c9:ha= *_i32(a,uint32(b)+4)
eD=ha+aV
*_i32(a,uint32(b)+4)=eD
hb= *_i32(a,uint32(b))
hc=0
*_u8(a,uint32(hb+eD))=uint8(hc)
goto c7
c8:g8= *_i32(a,uint32(b))
g9= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,g8+g9,eC,aV)
goto c9
cN:hf= *_i32(a,uint32(b))
hg= *_i32(a,uint32(b)+4)
*_u8(a,uint32(hf+hg))=uint8(hd)
hh= *_i32(a,uint32(b)+4)
eE=hh+1
*_i32(a,uint32(b)+4)=eE
hi= *_i32(a,uint32(b))
hj=0
*_u8(a,uint32(hi+eE))=uint8(hj)
goto cO
cP:eG=eF
da:hl=32
hm=Fn36743(m,b,1)
a=m.M
if hm!=0{goto db
}
dc:eI=eG-1
if eI!=0{eG=eI
goto da
}
goto cQ
db:hn= *_i32(a,uint32(b))
ho= *_i32(a,uint32(b)+4)
*_u8(a,uint32(hn+ho))=uint8(hl)
hp= *_i32(a,uint32(b)+4)
eH=hp+1
*_i32(a,uint32(b)+4)=eH
hq= *_i32(a,uint32(b))
hr=0
*_u8(a,uint32(hq+eH))=uint8(hr)
goto dc
cR:hu= *_i32(a,uint32(b))
hv= *_i32(a,uint32(b)+4)
*_u8(a,uint32(hu+hv))=uint8(hs)
hw= *_i32(a,uint32(b)+4)
eJ=hw+1
*_i32(a,uint32(b)+4)=eJ
hx= *_i32(a,uint32(b))
hy=0
*_u8(a,uint32(hx+eJ))=uint8(hy)
goto cS
cT:hB= *_i32(a,uint32(b))
hC= *_i32(a,uint32(b)+4)
*_u8(a,uint32(hB+hC))=uint8(hz)
hD= *_i32(a,uint32(b)+4)
eK=hD+1
*_i32(a,uint32(b)+4)=eK
hE= *_i32(a,uint32(b))
hF=0
*_u8(a,uint32(hE+eK))=uint8(hF)
goto cU
ba: *_i32(a,uint32(d)+160)=aX
Fn36745(m,b,9742102,d+160)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
goto bb
bd: *_i32(a,uint32(d)+144)=aZ
Fn36745(m,b,9742091,d+144)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
goto be
bg: *_i32(a,uint32(d)+128)=a1
Fn36745(m,b,9742065,d+128)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
goto bh
I:cg=0
if c==cg{a3=cg
goto ad
}
eO=c+132
dd:a2= *_i32(a,uint32(eO))
if a2==0{a3=cg
goto ad
}
hN=int32(*_i8(a,uint32(a2)+4))
if 87!=hN{eO=a2
goto dd
}
a3=a2+5
ad:if a3==0{goto h
}
*_i32(a,uint32(d)+112)=a3
Fn36745(m,b,9742077,d+112)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
goto h
bi:hM= *_i32(a,uint32(c)+28)
if hM!=7{goto h
}
goto I
bk: *_i32(a,uint32(d)+96)=a5
Fn36745(m,b,9742192,d+96)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
goto bl
bn: *_i32(a,uint32(d)+80)=a7
Fn36745(m,b,9742175,d+80)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
goto bo
bq: *_i32(a,uint32(d)+64)=a9
Fn36745(m,b,9742137,d- -64)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
goto br
bt: *_i32(a,uint32(d)+48)=bb
Fn36745(m,b,9742155,d+48)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
goto bu
bw: *_i32(a,uint32(d)+32)=bd
Fn36745(m,b,9742115,d+32)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
goto bx
bB:if bh!=0{goto de
}
df:h5= *_i32(a,uint32(b)+4)
eY=h5+bh
*_i32(a,uint32(b)+4)=eY
h6= *_i32(a,uint32(b))
h7=0
*_u8(a,uint32(h6+eY))=uint8(h7)
goto bC
de:h3= *_i32(a,uint32(b))
h4= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,h3+h4,eX,bh)
goto df
bD: *_i32(a,uint32(d)+16)=ac
Fn36745(m,b,9716512,d+16)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
goto bE
bF:ic= *_i32(a,uint32(b))
id= *_i32(a,uint32(b)+4)
*_u8(a,uint32(ic+id))=uint8(ia)
ie= *_i32(a,uint32(b)+4)
eZ=ie+1
*_i32(a,uint32(b)+4)=eZ
ig= *_i32(a,uint32(b))
ih=0
*_u8(a,uint32(ig+eZ))=uint8(ih)
goto bG
bH:Fn36632(m,l0)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
if c!=0{goto dg
}
iq=1
*_u8(a,uint32(l0)+844)=uint8(iq)
dh:ir= *_i32(a,uint32(f)+12)
if ir==0{goto di
}
H=l0+884
e7= *_i32(a,uint32(f)+4)
bk=Fn37997(m,e7)
a=m.M
it=Fn36743(m,H,bk)
a=m.M
if it!=0{goto dj
}
dk:af=0
I=f
goto f
dg:cp=f+4
if c!=0{goto dl
}
dm: *_i32(a,uint32(l0)+840)=c
goto dh
dl:if cp==0{bj=9722635
goto q
}
ij= *_i32(a,uint32(cp)+8)
if ij==0{bj=9722635
goto q
}
e0= *_i32(a,uint32(cp))
cq=Fn37997(m,e0)
a=m.M
s=cq+1
ad=0
if c==ad{ae=ad
goto j
}
if s==0{goto dn
}
e1= *_i32(a,uint32(c)+152)
if uint32(s)<=uint32(e1){goto do
}
if 1024<=uint32(s){goto dp
}
bi=Fn38022(m,2048)
a=m.M
if bi==0{ae=ad
goto j
}
in= *_i32(a,uint32(c)+144)
*_i32(a,uint32(c)+144)=bi
*_i32(a,uint32(bi))=in
io= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+156)=io+2048
*_i32(a,uint32(c)+152)=2044-s
*_i32(a,uint32(c)+148)=cq+5
ae=4+bi
j:t=ae
k:if t==0{bj=9722635
goto q
}
ip=Fn37985(m,t,e0)
a=m.M
bj=t
q: *_i32(a,uint32(c)+128)=bj
goto dm
dn:t=c+140
goto k
do: *_i32(a,uint32(c)+152)=e1-s
e2= *_i32(a,uint32(c)+148)
*_i32(a,uint32(c)+148)=e2+s
ik= *_i32(a,uint32(c)+144)
t=e2+ik
goto k
dp:if 4294967287<uint32(s){ae=ad
goto j
}
e3=cq+9
G=Fn38022(m,e3)
a=m.M
if G==0{ae=ad
goto j
}
il= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+156)=il+e3
e4=G+8
cr= *_i32(a,uint32(c)+144)
if cr==0{e5=0
*_i32(a,uint32(c)+152)=e5
*_i32(a,uint32(c)+144)=G
*_i32(a,uint32(G))=e5
t=e4
goto k
}
im= *_i32(a,uint32(cr))
*_i32(a,uint32(G))=im
*_i32(a,uint32(cr))=G
t=e4
goto k
di:e6=0
Fn36713(m,l0,8402340,e6)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
af=e6
I=f
goto f
dj:if bk!=0{goto dq
}
dr:iw= *_i32(a,uint32(H)+4)
e8=iw+bk
*_i32(a,uint32(H)+4)=e8
ix= *_i32(a,uint32(H))
iy=0
*_u8(a,uint32(ix+e8))=uint8(iy)
goto dk
dq:iu= *_i32(a,uint32(H))
iv= *_i32(a,uint32(H)+4)
base.MemoryCopy(m,iu+iv,e7,bk)
goto dr
bI:e9=iz
goto bJ
bK:iB= *_i32(a,uint32(c)+104)
m.T0[fa].(func(*base.Module,int32,int32))(m,iB,c)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
goto bL
aB:Fn38023(m,fb)
a=m.M
goto aC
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
