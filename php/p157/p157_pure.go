//go:build !arm64 && !amd64

package p157
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p156"
"unsafe"
)
func Fn512(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,ao,b,B,ap,i,aq,d,C,x,c,j,ar,D,as,y int32
var z,E,F,G,k,H,l,I,at,au,J,av,K,aw,L,ax int32
var ay,az,N,n,h,o,aA,O,aB,aC,P,aD,p,Q,aE,aF int32
var R,A,S,T,U,aG,aH,q,r,aI,V,aJ,aK,W,aL,aM int32
var aN,X,Y,aO,aP,aQ,s,aR,aS,aT,Z,aU,aa,ab,aV,e int32
var ac,aW,t,aX,aY,ad,aZ,a0,a1,a2,ae,a3,af,ag,a4,f int32
var ah,a5,u,a6,a7,ai,a8,a9,ba,aj,bb,ak,al,bc,g,am int32
var bd,v,be,bf,an,bg,bh,bi int32
_=a9
w=0
ao=m.G0
b=ao-4144
m.G0=b
B= *_i32(a,uint32(l0)+28)
if B&-2!=2{goto l
}
d=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto m
}
J=C
n:if J&255==6{goto o
}
K=Fn11520(m,d,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if K!=0{N=K
goto h
}
L= *(*int32)(unsafe.Add(a,_consts[0]))
if L==0{goto p
}
ay= *_i32(a,uint32(L)+4)
Fn11503(m,5,1,ay+20,0,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:m.G0=b+4144
return
l:Fn11502(m,2,3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
aq=m.ExcPending
if aq==0{goto b
}
a:return
c:o=l0- -64
aA=int32(*_u8(a,uint32(l0)+72))
if aA!=6{goto q
}
P= *_i32(a,uint32(o))
if P!=0{p=P
goto i
}
aD= *_i32(a,16)
R=0
A=aD
r:if B==2{q=1
goto e
}
S=int32(*_u8(a,uint32(l0)+88))
if S==3{q=1
goto e
}
if S!=2{goto s
}
q=0
e: *_i32(a,uint32(l1)+8)=2
r=Fn576(m,n,h)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if r==0{goto t
}
if A==0{goto u
}
W=R+20
aL=Fn37997(m,W)
a=m.M
if aL!=A{goto v
}
aM=Fn10879(m,W,b+48)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto w
}
X=2
Y=8827720
x: *_i32(a,uint32(b)+32)=Y
Fn494(m,2,X,8635152,b+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f:if h==0{goto b
}
Fn20017(m,r)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
h:n=0
h=N
goto c
m:x= *_i32(a,uint32(d))
c= *(*int32)(unsafe.Add(a,_consts[0]))
if c==0{n=x
h=w
goto c
}
j= *_i32(a,uint32(x)+16)
if j==c{n=x
h=w
goto c
}
ar=int32(*_u8(a,uint32(c)+16))
if ar&1!=0{goto y
}
G=j
z:k= *_i32(a,uint32(G)+8)
H=base.B2i32(k==c)
if k==c{l=H
goto g
}
if k!=0{G=k
goto z
}
l=H
g:I=l
A:if I!=0{goto B
}
au=int32(*_u8(a,uint32(l0)+56))
J=au
goto n
y:D= *_i32(a,uint32(j)+312)
if D==0{goto C
}
as= *_i32(a,uint32(j)+328)
y=as
z=D-1
D:E= *_i32(a,uint32(y))
F=base.B2i32(E==c)
if E==c{l=F
goto g
}
if z!=0{y=y+4
z=z-1
goto D
}
l=F
goto g
C:I=0
goto A
B:at= *_i32(a,uint32(d))
n=at
h=w
goto c
o:av= *_i32(a,uint32(d))
N=av
goto h
p:Fn11503(m,9,1,0,34,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
i:Q= *_i32(a,uint32(p)+16)
aE=Fn37997(m,p+20)
a=m.M
if Q==aE{R=p
A=Q
goto r
}
Fn11503(m,9,2,0,16,o)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
q:O=Fn11520(m,o,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if O!=0{p=O
goto i
}
Fn11503(m,9,2,0,16,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
s:T=l0+80
U=Fn11523(m,T,3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if U!=2{q=base.B2i32(U!=0)
goto e
}
Fn11503(m,9,3,0,2,T)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
t:V=0
Fn10898(m,V,2,9026987,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
j:s=Fn17250(m,b+48,8437053)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if s!=0{goto E
}
aj=Fn17917(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if aj!=0{goto F
}
G: *_i32(a,uint32(b))=b+48
Fn10898(m,0,2,8618121,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto f
u:aK=0
*_u8(a,uint32(b)+48)=uint8(aK)
goto j
w:aP=Fn10881(m,b+48)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto f
}
goto j
v:X=1
Y=8582139
goto x
E:if q!=0{goto k
}
aS=Fn19521(m,s,r)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto k
}
Z=Fn17917(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if Z==0{goto d
}
aa= *(*int32)(unsafe.Add(a,_consts[1]))
if aa==0{goto H
}
e=aa
I:ac=Z
J:aW= *_i32(a,uint32(e)+64)
t=base.I32_rem_s(aW+1,int32(16))
*_i32(a,uint32(e)+64)=t
aX= *_i32(a,uint32(e)+68)
if aX==t{goto K
}
L: *_i32(a,uint32(e+t<<2))=ac
ad=Fn17917(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ad!=0{ac=ad
goto J
}
d:a9=Fn17198(m,s)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto f
k:a0=Fn19108(m,s,r)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto M
}
*_i32(a,uint32(l1)+8)=3
goto d
H:ab=Fn11492(m,1,72)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=ab
e=ab
goto I
K:aY=base.I32_rem_s(base.I32_extend8_s(t+1),int32(16))
*_i32(a,uint32(e)+68)=aY
goto L
M: *_i32(a,uint32(b)+16)=b+48
Fn10898(m,0,2,8618069,b+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ae=Fn17917(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if ae==0{goto d
}
af= *(*int32)(unsafe.Add(a,_consts[1]))
if af==0{goto N
}
f=af
O:ah=ae
P:a5= *_i32(a,uint32(f)+64)
u=base.I32_rem_s(a5+1,int32(16))
*_i32(a,uint32(f)+64)=u
a6= *_i32(a,uint32(f)+68)
if a6==u{goto Q
}
R: *_i32(a,uint32(f+u<<2))=ah
ai=Fn17917(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if ai!=0{ah=ai
goto P
}
goto d
N:ag=Fn11492(m,1,72)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=ag
f=ag
goto O
Q:a7=base.I32_rem_s(base.I32_extend8_s(u+1),int32(16))
*_i32(a,uint32(f)+68)=a7
goto R
F:ak= *(*int32)(unsafe.Add(a,_consts[1]))
if ak==0{goto S
}
g=ak
T:am=aj
U:bd= *_i32(a,uint32(g)+64)
v=base.I32_rem_s(bd+1,int32(16))
*_i32(a,uint32(g)+64)=v
be= *_i32(a,uint32(g)+68)
if be==v{goto V
}
W: *_i32(a,uint32(g+v<<2))=am
an=Fn17917(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if an!=0{am=an
goto U
}
goto G
S:al=Fn11492(m,1,72)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=al
g=al
goto T
V:bf=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(g)+68)=bf
goto W
}
func Fn3564(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,av,q,aw,L,ax,N,ay,O,y,az,aA,P,Q,aB,R int32
var S,T,U,aC,V,z,aD,n,W,aE,e,aF,k,aG,X,o int32
var aH,aI,aJ,aK,aL,i,d,s,aM,b,f,aN,aO,Y,t,A int32
var Z,aa,ab,aP,B,h,C,ac,aQ,u,ad,D,l,aR,ae,af int32
var aS,E,v,aT,w,aU,aV,ag,r,aW,p,ah,aX,ai,g,aY int32
var F,aj,aZ,a0,a1,a2,ak,a3,a4,a5,al,am,G,a6,a7,a8 int32
var a9,an,ba,ao,bb,bc,bd,be,ap,bf,bg,bh,bi,bj,bk,bl int32
var bm,bn,bo,bp,bq,H,br,aq,bs,ar,bt,bu,bv,bw,as,bx int32
var by,bz,bA,bB,bC,bD,bE,at,c,bF,bG,bH,bI,bJ,bK,bL int32
var bM,au,j,bN int32
var I,J,K int64
_,_,_,_,_,_,_,_=a0,a3,bd,bk,bn,bv,bB,bD
x=0
av=m.G0
q=av-16
m.G0=q
Fn3096(m,x)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
L=1
ax= *_i32(a,uint32(l0)+28)
if ax!=L{goto m
}
y=l0+48
az=int32(*_u8(a,uint32(l0)+56))
if az==6{goto n
}
P=1
Q=Fn11520(m,y,P)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if Q!=0{V=Q
goto f
}
R=y
S=9
T=P
U=4
o:Fn11503(m,S,T,0,U,R)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d:m.G0=q+16
return
a:return
f:z= *_i32(a,uint32(l0)+16)
Fn3096(m,z-16)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
n= *_i32(a,uint32(z-8))
if n==0{goto p
}
e=z-12
aF= *_i32(a,uint32(e))
if aF<=0{goto q
}
r:d=0
g:if d!=0{goto s
}
t:at= *_i32(a,uint32(e))
if at<=0{goto d
}
*(*int32)(unsafe.Add(a,_consts[2]))=at
c= *_i32(a,uint32(e))
if uint32(c)<=31{goto u
}
if uint32(c+128)<=8{goto v
}
if uint32(c-65536)<=34{goto w
}
if uint32(c-65792)<=32{goto x
}
if uint32(c-66048)<=13{goto y
}
if uint32(c-66304)<=21{goto z
}
if uint32(c-66560)<=8{goto A
}
if c&-2==66816{goto B
}
au=9160398
C:j=au
b: *_i32(a,uint32(q)+4)=j
*_i32(a,uint32(q))=c
Fn10898(m,0,2,8634750,q)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto d
m:N=1
Fn11502(m,N,N)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
O=0
R=O
S=L
T=x
U=O
goto o
n:aA= *_i32(a,uint32(y))
V=aA
goto f
p:W=0
Fn13876(m,W,8664634,W)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto d
q:if n==0{goto D
}
k=3
aG= *_i32(a,uint32(n)+4)
if aG!=944111087{i=k
goto c
}
X= *_i32(a,uint32(n)+12)
if X==0{d=n
goto g
}
o= *_i32(a,uint32(X))
if o==0{i=k
goto c
}
aH= *_i32(a,uint32(o))
if aH!=944111087{i=k
goto c
}
aI=int32(*_u8(a,uint32(o)+4))
if aI!=2{i=k
goto c
}
aJ=int32(*_u8(a,uint32(o)+5))
if aJ!=0{i=k
goto c
}
aK=int32(*_u8(a,uint32(o)+6))
if aK!=0{i=k
goto c
}
aL=int32(*_u8(a,uint32(o)+7))
if aL==0{d=n
goto g
}
i=k
c: *_i32(a,uint32(e))=i
goto r
D:i=1
goto c
s:s=V+20
aM=m.G0
b=aM-304
m.G0=b
f=b+152
I=0
*_i64(a,uint32(f)+24)=I
aN=0
*_u8(a,uint32(f)+20)=uint8(aN)
*_i64(a,uint32(f)+12)=4294967321
*_i64(a,uint32(f)+32)=I
*_i64(a,uint32(f)+40)=I
*_i64(a,uint32(f)+48)=4785074604081152
*_i32(a,uint32(f)+8)=b+204
*_i32(a,uint32(f)+4)=26253776
*_i32(a,uint32(f))=26253720
aO=Fn37997(m,s)
a=m.M
Y=aO+s
t=s
A=x
E:Z=0
aa=44
ab=Fn37989(m,t,aa)
a=m.M
aP=int32(*_u8(a,uint32(ab)))
if aP==aa{goto F
}
B=Z
G:h=t
C=Z-t
H:ac=1
aQ=int32(*_u8(a,uint32(h)))
if aQ==32{h=h+ac
C=C-ac
goto H
}
if B!=0{goto I
}
u=Y
J:ad=u-1
if uint32(ad)<=uint32(h){goto h
}
D=ad
l=C+u
K:aR=int32(*_u8(a,uint32(D)))
if aR==32{goto L
}
if l<0{goto M
}
w=Fn34278(m,l+1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if w==0{r=0
goto e
}
if l!=0{goto N
}
O:aV=0
*_u8(a,uint32(w+l))=uint8(aV)
ag=w
P:r=ag
e:aW=m.G0
p=aW-288
m.G0=p
ah=Fn35718(m,r,p+160,30,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ai= *_i32(a,uint32(e))
if 0<ai{goto i
}
if ai== -127{goto Q
}
g=p+8
J=0
*_i64(a,uint32(g)+24)=J
aY=0
*_u8(a,uint32(g)+20)=uint8(aY)
*_i64(a,uint32(g)+12)=4294967321
*_i64(a,uint32(g)+32)=J
*_i64(a,uint32(g)+40)=J
*_i64(a,uint32(g)+48)=4785074604081152
*_i32(a,uint32(g)+8)=p+60
*_i32(a,uint32(g)+4)=26253776
*_i32(a,uint32(g))=26253720
if 0<ah{goto R
}
S:a3=Fn35414(m,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
i:m.G0=p+288
Fn34280(m,r)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
al= *_i32(a,uint32(e))
if 0<al{goto j
}
am=1
if al<=0{goto T
}
G=h
U:if uint32(G)<uint32(Y){t=G
A=A+am
goto E
}
j:K=0
*_i64(a,uint32(b)+24)=K
bj=0
*_u8(a,uint32(b)+20)=uint8(bj)
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=K
*_i64(a,uint32(b)+40)=K
*_i64(a,uint32(b)+48)=4785074604081152
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
bk=Fn35488(m,b,4106,0,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn35434(m,f,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn35488(m,b,4106,1,e)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn35434(m,f,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(e))
if 0<bq{goto k
}
H=Fn35418(m,f)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aq=Fn34289(m,s)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if aq!=0{goto V
}
ar=0
W:if ar==0{goto X
}
bt= *_i32(a,uint32(d)+20)
Fn34280(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(d)+20)=aq
bv=Fn35455(m,H)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
as= *_i32(a,uint32(d)+16)
if as!=0{goto Y
}
Z: *_i32(a,uint32(d)+16)=H
bA= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=bA|64
k:bB=Fn35414(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
l:bD=Fn35414(m,f)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
m.G0=b+304
goto t
aa:if A!=0{goto j
}
a6= *_i32(a,uint32(d)+20)
Fn34280(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn34289(m,9844351)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(d)+20)=a8
an=Fn34278(m,152)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if an!=0{goto ab
}
ac: *_i32(a,uint32(e))=7
goto l
F:B=ab
goto G
h:goto aa
I:u=B
goto J
L:ae=1
af=D-ae
if uint32(h)<uint32(af){D=af
l=l-ae
goto K
}
goto h
M:aS=Fn37997(m,h)
a=m.M
E=aS+1
v=Fn34278(m,E)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if v==0{r=0
goto e
}
if E==0{ag=v
goto P
}
base.MemoryCopy(m,v,h,E)
r=v
goto e
N:base.MemoryCopy(m,w,h,l)
goto O
Q: *_i32(a,uint32(e))=1
goto i
R:F=p+160
aj=ah
ad:aZ= *_i32(a,uint32(F))
a0=Fn35488(m,g,4106,aZ,e)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn35434(m,f,g)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ak=aj-1
if ak!=0{F=F+4
aj=ak
goto ad
}
goto S
T:G=u+am
goto U
ae:bd=Fn35455(m,ao)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ap= *_i32(a,uint32(d)+16)
if ap!=0{goto af
}
ag: *_i32(a,uint32(d)+16)=ao
bi= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=bi& -65
goto l
ab:ao=Fn35403(m,an,0,1114111)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(d)+20)
if bc!=0{goto ae
}
goto ac
af:bf=Fn35414(m,ap)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn33742(m,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto ag
V:ar=H
goto W
X: *_i32(a,uint32(e))=7
goto k
Y:bx=Fn35414(m,as)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn33742(m,bx)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto Z
u:bF= *_i32(a,uint32(c<<2)+uint32(_consts[3]))
j=bF
goto b
v:bG= *_i32(a,uint32(c<<2)+uint32(_consts[4]))
j=bG
goto b
w:bH= *_i32(a,uint32(c<<2)+uint32(_consts[5]))
j=bH
goto b
x:bI= *_i32(a,uint32(c<<2)+uint32(_consts[6]))
j=bI
goto b
y:bJ= *_i32(a,uint32(c<<2)+uint32(_consts[7]))
j=bJ
goto b
z:bK= *_i32(a,uint32(c<<2)+uint32(_consts[8]))
j=bK
goto b
A:bL= *_i32(a,uint32(c<<2)+uint32(_consts[9]))
j=bL
goto b
B:bM= *_i32(a,uint32(c<<2)+uint32(_consts[10]))
au=bM
goto C
}
func Fn3711(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,D,b,E,F,G,H,q,I,r,s,J,d,K,L,l int32
var N,O,e,P,Q,R,S,T,t,U,V,W,n,X,Y,f int32
var Z,aa,ab,ac,ad,u,ae,af,ag,o,v,ah,ai,aj,ak,al int32
var am,g,an,ao,ap,aq,h,ar,as,i,at,au,av,aw,w,j int32
var k,ax,x,ay,az,aA,aB,aC int32
var c,y,z,A,B,aD,aE,aF,aG,C,aH,aI int64
p=0
D=m.G0
b=D-48
m.G0=b
*_i32(a,uint32(b)+44)=p
E= *_i32(a,uint32(l0)+28)
F= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(b)+4)=F
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+12)=b+40
G=Fn11538(m,E,8391717,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto b
}
q= *_i32(a,uint32(b)+44)
if q==0{d=p
goto i
}
I= *_i32(a,uint32(q))
r= *_i32(a,uint32(I-24))
if r!=0{d=r
goto i
}
s=0
Fn13876(m,s,9048938,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:m.G0=b+48
return
a:return
i:c= *_i64(a,uint32(b)+32)
if c<=24577{goto n
}
A=c-24578
if 25<uint64(A){goto j
}
B=int64(1)<<(uint(A)%64)
if B&53455!=0{goto e
}
if B&33554992==0{goto j
}
f:ak=Fn35998(m,d,base.I32_wrap_i64(c),b+28)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto o
}
*_i32(a,uint32(l1)+8)=2
goto b
c: *_i32(a,uint32(l1)+8)=3
goto b
p:Fn13804(m,g+8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(g)+16)=4
aI=int64(*_i32(a,uint32(b)+28))
*_i64(a,uint32(g)+8)=aI
goto c
d:Fn11511(m,2,8714433,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
e: *_i32(a,uint32(b)+28)=0
ap=Fn35998(m,d,base.I32_wrap_i64(c),b+28)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h= *_i32(a,uint32(b)+28)
if ap!=0{goto k
}
if h==0{goto k
}
ar=int32(*_u8(a,uint32(h)))
if ar==0{goto l
}
as= *_i32(a,uint32(b)+40)
i= *_i32(a,uint32(as))
at= *_i32(a,uint32(i)+24)
if at==0{goto q
}
Fn11620(m,i,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
r:az= *_i32(a,uint32(b)+28)
Fn35945(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
j:if uint64(c-25344)<3{goto f
}
C=c-24843
if 1<uint64(C){goto d
}
if base.I32_wrap_i64(C)-1!=0{goto f
}
goto e
g: *_i32(a,uint32(l1)+8)=2
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
s:switch base.I32_wrap_i64(y)-3{case 0,1,2,5,6,7,8,9,10,11,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42:goto d
default:goto f
case 13,14:goto t
case 43,45,46:goto e
}
u: *_i32(a,uint32(b)+28)=0
V=Fn35998(m,d,20482,b+28)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n= *_i32(a,uint32(b)+28)
if V!=0{goto v
}
if n==0{goto h
}
Y= *_i32(a,uint32(b)+40)
f= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(f)+24)
if Z!=0{goto w
}
Fn13804(m,f+8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u= *_i32(a,uint32(b)+28)
aG= *_i64(a,uint32(u))
*_i32(a,uint32(f)+16)=4
*_i64(a,uint32(f)+8)=aG
Fn35945(m,u)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
x: *_i32(a,uint32(b)+28)=0
K=Fn35998(m,d,20485,b+28)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l= *_i32(a,uint32(b)+28)
if K!=0{goto y
}
if l==0{goto g
}
O= *_i32(a,uint32(b)+40)
e= *_i32(a,uint32(O))
P= *_i32(a,uint32(e)+24)
if P!=0{goto z
}
Fn13804(m,e+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
t= *_i32(a,uint32(b)+28)
aE= *_i64(a,uint32(t))
*_i32(a,uint32(e)+16)=4
*_i64(a,uint32(e)+8)=aE
Fn35945(m,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
n:y=c-2
if uint64(y)<=49{goto s
}
z=c-20482
if 3<uint64(z){goto d
}
switch base.I32_wrap_i64(z)-1{case 0,1:goto d
case 2:goto x
default:goto u
}
y:if l==0{goto g
}
Fn35945(m,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto g
z:aD= *_i64(a,uint32(l))
Fn11616(m,e,aD)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+28)
Fn35945(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
v:if n==0{goto h
}
Fn35945(m,n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto h
w:aF= *_i64(a,uint32(n))
Fn11616(m,f,aF)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+28)
Fn35945(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
t: *_i32(a,uint32(b)+28)=0
af=Fn35998(m,d,base.I32_wrap_i64(c),b+28)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
o= *_i32(a,uint32(b)+28)
if o!=0{goto A
}
v=1
B:if v!=0{goto C
}
ai= *_i32(a,uint32(b)+40)
Fn3712(m,d,o,ai,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
A:v=af
goto B
C:if o!=0{goto D
}
E: *_i32(a,uint32(l1)+8)=2
goto b
D:Fn35945(m,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto E
o:am= *_i32(a,uint32(b)+40)
g= *_i32(a,uint32(am))
an= *_i32(a,uint32(g)+24)
if an==0{goto p
}
aH=int64(*_i32(a,uint32(b)+28))
Fn11616(m,g,aH)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
q:Fn13804(m,i+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
w= *_i32(a,uint32(b)+28)
j=Fn37997(m,w)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
x=k+20
if j!=0{goto F
}
G:ay=0
*_u8(a,uint32(j+x))=uint8(ay)
*_i32(a,uint32(i)+16)=262
*_i32(a,uint32(i)+8)=k
goto r
m: *_i32(a,uint32(l1)+8)=2
goto b
l:Fn35945(m,h)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto m
k:if h==0{goto m
}
goto l
F:base.MemoryCopy(m,x,w,j)
goto G
}
func Fn4404(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,ai,b,A,B,aj,n,o,C,D,E,ak,F,G,H,I int32
var al,J,p,am,an,ao,K,ap,aq,ar,q,L,as,at,au,N int32
var r,O,av,P,f,aw,ax,Q,ay,s,R,t,S,T,h,az int32
var aA,aB,aC,U,aD,V,aE,W,u,i,aF,aG,aH,aI,v,aJ int32
var w,X,Y,Z,aK,c,d,aL,aM,aN,j,aO,aP,g,aQ,aa int32
var ab,ac,ad,aR,aS,x,y,aT,ae,aU,e,af,ag,k,l,aV int32
var ah,aW int32
_,_,_=aw,aA,aG
z=0
ai=m.G0
b=ai-16
m.G0=b
A= *_i32(a,uint32(l0)+28)
if 2<=uint32(A){goto g
}
n=27983460
if A==0{e=n
goto c
}
o=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==6{goto h
}
D=1
if C==D{e=n
goto c
}
E=Fn11520(m,o,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if E!=0{p=E
goto d
}
F=9
G=5
H=o
I=D
i:Fn11503(m,F,I,0,G,H)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=b+16
return
c:af= *_i32(a,uint32(e))
if af!=0{goto j
}
*_i32(a,uint32(l1)+8)=2
goto b
d:am= *_i32(a,uint32(p)+16)
if am!=1{goto k
}
ao=int32(*_u8(a,uint32(p)+20))
switch ao-67{case 0,32:goto l
default:case 4,36:e=27983464
goto c
case 6,38:goto m
case 9,41:goto n
case 13,45:goto o
case 16,48:goto p
}
Fn11511(m,1,9596465,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
h:J= *_i32(a,uint32(o))
if J==0{e=n
goto c
}
p=J
goto d
g:B=1
Fn11502(m,0,B)
a=m.M
aj=m.ExcPending
if aj==0{F=B
G=z
H=0
I=z
goto i
}
a:return
k:Fn11511(m,1,9596465,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
n:r= *(*int32)(unsafe.Add(a,_consts[12]))
if r==0{goto q
}
*_i64(a,uint32(b)+8)=0
O= *(*int32)(unsafe.Add(a,_consts[13]))
av= *_i32(a,uint32(O))
P= *_i32(a,uint32(av)+4)
f=Fn37997(m,P)
a=m.M
aw=Fn13743(m,b+8,f,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if f!=0{goto r
}
s:s= *_i32(a,uint32(b)+8)
*_i32(a,uint32(s)+16)=f
if r!=1{goto t
}
Y=f
Z=s
u:aK=0
*_u8(a,uint32(Y+Z)+20)=uint8(aK)
c= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(c)+16)
aL= *_i32(a,uint32(b)+12)
if uint32(aL)<=uint32(d){goto v
}
aM=int32(*_u8(a,uint32(c)+4))
if aM&64!=0{goto e
}
aN= *_i32(a,uint32(c))
if aN!=1{goto e
}
j=Fn11467(m,c,1,d,24)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=d
aP= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=aP& -513
x=j
f: *_i32(a,uint32(b)+12)=d
y=x
w: *_i32(a,uint32(l1))=y
aT= *_i32(a,uint32(y)+4)
if aT&64!=0{goto x
}
ae=262
y: *_i32(a,uint32(l1)+8)=ae
goto b
m:K= *(*int32)(unsafe.Add(a,_consts[12]))
ap= *(*int32)(unsafe.Add(a,_consts[13]))
aq=Fn13254(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aq
if K==0{goto b
}
q=ap
L=K
z:as= *_i32(a,uint32(q))
at= *_i32(a,uint32(as)+4)
Fn11571(m,l1,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
N=L-1
if N!=0{q=q+4
L=N
goto z
}
goto b
p:e=27983476
goto c
l:e=27983472
goto c
o:e=27983468
goto c
q: *_i32(a,uint32(l1)+8)=2
goto b
r:Q= *_i32(a,uint32(b)+8)
ay= *_i32(a,uint32(Q)+16)
base.MemoryCopy(m,Q+ay+20,P,f)
goto s
t:R=f
t=O+4
S=s
T=r-1
A:h=R+1
az= *_i32(a,uint32(b)+12)
if uint32(az)<=uint32(h){goto B
}
U=S
C:aD=44
*_u8(a,uint32(h+U+19))=uint8(aD)
V= *_i32(a,uint32(b)+8)
*_i32(a,uint32(V)+16)=h
aE= *_i32(a,uint32(t))
W= *_i32(a,uint32(aE)+4)
u=Fn37997(m,W)
a=m.M
i=h+u
aF= *_i32(a,uint32(b)+12)
if uint32(aF)<=uint32(i){goto D
}
v=V
E:if u!=0{goto F
}
G:w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(w)+16)=i
X=T-1
if X!=0{R=i
t=t+4
S=w
T=X
goto A
}
Y=i
Z=w
goto u
B:aA=Fn13743(m,b+8,h,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+8)
U=aC
goto C
D:aG=Fn13743(m,b+8,i,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b)+8)
v=aI
goto E
F:aJ= *_i32(a,uint32(v)+16)
base.MemoryCopy(m,v+aJ+20,W,u)
goto G
v:y=c
goto w
e:g=Fn11462(m,(d+28)&-8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(g)+16)=d
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
aa= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(aa){goto H
}
ab=aa
I:ac=ab+1
if ac!=0{goto J
}
K:aR=int32(*_u8(a,uint32(c)+4))
if aR&64!=0{x=g
goto f
}
aS= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aS-1
x=g
goto f
H:ab=d
goto I
J:ad=20
base.MemoryCopy(m,g+ad,c+ad,ac)
goto K
x:ae=6
goto y
j:ag= *_i32(a,uint32(af)+4)
k=Fn37997(m,ag)
a=m.M
l=Fn11462(m,(k+28)&-8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
ah=l+20
if k!=0{goto L
}
M: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
aW=0
*_u8(a,uint32(k+ah))=uint8(aW)
goto b
L:base.MemoryCopy(m,ah,ag,k)
goto M
}
func Fn4435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,Y,Z,aa,b,h,o,ab,ac,i,ad,p,ae,q,r,s int32
var e,j,af,ag,f,t,u,ah,v,w,ai,aj,x,y,ak,z int32
var al,A,am,an,B,ao,ap,aq,ar,c,d,C,as,D,E,F int32
var at,au,G,H,av,I,aw,ax,J,ay,K,az,L,N,aA,aB int32
var O,aC,aD,aE,aF,P,aG,aH,n,aI,aJ,aK,aL,aM,Q,R int32
var aN,S,aO,k,aP,aQ,T,aR,U,aS,aT,aU,V,W,l int32
var aV,X int64
_,_,_,_=ap,aJ,aP,aT
g=0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
b=aa-32
m.G0=b
if l0==0{l=g
goto d
}
h= *_i32(a,uint32(l0)+4)
if h&32!=0{goto k
}
if h&64==0{goto l
}
m:ac= *_i32(a,uint32(l0)+24)
i=Fn13257(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
p= *_i32(a,uint32(l0)+20)
if p!=0{goto n
}
o:W= *_i32(a,uint32(l0)+4)
if W&64!=0{l=i
goto d
}
*_i32(a,uint32(l0)+4)=W& -97
l=i
d:m.G0=b+32
return l
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l0)+4)=h& -33
o=0
Fn10898(m,o,2,8580597,o)
a=m.M
ab=m.ExcPending
if ab==0{l=g
goto d
}
a:return 0
l: *_i32(a,uint32(l0)+4)=h|32
goto m
n:ae= *_i32(a,uint32(l0)+16)
q=base.B2i32(l3!=1)
r=g
s=p
e=ae
j=g
p:af=int32(*_u8(a,uint32(l0)+8))
if af&4!=0{goto q
}
ag= *_i32(a,uint32(e)+24)
aV= *_i64(a,uint32(e)+16)
f=ag
t=j
X=aV
u=e+32
r:ah=int32(*_u8(a,uint32(e)+8))
if ah==0{goto b
}
if f==0{goto s
}
v=f+20
w= *_i32(a,uint32(f)+16)
if q==0{goto t
}
aj=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_i32(a,uint32(b)+28)=v
*_i32(a,uint32(b)+24)=w
x=1
y=Fn4434(m,b+28,b+24,x,l2,l3,aj,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if y!=0{A=y
goto f
}
z=0
Fn10898(m,z,2,8856635,z)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:V=s-1
if V!=0{r=f
s=V
e=u
j=t
goto p
}
goto o
q:f=r
t=j+1
X=base.I64_extend_i32_u(j)
u=e+16
goto r
g:d=e
u:C=int32(*_u8(a,uint32(d)+8))
if C==10{goto v
}
switch C-1{case 0,1,2,3,4:goto w
case 5:goto x
case 6:goto y
default:}
if c==0{goto e
}
K= *_i32(a,uint32(c)+4)
if K&64!=0{goto e
}
az= *_i32(a,uint32(c))
L=az-1
*_i32(a,uint32(c))=L
if L!=0{goto e
}
if K&128!=0{goto z
}
Fn11415(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e:O=0
Fn10898(m,O,2,9029520,O)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
s:c=0
goto g
f: *_i32(a,uint32(b)+28)=0
am= *(*int32)(unsafe.Add(a,_consts[15]))
an= *(*int32)(unsafe.Add(a,_consts[16]))
B=Fn4756(m,v,w,A,l1,am,an,b+28)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=27983540
aq= *(*int32)(unsafe.Add(a,_consts[17]))
ar= *_i32(a,uint32(b)+28)
*(*int32)(unsafe.Add(a,_consts[17]))=aq+ar
if B==0{goto b
}
c=B
goto g
t:ai= *_i32(a,uint32(l2))
A=ai
goto f
v:as= *_i32(a,uint32(d))
d=as+8
goto u
c: *_i32(a,uint32(b)+16)=k
if c!=0{goto A
}
aT=Fn13297(m,i,X,b+8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
h:if c==0{goto b
}
R= *_i32(a,uint32(c)+4)
if R&64!=0{goto b
}
aN= *_i32(a,uint32(c))
S=aN-1
*_i32(a,uint32(c))=S
if S!=0{goto b
}
if R&128!=0{goto B
}
Fn11415(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
i: *_i32(a,uint32(b)+28)=0
aG= *(*int32)(unsafe.Add(a,_consts[15]))
aH= *(*int32)(unsafe.Add(a,_consts[16]))
n=Fn4756(m,E,F,P,l1,aG,aH,b+28)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=27983540
aK= *(*int32)(unsafe.Add(a,_consts[17]))
aL= *_i32(a,uint32(b)+28)
*(*int32)(unsafe.Add(a,_consts[17]))=aK+aL
if n==0{goto h
}
*_i32(a,uint32(b)+8)=n
aM=int32(*_u8(a,uint32(n)+4))
if aM&64!=0{goto C
}
Q=262
D:k=Q
goto c
w:aD= *_i32(a,uint32(d))
aE= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+12)=aE
*_i32(a,uint32(b)+8)=aD
aF= *_i32(a,uint32(d)+8)
k=aF
goto c
y:ax= *_i32(a,uint32(d))
J=Fn4435(m,ax,l1,l2,l3)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if J!=0{goto E
}
*_i32(a,uint32(b)+8)=23707240
k=7
goto c
x:D= *_i32(a,uint32(d))
E=D+20
F= *_i32(a,uint32(D)+16)
if q==0{goto F
}
au=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_i32(a,uint32(b)+28)=E
*_i32(a,uint32(b)+24)=F
G=1
H=Fn4434(m,b+28,b+24,G,l2,l3,au,G)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if H!=0{P=H
goto i
}
I=0
Fn10898(m,I,2,8856635,I)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto h
F:at= *_i32(a,uint32(l2))
P=at
goto i
E: *_i32(a,uint32(b)+8)=J
k=775
goto c
z:Fn38023(m,c)
a=m.M
N=0
Fn10898(m,N,2,9029520,N)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
C:Q=6
goto D
B:Fn38023(m,c)
a=m.M
goto b
A:aP=Fn13284(m,i,c,b+8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
T= *_i32(a,uint32(c)+4)
if T&64!=0{goto b
}
aR= *_i32(a,uint32(c))
U=aR-1
*_i32(a,uint32(c))=U
if U!=0{goto b
}
if T&128!=0{goto G
}
Fn11415(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
G:Fn38023(m,c)
a=m.M
goto b
}
func Fn4436(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,aq,b,G,ar,n,H,as,I,J,at,au,K,d,v,w int32
var av,aw,L,N,ax,x,o,y,O,P,ay,Q,R,az,p,q int32
var r,s,aA,aB,e,h,i,aC,aD,aE,aF,aG,aH,j,aI,f int32
var k,S,T,aJ,g,U,aK,c,z,V,W,aL,t,X,l,aM int32
var aN,aO,Y,aP,A,Z,aQ,B,C,D,aa,ab,ac,ad,ae,af int32
var aR,aS,ag,ah,aT,ai,aj,aU,aV,aW,aX,ak,aY,aZ,al,am int32
var E,an,ao,a0,a1,F,a2,a3,a4,a5,a6,ap,a7,a8 int32
_=a3
u=0
aq=m.G0
b=aq-16
m.G0=b
G= *_i32(a,uint32(l0)+28)
if G&-2!=2{goto n
}
n=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H!=6{goto o
}
au= *_i32(a,uint32(n))
K=au
p:d=K
v=0
q:w=l0- -64
av=int32(*_u8(a,uint32(l0)+72))
if av==6{goto r
}
L=2
N=Fn11520(m,w,L)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if N!=0{x=N
goto g
}
p=w
q=4
r=L
s=9
d:Fn11503(m,s,r,0,q,p)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=b+16
return
e:a7= *_i32(a,uint32(b)+4)
Fn11415(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
h: *_i32(a,uint32(b)+12)=0
a0= *(*int32)(unsafe.Add(a,_consts[15]))
a1= *(*int32)(unsafe.Add(a,_consts[16]))
F=Fn4756(m,al,am,an,ao,a0,a1,b+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=27983540
a4= *(*int32)(unsafe.Add(a,_consts[17]))
a5= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[17]))=a4+a5
if F!=0{goto s
}
*_i32(a,uint32(l1)+8)=2
if E==0{goto b
}
goto e
t:aY=Fn4435(m,v,A,27983448,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aY
goto b
i: *_i32(a,uint32(l1)+8)=ak
goto e
u:aV= *_i32(a,uint32(b)+4)
aW=Fn4435(m,v,i,aV,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1))=aW
ak=775
goto i
v:aS=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_i32(a,uint32(b)+12)=B
*_i32(a,uint32(b)+8)=D
ag=1
ah=Fn4434(m,b+12,b+8,ag,aa,l,aS,ag)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ah!=0{al=B
am=D
E=C
an=ah
ao=i
goto h
}
ai=2
aj=0
Fn10898(m,aj,ai,8856635,aj)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
ak=ai
goto i
j:aR= *_i32(a,uint32(ae))
al=ab
am=ac
E=ad
an=aR
ao=af
goto h
w:if d==0{goto u
}
B=d+20
C=1
D= *_i32(a,uint32(d)+16)
aa= *_i32(a,uint32(b)+4)
if l!=C{goto v
}
ab=B
ac=D
ad=C
ae=aa
af=i
goto j
k: *_i32(a,uint32(b))=1
Z=27983448
*_i32(a,uint32(b)+4)=Z
if d==0{goto t
}
aQ= *_i32(a,uint32(d)+16)
ab=d+20
ac=aQ
ad=0
ae=Z
af=A
goto j
x:Y=Fn4414(m,x,2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if Y==0{goto b
}
A=Y
goto k
c:i=Fn4414(m,x,2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if i==0{goto b
}
if h!=0{goto y
}
if e==0{A=i
goto k
}
aF= *_i32(a,uint32(e)+16)
aG=Fn4408(m,e+20,aF,b+4,b,0,3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG== -1{goto b
}
z:j= *_i32(a,uint32(b))
if 2<=uint32(j){goto A
}
l=j
B:if l!=0{goto w
}
aM= *_i32(a,uint32(b)+4)
Fn11415(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn11511(m,3,8856889,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
C:aB= *_i32(a,uint32(o))
e=aB
h=y
goto c
n:Fn11502(m,2,3)
a=m.M
ar=m.ExcPending
if ar==0{p=u
q=0
r=u
s=1
goto d
}
a:return
o:if H==7{goto D
}
I=1
J=Fn11520(m,n,I)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if J!=0{K=J
goto p
}
p=n
q=26
r=I
s=9
goto d
D:as= *_i32(a,uint32(n))
d=u
v=as
goto q
g:if G==2{goto x
}
o=l0+80
y=0
O=int32(*_u8(a,uint32(l0)+88))
if O==6{goto C
}
P=0
switch O-1{case 0:e=P
h=y
goto c
default:case 6:goto E
}
Q=3
R=Fn11520(m,o,Q)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if R!=0{e=R
h=y
goto c
}
p=o
q=27
r=Q
s=9
goto d
r:aw= *_i32(a,uint32(w))
x=aw
goto g
E:ay= *_i32(a,uint32(o))
e=P
h=ay
goto c
y:aD=Fn4407(m,h,b+4,b,3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!= -1{goto z
}
goto b
A:aI= *_i32(a,uint32(b)+4)
f=aI
k=0
S=j& -2
F:T= *_i32(a,uint32(f))
aJ= *_i32(a,uint32(T))
if aJ<=8{goto G
}
if k==0{goto H
}
*_i32(a,uint32(f-k<<2))=T
g=k
l:U= *_i32(a,uint32(f+4))
aK= *_i32(a,uint32(U))
if 9<=aK{goto I
}
c=g+1
m:z=f+8
V=S-2
if V!=0{f=z
k=c
S=V
goto F
}
if j&1==0{t=c
goto f
}
W= *_i32(a,uint32(z))
aL= *_i32(a,uint32(W))
if 9<=aL{goto J
}
t=c+1
f:X=j-t
*_i32(a,uint32(b))=X
l=X
goto B
G:g=k+1
goto l
H:g=0
goto l
I:if g!=0{*_i32(a,uint32(f-g<<2+4))=U
c=g
goto m
}
c=0
goto m
J:if c!=0{*_i32(a,uint32(z-c<<2))=W
t=c
goto f
}
t=0
goto f
s: *_i32(a,uint32(l1))=F
a6= *_i32(a,uint32(F)+4)
if a6&64!=0{goto K
}
ap=262
L: *_i32(a,uint32(l1)+8)=ap
if E!=0{goto e
}
goto b
K:ap=6
goto L
}
func Fn4568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,k,l,N,O,P,Q,R,S,t,av,aw,T,U,u,v int32
var w,V,e,j,x,b,ax,ay,az,W,aA,aB,X,y,Y,Z int32
var c,g,aC,f,d,aa,z,A,B,ab,ac,C,D,E,F,G int32
var ad,ae,H,I,aD,J,n,o,af,ag,ah,ai,aj,ak,K,aE int32
var aF,al,am,an,ao,ap,aq,ar,p,as,at,aG,L,au,h,i int32
var q,r int32
s=l1<<1
k= *_i32(a,uint32(l2)+4)
l= *_i32(a,uint32(l2))
if uint32(k-l)<uint32(s){goto j
}
u=l
v=k
k:if l1==0{q=u
r=v
goto d
}
w=l0
V=l1
e=u
j=v
l:x=V-1
b= *_i32(a,uint32(w))
if uint32(b)<=1119{goto m
}
if b==8254{goto n
}
if uint32(b+-8192)<=4351{goto o
}
if uint32(b-19968)<=20991{goto p
}
W= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(b)<uint32(W){goto f
}
aA= *(*int32)(unsafe.Add(a,_consts[19]))
if uint32(aA)<=uint32(b){goto f
}
aB=int32(*_u16(a,uint32((b-W)<<1)+uint32(_consts[20])))
c=0
g=aB
b:if b<=65292{goto q
}
switch b-65504{case 0:goto r
case 1:goto s
case 2:goto t
default:}
if b!=65293{goto u
}
f=c
d=8541
a:if f|base.B2i32(uint32(d)<32896)!=0{goto v
}
aa=0
w:if aa==0{goto x
}
if 255<uint32(d){p=d
goto g
}
*_u8(a,uint32(e))=uint8(d)
h=e+1
i=j
c:if x!=0{w=w+4
V=x
e=h
j=i
goto l
}
q=h
r=i
d: *_i32(a,uint32(l2)+4)=r
*_i32(a,uint32(l2))=q
return
j:N= *_i32(a,uint32(l2)+24)
O=1
P=k-N-20
Q=int32(uint32(P)>>(uint(O)%32))
if uint32(s)<uint32(Q){goto y
}
R=s
z:S=R+P
t=Fn11479(m,N,O,S,21)
a=m.M
av=m.ExcPending
if av!=0{goto e
}
if t==0{q=l
r=k
goto d
}
aw= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
T=20
U=t+T
u=U+(l-aw)-T
v=S+U
goto k
y:R=Q
goto z
e:return
g:as=int32(uint32(p)>>8)&255
if uint32(as)<95{goto A
}
at=177
B:aG=int32(uint32(as+511)>>1)+at
L=p&255
if p&256!=0{goto C
}
au=L+126
D: *_u8(a,uint32(e)+1)=uint8(au)
*_u8(a,uint32(e))=uint8(aG)
h=e+2
i=j
goto c
h:ap=int32(*_u16(a,uint32(ao)+2))
aq=94
ar=base.I32_div_u_s(ap,aq)
p=ar<<8+(ap-ar*aq+an)&65535
goto g
m:ax=int32(*_u16(a,uint32(b<<1)+uint32(_consts[21])))
c=0
g=ax
goto b
n:f=0
d=126
goto a
o:ay=int32(*_u16(a,uint32(b<<1)+uint32(_consts[22])))
c=0
g=ay
goto b
p:az=int32(*_u16(a,uint32(b<<1)+uint32(_consts[23])))
c=0
g=az
goto b
f:X=0
y=b-57344
if 1879<uint32(y){c=X
g=X
goto b
}
Y=94
Z=base.I32_div_u_s(y&65535,Y)
c=1
g=Z<<8|(y-Z*Y)+32545
goto b
E:f=c
d=8514
goto a
i:f=c
d=g&65535
goto a
F:if b==8741{goto E
}
goto i
G:aC=0
*_u8(a,uint32(e))=uint8(aC)
h=e+1
i=j
goto c
q:if b==0{goto G
}
if b!=165{goto F
}
f=c
d=92
goto a
t:f=c
d=8780
goto a
s:f=c
d=8562
goto a
r:f=c
d=8561
goto a
u:if b!=65340{goto i
}
f=c
d=8512
goto a
v:aa=d
goto w
x:z=84
A=0
H:B=(z+A)>>1
ab=B<<2
ac=int32(*_u16(a,uint32(ab)+uint32(_consts[24])))
if uint32(b)<uint32(ac){goto I
}
if uint32(b)<=uint32(ac){goto J
}
C=z
D=B+1
K:if D<C{z=C
A=D
goto H
}
E=388
F=0
L:G=(E+F)>>1
ad=G<<2
ae=int32(*_u16(a,uint32(ad)+uint32(_consts[25])))
if uint32(b)<uint32(ae){goto M
}
if uint32(b)<=uint32(ae){goto N
}
H=E
I=G+1
O:if I<H{E=H
F=I
goto L
}
*_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=e
Fn4757(m,b,3348,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto e
}
J=x<<1
n= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(l2))
if uint32(J)<=uint32(n-o){h=o
i=n
goto c
}
af= *_i32(a,uint32(l2)+24)
ag=1
ah=n-af-20
ai=int32(uint32(ah)>>(uint(ag)%32))
if uint32(J)<uint32(ai){goto P
}
aj=J
Q:ak=aj+ah
K=Fn11479(m,af,ag,ak,21)
a=m.M
aE=m.ExcPending
if aE!=0{goto e
}
if K==0{q=o
r=n
goto d
}
aF= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=K
al=20
am=K+al
h=am+(o-aF)-al
i=ak+am
goto c
I:C=B
D=A
goto K
J:an=11553
ao=ab+22656752
goto h
M:H=G
I=F
goto O
N:an=37665
ao=ad+22658624
goto h
P:aj=ai
goto Q
A:at=113
goto B
C:au=L-base.B2i32(uint32(L)<96)+32
goto D
}
func Fn4590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var q,i,j,F,G,H,I,J,K,r,ai,aj,L,N,s,t int32
var u,O,e,h,v,a,ak,al,am,an,k,w,x,y,z,P int32
var ao,A,B,ap,aq,ar,Q,as,at,d,au,av,C,l,n,R int32
var S,T,U,V,W,D,aw,ax,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,c,E,ah,ay,f,g,o,p int32
q=l1<<1
i= *(*int32)(unsafe.Add(b,uint32(l2)+4))
j= *(*int32)(unsafe.Add(b,uint32(l2)))
if uint32(i-j)<uint32(q){goto i
}
s=j
t=i
j:if l1==0{o=s
p=t
goto d
}
u=l0
O=l1
e=s
h=t
k:v=O-1
a= *(*int32)(unsafe.Add(b,uint32(u)))
if uint32(a)<=1105{goto l
}
if uint32(a+-8192)<=1602{goto m
}
if uint32(a-12288)<=981{goto n
}
if uint32(a-19968)<=20991{goto o
}
k=a-57344
if uint32(k)<=2148{goto p
}
if a==63733{E=255
goto g
}
if uint32(a-63744)<=302{goto q
}
if uint32(a-65072)<=31{goto r
}
if uint32(a-65104)<=31{goto s
}
if 254<uint32(a-65280){goto e
}
Q=a&255
if Q==4{goto t
}
if Q!=94{goto u
}
v:c=41387
b:if uint32(c)<129{E=c
goto g
}
if c!=255{goto w
}
E=c
g: *(*uint8)(unsafe.Add(b,uint32(e)))=uint8(E)
f=e+1
g=h
c:if v!=0{u=u+4
O=v
e=f
h=g
goto k
}
o=f
p=g
d: *(*int32)(unsafe.Add(b,uint32(l2)+4))=p
*(*int32)(unsafe.Add(b,uint32(l2)))=o
return
i:F= *(*int32)(unsafe.Add(b,uint32(l2)+24))
G=1
H=i-F-20
I=int32(uint32(H)>>(uint(G)%32))
if uint32(q)<uint32(I){goto x
}
J=q
y:K=J+H
r=Fn11479(m,F,G,K,21)
b=m.M
ai=m.ExcPending
if ai!=0{goto f
}
if r==0{o=j
p=i
goto d
}
aj= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=r
L=20
N=r+L
s=N+(j-aj)-L
t=K+N
goto j
x:J=I
goto y
f:return
w:ah=8
ay=c<<(uint(ah)%32)|int32(uint32(c&65280)>>(uint(ah)%32))
*(*uint16)(unsafe.Add(b,uint32(e)))=uint16(ay)
f=e+2
g=h
goto c
z:if uint32(a)<=58565{goto A
}
ab=a+6970
ac=65535
ad=96
ae=base.I32_div_u_s(ab&ac,ad)
af=(ab-ae*ad)&ac
if 62<uint32(af){goto B
}
ag=64
C:c=ae<<8+(ag+af)+41216
goto b
h: *(*int32)(unsafe.Add(b,uint32(l2)+4))=h
*(*int32)(unsafe.Add(b,uint32(l2)))=e
Fn4757(m,a,3358,l2)
b=m.M
av=m.ExcPending
if av!=0{goto f
}
C=v<<1
l= *(*int32)(unsafe.Add(b,uint32(l2)+4))
n= *(*int32)(unsafe.Add(b,uint32(l2)))
if uint32(C)<=uint32(l-n){f=n
g=l
goto c
}
R= *(*int32)(unsafe.Add(b,uint32(l2)+24))
S=1
T=l-R-20
U=int32(uint32(T)>>(uint(S)%32))
if uint32(C)<uint32(U){goto D
}
V=C
E:W=V+T
D=Fn11479(m,R,S,W,21)
b=m.M
aw=m.ExcPending
if aw!=0{goto f
}
if D==0{o=n
p=l
goto d
}
ax= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=D
X=20
Y=D+X
f=Y+(n-ax)-X
g=W+Y
goto c
e:if a!=0{goto h
}
au=0
*(*uint8)(unsafe.Add(b,uint32(e)))=uint8(au)
f=e+1
g=h
goto c
a:if d!=0{c=d
goto b
}
goto e
l:ak=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[26]))))
d=ak
goto a
F:at=int32(*(*uint16)(unsafe.Add(b,uint32(z)+uint32(_consts[27]))))
d=at+(a-P)
goto a
u:if uint32(a-65281)<=92{goto G
}
if 5<uint32(a-65504){goto h
}
as=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[28]))))
d=as
goto a
m:if a==8254{goto H
}
if a==8764{goto v
}
if a==8728{goto I
}
al=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[29]))))
d=al
goto a
H:c=41982
goto b
I:c=41443
goto b
n:am=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[30]))))
d=am
goto a
o:an=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[31]))))
d=an
goto a
p:if uint32(a)<59238{goto z
}
w=27
x=0
J:y=int32(uint32(w+x)>>1)
z=y*6
P=int32(*(*uint16)(unsafe.Add(b,uint32(z)+uint32(_consts[32]))))
if uint32(a)<uint32(P){goto K
}
ao=int32(*(*uint16)(unsafe.Add(b,uint32(z)+uint32(_consts[33]))))
if uint32(a&65535)<=uint32(ao){goto F
}
A=w
B=y+1
L:if uint32(B)<uint32(A){w=A
x=B
goto J
}
goto e
K:A=y
B=x
goto L
q:ap=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[34]))))
d=ap
goto a
r:aq=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[35]))))
d=aq
goto a
s:ar=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[35]))))
d=ar
goto a
t:c=41447
goto b
G:c=a-23392
goto b
D:V=U
goto E
A:Z=base.I32_div_u_s(k&65535,int32(94))
if uint32(k)<564{goto M
}
aa=242
N:c=(Z+aa)<<8|(k-Z*94+161)&65535
goto b
M:aa=170
goto N
B:ag=65
goto C
}
func Fn4604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,b,p,D,E,F,G,H,I,J,K,q,L,N int32
var O,r,P,Q,R,S,s,i,g,h,l,n,T,U,V,W int32
var j,o,e,t,u,c,X,Y,Z,aa,v,ab,ac,ad,ae,w int32
var af,ag,ah,ai,x,aj,ak,al,am,y,an,ao,ap,aq,z,ar int32
var as,at,au,d,f,k,av int32
_=V
A=m.G0
B=m.G4
if A-B<65536{goto k
}
C=m.G0
m.G0=C-32
b= *_i32(a,uint32(l1)+28)
switch b&15{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
default:}
a:f=0
e:k=f
g:av=m.G0
m.G0=av+32
return k
k:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l1)+28)=d
goto a
r:d=b+1
goto d
q:if l0&-9==66{d=0
goto d
}
if l0==73{d=32
goto d
}
*_i32(a,uint32(l1)+28)=b& -16
z= -1
ar= *_i32(a,uint32(l1)+24)
as= *_i32(a,uint32(l1)+16)
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,z,ar)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if 0<=at{goto a
}
f=z
goto e
p:if l0&-3==64{d=128
goto d
}
*_i32(a,uint32(l1)+28)=b& -16
y= -1
an= *_i32(a,uint32(l1)+24)
ao= *_i32(a,uint32(l1)+16)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,y,an)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if 0<=ap{goto a
}
f=y
goto e
o:if l0&-3==64{d=128
goto d
}
if l0==40{d=b+1
goto d
}
*_i32(a,uint32(l1)+28)=b& -16
x= -1
aj= *_i32(a,uint32(l1)+24)
ak= *_i32(a,uint32(l1)+16)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,x,aj)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if 0<=al{goto a
}
f=x
goto e
n:switch l0-36{case 0:goto r
default:case 4:goto s
}
*_i32(a,uint32(l1)+28)=b& -16
w= -1
af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,w,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if 0<=ah{goto a
}
f=w
goto e
m: *_i32(a,uint32(l1)+28)=b& -16
if uint32(l0-33)<=93{goto t
}
v= -1
ab= *_i32(a,uint32(l1)+24)
ac= *_i32(a,uint32(l1)+16)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,v,ab)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if 0<=ad{goto a
}
f=v
goto e
l:if l0==27{d=b+2
goto d
}
p=l0-33
if 62<uint32(p){goto i
}
if b!=32{goto i
}
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,l0+65344,D)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if 0<=F{goto a
}
k= -1
goto g
i:if 94<uint32(p){goto j
}
if b!=128{goto j
}
*_i32(a,uint32(l1)+32)=l0
d=129
goto d
b:return 0
j:if uint32(l0)<=127{goto u
}
q= *_i32(a,uint32(l1)+16)
if uint32(l0-161)<=62{goto v
}
r= -1
P= *_i32(a,uint32(l1)+24)
Q=m.T0[q].(func(*base.Module,int32,int32)int32)(m,r,P)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if 0<=Q{goto a
}
f=r
goto e
u:H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+16)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,l0,H)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if 0<=J{goto a
}
k= -1
goto g
v:L= *_i32(a,uint32(l1)+24)
N=m.T0[q].(func(*base.Module,int32,int32)int32)(m,l0+65216,L)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if 0<=N{goto a
}
k= -1
goto g
t:S= *_i32(a,uint32(l1)+32)
s=l0+S*94
i=s-3135
g=s-3102
if g<=170{goto w
}
if 657<uint32(g-7929){e=i
goto f
}
h=g+2035
if 8304<uint32(g){e=h
goto f
}
if h==10064{goto x
}
if uint32(g-8115)<=8{goto y
}
if h==10231{goto z
}
if h!=10288{goto A
}
l=48
n=8419
h:T= *_i32(a,uint32(l1)+24)
U= *_i32(a,uint32(l1)+16)
V=m.T0[U].(func(*base.Module,int32,int32)int32)(m,l,T)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
c=n
c:X= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(l1)+16)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,c,X)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if 0<=Z{goto a
}
k= -1
goto g
f:if uint32(e-1128)<=93{goto B
}
if 7807<uint32(e){goto C
}
t=e<<1+22573120
D:u=int32(*_u16(a,uint32(t)))
if u!=0{c=u
goto c
}
C:c= -1
goto c
w:switch i-31{case 0:c=65340
goto c
case 1:goto E
case 2:goto F
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:e=i
goto f
case 29:goto G
case 49:goto H
case 50:goto I
default:}
if i!=137{e=i
goto f
}
c=65506
goto c
I:c=65505
goto c
H:c=65504
goto c
G:c=65293
goto c
F:c=8741
goto c
E:c=65374
goto c
A:j=int32(*_u16(a,uint32(h<<1)+uint32(_consts[36])))
if 61440<uint32(j){goto J
}
if 57344<uint32(j){goto K
}
o=j
L:if o!=0{c=o
goto c
}
e=h
goto f
x:l=127471
n=127477
goto h
y:l=g-8066
n=8419
goto h
z:l=127482
n=127480
goto h
J:c=j|65536
goto c
K:o=j|983040
goto L
B:t=e<<1+22654304
goto D
s:d=b+3
goto d
}
func Fn5190(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,b,h,X,d,Y,z,Z,aa,v,i,ab,A,j,B,ac int32
var C,ad,D,ae,k,af,e,ag,E,ah,ai,w,l,aj,F,n int32
var G,ak,H,al,I,am,o,an,f,ao,J,ap,aq,x,p,ar int32
var K,q,L,as,N,at,O,au,av,r,P,c,s,aw,g,ax int32
var Q,ay,az,y,t,aA,R,u,S,aB,T,aC,U,aD,aE,V int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
W= *_i32(a,uint32(l0))
b=l2+W
*_i32(a,uint32(l0))=b
h= *_i32(a,uint32(b))
if h==0{goto b
}
if h&1!=0{goto f
}
j=h+l2
*_i32(a,uint32(b))=j
B= *_i32(a,uint32(j)+4)
ac=int32(*_u8(a,uint32(l1)+296))
if ac==0{goto g
}
*_i32(a,uint32(j)+4)=B|64
C= *_i32(a,uint32(b))
ad= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=ad& -257
h:D= *_i32(a,uint32(b))
ae= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=ae& -33
b:k= *_i32(a,uint32(b)+4)
if k==0{goto c
}
if k&1!=0{goto i
}
n=k+l2
*_i32(a,uint32(b)+4)=n
G= *_i32(a,uint32(n)+4)
ak=int32(*_u8(a,uint32(l1)+296))
if ak==0{goto j
}
*_i32(a,uint32(n)+4)=G|64
H= *_i32(a,uint32(b)+4)
al= *_i32(a,uint32(H)+4)
*_i32(a,uint32(H)+4)=al& -257
k:I= *_i32(a,uint32(b)+4)
am= *_i32(a,uint32(I)+4)
*_i32(a,uint32(I)+4)=am& -33
c:o= *_i32(a,uint32(b)+8)
if o==0{goto d
}
if o&1!=0{goto l
}
q=o+l2
*_i32(a,uint32(b)+8)=q
L= *_i32(a,uint32(q)+4)
as=int32(*_u8(a,uint32(l1)+296))
if as==0{goto m
}
*_i32(a,uint32(q)+4)=L|64
N= *_i32(a,uint32(b)+8)
at= *_i32(a,uint32(N)+4)
*_i32(a,uint32(N)+4)=at& -257
n:O= *_i32(a,uint32(b)+8)
au= *_i32(a,uint32(O)+4)
*_i32(a,uint32(O)+4)=au& -33
d:av= *_i32(a,uint32(b)+24)
if av!=0{goto o
}
p:return
q:Fn5231(m,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[37]))
Fn14365(m,aQ,-1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:Fn5231(m,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *(*int32)(unsafe.Add(a,_consts[37]))
Fn14365(m,aN,-1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:Fn5231(m,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[37]))
Fn14365(m,aK,-1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
t:Fn5231(m,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[37]))
Fn14365(m,aH,-1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:X= *(*int32)(unsafe.Add(a,_consts[38]))
d=X+h&-2
Y=int32(*_u8(a,uint32(l1)+296))
if Y!=0{goto u
}
z=Fn5233(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if d==z{goto v
}
A=z
w: *_i32(a,uint32(b))=A
goto b
u: *_i32(a,uint32(b))=d
goto b
a:return
v:aa= *_i32(a,uint32(d)+16)
v=aa+21
i=Fn5217(m,v)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if i==0{goto t
}
if v!=0{goto x
}
y: *_i64(a,uint32(i))=2018634629121
A=i
goto w
x:base.MemoryCopy(m,i,d,v)
goto y
g: *_i32(a,uint32(j)+4)=B|320
goto h
i:af= *(*int32)(unsafe.Add(a,_consts[38]))
e=af+k&-2
ag=int32(*_u8(a,uint32(l1)+296))
if ag!=0{goto z
}
E=Fn5233(m,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if e==E{goto A
}
F=E
B: *_i32(a,uint32(b)+4)=F
goto c
z: *_i32(a,uint32(b)+4)=e
goto c
A:ai= *_i32(a,uint32(e)+16)
w=ai+21
l=Fn5217(m,w)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if l==0{goto s
}
if w!=0{goto C
}
D: *_i64(a,uint32(l))=2018634629121
F=l
goto B
C:base.MemoryCopy(m,l,e,w)
goto D
j: *_i32(a,uint32(n)+4)=G|320
goto k
l:an= *(*int32)(unsafe.Add(a,_consts[38]))
f=an+o&-2
ao=int32(*_u8(a,uint32(l1)+296))
if ao!=0{goto E
}
J=Fn5233(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if f==J{goto F
}
K=J
G: *_i32(a,uint32(b)+8)=K
goto d
E: *_i32(a,uint32(b)+8)=f
goto d
F:aq= *_i32(a,uint32(f)+16)
x=aq+21
p=Fn5217(m,x)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if p==0{goto r
}
if x!=0{goto H
}
I: *_i64(a,uint32(p))=2018634629121
K=p
goto G
H:base.MemoryCopy(m,p,f,x)
goto I
m: *_i32(a,uint32(q)+4)=L|320
goto n
o:r=b+40
P=0
J:c=r-8
s= *_i32(a,uint32(c))
if s==0{goto e
}
if s&1!=0{goto K
}
u=l2+s
*_i32(a,uint32(c))=u
S= *_i32(a,uint32(u)+4)
aB=int32(*_u8(a,uint32(l1)+296))
if aB==0{goto L
}
*_i32(a,uint32(u)+4)=S|64
T= *_i32(a,uint32(c))
aC= *_i32(a,uint32(T)+4)
*_i32(a,uint32(T)+4)=aC& -257
M:U= *_i32(a,uint32(c))
aD= *_i32(a,uint32(U)+4)
*_i32(a,uint32(U)+4)=aD& -33
e:Fn5188(m,r,l1,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
V=P+1
aF= *_i32(a,uint32(b)+24)
if uint32(V)<uint32(aF){r=r+24
P=V
goto J
}
goto p
K:aw= *(*int32)(unsafe.Add(a,_consts[38]))
g=aw+s&-2
ax=int32(*_u8(a,uint32(l1)+296))
if ax!=0{goto N
}
Q=Fn5233(m,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if g==Q{goto O
}
R=Q
P: *_i32(a,uint32(c))=R
goto e
N: *_i32(a,uint32(c))=g
goto e
O:az= *_i32(a,uint32(g)+16)
y=az+21
t=Fn5217(m,y)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if t==0{goto q
}
if y!=0{goto Q
}
R: *_i64(a,uint32(t))=2018634629121
R=t
goto P
Q:base.MemoryCopy(m,t,g,y)
goto R
L: *_i32(a,uint32(u)+4)=S|320
goto M
}
func Fn5540(m*base.Module,l0 int32){a:=m.M
var W,q,d,X,w,Y,Z,aa,ab,e,ac,x,ad,ae,af,y int32
var b,ag,z,ah,ai,v,aj,ak,o,A,al,B,am,an,f,ao int32
var C,ap,aq,ar,r,as,g,at,D,au,av,aw,ax,h,ay,E int32
var az,aA,aB,s,aC,i,aD,F,aE,aF,aG,aH,j,aI,G,aJ int32
var aK,aL,t,aM,k,aN,H,aO,aP,aQ,aR,I,J,c,aS,K int32
var aT,aU,aV,p,L,aW,N,aX,aY,l,aZ,O,a0,a1,a2,u int32
var a3,n,a4,P,a5,a6,a7,a8,Q int32
var R,S,T,U,V int64
_,_=aj,aU
W= *_i32(a,uint32(l0)+28)
if W!=0{goto n
}
o:y= *_i32(a,uint32(l0)+20)
if y!=0{goto p
}
q:J= *_i32(a,uint32(l0)+24)
if J!=0{goto r
}
s:return
n:q=l0+28
d= *_i32(a,uint32(l0)+40)
if d==0{goto c
}
X= *_i32(a,uint32(d))
w=X-1
*_i32(a,uint32(d))=w
if w==0{goto t
}
Z= *_i32(a,uint32(d)+4)
if Z&-1008!=0{goto c
}
Fn13207(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:Fn11603(m,q)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e= *_i32(a,uint32(l0)+44)
if e==0{goto d
}
ac= *_i32(a,uint32(e))
x=ac-1
*_i32(a,uint32(e))=x
if x==0{goto u
}
ae= *_i32(a,uint32(e)+4)
if ae&-1008!=0{goto d
}
Fn13207(m,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d: *_i32(a,uint32(q)+16)=0
R=0
*_i64(a,uint32(q)+8)=R
*_i64(a,uint32(q))=R
goto o
t:Fn13596(m,d)
a=m.M
Y=m.ExcPending
if Y==0{goto c
}
a:return
u:Fn13596(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto d
p:b=y
v:ag= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+20)=ag
z= *_i32(a,uint32(l0))
if z!=0{goto w
}
x:o= *_i32(a,uint32(b)+8)
A= *_i32(a,uint32(o)+4)
if A&64!=0{goto e
}
al= *_i32(a,uint32(o))
B=al-1
*_i32(a,uint32(o))=B
if B!=0{goto e
}
if A&128!=0{goto y
}
Fn11415(m,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
e:an= *_i32(a,uint32(b)+12)
if an!=0{goto z
}
A:ax= *_i32(a,uint32(b)+32)
if ax!=0{goto B
}
C:aH= *_i32(a,uint32(b)+52)
if aH!=0{goto D
}
E:Fn11415(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
I= *_i32(a,uint32(l0)+20)
if I!=0{b=I
goto v
}
goto q
w:ah= *_i32(a,uint32(b)+8)
ai= *_i32(a,uint32(b)+4)
v=0
aj=Fn23090(m,z,ah+20,ai,1,b,v,v,v)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto x
y:Fn38023(m,o)
a=m.M
goto e
z:f= *_i32(a,uint32(b)+24)
if f==0{goto f
}
ao= *_i32(a,uint32(f))
C=ao-1
*_i32(a,uint32(f))=C
if C==0{goto F
}
aq= *_i32(a,uint32(f)+4)
if aq&-1008!=0{goto f
}
Fn13207(m,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f:r=b+12
Fn11603(m,r)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g= *_i32(a,uint32(b)+28)
if g==0{goto g
}
at= *_i32(a,uint32(g))
D=at-1
*_i32(a,uint32(g))=D
if D==0{goto G
}
av= *_i32(a,uint32(g)+4)
if av&-1008!=0{goto g
}
Fn13207(m,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
g: *_i32(a,uint32(r)+16)=0
S=0
*_i64(a,uint32(r)+8)=S
*_i64(a,uint32(r))=S
goto A
F:Fn13596(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto f
G:Fn13596(m,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto g
B:h= *_i32(a,uint32(b)+44)
if h==0{goto h
}
ay= *_i32(a,uint32(h))
E=ay-1
*_i32(a,uint32(h))=E
if E==0{goto H
}
aA= *_i32(a,uint32(h)+4)
if aA&-1008!=0{goto h
}
Fn13207(m,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
h:s=b+32
Fn11603(m,s)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
i= *_i32(a,uint32(b)+48)
if i==0{goto i
}
aD= *_i32(a,uint32(i))
F=aD-1
*_i32(a,uint32(i))=F
if F==0{goto I
}
aF= *_i32(a,uint32(i)+4)
if aF&-1008!=0{goto i
}
Fn13207(m,i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
i: *_i32(a,uint32(s)+16)=0
T=0
*_i64(a,uint32(s)+8)=T
*_i64(a,uint32(s))=T
goto C
H:Fn13596(m,h)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto h
I:Fn13596(m,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto i
D:j= *_i32(a,uint32(b)+64)
if j==0{goto j
}
aI= *_i32(a,uint32(j))
G=aI-1
*_i32(a,uint32(j))=G
if G==0{goto J
}
aK= *_i32(a,uint32(j)+4)
if aK&-1008!=0{goto j
}
Fn13207(m,j)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
j:t=b+52
Fn11603(m,t)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
k= *_i32(a,uint32(b)+68)
if k==0{goto k
}
aN= *_i32(a,uint32(k))
H=aN-1
*_i32(a,uint32(k))=H
if H==0{goto K
}
aP= *_i32(a,uint32(k)+4)
if aP&-1008!=0{goto k
}
Fn13207(m,k)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
k: *_i32(a,uint32(t)+16)=0
U=0
*_i64(a,uint32(t)+8)=U
*_i64(a,uint32(t))=U
goto E
J:Fn13596(m,j)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto j
K:Fn13596(m,k)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto k
r:c=J
L:aS= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+24)=aS
K= *_i32(a,uint32(l0))
if K!=0{goto M
}
N:p= *_i32(a,uint32(c)+4)
L= *_i32(a,uint32(p)+4)
if L&64!=0{goto l
}
aW= *_i32(a,uint32(p))
N=aW-1
*_i32(a,uint32(p))=N
if N!=0{goto l
}
if L&128!=0{goto O
}
Fn11415(m,p)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
l:aY= *_i32(a,uint32(c)+8)
if aY!=0{goto P
}
Q:Fn11415(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Q= *_i32(a,uint32(l0)+24)
if Q!=0{c=Q
goto L
}
goto s
M:aT= *_i32(a,uint32(c)+4)
aU=Fn23107(m,K,aT+20,c,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto N
O:Fn38023(m,p)
a=m.M
goto l
P:l= *_i32(a,uint32(c)+20)
if l==0{goto m
}
aZ= *_i32(a,uint32(l))
O=aZ-1
*_i32(a,uint32(l))=O
if O==0{goto R
}
a1= *_i32(a,uint32(l)+4)
if a1&-1008!=0{goto m
}
Fn13207(m,l)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
m:u=c+8
Fn11603(m,u)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
n= *_i32(a,uint32(c)+24)
if n==0{goto b
}
a4= *_i32(a,uint32(n))
P=a4-1
*_i32(a,uint32(n))=P
if P==0{goto S
}
a6= *_i32(a,uint32(n)+4)
if a6&-1008!=0{goto b
}
Fn13207(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b: *_i32(a,uint32(u)+16)=0
V=0
*_i64(a,uint32(u)+8)=V
*_i64(a,uint32(u))=V
goto Q
R:Fn13596(m,l)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto m
S:Fn13596(m,n)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
goto b
}
func Fn5768(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,b,ah,ai,aj,D,ak,al,c,E,am,an,ao,ap,aq,ar int32
var as,at,n,F,G,au,av,aw,ax,o,d,ay,az,p,q,r int32
var H,I,J,s,K,t,aA,u,aB,L,v,N,h,i,O,aC int32
var aD,P,w,Q,x,j,R,aE,aF,aG,aH,aI,aJ,aK,y,e int32
var f,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,S,aW,aX,aY int32
var T,aZ,a0,a1,a2,k,z,U,V,a3,a4,A,W,a5,a6,a7 int32
var a8,a9,g,B,X,Y,Z,l,ba,aa,bb,bc,bd,be,ab,ac int32
var ad,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,ae,bq,br,bs int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var af,bG,bH,C,bI int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=an,as,au,aw,aA,aJ,aU,a1,a7,bi,bu,bx,bD,bG
ag=m.G0
b=ag-96
m.G0=b
*_i32(a,uint32(b)+76)=0
ah= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+76
ai=Fn11538(m,ah,9223099,b- -64)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai== -1{goto b
}
D= *_i32(a,uint32(l0)+16)
ak= *_i32(a,uint32(D)+20)
al= *_i32(a,uint32(ak))
c=D-al
E= *_i32(a,uint32(c))
if E==0{goto n
}
ap=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if ap!=1{goto e
}
aq=int32(*_u8(a,uint32(E)+268))
if aq&128!=0{goto e
}
ar= *(*int32)(unsafe.Add(a,_consts[40]))
as=Fn11991(m,ar,0,8407940,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=b+96
return
a:return
n:am= *(*int32)(unsafe.Add(a,_consts[41]))
an=Fn11991(m,am,0,8520894,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
e: *(*int64)(unsafe.Add(a,_consts[42]))=0
*(*int32)(unsafe.Add(a,_consts[43]))=0
n= *_i32(a,uint32(c))
F=int32(*_u16(a,uint32(n)+268))
if F&128!=0{goto o
}
o= *_i32(a,uint32(n)+16)
d= *_i32(a,uint32(b)+76)
ay= *_i32(a,uint32(d)+16)
if o!=ay{goto f
}
az= *_i32(a,uint32(n)+12)
p=0
if o==p{t=p
goto g
}
q=d+20
r=az
H=o
p:I=int32(*_u8(a,uint32(q)))
J=int32(*_u8(a,uint32(r)))
if I==J{goto q
}
t=I-J
g:if t!=0{goto f
}
*_i32(a,uint32(l1)+8)=3
goto b
o:G= *(*int32)(unsafe.Add(a,_consts[40]))
if F&64!=0{goto r
}
aw=Fn11991(m,G,0,8878697,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
r:au=Fn11991(m,G,0,8878343,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
f:aA=27992576
af= *_i64(a,uint32(d)+8)
if af==0{goto s
}
C=af
t:u= *(*int32)(unsafe.Add(a,_consts[44]))
aB= *(*int32)(unsafe.Add(a,_consts[45]))
L= *_i32(a,uint32(u+(aB|base.I32_wrap_i64(C))<<2))
if L== -1{goto u
}
v=L+u
N= *_i32(a,uint32(v)+24)
if N==d{x=v
goto h
}
h=v
i=N
v:bI= *_i64(a,uint32(h)+16)
if bI!=C{goto d
}
if i==0{goto d
}
O= *_i32(a,uint32(i)+16)
aC= *_i32(a,uint32(d)+16)
if O!=aC{goto d
}
aD=Fn37983(m,i+20,d+20,O)
a=m.M
if aD==0{x=h
goto h
}
d:P= *_i32(a,uint32(h)+12)
if P== -1{goto w
}
w=P+u
Q= *_i32(a,uint32(w)+24)
if Q!=d{h=w
i=Q
goto v
}
x=w
h:j=x
i:if j!=0{goto x
}
y= *_i32(a,uint32(b)+76)
e=y+20
f= *_i32(a,uint32(y)+16)
aL=Fn37982(m,e,47,f)
a=m.M
if aL!=0{goto c
}
aM=Fn37982(m,e,92,f)
a=m.M
if aM!=0{goto c
}
aN=Fn37982(m,e,58,f)
a=m.M
if aN!=0{goto c
}
aO=Fn37982(m,e,59,f)
a=m.M
if aO!=0{goto c
}
aP=Fn37982(m,e,10,f)
a=m.M
if aP!=0{goto c
}
aQ=Fn37982(m,e,13,f)
a=m.M
if aQ==0{goto j
}
c:aR= *_i32(a,uint32(c))
aS= *_i32(a,uint32(aR))
*_i32(a,uint32(b)+32)=y
*_i32(a,uint32(b)+36)=aS
aT= *(*int32)(unsafe.Add(a,_consts[40]))
aU=Fn11991(m,aT,0,9595918,b+32)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
q:s=1
K=H-s
if K!=0{q=q+s
r=r+s
H=K
goto p
}
t=p
goto g
j:S= *_i32(a,uint32(c))
aW=int32(*_u8(a,uint32(S)+269))
if aW&1==0{k=S
goto k
}
aX=Fn5895(m,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
T= *_i32(a,uint32(c))
if aX!= -1{k=T
goto k
}
aZ= *_i32(a,uint32(T))
*_i32(a,uint32(b)+16)=aZ
a0= *(*int32)(unsafe.Add(a,_consts[46]))
a1=Fn11991(m,a0,0,8889906,b+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
s:bG=Fn13772(m,d)
a=m.M
bH= *_i64(a,uint32(d)+8)
C=bH
goto t
u:j=0
goto i
w:j=0
goto i
x:R= *_i32(a,uint32(j))
aE=Fn5905(m,R)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto j
}
aG= *_i32(a,uint32(R))
aH= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+48)=aH
*_i32(a,uint32(b)+52)=aG
aI= *(*int32)(unsafe.Add(a,_consts[46]))
aJ=Fn11991(m,aI,0,8579159,b+48)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
k:z=0
U= *_i32(a,uint32(k)+16)
if U==z{g=k
B=z
goto l
}
V=27992576
a3= *_i32(a,uint32(k)+12)
a4=Fn13251(m,V,a3,U)
a=m.M
A= *_i32(a,uint32(c))
W=0
if a4==W{g=A
B=W
goto l
}
a5= *_i32(a,uint32(A)+12)
a6= *_i32(a,uint32(A)+16)
a7=Fn13311(m,V,a5,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(c))
g=a9
B=1
l:X= *_i32(a,uint32(g)+16)
Y= *_i32(a,uint32(b)+76)
Z= *_i32(a,uint32(Y)+16)
*_i32(a,uint32(g)+16)=Z
l= *_i32(a,uint32(g)+12)
ba=int32(*_u16(a,uint32(g)+268))
aa= *_i32(a,uint32(c))
bb= *_i32(a,uint32(aa)+16)
if bb!=0{goto y
}
ab=z
ac=aa
z: *_i32(a,uint32(ac)+12)=ab
ad= *_i32(a,uint32(c))
bf=int32(*_u16(a,uint32(ad)+268))
bg=bf&65534
*_u16(a,uint32(ad)+268)=uint16(bg)
bh= *_i32(a,uint32(c))
bi=Fn5833(m,bh,b+72)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(b)+72)
if bk!=0{goto A
}
bB= *_i32(a,uint32(c))
bC= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=bB
bD=Fn13284(m,27992576,bC,b+80)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if l!=0{goto B
}
m: *_i32(a,uint32(l1)+8)=3
goto b
y:bc=Fn11472(m,Y+20,Z)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(c))
ab=bc
ac=be
goto z
A:bl= *_i32(a,uint32(c))
bm= *_i32(a,uint32(bl)+12)
Fn11415(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(c))
*_i32(a,uint32(bo)+12)=l
bp= *_i32(a,uint32(c))
*_i32(a,uint32(bp)+16)=X
ae= *_i32(a,uint32(c))
bq=int32(*_u16(a,uint32(ae)+268))
br=bq&65534|ba&1
*_u16(a,uint32(ae)+268)=uint16(br)
bs= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b))=bs
bt= *(*int32)(unsafe.Add(a,_consts[46]))
bu=Fn11991(m,bt,0,8635152,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if B!=0{goto C
}
D:bz= *_i32(a,uint32(b)+72)
Fn11415(m,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
C:bw= *_i32(a,uint32(c))
*_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=bw
bx=Fn13291(m,27992576,l,X,b+80)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto D
B:Fn11415(m,l)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto m
goto m
}
func Fn5843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var X,c,e,i,Y,Z,A,aa,f,s,ab,ac,ad,B,C,ae int32
var af,j,k,ag,ah,D,ai,l,aj,ak,E,al,am,an,F,ao int32
var ap,aq,ar,b,as,g,at,au,h,av,n,G,H,t,I,J int32
var u,aw,K,ax,ay,az,o,aA,L,aB,aC,aD,aE,N,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,v,aO,O,w,P,p,q,Q,aP int32
var aQ,R,x,S,y,r,aR,aS,aT,aU,T,aV,aW,aX,aY,aZ int32
var U,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,V,bb,bc,bd int32
var be,bf,d int32
var W,bg,bh,z,bi int64
_,_,_,_,_,_,_,_,_=aq,aD,aJ,aN,aV,aY,a6,a9,bg
X=m.G0
c=X-80
m.G0=c
*_i32(a,uint32(c)+60)=0
e= -1
i=l0+20
Y=Fn10881(m,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{d=e
goto b
}
A=Fn11241(m,i,9137603,18,c+60,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f= *_i32(a,uint32(c)+60)
if A!=0{goto l
}
if f==0{goto c
}
am=int32(*_u8(a,uint32(f)+4))
if am&64!=0{goto c
}
an= *_i32(a,uint32(f))
F=an-1
*_i32(a,uint32(f))=F
if F!=0{goto c
}
Fn11415(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c:if l2!=0{goto e
}
ap=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if ap&1==0{goto e
}
if l3&8==0{d=e
goto b
}
*_i32(a,uint32(c)+48)=i
aq=Fn13850(m,l5,0,8407281,c+48)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=e
b:m.G0=c+80
return d
a:return 0
l:if f!=0{goto m
}
s=l0
n:ab= *_i32(a,uint32(s)+16)
ac=Fn5846(m,A,s+20,ab,l1,l4,l5)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto o
}
l= *_i32(a,uint32(c)+60)
if l==0{d=e
goto b
}
aj=int32(*_u8(a,uint32(l)+4))
if aj&64!=0{d=e
goto b
}
ak= *_i32(a,uint32(l))
E=ak-1
*_i32(a,uint32(l))=E
if E!=0{d=e
goto b
}
Fn11415(m,l)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=e
goto b
m:s=f
goto n
o:B= *_i32(a,uint32(l4))
C=int32(*_u16(a,uint32(B)+268))
if C&128==0{goto p
}
q:af=C|4
*_u16(a,uint32(B)+268)=uint16(af)
r:j=0
k= *_i32(a,uint32(c)+60)
if k==j{d=j
goto b
}
ag=int32(*_u8(a,uint32(k)+4))
if ag&64!=0{d=j
goto b
}
ah= *_i32(a,uint32(k))
D=ah-1
*_i32(a,uint32(k))=D
if D!=0{d=j
goto b
}
Fn11415(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=j
goto b
p:ae=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if ae&1!=0{goto r
}
goto q
e:b=Fn11470(m,1,272)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g=Fn10879(m,i,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if g==0{goto s
}
h=Fn37997(m,g)
a=m.M
av=Fn37997(m,g)
a=m.M
n=Fn37984(m,g,47,av+1)
a=m.M
if n==0{goto f
}
G=h+g
H=G-n
t=Fn37982(m,n,46,H)
a=m.M
*_i32(a,uint32(b)+8)=t
if n==t{goto t
}
u=t
u:if u==0{goto f
}
*_i32(a,uint32(b)+4)=G-u
f:Fn13253(m,b+40,128,4334,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
K=0
Fn13253(m,b+152,4,K,K)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=int32(*_u16(a,uint32(b)+268))
Fn13253(m,b+96,4,0,int32(uint32(ay&256)>>8))
a=m.M
az=m.ExcPending
if az!=0{goto a
}
o=Fn11462(m,(h+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(o)+16)=h
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
L=o+20
if h!=0{goto v
}
w: *_i32(a,uint32(b))=o
aB=0
*_u8(a,uint32(h+L))=uint8(aB)
Fn11415(m,g)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(c)+32)=9425524
aD=Fn11088(m,b+20,12,8635152,c+32)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
N=0
*_i32(a,uint32(b)+220)=N
aF=int32(*_u16(a,uint32(b)+268))
aG=base.B2i32(l1==N)|aF&65522|12
*_u16(a,uint32(b)+268)=uint16(aG)
Fn5844(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b))
*_i32(a,uint32(c)+72)=13
*_i32(a,uint32(c)+64)=b
aJ=Fn13284(m,27992512,aI,c- -64)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if l2!=0{goto x
}
if l1!=0{goto y
}
V= *_i32(a,uint32(b))
bb= *_i32(a,uint32(V)+16)
bc=Fn11472(m,V+20,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+12)=bc
be= *_i32(a,uint32(b))
bf= *_i32(a,uint32(be)+16)
*_i32(a,uint32(b)+16)=bf
g: *_i32(a,uint32(l4))=b
d=0
goto b
s:Fn11415(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=e
goto b
t:I=1
J=Fn37982(m,n+I,46,H-I)
a=m.M
*_i32(a,uint32(b)+8)=J
u=J
goto u
v:base.MemoryCopy(m,L,g,h)
goto w
x:aL=int32(*_u16(a,uint32(b)+268))
aM=aL|192
*_u16(a,uint32(b)+268)=uint16(aM)
goto g
y:aN=27992576
W= *_i64(a,uint32(l1)+8)
if W==0{goto z
}
z=W
A:v= *(*int32)(unsafe.Add(a,_consts[44]))
aO= *(*int32)(unsafe.Add(a,_consts[45]))
O= *_i32(a,uint32(v+(aO|base.I32_wrap_i64(z))<<2))
if O== -1{goto B
}
w=O+v
P= *_i32(a,uint32(w)+24)
if P==l1{y=w
goto h
}
p=w
q=P
C:bi= *_i64(a,uint32(p)+16)
if bi!=z{goto d
}
if q==0{goto d
}
Q= *_i32(a,uint32(q)+16)
aP= *_i32(a,uint32(l1)+16)
if Q!=aP{goto d
}
aQ=Fn37983(m,q+20,l1+20,Q)
a=m.M
if aQ==0{y=p
goto h
}
d:R= *_i32(a,uint32(p)+12)
if R== -1{goto D
}
x=R+v
S= *_i32(a,uint32(x)+24)
if S!=l1{p=x
q=S
goto C
}
y=x
h:r=y
i:if r==0{goto j
}
aR= *_i32(a,uint32(r))
aS=Fn5905(m,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto j
}
aU= *_i32(a,uint32(b))
T=20
*_i32(a,uint32(c)+20)=l1+T
*_i32(a,uint32(c)+16)=aU+T
aV=Fn13850(m,l5,4096,8878442,c+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(b))
aY=Fn13309(m,27992512,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l4))=0
d=e
goto b
j:U=l1+20
a0= *_i32(a,uint32(l1)+16)
a1=Fn11472(m,U,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+12)=a1
a3= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=a3
*_i32(a,uint32(c)+72)=13
*_i32(a,uint32(c)+64)=b
a4=Fn13284(m,27992576,l1,c- -64)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto g
}
if l3&8!=0{goto E
}
k:a8= *_i32(a,uint32(b))
a9=Fn13309(m,27992512,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l4))=0
d=e
goto b
z:bg=Fn13772(m,l1)
a=m.M
bh= *_i64(a,uint32(l1)+8)
z=bh
goto A
B:r=0
goto i
D:r=0
goto i
E: *_i32(a,uint32(c)+4)=U
*_i32(a,uint32(c))=i
a6=Fn13850(m,l5,0,8901677,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto k
goto k
}
func Fn6682(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,ac,b,l,ad,w,n,j,ae,e,af,ag,c,ah,x,ai int32
var d,aj,ak,al,f,am,an,y,z,A,ao,ap,aq,B,ar,C int32
var as,at,au,D,av,E,aw,ax,ay,k,az,F,aA,G,g,h int32
var aB,H,aC,aD,aE,aF,I,aG,J,aH,aI,aJ,K,aK,L,aL int32
var aM,N,aN,aO,i,O,aP,P,aQ,Q,aR,aS,aT,o,p,aU int32
var q,r,s,R,S,T,t,U,u,V,aV,aW,W,aX,X,aY int32
var Y,aZ,a0,Z,aa,a1 int32
var a2,a3,a4,ab int64
_,_=ao,aD
v=0
ac=m.G0
b=ac-96
m.G0=b
l= *_i32(a,uint32(l0)+84)
if l==v{goto e
}
ad= *_i32(a,uint32(l))
if ad<=0{goto e
}
w=0
n=l
j=v
k:ae= *_i32(a,uint32(n)+4)
e= *_i32(a,uint32(ae+j<<2))
af=int32(*_u8(a,uint32(l0)+16))
ag= *_i32(a,uint32(n)+8)
c=Fn11437(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
x=ag+j<<4
if af==1{goto l
}
al=0
*_u8(a,uint32(c)+24)=uint8(al)
*_i64(a,uint32(c)+16)=6005907766500130820
*_i32(a,uint32(b)+32)=c
f=Fn11436(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=42
*_u16(a,uint32(f)+20)=uint16(an)
*_i32(a,uint32(f)+16)=1
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y=f
m:z=262
*_i32(a,uint32(b)+8)=z
*_i32(a,uint32(b))=y
*_i32(a,uint32(b)+40)=z
A=1
*_i32(a,uint32(b)+24)=A
ao=Fn12020(m,x,b+32,b+16,A,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u8(a,uint32(b)+9))
if aq==0{goto f
}
B= *_i32(a,uint32(b))
ar= *_i32(a,uint32(B))
C=ar-1
*_i32(a,uint32(B))=C
if C!=0{goto f
}
as= *_i32(a,uint32(b))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f:au=int32(*_u8(a,uint32(b)+41))
if au==0{goto g
}
D= *_i32(a,uint32(b)+32)
av= *_i32(a,uint32(D))
E=av-1
*_i32(a,uint32(D))=E
if E!=0{goto g
}
aw= *_i32(a,uint32(b)+32)
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
g:ay=int32(*_u8(a,uint32(b)+24))
if ay==7{goto n
}
o:az=int32(*_u8(a,uint32(b)+25))
if az==0{goto b
}
F= *_i32(a,uint32(b)+16)
aA= *_i32(a,uint32(F))
G=aA-1
*_i32(a,uint32(F))=G
if G==0{goto h
}
b:Z=j+1
aa= *_i32(a,uint32(l0)+84)
a1= *_i32(a,uint32(aa))
if Z<a1{n=aa
j=Z
goto k
}
e:m.G0=b+96
return
a:return
l:ai=0
*_u8(a,uint32(c)+28)=uint8(ai)
*_i64(a,uint32(c)+20)=6003937404304837971
*_i32(a,uint32(c)+16)=8
*_i32(a,uint32(b)+32)=c
d=Fn11439(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(d)+16)=24
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
ak=0
*_u8(a,uint32(d)+44)=uint8(ak)
a2= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(d)+20)=a2
a3= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(d)+28)=a3
a4= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(d)+36)=a4
y=d
goto m
h:aZ= *_i32(a,uint32(b)+16)
Fn13802(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
p:if base.B2i32(l1!=w)&base.B2i32(l2!=w)==0{goto d
}
*_i32(a,uint32(b)+88)=1
g= *_i32(a,uint32(e)+16)
h=Fn11462(m,(g+28)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
H=h+20
if g!=0{goto q
}
r:aC=0
*_u8(a,uint32(g+H))=uint8(aC)
*_i32(a,uint32(l1)+36)=2
*_i32(a,uint32(b)+72)=4
*_i64(a,uint32(b)+64)=ab
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=h
*_i32(a,uint32(l1)+28)=b+48
*_i32(a,uint32(l1)+24)=b+80
aD=Fn12021(m,l1,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=int32(*_u8(a,uint32(b)+57))
if aF==0{goto i
}
I= *_i32(a,uint32(b)+48)
aG= *_i32(a,uint32(I))
J=aG-1
*_i32(a,uint32(I))=J
if J!=0{goto i
}
aH= *_i32(a,uint32(b)+48)
Fn13802(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
i:aJ=int32(*_u8(a,uint32(b)+89))
if aJ==0{goto d
}
K= *_i32(a,uint32(b)+80)
aK= *_i32(a,uint32(K))
L=aK-1
*_i32(a,uint32(K))=L
if L!=0{goto d
}
aL= *_i32(a,uint32(b)+80)
Fn13802(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
d:N= *_i32(a,uint32(k)+20)
if N!=0{goto s
}
t:aX=int32(*_u8(a,uint32(b)+25))
if aX==0{goto b
}
X= *_i32(a,uint32(b)+16)
aY= *_i32(a,uint32(X))
Y=aY-1
*_i32(a,uint32(X))=Y
if Y!=0{goto b
}
goto h
n:k= *_i32(a,uint32(b)+16)
ab=int64(*_u32(a,uint32(k)+24))
if ab!=0{goto p
}
goto o
q:base.MemoryCopy(m,H,e+20,g)
goto r
s:aN= *_i32(a,uint32(k)+8)
aO= *_i32(a,uint32(k)+16)
i=aO
O=N
u:aP=int32(*_u8(a,uint32(i+8)))
if aP==0{goto c
}
*_i32(a,uint32(b)+48)=0
P= *_i32(a,uint32(i))
aQ= *_i32(a,uint32(P)+16)
Q=Fn6673(m,l0,P+20,aQ,b+48)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if Q==0{goto c
}
aS= *_i32(a,uint32(l0)+4)
aT= *_i32(a,uint32(b)+48)
o= *_i32(a,uint32(aS+aT<<2))
if e==o{goto c
}
p= *_i32(a,uint32(e)+16)
aU= *_i32(a,uint32(o)+16)
if p==aU{goto v
}
w:V= *_i32(a,uint32(i))
aV= *_i32(a,uint32(V)+16)
Fn6679(m,V+20,aV,x,Q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:W=O-1
if W!=0{i=i+(32-aN<<2&16)
O=W
goto u
}
goto t
v:q=0
if p==q{u=q
goto j
}
r=e+20
s=o+20
R=p
x:S=int32(*_u8(a,uint32(r)))
T=int32(*_u8(a,uint32(s)))
if S==T{goto y
}
u=S-T
j:if u==0{goto c
}
goto w
y:t=1
U=R-t
if U!=0{r=r+t
s=s+t
R=U
goto x
}
u=q
goto j
}
func Fn7591(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var V,W,X,b,c,B,Y,C,Z,e,aa,f,ab,D,n,g int32
var o,ac,ad,ae,af,p,ag,ah,h,ai,aj,E,q,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,F,r,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,G,aI,s,aJ,aK,aL,d,H,t int32
var i,u,aM,aN,aO,aP,v,aQ,aR,j,aS,aT,I,w,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,J,x,a5,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj,K,bk,bl,bm,bn,bo int32
var L,N,bp,bq,br,O,P,bs,bt,Q,bu,bv,bw,R,bx,y int32
var S,by,bz,k,T,z,bA,A,bB,bC,l,U,bD,bE,bF,bG int32
_,_,_=aK,bf,bq
V=m.G0
W=m.G4
if V-W<65536{goto m
}
X=m.G0
b=X-48
m.G0=b
c=l1
n:B= *_i32(a,uint32(c))
if B!=5{goto o
}
bF= *_i32(a,uint32(c)+12)
bG= *_i32(a,uint32(bF)+32)
c=bG
goto n
m:base.Wasm_trap_unreachable()
for{}
p:return
o:switch B{case 0:goto q
case 1,2,3:goto r
default:}
b:m.G0=b+48
goto p
r:y= *_i32(a,uint32(c)+12)
S= *_i32(a,uint32(y)+20)
if S==0{goto b
}
by= *_i32(a,uint32(y)+8)
bz= *_i32(a,uint32(y)+16)
k=bz
T=S
z=0
s:bA=int32(*_u8(a,uint32(k+8)))
if bA==0{l=z
goto g
}
A= *_i32(a,uint32(k))
bB= *_i32(a,uint32(A))
if bB==6{goto t
}
Fn7591(m,l0,A,l2)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
l=z
g:U=T-1
if U!=0{k=k+(32-by<<2&16)
T=U
z=l
goto s
}
if l==0{goto b
}
bD= *_i32(a,uint32(l2)+12)
Fn7592(m,l0,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
q:Y= *_i32(a,uint32(c)+12)
C= *_i32(a,uint32(Y)+8)
if C==0{goto b
}
Z= *_i32(a,uint32(l2)+12)
e=Fn7689(m,Z,C,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if e==0{goto b
}
*_i32(a,uint32(b)+40)=1
f=Fn7527(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if f==0{goto c
}
D= *_i32(a,uint32(f)+12)
if D==0{goto c
}
n= *_i32(a,uint32(D)+40)
if n==0{goto c
}
g= *_i32(a,uint32(c)+12)
o= *_i32(a,uint32(g)+40)
if o==0{p=g
goto h
}
ac=Fn37990(m,o,n)
a=m.M
if ac==0{p=g
goto h
}
ad= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b)+20)=o
*_i32(a,uint32(b)+16)=ad
Fn13870(m,1,9532442,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(c)+12)
p=af
h:ag= *_i32(a,uint32(p)+28)
Fn7547(m,b+32,ag,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d:aF= *_i32(a,uint32(e)+24)
aG= *_i32(a,uint32(c)+12)
aH= *_i32(a,uint32(aG)+8)
G=Fn7689(m,aF,aH,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if G!=0{goto u
}
bl=int32(*_u8(a,uint32(b)+40))
if bl==1{goto v
}
w:bo=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if bo&1==0{goto e
}
L= *_i32(a,uint32(c)+8)
if base.B2i32(L!= -1)&base.B2i32(L<2)!=0{goto e
}
N=Fn13254(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn13301(m,N,b+32)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
O=N
x: *_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=O
e:P= *_i32(a,uint32(l0))
bs= *_i32(a,uint32(P)+16)
bt= *_i32(a,uint32(c)+12)
Q= *_i32(a,uint32(bt)+8)
bu=Fn37997(m,Q)
a=m.M
Fn11631(m,bs,P,Q,bu,b+32)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=int32(*_u8(a,uint32(b)+41))
if bw==0{goto b
}
R= *_i32(a,uint32(b)+32)
bx= *_i32(a,uint32(R))
*_i32(a,uint32(R))=bx-1
goto b
a:return
c:h= *_i32(a,uint32(c)+12)
ai= *_i32(a,uint32(h)+40)
if ai!=0{goto y
}
as= *_i32(a,uint32(h)+36)
if as==0{goto i
}
at=int32(*_u8(a,uint32(h)+4))
if at!=0{goto i
}
au= *_i32(a,uint32(e)+32)
F=0
r=Fn15378(m,au,F,9205761,F)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(c)+12)
ax= *_i32(a,uint32(aw)+36)
Fn15427(m,r,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(c)+12)
aA= *_i32(a,uint32(az)+28)
Fn7547(m,b+32,aA,r)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn15359(m,r)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto d
y:aj= *_i32(a,uint32(e)+32)
E=0
q=Fn15378(m,aj,E,9205761,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(c)+12)
am= *_i32(a,uint32(al)+40)
Fn15427(m,q,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(c)+12)
ap= *_i32(a,uint32(ao)+28)
Fn7547(m,b+32,ap,q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn15359(m,q)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
i:aD= *_i32(a,uint32(h)+28)
Fn7547(m,b+32,aD,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto d
u:s=Fn13254(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn13301(m,s,b+32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=G
z: *_i32(a,uint32(b)+40)=1
H= *_i32(a,uint32(d)+12)
if H==0{goto j
}
t= *_i32(a,uint32(H)+40)
if t==0{goto j
}
i= *_i32(a,uint32(c)+12)
u= *_i32(a,uint32(i)+40)
if u==0{v=i
goto k
}
aM=Fn37990(m,u,t)
a=m.M
if aM==0{v=i
goto k
}
aN= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=aN
Fn13870(m,1,9532442,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(c)+12)
v=aP
k:aQ= *_i32(a,uint32(v)+28)
Fn7547(m,b+32,aQ,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f:bf=Fn13301(m,s,b+32)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(d)+24)
bi= *_i32(a,uint32(c)+12)
bj= *_i32(a,uint32(bi)+8)
K=Fn7689(m,bh,bj,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if K!=0{d=K
goto z
}
O=s
goto x
j:j= *_i32(a,uint32(c)+12)
aS= *_i32(a,uint32(j)+40)
if aS!=0{goto A
}
a2= *_i32(a,uint32(j)+36)
if a2==0{goto l
}
a3=int32(*_u8(a,uint32(j)+4))
if a3!=0{goto l
}
a4= *_i32(a,uint32(d)+32)
J=0
x=Fn15378(m,a4,J,9205761,J)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(c)+12)
a7= *_i32(a,uint32(a6)+36)
Fn15427(m,x,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(c)+12)
ba= *_i32(a,uint32(a9)+28)
Fn7547(m,b+32,ba,x)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn15359(m,x)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto f
A:aT= *_i32(a,uint32(d)+32)
I=0
w=Fn15378(m,aT,I,9205761,I)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(c)+12)
aW= *_i32(a,uint32(aV)+40)
Fn15427(m,w,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(c)+12)
aZ= *_i32(a,uint32(aY)+28)
Fn7547(m,b+32,aZ,w)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn15359(m,w)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto f
l:bd= *_i32(a,uint32(j)+28)
Fn7547(m,b+32,bd,d)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto f
v:bm= *_i32(a,uint32(c)+12)
bn=int32(*_u8(a,uint32(bm)+4))
if bn!=0{goto e
}
goto w
t:l=A
goto g
}
func Fn8028(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,cE,c,S,cF,cG,ai,aX,cH,cI,cJ,aY,aZ,a0,a1,cK int32
var aj,a2,a3,a4,a5,a6,cL,a7,a8,a9,T,U,V,W,cM,cN int32
var D,ba,cO,X,cP,bb,ak,cQ,cR,cS,al,cT,cU,cV,cW,bc int32
var cX,bd,d,cY,e,be,bf,cZ,c0,c1,c2,c3,am,bg,c4,j int32
var bh,c5,g,bi,c6,c7,c8,c9,da,db,dc,dd,an,ao,de,df int32
var dg,dh,di,dj,ap,aq,bj,dk,bk,dl,dm,dn,do,dp,dq,bl int32
var bm,r,dr,ds,bn,dt,bo,ar,du,as,dv,at,dw,dx,dy,dz int32
var dA,q,dB,dC,dD,dE,dF,b,dG,dH,au,av,Y,Z,aw,dI int32
var dJ,bp,dK,bq,br,dL,bs,dM,bt,ax,ay,bu,bv,dN,bw,aa int32
var bx,dO,by,bz,bA,bB,h,dP,dQ,dR,dS,bC,dT,bD,bE,dU int32
var E,F,dV,bF,ab,bG,bH,dW,dX,bI,dY,dZ,d0,bJ,d1,d2 int32
var ac,bK,az,d3,d4,bL,d5,d6,d7,aA,aB,bM,d8,f,i,G int32
var d9,bN,s,aC,bO,t,o,bP,ea,eb,bQ,ec,ed,ee,bR,ef int32
var aD,aE,bS,bT,bU,H,aF,bV,bW,eg,eh,aG,bX,bY,bZ,b0 int32
var aH,u,I,ei,aI,b1,b2,J,ej,aJ,b3,b4,aK,b5,aL,b6 int32
var p,K,b7,L,k,v,b8,ek,el,b9,em,en,eo,ca,ep,l int32
var ad,N,aM,cb,cc,aN,eq,cd,O,er,es,et,ae,w,eu,ce int32
var ev,ew,cf,ex,cg,n,aO,ey,aP,ch,ci,aQ,af,P,x,ez int32
var aR,cj,ck,Q,eA,aS,cl,cm,aT,cn,co,ag,y,cp,cq,cr int32
var aU,cs,aV,ct,R,ah,eB,cu,z,aW,cv,cw,eC,eD,eE,cx int32
var A,eF,cy,eG,eH,cz,eI,cA int32
var B,cB,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,cC,eU,cD int64
_=cQ
C=0
cE=m.G0
c=cE-80
m.G0=c
B=0
*_i64(a,uint32(c)+72)=B
*_i64(a,uint32(c)+64)=B
*_i64(a,uint32(c)+56)=B
*_i64(a,uint32(c)+48)=B
*_i64(a,uint32(c)+40)=B
*_i64(a,uint32(c)+32)=B
S= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=C
if 4<=uint32(S){goto z
}
if S==0{X=C
goto f
}
cG=int32(*_u8(a,uint32(l0)+56))
if cG==1{goto A
}
aX=l0+48
cH=Fn11608(m,aX,c+32,c+8,c+4)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto B
}
C:Fn11603(m,c+8)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if S==1{X=C
goto f
}
aY=int32(*_u8(a,uint32(l0)+72))
if aY==3{aj=1
goto k
}
aZ=2
if aY!=aZ{goto D
}
aj=0
k:if S!=3{D=0
goto g
}
a2=int32(*_u8(a,uint32(l0)+88))
if a2==3{D=1
goto g
}
a3=2
if a2==a3{goto E
}
a4=3
a5=l0+80
a6=Fn11523(m,a5,a4)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if a6==2{goto F
}
D=base.B2i32(a6!=0)
g:if aj!=0{X=D
goto f
}
ba=0
Fn10898(m,ba,8,8434237,ba)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
X=D
f:cP= *_i32(a,uint32(c)+32)
if cP!=0{goto G
}
*_i32(a,uint32(c)+24)=0
cB=0
*_i64(a,uint32(c)+16)=cB
*_i64(a,uint32(c)+8)=cB
cW= *(*int32)(unsafe.Add(a,_consts[51]))
bc=Fn13251(m,cW,9077533,12)
a=m.M
if bc!=0{goto H
}
bd=0
I: *_i32(a,uint32(c)+8)=bd
l:d=c+8
cY=m.G0
e=cY-32
m.G0=e
be= *(*int32)(unsafe.Add(a,_consts[52]))
if be!=0{goto J
}
bf=Fn11440(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[52]))=bf
Fn13253(m,bf,1,8670,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1= *(*int32)(unsafe.Add(a,_consts[52]))
Fn13265(m,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3= *(*int32)(unsafe.Add(a,_consts[52]))
am=c3
K:bg= *_i32(a,uint32(am)+20)
if bg!=0{goto L
}
M:r=0
d:if r!=0{goto N
}
ds= *_i32(a,uint32(d))
if ds==28090144{goto O
}
P:ar= *_i32(a,uint32(d)+12)
if ar!=0{goto Q
}
R:as= *_i32(a,uint32(d)+16)
if as!=0{goto S
}
T:at= *(*int32)(unsafe.Add(a,_consts[52]))
dw=int32(*_u8(a,uint32(at)+4))
if dw&128!=0{goto U
}
dz=Fn11436(m)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
q=dz
V:dB= *_i32(a,uint32(d)+16)
*_i32(a,uint32(q)+16)=dB
eJ= *_i64(a,uint32(d)+8)
*_i64(a,uint32(q)+8)=eJ
eK= *_i64(a,uint32(d))
*_i64(a,uint32(q))=eK
*_i32(a,uint32(e)+8)=13
*_i32(a,uint32(e))=q
dC=Fn13301(m,at,e)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if dC!=0{goto m
}
dE=int32(*_u8(a,uint32(at)+4))
if dE&128!=0{goto W
}
Fn11415(m,q)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
m:if X==0{goto b
}
b= *(*int32)(unsafe.Add(a,_consts[52]))
dG= *_i32(a,uint32(b)+24)
if uint32(dG)<2{goto b
}
dH= *_i32(a,uint32(b)+20)
au=dH<<5-32
av= *_i32(a,uint32(b)+16)
Y=au+av
eL= *_i64(a,uint32(Y))
*_i64(a,uint32(e))=eL
eM= *_i64(a,uint32(Y)+8)
*_i64(a,uint32(e)+8)=eM
eN= *_i64(a,uint32(Y)+16)
*_i64(a,uint32(e)+16)=eN
eO= *_i64(a,uint32(Y)+24)
*_i64(a,uint32(e)+24)=eO
if au!=0{goto X
}
Y:Z= *_i32(a,uint32(b)+16)
eP= *_i64(a,uint32(e)+24)
*_i64(a,uint32(Z)+24)=eP
eQ= *_i64(a,uint32(e)+16)
*_i64(a,uint32(Z)+16)=eQ
eR= *_i64(a,uint32(e)+8)
*_i64(a,uint32(Z)+8)=eR
eS= *_i64(a,uint32(e))
*_i64(a,uint32(Z))=eS
aw=0
dI= *_i32(a,uint32(b)+24)
if dI==aw{goto Z
}
dT= *_i32(a,uint32(b)+12)
bD=dT<<2
bE=0-bD
if bE!=0{goto aa
}
ab:E= *_i32(a,uint32(b)+16)
F= *_i32(a,uint32(b)+20)
dV= *_i32(a,uint32(b)+24)
if F==dV{goto ac
}
d2=int32(*_u8(a,uint32(E)+8))
if d2==0{goto ad
}
ac=0
bK=aw
ae:az=ac+E
d3= *_i32(a,uint32(b)+12)
d4= *_i32(a,uint32(az+16))
bL=(d3|d4)<<2
d5= *_i32(a,uint32(b)+16)
d6= *_i32(a,uint32(bL+d5))
*_i32(a,uint32(az+12))=d6
d7= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d7+bL))=ac
aA=bK+1
aB= *_i32(a,uint32(b)+20)
if uint32(aB)<=uint32(aA){goto af
}
bM=ac+32
d8=int32(*_u8(a,uint32(az+40)))
if d8!=0{ac=bM
bK=aA
goto ae
}
f=aB
i=aA
G=bM+E
ag:d9=int32(*_u8(a,uint32(b)+10))
if d9==0{goto ah
}
bU= *(*int32)(unsafe.Add(a,_consts[53]))
if bU==0{aL=f
goto n
}
H= *(*int32)(unsafe.Add(a,_consts[54]))
aF=12
bV=bU*aF
bW=bV-aF
eg=base.I32_div_u_s(bW,aF)
if eg&1==0{goto ai
}
b0=H
aH=f
aj:if uint32(bW)<12{aL=aH
goto n
}
u=b0
I=aH
ak:ei= *_i32(a,uint32(u))
if b==ei{goto al
}
J=I
am:ej= *_i32(a,uint32(u+12))
if b==ej{goto an
}
aK=J
ao:b5=u+24
if b5!=H+bV{u=b5
I=aK
goto ak
}
aL=aK
n:b6=i+1
if uint32(f)<=uint32(b6){R=i
goto h
}
p=G
K=b6
b7=f
L=aL
k=i
v=G
ap:b8= *_i32(a,uint32(v)+40)
if b8!=0{goto aq
}
cr=p
aU=b7
cs=L
aV=k
ar:ct=K+1
if uint32(ct)<uint32(aU){p=cr
K=ct
b7=aU
L=cs
k=aV
v=v+32
goto ap
}
R=aV
h: *_i32(a,uint32(b)+20)=R
ah=R
as:eB=int32(*_u8(a,uint32(b)+10))
if eB==0{goto b
}
cu= *(*int32)(unsafe.Add(a,_consts[53]))
if cu==0{goto b
}
z= *(*int32)(unsafe.Add(a,_consts[54]))
aW=12
cv=cu*aW
cw=cv-aW
eC=base.I32_div_u_s(cw,aW)
if eC&1==0{goto at
}
cx=z
au:if uint32(cw)<12{goto b
}
A=cx
av:eF= *_i32(a,uint32(A))
if eF!=b{goto o
}
cy=A+4
eG= *_i32(a,uint32(cy))
if eG!=F{goto o
}
*_i32(a,uint32(cy))=ah
o:eH= *_i32(a,uint32(A+12))
if eH!=b{goto p
}
cz=A+16
eI= *_i32(a,uint32(cz))
if eI!=F{goto p
}
*_i32(a,uint32(cz))=ah
p:cA=A+24
if cA!=z+cv{A=cA
goto av
}
b:m.G0=e+32
*_i32(a,uint32(l1)+8)=3
q:m.G0=c+80
return
E:D=0
goto g
e:cM= *_i32(a,uint32(c)+4)
Fn11503(m,T,W,cM,U,V)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto q
z:Fn11502(m,0,3)
a=m.M
cF=m.ExcPending
if cF==0{T=1
U=0
V=C
W=C
goto e
}
a:return
B:a7= *_i32(a,uint32(c)+4)
if a7!=0{goto aw
}
a8=9
ax:if a7!=0{goto ay
}
a9=13
az:T=a8
U=a9
V=aX
W=1
goto e
A:ai=0
*_i32(a,uint32(c)+8)=ai
*_i32(a,uint32(c)+32)=ai
*_i32(a,uint32(c)+4)=ai
goto C
D:a0=l0- -64
a1=Fn11523(m,a0,2)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if a1!=2{aj=base.B2i32(a1!=0)
goto k
}
T=9
U=2
V=a0
W=aZ
goto e
F:T=9
U=a3
V=a5
W=a4
goto e
aw:a8=11
goto ax
ay:a9=0
goto az
G:bb= *_i32(a,uint32(c)+8)
if bb==0{goto aA
}
al=bb
aB:cT=int32(*_u8(a,uint32(al)))
if cT!=1{goto l
}
cU= *_i32(a,uint32(al)+56)
if cU!=6123{goto l
}
Fn11511(m,1,8721949,0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto q
aA:ak=0
cQ=Fn11607(m,c+40,ak,2,ak,c+8,ak)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(c)+8)
al=cS
goto aB
H:cX= *_i32(a,uint32(bc))
bd=cX
goto I
J:am=be
goto K
L:c4= *_i32(a,uint32(am)+16)
j=c4
bh=bg<<5
aC:c5=int32(*_u8(a,uint32(j+8)))
if c5==0{goto c
}
g= *_i32(a,uint32(j))
bi= *_i32(a,uint32(g)+16)
if bi==0{goto aD
}
aE:c7= *_i32(a,uint32(g)+12)
c8= *_i32(a,uint32(d)+12)
if c7!=c8{goto c
}
c9= *_i32(a,uint32(g)+4)
da= *_i32(a,uint32(d)+4)
if c9!=da{goto c
}
db= *_i32(a,uint32(g)+8)
dc= *_i32(a,uint32(d)+8)
if db!=dc{goto c
}
dd= *_i32(a,uint32(d)+16)
if bi!=dd{goto aF
}
r=j
goto d
c:bl=32
bm=bh-bl
if bm!=0{j=j+bl
bh=bm
goto aC
}
goto M
aF:dq=Fn11605(m,g,d)
a=m.M
if dq==0{goto c
}
r=j
goto d
aG:an= *_i32(a,uint32(d))
ao= *_i32(a,uint32(g))
de=int32(*_u8(a,uint32(ao)+6))
if de&4==0{goto r
}
df=int32(*_u8(a,uint32(an)+6))
if df&4==0{goto r
}
dg= *_i32(a,uint32(g)+12)
dh= *_i32(a,uint32(d)+12)
if dg!=dh{goto c
}
di= *_i32(a,uint32(g)+4)
dj= *_i32(a,uint32(d)+4)
if di!=dj{goto c
}
ap= *_i32(a,uint32(ao)+8)
aq= *_i32(a,uint32(an)+8)
if ap==aq{goto aH
}
bj= *_i32(a,uint32(ap)+16)
dk= *_i32(a,uint32(aq)+16)
if bj!=dk{goto c
}
bk=20
dl=Fn37983(m,ap+bk,aq+bk,bj)
a=m.M
if dl!=0{goto c
}
r=j
goto d
aD:c6= *_i32(a,uint32(d)+16)
if c6==0{goto aG
}
goto aE
r:if an!=ao{goto c
}
dm= *_i32(a,uint32(g)+12)
dn= *_i32(a,uint32(d)+12)
if dm!=dn{goto c
}
do= *_i32(a,uint32(g)+4)
dp= *_i32(a,uint32(d)+4)
if do!=dp{goto c
}
r=j
goto d
aH:r=j
goto d
N:Fn11603(m,d)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto b
O:bn=Fn11446(m)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
bo= *_i32(a,uint32(d))
base.MemoryCopy(m,bn,bo,int32(156))
*_i32(a,uint32(bo)+8)=0
*_i32(a,uint32(d))=bn
goto P
Q:du= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=du+1
goto R
S:dv= *_i32(a,uint32(as))
*_i32(a,uint32(as))=dv+1
goto T
U:dx=Fn11413(m,20)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
q=dx
goto V
W:Fn38023(m,q)
a=m.M
goto m
X:base.MemoryCopy(m,av+32,av,au)
goto Y
Z:dJ=int32(*_u8(a,uint32(b)+8))
if dJ&8!=0{goto b
}
bp=0
*_i32(a,uint32(b)+20)=bp
dK= *_i32(a,uint32(b)+12)
bq=dK<<2
br=bp-bq
if br!=0{goto aI
}
aJ:bs=0
*_i32(a,uint32(b)+32)=bs
dM=int32(*_u8(a,uint32(b)+10))
if dM==bs{goto b
}
bt= *(*int32)(unsafe.Add(a,_consts[53]))
if bt==0{goto b
}
ax= *(*int32)(unsafe.Add(a,_consts[54]))
ay=12
bu=bt*ay
bv=bu-ay
dN=base.I32_div_u_s(bv,ay)
bw=(dN+1)&3
if bw!=0{goto aK
}
bB=ax
aL:if uint32(bv)<36{goto b
}
h=bB
aM:dP= *_i32(a,uint32(h))
if b==dP{goto aN
}
aO:dQ= *_i32(a,uint32(h+12))
if b==dQ{goto aP
}
aQ:dR= *_i32(a,uint32(h+24))
if b==dR{goto aR
}
aS:dS= *_i32(a,uint32(h+36))
if b==dS{goto aT
}
aU:bC=h+48
if bC!=bu+ax{h=bC
goto aM
}
goto b
aI:dL= *_i32(a,uint32(b)+16)
base.MemoryFill(m,dL+bq,int32(255),br)
goto aJ
aK:aa=ax
bx=bw*12
aV:dO= *_i32(a,uint32(aa))
if b==dO{goto aW
}
aX:by=12
bz=aa+by
bA=bx-by
if bA!=0{aa=bz
bx=bA
goto aV
}
bB=bz
goto aL
aW: *_i32(a,uint32(aa+4))=0
goto aX
aN: *_i32(a,uint32(h+4))=0
goto aO
aP: *_i32(a,uint32(h+16))=0
goto aQ
aR: *_i32(a,uint32(h+28))=0
goto aS
aT: *_i32(a,uint32(h+40))=0
goto aU
aa:dU= *_i32(a,uint32(b)+16)
base.MemoryFill(m,dU+bD,int32(255),bE)
goto ab
ac:bF=0
ab=bF
bG=bF
aY:bH=ab+E
dW= *_i32(a,uint32(b)+12)
dX= *_i32(a,uint32(bH+16))
bI=(dW|dX)<<2
dY= *_i32(a,uint32(b)+16)
dZ= *_i32(a,uint32(bI+dY))
*_i32(a,uint32(bH+12))=dZ
d0= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d0+bI))=ab
bJ=bG+1
d1= *_i32(a,uint32(b)+20)
if uint32(bJ)<uint32(d1){ab=ab+32
bG=bJ
goto aY
}
goto b
af:ah=aB
goto as
ad:f=F
i=aw
G=E
goto ag
ah:bN=i+1
if uint32(f)<=uint32(bN){R=i
goto h
}
s=G+32
aC=bN
bO=f
t=i
o=G
aZ:bP= *_i32(a,uint32(s+8))
if bP!=0{goto a0
}
aD=bO
aE=t
bS=o
a1:bT=aC+1
if uint32(bT)<uint32(aD){s=s+32
aC=bT
bO=aD
t=aE
o=bS
goto aZ
}
R=aE
goto h
a0:eT= *_i64(a,uint32(s))
*_i32(a,uint32(o)+8)=bP
*_i64(a,uint32(o))=eT
cC= *_i64(a,uint32(s+16))
*_i64(a,uint32(o)+16)=cC
ea= *_i32(a,uint32(s+24))
*_i32(a,uint32(o)+24)=ea
eb= *_i32(a,uint32(b)+12)
bQ=(eb|base.I32_wrap_i64(cC))<<2
ec= *_i32(a,uint32(b)+16)
ed= *_i32(a,uint32(bQ+ec))
*_i32(a,uint32(o)+12)=ed
ee= *_i32(a,uint32(b)+16)
*_i32(a,uint32(ee+bQ))=t<<5
bR= *_i32(a,uint32(b)+32)
if uint32(bR)<=uint32(t){goto s
}
if uint32(aC)<uint32(bR){goto s
}
*_i32(a,uint32(b)+32)=t
s:ef= *_i32(a,uint32(b)+20)
aD=ef
aE=t+1
bS=o+32
goto a1
ai:eh= *_i32(a,uint32(H))
if b==eh{goto a2
}
bZ=f
a3:b0=H+12
aH=bZ
goto aj
a2:aG= *_i32(a,uint32(H)+4)
if uint32(aG)<uint32(f){goto a4
}
bX=f
a5:if uint32(i)<uint32(aG){goto a6
}
bY=f
a7:bZ=bY
goto a3
a4:bX=aG
goto a5
a6:bY=bX
goto a7
al:aI= *_i32(a,uint32(u+4))
if uint32(aI)<uint32(I){goto a8
}
b1=I
a9:if uint32(i)<uint32(aI){goto ba
}
b2=I
bb:J=b2
goto am
a8:b1=aI
goto a9
ba:b2=b1
goto bb
an:aJ= *_i32(a,uint32(u+16))
if uint32(aJ)<uint32(J){goto bc
}
b3=J
bd:if uint32(i)<uint32(aJ){goto be
}
b4=J
bf:aK=b4
goto ao
bc:b3=aJ
goto bd
be:b4=b3
goto bf
aq:eU= *_i64(a,uint32(v)+32)
*_i32(a,uint32(p)+8)=b8
*_i64(a,uint32(p))=eU
cD= *_i64(a,uint32(v)+48)
*_i64(a,uint32(p)+16)=cD
ek= *_i32(a,uint32(v)+56)
*_i32(a,uint32(p)+24)=ek
el= *_i32(a,uint32(b)+12)
b9=(el|base.I32_wrap_i64(cD))<<2
em= *_i32(a,uint32(b)+16)
en= *_i32(a,uint32(b9+em))
*_i32(a,uint32(p)+12)=en
eo= *_i32(a,uint32(b)+16)
*_i32(a,uint32(eo+b9))=k<<5
ca= *_i32(a,uint32(b)+32)
if uint32(ca)<=uint32(k){goto t
}
if uint32(K)<uint32(ca){goto t
}
*_i32(a,uint32(b)+32)=k
t:if uint32(K)<uint32(L){goto bg
}
l= *(*int32)(unsafe.Add(a,_consts[54]))
ad=12
N=l+ad
aM= *(*int32)(unsafe.Add(a,_consts[53]))
cb=aM*ad
cc=l+cb
aN=cb-ad
eq=base.I32_div_u_s(aN,ad)
cd=eq&1
O=L
bh:er=int32(*_u8(a,uint32(b)+10))
if er==0{goto u
}
if aM==0{goto bi
}
if cd!=0{ae=l
goto i
}
es= *_i32(a,uint32(l))
if es!=b{ae=N
goto i
}
et= *_i32(a,uint32(l)+4)
if et!=O{ae=N
goto i
}
*_i32(a,uint32(l)+4)=k
ae=N
i:if uint32(aN)<12{goto u
}
w=ae
bj:eu= *_i32(a,uint32(w))
if eu!=b{goto v
}
ce=w+4
ev= *_i32(a,uint32(ce))
if ev!=O{goto v
}
*_i32(a,uint32(ce))=k
v:ew= *_i32(a,uint32(w+12))
if ew!=b{goto w
}
cf=w+16
ex= *_i32(a,uint32(cf))
if ex!=O{goto w
}
*_i32(a,uint32(cf))=k
w:cg=w+24
if cg!=cc{w=cg
goto bj
}
u:n= *_i32(a,uint32(b)+20)
if aM==0{goto bk
}
aO=O+1
if cd!=0{aQ=l
af=n
goto x
}
ey= *_i32(a,uint32(l))
if ey!=b{aQ=N
af=n
goto x
}
aP= *_i32(a,uint32(l)+4)
if uint32(aP)<uint32(n){goto bl
}
ch=n
bm:if uint32(aP)<uint32(aO){goto bn
}
ci=ch
bo:aQ=N
af=ci
x:if uint32(aN)<12{ag=n
y=af
goto j
}
P=af
x=aQ
bp:ez= *_i32(a,uint32(x))
if b==ez{goto bq
}
Q=P
br:eA= *_i32(a,uint32(x+12))
if b==eA{goto bs
}
aT=Q
bt:cn=x+24
if cn!=cc{P=aT
x=cn
goto bp
}
ag=n
y=aT
j:if uint32(y)<=uint32(K){O=y
goto bh
}
cp=ag
cq=y
bu:cr=p+32
aU=cp
cs=cq
aV=k+1
goto ar
bg:ep= *_i32(a,uint32(b)+20)
cp=ep
cq=L
goto bu
bi:co= *_i32(a,uint32(b)+20)
ag=co
y=co
goto j
bk:ag=n
y=n
goto j
bl:ch=aP
goto bm
bn:ci=n
goto bo
bq:aR= *_i32(a,uint32(x+4))
if uint32(aR)<uint32(P){goto bv
}
cj=P
bw:if uint32(aR)<uint32(aO){goto bx
}
ck=cj
by:Q=ck
goto br
bv:cj=aR
goto bw
bx:ck=P
goto by
bs:aS= *_i32(a,uint32(x+16))
if uint32(aS)<uint32(Q){goto bz
}
cl=Q
bA:if uint32(aS)<uint32(aO){goto bB
}
cm=cl
bC:aT=cm
goto bt
bz:cl=aS
goto bA
bB:cm=Q
goto bC
at:eD= *_i32(a,uint32(z))
if eD!=b{goto y
}
eE= *_i32(a,uint32(z)+4)
if eE!=F{goto y
}
*_i32(a,uint32(z)+4)=ah
y:cx=z+12
goto au
}
func Fn8983(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,c,d,F,G,H,I,j,J,K,L,N,k,O,P,Q int32
var l,R,g,S,T,U,V,n,W,X,Y,Z,aa,o,ab,p int32
var ac,ad,ae,af,q,ag,ah,r,ai,aj,s,ak,al,am,an,ao int32
var t,u,ap,aq,ar,as,at,au,h,av,aw,ax,ay,az,v,aA int32
var aB,aC,aD,aE,w,x,aF,aG,y,e,f,i,aH,z,A,B int32
var aI,aJ,aK,aL,aM,aN,C,D,b int32
var aO,aP,aQ int64
E=m.G0
c=E-160
m.G0=c
d=c+80
F=Fn11211(m,l0,d,3)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F!=3{goto d
}
I=int32(*_u16(a,uint32(d)))
j=c+82
J=int32(*_u8(a,uint32(j)))
if I^18759|(J^70)==0{goto e
}
K=int32(*_u16(a,uint32(d)))
L=int32(*_u8(a,uint32(j)))
if K^55551|(L^255)==0{b=2
goto a
}
N=int32(*_u16(a,uint32(d)))
k=c+82
O=int32(*_u8(a,uint32(k)))
if N^20617|(O^78)==0{goto f
}
T=int32(*_u16(a,uint32(d)))
U=int32(*_u8(a,uint32(k)))
if T^22342|(U^83)==0{goto g
}
V=int32(*_u16(a,uint32(d)))
n=c+82
W=int32(*_u8(a,uint32(n)))
if V^22339|(W^83)==0{goto h
}
X=int32(*_u16(a,uint32(d)))
Y=int32(*_u8(a,uint32(n)))
if X^16952|(Y^80)==0{goto i
}
Z=int32(*_u16(a,uint32(d)))
if Z==19778{goto j
}
aa=int32(*_u16(a,uint32(d)))
o=c+82
ab=int32(*_u8(a,uint32(o)))
if aa^20479|(ab^255)==0{goto k
}
p=c+83
ac=int32(*_u16(a,uint32(d)))
ad=int32(*_u8(a,uint32(o)))
if ac^18770|(ad^70)==0{goto l
}
ai=Fn11211(m,l0,p,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai!=1{goto m
}
al= *_i32(a,uint32(d))
if al==2771273{goto n
}
am= *_i32(a,uint32(d))
if am==704662861{goto o
}
an= *_i32(a,uint32(d))
if an==1297239878{goto p
}
ao= *_i32(a,uint32(d))
if ao==65536{goto q
}
t=c+84
u=Fn11211(m,l0,t,8)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if u!=8{goto c
}
aP= *_i64(a,uint32(d))
aQ=int64(*_u32(a,uint32(c+88)))
if aP^2314938624866516992|(aQ^176622093)!=0{goto c
}
b=10
a:m.G0=c+160
return b
b:return 0
d: *_i32(a,uint32(c)+64)=l1
Fn10898(m,0,8,9600243,c- -64)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
b=0
goto a
e:b=1
goto a
f:P=Fn11211(m,l0,c+83,5)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P!=5{goto r
}
aO= *_i64(a,uint32(d))
if aO==727905341920923785{b=3
goto a
}
g=0
Fn10898(m,g,2,8740223,g)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
b=g
goto a
r: *_i32(a,uint32(c))=l1
l=0
Fn10898(m,l,8,9600243,c)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
b=l
goto a
g:b=4
goto a
h:b=13
goto a
i:b=5
goto a
j:b=6
goto a
k:b=9
goto a
l:ae=Fn11211(m,l0,p,9)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae!=9{goto s
}
ah= *_i32(a,uint32(d)+8)
if ah==1346520407{goto t
}
r=0
u:b=r
goto a
s: *_i32(a,uint32(c)+16)=l1
q=0
Fn10898(m,q,8,9600243,c+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
b=q
goto a
t:r=18
goto u
m: *_i32(a,uint32(c)+48)=l1
s=0
Fn10898(m,s,8,9600243,c+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
b=s
goto a
n:b=7
goto a
o:b=8
goto a
p:b=14
goto a
q:b=17
goto a
c:aq=Fn11225(m,l0,0,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq!=0{goto v
}
*_i32(a,uint32(c)+92)=l0
as=Fn9068(m,c+92)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as==0{b=19
goto a
}
v:if u==8{goto w
}
v=0
aA=Fn8984(m,l0,v,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA!=0{goto x
}
*_i32(a,uint32(c)+32)=l1
Fn10898(m,0,8,9600243,c+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
b=v
goto a
y:aD=Fn8985(m,l0,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if aD!=0{goto z
}
w=0
x= *(*int32)(unsafe.Add(a,_consts[55]))
if x==w{b=w
goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[56]))
aG= *(*int32)(unsafe.Add(a,_consts[57]))
y=x
e=aG
f=0
i=aF
A:if i&4!=0{goto B
}
aH= *_i32(a,uint32(e)+16)
z=aH
A=e+32
B=f
C:aI=int32(*_u8(a,uint32(e)+8))
if aI!=0{goto D
}
C=i
E:D=y-1
if D!=0{y=D
e=A
f=B
i=C
goto A
}
b=0
goto a
w:au= *_i32(a,uint32(t))
if au==1887007846{goto F
}
G:ay=Fn8984(m,l0,0,1)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay==0{goto y
}
b=15
goto a
F:h=20
av= *_i32(a,uint32(d)+8)
if av==828795245{b=h
goto a
}
aw= *_i32(a,uint32(d)+8)
if aw==1667851624{b=h
goto a
}
ax= *_i32(a,uint32(d)+8)
if ax==2020173160{b=h
goto a
}
goto G
x:b=15
goto a
z:b=16
goto a
B:z=f
A=e+16
B=f+1
goto C
D:aJ= *_i32(a,uint32(e))
aK= *_i32(a,uint32(aJ)+12)
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if aL==0{b=z
goto a
}
aN= *(*int32)(unsafe.Add(a,_consts[56]))
C=aN
goto E
}
func Fn9279(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,ay,f,J,K,az,z,aA,aB,L,N,aC,A,B,e,C int32
var aD,O,aE,aF,P,Q,R,S,T,U,V,aG,aH,aI,c,aJ int32
var W,q,D,X,Y,aK,E,Z,aL,aa,aM,r,aN,ab,aO,aP int32
var aQ,h,i,aR,ac,aS,aT,aU,aV,s,aW,ad,aX,ae,b,aY int32
var aZ,af,j,F,G,t,a0,ag,g,a1,ah,k,l,a2,ai,a3 int32
var aj,ak,a4,a5,al,a6,n,o,a7,am,a8,a9,ba,u,an,bb int32
var bc,ao,bd,be,ap,bf,bg,d,bh,aq,v,H,ar,as,bi,I int32
var at,bj,au,bk,w,bl,av,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var aw,bv,p,x,bw,ax int64
y=0
ay=m.G0
f=ay-16
m.G0=f
*_i64(a,uint32(f)+8)=15
J= *_i32(a,uint32(l0)+28)
if uint32(J-3)<=4294967293{goto o
}
z=l0+48
aA=int32(*_u8(a,uint32(l0)+56))
if aA==6{goto p
}
L=1
N=Fn11520(m,z,L)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if N!=0{A=N
goto e
}
S=9
T=z
U=L
V=4
q:Fn11503(m,S,U,0,V,T)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b:m.G0=f+16
return
f:ae=0
b=Fn9274(m,B,e,ae,ae)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
x= *_i64(a,uint32(f)+8)
if x==2{goto r
}
j=b+20
F= *_i32(a,uint32(b)+16)
G=0
if F==G{g=G
goto g
}
t=F
s:a0=int32(*_u8(a,uint32(t+(j-1))))
if 46!=a0{goto t
}
g=j+t-1
g:if g==0{goto u
}
ah=j-g+F
k=ah-1
if x!=4{goto v
}
l=Fn11462(m,(ah+27)&-8)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
ai=l+20
if k!=0{goto w
}
x:a3=0
*_u8(a,uint32(ai+k))=uint8(a3)
aj=l
ak=262
y: *_i32(a,uint32(l1)+8)=ak
*_i32(a,uint32(l1))=aj
a4=int32(*_u8(a,uint32(b)+4))
if a4&64!=0{goto b
}
a5= *_i32(a,uint32(b))
al=a5-1
*_i32(a,uint32(b))=al
if al!=0{goto b
}
Fn11415(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
h:if uint64(p-16)<=18446744073709551600{goto z
}
if 14<uint64(p){goto i
}
if uint64(base.I64_popcnt(p))<2{goto i
}
Fn11511(m,2,8539562,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
A:bv= *_i64(a,uint32(f)+8)
p=bv
goto h
j:S=P
T=Q
U=R
V=0
goto q
o:K=1
Fn11502(m,K,2)
a=m.M
az=m.ExcPending
if az==0{P=K
Q=y
R=y
goto j
}
a:return
e:B=A+20
e= *_i32(a,uint32(A)+16)
if J==1{goto f
}
C=l0- -64
aD=int32(*_u8(a,uint32(l0)+72))
if aD==4{goto B
}
O=2
aE=Fn11526(m,C,f+8,O)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto A
}
P=9
Q=C
R=O
goto j
p:aB= *_i32(a,uint32(z))
A=aB
goto e
B:aw= *_i64(a,uint32(C))
*_i64(a,uint32(f)+8)=aw
p=aw
goto h
z:Fn11511(m,2,8539607,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
i:if p!=1{goto f
}
c=Fn11472(m,B,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
W=0
if e==W{goto c
}
q=c+e
D=W
C:X=D+(q-1)
if uint32(X)<uint32(c){goto D
}
Y=D-1
aK=int32(*_u8(a,uint32(X)))
if aK==47{D=Y
goto C
}
E=Y
E:Z=E+(q-1)
if uint32(Z)<uint32(c){goto F
}
aa=E-1
aM=int32(*_u8(a,uint32(Z)))
if aM!=47{E=aa
goto E
}
r=aa
G:aN=int32(*_u8(a,uint32(r+q)))
if aN!=47{goto H
}
ab=r-1
if uint32(c)<=uint32(q+ab){r=ab
goto G
}
aO=47
*_u16(a,uint32(c))=uint16(aO)
c:h=Fn37997(m,c)
a=m.M
if 2<=uint32(h){goto I
}
if h==0{goto J
}
aU=int32(*_u8(a,uint32(c)))
aV= *_i32(a,uint32(aU<<2)+uint32(_consts[58]))
s=aV
k: *_i32(a,uint32(l1))=s
aW= *_i32(a,uint32(s)+4)
if aW&64!=0{goto K
}
ad=262
L: *_i32(a,uint32(l1)+8)=ad
Fn11415(m,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
D:aQ=47
*_u16(a,uint32(c))=uint16(aQ)
goto c
F:aL=46
*_u16(a,uint32(c))=uint16(aL)
goto c
H:aP=0
*_u8(a,uint32(e+r+c+1))=uint8(aP)
goto c
I:i=Fn11465(m,h,1,24)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
ac=i+20
if h!=0{goto M
}
N:aS=0
*_u8(a,uint32(h+ac))=uint8(aS)
s=i
goto k
M:base.MemoryCopy(m,ac,c,h)
goto N
J:aT= *(*int32)(unsafe.Add(a,_consts[59]))
s=aT
goto k
K:ad=6
goto L
r: *_i32(a,uint32(l1))=b
aZ= *_i32(a,uint32(b)+4)
if aZ&64!=0{goto O
}
af=262
P: *_i32(a,uint32(l1)+8)=af
goto b
O:af=6
goto P
l:if ax==8{goto Q
}
bf=Fn13254(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bf
d=Fn11472(m,B,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
aq=0
if e==aq{goto d
}
v=d+e
H=aq
R:ar=H+(v-1)
if uint32(ar)<uint32(d){goto S
}
as=H-1
bi=int32(*_u8(a,uint32(ar)))
if bi==47{H=as
goto R
}
I=as
T:at=I+(v-1)
if uint32(at)<uint32(d){goto U
}
au=I-1
bk=int32(*_u8(a,uint32(at)))
if bk!=47{I=au
goto T
}
w=au
V:bl=int32(*_u8(a,uint32(w+v)))
if bl!=47{goto W
}
av=w-1
if uint32(d)<=uint32(v+av){w=av
goto V
}
bm=47
*_u16(a,uint32(d))=uint16(bm)
d:bp=int32(*_u8(a,uint32(d)))
if bp!=0{goto X
}
Y:Fn11415(m,d)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn11554(m,l1,8934327,8,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if g!=0{goto Z
}
m:Fn11554(m,l1,8934998,8,u)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
aa:a9=int32(*_u8(a,uint32(b)+4))
if a9&64==0{goto ab
}
ac:u=b
ax=x
an=y
goto l
v:n=g-j
o=Fn11462(m,(n+28)&-8)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
am=o+20
if n!=0{goto ad
}
ae:a8=0
*_u8(a,uint32(n+am))=uint8(a8)
bw= *_i64(a,uint32(f)+8)
u=o
ax=bw
an=k
goto l
t:ag=t-1
if ag!=0{t=ag
goto s
}
g=G
goto g
u:if x!=4{goto aa
}
a1= *(*int32)(unsafe.Add(a,_consts[59]))
aj=a1
ak=6
goto y
w:base.MemoryCopy(m,ai,g+1,k)
goto x
ad:base.MemoryCopy(m,am,j,n)
goto ae
ab:ba= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ba+1
goto ac
Q:bb=int32(*_u8(a,uint32(b)+4))
if bb&64!=0{goto n
}
bc= *_i32(a,uint32(b))
ao=bc-1
*_i32(a,uint32(b))=ao
if ao!=0{goto n
}
Fn11415(m,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
n: *_i32(a,uint32(l1))=u
be= *_i32(a,uint32(u)+4)
if be&64!=0{goto af
}
ap=262
ag: *_i32(a,uint32(l1)+8)=ap
goto b
af:ap=6
goto ag
S:bo=47
*_u16(a,uint32(d))=uint16(bo)
goto d
U:bj=46
*_u16(a,uint32(d))=uint16(bj)
goto d
W:bn=0
*_u8(a,uint32(e+w+d+1))=uint8(bn)
goto d
X:Fn11555(m,l1,8933809,7,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto Y
Z:Fn11556(m,l1,8744901,9,g+1,an)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto m
goto m
}
func Fn9489(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,G,H,I,J,K,L,N,O,p,e,P,Q,R int32
var r,f,s,S,T,t,u,l,v,U,V,c,W,d,w,X int32
var Y,x,g,Z,aa,ab,ac,y,ad,ae,af,ag,z,ah,ai,n int32
var aj,ak,al,am,h,an,ao,ap,aq,ar,as,at,i,au,av,aw int32
var j,ax,A,ay,az,aA,aB,o,aC,aD,aE,B,k,aF,aG,aH int32
var aI int32
var q,C,D,aJ,aK,aL,aM,aN,aO int64
_,_=S,U
E=m.G0
b=E-112
m.G0=b
*_i32(a,uint32(b)+96)=0
*_i64(a,uint32(b)+72)=0
F=1
*_u8(a,uint32(b)+71)=uint8(F)
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+32))=b+96
*_i32(a,uint32(b+28))=b+72
*_i32(a,uint32(b+24))=b+71
*_i32(a,uint32(b+20))=b+108
*_i32(a,uint32(b+16))=b+80
H= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b)+12)=b+100
*_i32(a,uint32(b)+8)=b+88
*_i32(a,uint32(b))=b+104
I=Fn11538(m,G,8391703,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto d
}
q= *_i64(a,uint32(b)+80)
if q<=0{goto g
}
L= *_i32(a,uint32(b)+72)
N= *_i32(a,uint32(b)+104)
O= *_i32(a,uint32(N))
C=4026531840
if uint64(C)<=uint64(q){goto h
}
D=q
i:p=base.I32_wrap_i64(D)
e=Fn11465(m,p,1,16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(O-8))
aJ= *_i64(a,uint32(b)+88)
R=m.G0
r=128
f=R-r
m.G0=f
base.MemoryFill(m,f,int32(0),r)
s=0
S=Fn14127(m,s,f,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
t=2147483647
if uint32(t)<=uint32(p){goto j
}
u=p
k:l=m.Gophper.Msg_receive(m,Q,e,u,aJ,L<<11&14336)
a=m.M
if l== -27{goto l
}
if 0<=l{c=l
goto m
}
n: *(*int32)(unsafe.Add(a,_consts[61]))=0-l
c= -1
m:m.G0=f+128
W= *_i32(a,uint32(b)+100)
d= *_i32(a,uint32(W))
w= *_i32(a,uint32(d)+24)
if 0<=c{goto o
}
if w!=0{goto p
}
Fn13804(m,d+8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(d)+16)=4
*_i64(a,uint32(d)+8)=0
q:aB= *_i32(a,uint32(b)+108)
o= *_i32(a,uint32(aB))
aC= *_i32(a,uint32(o)+24)
if aC!=0{goto r
}
Fn13804(m,o+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(o)+16)=2
s:B= *_i32(a,uint32(b)+96)
if B==0{goto b
}
k= *_i32(a,uint32(B))
aF= *_i32(a,uint32(k)+24)
if aF!=0{goto t
}
Fn13804(m,k+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(k)+16)=4
aO=int64(*(*int32)(unsafe.Add(a,_consts[61])))
*_i64(a,uint32(k)+8)=aO
b: *_i32(a,uint32(l1)+8)=2
c:Fn11415(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d:m.G0=b+112
return
a:return
g:Fn11511(m,4,9435437,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto d
h:D=C
goto i
j:u=t
goto k
l:base.MemoryFill(m,f,int32(0),int32(128))
v=0
U=Fn14127(m,v,f,v)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto n
o:if w!=0{goto u
}
Fn13804(m,d+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
aL= *_i64(a,uint32(e))
*_i32(a,uint32(d)+16)=4
*_i64(a,uint32(d)+8)=aL
v:x= *_i32(a,uint32(b)+96)
if x==0{goto e
}
g= *_i32(a,uint32(x))
Z= *_i32(a,uint32(g)+24)
if Z!=0{goto w
}
Fn13804(m,g+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(g)+16)=4
*_i64(a,uint32(g)+8)=0
e: *_i32(a,uint32(l1)+8)=3
ac=int32(*_u8(a,uint32(b)+71))
if ac==1{goto x
}
at= *_i32(a,uint32(b)+108)
i= *_i32(a,uint32(at))
au= *_i32(a,uint32(i)+24)
if au!=0{goto y
}
Fn13804(m,i+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
j=Fn11462(m,(c+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(j)+16)=c
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
A=j+20
if c!=0{goto z
}
A:ay=0
*_u8(a,uint32(A+c))=uint8(ay)
*_i32(a,uint32(i)+16)=262
*_i32(a,uint32(i)+8)=j
goto c
u:aK= *_i64(a,uint32(e))
Fn11616(m,d,aK)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto v
w:Fn11616(m,g,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto e
x:y=e+8
*_i32(a,uint32(b)+44)=y
ad=Fn9432(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+64)=ad
af=Fn9440(m,b+48,b+44,y+c,b- -64)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto B
}
am= *_i32(a,uint32(b)+108)
h= *_i32(a,uint32(am))
an= *_i32(a,uint32(h)+24)
if an!=0{goto C
}
Fn13804(m,h+8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aM= *_i64(a,uint32(b)+52)
*_i64(a,uint32(h)+12)=aM
aq= *_i32(a,uint32(b)+48)
*_i32(a,uint32(h)+8)=aq
f:ar= *_i32(a,uint32(b)+64)
Fn9433(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
B:z=0
Fn10898(m,z,2,9034526,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+108)
n= *_i32(a,uint32(ai))
aj= *_i32(a,uint32(n)+24)
if aj!=0{goto D
}
Fn13804(m,n+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(n)+16)=2
E: *_i32(a,uint32(l1)+8)=2
goto f
D:Fn11615(m,n,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto E
C:Fn11613(m,h,b+48)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto f
y:Fn11621(m,i,e+8,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
z:base.MemoryCopy(m,A,e+8,c)
goto A
p:Fn11616(m,d,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto q
r:Fn11615(m,o,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto s
t:aN=int64(*(*int32)(unsafe.Add(a,_consts[61])))
Fn11616(m,k,aN)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
goto b
}
func Fn9906(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ak,aZ,a0,a1,b,al,h,am,a2,w,an,a3,ao,ap,x,aq int32
var ar,as,i,p,a4,at,au,a5,l,y,j,a6,z,a7,av,a8 int32
var A,B,e,C,D,a9,E,q,aw,F,ax,G,r,H,ba,d int32
var ay,az,bb,aA,aB,c,aC,bc,I,aD,bd,be,J,aE,bf,aF int32
var f,K,L,bg,N,s,aG,O,aH,P,t,Q,bh,n,bi,aI int32
var aJ,bj,R,bk,bl,S,T,U,bm,V,aK,bn,bo,aL,bp,aM int32
var aN,bq,W,br,X,aO,bs,bt,aP,bu,aQ,aR,aS,bv,Y,bw int32
var g,Z,aa,bx,ab,u,aT,ac,aU,ad,v,ae,by,o,bz,aV int32
var aW,bA,af,bB,bC,ag,ah,aX,aY,bD,ai,bE,k,aj int32
ak=0
aZ= *(*int32)(unsafe.Add(a,_consts[62]))
switch aZ-1{case 0:goto x
default:aj=ak
case 3:goto c
}
d:return aj
c:a1=m.G0
b=a1-128
m.G0=b
al=9335841
h=base.I32_popcnt(l0)
if h!=1{w=al
goto e
}
am=base.I32_ctz(l0)
if 5<uint32(am){w=al
goto e
}
a2= *_i32(a,uint32(am<<2)+uint32(_consts[63]))
w=a2
e: *_i32(a,uint32(b)+112)=w
an=0
Fn9927(m,an,10,an,9569595,b+112)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ao=9232579
ap=Fn9905(m,ao,b+124)
a=m.M
if ap!=0{l=ap
y=ao
goto f
}
x= *(*int32)(unsafe.Add(a,_consts[64]))
if l0!=16{goto g
}
if x&16==0{goto g
}
i=9302690
h: *_i32(a,uint32(b)+96)=i
p=0
Fn9927(m,p,7,p,9565467,b+96)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
at=Fn9905(m,i,b+124)
a=m.M
if at!=0{l=at
y=i
goto f
}
*_i32(a,uint32(b))=i
au=0
Fn9927(m,au,7,au,8844349,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if l1==0{k=p
goto b
}
*_i32(a,uint32(l1))=0
k=p
b:m.G0=b+128
aj=k
goto d
x:a0=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if a0&36==0{aj=ak
goto d
}
goto c
a:return 0
f:j= *(*int32)(unsafe.Add(a,_consts[65]))
if j!=0{goto y
}
z:z=0
Fn9927(m,z,7,z,8844401,z)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
av=1
if l1==0{k=av
goto b
}
a8=Fn37997(m,l)
a=m.M
A=a8+1
B=Fn38022(m,A)
a=m.M
if B==0{goto i
}
if A==0{goto i
}
base.MemoryCopy(m,B,l,A)
i: *_i32(a,uint32(l1))=B
k=av
goto b
g:if l0!=32{goto A
}
if x&32!=0{i=9308402
goto h
}
A:aq=9232579
if int32(uint32(x&4)>>2)!=0{goto B
}
ar=aq
C:if l0!=4{goto D
}
as=ar
E:i=as
goto h
B:ar=9247112
goto C
D:as=aq
goto E
F:e=l
C=0-l
G:D=int32(*_u8(a,uint32(e)))
if uint32(D-9)<5{goto j
}
if D==32{goto j
}
if D==0{goto H
}
E=Fn37997(m,e)
a=m.M
if E<2{goto I
}
q=e+E-1
J:aw=int32(*_u8(a,uint32(q)))
if base.B2i32(5<=uint32(aw-9))&base.B2i32(aw!=32)!=0{goto K
}
F=q-1
if uint32(e)<uint32(F){q=F
goto J
}
G=F+1
k:r=G+C
H=Fn38022(m,r+1)
a=m.M
if r!=0{goto L
}
M:ba=0
*_u8(a,uint32(H+r))=uint8(ba)
d=H
N:ay=44
az=Fn37989(m,j,ay)
a=m.M
bb=int32(*_u8(a,uint32(az)))
if bb==ay{goto O
}
aA=0
P:if aA!=0{goto Q
}
g=j
Z=0-j
R:aa=int32(*_u8(a,uint32(g)))
if uint32(aa-9)<5{goto l
}
if aa==32{goto l
}
if aa==0{goto S
}
ab=Fn37997(m,g)
a=m.M
if ab<2{goto T
}
u=g+ab-1
U:aT=int32(*_u8(a,uint32(u)))
if base.B2i32(5<=uint32(aT-9))&base.B2i32(aT!=32)!=0{goto V
}
ac=u-1
if uint32(g)<uint32(ac){u=ac
goto U
}
ad=ac+1
m:v=ad+Z
ae=Fn38022(m,v+1)
a=m.M
if v!=0{goto W
}
X:by=0
*_u8(a,uint32(ae+v))=uint8(by)
o=ae
Y:bz=Fn37990(m,o,d)
a=m.M
if bz==0{goto Z
}
Fn38023(m,o)
a=m.M
aX=9335841
if h!=1{ai=aX
goto n
}
aY=base.I32_ctz(l0)
if 5<uint32(aY){ai=aX
goto n
}
bD= *_i32(a,uint32(aY<<2)+uint32(_consts[63]))
ai=bD
n: *_i32(a,uint32(b)+40)=ai
*_i32(a,uint32(b)+36)=y
*_i32(a,uint32(b)+32)=d
Fn9927(m,0,3,9241121,9569657,b+32)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aa:Fn38023(m,d)
a=m.M
k=0
goto b
y:a6=int32(*_u8(a,uint32(j)))
if a6!=0{goto F
}
goto z
K:G=q+1
goto k
j:ax=1
e=e+ax
C=C-ax
goto G
H:a9=Fn37993(m,9844351)
a=m.M
d=a9
goto N
I:G=e+E
goto k
L:base.MemoryCopy(m,H,e,r)
goto M
o:Fn38023(m,d)
a=m.M
k=1
goto b
O:aA=az
goto P
Q:aB=9335841
c=Fn38022(m,8)
a=m.M
*_i64(a,uint32(c))=0
if h!=1{I=aB
goto p
}
aC=base.I32_ctz(l0)
if 5<uint32(aC){I=aB
goto p
}
bc= *_i32(a,uint32(aC<<2)+uint32(_consts[63]))
I=bc
p: *_i32(a,uint32(b)+80)=I
aD=0
Fn9927(m,aD,10,9191089,9569525,b+80)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn9870(m,9510910,j,c,-1)
a=m.M
be= *_i32(a,uint32(c))
if 0<be{goto ab
}
ac:W=0
br= *_i32(a,uint32(c))
if W<br{goto ad
}
ae:aQ= *_i32(a,uint32(c)+4)
if aQ!=0{goto af
}
ag:Fn38023(m,c)
a=m.M
aR=9335841
if h!=1{Y=aR
goto q
}
aS=base.I32_ctz(l0)
if 5<uint32(aS){Y=aR
goto q
}
bv= *_i32(a,uint32(aS<<2)+uint32(_consts[63]))
Y=bv
q: *_i32(a,uint32(b)+72)=Y
*_i32(a,uint32(b)+68)=y
*_i32(a,uint32(b)+64)=d
Fn9927(m,0,3,9241103,9569771,b- -64)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto aa
ab:J=aD
aE=0
ah:bf= *_i32(a,uint32(c)+4)
aF= *_i32(a,uint32(bf+J))
f=aF
K=0-aF
ai:L=int32(*_u8(a,uint32(f)))
if uint32(L-9)<5{goto r
}
if L==32{goto r
}
if L==0{goto aj
}
N=Fn37997(m,f)
a=m.M
if N<2{goto ak
}
s=f+N-1
al:aG=int32(*_u8(a,uint32(s)))
if base.B2i32(5<=uint32(aG-9))&base.B2i32(aG!=32)!=0{goto am
}
O=s-1
if uint32(f)<uint32(O){s=O
goto al
}
P=O+1
s:t=P+K
Q=Fn38022(m,t+1)
a=m.M
if t!=0{goto an
}
ao:bh=0
*_u8(a,uint32(Q+t))=uint8(bh)
n=Q
ap:bi=Fn37990(m,n,d)
a=m.M
if bi==0{goto aq
}
Fn38023(m,n)
a=m.M
aN=aE+1
bq= *_i32(a,uint32(c))
if aN<bq{J=J+4
aE=aN
goto ah
}
goto ac
am:P=s+1
goto s
r:aH=1
f=f+aH
K=K-aH
goto ai
aj:bg=Fn37993(m,9844351)
a=m.M
n=bg
goto ap
ak:P=f+N
goto s
an:base.MemoryCopy(m,Q,f,t)
goto ao
aq:aI=9335841
if h!=1{R=aI
goto t
}
aJ=base.I32_ctz(l0)
if 5<uint32(aJ){R=aI
goto t
}
bj= *_i32(a,uint32(aJ<<2)+uint32(_consts[63]))
R=bj
t: *_i32(a,uint32(b)+56)=R
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=d
Fn9927(m,0,10,9277078,9569893,b+48)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if l1!=0{goto ar
}
as:Fn38023(m,n)
a=m.M
U=0
bm= *_i32(a,uint32(c))
if U<bm{goto at
}
au:aM= *_i32(a,uint32(c)+4)
if aM!=0{goto av
}
aw:Fn38023(m,c)
a=m.M
goto o
ar:bl=Fn37997(m,d)
a=m.M
S=bl+1
T=Fn38022(m,S)
a=m.M
if T==0{goto u
}
if S==0{goto u
}
base.MemoryCopy(m,T,d,S)
u: *_i32(a,uint32(l1))=T
goto as
at:V=U
aK=U
ax:bn= *_i32(a,uint32(c)+4)
bo= *_i32(a,uint32(bn+V))
Fn38023(m,bo)
a=m.M
aL=aK+1
bp= *_i32(a,uint32(c))
if aL<bp{V=V+4
aK=aL
goto ax
}
goto au
av:Fn38023(m,aM)
a=m.M
goto aw
ad:X=W
aO=W
ay:bs= *_i32(a,uint32(c)+4)
bt= *_i32(a,uint32(bs+X))
Fn38023(m,bt)
a=m.M
aP=aO+1
bu= *_i32(a,uint32(c))
if aP<bu{X=X+4
aO=aP
goto ay
}
goto ae
af:Fn38023(m,aQ)
a=m.M
goto ag
V:ad=u+1
goto m
l:aU=1
g=g+aU
Z=Z-aU
goto R
S:bx=Fn37993(m,9844351)
a=m.M
o=bx
goto Y
T:ad=g+ab
goto m
W:base.MemoryCopy(m,ae,g,v)
goto X
Z:aV=9335841
if h!=1{af=aV
goto v
}
aW=base.I32_ctz(l0)
if 5<uint32(aW){af=aV
goto v
}
bA= *_i32(a,uint32(aW<<2)+uint32(_consts[63]))
af=bA
v: *_i32(a,uint32(b)+24)=af
*_i32(a,uint32(b)+20)=o
*_i32(a,uint32(b)+16)=d
Fn9927(m,0,10,9277078,9569893,b+16)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if l1!=0{goto az
}
aA:Fn38023(m,o)
a=m.M
goto o
az:bC=Fn37997(m,d)
a=m.M
ag=bC+1
ah=Fn38022(m,ag)
a=m.M
if ah==0{goto w
}
if ag==0{goto w
}
base.MemoryCopy(m,ah,d,ag)
w: *_i32(a,uint32(l1))=ah
goto aA
}
func Fn10010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var B,R,b,S,c,T,g,U,V,C,W,h,i,X,Y,j int32
var Z,aa,D,ab,k,l,E,F,ac,e,n,ad,ae,af,ag,o int32
var ah,ai,G,aj,p,q,H,ak,I,al,am,J,an,K,ao,r int32
var ap,aq,L,ar,s,t,u,as,at,au,av,v,aw,ax,N,ay int32
var w,x,az,aA,aB,aC,aD,aE,aF,aG,aH,y,aI,aJ,O,aK int32
var z,A,f,aL,P,aM,aN,Q,aO,d int32
B=0
R=m.G0
b=R-128
m.G0=b
S=Fn37997(m,l1)
a=m.M
c=Fn37984(m,l1,58,S+1)
a=m.M
if c==0{goto d
}
if l1==c{goto l
}
if uint32(c)<=uint32(l1){goto e
}
X=int32(*_u8(a,uint32(c-1)))
if X!=47{goto e
}
Y= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=Y
j=Fn9949(m,9570875,b+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0))=16
aa= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=aa
D= *_i32(a,uint32(l0)+8)
if D!=0{goto m
}
n:ab=Fn37997(m,j)
a=m.M
k=ab+1
l=Fn38022(m,k)
a=m.M
if l==0{goto f
}
if k==0{goto f
}
base.MemoryCopy(m,l,j,k)
f: *_i32(a,uint32(l0)+8)=l
Fn38023(m,j)
a=m.M
d=B
b:m.G0=b+128
return d
d:d=1
goto b
l:T= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=T
g=Fn9949(m,9570976,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0))=16
V= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=V
C= *_i32(a,uint32(l0)+8)
if C!=0{goto o
}
p:W=Fn37997(m,g)
a=m.M
h=W+1
i=Fn38022(m,h)
a=m.M
if i==0{goto g
}
if h==0{goto g
}
base.MemoryCopy(m,i,g,h)
g: *_i32(a,uint32(l0)+8)=i
Fn38023(m,g)
a=m.M
d=B
goto b
a:return 0
o:Fn38023(m,C)
a=m.M
goto p
e:E=45
F=Fn37989(m,c,E)
a=m.M
ac=int32(*_u8(a,uint32(F)))
if ac==E{goto q
}
e=0
r:if e==0{goto s
}
K=c+1
if K==e{goto t
}
u=Fn37981(m,K,b+124,10)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+124)
au=int32(*_u8(a,uint32(at)))
if au!=45{goto u
}
az=int32(*_u8(a,uint32(e)+1))
if az!=69{goto c
}
aA=int32(*_u8(a,uint32(e)+2))
if aA!=79{goto c
}
aB=int32(*_u8(a,uint32(e)+3))
if aB!=70{goto c
}
aC=int32(*_u8(a,uint32(e)+4))
if aC!=0{goto c
}
f=1073741824
v:if f<u{goto w
}
*_i32(a,uint32(l2))=c-l1
*_i32(a,uint32(l3))=u
*_i32(a,uint32(l4))=f
goto d
m:Fn38023(m,D)
a=m.M
goto n
q:e=F
goto r
s:n=Fn37981(m,c+1,b+124,10)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+124)
af=int32(*_u8(a,uint32(ae)))
if af!=0{goto x
}
H=0
if n<=H{goto y
}
*_i32(a,uint32(l2))=c-l1
*_i32(a,uint32(l3))=n
*_i32(a,uint32(l4))=n
goto d
x:ag= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=ag
o=Fn9949(m,9571185,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0))=16
ai= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=ai
G= *_i32(a,uint32(l0)+8)
if G!=0{goto z
}
A:aj=Fn37997(m,o)
a=m.M
p=aj+1
q=Fn38022(m,p)
a=m.M
if q==0{goto h
}
if p==0{goto h
}
base.MemoryCopy(m,q,o,p)
h: *_i32(a,uint32(l0)+8)=q
Fn38023(m,o)
a=m.M
d=0
goto b
z:Fn38023(m,G)
a=m.M
goto A
y:ak= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+32)=ak
I=Fn9949(m,9571458,b+32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l0))=16
am= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=am
J= *_i32(a,uint32(l0)+8)
if J!=0{goto B
}
C:an=Fn37993(m,I)
a=m.M
*_i32(a,uint32(l0)+8)=an
Fn38023(m,I)
a=m.M
d=H
goto b
B:Fn38023(m,J)
a=m.M
goto C
t:ao= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+68)=l1
*_i32(a,uint32(b)+64)=ao
r=Fn9949(m,9571358,b- -64)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0))=16
aq= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=aq
L= *_i32(a,uint32(l0)+8)
if L!=0{goto D
}
E:ar=Fn37997(m,r)
a=m.M
s=ar+1
t=Fn38022(m,s)
a=m.M
if t==0{goto i
}
if s==0{goto i
}
base.MemoryCopy(m,t,r,s)
i: *_i32(a,uint32(l0)+8)=t
Fn38023(m,r)
a=m.M
d=0
goto b
D:Fn38023(m,L)
a=m.M
goto E
u:av= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+116)=c
*_i32(a,uint32(b)+112)=av
v=Fn9949(m,9571229,b+112)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0))=16
ax= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=ax
N= *_i32(a,uint32(l0)+8)
if N!=0{goto F
}
G:ay=Fn37997(m,v)
a=m.M
w=ay+1
x=Fn38022(m,w)
a=m.M
if x==0{goto j
}
if w==0{goto j
}
base.MemoryCopy(m,x,v,w)
j: *_i32(a,uint32(l0)+8)=x
Fn38023(m,v)
a=m.M
d=0
goto b
F:Fn38023(m,N)
a=m.M
goto G
c:aD=Fn37981(m,e+1,b+124,10)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+124)
aG=int32(*_u8(a,uint32(aF)))
if aG==0{f=aD
goto v
}
aH= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+100)=c
*_i32(a,uint32(b)+96)=aH
y=Fn9949(m,9571279,b+96)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0))=16
aJ= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=aJ
O= *_i32(a,uint32(l0)+8)
if O!=0{goto H
}
I:aK=Fn37997(m,y)
a=m.M
z=aK+1
A=Fn38022(m,z)
a=m.M
if A==0{goto k
}
if z==0{goto k
}
base.MemoryCopy(m,A,y,z)
k: *_i32(a,uint32(l0)+8)=A
Fn38023(m,y)
a=m.M
d=0
goto b
H:Fn38023(m,O)
a=m.M
goto I
w:aL= *_i32(a,uint32(l5<<2)+uint32(_consts[66]))
*_i32(a,uint32(b)+92)=c
*_i32(a,uint32(b)+88)=f
*_i32(a,uint32(b)+84)=u
*_i32(a,uint32(b)+80)=aL
P=Fn9949(m,9571601,b+80)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0))=16
aN= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=aN
Q= *_i32(a,uint32(l0)+8)
if Q!=0{goto J
}
K:aO=Fn37993(m,P)
a=m.M
*_i32(a,uint32(l0)+8)=aO
Fn38023(m,P)
a=m.M
d=0
goto b
J:Fn38023(m,Q)
a=m.M
goto K
}
func Fn10204(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,cG,b,cH,bn,cI,cJ,cK,cL,cM,bo,c,E,aj,ak,cN int32
var cO,bp,F,cP,bq,br,al,am,cQ,cR,cS,cT,bs,bt,cU,cV int32
var cW,G,cX,bu,cY,cZ,bv,bw,bx,t,by,bz,bA,w,d,H int32
var an,ao,c0,c1,bB,I,c2,bC,bD,ap,aq,c3,c4,c5,c6,bE int32
var c7,bF,e,J,ar,as,c8,c9,bG,K,da,bH,bI,at,au,db int32
var dc,dd,de,df,bJ,av,C,dg,f,dh,aw,ax,bK,di,dj,bL int32
var L,dk,bM,bN,ay,az,dl,dm,bO,dn,do,g,dp,bP,x,aA int32
var aB,dq,dr,bQ,N,ds,bR,bS,aC,aD,dt,du,dv,dw,dx,dy int32
var h,O,aE,aF,dz,dA,bT,P,dB,bU,bV,aG,aH,dC,dD,dE int32
var dF,i,Q,aI,aJ,dG,dH,bW,R,dI,bX,bY,aK,aL,dJ,dK int32
var dL,dM,bZ,dN,j,S,aM,aN,dO,dP,b0,T,dQ,b1,b2,aO int32
var aP,dR,dS,dT,dU,b3,dV,U,V,b4,dW,dX,dY,dZ,aQ,D int32
var b5,d0,b6,u,d1,k,y,d2,aR,aS,d3,d4,b7,W,d5,b8 int32
var b9,aT,aU,d6,d7,d8,d9,ea,ca,cb,l,X,aV,aW,eb,ec int32
var cc,Y,ed,cd,ce,aX,aY,ee,ef,eg,eh,n,Z,aZ,a0,ei int32
var ej,cf,aa,ek,cg,ch,a1,a2,el,em,en,eo,ab,ac,ci,o int32
var ep,a3,a4,cj,eq,er,ck,ad,es,cl,cm,a5,a6,et,eu,cn int32
var ev,ew,ae,ex,v,ey,p,ez,a7,a8,co,eA,eB,cp,af,eC int32
var cq,cr,a9,ba,eD,eE,cs,eF,eG,q,z,bb,bc,eH,eI,ct int32
var ag,eJ,cu,cv,bd,be,eK,eL,eM,eN,r,eO,bf,bg,cw,eP int32
var eQ,cx,ah,eR,cy,cz,bh,bi,eS,eT,cA,eU,eV,cB,eW,cC int32
var eX,s,A,bj,bk,eY,eZ,cD,ai,e0,cE,cF,bl,bm,e1,e2 int32
var e3,e4,e5,e6,e7,e8,e9,fa,fb,fc,fd int32
var fe,ff,fg,fh,fi,fj,fk int64
B=0
cG=m.G0
b=cG-144
m.G0=b
cH= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(b)+136)=cH
fe= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(b)+128)=fe
ff= *(*int64)(unsafe.Add(a,_consts[69]))
*_i64(a,uint32(b)+120)=ff
fg= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+96)=fg
fh= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+104)=fh
fi= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+112)=fi
bn=Fn9973(m,b+96,B)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
fj= *_i64(a,uint32(l1)+88)
fk= *(*int64)(unsafe.Add(a,_consts[70]))
*_f64(a,uint32(b)+80)=base.F64_div(base.F64_convert_i64_u(fj-fk),float64(1e+09))
Fn9948(m,b+120,9608831,b+80)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+64)=cK
Fn9948(m,b+120,9603936,b- -64)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=int32(*_u16(a,uint32(l1)+28))
if 2<=uint32(cM){goto O
}
P: *_i32(a,uint32(b)+48)=bn
Fn9948(m,b+120,9560468,b+48)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn38023(m,bn)
a=m.M
cW=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if cW!=1{goto c
}
G=int32(*_u16(a,uint32(l1)+30))
if G==0{goto c
}
cX= *_i32(a,uint32(l1)+32)
bu=cX+G<<5
cY= *_i32(a,uint32(bu-8))
if cY!=0{goto Q
}
bx=G
R:t=16
by=bx
bz=B
bA=B
w=B
S:if bz!=0{goto T
}
U:bE= *_i32(a,uint32(l1)+32)
c7= *_i32(a,uint32(bE+t+8))
if c7==0{goto V
}
bF=0
e=b+120
J=3
ar= *_i32(a,uint32(e)+4)
if ar==bF{goto d
}
as= *_i32(a,uint32(e))
if as==0{goto d
}
if uint32(ar-1)<uint32(J+as){goto d
}
c8= *_i32(a,uint32(e)+8)
at=c8
au=as
u:base.MemoryCopy(m,at+au,int32(9490605),J)
db= *_i32(a,uint32(e)+8)
dc= *_i32(a,uint32(e))
dd=0
*_u8(a,uint32(db+dc+J))=uint8(dd)
de= *_i32(a,uint32(e))
*_i32(a,uint32(e))=de+J
df= *_i32(a,uint32(l1)+32)
bJ=df
av=bF
C=1
W:dg= *_i32(a,uint32(t+bJ-16))
if dg==0{goto v
}
f=b+120
dh=36
aw= *_i32(a,uint32(f)+4)
if aw==0{goto e
}
ax= *_i32(a,uint32(f))
if ax==0{goto e
}
bK=1
if uint32(aw-bK)<uint32(ax+bK){goto e
}
di= *_i32(a,uint32(f)+8)
ay=di
az=ax
w: *_u8(a,uint32(ay+az))=uint8(dh)
dl= *_i32(a,uint32(f)+8)
dm= *_i32(a,uint32(f))
bO=1
dn=0
*_u8(a,uint32(dl+dm+bO))=uint8(dn)
do= *_i32(a,uint32(f))
*_i32(a,uint32(f))=do+bO
g=b+120
dp= *_i32(a,uint32(l1)+32)
bP= *_i32(a,uint32(dp+t-16))
x= *_i32(a,uint32(bP)+16)
aA= *_i32(a,uint32(g)+4)
if aA==0{goto f
}
aB= *_i32(a,uint32(g))
if aB==0{goto f
}
if uint32(aA-1)<uint32(x+aB){goto f
}
dq= *_i32(a,uint32(g)+8)
aC=dq
aD=aB
x:if x!=0{goto X
}
Y:dt= *_i32(a,uint32(g)+8)
du= *_i32(a,uint32(g))
dv=0
*_u8(a,uint32(dt+du+x))=uint8(dv)
dw= *_i32(a,uint32(g))
*_i32(a,uint32(g))=dw+x
if C==0{goto y
}
dx= *_i32(a,uint32(l1)+32)
dy= *_i32(a,uint32(dx+t+8))
if dy!=0{goto y
}
h=b+120
O=4
aE= *_i32(a,uint32(h)+4)
if aE==0{goto g
}
aF= *_i32(a,uint32(h))
if aF==0{goto g
}
if uint32(aE-1)<uint32(O+aF){goto g
}
dz= *_i32(a,uint32(h)+8)
aG=dz
aH=aF
z:base.MemoryCopy(m,aG+aH,int32(9611024),O)
dC= *_i32(a,uint32(h)+8)
dD= *_i32(a,uint32(h))
dE=0
*_u8(a,uint32(dC+dD+O))=uint8(dE)
dF= *_i32(a,uint32(h))
*_i32(a,uint32(h))=dF+O
v:bZ= *_i32(a,uint32(l1)+32)
dN= *_i32(a,uint32(bZ+t+8))
if dN==0{goto Z
}
j=b+120
S=9
aM= *_i32(a,uint32(j)+4)
if aM==0{goto h
}
aN= *_i32(a,uint32(j))
if aN==0{goto h
}
if uint32(aM-1)<uint32(S+aN){goto h
}
dO= *_i32(a,uint32(j)+8)
aO=dO
aP=aN
A:base.MemoryCopy(m,aO+aP,int32(9560557),S)
dR= *_i32(a,uint32(j)+8)
dS= *_i32(a,uint32(j))
dT=0
*_u8(a,uint32(dR+dS+S))=uint8(dT)
dU= *_i32(a,uint32(j))
*_i32(a,uint32(j))=dU+S
b3= *_i32(a,uint32(l1)+32)
dV=int32(*_u8(a,uint32(b3+t)))
if dV!=0{U=b3
V=1
goto B
}
ab=av
ac=w
i:ci=by-1
if ci!=0{t=t+32
by=ci
bz=ab
bA=C
w=ac
goto S
}
if C==0{goto c
}
o=b+120
ep=41
a3= *_i32(a,uint32(o)+4)
if a3==0{goto j
}
a4= *_i32(a,uint32(o))
if a4==0{goto j
}
cj=1
if uint32(a3-cj)<uint32(a4+cj){goto j
}
eq= *_i32(a,uint32(o)+8)
a5=eq
a6=a4
C: *_u8(a,uint32(a5+a6))=uint8(ep)
et= *_i32(a,uint32(o)+8)
eu= *_i32(a,uint32(o))
cn=1
ev=0
*_u8(a,uint32(et+eu+cn))=uint8(ev)
ew= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ew+cn
c:ae= *_i32(a,uint32(l1)+12)
if ae==0{goto b
}
ex= *_i32(a,uint32(l1)+16)
if ex==16{goto aa
}
s=b+120
A= *_i32(a,uint32(ae)+16)
bj= *_i32(a,uint32(s)+4)
if bj==0{goto k
}
bk= *_i32(a,uint32(s))
if bk==0{goto k
}
if uint32(bj-1)<uint32(A+bk){goto k
}
eY= *_i32(a,uint32(s)+8)
bl=eY
bm=bk
D:if A!=0{goto ab
}
ac:e1= *_i32(a,uint32(s)+8)
e2= *_i32(a,uint32(s))
e3=0
*_u8(a,uint32(e1+e2+A))=uint8(e3)
e4= *_i32(a,uint32(s))
*_i32(a,uint32(s))=e4+A
b:e5= *_i32(a,uint32(l1)+72)
e6= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(b)+20)=e6
*_i32(a,uint32(b)+16)=e5+20
Fn9948(m,b+120,9770375,b+16)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8= *_i32(a,uint32(l0))
e9= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b))=e9
Fn9881(m,e8,8635152,b)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
fb= *_i32(a,uint32(l0))
Fn9882(m,fb)
a=m.M
fc=m.ExcPending
if fc==0{fd= *_i32(a,uint32(b)+128)
Fn38023(m,fd)
a=m.M
m.G0=b+144
return
}
a:return
O:bo=B
ad:c=b+120
E=2
aj= *_i32(a,uint32(c)+4)
if aj==0{goto l
}
ak= *_i32(a,uint32(c))
if ak==0{goto l
}
if uint32(aj-1)<uint32(E+ak){goto l
}
cN= *_i32(a,uint32(c)+8)
al=cN
am=ak
E:base.MemoryCopy(m,al+am,int32(9718109),E)
cQ= *_i32(a,uint32(c)+8)
cR= *_i32(a,uint32(c))
cS=0
*_u8(a,uint32(cQ+cR+E))=uint8(cS)
cT= *_i32(a,uint32(c))
*_i32(a,uint32(c))=cT+E
bs=1
bt=bo+bs
cU=int32(*_u16(a,uint32(l1)+28))
if uint32(bt)<uint32(int32(uint32(cU)>>(uint(bs)%32))){bo=bt
goto ad
}
goto P
l:cO= *_i32(a,uint32(c)+8)
bp=1026
F=Fn38025(m,cO,aj+bp)
a=m.M
*_i32(a,uint32(c)+8)=F
cP= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=cP+bp
bq= *_i32(a,uint32(c))
if bq!=0{al=F
am=bq
goto E
}
br=0
*_u8(a,uint32(F))=uint8(br)
al=F
am=br
goto E
Q:cZ=int32(*_u8(a,uint32(bu-16)))
bv=0
bw=G-base.B2i32(cZ==bv)
if bw==bv{goto c
}
bx=bw
goto R
T:d=b+120
H=2
an= *_i32(a,uint32(d)+4)
if an==0{goto m
}
ao= *_i32(a,uint32(d))
if ao==0{goto m
}
if uint32(an-1)<uint32(H+ao){goto m
}
c0= *_i32(a,uint32(d)+8)
ap=c0
aq=ao
F:base.MemoryCopy(m,ap+aq,int32(9716809),H)
c3= *_i32(a,uint32(d)+8)
c4= *_i32(a,uint32(d))
c5=0
*_u8(a,uint32(c3+c4+H))=uint8(c5)
c6= *_i32(a,uint32(d))
*_i32(a,uint32(d))=c6+H
goto U
m:c1= *_i32(a,uint32(d)+8)
bB=1026
I=Fn38025(m,c1,an+bB)
a=m.M
*_i32(a,uint32(d)+8)=I
c2= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=c2+bB
bC= *_i32(a,uint32(d))
if bC!=0{ap=I
aq=bC
goto F
}
bD=0
*_u8(a,uint32(I))=uint8(bD)
ap=I
aq=bD
goto F
V:bJ=bE
av=1
C=bA
goto W
d:c9= *_i32(a,uint32(e)+8)
bG=1027
K=Fn38025(m,c9,ar+bG)
a=m.M
*_i32(a,uint32(e)+8)=K
da= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=da+bG
bH= *_i32(a,uint32(e))
if bH!=0{at=K
au=bH
goto u
}
bI=0
*_u8(a,uint32(K))=uint8(bI)
at=K
au=bI
goto u
e:dj= *_i32(a,uint32(f)+8)
bL=1025
L=Fn38025(m,dj,aw+bL)
a=m.M
*_i32(a,uint32(f)+8)=L
dk= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=dk+bL
bM= *_i32(a,uint32(f))
if bM!=0{ay=L
az=bM
goto w
}
bN=0
*_u8(a,uint32(L))=uint8(bN)
ay=L
az=bN
goto w
f:dr= *_i32(a,uint32(g)+8)
bQ=x+1024
N=Fn38025(m,dr,aA+bQ)
a=m.M
*_i32(a,uint32(g)+8)=N
ds= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=ds+bQ
bR= *_i32(a,uint32(g))
if bR!=0{aC=N
aD=bR
goto x
}
bS=0
*_u8(a,uint32(N))=uint8(bS)
aC=N
aD=bS
goto x
X:base.MemoryCopy(m,aC+aD,bP+20,x)
goto Y
y:i=b+120
Q=3
aI= *_i32(a,uint32(i)+4)
if aI==0{goto n
}
aJ= *_i32(a,uint32(i))
if aJ==0{goto n
}
if uint32(aI-1)<uint32(Q+aJ){goto n
}
dG= *_i32(a,uint32(i)+8)
aK=dG
aL=aJ
G:base.MemoryCopy(m,aK+aL,int32(9611202),Q)
dJ= *_i32(a,uint32(i)+8)
dK= *_i32(a,uint32(i))
dL=0
*_u8(a,uint32(dJ+dK+Q))=uint8(dL)
dM= *_i32(a,uint32(i))
*_i32(a,uint32(i))=dM+Q
goto v
g:dA= *_i32(a,uint32(h)+8)
bT=1028
P=Fn38025(m,dA,aE+bT)
a=m.M
*_i32(a,uint32(h)+8)=P
dB= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=dB+bT
bU= *_i32(a,uint32(h))
if bU!=0{aG=P
aH=bU
goto z
}
bV=0
*_u8(a,uint32(P))=uint8(bV)
aG=P
aH=bV
goto z
n:dH= *_i32(a,uint32(i)+8)
bW=1027
R=Fn38025(m,dH,aI+bW)
a=m.M
*_i32(a,uint32(i)+8)=R
dI= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=dI+bW
bX= *_i32(a,uint32(i))
if bX!=0{aK=R
aL=bX
goto G
}
bY=0
*_u8(a,uint32(R))=uint8(bY)
aK=R
aL=bY
goto G
B:if C==0{aQ=U
D=w
goto H
}
b4=t+U
dW= *_i32(a,uint32(b4-16))
if dW!=0{goto ae
}
af: *_i32(a,uint32(b)+32)=w
Fn9948(m,b+120,9611003,b+32)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(l1)+32)
aQ=dZ
D=w+1
H:b5=t+aQ
d0=int32(*_u8(a,uint32(b5)))
if d0!=0{goto ag
}
n=b+120
Z=3
aZ= *_i32(a,uint32(n)+4)
if aZ==0{goto o
}
a0= *_i32(a,uint32(n))
if a0==0{goto o
}
if uint32(aZ-1)<uint32(Z+a0){goto o
}
ei= *_i32(a,uint32(n)+8)
a1=ei
a2=a0
I:base.MemoryCopy(m,a1+a2,int32(9335120),Z)
el= *_i32(a,uint32(n)+8)
em= *_i32(a,uint32(n))
en=0
*_u8(a,uint32(el+em+Z))=uint8(en)
eo= *_i32(a,uint32(n))
*_i32(a,uint32(n))=eo+Z
ab=V
ac=D
goto i
Z:U=bZ
V=av
goto B
h:dP= *_i32(a,uint32(j)+8)
b0=1033
T=Fn38025(m,dP,aM+b0)
a=m.M
*_i32(a,uint32(j)+8)=T
dQ= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=dQ+b0
b1= *_i32(a,uint32(j))
if b1!=0{aO=T
aP=b1
goto A
}
b2=0
*_u8(a,uint32(T))=uint8(b2)
aO=T
aP=b2
goto A
ae:dX= *_i32(a,uint32(b4+8))
if dX==0{aQ=U
D=w
goto H
}
goto af
ag:b6=0
u=Fn9978(m,b5-8,b6,b6)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if u!=0{goto ah
}
l=b+120
X=3
aV= *_i32(a,uint32(l)+4)
if aV==0{goto p
}
aW= *_i32(a,uint32(l))
if aW==0{goto p
}
if uint32(aV-1)<uint32(X+aW){goto p
}
eb= *_i32(a,uint32(l)+8)
aX=eb
aY=aW
J:base.MemoryCopy(m,aX+aY,int32(9335120),X)
ee= *_i32(a,uint32(l)+8)
ef= *_i32(a,uint32(l))
eg=0
*_u8(a,uint32(ee+ef+X))=uint8(eg)
eh= *_i32(a,uint32(l))
*_i32(a,uint32(l))=eh+X
ab=V
ac=D
goto i
ah:k=b+120
y= *_i32(a,uint32(u))
d2= *_i32(a,uint32(u)+8)
aR= *_i32(a,uint32(k)+4)
if aR==0{goto q
}
aS= *_i32(a,uint32(k))
if aS==0{goto q
}
if uint32(aR-1)<uint32(aS+y){goto q
}
d3= *_i32(a,uint32(k)+8)
aT=aS
aU=d3
K:if y!=0{goto ai
}
aj:d6= *_i32(a,uint32(k)+8)
d7= *_i32(a,uint32(k))
d8=0
*_u8(a,uint32(d6+d7+y))=uint8(d8)
d9= *_i32(a,uint32(k))
*_i32(a,uint32(k))=d9+y
ea= *_i32(a,uint32(u)+12)
ca=ea-1
*_i32(a,uint32(u)+12)=ca
if ca==0{goto ak
}
al:ab=V
ac=D
goto i
q:d4= *_i32(a,uint32(k)+8)
b7=y+1024
W=Fn38025(m,d4,aR+b7)
a=m.M
*_i32(a,uint32(k)+8)=W
d5= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=d5+b7
b8= *_i32(a,uint32(k))
if b8!=0{aT=b8
aU=W
goto K
}
b9=0
*_u8(a,uint32(W))=uint8(b9)
aT=b9
aU=W
goto K
ai:base.MemoryCopy(m,aT+aU,d2,y)
goto aj
ak:cb= *_i32(a,uint32(u)+8)
if cb!=0{goto am
}
an:Fn38023(m,u)
a=m.M
goto al
am:Fn38023(m,cb)
a=m.M
goto an
p:ec= *_i32(a,uint32(l)+8)
cc=1027
Y=Fn38025(m,ec,aV+cc)
a=m.M
*_i32(a,uint32(l)+8)=Y
ed= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=ed+cc
cd= *_i32(a,uint32(l))
if cd!=0{aX=Y
aY=cd
goto J
}
ce=0
*_u8(a,uint32(Y))=uint8(ce)
aX=Y
aY=ce
goto J
o:ej= *_i32(a,uint32(n)+8)
cf=1027
aa=Fn38025(m,ej,aZ+cf)
a=m.M
*_i32(a,uint32(n)+8)=aa
ek= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=ek+cf
cg= *_i32(a,uint32(n))
if cg!=0{a1=aa
a2=cg
goto I
}
ch=0
*_u8(a,uint32(aa))=uint8(ch)
a1=aa
a2=ch
goto I
j:er= *_i32(a,uint32(o)+8)
ck=1025
ad=Fn38025(m,er,a3+ck)
a=m.M
*_i32(a,uint32(o)+8)=ad
es= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=es+ck
cl= *_i32(a,uint32(o))
if cl!=0{a5=ad
a6=cl
goto C
}
cm=0
*_u8(a,uint32(ad))=uint8(cm)
a5=ad
a6=cm
goto C
aa:v=Fn9327(m,ae,23640600,6)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
p=b+120
ez=39
a7= *_i32(a,uint32(p)+4)
if a7==0{goto r
}
a8= *_i32(a,uint32(p))
if a8==0{goto r
}
co=1
if uint32(a7-co)<uint32(a8+co){goto r
}
eA= *_i32(a,uint32(p)+8)
a9=eA
ba=a8
L: *_u8(a,uint32(a9+ba))=uint8(ez)
eD= *_i32(a,uint32(p)+8)
eE= *_i32(a,uint32(p))
cs=1
eF=0
*_u8(a,uint32(eD+eE+cs))=uint8(eF)
eG= *_i32(a,uint32(p))
*_i32(a,uint32(p))=eG+cs
q=b+120
z= *_i32(a,uint32(v)+16)
bb= *_i32(a,uint32(q)+4)
if bb==0{goto s
}
bc= *_i32(a,uint32(q))
if bc==0{goto s
}
if uint32(bb-1)<uint32(z+bc){goto s
}
eH= *_i32(a,uint32(q)+8)
bd=eH
be=bc
M:if z!=0{goto ao
}
ap:eK= *_i32(a,uint32(q)+8)
eL= *_i32(a,uint32(q))
eM=0
*_u8(a,uint32(eK+eL+z))=uint8(eM)
eN= *_i32(a,uint32(q))
*_i32(a,uint32(q))=eN+z
r=b+120
eO=39
bf= *_i32(a,uint32(r)+4)
if bf==0{goto t
}
bg= *_i32(a,uint32(r))
if bg==0{goto t
}
cw=1
if uint32(bf-cw)<uint32(bg+cw){goto t
}
eP= *_i32(a,uint32(r)+8)
bh=eP
bi=bg
N: *_u8(a,uint32(bh+bi))=uint8(eO)
eS= *_i32(a,uint32(r)+8)
eT= *_i32(a,uint32(r))
cA=1
eU=0
*_u8(a,uint32(eS+eT+cA))=uint8(eU)
eV= *_i32(a,uint32(r))
*_i32(a,uint32(r))=eV+cA
cB= *_i32(a,uint32(v)+4)
if cB&64!=0{goto b
}
eW= *_i32(a,uint32(v))
cC=eW-1
*_i32(a,uint32(v))=cC
if cC!=0{goto b
}
if cB&128!=0{goto aq
}
Fn11415(m,v)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
goto b
r:eB= *_i32(a,uint32(p)+8)
cp=1025
af=Fn38025(m,eB,a7+cp)
a=m.M
*_i32(a,uint32(p)+8)=af
eC= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=eC+cp
cq= *_i32(a,uint32(p))
if cq!=0{a9=af
ba=cq
goto L
}
cr=0
*_u8(a,uint32(af))=uint8(cr)
a9=af
ba=cr
goto L
s:eI= *_i32(a,uint32(q)+8)
ct=z+1024
ag=Fn38025(m,eI,bb+ct)
a=m.M
*_i32(a,uint32(q)+8)=ag
eJ= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=eJ+ct
cu= *_i32(a,uint32(q))
if cu!=0{bd=ag
be=cu
goto M
}
cv=0
*_u8(a,uint32(ag))=uint8(cv)
bd=ag
be=cv
goto M
ao:base.MemoryCopy(m,bd+be,v+20,z)
goto ap
t:eQ= *_i32(a,uint32(r)+8)
cx=1025
ah=Fn38025(m,eQ,bf+cx)
a=m.M
*_i32(a,uint32(r)+8)=ah
eR= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=eR+cx
cy= *_i32(a,uint32(r))
if cy!=0{bh=ah
bi=cy
goto N
}
cz=0
*_u8(a,uint32(ah))=uint8(cz)
bh=ah
bi=cz
goto N
aq:Fn38023(m,v)
a=m.M
goto b
k:eZ= *_i32(a,uint32(s)+8)
cD=A+1024
ai=Fn38025(m,eZ,bj+cD)
a=m.M
*_i32(a,uint32(s)+8)=ai
e0= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=e0+cD
cE= *_i32(a,uint32(s))
if cE!=0{bl=ai
bm=cE
goto D
}
cF=0
*_u8(a,uint32(ai))=uint8(cF)
bl=ai
bm=cF
goto D
ab:base.MemoryCopy(m,bl+bm,ae+20,A)
goto ac
}
func Fn10617(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,F,G,e,H,I,J,K,f,L,N,O,P,Q,R,g int32
var S,h,T,i,U,V,j,W,X,Y,Z,aa,k,ab,ac,ad int32
var ae,af,l,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,d,n int32
var ar,c,as,at,o,au,p,q,av,aw,ax,ay,az,aA,aB,r int32
var s,aC,aD,aE,aF,t,aG,u,aH,v,aI,aJ,aK,aL,aM,w int32
var x,y,aN,aO,aP,aQ,z,aR,A,aS,B,aT,aU,C,aV,aW int32
var D,aX,aY,aZ,b,a0 int32
_=aY
E=m.G0
F=m.G4
if E-F<65536{goto f
}
G=m.G0
m.G0=G-32
switch l1{case 0,11,12,21,203,204,205,206,207,208:goto g
case 1,35,202:goto h
case 2:goto i
case 3:goto j
case 4,5:goto c
default:case 7:goto k
case 8:goto l
case 9:goto m
case 32:goto n
case 34:goto o
case 37:goto p
case 43:goto q
case 201:goto r
case 210:goto s
case 211:goto t
}
u:b=1
a:a0=m.G0
m.G0=a0+32
return b
f:base.Wasm_trap_unreachable()
for{}
c:b=0
goto a
o:if l2==0{goto c
}
aW= *_i32(a,uint32(l0)+724)
D= *_i32(a,uint32(aW)+24)
if D==0{goto c
}
aX=Fn37997(m,l2)
a=m.M
aY=Fn13311(m,D,l2,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
goto c
n:aU= *_i32(a,uint32(l0)+724)
C= *_i32(a,uint32(aU)+24)
if C==0{goto c
}
Fn13316(m,C)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
b=0
goto a
p:if l2==0{goto d
}
aR= *_i32(a,uint32(l2))
if aR==0{goto d
}
A= *_i32(a,uint32(l0)+724)
aS= *_i32(a,uint32(A))
*_i32(a,uint32(A))=aS|4194304
b=0
goto a
t:if l2!=0{goto v
}
w=0
w:x= *_i32(a,uint32(l0)+724)
y= *_i32(a,uint32(x)+20)
if y!=0{goto x
}
z=x
y: *_i32(a,uint32(z)+20)=w
b=0
goto a
s:v= *_i32(a,uint32(l2))
if uint32(v)<65537{goto c
}
aI= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(aI)+48)=v
b=0
goto a
m:u= *_i32(a,uint32(l2))
if 4<uint32(u){goto c
}
aH= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(aH)+40)=u
b=0
goto a
i:aG= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(aG)+40)=3
b=0
goto a
z:ay=int32(*_u8(a,uint32(l0)+868))
az= *(*int32)(unsafe.Add(a,_consts[72]))
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,l2,ay)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
r= *_i32(a,uint32(l0)+724)
s= *_i32(a,uint32(r)+44)
if s!=0{goto A
}
t=r
B: *_i32(a,uint32(t)+44)=aA
b=0
goto a
k:if l2!=0{goto C
}
D:p=0
E:if p!=0{goto z
}
q= *_i32(a,uint32(l0)+136)
av= *_i32(a,uint32(q)+556)
aw= *_i32(a,uint32(av)+4)
m.T0[aw].(func(*base.Module,int32,int32,int32,int32))(m,q,2019,9431854,8510025)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
goto u
j:l= *_i32(a,uint32(l0)+724)
ag= *_i32(a,uint32(l)+8)
ah= *_i32(a,uint32(l)+4)
ai=int32(*_u8(a,uint32(l0)+868))
aj= *(*int32)(unsafe.Add(a,_consts[73]))
ak=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,ag,ah<<2+4,ai)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
am= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(am)+8)=ak
an=int32(*_u8(a,uint32(l0)+868))
ao= *(*int32)(unsafe.Add(a,_consts[72]))
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,l2,an)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
d= *_i32(a,uint32(l0)+724)
n= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=n+1
ar= *_i32(a,uint32(d)+8)
*_i32(a,uint32(ar+n<<2))=ap
b=0
goto a
q:V= *_i32(a,uint32(l0)+724)
j= *_i32(a,uint32(V)+56)
if j!=0{goto F
}
G:if l2!=0{goto H
}
I:aa= *_i32(a,uint32(l0)+724)
k=0
*_i32(a,uint32(aa)+56)=k
b=k
goto a
l:if l2==0{goto e
}
S= *_i32(a,uint32(l2))
if S==0{goto e
}
h= *_i32(a,uint32(l0)+724)
T= *_i32(a,uint32(h))
*_i32(a,uint32(h))=T|128
b=0
goto a
r:Q= *_i32(a,uint32(l0)+724)
R= *_i32(a,uint32(l2))
g=0
*_u8(a,uint32(Q)+52)=uint8(base.B2i32(R!=g))
b=g
goto a
h:f= *_i32(a,uint32(l0))
L= *_i32(a,uint32(f)+8)
N= *_i32(a,uint32(L)+40)
O=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,f,l1,l2)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
b=O
goto a
g:e= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(e))
I= *_i32(a,uint32(H)+96)
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,e,l1,l2)
a=m.M
K=m.ExcPending
if K==0{b=J
goto a
}
b:return 0
e:i= *_i32(a,uint32(l0)+724)
U= *_i32(a,uint32(i))
*_i32(a,uint32(i))=U& -129
b=0
goto a
F:W=int32(*_u8(a,uint32(l0)+868))
X= *(*int32)(unsafe.Add(a,_consts[74]))
m.T0[X].(func(*base.Module,int32,int32))(m,j,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto G
J:ab=int32(*_u8(a,uint32(l0)+868))
ac= *(*int32)(unsafe.Add(a,_consts[72]))
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,l2,ab)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(af)+56)=ad
b=0
goto a
H:Z=int32(*_u8(a,uint32(l2)))
if Z!=0{goto J
}
goto I
C:c=23656528
K:as= *_i32(a,uint32(c+4))
at=Fn37986(m,as,l2)
a=m.M
if at==0{goto L
}
o=c+28
au= *_i32(a,uint32(o))
if au!=0{c=o
goto K
}
goto D
L:p=c
goto E
A:aC=int32(*_u8(a,uint32(l0)+868))
aD= *(*int32)(unsafe.Add(a,_consts[74]))
m.T0[aD].(func(*base.Module,int32,int32))(m,s,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
aF= *_i32(a,uint32(l0)+724)
t=aF
goto B
v:aJ=int32(*_u8(a,uint32(l0)+868))
aK= *(*int32)(unsafe.Add(a,_consts[72]))
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,l2,aJ)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
w=aL
goto w
x:aN=int32(*_u8(a,uint32(l0)+868))
aO= *(*int32)(unsafe.Add(a,_consts[74]))
m.T0[aO].(func(*base.Module,int32,int32))(m,y,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
aQ= *_i32(a,uint32(l0)+724)
z=aQ
goto y
d:B= *_i32(a,uint32(l0)+724)
aT= *_i32(a,uint32(B))
*_i32(a,uint32(B))=aT& -4194305
b=0
goto a
}
func Fn10726(m*base.Module,l0 int32)int32{a:=m.M
var h,P,Q,R,d,b,f,S,T,U,V,W,X,u,Y,v int32
var Z,aa,ab,ac,ad,ae,w,af,ag,ah,x,ai,aj,ak,y,j int32
var al,k,am,an,n,z,ao,ap,aq,ar,o,A,p,B,as,at int32
var au,av,e,C,D,i,aw,q,ax,c,ay,az,aA,r,aB,E int32
var s,aC,F,aD,G,aE,aF,aG,aH,aI,aJ,aK,aL,l,aM,aN int32
var aO,H,I,aP,aQ,aR,J,aS,aT,aU,t,K,L,aV,aW,aX int32
var N,aY,aZ,a0,O,a1,a2,g int32
var a3,a4,a5,a6,a7,a8,a9,ba int64
h=0
P=m.G0
Q=m.G4
if P-Q<65536{goto k
}
R=m.G0
d=R-32
m.G0=d
if l0==0{g=h
goto b
}
b= *_i32(a,uint32(l0))
if b==0{g=h
goto b
}
f= *_i32(a,uint32(b))
if f==0{g=h
goto b
}
S= *_i32(a,uint32(b)+28)
if S==0{g=h
goto b
}
T= *_i32(a,uint32(b)+32)
if T==0{g=h
goto b
}
U= *_i32(a,uint32(b)+24)
if U!=3{goto e
}
V=int32(*_u8(a,uint32(b)+653))
W= *_i32(a,uint32(f)+704)
X= *_i32(a,uint32(W))
u=m.T0[X].(func(*base.Module,int32)int32)(m,f+700)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if V==0{goto l
}
if u==1{goto f
}
e:v= *_i32(a,uint32(b)+88)
Z= *(*int32)(unsafe.Add(a,_consts[75]))
aa= *_i32(a,uint32(v)+556)
ab= *_i32(a,uint32(aa)+4)
m.T0[ab].(func(*base.Module,int32,int32,int32,int32))(m,v,2014,9431854,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=0
b:m.G0=d+32
return g
k:base.Wasm_trap_unreachable()
for{}
f:ad= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(ad)+16)
*_i32(a,uint32(b)+656)=ae
w= *_i32(a,uint32(b)+88)
af= *_i32(a,uint32(w)+556)
ag= *_i32(a,uint32(af))
m.T0[ag].(func(*base.Module,int32))(m,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
x= *_i32(a,uint32(f)+136)
ai= *_i32(a,uint32(x)+556)
aj= *_i32(a,uint32(ai))
m.T0[aj].(func(*base.Module,int32))(m,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
y=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if y!=1{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[77]))
if j==0{goto c
}
al= *_i32(a,uint32(j))
if al==28{goto c
}
a3= *_i64(a,uint32(j)+232)
*_i64(a,uint32(j)+232)=a3+1
c:if y==0{goto d
}
k= *_i32(a,uint32(f)+788)
if k==0{goto d
}
am= *_i32(a,uint32(k))
if am==28{goto d
}
a4= *_i64(a,uint32(k)+232)
*_i64(a,uint32(k)+232)=a4+1
d:an=int32(*_u8(a,uint32(b)+653))
if an!=1{goto g
}
n= *_i32(a,uint32(b))
z=8
*_i32(a,uint32(d)+20)=z
*_i32(a,uint32(d)+28)= -1
a5= *_i64(a,uint32(b)+8)
*_u32(a,uint32(d)+24)=uint32(a5)
*_i32(a,uint32(d)+16)=d+24
ao= *_i32(a,uint32(n)+860)
ap= *_i32(a,uint32(ao)+52)
a6= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d)+8)=a6
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,n,d+z)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=1{goto g
}
o= *_i32(a,uint32(b)+88)
A= *_i32(a,uint32(o)+556)
p= *_i32(a,uint32(n)+136)
B= *_i32(a,uint32(p)+520)
if B!=0{goto m
}
au= *_i32(a,uint32(A))
m.T0[au].(func(*base.Module,int32))(m,o)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h:g=0
goto b
a:return 0
l:if u!=4{goto e
}
goto f
g:e= *_i32(a,uint32(b)+28)
C=2
*_i32(a,uint32(e)+4)=C
D= *_i32(a,uint32(e)+8)
i= *_i32(a,uint32(e)+32)
aw= *(*int32)(unsafe.Add(a,_consts[78]))
q=aw<<(uint(C)%32)+648
ax= *_i32(a,uint32(i)+8)
c=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,i,q)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if q!=0{goto n
}
o:Fn10579(m,c+52,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(c)+616)=b
*_i32(a,uint32(c)+612)=D
*_i32(a,uint32(c)+44)=i
aA= *(*int32)(unsafe.Add(a,_consts[79]))
r=m.T0[aA].(func(*base.Module)int32)(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
a7= *_i64(a,uint32(r)+16)
*_i64(a,uint32(c)+16)=a7
a8= *_i64(a,uint32(r)+8)
*_i64(a,uint32(c)+8)=a8
a9= *_i64(a,uint32(r))
*_i64(a,uint32(c))=a9
if b!=0{goto p
}
*_i32(a,uint32(c)+4)=8348
s=D<<2
aC= *_i32(a,uint32(i)+8)
F=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,i,s)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+40)=F
if s!=0{goto q
}
i: *_i32(a,uint32(e)+24)=c
if c==0{goto r
}
aI= *_i32(a,uint32(e)+20)
aJ= *_i32(a,uint32(e)+100)
aK=m.T0[aJ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,e,aI,c+24,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
l= *_i32(a,uint32(e)+24)
if aK==0{goto s
}
H= *_i32(a,uint32(l)+572)
if H!=0{goto t
}
J= *_i32(a,uint32(f)+136)
aS= *_i32(a,uint32(J)+556)
aT= *_i32(a,uint32(aS))
m.T0[aT].(func(*base.Module,int32))(m,J)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
u:t= *_i32(a,uint32(e)+24)
K= *_i32(a,uint32(t)+572)
if K!=0{goto v
}
N= *_i32(a,uint32(b)+88)
aY= *_i32(a,uint32(N)+556)
aZ= *_i32(a,uint32(aY))
m.T0[aZ].(func(*base.Module,int32))(m,N)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
j:O= *_i32(a,uint32(b)+28)
a1= *_i32(a,uint32(O)+112)
m.T0[a1].(func(*base.Module,int32))(m,O)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i64(a,uint32(b)+24)=1
goto h
m:as= *_i32(a,uint32(A)+4)
m.T0[as].(func(*base.Module,int32,int32,int32,int32))(m,o,B,p+513,p)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto h
n:base.MemoryFill(m,c,int32(0),q)
goto o
p:E=0
*_i32(a,uint32(c)+40)=E
*_i32(a,uint32(c)+12)=E
*_i32(a,uint32(c)+4)=8347
goto i
q:base.MemoryFill(m,F,int32(0),s)
goto i
r:G= *_i32(a,uint32(f)+136)
aE= *(*int32)(unsafe.Add(a,_consts[80]))
aF= *_i32(a,uint32(G)+556)
aG= *_i32(a,uint32(aF)+4)
m.T0[aG].(func(*base.Module,int32,int32,int32,int32))(m,G,2008,9431854,aE)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g=0
goto b
s: *_i64(a,uint32(l)+624)=0
*_i32(a,uint32(b)+24)=4
aM= *_i32(a,uint32(b)+52)
aN= *_i32(a,uint32(b)+28)
aO= *_i32(a,uint32(aN)+24)
ba= *_i64(a,uint32(aO)+32)
*_i64(a,uint32(aM)+8)=ba
g=e
goto b
t:I= *_i32(a,uint32(f)+136)
aP= *_i32(a,uint32(I)+556)
aQ= *_i32(a,uint32(aP)+4)
m.T0[aQ].(func(*base.Module,int32,int32,int32,int32))(m,I,H,l+565,l+52)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto u
v:L= *_i32(a,uint32(b)+88)
aV= *_i32(a,uint32(L)+556)
aW= *_i32(a,uint32(aV)+4)
m.T0[aW].(func(*base.Module,int32,int32,int32,int32))(m,L,K,t+565,t+52)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto j
goto j
}
func Fn11855(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,au,f,av,aw,ax,o,w,L,p,g,ay,N,az,aA,aB int32
var x,aC,O,aD,aE,aF,aG,P,aH,aI,aJ,j,Q,y,aK,aL int32
var aM,z,A,q,b,aN,aO,B,R,aP,S,d,T,aQ,aR,r int32
var U,aS,V,aT,aU,aV,aW,aX,W,aY,X,Y,Z,aZ,aa,ab int32
var a0,a1,a2,ac,c,a3,a4,ad,a5,h,a6,ae,k,C,s,a7 int32
var D,E,l,af,F,ag,ah,ai,G,a8,aj,ak,al,a9,i,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,am,bs,an,bt,bu,bv,bw,bx,by,ao,ap,bz,n int32
var aq,H,ar,I,t,bA,u,bB int64
var e,as,J,at,bC,K float64
_,_,_,_,_,_,_=aT,ba,bc,bf,bi,bl,bx
v=0
au=m.G0
f=au-16
m.G0=f
av=int32(*_u16(a,uint32(l1)+2))
if av==1{goto m
}
n:ax= *_i32(a,uint32(l1)+8)
if ax!=0{goto o
}
p: *_i32(a,uint32(l0)+8)=7
*_i32(a,uint32(l0))=23707240
n=1
e:m.G0=f+16
return n
m:Fn13870(m,64,8738514,0)
a=m.M
aw=m.ExcPending
if aw==0{goto n
}
a:return 0
q:aK=Fn13257(m,y)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=aK
aM= *_i32(a,uint32(l1)+8)
if aM==0{goto r
}
z=v
s:A= *_i32(a,uint32(l1+12+z<<2))
q= *_i32(a,uint32(A)+8)
b=q+8
aN=int32(*_u16(a,uint32(A)))
if aN==258{goto t
}
a4=int32(*_u8(a,uint32(q)+17))
if a4!=0{goto u
}
v:h= *_i32(a,uint32(A)+12)
if h!=0{goto w
}
bo= *_i32(a,uint32(l0))
bp=Fn13301(m,bo,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp!=0{goto c
}
i:br=int32(*_u8(a,uint32(q)+17))
if br==0{goto g
}
am= *_i32(a,uint32(b))
bs= *_i32(a,uint32(am))
an=bs-1
*_i32(a,uint32(am))=an
if an!=0{goto g
}
bt= *_i32(a,uint32(b))
Fn13802(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
g:Fn13803(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
n=0
goto e
o:o=v
w=l1+12
L=v
p=1
x:g= *_i32(a,uint32(w))
if g==0{goto y
}
z:aB=int32(*_u16(a,uint32(g)))
x=g+8
Fn11853(m,x)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=258{goto A
}
aI= *_i32(a,uint32(x))
aJ=int32(*_u16(a,uint32(aI)))
j=base.B2i32(aJ==64)&p
h:Q=L+1
y= *_i32(a,uint32(l1)+8)
if uint32(Q)<uint32(y){o=g
w=w+4
L=Q
p=j
goto x
}
if j&1==0{goto B
}
if y!=0{goto q
}
goto p
y:if o!=0{goto C
}
D:Fn13870(m,64,8528979,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto z
C:ay=int32(*_u16(a,uint32(o)))
if ay&65534==64{goto E
}
N=4
F:az= *_i32(a,uint32(o+N))
*(*int32)(unsafe.Add(a,_consts[81]))=az
goto D
E:N=20
goto F
A:O=g+12
Fn11853(m,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=int32(*_u16(a,uint32(g)+2))
if aE!=0{goto j
}
aF= *_i32(a,uint32(x))
aG=int32(*_u16(a,uint32(aF)))
if aG!=64{goto j
}
P= *_i32(a,uint32(O))
if P==0{j=p
goto h
}
aH=int32(*_u16(a,uint32(P)))
if aH==64{j=p
goto h
}
j:j=0
goto h
B:n=0
goto e
r:n=1
goto e
G:n=ao
goto e
c:ao=1
ap=z+ao
bz= *_i32(a,uint32(l1)+8)
if uint32(ap)<uint32(bz){z=ap
goto s
}
goto G
H:bw= *_i32(a,uint32(l0))
bB= *_i64(a,uint32(h)+8)
bx=Fn13303(m,bw,bB,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto c
t:aO=int32(*_u8(a,uint32(q)+16))
if aO==7{goto I
}
Y=int32(*_u8(a,uint32(b)+8))
if Y==10{goto J
}
aa=b
ab=Y
K:switch ab&255-2{case 0:goto L
case 1:goto M
case 2:goto N
case 3:goto O
case 4:goto P
case 5:goto Q
case 6:goto R
case 7:goto S
case 8,9,13,15:goto T
case 10:goto U
case 11:goto V
case 12:goto W
case 14:goto X
case 16:goto Y
case 17:goto Z
default:ac=8793884
}
aa:c=ac
b: *_i32(a,uint32(f))=c
Fn13872(m,64,8757177,f)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I:B= *_i32(a,uint32(b))
R= *_i32(a,uint32(B)+20)
if R==0{goto c
}
aP= *_i32(a,uint32(B)+16)
S=0
d=aP
T=R
ab:aQ=int32(*_u8(a,uint32(B)+8))
if aQ&4!=0{goto ac
}
aR= *_i32(a,uint32(d)+24)
r=aR
U=d+32
ad:aS=int32(*_u8(a,uint32(d)+8))
if aS==0{goto k
}
V= *_i32(a,uint32(l0))
if r!=0{goto ae
}
aV=Fn13301(m,V,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto g
}
af:aX=int32(*_u8(a,uint32(d)+9))
if aX==0{goto k
}
W= *_i32(a,uint32(d))
aY= *_i32(a,uint32(W))
*_i32(a,uint32(W))=aY+1
k:X=T-1
if X!=0{S=r
d=U
T=X
goto ab
}
goto c
ac:r=S
U=d+16
goto ad
ae:aT=Fn13286(m,V,r,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto af
Y:ac=8787396
goto aa
M:c=8879606
goto b
L:c=8905609
goto b
T:base.Wasm_trap_unreachable()
for{}
Z:c=8524527
goto b
X:c=9023364
goto b
W:c=9017202
goto b
Q:c=8423666
goto b
V:c=8952703
goto b
U:c=8952984
goto b
S:c=8987399
goto b
P:c=8850815
goto b
O:c=8524692
goto b
N:c=8482294
goto b
R:a0= *_i32(a,uint32(aa))
a1= *_i32(a,uint32(a0)+16)
a2= *_i32(a,uint32(a1)+4)
c=a2+20
goto b
J:Z= *_i32(a,uint32(b))
aZ=int32(*_u8(a,uint32(Z)+16))
aa=Z+8
ab=aZ
goto K
u:ad= *_i32(a,uint32(b))
a5= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=a5+1
goto v
w:a6=int32(*_u8(a,uint32(h)+16))
switch a6-1{case 0:goto i
case 1:goto ag
case 2:goto ah
case 3:goto H
case 4:goto ai
case 5:goto aj
default:}
Fn13872(m,64,8918622,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ah:bk= *_i32(a,uint32(l0))
bl=Fn13303(m,bk,1,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto c
ag:bh= *_i32(a,uint32(l0))
bi=Fn13303(m,bh,0,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto c
ai:e= *_f64(a,uint32(h)+8)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(e)<<1){goto ak
}
if base.F64_lt(e,float64(-9.223372036854776e+18))|base.F64_ge(e,float64(9.223372036854776e+18))!=0{goto al
}
K=e
u=base.I64_trunc_sat_f64_s(e)
l:if base.F64_ne(K,base.F64_convert_i64_s(u))!=0{goto i
}
be= *_i32(a,uint32(l0))
bf=Fn13303(m,be,u,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto c
aj:ae= *_i32(a,uint32(l0))
k= *_i32(a,uint32(h)+8)
C=int32(*_i8(a,uint32(k)+20))
if 57<C{goto f
}
s= *_i32(a,uint32(k)+16)
if C<=47{goto am
}
an:D=k+20
E=f+8
l=0
af=int32(*_u8(a,uint32(D)))
F=base.B2i32(af==45)
ag=D+F
aq=int64(*_i8(a,uint32(ag)))
if base.B2i32(1<uint32(s))&base.B2i32(aq==48)!=0{i=l
goto d
}
if 19<s-F{i=l
goto d
}
H=aq-48
*_i64(a,uint32(E))=H
if af==45{goto ao
}
ah=1
ap:if s!=ah{goto aq
}
t=H
ar:a9=int32(*_u8(a,uint32(D)))
if a9==45{goto as
}
if t<0{i=l
goto d
}
at:i=1
d:if i==0{goto f
}
bA= *_i64(a,uint32(f)+8)
ba=Fn13303(m,ae,bA,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto c
f:bc=Fn13286(m,ae,k,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto c
am:if C!=45{goto f
}
a7=int32(*_u8(a,uint32(k)+21))
if uint32((a7-58)&255)<246{goto f
}
goto an
ao:ah=2
goto ap
aq:ai=F^ -1+s
ar=H
G=ag+1
au:a8=int32(*_u8(a,uint32(G)))
aj=a8-48
if 9<uint32(aj&255){i=l
goto d
}
I=ar*10+base.I64_extend_i32_u(aj)&255
*_i64(a,uint32(E))=I
ak=1
al=ai-ak
if al!=0{ai=al
ar=I
G=G+ak
goto au
}
t=I
goto ar
as:if t-1<0{i=l
goto d
}
*_i64(a,uint32(E))=0-t
goto at
ak:K=e
u=0
goto l
al:as=float64(1.8446744073709552e+19)
J=base.F64_copysign(base.F64_sub(e,base.F64_mul(base.F64_trunc(base.F64_mul(e,float64(5.421010862427522e-20))),as)),e)
if base.F64_lt(J,float64(0))!=0{goto av
}
at=J
aw:bC= *_f64(a,uint32(h)+8)
K=bC
u=base.I64_trunc_sat_f64_u(at)
goto l
av:at=base.F64_add(J,as)
goto aw
}
func Fn11914(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,u,v,aq,ar,H,as,I,b,at,au,av,J,K,L,aw int32
var N,ax,O,ay,h,i,w,P,Q,R,x,az,S,aA,aB,T int32
var aC,n,aD,aE,y,U,d,c,z,o,aF,V,p,e,aG,q int32
var aH,A,W,r,aI,aJ,X,aK,j,s,B,Y,Z,aa,C,aL int32
var ab,aM,aN,ac,aO,ad,aP,aQ,D,ae,f,af,k,aR,ag,aS int32
var l,t,E,ah,ai,aj,F,aT,ak,aU,aV,al,aW,am,aX,aY int32
var G,an,ao,ap int32
g= *(*int32)(unsafe.Add(a,_consts[82]))
u= *_i32(a,uint32(g)+64)
*_i32(a,uint32(g)+64)=u+1
v= *(*int32)(unsafe.Add(a,_consts[83]))
if uint32(u)<uint32(v){goto c
}
*(*int32)(unsafe.Add(a,_consts[83]))=v<<2
ar= *_i32(a,uint32(g)+68)
H=Fn11463(m,ar,v*112)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(g)+68)=H
I=H
d:b=I+u*28
*_i64(a,uint32(b)+4)= -1
at=99
*_u16(a,uint32(b)+24)=uint16(at)
*_i64(a,uint32(b)+12)=4294967295
au=0
*_u8(a,uint32(b)+27)=uint8(au)
av= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(b)+20)=av
if l0!=0{goto e
}
f:switch l3{case 0,3:goto g
default:}
h:ax=1
*_u8(a,uint32(b)+26)=uint8(ax)
if l2!=0{goto i
}
O=0
j: *_i32(a,uint32(b)+4)=O
ay= *_i32(a,uint32(l1)+4)
h= *(*int32)(unsafe.Add(a,_consts[82]))
i= *_i32(a,uint32(h)+116)
*_i32(a,uint32(h)+116)=i+1
w= *(*int32)(unsafe.Add(a,_consts[84]))
if uint32(w)<=uint32(i){goto k
}
aB= *_i32(a,uint32(h)+124)
T=aB
l:aC= *(*int32)(unsafe.Add(a,_consts[85]))
n=m.T0[aC].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(n)+4)
y=T+i<<4
*_i32(a,uint32(y)+12)=0
*_i32(a,uint32(y))=n
if(ay|aE)&64!=0{goto m
}
U=262
n: *_i32(a,uint32(y)+8)=U
d=n+20
c= *_i32(a,uint32(n)+16)
z=0
if c==z{p=z
goto b
}
o=c
o:aF=int32(*_u8(a,uint32(o+(d-1))))
if 92!=aF{goto p
}
p=d+o-1
b:if p==0{goto q
}
e=Fn11462(m,(c+28)&-8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
q=e+20
if c!=0{goto r
}
s:aH=0
*_u8(a,uint32(c+q))=uint8(aH)
A=p+1
W=A+(d^ -1)
if W!=0{goto t
}
u:aK= *_i32(a,uint32(e)+4)
j= *(*int32)(unsafe.Add(a,_consts[82]))
s= *_i32(a,uint32(j)+116)
*_i32(a,uint32(j)+116)=s+1
B= *(*int32)(unsafe.Add(a,_consts[84]))
if uint32(B)<=uint32(s){goto v
}
aN= *_i32(a,uint32(j)+124)
ac=aN
w:aO= *(*int32)(unsafe.Add(a,_consts[85]))
ad=m.T0[aO].(func(*base.Module,int32)int32)(m,e)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(ad)+4)
D=ac+s<<4
*_i32(a,uint32(D)+12)=0
*_i32(a,uint32(D))=ad
if(aQ|aK)&64!=0{goto x
}
ae=262
y: *_i32(a,uint32(D)+8)=ae
if l2==0{goto z
}
f=d+c-A
af=A
A:k=Fn11462(m,(f+28)&-8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(k)+16)=f
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ag=k+20
if f!=0{goto B
}
C:aS=0
*_u8(a,uint32(f+ag))=uint8(aS)
l= *(*int32)(unsafe.Add(a,_consts[82]))
t= *_i32(a,uint32(l)+116)
*_i32(a,uint32(l)+116)=t+1
E= *(*int32)(unsafe.Add(a,_consts[84]))
if uint32(E)<=uint32(t){goto D
}
aV= *_i32(a,uint32(l)+124)
al=aV
E:aW= *(*int32)(unsafe.Add(a,_consts[85]))
am=m.T0[aW].(func(*base.Module,int32)int32)(m,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(am)+4)
G=al+t<<4
*_i32(a,uint32(G)+12)=0
*_i32(a,uint32(G))=am
if aY&64!=0{goto F
}
an=262
G: *_i32(a,uint32(G)+8)=an
z: *_i32(a,uint32(b)+8)=i
ao= *(*int32)(unsafe.Add(a,_consts[82]))
ap= *_i32(a,uint32(ao)+56)
*_i32(a,uint32(b)+16)=ap
*_i32(a,uint32(ao)+56)=ap+4
return
c:aq= *_i32(a,uint32(g)+68)
I=aq
goto d
a:return
e:J= *(*int32)(unsafe.Add(a,_consts[82]))
K= *_i32(a,uint32(J)+44)
*_i32(a,uint32(J)+44)=K+1
*_i32(a,uint32(b)+12)=K
L=4
*_u8(a,uint32(l0))=uint8(L)
*_u8(a,uint32(b)+27)=uint8(L)
aw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=aw
goto f
g:N=2
*_u8(a,uint32(l0))=uint8(N)
*_u8(a,uint32(b)+27)=uint8(N)
goto h
i:O=2048
goto j
k:P=w
Q=w<<4
H:R=Q+256
x=P+16
if uint32(x)<=uint32(i){P=x
Q=R
goto H
}
*(*int32)(unsafe.Add(a,_consts[84]))=x
az= *_i32(a,uint32(h)+124)
S=Fn11463(m,az,R)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(h)+124)=S
T=S
goto l
m:U=6
goto n
p:V=o-1
if V!=0{o=V
goto o
}
p=z
goto b
q:f=c
af=d
goto A
r:base.MemoryCopy(m,q,d,c)
goto s
t:r=q
I:aI=int32(*_u8(a,uint32(r)))
aJ=int32(*_u8(a,uint32(aI)+uint32(_consts[86])))
*_u8(a,uint32(r))=uint8(aJ)
X=r+1
if uint32(X)<uint32(q+W){r=X
goto I
}
goto u
v:Y=B
Z=B<<4
J:aa=Z+256
C=Y+16
if uint32(C)<=uint32(s){Y=C
Z=aa
goto J
}
*(*int32)(unsafe.Add(a,_consts[84]))=C
aL= *_i32(a,uint32(j)+124)
ab=Fn11463(m,aL,aa)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(j)+124)=ab
ac=ab
goto w
x:ae=6
goto y
B:base.MemoryCopy(m,ag,af,f)
goto C
D:ah=E
ai=E<<4
K:aj=ai+256
F=ah+16
if uint32(F)<=uint32(t){ah=F
ai=aj
goto K
}
*(*int32)(unsafe.Add(a,_consts[84]))=F
aT= *_i32(a,uint32(l)+124)
ak=Fn11463(m,aT,aj)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l)+124)=ak
al=ak
goto E
F:an=6
goto G
}
func Fn11924(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,aS,c,e,aT,aU,v,aV,aW,T,w,U,V,W,D,E int32
var X,Y,F,Z,aa,j,aX,aY,aZ,G,ab,a0,x,ac,H,a1 int32
var a2,ad,a3,a4,ae,k,af,y,I,ag,ah,l,n,z,h,J int32
var ai,aj,ak,K,a5,o,p,a6,al,am,a7,a8,an,a9,ba,bb int32
var ao,q,L,ap,r,bc,bd,be,aq,bf,bg,bh,bi,bj,bk,ar int32
var bl,bm,N,as,O,P,A,at,au,i,s,Q,R,av,bn,t int32
var bo,aw,ax,bp,bq,ay,br,bs,B,az,b,bt,bu,f,aA,bv int32
var bw,bx,by,bz,aB,aC,bA,bB,bC,bD,aD,bE,bF,aE,aF,bG int32
var bH,bI,aG,bJ,bK,bL,aH,aI,aJ,bM,bN,aK,aL,aM,S,bO int32
var bP,aN,u,aO,aP,bQ,g,bR,aQ,bS,aR,bT,bU,d,bV int32
var bW int64
_,_=bw,bN
C=0
aS=m.G0
c=aS-32
m.G0=c
e= -1
aT= *_i32(a,uint32(l1)+8)
if aT==C{d=e
goto b
}
Fn11853(m,l1+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
v= *_i32(a,uint32(l1)+12)
aV=int32(*_u16(a,uint32(v)))
if aV!=64{d=e
goto b
}
aW=int32(*_u8(a,uint32(v)+16))
if aW!=6{d=e
goto b
}
T= *_i32(a,uint32(v)+8)
w= *_i32(a,uint32(T)+16)
if 255<uint32(w){d=e
goto b
}
U=T+20
V=Fn37982(m,U,37,w)
a=m.M
if V==0{goto h
}
W=U+w
D=0
E=V
i:X=E+1
if X==W{d=e
goto b
}
Y=int32(*_u8(a,uint32(X)))
switch Y-100{case 0,15:goto j
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:d=e
goto b
default:}
if Y==37{F=D
goto f
}
d=e
b:m.G0=c+32
return d
k:Fn11863(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return 0
g:aX= *_i32(a,uint32(l1)+8)
if j!=aX-1{d=e
goto b
}
if w==0{goto l
}
G=0
if j!=0{goto m
}
k=G
n:af= *_i32(a,uint32(v)+8)
y=af+20
I= *_i32(a,uint32(af)+16)
ag=y+I
ah=Fn37982(m,y,37,I)
a=m.M
if ah==0{goto o
}
l=ah
n=G
z=y
h=0
J= -1
ai=C
p:aj=l+1
ak=int32(*_u8(a,uint32(l)+1))
if ak==37{goto q
}
K=l
r:if z==K{goto s
}
a5=1
*_u8(a,uint32(c)+8)=uint8(a5)
o=K-z
p=Fn11462(m,(o+28)&-8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
al=p+20
if o!=0{goto t
}
u:am=0
*_u8(a,uint32(o+al))=uint8(am)
*_i32(a,uint32(c)+24)=262
*_i32(a,uint32(c)+16)=p
if n==am{goto v
}
an=J
w:a9=Fn11927(m,l0,n,c+8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(aj)))
ao=bb
q=n+1
L=an
ap=a9
x:switch ao&255-100{case 0:goto y
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto z
case 15:goto A
default:}
N=q
as=h
O=L
P=ap
B:A=l+2
at=ag-A
au=Fn37982(m,A,37,at)
a=m.M
if au!=0{l=au
n=N
z=A
h=as
J=O
ai=P
goto p
}
i=at
s=N
Q=A
R=O
av=P
C:if Q==ag{goto D
}
bn=1
*_u8(a,uint32(c)+8)=uint8(bn)
t=Fn11462(m,(i+28)&-8)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(t)+16)=i
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
aw=t+20
if i!=0{goto E
}
F:ax=0
*_u8(a,uint32(i+aw))=uint8(ax)
*_i32(a,uint32(c)+24)=262
*_i32(a,uint32(c)+16)=t
if s==ax{goto G
}
ay=R
H:br=Fn11927(m,l0,s,c+8)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
B=s+1
az=ay
b=br
I:bt= *(*int32)(unsafe.Add(a,_consts[82]))
bu= *_i32(a,uint32(bt)+68)
f=bu+az*28
switch B-1{case 0:goto J
case 1:goto K
default:}
*_i32(a,uint32(f)+16)=B
bN=28088596
aK= *(*int32)(unsafe.Add(a,_consts[82]))
aL= *_i32(a,uint32(aK)+44)
aM=1
*_i32(a,uint32(aK)+44)=aL+aM
*_i32(a,uint32(b)+12)=aL
S=2
*_u8(a,uint32(l0))=uint8(S)
*_u8(a,uint32(b)+27)=uint8(S)
bO=56
*_u8(a,uint32(b)+24)=uint8(bO)
bP= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=bP
aN= *(*int32)(unsafe.Add(a,_consts[82]))
u= *_i32(a,uint32(aN)+44)
*_i32(a,uint32(aN)+44)=u+aM
*_i32(a,uint32(b)+4)=u
aO=B<<(uint(S)%32)+12
if 32<=uint32(aO){goto L
}
M:if f!=b{goto N
}
d:Fn11415(m,k)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
d=0
goto b
h:j=0
goto g
O:j=F
goto g
f:Z=E+2
aa=Fn37982(m,Z,37,W-Z)
a=m.M
if aa!=0{D=F
E=aa
goto i
}
goto O
j:F=D+1
goto f
l:aY=1
*_u8(a,uint32(l0))=uint8(aY)
*_i32(a,uint32(l0)+16)=6
aZ= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(l0)+8)=aZ
d=0
goto b
m:ab=Fn11465(m,24,j,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
x=ab
ac=j
H=l1+16
P:a1= *(*int32)(unsafe.Add(a,_consts[87]))
if uint32(c)<=uint32(a1){goto k
}
a2= *(*int32)(unsafe.Add(a,_consts[88]))
ad= *_i32(a,uint32(H))
Fn11891(m,x,ad)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn11892(m,a2,x,ad)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ae=ac-1
if ae!=0{x=x+24
ac=ae
H=H+4
goto P
}
k=ab
goto n
o:i=I
s=G
Q=y
R= -1
av=C
goto C
q:K=aj
goto r
s:ao=ak
q=n
L=J
ap=ai
goto x
t:base.MemoryCopy(m,al,z,o)
goto u
v:a7= *(*int32)(unsafe.Add(a,_consts[82]))
a8= *_i32(a,uint32(a7)+64)
an=a8
goto w
c:if q==0{goto Q
}
ar=L
R:bl=Fn11927(m,l0,q,k+h*24)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
N=q+1
as=h+1
O=ar
P=bl
goto B
S:bh=Fn11887(m,r,51,r,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(bh)+16)=6
goto c
z:base.Wasm_trap_unreachable()
for{}
y:aq=k+h*24
bf=Fn11887(m,aq,51,aq,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(bf)+16)=4
goto c
A:r=k+h*24
bc=int32(*_u8(a,uint32(r)))
if bc!=1{goto c
}
bd=int32(*_u8(a,uint32(r)+16))
switch bd-6{case 0:goto c
case 1:goto S
default:}
Fn13646(m,r+8)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto c
Q:bj= *(*int32)(unsafe.Add(a,_consts[82]))
bk= *_i32(a,uint32(bj)+64)
ar=bk
goto R
D:B=s
az=R
b=av
goto I
E:base.MemoryCopy(m,aw,Q,i)
goto F
G:bp= *(*int32)(unsafe.Add(a,_consts[82]))
bq= *_i32(a,uint32(bp)+64)
ay=bq
goto H
K:aG=0
*_i32(a,uint32(b)+16)=aG
bJ=53
*_u8(a,uint32(b)+24)=uint8(bJ)
bK=int32(*_u8(a,uint32(f)+26))
*_u8(a,uint32(b)+25)=uint8(bK)
bL= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+4)=bL
aH= *(*int32)(unsafe.Add(a,_consts[82]))
aI= *_i32(a,uint32(aH)+44)
*_i32(a,uint32(aH)+44)=aI+1
*_i32(a,uint32(b)+12)=aI
aJ=2
*_u8(a,uint32(l0))=uint8(aJ)
*_u8(a,uint32(b)+27)=uint8(aJ)
bM= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=bM
*_i32(a,uint32(f)+4)= -1
*_i32(a,uint32(f)+24)=aG
*_i64(a,uint32(f)+8)= -1
goto d
J:aA=int32(*_u8(a,uint32(b)+26))
if aA!=1{bE=512
*_u16(a,uint32(b)+26)=uint16(bE)
bF= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)= -1
*_i32(a,uint32(b)+4)=bF
aE= *(*int32)(unsafe.Add(a,_consts[82]))
aF= *_i32(a,uint32(aE)+44)
*_i32(a,uint32(aE)+44)=aF+1
*_i32(a,uint32(b)+12)=aF
bG=2
*_u8(a,uint32(l0))=uint8(bG)
*_u8(a,uint32(b)+25)=uint8(aA)
*_i32(a,uint32(b)+16)=6
bH=51
*_u8(a,uint32(b)+24)=uint8(bH)
bI= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=bI
goto d
}
bv=1
*_u8(a,uint32(l0))=uint8(bv)
bw=28088596
bx= *(*int32)(unsafe.Add(a,_consts[82]))
by= *_i32(a,uint32(bx)+124)
bz= *_i32(a,uint32(b)+8)
aB=4
aC=by+bz<<(uint(aB)%32)
bW= *_i64(a,uint32(aC))
bA= *_i32(a,uint32(aC)+8)
*_i32(a,uint32(l0)+16)=bA
*_i64(a,uint32(l0)+8)=bW
bB= *(*int32)(unsafe.Add(a,_consts[82]))
bC= *_i32(a,uint32(bB)+124)
bD= *_i32(a,uint32(b)+8)
aD=0
*_i32(a,uint32(bC+bD<<(uint(aB)%32))+8)=aD
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+24)=aD
*_i64(a,uint32(b)+8)= -1
goto d
L:aP= *(*int32)(unsafe.Add(a,_consts[82]))
bQ= *_i32(a,uint32(aP)+44)
*_i32(a,uint32(aP)+44)=bQ+int32(uint32(aO)>>4)-1
goto M
N:g=b-24
T:bR=int32(*_u8(a,uint32(g+20)))
switch bR-54{case 0:goto U
case 1:goto V
default:}
e:if g-4!=f{g=g-28
goto T
}
goto d
U:aR=g+8
bT= *_i32(a,uint32(aR))
if bT!= -1{goto e
}
*_i32(a,uint32(aR))=u
goto e
V:aQ=g+8
bS= *_i32(a,uint32(aQ))
if bS!= -1{goto e
}
*_i32(a,uint32(g))=u
*_i32(a,uint32(aQ))=u
goto e
}
func Fn12298(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,e,W,j,l,A,B,C,b,n,X,Y,Z,aa,p,ab int32
var D,ac,E,ad,ae,f,af,ag,ah,ai,aj,q,ak,F,al,G int32
var am,an,ao,H,ap,I,aq,ar,as,at,r,au,J,av,K,aw int32
var ax,ay,az,g,aA,aB,aC,aD,aE,L,aF,aG,c,h,aH,N int32
var aI,aJ,aK,aL,s,aM,d,aN,aO,t,aP,aQ,u,aR,aS,aT int32
var aU,aV,O,aW,v,aX,k,aY,o,aZ,w,a0,a1,x,P,a2 int32
var i,a3,Q,a4,a5,a6,a7,y,a8,R,a9,S,ba,bb,bc,bd int32
var be,z,bf,T,bg,U,bh,bi,bj int32
var bk int64
V=m.G0
e=V-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
W= *_i32(a,uint32(l1)+4)
j=l0+W
l=int32(*_u8(a,uint32(j)+8))
if l==7{goto m
}
if l==10{goto n
}
b=j
n=l
o:if n!=8{goto p
}
f= *_i32(a,uint32(b))
af= *_i32(a,uint32(f))
*_i32(a,uint32(f))=af+1
ag= *_i32(a,uint32(l1)+8)
ah= *_i32(a,uint32(l1)+32)
Fn12278(m,f,l0+ag,l0+ah,l1,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1)+32)
q=l0+aj
ak=int32(*_u8(a,uint32(q)+9))
if ak==0{goto f
}
F= *_i32(a,uint32(q))
al= *_i32(a,uint32(F))
G=al-1
*_i32(a,uint32(F))=G
if G!=0{goto f
}
am= *_i32(a,uint32(q))
Fn13802(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:ao= *_i32(a,uint32(f))
H=ao-1
*_i32(a,uint32(f))=H
if H!=0{goto b
}
Fn13596(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:be= *_i32(a,uint32(l1)+8)
z=l0+be
bf=int32(*_u8(a,uint32(z)+9))
if bf==0{goto g
}
T= *_i32(a,uint32(z))
bg= *_i32(a,uint32(T))
U=bg-1
*_i32(a,uint32(T))=U
if U!=0{goto g
}
bh= *_i32(a,uint32(z))
Fn13802(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g:bj= *_i32(a,uint32(l0))
m.G0=e+16
return bj+56
d:a7= *_i32(a,uint32(l1)+32)
y=l0+a7
a8=int32(*_u8(a,uint32(y)+9))
if a8==0{goto h
}
R= *_i32(a,uint32(y))
a9= *_i32(a,uint32(R))
S=a9-1
*_i32(a,uint32(R))=S
if S!=0{goto h
}
ba= *_i32(a,uint32(y))
Fn13802(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
h:bc=int32(*_u8(a,uint32(l1)+27))
if bc==0{goto b
}
bd= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bd)+8)=1
goto b
c:h= *_i32(a,uint32(c))
aH= *_i32(a,uint32(h))
if uint32(aH)<2{goto q
}
N=Fn13279(m,h)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=N
aJ=int32(*_u8(a,uint32(h)+4))
if aJ&64!=0{s=N
goto i
}
aK= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aK-1
aL= *_i32(a,uint32(c))
s=aL
i:aM= *_i32(a,uint32(l1)+8)
d=Fn12284(m,s,l0+aM,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if d==0{goto d
}
aO= *_i32(a,uint32(l1)+32)
t=l0+aO
aP=int32(*_u8(a,uint32(d)+9))
if aP==0{k=d
goto j
}
aQ=int32(*_u8(a,uint32(d)+8))
if aQ==10{goto r
}
v=d
s:aX= *_i32(a,uint32(v))
*_i32(a,uint32(e)+12)=aX
k=v
j:bk= *_i64(a,uint32(t))
aY= *_i32(a,uint32(t)+8)
*_i32(a,uint32(k)+8)=aY
*_i64(a,uint32(k))=bk
o=k
t:aZ=int32(*_u8(a,uint32(l1)+27))
if aZ==0{goto k
}
w= *_i32(a,uint32(o))
a0= *_i32(a,uint32(o)+4)
a1= *_i32(a,uint32(l1)+12)
x=l0+a1
P= *_i32(a,uint32(o)+8)
*_i32(a,uint32(x)+8)=P
*_i32(a,uint32(x)+4)=a0
*_i32(a,uint32(x))=w
if P&65280==0{goto k
}
a2= *_i32(a,uint32(w))
*_i32(a,uint32(w))=a2+1
k:i= *_i32(a,uint32(e)+12)
if i==0{goto b
}
a3= *_i32(a,uint32(i))
Q=a3-1
*_i32(a,uint32(i))=Q
if Q==0{goto u
}
a5= *_i32(a,uint32(i)+4)
if a5&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
m:c=j
goto c
n:A= *_i32(a,uint32(j))
B=A+8
C=int32(*_u8(a,uint32(A)+16))
if C==7{c=B
goto c
}
b=B
n=C
goto o
v:if uint32(n)<=2{goto w
}
Fn12279(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto d
p:if n!=6{goto v
}
X= *_i32(a,uint32(l1)+8)
Y= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+X,l0+Y,l1,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1)+32)
p=l0+aa
ab=int32(*_u8(a,uint32(p)+9))
if ab==0{goto b
}
D= *_i32(a,uint32(p))
ac= *_i32(a,uint32(D))
E=ac-1
*_i32(a,uint32(D))=E
if E!=0{goto b
}
ad= *_i32(a,uint32(p))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae==0{goto b
}
a:return 0
w:if l!=10{goto e
}
I= *_i32(a,uint32(j))
aq= *_i32(a,uint32(I)+24)
if aq==0{goto e
}
ar=Fn12087(m,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto e
}
at= *_i32(a,uint32(l1)+32)
r=l0+at
au=int32(*_u8(a,uint32(r)+9))
if au==0{goto l
}
J= *_i32(a,uint32(r))
av= *_i32(a,uint32(J))
K=av-1
*_i32(a,uint32(J))=K
if K!=0{goto l
}
aw= *_i32(a,uint32(r))
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
l:ay=int32(*_u8(a,uint32(l1)+27))
if ay&6==0{goto b
}
az= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+az)+8)=0
goto b
e:g=Fn13254(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b))=g
aB=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aB!=2{c=b
goto c
}
aC= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aC+1
Fn13870(m,8192,9041323,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(g))
L=aE-1
*_i32(a,uint32(g))=L
if L!=0{c=b
goto c
}
Fn13315(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto d
q:s=h
goto i
r:u= *_i32(a,uint32(d))
aR= *_i32(a,uint32(u)+24)
if aR!=0{goto x
}
O=u+8
aW=int32(*_u8(a,uint32(u)+17))
if aW==0{k=O
goto j
}
v=O
goto s
x:aS= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(aS)+4)
aU=Fn12092(m,d,t,2,int32(uint32(aT)>>31),e+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
o=aU
goto t
u:Fn13802(m,i)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
goto b
}
func Fn12326(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ao,ap,aq,f,b,ar,o,O,P,as,Q,c,R,at,au,p int32
var av,q,aw,ax,i,ay,v,az,aA,d,w,aB,aC,aD,aE,j int32
var S,aF,T,aG,x,y,aH,U,z,V,r,s,W,aI,aJ,X int32
var A,Y,B,t,Z,aK,aL,aM,aa,aN,aO,aP,aQ,aR,C,aS int32
var aT,D,ab,aU,E,aV,ac,aW,aX,aY,F,ad,G,aZ,a0,a1 int32
var g,a2,a3,H,a4,a5,a6,a7,a8,ae,a9,I,ba,h,J,bb int32
var af,bc,n,bd,K,be,bf,L,ag,bg,k,bh,bi,bj,bk,bl int32
var bm,bn,bo,e,bp,ah,ai,aj,bq,N,ak,br,u,bs,al,bt int32
var l,bu,am,bv,bw,bx,by int32
var an,bz,bA int64
_,_=aD,aP
ao=m.G0
ap=m.G4
if ao-ap<65536{goto o
}
aq=m.G0
f=aq-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
b= *_i32(a,uint32(l1)+32)
ar= *_i32(a,uint32(l1)+4)
o=l0+ar
O=int32(*_u8(a,uint32(o)+8))
if O!=8{goto p
}
Q=o
q:c= *_i32(a,uint32(Q))
R= *_i32(a,uint32(c)+16)
at= *_i32(a,uint32(l0)+40)
au= *_i32(a,uint32(l1)+16)
p=at+au
av= *_i32(a,uint32(p))
if R!=av{k=c
goto c
}
q= *_i32(a,uint32(p)+4)
if 16<=q{goto r
}
if q<0{goto s
}
if q&4==0{k=c
goto c
}
E= *_i32(a,uint32(p)+8)
aV= *_i32(a,uint32(E)+28)
if aV&33554431!=0{goto t
}
ac=0
u:aW= *_i32(a,uint32(E))
F=ac
ad=aW
v:G=c+ad
aZ=int32(*_u8(a,uint32(G)+8))
if aZ==0{k=c
goto c
}
if F==0{g=G
goto g
}
a0=Fn12308(m,F,G,b,f+12,0,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
e=a0
e:bp=int32(*_u8(a,uint32(l1)+27))
if bp==0{goto b
}
if e==0{goto b
}
ah= *_i32(a,uint32(e)+8)
if ah&65280==0{u=e
goto h
}
if ah&255==10{goto w
}
N=e
x:ak= *_i32(a,uint32(N))
br= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=br+1
u=N
h:bA= *_i64(a,uint32(u))
bs= *_i32(a,uint32(l1)+12)
al=l0+bs
bt= *_i32(a,uint32(u)+8)
*_i32(a,uint32(al)+8)=bt
*_i64(a,uint32(al))=bA
b:l= *_i32(a,uint32(f)+12)
if l==0{goto d
}
bu= *_i32(a,uint32(l))
am=bu-1
*_i32(a,uint32(l))=am
if am==0{goto y
}
bw= *_i32(a,uint32(l)+4)
if bw&-1008!=0{goto d
}
Fn13207(m,l)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
d:by= *_i32(a,uint32(l0))
m.G0=f+16
return by+56
o:base.Wasm_trap_unreachable()
for{}
c:bh= *_i32(a,uint32(l1)+8)
bi= *_i32(a,uint32(bh))
bj= *_i32(a,uint32(l0)+40)
bk= *_i32(a,uint32(l1)+16)
bl= *_i32(a,uint32(k)+20)
bm= *_i32(a,uint32(bl)+24)
bn=m.T0[bm].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,bi,b,bj+bk)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
e=bn
goto e
g:a2=int32(*_u8(a,uint32(g)+9))
if a2==0{h=g
goto i
}
a3=int32(*_u8(a,uint32(g)+8))
if a3==10{goto z
}
I=g
A:ba= *_i32(a,uint32(I))
*_i32(a,uint32(f)+12)=ba
h=I
i:J= *_i32(a,uint32(b))
bb= *_i32(a,uint32(b)+4)
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(h)+8)=af
*_i32(a,uint32(h)+4)=bb
*_i32(a,uint32(h))=J
if af&65280==0{n=h
goto j
}
bc= *_i32(a,uint32(J))
*_i32(a,uint32(J))=bc+1
n=h
j:bd=int32(*_u8(a,uint32(l1)+27))
if bd==0{goto b
}
K= *_i32(a,uint32(n))
be= *_i32(a,uint32(n)+4)
bf= *_i32(a,uint32(l1)+12)
L=l0+bf
ag= *_i32(a,uint32(n)+8)
*_i32(a,uint32(L)+8)=ag
*_i32(a,uint32(L)+4)=be
*_i32(a,uint32(L))=K
if ag&65280==0{goto b
}
bg= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bg+1
goto b
k:aX= *_i32(a,uint32(l1)+8)
Fn12307(m,o,aX,l1,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
e=28089048
goto e
p:if O!=10{goto k
}
P= *_i32(a,uint32(o))
as=int32(*_u8(a,uint32(P)+16))
if as!=8{goto k
}
Q=P+8
goto q
r:aw= *_i32(a,uint32(p)+8)
F=aw
ad=q
goto v
s:ax= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(ax))
ay= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(ay){goto B
}
d=c
w=R
C:aB= *_i32(a,uint32(w)+244)
if aB!=0{goto l
}
aC=int32(*_u8(a,uint32(w)+17))
if aC&128==0{goto l
}
aD=Fn13538(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l:j= *_i32(a,uint32(d)+24)
if j!=0{goto D
}
E:Z= *_i32(a,uint32(d)+16)
aK= *_i32(a,uint32(Z)+244)
if aK!=0{k=d
goto c
}
aL=int32(*_u8(a,uint32(Z)+17))
if aL&128==0{k=d
goto c
}
aM=int32(*_u8(a,uint32(b)+9))
if aM!=0{goto F
}
G:aO= *_i32(a,uint32(d)+24)
aP=Fn13285(m,aO,i,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=int32(*_u8(a,uint32(l1)+27))
if aR==0{goto b
}
C= *_i32(a,uint32(b))
aS= *_i32(a,uint32(b)+4)
aT= *_i32(a,uint32(l1)+12)
D=l0+aT
ab= *_i32(a,uint32(b)+8)
*_i32(a,uint32(D)+8)=ab
*_i32(a,uint32(D)+4)=aS
*_i32(a,uint32(D))=C
if ab&65280==0{goto b
}
aU= *_i32(a,uint32(C))
*_i32(a,uint32(C))=aU+1
goto b
B:v=Fn13494(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if v==0{e=28089048
goto e
}
aA= *_i32(a,uint32(v)+16)
d=v
w=aA
goto C
a:return 0
D:S= *_i32(a,uint32(j))
if 2<=uint32(S){goto H
}
x=j
I:y= *_i32(a,uint32(x)+16)
aH= *_i32(a,uint32(x)+12)
an= *_i64(a,uint32(i)+8)
U= *_i32(a,uint32(y+(aH|base.I32_wrap_i64(an))<<2))
if U== -1{goto J
}
z=U+y
V= *_i32(a,uint32(z)+24)
if V==i{B=z
goto m
}
r=z
s=V
K:bz= *_i64(a,uint32(r)+16)
if bz!=an{goto f
}
if s==0{goto f
}
W= *_i32(a,uint32(s)+16)
aI= *_i32(a,uint32(i)+16)
if W!=aI{goto f
}
aJ=Fn37983(m,s+20,i+20,W)
a=m.M
if aJ==0{B=r
goto m
}
f:X= *_i32(a,uint32(r)+12)
if X== -1{goto L
}
A=X+y
Y= *_i32(a,uint32(A)+24)
if Y!=i{r=A
s=Y
goto K
}
B=A
m:t=B
n:if t!=0{g=t
goto g
}
goto E
H:aF=int32(*_u8(a,uint32(j)+4))
if aF&64==0{goto M
}
N:T=Fn13279(m,j)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(d)+24)=T
x=T
goto I
M: *_i32(a,uint32(j))=S-1
goto N
J:t=0
goto n
L:t=0
goto n
F:aa= *_i32(a,uint32(b))
aN= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=aN+1
goto G
t:ac=E
goto u
z:H= *_i32(a,uint32(g))
a4= *_i32(a,uint32(H)+24)
if a4!=0{goto O
}
ae=H+8
a9=int32(*_u8(a,uint32(H)+17))
if a9==0{h=ae
goto i
}
I=ae
goto A
O:a5= *_i32(a,uint32(l0)+12)
a6= *_i32(a,uint32(a5)+4)
a7=Fn12092(m,g,b,1,int32(uint32(a6)>>31),f+12)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
n=a7
goto j
w:ai= *_i32(a,uint32(e))
aj=ai+8
bq=int32(*_u8(a,uint32(ai)+17))
if bq==0{u=aj
goto h
}
N=aj
goto x
y:Fn13802(m,l)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto d
goto d
}
func Fn14270(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,bs,c,u,bt,F,Y,bu,b,Z,j,G,aa,bv,at,bw int32
var au,bx,r,H,av,aw,k,ax,ay,by,ab,z,I,f,az,bz int32
var bA,aA,bB,A,aB,aC,aD,l,aE,aF,bC,aG,g,bD,aH,ac int32
var J,i,K,bE,v,n,aI,o,s,p,t,aJ,bF,w,ad,aK int32
var ae,L,aL,x,aM,aN,B,N,aO,aP,aQ,aR,aS,d,C,af int32
var aT,ag,ah,O,aU,y,aV,aW,D,P,aX,aY,aZ,a0,a1,e int32
var ai,bG,a2,Q,E,bH,bI,h,a3,aj,ak,a4,a5,R,a6,a7 int32
var bJ,bK,a8,a9,S,bL,al,ba,am,an,bb,bc,T,bd,bM,bN int32
var ao,be,ap,aq,bf,bg,U,bh,bO,V,W,ar,bi,bP,bQ,bR int32
var bS,bT,bU,bV,bW,bX,X,bj,bk,bY,bl,bm,bZ,b0,as,b1 int32
var bn,bo,bp,b2,bq,br int32
_,_,_,_,_=bQ,bT,bW,bZ,b1
q=0
bs=m.G0
c=bs-16
m.G0=c
u= *(*int32)(unsafe.Add(a,_consts[89]))
if l0<=q{goto l
}
bt= *(*int32)(unsafe.Add(a,_consts[90]))
if bt<=u{goto l
}
F=u
Y=l0
s:bu=m.G0
b=bu-16
m.G0=b
Z= *(*int32)(unsafe.Add(a,_consts[90]))
if Z<=F{z=F
I=Z
goto m
}
j=F
G=Z
t:aa= *(*int32)(unsafe.Add(a,_consts[91]))
bv=Fn14262(m,aa+j,G-j,b+12)
a=m.M
if bv<=0{r=G
H=aa
goto n
}
at= *_i32(a,uint32(b)+12)
if at== -1{r=G
H=aa
goto n
}
bw=Fn37835(m,at)
a=m.M
au= *(*int32)(unsafe.Add(a,_consts[90]))
if bw!=0{z=j
I=au
goto m
}
bx= *(*int32)(unsafe.Add(a,_consts[91]))
r=au
H=bx
n:if r<=j{g=r
goto c
}
av=Fn14262(m,j+H,r-j,b+12)
a=m.M
if av<=0{goto u
}
aw=av
v:k=aw+j
w:if r<=k{goto f
}
ax=Fn14262(m,k+H,r-k,b+12)
a=m.M
if ax<=0{goto f
}
ay= *_i32(a,uint32(b)+12)
if ay<128{goto f
}
by=Fn37843(m,ay)
a=m.M
if by==0{k=k+ax
goto w
}
f:ab= *(*int32)(unsafe.Add(a,_consts[90]))
if k<ab{j=k
G=ab
goto t
}
z=k
I=ab
m:if I<=z{goto x
}
f=z
az=I
y:bz= *(*int32)(unsafe.Add(a,_consts[91]))
bA=Fn14262(m,bz+f,az-f,b+12)
a=m.M
if bA<=0{g=f
goto c
}
aA= *_i32(a,uint32(b)+12)
if aA== -1{g=f
goto c
}
bB=Fn37835(m,aA)
a=m.M
if bB==0{g=f
goto c
}
A= *(*int32)(unsafe.Add(a,_consts[90]))
if A<=f{goto z
}
aB= *(*int32)(unsafe.Add(a,_consts[91]))
aC=Fn14262(m,aB+f,A-f,b+12)
a=m.M
if aC<=0{goto A
}
aD=aC
B:l=aD+f
C:if A<=l{goto g
}
aE=Fn14262(m,l+aB,A-l,b+12)
a=m.M
if aE<=0{goto g
}
aF= *_i32(a,uint32(b)+12)
if aF<128{goto g
}
bC=Fn37843(m,aF)
a=m.M
if bC==0{l=l+aE
goto C
}
g:aG= *(*int32)(unsafe.Add(a,_consts[90]))
if l<aG{f=l
az=aG
goto y
}
g=l
c:m.G0=b+16
if uint32(Y)<2{i=g
goto d
}
bD= *(*int32)(unsafe.Add(a,_consts[90]))
if g<bD{F=g
Y=Y-1
goto s
}
i=g
d:K= *(*int32)(unsafe.Add(a,_consts[89]))
Fn14256(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto e
}
if i<K{goto D
}
v=K
E:if K<i{goto F
}
n=K
G:if n<=v{X=q
bj=q
goto H
}
aI=l1&255
o=v
s=q
p=q
t=q
aJ=q
I:bF= *(*int32)(unsafe.Add(a,_consts[91]))
w=bF+o
ad=n-o
aK=c+12
if ad==0{goto J
}
ae=int32(*_u8(a,uint32(w)))
L=base.I32_extend8_s(ae)
if 0<=L{goto K
}
aL=L+62
if uint32(aL&255)<30{x=2
goto o
}
if L&-16== -32{x=3
goto o
}
if uint32((L+11)&255)<251{goto L
}
x=4
o:if ad==1{goto M
}
aM=int32(*_u8(a,uint32(w)+1))
if aM&192!=128{goto N
}
aN=int32(base.Ui32(int32(127))>>(uint(x)%32))&ae
B=aM&63|aN<<6
switch x-3{case 0:goto O
case 1:goto P
default:}
h:if 30<=uint32(aL&255){goto Q
}
aS=B
R: *_i32(a,uint32(aK))=aS
d=x
a:if d<=0{goto S
}
C=d
T:af=0
aT= *(*int32)(unsafe.Add(a,_consts[90]))
if aT<=o{Q=af
goto i
}
ag=aT-o
if ag==0{goto U
}
ah=int32(*_u8(a,uint32(w)))
O=base.I32_extend8_s(ah)
if 0<=O{goto V
}
aU=O+62
if uint32(aU&255)<30{y=2
goto p
}
if O&-16== -32{y=3
goto p
}
if uint32((O+11)&255)<251{goto W
}
y=4
p:if ag==1{goto X
}
aV=int32(*_u8(a,uint32(w)+1))
if aV&192!=128{goto Y
}
aW=int32(base.Ui32(int32(127))>>(uint(y)%32))&ah
D=aV&63|aW<<6
switch y-3{case 0:goto Z
case 1:goto aa
default:}
j:if 30<=uint32(aU&255){goto ab
}
a1=D
ac: *_i32(a,uint32(c))=a1
e=y
b:if e<=0{Q=af
goto i
}
ai= *_i32(a,uint32(c))
if ai== -1{Q=af
goto i
}
if 10<=uint32(ai-48){goto ad
}
a2=1
ae:Q=base.B2i32(a2!=0)
i:E= *_i32(a,uint32(c)+12)
if E== -1{goto k
}
if base.B2i32(aI==99)&(aJ^1)|base.B2i32(aI==117)!=0{goto af
}
bI=Fn37841(m,E,0)
a=m.M
h=bI
ag:if 127<uint32(E){goto q
}
if 127<h{goto q
}
a3=p+2
if uint32(t)<uint32(a3){goto ah
}
R=s
a6=t
ai: *_u8(a,uint32(R+p))=uint8(h)
a7=p+1
bJ=0
*_u8(a,uint32(R+a7))=uint8(bJ)
V=R
W=a7
ar=a6
r:bi=o+C
if bi<n{o=bi
s=V
p=W
t=ar
aJ=Q
goto I
}
X=V
bj=W
H:bk= *(*int32)(unsafe.Add(a,_consts[89]))
bY= *(*int32)(unsafe.Add(a,_consts[90]))
bl=bY-n+1
if bl!=0{goto aj
}
ak: *(*int32)(unsafe.Add(a,_consts[89]))=v
bZ=28158652
b0= *(*int32)(unsafe.Add(a,_consts[90]))
as=b0+(v-n)
*(*int32)(unsafe.Add(a,_consts[90]))=as
b1=28158656
bn= *(*int32)(unsafe.Add(a,_consts[92]))
if bn<as{goto al
}
bo=as
am: *(*int32)(unsafe.Add(a,_consts[92]))=bo
if X!=0{goto an
}
bp=9844351
ao:Fn14257(m,bp,bj)
a=m.M
b2=m.ExcPending
if b2!=0{goto e
}
if l0<0{goto ap
}
aq:Fn38023(m,X)
a=m.M
m.G0=c+16
return
l:if 0<=l0{i=u
goto d
}
if u<=0{i=u
goto d
}
aH=u
ac=l0+1
ar:J=Fn14268(m,aH)
a=m.M
if ac==0{i=J
goto d
}
if 0<J{aH=J
ac=ac+1
goto ar
}
i=J
goto d
u: *_i32(a,uint32(b)+12)= -1
aw=1
goto v
x:g=z
goto c
z:g=A
goto c
A: *_i32(a,uint32(b)+12)= -1
aD=1
goto B
e:return
D:v=i
goto E
F:n=i
goto G
as:bV= *(*int32)(unsafe.Add(a,_consts[93]))
bW=Fn37951(m,9722571,24,1,bV)
a=m.M
bX=m.ExcPending
if bX!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
at:bS= *(*int32)(unsafe.Add(a,_consts[93]))
bT=Fn37951(m,9722571,24,1,bS)
a=m.M
bU=m.ExcPending
if bU!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
au:bP= *(*int32)(unsafe.Add(a,_consts[93]))
bQ=Fn37951(m,9722571,24,1,bP)
a=m.M
bR=m.ExcPending
if bR!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
J:d=0
goto a
K: *_i32(a,uint32(aK))=ae
d=1
goto a
L:d=0
goto a
M:d= -1
goto a
N:d=0
goto a
O:if uint32(B)<32{goto av
}
if 13<uint32(aN){goto h
}
if uint32(B)<=863{goto h
}
d=0
goto a
P:if 4294967040<=uint32(B-272){goto h
}
d=0
goto a
av:d=0
goto a
Q:N=2
aO=B
aw:if ad==N{goto ax
}
aP=int32(*_u8(a,uint32(w+N)))
if aP&192!=128{goto ay
}
aQ=aP&63|aO<<6
aR=N+1
if x!=aR{N=aR
aO=aQ
goto aw
}
aS=aQ
goto R
ax:d= -1
goto a
ay:d=0
goto a
S: *_i32(a,uint32(c)+12)= -1
C=base.B2i32(o!=n)
goto T
U:e=0
goto b
V: *_i32(a,uint32(c))=ah
e=1
goto b
W:e=0
goto b
X:e= -1
goto b
Y:e=0
goto b
Z:if uint32(D)<32{goto az
}
if 13<uint32(aW){goto j
}
if uint32(D)<=863{goto j
}
e=0
goto b
aa:if 4294967040<=uint32(D-272){goto j
}
e=0
goto b
az:e=0
goto b
ab:P=2
aX=D
aA:if ag==P{goto aB
}
aY=int32(*_u8(a,uint32(w+P)))
if aY&192!=128{goto aC
}
aZ=aY&63|aX<<6
a0=P+1
if y!=a0{P=a0
aX=aZ
goto aA
}
a1=aZ
goto ac
aB:e= -1
goto b
aC:e=0
goto b
ad:bG=Fn37836(m,ai)
a=m.M
a2=base.B2i32(bG!=0)
goto ae
k:bN= *(*int32)(unsafe.Add(a,_consts[91]))
ao=C+p
be=ao+1
if uint32(t)<uint32(be){goto aD
}
U=s
bh=t
aE:if C!=0{goto aF
}
aG:bO=0
*_u8(a,uint32(ao+U))=uint8(bO)
V=U
W=ao
ar=bh
goto r
af:bH=Fn37841(m,E,1)
a=m.M
h=bH
goto ag
q:if E==h{goto k
}
if 65407<uint32(h-128){goto k
}
if 2048<=uint32(h){goto aH
}
a8=int32(uint32(h)>>6)| -64
a9=c|1
S=2
aI:bL=h&63|128
*_u8(a,uint32(a9))=uint8(bL)
*_u8(a,uint32(c))=uint8(a8)
al=S+p
ba=al+1
if uint32(t)<uint32(ba){goto aJ
}
T=s
bd=t
aK:if S!=0{goto aL
}
aM:bM=0
*_u8(a,uint32(al+T))=uint8(bM)
V=T
W=al
ar=bd
goto r
ah:aj=1
ak=a3<<(uint(aj)%32)
if uint32(ak)<=uint32(aj){goto aN
}
a4=ak
aO:a5=Fn38025(m,s,a4)
a=m.M
if a5==0{goto au
}
R=a5
a6=ak
goto ai
aN:a4=aj
goto aO
aH:bK=int32(uint32(h)>>6)&63|128
*_u8(a,uint32(c)+1)=uint8(bK)
a8=int32(uint32(h)>>12)| -32
a9=c|2
S=3
goto aI
aJ:am=1
an=ba<<(uint(am)%32)
if uint32(an)<=uint32(am){goto aP
}
bb=an
aQ:bc=Fn38025(m,s,bb)
a=m.M
if bc==0{goto at
}
T=bc
bd=an
goto aK
aP:bb=am
goto aQ
aL:base.MemoryCopy(m,T+p,c,S)
goto aM
aD:ap=1
aq=be<<(uint(ap)%32)
if uint32(aq)<=uint32(ap){goto aR
}
bf=aq
aS:bg=Fn38025(m,s,bf)
a=m.M
if bg==0{goto as
}
U=bg
bh=aq
goto aE
aR:bf=ap
goto aS
aF:base.MemoryCopy(m,U+p,o+bN,C)
goto aG
aj:bm= *(*int32)(unsafe.Add(a,_consts[91]))
base.MemoryCopy(m,bm+v,bm+n,bl)
goto ak
al:bo=bn
goto am
an:bp=X
goto ao
ap:bq= *(*int32)(unsafe.Add(a,_consts[90]))
if bk<bq{goto aT
}
br=bq
aU: *(*int32)(unsafe.Add(a,_consts[89]))=br
goto aq
aT:br=bk
goto aU
}
func Fn14404(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,al,b,am,an,ao,c,n,I,o,ap,aq,ar,J,K,i int32
var as,at,L,au,p,s,t,N,av,u,O,v,P,w,aw,ax int32
var j,ay,az,Q,aA,aB,x,aC,y,R,aD,aE,S,e,aF,aG int32
var aH,aI,aJ,aK,g,aL,aM,T,aN,q,z,A,U,aO,B,V int32
var C,W,D,aP,aQ,k,aR,aS,X,aT,aU,E,aV,F,Y,Z int32
var aW,G,aX,aa,ab,aY,aZ,ac,ad,a0,a1,ae,af,a2,a3,ag int32
var r,ah,l,ai,aj,d int32
var f,a4,a5,ak,a6,a7,a8,h,a9,ba int64
H=0
al=m.G0
b=al-16
m.G0=b
*_i32(a,uint32(b)+12)=H
*_i64(a,uint32(b))=0
am= *_i32(a,uint32(l0)+156)
if am==H{goto h
}
i:c= *_i32(a,uint32(l0)+144)
if c==0{goto c
}
if l2==0{goto j
}
K= *_i32(a,uint32(c))
if uint32(K-2)<4{S=K
e=c
goto e
}
i=0
as=Fn14410(m,l0,i,i,i)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as==0{d=i
goto a
}
L= *_i32(a,uint32(l0)+200)
au= *_i32(a,uint32(l0)+196)
if L==au{goto k
}
y=L
l:R=4
*_i32(a,uint32(y))=R
*_i32(a,uint32(l0)+200)=y+R
*_i32(a,uint32(l0)+204)=5
*_i32(a,uint32(l1))=3
*_i32(a,uint32(l1)+52)=0
f=0
*_i64(a,uint32(l1)+44)=f
*_i64(a,uint32(l1)+36)=f
*_i64(a,uint32(l1)+28)=f
*_i64(a,uint32(l1)+20)=f
*_i64(a,uint32(l1)+12)=f
*_i64(a,uint32(l1)+4)=f
a4= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l1)+32)=a4
aD= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+40)=aD
a5= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l1)+44)=a5
aE= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+52)=aE
*_i64(a,uint32(l1)+12)=4294967296
*_i64(a,uint32(l1)+4)=f
d=1
a:m.G0=b+16
return d
c:d=0
goto a
h:an=Fn14413(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an==0{goto c
}
goto i
b:return 0
e:if S!=2{goto m
}
*_i32(a,uint32(l0)+204)=23
ac=2
*_i32(a,uint32(l1))=ac
ad=0
*_i32(a,uint32(l1)+52)=ad
h=0
*_i64(a,uint32(l1)+44)=h
*_i64(a,uint32(l1)+36)=h
*_i64(a,uint32(l1)+28)=h
*_i64(a,uint32(l1)+20)=h
*_i64(a,uint32(l1)+12)=h
*_i64(a,uint32(l1)+4)=h
a0= *_i32(a,uint32(e)+24)
*_i32(a,uint32(l1)+40)=a0
a9= *_i64(a,uint32(e)+16)
*_i64(a,uint32(l1)+32)=a9
a1= *_i32(a,uint32(e)+36)
*_i32(a,uint32(l1)+52)=a1
ba= *_i64(a,uint32(e)+28)
*_i64(a,uint32(l1)+44)=ba
*_i32(a,uint32(l0)+156)=ad
ae= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=ae+40
af=1
a2= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=a2+af
a3= *_i32(a,uint32(ae))
*_i32(a,uint32(l0)+128)=base.B2i32(a3==ac)
d=af
goto a
j:n=c
n:I= *_i32(a,uint32(n))
if I!=6{S=I
e=n
goto e
}
o=0
*_i32(a,uint32(l0)+156)=o
*_i32(a,uint32(l0)+128)=o
*_i32(a,uint32(l0)+144)=n+40
ap= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=ap+1
aq=Fn14413(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq==0{d=o
goto a
}
J= *_i32(a,uint32(l0)+144)
if J!=0{n=J
goto n
}
d=o
goto a
o: *_i32(a,uint32(l0))=1
d=i
goto a
k:p=l0+192
s=l0+200
t=l0+196
N=0
av= *_i32(a,uint32(t))
u= *_i32(a,uint32(p))
O=av-u
if 1073741822<O{x=N
goto f
}
v=1
P=O<<(uint(v)%32)
if uint32(P)<=uint32(v){goto p
}
w=P
q:if u!=0{goto r
}
ax=Fn38022(m,w)
a=m.M
j=ax
s:if j==0{x=N
goto f
}
ay= *_i32(a,uint32(s))
az= *_i32(a,uint32(p))
*_i32(a,uint32(s))=j+(ay-az)
Q=1
aA= *_i32(a,uint32(t))
aB= *_i32(a,uint32(p))
*_i32(a,uint32(t))=j+(aA-aB)<<(uint(Q)%32)
*_i32(a,uint32(p))=j
x=Q
f:if x==0{goto o
}
aC= *_i32(a,uint32(s))
y=aC
goto l
p:w=v
goto q
r:aw=Fn38025(m,u,w)
a=m.M
j=aw
goto s
d:ag= *_i32(a,uint32(b)+12)
if ag!=0{goto t
}
u:r= *_i32(a,uint32(b))
ah= *_i32(a,uint32(b)+4)
if r!=ah{goto v
}
w:if r!=0{goto x
}
y:goto c
z: *_i32(a,uint32(l0))=1
goto d
m:ak= *_i64(a,uint32(e)+16)
aF= *_i32(a,uint32(e)+24)
aG=Fn14410(m,l0,b+12,b,b|4)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if aG==0{goto c
}
aI= *_i32(a,uint32(l0)+156)
if aI==0{goto A
}
B:g= *_i32(a,uint32(l0)+144)
if g==0{goto d
}
aL= *_i32(a,uint32(g))
if aL!=5{goto C
}
T= *_i32(a,uint32(l0)+200)
aN= *_i32(a,uint32(l0)+196)
if T==aN{goto D
}
F=T
E:Y=4
*_i32(a,uint32(F))=Y
*_i32(a,uint32(l0)+200)=F+Y
Z=3
*_i32(a,uint32(l0)+204)=Z
a7= *_i64(a,uint32(g)+28)
aW= *_i32(a,uint32(g)+36)
G=0
*_i32(a,uint32(l1)+28)=G
*_i64(a,uint32(l1)+20)=0
*_i32(a,uint32(l1)+52)=aW
*_i64(a,uint32(l1)+44)=a7
*_i32(a,uint32(l1)+40)=aF
aX= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+4)=aX
*_i32(a,uint32(l1)+16)=G
a8= *_i64(a,uint32(b))
*_i64(a,uint32(l1)+8)=a8
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(base.I32_wrap_i64(ak))|ak&-4294967296
*_i32(a,uint32(l1))=Z
*_i32(a,uint32(l0)+156)=G
aa= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=aa+40
ab=1
aY= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=aY+ab
aZ= *_i32(a,uint32(aa))
*_i32(a,uint32(l0)+128)=base.B2i32(aZ==2)
d=ab
goto a
A:aJ=Fn14413(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ==0{goto d
}
goto B
C:a6= *_i64(a,uint32(g)+16)
aM= *_i32(a,uint32(g)+24)
*_i32(a,uint32(l0)+24)=aM
*_i64(a,uint32(l0)+16)=a6
*_i32(a,uint32(l0)+4)=9336088
*_i32(a,uint32(l0))=4
goto d
D:q=l0+192
z=l0+200
A=l0+196
U=0
aO= *_i32(a,uint32(A))
B= *_i32(a,uint32(q))
V=aO-B
if 1073741822<V{E=U
goto g
}
C=1
W=V<<(uint(C)%32)
if uint32(W)<=uint32(C){goto F
}
D=W
G:if B!=0{goto H
}
aQ=Fn38022(m,D)
a=m.M
k=aQ
I:if k==0{E=U
goto g
}
aR= *_i32(a,uint32(z))
aS= *_i32(a,uint32(q))
*_i32(a,uint32(z))=k+(aR-aS)
X=1
aT= *_i32(a,uint32(A))
aU= *_i32(a,uint32(q))
*_i32(a,uint32(A))=k+(aT-aU)<<(uint(X)%32)
*_i32(a,uint32(q))=k
E=X
g:if E==0{goto z
}
aV= *_i32(a,uint32(z))
F=aV
goto E
F:D=C
goto G
H:aP=Fn38025(m,B,D)
a=m.M
k=aP
goto I
t:Fn38023(m,ag)
a=m.M
goto u
v:l=ah-8
J:ai= *_i32(a,uint32(l))
if ai!=0{goto K
}
L:aj= *_i32(a,uint32(l+4))
if aj!=0{goto M
}
N:if l!=r{l=l-8
goto J
}
goto w
K:Fn38023(m,ai)
a=m.M
goto L
M:Fn38023(m,aj)
a=m.M
goto N
x:Fn38023(m,r)
a=m.M
goto y
}
func Fn14805(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{a:=m.M
var f,cC,d,S,aJ,aK,aL,T,w,aM,U,cD,aN,cE,cF,r int32
var aO,aP,aQ,aR,e,b,aS,x,aT,V,cG,aU,cH,aV,aW,aX int32
var W,aY,X,y,cI,aZ,z,Y,i,a0,a1,a2,a3,a4,Z,aa int32
var ab,A,ac,a5,a6,ad,ae,a7,a8,af,a9,B,ba,bb,bc,bd int32
var C,be,ag,cJ,bf,cK,bg,bh,bi,ah,bj,ai,D,cL,bk,E int32
var aj,j,bl,bm,bn,bo,bp,ak,al,am,F,an,bq,br,ao,ap int32
var bs,bt,aq,bu,G,k,l,cM,cN,ar,cO,bv,cP,bw,bx,as int32
var by,H,cQ,bz,bA,bB,I,bC,at,n,bD,bE,bF,bG,au,av int32
var aw,J,ax,bH,bI,ay,az,bJ,bK,aA,bL,bM,bN,cR,g,cS int32
var bO,K,s,cT,L,bP,bQ,N,cU,O,bR,cV,cW,cX,aB,bS int32
var aC,bT,bU,bV,cY,bW,cZ,bX,bY,bZ,b0,b1,b2,c0,c1,t int32
var b3,b4,b5,b6,b7,c2,b8,o,c3,c4,aD,c5,h,c6,aE,p int32
var b9,ca,cb,cc,P,Q,cd,c7,c8,c9,da,aF,ce,aG,cf,cg int32
var ch,db,dc,ci,cj,ck,cl,q,cm,dd,de,df,dg,aH,aI,cn int32
var co,cp,dh,di,cq,cr,cs,dj,dk,u,ct,cu,cv,cw,R,cx int32
var dl,dm,v,cy,cz,cA,cB,c int32
f=0
cC=m.G0
d=cC-16
m.G0=d
*_i32(a,uint32(d)+12)=l4
S=(f-l7)&3
aJ=l8-S
if uint32(aJ)<=uint32(l8){goto j
}
aK=f
k:if uint32(aK)<6916{goto l
}
if l1==0{c=f
goto a
}
if l3==0{c=f
goto a
}
if 131072<uint32(l3){goto m
}
if 12<uint32(l5){goto n
}
if 255<uint32(l4){goto o
}
if l4==0{goto p
}
T=l4
q:w=l0+l1
aM=0
U=base.B2i32(l10==aM)|base.B2i32(l11&4==aM)
if U!=0{goto c
}
cD= *_i32(a,uint32(l10))
if cD!=2{goto c
}
aN=w-l0
if l6==0{goto r
}
cF=Fn14802(m,l0,aN,l2,l3,l9)
a=m.M
r=cF
s:if uint32(r)<=4294967176{goto t
}
aQ=r
u:aR=aQ
v:c=aR
a:m.G0=d+16
return c
j:aK=aJ
goto k
l:c= -66
goto a
m:c= -72
goto a
n:c= -44
goto a
o:c= -46
goto a
p:aL=255
*_i32(a,uint32(d)+12)=aL
T=aL
goto q
c:e=l7+S
if uint32(S)<=uint32(l8){goto w
}
b=0
x:if uint32(l3)<40960{goto d
}
if l11&8==0{goto d
}
*_i32(a,uint32(d)+8)=T
aS=d+8
x= *_i32(a,uint32(aS))
aT=x<<2+4
if aT!=0{goto y
}
z:V=l2
A:cG=int32(*_u8(a,uint32(V)))
aU=b+cG<<2
cH= *_i32(a,uint32(aU))
aV=1
*_i32(a,uint32(aU))=cH+aV
aW=V+aV
if uint32(aW)<uint32(l2+4096){V=aW
goto A
}
aX=2
W=b+x<<(uint(aX)%32)
aY=x+aX
X=x+1
B:y=aY-1
cI= *_i32(a,uint32(W))
if cI==0{W=W-4
aY=y
X=X+3
goto B
}
aZ=y-1
*_i32(a,uint32(aS))=aZ
z=0
if 3<=uint32(aZ){goto C
}
a5=z
a6=z
D:ad=a5
ae=b+a6<<2
a7=X&3
E:a8= *_i32(a,uint32(ae))
if uint32(ad)<uint32(a8){goto F
}
af=ad
G:a9=a7-1
if a9!=0{ad=af
ae=ae+4
a7=a9
goto E
}
B=af
H:if 4294967176<uint32(B){goto I
}
*_i32(a,uint32(d)+4)=T
ba=4
bb=d+ba
bc=4096
bd=l2+l3-bc
C= *_i32(a,uint32(bb))
be=C<<2+ba
if be!=0{goto J
}
K:ag=bd
L:cJ=int32(*_u8(a,uint32(ag)))
bf=b+cJ<<2
cK= *_i32(a,uint32(bf))
bg=1
*_i32(a,uint32(bf))=cK+bg
bh=ag+bg
if uint32(bh)<uint32(bd+bc){ag=bh
goto L
}
bi=2
ah=b+C<<(uint(bi)%32)
bj=C+bi
ai=C+1
M:D=bj-1
cL= *_i32(a,uint32(ah))
if cL==0{ah=ah-4
bj=D
ai=ai+3
goto M
}
bk=D-1
*_i32(a,uint32(bb))=bk
E=0
if 3<=uint32(bk){goto N
}
bq=E
br=E
O:ao=bq
ap=b+br<<2
bs=ai&3
P:bt= *_i32(a,uint32(ap))
if uint32(ao)<uint32(bt){goto Q
}
aq=ao
R:bu=bs-1
if bu!=0{ao=aq
ap=ap+4
bs=bu
goto P
}
G=aq
S:if 4294967176<uint32(G){goto T
}
if uint32(G+B)<69{c=f
goto a
}
d:k=d+12
l=b+2052
if l&3!=0{goto U
}
cM= *_i32(a,uint32(k))
if uint32(cM)<=254{goto V
}
*_i32(a,uint32(k))=255
if uint32(l3)<=1499{goto W
}
cR=Fn14786(m,b,k,l2,l3,0,l)
a=m.M
g=cR
b:if 4294967176<uint32(g){goto X
}
if l3==g{goto Y
}
if uint32(g)<=uint32(int32(uint32(l3)>>7)+4){c=f
goto a
}
if l10==0{goto e
}
bO= *_i32(a,uint32(l10))
if bO==1{goto Z
}
b0=bO
aa:b1=0
if U|base.B2i32(b0==b1)==b1{goto f
}
e:if l5!=0{goto ab
}
b7=11
ac:c2= *_i32(a,uint32(d)+12)
b8=4864
o=b+1024
c3=Fn14803(m,b7,l3,c2,l,b8,o,e,l11)
a=m.M
c4= *_i32(a,uint32(d)+12)
aD=Fn14797(m,o,e,c4,c3,l,b8)
a=m.M
if 4294967176<uint32(aD){goto ad
}
c5= *_i32(a,uint32(d)+12)
h=Fn14796(m,l0,l1,o,c5,aD,l,748)
a=m.M
if 4294967176<uint32(h){goto ae
}
if l10!=0{goto af
}
if uint32(h+12)<uint32(l3){goto g
}
c=f
goto a
r:cE=Fn14801(m,l0,aN,l2,l3,l9)
a=m.M
r=cE
goto s
t:if r==0{goto ag
}
aO=l0+r-l0
if uint32(aO)<uint32(l3-1){goto ah
}
aP=0
ai:aQ=aP
goto u
ag:aR=0
goto v
ah:aP=aO
goto ai
w:b=e
goto x
y:base.MemoryFill(m,b,int32(0),aT)
goto z
C:Y=z
i=b
a0=z
aj:a1= *_i32(a,uint32(i+12))
a2= *_i32(a,uint32(i+8))
a3= *_i32(a,uint32(i+4))
a4= *_i32(a,uint32(i))
if uint32(Y)<uint32(a4){goto ak
}
Z=Y
al:if uint32(Z)<uint32(a3){goto am
}
aa=Z
an:if uint32(aa)<uint32(a2){goto ao
}
ab=aa
ap:if uint32(ab)<uint32(a1){goto aq
}
A=ab
ar:ac=a0+4
if y&-4!=ac{Y=A
i=i+16
a0=ac
goto aj
}
if y&3==0{B=A
goto H
}
a5=A
a6=ac
goto D
ak:Z=a4
goto al
am:aa=a3
goto an
ao:ab=a2
goto ap
aq:A=a1
goto ar
F:af=a8
goto G
I:c=B
goto a
J:base.MemoryFill(m,b,int32(0),be)
goto K
N:aj=E
j=b
bl=E
as:bm= *_i32(a,uint32(j+12))
bn= *_i32(a,uint32(j+8))
bo= *_i32(a,uint32(j+4))
bp= *_i32(a,uint32(j))
if uint32(aj)<uint32(bp){goto at
}
ak=aj
au:if uint32(ak)<uint32(bo){goto av
}
al=ak
aw:if uint32(al)<uint32(bn){goto ax
}
am=al
ay:if uint32(am)<uint32(bm){goto az
}
F=am
aA:an=bl+4
if D&-4!=an{aj=F
j=j+16
bl=an
goto as
}
if D&3==0{G=F
goto S
}
bq=F
br=an
goto O
at:ak=bp
goto au
av:al=bo
goto aw
ax:am=bn
goto ay
az:F=bm
goto aA
Q:aq=bt
goto R
T:c=G
goto a
U:g= -1
goto b
V:cN=Fn14786(m,b,k,l2,l3,1,l)
a=m.M
g=cN
goto b
W:base.MemoryFill(m,b,int32(0),int32(1024))
if l3==0{bN=0
*_i32(a,uint32(k))=bN
g=bN
goto b
}
ar=l2
aB:cO=int32(*_u8(a,uint32(ar)))
bv=b+cO<<2
cP= *_i32(a,uint32(bv))
bw=1
*_i32(a,uint32(bv))=cP+bw
bx=ar+bw
if uint32(bx)<uint32(l2+l3){ar=bx
goto aB
}
as=b+1020
by=257
aC:H=by-1
cQ= *_i32(a,uint32(as))
if cQ==0{as=as-4
by=H
goto aC
}
bz=H-1
*_i32(a,uint32(k))=bz
bA=3
bB=H&bA
I=0
if uint32(bA)<=uint32(bz){goto aD
}
bH=I
bI=I
aE:ay=bI
az=b+bH<<2
bJ=bB
aF:bK= *_i32(a,uint32(az))
if uint32(ay)<uint32(bK){goto aG
}
aA=ay
aH:bL=bJ-1
if bL!=0{ay=aA
az=az+4
bJ=bL
goto aF
}
bM=aA
aI:g=bM
goto b
aD:bC=I
at=I
n=b
aJ:bD= *_i32(a,uint32(n+12))
bE= *_i32(a,uint32(n+8))
bF= *_i32(a,uint32(n+4))
bG= *_i32(a,uint32(n))
if uint32(at)<uint32(bG){goto aK
}
au=at
aL:if uint32(au)<uint32(bF){goto aM
}
av=au
aN:if uint32(av)<uint32(bE){goto aO
}
aw=av
aP:if uint32(aw)<uint32(bD){goto aQ
}
J=aw
aR:ax=bC+4
if H&-4!=ax{bC=ax
at=J
n=n+16
goto aJ
}
if bB==0{bM=J
goto aI
}
bH=ax
bI=J
goto aE
aK:au=bG
goto aL
aM:av=bF
goto aN
aO:aw=bE
goto aP
aQ:J=bD
goto aR
aG:aA=bK
goto aH
X:c=g
goto a
Y:cS=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(l0))=uint8(cS)
c=1
goto a
f:b2=w-l0
if l6==0{goto aS
}
c1=Fn14802(m,l0,b2,l2,l3,l9)
a=m.M
t=c1
aT:if uint32(t)<=4294967176{goto aU
}
b5=t
aV:b6=b5
aW:c=b6
goto a
aX:if U!=0{goto e
}
goto f
Z:K= *_i32(a,uint32(d)+12)
s=0
cT=int32(*_u8(a,uint32(l9)+1))
if uint32(K)<=uint32(cT){goto aY
}
bY=s
aZ:if bY!=0{goto aX
}
bZ=0
*_i32(a,uint32(l10))=bZ
b0=bZ
goto aa
aY:if K!=0{goto a0
}
bT=s
bU=s
a1:bV=bU<<2
cY= *_i32(a,uint32(e+bV))
bW=0
cZ=int32(*_u8(a,uint32(l9+4+bV)))
bX=bT|base.B2i32(cY!=bW)&base.B2i32(cZ==bW)
a2:bY=base.B2i32(bX==0)
goto aZ
a0:L=l9+8
bP=s
bQ=s
N=e
a3:cU=int32(*_u8(a,uint32(L)))
O=0
bR=4
cV= *_i32(a,uint32(N+bR))
cW=int32(*_u8(a,uint32(L-bR)))
cX= *_i32(a,uint32(N))
aB=base.B2i32(cU==O)&base.B2i32(cV!=O)|(bP|base.B2i32(cW==O)&base.B2i32(cX!=O))
bS=8
aC=bQ+2
if(K+1)&-2!=aC{L=L+bS
bP=aB
bQ=aC
N=N+bS
goto a3
}
if K&1!=0{bX=aB
goto a2
}
bT=aB
bU=aC
goto a1
aS:c0=Fn14801(m,l0,b2,l2,l3,l9)
a=m.M
t=c0
goto aT
aU:if t==0{goto a4
}
b3=l0+t-l0
if uint32(b3)<uint32(l3-1){goto a5
}
b4=0
a6:b5=b4
goto aV
a4:b6=0
goto aW
a5:b4=b3
goto a6
ab:b7=l5
goto ac
ad:c=aD
goto a
ae:c=h
goto a
g:R=l0+h
if l9!=0{goto a7
}
a8:cx=w-R
if l6==0{goto a9
}
dm=Fn14802(m,R,cx,l2,l3,o)
a=m.M
v=dm
ba:if uint32(v)<=4294967176{goto bb
}
cA=v
bc:cB=cA
bd:c=cB
goto a
h: *_i32(a,uint32(l10))=0
goto g
be:if uint32(l3)<=uint32(h+12){c=f
goto a
}
goto h
af:c6= *_i32(a,uint32(l10))
if c6==0{goto be
}
aE=0
p= *_i32(a,uint32(d)+12)
if p<aE{goto i
}
b9=p+1
ca=0
if p!=0{goto bf
}
cf=ca
cg=aE
bg:ch=cg<<2
db=int32(*_u8(a,uint32(ch+(l9+4))))
dc= *_i32(a,uint32(e+ch))
ci=db*dc+cf
bh:if p==0{goto bi
}
ck=0
cl=ck
q=e
cm=ck
bj:dd=int32(*_u8(a,uint32(q+1028)))
de= *_i32(a,uint32(q))
df=int32(*_u8(a,uint32(q+1032)))
dg= *_i32(a,uint32(q+4))
aH=dd*de+cm+df*dg
aI=cl+2
if b9&-2!=aI{cl=aI
q=q+8
cm=aH
goto bj
}
if p&1!=0{cq=aH
goto bk
}
cn=aI
co=aH
bl:cp=cn<<2
dh=int32(*_u8(a,uint32(cp+(e+1028))))
di= *_i32(a,uint32(e+cp))
cq=dh*di+co
bk:if uint32(l3)<=uint32(h+12){goto i
}
cr=3
if uint32(int32(uint32(cq)>>(uint(cr)%32))+h)<uint32(int32(uint32(ci)>>(uint(cr)%32))){goto h
}
i:cs=w-l0
if l6==0{goto bm
}
dk=Fn14802(m,l0,cs,l2,l3,l9)
a=m.M
u=dk
bn:if uint32(u)<=4294967176{goto bo
}
cv=u
bp:cw=cv
bq:c=cw
goto a
bf:cb=ca
cc=aE
P=l9+8
Q=e
br:cd=4
c7=int32(*_u8(a,uint32(P-cd)))
c8= *_i32(a,uint32(Q))
c9=int32(*_u8(a,uint32(P)))
da= *_i32(a,uint32(Q+cd))
aF=c7*c8+cb+c9*da
ce=8
aG=cc+2
if b9&-2!=aG{cb=aF
cc=aG
P=P+ce
Q=Q+ce
goto br
}
if p&1!=0{ci=aF
goto bh
}
cf=aF
cg=aG
goto bg
bi:cj=0
cn=cj
co=cj
goto bl
bm:dj=Fn14801(m,l0,cs,l2,l3,l9)
a=m.M
u=dj
goto bn
bo:if u==0{goto bs
}
ct=l0+u-l0
if uint32(ct)<uint32(l3-1){goto bt
}
cu=0
bu:cv=cu
goto bp
bs:cw=0
goto bq
bt:cu=ct
goto bu
a7:base.MemoryCopy(m,l9,o,int32(1028))
goto a8
a9:dl=Fn14801(m,R,cx,l2,l3,o)
a=m.M
v=dl
goto ba
bb:if v==0{goto bv
}
cy=R+v-l0
if uint32(cy)<uint32(l3-1){goto bw
}
cz=0
bx:cA=cz
goto bc
bv:cB=0
goto bd
bw:cz=cy
goto bx
}
func Fn14824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var bv,c,bw,ad,E,ae,bx,by,af,ag,ah,ai,aj,ak,al,p int32
var F,am,bz,an,G,q,H,ao,bA,ap,bB,aq,bC,bD,I,ar int32
var as,w,at,J,au,bE,bF,av,aw,ax,bG,ay,K,az,bH,bI int32
var aA,aB,aC,bJ,aD,aE,aF,L,N,aG,aH,aI,aJ,bK,bL,bM int32
var bN,bO,g,aK,aL,aM,aN,h,bP,aO,bQ,r,O,aP,aQ,aR int32
var P,x,aS,aT,aU,aV,aW,i,s,bR,bS,aX,j,Q,bT,bU int32
var aY,R,aZ,t,y,k,a0,bV,bW,bX,bY,a1,a2,l,a3,n int32
var bZ,z,a4,a5,S,T,a6,b0,U,b1,b2,b3,a7,b4,b,b5 int32
var b6,b7,b8,b9,d,u,o,a8,V,W,A,a9,ba,bb,bc,bd int32
var v,be,bf,ca,bg,B,e,cb,bh,bi,cc,X,cd,bj,bk,Y int32
var Z,bl,bm,bn,bo,bp,bq,br,aa,bs,ab,C,ce,cf,cg,ch int32
var ci,cj,ck,cl,bt,cm,D,bu,cn,ac,f int32
var co,cp,cq,cr,cs,ct,cu,cv int64
bv=m.G0
c=bv-16
m.G0=c
bw= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c)+8)=bw
co= *_i64(a,uint32(l2))
*_i64(a,uint32(c))=co
if l9==0{goto d
}
ad= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(l1))
ae=(ad-E)>>3
bx= *_i32(a,uint32(l1)+36)
if bx==1{goto n
}
af=ae
o:if E==ad{goto d
}
ag=8
ah=l3+ag
ai=4
aj=l3+ai
ak=l2+ag
al=l2+ai
p=E
F=af
am=ae
p:bz=int32(*_u16(a,uint32(p+4)))
an=0
G=base.B2i32(bz==an)&base.B2i32(F!=an)
q= *_i32(a,uint32(p))
H=q-1
if uint32(H)<=2{goto q
}
w=q
r:if uint32(w)<4{at=w
goto e
}
cp= *_i64(a,uint32(l2))
*_i64(a,uint32(l2)+4)=cp
ay=w-3
s: *_i32(a,uint32(l2))=ay
t:if 4<=uint32(q){goto u
}
K=G+H
switch K{case 0:goto v
default:case 3:goto w
}
bH= *_i32(a,uint32(l3))
bI= *_i32(a,uint32(l3+K<<2))
aA=bH
aB=bI
x:if K==1{goto y
}
aC=aj
z:bJ= *_i32(a,uint32(aC))
*_i32(a,uint32(aj))=aA
*_i32(a,uint32(ah))=bJ
aD=aB
A: *_i32(a,uint32(l3))=aD
v:aE=1
aF=am-aE
if aF!=0{p=p+8
F=F-aE
am=aF
goto p
}
d:L= -70
if uint32(l5)<3{f=L
goto a
}
N=0
aG=3
aH=l4+aG
aI=l5-aG
aJ= *_i32(a,uint32(l1)+8)
bK= *_i32(a,uint32(l1)+12)
bL= *_i32(a,uint32(l0)+2152)
bM= *_i32(a,uint32(l0)+2156)
bN= *_i32(a,uint32(l0)+2384)
bO= *_i32(a,uint32(l0)+2388)
g=Fn14830(m,aH,aI,aJ,bK-aJ,l1,bL,bM,l0+188,bN,bO)
a=m.M
if g==N{h=N
goto f
}
if base.B2i32(g== -70)&base.B2i32(uint32(l7)<=uint32(aI))!=0{h=N
goto f
}
if 4294967176<uint32(g){goto B
}
aK=7
aL= *_i32(a,uint32(l0)+216)
if uint32(aL)<=uint32(aK){goto C
}
aM=aL
D:if uint32(g)<uint32(l7-int32(uint32(l7)>>(uint(aM-1)%32))-2){goto E
}
aN=0
F:h=aN
f:if 24<uint32(h){n=h
goto g
}
bP= *_i32(a,uint32(l0)+756)
if bP!=0{n=h
goto g
}
aO=1
if l7==aO{goto h
}
bQ=int32(*_u8(a,uint32(l6)))
r=l7&15
if r!=0{goto G
}
t=0
H:if uint32(l7)<16{goto h
}
y=bQ*16843009
k=l6+r
a0=l7& -16
I:bV= *_i32(a,uint32(k))
if bV!=y{l=t
goto b
}
bW= *_i32(a,uint32(k+4))
if bW!=y{l=t
goto b
}
bX= *_i32(a,uint32(k+8))
if bX!=y{l=t
goto b
}
bY= *_i32(a,uint32(k+12))
if bY!=y{l=t
goto b
}
a1=16
a2=a0-a1
if a2!=0{k=k+a1
a0=a2
goto I
}
h:l=1
b:if l!=0{goto J
}
a3=h
K:n=a3
g:bZ= *_i32(a,uint32(l0)+740)
if bZ!=0{goto L
}
switch n{case 0:goto M
case 1:goto N
default:}
cv= *_i64(a,uint32(l0)+2152)
*_i64(a,uint32(l0)+2152)=base.I64_rotl(cv,int64(32))
cl=int32(uint32(n)>>13)
*_u8(a,uint32(l4)+2)=uint8(cl)
bt=3
cm=n<<(uint(bt)%32)|l8|4
*_u16(a,uint32(l4))=uint16(cm)
D=n+bt
i:bu= *_i32(a,uint32(l0)+2152)
cn= *_i32(a,uint32(bu)+uint32(_consts[94]))
if cn!=2{ac=D
goto j
}
*_i32(a,uint32(bu)+uint32(_consts[94]))=1
ac=D
j:f=ac
a:m.G0=c+16
return f
n:by= *_i32(a,uint32(l1)+40)
af=by
goto o
e:J=at-(G^1)
switch J{case 0:goto t
default:case 3:goto O
}
bE= *_i32(a,uint32(l2))
bF= *_i32(a,uint32(l2+J<<2))
av=bE
aw=bF
P:if J==1{goto Q
}
ax=al
R:bG= *_i32(a,uint32(ax))
*_i32(a,uint32(al))=av
*_i32(a,uint32(ak))=bG
ay=aw
goto s
q:ao=G+H
if ao==3{goto S
}
aq=ao<<2
bC= *_i32(a,uint32(l3+aq))
bD= *_i32(a,uint32(l2+aq))
I=bC
ar=bD
T:if I==ar{at=q
goto e
}
as=I+3
*_i32(a,uint32(p))=as
w=as
goto r
S:bA= *_i32(a,uint32(l3))
ap=1
bB= *_i32(a,uint32(l2))
I=bA-ap
ar=bB-ap
goto T
O:au= *_i32(a,uint32(l2))
av=au
aw=au-1
goto P
Q:ax=ak
goto R
u:cq= *_i64(a,uint32(l3))
*_i64(a,uint32(l3)+4)=cq
aD=q-3
goto A
w:az= *_i32(a,uint32(l3))
aA=az
aB=az-1
goto x
y:aC=ah
goto z
B:f=g
goto a
C:aM=aK
goto D
E:aN=g
goto F
G:O=l6+r
aP=l6+1
if 5<=uint32(r){goto U
}
i=aP
s=l6
V:if uint32(O-1)<=uint32(i){j=i
Q=s
goto k
}
bR=int32(*_u16(a,uint32(s)))
bS=int32(*_u16(a,uint32(i)))
if bR!=bS{j=i
Q=s
goto k
}
aX=2
j=i+aX
Q=s+aX
k:if uint32(j)<uint32(O){goto W
}
aY=j
X:R=aY-aP
l:aZ=0
if R!=r-1{l=aZ
goto b
}
t=aZ
goto H
Y:R=int32(uint32(base.I32_ctz(aQ^aR))>>3)
goto l
U:aQ= *_i32(a,uint32(l6))
aR= *_i32(a,uint32(l6)+1)
if aQ!=aR{goto Y
}
P=0
Z:x=l6+P
aS=x+5
if uint32(O-3)<=uint32(aS){goto aa
}
aT=4
aU=P+aT
aV= *_i32(a,uint32(x+aT))
aW= *_i32(a,uint32(aS))
if aV==aW{P=aU
goto Z
}
R=int32(uint32(base.I32_ctz(aV^aW))>>3)+aU
goto l
aa:i=x+5
s=x+4
goto V
W:bT=int32(*_u8(a,uint32(Q)))
bU=int32(*_u8(a,uint32(j)))
aY=j+base.B2i32(bT==bU)
goto X
J:a3=aO
goto K
L:z=l0+740
a4=0
a5= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l1))
T=(a5-S)>>3
a6=T+1
b0= *_i32(a,uint32(z)+12)
U= *_i32(a,uint32(z)+8)
if uint32(a6)<=uint32(b0-U){goto ab
}
ab= -70
ac:if 4294967176<uint32(ab){f=ab
goto a
}
cs= *_i64(a,uint32(l0)+2152)
*_i64(a,uint32(l0)+2152)=base.I64_rotl(cs,int64(32))
f=0
goto a
ab:b1= *_i32(a,uint32(l1)+8)
b2= *_i32(a,uint32(l1)+12)
b3= *_i32(a,uint32(z)+4)
a7=b3+U<<4
b4=m.G0
b=b4-16
b5= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=b5
cr= *_i64(a,uint32(c))
*_i64(a,uint32(b))=cr
if a5!=S{goto ad
}
br=a4
ae: *_i32(a,uint32(z)+8)=U+a6
aa=a7+T<<4
bs=0
*_i32(a,uint32(aa)+8)=bs
*_i32(a,uint32(aa)+4)=b2-(br+b1)
*_i32(a,uint32(aa))=bs
ab=0
goto ac
ad:b6= *_i32(a,uint32(l1)+40)
b7= *_i32(a,uint32(b)+8)
b8= *_i32(a,uint32(b)+4)
b9= *_i32(a,uint32(b))
d=a7
u=S
o=b9
a8=a4
V=b6
W=b7
A=b8
a9=T
af:ba=d+12
bb=0
*_i32(a,uint32(ba))=bb
bc=4
bd=d+bc
v=int32(*_u16(a,uint32(u+bc)))
*_i32(a,uint32(bd))=v
be=d+8
bf=int32(*_u16(a,uint32(u+6)))
*_i32(a,uint32(be))=bf+3
if V==bb{goto ag
}
ah:B=v
m:e= *_i32(a,uint32(u))
if uint32(e-1)<=2{goto ai
}
bh=3
bi=e-bh
*_i32(a,uint32(d))=bi
if uint32(e)<=uint32(bh){goto c
}
Y=bi
Z=A
aj: *_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b)+8)=Z
*_i32(a,uint32(b))=Y
bl=Y
bm=Z
bn=o
ak:bo=1
bp=a8+B
bq=a9-bo
if bq!=0{d=d+16
u=u+8
o=bl
a8=bp
V=V-bo
W=bm
A=bn
a9=bq
goto af
}
br=bp
goto ae
ag:ca= *_i32(a,uint32(l1)+36)
switch ca-1{case 0:goto al
case 1:default:B=v
goto m
}
*_i32(a,uint32(be))=bf+65539
goto ah
al:bg=v|65536
*_i32(a,uint32(bd))=bg
B=bg
goto m
c:X=e-base.B2i32(v!=0)
switch X{case 0:bl=o
bm=W
bn=A
goto ak
default:case 3:goto am
}
cd= *_i32(a,uint32(b+X<<2))
bj=cd
an:if X==1{goto ao
}
bk=A
ap:Y=bj
Z=bk
goto aj
aq:cc= *_i32(a,uint32(b+e<<2))
*_i32(a,uint32(d))=cc
goto c
ai: *_i32(a,uint32(ba))=e
if B!=0{goto ar
}
if e!=3{goto aq
}
*_i32(a,uint32(d))=o-1
goto c
ar:cb= *_i32(a,uint32(b+e<<2-4))
*_i32(a,uint32(d))=cb
goto c
am:bj=o-1
goto an
ao:bk=W
goto ap
N:if l5==3{f=L
goto a
}
ch=int32(*_u8(a,uint32(l6)))
*_u8(a,uint32(l4)+3)=uint8(ch)
ci=int32(uint32(l7)>>13)
*_u8(a,uint32(l4)+2)=uint8(ci)
cj=l8|l7<<3|2
*_u16(a,uint32(l4))=uint16(cj)
ck= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+8)=ck
cu= *_i64(a,uint32(c))
*_i64(a,uint32(l2))=cu
D=4
goto i
M:C=l7+3
if uint32(l5)<uint32(C){f=L
goto a
}
ce=int32(uint32(l7)>>13)
*_u8(a,uint32(l4)+2)=uint8(ce)
cf=l8|l7<<3
*_u16(a,uint32(l4))=uint16(cf)
if l7!=0{goto as
}
at:if 4294967176<uint32(C){ac=C
goto j
}
cg= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+8)=cg
ct= *_i64(a,uint32(c))
*_i64(a,uint32(l2))=ct
D=C
goto i
as:base.MemoryCopy(m,aH,l6,l7)
goto at
}
func Fn15484(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,E,F,G,c,i,H,I,J,j,K,L,N,O,P,d int32
var Q,R,S,T,q,U,V,W,X,Y,Z,aa,ab,ac,ad,y int32
var ae,af,ag,ah,ai,aj,r,ak,al,am,an,ao,ap,s,aq,ar int32
var as,at,au,av,aw,z,A,ax,B,ay,g,t,az,aA,aB,k int32
var aC,aD,aE,aF,aG,u,v,aH,l,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,C,aU,aV,aW,D,aX,f,aY,h,aZ,w int32
var a0,a1,a2,a3,a4,a5,a6,n,a7,a8,a9,ba,bb,bc,bd,be int32
var bf,x,bg,o,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var p,bt,bu,b int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=H,K,ag,am,as,aJ,aM,aP,aS,a5,bd,bi,bl,bo,br,bt
e=0
E=m.G0
F=m.G4
if E-F<65536{goto e
}
G=m.G0
c=G-112
m.G0=c
if l0==0{goto f
}
J= *_i32(a,uint32(l0))
switch J-1{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
default:}
*_i32(a,uint32(c)+16)=l2
p=0
bt=Fn15486(m,l1,p,1,2,l2,p,p,p,9734943,c+16)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b=e
b:m.G0=c+112
return b
e:base.Wasm_trap_unreachable()
for{}
f: *_i64(a,uint32(c)+4)=0
*_i32(a,uint32(c))=l2
i=0
H=Fn15486(m,l1,i,1,2,l2,i,i,i,9737623,c)
a=m.M
I=m.ExcPending
if I==0{b=e
goto b
}
a:return 0
j:C= *_i32(a,uint32(l0)+4)
if 2<=uint32(C-3){goto k
}
aV= *_i32(a,uint32(l1)+56)
aW= *_i32(a,uint32(l1)+60)
D=Fn15775(m,aV,aW,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+60)=D
f=D
l:aY= *_i32(a,uint32(l1)+56)
h=Fn15774(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
w=l0
m: *_i32(a,uint32(l1)+60)=f
a0= *_i32(a,uint32(w)+12)
a1=Fn15484(m,a0,l1,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{b=e
goto b
}
a3= *_i32(a,uint32(l1)+56)
a4= *_i32(a,uint32(l1)+60)
a5=Fn15775(m,a3,a4,h)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
n= *_i32(a,uint32(w)+16)
a7= *_i32(a,uint32(n))
if a7==4{goto n
}
o: *_i32(a,uint32(l1)+60)=f
a9=Fn15484(m,n,l1,l2)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{b=e
goto b
}
bb= *_i32(a,uint32(l1)+56)
bc= *_i32(a,uint32(l1)+60)
bd=Fn15775(m,bb,bc,h)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l1)+56)
x=Fn15775(m,bf,h,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+60)=x
o=1
switch C-2{case 0:goto p
case 1:goto q
case 2:goto r
default:b=o
goto b
}
i:z= *_i32(a,uint32(l1)+60)
A= *_i32(a,uint32(l0)+4)
if A!=1{goto s
}
g=z
t:t=l0
u:az= *_i32(a,uint32(t)+12)
aA=Fn15484(m,az,l1,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{b=e
goto b
}
k= *_i32(a,uint32(t)+16)
aC= *_i32(a,uint32(k))
if aC==3{goto v
}
w:aE=Fn15484(m,k,l1,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{b=e
goto b
}
aG= *_i32(a,uint32(l1)+56)
u= *_i32(a,uint32(l1)+60)
v=Fn15775(m,aG,u,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+60)=v
l=1
switch A-2{case 0:goto x
case 1:goto y
case 2:goto z
default:b=l
goto b
}
h:N= *_i32(a,uint32(l1)+60)
O= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(l0)+24)
d=Fn15346(m,O,P,c+48,50)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d==0{goto A
}
X= *_i32(a,uint32(l0)+4)
switch X-1{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
default:}
c:if d==c+48{goto d
}
au= *_i32(a,uint32(l0)+8)
if d==au{goto d
}
av= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[av].(func(*base.Module,int32))(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d:b=1
goto b
g: *_i64(a,uint32(c)+36)=0
*_i32(a,uint32(c)+32)=l2
j=0
K=Fn15486(m,l1,j,1,2,l2,j,j,j,9737666,c+32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=e
goto b
A:R=int32(*_u8(a,uint32(l1)+28))
if R&2!=0{goto F
}
q=0
U= *_i32(a,uint32(l1)+4)
V= *_i32(a,uint32(l1))
Fn15147(m,q,U,V,23,q)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=q
goto b
F:S= *_i32(a,uint32(l1))
Fn15273(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=0
goto b
D:ao= *_i32(a,uint32(l1)+56)
ap= *_i32(a,uint32(l1)+60)
s=Fn15775(m,ao,ap,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+60)=s
ar= *_i32(a,uint32(l1)+56)
as=Fn15769(m,ar,s,s,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto c
E:ai= *_i32(a,uint32(l1)+56)
aj= *_i32(a,uint32(l1)+60)
r=Fn15769(m,ai,aj,0,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+60)=r
al= *_i32(a,uint32(l1)+56)
am=Fn15769(m,al,r,r,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
C:ac= *_i32(a,uint32(l1)+56)
ad= *_i32(a,uint32(l1)+60)
y=Fn15769(m,ac,ad,0,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+60)=y
af= *_i32(a,uint32(l1)+56)
ag=Fn15775(m,af,N,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto c
B:Y= *_i32(a,uint32(l1)+56)
Z= *_i32(a,uint32(l1)+60)
aa=Fn15769(m,Y,Z,0,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+60)=aa
goto c
s:ax= *_i32(a,uint32(l1)+56)
B=Fn15775(m,ax,z,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+60)=B
g=B
goto t
v:aD= *_i32(a,uint32(k)+4)
if aD==1{t=k
goto u
}
goto w
z:aR= *_i32(a,uint32(l1)+56)
aS=Fn15775(m,aR,u,g)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b=l
goto b
y:aL= *_i32(a,uint32(l1)+56)
aM=Fn15775(m,aL,g,v)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l1)+56)
aP=Fn15775(m,aO,u,g)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b=l
goto b
x:aI= *_i32(a,uint32(l1)+56)
aJ=Fn15775(m,aI,g,v)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=l
goto b
k:aU= *_i32(a,uint32(l1)+60)
f=aU
goto l
n:a8= *_i32(a,uint32(n)+4)
if a8==1{w=n
goto m
}
goto o
r:bq= *_i32(a,uint32(l1)+56)
br=Fn15775(m,bq,h,f)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
b=o
goto b
q:bk= *_i32(a,uint32(l1)+56)
bl=Fn15775(m,bk,f,x)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l1)+56)
bo=Fn15775(m,bn,h,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
b=o
goto b
p:bh= *_i32(a,uint32(l1)+56)
bi=Fn15775(m,bh,f,x)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
b=o
goto b
}
func Fn16217(m*base.Module,l0 int32,l1 int32){a:=m.M
var ay,az,aA,e,H,P,l,f,aB,aC,aD,aE,b,aF,aG,y int32
var aH,aI,aJ,aK,n,aL,z,aM,aN,aO,Q,R,g,o,S,T int32
var A,aP,U,V,aQ,W,aR,p,I,X,Y,Z,q,J,aa,r int32
var h,aS,aT,ab,aU,c,aV,B,aW,aX,aY,C,aZ,a0,a1,a2 int32
var ac,a3,ad,a4,a5,ae,a6,a7,D,af,ag,ah,a8,ai,aj,ak int32
var K,L,al,i,s,am,an,E,a9,ao,ap,ba,aq,bb,t,N int32
var ar,as,at,u,O,au,v,j,bc,bd,av,be,d,bf,F,bg int32
var bh,bi,G,bj,bk,bl,bm int32
var k,w,x int64
var aw,ax float64
ay=m.G0
az=m.G4
if ay-az<65536{goto p
}
aA=m.G0
e=aA-48
m.G0=e
if l1==0{goto q
}
if l0==0{goto b
}
if l1!=1{goto r
}
ac= *_i32(a,uint32(l0)+20)
if ac<=0{goto s
}
ad= *_i32(a,uint32(l0)+16)
if ad==0{goto e
}
a4= *_i32(a,uint32(ad))
if a4!=4{goto t
}
D=ac
u:af=1
ag=D-af
*_i32(a,uint32(l0)+20)=ag
ah= *_i32(a,uint32(l0)+28)
if D!=af{goto v
}
ai=0
w: *_i32(a,uint32(l0)+16)=ai
aj=ah+ag<<2
ak= *_i32(a,uint32(aj))
K=0
*_i32(a,uint32(aj))=K
L= *_i32(a,uint32(ak)+24)
if L==K{goto x
}
al=int32(*_u8(a,uint32(L)))
if al==0{goto y
}
i=L
s=al
am=K
z:an=i+1
if 0<=base.I32_extend8_s(s){t=an
goto f
}
E= -1
a9=int32(*_i8(a,uint32(an)))
if-65<a9{u=E
goto c
}
ao=i+2
ap=224
if s&ap!=ap{t=ao
goto f
}
ba=int32(*_i8(a,uint32(ao)))
if-65<ba{u=E
goto c
}
aq=240
if s&aq==aq{goto A
}
t=i+3
f:N=am+1
ar=int32(*_u8(a,uint32(t)))
if ar!=0{i=t
s=ar
am=N
goto z
}
as=0
if as<N{goto B
}
at=as
C:u=at
c:O=u
l:ax=base.F64_convert_i32_s(O)
au= *_i32(a,uint32(l0)+12)
if au==0{goto g
}
v= *_i32(a,uint32(au)+200)
if v==0{goto g
}
j= *_i32(a,uint32(v)+4)
if j==0{goto g
}
*_f64(a,uint32(j)+16)=ax
*_i32(a,uint32(j))=3
bc= *_i32(a,uint32(j)+24)
*_i32(a,uint32(v)+4)=bc
*_i32(a,uint32(j)+24)=0
bd= *_i32(a,uint32(v)+16)
*_i32(a,uint32(v)+16)=bd-1
G=j
h:Fn16145(m,l0,G)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l0)+12)
Fn16146(m,bk,ak)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
b:m.G0=e+48
return
p:base.Wasm_trap_unreachable()
for{}
q:if l0==0{goto b
}
H= *_i32(a,uint32(l0)+12)
if H==0{goto b
}
P= *_i32(a,uint32(H)+4)
if P==0{goto D
}
n=Fn15408(m,P)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if n!=0{goto m
}
*_i32(a,uint32(l0)+8)=15
z= *_i32(a,uint32(l0)+12)
if z==0{goto m
}
aM= *_i32(a,uint32(z)+132)
aN= *_i32(a,uint32(z)+128)
Fn15147(m,aM,0,aN,12,z+136)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
m:Q=0
if n==Q{goto E
}
R=int32(*_u8(a,uint32(n)))
if R==0{goto F
}
g=n
o=R
S=Q
G:T=g+1
if 0<=base.I32_extend8_s(o){p=T
goto i
}
A= -1
aP=int32(*_i8(a,uint32(T)))
if-65<aP{q=A
goto d
}
U=g+2
V=224
if o&V!=V{p=U
goto i
}
aQ=int32(*_i8(a,uint32(U)))
if-65<aQ{q=A
goto d
}
W=240
if o&W==W{goto H
}
p=g+3
i:I=S+1
X=int32(*_u8(a,uint32(p)))
if X!=0{g=p
o=X
S=I
goto G
}
Y=0
if Y<I{goto I
}
Z=Y
J:q=Z
d:J=q
n:aw=base.F64_convert_i32_s(J)
aa= *_i32(a,uint32(l0)+12)
if aa==0{goto j
}
r= *_i32(a,uint32(aa)+200)
if r==0{goto j
}
h= *_i32(a,uint32(r)+4)
if h==0{goto j
}
*_f64(a,uint32(h)+16)=aw
*_i32(a,uint32(h))=3
aS= *_i32(a,uint32(h)+24)
*_i32(a,uint32(r)+4)=aS
*_i32(a,uint32(h)+24)=0
aT= *_i32(a,uint32(r)+16)
*_i32(a,uint32(r)+16)=aT-1
C=h
k:Fn16145(m,l0,C)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[a0].(func(*base.Module,int32))(m,n)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
D:l= *_i32(a,uint32(H)+200)
if l==0{goto o
}
f= *_i32(a,uint32(l)+4)
if f==0{goto o
}
*_i64(a,uint32(f)+16)=0
*_i32(a,uint32(f))=3
aB= *_i32(a,uint32(f)+24)
*_i32(a,uint32(l)+4)=aB
*_i32(a,uint32(f)+24)=0
aC= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=aC-1
Fn16145(m,l0,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
o:aE= *(*int32)(unsafe.Add(a,_consts[96]))
b=m.T0[aE].(func(*base.Module,int32)int32)(m,48)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if b!=0{goto K
}
*_i32(a,uint32(l0)+8)=15
y= *_i32(a,uint32(l0)+12)
if y!=0{goto L
}
M:Fn16145(m,l0,0)
a=m.M
aK=m.ExcPending
if aK==0{goto b
}
a:return
K:k=0
*_i64(a,uint32(b))=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
*_i32(a,uint32(b))=3
Fn16145(m,l0,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
L:aH= *_i32(a,uint32(y)+132)
aI= *_i32(a,uint32(y)+128)
Fn15147(m,aH,0,aI,12,y+136)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto M
E:J= -1
goto n
F:J=0
goto n
H:if o&248!=240{q=A
goto d
}
aR=int32(*_i8(a,uint32(g)+3))
if-65<aR{q=A
goto d
}
p=g+4
goto i
I:Z=I
goto J
j:ab=0
aU= *(*int32)(unsafe.Add(a,_consts[96]))
c=m.T0[aU].(func(*base.Module,int32)int32)(m,48)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if c!=0{goto N
}
*_i32(a,uint32(l0)+8)=15
B= *_i32(a,uint32(l0)+12)
if B==0{C=ab
goto k
}
aW= *_i32(a,uint32(B)+132)
aX= *_i32(a,uint32(B)+128)
Fn15147(m,aW,0,aX,12,B+136)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
C=ab
goto k
N:w=0
*_i64(a,uint32(c))=w
*_i64(a,uint32(c)+40)=w
*_i64(a,uint32(c)+32)=w
*_i64(a,uint32(c)+24)=w
*_i64(a,uint32(c)+8)=w
*_f64(a,uint32(c)+16)=aw
*_i32(a,uint32(c))=3
C=c
goto k
r: *_i32(a,uint32(e)+32)=8536904
Fn16140(m,l0,12,9742251,e+32)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
s: *_i32(a,uint32(e))=8648501
Fn16140(m,l0,23,9742251,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
e: *_i32(a,uint32(e)+16)=8922361
Fn16140(m,l0,11,9742251,e+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
t:Fn16215(m,l0,1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ae= *_i32(a,uint32(l0)+16)
if ae==0{goto e
}
a6= *_i32(a,uint32(ae))
if a6!=4{goto e
}
a7= *_i32(a,uint32(l0)+20)
D=a7
goto u
v:a8= *_i32(a,uint32(ah+D<<2-8))
ai=a8
goto w
x:O= -1
goto l
y:O=0
goto l
A:if s&248!=240{u=E
goto c
}
bb=int32(*_i8(a,uint32(i)+3))
if-65<bb{u=E
goto c
}
t=i+4
goto f
B:at=N
goto C
g:av=0
be= *(*int32)(unsafe.Add(a,_consts[96]))
d=m.T0[be].(func(*base.Module,int32)int32)(m,48)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if d!=0{goto O
}
*_i32(a,uint32(l0)+8)=15
F= *_i32(a,uint32(l0)+12)
if F==0{G=av
goto h
}
bg= *_i32(a,uint32(F)+132)
bh= *_i32(a,uint32(F)+128)
Fn15147(m,bg,0,bh,12,F+136)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
G=av
goto h
O:x=0
*_i64(a,uint32(d))=x
*_i64(a,uint32(d)+40)=x
*_i64(a,uint32(d)+32)=x
*_i64(a,uint32(d)+24)=x
*_i64(a,uint32(d)+8)=x
*_f64(a,uint32(d)+16)=ax
*_i32(a,uint32(d))=3
G=d
goto h
}
func Fn16942(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,at,b,g,E,au,av,F,aw,G,s,H,ax,ay,I,J int32
var K,L,az,aA,t,aB,c,aC,aD,aE,u,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,v,aP,l,n,N,j,w,aQ,O,aR,P int32
var aS,o,x,aT,Q,aU,aV,R,aW,aX,aY,aZ,a0,a1,y,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb,z,bc,S,bd,T,be,bf int32
var bg,bh,U,bi,bj,f,bk,bl,bm,bn,bo,bp,V,bq,W,A int32
var B,X,Y,h,k,Z,aa,ab,br,bs,ac,ad,bt,ae,bu,af int32
var ag,bv,ah,bw,C,p,bx,ai,by,aj,ak,al,am,q,r,an int32
var bz,bA,D,ao,bB,bC,bD,bE,bF,ap,bG,bH,bI,bJ,d,e int32
var bK,aq,ar,bL int32
var bM,bN,bO,as,bP,bQ int64
i=0
at=m.G0
b=at-288
m.G0=b
*_i32(a,uint32(b)+284)=i
*_i32(a,uint32(b)+280)=i
*_i32(a,uint32(b)+276)=i
*_i32(a,uint32(b)+272)=i
g= *_i32(a,uint32(l0)+716)
if g!=0{goto g
}
h:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9133899,329,8410426)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
F=0
Fn16899(m,l0,80,786691,F,F)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=i
e=0
b:Fn18829(m,d,9133899,425)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aq=e
ar=0
i:Fn17985(m,aq)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
m.G0=b+288
return ar
j:G= *_i32(a,uint32(E)+4)
if G!=0{goto k
}
l:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9133899,335,8410426)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
t=0
Fn16899(m,l0,80,786691,t,t)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=t
e=0
goto b
g:E= *_i32(a,uint32(l0)+720)
if E!=0{goto j
}
goto h
a:return 0
m:c=Fn17984(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if c==0{goto n
}
aG=Fn16943(m,l0,b+96,b+268,b+276)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{goto o
}
aI= *_i32(a,uint32(l0)+12)
aJ= *_i32(a,uint32(aI)+116)
aK=int32(*_u8(a,uint32(aJ)+40))
if aK&2==0{goto c
}
bM=int64(*_u16(a,uint32(g)+8))
aL=Fn18870(m,l1,bM,2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto c
}
Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9133899,352,8410426)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
v=0
Fn16899(m,l0,80,786691,v,v)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d=v
e=c
goto b
k:s= *_i32(a,uint32(l0)+4)
H=b+284
if g!=0{goto p
}
q:K=0
r:L=K
s:if L!=0{goto m
}
goto l
d:if H==0{K=1
goto r
}
*_i32(a,uint32(H))=J
L=1
goto s
p:ax= *_i32(a,uint32(g)+12)
if ax==0{goto t
}
ay= *_i32(a,uint32(g)+16)
I=Fn16391(m,s,ay)
a=m.M
if I!=0{J=I
goto d
}
goto q
t:J=0
goto d
n:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9133899,341,8410426)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
u=0
Fn16899(m,l0,80,524294,u,u)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d=u
e=0
goto b
o:d=0
e=c
goto b
c:l=b+32
*_i64(a,uint32(l)+12)= -4294967292
*_i32(a,uint32(l)+8)=l0+36
*_i32(a,uint32(l)+4)=1
*_i32(a,uint32(l))=8740806
n=b+52
N= *_i32(a,uint32(b)+284)
if N!=0{goto u
}
o=n
v:x=b+12
*_i32(a,uint32(x)+16)=0
as=0
*_i64(a,uint32(x)+8)=as
*_i64(a,uint32(x))=as
aT= *_i32(a,uint32(b)+28)
*_i32(a,uint32(o)+16)=aT
bP= *_i64(a,uint32(b)+20)
*_i64(a,uint32(o)+8)=bP
bQ= *_i64(a,uint32(b)+12)
*_i64(a,uint32(o))=bQ
Q= *_i32(a,uint32(b)+284)
if Q!=0{goto w
}
R=0
x:aW= *_i32(a,uint32(s))
aX= *_i32(a,uint32(s)+672)
aY=Fn18447(m,c,b+280,R,aW,aX,G,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY<=0{goto y
}
a3= *_i32(a,uint32(g)+20)
if a3!=912{goto e
}
a4= *_i32(a,uint32(b)+280)
a5=Fn19386(m,a4,6)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if 0<a5{goto z
}
A:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9133899,379,8410426)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
z=0
Fn16899(m,l0,80,524294,z,z)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
d=z
e=c
goto b
u:j=b+12
w=Fn18080(m,N)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
O=0
if w==O{P=O
goto B
}
aR=Fn37997(m,w)
a=m.M
P=aR
B: *_i32(a,uint32(j)+16)= -1
*_i32(a,uint32(j)+12)=P
*_i32(a,uint32(j)+8)=w
*_i32(a,uint32(j)+4)=4
*_i32(a,uint32(j))=8464842
aS= *_i32(a,uint32(b)+28)
*_i32(a,uint32(n)+16)=aS
bN= *_i64(a,uint32(b)+20)
*_i64(a,uint32(n)+8)=bN
bO= *_i64(a,uint32(b)+12)
*_i64(a,uint32(n))=bO
o=b+72
goto v
w:aU=Fn18080(m,Q)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
R=aU
goto x
y:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9133899,370,8410426)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y=0
Fn16899(m,l0,80,524294,y,y)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d=y
e=c
goto b
e:S=0
bd= *_i32(a,uint32(b)+268)
T= *_i32(a,uint32(b)+276)
be=Fn18455(m,c,S,b+272,bd,T)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<=0{goto C
}
bj= *_i32(a,uint32(b)+272)
f=Fn18826(m,bj,9133899,392)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if f!=0{goto D
}
E:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9133899,395,8410426)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
V=0
Fn16899(m,l0,80,524294,V,V)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
d=f
e=c
goto b
z:a7= *_i32(a,uint32(b)+280)
a8=Fn19391(m,a7,-1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if 0<a8{goto e
}
goto A
C:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9133899,389,8410426)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
U=0
Fn16899(m,l0,80,524294,U,U)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
d=S
e=c
goto b
F:W= *_i32(a,uint32(g)+20)
if base.B2i32(2<=uint32(W-979))&base.B2i32(W!=811)==0{goto G
}
H:bB= *_i32(a,uint32(b)+272)
bC=Fn18873(m,l1,f,bB,2)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{goto I
}
bH=Fn16317(m,l0,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{d=f
e=c
goto b
}
Fn18829(m,f,9133899,421)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
aq=c
ar=1
goto i
D:bl= *_i32(a,uint32(b)+268)
bm=Fn18455(m,c,f,b+272,bl,T)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if 0<bm{goto F
}
goto E
G:A= *_i32(a,uint32(b)+272)
B=int32(uint32(A)>>1)
if B==0{goto f
}
X=B&3
Y=f+A
if 8<=uint32(A){goto J
}
al=f
am=Y
K:q=al
r=am-1
an=X
L:bz=int32(*_u8(a,uint32(r)))
bA=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(r))=uint8(bA)
*_u8(a,uint32(q))=uint8(bz)
D=1
ao=an-D
if ao!=0{q=q+D
r=r-D
an=ao
goto L
}
f:goto H
J:h=f
k=Y
Z=B&2147483644
M:aa=1
ab=k-aa
br=int32(*_u8(a,uint32(ab)))
bs=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(ab))=uint8(bs)
*_u8(a,uint32(h))=uint8(br)
ac=2
ad=k-ac
bt=int32(*_u8(a,uint32(ad)))
ae=h+aa
bu=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(ad))=uint8(bu)
*_u8(a,uint32(ae))=uint8(bt)
af=3
ag=k-af
bv=int32(*_u8(a,uint32(ag)))
ah=h+ac
bw=int32(*_u8(a,uint32(ah)))
*_u8(a,uint32(ag))=uint8(bw)
*_u8(a,uint32(ah))=uint8(bv)
C=4
p=k-C
bx=int32(*_u8(a,uint32(p)))
ai=h+af
by=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(p))=uint8(by)
*_u8(a,uint32(ai))=uint8(bx)
aj=h+C
ak=Z-C
if ak!=0{h=aj
k=p
Z=ak
goto M
}
if X==0{goto f
}
al=aj
am=p
goto K
I:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9133899,411,8410426)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ap=0
Fn16899(m,l0,80,786691,ap,ap)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
d=f
e=c
goto b
}
func Fn20072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var W,aw,b,n,X,ax,Y,i,o,Z,ay,aa,az,j,p,ab int32
var aA,ac,aB,s,A,aC,aD,aE,t,aF,c,u,aG,B,C,D int32
var E,ad,aH,e,ae,aI,F,G,H,I,af,aJ,f,J,aK,aL int32
var k,aM,ag,g,d,K,l,ah,L,q,v,aN,ai,aO,aP,w int32
var N,aQ,O,aR,aj,ak,aS,al,am,P,aT,an,Q,aU,R,aV int32
var x,y,ao,ap,S,aq,ar,T,r,z,aW,as,at,au,aX,aY int32
var U,aZ,h,a0,a1,a2,V int32
var a3,a4,a5,a6,av,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh int64
var bi int64
W=0
aw=m.G0
b=aw-144
m.G0=b
if l2!=0{goto h
}
i=b+32
i:if l1!=0{goto j
}
j=i
k:if l3!=0{goto l
}
s=j
m:A=b+12
*_i32(a,uint32(A)+16)=0
av=0
*_i64(a,uint32(A)+8)=av
*_i64(a,uint32(A))=av
aC= *_i32(a,uint32(b)+28)
*_i32(a,uint32(s)+16)=aC
a7= *_i64(a,uint32(b)+20)
*_i64(a,uint32(s)+8)=a7
a8= *_i64(a,uint32(b)+12)
*_i64(a,uint32(s))=a8
if l4==0{goto n
}
t=0
aF=m.G0
c=aF-1056
m.G0=c
u=b+32
if l4|u==t{goto o
}
if u==0{e=W
goto c
}
aG= *_i32(a,uint32(u))
if aG==0{e=W
goto c
}
B=t
C=u
D=c+528
p: *_i32(a,uint32(D))=C
E=B+1
ad=C+20
aH= *_i32(a,uint32(ad))
if aH==0{e=E
goto c
}
if uint32(B)<127{B=E
C=ad
D=D+4
goto p
}
e=E
c:ae=0
*_i32(a,uint32(c+528+e<<2))=ae
if l4==ae{f=t
goto d
}
aI= *_i32(a,uint32(l4))
if aI==0{f=t
goto d
}
F=c
G=l4
H=0
q: *_i32(a,uint32(F))=G
I=H+1
af=G+20
aJ= *_i32(a,uint32(af))
if aJ==0{f=I
goto d
}
if uint32(H)<127{F=F+4
G=af
H=I
goto q
}
f=I
d:J=0
*_i32(a,uint32(c+f<<2))=J
if f|e==J{goto r
}
Fn37972(m,c+528,e,4,11648)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn37972(m,c,f,4,11648)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
k=Fn18721(m,f+e+1,20,9124641,192)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if k==0{h=J
goto b
}
ag= *_i32(a,uint32(c)+528)
if ag==0{goto s
}
g=c
d=k
K=ag
l=c+528
t:ah= *_i32(a,uint32(g))
if ah==0{goto u
}
aO= *_i32(a,uint32(K))
aP= *_i32(a,uint32(ah))
w=aO
N=aP
v:aQ=int32(*_i8(a,uint32(w)))
O=Fn18778(m,aQ)
a=m.M
aR=int32(*_i8(a,uint32(N)))
aj=Fn18778(m,aR)
a=m.M
if O!=aj{al=aj
goto w
}
ak=1
aS=int32(*_u8(a,uint32(w)))
if aS!=0{w=w+ak
N=N+ak
goto v
}
al=O
w:am=O-al
if am==0{goto x
}
if 0<am{goto y
}
R= *_i32(a,uint32(l))
aV= *_i32(a,uint32(R)+16)
*_i32(a,uint32(d)+16)=aV
bf= *_i64(a,uint32(R)+8)
*_i64(a,uint32(d)+8)=bf
bg= *_i64(a,uint32(R))
*_i64(a,uint32(d))=bg
x=g
y=l+4
e:ao=d+20
ap= *_i32(a,uint32(y))
if ap!=0{g=x
d=ao
K=ap
l=y
goto t
}
S=x
aq=ao
z:ar= *_i32(a,uint32(S))
if ar==0{goto A
}
T=S+4
r=aq
z=ar
B:aW= *_i32(a,uint32(z)+16)
*_i32(a,uint32(r)+16)=aW
bh= *_i64(a,uint32(z)+8)
*_i64(a,uint32(r)+8)=bh
bi= *_i64(a,uint32(z))
*_i64(a,uint32(r))=bi
as= *_i32(a,uint32(T))
if as!=0{T=T+4
r=r+20
z=as
goto B
}
h=k
b:m.G0=c+1056
if h==0{goto C
}
a0=Fn18465(m,l0,h)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn18935(m,h)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
V=a0
f:m.G0=b+144
return V
h:n=b+32
X=0
if l2==X{Y=X
goto D
}
ax=Fn37997(m,l2)
a=m.M
Y=ax
D: *_i32(a,uint32(n)+16)= -1
*_i32(a,uint32(n)+12)=Y
*_i32(a,uint32(n)+8)=l2
*_i32(a,uint32(n)+4)=4
*_i32(a,uint32(n))=8464842
i=b+52
goto i
j:o=b+12
Z=0
if l1==Z{aa=Z
goto E
}
ay=Fn37997(m,l1)
a=m.M
aa=ay
E: *_i32(a,uint32(o)+16)= -1
*_i32(a,uint32(o)+12)=aa
*_i32(a,uint32(o)+8)=l1
*_i32(a,uint32(o)+4)=4
*_i32(a,uint32(o))=8667458
az= *_i32(a,uint32(b)+28)
*_i32(a,uint32(i)+16)=az
a3= *_i64(a,uint32(b)+20)
*_i64(a,uint32(i)+8)=a3
a4= *_i64(a,uint32(b)+12)
*_i64(a,uint32(i))=a4
j=i+20
goto k
l:p=b+12
ab=0
if l3==ab{ac=ab
goto F
}
aA=Fn37997(m,l3)
a=m.M
ac=aA
F: *_i32(a,uint32(p)+16)= -1
*_i32(a,uint32(p)+12)=ac
*_i32(a,uint32(p)+8)=l3
*_i32(a,uint32(p)+4)=4
*_i32(a,uint32(p))=8594220
aB= *_i32(a,uint32(b)+28)
*_i32(a,uint32(j)+16)=aB
a5= *_i64(a,uint32(b)+20)
*_i64(a,uint32(j)+8)=a5
a6= *_i64(a,uint32(b)+12)
*_i64(a,uint32(j))=a6
s=j+20
goto m
n:aD=Fn18465(m,l0,b+32)
a=m.M
aE=m.ExcPending
if aE==0{V=aD
goto f
}
a:return 0
g:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9124641,at,8958921)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
U=0
Fn17930(m,15,au,U,U)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
h=U
goto b
o:at=165
au=786690
goto g
r:at=183
au=131
goto g
s:S=c
aq=k
goto z
u:L=l+4
q=d
v=K
G:aN= *_i32(a,uint32(v)+16)
*_i32(a,uint32(q)+16)=aN
a9= *_i64(a,uint32(v)+8)
*_i64(a,uint32(q)+8)=a9
ba= *_i64(a,uint32(v))
*_i64(a,uint32(q))=ba
ai= *_i32(a,uint32(L))
if ai!=0{L=L+4
q=q+20
v=ai
goto G
}
h=k
goto b
x:P= *_i32(a,uint32(g))
aT= *_i32(a,uint32(P)+16)
*_i32(a,uint32(d)+16)=aT
bb= *_i64(a,uint32(P)+8)
*_i64(a,uint32(d)+8)=bb
bc= *_i64(a,uint32(P))
*_i64(a,uint32(d))=bc
an=4
x=g+an
y=l+an
goto e
y:Q= *_i32(a,uint32(g))
aU= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(d)+16)=aU
bd= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(d)+8)=bd
be= *_i64(a,uint32(Q))
*_i64(a,uint32(d))=be
x=g+4
y=l
goto e
A:h=k
goto b
C:V=0
goto f
}
func Fn20395(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bd,b,G,H,I,J,K,L,N,O,P,Q,R,be,j,k int32
var h,l,o,p,S,q,r,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,c,ag,ah,d,ai,aj,ak,al,am,an,ao,e int32
var ap,aq,f,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD int32
var aE,aF,aG,aH,aI,s,t,u,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var v,w,x,aR,aS,aT,aU,aV,aW,aX,y,z,A,aY,aZ,a0 int32
var a1,a2,a3,B,C,D,a4,a5,a6,a7,g,a8,i,a9,ba,bf int32
var bb,bg,bh,E,bi,bj,bk,F,n,bl,bm,bn,bc int32
if l2!=0{goto a
}
b:return
a:bd=m.G0
b=bd+ -64
G= *_i32(a,uint32(l4)+12)
H= *_i32(a,uint32(l4)+8)
I= *_i32(a,uint32(l4)+4)
J= *_i32(a,uint32(l3)+28)
K= *_i32(a,uint32(l3)+24)
L= *_i32(a,uint32(l3)+20)
N= *_i32(a,uint32(l3)+16)
O= *_i32(a,uint32(l3)+12)
P= *_i32(a,uint32(l3)+8)
Q= *_i32(a,uint32(l3)+4)
R= *_i32(a,uint32(l3))
be= *_i32(a,uint32(l4))
j=l0
k=l1
h=l2
l=be
c:o=R
p=Q
S=l
q=P
r=O
T=1634760805
U=N
V=857760878
W=I
X=2036477234
Y=K
Z=G
aa=J
ab=L
ac=H
ad=1797285236
ae=22
d:af=r+ad
c=16
ag=base.I32_rotl(Z^af,c)
ah=ag+aa
d=12
ai=base.I32_rotl(ah^r,d)
aj=ai+af
ak=o+T
al=base.I32_rotl(S^ak,c)
am=al+U
an=base.I32_rotl(am^o,d)
ao=an+ak
e=8
ap=base.I32_rotl(ao^al,e)
aq=ap+am
f=7
ar=base.I32_rotl(aq^an,f)
as=aj+ar
at=q+X
au=base.I32_rotl(ac^at,c)
av=au+Y
aw=base.I32_rotl(av^q,d)
ax=aw+at
ay=base.I32_rotl(ax^au,e)
az=base.I32_rotl(as^ay,c)
aA=p+V
aB=base.I32_rotl(W^aA,c)
aC=aB+ab
aD=base.I32_rotl(aC^p,d)
aE=aD+aA
aF=base.I32_rotl(aE^aB,e)
aG=aF+aC
aH=az+aG
aI=base.I32_rotl(aH^ar,d)
s=aI+as
t=base.I32_rotl(s^az,e)
u=t+aH
aJ=base.I32_rotl(u^aI,f)
aK=base.I32_rotl(ag^aj,e)
aL=aK+ah
aM=base.I32_rotl(aL^ai,f)
aN=aM+ax
aO=base.I32_rotl(aN^aF,c)
aP=aO+aq
aQ=base.I32_rotl(aP^aM,d)
v=aQ+aN
w=base.I32_rotl(v^aO,e)
x=w+aP
aR=base.I32_rotl(x^aQ,f)
aS=av+ay
aT=base.I32_rotl(aS^aw,f)
aU=aT+aE
aV=base.I32_rotl(aU^ap,c)
aW=aV+aL
aX=base.I32_rotl(aW^aT,d)
y=aX+aU
z=base.I32_rotl(y^aV,e)
A=z+aW
aY=base.I32_rotl(A^aX,f)
aZ=base.I32_rotl(aD^aG,f)
a0=aZ+ao
a1=base.I32_rotl(aK^a0,c)
a2=a1+aS
a3=base.I32_rotl(a2^aZ,d)
B=a3+a0
C=base.I32_rotl(B^a1,e)
D=C+a2
a4=base.I32_rotl(D^a3,f)
a5=2
a6=ae-a5
if uint32(a5)<uint32(a6){o=aJ
p=a4
S=z
q=aY
r=aR
T=B
U=x
V=y
W=w
X=v
Y=D
Z=C
aa=A
ab=u
ac=t
ad=s
ae=a6
goto d
}
*_i32(a,uint32(b)+60)=C+G
*_i32(a,uint32(b)+56)=t+H
*_i32(a,uint32(b)+52)=w+I
*_i32(a,uint32(b)+48)=z+l
*_i32(a,uint32(b)+44)=A+J
*_i32(a,uint32(b)+40)=D+K
*_i32(a,uint32(b)+36)=u+L
*_i32(a,uint32(b)+32)=x+N
*_i32(a,uint32(b)+28)=aR+O
*_i32(a,uint32(b)+24)=aY+P
*_i32(a,uint32(b)+20)=a4+Q
*_i32(a,uint32(b)+16)=aJ+R
*_i32(a,uint32(b)+12)=s+1797285236
*_i32(a,uint32(b)+8)=v+2036477234
*_i32(a,uint32(b)+4)=y+857760878
*_i32(a,uint32(b))=B+1634760805
a7=64
if uint32(a7)<=uint32(h){goto e
}
g=h
f:a8=0
if h!=1{goto g
}
n=a8
h:bl=int32(*_u8(a,uint32(n+b)))
bm=int32(*_u8(a,uint32(k+n)))
bn=bl^bm
*_u8(a,uint32(j+n))=uint8(bn)
i:bc=h-g
if bc!=0{j=j+g
k=k+g
h=bc
l=l+1
goto c
}
goto b
e:g=a7
goto f
g:i=a8
j:a9=j+i
ba=i+b
bf=int32(*_u8(a,uint32(ba)))
bb=k+i
bg=int32(*_u8(a,uint32(bb)))
bh=bf^bg
*_u8(a,uint32(a9))=uint8(bh)
E=1
bi=int32(*_u8(a,uint32(ba+E)))
bj=int32(*_u8(a,uint32(bb+E)))
bk=bi^bj
*_u8(a,uint32(a9+E))=uint8(bk)
F=i+2
if g&126!=F{i=F
goto j
}
if g&1==0{goto i
}
n=F
goto h
}
func Fn20710(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bK,ck,gg,cl,dR,gh,b,gi,gj,gk,gl,gm,gn,gp,gq,f int32
var dS,J,Q,bC,bL,bZ,b0,cm,cn,l,co,E,d,dT,gr,gs int32
var gt,cp,gu,dU,gv,gw,gx,gy,dV,gz,gA,gB,gC,dW,cq,dX int32
var cr,dY,cs,dZ,ct,d0,cu,d1,cv,d2,cw,d3,cx,d4,cy,d5 int32
var cz,d6,cA,d7,cB,d8,q,r,s,d9,t,u,v,aa,aQ,ea int32
var ab,aR,eb,ac,aS,ec,ad,aT,ed,ae,aU,ee,af,aV,ef,ag int32
var aW,eg,ah,aX,eh,ai,aY,ei,aj,aZ,ej,ak,a0,ek,al,a1 int32
var el,am,a2,em,bD,bM,en,b1,b2,eo,R,b9,ep,ca,bN,an int32
var S,b3,eq,j,cC,n,gD,er,es,cb,h,gE,cD,et,F,cE int32
var a3,K,ao,T,cc,L,eu,ev,gF,cF,gG,gH,cd,bO,cG,ew int32
var ex,gI,cH,gJ,cI,cJ,ey,ez,gK,gL,cK,cL,eA,eB,gM,cM int32
var cN,eC,eD,gN,cO,cP,eE,ap,eF,gO,cQ,cR,eG,gP,a4,a5 int32
var eH,a6,a7,aq,gQ,a8,eI,ar,gR,a9,eJ,as,gS,ba,eK,at int32
var gT,bb,eL,U,gU,au,eM,bc,gV,bE,eN,bP,gW,bQ,eO,eP int32
var eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,cS,e0,cT,e1,e2,ce int32
var cU,gX,c,gY,gZ,g0,g1,g2,g3,g4,g5,g,e3,N,V,bF int32
var bR,b4,b5,cV,cW,o,cX,G,e,e4,g6,g7,g8,cY,g9,e5 int32
var ha,hb,hc,hd,e6,he,hf,hg,hh,e7,cZ,e8,c0,e9,c1,fa int32
var c2,fb,c3,fc,c4,fd,c5,fe,c6,ff,c7,fg,c8,fh,c9,fi int32
var da,fj,w,x,y,fk,z,A,B,av,bd,fl,aw,be,fm,ax int32
var bf,fn,ay,bg,fo,az,bh,fp,aA,bi,fq,aB,bj,fr,aC,bk int32
var fs,aD,bl,ft,aE,bm,fu,aF,bn,fv,aG,bo,fw,aH,bp,fx int32
var bG,bS,fy,b6,b7,fz,W,cf,fA,cg,bT,aI,X,b8,fB,k int32
var db,p,hi,fC,fD,ch,i,hj,dc,fE,H,dd,bq,O,aJ,Y int32
var ci,P,fF,fG,hk,de,hl,hm,cj,bU,df,fH,fI,hn,dg,ho int32
var dh,di,fJ,fK,hp,hq,dj,dk,fL,fM,hr,dl,dm,fN,fO,hs int32
var dn,do,fP,aK,fQ,ht,dp,dq,fR,hu,br,bs,fS,bt,bu,aL int32
var hv,bv,fT,aM,hw,bw,fU,aN,hx,bx,fV,aO,hy,by,fW,Z int32
var hz,aP,fX,bz,hA,bH,fY,bV,hB,bW,fZ,f0,f1,f2,f3,f4 int32
var f5,f6,f7,f8,f9,ga,hC,dr,ds,bA,bB,C,dt,du,dv,dw int32
var dx,dy,dz,dA,bI,bJ,D,dB,dC,dD,dE,dF,dG,dH,bX,bY int32
var I,dI,dJ,dK,dL,dM,dN,dO,gb,dP,gc,gd,ge,gf,hD,dQ int32
bK=l1+40
ck= *_i32(a,uint32(l1)+104)
gg=128
*_u8(a,uint32(bK+ck))=uint8(gg)
cl=ck+1
if uint32(cl)<57{cS=cl
}else{dR=63-ck
if dR!=0{base.MemoryFill(m,bK+cl,int32(0),dR)
}else{}
gh=m.G0
b=gh+ -64
gi= *_i32(a,uint32(l1)+28)
gj= *_i32(a,uint32(l1)+24)
gk= *_i32(a,uint32(l1)+20)
gl= *_i32(a,uint32(l1)+16)
gm= *_i32(a,uint32(l1)+12)
gn= *_i32(a,uint32(l1)+8)
gp= *_i32(a,uint32(l1)+4)
gq= *_i32(a,uint32(l1))
f=bK
dS=1
J=gq
Q=gl
bC=gp
bL=gk
bZ=gj
b0=gn
cm=gi
cn=gm
for{l=16
co= *_i32(a,uint32(f))
E= -16711936
d=8
dT=int32(uint32((co^base.I32_rotr(co,l))&E)>>(uint(d)%32))^base.I32_rotr(co,d)
*_i32(a,uint32(b))=dT
gr=int32(*_u8(a,uint32(f)+7))
gs=int32(*_u8(a,uint32(f)+5))
gt=int32(*_u8(a,uint32(f)+4))
cp=24
gu=int32(*_u8(a,uint32(f)+6))
dU=gr|(gs<<(uint(l)%32)|gt<<(uint(cp)%32)|gu<<(uint(d)%32))
*_i32(a,uint32(b)+4)=dU
gv=int32(*_u8(a,uint32(f)+11))
gw=int32(*_u8(a,uint32(f)+9))
gx=int32(*_u8(a,uint32(f)+8))
gy=int32(*_u8(a,uint32(f)+10))
dV=gv|(gw<<(uint(l)%32)|gx<<(uint(cp)%32)|gy<<(uint(d)%32))
*_i32(a,uint32(b)+8)=dV
gz=int32(*_u8(a,uint32(f)+15))
gA=int32(*_u8(a,uint32(f)+13))
gB=int32(*_u8(a,uint32(f)+12))
gC=int32(*_u8(a,uint32(f)+14))
dW=gz|(gA<<(uint(l)%32)|gB<<(uint(cp)%32)|gC<<(uint(d)%32))
*_i32(a,uint32(b)+12)=dW
cq= *_i32(a,uint32(f)+16)
dX=int32(uint32((cq^base.I32_rotr(cq,l))&E)>>(uint(d)%32))^base.I32_rotr(cq,d)
*_i32(a,uint32(b)+16)=dX
cr= *_i32(a,uint32(f)+20)
dY=int32(uint32((cr^base.I32_rotr(cr,l))&E)>>(uint(d)%32))^base.I32_rotr(cr,d)
*_i32(a,uint32(b)+20)=dY
cs= *_i32(a,uint32(f)+24)
dZ=int32(uint32((cs^base.I32_rotr(cs,l))&E)>>(uint(d)%32))^base.I32_rotr(cs,d)
*_i32(a,uint32(b)+24)=dZ
ct= *_i32(a,uint32(f)+28)
d0=int32(uint32((ct^base.I32_rotr(ct,l))&E)>>(uint(d)%32))^base.I32_rotr(ct,d)
*_i32(a,uint32(b)+28)=d0
cu= *_i32(a,uint32(f)+32)
d1=int32(uint32((cu^base.I32_rotr(cu,l))&E)>>(uint(d)%32))^base.I32_rotr(cu,d)
*_i32(a,uint32(b)+32)=d1
cv= *_i32(a,uint32(f)+36)
d2=int32(uint32((cv^base.I32_rotr(cv,l))&E)>>(uint(d)%32))^base.I32_rotr(cv,d)
*_i32(a,uint32(b)+36)=d2
cw= *_i32(a,uint32(f)+40)
d3=int32(uint32((cw^base.I32_rotr(cw,l))&E)>>(uint(d)%32))^base.I32_rotr(cw,d)
*_i32(a,uint32(b)+40)=d3
cx= *_i32(a,uint32(f)+44)
d4=int32(uint32((cx^base.I32_rotr(cx,l))&E)>>(uint(d)%32))^base.I32_rotr(cx,d)
*_i32(a,uint32(b)+44)=d4
cy= *_i32(a,uint32(f)+48)
d5=int32(uint32((cy^base.I32_rotr(cy,l))&E)>>(uint(d)%32))^base.I32_rotr(cy,d)
*_i32(a,uint32(b)+48)=d5
cz= *_i32(a,uint32(f)+52)
d6=int32(uint32((cz^base.I32_rotr(cz,l))&E)>>(uint(d)%32))^base.I32_rotr(cz,d)
*_i32(a,uint32(b)+52)=d6
cA= *_i32(a,uint32(f)+56)
d7=int32(uint32((cA^base.I32_rotr(cA,l))&E)>>(uint(d)%32))^base.I32_rotr(cA,d)
*_i32(a,uint32(b)+56)=d7
cB= *_i32(a,uint32(f)+60)
d8=int32(uint32((cB^base.I32_rotr(cB,l))&E)>>(uint(d)%32))^base.I32_rotr(cB,d)
*_i32(a,uint32(b)+60)=d8
q=26
r=21
s=7
d9=base.I32_rotl(Q,q)^base.I32_rotl(Q,r)^base.I32_rotl(Q,s)+cm+((bL^bZ)&Q^bZ)+dT+1116352408
t=30
u=19
v=10
aa=d9+((bC^b0)&J^bC&b0+(base.I32_rotl(J,t)^base.I32_rotl(J,u)^base.I32_rotl(J,v)))
aQ=d9+cn
ea=bZ+(aQ&(Q^bL)^bL)+(base.I32_rotl(aQ,q)^base.I32_rotl(aQ,r)^base.I32_rotl(aQ,s))+dU+1899447441
ab=base.I32_rotl(aa,t)^base.I32_rotl(aa,u)^base.I32_rotl(aa,v)+(aa&(J^bC)^J&bC)+ea
aR=ea+b0
eb=dV+bL+(aR&(aQ^Q)^Q)+(base.I32_rotl(aR,q)^base.I32_rotl(aR,r)^base.I32_rotl(aR,s))-1245643825
ac=base.I32_rotl(ab,t)^base.I32_rotl(ab,u)^base.I32_rotl(ab,v)+(ab&(aa^J)^aa&J)+eb
aS=eb+bC
ec=dW+Q+(aS&(aQ^aR)^aQ)+(base.I32_rotl(aS,q)^base.I32_rotl(aS,r)^base.I32_rotl(aS,s))-373957723
ad=base.I32_rotl(ac,t)^base.I32_rotl(ac,u)^base.I32_rotl(ac,v)+(ac&(aa^ab)^aa&ab)+ec
aT=J+ec
ed=aQ+dX+(aT&(aR^aS)^aR)+(base.I32_rotl(aT,q)^base.I32_rotl(aT,r)^base.I32_rotl(aT,s))+961987163
ae=base.I32_rotl(ad,t)^base.I32_rotl(ad,u)^base.I32_rotl(ad,v)+(ad&(ab^ac)^ab&ac)+ed
aU=aa+ed
ee=aR+dY+(aU&(aT^aS)^aS)+(base.I32_rotl(aU,q)^base.I32_rotl(aU,r)^base.I32_rotl(aU,s))+1508970993
af=base.I32_rotl(ae,t)^base.I32_rotl(ae,u)^base.I32_rotl(ae,v)+(ae&(ad^ac)^ad&ac)+ee
aV=ab+ee
ef=aS+dZ+(aV&(aT^aU)^aT)+(base.I32_rotl(aV,q)^base.I32_rotl(aV,r)^base.I32_rotl(aV,s))-1841331548
ag=base.I32_rotl(af,t)^base.I32_rotl(af,u)^base.I32_rotl(af,v)+(af&(ae^ad)^ae&ad)+ef
aW=ac+ef
eg=aT+d0+(aW&(aU^aV)^aU)+(base.I32_rotl(aW,q)^base.I32_rotl(aW,r)^base.I32_rotl(aW,s))-1424204075
ah=base.I32_rotl(ag,t)^base.I32_rotl(ag,u)^base.I32_rotl(ag,v)+(ag&(af^ae)^af&ae)+eg
aX=ad+eg
eh=aU+d1+(aX&(aW^aV)^aV)+(base.I32_rotl(aX,q)^base.I32_rotl(aX,r)^base.I32_rotl(aX,s))-670586216
ai=base.I32_rotl(ah,t)^base.I32_rotl(ah,u)^base.I32_rotl(ah,v)+(ah&(af^ag)^af&ag)+eh
aY=ae+eh
ei=aV+d2+(aY&(aX^aW)^aW)+(base.I32_rotl(aY,q)^base.I32_rotl(aY,r)^base.I32_rotl(aY,s))+310598401
aj=base.I32_rotl(ai,t)^base.I32_rotl(ai,u)^base.I32_rotl(ai,v)+(ai&(ag^ah)^ag&ah)+ei
aZ=af+ei
ej=aW+d3+(aZ&(aY^aX)^aX)+(base.I32_rotl(aZ,q)^base.I32_rotl(aZ,r)^base.I32_rotl(aZ,s))+607225278
ak=base.I32_rotl(aj,t)^base.I32_rotl(aj,u)^base.I32_rotl(aj,v)+(aj&(ai^ah)^ai&ah)+ej
a0=ag+ej
ek=aX+d4+(a0&(aY^aZ)^aY)+(base.I32_rotl(a0,q)^base.I32_rotl(a0,r)^base.I32_rotl(a0,s))+1426881987
al=base.I32_rotl(ak,t)^base.I32_rotl(ak,u)^base.I32_rotl(ak,v)+(ak&(ai^aj)^ai&aj)+ek
a1=ek+ah
el=aY+d5+(a1&(a0^aZ)^aZ)+(base.I32_rotl(a1,q)^base.I32_rotl(a1,r)^base.I32_rotl(a1,s))+1925078388
am=base.I32_rotl(al,t)^base.I32_rotl(al,u)^base.I32_rotl(al,v)+(al&(ak^aj)^ak&aj)+el
a2=el+ai
em=aZ+d6+(a2&(a0^a1)^a0)+(base.I32_rotl(a2,q)^base.I32_rotl(a2,r)^base.I32_rotl(a2,s))-2132889090
bD=base.I32_rotl(am,t)^base.I32_rotl(am,u)^base.I32_rotl(am,v)+(am&(ak^al)^ak&al)+em
bM=em+aj
en=a0+d7+(bM&(a1^a2)^a1)+(base.I32_rotl(bM,q)^base.I32_rotl(bM,r)^base.I32_rotl(bM,s))-1680079193
b1=base.I32_rotl(bD,t)^base.I32_rotl(bD,u)^base.I32_rotl(bD,v)+(bD&(am^al)^am&al)+en
b2=ak+en
eo=a1+d8+(b2&(bM^a2)^a2)+(base.I32_rotl(b2,q)^base.I32_rotl(b2,r)^base.I32_rotl(b2,s))-1046744716
R=base.I32_rotl(b1,t)^base.I32_rotl(b1,u)^base.I32_rotl(b1,v)+(b1&(bD^am)^bD&am)+eo
b9=bD
ep=am
ca=bM
bN=b1
an=eo+al
S=24440832
b3=b2
eq=a2
j=l
for{cC=9
n=2
gD= *_i32(a,uint32(b+(j+cC)&cC<<(uint(n)%32)))
er=1
es=b+(j+er)&cC<<(uint(n)%32)
cb= *_i32(a,uint32(es))
h=10
gE= *_i32(a,uint32(b+(j+h)&h<<(uint(n)%32)))
cD=8
et=j&cD
F=b+et<<(uint(n)%32)
cE= *_i32(a,uint32(F)+8)
a3=25
K=14
ao=3
T=15
cc= *_i32(a,uint32(b+(j-er)&T<<(uint(n)%32)))
L=13
eu=cb+gE+(base.I32_rotl(cE,a3)^base.I32_rotl(cE,K)^int32(uint32(cE)>>(uint(ao)%32)))+(base.I32_rotl(cc,T)^base.I32_rotl(cc,L)^int32(uint32(cc)>>(uint(h)%32)))
*_i32(a,uint32(es))=eu
ev=b+(j+n)&h<<(uint(n)%32)
gF= *_i32(a,uint32(ev))
cF=11
gG= *_i32(a,uint32(b+(j+cF)&cF<<(uint(n)%32)))
gH= *_i32(a,uint32(F))
cd= *_i32(a,uint32(b+(j+K)&K<<(uint(n)%32)))
bO=gH+(gD+(base.I32_rotl(cb,a3)^base.I32_rotl(cb,K)^int32(uint32(cb)>>(uint(ao)%32))))+(base.I32_rotl(cd,T)^base.I32_rotl(cd,L)^int32(uint32(cd)>>(uint(h)%32)))
cG= *_i32(a,uint32(F)+12)
ew=gF+(gG+(base.I32_rotl(bO,T)^base.I32_rotl(bO,L)^int32(uint32(bO)>>(uint(h)%32))))+(base.I32_rotl(cG,a3)^base.I32_rotl(cG,K)^int32(uint32(cG)>>(uint(ao)%32)))
*_i32(a,uint32(ev))=ew
ex=b+(j+ao)&cF<<(uint(n)%32)
gI= *_i32(a,uint32(ex))
cH=12
gJ= *_i32(a,uint32(b+(j+cH)&cH<<(uint(n)%32)))
cI= *_i32(a,uint32(F)+16)
cJ= *_i32(a,uint32(F)+4)
ey=gI+(gJ+(base.I32_rotl(cI,a3)^base.I32_rotl(cI,K)^int32(uint32(cI)>>(uint(ao)%32))))+(base.I32_rotl(cJ,T)^base.I32_rotl(cJ,L)^int32(uint32(cJ)>>(uint(h)%32)))
*_i32(a,uint32(ex))=ey
*_i32(a,uint32(F))=bO
ez=b+(j+4)&cH<<(uint(n)%32)
gK= *_i32(a,uint32(ez))
gL= *_i32(a,uint32(b+(j+L)&L<<(uint(n)%32)))
cK= *_i32(a,uint32(F)+20)
cL= *_i32(a,uint32(F)+8)
eA=gK+(gL+(base.I32_rotl(cK,a3)^base.I32_rotl(cK,K)^int32(uint32(cK)>>(uint(ao)%32))))+(base.I32_rotl(cL,T)^base.I32_rotl(cL,L)^int32(uint32(cL)>>(uint(h)%32)))
*_i32(a,uint32(ez))=eA
eB=b+(j+5)&L<<(uint(n)%32)
gM= *_i32(a,uint32(eB))
cM= *_i32(a,uint32(F)+24)
cN= *_i32(a,uint32(F)+12)
eC=cd+gM+(base.I32_rotl(cM,a3)^base.I32_rotl(cM,K)^int32(uint32(cM)>>(uint(ao)%32)))+(base.I32_rotl(cN,T)^base.I32_rotl(cN,L)^int32(uint32(cN)>>(uint(h)%32)))
*_i32(a,uint32(eB))=eC
eD=b+(j+6)&K<<(uint(n)%32)
gN= *_i32(a,uint32(eD))
cO= *_i32(a,uint32(F)+28)
cP= *_i32(a,uint32(F)+16)
eE=cc+gN+(base.I32_rotl(cO,a3)^base.I32_rotl(cO,K)^int32(uint32(cO)>>(uint(ao)%32)))+(base.I32_rotl(cP,T)^base.I32_rotl(cP,L)^int32(uint32(cP)>>(uint(h)%32)))
*_i32(a,uint32(eD))=eE
ap=7
eF=b+(j+ap)&T<<(uint(n)%32)
gO= *_i32(a,uint32(eF))
cQ= *_i32(a,uint32(b+(et^cD)<<(uint(n)%32)))
cR= *_i32(a,uint32(F)+20)
eG=gO+bO+(base.I32_rotl(cQ,a3)^base.I32_rotl(cQ,K)^int32(uint32(cQ)>>(uint(ao)%32)))+(base.I32_rotl(cR,T)^base.I32_rotl(cR,L)^int32(uint32(cR)>>(uint(h)%32)))
*_i32(a,uint32(eF))=eG
gP= *_i32(a,uint32(S- -64))
a4=26
a5=21
eH=gP+(eq+(base.I32_rotl(an,a4)^base.I32_rotl(an,a5)^base.I32_rotl(an,ap))+((ca^b3)&an^ca))+bO
a6=30
a7=19
aq=eH+(base.I32_rotl(R,a6)^base.I32_rotl(R,a7)^base.I32_rotl(R,h)+(R&(b9^bN)^b9&bN))
gQ= *_i32(a,uint32(S+68))
a8=ep+eH
eI=gQ+ca+(a8&(an^b3)^b3)+(base.I32_rotl(a8,a4)^base.I32_rotl(a8,a5)^base.I32_rotl(a8,ap))+eu
ar=base.I32_rotl(aq,a6)^base.I32_rotl(aq,a7)^base.I32_rotl(aq,h)+(aq&(R^bN)^R&bN)+eI
gR= *_i32(a,uint32(S+72))
a9=b9+eI
eJ=gR+b3+ew+(a9&(a8^an)^an)+(base.I32_rotl(a9,a4)^base.I32_rotl(a9,a5)^base.I32_rotl(a9,ap))
as=base.I32_rotl(ar,a6)^base.I32_rotl(ar,a7)^base.I32_rotl(ar,h)+(ar&(aq^R)^aq&R)+eJ
gS= *_i32(a,uint32(S+76))
ba=bN+eJ
eK=gS+an+ey+(ba&(a9^a8)^a8)+(base.I32_rotl(ba,a4)^base.I32_rotl(ba,a5)^base.I32_rotl(ba,ap))
at=base.I32_rotl(as,a6)^base.I32_rotl(as,a7)^base.I32_rotl(as,h)+(as&(aq^ar)^aq&ar)+eK
gT= *_i32(a,uint32(S+80))
bb=R+eK
eL=gT+a8+eA+(bb&(a9^ba)^a9)+(base.I32_rotl(bb,a4)^base.I32_rotl(bb,a5)^base.I32_rotl(bb,ap))
U=base.I32_rotl(at,a6)^base.I32_rotl(at,a7)^base.I32_rotl(at,h)+(at&(ar^as)^ar&as)+eL
gU= *_i32(a,uint32(S+84))
au=aq+eL
eM=gU+a9+eC+(au&(bb^ba)^ba)+(base.I32_rotl(au,a4)^base.I32_rotl(au,a5)^base.I32_rotl(au,ap))
bc=base.I32_rotl(U,a6)^base.I32_rotl(U,a7)^base.I32_rotl(U,h)+(U&(at^as)^at&as)+eM
gV= *_i32(a,uint32(S+88))
bE=eM+ar
eN=gV+ba+eE+(bE&(bb^au)^bb)+(base.I32_rotl(bE,a4)^base.I32_rotl(bE,a5)^base.I32_rotl(bE,ap))
bP=base.I32_rotl(bc,a6)^base.I32_rotl(bc,a7)^base.I32_rotl(bc,h)+(bc&(U^at)^U&at)+eN
gW= *_i32(a,uint32(S+92))
bQ=eN+as
eO=gW+bb+eG+(bQ&(bE^au)^au)+(base.I32_rotl(bQ,a4)^base.I32_rotl(bQ,a5)^base.I32_rotl(bQ,ap))
eP=base.I32_rotl(bP,a6)^base.I32_rotl(bP,a7)^base.I32_rotl(bP,h)+(bP&(bc^U)^bc&U)+eO
eQ=eO+at
if uint32(j)<56{R=eP
b9=bc
ep=U
ca=bE
bN=bP
an=eQ
S=S+32
b3=bQ
eq=au
j=j+cD
continue
}
break
break
}
eR=au+cm
*_i32(a,uint32(l1)+28)=eR
eS=bE+bZ
*_i32(a,uint32(l1)+24)=eS
eT=bQ+bL
*_i32(a,uint32(l1)+20)=eT
eU=eQ+Q
*_i32(a,uint32(l1)+16)=eU
eV=U+cn
*_i32(a,uint32(l1)+12)=eV
eW=bc+b0
*_i32(a,uint32(l1)+8)=eW
eX=bP+bC
*_i32(a,uint32(l1)+4)=eX
eY=eP+J
*_i32(a,uint32(l1))=eY
eZ=dS-1
if eZ!=0{f=f- -64
dS=eZ
J=eY
Q=eU
bC=eX
bL=eT
bZ=eS
b0=eW
cm=eR
cn=eV
continue
}
break
break
}
cS=0
}
e0=56-cS
if e0!=0{base.MemoryFill(m,bK+cS,int32(0),e0)
}else{}
cT= *_i32(a,uint32(l1)+36)
e1=16
e2= -16711936
ce=8
*_i32(a,uint32(l1)+96)=int32(uint32((cT^base.I32_rotr(cT,e1))&e2)>>(uint(ce)%32))^base.I32_rotr(cT,ce)
cU= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+100)=int32(uint32((cU^base.I32_rotr(cU,e1))&e2)>>(uint(ce)%32))^base.I32_rotr(cU,ce)
gX=m.G0
c=gX+ -64
gY= *_i32(a,uint32(l1)+28)
gZ= *_i32(a,uint32(l1)+24)
g0= *_i32(a,uint32(l1)+20)
g1= *_i32(a,uint32(l1)+16)
g2= *_i32(a,uint32(l1)+12)
g3= *_i32(a,uint32(l1)+8)
g4= *_i32(a,uint32(l1)+4)
g5= *_i32(a,uint32(l1))
g=bK
e3=1
N=g5
V=g1
bF=g4
bR=g0
b4=gZ
b5=g3
cV=gY
cW=g2
for{o=16
cX= *_i32(a,uint32(g))
G= -16711936
e=8
e4=int32(uint32((cX^base.I32_rotr(cX,o))&G)>>(uint(e)%32))^base.I32_rotr(cX,e)
*_i32(a,uint32(c))=e4
g6=int32(*_u8(a,uint32(g)+7))
g7=int32(*_u8(a,uint32(g)+5))
g8=int32(*_u8(a,uint32(g)+4))
cY=24
g9=int32(*_u8(a,uint32(g)+6))
e5=g6|(g7<<(uint(o)%32)|g8<<(uint(cY)%32)|g9<<(uint(e)%32))
*_i32(a,uint32(c)+4)=e5
ha=int32(*_u8(a,uint32(g)+11))
hb=int32(*_u8(a,uint32(g)+9))
hc=int32(*_u8(a,uint32(g)+8))
hd=int32(*_u8(a,uint32(g)+10))
e6=ha|(hb<<(uint(o)%32)|hc<<(uint(cY)%32)|hd<<(uint(e)%32))
*_i32(a,uint32(c)+8)=e6
he=int32(*_u8(a,uint32(g)+15))
hf=int32(*_u8(a,uint32(g)+13))
hg=int32(*_u8(a,uint32(g)+12))
hh=int32(*_u8(a,uint32(g)+14))
e7=he|(hf<<(uint(o)%32)|hg<<(uint(cY)%32)|hh<<(uint(e)%32))
*_i32(a,uint32(c)+12)=e7
cZ= *_i32(a,uint32(g)+16)
e8=int32(uint32((cZ^base.I32_rotr(cZ,o))&G)>>(uint(e)%32))^base.I32_rotr(cZ,e)
*_i32(a,uint32(c)+16)=e8
c0= *_i32(a,uint32(g)+20)
e9=int32(uint32((c0^base.I32_rotr(c0,o))&G)>>(uint(e)%32))^base.I32_rotr(c0,e)
*_i32(a,uint32(c)+20)=e9
c1= *_i32(a,uint32(g)+24)
fa=int32(uint32((c1^base.I32_rotr(c1,o))&G)>>(uint(e)%32))^base.I32_rotr(c1,e)
*_i32(a,uint32(c)+24)=fa
c2= *_i32(a,uint32(g)+28)
fb=int32(uint32((c2^base.I32_rotr(c2,o))&G)>>(uint(e)%32))^base.I32_rotr(c2,e)
*_i32(a,uint32(c)+28)=fb
c3= *_i32(a,uint32(g)+32)
fc=int32(uint32((c3^base.I32_rotr(c3,o))&G)>>(uint(e)%32))^base.I32_rotr(c3,e)
*_i32(a,uint32(c)+32)=fc
c4= *_i32(a,uint32(g)+36)
fd=int32(uint32((c4^base.I32_rotr(c4,o))&G)>>(uint(e)%32))^base.I32_rotr(c4,e)
*_i32(a,uint32(c)+36)=fd
c5= *_i32(a,uint32(g)+40)
fe=int32(uint32((c5^base.I32_rotr(c5,o))&G)>>(uint(e)%32))^base.I32_rotr(c5,e)
*_i32(a,uint32(c)+40)=fe
c6= *_i32(a,uint32(g)+44)
ff=int32(uint32((c6^base.I32_rotr(c6,o))&G)>>(uint(e)%32))^base.I32_rotr(c6,e)
*_i32(a,uint32(c)+44)=ff
c7= *_i32(a,uint32(g)+48)
fg=int32(uint32((c7^base.I32_rotr(c7,o))&G)>>(uint(e)%32))^base.I32_rotr(c7,e)
*_i32(a,uint32(c)+48)=fg
c8= *_i32(a,uint32(g)+52)
fh=int32(uint32((c8^base.I32_rotr(c8,o))&G)>>(uint(e)%32))^base.I32_rotr(c8,e)
*_i32(a,uint32(c)+52)=fh
c9= *_i32(a,uint32(g)+56)
fi=int32(uint32((c9^base.I32_rotr(c9,o))&G)>>(uint(e)%32))^base.I32_rotr(c9,e)
*_i32(a,uint32(c)+56)=fi
da= *_i32(a,uint32(g)+60)
fj=int32(uint32((da^base.I32_rotr(da,o))&G)>>(uint(e)%32))^base.I32_rotr(da,e)
*_i32(a,uint32(c)+60)=fj
w=26
x=21
y=7
fk=base.I32_rotl(V,w)^base.I32_rotl(V,x)^base.I32_rotl(V,y)+cV+((bR^b4)&V^b4)+e4+1116352408
z=30
A=19
B=10
av=fk+((bF^b5)&N^bF&b5+(base.I32_rotl(N,z)^base.I32_rotl(N,A)^base.I32_rotl(N,B)))
bd=fk+cW
fl=b4+(bd&(V^bR)^bR)+(base.I32_rotl(bd,w)^base.I32_rotl(bd,x)^base.I32_rotl(bd,y))+e5+1899447441
aw=base.I32_rotl(av,z)^base.I32_rotl(av,A)^base.I32_rotl(av,B)+(av&(N^bF)^N&bF)+fl
be=fl+b5
fm=e6+bR+(be&(bd^V)^V)+(base.I32_rotl(be,w)^base.I32_rotl(be,x)^base.I32_rotl(be,y))-1245643825
ax=base.I32_rotl(aw,z)^base.I32_rotl(aw,A)^base.I32_rotl(aw,B)+(aw&(av^N)^av&N)+fm
bf=fm+bF
fn=e7+V+(bf&(bd^be)^bd)+(base.I32_rotl(bf,w)^base.I32_rotl(bf,x)^base.I32_rotl(bf,y))-373957723
ay=base.I32_rotl(ax,z)^base.I32_rotl(ax,A)^base.I32_rotl(ax,B)+(ax&(av^aw)^av&aw)+fn
bg=N+fn
fo=bd+e8+(bg&(be^bf)^be)+(base.I32_rotl(bg,w)^base.I32_rotl(bg,x)^base.I32_rotl(bg,y))+961987163
az=base.I32_rotl(ay,z)^base.I32_rotl(ay,A)^base.I32_rotl(ay,B)+(ay&(aw^ax)^aw&ax)+fo
bh=av+fo
fp=be+e9+(bh&(bg^bf)^bf)+(base.I32_rotl(bh,w)^base.I32_rotl(bh,x)^base.I32_rotl(bh,y))+1508970993
aA=base.I32_rotl(az,z)^base.I32_rotl(az,A)^base.I32_rotl(az,B)+(az&(ay^ax)^ay&ax)+fp
bi=aw+fp
fq=bf+fa+(bi&(bg^bh)^bg)+(base.I32_rotl(bi,w)^base.I32_rotl(bi,x)^base.I32_rotl(bi,y))-1841331548
aB=base.I32_rotl(aA,z)^base.I32_rotl(aA,A)^base.I32_rotl(aA,B)+(aA&(az^ay)^az&ay)+fq
bj=ax+fq
fr=bg+fb+(bj&(bh^bi)^bh)+(base.I32_rotl(bj,w)^base.I32_rotl(bj,x)^base.I32_rotl(bj,y))-1424204075
aC=base.I32_rotl(aB,z)^base.I32_rotl(aB,A)^base.I32_rotl(aB,B)+(aB&(aA^az)^aA&az)+fr
bk=ay+fr
fs=bh+fc+(bk&(bj^bi)^bi)+(base.I32_rotl(bk,w)^base.I32_rotl(bk,x)^base.I32_rotl(bk,y))-670586216
aD=base.I32_rotl(aC,z)^base.I32_rotl(aC,A)^base.I32_rotl(aC,B)+(aC&(aA^aB)^aA&aB)+fs
bl=az+fs
ft=bi+fd+(bl&(bk^bj)^bj)+(base.I32_rotl(bl,w)^base.I32_rotl(bl,x)^base.I32_rotl(bl,y))+310598401
aE=base.I32_rotl(aD,z)^base.I32_rotl(aD,A)^base.I32_rotl(aD,B)+(aD&(aB^aC)^aB&aC)+ft
bm=aA+ft
fu=bj+fe+(bm&(bl^bk)^bk)+(base.I32_rotl(bm,w)^base.I32_rotl(bm,x)^base.I32_rotl(bm,y))+607225278
aF=base.I32_rotl(aE,z)^base.I32_rotl(aE,A)^base.I32_rotl(aE,B)+(aE&(aD^aC)^aD&aC)+fu
bn=aB+fu
fv=bk+ff+(bn&(bl^bm)^bl)+(base.I32_rotl(bn,w)^base.I32_rotl(bn,x)^base.I32_rotl(bn,y))+1426881987
aG=base.I32_rotl(aF,z)^base.I32_rotl(aF,A)^base.I32_rotl(aF,B)+(aF&(aD^aE)^aD&aE)+fv
bo=fv+aC
fw=bl+fg+(bo&(bn^bm)^bm)+(base.I32_rotl(bo,w)^base.I32_rotl(bo,x)^base.I32_rotl(bo,y))+1925078388
aH=base.I32_rotl(aG,z)^base.I32_rotl(aG,A)^base.I32_rotl(aG,B)+(aG&(aF^aE)^aF&aE)+fw
bp=fw+aD
fx=bm+fh+(bp&(bn^bo)^bn)+(base.I32_rotl(bp,w)^base.I32_rotl(bp,x)^base.I32_rotl(bp,y))-2132889090
bG=base.I32_rotl(aH,z)^base.I32_rotl(aH,A)^base.I32_rotl(aH,B)+(aH&(aF^aG)^aF&aG)+fx
bS=fx+aE
fy=bn+fi+(bS&(bo^bp)^bo)+(base.I32_rotl(bS,w)^base.I32_rotl(bS,x)^base.I32_rotl(bS,y))-1680079193
b6=base.I32_rotl(bG,z)^base.I32_rotl(bG,A)^base.I32_rotl(bG,B)+(bG&(aH^aG)^aH&aG)+fy
b7=aF+fy
fz=bo+fj+(b7&(bS^bp)^bp)+(base.I32_rotl(b7,w)^base.I32_rotl(b7,x)^base.I32_rotl(b7,y))-1046744716
W=base.I32_rotl(b6,z)^base.I32_rotl(b6,A)^base.I32_rotl(b6,B)+(b6&(bG^aH)^bG&aH)+fz
cf=bG
fA=aH
cg=bS
bT=b6
aI=fz+aG
X=24440832
b8=b7
fB=bp
k=o
for{db=9
p=2
hi= *_i32(a,uint32(c+(k+db)&db<<(uint(p)%32)))
fC=1
fD=c+(k+fC)&db<<(uint(p)%32)
ch= *_i32(a,uint32(fD))
i=10
hj= *_i32(a,uint32(c+(k+i)&i<<(uint(p)%32)))
dc=8
fE=k&dc
H=c+fE<<(uint(p)%32)
dd= *_i32(a,uint32(H)+8)
bq=25
O=14
aJ=3
Y=15
ci= *_i32(a,uint32(c+(k-fC)&Y<<(uint(p)%32)))
P=13
fF=ch+hj+(base.I32_rotl(dd,bq)^base.I32_rotl(dd,O)^int32(uint32(dd)>>(uint(aJ)%32)))+(base.I32_rotl(ci,Y)^base.I32_rotl(ci,P)^int32(uint32(ci)>>(uint(i)%32)))
*_i32(a,uint32(fD))=fF
fG=c+(k+p)&i<<(uint(p)%32)
hk= *_i32(a,uint32(fG))
de=11
hl= *_i32(a,uint32(c+(k+de)&de<<(uint(p)%32)))
hm= *_i32(a,uint32(H))
cj= *_i32(a,uint32(c+(k+O)&O<<(uint(p)%32)))
bU=hm+(hi+(base.I32_rotl(ch,bq)^base.I32_rotl(ch,O)^int32(uint32(ch)>>(uint(aJ)%32))))+(base.I32_rotl(cj,Y)^base.I32_rotl(cj,P)^int32(uint32(cj)>>(uint(i)%32)))
df= *_i32(a,uint32(H)+12)
fH=hk+(hl+(base.I32_rotl(bU,Y)^base.I32_rotl(bU,P)^int32(uint32(bU)>>(uint(i)%32))))+(base.I32_rotl(df,bq)^base.I32_rotl(df,O)^int32(uint32(df)>>(uint(aJ)%32)))
*_i32(a,uint32(fG))=fH
fI=c+(k+aJ)&de<<(uint(p)%32)
hn= *_i32(a,uint32(fI))
dg=12
ho= *_i32(a,uint32(c+(k+dg)&dg<<(uint(p)%32)))
dh= *_i32(a,uint32(H)+16)
di= *_i32(a,uint32(H)+4)
fJ=hn+(ho+(base.I32_rotl(dh,bq)^base.I32_rotl(dh,O)^int32(uint32(dh)>>(uint(aJ)%32))))+(base.I32_rotl(di,Y)^base.I32_rotl(di,P)^int32(uint32(di)>>(uint(i)%32)))
*_i32(a,uint32(fI))=fJ
*_i32(a,uint32(H))=bU
fK=c+(k+4)&dg<<(uint(p)%32)
hp= *_i32(a,uint32(fK))
hq= *_i32(a,uint32(c+(k+P)&P<<(uint(p)%32)))
dj= *_i32(a,uint32(H)+20)
dk= *_i32(a,uint32(H)+8)
fL=hp+(hq+(base.I32_rotl(dj,bq)^base.I32_rotl(dj,O)^int32(uint32(dj)>>(uint(aJ)%32))))+(base.I32_rotl(dk,Y)^base.I32_rotl(dk,P)^int32(uint32(dk)>>(uint(i)%32)))
*_i32(a,uint32(fK))=fL
fM=c+(k+5)&P<<(uint(p)%32)
hr= *_i32(a,uint32(fM))
dl= *_i32(a,uint32(H)+24)
dm= *_i32(a,uint32(H)+12)
fN=cj+hr+(base.I32_rotl(dl,bq)^base.I32_rotl(dl,O)^int32(uint32(dl)>>(uint(aJ)%32)))+(base.I32_rotl(dm,Y)^base.I32_rotl(dm,P)^int32(uint32(dm)>>(uint(i)%32)))
*_i32(a,uint32(fM))=fN
fO=c+(k+6)&O<<(uint(p)%32)
hs= *_i32(a,uint32(fO))
dn= *_i32(a,uint32(H)+28)
do= *_i32(a,uint32(H)+16)
fP=ci+hs+(base.I32_rotl(dn,bq)^base.I32_rotl(dn,O)^int32(uint32(dn)>>(uint(aJ)%32)))+(base.I32_rotl(do,Y)^base.I32_rotl(do,P)^int32(uint32(do)>>(uint(i)%32)))
*_i32(a,uint32(fO))=fP
aK=7
fQ=c+(k+aK)&Y<<(uint(p)%32)
ht= *_i32(a,uint32(fQ))
dp= *_i32(a,uint32(c+(fE^dc)<<(uint(p)%32)))
dq= *_i32(a,uint32(H)+20)
fR=ht+bU+(base.I32_rotl(dp,bq)^base.I32_rotl(dp,O)^int32(uint32(dp)>>(uint(aJ)%32)))+(base.I32_rotl(dq,Y)^base.I32_rotl(dq,P)^int32(uint32(dq)>>(uint(i)%32)))
*_i32(a,uint32(fQ))=fR
hu= *_i32(a,uint32(X- -64))
br=26
bs=21
fS=hu+(fB+(base.I32_rotl(aI,br)^base.I32_rotl(aI,bs)^base.I32_rotl(aI,aK))+((cg^b8)&aI^cg))+bU
bt=30
bu=19
aL=fS+(base.I32_rotl(W,bt)^base.I32_rotl(W,bu)^base.I32_rotl(W,i)+(W&(cf^bT)^cf&bT))
hv= *_i32(a,uint32(X+68))
bv=fA+fS
fT=hv+cg+(bv&(aI^b8)^b8)+(base.I32_rotl(bv,br)^base.I32_rotl(bv,bs)^base.I32_rotl(bv,aK))+fF
aM=base.I32_rotl(aL,bt)^base.I32_rotl(aL,bu)^base.I32_rotl(aL,i)+(aL&(W^bT)^W&bT)+fT
hw= *_i32(a,uint32(X+72))
bw=cf+fT
fU=hw+b8+fH+(bw&(bv^aI)^aI)+(base.I32_rotl(bw,br)^base.I32_rotl(bw,bs)^base.I32_rotl(bw,aK))
aN=base.I32_rotl(aM,bt)^base.I32_rotl(aM,bu)^base.I32_rotl(aM,i)+(aM&(aL^W)^aL&W)+fU
hx= *_i32(a,uint32(X+76))
bx=bT+fU
fV=hx+aI+fJ+(bx&(bw^bv)^bv)+(base.I32_rotl(bx,br)^base.I32_rotl(bx,bs)^base.I32_rotl(bx,aK))
aO=base.I32_rotl(aN,bt)^base.I32_rotl(aN,bu)^base.I32_rotl(aN,i)+(aN&(aL^aM)^aL&aM)+fV
hy= *_i32(a,uint32(X+80))
by=W+fV
fW=hy+bv+fL+(by&(bw^bx)^bw)+(base.I32_rotl(by,br)^base.I32_rotl(by,bs)^base.I32_rotl(by,aK))
Z=base.I32_rotl(aO,bt)^base.I32_rotl(aO,bu)^base.I32_rotl(aO,i)+(aO&(aM^aN)^aM&aN)+fW
hz= *_i32(a,uint32(X+84))
aP=aL+fW
fX=hz+bw+fN+(aP&(by^bx)^bx)+(base.I32_rotl(aP,br)^base.I32_rotl(aP,bs)^base.I32_rotl(aP,aK))
bz=base.I32_rotl(Z,bt)^base.I32_rotl(Z,bu)^base.I32_rotl(Z,i)+(Z&(aO^aN)^aO&aN)+fX
hA= *_i32(a,uint32(X+88))
bH=fX+aM
fY=hA+bx+fP+(bH&(by^aP)^by)+(base.I32_rotl(bH,br)^base.I32_rotl(bH,bs)^base.I32_rotl(bH,aK))
bV=base.I32_rotl(bz,bt)^base.I32_rotl(bz,bu)^base.I32_rotl(bz,i)+(bz&(Z^aO)^Z&aO)+fY
hB= *_i32(a,uint32(X+92))
bW=fY+aN
fZ=hB+by+fR+(bW&(bH^aP)^aP)+(base.I32_rotl(bW,br)^base.I32_rotl(bW,bs)^base.I32_rotl(bW,aK))
f0=base.I32_rotl(bV,bt)^base.I32_rotl(bV,bu)^base.I32_rotl(bV,i)+(bV&(bz^Z)^bz&Z)+fZ
f1=fZ+aO
if uint32(k)<56{W=f0
cf=bz
fA=Z
cg=bH
bT=bV
aI=f1
X=X+32
b8=bW
fB=aP
k=k+dc
continue
}
break
break
}
f2=aP+cV
*_i32(a,uint32(l1)+28)=f2
f3=bH+b4
*_i32(a,uint32(l1)+24)=f3
f4=bW+bR
*_i32(a,uint32(l1)+20)=f4
f5=f1+V
*_i32(a,uint32(l1)+16)=f5
f6=Z+cW
*_i32(a,uint32(l1)+12)=f6
f7=bz+b5
*_i32(a,uint32(l1)+8)=f7
f8=bV+bF
*_i32(a,uint32(l1)+4)=f8
f9=f0+N
*_i32(a,uint32(l1))=f9
ga=e3-1
if ga!=0{g=g- -64
e3=ga
N=f9
V=f5
bF=f8
bR=f4
b4=f3
b5=f7
cV=f2
cW=f6
continue
}
break
break
}
*_i32(a,uint32(l1)+104)=0
Fn18832(m,bK,64)
a=m.M
hC=m.ExcPending
if hC!=0{return 0
}
dr= *_i32(a,uint32(l1)+108)
switch dr-24{case 0:dH= *_i32(a,uint32(l1))
bX=16
bY= -16711936
I=8
*_i32(a,uint32(l0))=int32(uint32((dH^base.I32_rotr(dH,bX))&bY)>>(uint(I)%32))^base.I32_rotr(dH,I)
dI= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=int32(uint32((dI^base.I32_rotr(dI,bX))&bY)>>(uint(I)%32))^base.I32_rotr(dI,I)
dJ= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=int32(uint32((dJ^base.I32_rotr(dJ,bX))&bY)>>(uint(I)%32))^base.I32_rotr(dJ,I)
dK= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=int32(uint32((dK^base.I32_rotr(dK,bX))&bY)>>(uint(I)%32))^base.I32_rotr(dK,I)
dL= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=int32(uint32((dL^base.I32_rotr(dL,bX))&bY)>>(uint(I)%32))^base.I32_rotr(dL,I)
dM= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=int32(uint32((dM^base.I32_rotr(dM,bX))&bY)>>(uint(I)%32))^base.I32_rotr(dM,I)
return 1
default:if 32<uint32(dr){dQ=0
}else{if uint32(dr)<4{dQ=1
}else{dN=l0
dO=l1
gb=0
for{dP= *_i32(a,uint32(dO))
gc=8
*_i32(a,uint32(dN))=int32(uint32((dP^base.I32_rotr(dP,int32(16)))&-16711936)>>(uint(gc)%32))^base.I32_rotr(dP,gc)
gd=1
ge=4
gf=gb+gd
hD= *_i32(a,uint32(l1)+108)
if uint32(gf)<uint32(int32(uint32(hD)>>2)){dN=dN+ge
dO=dO+ge
gb=gf
continue
}
break
break
}
dQ=gd
}
}
return dQ
case 4:dA= *_i32(a,uint32(l1))
bI=16
bJ= -16711936
D=8
*_i32(a,uint32(l0))=int32(uint32((dA^base.I32_rotr(dA,bI))&bJ)>>(uint(D)%32))^base.I32_rotr(dA,D)
dB= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=int32(uint32((dB^base.I32_rotr(dB,bI))&bJ)>>(uint(D)%32))^base.I32_rotr(dB,D)
dC= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=int32(uint32((dC^base.I32_rotr(dC,bI))&bJ)>>(uint(D)%32))^base.I32_rotr(dC,D)
dD= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=int32(uint32((dD^base.I32_rotr(dD,bI))&bJ)>>(uint(D)%32))^base.I32_rotr(dD,D)
dE= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=int32(uint32((dE^base.I32_rotr(dE,bI))&bJ)>>(uint(D)%32))^base.I32_rotr(dE,D)
dF= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=int32(uint32((dF^base.I32_rotr(dF,bI))&bJ)>>(uint(D)%32))^base.I32_rotr(dF,D)
dG= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=int32(uint32((dG^base.I32_rotr(dG,bI))&bJ)>>(uint(D)%32))^base.I32_rotr(dG,D)
return 1
case 8:ds= *_i32(a,uint32(l1))
bA=16
bB= -16711936
C=8
*_i32(a,uint32(l0))=int32(uint32((ds^base.I32_rotr(ds,bA))&bB)>>(uint(C)%32))^base.I32_rotr(ds,C)
dt= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=int32(uint32((dt^base.I32_rotr(dt,bA))&bB)>>(uint(C)%32))^base.I32_rotr(dt,C)
du= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=int32(uint32((du^base.I32_rotr(du,bA))&bB)>>(uint(C)%32))^base.I32_rotr(du,C)
dv= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=int32(uint32((dv^base.I32_rotr(dv,bA))&bB)>>(uint(C)%32))^base.I32_rotr(dv,C)
dw= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=int32(uint32((dw^base.I32_rotr(dw,bA))&bB)>>(uint(C)%32))^base.I32_rotr(dw,C)
dx= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=int32(uint32((dx^base.I32_rotr(dx,bA))&bB)>>(uint(C)%32))^base.I32_rotr(dx,C)
dy= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=int32(uint32((dy^base.I32_rotr(dy,bA))&bB)>>(uint(C)%32))^base.I32_rotr(dy,C)
dz= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=int32(uint32((dz^base.I32_rotr(dz,bA))&bB)>>(uint(C)%32))^base.I32_rotr(dz,C)
return 1
}
}
func Fn21790(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,k,G,bd,H,I,l,be,bf,J,n,K,bg,L,N,f int32
var O,bh,bi,bj,bk,P,bl,Q,o,R,bm,S,T,g,U,bn int32
var bo,bp,bq,V,br,W,p,X,bs,Y,Z,h,aa,bt,bu,bv int32
var bw,ab,bx,ac,q,ad,by,ae,af,i,ag,bz,bA,bB,bC,ah int32
var bD,ai,r,aj,bE,ak,al,j,am,bF,bG,bH,bI,an,bJ,ao int32
var s,ap,bK,aq,ar,t,as,bL,at,bM,bN,bO,au,u,av,bP int32
var aw,ax,v,ay,bQ,az,bR,bS,bT,aA,w,aB,bU,aC,aD,x int32
var aE,bV,aF,bW,bX,bY,aG,y,aH,bZ,aI,aJ,z,aK,b0,aL int32
var b1,b2,b3,aM,A,aN,b4,aO,aP,B,aQ,b5,aR,b6,b7,b8 int32
var aS,C,aT,b9,aU,aV,c,aW,ca,cb,cc,aX,cd,aY,ce,aZ int32
var D,a0,cf,a1,a2,d,a3,cg,ch,ci,a4,cj,a5,ck,a6,E int32
var a7,cl,a8,a9,e,ba,cm,cn,co,bb,cp,bc,cq,b int32
if l1==0{goto c
}
F= *_i32(a,uint32(l1))
if F==0{goto c
}
k=l1
G=F
B:bd=Fn37990(m,8862317,G)
a=m.M
if bd==0{goto C
}
H=k+20
I= *_i32(a,uint32(H))
if I!=0{k=H
G=I
goto B
}
c:l=0
D:if l==0{goto E
}
be=Fn18895(m,l,l0- -64)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{return 0
}
E:if l1==0{goto d
}
J= *_i32(a,uint32(l1))
if J==0{goto d
}
n=l1
K=J
F:bg=Fn37990(m,8687675,K)
a=m.M
if bg==0{goto G
}
L=n+20
N= *_i32(a,uint32(L))
if N!=0{n=L
K=N
goto F
}
d:f=0
H:if f!=0{goto I
}
J:if l1==0{goto e
}
Q= *_i32(a,uint32(l1))
if Q==0{goto e
}
o=l1
R=Q
K:bm=Fn37990(m,8916760,R)
a=m.M
if bm==0{goto L
}
S=o+20
T= *_i32(a,uint32(S))
if T!=0{o=S
R=T
goto K
}
e:g=0
M:if g!=0{goto N
}
O:if l1==0{goto f
}
W= *_i32(a,uint32(l1))
if W==0{goto f
}
p=l1
X=W
P:bs=Fn37990(m,8857443,X)
a=m.M
if bs==0{goto Q
}
Y=p+20
Z= *_i32(a,uint32(Y))
if Z!=0{p=Y
X=Z
goto P
}
f:h=0
R:if h!=0{goto S
}
T:if l1==0{goto g
}
ac= *_i32(a,uint32(l1))
if ac==0{goto g
}
q=l1
ad=ac
U:by=Fn37990(m,8525067,ad)
a=m.M
if by==0{goto V
}
ae=q+20
af= *_i32(a,uint32(ae))
if af!=0{q=ae
ad=af
goto U
}
g:i=0
W:if i!=0{goto X
}
Y:if l1==0{goto h
}
ai= *_i32(a,uint32(l1))
if ai==0{goto h
}
r=l1
aj=ai
Z:bE=Fn37990(m,8810535,aj)
a=m.M
if bE==0{goto aa
}
ak=r+20
al= *_i32(a,uint32(ak))
if al!=0{r=ak
aj=al
goto Z
}
h:j=0
ab:if j!=0{goto ac
}
ad:if l1==0{goto i
}
ao= *_i32(a,uint32(l1))
if ao==0{goto i
}
s=l1
ap=ao
ae:bK=Fn37990(m,8696614,ap)
a=m.M
if bK==0{goto af
}
aq=s+20
ar= *_i32(a,uint32(aq))
if ar!=0{s=aq
ap=ar
goto ae
}
i:t=0
ag:if t==0{goto j
}
as=l0+24
bL= *_i32(a,uint32(l0)+24)
if bL!=0{goto k
}
at=Fn17308(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(as))=at
if at!=0{goto k
}
return 0
C:l=k
goto D
a:return 0
b:return b
G:f=n
goto H
I:O=0
bh= *_i32(a,uint32(f)+4)
if bh!=4{b=O
goto b
}
bi= *_i32(a,uint32(l0)+4)
Fn18829(m,bi,9121902,1105)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(f)+8)
P=Fn18840(m,bk,9121902,1105)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l0)+4)=P
if P==0{b=O
goto b
}
goto J
L:g=o
goto M
N:U=0
bn= *_i32(a,uint32(g)+4)
if bn!=4{b=U
goto b
}
bo= *_i32(a,uint32(l0)+20)
Fn18829(m,bo,9121902,1106)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(g)+8)
V=Fn18840(m,bq,9121902,1106)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l0)+20)=V
if V==0{b=U
goto b
}
goto O
Q:h=p
goto R
S:aa=0
bt= *_i32(a,uint32(h)+4)
if bt!=4{b=aa
goto b
}
bu= *_i32(a,uint32(l0)+8)
Fn18829(m,bu,9121902,1107)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(h)+8)
ab=Fn18840(m,bw,9121902,1107)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l0)+8)=ab
if ab==0{b=aa
goto b
}
goto T
V:i=q
goto W
X:ag=0
bz= *_i32(a,uint32(i)+4)
if bz!=4{b=ag
goto b
}
bA= *_i32(a,uint32(l0)+12)
Fn18829(m,bA,9121902,1108)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(i)+8)
ah=Fn18840(m,bC,9121902,1108)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l0)+12)=ah
if ah==0{b=ag
goto b
}
goto Y
aa:j=r
goto ab
ac:am=0
bF= *_i32(a,uint32(j)+4)
if bF!=4{b=am
goto b
}
bG= *_i32(a,uint32(l0)+16)
Fn18829(m,bG,9121902,1109)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(j)+8)
an=Fn18840(m,bI,9121902,1109)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l0)+16)=an
if an==0{b=am
goto b
}
goto ad
j:if l1==0{goto l
}
au= *_i32(a,uint32(l1))
if au==0{goto l
}
u=l1
av=au
ah:bP=Fn37990(m,9154951,av)
a=m.M
if bP==0{goto ai
}
aw=u+20
ax= *_i32(a,uint32(aw))
if ax!=0{u=aw
av=ax
goto ah
}
l:v=0
aj:if v==0{goto m
}
ay=l0+28
bQ= *_i32(a,uint32(l0)+28)
if bQ!=0{goto n
}
az=Fn17308(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(ay))=az
if az!=0{goto n
}
return 0
af:t=s
goto ag
k:bN=Fn18909(m,t,as)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto j
}
return 0
m:if l1==0{goto o
}
aA= *_i32(a,uint32(l1))
if aA==0{goto o
}
w=l1
aB=aA
ak:bU=Fn37990(m,9140555,aB)
a=m.M
if bU==0{goto al
}
aC=w+20
aD= *_i32(a,uint32(aC))
if aD!=0{w=aC
aB=aD
goto ak
}
o:x=0
am:if x==0{goto p
}
aE=l0+32
bV= *_i32(a,uint32(l0)+32)
if bV!=0{goto q
}
aF=Fn17308(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(aE))=aF
if aF!=0{goto q
}
return 0
ai:v=u
goto aj
n:bS=Fn18909(m,v,ay)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{goto m
}
return 0
p:if l1==0{goto r
}
aG= *_i32(a,uint32(l1))
if aG==0{goto r
}
y=l1
aH=aG
an:bZ=Fn37990(m,8671881,aH)
a=m.M
if bZ==0{goto ao
}
aI=y+20
aJ= *_i32(a,uint32(aI))
if aJ!=0{y=aI
aH=aJ
goto an
}
r:z=0
ap:if z==0{goto s
}
aK=l0+36
b0= *_i32(a,uint32(l0)+36)
if b0!=0{goto t
}
aL=Fn17308(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(aK))=aL
if aL!=0{goto t
}
return 0
al:x=w
goto am
q:bX=Fn18909(m,x,aE)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto p
}
return 0
s:if l1==0{goto u
}
aM= *_i32(a,uint32(l1))
if aM==0{goto u
}
A=l1
aN=aM
aq:b4=Fn37990(m,8640207,aN)
a=m.M
if b4==0{goto ar
}
aO=A+20
aP= *_i32(a,uint32(aO))
if aP!=0{A=aO
aN=aP
goto aq
}
u:B=0
as:if B==0{goto v
}
aQ=l0+40
b5= *_i32(a,uint32(l0)+40)
if b5!=0{goto w
}
aR=Fn17308(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(aQ))=aR
if aR!=0{goto w
}
return 0
ao:z=y
goto ap
t:b2=Fn18909(m,z,aK)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2!=0{goto s
}
return 0
v:if l1==0{goto x
}
aS= *_i32(a,uint32(l1))
if aS==0{goto x
}
C=l1
aT=aS
at:b9=Fn37990(m,9072615,aT)
a=m.M
if b9==0{goto au
}
aU=C+20
aV= *_i32(a,uint32(aU))
if aV!=0{C=aU
aT=aV
goto at
}
x:c=0
av:if c!=0{goto aw
}
ax:if l1==0{goto y
}
aZ= *_i32(a,uint32(l1))
if aZ==0{goto y
}
D=l1
a0=aZ
ay:cf=Fn37990(m,8642778,a0)
a=m.M
if cf==0{goto az
}
a1=D+20
a2= *_i32(a,uint32(a1))
if a2!=0{D=a1
a0=a2
goto ay
}
y:d=0
aA:if d!=0{goto aB
}
aC:if l1==0{goto z
}
a6= *_i32(a,uint32(l1))
if a6==0{goto z
}
E=l1
a7=a6
aD:cl=Fn37990(m,8775061,a7)
a=m.M
if cl==0{goto aE
}
a8=E+20
a9= *_i32(a,uint32(a8))
if a9!=0{E=a8
a7=a9
goto aD
}
z:e=0
aF:if e!=0{goto aG
}
A:b=1
goto b
ar:B=A
goto as
w:b7=Fn18909(m,B,aQ)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto v
}
return 0
au:c=C
goto av
aw:aW=0
ca= *_i32(a,uint32(c)+4)
if ca!=5{b=aW
goto b
}
cb= *_i32(a,uint32(l0)+48)
Fn18829(m,cb,9121902,1117)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
aX= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+56)=aX
cd= *_i32(a,uint32(c)+8)
aY=Fn18843(m,cd,aX,9121902,1117)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(l0)+48)=aY
if aY==0{b=aW
goto b
}
goto ax
az:d=D
goto aA
aB:a3=0
cg= *_i32(a,uint32(d)+4)
if cg!=5{b=a3
goto b
}
ch= *_i32(a,uint32(l0)+44)
Fn18829(m,ch,9121902,1119)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
a4= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+52)=a4
cj= *_i32(a,uint32(d)+8)
a5=Fn18843(m,cj,a4,9121902,1119)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(l0)+44)=a5
if a5==0{b=a3
goto b
}
goto aC
aE:e=E
goto aF
aG:ba=0
cm= *_i32(a,uint32(e)+4)
if cm!=5{b=ba
goto b
}
cn= *_i32(a,uint32(l0)+72)
Fn18829(m,cn,9121902,1122)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
bb= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l0)+76)=bb
cp= *_i32(a,uint32(e)+8)
bc=Fn18843(m,cp,bb,9121902,1122)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l0)+72)=bc
if bc==0{b=ba
goto b
}
goto A
goto A
}
func Fn22041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,ab,x,I,J,g,j,b,k,l,n,o,p,q,r,ac int32
var ad,K,L,ae,B,af,N,O,ag,C,P,Q,ah,D,A,ai int32
var aj,ak,s,t,u,v,d,e,f,i,R,S,al,am,T,an int32
var ao,ap,E,aq,w,ar,as,F,at,U,au,V,av,y,aw,ax int32
var G,ay,az,W,X,Y,aA,z,aB,aC,H,aD,aE,Z,aa,c int32
h=0
ab=m.G0
x=ab-16
m.G0=x
if l0==h{c=h
goto b
}
I=1
if l1==0{c=I
goto b
}
J= *_i32(a,uint32(l1))
if J==0{c=I
goto b
}
g=l1
j=0
b=J
k=h
l=h
n=h
o=h
p=h
q=h
r=h
l:ac=int32(*_u8(a,uint32(b)))
switch ac-99{case 0:goto m
default:s=j
t=k
u=l
v=n
d=o
e=p
f=q
i=r
case 8:goto n
case 16:goto o
}
c:R=g+20
S= *_i32(a,uint32(R))
if S!=0{g=R
j=s
b=S
k=t
l=u
n=v
o=d
p=e
q=f
r=i
goto l
}
if i!=0{goto p
}
q:if e==0{goto f
}
an= *_i32(a,uint32(e)+4)
if an==5{goto r
}
c=0
b:m.G0=x+16
return c
d:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9110245,A,8671989)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(x))=b
Fn17930(m,57,252,9040380,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=0
goto b
s:if k==0{s=j
t=g
u=l
v=n
d=o
e=p
f=q
i=g
goto c
}
A=142
goto d
e:s=j
t=k
u=l
v=n
d=o
e=p
f=q
i=r
goto c
o:af=int32(*_u8(a,uint32(b)+1))
switch af-97{case 0:goto t
default:s=j
t=k
u=l
v=n
d=o
e=p
f=q
i=r
goto c
case 8:goto u
}
n:K=int32(*_u8(a,uint32(b)+1))
if K!=101{goto v
}
L=int32(*_u8(a,uint32(b)+2))
if L!=121{goto w
}
ae=int32(*_u8(a,uint32(b)+3))
B=ae
g:if B!=0{goto e
}
if n==0{s=j
t=k
u=l
v=g
d=o
e=g
f=q
i=r
goto c
}
A=116
goto d
m:ad=Fn37990(m,8773235,b+1)
a=m.M
if ad!=0{goto e
}
if j==0{s=g
t=k
u=l
v=n
d=g
e=p
f=q
i=r
goto c
}
A=105
goto d
v:B=101-K
goto g
w:B=121-L
goto g
u:P=int32(*_u8(a,uint32(b)+2))
if P!=122{goto x
}
Q=int32(*_u8(a,uint32(b)+3))
if Q!=101{goto y
}
ah=int32(*_u8(a,uint32(b)+4))
D=0-ah
h:if D==0{goto s
}
goto e
t:N=int32(*_u8(a,uint32(b)+2))
if N!=108{goto z
}
O=int32(*_u8(a,uint32(b)+3))
if O!=116{goto A
}
ag=int32(*_u8(a,uint32(b)+4))
C=ag
i:if C!=0{goto e
}
if l==0{s=j
t=k
u=g
v=n
d=o
e=p
f=g
i=r
goto c
}
A=131
goto d
z:C=108-N
goto i
A:C=116-O
goto i
x:D=122-P
goto h
y:D=101-Q
goto h
a:return 0
f:if d!=0{goto B
}
C:Y=1
if f==0{c=Y
goto b
}
aA= *_i32(a,uint32(f)+4)
if aA!=5{goto D
}
z= *_i32(a,uint32(f)+12)
if 17<=uint32(z){goto E
}
aE= *_i32(a,uint32(f)+8)
Z=l0+264
if z!=0{goto F
}
G:aa=16-z
if aa!=0{goto H
}
I:c=Y
goto b
r:w= *_i32(a,uint32(e)+12)
if uint32(w-65)<=4294967231{goto J
}
U=l0+296
if w!=0{goto K
}
L:if 63<uint32(w){goto j
}
V=64-w
if V==0{goto j
}
base.MemoryFill(m,w+U,int32(0),V)
j: *_u8(a,uint32(l0+232)+1)=uint8(w)
goto f
k:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9127607,197,8568314)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
E=0
Fn17930(m,57,113,E,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=E
goto b
p:al=Fn18900(m,i,x+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto k
}
T= *_i32(a,uint32(x)+12)
if 63<uint32(T-1){goto k
}
*_u8(a,uint32(l0+232))=uint8(T)
goto q
J:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9127607,96,8411928)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
F=0
Fn17930(m,57,105,F,F)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=F
goto b
K:au= *_i32(a,uint32(e)+8)
base.MemoryCopy(m,U,au,w)
goto L
B:av= *_i32(a,uint32(d)+4)
if av!=5{goto M
}
y= *_i32(a,uint32(d)+12)
if 17<=uint32(y){goto N
}
az= *_i32(a,uint32(d)+8)
W=l0+280
if y!=0{goto O
}
P:X=16-y
if X!=0{goto Q
}
R:goto C
M:c=0
goto b
N:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9127607,216,8568314)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
G=0
Fn17930(m,57,111,G,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=G
goto b
O:base.MemoryCopy(m,W,az,y)
goto P
Q:base.MemoryFill(m,y+W,int32(0),X)
goto R
D:c=0
goto b
E:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9127607,231,8568314)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
H=0
Fn17930(m,57,112,H,H)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=H
goto b
F:base.MemoryCopy(m,Z,aE,z)
goto G
H:base.MemoryFill(m,Z+z,int32(0),aa)
goto I
}
func Fn22051(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,ab,x,I,J,g,j,b,k,l,n,o,p,q,r,ac int32
var ad,K,L,ae,B,af,N,O,ag,C,P,Q,ah,D,A,ai int32
var aj,ak,s,t,u,v,d,e,f,i,R,S,al,am,T,an int32
var ao,ap,E,aq,w,ar,as,F,at,U,au,V,av,y,aw,ax int32
var G,ay,az,W,X,Y,aA,z,aB,aC,H,aD,aE,Z,aa,c int32
h=0
ab=m.G0
x=ab-16
m.G0=x
if l0==h{c=h
goto b
}
I=1
if l1==0{c=I
goto b
}
J= *_i32(a,uint32(l1))
if J==0{c=I
goto b
}
g=l1
j=0
b=J
k=h
l=h
n=h
o=h
p=h
q=h
r=h
l:ac=int32(*_u8(a,uint32(b)))
switch ac-99{case 0:goto m
default:s=j
t=k
u=l
v=n
d=o
e=p
f=q
i=r
case 8:goto n
case 16:goto o
}
c:R=g+20
S= *_i32(a,uint32(R))
if S!=0{g=R
j=s
b=S
k=t
l=u
n=v
o=d
p=e
q=f
r=i
goto l
}
if i!=0{goto p
}
q:if e==0{goto f
}
an= *_i32(a,uint32(e)+4)
if an==5{goto r
}
c=0
b:m.G0=x+16
return c
d:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9110245,A,8671989)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(x))=b
Fn17930(m,57,252,9040380,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=0
goto b
s:if k==0{s=j
t=g
u=l
v=n
d=o
e=p
f=q
i=g
goto c
}
A=142
goto d
e:s=j
t=k
u=l
v=n
d=o
e=p
f=q
i=r
goto c
o:af=int32(*_u8(a,uint32(b)+1))
switch af-97{case 0:goto t
default:s=j
t=k
u=l
v=n
d=o
e=p
f=q
i=r
goto c
case 8:goto u
}
n:K=int32(*_u8(a,uint32(b)+1))
if K!=101{goto v
}
L=int32(*_u8(a,uint32(b)+2))
if L!=121{goto w
}
ae=int32(*_u8(a,uint32(b)+3))
B=ae
g:if B!=0{goto e
}
if n==0{s=j
t=k
u=l
v=g
d=o
e=g
f=q
i=r
goto c
}
A=116
goto d
m:ad=Fn37990(m,8773235,b+1)
a=m.M
if ad!=0{goto e
}
if j==0{s=g
t=k
u=l
v=n
d=g
e=p
f=q
i=r
goto c
}
A=105
goto d
v:B=101-K
goto g
w:B=121-L
goto g
u:P=int32(*_u8(a,uint32(b)+2))
if P!=122{goto x
}
Q=int32(*_u8(a,uint32(b)+3))
if Q!=101{goto y
}
ah=int32(*_u8(a,uint32(b)+4))
D=0-ah
h:if D==0{goto s
}
goto e
t:N=int32(*_u8(a,uint32(b)+2))
if N!=108{goto z
}
O=int32(*_u8(a,uint32(b)+3))
if O!=116{goto A
}
ag=int32(*_u8(a,uint32(b)+4))
C=ag
i:if C!=0{goto e
}
if l==0{s=j
t=k
u=g
v=n
d=o
e=p
f=g
i=r
goto c
}
A=131
goto d
z:C=108-N
goto i
A:C=116-O
goto i
x:D=122-P
goto h
y:D=101-Q
goto h
a:return 0
f:if d!=0{goto B
}
C:Y=1
if f==0{c=Y
goto b
}
aA= *_i32(a,uint32(f)+4)
if aA!=5{goto D
}
z= *_i32(a,uint32(f)+12)
if 9<=uint32(z){goto E
}
aE= *_i32(a,uint32(f)+8)
Z=l0+136
if z!=0{goto F
}
G:aa=8-z
if aa!=0{goto H
}
I:c=Y
goto b
r:w= *_i32(a,uint32(e)+12)
if uint32(w-33)<=4294967263{goto J
}
U=l0+152
if w!=0{goto K
}
L:if 31<uint32(w){goto j
}
V=32-w
if V==0{goto j
}
base.MemoryFill(m,w+U,int32(0),V)
j: *_u8(a,uint32(l0+120)+1)=uint8(w)
goto f
k:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9127607,197,8568314)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
E=0
Fn17930(m,57,113,E,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=E
goto b
p:al=Fn18900(m,i,x+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto k
}
T= *_i32(a,uint32(x)+12)
if 31<uint32(T-1){goto k
}
*_u8(a,uint32(l0+120))=uint8(T)
goto q
J:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9127607,96,8411928)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
F=0
Fn17930(m,57,105,F,F)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=F
goto b
K:au= *_i32(a,uint32(e)+8)
base.MemoryCopy(m,U,au,w)
goto L
B:av= *_i32(a,uint32(d)+4)
if av!=5{goto M
}
y= *_i32(a,uint32(d)+12)
if 9<=uint32(y){goto N
}
az= *_i32(a,uint32(d)+8)
W=l0+144
if y!=0{goto O
}
P:X=8-y
if X!=0{goto Q
}
R:goto C
M:c=0
goto b
N:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9127607,216,8568314)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
G=0
Fn17930(m,57,111,G,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=G
goto b
O:base.MemoryCopy(m,W,az,y)
goto P
Q:base.MemoryFill(m,y+W,int32(0),X)
goto R
D:c=0
goto b
E:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9127607,231,8568314)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
H=0
Fn17930(m,57,112,H,H)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=H
goto b
F:base.MemoryCopy(m,Z,aE,z)
goto G
H:base.MemoryFill(m,Z+z,int32(0),aa)
goto I
}
func Fn23075(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var dS,f,d,b,C,dT,bK,ar,dU,bL,dV,dW,as,dX,dY,dZ int32
var bM,R,bN,d0,bO,d1,d2,d3,d4,d5,bP,d6,bQ,d7,bR,bS int32
var d8,d9,ea,at,au,eb,av,bT,aw,ec,bU,bV,ax,ed,ay,S int32
var bW,ee,ef,bX,eg,eh,az,bY,ei,ej,ek,bZ,b0,b1,T,aA int32
var el,em,en,aB,aC,eo,ep,b2,b3,eq,er,b4,aD,b5,es,aE int32
var aF,et,eu,aG,ev,ew,U,V,D,b6,b7,b8,ex,b9,aH,E int32
var aI,aJ,ca,aK,aL,cb,aM,cc,F,cd,ce,cf,ey,aN,aO,G int32
var ez,aP,eA,eB,cg,ch,e,c,H,eC,ci,aQ,eD,cj,eE,eF int32
var aR,eG,eH,eI,ck,W,cl,eJ,cm,eK,eL,eM,eN,eO,cn,eP int32
var co,eQ,cp,cq,eR,eS,eT,aS,aT,eU,aU,cr,aV,eV,cs,ct int32
var aW,eW,aX,X,cu,eX,eY,cv,eZ,e0,aY,cw,e1,e2,e3,cx int32
var cy,cz,Y,aZ,e4,e5,e6,a0,a1,e7,e8,cA,cB,e9,fa,cC int32
var a2,cD,fb,a3,a4,fc,fd,a5,fe,ff,Z,aa,I,cE,cF,cG int32
var fg,cH,a6,J,a7,a8,cI,a9,ba,cJ,bb,cK,K,cL,cM,cN int32
var fh,bc,bd,L,fi,be,fj,fk,cO,N,fl,cP,fm,cQ,fn,fo int32
var k,cR,fp,fq,fr,fs,cS,ft,fu,cT,fv,fw,fx,j,fy,cU int32
var fz,cV,fA,fB,O,fC,fD,fE,fF,fG,cW,bf,fH,fI,ab,bg int32
var bh,cX,v,cY,fJ,i,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT int32
var fU,fV,fW,fX,fY,fZ,f0,o,f1,ac,f2,f3,f4,f5,ad,f6 int32
var f7,cZ,f8,f9,c0,ga,gb,gc,c1,gd,ae int32
var af,P,c2,c3,bi,c4,ag,c5,c6,bj,ah,c7,bk,c8,bl,bm int64
var c9,da,db,p,w,bn,dc,dd,de,bo,bp,ai,bq,df,dg,l int64
var ge,gf,gg,gh,dh,di,dj,aj,dk,br,dl,dm,q,dn,do,ak int64
var bs,bt,dp,bu,x,bv,r,dq,dr,y,g,al,Q,ds,dt,bw int64
var du,am,dv,dw,bx,an,dx,by,dy,bz,bA,dz,dA,dB,s,z int64
var bB,dC,dD,dE,bC,bD,ao,bE,dF,dG,n,gi,gj,gk,gl,dH int64
var dI,dJ,ap,dK,bF,dL,dM,t,dN,dO,aq,bG,bH,dP,bI,A int64
var bJ,u,dQ,dR,B,h int64
_,_,_=fV,fX,f3
dS=m.G0
f=dS-320
m.G0=f
*_i32(a,uint32(f)+36)=0
d=l1
ab:b=f+36
af=0
P=1
C=int32(*_u8(a,uint32(d)))
dT=int32(*_u8(a,uint32(C)+uint32(_consts[97])))
switch dT{case 0:goto ac
case 1:goto ad
case 2,27:q=P
goto f
case 3:goto t
case 4,5:goto ae
case 6:goto af
case 7:goto ag
case 8:goto ah
case 9:goto ai
case 10:goto aj
case 11:goto ak
case 12:goto al
case 13:goto am
case 14:goto an
case 15:goto ao
case 16:goto ap
case 17:goto aq
case 18:goto ar
case 19:goto as
case 20:goto at
case 21:goto au
case 22:goto av
case 23:goto aw
case 24:goto ax
case 25:goto ay
case 26:goto az
default:case 29:goto aA
case 30:goto aB
}
*_i32(a,uint32(b))=186
c:y=1
h:g=y
a:cg=d+base.I32_wrap_i64(g)
ch= *_i32(a,uint32(f)+36)
if ch&-2==184{d=cg
goto ab
}
if ch!=17{goto u
}
*_i32(a,uint32(f)+36)=0
e=cg
aC:c=f+36
al=0
Q=1
H=int32(*_u8(a,uint32(e)))
eC=int32(*_u8(a,uint32(H)+uint32(_consts[97])))
switch eC{case 0:goto aD
case 1:goto aE
case 2,27:t=Q
goto g
case 3:goto v
case 4,5:goto aF
case 6:goto aG
case 7:goto aH
case 8:goto aI
case 9:goto aJ
case 10:goto aK
case 11:goto aL
case 12:goto aM
case 13:goto aN
case 14:goto aO
case 15:goto aP
case 16:goto aQ
case 17:goto aR
case 18:goto aS
case 19:goto aT
case 20:goto aU
case 21:goto aV
case 22:goto aW
case 23:goto aX
case 24:goto aY
case 25:goto aZ
case 26:goto a0
default:case 29:goto a1
case 30:goto a2
}
*_i32(a,uint32(c))=186
d:B=1
i:h=B
b:cO= *_i32(a,uint32(f)+36)
if cO&-2==184{e=e+base.I32_wrap_i64(h)
goto aC
}
if cO!=16{goto u
}
N= *_i32(a,uint32(l0)+404)
if N!=0{goto a3
}
a4: *_i32(a,uint32(f)+24)=9116851
*_i32(a,uint32(f)+20)=162738
*_i32(a,uint32(f)+16)=8900726
cP=21
Fn22847(m,cP,9158234,f+16)
a=m.M
fm=m.ExcPending
if fm!=0{goto e
}
cQ=21
*_i32(a,uint32(l0)+64)=cQ
Fn22921(m,l0,cQ)
a=m.M
fn=m.ExcPending
if fn!=0{goto e
}
*_i32(a,uint32(f)+8)=9116851
*_i32(a,uint32(f)+4)=162740
*_i32(a,uint32(f))=8900726
Fn22847(m,21,9158234,f)
a=m.M
fo=m.ExcPending
if fo!=0{goto e
}
ae=cP
o:m.G0=f+320
return ae
j:ez=int32(*_u8(a,uint32(G&255)+uint32(_consts[98])))
if ez&70==0{y=r
goto h
}
*_i32(a,uint32(b))=186
aP=base.I32_wrap_i64(r)+d+1
dq=r
a5:dr=dq+1
eA=int32(*_u8(a,uint32(aP)))
eB=int32(*_u8(a,uint32(eA)+uint32(_consts[98])))
if eB&70!=0{aP=aP+1
dq=dr
goto a5
}
y=dr
goto h
p:U=0
ak=af
V=bS
D=bR
a6:if uint32((V-58)&255)<=245{goto a7
}
b8=D
a8:ex=int32(*_u8(a,uint32(U+(d+1))))
U=U+1
ak=ak+1
V=ex
D=b8
goto a6
f:aG=d+base.I32_wrap_i64(q)
dn=q-1
a9:do=dn+1
ev=int32(*_u8(a,uint32(aG)))
ew=int32(*_u8(a,uint32(ev)+uint32(_consts[98])))
if ew&70!=0{aG=aG+1
dn=do
goto a9
}
*_i32(a,uint32(b))=60
g=do
goto a
w: *_i32(a,uint32(b))=110
goto c
aA: *_i32(a,uint32(b))=186
g=0
goto a
aB:et=int32(*_u8(a,uint32(d)+1))
if et!=187{q=P
goto f
}
eu=int32(*_u8(a,uint32(d)+2))
if eu!=191{q=P
goto f
}
*_i32(a,uint32(b))=184
g=3
goto a
ac:er=int32(*_u8(a,uint32(d)+1))
if er!=39{q=P
goto f
}
*_i32(a,uint32(b))=155
b4=d+1
dj=1
ba:aj=dj+1
aD=b4+1
b5=int32(*_u8(a,uint32(aD)))
es=int32(*_u8(a,uint32(b5)+uint32(_consts[98])))
if es&8!=0{b4=aD
dj=aj
goto ba
}
if b5==39{goto bb
}
bc: *_i32(a,uint32(b))=186
aE=aD
br=aj
bd:aF=int32(*_u8(a,uint32(aE)))
if aF==0{goto x
}
if aF==39{goto x
}
aE=aE+1
br=br+1
goto bd
ad:eg=int32(*_u8(a,uint32(d)+1))
eh=int32(*_u8(a,uint32(eg)+uint32(_consts[97])))
if 2<uint32(eh){q=P
goto f
}
az=d+2
dg=1
be:l=dg+1
bY=int32(*_u8(a,uint32(az)))
ei=int32(*_u8(a,uint32(bY)+uint32(_consts[97])))
if uint32(ei)<3{az=az+1
dg=l
goto be
}
ej=int32(*_u8(a,uint32(bY)+uint32(_consts[98])))
if ej&70!=0{goto bf
}
*_i32(a,uint32(b))=60
ek=int32(*_u8(a,uint32(d+base.I32_wrap_i64(l)-1)))
ge=int64(*_u8(a,uint32(ek)+uint32(_consts[99])))
bZ=int32(*_u8(a,uint32(d)))
gf=int64(*_u8(a,uint32(bZ)+uint32(_consts[99])))
gg=base.I64_rem_s(l^(ge*3^gf<<2),int64(127))
b0=int32(*_u8(a,uint32(base.I32_wrap_i64(gg))+uint32(_consts[100])))
if b0!=0{goto bg
}
y:g=l
goto a
ae: *_i32(a,uint32(b))=157
bU=int32(*_u8(a,uint32(d)+1))
if bU==0{goto bh
}
bV=bU
p=1
w=af
bi:ax=bV&255
ed=int32(*_u8(a,uint32(ax)+uint32(_consts[98])))
if ed&70!=0{goto bj
}
if ax!=40{goto z
}
if w<=0{goto z
}
ay=d+base.I32_wrap_i64(p)+1
bn=p+1
bk:S=int32(*_u8(a,uint32(ay)))
if S==0{goto bl
}
dc=bn+1
if S!=41{goto bm
}
bn:if S==41{y=dc
goto h
}
bl: *_i32(a,uint32(b))=186
g=bn
goto a
af: *_i32(a,uint32(b))=157
aw=d+1
da=af
bo:db=da+1
ec=int32(*_u8(a,uint32(aw)))
if 246<=uint32((ec-58)&255){aw=aw+1
da=db
goto bo
}
y=db
goto h
bp:av=d+1
bm=1
bq:bT=int32(*_u8(a,uint32(av)))
if bT==0{goto br
}
c9=bm+1
if bT!=93{av=av+1
bm=c9
goto bq
}
*_i32(a,uint32(b))=60
g=c9
goto a
t:bR=156
*_i32(a,uint32(b))=bR
bS=int32(*_u8(a,uint32(d)))
if bS!=48{goto p
}
d8=int32(*_u8(a,uint32(d)+1))
if d8|32!=120{goto p
}
d9=int32(*_u8(a,uint32(d)+2))
ea=int32(*_u8(a,uint32(d9)+uint32(_consts[98])))
if ea&8==0{goto p
}
at=d+3
bl=3
bs:au=int32(*_u8(a,uint32(at)))
eb=int32(*_u8(a,uint32(au)+uint32(_consts[98])))
if eb&8==0{goto bt
}
bu:at=at+1
bl=bl+1
goto bs
az:d7=int32(*_u8(a,uint32(d)+1))
if 245<uint32((d7-58)&255){goto t
}
*_i32(a,uint32(b))=142
goto c
bv:if C==39{goto bw
}
*_i32(a,uint32(b))=60
g=ah
goto a
A: *_i32(a,uint32(b))=186
g=c8
goto a
bx:bj=1
bP=bK
by:if C==bP&255{goto bz
}
c7=bj
bA:bk=c7+1
bQ=int32(*_u8(a,uint32(d+base.I32_wrap_i64(bk))))
if bQ!=0{bj=bk
bP=bQ
goto by
}
c8=bk
goto A
ay: *_i32(a,uint32(b))=115
goto c
ax: *_i32(a,uint32(b))=103
goto c
aw: *_i32(a,uint32(b))=25
goto c
aj:d5=int32(*_u8(a,uint32(d)+1))
if d5!=124{goto bB
}
*_i32(a,uint32(b))=112
g=2
goto a
ao:d4=int32(*_u8(a,uint32(d)+1))
if d4!=61{goto bC
}
*_i32(a,uint32(b))=53
g=2
goto a
am:d3=int32(*_u8(a,uint32(d)+1))
switch d3-61{case 0:goto bD
case 1:goto bE
default:}
*_i32(a,uint32(b))=55
goto c
al:d2=int32(*_u8(a,uint32(d)+1))
switch d2-60{case 0:goto bF
case 1:goto bG
case 2:goto bH
default:}
*_i32(a,uint32(b))=57
goto c
an: *_i32(a,uint32(b))=54
d1=int32(*_u8(a,uint32(d)+1))
if d1==61{goto bI
}
c6=1
bJ:g=c6
goto a
av: *_i32(a,uint32(b))=111
goto c
ap:dZ=int32(*_u8(a,uint32(d)+1))
if dZ!=42{goto w
}
bM=int32(*_u8(a,uint32(d)+2))
if bM==0{goto w
}
R=d+3
ag=3
bN=bM
bK:if bN&255==42{goto bL
}
bM:bO=int32(*_u8(a,uint32(R)))
if bO==0{c5=ag
goto B
}
R=R+1
ag=ag+1
bN=bO
goto bK
au: *_i32(a,uint32(b))=109
goto c
at: *_i32(a,uint32(b))=107
goto c
as: *_i32(a,uint32(b))=1
goto c
ar: *_i32(a,uint32(b))=23
goto c
aq: *_i32(a,uint32(b))=22
goto c
ak:dW=int32(*_u8(a,uint32(d)+1))
switch dW-45{case 0:goto bN
default:case 17:goto bO
}
*_i32(a,uint32(b))=108
goto c
ag:ar=d+1
c2=af
bP:c3=c2+1
dU=int32(*_u8(a,uint32(ar)))
bL=1
dV=int32(*_u8(a,uint32(dU)+uint32(_consts[98])))
if dV&bL!=0{ar=ar+bL
c2=c3
goto bP
}
*_i32(a,uint32(b))=184
g=c3
goto a
ah:bK=int32(*_u8(a,uint32(d)+1))
if bK!=0{goto bx
}
c8=1
goto A
ai:if C!=93{goto bp
}
*_i32(a,uint32(b))=60
g=1
goto a
bO: *_i32(a,uint32(b))=113
dY=int32(*_u8(a,uint32(d)+2))
if dY==62{goto bQ
}
c4=2
bR:g=c4
goto a
bN:as=d+2
bi=2
bS:dX=int32(*_u8(a,uint32(as)))
switch dX{case 0,10:goto bT
default:}
as=as+1
bi=bi+1
goto bS
bT: *_i32(a,uint32(b))=185
g=bi
goto a
bQ:c4=3
goto bR
B: *_i32(a,uint32(b))=185
g=c5
goto a
bU:c5=ag+1
goto B
bL:d0=int32(*_u8(a,uint32(R)))
if d0==47{goto bU
}
goto bM
bI:c6=2
goto bJ
bF: *_i32(a,uint32(b))=105
g=2
goto a
bH: *_i32(a,uint32(b))=53
g=2
goto a
bG: *_i32(a,uint32(b))=56
g=2
goto a
bE: *_i32(a,uint32(b))=106
g=2
goto a
bD: *_i32(a,uint32(b))=58
g=2
goto a
bC: *_i32(a,uint32(b))=186
goto c
bB: *_i32(a,uint32(b))=104
goto c
bz:ah=bj+1
d6=int32(*_u8(a,uint32(d+base.I32_wrap_i64(ah))))
if d6!=C{goto bv
}
c7=ah
goto bA
bw: *_i32(a,uint32(b))=118
g=ah
goto a
bt:if au!=95{r=bl
G=au
goto j
}
*_i32(a,uint32(b))=183
goto bu
br: *_i32(a,uint32(b))=186
g=bm
goto a
C: *_i32(a,uint32(b))=186
g=df
goto a
bh:df=1
goto C
bV:if bq!=0{y=ai
goto h
}
df=ai
goto C
q:goto bV
D:bp=de+1
bX=int32(*_u8(a,uint32(d+base.I32_wrap_i64(bp))))
if bX!=0{bV=bX
p=bp
w=bo
goto bi
}
ai=bp
bq=bo
goto q
bj:de=p
bo=w+1
goto D
z:if ax!=58{ai=p
bq=w
goto q
}
dd=p+1
ef=int32(*_u8(a,uint32(d+base.I32_wrap_i64(dd))))
if ef!=58{ai=p
bq=w
goto q
}
de=dd
bo=w
goto D
bm:bW=1
ee=int32(*_u8(a,uint32(S)+uint32(_consts[98])))
if ee&bW==0{ay=ay+bW
bn=dc
goto bk
}
goto bn
bf:q=l+1
goto f
E:eq=int32(*_u8(a,uint32(T)+uint32(_consts[101])))
*_i32(a,uint32(b))=eq
goto y
bg:b1=b0
bW:T=b1&255
gh=int64(*_u8(a,uint32(T)+uint32(_consts[102])))
if l!=gh{goto m
}
aA=int32(*_u16(a,uint32(T<<1)+uint32(_consts[103])))
el=int32(*_u8(a,uint32(aA)+uint32(_consts[104])))
if bZ&223!=el{goto m
}
em=int32(*_u8(a,uint32(aA)+uint32(_consts[105])))
en=int32(*_u8(a,uint32(d)+1))
if em!=en&223{goto m
}
if l<3{goto E
}
dh=l-2
aB=d+2
aC=aA+24560834
bX:eo=int32(*_u8(a,uint32(aC)))
ep=int32(*_u8(a,uint32(aB)))
if eo!=ep&223{goto m
}
b2=1
di=dh-1
if di!=0{dh=di
aB=aB+b2
aC=aC+b2
goto bX
}
goto E
m:b3=int32(*_u8(a,uint32(T)+uint32(_consts[106])))
if b3!=0{b1=b3
goto bW
}
goto y
F:g=dm+dl
goto a
bb:dk=1
if aj&dk==0{dl=aj
dm=dk
goto F
}
goto bc
bY:dl=br
dm=base.I64_extend_i32_u(base.B2i32(aF!=0))
goto F
x:goto bY
G:if(F|32)&255!=101{r=x
G=F
goto j
}
ce=d+cc
cf=int32(*_u8(a,uint32(ce+1)))
if uint32((cf-58)&255)<=245{goto bZ
}
b0:if cd==156{goto b1
}
b2:aN=base.I32_wrap_i64(x)+d+2
bv=x+2
b3:aO=int32(*_u8(a,uint32(aN)))
if uint32((aO-58)&255)<=245{goto b4
}
b5:aN=aN+1
bv=bv+1
goto b3
H:E=b9
bt=ak
aJ=154
aK=D
aH=E
bs=bt
aI=aJ
ca=aK
I:if aH==0{goto b6
}
aL=base.I32_wrap_i64(bs)
dp=bs
b7:cb=aL+1
bu=dp+1
aM=int32(*_u8(a,uint32(aL+(d+1))))
if 245<uint32((aM-58)&255){aL=cb
dp=bu
goto b7
}
if aM&255!=95{cc=cb
x=bu
F=aM
cd=ca
goto G
}
E=0
bt=bu
aJ=183
aH=E
bs=bt
aI=aJ
goto I
b8:b9=1
goto H
a7:b6=V&255
if b6==95{b7=183
*_i32(a,uint32(b))=b7
b8=b7
goto a8
}
if b6!=46{cc=U
x=ak
F=V
cd=D
goto G
}
if D!=156{goto b8
}
b9=0
goto H
b6: *_i32(a,uint32(b))=aI
E=1
aK=aI
aH=E
ca=aK
goto I
bZ:switch cf-43{case 0,2:default:r=x
G=F
goto j
}
ey=int32(*_u8(a,uint32(ce+2)))
if uint32((ey-58)&255)<246{r=x
G=F
goto j
}
goto b0
b1: *_i32(a,uint32(b))=154
goto b2
b4:if aO&255==95{*_i32(a,uint32(b))=183
goto b5
}
r=bv
G=aO
goto j
u:c1=1
Fn22926(m,l0,c1,8644740,0)
a=m.M
gd=m.ExcPending
if gd!=0{goto e
}
ae=c1
goto o
k:fi=int32(*_u8(a,uint32(L&255)+uint32(_consts[98])))
if fi&70==0{B=u
goto i
}
*_i32(a,uint32(c))=186
be=base.I32_wrap_i64(u)+e+1
dQ=u
b9:dR=dQ+1
fj=int32(*_u8(a,uint32(be)))
fk=int32(*_u8(a,uint32(fj)+uint32(_consts[98])))
if fk&70!=0{be=be+1
dQ=dR
goto b9
}
B=dR
goto i
r:Z=0
aq=al
aa=cq
I=cp
ca:if uint32((aa-58)&255)<=245{goto cb
}
cG=I
cc:fg=int32(*_u8(a,uint32(Z+(e+1))))
Z=Z+1
aq=aq+1
aa=fg
I=cG
goto ca
g:a5=e+base.I32_wrap_i64(t)
dN=t-1
cd:dO=dN+1
fe=int32(*_u8(a,uint32(a5)))
ff=int32(*_u8(a,uint32(fe)+uint32(_consts[98])))
if ff&70!=0{a5=a5+1
dN=dO
goto cd
}
*_i32(a,uint32(c))=60
h=dO
goto b
J: *_i32(a,uint32(c))=110
goto d
a1: *_i32(a,uint32(c))=186
h=0
goto b
a2:fc=int32(*_u8(a,uint32(e)+1))
if fc!=187{t=Q
goto g
}
fd=int32(*_u8(a,uint32(e)+2))
if fd!=191{t=Q
goto g
}
*_i32(a,uint32(c))=184
h=3
goto b
aD:fa=int32(*_u8(a,uint32(e)+1))
if fa!=39{t=Q
goto g
}
*_i32(a,uint32(c))=155
cC=e+1
dJ=1
ce:ap=dJ+1
a2=cC+1
cD=int32(*_u8(a,uint32(a2)))
fb=int32(*_u8(a,uint32(cD)+uint32(_consts[98])))
if fb&8!=0{cC=a2
dJ=ap
goto ce
}
if cD==39{goto cf
}
cg: *_i32(a,uint32(c))=186
a3=a2
bF=ap
ch:a4=int32(*_u8(a,uint32(a3)))
if a4==0{goto K
}
if a4==39{goto K
}
a3=a3+1
bF=bF+1
goto ch
aE:eZ=int32(*_u8(a,uint32(e)+1))
e0=int32(*_u8(a,uint32(eZ)+uint32(_consts[97])))
if 2<uint32(e0){t=Q
goto g
}
aY=e+2
dG=1
ci:n=dG+1
cw=int32(*_u8(a,uint32(aY)))
e1=int32(*_u8(a,uint32(cw)+uint32(_consts[97])))
if uint32(e1)<3{aY=aY+1
dG=n
goto ci
}
e2=int32(*_u8(a,uint32(cw)+uint32(_consts[98])))
if e2&70!=0{goto cj
}
*_i32(a,uint32(c))=60
e3=int32(*_u8(a,uint32(e+base.I32_wrap_i64(n)-1)))
gi=int64(*_u8(a,uint32(e3)+uint32(_consts[99])))
cx=int32(*_u8(a,uint32(e)))
gj=int64(*_u8(a,uint32(cx)+uint32(_consts[99])))
gk=base.I64_rem_s(n^(gi*3^gj<<2),int64(127))
cy=int32(*_u8(a,uint32(base.I32_wrap_i64(gk))+uint32(_consts[100])))
if cy!=0{goto ck
}
L:h=n
goto b
aF: *_i32(a,uint32(c))=157
cs=int32(*_u8(a,uint32(e)+1))
if cs==0{goto cl
}
ct=cs
s=1
z=al
cm:aW=ct&255
eW=int32(*_u8(a,uint32(aW)+uint32(_consts[98])))
if eW&70!=0{goto cn
}
if aW!=40{goto M
}
if z<=0{goto M
}
aX=e+base.I32_wrap_i64(s)+1
bB=s+1
co:X=int32(*_u8(a,uint32(aX)))
if X==0{goto cp
}
dC=bB+1
if X!=41{goto cq
}
cr:if X==41{B=dC
goto i
}
cp: *_i32(a,uint32(c))=186
h=bB
goto b
aG: *_i32(a,uint32(c))=157
aV=e+1
dA=al
cs:dB=dA+1
eV=int32(*_u8(a,uint32(aV)))
if 246<=uint32((eV-58)&255){aV=aV+1
dA=dB
goto cs
}
B=dB
goto i
ct:aU=e+1
bA=1
cu:cr=int32(*_u8(a,uint32(aU)))
if cr==0{goto cv
}
dz=bA+1
if cr!=93{aU=aU+1
bA=dz
goto cu
}
*_i32(a,uint32(c))=60
h=dz
goto b
v:cp=156
*_i32(a,uint32(c))=cp
cq=int32(*_u8(a,uint32(e)))
if cq!=48{goto r
}
eR=int32(*_u8(a,uint32(e)+1))
if eR|32!=120{goto r
}
eS=int32(*_u8(a,uint32(e)+2))
eT=int32(*_u8(a,uint32(eS)+uint32(_consts[98])))
if eT&8==0{goto r
}
aS=e+3
bz=3
cw:aT=int32(*_u8(a,uint32(aS)))
eU=int32(*_u8(a,uint32(aT)+uint32(_consts[98])))
if eU&8==0{goto cx
}
cy:aS=aS+1
bz=bz+1
goto cw
a0:eQ=int32(*_u8(a,uint32(e)+1))
if 245<uint32((eQ-58)&255){goto v
}
*_i32(a,uint32(c))=142
goto d
cz:if H==39{goto cA
}
*_i32(a,uint32(c))=60
h=an
goto b
N: *_i32(a,uint32(c))=186
h=dy
goto b
cB:bx=1
cn=ci
cC:if H==cn&255{goto cD
}
dx=bx
cE:by=dx+1
co=int32(*_u8(a,uint32(e+base.I32_wrap_i64(by))))
if co!=0{bx=by
cn=co
goto cC
}
dy=by
goto N
aZ: *_i32(a,uint32(c))=115
goto d
aY: *_i32(a,uint32(c))=103
goto d
aX: *_i32(a,uint32(c))=25
goto d
aK:eO=int32(*_u8(a,uint32(e)+1))
if eO!=124{goto cF
}
*_i32(a,uint32(c))=112
h=2
goto b
aP:eN=int32(*_u8(a,uint32(e)+1))
if eN!=61{goto cG
}
*_i32(a,uint32(c))=53
h=2
goto b
aN:eM=int32(*_u8(a,uint32(e)+1))
switch eM-61{case 0:goto cH
case 1:goto cI
default:}
*_i32(a,uint32(c))=55
goto d
aM:eL=int32(*_u8(a,uint32(e)+1))
switch eL-60{case 0:goto cJ
case 1:goto cK
case 2:goto cL
default:}
*_i32(a,uint32(c))=57
goto d
aO: *_i32(a,uint32(c))=54
eK=int32(*_u8(a,uint32(e)+1))
if eK==61{goto cM
}
dw=1
cN:h=dw
goto b
aW: *_i32(a,uint32(c))=111
goto d
aQ:eI=int32(*_u8(a,uint32(e)+1))
if eI!=42{goto J
}
ck=int32(*_u8(a,uint32(e)+2))
if ck==0{goto J
}
W=e+3
am=3
cl=ck
cO:if cl&255==42{goto cP
}
cQ:cm=int32(*_u8(a,uint32(W)))
if cm==0{dv=am
goto O
}
W=W+1
am=am+1
cl=cm
goto cO
aV: *_i32(a,uint32(c))=109
goto d
aU: *_i32(a,uint32(c))=107
goto d
aT: *_i32(a,uint32(c))=1
goto d
aS: *_i32(a,uint32(c))=23
goto d
aR: *_i32(a,uint32(c))=22
goto d
aL:eF=int32(*_u8(a,uint32(e)+1))
switch eF-45{case 0:goto cR
default:case 17:goto cS
}
*_i32(a,uint32(c))=108
goto d
aH:aQ=e+1
ds=al
cT:dt=ds+1
eD=int32(*_u8(a,uint32(aQ)))
cj=1
eE=int32(*_u8(a,uint32(eD)+uint32(_consts[98])))
if eE&cj!=0{aQ=aQ+cj
ds=dt
goto cT
}
*_i32(a,uint32(c))=184
h=dt
goto b
aI:ci=int32(*_u8(a,uint32(e)+1))
if ci!=0{goto cB
}
dy=1
goto N
aJ:if H!=93{goto ct
}
*_i32(a,uint32(c))=60
h=1
goto b
cS: *_i32(a,uint32(c))=113
eH=int32(*_u8(a,uint32(e)+2))
if eH==62{goto cU
}
du=2
cV:h=du
goto b
cR:aR=e+2
bw=2
cW:eG=int32(*_u8(a,uint32(aR)))
switch eG{case 0,10:goto cX
default:}
aR=aR+1
bw=bw+1
goto cW
cX: *_i32(a,uint32(c))=185
h=bw
goto b
cU:du=3
goto cV
O: *_i32(a,uint32(c))=185
h=dv
goto b
cY:dv=am+1
goto O
cP:eJ=int32(*_u8(a,uint32(W)))
if eJ==47{goto cY
}
goto cQ
cM:dw=2
goto cN
cJ: *_i32(a,uint32(c))=105
h=2
goto b
cL: *_i32(a,uint32(c))=53
h=2
goto b
cK: *_i32(a,uint32(c))=56
h=2
goto b
cI: *_i32(a,uint32(c))=106
h=2
goto b
cH: *_i32(a,uint32(c))=58
h=2
goto b
cG: *_i32(a,uint32(c))=186
goto d
cF: *_i32(a,uint32(c))=104
goto d
cD:an=bx+1
eP=int32(*_u8(a,uint32(e+base.I32_wrap_i64(an))))
if eP!=H{goto cz
}
dx=an
goto cE
cA: *_i32(a,uint32(c))=118
h=an
goto b
cx:if aT!=95{u=bz
L=aT
goto k
}
*_i32(a,uint32(c))=183
goto cy
cv: *_i32(a,uint32(c))=186
h=bA
goto b
P: *_i32(a,uint32(c))=186
h=dF
goto b
cl:dF=1
goto P
cZ:if bE!=0{B=ao
goto i
}
dF=ao
goto P
s:goto cZ
Q:bD=dE+1
cv=int32(*_u8(a,uint32(e+base.I32_wrap_i64(bD))))
if cv!=0{ct=cv
s=bD
z=bC
goto cm
}
ao=bD
bE=bC
goto s
cn:dE=s
bC=z+1
goto Q
M:if aW!=58{ao=s
bE=z
goto s
}
dD=s+1
eY=int32(*_u8(a,uint32(e+base.I32_wrap_i64(dD))))
if eY!=58{ao=s
bE=z
goto s
}
dE=dD
bC=z
goto Q
cq:cu=1
eX=int32(*_u8(a,uint32(X)+uint32(_consts[98])))
if eX&cu==0{aX=aX+cu
bB=dC
goto co
}
goto cr
cj:t=n+1
goto g
R:e9=int32(*_u8(a,uint32(Y)+uint32(_consts[101])))
*_i32(a,uint32(c))=e9
goto L
ck:cz=cy
c0:Y=cz&255
gl=int64(*_u8(a,uint32(Y)+uint32(_consts[102])))
if n!=gl{goto n
}
aZ=int32(*_u16(a,uint32(Y<<1)+uint32(_consts[103])))
e4=int32(*_u8(a,uint32(aZ)+uint32(_consts[104])))
if cx&223!=e4{goto n
}
e5=int32(*_u8(a,uint32(aZ)+uint32(_consts[105])))
e6=int32(*_u8(a,uint32(e)+1))
if e5!=e6&223{goto n
}
if n<3{goto R
}
dH=n-2
a0=e+2
a1=aZ+24560834
c1:e7=int32(*_u8(a,uint32(a1)))
e8=int32(*_u8(a,uint32(a0)))
if e7!=e8&223{goto n
}
cA=1
dI=dH-1
if dI!=0{dH=dI
a0=a0+cA
a1=a1+cA
goto c1
}
goto R
n:cB=int32(*_u8(a,uint32(Y)+uint32(_consts[106])))
if cB!=0{cz=cB
goto c0
}
goto L
S:h=dM+dL
goto b
cf:dK=1
if ap&dK==0{dL=ap
dM=dK
goto S
}
goto cg
c2:dL=bF
dM=base.I64_extend_i32_u(base.B2i32(a4!=0))
goto S
K:goto c2
T:if(K|32)&255!=101{u=A
L=K
goto k
}
cM=e+cK
cN=int32(*_u8(a,uint32(cM+1)))
if uint32((cN-58)&255)<=245{goto c3
}
c4:if cL==156{goto c5
}
c6:bc=base.I32_wrap_i64(A)+e+2
bJ=A+2
c7:bd=int32(*_u8(a,uint32(bc)))
if uint32((bd-58)&255)<=245{goto c8
}
c9:bc=bc+1
bJ=bJ+1
goto c7
U:J=cH
bH=aq
a8=154
a9=I
a6=J
bG=bH
a7=a8
cI=a9
V:if a6==0{goto da
}
ba=base.I32_wrap_i64(bG)
dP=bG
db:cJ=ba+1
bI=dP+1
bb=int32(*_u8(a,uint32(ba+(e+1))))
if 245<uint32((bb-58)&255){ba=cJ
dP=bI
goto db
}
if bb&255!=95{cK=cJ
A=bI
K=bb
cL=cI
goto T
}
J=0
bH=bI
a8=183
a6=J
bG=bH
a7=a8
goto V
dc:cH=1
goto U
cb:cE=aa&255
if cE==95{cF=183
*_i32(a,uint32(c))=cF
cG=cF
goto cc
}
if cE!=46{cK=Z
A=aq
K=aa
cL=I
goto T
}
if I!=156{goto dc
}
cH=0
goto U
da: *_i32(a,uint32(c))=a7
J=1
a9=a7
a6=J
cI=a9
goto V
c3:switch cN-43{case 0,2:default:u=A
L=K
goto k
}
fh=int32(*_u8(a,uint32(cM+2)))
if uint32((fh-58)&255)<246{u=A
L=K
goto k
}
goto c4
c5: *_i32(a,uint32(c))=154
goto c6
c8:if bd&255==95{*_i32(a,uint32(c))=183
goto c9
}
u=bJ
L=bd
goto k
dd:k= *_i32(a,uint32(N)+4)
cR=0
base.MemoryFill(m,f+40,cR,int32(132))
base.MemoryFill(m,f+244,cR,int32(76))
*_i32(a,uint32(f)+36)=l0
fp= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(f)+204)=fp
*_i32(a,uint32(l0)+268)=f+36
fq=int32(*_u8(a,uint32(l0)+87))
if fq!=0{goto de
}
cS=1
df:ft=int32(*_u8(a,uint32(l0)+181))
fu=0
*_u8(a,uint32(l0)+181)=uint8(fu)
*_u16(a,uint32(f)+63)=uint16(cS)
cT=1
*_u8(a,uint32(f)+256)=uint8(cT)
*_u16(a,uint32(f)+52)=uint16(cT)
fv=Fn23076(m,f+36,l1)
a=m.M
fw=m.ExcPending
if fw!=0{goto e
}
if fv==0{goto dg
}
cX= *_i32(a,uint32(f)+40)
*_i32(a,uint32(f)+32)=cX
v=1
if cX!=0{goto dh
}
cY=0
di:Fn22926(m,l0,v,cY,f+32)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto e
}
i= *_i32(a,uint32(f)+40)
if i==0{o=v
goto l
}
fK= *_i32(a,uint32(l0)+356)
if uint32(fK)<=uint32(i){goto W
}
fL= *_i32(a,uint32(l0)+348)
if uint32(fL)<=uint32(i){goto dj
}
fN= *_i32(a,uint32(l0)+352)
if uint32(i)<uint32(fN){goto W
}
fO= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(i))=fO
*_i32(a,uint32(l0)+336)=i
o=v
l:f1=0
*_u8(a,uint32(f)+256)=uint8(f1)
ac= *_i32(a,uint32(f)+44)
if ac!=0{goto dk
}
dl:ad= *_i32(a,uint32(f)+284)
if ad==0{goto X
}
f6= *_i32(a,uint32(l0)+528)
if f6==0{goto dm
}
dn:Fn22849(m,l0,ad)
a=m.M
f8=m.ExcPending
if f8!=0{goto e
}
X:Fn22932(m,f+36)
a=m.M
f9=m.ExcPending
if f9!=0{goto e
}
*_u8(a,uint32(l0)+181)=uint8(ft)
if o==0{goto do
}
Y:gb=Fn22912(m,l0,o)
a=m.M
gc=m.ExcPending
if gc!=0{goto e
}
ae=gb
goto o
a3:fl= *_i32(a,uint32(N)+12)
if fl==0{goto dd
}
goto a4
e:return 0
de:Fn22913(m,f+36,8402340,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto e
}
fs=int32(*_u16(a,uint32(f)+63))
cS=fs|1
goto df
dg:fx= *_i32(a,uint32(k)+4)
if fx!=0{bh=0
goto Z
}
j= *_i32(a,uint32(f)+284)
fy= *_i32(a,uint32(j)+4)
*_i32(a,uint32(k)+4)=fy
cU= *_i32(a,uint32(j)+52)
if cU!=0{goto dp
}
dq:cV=int32(*_u16(a,uint32(j)+34))
*_u16(a,uint32(k)+34)=uint16(cV)
*_u16(a,uint32(k)+36)=uint16(cV)
fA= *_i32(a,uint32(k)+28)
fB= *_i32(a,uint32(j)+28)
*_i32(a,uint32(k)+28)=fA|fB&640
O=0
*_i32(a,uint32(j)+4)=O
*_u16(a,uint32(j)+34)=uint16(O)
fC=int32(*_u8(a,uint32(j)+28))
if fC&128==O{ab=O
goto aa
}
fD= *_i32(a,uint32(N))
fE= *_i32(a,uint32(fD)+4)
fF= *_i32(a,uint32(fE))
fG= *_i32(a,uint32(fF)+52)
if fG==0{ab=O
goto aa
}
cW=j+8
dr:bf= *_i32(a,uint32(cW))
fH=int32(*_u16(a,uint32(bf)+55))
if fH&3!=2{cW=bf+20
goto dr
}
fI=int32(*_u16(a,uint32(bf)+50))
ab=base.B2i32(fI!=1)
aa:bg= *_i32(a,uint32(j)+8)
if bg==0{bh=ab
goto Z
}
*_i32(a,uint32(k)+8)=bg
*_i32(a,uint32(bg)+12)=k
*_i32(a,uint32(j)+8)=0
bh=ab
Z: *_i32(a,uint32(N)+12)=1
o=bh
goto l
dp:Fn23061(m,l0,cU)
a=m.M
fz=m.ExcPending
if fz!=0{goto e
}
goto dq
dh:cY=8635152
goto di
W:fP= *_i32(a,uint32(l0)+528)
if fP!=0{goto ds
}
fR= *(*int32)(unsafe.Add(a,_consts[107]))
if fR!=0{goto dt
}
du:fZ= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[fZ].(func(*base.Module,int32))(m,i)
a=m.M
f0=m.ExcPending
if f0!=0{goto e
}
o=v
goto l
dj:fM= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(i))=fM
*_i32(a,uint32(l0)+344)=i
o=v
goto l
ds:Fn22852(m,l0,i)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto e
}
o=v
goto l
dt:fS= *(*int32)(unsafe.Add(a,_consts[109]))
fT=m.T0[fS].(func(*base.Module,int32)int32)(m,i)
a=m.M
fU=m.ExcPending
if fU!=0{goto e
}
fV=28166848
fW= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=fW-fT
fX=28166884
fY= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=fY-1
goto du
dk:f2=int32(*_u8(a,uint32(ac)+151))
if f2!=0{goto dv
}
dw:Fn22850(m,ac)
a=m.M
f5=m.ExcPending
if f5!=0{goto e
}
goto dl
dv:f3=Fn22911(m,ac)
a=m.M
f4=m.ExcPending
if f4!=0{goto e
}
goto dw
dm:f7= *_i32(a,uint32(ad)+24)
cZ=f7-1
*_i32(a,uint32(ad)+24)=cZ
if cZ!=0{goto X
}
goto dn
do:c0=0
ga=int32(*_u8(a,uint32(l0)+87))
if ga==c0{ae=c0
goto o
}
goto Y
goto Y
}
func Fn23409(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,y,g,W,z,A,X,n,Y,Z,aa,ab,B,ac,ad,ae int32
var h,af,ag,ah,ai,aj,o,ak,al,am,p,an,ao,ap,aq,q int32
var d,i,C,e,ar,D,E,as,at,au,av,F,aw,ax,ay,j int32
var az,aA,aB,aC,aD,r,aE,aF,aG,s,aH,aI,aJ,aK,t,b int32
var aL,aM,aN,G,aO,aP,f,aQ,u,aR,H,k,aS,I,J,c int32
var K,aT,aU,aV,v,w,aW,l int32
var L,N,O,P,x,Q,R,S,T,U,aX int64
_,_=al,aF
V= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(V)+228)
if y==0{goto h
}
g=y
k:W= *_i32(a,uint32(g)+4)
if W!= -429938{goto l
}
A= *_i32(a,uint32(g)+8)
if A!=0{c=A
goto i
}
h:X= *_i32(a,uint32(l0))
n= *_i32(a,uint32(X)+20)
if n!=0{goto m
}
aa= *(*int32)(unsafe.Add(a,_consts[107]))
if aa!=0{goto n
}
ao= *(*int32)(unsafe.Add(a,_consts[112]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,24)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
q=ap
o:if q!=0{d=q
goto c
}
return 7
b:return l
i:K= *_i32(a,uint32(c)+4)
if 4<=K{goto p
}
v=K
q:w=1
*_u16(a,uint32(l1)+38)=uint16(w)
*_i32(a,uint32(c)+4)=v+w
aW= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=aW+w
*_i32(a,uint32(c+v<<2+8))=l1
l=0
goto b
l:z= *_i32(a,uint32(g)+16)
if z!=0{g=z
goto k
}
goto h
c:x=0
*_i64(a,uint32(d))=x
*_i64(a,uint32(d)+16)=x
*_i64(a,uint32(d)+8)=x
*_i32(a,uint32(d))=n
i= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(i)+228)
if C!=0{goto r
}
s:E= *_i32(a,uint32(i))
if E!=0{goto t
}
au= *(*int32)(unsafe.Add(a,_consts[107]))
if au!=0{goto u
}
aI= *(*int32)(unsafe.Add(a,_consts[112]))
aJ=m.T0[aI].(func(*base.Module,int32)int32)(m,20)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
t=aJ
v:if t==0{goto d
}
b=t
j: *_i32(a,uint32(b)+16)=0
U=0
*_i64(a,uint32(b)+8)=U
*_i64(a,uint32(b))=U
aL= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+4)= -429938
*_i32(a,uint32(b))=aL
aM= *_i32(a,uint32(i)+228)
*_i32(a,uint32(i)+228)=b
*_i32(a,uint32(b)+16)=aM
aN= *_i32(a,uint32(l0)+20)
if aN!=0{f=b
goto e
}
*_i32(a,uint32(l0)+20)= -1
f=b
e: *_i32(a,uint32(f)+12)=15619
*_i32(a,uint32(f)+8)=d
w:u=7
aR= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(aR)+228)
if H==0{l=u
goto b
}
k=H
x:aS= *_i32(a,uint32(k)+4)
if aS!= -429938{goto y
}
J= *_i32(a,uint32(k)+8)
if J==0{l=u
goto b
}
c=J
goto i
m:Y=Fn22872(m,n,24)
a=m.M
Z=m.ExcPending
if Z==0{q=Y
goto o
}
a:return 0
n:ab= *(*int32)(unsafe.Add(a,_consts[113]))
B=m.T0[ab].(func(*base.Module,int32)int32)(m,24)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[114]))
if uint32(ad)<=23{goto z
}
A:L= *(*int64)(unsafe.Add(a,_consts[115]))
if L<=0{goto f
}
N=base.I64_extend_i32_s(B)
O=int64(*(*uint32)(unsafe.Add(a,_consts[110])))
if L-N<=O{goto B
}
*(*int32)(unsafe.Add(a,_consts[116]))=0
f:ae= *(*int32)(unsafe.Add(a,_consts[112]))
h=m.T0[ae].(func(*base.Module,int32)int32)(m,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if h==0{goto C
}
ag= *(*int32)(unsafe.Add(a,_consts[109]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[110]))
o=ah+aj
*(*int32)(unsafe.Add(a,_consts[110]))=o
ak= *(*int32)(unsafe.Add(a,_consts[117]))
if uint32(ak)<uint32(o){goto D
}
E:al=28166884
am= *(*int32)(unsafe.Add(a,_consts[111]))
p=am+1
*(*int32)(unsafe.Add(a,_consts[111]))=p
an= *(*int32)(unsafe.Add(a,_consts[118]))
if uint32(p)<=uint32(an){d=h
goto c
}
*(*int32)(unsafe.Add(a,_consts[118]))=p
d=h
goto c
z: *(*int32)(unsafe.Add(a,_consts[114]))=24
goto A
B: *(*int32)(unsafe.Add(a,_consts[116]))=1
P= *(*int64)(unsafe.Add(a,_consts[119]))
if P==0{goto f
}
if O<P-N{goto f
}
return 7
C:return 7
D: *(*int32)(unsafe.Add(a,_consts[117]))=o
goto E
d:Fn23410(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto w
F:G= *_i32(a,uint32(e)+12)
if G==0{f=e
goto e
}
aO= *_i32(a,uint32(e)+8)
m.T0[G].(func(*base.Module,int32))(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f=e
goto e
r:e=C
G:ar= *_i32(a,uint32(e)+4)
if ar== -429938{goto F
}
D= *_i32(a,uint32(e)+16)
if D!=0{e=D
goto G
}
goto s
t:as=Fn22872(m,E,20)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
t=as
goto v
u:av= *(*int32)(unsafe.Add(a,_consts[113]))
F=m.T0[av].(func(*base.Module,int32)int32)(m,20)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *(*int32)(unsafe.Add(a,_consts[114]))
if uint32(ax)<=19{goto H
}
I:Q= *(*int64)(unsafe.Add(a,_consts[115]))
if Q<=0{goto g
}
R=base.I64_extend_i32_s(F)
S=int64(*(*uint32)(unsafe.Add(a,_consts[110])))
if Q-R<=S{goto J
}
*(*int32)(unsafe.Add(a,_consts[116]))=0
g:ay= *(*int32)(unsafe.Add(a,_consts[112]))
j=m.T0[ay].(func(*base.Module,int32)int32)(m,F)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if j==0{goto d
}
aA= *(*int32)(unsafe.Add(a,_consts[109]))
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,j)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[110]))
r=aB+aD
*(*int32)(unsafe.Add(a,_consts[110]))=r
aE= *(*int32)(unsafe.Add(a,_consts[117]))
if uint32(aE)<uint32(r){goto K
}
L:aF=28166884
aG= *(*int32)(unsafe.Add(a,_consts[111]))
s=aG+1
*(*int32)(unsafe.Add(a,_consts[111]))=s
aH= *(*int32)(unsafe.Add(a,_consts[118]))
if uint32(s)<=uint32(aH){b=j
goto j
}
*(*int32)(unsafe.Add(a,_consts[118]))=s
b=j
goto j
H: *(*int32)(unsafe.Add(a,_consts[114]))=20
goto I
J: *(*int32)(unsafe.Add(a,_consts[116]))=1
T= *(*int64)(unsafe.Add(a,_consts[119]))
if T==0{goto g
}
if S<T-R{goto g
}
goto d
K: *(*int32)(unsafe.Add(a,_consts[117]))=r
goto L
y:I= *_i32(a,uint32(k)+16)
if I!=0{k=I
goto x
}
l=u
goto b
p:aT= *_i32(a,uint32(c)+8)
Fn23411(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aX= *_i64(a,uint32(c)+12)
*_i64(a,uint32(c)+8)=aX
aV= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+16)=aV
v=3
goto q
}
func Fn24113(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var aO,aP,aQ,d,c,aR,T,aS,f,b,aT,aU,e,U,aV,aW int32
var aX,x,aY,aZ,a0,V,W,X,y,z,A,Y,Z,aa,B,ab int32
var C,ac,ad,a1,a2,o,a3,p,g,a4,a5,a6,a7,a8,a9,ae int32
var ba,bb,q,D,bc,af,E,h,ag,ah,F,ai,bd,aj,ak,r int32
var be,bf,G,al,bg,i,am,an,s,bh,ao,ap,aq,ar,bi,bj int32
var j,t,bk,as,u,bl,v,bm,H,I,J,bn,bo,at,au,bp int32
var bq,av,K,aw,ax,k,ay,br,bs,bt,L,az,bu,aA,bv,N int32
var l,bw,bx,aB,by,bz,bA,bB,aC,bC,aD,aE,aF,aG,O,aH int32
var P,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,Q,aI,bO,bP int32
var bQ,bR,bS,bT,bU,bV,bW,bX int32
var aJ,aK,R,w,aL,n,S,aM,aN,bY int64
_,_,_,_=bH,bJ,bS,bU
aO=m.G0
aP=m.G4
if aO-aP<65536{goto m
}
aQ=m.G0
d=aQ-16
m.G0=d
*_i32(a,uint32(d)+8)=0
c=Fn24015(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if l4!=0{goto n
}
T=48
o:Fn24107(m,l0,c,T,l1,l2,l3,-1,0,d+8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
f=l0+44
b= *_i32(a,uint32(d)+8)
Fn24106(m,f,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+44)
if aU!=0{goto b
}
e=b+80
U=1
p:aV=int32(*_u8(a,uint32(b)+16))
if aV!=0{goto b
}
aW= *_i32(a,uint32(b)+72)
aX=int32(*_u16(a,uint32(aW)+4))
x=e+aX*104
aY= *_i32(a,uint32(b)+48)
m.T0[aY].(func(*base.Module,int32,int32))(m,b,x)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(f))
if a0!=0{goto b
}
if U==0{goto q
}
W= *_i32(a,uint32(x)+76)
if W<l3{goto b
}
X= *_i32(a,uint32(x)+72)
y=0
if l3==y{C=y
goto c
}
z=l2
A=X
Y=l3
r:Z=int32(*_u8(a,uint32(z)))
aa=int32(*_u8(a,uint32(A)))
if Z==aa{goto s
}
C=Z-aa
c:if C!=0{goto b
}
ac=W
ad=X
t:m.T0[l5].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l6,b,ad,ac)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0)+44)
if a2!=0{goto b
}
o=0
d:a3= *_i32(a,uint32(b)+72)
p=int32(*_u16(a,uint32(a3)+4))
*_i32(a,uint32(d)+12)=0
g=e+p*104
a4= *_i32(a,uint32(g)+36)
m.T0[a4].(func(*base.Module,int32,int32,int32))(m,l0,g,d+12)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(g)+12)
if a6!=0{goto u
}
v:a8= *_i32(a,uint32(b)+52)
G=a8+p
w:if G<2{goto e
}
al=G
x:bg= *_i32(a,uint32(f))
if bg!=0{goto e
}
i=int32(uint32(al)>>1)
am= *_i32(a,uint32(b)+72)
an=2
s=am+i<<(uint(an)%32)
bh= *_i32(a,uint32(b)+52)
ao=base.I32_div_s(bh,an)
if ao<=i{goto y
}
ar=am+i<<3
bi=int32(*_u16(a,uint32(ar)+4))
bj=int32(*_u16(a,uint32(ar)))
j=bi
t=bj
z:bk=0
*_u8(a,uint32(s)+2)=uint8(bk)
as=b+80
u=as+t*104
bl= *_i32(a,uint32(u)+12)
if bl!=0{goto A
}
ax=j
B: *_u16(a,uint32(s))=uint16(ax)
k=0
f:if k!=0{goto C
}
L=i
D:if 1<L{al=L
goto x
}
e:az= *_i32(a,uint32(b)+72)
bu=int32(*_u16(a,uint32(az)+4))
aA=e+bu*104
bY= *_i64(a,uint32(aA)+88)
*_i64(a,uint32(b)+64)=bY
bv= *_i32(a,uint32(aA)+12)
*_u8(a,uint32(b)+16)=uint8(base.B2i32(bv==0))
N=az
l=1
g:bw= *_i32(a,uint32(f))
if bw!=0{goto h
}
bx=int32(*_u16(a,uint32(N)+4))
aB=e+bx*104
by= *_i32(a,uint32(aB)+12)
if by==0{goto h
}
bz= *_i32(a,uint32(aB)+96)
if bz==0{o=l
goto d
}
h:bA=Fn24091(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
aC= *_i32(a,uint32(f))
if bA!=0{goto E
}
if aC==0{U=l
goto p
}
b:Fn24061(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if c==0{goto i
}
aD= *_i32(a,uint32(c))
aE=1
*_i32(a,uint32(c))=aD-aE
if aE<aD{goto i
}
aF= *_i32(a,uint32(c)+28)
if 0<aF{goto F
}
G:bO= *(*int32)(unsafe.Add(a,_consts[107]))
if bO!=0{goto H
}
I:bW= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[bW].(func(*base.Module,int32))(m,c)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
i:m.G0=d+16
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:T=56
goto o
q:V=0
ac=V
ad=V
goto t
s:B=1
ab=Y-B
if ab!=0{z=z+B
A=A+B
Y=ab
goto r
}
C=y
goto c
J:aJ= *_i64(a,uint32(g)+88)
aK= *_i64(a,uint32(b)+64)
if aJ==aK{goto K
}
ae=base.B2i32(aJ<aK)
ba= *_i32(a,uint32(b)+56)
if ae==ba{q=ae
goto j
}
bb= *_i32(a,uint32(b)+72)
N=bb
l=o
goto g
u:a7= *_i32(a,uint32(d)+12)
if a7==0{goto J
}
goto v
j:if q!=0{goto L
}
R=9223372036854775807
M: *_i64(a,uint32(b)+64)=R
D= *_i32(a,uint32(b)+72)
bc= *_i32(a,uint32(b)+52)
af=bc+p
E=af
h=g
ag=p^1
w=R
N:ah=2
F=base.I32_div_s(E,ah)
ai=D+F<<(uint(ah)%32)
bd=int32(*_u8(a,uint32(ai)+2))
if bd==0{r=h
S=w
goto k
}
aL= *_i64(a,uint32(h)+88)
aj=e+ag*104
n= *_i64(a,uint32(aj)+88)
if aL==n{G=af
goto w
}
if base.B2i32(aL<n)!=q{goto O
}
ak=aj
P: *_i64(a,uint32(b)+64)=n
r=ak
S=n
k:be=base.I32_div_s(r-e,int32(104))
*_u16(a,uint32(ai))=uint16(be)
if E&-2==2{N=D
l=o
goto g
}
bf=int32(*_u16(a,uint32(D+(F^1)<<2)))
E=F
h=r
ag=bf
w=S
goto N
K:a9= *_i32(a,uint32(b)+56)
q=a9
goto j
L:R=int64(-9223372036854775807-1)
goto M
O:if q!=base.B2i32(w<n){r=h
S=w
goto k
}
ak=h
goto P
y:ap=1
aq=(i-ao)<<(uint(ap)%32)
j=aq|ap
t=aq
goto z
A:v=as+j*104
bm= *_i32(a,uint32(v)+12)
if bm==0{goto Q
}
H= *_i32(a,uint32(u)+76)
I= *_i32(a,uint32(v)+76)
if H<I{goto R
}
J=I
S:if 0<J{goto T
}
U:au=H-I
if au!=0{K=au
goto l
}
bp=1
*_u8(a,uint32(s)+2)=uint8(bp)
aM= *_i64(a,uint32(u)+88)
aN= *_i64(a,uint32(v)+88)
if aM==aN{goto V
}
bq= *_i32(a,uint32(b)+56)
if bq==base.B2i32(aN<aM){goto W
}
av=1
X:K=av
l:if K<0{goto Y
}
aw=j
Z:ax=aw
goto B
Q: *_u16(a,uint32(s))=uint16(t)
k=0
goto f
R:J=H
goto S
T:bn= *_i32(a,uint32(u)+72)
bo= *_i32(a,uint32(v)+72)
at=Fn37983(m,bn,bo,J)
a=m.M
if at!=0{K=at
goto l
}
goto U
V:k=j
goto f
W:av= -1
goto X
Y:aw=t
goto Z
C:ay=e+k*104
br= *_i32(a,uint32(ay)+36)
m.T0[br].(func(*base.Module,int32,int32,int32))(m,l0,ay,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(b)+52)
L=bt+k
goto D
E:if aC==0{o=l
goto d
}
goto b
F:aG=0
O=c+40
aH=aF
aa:P= *_i32(a,uint32(O))
if P!=0{goto ab
}
Q=aH
ac:aI=aG+1
if aI<Q{aG=aI
O=O+12
aH=Q
goto aa
}
goto G
ab:bD= *(*int32)(unsafe.Add(a,_consts[107]))
if bD!=0{goto ad
}
ae:bL= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[bL].(func(*base.Module,int32))(m,P)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(c)+28)
Q=bN
goto ac
ad:bE= *(*int32)(unsafe.Add(a,_consts[109]))
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,P)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=28166848
bI= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=bI-bF
bJ=28166884
bK= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=bK-1
goto ae
H:bP= *(*int32)(unsafe.Add(a,_consts[109]))
bQ=m.T0[bP].(func(*base.Module,int32)int32)(m,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=28166848
bT= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=bT-bQ
bU=28166884
bV= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=bV-1
goto I
}
func Fn24116(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aU,aV,aW,g,l,aX,aY,aZ,a0,X,a1,a2,a3,n,a4,a5 int32
var a6,a7,a8,q,a9,ba,bb,r,bc,bd,Y,be,b,Z,aa,bf int32
var s,ab,h,bg,t,u,v,ac,ad,ae,w,af,x,ag,ah,ai int32
var y,c,d,i,aj,z,A,B,C,D,E,ak,al,am,F,an int32
var o,ao,bh,bi,ap,aq,G,ar,H,I,as,at,au,av,aw,ax int32
var ay,az,aA,aB,aC,J,K,aD,aE,e,f,j,aF,L,N,O int32
var P,Q,R,aG,aH,aI,S,aJ,p,aK,bj,bk,aL,aM,T,aN int32
var U,V,aO,bl,W,aP,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var k int32
var aQ,aR,aS,aT int64
_,_,_=ba,bq,bs
aU=m.G0
aV=m.G4
if aU-aV<65536{goto k
}
aW=m.G0
g=aW-16
m.G0=g
*_i32(a,uint32(l0)+16)=0
l=7
aX=Fn22857(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{k=l
goto b
}
aZ= *(*int32)(unsafe.Add(a,_consts[107]))
if aZ!=0{goto l
}
bd= *(*int32)(unsafe.Add(a,_consts[112]))
Y=m.T0[bd].(func(*base.Module,int32)int32)(m,128)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if Y==0{k=l
goto b
}
b=Y
d:Z=0
base.MemoryFill(m,b,Z,int32(128))
aa= *_i32(a,uint32(l0)+12)
if Z<aa{goto m
}
n:aC=0
J=aC
K=aC
o:aD= *_i32(a,uint32(b+K<<2))
aE=0
*_i32(a,uint32(g)+12)=aE
if aD|J!=0{goto p
}
W=aE
q:aP=K+1
if aP!=32{J=W
K=aP
goto o
}
bm= *(*int32)(unsafe.Add(a,_consts[107]))
if bm!=0{goto r
}
s:bu= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[bu].(func(*base.Module,int32))(m,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l0)+16)=W
k=0
b:m.G0=g+16
return k
k:base.Wasm_trap_unreachable()
for{}
a:return 0
l:a0= *(*int32)(unsafe.Add(a,_consts[113]))
X=m.T0[a0].(func(*base.Module,int32)int32)(m,128)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *(*int32)(unsafe.Add(a,_consts[114]))
if uint32(a2)<=127{goto t
}
u:aQ= *(*int64)(unsafe.Add(a,_consts[115]))
if aQ<=0{goto c
}
aR=base.I64_extend_i32_s(X)
aS=int64(*(*uint32)(unsafe.Add(a,_consts[110])))
if aQ-aR<=aS{goto v
}
*(*int32)(unsafe.Add(a,_consts[116]))=0
c:a3= *(*int32)(unsafe.Add(a,_consts[112]))
n=m.T0[a3].(func(*base.Module,int32)int32)(m,X)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if n==0{k=l
goto b
}
a5= *(*int32)(unsafe.Add(a,_consts[109]))
a6=m.T0[a5].(func(*base.Module,int32)int32)(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *(*int32)(unsafe.Add(a,_consts[110]))
q=a6+a8
*(*int32)(unsafe.Add(a,_consts[110]))=q
a9= *(*int32)(unsafe.Add(a,_consts[117]))
if uint32(a9)<uint32(q){goto w
}
x:ba=28166884
bb= *(*int32)(unsafe.Add(a,_consts[111]))
r=bb+1
*(*int32)(unsafe.Add(a,_consts[111]))=r
bc= *(*int32)(unsafe.Add(a,_consts[118]))
if uint32(r)<=uint32(bc){b=n
goto d
}
*(*int32)(unsafe.Add(a,_consts[118]))=r
b=n
goto d
t: *(*int32)(unsafe.Add(a,_consts[114]))=128
goto u
v: *(*int32)(unsafe.Add(a,_consts[116]))=1
aT= *(*int64)(unsafe.Add(a,_consts[119]))
if aT==0{goto c
}
if aS<aT-aR{goto c
}
k=l
goto b
w: *(*int32)(unsafe.Add(a,_consts[117]))=q
goto x
m:bf= *_i32(a,uint32(l0)+20)
s=0
y:ab= *_i32(a,uint32(bf+s<<2))
if ab!=0{goto z
}
A:aB=s+1
if aB!=aa{s=aB
goto y
}
goto n
z:h=ab
B:if l1!=0{goto C
}
D: *_i32(a,uint32(h)+4)=0
ag= *_i32(a,uint32(b))
if ag!=0{goto E
}
ay=h
az=b
F: *_i32(a,uint32(az))=ay
e:aA= *_i32(a,uint32(h))
if aA!=0{h=aA
goto B
}
goto A
C:bg= *_i32(a,uint32(h)+20)
if bg<l2{goto e
}
t=0
if l2==t{x=t
goto f
}
u=h+40
v=l1
ac=l2
G:ad=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(v)))
if ad==ae{goto H
}
x=ad-ae
f:if x!=0{goto e
}
goto D
H:w=1
af=ac-w
if af!=0{u=u+w
v=v+w
ac=af
goto G
}
x=t
goto f
E:ah=ag
ai=h
y=0
I: *_i32(a,uint32(g)+8)=0
c=ah
d=ai
i=g+8
J:if d==0{goto K
}
if c==0{goto L
}
aj=40
z= *_i32(a,uint32(d)+20)
A= *_i32(a,uint32(c)+20)
if z<A{goto M
}
B=A
N:C=0
if B==C{o=C
goto g
}
D=d+aj
E=c+aj
ak=B
O:al=int32(*_u8(a,uint32(D)))
am=int32(*_u8(a,uint32(E)))
if al==am{goto P
}
o=al-am
g:if o!=0{goto Q
}
ao=z-A
R:if 0<ao{goto S
}
*_i32(a,uint32(i))=d
bi= *_i32(a,uint32(d)+4)
ap=c
aq=bi
G=d+4
T: *_i32(a,uint32(G))=0
H=ap
I=aq
as=G
U:if H|I!=0{c=H
d=I
i=as
goto J
}
at= *_i32(a,uint32(g)+8)
au=2
*_i32(a,uint32(b+y<<(uint(au)%32)))=0
av=y+1
aw=b+av<<(uint(au)%32)
ax= *_i32(a,uint32(aw))
if ax!=0{ah=ax
ai=at
y=av
goto I
}
ay=at
az=aw
goto F
h:ar=0
H=ar
I=ar
as=i
goto U
K: *_i32(a,uint32(i))=c
goto h
L: *_i32(a,uint32(i))=d
goto h
M:B=z
goto N
P:F=1
an=ak-F
if an!=0{D=D+F
E=E+F
ak=an
goto O
}
o=C
goto g
Q:ao=o
goto R
S: *_i32(a,uint32(i))=c
bh= *_i32(a,uint32(c)+4)
ap=bh
aq=d
G=c+4
goto T
p:e=aD
f=J
j=g+12
V:if f==0{goto W
}
if e==0{goto X
}
aF=40
L= *_i32(a,uint32(f)+20)
N= *_i32(a,uint32(e)+20)
if L<N{goto Y
}
O=N
Z:P=0
if O==P{p=P
goto i
}
Q=f+aF
R=e+aF
aG=O
aa:aH=int32(*_u8(a,uint32(Q)))
aI=int32(*_u8(a,uint32(R)))
if aH==aI{goto ab
}
p=aH-aI
i:if p!=0{goto ac
}
aK=L-N
ad:if 0<aK{goto ae
}
*_i32(a,uint32(j))=f
bk= *_i32(a,uint32(f)+4)
aL=e
aM=bk
T=f+4
af: *_i32(a,uint32(T))=0
U=aL
V=aM
aO=T
ag:if U|V!=0{e=U
f=V
j=aO
goto V
}
bl= *_i32(a,uint32(g)+12)
W=bl
goto q
j:aN=0
U=aN
V=aN
aO=j
goto ag
W: *_i32(a,uint32(j))=e
goto j
X: *_i32(a,uint32(j))=f
goto j
Y:O=L
goto Z
ab:S=1
aJ=aG-S
if aJ!=0{Q=Q+S
R=R+S
aG=aJ
goto aa
}
p=P
goto i
ac:aK=p
goto ad
ae: *_i32(a,uint32(j))=e
bj= *_i32(a,uint32(e)+4)
aL=bj
aM=f
T=e+4
goto af
r:bn= *(*int32)(unsafe.Add(a,_consts[109]))
bo=m.T0[bn].(func(*base.Module,int32)int32)(m,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=28166848
br= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=br-bo
bs=28166884
bt= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=bt-1
goto s
}
func Fn24265(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var W,X,Y,c,g,Z,aa,ab,ac,z,h,A,B,ad,ae,af int32
var ag,l,C,D,ah,E,d,s,F,t,u,v,G,ai,aj,H int32
var n,w,I,ak,al,am,J,an,K,L,o,N,p,O,i,P int32
var Q,ao,ap,aq,ar,j,e,q,x,as,R,at,b,au,av,aw int32
var ax,ay,az,aA,aB,y,S,aC,T,aD,aE,aF,aG,aH,k,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,U,V,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,f int32
var a6,a7,r float64
var a8 int64
_,_,_,_,_=ab,aM,aO,aY,a0
W=m.G0
X=m.G4
if W-X<65536{goto k
}
Y=m.G0
c=Y-32
m.G0=c
g= *_i32(a,uint32(l0))
Fn24264(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+4)
ab=Fn22907(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
z=0
*_i32(a,uint32(l0)+4)=z
if l1&1!=0{goto l
}
an= *_i32(a,uint32(g)+16)
K=z
L=an
m: *_i32(a,uint32(l0)+12)=L
o=K
n:N=0
if l1&2==N{goto o
}
p=o+1
O=0
i= *_i32(a,uint32(l4+o<<2))
if i==O{j=p
e=O
goto d
}
P=int32(*_u16(a,uint32(i)+16))
Q=514
if P&Q!=Q{goto g
}
ao=int32(*_u8(a,uint32(i)+18))
if ao!=1{goto g
}
ap= *_i32(a,uint32(i)+8)
j=p
e=ap
d:if l1&4!=0{goto p
}
R=N
q: *_u8(a,uint32(l0)+9)=uint8(R)
at= *_i32(a,uint32(g)+12)
b=Fn22876(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(g)+12)
aw= *_i32(a,uint32(av)+16)
ax= *_i32(a,uint32(l0)+12)
ay= *_i32(a,uint32(aw+ax<<4))
*_i32(a,uint32(c)+16)=ay
Fn22868(m,b,9546136,c+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if e!=0{goto r
}
s:if l1&8!=0{goto t
}
u:y=7
if b==0{f=y
goto c
}
if b==27912880{f=y
goto c
}
S= *_i32(a,uint32(b)+4)
if S==0{goto e
}
aC= *_i32(a,uint32(b)+16)
T=0
*_u8(a,uint32(S+aC))=uint8(T)
aD= *_i32(a,uint32(b)+12)
if aD==T{goto e
}
aE=int32(*_u8(a,uint32(b)+21))
if aE&4!=0{goto e
}
aF=Fn22875(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
k=aF
v:aI= *(*int32)(unsafe.Add(a,_consts[107]))
if aI!=0{goto w
}
x:aQ= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[aQ].(func(*base.Module,int32))(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if k==0{f=y
goto c
}
aS= *_i32(a,uint32(g)+12)
U=0
V=Fn22900(m,aS,k,-1,128,U,l0+4,U)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[107]))
if aU!=0{goto y
}
z:a2= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[a2].(func(*base.Module,int32))(m,k)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if V!=0{f=V
goto c
}
*_i32(a,uint32(l0)+1296)= -1
a4=Fn24266(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f=a4
c:m.G0=c+32
return f
k:base.Wasm_trap_unreachable()
for{}
a:return 0
l:h= *_i32(a,uint32(l4))
if h==0{goto b
}
A=int32(*_u16(a,uint32(h)+16))
B=514
if A&B!=B{goto h
}
ad=int32(*_u8(a,uint32(h)+18))
if ad!=1{goto h
}
ae= *_i32(a,uint32(h)+8)
l=ae
A:if l==0{goto b
}
C= *_i32(a,uint32(g)+12)
D= *_i32(a,uint32(C)+20)
if D<=0{goto b
}
ah= *_i32(a,uint32(C)+16)
E=D-1
d=E
s=ah+E<<4
B:F= *_i32(a,uint32(s))
if F==0{goto i
}
t=F
u=l
C:v=int32(*_u8(a,uint32(t)))
G=int32(*_u8(a,uint32(u)))
if v==G{goto D
}
ai=int32(*_u8(a,uint32(v)+uint32(_consts[99])))
aj=int32(*_u8(a,uint32(G)+uint32(_consts[99])))
if ai!=aj{goto i
}
E:H=1
t=t+H
u=u+H
goto C
b:am=1
*_u8(a,uint32(l0)+8)=uint8(am)
J=0
*_i32(a,uint32(l0)+12)=J
f=J
goto c
h:if A&1!=0{goto b
}
af=Fn22866(m,h,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
l=af
goto A
i:if d!=0{goto j
}
n=0
F:w=int32(*_u8(a,uint32(n)+uint32(_consts[120])))
I=int32(*_u8(a,uint32(n+l)))
if w==I{goto G
}
ak=int32(*_u8(a,uint32(w)+uint32(_consts[99])))
al=int32(*_u8(a,uint32(I)+uint32(_consts[99])))
if ak!=al{goto j
}
H:n=n+1
goto F
D:if v!=0{goto E
}
*_i32(a,uint32(l0)+12)=d
if d<0{goto b
}
o=1
goto n
j:if 0<d{d=d-1
s=s-16
goto B
}
goto b
G:if w!=0{goto H
}
K=1
L=0
goto m
o:j=o
e=0
goto d
g:if P&1!=0{j=p
e=0
goto d
}
aq=Fn22866(m,i,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=p
e=aq
goto d
p:q= *_i32(a,uint32(l4+j<<2))
x=int32(*_u16(a,uint32(q)+16))
if x&8!=0{goto I
}
if x&36!=0{goto J
}
if x&18==0{r=float64(0)
goto f
}
a7=Fn22865(m,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
r=a7
f:R=base.F64_ne(r,float64(0))
goto q
I:a6= *_f64(a,uint32(q))
r=a6
goto f
J:a8= *_i64(a,uint32(q))
r=base.F64_convert_i64_s(a8)
goto f
r: *_i32(a,uint32(c))=e
Fn22868(m,b,9236187,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto s
t:Fn22868(m,b,8939387,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto u
e:aH= *_i32(a,uint32(b)+4)
k=aH
goto v
w:aJ= *(*int32)(unsafe.Add(a,_consts[109]))
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=28166848
aN= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=aN-aK
aO=28166884
aP= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=aP-1
goto x
y:aV= *(*int32)(unsafe.Add(a,_consts[109]))
aW=m.T0[aV].(func(*base.Module,int32)int32)(m,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=28166848
aZ= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=aZ-aW
a0=28166884
a1= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=a1-1
goto z
}
func Fn24440(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,av,b,aw,ax,h,H,I,J,ay,K,L,N,az,aA,s int32
var O,P,aB,t,u,Q,aC,R,v,c,i,aD,S,aE,T,aF int32
var j,U,V,aG,aH,W,aI,aJ,X,Y,aK,d,aL,w,x,Z int32
var y,k,aa,aM,z,ab,f,ac,aN,ad,A,e,l,B,ae,aO int32
var af,n,C,D,ag,ah,aP,ai,aj,ak,al,am,E,aQ,aR,aS int32
var aT,aU,aV,aW,an,aX,aY,aZ,a0,a1,o,ao,a2,g,ap,a3 int32
var a4,aq,a5,F,ar,a6,a7,p,a8,a9,ba,q,bb,as,bc,bd int32
var at,be,r,au,bf,bg,bh,bi,bj int32
var bk int64
_,_,_,_=aI,a0,a3,a7
G=0
av=m.G0
b=av-80
m.G0=b
Fn24447(m,l0,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l0)+1080)
if ax==0{goto c
}
h=l0+804
H=27
I=0
J= *_i32(a,uint32(h))
ay=int32(*_u8(a,uint32(h)+62))
K=int32(*_u8(a,uint32(ay)+uint32(_consts[121])))
L=K&H
N= *_i32(a,uint32(J+L<<2))
if N==I{goto j
}
az= *_i32(a,uint32(h)+4)
aA= *_i32(a,uint32(h)+8)
s=L
O=N
P=I
k:aB=int32(*_u8(a,uint32(s+az)))
if aB==H{v=O
goto f
}
t=0
u=(s+1)&K
Q= *_i32(a,uint32(J+u<<2))
if Q==t{v=t
goto f
}
aC=int32(*_u8(a,uint32(u+aA)))
R=P+1
if uint32(R&255)<=uint32(aC){s=u
O=Q
P=R
goto k
}
v=t
f:c=v
l:if c==0{goto b
}
i= *_i32(a,uint32(l0)+1080)
aD=int32(*_u8(a,uint32(i)+1024))
if aD&1==0{goto b
}
S=0
*_i32(a,uint32(b)+76)=S
*_i32(a,uint32(b)+72)=S
Fn24433(m,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
T=int32(*_u8(a,uint32(c)))
if T!=45{goto m
}
aF=int32(*_u8(a,uint32(c)+1))
j=0-aF
n:if j==0{goto o
}
V=Fn24431(m,l0,c,b+76,b+72)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if V!=0{g=V
goto d
}
aH= *_i32(a,uint32(b)+76)
W=aH
p:aI=Fn37951(m,9842142,131,1,W)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
X= *_i32(a,uint32(i)+1016)
if X!=0{goto q
}
r:if j==0{goto s
}
aZ= *_i32(a,uint32(b)+76)
a0=Fn37923(m,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
o=0
*_i32(a,uint32(b)+76)=o
ao= *_i32(a,uint32(b)+72)
if ao==o{p=o
goto e
}
a2=Fn37778(m,ao,c)
a=m.M
if a2==0{p=o
goto e
}
g=23
d:if j==0{goto g
}
ap= *_i32(a,uint32(b)+76)
if ap==0{goto g
}
a3=Fn37923(m,ap)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
g:aq= *_i32(a,uint32(b)+72)
if aq==0{goto t
}
a5=m.G0
F=a5-16
m.G0=F
ar=Fn14097(m,aq,F+12,28254700,28254704,1)
a=m.M
if ar== -1{goto u
}
a6= *(*int32)(unsafe.Add(a,_consts[122]))
a7=Fn37760(m,ar,a6)
a=m.M
v:m.G0=F+16
p=g
e:a8= *_i32(a,uint32(b)+72)
a9= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[a9].(func(*base.Module,int32))(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
q=p
w:if l0==0{goto b
}
if q==0{goto b
}
bb=int32(*_u8(a,uint32(l0)+1075))
if bb&64==0{goto b
}
as= *_i32(a,uint32(l0)+2064)
if as!=0{goto x
}
y:if uint32(q)<=101{goto z
}
at=8646096
A: *_i32(a,uint32(b)+4)=at
*_i32(a,uint32(b))=c
Fn24489(m,l0,8623061,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b:if l1==0{goto c
}
r= *_i32(a,uint32(l0)+1080)
au= *_i32(a,uint32(l0)+40)
if au!=0{goto B
}
C:if r!=0{goto D
}
h: *_i32(a,uint32(l0)+1080)=0
c:Fn24449(m,l0,2)
a=m.M
bj=m.ExcPending
if bj==0{m.G0=b+80
return
}
a:return
j:c=0
goto l
m:j=45-T
goto n
o:U= *(*int32)(unsafe.Add(a,_consts[124]))
*_i32(a,uint32(b)+76)=U
W=U
goto p
q:Y=27
aK= *(*int32)(unsafe.Add(a,_consts[125]))
d=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,1,X<<2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if d==0{g=Y
goto d
}
w=G
x=G
E:Z= *_i32(a,uint32(i+x<<4))
if Z!=0{goto F
}
f=w
G:ac=x+1
if ac!=63{w=f
x=ac
goto E
}
Fn37972(m,d,f,4,16154)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if f!=0{goto H
}
I:aX= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[aX].(func(*base.Module,int32))(m,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto r
F:y=Z
k=w
J:aa= *_i32(a,uint32(y)+4)
aM= *_i32(a,uint32(aa)+44)
if aM!=0{goto K
}
z=k
L:ab= *_i32(a,uint32(y)+12)
if ab!=0{y=ab
k=z
goto J
}
f=z
goto G
K: *_i32(a,uint32(d+k<<2))=aa
z=k+1
goto L
H:ad=f
A=d
M:e= *_i32(a,uint32(A))
l= *_i32(a,uint32(e)+44)
B=int32(*_u8(a,uint32(e)+60))
if B&1==0{goto N
}
ae=9289887
if l==0{goto O
}
aO=int32(*_u8(a,uint32(l)))
if aO==46{goto P
}
af=9510092
Q:n=l
C=ae
D=af
i:ag= *_i32(a,uint32(e)+40)
ah= *_i32(a,uint32(e)+36)
bk= *_i64(a,uint32(e)+48)
aP= *_i32(a,uint32(e)+32)
*_i32(a,uint32(b- -64))=aP
*_i64(a,uint32(b+56))=bk
if ah!=0{goto R
}
ai=9844351
S: *_i32(a,uint32(b+68))=ai
if B&2!=0{goto T
}
aj=9294062
U: *_i32(a,uint32(b+52))=aj
if ag!=0{goto V
}
ak=9440401
W: *_i32(a,uint32(b+48))=ak
*_i32(a,uint32(b)+44)=C
if n!=0{goto X
}
al=8707918
Y: *_i32(a,uint32(b)+40)=al
*_i32(a,uint32(b)+36)=D
if B&8!=0{goto Z
}
am=9844351
aa: *_i32(a,uint32(b)+32)=am
E=Fn24729(m,8635128,b+32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if E==0{goto ab
}
*_i32(a,uint32(b)+16)=E
aT= *_i32(a,uint32(b)+76)
Fn24731(m,aT,9742251,b+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[aV].(func(*base.Module,int32))(m,E)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
an=ad-1
if an!=0{ad=an
A=A+4
goto M
}
goto I
N:n=l
C=9294062
D=9844351
goto i
O:n=0
C=ae
D=9844351
goto i
P:af=9844351
goto Q
R:ai=ah
goto S
T:aj=9289887
goto U
V:ak=ag
goto W
X:al=n
goto Y
Z:am=9155305
goto aa
ab:aR= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[aR].(func(*base.Module,int32))(m,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g=Y
goto d
s:p=0
goto e
t:q=g
goto w
u: *(*int32)(unsafe.Add(a,_consts[61]))=44
goto v
x:bc= *_i32(a,uint32(as)+4)
if bc<=0{goto b
}
goto y
z:bd= *_i32(a,uint32(q<<2)+uint32(_consts[126]))
at=bd
goto A
B:bf= *_i32(a,uint32(au)+152)
if r==bf{goto c
}
goto C
D:Fn24438(m,r)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[bh].(func(*base.Module,int32))(m,r)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto h
goto h
}
func Fn25132(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,b,c,G,l,n,o,p,i,q,r,H,s,I,J,t int32
var K,L,u,N,v,O,P,Q,R,S,T,U,V,W,X,Y int32
var e,Z,w,aa,ab,ac,ad,x,ae,f,af,j,ag,ah,y,ai int32
var z,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,g,av,aw int32
var h,ax,A,ay,az,aA,aB,k,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,B,aM,aN,aO,aP,C,aQ,aR,aS,aT,aU,aV,aW,aX int32
var d int32
var D,aY,aZ,E,a0,a1 int64
_,_,_=af,av,aV
F=m.G0
b=F-368
m.G0=b
c= *_i32(a,uint32(l0)+280)
switch l1-3{case 0:goto e
default:case 2:goto f
case 3:goto g
case 4:goto h
}
*_i32(a,uint32(b))=8647326
Fn24486(m,c,8635152,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d=71
b:m.G0=b+368
return d
f:B=0
aM= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(aM))=uint8(B)
aN= *_i32(a,uint32(l0)+260)
aO=5
*_u8(a,uint32(aN)+1)=uint8(aO)
aP= *_i32(a,uint32(l0)+260)
C=int32(*_u16(a,uint32(l0)+332))
aQ=int32(uint32(C)>>8)
*_u8(a,uint32(aP)+2)=uint8(aQ)
aR= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(aR)+3)=uint8(C)
aS= *_i32(a,uint32(l0)+284)
aT= *_i32(a,uint32(l0)+260)
aU= *_i32(a,uint32(l0)+312)
aV=Fn14039(m,aS,aT,4,16384,l0+128,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+264)=3
d=B
goto b
h:aw= *_i32(a,uint32(l0)+288)
h=aw+1
*_i32(a,uint32(l0)+288)=h
if c==0{k=h
goto d
}
ax=int32(*_u8(a,uint32(c)+1075))
if ax&64==0{k=h
goto d
}
A= *_i32(a,uint32(c)+2064)
if A!=0{goto i
}
j:az=int32(*_u16(a,uint32(l0)+332))
*_i32(a,uint32(b)+100)=h
*_i32(a,uint32(b)+96)=(az+1)&65535
Fn24489(m,c,9104340,b+96)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0)+288)
k=aB
d:aC= *_i32(a,uint32(l0)+296)
if aC<k{goto k
}
aD= *_i32(a,uint32(l0)+284)
aE= *_i32(a,uint32(l0)+260)
aF= *_i32(a,uint32(l0)+312)
aG=Fn14039(m,aD,aE,4,16384,l0+128,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if 0<=aG{d=0
goto b
}
aI= *(*int32)(unsafe.Add(a,_consts[61]))
aJ=Fn25408(m,aI,b+112,256)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+80)=aJ
Fn24486(m,c,8635152,b+80)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=55
goto b
g:j=0
*_i32(a,uint32(l0)+288)=j
*_u16(a,uint32(l0)+332)=uint16(j)
ag= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(ag))=uint8(j)
ah= *_i32(a,uint32(l0)+260)
y=4
*_u8(a,uint32(ah)+1)=uint8(y)
ai= *_i32(a,uint32(l0)+260)
z=int32(*_u16(a,uint32(l0)+332))
aj=int32(uint32(z)>>8)
*_u8(a,uint32(ai)+2)=uint8(aj)
ak= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(ak)+3)=uint8(z)
al= *_i32(a,uint32(l0)+284)
am= *_i32(a,uint32(l0)+260)
an= *_i32(a,uint32(l0)+312)
ao=Fn14039(m,al,am,y,16384,l0+128,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao<0{goto l
}
*_i32(a,uint32(l0)+264)=1
au=m.G0
g=au-16
m.G0=g
*_i64(a,uint32(g)+8)=0
E=1000000000
av=Fn37745(m,0,E,g+8)
a=m.M
a0= *_i64(a,uint32(g)+8)
a1=base.I64_div_u_s(a0,E)
m.G0=g+16
*_i64(a,uint32(l0)+304)=a1
d=j
goto b
e:G= *_i32(a,uint32(l0)+256)
l=int32(*_u16(a,uint32(G)+2))
n=8
o=l<<(uint(n)%32)|int32(uint32(l)>>(uint(n)%32))
p=65535
i=o&p
q=int32(*_u16(a,uint32(l0)+332))
r=q+1
if i==r&p{goto m
}
if q&65535!=i{goto n
}
if c==0{goto c
}
H=int32(*_u8(a,uint32(c)+1075))
if H&64==0{goto c
}
s= *_i32(a,uint32(c)+2064)
if s!=0{goto o
}
p: *_i32(a,uint32(b)+32)=i
Fn24489(m,c,9459988,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c: *_u16(a,uint32(l0)+332)=uint16(o)
t=0
K= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(K))=uint8(t)
L= *_i32(a,uint32(l0)+260)
u=4
*_u8(a,uint32(L)+1)=uint8(u)
N= *_i32(a,uint32(l0)+260)
v=int32(*_u16(a,uint32(l0)+332))
O=int32(uint32(v)>>8)
*_u8(a,uint32(N)+2)=uint8(O)
P= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(P)+3)=uint8(v)
Q= *_i32(a,uint32(l0)+284)
R= *_i32(a,uint32(l0)+260)
S= *_i32(a,uint32(l0)+312)
T=Fn14039(m,Q,R,u,16384,l0+128,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=T{goto q
}
V= *(*int32)(unsafe.Add(a,_consts[61]))
W=Fn25408(m,V,b+112,256)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+16)=W
Fn24486(m,c,8635152,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=55
goto b
q:ac= *_i32(a,uint32(l0)+316)
ad= *_i32(a,uint32(l0)+324)
if ac<ad+4{goto r
}
x=1
s: *_i32(a,uint32(l0)+264)=x
ae=m.G0
f=ae-16
m.G0=f
*_i64(a,uint32(f)+8)=0
D=1000000000
af=Fn37745(m,0,D,f+8)
a=m.M
aY= *_i64(a,uint32(f)+8)
aZ=base.I64_div_u_s(aY,D)
m.G0=f+16
*_i64(a,uint32(l0)+304)=aZ
d=t
goto b
n:e=0
if c==e{d=e
goto b
}
Z=int32(*_u8(a,uint32(c)+1075))
if Z&64==0{d=e
goto b
}
w= *_i32(a,uint32(c)+2064)
if w!=0{goto t
}
u: *_i32(a,uint32(b)+48)=i
*_i32(a,uint32(b)+52)=r&65535
Fn24489(m,c,9099759,b+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=e
goto b
m: *_i32(a,uint32(l0)+288)=0
goto c
o:I= *_i32(a,uint32(s)+4)
if I<=0{goto c
}
goto p
a:return 0
t:aa= *_i32(a,uint32(w)+4)
if aa<=0{d=e
goto b
}
goto u
r:x=3
goto s
l:aq= *(*int32)(unsafe.Add(a,_consts[61]))
ar=Fn25408(m,aq,b+112,256)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+64)=ar
Fn24486(m,c,8635152,b- -64)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=55
goto b
i:ay= *_i32(a,uint32(A)+4)
if ay<=0{k=h
goto d
}
goto j
k: *_i32(a,uint32(l0)+264)=3
*_i32(a,uint32(l0)+272)= -99
d=0
goto b
}
func Fn25290(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,T,U,V,n,j,k,W,s,t,X,B,Y,c,o,Z int32
var aa,u,v,w,ab,ac,x,C,ad,ae,i,af,y,ag,ah,ai int32
var p,aj,D,E,ak,al,F,am,d,an,ao,ap,aq,ar,z,as int32
var G,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,l,aF,aG int32
var q,H,e,aH,b,aI,aJ,aK,aL,aM,aN,I,aO,J,aP,aQ int32
var K,aR,L,aS,aT,N,aU,O,aV,P,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,A,Q,r,a9,ba,bb,f,g,bc int32
var bd,be,bf,bg,bh,bi,R,bj,bk int32
var S,bl,bm,bn,bo,bp,bq int64
_=aj
h=0
T=m.G0
U=m.G4
if T-U<65536{goto l
}
V=m.G0
n=V-16
m.G0=n
j=Fn18785(m,l0+24,0)
a=m.M
if j==0{goto f
}
k= *_i32(a,uint32(j)+8)
W= *_i32(a,uint32(k)+32)
s= *_i32(a,uint32(k)+36)
t=0
*_i32(a,uint32(n)+12)=t
X= *_i32(a,uint32(k)+16)
B= *_i32(a,uint32(k)+64)
Y=m.G0
c=Y-16
m.G0=c
*_i32(a,uint32(c)+12)=t
*_i32(a,uint32(c)+8)=t
o=n+12
if o!=0{goto m
}
n:if j==0{f=h
g=h
goto b
}
if s==0{f=h
g=h
goto b
}
Z=Fn25352(m,j,s)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{f=h
g=h
goto b
}
u=27
v= *_i32(a,uint32(W)+4)
w=0
if v==w{x=w
goto g
}
ab= *_i32(a,uint32(v))
if ab!=0{x=w
goto g
}
ac= *_i32(a,uint32(v)+36)
x=ac
g:C=Fn16350(m,l1,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if C==0{f=u
g=h
goto b
}
ae= *(*int32)(unsafe.Add(a,_consts[127]))
i=m.T0[ae].(func(*base.Module,int32)int32)(m,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+4)=i
if i==0{goto o
}
y=Fn16350(m,l1,c+4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if y==0{f=u
g=i
goto b
}
ah= *_i32(a,uint32(l1)+756)
ai=m.G0
p=ai-16
m.G0=p
*_i64(a,uint32(p)+8)=0
S=1000000000
aj=Fn37745(m,0,S,p+8)
a=m.M
bl= *_i64(a,uint32(p)+8)
bm=base.I64_div_u_s(bl,S)
m.G0=p+16
if l1==0{goto p
}
bn= *_i64(a,uint32(l1)+688)
bo=base.I64_div_u_s(bn,int64(1000000000))
D=base.I32_wrap_i64(bo)
q:if y!=0{goto r
}
E=0
s:if E==0{goto t
}
F=c+12
*_i32(a,uint32(F))=0
am= *(*int32)(unsafe.Add(a,_consts[125]))
d=m.T0[am].(func(*base.Module,int32,int32)int32)(m,1,56)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if d==0{goto u
}
*_i32(a,uint32(d)+24)=ah
*_i64(a,uint32(d)+8)=bm+base.I64_extend_i32_s(D)
*_i32(a,uint32(d)+16)=x
z=0
*_i32(a,uint32(d)+32)=z
*_i32(a,uint32(d)+28)=z
*_i32(a,uint32(d)+4)=y
*_i32(a,uint32(d))=i
if B==z{goto h
}
as= *(*int32)(unsafe.Add(a,_consts[128]))
G=m.T0[as].(func(*base.Module,int32)int32)(m,B)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(d)+20)=G
if G!=0{goto h
}
au= *_i32(a,uint32(d))
av= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[av].(func(*base.Module,int32))(m,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(d)+28)
ay= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[ay].(func(*base.Module,int32))(m,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(d)+20)
aB= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[aB].(func(*base.Module,int32))(m,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[aD].(func(*base.Module,int32))(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l=27
c:if o==0{r=l
goto i
}
if l!=0{r=l
goto i
}
aF= *_i32(a,uint32(j)+12)
aG= *_i32(a,uint32(aF)+36)
bp= *_i64(a,uint32(aG)+16)
if bp!=4{goto v
}
q=c+8
H=43
e= *_i32(a,uint32(c)+12)
if e==0{A=H
goto j
}
if q==0{A=H
goto j
}
*_i32(a,uint32(q))=0
aH= *(*int32)(unsafe.Add(a,_consts[125]))
b=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,1,56)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if b!=0{goto w
}
*_i32(a,uint32(q))=0
d:A=27
j:Q=A
x:r=Q
i:if r!=0{f=r
g=0
goto b
}
v:a9= *_i32(a,uint32(c)+12)
ba=Fn25356(m,j,s,X,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(c)+12)=0
f=ba
g=0
b:bc= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[bc].(func(*base.Module,int32))(m,g)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if o==0{goto k
}
if f!=0{goto k
}
be= *_i32(a,uint32(c)+8)
*_i32(a,uint32(o))=be
*_i32(a,uint32(c)+8)=0
k:bf= *_i32(a,uint32(c)+12)
Fn25349(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(c)+8)
Fn25349(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
m.G0=c+16
R= *_i32(a,uint32(n)+12)
if R==0{goto f
}
bj= *_i32(a,uint32(k)+40)
Fn25349(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(k)+40)=R
f:m.G0=n+16
return 0
l:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(o))=0
goto n
a:return 0
o:f=u
g=0
goto b
p:D=0
goto q
r:E=i
goto s
t:ak= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[ak].(func(*base.Module,int32))(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
l=43
goto c
u:ao= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[ao].(func(*base.Module,int32))(m,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[aq].(func(*base.Module,int32))(m,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l=27
goto c
h: *_i32(a,uint32(F))=d
l=0
goto c
e: *_i32(a,uint32(q))=0
P=b+36
aW= *_i32(a,uint32(P))
if aW!=0{goto y
}
aY= *_i32(a,uint32(b))
aZ= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[aZ].(func(*base.Module,int32))(m,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(b)+28)
a2= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[a2].(func(*base.Module,int32))(m,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+20)
a5= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[a5].(func(*base.Module,int32))(m,a4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[a7].(func(*base.Module,int32))(m,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto d
w:aJ= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+16)=aJ
bq= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=bq
aK= *_i32(a,uint32(e)+24)
*_i32(a,uint32(b)+24)=aK
aL=int32(*_u8(a,uint32(b)+52))
aM=int32(*_u8(a,uint32(e)+52))
aN=aL&254|aM&1
*_u8(a,uint32(b)+52)=uint8(aN)
I= *_i32(a,uint32(e)+4)
if I!=0{goto z
}
A:K= *_i32(a,uint32(e)+32)
if K!=0{goto B
}
C:N= *_i32(a,uint32(e)+20)
if N!=0{goto D
}
E: *_i32(a,uint32(q))=b
Q=0
goto x
z:aO= *_i32(a,uint32(e))
J=Fn25404(m,aO,I)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b))=J
if J==0{goto e
}
aQ= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=aQ
goto A
B:aR= *_i32(a,uint32(e)+28)
L=Fn25404(m,aR,K)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(b)+28)=L
if L==0{goto e
}
aT= *_i32(a,uint32(e)+32)
*_i32(a,uint32(b)+32)=aT
goto C
D:aU= *(*int32)(unsafe.Add(a,_consts[128]))
O=m.T0[aU].(func(*base.Module,int32)int32)(m,N)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+20)=O
if O==0{goto e
}
goto E
y:Fn24677(m,P)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto d
goto d
}
func Fn28548(m*base.Module,l0 int32)int32{a:=m.M
var ap,i,d,l,c,s,b,S,aq,ar,as,at,au,av,aw,g int32
var T,U,V,n,e,t,j,W,X,Y,f,u,v,w,Z,k int32
var x,y,aa,z,A,ab,B,o,p,C,ac,ad,ae,af,D,E int32
var F,q,G,H,ag,ah,h,I,J,ai,K,L,N,O,aj,ax int32
var ay,ak,P,r,az,aA,aB,Q int32
var aC,aD,aE,aF,aG,aH,al,aI,am,aJ,aK,aL,aM,an,R,aN float64
var aO,ao,aP float64
_=ar
ap=m.G0
i=ap-16
m.G0=i
d= *_i32(a,uint32(l0)+12)
l=d<<3
c=Fn26111(m,8,l)
a=m.M
s=l*d
b=Fn26111(m,8,s)
a=m.M
if c!=0{goto c
}
S=0
d:if S==0{goto e
}
if s!=0{goto f
}
g:if l!=0{goto h
}
i:g=d-1
T=0
if T<g{goto j
}
U=T
k:V=0
if V<d{goto l
}
n=V
m:e= *_i32(a,uint32(l0)+12)
t=3
j=e<<(uint(t)%32)
W=0-j
X=e*g
Y= *_i32(a,uint32(l0)+8)
f=0
u=b+j
v=b
n:if f==U{goto o
}
k=g
x=b+e*(d-2)<<(uint(t)%32)
y=b+X<<(uint(t)%32)
p:if k<=f{goto q
}
A=3
ab=f<<(uint(A)%32)
B=k-1
aC= *_f64(a,uint32(ab+(b+B*e<<(uint(A)%32))))
aD= *_f64(a,uint32(b+k*e<<(uint(A)%32)+ab))
if base.F64_lt(base.F64_abs(aC),base.F64_abs(aD))!=0{goto r
}
s:k=B
x=x+W
y=y+W
goto p
a:m.G0=i+16
return Q
c:S=b
goto d
e: *_i32(a,uint32(i)+4)=d
*_i32(a,uint32(i))=d
aq= *(*int32)(unsafe.Add(a,_consts[93]))
ar=Fn37939(m,aq,9769615,i)
a=m.M
as=m.ExcPending
if as!=0{goto t
}
if c!=0{goto u
}
v:if b!=0{goto w
}
x:Q=0
goto a
t:return 0
u:at= *_i32(a,uint32(c-4))
Fn38023(m,at)
a=m.M
goto v
w:au= *_i32(a,uint32(b-4))
Fn38023(m,au)
a=m.M
goto x
f:av= *_i32(a,uint32(l0))
base.MemoryCopy(m,b,av,s)
goto g
h:aw= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,c,aw,l)
goto i
j:U=g
goto k
l:n=d
goto m
b:if c!=0{goto y
}
z:if b!=0{goto A
}
B:Q=0
goto a
C:h=g
I=b+(Z+X<<(uint(w)%32))
J=Z+Y
D:if 0<=h{goto E
}
if c!=0{goto F
}
G:if b!=0{goto H
}
I:ak=0
P=ak
r=ak
J:if r!=n{goto K
}
L:Q=base.B2i32(d<=r)
goto a
o:w=3
Z=d<<(uint(w)%32)
goto C
M:D=f
E=u
N:if D!=g{goto O
}
f=f+1
u=j+u
v=j+v
goto n
q:aa=3
z=f<<(uint(aa)%32)
goto M
r:o=x
p=y
C=n
P:if C==0{ad=3
ae=c+k<<(uint(ad)%32)
aG= *_f64(a,uint32(ae))
af=c+B<<(uint(ad)%32)
aH= *_f64(a,uint32(af))
*_f64(a,uint32(ae))=aH
*_f64(a,uint32(af))=aG
goto s
}
aE= *_f64(a,uint32(p))
aF= *_f64(a,uint32(o))
*_f64(a,uint32(p))=aF
*_f64(a,uint32(o))=aE
ac=8
o=o+ac
p=p+ac
C=C-1
goto P
Q:ah=c+F<<3
aL= *_f64(a,uint32(c+z))
aM= *_f64(a,uint32(ah))
*_f64(a,uint32(ah))=base.F64_add(base.F64_mul(am,aL),aM)
D=F
E=E+j
goto N
O:al= *_f64(a,uint32(z+(b+f*e<<(uint(aa)%32))))
if base.F64_lt(base.F64_abs(al),float64(1e-16))!=0{goto b
}
F=D+1
aI= *_f64(a,uint32(b+F*e<<3+z))
am=base.F64_div(base.F64_neg(aI),al)
q=E
G=n
H=v
R:if G==0{goto Q
}
aJ= *_f64(a,uint32(H))
aK= *_f64(a,uint32(q))
*_f64(a,uint32(q))=base.F64_add(base.F64_mul(am,aJ),aK)
ag=8
q=q+ag
G=G-1
H=H+ag
goto R
S:aP= *_f64(a,uint32(c+K))
*_f64(a,uint32(K+Y))=base.F64_div(base.F64_sub(aP,R),an)
h=h-1
I=I+(e^-1)<<(uint(w)%32)
J=J-8
goto D
E:ai=3
K=h<<(uint(ai)%32)
an= *_f64(a,uint32(K+(b+h*e<<(uint(ai)%32))))
if base.F64_lt(base.F64_abs(an),float64(1e-16))!=0{goto b
}
L=h
N=I
R=float64(0)
O=J
T:if g<=L{goto S
}
aN= *_f64(a,uint32(N))
aO= *_f64(a,uint32(O))
aj=8
L=L+1
N=N+aj
R=base.F64_add(base.F64_mul(aN,aO),R)
O=O+aj
goto T
F:ax= *_i32(a,uint32(c-4))
Fn38023(m,ax)
a=m.M
goto G
H:ay= *_i32(a,uint32(b-4))
Fn38023(m,ay)
a=m.M
goto I
K:az= *_i32(a,uint32(l0)+8)
ao= *_f64(a,uint32(az+P))
if base.F64_eq(ao,ao)!=0{P=P+8
r=r+1
goto J
}
goto L
y:aA= *_i32(a,uint32(c-4))
Fn38023(m,aA)
a=m.M
goto z
A:aB= *_i32(a,uint32(b-4))
Fn38023(m,aB)
a=m.M
goto B
}
func Fn29699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var at,b,x,s,H,I,y,au,z,J,K,L,av,N,aw,i int32
var j,d,A,O,P,c,k,Q,e,R,S,T,U,t,V,W int32
var X,f,Y,g,l,ax,ay,az,Z,aA,B,aB,aC,n,aa,ab int32
var ac,aD,ad,ae,af,aE,h,C,o,u,ag,ah,ai,p,D,aF int32
var aG,aj,q,r,aH,ak,aI,aJ,al,aK,aL,aM,am,E,an,ao int32
var ap,v,F,w,aq,ar,aN,aO,G,as int32
at=m.G0
b=at-16
x=1
s= *_i32(a,uint32(l0)+8)
H=s-x
if H<=x{goto f
}
I=H
g:y=1
au= *_i32(a,uint32(l0)+4)
z=au-y
J= *_i32(a,uint32(l0))
K=z+J
if K<=y{goto h
}
L=K
i:av= *_i32(a,uint32(l0)+24)
N=s-2
aw= *_i32(a,uint32(l0)+28)
i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+20)
d=1
A=0
j:if d!=L{goto k
}
if l2!=0{goto l
}
as=0
m:return as
f:I=x
goto g
h:L=y
goto i
k:O=d-J
if d<z{goto n
}
P=z
o:c=P
k=A
p:if c<=O|O>>31{goto q
}
Q=0
e=d-c
if base.B2i32(c!=Q)!=base.B2i32(Q<e){goto r
}
V=j+e*i
W=1
X=c-W
f=int32(*_u8(a,uint32(V+X)))
*_u8(a,uint32(b)+13)=uint8(f)
Y=j+(e-W)*i
g=int32(*_u8(a,uint32(Y+c)))
*_u8(a,uint32(b)+14)=uint8(g)
l=int32(*_u8(a,uint32(X+Y)))
*_u8(a,uint32(b)+15)=uint8(l)
ax=int32(*(*uint8)(unsafe.Add(a,_consts[129])))
*_u8(a,uint32(b)+12)=uint8(ax)
ay=int32(*(*uint16)(unsafe.Add(a,_consts[130])))
*_u16(a,uint32(b)+10)=uint16(ay)
if g==f{goto s
}
B=l&255
if f!=B{goto t
}
aB=3
*_u8(a,uint32(b)+10)=uint8(aB)
n=2
u:if g!=255{goto v
}
af=n
w: *_u8(a,uint32(b)+14)=uint8(l)
aE=1
*_u8(a,uint32(b)+11)=uint8(aE)
h=af
a:C=int32(*_u8(a,uint32(V+c)))
o=0
u=C
x:if o!=h{goto y
}
ah=u
z:ai=0
p=ai
D=ai
A:if p==h{goto B
}
aF=int32(*_u8(a,uint32(p)+uint32(_consts[131])))
aG=int32(*_u8(a,uint32(b+10+p)))
p=p+1
D=aF*aG+D
goto A
n:P=d
goto o
q:d=d+1
A=k
goto j
b:if l2!=0{goto C
}
ak= *_i32(a,uint32(l1))
aI=int32(*_u8(a,uint32(ak)))
aJ=aI&248|r&7
*_u8(a,uint32(ak))=uint8(aJ)
al= *_i32(a,uint32(l1))
aK=int32(*_u8(a,uint32(al)))
aL=aK&15|q<<4
*_u8(a,uint32(al))=uint8(aL)
aM= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aM+1
if l3==0{G=k
goto c
}
am=av+N*90+q*18
E=am+s<<1
an=int32(*_u16(a,uint32(E)))
ao=4
ap=int32(uint32(an)>>(uint(ao)%32))+base.B2i32(3<s)+ao
v=am
F=0
D:w=int32(*_u16(a,uint32(v)))
if F<base.I32_extend8_s(r){goto E
}
aq=w-int32(uint32(w)>>(uint(ap)%32))
F: *_u16(a,uint32(v))=uint16(aq)
ar=F+1
if I!=ar{v=v+2
F=ar
goto D
}
aN=int32(*_u16(a,uint32(E)))
aO=aN+base.B2i32(uint32(an)<32)
*_u16(a,uint32(E))=uint16(aO)
G=k
c:c=c-1
k=G
goto p
G:ad=0
if t!=U{goto H
}
ae=ad
I:q=ad
r=ae
goto b
r:if 0<e{goto J
}
R=e*i
S=R
T=j+R+c-1
K:U=int32(*_u8(a,uint32(T)))
t=int32(*_u8(a,uint32(S+j+c)))
if uint32(U)<=uint32(t){goto G
}
q=0
r=t+1
goto b
J:S=e*i
T=j+(e-1)*i+c
goto K
d: *_u8(a,uint32(b)+13)=uint8(g)
*_u8(a,uint32(b)+10)=uint8(ac)
aD=2
*_u8(a,uint32(b)+11)=uint8(aD)
*_u8(a,uint32(b)+14)=uint8(f)
h=ab
goto a
v:if uint32(f)<=uint32(g){h=n
goto a
}
if f==B{h=n
goto a
}
ab=n
ac=2
goto d
L:aa=2
if g==255{af=aa
goto w
}
ab=aa
ac=3
goto d
t:if g==B{goto L
}
n=3
goto u
M:aC=5
*_u8(a,uint32(b)+10)=uint8(aC)
h=1
goto a
s:az=4
*_u8(a,uint32(b)+10)=uint8(az)
Z=255
*_u8(a,uint32(b)+14)=uint8(Z)
if f==l&Z{goto M
}
*_u8(a,uint32(b)+14)=uint8(l)
aA=1
*_u8(a,uint32(b)+11)=uint8(aA)
h=2
goto a
H:ae=t
goto I
e:o=o+1
u=aj
goto x
y:ag=int32(*_u8(a,uint32(b+13+o)))
if uint32(C)<uint32(ag){goto N
}
if C!=ag{aj=u
goto e
}
ah=o
goto z
N:aj=u+1
goto e
B:q=9-D&255
r=ah
goto b
C:aH= *_i32(a,uint32(aw+N*160+q<<5+r<<2))
G=aH+k
goto c
E:aq=w+(32768-w)>>(uint(ap)%32)
goto F
l:as=A
goto m
}
func Fn31010(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,ao,ap,aq,b,q,B,ar,as,C,at,au,r,k,e,D int32
var E,av,aw,ax,ay,c,az,F,aA,G,aB,f,aC,aD,s,H int32
var I,J,K,g,h,t,L,N,O,P,Q,R,S,u,v,T int32
var U,aE,V,W,w,X,l,x,Y,aF,aG,aH,aI,aJ,aK,Z int32
var aL,aa,ab,n,ac,aM,aN,i,ad,ae,o,af,y,ag,ah,z int32
var ai,aj,p,A,ak,aO,al,am,aP,d,aQ,aR int32
var aS,an,aT int64
j=0
ao=m.G0
ap=m.G4
if ao-ap<65536{goto e
}
aq=m.G0
b=aq-336
m.G0=b
q= *_i32(a,uint32(l0)+100)
B=0
*_i32(a,uint32(b)+136)=B
*_i32(a,uint32(b)+64)=B
ar= *_i32(a,uint32(l1)+60)
m.T0[ar].(func(*base.Module,int32,int32,int32,int32))(m,l1,b+144,16,b+140)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
C= *_i32(a,uint32(b)+140)
if C<0{goto f
}
if uint32(C-17)<=4294967279{goto g
}
at= *_i32(a,uint32(l1)+8)
au= *_i32(a,uint32(l1))
r=0
k=j
e=j
h:D=12
E=b+144+e*D
av= *_i32(a,uint32(E))
*_i32(a,uint32(l1))=av
aw= *_i32(a,uint32(E)+4)
*_i32(a,uint32(l1)+8)=aw
ax= *_i32(a,uint32(l1)+60)
m.T0[ax].(func(*base.Module,int32,int32,int32,int32))(m,l1,b+16,4,b+D)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c= *_i32(a,uint32(b)+12)
if e==0{goto i
}
if r!=c{goto c
}
V=c
W=r
w=k
j:if 0<V{goto k
}
l:aa=e+1
ab= *_i32(a,uint32(b)+140)
if aa<ab{r=W
k=w
e=aa
goto h
}
*_i32(a,uint32(l1)+8)=at
*_i32(a,uint32(l1))=au
n= *_i32(a,uint32(l0)+532)
ac= *_i32(a,uint32(n)+24)
if ac!=0{goto m
}
i=ab
n:if i<=0{d=w
goto b
}
ad=i&3
ae=0
if 4<=uint32(i){goto o
}
ai=ae
p:aj=ai<<2
p=b- -64+aj
A=aj+n+24
ak=ad
q:aO= *_i32(a,uint32(p))
*_i32(a,uint32(A))=aO
*_i32(a,uint32(p))=0
al=4
am=ak-1
if am!=0{p=p+al
A=A+al
ak=am
goto q
}
r:aP= *_i32(a,uint32(b)+64)
d=aP
b:Fn30730(m,q,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l1)+12)=aR
m.G0=b+336
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f: *_i32(a,uint32(b)+136)=162
d=j
goto b
g: *_i32(a,uint32(b)+136)=3
d=j
goto b
c: *_i32(a,uint32(b)+136)=3
d=k
goto b
i:if uint32(c-5)<4294967292{goto c
}
az= *_i32(a,uint32(b)+140)
F=Fn31011(m,l0,az,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+136)=F
if F!=0{d=k
goto b
}
G=0
aB= *_i32(a,uint32(b)+140)
f=Fn30786(m,q,4,G,aB*c,G,b+136)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+64)=f
aD= *_i32(a,uint32(b)+136)
if aD!=0{d=f
goto b
}
s= *_i32(a,uint32(b)+140)
if s<2{goto d
}
H=1
I=s-H
J=3
K=I&J
if uint32(J)<=uint32(s-2){goto s
}
Q=H
t:R=2
S=Q<<(uint(R)%32)
u=f+S*c
v=b- -64+S
T=K
u: *_i32(a,uint32(v))=u
U=T-1
if U!=0{u=u+c<<(uint(R)%32)
v=v+4
T=U
goto u
}
d:aE= *_i32(a,uint32(b)+12)
V=aE
W=c
w=f
goto j
s:g=b- -64
h=f
t=0
v:L=g+16
N=h+c<<4
*_i32(a,uint32(L))=N
*_i32(a,uint32(g+12))=h+c*12
*_i32(a,uint32(g+8))=h+c<<3
O=4
*_i32(a,uint32(g+O))=h+c<<2
P=t+O
if I&-4!=P{g=L
h=N
t=P
goto v
}
if K==0{goto d
}
Q=t+5
goto t
k:X=0
l=b+16
x=X
Y=X
w:aF= *_i32(a,uint32(l))
*_i32(a,uint32(l1))=aF
aG= *_i32(a,uint32(l+4))
*_i32(a,uint32(l1)+8)=aG
aH= *_i32(a,uint32(l1)+40)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,l1,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b- -64+e<<2))
*_i32(a,uint32(aK+x))=aI
Z=Y+1
aL= *_i32(a,uint32(b)+12)
if Z<aL{l=l+12
x=x+4
Y=Z
goto w
}
goto l
m:Fn30730(m,q,ac)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(n)+24)=0
aN= *_i32(a,uint32(b)+140)
i=aN
goto n
o:o=0
af=ae
x:y=b- -64+o
aS= *_i64(a,uint32(y))
an=0
*_i64(a,uint32(y))=an
ag=o+n
*_i64(a,uint32(ag+24))=aS
ah=y+8
aT= *_i64(a,uint32(ah))
*_i64(a,uint32(ah))=an
*_i64(a,uint32(ag+32))=aT
z=af+4
if i&2147483644!=z{o=o+16
af=z
goto x
}
if ad==0{goto r
}
ai=z
goto p
}
func Fn31152(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,aZ,a0,a1,b,r,j,a2,a3,a4,a5,B,a6,ae,a7,a8 int32
var af,a9,ba,ag,ah,e,ai,k,o,aj,C,ak,al,v,D,bb int32
var am,bc,bd,be,an,ao,E,F,bf,ap,aq,bg,bh,bi,bj,ar int32
var bk,w,bl,bm,bn,bo,G,as,H,I,at,au,d,f,s,av int32
var aw,bp,J,K,bq,L,ax,p,t,x,N,O,br,ay,bs,az int32
var P,bt,bu,bv,q,u,aA,Q,R,aB,S,aC,T,aD,aE,aF int32
var aG,aH,bw,bx,aI,U,aJ,y,z,A,by,bz,aK,aL,aM,bA int32
var bB,aN,l,n,aO,aP,bC,V,aQ,g,h,i,aR,aS,W,X int32
var Y,Z,aa,aT,aU,aV,ab,bD,bE,ac,aW,aX,aY,bF,ad int32
_=bh
c=0
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto g
}
a1=m.G0
b=a1-16
m.G0=b
r= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(l1)+16)
a2= *_i32(a,uint32(l0)+496)
Fn30730(m,j,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i64(a,uint32(l0)+496)=0
a4= *_i32(a,uint32(l1)+28)
m.T0[a4].(func(*base.Module,int32))(m,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
B= *_i32(a,uint32(l1))
if uint32(B)<uint32(r){goto h
}
i:ae=3
*_i32(a,uint32(b)+12)=ae
g=ae
h=c
i=c
b: *_i32(a,uint32(l1)+12)=g
aR=l0
aS=g
W=b
X=h
Y=i
Z=j
j:if aS==0{ac=W
aW=X
aX=Y
aY=Z
goto k
}
aa=aR
aT=W
aU=X
aV=Y
ab=Z
l:bD= *_i32(a,uint32(aa)+496)
Fn30730(m,ab,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i64(a,uint32(aa)+496)=0
ac=aT
aW=aU
aX=aV
aY=ab
k:if aX==0{ad=ac
goto e
}
Fn30730(m,aY,aW)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ad=ac
e:m.G0=ad+16
return
g:base.Wasm_trap_unreachable()
for{}
a:return
m:a7= *_i32(a,uint32(l1)+28)
m.T0[a7].(func(*base.Module,int32))(m,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
af=12
a9=Fn30775(m,j,af,b+af)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l0)+496)=a9
ag= *_i32(a,uint32(b)+12)
if ag!=0{g=ag
h=c
i=c
goto b
}
ah= *_i32(a,uint32(l1))
if uint32(r)<=uint32(ah){l=c
n=c
goto c
}
e=c
ai=c
k=c
o=ah
aj=c
C=c
ak=12
al=c
v=c
n:D=int32(*_u8(a,uint32(o)))
if D!=60{goto o
}
if k!=0{goto p
}
am=e
q:if am!=0{V=e
goto d
}
bc= *_i32(a,uint32(l1)+32)
m.T0[bc].(func(*base.Module,int32))(m,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l1)+12)
if be!=0{aa=l0
aT=b
aU=e
aV=k
ab=j
goto l
}
an= *_i32(a,uint32(l1))
ao=2
E=base.I32_div_s(an+(o^-1),ao)
if uint32(an-o)<=uint32(ao){l=e
n=k
goto c
}
F=Fn30786(m,j,1,v,E,e,b+12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ap= *_i32(a,uint32(b)+12)
if ap!=0{g=ap
h=F
i=k
goto b
}
*_i32(a,uint32(l1))=o
aq=1
bg= *_i32(a,uint32(l1)+44)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,F,E,b+8,aq)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+8)
H=F
I=aq
at=bj
au=E
r:if H==0{goto s
}
d=H
f=I
s=at
av=au
t:if s&1==0{goto u
}
aw=s-1
bp=int32(*_u8(a,uint32(aw+d)))
if bp!=0{K=s
goto v
}
J=aw
w:if J==0{l=d
n=f
goto c
}
K=J
v:bq= *_i32(a,uint32(l1))
L=r-bq
ax=ai
p=C
t=ak
x=al
N=0
x:switch ax-1{case 0:q=t
u=x
goto y
case 1:U=t
aJ=x
goto z
default:}
if p<12{y=t
z=x
A=0
goto f
}
O= *_i32(a,uint32(l0)+496)
br=int32(*_u8(a,uint32(O)+4))
ay=4
bs=int32(*_u8(a,uint32(O)+5))
az=br<<(uint(ay)%32)+bs
P=az<<(uint(ay)%32)|12
if L<P{l=d
n=f
goto c
}
bt=Fn30786(m,j,1,t,P,O,b+12)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0)+496)=bt
bv= *_i32(a,uint32(b)+12)
if bv!=0{goto A
}
q=P
u=az
y:if p<q{y=q
z=u
A=1
goto f
}
aA= *_i32(a,uint32(l0)+496)
if u!=0{goto B
}
aF=q
C:aG=1
aH=aF+aG
bw=Fn30786(m,j,aG,q,aH,aA,b+12)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l0)+496)=bw
aI= *_i32(a,uint32(b)+12)
if aI!=0{g=aI
h=d
i=f
goto b
}
U=aH
aJ=u
z:if U<=p{l=d
n=f
goto c
}
y=U
z=aJ
A=2
f:by= *_i32(a,uint32(l0)+496)
bz=int32(*_u8(a,uint32(d+N)))
*_u8(a,uint32(by+p))=uint8(bz)
aK=1
aL=p+aK
aM=N+aK
if aM!=K{ax=A
p=aL
t=y
x=z
N=aM
goto x
}
bA= *_i32(a,uint32(l1)+28)
m.T0[bA].(func(*base.Module,int32))(m,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
aN= *_i32(a,uint32(l1))
if uint32(aN)<uint32(r){e=d
ai=A
k=f
o=aN
aj=K
C=aL
ak=y
al=z
v=av
goto n
}
l=d
n=f
c:aO=3
*_i32(a,uint32(b)+12)=aO
g=aO
h=l
i=n
goto b
h: *_i32(a,uint32(l1))=B+1
a6=int32(*_u8(a,uint32(B)))
if a6==91{goto m
}
goto i
d:aQ=3
*_i32(a,uint32(b)+12)=aQ
g=aQ
h=V
i=0
goto b
A:bC= *_i32(a,uint32(b)+12)
g=bC
h=d
i=f
goto b
s:aP=3
*_i32(a,uint32(b)+12)=aP
g=aP
h=0
i=I
goto b
D:if 9<uint32((D-48)&255){goto E
}
if k!=0{goto F
}
bk= *_i32(a,uint32(l1)+36)
w=m.T0[bk].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if w<0{V=e
goto d
}
bm= *_i32(a,uint32(l1)+32)
m.T0[bm].(func(*base.Module,int32))(m,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(l1)+12)
if bo!=0{ad=b
goto e
}
G= *_i32(a,uint32(l1))
as=G+1
if uint32(r-G)<=uint32(w){V=as
goto d
}
*_i32(a,uint32(l1))=G+w+1
d=as
f=0
s=w
av=v
goto t
o:if D!=93{goto D
}
*_i32(a,uint32(l0)+500)=C
*_i32(a,uint32(l1))=o+1
bb= *_i32(a,uint32(l1)+12)
aR=l0
aS=bb
W=b
X=e
Y=k
Z=j
goto j
p:am=0
goto q
E:H=e
I=k
at=aj
au=v
goto r
F:ar=3
*_i32(a,uint32(b)+12)=ar
g=ar
h=e
i=1
goto b
u:J=s
goto w
B:Q=q
R=aA+27
aB=u
G:S= *_i32(a,uint32(R-3))
aC=8
T=int32(uint32((S^base.I32_rotr(S,int32(16)))&-16711936)>>(uint(aC)%32))^base.I32_rotr(S,aC)
if uint32(L)<uint32(T){l=d
n=f
goto c
}
if L-T<Q{l=d
n=f
goto c
}
aD=(T+3)&-4+Q
aE=aB-1
if aE!=0{Q=aD
R=R+16
aB=aE
goto G
}
aF=aD
goto C
}
func Fn31405(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ai,c,aj,ak,j,d,v,w,x,al,y,z,A,am,B,C int32
var D,an,f,g,h,l,p,q,r,ao,e,E,k,ap,aq,ar int32
var as,at,au,F,s,G,av,H,aw,I,ax,J,K,t,L,n int32
var u,N,O,ay,az,P,b,o,aA,Q,R,S,T,aB,aC,aD int32
var U,aE,V,aF,aG,aH,aI,W,X,Y,Z,aJ,aK,aL,aa,aM int32
var ab,aN,aO,aP,aQ,ac,ad,ae,af,aR,aS,aT,ag,aU,ah,aV int32
var aW,i int32
ai=m.G0
c=ai-16
m.G0=c
aj= *_i32(a,uint32(l0)+4)
if aj!=0{goto d
}
ak= *_i32(a,uint32(l0)+12)
if ak!=1{i=6
goto a
}
j= *_i32(a,uint32(l0))
d=l0+base.B2i32(l1!=0)*36+16
v= *_i32(a,uint32(l2))
w= *_i32(a,uint32(l2)+4)
x=Fn31422(m,d,(v+v>>31+32768)&-65536>>16,(w+w>>31+32768)&-65536>>16,j,c)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if x!=0{i=x
goto a
}
y= *_i32(a,uint32(l2)+8)
z= *_i32(a,uint32(l2)+12)
A=Fn31422(m,d,(y+y>>31+32768)&-65536>>16,(z+z>>31+32768)&-65536>>16,j,c+4)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if A!=0{i=A
goto a
}
B= *_i32(a,uint32(l2)+16)
C= *_i32(a,uint32(l2)+20)
D=Fn31422(m,d,(B+B>>31+32768)&-65536>>16,(C+C>>31+32768)&-65536>>16,j,c+8)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if D!=0{i=D
goto a
}
f= *_i32(a,uint32(c)+8)
g= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
l= *_i32(a,uint32(d)+24)
if l!=0{goto e
}
f:s=l+1
G= *_i32(a,uint32(d)+28)
if uint32(s)<=uint32(G){goto g
}
*_i32(a,uint32(c)+12)=0
H=l&-8+8
aw= *_i32(a,uint32(d)+32)
I=Fn30732(m,j,16,G,H,aw,c+12)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(d)+32)=I
J= *_i32(a,uint32(c)+12)
if J!=0{i=J
goto a
}
*_i32(a,uint32(d)+28)=H
K=I
h:t=0
L=4
n=K+s<<(uint(L)%32)
*_i32(a,uint32(n-L))=t
u=n-16
*_i32(a,uint32(u))=t
N= *_i32(a,uint32(n-12))
if N!=0{goto i
}
P=t
j: *_i32(a,uint32(d)+24)=s
b=u
o=P
c:if uint32(o)<=uint32(h){goto k
}
l:aE= *_i32(a,uint32(b)+8)
V=aE+int32(uint32(h)>>3)
aF=int32(*_u8(a,uint32(V)))
aG=aF|int32(base.Ui32(int32(128))>>(uint(h&7)%32))
*_u8(a,uint32(V))=uint8(aG)
aH= *_i32(a,uint32(b))
if uint32(aH)<=uint32(g){goto m
}
n:aM= *_i32(a,uint32(b)+8)
ab=aM+int32(uint32(g)>>3)
aN=int32(*_u8(a,uint32(ab)))
aO=aN|int32(base.Ui32(int32(128))>>(uint(g&7)%32))
*_u8(a,uint32(ab))=uint8(aO)
aP= *_i32(a,uint32(b))
if uint32(aP)<=uint32(f){goto o
}
p:aU= *_i32(a,uint32(b)+8)
ah=aU+int32(uint32(f)>>3)
aV=int32(*_u8(a,uint32(ah)))
aW=aV|int32(base.Ui32(int32(128))>>(uint(f&7)%32))
*_u8(a,uint32(ah))=uint8(aW)
d:m.G0=c+16
return
a: *_i32(a,uint32(l0)+4)=i
goto d
b:return
e:p=3
q=128
r=7
ao= *_i32(a,uint32(d)+32)
e=ao
E=l
q:k= *_i32(a,uint32(e))
if uint32(h)<uint32(k){goto r
}
s:if uint32(g)<uint32(k){goto t
}
u:if uint32(f)<uint32(k){goto v
}
w:F=E-1
if F!=0{e=e+16
E=F
goto q
}
goto f
r:ap= *_i32(a,uint32(e+8))
aq=int32(*_u8(a,uint32(ap+int32(uint32(h)>>(uint(p)%32)))))
if int32(uint32(q)>>(uint(h&r)%32))&aq!=0{b=e
o=k
goto c
}
goto s
t:ar= *_i32(a,uint32(e+8))
as=int32(*_u8(a,uint32(ar+int32(uint32(g)>>(uint(p)%32)))))
if int32(uint32(q)>>(uint(g&r)%32))&as!=0{b=e
o=k
goto c
}
goto u
v:at= *_i32(a,uint32(e+8))
au=int32(*_u8(a,uint32(at+int32(uint32(f)>>(uint(p)%32)))))
if int32(uint32(q)>>(uint(f&r)%32))&au!=0{b=e
o=k
goto c
}
goto w
g:av= *_i32(a,uint32(d)+32)
K=av
goto h
i:O=int32(uint32(N)>>3)
if O!=0{goto x
}
y:az= *_i32(a,uint32(u))
P=az
goto j
x:ay= *_i32(a,uint32(n-8))
base.MemoryFill(m,ay,int32(0),O)
goto y
k:aA= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+12)=0
Q=3
R=int32(uint32(h+8)>>(uint(Q)%32))
S=int32(uint32(aA)>>(uint(Q)%32))
if uint32(S)<uint32(R){goto z
}
A: *_i32(a,uint32(b))=h+1
goto l
z:T=(R+7)&1073741816
aB= *_i32(a,uint32(b)+8)
aC=Fn30732(m,j,1,S,T,aB,c+12)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(b)+8)=aC
U= *_i32(a,uint32(c)+12)
if U!=0{i=U
goto a
}
*_i32(a,uint32(b)+4)=T<<3
goto A
m:aI= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+12)=0
W=3
X=int32(uint32(g+8)>>(uint(W)%32))
Y=int32(uint32(aI)>>(uint(W)%32))
if uint32(Y)<uint32(X){goto B
}
C: *_i32(a,uint32(b))=g+1
goto n
B:Z=(X+7)&1073741816
aJ= *_i32(a,uint32(b)+8)
aK=Fn30732(m,j,1,Y,Z,aJ,c+12)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
*_i32(a,uint32(b)+8)=aK
aa= *_i32(a,uint32(c)+12)
if aa!=0{i=aa
goto a
}
*_i32(a,uint32(b)+4)=Z<<3
goto C
o:aQ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+12)=0
ac=3
ad=int32(uint32(f+8)>>(uint(ac)%32))
ae=int32(uint32(aQ)>>(uint(ac)%32))
if uint32(ae)<uint32(ad){goto D
}
E: *_i32(a,uint32(b))=f+1
goto p
D:af=(ad+7)&1073741816
aR= *_i32(a,uint32(b)+8)
aS=Fn30732(m,j,1,ae,af,aR,c+12)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(b)+8)=aS
ag= *_i32(a,uint32(c)+12)
if ag!=0{i=ag
goto a
}
*_i32(a,uint32(b)+4)=af<<3
goto E
}
func Fn31656(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,D,b,E,e,F,G,H,I,f,J,K,L,N,O,g int32
var P,Q,R,S,h,T,U,V,W,i,X,Y,Z,aa,ab,ac int32
var j,ad,ae,af,ag,ah,ai,k,aj,ak,al,am,an,ao,l,ap int32
var aq,ar,as,at,au,n,av,aw,ax,o,ay,az,aA,aB,aC,aD int32
var p,aE,aF,aG,q,aH,aI,aJ,aK,r,aL,aM,aN,s,aO,aP int32
var aQ,aR,t,aS,aT,aU,aV,u,aW,aX,aY,aZ,v,a0,a1,d int32
var c,a2,w,a3,a4,x,a5,a6,a7,A,a8,a9,ba,B,bb,bc int32
var bd,be,y,bf,bg,bh,bi,bj,C int32
_,_=G,aI
z=0
D=m.G0
b=D-16
m.G0=b
E= *_i32(a,uint32(l2))
if E<=z{goto d
}
C=z
e:m.G0=b+16
return C
d: *_i32(a,uint32(b)+12)=0
switch l0{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
case 8:goto n
case 9:goto o
case 10:goto p
case 11:goto q
case 12:goto r
case 13:goto s
case 14:goto t
case 15:goto u
case 16:goto v
case 17:goto w
default:}
*_i32(a,uint32(l2))=16
b:bj= *_i32(a,uint32(b)+12)
C=bj
goto e
t:y=Fn34278(m,240)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if y!=0{goto x
}
y:Fn31672(m,b+12,y,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
s:v=Fn34278(m,256)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if v!=0{goto z
}
A:Fn31672(m,b+12,v,l2)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
r:u=Fn34278(m,232)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if u!=0{goto B
}
C:Fn31672(m,b+12,u,l2)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
q:t=Fn34278(m,232)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if t!=0{goto D
}
E:Fn31672(m,b+12,t,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
p:s=Fn34278(m,232)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if s!=0{goto F
}
G:Fn31672(m,b+12,s,l2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
o:r=Fn34278(m,232)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if r!=0{goto H
}
I:Fn31672(m,b+12,r,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
n:q=Fn34278(m,240)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if q!=0{goto J
}
K:Fn31672(m,b+12,q,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
m:p=Fn34278(m,232)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if p!=0{goto L
}
M:Fn31672(m,b+12,p,l2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
u:o=Fn34278(m,232)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if o!=0{goto N
}
O:Fn31672(m,b+12,o,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
l:n=Fn34278(m,232)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if n!=0{goto P
}
Q:Fn31672(m,b+12,n,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
w:l=Fn34278(m,232)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if l!=0{goto R
}
S:Fn31672(m,b+12,l,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
k:k=Fn34278(m,232)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if k!=0{goto T
}
U:Fn31672(m,b+12,k,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
v:j=Fn34278(m,232)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if j!=0{goto V
}
W:Fn31672(m,b+12,j,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
j:i=Fn34278(m,232)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if i!=0{goto X
}
Y:Fn31672(m,b+12,i,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
i:h=Fn34278(m,256)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if h!=0{goto Z
}
aa:Fn31672(m,b+12,h,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
h:g=Fn34278(m,256)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if g!=0{goto ab
}
ac:Fn31672(m,b+12,g,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
g:f=Fn34278(m,256)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if f!=0{goto ad
}
ae:Fn31672(m,b+12,f,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
f:e=Fn34278(m,256)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if e!=0{goto af
}
ag:Fn31672(m,b+12,e,l2)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return 0
af:G=Fn32112(m,e,l1,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto ag
ad:K=Fn32112(m,f,l1,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(K))=25848816
Fn32239(m,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto ae
ab:Q=Fn32112(m,g,l1,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(Q))=25829096
goto ac
Z:U=Fn32112(m,h,l1,l2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(U))=25884908
goto aa
X:Y=Fn33573(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn31666(m,i,Y,l1,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(aa))=25866612
goto Y
V:ae=Fn33573(m,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn31666(m,j,ae,l1,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(ag))=25846032
goto W
T:ak=Fn33573(m,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn31666(m,k,ak,l1,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(am))=25845784
goto U
R:aq=Fn33573(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn31666(m,l,aq,l1,l2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(as))=25848044
goto S
P:Fn32187(m,n,l1,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto Q
N:az=Fn33573(m,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn31666(m,o,az,l1,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(aB))=25846280
goto O
L:Fn32149(m,p,l1,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto M
J:aI=Fn31763(m,q,l1,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto K
H:Fn32173(m,r,l1,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto I
F:aP=Fn31804(m,s,l1,l2)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(aP))=25836684
goto G
D:aT=Fn31804(m,t,l1,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(aT))=25841560
goto E
B:aX=Fn31804(m,u,l1,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(aX))=25841808
goto C
z:a1=m.G0
d=a1-16
m.G0=d
c=Fn32112(m,v,l1,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(c))=25848512
w=0
*_i32(a,uint32(d)+12)=w
a3=Fn34420(m,l1,8436085,w,w,d+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
x=0
a5=Fn34420(m,l1,8836553,x,x,d+12)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a3!=x-a5{goto c
}
a7= *_i32(a,uint32(d)+12)
if 0<a7{goto c
}
A=int32(*_u16(a,uint32(c)+141))
if 2==int32(uint32(A)>>3)&15{goto c
}
a8=A&65415|16
*_u16(a,uint32(c)+141)=uint16(a8)
a9=int32(*_u8(a,uint32(c)+140))
ba=a9&253
*_u8(a,uint32(c)+140)=uint8(ba)
c:B=4
bb=int32(*_u8(a,uint32(c)+143))
if B!=bb{goto ah
}
ai:m.G0=d+16
goto A
ah: *_u8(a,uint32(c)+143)=uint8(B)
bc=int32(*_u8(a,uint32(c)+140))
bd=bc&253
*_u8(a,uint32(c)+140)=uint8(bd)
goto ai
x:bg=Fn31763(m,y,l1,l2)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(bg))=25837108
goto y
}
func Fn32824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,i,b,Y,j,t,Z,aa,ab,u,v,w,ac,c,ad,x int32
var y,e,l,z,A,ae,n,o,af,B,ag,ah,C,D,ai,E int32
var F,aj,ak,al,G,H,am,an,ao,ap,f,I,g,J,K,aq int32
var p,L,N,ar,as,O,d,P,at,q,Q,R,S,au,av,aw int32
var ax,ay,az,T,r,aA,s,aB,U,V,aC,aD,aE,W,X,aF int32
var aG,aH,aI int32
var h,aJ,aK int64
k=0
i=m.G0
b=i+ -64
m.G0=b
Y=int32(*_u16(a,uint32(l1)+4))
if uint32(Y)<=31{goto g
}
Z=1
*_u8(a,uint32(l4))=uint8(Z)
if l3&512!=0{goto h
}
aa= *_i32(a,uint32(l2))
ab= *_i32(a,uint32(aa)+8)
u=ab
i: *_i32(a,uint32(b)+60)=u
*_i32(a,uint32(b)+56)=l2
*_i32(a,uint32(b)+52)=l1
*_i64(a,uint32(b)+44)=0
v=0
*_u8(a,uint32(b)+28)=uint8(v)
*_i32(a,uint32(b)+24)=3
*_i32(a,uint32(b)+16)=25863196
*_i32(a,uint32(b)+12)=25863172
*_i32(a,uint32(b)+20)=i+ -32
w=i+ -52
ac=m.G0
c=ac-48
m.G0=c
ad= *_i32(a,uint32(l1)+8)
x=int32(*_i16(a,uint32(l1)+4))
if x<v{goto j
}
y=x>>5
k:if y==0{goto a
}
e=0
l=k
z=k
A=k
l:if e<0{goto a
}
if e!=0{goto m
}
ai= *_i32(a,uint32(l1)+8)
E=int32(*_i16(a,uint32(l1)+4))
if E<0{goto n
}
F=E>>5
o:if F<=0{goto a
}
b: *_i32(a,uint32(c)+20)=z
*_i32(a,uint32(c)+16)=e
*_i32(a,uint32(c)+28)=A
*_i32(a,uint32(c)+24)=l
aJ= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c))=aJ
aK= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+8)=aK
Fn32357(m,c+32,c,l1,l5)
a=m.M
aj= *_i32(a,uint32(l5))
if 0<aj{goto a
}
ak= *_i32(a,uint32(c)+40)
al= *_i32(a,uint32(c)+32)
G= *_i32(a,uint32(c)+44)
H= *_i32(a,uint32(c)+36)
am= *_i32(a,uint32(w))
an= *_i32(a,uint32(am)+8)
m.T0[an].(func(*base.Module,int32,int32,int32,int32))(m,w,G,H,l5)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
ap= *_i32(a,uint32(l5))
if ap<=0{e=al
l=ak
z=H
A=G
goto l
}
a:m.G0=c+48
f= *_i32(a,uint32(b)+52)
I= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l0))=25862932
g=i+ -44
J= *_i32(a,uint32(g))
*_i32(a,uint32(l0)+4)=J
K= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l0)+8)=K
aq=int32(*_u8(a,uint32(g)+8))
*_u8(a,uint32(l0)+12)=uint8(aq)
p=i+ -32
if p==J{goto p
}
ar=0
*_u8(a,uint32(g)+8)=uint8(ar)
*_i32(a,uint32(g)+4)=3
*_i32(a,uint32(g))=p
q: *_i32(a,uint32(l0)+28)=I
r: *_i32(a,uint32(l0))=25863940
as= *_i32(a,uint32(f)+8)
O=int32(*_i16(a,uint32(f)+4))
d=l0+32
P=0
*_u8(a,uint32(d)+8)=uint8(P)
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=l0+42
at= *_i32(a,uint32(l5))
if P<at{goto d
}
if O<0{goto s
}
q=O>>5
t:if q<4{goto d
}
Q=1
R=q+Q
S=Fn34278(m,R<<(uint(Q)%32))
a=m.M
au=m.ExcPending
if au!=0{goto c
}
if S==0{goto d
}
av=int32(*_u8(a,uint32(d)+8))
if av!=0{goto u
}
v:ay=1
*_u8(a,uint32(d)+8)=uint8(ay)
*_i32(a,uint32(d)+4)=R
*_i32(a,uint32(d))=S
d:az= *_i32(a,uint32(l5))
if az<=0{goto w
}
x: *_i32(a,uint32(b)+16)=25863196
*_i32(a,uint32(b)+12)=25863172
aG=int32(*_u8(a,uint32(b)+28))
if aG!=0{goto y
}
e:m.G0=b- -64
return
g:h=0
*_i64(a,uint32(l0))=h
j=0
*_u8(a,uint32(l4))=uint8(j)
*_i64(a,uint32(l0)+8)=h
*_i64(a,uint32(l0)+16)=h
*_i64(a,uint32(l0)+24)=h
*_i64(a,uint32(l0)+32)=h
*_i64(a,uint32(l0)+40)=h
*_i32(a,uint32(l0)+48)=j
*_i32(a,uint32(l0)+28)=j
*_u8(a,uint32(l0)+12)=uint8(j)
*_i32(a,uint32(l0)+8)=3
*_i32(a,uint32(l0)+4)=l0+16
*_i32(a,uint32(l0))=25862932
t=0
*_u16(a,uint32(l0)+42)=uint16(t)
*_u8(a,uint32(l0)+40)=uint8(t)
*_i32(a,uint32(l0)+36)=4
*_i32(a,uint32(l0))=25863940
*_i32(a,uint32(l0)+32)=l0+42
goto e
h:u=0
goto i
j:y=ad
goto k
m:switch l{case 0:default:goto b
case 2:goto z
}
ah= *_i32(a,uint32(l1)+8)
C=int32(*_i16(a,uint32(l1)+4))
if C<0{goto A
}
D=C>>5
B:if e<D{goto b
}
goto a
z:ae= *_i32(a,uint32(l1)+8)
n=int32(*_i16(a,uint32(l1)+4))
if n<0{goto C
}
o=n>>5
D:if uint32(o)<=uint32(e){goto b
}
if e!=o-1{goto b
}
af= *_i32(a,uint32(l1)+16)
if n&2!=0{goto E
}
B=af
F:ag=int32(*_u16(a,uint32(e<<1+B)))
if ag!=39{goto b
}
goto a
C:o=ae
goto D
E:B=l1+6
goto F
A:D=ah
goto B
n:F=ai
goto o
c:return
p:L=l0+16
*_i32(a,uint32(l0)+4)=L
N=K<<2
if N==0{goto q
}
base.MemoryCopy(m,L,p,N)
*_i32(a,uint32(l0)+28)=I
goto r
s:q=as
goto t
u:aw= *_i32(a,uint32(d))
Fn34280(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
goto v
w:T=int32(*_u16(a,uint32(f)+4))
r=base.I32_extend16_s(T)
if T&17!=0{s=0
goto f
}
if r&2!=0{s=f+6
goto f
}
aA= *_i32(a,uint32(f)+16)
s=aA
f:aB= *_i32(a,uint32(f)+8)
if r<0{goto G
}
U=r>>5
H:V=U<<1
if V!=0{goto I
}
J:aD= *_i32(a,uint32(d))
aE= *_i32(a,uint32(f)+8)
W=int32(*_i16(a,uint32(f)+4))
if W<0{goto K
}
X=W>>5
L:aF=0
*_u16(a,uint32(aD+X<<1))=uint16(aF)
goto x
G:U=aB
goto H
I:aC= *_i32(a,uint32(d))
base.MemoryCopy(m,aC,s,V)
goto J
K:X=aE
goto L
y:aH= *_i32(a,uint32(b)+20)
Fn34280(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
goto e
goto e
}
func Fn34090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,b,O,q,P,r,k,Q,R,S,s,T,U,t,V,c int32
var W,X,Y,Z,aa,u,v,ab,w,ac,x,ad,ae,af,l,ag int32
var ah,d,j,ai,aj,y,ak,al,z,am,n,A,B,an,C,ao int32
var e,ap,aq,D,E,F,ar,G,o,as,at,au,p,av,aw,ax int32
var ay,az,aA,aB,aC,aD,H,aE,aF,aG,aH,I,f,aI,J,aJ int32
var aK,aL,aM,aN,g,aO,aP,aQ,aR,aS,aT,aU,aV,K,aW,h int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,L,i int32
var a6 int64
_,_,_,_,_,_,_,_,_,_,_=Z,ax,az,aB,aK,aM,aQ,aS,aZ,a1,a3
N=m.G0
b=N-528
m.G0=b
O= *_i32(a,uint32(l1))
switch O{case 0,1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
default:}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+528
return i
d:L=0
*_i32(a,uint32(l2))=L
i=L
goto b
c:i=0
goto b
n: *_i32(a,uint32(l3))=7
goto c
o: *_i32(a,uint32(l3))=7
goto c
g:aU=Fn34069(m,b+16,l3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
K=Fn35514(m,b+460,l1+4)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
h=Fn34278(m,148)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if h!=0{goto p
}
*_i32(a,uint32(l3))=7
q: *_i32(a,uint32(l2))=h
a3=Fn35521(m,K)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn34070(m,aU)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto c
h:g=Fn34278(m,148)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if g!=0{goto r
}
*_i32(a,uint32(l3))=7
goto d
k:x=Fn34278(m,24)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if x==0{goto n
}
ae= *_i32(a,uint32(l1)+76)
af= *_i32(a,uint32(ae)+4)
l=Fn35871(m,x,20621,0,af,l3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l3))
if 0<ah{goto e
}
d=1
j=0
s:ai= *_i32(a,uint32(l1)+76)
aj= *_i32(a,uint32(ai)+4)
if aj<=j{goto t
}
y=Fn34278(m,84)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if y!=0{goto u
}
*_i32(a,uint32(l3))=7
e:aF= *_i32(a,uint32(l))
aG= *_i32(a,uint32(aF)+4)
m.T0[aG].(func(*base.Module,int32))(m,l)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto c
m:v= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(b)+524)=v
ab= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+4)=v
w=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,l0,b+4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if w!=0{i=w
goto b
}
*_i32(a,uint32(l3))=7
goto c
l:c=Fn34278(m,148)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c!=0{goto v
}
*_i32(a,uint32(l3))=7
goto d
i:s= *_i32(a,uint32(l1)+76)
T= *_i32(a,uint32(s))
U= *_i32(a,uint32(T)+12)
t=m.T0[U].(func(*base.Module,int32)int32)(m,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if t!=0{i=t
goto b
}
*_i32(a,uint32(l3))=7
goto c
j:q=Fn34278(m,84)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if q==0{goto o
}
r= *_i32(a,uint32(l1)+76)
k=Fn34166(m,q,l0,0)
a=m.M
Q=m.ExcPending
if Q==0{R=0
*_u8(a,uint32(k)+80)=uint8(R)
*_i32(a,uint32(k)+76)=r
*_i32(a,uint32(k))=25891384
S= *_i32(a,uint32(r+4)+1040)
*_i32(a,uint32(k)+72)=S
i=k
goto b
}
a:return 0
v:X= *_i32(a,uint32(l1)+72)
Y=2
*_u16(a,uint32(c)+8)=uint16(Y)
*_i32(a,uint32(c)+4)=26254004
Z=Fn35514(m,c+68,l1+4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i64(a,uint32(c)+140)=0
*_i32(a,uint32(c)+136)=X
u=0
*_i32(a,uint32(c)+132)=u
*_i32(a,uint32(l2))=c
i=u
goto b
t:I=0
*_i32(a,uint32(l)+16)=I
f=Fn34278(m,148)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if f!=0{goto w
}
*_i32(a,uint32(l3))=7
goto d
u:al=2
*_u16(a,uint32(b)+464)=uint16(al)
*_i32(a,uint32(b)+460)=26254004
z=0
am=int32(*(*uint16)(unsafe.Add(a,_consts[132])))
if am!=0{goto x
}
C=z
y: *_i32(a,uint32(b)+20)=C
*_i32(a,uint32(b)+16)=25890010
a6= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=a6
Fn35561(m,b+460,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=b+396
ap=2
*_u16(a,uint32(e)+4)=uint16(ap)
*_i32(a,uint32(e))=26254004
if uint32(d)<=65535{goto z
}
if 1114111<uint32(d){goto A
}
aq=int32(uint32(d)>>10)-10304
*_u16(a,uint32(e)+6)=uint16(aq)
D=d&1023| -9216
E=8
F=66
B: *_u16(a,uint32(e+E))=uint16(D)
*_u16(a,uint32(e)+4)=uint16(F)
A:Fn35501(m,b+16,b+460,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
G= *_i32(a,uint32(l1)+76)
o=0
if j<o{p=o
goto f
}
as= *_i32(a,uint32(G)+4)
if as<=j{p=o
goto f
}
at= *_i32(a,uint32(G)+12)
au= *_i32(a,uint32(at+j<<2))
p=au
f:av=Fn34075(m,y,b+16,p,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35521(m,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35521(m,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn35521(m,b+460)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn35879(m,l,av,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
H=1
aE= *_i32(a,uint32(l3))
if aE<=0{d=d+H
j=j+H
goto s
}
goto e
x:n=25890012
A=z
C:B=A+1
an=int32(*_u16(a,uint32(n)))
if an!=0{n=n+2
A=B
goto C
}
C=B
goto y
z:D=d
E=6
F=34
goto B
w:J=4
aJ= *_i32(a,uint32(l1)+72)
aK=Fn35514(m,f+J,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn35514(m,f+68,l1+J)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i64(a,uint32(f)+140)=4294967296
*_i32(a,uint32(f)+136)=aJ
*_i32(a,uint32(f)+132)=l
*_i32(a,uint32(l2))=f
i=I
goto b
r:aP= *_i32(a,uint32(l1)+68)
aQ=Fn35514(m,g+4,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn35514(m,g+68,l1+4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(g)+144)=2
*_i32(a,uint32(g)+140)=aP
*_i64(a,uint32(g)+132)=0
*_i32(a,uint32(l2))=g
goto c
p:aY= *_i32(a,uint32(l1))
aZ=Fn35514(m,h+4,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn35514(m,h+68,K)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(h)+144)=2
*_i32(a,uint32(h)+140)=base.B2i32(aY==1)
*_i64(a,uint32(h)+132)=0
goto q
}
func Fn34907(m*base.Module,l0 int32)int32{b:=m.M
var c,af,d,C,ag,D,e,E,ah,F,G,f,g,ai,h,H int32
var aj,I,i,J,ak,K,L,j,k,al,l,N,am,O,n,an int32
var o,P,ao,Q,p,R,ap,S,T,q,r,aq,s,U,ar,V int32
var t,W,as,X,Y,u,v,at,w,Z,au,aa,x,av,y,ab int32
var aw,ac,z,ax,A,ad,ay,ae,B,a int32
c=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if c==122{a=1
goto a
}
if c==101{goto c
}
if 97<=base.I32_extend8_s(c){goto d
}
switch c-65{case 0:goto e
default:case 4:goto f
case 7:goto g
case 11:goto h
case 13:goto i
case 19:goto j
}
b:a=1
a:return a
c:af=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if af&223!=76{goto b
}
d=4
C=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if C&223==76{goto k
}
D=C
l:e=D&255
if e==0{a=d
goto a
}
if e==45{a=d
goto a
}
if e!=95{goto b
}
a=d
goto a
k:ag=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
D=ag
goto l
d:switch c-97{case 0:goto m
default:goto b
case 7:case 11:goto n
case 13:goto o
case 19:goto p
}
an=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if an&223!=89{goto b
}
o=6
P=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if P&223==69{goto q
}
Q=P
r:p=Q&255
if p==0{a=o
goto a
}
if p==45{a=o
goto a
}
if p!=95{goto b
}
a=o
goto a
o:al=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if al&223!=76{goto b
}
l=5
N=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if N&223==68{goto s
}
O=N
t:n=O&255
if n==0{a=l
goto a
}
if n==45{a=l
goto a
}
if n!=95{goto b
}
a=l
goto a
n:J=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if J&223!=73{goto u
}
ak=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
K=ak
L=l0+3
v:if K&223!=84{goto b
}
j=3
k=int32(*(*uint8)(unsafe.Add(b,uint32(L))))
if k==0{a=j
goto a
}
if k==45{a=j
goto a
}
if k!=95{goto b
}
a=j
goto a
m:ai=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if ai&223!=90{goto b
}
h=2
H=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if H&223==69{goto w
}
I=H
x:i=I&255
if i==0{a=h
goto a
}
if i==45{a=h
goto a
}
if i!=95{goto b
}
a=h
goto a
p:E=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if E&223!=85{goto y
}
ah=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
F=ah
G=l0+3
z:if F&223!=82{goto b
}
f=2
g=int32(*(*uint8)(unsafe.Add(b,uint32(G))))
if g==0{a=f
goto a
}
if g==45{a=f
goto a
}
if g!=95{goto b
}
a=f
goto a
y:F=E
G=l0+2
goto z
w:aj=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
I=aj
goto x
u:K=J
L=l0+2
goto v
s:am=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
O=am
goto t
q:ao=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
Q=ao
goto r
g:ax=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if ax&223!=89{goto b
}
A=6
ad=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if ad&223==69{goto A
}
ae=ad
B:B=ae&255
if B==0{a=A
goto a
}
if B==45{a=A
goto a
}
if B==95{a=A
goto a
}
goto b
i:av=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if av&223!=76{goto b
}
y=5
ab=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if ab&223==68{goto C
}
ac=ab
D:z=ac&255
if z==0{a=y
goto a
}
if z==45{a=y
goto a
}
if z!=95{goto b
}
a=y
goto a
f:at=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if at&223!=76{goto b
}
w=4
Z=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if Z&223==76{goto E
}
aa=Z
F:x=aa&255
if x==0{a=w
goto a
}
if x==45{a=w
goto a
}
if x!=95{goto b
}
a=w
goto a
h:W=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if W&223!=73{goto G
}
as=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
X=as
Y=l0+3
H:if X&223!=84{goto b
}
u=3
v=int32(*(*uint8)(unsafe.Add(b,uint32(Y))))
if v==0{a=u
goto a
}
if v==45{a=u
goto a
}
if v!=95{goto b
}
a=u
goto a
e:aq=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if aq&223!=90{goto b
}
s=2
U=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
if U&223==69{goto I
}
V=U
J:t=V&255
if t==0{a=s
goto a
}
if t==45{a=s
goto a
}
if t!=95{goto b
}
a=s
goto a
j:R=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+1)))
if R&223!=85{goto K
}
ap=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+2)))
S=ap
T=l0+3
L:if S&223!=82{goto b
}
q=2
r=int32(*(*uint8)(unsafe.Add(b,uint32(T))))
if r==0{a=q
goto a
}
if r==45{a=q
goto a
}
if r!=95{goto b
}
a=q
goto a
K:S=R
T=l0+2
goto L
I:ar=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
V=ar
goto J
G:X=W
Y=l0+2
goto H
E:au=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
aa=au
goto F
C:aw=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
ac=aw
goto D
A:ay=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+3)))
ae=ay
goto B
}
func Fn35382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c4,b,Q,c5,ba,bb,R,r,bc,bd,be,bf,S,T,c6,U int32
var bg,V,W,l,bh,j,bi,bj,n,e,bk,bl,X,bm,s,c7 int32
var Y,c8,bn,bo,bp,t,Z,aa,bq,br,ab,ac,bs,bt,bu,u int32
var ad,bv,c9,bw,ae,af,bx,by,ag,bz,bA,bB,v,ah,w,bC int32
var ai,bD,aj,bE,da,ak,db,dc,dd,bF,f,x,bG,al,de,df int32
var dg,dh,bH,di,o,bI,dj,dk,k,bJ,bK,am,g,bL,bM,an int32
var bN,y,dl,ao,dm,bO,bP,bQ,z,ap,aq,bR,bS,ar,as,bT int32
var bU,bV,A,at,bW,dn,bX,au,av,bY,bZ,aw,b0,b1,b2,B int32
var ax,C,b3,ay,b4,az,b5,do,aA,dp,dq,dr,b6,d,aB,b7 int32
var p,b8,D,ds,dt,q,b9,ca,cb,cc,cd,aC,h,ce,cf,aD int32
var cg,E,du,aE,dv,ch,ci,cj,F,aF,aG,ck,cl,aH,aI,cm int32
var cn,co,G,aJ,cp,dw,cq,aK,aL,cr,cs,aM,ct,cu,cv,H int32
var aN,I,cw,aO,cx,aP,cy,dx,aQ,dy,dz,dA,cz,aR,cA,aS int32
var cB,dB,dC,J,aT,cC,dD,cD,cE,aU,cF,aV,i,cG,cH,aW int32
var cI,K,dE,aX,dF,cJ,cK,cL,L,aY,aZ,cM,cN,a0,a1,cO int32
var cP,cQ,N,a2,cR,dG,cS,a3,a4,cT,cU,a5,cV,cW,cX,O int32
var a6,P,cY,a7,cZ,a8,c0,dH,a9,c1,dI,dJ,c2,c3,c int32
_=c6
c4=m.G0
b=c4-208
m.G0=b
Q=int32(uint32(l1)>>5)
c5= *_i32(a,uint32(l0)+4)
ba=l0+c5
bb=ba+2
R=int32(*_u16(a,uint32(ba)))
if uint32(R)<=1{goto v
}
r=Q&65535
bc=R
bd=0
be=0
bf=R
w:S=int32(uint32(bd+bf)>>1)
T=int32(*_u16(a,uint32(bb+S*6)))
c6=base.B2i32(uint32(r)<uint32(T))
if uint32(r)<uint32(T){goto x
}
U=bc
y:bg=U&65535
if uint32(r)<uint32(T){goto z
}
V=S
A:W=V&65535
if W<bg-1{bc=U
bd=W
be=V
bf=bg
goto w
}
l=r
bh=W*6
B:j=bh+bb
if l5!=2{goto C
}
bi=int32(*_u16(a,uint32(j)))
if uint32(bi)<=uint32(l){goto D
}
bj=bi<<5
if bj<l2{goto E
}
n=l2
F:if l3==0{f=n
goto d
}
if n<=l1{f=n
goto d
}
e=l1
G:if e<64976{goto k
}
bk=30
if uint32(e)<65008{s=bk
goto f
}
if 1114111<uint32(e){goto k
}
bl=65534
if e&bl==bl{s=bk
goto f
}
k:X=Fn34915(m,e)
a=m.M
if X==18{goto H
}
if 32<uint32(X){Y=8707918
goto I
}
s=X
f:c7= *_i32(a,uint32(s<<2)+uint32(_consts[133]))
Y=c7
I:c8=60
*_u8(a,uint32(b))=uint8(c8)
bn=b+1
bo=199
bp=int32(*_u8(a,uint32(Y)))
if bp!=0{goto J
}
u=bn
ad=bo
bv=3
K:if ad&65535!=0{goto L
}
ae=u
af=0
M:if e!=0{goto N
}
v=4
O:if af&65535==0{goto l
}
ah=e
w=v
bC=af
P:ai=ah&15
if uint32(ai)<10{goto Q
}
bD=ai+55
R: *_u8(a,uint32(w+(ae-1)))=uint8(bD)
aj=bC-1
bE=ah>>4
if base.B2i32(bE==0)&base.B2i32(w<2)!=0{goto S
}
if aj&65535!=0{ah=bE
w=w-1
bC=aj
goto P
}
S:if aj&65535==0{goto l
}
da=62
*_u8(a,uint32(ae+v))=uint8(da)
l:ak=(v+bv)&65535
db=0
*_u8(a,uint32(b+ak))=uint8(db)
if ak!=0{goto T
}
U:bF=e+1
if n!=bF{e=bF
goto G
}
f=n
d:x=l2-1
bG=int32(uint32(x)>>5)
al=bG&65535
if al==l{goto V
}
dh= *_i32(a,uint32(l0)+4)
bH=l0+dh
di=int32(*_u16(a,uint32(bH)))
o=bH+di*6+2
bI=int32(*_u16(a,uint32(j)))
if bI==l{goto W
}
if uint32(l)<=uint32(bI){d=j
goto b
}
k=j+6
if uint32(o)<=uint32(k){d=k
goto b
}
if l5!=2{d=k
goto b
}
bJ=int32(*_u16(a,uint32(k)))
if uint32(bJ)<=uint32(l){d=k
goto b
}
if l3==0{d=k
goto b
}
bK=bJ<<5
if bK<l2{goto X
}
am=l2
Y:if am<=f{d=k
goto b
}
g=f
Z:if g<64976{goto m
}
bL=30
if uint32(g)<65008{y=bL
goto g
}
if 1114111<uint32(g){goto m
}
bM=65534
if g&bM==bM{y=bL
goto g
}
m:an=Fn34915(m,g)
a=m.M
if an==18{goto aa
}
if 32<uint32(an){ao=8707918
goto ab
}
y=an
g:dl= *_i32(a,uint32(y<<2)+uint32(_consts[133]))
ao=dl
ab:dm=60
*_u8(a,uint32(b))=uint8(dm)
bO=b+1
bP=199
bQ=int32(*_u8(a,uint32(ao)))
if bQ!=0{goto ac
}
A=bO
at=bP
bW=3
ad:if at&65535!=0{goto ae
}
au=A
av=0
af:if g!=0{goto ag
}
B=4
ah:if av&65535==0{goto n
}
ax=g
C=B
b3=av
ai:ay=ax&15
if uint32(ay)<10{goto aj
}
b4=ay+55
ak: *_u8(a,uint32(C+(au-1)))=uint8(b4)
az=b3-1
b5=ax>>4
if base.B2i32(b5==0)&base.B2i32(C<2)!=0{goto al
}
if az&65535!=0{ax=b5
C=C-1
b3=az
goto ai
}
al:if az&65535==0{goto n
}
do=62
*_u8(a,uint32(au+B))=uint8(do)
n:aA=(B+bW)&65535
dp=0
*_u8(a,uint32(b+aA))=uint8(dp)
if aA!=0{goto am
}
an:b6=g+1
if am!=b6{g=b6
goto Z
}
d=k
b:if uint32(o)<=uint32(d){J=f
aT=d
goto h
}
aB=int32(*_u16(a,uint32(d)))
if uint32(aB)<uint32(al){goto ao
}
cA=f
aS=d
cB=aB
ap:if cB!=bG&65535{J=cA
aT=aS
goto h
}
dB=Fn35383(m,l0,aS,x&-32,x,l3,l4,l5)
a=m.M
dC=m.ExcPending
if dC!=0{goto c
}
c=dB
a:m.G0=b+208
return c
v:l=Q&65535
bh=0
goto B
x:U=S
goto y
z:V=be
goto A
o:if l3==0{goto aq
}
cF=1114112
if cF<=l2{goto ar
}
aV=l2
as:if aV<=aU{goto at
}
i=aU
au:if i<64976{goto p
}
cG=30
if uint32(i)<65008{K=cG
goto i
}
if 1114111<uint32(i){goto p
}
cH=65534
if i&cH==cH{K=cG
goto i
}
p:aW=Fn34915(m,i)
a=m.M
if aW==18{goto av
}
if 32<uint32(aW){aX=8707918
goto aw
}
K=aW
i:dE= *_i32(a,uint32(K<<2)+uint32(_consts[133]))
aX=dE
aw:dF=60
*_u8(a,uint32(b))=uint8(dF)
cJ=b+1
cK=199
cL=int32(*_u8(a,uint32(aX)))
if cL!=0{goto ax
}
N=cJ
a2=cK
cR=3
ay:if a2&65535!=0{goto az
}
a3=N
a4=0
aA:if i!=0{goto aB
}
O=4
aC:if a4&65535==0{goto q
}
a6=i
P=O
cY=a4
aD:a7=a6&15
if uint32(a7)<10{goto aE
}
cZ=a7+55
aF: *_u8(a,uint32(P+(a3-1)))=uint8(cZ)
a8=cY-1
c0=a6>>4
if base.B2i32(c0==0)&base.B2i32(P<2)!=0{goto aG
}
if a8&65535!=0{a6=c0
P=P-1
cY=a8
goto aD
}
aG:if a8&65535==0{goto q
}
dH=62
*_u8(a,uint32(a3+O))=uint8(dH)
q:a9=(O+cR)&65535
c1=0
*_u8(a,uint32(b+a9))=uint8(c1)
if a9==c1{goto r
}
dI=m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l4,i,2,b,a9)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto c
}
if dI!=0{goto r
}
c=0
goto a
aH:c=0
goto a
C:f=l1
goto d
D:f=l1
goto d
E:n=bj
goto F
H:if e&-1024==55296{goto aI
}
bm=32
aJ:s=bm
goto f
aI:bm=31
goto aJ
J:t=bn
Z=bo
aa=1
bq=bp
aK:if Z&65535!=0{goto aL
}
ab=t
ac=0
aM:bs=1
bt=aa+bs
bu=int32(*_u8(a,uint32(Y+bt&65535-bs)))
if bu!=0{t=ab
Z=ac
aa=bt
bq=bu
goto aK
}
u=ab
ad=ac
bv=aa+3
goto K
aL: *_u8(a,uint32(t))=uint8(bq)
br=1
ab=t+br
ac=Z-br
goto aM
L:c9=45
*_u8(a,uint32(u))=uint8(c9)
bw=1
ae=u+bw
af=ad-bw
goto M
N:bx=0
by=e
aN:ag=bx+1
bz=by>>4
if bz!=0{bx=ag
by=bz
goto aN
}
bA=4
if uint32(ag)<=uint32(bA){goto aO
}
bB=ag
aP:v=bB
goto O
aO:bB=bA
goto aP
Q:bD=ai|48
goto R
T:dc=m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l4,e,2,b,ak)
a=m.M
dd=m.ExcPending
if dd!=0{goto c
}
if dc==0{goto aH
}
goto U
c:return 0
aQ:if l5==2{aU=f
goto o
}
c=1
goto a
V:de=int32(*_u16(a,uint32(j)))
if de!=Q&65535{goto aQ
}
df=Fn35383(m,l0,j,f,x,l3,l4,l5)
a=m.M
dg=m.ExcPending
if dg!=0{goto c
}
c=df
goto a
aR:d=j+6
goto b
W:if f&31==0{d=j
goto b
}
dj=Fn35383(m,l0,j,f,l<<5|31,l3,l4,l5)
a=m.M
dk=m.ExcPending
if dk!=0{goto c
}
if dj!=0{goto aR
}
c=0
goto a
X:am=bK
goto Y
aS:c=0
goto a
aa:if g&-1024==55296{goto aT
}
bN=32
aU:y=bN
goto g
aT:bN=31
goto aU
ac:z=bO
ap=bP
aq=1
bR=bQ
aV:if ap&65535!=0{goto aW
}
ar=z
as=0
aX:bT=1
bU=aq+bT
bV=int32(*_u8(a,uint32(ao+bU&65535-bT)))
if bV!=0{z=ar
ap=as
aq=bU
bR=bV
goto aV
}
A=ar
at=as
bW=aq+3
goto ad
aW: *_u8(a,uint32(z))=uint8(bR)
bS=1
ar=z+bS
as=ap-bS
goto aX
ae:dn=45
*_u8(a,uint32(A))=uint8(dn)
bX=1
au=A+bX
av=at-bX
goto af
ag:bY=0
bZ=g
aY:aw=bY+1
b0=bZ>>4
if b0!=0{bY=aw
bZ=b0
goto aY
}
b1=4
if uint32(aw)<=uint32(b1){goto aZ
}
b2=aw
a0:B=b2
goto ah
aZ:b2=b1
goto a0
aj:b4=ay|48
goto ak
am:dq=m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l4,g,2,b,aA)
a=m.M
dr=m.ExcPending
if dr!=0{goto c
}
if dq==0{goto aS
}
goto an
h:cC=1
if l5!=2{c=cC
goto a
}
if aT!=o{c=cC
goto a
}
dD=int32(*_u16(a,uint32(o-6)))
cD=dD<<5+32
if J<cD{goto a1
}
cE=J
a2:aU=cE
goto o
ao:b7=0
p=d
b8=aB
a3:D=b8<<5
ds=Fn35383(m,l0,p,D,D|31,l3,l4,l5)
a=m.M
dt=m.ExcPending
if dt!=0{goto c
}
if ds==0{c=b7
goto a
}
q=p+6
if uint32(o)<=uint32(q){J=D
aT=q
goto h
}
if l5!=2{goto e
}
b9=int32(*_u16(a,uint32(p)+6))
ca=int32(*_u16(a,uint32(p)))
if uint32(b9)<=uint32(ca+1){goto e
}
if l3==0{goto e
}
cb=5
cc=ca<<(uint(cb)%32)+32
cd=b9<<(uint(cb)%32)
if cd<l2{goto a4
}
aC=l2
a5:if aC<=cc{goto e
}
h=cc
a6:if h<64976{goto s
}
ce=30
if uint32(h)<65008{E=ce
goto j
}
if 1114111<uint32(h){goto s
}
cf=65534
if h&cf==cf{E=ce
goto j
}
s:aD=Fn34915(m,h)
a=m.M
if aD==18{goto a7
}
if 32<uint32(aD){aE=8707918
goto a8
}
E=aD
j:du= *_i32(a,uint32(E<<2)+uint32(_consts[133]))
aE=du
a8:dv=60
*_u8(a,uint32(b))=uint8(dv)
ch=b+1
ci=199
cj=int32(*_u8(a,uint32(aE)))
if cj!=0{goto a9
}
G=ch
aJ=ci
cp=3
ba:if aJ&65535!=0{goto bb
}
aK=G
aL=0
bc:if h!=0{goto bd
}
H=4
be:if aL&65535==0{goto t
}
aN=h
I=H
cw=aL
bf:aO=aN&15
if uint32(aO)<10{goto bg
}
cx=aO+55
bh: *_u8(a,uint32(I+(aK-1)))=uint8(cx)
aP=cw-1
cy=aN>>4
if base.B2i32(cy==0)&base.B2i32(I<2)!=0{goto bi
}
if aP&65535!=0{aN=cy
I=I-1
cw=aP
goto bf
}
bi:if aP&65535==0{goto t
}
dx=62
*_u8(a,uint32(aK+H))=uint8(dx)
t:aQ=(H+cp)&65535
dy=0
*_u8(a,uint32(b+aQ))=uint8(dy)
if aQ!=0{goto bj
}
bk:cz=h+1
if aC!=cz{h=cz
goto a6
}
e:aR=int32(*_u16(a,uint32(q)))
if uint32(aR)<uint32(al){p=q
b8=aR
goto a3
}
cA=D
aS=q
cB=aR
goto ap
a4:aC=cd
goto a5
a7:if h&-1024==55296{goto bl
}
cg=32
bm:E=cg
goto j
bl:cg=31
goto bm
a9:F=ch
aF=ci
aG=1
ck=cj
bn:if aF&65535!=0{goto bo
}
aH=F
aI=0
bp:cm=1
cn=aG+cm
co=int32(*_u8(a,uint32(aE+cn&65535-cm)))
if co!=0{F=aH
aF=aI
aG=cn
ck=co
goto bn
}
G=aH
aJ=aI
cp=aG+3
goto ba
bo: *_u8(a,uint32(F))=uint8(ck)
cl=1
aH=F+cl
aI=aF-cl
goto bp
bb:dw=45
*_u8(a,uint32(G))=uint8(dw)
cq=1
aK=G+cq
aL=aJ-cq
goto bc
bd:cr=0
cs=h
bq:aM=cr+1
ct=cs>>4
if ct!=0{cr=aM
cs=ct
goto bq
}
cu=4
if uint32(aM)<=uint32(cu){goto br
}
cv=aM
bs:H=cv
goto be
br:cv=cu
goto bs
bg:cx=aO|48
goto bh
bj:dz=m.T0[l3].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l4,h,2,b,aQ)
a=m.M
dA=m.ExcPending
if dA!=0{goto c
}
if dz==0{c=b7
goto a
}
goto bk
a1:cE=cD
goto a2
aq:c=1
goto a
ar:aV=cF
goto as
at:c=1
goto a
u:c=c2
goto a
av:if i&-1024==55296{goto bt
}
cI=32
bu:K=cI
goto i
bt:cI=31
goto bu
ax:L=cJ
aY=cK
aZ=1
cM=cL
bv:if aY&65535!=0{goto bw
}
a0=L
a1=0
bx:cO=1
cP=aZ+cO
cQ=int32(*_u8(a,uint32(aX+cP&65535-cO)))
if cQ!=0{L=a0
aY=a1
aZ=cP
cM=cQ
goto bv
}
N=a0
a2=a1
cR=aZ+3
goto ay
bw: *_u8(a,uint32(L))=uint8(cM)
cN=1
a0=L+cN
a1=aY-cN
goto bx
az:dG=45
*_u8(a,uint32(N))=uint8(dG)
cS=1
a3=N+cS
a4=a2-cS
goto aA
aB:cT=0
cU=i
by:a5=cT+1
cV=cU>>4
if cV!=0{cT=a5
cU=cV
goto by
}
cW=4
if uint32(a5)<=uint32(cW){goto bz
}
cX=a5
bA:O=cX
goto aC
bz:cX=cW
goto bA
aE:cZ=a7|48
goto aF
r:c2=1
c3=i+c2
if aV!=c3{i=c3
goto au
}
goto u
goto u
}
func Fn35943(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var am,an,ao,g,ap,aq,r,ar,b,q,S,c,s,T,t,u int32
var j,v,w,x,U,y,h,k,z,V,W,as,at,au,X,e int32
var A,av,Y,B,C,D,E,F,l,G,Z,H,i,n,I,aa int32
var J,aw,ax,ay,ab,az,ac,aA,aB,aC,K,L,ad,N,O,ae int32
var P,o,Q,af,R,ag,ah,f,p,ai,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aj,aL,aM,aN,aO,aP,ak,d,aQ,al int32
am=m.G0
an=m.G4
if am-an<65536{goto k
}
ao=m.G0
g=ao-32
m.G0=g
ap=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if ap&1!=0{goto l
}
m:r=Fn36095(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if r==0{goto n
}
b=r
q=0
c:S=int32(*_u8(a,uint32(b)))
switch S-32{case 0:aj=q
goto g
case 1,2,3,4,5,6,7:goto o
case 8:goto p
case 9:goto q
default:}
if S==0{goto r
}
o:aL=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if aL&1!=0{goto s
}
t:aN=Fn37997(m,b)
a=m.M
aO=Fn35944(m,l0,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO== -1{d= -1
goto b
}
b=b+aN
goto c
k:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(g)+16)=l1
Fn36001(m,1,9830072,g+16)
a=m.M
aq=m.ExcPending
if aq==0{goto m
}
a:return 0
h:m.G0=g+32
return al
n:al= -10
goto h
b:Fn36083(m,r,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
al=d
goto h
r:if q!=0{goto u
}
ak=0
v:d=ak
goto b
g:b=b+1
q=aj
goto c
q:aH=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if aH&1!=0{goto w
}
x:aJ=Fn36067(m,l0,9165802,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ== -1{d= -1
goto b
}
aj=q-1
goto g
p:c=b+1
y:s=int32(*_u8(a,uint32(c)))
switch s-9{case 0,1,23:goto z
default:case 31:goto A
}
aA=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if aA&1!=0{goto B
}
K=s
C:L= -1
if K&255==0{d=L
goto b
}
ad=1
O=K
P=ad
Q=ad
R=c
N=O
ae=P
o=Q
af=R
D:ag=1
ah=ae^ag
if ah&ag!=0{f=o
goto d
}
switch N&255-40{case 0:goto E
case 1:goto F
default:f=o
}
d:p=af+base.B2i32(f!=0)
ai=int32(*_u8(a,uint32(p)))
if ai!=0{goto G
}
H:if f!=0{d=L
goto b
}
aD=0
*_u8(a,uint32(p))=uint8(aD)
aE=Fn35944(m,l0,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE== -1{d=L
goto b
}
aG=41
*_u8(a,uint32(p))=uint8(aG)
b=p+1
goto c
A:T=1
u=s
v=T
x=T
y=c
t=u
j=v
w=x
U=y
I:if w&1==0{h=j
goto e
}
switch t&255-40{case 0:goto J
case 1:goto K
default:h=j
}
e:k=U+base.B2i32(h!=0)
z=int32(*_u8(a,uint32(k)))
if h!=0{goto L
}
M:W=z&255
if W==0{goto N
}
as=0
*_u8(a,uint32(k))=uint8(as)
at=int32(*(*uint8)(unsafe.Add(a,_consts[134])))
if at&1!=0{goto O
}
P:X=int32(*_u8(a,uint32(c)))
if X==0{goto i
}
e=c
A=X
j:switch A&255{case 0:goto i
default:case 9,10,32:goto Q
}
Y=int32(*_u8(a,uint32(e)+1))
if Y==0{goto R
}
B=1
D=B
F=Y
G=B
H=e+B
C=D
E=F
l=G
Z=H
S:if C&1==0{i=l
goto f
}
switch E&255-40{case 0:goto T
case 1:goto U
default:i=l
}
f:n=Z+base.B2i32(i!=0)
I=int32(*_u8(a,uint32(n)))
if i!=0{goto V
}
W:if I&255==0{goto X
}
J=int32(*_u8(a,uint32(n)+1))
aw=0
*_u8(a,uint32(n)+1)=uint8(aw)
ax=Fn35943(m,l0,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax== -1{d= -1
goto b
}
ab=n+1
*_u8(a,uint32(ab))=uint8(J)
if J&255!=0{e=ab
A=J
goto j
}
i:az=41
*_u8(a,uint32(k))=uint8(az)
if W!=0{goto Y
}
ac=0
Z:b=ac+1
goto c
z:c=c+1
goto y
K:h=j-1
goto e
J:h=j+1
goto e
L:V=255
if z&V!=0{u=z
v=h
x=w^1|base.B2i32(t&V!=92)
y=k
t=u
j=v
w=x
U=y
goto I
}
goto M
N:d= -1
goto b
O: *_i32(a,uint32(g))=c
Fn36001(m,1,9829094,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto P
Q:av=int32(*_u8(a,uint32(e)+1))
e=e+1
A=av
goto j
R:d= -1
goto b
U:i=l-1
goto f
T:i=l+1
goto f
V:aa=255
if I&aa!=0{D=C^1|base.B2i32(E&aa!=92)
F=I
G=i
H=n
C=D
E=F
l=G
Z=H
goto S
}
goto W
X:d= -1
goto b
Y:ac=k
goto Z
B:Fn36001(m,1,9761661,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=int32(*_u8(a,uint32(c)))
K=aC
goto C
F:f=o-1
goto d
E:f=o+1
goto d
G:if f!=0{O=ai
P=base.B2i32(N&255!=92)|ah
Q=f
R=p
N=O
ae=P
o=Q
af=R
goto D
}
goto H
w:Fn36001(m,1,9763549,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto x
s:Fn36001(m,1,9727532,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto t
u:ak= -1
goto v
}
func Fn36914(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bR,b,bi,bS,c,bT,bj,bk,T,be,U,bU,bf,V,bl,bg int32
var bV,bW,bm,bX,bY,bn,bZ,bo,bp,b0,b1,b2,b3,b4,b5,b6 int32
var b7,b8,b9,ca,cb,cc,cd,ce,cf,bq,bh,W,br,bs,bt,cg int32
var ch,bu,ci,cj,bv,ck,cl,cm,cn,bw,co,cp,cq,cr,cs,ct int32
var cu,o,cv,X,Y,Z,cw,aa,d,cx,ab,cy,ac,q,cz,ad int32
var r,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO int32
var cP,cQ,cR,cS,cT,ae,af,ag,cU,ah,s,e,cV,ai,cW,aj int32
var t,cX,ak,u,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9 int32
var da,db,dc,dd,de,df,dg,dh,al,am,an,di,ao,v,f,dj int32
var ap,dk,aq,w,dl,ar,x,dm,dn,do,dp,dq,dr,ds,dt,du int32
var dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,as,at,au,dG,av int32
var y,g,dH,aw,dI,ax,z,dJ,ay,A,dK,dL,dM,dN,dO,dP int32
var dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,az,aA int32
var aB,d4,aC,B,h,d5,aD,d6,aE,C,d7,aF,D,d8,d9,ea int32
var eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep,eq int32
var er,aG,aH,aI,es,aJ,E,i,et,aK,eu,aL,F,ev,aM,G int32
var ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL int32
var eM,eN,eO,eP,aN,aO,aP,eQ,aQ,H,j,eR,aR,eS,aS,I int32
var eT,aT,J,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6 int32
var e7,e8,e9,fa,fb,fc,fd,aU,aV,aW,fe,aX,K,k,ff,aY int32
var fg,aZ,L,fh,a0,N,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr int32
var fs,ft,fu,fv,fw,fx,fy,fz,fA,fB,a1,a2,a3,fC,a4,O int32
var l,fD,a5,fE,a6,P,fF,a7,Q,fG,fH,fI,fJ,fK,fL,fM int32
var fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,a8,p,a9 int32
var f0,ba,R,n,f1,bb,f2,bc,f3,bd,S,f4,f5,f6,f7,f8 int32
var f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj int32
var gk,gl,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA int64
var gB,gC,gD,bx,by,gE,gF,bz,bA,gG,gH,bB,bC,gI,gJ,bD int64
var bE,gK,gL,bF,bG,gM,gN,bH,bI,gO,gP,bJ,bK,gQ,gR,bL int64
var bM,gS,gT,bN,bO,gU,gV,bP,bQ int64
bR=m.G0
b=bR-704
m.G0=b
bi=b+320
bS=m.G0
c=bS-176
m.G0=c
bT= *_i32(a,uint32(l2))
*_i32(a,uint32(c))=bT
bj=4
gk= *_i64(a,uint32(l2+bj))
*_i64(a,uint32(c)+4)=gk
bk= *_i32(a,uint32(l2+12))
*_i32(a,uint32(c)+12)=bk
T=c
be=bk
U=bj
for{if U&3!=0{bn=be
}else{bU=int32(*_u8(a,uint32(int32(uint32(U)>>2))+uint32(_consts[135])))
bf=24
V=base.I32_rotl(be,bf)
bl=8
bg=255
bV=int32(*_u8(a,uint32(int32(uint32(V)>>(uint(bl)%32))&bg)+uint32(_consts[136])))
bW=int32(*_u8(a,uint32(V&bg)+uint32(_consts[136])))
bm=16
bX=int32(*_u8(a,uint32(int32(uint32(V)>>(uint(bm)%32))&bg)+uint32(_consts[136])))
bY=int32(*_u8(a,uint32(int32(uint32(V)>>(uint(bf)%32)))+uint32(_consts[136])))
bn=bU^(bV<<(uint(bl)%32)|bW|bX<<(uint(bm)%32)|bY<<(uint(bf)%32))
}
bZ= *_i32(a,uint32(T))
bo=bn^bZ
*_i32(a,uint32(T+16))=bo
bp=U+1
if bp!=44{T=T+4
be=bo
U=bp
continue
}
break
break
}
b0= *_i32(a,uint32(c))
*_i32(a,uint32(bi))=b0
gl= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b+324))=gl
gm= *_i64(a,uint32(c)+12)
*_i64(a,uint32(b+332))=gm
gn= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b+340))=gn
gp= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b+348))=gp
gq= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b+356))=gq
gr= *_i64(a,uint32(c)+44)
*_i64(a,uint32(b+364))=gr
gs= *_i64(a,uint32(c)+52)
*_i64(a,uint32(b+372))=gs
b1= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b+380))=b1
b2= *_i32(a,uint32(c)+64)
*_i32(a,uint32(bi- -64))=b2
gt= *_i64(a,uint32(c)+68)
*_i64(a,uint32(b+388))=gt
gu= *_i64(a,uint32(c)+76)
*_i64(a,uint32(b+396))=gu
gv= *_i64(a,uint32(c)+84)
*_i64(a,uint32(b+404))=gv
gw= *_i64(a,uint32(c)+92)
*_i64(a,uint32(b+412))=gw
gx= *_i64(a,uint32(c)+100)
*_i64(a,uint32(b+420))=gx
gy= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b+428))=gy
gz= *_i64(a,uint32(c)+116)
*_i64(a,uint32(b+436))=gz
b3= *_i32(a,uint32(c)+124)
*_i32(a,uint32(b+444))=b3
b4= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b+448))=b4
b5= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b+452))=b5
b6= *_i32(a,uint32(c)+136)
*_i32(a,uint32(b+456))=b6
b7= *_i32(a,uint32(c)+140)
*_i32(a,uint32(b+460))=b7
b8= *_i32(a,uint32(c)+144)
*_i32(a,uint32(b+464))=b8
b9= *_i32(a,uint32(c)+148)
*_i32(a,uint32(b+468))=b9
ca= *_i32(a,uint32(c)+152)
*_i32(a,uint32(b+472))=ca
cb= *_i32(a,uint32(c)+156)
*_i32(a,uint32(b+476))=cb
cc= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b+480))=cc
cd= *_i32(a,uint32(c)+164)
*_i32(a,uint32(b+484))=cd
ce= *_i32(a,uint32(c)+168)
*_i32(a,uint32(b+488))=ce
cf= *_i32(a,uint32(c)+172)
*_i32(a,uint32(b+492))=cf
m.G0=c+176
bq=b+528
base.MemoryCopy(m,bq,b+320,int32(176))
bh=0
for{W=bq+bh
br=W+28
bs=16
bt=W+bs
cg= *_i32(a,uint32(bt))
ch=Fn36896(m,cg)
a=m.M
bu=W+20
ci= *_i32(a,uint32(bu))
cj=Fn36896(m,ci)
a=m.M
bv=W+24
ck= *_i32(a,uint32(bv))
cl=Fn36896(m,ck)
a=m.M
cm= *_i32(a,uint32(br))
cn=Fn36896(m,cm)
a=m.M
*_i32(a,uint32(br))=cn
*_i32(a,uint32(bv))=cl
*_i32(a,uint32(bu))=cj
*_i32(a,uint32(bt))=ch
bw=bh+bs
if bw!=144{bh=bw
continue
}
break
break
}
co= *_i32(a,uint32(b)+692)
cp= *_i32(a,uint32(l1+4))
*_i32(a,uint32(b)+516)=co^cp
cq= *_i32(a,uint32(b)+688)
cr= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+512)=cq^cr
cs= *_i32(a,uint32(b)+700)
ct= *_i32(a,uint32(l1+12))
*_i32(a,uint32(b)+524)=cs^ct
cu= *_i32(a,uint32(b)+696)
o=8
cv= *_i32(a,uint32(l1+o))
*_i32(a,uint32(b)+520)=cu^cv
gA= *_i64(a,uint32(b)+672)
*_i64(a,uint32(b)+288)=gA
gB= *_i64(a,uint32(b)+680)
*_i64(a,uint32(b)+296)=gB
gC= *_i64(a,uint32(b)+512)
*_i64(a,uint32(b)+304)=gC
gD= *_i64(a,uint32(b)+520)
*_i64(a,uint32(b)+312)=gD
X=b+496
Y=b+304
Z=b+288
cw= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(Y)+12)
d=255
cx=int32(*_u8(a,uint32(int32(uint32(aa)>>(uint(o)%32))&d)+uint32(_consts[137])))
ab= *_i32(a,uint32(Y))
cy=int32(*_u8(a,uint32(ab&d)+uint32(_consts[137])))
ac= *_i32(a,uint32(Y)+8)
q=16
cz=int32(*_u8(a,uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[137])))
ad= *_i32(a,uint32(Y)+4)
r=24
cA=int32(*_u8(a,uint32(int32(uint32(ad)>>(uint(r)%32)))+uint32(_consts[137])))
cB=Fn36896(m,cx<<(uint(o)%32)|cy|cz<<(uint(q)%32)|cA<<(uint(r)%32))
a=m.M
*_i32(a,uint32(X))=cw^cB
cC= *_i32(a,uint32(Z)+4)
cD=int32(*_u8(a,uint32(ad&d)+uint32(_consts[137])))
cE=int32(*_u8(a,uint32(int32(uint32(ab)>>(uint(o)%32))&d)+uint32(_consts[137])))
cF=int32(*_u8(a,uint32(int32(uint32(aa)>>(uint(q)%32))&d)+uint32(_consts[137])))
cG=int32(*_u8(a,uint32(int32(uint32(ac)>>(uint(r)%32)))+uint32(_consts[137])))
cH=Fn36896(m,cD|cE<<(uint(o)%32)|cF<<(uint(q)%32)|cG<<(uint(r)%32))
a=m.M
*_i32(a,uint32(X)+4)=cC^cH
cI= *_i32(a,uint32(Z)+8)
cJ=int32(*_u8(a,uint32(ac&d)+uint32(_consts[137])))
cK=int32(*_u8(a,uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[137])))
cL=int32(*_u8(a,uint32(int32(uint32(ab)>>(uint(q)%32))&d)+uint32(_consts[137])))
cM=int32(*_u8(a,uint32(int32(uint32(aa)>>(uint(r)%32)))+uint32(_consts[137])))
cN=Fn36896(m,cJ|cK<<(uint(o)%32)|cL<<(uint(q)%32)|cM<<(uint(r)%32))
a=m.M
*_i32(a,uint32(X)+8)=cI^cN
cO= *_i32(a,uint32(Z)+12)
cP=int32(*_u8(a,uint32(aa&d)+uint32(_consts[137])))
cQ=int32(*_u8(a,uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[137])))
cR=int32(*_u8(a,uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[137])))
cS=int32(*_u8(a,uint32(int32(uint32(ab)>>(uint(r)%32)))+uint32(_consts[137])))
cT=Fn36896(m,cP|cQ<<(uint(o)%32)|cR<<(uint(q)%32)|cS<<(uint(r)%32))
a=m.M
*_i32(a,uint32(X)+12)=cO^cT
bx= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bx
by= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=by
*_i64(a,uint32(b)+272)=by
*_i64(a,uint32(b)+280)=bx
gE= *_i64(a,uint32(b)+656)
*_i64(a,uint32(b)+256)=gE
gF= *_i64(a,uint32(b)+664)
*_i64(a,uint32(b)+264)=gF
ae=b+496
af=b+272
ag=b+256
cU= *_i32(a,uint32(ag))
ah= *_i32(a,uint32(af)+12)
s=8
e=255
cV=int32(*_u8(a,uint32(int32(uint32(ah)>>(uint(s)%32))&e)+uint32(_consts[137])))
ai= *_i32(a,uint32(af))
cW=int32(*_u8(a,uint32(ai&e)+uint32(_consts[137])))
aj= *_i32(a,uint32(af)+8)
t=16
cX=int32(*_u8(a,uint32(int32(uint32(aj)>>(uint(t)%32))&e)+uint32(_consts[137])))
ak= *_i32(a,uint32(af)+4)
u=24
cY=int32(*_u8(a,uint32(int32(uint32(ak)>>(uint(u)%32)))+uint32(_consts[137])))
cZ=Fn36896(m,cV<<(uint(s)%32)|cW|cX<<(uint(t)%32)|cY<<(uint(u)%32))
a=m.M
*_i32(a,uint32(ae))=cU^cZ
c0= *_i32(a,uint32(ag)+4)
c1=int32(*_u8(a,uint32(ak&e)+uint32(_consts[137])))
c2=int32(*_u8(a,uint32(int32(uint32(ai)>>(uint(s)%32))&e)+uint32(_consts[137])))
c3=int32(*_u8(a,uint32(int32(uint32(ah)>>(uint(t)%32))&e)+uint32(_consts[137])))
c4=int32(*_u8(a,uint32(int32(uint32(aj)>>(uint(u)%32)))+uint32(_consts[137])))
c5=Fn36896(m,c1|c2<<(uint(s)%32)|c3<<(uint(t)%32)|c4<<(uint(u)%32))
a=m.M
*_i32(a,uint32(ae)+4)=c0^c5
c6= *_i32(a,uint32(ag)+8)
c7=int32(*_u8(a,uint32(aj&e)+uint32(_consts[137])))
c8=int32(*_u8(a,uint32(int32(uint32(ak)>>(uint(s)%32))&e)+uint32(_consts[137])))
c9=int32(*_u8(a,uint32(int32(uint32(ai)>>(uint(t)%32))&e)+uint32(_consts[137])))
da=int32(*_u8(a,uint32(int32(uint32(ah)>>(uint(u)%32)))+uint32(_consts[137])))
db=Fn36896(m,c7|c8<<(uint(s)%32)|c9<<(uint(t)%32)|da<<(uint(u)%32))
a=m.M
*_i32(a,uint32(ae)+8)=c6^db
dc= *_i32(a,uint32(ag)+12)
dd=int32(*_u8(a,uint32(ah&e)+uint32(_consts[137])))
de=int32(*_u8(a,uint32(int32(uint32(aj)>>(uint(s)%32))&e)+uint32(_consts[137])))
df=int32(*_u8(a,uint32(int32(uint32(ak)>>(uint(t)%32))&e)+uint32(_consts[137])))
dg=int32(*_u8(a,uint32(int32(uint32(ai)>>(uint(u)%32)))+uint32(_consts[137])))
dh=Fn36896(m,dd|de<<(uint(s)%32)|df<<(uint(t)%32)|dg<<(uint(u)%32))
a=m.M
*_i32(a,uint32(ae)+12)=dc^dh
bz= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bz
bA= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bA
*_i64(a,uint32(b)+240)=bA
*_i64(a,uint32(b)+248)=bz
gG= *_i64(a,uint32(b)+640)
*_i64(a,uint32(b)+224)=gG
gH= *_i64(a,uint32(b)+648)
*_i64(a,uint32(b)+232)=gH
al=b+496
am=b+240
an=b+224
di= *_i32(a,uint32(an))
ao= *_i32(a,uint32(am)+12)
v=8
f=255
dj=int32(*_u8(a,uint32(int32(uint32(ao)>>(uint(v)%32))&f)+uint32(_consts[137])))
ap= *_i32(a,uint32(am))
dk=int32(*_u8(a,uint32(ap&f)+uint32(_consts[137])))
aq= *_i32(a,uint32(am)+8)
w=16
dl=int32(*_u8(a,uint32(int32(uint32(aq)>>(uint(w)%32))&f)+uint32(_consts[137])))
ar= *_i32(a,uint32(am)+4)
x=24
dm=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(x)%32)))+uint32(_consts[137])))
dn=Fn36896(m,dj<<(uint(v)%32)|dk|dl<<(uint(w)%32)|dm<<(uint(x)%32))
a=m.M
*_i32(a,uint32(al))=di^dn
do= *_i32(a,uint32(an)+4)
dp=int32(*_u8(a,uint32(ar&f)+uint32(_consts[137])))
dq=int32(*_u8(a,uint32(int32(uint32(ap)>>(uint(v)%32))&f)+uint32(_consts[137])))
dr=int32(*_u8(a,uint32(int32(uint32(ao)>>(uint(w)%32))&f)+uint32(_consts[137])))
ds=int32(*_u8(a,uint32(int32(uint32(aq)>>(uint(x)%32)))+uint32(_consts[137])))
dt=Fn36896(m,dp|dq<<(uint(v)%32)|dr<<(uint(w)%32)|ds<<(uint(x)%32))
a=m.M
*_i32(a,uint32(al)+4)=do^dt
du= *_i32(a,uint32(an)+8)
dv=int32(*_u8(a,uint32(aq&f)+uint32(_consts[137])))
dw=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(v)%32))&f)+uint32(_consts[137])))
dx=int32(*_u8(a,uint32(int32(uint32(ap)>>(uint(w)%32))&f)+uint32(_consts[137])))
dy=int32(*_u8(a,uint32(int32(uint32(ao)>>(uint(x)%32)))+uint32(_consts[137])))
dz=Fn36896(m,dv|dw<<(uint(v)%32)|dx<<(uint(w)%32)|dy<<(uint(x)%32))
a=m.M
*_i32(a,uint32(al)+8)=du^dz
dA= *_i32(a,uint32(an)+12)
dB=int32(*_u8(a,uint32(ao&f)+uint32(_consts[137])))
dC=int32(*_u8(a,uint32(int32(uint32(aq)>>(uint(v)%32))&f)+uint32(_consts[137])))
dD=int32(*_u8(a,uint32(int32(uint32(ar)>>(uint(w)%32))&f)+uint32(_consts[137])))
dE=int32(*_u8(a,uint32(int32(uint32(ap)>>(uint(x)%32)))+uint32(_consts[137])))
dF=Fn36896(m,dB|dC<<(uint(v)%32)|dD<<(uint(w)%32)|dE<<(uint(x)%32))
a=m.M
*_i32(a,uint32(al)+12)=dA^dF
bB= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bB
bC= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bC
*_i64(a,uint32(b)+208)=bC
*_i64(a,uint32(b)+216)=bB
gI= *_i64(a,uint32(b)+624)
*_i64(a,uint32(b)+192)=gI
gJ= *_i64(a,uint32(b)+632)
*_i64(a,uint32(b)+200)=gJ
as=b+496
at=b+208
au=b+192
dG= *_i32(a,uint32(au))
av= *_i32(a,uint32(at)+12)
y=8
g=255
dH=int32(*_u8(a,uint32(int32(uint32(av)>>(uint(y)%32))&g)+uint32(_consts[137])))
aw= *_i32(a,uint32(at))
dI=int32(*_u8(a,uint32(aw&g)+uint32(_consts[137])))
ax= *_i32(a,uint32(at)+8)
z=16
dJ=int32(*_u8(a,uint32(int32(uint32(ax)>>(uint(z)%32))&g)+uint32(_consts[137])))
ay= *_i32(a,uint32(at)+4)
A=24
dK=int32(*_u8(a,uint32(int32(uint32(ay)>>(uint(A)%32)))+uint32(_consts[137])))
dL=Fn36896(m,dH<<(uint(y)%32)|dI|dJ<<(uint(z)%32)|dK<<(uint(A)%32))
a=m.M
*_i32(a,uint32(as))=dG^dL
dM= *_i32(a,uint32(au)+4)
dN=int32(*_u8(a,uint32(ay&g)+uint32(_consts[137])))
dO=int32(*_u8(a,uint32(int32(uint32(aw)>>(uint(y)%32))&g)+uint32(_consts[137])))
dP=int32(*_u8(a,uint32(int32(uint32(av)>>(uint(z)%32))&g)+uint32(_consts[137])))
dQ=int32(*_u8(a,uint32(int32(uint32(ax)>>(uint(A)%32)))+uint32(_consts[137])))
dR=Fn36896(m,dN|dO<<(uint(y)%32)|dP<<(uint(z)%32)|dQ<<(uint(A)%32))
a=m.M
*_i32(a,uint32(as)+4)=dM^dR
dS= *_i32(a,uint32(au)+8)
dT=int32(*_u8(a,uint32(ax&g)+uint32(_consts[137])))
dU=int32(*_u8(a,uint32(int32(uint32(ay)>>(uint(y)%32))&g)+uint32(_consts[137])))
dV=int32(*_u8(a,uint32(int32(uint32(aw)>>(uint(z)%32))&g)+uint32(_consts[137])))
dW=int32(*_u8(a,uint32(int32(uint32(av)>>(uint(A)%32)))+uint32(_consts[137])))
dX=Fn36896(m,dT|dU<<(uint(y)%32)|dV<<(uint(z)%32)|dW<<(uint(A)%32))
a=m.M
*_i32(a,uint32(as)+8)=dS^dX
dY= *_i32(a,uint32(au)+12)
dZ=int32(*_u8(a,uint32(av&g)+uint32(_consts[137])))
d0=int32(*_u8(a,uint32(int32(uint32(ax)>>(uint(y)%32))&g)+uint32(_consts[137])))
d1=int32(*_u8(a,uint32(int32(uint32(ay)>>(uint(z)%32))&g)+uint32(_consts[137])))
d2=int32(*_u8(a,uint32(int32(uint32(aw)>>(uint(A)%32)))+uint32(_consts[137])))
d3=Fn36896(m,dZ|d0<<(uint(y)%32)|d1<<(uint(z)%32)|d2<<(uint(A)%32))
a=m.M
*_i32(a,uint32(as)+12)=dY^d3
bD= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bD
bE= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bE
*_i64(a,uint32(b)+176)=bE
*_i64(a,uint32(b)+184)=bD
gK= *_i64(a,uint32(b)+608)
*_i64(a,uint32(b)+160)=gK
gL= *_i64(a,uint32(b)+616)
*_i64(a,uint32(b)+168)=gL
az=b+496
aA=b+176
aB=b+160
d4= *_i32(a,uint32(aB))
aC= *_i32(a,uint32(aA)+12)
B=8
h=255
d5=int32(*_u8(a,uint32(int32(uint32(aC)>>(uint(B)%32))&h)+uint32(_consts[137])))
aD= *_i32(a,uint32(aA))
d6=int32(*_u8(a,uint32(aD&h)+uint32(_consts[137])))
aE= *_i32(a,uint32(aA)+8)
C=16
d7=int32(*_u8(a,uint32(int32(uint32(aE)>>(uint(C)%32))&h)+uint32(_consts[137])))
aF= *_i32(a,uint32(aA)+4)
D=24
d8=int32(*_u8(a,uint32(int32(uint32(aF)>>(uint(D)%32)))+uint32(_consts[137])))
d9=Fn36896(m,d5<<(uint(B)%32)|d6|d7<<(uint(C)%32)|d8<<(uint(D)%32))
a=m.M
*_i32(a,uint32(az))=d4^d9
ea= *_i32(a,uint32(aB)+4)
eb=int32(*_u8(a,uint32(aF&h)+uint32(_consts[137])))
ec=int32(*_u8(a,uint32(int32(uint32(aD)>>(uint(B)%32))&h)+uint32(_consts[137])))
ed=int32(*_u8(a,uint32(int32(uint32(aC)>>(uint(C)%32))&h)+uint32(_consts[137])))
ee=int32(*_u8(a,uint32(int32(uint32(aE)>>(uint(D)%32)))+uint32(_consts[137])))
ef=Fn36896(m,eb|ec<<(uint(B)%32)|ed<<(uint(C)%32)|ee<<(uint(D)%32))
a=m.M
*_i32(a,uint32(az)+4)=ea^ef
eg= *_i32(a,uint32(aB)+8)
eh=int32(*_u8(a,uint32(aE&h)+uint32(_consts[137])))
ei=int32(*_u8(a,uint32(int32(uint32(aF)>>(uint(B)%32))&h)+uint32(_consts[137])))
ej=int32(*_u8(a,uint32(int32(uint32(aD)>>(uint(C)%32))&h)+uint32(_consts[137])))
ek=int32(*_u8(a,uint32(int32(uint32(aC)>>(uint(D)%32)))+uint32(_consts[137])))
el=Fn36896(m,eh|ei<<(uint(B)%32)|ej<<(uint(C)%32)|ek<<(uint(D)%32))
a=m.M
*_i32(a,uint32(az)+8)=eg^el
em= *_i32(a,uint32(aB)+12)
en=int32(*_u8(a,uint32(aC&h)+uint32(_consts[137])))
eo=int32(*_u8(a,uint32(int32(uint32(aE)>>(uint(B)%32))&h)+uint32(_consts[137])))
ep=int32(*_u8(a,uint32(int32(uint32(aF)>>(uint(C)%32))&h)+uint32(_consts[137])))
eq=int32(*_u8(a,uint32(int32(uint32(aD)>>(uint(D)%32)))+uint32(_consts[137])))
er=Fn36896(m,en|eo<<(uint(B)%32)|ep<<(uint(C)%32)|eq<<(uint(D)%32))
a=m.M
*_i32(a,uint32(az)+12)=em^er
bF= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bF
bG= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bG
*_i64(a,uint32(b)+144)=bG
*_i64(a,uint32(b)+152)=bF
gM= *_i64(a,uint32(b)+592)
*_i64(a,uint32(b)+128)=gM
gN= *_i64(a,uint32(b)+600)
*_i64(a,uint32(b)+136)=gN
aG=b+496
aH=b+144
aI=b+128
es= *_i32(a,uint32(aI))
aJ= *_i32(a,uint32(aH)+12)
E=8
i=255
et=int32(*_u8(a,uint32(int32(uint32(aJ)>>(uint(E)%32))&i)+uint32(_consts[137])))
aK= *_i32(a,uint32(aH))
eu=int32(*_u8(a,uint32(aK&i)+uint32(_consts[137])))
aL= *_i32(a,uint32(aH)+8)
F=16
ev=int32(*_u8(a,uint32(int32(uint32(aL)>>(uint(F)%32))&i)+uint32(_consts[137])))
aM= *_i32(a,uint32(aH)+4)
G=24
ew=int32(*_u8(a,uint32(int32(uint32(aM)>>(uint(G)%32)))+uint32(_consts[137])))
ex=Fn36896(m,et<<(uint(E)%32)|eu|ev<<(uint(F)%32)|ew<<(uint(G)%32))
a=m.M
*_i32(a,uint32(aG))=es^ex
ey= *_i32(a,uint32(aI)+4)
ez=int32(*_u8(a,uint32(aM&i)+uint32(_consts[137])))
eA=int32(*_u8(a,uint32(int32(uint32(aK)>>(uint(E)%32))&i)+uint32(_consts[137])))
eB=int32(*_u8(a,uint32(int32(uint32(aJ)>>(uint(F)%32))&i)+uint32(_consts[137])))
eC=int32(*_u8(a,uint32(int32(uint32(aL)>>(uint(G)%32)))+uint32(_consts[137])))
eD=Fn36896(m,ez|eA<<(uint(E)%32)|eB<<(uint(F)%32)|eC<<(uint(G)%32))
a=m.M
*_i32(a,uint32(aG)+4)=ey^eD
eE= *_i32(a,uint32(aI)+8)
eF=int32(*_u8(a,uint32(aL&i)+uint32(_consts[137])))
eG=int32(*_u8(a,uint32(int32(uint32(aM)>>(uint(E)%32))&i)+uint32(_consts[137])))
eH=int32(*_u8(a,uint32(int32(uint32(aK)>>(uint(F)%32))&i)+uint32(_consts[137])))
eI=int32(*_u8(a,uint32(int32(uint32(aJ)>>(uint(G)%32)))+uint32(_consts[137])))
eJ=Fn36896(m,eF|eG<<(uint(E)%32)|eH<<(uint(F)%32)|eI<<(uint(G)%32))
a=m.M
*_i32(a,uint32(aG)+8)=eE^eJ
eK= *_i32(a,uint32(aI)+12)
eL=int32(*_u8(a,uint32(aJ&i)+uint32(_consts[137])))
eM=int32(*_u8(a,uint32(int32(uint32(aL)>>(uint(E)%32))&i)+uint32(_consts[137])))
eN=int32(*_u8(a,uint32(int32(uint32(aM)>>(uint(F)%32))&i)+uint32(_consts[137])))
eO=int32(*_u8(a,uint32(int32(uint32(aK)>>(uint(G)%32)))+uint32(_consts[137])))
eP=Fn36896(m,eL|eM<<(uint(E)%32)|eN<<(uint(F)%32)|eO<<(uint(G)%32))
a=m.M
*_i32(a,uint32(aG)+12)=eK^eP
bH= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bH
bI= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bI
*_i64(a,uint32(b)+112)=bI
*_i64(a,uint32(b)+120)=bH
gO= *_i64(a,uint32(b)+576)
*_i64(a,uint32(b)+96)=gO
gP= *_i64(a,uint32(b)+584)
*_i64(a,uint32(b)+104)=gP
aN=b+496
aO=b+112
aP=b+96
eQ= *_i32(a,uint32(aP))
aQ= *_i32(a,uint32(aO)+12)
H=8
j=255
eR=int32(*_u8(a,uint32(int32(uint32(aQ)>>(uint(H)%32))&j)+uint32(_consts[137])))
aR= *_i32(a,uint32(aO))
eS=int32(*_u8(a,uint32(aR&j)+uint32(_consts[137])))
aS= *_i32(a,uint32(aO)+8)
I=16
eT=int32(*_u8(a,uint32(int32(uint32(aS)>>(uint(I)%32))&j)+uint32(_consts[137])))
aT= *_i32(a,uint32(aO)+4)
J=24
eU=int32(*_u8(a,uint32(int32(uint32(aT)>>(uint(J)%32)))+uint32(_consts[137])))
eV=Fn36896(m,eR<<(uint(H)%32)|eS|eT<<(uint(I)%32)|eU<<(uint(J)%32))
a=m.M
*_i32(a,uint32(aN))=eQ^eV
eW= *_i32(a,uint32(aP)+4)
eX=int32(*_u8(a,uint32(aT&j)+uint32(_consts[137])))
eY=int32(*_u8(a,uint32(int32(uint32(aR)>>(uint(H)%32))&j)+uint32(_consts[137])))
eZ=int32(*_u8(a,uint32(int32(uint32(aQ)>>(uint(I)%32))&j)+uint32(_consts[137])))
e0=int32(*_u8(a,uint32(int32(uint32(aS)>>(uint(J)%32)))+uint32(_consts[137])))
e1=Fn36896(m,eX|eY<<(uint(H)%32)|eZ<<(uint(I)%32)|e0<<(uint(J)%32))
a=m.M
*_i32(a,uint32(aN)+4)=eW^e1
e2= *_i32(a,uint32(aP)+8)
e3=int32(*_u8(a,uint32(aS&j)+uint32(_consts[137])))
e4=int32(*_u8(a,uint32(int32(uint32(aT)>>(uint(H)%32))&j)+uint32(_consts[137])))
e5=int32(*_u8(a,uint32(int32(uint32(aR)>>(uint(I)%32))&j)+uint32(_consts[137])))
e6=int32(*_u8(a,uint32(int32(uint32(aQ)>>(uint(J)%32)))+uint32(_consts[137])))
e7=Fn36896(m,e3|e4<<(uint(H)%32)|e5<<(uint(I)%32)|e6<<(uint(J)%32))
a=m.M
*_i32(a,uint32(aN)+8)=e2^e7
e8= *_i32(a,uint32(aP)+12)
e9=int32(*_u8(a,uint32(aQ&j)+uint32(_consts[137])))
fa=int32(*_u8(a,uint32(int32(uint32(aS)>>(uint(H)%32))&j)+uint32(_consts[137])))
fb=int32(*_u8(a,uint32(int32(uint32(aT)>>(uint(I)%32))&j)+uint32(_consts[137])))
fc=int32(*_u8(a,uint32(int32(uint32(aR)>>(uint(J)%32)))+uint32(_consts[137])))
fd=Fn36896(m,e9|fa<<(uint(H)%32)|fb<<(uint(I)%32)|fc<<(uint(J)%32))
a=m.M
*_i32(a,uint32(aN)+12)=e8^fd
bJ= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bJ
bK= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bK
*_i64(a,uint32(b)+80)=bK
*_i64(a,uint32(b)+88)=bJ
gQ= *_i64(a,uint32(b)+560)
*_i64(a,uint32(b)+64)=gQ
gR= *_i64(a,uint32(b)+568)
*_i64(a,uint32(b)+72)=gR
aU=b+496
aV=b+80
aW=b- -64
fe= *_i32(a,uint32(aW))
aX= *_i32(a,uint32(aV)+12)
K=8
k=255
ff=int32(*_u8(a,uint32(int32(uint32(aX)>>(uint(K)%32))&k)+uint32(_consts[137])))
aY= *_i32(a,uint32(aV))
fg=int32(*_u8(a,uint32(aY&k)+uint32(_consts[137])))
aZ= *_i32(a,uint32(aV)+8)
L=16
fh=int32(*_u8(a,uint32(int32(uint32(aZ)>>(uint(L)%32))&k)+uint32(_consts[137])))
a0= *_i32(a,uint32(aV)+4)
N=24
fi=int32(*_u8(a,uint32(int32(uint32(a0)>>(uint(N)%32)))+uint32(_consts[137])))
fj=Fn36896(m,ff<<(uint(K)%32)|fg|fh<<(uint(L)%32)|fi<<(uint(N)%32))
a=m.M
*_i32(a,uint32(aU))=fe^fj
fk= *_i32(a,uint32(aW)+4)
fl=int32(*_u8(a,uint32(a0&k)+uint32(_consts[137])))
fm=int32(*_u8(a,uint32(int32(uint32(aY)>>(uint(K)%32))&k)+uint32(_consts[137])))
fn=int32(*_u8(a,uint32(int32(uint32(aX)>>(uint(L)%32))&k)+uint32(_consts[137])))
fo=int32(*_u8(a,uint32(int32(uint32(aZ)>>(uint(N)%32)))+uint32(_consts[137])))
fp=Fn36896(m,fl|fm<<(uint(K)%32)|fn<<(uint(L)%32)|fo<<(uint(N)%32))
a=m.M
*_i32(a,uint32(aU)+4)=fk^fp
fq= *_i32(a,uint32(aW)+8)
fr=int32(*_u8(a,uint32(aZ&k)+uint32(_consts[137])))
fs=int32(*_u8(a,uint32(int32(uint32(a0)>>(uint(K)%32))&k)+uint32(_consts[137])))
ft=int32(*_u8(a,uint32(int32(uint32(aY)>>(uint(L)%32))&k)+uint32(_consts[137])))
fu=int32(*_u8(a,uint32(int32(uint32(aX)>>(uint(N)%32)))+uint32(_consts[137])))
fv=Fn36896(m,fr|fs<<(uint(K)%32)|ft<<(uint(L)%32)|fu<<(uint(N)%32))
a=m.M
*_i32(a,uint32(aU)+8)=fq^fv
fw= *_i32(a,uint32(aW)+12)
fx=int32(*_u8(a,uint32(aX&k)+uint32(_consts[137])))
fy=int32(*_u8(a,uint32(int32(uint32(aZ)>>(uint(K)%32))&k)+uint32(_consts[137])))
fz=int32(*_u8(a,uint32(int32(uint32(a0)>>(uint(L)%32))&k)+uint32(_consts[137])))
fA=int32(*_u8(a,uint32(int32(uint32(aY)>>(uint(N)%32)))+uint32(_consts[137])))
fB=Fn36896(m,fx|fy<<(uint(K)%32)|fz<<(uint(L)%32)|fA<<(uint(N)%32))
a=m.M
*_i32(a,uint32(aU)+12)=fw^fB
bL= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bL
bM= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bM
*_i64(a,uint32(b)+48)=bM
*_i64(a,uint32(b)+56)=bL
gS= *_i64(a,uint32(b)+544)
*_i64(a,uint32(b)+32)=gS
gT= *_i64(a,uint32(b)+552)
*_i64(a,uint32(b)+40)=gT
a1=b+496
a2=b+48
a3=b+32
fC= *_i32(a,uint32(a3))
a4= *_i32(a,uint32(a2)+12)
O=8
l=255
fD=int32(*_u8(a,uint32(int32(uint32(a4)>>(uint(O)%32))&l)+uint32(_consts[137])))
a5= *_i32(a,uint32(a2))
fE=int32(*_u8(a,uint32(a5&l)+uint32(_consts[137])))
a6= *_i32(a,uint32(a2)+8)
P=16
fF=int32(*_u8(a,uint32(int32(uint32(a6)>>(uint(P)%32))&l)+uint32(_consts[137])))
a7= *_i32(a,uint32(a2)+4)
Q=24
fG=int32(*_u8(a,uint32(int32(uint32(a7)>>(uint(Q)%32)))+uint32(_consts[137])))
fH=Fn36896(m,fD<<(uint(O)%32)|fE|fF<<(uint(P)%32)|fG<<(uint(Q)%32))
a=m.M
*_i32(a,uint32(a1))=fC^fH
fI= *_i32(a,uint32(a3)+4)
fJ=int32(*_u8(a,uint32(a7&l)+uint32(_consts[137])))
fK=int32(*_u8(a,uint32(int32(uint32(a5)>>(uint(O)%32))&l)+uint32(_consts[137])))
fL=int32(*_u8(a,uint32(int32(uint32(a4)>>(uint(P)%32))&l)+uint32(_consts[137])))
fM=int32(*_u8(a,uint32(int32(uint32(a6)>>(uint(Q)%32)))+uint32(_consts[137])))
fN=Fn36896(m,fJ|fK<<(uint(O)%32)|fL<<(uint(P)%32)|fM<<(uint(Q)%32))
a=m.M
*_i32(a,uint32(a1)+4)=fI^fN
fO= *_i32(a,uint32(a3)+8)
fP=int32(*_u8(a,uint32(a6&l)+uint32(_consts[137])))
fQ=int32(*_u8(a,uint32(int32(uint32(a7)>>(uint(O)%32))&l)+uint32(_consts[137])))
fR=int32(*_u8(a,uint32(int32(uint32(a5)>>(uint(P)%32))&l)+uint32(_consts[137])))
fS=int32(*_u8(a,uint32(int32(uint32(a4)>>(uint(Q)%32)))+uint32(_consts[137])))
fT=Fn36896(m,fP|fQ<<(uint(O)%32)|fR<<(uint(P)%32)|fS<<(uint(Q)%32))
a=m.M
*_i32(a,uint32(a1)+8)=fO^fT
fU= *_i32(a,uint32(a3)+12)
fV=int32(*_u8(a,uint32(a4&l)+uint32(_consts[137])))
fW=int32(*_u8(a,uint32(int32(uint32(a6)>>(uint(O)%32))&l)+uint32(_consts[137])))
fX=int32(*_u8(a,uint32(int32(uint32(a7)>>(uint(P)%32))&l)+uint32(_consts[137])))
fY=int32(*_u8(a,uint32(int32(uint32(a5)>>(uint(Q)%32)))+uint32(_consts[137])))
fZ=Fn36896(m,fV|fW<<(uint(O)%32)|fX<<(uint(P)%32)|fY<<(uint(Q)%32))
a=m.M
*_i32(a,uint32(a1)+12)=fU^fZ
bN= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bN
bO= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bO
*_i64(a,uint32(b)+16)=bO
*_i64(a,uint32(b)+24)=bN
gU= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b))=gU
gV= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+8)=gV
a8=b+496
p=16
a9=b+p
f0= *_i32(a,uint32(b))
ba= *_i32(a,uint32(a9)+12)
R=8
n=255
f1=int32(*_u8(a,uint32(int32(uint32(ba)>>(uint(R)%32))&n)+uint32(_consts[137])))
bb= *_i32(a,uint32(a9))
f2=int32(*_u8(a,uint32(bb&n)+uint32(_consts[137])))
bc= *_i32(a,uint32(a9)+8)
f3=int32(*_u8(a,uint32(int32(uint32(bc)>>(uint(p)%32))&n)+uint32(_consts[137])))
bd= *_i32(a,uint32(a9)+4)
S=24
f4=int32(*_u8(a,uint32(int32(uint32(bd)>>(uint(S)%32)))+uint32(_consts[137])))
*_i32(a,uint32(a8))=f0^(f1<<(uint(R)%32)|f2|f3<<(uint(p)%32)|f4<<(uint(S)%32))
f5= *_i32(a,uint32(b)+4)
f6=int32(*_u8(a,uint32(bd&n)+uint32(_consts[137])))
f7=int32(*_u8(a,uint32(int32(uint32(bb)>>(uint(R)%32))&n)+uint32(_consts[137])))
f8=int32(*_u8(a,uint32(int32(uint32(ba)>>(uint(p)%32))&n)+uint32(_consts[137])))
f9=int32(*_u8(a,uint32(int32(uint32(bc)>>(uint(S)%32)))+uint32(_consts[137])))
*_i32(a,uint32(a8)+4)=f5^(f6|f7<<(uint(R)%32)|f8<<(uint(p)%32)|f9<<(uint(S)%32))
ga= *_i32(a,uint32(b)+8)
gb=int32(*_u8(a,uint32(bc&n)+uint32(_consts[137])))
gc=int32(*_u8(a,uint32(int32(uint32(bd)>>(uint(R)%32))&n)+uint32(_consts[137])))
gd=int32(*_u8(a,uint32(int32(uint32(bb)>>(uint(p)%32))&n)+uint32(_consts[137])))
ge=int32(*_u8(a,uint32(int32(uint32(ba)>>(uint(S)%32)))+uint32(_consts[137])))
*_i32(a,uint32(a8)+8)=ga^(gb|gc<<(uint(R)%32)|gd<<(uint(p)%32)|ge<<(uint(S)%32))
gf= *_i32(a,uint32(b)+12)
gg=int32(*_u8(a,uint32(ba&n)+uint32(_consts[137])))
gh=int32(*_u8(a,uint32(int32(uint32(bc)>>(uint(R)%32))&n)+uint32(_consts[137])))
gi=int32(*_u8(a,uint32(int32(uint32(bd)>>(uint(p)%32))&n)+uint32(_consts[137])))
gj=int32(*_u8(a,uint32(int32(uint32(bb)>>(uint(S)%32)))+uint32(_consts[137])))
*_i32(a,uint32(a8)+12)=gf^(gg|gh<<(uint(R)%32)|gi<<(uint(p)%32)|gj<<(uint(S)%32))
bP= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bP
bQ= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bQ
*_i64(a,uint32(l0+8))=bP
*_i64(a,uint32(l0))=bQ
m.G0=b+704
return
}
func Fn37056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,c,aQ,cc,cd,aR,v,ce,cf,aS,o,cg,ch,aT,w int32
var ci,cj,aU,p,ck,cl,aV,x,cm,cn,aW,q,co,cp,aX,y int32
var cq,cr,aY,r,cs,ct,aZ,z,cu,cv,a0,s,cw,cx,a1,A int32
var cy,cz,a2,t,cA,cB,a3,B,cC,cD,a4,u,cE,cF,a5,C int32
var cG,cH,a6,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU int32
var cV,cW,ak,al,am,an,D,E,F,G,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,e,H,f,ao,g,bg,I,ap,bh,h,aq,J,K int32
var L,ar,N,as,bi,at,bj,au,O,P,av,bk,bl,aw,Q,R int32
var ax,bm,ay,S,T,az,bn,bo,cX,bp,cY,bq,cZ,br,c0,bs int32
var c1,bt,c2,bu,c3,bv,c4,bw,c5,bx,c6,by,c7,bz,c8,bA int32
var c9,bB,da,bC,db,bD,dc,dd,de,df,dg,dh,di,dj,dk,dl int32
var dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB int32
var dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR int32
var dS,dT,dU,dV,dW,dX,dY,aA,aB,aC,aD,U,V,W,X,bE int32
var bF,bG,bH,bI,bJ,bK,bL,bM,i,Y,j,aE,k,bN,Z,aF int32
var bO,l,aG,aa,ab,ac,aH,ad,aI,bP,aJ,bQ,aK,ae,af,aL int32
var bR,bS,aM,ag,ah,aN,bT,aO,ai,aj,aP,bU,bV,dZ,bW,d0 int32
var bX,d1,bY,d2,bZ,d3,b0,d4,b1,d5,b2,d6,b3,d7,b4,d8 int32
var b5,d9,b6,ea,b7,eb,b8,ec,b9,ed,ca,ee,n,cb int32
var ef,eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu int64
var ev,ew,ex,ey,ez,eA,eB,eC int64
d=l0+l3<<7+ -64
ef= *_i64(a,uint32(d)+56)
*_i64(a,uint32(l2)+56)=ef
eg= *_i64(a,uint32(d)+48)
*_i64(a,uint32(l2)+48)=eg
eh= *_i64(a,uint32(d)+40)
*_i64(a,uint32(l2)+40)=eh
ei= *_i64(a,uint32(d)+32)
*_i64(a,uint32(l2)+32)=ei
ej= *_i64(a,uint32(d)+24)
*_i64(a,uint32(l2)+24)=ej
ek= *_i64(a,uint32(d)+16)
*_i64(a,uint32(l2)+16)=ek
el= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l2)+8)=el
em= *_i64(a,uint32(d))
*_i64(a,uint32(l2))=em
b=l0
c=l1
aQ=0
for{cc= *_i32(a,uint32(l2))
cd= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=cc^cd
aR=4
v=l2+aR
ce= *_i32(a,uint32(v))
cf= *_i32(a,uint32(b+aR))
*_i32(a,uint32(v))=ce^cf
aS=8
o=l2+aS
cg= *_i32(a,uint32(o))
ch= *_i32(a,uint32(b+aS))
*_i32(a,uint32(o))=cg^ch
aT=12
w=l2+aT
ci= *_i32(a,uint32(w))
cj= *_i32(a,uint32(b+aT))
*_i32(a,uint32(w))=ci^cj
aU=16
p=l2+aU
ck= *_i32(a,uint32(p))
cl= *_i32(a,uint32(b+aU))
*_i32(a,uint32(p))=ck^cl
aV=20
x=l2+aV
cm= *_i32(a,uint32(x))
cn= *_i32(a,uint32(b+aV))
*_i32(a,uint32(x))=cm^cn
aW=24
q=l2+aW
co= *_i32(a,uint32(q))
cp= *_i32(a,uint32(b+aW))
*_i32(a,uint32(q))=co^cp
aX=28
y=l2+aX
cq= *_i32(a,uint32(y))
cr= *_i32(a,uint32(b+aX))
*_i32(a,uint32(y))=cq^cr
aY=32
r=l2+aY
cs= *_i32(a,uint32(r))
ct= *_i32(a,uint32(b+aY))
*_i32(a,uint32(r))=cs^ct
aZ=36
z=l2+aZ
cu= *_i32(a,uint32(z))
cv= *_i32(a,uint32(b+aZ))
*_i32(a,uint32(z))=cu^cv
a0=40
s=l2+a0
cw= *_i32(a,uint32(s))
cx= *_i32(a,uint32(b+a0))
*_i32(a,uint32(s))=cw^cx
a1=44
A=l2+a1
cy= *_i32(a,uint32(A))
cz= *_i32(a,uint32(b+a1))
*_i32(a,uint32(A))=cy^cz
a2=48
t=l2+a2
cA= *_i32(a,uint32(t))
cB= *_i32(a,uint32(b+a2))
*_i32(a,uint32(t))=cA^cB
a3=52
B=l2+a3
cC= *_i32(a,uint32(B))
cD= *_i32(a,uint32(b+a3))
*_i32(a,uint32(B))=cC^cD
a4=56
u=l2+a4
cE= *_i32(a,uint32(u))
cF= *_i32(a,uint32(b+a4))
*_i32(a,uint32(u))=cE^cF
a5=60
C=l2+a5
cG= *_i32(a,uint32(C))
cH= *_i32(a,uint32(b+a5))
a6=cG^cH
*_i32(a,uint32(C))=a6
cI= *_i32(a,uint32(u))
cJ= *_i32(a,uint32(B))
cK= *_i32(a,uint32(t))
cL= *_i32(a,uint32(A))
cM= *_i32(a,uint32(s))
cN= *_i32(a,uint32(z))
cO= *_i32(a,uint32(r))
cP= *_i32(a,uint32(y))
cQ= *_i32(a,uint32(q))
cR= *_i32(a,uint32(x))
cS= *_i32(a,uint32(p))
cT= *_i32(a,uint32(w))
cU= *_i32(a,uint32(o))
cV= *_i32(a,uint32(v))
cW= *_i32(a,uint32(l2))
ak=cQ
al=cV
am=cK
an=cL
D=cM
E=cR
F=cW
G=a6
a7=cP
a8=cS
a9=cT
ba=cU
bb=cO
bc=cJ
bd=cI
be=cN
bf= -2
for{e=7
H=base.I32_rotl(am+F,e)^a8
f=9
ao=base.I32_rotl(H+F,f)^bb
g=13
bg=base.I32_rotl(ao+H,g)^am
I=base.I32_rotl(an+G,e)^a9
ap=base.I32_rotl(I+G,f)^a7
bh=base.I32_rotl(ap+I,g)^an
h=18
aq=base.I32_rotl(bh+ap,h)^G
J=base.I32_rotl(ak+D,e)^bd
K=bg^base.I32_rotl(aq+J,e)
L=base.I32_rotl(al+E,e)^be
ar=base.I32_rotl(L+E,f)^bc
N=base.I32_rotl(K+aq,f)^ar
as=base.I32_rotl(N+K,g)^J
bi=base.I32_rotl(as+N,h)^aq
at=base.I32_rotl(J+D,f)^ba
bj=base.I32_rotl(J+at,g)^ak
au=base.I32_rotl(bj+at,h)^D
O=bh^base.I32_rotl(au+L,e)
P=base.I32_rotl(O+au,f)^ao
av=base.I32_rotl(P+O,g)^L
bk=base.I32_rotl(av+P,h)^au
bl=base.I32_rotl(L+ar,g)^al
aw=base.I32_rotl(ar+bl,h)^E
Q=bj^base.I32_rotl(aw+H,e)
R=ap^base.I32_rotl(Q+aw,f)
ax=base.I32_rotl(R+Q,g)^H
bm=base.I32_rotl(ax+R,h)^aw
ay=base.I32_rotl(ao+bg,h)^F
S=base.I32_rotl(I+ay,e)^bl
T=base.I32_rotl(S+ay,f)^at
az=base.I32_rotl(T+S,g)^I
bn=base.I32_rotl(az+T,h)^ay
bo=bf+2
if uint32(bo)<6{ak=Q
al=S
am=K
an=O
D=bk
E=bm
F=bn
G=bi
a7=R
a8=ax
a9=az
ba=T
bb=P
bc=N
bd=as
be=av
bf=bo
continue
}
break
break
}
cX= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=cX+bn
bp=l2+4
cY= *_i32(a,uint32(bp))
*_i32(a,uint32(bp))=cY+S
bq=l2+8
cZ= *_i32(a,uint32(bq))
*_i32(a,uint32(bq))=cZ+T
br=l2+12
c0= *_i32(a,uint32(br))
*_i32(a,uint32(br))=c0+az
bs=l2+16
c1= *_i32(a,uint32(bs))
*_i32(a,uint32(bs))=c1+ax
bt=l2+20
c2= *_i32(a,uint32(bt))
*_i32(a,uint32(bt))=c2+bm
bu=l2+24
c3= *_i32(a,uint32(bu))
*_i32(a,uint32(bu))=c3+Q
bv=l2+28
c4= *_i32(a,uint32(bv))
*_i32(a,uint32(bv))=c4+R
bw=l2+32
c5= *_i32(a,uint32(bw))
*_i32(a,uint32(bw))=c5+P
bx=l2+36
c6= *_i32(a,uint32(bx))
*_i32(a,uint32(bx))=c6+av
by=l2+40
c7= *_i32(a,uint32(by))
*_i32(a,uint32(by))=c7+bk
bz=l2+44
c8= *_i32(a,uint32(bz))
*_i32(a,uint32(bz))=c8+O
bA=l2+48
c9= *_i32(a,uint32(bA))
*_i32(a,uint32(bA))=c9+K
bB=l2+52
da= *_i32(a,uint32(bB))
*_i32(a,uint32(bB))=da+N
bC=l2+56
db= *_i32(a,uint32(bC))
*_i32(a,uint32(bC))=db+as
bD=l2+60
dc= *_i32(a,uint32(bD))
*_i32(a,uint32(bD))=dc+bi
en= *_i64(a,uint32(u))
*_i64(a,uint32(c)+56)=en
eo= *_i64(a,uint32(t))
*_i64(a,uint32(c)+48)=eo
ep= *_i64(a,uint32(s))
*_i64(a,uint32(c)+40)=ep
eq= *_i64(a,uint32(r))
*_i64(a,uint32(c)+32)=eq
er= *_i64(a,uint32(q))
*_i64(a,uint32(c)+24)=er
es= *_i64(a,uint32(p))
*_i64(a,uint32(c)+16)=es
et= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=et
eu= *_i64(a,uint32(l2))
*_i64(a,uint32(c))=eu
dd= *_i32(a,uint32(l2))
de= *_i32(a,uint32(b- -64))
*_i32(a,uint32(l2))=dd^de
df= *_i32(a,uint32(v))
dg= *_i32(a,uint32(b+68))
*_i32(a,uint32(v))=df^dg
dh= *_i32(a,uint32(o))
di= *_i32(a,uint32(b+72))
*_i32(a,uint32(o))=dh^di
dj= *_i32(a,uint32(w))
dk= *_i32(a,uint32(b+76))
*_i32(a,uint32(w))=dj^dk
dl= *_i32(a,uint32(p))
dm= *_i32(a,uint32(b+80))
*_i32(a,uint32(p))=dl^dm
dn= *_i32(a,uint32(x))
do= *_i32(a,uint32(b+84))
*_i32(a,uint32(x))=dn^do
dp= *_i32(a,uint32(q))
dq= *_i32(a,uint32(b+88))
*_i32(a,uint32(q))=dp^dq
dr= *_i32(a,uint32(y))
ds= *_i32(a,uint32(b+92))
*_i32(a,uint32(y))=dr^ds
dt= *_i32(a,uint32(r))
du= *_i32(a,uint32(b+96))
*_i32(a,uint32(r))=dt^du
dv= *_i32(a,uint32(z))
dw= *_i32(a,uint32(b+100))
*_i32(a,uint32(z))=dv^dw
dx= *_i32(a,uint32(s))
dy= *_i32(a,uint32(b+104))
*_i32(a,uint32(s))=dx^dy
dz= *_i32(a,uint32(A))
dA= *_i32(a,uint32(b+108))
*_i32(a,uint32(A))=dz^dA
dB= *_i32(a,uint32(t))
dC= *_i32(a,uint32(b+112))
*_i32(a,uint32(t))=dB^dC
dD= *_i32(a,uint32(B))
dE= *_i32(a,uint32(b+116))
*_i32(a,uint32(B))=dD^dE
dF= *_i32(a,uint32(u))
dG= *_i32(a,uint32(b+120))
*_i32(a,uint32(u))=dF^dG
dH= *_i32(a,uint32(C))
dI= *_i32(a,uint32(b+124))
*_i32(a,uint32(C))=dH^dI
dJ= *_i32(a,uint32(l2+60))
dK= *_i32(a,uint32(l2+56))
dL= *_i32(a,uint32(l2+52))
dM= *_i32(a,uint32(l2+48))
dN= *_i32(a,uint32(l2+44))
dO= *_i32(a,uint32(l2+40))
dP= *_i32(a,uint32(l2+36))
dQ= *_i32(a,uint32(l2+32))
dR= *_i32(a,uint32(l2+28))
dS= *_i32(a,uint32(l2+24))
dT= *_i32(a,uint32(l2+20))
dU= *_i32(a,uint32(l2+16))
dV= *_i32(a,uint32(l2+12))
dW= *_i32(a,uint32(l2+8))
dX= *_i32(a,uint32(l2+4))
dY= *_i32(a,uint32(l2))
aA=dS
aB=dX
aC=dM
aD=dN
U=dO
V=dT
W=dY
X=dJ
bE=dR
bF=dU
bG=dV
bH=dW
bI=dQ
bJ=dL
bK=dK
bL=dP
bM= -2
for{i=7
Y=base.I32_rotl(aC+W,i)^bF
j=9
aE=base.I32_rotl(Y+W,j)^bI
k=13
bN=base.I32_rotl(aE+Y,k)^aC
Z=base.I32_rotl(aD+X,i)^bG
aF=base.I32_rotl(Z+X,j)^bE
bO=base.I32_rotl(aF+Z,k)^aD
l=18
aG=base.I32_rotl(bO+aF,l)^X
aa=base.I32_rotl(aA+U,i)^bK
ab=bN^base.I32_rotl(aG+aa,i)
ac=base.I32_rotl(aB+V,i)^bL
aH=base.I32_rotl(ac+V,j)^bJ
ad=base.I32_rotl(ab+aG,j)^aH
aI=base.I32_rotl(ad+ab,k)^aa
bP=base.I32_rotl(aI+ad,l)^aG
aJ=base.I32_rotl(aa+U,j)^bH
bQ=base.I32_rotl(aa+aJ,k)^aA
aK=base.I32_rotl(bQ+aJ,l)^U
ae=bO^base.I32_rotl(aK+ac,i)
af=base.I32_rotl(ae+aK,j)^aE
aL=base.I32_rotl(af+ae,k)^ac
bR=base.I32_rotl(aL+af,l)^aK
bS=base.I32_rotl(ac+aH,k)^aB
aM=base.I32_rotl(aH+bS,l)^V
ag=bQ^base.I32_rotl(aM+Y,i)
ah=aF^base.I32_rotl(ag+aM,j)
aN=base.I32_rotl(ah+ag,k)^Y
bT=base.I32_rotl(aN+ah,l)^aM
aO=base.I32_rotl(aE+bN,l)^W
ai=base.I32_rotl(Z+aO,i)^bS
aj=base.I32_rotl(ai+aO,j)^aJ
aP=base.I32_rotl(aj+ai,k)^Z
bU=base.I32_rotl(aP+aj,l)^aO
bV=bM+2
if uint32(bV)<6{aA=ag
aB=ai
aC=ab
aD=ae
U=bR
V=bT
W=bU
X=bP
bE=ah
bF=aN
bG=aP
bH=aj
bI=af
bJ=ad
bK=aI
bL=aL
bM=bV
continue
}
break
break
}
dZ= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=dZ+bU
bW=l2+4
d0= *_i32(a,uint32(bW))
*_i32(a,uint32(bW))=d0+ai
bX=l2+8
d1= *_i32(a,uint32(bX))
*_i32(a,uint32(bX))=d1+aj
bY=l2+12
d2= *_i32(a,uint32(bY))
*_i32(a,uint32(bY))=d2+aP
bZ=l2+16
d3= *_i32(a,uint32(bZ))
*_i32(a,uint32(bZ))=d3+aN
b0=l2+20
d4= *_i32(a,uint32(b0))
*_i32(a,uint32(b0))=d4+bT
b1=l2+24
d5= *_i32(a,uint32(b1))
*_i32(a,uint32(b1))=d5+ag
b2=l2+28
d6= *_i32(a,uint32(b2))
*_i32(a,uint32(b2))=d6+ah
b3=l2+32
d7= *_i32(a,uint32(b3))
*_i32(a,uint32(b3))=d7+af
b4=l2+36
d8= *_i32(a,uint32(b4))
*_i32(a,uint32(b4))=d8+aL
b5=l2+40
d9= *_i32(a,uint32(b5))
*_i32(a,uint32(b5))=d9+bR
b6=l2+44
ea= *_i32(a,uint32(b6))
*_i32(a,uint32(b6))=ea+ae
b7=l2+48
eb= *_i32(a,uint32(b7))
*_i32(a,uint32(b7))=eb+ab
b8=l2+52
ec= *_i32(a,uint32(b8))
*_i32(a,uint32(b8))=ec+ad
b9=l2+56
ed= *_i32(a,uint32(b9))
*_i32(a,uint32(b9))=ed+aI
ca=l2+60
ee= *_i32(a,uint32(ca))
*_i32(a,uint32(ca))=ee+bP
n=c+l3<<6
ev= *_i64(a,uint32(u))
*_i64(a,uint32(n)+56)=ev
ew= *_i64(a,uint32(t))
*_i64(a,uint32(n)+48)=ew
ex= *_i64(a,uint32(s))
*_i64(a,uint32(n)+40)=ex
ey= *_i64(a,uint32(r))
*_i64(a,uint32(n)+32)=ey
ez= *_i64(a,uint32(q))
*_i64(a,uint32(n)+24)=ez
eA= *_i64(a,uint32(p))
*_i64(a,uint32(n)+16)=eA
eB= *_i64(a,uint32(o))
*_i64(a,uint32(n)+8)=eB
eC= *_i64(a,uint32(l2))
*_i64(a,uint32(n))=eC
cb=aQ+2
if uint32(cb)<uint32(l3<<1){b=b+128
c=c- -64
aQ=cb
continue
}
break
break
}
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
