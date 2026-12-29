//go:build !arm64 && !amd64

package p135
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p134"
"unsafe"
)
func Fn554(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,ad,b,x,ae,af,ag,ah,y,ai,aj,z,ak,al,r,am int32
var A,e,c,h,an,ao,ap,aq,i,ar,B,as,k,at,au,C int32
var av,aw,l,D,E,F,G,ax,H,I,J,t,K,n,ay,az int32
var aA,aB,f,u,L,aC,aD,aE,v,aF,aG,aH,aI,aJ,N,aK int32
var d,O,g,aL,P,aM,aN,aO,p,aP,aQ,aR,Q,aS,aT,aU int32
var R,aV,aW,aX,S,s,aY,aZ,a0,T,a1,a2,a3,U,a4,a5 int32
var a6,V,w,a7,o,a8,W,X,a9,ba,bb,bc,bd,be,bf,bg int32
var j,bh,Y,Z int32
var aa,ab,ac int64
_=bd
q=0
ad=m.G0
b=ad-112
m.G0=b
*_i64(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=16
x=9844351
*_i32(a,uint32(b)+80)=x
*_i32(a,uint32(b)+76)=x
*_i32(a,uint32(b)+60)=q
*_i32(a,uint32(b)+56)=q
*_i32(a,uint32(b)+52)=q
ae= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+48))=b+96
*_i32(a,uint32(b+44))=b+56
*_i32(a,uint32(b+40))=b+76
*_i32(a,uint32(b+36))=b+52
*_i32(a,uint32(b+32))=b+60
*_i32(a,uint32(b+28))=b+80
*_i32(a,uint32(b+24))=b+104
*_i32(a,uint32(b+20))=b- -64
*_i32(a,uint32(b+16))=b+84
*_i32(a,uint32(b)+12)=b+68
*_i32(a,uint32(b)+8)=b+88
*_i32(a,uint32(b)+4)=b+72
*_i32(a,uint32(b))=b+92
af=Fn11538(m,ae,8805177,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!= -1{goto h
}
i:m.G0=b+112
return
a:return
h:ah= *_i32(a,uint32(b)+92)
y= *_i32(a,uint32(b)+72)
ai= *_i32(a,uint32(b)+88)
aj= *_i32(a,uint32(b)+84)
z= *_i32(a,uint32(b)+64)
aa= *_i64(a,uint32(b)+104)
ak= *_i32(a,uint32(b)+80)
al= *_i32(a,uint32(b)+60)
r= *_i32(a,uint32(b)+52)
ab= *_i64(a,uint32(b)+96)
am= *_i32(a,uint32(b)+76)
A= *_i32(a,uint32(b)+56)
e=m.G0
c=e+ -64
m.G0=c
*_i32(a,uint32(c)+56)=z
*_i32(a,uint32(c)+60)=aj
*_i32(a,uint32(c)+52)=ak
*_i32(a,uint32(c)+48)=al
h=0
*_i32(a,uint32(c)+20)=h
*_u8(a,uint32(c)+15)=uint8(h)
*_i32(a,uint32(c)+8)=h
if y<h{goto j
}
if z<0{goto k
}
if A<0{goto l
}
if uint64(ab-2147483648)<=18446744069414584319{goto m
}
i=Fn593(m,ai)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if i==0{goto n
}
k=Fn18029(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if k==0{goto o
}
if i==0{goto p
}
aw= *_i32(a,uint32(i)+16)
l=aw&983047
q:D=0
*_i32(a,uint32(c)+40)=D
ac=0
*_i64(a,uint32(c)+32)=ac
*_i64(a,uint32(c)+24)=ac
if base.B2i32(1<uint32(l-6))&base.B2i32(2<=uint32(l-65539))==D{goto r
}
G=0
if i==G{goto s
}
ax= *_i32(a,uint32(i))
H=ax
t:if H!=1018{t=G
K=q
goto u
}
*_i32(a,uint32(c)+40)=9
*_i64(a,uint32(c)+32)=73014444048
I=1
*_u8(a,uint32(c)+24)=uint8(I)
J=I
v:t=J
K=16
u:n=base.I32_wrap_i64(ab)
ay=Fn585(m,i,k,e+-40,e+-4,e+-8,e+-50,e+-12,e+-16,e+-49,0,n,aa,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay== -1{goto b
}
aA=Fn586(m,i,k,e+-40,e+-56,e+-48,ah,y,am,A)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA== -1{goto b
}
f= *_i32(a,uint32(c)+8)
u=f+20
L= *_i32(a,uint32(c)+16)
aC=Fn18039(m,k,u+L,e+-44)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto w
}
Fn492(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=int32(*_u8(a,uint32(f)+4))
if a5&64!=0{goto b
}
a6= *_i32(a,uint32(f))
V=a6-1
*_i32(a,uint32(f))=V
if V!=0{goto b
}
w=f
e:Fn11415(m,w)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b:o=0
d:a8=int32(*_u8(a,uint32(c)+14))
if a8==1{goto x
}
y:ba=int32(*_u8(a,uint32(c)+15))
if ba==1{goto z
}
A:bd=Fn18027(m,k)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn18030(m,k)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn595(m,i)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
j=o
c:m.G0=c- -64
if j!=0{goto B
}
Z=2
C: *_i32(a,uint32(l1)+8)=Z
goto i
j:Fn13880(m,8841695,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
j=h
goto c
k:Fn13880(m,8841610,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
j=h
goto c
l:Fn13880(m,8841652,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j=h
goto c
m:Fn13880(m,8841418,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
j=h
goto c
n:B=0
Fn10898(m,B,2,8776033,B)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
j=h
goto c
o:Fn595(m,i)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
C=0
Fn10898(m,C,2,8448912,C)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j=h
goto c
p:l=0
goto q
r: *_i32(a,uint32(c)+40)=9
*_i64(a,uint32(c)+32)=73014444048
E=1
*_u8(a,uint32(c)+24)=uint8(E)
*_u8(a,uint32(c)+26)=uint8(base.B2i32(l==65539))
F=base.B2i32(l==7)
*_u8(a,uint32(c)+27)=uint8(F)
*_u8(a,uint32(c)+28)=uint8(base.B2i32(l==65540))
*_u8(a,uint32(c)+25)=uint8(F)
J=E
goto v
s:H=0
goto t
w:aE= *_i32(a,uint32(c)+20)
v=aE+L
if base.I32_wrap_i64(aa&1)!=0{goto D
}
aG=Fn8685(m,u,v)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(f)+4))
if aI&64!=0{goto f
}
aJ= *_i32(a,uint32(f))
N=aJ-1
*_i32(a,uint32(f))=N
if N!=0{goto f
}
Fn11415(m,f)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f:d=aG
E:O=0
if base.B2i32(r==O)|(t^1)==O{goto F
}
if r!=0{goto G
}
if t==0{o=d
goto d
}
T=0
Fn10898(m,T,2,8972669,T)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(d)+4))
if a2&64!=0{goto b
}
a3= *_i32(a,uint32(d))
U=a3-1
*_i32(a,uint32(d))=U
if U==0{w=d
goto e
}
goto b
D:aF=0
*_u8(a,uint32(u+v))=uint8(aF)
*_i32(a,uint32(f)+16)=v
d=f
goto E
F:g=Fn11462(m,(n+28)&-8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(g)+16)=n
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
P=g+20
aM=Fn18045(m,k,K,n,P)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if 0<aM{goto H
}
Q=0
Fn10898(m,Q,2,9062358,Q)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(g)+4))
if aT&64!=0{goto g
}
aU= *_i32(a,uint32(g))
R=aU-1
*_i32(a,uint32(g))=R
if R!=0{goto g
}
Fn11415(m,g)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
g:aW=int32(*_u8(a,uint32(d)+4))
if aW&64!=0{goto b
}
aX= *_i32(a,uint32(d))
S=aX-1
*_i32(a,uint32(d))=S
if S==0{w=d
goto e
}
goto b
H:aO=0
*_u8(a,uint32(P+n))=uint8(aO)
*_i32(a,uint32(g)+16)=n
p= *_i32(a,uint32(r))
aP= *_i32(a,uint32(p)+24)
if aP!=0{goto I
}
Fn13804(m,p+8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(p)+16)=262
*_i32(a,uint32(p)+8)=g
o=d
goto d
I:Fn11619(m,p,g)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
o=d
goto d
G:s= *_i32(a,uint32(r))
aY= *_i32(a,uint32(s)+24)
if aY!=0{goto J
}
Fn13804(m,s+8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(s)+16)=1
o=d
goto d
J:Fn11614(m,s)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
o=d
goto d
x:W= *_i32(a,uint32(c)+60)
X= *_i32(a,uint32(c)+56)
if X!=0{goto K
}
L:Fn11415(m,W)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto y
K:base.MemoryFill(m,W,int32(0),X)
goto L
z:bb= *_i32(a,uint32(c)+52)
Fn11415(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto A
B: *_i32(a,uint32(l1))=j
bh=int32(*_u8(a,uint32(j)+4))
if bh&64!=0{goto M
}
Y=262
N:Z=Y
goto C
M:Y=6
goto N
}
func Fn863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,bN,c,ak,al,bO,am,bP,an,Z,o,aa,p,ab,bQ,bR int32
var ac,ao,ap,aq,F,G,bS,bT,bU,ar,ad,q,ae,r,af,bV int32
var bW,ag,as,at,au,H,I,bX,bY,bZ,av,aw,h,b0,b1,b2 int32
var i,b3,b4,b5,b6,ax,b7,ay,az,b8,b9,aA,ca,cb,cc,s int32
var cd,ce,cf,aB,aC,cg,aD,aE,ch,ci,cj,aF,f,ck,J,K int32
var d,cl,cm,cn,co,L,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy int32
var cz,j,cA,cB,b,cC,ah,t,cD,cE,aG,cF,cG,cH,cI,cJ int32
var cK,cL,cM,cN,aH,cO,w,aI,cP,aJ,e,aK,aL,aM,N,aN int32
var aO,aP,aQ,aR,aS,k,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,cQ,bb,bc,bd,be,O,bf,bg int32
var bh,bi,bj,bk,l,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var bw,bx,by,bz,bA,bB,cR,ai,bC,cS,P,cT,cU,cV,cW,u int32
var x,Q,R,S,T,y,U,V,aj,cX,z,A,B,C,n,D int32
var v,E,W,cY,cZ,c0,c1,bD,bE,bF,bG,bH,bI,bJ,c2,c3 int32
var bK,bL,bM,c4,c5,c6,X,Y int32
var c7,c8 int64
_,_=c0,c4
g=0
bN=m.G0
c=bN-16
m.G0=c
ak=43
al=Fn37989(m,l2,ak)
a=m.M
bO=int32(*_u8(a,uint32(al)))
if bO==ak{goto n
}
am=g
o:if am!=0{goto p
}
an=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if an!=0{goto q
}
aq=l1
r:F=aq
G=0
f:bS=Fn37838(m,G)
a=m.M
bT=int32(*_u8(a,uint32(F)))
bU=Fn37838(m,bT)
a=m.M
if bS-bU!=0{goto s
}
aw=16
t:h=Fn11241(m,aw+l1,l2,l3|48,l4,l5)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if h==0{X=c
Y=g
goto g
}
b1=Fn11115(m,h,1,c+12,8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{goto u
}
bK=h
bL=c
bM=g
v:c4=Fn11207(m,bK,3)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
X=bL
Y=bM
g:m.G0=X+16
return Y
n:am=al
goto o
p:Fn11194(m,l0,l5,8,36,9601218,0)
a=m.M
bP=m.ExcPending
if bP==0{X=c
Y=g
goto g
}
a:return 0
q:Z=9439303
o=l1
aa=15
p=an
w:ab=int32(*_u8(a,uint32(o)))
if ab==0{F=o
G=p
goto f
}
if aa==0{F=o
G=p
goto f
}
if p!=ab{goto x
}
y:ac=1
ao=o+ac
ap=int32(*_u8(a,uint32(Z)))
if ap!=0{Z=Z+ac
o=ao
aa=aa-ac
p=ap
goto w
}
aq=ao
goto r
x:bQ=Fn37838(m,p)
a=m.M
bR=Fn37838(m,ab)
a=m.M
if bQ!=bR{F=o
G=p
goto f
}
goto y
s:ar=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if ar!=0{goto z
}
au=l1
A:H=au
I=0
h:bX=Fn37838(m,I)
a=m.M
bY=int32(*_u8(a,uint32(H)))
bZ=Fn37838(m,bY)
a=m.M
if bX-bZ!=0{goto B
}
av=5
C:aw=av
goto t
z:ad=9362097
q=l1
ae=4
r=ar
D:af=int32(*_u8(a,uint32(q)))
if af==0{H=q
I=r
goto h
}
if ae==0{H=q
I=r
goto h
}
if r!=af{goto E
}
F:ag=1
as=q+ag
at=int32(*_u8(a,uint32(ad)))
if at!=0{ad=ad+ag
q=as
ae=ae-ag
r=at
goto D
}
au=as
goto A
E:bV=Fn37838(m,r)
a=m.M
bW=Fn37838(m,af)
a=m.M
if bV!=bW{H=q
I=r
goto h
}
goto F
B:av=0
goto C
G:c6= *_i32(a,uint32(W)+100)
*_i32(a,uint32(W)+100)=c6|2
X=v
Y=W
goto g
u:i=Fn11434(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(i)+4)=h
b4= *_i32(a,uint32(c)+12)
b5=Fn14065(m,b4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
ax=Fn15026(m,b5,l2)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(i))=ax
if ax!=0{goto H
}
bD=l0
bE=h
bF=l3
bG=i
bH=l5
bI=c
bJ=g
I:Fn11415(m,bG)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn11194(m,bD,bH,bF,21,9061371,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
bK=bE
bL=bI
bM=bJ
goto v
H:if l5==0{z=l0
A=h
B=l2
C=l3
n=i
D=l5
v=c
E=g
goto e
}
ay=9138593
az=8798479
b8= *_i32(a,uint32(l5)+8)
b9=Fn37997(m,ay)
a=m.M
aA=Fn13251(m,b8,ay,b9)
a=m.M
if aA==0{goto J
}
ca= *_i32(a,uint32(aA))
cb=Fn37997(m,az)
a=m.M
cc=Fn13251(m,ca,az,cb)
a=m.M
s=cc
K:if s==0{z=l0
A=h
B=l2
C=l3
n=i
D=l5
v=c
E=g
goto e
}
cd=1
*_u8(a,uint32(c)+11)=uint8(cd)
c7=Fn13638(m,s,c+11)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=int32(*_u8(a,uint32(c)+11))
if cf==1{goto L
}
J=base.I32_wrap_i64(c7)
K= -2
d= *_i32(a,uint32(i))
if d==0{u=K
goto d
}
cl= *_i32(a,uint32(d)+16)
if cl!=31153{u=K
goto d
}
cm= *_i32(a,uint32(d)+104)
if cm!=0{goto M
}
N:co= *_i32(a,uint32(d)+44)
if co!=0{u=K
goto d
}
L=0
Fn15027(m,d,L,L)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(d)+80)
if cq==J{goto O
}
P:c8= *_i64(a,uint32(d)+96)
if c8==0{goto i
}
cs=Fn15036(m,d)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs!= -1{goto i
}
cu= *_i32(a,uint32(d)+104)
x=l0
Q=h
R=l2
S=l3
T=i
y=l5
U=c
V=g
aj=cu
j:if aj==0{z=x
A=Q
B=R
C=S
n=T
D=y
v=U
E=V
goto e
}
Fn11194(m,x,y,8,2,8798426,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
z=x
A=Q
B=R
C=S
n=T
D=y
v=U
E=V
e:W=Fn11205(m,10385472,n,0,B)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if W!=0{goto G
}
cZ= *_i32(a,uint32(n))
c0=Fn15025(m,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
bD=z
bE=A
bF=C
bG=n
bH=D
bI=v
bJ=E
goto I
J:s=0
goto K
L:aB=int32(*_u8(a,uint32(s)+8))
if aB==10{goto Q
}
aD=s
aE=aB
R:switch aE&255-2{case 0,1,16:goto S
case 2:goto T
case 3:goto U
case 4:goto V
case 5:goto W
case 6:goto X
case 7:goto Y
case 8,9,13,15:goto Z
case 10:goto aa
case 11:goto ab
case 12:goto ac
case 14:goto ad
case 17:goto ae
default:aF=8793884
}
af:f=aF
b: *_i32(a,uint32(c))=f
Fn11194(m,l0,l5,8,64,8752871,c)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
z=l0
A=h
B=l2
C=l3
n=i
D=l5
v=c
E=g
goto e
S:aF=8787396
goto af
Z:base.Wasm_trap_unreachable()
for{}
ae:f=8524527
goto b
ad:f=9023364
goto b
ac:f=9017202
goto b
W:f=8423666
goto b
ab:f=8952703
goto b
aa:f=8952984
goto b
Y:f=8987399
goto b
V:f=8850815
goto b
U:f=8524692
goto b
T:f=8482294
goto b
X:ch= *_i32(a,uint32(aD))
ci= *_i32(a,uint32(ch)+16)
cj= *_i32(a,uint32(ci)+4)
f=cj+20
goto b
Q:aC= *_i32(a,uint32(s))
cg=int32(*_u8(a,uint32(aC)+16))
aD=aC+8
aE=cg
goto R
d:x=l0
Q=h
R=l2
S=l3
T=i
y=l5
U=c
V=g
aj=u
goto j
M:cn= *_i32(a,uint32(d)+56)
if cn==0{u=K
goto d
}
goto N
O:cr= *_i32(a,uint32(d)+84)
if cr==0{u=L
goto d
}
goto P
i:cv= *_i32(a,uint32(d)+28)
if cv!=0{goto ag
}
ah: *_i32(a,uint32(d)+84)=0
*_i32(a,uint32(d)+80)=J
u=L
goto d
ag:cw= *_i32(a,uint32(d)+116)
if cw==0{goto ai
}
cx=Fn15037(m,d,5)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx== -1{cz= *_i32(a,uint32(d)+104)
x=l0
Q=h
R=l2
S=l3
T=i
y=l5
U=c
V=g
aj=cz
goto j
}
ai:j=d+112
if j==0{goto c
}
cA= *_i32(a,uint32(j)+32)
if cA==0{goto c
}
cB= *_i32(a,uint32(j)+36)
if cB==0{goto c
}
b= *_i32(a,uint32(j)+28)
if b==0{goto c
}
cC= *_i32(a,uint32(b))
if cC!=j{goto c
}
ah= *_i32(a,uint32(b)+4)
switch ah-57{case 0,12,16,34,46,56:goto k
case 1,2,3,4,5,6,7,8,9,10,11,13,14,15,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,35,36,37,38,39,40,41,42,43,44,45,47,48,49,50,51,52,53,54,55:goto c
default:}
if ah==666{goto k
}
if ah!=42{goto c
}
k:if J== -1{goto aj
}
t=J
ak:if 9<uint32(t){goto c
}
cD= *_i32(a,uint32(b)+136)
if cD==0{goto al
}
am:cH= *_i32(a,uint32(b)+40)
if cH== -2{goto l
}
cI=Fn14998(m,j,5)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI== -2{goto c
}
cK= *_i32(a,uint32(j)+4)
if cK!=0{goto c
}
cL= *_i32(a,uint32(b)+108)
cM= *_i32(a,uint32(b)+92)
cN= *_i32(a,uint32(b)+116)
if cL-cM!=0-cN{goto c
}
l:aH= *_i32(a,uint32(b)+132)
if t!=aH{goto an
}
ao: *_i32(a,uint32(b)+136)=0
c:goto ah
aj:t=6
goto ak
al:cE= *_i32(a,uint32(b)+132)
aG=12
cF= *_i32(a,uint32(cE*aG)+uint32(_consts[2]))
cG= *_i32(a,uint32(t*aG)+uint32(_consts[2]))
if cF==cG{goto l
}
goto am
an:if aH!=0{goto m
}
cO= *_i32(a,uint32(b)+uint32(_consts[3]))
switch cO{case 0:goto m
case 1:goto ap
default:}
cR= *_i32(a,uint32(b)+76)
ai=cR<<1-2
bC= *_i32(a,uint32(b)+68)
cS=0
*_u16(a,uint32(ai+bC))=uint16(cS)
if ai!=0{goto aq
}
ar: *_i32(a,uint32(b)+uint32(_consts[4]))=0
as: *_i32(a,uint32(b)+uint32(_consts[3]))=0
m: *_i32(a,uint32(b)+132)=t
P=t*12
cT=int32(*_u16(a,uint32(P)+uint32(_consts[5])))
*_i32(a,uint32(b)+144)=cT
cU=int32(*_u16(a,uint32(P)+uint32(_consts[6])))
*_i32(a,uint32(b)+140)=cU
cV=int32(*_u16(a,uint32(P)+uint32(_consts[7])))
*_i32(a,uint32(b)+128)=cV
cW=int32(*_u16(a,uint32(P)+uint32(_consts[8])))
*_i32(a,uint32(b)+124)=cW
goto ao
ap:w= *_i32(a,uint32(b)+76)
aI=1
cP= *_i32(a,uint32(b)+68)
aJ=cP+w<<(uint(aI)%32)
e= *_i32(a,uint32(b)+44)
aK=w&3
if aK!=0{goto at
}
aR=aJ
aS=w
au:if 3<=uint32(w-aI){goto av
}
aw:ba=1
cQ= *_i32(a,uint32(b)+64)
bb=cQ+e<<(uint(ba)%32)
bc=e&3
if bc==0{goto ax
}
bd=bc
be=bb
ay:O=be-2
bf=int32(*_u16(a,uint32(O)))
bg=bf-e
if uint32(bg)<=uint32(bf){goto az
}
bh=0
aA: *_u16(a,uint32(O))=uint16(bh)
bi=bd-1
if bi!=0{bd=bi
be=O
goto ay
}
bj=O
bk=e& -4
aB:if 3<=uint32(e-ba){goto aC
}
aD: *_i32(a,uint32(b)+uint32(_consts[4]))=1
goto as
at:aL=aK
aM=aJ
aE:N=aM-2
aN=int32(*_u16(a,uint32(N)))
aO=aN-e
if uint32(aO)<=uint32(aN){goto aF
}
aP=0
aG: *_u16(a,uint32(N))=uint16(aP)
aQ=aL-1
if aQ!=0{aL=aQ
aM=N
goto aE
}
aR=N
aS=w& -4
goto au
aF:aP=aO
goto aG
av:k=aR-8
aT=aS
aH:aU=int32(*_u16(a,uint32(k)))
aV=aU-e
if uint32(aV)<=uint32(aU){goto aI
}
aW=0
aJ: *_u16(a,uint32(k))=uint16(aW)
aX=k+6
aY=int32(*_u16(a,uint32(aX)))
aZ=aY-e
if uint32(aZ)<=uint32(aY){goto aK
}
a0=0
aL: *_u16(a,uint32(aX))=uint16(a0)
a1=k+4
a2=int32(*_u16(a,uint32(a1)))
a3=a2-e
if uint32(a3)<=uint32(a2){goto aM
}
a4=0
aN: *_u16(a,uint32(a1))=uint16(a4)
a5=k+2
a6=int32(*_u16(a,uint32(a5)))
a7=a6-e
if uint32(a7)<=uint32(a6){goto aO
}
a8=0
aP: *_u16(a,uint32(a5))=uint16(a8)
a9=aT-4
if a9!=0{k=k-8
aT=a9
goto aH
}
goto aw
aI:aW=aV
goto aJ
aK:a0=aZ
goto aL
aM:a4=a3
goto aN
aO:a8=a7
goto aP
ax:bj=bb
bk=e
goto aB
az:bh=bg
goto aA
aC:l=bj-8
bl=bk
aQ:bm=int32(*_u16(a,uint32(l)))
bn=bm-e
if uint32(bn)<=uint32(bm){goto aR
}
bo=0
aS: *_u16(a,uint32(l))=uint16(bo)
bp=l+6
bq=int32(*_u16(a,uint32(bp)))
br=bq-e
if uint32(br)<=uint32(bq){goto aT
}
bs=0
aU: *_u16(a,uint32(bp))=uint16(bs)
bt=l+4
bu=int32(*_u16(a,uint32(bt)))
bv=bu-e
if uint32(bv)<=uint32(bu){goto aV
}
bw=0
aW: *_u16(a,uint32(bt))=uint16(bw)
bx=l+2
by=int32(*_u16(a,uint32(bx)))
bz=by-e
if uint32(bz)<=uint32(by){goto aX
}
bA=0
aY: *_u16(a,uint32(bx))=uint16(bA)
bB=bl-4
if bB!=0{l=l-8
bl=bB
goto aQ
}
goto aD
aR:bo=bn
goto aS
aT:bs=br
goto aU
aV:bw=bv
goto aW
aX:bA=bz
goto aY
aq:base.MemoryFill(m,bC,int32(0),ai)
goto ar
}
func Fn2919(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ap,bG,w,U,x,aq,n,y,ar,z,A,as,b,j,k,B int32
var C,V,D,W,at,E,X,au,F,Y,l,av,aw,o,G,ax int32
var Z,H,ay,az int32
var I,aa,ab,ac,s,q,t,J,bH,bI,aA,aB,aC,aD,aE,bJ int64
var aF,aG,aH,aI,aJ,K,L,N,O,p,e,c,d,ad,ae,aK int64
var aL,aM,aN,af,aO,aP,aQ,aR,aS,ag,aT,aU,aV,aW,aX,aY int64
var ah,aZ,a0,a1,a2,a3,a4,a5,ai,a6,a7,a8,a9,ba,bb,aj int64
var ak,bc,bd,be,bf,bg,bh,bi,al,am,bj,bk,bl,bm,an,bn int64
var bo,bp,bq,ao,br,f,g,h,i,u,r,v,P,bK,bL,bs int64
var bt,bu,bv,bw,bM,bx,by,bz,bA,bB,Q,R,S,T,bC,bD int64
var bE,bF int64
ap=0
bG= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=bG+l2
w=l0+16
I= *_i64(a,uint32(w)+8)
U=base.I32_wrap_i64(I)&15
aa= *_i64(a,uint32(w))
ab= *_i64(a,uint32(l0)+8)
ac= *_i64(a,uint32(l0))
x=(ap-l1)&7
if x==ap{b=l1
j=l2
p=I
e=aa
c=ab
k=U
d=ac
goto b
}
if l2<x{b=l1
j=l2
p=I
e=aa
c=ab
k=U
d=ac
goto b
}
aq=x
n=l1
s=I
q=aa
t=ab
y=U
J=ac
g:switch y{case 0,1,2,3,4,5,6,7:goto h
case 8,9,10,11,12,13,14:goto i
case 15:goto j
default:z=n
K=s
L=q
N=t
A=y
O=J
}
c:as=aq-1
if as!=0{aq=as
n=z
s=K
q=L
t=N
y=A
J=O
goto g
}
b=z
j=l2-x
p=K
e=L
c=N
k=A
d=O
b:B=b+j&-16
if 7<=uint32(k-1){goto k
}
if j<16{l=b
f=p
g=e
h=c
i=d
goto a
}
at=k<<3
a3=base.I64_extend_i32_u(at)
a4=base.I64_extend_i32_u(64-at)
E=b
a5=e
ai=c
a6=d
l:a7= *_i64(a,uint32(E))
a8=a7<<(uint(a3)%64)|int64(uint64(a5)>>(uint(a4)%64))
a9= -8663945395140668459
ba=5545529020109919103
bb=5
aj=(base.I64_rotl((int64(uint64(a8*a9)>>33)|a8*-8601547726154366976)*ba^a6,int64(27))+ai)*bb+1390208809
ak= *_i64(a,uint32(E+8))
bc=ak<<(uint(a3)%64)|int64(uint64(a7)>>(uint(a4)%64))
bd=31
be=(int64(uint64(bc*ba)>>(uint(bd)%64))|bc*5659660229084708864)*a9
bf=(aj+base.I64_rotl(be^ai,bd))*bb+944331445
X=E+16
if uint32(X)<uint32(B){E=X
a5=ak
ai=bf
a6=aj
goto l
}
l=X
f=be
g=ak
h=bf
i=aj
a:av=j&15
if av!=0{goto m
}
bC=f
bD=g
bE=h
az=k
bF=i
n: *_i64(a,uint32(l0)+8)=bE
*_i64(a,uint32(l0))=bF
*_i64(a,uint32(w))=bD
*_i64(a,uint32(w)+8)=base.I64_extend_i32_s(az)|bC&-256
return
d:ar=1
z=n+ar
K=aI
L=aJ
N=t
A=y+ar
O=J
goto c
j:aA= -8663945395140668459
aB=5545529020109919103
aC=(q*-8601547726154366976|int64(uint64(q*aA)>>33))*aB
aD=5
aE=(base.I64_rotl(aC^J,int64(27))+t)*aD+1390208809
bJ=int64(*_u8(a,uint32(n)))
aF=bJ<<56|int64(uint64(s)>>8)
aG=31
aH=(int64(uint64(aF*aB)>>(uint(aG)%64))|aF*5659660229084708864)*aA
z=n+1
K=aH
L=aC
N=(aE+base.I64_rotl(aH^t,aG))*aD+944331445
A=0
O=aE
goto c
i:bI=int64(*_u8(a,uint32(n)))
aI=bI<<56|int64(uint64(s)>>8)
aJ=q
goto d
h:bH=int64(*_u8(a,uint32(n)))
aI=s
aJ=bH<<56|int64(uint64(q)>>8)
goto d
o:if j<16{l=b
f=p
g=e
h=c
i=d
goto a
}
au=k<<3
bg=base.I64_extend_i32_u(au+ -64)
bh=base.I64_extend_i32_u(128-au)
F=b
bi=p
al=e
am=c
bj=d
p:bk= -8663945395140668459
bl=5545529020109919103
bm=5
an=(base.I64_rotl((al*-8601547726154366976|int64(uint64(al*bk)>>33))*bl^bj,int64(27))+am)*bm+1390208809
bn= *_i64(a,uint32(F))
bo=bn<<(uint(bg)%64)|int64(uint64(bi)>>(uint(bh)%64))
bp=31
bq=(an+base.I64_rotl((int64(uint64(bo*bl)>>(uint(bp)%64))|bo*5659660229084708864)*bk^am,bp))*bm+944331445
ao= *_i64(a,uint32(F+8))
br=ao<<(uint(bg)%64)|int64(uint64(bn)>>(uint(bh)%64))
Y=F+16
if uint32(Y)<uint32(B){F=Y
bi=ao
al=br
am=bq
bj=an
goto p
}
l=Y
f=ao
g=br
h=bq
i=an
goto a
k:switch k{case 0:default:goto o
case 8:goto q
}
if j<16{l=b
f=p
g=e
h=c
i=d
goto a
}
D=b
ag=c
aT=d
r:aU= *_i64(a,uint32(D))
aV= -8663945395140668459
aW=5545529020109919103
aX=(int64(uint64(aU*aV)>>33)|aU*-8601547726154366976)*aW
aY=5
ah=(base.I64_rotl(aX^aT,int64(27))+ag)*aY+1390208809
aZ= *_i64(a,uint32(D+8))
a0=31
a1=(int64(uint64(aZ*aW)>>(uint(a0)%64))|aZ*5659660229084708864)*aV
a2=(ah+base.I64_rotl(a1^ag,a0))*aY+944331445
W=D+16
if uint32(W)<uint32(B){D=W
ag=a2
aT=ah
goto r
}
l=W
f=a1
g=aX
h=a2
i=ah
goto a
q:if j<16{l=b
f=p
g=e
h=c
i=d
goto a
}
C=b
ad=e
ae=c
aK=d
s:aL= -8663945395140668459
aM=5545529020109919103
aN=5
af=(base.I64_rotl((ad*-8601547726154366976|int64(uint64(ad*aL)>>33))*aM^aK,int64(27))+ae)*aN+1390208809
aO= *_i64(a,uint32(C))
aP=31
aQ=(int64(uint64(aO*aM)>>(uint(aP)%64))|aO*5659660229084708864)*aL
aR=(af+base.I64_rotl(aQ^ae,aP))*aN+944331445
aS= *_i64(a,uint32(C+8))
V=C+16
if uint32(V)<uint32(B){C=V
ad=aS
ae=aR
aK=af
goto s
}
l=V
f=aQ
g=aS
h=aR
i=af
goto a
m:aw=av
o=l
u=f
r=g
v=h
G=k
P=i
t:switch G{case 0,1,2,3,4,5,6,7:goto u
case 8,9,10,11,12,13,14:goto v
case 15:goto w
default:Z=o
Q=u
R=r
S=v
H=G
T=P
}
e:ay=aw-1
if ay!=0{aw=ay
o=Z
u=Q
r=R
v=S
G=H
P=T
goto t
}
bC=Q
bD=R
bE=S
az=H
bF=T
goto n
f:ax=1
Z=o+ax
Q=bA
R=bB
S=v
H=G+ax
T=P
goto e
w:bs= -8663945395140668459
bt=5545529020109919103
bu=(r*-8601547726154366976|int64(uint64(r*bs)>>33))*bt
bv=5
bw=(base.I64_rotl(bu^P,int64(27))+v)*bv+1390208809
bM=int64(*_u8(a,uint32(o)))
bx=bM<<56|int64(uint64(u)>>8)
by=31
bz=(int64(uint64(bx*bt)>>(uint(by)%64))|bx*5659660229084708864)*bs
Z=o+1
Q=bz
R=bu
S=(bw+base.I64_rotl(bz^v,by))*bv+944331445
H=0
T=bw
goto e
v:bL=int64(*_u8(a,uint32(o)))
bA=bL<<56|int64(uint64(u)>>8)
bB=r
goto f
u:bK=int64(*_u8(a,uint32(o)))
bA=u
bB=bK<<56|int64(uint64(r)>>8)
goto f
}
func Fn4167(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aK,aL,aM,b,Z,aa,B,ab,ac,g,C,ad,o,aN,ae,aO int32
var D,af,aP,ag,E,ah,h,F,ai,p,aQ,aj,aR,ak,G,q int32
var e,r,i,j,H,al,s,aS,am,aT,I,an,k,J,ao,t int32
var aU,ap,aV,K,aq,ar,u,as,L,aW,at,au,av,N,aw,l int32
var O,ax,v,aX,ay,aY,az,P,w,aZ,Q,a0,a1,aA,aB,a2 int32
var a3,aC,a4,a5,a6,R,a7,a8,a9,aD,ba,bb,d,bc,bd,be int32
var aE,S,aF,x,bf,y,bg,bh,bi,bj,z,T,bk,U,V,aG int32
var W,n,X,aH,A,bl,aI,bm,Y,aJ,c,bn int32
var bo,f int64
_=aW
aK=m.G0
aL=m.G4
if aK-aL<65536{goto d
}
aM=m.G0
m.G0=aM-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto e
}
b=l1
f:Z=int32(*_u8(a,uint32(b)))
switch Z{case 0:goto g
case 1,2,3,4,5,6,7,8,9,10,11,12:z=b
goto c
case 13:goto h
default:}
switch Z-45{case 0:goto i
default:z=b
case 15:goto j
}
c:T=z+1
if T!=l2{b=T
goto f
}
bk= *_i32(a,uint32(l0)+76)
U=T
V=bk
k:aG= *_i32(a,uint32(l0)+72)
W= *_i32(a,uint32(l0)+68)
n=U-V
if uint32(aG)<uint32(W+n){goto l
}
Y=W
aJ=V
m:if n!=0{goto n
}
o: *_i32(a,uint32(l0)+68)=n+Y
c=U
a:bn=m.G0
m.G0=bn+32
return c
d:base.Wasm_trap_unreachable()
for{}
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
t: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
u: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
v: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
e:U=l1
V=l1
goto k
g:av= *_i32(a,uint32(l0)+72)
N= *_i32(a,uint32(l0)+68)
aw= *_i32(a,uint32(l0)+76)
l=b-aw
if uint32(av)<uint32(N+l){goto w
}
az=aw
P=N
x:if l!=0{goto y
}
z:w=l+P
*_i32(a,uint32(l0)+68)=w
aZ=int32(*_u8(a,uint32(l0)+128))
if aZ==1{goto A
}
*_i32(a,uint32(l0)+76)=b+1
aE= *_i32(a,uint32(l0)+72)
if uint32(aE)<uint32(w+3){goto B
}
y=w
C:bg=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
*_u8(a,uint32(y)+2)=uint8(bg)
bh=int32(*(*uint16)(unsafe.Add(a,_consts[10])))
*_u16(a,uint32(y))=uint16(bh)
*_i32(a,uint32(l0)+68)=y+3
bi= *_i32(a,uint32(l0)+44)
Fn3912(m,bi,b,45)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
z=b
goto c
h:q= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(l0)+68)
r= *_i32(a,uint32(l0)+76)
i=b+1
if uint32(l2)<=uint32(i){goto D
}
k=i-r
if uint32(q)<uint32(e+k){goto E
}
K=e
aq=r
F:if k!=0{goto G
}
H:ar=K+k
*_i32(a,uint32(l0)+68)=ar
u=10
*_u8(a,uint32(ar-1))=uint8(u)
as=b+2
*_i32(a,uint32(l0)+76)=as
L=int32(*_u8(a,uint32(b)+1))
aW=base.B2i32(L==u)
if L==u{goto I
}
at=i
J: *_i32(a,uint32(l0)+76)=at
if L==u{goto K
}
au=b
L:z=au
goto c
i:aP= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aP)+4)=b-1
ag= *_i32(a,uint32(l0)+72)
E= *_i32(a,uint32(l0)+68)
ah= *_i32(a,uint32(l0)+76)
h=b-ah
if uint32(ag)<uint32(E+h){goto M
}
ak=ah
G=E
N:if h!=0{goto O
}
P: *_i32(a,uint32(l0))=3096
*_i32(a,uint32(l0)+68)=h+G
c=b+1
goto a
j:aa= *_i32(a,uint32(l0)+72)
B= *_i32(a,uint32(l0)+68)
ab=b+1
ac= *_i32(a,uint32(l0)+76)
g=ab-ac
if uint32(aa)<uint32(B+g){goto Q
}
D=B
af=ac
R:if g!=0{goto S
}
T: *_i32(a,uint32(l0))=3095
*_i32(a,uint32(l0)+68)=g+D
c=ab
goto a
Q:C= *_i32(a,uint32(l0)+64)
ad=g+aa-C+4096
o=Fn4328(m,C,ad)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(l0)+64)=o
if o==0{goto v
}
*_i32(a,uint32(l0)+72)=o+ad
ae=o+(B-C)
*_i32(a,uint32(l0)+68)=ae
aO= *_i32(a,uint32(l0)+76)
D=ae
af=aO
goto R
b:return 0
S:base.MemoryCopy(m,D,af,g)
goto T
M:F= *_i32(a,uint32(l0)+64)
ai=h+ag-F+4096
p=Fn4328(m,F,ai)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(l0)+64)=p
if p==0{goto u
}
*_i32(a,uint32(l0)+72)=p+ai
aj=p+(E-F)
*_i32(a,uint32(l0)+68)=aj
aR= *_i32(a,uint32(l0)+76)
ak=aR
G=aj
goto N
O:base.MemoryCopy(m,G,ak,h)
goto P
D:j=b-r
if uint32(q)<uint32(e+j){goto U
}
I=e
an=r
V:if j!=0{goto W
}
X: *_i32(a,uint32(l0)+4)=3093
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=j+I
c=i
goto a
U:H= *_i32(a,uint32(l0)+64)
al=j+q-H+4096
s=Fn4328(m,H,al)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto t
}
*_i32(a,uint32(l0)+72)=s+al
am=s+(e-H)
*_i32(a,uint32(l0)+68)=am
aT= *_i32(a,uint32(l0)+76)
I=am
an=aT
goto V
W:base.MemoryCopy(m,I,an,j)
goto X
E:J= *_i32(a,uint32(l0)+64)
ao=k+q-J+4096
t=Fn4328(m,J,ao)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto s
}
*_i32(a,uint32(l0)+72)=t+ao
ap=t+(e-J)
*_i32(a,uint32(l0)+68)=ap
aV= *_i32(a,uint32(l0)+76)
K=ap
aq=aV
goto F
G:base.MemoryCopy(m,K,aq,k)
goto H
I:at=as
goto J
K:au=i
goto L
w:O= *_i32(a,uint32(l0)+64)
ax=l+av-O+4096
v=Fn4328(m,O,ax)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto r
}
*_i32(a,uint32(l0)+72)=v+ax
ay=v+(N-O)
*_i32(a,uint32(l0)+68)=ay
aY= *_i32(a,uint32(l0)+76)
az=aY
P=ay
goto x
y:base.MemoryCopy(m,P,az,l)
goto z
A:Q= *_i32(a,uint32(l0)+32)
a0= *_i32(a,uint32(Q))
if a0==0{goto Y
}
aA= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(Q)+4)=aA
aB=aA
Z:a2= *_i32(a,uint32(l0)+44)
Fn3912(m,a2,aB,13)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
aC= *_i32(a,uint32(l0)+32)
bo= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(aC)+16)=bo
a4=int32(*_u8(a,uint32(l0)+120))
if a4&16==0{goto aa
}
R=aC
ab:a7=int32(*_u8(a,uint32(R)+44))
if a7&1!=0{goto ac
}
aD=R
ad:ba= *_i32(a,uint32(l0)+12)
bb= *_i32(a,uint32(l0)+8)
d=m.T0[bb].(func(*base.Module,int32,int32,int32)int32)(m,l0,aD,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto ae
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
be= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=be
c=l2
goto a
Y:a1= *_i32(a,uint32(Q)+4)
aB=a1
goto Z
aa:Fn4163(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
a6= *_i32(a,uint32(l0)+32)
R=a6
goto ab
ac:Fn4164(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
a9= *_i32(a,uint32(l0)+32)
aD=a9
goto ad
ae:bd= *_i32(a,uint32(l0)+124)
if bd==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto a
}
c=l2
goto a
B:S= *_i32(a,uint32(l0)+64)
aF=aE-S+4099
x=Fn4328(m,S,aF)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto q
}
*_i32(a,uint32(l0)+72)=aF+x
y=x+(w-S)
goto C
l:X= *_i32(a,uint32(l0)+64)
aH=n+aG-X+4096
A=Fn4328(m,X,aH)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
*_i32(a,uint32(l0)+64)=A
if A==0{goto p
}
*_i32(a,uint32(l0)+72)=aH+A
aI=A+(W-X)
*_i32(a,uint32(l0)+68)=aI
bm= *_i32(a,uint32(l0)+76)
Y=aI
aJ=bm
goto m
n:base.MemoryCopy(m,Y,aJ,n)
goto o
}
func Fn4212(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aL,aM,aN,b,aa,ab,C,ac,ad,h,D,ae,p,aO,af,aP int32
var E,ag,ah,F,ai,aj,i,G,ak,q,aQ,al,aR,am,H,aS int32
var r,e,s,j,k,I,an,t,aT,ao,aU,J,ap,l,K,aq int32
var u,aV,ar,aW,L,as,at,v,au,N,aX,av,aw,ax,O,ay int32
var n,P,az,w,aY,aA,aZ,Q,aB,x,a0,a1,a2,a3,f,aC int32
var aD,a4,a5,a6,a7,R,a8,a9,ba,aE,bb,bc,S,bd,be,d int32
var bf,aF,T,aG,y,bg,z,bh,bi,bj,bk,A,U,bl,V,W int32
var aH,X,o,Y,aI,B,bm,aJ,bn,Z,aK,c,bo int32
var g int64
_=aX
aL=m.G0
aM=m.G4
if aL-aM<65536{goto e
}
aN=m.G0
m.G0=aN-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:aa=int32(*_u8(a,uint32(b)))
switch aa{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:A=b
goto c
case 13:goto i
default:}
switch aa-45{case 0:goto j
default:A=b
case 15:goto k
}
c:U=A+1
if U!=l2{b=U
goto g
}
bl= *_i32(a,uint32(l0)+76)
V=U
W=bl
l:aH= *_i32(a,uint32(l0)+72)
X= *_i32(a,uint32(l0)+68)
o=V-W
if uint32(aH)<uint32(X+o){goto m
}
Z=X
aK=W
n:if o!=0{goto o
}
p: *_i32(a,uint32(l0)+68)=o+Z
c=V
a:bo=m.G0
m.G0=bo+32
return c
e:base.Wasm_trap_unreachable()
for{}
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
t: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
u: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
v: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
w: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
f:V=l1
W=l1
goto l
h:ax= *_i32(a,uint32(l0)+72)
O= *_i32(a,uint32(l0)+68)
ay= *_i32(a,uint32(l0)+76)
n=b-ay
if uint32(ax)<uint32(O+n){goto x
}
Q=O
aB=ay
y:if n!=0{goto z
}
A:x=n+Q
*_i32(a,uint32(l0)+68)=x
a0=int32(*_u8(a,uint32(l0)+128))
if a0==1{goto B
}
*_i32(a,uint32(l0)+76)=b+1
aF= *_i32(a,uint32(l0)+72)
if uint32(aF)<uint32(x+3){goto C
}
z=x
D:bh=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
*_u8(a,uint32(z)+2)=uint8(bh)
bi=int32(*(*uint16)(unsafe.Add(a,_consts[10])))
*_u16(a,uint32(z))=uint16(bi)
*_i32(a,uint32(l0)+68)=z+3
bj= *_i32(a,uint32(l0)+44)
Fn3912(m,bj,b,45)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
A=b
goto c
i:r= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(l0)+68)
s= *_i32(a,uint32(l0)+76)
j=b+1
if uint32(l2)<=uint32(j){goto E
}
l=j-s
if uint32(r)<uint32(e+l){goto F
}
L=e
as=s
G:if l!=0{goto H
}
I:at=L+l
*_i32(a,uint32(l0)+68)=at
v=10
*_u8(a,uint32(at-1))=uint8(v)
au=b+2
*_i32(a,uint32(l0)+76)=au
N=int32(*_u8(a,uint32(b)+1))
aX=base.B2i32(N==v)
if N==v{goto J
}
av=j
K: *_i32(a,uint32(l0)+76)=av
if N==v{goto L
}
aw=b
M:A=aw
goto c
k:ah= *_i32(a,uint32(l0)+72)
F= *_i32(a,uint32(l0)+68)
ai=b+1
aj= *_i32(a,uint32(l0)+76)
i=ai-aj
if uint32(ah)<uint32(F+i){goto N
}
am=aj
H=F
O:if i!=0{goto P
}
Q: *_i32(a,uint32(l0)+68)=i+H
*_i32(a,uint32(l0))=3137
aS= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aS)+4)=b
c=ai
goto a
j:ab= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+68)
ac=b+1
ad= *_i32(a,uint32(l0)+76)
h=ac-ad
if uint32(ab)<uint32(C+h){goto R
}
E=C
ag=ad
S:if h!=0{goto T
}
U: *_i32(a,uint32(l0))=3141
*_i32(a,uint32(l0)+68)=h+E
c=ac
goto a
R:D= *_i32(a,uint32(l0)+64)
ae=h+ab-D+4096
p=Fn4328(m,D,ae)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(l0)+64)=p
if p==0{goto w
}
*_i32(a,uint32(l0)+72)=ae+p
af=p+(C-D)
*_i32(a,uint32(l0)+68)=af
aP= *_i32(a,uint32(l0)+76)
E=af
ag=aP
goto S
b:return 0
T:base.MemoryCopy(m,E,ag,h)
goto U
N:G= *_i32(a,uint32(l0)+64)
ak=i+ah-G+4096
q=Fn4328(m,G,ak)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto v
}
*_i32(a,uint32(l0)+72)=q+ak
al=q+(F-G)
*_i32(a,uint32(l0)+68)=al
aR= *_i32(a,uint32(l0)+76)
am=aR
H=al
goto O
P:base.MemoryCopy(m,H,am,i)
goto Q
E:k=b-s
if uint32(r)<uint32(e+k){goto V
}
J=e
ap=s
W:if k!=0{goto X
}
Y: *_i32(a,uint32(l0)+4)=3138
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=k+J
c=j
goto a
V:I= *_i32(a,uint32(l0)+64)
an=k+r-I+4096
t=Fn4328(m,I,an)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto u
}
*_i32(a,uint32(l0)+72)=t+an
ao=t+(e-I)
*_i32(a,uint32(l0)+68)=ao
aU= *_i32(a,uint32(l0)+76)
J=ao
ap=aU
goto W
X:base.MemoryCopy(m,J,ap,k)
goto Y
F:K= *_i32(a,uint32(l0)+64)
aq=l+r-K+4096
u=Fn4328(m,K,aq)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto t
}
*_i32(a,uint32(l0)+72)=u+aq
ar=u+(e-K)
*_i32(a,uint32(l0)+68)=ar
aW= *_i32(a,uint32(l0)+76)
L=ar
as=aW
goto G
H:base.MemoryCopy(m,L,as,l)
goto I
J:av=au
goto K
L:aw=j
goto M
x:P= *_i32(a,uint32(l0)+64)
az=n+ax-P+4096
w=Fn4328(m,P,az)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto s
}
*_i32(a,uint32(l0)+72)=az+w
aA=w+(O-P)
*_i32(a,uint32(l0)+68)=aA
aZ= *_i32(a,uint32(l0)+76)
Q=aA
aB=aZ
goto y
z:base.MemoryCopy(m,Q,aB,n)
goto A
B:a1= *_i32(a,uint32(l0)+44)
a2= *_i32(a,uint32(l0)+80)
Fn3912(m,a1,a2,15)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
f= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(f)+40)=2
aC= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(f)+16)=aC
aD= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(f)+20)=aD
a4= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(f)+4)=a4
if aC==aD{d=f
goto d
}
a5=int32(*_u8(a,uint32(l0)+120))
if a5&16==0{goto Z
}
R=f
aa:a8=int32(*_u8(a,uint32(R)+44))
if a8&1!=0{goto ab
}
aE=R
ac:bb= *_i32(a,uint32(l0)+12)
bc= *_i32(a,uint32(l0)+8)
S=m.T0[bc].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
*_i32(a,uint32(l0)+32)=S
if S!=0{d=S
goto d
}
be= *_i32(a,uint32(l0)+124)
if be!=0{goto ad
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
d:g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
bf= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bf
c=l2
goto a
Z:Fn4163(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
a7= *_i32(a,uint32(l0)+32)
R=a7
goto aa
ab:Fn4164(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
ba= *_i32(a,uint32(l0)+32)
aE=ba
goto ac
ad:c=l2
goto a
C:T= *_i32(a,uint32(l0)+64)
aG=aF-T+4099
y=Fn4328(m,T,aG)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto r
}
*_i32(a,uint32(l0)+72)=aG+y
z=y+(x-T)
goto D
m:Y= *_i32(a,uint32(l0)+64)
aI=o+aH-Y+4096
B=Fn4328(m,Y,aI)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
*_i32(a,uint32(l0)+64)=B
if B==0{goto q
}
*_i32(a,uint32(l0)+72)=aI+B
aJ=B+(X-Y)
*_i32(a,uint32(l0)+68)=aJ
bn= *_i32(a,uint32(l0)+76)
Z=aJ
aK=bn
goto n
o:base.MemoryCopy(m,Z,aK,o)
goto p
}
func Fn4217(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aL,aM,aN,b,aa,ab,C,ac,ad,h,D,ae,p,aO,af,aP int32
var E,ag,ah,F,ai,aj,i,G,ak,q,aQ,al,aR,H,am,r int32
var e,s,j,k,I,an,t,aS,ao,aT,J,ap,l,K,aq,u int32
var aU,ar,aV,L,as,at,v,au,N,aW,av,aw,ax,O,ay,n int32
var P,az,w,aX,aA,aY,aB,Q,x,aZ,a0,a1,a2,f,aC,aD int32
var a3,a4,a5,a6,R,a7,a8,a9,aE,ba,bb,S,bc,bd,d,be int32
var aF,T,aG,y,bf,z,bg,bh,bi,bj,A,U,bk,V,W,aH int32
var X,o,Y,aI,B,bl,aJ,bm,Z,aK,c,bn int32
var g int64
_=aW
aL=m.G0
aM=m.G4
if aL-aM<65536{goto e
}
aN=m.G0
m.G0=aN-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:aa=int32(*_u8(a,uint32(b)))
switch aa{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:A=b
goto c
case 13:goto i
default:}
switch aa-45{case 0:goto j
default:A=b
case 15:goto k
}
c:U=A+1
if U!=l2{b=U
goto g
}
bk= *_i32(a,uint32(l0)+76)
V=U
W=bk
l:aH= *_i32(a,uint32(l0)+72)
X= *_i32(a,uint32(l0)+68)
o=V-W
if uint32(aH)<uint32(X+o){goto m
}
Z=X
aK=W
n:if o!=0{goto o
}
p: *_i32(a,uint32(l0)+68)=o+Z
c=V
a:bn=m.G0
m.G0=bn+32
return c
e:base.Wasm_trap_unreachable()
for{}
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
t: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
u: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
v: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
w: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
f:V=l1
W=l1
goto l
h:ax= *_i32(a,uint32(l0)+72)
O= *_i32(a,uint32(l0)+68)
ay= *_i32(a,uint32(l0)+76)
n=b-ay
if uint32(ax)<uint32(O+n){goto x
}
aB=ay
Q=O
y:if n!=0{goto z
}
A:x=n+Q
*_i32(a,uint32(l0)+68)=x
aZ=int32(*_u8(a,uint32(l0)+128))
if aZ==1{goto B
}
*_i32(a,uint32(l0)+76)=b+1
aF= *_i32(a,uint32(l0)+72)
if uint32(aF)<uint32(x+3){goto C
}
z=x
D:bg=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
*_u8(a,uint32(z)+2)=uint8(bg)
bh=int32(*(*uint16)(unsafe.Add(a,_consts[10])))
*_u16(a,uint32(z))=uint16(bh)
*_i32(a,uint32(l0)+68)=z+3
bi= *_i32(a,uint32(l0)+44)
Fn3912(m,bi,b,45)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
A=b
goto c
i:r= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(l0)+68)
s= *_i32(a,uint32(l0)+76)
j=b+1
if uint32(l2)<=uint32(j){goto E
}
l=j-s
if uint32(r)<uint32(e+l){goto F
}
L=e
as=s
G:if l!=0{goto H
}
I:at=L+l
*_i32(a,uint32(l0)+68)=at
v=10
*_u8(a,uint32(at-1))=uint8(v)
au=b+2
*_i32(a,uint32(l0)+76)=au
N=int32(*_u8(a,uint32(b)+1))
aW=base.B2i32(N==v)
if N==v{goto J
}
av=j
K: *_i32(a,uint32(l0)+76)=av
if N==v{goto L
}
aw=b
M:A=aw
goto c
k:ah= *_i32(a,uint32(l0)+72)
F= *_i32(a,uint32(l0)+68)
ai=b+1
aj= *_i32(a,uint32(l0)+76)
i=ai-aj
if uint32(ah)<uint32(F+i){goto N
}
H=F
am=aj
O:if i!=0{goto P
}
Q: *_i32(a,uint32(l0))=3145
*_i32(a,uint32(l0)+68)=i+H
c=ai
goto a
j:ab= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+68)
ac=b+1
ad= *_i32(a,uint32(l0)+76)
h=ac-ad
if uint32(ab)<uint32(C+h){goto R
}
E=C
ag=ad
S:if h!=0{goto T
}
U: *_i32(a,uint32(l0))=3144
*_i32(a,uint32(l0)+68)=h+E
c=ac
goto a
R:D= *_i32(a,uint32(l0)+64)
ae=h+ab-D+4096
p=Fn4328(m,D,ae)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(l0)+64)=p
if p==0{goto w
}
*_i32(a,uint32(l0)+72)=p+ae
af=p+(C-D)
*_i32(a,uint32(l0)+68)=af
aP= *_i32(a,uint32(l0)+76)
E=af
ag=aP
goto S
b:return 0
T:base.MemoryCopy(m,E,ag,h)
goto U
N:G= *_i32(a,uint32(l0)+64)
ak=i+ah-G+4096
q=Fn4328(m,G,ak)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto v
}
*_i32(a,uint32(l0)+72)=q+ak
al=q+(F-G)
*_i32(a,uint32(l0)+68)=al
aR= *_i32(a,uint32(l0)+76)
H=al
am=aR
goto O
P:base.MemoryCopy(m,H,am,i)
goto Q
E:k=b-s
if uint32(r)<uint32(e+k){goto V
}
J=e
ap=s
W:if k!=0{goto X
}
Y: *_i32(a,uint32(l0)+4)=3143
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=k+J
c=j
goto a
V:I= *_i32(a,uint32(l0)+64)
an=k+r-I+4096
t=Fn4328(m,I,an)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto u
}
*_i32(a,uint32(l0)+72)=t+an
ao=t+(e-I)
*_i32(a,uint32(l0)+68)=ao
aT= *_i32(a,uint32(l0)+76)
J=ao
ap=aT
goto W
X:base.MemoryCopy(m,J,ap,k)
goto Y
F:K= *_i32(a,uint32(l0)+64)
aq=l+r-K+4096
u=Fn4328(m,K,aq)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto t
}
*_i32(a,uint32(l0)+72)=u+aq
ar=u+(e-K)
*_i32(a,uint32(l0)+68)=ar
aV= *_i32(a,uint32(l0)+76)
L=ar
as=aV
goto G
H:base.MemoryCopy(m,L,as,l)
goto I
J:av=au
goto K
L:aw=j
goto M
x:P= *_i32(a,uint32(l0)+64)
az=n+ax-P+4096
w=Fn4328(m,P,az)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto s
}
*_i32(a,uint32(l0)+72)=w+az
aA=w+(O-P)
*_i32(a,uint32(l0)+68)=aA
aY= *_i32(a,uint32(l0)+76)
aB=aY
Q=aA
goto y
z:base.MemoryCopy(m,Q,aB,n)
goto A
B:a0= *_i32(a,uint32(l0)+44)
a1= *_i32(a,uint32(l0)+80)
Fn3912(m,a0,a1,15)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
f= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(f)+40)=2
aC= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(f)+16)=aC
aD= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(f)+20)=aD
a3= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(f)+4)=a3
if aC==aD{d=f
goto d
}
a4=int32(*_u8(a,uint32(l0)+120))
if a4&16==0{goto Z
}
R=f
aa:a7=int32(*_u8(a,uint32(R)+44))
if a7&1!=0{goto ab
}
aE=R
ac:ba= *_i32(a,uint32(l0)+12)
bb= *_i32(a,uint32(l0)+8)
S=m.T0[bb].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
*_i32(a,uint32(l0)+32)=S
if S!=0{d=S
goto d
}
bd= *_i32(a,uint32(l0)+124)
if bd!=0{goto ad
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
d:g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
be= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=be
c=l2
goto a
Z:Fn4163(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
a6= *_i32(a,uint32(l0)+32)
R=a6
goto aa
ab:Fn4164(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
a9= *_i32(a,uint32(l0)+32)
aE=a9
goto ac
ad:c=l2
goto a
C:T= *_i32(a,uint32(l0)+64)
aG=aF-T+4099
y=Fn4328(m,T,aG)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto r
}
*_i32(a,uint32(l0)+72)=aG+y
z=y+(x-T)
goto D
m:Y= *_i32(a,uint32(l0)+64)
aI=o+aH-Y+4096
B=Fn4328(m,Y,aI)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
*_i32(a,uint32(l0)+64)=B
if B==0{goto q
}
*_i32(a,uint32(l0)+72)=aI+B
aJ=B+(X-Y)
*_i32(a,uint32(l0)+68)=aJ
bm= *_i32(a,uint32(l0)+76)
Z=aJ
aK=bm
goto n
o:base.MemoryCopy(m,Z,aK,o)
goto p
}
func Fn5863(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,W,X,b,Y,Z,c,aa,ab,d,ac,ad,e,ae,af,f int32
var ag,ah,g,ai,aj,h,ak,al,i,am,an,j,ao,ap,k,aq int32
var ar,l,as,at,n,au,av,o,aw,ax,p,ay,az,q,aA,aB int32
var r,aC,aD,s,aE,aF,t,aG,aH,u,aI,aJ,v,aK,aL,w int32
var aM,aN,x,aO,aP,y,aQ,aR,z,aS,aT,A,aU,aV,B,aW int32
var aX,C,aY,aZ,D,a0,a1,E,a2,a3,F,a4,a5,G,a6,a7 int32
var H,a8,a9,I,ba,bb,J,bc,bd,K,be,bf,L,bg,bh,N int32
var bi,bj,O,bk,bl,P,bm,bn,Q,bo,bp,R,bq,br,S,bs int32
var bt,T,bu,bv,U,bw,bx,by,bz,bA,bB int32
Fn11233(m,8683553)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[11]))
if W==0{goto b
}
X= *(*int32)(unsafe.Add(a,_consts[12]))
b=Fn13251(m,X,8761504,5)
a=m.M
if b==0{goto b
}
Y= *_i32(a,uint32(b))
Z= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(Y)+56)=Z
b:c=0
*(*int32)(unsafe.Add(a,_consts[11]))=c
aa= *(*int32)(unsafe.Add(a,_consts[13]))
if aa==c{goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[12]))
d=Fn13251(m,ab,8535854,17)
a=m.M
if d==0{goto c
}
ac= *_i32(a,uint32(d))
ad= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(ac)+56)=ad
c:e=0
*(*int32)(unsafe.Add(a,_consts[13]))=e
ae= *(*int32)(unsafe.Add(a,_consts[14]))
if ae==e{goto d
}
af= *(*int32)(unsafe.Add(a,_consts[12]))
f=Fn13251(m,af,8943244,7)
a=m.M
if f==0{goto d
}
ag= *_i32(a,uint32(f))
ah= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(ag)+56)=ah
d:g=0
*(*int32)(unsafe.Add(a,_consts[14]))=g
ai= *(*int32)(unsafe.Add(a,_consts[15]))
if ai==g{goto e
}
aj= *(*int32)(unsafe.Add(a,_consts[12]))
h=Fn13251(m,aj,8807893,7)
a=m.M
if h==0{goto e
}
ak= *_i32(a,uint32(h))
al= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(ak)+56)=al
e:i=0
*(*int32)(unsafe.Add(a,_consts[15]))=i
am= *(*int32)(unsafe.Add(a,_consts[16]))
if am==i{goto f
}
an= *(*int32)(unsafe.Add(a,_consts[12]))
j=Fn13251(m,an,8651686,6)
a=m.M
if j==0{goto f
}
ao= *_i32(a,uint32(j))
ap= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(ao)+56)=ap
f:k=0
*(*int32)(unsafe.Add(a,_consts[16]))=k
aq= *(*int32)(unsafe.Add(a,_consts[17]))
if aq==k{goto g
}
ar= *(*int32)(unsafe.Add(a,_consts[12]))
l=Fn13251(m,ar,8651495,7)
a=m.M
if l==0{goto g
}
as= *_i32(a,uint32(l))
at= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(as)+56)=at
g:n=0
*(*int32)(unsafe.Add(a,_consts[17]))=n
au= *(*int32)(unsafe.Add(a,_consts[18]))
if au==n{goto h
}
av= *(*int32)(unsafe.Add(a,_consts[12]))
o=Fn13251(m,av,8532111,11)
a=m.M
if o==0{goto h
}
aw= *_i32(a,uint32(o))
ax= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(aw)+56)=ax
h:p=0
*(*int32)(unsafe.Add(a,_consts[18]))=p
ay= *(*int32)(unsafe.Add(a,_consts[19]))
if ay==p{goto i
}
az= *(*int32)(unsafe.Add(a,_consts[12]))
q=Fn13251(m,az,8566627,9)
a=m.M
if q==0{goto i
}
aA= *_i32(a,uint32(q))
aB= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(aA)+56)=aB
i:r=0
*(*int32)(unsafe.Add(a,_consts[19]))=r
aC= *(*int32)(unsafe.Add(a,_consts[20]))
if aC==r{goto j
}
aD= *(*int32)(unsafe.Add(a,_consts[12]))
s=Fn13251(m,aD,8968224,9)
a=m.M
if s==0{goto j
}
aE= *_i32(a,uint32(s))
aF= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(aE)+56)=aF
j:t=0
*(*int32)(unsafe.Add(a,_consts[20]))=t
aG= *(*int32)(unsafe.Add(a,_consts[21]))
if aG==t{goto k
}
aH= *(*int32)(unsafe.Add(a,_consts[12]))
u=Fn13251(m,aH,8869593,8)
a=m.M
if u==0{goto k
}
aI= *_i32(a,uint32(u))
aJ= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(aI)+56)=aJ
k:v=0
*(*int32)(unsafe.Add(a,_consts[21]))=v
aK= *(*int32)(unsafe.Add(a,_consts[22]))
if aK==v{goto l
}
aL= *(*int32)(unsafe.Add(a,_consts[12]))
w=Fn13251(m,aL,8662114,9)
a=m.M
if w==0{goto l
}
aM= *_i32(a,uint32(w))
aN= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(aM)+56)=aN
l:x=0
*(*int32)(unsafe.Add(a,_consts[22]))=x
aO= *(*int32)(unsafe.Add(a,_consts[23]))
if aO==x{goto m
}
aP= *(*int32)(unsafe.Add(a,_consts[12]))
y=Fn13251(m,aP,8687314,9)
a=m.M
if y==0{goto m
}
aQ= *_i32(a,uint32(y))
aR= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(aQ)+56)=aR
m:z=0
*(*int32)(unsafe.Add(a,_consts[23]))=z
aS= *(*int32)(unsafe.Add(a,_consts[24]))
if aS==z{goto n
}
aT= *(*int32)(unsafe.Add(a,_consts[12]))
A=Fn13251(m,aT,8929889,9)
a=m.M
if A==0{goto n
}
aU= *_i32(a,uint32(A))
aV= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(aU)+56)=aV
n:B=0
*(*int32)(unsafe.Add(a,_consts[24]))=B
aW= *(*int32)(unsafe.Add(a,_consts[25]))
if aW==B{goto o
}
aX= *(*int32)(unsafe.Add(a,_consts[12]))
C=Fn13251(m,aX,8929566,9)
a=m.M
if C==0{goto o
}
aY= *_i32(a,uint32(C))
aZ= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(aY)+56)=aZ
o:D=0
*(*int32)(unsafe.Add(a,_consts[25]))=D
a0= *(*int32)(unsafe.Add(a,_consts[26]))
if a0==D{goto p
}
a1= *(*int32)(unsafe.Add(a,_consts[12]))
E=Fn13251(m,a1,8929869,9)
a=m.M
if E==0{goto p
}
a2= *_i32(a,uint32(E))
a3= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(a2)+56)=a3
p:F=0
*(*int32)(unsafe.Add(a,_consts[26]))=F
a4= *(*int32)(unsafe.Add(a,_consts[27]))
if a4==F{goto q
}
a5= *(*int32)(unsafe.Add(a,_consts[12]))
G=Fn13251(m,a5,8914814,8)
a=m.M
if G==0{goto q
}
a6= *_i32(a,uint32(G))
a7= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(a6)+56)=a7
q:H=0
*(*int32)(unsafe.Add(a,_consts[27]))=H
a8= *(*int32)(unsafe.Add(a,_consts[28]))
if a8==H{goto r
}
a9= *(*int32)(unsafe.Add(a,_consts[12]))
I=Fn13251(m,a9,8950853,11)
a=m.M
if I==0{goto r
}
ba= *_i32(a,uint32(I))
bb= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(ba)+56)=bb
r:J=0
*(*int32)(unsafe.Add(a,_consts[28]))=J
bc= *(*int32)(unsafe.Add(a,_consts[29]))
if bc==J{goto s
}
bd= *(*int32)(unsafe.Add(a,_consts[12]))
K=Fn13251(m,bd,8955979,11)
a=m.M
if K==0{goto s
}
be= *_i32(a,uint32(K))
bf= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(be)+56)=bf
s:L=0
*(*int32)(unsafe.Add(a,_consts[29]))=L
bg= *(*int32)(unsafe.Add(a,_consts[30]))
if bg==L{goto t
}
bh= *(*int32)(unsafe.Add(a,_consts[12]))
N=Fn13251(m,bh,8950711,13)
a=m.M
if N==0{goto t
}
bi= *_i32(a,uint32(N))
bj= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(bi)+56)=bj
t:O=0
*(*int32)(unsafe.Add(a,_consts[30]))=O
bk= *(*int32)(unsafe.Add(a,_consts[31]))
if bk==O{goto u
}
bl= *(*int32)(unsafe.Add(a,_consts[12]))
P=Fn13251(m,bl,8524304,5)
a=m.M
if P==0{goto u
}
bm= *_i32(a,uint32(P))
bn= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(bm)+56)=bn
u:Q=0
*(*int32)(unsafe.Add(a,_consts[31]))=Q
bo= *(*int32)(unsafe.Add(a,_consts[32]))
if bo==Q{goto v
}
bp= *(*int32)(unsafe.Add(a,_consts[12]))
R=Fn13251(m,bp,8524384,4)
a=m.M
if R==0{goto v
}
bq= *_i32(a,uint32(R))
br= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(bq)+56)=br
v:S=0
*(*int32)(unsafe.Add(a,_consts[32]))=S
bs= *(*int32)(unsafe.Add(a,_consts[33]))
if bs==S{goto w
}
bt= *(*int32)(unsafe.Add(a,_consts[12]))
T=Fn13251(m,bt,8943004,8)
a=m.M
if T==0{goto w
}
bu= *_i32(a,uint32(T))
bv= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(bu)+56)=bv
w:U=0
*(*uint8)(unsafe.Add(a,_consts[34]))=uint8(U)
*(*int32)(unsafe.Add(a,_consts[33]))=U
bw= *(*int32)(unsafe.Add(a,_consts[35]))
if bw==4417{goto y
}
z:by=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if by==1{goto A
}
x:Fn13408(m,l1,l0)
a=m.M
bB=m.ExcPending
if bB==0{return 0
}
a:return 0
y:bx= *(*int32)(unsafe.Add(a,_consts[36]))
*(*int32)(unsafe.Add(a,_consts[35]))=bx
goto z
A:Fn13313(m,27992888)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn13313(m,27992832)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto x
goto x
}
func Fn7123(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,aG,d,C,aH,aI,aJ,D,R,aK,s,S,aL,T,U,aM int32
var aN,e,h,E,V,W,X,aO,F,G,H,I,aP,Y,Z,aQ int32
var aa,J,aR,aS,ab,ac,aT,ad,ae,af,ag,aU,aV,f,aW,aX int32
var aY,aZ,a0,i,ah,t,ai,u,n,a1,j,o,a2,aj,a3,ak int32
var a4,b,K,L,N,a5,a6,a7,a8,a9,al,ba,am,bb,an,bc int32
var ao,bd,O,ap,aq,ar,as,at,be,au,bf,bg,k,c,l,p int32
var P,q,Q,v,bh,bi,av,bj,bk,bl,aw,bm,w,bn,bo,ax int32
var g,ay,bp,bq,br,bs,bt,bu,bv,bw,x,az,bx,aA,y,by int32
var z,bz,bA,aB,bB,bC,bD,bE,bF,bG,aC,A,bH,bI,aD,aE int32
var bJ,B,bK,bL,aF,bM,bN,bO int32
var bP int64
_,_=a8,bs
r=0
aG=m.G0
d=aG-32
m.G0=d
C= *_i32(a,uint32(l0)+28)
if l2!=0{goto p
}
Y=1
if C!=Y{goto q
}
J=l0+48
aR=int32(*_u8(a,uint32(l0)+56))
if aR==6{goto r
}
ab=1
ac=Fn11520(m,J,ab)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ac!=0{i=ac
goto d
}
ad=J
ae=9
af=ab
ag=4
s:Fn11503(m,ae,af,0,ag,ad)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=d+32
return
g:Fn11511(m,2,8521593,0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto b
e:bM= *(*int32)(unsafe.Add(a,_consts[38]))
Fn11514(m,bM,1,8939128,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
h:q= *_i32(a,uint32(k))
Q=q-32
v=Fn13708(m,P,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if c!=8{goto c
}
if l==0{goto c
}
bi= *(*int32)(unsafe.Add(a,_consts[39]))
if p!=bi{goto c
}
bP= *_i64(a,uint32(v))
if bP!=7308057374787985247{goto c
}
av=Fn11802(m,l)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if av==0{goto c
}
Fn13803(m,Q)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bl+1
*_i32(a,uint32(Q))=l
x=av
az=776
t: *_i32(a,uint32(q-24))=az
Fn11415(m,v)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aA=q-16
y= *_i32(a,uint32(aA))
if y!=0{goto u
}
v:aC= *_i32(a,uint32(k))
A= *_i32(a,uint32(x)+8)
*_i32(a,uint32(aC)+32)=A
bH=int32(*_u8(a,uint32(A)+4))
if bH&64!=0{goto w
}
bI= *_i32(a,uint32(A))
*_i32(a,uint32(A))=bI+1
aD=262
x: *_i32(a,uint32(aC)+40)=aD
aE= *_i32(a,uint32(k))
bJ= *_i32(a,uint32(x)+12)
B= *_i32(a,uint32(bJ)+4)
*_i32(a,uint32(aE)+48)=B
bK=int32(*_u8(a,uint32(B)+4))
if bK&64!=0{goto y
}
bL= *_i32(a,uint32(B))
*_i32(a,uint32(B))=bL+1
aF=262
z: *_i32(a,uint32(aE)+56)=aF
*_i32(a,uint32(q-8))=1
*_i32(a,uint32(aA))=x
*_i32(a,uint32(q-12))=p
goto b
A:at= *_i32(a,uint32(l0)+16)
be= *(*int32)(unsafe.Add(a,_consts[40]))
if at!=0{goto B
}
au=be
C:bf=Fn11547(m,l1,au)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto b
}
k=l1
c=K
l=O
p=N
P=L
goto h
i:k=l0+16
c=ap
l=aq
p=ar
P=as
goto h
j:N=Fn12028(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if N==0{goto D
}
an= *_i32(a,uint32(b)+4)
if an&64!=0{goto f
}
bc= *_i32(a,uint32(b))
ao=bc-1
*_i32(a,uint32(b))=ao
if ao!=0{goto f
}
if an&128!=0{goto E
}
Fn11415(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
f:O=0
if l2==O{goto A
}
ap=K
aq=O
ar=N
as=L
goto i
d:ah= *_i32(a,uint32(i)+16)
if uint32(ah)<2{goto e
}
t=i+20
ai=t+ah
u=t
F:if uint32(ai-2)<uint32(u){goto e
}
n=Fn37982(m,u,58,ai-1-u)
a=m.M
if n==0{goto e
}
a1=int32(*_u8(a,uint32(n)+1))
if a1!=58{u=n+1
goto F
}
j=n-t
o=Fn11462(m,(j+28)&-8)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(o)+16)=j
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
aj=o+20
if j!=0{goto G
}
H:a3=0
*_u8(a,uint32(j+aj))=uint8(a3)
ak=2
a4= *_i32(a,uint32(i)+16)
b=o
K=a4-j-ak
L=n+ak
goto j
k:if h!=0{goto g
}
i=e
goto d
l:if h!=0{goto I
}
if f==0{i=e
goto d
}
aY=int32(*_u8(a,uint32(e)+4))
if aY&64==0{goto J
}
K:a0= *_i32(a,uint32(f)+16)
b=e
K=a0
L=f+20
goto j
L:aV= *_i32(a,uint32(E))
f=aV
goto l
p:if C==1{goto M
}
D=C
N:if uint32(D-3)<=4294967293{goto O
}
s=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S!=8{goto P
}
aN= *_i32(a,uint32(s))
e=r
h=aN
m:if D==1{goto k
}
E=l0- -64
V=int32(*_u8(a,uint32(l0)+72))
if V==6{goto L
}
if V==1{goto k
}
W=2
X=Fn11520(m,E,W)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if X!=0{f=X
goto l
}
F=9
G=E
H=W
I=5
n:Fn11503(m,F,H,0,I,G)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
M:Fn13870(m,8192,9088899,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *(*int32)(unsafe.Add(a,_consts[41]))
if aI!=0{goto b
}
aJ= *_i32(a,uint32(l0)+28)
D=aJ
goto N
a:return
O:R=1
Fn11502(m,R,2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
F=R
G=r
H=r
I=0
goto n
P:if S==6{goto Q
}
T=1
U=Fn11520(m,s,T)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if U!=0{e=U
h=0
goto m
}
F=9
G=s
H=T
I=34
goto n
Q:aL= *_i32(a,uint32(s))
e=aL
h=0
goto m
q:Z=1
Fn11502(m,Z,Z)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aa=0
ad=aa
ae=Y
af=r
ag=aa
goto s
r:aS= *_i32(a,uint32(J))
i=aS
goto d
I:if f==0{goto g
}
aW= *_i32(a,uint32(f)+16)
aX= *_i32(a,uint32(h)+16)
ap=aW
aq=h
ar=aX
as=f+20
goto i
J:aZ= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aZ+1
goto K
G:base.MemoryCopy(m,aj,t,j)
goto H
D:a6= *(*int32)(unsafe.Add(a,_consts[41]))
if a6==0{goto R
}
S:al= *_i32(a,uint32(b)+4)
if al&64!=0{goto b
}
ba= *_i32(a,uint32(b))
am=ba-1
*_i32(a,uint32(b))=am
if am!=0{goto b
}
if al&128!=0{goto T
}
Fn11415(m,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
R: *_i32(a,uint32(d))=b
a7= *(*int32)(unsafe.Add(a,_consts[38]))
a8=Fn11991(m,a7,0,8457296,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto S
T:Fn38023(m,b)
a=m.M
goto b
E:Fn38023(m,b)
a=m.M
goto f
B:au=at
goto C
c:aw=Fn13251(m,p+48,v,c)
a=m.M
if aw==0{goto U
}
bv= *_i32(a,uint32(aw))
Fn13803(m,Q)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
x=bv
az=0
goto t
U:Fn11415(m,v)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
w=(c+28)& -8
if 32769<=uint32(w){goto V
}
ax=d-(w+15)&-16
m.G0=ax
g=ax
W: *_i32(a,uint32(g)+16)=c
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
ay=g+20
if c!=0{goto X
}
Y:bp=0
*_u8(a,uint32(ay+c))=uint8(bp)
bq= *_i32(a,uint32(p)+4)
*_i32(a,uint32(d)+16)=bq
*_i32(a,uint32(d)+20)=g
br= *(*int32)(unsafe.Add(a,_consts[38]))
bs=Fn11991(m,br,0,8457100,d+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if uint32(w)<32769{goto b
}
Fn11415(m,g)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
V:bn=Fn11462(m,w)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
g=bn
goto W
X:base.MemoryCopy(m,ay,P,c)
goto Y
u:by=int32(*_u8(a,uint32(y)+6))
if by&4!=0{goto Z
}
aa:bD= *_i32(a,uint32(k))
Fn13803(m,bD+32)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(k))
Fn13803(m,bF+48)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto v
Z:z= *_i32(a,uint32(y)+8)
bz=int32(*_u8(a,uint32(z)+4))
if bz&64!=0{goto o
}
bA= *_i32(a,uint32(z))
aB=bA-1
*_i32(a,uint32(z))=aB
if aB!=0{goto o
}
Fn11415(m,z)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
o:Fn13573(m,y)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto aa
w:aD=6
goto x
y:aF=6
goto z
}
func Fn7958(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,f,c,at,au,av,aw,ax,C,K,L,N,ay,k,O,az int32
var aA,v,aB,aC,q,r,aD,P,aE,aF,Q,aG,aH,aI,d,aJ int32
var aK,aL,D,aM,aN,aO,aP,i,aQ,R,S,e,T,aR,aS,U int32
var aT,b,w,l,aU,aV,V,aW,s,o,aX,x,aY,aZ,a0,W int32
var a1,a2,X,a3,a4,a5,E,a6,a7,a8,a9,ba,h,bb,bc,t int32
var p,bd,y,be,bf,bg,Y,z,bh,bi,bj,Z,bk,bl,bm,aa int32
var bn,bo,bp,ab,bq,br,bs,ac,bt,bu,bv,ad,bw,bx,by,ae int32
var bz,bA,bB,af,bC,bD,bE,ag,F,u,bF,ah,ai,bG,A,aj int32
var ak,bH,al,am,bI,an,ao,ap,bJ,g,G,B,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS,bT,bU,bV,aq,bW,ar,bX,bY,bZ,b0,b1 int32
var as,b2 int32
var b3,n,H,j,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,I int64
_=b0
J=0
f=m.G0
c=f+ -64
m.G0=c
*_i32(a,uint32(c)+56)=J
*_i64(a,uint32(c)+32)=0
*_i32(a,uint32(c)+28)=J
at= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f+-44))=f+ -32
*_i32(a,uint32(f+-48))=f+ -36
*_i32(a,uint32(c)+12)=f+ -8
*_i32(a,uint32(c)+8)=f+ -40
*_i32(a,uint32(c)+4)=f+ -12
*_i32(a,uint32(c))=f+ -4
au=Fn11538(m,at,8785016,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au== -1{goto c
}
C= *_i32(a,uint32(c)+60)
K=int32(*_u8(a,uint32(C)+8))
if K==10{goto d
}
k=C
O=K
e:if O&255!=6{goto f
}
v= *_i32(a,uint32(k))
aB=int32(*_u8(a,uint32(k)+9))
if aB!=0{goto g
}
h:q= *_i32(a,uint32(v)+16)
r=Fn11462(m,(q+28)&-8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(r)+16)=q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
P=r+20
if q!=0{goto i
}
j:aE=0
*_u8(a,uint32(q+P))=uint8(aE)
aF=int32(*_u8(a,uint32(k)+9))
if aF!=0{goto k
}
l: *_i32(a,uint32(k))=r
*_i32(a,uint32(k)+8)=262
aH= *_i32(a,uint32(c)+60)
aI= *_i32(a,uint32(aH))
d=aI
m:aJ= *_i32(a,uint32(d)+16)
if aJ!=52{goto n
}
D= *_i32(a,uint32(c)+24)
if 4294967255<=uint32(D){goto o
}
b3= *_i64(a,uint32(c)+32)
if 256<=uint64(b3){goto p
}
i=Fn11462(m,(D+45)&-8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
R=D+17
*_i32(a,uint32(i)+16)=R
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
S=20
e=d+S
T=i+S
aR= *_i32(a,uint32(c)+52)
n=int64(*_u32(a,uint32(c)+24))
aS= *_i32(a,uint32(c)+56)
H=int64(*_u32(a,uint32(c)+28))
U=int32(*_u8(a,uint32(c)+32))
aT=m.G0
b=aT-384
m.G0=b
w=f+ -24
if w!=0{goto q
}
r:if uint64(n)<4294967279{goto s
}
Fn37036(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c- -64
return
a:return
c:aw= *(*int32)(unsafe.Add(a,_consts[41]))
Fn7880(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
d:L= *_i32(a,uint32(C))
N=L+8
*_i32(a,uint32(c)+60)=N
ay=int32(*_u8(a,uint32(L)+16))
k=N
O=ay
goto e
f:az= *(*int32)(unsafe.Add(a,_consts[42]))
Fn11514(m,az,1,8892568,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
g:aC= *_i32(a,uint32(v))
if uint32(aC)<2{d=v
goto m
}
goto h
i:base.MemoryCopy(m,P,v+20,q)
goto j
k:Q= *_i32(a,uint32(k))
aG= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=aG-1
goto l
n:aK= *(*int32)(unsafe.Add(a,_consts[42]))
Fn11514(m,aK,1,8824910,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
o:aM= *(*int32)(unsafe.Add(a,_consts[42]))
Fn11514(m,aM,2,8837389,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
p:aO= *(*int32)(unsafe.Add(a,_consts[42]))
Fn11514(m,aO,4,9386510,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
t:I= *_i64(a,uint32(c)+40)
if base.B2i32(uint64(I)<=uint64(base.I64_extend_i32_u(R)))&base.B2i32(18446744069414584345<uint64(I-4294967271))==0{goto u
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
as=base.I32_wrap_i64(I)
*_i32(a,uint32(i)+16)=as
b2=0
*_u8(a,uint32(T+as))=uint8(b2)
goto b
q: *_i64(a,uint32(w))=0
goto r
s:l=d+52
Fn37004(m,b+16,l,e)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn36941(m,b+80,b+16)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
V=16
aW=m.G0
s=aW-V
*_i32(a,uint32(s)+12)=b+V
o=0
v:aX= *_i32(a,uint32(s)+12)
x=0
*_u8(a,uint32(aX+o))=uint8(x)
aY= *_i32(a,uint32(s)+12)
*_u8(a,uint32(aY+o+1))=uint8(x)
aZ= *_i32(a,uint32(s)+12)
*_u8(a,uint32(aZ+o+2))=uint8(x)
a0= *_i32(a,uint32(s)+12)
*_u8(a,uint32(a0+o+3))=uint8(x)
W=o+4
if 64!=W{o=W
goto v
}
Fn36942(m,b+80,aS,H)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn36942(m,b+80,26751760,(0-H)&15)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
j=0
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
*_i64(a,uint32(b)+56)=j
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=j
*_i64(a,uint32(b)+32)=j
*_i64(a,uint32(b)+24)=j
*_u8(a,uint32(b)+16)=uint8(U)
X=b+16
Fn37006(m,X,X,64,l,1,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn36942(m,b+80,b+16,64)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(T))=uint8(a5)
E=i+21
Fn37006(m,E,aR,n,l,2,e)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn36942(m,b+80,E,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn36942(m,b+80,26751760,n&15)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i64(a,uint32(b)+8)=H
Fn36942(m,b+80,b+8,8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i64(a,uint32(b)+8)=n- -64
Fn36942(m,b+80,b+8,8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h=E+base.I32_wrap_i64(n)
Fn36943(m,b+80,h)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=m.G0
t=bc-16
*_i32(a,uint32(t)+12)=b+80
p=0
w:bd= *_i32(a,uint32(t)+12)
y=0
*_u8(a,uint32(bd+p))=uint8(y)
be= *_i32(a,uint32(t)+12)
*_u8(a,uint32(be+p+1))=uint8(y)
bf= *_i32(a,uint32(t)+12)
*_u8(a,uint32(bf+p+2))=uint8(y)
bg= *_i32(a,uint32(t)+12)
*_u8(a,uint32(bg+p+3))=uint8(y)
Y=p+4
if 256!=Y{p=Y
goto w
}
z=d+56
bh=int32(*_u8(a,uint32(z)))
bi=int32(*_u8(a,uint32(h)))
bj=bh^bi
*_u8(a,uint32(z))=uint8(bj)
Z=d+57
bk=int32(*_u8(a,uint32(Z)))
bl=int32(*_u8(a,uint32(h+1)))
bm=bk^bl
*_u8(a,uint32(Z))=uint8(bm)
aa=d+58
bn=int32(*_u8(a,uint32(aa)))
bo=int32(*_u8(a,uint32(h+2)))
bp=bn^bo
*_u8(a,uint32(aa))=uint8(bp)
ab=d+59
bq=int32(*_u8(a,uint32(ab)))
br=int32(*_u8(a,uint32(h+3)))
bs=bq^br
*_u8(a,uint32(ab))=uint8(bs)
ac=d+60
bt=int32(*_u8(a,uint32(ac)))
bu=int32(*_u8(a,uint32(h+4)))
bv=bt^bu
*_u8(a,uint32(ac))=uint8(bv)
ad=d+61
bw=int32(*_u8(a,uint32(ad)))
bx=int32(*_u8(a,uint32(h+5)))
by=bw^bx
*_u8(a,uint32(ad))=uint8(by)
ae=d+62
bz=int32(*_u8(a,uint32(ae)))
bA=int32(*_u8(a,uint32(h+6)))
bB=bz^bA
*_u8(a,uint32(ae))=uint8(bB)
af=d+63
bC=int32(*_u8(a,uint32(af)))
bD=int32(*_u8(a,uint32(h+7)))
bE=bC^bD
*_u8(a,uint32(af))=uint8(bE)
ag=1
F=0
x:u=l+F
bF=int32(*_u8(a,uint32(u)))
ah=ag+bF
*_u8(a,uint32(u))=uint8(ah)
ai=u+1
bG=int32(*_u8(a,uint32(ai)))
A=8
aj=bG+int32(uint32(ah)>>(uint(A)%32))
*_u8(a,uint32(ai))=uint8(aj)
ak=u+2
bH=int32(*_u8(a,uint32(ak)))
al=bH+int32(uint32(aj)>>(uint(A)%32))
*_u8(a,uint32(ak))=uint8(al)
am=u+3
bI=int32(*_u8(a,uint32(am)))
an=bI+int32(uint32(al)>>(uint(A)%32))
*_u8(a,uint32(am))=uint8(an)
ao=F+4
if 4!=ao{ag=int32(uint32(an)>>(uint(A)%32))
F=ao
goto x
}
if U&2==0{goto y
}
z:b4= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+360)=b4
b5= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+352)=b5
b6= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+344)=b6
b7= *_i64(a,uint32(e))
*_i64(a,uint32(b)+336)=b7
b8= *_i64(a,uint32(z))
*_i64(a,uint32(b)+368)=b8
ar=b+336
Fn37007(m,ar,ar,l,e)
a=m.M
*_i32(a,uint32(l))=1
b9= *_i64(a,uint32(b)+360)
*_i64(a,uint32(e)+24)=b9
ca= *_i64(a,uint32(b)+352)
*_i64(a,uint32(e)+16)=ca
cb= *_i64(a,uint32(b)+344)
*_i64(a,uint32(e)+8)=cb
cc= *_i64(a,uint32(b)+336)
*_i64(a,uint32(e))=cc
cd= *_i64(a,uint32(b)+368)
*_i64(a,uint32(z))=cd
A:if w!=0{goto B
}
C:m.G0=b+384
goto t
y:ap=0
bJ=m.G0
g=bJ-16
*_u8(a,uint32(g)+15)=uint8(ap)
G=ap
D:B=l+G
bK=int32(*_u8(a,uint32(B)))
bL=int32(*_u8(a,uint32(g)+15))
bM=bK|bL
*_u8(a,uint32(g)+15)=uint8(bM)
bN=int32(*_u8(a,uint32(B+1)))
bO=int32(*_u8(a,uint32(g)+15))
bP=bN|bO
*_u8(a,uint32(g)+15)=uint8(bP)
bQ=int32(*_u8(a,uint32(B+2)))
bR=int32(*_u8(a,uint32(g)+15))
bS=bQ|bR
*_u8(a,uint32(g)+15)=uint8(bS)
bT=int32(*_u8(a,uint32(B+3)))
bU=int32(*_u8(a,uint32(g)+15))
bV=bT|bU
*_u8(a,uint32(g)+15)=uint8(bV)
aq=G+4
if 4!=aq{G=aq
goto D
}
bW=int32(*_u8(a,uint32(g)+15))
if int32(uint32(bW-1)>>31)==0{goto A
}
goto z
B: *_i64(a,uint32(w))=n+17
goto C
u:Fn11415(m,i)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *(*int32)(unsafe.Add(a,_consts[42]))
b0=Fn11970(m,bZ,8435638,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto b
goto b
}
func Fn7960(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,h,c,aJ,aK,aL,aM,aN,J,U,V,W,aO,k,X,aP int32
var aQ,x,aR,aS,q,r,aT,Y,aU,aV,Z,aW,aX,aY,d,aZ int32
var a0,a1,a2,K,i,a3,aa,ab,e,ac,y,L,a4,a5,b,z int32
var a6,ad,l,a7,a8,a9,s,n,ba,A,bb,bc,bd,ae,be,bf int32
var bg,af,bh,ag,bi,bj,N,bk,bl,bm,bn,bo,bp,t,o,bq int32
var B,br,bs,bt,ah,ai,bu,f,C,bv,bw,aj,bx,by,ak,bz int32
var bA,bB,al,bC,bD,bE,am,bF,an,bG,u,p,bH,D,bI,bJ int32
var bK,ao,bL,E,bM,bN,bO,ap,bP,bQ,bR,aq,bS,bT,bU,ar int32
var bV,bW,bX,as,bY,bZ,b0,at,b1,b2,b3,au,b4,b5,b6,av int32
var b7,b8,b9,aw,O,v,ca,ax,ay,cb,F,az,aA,cc,aB,aC int32
var cd,aD,aE,aF,ce,g,P,G,cf,cg,ch,ci,cj,ck,cl,cm int32
var cn,co,cp,cq,aG,cr,aH,Q,H,cs,ct,cu,cv,cw,cx,aI int32
var cy,cz,cA,cB,cC int32
var I,R,w,j,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,S,cN int64
_,_=a1,cw
T=0
h=m.G0
c=h+ -64
m.G0=c
*_i32(a,uint32(c)+56)=T
*_i32(a,uint32(c)+36)=T
aJ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(h+-48))=h+ -28
*_i32(a,uint32(c)+12)=h+ -8
*_i32(a,uint32(c)+8)=h+ -32
*_i32(a,uint32(c)+4)=h+ -12
*_i32(a,uint32(c))=h+ -4
aK=Fn11538(m,aJ,8527508,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto d
}
J= *_i32(a,uint32(c)+60)
U=int32(*_u8(a,uint32(J)+8))
if U==10{goto e
}
k=J
X=U
f:if X&255!=6{goto g
}
x= *_i32(a,uint32(k))
aR=int32(*_u8(a,uint32(k)+9))
if aR!=0{goto h
}
i:q= *_i32(a,uint32(x)+16)
r=Fn11462(m,(q+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(r)+16)=q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
Y=r+20
if q!=0{goto j
}
k:aU=0
*_u8(a,uint32(q+Y))=uint8(aU)
aV=int32(*_u8(a,uint32(k)+9))
if aV!=0{goto l
}
m: *_i32(a,uint32(k))=r
*_i32(a,uint32(k)+8)=262
aX= *_i32(a,uint32(c)+60)
aY= *_i32(a,uint32(aX))
d=aY
n:aZ= *_i32(a,uint32(d)+16)
if aZ!=52{goto o
}
K= *_i32(a,uint32(c)+32)
if uint32(K)<=16{goto p
}
i=Fn11462(m,(K+11)&-8)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
aa=K-17
*_i32(a,uint32(i)+16)=aa
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
ab=20
e=d+ab
ac=i+ab
y=h+ -33
L= *_i32(a,uint32(c)+52)
I=int64(*_u32(a,uint32(c)+32))
a4= *_i32(a,uint32(c)+56)
R=int64(*_u32(a,uint32(c)+36))
a5=m.G0
b=a5-400
m.G0=b
z=h+ -24
if z!=0{goto q
}
r:if y!=0{goto s
}
t:ad= -1
if uint64(I)<17{H=ad
goto c
}
w=I-17
if 4294967279<=uint64(w){goto u
}
l=d+52
Fn37004(m,b+32,l,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn36941(m,b+96,b+32)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=m.G0
s=a9-16
*_i32(a,uint32(s)+12)=b+32
n=0
v:ba= *_i32(a,uint32(s)+12)
A=0
*_u8(a,uint32(ba+n))=uint8(A)
bb= *_i32(a,uint32(s)+12)
*_u8(a,uint32(bb+n+1))=uint8(A)
bc= *_i32(a,uint32(s)+12)
*_u8(a,uint32(bc+n+2))=uint8(A)
bd= *_i32(a,uint32(s)+12)
*_u8(a,uint32(bd+n+3))=uint8(A)
ae=n+4
if 64!=ae{n=ae
goto v
}
Fn36942(m,b+96,a4,R)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn36942(m,b+96,26751760,(0-R)&15)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
j=0
*_i64(a,uint32(b)+32)=j
*_i64(a,uint32(b)+88)=j
*_i64(a,uint32(b)+80)=j
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
*_i64(a,uint32(b)+56)=j
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=j
bg=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(b)+32)=uint8(bg)
af=b+32
Fn37006(m,af,af,64,l,1,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ag=int32(*_u8(a,uint32(b)+32))
bi=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(b)+32)=uint8(bi)
Fn36942(m,b+96,b+32,64)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
N=L+1
Fn36942(m,b+96,N,w)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn36942(m,b+96,26751760,(I-1)&15)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i64(a,uint32(b)+24)=R
Fn36942(m,b+96,b+24,8)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i64(a,uint32(b)+24)=I+47
Fn36942(m,b+96,b+24,8)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn36943(m,b+96,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=m.G0
t=bp-16
*_i32(a,uint32(t)+12)=b+96
o=0
w:bq= *_i32(a,uint32(t)+12)
B=0
*_u8(a,uint32(bq+o))=uint8(B)
br= *_i32(a,uint32(t)+12)
*_u8(a,uint32(br+o+1))=uint8(B)
bs= *_i32(a,uint32(t)+12)
*_u8(a,uint32(bs+o+2))=uint8(B)
bt= *_i32(a,uint32(t)+12)
*_u8(a,uint32(bt+o+3))=uint8(B)
ah=o+4
if 256!=ah{o=ah
goto w
}
ai=0
bu=m.G0
f=bu-16
*_i32(a,uint32(f)+12)=b
*_i32(a,uint32(f)+8)=N+base.I32_wrap_i64(w)
*_u8(a,uint32(f)+7)=uint8(ai)
C=ai
x:bv=int32(*_u8(a,uint32(f)+7))
bw= *_i32(a,uint32(f)+8)
aj=bw+C
bx=int32(*_u8(a,uint32(aj)))
by= *_i32(a,uint32(f)+12)
ak=by+C
bz=int32(*_u8(a,uint32(ak)))
bA=bv|(bx^bz)
*_u8(a,uint32(f)+7)=uint8(bA)
bB=int32(*_u8(a,uint32(f)+7))
al=1
bC=int32(*_u8(a,uint32(aj+al)))
bD=int32(*_u8(a,uint32(ak+al)))
bE=bB|(bC^bD)
*_u8(a,uint32(f)+7)=uint8(bE)
am=C+2
if 16!=am{C=am
goto x
}
bF=int32(*_u8(a,uint32(f)+7))
an=1
if int32(uint32(bF-an)>>31)-an!=0{goto y
}
Fn37006(m,ac,N,w,l,2,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
E=d+56
bM=int32(*_u8(a,uint32(E)))
bN=int32(*_u8(a,uint32(b)))
bO=bM^bN
*_u8(a,uint32(E))=uint8(bO)
ap=d+57
bP=int32(*_u8(a,uint32(ap)))
bQ=int32(*_u8(a,uint32(b)+1))
bR=bP^bQ
*_u8(a,uint32(ap))=uint8(bR)
aq=d+58
bS=int32(*_u8(a,uint32(aq)))
bT=int32(*_u8(a,uint32(b)+2))
bU=bS^bT
*_u8(a,uint32(aq))=uint8(bU)
ar=d+59
bV=int32(*_u8(a,uint32(ar)))
bW=int32(*_u8(a,uint32(b)+3))
bX=bV^bW
*_u8(a,uint32(ar))=uint8(bX)
as=d+60
bY=int32(*_u8(a,uint32(as)))
bZ=int32(*_u8(a,uint32(b)+4))
b0=bY^bZ
*_u8(a,uint32(as))=uint8(b0)
at=d+61
b1=int32(*_u8(a,uint32(at)))
b2=int32(*_u8(a,uint32(b)+5))
b3=b1^b2
*_u8(a,uint32(at))=uint8(b3)
au=d+62
b4=int32(*_u8(a,uint32(au)))
b5=int32(*_u8(a,uint32(b)+6))
b6=b4^b5
*_u8(a,uint32(au))=uint8(b6)
av=d+63
b7=int32(*_u8(a,uint32(av)))
b8=int32(*_u8(a,uint32(b)+7))
b9=b7^b8
*_u8(a,uint32(av))=uint8(b9)
aw=1
O=0
z:v=l+O
ca=int32(*_u8(a,uint32(v)))
ax=aw+ca
*_u8(a,uint32(v))=uint8(ax)
ay=v+1
cb=int32(*_u8(a,uint32(ay)))
F=8
az=cb+int32(uint32(ax)>>(uint(F)%32))
*_u8(a,uint32(ay))=uint8(az)
aA=v+2
cc=int32(*_u8(a,uint32(aA)))
aB=cc+int32(uint32(az)>>(uint(F)%32))
*_u8(a,uint32(aA))=uint8(aB)
aC=v+3
cd=int32(*_u8(a,uint32(aC)))
aD=cd+int32(uint32(aB)>>(uint(F)%32))
*_u8(a,uint32(aC))=uint8(aD)
aE=O+4
if 4!=aE{aw=int32(uint32(aD)>>(uint(F)%32))
O=aE
goto z
}
if ag&2==0{goto A
}
B:cD= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+376)=cD
cE= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+368)=cE
cF= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+360)=cF
cG= *_i64(a,uint32(e))
*_i64(a,uint32(b)+352)=cG
cH= *_i64(a,uint32(E))
*_i64(a,uint32(b)+384)=cH
aH=b+352
Fn37007(m,aH,aH,l,e)
a=m.M
*_i32(a,uint32(d+52))=1
cI= *_i64(a,uint32(b)+376)
*_i64(a,uint32(e)+24)=cI
cJ= *_i64(a,uint32(b)+368)
*_i64(a,uint32(e)+16)=cJ
cK= *_i64(a,uint32(b)+360)
*_i64(a,uint32(e)+8)=cK
cL= *_i64(a,uint32(b)+352)
*_i64(a,uint32(e))=cL
cM= *_i64(a,uint32(b)+384)
*_i64(a,uint32(E))=cM
C:if z!=0{goto D
}
E:Q=0
if y==Q{H=Q
goto c
}
*_u8(a,uint32(y))=uint8(ag)
H=Q
c:m.G0=b+400
if H!=0{goto F
}
S= *_i64(a,uint32(c)+40)
if base.B2i32(uint64(S)<=4294967270)&base.B2i32(uint64(S)<=uint64(base.I64_extend_i32_u(aa)))==0{goto G
}
aI=base.I32_wrap_i64(S)
*_i32(a,uint32(i)+16)=aI
cy=0
*_u8(a,uint32(ac+aI))=uint8(cy)
cz=Fn13254(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cz
Fn11570(m,l1,i)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cN=int64(*_u8(a,uint32(c)+31))
Fn11565(m,l1,cN)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
b:m.G0=c- -64
return
a:return
d:aM= *(*int32)(unsafe.Add(a,_consts[41]))
Fn7880(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
e:V= *_i32(a,uint32(J))
W=V+8
*_i32(a,uint32(c)+60)=W
aO=int32(*_u8(a,uint32(V)+16))
k=W
X=aO
goto f
g:aP= *(*int32)(unsafe.Add(a,_consts[42]))
Fn11514(m,aP,1,8892568,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
h:aS= *_i32(a,uint32(x))
if uint32(aS)<2{d=x
goto n
}
goto i
j:base.MemoryCopy(m,Y,x+20,q)
goto k
l:Z= *_i32(a,uint32(k))
aW= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=aW-1
goto m
o:a0= *(*int32)(unsafe.Add(a,_consts[42]))
a1=Fn11970(m,a0,8825828,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
p: *_i32(a,uint32(l1)+8)=2
goto b
q: *_i64(a,uint32(z))=0
goto r
s:a6=255
*_u8(a,uint32(y))=uint8(a6)
goto t
u:Fn37036(m)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:bG=m.G0
u=bG-16
*_i32(a,uint32(u)+12)=b
p=0
H:bH= *_i32(a,uint32(u)+12)
D=0
*_u8(a,uint32(bH+p))=uint8(D)
bI= *_i32(a,uint32(u)+12)
*_u8(a,uint32(bI+p+1))=uint8(D)
bJ= *_i32(a,uint32(u)+12)
*_u8(a,uint32(bJ+p+2))=uint8(D)
bK= *_i32(a,uint32(u)+12)
*_u8(a,uint32(bK+p+3))=uint8(D)
ao=p+4
if 16!=ao{p=ao
goto H
}
H=ad
goto c
A:aF=0
ce=m.G0
g=ce-16
*_u8(a,uint32(g)+15)=uint8(aF)
P=aF
I:G=l+P
cf=int32(*_u8(a,uint32(G)))
cg=int32(*_u8(a,uint32(g)+15))
ch=cf|cg
*_u8(a,uint32(g)+15)=uint8(ch)
ci=int32(*_u8(a,uint32(G+1)))
cj=int32(*_u8(a,uint32(g)+15))
ck=ci|cj
*_u8(a,uint32(g)+15)=uint8(ck)
cl=int32(*_u8(a,uint32(G+2)))
cm=int32(*_u8(a,uint32(g)+15))
cn=cl|cm
*_u8(a,uint32(g)+15)=uint8(cn)
co=int32(*_u8(a,uint32(G+3)))
cp=int32(*_u8(a,uint32(g)+15))
cq=co|cp
*_u8(a,uint32(g)+15)=uint8(cq)
aG=P+4
if 4!=aG{P=aG
goto I
}
cr=int32(*_u8(a,uint32(g)+15))
if int32(uint32(cr-1)>>31)==0{goto C
}
goto B
D: *_i64(a,uint32(z))=w
goto E
F:Fn11415(m,i)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
G:Fn11415(m,i)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *(*int32)(unsafe.Add(a,_consts[42]))
cw=Fn11970(m,cv,8435638,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto b
goto b
}
func Fn8346(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a6,b,a7,a8,a9,ba,Q,i,f,bb,R,bc,G,H,S,T int32
var U,l,V,n,W,X,o,bd,Y,Z,be,bf,aa,bg,p,bh int32
var bi,bj,bk,bl,bm,bn,ab,bo,bp,bq,br,ac,j,g,bs,ad int32
var bt,I,J,ae,af,ag,q,ah,r,ai,aj,s,bu,ak,al,bv int32
var bw,am,bx,K,by,t,h,bz,an,bA,L,N,ao,ap,aq,u int32
var ar,v,as,at,bB,bC,bD,bE,c,d,au,w,av,aw,bF,bG int32
var bH,bI,bJ,bK,ax,ay,bL,az,bM,bN,bO,x,k,e,bP,aA int32
var aB,bQ,y,aC,bR,aD,bS,aE,bT,z,aF,aG,bU,aH,bV,aI int32
var bW,A,aJ,bX,aK,bY,aL,bZ,B,aM,aN,b0,aO,b1,aP,b2 int32
var C,aQ,b3,aR,b4,aS,b5,D,aT,b6,aU,b7,aV,b8,E,aW int32
var b9,aX,aY,ca,O,cb,cc,cd,P,ce,cf,F,aZ,cg,a0,a1 int32
var ch,ci,cj,ck,cl,cm,a2,a3,cn,a4,co int32
var cp,a5,cq,cr int64
_=bD
a6=m.G0
b=a6-128
m.G0=b
if l2!=0{goto h
}
a5=0
*_i64(a,uint32(b)+104)=a5
*_i64(a,uint32(b)+112)=a5
bo= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+124
*_i32(a,uint32(b)+4)=b+112
*_i32(a,uint32(b)+8)=b+104
bp=Fn11538(m,bo,8792699,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp== -1{goto b
}
br= *_i32(a,uint32(b)+124)
ac= *_i32(a,uint32(br))
j= *_i32(a,uint32(ac)+16)
g= *(*int32)(unsafe.Add(a,_consts[43]))
if j!=g{goto i
}
ak=ac
al=j
j:bv=Fn8347(m,b+72,al,ak)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv== -1{goto b
}
am=b+72
*_i32(a,uint32(b)+124)=am
K=am
f:by= *_i32(a,uint32(K))
t= *_i32(a,uint32(by)+16)
h= *(*int32)(unsafe.Add(a,_consts[44]))
if t==h{goto g
}
bz=int32(*_u8(a,uint32(h)+16))
if bz&1!=0{goto k
}
aq=t
l:u= *_i32(a,uint32(aq)+8)
ar=base.B2i32(u==h)
if u==h{v=ar
goto c
}
if u!=0{aq=u
goto l
}
v=ar
c:as=v
m:if as!=0{goto g
}
at= *_i32(a,uint32(b)+124)
if at!=0{goto n
}
o:bC= *(*int32)(unsafe.Add(a,_consts[45]))
bD=Fn11970(m,bC,9050792,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
b:m.G0=b+128
return
h: *_i64(a,uint32(b)+112)=1
*_i64(a,uint32(b)+64)=16
*_i64(a,uint32(b)+104)=8
a7= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+124
*_i32(a,uint32(b)+20)=b+104
*_i32(a,uint32(b)+24)=b- -64
*_i32(a,uint32(b)+28)=b+112
a8=Fn11538(m,a7,8794484,b+16)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8== -1{goto b
}
ba= *_i32(a,uint32(b)+124)
Q= *_i32(a,uint32(ba))
i= *_i32(a,uint32(Q)+16)
f= *(*int32)(unsafe.Add(a,_consts[43]))
if i!=f{goto p
}
Y=Q
Z=i
q:be=Fn8347(m,b+72,Z,Y)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be== -1{goto b
}
aa=b+72
*_i32(a,uint32(b)+124)=aa
p=aa
r:bh= *_i32(a,uint32(p))
bi= *_i32(a,uint32(p)+4)
bj= *_i32(a,uint32(p)+8)
*_i32(a,uint32(b)+40)=bj
*_i32(a,uint32(b)+36)=bi
*_i32(a,uint32(b)+32)=bh
*_i32(a,uint32(b)+56)=4
cp= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+48)=cp
bk= *(*int32)(unsafe.Add(a,_consts[46]))
bl=Fn11548(m,b+88,bk,2,b+32,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn13803(m,b+32)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bl== -1{goto b
}
ab=b+88
*_i32(a,uint32(b)+124)=ab
K=ab
goto f
a:return
s:bg= *_i32(a,uint32(o))
*_i32(a,uint32(o))=bg+1
p=X
goto r
p:bb=int32(*_u8(a,uint32(f)+16))
if bb&1!=0{goto t
}
U=i
u:l= *_i32(a,uint32(U)+8)
V=base.B2i32(l==f)
if l==f{n=V
goto d
}
if l!=0{U=l
goto u
}
n=V
d:W=n
v:X= *_i32(a,uint32(b)+124)
o= *_i32(a,uint32(X))
if W==0{goto s
}
bd= *_i32(a,uint32(o)+16)
Y=o
Z=bd
goto q
t:R= *_i32(a,uint32(i)+312)
if R==0{goto w
}
bc= *_i32(a,uint32(i)+328)
G=bc
H=R-1
x:S= *_i32(a,uint32(G))
T=base.B2i32(S==f)
if S==f{n=T
goto d
}
if H!=0{G=G+4
H=H-1
goto x
}
n=T
goto d
w:W=0
goto v
y:bx= *_i32(a,uint32(s))
*_i32(a,uint32(s))=bx+1
K=aj
goto f
i:bs=int32(*_u8(a,uint32(g)+16))
if bs&1!=0{goto z
}
ag=j
A:q= *_i32(a,uint32(ag)+8)
ah=base.B2i32(q==g)
if q==g{r=ah
goto e
}
if q!=0{ag=q
goto A
}
r=ah
e:ai=r
B:aj= *_i32(a,uint32(b)+124)
s= *_i32(a,uint32(aj))
if ai==0{goto y
}
bu= *_i32(a,uint32(s)+16)
ak=s
al=bu
goto j
z:ad= *_i32(a,uint32(j)+312)
if ad==0{goto C
}
bt= *_i32(a,uint32(j)+328)
I=bt
J=ad-1
D:ae= *_i32(a,uint32(I))
af=base.B2i32(ae==g)
if ae==g{r=af
goto e
}
if J!=0{I=I+4
J=J-1
goto D
}
r=af
goto e
C:ai=0
goto B
g:c= *_i32(a,uint32(l0)+16)
d=c-88
au= *_i32(a,uint32(d))
if au!=0{goto E
}
F:bN=Fn11438(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(d))=bN
cq= *_i64(a,uint32(b)+112)
*_u32(a,uint32(c-80))=uint32(cq)
x=0
k=c-84
*_i32(a,uint32(k))=x
*_u8(a,uint32(c-68))=uint8(x)
*_i32(a,uint32(c-72))= -1
cr= *_i64(a,uint32(b)+104)
*_u32(a,uint32(c-76))=uint32(cr)
e=c-36
bP= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(bP)+16)
*_i32(a,uint32(e))=aA
aB=Fn13251(m,aA+48,8730179,14)
a=m.M
if aB!=0{goto G
}
y=x
H:aC=c+ -64
*_i32(a,uint32(aC))=y
bR= *_i32(a,uint32(y)+12)
if bR!=l1{goto I
}
aD=0
J: *_i32(a,uint32(aC))=aD
bS= *_i32(a,uint32(e))
aE=Fn13251(m,bS+48,8730194,12)
a=m.M
if aE!=0{goto K
}
z=x
L:aF=c-60
*_i32(a,uint32(aF))=z
aG=0
bU= *_i32(a,uint32(z)+12)
if bU!=l1{goto M
}
aH=aG
N: *_i32(a,uint32(aF))=aH
bV= *_i32(a,uint32(e))
aI=Fn13251(m,bV+48,8761130,15)
a=m.M
if aI!=0{goto O
}
A=0
P:aJ=c-56
*_i32(a,uint32(aJ))=A
bX= *_i32(a,uint32(A)+12)
if bX!=l1{goto Q
}
aK=0
R: *_i32(a,uint32(aJ))=aK
bY= *_i32(a,uint32(e))
aL=Fn13251(m,bY+48,8761114,15)
a=m.M
if aL!=0{goto S
}
B=aG
T:aM=c-52
*_i32(a,uint32(aM))=B
aN=0
b0= *_i32(a,uint32(B)+12)
if b0!=l1{goto U
}
aO=aN
V: *_i32(a,uint32(aM))=aO
b1= *_i32(a,uint32(e))
aP=Fn13251(m,b1+48,8761146,13)
a=m.M
if aP!=0{goto W
}
C=0
X:aQ=c-48
*_i32(a,uint32(aQ))=C
b3= *_i32(a,uint32(C)+12)
if b3!=l1{goto Y
}
aR=0
Z: *_i32(a,uint32(aQ))=aR
b4= *_i32(a,uint32(e))
aS=Fn13251(m,b4+48,8761172,11)
a=m.M
if aS!=0{goto aa
}
D=aN
ab:aT=c-44
*_i32(a,uint32(aT))=D
b6= *_i32(a,uint32(D)+12)
if b6!=l1{goto ac
}
aU=0
ad: *_i32(a,uint32(aT))=aU
b7= *_i32(a,uint32(e))
aV=Fn13251(m,b7+48,8491760,11)
a=m.M
if aV!=0{goto ae
}
E=0
af:aW=c-40
*_i32(a,uint32(aW))=E
b9= *_i32(a,uint32(E)+12)
if b9!=l1{goto ag
}
aX=0
ah: *_i32(a,uint32(aW))=aX
aY= *_i32(a,uint32(b)+124)
ca= *_i32(a,uint32(aY))
O= *_i32(a,uint32(ca)+16)
cb= *_i32(a,uint32(O)+296)
cc=m.T0[cb].(func(*base.Module,int32,int32,int32)int32)(m,O,aY,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
P= *_i32(a,uint32(d))
*_i32(a,uint32(P))=cc
ce= *_i32(a,uint32(b)+124)
cf= *_i32(a,uint32(ce))
*_i32(a,uint32(P)+16)=776
*_i32(a,uint32(P)+8)=cf
F= *_i32(a,uint32(d))
*_i32(a,uint32(F)+24)=O
aZ=0
*_i32(a,uint32(F)+36)=aZ
*_i64(a,uint32(F)+28)=4
cg= *(*int32)(unsafe.Add(a,_consts[41]))
if cg==aZ{goto b
}
a0= *_i32(a,uint32(k))
if 0<=a0{goto ai
}
a4=F
aj:Fn11415(m,a4)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(d))=0
goto b
k:an= *_i32(a,uint32(t)+312)
if an==0{goto ak
}
bA= *_i32(a,uint32(t)+328)
L=bA
N=an-1
al:ao= *_i32(a,uint32(L))
ap=base.B2i32(ao==h)
if ao==h{v=ap
goto c
}
if N!=0{L=L+4
N=N-1
goto al
}
v=ap
goto c
ak:as=0
goto m
n:Fn13803(m,at)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto o
E:w=c-84
av= *_i32(a,uint32(w))
if 0<=av{goto am
}
az=au
an:Fn11415(m,az)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(d))=0
goto F
am:aw=av
ao:bF= *_i32(a,uint32(d))
bG= *_i32(a,uint32(bF+aw*40))
Fn13460(m,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(d))
bJ= *_i32(a,uint32(w))
Fn13803(m,bI+bJ*40+8)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ax= *_i32(a,uint32(w))
ay=ax-1
*_i32(a,uint32(w))=ay
if 0<ax{aw=ay
goto ao
}
bL= *_i32(a,uint32(d))
az=bL
goto an
G:bQ= *_i32(a,uint32(aB))
y=bQ
goto H
I:aD=y
goto J
K:bT= *_i32(a,uint32(aE))
z=bT
goto L
M:aH=z
goto N
O:bW= *_i32(a,uint32(aI))
A=bW
goto P
Q:aK=A
goto R
S:bZ= *_i32(a,uint32(aL))
B=bZ
goto T
U:aO=B
goto V
W:b2= *_i32(a,uint32(aP))
C=b2
goto X
Y:aR=C
goto Z
aa:b5= *_i32(a,uint32(aS))
D=b5
goto ab
ac:aU=D
goto ad
ae:b8= *_i32(a,uint32(aV))
E=b8
goto af
ag:aX=E
goto ah
ai:a1=a0
ap:ch= *_i32(a,uint32(d))
ci= *_i32(a,uint32(ch+a1*40))
Fn13460(m,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(d))
cl= *_i32(a,uint32(k))
Fn13803(m,ck+cl*40+8)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
a2= *_i32(a,uint32(k))
a3=a2-1
*_i32(a,uint32(k))=a3
if 0<a2{a1=a3
goto ap
}
cn= *_i32(a,uint32(d))
a4=cn
goto aj
}
func Fn9643(m*base.Module,l0 int32,l1 int32){a:=m.M
var at,P,au,B,av,G,aw,ax,Q,ay,az,H,C,e,aA,I int32
var D,aB,R,aC,J,K,S,T,U,E,V,F,W,aD,aE,L int32
var aF,aG,aH,N,c,d,aI,X,aJ,f,aK,aL,aM,aN,n,o int32
var aO,Y,aP,Z,aQ,aR,aS,aT,aa,aU,ab,g,aV,aW,aX,aY int32
var p,q,aZ,ac,a0,ad,a1,a2,a3,a4,ae,a5,O,h,a6,a7 int32
var a8,a9,ba,bb,bc,r,s,bd,af,be,ag,bf,bg,bh,bi,bj int32
var ah,bk,i,bl,bm,bn,bo,t,u,bp,ai,bq,aj,br,bs,ak int32
var bt,j,al,bu,bv,bw,bx,v,w,by,am,bz,an,bA,bB,bC int32
var k,bD,bE,bF,bG,x,y,bH,ao,bI,ap,bJ,bK,aq,bL,l int32
var bM,bN,bO,bP,z,A,bQ,ar,bR,as,bS,bT,b,bU,bV,bW int32
_,_,_=a6,bh,bV
at= *_i32(a,uint32(l0)+28)
if at!=2{goto f
}
G=l0+48
aw=int32(*_u8(a,uint32(l0)+56))
if aw==6{goto g
}
Q=Fn11520(m,G,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if Q!=0{H=Q
goto e
}
Fn11503(m,9,1,0,4,G)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
return
f:P=2
Fn11502(m,P,P)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
B=0
Fn11503(m,1,B,B,B,B)
a=m.M
av=m.ExcPending
if av==0{return
}
a:return
e:C=l0- -64
e= *(*int32)(unsafe.Add(a,_consts[47]))
aA=int32(*_u8(a,uint32(l0)+72))
if aA==8{goto h
}
L=e
i:if L==0{goto j
}
aG= *_i32(a,uint32(L)+4)
Fn11503(m,3,2,aG+20,0,C)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return
g:ax= *_i32(a,uint32(G))
H=ax
goto e
c:c=H+20
d= *_i32(a,uint32(H)+16)
aI= *_i32(a,uint32(N-8))
switch aI-3{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:goto q
case 7:goto r
default:}
X=0
aJ=m.G0
f=aJ-16
m.G0=f
*_i64(a,uint32(f)+8)=0
aK= *(*int32)(unsafe.Add(a,_consts[48]))
aL=Fn4369(m,c,d,f+8,aK,32,X)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto s
}
Z=X
t:aQ= *(*int32)(unsafe.Add(a,_consts[48]))
Fn3790(m,f+8,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
m.G0=f+16
b=Z
b:if b==0{goto u
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
return
h:I= *_i32(a,uint32(C))
if e==0{N=I
goto c
}
D= *_i32(a,uint32(I)+16)
if D==e{N=I
goto c
}
aB=int32(*_u8(a,uint32(e)+16))
if aB&1!=0{goto v
}
U=D
w:E= *_i32(a,uint32(U)+8)
V=base.B2i32(E==e)
if E==e{F=V
goto d
}
if E!=0{U=E
goto w
}
F=V
d:W=F
x:if W!=0{goto y
}
aE= *(*int32)(unsafe.Add(a,_consts[47]))
L=aE
goto i
v:R= *_i32(a,uint32(D)+312)
if R==0{goto z
}
aC= *_i32(a,uint32(D)+328)
J=aC
K=R-1
A:S= *_i32(a,uint32(J))
T=base.B2i32(S==e)
if S==e{F=T
goto d
}
if K!=0{J=J+4
K=K-1
goto A
}
F=T
goto d
z:W=0
goto x
y:aD= *_i32(a,uint32(C))
N=aD
goto c
j:Fn11503(m,9,2,0,18,C)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return
r:aq=0
bL=m.G0
l=bL-16
m.G0=l
*_i64(a,uint32(l)+8)=0
bM= *(*int32)(unsafe.Add(a,_consts[48]))
bN=Fn4369(m,c,d,l+8,bM,2,aq)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{goto B
}
as=aq
C:bS= *(*int32)(unsafe.Add(a,_consts[48]))
Fn3790(m,l+8,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
m.G0=l+16
b=as
goto b
q:bC=m.G0
k=bC-16
m.G0=k
*_i64(a,uint32(k)+8)=0
bD= *(*int32)(unsafe.Add(a,_consts[48]))
bE=Fn4369(m,c,d,k+8,bD,128,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{goto D
}
ap=0
E:bJ= *(*int32)(unsafe.Add(a,_consts[48]))
Fn3790(m,k+8,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
m.G0=k+16
b=ap
goto b
p:ak=0
bt=m.G0
j=bt-16
m.G0=j
*_i64(a,uint32(j)+8)=0
al=8
bu= *(*int32)(unsafe.Add(a,_consts[48]))
bv=Fn4369(m,c,d,j+al,bu,al,ak)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{goto F
}
an=ak
G:bA= *(*int32)(unsafe.Add(a,_consts[48]))
Fn3790(m,j+8,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
m.G0=j+16
b=an
goto b
o:ah=0
bk=m.G0
i=bk-16
m.G0=i
*_i64(a,uint32(i)+8)=0
bl= *(*int32)(unsafe.Add(a,_consts[48]))
bm=Fn4369(m,c,d,i+8,bl,4,ah)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto H
}
aj=ah
I:br= *(*int32)(unsafe.Add(a,_consts[48]))
Fn3790(m,i+8,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
m.G0=i+16
b=aj
goto b
n:ae=0
a5=m.G0
O=16
h=a5-O
m.G0=h
a6=28081503
a7=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
a8=a7|O
*(*uint8)(unsafe.Add(a,_consts[49]))=uint8(a8)
*_i64(a,uint32(h)+8)=0
a9= *(*int32)(unsafe.Add(a,_consts[48]))
ba=Fn4369(m,c,d,h+8,a9,O,ae)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto J
}
ag=ae
K:bf= *(*int32)(unsafe.Add(a,_consts[48]))
Fn3790(m,h+8,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=28081503
bi=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
bj=bi&239
*(*uint8)(unsafe.Add(a,_consts[49]))=uint8(bj)
m.G0=h+16
b=ag
goto b
m:a3=Fn9702(m,c,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
b=a3
goto b
l:aa=0
aU=m.G0
ab=16
g=aU-ab
m.G0=g
*_i64(a,uint32(g)+8)=0
aV= *(*int32)(unsafe.Add(a,_consts[48]))
aW=Fn4369(m,c,d,g+8,aV,ab,aa)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto L
}
ad=aa
M:a1= *(*int32)(unsafe.Add(a,_consts[48]))
Fn3790(m,g+8,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
m.G0=g+16
b=ad
goto b
k:aS=Fn9702(m,c,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b=aS
goto b
s:aN= *_i32(a,uint32(f)+8)
n= *_i32(a,uint32(f)+12)
o=Fn11462(m,(n+28)&-8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
Y=o+20
if n!=0{goto N
}
O:aP=0
*_u8(a,uint32(n+Y))=uint8(aP)
Z=o
goto t
N:base.MemoryCopy(m,Y,aN,n)
goto O
L:aY= *_i32(a,uint32(g)+8)
p= *_i32(a,uint32(g)+12)
q=Fn11462(m,(p+28)&-8)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(q)+16)=p
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
ac=q+20
if p!=0{goto P
}
Q:a0=0
*_u8(a,uint32(p+ac))=uint8(a0)
ad=q
goto M
P:base.MemoryCopy(m,ac,aY,p)
goto Q
J:bc= *_i32(a,uint32(h)+8)
r= *_i32(a,uint32(h)+12)
s=Fn11462(m,(r+28)&-8)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(s)+16)=r
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
af=s+20
if r!=0{goto R
}
S:be=0
*_u8(a,uint32(r+af))=uint8(be)
ag=s
goto K
R:base.MemoryCopy(m,af,bc,r)
goto S
H:bo= *_i32(a,uint32(i)+8)
t= *_i32(a,uint32(i)+12)
u=Fn11462(m,(t+28)&-8)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
ai=u+20
if t!=0{goto T
}
U:bq=0
*_u8(a,uint32(t+ai))=uint8(bq)
aj=u
goto I
T:base.MemoryCopy(m,ai,bo,t)
goto U
F:bx= *_i32(a,uint32(j)+8)
v= *_i32(a,uint32(j)+12)
w=Fn11462(m,(v+28)&-8)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(w)+16)=v
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
am=w+20
if v!=0{goto V
}
W:bz=0
*_u8(a,uint32(v+am))=uint8(bz)
an=w
goto G
V:base.MemoryCopy(m,am,bx,v)
goto W
D:bG= *_i32(a,uint32(k)+8)
x= *_i32(a,uint32(k)+12)
y=Fn11462(m,(x+28)&-8)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(y)+16)=x
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=94489280513
ao=y+20
if x!=0{goto X
}
Y:bI=0
*_u8(a,uint32(x+ao))=uint8(bI)
ap=y
goto E
X:base.MemoryCopy(m,ao,bG,x)
goto Y
B:bP= *_i32(a,uint32(l)+8)
z= *_i32(a,uint32(l)+12)
A=Fn11462(m,(z+28)&-8)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(A)+16)=z
*_i64(a,uint32(A)+8)=0
*_i64(a,uint32(A))=94489280513
ar=A+20
if z!=0{goto Z
}
aa:bR=0
*_u8(a,uint32(z+ar))=uint8(bR)
as=A
goto C
Z:base.MemoryCopy(m,ar,bP,z)
goto aa
u:bU= *(*int32)(unsafe.Add(a,_consts[50]))
bV=Fn11970(m,bU,8452623,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
return
}
func Fn10917(m*base.Module){a:=m.M
var U,V,W,y,X,Y,Z,aa,ab,ac,ad,ae,f,z,A,g int32
var B,C,af,ag,ah,ai,aj,c,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,h,az,i,aA,j,aB,k,aC,l int32
var aD,n,aE,o,aF,p,aG,q,aH,aI,D,E,aJ,F,G,r int32
var aK,s,aL,t,d,e,H,u,aM,v,I,w,x,aN,J,aO int32
var K,b,L,aP,aQ,N,aR,aS,aT,aU,aV,aW,aX,aY,O,P int32
var aZ,Q,a0,a1,a2,a3,a4,a5,a6,a7,a8,R,a9,ba,S,bb int32
var T,bc,bd,be,bf,bg,bh,bi int32
_,_,_,_,_=Y,ab,ak,am,a7
U=1
*(*uint8)(unsafe.Add(a,_consts[51]))=uint8(U)
V=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if V!=0{goto c
}
d:return
c: *(*int32)(unsafe.Add(a,_consts[53]))=9945
*(*int32)(unsafe.Add(a,_consts[54]))=9944
*(*int32)(unsafe.Add(a,_consts[55]))=9946
Fn11078(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[56]))
if y!=0{goto e
}
f:Fn13317(m,28089568)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=28088232
ac= *(*int32)(unsafe.Add(a,_consts[57]))
Fn38023(m,ac)
a=m.M
*(*int32)(unsafe.Add(a,_consts[57]))=0
Fn13317(m,28088176)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn13810(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f=0
g:z=f<<2
A= *_i32(a,uint32(z)+uint32(_consts[58]))
if A!=0{goto h
}
i: *_i32(a,uint32(z)+uint32(_consts[58]))=0
C=f+1
if C!=1024{f=C
goto g
}
*(*int64)(unsafe.Add(a,_consts[59]))=0
af= *(*int32)(unsafe.Add(a,_consts[60]))
Fn38023(m,af)
a=m.M
ag= *(*int32)(unsafe.Add(a,_consts[12]))
Fn13313(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[61]))
Fn13317(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=0
*(*int32)(unsafe.Add(a,_consts[62]))=c
*(*int32)(unsafe.Add(a,_consts[63]))=c
ak=28093200
al= *(*int32)(unsafe.Add(a,_consts[64]))
Fn38023(m,al)
a=m.M
am=28093196
an= *(*int32)(unsafe.Add(a,_consts[65]))
Fn38023(m,an)
a=m.M
*(*int32)(unsafe.Add(a,_consts[65]))=c
*(*int32)(unsafe.Add(a,_consts[64]))=c
ao= *(*int32)(unsafe.Add(a,_consts[66]))
Fn13313(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[66]))
Fn38023(m,aq)
a=m.M
Fn13521(m,28093036,9793)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn13518(m,28093036)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[67]))
Fn38023(m,at)
a=m.M
au= *(*int32)(unsafe.Add(a,_consts[12]))
Fn38023(m,au)
a=m.M
av= *(*int32)(unsafe.Add(a,_consts[61]))
Fn38023(m,av)
a=m.M
aw= *(*int32)(unsafe.Add(a,_consts[68]))
Fn13313(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[68]))
Fn38023(m,ay)
a=m.M
j:h= *(*int32)(unsafe.Add(a,_consts[69]))
if h!=0{goto k
}
*(*int32)(unsafe.Add(a,_consts[69]))=0
l:i= *(*int32)(unsafe.Add(a,_consts[70]))
if i!=0{goto m
}
*(*int32)(unsafe.Add(a,_consts[70]))=0
n:j= *(*int32)(unsafe.Add(a,_consts[71]))
if j!=0{goto o
}
*(*int32)(unsafe.Add(a,_consts[71]))=0
p:k= *(*int32)(unsafe.Add(a,_consts[72]))
if k!=0{goto q
}
*(*int32)(unsafe.Add(a,_consts[72]))=0
r:l= *(*int32)(unsafe.Add(a,_consts[73]))
if l!=0{goto s
}
*(*int32)(unsafe.Add(a,_consts[73]))=0
t:n= *(*int32)(unsafe.Add(a,_consts[74]))
if n!=0{goto u
}
*(*int32)(unsafe.Add(a,_consts[74]))=0
v:o= *(*int32)(unsafe.Add(a,_consts[75]))
if o!=0{goto w
}
*(*int32)(unsafe.Add(a,_consts[75]))=0
x:p= *(*int32)(unsafe.Add(a,_consts[76]))
if p!=0{goto y
}
*(*int32)(unsafe.Add(a,_consts[76]))=0
z:q= *(*int32)(unsafe.Add(a,_consts[77]))
if q!=0{goto A
}
*(*int32)(unsafe.Add(a,_consts[77]))=0
Fn13313(m,28088272)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[78]))
if D!=0{goto B
}
C:F= *(*int32)(unsafe.Add(a,_consts[79]))
if F!=0{goto D
}
E:G= *(*int32)(unsafe.Add(a,_consts[80]))
if G!=0{goto F
}
G:r=0
*(*int32)(unsafe.Add(a,_consts[81]))=r
*(*int32)(unsafe.Add(a,_consts[82]))=r
*(*int32)(unsafe.Add(a,_consts[83]))=r
Fn13313(m,28094152)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[84]))
aL= *_i32(a,uint32(s))
if aL!=0{goto H
}
N=s
I:Fn38023(m,N)
a=m.M
*(*int32)(unsafe.Add(a,_consts[84]))=0
aR= *(*int32)(unsafe.Add(a,_consts[85]))
if aR!= -1{goto J
}
K:aT=0
*(*uint8)(unsafe.Add(a,_consts[86]))=uint8(aT)
Fn13313(m,28087856)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn13313(m,28087776)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn13313(m,28087912)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn13408(m,0,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn13313(m,28086840)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[87]))
if O!=0{goto L
}
M:P= *(*int32)(unsafe.Add(a,_consts[88]))
if P!=0{goto N
}
O:Fn10907(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[89]))
Fn13313(m,Q)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn38023(m,Q)
a=m.M
a1=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
Fn11484(m,a1,1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[91]))=8494
Fn13313(m,28086656)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn13313(m,28086712)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn13313(m,28086768)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn13313(m,28094528)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=28094520
a8= *(*int32)(unsafe.Add(a,_consts[92]))
Fn38023(m,a8)
a=m.M
*(*int32)(unsafe.Add(a,_consts[92]))=0
R= *(*int32)(unsafe.Add(a,_consts[93]))
if R!=0{goto P
}
Q:ba=0
*(*uint8)(unsafe.Add(a,_consts[52]))=uint8(ba)
S= *(*int32)(unsafe.Add(a,_consts[94]))
if S!=0{goto R
}
S:Fn13518(m,28086332)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[95]))
if T!=0{goto T
}
U:Fn13518(m,28094308)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn13518(m,28094336)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn13518(m,28094364)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn13518(m,28094392)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn13518(m,28094420)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn13518(m,28094448)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn13518(m,28094476)
a=m.M
bi=m.ExcPending
if bi==0{goto d
}
a:return
e:Fn13313(m,y)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=28091984
Z= *(*int32)(unsafe.Add(a,_consts[56]))
Fn38023(m,Z)
a=m.M
*(*int32)(unsafe.Add(a,_consts[56]))=0
goto f
h:g=A
V:B= *_i32(a,uint32(g)+16)
Fn38023(m,g)
a=m.M
if B!=0{g=B
goto V
}
goto i
k:az= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[69]))=az
Fn38023(m,h)
a=m.M
goto j
m:aA= *_i32(a,uint32(i))
*(*int32)(unsafe.Add(a,_consts[70]))=aA
Fn38023(m,i)
a=m.M
goto l
o:aB= *_i32(a,uint32(j))
*(*int32)(unsafe.Add(a,_consts[71]))=aB
Fn38023(m,j)
a=m.M
goto n
q:aC= *_i32(a,uint32(k))
*(*int32)(unsafe.Add(a,_consts[72]))=aC
Fn38023(m,k)
a=m.M
goto p
s:aD= *_i32(a,uint32(l))
*(*int32)(unsafe.Add(a,_consts[73]))=aD
Fn38023(m,l)
a=m.M
goto r
u:aE= *_i32(a,uint32(n))
*(*int32)(unsafe.Add(a,_consts[74]))=aE
Fn38023(m,n)
a=m.M
goto t
w:aF= *_i32(a,uint32(o))
*(*int32)(unsafe.Add(a,_consts[75]))=aF
Fn38023(m,o)
a=m.M
goto v
y:aG= *_i32(a,uint32(p))
*(*int32)(unsafe.Add(a,_consts[76]))=aG
Fn38023(m,p)
a=m.M
goto x
A:aH= *_i32(a,uint32(q))
*(*int32)(unsafe.Add(a,_consts[77]))=aH
Fn38023(m,q)
a=m.M
goto z
B:Fn38023(m,D)
a=m.M
E=0
*(*int32)(unsafe.Add(a,_consts[78]))=E
*(*int32)(unsafe.Add(a,_consts[96]))=E
aJ= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[97]))=aJ<<2-1
goto C
D:Fn38023(m,F)
a=m.M
*(*int64)(unsafe.Add(a,_consts[79]))=0
goto E
F:Fn38023(m,G)
a=m.M
*(*int32)(unsafe.Add(a,_consts[80]))=0
goto G
H:t=s+4
W:d=9220443
e=0
Fn37763(m)
a=m.M
H=Fn37989(m,d,61)
a=m.M
if d==H{goto X
}
u=H-d
aM=int32(*_u8(a,uint32(u)+uint32(_consts[98])))
if aM!=0{b=e
goto b
}
v= *(*int32)(unsafe.Add(a,_consts[99]))
if v==0{b=e
goto b
}
I= *_i32(a,uint32(v))
if I==0{b=e
goto b
}
w=I
x=v+4
Y:aN=Fn38000(m,d,w,u)
a=m.M
if aN==0{goto Z
}
aa:K= *_i32(a,uint32(x))
if K!=0{w=K
x=x+4
goto Y
}
b=e
b:L=b
ab:if L!=0{}
aP= *_i32(a,uint32(t))
if aP!=0{t=t+4
goto W
}
aQ= *(*int32)(unsafe.Add(a,_consts[84]))
N=aQ
goto I
X:L=0
goto ab
ac:b=J+1
goto b
Z:J=w+u
aO=int32(*_u8(a,uint32(J)))
if aO==61{goto ac
}
goto aa
J:Fn13313(m,28087976)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[85]))= -1
goto K
L:Fn38023(m,O)
a=m.M
*(*int32)(unsafe.Add(a,_consts[87]))=0
goto M
N:Fn38023(m,P)
a=m.M
*(*int32)(unsafe.Add(a,_consts[88]))=0
goto O
P: *(*int32)(unsafe.Add(a,_consts[93]))=0
m.T0[R].(func(*base.Module))(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto Q
R:Fn38023(m,S)
a=m.M
goto S
T:Fn38023(m,T)
a=m.M
*(*int32)(unsafe.Add(a,_consts[95]))=0
goto U
}
func Fn11691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var af,bm,bn,bo,b,ag,ah,bp,e,ai,q,aj,r,bq,s,br int32
var bs,ak,bt,al,am,an,bu,t,ao,u,bv,v,bw,bx,ap,by int32
var aq,ar,as,at,bz,bA,bB,w,au,x,bC,y,bD,bE,av,bF int32
var aw,ax,ay,bG,az,bH,z,bI,A,bJ,bK,aA,B,bL,C,f int32
var D,aB,E,bM,F,bN,bO,aC,bP,aD,aE,aF,bQ,bR,bS,G int32
var bT,H,bU,I,bV,bW,bX,J,aG,bY,aH,K,aI,aJ,bZ,L int32
var d,aK,aL,g,b0,b1,h,aM,aN,b2,N,aO,O,b3,P,b4 int32
var b5,aP,b6,aQ,aR,aS,b7,b8,b9,Q,ca,R,cb,cc,aT,S int32
var cd,T,i,U,aU,V,ce,W,cf,cg,aV,ch,aW,aX,aY,aZ int32
var ci,a0,X,a1,Y,cj,Z,ck,cl,a2,cm,a3,a4,a5,cn,a6 int32
var co,a7,a8,a9,aa,cp,ab,cq,j,ac,ba,cr,cs,ct,bb,ad int32
var bc,bd,cu,cv,cw,cx,cy,cz,c int32
var ae,k,be,bf,l,bg,bh,cA,n,o,bi,bj,p,bk,bl int64
var cB float64
_,_,_,_,_,_,_,_,_=br,bw,bD,bN,bV,b4,cf,ck,cr
af=0
bm=m.G0
bn=m.G4
if bm-bn<65536{goto e
}
bo=m.G0
b=bo-32
m.G0=b
ag=int32(*_u8(a,uint32(l1)+8))
if ag==10{goto f
}
e=l1
ai=ag
g:switch ai&255-2{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6,7,8:goto n
case 9:goto o
default:}
q= *_i32(a,uint32(l0))
if q==0{goto p
}
aj= *_i32(a,uint32(q)+16)
r=aj+4
bq= *_i32(a,uint32(l0)+4)
if uint32(r)<uint32(bq){al=q
am=aj
an=r
goto q
}
s=r
r:br=Fn13743(m,l0,s,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ak= *_i32(a,uint32(l0))
bt= *_i32(a,uint32(ak)+16)
al=ak
am=bt
an=s
q: *_i32(a,uint32(al+am)+20)=1819047278
bu= *_i32(a,uint32(l0))
*_i32(a,uint32(bu)+16)=an
c=b
b:m.G0=c+32
return
e:base.Wasm_trap_unreachable()
for{}
o:cy= *_i32(a,uint32(e))
Fn11674(m,l0,cy+8,l2,l3)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
c=b
goto b
n:base.Wasm_trap_unreachable()
for{}
k:cB= *_f64(a,uint32(e))
cw= *(*int32)(unsafe.Add(a,_consts[100]))
Fn13746(m,l0,cB,cw,1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
c=b
goto b
m:G= *_i32(a,uint32(l0))
if G==0{goto s
}
bT= *_i32(a,uint32(G)+16)
H=bT+1
bU= *_i32(a,uint32(l0)+4)
if uint32(H)<uint32(bU){J=H
aG=G
goto t
}
I=H
u:bV=Fn13743(m,l0,I,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(l0))
J=I
aG=bX
t:bY=91
*_u8(a,uint32(J+aG+19))=uint8(bY)
aH= *_i32(a,uint32(l0))
*_i32(a,uint32(aH)+16)=J
K= *_i32(a,uint32(e))
aI= *_i32(a,uint32(K)+20)
if aI==0{aa=aH
goto c
}
aJ=b+31
bZ= *_i32(a,uint32(K)+16)
L=1
d=bZ
aK=aI
aL=af
g=af
v:b0=int32(*_u8(a,uint32(K)+8))
if b0&4!=0{goto w
}
b1= *_i32(a,uint32(d)+24)
cA= *_i64(a,uint32(d)+16)
n=cA
h=b1
aM=g
aN=d+32
x:b2=int32(*_u8(a,uint32(d)+8))
if b2!=0{goto y
}
a7=L
z:a8=aK-1
if a8!=0{L=a7
d=aN
aK=a8
aL=h
g=aM
goto v
}
a9= *_i32(a,uint32(l0))
if a9!=0{aa=a9
goto c
}
j=l0
ac=1
ba=b
A:cr=Fn13743(m,j,ac,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(j))
bb=j
ad=ac
bc=ct
bd=ba
B:cu=93
*_u8(a,uint32(ad+bc+19))=uint8(cu)
cv= *_i32(a,uint32(bb))
*_i32(a,uint32(cv)+16)=ad
c=bd
goto b
l:bR= *_i32(a,uint32(e))
Fn11694(m,l0,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
c=b
goto b
j:az=b+31
ae= *_i64(a,uint32(e))
if ae<0{goto C
}
bK=0
*_u8(a,uint32(b)+31)=uint8(bK)
aA=az
l=ae
D:B=aA-1
bg=10
bh=base.I64_div_u_s(l,bg)
bL=base.I32_wrap_i64(l-bh*bg)|48
*_u8(a,uint32(B))=uint8(bL)
if 9<uint64(l){aA=B
l=bh
goto D
}
C=B
E:f=az-C
D= *_i32(a,uint32(l0))
if D!=0{goto F
}
F=f
G:bN=Fn13743(m,l0,F,0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aC= *_i32(a,uint32(l0))
bP= *_i32(a,uint32(aC)+16)
aD=F
aE=aC
aF=bP
H:if f!=0{goto I
}
J:bQ= *_i32(a,uint32(l0))
*_i32(a,uint32(bQ)+16)=aD
c=b
goto b
i:w= *_i32(a,uint32(l0))
if w==0{goto K
}
au= *_i32(a,uint32(w)+16)
x=au+4
bC= *_i32(a,uint32(l0)+4)
if uint32(x)<uint32(bC){aw=w
ax=au
ay=x
goto L
}
y=x
M:bD=Fn13743(m,l0,y,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
av= *_i32(a,uint32(l0))
bF= *_i32(a,uint32(av)+16)
aw=av
ax=bF
ay=y
L: *_i32(a,uint32(aw+ax)+20)=1702195828
bG= *_i32(a,uint32(l0))
*_i32(a,uint32(bG)+16)=ay
c=b
goto b
h:t= *_i32(a,uint32(l0))
if t==0{goto N
}
ao= *_i32(a,uint32(t)+16)
u=ao+5
bv= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(bv){aq=t
ar=ao
as=u
goto O
}
v=u
P:bw=Fn13743(m,l0,v,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
ap= *_i32(a,uint32(l0))
by= *_i32(a,uint32(ap)+16)
aq=ap
ar=by
as=v
O:at=aq+ar
bz=int32(*(*uint8)(unsafe.Add(a,_consts[101])))
*_u8(a,uint32(at)+24)=uint8(bz)
bA= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(at)+20)=bA
bB= *_i32(a,uint32(l0))
*_i32(a,uint32(bB)+16)=as
c=b
goto b
f:ah= *_i32(a,uint32(l1))
bp=int32(*_u8(a,uint32(ah)+16))
e=ah+8
ai=bp
goto g
p:s=4
goto r
a:return
N:v=5
goto P
K:y=4
goto M
C:bH=0
*_u8(a,uint32(b)+31)=uint8(bH)
z=b+30
k=0-ae
Q:be=10
bf=base.I64_div_u_s(k,be)
bI=base.I32_wrap_i64(k-bf*be)|48
*_u8(a,uint32(z))=uint8(bI)
A=z-1
if 9<uint64(k){z=A
k=bf
goto Q
}
bJ=45
*_u8(a,uint32(A))=uint8(bJ)
C=A
goto E
F:aB= *_i32(a,uint32(D)+16)
E=aB+f
bM= *_i32(a,uint32(l0)+4)
if uint32(E)<uint32(bM){aD=E
aE=D
aF=aB
goto H
}
F=E
goto G
I:base.MemoryCopy(m,aE+aF+20,C,f)
goto J
s:I=1
goto u
c:cp= *_i32(a,uint32(aa)+16)
ab=cp+1
cq= *_i32(a,uint32(l0)+4)
if uint32(ab)<uint32(cq){bb=l0
ad=ab
bc=aa
bd=b
goto B
}
j=l0
ac=ab
ba=b
goto A
w:n=base.I64_extend_i32_u(g)
h=aL
aM=g+1
aN=d+16
goto x
y:if L&1==0{goto R
}
S:if h==0{goto T
}
Fn11694(m,l0,h)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
a0= *_i32(a,uint32(l0))
if a0!=0{X=a0
goto d
}
Z=4
U:ck=Fn13743(m,l0,Z,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
a2= *_i32(a,uint32(l0))
cm= *_i32(a,uint32(a2)+16)
a3=a2
a4=Z
a5=cm
V: *_i32(a,uint32(a3+a5)+20)=540949792
cn= *_i32(a,uint32(l0))
*_i32(a,uint32(cn)+16)=a4
a6=0
Fn11691(m,l0,d,a6,l3)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
a7=a6
goto z
R:N= *_i32(a,uint32(l0))
if N==0{goto W
}
aO= *_i32(a,uint32(N)+16)
O=aO+2
b3= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(b3){aQ=N
aR=O
aS=aO
goto X
}
P=O
Y:b4=Fn13743(m,l0,P,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aP= *_i32(a,uint32(l0))
b6= *_i32(a,uint32(aP)+16)
aQ=aP
aR=P
aS=b6
X:b7=8236
*_u16(a,uint32(aQ+aS)+20)=uint16(b7)
b8= *_i32(a,uint32(l0))
*_i32(a,uint32(b8)+16)=aR
goto S
W:P=2
goto Y
d:a1= *_i32(a,uint32(X)+16)
Y=a1+4
cj= *_i32(a,uint32(l0)+4)
if uint32(Y)<uint32(cj){a3=X
a4=Y
a5=a1
goto V
}
Z=Y
goto U
T:if n<0{goto Z
}
cc=0
*_u8(a,uint32(b)+31)=uint8(cc)
aT=aJ
p=n
aa:S=aT-1
bk=10
bl=base.I64_div_u_s(p,bk)
cd=base.I32_wrap_i64(p-bl*bk)|48
*_u8(a,uint32(S))=uint8(cd)
if 9<uint64(p){aT=S
p=bl
goto aa
}
T=S
ab:i=aJ-T
U= *_i32(a,uint32(l0))
if U!=0{goto ac
}
W=i
ad:cf=Fn13743(m,l0,W,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aV= *_i32(a,uint32(l0))
ch= *_i32(a,uint32(aV)+16)
aW=W
aX=aV
aY=ch
ae:if i!=0{goto af
}
ag:aZ= *_i32(a,uint32(l0))
*_i32(a,uint32(aZ)+16)=aW
X=aZ
goto d
Z:b9=0
*_u8(a,uint32(b)+31)=uint8(b9)
Q=b+30
o=0-n
ah:bi=10
bj=base.I64_div_u_s(o,bi)
ca=base.I32_wrap_i64(o-bj*bi)|48
*_u8(a,uint32(Q))=uint8(ca)
R=Q-1
if 9<uint64(o){Q=R
o=bj
goto ah
}
cb=45
*_u8(a,uint32(R))=uint8(cb)
T=R
goto ab
ac:aU= *_i32(a,uint32(U)+16)
V=aU+i
ce= *_i32(a,uint32(l0)+4)
if uint32(V)<uint32(ce){aW=V
aX=U
aY=aU
goto ae
}
W=V
goto ad
af:base.MemoryCopy(m,aX+aY+20,T,i)
goto ag
}
func Fn11874(m*base.Module,l0 int32){a:=m.M
var b0,c,k,g,aK,aL,b1,aM,aN,b2,aO,aP,b3,G,H,b4 int32
var b5,s,b6,aQ,b7,I,aR,b8,d,aS,l,b9,ca,J,K,L int32
var t,cb,aT,u,aU,n,o,cc,aV,cd,ce,cf,cg,b,ch,ci int32
var aW,cj,v,w,N,x,ck,aX,p,aY,O,h,y,P,cl,Q int32
var R,aZ,cm,a0,cn,a1,S,a2,T,a3,e,U,q,co,a4,V int32
var W,X,a5,a6,a7,Y,a8,Z,a9,ba,aa,ab,bb,cp,bc,cq int32
var bd,ac,be,ad,cr,bf,bg,bh,ae,af,bi,cs,bj,ct,bk,ag int32
var bl,ah,ai,bm,aj,cu,bn,ak,al,am,bo,bp,bq,an,br,ao int32
var z,cv,cw,cx,bs,f,cy,r,ap,aq,ar,cz,cA,bt,bu,cB int32
var cC,bv,cD,cE,bw,as,cF,bx,at,by,A,B,bz,cG,cH,bA int32
var au,bB,av,C,i,cI,bC,aw,ax,bD,cJ,bE,cK,bF,ay,bG int32
var az,cL,aA,cM,bH,aB,bI,D,E,bJ,cN,cO,bK,aC,bL,aD int32
var F,j,cP,bM,bN,bO,aE,aF,bP,cQ,bQ,cR,bR,aG,bS,aH int32
var cS,cT,cU,bT,cV,cW,cX,cY,cZ,bU,c0,c1,c2,bV,c3,bW int32
var c4,c5,c6,c7,c8,c9,da,db int32
var bX,bY,dc,dd,aI,de,df,bZ,dg,dh,aJ,di,dj int64
_,_,_=b7,dc,dg
b0=m.G0
c=b0-112
m.G0=c
k= *(*int32)(unsafe.Add(a,_consts[103]))
g=int32(*_u16(a,uint32(l0)+2))
switch g-2{case 0:goto H
case 1:goto k
case 2:goto I
default:}
aK= *(*int32)(unsafe.Add(a,_consts[104]))
if aK!=0{s=aK
goto e
}
aL=Fn11440(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[104]))=aL
G=aL
H=28088744
l:Fn13253(m,G,8,8758,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(H))
s=b5
e:b6= *_i32(a,uint32(l0)+8)
if b6!=0{goto J
}
K:m.G0=c+112
return
k:base.Wasm_trap_unreachable()
for{}
I:aO= *(*int32)(unsafe.Add(a,_consts[105]))
if aO!=0{s=aO
goto e
}
aP=Fn11440(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[105]))=aP
G=aP
H=28088752
goto l
H:aM= *(*int32)(unsafe.Add(a,_consts[106]))
if aM!=0{s=aM
goto e
}
aN=Fn11440(m)
a=m.M
b2=m.ExcPending
if b2==0{*(*int32)(unsafe.Add(a,_consts[106]))=aN
G=aN
H=28088748
goto l
}
a:return
L: *_i32(a,uint32(c)+8)=b
*_i32(a,uint32(c)+4)=bT
da= *_i32(a,uint32((g-1)&65535<<2)+uint32(_consts[107]))
*_i32(a,uint32(c))=da
Fn13872(m,64,8901618,c)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(c)+24)=b
*_i32(a,uint32(c)+20)=d
c8= *_i32(a,uint32((g-1)&65535<<2)+uint32(_consts[107]))
*_i32(a,uint32(c)+16)=c8
Fn13872(m,64,8901618,c+16)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(c)+40)=b
*_i32(a,uint32(c)+36)=d
c6= *_i32(a,uint32((g-1)&65535<<2)+uint32(_consts[107]))
*_i32(a,uint32(c)+32)=c6
Fn13872(m,64,8901618,c+32)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
M: *_i32(a,uint32(c)+72)=b
*_i32(a,uint32(c)+68)=b
*_i32(a,uint32(c)+64)=d
Fn13872(m,64,8937418,c- -64)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:bX=base.I64_extend_i32_u(g)
aQ=k+20
b7=28088760
I=0
N:aR= *_i32(a,uint32(l0+12+I<<2))
b8= *_i32(a,uint32(aR)+8)
d= *_i32(a,uint32(b8)+8)
aS= *_i32(a,uint32(aR)+12)
if aS!=0{goto O
}
J=d+20
K= *_i32(a,uint32(d)+16)
L=0
if K==L{u=L
goto o
}
t=K
P:cb=int32(*_u8(a,uint32(t+(J-1))))
if 92!=cb{goto Q
}
u=J+t-1
o:if u!=0{goto R
}
ce=int32(*_u8(a,uint32(d)+4))
if ce&64==0{goto S
}
T:if k!=0{b=d
goto b
}
*_i32(a,uint32(c)+80)=d
Fn13870(m,2,8523288,c+80)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
b=d
b:if base.B2i32(g!=4)==0{goto U
}
aW=Fn13712(m,b,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if g!=1{e=aW
goto f
}
v=b+20
w= *_i32(a,uint32(b)+16)
N=0
if w==N{p=N
goto p
}
x=w
V:ck=int32(*_u8(a,uint32(x+(v-1))))
if 92!=ck{goto W
}
p=v+x-1
p:aY=p+1
if p!=0{goto X
}
O=v
Y:if p!=0{goto Z
}
h=w
aa:y=23688488
P=8787396
ab:cl= *_i32(a,uint32(y-4))
if cl==h{goto ac
}
ad:a3= *_i32(a,uint32(y))
if a3!=0{y=y+8
P=a3
goto ab
}
e=aW
f:U= *(*int32)(unsafe.Add(a,_consts[108]))
if b==U{goto g
}
q= *_i32(a,uint32(b)+16)
co= *_i32(a,uint32(U)+16)
if q==co{goto ae
}
af:if q==3{goto ag
}
bf=q
ah:if bf!=2{goto c
}
bg=b+20
bh=8574602
if bg==bh{goto ai
}
ae=bg
af=bh
bi=2
aj:cs=int32(*_u8(a,uint32(ae)))
bj=int32(*_u8(a,uint32(cs)+uint32(_consts[109])))
ct=int32(*_u8(a,uint32(af)))
bk=int32(*_u8(a,uint32(ct)+uint32(_consts[109])))
if bj==bk{goto ak
}
ah=bj-bk
q:if ah!=0{goto c
}
g:if g!=2{goto al
}
ai= *(*int32)(unsafe.Add(a,_consts[108]))
if b==ai{goto c
}
bm=9383686
aj= *_i32(a,uint32(b)+16)
cu= *_i32(a,uint32(ai)+16)
if aj!=cu{z=bm
goto d
}
bn=20
ak=0
if aj==ak{ao=ak
goto r
}
al=b+bn
am=ai+bn
bo=aj
am:bp=int32(*_u8(a,uint32(al)))
bq=int32(*_u8(a,uint32(am)))
if bp==bq{goto an
}
ao=bp-bq
r:if ao!=0{z=bm
goto d
}
c:if k!=0{goto ao
}
bZ= *_i64(a,uint32(e)+8)
if bZ==0{goto ap
}
aJ=bZ
aq:aA= *(*int32)(unsafe.Add(a,_consts[110]))
cM= *(*int32)(unsafe.Add(a,_consts[111]))
bH= *_i32(a,uint32(aA+(cM|base.I32_wrap_i64(aJ))<<2))
if bH== -1{goto ar
}
aB=bH+aA
bI= *_i32(a,uint32(aB)+24)
if bI==e{aD=aB
goto s
}
D=aB
E=bI
as:di= *_i64(a,uint32(D)+16)
if di!=aJ{goto h
}
if E==0{goto h
}
bJ= *_i32(a,uint32(E)+16)
cN= *_i32(a,uint32(e)+16)
if bJ!=cN{goto h
}
cO=Fn37983(m,E+20,e+20,bJ)
a=m.M
if cO==0{aD=D
goto s
}
h:bK= *_i32(a,uint32(D)+12)
if bK== -1{goto at
}
aC=bK+aA
bL= *_i32(a,uint32(aC)+24)
if bL!=e{D=aC
E=bL
goto as
}
aD=aC
s:F=aD
t:if F==0{goto i
}
dj= *_i64(a,uint32(F))
if dj&bX==0{goto i
}
j= *_i32(a,uint32(e)+16)
cP= *_i32(a,uint32(d)+16)
if j!=cP{goto m
}
bM=20
bN=d+bM
bO=e+bM
if bN==bO{goto au
}
if j==0{goto u
}
aE=bN
aF=bO
bP=j
av:cQ=int32(*_u8(a,uint32(aE)))
bQ=int32(*_u8(a,uint32(cQ)+uint32(_consts[109])))
cR=int32(*_u8(a,uint32(aF)))
bR=int32(*_u8(a,uint32(cR)+uint32(_consts[109])))
if bQ==bR{goto aw
}
aH=bQ-bR
v:if aH!=0{goto m
}
i:cS=int32(*_u8(a,uint32(d)+4))
if cS&64==0{goto ax
}
ay:cU= *(*int32)(unsafe.Add(a,_consts[53]))
bT=m.T0[cU].(func(*base.Module,int32)int32)(m,d)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(c)+104)=13
*_i32(a,uint32(c)+96)=bT
cW=Fn13284(m,s,e,c+96)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW==0{goto L
}
cY=int32(*_u8(a,uint32(e)+4))
if cY&64!=0{goto w
}
cZ= *_i32(a,uint32(e))
bU=cZ-1
*_i32(a,uint32(e))=bU
if bU!=0{goto w
}
Fn11415(m,e)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
w:c1=int32(*_u8(a,uint32(b)+4))
if c1&64!=0{goto x
}
c2= *_i32(a,uint32(b))
bV=c2-1
*_i32(a,uint32(b))=bV
if bV!=0{goto x
}
Fn11415(m,b)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
x:bW=I+1
c4= *_i32(a,uint32(l0)+8)
if uint32(bW)<uint32(c4){I=bW
goto N
}
goto K
O:l= *_i32(a,uint32(aS)+8)
b9=int32(*_u8(a,uint32(l)+4))
if b9&64!=0{b=l
goto b
}
ca= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ca+1
b=l
goto b
Q:aT=t-1
if aT!=0{t=aT
goto P
}
u=L
goto o
R:aU=u+1
n=J+K-aU
o=Fn11462(m,(n+28)&-8)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
aV=o+20
if n!=0{goto az
}
aA:cd=0
*_u8(a,uint32(n+aV))=uint8(cd)
b=o
goto b
az:base.MemoryCopy(m,aV,aU,n)
goto aA
S:cf= *_i32(a,uint32(d))
*_i32(a,uint32(d))=cf+1
goto T
U:ch=int32(*_u8(a,uint32(b)+4))
if ch&64!=0{e=b
goto f
}
ci= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ci+1
e=b
goto f
W:aX=x-1
if aX!=0{x=aX
goto V
}
p=N
goto p
X:O=aY
goto Y
Z:h=v+w-aY
goto aa
ac:if O==P{goto aB
}
if h==0{goto y
}
Q=O
R=P
aZ=h
aC:cm=int32(*_u8(a,uint32(Q)))
a0=int32(*_u8(a,uint32(cm)+uint32(_consts[109])))
cn=int32(*_u8(a,uint32(R)))
a1=int32(*_u8(a,uint32(cn)+uint32(_consts[109])))
if a0==a1{goto aD
}
T=a0-a1
z:if T==0{goto M
}
goto ad
aB:T=0
goto z
y:T=base.B2i32(uint32(h)<uint32(h))-base.B2i32(uint32(h)<uint32(h))
goto z
aD:S=1
a2=aZ-S
if a2!=0{Q=Q+S
R=R+S
aZ=a2
goto aC
}
goto y
ae:a4=20
V=0
if q==V{Z=V
goto A
}
W=b+a4
X=U+a4
a5=q
aE:a6=int32(*_u8(a,uint32(W)))
a7=int32(*_u8(a,uint32(X)))
if a6==a7{goto aF
}
Z=a6-a7
A:if Z==0{goto g
}
goto af
aF:Y=1
a8=a5-Y
if a8!=0{W=W+Y
X=X+Y
a5=a8
goto aE
}
Z=V
goto A
ag:a9=b+20
ba=8511091
if a9==ba{goto aG
}
aa=a9
ab=ba
bb=3
aH:cp=int32(*_u8(a,uint32(aa)))
bc=int32(*_u8(a,uint32(cp)+uint32(_consts[109])))
cq=int32(*_u8(a,uint32(ab)))
bd=int32(*_u8(a,uint32(cq)+uint32(_consts[109])))
if bc==bd{goto aI
}
ad=bc-bd
B:if ad==0{goto g
}
cr= *_i32(a,uint32(b)+16)
bf=cr
goto ah
aG:ad=0
goto B
aJ:ad=0
goto B
aI:ac=1
be=bb-ac
if be!=0{aa=aa+ac
ab=ab+ac
bb=be
goto aH
}
goto aJ
ai:ah=0
goto q
aK:ah=0
goto q
ak:ag=1
bl=bi-ag
if bl!=0{ae=ae+ag
af=af+ag
bi=bl
goto aj
}
goto aK
d: *_i32(a,uint32(c)+48)=b
Fn13870(m,8192,z,c+48)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto c
aL:z=9383631
goto d
al:switch g-1-1{case 0,1:goto k
case 2:goto aL
default:z=9044355
goto d
}
an:an=1
br=bo-an
if br!=0{al=al+an
am=am+an
bo=br
goto am
}
ao=ak
goto r
ao:cw= *_i32(a,uint32(k)+16)
cx= *_i32(a,uint32(b)+16)
bs=cw+cx
f=Fn11462(m,(bs+29)&-8)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(f)+16)=bs+1
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
r=f+20
ap= *_i32(a,uint32(k)+16)
if ap!=0{goto aM
}
aN:cB=0
*_u8(a,uint32(r+ap))=uint8(cB)
cC= *_i32(a,uint32(k)+16)
bv=r+cC
cD=92
*_u8(a,uint32(bv))=uint8(cD)
cE= *_i32(a,uint32(e)+16)
bw=cE+1
if bw!=0{goto aO
}
aP:bY= *_i64(a,uint32(f)+8)
if bY==0{goto aQ
}
aI=bY
aR:as= *(*int32)(unsafe.Add(a,_consts[110]))
cF= *(*int32)(unsafe.Add(a,_consts[111]))
bx= *_i32(a,uint32(as+(cF|base.I32_wrap_i64(aI))<<2))
if bx== -1{goto aS
}
at=bx+as
by= *_i32(a,uint32(at)+24)
if by==f{av=at
goto C
}
A=at
B=by
aT:de= *_i64(a,uint32(A)+16)
if de!=aI{goto j
}
if B==0{goto j
}
bz= *_i32(a,uint32(B)+16)
cG= *_i32(a,uint32(f)+16)
if bz!=cG{goto j
}
cH=Fn37983(m,B+20,f+20,bz)
a=m.M
if cH==0{av=A
goto C
}
j:bA= *_i32(a,uint32(A)+12)
if bA== -1{goto aU
}
au=bA+as
bB= *_i32(a,uint32(au)+24)
if bB!=f{A=au
B=bB
goto aT
}
av=au
C:C=av
D:if C==0{goto E
}
df= *_i64(a,uint32(C))
if df&bX==0{goto E
}
i= *_i32(a,uint32(f)+16)
cI= *_i32(a,uint32(d)+16)
if i!=cI{goto n
}
bC=d+20
if bC==r{goto aV
}
if i==0{goto F
}
aw=bC
ax=r
bD=i
aW:cJ=int32(*_u8(a,uint32(aw)))
bE=int32(*_u8(a,uint32(cJ)+uint32(_consts[109])))
cK=int32(*_u8(a,uint32(ax)))
bF=int32(*_u8(a,uint32(cK)+uint32(_consts[109])))
if bE==bF{goto aX
}
az=bE-bF
G:if az!=0{goto n
}
E:Fn11415(m,f)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto i
aM:aq=aQ
ar=r
aY:cz=int32(*_u8(a,uint32(aq)))
cA=int32(*_u8(a,uint32(cz)+uint32(_consts[109])))
*_u8(a,uint32(ar))=uint8(cA)
bt=1
bu=aq+bt
if uint32(bu)<uint32(aQ+ap){aq=bu
ar=ar+bt
goto aY
}
goto aN
aO:base.MemoryCopy(m,bv+1,e+20,bw)
goto aP
aQ:dc=Fn13772(m,f)
a=m.M
dd= *_i64(a,uint32(f)+8)
aI=dd
goto aR
aS:C=0
goto D
aU:C=0
goto D
aV:az=0
goto G
F:az=base.B2i32(uint32(i)<uint32(i))-base.B2i32(uint32(i)<uint32(i))
goto G
aX:ay=1
bG=bD-ay
if bG!=0{aw=aw+ay
ax=ax+ay
bD=bG
goto aW
}
goto F
ap:dg=Fn13772(m,e)
a=m.M
dh= *_i64(a,uint32(e)+8)
aJ=dh
goto aq
ar:F=0
goto t
at:F=0
goto t
au:aH=0
goto v
u:aH=base.B2i32(uint32(j)<uint32(j))-base.B2i32(uint32(j)<uint32(j))
goto v
aw:aG=1
bS=bP-aG
if bS!=0{aE=aE+aG
aF=aF+aG
bP=bS
goto av
}
goto u
ax:cT= *_i32(a,uint32(d))
*_i32(a,uint32(d))=cT+1
goto ay
}
func Fn12882(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aZ,a0,k,c,v,R,S,a1,a2,s,a3,b,f,T,l,a4 int32
var a5,a6,U,V,a7,w,W,X,a8,a9,o,t,D,Y,ba,Z int32
var bb,p,E,bc,bd,be,aa,ab,F,ac,ad,bf,x,ae,bg,af int32
var bh,ag,ah,i,bi,bj,y,ai,bk,aj,bl,h,bm,ak,bn,bo int32
var bp,bq,br,bs,bt,al,bu,am,bv,bw,an,ao,ap,bx,aq,ar int32
var by,bz,bA,as,d,bB,bC,bD,z,at,au,av,bE,aw,ax,bF int32
var bG,bH,ay,e,bI,g,bJ,bK,bL,G,bM,az,bN,aA,bO,bP int32
var bQ,bR,bS,bT,bU,q,aB,bV,bW,bX,bY,bZ,b0,H,b1,b2 int32
var aC,b3,b4,aD,aE,aF,b5,b6,j,b7,aG,b8,b9,aH,n,I int32
var A,ca,J,K,u,aI,L,aJ,aK,aL,N,cb,aM,aN,aO,cc int32
var r,cd,B,ce,cf,cg,aP,ch,aQ,ci,cj,ck,cl,cm,cn,co int32
var aR,cp,aS,cq,cr,cs,aT,ct,cu,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,O,cF,aU,cG,aV,cH,cI,cJ,aW int32
var cK,aX,P,aY,Q,C int64
_,_,_=bo,bS,ce
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto q
}
k=m.G0
c=k+ -64
m.G0=c
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l1)+4)
R=int32(*_u8(a,uint32(l1)+25))
if R&6!=0{goto r
}
switch R-1{case 0:goto s
default:s=0
case 7:goto t
}
g:a3= *_i32(a,uint32(l1)+12)
b= *_i32(a,uint32(l0+a3))
f=s
u:T=int32(*_u8(a,uint32(f)+8))
if T!=7{goto v
}
l= *_i32(a,uint32(f))
a4=int32(*_u8(a,uint32(l)+8))
if a4&4==0{goto m
}
a5= *_i32(a,uint32(b)+24)
if a5!=0{goto w
}
x:U= *_i32(a,uint32(b)+20)
V= *_i32(a,uint32(l)+24)
if U==0-V{goto d
}
Fn13270(m,b,U+V,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
w= *_i32(a,uint32(b)+20)
W= *_i32(a,uint32(l)+20)
if W!=0{goto y
}
x=w
ae=w
z: *_i32(a,uint32(b)+20)=x
*_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(x)
bg= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bg+(x-ae)
d:cD=int32(*_u8(a,uint32(l1)+25))
if cD&6==0{goto h
}
cE= *_i32(a,uint32(l1)+4)
O=l0+cE
cF=int32(*_u8(a,uint32(O)+9))
if cF==0{goto h
}
aU= *_i32(a,uint32(O))
cG= *_i32(a,uint32(aU))
aV=cG-1
*_i32(a,uint32(aU))=aV
if aV!=0{goto h
}
cH= *_i32(a,uint32(O))
Fn13802(m,cH)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
h:cJ= *_i32(a,uint32(l0))
aW=cJ+28
A:m.G0=c- -64
return aW
q:base.Wasm_trap_unreachable()
for{}
r:s=l0+v
goto g
t:S=l0+v
a1=int32(*_u8(a,uint32(S)+8))
if a1!=0{s=S
goto g
}
Fn12090(m,v,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
s=28089048
goto g
s:s=v
goto g
a:return 0
B:bD= *_i32(a,uint32(f))
z= *_i32(a,uint32(bD)+16)
if z!=0{goto C
}
D:au=int32(*_u8(a,uint32(f)+8))
if au==10{goto E
}
aw=f
ax=au
F:switch ax&255-2{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 7:goto N
case 8,9,13,15:goto O
case 10:goto P
case 11:goto Q
case 12:goto R
case 14:goto S
case 16:goto T
case 17:goto U
default:ay=8793884
}
V:e=ay
b: *_i32(a,uint32(c)+16)=e
Fn13878(m,8757177,k+-48)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto d
W:bC= *_i32(a,uint32(f))
f=bC+8
goto u
X:ao=int32(*_u8(a,uint32(f)+8))
if ao==10{goto Y
}
aq=f
ar=ao
Z:switch ar&255-2{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3:goto ad
case 4:goto ae
case 5:goto af
case 6:goto ag
case 7:goto ah
case 8,9,13,15:goto ai
case 10:goto aj
case 11:goto ak
case 12:goto al
case 14:goto am
case 16:goto an
case 17:goto ao
default:as=8793884
}
ap:d=as
c: *_i32(a,uint32(c))=d
Fn13876(m,0,8757177,c)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto d
v:switch T-8{case 0:goto B
default:goto X
case 2:goto W
}
m:af= *_i32(a,uint32(l)+20)
if af==0{goto d
}
bh= *_i32(a,uint32(l)+16)
ag=0
ah=af
i=bh
aq:bi=int32(*_u8(a,uint32(l)+8))
if bi&4!=0{goto ar
}
bj= *_i32(a,uint32(i)+24)
y=bj
ai=i+32
as:bk=int32(*_u8(a,uint32(i)+8))
switch bk{case 0:goto i
default:h=i
case 10:goto at
}
n:bm=int32(*_u8(a,uint32(h)+9))
if bm!=0{goto au
}
av:if y!=0{goto aw
}
bq=Fn13301(m,b,h)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto i
}
Fn12079(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=int32(*_u8(a,uint32(h)+9))
if bt==0{goto d
}
al= *_i32(a,uint32(h))
bu= *_i32(a,uint32(al))
am=bu-1
*_i32(a,uint32(al))=am
if am!=0{goto d
}
bv= *_i32(a,uint32(h))
Fn13802(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto d
w:a6=int32(*_u8(a,uint32(b)+8))
if a6&4==0{goto m
}
goto x
y:X=4
a8= *_i32(a,uint32(l)+16)
a9= *_i32(a,uint32(b)+16)
o=a8
t=a9+w<<(uint(X)%32)
D=w
Y=W<<(uint(X)%32)
ax:ba=int32(*_u8(a,uint32(o+8)))
switch ba{case 0:ab=t
F=D
goto ay
default:p=o
case 10:goto az
}
o:E= *_i32(a,uint32(p))
bc=int32(*_u8(a,uint32(p)+9))
if bc!=0{goto aA
}
aa=E
aB:cK= *_i64(a,uint32(p)+4)
*_i64(a,uint32(t)+4)=cK
*_i32(a,uint32(t))=aa
ab=t+16
F=D+1
ay:ac=16
ad=Y-ac
if ad!=0{o=o+ac
t=ab
D=F
Y=ad
goto ax
}
bf= *_i32(a,uint32(b)+20)
x=F
ae=bf
goto z
az:Z= *_i32(a,uint32(o))
bb= *_i32(a,uint32(Z))
if bb!=1{p=o
goto o
}
p=Z+8
goto o
aA:bd= *_i32(a,uint32(E))
*_i32(a,uint32(E))=bd+1
be= *_i32(a,uint32(p))
aa=be
goto aB
ar:y=ag
ai=i+16
goto as
i:an=ah-1
if an!=0{ag=y
ah=an
i=ai
goto aq
}
goto d
at:aj= *_i32(a,uint32(i))
bl= *_i32(a,uint32(aj))
if bl!=1{h=i
goto n
}
h=aj+8
goto n
au:ak= *_i32(a,uint32(h))
bn= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=bn+1
goto av
aw:bo=Fn13286(m,b,y,h)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto i
an:as=8787396
goto ap
ab:d=8879606
goto c
aa:d=8905609
goto c
ai:base.Wasm_trap_unreachable()
for{}
ao:d=8524527
goto c
am:d=9023364
goto c
al:d=9017202
goto c
af:d=8423666
goto c
ak:d=8952703
goto c
aj:d=8952984
goto c
ah:d=8987399
goto c
ae:d=8850815
goto c
ad:d=8524692
goto c
ac:d=8482294
goto c
ag:by= *_i32(a,uint32(aq))
bz= *_i32(a,uint32(by)+16)
bA= *_i32(a,uint32(bz)+4)
d=bA+20
goto c
Y:ap= *_i32(a,uint32(f))
bx=int32(*_u8(a,uint32(ap)+16))
aq=ap+8
ar=bx
goto Z
aC:g=m.T0[at].(func(*base.Module,int32,int32,int32)int32)(m,z,f,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if g==0{goto aD
}
q= *_i32(a,uint32(g)+64)
aB= *_i32(a,uint32(q)+20)
if aB!=0{goto aE
}
aF:bW= *_i32(a,uint32(q)+4)
bX=m.T0[bW].(func(*base.Module,int32)int32)(m,g)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto e
}
bZ= *(*int32)(unsafe.Add(a,_consts[41]))
if bZ!=0{goto e
}
aG:b0= *_i32(a,uint32(q)+8)
H=m.T0[b0].(func(*base.Module,int32)int32)(m,g)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *(*int32)(unsafe.Add(a,_consts[41]))
if b2!=0{goto e
}
aC= *_i32(a,uint32(q)+12)
if aC!=0{goto aH
}
aE=0
*_i32(a,uint32(c)+56)=aE
aF=aE
aI:b5=int32(*_u8(a,uint32(H)+8))
if b5==10{goto aJ
}
j=H
aK:b7=int32(*_u8(a,uint32(j)+9))
if b7!=0{goto aL
}
aH=aF
aM:if aH&255!=6{goto p
}
n= *_i32(a,uint32(c)+48)
I=int32(*_i8(a,uint32(n)+20))
if 57<I{B=n
goto j
}
A= *_i32(a,uint32(n)+16)
if I<=47{goto aN
}
aO:J=n+20
K=k+ -24
u=0
aI=int32(*_u8(a,uint32(J)))
L=base.B2i32(aI==45)
aJ=J+L
aX=int64(*_i8(a,uint32(aJ)))
if base.B2i32(1<uint32(A))&base.B2i32(aX==48)!=0{r=u
goto f
}
if 19<A-L{r=u
goto f
}
P=aX-48
*_i64(a,uint32(K))=P
if aI==45{goto aP
}
aK=1
aQ:if A!=aK{goto aR
}
C=P
aS:cc=int32(*_u8(a,uint32(J)))
if cc==45{goto aT
}
if C<0{r=u
goto f
}
aU:r=1
f:if r!=0{goto p
}
cd= *_i32(a,uint32(c)+48)
B=cd
j:ce=Fn13286(m,b,B,j)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=int32(*_u8(a,uint32(c)+57))
if cg==0{goto k
}
aP= *_i32(a,uint32(c)+48)
ch= *_i32(a,uint32(aP))
aQ=ch-1
*_i32(a,uint32(aP))=aQ
if aQ!=0{goto k
}
ci= *_i32(a,uint32(c)+48)
Fn11415(m,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
k:cv= *_i32(a,uint32(q)+16)
m.T0[cv].(func(*base.Module,int32))(m,g)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *(*int32)(unsafe.Add(a,_consts[41]))
if cx!=0{goto e
}
cy= *_i32(a,uint32(q)+4)
cz=m.T0[cy].(func(*base.Module,int32)int32)(m,g)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz!=0{goto e
}
cB= *(*int32)(unsafe.Add(a,_consts[41]))
if cB==0{goto aG
}
e:Fn13460(m,g)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto d
C:at= *_i32(a,uint32(z)+296)
if at!=0{goto aC
}
goto D
T:ay=8787396
goto V
H:e=8879606
goto b
G:e=8905609
goto b
O:base.Wasm_trap_unreachable()
for{}
U:e=8524527
goto b
S:e=9023364
goto b
R:e=9017202
goto b
L:e=8423666
goto b
Q:e=8952703
goto b
P:e=8952984
goto b
N:e=8987399
goto b
K:e=8850815
goto b
J:e=8524692
goto b
I:e=8482294
goto b
M:bF= *_i32(a,uint32(aw))
bG= *_i32(a,uint32(bF)+16)
bH= *_i32(a,uint32(bG)+4)
e=bH+20
goto b
E:av= *_i32(a,uint32(f))
bE=int32(*_u8(a,uint32(av)+16))
aw=av+8
ax=bE
goto F
aD:bK=int32(*_u8(a,uint32(l1)+25))
if bK&6==0{goto l
}
bL= *_i32(a,uint32(l1)+4)
G=l0+bL
bM=int32(*_u8(a,uint32(G)+9))
if bM==0{goto l
}
az= *_i32(a,uint32(G))
bN= *_i32(a,uint32(az))
aA=bN-1
*_i32(a,uint32(az))=aA
if aA!=0{goto l
}
bO= *_i32(a,uint32(G))
Fn13802(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
l:bQ= *(*int32)(unsafe.Add(a,_consts[41]))
if bQ==0{goto aV
}
aW:bU= *_i32(a,uint32(l0))
aW=bU
goto A
aV:bR= *_i32(a,uint32(z)+4)
*_i32(a,uint32(c)+32)=bR
bS=Fn11991(m,0,0,8642025,k+-32)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto aW
aE:m.T0[aB].(func(*base.Module,int32))(m,g)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto aF
aX:aT=0
Fn13876(m,aT,8854711,aT)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn13803(m,k+-16)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto e
aH:m.T0[aC].(func(*base.Module,int32,int32))(m,g,k+-16)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[41]))
if b4!=0{goto e
}
aD=int32(*_u8(a,uint32(c)+56))
switch aD-4{case 0,2:aF=aD
goto aI
default:goto aX
}
aJ:b6= *_i32(a,uint32(H))
j=b6+8
goto aK
p:Fn13803(m,k+-16)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn13301(m,b,j)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl!=0{goto k
}
Fn12079(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=int32(*_u8(a,uint32(j)+9))
if co==0{goto e
}
aR= *_i32(a,uint32(j))
cp= *_i32(a,uint32(aR))
aS=cp-1
*_i32(a,uint32(aR))=aS
if aS!=0{goto e
}
cq= *_i32(a,uint32(j))
Fn13802(m,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn13460(m,g)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto d
aL:aG= *_i32(a,uint32(j))
b8= *_i32(a,uint32(aG))
*_i32(a,uint32(aG))=b8+1
b9=int32(*_u8(a,uint32(c)+56))
aH=b9
goto aM
aN:if I!=45{B=n
goto j
}
ca=int32(*_u8(a,uint32(n)+21))
if uint32((ca-58)&255)<246{B=n
goto j
}
goto aO
aP:aK=2
goto aQ
aR:aL=L^ -1+A
aY=P
N=aJ+1
aY:cb=int32(*_u8(a,uint32(N)))
aM=cb-48
if 9<uint32(aM&255){r=u
goto f
}
Q=aY*10+base.I64_extend_i32_u(aM)&255
*_i64(a,uint32(K))=Q
aN=1
aO=aL-aN
if aO!=0{aL=aO
aY=Q
N=N+aN
goto aY
}
C=Q
goto aS
aT:if C-1<0{r=u
goto f
}
*_i64(a,uint32(K))=0-C
goto aU
}
func Fn14471(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,c,r,I,J,b,K,s,f,g,L,N,O,P int32
var t,n,Q,R,S,h,i,T,U,V,W,u,j,X,Y,Z int32
var v,k,l,aa,ab,ac,ad,w,o,ae,af,ag,d,ah,ai,aj int32
var x,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,e,ax int32
var ay,az,aA,y,z,A,B,C,p,aB,aC,aD,aE,aF,aG,aH int32
var D,aI,aJ,aK,q,aL,aM,aN,aO,aP,aQ,aR,E,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int32
_=ak
F=m.G0
G=m.G4
if F-G<65536{goto k
}
H=m.G0
c=H-16
m.G0=c
if l0!=10{b=l0
goto h
}
r=10
I= *_i32(a,uint32(l1)+8)
switch I-1{case 0:goto l
case 1:goto m
default:b=r
}
h:K= *_i32(a,uint32(l1))
switch K-2{case 0:goto n
default:case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7,8,9:goto t
case 10,11:goto u
}
a4= *_i32(a,uint32(l1)+16)
a5= *_i32(a,uint32(l1)+20)
m.T0[a5].(func(*base.Module,int32,int32))(m,a4,b&255)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
b:m.G0=c+16
return
k:base.Wasm_trap_unreachable()
for{}
m:b=13
goto h
l:Fn14471(m,13,l1)
a=m.M
J=m.ExcPending
if J==0{b=r
goto h
}
a:return
u:if uint32(b)<=127{goto v
}
aY= *_i32(a,uint32(l1)+16)
aZ= *_i32(a,uint32(l1)+20)
m.T0[aZ].(func(*base.Module,int32,int32))(m,aY,int32(uint32(b)>>8)&255)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l1)+16)
a2= *_i32(a,uint32(l1)+20)
m.T0[a2].(func(*base.Module,int32,int32))(m,a1,b&255)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
t:if base.B2i32(uint32(b)<1114112)==0{goto b
}
aA=base.B2i32(65535<uint32(b))
if 65535<uint32(b){goto w
}
*_i32(a,uint32(c)+4)=b
x:p= *_i32(a,uint32(c)+4)
aB= *_i32(a,uint32(l1))
switch aB-9{case 0:goto y
case 1,2:goto z
default:}
A:if aA==0{goto b
}
q= *_i32(a,uint32(c)+8)
aL= *_i32(a,uint32(l1))
switch aL-9{case 0:goto B
case 1,2:goto C
default:goto b
}
p:if b==27{goto D
}
aw= *_i32(a,uint32(l1)+4)
switch aw-1{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
case 4:goto I
default:e=b
}
c:ax= *_i32(a,uint32(l1)+16)
ay= *_i32(a,uint32(l1)+20)
m.T0[ay].(func(*base.Module,int32,int32))(m,ax,e&255)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
o:x=0
*_i32(a,uint32(c)+12)=x
ak=Fn14452(m,b,x,l1+16,c+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(c)+12)
if 0<am{goto b
}
an= *_i32(a,uint32(l1)+16)
ao= *_i32(a,uint32(l1)+20)
m.T0[ao].(func(*base.Module,int32,int32))(m,an,239)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l1)+16)
ar= *_i32(a,uint32(l1)+20)
m.T0[ar].(func(*base.Module,int32,int32))(m,aq,191)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l1)+16)
au= *_i32(a,uint32(l1)+20)
m.T0[au].(func(*base.Module,int32,int32))(m,at,191)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
n:switch b-338{case 0:goto J
case 1:goto K
case 2,3,4,5,6,7,8,9,10,11,12,13,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,39,40,41,42:d=b
goto d
case 14:goto L
case 15:goto M
case 38:goto N
case 43:goto O
case 44:goto P
default:}
if b!=8364{d=b
goto d
}
d=164
d:ah= *_i32(a,uint32(l1)+16)
ai= *_i32(a,uint32(l1)+20)
m.T0[ai].(func(*base.Module,int32,int32))(m,ah,d&255)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
s:v=128
if uint32(b)<uint32(v){o=b
goto f
}
k=v
l=23817376
Q:aa= *_i32(a,uint32(l))
if b==aa{goto R
}
ab= *_i32(a,uint32(l+4))
if b!=ab{goto S
}
o=k+1
f:ae= *_i32(a,uint32(l1)+16)
af= *_i32(a,uint32(l1)+20)
m.T0[af].(func(*base.Module,int32,int32))(m,ae,o)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
r:if uint32(b)<128{j=b
goto e
}
if uint32(b-160)<96{j=b
goto e
}
h=128
i=23816560
T:T= *_i32(a,uint32(i))
if b==T{goto U
}
U= *_i32(a,uint32(i+4))
if b!=U{goto V
}
j=h+1
e:X= *_i32(a,uint32(l1)+16)
Y= *_i32(a,uint32(l1)+20)
m.T0[Y].(func(*base.Module,int32,int32))(m,X,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
q:s=128
if uint32(b)<uint32(s){n=b
goto g
}
f=s
g=23816688
W:L= *_i32(a,uint32(g))
if b==L{goto X
}
N= *_i32(a,uint32(g+4))
if b!=N{goto Y
}
n=f+1
g:Q= *_i32(a,uint32(l1)+16)
R= *_i32(a,uint32(l1)+20)
m.T0[R].(func(*base.Module,int32,int32))(m,Q,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
Z:n=f+3
goto g
aa:n=f+2
goto g
X:n=f
goto g
Y:O= *_i32(a,uint32(g+8))
if O==b{goto aa
}
P= *_i32(a,uint32(g+12))
if P==b{goto Z
}
t=f+4
if t!=256{f=t
g=g+16
goto W
}
goto b
ab:j=h+3
goto e
ac:j=h+2
goto e
U:j=h
goto e
V:V= *_i32(a,uint32(i+8))
if V==b{goto ac
}
W= *_i32(a,uint32(i+12))
if W==b{goto ab
}
u=h+4
if u!=160{h=u
i=i+16
goto T
}
goto b
ad:o=k+3
goto f
ae:o=k+2
goto f
R:o=k
goto f
S:ac= *_i32(a,uint32(l+8))
if ac==b{goto ae
}
ad= *_i32(a,uint32(l+12))
if ad==b{goto ad
}
w=k+4
if w!=256{k=w
l=l+16
goto Q
}
goto b
N:d=190
goto d
K:d=189
goto d
J:d=188
goto d
P:d=184
goto d
O:d=180
goto d
M:d=168
goto d
L:d=166
goto d
D: *_i32(a,uint32(l1)+4)=1
e=27
goto c
I:e=b&127
goto c
H: *_i32(a,uint32(l1)+4)=0
e=b
goto c
G: *_i32(a,uint32(l1)+4)=5
e=b
goto c
F:if b==40{goto af
}
*_i32(a,uint32(l1)+4)=5
e=b
goto c
E:switch b-36{case 0:goto ag
default:case 4:goto ah
}
*_i32(a,uint32(l1)+4)=0
e=b
goto c
ah: *_i32(a,uint32(l1)+4)=4
e=40
goto c
ag: *_i32(a,uint32(l1)+4)=2
e=36
goto c
af: *_i32(a,uint32(l1)+4)=3
e=40
goto c
w:y=65534
z=c+8
A=0
B=c+4
C=base.B2i32(b&y!=y)&base.B2i32(z!=A)&base.B2i32(65535<uint32(b))&base.B2i32(B!=A)
if C!=0{goto ai
}
aj:if C!=0{goto x
}
goto b
ai: *_i32(a,uint32(B))=int32(uint32(b-65536)>>10)+55296
*_i32(a,uint32(z))=b&1023|56320
goto aj
i:aI= *_i32(a,uint32(l1)+16)
aJ= *_i32(a,uint32(l1)+20)
m.T0[aJ].(func(*base.Module,int32,int32))(m,aI,D&255)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto A
z:aF= *_i32(a,uint32(l1)+16)
aG= *_i32(a,uint32(l1)+20)
m.T0[aG].(func(*base.Module,int32,int32))(m,aF,int32(uint32(p)>>8)&255)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
D=p
goto i
y:aC= *_i32(a,uint32(l1)+16)
aD= *_i32(a,uint32(l1)+20)
m.T0[aD].(func(*base.Module,int32,int32))(m,aC,p&255)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
D=int32(uint32(p)>>8)
goto i
j:aS= *_i32(a,uint32(l1)+16)
aT= *_i32(a,uint32(l1)+20)
m.T0[aT].(func(*base.Module,int32,int32))(m,aS,E&255)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
B:aP= *_i32(a,uint32(l1)+16)
aQ= *_i32(a,uint32(l1)+20)
m.T0[aQ].(func(*base.Module,int32,int32))(m,aP,q&255)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
E=int32(uint32(q)>>8)
goto j
C:aM= *_i32(a,uint32(l1)+16)
aN= *_i32(a,uint32(l1)+20)
m.T0[aN].(func(*base.Module,int32,int32))(m,aM,int32(uint32(q)>>8)&255)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
E=q
goto j
v:aV= *_i32(a,uint32(l1)+16)
aW= *_i32(a,uint32(l1)+20)
m.T0[aW].(func(*base.Module,int32,int32))(m,aV,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
goto b
}
func Fn14959(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var ax,cI,ad,ae,ay,S,az,cJ,aX,aY,i,e,aA,cK,aZ,a0 int32
var cL,T,cM,cN,cO,a1,a2,a3,u,j,af,ag,a4,cP,a5,a6 int32
var a7,a8,a9,ba,bb,f,v,h,k,cQ,cR,U,aB,bc,cS,cT int32
var bd,be,bf,ah,bg,aC,bh,bi,bj,cU,aD,cV,V,bk,ai,bl int32
var bm,bn,w,bo,bp,bq,br,bs,W,x,cW,cX,bt,aE,y,cY int32
var cZ,bu,o,aj,bv,bw,bx,by,bz,z,bA,bB,bC,bD,bE,X int32
var A,c0,c1,bF,aF,B,c2,c3,bG,aG,bH,C,Y,c4,c5,bI int32
var D,aH,c6,c7,bJ,ak,Z,bK,aI,l,n,aJ,bL,bM,bN,aK int32
var aL,aM,bO,aN,bP,aO,bQ,bR,bS,bT,bU,al,b,am,an,E int32
var ao,F,aP,bV,g,d,bW,bX,bY,bZ,ap,b0,aQ,b1,b2,b3 int32
var G,b4,aq,b5,b6,b7,b8,H,b9,ca,cb,cc,cd,aa,I,c8 int32
var c9,ce,aR,J,da,db,cf,p,ar,cg,ch,ci,cj,ck,K,cl int32
var cm,cn,co,cp,ab,L,dc,dd,cq,aS,N,de,df,cr,aT,cs int32
var ct,cu,ac,O,dg,dh,cv,aU,P,di,dj,cw,c,as,cx,at int32
var aV,Q,R,cy,aW,dk,dl,cz,cA,cB,au,cC,av,cD,cE,q int32
var r,s,t,cF,aw,cG int32
var cH int64
ax=0
cI=m.G0
ad=cI-16
m.G0=ad
ae= *_i32(a,uint32(l1)+4)
ay= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(ae+ay){aw=ax
goto c
}
S=l3-ae
if uint32(S)<=uint32(ay){goto u
}
az=ay
v:cJ=Fn14939(m,l1,az+ae,l4,S,5,1)
a=m.M
aX=cJ+az
if uint32(aX)<uint32(S){az=aX
goto v
}
aY= *_i32(a,uint32(l1)+4)
i=aY
e=l3-aY
w: *_i32(a,uint32(l1)+28)=S
aA= *_i32(a,uint32(l1)+16)
cK= *_i32(a,uint32(l1)+184)
aZ=int32(1)<<(uint(cK)%32)
if uint32(aZ)<uint32(e-aA){goto x
}
a0=aA
y:cL= *_i32(a,uint32(l1)+24)
if cL!=0{goto z
}
T=a0
A:cM= *_i32(a,uint32(l1)+188)
cN= *_i32(a,uint32(l1)+92)
cH= *_i64(a,uint32(l3))
cO= *_i32(a,uint32(l1)+192)
a1=cN+base.I32_wrap_i64(int64(uint64(cH*-3523014627271114752)>>(uint(base.I64_extend_i32_u(64-cO))%64)))<<2
a2= *_i32(a,uint32(a1))
a3=l7-1
u= *_i32(a,uint32(l1)+12)
j=i+u
af= *_i32(a,uint32(l1)+8)
ag=af+u
a4= *_i32(a,uint32(l1)+100)
cP= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto B
}
a5=4095
a6= *_i32(a,uint32(l1)+204)
if uint32(a5)<=uint32(a6){goto C
}
a7=a6
D:a8=base.I32_wrap_i64(int64(uint64(cH)>>32))
a9=l3+8
ba=1
bb=l4-3
f=l3+4
v=l6
h=ax
k=a3
E:if v==3{goto F
}
cR= *_i32(a,uint32(l5+v<<2))
U=cR
G:aB=e-U
bc=U-1
if uint32(bc)<uint32(e-u){goto H
}
if uint32(e-T)<=uint32(bc){l=h
n=k
goto a
}
if 4294967292<uint32(aB-u){l=h
n=k
goto a
}
cU= *_i32(a,uint32(l3))
aD=aB+af
cV= *_i32(a,uint32(aD))
if cU!=cV{l=h
n=k
goto a
}
V=aD+4
bk=f+(ag-V)
if uint32(bk)<uint32(l4){goto I
}
ai=l4
J:bl=ai-3
if uint32(f)<uint32(bl){goto K
}
W=V
x=f
L:if uint32(ai-1)<=uint32(x){aE=W
y=x
goto h
}
cW=int32(*_u16(a,uint32(W)))
cX=int32(*_u16(a,uint32(x)))
if cW!=cX{aE=W
y=x
goto h
}
bt=2
aE=W+bt
y=x+bt
h:if uint32(y)<uint32(ai){goto M
}
bu=y
N:o=bu-f
i:if ag==o+V{goto O
}
bH=o
P:ak=bH
d:Z=ak+4
if uint32(Z)<=uint32(k){l=h
n=k
goto a
}
bK=l0+h<<3
*_i32(a,uint32(bK)+4)=Z
*_i32(a,uint32(bK))=v+(ba-l6)
aI=h+1
if uint32(a7)<uint32(Z){aw=aI
goto c
}
if Z+l3==l4{aw=aI
goto c
}
l=aI
n=Z
a:if v!=l6+2{v=v+1
h=l
k=n
goto E
}
aJ=l
bL=n
Q:bM=e+9
bN= -1
aK=1
aL=int32(int64(bN<<(uint(cM-aK)%32))^int64(bN))
aM=a4+e&aL<<3
bO=aM+4
*_i32(a,uint32(a1))=e
if uint32(T)<=uint32(aK){goto R
}
aN=T
S:if uint32(a2)<uint32(aN){q=bM
r=aJ
s=bO
t=aM
goto b
}
bP=e-aL
if uint32(bP)<=uint32(e){goto T
}
aO=0
U:bQ=1
bR=4
bS=3
bT=l4-bS
bU=0
al=bU
b=a2
am=bM
an=aJ
E=bO
ao=bU
F=aM
aP=bL
bV=bQ<<(uint(cP)%32)
V:if uint32(al)<uint32(ao){goto W
}
g=ao
X:d=l3+g
bW=b+g
if uint32(u)<=uint32(bW){goto Y
}
G=b+af+g
b4=d+(ag-G)
if uint32(b4)<uint32(l4){goto Z
}
aq=l4
aa:b5=aq-3
if uint32(d)<uint32(b5){goto ab
}
aa=G
I=d
ac:if uint32(aq-1)<=uint32(I){aR=aa
J=I
goto j
}
c8=int32(*_u16(a,uint32(aa)))
c9=int32(*_u16(a,uint32(I)))
if c8!=c9{aR=aa
J=I
goto j
}
ce=2
aR=aa+ce
J=I+ce
j:if uint32(J)<uint32(aq){goto ad
}
cf=J
ae:p=cf-d
k:if ag==p+G{goto af
}
cs=p
ag:ct=cs+g
if uint32(ct+b)<uint32(u){goto ah
}
cu=i
ai:c=ct
as=cu
e:if uint32(aP)<uint32(c){goto aj
}
Q=am
R=an
cy=aP
ak:aW=a4+b&aL<<3
dk=int32(*_u8(a,uint32(as+b+c)))
dl=int32(*_u8(a,uint32(c+l3)))
if uint32(dk)<uint32(dl){goto al
}
*_i32(a,uint32(E))=b
if uint32(aO)<uint32(b){goto am
}
q=Q
r=R
s=ad+12
t=F
b:cF=0
*_i32(a,uint32(s))=cF
*_i32(a,uint32(t))=cF
*_i32(a,uint32(l1)+28)=q-8
aw=r
c:m.G0=ad+16
return aw
u:i=ae
e=S
goto w
x:a0=e-aZ
goto y
z:T=aA
goto A
B:aJ=ax
bL=a3
goto Q
C:a7=a5
goto D
F:cQ= *_i32(a,uint32(l5))
U=cQ-1
goto G
l:if uint32(l4-ba)<=uint32(C){D=C
aH=Y
goto m
}
c4=int32(*_u16(a,uint32(Y)))
c5=int32(*_u16(a,uint32(C)))
if c4!=c5{D=C
aH=Y
goto m
}
bI=2
D=C+bI
aH=Y+bI
m:if uint32(D)<uint32(l4){goto an
}
bJ=D
ao:ak=bJ-f
goto d
ap:ak=int32(uint32(base.I32_ctz(bf^a8))>>3)
goto d
H:if uint32(aB)<uint32(T){l=h
n=k
goto a
}
cS= *_i32(a,uint32(l3))
cT= *_i32(a,uint32(l3-U))
if cS!=cT{l=h
n=k
goto a
}
bd=0-U
be=f+bd
if uint32(bb)<=uint32(f){goto aq
}
bf= *_i32(a,uint32(be))
if bf!=a8{goto ap
}
ah=0
ar:bg=ah+(bd+a9)
aC=ah+a9
if uint32(bb)<=uint32(aC){C=aC
Y=bg
goto l
}
bh=ah+4
bi= *_i32(a,uint32(bg))
bj= *_i32(a,uint32(aC))
if bi==bj{ah=bh
goto ar
}
ak=int32(uint32(base.I32_ctz(bj^bi))>>3)+bh
goto d
aq:C=f
Y=be
goto l
as:o=int32(uint32(base.I32_ctz(bm^bn))>>3)
goto i
I:ai=bk
goto J
K:bm= *_i32(a,uint32(V))
bn= *_i32(a,uint32(f))
if bm!=bn{goto as
}
cG=8
w=0
at:bo=w+(l3+cG)
if uint32(bl)<=uint32(bo){goto au
}
bp=w+4
bq= *_i32(a,uint32(w+(aD+cG)))
br= *_i32(a,uint32(bo))
if bq==br{w=bp
goto at
}
o=int32(uint32(base.I32_ctz(br^bq))>>3)+bp
goto i
au:bs=4
W=V+w+bs
x=f+w+bs
goto L
M:cY=int32(*_u8(a,uint32(aE)))
cZ=int32(*_u8(a,uint32(y)))
bu=y+base.B2i32(cY==cZ)
goto N
O:aj=f+o
bv=l4-3
if uint32(bv)<=uint32(aj){goto av
}
bw= *_i32(a,uint32(j))
bx= *_i32(a,uint32(aj))
if bw!=bx{goto aw
}
by=4
bz=f+o
z=0
ax:bA=bz+by+z
if uint32(bv)<=uint32(bA){goto ay
}
bB=z+4
bC= *_i32(a,uint32(z+(j+by)))
bD= *_i32(a,uint32(bA))
if bC==bD{z=bB
goto ax
}
aG=int32(uint32(base.I32_ctz(bC^bD))>>3)+bB
n:bH=aG+o
goto P
aw:aG=int32(uint32(base.I32_ctz(bw^bx))>>3)
goto n
f:if uint32(B)<uint32(l4){goto az
}
bG=B
aA:aG=bG-aj
goto n
o:if uint32(l4-1)<=uint32(A){aF=X
B=A
goto f
}
c0=int32(*_u16(a,uint32(X)))
c1=int32(*_u16(a,uint32(A)))
if c0!=c1{aF=X
B=A
goto f
}
bF=2
aF=X+bF
B=A+bF
goto f
av:X=j
A=aj
goto o
ay:bE=4
X=j+z+bE
A=bz+z+bE
goto o
az:c2=int32(*_u8(a,uint32(aF)))
c3=int32(*_u8(a,uint32(B)))
bG=B+base.B2i32(c2==c3)
goto aA
an:c6=int32(*_u8(a,uint32(aH)))
c7=int32(*_u8(a,uint32(D)))
bJ=D+base.B2i32(c6==c7)
goto ao
R:aN=aK
goto S
T:aO=bP
goto U
aB:q=Q
r=R
s=au
t=av
goto b
W:g=al
goto X
p:if uint32(l4-bQ)<=uint32(O){aU=ac
P=O
goto q
}
dg=int32(*_u16(a,uint32(ac)))
dh=int32(*_u16(a,uint32(O)))
if dg!=dh{aU=ac
P=O
goto q
}
cv=2
aU=ac+cv
P=O+cv
q:if uint32(P)<uint32(l4){goto aC
}
cw=P
aD:c=cw-d+g
as=i
goto e
aE:c=int32(uint32(base.I32_ctz(bZ^bY))>>3)+g
as=i
goto e
Y:bX=b+i+g
if uint32(bT)<=uint32(d){goto aF
}
bY= *_i32(a,uint32(bX))
bZ= *_i32(a,uint32(d))
if bY!=bZ{goto aE
}
ap=0
aG:b0=ap+(bW+(i+bR))
aQ=ap+(g+(l3+bR))
if uint32(bT)<=uint32(aQ){ac=b0
O=aQ
goto p
}
b1=ap+4
b2= *_i32(a,uint32(b0))
b3= *_i32(a,uint32(aQ))
if b2==b3{ap=b1
goto aG
}
c=int32(uint32(base.I32_ctz(b2^b3))>>3)+b1+g
as=i
goto e
aF:ac=bX
O=d
goto p
aH:p=int32(uint32(base.I32_ctz(b6^b7))>>3)
goto k
Z:aq=b4
goto aa
ab:b6= *_i32(a,uint32(G))
b7= *_i32(a,uint32(d))
if b6!=b7{goto aH
}
b8=4
H=0
aI:b9=H+(d+b8)
if uint32(b5)<=uint32(b9){goto aJ
}
ca=H+4
cb= *_i32(a,uint32(H+(G+b8)))
cc= *_i32(a,uint32(b9))
if cb==cc{H=ca
goto aI
}
p=int32(uint32(base.I32_ctz(cc^cb))>>3)+ca
goto k
aJ:cd=4
aa=G+H+cd
I=d+H+cd
goto ac
ad:da=int32(*_u8(a,uint32(aR)))
db=int32(*_u8(a,uint32(J)))
cf=J+base.B2i32(da==db)
goto ae
af:ar=d+p
cg=l4-3
if uint32(cg)<=uint32(ar){goto aK
}
ch= *_i32(a,uint32(j))
ci= *_i32(a,uint32(ar))
if ch!=ci{goto aL
}
cj=4
ck=d+p
K=0
aM:cl=ck+cj+K
if uint32(cg)<=uint32(cl){goto aN
}
cm=K+4
cn= *_i32(a,uint32(K+(j+cj)))
co= *_i32(a,uint32(cl))
if cn==co{K=cm
goto aM
}
aT=int32(uint32(base.I32_ctz(cn^co))>>3)+cm
r:cs=aT+p
goto ag
aL:aT=int32(uint32(base.I32_ctz(ch^ci))>>3)
goto r
g:if uint32(N)<uint32(l4){goto aO
}
cr=N
aP:aT=cr-ar
goto r
s:if uint32(l4-1)<=uint32(L){aS=ab
N=L
goto g
}
dc=int32(*_u16(a,uint32(ab)))
dd=int32(*_u16(a,uint32(L)))
if dc!=dd{aS=ab
N=L
goto g
}
cq=2
aS=ab+cq
N=L+cq
goto g
aK:ab=j
L=ar
goto s
aN:cp=4
ab=j+K+cp
L=ck+K+cp
goto s
aO:de=int32(*_u8(a,uint32(aS)))
df=int32(*_u8(a,uint32(N)))
cr=N+base.B2i32(de==df)
goto aP
ah:cu=af
goto ai
aC:di=int32(*_u8(a,uint32(aU)))
dj=int32(*_u8(a,uint32(P)))
cw=P+base.B2i32(di==dj)
goto aD
aj:cx=l0+an<<3
*_i32(a,uint32(cx)+4)=c
*_i32(a,uint32(cx))=e+bS-b
if uint32(am-b)<uint32(c){goto aQ
}
at=am
aR:aV=an+1
if 4096<uint32(c){q=at
r=aV
s=E
t=F
goto b
}
if c+l3==l4{q=at
r=aV
s=E
t=F
goto b
}
Q=at
R=aV
cy=c
goto ak
aQ:at=c+b
goto aR
t:cD=bV-1
if cD==0{q=Q
r=R
s=au
t=av
goto b
}
cE= *_i32(a,uint32(cB))
if uint32(aN)<=uint32(cE){al=cA
b=cE
am=Q
an=R
E=au
ao=cC
F=av
aP=cy
bV=cD
goto V
}
goto aB
aS:cz=aW+4
cA=c
cB=cz
au=E
cC=ao
av=cz
goto t
al: *_i32(a,uint32(F))=b
if uint32(aO)<uint32(b){goto aS
}
q=Q
r=R
s=E
t=ad+12
goto b
am:cA=al
cB=aW
au=aW
cC=c
av=F
goto t
}
func Fn14960(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var ax,cI,ad,ae,ay,S,az,cJ,aX,aY,i,e,aA,cK,aZ,a0 int32
var cL,T,cM,cN,cO,a1,a2,a3,u,j,af,ag,a4,cP,a5,a6 int32
var a7,a8,a9,ba,bb,f,v,h,k,cQ,cR,U,aB,bc,cS,cT int32
var bd,be,bf,ah,bg,aC,bh,bi,bj,cU,aD,cV,V,bk,ai,bl int32
var bm,bn,w,bo,bp,bq,br,bs,W,x,cW,cX,bt,aE,y,cY int32
var cZ,bu,o,aj,bv,bw,bx,by,bz,z,bA,bB,bC,bD,bE,X int32
var A,c0,c1,bF,aF,B,c2,c3,bG,aG,bH,C,Y,c4,c5,bI int32
var D,aH,c6,c7,bJ,ak,Z,bK,aI,l,n,aJ,bL,bM,bN,aK int32
var aL,aM,bO,aN,bP,aO,bQ,bR,bS,bT,bU,al,b,am,an,E int32
var ao,F,aP,bV,g,d,bW,bX,bY,bZ,ap,b0,aQ,b1,b2,b3 int32
var G,b4,aq,b5,b6,b7,b8,H,b9,ca,cb,cc,cd,aa,I,c8 int32
var c9,ce,aR,J,da,db,cf,p,ar,cg,ch,ci,cj,ck,K,cl int32
var cm,cn,co,cp,ab,L,dc,dd,cq,aS,N,de,df,cr,aT,cs int32
var ct,cu,ac,O,dg,dh,cv,aU,P,di,dj,cw,c,as,cx,at int32
var aV,Q,R,cy,aW,dk,dl,cz,cA,cB,au,cC,av,cD,cE,q int32
var r,s,t,cF,aw,cG int32
var cH int64
ax=0
cI=m.G0
ad=cI-16
m.G0=ad
ae= *_i32(a,uint32(l1)+4)
ay= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(ae+ay){aw=ax
goto c
}
S=l3-ae
if uint32(S)<=uint32(ay){goto u
}
az=ay
v:cJ=Fn14939(m,l1,az+ae,l4,S,6,1)
a=m.M
aX=cJ+az
if uint32(aX)<uint32(S){az=aX
goto v
}
aY= *_i32(a,uint32(l1)+4)
i=aY
e=l3-aY
w: *_i32(a,uint32(l1)+28)=S
aA= *_i32(a,uint32(l1)+16)
cK= *_i32(a,uint32(l1)+184)
aZ=int32(1)<<(uint(cK)%32)
if uint32(aZ)<uint32(e-aA){goto x
}
a0=aA
y:cL= *_i32(a,uint32(l1)+24)
if cL!=0{goto z
}
T=a0
A:cM= *_i32(a,uint32(l1)+188)
cN= *_i32(a,uint32(l1)+92)
cH= *_i64(a,uint32(l3))
cO= *_i32(a,uint32(l1)+192)
a1=cN+base.I32_wrap_i64(int64(uint64(cH*-3523014627193847808)>>(uint(base.I64_extend_i32_u(64-cO))%64)))<<2
a2= *_i32(a,uint32(a1))
a3=l7-1
u= *_i32(a,uint32(l1)+12)
j=i+u
af= *_i32(a,uint32(l1)+8)
ag=af+u
a4= *_i32(a,uint32(l1)+100)
cP= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto B
}
a5=4095
a6= *_i32(a,uint32(l1)+204)
if uint32(a5)<=uint32(a6){goto C
}
a7=a6
D:a8=base.I32_wrap_i64(int64(uint64(cH)>>32))
a9=l3+8
ba=1
bb=l4-3
f=l3+4
v=l6
h=ax
k=a3
E:if v==3{goto F
}
cR= *_i32(a,uint32(l5+v<<2))
U=cR
G:aB=e-U
bc=U-1
if uint32(bc)<uint32(e-u){goto H
}
if uint32(e-T)<=uint32(bc){l=h
n=k
goto a
}
if 4294967292<uint32(aB-u){l=h
n=k
goto a
}
cU= *_i32(a,uint32(l3))
aD=aB+af
cV= *_i32(a,uint32(aD))
if cU!=cV{l=h
n=k
goto a
}
V=aD+4
bk=f+(ag-V)
if uint32(bk)<uint32(l4){goto I
}
ai=l4
J:bl=ai-3
if uint32(f)<uint32(bl){goto K
}
W=V
x=f
L:if uint32(ai-1)<=uint32(x){aE=W
y=x
goto h
}
cW=int32(*_u16(a,uint32(W)))
cX=int32(*_u16(a,uint32(x)))
if cW!=cX{aE=W
y=x
goto h
}
bt=2
aE=W+bt
y=x+bt
h:if uint32(y)<uint32(ai){goto M
}
bu=y
N:o=bu-f
i:if ag==o+V{goto O
}
bH=o
P:ak=bH
d:Z=ak+4
if uint32(Z)<=uint32(k){l=h
n=k
goto a
}
bK=l0+h<<3
*_i32(a,uint32(bK)+4)=Z
*_i32(a,uint32(bK))=v+(ba-l6)
aI=h+1
if uint32(a7)<uint32(Z){aw=aI
goto c
}
if Z+l3==l4{aw=aI
goto c
}
l=aI
n=Z
a:if v!=l6+2{v=v+1
h=l
k=n
goto E
}
aJ=l
bL=n
Q:bM=e+9
bN= -1
aK=1
aL=int32(int64(bN<<(uint(cM-aK)%32))^int64(bN))
aM=a4+e&aL<<3
bO=aM+4
*_i32(a,uint32(a1))=e
if uint32(T)<=uint32(aK){goto R
}
aN=T
S:if uint32(a2)<uint32(aN){q=bM
r=aJ
s=bO
t=aM
goto b
}
bP=e-aL
if uint32(bP)<=uint32(e){goto T
}
aO=0
U:bQ=1
bR=4
bS=3
bT=l4-bS
bU=0
al=bU
b=a2
am=bM
an=aJ
E=bO
ao=bU
F=aM
aP=bL
bV=bQ<<(uint(cP)%32)
V:if uint32(al)<uint32(ao){goto W
}
g=ao
X:d=l3+g
bW=b+g
if uint32(u)<=uint32(bW){goto Y
}
G=b+af+g
b4=d+(ag-G)
if uint32(b4)<uint32(l4){goto Z
}
aq=l4
aa:b5=aq-3
if uint32(d)<uint32(b5){goto ab
}
aa=G
I=d
ac:if uint32(aq-1)<=uint32(I){aR=aa
J=I
goto j
}
c8=int32(*_u16(a,uint32(aa)))
c9=int32(*_u16(a,uint32(I)))
if c8!=c9{aR=aa
J=I
goto j
}
ce=2
aR=aa+ce
J=I+ce
j:if uint32(J)<uint32(aq){goto ad
}
cf=J
ae:p=cf-d
k:if ag==p+G{goto af
}
cs=p
ag:ct=cs+g
if uint32(ct+b)<uint32(u){goto ah
}
cu=i
ai:c=ct
as=cu
e:if uint32(aP)<uint32(c){goto aj
}
Q=am
R=an
cy=aP
ak:aW=a4+b&aL<<3
dk=int32(*_u8(a,uint32(as+b+c)))
dl=int32(*_u8(a,uint32(c+l3)))
if uint32(dk)<uint32(dl){goto al
}
*_i32(a,uint32(E))=b
if uint32(aO)<uint32(b){goto am
}
q=Q
r=R
s=ad+12
t=F
b:cF=0
*_i32(a,uint32(s))=cF
*_i32(a,uint32(t))=cF
*_i32(a,uint32(l1)+28)=q-8
aw=r
c:m.G0=ad+16
return aw
u:i=ae
e=S
goto w
x:a0=e-aZ
goto y
z:T=aA
goto A
B:aJ=ax
bL=a3
goto Q
C:a7=a5
goto D
F:cQ= *_i32(a,uint32(l5))
U=cQ-1
goto G
l:if uint32(l4-ba)<=uint32(C){D=C
aH=Y
goto m
}
c4=int32(*_u16(a,uint32(Y)))
c5=int32(*_u16(a,uint32(C)))
if c4!=c5{D=C
aH=Y
goto m
}
bI=2
D=C+bI
aH=Y+bI
m:if uint32(D)<uint32(l4){goto an
}
bJ=D
ao:ak=bJ-f
goto d
ap:ak=int32(uint32(base.I32_ctz(bf^a8))>>3)
goto d
H:if uint32(aB)<uint32(T){l=h
n=k
goto a
}
cS= *_i32(a,uint32(l3))
cT= *_i32(a,uint32(l3-U))
if cS!=cT{l=h
n=k
goto a
}
bd=0-U
be=f+bd
if uint32(bb)<=uint32(f){goto aq
}
bf= *_i32(a,uint32(be))
if bf!=a8{goto ap
}
ah=0
ar:bg=ah+(bd+a9)
aC=ah+a9
if uint32(bb)<=uint32(aC){C=aC
Y=bg
goto l
}
bh=ah+4
bi= *_i32(a,uint32(bg))
bj= *_i32(a,uint32(aC))
if bi==bj{ah=bh
goto ar
}
ak=int32(uint32(base.I32_ctz(bj^bi))>>3)+bh
goto d
aq:C=f
Y=be
goto l
as:o=int32(uint32(base.I32_ctz(bm^bn))>>3)
goto i
I:ai=bk
goto J
K:bm= *_i32(a,uint32(V))
bn= *_i32(a,uint32(f))
if bm!=bn{goto as
}
cG=8
w=0
at:bo=w+(l3+cG)
if uint32(bl)<=uint32(bo){goto au
}
bp=w+4
bq= *_i32(a,uint32(w+(aD+cG)))
br= *_i32(a,uint32(bo))
if bq==br{w=bp
goto at
}
o=int32(uint32(base.I32_ctz(br^bq))>>3)+bp
goto i
au:bs=4
W=V+w+bs
x=f+w+bs
goto L
M:cY=int32(*_u8(a,uint32(aE)))
cZ=int32(*_u8(a,uint32(y)))
bu=y+base.B2i32(cY==cZ)
goto N
O:aj=f+o
bv=l4-3
if uint32(bv)<=uint32(aj){goto av
}
bw= *_i32(a,uint32(j))
bx= *_i32(a,uint32(aj))
if bw!=bx{goto aw
}
by=4
bz=f+o
z=0
ax:bA=bz+by+z
if uint32(bv)<=uint32(bA){goto ay
}
bB=z+4
bC= *_i32(a,uint32(z+(j+by)))
bD= *_i32(a,uint32(bA))
if bC==bD{z=bB
goto ax
}
aG=int32(uint32(base.I32_ctz(bC^bD))>>3)+bB
n:bH=aG+o
goto P
aw:aG=int32(uint32(base.I32_ctz(bw^bx))>>3)
goto n
f:if uint32(B)<uint32(l4){goto az
}
bG=B
aA:aG=bG-aj
goto n
o:if uint32(l4-1)<=uint32(A){aF=X
B=A
goto f
}
c0=int32(*_u16(a,uint32(X)))
c1=int32(*_u16(a,uint32(A)))
if c0!=c1{aF=X
B=A
goto f
}
bF=2
aF=X+bF
B=A+bF
goto f
av:X=j
A=aj
goto o
ay:bE=4
X=j+z+bE
A=bz+z+bE
goto o
az:c2=int32(*_u8(a,uint32(aF)))
c3=int32(*_u8(a,uint32(B)))
bG=B+base.B2i32(c2==c3)
goto aA
an:c6=int32(*_u8(a,uint32(aH)))
c7=int32(*_u8(a,uint32(D)))
bJ=D+base.B2i32(c6==c7)
goto ao
R:aN=aK
goto S
T:aO=bP
goto U
aB:q=Q
r=R
s=au
t=av
goto b
W:g=al
goto X
p:if uint32(l4-bQ)<=uint32(O){aU=ac
P=O
goto q
}
dg=int32(*_u16(a,uint32(ac)))
dh=int32(*_u16(a,uint32(O)))
if dg!=dh{aU=ac
P=O
goto q
}
cv=2
aU=ac+cv
P=O+cv
q:if uint32(P)<uint32(l4){goto aC
}
cw=P
aD:c=cw-d+g
as=i
goto e
aE:c=int32(uint32(base.I32_ctz(bZ^bY))>>3)+g
as=i
goto e
Y:bX=b+i+g
if uint32(bT)<=uint32(d){goto aF
}
bY= *_i32(a,uint32(bX))
bZ= *_i32(a,uint32(d))
if bY!=bZ{goto aE
}
ap=0
aG:b0=ap+(bW+(i+bR))
aQ=ap+(g+(l3+bR))
if uint32(bT)<=uint32(aQ){ac=b0
O=aQ
goto p
}
b1=ap+4
b2= *_i32(a,uint32(b0))
b3= *_i32(a,uint32(aQ))
if b2==b3{ap=b1
goto aG
}
c=int32(uint32(base.I32_ctz(b2^b3))>>3)+b1+g
as=i
goto e
aF:ac=bX
O=d
goto p
aH:p=int32(uint32(base.I32_ctz(b6^b7))>>3)
goto k
Z:aq=b4
goto aa
ab:b6= *_i32(a,uint32(G))
b7= *_i32(a,uint32(d))
if b6!=b7{goto aH
}
b8=4
H=0
aI:b9=H+(d+b8)
if uint32(b5)<=uint32(b9){goto aJ
}
ca=H+4
cb= *_i32(a,uint32(H+(G+b8)))
cc= *_i32(a,uint32(b9))
if cb==cc{H=ca
goto aI
}
p=int32(uint32(base.I32_ctz(cc^cb))>>3)+ca
goto k
aJ:cd=4
aa=G+H+cd
I=d+H+cd
goto ac
ad:da=int32(*_u8(a,uint32(aR)))
db=int32(*_u8(a,uint32(J)))
cf=J+base.B2i32(da==db)
goto ae
af:ar=d+p
cg=l4-3
if uint32(cg)<=uint32(ar){goto aK
}
ch= *_i32(a,uint32(j))
ci= *_i32(a,uint32(ar))
if ch!=ci{goto aL
}
cj=4
ck=d+p
K=0
aM:cl=ck+cj+K
if uint32(cg)<=uint32(cl){goto aN
}
cm=K+4
cn= *_i32(a,uint32(K+(j+cj)))
co= *_i32(a,uint32(cl))
if cn==co{K=cm
goto aM
}
aT=int32(uint32(base.I32_ctz(cn^co))>>3)+cm
r:cs=aT+p
goto ag
aL:aT=int32(uint32(base.I32_ctz(ch^ci))>>3)
goto r
g:if uint32(N)<uint32(l4){goto aO
}
cr=N
aP:aT=cr-ar
goto r
s:if uint32(l4-1)<=uint32(L){aS=ab
N=L
goto g
}
dc=int32(*_u16(a,uint32(ab)))
dd=int32(*_u16(a,uint32(L)))
if dc!=dd{aS=ab
N=L
goto g
}
cq=2
aS=ab+cq
N=L+cq
goto g
aK:ab=j
L=ar
goto s
aN:cp=4
ab=j+K+cp
L=ck+K+cp
goto s
aO:de=int32(*_u8(a,uint32(aS)))
df=int32(*_u8(a,uint32(N)))
cr=N+base.B2i32(de==df)
goto aP
ah:cu=af
goto ai
aC:di=int32(*_u8(a,uint32(aU)))
dj=int32(*_u8(a,uint32(P)))
cw=P+base.B2i32(di==dj)
goto aD
aj:cx=l0+an<<3
*_i32(a,uint32(cx)+4)=c
*_i32(a,uint32(cx))=e+bS-b
if uint32(am-b)<uint32(c){goto aQ
}
at=am
aR:aV=an+1
if 4096<uint32(c){q=at
r=aV
s=E
t=F
goto b
}
if c+l3==l4{q=at
r=aV
s=E
t=F
goto b
}
Q=at
R=aV
cy=c
goto ak
aQ:at=c+b
goto aR
t:cD=bV-1
if cD==0{q=Q
r=R
s=au
t=av
goto b
}
cE= *_i32(a,uint32(cB))
if uint32(aN)<=uint32(cE){al=cA
b=cE
am=Q
an=R
E=au
ao=cC
F=av
aP=cy
bV=cD
goto V
}
goto aB
aS:cz=aW+4
cA=c
cB=cz
au=E
cC=ao
av=cz
goto t
al: *_i32(a,uint32(F))=b
if uint32(aO)<uint32(b){goto aS
}
q=Q
r=R
s=E
t=ad+12
goto b
am:cA=al
cB=aW
au=aW
cC=c
av=F
goto t
}
func Fn15815(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,b,q,P,Q,R,f,d,r,S,T,s,j,t int32
var u,U,v,V,w,x,W,X,Y,Z,y,k,z,A,B,l int32
var C,D,g,aa,E,ab,ac,F,ad,c,e,ae,af,ag,ah,ai int32
var aj,G,n,o,H,I,p,J,ak,K,h,i,al int32
L=m.G0
N=m.G4
if L-N<65536{goto n
}
O=m.G0
m.G0=O-32
if l1==0{goto o
}
b=l1
p:q= *_i32(a,uint32(b))
switch q-4{case 0,16:goto q
default:G=q
n=0
}
r:o=G+1
if 21<uint32(o){h=n
goto b
}
if o!=0{goto s
}
I= *_i32(a,uint32(b)+24)
if I!=0{b=I
goto p
}
i= -1
d:al=m.G0
m.G0=al+32
return i
n:base.Wasm_trap_unreachable()
for{}
o:i= -1
goto d
b:i=h
goto d
i:h=0
goto b
t:p=H
u:J=Fn15815(m,l0,p)
a=m.M
ak=m.ExcPending
if ak!=0{goto j
}
if J!=0{h=J
goto b
}
K= *_i32(a,uint32(p)+32)
if K!=0{p=K
goto u
}
goto i
q:P=m.G0
Q=m.G4
if P-Q<65536{goto v
}
R=m.G0
m.G0=R-32
f= -1
if b==0{c=f
goto a
}
d=int32(*_u16(a,uint32(b)+50))
r= *_i32(a,uint32(b))
if r!=4{goto w
}
if d&192!=0{goto e
}
s= *_i32(a,uint32(b)+24)
if s==0{goto e
}
j=s
x:t=Fn15826(m,j)
a=m.M
if t==1{goto y
}
if t!=0{goto e
}
U=int32(*_u16(a,uint32(b)+50))
x=U&-193|128
z: *_u16(a,uint32(b)+50)=uint16(x)
e:W= *_i32(a,uint32(b)+40)
if W!=0{goto A
}
X= *_i32(a,uint32(b)+8)
e=base.B2i32(X!=0)
c:ae=m.G0
m.G0=ae+32
af=int32(*_u8(a,uint32(b)+50))
if af&64==0{goto k
}
ag=int32(*_u16(a,uint32(b)+48))
if ag==65511{goto k
}
*_i32(a,uint32(l0)+136)=0
ah=Fn15827(m,l0,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto j
}
i=ah
goto d
v:base.Wasm_trap_unreachable()
for{}
a:e=c
goto c
f:c=1
goto a
l:ad=F|64
*_u16(a,uint32(b)+50)=uint16(ad)
goto f
g:ac=int32(*_u16(a,uint32(b)+50))
F=ac
goto l
m:ab=E|128
*_u16(a,uint32(b)+50)=uint16(ab)
e=0
goto c
h:switch g{case 0:goto B
case 1:goto g
default:c=g
goto a
}
C:B= *_i32(a,uint32(b)+24)
if B==0{c=f
goto a
}
l=B
D:C=Fn15826(m,l)
a=m.M
if C!=1{g=C
goto h
}
D= *_i32(a,uint32(l)+32)
if D!=0{l=D
goto D
}
goto g
E:Y=int32(*_u16(a,uint32(b)+48))
if Y==65516{goto f
}
Z=65516
*_u16(a,uint32(b)+48)=uint16(Z)
y= *_i32(a,uint32(b)+24)
if y==0{c=f
goto a
}
k=y
F:z=Fn15826(m,k)
a=m.M
if z!=1{g=z
goto h
}
A= *_i32(a,uint32(k)+32)
if A!=0{k=A
goto F
}
goto g
w:if d&64!=0{goto f
}
if d&128!=0{goto G
}
switch r+1{case 0:goto H
case 1,4:F=d
goto l
case 2,3,6,7,8,9,10,20:E=d
goto m
default:c=f
goto a
case 11,15,16,17,18,19,21:goto C
case 12,13,14:goto E
}
G:e=0
goto c
H:S= *_i32(a,uint32(b)+24)
T=Fn15826(m,S)
a=m.M
g=T
goto h
I:v=128
V=int32(*_u8(a,uint32(b)+50))
if V&v!=0{goto J
}
w=64
K:x=w
goto z
y:u= *_i32(a,uint32(j)+32)
if u!=0{j=u
goto x
}
goto I
J:w=v
goto K
A:e=0
goto c
B:aa=int32(*_u16(a,uint32(b)+50))
E=aa
goto m
k:aj= *_i32(a,uint32(b))
G=aj
n=e
goto r
j:return 0
s:if int32(1)<<(uint(o)%32)&1050622!=0{goto i
}
H= *_i32(a,uint32(b)+24)
if H!=0{goto t
}
h=n
goto b
}
func Fn15827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,aL,aM,aN,b,I,aO,aP,aQ,j,e,J,aR,aS,K,q int32
var L,N,aT,O,aU,P,Q,aV,aW,aX,aY,R,r,S,T,U int32
var s,V,W,k,aZ,X,a0,a1,Y,a2,d,f,a3,a4,a5,a6 int32
var a7,Z,g,a8,a9,aa,ba,t,u,bb,bc,ab,bd,v,be,ac int32
var bf,ad,bg,bh,bi,bj,bk,ae,af,bl,bm,bn,bo,bp,bq,ag int32
var br,bs,bt,ah,h,bu,bv,ai,bw,w,x,bx,by,aj,bz,y int32
var bA,bB,ak,bC,bD,bE,bF,bG,bH,bI,al,am,an,z,bJ,bK int32
var ao,bL,ap,bM,bN,bO,bP,bQ,l,bR,aq,A,bS,bT,ar,bU int32
var as,bV,bW,bX,bY,bZ,b0,at,au,B,b1,b2,av,C,aw,D int32
var b3,b4,ax,b5,n,E,b6,b7,b8,b9,ca,cb,ay,cc,F,i int32
var az,cd,ce,cf,cg,ch,ci,G,aA,aB,aC,aD,aE,H,aF,cj int32
var aG,o,ck,cl,aH,cm,cn,co,cp,cq,aI,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,aJ,cA,cB,aK,cC,cD,c,cE int32
_,_,_,_,_,_,_,_,_,_,_,_=bb,bx,bJ,bN,bS,bW,b1,b3,b7,ch,co,cr
p=0
aL=m.G0
aM=m.G4
if aL-aM<65536{goto q
}
aN=m.G0
m.G0=aN-32
if l1==0{goto r
}
b=l1
s:I= *_i32(a,uint32(b))
switch I+1{case 0:goto t
case 1:goto u
case 2,3,6,7,8,9,10,20:goto v
case 4:goto w
case 5:goto x
case 11,12,13,14,19:goto y
case 15:goto z
case 16:goto A
case 17:goto B
case 18:goto C
case 21:goto D
default:o=p
}
e:c=o
b:cE=m.G0
m.G0=cE+32
return c
q:base.Wasm_trap_unreachable()
for{}
r:c= -1
goto b
j:cC=Fn15815(m,l0,b)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(l0)+136)=aK
c=cC
goto b
v:aJ=0
cA= *_i32(a,uint32(I<<2)+uint32(_consts[112]))
Fn15809(m,l0,aJ,1,9738426,cA,aJ)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
c=0
goto b
u:cw= *_i32(a,uint32(l0)+136)
cx= *_i32(a,uint32(l0)+140)
cy=Fn15775(m,cw,cx,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(l0)+140)=cy
c=0
goto b
w:ck= *_i32(a,uint32(l0)+136)
cl= *_i32(a,uint32(l0)+140)
aH=Fn15775(m,ck,cl,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(l0)+140)=aH
cn= *_i32(a,uint32(b)+24)
co=Fn15827(m,l0,cn)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(l0)+136)
aI= *_i32(a,uint32(l0)+140)
cr=Fn15769(m,cq,aI,aI,8450980)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(l0)+136)
cu=Fn15775(m,ct,aH,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(l0)+140)=cu
c=0
goto b
y:aE= *_i32(a,uint32(b)+24)
if aE==0{goto E
}
H=aE
F:aF=Fn15827(m,l0,H)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if aF!=0{o=aF
goto e
}
aG= *_i32(a,uint32(H)+32)
if aG!=0{H=aG
goto F
}
c=0
goto b
C:ay= *_i32(a,uint32(b)+24)
if ay!=0{goto G
}
aB=p
H:aC=aB
aD=0
I: *_i32(a,uint32(l0)+140)=aC
c=aD
goto b
B:at= *_i32(a,uint32(b)+24)
if at==0{goto J
}
B=at
K:b1=Fn15827(m,l0,B)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
av= *_i32(a,uint32(B)+32)
if av!=0{B=av
goto K
}
C= *_i32(a,uint32(l0)+140)
aw= *_i32(a,uint32(b)+24)
if aw==0{n=C
E=C
goto k
}
D=aw
L:b3=Fn15827(m,l0,D)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ax= *_i32(a,uint32(D)+32)
if ax!=0{D=ax
goto L
}
b5= *_i32(a,uint32(l0)+140)
n=C
E=b5
k:b6= *_i32(a,uint32(l0)+136)
b7=Fn15775(m,b6,E,n)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(l0)+136)
ca=Fn15775(m,b9,n,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(l0)+140)=ca
c=0
goto b
A:bP= *_i32(a,uint32(l0)+136)
bQ= *_i32(a,uint32(l0)+140)
l=Fn15775(m,bP,bQ,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l0)+140)=l
aq= *_i32(a,uint32(b)+24)
if aq!=0{goto M
}
as=l
N:bV= *_i32(a,uint32(l0)+136)
bW=Fn15775(m,bV,as,l)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l0)+136)
bZ=Fn15775(m,bY,l,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(l0)+140)=bZ
c=0
goto b
z:am= *_i32(a,uint32(l0)+140)
an= *_i32(a,uint32(b)+24)
if an!=0{goto O
}
ap=am
P:bM= *_i32(a,uint32(l0)+136)
bN=Fn15775(m,bM,am,ap)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
c=0
goto b
Q:c= -1
goto b
t:al= *_i32(a,uint32(b)+24)
if al!=0{b=al
goto s
}
goto Q
x:ae= *_i32(a,uint32(l0)+136)
if ae==0{goto l
}
af= *_i32(a,uint32(b)+8)
if af==0{goto l
}
bl= *_i32(a,uint32(l0)+140)
bm= *_i32(a,uint32(b)+12)
bn=Fn15772(m,ae,bl,0,af,bm,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l0)+140)=bn
l:bp=int32(*_u8(a,uint32(b)+50))
if bp&64==0{goto R
}
ag= *_i32(a,uint32(l0)+136)
br=int32(*_u16(a,uint32(b)+48))
if br==65511{aK=ag
goto j
}
bs=65511
*_u16(a,uint32(b)+48)=uint16(bs)
bt= *_i32(a,uint32(l0)+140)
ah= *_i32(a,uint32(b)+24)
h=Fn15761(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0)+136)=h
if h==0{o= -1
goto e
}
if h!=0{goto S
}
T:ai= *_i32(a,uint32(l0)+136)
if ai==0{goto U
}
bw= *_i32(a,uint32(ai)+20)
w=bw
V: *_i32(a,uint32(l0)+140)=w
if ah!=0{goto W
}
y=w
X:bA= *_i32(a,uint32(l0)+136)
if bA==0{goto m
}
if y==0{goto m
}
*_i32(a,uint32(y))=2
m:bB= *_i32(a,uint32(l0)+136)
ak=Fn15779(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+52)=ak
bD=Fn15756(m,ak)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{goto Y
}
Z:bH= *_i32(a,uint32(l0)+136)
Fn15765(m,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(l0)+136)=ag
*_i32(a,uint32(l0)+140)=bt
c=0
goto b
D:aO=m.G0
aP=m.G4
if aO-aP<65536{goto aa
}
aQ=m.G0
m.G0=aQ-32
j= -1
if b==0{d=j
goto c
}
e=int32(*_u16(a,uint32(b)+50))
J= *_i32(a,uint32(b))
if J!=4{goto ab
}
if e&192!=0{goto f
}
K= *_i32(a,uint32(b)+24)
if K==0{goto f
}
q=K
ac:L=Fn15826(m,q)
a=m.M
if L==1{goto ad
}
if L!=0{goto f
}
aT=int32(*_u16(a,uint32(b)+50))
Q=aT&-193|128
ae: *_u16(a,uint32(b)+50)=uint16(Q)
f:aV= *_i32(a,uint32(b)+40)
if aV!=0{goto af
}
aW= *_i32(a,uint32(b)+8)
f=base.B2i32(aW!=0)
d:a3=m.G0
m.G0=a3+32
if f!=1{goto ag
}
a4=int32(*_u16(a,uint32(b)+48))
if a4==65511{goto ah
}
a5=65511
*_u16(a,uint32(b)+48)=uint16(a5)
a6= *_i32(a,uint32(l0)+140)
a7= *_i32(a,uint32(l0)+136)
Z= *_i32(a,uint32(b)+24)
g=Fn15761(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l0)+136)=g
if g==0{o= -1
goto e
}
if g!=0{goto ai
}
aj:aa= *_i32(a,uint32(l0)+136)
if aa==0{goto ak
}
ba= *_i32(a,uint32(aa)+20)
t=ba
al: *_i32(a,uint32(l0)+140)=t
if Z!=0{goto am
}
v=t
an:be= *_i32(a,uint32(l0)+136)
if be==0{goto n
}
if v==0{goto n
}
*_i32(a,uint32(v))=2
n:ac= *_i32(a,uint32(l0)+136)
if ac!=0{goto ao
}
ad= -1
ap:if ad!=0{goto aq
}
ar:bj= *_i32(a,uint32(l0)+136)
Fn15765(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l0)+136)=a7
*_i32(a,uint32(l0)+140)=a6
c=0
goto b
aa:base.Wasm_trap_unreachable()
for{}
c:f=d
goto d
g:d=1
goto c
o:a2=Y|64
*_u16(a,uint32(b)+50)=uint16(a2)
goto g
h:a1=int32(*_u16(a,uint32(b)+50))
Y=a1
goto o
p:a0=X|128
*_u16(a,uint32(b)+50)=uint16(a0)
f=0
goto d
i:switch k{case 0:goto as
case 1:goto h
default:d=k
goto c
}
at:U= *_i32(a,uint32(b)+24)
if U==0{d=j
goto c
}
s=U
au:V=Fn15826(m,s)
a=m.M
if V!=1{k=V
goto i
}
W= *_i32(a,uint32(s)+32)
if W!=0{s=W
goto au
}
goto h
av:aX=int32(*_u16(a,uint32(b)+48))
if aX==65516{goto g
}
aY=65516
*_u16(a,uint32(b)+48)=uint16(aY)
R= *_i32(a,uint32(b)+24)
if R==0{d=j
goto c
}
r=R
aw:S=Fn15826(m,r)
a=m.M
if S!=1{k=S
goto i
}
T= *_i32(a,uint32(r)+32)
if T!=0{r=T
goto aw
}
goto h
ab:if e&64!=0{goto g
}
if e&128!=0{goto ax
}
switch J+1{case 0:goto ay
case 1,4:Y=e
goto o
case 2,3,6,7,8,9,10,20:X=e
goto p
default:d=j
goto c
case 11,15,16,17,18,19,21:goto at
case 12,13,14:goto av
}
ax:f=0
goto d
ay:aR= *_i32(a,uint32(b)+24)
aS=Fn15826(m,aR)
a=m.M
k=aS
goto i
az:O=128
aU=int32(*_u8(a,uint32(b)+50))
if aU&O!=0{goto aA
}
P=64
aB:Q=P
goto ae
ad:N= *_i32(a,uint32(q)+32)
if N!=0{q=N
goto ac
}
goto az
aA:P=O
goto aB
af:f=0
goto d
as:aZ=int32(*_u16(a,uint32(b)+50))
X=aZ
goto p
ag:c=0
goto b
ah:c=0
goto b
a:return 0
ai:a9= *_i32(a,uint32(g)+80)
*_i32(a,uint32(g)+80)=a9|1
goto aj
ak:t=0
goto al
am:u=Z
aC:bb=Fn15827(m,l0,u)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ab= *_i32(a,uint32(u)+32)
if ab!=0{u=ab
goto aC
}
bd= *_i32(a,uint32(l0)+140)
v=bd
goto an
ao:bf=Fn15760(m,ac)
a=m.M
ad=bf
goto ap
aq:bg= *_i32(a,uint32(l0)+136)
bh=Fn15779(m,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+52)=bh
goto ar
R:bq= *_i32(a,uint32(l0)+136)
aK=bq
goto j
S:bv= *_i32(a,uint32(h)+80)
*_i32(a,uint32(h)+80)=bv|1
goto T
U:w=0
goto V
W:x=ah
aD:bx=Fn15827(m,l0,x)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
aj= *_i32(a,uint32(x)+32)
if aj!=0{x=aj
goto aD
}
bz= *_i32(a,uint32(l0)+140)
y=bz
goto X
Y:bF= *_i32(a,uint32(b)+52)
Fn15766(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(b)+52)=0
goto Z
O:z=an
aE:bJ=Fn15827(m,l0,z)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ao= *_i32(a,uint32(z)+32)
if ao!=0{z=ao
goto aE
}
bL= *_i32(a,uint32(l0)+140)
ap=bL
goto P
M:A=aq
aF:bS=Fn15827(m,l0,A)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
ar= *_i32(a,uint32(A)+32)
if ar!=0{A=ar
goto aF
}
bU= *_i32(a,uint32(l0)+140)
as=bU
goto N
J:au= *_i32(a,uint32(l0)+140)
n=au
E=au
goto k
G:cc= *_i32(a,uint32(l0)+140)
F=ay
i=p
aG: *_i32(a,uint32(l0)+140)=cc
az=Fn15827(m,l0,F)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if az!=0{aC=i
aD=az
goto I
}
if i==0{goto aH
}
cf= *_i32(a,uint32(l0)+136)
cg= *_i32(a,uint32(l0)+140)
ch=Fn15775(m,cf,cg,i)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
G=i
aI:aA= *_i32(a,uint32(F)+32)
if aA!=0{F=aA
i=G
goto aG
}
aB=G
goto H
aH:ce= *_i32(a,uint32(l0)+140)
G=ce
goto aI
E:c=0
goto b
}
func Fn17658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,eQ,p,eR,ac,ad,ae,eS,cj,eT,af,y,ck,cl,cm,ag int32
var cn,co,ah,ai,cp,cq,aj,ak,cr,al,am,cs,an,ao,ct,cu int32
var cv,cw,cx,cy,cz,cA,eU,ap,cB,cC,aq,cD,ar,as,cE,at int32
var au,cF,av,aw,cG,cH,z,eV,eW,eX,eY,eZ,e0,A,e1,B int32
var e2,c,e3,e,e4,e5,f,e6,e7,e8,cI,ax,e9,ay,az,C int32
var cJ,aA,q,D,E,r,aB,cK,cL,h,fa,F,cM,fb,fc,aC int32
var fd,fe,ff,cN,fg,fh,fi,aD,aE,aF,fj,cO,fk,aG,G,cP int32
var cQ,cR,aH,cS,cT,aI,aJ,cU,cV,aK,aL,cW,aM,aN,cX,aO int32
var aP,cY,cZ,c0,c1,c2,c3,c4,c5,fl,aQ,c6,c7,aR,c8,aS int32
var aT,c9,aU,aV,da,aW,aX,db,dc,aY,aZ,a0,a1,fm,dd,fn int32
var a2,H,de,df,dg,a3,dh,di,a4,a5,dj,dk,a6,a7,dl,a8 int32
var a9,dm,ba,bb,dn,do,dp,dq,dr,ds,dt,du,fo,bc,dv,dw int32
var bd,dx,be,bf,dy,bg,bh,dz,bi,bj,dA,dB,bk,b,fp,fq int32
var dC,bl,dD,fr,fs,bm,dE,ft,fu,dF,fv,dG,dH,bn,fw,g int32
var I,i,j,s,d,J,K,L,N,t,O,dI,dJ,dK,fx,dL int32
var bo,bp,bq,dM,dN,dO,br,bs,dP,bt,dQ,dR,fy,fz,bu,dS int32
var dT,dU,dV,dW,bv,dX,fA,dY,dZ,u,fB,fC,k,bw,v,bx int32
var by,bz,bA,w,x,bB,d0,l,d1,bC,fD,d2,fE,bD,fF,d3 int32
var fG,P,d4,fH,fI,d5,fJ,fK,bE,d6,Q,d7,fL,fM,d8,fN int32
var fO,bF,bG,bH,d9,ea,R,eb,ec,bI,ed,bJ,bK,ee,bL,bM int32
var ef,bN,bO,eg,eh,ei,fP,ej,bP,fQ,S,ek,T,bQ,bR,el int32
var em,fR,fS,bS,bT,bU,en,fT,fU,bV,fV,fW,eo,ep,eq,fX int32
var er,bW,fY,U,es,V,bX,bY,et,eu,fZ,f0,bZ,b0,b1,ev int32
var f1,f2,b2,f3,f4,ew,ex,W,f5,X,b3,f6,ey,b4,ez,f7 int32
var f8,eA,f9,eB,b5,ga,Y,eC,Z,b6,b7,eD,eE,gb,gc,b8 int32
var b9,ca,eF,gd,ge,cb,gf,gg,eG,eH,gh,gi,n,eI,gj,eJ int32
var cc,gk,aa,eK,ab,cd,ce,eL,eM,gl,gm,cf,cg,ch,eN,gn int32
var gp,ci,gq,gr,eO,eP int32
_=fv
o=0
Fn17286(m,l3)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
p=Fn17288(m,l3)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if p==0{n=o
goto c
}
ac=0
ad= *_i32(a,uint32(l2)+4)
ae=ad-1
eS=int32(*_u8(a,uint32(l2)+16))
if eS&4!=0{goto A
}
if ad==0{goto B
}
eU= *_i32(a,uint32(l2))
ap= *_i32(a,uint32(eU+ae<<2))
cB=0
cC=16
aq=int32(uint32(ap)>>(uint(cC)%32))
if aq!=0{goto C
}
cD=cB
D:if aq!=0{goto E
}
ar=ap
F:as=int32(uint32(ar)>>8)
if as!=0{goto G
}
cE=0
H:if as!=0{goto I
}
at=ar
J:au=int32(uint32(at)>>4)
if au!=0{goto K
}
cF=0
L:if au!=0{goto M
}
av=at
N:aw=int32(uint32(av)>>2)
if aw!=0{goto O
}
cG=0
P:if aw!=0{goto Q
}
cH=av
R:z=ae<<5|base.B2i32(ap!=cB)|cD|cE|cF|cG+base.B2i32(1<uint32(cH))
e:if z<2{n=o
goto c
}
S:eV=Fn17648(m,p,z-1,-1,0,l3)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV==0{n=o
goto c
}
eX= *_i32(a,uint32(p)+4)
if eX==0{goto S
}
eY=Fn17657(m,l0,l1,p,l2,l3)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if eY==0{n=o
goto c
}
Fn17286(m,l3)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
A=Fn17288(m,l3)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
B=Fn17288(m,l3)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
c=Fn17288(m,l3)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e=Fn17288(m,l3)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if e==0{goto b
}
e5=m.G0
f=e5-32
m.G0=f
e6= *_i32(a,uint32(l2)+4)
if e6<=0{goto T
}
e7= *_i32(a,uint32(l2))
e8= *_i32(a,uint32(e7))
cI=e8&1
U:if cI==0{goto d
}
ax= *_i32(a,uint32(l2)+4)
if ax<=0{goto V
}
e9= *_i32(a,uint32(l2))
ay=0
az=ax
C=ax<<5
W:cJ=az-1
aA= *_i32(a,uint32(e9+cJ<<2))
if aA!=0{goto X
}
h=ay
Y:if 1<az{ay=h
az=cJ
C=C-32
goto W
}
if h<=0{F=h
goto f
}
fa= *_i32(a,uint32(f))
if 661<fa{goto d
}
if 5<uint32(h){goto d
}
F=h
f:cM= -1
*_i32(a,uint32(f+F<<2))=cM
if F!=cM{goto Z
}
d:Fn17928(m)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
Fn17929(m,9127058,389,9000563)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
aC=0
Fn17930(m,3,106,aC,aC)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
cN=aC
aa:m.G0=f+32
if cN==0{goto b
}
fg= *_i32(a,uint32(c)+4)
if fg==0{goto b
}
fh=Fn17312(m,e,l2)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if fh==0{goto b
}
aD=0
aE= *_i32(a,uint32(c)+4)
aF=aE-1
fj=int32(*_u8(a,uint32(c)+16))
if fj&4!=0{goto ab
}
if aE==0{goto ac
}
fl= *_i32(a,uint32(c))
aQ= *_i32(a,uint32(fl+aF<<2))
c6=0
c7=16
aR=int32(uint32(aQ)>>(uint(c7)%32))
if aR!=0{goto ad
}
c8=c6
ae:if aR!=0{goto af
}
aS=aQ
ag:aT=int32(uint32(aS)>>8)
if aT!=0{goto ah
}
c9=0
ai:if aT!=0{goto aj
}
aU=aS
ak:aV=int32(uint32(aU)>>4)
if aV!=0{goto al
}
da=0
am:if aV!=0{goto an
}
aW=aU
ao:aX=int32(uint32(aW)>>2)
if aX!=0{goto ap
}
db=0
aq:if aX!=0{goto ar
}
dc=aW
as:aY=aF<<5|base.B2i32(aQ!=c6)|c8|c9|da|db+base.B2i32(1<uint32(dc))
g:aZ=0
a0= *_i32(a,uint32(e)+4)
a1=a0-1
fm=int32(*_u8(a,uint32(e)+16))
if fm&4!=0{goto at
}
if a0==0{goto au
}
fo= *_i32(a,uint32(e))
bc= *_i32(a,uint32(fo+a1<<2))
dv=0
dw=16
bd=int32(uint32(bc)>>(uint(dw)%32))
if bd!=0{goto av
}
dx=dv
aw:if bd!=0{goto ax
}
be=bc
ay:bf=int32(uint32(be)>>8)
if bf!=0{goto az
}
dy=0
aA:if bf!=0{goto aB
}
bg=be
aC:bh=int32(uint32(bg)>>4)
if bh!=0{goto aD
}
dz=0
aE:if bh!=0{goto aF
}
bi=bg
aG:bj=int32(uint32(bi)>>2)
if bj!=0{goto aH
}
dA=0
aI:if bj!=0{goto aJ
}
dB=bi
aK:bk=a1<<5|base.B2i32(bc!=dv)|dx|dy|dz|dA+base.B2i32(1<uint32(dB))
h:b= *_i32(a,uint32(l2)+4)
fp=Fn17313(m,c,b)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if fp==0{goto b
}
dC= *_i32(a,uint32(c))
bl= *_i32(a,uint32(c)+4)
if b<=bl{goto i
}
dD=(b-bl)<<2
if dD==0{goto i
}
base.MemoryFill(m,dC+bl<<2,int32(0),dD)
i: *_i32(a,uint32(c)+4)=b
fr=Fn17313(m,A,b)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if fr==0{goto b
}
bm= *_i32(a,uint32(A))
*_i32(a,uint32(bm))=1
if b<2{goto j
}
dE=b<<2-4
if dE==0{goto j
}
base.MemoryFill(m,bm+4,int32(0),dE)
j: *_i32(a,uint32(A)+4)=b
ft=Fn17313(m,B,b)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if ft==0{goto b
}
dF= *_i32(a,uint32(B))
fv=base.B2i32(b<=0)
if b<=0{goto k
}
dG=b<<2
if dG==0{goto k
}
base.MemoryFill(m,dF,int32(0),dG)
k: *_i32(a,uint32(B)+4)=b
dH=1
bn=b-dH
fw= *_i32(a,uint32(e))
g=dC
I=aY
i=bm
j=bk
s=c
d=A
J=B
K=e
L=dF
N=fw
l:if I==0{goto m
}
t=I
aL:O= *_i32(a,uint32(g))
if O&1==0{goto aM
}
if 32<t{u=t
goto aN
}
dY=O
dZ=t
aO:switch dY{case 0:goto b
case 1:goto aP
default:u=dZ
}
aN:if j<=u{goto aQ
}
fB= *_i32(a,uint32(s))
fC= *_i32(a,uint32(d))
k=N
bw=j
v=L
bx=K
by=J
bz=d
bA=s
w=fC
x=fB
bB=u
aR:if b<=0{goto n
}
if bn==0{goto aS
}
d0=0
l=d0
d1=d0
aT:bC=l+k
fD= *_i32(a,uint32(bC))
d2=l+x
fE= *_i32(a,uint32(d2))
*_i32(a,uint32(bC))=fD^fE
bD=l+v
fF= *_i32(a,uint32(bD))
d3=l+w
fG= *_i32(a,uint32(d3))
*_i32(a,uint32(bD))=fF^fG
P=4
d4=bC+P
fH= *_i32(a,uint32(d4))
fI= *_i32(a,uint32(d2+P))
*_i32(a,uint32(d4))=fH^fI
d5=bD+P
fJ= *_i32(a,uint32(d5))
fK= *_i32(a,uint32(d3+P))
*_i32(a,uint32(d5))=fJ^fK
bE=d1+2
if b&2147483646!=bE{l=l+8
d1=bE
goto aT
}
if b&dH==0{goto n
}
d6=bE
aU:Q=d6<<2
d7=k+Q
fL= *_i32(a,uint32(d7))
fM= *_i32(a,uint32(Q+x))
*_i32(a,uint32(d7))=fL^fM
d8=Q+v
fN= *_i32(a,uint32(d8))
fO= *_i32(a,uint32(Q+w))
*_i32(a,uint32(d8))=fN^fO
n:if j!=u{g=k
I=bw
i=v
j=bB
s=bx
d=by
J=bz
K=bA
L=w
N=x
goto l
}
bF=base.I32_div_s(bw-1,int32(32))
bG=k+bF<<2
bH=bF
d9=(bF^ -1)<<5
aV:ea=d9+32
R= *_i32(a,uint32(bG))
if bH==0{goto aW
}
if R==0{bG=bG-4
bH=bH-1
d9=ea
goto aV
}
aW:eb=0
ec=16
bI=int32(uint32(R)>>(uint(ec)%32))
if bI!=0{goto aX
}
ed=eb
aY:if bI!=0{goto aZ
}
bJ=R
a0:bK=int32(uint32(bJ)>>8)
if bK!=0{goto a1
}
ee=0
a2:if bK!=0{goto a3
}
bL=bJ
a4:bM=int32(uint32(bL)>>4)
if bM!=0{goto a5
}
ef=0
a6:if bM!=0{goto a7
}
bN=bL
a8:bO=int32(uint32(bN)>>2)
if bO!=0{goto a9
}
eg=0
ba:if bO!=0{goto bb
}
eh=bN
bc:g=k
I=base.B2i32(R!=eb)|ed|ee|ef|eg+base.B2i32(1<uint32(eh))-ea
i=v
j=bB
s=bx
d=by
J=bz
K=bA
L=w
N=x
goto l
a:return 0
c:if l3!=0{goto bd
}
o:return n
A:cj= *_i32(a,uint32(l2)+8)
if 0<cj{goto be
}
cz=ac
bf:if ad!=0{goto bg
}
cA=0
bh:z=cA
goto e
be:eT= *_i32(a,uint32(l2))
af=eT
y=ae
ck=ac
cl=cj
cm=ac
bi:if y!=0{goto bj
}
ag= -1
bk:cn=0
co=16
ah= *_i32(a,uint32(af))
ai=int32(uint32(ah)>>(uint(co)%32))
if ai!=0{goto bl
}
cp=cn
bm:cq=0
if ai!=0{goto bn
}
aj=ah
bo:ak=int32(uint32(aj)>>8)
if ak!=0{goto bp
}
cr=cq
bq:if ak!=0{goto br
}
al=aj
bs:am=int32(uint32(al)>>4)
if am!=0{goto bt
}
cs=0
bu:if am!=0{goto bv
}
an=al
bw:ao=int32(uint32(an)>>2)
if ao!=0{goto bx
}
ct=0
by:if ao!=0{goto bz
}
cu=an
bA:if y!=0{goto bB
}
cv=cp|base.B2i32(ah!=cq)|cr|cs|ct+base.B2i32(1<uint32(cu))
bC:cw=(ag^-1)&32+ck+cv
cx=1
cy=cl-cx
if cy!=0{af=af+4
y=y-cx
ck=cw
cl=cy
cm=ag
goto bi
}
cz=cw
goto bf
bj:ag=cm
goto bk
bl:cp=co
goto bm
bn:aj=ai
goto bo
bp:cr=8
goto bq
br:al=ak
goto bs
bt:cs=4
goto bu
bv:an=am
goto bw
bx:ct=2
goto by
bz:cu=ao
goto bA
bB:cv=cn
goto bC
bg:cA=cz
goto bh
B:z=0
goto e
C:cD=cC
goto D
E:ar=aq
goto F
G:cE=8
goto H
I:at=as
goto J
K:cF=4
goto L
M:av=au
goto N
O:cG=2
goto P
Q:cH=aw
goto R
aP:W= *_i32(a,uint32(d)+4)
if 0<W{goto bD
}
ez=W
bE:if ez==0{goto bF
}
bG:f7=Fn17312(m,l0,d)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if l3!=0{goto bH
}
p:if f7==0{n=o
goto c
}
gh=Fn17657(m,l0,l0,p,l2,l3)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
n=base.B2i32(gh!=0)
goto c
b:if l3!=0{goto bI
}
q:if l3!=0{goto bJ
}
r:return 0
Z:fe=Fn17653(m,c,l0,f)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
cN=fe
goto aa
T:cI=0
goto U
V:F=0
goto f
X:q=ay
D= -2147483648
E=32
bK:if D&aA!=0{goto bL
}
r=q
bM:if int32(uint32(D)>>1)&aA!=0{goto bN
}
aB=r
bO:cK=2
cL=E-cK
if cL!=0{q=aB
D=int32(uint32(D)>>(uint(cK)%32))
E=cL
goto bK
}
h=aB
goto Y
bL:if q<=5{goto bP
}
bQ:r=q+1
goto bM
bP: *_i32(a,uint32(f+q<<2))=C+E-33
goto bQ
bN:if r<=5{goto bR
}
bS:aB=r+1
goto bO
bR: *_i32(a,uint32(f+r<<2))=C+E-34
goto bS
ab:cO= *_i32(a,uint32(c)+8)
if 0<cO{goto bT
}
c4=aD
bU:if aE!=0{goto bV
}
c5=0
bW:aY=c5
goto g
bT:fk= *_i32(a,uint32(c))
aG=fk
G=aF
cP=aD
cQ=cO
cR=aD
bX:if G!=0{goto bY
}
aH= -1
bZ:cS=0
cT=16
aI= *_i32(a,uint32(aG))
aJ=int32(uint32(aI)>>(uint(cT)%32))
if aJ!=0{goto b0
}
cU=cS
b1:cV=0
if aJ!=0{goto b2
}
aK=aI
b3:aL=int32(uint32(aK)>>8)
if aL!=0{goto b4
}
cW=cV
b5:if aL!=0{goto b6
}
aM=aK
b7:aN=int32(uint32(aM)>>4)
if aN!=0{goto b8
}
cX=0
b9:if aN!=0{goto ca
}
aO=aM
cb:aP=int32(uint32(aO)>>2)
if aP!=0{goto cc
}
cY=0
cd:if aP!=0{goto ce
}
cZ=aO
cf:if G!=0{goto cg
}
c0=cU|base.B2i32(aI!=cV)|cW|cX|cY+base.B2i32(1<uint32(cZ))
ch:c1=(aH^-1)&32+cP+c0
c2=1
c3=cQ-c2
if c3!=0{aG=aG+4
G=G-c2
cP=c1
cQ=c3
cR=aH
goto bX
}
c4=c1
goto bU
bY:aH=cR
goto bZ
b0:cU=cT
goto b1
b2:aK=aJ
goto b3
b4:cW=8
goto b5
b6:aM=aL
goto b7
b8:cX=4
goto b9
ca:aO=aN
goto cb
cc:cY=2
goto cd
ce:cZ=aP
goto cf
cg:c0=cS
goto ch
bV:c5=c4
goto bW
ac:aY=0
goto g
ad:c8=c7
goto ae
af:aS=aR
goto ag
ah:c9=8
goto ai
aj:aU=aT
goto ak
al:da=4
goto am
an:aW=aV
goto ao
ap:db=2
goto aq
ar:dc=aX
goto as
at:dd= *_i32(a,uint32(e)+8)
if 0<dd{goto ci
}
dt=aZ
cj:if a0!=0{goto ck
}
du=0
cl:bk=du
goto h
ci:fn= *_i32(a,uint32(e))
a2=fn
H=a1
de=aZ
df=dd
dg=aZ
cm:if H!=0{goto cn
}
a3= -1
co:dh=0
di=16
a4= *_i32(a,uint32(a2))
a5=int32(uint32(a4)>>(uint(di)%32))
if a5!=0{goto cp
}
dj=dh
cq:dk=0
if a5!=0{goto cr
}
a6=a4
cs:a7=int32(uint32(a6)>>8)
if a7!=0{goto ct
}
dl=dk
cu:if a7!=0{goto cv
}
a8=a6
cw:a9=int32(uint32(a8)>>4)
if a9!=0{goto cx
}
dm=0
cy:if a9!=0{goto cz
}
ba=a8
cA:bb=int32(uint32(ba)>>2)
if bb!=0{goto cB
}
dn=0
cC:if bb!=0{goto cD
}
do=ba
cE:if H!=0{goto cF
}
dp=dj|base.B2i32(a4!=dk)|dl|dm|dn+base.B2i32(1<uint32(do))
cG:dq=(a3^-1)&32+de+dp
dr=1
ds=df-dr
if ds!=0{a2=a2+4
H=H-dr
de=dq
df=ds
dg=a3
goto cm
}
dt=dq
goto cj
cn:a3=dg
goto co
cp:dj=di
goto cq
cr:a6=a5
goto cs
ct:dl=8
goto cu
cv:a8=a7
goto cw
cx:dm=4
goto cy
cz:ba=a9
goto cA
cB:dn=2
goto cC
cD:do=bb
goto cE
cF:dp=dh
goto cG
ck:du=dt
goto cl
au:bk=0
goto h
av:dx=dw
goto aw
ax:be=bd
goto ay
az:dy=8
goto aA
aB:bg=bf
goto aC
aD:dz=4
goto aE
aF:bi=bh
goto aG
aH:dA=2
goto aI
aJ:dB=bj
goto aK
m:fA= *_i32(a,uint32(g))
dY=fA
dZ=0
goto aO
aM:dI= *_i32(a,uint32(i))
dJ=0-dI&1
dK= *_i32(a,uint32(l2))
fx= *_i32(a,uint32(dK))
dL=dJ&fx^dI
if 2<=b{goto cH
}
dT=O
dU=dL
dV=0
cI:dW=dV<<2
bv=1
*_i32(a,uint32(g+dW))=int32(uint32(dT)>>(uint(bv)%32))
*_i32(a,uint32(dW+i))=int32(uint32(dU)>>(uint(bv)%32))
dX=t-bv
if dX!=0{t=dX
goto aL
}
goto m
cH:bo=g
bp=dK+4
bq=i
dM=O
dN=dL
dO=bn
cJ:br=1
bs=4
dP=bo+bs
bt= *_i32(a,uint32(dP))
dQ=31
*_i32(a,uint32(bo))=int32(uint32(dM)>>(uint(br)%32))|bt<<(uint(dQ)%32)
dR=bq+bs
fy= *_i32(a,uint32(dR))
fz= *_i32(a,uint32(bp))
bu=fy^fz&dJ
*_i32(a,uint32(bq))=bu<<(uint(dQ)%32)|int32(uint32(dN)>>(uint(br)%32))
dS=dO-br
if dS!=0{bo=dP
bp=bp+bs
bq=dR
dM=bt
dN=bu
dO=dS
goto cJ
}
dT=bt
dU=bu
dV=bn
goto cI
aQ:k=g
bw=u
v=i
bx=s
by=d
bz=J
bA=K
w=L
x=N
bB=j
goto aR
aS:d6=0
goto aU
aX:ed=ec
goto aY
aZ:bJ=bI
goto a0
a1:ee=8
goto a2
a3:bL=bK
goto a4
a5:ef=4
goto a6
a7:bN=bM
goto a8
a9:eg=2
goto ba
bb:eh=bO
goto bc
bI:ei= *_i32(a,uint32(l3)+36)
if ei!=0{goto cK
}
fP= *_i32(a,uint32(l3)+24)
ej=fP-1
*_i32(a,uint32(l3)+24)=ej
bP= *_i32(a,uint32(l3)+32)
fQ= *_i32(a,uint32(l3)+20)
S= *_i32(a,uint32(fQ+ej<<2))
if uint32(bP)<=uint32(S){goto s
}
ek= *_i32(a,uint32(l3)+12)
T=bP-S
*_i32(a,uint32(l3)+12)=ek-T
bQ=1
bR=(ek-bQ)&15
if T&bQ==0{bS=T
bT=bR
goto t
}
el=1
em=T-el
if bR!=0{bS=em
bT=bR-el
goto t
}
fR= *_i32(a,uint32(l3)+4)
fS= *_i32(a,uint32(fR)+320)
*_i32(a,uint32(l3)+4)=fS
bS=em
bT=15
t:if bP==S+bQ{goto s
}
bU=bT
en=bS
cL:if bU==0{goto cM
}
bV=bU-1
cN:if bV!=0{goto cO
}
fV= *_i32(a,uint32(l3)+4)
fW= *_i32(a,uint32(fV)+320)
*_i32(a,uint32(l3)+4)=fW
eo=15
cP:ep=en-2
if ep!=0{bU=eo
en=ep
goto cL
}
s: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=S
goto q
cK: *_i32(a,uint32(l3)+36)=ei-1
goto q
cM:fT= *_i32(a,uint32(l3)+4)
fU= *_i32(a,uint32(fT)+320)
*_i32(a,uint32(l3)+4)=fU
bV=15
goto cN
cO:eo=bV-1
goto cP
bJ:eq= *_i32(a,uint32(l3)+36)
if eq!=0{goto cQ
}
fX= *_i32(a,uint32(l3)+24)
er=fX-1
*_i32(a,uint32(l3)+24)=er
bW= *_i32(a,uint32(l3)+32)
fY= *_i32(a,uint32(l3)+20)
U= *_i32(a,uint32(fY+er<<2))
if uint32(bW)<=uint32(U){goto u
}
es= *_i32(a,uint32(l3)+12)
V=bW-U
*_i32(a,uint32(l3)+12)=es-V
bX=1
bY=(es-bX)&15
if V&bX==0{bZ=V
b0=bY
goto v
}
et=1
eu=V-et
if bY!=0{bZ=eu
b0=bY-et
goto v
}
fZ= *_i32(a,uint32(l3)+4)
f0= *_i32(a,uint32(fZ)+320)
*_i32(a,uint32(l3)+4)=f0
bZ=eu
b0=15
v:if bW==U+bX{goto u
}
b1=b0
ev=bZ
cR:if b1==0{goto cS
}
b2=b1-1
cT:if b2!=0{goto cU
}
f3= *_i32(a,uint32(l3)+4)
f4= *_i32(a,uint32(f3)+320)
*_i32(a,uint32(l3)+4)=f4
ew=15
cV:ex=ev-2
if ex!=0{b1=ew
ev=ex
goto cR
}
u: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=U
goto r
cQ: *_i32(a,uint32(l3)+36)=eq-1
goto r
cS:f1= *_i32(a,uint32(l3)+4)
f2= *_i32(a,uint32(f1)+320)
*_i32(a,uint32(l3)+4)=f2
b2=15
goto cT
cU:ew=b2-1
goto cV
bD:f5= *_i32(a,uint32(d))
X=W
b3=f5+W<<2-4
cW:f6= *_i32(a,uint32(b3))
if f6!=0{b4=X
goto cX
}
ey=1
if ey<X{X=X-ey
b3=b3-4
goto cW
}
b4=0
cX: *_i32(a,uint32(d)+4)=b4
ez=b4
goto bE
bF: *_i32(a,uint32(d)+12)=0
goto bG
bH:eA= *_i32(a,uint32(l3)+36)
if eA!=0{goto cY
}
f9= *_i32(a,uint32(l3)+24)
eB=f9-1
*_i32(a,uint32(l3)+24)=eB
b5= *_i32(a,uint32(l3)+32)
ga= *_i32(a,uint32(l3)+20)
Y= *_i32(a,uint32(ga+eB<<2))
if uint32(b5)<=uint32(Y){goto w
}
eC= *_i32(a,uint32(l3)+12)
Z=b5-Y
*_i32(a,uint32(l3)+12)=eC-Z
b6=1
b7=(eC-b6)&15
if Z&b6==0{b8=Z
b9=b7
goto x
}
eD=1
eE=Z-eD
if b7!=0{b8=eE
b9=b7-eD
goto x
}
gb= *_i32(a,uint32(l3)+4)
gc= *_i32(a,uint32(gb)+320)
*_i32(a,uint32(l3)+4)=gc
b8=eE
b9=15
x:if b5==Y+b6{goto w
}
ca=b9
eF=b8
cZ:if ca==0{goto c0
}
cb=ca-1
c1:if cb!=0{goto c2
}
gf= *_i32(a,uint32(l3)+4)
gg= *_i32(a,uint32(gf)+320)
*_i32(a,uint32(l3)+4)=gg
eG=15
c3:eH=eF-2
if eH!=0{ca=eG
eF=eH
goto cZ
}
w: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=Y
goto p
cY: *_i32(a,uint32(l3)+36)=eA-1
goto p
c0:gd= *_i32(a,uint32(l3)+4)
ge= *_i32(a,uint32(gd)+320)
*_i32(a,uint32(l3)+4)=ge
cb=15
goto c1
c2:eG=cb-1
goto c3
bd:eI= *_i32(a,uint32(l3)+36)
if eI!=0{goto c4
}
gj= *_i32(a,uint32(l3)+24)
eJ=gj-1
*_i32(a,uint32(l3)+24)=eJ
cc= *_i32(a,uint32(l3)+32)
gk= *_i32(a,uint32(l3)+20)
aa= *_i32(a,uint32(gk+eJ<<2))
if uint32(cc)<=uint32(aa){goto y
}
eK= *_i32(a,uint32(l3)+12)
ab=cc-aa
*_i32(a,uint32(l3)+12)=eK-ab
cd=1
ce=(eK-cd)&15
if ab&cd==0{cf=ab
cg=ce
goto z
}
eL=1
eM=ab-eL
if ce!=0{cf=eM
cg=ce-eL
goto z
}
gl= *_i32(a,uint32(l3)+4)
gm= *_i32(a,uint32(gl)+320)
*_i32(a,uint32(l3)+4)=gm
cf=eM
cg=15
z:if cc==aa+cd{goto y
}
ch=cg
eN=cf
c5:if ch==0{goto c6
}
ci=ch-1
c7:if ci!=0{goto c8
}
gq= *_i32(a,uint32(l3)+4)
gr= *_i32(a,uint32(gq)+320)
*_i32(a,uint32(l3)+4)=gr
eO=15
c9:eP=eN-2
if eP!=0{ch=eO
eN=eP
goto c5
}
y: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=aa
goto o
c4: *_i32(a,uint32(l3)+36)=eI-1
goto o
c6:gn= *_i32(a,uint32(l3)+4)
gp= *_i32(a,uint32(gn)+320)
*_i32(a,uint32(l3)+4)=gp
ci=15
goto c7
c8:eO=ci-1
goto c9
}
func Fn17988(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,D,d,E,b,F,G,H,n,I,J,K,L,N,O int32
var p,P,q,Q,R,e,c,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,r,aE,aF int32
var aG,f,g,h,aH,i,aI,j,aJ,o,aK,s,aL,t,aM,aN int32
var u,aO,aP,aQ,k,v,w,aR,aS,aT,aU,aV,aW,x,aX,aY int32
var y,z,aZ,a0,a1,a2,a3,l int32
var a4,a5,a6,a7,a8,a9,A,ba,bb int64
B=m.G0
C=m.G4
if B-C<65536{goto j
}
D=m.G0
d=D-160
m.G0=d
E= *_i32(a,uint32(l1)+8)
b=Fn18827(m,112,9121063,758)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if b==0{goto k
}
*_i32(a,uint32(b))=0
*_i32(a,uint32(b)+40)=1
J=Fn18059(m,l2,l0,11325,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto l
}
m:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9121063,848,8775690)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
p=0
Fn17930(m,6,786691,p,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d:aY= *_i32(a,uint32(b)+16)
if aY!=0{goto h
}
y= *_i32(a,uint32(b)+40)
z=1
*_i32(a,uint32(b)+40)=y-z
if z<y{goto h
}
aZ= *_i32(a,uint32(b)+28)
Fn18829(m,aZ,9121063,1011)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(b)+36)
Fn18963(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn18829(m,b,9121063,1014)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
h:l=0
e:m.G0=d+160
return l
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9121063,840,8775690)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=0
Fn17930(m,6,524294,n,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l=n
goto e
n: *_i32(a,uint32(b)+24)=l0
q=Fn18744(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+28)=q
if q==0{goto d
}
R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+32)=R
e=0
c=E
c:S= *_i32(a,uint32(c))
switch S{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8:goto w
case 9:goto x
case 10:goto y
case 11:goto z
case 12:goto A
case 13:goto B
case 14:goto C
case 15:goto D
case 16:goto E
case 17:goto F
default:}
b:c=c+8
goto c
l:L= *_i32(a,uint32(b))
if L!= -1{goto n
}
goto m
o:switch e{case 0:goto G
default:case 5,6:goto i
}
H:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9121063,952,8775690)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
r=0
Fn17930(m,6,193,r,r)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto d
F:az= *_i32(a,uint32(b)+108)
if az!=0{goto b
}
aA= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+108)=aA
goto b
E:ax= *_i32(a,uint32(b)+104)
if ax!=0{goto b
}
ay= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+104)=ay
c=c+8
goto c
D:av= *_i32(a,uint32(b)+72)
if av!=0{goto b
}
aw= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+72)=aw
c=c+8
goto c
B:at= *_i32(a,uint32(b)+100)
if at!=0{goto b
}
au= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+100)=au
c=c+8
goto c
A:ar= *_i32(a,uint32(b)+96)
if ar!=0{goto b
}
as= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+96)=as
c=c+8
goto c
z:ap= *_i32(a,uint32(b)+92)
if ap!=0{goto b
}
aq= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+92)=aq
c=c+8
goto c
y:an= *_i32(a,uint32(b)+88)
if an!=0{goto b
}
ao= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+88)=ao
c=c+8
goto c
x:al= *_i32(a,uint32(b)+84)
if al!=0{goto b
}
am= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+84)=am
c=c+8
goto c
w:aj= *_i32(a,uint32(b)+80)
if aj!=0{goto b
}
ak= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+80)=ak
c=c+8
goto c
v:ah= *_i32(a,uint32(b)+76)
if ah!=0{goto b
}
ai= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+76)=ai
c=c+8
goto c
u:af= *_i32(a,uint32(b)+68)
if af!=0{goto b
}
ag= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+68)=ag
e=e+1
c=c+8
goto c
t:ad= *_i32(a,uint32(b)+64)
if ad!=0{goto b
}
ae= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+64)=ae
c=c+8
goto c
C:ab= *_i32(a,uint32(b)+60)
if ab!=0{goto b
}
ac= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+60)=ac
e=e+1
c=c+8
goto c
s:Z= *_i32(a,uint32(b)+56)
if Z!=0{goto b
}
aa= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+56)=aa
e=e+1
c=c+8
goto c
r:X= *_i32(a,uint32(b)+52)
if X!=0{goto b
}
Y= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+52)=Y
e=e+1
c=c+8
goto c
q:V= *_i32(a,uint32(b)+48)
if V!=0{goto b
}
W= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+48)=W
e=e+1
c=c+8
goto c
p:T= *_i32(a,uint32(b)+44)
if T!=0{goto b
}
U= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=U
e=e+1
c=c+8
goto c
i:if l2!=0{goto I
}
J: *_i32(a,uint32(b)+36)=l2
f=0
*_i32(a,uint32(d)+156)=f
*_i32(a,uint32(d)+152)=f
*_i32(a,uint32(d)+148)=f
*_i32(a,uint32(d)+144)=f
g=d+32
*_i64(a,uint32(g)+12)= -4294967292
*_i32(a,uint32(g)+8)=d+148
*_i32(a,uint32(g)+4)=2
*_i32(a,uint32(g))=8869391
h=d+12
*_i64(a,uint32(h)+12)= -4294967292
*_i32(a,uint32(h)+8)=d+144
*_i32(a,uint32(h)+4)=2
*_i32(a,uint32(h))=8872313
aH= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+68)=aH
a4= *_i64(a,uint32(d)+20)
*_i64(a,uint32(d)+60)=a4
a5= *_i64(a,uint32(d)+12)
*_i64(a,uint32(d)+52)=a5
i=d+12
*_i64(a,uint32(i)+12)= -4294967292
*_i32(a,uint32(i)+8)=d+156
*_i32(a,uint32(i)+4)=1
*_i32(a,uint32(i))=8864651
aI= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+88)=aI
a6= *_i64(a,uint32(d)+20)
*_i64(a,uint32(d)+80)=a6
a7= *_i64(a,uint32(d)+12)
*_i64(a,uint32(d)+72)=a7
j=d+12
*_i64(a,uint32(j)+12)= -4294967292
*_i32(a,uint32(j)+8)=d+152
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=8484293
aJ= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+108)=aJ
a8= *_i64(a,uint32(d)+20)
*_i64(a,uint32(d)+100)=a8
a9= *_i64(a,uint32(d)+12)
*_i64(a,uint32(d)+92)=a9
o=d+12
*_i32(a,uint32(o)+16)=0
A=0
*_i64(a,uint32(o)+8)=A
*_i64(a,uint32(o))=A
aK= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+128)=aK
ba= *_i64(a,uint32(d)+20)
*_i64(a,uint32(d)+120)=ba
bb= *_i64(a,uint32(d)+12)
*_i64(a,uint32(d)+112)=bb
s=0
if b==s{k=s
goto f
}
aL= *_i32(a,uint32(b)+36)
if aL==0{k= -1
goto f
}
t= *_i32(a,uint32(b)+80)
if t==0{goto K
}
aP=m.T0[t].(func(*base.Module,int32)int32)(m,d+32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
k=aP
f:v= *_i32(a,uint32(d)+144)
if v<0{goto g
}
w= *_i32(a,uint32(d)+148)
if w<0{goto g
}
if k<=0{goto g
}
*_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+20)=w
aR= *_i32(a,uint32(d)+156)
if aR!=0{goto L
}
M:aT= *_i32(a,uint32(d)+152)
if aT==0{l=b
goto e
}
aU= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aU|8
l=b
goto e
G:aB= *_i32(a,uint32(b)+64)
if aB!=0{goto i
}
goto H
I:aF=Fn18966(m,l2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto d
}
goto J
K:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9123352,65,8636882)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
u=0
Fn17930(m,6,197,u,u)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
k=0
goto f
g:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9121063,961,8775690)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
x=0
Fn17930(m,6,225,x,x)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto d
L:aS= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aS|2
goto M
}
func Fn20381(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var as,I,k,o,i,at,J,au,K,av,L,aw,l,c,N,R int32
var S,O,ax,p,d,b,ay,e,f,az,g,aA,h,aB,T,j int32
var aC,q,aD,aE,aF,aG,U,V,aH,r,aI,aJ,aK,aL,W,aM int32
var s,aN,aO,aP,aQ,X,Y,Z,aR,t,aS,aT,aU,aV,aa,ab int32
var aW,u,aX,aY,aZ,a0,ac,ad,a1,v,a2,a3,a4,a5,ae,a6 int32
var w,a7,a8,a9,ba,af,ag,ah,bb,x,bc,bd,be,bf,ai,aj int32
var bg,y,bh,bi,bj,bk,ak,z,bl,A,bm,bn,bo,bp,P,bq int32
var B,br,bs,bt,bu,al,am,Q,an,ao,bv,ap,aq,bw,bx,ar int32
var by,bz,n,bA,bB,bC,C,bD,D,bE,E,bF,F,G,H,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO int32
as= *_i32(a,uint32(l2)+12)
I= *_i32(a,uint32(l0)+12)
k=16
o= -16711936
i=8
at= *_i32(a,uint32(l2)+8)
J= *_i32(a,uint32(l0)+8)
au= *_i32(a,uint32(l2)+4)
K= *_i32(a,uint32(l0)+4)
av= *_i32(a,uint32(l2))
L= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(l2)+272)
l=l2+aw<<6
c=l2+k
N=au^(int32(uint32((K^base.I32_rotr(K,k))&o)>>(uint(i)%32))^base.I32_rotr(K,i))
R=as^(int32(uint32((I^base.I32_rotr(I,k))&o)>>(uint(i)%32))^base.I32_rotr(I,i))
S=at^(int32(uint32((J^base.I32_rotr(J,k))&o)>>(uint(i)%32))^base.I32_rotr(J,i))
O=av^(int32(uint32((L^base.I32_rotr(L,k))&o)>>(uint(i)%32))^base.I32_rotr(L,i))
for{ax= *_i32(a,uint32(c))
p=ax^O
d=6
b=1020
ay= *_i32(a,uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[113]))
e=255
f=2
az= *_i32(a,uint32(p&e<<(uint(f)%32))+uint32(_consts[114]))
g=14
aA= *_i32(a,uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[115]))
h=22
aB= *_i32(a,uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[116]))
T=ay^az^aA^aB
j=24
aC= *_i32(a,uint32(c+4))
q=aC^N
aD= *_i32(a,uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[114]))
aE= *_i32(a,uint32(q&e<<(uint(f)%32))+uint32(_consts[116]))
aF= *_i32(a,uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[113]))
aG= *_i32(a,uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[115]))
U=aD^aE^aF^aG^T
V=base.I32_rotl(T,j)^R^U
aH= *_i32(a,uint32(c+12))
r=V^aH
aI= *_i32(a,uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[114]))
aJ= *_i32(a,uint32(r&e<<(uint(f)%32))+uint32(_consts[116]))
aK= *_i32(a,uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[113]))
aL= *_i32(a,uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[115]))
W=U^S
aM= *_i32(a,uint32(c+8))
s=W^aM
aN= *_i32(a,uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[113]))
aO= *_i32(a,uint32(s&e<<(uint(f)%32))+uint32(_consts[114]))
aP= *_i32(a,uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[115]))
aQ= *_i32(a,uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[116]))
X=aN^aO^aP^aQ
Y=aI^aJ^aK^aL^X
Z=Y^O
aR= *_i32(a,uint32(c+16))
t=Z^aR
aS= *_i32(a,uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[113]))
aT= *_i32(a,uint32(t&e<<(uint(f)%32))+uint32(_consts[114]))
aU= *_i32(a,uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[115]))
aV= *_i32(a,uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[116]))
aa=aS^aT^aU^aV
ab=base.I32_rotl(X,j)^N^Y
aW= *_i32(a,uint32(c+20))
u=ab^aW
aX= *_i32(a,uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[114]))
aY= *_i32(a,uint32(u&e<<(uint(f)%32))+uint32(_consts[116]))
aZ= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[113]))
a0= *_i32(a,uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[115]))
ac=aa^(aX^aY^aZ^a0)
ad=base.I32_rotl(aa,j)^V^ac
a1= *_i32(a,uint32(c+28))
v=ad^a1
a2= *_i32(a,uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[114]))
a3= *_i32(a,uint32(v&e<<(uint(f)%32))+uint32(_consts[116]))
a4= *_i32(a,uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[113]))
a5= *_i32(a,uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[115]))
ae=W^ac
a6= *_i32(a,uint32(c+j))
w=ae^a6
a7= *_i32(a,uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[113]))
a8= *_i32(a,uint32(w&e<<(uint(f)%32))+uint32(_consts[114]))
a9= *_i32(a,uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[115]))
ba= *_i32(a,uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[116]))
af=a7^a8^a9^ba
ag=a2^a3^a4^a5^af
ah=ag^Z
bb= *_i32(a,uint32(c+32))
x=ah^bb
bc= *_i32(a,uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[113]))
bd= *_i32(a,uint32(x&e<<(uint(f)%32))+uint32(_consts[114]))
be= *_i32(a,uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[115]))
bf= *_i32(a,uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[116]))
ai=bc^bd^be^bf
aj=base.I32_rotl(af,j)^ab^ag
bg= *_i32(a,uint32(c+36))
y=aj^bg
bh= *_i32(a,uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[114]))
bi= *_i32(a,uint32(y&e<<(uint(f)%32))+uint32(_consts[116]))
bj= *_i32(a,uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[113]))
bk= *_i32(a,uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[115]))
ak=ai^(bh^bi^bj^bk)
z=base.I32_rotl(ai,j)^ad^ak
bl= *_i32(a,uint32(c+44))
A=z^bl
bm= *_i32(a,uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[114]))
bn= *_i32(a,uint32(A&e<<(uint(f)%32))+uint32(_consts[116]))
bo= *_i32(a,uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[113]))
bp= *_i32(a,uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[115]))
P=ae^ak
bq= *_i32(a,uint32(c+40))
B=P^bq
br= *_i32(a,uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[113]))
bs= *_i32(a,uint32(B&e<<(uint(f)%32))+uint32(_consts[114]))
bt= *_i32(a,uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[115]))
bu= *_i32(a,uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[116]))
al=br^bs^bt^bu
am=bm^bn^bo^bp^al
Q=am^ah
an=base.I32_rotl(al,j)^aj^am
ao=c+48
if l!=ao{bv= *_i32(a,uint32(ao))
ap=1
aq=base.I32_rotl(bv&Q,ap)^an
bw= *_i32(a,uint32(c+52))
bx= *_i32(a,uint32(c+60))
ar=bx|z^P
by= *_i32(a,uint32(c+56))
c=c+64
N=aq
R=base.I32_rotl(ar&by,ap)^z
S=ar
O=aq|bw^Q
continue
}
break
break
}
bz= *_i32(a,uint32(l+4))
n=8
bA= *_i32(a,uint32(l+n))
bB= *_i32(a,uint32(l+12))
bC= *_i32(a,uint32(l))
C=bC^P
*_u8(a,uint32(l1)+3)=uint8(C)
bD=int32(uint32(C)>>(uint(n)%32))
*_u8(a,uint32(l1)+2)=uint8(bD)
D=16
bE=int32(uint32(C)>>(uint(D)%32))
*_u8(a,uint32(l1)+1)=uint8(bE)
E=24
bF=int32(uint32(C)>>(uint(E)%32))
*_u8(a,uint32(l1))=uint8(bF)
F=an^bB
*_u8(a,uint32(l1)+15)=uint8(F)
G=Q^bA
*_u8(a,uint32(l1)+11)=uint8(G)
H=z^bz
*_u8(a,uint32(l1)+7)=uint8(H)
bG=int32(uint32(F)>>(uint(n)%32))
*_u8(a,uint32(l1)+14)=uint8(bG)
bH=int32(uint32(F)>>(uint(D)%32))
*_u8(a,uint32(l1)+13)=uint8(bH)
bI=int32(uint32(F)>>(uint(E)%32))
*_u8(a,uint32(l1)+12)=uint8(bI)
bJ=int32(uint32(G)>>(uint(n)%32))
*_u8(a,uint32(l1)+10)=uint8(bJ)
bK=int32(uint32(G)>>(uint(D)%32))
*_u8(a,uint32(l1)+9)=uint8(bK)
bL=int32(uint32(G)>>(uint(E)%32))
*_u8(a,uint32(l1)+8)=uint8(bL)
bM=int32(uint32(H)>>(uint(n)%32))
*_u8(a,uint32(l1)+6)=uint8(bM)
bN=int32(uint32(H)>>(uint(D)%32))
*_u8(a,uint32(l1)+5)=uint8(bN)
bO=int32(uint32(H)>>(uint(E)%32))
*_u8(a,uint32(l1)+4)=uint8(bO)
return
}
func Fn20382(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,l,n,i,at,S,o,au,av,K,aw,L,ax,N,p,O int32
var T,U,P,c,ay,q,d,b,az,e,f,aA,g,aB,h,aC int32
var aD,r,aE,aF,aG,aH,V,W,X,aI,s,aJ,aK,aL,aM,Y int32
var j,Z,aN,t,aO,aP,aQ,aR,aa,ab,aS,u,aT,aU,aV,aW int32
var ac,aX,v,aY,aZ,a0,a1,ad,ae,af,a2,w,a3,a4,a5,a6 int32
var ag,ah,a7,x,a8,a9,ba,bb,ai,aj,bc,y,bd,be,bf,bg int32
var ak,bh,z,bi,bj,bk,bl,al,am,Q,bm,A,bn,bo,bp,bq int32
var an,B,br,C,bs,bt,bu,bv,ao,ap,R,bw,aq,bx,ar,by int32
var as,bz,bA,k,bB,bC,bD,D,E,F,G,bE,H,bF,I,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
J= *_i32(a,uint32(l0)+12)
l=16
n= -16711936
i=8
at= *_i32(a,uint32(l2)+272)
S=at<<6
o=l2+S
au= *_i32(a,uint32(o)+12)
av= *_i32(a,uint32(o)+8)
K= *_i32(a,uint32(l0)+8)
aw= *_i32(a,uint32(o)+4)
L= *_i32(a,uint32(l0)+4)
ax= *_i32(a,uint32(o))
N= *_i32(a,uint32(l0))
p=S+ -64
O=aw^(int32(uint32((L^base.I32_rotr(L,l))&n)>>(uint(i)%32))^base.I32_rotr(L,i))
T=int32(uint32((J^base.I32_rotr(J,l))&n)>>(uint(i)%32))^base.I32_rotr(J,i)^au
U=av^(int32(uint32((K^base.I32_rotr(K,l))&n)>>(uint(i)%32))^base.I32_rotr(K,i))
P=ax^(int32(uint32((N^base.I32_rotr(N,l))&n)>>(uint(i)%32))^base.I32_rotr(N,i))
for{c=l2+p
ay= *_i32(a,uint32(c+60))
q=ay^O
d=6
b=1020
az= *_i32(a,uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[114]))
e=255
f=2
aA= *_i32(a,uint32(q&e<<(uint(f)%32))+uint32(_consts[116]))
g=14
aB= *_i32(a,uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[113]))
h=22
aC= *_i32(a,uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[115]))
aD= *_i32(a,uint32(c+56))
r=aD^P
aE= *_i32(a,uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[113]))
aF= *_i32(a,uint32(r&e<<(uint(f)%32))+uint32(_consts[114]))
aG= *_i32(a,uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[115]))
aH= *_i32(a,uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[116]))
V=aE^aF^aG^aH
W=az^aA^aB^aC^V
X=W^U
aI= *_i32(a,uint32(c+48))
s=X^aI
aJ= *_i32(a,uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[113]))
aK= *_i32(a,uint32(s&e<<(uint(f)%32))+uint32(_consts[114]))
aL= *_i32(a,uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[115]))
aM= *_i32(a,uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[116]))
Y=aJ^aK^aL^aM
j=24
Z=base.I32_rotl(V,j)^T^W
aN= *_i32(a,uint32(c+52))
t=Z^aN
aO= *_i32(a,uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[114]))
aP= *_i32(a,uint32(t&e<<(uint(f)%32))+uint32(_consts[116]))
aQ= *_i32(a,uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[113]))
aR= *_i32(a,uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[115]))
aa=Y^(aO^aP^aQ^aR)
ab=base.I32_rotl(Y,j)^O^aa
aS= *_i32(a,uint32(c+44))
u=ab^aS
aT= *_i32(a,uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[114]))
aU= *_i32(a,uint32(u&e<<(uint(f)%32))+uint32(_consts[116]))
aV= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[113]))
aW= *_i32(a,uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[115]))
ac=aa^P
aX= *_i32(a,uint32(c+40))
v=ac^aX
aY= *_i32(a,uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[113]))
aZ= *_i32(a,uint32(v&e<<(uint(f)%32))+uint32(_consts[114]))
a0= *_i32(a,uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[115]))
a1= *_i32(a,uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[116]))
ad=aY^aZ^a0^a1
ae=aT^aU^aV^aW^ad
af=ae^X
a2= *_i32(a,uint32(c+32))
w=af^a2
a3= *_i32(a,uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[113]))
a4= *_i32(a,uint32(w&e<<(uint(f)%32))+uint32(_consts[114]))
a5= *_i32(a,uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[115]))
a6= *_i32(a,uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[116]))
ag=a3^a4^a5^a6
ah=base.I32_rotl(ad,j)^Z^ae
a7= *_i32(a,uint32(c+36))
x=ah^a7
a8= *_i32(a,uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[114]))
a9= *_i32(a,uint32(x&e<<(uint(f)%32))+uint32(_consts[116]))
ba= *_i32(a,uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[113]))
bb= *_i32(a,uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[115]))
ai=ag^(a8^a9^ba^bb)
aj=base.I32_rotl(ag,j)^ab^ai
bc= *_i32(a,uint32(c+28))
y=aj^bc
bd= *_i32(a,uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[114]))
be= *_i32(a,uint32(y&e<<(uint(f)%32))+uint32(_consts[116]))
bf= *_i32(a,uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[113]))
bg= *_i32(a,uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[115]))
ak=ai^ac
bh= *_i32(a,uint32(c+j))
z=ak^bh
bi= *_i32(a,uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[113]))
bj= *_i32(a,uint32(z&e<<(uint(f)%32))+uint32(_consts[114]))
bk= *_i32(a,uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[115]))
bl= *_i32(a,uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[116]))
al=bi^bj^bk^bl
am=bd^be^bf^bg^al
Q=am^af
bm= *_i32(a,uint32(c+16))
A=Q^bm
bn= *_i32(a,uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[113]))
bo= *_i32(a,uint32(A&e<<(uint(f)%32))+uint32(_consts[114]))
bp= *_i32(a,uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[115]))
bq= *_i32(a,uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[116]))
an=bn^bo^bp^bq
B=base.I32_rotl(al,j)^ah^am
br= *_i32(a,uint32(c+20))
C=B^br
bs= *_i32(a,uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[114]))
bt= *_i32(a,uint32(C&e<<(uint(f)%32))+uint32(_consts[116]))
bu= *_i32(a,uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[113]))
bv= *_i32(a,uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[115]))
ao=an^(bs^bt^bu^bv)
ap=base.I32_rotl(an,j)^aj^ao
R=ao^ak
if p!=0{bw= *_i32(a,uint32(c+4))
aq=bw|B^Q
bx= *_i32(a,uint32(c))
ar=1
by= *_i32(a,uint32(c+8))
as=base.I32_rotl(by&R,ar)^ap
bz= *_i32(a,uint32(c+12))
p=p+ -64
O=as
T=base.I32_rotl(aq&bx,ar)^B
U=aq
P=as|bz^R
continue
}
break
break
}
bA= *_i32(a,uint32(l2+4))
k=8
bB= *_i32(a,uint32(l2+k))
bC= *_i32(a,uint32(l2+12))
bD= *_i32(a,uint32(l2))
D=bD^Q
*_u8(a,uint32(l1)+3)=uint8(D)
E=bC^ap
*_u8(a,uint32(l1)+15)=uint8(E)
F=R^bB
*_u8(a,uint32(l1)+11)=uint8(F)
G=B^bA
*_u8(a,uint32(l1)+7)=uint8(G)
bE=int32(uint32(D)>>(uint(k)%32))
*_u8(a,uint32(l1)+2)=uint8(bE)
H=16
bF=int32(uint32(D)>>(uint(H)%32))
*_u8(a,uint32(l1)+1)=uint8(bF)
I=24
bG=int32(uint32(D)>>(uint(I)%32))
*_u8(a,uint32(l1))=uint8(bG)
bH=int32(uint32(E)>>(uint(k)%32))
*_u8(a,uint32(l1)+14)=uint8(bH)
bI=int32(uint32(E)>>(uint(H)%32))
*_u8(a,uint32(l1)+13)=uint8(bI)
bJ=int32(uint32(E)>>(uint(I)%32))
*_u8(a,uint32(l1)+12)=uint8(bJ)
bK=int32(uint32(F)>>(uint(k)%32))
*_u8(a,uint32(l1)+10)=uint8(bK)
bL=int32(uint32(F)>>(uint(H)%32))
*_u8(a,uint32(l1)+9)=uint8(bL)
bM=int32(uint32(F)>>(uint(I)%32))
*_u8(a,uint32(l1)+8)=uint8(bM)
bN=int32(uint32(G)>>(uint(k)%32))
*_u8(a,uint32(l1)+6)=uint8(bN)
bO=int32(uint32(G)>>(uint(H)%32))
*_u8(a,uint32(l1)+5)=uint8(bO)
bP=int32(uint32(G)>>(uint(I)%32))
*_u8(a,uint32(l1)+4)=uint8(bP)
return
}
func Fn22945(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bb,cO,cP,cQ,w,bc,bd,cR,cS,cT,cU,cV,cW,E,T,cX int32
var cY,U,be,bf,bg,bh,V,bi,cZ,c0,c1,b,W,X,Y,F int32
var bj,bk,Z,aa,ab,bl,p,ac,bm,ad,bn,ae,c2,af,ag,h int32
var ah,c3,bo,bp,bq,br,bs,bt,c4,q,ai,bu,aj,bv,ak,c5 int32
var al,am,i,an,c6,bw,bx,by,bz,c7,c8,bA,bB,G,ao,ap int32
var r,aq,bC,ar,bD,as,c9,at,au,j,av,da,bE,bF,bG,bH int32
var db,B,bI,dc,dd,de,bJ,bK,df,aw,dg,x,dh,H,di,dj int32
var dk,dl,dm,dn,C,do,dp,dq,bL,dr,f,D,ds,dt,du,dv int32
var dw,dx,bM,dy,dz,dA,dB,dC,dD,I,ax,y,dE,dF,ay,bN int32
var bO,J,az,bP,dG,dH,bQ,dI,K,L,aA,z,dJ,N,dK,dL int32
var dM,A,k,dN,e,dO,bR,bS,dP,bT,aB,bU,bV,bW,bX,bY int32
var s,O,dQ,aC,aD,dR,bZ,dS,b0,dT,dU,b1,dV,b2,aE,dW int32
var dX,b3,dY,b4,aF,dZ,d0,b5,d1,b6,d2,d3,b7,d4,b8,d5 int32
var d6,b9,d7,ca,d8,d9,ea,eb,d,cb,ec,ed,ee,c,aG,aH int32
var aI,P,cc,cd,aJ,aK,aL,ce,t,aM,cf,aN,cg,aO,ef,aP int32
var aQ,l,aR,eg,ch,ci,cj,ck,cl,cm,eh,u,aS,cn,aT,co int32
var aU,ei,aV,aW,n,aX,ej,cp,cq,cr,cs,ek,el,ct,cu,Q int32
var aY,aZ,v,a0,cv,a1,cw,a2,em,a3,a4,o,a5,en,cx,cy int32
var cz,cA,eo,R,cB,cC,ep,eq,er,a6,es,et,cD,eu,ev,ew int32
var S,ex,ey,g int32
var cE,cF,cG,cH,cI,cJ,ez,a7,cK,cL,eA,a8,a9,cM,ba,eB int64
var cN,eC int64
_=dd
bb=0
cO=m.G0
cP=m.G4
if cO-cP<65536{goto r
}
cQ=m.G0
w=cQ-16
m.G0=w
bc= *_i32(a,uint32(l0)+44)
if bc!=0{g=bc
goto c
}
bd= *(*int32)(unsafe.Add(a,_consts[117]))
if bd!=0{goto s
}
t:cT=int32(*_u8(a,uint32(l0)+17))
if uint32(cT)<3{goto f
}
cU=int32(*_u8(a,uint32(l0)+12))
if cU==0{goto g
}
cV= *_i32(a,uint32(l0)+64)
cW= *_i32(a,uint32(cV))
if cW==0{goto h
}
E= *_i32(a,uint32(l0)+228)
T= *_i32(a,uint32(E)+24)
if T<0{goto u
}
U=T
v:be= *_i32(a,uint32(E))
if be==0{goto w
}
bf=be
cH=0
x:cI=cH+100
bg= *_i32(a,uint32(bf)+40)
if bg!=0{bf=bg
cH=cI
goto x
}
cJ=cI
y:if U==0{goto h
}
ez=base.I64_div_s(cJ,base.I64_extend_i32_s(U))
if 24<base.I32_wrap_i64(ez){goto g
}
h:bh= *_i32(a,uint32(l0)+96)
if bh==0{goto e
}
V=bh
z: *_i32(a,uint32(V)+20)=1
bi= *_i32(a,uint32(V)+48)
if bi!=0{V=bi
goto z
}
e:ex= *_i32(a,uint32(l0)+232)
if ex!=0{goto f
}
ey=5
*_u8(a,uint32(l0)+17)=uint8(ey)
f:g=0
c:m.G0=w+16
return g
r:base.Wasm_trap_unreachable()
for{}
s:cR=m.T0[bd].(func(*base.Module,int32)int32)(m,400)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR!=0{g=10
goto c
}
goto t
a:return 0
g:cZ= *_i32(a,uint32(l0)+232)
if cZ!=0{goto A
}
dn=m.G0
C=dn-16
m.G0=C
do=int32(*_u8(a,uint32(l0)+19))
if do!=0{A=bb
goto d
}
dp= *_i32(a,uint32(l0)+28)
if dp==0{A=bb
goto d
}
dq= *_i32(a,uint32(l0)+220)
bL=m.T0[dq].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1,C+12,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
f= *_i32(a,uint32(C)+12)
if bL!=0{K=bL
L=f
goto i
}
D= *_i32(a,uint32(f)+20)
ds=int32(*_u8(a,uint32(f)+28))
if ds&4==0{goto j
}
dt= *_i32(a,uint32(D)+28)
du= *_i32(a,uint32(f)+24)
if uint32(dt)<uint32(du){goto j
}
dv= *_i32(a,uint32(D)+104)
if dv==0{y=f
goto k
}
dw=Fn22942(m,f)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
I=dw
l:ax= *_i32(a,uint32(C)+12)
if I!=0{K=I
L=ax
goto i
}
if ax!=0{y=ax
goto k
}
bQ=0
B:dI=1
*_u8(a,uint32(l0)+19)=uint8(dI)
K=0
L=bQ
i:if L==0{A=K
goto d
}
aA=K
z=L
C:dJ=int32(*_u8(a,uint32(z)+28))
if dJ&32!=0{goto D
}
Fn22906(m,z)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
A=aA
d:m.G0=C+16
if A!=0{g=A
goto c
}
k=0
dN=m.G0
e=dN-16
m.G0=e
if l1==k{d=k
goto b
}
dO=int32(*_u8(a,uint32(l0)+5))
if dO==4{d=k
goto b
}
bR= *_i32(a,uint32(l0)+68)
bS= *_i32(a,uint32(bR))
if bS==0{d=k
goto b
}
dP=1
*_u8(a,uint32(l0)+20)=uint8(dP)
bT=int32(*_u8(a,uint32(l1)))
if bT!=0{goto E
}
s=k
O=k
F:a7= *_i64(a,uint32(l0)+80)
dQ=int32(*_u8(a,uint32(l0)+8))
if dQ!=0{goto G
}
a9=a7
H:aC= *_i32(a,uint32(l0)+164)
aD=8
*_i32(a,uint32(e)+8)=int32(uint32((aC^base.I32_rotr(aC,int32(16)))&-16711936)>>(uint(aD)%32))^base.I32_rotr(aC,aD)
dR= *_i32(a,uint32(bS)+12)
bZ=m.T0[dR].(func(*base.Module,int32,int32,int32,int64)int32)(m,bR,e+aD,4,a9)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if bZ!=0{d=bZ
goto b
}
b0= *_i32(a,uint32(l0)+68)
cM=a9+4
dT= *_i32(a,uint32(b0))
dU= *_i32(a,uint32(dT)+12)
b1=m.T0[dU].(func(*base.Module,int32,int32,int32,int64)int32)(m,b0,l1,s,cM)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if b1!=0{d=b1
goto b
}
b2= *_i32(a,uint32(l0)+68)
aE=8
*_i32(a,uint32(e)+8)=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(aE)%32))^base.I32_rotr(s,aE)
ba=cM+base.I64_extend_i32_u(s)
dW= *_i32(a,uint32(b2))
dX= *_i32(a,uint32(dW)+12)
b3=m.T0[dX].(func(*base.Module,int32,int32,int32,int64)int32)(m,b2,e+aE,4,ba)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if b3!=0{d=b3
goto b
}
b4= *_i32(a,uint32(l0)+68)
aF=8
*_i32(a,uint32(e)+8)=int32(uint32((O^base.I32_rotr(O,int32(16)))&-16711936)>>(uint(aF)%32))^base.I32_rotr(O,aF)
dZ= *_i32(a,uint32(b4))
d0= *_i32(a,uint32(dZ)+12)
b5=m.T0[d0].(func(*base.Module,int32,int32,int32,int64)int32)(m,b4,e+aF,4,ba+4)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if b5!=0{d=b5
goto b
}
b6= *_i32(a,uint32(l0)+68)
d2= *_i32(a,uint32(b6))
d3= *_i32(a,uint32(d2)+12)
b7=m.T0[d3].(func(*base.Module,int32,int32,int32,int64)int32)(m,b6,24563440,8,ba+8)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if b7!=0{d=b7
goto b
}
eB= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=eB+base.I64_extend_i32_u(s+20)
b8= *_i32(a,uint32(l0)+68)
d5= *_i32(a,uint32(b8))
d6= *_i32(a,uint32(d5)+24)
b9=m.T0[d6].(func(*base.Module,int32,int32)int32)(m,b8,e+8)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if b9!=0{d=b9
goto b
}
cN= *_i64(a,uint32(l0)+80)
eC= *_i64(a,uint32(e)+8)
if eC<=cN{d=0
goto b
}
ca= *_i32(a,uint32(l0)+68)
d8= *_i32(a,uint32(ca))
d9= *_i32(a,uint32(d8)+16)
ea=m.T0[d9].(func(*base.Module,int32,int64)int32)(m,ca,cN)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
d=ea
b:m.G0=e+16
if d!=0{g=d
goto c
}
cb=Fn22956(m,l0,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if cb!=0{g=cb
goto c
}
ed= *_i32(a,uint32(l0)+228)
ee=m.G0
c=ee-176
m.G0=c
aG= *_i32(a,uint32(ed))
if aG!=0{goto I
}
ct=0
base.MemoryFill(m,c,ct,int32(128))
cu=ct
J:Q=cu
aY=1
K:aZ= *_i32(a,uint32(c+aY<<2))
if aZ==0{R=Q
goto m
}
if Q==0{goto L
}
a0=Q
a1=c+128
a2=aZ
v=a0
cv=a1
cw=a2
M:em= *_i32(a,uint32(v)+24)
a4=cv
a5=cw
a3=a4
o=a5
N:en= *_i32(a,uint32(o)+24)
if uint32(em)<uint32(en){goto O
}
*_i32(a,uint32(a3)+16)=o
cy= *_i32(a,uint32(o)+16)
if cy!=0{a4=o
a5=cy
a3=a4
o=a5
goto N
}
cz=v
cA=o
P: *_i32(a,uint32(cA)+16)=cz
eo= *_i32(a,uint32(c)+144)
R=eo
m:cB=aY+1
if cB!=32{Q=R
aY=cB
goto K
}
m.G0=c+176
cC=Fn22957(m,l0,R)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if cC!=0{g=cC
goto c
}
eq= *_i32(a,uint32(l0)+228)
Fn22955(m,eq)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
a6= *_i32(a,uint32(l0)+28)
es= *_i32(a,uint32(l0)+36)
if uint32(es)<uint32(a6){goto Q
}
n:if l2!=0{goto e
}
ev=Fn22946(m,l0,l1)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
S=ev
o:if S!=0{g=S
goto c
}
goto e
u:cE=1000000000
cX= *_i32(a,uint32(E)+36)
cY= *_i32(a,uint32(E)+32)
cF=base.I64_div_s(0-base.I64_extend_i32_s(T)<<10,base.I64_extend_i32_s(cX+cY))
if cE<=cF{goto R
}
cG=cF
S:U=base.I32_wrap_i64(cG)
goto v
R:cG=cE
goto S
w:cJ=0
goto y
A: *_i32(a,uint32(w)+12)=0
c0= *_i32(a,uint32(l0)+228)
c1=m.G0
b=c1-176
m.G0=b
W= *_i32(a,uint32(c0))
if W!=0{goto T
}
bA=0
base.MemoryFill(m,b,bA,int32(128))
bB=bA
U:G=bB
ao=1
V:ap= *_i32(a,uint32(b+ao<<2))
if ap==0{B=G
goto p
}
if G==0{goto W
}
aq=G
ar=b+128
as=ap
r=aq
bC=ar
bD=as
X:c9= *_i32(a,uint32(r)+24)
au=bC
av=bD
at=au
j=av
Y:da= *_i32(a,uint32(j)+24)
if uint32(c9)<uint32(da){goto Z
}
*_i32(a,uint32(at)+16)=j
bF= *_i32(a,uint32(j)+16)
if bF!=0{au=j
av=bF
at=au
j=av
goto Y
}
bG=r
bH=j
aa: *_i32(a,uint32(bH)+16)=bG
db= *_i32(a,uint32(b)+144)
B=db
p:bI=ao+1
if bI!=32{G=B
ao=bI
goto V
}
m.G0=b+176
if B==0{goto ab
}
bK=B
ac:df= *_i32(a,uint32(l0)+28)
aw=Fn22954(m,l0,bK,df,1)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
x= *_i32(a,uint32(w)+12)
if x==0{goto q
}
dh=int32(*_u8(a,uint32(x)+28))
if dh&32!=0{goto ad
}
Fn22906(m,x)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
q:if aw!=0{S=aw
goto o
}
dl= *_i32(a,uint32(l0)+228)
Fn22955(m,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
S=aw
goto o
T:X=W
ae:Y= *_i32(a,uint32(X)+40)
*_i32(a,uint32(X)+16)=Y
if Y!=0{X=Y
goto ae
}
base.MemoryFill(m,b,int32(0),int32(128))
F=W
af:bj= *_i32(a,uint32(F)+16)
bk=0
*_i32(a,uint32(F)+16)=bk
Z=F
aa=bk
ag:ab=b+aa<<2
bl= *_i32(a,uint32(ab))
if bl==0{goto ah
}
ac=bl
ad=b+128
ae=Z
p=ac
bm=ad
bn=ae
ai:c2= *_i32(a,uint32(p)+24)
ag=bm
ah=bn
af=ag
h=ah
aj:c3= *_i32(a,uint32(h)+24)
if uint32(c2)<uint32(c3){goto ak
}
*_i32(a,uint32(af)+16)=h
bp= *_i32(a,uint32(h)+16)
if bp!=0{ag=h
ah=bp
af=ag
h=ah
goto aj
}
bq=p
br=h
al: *_i32(a,uint32(br)+16)=bq
bs= *_i32(a,uint32(b)+144)
*_i32(a,uint32(ab))=0
bt=aa+1
if bt!=31{Z=bs
aa=bt
goto ag
}
c4= *_i32(a,uint32(b)+124)
ai=c4
aj=b+128
ak=bs
q=ai
bu=aj
bv=ak
am:c5= *_i32(a,uint32(q)+24)
am=bu
an=bv
al=am
i=an
an:c6= *_i32(a,uint32(i)+24)
if uint32(c5)<uint32(c6){goto ao
}
*_i32(a,uint32(al)+16)=i
bx= *_i32(a,uint32(i)+16)
if bx!=0{am=i
an=bx
al=am
i=an
goto an
}
by=q
bz=i
ap: *_i32(a,uint32(bz)+16)=by
c7= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+124)=c7
aq:if bj!=0{F=bj
goto af
}
c8= *_i32(a,uint32(b))
bB=c8
goto U
ah: *_i32(a,uint32(ab))=Z
goto aq
ak: *_i32(a,uint32(af)+16)=p
bo= *_i32(a,uint32(p)+16)
if bo!=0{ac=bo
ad=p
ae=h
p=ac
bm=ad
bn=ae
goto ai
}
bq=h
br=p
goto al
ao: *_i32(a,uint32(al)+16)=q
bw= *_i32(a,uint32(q)+16)
if bw!=0{ai=bw
aj=q
ak=i
q=ai
bu=aj
bv=ak
goto am
}
by=i
bz=q
goto ap
W:B=ap
goto p
Z: *_i32(a,uint32(at)+16)=r
bE= *_i32(a,uint32(r)+16)
if bE!=0{aq=bE
ar=r
as=j
r=aq
bC=ar
bD=as
goto X
}
bG=j
bH=r
goto aa
ab:dc= *_i32(a,uint32(l0)+220)
dd=m.T0[dc].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1,w+12,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
bJ= *_i32(a,uint32(w)+12)
*_i32(a,uint32(bJ)+16)=0
bK=bJ
goto ac
ad:H= *_i32(a,uint32(x)+20)
di= *_i32(a,uint32(H)+144)
*_i32(a,uint32(H)+144)=x
*_i32(a,uint32(x)+16)=di
dj= *_i32(a,uint32(H)+128)
*_i32(a,uint32(H)+128)=dj-1
goto q
k:dE= *_i32(a,uint32(y)+4)
dF= *_i32(a,uint32(y)+20)
ay= *_i32(a,uint32(dF)+112)
bN=16
bO= -16711936
J=8
az=int32(uint32((ay^base.I32_rotr(ay,bN))&bO)>>(uint(J)%32))^base.I32_rotr(ay,J)+1
bP=int32(uint32((az^base.I32_rotr(az,bN))&bO)>>(uint(J)%32))^base.I32_rotr(az,J)
*_i32(a,uint32(dE)+24)=bP
dG= *_i32(a,uint32(y)+4)
*_i32(a,uint32(dG)+92)=bP
dH= *_i32(a,uint32(y)+4)
*_i32(a,uint32(dH)+96)= -862638592
bQ=y
goto B
j:bM= *_i32(a,uint32(D)+44)
if bM!=0{aA=bM
z=f
goto C
}
dy= *_i32(a,uint32(D)+156)
dz= *_i32(a,uint32(D)+168)
if uint32(dz)<uint32(dy){goto ar
}
dC=Fn22944(m,f)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
I=dC
goto l
ar:dA=Fn22943(m,f)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
I=dA
goto l
D:N= *_i32(a,uint32(z)+20)
dK= *_i32(a,uint32(N)+144)
*_i32(a,uint32(N)+144)=z
*_i32(a,uint32(z)+16)=dK
dL= *_i32(a,uint32(N)+128)
*_i32(a,uint32(N)+128)=dL-1
A=aA
goto d
E:aB=k
bU=bT
bV=k
as:bW=aB+1
bX=bV+base.I32_extend8_s(bU)
bY=int32(*_u8(a,uint32(aB+(l1+1))))
if bY!=0{aB=bW
bU=bY
bV=bX
goto as
}
s=bW
O=bX
goto F
G:if a7==0{goto at
}
cK=1
cL=int64(*_u32(a,uint32(l0)+156))
eA=base.I64_div_s(a7-cK,cL)
a8=(eA+cK)*cL
au: *_i64(a,uint32(l0)+80)=a8
a9=a8
goto H
at:a8=0
goto au
I:aH=aG
av:aI= *_i32(a,uint32(aH)+40)
*_i32(a,uint32(aH)+16)=aI
if aI!=0{aH=aI
goto av
}
base.MemoryFill(m,c,int32(0),int32(128))
P=aG
aw:cc= *_i32(a,uint32(P)+16)
cd=0
*_i32(a,uint32(P)+16)=cd
aJ=P
aK=cd
ax:aL=c+aK<<2
ce= *_i32(a,uint32(aL))
if ce==0{goto ay
}
aM=ce
aN=c+128
aO=aJ
t=aM
cf=aN
cg=aO
az:ef= *_i32(a,uint32(t)+24)
aQ=cf
aR=cg
aP=aQ
l=aR
aA:eg= *_i32(a,uint32(l)+24)
if uint32(ef)<uint32(eg){goto aB
}
*_i32(a,uint32(aP)+16)=l
ci= *_i32(a,uint32(l)+16)
if ci!=0{aQ=l
aR=ci
aP=aQ
l=aR
goto aA
}
cj=t
ck=l
aC: *_i32(a,uint32(ck)+16)=cj
cl= *_i32(a,uint32(c)+144)
*_i32(a,uint32(aL))=0
cm=aK+1
if cm!=31{aJ=cl
aK=cm
goto ax
}
eh= *_i32(a,uint32(c)+124)
aS=eh
aT=c+128
aU=cl
u=aS
cn=aT
co=aU
aD:ei= *_i32(a,uint32(u)+24)
aW=cn
aX=co
aV=aW
n=aX
aE:ej= *_i32(a,uint32(n)+24)
if uint32(ei)<uint32(ej){goto aF
}
*_i32(a,uint32(aV)+16)=n
cq= *_i32(a,uint32(n)+16)
if cq!=0{aW=n
aX=cq
aV=aW
n=aX
goto aE
}
cr=u
cs=n
aG: *_i32(a,uint32(cs)+16)=cr
ek= *_i32(a,uint32(c)+144)
*_i32(a,uint32(c)+124)=ek
aH:if cc!=0{P=cc
goto aw
}
el= *_i32(a,uint32(c))
cu=el
goto J
ay: *_i32(a,uint32(aL))=aJ
goto aH
aB: *_i32(a,uint32(aP)+16)=t
ch= *_i32(a,uint32(t)+16)
if ch!=0{aM=ch
aN=t
aO=l
t=aM
cf=aN
cg=aO
goto az
}
cj=l
ck=t
goto aC
aF: *_i32(a,uint32(aV)+16)=u
cp= *_i32(a,uint32(u)+16)
if cp!=0{aS=cp
aT=u
aU=n
u=aS
cn=aT
co=aU
goto aD
}
cr=n
cs=u
goto aG
L:R=aZ
goto m
O: *_i32(a,uint32(a3)+16)=v
cx= *_i32(a,uint32(v)+16)
if cx!=0{a0=cx
a1=v
a2=o
v=a0
cv=a1
cw=a2
goto M
}
cz=o
cA=v
goto P
Q:et= *_i32(a,uint32(l0)+164)
cD=Fn22958(m,l0,a6-base.B2i32(a6==et))
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if cD!=0{g=cD
goto c
}
goto n
goto n
}
func Fn24171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var a2,a3,a4,ag,r,g,a5,a6,a7,s,a8,ah,i,a9,t,ba int32
var D,bb,bc,h,f,u,bd,be,E,F,G,ai,aj,ak,H,al int32
var I,d,bf,am,J,an,bg,ao,bh,bi,ap,bj,bk,K,aq,bl int32
var bm,bn,v,ar,bo,bp,bq,L,br,as,at,bs,w,au,bt,bu int32
var bv,N,bw,bx,by,bz,j,e,c,bA,O,P,av,bB,bC,Q int32
var R,S,aw,ax,ay,T,az,U,bD,bE,bF,bG,bH,aA,bI,bJ int32
var bK,x,bL,bM,bN,bO,bP,V,bQ,bR,bS,W,bT,bU,aB,bV int32
var bW,bX,bY,bZ,b0,X,b1,y,Y,b2,aC,aD,k,b,b3,b4 int32
var b5,b6,b7,b8,Z,b9,z,aa,ca,aE,aF,aG,ab,cb,aH,cc int32
var cd,ce,ac,cf,cg,aI,aJ,ch,aK,aL,ci,A,cj int32
var aM,ck,l,n,ad,aN,aO,o,aP,p,cl,aQ,aR,aS,aT,aU int64
var aV,aW,aX,B,cm,ae,cn,aY,aZ,C,co,af,cp,a0,a1,q int64
_=bR
a2=m.G0
a3=m.G4
if a2-a3<65536{goto r
}
a4=m.G0
m.G0=a4-32
ag=32768
if ag<=l3{goto s
}
r=l3
t:g= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(g)+8)
a6= *_i32(a,uint32(g)+4)
a7= *_i32(a,uint32(a6)+60)
if a7==0{i=r
goto d
}
if l3<=0{goto u
}
s=0
v:a8=int32(*_u8(a,uint32(l2+s)))
if a8==0{goto w
}
ah=s+1
if r!=ah{s=ah
goto v
}
i=r
d:aM= *_i64(a,uint32(a5)+24)
if l1&1==0{goto x
}
y:a9= *_i32(a,uint32(g)+16)
if 0<a9{goto z
}
A:A=0
e:cj=m.G0
m.G0=cj+32
return A
r:base.Wasm_trap_unreachable()
for{}
s:r=ag
goto t
u:i=0
goto d
w:i=s
goto d
x:ck= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=ck+1
goto y
z:t=0
B:ba= *_i32(a,uint32(l0)+4)
D=ba+t<<4
bb= *_i32(a,uint32(D)+8)
if bb==0{goto f
}
bc= *_i32(a,uint32(g)+20)
h= *_i32(a,uint32(bc+t<<2))
f=h+20
C:u= *_i32(a,uint32(f)+8)
if i!=u{goto D
}
E:be= *_i32(a,uint32(f)+4)
E=0
if u==E{I=E
goto k
}
F=be
G=l2
ai=u
F:aj=int32(*_u8(a,uint32(F)))
ak=int32(*_u8(a,uint32(G)))
if aj==ak{goto G
}
I=aj-ak
k:if I!=0{goto g
}
d=h+4
l= *_i64(a,uint32(l0)+8)
bf= *_i32(a,uint32(h)+8)
am=bf+15
J= *_i32(a,uint32(h)+12)
if uint32(J)<uint32(am){goto H
}
I:ad= *_i64(a,uint32(D))
if ad<=l{goto J
}
K:bx= *_i32(a,uint32(g)+4)
by= *_i32(a,uint32(bx)+60)
if by==0{goto L
}
M:cl= *_i64(a,uint32(l0)+8)
aQ=cl& -2147483649
j= *_i32(a,uint32(f)+16)
e= *_i32(a,uint32(j)+28)
c= *_i32(a,uint32(j)+24)
bA= *_i32(a,uint32(j)+52)
if bA<=0{goto N
}
if c!=0{b=c
goto l
}
bD= *_i32(a,uint32(e)+44)
if bD==0{goto O
}
P: *_i32(a,uint32(j)+24)=0
b:aK= *_i32(a,uint32(e)+44)
*_i32(a,uint32(e)+44)=0
if aK!=0{A=aK
goto e
}
f:aL=t+1
ci= *_i32(a,uint32(g)+16)
if aL<ci{t=aL
goto B
}
goto A
c: *_i32(a,uint32(e)+44)=7
goto b
l:b3= *_i32(a,uint32(e)+44)
if b3!=0{goto m
}
b4= *_i32(a,uint32(b)+24)
C= *_i64(a,uint32(b)+8)
co= *_i64(a,uint32(b))
if C!=co{goto Q
}
b6= *_i32(a,uint32(b)+16)
b7=Fn22857(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto n
}
if C==0{goto R
}
af=C<<1
S:Z=Fn22861(m,b6,af*24)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if Z==0{goto n
}
*_i64(a,uint32(b))=af
*_i32(a,uint32(b)+16)=Z
cp= *_i64(a,uint32(b)+8)
z=Z
a0=cp
T:aa=24
*_i64(a,uint32(z+base.I32_wrap_i64(a0)*aa))=aM
ca= *_i32(a,uint32(b)+8)
*_i64(a,uint32(z+ca*aa)+8)=aQ
a1= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=a1+1
aE=z+base.I32_wrap_i64(a1)*aa
*_i32(a,uint32(aE)+20)=l3
*_i32(a,uint32(aE)+16)=b4
m:if l3==0{goto b
}
aF= *_i32(a,uint32(b)+24)
aG=aF+l3
ab= *_i32(a,uint32(b)+28)
if uint32(aG)<=uint32(ab){goto U
}
if ab!=0{goto V
}
aH=64
W:q=base.I64_extend_i32_s(aH)
X:if uint64(q)<uint64(base.I64_extend_i32_u(aG)){q=q<<1
goto X
}
cc= *_i32(a,uint32(b)+20)
cd=Fn22857(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{goto c
}
ac=Fn22861(m,cc,q)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ac==0{goto c
}
*_i32(a,uint32(b)+20)=ac
*_u32(a,uint32(b)+28)=uint32(q)
cg= *_i32(a,uint32(b)+24)
aI=ac
aJ=cg
Y:if l3!=0{goto Z
}
aa:ch= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=ch+l3
goto b
ab:base.MemoryFill(m,k,int32(0),int32(136))
*_i32(a,uint32(j)+24)=k
b=k
goto l
h:goto ab
g:aD= *_i32(a,uint32(f)+20)
if aD!=0{f=aD
goto C
}
goto f
D:if i<=u{goto g
}
bd=int32(*_u8(a,uint32(f)))
if bd==0{goto g
}
goto E
G:H=1
al=ai-H
if al!=0{F=F+H
G=G+H
ai=al
goto F
}
I=E
goto k
H:if J!=0{goto ac
}
an=64
ad:n=base.I64_extend_i32_s(an)
ae:if uint64(n)<uint64(base.I64_extend_i32_u(am)){n=n<<1
goto ae
}
bg= *_i32(a,uint32(d))
ao=7
bh=Fn22857(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{A=ao
goto e
}
ap=Fn22861(m,bg,n)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if ap==0{A=ao
goto e
}
*_i32(a,uint32(h)+4)=ap
*_u32(a,uint32(h)+12)=uint32(n)
goto I
ac:an=J
goto ad
a:return 0
J:aN=9223372032559808512
aO=l&aN
if aO==ad&aN{goto af
}
K=1
aq= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aq+K
bl= *_i32(a,uint32(d))
*_u8(a,uint32(aq+bl))=uint8(K)
bm= *_i32(a,uint32(d))
bn= *_i32(a,uint32(d)+4)
v=bm+bn
o=l>>32
if uint64(o)<=127{goto ag
}
if uint64(o)<=16383{goto ah
}
bq=Fn23282(m,v,o)
a=m.M
L=bq
o:br= *_i32(a,uint32(d)+4)
as=br+L
*_i32(a,uint32(d)+4)=as
at=as
aP=aO
ai:bs= *_i32(a,uint32(d))
w=bs+at
p=l-aP+2
if uint64(p)<=127{goto aj
}
if uint64(p)<=16383{goto ak
}
bv=Fn23282(m,w,p)
a=m.M
N=bv
p: *_i64(a,uint32(D))=l
bw= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bw+N
goto K
af:bk= *_i32(a,uint32(d)+4)
at=bk
aP=ad
goto ai
ag: *_u8(a,uint32(v))=uint8(o)
L=K
goto o
ah:ar=base.I32_wrap_i64(o)
bo=ar&127
*_u8(a,uint32(v)+1)=uint8(bo)
bp=int32(uint32(ar)>>7)|128
*_u8(a,uint32(v))=uint8(bp)
L=2
goto o
aj: *_u8(a,uint32(w))=uint8(p)
N=1
goto p
ak:au=base.I32_wrap_i64(p)
bt=au&127
*_u8(a,uint32(w)+1)=uint8(bt)
bu=int32(uint32(au)>>7)|128
*_u8(a,uint32(w))=uint8(bu)
N=2
goto p
L:bz=int32(*_u8(a,uint32(f)))
if bz==0{goto f
}
goto M
al:bW= *_i32(a,uint32(e)+44)
if bW!=0{goto b
}
B= *_i64(a,uint32(c)+8)
cm= *_i64(a,uint32(c))
if B!=cm{goto am
}
bY= *_i32(a,uint32(c)+16)
bZ=Fn22857(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{goto c
}
if B==0{goto an
}
ae=B<<1
ao:X=Fn22861(m,bY,ae*24)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if X==0{goto c
}
*_i64(a,uint32(c))=ae
*_i32(a,uint32(c)+16)=X
cn= *_i64(a,uint32(c)+8)
y=X
aY=cn
ap:Y=24
*_i64(a,uint32(y+base.I32_wrap_i64(aY)*Y))=aM
b2= *_i32(a,uint32(c)+8)
*_i64(a,uint32(y+b2*Y)+8)=aQ
aZ= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+8)=aZ+1
aC=y+base.I32_wrap_i64(aZ)*Y
*_i32(a,uint32(aC)+20)=0
*_i32(a,uint32(aC)+16)=O
goto b
N:aR= *_i64(a,uint32(c)+32)
if aR<=0{goto b
}
O=0
P=c+56
aS=aR
aq:av= *_i32(a,uint32(P))
bB= *_i32(a,uint32(av)+156)
if bB-1==l3{goto ar
}
as:aT=aS-1
if aT!=0{O=O+1
P=P+4
aS=aT
goto aq
}
goto b
ar:bC= *_i32(a,uint32(av)+152)
Q=0
if l3==Q{U=Q
goto q
}
R=l2
S=bC+1
aw=l3
at:ax=int32(*_u8(a,uint32(R)))
ay=int32(*_u8(a,uint32(S)))
if ax==ay{goto au
}
U=ax-ay
q:if U==0{goto al
}
goto as
au:T=1
az=aw-T
if az!=0{R=R+T
S=S+T
aw=az
goto at
}
U=Q
goto q
O:bE=Fn22857(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE!=0{goto i
}
bG= *(*int32)(unsafe.Add(a,_consts[118]))
if bG!=0{goto av
}
bU= *(*int32)(unsafe.Add(a,_consts[119]))
aB=m.T0[bU].(func(*base.Module,int32)int32)(m,136)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if aB!=0{k=aB
goto h
}
i: *_i32(a,uint32(e)+44)=7
goto P
av:bH= *(*int32)(unsafe.Add(a,_consts[120]))
aA=m.T0[bH].(func(*base.Module,int32)int32)(m,136)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *(*int32)(unsafe.Add(a,_consts[121]))
if uint32(bJ)<=135{goto aw
}
ax:aU= *(*int64)(unsafe.Add(a,_consts[122]))
if aU<=0{goto j
}
aV=base.I64_extend_i32_s(aA)
aW=int64(*(*uint32)(unsafe.Add(a,_consts[123])))
if aU-aV<=aW{goto ay
}
*(*int32)(unsafe.Add(a,_consts[124]))=0
j:bK= *(*int32)(unsafe.Add(a,_consts[119]))
x=m.T0[bK].(func(*base.Module,int32)int32)(m,aA)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if x==0{goto i
}
bM= *(*int32)(unsafe.Add(a,_consts[125]))
bN=m.T0[bM].(func(*base.Module,int32)int32)(m,x)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *(*int32)(unsafe.Add(a,_consts[123]))
V=bN+bP
*(*int32)(unsafe.Add(a,_consts[123]))=V
bQ= *(*int32)(unsafe.Add(a,_consts[126]))
if uint32(bQ)<uint32(V){goto az
}
aA:bR=28166884
bS= *(*int32)(unsafe.Add(a,_consts[127]))
W=bS+1
*(*int32)(unsafe.Add(a,_consts[127]))=W
bT= *(*int32)(unsafe.Add(a,_consts[128]))
if uint32(W)<=uint32(bT){k=x
goto h
}
*(*int32)(unsafe.Add(a,_consts[128]))=W
k=x
goto h
aw: *(*int32)(unsafe.Add(a,_consts[121]))=136
goto ax
ay: *(*int32)(unsafe.Add(a,_consts[124]))=1
aX= *(*int64)(unsafe.Add(a,_consts[129]))
if aX==0{goto j
}
if aW<aX-aV{goto j
}
goto i
az: *(*int32)(unsafe.Add(a,_consts[126]))=V
goto aA
am:bX= *_i32(a,uint32(c)+16)
y=bX
aY=B
goto ap
an:ae=64
goto ao
n: *_i32(a,uint32(e)+44)=7
goto m
Q:b5= *_i32(a,uint32(b)+16)
z=b5
a0=C
goto T
R:af=64
goto S
U:cb= *_i32(a,uint32(b)+20)
aI=cb
aJ=aF
goto Y
V:aH=ab
goto W
Z:base.MemoryCopy(m,aI+aJ,l2,l3)
goto aa
}
func Fn24214(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var s,ak,al,am,b,an,G,H,ao,ap,t,aq,ar,j,as,at int32
var au,av,aw,ax,ay,h,az,f,I,aA,J,K,aB,L,aC,aD int32
var N,O,P,aE,aF,aG,Q,aH,aI,R,aJ,aK,k,aL,S,g int32
var c,d,u,aM,T,aN,v,aO,aP,aQ,aR,aS,l,aT,aU,aV int32
var aW,aX,w,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,x,a9 int32
var ba,U,n,bb,i,V,W,e,X,o,p,Y,y,z,Z,q int32
var A,B,C,bc,bd,aa,D,ab,ac,r,ad,E,ae,be,bf,af int32
var bg,bh,bi,bj,bk,bl,ag,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw int32
var bx,by,ah,bz,bA,bB,bC,bD,bE,bF,bG,F int64
var ai,aj float32
_,_,_,_=a3,a5,br,bt
s=0
ak=m.G0
al=m.G4
if ak-al<65536{goto l
}
am=m.G0
b=am-112
m.G0=b
an= *_i32(a,uint32(l0)+40)
if an!=0{goto b
}
G= *_i32(a,uint32(l0)+20)
if G==0{goto m
}
t=G
n:aq=Fn23021(m,t,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto h
}
j= *_i32(a,uint32(t)+100)
as=int32(*_u8(a,uint32(j)+17))
if as&144!=0{goto o
}
au=4
*_u16(a,uint32(j)+16)=uint16(au)
*_i64(a,uint32(j))=l3
h:av= *_i32(a,uint32(l0)+20)
aw=Fn22901(m,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=100{g=s
c=s
goto d
}
ay= *_i32(a,uint32(l0)+20)
h=Fn23017(m,ay,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f= *_i32(a,uint32(l0)+20)
if f!=0{goto p
}
aH=Fn22979(m,24564760)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
R=aH
q:aJ=Fn22857(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto r
}
s: *_i32(a,uint32(l0)+40)=7
S=0
g=S
c=S
d:d= *_i32(a,uint32(l0)+20)
if d==0{goto t
}
u= *_i32(a,uint32(d))
by= *_i64(a,uint32(d)+136)
if 0<by{goto u
}
v:T=Fn22911(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
v=0
*_i32(a,uint32(d)+36)=v
aO=1
*_u8(a,uint32(d)+151)=uint8(aO)
ah=0
*_i64(a,uint32(d)+40)=ah
aP=65282
*_u16(a,uint32(d)+148)=uint16(aP)
*_i64(a,uint32(d)+28)= -4294967295
*_i64(a,uint32(d)+64)=ah
*_i32(a,uint32(d)+48)=v
if T==v{goto w
}
x:aR=Fn22912(m,u,T)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
l=aR
i:aT= *_i32(a,uint32(l0)+40)
if aT!=0{goto e
}
*_i32(a,uint32(l0)+40)=l
if c!=0{goto e
}
if l!=0{goto e
}
*_i64(a,uint32(b))=l3
Fn24213(m,l0,8907506,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=b+112
return
l:base.Wasm_trap_unreachable()
for{}
m:bx= *_i64(a,uint32(l0)+4)
*_i64(a,uint32(b)+96)=bx
H=Fn24212(m,l0,9335158,b+96)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l0)+20)=H
ap= *_i32(a,uint32(l0)+40)
if ap!=0{goto b
}
t=H
goto n
a:return
o:Fn22916(m,j,l3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto h
p:I= *_i32(a,uint32(f)+120)
if I!=0{goto y
}
z:J= *_i32(a,uint32(f))
K=25
*_i32(a,uint32(J)+64)=K
Fn22921(m,J,K)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
L=24564760
A:aC=Fn22979(m,L)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
N= *_i32(a,uint32(f))
O= *_i32(a,uint32(f)+36)
if O==0{goto B
}
C:aF=Fn22912(m,N,O)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Q=aF
D: *_i32(a,uint32(f)+36)=Q
R=aC
goto q
y:aA=int32(*_u16(a,uint32(f)+144))
if aA!=0{L=I
goto A
}
goto z
B:P=0
aE=int32(*_u8(a,uint32(N)+87))
if aE==P{Q=P
goto D
}
goto C
E:if h==0{g=h
c=k
goto d
}
base.MemoryCopy(m,k,R,h)
g=h
c=k
goto d
r:k=Fn22859(m,base.I64_extend_i32_s(h))
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if k!=0{goto E
}
goto s
t:l=0
goto i
u:Fn22910(m,u,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto v
w:aQ=int32(*_u8(a,uint32(u)+87))
if aQ==0{l=0
goto i
}
goto x
e:if c==0{goto b
}
if g<=3{goto F
}
if l2!=0{x=l1
goto j
}
aW=int32(*_u8(a,uint32(c)+1))
aX=int32(*_u8(a,uint32(c)))
w=aW|aX<<8
if uint32(w)<41{x=w
goto j
}
*_i32(a,uint32(b)+32)=w
Fn24213(m,l0,9537441,b+32)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *(*int32)(unsafe.Add(a,_consts[118]))
if aZ!=0{goto G
}
H:a7= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[a7].(func(*base.Module,int32))(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
c:bn= *(*int32)(unsafe.Add(a,_consts[118]))
if bn!=0{goto I
}
J:bv= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[bv].(func(*base.Module,int32))(m,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
F: *_i32(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=l3
Fn24213(m,l0,9518235,b+16)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto c
j:a9=int32(*_u8(a,uint32(c)+3))
ba=int32(*_u8(a,uint32(c)+2))
U=8
n=a9|ba<<(uint(U)%32)
bb= *_i32(a,uint32(l0)+16)
if n*(bb<<3+U)|4<=g{goto K
}
*_i32(a,uint32(b)+60)=g
*_i32(a,uint32(b)+56)=n
*_i64(a,uint32(b)+48)=l3
Fn24213(m,l0,9518269,b+48)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto c
G:a0= *(*int32)(unsafe.Add(a,_consts[125]))
a1=m.T0[a0].(func(*base.Module,int32)int32)(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=28166848
a4= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=a4-a1
a5=28166884
a6= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=a6-1
goto H
K:if n==0{goto c
}
i=s
L:V= *_i32(a,uint32(l0)+16)
W=8
e=c+(V<<3+W)*i
bz=int64(*_u8(a,uint32(e+5)))
bA=int64(*_u8(a,uint32(e+4)))
bB=int64(*_u8(a,uint32(e+6)))
bC=int64(*_u8(a,uint32(e+7)))
bD=int64(*_u8(a,uint32(e+W)))
bE=int64(*_u8(a,uint32(e+9)))
bF=int64(*_u8(a,uint32(e+10)))
bG=int64(*_u8(a,uint32(e+11)))
if 0<V{goto M
}
N:F=bz<<48|bA<<56|bB<<40|bC<<32|bD<<24|bE<<16|bF<<8+bG
if x!=0{goto O
}
Fn24216(m,l0,1,F,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=bl+1
P:ag=i+1
if ag!=n{i=ag
goto L
}
goto c
M:X=0
o=X
p=X
Q:Y=o+e
y=16
z= *_i32(a,uint32(Y+y))
Z= -16711936
q=8
A=int32(uint32((z^base.I32_rotr(z,y))&Z)>>(uint(q)%32))^base.I32_rotr(z,q)
ai=base.F32_reinterpret_i32(A)
B= *_i32(a,uint32(Y+12))
C=int32(uint32((B^base.I32_rotr(B,y))&Z)>>(uint(q)%32))^base.I32_rotr(B,q)
aj=base.F32_reinterpret_i32(C)
bc= *_i32(a,uint32(l0)+12)
if bc!=0{goto R
}
if base.F32_lt(ai,aj)==0{goto k
}
S: *_i64(a,uint32(b)+88)=l3
*_i32(a,uint32(b)+84)=i
*_i32(a,uint32(b)+80)=p
Fn24213(m,l0,8474251,b+80)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
k:if l2==0{goto f
}
aa=l2+o
D= *_i32(a,uint32(aa))
ab=16
ac= -16711936
r=8
ad=int32(uint32((D^base.I32_rotr(D,ab))&ac)>>(uint(r)%32))^base.I32_rotr(D,r)
E= *_i32(a,uint32(aa+4))
ae=int32(uint32((E^base.I32_rotr(E,ab))&ac)>>(uint(r)%32))^base.I32_rotr(E,r)
be= *_i32(a,uint32(l0)+12)
if be!=0{goto T
}
if base.F32_lt(aj,base.F32_reinterpret_i32(ad))!=0{goto g
}
if base.F32_gt(ai,base.F32_reinterpret_i32(ae))==0{goto f
}
g: *_i64(a,uint32(b)+72)=l3
*_i32(a,uint32(b)+68)=i
*_i32(a,uint32(b)+64)=p
Fn24213(m,l0,8485795,b- -64)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
f:af=p+1
bg= *_i32(a,uint32(l0)+16)
if af<bg{o=o+8
p=af
goto Q
}
goto N
R:if A<C{goto S
}
goto k
T:if C<ad{goto g
}
if ae<A{goto g
}
goto f
O:Fn24216(m,l0,0,F,l3)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn24214(m,l0,x-1,e+12,F)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bj+1
goto P
I:bo= *(*int32)(unsafe.Add(a,_consts[125]))
bp=m.T0[bo].(func(*base.Module,int32)int32)(m,c)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=28166848
bs= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=bs-bp
bt=28166884
bu= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=bu-1
goto J
}
func Fn26087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aR,aS,aT,b,x,aU,aV,P,d,aW,aX,y,aY,aZ,a0,Q int32
var a1,R,a2,S,a3,f,T,a4,U,i,a5,a6,V,z,a7,W int32
var X,a8,p,Y,a9,A,Z,ba,bb,B,bc,j,bd,be,aa,C int32
var bf,ab,ac,bg,q,ad,bh,ae,bi,bj,bk,bl,af,k,bm,bn int32
var ag,D,bo,ah,ai,bp,r,aj,bq,br,bs,bt,bu,bv,ak,l int32
var bw,bx,al,E,by,am,an,bz,s,ao,bA,ap,aq,g,F,G int32
var ar,n,H,as,at,bB,bC,bD,c,au,av,bE,bF,aw,ax,ay int32
var az,aA,bG,bH,t,aB,aC,aD,bI,bJ,bK,u,aE,bL,aF,o int32
var bM,bN,aG,I,bO,aH,aI,bP,v,aJ,bQ,bR,aK,aL,bS,J int32
var bT,aM,K,bU,bV,bW,bX,L,bY,bZ,aN,b0,w,b1,b2,b3 int32
var b4,b5,aO,aP,b6,aQ,b7,b8,b9,ca,cb,cc,h,cd,ce,cf int32
var cg,ch,ci,e int32
var N,cj,ck,O int64
aR=m.G0
aS=m.G4
if aR-aS<65536{goto p
}
aT=m.G0
b=aT-144
m.G0=b
x= *_i32(a,uint32(l0)+4)
aU= *_i32(a,uint32(x))
if aU==0{goto q
}
aq=x
r:g=l1
F=aq
G=255
s:ar=F+32
n=0
H=F+4
if H==n{c=n
goto c
}
if ar==0{c=n
goto c
}
as= *_i32(a,uint32(H)+4)
if as==0{c=n
goto c
}
at= *_i32(a,uint32(H)+24)
if at==0{c=n
goto c
}
bB= *_i32(a,uint32(as)+36)
bC=m.T0[bB].(func(*base.Module,int32,int32)int32)(m,at,ar)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
c=bC
c:if c!=0{goto t
}
if g==0{goto u
}
az= *_i32(a,uint32(l0)+4)
aA=0
*_i32(a,uint32(az)+32)=aA
bG= *_i32(a,uint32(g))
bH= *_i32(a,uint32(g)+4)
t=az+4
if t==aA{aE=8
goto v
}
aB=1
aC= *_i32(a,uint32(t)+4)
if aC==0{u=aB
goto f
}
aD= *_i32(a,uint32(t)+24)
if aD==0{u=aB
goto f
}
bI= *_i32(a,uint32(aC)+32)
bJ=m.T0[bI].(func(*base.Module,int32,int32,int32,int32)int32)(m,aD,bG,bH,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
u=bJ
f: *_i32(a,uint32(t)+8)=u
aE=u
v:if aE!=0{goto w
}
bR=int32(*_u8(a,uint32(g)+36))
aK=0
aL=bR
x:bS= *_i32(a,uint32(l0)+4)
g=aK
F=bS
G=aL
goto s
p:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+144
return e
q: *_i64(a,uint32(b)+132)=0
*_i32(a,uint32(b)+140)=1
aV= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+128)=aV
P=8
d=x+4
if d!=0{goto y
}
if d==0{T=P
goto z
}
f=P
d: *_i32(a,uint32(d)+8)=f
T=f
z:if T!=0{goto A
}
A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(A))=1
Z= *_i32(a,uint32(l0)+16)
if Z==0{ae=A
goto g
}
*_i32(a,uint32(b)+96)=Z
ba=Fn26095(m,A+4,296,b+96)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
B= *_i32(a,uint32(l0)+4)
if ba==0{ae=B
goto g
}
bc= *_i32(a,uint32(l0)+8)
j=B+4
if j==0{goto B
}
bd= *_i32(a,uint32(j)+8)
be=Fn26091(m,bd)
a=m.M
aa=be
C:C=0
if j==C{q=C
goto h
}
bf= *_i32(a,uint32(j)+8)
if bf==0{q=C
goto h
}
ab= *_i32(a,uint32(j)+24)
if ab!=0{goto D
}
ac=B+16
E:bg= *_i32(a,uint32(ac))
q=bg
h: *_i32(a,uint32(b)+84)=aa
*_i32(a,uint32(b)+80)=9539806
if q!=0{goto F
}
ad=8797191
G: *_i32(a,uint32(b)+88)=ad
Fn25952(m,bc,8623177,b+80)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
e=0
goto b
y:aW= *(*int32)(unsafe.Add(a,_consts[131]))
if aW!=7{goto H
}
aX=int32(*(*uint8)(unsafe.Add(a,_consts[132])))
if aX&1==0{goto I
}
y=0
*_i32(a,uint32(d)+24)=y
N=0
*_i64(a,uint32(d)+16)=N
*_i64(a,uint32(d)+8)=N
*_i64(a,uint32(d))=N
aY=25027120
aZ= *(*int32)(unsafe.Add(a,_consts[133]))
*_i32(a,uint32(d)+20)=b+128
*_i32(a,uint32(d)+4)=aY
*_i32(a,uint32(d)+16)=y
*_i32(a,uint32(d))=aZ
a0= *(*int32)(unsafe.Add(a,_consts[134]))
Q=m.T0[a0].(func(*base.Module,int32)int32)(m,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if Q==0{f=y
goto d
}
R= *_i32(a,uint32(d)+24)
if R!=0{goto J
}
S=0
K: *_i32(a,uint32(d)+12)=S
Fn26094(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
f=Q
goto d
H:f=3
goto d
I:f=4
goto d
a:return 0
J:a2= *_i32(a,uint32(R))
S=a2
goto K
A:a4= *_i32(a,uint32(l0)+8)
U= *_i32(a,uint32(l0)+4)
i=U+4
if i==0{goto L
}
a5= *_i32(a,uint32(i)+8)
a6=Fn26091(m,a5)
a=m.M
V=a6
M:z=0
if i==z{p=z
goto i
}
a7= *_i32(a,uint32(i)+8)
if a7==0{p=z
goto i
}
W= *_i32(a,uint32(i)+24)
if W!=0{goto N
}
X=U+16
O:a8= *_i32(a,uint32(X))
p=a8
i: *_i32(a,uint32(b)+116)=V
*_i32(a,uint32(b)+112)=9551879
if p!=0{goto P
}
Y=8797191
Q: *_i32(a,uint32(b)+120)=Y
Fn25952(m,a4,8623177,b+112)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
e=0
goto b
L:V=8659884
goto M
N:X=W
goto O
P:Y=p
goto Q
g:bi= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=bi
bj=Fn26095(m,ae+4,280,b- -64)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto R
}
br= *_i32(a,uint32(l0)+4)
bs=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b)+32)=bs
bt=Fn26095(m,br+4,279,b+32)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{goto S
}
ap= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ap)+32)=0
aq=ap
goto r
B:aa=8659884
goto C
D:ac=ab
goto E
F:ad=q
goto G
R:bl= *_i32(a,uint32(l0)+8)
af= *_i32(a,uint32(l0)+4)
k=af+4
if k==0{goto T
}
bm= *_i32(a,uint32(k)+8)
bn=Fn26091(m,bm)
a=m.M
ag=bn
U:D=0
if k==D{r=D
goto j
}
bo= *_i32(a,uint32(k)+8)
if bo==0{r=D
goto j
}
ah= *_i32(a,uint32(k)+24)
if ah!=0{goto V
}
ai=af+16
W:bp= *_i32(a,uint32(ai))
r=bp
j: *_i32(a,uint32(b)+52)=ag
*_i32(a,uint32(b)+48)=9540933
if r!=0{goto X
}
aj=8797191
Y: *_i32(a,uint32(b)+56)=aj
Fn25952(m,bl,8623177,b+48)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
e=0
goto b
T:ag=8659884
goto U
V:ai=ah
goto W
X:aj=r
goto Y
S:bv= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l0)+4)
l=ak+4
if l==0{goto Z
}
bw= *_i32(a,uint32(l)+8)
bx=Fn26091(m,bw)
a=m.M
al=bx
aa:E=0
if l==E{s=E
goto k
}
by= *_i32(a,uint32(l)+8)
if by==0{s=E
goto k
}
am= *_i32(a,uint32(l)+24)
if am!=0{goto ab
}
an=ak+16
ac:bz= *_i32(a,uint32(an))
s=bz
k: *_i32(a,uint32(b)+20)=al
*_i32(a,uint32(b)+16)=9539762
if s!=0{goto ad
}
ao=8797191
ae: *_i32(a,uint32(b)+24)=ao
Fn25952(m,bv,8623177,b+16)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
e=0
goto b
Z:al=8659884
goto aa
ab:an=am
goto ac
ad:ao=s
goto ae
e:ck= *_i64(a,uint32(c)+40)
*_i64(a,uint32(l4))=ck
b1= *_i32(a,uint32(c)+36)
*_i32(a,uint32(l4)+8)=b1
b2= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l4)+20)=b2
b3= *_i32(a,uint32(c)+4)
*_u16(a,uint32(l4)+76)=uint16(b3)
b4= *_i32(a,uint32(c)+8)
*_u16(a,uint32(l4)+78)=uint16(b4)
b5= *_i32(a,uint32(c)+12)
*_u16(a,uint32(l4)+80)=uint16(b5)
aO= *_i32(a,uint32(c)+16)
if aO!=0{goto af
}
aP=w
ag: *_i32(a,uint32(l4)+12)=aP
b6= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l4)+16)=base.B2i32(b6!=0)
aQ=1
b7= *_i32(a,uint32(l4)+12)
if b7==0{goto ah
}
b8= *_i32(a,uint32(l4)+48)
if b8!=0{goto ai
}
aj: *_i32(a,uint32(l4)+48)=0
O=0
*_i64(a,uint32(l4)+40)=O
*_i64(a,uint32(l4)+32)=O
*_i64(a,uint32(l4)+24)=O
ah:cc= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(cc)+36)
cd= *_i32(a,uint32(h)+64)
*_i32(a,uint32(l4)+24)=cd
ce= *_i32(a,uint32(h)+76)
*_i32(a,uint32(l4)+36)=ce
if aO!=0{goto ak
}
cf= *_i32(a,uint32(h)+80)
*_i32(a,uint32(l4)+40)=cf
cg= *_i32(a,uint32(h)+68)
*_i32(a,uint32(l4)+28)=cg
ch= *_i32(a,uint32(h)+84)
*_i32(a,uint32(l4)+44)=ch
ci= *_i32(a,uint32(h)+72)
*_i32(a,uint32(l4)+32)=ci
*_i32(a,uint32(l4)+48)=0
e=aQ
goto b
l:w=1
goto e
m:w=2
goto e
al:switch ay-2306{case 0:w=aw
goto e
default:e=ax
goto b
case 3:goto m
case 4:goto l
}
n:cj= *_i64(a,uint32(K)+40)
*_i64(a,uint32(l4))=cj
bU= *_i32(a,uint32(K)+36)
*_i32(a,uint32(l4)+8)=bU
bV= *_i32(a,uint32(l4)+60)
if bV!=0{goto am
}
an: *_i32(a,uint32(l4)+60)=0
*_i64(a,uint32(l4)+52)=0
bX= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(bX)+36)
bY= *_i32(a,uint32(L)+76)
*_i32(a,uint32(l4)+56)=bY
bZ= *_i32(a,uint32(L)+24)
aN=0
*_i32(a,uint32(l3))=base.B2i32(bZ==aN)
b0= *_i32(a,uint32(L)+64)
*_i32(a,uint32(l4)+52)=b0
*_i32(a,uint32(l4)+60)=aN
e=1
goto b
u:J=0
if l2==J{e=J
goto b
}
bT= *_i32(a,uint32(l0)+4)
aM= *_i32(a,uint32(bT)+36)
if aM==0{e=J
goto b
}
K=aM
goto n
t:au=255
av=G&au
if av!=au{goto ao
}
ap:bF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bF)+36)=c
if l2!=0{K=c
goto n
}
aw=3
ax=0
ay= *_i32(a,uint32(c))
switch ay-258{case 0:w=aw
goto e
case 1,2:e=ax
goto b
case 3:goto m
case 4:goto l
default:goto al
}
ao:bE= *_i32(a,uint32(c)+100)
if bE!=av{aK=g
aL=G
goto x
}
goto ap
w:bL= *_i32(a,uint32(l0)+8)
aF= *_i32(a,uint32(l0)+4)
o=aF+4
if o==0{goto aq
}
bM= *_i32(a,uint32(o)+8)
bN=Fn26091(m,bM)
a=m.M
aG=bN
ar:I=0
if o==I{v=I
goto o
}
bO= *_i32(a,uint32(o)+8)
if bO==0{v=I
goto o
}
aH= *_i32(a,uint32(o)+24)
if aH!=0{goto as
}
aI=aF+16
at:bP= *_i32(a,uint32(aI))
v=bP
o: *_i32(a,uint32(b)+4)=aG
*_i32(a,uint32(b))=9556568
if v!=0{goto au
}
aJ=8797191
av: *_i32(a,uint32(b)+8)=aJ
Fn25952(m,bL,8623177,b)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
e=0
goto b
aq:aG=8659884
goto ar
as:aI=aH
goto at
au:aJ=v
goto av
am:bW= *_i32(a,uint32(l4)+52)
Fn38023(m,bW)
a=m.M
goto an
af:aP=4
goto ag
ai:b9= *_i32(a,uint32(l4)+24)
Fn38023(m,b9)
a=m.M
ca= *_i32(a,uint32(l4)+28)
Fn38023(m,ca)
a=m.M
cb= *_i32(a,uint32(l4)+32)
Fn38023(m,cb)
a=m.M
goto aj
ak: *_i32(a,uint32(l4)+48)=0
e=aQ
goto b
}
func Fn30268(m*base.Module,l0 int32){a:=m.M
var aJ,aK,aL,aM,R,S,T,aN,x,U,h,V,W,aO,aP,aQ int32
var aR,p,aS,X,Y,aT,aU,Z,aV,aa,c,y,ab,q,ac,r int32
var s,aW,z,j,aX,A,k,aY,ad,ae,af,B,C,D,ag,ah int32
var ai,aj,aZ,a0,ak,a1,al,am,t,E,i,a2,a3,F,l,an int32
var u,a4,G,n,a5,H,o,a6,ao,ap,aq,I,J,K,ar,as int32
var at,au,a7,a8,av,a9,aw,b,L,N,d,ba,ax,O,bb,ay int32
var bc,bd,az,be,bf,bg,bh,aA,aB,bi,bj,aC,bk,bl int32
var aD,aE,v,aF,P,aG,aH,w,aI,Q int64
var e,f,g float64
_,_,_,_,_,_=aW,aX,aY,a4,a5,a6
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto e
}
aL=m.G0
m.G0=aL-32
aM= *_i32(a,uint32(l0)+60)
if 0<aM{goto f
}
g:bl=m.G0
m.G0=bl+32
return
e:base.Wasm_trap_unreachable()
for{}
f:R=l0+72
S= *_i32(a,uint32(l0)+360)
T=S+24
aN= *_i32(a,uint32(l0)+68)
x=aN
U=0
h:h= *_i32(a,uint32(x)+16)
if uint32(h)<=3{goto i
}
j:W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+24)=h
*_i32(a,uint32(W)+20)=52
aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO))
m.T0[aP].(func(*base.Module,int32))(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(R+h<<2))
p=aR
k:aS= *_i32(a,uint32(l0)+196)
switch aS{case 0:goto l
case 1:goto m
case 2:goto n
default:}
aB= *_i32(a,uint32(l0))
*_i32(a,uint32(aB)+20)=48
bi= *_i32(a,uint32(aB))
m.T0[bi].(func(*base.Module,int32))(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
b:aC=U+1
bk= *_i32(a,uint32(l0)+60)
if aC<bk{x=x+84
U=aC
goto h
}
goto g
i:V= *_i32(a,uint32(R+h<<2))
if V!=0{p=V
goto k
}
goto j
a:return
n:at=S+56+h<<2
au= *_i32(a,uint32(at))
if au==0{goto o
}
aw=au
p:b=aw
L=25652208
N=0
q:e=float64(1)
f= *_f64(a,uint32(L))
d=N+p
ba=int32(*_u16(a,uint32(d)))
g=float64(8)
*_f32(a,uint32(b))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(ba)),g)))
ax=16
O=8
bb=int32(*_u16(a,uint32(d+O)))
*_f32(a,uint32(b+ax))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(bb)),g)))
ay=4
bc=int32(*_u16(a,uint32(d+2)))
*_f32(a,uint32(b+ay))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(bc)),float64(1.387039845)),g)))
bd=int32(*_u16(a,uint32(d+ay)))
*_f32(a,uint32(b+O))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(bd)),float64(1.306562965)),g)))
az=12
be=int32(*_u16(a,uint32(d+6)))
*_f32(a,uint32(b+az))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(be)),float64(1.175875602)),g)))
bf=int32(*_u16(a,uint32(d+10)))
*_f32(a,uint32(b+20))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(bf)),float64(0.785694958)),g)))
bg=int32(*_u16(a,uint32(d+az)))
*_f32(a,uint32(b+24))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(bg)),float64(0.5411961)),g)))
bh=int32(*_u16(a,uint32(d+14)))
*_f32(a,uint32(b+28))=base.F32_demote_f64(base.F64_div(e,base.F64_mul(base.F64_mul(base.F64_mul(f,base.F64_convert_i32_u(bh)),float64(0.275899379)),g)))
aA=N+ax
if aA!=128{b=b+32
L=L+O
N=aA
goto q
}
goto b
m:ai=T+h<<2
aj= *_i32(a,uint32(ai))
if aj==0{goto r
}
al=aj
s:am=0
t=am
E=am
t:i=E+al
a2=int32(*_i16(a,uint32(t)+uint32(_consts[135])))
a3=int32(*_u16(a,uint32(t+p)))
F=int32(uint32(a2*a3+1024)>>11)
l=F&65535
if uint32(l)<=1{goto u
}
u=int32(uint32(l)>>1)
a4=base.B2i32(uint32(l)<256)
if uint32(l)<256{goto v
}
G=16
w:if uint32(l)<256{goto x
}
n=F
y:a5=base.B2i32(uint32(n&65535)<4096)
if uint32(n&65535)<4096{goto z
}
H=G
A:if uint32(n&65535)<4096{goto B
}
o=n
C:a6=base.B2i32(uint32(o&65535)<16384)
if uint32(o&65535)<16384{goto D
}
ao=H
E:if uint32(o&65535)<16384{goto F
}
ap=o
G:aq=ao-base.B2i32(0<=ap<<16)
I=aq+31
aG=int64(1)<<(uint(base.I64_extend_i32_u(I))%64)
aH=base.I64_extend_i32_u(l)
w=base.I64_div_u_s(aG,aH)
aI=aG-w*aH
if aI==0{goto H
}
if uint64(aI)<=uint64(base.I64_extend_i32_u(u)){goto I
}
J=I
Q=w+1
K=u
c: *_u32(a,uint32(i))=uint32(Q)
*_i32(a,uint32(i+512))=1
*_i32(a,uint32(i+256))=K
ar=J-32
J: *_i32(a,uint32(i+768))=ar
as=E+4
if as!=256{t=t+2
E=as
goto t
}
goto b
l:X=T+h<<2
Y= *_i32(a,uint32(X))
if Y==0{goto K
}
aa=Y
L:c=aa
y=0
M:ab=int32(*_u16(a,uint32(y+p)))
q=ab<<3
if q&65528==0{goto N
}
r=q&65535
s=int32(uint32(r)>>1)
aW=base.B2i32(uint32(r)<256)
if uint32(r)<256{goto O
}
z=16
P:if uint32(r)<256{goto Q
}
j=q
R:aX=base.B2i32(uint32(j&65535)<4096)
if uint32(j&65535)<4096{goto S
}
A=z
T:if uint32(j&65535)<4096{goto U
}
k=j
V:aY=base.B2i32(uint32(k&65535)<16384)
if uint32(k&65535)<16384{goto W
}
ad=A
X:if uint32(k&65535)<16384{goto Y
}
ae=k
Z:af=ad-base.B2i32(0<=ae<<16)
B=af+31
aD=int64(1)<<(uint(base.I64_extend_i32_u(B))%64)
aE=base.I64_extend_i32_u(q)&65535
v=base.I64_div_u_s(aD,aE)
aF=aD-v*aE
if aF==0{goto aa
}
if uint64(aF)<=uint64(base.I64_extend_i32_u(s)){goto ab
}
C=B
P=v+1
D=s
d: *_u32(a,uint32(c))=uint32(P)
*_i32(a,uint32(c+512))=1
*_i32(a,uint32(c+256))=D
ag=C-32
ac: *_i32(a,uint32(c+768))=ag
ah=y+2
if ah!=128{c=c+4
y=ah
goto M
}
goto b
K:aT= *_i32(a,uint32(l0)+4)
aU= *_i32(a,uint32(aT))
Z=m.T0[aU].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(X))=Z
aa=Z
goto L
N:ac=1
*_i32(a,uint32(c))=ac
*_i32(a,uint32(c+512))=ac
*_i32(a,uint32(c+256))=0
ag= -32
goto ac
O:z=8
goto P
Q:j=ab<<11
goto R
S:A=z-4
goto T
U:k=j<<4
goto V
W:ad=A-2
goto X
Y:ae=k<<2
goto Z
aa:C=af+30
P=int64(uint64(v)>>1)
D=s
goto d
ab:C=B
P=v
D=s|1
goto d
r:aZ= *_i32(a,uint32(l0)+4)
a0= *_i32(a,uint32(aZ))
ak=m.T0[a0].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(ai))=ak
al=ak
goto s
u:an=1
*_i32(a,uint32(i))=an
*_i32(a,uint32(i+512))=an
*_i32(a,uint32(i+256))=0
ar= -32
goto J
v:G=8
goto w
x:n=F<<8
goto y
z:H=G-4
goto A
B:o=n<<4
goto C
D:ao=H-2
goto E
F:ap=o<<2
goto G
H:J=aq+30
Q=int64(uint64(w)>>1)
K=u
goto c
I:J=I
Q=w
K=u+1
goto c
o:a7= *_i32(a,uint32(l0)+4)
a8= *_i32(a,uint32(a7))
av=m.T0[a8].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,256)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(at))=av
aw=av
goto p
}
func Fn30634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a0,r,a1,a2,h,s,b,j,I,a3,A,a4,B,C,a5,t int32
var a6,D,J,K,a7,a8,L,u,N,a9,ba,v,O,P,bb,bc int32
var k,bd,be,p,Q,R,bf,bg,l,S,T,U,bh,bi,V,w int32
var W,g,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,c,i,E,bj,d,au,F int32
var x,n,av,q,aw,o,ax,ay,az,G,H,aA,aB,bk,y,z int32
var aC,aD,e,f,bl,bm,aE,aF,aG,aH,aI,bn,bo,aJ,aK,aL int32
var aM,bp,bq,aN,aO,aP,br,bs,aQ,aR,aS,aT,bt,bu,aU,aV int32
var aW,bv,bw,aX,aY,bx,by,aZ int32
a0=m.G0
r=a0-448
m.G0=r
a1= *_i32(a,uint32(l0)+324)
a2= *_i32(a,uint32(l1)+80)
h=l2
s=0
for{b=s+r
j=s+a2
I=192
a3= *_i32(a,uint32(j+I))
A=96
a4=int32(*_i16(a,uint32(h+A)))
B=a3*a4
C= -64
a5= *_i32(a,uint32(j-C))
t=32
a6=int32(*_i16(a,uint32(h+t)))
D=a5*a6
J=(B+D)*9058
K=J+D*2237
a7=int32(*_i16(a,uint32(h)))
a8= *_i32(a,uint32(j))
L=13
u=a7*a8<<(uint(L)%32)|1024
N=128
a9= *_i32(a,uint32(j+N))
ba=int32(*_i16(a,uint32(h-C)))
v=a9*ba
O=u+v*10438
P=K+O
bb= *_i32(a,uint32(j+A))
bc=int32(*_i16(a,uint32(h+48)))
k=bb*bc
bd= *_i32(a,uint32(j+t))
be=int32(*_i16(a,uint32(h+16)))
p=bd*be
Q=(k+p)*10935
R=160
bf= *_i32(a,uint32(j+R))
bg=int32(*_i16(a,uint32(h+80)))
l=bf*bg
S=l+p
T=S*9810
U=224
bh= *_i32(a,uint32(j+U))
bi=int32(*_i16(a,uint32(h+112)))
V=bh*bi
w=V<<(uint(L)%32)
W=Q+p*-9232+T+w
g=11
*_i32(a,uint32(b+416))=(P-W)>>(uint(g)%32)
*_i32(a,uint32(b))=(P+W)>>(uint(g)%32)
X=J+B*-14084
Y=v*2578+u
Z=X+Y
aa=(k+l)*-1297-w
ab=Q+k*-3474+aa
*_i32(a,uint32(b+384))=(Z-ab)>>(uint(g)%32)
*_i32(a,uint32(b+t))=(Z+ab)>>(uint(g)%32)
ac=T+l*-19447+aa
ad=B*-11295+D*5027
ae=v*-7223+u
af=ad+ae
*_i32(a,uint32(b-C))=(ac+af)>>(uint(g)%32)
*_i32(a,uint32(b+352))=(af-ac)>>(uint(g)%32)
ag=p-k
ah=2
ai=(ag-l+V)<<(uint(ah)%32)
aj=(v*-11586+u)>>(uint(g)%32)
*_i32(a,uint32(b+A))=ai+aj
*_i32(a,uint32(b+320))=aj-ai
ak=(l-k)*11512
al=S*6164
am=ak+l*-13850+al+w
an=ae-ad
*_i32(a,uint32(b+N))=(am+an)>>(uint(g)%32)
*_i32(a,uint32(b+288))=(an-am)>>(uint(g)%32)
ao=ag*3826-w
ap=ao+(ak+k*5529)
aq=Y-X
*_i32(a,uint32(b+R))=(ap+aq)>>(uint(g)%32)
*_i32(a,uint32(b+256))=(aq-ap)>>(uint(g)%32)
ar=al+p*-8693+ao
as=O-K
*_i32(a,uint32(b+I))=(ar+as)>>(uint(g)%32)
*_i32(a,uint32(b+U))=(as-ar)>>(uint(g)%32)
at=s+4
if at!=t{h=h+ah
s=at
continue
}
break
break
}
c=a1+128
i=r
E=0
for{bj= *_i32(a,uint32(l3+E))
d=bj+l4
au= *_i32(a,uint32(i+28))
F=13
x=au<<(uint(F)%32)
n= *_i32(a,uint32(i+12))
av=4
q= *_i32(a,uint32(i+av))
aw=(n+q)*10935
o= *_i32(a,uint32(i+20))
ax=o+q
ay=ax*9810
az=x+(aw+q*-9232+ay)
G= *_i32(a,uint32(i+24))
H= *_i32(a,uint32(i+8))
aA=(G+H)*9058
aB=aA+H*2237
bk= *_i32(a,uint32(i))
y=bk<<(uint(F)%32)+131072
z= *_i32(a,uint32(i+16))
aC=y+z*10438
aD=aB+aC
e=18
f=1023
bl=int32(*_u8(a,uint32(c+int32(uint32(az+aD)>>(uint(e)%32))&f)))
*_u8(a,uint32(d))=uint8(bl)
bm=int32(*_u8(a,uint32(c+int32(uint32(aD-az)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+13)=uint8(bm)
aE=(n+o)*-1297-x
aF=aw+n*-3474+aE
aG=aA+G*-14084
aH=y+z*2578
aI=aG+aH
bn=int32(*_u8(a,uint32(c+int32(uint32(aF+aI)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+1)=uint8(bn)
bo=int32(*_u8(a,uint32(c+int32(uint32(aI-aF)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+12)=uint8(bo)
aJ=ay+o*-19447+aE
aK=G*-11295+H*5027
aL=z*-7223+y
aM=aK+aL
bp=int32(*_u8(a,uint32(c+int32(uint32(aJ+aM)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+2)=uint8(bp)
bq=int32(*_u8(a,uint32(c+int32(uint32(aM-aJ)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+11)=uint8(bq)
aN=q-n
aO=(au+(aN-o))<<(uint(F)%32)
aP=z*-11586+y
br=int32(*_u8(a,uint32(c+int32(uint32(aO+aP)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+3)=uint8(br)
bs=int32(*_u8(a,uint32(c+int32(uint32(aP-aO)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+10)=uint8(bs)
aQ=ax*6164
aR=(o-n)*11512
aS=aQ+(x+o*-13850+aR)
aT=aL-aK
bt=int32(*_u8(a,uint32(c+int32(uint32(aS+aT)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+4)=uint8(bt)
bu=int32(*_u8(a,uint32(c+int32(uint32(aT-aS)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+9)=uint8(bu)
aU=aN*3826-x
aV=aR+n*5529+aU
aW=aH-aG
bv=int32(*_u8(a,uint32(c+int32(uint32(aV+aW)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+5)=uint8(bv)
bw=int32(*_u8(a,uint32(c+int32(uint32(aW-aV)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+8)=uint8(bw)
aX=aQ+q*-8693+aU
aY=aC-aB
bx=int32(*_u8(a,uint32(c+int32(uint32(aX+aY)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+6)=uint8(bx)
by=int32(*_u8(a,uint32(c+int32(uint32(aY-aX)>>(uint(e)%32))&f)))
*_u8(a,uint32(d)+7)=uint8(by)
aZ=E+av
if aZ!=56{i=i+32
E=aZ
continue
}
break
break
}
m.G0=r+448
return
}
func Fn30637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aX,q,aY,g,aZ,a0,a1,I,f,a2,b,r,J,h,d,K int32
var L,s,a3,a4,a5,a6,a7,a8,a9,j,p,N,ba,x,bb,O int32
var bc,bd,P,Q,R,S,be,y,bf,T,bg,U,V,W,u,X int32
var Y,bh,z,Z,bi,bj,A,aa,ab,bk,bl,B,ac,bm,bn,C int32
var ad,ae,af,ag,k,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,D,E,bo,c,e,v,av,t,bp,bq,br,bs,bt int32
var bu,l,o,i,aw,ax,ay,az,aA,aB,aC,w,aD,F,aE,G int32
var aF,H,aG,aH,aI,aJ,n,bv,bw,aK,aL,aM,aN,aO,aP,bx int32
var by,aQ,aR,bz,bA,aS,aT,bB,bC,aU,aV,aW int32
aX=m.G0
q=aX-256
m.G0=q
aY= *_i32(a,uint32(l0)+324)
g=aY+4096
aZ= *_i32(a,uint32(l0)+420)
a0= *_i32(a,uint32(aZ)+124)
if a0==8{goto c
}
f=1
d:a2= *_i32(a,uint32(l1)+80)
b=l2
r=0
J=9
e:h=r+a2
d=r+q
K=int32(*_i16(a,uint32(b+16)))
L=int32(*_u16(a,uint32(b+32)))
if(K|L)&65535!=0{p=L
goto a
}
s=0
a3=int32(*_u16(a,uint32(b+48)))
if a3!=0{p=s
goto a
}
a4=int32(*_u16(a,uint32(b- -64)))
if a4!=0{p=s
goto a
}
a5=int32(*_u16(a,uint32(b+80)))
if a5!=0{p=s
goto a
}
a6=int32(*_u16(a,uint32(b+96)))
if a6!=0{p=s
goto a
}
a7=int32(*_u16(a,uint32(b+112)))
if a7!=0{p=s
goto a
}
a8= *_i32(a,uint32(h))
a9=int32(*_i16(a,uint32(b)))
j=a8*(f<<1*a9)
*_i32(a,uint32(d))=j
*_i32(a,uint32(d+192))=j
*_i32(a,uint32(d+160))=j
*_i32(a,uint32(d+128))=j
*_i32(a,uint32(d+96))=j
*_i32(a,uint32(d- -64))=j
*_i32(a,uint32(d+32))=j
ar=j
as=224
f: *_i32(a,uint32(q+(as+r)))=ar
at=1
au=J-at
if uint32(at)<uint32(au){b=b+2
r=r+4
J=au
goto e
}
D=l3
E=0
g:bo= *_i32(a,uint32(D))
c=bo+l4<<1
e=E+q
v= *_i32(a,uint32(e+4))
av= *_i32(a,uint32(e+8))
if v|av!=0{o=av
goto b
}
t=0
bp= *_i32(a,uint32(e+12))
if bp!=0{o=t
goto b
}
bq= *_i32(a,uint32(e+16))
if bq!=0{o=t
goto b
}
br= *_i32(a,uint32(e+20))
if br!=0{o=t
goto b
}
bs= *_i32(a,uint32(e+24))
if bs!=0{o=t
goto b
}
bt= *_i32(a,uint32(e+28))
if bt!=0{o=t
goto b
}
bu= *_i32(a,uint32(e))
l=int32(*_u16(a,uint32(g+int32(uint32(bu+8)>>3)&32766)))
*_u16(a,uint32(c)+12)=uint16(l)
*_u16(a,uint32(c)+10)=uint16(l)
*_u16(a,uint32(c)+8)=uint16(l)
*_u16(a,uint32(c)+6)=uint16(l)
*_u16(a,uint32(c)+4)=uint16(l)
*_u16(a,uint32(c)+2)=uint16(l)
*_u16(a,uint32(c))=uint16(l)
aU=l
aV=14
h: *_u16(a,uint32(c+aV))=uint16(aU)
aW=E+32
if aW!=256{D=D+4
E=aW
goto g
}
m.G0=q+256
return
c:a1= *_i32(a,uint32(l0)+212)
if a1==12{goto i
}
I=1
j:f=I
goto d
i:I=16
goto j
a:N=128
ba= *_i32(a,uint32(h+N))
x= -64
bb=int32(*_i16(a,uint32(b-x)))
O=ba*(f*bb)
bc= *_i32(a,uint32(h))
bd=int32(*_i16(a,uint32(b)))
P=bc*(f*bd)
Q=13
R=(O+P)<<(uint(Q)%32)
S=192
be= *_i32(a,uint32(h+S))
y=96
bf=int32(*_i16(a,uint32(b+y)))
T=be*(f*bf)
bg= *_i32(a,uint32(h-x))
U=bg*(f*base.I32_extend16_s(p))
V=(T+U)*4433
W=V+U*6270
u=2048
X=R+W+u
Y=32
bh= *_i32(a,uint32(h+Y))
z=bh*(f*K)
Z=224
bi= *_i32(a,uint32(h+Z))
bj=int32(*_i16(a,uint32(b+112)))
A=bi*(f*bj)
aa=(z+A)* -7373
ab=160
bk= *_i32(a,uint32(h+ab))
bl=int32(*_i16(a,uint32(b+80)))
B=bk*(f*bl)
ac=z+B
bm= *_i32(a,uint32(h+y))
bn=int32(*_i16(a,uint32(b+48)))
C=bm*(f*bn)
ad=C+A
ae=(ac+ad)*9633
af=ae+ac*-3196
ag=aa+z*12299+af
k=12
*_i32(a,uint32(d))=(X+ag)>>(uint(k)%32)
*_i32(a,uint32(d+Z))=(X-ag)>>(uint(k)%32)
ah=(P-O)<<(uint(Q)%32)
ai=V+T*-15137
aj=ah+ai+u
ak=(C+B)* -20995
al=ae+ad*-16069
am=ak+C*25172+al
*_i32(a,uint32(d+S))=(aj-am)>>(uint(k)%32)
*_i32(a,uint32(d+Y))=(aj+am)>>(uint(k)%32)
an=ah-ai+u
ao=ak+B*16819+af
*_i32(a,uint32(d+ab))=(an-ao)>>(uint(k)%32)
*_i32(a,uint32(d-x))=(ao+an)>>(uint(k)%32)
ap=R-W+u
aq=aa+A*2446+al
*_i32(a,uint32(d+y))=(ap+aq)>>(uint(k)%32)
ar=(ap-aq)>>(uint(k)%32)
as=N
goto f
b:i=16
aw= *_i32(a,uint32(e+i))
ax= *_i32(a,uint32(e))
ay=13
az=(aw+ax)<<(uint(ay)%32)
aA= *_i32(a,uint32(e+24))
aB=(aA+o)*4433
aC=aB+o*6270
w=65536
aD=az+aC+w
F= *_i32(a,uint32(e+28))
aE=(F+v)* -7373
G= *_i32(a,uint32(e+12))
aF=G+F
H= *_i32(a,uint32(e+20))
aG=H+v
aH=(aF+aG)*9633
aI=aH+aG*-3196
aJ=aE+v*12299+aI
n=32766
bv=int32(*_u16(a,uint32(g+int32(uint32(aD+aJ)>>(uint(i)%32))&n)))
*_u16(a,uint32(c))=uint16(bv)
bw=int32(*_u16(a,uint32(g+int32(uint32(aD-aJ)>>(uint(i)%32))&n)))
*_u16(a,uint32(c)+14)=uint16(bw)
aK=(ax-aw)<<(uint(ay)%32)
aL=aB+aA*-15137
aM=aK+aL+w
aN=(H+G)* -20995
aO=aH+aF*-16069
aP=aN+G*25172+aO
bx=int32(*_u16(a,uint32(g+int32(uint32(aM+aP)>>(uint(i)%32))&n)))
*_u16(a,uint32(c)+2)=uint16(bx)
by=int32(*_u16(a,uint32(g+int32(uint32(aM-aP)>>(uint(i)%32))&n)))
*_u16(a,uint32(c)+12)=uint16(by)
aQ=aK-aL+w
aR=aN+H*16819+aI
bz=int32(*_u16(a,uint32(g+int32(uint32(aQ+aR)>>(uint(i)%32))&n)))
*_u16(a,uint32(c)+4)=uint16(bz)
bA=int32(*_u16(a,uint32(g+int32(uint32(aQ-aR)>>(uint(i)%32))&n)))
*_u16(a,uint32(c)+10)=uint16(bA)
aS=az-aC+w
aT=aE+F*2446+aO
bB=int32(*_u16(a,uint32(g+int32(uint32(aS+aT)>>(uint(i)%32))&n)))
*_u16(a,uint32(c)+6)=uint16(bB)
bC=int32(*_u16(a,uint32(g+int32(uint32(aS-aT)>>(uint(i)%32))&n)))
aU=bC
aV=8
goto h
}
func Fn31165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var X,g,Y,Z,aa,ab,e,b,A,j,B,ac,c,ad,ae,C int32
var af,D,ag,ah,ai,E,F,aj,ak,al,s,am,an,ao,ap,aq int32
var t,ar,as,at,au,i,u,av,aw,ax,ay,v,az,aA,aB,w int32
var G,aC,aD,H,aE,I,aF,f,J,x,K,aG,L,aH,N,aI int32
var aJ,d,aK,O,P,Q,aL,R,aM,S,aN,T,aO,aP,p,aQ int32
var aR,U,aS,h,aT,aU,V,aV,k,q,aW,aX,aY,y,aZ,a0 int32
var a1,a2,a3,a4,a5,W,z,a6,a7,l int32
var n,r,o int64
_,_,_=at,az,aC
X=m.G0
g=X-16
m.G0=g
Y=Fn31166(m,l0,l1,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto m
}
n:V=0
if l2<V{l=V
goto d
}
if l2&65535!=0{goto o
}
k= *_i32(a,uint32(l1)+180)
if k==0{goto c
}
q= *_i32(a,uint32(l1)+176)
if q==0{goto c
}
aW=int32(*_u8(a,uint32(k)))
if aW|32!=105{goto c
}
aX=int32(*_u8(a,uint32(k)+1))
if aX|32!=115{goto c
}
aY=int32(*_u8(a,uint32(k)+2))
if aY|32!=111{goto c
}
y=k+3
aZ=Fn37990(m,y,9381354)
a=m.M
if aZ==0{goto h
}
a0=Fn37990(m,y,9363169)
a=m.M
if a0!=0{goto i
}
a1=int32(*_u8(a,uint32(q)))
if a1!=49{goto i
}
a2=int32(*_u8(a,uint32(q)+1))
if a2==0{goto h
}
i:a3=Fn37990(m,y,9421457)
a=m.M
if a3!=0{goto c
}
a4=Fn37990(m,q,9178472)
a=m.M
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+4)=l1
if a4!=0{goto j
}
p: *_i64(a,uint32(g)+8)=281489831782755
j:W=0
z=Fn30787(m,25737472,W,g+4,W)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if z==0{l=z
goto d
}
Fn31167(m,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
l=z
d:m.G0=g+16
return l
h: *_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+4)=l1
goto p
f:Fn31167(m,l1)
a=m.M
a5=m.ExcPending
if a5==0{l=2
goto d
}
a:return 0
m:Fn31167(m,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=m.G0
e=ab-16
m.G0=e
b=l1+132
if l0!=0{goto q
}
A=0
r:if A==0{goto s
}
j= *_i32(a,uint32(l0)+28)
B=Fn31482(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(e)+8)=B
if B!=0{goto e
}
n=0
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+32)=n
*_i64(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=n
*_i64(a,uint32(b))=n
*_i32(a,uint32(b)+28)=j
c=Fn30775(m,j,8276,e+8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(e)+8)
if ae==0{goto t
}
u:an= *_i32(a,uint32(l0)+8)
ao= *_i32(a,uint32(l0)+4)
ap=Fn30803(m,l0,ao-4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto v
}
w:w=2147483647
k:G=0
*_i32(a,uint32(b)+8)=G
*_i32(a,uint32(b)+4)=w
*_i32(a,uint32(b)+24)=20211
*_i32(a,uint32(b)+20)=20212
*_i32(a,uint32(b))=G
e:I= *_i32(a,uint32(e)+8)
m.G0=e+16
if I&255==7{goto f
}
if I!=0{goto x
}
y: *_i32(a,uint32(l1)+104)=b
*_i32(a,uint32(l1)+172)=l0
aT=Fn31166(m,b,l1,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto f
}
goto n
q:A=b
goto r
s: *_i32(a,uint32(e)+8)=40
goto e
t: *_i32(a,uint32(c))=l0
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c)+uint32(_consts[136]))=0
C=c+8264
*_i32(a,uint32(c)+uint32(_consts[137]))=C
af= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+8)=af
*_i32(a,uint32(c)+uint32(_consts[138]))=C
D=Fn31482(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if D!=0{s=D
goto l
}
ah= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+48)=20209
*_i32(a,uint32(c)+44)=20210
*_i32(a,uint32(c)+68)=ah
*_i32(a,uint32(c)+16)=0
*_i32(a,uint32(c)+12)=c+4168
ai= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+52)=ai
E=3
F=c+12
aj=Fn15006(m,F,-15)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{s=E
goto l
}
al= *_i32(a,uint32(F))
if al!=0{goto z
}
s=E
l: *_i32(a,uint32(e)+8)=s
Fn30730(m,j,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
z: *_i32(a,uint32(b)+12)=c
*_i32(a,uint32(e)+8)=0
goto u
A:aC=Fn15010(m,c+12)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
H=0
*_i32(a,uint32(c)+52)=H
r=0
*_i64(a,uint32(c)+44)=r
*_i64(a,uint32(c)+24)=r
*_i64(a,uint32(c))=r
*_i64(a,uint32(c)+8)=r
*_i32(a,uint32(c)+16)=H
Fn30730(m,j,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+4)=i
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+24)=20211
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b))=u
goto e
v:t=Fn30830(m,l0,e+12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(e)+12)
at=Fn30803(m,l0,an)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if as!=0{goto B
}
i=t
C:if uint32(i-1)<=40958{goto D
}
if i!=0{w=t
goto k
}
goto w
B:i=0
goto C
D:u=Fn30775(m,j,i,e+8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(e)+8)
if aw==0{goto E
}
F: *_i32(a,uint32(e)+8)=0
w=t
goto k
E:ax=Fn31485(m,c,0,u,i)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==i{goto A
}
v=0
az=Fn31485(m,c,v,v,v)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn30730(m,j,u)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto F
x:aF=m.G0
f=aF-16
m.G0=f
J=40
if b==0{h=J
goto b
}
if l0==0{h=J
goto b
}
x= *_i32(a,uint32(l0)+28)
K=Fn30803(m,l0,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if K!=0{h=K
goto b
}
L=Fn30801(m,l0,f+12,2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if L!=0{h=L
goto b
}
N=3
aI=int32(*_u8(a,uint32(f)+12))
if aI!=31{h=N
goto b
}
aJ=int32(*_u8(a,uint32(f)+13))
if aJ!=157{h=N
goto b
}
o=0
*_i64(a,uint32(b)+24)=o
*_i64(a,uint32(b))=o
*_i64(a,uint32(b)+8)=o
*_i64(a,uint32(b)+16)=o
*_i64(a,uint32(b)+32)=o
*_i32(a,uint32(b)+28)=x
*_i32(a,uint32(f)+8)=0
d=Fn30775(m,x,4292,f+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
O= *_i32(a,uint32(f)+8)
if O==0{goto G
}
H: *_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=9223372032559808512
*_i32(a,uint32(b)+24)=20213
*_i32(a,uint32(b)+20)=20214
h=O
b:m.G0=f+16
if h!=0{goto f
}
goto y
G: *_i32(a,uint32(d))=l0
*_i32(a,uint32(d)+4)=b
P=0
*_i32(a,uint32(d)+uint32(_consts[139]))=P
Q=d+4280
*_i32(a,uint32(d)+uint32(_consts[140]))=Q
aL= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+8)=aL
*_i32(a,uint32(d)+uint32(_consts[141]))=Q
R=Fn30803(m,l0,P)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if R!=0{p=R
goto g
}
S=Fn30801(m,l0,f+14,2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if S!=0{p=S
goto g
}
T=3
aO=int32(*_u8(a,uint32(f)+14))
if aO!=31{p=T
goto g
}
aP=int32(*_u8(a,uint32(f)+15))
if aP==157{goto I
}
p=T
g: *_i32(a,uint32(f)+8)=p
Fn30730(m,x,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(f)+8)
h=aR
goto b
I:U=0
base.MemoryFill(m,d+12,U,int32(172))
*_i32(a,uint32(d)+176)=l0
*_i32(a,uint32(d)+108)=64
*_i32(a,uint32(d)+100)=d+112
*_i32(a,uint32(d)+64)=9
aS= *_i32(a,uint32(l0)+28)
*_u8(a,uint32(d)+44)=uint8(U)
*_i64(a,uint32(d)+36)=0
*_i32(a,uint32(d)+180)=aS
*_i32(a,uint32(b)+12)=d
goto H
o:Fn31167(m,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
l=6
goto d
c: *_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+4)=l1
goto j
}
func Fn31613(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aq,b,C,ar,D,as,at,E,au,av,aw,ax,F,G,ay,H int32
var az,k,l,d,I,n,o,aA,J,e,K,L,p,N,O,aB int32
var P,Q,q,R,aC,S,aD,aE,aF,f,aG,aH,T,U,V,W int32
var aI,g,aJ,X,r,s,aK,aL,aM,Y,Z,t,aa,ab,u,v int32
var h,ac,w,x,aN,ad,i,ae,af,y,ag,ah,aO,ai,aj,z int32
var ak,aP,aQ,aR,aS,A,aT,aU,aV,aW,aX,al,aY,am,aZ,an int32
var ao,a0,c,a1,B,a2,ap,a3,j int32
aq=m.G0
b=aq-48
m.G0=b
C= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(l1))
if ar==0{goto i
}
if C!=0{goto j
}
k:aw= *_i32(a,uint32(l1)+12)
ax=int32(*_u8(a,uint32(aw)))
if ax&1!=0{goto d
}
F=0
*_i32(a,uint32(l2))=F
j=F
c:m.G0=b+48
return j
i:D=1
if C==D{goto l
}
m:E=0
n: *_i32(a,uint32(l2))=E
j=0
goto c
l:as= *_i32(a,uint32(l0)+12)
at= *_i32(a,uint32(as))
if at==1{E=D
goto n
}
goto m
d:G=Fn31612(m,b+32,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if G!=0{j=G
goto c
}
H=Fn31612(m,b+16,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if H==0{goto o
}
ap=H
p:Fn31597(m,b+32)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
j=ap
goto c
j:au= *_i32(a,uint32(l0)+12)
av=int32(*_u8(a,uint32(au)))
if av&1!=0{goto d
}
goto k
a:return 0
o:k=b+16
l=0
d= *_i32(a,uint32(k))
if d==l{goto q
}
I= *_i32(a,uint32(k)+12)
if d<=0{e=l
goto e
}
n=I
o=l
r:aA= *_i32(a,uint32(n))
if aA!=0{e=o
goto e
}
J=o+1
if d!=J{n=n+4
o=J
goto r
}
e=d
e:K=e*28
L= *_i32(a,uint32(I+e<<2))
if L&1==0{goto s
}
Q=K
t:q=Q
u:R=Fn31603(m,k,q,b+16,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if R!=0{B=R
goto f
}
S=1
if q&S!=0{goto v
}
f=S
w:aG= *_i32(a,uint32(b)+24)
if aG==1{goto x
}
V=f
y:W=Fn31608(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if W!=0{B=W
goto f
}
g=V
z:aJ= *_i32(a,uint32(b)+32)
if aJ==0{goto A
}
u=b+32
v=0
h= *_i32(a,uint32(u))
if h==v{goto B
}
ac= *_i32(a,uint32(u)+12)
if h<=0{i=v
goto g
}
w=ac
x=v
C:aN= *_i32(a,uint32(w))
if aN!=0{i=x
goto g
}
ad=x+1
if h!=ad{w=w+4
x=ad
goto C
}
i=h
g:ae=i*28
af= *_i32(a,uint32(ac+i<<2))
if af&1==0{goto D
}
aj=ae
E:z=aj
F:ak=Fn31603(m,u,z,b+32,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if ak!=0{c=ak
goto b
}
if z&1!=0{goto G
}
A=g
H:aT= *_i32(a,uint32(b)+40)
aU= *_i32(a,uint32(b)+44)
aV= *_i32(a,uint32(aU))
aW= *_i32(a,uint32(b)+28)
aX= *_i32(a,uint32(aW))
al=Fn31601(m,b+32,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if al!=0{c=al
goto b
}
*_i32(a,uint32(b)+8)=0
am=Fn31616(m,b+16,b,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if am!=0{c=am
goto b
}
if(aV+base.B2i32(aT==1))&aX&2!=0{goto I
}
an=A
J:ao=Fn31601(m,b,b+16)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if ao==0{g=an
goto z
}
c=ao
b:Fn31597(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
B=c
f:Fn31597(m,b+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ap=B
goto p
q:q=0
goto u
s:p=L
N=K
K:O=p&15
aB= *_i32(a,uint32(O<<2)+uint32(_consts[142]))
P=aB+N
if O==0{p=int32(uint32(p)>>4)
N=P
goto K
}
Q=P
goto t
v:aD= *_i32(a,uint32(l0)+12)
aE= *_i32(a,uint32(aD))
aF= *_i32(a,uint32(aE&7<<2)+uint32(_consts[143]))
f=aF
goto w
x:aH= *_i32(a,uint32(b)+40)
T=0
*_i32(a,uint32(b)+24)=T
if aH==1{goto L
}
U=f
M:V=U
goto y
L:U=T-f
goto M
A:X=0
r=b+16
s=1
aK= *_i32(a,uint32(r)+8)
if aK==s{t= -1
goto h
}
aL= *_i32(a,uint32(r))
if 1<aL{goto N
}
aM= *_i32(a,uint32(r)+12)
Y= *_i32(a,uint32(aM))
if uint32(s)<uint32(Y){t=1
goto h
}
if uint32(Y)<uint32(s){goto O
}
Z=0
P:t=Z
h:aa=t
Q:if aa!=0{goto R
}
ab=g
S: *_i32(a,uint32(l2))=ab
c=X
goto b
N:aa=1
goto Q
O:Z= -1
goto P
R:ab=X
goto S
B:z=0
goto F
D:y=af
ag=ae
T:ah=y&15
aO= *_i32(a,uint32(ah<<2)+uint32(_consts[142]))
ai=aO+ag
if ah==0{y=int32(uint32(y)>>4)
ag=ai
goto T
}
aj=ai
goto E
G:aQ= *_i32(a,uint32(b)+28)
aR= *_i32(a,uint32(aQ))
aS= *_i32(a,uint32(aR&7<<2)+uint32(_consts[143]))
A=aS*g
goto H
I:an=0-A
goto J
}
func Fn31671(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var D,bs,bt,bu,d,bv,ap,b,c,bw,j,bx,aq,by,bz,ar int32
var bA,t,bB,as,o,at,bC,bD,au,av,bE,bF,bG,bH,R,aw int32
var ax,bI,E,S,ay,bJ,bK,bL,bM,az,bN,bO,u,bP,bQ,F int32
var bR,aA,bS,T,bT,bU,bV,bW,bX,bY,k,bZ,h,U,G,aB int32
var aC,b0,b1,b2,aD,aE,aF,aG,V,aH,W,X,aI,v,aJ,Y int32
var b3,b4,b5,b6,aK,b7,H,b8,b9,w,e,ca,cb,i,cc,cd int32
var aL,p,aM,ce,cf,aN,aO,cg,ch,q,aP,ci,I,aQ,Z,cj int32
var ck,aR,cl,aS,cm,cn,co,cp,cq,cr,x,cs,ct,J,cu,cv int32
var aa,cw,cx,cy,cz,cA,cB,f,ab,cC,cD,g,ac,aT,l,aU int32
var aV,aW,ad,aX,K,aY,r,L,ae,af,aZ,cE,a0,N,ag,y int32
var a1,a2,z,ah,O,a3,A,a4,a5,a6,a7,a8,B,a9,cF,ba int32
var s,bb,cG,cH,cI,ai,bc,bd,cJ,P,be,cK,aj,Q,bf,bg int32
var cL,cM,cN,bh,bi,bj,bk,ak,bl,al,am,bm,C,bn,an,cO int32
var bo,cP,n,cQ,ao,cR,cS,cT,cU,bp,bq,br int32
D=0
bs=m.G0
bt=m.G4
if bs-bt<65536{goto y
}
bu=m.G0
d=bu-16
m.G0=d
bv= *_i32(a,uint32(l4))
if 0<bv{goto j
}
ap=0
*_i32(a,uint32(d)+12)=ap
*_i32(a,uint32(d)+8)=ap
b=d+8
c=d+12
bw=m.G0
j=bw-16
m.G0=j
bx=1
*_u8(a,uint32(j)+12)=uint8(bx)
aq= *(*int32)(unsafe.Add(a,_consts[144]))
*_i32(a,uint32(j)+8)=aq
Fn35364(m,aq)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l0)+4)
ar=Fn35263(m,bz,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if ar!=0{goto z
}
A:bO= *_i32(a,uint32(c))
if 0<bO{k=D
goto b
}
u= *_i32(a,uint32(l0)+40)
bP= *_i32(a,uint32(l1))
bQ= *_i32(a,uint32(bP)+16)
F=m.T0[bQ].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if F==0{goto B
}
aA=0
*_i32(a,uint32(F)+4)=aA
bS= *_i32(a,uint32(u)+4)
if bS==aA{goto C
}
D:bV= *_i32(a,uint32(l0)+4)
Fn35252(m,bV,F,u,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(c))
if 0<bX{k=D
goto b
}
bY= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=bY+1
k=D
b:bZ=int32(*_u8(a,uint32(j)+12))
if bZ==1{goto E
}
F:m.G0=j+16
if k!=0{goto G
}
b4= *_i32(a,uint32(c))
if 0<b4{goto c
}
b5= *_i32(a,uint32(l1))
b6= *_i32(a,uint32(b5)+20)
aK=m.T0[b6].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,c)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(b))=aK
if aK!=0{goto H
}
H= *_i32(a,uint32(l0)+40)
if H!=0{*_i32(a,uint32(b))=H
b8= *_i32(a,uint32(H)+8)
*_i32(a,uint32(H)+8)=b8+1
}
H:b9=m.G0
w=b9-16
m.G0=w
e= *(*int32)(unsafe.Add(a,_consts[144]))
Fn35364(m,e)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(l0)+4)
i=Fn35263(m,cb,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if i!=0{goto I
}
*_i32(a,uint32(w)+12)=0
cr= *_i32(a,uint32(c))
x= *_i32(a,uint32(b))
cs= *_i32(a,uint32(l1))
ct= *_i32(a,uint32(cs)+16)
J=m.T0[ct].(func(*base.Module,int32)int32)(m,l1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if J==0{goto d
}
*_i32(a,uint32(J)+4)=cr
cv= *_i32(a,uint32(x)+4)
if cv==0{goto J
}
K:cy= *_i32(a,uint32(l0)+4)
Fn35252(m,cy,J,x,w+12)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(w)+12)
if 0<cA{goto d
}
cB= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=cB+1
d:Fn35394(m,l0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
e:aj=0
Q= *_i32(a,uint32(e))
bf=Q&128
bg=Q&15
if bg==aj{al=aj
am=aj
goto f
}
cL=28255056
cM= *(*int32)(unsafe.Add(a,_consts[145]))
if cM!=cL{goto L
}
M:cN= *(*int32)(unsafe.Add(a,_consts[146]))
bh= *_i32(a,uint32(e)+4)
if cN!=bh&1073741823{goto k
}
if Q&3!=1{goto l
}
bi= *_i32(a,uint32(e)+20)
if bi==0{goto l
}
*_i32(a,uint32(e)+20)=bi-1
N:m.G0=w+16
an= *_i32(a,uint32(b))
if an==0{goto c
}
cO= *_i32(a,uint32(l0)+40)
if an!=cO{goto c
}
bo=an
O:Fn34825(m,bo)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(b))=0
c:n= *_i32(a,uint32(d)+8)
cQ= *_i32(a,uint32(d)+12)
if 0<cQ{goto m
}
ao= *_i32(a,uint32(l3))
if n==ao{goto m
}
if ao!=0{goto P
}
Q: *_i32(a,uint32(l3))=n
if n==0{goto n
}
cS= *_i32(a,uint32(n)+8)
*_i32(a,uint32(n)+8)=cS+1
R:Fn34825(m,n)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
n:cU= *_i32(a,uint32(l4))
bp=0
bq= *_i32(a,uint32(d)+12)
if bq<=bp{goto S
}
br=bp
T:if br!=0{goto j
}
*_i32(a,uint32(l4))=bq
j:m.G0=d+16
return
y:base.Wasm_trap_unreachable()
for{}
a:return
z:t=ar
U:bB= *_i32(a,uint32(t)+8)
as= *_i32(a,uint32(bB)+4)
o= *_i32(a,uint32(t)+4)
if o!=0{goto V
}
if as!=0{goto o
}
bF= *_i32(a,uint32(l0)+40)
if bF==0{goto p
}
o:bG= *_i32(a,uint32(t)+8)
bH= *_i32(a,uint32(bG)+4)
*_i32(a,uint32(c))=bH
R= *_i32(a,uint32(b))
if R==0{goto q
}
aw= *_i32(a,uint32(R)+8)
ax=1
*_i32(a,uint32(R)+8)=aw-ax
if aw!=ax{goto q
}
bI= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bI-1
q:E= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=E
if E==0{goto W
}
S=1
ay= *_i32(a,uint32(E)+8)
*_i32(a,uint32(E)+8)=ay+S
if ay!=0{k=S
goto b
}
bJ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bJ+1
k=S
goto b
p:bK= *(*int32)(unsafe.Add(a,_consts[147]))
Fn35363(m,bK,j+8)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(l0)+4)
az=Fn35263(m,bM,l1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if az!=0{t=az
goto U
}
goto A
V:at= *_i32(a,uint32(o)+8)
*_i32(a,uint32(o)+8)=at+1
if at==0{goto X
}
Y:bD= *_i32(a,uint32(l0)+40)
au= *_i32(a,uint32(o)+8)
av=1
*_i32(a,uint32(o)+8)=au-av
if au==av{goto Z
}
aa:if base.B2i32(as==0)&base.B2i32(o==bD)==0{goto o
}
goto p
X:bC= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bC+1
goto Y
Z:bE= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bE-1
goto aa
W:k=1
goto b
B: *_i32(a,uint32(c))=7
k=D
goto b
C: *_i32(a,uint32(u)+12)=l0
T=1
*_u8(a,uint32(F)+8)=uint8(T)
bT= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bT+T
bU= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bU+T
goto D
E:h= *_i32(a,uint32(j)+8)
U=0
G= *_i32(a,uint32(h))
aB=G&128
aC=G&15
if aC==U{W=U
X=U
goto g
}
b0=28255056
b1= *(*int32)(unsafe.Add(a,_consts[145]))
if b1!=b0{goto ab
}
ac:b2= *(*int32)(unsafe.Add(a,_consts[146]))
aD= *_i32(a,uint32(h)+4)
if b2!=aD&1073741823{goto r
}
if G&3!=1{goto s
}
aE= *_i32(a,uint32(h)+20)
if aE==0{goto s
}
*_i32(a,uint32(h)+20)=aE-1
ad:goto F
r:goto ad
g:aI=h+4
ae:v= *_i32(a,uint32(aI))
if v==v{goto af
}
aJ=v
ag: *_i32(a,uint32(aI))=aJ
if v!=v{goto ae
}
if aC==0{goto t
}
if aB==0{goto t
}
*_i32(a,uint32(X)+80)=0
t:goto r
ab:Fn37797(m)
a=m.M
goto ac
s:if aB!=0{goto ah
}
ai:aF=aD<<1&(G<<29)>>31&2147483647
aG= *_i32(a,uint32(h)+12)
V= *_i32(a,uint32(h)+16)
*_i32(a,uint32(aG))=V
aH=28255056
if V==28255128{W=aF
X=aH
goto g
}
*_i32(a,uint32(V-4))=aG
W=aF
X=aH
goto g
ah: *(*int32)(unsafe.Add(a,_consts[148]))=h+16
goto ai
af:aJ=W
goto ag
G:Y= *_i32(a,uint32(b))
if Y==0{goto c
}
b3= *_i32(a,uint32(l0)+40)
if Y==b3{bo=Y
goto O
}
goto c
h:cH= *_i32(a,uint32(i)+8)
cI= *_i32(a,uint32(cH)+4)
*_i32(a,uint32(c))=cI
ai= *_i32(a,uint32(b))
if ai==0{goto u
}
bc= *_i32(a,uint32(ai)+8)
bd=1
*_i32(a,uint32(ai)+8)=bc-bd
if bc!=bd{goto u
}
cJ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=cJ-1
u:P= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=P
if P==0{goto e
}
be= *_i32(a,uint32(P)+8)
*_i32(a,uint32(P)+8)=be+1
if be!=0{goto e
}
cK= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=cK+1
goto e
i:f= *(*int32)(unsafe.Add(a,_consts[147]))
ab=0
cC= *_i32(a,uint32(f))
if cC==ab{goto aj
}
cF= *_i32(a,uint32(f)+12)
if cF==0{goto v
}
ba=f+8
ak:s= *_i32(a,uint32(ba))
if s==s{goto al
}
bb=s
am: *_i32(a,uint32(ba))=bb
if s!=s{goto ak
}
v:goto d
an: *_i32(a,uint32(q)+12)=0
goto i
I:cd= *_i32(a,uint32(i)+8)
aL= *_i32(a,uint32(cd)+4)
p= *_i32(a,uint32(i)+4)
if p!=0{goto ao
}
if aL!=0{goto h
}
ch= *_i32(a,uint32(l0)+40)
if ch!=0{goto h
}
ap:q= *_i32(a,uint32(i)+4)
aP= *_i32(a,uint32(i)+8)
ci= *_i32(a,uint32(c))
*_i32(a,uint32(aP)+4)=ci
I= *_i32(a,uint32(b))
aQ= *_i32(a,uint32(I)+4)
if aQ==0{goto aq
}
ar:aR=1
*_i32(a,uint32(I)+4)=aQ+aR
*_i32(a,uint32(i)+4)=I
cl= *_i32(a,uint32(q)+4)
aS=cl-aR
*_i32(a,uint32(q)+4)=aS
if aS!=0{goto i
}
cm= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=cm-1
cn= *_i32(a,uint32(q)+8)
if cn!=0{goto an
}
co= *_i32(a,uint32(q))
cp= *_i32(a,uint32(co)+4)
m.T0[cp].(func(*base.Module,int32))(m,q)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto i
ao:aM= *_i32(a,uint32(p)+8)
*_i32(a,uint32(p)+8)=aM+1
if aM==0{goto as
}
at:cf= *_i32(a,uint32(l0)+40)
aN= *_i32(a,uint32(p)+8)
aO=1
*_i32(a,uint32(p)+8)=aN-aO
if aN==aO{goto au
}
av:if base.B2i32(aL==0)&base.B2i32(p==cf)!=0{goto ap
}
goto h
as:ce= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ce+1
goto at
au:cg= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=cg-1
goto av
aq: *_i32(a,uint32(I)+12)=l0
Z=1
*_u8(a,uint32(aP)+8)=uint8(Z)
cj= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=cj+Z
ck= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ck+Z
goto ar
J: *_i32(a,uint32(x)+12)=l0
aa=1
*_u8(a,uint32(J)+8)=uint8(aa)
cw= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=cw+aa
cx= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=cx+aa
goto K
aj:cD=m.G0
g=cD-16
m.G0=g
ac= *_i32(a,uint32(f)+32)
if ac!=0{goto aw
}
aT=1
ax: *_i32(a,uint32(f)+32)=aT
*_i32(a,uint32(g)+12)=0
l=f+32
if ac!=0{goto ay
}
az:K= *_i32(a,uint32(f)+20)
aY=0
if K==aY{z=K
ah=base.B2i32(K!=aY)
O=ab
goto w
}
r=K
L=ab
ae= -1
aA:af= *_i32(a,uint32(r)+8)
if af!=0{goto aB
}
aZ=1
aC: *_i32(a,uint32(r)+8)=aZ
if af!=0{goto aD
}
if L!=0{goto aE
}
a0=r
aF:N=a0
ag=ae-1
aG:y= *_i32(a,uint32(r))
a1=0
a2=base.B2i32(y!=a1)
if ag==a1{z=y
ah=a2
O=N
goto w
}
if y!=0{r=y
L=N
ae=ag
goto aA
}
z=y
ah=a2
O=N
w:if ah!=0{goto aH
}
*_i32(a,uint32(f)+4)=0
aI: *_i32(a,uint32(f)+20)=z
aJ:A= *_i32(a,uint32(l))
if A!=A{goto aK
}
a4=0
aL: *_i32(a,uint32(l))=a4
if A!=A{goto aJ
}
a5= *_i32(a,uint32(g)+12)
if a5!=0{goto aM
}
aN:if O==0{goto aO
}
a8=O+12
aP:B= *_i32(a,uint32(a8))
if B!=B{goto aQ
}
a9=0
aR: *_i32(a,uint32(a8))=a9
if B!=B{goto aP
}
aO:m.G0=g+16
goto v
aw:aT=ac
goto ax
ay:aU= *_i32(a,uint32(l))
if aU==1{goto aS
}
aV=aU
aT: *_i32(a,uint32(l))=aV
aU:aW=2
Fn37801(m,l,aW)
a=m.M
ad= *_i32(a,uint32(l))
if ad!=0{goto aV
}
aX=aW
aW: *_i32(a,uint32(l))=aX
if ad!=0{goto aU
}
goto az
aS:aV=2
goto aT
aV:aX=ad
goto aW
aB:aZ=af
goto aC
aD: *_i32(a,uint32(r)+16)=g+12
cE= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=cE+1
N=L
ag=ae
goto aG
aE:a0=L
goto aF
aH:a3= *_i32(a,uint32(z)+4)
if a3!=0{goto aX
}
aY: *_i32(a,uint32(z)+4)=0
goto aI
aX: *_i32(a,uint32(a3))=0
goto aY
aK:a4=A
goto aL
aM:a6=a5
aZ:Fn37801(m,g+12,a6)
a=m.M
a7= *_i32(a,uint32(g)+12)
if a7!=0{a6=a7
goto aZ
}
goto aN
aQ:a9=B
goto aR
al:bb=s+1
goto am
k:goto N
f:bm=e+4
a0:C= *_i32(a,uint32(bm))
if C==C{goto a1
}
bn=C
a2: *_i32(a,uint32(bm))=bn
if C!=C{goto a0
}
if bg==0{goto x
}
if bf==0{goto x
}
*_i32(a,uint32(am)+80)=0
x:goto k
L:Fn37797(m)
a=m.M
goto M
l:if bf!=0{goto a3
}
a4:bj=bh<<1&(Q<<29)>>31&2147483647
bk= *_i32(a,uint32(e)+12)
ak= *_i32(a,uint32(e)+16)
*_i32(a,uint32(bk))=ak
bl=28255056
if ak==28255128{al=bj
am=bl
goto f
}
*_i32(a,uint32(ak-4))=bk
al=bj
am=bl
goto f
a3: *(*int32)(unsafe.Add(a,_consts[148]))=e+16
goto a4
a1:bn=al
goto a2
m:if n==0{goto n
}
goto R
P:Fn34825(m,ao)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto Q
S:br=cU
goto T
}
func Fn33223(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var as,cK,b,cL,n,cM,g,cN,cO,j,c,cP,at,bh,cQ,bi int32
var cR,aa,ab,k,cS,bj,ac,ad,au,cT,cU,cV,o,cW,bk,bl int32
var bm,av,aw,cX,ax,t,cY,ay,bn,az,bo,cZ,aA,ae,aB,bp int32
var bq,br,R,c0,bs,aC,c1,bt,bu,bv,bw,c2,aD,af,bx,p int32
var c3,by,bz,c4,bA,bB,bC,c5,bD,bE,l,A,c6,S,B,c7 int32
var bF,c8,T,bG,bH,bI,bJ,c9,bK,bL,ag,bM,u,aE,da,aF int32
var bN,aG,bO,aH,bP,db,aI,ah,bQ,bR,aJ,bS,bT,bU,U,dc int32
var bV,aK,dd,bW,bX,bY,bZ,de,aL,ai,df,C,aM,aN,dg,dh int32
var di,aO,dj,aP,aQ,dk,dl,dm,aR,b0,b1,b2,aj,D,d,dn int32
var e,b3,do,aS,aT,dp,aU,v,b4,V,h,dq,dr,b5,E,ds int32
var dt,du,dv,dw,dx,dy,ak,W,dz,aV,dA,F,dB,dC,b6,G int32
var dD,dE,H,dF,dG,dH,dI,dJ,dK,al,dL,w,b7,b8,dM,dN int32
var dO,dP,b9,ca,cb,cc,cd,dQ,X,aW,ce,I,f,dR,cf,cg int32
var am,dS,aX,aY,dT,aZ,ch,q,ci,cj,ck,x,i,dU,dV,cl int32
var J,dW,dX,dY,dZ,d0,d1,d2,an,Y,d3,a0,d4,K,d5,d6 int32
var cm,L,d7,d8,N,d9,ea,eb,ec,ed,ee,ao,ef,y,cn,co int32
var eg,eh,ei,ej,cp,cq,cr,cs,ct,ek,Z,a1,cu,r,el,em int32
var cv,cw,O,en,a2,a3,eo,a4,cx,s,cy,cz,cA,z,a5,ep int32
var eq,cB,cC,er,cD,cE,P,es,et,a6,a7,eu,ev,ew,a8,ex int32
var ey,ez,eA,cF,eB,a9,eC,ap,aq,eD,ar,eE,eF,eG,cG,cH int32
var eH,eI,eJ,eK,eL,ba,bb,eM,eN,eO,bc,eP,eQ,eR,eS,cI int32
var eT,bd,eU,be,eV,eW,Q,eX,eY,eZ,e0,cJ int32
var bf,bg int64
_,_,_,_,_,_,_,_=ex,ez,eE,eK,eQ,eV,eX,eZ
as=0
cK=m.G0
b=cK-320
m.G0=b
cL= *_i32(a,uint32(l2))
if cL<=as{goto F
}
cJ=as
G:m.G0=b+320
return cJ
F:n=Fn34846(m,b+224)
a=m.M
bf=0
*_i64(a,uint32(n)+72)=bf
cM=2
*_u16(a,uint32(n)+12)=uint16(cM)
*_i32(a,uint32(n)+8)=26254004
*_i32(a,uint32(n))=26224112
*_i64(a,uint32(n)+80)=bf
*_i64(a,uint32(n)+88)=bf
g=Fn34846(m,b+128)
a=m.M
bg=0
*_i64(a,uint32(g)+72)=bg
cN=2
*_u16(a,uint32(g)+12)=uint16(cN)
*_i32(a,uint32(g)+8)=26254004
*_i32(a,uint32(g))=26224112
*_i64(a,uint32(g)+80)=bg
*_i64(a,uint32(g)+88)=bg
cO= *_i32(a,uint32(l2))
if 0<cO{Q=as
goto d
}
j=l0+60
c=l1
H:cP= *_i32(a,uint32(c)+12)
at=int32(*_i16(a,uint32(c)+8))
if at<0{goto I
}
bh=at>>5
J:if bh!=0{goto K
}
aa=65535
L:ab=aa+1
k=Fn35519(m,b- -64,c+4,0,ab)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(c)+72)=1
bj= *_i32(a,uint32(c)+84)
if bj<0{p=c
goto h
}
ac=bj
ad=c
M:au=0
if ac<au{o=au
goto u
}
cT= *_i32(a,uint32(j)+4)
if cT<=ac{o=au
goto u
}
cU= *_i32(a,uint32(j)+12)
cV= *_i32(a,uint32(cU+ac<<2))
o=cV
u:cW=int32(*_u16(a,uint32(o)+8))
bk=1
bl=cW&bk
bm=int32(*_u16(a,uint32(b)+68))
if bm&bk!=0{goto N
}
if bl!=0{p=ad
goto h
}
av=o+4
aw=0
cX= *_i32(a,uint32(b)+72)
ax=base.I32_extend16_s(bm)
if ax<aw{goto O
}
t=ax>>5
P:cY= *_i32(a,uint32(b)+80)
if ax&2!=0{goto Q
}
ay=cY
R:bn=0
if bn<t{goto S
}
az=bn
T:bo=int32(*_u16(a,uint32(av)+4))
if bo&1!=0{goto U
}
cZ= *_i32(a,uint32(av)+8)
aA=base.I32_extend16_s(bo)
if aA<0{goto V
}
ae=aA>>5
W:if aw<ae{goto X
}
aB=ae
Y:bp=ae-aB
if t<bp{goto Z
}
bq=bp
aa:br=0
if br<=t{goto ab
}
R=br
ac:if ay==0{goto ad
}
c0= *_i32(a,uint32(av)+16)
bs=t&(t>>31)<<1
aC=ay+bs
if az<0{goto ae
}
bt=az
af:if bt!=R{goto ag
}
bu=1
if R==0{aD=bu
goto v
}
if aA&2!=0{goto ah
}
bv=c0
ai:bw=aB<<1+bv
if bw==aC{aD=bu
goto v
}
c2=Fn35777(m,bw,aC,R)
a=m.M
aD=base.B2i32(c2==0)
v:af=aD
m:if af==0{p=ad
goto h
}
aj: *_i32(a,uint32(o)+72)=1
bx= *_i32(a,uint32(o)+84)
if 0<=bx{ac=bx
ad=o
goto M
}
p=o
h:c3= *_i32(a,uint32(p)+12)
by=int32(*_i16(a,uint32(p)+8))
if by<0{goto ak
}
bz=by>>5
al:if ab==bz{goto am
}
bA=0
*_i32(a,uint32(g)+92)=bA
*_i32(a,uint32(g)+80)=bA
bB=int32(*_u16(a,uint32(g)+12))
if bB&1!=0{goto an
}
bC=bB&30
ao: *_u16(a,uint32(g)+12)=uint16(bC)
c5= *_i32(a,uint32(c)+12)
bD=int32(*_i16(a,uint32(c)+8))
if bD<0{goto ap
}
bE=bD>>5
aq:if ab!=bE{goto ar
}
dj= *_i32(a,uint32(c)+68)
aP= *_i32(a,uint32(c)+84)
aQ=0
if aP<aQ{aR=aQ
goto w
}
dk= *_i32(a,uint32(j)+4)
if dk<=aP{aR=aQ
goto w
}
dl= *_i32(a,uint32(j)+12)
dm= *_i32(a,uint32(dl+aP<<2))
aR=dm
w:b0=512
b1=dj
b2=aR
as:aj=b0
D=b2
at:d=Fn35517(m,b,D+4,ab)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
b3=0
do= *_i32(a,uint32(d)+8)
aS=int32(*_i16(a,uint32(d)+4))
if aS<b3{goto au
}
aT=aS>>5
av:if uint32(aT)<=uint32(b3){V=65535
goto i
}
dp= *_i32(a,uint32(d)+16)
if aS&2!=0{goto aw
}
aU=dp
ax:v=int32(*_u16(a,uint32(aU+0)))
if v&63488!=55296{V=v
goto i
}
if v&1024==0{goto ay
}
V=v
i:h=V
az:dq=int32(*_u16(a,uint32(e)+4))
if h<dq{goto x
}
if 65535<uint32(h){goto y
}
dr= *_i32(a,uint32(e)+40)
b5=int32(*_u8(a,uint32(dr+int32(uint32(h)>>8))))
if b5==0{goto x
}
if int32(1)<<(uint(int32(uint32(h)>>5)&7)%32)&b5!=0{goto y
}
x:I=aj& -513
aA:f= *_i32(a,uint32(l0)+4)
dR= *_i32(a,uint32(b)+8)
cf=int32(*_i16(a,uint32(b)+4))
if cf<0{goto aB
}
cg=cf>>5
aC:am=cg-1
dS= *_i32(a,uint32(d)+8)
aX=int32(*_i16(a,uint32(d)+4))
if aX<0{goto aD
}
aY=aX>>5
aE:if uint32(aY)<=uint32(am){x=65535
goto b
}
dT= *_i32(a,uint32(d)+16)
if aX&2!=0{goto aF
}
aZ=dT
aG:ch=aZ+am<<1
q=int32(*_u16(a,uint32(ch)))
if q&63488!=55296{x=q
goto b
}
if q&1024==0{goto aH
}
if am<=0{x=q
goto b
}
ck=int32(*_u16(a,uint32(ch-2)))
if ck&64512!=55296{x=q
goto b
}
x=q+ck<<10-56613888
b:i=x
aI:dU=int32(*_u16(a,uint32(f)+4))
if i<dU{r=I
goto n
}
if uint32(i)<=65535{goto aJ
}
aK:if i&-1024!=55296{goto aL
}
a0=1
d4=int32(*_u16(a,uint32(f)+22))
if uint32(a0)<uint32(d4){y=a0
goto j
}
K=a0
aM:d5=int32(*_u16(a,uint32(f)+30))
if uint32(d5)<=uint32(K){Z=0
goto e
}
d6=int32(*_u16(a,uint32(f)+26))
if uint32(d6)<=uint32(K){y=K
goto j
}
cm=K&6
if 3<=uint32(cm){goto aN
}
a1=int32(uint32(cm)>>1)
z:if 255<uint32(a1){goto aO
}
cu=I
aP:r=cu
n:el=int32(*_u8(a,uint32(l0)+609))
if el==0{P=r
goto k
}
if r&2048!=0{P=r
goto k
}
em= *_i32(a,uint32(b)+8)
cv=int32(*_i16(a,uint32(b)+4))
if cv<0{goto aQ
}
cw=cv>>5
aR:if cw<=0{P=r
goto k
}
O=0
aS:en= *_i32(a,uint32(d)+8)
a2=int32(*_i16(a,uint32(d)+4))
if a2<0{goto aT
}
a3=a2>>5
aU:if uint32(a3)<=uint32(O){z=65535
goto c
}
eo= *_i32(a,uint32(d)+16)
if a2&2!=0{goto aV
}
a4=eo
aW:cx=a4+O<<1
s=int32(*_u16(a,uint32(cx)))
if s&63488!=55296{z=s
goto c
}
if s&1024==0{goto aX
}
if O<=0{z=s
goto c
}
cA=int32(*_u16(a,uint32(cx-2)))
if cA&64512!=55296{z=s
goto c
}
z=s+cA<<10-56613888
c:a5=z
aY:ep=Fn34501(m,a5)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep==0{goto aZ
}
if 65535<a5{goto a0
}
cB=1
a1:cC=cB+O
er= *_i32(a,uint32(b)+8)
cD=int32(*_i16(a,uint32(b)+4))
if cD<0{goto a2
}
cE=cD>>5
a3:if cC<cE{O=cC
goto aS
}
P=r
k:es= *_i32(a,uint32(D)+68)
Fn34944(m,g,d,es,l2)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if D!=p{goto a4
}
ez=Fn35521(m,d)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
cF=Fn33224(m,l0,b1,g,l2)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
a9=0
eC= *_i32(a,uint32(l2))
if a9<eC{be=a9
goto o
}
if 524288<=cF{goto a5
}
ap=D
aq=P|cF<<13|201
a6: *_i32(a,uint32(c)+72)=aq
if aa==0{goto a7
}
ar=0
eE=Fn35518(m,k,ar,1,ar,ar,ar)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(b)+72)
cG=int32(*_i16(a,uint32(b)+68))
if cG<0{goto a8
}
cH=cG>>5
a9:Fn35564(m,k,cH)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
Fn34944(m,n,k,aq,l2)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ= *_i32(a,uint32(ap)+84)
if eJ<0{goto ba
}
bb:eK=Fn35521(m,k)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
ba= *_i32(a,uint32(ap)+84)
bb=0
if ba<bb{bc=bb
goto A
}
eM= *_i32(a,uint32(j)+4)
if eM<=ba{bc=bb
goto A
}
eN= *_i32(a,uint32(j)+12)
eO= *_i32(a,uint32(eN+ba<<2))
bc=eO
A:eP= *_i32(a,uint32(l2))
if eP<=0{c=bc
goto H
}
Q=0
d:eX=Fn34942(m,g)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ=Fn34942(m,n)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
cJ=Q
goto G
o:eV=Fn35521(m,k)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
Q=be
goto d
ba:eQ=Fn35521(m,k)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS= *_i32(a,uint32(l1)+72)
cI=Fn33224(m,l0,eS,n,l2)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
bd=0
eU= *_i32(a,uint32(l2))
if bd<eU{Q=bd
goto d
}
if 524288<=cI{goto bc
}
Q=cI<<13|200
goto d
I:bh=cP
goto J
K:cQ= *_i32(a,uint32(c)+20)
if at&2!=0{goto bd
}
bi=cQ
be:cR=int32(*_u16(a,uint32(bi)))
aa=cR
goto L
bd:bi=c+10
goto be
a:return 0
N:if bl!=0{goto aj
}
p=ad
goto h
O:t=cX
goto P
Q:ay=b+70
goto R
S:az=t
goto T
U:af=0
goto m
V:ae=cZ
goto W
X:aB=aw
goto Y
Z:bq=t
goto aa
ab:R=bq
goto ac
ad:af=base.B2i32(R==0)
goto m
ae:c1=Fn35766(m,aC+bs)
a=m.M
bt=c1
goto af
ag:af=0
goto m
ah:bv=o+10
goto ai
ak:bz=c3
goto al
am:c4= *_i32(a,uint32(p)+68)
ap=p
aq=c4
goto a6
an:bC=2
goto ao
ap:bE=c5
goto aq
ar:l=l1
A=0
bf:c6= *_i32(a,uint32(l)+12)
S=int32(*_i16(a,uint32(l)+8))
if S<0{goto bg
}
B=S>>5
bh:if B!=0{goto bi
}
T=65535
bj:if T==aa{goto bk
}
bG= *_i32(a,uint32(l)+72)
if bG==1{goto bl
}
if T==0{C=bG
goto f
}
bH=int32(*_u16(a,uint32(b)+68))
bI=1
bJ=bH&bI
if S&bI!=0{goto bm
}
if bJ!=0{goto bn
}
c9= *_i32(a,uint32(b)+72)
bK=base.I32_extend16_s(bH)
if bK<0{goto bo
}
bL=bK>>5
bp:if 0<B{goto bq
}
ag=B
br:bM=B-ag
if T<bM{goto bs
}
u=bM
bt:aE=bL-u
da= *_i32(a,uint32(l)+20)
if S&2!=0{goto bu
}
aF=da
bv:bN=0
if bN<ag{goto bw
}
aG=bN
bx:bO=B-aG
if u<bO{goto by
}
aH=bO
bz:bP=int32(*_u16(a,uint32(k)+4))
if bP&1!=0{goto bA
}
db= *_i32(a,uint32(k)+8)
aI=base.I32_extend16_s(bP)
if aI<0{goto bB
}
ah=aI>>5
bC:if aE<ah{goto bD
}
bQ=ah
bE:bR=0
if bR<=aE{goto bF
}
aJ=bR
bG:bS=ah-aJ
if u<bS{goto bH
}
bT=bS
bI:bU=0
if bU<=u{goto bJ
}
U=bU
bK:if aF==0{goto bL
}
dc= *_i32(a,uint32(k)+16)
bV=aG<<1
aK=aF+bV
if aH<0{goto bM
}
bW=aH
bN:if bW!=U{goto bO
}
bX=1
if U==0{aL=bX
goto B
}
if aI&2!=0{goto bP
}
bY=dc
bQ:bZ=aJ<<1+bY
if bZ==aK{aL=bX
goto B
}
de=Fn35777(m,bZ,aK,U)
a=m.M
aL=base.B2i32(de==0)
B:ai=aL
p:if ai==0{C=A
goto f
}
bR:df= *_i32(a,uint32(l)+72)
C=df
f:aM= *_i32(a,uint32(l)+84)
aN=0
if aM<aN{aO=aN
goto C
}
dg= *_i32(a,uint32(j)+4)
if dg<=aM{aO=aN
goto C
}
dh= *_i32(a,uint32(j)+12)
di= *_i32(a,uint32(dh+aM<<2))
aO=di
C:l=aO
A=C
goto bf
bg:B=c6
goto bh
bi:c7= *_i32(a,uint32(l)+20)
if S&2!=0{goto bS
}
bF=c7
bT:c8=int32(*_u16(a,uint32(bF)))
T=c8
goto bj
bS:bF=l+10
goto bT
bk:b0=768
b1=A
b2=c
goto as
bl:C=A
goto f
bm:if bJ!=0{goto bR
}
C=A
goto f
bn:C=A
goto f
bo:bL=c9
goto bp
bq:ag=1
goto br
bs:u=T
goto bt
bu:aF=l+10
goto bv
bw:aG=ag
goto bx
by:aH=u
goto bz
bA:ai=0
goto p
bB:ah=db
goto bC
bD:bQ=aE
goto bE
bF:aJ=bQ
goto bG
bH:bT=u
goto bI
bJ:U=bT
goto bK
bL:ai=base.B2i32(U==0)
goto p
bM:dd=Fn35766(m,aK+bV)
a=m.M
bW=dd
goto bN
bO:ai=0
goto p
bP:bY=k+6
goto bQ
y:if h&-1024!=55296{goto bU
}
aV=1
dA=int32(*_u16(a,uint32(e)+22))
if uint32(aV)<uint32(dA){w=aV
goto l
}
F=aV
bV:dB=int32(*_u16(a,uint32(e)+30))
if uint32(dB)<=uint32(F){X=0
goto g
}
dC=int32(*_u16(a,uint32(e)+26))
if uint32(dC)<=uint32(F){w=F
goto l
}
b6=F&6
if 3<=uint32(b6){goto bW
}
aW=int32(uint32(b6)>>1)
D:if uint32(aW)<256{goto bX
}
ce=aj
bY:I=ce
goto aA
au:aT=do
goto av
aw:aU=d+6
goto ax
ay:if 1==aT{V=v
goto i
}
b4=int32(*_u16(a,uint32(aU+2)))
if b4&64512!=56320{V=v
goto i
}
h=v<<10+b4-56613888
goto az
g:aW=X
goto D
l:b7=0
b8=w&65535
dM=int32(*_u16(a,uint32(e)+10))
if uint32(b8)<=uint32(dM){X=b7
goto g
}
dN=int32(*_u16(a,uint32(e)+12))
if b8==dN|1{X=b7
goto g
}
dO= *_i32(a,uint32(e)+36)
dP=int32(*_u16(a,uint32(e)+22))
b9=int32(*_u16(a,uint32(e)+26))
if uint32(w&65535)<uint32(b9){goto bZ
}
ca=dP+(w-b9)
b0:cb=dO+ca&65534
cc=int32(*_u16(a,uint32(cb)))
cd=int32(uint32(cc)>>8)
if cc&128==0{X=cd
goto g
}
dQ=int32(*_u8(a,uint32(cb-1)))
X=dQ<<8|cd
goto g
bU:E= *_i32(a,uint32(e)+32)
ds= *_i32(a,uint32(E)+4)
if uint32(h)<=65535{goto b1
}
if uint32(h)<=1114111{goto b2
}
dy= *_i32(a,uint32(E)+12)
ak=dy-1
q:W=int32(*_u16(a,uint32(ds+ak<<1)))
dz=int32(*_u16(a,uint32(e)+22))
if uint32(W)<uint32(dz){w=W
goto l
}
if uint32(W)<64512{F=W
goto bV
}
aW=int32(uint32(W)>>1)&255*257
goto D
b1:dt= *_i32(a,uint32(E))
du=int32(*_u16(a,uint32(dt+int32(uint32(h)>>5)&134217726)))
ak=du+h&63
goto q
b2:dv= *_i32(a,uint32(E)+16)
if!(dv<=h){dx=Fn35190(m,E,h)
a=m.M
ak=dx
goto q
}
dw= *_i32(a,uint32(E)+12)
ak=dw-2
goto q
bW:G= *_i32(a,uint32(e)+32)
dD= *_i32(a,uint32(G)+4)
dE=int32(*_u16(a,uint32(e)+24))
H=h+int32(uint32(F)>>3)-dE
if uint32(H)<=65535{goto b3
}
if uint32(H)<=1114111{goto b4
}
dK= *_i32(a,uint32(G)+12)
al=dK-1
r:dL=int32(*_u16(a,uint32(dD+al<<1)))
w=dL
goto l
b3:dF= *_i32(a,uint32(G))
dG=int32(*_u16(a,uint32(dF+int32(uint32(H)>>5)&134217726)))
al=dG+H&63
goto r
b4:dH= *_i32(a,uint32(G)+16)
if!(dH<=H){dJ=Fn35190(m,G,H)
a=m.M
al=dJ
goto r
}
dI= *_i32(a,uint32(G)+12)
al=dI-2
goto r
bZ:ca=w
goto b0
bX:ce=aj& -513
goto bY
aB:cg=dR
goto aC
aD:aY=dS
goto aE
aF:aZ=d+6
goto aG
aH:ci=am+1
if ci==aY{x=q
goto b
}
cj=int32(*_u16(a,uint32(aZ+ci<<1)))
if cj&64512!=56320{x=q
goto b
}
i=q<<10+cj-56613888
goto aI
aJ:dV= *_i32(a,uint32(f)+40)
cl=int32(*_u8(a,uint32(dV+int32(uint32(i)>>8))))
if cl==0{r=I
goto n
}
if int32(1)<<(uint(int32(uint32(i)>>5)&7)%32)&cl==0{r=I
goto n
}
goto aK
e:a1=Z
goto z
j:cn=0
co=y&65535
eg=int32(*_u16(a,uint32(f)+10))
if uint32(co)<=uint32(eg){Z=cn
goto e
}
eh=int32(*_u16(a,uint32(f)+12))
if co==eh|1{Z=cn
goto e
}
ei= *_i32(a,uint32(f)+36)
ej=int32(*_u16(a,uint32(f)+22))
cp=int32(*_u16(a,uint32(f)+26))
if uint32(y&65535)<uint32(cp){goto b5
}
cq=ej+(y-cp)
b6:cr=ei+cq&65534
cs=int32(*_u16(a,uint32(cr)))
ct=int32(uint32(cs)>>8)
if cs&128==0{Z=ct
goto e
}
ek=int32(*_u8(a,uint32(cr-1)))
Z=ek<<8|ct
goto e
aL:J= *_i32(a,uint32(f)+32)
dW= *_i32(a,uint32(J)+4)
if uint32(i)<=65535{goto b7
}
if uint32(i)<=1114111{goto b8
}
d2= *_i32(a,uint32(J)+12)
an=d2-1
s:Y=int32(*_u16(a,uint32(dW+an<<1)))
d3=int32(*_u16(a,uint32(f)+22))
if uint32(Y)<uint32(d3){y=Y
goto j
}
if uint32(Y)<64512{K=Y
goto aM
}
a1=int32(uint32(Y)>>1)&255*257
goto z
b7:dX= *_i32(a,uint32(J))
dY=int32(*_u16(a,uint32(dX+int32(uint32(i)>>5)&134217726)))
an=dY+i&63
goto s
b8:dZ= *_i32(a,uint32(J)+16)
if!(dZ<=i){d1=Fn35190(m,J,i)
a=m.M
an=d1
goto s
}
d0= *_i32(a,uint32(J)+12)
an=d0-2
goto s
aN:L= *_i32(a,uint32(f)+32)
d7= *_i32(a,uint32(L)+4)
d8=int32(*_u16(a,uint32(f)+24))
N=i+int32(uint32(K)>>3)-d8
if uint32(N)<=65535{goto b9
}
if uint32(N)<=1114111{goto ca
}
ee= *_i32(a,uint32(L)+12)
ao=ee-1
t:ef=int32(*_u16(a,uint32(d7+ao<<1)))
y=ef
goto j
b9:d9= *_i32(a,uint32(L))
ea=int32(*_u16(a,uint32(d9+int32(uint32(N)>>5)&134217726)))
ao=ea+N&63
goto t
ca:eb= *_i32(a,uint32(L)+16)
if!(eb<=N){ed=Fn35190(m,L,N)
a=m.M
ao=ed
goto t
}
ec= *_i32(a,uint32(L)+12)
ao=ec-2
goto t
b5:cq=y
goto b6
aO:cu=I|1024
goto aP
aQ:cw=em
goto aR
aT:a3=en
goto aU
aV:a4=d+6
goto aW
aX:cy=O+1
if cy==a3{z=s
goto c
}
cz=int32(*_u16(a,uint32(a4+cy<<1)))
if cz&64512!=56320{z=s
goto c
}
a5=s<<10+cz-56613888
goto aY
aZ:P=r|2048
goto k
a0:cB=2
goto a1
a2:cE=er
goto a3
a4:a6= *_i32(a,uint32(D)+84)
a7=0
if a6<a7{a8=a7
goto E
}
eu= *_i32(a,uint32(j)+4)
if eu<=a6{a8=a7
goto E
}
ev= *_i32(a,uint32(j)+12)
ew= *_i32(a,uint32(ev+a6<<2))
a8=ew
E:ex=Fn35521(m,d)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
aj=P
D=a8
goto at
a5: *_i32(a,uint32(l2))=15
be=a9
goto o
a7:eD= *_i32(a,uint32(ap)+84)
if eD<0{be=aq
goto o
}
goto bb
a8:cH=eG
goto a9
bc: *_i32(a,uint32(l2))=15
Q=bd
goto d
}
func Fn33263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var O,aD,b,aE,aF,n,aG,aH,aI,aJ,aK,aL,aM,c,v,aN int32
var P,aO,aP,aQ,aR,aS,o,p,aT,Q,aU,j,aV,R,S,aW int32
var T,aX,aY,U,aZ,a0,a1,a2,a3,w,x,V,W,X,Y,a4 int32
var a5,a6,a7,y,a8,a9,z,ba,h,bb,bc,bd,be,i,bf,d int32
var bg,bh,bi,bj,Z,k,f,bk,aa,bl,bm,bn,bo,ab,bp,ac int32
var ad,bq,ae,A,br,B,af,ag,bs,ah,bt,bu,ai,bv,q,bw int32
var bx,aj,ak,e,al,by,am,bz,bA,bB,bC,bD,r,s,bE,an int32
var bF,l,bG,ao,ap,bH,aq,bI,bJ,ar,bK,bL,bM,bN,bO,C int32
var D,as,at,au,av,bP,bQ,bR,bS,E,bT,bU,F,bV,g,G int32
var bW,bX,bY,bZ,aw,ax,b0,b1,H,b2,b3,I,ay,az,b4,J int32
var K,b5,b6,b7,b8,b9,ca,t,L,N,cb,cc,aA,aB,aC,cd int32
var ce,cf,cg,ch,ci,cj,ck,cl,cm,u int32
var cn,co,cp,cq int64
_,_,_,_,_,_,_,_,_=aI,b0,b9,cb,cd,cf,ch,cj,cl
O=0
aD=m.G0
b=aD-720
m.G0=b
aE= *_i32(a,uint32(l6))
if O<aE{u=b
goto f
}
aF=int32(*_u16(a,uint32(l1)+4))
if uint32(aF)<=31{goto r
}
i=Fn34258(m,b+300,l1,l6)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d=Fn34258(m,b+72,l2,l6)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(l6))
if bh<=0{goto s
}
aA=b
aB=d
aC=i
t:cd=Fn34260(m,aB)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn34260(m,aC)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
u=aA
f:m.G0=u+720
return
b:ch=Fn35521(m,b+236)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn35521(m,b+72)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn34260(m,n)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
u=b
goto f
r:n=Fn34258(m,b+300,l2,l6)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l6))
if 0<aH{goto u
}
aK=2
*_u16(a,uint32(b)+76)=uint16(aK)
*_i32(a,uint32(b)+72)=26254004
Fn34262(m,b+236,n)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(b)+240))
if aM&1!=0{goto b
}
c=l5
v=1
v:aN= *_i32(a,uint32(l6))
if 0<aN{h=c
goto c
}
P= *_i32(a,uint32(l0)+8)
aO= *_i32(a,uint32(P))
aP= *_i32(a,uint32(aO)+44)
aQ=m.T0[aP].(func(*base.Module,int32,int32,int32)int32)(m,P,b+236,l6)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{h=c
goto c
}
aS= *_i32(a,uint32(b)+244)
o=int32(*_i16(a,uint32(b)+240))
if o<0{goto w
}
p=o>>5
x:if p!=0{goto y
}
z:j=int32(*_i16(a,uint32(l2)+4))
if o&1!=0{goto A
}
if j&1!=0{goto g
}
aV= *_i32(a,uint32(l2)+8)
if j<0{goto B
}
R=j>>5
C:if p!=R{goto g
}
S=b+236
aW= *_i32(a,uint32(l2)+16)
if j&2!=0{goto D
}
T=aW
E:aX= *_i32(a,uint32(S)+16)
aY=int32(*_u16(a,uint32(S)+4))
if aY&2!=0{goto F
}
U=aX
G:aZ=Fn37983(m,U,T,p<<1)
a=m.M
if aZ==0{h=c
goto c
}
g:a0= *_i32(a,uint32(l6))
if 0<a0{goto b
}
a1= *_i32(a,uint32(l0)+36)
a2=Fn33244(m,a1,b+72,b+236,b+464)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=l4{goto j
}
if l4<=0{z=c
goto k
}
w=b+464
x=l3
V=l4
H:cn= *_i64(a,uint32(x))
co= *_i64(a,uint32(w))
if cn!=co{goto j
}
W=8
X=V-1
if X!=0{w=w+W
x=x+W
V=X
goto H
}
z=c
k:ba= *_i32(a,uint32(l6))
if 0<ba{goto b
}
h=z
c:bb=Fn35521(m,b+236)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn34262(m,bb,n)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u8(a,uint32(b)+240))
if be&1!=0{goto b
}
if v!=3001{c=h
v=v+1
goto v
}
*_i32(a,uint32(l6))=31
goto b
a:return
u:aI=Fn34260(m,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
u=b
goto f
w:p=aS
goto x
y:aT= *_i32(a,uint32(b)+252)
if o&2!=0{goto I
}
Q=aT
J:aU=int32(*_u16(a,uint32(Q)))
if 54363<uint32((aU+10332)&65535){h=c
goto c
}
goto z
I:Q=b+242
goto J
A:if j&1==0{goto g
}
h=c
goto c
B:R=aV
goto C
D:T=l2+6
goto E
F:U=b+242
goto G
j:if c== -1{goto K
}
y=c
L:a8= *_i32(a,uint32(l0)+36)
Fn33231(m,a8,b+72,b+236,y,l6)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
z=y
goto k
K:Y= *_i32(a,uint32(l0)+36)
a4= *_i32(a,uint32(Y))
a5= *_i32(a,uint32(a4)+16)
a6=m.T0[a5].(func(*base.Module,int32,int32,int32,int32)int32)(m,Y,l3,l4,l6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
y=a6
goto L
s:Fn34262(m,b+236,i)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=int32(*_u8(a,uint32(b)+240))
if bj&1!=0{t=b
L=d
N=i
goto l
}
Z=6
k=l5
f=O
M:bk= *_i32(a,uint32(l6))
if 0<bk{J=k
K=f
goto h
}
aa= *_i32(a,uint32(l0)+8)
bl= *_i32(a,uint32(aa))
bm= *_i32(a,uint32(bl)+44)
bn=m.T0[bm].(func(*base.Module,int32,int32,int32)int32)(m,aa,b+236,l6)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{J=k
K=f
goto h
}
ab=int32(*_u16(a,uint32(b)+240))
if ab&1!=0{goto N
}
ac=0
ad=int32(*_u16(a,uint32(l1)+4))
if ad&1!=0{q=ac
goto i
}
bq= *_i32(a,uint32(b)+244)
ae=base.I32_extend16_s(ab)
if ae<0{goto O
}
A=ae>>5
P:br= *_i32(a,uint32(l1)+8)
B=base.I32_extend16_s(ad)
if B<0{goto Q
}
af=B>>5
R:if A!=af{q=ac
goto i
}
ag=b+236
bs= *_i32(a,uint32(l1)+16)
if B&2!=0{goto S
}
ah=bs
T:bt= *_i32(a,uint32(ag)+16)
bu=int32(*_u16(a,uint32(ag)+4))
if bu&2!=0{goto U
}
ai=bt
V:bv=Fn37983(m,ai,ah,A<<1)
a=m.M
q=base.B2i32(base.B2i32(bv==0)!=0)
i:Fn34262(m,b+8,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=int32(*_u8(a,uint32(b)+12))
if bx&1!=0{aw=k
ax=f
goto m
}
if f<=3000{goto W
}
X: *_i32(a,uint32(l6))=31
n:b9=Fn35521(m,b+8)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
t=b
L=d
N=i
l:cb=Fn35521(m,t+236)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
aA=t
aB=L
aC=N
goto t
h:b5=Fn35521(m,b+236)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn34262(m,b5,i)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=int32(*_u8(a,uint32(b)+240))
if b8&1==0{k=J
f=K
goto M
}
t=b
L=d
N=i
goto l
N:bp=int32(*_u16(a,uint32(l1)+4))
q=bp
goto i
O:A=bq
goto P
Q:af=br
goto R
S:ah=l1+Z
goto T
U:ai=b+242
goto V
m:b0=Fn35521(m,b+8)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
H=0
*_u8(a,uint32(d)+68)=uint8(H)
b2= *_i32(a,uint32(d)+88)
if H<b2{goto Y
}
o:J=aw
K=ax
goto h
W:aj=3001
if f<=aj{goto Z
}
ak=f
aa:e=k
al=f
ab:by= *_i32(a,uint32(l6))
if 0<by{g=e
goto d
}
am= *_i32(a,uint32(l0)+8)
bz= *_i32(a,uint32(am))
bA= *_i32(a,uint32(bz)+44)
bB=m.T0[bA].(func(*base.Module,int32,int32,int32)int32)(m,am,b+8,l6)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{g=e
goto d
}
bD= *_i32(a,uint32(b)+16)
r=int32(*_i16(a,uint32(b)+12))
if r<0{goto ac
}
s=r>>5
ad:if s!=0{goto ae
}
af:if q&1==0{goto e
}
l=int32(*_i16(a,uint32(l2)+4))
if r&1!=0{goto ag
}
if l&1!=0{goto e
}
bG= *_i32(a,uint32(l2)+8)
if l<0{goto ah
}
ao=l>>5
ai:if s!=ao{goto e
}
ap=b+8
bH= *_i32(a,uint32(l2)+16)
if l&2!=0{goto aj
}
aq=bH
ak:bI= *_i32(a,uint32(ap)+16)
bJ=int32(*_u16(a,uint32(ap)+4))
if bJ&2!=0{goto al
}
ar=bI
am:bK=Fn37983(m,ar,aq,s<<1)
a=m.M
if bK==0{g=e
goto d
}
e:bL= *_i32(a,uint32(l6))
if 0<bL{goto n
}
bM= *_i32(a,uint32(l0)+36)
bN=Fn33244(m,bM,b+236,b+8,b+464)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=l4{goto p
}
if l4<=0{F=e
goto q
}
C=b+464
D=l3
as=l4
an:cp= *_i64(a,uint32(D))
cq= *_i64(a,uint32(C))
if cp!=cq{goto p
}
at=8
au=as-1
if au!=0{C=C+at
D=D+at
as=au
goto an
}
F=e
q:bV= *_i32(a,uint32(l6))
if 0<bV{goto n
}
g=F
d:G=al+1
bW=Fn35521(m,b+8)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn34262(m,bW,d)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=int32(*_u8(a,uint32(b)+12))
if bZ&1!=0{aw=g
ax=G
goto m
}
if G!=ak{e=g
al=G
goto ab
}
goto X
Z:ak=aj
goto aa
ac:s=bD
goto ad
ae:bE= *_i32(a,uint32(b)+24)
if r&2!=0{goto ao
}
an=bE
ap:bF=int32(*_u16(a,uint32(an)))
if 54363<uint32((bF+10332)&65535){g=e
goto d
}
goto af
ao:an=b+14
goto ap
ag:if l&1==0{goto e
}
g=e
goto d
ah:ao=bG
goto ai
aj:aq=l2+Z
goto ak
al:ar=b+14
goto am
p:if e== -1{goto aq
}
E=e
ar:bT= *_i32(a,uint32(l0)+36)
Fn33231(m,bT,b+236,b+8,E,l6)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
F=E
goto q
aq:av= *_i32(a,uint32(l0)+36)
bP= *_i32(a,uint32(av))
bQ= *_i32(a,uint32(bP)+16)
bR=m.T0[bQ].(func(*base.Module,int32,int32,int32,int32)int32)(m,av,l3,l4,l6)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
E=bR
goto ar
Y:b3= *_i32(a,uint32(d)+84)
I=b3
ay=H
as: *_i32(a,uint32(I))=0
az=ay+1
b4= *_i32(a,uint32(d)+88)
if az<b4{I=I+4
ay=az
goto as
}
goto o
goto o
}
func Fn34078(m*base.Module,l0 int32)int32{a:=m.M
var aP,aQ,aR,x,aS,n,aT,aU,ab,b,aV,h,aW,y,e,aX int32
var f,ac,g,o,aY,ad,aZ,z,a0,A,ae,af,j,c,a1,ag int32
var B,a2,a3,a4,d,ah,a5,a6,a7,a8,ai,aj,a9,ba,ak,bb int32
var C,bc,bd,be,bf,D,bg,bh,bi,bj,E,bk,bl,bm,bn,al int32
var bo,bp,bq,br,bs,bt,bu,F,am,p,bv,bw,bx,by,bz,bA int32
var bB,G,H,bC,bD,bE,bF,bG,bH,an,ao,ap,aq,ar,bI,as int32
var q,I,bJ,at,r,J,au,bK,bL,bM,bN,bO,bP,K,bQ,bR int32
var bS,bT,av,aw,ax,ay,az,bU,aA,s,L,bV,aB,t,k,bW int32
var bX,N,bY,bZ,u,O,b0,aC,b1,b2,aD,b3,P,Q,b4,R int32
var S,b5,i,aE,b6,T,U,b7,b8,b9,v,aF,w,aG,ca,V int32
var cb,cc,cd,ce,W,cf,cg,ch,aH,aI,ci,aJ,cj,aK,aL,aM int32
var X,ck,l,Y,cl,cm,cn,Z,co,cp,cq,aa,cr,cs,ct,aN int32
var cu,cv,cw,aO,cx int32
var cy int64
_,_=a5,bR
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto n
}
aR=m.G0
m.G0=aR-32
x=Fn34278(m,84)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if x==0{goto e
}
n=Fn34168(m,x,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(n))=25891384
aU= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(n)+76)=aU
ab=int32(*_u8(a,uint32(l0)+80))
*_u8(a,uint32(n)+80)=uint8(ab)
if ab==0{goto e
}
b=Fn34278(m,1116)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if b!=0{goto o
}
p: *_i32(a,uint32(n)+76)=b
e:cx=m.G0
m.G0=cx+32
return x
n:base.Wasm_trap_unreachable()
for{}
a:return 0
o:h= *_i32(a,uint32(l0)+76)
aW=m.G0
y=16
e=aW-y
m.G0=e
aX=m.G0
f=aX-80
m.G0=f
ac=4
g=b+ac
*_i64(a,uint32(g)+4)=0
*_i32(a,uint32(g))=25890268
o=h+ac
aY= *_i32(a,uint32(o)+1040)
*_i32(a,uint32(g)+1040)=aY
base.MemoryCopy(m,b+y,h+y,int32(1028))
*_i32(a,uint32(f)+76)=0
ad=Fn34278(m,24)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ad==0{goto b
}
z=Fn35873(m,ad,22034,0,f+76)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
A= *_i32(a,uint32(f)+76)
if A<=0{goto q
}
bz= *_i32(a,uint32(z))
bA= *_i32(a,uint32(bz)+4)
m.T0[bA].(func(*base.Module,int32))(m,z)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
b:m.G0=f+80
G=0
*_i32(a,uint32(b)+1048)=G
*_i32(a,uint32(e)+12)=G
H=b+1052
Fn35243(m,H,20637,20638,G,e+12)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(e)+12)
if bD<=0{goto r
}
s:bE=1
*_u8(a,uint32(b)+1108)=uint8(bE)
bF=int32(*_u16(a,uint32(h)+1110))
*_u16(a,uint32(b)+1110)=uint16(bF)
bG= *_i32(a,uint32(h)+1112)
*_i32(a,uint32(b)+1112)=bG
*_i32(a,uint32(e)+8)=0
bH= *_i32(a,uint32(b)+1048)
*_i32(a,uint32(bH)+20)=20621
*_i32(a,uint32(e)+4)= -1
an= *_i32(a,uint32(h)+1048)
ao=e+4
ap= *_i32(a,uint32(ao))
aq=ap+1
ar= *_i32(a,uint32(an)+28)
if ar<=aq{goto t
}
bI= *_i32(a,uint32(an))
as=12
q=bI+ap*as+as
I=aq
u:bJ= *_i32(a,uint32(q))
if 0<=bJ{goto v
}
at=I+1
if at<ar{q=q+12
I=at
goto u
}
r=0
f:if r!=0{goto w
}
x:k=0
*_i32(a,uint32(b)+1104)=k
bW= *_i32(a,uint32(h)+1104)
if bW==k{goto y
}
bX= *_i32(a,uint32(b)+1112)
N=Fn34278(m,bX<<2)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(b)+1104)=N
if N==0{goto c
}
bZ= *_i32(a,uint32(b)+1112)
if bZ<=0{R=k
S=N
goto g
}
u=0
O=k
z:b0= *_i32(a,uint32(h)+1104)
aC= *_i32(a,uint32(b0+u))
b1= *_i32(a,uint32(aC))
b2= *_i32(a,uint32(b1)+12)
aD=m.T0[b2].(func(*base.Module,int32)int32)(m,aC)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
P= *_i32(a,uint32(b)+1104)
*_i32(a,uint32(P+u))=aD
if aD==0{goto A
}
Q=O+1
b4= *_i32(a,uint32(b)+1112)
if Q<b4{u=u+4
O=Q
goto z
}
R=Q
S=P
g:b5= *_i32(a,uint32(e)+8)
if b5<=0{goto B
}
i=R
aE=S
C:if 0<i{goto D
}
aJ=aE
E:Fn34280(m,aJ)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(b)+1104)=0
c:m.G0=e+16
goto p
q: *_i32(a,uint32(g)+4)=z
ae= *_i32(a,uint32(o)+4)
if ae==0{p=A
goto d
}
af= *_i32(a,uint32(ae)+4)
if af<=0{p=A
goto d
}
j=0
F:c=Fn34278(m,108)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if c!=0{goto G
}
bs= *_i32(a,uint32(f)+76)
if 0<bs{goto h
}
*_i32(a,uint32(f)+76)=7
h:bt= *_i32(a,uint32(g)+4)
Fn35879(m,bt,c,f+76)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
F= *_i32(a,uint32(f)+76)
am=j+1
if af<=am{p=F
goto d
}
if F<=0{j=am
goto F
}
p=F
d:bv= *_i32(a,uint32(o)+8)
if bv==0{goto b
}
if 0<p{goto b
}
bw= *_i32(a,uint32(g))
bx= *_i32(a,uint32(bw)+16)
m.T0[bx].(func(*base.Module,int32,int32,int32))(m,g,f+4,f+76)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
G:ag= *_i32(a,uint32(o)+4)
B=0
if j<B{d=B
goto i
}
a2= *_i32(a,uint32(ag)+4)
if a2<=j{d=B
goto i
}
a3= *_i32(a,uint32(ag)+12)
a4= *_i32(a,uint32(a3+j<<2))
d=a4
i: *_i32(a,uint32(c)+12)=0
*_i64(a,uint32(c)+4)=0
*_i32(a,uint32(c))=25890188
ah=20
a5=Fn35514(m,c+ah,d+ah)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i64(a,uint32(c)+84)=0
cy= *_i64(a,uint32(d)+92)
*_i64(a,uint32(c)+92)=cy
a7=int32(*_u8(a,uint32(d)+100))
*_u8(a,uint32(c)+100)=uint8(a7)
a8= *_i32(a,uint32(d)+104)
*_i32(a,uint32(c)+104)=a8
ai= *_i32(a,uint32(d)+88)
if ai<=0{goto j
}
aj=Fn34278(m,ai<<2)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(c)+84)=aj
ba= *_i32(a,uint32(d)+88)
ak=ba<<2
if ak==0{goto j
}
bb= *_i32(a,uint32(d)+84)
base.MemoryCopy(m,aj,bb,ak)
j:C= *_i32(a,uint32(d)+4)
if C!=0{goto H
}
I:D= *_i32(a,uint32(d)+8)
if D!=0{goto J
}
K:E= *_i32(a,uint32(d)+12)
if E!=0{goto L
}
M:al= *_i32(a,uint32(d)+16)
bo= *_i32(a,uint32(al))
bp= *_i32(a,uint32(bo)+12)
bq=m.T0[bp].(func(*base.Module,int32)int32)(m,al)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(c)+16)=bq
goto h
H:bc= *_i32(a,uint32(C))
bd= *_i32(a,uint32(bc)+12)
be=m.T0[bd].(func(*base.Module,int32)int32)(m,C)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(c)+4)=be
goto I
J:bg= *_i32(a,uint32(D))
bh= *_i32(a,uint32(bg)+12)
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,D)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(c)+8)=bi
goto K
L:bk= *_i32(a,uint32(E))
bl= *_i32(a,uint32(bk)+12)
bm=m.T0[bl].(func(*base.Module,int32)int32)(m,E)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(c)+12)=bm
goto M
r: *_i32(a,uint32(b)+1048)=H
*_i32(a,uint32(H)+16)=20621
goto s
t:r=0
goto f
v: *_i32(a,uint32(ao))=I
r=q
goto f
w:J=r
N:au=Fn34278(m,64)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if au==0{goto c
}
bL= *_i32(a,uint32(J)+4)
bM=Fn35514(m,au,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(b)+1048)
bP= *_i32(a,uint32(J)+8)
K=Fn34278(m,64)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if K!=0{goto O
}
P:Fn35252(m,bO,K,bM,e+8)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
av= *_i32(a,uint32(h)+1048)
aw=e+4
ax= *_i32(a,uint32(aw))
ay=ax+1
az= *_i32(a,uint32(av)+28)
if az<=ay{goto Q
}
bU= *_i32(a,uint32(av))
aA=12
s=bU+ax*aA+aA
L=ay
R:bV= *_i32(a,uint32(s))
if 0<=bV{goto S
}
aB=L+1
if aB<az{s=s+12
L=aB
goto R
}
t=0
k:if t!=0{J=t
goto N
}
goto x
O:bR=Fn35514(m,K,bP)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto P
Q:t=0
goto k
S: *_i32(a,uint32(aw))=L
t=s
goto k
B:aK=0
aL= *_i32(a,uint32(g)+1036)
if aK<aL{goto T
}
U:goto c
y:R=k
S=0
goto g
A: *_i32(a,uint32(e)+8)=7
i=O
aE=P
goto C
D:if i&1==0{v=i
goto l
}
b6= *_i32(a,uint32(b)+1104)
T=i-1
U= *_i32(a,uint32(b6+T<<2))
if U==0{v=T
goto l
}
b7= *_i32(a,uint32(U))
b8= *_i32(a,uint32(b7)+4)
m.T0[b8].(func(*base.Module,int32))(m,U)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
v=T
l:if i!=1{goto V
}
W:ci= *_i32(a,uint32(b)+1104)
aJ=ci
goto E
V:aF=2
w=v<<(uint(aF)%32)-4
aG=v+aF
X:ca= *_i32(a,uint32(b)+1104)
V= *_i32(a,uint32(ca+w))
if V!=0{goto Y
}
Z:ce= *_i32(a,uint32(b)+1104)
W= *_i32(a,uint32(ce+w-4))
if W!=0{goto aa
}
ab:aH=2
aI=aG-aH
if aH<aI{w=w-8
aG=aI
goto X
}
goto W
Y:cb= *_i32(a,uint32(V))
cc= *_i32(a,uint32(cb)+4)
m.T0[cc].(func(*base.Module,int32))(m,V)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto Z
aa:cf= *_i32(a,uint32(W))
cg= *_i32(a,uint32(cf)+4)
m.T0[cg].(func(*base.Module,int32))(m,W)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto ab
T:aM=aL
X=aK
ac:ck= *_i32(a,uint32(g)+8)
l= *_i32(a,uint32(ck+X))
*_i32(a,uint32(l)+104)=b
Y= *_i32(a,uint32(l)+4)
if Y!=0{goto ad
}
ae:Z= *_i32(a,uint32(l)+12)
if Z!=0{goto af
}
ag:aa= *_i32(a,uint32(l)+8)
if aa!=0{goto ah
}
m:aN= *_i32(a,uint32(l)+16)
cu= *_i32(a,uint32(aN))
cv= *_i32(a,uint32(cu)+24)
m.T0[cv].(func(*base.Module,int32,int32))(m,aN,b)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aO=aM-1
if aO!=0{aM=aO
X=X+4
goto ac
}
goto U
ad:cl= *_i32(a,uint32(Y))
cm= *_i32(a,uint32(cl)+24)
m.T0[cm].(func(*base.Module,int32,int32))(m,Y,b)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto ae
af:co= *_i32(a,uint32(Z))
cp= *_i32(a,uint32(co)+24)
m.T0[cp].(func(*base.Module,int32,int32))(m,Z,b)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto ag
ah:cr= *_i32(a,uint32(aa))
cs= *_i32(a,uint32(cr)+24)
m.T0[cs].(func(*base.Module,int32,int32))(m,aa,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto m
goto m
}
func Fn34608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var i,ai,c,aj,ak,al,am,an,ao,s,ap,aq,E,f,ar,j int32
var as,b,at,F,au,G,av,aw,ax,ay,az,H,aA,aB,I,aC int32
var J,K,aD,L,k,aE,N,aF,aG,aH,aI,aJ,aK,aL,aM,O int32
var P,aN,aO,aP,aQ,aR,aS,Q,R,aT,aU,aV,aW,S,aX,aY int32
var aZ,a0,a1,T,a2,a3,e,g,t,a4,a5,U,a6,a7,a8,a9 int32
var ba,bb,bc,bd,V,be,u,W,o,X,Y,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,bo,bp,bq,br,bs,Z,aa,ab,v,bt,p,w int32
var bu,ac,x,ad,bv,bw,bx,by,bz,bA,bB,ae,bC,af,d,bD int32
var bE,bF,bG,bH,y,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS int32
var bT,bU,bV,bW,q,ag,bX,bY,bZ,b0,b1,b2,b3,b4,h,b5 int32
var z,r,b6,b7,b8,b9,ah,ca,cb,cc,l,A,cd,ce,n int32
var B,cf,C,D,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr int64
var cs,ct,cu,cv int64
_,_,_,_,_,_=al,bz,bP,bS,bZ,b2
i=0
ai=m.G0
c=ai-544
m.G0=c
aj= *_i32(a,uint32(l6))
if i<aj{n=i
goto b
}
B=base.I64_extend_i32_s(l2)
Fn35793(m,l1,B)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn35788(m,l1,4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
cf=Fn35792(m,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if base.I64_extend_i32_s(l3)<=cf{n=i
goto b
}
Fn35793(m,l1,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=0
*_i32(a,uint32(c)+376)=s
C=4294967295
*_i64(a,uint32(c)+368)=C
D=0
*_i64(a,uint32(c)+360)=D
*_i32(a,uint32(c)+196)=s
*_i64(a,uint32(c)+188)=C
*_i64(a,uint32(c)+180)=D
*_i32(a,uint32(c)+16)=s
*_i64(a,uint32(c)+8)=C
*_i64(a,uint32(c))=D
Fn35793(m,l1,B)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l6))
if 0<aq{l=i
goto f
}
E=l0+460
f=i
p:cg=Fn35792(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=base.I32_wrap_i64(cg)
if l3<=j{l=f
goto f
}
as=base.I32_rem_u_s(f,int32(3))
b=c+as*180
at= *_i32(a,uint32(l0)+764)
F=Fn34605(m,b,l1,at,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if F==1{goto q
}
if F<2{goto r
}
I=f+1
ch=Fn35792(m,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if l3<=base.I32_wrap_i64(ch){goto d
}
J=20
K=3
aD=base.I32_rem_u_s(I,K)
L=180
k=c+aD*L
aE=base.I32_rem_u_s(f+2,K)
N=c+aE*L
s:aF= *_i32(a,uint32(l0)+764)
aG=Fn34605(m,k,l1,aF,l3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<=0{goto g
}
aI= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=aI
ci=Fn35792(m,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if l3<=base.I32_wrap_i64(ci){goto d
}
aK= *_i32(a,uint32(l0)+764)
aL=Fn34605(m,N,l1,aK,l3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto t
}
u:O= *_i32(a,uint32(k)+16)
if O<=0{goto g
}
P=O-1
*_i32(a,uint32(k)+16)=P
aN= *_i32(a,uint32(k+J+P<<2))
aO= *_i32(a,uint32(k)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aN+aO))
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+764)
aR=Fn34605(m,N,l1,aQ,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto u
}
t:aW= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=aW
d:S=b+20
aX= *_i32(a,uint32(b)+12)
aY= *_i32(a,uint32(S+aX<<2))
aZ= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aY+aZ))
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(b)+12)
T=a1<<2
a2= *_i32(a,uint32(S+T))
a3= *_i32(a,uint32(T+b+100))
e=a2
g=I
t=a3
h:cj=Fn35792(m,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 2<t{goto e
}
if l3<=base.I32_wrap_i64(cj){goto e
}
a5=base.I32_rem_u_s(g,int32(3))
U=c+a5*180
a6= *_i32(a,uint32(l0)+764)
a7=Fn34605(m,U,l1,a6,l3)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if 0<a7{goto i
}
if e!=0{goto v
}
w:ck=Fn35792(m,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn35789(m,l1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=base.I32_rem_u_s(g+1,int32(3))
V=e+j
cl=Fn35792(m,l1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
u=base.I32_wrap_i64(cl)-base.I32_wrap_i64(ck)
W=l3-(V+u)
if W<=0{v=u
goto j
}
o=u
X=bb
Y=W
x:bf=Fn35795(m,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn35425(m,l0+156,X)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{goto k
}
bj=Fn35425(m,l0+308,bf)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{goto k
}
bl= *_i32(a,uint32(l0)+764)
bm=Fn34605(m,c+bd*180,l1,bl,l3)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn35793(m,l1,base.I64_extend_i32_s(o+V))
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if 0<bm{v=o
goto j
}
k:cm=Fn35792(m,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn35789(m,l1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
cn=Fn35792(m,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Z=base.I32_wrap_i64(cn)-base.I32_wrap_i64(cm)
aa=Z+o
ab=Y-Z
if 0<ab{o=aa
X=bq
Y=ab
goto x
}
v=aa
j:p=g+base.B2i32(e<=0)
w=v+e
y:co=Fn35792(m,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ac=base.I32_wrap_i64(co)
if l3<=ac{d=w
goto l
}
x=w
ad=ac
z:bv=Fn35795(m,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn35425(m,l0+612,bv)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{d=x
goto l
}
bz=Fn35789(m,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
cp=Fn35792(m,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ae=base.I32_wrap_i64(cp)+(x-ad)
cq=Fn35792(m,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
af=base.I32_wrap_i64(cq)
if af<l3{x=ae
ad=af
goto z
}
d=ae
l:cr=Fn35792(m,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if l3<=base.I32_wrap_i64(cr){h=d
goto c
}
if d<=0{h=d
goto c
}
bE=base.I32_rem_u_s(p,int32(3))
bF= *_i32(a,uint32(l0)+764)
bG=Fn34605(m,c+bE*180,l1,bF,l3)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if 0<bG{goto m
}
y=Fn35795(m,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn35425(m,E,y)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto m
}
if y==3631{goto A
}
q=d
ag=y
B:if ag!=3654{h=q
goto c
}
bX=Fn35790(m,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn35789(m,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bX==3654{h=q
goto c
}
cu=Fn35792(m,l1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn35789(m,l1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
cv=Fn35792(m,l1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
h=base.I32_wrap_i64(cv)+(q-base.I32_wrap_i64(cu))
c:if h<=0{goto n
}
z=h
o:r= *_i32(a,uint32(l4)+4)
if-1<=r{goto C
}
D:b7=Fn35902(m,l4,r+1,l6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{goto n
}
b9= *_i32(a,uint32(l4)+4)
ah=b9
E:ca= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(ca+ah<<2))=z+j
cb= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=cb+1
n:cc= *_i32(a,uint32(l6))
if cc<=0{f=p
goto p
}
l=p
f:A= *_i32(a,uint32(l4)+4)
if 0<A{goto F
}
if 0<l3{n=l
goto b
}
G:n=l-1
b:m.G0=c+544
return n
a:return 0
q:G=b+20
av= *_i32(a,uint32(b)+12)
aw= *_i32(a,uint32(G+av<<2))
ax= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aw+ax))
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+12)
H=az<<2
aA= *_i32(a,uint32(G+H))
aB= *_i32(a,uint32(H+b+100))
e=aA
g=f+1
t=aB
goto h
r:e=0
g=f
t=0
goto h
g:Q= *_i32(a,uint32(b)+16)
if Q<=0{goto d
}
R=Q-1
*_i32(a,uint32(b)+16)=R
aT= *_i32(a,uint32(b+J+R<<2))
aU= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aT+aU))
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto s
e:p=g
w=e
goto y
i:Fn35793(m,l1,base.I64_extend_i32_s(e+j))
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto e
v:a9= *_i32(a,uint32(U)+4)
if 2<a9{goto i
}
goto w
m:Fn35793(m,l1,base.I64_extend_i32_s(d+j))
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
z=d
goto o
A:bL=Fn35790(m,l1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn35425(m,E,bL)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn35789(m,l1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bN!=0{z=d
goto o
}
cs=Fn35792(m,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn35789(m,l1)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
ct=Fn35792(m,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn35795(m,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
q=base.I32_wrap_i64(ct)+(d-base.I32_wrap_i64(cs))
ag=bV
goto B
C:b6= *_i32(a,uint32(l4)+8)
if r<b6{ah=r
goto E
}
goto D
F:cd= *_i32(a,uint32(l4)+16)
ce= *_i32(a,uint32(cd+A<<2-4))
if ce<l3{n=l
goto b
}
*_i32(a,uint32(l4)+4)=A-1
goto G
}
func Fn35132(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,k,aV,aW,cH,N,cI,ag,aX,cJ,ah,aY,aZ,a0,a1,a2 int32
var a3,ai,q,O,r,x,i,y,aj,z,s,a4,ak,a5,A,B int32
var C,D,E,j,a6,a7,al,a8,P,a9,ba,bb,bc,bd,Q,R int32
var F,S,T,U,cK,V,cL,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,am,c,b,f,n,o,g,h,an,t,u,v,G,W,bo int32
var X,ao,l,Y,ap,bp,bq,br,bs,bt,bu,bv,d,p,cM,bw int32
var bx,by,bz,bA,bB,bC,aq,bD,bE,ar,bF,bG,Z,bH,bI,cN int32
var bJ,bK,bL,bM,bN,as,cO,bO,at,bP,bQ,au,cP,bR,cQ,av int32
var cR,bS,aw,bT,bU,ax,cS,bV,bW,ay,cT,bX,cU,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,az,cV,b7,b8,aA,b9,aB,ca,cb,aa int32
var cW,cc,cd,ce,cf,cg,ch,ci,cj,aC,cX,ck,cl,aD,cm,aE int32
var cn,co,ab,cY,cp,cq,cr,aF,cs,aG,ac,cZ,ct,c0,cu,e int32
var cv,H,aH,aI,c1,ad,ae,cw,c2,cx,aJ,cy,aK,c3,aL,c4 int32
var cz,aM,c5,aN,aO,c6,aP,aQ,cA,cB,cC,cD,cE,cF,cG,aR int32
var aS,aT,aU,I,J,w,K,L int32
af=0
k= *_i32(a,uint32(l0)+4)
aV= *_i32(a,uint32(k)+52)
if aV!=0{goto r
}
aW=64
s:cH= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(l0)+12)
cI= *_i32(a,uint32(l0)+8)
ag= *_i32(a,uint32(k)+56)
aX=0
cJ= *_i32(a,uint32(l0)+20)
ah= *_i32(a,uint32(l0)+16)
aY=cJ-ah
if aX<aY{goto t
}
aZ=aX
u:if aZ==0{goto v
}
if ag!=0{goto w
}
a0=0
x:a1=af
a2=a0
a3=1
y:ai=a3
q=cH
O=ah
r=ag
x=a1
i=cI
y=aY
aj=a2
z=af
s=aW
e:if ai==0{goto z
}
if uint32(i)<uint32(N){goto A
}
I=q
J=O
w=0-r
K=i
L=s
b: *_i32(a,uint32(k)+52)=L
*_i32(a,uint32(l0)+24)=I
*_i32(a,uint32(l0)+16)=J
*_i32(a,uint32(l0)+8)=K
*_i32(a,uint32(k)+56)=0-w&(w>>31)
return
r:aW=aV
goto s
t:aZ=ag
goto u
v:a1=ah
a2=af
a3=0
goto y
w:a0= -1
goto x
f:am=bg
c=bh
b=O
f=bi
n=bj
o=bk
g=bl
h=aj
an=bm
t=bn
g:if am==0{goto B
}
d=f-t
if uint32(f-55204)<=4294924443{p=f&-128|64
goto c
}
if uint32(f)<12448{p=12400
goto c
}
if uint32(f-19968)<20902{p=30481
goto c
}
if 44031<uint32(f){p=49617
goto c
}
p=f&65408|64
c:if uint32(d- -64)<=127{goto C
}
if 21025<uint32(d+10513){goto h
}
if uint32(g)<2{goto h
}
if 0<=d{goto D
}
aq=243
bD= -64-d
bE=base.I32_div_u_s(bD,aq)
ar=bD-bE*aq
if ar!=0{goto E
}
bF=0
F:bG=bF-bE+80
if ar==0{goto G
}
Z=aq-ar
bH=bG
H: *_u8(a,uint32(b))=uint8(bH)
if Z<20{bI=Z
goto i
}
bJ=Z+13
I: *_u8(a,uint32(b)+1)=uint8(bJ)
*_i32(a,uint32(c)+4)=h
*_i32(a,uint32(c))=h
bK=2
aR=c+8
aS=b
aT=b+bK
aU=g-bK
j:am=0
c=aR
b=aS
n=aT
g=aU
t=p
goto g
z:a4=(N-i)>>1
if y<a4{goto J
}
ak=a4
K:if ak<=0{Q=q
R=r
F=x
S=i
T=z
U=s
goto d
}
a5=ak+1
A=q
B=x
C=i
D=z
E=s
L:j=int32(*_u16(a,uint32(C)))
if 12287<uint32(j){Q=A
R=j
F=B
S=C
T=D
U=E
goto d
}
if uint32(j)<=32{goto M
}
a7=j-E
if 127<uint32(a7- -64){Q=A
R=j
F=B
S=C
T=D
U=E
goto d
}
al=j&16256|64
a8=a7-112
N: *_u8(a,uint32(B))=uint8(a8)
*_i32(a,uint32(A))=D
P=1
a9=B+P
ba=A+4
bb=D+P
bc=C+2
bd=a5-P
if P<bd{a5=bd
A=ba
B=a9
C=bc
D=bb
E=al
goto L
}
Q=ba
R=j
F=a9
S=bc
T=bb
U=al
d:cK= *_i32(a,uint32(l0)+20)
bg=0
bh=Q
bi=R
bj=F
bk=S
bl=cK-F
bm=T
bn=U
goto f
J:ak=y
goto K
M:if j!=32{goto O
}
a6=E
P:al=a6
a8=j
goto N
O:a6=64
goto P
A:V=int32(*_u16(a,uint32(i)))
cL=base.B2i32(V&64512==56320)
if V&64512==56320{goto Q
}
be=r
R:if V&64512==56320{goto S
}
bf=0
T:bg=1
bh=q
bi=be
bj=x
bk=i+bf
bl=y
bm=cL+z
bn=s
goto f
Q:be=V+r<<10-56613888
goto R
S:bf=2
goto T
U:am=1
c=v
b=ao
f=l
o=bt
g=bu
h=X
an=bv
t=W
goto g
V:ai=0
q=by
O=b
r=f
x=bz
i=o
y=bx
aj=h
z=an
s=p
goto e
k: *_i32(a,uint32(l1))=15
I=cC
J=cG
w=cD
K=cE
L=cF
goto b
W:cC=bp
cD=l
cE=ap
cF=Y
cG=br+n
goto k
B:if uint32(N)<=uint32(o){goto X
}
if g<=0{cC=c
cD=f
cE=o
cF=t
cG=n
goto k
}
u=0
v=c
G=o
W=t
bo=1
Y:X=u+an
ao=u+n
l=int32(*_u16(a,uint32(G)))
if 32<uint32(l){goto Z
}
*_u8(a,uint32(ao))=uint8(l)
*_i32(a,uint32(v))=X
if l!=32{goto aa
}
Y=W
ab:ap=G+2
if uint32(ap)<uint32(N){goto ac
}
I=v+4
J=u+n+1
w=l
K=G+2
L=Y
goto b
X:I=c
J=n
w=f
K=o
L=t
goto b
Z:bt=G+2
bu=g-u
bv=X+1
if l&64512!=55296{goto U
}
ai=1
q=v
O=ao
r=l
x=n
i=bt
y=bu
aj=X
z=bv
s=W
goto e
aa:Y=64
goto ab
ac:bp=v+4
bq=1
br=u+bq
bs=bo-bq
if g+bs<2{goto W
}
u=br
v=bp
G=ap
W=Y
bo=bs
goto Y
C:cM=d-112
*_u8(a,uint32(b))=uint8(cM)
*_i32(a,uint32(c))=h
bw=1
bx=g-bw
by=c+4
bz=b+bw
if f<12288{goto V
}
aR=by
aS=b
aT=bz
aU=bx
goto j
h:if-64<=d{goto ad
}
if 4294956783<=uint32(d){goto ae
}
if 4294779636<=uint32(d){goto af
}
cl= -187660-d
aD=243
cm=base.I32_div_u_s(cl,aD)
aE=cl-cm*aD
cn=0
co=cm+base.B2i32(aE!=cn)
if aE!=0{goto ag
}
ab=cn
ah:if 20<=uint32(ab){goto ai
}
cY=int32(*_i8(a,uint32(ab)+uint32(_consts[149])))
cp=cY
aj:cq=243
cr=base.I32_div_u_s(co,cq)
aF=co-cr*cq
if aF!=0{goto ak
}
cs=0
al:aG=cs-cr
if aF!=0{goto am
}
ac=0
an:if 20<=uint32(ac){goto ao
}
cZ=int32(*_i8(a,uint32(ac)+uint32(_consts[149])))
ct=cZ
ap:if-223<=aG{goto aq
}
c0=int32(*_i8(a,uint32(aG)+uint32(_consts[150])))
cu=c0
ar:e=cp|ct<<8|cu<<16|553648128
a:cv=e>>24
if 67108864<=uint32(e){goto as
}
H=cv
at:if H<=g{goto au
}
cy=k+76
aK=H-g
switch aK-1{case 0:cz=cy
goto l
case 1:aL=cy
goto m
case 2:goto av
default:}
aw: *_u8(a,uint32(k)+63)=uint8(aK)
aM=e>>(uint(aK<<3)%32)
switch g-1{case 0:aP=c
aQ=b
goto n
case 1:aN=c
aO=b
goto o
case 2:goto ax
default:cA=c
cB=b
}
ay: *_i32(a,uint32(l1))=15
I=cA
J=cB
w=f
K=o
L=p
goto b
i:cN=int32(*_u8(a,uint32(bI)+uint32(_consts[149])))
bJ=cN
goto I
G: *_u8(a,uint32(b))=uint8(bG)
bI=0
goto i
D:bA=d+ -64
bB=243
bC=base.I32_div_s(base.I32_extend16_s(bA),bB)
Z=base.I32_extend16_s(bA-bC*bB)
bH=(bC+208)&65535
goto H
E:bF= -1
goto F
ad:if d<=10512{goto az
}
if uint32(d)<=187659{goto aA
}
aw=d-187660
bT=243
bU=base.I32_div_u_s(aw,bT)
ax=aw-bU*bT
if 20<=uint32(ax){goto aB
}
cS=int32(*_i8(a,uint32(ax)+uint32(_consts[149])))
bV=cS
aC:bW=base.I32_div_u_s(aw,int32(59049))
ay=base.I32_rem_u_s(bU,int32(243))
if 20<=uint32(ay){goto aD
}
cT=int32(*_i8(a,uint32(ay)+uint32(_consts[149])))
bX=cT
aE:if 1368640<=uint32(d){goto aF
}
cU=int32(*_i8(a,uint32(bW)+uint32(_consts[149])))
bY=cU
aG:e=bV|bX<<8|bY<<16| -33554432
goto a
az:bL=d+ -64
bM=243
bN=base.I32_div_s(base.I32_extend16_s(bL),bM)
as=base.I32_extend16_s(bL-bN*bM)
if 20<=as{goto aH
}
cO=int32(*_i8(a,uint32(as)+uint32(_consts[149])))
bO=cO
aI:e=bO|(bN&65535<<8+53248)|33554432
goto a
aH:bO=as+13
goto aI
aA:at=d-10513
bP=243
bQ=base.I32_div_u_s(at,bP)
au=at-bQ*bP
if 20<=uint32(au){goto aJ
}
cP=int32(*_i8(a,uint32(au)+uint32(_consts[149])))
bR=cP
aK:cQ=base.I32_div_u_s(at,int32(59049))
av=base.I32_rem_u_s(bQ&65535,int32(243))
if 20<=uint32(av){goto aL
}
cR=int32(*_i8(a,uint32(av)+uint32(_consts[149])))
bS=cR
aM:e=bR|(cQ<<16+16449536)|bS<<8|50331648
goto a
aJ:bR=au+13
goto aK
aL:bS=av+13
goto aM
aB:bV=ax+13
goto aC
aD:bX=ay+13
goto aE
aF:bY=bW+13
goto aG
ae:bZ= -64-d
b0=65535
b1=243
b2=base.I32_div_u_s(bZ&b0,b1)
b3=bZ-b2*b1
b4=b3&b0
if b4!=0{goto aN
}
b5=0
aO:if b4!=0{goto aP
}
b6=0
aQ:az=b6&65535
if 20<=uint32(az){goto aR
}
cV=int32(*_i8(a,uint32(az)+uint32(_consts[149])))
b7=cV
aS:e=b7|((b5-b2)<<8+20480)|33554432
goto a
aN:b5= -1
goto aO
aP:b6=243-b3
goto aQ
aR:b7=az+13
goto aS
af:b8= -10513-d
aA=243
b9=base.I32_div_u_s(b8,aA)
aB=b8-b9*aA
ca=0
cb=b9+base.B2i32(aB!=ca)
if aB!=0{goto aT
}
aa=ca
aU:if 20<=uint32(aa){goto aV
}
cW=int32(*_i8(a,uint32(aa)+uint32(_consts[149])))
cc=cW
aW:cd=65535
ce=243
cf=base.I32_div_u_s(cb&cd,ce)
cg=cb-cf*ce
ch=cg&cd
if ch!=0{goto aX
}
ci=0
aY:if ch!=0{goto aZ
}
cj=0
a0:aC=cj&65535
if 20<=uint32(aC){goto a1
}
cX=int32(*_i8(a,uint32(aC)+uint32(_consts[149])))
ck=cX
a2:e=cc|((ci-cf)<<16+2424832)|ck<<8|50331648
goto a
aT:aa=aA-aB
goto aU
aV:cc=aa+13
goto aW
aX:ci= -1
goto aY
aZ:cj=243-cg
goto a0
a1:ck=aC+13
goto a2
ag:ab=aD-aE
goto ah
ai:cp=ab+13
goto aj
ak:cs= -1
goto al
am:ac=243-aF
goto an
ao:ct=ac+13
goto ap
aq:cu=aG+256
goto ar
as:H=4
goto at
au:switch H-2{case 0:ad=c
ae=b
goto p
case 1:aH=c
aI=b
goto q
case 2:goto a3
default:cx=c
aJ=b
}
a4:aR=cx
aS=aJ
aT=aJ
aU=g-H
goto j
p:cw=8
c2=int32(uint32(e)>>(uint(cw)%32))
*_u8(a,uint32(ae))=uint8(c2)
*_i32(a,uint32(ad))=h
*_u8(a,uint32(ae)+1)=uint8(e)
*_i32(a,uint32(ad)+4)=h
cx=ad+cw
aJ=ae+2
goto a4
q:c1=int32(uint32(e)>>16)
*_u8(a,uint32(aI))=uint8(c1)
*_i32(a,uint32(aH))=h
ad=aH+4
ae=aI+1
goto p
a3: *_u8(a,uint32(b))=uint8(cv)
*_i32(a,uint32(c))=h
aH=c+4
aI=b+1
goto q
l: *_u8(a,uint32(cz))=uint8(e)
goto aw
m:c4=int32(uint32(e)>>8)
*_u8(a,uint32(aL))=uint8(c4)
cz=aL+1
goto l
av:c3=int32(uint32(e)>>16)
*_u8(a,uint32(k)+76)=uint8(c3)
aL=k+77
goto m
n: *_u8(a,uint32(aQ))=uint8(aM)
*_i32(a,uint32(aP))=h
cA=aP+4
cB=aQ+1
goto ay
o:c6=int32(uint32(aM)>>8)
*_u8(a,uint32(aO))=uint8(c6)
*_i32(a,uint32(aN))=h
aP=aN+4
aQ=aO+1
goto n
ax:c5=int32(uint32(aM)>>16)
*_u8(a,uint32(b))=uint8(c5)
*_i32(a,uint32(c))=h
aN=c+4
aO=b+1
goto o
}
func Fn35137(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,a5,e,a6,r,g,a7,an,G,a8,P,h,Q,ao,R,ap int32
var aq,n,c,f,d,S,b,a9,ba,bb,s,T,U,ar,bc,bd int32
var be,bf,bg,as,at,V,au,bh,p,W,bi,X,bj,H,bk,bl int32
var I,bm,bn,Y,bo,av,aw,bp,ax,ay,Z,az,aA,aB,aC,aD int32
var J,aa,ab,K,L,bq,br,bs,aE,t,ac,ad,aF,bt,bu,bv int32
var bw,bx,aG,aH,aI,by,u,ae,af,aJ,aK,bz,bA,bB,bC,bD int32
var aL,bE,i,j,ag,aM,v,aN,aO,ah,aP,aQ,bF,aR,ai,aS int32
var bG,bH,aj,aT,aU,aV,ak,aW,bI,w,x,aX,aY,al,aZ,bJ int32
var o,k,a0,a1,N,a2,q,O,am,bK,a3,a4,y,z,A,B int32
var C,bL,D,E,F,bM,bN int32
l=0
a5=m.G0
e=a5-16
m.G0=e
a6= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+16)
g=a6-r
a7= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(l0)+8)
G=(a7-an)>>1
a8= *_i32(a,uint32(l0)+24)
P= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(P)+8)
Q=int32(*_u8(a,uint32(h)+14))
ao= *_i32(a,uint32(P)+56)
if ao==l{goto g
}
if g<=0{goto g
}
a1=ao
N=l
a2=P
q=l
O=Q
am=l
l:if G<=q{goto m
}
bK= *_i32(a,uint32(l0)+8)
a3=int32(*_u16(a,uint32(bK+q<<1)))
if a3&64512!=56320{goto n
}
*_i32(a,uint32(a2)+56)=0
a4=10
y=a3+a1<<(uint(a4)%32)-56613888
z=N
A=q+1
B=O
C=a4
c: *_i32(a,uint32(l1))=C
bL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bL)+56)=y
D=z
E=A
F=B
d: *_u8(a,uint32(h)+14)=uint8(F)
bM= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bM+D
bN= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=bN+E<<1
m.G0=e+16
return
g:if G<=0{goto o
}
R=0
ap=a8
aq=l
n=Q
p:c=R
f=ap
d=aq
S=an+R<<1
q: *_i32(a,uint32(e)+12)=65535
if g<=d{goto r
}
b=int32(*_u16(a,uint32(S)))
if b!=126{goto s
}
a9= *_i32(a,uint32(l0)+16)
ba=126
*_u8(a,uint32(a9+d))=uint8(ba)
bb= *_i32(a,uint32(l0)+24)
if bb!=0{goto t
}
s=f
u:T=d+1
if g<=T{goto v
}
be= *_i32(a,uint32(l0)+16)
bf=126
*_u8(a,uint32(be+T))=uint8(bf)
bg= *_i32(a,uint32(l0)+24)
if bg!=0{goto w
}
as=s
x:at=as
V=d+2
y:au=c+1
if au<G{c=au
f=at
d=V
S=S+2
goto q
}
D=V
E=c+1
F=n
goto d
o:D=l
E=l
F=Q
goto d
z:D=k
E=c+1
F=L
goto d
a: *_i32(a,uint32(e)+12)=65535
a0=c+1
if a0<G{R=a0
ap=o
aq=k
n=L
goto p
}
goto z
h:aX= *_i32(a,uint32(e)+12)
if x<g{goto A
}
al= *_i32(a,uint32(l0)+4)
aZ=int32(*_i8(a,uint32(al)+63))
bJ=aZ+1
*_u8(a,uint32(al)+63)=uint8(bJ)
*_u8(a,uint32(al+aZ+76))=uint8(aX)
*_i32(a,uint32(l1))=15
o=w
k=x
goto a
i:ak= *_i32(a,uint32(l0)+4)
aW=int32(*_i8(a,uint32(ak)+63))
bI=aW+1
*_u8(a,uint32(ak)+63)=uint8(bI)
*_u8(a,uint32(ak+aW+76))=uint8(aV)
*_i32(a,uint32(l1))=15
o=aU
k=v
goto a
B: *_u8(a,uint32(v+r))=uint8(aN)
*_i32(a,uint32(i)+4)=c
o=i+8
k=j+2
goto a
r: *_i32(a,uint32(l1))=15
D=d
E=c
F=n
goto d
s:if uint32(b)<=127{goto C
}
bh= *_i32(a,uint32(h))
p= *_i32(a,uint32(bh)+24)
W=e+12
bi= *_i32(a,uint32(l0)+4)
X=int32(*_i8(a,uint32(bi)+35))
if 65536<=b{goto D
}
E:H= *_i32(a,uint32(p)+52)
bk=int32(*_u8(a,uint32(p)+200))
switch bk{case 0:goto F
case 1:goto G
default:aD= -1
}
H:J=aD
f:if J!=2{goto e
}
aa= *_i32(a,uint32(e)+12)
if 23645<uint32((aa+24159)&65534){goto e
}
if 93<uint32((aa+95)&254){goto e
}
ab=aa-32896
*_i32(a,uint32(e)+12)=ab
if ab==65535{goto e
}
K=ab
I:L=base.B2i32(255<uint32(K))
*_u8(a,uint32(h)+14)=uint8(L)
if L==base.I32_extend8_s(n){goto J
}
K:br= *_i32(a,uint32(l0)+16)
bs=126
*_u8(a,uint32(br+d))=uint8(bs)
aE= *_i32(a,uint32(l0)+24)
if uint32(K)<=255{goto L
}
if aE!=0{goto M
}
u=f
N:ae=d+1
if g<=ae{goto O
}
bB= *_i32(a,uint32(l0)+16)
bC=123
*_u8(a,uint32(bB+ae))=uint8(bC)
bD= *_i32(a,uint32(l0)+24)
if bD!=0{goto P
}
aL=u
Q:bE=1
*_u8(a,uint32(h)+12)=uint8(bE)
i=aL
j=d+2
j:ag= *_i32(a,uint32(e)+12)
aM=int32(uint32(ag)>>8)
if j<g{goto R
}
ah= *_i32(a,uint32(l0)+4)
aP=int32(*_i8(a,uint32(ah)+63))
aQ=1
bF=aP+aQ
*_u8(a,uint32(ah)+63)=uint8(bF)
aR=76
*_u8(a,uint32(ah+aP+aR))=uint8(aM)
ai= *_i32(a,uint32(l0)+4)
aS=int32(*_i8(a,uint32(ai)+63))
bG=aS+aQ
*_u8(a,uint32(ai)+63)=uint8(bG)
bH= *_i32(a,uint32(e)+12)
*_u8(a,uint32(ai+aS+aR))=uint8(bH)
*_i32(a,uint32(l1))=15
o=i
k=j
goto a
t: *_i32(a,uint32(f))=c
s=f+4
goto u
v:U= *_i32(a,uint32(l0)+4)
ar=int32(*_i8(a,uint32(U)+63))
bc=ar+1
*_u8(a,uint32(U)+63)=uint8(bc)
bd=126
*_u8(a,uint32(U+ar+76))=uint8(bd)
*_i32(a,uint32(l1))=15
at=s
V=T
goto y
w: *_i32(a,uint32(s))=c
as=s+4
goto x
e:aj=c+1
if b&63488!=55296{y=b
z=d
A=aj
B=n
C=10
goto c
}
if b&1024!=0{y=b
z=d
A=aj
B=n
C=12
goto c
}
aT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aT)+56)=b
a1=b
N=d
a2=aT
q=aj
O=n
am=b
goto l
C: *_i32(a,uint32(e)+12)=b
K=b
goto I
b:aA= *_i32(a,uint32(p)+224)
if aA==0{goto S
}
aB=Fn35056(m,aA,b,W,X)
a=m.M
aC=aB>>31
aD=aB^aC-aC
goto H
D:bj=int32(*_u8(a,uint32(p)+201))
if bj&1==0{goto b
}
goto E
G:bo= *_i32(a,uint32(p)+188)
av=2
aw=1
bp=int32(*_u16(a,uint32(H+b>>10<<(uint(aw)%32))))
ax= *_i32(a,uint32(H+int32(uint32(b)>>(uint(av)%32))&252+bp<<(uint(av)%32)))
ay=b&15
Z=int32(*_u16(a,uint32(bo+ax<<5&2097120+ay<<(uint(aw)%32))))
if int32(uint32(ax)>>(uint(ay)%32))&65536==0{goto T
}
U: *_i32(a,uint32(W))=Z
if uint32(Z)<256{goto V
}
az=2
W:J=az
goto f
F:bl= *_i32(a,uint32(p)+188)
I=1
bm=int32(*_u16(a,uint32(H+b>>10<<(uint(I)%32))))
bn=int32(*_u16(a,uint32(H+int32(uint32(b)>>3)&126+bm<<(uint(I)%32))))
Y=int32(*_u16(a,uint32(bl+b&15<<(uint(I)%32)+bn<<(uint(I)%32))))
if X!=0{goto X
}
if uint32(Y&65535)<3072{goto b
}
Y: *_i32(a,uint32(W))=Y&255
J=1
goto f
X:if 2047<uint32(Y&65535){goto Y
}
goto b
T:if X!=0{goto k
}
if uint32(b-57344)<6400{goto k
}
if 131071<uint32(b-983040){goto b
}
k:if Z==0{goto b
}
goto U
V:az=1
goto W
S:J=0
goto f
Z:if uint32(K)<256{w=f
x=d
goto h
}
i=f
j=d
goto j
J:bq=int32(*_u8(a,uint32(h)+12))
if bq!=0{goto Z
}
goto K
L:if aE!=0{goto aa
}
t=f
ab:ac=d+1
if g<=ac{goto ac
}
bv= *_i32(a,uint32(l0)+16)
bw=125
*_u8(a,uint32(bv+ac))=uint8(bw)
bx= *_i32(a,uint32(l0)+24)
if bx!=0{goto ad
}
aG=t
ae:aH=aG
aI=d+2
af:by=1
*_u8(a,uint32(h)+12)=uint8(by)
w=aH
x=aI
goto h
aa: *_i32(a,uint32(f))=c
t=f+4
goto ab
ac:ad= *_i32(a,uint32(l0)+4)
aF=int32(*_i8(a,uint32(ad)+63))
bt=aF+1
*_u8(a,uint32(ad)+63)=uint8(bt)
bu=125
*_u8(a,uint32(ad+aF+76))=uint8(bu)
*_i32(a,uint32(l1))=15
aH=t
aI=ac
goto af
ad: *_i32(a,uint32(t))=c
aG=t+4
goto ae
M: *_i32(a,uint32(f))=c
u=f+4
goto N
O:af= *_i32(a,uint32(l0)+4)
aJ=int32(*_i8(a,uint32(af)+63))
aK=1
bz=aJ+aK
*_u8(a,uint32(af)+63)=uint8(bz)
bA=123
*_u8(a,uint32(af+aJ+76))=uint8(bA)
*_i32(a,uint32(l1))=15
*_u8(a,uint32(h)+12)=uint8(aK)
i=u
j=ae
goto j
P: *_i32(a,uint32(u))=c
aL=u+4
goto Q
R: *_u8(a,uint32(j+r))=uint8(aM)
v=j+1
if i!=0{goto ag
}
aO=0
if g<=v{aU=aO
aV=ag
goto i
}
*_u8(a,uint32(v+r))=uint8(ag)
o=aO
k=j+2
goto a
ag: *_i32(a,uint32(i))=c
aN= *_i32(a,uint32(e)+12)
if v<g{goto B
}
aU=i+4
aV=aN
goto i
A: *_u8(a,uint32(x+r))=uint8(aX)
aY=x+1
if w!=0{*_i32(a,uint32(w))=c
o=w+4
k=aY
goto a
}
o=0
k=aY
goto a
m:y=am
z=N
A=q
B=O
C=0
goto c
n:y=am
z=N
A=q
B=O
C=12
goto c
}
func Fn35852(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ag,t,D,d,ah,n,j,E,ai,aj,o,F,G,H,I,u int32
var J,K,L,p,f,N,O,v,P,q,ak,al,Q,R,w,r int32
var e,g,am,an,S,ao,ap,T,s,aq,U,i,V,x,y,k int32
var ar,as,at,b,au,av,W,aw,X,Y,z,ax,Z,ay,A,az int32
var aA,c,l,B,aa,ab,ac,aB,aC,ad,ae,C,af,h int32
ag= *_i32(a,uint32(l4))
if 0<ag{goto c
}
t=1
if l2<l1{h=t
goto a
}
if 1114111<uint32(l1){h=t
goto a
}
if 1114111<uint32(l2){h=t
goto a
}
D=30
d= *_i32(a,uint32(l0)+52)
if d==0{h=D
goto a
}
ah=int32(*_u8(a,uint32(d)+uint32(_consts[151])))
if ah!=0{h=D
goto a
}
n=l2+1
j=l1&31
if j!=0{goto j
}
q=l1
k:ak= *_i32(a,uint32(d)+uint32(_consts[152]))
if ak==l3{goto l
}
Q= -1
m:R=n&4194272
if q<R{goto n
}
aa=q
o:ab=n&31
if ab==0{goto c
}
ac=Fn35850(m,d,aa,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto d
}
if ac<0{goto e
}
aC= *_i32(a,uint32(d)+uint32(_consts[153]))
ad=2
ae=aC+ac<<(uint(ad)%32)
C=ae
p: *_i32(a,uint32(C))=l3
af=C+4
if uint32(af)<uint32(ae+ab<<(uint(ad)%32)){C=af
goto p
}
c:return
a: *_i32(a,uint32(l4))=h
return
e:h=7
goto a
j:E=Fn35850(m,d,l1,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto d
}
if E<0{goto e
}
aj= *_i32(a,uint32(d)+uint32(_consts[153]))
o=aj+E<<2
F=(l1+31)&4194272
if uint32(F)<=uint32(n){goto q
}
N=2
O=n&31
if uint32(O)<=uint32(j){goto c
}
v=o+j<<(uint(N)%32)
r: *_i32(a,uint32(v))=l3
P=v+4
if uint32(P)<uint32(o+O<<(uint(N)%32)){v=P
goto r
}
goto c
d:return
g:q=F
goto k
q:G=j<<2
H=(0-l1)&7
if H!=0{goto s
}
L=G
t:if uint32(j^31)<7{goto g
}
p=L
u:f=p+o
*_i32(a,uint32(f))=l3
*_i32(a,uint32(f+28))=l3
*_i32(a,uint32(f+24))=l3
*_i32(a,uint32(f+20))=l3
*_i32(a,uint32(f+16))=l3
*_i32(a,uint32(f+12))=l3
*_i32(a,uint32(f+8))=l3
*_i32(a,uint32(f+4))=l3
if uint32(p)<96{p=p+32
goto u
}
goto g
s:I=H
u=G
v: *_i32(a,uint32(u+o))=l3
J=u+4
K=I-1
if K!=0{I=K
u=J
goto v
}
L=J
goto t
l:al= *_i32(a,uint32(d)+uint32(_consts[154]))
Q=al
goto m
n:w=d+144172
r=d+2176
e=q
g=Q
w:am= *_i32(a,uint32(d)+uint32(_consts[152]))
if am==l3{goto x
}
y:if e&-1024==55296{x=2048
goto f
}
T=d+int32(uint32(e)>>9)&8388604
s= *_i32(a,uint32(T))
aq= *_i32(a,uint32(d)+uint32(_consts[155]))
if s==aq{goto z
}
if 0<=s{x=s
goto f
}
*_i32(a,uint32(l4))=5
return
A:aa=B
goto o
b:B=e+32
if B<R{e=B
g=l
goto w
}
goto A
x:if e&2096128==55296{goto B
}
an= *_i32(a,uint32(d+int32(uint32(e)>>9)&8388604))
S=an+int32(uint32(e)>>5)&63
C:ao= *_i32(a,uint32(r+S<<2))
ap= *_i32(a,uint32(d)+uint32(_consts[154]))
if ao==ap{l=g
goto b
}
goto y
B:S=int32(uint32(e)>>5)+320
goto C
f:y=r+x<<2+int32(uint32(e)>>3)&252
k= *_i32(a,uint32(y))
ar= *_i32(a,uint32(d)+uint32(_consts[154]))
if k==ar{goto h
}
as= *_i32(a,uint32(w+k>>5<<2))
if as!=1{goto h
}
if 2175<k{goto i
}
at= *_i32(a,uint32(d)+uint32(_consts[153]))
b=at+k<<2
*_i32(a,uint32(b)+124)=l3
*_i32(a,uint32(b)+120)=l3
*_i32(a,uint32(b)+116)=l3
*_i32(a,uint32(b)+112)=l3
*_i32(a,uint32(b)+108)=l3
*_i32(a,uint32(b)+104)=l3
*_i32(a,uint32(b)+100)=l3
*_i32(a,uint32(b)+96)=l3
*_i32(a,uint32(b)+92)=l3
*_i32(a,uint32(b)+88)=l3
*_i32(a,uint32(b)+84)=l3
*_i32(a,uint32(b)+80)=l3
*_i32(a,uint32(b)+76)=l3
*_i32(a,uint32(b)+72)=l3
*_i32(a,uint32(b)+68)=l3
*_i32(a,uint32(b)+64)=l3
*_i32(a,uint32(b)+60)=l3
*_i32(a,uint32(b)+56)=l3
*_i32(a,uint32(b)+52)=l3
*_i32(a,uint32(b)+48)=l3
*_i32(a,uint32(b)+44)=l3
*_i32(a,uint32(b)+40)=l3
*_i32(a,uint32(b)+36)=l3
*_i32(a,uint32(b)+32)=l3
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+24)=l3
*_i32(a,uint32(b)+20)=l3
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l3
*_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l3
l=g
goto b
z:U=5
i= *_i32(a,uint32(d)+uint32(_consts[156]))
if 35424<i{h=U
goto a
}
*_i32(a,uint32(d)+uint32(_consts[156]))=i- -64
V=2
base.MemoryCopy(m,r+i<<(uint(V)%32),r+s<<(uint(V)%32),int32(256))
if i<0{h=U
goto a
}
*_i32(a,uint32(T))=i
x=i
goto f
i:if 0<=g{goto D
}
A=Fn35850(m,d,e,1)
a=m.M
az=m.ExcPending
if az!=0{goto d
}
if A<0{goto e
}
aA= *_i32(a,uint32(d)+uint32(_consts[153]))
c=aA+A<<2
*_i32(a,uint32(c)+124)=l3
*_i32(a,uint32(c)+120)=l3
*_i32(a,uint32(c)+116)=l3
*_i32(a,uint32(c)+112)=l3
*_i32(a,uint32(c)+108)=l3
*_i32(a,uint32(c)+104)=l3
*_i32(a,uint32(c)+100)=l3
*_i32(a,uint32(c)+96)=l3
*_i32(a,uint32(c)+92)=l3
*_i32(a,uint32(c)+88)=l3
*_i32(a,uint32(c)+84)=l3
*_i32(a,uint32(c)+80)=l3
*_i32(a,uint32(c)+76)=l3
*_i32(a,uint32(c)+72)=l3
*_i32(a,uint32(c)+68)=l3
*_i32(a,uint32(c)+64)=l3
*_i32(a,uint32(c)+60)=l3
*_i32(a,uint32(c)+56)=l3
*_i32(a,uint32(c)+52)=l3
*_i32(a,uint32(c)+48)=l3
*_i32(a,uint32(c)+44)=l3
*_i32(a,uint32(c)+40)=l3
*_i32(a,uint32(c)+36)=l3
*_i32(a,uint32(c)+32)=l3
*_i32(a,uint32(c)+28)=l3
*_i32(a,uint32(c)+24)=l3
*_i32(a,uint32(c)+20)=l3
*_i32(a,uint32(c)+16)=l3
*_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(c)+4)=l3
*_i32(a,uint32(c))=l3
l=A
goto b
h:au= *_i32(a,uint32(d)+uint32(_consts[153]))
av= *_i32(a,uint32(au+k<<2))
if av==l3{l=g
goto b
}
goto i
D:W=w+int32(uint32(g)>>3)&536870908
aw= *_i32(a,uint32(W))
X=1
*_i32(a,uint32(W))=aw+X
Y= *_i32(a,uint32(y))
z=w+Y>>5<<2
ax= *_i32(a,uint32(z))
Z=ax-X
*_i32(a,uint32(z))=Z
if Z==0{goto E
}
F: *_i32(a,uint32(y))=g
l=g
goto b
E:ay= *_i32(a,uint32(d)+uint32(_consts[157]))
*_i32(a,uint32(z))=0-ay
*_i32(a,uint32(d)+uint32(_consts[157]))=Y
goto F
}
func Fn36052(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,aN,c,z,aO,aP,aQ,Z,aa,A,H,I,J,aR,ab,K int32
var aS,aT,aU,ac,b,g,L,aV,aW,l,aX,aY,ad,aZ,ae,N int32
var O,n,P,i,Q,af,R,a0,a1,ag,S,d,B,a2,a3,a4 int32
var a5,a6,a7,ah,ai,a8,a9,ba,bb,C,bc,aj,h,T,bd,be int32
var ak,bf,U,bg,bh,al,V,D,am,r,bi,an,ao,E,W,ap int32
var aq,ar,as,bj,s,F,o,at,p,e,X,bk,t,j,bl,bm int32
var u,au,av,G,f,aw,ax,bn,bo,bp,ay,bq,az,br,aA,bs int32
var bt,bu,aB,bv,aC,aD,k,aE,aF,bw,bx,by,aG,bz,aH,bA int32
var bB,bC,aI,bD,aJ,aK,bE,Y,aL,aM,bF,v,w,bG,x,y int32
q=0
aN=m.G0
c=aN-160
m.G0=c
z= *_i32(a,uint32(l0))
if z==q{y=q
goto a
}
aO= *_i32(a,uint32(z))
aP= *_i32(a,uint32(l1))
aQ= *_i32(a,uint32(aO))
Z=aP-aQ
if Z!=0{goto h
}
b=z
g=q
i:L= *_i32(a,uint32(b))
aV=int32(*_u8(a,uint32(b)+12))
if aV!=0{goto j
}
aW=int32(*_u8(a,uint32(b)+13))
if aW!=0{goto k
}
l= *_i32(a,uint32(b)+4)
if l==0{goto l
}
aX= *_i32(a,uint32(b)+8)
if aX==0{goto m
}
aY=0
*_u8(a,uint32(g+c))=uint8(aY)
ad=g+1
aZ=int32(*_u8(a,uint32(l)+13))
if aZ!=0{goto d
}
ae= *_i32(a,uint32(l)+8)
if ae==0{goto d
}
O=g<<2+c+36
P=ae
Q=ad
R=l
N=O
n=P
i=Q
af=R
n: *_i32(a,uint32(N))=af
a0=1
*_u8(a,uint32(c+i))=uint8(a0)
a1=int32(*_u8(a,uint32(n)+13))
if a1!=0{goto o
}
ag= *_i32(a,uint32(n)+8)
if ag!=0{O=N+4
P=ag
Q=i+1
R=n
N=O
n=P
i=Q
af=R
goto n
}
S=i
d=n
B=i+1
e:a2= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=a2
*_i32(a,uint32(d)+4)=l
a3= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+8)=a3
*_i32(a,uint32(b)+8)=d
a4=int32(*_u8(a,uint32(d)+12))
*_u8(a,uint32(b)+12)=uint8(a4)
a5=int32(*_u8(a,uint32(d)+13))
*_u8(a,uint32(b)+13)=uint8(a5)
a6=0
*_u16(a,uint32(d)+12)=uint16(a6)
*_i32(a,uint32(c+32+g<<2))=d
a7=int32(*_u8(a,uint32(b)+14))
*_u8(a,uint32(d)+14)=uint8(a7)
if g!=0{goto p
}
*_i32(a,uint32(l0))=d
q:if 2<=B-g{goto r
}
*_i32(a,uint32(d)+4)=b
s:bb= *_i32(a,uint32(d)+8)
C=bb
t:bc=int32(*_u8(a,uint32(C)+12))
if bc==0{goto u
}
v: *_i32(a,uint32(C)+4)=d
h=B
b:T= *_i32(a,uint32(b)+4)
if T==0{goto f
}
bd=int32(*_u8(a,uint32(b)+12))
if bd!=0{goto f
}
be= *_i32(a,uint32(b)+8)
V=be
D=1
am=T
w:if b!=0{goto x
}
y:r=am
z:bi=int32(*_u8(a,uint32(r+D)+12))
if bi==0{goto A
}
B: *_i32(a,uint32(r+D<<2)+4)=V
ao=V
E=r
C:if h==0{goto D
}
W=h-1
ap=2
aq= *_i32(a,uint32(c+32+W<<(uint(ap)%32)))
ar=int32(*_u8(a,uint32(W+c)))
as=aq+ar<<(uint(ap)%32)
*_i32(a,uint32(as)+4)=E
if E==0{goto E
}
F:s=W
F=h<<2+c+24
G:o=int32(*_u8(a,uint32(s+c)))
at=0
p=base.B2i32(o==at)
e= *_i32(a,uint32(F+4))
X=int32(*_u8(a,uint32(e)+14))
if X==at{goto H
}
t=o<<2
j= *_i32(a,uint32(t)+uint32(_consts[158]))
if j==base.I32_extend8_s(X){goto I
}
if s!=0{goto J
}
u=0
K:au=p<<2
av=e+au
G=av+4
f= *_i32(a,uint32(av)+4)
aw=int32(*_u8(a,uint32(f)+14))
if aw==0{goto L
}
if X==aw{goto M
}
aD=f+t
k= *_i32(a,uint32(aD)+4)
aE=k+12
aF=aE+p
bw=int32(*_u8(a,uint32(aF)))
if bw==1{goto N
}
aG=k+au
bz= *_i32(a,uint32(aG)+4)
*_i32(a,uint32(aD+4))=bz
*_i32(a,uint32(aG)+4)=f
O:aH=o+aE
bA=int32(*_u8(a,uint32(aH)))
if bA==1{goto P
}
aI=k+t
bD= *_i32(a,uint32(aI)+4)
*_i32(a,uint32(G))=bD
*_i32(a,uint32(aI)+4)=e
Q:aJ=int32(*_i8(a,uint32(k)+14))
if aJ==j{goto R
}
Y=0
*_u8(a,uint32(f)+14)=uint8(Y)
if aJ==Y-j{goto S
}
aL=Y
T:aM=aL
U: *_u8(a,uint32(e)+14)=uint8(aM)
bF=0
*_u8(a,uint32(k)+14)=uint8(bF)
v=k
w=1
g:if u==0{goto V
}
bG= *_i32(a,uint32(u)+4)
if e==bG{goto W
}
*_i32(a,uint32(u)+8)=v
x=w
c:if s==0{y=L
goto a
}
if x!=0{s=s-1
F=F-4
goto G
}
y=L
a:m.G0=c+160
return y
h:aa=Z
A=z
H=c+32
I=q
X: *_i32(a,uint32(H))=A
J=base.B2i32(0<aa)
*_u8(a,uint32(I+c))=uint8(J)
aR=int32(*_u8(a,uint32(J+A)+12))
if aR==1{y=q
goto a
}
ab=I+1
K= *_i32(a,uint32(A+J<<2)+4)
aS= *_i32(a,uint32(K))
aT= *_i32(a,uint32(l1))
aU= *_i32(a,uint32(aS))
ac=aT-aU
if ac!=0{aa=ac
A=K
H=H+4
I=ab
goto X
}
b=K
g=ab
goto i
j:h=g
goto b
k:h=g
goto b
l:h=g
goto b
m:h=g
goto b
d:S=g
d=l
B=ad
goto e
o:S=i
d=n
B=i+1
goto e
p:ah=g-1
ai=2
a8= *_i32(a,uint32(c+32+ah<<(uint(ai)%32)))
a9=int32(*_u8(a,uint32(ah+c)))
*_i32(a,uint32(a8+a9<<(uint(ai)%32))+4)=d
goto q
r:ba= *_i32(a,uint32(c+32+S<<2))
*_i32(a,uint32(ba)+8)=b
goto s
u:aj= *_i32(a,uint32(C)+4)
if aj!=0{C=aj
goto t
}
goto v
f:ak= *_i32(a,uint32(b)+8)
if ak==0{goto Y
}
bf=int32(*_u8(a,uint32(b)+13))
if bf==0{V=T
D=0
am=ak
goto w
}
Y:U=0
if U<h{goto Z
}
al=U
aa:if b!=0{goto ab
}
ac:ao=al
E=U
goto C
Z:bg=int32(*_u8(a,uint32(h+c-1)))
bh= *_i32(a,uint32(b+4+bg<<2))
al=bh
goto aa
ab:Fn38023(m,b)
a=m.M
goto ac
x:Fn38023(m,b)
a=m.M
goto y
A:an= *_i32(a,uint32(D<<2+r)+4)
if an!=0{r=an
goto z
}
goto B
D: *_i32(a,uint32(l0))=E
y=L
goto a
E:bj=1
*_u8(a,uint32(ar+aq)+12)=uint8(bj)
*_i32(a,uint32(as+4))=ao
goto F
H:bk= *_i32(a,uint32(p<<2)+uint32(_consts[158]))
*_u8(a,uint32(e)+14)=uint8(bk)
x=0
goto c
I:bl=0
*_u8(a,uint32(e)+14)=uint8(bl)
x=1
goto c
J:bm= *_i32(a,uint32(F))
u=bm
goto K
L:ax=o+f
bn=int32(*_u8(a,uint32(ax)+12))
if bn==1{goto ad
}
ay=f+t
bq= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(G))=bq
*_i32(a,uint32(ay)+4)=e
ae: *_u8(a,uint32(f)+14)=uint8(j)
az=0
br=az-j
*_u8(a,uint32(e)+14)=uint8(br)
v=f
w=az
goto g
ad:bo=0
*_u8(a,uint32(ax+12))=uint8(bo)
bp=1
*_u8(a,uint32(e+p)+12)=uint8(bp)
goto ae
M:aA=o+f
bs=int32(*_u8(a,uint32(aA)+12))
if bs==1{goto af
}
aB=f+t
bv= *_i32(a,uint32(aB)+4)
*_i32(a,uint32(G))=bv
*_i32(a,uint32(aB)+4)=e
ag:aC=0
*_u8(a,uint32(f)+14)=uint8(aC)
*_u8(a,uint32(e)+14)=uint8(aC)
v=f
w=1
goto g
af:bt=0
*_u8(a,uint32(aA+12))=uint8(bt)
bu=1
*_u8(a,uint32(e+p)+12)=uint8(bu)
goto ag
N:bx=0
*_u8(a,uint32(aF))=uint8(bx)
by=1
*_u8(a,uint32(o+f)+12)=uint8(by)
goto O
P:bB=0
*_u8(a,uint32(aH))=uint8(bB)
*_i32(a,uint32(G))=k
bC=1
*_u8(a,uint32(e+p)+12)=uint8(bC)
goto Q
R:aK=0
bE=aK-j
*_u8(a,uint32(f)+14)=uint8(bE)
aM=aK
goto U
S:aL=j
goto T
V: *_i32(a,uint32(l0))=v
x=w
goto c
W: *_i32(a,uint32(u)+4)=v
x=w
goto c
}
func Fn36481(m*base.Module,l0 int32)int32{a:=m.M
var c,bb,bc,bd,b,be,bf,aa,bg,ab,bh,ac,bi,B,bj,l int32
var bk,ad,g,bl,ae,af,ag,ah,s,ai,aj,ak,i,al,C,am int32
var D,an,ao,bm,E,bn,n,bo,bp,bq,h,br,F,bs,ap,G int32
var aq,t,u,ar,bt,as,bu,at,o,bv,au,H,bw,av,bx,by int32
var aw,bz,bA,bB,ax,v,ay,az,bC,aA,bD,aB,aC,aD,j,d int32
var I,J,K,bE,bF,e,k,aE,bG,aF,aG,p,w,aH,bH,bI int32
var bJ,bK,x,bL,bM,bN,L,N,aI,bO,bP,aJ,aK,aL,bQ,bR int32
var bS,aM,O,aN,aO,q,P,aP,aQ,bT,Q,bU,bV,bW,bX,R int32
var S,aR,bY,bZ,aS,aT,aU,b0,b1,b2,aV,T,aW,y,aX,aY int32
var aZ,U,a0,b3,a1,V,b4,b5,f int32
var a2,b6,b7,a3,r,W,z,b8,b9,ca,cb,a4,a5,a6,cc,a7 int64
var a8,a9,cd,X,ba,ce,Y,cf,cg,Z,ch,ci int64
var A float32
_,_=bk,bo
c=0
bb=m.G0
bc=m.G4
if bb-bc<65536{goto i
}
bd=m.G0
b=bd-416
m.G0=b
be=int32(*_u8(a,uint32(l0)+2))
if be&2==0{goto e
}
if l0==0{goto j
}
bf= *_i32(a,uint32(l0)+36)
aa=bf
k:if aa==0{goto e
}
if l0==0{goto l
}
bg= *_i32(a,uint32(l0)+40)
ab=bg
m:if l0==0{goto n
}
bh= *_i32(a,uint32(l0)+36)
ac=bh
o:Fn37972(m,ab,ac,16800,23348)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e:B= *_i32(a,uint32(l0)+4)
if 5<uint32(B){f=c
goto b
}
if int32(1)<<(uint(B)%32)&54==0{goto p
}
E=b+384
bn=m.G0
n=bn-16
m.G0=n
if E!=0{goto q
}
r:m.G0=n+16
if l0==0{goto s
}
bq= *_i32(a,uint32(l0)+40)
h=bq
t:br=int32(*_u16(a,uint32(l0)+1))
F=br&1
if F!=0{goto u
}
if l0==0{goto v
}
bu= *_i32(a,uint32(l0)+36)
at=bu
w:o=at
x:if o==0{f=c
goto b
}
bv= *_i32(a,uint32(l0)+460)
au=int32(*_u8(a,uint32(l0)+456))
if au!=0{goto y
}
H=100
z:if uint32(bv)<uint32(H*o){goto A
}
if au!=0{goto f
}
A=float32(0)
c:if l0==0{goto B
}
bD= *_i32(a,uint32(l0)+36)
aB=bD
C:if aB!=0{goto D
}
V=c
E:if l0!=0{}
F: *_i32(a,uint32(l0)+464)=V
b4= *_i32(a,uint32(l0)+480)
Fn37972(m,b4,V,8,23349)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
f=c
b:m.G0=b+416
return f
i:base.Wasm_trap_unreachable()
for{}
j:aa=0
goto k
l:ab=0
goto m
n:ac=0
goto o
a:return 0
p:if B!=3{f=c
goto b
}
bj=m.G0
l=bj-16
m.G0=l
*_i64(a,uint32(l)+8)=0
a2=1000000000
bk=Fn37745(m,0,a2,l+8)
a=m.M
b6= *_i64(a,uint32(l)+8)
b7=base.I64_div_u_s(b6,a2)
m.G0=l+16
ad=base.I32_wrap_i64(b7)
g= *(*int32)(unsafe.Add(a,_consts[159]))
if g==0{goto G
}
ae=3
if g==7{goto H
}
af=1
I:if g==31{goto J
}
ag=af
K: *(*int32)(unsafe.Add(a,_consts[160]))=ag
ah=0
*(*int32)(unsafe.Add(a,_consts[161]))=ah
s= *(*int32)(unsafe.Add(a,_consts[162]))
if g<=ah{goto g
}
ai=g&3
a3=base.I64_extend_i32_u(ad)
aj=0
if 4<=uint32(g){goto L
}
am=aj
a4=a3
M:D=s+am<<2
a5=a4
an=ai
N:a6=a5*6364136223846793005+1
cc=int64(uint64(a6)>>32)
*_u32(a,uint32(D))=uint32(cc)
ao=an-1
if ao!=0{D=D+4
a5=a6
an=ao
goto N
}
g:bm= *_i32(a,uint32(s))
*_i32(a,uint32(s))=bm|1
O:f=c
goto b
G:bl= *(*int32)(unsafe.Add(a,_consts[162]))
*_i32(a,uint32(bl))=ad
goto O
H:af=ae
goto I
J:ag=ae
goto K
L:ak=aj
i=s
r=a3
P:W=r*-338549647893938671-3767834731638794740
z=32
b8=int64(uint64(W)>>(uint(z)%64))
*_u32(a,uint32(i+12))=uint32(b8)
b9=int64(uint64(r*793875393913628917-4561710125552423657)>>(uint(z)%64))
*_u32(a,uint32(i+8))=uint32(b9)
al=4
ca=int64(uint64(r*7520897724310334953+6364136223846793006)>>(uint(z)%64))
*_u32(a,uint32(i+al))=uint32(ca)
cb=int64(uint64(r*6364136223846793005+1)>>(uint(z)%64))
*_u32(a,uint32(i))=uint32(cb)
C=ak+al
if g&2147483644!=C{ak=C
i=i+16
r=W
goto P
}
if ai==0{goto g
}
am=C
a4=W
goto M
q: *_i64(a,uint32(n)+8)=0
bo=Fn37745(m,0,1000,n+8)
a=m.M
a7= *_i64(a,uint32(n)+8)
a8=1000000000
a9=base.I64_div_u_s(a7,a8)
*_i64(a,uint32(E))=a9
bp=base.I32_div_u_s(base.I32_wrap_i64(a7-a9*a8),int32(1000))
*_i64(a,uint32(E)+8)=base.I64_extend_i32_u(bp)
goto r
s:h=0
goto t
u: *_i64(a,uint32(l0)+472)=0
if l0==0{goto Q
}
bs= *_i32(a,uint32(l0)+36)
ap=bs
R:if ap==0{f=c
goto b
}
cd= *_i64(a,uint32(b)+384)
G=h+120
aq=c
t=c
S:X= *_i64(a,uint32(G))
if X<=cd{goto T
}
ba= *_i64(a,uint32(l0)+472)
if base.B2i32(ba!=0)&base.B2i32(ba<=X)!=0{u=t
goto h
}
*_i64(a,uint32(l0)+472)=X
u=t
h:ar=aq+1
if l0==0{goto U
}
bt= *_i32(a,uint32(l0)+36)
as=bt
V:if uint32(ar)<uint32(as){G=G+16800
aq=ar
t=u
goto S
}
o=u
goto x
Q:ap=0
goto R
T:u=t+1
goto h
U:as=0
goto V
v:at=0
goto w
f:if l0==0{goto W
}
bB= *_i32(a,uint32(l0)+36)
ax=bB
X:if ax==0{A=float32(0)
goto c
}
ce= *_i64(a,uint32(b)+384)
v=h+120
ay=0
Y=0
Y:if F!=0{goto Z
}
aa:cg=int64(*_u32(a,uint32(v-56)))
Z=Y+cg
ab:az=ay+1
if l0==0{goto ac
}
bC= *_i32(a,uint32(l0)+36)
aA=bC
ad:if uint32(az)<uint32(aA){v=v+16800
ay=az
Y=Z
goto Y
}
A=base.F32_convert_i64_u(Z)
goto c
y:H=160
goto z
A:bw= *_i32(a,uint32(l0)+480)
av=H*(o+10)
bx= *_i32(a,uint32(l0)+508)
by= *_i32(a,uint32(l0)+504)
aw=m.T0[by].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,bw,av<<3,bx)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if aw==0{goto ae
}
*_i32(a,uint32(l0)+460)=av
*_i32(a,uint32(l0)+480)=aw
bA=int32(*_u8(a,uint32(l0)+456))
if bA!=0{goto f
}
A=float32(0)
goto c
ae:f=17
goto b
W:ax=0
goto X
Z:cf= *_i64(a,uint32(v))
if ce<cf{Z=Y
goto ab
}
goto aa
ac:aA=0
goto ad
B:aB=0
goto C
D:aC=l0+8
ch= *_i64(a,uint32(b)+384)
aD=0
j=aD
d=aD
I=1
J=100
K=c
af:if F!=0{goto ag
}
ah:bE=int32(*_u8(a,uint32(l0)+456))
if bE==1{goto ai
}
e=I
k=J
aj:aE=base.I32_div_u_s(k,e)
bG= *_i32(a,uint32(l0)+4)
if bG!=4{goto ak
}
if uint32(k)<uint32(e){y=j
goto d
}
aO=h+d*16800
q=j
P=0
al:aP=b+48
aQ=322
base.MemoryFill(m,aP,int32(0),aQ)
bT=int32(*_u16(a,uint32(aO)+16))
*_i32(a,uint32(b)+8)=P
*_i32(a,uint32(b)+4)=bT
*_i32(a,uint32(b))=aO+16540
Q=Fn37958(m,aP,aQ,8444800,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if 322<=uint32(Q){goto am
}
bX=int32(*_u8(a,uint32(l0)+456))
if bX==1{goto an
}
b0=Fn36567(m,aC,b+48,Q)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(l0)+480)
aV=b2+q<<3
*_i32(a,uint32(aV)+4)=b0
*_i32(a,uint32(aV))=d
T=q+1
ao:aW=P+1
if uint32(aW)<uint32(aE){q=T
P=aW
goto al
}
y=T
d:aX=y
aY=e
aZ=k
U=k+K
ap:a0=d+1
if l0==0{goto aq
}
b3= *_i32(a,uint32(l0)+36)
a1=b3
ar:if uint32(a0)<uint32(a1){j=aX
d=a0
I=aY
J=aZ
K=U
goto af
}
V=U
goto E
ag:ci= *_i64(a,uint32(h+d*16800)+120)
if ch<ci{aX=j
aY=I
aZ=J
U=K
goto ap
}
goto ah
ai:bF= *_i32(a,uint32(h+d*16800)+64)
e=4
k=base.I32_trunc_sat_f32_u(base.F32_mul(base.F32_floor(base.F32_add(base.F32_mul(base.F32_mul(base.F32_mul(base.F32_div(base.F32_convert_i32_u(bF),A),float32(160)),float32(0.25)),base.F32_convert_i32_u(o)),float32(1e-10))),float32(4)))
goto aj
ak:if uint32(k)<uint32(e){y=j
goto d
}
aF=h+d*16800
aG=aF+16540
p=j
w=1
as:base.MemoryFill(m,b+48,int32(0),int32(321))
aH=int32(*_u16(a,uint32(aF)+16))
if aH==11211{goto at
}
*_i32(a,uint32(b)+36)=aH
*_i32(a,uint32(b)+32)=aG
*_i32(a,uint32(b)+40)=w-1
bJ=Fn37958(m,b+48,321,8444801,b+32)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
x=bJ
au:if 321<=uint32(x){goto av
}
bN=int32(*_u8(a,uint32(l0)+456))
if bN==1{goto aw
}
bQ=Fn36567(m,aC,b+48,x)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l0)+480)
aM=bS+p<<3
*_i32(a,uint32(aM)+4)=bQ
*_i32(a,uint32(aM))=d
O=p+1
ax:aN=w+1
if uint32(aN)<=uint32(aE){p=O
w=aN
goto as
}
y=O
goto d
at: *_i32(a,uint32(b)+16)=aG
*_i32(a,uint32(b)+20)=w-1
bH=Fn37958(m,b+48,321,8444818,b+16)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
x=bH
goto au
av:bL=Fn36456(m,l0,17,9386732,9550818,28)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
f=bL
goto b
aw:L=p<<3
N=b+400
aI=e
ay:Fn36575(m,b+48,x,b+400)
a=m.M
bO= *_i32(a,uint32(N))
bP= *_i32(a,uint32(l0)+480)
aJ=bP+L
*_i32(a,uint32(aJ))=d
aK=4
*_i32(a,uint32(aJ+aK))=bO
aL=aI-1
if aL!=0{L=L+8
N=N+aK
aI=aL
goto ay
}
O=p+e
goto ax
am:bV=Fn36456(m,l0,17,9373542,9546785,27)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
f=bV
goto b
an:R=q<<3
S=b+400
aR=e
az:Fn36575(m,b+48,Q,b+400)
a=m.M
bY= *_i32(a,uint32(S))
bZ= *_i32(a,uint32(l0)+480)
aS=bZ+R
*_i32(a,uint32(aS))=d
aT=4
*_i32(a,uint32(aS+aT))=bY
aU=aR-1
if aU!=0{R=R+8
S=S+aT
aR=aU
goto az
}
T=q+e
goto ao
aq:a1=0
goto ar
goto F
}
func Fn37334(m*base.Module,l0 int32)int32{a:=m.M
var aw,bf,b,x,d,ax,bg,bh,ay,az,aA,W,X,y,bi,n int32
var Y,bj,aB,aC,z,A,Z,aD,bk,aE,o,aa,aF,aG,bl,e int32
var ab,aH,bm,B,C,D,E,ac,aI,bn,aJ,p,ad,aK,aL,bo int32
var f,ae,bp,F,G,H,af,aM,bq,aN,q,ag,aO,aP,br,g int32
var ah,bs,h,I,bt,r,aQ,s,aR,bu,ai,aS,J,K,aj,aT int32
var bv,aU,t,ak,aV,aW,bw,i,al,aX,bx,L,j,aY,N,O int32
var am,aZ,by,a0,u,an,a1,a2,bz,k,ao,a3,bA,P,Q,a4 int32
var R,S,ap,a5,bB,a6,v,aq,a7,a8,bC,c,ar,bD,a9,w int32
var T,as,ba,bE,at,bF,bb,au,av,bG,U,bH,bI,bJ,bc int32
var l,bd,V,be float64
aw=0
bf=m.G0
b=bf-144
m.G0=b
x= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+4)
l= *_f64(a,uint32(l0)+8)
if base.F64_ne(l,float64(0))!=0{goto c
}
if d!=0{goto c
}
ax=0
if x!=0{W=ax
X=ax
y=aw
V=l
goto a
}
bg=Fn15578(m,9320172)
a=m.M
bh=m.ExcPending
if bh!=0{goto d
}
bc=bg
k:m.G0=b+144
return bc
a: *_u8(a,uint32(b))=uint8(W)
if x<0{goto l
}
n=x
Y=int32(uint32(X)>>31)
m:bj=80
*_u8(a,uint32(b|Y))=uint8(bj)
aB=Y+1
if uint32(n)<12{B=aB
C=n
goto e
}
aC=base.I32_div_u_s(n,int32(12))
z=aC
A=aw
n:Z=10
aD=base.I32_div_u_s(z,Z)
bk=z-aD*Z|48
*_u8(a,uint32(b+112+A))=uint8(bk)
aE=A+1
if uint32(z)<uint32(Z){goto o
}
if uint32(A)<19{z=aD
A=aE
goto n
}
o:o=aB
aa=aE
p:if o<=98{goto q
}
e=o
ab=aa
r:if 0<ab{o=e
aa=ab
goto p
}
aH=aC*-12+n
if 98<uint32(e){B=e
C=aH
goto e
}
bm=89
*_u8(a,uint32(e+b))=uint8(bm)
B=e+1
C=aH
e:if C==0{F=B
goto f
}
D=C
E=0
s:ac=10
aI=base.I32_div_s(D,ac)
bn=D-aI*ac+48
*_u8(a,uint32(b+112+E))=uint8(bn)
aJ=E+1
if 4294967276<uint32(D-ac){goto t
}
if uint32(E)<19{D=aI
E=aJ
goto s
}
t:p=B
ad=aJ
u:if p<=98{goto v
}
f=p
ae=ad
w:if 0<ae{p=f
ad=ae
goto u
}
if 98<uint32(f){F=f
goto f
}
bp=77
*_u8(a,uint32(f+b))=uint8(bp)
F=f+1
f:if y==0{h=F
goto g
}
G=0
H=y
x:af=10
aM=base.I32_div_s(H,af)
bq=H-aM*af+48
*_u8(a,uint32(b+112+G))=uint8(bq)
aN=G+1
if 4294967276<uint32(H-af){goto y
}
if uint32(G)<19{G=aN
H=aM
goto x
}
y:q=F
ag=aN
z:if q<=98{goto A
}
g=q
ah=ag
B:if 0<ah{q=g
ag=ah
goto z
}
if 98<uint32(g){h=g
goto g
}
bs=68
*_u8(a,uint32(g+b))=uint8(bs)
h=g+1
g:be=base.F64_floor(V)
I=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_mul(base.F64_sub(V,be),float64(1e+09)),float64(0.5))))
bt=base.B2i32(999999999<I)
if 999999999<I{goto C
}
r=I
D:aQ=h+b
s=bt+base.I32_trunc_sat_f64_s(be)
aR=0
if base.B2i32(s<=aR)&base.B2i32(r<=aR)!=0{U=aQ
goto b
}
if h<=98{goto E
}
ai=h
F:if s<3600{L=ai
j=s
goto h
}
aS=base.I32_div_u_s(s,int32(3600))
J=0
K=aS
G:aj=10
aT=base.I32_div_u_s(K,aj)
bv=K-aT*aj|48
*_u8(a,uint32(b+112+J))=uint8(bv)
aU=J+1
if uint32(K)<uint32(aj){goto H
}
if uint32(J)<19{J=aU
K=aT
goto G
}
H:t=ai
ak=aU
I:if t<=98{goto J
}
i=t
al=ak
K:if 0<al{t=i
ak=al
goto I
}
aX=aS*-3600+s
if 98<uint32(i){L=i
j=aX
goto h
}
bx=72
*_u8(a,uint32(i+b))=uint8(bx)
L=i+1
j=aX
h:if j<60{P=L
Q=j
goto i
}
aY=base.I32_div_u_s(j,int32(60))
N=0
O=aY
L:am=10
aZ=base.I32_div_u_s(O,am)
by=O-aZ*am|48
*_u8(a,uint32(b+112+N))=uint8(by)
a0=N+1
if uint32(O)<uint32(am){goto M
}
if uint32(N)<19{N=a0
O=aZ
goto L
}
M:u=L
an=a0
N:if u<=98{goto O
}
k=u
ao=an
P:if 0<ao{u=k
an=ao
goto N
}
a3=aY*-60+j
if 98<uint32(k){P=k
Q=a3
goto i
}
bA=77
*_u8(a,uint32(k+b))=uint8(bA)
P=k+1
Q=a3
i:a4=0
if a4<Q{goto j
}
if 0<r{goto j
}
U=P+b
b:bH=0
*_u8(a,uint32(U))=uint8(bH)
bI=Fn15578(m,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto d
}
bc=bI
goto k
c:ay=0
if ay<=d{goto Q
}
az=base.F64_ne(l,float64(0))
if az!=0{goto R
}
bd=l
S:if az!=0{goto T
}
aA=0
U:W=45
X=d
y=aA-d
V=bd
goto a
d:return 0
Q:W=ay
X=d
y=d
V=l
goto a
R:bd=base.F64_sub(float64(86400),l)
goto S
T:aA= -1
goto U
l:bi=45
*_u8(a,uint32(b))=uint8(bi)
n=0-x
Y=1
goto m
q:aF=1
aG=aa-aF
bl=int32(*_u8(a,uint32(aG+(b+112))))
*_u8(a,uint32(o+b))=uint8(bl)
e=o+aF
ab=aG
goto r
v:aK=1
aL=ad-aK
bo=int32(*_u8(a,uint32(aL+(b+112))))
*_u8(a,uint32(p+b))=uint8(bo)
f=p+aK
ae=aL
goto w
A:aO=1
aP=ag-aO
br=int32(*_u8(a,uint32(aP+(b+112))))
*_u8(a,uint32(q+b))=uint8(br)
g=q+aO
ah=aP
goto B
C:r=I-1000000000
goto D
E:bu=84
*_u8(a,uint32(aQ))=uint8(bu)
ai=h+1
goto F
J:aV=1
aW=ak-aV
bw=int32(*_u8(a,uint32(aW+(b+112))))
*_u8(a,uint32(t+b))=uint8(bw)
i=t+aV
al=aW
goto K
O:a1=1
a2=an-a1
bz=int32(*_u8(a,uint32(a2+(b+112))))
*_u8(a,uint32(u+b))=uint8(bz)
k=u+a1
ao=a2
goto P
j:R=Q
S=a4
V:ap=10
a5=base.I32_div_s(R,ap)
bB=R-a5*ap+48
*_u8(a,uint32(b+112+S))=uint8(bB)
a6=S+1
if 4294967276<uint32(R-ap){goto W
}
if uint32(S)<19{R=a5
S=a6
goto V
}
W:v=P
aq=a6
X:if v<=98{goto Y
}
c=v
ar=aq
Z:if 0<ar{v=c
aq=ar
goto X
}
if 0<r{goto aa
}
au=c
ab:av=au+b
if 98<au{U=av
goto b
}
bG=83
*_u8(a,uint32(av))=uint8(bG)
U=av+1
goto b
Y:a7=1
a8=aq-a7
bC=int32(*_u8(a,uint32(a8+(b+112))))
*_u8(a,uint32(v+b))=uint8(bC)
c=v+a7
ar=a8
goto Z
aa:if uint32(c)<=98{goto ac
}
a9=c
ad:w=a9
T=100000000
as=r
ae:ba=base.I32_div_s(as,T)
if w<=98{goto af
}
at=w
ag:bF=base.I32_div_s(T,int32(10))
bb=as-T*ba
if 0<bb{w=at
T=bF
as=bb
goto ae
}
au=at
goto ab
ac:bD=46
*_u8(a,uint32(c+b))=uint8(bD)
a9=c+1
goto ad
af:bE=ba+48
*_u8(a,uint32(w+b))=uint8(bE)
at=w+1
goto ag
}
func Fn37977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int64{a:=m.M
var ae,aU,l,E,aV,aW,aX,aY,n,F,G,aZ,a0,a1,a2,o int32
var g,H,a3,a4,a5,a6,s,I,a7,a8,a9,ba,J,af,bb,ag int32
var bc,bd,be,K,bf,bg,bh,bi,bj,L,N,O,ah,ai,P,bk int32
var bl,bm,bn,aj,Q,R,S,T,bo,bp,bq,br,t,U,b,h int32
var ak,al,am,an,ao,V,bs,bt,bu,bv,u,ap,aq,v,bw,ar int32
var W,bx,by,bz,bA,w,as,at,au,X,bB,bC,bD,bE,x,Y int32
var y,bF,av,aw,Z,bG,bH,bI,bJ,p,ax,c,d,bK,aa,bL int32
var bM,bN,bO,ay,bP,az,q,bQ int32
var ab,z,bR,aA,bS,ac,aB,aC,r,aD,aE,A,aF,aG,aH,B int64
var aI,C,ad,aJ,aK,i,aL,j,aM,aN,D,aO,aP,aQ,aR,aS int64
var bT,e,k,bU,aT,f int64
ae=0
ab=0
aU=m.G0
l=aU-16
m.G0=l
if 36<uint32(l1){goto e
}
if l1==1{goto e
}
f:E= *_i32(a,uint32(l0)+4)
aV= *_i32(a,uint32(l0)+92)
if E!=aV{goto m
}
aX=Fn37976(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
n=aX
n:if uint32(n-9)<5{goto f
}
switch n-32{case 0:goto f
default:case 11,13:goto o
}
o=n
g=ae
g:if base.B2i32(l1!=0)&base.B2i32(l1!=16)!=0{goto h
}
if o!=48{goto h
}
H= *_i32(a,uint32(l0)+4)
a3= *_i32(a,uint32(l0)+92)
if H!=a3{goto p
}
a5=Fn37976(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
s=a5
q:if s&-33==88{goto r
}
if l1!=0{L=l1
N=s
goto i
}
b=8
h=s
j:if b&(b-1)!=0{goto s
}
al=int32(*_u8(a,uint32(h)+uint32(_consts[163])))
if uint32(b)<=uint32(al){goto t
}
am=int32(*_i8(a,uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[164])))
an=al
ao=ae
u:V= *_i32(a,uint32(l0)+4)
bs= *_i32(a,uint32(l0)+92)
if V!=bs{goto v
}
bu=Fn37976(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
u=bu
w:ap=ao<<(uint(am)%32)
aq=int32(int64(an)|int64(ap))
v=int32(*_u8(a,uint32(u)+uint32(_consts[163])))
bw=base.B2i32(uint32(b)<=uint32(v))
if base.B2i32(bw==0)&base.B2i32(uint32(ap)<134217728)!=0{an=v
ao=aq
goto u
}
A=base.I64_extend_i32_u(aq)
if uint32(b)<=uint32(v){c=b
d=u
e=A
goto b
}
aF=base.I64_extend_i32_u(am)
aG=int64(base.Ui64(int64(-1))>>(uint(aF)%64))
if uint64(aG)<uint64(A){c=b
d=u
e=A
goto b
}
ar=v
aH=A
x:W= *_i32(a,uint32(l0)+4)
bx= *_i32(a,uint32(l0)+92)
if W!=bx{goto y
}
bz=Fn37976(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
w=bz
z:B=aH<<(uint(aF)%64)|base.I64_extend_i32_u(ar)&255
as=int32(*_u8(a,uint32(w)+uint32(_consts[163])))
if uint32(b)<=uint32(as){c=b
d=w
e=B
goto b
}
if uint64(B)<=uint64(aG){ar=as
aH=B
goto x
}
c=b
d=w
e=B
b:bK=int32(*_u8(a,uint32(d)+uint32(_consts[163])))
if uint32(c)<=uint32(bK){k=e
q=g
goto d
}
A:aa= *_i32(a,uint32(l0)+4)
bL= *_i32(a,uint32(l0)+92)
if aa!=bL{goto B
}
bN=Fn37976(m,l0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ay=bN
C:bP=int32(*_u8(a,uint32(ay)+uint32(_consts[163])))
if uint32(bP)<uint32(c){goto A
}
*(*int32)(unsafe.Add(a,_consts[165]))=68
if l3&1==0{goto D
}
az=0
E:k=l3
q=az
d:bU= *_i64(a,uint32(l0)+96)
if 0<=bU{goto F
}
G:if uint64(k)<uint64(l3){goto k
}
if q!=0{goto l
}
if base.I32_wrap_i64(l3)&1!=0{goto l
}
*(*int32)(unsafe.Add(a,_consts[165]))=68
f=l3-1
c:m.G0=l+16
return f
e: *(*int32)(unsafe.Add(a,_consts[165]))=28
f=0
goto c
o:if n==45{goto H
}
F=0
I:G= *_i32(a,uint32(l0)+4)
aZ= *_i32(a,uint32(l0)+92)
if G!=aZ{goto J
}
a1=Fn37976(m,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
o=a1
g=F
goto g
m: *_i32(a,uint32(l0)+4)=E+1
aW=int32(*_u8(a,uint32(E)))
n=aW
goto n
a:return 0
H:F= -1
goto I
J: *_i32(a,uint32(l0)+4)=G+1
a0=int32(*_u8(a,uint32(G)))
o=a0
g=F
goto g
i:if L!=10{b=L
h=N
goto j
}
O=N-48
if uint32(O)<=9{goto K
}
S=O
ac=ab
L:if 9<uint32(S){k=ac
q=g
goto d
}
aB=ac*10
aC=base.I64_extend_i32_u(S)
M:T= *_i32(a,uint32(l0)+4)
bo= *_i32(a,uint32(l0)+92)
if T!=bo{goto N
}
bq=Fn37976(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
t=bq
O:U=t-48
r=aB+aC
if base.B2i32(uint32(U)<=9)&base.B2i32(uint64(r)<1844674407370955162)==0{goto P
}
aD=r*10
aE=base.I64_extend_i32_u(U)
if uint64(aD)<=uint64(aE^-1){aB=aD
aC=aE
goto M
}
c=10
d=t
e=r
goto b
h:if l1!=0{goto Q
}
K=10
R:bf=int32(*_u8(a,uint32(o)+uint32(_consts[163])))
if uint32(bf)<uint32(K){L=K
N=o
goto i
}
aA=0
bS= *_i64(a,uint32(l0)+96)
if aA<=bS{goto S
}
T: *_i64(a,uint32(l0)+96)=0
bh= *_i32(a,uint32(l0)+40)
bi= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(bh-bi)
bj= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=bj
*(*int32)(unsafe.Add(a,_consts[165]))=28
f=aA
goto c
p: *_i32(a,uint32(l0)+4)=H+1
a4=int32(*_u8(a,uint32(H)))
s=a4
goto q
r:I= *_i32(a,uint32(l0)+4)
a7= *_i32(a,uint32(l0)+92)
if I!=a7{goto U
}
a9=Fn37976(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
J=a9
V:af=16
bb=int32(*_u8(a,uint32(J)+uint32(_consts[163])))
if uint32(bb)<uint32(af){b=af
h=J
goto j
}
z=0
bR= *_i64(a,uint32(l0)+96)
if z<=bR{goto W
}
if l2!=0{f=z
goto c
}
X: *_i64(a,uint32(l0)+96)=0
bc= *_i32(a,uint32(l0)+40)
bd= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(bc-bd)
be= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=be
f=z
goto c
U: *_i32(a,uint32(l0)+4)=I+1
a8=int32(*_u8(a,uint32(I)))
J=a8
goto V
W:ag= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ag-1
if l2==0{goto X
}
*_i32(a,uint32(l0)+4)=ag-2
f=z
goto c
Q:K=l1
goto R
S:bg= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bg-1
goto T
K:ah=O
ai=0
Y:P= *_i32(a,uint32(l0)+4)
bk= *_i32(a,uint32(l0)+92)
if P!=bk{goto Z
}
bm=Fn37976(m,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aj=bm
aa:Q=ai*10+ah
R=aj-48
if base.B2i32(uint32(Q)<429496729)&base.B2i32(uint32(R)<=9)!=0{ah=R
ai=Q
goto Y
}
S=R
ac=base.I64_extend_i32_u(Q)
goto L
Z: *_i32(a,uint32(l0)+4)=P+1
bl=int32(*_u8(a,uint32(P)))
aj=bl
goto aa
N: *_i32(a,uint32(l0)+4)=T+1
bp=int32(*_u8(a,uint32(T)))
t=bp
goto O
P:if 9<uint32(U){k=r
q=g
goto d
}
c=10
d=t
e=r
goto b
ab:at=0
au=ak
ac:X= *_i32(a,uint32(l0)+4)
bB= *_i32(a,uint32(l0)+92)
if X!=bB{goto ad
}
bD=Fn37976(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
x=bD
ae:Y=au+b*at
y=int32(*_u8(a,uint32(x)+uint32(_consts[163])))
bF=base.B2i32(uint32(b)<=uint32(y))
if base.B2i32(bF==0)&base.B2i32(uint32(Y)<119304647)!=0{at=Y
au=y
goto ac
}
aI=base.I64_extend_i32_u(Y)
if uint32(b)<=uint32(y){c=b
d=x
e=aI
goto b
}
C=base.I64_extend_i32_u(b)
av=x
ad=aI
aw=y
af:aJ=ad*C
aK=base.I64_extend_i32_u(aw)&255
if uint64(aK^-1)<uint64(aJ){c=b
d=av
e=ad
goto b
}
Z= *_i32(a,uint32(l0)+4)
bG= *_i32(a,uint32(l0)+92)
if Z!=bG{goto ag
}
bI=Fn37976(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
p=bI
ah:i=aJ+aK
ax=int32(*_u8(a,uint32(p)+uint32(_consts[163])))
if uint32(b)<=uint32(ax){c=b
d=p
e=i
goto b
}
aL=0
j=32
aM=int64(uint64(i)>>(uint(j)%64))
aN=int64(uint64(C)>>(uint(j)%64))
D=4294967295
aO=i&D
aP=C&D
aQ=aO*aP
aR=int64(uint64(aQ)>>(uint(j)%64))+aO*aN
aS=aP*aM+aR&D
*_i64(a,uint32(l)+8)=C*aL+aL*i+aM*aN+int64(uint64(aR)>>(uint(j)%64))+int64(uint64(aS)>>(uint(j)%64))
*_i64(a,uint32(l))=aQ&D|aS<<(uint(j)%64)
bT= *_i64(a,uint32(l)+8)
if bT==0{av=p
ad=i
aw=ax
goto af
}
c=b
d=p
e=i
goto b
s:ak=int32(*_u8(a,uint32(h)+uint32(_consts[163])))
if uint32(ak)<uint32(b){goto ab
}
c=b
d=h
e=ab
goto b
t:c=b
d=h
e=ab
goto b
v: *_i32(a,uint32(l0)+4)=V+1
bt=int32(*_u8(a,uint32(V)))
u=bt
goto w
y: *_i32(a,uint32(l0)+4)=W+1
by=int32(*_u8(a,uint32(W)))
w=by
goto z
ad: *_i32(a,uint32(l0)+4)=X+1
bC=int32(*_u8(a,uint32(X)))
x=bC
goto ae
ag: *_i32(a,uint32(l0)+4)=Z+1
bH=int32(*_u8(a,uint32(Z)))
p=bH
goto ah
B: *_i32(a,uint32(l0)+4)=aa+1
bM=int32(*_u8(a,uint32(aa)))
ay=bM
goto C
D:az=g
goto E
F:bQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bQ-1
goto G
k:aT=base.I64_extend_i32_s(q)
f=k^aT-aT
goto c
l:if uint64(k)<=uint64(l3){goto k
}
*(*int32)(unsafe.Add(a,_consts[165]))=68
f=l3
goto c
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
