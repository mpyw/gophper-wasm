//go:build !arm64 && !amd64

package p153
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p152"
"math"
"unsafe"
)
func Fn547(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,an,b,j,ao,r,ap,aq,A,B,ar,s,t,as,at,au int32
var C,D,av,u,aw,k,E,F,ax,ay,az,v,aA,G,aB,aC int32
var w,aD,H,aE,aF,I,J,aG,K,aH,aI,aJ,aK,g,L,aL int32
var N,h,aM,aN,O,aO,aP,l,aQ,P,Q,aR,R,S,aS,d int32
var T,aT,n,aU,aV,U,aW,aX,aY,aZ,a0,a1,a2,a3,a4,V int32
var W,a5,X,Y,a6,e,Z,a7,o,a8,a9,aa,ba,ab,p,bb int32
var ac,bc,ad,ae,bd,f,af,be,q,bf,bg,ag,bh,c,bi,bj int32
var bk,ah,ai,x,y,z,aj,ak,al,am,bl int32
var bm,bn,bo,bp,bq,br,bs,bt,bu int64
i=0
an=m.G0
b=an-48
m.G0=b
*_i32(a,uint32(b)+44)=i
*_i64(a,uint32(b)+32)=1
*_i64(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)= -2
j= *_i32(a,uint32(l0)+28)
if uint32(j-7)<=4294967291{goto j
}
r=l0+48
ap=int32(*_u8(a,uint32(l0)+56))
if ap==6{goto k
}
A=1
B=Fn11520(m,r,A)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if B==0{ah=r
ai=A
goto e
}
s=B
l:t=l0- -64
as= *_i32(a,uint32(s)+16)
at=int32(*_u8(a,uint32(l0)+72))
if at==6{goto m
}
C=2
D=Fn11520(m,t,C)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if D==0{ah=t
ai=C
goto e
}
u=D
n:aw= *_i32(a,uint32(u)+16)
if j==3{goto c
}
k=l0+96
E=int32(*_u8(a,uint32(l0)+104))
if E!=6{goto o
}
az= *_i32(a,uint32(k))
*_i32(a,uint32(b)+44)=az
f:if uint32(j)<5{goto c
}
v=l0+112
aA=int32(*_u8(a,uint32(l0)+120))
if aA==4{goto p
}
G=5
aB=Fn11526(m,v,b+24,G)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{I=v
J=G
goto q
}
r:if j!=6{goto c
}
w=l0+128
aD=int32(*_u8(a,uint32(l0)+136))
if aD==4{goto s
}
H=6
aE=Fn11526(m,w,b+16,H)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto c
}
I=w
J=H
q:x=I
y=J
z=0
g:aj=x
ak=y
al=z
am=9
t:Fn11503(m,am,ak,0,al,aj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
d:m.G0=b+48
return
j:Fn11502(m,3,6)
a=m.M
ao=m.ExcPending
if ao==0{aj=i
ak=i
al=i
am=1
goto t
}
a:return
e:x=ah
y=ai
z=4
goto g
k:aq= *_i32(a,uint32(r))
s=aq
goto l
m:au= *_i32(a,uint32(t))
u=au
goto n
c:bp= *_i64(a,uint32(b)+16)
if uint64(bp-2147483648)<=18446744069414584319{goto u
}
K= *_i32(a,uint32(b)+44)
if K!=0{goto v
}
bq= *_i64(a,uint32(b)+32)
aJ=Fn591(m,bq)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g=aJ
w:if g!=0{goto h
}
br= *_i64(a,uint32(b)+32)
if br==0{goto h
}
L=0
Fn10898(m,L,2,8775899,L)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
o:F=4
if E==F{goto x
}
ax=Fn11533(m,k,b+44,b+32,4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto f
}
x=k
y=F
z=28
goto g
x: *_i32(a,uint32(b)+44)=0
bm= *_i64(a,uint32(k))
*_i64(a,uint32(b)+32)=bm
goto f
p:bn= *_i64(a,uint32(v))
*_i64(a,uint32(b)+24)=bn
goto r
s:bo= *_i64(a,uint32(w))
*_i64(a,uint32(b)+16)=bo
goto c
u:Fn11511(m,6,8841438,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto d
h:N=0
h=Fn577(m,l0+80,1,N,N,3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if h==0{goto y
}
l=Fn17984(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if l==0{goto z
}
aX=Fn18451(m,l,b+12,g,h)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto i
}
aZ= *_i32(a,uint32(b)+12)
bs= *_i64(a,uint32(b)+24)
a0=Fn545(m,aZ,h,bs)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0== -1{goto i
}
a2= *_i32(a,uint32(b)+12)
bt= *_i64(a,uint32(b)+24)
bu= *_i64(a,uint32(b)+16)
a3=Fn546(m,a2,h,bt,bu)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!= -1{goto A
}
i:V= -1
W=Fn17917(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if W==0{c=V
goto b
}
X= *(*int32)(unsafe.Add(a,_consts[0]))
if X==0{goto B
}
e=X
C:Z=W
D:a7= *_i32(a,uint32(e)+64)
o=base.I32_rem_s(a7+1,int32(16))
*_i32(a,uint32(e)+64)=o
a8= *_i32(a,uint32(e)+68)
if a8==o{goto E
}
F: *_i32(a,uint32(e+o<<2))=Z
aa=Fn17917(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if aa!=0{Z=aa
goto D
}
c=V
b:Fn17985(m,l)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn592(m,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn18570(m,h)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c)
goto d
v:aH=Fn590(m,K+20)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g=aH
goto w
y:aN= *(*int32)(unsafe.Add(a,_consts[1]))
if aN==0{goto G
}
H:Fn592(m,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
G:O=0
Fn10898(m,O,2,8417297,O)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto H
z:P= -1
Q=Fn17917(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if Q==0{c=P
goto b
}
R= *(*int32)(unsafe.Add(a,_consts[0]))
if R==0{goto I
}
d=R
J:T=Q
K:aT= *_i32(a,uint32(d)+64)
n=base.I32_rem_s(aT+1,int32(16))
*_i32(a,uint32(d)+64)=n
aU= *_i32(a,uint32(d)+68)
if aU==n{goto L
}
M: *_i32(a,uint32(d+n<<2))=T
U=Fn17917(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if U!=0{T=U
goto K
}
c=P
goto b
I:S=Fn11492(m,1,72)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=S
d=S
goto J
L:aV=base.I32_rem_s(base.I32_extend8_s(n+1),int32(16))
*_i32(a,uint32(d)+68)=aV
goto M
A:ab=20
p=Fn18457(m,l,u+ab,aw,s+ab,as)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if 0<=p{c=p
goto b
}
ac=Fn17917(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if ac==0{c=p
goto b
}
ad= *(*int32)(unsafe.Add(a,_consts[0]))
if ad==0{goto N
}
f=ad
O:af=ac
P:be= *_i32(a,uint32(f)+64)
q=base.I32_rem_s(be+1,int32(16))
*_i32(a,uint32(f)+64)=q
bf= *_i32(a,uint32(f)+68)
if bf==q{goto Q
}
R: *_i32(a,uint32(f+q<<2))=af
ag=Fn17917(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if ag!=0{af=ag
goto P
}
c=p
goto b
B:Y=Fn11492(m,1,72)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=Y
e=Y
goto C
E:a9=base.I32_rem_s(base.I32_extend8_s(o+1),int32(16))
*_i32(a,uint32(e)+68)=a9
goto F
N:ae=Fn11492(m,1,72)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=ae
f=ae
goto O
Q:bg=base.I32_rem_s(base.I32_extend8_s(q+1),int32(16))
*_i32(a,uint32(f)+68)=bg
goto R
}
func Fn1040(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var W,v,w,b,x,y,z,c,l,X,d,bI,bJ,Y,n,Z int32
var bK,bL,o,p,bM,bN,q,aN,aa,ab,aO,ac,bO,ad,aP,aQ int32
var aR,aS,ae,af,aT,aU,e,f,bP,aV,bQ,aW,bR,aX,bS,ag int32
var aY,aZ,a0,ah,a1,a2,A,B,ai,bT,aj,bU,a3,bV,a4,ak int32
var bW,al,am,a5,bX,an,ao,ap,a6,a7,aq,ar,as,bY,at,bZ int32
var a8,b0,a9,g,h,i,j,au,ba,av,aw,bb,ax,ay,az,aA int32
var k,aB,aC,aD,bc,C,bd,be,bf,aE,D,r,E,s,F,bg int32
var bh,b1,b2,G,bi,aF,bj,aG,aH,aI,bk,bl,H,bm,I,J int32
var b3,b4,K,bn,aJ,b5,b6,L,bo,bp,N,bq,br,bs,t,O int32
var u,P,bt,b7,Q,bu,aK,bv,bw,bx,by,bz,R,bA,S,b8 int32
var T,bB,bC,b9,U,bD,aL,bE,bF,ca,bG,V,bH,aM,cb int32
W=0
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l1)+4)
if uint32(v)<uint32(w){goto e
}
b=w
f:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l1))
if uint32(x)<uint32(y){goto g
}
z=y
h:c=b+z
if uint32(y)<uint32(x){goto i
}
l=y
j:if uint32(w)<uint32(v){goto k
}
X=w
l:d=Fn1044(m,l,X)
a=m.M
bI=m.ExcPending
if bI!=0{goto m
}
bJ= *_i32(a,uint32(d)+8)
Y=1
n=bJ+l+X-Y
Z= *_i32(a,uint32(l1)+4)
bK= *_i32(a,uint32(l1)+8)
bL= *_i32(a,uint32(l1))
o=Z+(bK+bL)-Y
p= *_i32(a,uint32(l0)+4)
bM= *_i32(a,uint32(l0)+8)
bN= *_i32(a,uint32(l0))
q=p+(bM+bN)-Y
if b!=p{goto n
}
ah=Z-b
if ah==0{g=q
h=W
i=n
j=o
goto a
}
if b+1==Z{goto o
}
a1=ah& -2
a2=W
A=n
B=o
p:ai=0
bT=int32(*_i8(a,uint32(B)))
aj=a2+bT
bU=base.B2i32(ai<aj)
if ai<aj{goto q
}
a3=ai
r:bV=a3-aj
*_u8(a,uint32(A))=uint8(bV)
a4=1
ak=0
bW=int32(*_i8(a,uint32(B-a4)))
al=bU+bW
am=base.B2i32(ak<al)
if ak<al{goto s
}
a5=ak
t:bX=a5-al
*_u8(a,uint32(A-a4))=uint8(bX)
an=2
ao=A-an
ap=B-an
a6=a1-an
if a6!=0{a1=a6
a2=am
A=ao
B=ap
goto p
}
if ah&1==0{g=q
h=am
i=ao
j=ap
goto a
}
a7=am
aq=ao
ar=ap
u:as=0
bY=int32(*_i8(a,uint32(ar)))
at=a7+bY
bZ=base.B2i32(as<at)
if as<at{goto v
}
a8=as
w:b0=a8-at
*_u8(a,uint32(aq))=uint8(b0)
a9=1
g=q
h=bZ
i=aq-a9
j=ar-a9
a:if 4<=uint32(c){goto x
}
D=0
r=g
E=h
s=i
F=j
y:if uint32(c)<=uint32(D){t=r
O=E
u=s
goto c
}
bg=1
bh=D|bg
if c&bg!=0{goto z
}
bj=D
aG=r
aH=E
aI=s
bk=F
A:if bh==c{t=aG
O=aH
u=aI
goto c
}
bl=c-bj
H=aG
bm=aH
I=aI
J=bk
B:b3=int32(*_i8(a,uint32(H)))
b4=int32(*_i8(a,uint32(J)))
K=b3-(bm+b4)
if K<0{goto C
}
bn=K
D: *_u8(a,uint32(I))=uint8(bn)
aJ=1
b5=int32(*_i8(a,uint32(H-aJ)))
b6=int32(*_i8(a,uint32(J-aJ)))
L=b5-(b6+int32(uint32(K)>>31))
if L<0{goto E
}
bo=L
F: *_u8(a,uint32(I-aJ))=uint8(bo)
bp=int32(uint32(L)>>31)
N=2
bq=I-N
br=H-N
bs=bl-N
if bs!=0{bl=bs
H=br
bm=bp
I=bq
J=J-N
goto B
}
t=br
O=bp
u=bq
c:P=l-z
if P==0{goto d
}
bt=1
if P&bt!=0{goto G
}
bv=P
bw=t
bx=O
by=u
H:if z+bt==l{goto d
}
bz=bv
R=bw
bA=bx
S=by
I:b8=int32(*_i8(a,uint32(R)))
T=b8-bA
if T<0{goto J
}
bB=T
K: *_u8(a,uint32(S))=uint8(bB)
bC=1
b9=int32(*_i8(a,uint32(R-bC)))
U=b9+T>>31
if U<0{goto L
}
bD=U
M: *_u8(a,uint32(S-bC))=uint8(bD)
aL=2
bE=bz-aL
if bE!=0{bz=bE
R=R-aL
bA=int32(uint32(U)>>31)
S=S-aL
goto I
}
d:bF= *_i32(a,uint32(d)+8)
ca=int32(*_u8(a,uint32(bF)))
if ca!=0{goto b
}
bG= *_i32(a,uint32(d))
if uint32(bG)<2{goto b
}
V=bF+1
bH=bG
N: *_i32(a,uint32(d)+8)=V
aM=bH-1
*_i32(a,uint32(d))=aM
cb=int32(*_u8(a,uint32(V)))
if cb!=0{goto b
}
if 2<=uint32(aM){V=V+1
bH=aM
goto N
}
b:return d
e:b=v
goto f
g:z=x
goto h
i:l=x
goto j
k:X=v
goto l
m:return 0
n:aN=p-b
aa=aN&3
if aa!=0{goto O
}
aS=aN
ae=q
af=n
P:aT=0
if 4294967292<uint32(b-p){g=ae
h=aT
i=af
j=o
goto a
}
aU=aS
e=ae
f=af
Q:bP=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(f))=uint8(bP)
aV=1
bQ=int32(*_u8(a,uint32(e-aV)))
*_u8(a,uint32(f-aV))=uint8(bQ)
aW=2
bR=int32(*_u8(a,uint32(e-aW)))
*_u8(a,uint32(f-aW))=uint8(bR)
aX=3
bS=int32(*_u8(a,uint32(e-aX)))
*_u8(a,uint32(f-aX))=uint8(bS)
ag=4
aY=f-ag
aZ=e-ag
a0=aU-ag
if a0!=0{aU=a0
e=aZ
f=aY
goto Q
}
g=aZ
h=aT
i=aY
j=o
goto a
O:ab=q
aO=aa
ac=n
R:bO=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(ac))=uint8(bO)
ad=1
aP=ac-ad
aQ=ab-ad
aR=aO-ad
if aR!=0{ab=aQ
aO=aR
ac=aP
goto R
}
aS=p-b-aa
ae=aQ
af=aP
goto P
o:a7=W
aq=n
ar=o
goto u
q:a3=10
goto r
s:a5=10
goto t
v:a8=10
goto w
x:au=g
ba=h
av=i
aw=j
bb=4
S:ax=3
ay= *_i32(a,uint32(au-ax))
az=16
aA= -16711936
k=8
aB= *_i32(a,uint32(aw-ax))
aC=int32(uint32((ay^base.I32_rotr(ay,az))&aA)>>(uint(k)%32))^base.I32_rotr(ay,k)-(ba+(int32(uint32((aB^base.I32_rotr(aB,az))&aA)>>(uint(k)%32))^base.I32_rotr(aB,k)))
aD=int32(uint32(aC)>>7)&16843009*-6+aC&252645135
*_i32(a,uint32(av-ax))=int32(uint32((aD^base.I32_rotr(aD,az))&aA)>>(uint(k)%32))^base.I32_rotr(aD,k)
bc=int32(uint32(aC)>>31)
C=4
bd=au-C
be=aw-C
bf=av-C
aE=bb+C
if uint32(aE)<=uint32(c){au=bd
ba=bc
av=bf
aw=be
bb=aE
goto S
}
D=aE-4
r=bd
E=bc
s=bf
F=be
goto y
z:b1=int32(*_i8(a,uint32(r)))
b2=int32(*_i8(a,uint32(F)))
G=b1-(E+b2)
if G<0{goto T
}
bi=G
U: *_u8(a,uint32(s))=uint8(bi)
aF=1
bj=bh
aG=r-aF
aH=int32(uint32(G)>>31)
aI=s-aF
bk=F-aF
goto A
T:bi=G+10
goto U
C:bn=K+10
goto D
E:bo=L+10
goto F
G:b7=int32(*_i8(a,uint32(t)))
Q=b7-O
if Q<0{goto V
}
bu=Q
W: *_u8(a,uint32(u))=uint8(bu)
aK=1
bv=P-aK
bw=t-aK
bx=int32(uint32(Q)>>31)
by=u-aK
goto H
V:bu=Q+10
goto W
J:bB=T+10
goto K
L:bD=U+10
goto M
}
func Fn1583(m*base.Module,l0 int32,l1 int32){a:=m.M
var aZ,b,a0,w,Z,x,aa,y,a1,a2,a3,a4,a5,a6,a7,a8 int32
var z,a9,ab,f,ac,ba,bb,ad,bc,ae,bd,af,ag,j,be,ah int32
var A,k,ai,aj,B,bf,ak,C,bg,bh,D,bi,bj,bk,bl,al int32
var bm,am,an,d,E,bn,bo,g,ao,bp,bq,ap,br,aq,bs,ar int32
var as,l,bt,at,F,n,au,av,G,bu,aw,H,bv,bw,I,bx int32
var by,bz,bA,ax,bB,J,ay,az,c,bC,K,bD,bE,h,aA,bF int32
var bG,aB,bH,aC,bI,aD,aE,o,bJ,aF,L,p,aG,aH,N,bK int32
var aI,O,bL,bM,P,bN,bO,bP,bQ,aJ,bR,Q,aK,e,R,bS int32
var bT,i,aL,bU,bV,aM,bW,aN,bX,aO,aP,q,bY,aQ,S,r int32
var aR,aS,T,bZ,aT,U,b0,b1,V,b2,b3,b4,b5,aU,b6,W int32
var aV,b7,aW,X,aX,Y,aY,b8,b9 int32
var s,ca,cb,cc,t,cd,ce,cf,u,cg,ch,ci,v,cj,ck,cl int64
_,_,_,_=bj,by,bO,b3
aZ=m.G0
b=aZ-96
m.G0=b
a0= *_i32(a,uint32(l1)+4)
switch a0-1{case 0:goto z
case 1:goto A
default:}
b:m.G0=b+96
return
z:a5= *_i32(a,uint32(l1)+12)
if a5!=0{goto g
}
a6= *_i32(a,uint32(l1)+44)
if a6!=0{goto g
}
a7= *_i32(a,uint32(l1)+36)
a8= *_i32(a,uint32(l1)+48)
if a7==a8{goto b
}
g:z=0
Fn13253(m,b+8,z,z,z)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b)+72)=l0
*_i64(a,uint32(b)+64)=0
ab= *_i32(a,uint32(l1)+36)
if ab==0{goto h
}
f=b+8
s=base.I64_rotl(base.I64_extend_i32_u(ab),int64(60))
ac=0
ba=int32(*_u8(a,uint32(f)+8))
if ba&4!=0{goto B
}
ae= *_i32(a,uint32(f)+16)
bd= *_i32(a,uint32(f)+12)
af= *_i32(a,uint32(ae+(bd|base.I32_wrap_i64(s))<<2))
if af== -1{A=ac
goto c
}
ag=af
C:j=ag+ae
cb= *_i64(a,uint32(j)+16)
if cb!=s{goto i
}
be= *_i32(a,uint32(j)+24)
if be!=0{goto i
}
k=j
j:if k==0{goto D
}
al= *_i32(a,uint32(k))
bm= *_i32(a,uint32(l1)+36)
if al==bm{goto h
}
am=al
E: *_i32(a,uint32(l1)+36)=am
h:an= *_i32(a,uint32(l1)+44)
if an!=0{goto F
}
G:az= *_i32(a,uint32(l1)+12)
if az==0{goto k
}
c=az
l:bC= *_i32(a,uint32(c)+4)
if bC!=1{goto m
}
K= *_i32(a,uint32(c)+36)
if K==0{goto n
}
bD= *_i32(a,uint32(b)+64)
if bD==K{goto H
}
h=b+8
u=base.I64_rotl(base.I64_extend_i32_u(K),int64(60))
aA=0
bF=int32(*_u8(a,uint32(h)+8))
if bF&4!=0{goto I
}
aC= *_i32(a,uint32(h)+16)
bI= *_i32(a,uint32(h)+12)
aD= *_i32(a,uint32(aC+(bI|base.I32_wrap_i64(u))<<2))
if aD== -1{L=aA
goto d
}
aE=aD
J:o=aE+aC
ch= *_i64(a,uint32(o)+16)
if ch!=u{goto o
}
bJ= *_i32(a,uint32(o)+24)
if bJ!=0{goto o
}
p=o
p:if p==0{goto K
}
aJ= *_i32(a,uint32(p))
bR= *_i32(a,uint32(c)+36)
if aJ==bR{goto n
}
Q=aJ
q: *_i32(a,uint32(c)+36)=Q
n:aK= *_i32(a,uint32(c)+44)
if aK!=0{goto L
}
M:b7= *_i32(a,uint32(c)+4)
if b7!=1{goto m
}
aW= *_i32(a,uint32(c)+12)
if aW!=0{c=aW
goto l
}
m:X=c
N:aX= *_i32(a,uint32(X)+24)
if aX!=0{c=aX
goto l
}
Y= *_i32(a,uint32(X)+20)
if Y==l1{goto k
}
if Y!=0{X=Y
goto N
}
aY=0
Fn13876(m,aY,9479599,aY)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
k:Fn13313(m,b+8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto b
A:w= *_i32(a,uint32(l1)+36)
if w==0{goto b
}
Z= *_i32(a,uint32(w)+8)
if Z!=0{goto O
}
x=9844351
P:aa= *_i32(a,uint32(w)+12)
if aa!=0{goto Q
}
y=9844351
R:a1=Fn37997(m,y)
a=m.M
a2=Fn37997(m,x)
a=m.M
a3=Fn1575(m,l0,y,a1,x,a2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l1)+36)=a3
goto b
O:x=Z
goto P
Q:y=aa
goto R
a:return
c:k=A
goto j
B:ca=int64(*_u32(a,uint32(f)+20))
if uint64(s)<uint64(ca){goto S
}
T:k=0
goto j
S:bb= *_i32(a,uint32(f)+16)
ad=bb+base.I32_wrap_i64(s)<<4
bc=int32(*_u8(a,uint32(ad)+8))
if bc!=0{A=ad
goto c
}
goto T
U:A=ac
goto c
i:ah= *_i32(a,uint32(j)+12)
if ah!= -1{ag=ah
goto C
}
goto U
D:ai= *_i32(a,uint32(l1)+36)
aj= *_i32(a,uint32(ai)+8)
if aj!=0{goto V
}
B=9844351
W:bf= *_i32(a,uint32(b)+72)
ak= *_i32(a,uint32(ai)+12)
if ak!=0{goto X
}
C=9844351
Y:bg=Fn37997(m,C)
a=m.M
bh=Fn37997(m,B)
a=m.M
D=Fn1575(m,bf,C,bg,B,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
cc=int64(*_u32(a,uint32(l1)+36))
*_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=D
bj=Fn13300(m,b+8,base.I64_rotl(cc,int64(60)),b+80)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(b)+68)=D
bl= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+64)=bl
am=D
goto E
V:B=aj
goto W
X:C=ak
goto Y
F:d=an
Z:E= *_i32(a,uint32(d)+36)
if E==0{goto r
}
bn= *_i32(a,uint32(b)+64)
if bn==E{goto aa
}
g=b+8
t=base.I64_rotl(base.I64_extend_i32_u(E),int64(60))
ao=0
bp=int32(*_u8(a,uint32(g)+8))
if bp&4!=0{goto ab
}
aq= *_i32(a,uint32(g)+16)
bs= *_i32(a,uint32(g)+12)
ar= *_i32(a,uint32(aq+(bs|base.I32_wrap_i64(t))<<2))
if ar== -1{F=ao
goto e
}
as=ar
ac:l=as+aq
ce= *_i64(a,uint32(l)+16)
if ce!=t{goto s
}
bt= *_i32(a,uint32(l)+24)
if bt!=0{goto s
}
n=l
t:if n==0{goto ad
}
ax= *_i32(a,uint32(n))
bB= *_i32(a,uint32(d)+36)
if ax==bB{goto r
}
J=ax
u: *_i32(a,uint32(d)+36)=J
r:ay= *_i32(a,uint32(d)+24)
if ay!=0{d=ay
goto Z
}
goto G
aa:bo= *_i32(a,uint32(b)+68)
J=bo
goto u
e:n=F
goto t
ab:cd=int64(*_u32(a,uint32(g)+20))
if uint64(t)<uint64(cd){goto ae
}
af:n=0
goto t
ae:bq= *_i32(a,uint32(g)+16)
ap=bq+base.I32_wrap_i64(t)<<4
br=int32(*_u8(a,uint32(ap)+8))
if br!=0{F=ap
goto e
}
goto af
ag:F=ao
goto e
s:at= *_i32(a,uint32(l)+12)
if at!= -1{as=at
goto ac
}
goto ag
ad:au= *_i32(a,uint32(d)+36)
av= *_i32(a,uint32(au)+8)
if av!=0{goto ah
}
G=9844351
ai:bu= *_i32(a,uint32(b)+72)
aw= *_i32(a,uint32(au)+12)
if aw!=0{goto aj
}
H=9844351
ak:bv=Fn37997(m,H)
a=m.M
bw=Fn37997(m,G)
a=m.M
I=Fn1575(m,bu,H,bv,G,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
cf=int64(*_u32(a,uint32(d)+36))
*_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=I
by=Fn13300(m,b+8,base.I64_rotl(cf,int64(60)),b+80)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(b)+68)=I
bA= *_i32(a,uint32(d)+36)
*_i32(a,uint32(b)+64)=bA
J=I
goto u
ah:G=av
goto ai
aj:H=aw
goto ak
H:bE= *_i32(a,uint32(b)+68)
Q=bE
goto q
d:p=L
goto p
I:cg=int64(*_u32(a,uint32(h)+20))
if uint64(u)<uint64(cg){goto al
}
am:p=0
goto p
al:bG= *_i32(a,uint32(h)+16)
aB=bG+base.I32_wrap_i64(u)<<4
bH=int32(*_u8(a,uint32(aB)+8))
if bH!=0{L=aB
goto d
}
goto am
an:L=aA
goto d
o:aF= *_i32(a,uint32(o)+12)
if aF!= -1{aE=aF
goto J
}
goto an
K:aG= *_i32(a,uint32(c)+36)
aH= *_i32(a,uint32(aG)+8)
if aH!=0{goto ao
}
N=9844351
ap:bK= *_i32(a,uint32(b)+72)
aI= *_i32(a,uint32(aG)+12)
if aI!=0{goto aq
}
O=9844351
ar:bL=Fn37997(m,O)
a=m.M
bM=Fn37997(m,N)
a=m.M
P=Fn1575(m,bK,O,bL,N,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ci=int64(*_u32(a,uint32(c)+36))
*_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=P
bO=Fn13300(m,b+8,base.I64_rotl(ci,int64(60)),b+80)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(b)+68)=P
bQ= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+64)=bQ
Q=P
goto q
ao:N=aH
goto ap
aq:O=aI
goto ar
L:e=aK
as:R= *_i32(a,uint32(e)+36)
if R==0{goto v
}
bS= *_i32(a,uint32(b)+64)
if bS==R{goto at
}
i=b+8
v=base.I64_rotl(base.I64_extend_i32_u(R),int64(60))
aL=0
bU=int32(*_u8(a,uint32(i)+8))
if bU&4!=0{goto au
}
aN= *_i32(a,uint32(i)+16)
bX= *_i32(a,uint32(i)+12)
aO= *_i32(a,uint32(aN+(bX|base.I32_wrap_i64(v))<<2))
if aO== -1{S=aL
goto f
}
aP=aO
av:q=aP+aN
ck= *_i64(a,uint32(q)+16)
if ck!=v{goto w
}
bY= *_i32(a,uint32(q)+24)
if bY!=0{goto w
}
r=q
x:if r==0{goto aw
}
aU= *_i32(a,uint32(r))
b6= *_i32(a,uint32(e)+36)
if aU==b6{goto v
}
W=aU
y: *_i32(a,uint32(e)+36)=W
v:aV= *_i32(a,uint32(e)+24)
if aV!=0{e=aV
goto as
}
goto M
at:bT= *_i32(a,uint32(b)+68)
W=bT
goto y
f:r=S
goto x
au:cj=int64(*_u32(a,uint32(i)+20))
if uint64(v)<uint64(cj){goto ax
}
ay:r=0
goto x
ax:bV= *_i32(a,uint32(i)+16)
aM=bV+base.I32_wrap_i64(v)<<4
bW=int32(*_u8(a,uint32(aM)+8))
if bW!=0{S=aM
goto f
}
goto ay
az:S=aL
goto f
w:aQ= *_i32(a,uint32(q)+12)
if aQ!= -1{aP=aQ
goto av
}
goto az
aw:aR= *_i32(a,uint32(e)+36)
aS= *_i32(a,uint32(aR)+8)
if aS!=0{goto aA
}
T=9844351
aB:bZ= *_i32(a,uint32(b)+72)
aT= *_i32(a,uint32(aR)+12)
if aT!=0{goto aC
}
U=9844351
aD:b0=Fn37997(m,U)
a=m.M
b1=Fn37997(m,T)
a=m.M
V=Fn1575(m,bZ,U,b0,T,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
cl=int64(*_u32(a,uint32(e)+36))
*_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=V
b3=Fn13300(m,b+8,base.I64_rotl(cl,int64(60)),b+80)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(b)+68)=V
b5= *_i32(a,uint32(e)+36)
*_i32(a,uint32(b)+64)=b5
W=V
goto y
aA:T=aS
goto aB
aC:U=aT
goto aD
}
func Fn2331(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,ak,b,y,al,z,am,J,an,ao,A,ap,aq,K,L,ar int32
var c,B,as,N,at,au,i,O,P,av,aw,ax,d,ay,Q,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,R,e,aK,aL,S,C int32
var aM,T,D,U,j,k,V,aN,aO,W,E,X,F,g,l,G int32
var aP,aQ,aR,aS,Y,aT,aU,aV,n,aW,aX,aY,aZ,a0,a1,Z int32
var o,p,aa,ab,a2,ac,ad,a3,q,a4,a5,r,H,a6,ae,a7 int32
var s,af,ag,t,u,v,w,a8 int32
var a9,ba,bb,x,ah,ai,bc,bd,I,be,bf,bg,bh,bi,bj,h int64
var aj int64
_,_,_,_=aC,aH,a0,bc
f=0
ak=m.G0
b=ak-48
m.G0=b
*_i64(a,uint32(b)+32)=516
*_i64(a,uint32(b)+24)=0
y= *_i32(a,uint32(l0)+28)
if uint32(y-5)<=4294967292{goto p
}
z=l0+48
am=int32(*_u8(a,uint32(l0)+56))
if am==4{goto q
}
J=1
an=Fn11526(m,z,b+40,J)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{af=z
ag=J
goto j
}
r:A=l0- -64
ap=int32(*_u8(a,uint32(l0)+72))
if ap==6{goto s
}
K=2
L=Fn11520(m,A,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if L!=0{c=L
goto k
}
t=A
u=4
v=K
w=9
f:Fn11503(m,w,v,0,u,t)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
b:m.G0=b+48
return
p:Fn11502(m,2,4)
a=m.M
al=m.ExcPending
if al==0{t=f
u=0
v=f
w=1
goto f
}
a:return
j:t=af
u=0
v=ag
w=9
goto f
q:a9= *_i64(a,uint32(z))
*_i64(a,uint32(b)+40)=a9
goto r
k:if y==2{d=f
goto d
}
B=l0+80
as=int32(*_u8(a,uint32(l0)+88))
if as==4{goto t
}
N=3
at=Fn11526(m,B,b+32,N)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{af=B
ag=N
goto j
}
u:if y!=4{d=f
goto d
}
i=l0+96
O=int32(*_u8(a,uint32(l0)+104))
if O!=7{goto v
}
ax= *_i32(a,uint32(i))
d=ax
d:x= *_i64(a,uint32(b)+32)
if uint64(x-512)<12{goto g
}
if x==1024{goto g
}
if uint64(x-256)<22{goto g
}
*_i64(a,uint32(b)+16)=x
Fn10898(m,0,2,9012612,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:aq= *_i32(a,uint32(A))
c=aq
goto k
t:ba= *_i64(a,uint32(B))
*_i64(a,uint32(b)+32)=ba
goto u
v:P=4
if O==P{goto w
}
av=Fn11526(m,i,b+24,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{d=f
goto d
}
t=i
u=8
v=P
w=9
goto f
w:bb= *_i64(a,uint32(i))
*_i64(a,uint32(b)+24)=bb
d=f
goto d
g:ah= *_i64(a,uint32(b)+40)
if 5<uint64(ah){goto l
}
switch base.I32_wrap_i64(ah)-1{case 0:e=27975920
goto c
case 1:goto x
case 2:goto l
case 3:goto y
case 4:goto z
default:}
e=27975904
c:aK= *(*int32)(unsafe.Add(a,_consts[1]))
if aK!=0{goto b
}
aL=int32(*_u8(a,uint32(e)+8))
if aL!=7{goto h
}
S= *_i32(a,uint32(e))
ai= *_i64(a,uint32(c)+8)
if ai==0{goto A
}
I=ai
B:C= *_i32(a,uint32(S)+16)
aM= *_i32(a,uint32(S)+12)
T= *_i32(a,uint32(C+(aM|base.I32_wrap_i64(I))<<2))
if T== -1{goto C
}
D=T+C
U= *_i32(a,uint32(D)+24)
if U==c{F=D
goto m
}
j=D
k=U
D:be= *_i64(a,uint32(j)+16)
if be!=I{goto i
}
if k==0{goto i
}
V= *_i32(a,uint32(k)+16)
aN= *_i32(a,uint32(c)+16)
if V!=aN{goto i
}
aO=Fn37983(m,k+20,c+20,V)
a=m.M
if aO==0{F=j
goto m
}
i:W= *_i32(a,uint32(j)+12)
if W== -1{goto E
}
E=W+C
X= *_i32(a,uint32(E)+24)
if X!=c{j=E
k=X
goto D
}
F=E
m:g=F
n:if g==0{goto h
}
l= *_i32(a,uint32(g))
G= *_i32(a,uint32(g)+8)
if G&255==7{goto F
}
if G&65280!=0{goto G
}
H:aS= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l1)+4)=aS
*_i32(a,uint32(l1))=l
Y=G
I: *_i32(a,uint32(l1)+8)=Y
bf= *_i64(a,uint32(b)+32)
bg= *_i64(a,uint32(b)+24)
Fn2332(m,l1,bf,d,bg,4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
h:if d==0{goto J
}
n=Fn13251(m,d,8577833,5)
a=m.M
if n==0{goto K
}
aW=int32(*_u8(a,uint32(n)+8))
if aW==4{goto L
}
bj=Fn13641(m,n,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h=bj
o:aj=402653184
if h&aj==aj{goto M
}
if h&268435456!=0{goto N
}
Z=base.B2i32(h&134217728==0)
if d==0{s=Z
goto e
}
o=Z
O:p=Fn13251(m,d,8561775,7)
a=m.M
if p==0{s=o
goto e
}
aa=int32(*_u8(a,uint32(p)+8))
if aa==10{goto P
}
ac=p
ad=aa
Q:if ad&255!=7{s=o
goto e
}
a3= *_i32(a,uint32(ac))
q=Fn13251(m,a3,8497425,7)
a=m.M
if q==0{s=o
goto e
}
a4=int32(*_u8(a,uint32(q)+8))
if a4==10{goto R
}
r=q
S:H= *_i32(a,uint32(r))
a6= *_i32(a,uint32(r)+4)
ae= *_i32(a,uint32(r)+8)
*_i32(a,uint32(l1)+8)=ae
*_i32(a,uint32(l1)+4)=a6
*_i32(a,uint32(l1))=H
if ae&65280==0{goto b
}
a7= *_i32(a,uint32(H))
*_i32(a,uint32(H))=a7+1
goto b
l:Fn11511(m,1,8494535,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[1]))
if aV!=0{goto b
}
goto h
y:aE=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if aE==1{goto T
}
U:aJ=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if aJ!=0{goto V
}
R=28086424
W:e=R
goto c
z:Q=27975968
az=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if az!=1{e=Q
goto c
}
aA= *(*int32)(unsafe.Add(a,_consts[4]))
aB= *_i32(a,uint32(aA)+292)
aC=Fn11840(m,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e=Q
goto c
x:e=27975936
goto c
T:aF= *(*int32)(unsafe.Add(a,_consts[4]))
aG= *_i32(a,uint32(aF)+296)
aH=Fn11840(m,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto U
V:R=27975952
goto W
A:bc=Fn13772(m,c)
a=m.M
bd= *_i64(a,uint32(c)+8)
I=bd
goto B
C:g=0
goto n
E:g=0
goto n
F:aP=Fn13279(m,l)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1))=aP
Y=775
goto I
G:aR= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aR+1
goto H
e:if s==0{goto X
}
*_i32(a,uint32(l1)+8)=1
goto b
J:bh= *_i64(a,uint32(b)+24)
h=bh
goto o
K:o=1
goto O
L:bi= *_i64(a,uint32(n))
h=bi
goto o
M:Fn11511(m,4,9294680,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
N: *_i32(a,uint32(b))=c+20
aZ= *(*int32)(unsafe.Add(a,_consts[5]))
a0=Fn11991(m,aZ,0,9002743,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
P:ab= *_i32(a,uint32(p))
a2=int32(*_u8(a,uint32(ab)+16))
ac=ab+8
ad=a2
goto Q
R:a5= *_i32(a,uint32(q))
r=a5+8
goto S
X: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2556(m*base.Module,l0 int32,l1 int32){a:=m.M
var bM,j,aQ,bN,P,bO,Q,i,bP,bQ,R,bR,aR,bS,af,ag int32
var aS,aT,aU,S,aV,T,aW,bT,ah,bU,ai,bV,bW,bX,aX,bY int32
var bZ,b0,aj,b1,b2,b3,aY,b4,aZ,a0,a1,b5,b6,U,b7,b int32
var ak,f,a2,a3,b8,al,a4,g,C,h,r,a5,am,a6,a7,a8 int32
var a9,s,an,t,u,v,w,x,b9,ca,y,cb,cc,V,cd,ce int32
var cf,cg,ch,ci,ba,cj,ck,cl,cm,cn,D,z,co,ao,W,cp int32
var cq,cr,cs,bb,bc,bd,be,e,k,l,n,o,bf,bg,E,ap int32
var aq,ar,as,bh,ct,F,bi,p,A,X,Y,G,cu,cv,cw,bj int32
var cx,bk,cy,bl,cz,bm,at,B,H,Z,bn,au,I,bo,aa,av int32
var bp,aw,ax,cA,bq,ay,az,br,aA,aB,cB,bs,aC,ab,aD,bt int32
var bu,bv,cC,bw,aE,bx,by,bz,cD,ac,bA,c,J,K,d,cE int32
var cF,cG,cH,L,ad,cI,cJ,cK,cL,cM,cN,bB,cO,cP,cQ,cR int32
var cS,N,aF,aG,bC,aH,aI,cT,bD,aJ,aK,bE,aL,aM,cU,bF int32
var aN,ae,aO,bG,cV,q,bH,cW,bI,aP,bJ,O,bK,bL int32
var cX,cY int64
bM=m.G0
j=bM-16
m.G0=j
aQ= *_i32(a,uint32(l0)+28)
if uint32(aQ-5)<=4294967293{goto u
}
Q=l0+48
i= *(*int32)(unsafe.Add(a,_consts[6]))
bP=int32(*_u8(a,uint32(l0)+56))
if bP==8{goto v
}
ah=i
w:if ah!=0{goto x
}
Fn11503(m,9,1,0,18,Q)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
b:m.G0=j+16
return
u:Fn11502(m,3,4)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
P=0
Fn11503(m,1,P,P,P,P)
a=m.M
bO=m.ExcPending
if bO==0{goto b
}
a:return
l:aj=l0+80
b1=int32(*_u8(a,uint32(l0)+88))
if b1==4{goto y
}
b2=Fn11526(m,aj,j,3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2!=0{goto m
}
aY=0
Fn11503(m,9,3,aY,aY,aj)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
x:bZ= *_i32(a,uint32(ah)+4)
Fn11503(m,3,1,bZ+20,0,Q)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto b
i:ai=l0- -64
bV=int32(*_u8(a,uint32(l0)+72))
if bV==4{goto z
}
bW=Fn11526(m,ai,j+8,2)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!=0{goto l
}
aX=0
Fn11503(m,9,2,aX,aX,ai)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
v:if i==0{goto i
}
bQ= *_i32(a,uint32(Q))
R= *_i32(a,uint32(bQ)+16)
if R==i{goto i
}
bR=int32(*_u8(a,uint32(i)+16))
if bR&1!=0{goto A
}
aU=R
B:S= *_i32(a,uint32(aU)+8)
aV=base.B2i32(S==i)
if S==i{T=aV
goto j
}
if S!=0{aU=S
goto B
}
T=aV
j:aW=T
C:if aW!=0{goto i
}
bT= *(*int32)(unsafe.Add(a,_consts[6]))
ah=bT
goto w
A:aR= *_i32(a,uint32(R)+312)
if aR==0{goto D
}
bS= *_i32(a,uint32(R)+328)
af=bS
ag=aR-1
E:aS= *_i32(a,uint32(af))
aT=base.B2i32(aS==i)
if aS==i{T=aT
goto j
}
if ag!=0{af=af+4
ag=ag-1
goto E
}
T=aT
goto j
D:aW=0
goto C
z:cX= *_i64(a,uint32(ai))
*_i64(a,uint32(j)+8)=cX
goto l
m:if aQ==3{U=0
goto k
}
aZ=int32(*_u8(a,uint32(l0)+104))
if aZ==3{U=1
goto k
}
if aZ!=2{goto F
}
U=0
k:b7= *_i32(a,uint32(Q))
b= *_i32(a,uint32(b7-8))
ak=0
f= *_i32(a,uint32(j))
if f<=ak{bK=ak
goto G
}
if f==1{O=1
goto c
}
switch U{case 0:goto H
case 1:goto I
default:O=0
}
c:bK=O
G:if bK!=0{goto J
}
bL=2
K: *_i32(a,uint32(l1)+8)=bL
goto b
y:cY= *_i64(a,uint32(aj))
*_i64(a,uint32(j))=cY
goto m
F:a0=l0+96
a1=Fn11523(m,a0,4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if a1!=2{U=base.B2i32(a1!=0)
goto k
}
Fn11503(m,9,4,0,2,a0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
n:O=1
goto c
H:by= *_i32(a,uint32(b)+8)
if by<=0{O=1
goto c
}
bz=f-1
cD= *_i32(a,uint32(b)+4)
ac=cD
bA=by
c=ak
L:if 0<ac{goto M
}
bI=ac
aP=bA
N:bJ=c+f
if bJ<aP{ac=bI
bA=aP
c=bJ
goto L
}
goto n
I:a2= *_i32(a,uint32(b)+8)
if a2<=0{O=1
goto c
}
a3=f-1
b8= *_i32(a,uint32(b)+4)
al=b8
a4=a2
g=0
O:if 0<al{goto P
}
bw=al
aE=a4
Q:bx=f+g
if bx<aE{al=bw
a4=aE
g=bx
goto O
}
goto n
P:C=g+a3
h=0
R:r=0
a5=r
am=r
a6=r
a7=r
a8=r
a9=r
S:s=g+am
an=0
t=a5
u=a6
v=a7
w=a8
x=a9
T:b9= *_i32(a,uint32(b)+uint32(_consts[7]))
if s<b9{e=t
k=u
l=v
n=w
o=x
goto d
}
ca= *_i32(a,uint32(b)+uint32(_consts[8]))
if ca<s{e=t
k=u
l=v
n=w
o=x
goto d
}
y=an+h
cb= *_i32(a,uint32(b)+uint32(_consts[9]))
if y<cb{e=t
k=u
l=v
n=w
o=x
goto d
}
cc= *_i32(a,uint32(b)+uint32(_consts[10]))
if cc<y{e=t
k=u
l=v
n=w
o=x
goto d
}
V=0
cd= *_i32(a,uint32(b)+uint32(_consts[7]))
if s<cd{D=V
goto e
}
ce= *_i32(a,uint32(b)+uint32(_consts[8]))
if ce<s{D=V
goto e
}
cf= *_i32(a,uint32(b)+uint32(_consts[9]))
if y<cf{D=V
goto e
}
cg= *_i32(a,uint32(b)+uint32(_consts[10]))
if cg<y{D=V
goto e
}
ch= *_i32(a,uint32(b)+uint32(_consts[11]))
if ch!=0{goto U
}
cl= *_i32(a,uint32(b))
cm= *_i32(a,uint32(cl+s<<2))
cn=int32(*_u8(a,uint32(cm+y)))
D=cn
e:z=D
V:co= *_i32(a,uint32(b)+uint32(_consts[11]))
if co!=0{goto W
}
W=z<<2
cp= *_i32(a,uint32(b+2064+W))
cq= *_i32(a,uint32(W+(b+1040)))
cr= *_i32(a,uint32(W+(b+16)))
cs= *_i32(a,uint32(W+(b+6200)))
bb=cp
bc=cq
bd=cr
be=cs
X:e=t+1
k=u+bb
l=v+bc
n=w+bd
o=be+x
d:bf=an+1
if f!=bf{an=bf
t=e
u=k
v=l
w=n
x=o
goto T
}
bg=am+1
if bg!=f{a5=e
am=bg
a6=k
a7=l
a8=n
a9=o
goto S
}
if 0<e{goto Y
}
Z:bu=h+f
bv= *_i32(a,uint32(b)+4)
if bu<bv{h=bu
goto R
}
cC= *_i32(a,uint32(b)+8)
bw=bv
aE=cC
goto Q
U:ci= *_i32(a,uint32(b)+uint32(_consts[12]))
ba=2
cj= *_i32(a,uint32(ci+s<<(uint(ba)%32)))
ck= *_i32(a,uint32(cj+y<<(uint(ba)%32)))
z=ck
goto V
W:ao=255
bb=z&ao
bc=int32(uint32(z)>>8)&ao
bd=int32(uint32(z)>>16)&ao
be=int32(uint32(z)>>24)&127
goto X
Y:E=h+a3
ap=base.I32_div_s(n,e)
aq=base.I32_div_s(l,e)
ar=base.I32_div_s(k,e)
as=base.I32_div_s(o,e)
bh=0
ct= *_i32(a,uint32(b)+uint32(_consts[11]))
if ct==bh{goto aa
}
aa=aq<<8+ap<<16+ar+as<<24
o:if h!=E{goto p
}
if g!=C{goto p
}
Fn2721(m,b,h,g,aa)
a=m.M
ab:goto Z
aa:F= *_i32(a,uint32(b)+12)
if 0<F{goto ac
}
ad: *_i32(a,uint32(b)+12)=F+1
au=F
ae:I=b+au<<2
*_i32(a,uint32(I+1040))=aq
*_i32(a,uint32(I+16))=ap
*_i32(a,uint32(I+2064))=ar
*_i32(a,uint32(I)+uint32(_consts[13]))=as
*_i32(a,uint32(I+3088))=0
aa=au
goto o
q:aa=bo
goto o
ac:bi= -1
p=b+6200
A=bh
X=bi
Y=bi
G=260100
af:cu= *_i32(a,uint32(p-3112))
if cu!=0{goto ag
}
cv= *_i32(a,uint32(b)+uint32(_consts[14]))
if A==cv{B=X
H=Y
Z=G
goto f
}
cw= *_i32(a,uint32(p-5160))
bj=cw-aq
cx= *_i32(a,uint32(p-6184))
bk=cx-ap
cy= *_i32(a,uint32(p-4136))
bl=cy-ar
cz= *_i32(a,uint32(p))
bm=cz-as
at=bj*bj+bk*bk+bl*bl+bm*bm
if G<=at{B=X
H=Y
Z=G
goto f
}
if at!=0{B=X
H=A
Z=at
goto f
}
bo=A
goto q
ah:if B!= -1{au=B
goto ae
}
if F==256{bo=H
goto q
}
goto ad
f:bn=A+1
if F!=bn{p=p+4
A=bn
X=B
Y=H
G=Z
goto af
}
goto ah
ag:B=A
H=Y
Z=G
goto f
p:if g<C{goto ai
}
av=C
aj:bp=0
if bp<av{goto ak
}
aw=bp
al:if C<g{goto am
}
ax=C
an:cA= *_i32(a,uint32(b)+8)
bq=cA-1
if ax<bq{goto ao
}
ay=bq
ap:if ay<aw{goto r
}
if h<E{goto aq
}
az=E
ar:br=0
if br<az{goto as
}
aA=br
at:if E<h{goto au
}
aB=E
av:cB= *_i32(a,uint32(b)+4)
bs=cB-1
if aB<bs{goto aw
}
aC=bs
ax:if aC<aA{goto r
}
ab=aw
ay:aD=aA
az:Fn2721(m,b,aD,ab,aa)
a=m.M
bt=aD+1
if aC+1!=bt{aD=bt
goto az
}
if ab<ay{ab=ab+1
goto ay
}
r:goto ab
ai:av=g
goto aj
ak:aw=av
goto al
am:ax=g
goto an
ao:ay=ax
goto ap
aq:az=h
goto ar
as:aA=az
goto at
au:aB=h
goto av
aw:aC=aB
goto ax
M:J=c+bz
K=ac
d=0
aA:cE= *_i32(a,uint32(b)+uint32(_consts[7]))
if c<cE{q=K
goto g
}
cF= *_i32(a,uint32(b)+uint32(_consts[8]))
if cF<c{q=K
goto g
}
cG= *_i32(a,uint32(b)+uint32(_consts[9]))
if d<cG{q=K
goto g
}
cH= *_i32(a,uint32(b)+uint32(_consts[10]))
if cH<d{q=K
goto g
}
L=d+bz
ad=0
cI= *_i32(a,uint32(b)+uint32(_consts[7]))
if c<cI{N=ad
goto h
}
cJ= *_i32(a,uint32(b)+uint32(_consts[8]))
if cJ<c{N=ad
goto h
}
cK= *_i32(a,uint32(b)+uint32(_consts[9]))
if d<cK{N=ad
goto h
}
cL= *_i32(a,uint32(b)+uint32(_consts[10]))
if cL<d{N=ad
goto h
}
cM= *_i32(a,uint32(b)+uint32(_consts[11]))
if cM!=0{goto aB
}
cQ= *_i32(a,uint32(b))
cR= *_i32(a,uint32(cQ+c<<2))
cS=int32(*_u8(a,uint32(cR+d)))
N=cS
h:aF=N
aC:if d!=L{goto s
}
if c!=J{goto s
}
Fn2721(m,b,d,c,aF)
a=m.M
aD:cV= *_i32(a,uint32(b)+4)
q=cV
g:bH=d+f
if bH<q{K=q
d=bH
goto aA
}
cW= *_i32(a,uint32(b)+8)
bI=q
aP=cW
goto N
aB:cN= *_i32(a,uint32(b)+uint32(_consts[12]))
bB=2
cO= *_i32(a,uint32(cN+c<<(uint(bB)%32)))
cP= *_i32(a,uint32(cO+d<<(uint(bB)%32)))
aF=cP
goto aC
s:if c<J{goto aE
}
aG=J
aF:bC=0
if bC<aG{goto aG
}
aH=bC
aH:if J<c{goto aI
}
aI=J
aJ:cT= *_i32(a,uint32(b)+8)
bD=cT-1
if aI<bD{goto aK
}
aJ=bD
aL:if aJ<aH{goto t
}
if d<L{goto aM
}
aK=L
aN:bE=0
if bE<aK{goto aO
}
aL=bE
aP:if L<d{goto aQ
}
aM=L
aR:cU= *_i32(a,uint32(b)+4)
bF=cU-1
if aM<bF{goto aS
}
aN=bF
aT:if aN<aL{goto t
}
ae=aH
aU:aO=aL
aV:Fn2721(m,b,aO,ae,aF)
a=m.M
bG=aO+1
if aN+1!=bG{aO=bG
goto aV
}
if ae<aJ{ae=ae+1
goto aU
}
t:goto aD
aE:aG=c
goto aF
aG:aH=aG
goto aH
aI:aI=c
goto aJ
aK:aJ=aI
goto aL
aM:aK=d
goto aN
aO:aL=aK
goto aP
aQ:aM=d
goto aR
aS:aN=aM
goto aT
J:bL=3
goto K
}
func Fn3060(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ai,b,c,x,aj,ak,al,am,r,Q,y,d,f,an,ao,ap int32
var R,aq,z,S,A,B,ar,T,as,h,at,s,U,au,av,aw int32
var ax,C,ay,az,aA,aB,D,aC,aD,E,F,G,aE,V,H,I int32
var W,X,aF,Y,J,K,e,g,Z,aG,aa,aH,aI,aJ,aK,ab int32
var ac,L,o,aL,i,aM,t,ad,aN,aO,aP,aQ,N,aR,aS,aT int32
var aU,O,aV,aW,aX,P,u,v,aY,j,p,ae,k,aZ,w,af int32
var a0,a1,a2,ag,l,n,a3,a4,a5,q,a6,ah int32
ai=m.G0
b=ai-32
m.G0=b
*_i32(a,uint32(b)+28)=l3
if l3!=0{goto m
}
c=64
n: *_i32(a,uint32(b)+16)=c
if l3!=0{goto o
}
x=1
p: *_i32(a,uint32(b)+12)=x
if l6!=0{goto q
}
al=Fn11462(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
r=al
r: *_i32(a,uint32(b)+24)=r
Q= *_i32(a,uint32(l0)+152)
if Q==0{goto s
}
*_i32(a,uint32(b)+8)=Q
y=l0+24
*_i32(a,uint32(b)+20)=y
d=r
f=c
t:an= *_i32(a,uint32(l0))
ao=Fn14357(m,an,b+20,b+8,b+24,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!= -1{F=d
G=f
goto c
}
R=8988742
aq= *(*int32)(unsafe.Add(a,_consts[15]))
switch aq-1{case 0:goto u
default:ag=d
case 24:l=d
n=R
goto b
case 27:goto v
}
w:l=ag
n=8646035
b:a3= *_i32(a,uint32(l0)+16)
a4= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+4)=a4
*_i32(a,uint32(b))=a3
Fn10898(m,0,2,n,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
q=l
d:if l6!=0{goto x
}
Fn11415(m,q)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
y:ah= -1
z:m.G0=b+32
return ah
m:c=l4
goto n
o:x=l4
goto p
q:aj=Fn11413(m,c)
a=m.M
ak=m.ExcPending
if ak==0{r=aj
goto r
}
a:return 0
f:if Y==0{j=J
p=K
goto e
}
e=J
g=K
A:Z= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(b)+28)
if aG==0{goto B
}
aJ=Fn14357(m,Z,b+28,b+12,b+24,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
ab=aJ
C:if ab== -1{goto D
}
aX= *_i32(a,uint32(b)+28)
if aX==0{j=e
p=g
goto e
}
u=e
v=g
g:aY= *_i32(a,uint32(b)+12)
if aY!=0{e=u
g=v
goto A
}
j=u
p=v
e:ae= *_i32(a,uint32(b)+16)
if uint32(ae)<uint32(p){goto E
}
if l6!=0{goto F
}
Fn11415(m,j)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
h:a1= *_i32(a,uint32(l5))
a2= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l5))=a1+(l4-a2)
ah=0
goto z
s:Y=x
J=r
K=c
goto f
G: *_i32(a,uint32(l0)+152)=0
aF= *_i32(a,uint32(b)+12)
Y=aF
J=W
K=X
goto f
i:goto G
j:if V!=0{d=H
f=I
goto t
}
W=H
X=I
goto i
c:aE= *_i32(a,uint32(b)+8)
V=aE
H=F
I=G
goto j
u:if f<0{goto H
}
C=f<<1
if l6!=0{goto I
}
aA=Fn11463(m,d,C)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
D=aA
J:aC= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aC+f
aD= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=D+(aD-d)
F=D
G=C
goto c
v:z= *_i32(a,uint32(b)+28)
if z==0{l=d
n=R
goto b
}
S= *_i32(a,uint32(b)+12)
if S==0{*_i32(a,uint32(b)+8)=0
W=d
X=f
goto i
}
A= *_i32(a,uint32(l0)+152)
if!(127<uint32(A)){B=1
*_i32(a,uint32(b)+28)=z+B
ar=int32(*_u8(a,uint32(z)))
*_i32(a,uint32(l0)+152)=A+B
*_i32(a,uint32(b)+20)=y
*_u8(a,uint32(A+y))=uint8(ar)
*_i32(a,uint32(b)+12)=S-B
T= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(b)+8)=T
V=T
H=d
I=f
goto j
}
l=d
n=8670116
goto b
k: *_i32(a,uint32(b)+24)=E
F=E
G=c
goto c
H:as= *_i32(a,uint32(b)+16)
h=Fn11121(m,l1,d,f-as,1,l6)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if h==0{q=d
goto d
}
s= *_i32(a,uint32(l2)+4)
if h!=s{goto K
}
L: *_i32(a,uint32(b)+16)=c
if l6!=0{goto M
}
aw=Fn11462(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
E=aw
goto k
K: *_i32(a,uint32(h))=0
*_i32(a,uint32(h)+4)=s
if s!=0{goto N
}
U=l2
O: *_i32(a,uint32(U))=h
*_i32(a,uint32(h)+8)=l2
*_i32(a,uint32(l2)+4)=h
goto L
N:U=s
goto O
M:au=Fn11413(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
E=au
goto k
I:ay=Fn11469(m,d,C)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
D=ay
goto J
l: *_i32(a,uint32(b)+24)=P
u=P
v=c
goto g
P:l=e
n=8988742
goto b
B:aa=0
aH=Fn14357(m,Z,aa,aa,b+24,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
ab=aH
goto C
D:ac= *(*int32)(unsafe.Add(a,_consts[15]))
if ac!=1{goto Q
}
if g<0{goto R
}
N=g<<1
if l6!=0{goto S
}
aT=Fn11463(m,e,N)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
O=aT
T:aV= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aV+g
aW= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=O+(aW-e)
u=O
v=N
goto g
Q:switch ac-25{case 0:goto P
default:ag=e
goto w
case 3:}
L= *_i32(a,uint32(b)+28)
if L==0{goto U
}
o= *_i32(a,uint32(b)+12)
if 128<uint32(o){goto V
}
if o!=0{goto W
}
X: *_i32(a,uint32(l0)+152)=o
*_i32(a,uint32(b)+28)=o+L
*_i32(a,uint32(b)+12)=0
j=e
p=g
goto e
U:l=e
n=8579961
goto b
V:l=e
n=8670116
goto b
W:base.MemoryCopy(m,l0+24,L,o)
goto X
R:aL= *_i32(a,uint32(b)+16)
i=Fn11121(m,l1,e,g-aL,1,l6)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if i==0{q=e
goto d
}
t= *_i32(a,uint32(l2)+4)
if i!=t{goto Y
}
Z: *_i32(a,uint32(b)+16)=c
if l6!=0{goto aa
}
aP=Fn11462(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
P=aP
goto l
Y: *_i32(a,uint32(i))=0
*_i32(a,uint32(i)+4)=t
if t!=0{goto ab
}
ad=l2
ac: *_i32(a,uint32(ad))=i
*_i32(a,uint32(i)+8)=l2
*_i32(a,uint32(l2)+4)=i
goto Z
ab:ad=t
goto ac
aa:aN=Fn11413(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
P=aN
goto l
S:aR=Fn11469(m,e,N)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
O=aR
goto T
E:k=Fn11121(m,l1,j,p-ae,1,l6)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if k==0{q=j
goto d
}
w= *_i32(a,uint32(l2)+4)
if k!=w{goto ad
}
ae:goto h
ad: *_i32(a,uint32(k))=0
*_i32(a,uint32(k)+4)=w
if w!=0{goto af
}
af=l2
ag: *_i32(a,uint32(af))=k
*_i32(a,uint32(k)+8)=l2
*_i32(a,uint32(l2)+4)=k
goto ae
af:af=w
goto ag
F:Fn38023(m,j)
a=m.M
goto h
x:Fn38023(m,q)
a=m.M
goto y
}
func Fn3142(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,aA,b,aB,aC,aD,aE,I,aF,aG,aH,q,v,aI,w,aJ int32
var aK,aL,J,aM,aN,j,r,K,L,N,O,x,P,aO,d,aP int32
var aQ,aR,Q,aS,R,aT,e,k,s,l,i,f,S,T,U,V int32
var aU,aV,W,aW,aX,aY,X,aZ,a0,a1,Y,y,Z,z,aa,a2 int32
var A,t,a3,ab,B,C,ac,ad,a4,a5,a6,a7,a8,a9,ae,af int32
var ag,ah,ai,aj,g,ak,c,al,am,an,ao,h,ap,ba,aq,bb int32
var ar,bc,as,bd,D,at,u,au,be,av,n,E,F,bf,o,bg int32
var bh,bi,bj,bk,bl,bm,bn,G,aw,H,bo,ax,bp,bq,br,bs int32
var bt,ay,az,bu,bv,bw,bx int32
_=bs
p=0
aA=m.G0
b=aA-48
m.G0=b
*_i32(a,uint32(b)+44)=p
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+12)=p
Fn3096(m,p)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+28)
aD=int32(*_u8(a,uint32(l0)+24))
aE= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(b)+4)=aE
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+8)=b+44
if aD==8{goto e
}
I=0
f:aF=Fn11539(m,aC,I,9154809,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF== -1{goto b
}
aH= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(aH))
v=q-16
Fn3096(m,v)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
w=q-8
aJ= *_i32(a,uint32(w))
if aJ==0{goto g
}
aN= *_i32(a,uint32(b)+44)
j= *_i32(a,uint32(aN))
if j!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+48
return
a:return
e:I=l0+16
goto f
g:aK= *_i32(a,uint32(q-12))
*(*int32)(unsafe.Add(a,_consts[17]))=aK
Fn3104(m,v,9022530)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
J=0
Fn13876(m,J,9022530,J)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
j:K=0
L=4096
N=r<<5
if uint32(N)<=uint32(L){goto k
}
O=N
l:if 32768<uint32(r){goto m
}
x=O
n:P=Fn11470(m,x,1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=Fn11470(m,r,8)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn11465(m,1024,2,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(b)+20)=aQ
Q= *_i32(a,uint32(j)+20)
if Q==0{n=K
E=P
F=1
goto c
}
aS= *_i32(a,uint32(j)+8)
R=q-12
aT= *_i32(a,uint32(j)+16)
e=0
k=aT
s=K
l=1024
i=P
f=x
S=Q
o:T=int32(*_u8(a,uint32(k+8)))
if T!=0{goto p
}
aj=e
g=s
ak=l
c=i
al=f
q:am=S-1
if am!=0{e=aj
k=k+(32-aS<<2&16)
s=g
l=ak
i=c
f=al
S=am
goto o
}
if g==0{goto r
}
an=g&3
ao=0
if 4<=uint32(g){goto s
}
at=ao
t:u=d+at<<3
au=an
u:be= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c+be
av=au-1
if av!=0{u=u+8
au=av
goto u
}
v:n=g
E=c
F=0
c:Fn13751(m,d,n,8,2318,2319)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
o= *_i32(a,uint32(b)+44)
bg= *_i32(a,uint32(o))
bh= *_i32(a,uint32(o)+4)
bi= *_i32(a,uint32(o)+8)
*_i32(a,uint32(b)+32)=bi
*_i32(a,uint32(b)+28)=bh
*_i32(a,uint32(b)+24)=bg
bj=Fn13257(m,n)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(o))=bj
*_i32(a,uint32(o)+8)=775
bl= *_i32(a,uint32(b)+44)
bm= *_i32(a,uint32(bl))
Fn13263(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if F==0{goto w
}
x:az= *_i32(a,uint32(b)+20)
if az!=0{goto y
}
d:Fn13803(m,b+24)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn11415(m,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn11415(m,E)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
h:r= *_i32(a,uint32(j)+24)
if r!=0{goto j
}
goto i
k:O=L
goto l
m:x=1048576
goto n
p: *_i32(a,uint32(b)+16)=l
if T==6{goto z
}
Y= *_i32(a,uint32(b)+20)
y=0
*_u16(a,uint32(Y))=uint16(y)
*_i32(a,uint32(b)+16)=y
Z=Y
z=y
A:aa=z+1
a2= *_i32(a,uint32(w))
A=f-e
t=Fn33795(m,a2,Z,z,e+i,A)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if uint32(A)<uint32(t){goto B
}
ae=t
af=i
ag=f
C:if aa<l{goto D
}
ah=aa
E:ai=d+s<<3
*_i32(a,uint32(ai)+4)=k
*_i32(a,uint32(ai))=e
aj=e+ae
g=s+1
ak=ah
c=af
al=ag
goto q
z:U=20
V= *_i32(a,uint32(k))
aU= *_i32(a,uint32(V)+16)
Fn3088(m,b+U,b+16,V+U,aU,R)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
W= *_i32(a,uint32(R))
if W<=0{goto F
}
*(*int32)(unsafe.Add(a,_consts[17]))=W
Fn3104(m,v,9058743)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
X= *_i32(a,uint32(b)+20)
if X!=0{goto G
}
H:Fn11415(m,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn11415(m,i)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
F:aW= *_i32(a,uint32(b)+20)
aX= *_i32(a,uint32(b)+16)
Z=aW
z=aX
goto A
G:Fn11415(m,X)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto H
B:ab=1048576
if uint32(ab)<=uint32(f){goto I
}
B=f
J:if uint32(t)<uint32(B){goto K
}
C=t
L:ac=C+f
ad=Fn11463(m,i,ac)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(w))
a6= *_i32(a,uint32(b)+20)
a7= *_i32(a,uint32(b)+16)
a8=Fn33795(m,a5,a6,a7,e+ad,C+A)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ae=a8
af=ad
ag=ac
goto C
I:B=ab
goto J
K:C=B
goto L
D:ah=l
goto E
r:n=0
E=c
F=1
goto c
s:h=d
ap=ao
M:ba= *_i32(a,uint32(h))
*_i32(a,uint32(h))=c+ba
aq=h+8
bb= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=c+bb
ar=h+16
bc= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=c+bc
as=h+24
bd= *_i32(a,uint32(as))
*_i32(a,uint32(as))=c+bd
D=ap+4
if g&-4!=D{h=h+32
ap=D
goto M
}
if an==0{goto v
}
at=D
goto t
w:G=d+4
aw=n
N:H= *_i32(a,uint32(G))
bo=int32(*_u8(a,uint32(H)+9))
if bo!=0{goto O
}
P:bq= *_i32(a,uint32(b)+44)
br= *_i32(a,uint32(bq))
bs=Fn13301(m,br,H)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ay=aw-1
if ay!=0{G=G+8
aw=ay
goto N
}
goto x
O:ax= *_i32(a,uint32(H))
bp= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=bp+1
goto P
y:Fn11415(m,az)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto d
goto d
}
func Fn3304(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,aF,c,aG,P,aH,Q,aI,v,aJ,aK,R,S,aL,T,U int32
var V,W,aM,w,aN,aO,aP,aQ,aR,aS,X,e,aT,x,f,Y int32
var Z,j,aU,y,aV,aa,k,l,ab,aW,z,n,A,ac,ad,ae int32
var g,aX,af,aY,B,C,ag,ah,D,ai,E,aj,ak,al,am,an int32
var h,aZ,a0,b,i,a1,a2,a3,F,a4,a5,G,ao,ap,a6,aq int32
var a7,o,a8,p,a9,ba,ar,as,bb,at,au,bc,av,aw,bd,be int32
var bf,bg,bh,H,I,bi,ax,q,J,ay,bj,r,bk,K,s,L int32
var az,aA,aB,t,bl,aC,bm,d,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,aD,N,bF,O,bG,aE int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ int64
_,_,_,_,_,_,_,_=be,bg,bm,bo,bq,bA,bM,bO
u=0
aF=m.G0
c=aF-144
m.G0=c
Fn3096(m,u)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
P=1
aH= *_i32(a,uint32(l0)+28)
if aH!=P{goto g
}
v=l0+48
aJ=int32(*_u8(a,uint32(l0)+56))
if aJ==6{goto h
}
R=1
S=Fn11520(m,v,R)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if S!=0{w=S
goto c
}
T=v
U=R
V=9
W=4
i:Fn11503(m,V,U,0,W,T)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
j:m.G0=c+144
return
a:return
c:aN= *_i32(a,uint32(w)+16)
*_i32(a,uint32(c)+140)=0
aO=2
*_u16(a,uint32(c)+80)=uint16(aO)
*_i32(a,uint32(c)+76)=26254004
aP=Fn3115(m,c+76,w+20,aN,c+140)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP== -1{goto k
}
X=2
*_u16(a,uint32(c)+16)=uint16(X)
*_i32(a,uint32(c)+12)=26254004
e=c+76
aT=m.G0
x=aT-16
m.G0=x
f=c+12
Y=int32(*_u16(a,uint32(f)+4))
if Y&1!=0{goto l
}
Z=Y&30
m: *_u16(a,uint32(f)+4)=uint16(Z)
j=c+140
aU= *_i32(a,uint32(j))
if 0<aU{goto d
}
y=0
aV= *_i32(a,uint32(e)+8)
aa=int32(*_i16(a,uint32(e)+4))
if aa<y{goto n
}
k=aa>>5
o:l=11
ab=int32(*_u16(a,uint32(e)+4))
if ab&1!=0{h=255
goto b
}
aW= *_i32(a,uint32(e)+8)
z=base.I32_extend16_s(ab)
if z<0{goto p
}
n=z>>5
q:if y<n{goto r
}
A=n
s:ac=n-A
if k<ac{goto t
}
ad=ac
u:ae=0
if ae<=k{goto v
}
g=ae
w:aX= *_i32(a,uint32(e)+16)
af=25885264
aY=base.B2i32(g<l)
B=base.B2i32(l<g)-aY
if g<l{goto x
}
C=l
y:if C<=0{h=B
goto b
}
if z&2!=0{goto z
}
ag=aX
A:ah=A<<1+ag
if ah==af{h=B
goto b
}
D=ah
ai=C+1
E=af
B:aj=int32(*_u16(a,uint32(D)))
ak=int32(*_u16(a,uint32(E)))
if aj==ak{goto C
}
h=int32(uint32(aj-ak)>>15)|1
b: *_i32(a,uint32(x)+12)=25885264
if base.I32_extend8_s(h)==0{goto D
}
a0=m.G0
b=a0-352
m.G0=b
i=Fn34194(m,e,j)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if i!=0{goto E
}
F:Fn35503(m,f)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
G:m.G0=b+352
d:m.G0=x+16
bC= *_i32(a,uint32(c)+140)
*(*int32)(unsafe.Add(a,_consts[17]))=bC
bD= *_i32(a,uint32(c)+140)
if 0<bD{goto H
}
aD=int32(*_u16(a,uint32(c)+16))
N=base.I32_extend16_s(aD)
if aD&17!=0{O=0
goto e
}
if N&2!=0{O=c+18
goto e
}
bF= *_i32(a,uint32(c)+28)
O=bF
e:bG= *_i32(a,uint32(c)+20)
if N<0{goto I
}
aE=N>>5
J:bH=Fn3090(m,O,aE,c+140)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(c)+140)
*(*int32)(unsafe.Add(a,_consts[17]))=bJ
bK= *_i32(a,uint32(c)+140)
if 0<bK{goto K
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=bH
f:bM=Fn35521(m,c+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
L:bO=Fn35521(m,c+76)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto j
g:Q=1
Fn11502(m,Q,Q)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
T=u
U=u
V=P
W=0
goto i
h:aK= *_i32(a,uint32(v))
w=aK
goto c
k:aR= *_i32(a,uint32(c)+140)
Fn3101(m,aR,9383050)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto L
l:Z=X
goto m
n:k=aV
goto o
p:n=aW
goto q
r:A=y
goto s
t:ad=k
goto u
v:g=ad
goto w
x:C=g
goto y
z:ag=c+82
goto A
C:al=2
am=1
an=ai-am
if am<an{D=D+al
ai=an
E=E+al
goto B
}
h=B
goto b
D: *_i32(a,uint32(j))=1
Fn35503(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto d
M:F=0
*_i32(a,uint32(b)+348)=F
a4=2
*_u16(a,uint32(b)+288)=uint16(a4)
*_i32(a,uint32(b)+284)=26254004
a5=int32(*_u16(a,uint32(i)))
if a5!=0{goto N
}
aq=F
O: *_i32(a,uint32(b)+148)=aq
*_i32(a,uint32(b)+144)=i
bQ= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+8)=bQ
Fn35561(m,b+284,b+8)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
o=Fn35580(m,b+144,9440401)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
p=Fn35580(m,b+32,9362624)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+292)
ar=int32(*_i16(a,uint32(b)+288))
if ar<0{goto P
}
as=ar>>5
Q:bb= *_i32(a,uint32(o)+8)
at=int32(*_i16(a,uint32(o)+4))
if at<0{goto R
}
au=at>>5
S:bc= *_i32(a,uint32(p)+8)
av=int32(*_i16(a,uint32(p)+4))
if av<0{goto T
}
aw=av>>5
U:Fn35552(m,b+284,as,o,au,p,aw)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn35521(m,p)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=Fn35521(m,o)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
H=b+284
I=0
bi= *_i32(a,uint32(b)+292)
ax=int32(*_i16(a,uint32(b)+288))
if ax<I{goto V
}
q=ax>>5
W:J=b+144
ay=129
bj=m.G0
r=bj-16
m.G0=r
if J==0{goto X
}
bk= *_i32(a,uint32(H)+8)
K=int32(*_i16(a,uint32(H)+4))
if K<0{goto Y
}
s=K>>5
Z:if I<s{goto aa
}
L=s
ab:az=s-L
if q<az{goto ac
}
aA=az
ad:aB=0
if aB<=q{goto ae
}
t=aB
af:if t<=ay{goto ag
}
ah: *_i32(a,uint32(r)+12)=0
bm=Fn35781(m,J,ay,t,r+12)
a=m.M
X:m.G0=r+16
d=b+32
base.MemoryFill(m,d,int32(0),int32(112))
Fn35680(m,d,25894656,b+348)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=Fn35666(m,d,25894695,d,b+348)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn35666(m,d,25894676,d,b+348)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+28)=0
bs=Fn35668(m,d,b+144,b+28,b+348)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+348)
if bu<=0{goto ai
}
*_i32(a,uint32(b)+20)=i
Fn35513(m,f,1,b+20,-1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b))=by
aj:Fn35641(m,d)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn35521(m,b+284)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto G
E:a2= *_i32(a,uint32(j))
if a2<=0{goto M
}
goto F
N:G=i+2
ao=F
ak:ap=ao+1
a6=int32(*_u16(a,uint32(G)))
if a6!=0{G=G+2
ao=ap
goto ak
}
aq=ap
goto O
P:as=ba
goto Q
R:au=bb
goto S
T:aw=bc
goto U
V:q=bi
goto W
Y:s=bk
goto Z
aa:L=I
goto ab
ac:aA=q
goto ad
ae:t=aA
goto af
ag:bl= *_i32(a,uint32(H)+16)
if K&2!=0{goto al
}
aC=bl
am:Fn35272(m,L<<1+aC,J,t)
a=m.M
goto ah
al:aC=b+290
goto am
ai: *_i32(a,uint32(b)+24)=bs
Fn35513(m,f,1,b+24,-1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=bw
goto aj
H:Fn3097(m,0,9314360)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto f
I:aE=bG
goto J
K:Fn3097(m,0,9383050)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto f
}
func Fn3518(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,ay,b,az,n,aA,N,aB,o,aC,O,P,aD,Q,p,aE int32
var aF,aG,q,aH,R,S,aI,T,aJ,r,U,aK,V,B,s,aL int32
var W,X,aM,Y,t,aN,aO,Z,C,u,aa,ab,ac,aP,ad,D int32
var aQ,ae,aR,k,aS,aT,aU,E,af,ag,ah,f,g,h,i,aV int32
var ai,v,F,aj,ak,al,aW,am,G,aX,an,aY,ao,H,I,J int32
var ap,aq,ar,as,aZ,w,x,a0,a1,a2,a3,j,l,K,y,e int32
var at,d,a4,a5,au,z,a6,a7,a8,av,L,a9,ba,A,aw,bb int32
var ax,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt int32
_,_=be,bl
c=0
ay=m.G0
b=ay-32
m.G0=b
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)=c
Fn3096(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
n= *_i32(a,uint32(l1)+28)
aA=Fn37990(m,l0,8998281)
a=m.M
if aA==0{goto q
}
if n&-2!=2{goto r
}
q=l1+48
aH=int32(*_u8(a,uint32(l1)+56))
if aH!=6{goto s
}
T= *_i32(a,uint32(q))
if T!=0{r=T
goto h
}
aJ= *_i32(a,16)
V=0
B=aJ
t:s=l1- -64
aL=int32(*_u8(a,uint32(l1)+72))
if aL!=6{goto u
}
Y= *_i32(a,uint32(s))
if Y!=0{t=Y
goto i
}
Z=0
v:C=0
if n==2{k=C
goto d
}
u=l1+80
aa=int32(*_u8(a,uint32(l1)+88))
if aa!=6{goto w
}
ad= *_i32(a,uint32(u))
if ad==0{k=C
goto d
}
D=ad
x:aQ= *_i32(a,uint32(D)+16)
ae=D+20
aR=Fn37997(m,ae)
a=m.M
if aQ==aR{k=ae
goto d
}
f=u
g=17
h=3
i=9
b:Fn11503(m,i,h,0,g,f)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c:m.G0=b+32
return
a:return
f:e=512
at=0
y:d=Fn11463(m,at,e<<1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn37990(m,l0,8998281)
a=m.M
if a5==0{goto z
}
a9=Fn34365(m,K,l,j,d,e,b+28)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
A=a9
A:aw= *_i32(a,uint32(b)+28)
if 0<aw{goto B
}
C:if e<A{e=A
at=d
goto y
}
if y!=0{goto D
}
E:ax=Fn3090(m,d,A,b+28)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn11415(m,d)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if ax!=0{goto F
}
*_i32(a,uint32(b))=l0
be=Fn13850(m,b+24,0,9370494,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(b)+28)
bh= *_i32(a,uint32(b)+24)
Fn3101(m,bg,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+24)
Fn11415(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto c
e:a0=Fn3107(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn11471(m,a0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
j=a2
l=w
K=x
y=1
goto f
j:Fn11503(m,ar,as,0,ap,aq)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto c
g:ap=J
aq=H
ar=9
as=I
goto j
k:v=ai+20
if n==1{w=v
x=c
goto e
}
F=l1- -64
aj=int32(*_u8(a,uint32(l1)+72))
if aj!=6{goto G
}
am= *_i32(a,uint32(F))
if am==0{w=v
x=c
goto e
}
G=am
H:aX= *_i32(a,uint32(G)+16)
an=G+20
aY=Fn37997(m,an)
a=m.M
if aX==aY{j=an
l=v
K=c
y=c
goto f
}
ao=2
I:H=F
I=ao
J=17
goto g
q:if uint32(n-3)<=4294967293{goto J
}
o=l1+48
aC=int32(*_u8(a,uint32(l1)+56))
if aC!=6{goto K
}
Q= *_i32(a,uint32(o))
if Q!=0{p=Q
goto l
}
ai=0
goto k
J:N=1
Fn11502(m,N,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
ap=0
aq=c
ar=N
as=c
goto j
l:aE= *_i32(a,uint32(p)+16)
aF=Fn37997(m,p+20)
a=m.M
if aE==aF{ai=p
goto k
}
H=o
I=1
J=16
goto g
K:O=1
P=Fn11520(m,o,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if P!=0{p=P
goto l
}
H=o
I=O
J=16
goto g
r:Fn11502(m,2,3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f=c
g=0
h=c
i=1
goto b
m:f=ag
g=16
h=ah
i=9
goto b
h:U= *_i32(a,uint32(r)+16)
aK=Fn37997(m,r+20)
a=m.M
if U==aK{V=r
B=U
goto t
}
f=q
g=16
h=1
i=9
goto b
s:R=1
S=Fn11520(m,q,R)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if S!=0{r=S
goto h
}
ag=q
ah=R
goto m
i:aN= *_i32(a,uint32(t)+16)
aO=Fn37997(m,t+20)
a=m.M
if aN==aO{Z=t
goto v
}
f=s
g=16
h=2
i=9
goto b
u:W=2
X=Fn11520(m,s,W)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if X==0{ag=s
ah=W
goto m
}
t=X
goto i
d:if 158<=uint32(B){goto L
}
if B!=0{goto M
}
aT=Fn3107(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
E=aT
N:af=Z+20
if k!=0{j=k
l=af
K=E
y=c
goto f
}
w=af
x=E
goto e
w:if aa==1{k=C
goto d
}
ab=3
ac=Fn11520(m,u,ab)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if ac!=0{D=ac
goto x
}
f=u
g=17
h=ab
i=9
goto b
L:Fn3101(m,1,8842281)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto c
M:E=V+20
goto N
G:if aj==1{w=v
x=c
goto e
}
ak=2
al=Fn11520(m,F,ak)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if al!=0{G=al
goto H
}
ao=ak
goto I
F: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=ax
goto c
O: *_i32(a,uint32(b)+16)=l0
bl=Fn13850(m,b+24,0,8618402,b+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(b)+28)
bo= *_i32(a,uint32(b)+24)
Fn3101(m,bn,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+24)
Fn11415(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if d!=0{goto P
}
Q:if y!=0{goto R
}
n: *_i32(a,uint32(l2)+8)=2
goto c
z:au=0
z=b+28
if z==au{L=au
goto o
}
a6= *_i32(a,uint32(z))
if a6<=0{goto S
}
av=0
T:L=av
o:A=L
goto A
S:if 0<=e{goto U
}
V: *_i32(a,uint32(z))=1
L=0
goto o
p:a7=Fn34361(m,8859707,j,25896711,0,l,l,d,e,z)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
av=a7
goto T
U:if d!=0{goto p
}
if e==0{goto p
}
goto V
B:if aw!=15{goto O
}
*_i32(a,uint32(b)+28)=0
goto C
D:Fn11415(m,j)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto E
P:Fn11415(m,d)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto Q
R:Fn11415(m,j)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto n
goto n
}
func Fn3570(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,av,i,aw,Q,ax,A,ay,R,az,aA,B,aB,aC,S,T int32
var aD,C,D,aE,aF,U,V,aG,E,s,aH,j,W,aI,aJ,v int32
var w,X,Y,Z,aa,ab,h,aK,d,aL,ac,aM,aN,ad,aO,ae int32
var af,aP,f,aQ,n,aR,ag,q,aS,aT,aU,aV,aW,k,x,aX int32
var aY,aZ,t,a0,a1,y,a2,a3,ah,a4,ai,a5,aj,F,a6,G int32
var ak,a7,al,a8,a9,am,ba,b,bb,c,bc,o,bd,be,bf,bg int32
var bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,p,br,bs,bt,bu,bv int32
var bw,bx,by,bz,bA,bB,bC,bD,bE,an,H,bF,r,bG,bH,bI int32
var bJ,I,bK,bL,bM,bN,z,ao,ap,e,bO,bP,bQ,bR,bS,bT int32
var bU,bV,aq,l,bW,u,bX,bY,bZ,ar,as,at,J,K,L,N int32
var b0 int32
var b1,au,b2,b3,O,P int64
_,_,_,_=bG,bI,bK,bM
g=0
av=m.G0
i=av-16
m.G0=i
Fn3096(m,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Q= *_i32(a,uint32(l0)+28)
if uint32(Q-5)<=4294967293{goto n
}
A=l0+48
ay=int32(*_u8(a,uint32(l0)+56))
if ay==4{goto o
}
R=1
az=Fn11526(m,A,i+8,R)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto g
}
J=A
K=g
L=R
N=9
h:Fn11503(m,N,L,0,K,J)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
f:m.G0=i+16
return
a:return
n:Fn11502(m,3,4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
J=g
K=g
L=g
N=1
goto h
g:B=l0- -64
aB=int32(*_u8(a,uint32(l0)+72))
if aB==6{goto p
}
S=2
T=Fn11520(m,B,S)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if T==0{as=B
at=S
goto i
}
C=T
q:D=l0+80
aE=int32(*_u8(a,uint32(l0)+88))
if aE==6{goto r
}
U=3
V=Fn11520(m,D,U)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if V==0{as=D
at=U
goto i
}
E=V
s:s= *_i32(a,uint32(l0)+16)
Fn3096(m,s-16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
j= *_i32(a,uint32(s-8))
if j==0{goto t
}
au= *_i64(a,uint32(i)+8)
if 2<=uint64(au){goto u
}
v= *_i32(a,uint32(C)+16)
if 0<=v{goto v
}
w:X=15
*_i32(a,uint32(s-12))=X
ap=X
x: *(*int32)(unsafe.Add(a,_consts[17]))=ap
e= *_i32(a,uint32(s-12))
if uint32(e)<=31{goto y
}
if uint32(e+128)<=8{goto z
}
if uint32(e-65536)<=34{goto A
}
if uint32(e-65792)<=32{goto B
}
if uint32(e-66048)<=13{goto C
}
if uint32(e-66304)<=21{goto D
}
if uint32(e-66560)<=8{goto E
}
if e&-2==66816{goto F
}
aq=9160398
G:l=aq
b: *_i32(a,uint32(i)+4)=l
*_i32(a,uint32(i))=e
Fn10898(m,0,2,8634750,i)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto f
o:b1= *_i64(a,uint32(A))
*_i64(a,uint32(i)+8)=b1
goto g
i:J=as
K=4
L=at
N=9
goto h
p:aC= *_i32(a,uint32(B))
C=aC
goto q
r:aF= *_i32(a,uint32(D))
E=aF
goto s
t:W=0
Fn13876(m,W,8664634,W)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto f
u:Fn11511(m,1,9256148,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto f
H:if Q==3{goto j
}
u= *_i32(a,uint32(l0)+96)
bX= *_i32(a,uint32(u)+24)
if bX!=0{goto I
}
Fn13804(m,u+8)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(u)+16)=4
*_i64(a,uint32(u)+8)=base.I64_extend_i32_u(z)
j:if z!=0{goto J
}
ar=2
K: *_i32(a,uint32(l1)+8)=ar
goto f
L:Y=base.I32_wrap_i64(au)
Z=20
aa=C+Z
ab=E+Z
h=s-12
aK=m.G0
d=aK-160
m.G0=d
if base.B2i32(-2<w)&base.B2i32(-1<=v)==0{goto M
}
if v<0{goto N
}
ac=v
O: *_i32(a,uint32(d)+92)=ac
*_i32(a,uint32(d)+88)=aa
b2= *_i64(a,uint32(d)+88)
*_i64(a,uint32(d)+8)=b2
Fn35523(m,d+96,d+8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if w<0{goto P
}
ad=w
Q: *_i32(a,uint32(d)+20)=ad
*_i32(a,uint32(d)+16)=ab
b3= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d))=b3
Fn35523(m,d+24,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
ae=d+96
af=d+24
aP=m.G0
f=aP-192
m.G0=f
aQ= *_i32(a,uint32(h))
if aQ<=0{goto R
}
S:x=0
k:aX= *_i32(a,uint32(h))
if 0<aX{I=g
goto l
}
aY=int32(*_u8(a,uint32(x)+8))
if aY&7==0{goto T
}
aZ=2
*_u16(a,uint32(f)+132)=uint16(aZ)
*_i32(a,uint32(f)+128)=26254004
t=Fn33903(m,j,Y,ae,f+128,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=2
*_u16(a,uint32(f)+68)=uint16(a1)
*_i32(a,uint32(f)+64)=26254004
y=Fn33903(m,j,Y,af,f- -64,h)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(h))
if 0<a3{r=g
goto e
}
ah=int32(*_u16(a,uint32(f)+132))
if ah&1!=0{goto U
}
ai=int32(*_u16(a,uint32(f)+68))
if ai&1!=0{r=g
goto e
}
a5= *_i32(a,uint32(t)+8)
aj=base.I32_extend16_s(ah)
if aj<0{goto V
}
F=aj>>5
W:a6= *_i32(a,uint32(y)+8)
G=base.I32_extend16_s(ai)
if G<0{goto X
}
ak=G>>5
Y:if F!=ak{r=g
goto e
}
a7= *_i32(a,uint32(y)+16)
if G&2!=0{goto Z
}
al=a7
aa:a8= *_i32(a,uint32(t)+16)
a9=int32(*_u16(a,uint32(t)+4))
if a9&2!=0{goto ab
}
am=a8
ac:ba=Fn37983(m,am,al,F<<1)
a=m.M
if base.B2i32(ba==0)==0{r=g
goto e
}
ad:b=f+36
*_i32(a,uint32(b)+24)=0
O=0
*_i64(a,uint32(b)+16)=O
*_i64(a,uint32(b)+8)=O
*_i64(a,uint32(b))=O
Fn33912(m,ae,b,h)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
c=f+8
*_i32(a,uint32(c)+24)=0
P=0
*_i64(a,uint32(c)+16)=P
*_i64(a,uint32(c)+8)=P
*_i64(a,uint32(c))=P
Fn33912(m,af,c,h)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
o=1
bd= *_i32(a,uint32(c))
be= *_i32(a,uint32(b))
if bd&be!=0{p=o
goto d
}
bf= *_i32(a,uint32(c)+4)
bg= *_i32(a,uint32(b)+4)
if bf&bg!=0{p=o
goto d
}
bh= *_i32(a,uint32(c)+8)
bi= *_i32(a,uint32(b)+8)
if bh&bi!=0{p=o
goto d
}
bj= *_i32(a,uint32(c)+12)
bk= *_i32(a,uint32(b)+12)
if bj&bk!=0{p=o
goto d
}
bl= *_i32(a,uint32(c)+16)
bm= *_i32(a,uint32(b)+16)
if bl&bm!=0{p=o
goto d
}
bn= *_i32(a,uint32(c)+20)
bo= *_i32(a,uint32(b)+20)
if bn&bo!=0{p=o
goto d
}
bp= *_i32(a,uint32(c)+24)
bq= *_i32(a,uint32(b)+24)
p=base.B2i32(bp&bq!=0)
d:if p!=0{H=o
goto m
}
br= *_i32(a,uint32(b)+24)
bs= *_i32(a,uint32(b)+20)
bt= *_i32(a,uint32(b)+16)
bu= *_i32(a,uint32(b)+12)
bv= *_i32(a,uint32(b)+8)
bw= *_i32(a,uint32(b))
bx= *_i32(a,uint32(b)+4)
if br|(bs|(bt|(bu|(bv|(bw|bx)))))==0{H=2
goto m
}
by= *_i32(a,uint32(c)+24)
bz= *_i32(a,uint32(c)+20)
bA= *_i32(a,uint32(c)+16)
bB= *_i32(a,uint32(c)+12)
bC= *_i32(a,uint32(c)+8)
bD= *_i32(a,uint32(c))
bE= *_i32(a,uint32(c)+4)
if by|(bz|(bA|(bB|(bC|(bD|bE)))))==0{goto ae
}
an=6
af:H=an
m:bF= *_i32(a,uint32(x)+8)
r=H&bF
e:bG=Fn35521(m,y)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=Fn35521(m,t)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
I=r
l:m.G0=f+192
bK=Fn35521(m,d+24)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=Fn35521(m,d+96)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
z=I
ag:m.G0=d+160
ao= *_i32(a,uint32(h))
if ao<=0{goto H
}
ap=ao
goto x
v:w= *_i32(a,uint32(E)+16)
if 0<=w{goto L
}
goto w
M: *_i32(a,uint32(h))=1
z=0
goto ag
N:aL=Fn37997(m,aa)
a=m.M
ac=aL
goto O
P:aN=Fn37997(m,ab)
a=m.M
ad=aN
goto Q
R:if j==0{goto ah
}
n=3
aR= *_i32(a,uint32(j)+4)
if aR!=944111087{k=n
goto c
}
ag= *_i32(a,uint32(j)+12)
if ag==0{x=j
goto k
}
q= *_i32(a,uint32(ag))
if q==0{k=n
goto c
}
aS= *_i32(a,uint32(q))
if aS!=944111087{k=n
goto c
}
aT=int32(*_u8(a,uint32(q)+4))
if aT!=2{k=n
goto c
}
aU=int32(*_u8(a,uint32(q)+5))
if aU!=0{k=n
goto c
}
aV=int32(*_u8(a,uint32(q)+6))
if aV!=0{k=n
goto c
}
aW=int32(*_u8(a,uint32(q)+7))
if aW==0{x=j
goto k
}
k=n
c: *_i32(a,uint32(h))=k
goto S
ah:k=1
goto c
T: *_i32(a,uint32(h))=27
I=g
goto l
U:a4=int32(*_u16(a,uint32(f)+68))
if a4&1!=0{goto ad
}
r=g
goto e
V:F=a5
goto W
X:ak=a6
goto Y
Z:al=y+6
goto aa
ab:am=t+6
goto ac
ae:an=2
goto af
y:bO= *_i32(a,uint32(e<<2)+uint32(_consts[18]))
l=bO
goto b
z:bP= *_i32(a,uint32(e<<2)+uint32(_consts[19]))
l=bP
goto b
A:bQ= *_i32(a,uint32(e<<2)+uint32(_consts[20]))
l=bQ
goto b
B:bR= *_i32(a,uint32(e<<2)+uint32(_consts[21]))
l=bR
goto b
C:bS= *_i32(a,uint32(e<<2)+uint32(_consts[22]))
l=bS
goto b
D:bT= *_i32(a,uint32(e<<2)+uint32(_consts[23]))
l=bT
goto b
E:bU= *_i32(a,uint32(e<<2)+uint32(_consts[24]))
l=bU
goto b
F:bV= *_i32(a,uint32(e<<2)+uint32(_consts[25]))
aq=bV
goto G
I:Fn11616(m,u,base.I64_extend_i32_u(z))
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto j
J:ar=3
goto K
}
func Fn4229(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var an,ao,ap,b,aq,o,e,p,i,j,x,Q,q,ar,R,as int32
var y,S,k,z,T,r,at,U,au,A,V,W,s,X,B,av int32
var Y,Z,aa,C,ab,l,D,ac,t,aw,ad,ax,E,ae,f,ay int32
var g,az,aA,af,aB,aC,aD,F,aE,aF,aG,ag,aH,aI,G,aJ int32
var aK,d,aL,ah,H,ai,u,aM,v,aN,aO,aP,aQ,I,J,aR int32
var K,L,aj,N,n,O,ak,w,aS,al,aT,P,am,c,aU int32
var h int64
_=av
an=m.G0
ao=m.G4
if an-ao<65536{goto e
}
ap=m.G0
m.G0=ap-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:aq=int32(*_u8(a,uint32(b)))
switch aq{case 0:goto h
default:I=b
case 13:goto i
}
c:J=I+1
if J!=l2{b=J
goto g
}
aR= *_i32(a,uint32(l0)+76)
K=J
L=aR
j:aj= *_i32(a,uint32(l0)+72)
N= *_i32(a,uint32(l0)+68)
n=K-L
if uint32(aj)<uint32(N+n){goto k
}
P=N
am=L
l:if n!=0{goto m
}
n: *_i32(a,uint32(l0)+68)=n+P
c=K
a:aU=m.G0
m.G0=aU+32
return c
e:base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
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
f:K=l1
L=l1
goto j
h:aa= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+68)
ab= *_i32(a,uint32(l0)+76)
l=b-ab
if uint32(aa)<uint32(C+l){goto t
}
E=C
ae=ab
u:if l!=0{goto v
}
w:f=l+E
*_i32(a,uint32(l0)+68)=f
ay=int32(*_u8(a,uint32(l0)+128))
if ay==1{goto x
}
*_i32(a,uint32(l0)+76)=b+1
ah= *_i32(a,uint32(l0)+72)
if uint32(ah)<uint32(f+3){goto y
}
v=f
z:aN=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
*_u8(a,uint32(v)+2)=uint8(aN)
aO=int32(*(*uint16)(unsafe.Add(a,_consts[27])))
*_u16(a,uint32(v))=uint16(aO)
*_i32(a,uint32(l0)+68)=v+3
aP= *_i32(a,uint32(l0)+44)
Fn3912(m,aP,b,45)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
I=b
goto c
i:o= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(l0)+68)
p= *_i32(a,uint32(l0)+76)
i=b+1
if uint32(l2)<=uint32(i){goto A
}
k=i-p
if uint32(o)<uint32(e+k){goto B
}
A=e
V=p
C:if k!=0{goto D
}
E:W=A+k
*_i32(a,uint32(l0)+68)=W
s=10
*_u8(a,uint32(W-1))=uint8(s)
X=b+2
*_i32(a,uint32(l0)+76)=X
B=int32(*_u8(a,uint32(b)+1))
av=base.B2i32(B==s)
if B==s{goto F
}
Y=i
G: *_i32(a,uint32(l0)+76)=Y
if B==s{goto H
}
Z=b
I:I=Z
goto c
A:j=b-p
if uint32(o)<uint32(e+j){goto J
}
y=e
S=p
K:if j!=0{goto L
}
M: *_i32(a,uint32(l0)+4)=3157
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=j+y
c=i
goto a
J:x= *_i32(a,uint32(l0)+64)
Q=j+o-x+4096
q=Fn4328(m,x,Q)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto s
}
*_i32(a,uint32(l0)+72)=q+Q
R=q+(e-x)
*_i32(a,uint32(l0)+68)=R
as= *_i32(a,uint32(l0)+76)
y=R
S=as
goto K
b:return 0
L:base.MemoryCopy(m,y,S,j)
goto M
B:z= *_i32(a,uint32(l0)+64)
T=k+o-z+4096
r=Fn4328(m,z,T)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i32(a,uint32(l0)+64)=r
if r==0{goto r
}
*_i32(a,uint32(l0)+72)=r+T
U=r+(e-z)
*_i32(a,uint32(l0)+68)=U
au= *_i32(a,uint32(l0)+76)
A=U
V=au
goto C
D:base.MemoryCopy(m,A,V,k)
goto E
F:Y=X
goto G
H:Z=i
goto I
t:D= *_i32(a,uint32(l0)+64)
ac=l+aa-D+4096
t=Fn4328(m,D,ac)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto q
}
*_i32(a,uint32(l0)+72)=ac+t
ad=t+(C-D)
*_i32(a,uint32(l0)+68)=ad
ax= *_i32(a,uint32(l0)+76)
E=ad
ae=ax
goto u
v:base.MemoryCopy(m,E,ae,l)
goto w
x:g= *_i32(a,uint32(l0)+32)
az= *_i32(a,uint32(g))
if az!=0{goto N
}
O: *_i32(a,uint32(g)+20)=f
af= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(g)+16)=af
if f==af{d=g
goto d
}
aB=int32(*_u8(a,uint32(l0)+120))
if aB&16==0{goto P
}
F=g
Q:aE=int32(*_u8(a,uint32(F)+44))
if aE&1!=0{goto R
}
ag=F
S:aH= *_i32(a,uint32(l0)+12)
aI= *_i32(a,uint32(l0)+8)
G=m.T0[aI].(func(*base.Module,int32,int32,int32)int32)(m,l0,ag,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
*_i32(a,uint32(l0)+32)=G
if G!=0{d=G
goto d
}
aK= *_i32(a,uint32(l0)+124)
if aK!=0{goto T
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
N:aA= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(g)+4)=aA
goto O
d:h=0
*_i64(a,uint32(d)+40)=h
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d))=h
aL= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aL
c=l2
goto a
P:Fn4163(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD= *_i32(a,uint32(l0)+32)
F=aD
goto Q
R:Fn4164(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
aG= *_i32(a,uint32(l0)+32)
ag=aG
goto S
T:c=l2
goto a
y:H= *_i32(a,uint32(l0)+64)
ai=ah-H+4099
u=Fn4328(m,H,ai)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto p
}
*_i32(a,uint32(l0)+72)=u+ai
v=u+(f-H)
goto z
k:O= *_i32(a,uint32(l0)+64)
ak=n+aj-O+4096
w=Fn4328(m,O,ak)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto o
}
*_i32(a,uint32(l0)+72)=w+ak
al=w+(N-O)
*_i32(a,uint32(l0)+68)=al
aT= *_i32(a,uint32(l0)+76)
P=al
am=aT
goto l
m:base.MemoryCopy(m,P,am,n)
goto n
}
func Fn4626(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,q,r,s,t,g,h,u,v,i,j,k,w,x,a,d int32
var y,l,z,A,B,C,D,E,F,G,n,H,I,J,K,L int32
var N,O,P,f,Q,o,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,e,p,aj int32
b=0
q=m.G0
r=m.G4
if q-r<65536{goto k
}
s=m.G0
m.G0=s-32
if uint32(l0)<=1105{goto l
}
if uint32(l0+-8192)<=1602{goto m
}
if uint32(l0-12288)<=981{goto n
}
if uint32(l0-19968)<=20903{goto o
}
if 254<uint32(l0-65280){goto p
}
i=l0&255
if i==4{goto q
}
if i==94{goto r
}
if uint32(l0-65281)<=92{goto s
}
if l0&65534!=65504{goto t
}
w=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[29]))))
a=w
a:if a&32768!=0{goto u
}
d=a
v:if 0<d{goto w
}
if l0!=0{goto d
}
f=0
x:Q=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+29)))
if Q!=0{goto y
}
z: *(*int32)(unsafe.Add(c,uint32(l1)+28))=0
if f==126{goto A
}
g:ad= *(*int32)(unsafe.Add(c,uint32(l1)+24))
ae= *(*int32)(unsafe.Add(c,uint32(l1)+16))
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,f,ad)
c=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if 0<=af{goto e
}
h:e= -1
c:p=e
B:aj=m.G0
m.G0=aj+32
return p
k:base.Wasm_trap_unreachable()
for{}
l:if l0&2046==714{a=b
goto a
}
if l0<=592{goto C
}
switch l0-593{case 0,16:a=b
goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto f
default:}
if l0==729{a=b
goto a
}
f:t=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[28]))))
a=t
goto a
C:switch l0-324{case 0,4:a=b
goto a
case 1,2,3:goto f
default:}
if l0!=183{goto f
}
a=b
goto a
i:if uint32(l0-9552)<36{a=b
goto a
}
if l0==8895{a=b
goto a
}
if l0==9737{a=b
goto a
}
if uint32(l0-9601)<15{a=b
goto a
}
if g==9660{a=b
goto a
}
if uint32(l0-9698)<4{a=b
goto a
}
if uint32(l0-9619)<3{a=b
goto a
}
x=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[30]))))
a=x
goto a
j:if l0==8786{a=b
goto a
}
if l0==8853{a=b
goto a
}
goto i
m:if l0==8213{goto D
}
g=l0&10238
if g==8806{a=b
goto a
}
if l0==8481{a=b
goto a
}
if l0==8457{a=b
goto a
}
if l0==8453{a=b
goto a
}
if l0&10223==8229{a=b
goto a
}
if l0==8214{a=b
goto a
}
if l0==8211{a=b
goto a
}
if l0&10235==8208{a=b
goto a
}
if uint32(l0-8560)<10{a=b
goto a
}
if l0<=8724{goto E
}
h=l0-8725
if 14<uint32(h){goto j
}
if int32(1)<<(uint(h)%32)&17409==0{goto j
}
a=b
goto a
D:a=41386
goto a
E:if 4<=uint32(l0-8598){goto i
}
a=b
goto a
n:if l0==12539{goto F
}
if 13055<uint32(l0){a=b
goto a
}
if l0==12963{a=b
goto a
}
if l0==12849{a=b
goto a
}
if l0==12306{a=b
goto a
}
if l0&13310==12294{a=b
goto a
}
if uint32(l0-12312)<41{a=b
goto a
}
if uint32(l0-12443)<4{a=b
goto a
}
if uint32(l0-12540)<3{a=b
goto a
}
u=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[31]))))
a=u
goto a
F:a=41380
goto a
o:v=int32(*(*uint16)(unsafe.Add(c,uint32(l0<<1)+uint32(_consts[32]))))
a=v
goto a
p:a=b
goto a
q:a=41447
goto a
r:a=41387
goto a
s:a=l0-23392
goto a
t:if l0==65507{goto G
}
j=0
H:if l0==65509{goto I
}
k=j
J:a=k
goto a
G:j=41982
goto H
I:k=41892
goto J
e:p=0
goto B
d:ah=Fn4752(m,l0,l1)
c=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if 0<=ah{goto e
}
goto h
u:d=a-32896
goto v
w:if 32896<uint32(d){goto d
}
if uint32(d-128)<8353{goto d
}
if uint32(d)<=127{f=d
goto x
}
y=int32(*(*uint8)(unsafe.Add(c,uint32(l1)+29)))
if y<<8!=512{goto K
}
L: *(*int32)(unsafe.Add(c,uint32(l1)+28))=512
n= -1
H= *(*int32)(unsafe.Add(c,uint32(l1)+24))
I= *(*int32)(unsafe.Add(c,uint32(l1)+16))
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,int32(uint32(d)>>8)&127,H)
c=m.M
K=m.ExcPending
if K!=0{goto b
}
if J<0{e=n
goto c
}
L= *(*int32)(unsafe.Add(c,uint32(l1)+24))
N= *(*int32)(unsafe.Add(c,uint32(l1)+16))
O=m.T0[N].(func(*base.Module,int32,int32)int32)(m,d&127,L)
c=m.M
P=m.ExcPending
if P!=0{goto b
}
if O<0{e=n
goto c
}
goto e
K:l= -1
z= *(*int32)(unsafe.Add(c,uint32(l1)+24))
A= *(*int32)(unsafe.Add(c,uint32(l1)+16))
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,126,z)
c=m.M
C=m.ExcPending
if C!=0{goto b
}
if B<0{e=l
goto c
}
D= *(*int32)(unsafe.Add(c,uint32(l1)+24))
E= *(*int32)(unsafe.Add(c,uint32(l1)+16))
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,123,D)
c=m.M
G=m.ExcPending
if G!=0{goto b
}
if F<0{e=l
goto c
}
goto L
b:return 0
y:o= -1
R= *(*int32)(unsafe.Add(c,uint32(l1)+24))
S= *(*int32)(unsafe.Add(c,uint32(l1)+16))
T=m.T0[S].(func(*base.Module,int32,int32)int32)(m,126,R)
c=m.M
U=m.ExcPending
if U!=0{goto b
}
if T<0{e=o
goto c
}
V= *(*int32)(unsafe.Add(c,uint32(l1)+24))
W= *(*int32)(unsafe.Add(c,uint32(l1)+16))
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,125,V)
c=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X<0{e=o
goto c
}
goto z
A:Z= *(*int32)(unsafe.Add(c,uint32(l1)+24))
aa= *(*int32)(unsafe.Add(c,uint32(l1)+16))
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,126,Z)
c=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if ab<0{goto h
}
goto g
goto g
}
func Fn5291(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,N,b,o,O,p,P,u,Q,R,q,S,v,T,U,w int32
var x,y,z,A,B,V,C,g,r,W,X,D,Y,Z,j,aa int32
var h,ab,ac,ad,E,F,ae,G,af,ag,d,e,ah,ai,aj,k int32
var ak,al,am,an,c,l,ao,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,i,aG,aH,aI int32
var aJ,aK,aL,aM,H,s,f,aN,I,n,J,K,L,aO,aP,aQ int64
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int64
t=0
N=m.G0
b=N-112
m.G0=b
*_i64(a,uint32(b)+96)=0
o= *_i32(a,uint32(l0)+28)
if uint32(o-5)<=4294967292{goto i
}
p=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==4{goto j
}
u=1
Q=Fn11526(m,p,b+104,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{w=p
x=u
goto k
}
l:if o==2{g=0
goto d
}
q=l0+80
S=int32(*_u8(a,uint32(l0)+88))
if S==4{goto m
}
v=3
T=Fn11526(m,q,b+96,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto e
}
w=q
x=v
k:y=w
z=x
A=9
n:B=0
Fn11503(m,A,z,B,B,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f:m.G0=b+112
return
d:r=l0- -64
W=int32(*_u8(a,uint32(l0)+72))
if W==4{goto o
}
aM=Fn13641(m,r,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
H=aM
p: *_u32(a,uint32(b)+92)=uint32(H)
if g!=0{goto q
}
ak= *_i32(a,uint32(b)+104)
al= *_i32(a,uint32(b)+96)
am=Fn14078(m,ak,b+92,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=0
l=am
r:if l<0{goto s
}
if l==0{goto b
}
if c==0{goto b
}
aO=int64(*_i32(a,uint32(b)+64))
Fn11550(m,c,8809345,10,aO)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aP=int64(*_i32(a,uint32(b)+60))
Fn11550(m,c,8809376,10,aP)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
aQ=int64(*_i32(a,uint32(b)+68))
Fn11550(m,c,9005769,9,aQ)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
aR=int64(*_i32(a,uint32(b)+72))
Fn11550(m,c,8438534,9,aR)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
aS=int64(*_i32(a,uint32(b)+32))
Fn11550(m,c,8543699,9,aS)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
aT=int64(*_i32(a,uint32(b)+36))
Fn11550(m,c,8543690,8,aT)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
aU=int64(*_i32(a,uint32(b)+40))
Fn11550(m,c,8543709,8,aU)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aV=int64(*_i32(a,uint32(b)+48))
Fn11550(m,c,8497825,9,aV)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
aW=int64(*_i32(a,uint32(b)+52))
Fn11550(m,c,8497835,9,aW)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
aX=int64(*_i32(a,uint32(b)+76))
Fn11550(m,c,8571624,11,aX)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
aY=int64(*_i32(a,uint32(b)+80))
Fn11550(m,c,8433205,8,aY)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aZ=int64(*_i32(a,uint32(b)+84))
Fn11550(m,c,8433214,9,aZ)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
a0=int64(*_i32(a,uint32(b)+56))
Fn11550(m,c,8694302,8,a0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
a1= *_i64(a,uint32(b)+8)
Fn11550(m,c,9115809,16,a1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
a2= *_i64(a,uint32(b))
Fn11550(m,c,9115960,15,a2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
a3= *_i64(a,uint32(b)+24)
Fn11550(m,c,9115826,16,a3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
a4= *_i64(a,uint32(b)+16)
Fn11550(m,c,9115976,15,a4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b:i= *_i32(a,uint32(r))
aG= *_i32(a,uint32(i)+24)
if aG!=0{goto t
}
Fn13804(m,i+8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(i)+16)=4
a6=int64(*_i32(a,uint32(b)+92))
*_i64(a,uint32(i)+8)=a6
g: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(l)
goto f
e:if o==4{goto u
}
C=0
v:g=C
goto d
i:Fn11502(m,2,4)
a=m.M
O=m.ExcPending
if O==0{y=t
z=t
A=1
goto n
}
a:return
j:aJ= *_i64(a,uint32(p))
*_i64(a,uint32(b)+104)=aJ
goto l
m:aK= *_i64(a,uint32(q))
*_i64(a,uint32(b)+96)=aK
goto e
u:C=l0+96
goto v
o:aL= *_i64(a,uint32(r))
H=aL
goto p
q:D=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(g)+8))
if Z==10{goto w
}
h=g
x:Fn13804(m,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(h)+8)=775
*_i32(a,uint32(h))=D
E=h
y:F=0
base.MemoryFill(m,b,F,int32(88))
ae= *_i32(a,uint32(b)+104)
G=b+92
af= *_i32(a,uint32(b)+96)
ag=m.G0
d=ag-32
m.G0=d
*_i32(a,uint32(d)+28)=F
s=0
*_i64(a,uint32(d)+16)=s
*_i64(a,uint32(d)+8)=s
*_i64(a,uint32(d))=s
z:e=m.Gophper.Proc_wait(m,ae,af&1,d+28,d)
a=m.M
if e== -27{goto A
}
if 0<=e{goto B
}
C: *(*int32)(unsafe.Add(a,_consts[15]))=0-e
k= -1
c:m.G0=d+32
c=E
l=k
goto r
D:ac=Fn11622(m,j,D)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto f
}
E=j+8
goto y
w:j= *_i32(a,uint32(g))
aa= *_i32(a,uint32(j)+24)
if aa!=0{goto D
}
h=j+8
goto x
B:if G==0{goto h
}
if e==0{goto h
}
aj= *_i32(a,uint32(d)+28)
*_i32(a,uint32(G))=aj
h:if b==0{k=e
goto c
}
if e==0{k=e
goto c
}
f=0
*_i64(a,uint32(b)+36)=f
aN= *_i64(a,uint32(d)+16)
*_u32(a,uint32(b)+32)=uint32(aN)
*_i64(a,uint32(b)+44)=f
*_i64(a,uint32(b)+52)=f
*_i64(a,uint32(b)+60)=f
*_i64(a,uint32(b)+68)=f
*_i64(a,uint32(b)+76)=f
*_i32(a,uint32(b)+84)=0
I= *_i64(a,uint32(d)+8)
n=1000000
J=base.I64_div_s(I,n)
*_i64(a,uint32(b)+16)=J
K= *_i64(a,uint32(d))
L=base.I64_div_s(K,n)
*_i64(a,uint32(b))=L
*_i64(a,uint32(b)+24)=I-J*n
*_i64(a,uint32(b)+8)=K-L*n
k=e
goto c
A:ah=Fn14117(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto z
}
goto C
s:ao= *(*int32)(unsafe.Add(a,_consts[15]))
*(*int32)(unsafe.Add(a,_consts[33]))=ao
goto b
t:a5=int64(*_i32(a,uint32(b)+92))
Fn11616(m,i,a5)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto g
goto g
}
func Fn5626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ad,a0,a1,ae,a2,af,ag,a3,G,H int64
var d,b,a4,a5,a6,a7,a8,a9,ah,ba,s,bb,i,e,bc,bd int32
var t,be,ai,bf,I,J,aj,ak,al,u,am,v,an,bg,K,bh int32
var w,ao,ap,bi,bj,bk,bl,bm,j,f,bn,bo,x,bp,aq,bq int32
var L,N,ar,as,at,y,au,z,av,br,O,bs,bt,bu,A,P int32
var aw,ax,bv,bw,ay,bx,by,az,o,B,aA,bz,bA,bB,bC,bD int32
var bE,k,g,aB,c,aC,bF,bG,aD,aE,aF,Q,bH,aG,bI,bJ int32
var aH,bK,R,bL,aI,p,q,bM,bN,S,C,aJ,bO,T,U,bP int32
var bQ,aK,bR,h,aL,l,D,r,V,aM,bS,aN,bT,aO,aP,aQ int32
var E,F,W,aR,aS,X,aT,aU,bU,Y,Z,bV,bW,aV,aa,n int32
var ab,bX,aW,ac,bY,aX,bZ,b0,b1,b2,aY,aZ,b3 int32
ad=0
d=m.G0
b=d+ -64
m.G0=b
*_i64(a,uint32(b)+40)=ad
a4= *_i32(a,uint32(l0)+28)
switch a4-2{case 0:goto s
case 1:goto t
default:}
Fn11502(m,2,3)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
b:m.G0=b- -64
return
j:Fn11503(m,9,aZ,0,aY,A)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
c:aB= *_i32(a,uint32(g))
c= *_i32(a,uint32(aB-12))
if c==0{goto u
}
bG= *_i32(a,uint32(l0)+28)
if(k^1)&base.B2i32(bG!=2)==0{goto v
}
af= *_i64(a,uint32(b)+48)
if af<0{goto w
}
if c==0{goto x
}
bJ= *_i32(a,uint32(c))
aH=bJ
y:ag= *_i64(a,uint32(b)+48)
if base.I64_extend_i32_s(aH)<=af{goto z
}
R=base.I32_wrap_i64(ag)
A:bL= *_i32(a,uint32(l0)+28)
aI= *_i32(a,uint32(b)+60)
if aI!=0{goto B
}
G= *_i64(a,uint32(b)+40)
if G<0{ac=9434638
goto k
}
if c==0{goto C
}
bX= *_i32(a,uint32(c)+4)
aW=bX
D:if G<base.I64_extend_i32_s(aW){H=G
goto l
}
ac=8508927
k: *_i32(a,uint32(b))=bL
Fn13880(m,ac,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
E:bE= *_i32(a,uint32(B))
*_i32(a,uint32(b)+60)=bE
k=o
g=j
goto c
F:bD= *_i32(a,uint32(w))
*_i32(a,uint32(b)+60)=bD
k=0
g=i
goto c
t:j=l0+48
f= *(*int32)(unsafe.Add(a,_consts[34]))
bn=int32(*_u8(a,uint32(l0)+56))
if bn==8{goto G
}
O=f
H:if O==0{goto I
}
bt= *_i32(a,uint32(O)+4)
Fn11503(m,3,1,bt+20,0,j)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
s:if l3==0{goto m
}
a5= *_i32(a,uint32(l0)+12)
a6= *_i32(a,uint32(a5)+8)
*_i32(a,uint32(b)+32)=a6
Fn13870(m,8192,9080525,d+-32)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *(*int32)(unsafe.Add(a,_consts[1]))
if a8!=0{goto b
}
a9= *_i32(a,uint32(l0)+28)
if a9==2{goto m
}
ah=2
Fn11502(m,ah,ah)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
s=0
Fn11503(m,1,s,s,s,s)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
m:i=l0+48
e= *(*int32)(unsafe.Add(a,_consts[34]))
bc=int32(*_u8(a,uint32(l0)+56))
if bc==8{goto J
}
K=e
K:if K!=0{goto L
}
Fn11503(m,9,1,0,18,i)
a=m.M
bh=m.ExcPending
if bh==0{goto b
}
a:return
L:bl= *_i32(a,uint32(K)+4)
Fn11503(m,3,1,bl+20,0,i)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
e:w=l0- -64
ao=int32(*_u8(a,uint32(l0)+72))
if ao==6{goto F
}
if ao==4{goto M
}
bi=Fn11533(m,w,d+-4,d+-24,2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{k=0
g=i
goto c
}
Fn11503(m,9,2,0,28,w)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
J:if e==0{goto e
}
bd= *_i32(a,uint32(i))
t= *_i32(a,uint32(bd)+16)
if t==e{goto e
}
be=int32(*_u8(a,uint32(e)+16))
if be&1!=0{goto N
}
al=t
O:u= *_i32(a,uint32(al)+8)
am=base.B2i32(u==e)
if u==e{v=am
goto f
}
if u!=0{al=u
goto O
}
v=am
f:an=v
P:if an!=0{goto e
}
bg= *(*int32)(unsafe.Add(a,_consts[34]))
K=bg
goto K
N:ai= *_i32(a,uint32(t)+312)
if ai==0{goto Q
}
bf= *_i32(a,uint32(t)+328)
I=bf
J=ai-1
R:aj= *_i32(a,uint32(I))
ak=base.B2i32(aj==e)
if aj==e{v=ak
goto f
}
if J!=0{I=I+4
J=J-1
goto R
}
v=ak
goto f
Q:an=0
goto P
M:ap=0
*_i32(a,uint32(b)+60)=ap
a0= *_i64(a,uint32(w))
*_i64(a,uint32(b)+40)=a0
k=ap
g=i
goto c
g:A=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if l3!=0{goto S
}
if P==4{goto n
}
ay=2
bx=Fn11526(m,A,d+-16,ay)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{aY=0
aZ=ay
goto j
}
o=0
o:B=l0+80
aA=int32(*_u8(a,uint32(l0)+88))
if aA==6{goto E
}
if aA==4{goto T
}
bz=Fn11533(m,B,d+-4,d+-24,3)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{k=o
g=j
goto c
}
Fn11503(m,9,3,0,28,B)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
G:if f==0{goto g
}
bo= *_i32(a,uint32(j))
x= *_i32(a,uint32(bo)+16)
if x==f{goto g
}
bp=int32(*_u8(a,uint32(f)+16))
if bp&1!=0{goto U
}
at=x
V:y= *_i32(a,uint32(at)+8)
au=base.B2i32(y==f)
if y==f{z=au
goto h
}
if y!=0{at=y
goto V
}
z=au
h:av=z
W:if av!=0{goto g
}
br= *(*int32)(unsafe.Add(a,_consts[34]))
O=br
goto H
U:aq= *_i32(a,uint32(x)+312)
if aq==0{goto X
}
bq= *_i32(a,uint32(x)+328)
L=bq
N=aq-1
Y:ar= *_i32(a,uint32(L))
as=base.B2i32(ar==f)
if ar==f{z=as
goto h
}
if N!=0{L=L+4
N=N-1
goto Y
}
z=as
goto h
X:av=0
goto W
I:Fn11503(m,9,1,0,18,j)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
p: *_i64(a,uint32(b)+48)=ae
o=az
goto o
n:a1= *_i64(a,uint32(A))
ae=a1
az=0
goto p
S:if P==4{goto n
}
aw=1
if P==aw{goto Z
}
ax=2
bv=Fn11526(m,A,d+-16,ax)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{o=0
goto o
}
aY=aw
aZ=ax
goto j
Z:ae=ad
az=1
goto p
T: *_i32(a,uint32(b)+60)=0
a2= *_i64(a,uint32(B))
*_i64(a,uint32(b)+40)=a2
k=o
g=j
goto c
u:aC=0
Fn13876(m,aC,9048848,aC)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto b
v:aD=aB-8
aE= *_i32(a,uint32(aD))
if aE<0{goto aa
}
Q=aE
ab:if c==0{goto ac
}
bH= *_i32(a,uint32(c))
aG=bH
ad:if Q<aG{R=Q
goto A
}
*_i32(a,uint32(l1)+8)=2
goto b
aa:aF=0
*_i32(a,uint32(aD))=aF
Q=aF
goto ab
ac:aG=0
goto ad
w:Fn11511(m,2,9434711,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
x:aH=0
goto y
z:a3= *_i64(a,uint32(g))
*_i64(a,uint32(b)+24)=a3
*_i64(a,uint32(b)+16)=ag
Fn10898(m,0,2,9011157,d+-48)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l: *_i64(a,uint32(b)+40)=H
aX=base.I32_wrap_i64(H)
if l2==1{goto ae
}
b1=Fn36675(m,c,R,aX)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(b1)
goto b
B:p=aI+20
q= -1
if c==0{n=q
goto d
}
if p==0{n=q
goto d
}
bM=int32(*_u8(a,uint32(p)))
if bM==0{n=q
goto d
}
bN= *_i32(a,uint32(c)+8)
if bN==0{n=q
goto d
}
S=p
af:C=int32(*_u8(a,uint32(S)))
if C==34{goto i
}
if C==0{goto ag
}
bR=Fn34283(m,C)
a=m.M
if bR==base.I32_extend8_s(C){S=S+1
goto af
}
i:h=Fn37993(m,p)
a=m.M
if h==0{n=q
goto d
}
aL=int32(*_u8(a,uint32(h)))
if aL!=0{goto ah
}
aS=h
ai:X=0
*_u8(a,uint32(aS))=uint8(X)
aT= -1
aU= *_i32(a,uint32(c)+4)
if aU<=X{aa=aT
goto q
}
bU= *_i32(a,uint32(c)+8)
Y=bU
Z=X
aj:bV= *_i32(a,uint32(Y))
bW=Fn37990(m,h,bV)
a=m.M
if bW==0{goto ak
}
aV=Z+1
if aU!=aV{Y=Y+28
Z=aV
goto aj
}
aa=aT
q:Fn38023(m,h)
a=m.M
n=aa
d:ab=n
al:if 0<=ab{goto am
}
ac=8508999
goto k
ag:aJ= *_i32(a,uint32(c)+4)
if aJ<=0{goto i
}
bO= *_i32(a,uint32(c)+8)
T=bO
U=0
an:bP= *_i32(a,uint32(T))
bQ=Fn37990(m,p,bP)
a=m.M
if bQ==0{goto ao
}
aK=U+1
if aJ!=aK{T=T+28
U=aK
goto an
}
goto i
ao:ab=U
goto al
ah:l=h
D=aL
r=h
V=0
ap:if V&1!=0{goto aq
}
aN=D&255
if aN==34{goto ar
}
bT=Fn34283(m,aN)
a=m.M
aO=bT
as:aP=aO
aQ=l
at: *_u8(a,uint32(r))=uint8(aP)
E=aQ
F=r+1
W=V
r:aR=int32(*_u8(a,uint32(E)+1))
if aR!=0{l=E+1
D=aR
r=F
V=W
goto ap
}
aS=F
goto ai
aq:if D&255!=34{aO=D
goto as
}
aM=34
bS=int32(*_u8(a,uint32(l)+1))
if bS==aM{aP=aM
aQ=l+1
goto at
}
E=l
F=r
W=0
goto r
ar:E=l
F=r
W=1
goto r
ak:aa=Z
goto q
am:H=base.I64_extend_i32_u(ab)
goto l
C:aW=0
goto D
ae:bZ=Fn36674(m,c,R,aX)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(bZ)
goto b
}
func Fn5750(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,b,s,W,X,l,g,Y,z,Z,t,u,A,B,C,n int32
var D,o,E,aa,ab,ac,ad,ae,af,i,e,ag,ah,ai,aj,F int32
var ak,f,al,am,an,ao,ap,aq,v,ar,as,at,G,au,p,j int32
var av,aw,H,ax,I,J,ay,az,aA,aB,aC,aD,h,d,K,k int32
var L,aE,aF,aG,q,aH,aI,N,aJ,w,aK,O,P,Q,x,aL int32
var y,aM,r,aN,aO,R,aP,aQ,aR,c,aS,S,aT,aU,aV,aW int32
var aX,aY,T,aZ,a0,a1,U,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba int64
_,_,_,_,_=ai,ay,aC,aF,a6
V=m.G0
b=V-144
m.G0=b
*_i32(a,uint32(b)+120)=0
*_i64(a,uint32(b)+104)=12288
*_i64(a,uint32(b)+96)=0
s= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(s)+20)
X= *_i32(a,uint32(W))
l= *_i32(a,uint32(s)+16)
g= *(*int32)(unsafe.Add(a,_consts[35]))
if l!=g{goto k
}
l:aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=b+96
*_i32(a,uint32(b)+24)=b+120
*_i32(a,uint32(b)+20)=b+104
*_i32(a,uint32(b)+16)=b+124
ab=Fn11538(m,aa,8805256,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab== -1{goto b
}
i=1
m:e=s-X
ag= *_i32(a,uint32(e))
if ag!=0{goto n
}
*_i32(a,uint32(b)+52)=0
F= *_i32(a,uint32(b)+124)
ak= *_i32(a,uint32(F)+16)
f=Fn5851(m,F+20,ak,b+52,i^1,2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if f==0{goto o
}
*_i32(a,uint32(b)+124)=f
aq= *_i32(a,uint32(b)+120)
v=Fn5840(m,f,aq,i,8,b+92,b+116)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(f)+4))
if as&64!=0{p=v
goto c
}
at= *_i32(a,uint32(f))
G=at-1
*_i32(a,uint32(f))=G
if G!=0{p=v
goto c
}
Fn11415(m,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
p=v
c:if p== -1{goto p
}
h= *_i32(a,uint32(b)+92)
d=int32(*_u16(a,uint32(h)+268))
if i!=0{goto q
}
if d&128==0{w=d
goto h
}
L=8579469
r:aE= *(*int32)(unsafe.Add(a,_consts[36]))
aF=Fn11991(m,aE,0,L,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
q= *_i32(a,uint32(b)+52)
aH=int32(*_u8(a,uint32(q)+4))
if aH&64!=0{goto b
}
aI= *_i32(a,uint32(q))
N=aI-1
*_i32(a,uint32(q))=N
if N!=0{goto b
}
Fn11415(m,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:m.G0=b+144
return
s:ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=b+120
*_i32(a,uint32(b)+36)=b+104
*_i32(a,uint32(b)+32)=b+124
ae=Fn11538(m,ad,9602894,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{goto b
}
i=0
goto m
k:Y=int32(*_u8(a,uint32(g)+16))
if Y&1!=0{goto t
}
C=l
u:n= *_i32(a,uint32(C)+8)
D=base.B2i32(n==g)
if n==g{o=D
goto d
}
if n!=0{C=n
goto u
}
o=D
d:E=o
v:if E==0{goto s
}
goto l
t:z= *_i32(a,uint32(l)+312)
if z==0{goto w
}
Z= *_i32(a,uint32(l)+328)
t=Z
u=z-1
x:A= *_i32(a,uint32(t))
B=base.B2i32(A==g)
if A==g{o=B
goto d
}
if u!=0{t=t+4
u=u-1
goto x
}
o=B
goto d
w:E=0
goto v
a:return
n:ah= *(*int32)(unsafe.Add(a,_consts[37]))
ai=Fn11991(m,ah,0,8992082,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
o:am= *_i32(a,uint32(b)+124)
an= *_i32(a,uint32(b)+120)
ao=Fn5840(m,am,an,i,8,b+92,b+116)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
p=ao
goto c
p:j= *_i32(a,uint32(b)+52)
if j==0{goto e
}
av=int32(*_u8(a,uint32(j)+4))
if av&64!=0{goto e
}
aw= *_i32(a,uint32(j))
H=aw-1
*_i32(a,uint32(j))=H
if H!=0{goto e
}
Fn11415(m,j)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e:I= *(*int32)(unsafe.Add(a,_consts[36]))
J= *_i32(a,uint32(b)+116)
if J!=0{goto y
}
aC=Fn11991(m,I,0,9062255,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
y: *_i32(a,uint32(b))=J
ay=Fn11991(m,I,0,8635152,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+116)
Fn11415(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
h:if w&256==0{goto z
}
A: *_i32(a,uint32(e)+4)=23295888
*_i32(a,uint32(e))=h
O= *_i32(a,uint32(h))
P=O+20
Q= *_i32(a,uint32(O)+16)
x= *_i32(a,uint32(b)+52)
if x!=0{goto B
}
aQ=Fn13785(m,9439202,7,P,Q)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=aQ
f: *_i32(a,uint32(b)+72)=c
aS= *_i32(a,uint32(c)+4)
ba= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+56)=ba
*_i32(a,uint32(b)+64)=4
if aS&64!=0{goto C
}
S=262
D: *_i32(a,uint32(b)+80)=S
aT= *(*int32)(unsafe.Add(a,_consts[38]))
aU= *_i32(a,uint32(aT)+228)
aV= *_i32(a,uint32(l0)+16)
Fn12024(m,aU,aV,b+72,b+56)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=int32(*_u8(a,uint32(c)+4))
if aX&64!=0{goto i
}
aY= *_i32(a,uint32(c))
T=aY-1
*_i32(a,uint32(c))=T
if T!=0{goto i
}
Fn11415(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
i:a0= *_i32(a,uint32(b)+92)
a1=int32(*_u8(a,uint32(a0)+269))
if a1&1==0{goto E
}
a4= *(*int32)(unsafe.Add(a,_consts[1]))
if a4!=0{goto j
}
a5= *_i32(a,uint32(e))
*_i32(a,uint32(b)+136)=13
*_i32(a,uint32(b)+128)=e
a6=Fn13291(m,27992456,a5,4,b+128)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
j:a8= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(e)+36)=a8
goto b
q:if d&64==0{k=d
goto g
}
if d&8==0{k=d
goto g
}
a9= *_i64(a,uint32(b)+96)
if a9!=3{k=d
goto g
}
K=d&-97|32
*_u16(a,uint32(h)+268)=uint16(K)
k=K
g:if k&128!=0{w=k
goto h
}
L=8579397
goto r
z:aK= *_i32(a,uint32(h)+216)
*_i32(a,uint32(h)+216)=aK+1
goto A
B:aL= *_i32(a,uint32(x)+16)
y=Fn13786(m,9439202,7,P,Q,x+20,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
r= *_i32(a,uint32(b)+52)
aN=int32(*_u8(a,uint32(r)+4))
if aN&64!=0{c=y
goto f
}
aO= *_i32(a,uint32(r))
R=aO-1
*_i32(a,uint32(r))=R
if R!=0{c=y
goto f
}
Fn11415(m,r)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=y
goto f
C:S=6
goto D
E:U= *_i32(a,uint32(e))
a2=int32(*_u16(a,uint32(U)+268))
a3=a2&65407|w&128
*_u16(a,uint32(U)+268)=uint16(a3)
goto j
}
func Fn7623(m*base.Module,l0 int32,l1 int32){a:=m.M
var aZ,a0,a1,b,am,a2,a3,p,a4,F,a5,an,a6,G,a7,ao int32
var ap,e,a8,a9,ba,bb,aq,bc,bd,ar,be,bf,bg,as,bh,bi int32
var bj,bk,bl,bm,A,at,bn,bo,B,au,bp,bq,br,av,aw,bs int32
var q,H,r,bt,bu,I,J,bv,ax,bw,K,L,bx,ay,N,s int32
var t,u,f,by,az,bz,O,P,bA,aA,bB,Q,R,bC,aB,C int32
var aC,g,S,aD,aE,v,aF,w,h,bD,aG,T,bE,U,V,bF int32
var aH,W,bG,X,Y,bH,aI,D,aJ,bI,aK,aL,i,aM,bJ,j int32
var aN,c,k,bK,aO,bL,Z,aa,bM,aP,bN,ab,ac,bO,aQ,d int32
var aR,bP,bQ,ad,ae,bR,aS,af,ag,bS,aT,l,bT,bU,bV,bW int32
var bX,x,y,z,n,bY,aU,bZ,ah,ai,b0,aV,b1,aj,ak,b2 int32
var aW,E,aX,o,al,b3,b4 int32
var aY,b5,b6 int64
_,_,_=a2,bW,b3
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto r
}
a1=m.G0
b=a1-32
m.G0=b
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=l1
am=l0+296
aY=base.I64_extend_i32_u(l1)
a2=Fn13297(m,am,aY,b+16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
p= *_i32(a,uint32(l1)+44)
if p!=0{goto s
}
t:A= *_i32(a,uint32(l1)+16)
if A==0{goto i
}
at= *_i32(a,uint32(A)+20)
if at==0{goto i
}
bn= *_i32(a,uint32(A)+8)
bo= *_i32(a,uint32(A)+16)
B=bo
au=at
u:bp=int32(*_u8(a,uint32(B+8)))
if bp!=0{goto v
}
w:av=au-1
if av!=0{B=B+(32-bn<<2&16)
au=av
goto u
}
i:aw= *_i32(a,uint32(l1)+32)
if aw!=0{goto x
}
y:q= *_i32(a,uint32(l1)+20)
if q==0{goto j
}
H=b+12
r= *_i32(a,uint32(q)+20)
bt=int32(*_u8(a,uint32(q)+8))
if bt&4!=0{goto z
}
if r!=0{goto A
}
*_i32(a,uint32(H))=0
k:s= *_i32(a,uint32(l1)+20)
t=0
u= *_i32(a,uint32(s)+20)
f= *_i32(a,uint32(b+12))
by= *_i32(a,uint32(s)+8)
az=by&4
if az!=0{goto B
}
if uint32(u)<=uint32(f){g=t
goto b
}
bB= *_i32(a,uint32(s)+16)
Q=f
R=bB+f<<5+8
C:bC=int32(*_u8(a,uint32(R)))
if bC!=0{C=Q
goto l
}
aB=Q+1
if u!=aB{Q=aB
R=R+32
goto C
}
g=t
b:S=g
D:if S==0{goto j
}
aD=S
E:aE= *_i32(a,uint32(aD))
v= *_i32(a,uint32(l1)+20)
aF=b+16
w= *_i32(a,uint32(v)+20)
h= *_i32(a,uint32(b+12))
bD= *_i32(a,uint32(v)+8)
aG=bD&4
if aG!=0{goto F
}
W=3
if uint32(w)<=uint32(h){i=W
goto c
}
bG= *_i32(a,uint32(v)+16)
X=h
Y=bG+h<<5+8
G:bH=int32(*_u8(a,uint32(Y)))
if bH!=0{D=X
aJ=W
goto m
}
aI=X+1
if w!=aI{X=aI
Y=Y+32
goto G
}
i=W
c:aM=i
H:if aM==1{goto I
}
bT= *_i32(a,uint32(l1)+20)
Fn7626(m,l0,aE,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(l1)+20)
b6= *_i64(a,uint32(b)+16)
bW=Fn13312(m,bV,b6)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
J:x= *_i32(a,uint32(l1)+20)
y=0
z= *_i32(a,uint32(x)+20)
n= *_i32(a,uint32(b+12))
bY= *_i32(a,uint32(x)+8)
aU=bY&4
if aU!=0{goto K
}
if uint32(z)<=uint32(n){o=y
goto d
}
b1= *_i32(a,uint32(x)+16)
aj=n
ak=b1+n<<5+8
L:b2=int32(*_u8(a,uint32(ak)))
if b2!=0{E=aj
goto n
}
aW=aj+1
if z!=aW{aj=aW
ak=ak+32
goto L
}
o=y
d:al=o
M:if al!=0{aD=al
goto E
}
j:b3=Fn13312(m,am,aY)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
m.G0=b+32
return
r:base.Wasm_trap_unreachable()
for{}
a:return
s:a4= *_i32(a,uint32(l0))
F= *_i32(a,uint32(a4)+60)
if F==0{goto g
}
a5=Fn37997(m,p)
a=m.M
an=Fn13251(m,F,p,a5)
a=m.M
if an==0{goto N
}
ap=an
O:e= *_i32(a,uint32(ap))
a8= *_i32(a,uint32(e))
*_i32(a,uint32(l1))=a8
a9= *_i32(a,uint32(e)+28)
*_i32(a,uint32(l1)+28)=a9
ba=int32(*_u8(a,uint32(e)+4))
if ba!=0{goto P
}
Q:aq= *_i32(a,uint32(e)+40)
if aq!=0{goto R
}
S:ar= *_i32(a,uint32(e)+36)
if ar!=0{goto T
}
U:bg= *_i32(a,uint32(e)+48)
*_i32(a,uint32(l1)+48)=bg
g:bl= *_i32(a,uint32(l1)+44)
Fn11415(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(l1)+44)=0
goto t
o:as= *_i32(a,uint32(l1)+44)
bh=Fn37990(m,as,9151398)
a=m.M
if bh==0{goto V
}
*_i32(a,uint32(b))=as
Fn13870(m,1,9567978,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto g
N:a6=Fn37997(m,p)
a=m.M
G=Fn37984(m,p,58,a6+1)
a=m.M
if G==0{goto o
}
a7=Fn37997(m,G)
a=m.M
ao=Fn13251(m,F,G,a7)
a=m.M
if ao==0{goto o
}
ap=ao
goto O
P:bb=1
*_u8(a,uint32(l1)+4)=uint8(bb)
goto Q
R:bc=Fn11471(m,aq)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l1)+40)=bc
goto S
T:be=Fn11471(m,ar)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l1)+36)=be
goto U
V:bi=Fn7528(m,147)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l1)+28)=bi
goto g
v:bq= *_i32(a,uint32(B))
Fn7623(m,l0,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto w
x:Fn7625(m,l0,aw)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto y
h: *_i32(a,uint32(H))=N
goto k
p:N=r
goto h
A:bw= *_i32(a,uint32(q)+16)
K=0
L=bw+8
W:bx=int32(*_u8(a,uint32(L)))
if bx!=0{N=K
goto h
}
ay=K+1
if r!=ay{K=ay
L=L+32
goto W
}
goto p
X:bu= *_i32(a,uint32(q)+16)
I=0
J=bu+8
Y:bv=int32(*_u8(a,uint32(J)))
if bv!=0{N=I
goto h
}
ax=I+1
if r!=ax{I=ax
J=J+16
goto Y
}
goto p
z:if r!=0{goto X
}
*_i32(a,uint32(H))=0
goto k
l:if uint32(u)<=uint32(C){g=t
goto b
}
aC= *_i32(a,uint32(s)+16)
if az!=0{goto Z
}
g=aC+C<<5
goto b
B:if uint32(u)<=uint32(f){g=t
goto b
}
bz= *_i32(a,uint32(s)+16)
O=f
P=bz+f<<4+8
aa:bA=int32(*_u8(a,uint32(P)))
if bA!=0{C=O
goto l
}
aA=O+1
if u!=aA{O=aA
P=P+16
goto aa
}
g=t
goto b
Z:S=aC+C<<4
goto D
m:if uint32(w)<=uint32(D){i=aJ
goto c
}
if aG!=0{goto ab
}
bI= *_i32(a,uint32(v)+16)
aK=bI+D<<5
aL= *_i32(a,uint32(aK)+24)
if aL!=0{goto ac
}
b5= *_i64(a,uint32(aK)+16)
*_i64(a,uint32(aF))=b5
ad:i=2
goto c
F:T=3
if uint32(w)<=uint32(h){i=T
goto c
}
bE= *_i32(a,uint32(v)+16)
U=h
V=bE+h<<4+8
ae:bF=int32(*_u8(a,uint32(V)))
if bF!=0{D=U
aJ=T
goto m
}
aH=U+1
if w!=aH{U=aH
V=V+16
goto ae
}
i=T
goto c
ab: *_i64(a,uint32(aF))=base.I64_extend_i32_u(D)
goto ad
ac: *_i32(a,uint32(b+8))=aL
aM=1
goto H
I:Fn7622(m,l0,aE)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
j= *_i32(a,uint32(l1)+20)
aN=b+12
c= *_i32(a,uint32(j)+20)
k= *_i32(a,uint32(aN))
bK= *_i32(a,uint32(j)+8)
aO=bK&4
if aO!=0{goto af
}
if uint32(c)<=uint32(k){goto e
}
bN= *_i32(a,uint32(j)+16)
ab=k
ac=bN+k<<5+8
ag:bO=int32(*_u8(a,uint32(ac)))
if bO!=0{d=ab
goto q
}
aQ=ab+1
if c!=aQ{ab=aQ
ac=ac+32
goto ag
}
e:goto J
q:if uint32(c)<=uint32(d){goto e
}
aR=c-1
if aO!=0{goto ah
}
if d==aR{l=c
goto f
}
bQ= *_i32(a,uint32(j)+16)
af=bQ+d<<5+40
ag=d+1
ai:bS=int32(*_u8(a,uint32(af)))
if bS==0{goto aj
}
l=ag
f: *_i32(a,uint32(aN))=l
goto e
af:if uint32(c)<=uint32(k){goto e
}
bL= *_i32(a,uint32(j)+16)
Z=k
aa=bL+k<<4+8
ak:bM=int32(*_u8(a,uint32(aa)))
if bM!=0{d=Z
goto q
}
aP=Z+1
if c!=aP{Z=aP
aa=aa+16
goto ak
}
goto e
al:ad=bP+d<<4+24
ae=d+1
am:bR=int32(*_u8(a,uint32(ad)))
if bR==0{goto an
}
l=ae
goto f
ah:if d==aR{l=c
goto f
}
bP= *_i32(a,uint32(j)+16)
goto al
an:aS=ae+1
if aS!=c{ad=ad+16
ae=aS
goto am
}
l=c
goto f
aj:aT=ag+1
if aT!=c{af=af+32
ag=aT
goto ai
}
l=c
goto f
n:if uint32(z)<=uint32(E){o=y
goto d
}
aX= *_i32(a,uint32(x)+16)
if aU!=0{goto ao
}
o=aX+E<<5
goto d
K:if uint32(z)<=uint32(n){o=y
goto d
}
bZ= *_i32(a,uint32(x)+16)
ah=n
ai=bZ+n<<4+8
ap:b0=int32(*_u8(a,uint32(ai)))
if b0!=0{E=ah
goto n
}
aV=ah+1
if z!=aV{ah=aV
ai=ai+16
goto ap
}
o=y
goto d
ao:al=aX+E<<4
goto M
}
func Fn7625(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,O,P,b,Q,R,r,s,S,t,c,k,u,T,U,v int32
var V,w,W,x,y,f,X,z,l,n,Y,Z,aa,ab,ac,ad int32
var ae,g,o,d,A,p,h,af,B,C,D,e,E,ag,F,G int32
var ah,H,I,q,J,ai,aj,K,i,ak,al,am,L int32
var j,an,ao int64
N=m.G0
O=m.G4
if N-O<65536{goto j
}
P=m.G0
b=P-32
m.G0=b
Q= *_i32(a,uint32(l1))
switch Q-1{case 0,1:goto c
case 2:goto k
case 3:goto l
default:}
a:m.G0=b+32
return
j:base.Wasm_trap_unreachable()
for{}
c:q= *_i32(a,uint32(l1)+12)
J= *_i32(a,uint32(q)+20)
if J==0{goto a
}
ai= *_i32(a,uint32(q)+8)
aj= *_i32(a,uint32(q)+16)
K=J
i=aj
m:ak=int32(*_u8(a,uint32(i+8)))
if ak!=0{goto n
}
e:L=K-1
if L!=0{K=L
i=i+(32-ai<<2&16)
goto m
}
goto a
k:g= *_i32(a,uint32(l1)+8)
if g==1{goto c
}
o= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(o)+20)
if d==0{goto f
}
A= *_i32(a,uint32(o)+8)
p=32-A<<2&16
h= *_i32(a,uint32(o)+16)
if d&1!=0{goto o
}
C=h
D=d
p:if d==1{goto f
}
e=C
E=D
q:ag=int32(*_u8(a,uint32(e+8)))
if ag!=0{goto r
}
s:G=e+(0-A<<2&16)
ah=int32(*_u8(a,uint32(G+40)))
if ah!=0{goto t
}
u:I=E-2
if I!=0{e=e+p+p
E=I
goto q
}
f: *_i32(a,uint32(l1)+8)=1
*_i64(a,uint32(l1))=4294967298
goto c
l:R= *_i32(a,uint32(l0))
r= *_i32(a,uint32(R)+76)
if r==0{goto g
}
s= *_i32(a,uint32(l1)+12)
S=Fn37997(m,s)
a=m.M
t=Fn13251(m,r,s,S)
a=m.M
if t==0{goto g
}
c=l0+296
k= *_i32(a,uint32(t))
j=base.I64_extend_i32_u(k)
u=0
T=int32(*_u8(a,uint32(c)+8))
if T&4!=0{goto v
}
w= *_i32(a,uint32(c)+16)
W= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(w+(W|base.I32_wrap_i64(j))<<2))
if x== -1{l=u
goto d
}
y=x
w:f=y+w
ao= *_i64(a,uint32(f)+16)
if ao!=j{goto h
}
X= *_i32(a,uint32(f)+24)
if X!=0{goto h
}
n=f
i:if n!=0{goto x
}
y:Fn7623(m,l0,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l1)+12)
Fn11415(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(l1)+12)=k
*_i32(a,uint32(l1))=5
goto a
g:ad= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b))=ad
Fn13870(m,1,9568111,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
d:n=l
goto i
v:an=int64(*_u32(a,uint32(c)+20))
if uint64(j)<uint64(an){goto z
}
A:n=0
goto i
z:U= *_i32(a,uint32(c)+16)
v=U+base.I32_wrap_i64(j)<<4
V=int32(*_u8(a,uint32(v)+8))
if V!=0{l=v
goto d
}
goto A
B:l=u
goto d
h:z= *_i32(a,uint32(f)+12)
if z!= -1{y=z
goto w
}
goto B
x:Y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+16)=Y
Fn13870(m,1,9568046,b+16)
a=m.M
Z=m.ExcPending
if Z==0{goto y
}
b:return
o:af=int32(*_u8(a,uint32(h)+8))
if af!=0{goto C
}
D:C=h+p
D=d-1
goto p
C:B= *_i32(a,uint32(h))
*_i32(a,uint32(B)+8)=g
*_i32(a,uint32(B)+4)=0
goto D
r:F= *_i32(a,uint32(e))
*_i32(a,uint32(F)+8)=g
*_i32(a,uint32(F)+4)=0
goto s
t:H= *_i32(a,uint32(G+32))
*_i32(a,uint32(H)+8)=g
*_i32(a,uint32(H)+4)=0
goto u
n:al= *_i32(a,uint32(i))
Fn7625(m,l0,al)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto e
goto e
}
func Fn10823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Z,aa,ab,h,B,C,D,s,E,t,d,o,F,f,i,u int32
var ac,ad,G,v,H,ae,I,J,af,K,L,ag,ah,ai,e,N int32
var w,O,aj,P,ak,Q,al,b,c,p,g,j,k,am,an,ao int32
var x,R,S,T,l,ap,aq,ar,U,y,V,W,q,r,z,A int32
var X,Y,n int32
var as,at,au,av int64
Z=m.G0
aa=m.G4
if Z-aa<65536{goto g
}
ab=m.G0
h=ab-16
m.G0=h
if l1==0{goto h
}
B= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(l0))
D=C+1
s=D+int32(uint32(l2+9)>>3)
*_i32(a,uint32(h)+12)=s
if l2!=0{goto i
}
j:n=0
b:m.G0=h+16
return n
g:base.Wasm_trap_unreachable()
for{}
h:n=1
goto b
i:E=4
t=D
d=l1
o=l3
F=s
f=0
i=s
u=E
k:ac=int32(*_u8(a,uint32(t)))
if u&ac!=0{goto l
}
G=i-C
if uint32(B)<=uint32(G){goto m
}
K=12
L=o+96
ag= *_i32(a,uint32(L))
ah= *_i32(a,uint32(ag*K)+uint32(_consts[40]))
m.T0[ah].(func(*base.Module,int32,int32,int32,int32))(m,d,o,B-G,h+K)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
e= *_i32(a,uint32(h)+12)
if e==0{goto n
}
ak=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if ak!=1{goto o
}
Q=1
al= *_i32(a,uint32(L))
switch al{case 0,246:c=e
p=Q
g=116
j=e
goto f
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8:goto w
case 9:goto x
case 10,14:goto y
case 11:goto z
case 12:goto A
case 13:goto B
case 15,253,254:goto C
case 16:goto D
default:case 242,249,250,251,252:goto E
case 247:goto F
case 248:goto G
case 255:goto H
}
b=129
a:c=e
p=Q
g=b
j=e
f:if p&1==0{l=j
goto d
}
k= *(*int32)(unsafe.Add(a,_consts[42]))
if k==0{l=j
goto d
}
am=int32(*_u8(a,uint32(d+8)))
if am==6{goto I
}
x=c
R=c-i
J:S= *_i32(a,uint32(k))
if S!=g{goto K
}
L:at= *_i64(a,uint32(k)+1304)
*_i64(a,uint32(k)+1304)=at+base.I64_extend_i32_u(R)
l=x
d:if(base.B2i32(l5==0)|(p^-1))&1!=0{goto M
}
ap=int32(*_u8(a,uint32(d+8)))
if ap==6{goto N
}
U=c-i
y=c
O:V= *_i32(a,uint32(l5))
if V!=g{goto P
}
Q:av= *_i64(a,uint32(l5)+1304)
*_i64(a,uint32(l5)+1304)=av+base.I64_extend_i32_u(U)
q=c
r=y
e:z=1
A=u<<(uint(z)%32)&254
if uint32(A)<=uint32(z){goto R
}
X=A
S:Y=d+16
if uint32(Y)<uint32(l1+l2<<(uint(E)%32)){t=t+base.B2i32(A==0)
d=Y
o=o+112
F=q
f=f+1
i=r
u=X
goto k
}
goto j
l: *_i32(a,uint32(d+8))=1
ad=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
c=F
p=ad
g=109
j=i
goto f
m:if f!=0{goto T
}
U:J=0
Fn10898(m,J,2,9015818,J)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
n=1
goto b
T:v=l1
H=f
V:Fn13803(m,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
I=H-1
if I!=0{v=v+16
H=I
goto V
}
goto U
c:return 0
n:N=1
if f==0{n=N
goto b
}
w=l1
O=f
W:Fn13803(m,w)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
P=O-1
if P!=0{w=w+16
O=P
goto W
}
n=N
goto b
o:q=e
r=e
goto e
H:b=128
goto a
E:b=125
goto a
G:b=127
goto a
F:b=126
goto a
D:b=110
goto a
C:b=124
goto a
B:b=120
goto a
A:b=122
goto a
z:b=121
goto a
y:b=119
goto a
x:b=113
goto a
w:b=115
goto a
v:b=123
goto a
u:b=109
goto a
t:b=118
goto a
s:b=117
goto a
r:b=114
goto a
q:b=112
goto a
p:b=111
goto a
I:an= *_i32(a,uint32(d))
ao= *_i32(a,uint32(an)+16)
x=j
R=ao
goto J
K:T=k+g<<3
as= *_i64(a,uint32(T)+8)
*_i64(a,uint32(T)+8)=as+1
if S==162{l=x
goto d
}
goto L
M:q=c
r=l
goto e
N:aq= *_i32(a,uint32(d))
ar= *_i32(a,uint32(aq)+16)
U=ar
y=l
goto O
P:W=l5+8+g<<3
au= *_i64(a,uint32(W))
*_i64(a,uint32(W))=au+1
if V==162{q=c
r=y
goto e
}
goto Q
R:X=z
goto S
}
func Fn11207(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,af,ag,ah,b,e,z,ai,p,h,A,f,i,j,aj,c int32
var ak,B,C,al,am,D,E,an,F,q,ao,G,ap,aq,ar,as int32
var r,s,H,at,au,l,I,av,aw,ax,J,K,ay,az,L,aA int32
var N,aB,aC,aD,aE,O,aF,k,aG,P,aH,aI,aJ,aK,g,aL int32
var aM,Q,t,R,aN,aO,S,aP,T,U,u,V,aQ,aR,W,aS int32
var X,v,Y,Z,aT,aU,aV,aW,aa,aX,ab,aY,aZ,ac,w,a0 int32
var a1,n,a2,a3,o,x,a4,a5,ad,a6,a7,a8,d,y,a9 int32
_,_,_=ap,aH,aT
ae=m.G0
af=m.G4
if ae-af<65536{goto q
}
ag=m.G0
m.G0=ag-32
if l1&40==0{goto r
}
s:b=l0
e=l1
t:z= *_i32(a,uint32(b)+116)
if z!=0{goto u
}
p=0
v:h= *_i32(a,uint32(b)+100)
if h&32==0{goto w
}
x:f=1
g:i=1
j=int32(*_u16(a,uint32(b)+80))
switch int32(uint32(j)>>(uint(i)%32))&3{case 0:c=e
goto h
case 1:goto y
default:d=i
}
b:y=d
i:a9=m.G0
m.G0=a9+32
return y
q:base.Wasm_trap_unreachable()
for{}
r:ah=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if ah&4!=0{d=1
goto b
}
goto s
z:if f==0{goto j
}
if j&96!=64{goto j
}
am=j|16
*_u16(a,uint32(b)+80)=uint16(am)
y=0
goto i
u:ai= *_i32(a,uint32(z)+20)
p=ai
goto v
w:A=int32(uint32(e)>>2)&1
if e&8==0{f=A
goto g
}
if h&512==0{f=A
goto g
}
goto x
h:ak=(j+2)&6|j&65529
*_u16(a,uint32(b)+80)=uint16(ak)
if c&40!=8{goto d
}
if c&3==0{goto d
}
B= *_i32(a,uint32(b)+156)
if B==0{goto d
}
C=0
*_i32(a,uint32(b)+156)=C
al=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if al&4==C{b=B
e=c&-106|65
goto t
}
d=i
goto b
y:if e&32==0{d=i
goto b
}
aj= *_i32(a,uint32(b)+156)
if aj!=0{d=i
goto b
}
c=e|8
goto h
d:goto z
j:D=0
E= *_i32(a,uint32(b)+32)
if D<=h{goto A
}
F= *_i32(a,uint32(b))
if E==0{r=F
s=h
goto k
}
q=F
B:ao= *_i32(a,uint32(q))
if ao==0{r=q
s=h
goto k
}
G=0
ap=Fn11208(m,b,G,G,2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b)+100)
as= *_i32(a,uint32(b))
r=as
s=ar
k: *_i32(a,uint32(b)+100)=s&2147483647
H= *_i32(a,uint32(r)+12)
if H==0{goto C
}
at=m.T0[H].(func(*base.Module,int32)int32)(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l=at
l:if c&8!=0{goto e
}
I= *_i32(a,uint32(b)+104)
if I==0{goto e
}
Fn13501(m,I)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if c&64!=0{goto e
}
aw= *_i32(a,uint32(b)+104)
Fn13499(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+104)=0
e:J=1
if c&J==0{g=J
goto c
}
if f!=0{goto m
}
K=int32(*_u16(a,uint32(b)+80))
if K&96!=64{goto m
}
ay=K&65497
*_u16(a,uint32(b)+80)=uint16(ay)
az= *_i32(a,uint32(b)+108)
L=Fn37923(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if L!=0{goto D
}
N=l
E:y=N
goto i
A:if E==0{l=D
goto l
}
an= *_i32(a,uint32(b))
q=an
goto B
a:return 0
C:l=0
goto l
c:if c&2==0{goto n
}
aL= *_i32(a,uint32(b)+164)
if aL!=0{goto F
}
G:Q= *_i32(a,uint32(b)+8)
if Q!=0{goto H
}
I:U= *_i32(a,uint32(b)+32)
if U!=0{goto J
}
K:v= *_i32(a,uint32(b)+56)
if v==0{goto f
}
Y= *_i32(a,uint32(v))
if Y==0{goto f
}
Z= *_i32(a,uint32(Y)+4)
if Z==0{goto f
}
aT=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,v,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+56)=0
f:aV=int32(*_u8(a,uint32(b)+72))
if aV!=0{goto L
}
M:aa= *_i32(a,uint32(b)+160)
if aa==0{goto o
}
Fn13518(m,aa)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ab= *_i32(a,uint32(b)+160)
aY=int32(*_u8(a,uint32(b)+80))
if aY&1!=0{goto N
}
Fn11415(m,ab)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
o:ac=int32(*_u16(a,uint32(b)+80))
w= *_i32(a,uint32(b)+128)
if w!=0{goto O
}
n=ac
P:if c&16==0{o=n
goto p
}
if n&1==0{o=n
goto p
}
Fn13319(m,28089568,8590,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=int32(*_u16(a,uint32(b)+80))
o=a3
p:x= *_i32(a,uint32(b)+112)
if x!=0{goto Q
}
ad=o
R:if ad&1!=0{goto S
}
Fn11415(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
n:if p==0{d=g
goto b
}
a7= *_i32(a,uint32(p)+24)
Fn13499(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
d=g
goto b
m:aB= *_i32(a,uint32(b)+164)
if aB!=0{goto T
}
U:aD= *_i32(a,uint32(b))
aE= *_i32(a,uint32(aD)+8)
O=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,b,base.B2i32(f==0))
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+4)=0
if O!=0{goto V
}
k=l
W:if f!=0{g=k
goto c
}
aG=int32(*_u16(a,uint32(b)+80))
if aG&96!=32{g=k
goto c
}
P= *_i32(a,uint32(b)+108)
if P==0{g=k
goto c
}
aH=Fn37923(m,P)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+108)=0
aJ=int32(*_u16(a,uint32(b)+80))
aK=aJ&65439
*_u16(a,uint32(b)+80)=uint16(aK)
g=k
goto c
D:N=L
goto E
T:Fn9027(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto U
V:k=O
goto W
F:Fn9027(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto G
H:t=Q
X:R= *_i32(a,uint32(t)+56)
if R!=0{goto Y
}
S=t
Z:Fn11134(m,S)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
T= *_i32(a,uint32(b)+8)
if T!=0{t=T
goto X
}
goto I
Y:Fn13501(m,R)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+8)
S=aO
goto Z
J:u=U
aa:V= *_i32(a,uint32(u)+56)
if V!=0{goto ab
}
W=u
ac:Fn11134(m,W)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
X= *_i32(a,uint32(b)+32)
if X!=0{u=X
goto aa
}
goto K
ab:Fn13501(m,V)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+32)
W=aR
goto ac
L:Fn13803(m,b- -64)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(b)+72)=0
goto M
N:Fn38023(m,ab)
a=m.M
goto o
O:if ac&1!=0{goto ad
}
Fn11415(m,w)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
ae: *_i32(a,uint32(b)+128)=0
a1=int32(*_u16(a,uint32(b)+80))
n=a1
goto P
ad:Fn38023(m,w)
a=m.M
goto ae
Q:if o&1!=0{goto af
}
Fn11415(m,x)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ag: *_i32(a,uint32(b)+112)=0
a5=int32(*_u16(a,uint32(b)+80))
ad=a5
goto R
af:Fn38023(m,x)
a=m.M
goto ag
S:Fn38023(m,b)
a=m.M
goto n
}
func Fn11689(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var V,q,W,r,aK,s,aL,aM,X,aN,t,Y,Z,aO,aa,h int32
var aP,aQ,aR,aS,ab,aT,aU,i,aV,aW,u,v,f,aX,aY,c int32
var aZ,ac,w,a0,x,a1,a2,ad,a3,ae,af,y,ag,a4,a5,ah int32
var ai,a6,aj,ak,z,a7,al,j,A,B,C,a8,D,am,an,a9 int32
var ba,ao,bb,ap,b,E,aq,ar,k,l,as,F,bc,at,bd,G int32
var be,bf,au,bg,av,aw,bh,bi,bj,H,ax,bk,I,bl,J,bm int32
var bn,ay,bo,az,aA,aB,bp,bq,br,bs,bt,K,aC,bu,L,bv int32
var d,g,bw,bx,by,e,n,o,aD,aE,p,bz,bA,bB,bC,aF int32
var bD,bE,bF,bG,aG,aH,N,bH,O,bI,P,bJ,bK,bL,Q,aI int32
var bM,bN,bO,R,bP,S,bQ,T,bR,bS,bT,U,aJ,bU,bV int32
_,_,_,_,_,_,_,_,_,_=aL,aQ,a1,a9,be,bm,bw,bA,bJ,bR
V=0
q= *_i32(a,uint32(l0))
if q==V{goto d
}
W= *_i32(a,uint32(q)+16)
r=W+2
aK= *_i32(a,uint32(l0)+4)
if uint32(r)<uint32(aK){t=r
Y=q
Z=W
goto e
}
s=r
f:aL=Fn13743(m,l0,s,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
X= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(X)+16)
t=s
Y=X
Z=aN
e:aO=31520
*_u16(a,uint32(Y+Z)+20)=uint16(aO)
aa= *_i32(a,uint32(l0))
*_i32(a,uint32(aa)+16)=t
h=t+1
aP= *_i32(a,uint32(l0)+4)
if uint32(aP)<=uint32(h){goto g
}
ab=aa
h:aT=10
*_u8(a,uint32(ab+h+19))=uint8(aT)
aU= *_i32(a,uint32(l0))
*_i32(a,uint32(aU)+16)=h
i=l2+1
Fn11679(m,l0,i)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l1)+8)
if aW!=0{goto i
}
j:N= *_i32(a,uint32(l0))
if N==0{goto k
}
bH= *_i32(a,uint32(N)+16)
O=bH+1
bI= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(bI){Q=O
aI=N
goto l
}
P=O
m:bJ=Fn13743(m,l0,P,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l0))
Q=P
aI=bL
l:bM=10
*_u8(a,uint32(Q+aI+19))=uint8(bM)
bN= *_i32(a,uint32(l0))
*_i32(a,uint32(bN)+16)=Q
Fn11679(m,l0,l2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
R= *_i32(a,uint32(l0))
if R==0{goto n
}
bP= *_i32(a,uint32(R)+16)
S=bP+1
bQ= *_i32(a,uint32(l0)+4)
if uint32(S)<uint32(bQ){U=S
aJ=R
goto o
}
T=S
p:bR=Fn13743(m,l0,T,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0))
U=T
aJ=bT
o:bU=125
*_u8(a,uint32(U+aJ+19))=uint8(bU)
bV= *_i32(a,uint32(l0))
*_i32(a,uint32(bV)+16)=U
return
d:s=2
goto f
a:return
g:aQ=Fn13743(m,l0,h,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0))
ab=aS
goto h
i:u=l1+12
v=V
q:f= *_i32(a,uint32(u))
aX= *_i32(a,uint32(f)+12)
Fn11676(m,l0,aX,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c= *_i32(a,uint32(l0))
aZ=int32(*_u8(a,uint32(f)+12))
if aZ&32!=0{goto r
}
aj= *_i32(a,uint32(f)+20)
ak=aj+20
z= *_i32(a,uint32(aj)+16)
if c==0{goto s
}
a7= *_i32(a,uint32(c)+16)
al=c
j=z
A=a7
B=ak
t:C=j+A
a8= *_i32(a,uint32(l0)+4)
if uint32(C)<uint32(a8){ap=al
b=C
E=j
aq=A
ar=B
goto u
}
D=C
am=j
an=B
v:a9=Fn13743(m,l0,D,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ao= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(ao)+16)
ap=ao
b=D
E=am
aq=bb
ar=an
u:if E!=0{goto w
}
x:k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+16)=b
l= *_i32(a,uint32(f)+32)
if l==0{goto y
}
at= *_i32(a,uint32(l0)+4)
bd=int32(*_u16(a,uint32(l)))
if bd==287{goto z
}
J=b+3
if uint32(at)<=uint32(J){goto A
}
az=k
aA=b
B:aB=aA+az
bp=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
*_u8(a,uint32(aB)+22)=uint8(bp)
bq=int32(*(*uint16)(unsafe.Add(a,_consts[45])))
*_u16(a,uint32(aB)+20)=uint16(bq)
br= *_i32(a,uint32(l0))
*_i32(a,uint32(br)+16)=J
Fn11678(m,l0,l,l2+2)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn11679(m,l0,i)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
K= *_i32(a,uint32(l0))
if K==0{goto C
}
aC=125
bu= *_i32(a,uint32(K)+16)
L=bu+1
bv= *_i32(a,uint32(l0)+4)
if uint32(L)<uint32(bv){e=L
n=aC
o=K
goto c
}
d=L
g=aC
b:bw=Fn13743(m,l0,d,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l0))
e=d
n=g
o=by
c: *_u8(a,uint32(e+o+19))=uint8(n)
aD= *_i32(a,uint32(l0))
*_i32(a,uint32(aD)+16)=e
aE= *_i32(a,uint32(l1)+8)
if uint32(v)<uint32(aE-1){goto D
}
aG=aE
E:aH=v+1
if uint32(aH)<uint32(aG){u=u+4
v=aH
goto q
}
goto j
r:if c==0{goto F
}
ac= *_i32(a,uint32(c)+16)
w=ac+6
a0= *_i32(a,uint32(l0)+4)
if uint32(w)<uint32(a0){ae=c
af=ac
y=w
goto G
}
x=w
H:a1=Fn13743(m,l0,x,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ad= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(ad)+16)
ae=ad
af=a3
y=x
G:ag=ae+af
a4=int32(*(*uint16)(unsafe.Add(a,_consts[46])))
*_u16(a,uint32(ag)+24)=uint16(a4)
a5= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(ag)+20)=a5
ah= *_i32(a,uint32(l0))
*_i32(a,uint32(ah)+16)=y
ai= *_i32(a,uint32(f)+20)
a6= *_i32(a,uint32(ai)+16)
al=ah
j=a6
A=y
B=ai+20
goto t
F:x=6
goto H
s:D=z
am=z
an=ak
goto v
w:base.MemoryCopy(m,ap+aq+20,ar,E)
goto x
y:as=59
F=b+1
bc= *_i32(a,uint32(l0)+4)
if uint32(bc)<=uint32(F){d=F
g=as
goto b
}
e=F
n=as
o=k
goto c
z:G=b+4
if uint32(at)<=uint32(G){goto I
}
av=k
aw=b
J: *_i32(a,uint32(aw+av)+20)=540949792
bh= *_i32(a,uint32(l0))
*_i32(a,uint32(bh)+16)=G
bi= *_i32(a,uint32(l)+8)
Fn11674(m,l0,bi,0,i)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
H= *_i32(a,uint32(l0))
if H==0{goto K
}
ax=59
bk= *_i32(a,uint32(H)+16)
I=bk+1
bl= *_i32(a,uint32(l0)+4)
if uint32(bl)<=uint32(I){d=I
g=ax
goto b
}
e=I
n=ax
o=H
goto c
I:be=Fn13743(m,l0,G,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
au= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(au)+16)
av=au
aw=bg
goto J
K:d=1
g=59
goto b
A:bm=Fn13743(m,l0,J,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ay= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(ay)+16)
az=ay
aA=bo
goto B
C:d=1
g=125
goto b
D:p=e+1
bz= *_i32(a,uint32(l0)+4)
if uint32(bz)<=uint32(p){goto L
}
aF=aD
M:bD=10
*_u8(a,uint32(p+aF+19))=uint8(bD)
bE= *_i32(a,uint32(l0))
*_i32(a,uint32(bE)+16)=p
Fn11679(m,l0,i)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l1)+8)
aG=bG
goto E
L:bA=Fn13743(m,l0,p,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(l0))
aF=bC
goto M
k:P=1
goto m
n:T=1
goto p
}
func Fn12064(m*base.Module,l0 int32){a:=m.M
var c,ad,u,j,ae,af,e,ag,v,ah,ai,aj,w,x,y,o int32
var ak,p,al,am,b,z,an,ao,ap,f,aq,A,B,C,ar,q int32
var D,as,k,at,E,au,av,aw,g,ax,F,G,H,ay,r,I int32
var az,l,aA,J,aB,aC,aD,h,aE,K,L,N,aF,s,O,aG int32
var n,aH,P,Q,t,aI,aJ,R,aK,S,aL,aM,aN,aO,aP,aQ int32
var aR,T,aS,U,V,i,aT,W,aU,X,aV,aW,Y,aX,aY,d int32
var Z,aZ,aa,ab,a0,a1,a2,ac,a3,a4,a5,a6 int32
var a7,a8,a9,ba int64
_,_,_=aY,a0,a4
c= *_i32(a,uint32(l0))
ad=int32(*_u8(a,uint32(c)+24))
u=ad+52
j=u&255
ae= *(*int32)(unsafe.Add(a,_consts[48]))
af= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(ae+af<<2))
ag= *_i32(a,uint32(e)+44)
v=j+ag+3
ah= *_i32(a,uint32(c)+12)
ai=int32(*_u8(a,uint32(e)))
if ai!=1{goto j
}
y=v
k:o=y<<4
ak= *(*int32)(unsafe.Add(a,_consts[49]))
p= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(ak-p)<uint32(o){goto l
}
*(*int32)(unsafe.Add(a,_consts[50]))=p+o
b=p
z=0
m: *_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+28)=j
*_i32(a,uint32(b)+24)=z
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=e
switch u&255-1{case 0:goto b
case 1:goto c
case 2:goto n
default:}
o:Q=l0+ah
*(*int32)(unsafe.Add(a,_consts[51]))=b
t= *_i32(a,uint32(e)+36)
if t&1!=0{goto p
}
R=t
q:aK=int32(*_u8(a,uint32(e)))
if aK==1{goto r
}
S=28094504
s:aL= *_i32(a,uint32(S))
Fn13607(m,b,R+aL<<2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(e)+56)
m.T0[aN].(func(*base.Module,int32,int32))(m,b,Q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[52]))
if aP==b{goto t
}
u: *(*int32)(unsafe.Add(a,_consts[51]))=l0
aR= *(*int32)(unsafe.Add(a,_consts[1]))
if aR==0{goto d
}
T= *_i32(a,uint32(l0))
aS=int32(*_u8(a,uint32(T)+24))
if aS==149{goto d
}
*(*int32)(unsafe.Add(a,_consts[53]))=T
*_i32(a,uint32(l0))=28089832
d:U= *_i32(a,uint32(b)+28)
if U!=0{goto v
}
w:aX=int32(*_u8(a,uint32(b)+26))
if aX&4!=0{goto x
}
*(*int32)(unsafe.Add(a,_consts[50]))=b
return
j:aj= *_i32(a,uint32(e)+60)
w= *_i32(a,uint32(e)+20)
if uint32(w)<uint32(j){goto y
}
x=j
z:y=aj+v-x
goto k
y:x=w
goto z
l:al=Fn12045(m,o)
a=m.M
am=m.ExcPending
if am==0{b=al
z=262144
goto m
}
a:return
b:aB=int32(*_u8(a,uint32(c)+25))
if aB&1!=0{goto A
}
aD= *_i32(a,uint32(c)+4)
h=l0+aD
B:aE=int32(*_u8(a,uint32(h)+8))
if aE==0{goto C
}
K= *_i32(a,uint32(h)+8)
if K&65280==0{n=h
goto e
}
if K&255==10{goto D
}
s=h
E:O= *_i32(a,uint32(s))
aG= *_i32(a,uint32(O))
*_i32(a,uint32(O))=aG+1
n=s
e:aH= *_i32(a,uint32(n)+8)
a9= *_i64(a,uint32(n))
*_i64(a,uint32(b)+48)=a9
P=aH
F: *_i32(a,uint32(b)+56)=P
goto o
c:au=int32(*_u8(a,uint32(c)+26))
if au&1!=0{goto G
}
aw= *_i32(a,uint32(c)+8)
g=l0+aw
H:ax=int32(*_u8(a,uint32(g)+8))
if ax==0{goto I
}
F= *_i32(a,uint32(g)+8)
if F&65280==0{l=g
goto f
}
if F&255==10{goto J
}
r=g
K:I= *_i32(a,uint32(r))
az= *_i32(a,uint32(I))
*_i32(a,uint32(I))=az+1
l=r
f:aA= *_i32(a,uint32(l)+8)
a8= *_i64(a,uint32(l))
*_i64(a,uint32(b)+64)=a8
J=aA
L: *_i32(a,uint32(b)+72)=J
goto b
n:an=int32(*_u8(a,uint32(c)+53))
if an&1!=0{goto M
}
ap= *_i32(a,uint32(c)+32)
f=l0+ap
N:aq=int32(*_u8(a,uint32(f)+8))
if aq==0{goto O
}
A= *_i32(a,uint32(f)+8)
if A&65280==0{k=f
goto g
}
if A&255==10{goto P
}
q=f
Q:D= *_i32(a,uint32(q))
as= *_i32(a,uint32(D))
*_i32(a,uint32(D))=as+1
k=q
g:at= *_i32(a,uint32(k)+8)
a7= *_i64(a,uint32(k))
*_i64(a,uint32(b)+80)=a7
E=at
R: *_i32(a,uint32(b)+88)=E
goto c
M:ao= *_i32(a,uint32(c)+32)
f=ao
goto N
O:E=1
goto R
P:B= *_i32(a,uint32(f))
C=B+8
ar=int32(*_u8(a,uint32(B)+17))
if ar==0{k=C
goto g
}
q=C
goto Q
G:av= *_i32(a,uint32(c)+8)
g=av
goto H
I:J=1
goto L
J:G= *_i32(a,uint32(g))
H=G+8
ay=int32(*_u8(a,uint32(G)+17))
if ay==0{l=H
goto f
}
r=H
goto K
A:aC= *_i32(a,uint32(c)+4)
h=aC
goto B
C:P=1
goto F
D:L= *_i32(a,uint32(h))
N=L+8
aF=int32(*_u8(a,uint32(L)+17))
if aF==0{n=N
goto e
}
s=N
goto E
p:aI= *(*int32)(unsafe.Add(a,_consts[54]))
aJ= *_i32(a,uint32(aI+t))
R=aJ
goto q
r:S=28094508
goto s
t:Fn13609(m,b,Q)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto u
v:V=U
i=b+48
S:aT=int32(*_u8(a,uint32(i+9)))
if aT==0{goto h
}
W= *_i32(a,uint32(i))
aU= *_i32(a,uint32(W))
X=aU-1
*_i32(a,uint32(W))=X
if X!=0{goto h
}
aV= *_i32(a,uint32(i))
Fn13802(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
h:Y=V-1
if Y!=0{V=Y
i=i+16
goto S
}
goto w
x:aY=28089384
d= *(*int32)(unsafe.Add(a,_consts[55]))
Z= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[55]))=Z
ba= *_i64(a,uint32(Z))
*(*int64)(unsafe.Add(a,_consts[50]))=ba
aZ= *_i32(a,uint32(d)+4)
aa=aZ-d
if aa==16384{goto T
}
ac= *(*int32)(unsafe.Add(a,_consts[56]))
if 31<uint32(ac){goto i
}
a3= *(*int32)(unsafe.Add(a,_consts[57]))
if aa!=a3{goto i
}
a4=28090640
a5= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(d)+8)=a5
*(*int32)(unsafe.Add(a,_consts[56]))=ac+1
*(*int32)(unsafe.Add(a,_consts[58]))=d
return
T:ab= *(*int32)(unsafe.Add(a,_consts[59]))
if uint32(ab)<=31{goto U
}
Fn11415(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
return
U:a0=28090648
a1= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(d)+8)=a1
*(*int32)(unsafe.Add(a,_consts[59]))=ab+1
*(*int32)(unsafe.Add(a,_consts[60]))=d
return
i:Fn11415(m,d)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
return
}
func Fn12309(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var av,aw,ax,f,ay,az,v,Q,R,aA,n,S,T,U,aB,V int32
var b,c,W,aC,aD,o,aE,p,aF,aG,h,aH,w,aI,aJ,d int32
var x,aK,aL,aM,aN,i,X,aO,Y,aP,y,z,aQ,Z,A,aa int32
var q,r,ab,aR,aS,ac,B,ad,C,s,ae,aT,aU,aV,aW,aX int32
var aY,D,aZ,a0,E,af,a1,F,a2,ag,a3,a4,a5,G,ah,H int32
var a6,a7,a8,g,a9,ba,I,bb,bc,bd,be,bf,ai,bg,J,bh int32
var l,bi,t,bj,K,bk,bl,L,aj,bm,j,bn,bo,bp,bq,br int32
var bs,bt,bu,e,bv,ak,al,am,bw,N,an,bx,u,by,ao,bz int32
var bA,O,bB,ap,bC,aq,bD,bE,k,bF,ar,bG,bH,bI,bJ,P int32
var bK,as,bL,at,bM,bN,bO int32
var au,bP,bQ,bR int64
_,_=aM,aW
av=m.G0
aw=m.G4
if av-aw<65536{goto p
}
ax=m.G0
f=ax-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
ay= *_i32(a,uint32(l1)+32)
az= *_i32(a,uint32(l1)+4)
v=l0+az
Q=int32(*_u8(a,uint32(v)+8))
if Q==12{goto q
}
n=v
S=Q
r:T=S&255
if T!=8{goto s
}
V=n
t:b=l0+ay
c= *_i32(a,uint32(V))
W= *_i32(a,uint32(c)+16)
aC= *_i32(a,uint32(l0)+40)
aD= *_i32(a,uint32(l1)+16)
o=aC+aD
aE= *_i32(a,uint32(o))
if W!=aE{j=c
goto c
}
p= *_i32(a,uint32(o)+4)
if 16<=p{goto u
}
if p<0{goto v
}
if p&4==0{j=c
goto c
}
F= *_i32(a,uint32(o)+8)
a2= *_i32(a,uint32(F)+28)
if a2&33554431!=0{goto w
}
ag=0
x:a3= *_i32(a,uint32(F))
G=ag
ah=a3
y:H=c+ah
a6=int32(*_u8(a,uint32(H)+8))
if a6==0{j=c
goto c
}
if G==0{g=H
goto g
}
a7=Fn12308(m,G,H,b,f+12,0,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
e=a7
e:bv=int32(*_u8(a,uint32(l1)+27))
if bv==0{goto h
}
if e==0{goto h
}
ak= *_i32(a,uint32(e)+8)
if ak&65280==0{u=e
goto i
}
if ak&255==10{goto z
}
N=e
A:an= *_i32(a,uint32(N))
bx= *_i32(a,uint32(an))
*_i32(a,uint32(an))=bx+1
u=N
i:bR= *_i64(a,uint32(u))
by= *_i32(a,uint32(l1)+12)
ao=l0+by
bz= *_i32(a,uint32(u)+8)
*_i32(a,uint32(ao)+8)=bz
*_i64(a,uint32(ao))=bR
h:bA= *_i32(a,uint32(l1)+32)
O=l0+bA
bB=int32(*_u8(a,uint32(O)+9))
if bB==0{goto b
}
ap= *_i32(a,uint32(O))
bC= *_i32(a,uint32(ap))
aq=bC-1
*_i32(a,uint32(ap))=aq
if aq!=0{goto b
}
bD= *_i32(a,uint32(O))
Fn13802(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
b:k= *_i32(a,uint32(f)+12)
if k==0{goto d
}
bF= *_i32(a,uint32(k))
ar=bF-1
*_i32(a,uint32(k))=ar
if ar==0{goto B
}
bH= *_i32(a,uint32(k)+4)
if bH&-1008!=0{goto d
}
Fn13207(m,k)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d:bJ= *_i32(a,uint32(l1)+4)
P=l0+bJ
bK=int32(*_u8(a,uint32(P)+9))
if bK==0{goto j
}
as= *_i32(a,uint32(P))
bL= *_i32(a,uint32(as))
at=bL-1
*_i32(a,uint32(as))=at
if at!=0{goto j
}
bM= *_i32(a,uint32(P))
Fn13802(m,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
j:bO= *_i32(a,uint32(l0))
m.G0=f+16
return bO+56
p:base.Wasm_trap_unreachable()
for{}
c:bn= *_i32(a,uint32(l1)+8)
bo= *_i32(a,uint32(bn))
bp= *_i32(a,uint32(l0)+40)
bq= *_i32(a,uint32(l1)+16)
br= *_i32(a,uint32(j)+20)
bs= *_i32(a,uint32(br)+24)
bt=m.T0[bs].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,bo,b,bp+bq)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
e=bt
goto e
g:a9=int32(*_u8(a,uint32(g)+9))
if a9==0{l=g
goto k
}
ba=int32(*_u8(a,uint32(g)+8))
if ba==10{goto C
}
J=g
D:bh= *_i32(a,uint32(J))
*_i32(a,uint32(f)+12)=bh
l=J
k:bQ= *_i64(a,uint32(b))
bi= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l)+8)=bi
*_i64(a,uint32(l))=bQ
t=l
E:bj=int32(*_u8(a,uint32(l1)+27))
if bj==0{goto b
}
K= *_i32(a,uint32(t))
bk= *_i32(a,uint32(t)+4)
bl= *_i32(a,uint32(l1)+12)
L=l0+bl
aj= *_i32(a,uint32(t)+8)
*_i32(a,uint32(L)+8)=aj
*_i32(a,uint32(L)+4)=bk
*_i32(a,uint32(L))=K
if aj&65280==0{goto b
}
bm= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bm+1
goto b
l:a4= *_i32(a,uint32(l1)+8)
Fn12307(m,n,a4,l1,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
e=28089048
goto e
q:R= *_i32(a,uint32(v))
aA=int32(*_u8(a,uint32(R)+8))
n=R
S=aA
goto r
s:if T!=10{goto l
}
U= *_i32(a,uint32(n))
aB=int32(*_u8(a,uint32(U)+16))
if aB!=8{goto l
}
V=U+8
goto t
u:aF= *_i32(a,uint32(o)+8)
G=aF
ah=p
goto y
v:aG= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(aG))
aH= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aH){goto F
}
d=c
x=W
G:aK= *_i32(a,uint32(x)+244)
if aK!=0{goto m
}
aL=int32(*_u8(a,uint32(x)+17))
if aL&128==0{goto m
}
aM=Fn13538(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
m:i= *_i32(a,uint32(d)+24)
if i!=0{goto H
}
I:ae= *_i32(a,uint32(d)+16)
aT= *_i32(a,uint32(ae)+244)
if aT!=0{j=d
goto c
}
aU=int32(*_u8(a,uint32(ae)+17))
if aU&128==0{j=d
goto c
}
aV= *_i32(a,uint32(d)+24)
aW=Fn13285(m,aV,h,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(l1)+27))
if aY==0{goto b
}
D= *_i32(a,uint32(b))
aZ= *_i32(a,uint32(b)+4)
a0= *_i32(a,uint32(l1)+12)
E=l0+a0
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(E)+8)=af
*_i32(a,uint32(E)+4)=aZ
*_i32(a,uint32(E))=D
if af&65280==0{goto b
}
a1= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a1+1
goto b
F:w=Fn13494(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if w==0{e=28089048
goto e
}
aJ= *_i32(a,uint32(w)+16)
d=w
x=aJ
goto G
a:return 0
H:X= *_i32(a,uint32(i))
if 2<=uint32(X){goto J
}
y=i
K:z= *_i32(a,uint32(y)+16)
aQ= *_i32(a,uint32(y)+12)
au= *_i64(a,uint32(h)+8)
Z= *_i32(a,uint32(z+(aQ|base.I32_wrap_i64(au))<<2))
if Z== -1{goto L
}
A=Z+z
aa= *_i32(a,uint32(A)+24)
if aa==h{C=A
goto n
}
q=A
r=aa
M:bP= *_i64(a,uint32(q)+16)
if bP!=au{goto f
}
if r==0{goto f
}
ab= *_i32(a,uint32(r)+16)
aR= *_i32(a,uint32(h)+16)
if ab!=aR{goto f
}
aS=Fn37983(m,r+20,h+20,ab)
a=m.M
if aS==0{C=q
goto n
}
f:ac= *_i32(a,uint32(q)+12)
if ac== -1{goto N
}
B=ac+z
ad= *_i32(a,uint32(B)+24)
if ad!=h{q=B
r=ad
goto M
}
C=B
n:s=C
o:if s!=0{g=s
goto g
}
goto I
J:aO=int32(*_u8(a,uint32(i)+4))
if aO&64==0{goto O
}
P:Y=Fn13279(m,i)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(d)+24)=Y
y=Y
goto K
O: *_i32(a,uint32(i))=X-1
goto P
L:s=0
goto o
N:s=0
goto o
w:ag=F
goto x
C:I= *_i32(a,uint32(g))
bb= *_i32(a,uint32(I)+24)
if bb!=0{goto Q
}
ai=I+8
bg=int32(*_u8(a,uint32(I)+17))
if bg==0{l=ai
goto k
}
J=ai
goto D
Q:bc= *_i32(a,uint32(l0)+12)
bd= *_i32(a,uint32(bc)+4)
be=Fn12092(m,g,b,2,int32(uint32(bd)>>31),f+12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
t=be
goto E
z:al= *_i32(a,uint32(e))
am=al+8
bw=int32(*_u8(a,uint32(al)+17))
if bw==0{u=am
goto i
}
N=am
goto A
B:Fn13802(m,k)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto d
goto d
}
func Fn12540(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,p,q,O,P,r,Q,b,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,g,ac,ad,ae,af,h,i,ag,ah,j,s int32
var ai,aj,ak,al,am,an,t,ao,ap,aq,u,ar,v,as,at,au int32
var w,k,av,l,aw,ax,c,x,ay,az,aA,aB,y,aC,aD,aE int32
var z,aF,f,aG,A,e,aH,aI,B,C,aJ,aK,aL,aM,aN,d int32
var D,aO,E,F,aP,aQ,aR,G,aS,aT,aU,aV,aW,aX,aY,aZ int32
var n,a0,H,I,a1,a2,a3,J,a4,o,a5 int32
var a6 int64
_,_,_=aN,aP,aT
K=m.G0
L=m.G4
if K-L<65536{goto k
}
N=m.G0
m.G0=N-32
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l1)+4)
q=l0+p
O=int32(*_u8(a,uint32(q)+8))
if O!=0{goto l
}
Fn12090(m,p,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
r=28089048
m:Q= *_i32(a,uint32(l1)+16)
b=Fn12537(m,r,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[1]))
if S!=0{goto n
}
switch b+1{case 0:goto o
case 1:goto p
default:}
ab= *_i32(a,uint32(b)+64)
if ab!=1{goto c
}
g= *_i32(a,uint32(b)+68)
ac=int32(*_u8(a,uint32(g)+24))
if ac!=62{goto c
}
ad=int32(*_u8(a,uint32(g)+25))
if ad!=1{goto c
}
ae= *(*int32)(unsafe.Add(a,_consts[61]))
if ae!=8755{goto c
}
af=int32(*_u8(a,uint32(l1)+27))
if af==0{goto f
}
h= *_i32(a,uint32(g)+4)
i= *_i32(a,uint32(h))
ag= *_i32(a,uint32(h)+4)
ah= *_i32(a,uint32(l1)+12)
j=l0+ah
s= *_i32(a,uint32(h)+8)
*_i32(a,uint32(j)+8)=s
*_i32(a,uint32(j)+4)=ag
*_i32(a,uint32(j))=i
if s&65280==0{goto f
}
ai= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ai+1
f:Fn13624(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn13619(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn11460(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:a4= *_i32(a,uint32(l0))
o=a4+28
g:a5=m.G0
m.G0=a5+32
return o
k:base.Wasm_trap_unreachable()
for{}
l:r=q
goto m
a:return 0
h:o=J
goto g
e:a3= *_i32(a,uint32(l0))
J=a3
goto h
n:if uint32(b-1)<=4294967293{goto q
}
r:V=int32(*_u8(a,uint32(l1)+27))
if V&6==0{goto e
}
W= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+W)+8)=0
goto e
q:Fn13619(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn11460(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto r
p:Z=int32(*_u8(a,uint32(l1)+27))
if Z==0{goto b
}
aa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aa)+8)=2
goto b
o:X=int32(*_u8(a,uint32(l1)+27))
if X==0{goto b
}
Y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Y)+8)=3
goto b
c:am=int32(*_u8(a,uint32(l1)+27))
if am!=0{goto s
}
t=0
t:ao= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(ao)+12)
*_i32(a,uint32(b)+12)=ap
aq= *_i32(a,uint32(b)+44)
u=aq+3
ar= *_i32(a,uint32(l0)+24)
v=ar&776
as= *_i32(a,uint32(l0)+16)
at=int32(*_u8(a,uint32(b)))
if at!=1{goto u
}
w=u
v:k=w<<4
av= *(*int32)(unsafe.Add(a,_consts[49]))
l= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(av-l)<uint32(k){goto w
}
*(*int32)(unsafe.Add(a,_consts[50]))=l+k
c=l
x=v|1114112
x: *_i32(a,uint32(c)+28)=0
*_i32(a,uint32(c)+24)=x
*_i32(a,uint32(c)+16)=as
*_i32(a,uint32(c)+12)=b
ay=int32(*_u8(a,uint32(l0)+26))
if ay&16!=0{goto y
}
aA=Fn12041(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
y=aA
z: *_i32(a,uint32(c)+32)=l0
*_i32(a,uint32(c)+36)=y
*_i32(a,uint32(c)+8)=t
*_i32(a,uint32(c)+4)=0
aC= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c))=aC
aD= *_i32(a,uint32(b)+60)
if aD!=0{goto A
}
B:z= *_i32(a,uint32(b)+36)
if z!=0{e=z
goto i
}
aF= *_i32(a,uint32(b)+56)
f=Fn11462(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+36)=f
A= *_i32(a,uint32(b)+56)
if A==0{e=f
goto i
}
base.MemoryFill(m,f,int32(0),A)
e=f
i:if e&1!=0{goto C
}
B=e
D: *(*int32)(unsafe.Add(a,_consts[51]))=c
*_i32(a,uint32(c)+40)=B
C= *(*int32)(unsafe.Add(a,_consts[61]))
if C==8755{goto E
}
aK= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=aK|131072
m.T0[C].(func(*base.Module,int32))(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(c)+26))
if aM&4!=0{goto F
}
*(*int32)(unsafe.Add(a,_consts[50]))=c
d:Fn13624(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn13619(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn11460(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *(*int32)(unsafe.Add(a,_consts[1]))
if aZ==0{goto b
}
n= *_i32(a,uint32(l0))
a0=int32(*_u8(a,uint32(n)+24))
if a0!=149{goto G
}
I=n
H:a1=int32(*_u8(a,uint32(l1)+27))
if a1&6==0{J=I
goto h
}
a2= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a2)+8)=0
goto e
s:an= *_i32(a,uint32(l1)+12)
t=l0+an
goto t
u:au= *_i32(a,uint32(b)+60)
w=au+u
goto v
w:aw=Fn12045(m,k)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c=aw
x=v|1376256
goto x
y:az= *_i32(a,uint32(l0)+36)
y=az
goto z
A:Fn12042(m,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto B
C:aH= *(*int32)(unsafe.Add(a,_consts[54]))
aI= *_i32(a,uint32(aH+e))
B=aI
goto D
E:aJ= *_i32(a,uint32(c))
o=aJ|1
goto g
F:aN=28089384
d= *(*int32)(unsafe.Add(a,_consts[55]))
D= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[55]))=D
a6= *_i64(a,uint32(D))
*(*int64)(unsafe.Add(a,_consts[50]))=a6
aO= *_i32(a,uint32(d)+4)
E=aO-d
if E==16384{goto I
}
G= *(*int32)(unsafe.Add(a,_consts[56]))
if 31<uint32(G){goto j
}
aS= *(*int32)(unsafe.Add(a,_consts[57]))
if E!=aS{goto j
}
aT=28090640
aU= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(d)+8)=aU
*(*int32)(unsafe.Add(a,_consts[56]))=G+1
*(*int32)(unsafe.Add(a,_consts[58]))=d
goto d
I:F= *(*int32)(unsafe.Add(a,_consts[59]))
if uint32(F)<=31{goto J
}
Fn11415(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto d
J:aP=28090648
aQ= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(d)+8)=aQ
*(*int32)(unsafe.Add(a,_consts[59]))=F+1
*(*int32)(unsafe.Add(a,_consts[60]))=d
goto d
j:Fn11415(m,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto d
G: *(*int32)(unsafe.Add(a,_consts[53]))=n
H=28089832
*_i32(a,uint32(l0))=H
I=H
goto H
}
func Fn12792(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aT,l,aU,y,aV,p,V,W,X,aW,Y,b,h,Z,d,z int32
var q,aX,A,B,n,aa,C,ab,ac,ad,D,aY,ae,af,ag,aZ int32
var i,ah,a0,a1,ai,a2,aj,a3,ak,al,r,a4,am,E,F,G int32
var a5,an,H,ao,s,t,ap,a6,a7,aq,I,ar,J,K,as,a8 int32
var a9,at,ba,au,bb,av,aw,u,bc,ax,L,N,bd,be,bf,bg int32
var g,ay,bh,O,az,bi,bj,j,aA,bk,aB,bl,bm,aC,aD,bn int32
var bo,bp,aE,aF,bq,e,aG,br,aH,aI,P,bs,bt,bu,bv,bw int32
var bx,by,bz,bA,f,bB,Q,bC,bD,bE,bF,bG,k,bH,bI,aJ int32
var bJ,aK,bK,bL,aL,aM,bM,bN,bO,aN,aO,bP,v,bQ,bR,c int32
var aP,R,aQ,S,w,x,bS,bT,aR,bU,bV,T,bW,o,bX,bY int64
var bZ,b0 int64
var U,b1,aS float64
_,_,_,_,_=bl,bo,bK,bN,bU
aT=m.G0
l=aT-16
m.G0=l
*_i32(a,uint32(l0))=l1
aU= *_i32(a,uint32(l1)+8)
y=l0+aU
aV= *_i32(a,uint32(l1)+4)
p=l0+aV
V=int32(*_u8(a,uint32(p)+8))
if V!=7{goto v
}
Y=p
w:b= *_i32(a,uint32(Y))
h=y
x:Z=int32(*_u8(a,uint32(h)+8))
if Z!=6{goto y
}
d= *_i32(a,uint32(h))
z=int32(*_i8(a,uint32(d)+20))
if 57<z{goto e
}
q= *_i32(a,uint32(d)+16)
if z<=47{goto z
}
A:A=d+20
B=l+8
n=0
aa=int32(*_u8(a,uint32(A)))
C=base.B2i32(aa==45)
ab=A+C
aP=int64(*_i8(a,uint32(ab)))
if base.B2i32(1<uint32(q))&base.B2i32(aP==48)!=0{i=n
goto d
}
if 19<q-C{i=n
goto d
}
R=aP-48
*_i64(a,uint32(B))=R
if aa==45{goto B
}
ac=1
C:if q!=ac{goto D
}
w=R
E:aZ=int32(*_u8(a,uint32(A)))
if aZ==45{goto F
}
if w<0{i=n
goto d
}
G:i=1
d:if i==0{goto e
}
x= *_i64(a,uint32(l)+8)
ah=0
a0=int32(*_u8(a,uint32(b)+8))
if a0&4!=0{goto H
}
aj= *_i32(a,uint32(b)+16)
a3= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(aj+(a3|base.I32_wrap_i64(x))<<2))
if ak== -1{E=ah
goto i
}
al=ak
I:r=al+aj
bT= *_i64(a,uint32(r)+16)
if bT!=x{goto n
}
a4= *_i32(a,uint32(r)+24)
if a4!=0{goto n
}
F=r
o:g=F
j:ay=1
bh=int32(*_u8(a,uint32(l1)+16))
if bh&ay==0{goto J
}
if g==0{k=ay
goto f
}
e=g
K:aG=int32(*_u8(a,uint32(e)+8))
if aG!=10{goto L
}
bB= *_i32(a,uint32(e))
e=bB+8
goto K
a:m.G0=l+16
return c
g:bQ=Fn12112(m,l0,v)
a=m.M
bR=m.ExcPending
if bR!=0{goto c
}
c=bQ
goto a
M:aJ=int32(*_u8(a,uint32(l1)+27))
if aJ!=18{goto N
}
if k!=0{goto O
}
bK=27830836
bL= *(*int32)(unsafe.Add(a,_consts[62]))
aL=bL-1
*(*int32)(unsafe.Add(a,_consts[62]))=aL
aM= *_i32(a,uint32(l1)+36)
if aL==0{goto P
}
Q:bM=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if bM==1{v=aM
goto g
}
c=aM
goto a
p:bI= *_i32(a,uint32(l0))
c=bI
goto a
f:bH= *(*int32)(unsafe.Add(a,_consts[1]))
if bH==0{goto M
}
goto p
q:bC=int32(*_u8(a,uint32(l1)+16))
if bC&1==0{goto R
}
bF=Fn12784(m,Q,y,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto c
}
k=bF
goto f
v:if V!=10{Q=p
goto q
}
W= *_i32(a,uint32(p))
X=W+8
aW=int32(*_u8(a,uint32(W)+16))
if aW!=7{Q=X
goto q
}
Y=X
goto w
S:be=Fn12782(m,b,h,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto c
}
bg= *(*int32)(unsafe.Add(a,_consts[1]))
if bg!=0{goto p
}
g=be
goto j
T:bd= *_i32(a,uint32(h))
h=bd+8
goto x
U:o= *_i64(a,uint32(h))
*_i64(a,uint32(l)+8)=o
as=0
a8=int32(*_u8(a,uint32(b)+8))
if a8&4!=0{goto V
}
au= *_i32(a,uint32(b)+16)
bb= *_i32(a,uint32(b)+12)
av= *_i32(a,uint32(au+(bb|base.I32_wrap_i64(o))<<2))
if av== -1{L=as
goto k
}
aw=av
W:u=aw+au
bY= *_i64(a,uint32(u)+16)
if bY!=o{goto r
}
bc= *_i32(a,uint32(u)+24)
if bc!=0{goto r
}
N=u
s:g=N
goto j
y:switch Z-4{case 0:goto U
default:goto S
case 6:goto T
}
e:aR= *_i64(a,uint32(d)+8)
if aR==0{goto X
}
T=aR
Y:G= *_i32(a,uint32(b)+16)
a5= *_i32(a,uint32(b)+12)
an= *_i32(a,uint32(G+(a5|base.I32_wrap_i64(T))<<2))
if an== -1{goto Z
}
H=an+G
ao= *_i32(a,uint32(H)+24)
if ao==d{J=H
goto t
}
s=H
t=ao
aa:bW= *_i64(a,uint32(s)+16)
if bW!=T{goto l
}
if t==0{goto l
}
ap= *_i32(a,uint32(t)+16)
a6= *_i32(a,uint32(d)+16)
if ap!=a6{goto l
}
a7=Fn37983(m,t+20,d+20,ap)
a=m.M
if a7==0{J=s
goto t
}
l:aq= *_i32(a,uint32(s)+12)
if aq== -1{goto ab
}
I=aq+G
ar= *_i32(a,uint32(I)+24)
if ar!=d{s=I
t=ar
goto aa
}
J=I
t:K=J
u:g=K
goto j
z:if z!=45{goto e
}
aX=int32(*_u8(a,uint32(d)+21))
if uint32((aX-58)&255)<246{goto e
}
goto A
B:ac=2
goto C
D:ad=C^ -1+q
aQ=R
D=ab+1
ac:aY=int32(*_u8(a,uint32(D)))
ae=aY-48
if 9<uint32(ae&255){i=n
goto d
}
S=aQ*10+base.I64_extend_i32_u(ae)&255
*_i64(a,uint32(B))=S
af=1
ag=ad-af
if ag!=0{ad=ag
aQ=S
D=D+af
goto ac
}
w=S
goto E
F:if w-1<0{i=n
goto d
}
*_i64(a,uint32(B))=0-w
goto G
i:F=E
goto o
H:bS=int64(*_u32(a,uint32(b)+20))
if uint64(x)<uint64(bS){goto ad
}
ae:F=0
goto o
ad:a1= *_i32(a,uint32(b)+16)
ai=a1+base.I32_wrap_i64(x)<<4
a2=int32(*_u8(a,uint32(ai)+8))
if a2!=0{E=ai
goto i
}
goto ae
af:E=ah
goto i
n:am= *_i32(a,uint32(r)+12)
if am!= -1{al=am
goto I
}
goto af
X:bU=Fn13772(m,d)
a=m.M
bV= *_i64(a,uint32(d)+8)
T=bV
goto Y
Z:K=0
goto u
ab:K=0
goto u
k:N=L
goto s
V:bX=int64(*_u32(a,uint32(b)+20))
if uint64(o)<uint64(bX){goto ag
}
ah:N=0
goto s
ag:a9= *_i32(a,uint32(b)+16)
at=a9+base.I32_wrap_i64(o)<<4
ba=int32(*_u8(a,uint32(at)+8))
if ba!=0{L=at
goto k
}
goto ah
ai:L=as
goto k
r:ax= *_i32(a,uint32(u)+12)
if ax!= -1{aw=ax
goto W
}
goto ai
c:return 0
J:O=0
if g==O{j=O
goto m
}
az=int32(*_u8(a,uint32(g)+8))
if uint32(az)<2{j=O
goto m
}
if az!=10{j=1
goto m
}
bi= *_i32(a,uint32(g))
bj=int32(*_u8(a,uint32(bi)+16))
j=base.B2i32(bj!=1)
m:aA=int32(*_u8(a,uint32(l1)+27))
if aA!=18{goto aj
}
if j!=0{goto ak
}
bl=27830836
bm= *(*int32)(unsafe.Add(a,_consts[62]))
aC=bm-1
*(*int32)(unsafe.Add(a,_consts[62]))=aC
aD= *_i32(a,uint32(l1)+36)
if aC==0{goto al
}
am:bn=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if bn==1{v=aD
goto g
}
c=aD
goto a
an:if j==0{goto ao
}
bo=27830836
bp= *(*int32)(unsafe.Add(a,_consts[62]))
aE=bp-1
*(*int32)(unsafe.Add(a,_consts[62]))=aE
aF= *_i32(a,uint32(l1)+36)
if aE==0{goto ap
}
aq:bq=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if bq==1{v=aF
goto g
}
c=aF
goto a
aj:if aA==34{goto an
}
bk= *_i32(a,uint32(l1)+12)
if j!=0{goto ar
}
aB=2
as: *_i32(a,uint32(l0+bk)+8)=aB
c=l1+28
goto a
ar:aB=3
goto as
ak:c=l1+56
goto a
al: *(*int32)(unsafe.Add(a,_consts[62]))=65536
m.Gophper.Yield(m)
a=m.M
goto am
ao:c=l1+56
goto a
ap: *(*int32)(unsafe.Add(a,_consts[62]))=65536
m.Gophper.Yield(m)
a=m.M
goto aq
L:switch aG-3{case 0:goto h
case 1:goto at
case 2:goto au
case 3:goto av
case 4:goto aw
case 5:goto ax
case 6:goto ay
default:}
az:f=0
b:k=f^1
goto f
ay:bA= *_i32(a,uint32(e))
b0= *_i64(a,uint32(bA)+8)
f=base.B2i32(b0!=0)
goto b
ax:bv= *_i32(a,uint32(e))
bw= *_i32(a,uint32(bv)+20)
bx= *_i32(a,uint32(bw)+72)
if bx==3658{goto aA
}
by=Fn13669(m,e)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
f=by
goto b
aw:bt= *_i32(a,uint32(e))
bu= *_i32(a,uint32(bt)+24)
f=base.B2i32(bu!=0)
goto b
h:f=1
goto b
av:aH= *_i32(a,uint32(e))
aI= *_i32(a,uint32(aH)+16)
if 1<uint32(aI){goto h
}
P=0
if aI==P{f=P
goto b
}
bs=int32(*_u8(a,uint32(aH)+20))
if bs==48{f=P
goto b
}
goto h
au:U= *_f64(a,uint32(e))
if base.F64_ne(U,U)!=0{goto aB
}
aS=U
aC:if base.F64_ne(aS,float64(0))!=0{goto h
}
goto az
at:bZ= *_i64(a,uint32(e))
f=base.B2i32(bZ!=0)
goto b
aB:Fn13644(m,18)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
b1= *_f64(a,uint32(e))
aS=b1
goto aC
aA:f=1
goto b
R:bD=Fn12783(m,Q,y,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto c
}
k=bD
goto f
aD:if k==0{goto aE
}
bN=27830836
bO= *(*int32)(unsafe.Add(a,_consts[62]))
aN=bO-1
*(*int32)(unsafe.Add(a,_consts[62]))=aN
aO= *_i32(a,uint32(l1)+36)
if aN==0{goto aF
}
aG:bP=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if bP!=1{c=aO
goto a
}
v=aO
goto g
N:if aJ==34{goto aD
}
bJ= *_i32(a,uint32(l1)+12)
if k!=0{goto aH
}
aK=2
aI: *_i32(a,uint32(l0+bJ)+8)=aK
c=l1+28
goto a
aH:aK=3
goto aI
O:c=l1+56
goto a
P: *(*int32)(unsafe.Add(a,_consts[62]))=65536
m.Gophper.Yield(m)
a=m.M
goto Q
aE:c=l1+56
goto a
aF: *(*int32)(unsafe.Add(a,_consts[62]))=65536
m.Gophper.Yield(m)
a=m.M
goto aG
}
func Fn13685(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,S,T,f,c,h,i,e,d,g,o,p,q,r,s,t int32
var U,V,W,X,u,v,Y,Z,aa,ab,w,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,x,as,j,k,y int32
var z,at,A,au,B,av,aw,ax,ay,C,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,D,aT int32
var E,F,aU,aV,aW,aX,b int32
var G,H,aY,aZ,a0,a1 int64
var I,J,K,L,N,O,l,n,P,Q float64
_=as
R=m.G0
S=m.G4
if R-S<65536{goto g
}
T=m.G0
f=T-48
m.G0=f
c=l0
h=l1
i=0
c:e=int32(*_u8(a,uint32(c)+8))
d=h
h:g=int32(*_u8(a,uint32(d)+8))
switch e<<4|g-17{case 0,1,16,17,34:goto i
case 2,7:goto j
default:case 5:goto k
case 32,112:goto d
case 51:goto l
case 52:goto m
case 53:goto n
case 67:goto o
case 68:goto p
case 69:goto q
case 80:goto r
case 83:goto s
case 84:goto t
case 85:goto u
case 102:goto v
}
if base.B2i32(e!=10)==0{goto w
}
if g==10{goto x
}
x=8
if base.B2i32(e!=x)&base.B2i32(g!=x)==0{goto y
}
if i&1==0{goto z
}
if e==7{goto A
}
E= -1
B:b=E
a:m.G0=f+48
return b
g:base.Wasm_trap_unreachable()
for{}
e:aU= *_i32(a,uint32(F)+20)
aV= *_i32(a,uint32(aU)+96)
aW=m.T0[aV].(func(*base.Module,int32,int32)int32)(m,c,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
b=aW
goto a
d:b=1
goto a
j:b= -1
goto a
i:b=0
goto a
t:n= *_f64(a,uint32(d))
if base.F64_ne(n,n)!=0{goto d
}
an= *_i32(a,uint32(c))
ao=Fn13689(m,n,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
b=0-ao
goto a
q:l= *_f64(a,uint32(c))
if base.F64_ne(l,l)!=0{goto d
}
ak= *_i32(a,uint32(d))
al=Fn13689(m,l,ak)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
b=al
goto a
s:a1= *_i64(a,uint32(d))
ah= *_i32(a,uint32(c))
ai=Fn13688(m,a1,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
b=0-ai
goto a
n:a0= *_i64(a,uint32(c))
ae= *_i32(a,uint32(d))
af=Fn13688(m,a0,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
b=af
goto a
r:ac= *_i32(a,uint32(c))
ad= *_i32(a,uint32(ac)+16)
b=base.B2i32(ad!=0)
goto a
k:aa= *_i32(a,uint32(d))
ab= *_i32(a,uint32(aa)+16)
if ab!=0{goto C
}
w=0
D:b=w
goto a
u:u= *_i32(a,uint32(c))
v= *_i32(a,uint32(d))
if u==v{goto E
}
Y=Fn13687(m,u,v)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
b=Y
goto a
v:U= *_i32(a,uint32(c))
V= *_i32(a,uint32(d))
W=Fn13686(m,U,V)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
b=W
goto a
p:N= *_f64(a,uint32(c))
O= *_f64(a,uint32(d))
if base.F64_lt(N,O)!=0{goto F
}
s=1
G:if base.F64_ne(N,O)!=0{goto H
}
t=0
I:b=t
goto a
m:K= *_f64(a,uint32(d))
aZ= *_i64(a,uint32(c))
L=base.F64_convert_i64_s(aZ)
if base.F64_gt(K,L)!=0{goto J
}
q=1
K:if base.F64_ne(K,L)!=0{goto L
}
r=0
M:b=r
goto a
o:I= *_f64(a,uint32(c))
aY= *_i64(a,uint32(d))
J=base.F64_convert_i64_s(aY)
if base.F64_lt(I,J)!=0{goto N
}
o=1
O:if base.F64_ne(I,J)!=0{goto P
}
p=0
Q:b=p
goto a
l:G= *_i64(a,uint32(c))
H= *_i64(a,uint32(d))
b=base.B2i32(H<G)-base.B2i32(G<H)
goto a
N:o= -1
goto O
P:p=o
goto Q
J:q= -1
goto K
L:r=q
goto M
F:s= -1
goto G
H:t=s
goto I
b:return 0
E:b=0
goto a
C:w= -1
goto D
w:aq= *_i32(a,uint32(c))
c=aq+8
goto c
x:ar= *_i32(a,uint32(d))
d=ar+8
goto h
y:as=base.B2i32(e==8)
if e==8{goto R
}
j=d
S:if e==8{goto T
}
k=c
U:y=int32(*_u8(a,uint32(k)+8))
if y!=8{goto V
}
A= *_i32(a,uint32(j))
au= *_i32(a,uint32(k))
if A!=au{F=A
goto e
}
b=0
goto a
R:j=c
goto S
W:B= *_i32(a,uint32(j))
av= *_i32(a,uint32(B)+20)
aw= *_i32(a,uint32(av)+72)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32)int32)(m,B,f,18)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax== -1{goto X
}
if c==j{goto Y
}
aB=Fn13685(m,k,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
b=aB
goto a
T:k=d
goto U
V:z=2
if uint32(y-z)<uint32(z){goto W
}
at= *_i32(a,uint32(j))
F=at
goto e
X:if c==j{goto Z
}
C= -1
aa:b=C
goto a
Z:C=1
goto aa
Y:az=Fn13685(m,f,k)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
b=az
goto a
z:if e==5{goto ab
}
ac:if g!=5{goto f
}
Q= *_f64(a,uint32(d))
if base.F64_eq(Q,Q)!=0{goto f
}
if uint32(e)<3{goto ad
}
if e!=3{goto ae
}
b=0
goto a
f:if uint32(e)<=2{goto af
}
if e==3{goto ag
}
if uint32(g)<=2{goto ah
}
if g==3{goto ai
}
aP=Fn13690(m,c,f+32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR=Fn13690(m,d,f+16)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
D=1
aT= *(*int32)(unsafe.Add(a,_consts[1]))
if aT==0{c=aP
h=aR
i=D
goto c
}
b=D
goto a
ae:if e==5{h=d
i=0
goto c
}
aF=Fn13690(m,c,f+32)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
c=aF
h=d
i=1
goto c
aj:if g==3{goto ak
}
if uint32(g)<3{goto d
}
if g==5{h=d
i=0
goto c
}
aD=Fn13690(m,d,f+16)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
h=aD
i=1
goto c
ab:P= *_f64(a,uint32(c))
if base.F64_ne(P,P)!=0{goto aj
}
goto ac
ad:b= -1
goto a
ak:b=0
goto a
af:aH=Fn13668(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
b=0-aH
goto a
ag:aJ=Fn13668(m,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
b=aJ^1
goto a
ah:aL=Fn13668(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
b=aL
goto a
ai:aN=Fn13668(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
b=aN-1
goto a
A:E=1
goto B
}
func Fn14173(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ar,as,at,b,n,N,h,o,t,O,u,f,P,Q,v,w int32
var R,S,au,T,U,d,g,V,av,x,aw,i,ax,c,j,e int32
var y,W,k,ay,az,z,X,aA,Y,Z,aB,aC,aa,ab,ac,A int32
var B,p,C,ad,D,ae,aD,aE,af,E,aF,ag,aG,F,ah,ai int32
var G,aH,H,aj,ak,aI,al,q,r,aJ,I,J,aK,am,an,aL int32
var aM,aN,s,aO,l,aP int32
var ao,ap,aQ,aq,aR,K,L,aS,aT,aU,aV int64
var aW float64
ar=m.G0
as=m.G4
if ar-as<65536{goto p
}
at=m.G0
b=at-544
m.G0=b
n= -1
if uint32(l2-63)<4294967235{goto q
}
N=0
r:if N!=0{l=n
goto b
}
h=l1
s:o=int32(*_u8(a,uint32(h)))
if base.B2i32(5<=uint32(o-9))&base.B2i32(o!=32)==0{goto t
}
if l2!=0{goto u
}
t=10
v:O=base.B2i32(o==45)
u=h+O
f=int32(*_i8(a,uint32(u)))
P=f-48
if uint32(P&255)<=9{v=P
goto f
}
if uint32((f-65)&255)<=25{goto w
}
if 25<uint32((f-97)&255){l=n
goto b
}
if 36<t{goto x
}
Q= -87
y:v=Q+f
f:if t<=v{l=n
goto b
}
if l2!=0{d=l2
g=u
goto c
}
if f!=48{d=10
g=u
goto c
}
w=h+O
R=1
S=w+R
au=int32(*_u8(a,uint32(S)))
T=au-66
switch(T<<7|int32(uint32(T&254)>>(uint(R)%32)))&255{case 0,16:goto z
default:case 11,27:goto A
}
d=8
g=S
c:if 36<d{goto B
}
V= -87
C:av=Fn37997(m,g)
a=m.M
x=av+1
aw= *(*int32)(unsafe.Add(a,_consts[64]))
i=m.T0[aw].(func(*base.Module,int32)int32)(m,x)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c=0
j=g
g:e=int32(*_u8(a,uint32(j)))
if uint32(e-9)<5{z=c
goto e
}
if e==32{z=c
goto e
}
if e==0{goto D
}
y=base.I32_extend8_s(e)
W=48
if uint32((e-W)&255)<=9{k=y-W
goto h
}
if uint32((e-65)&255)<=25{k=y-55
goto h
}
if 25<uint32((e-97)&255){goto i
}
k=y+V
h:if d<=k{goto i
}
if k|c!=0{goto E
}
c=0
j=j+1
goto g
p:base.Wasm_trap_unreachable()
for{}
d:Fn14151(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+544
return l
q:N=l2
goto r
t:h=h+1
goto s
u:t=l2
goto v
w:v=f-55
goto f
x:Q= -61
goto y
z:U=2
d=U
g=w+U
goto c
A:d=16
g=w+2
goto c
B:V= -61
goto C
a:return 0
D:X=Fn31610(m,b+528,8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if X!=0{goto F
}
if d&(d-1)==0{goto G
}
aW=Fn37884(m,base.F64_convert_i32_u(d))
a=m.M
if base.F64_gt(base.F64_mul(aW,base.F64_convert_i32_u(c)),float64(2.147483576e+09))!=0{goto d
}
Fn14170(m,b,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn14174(m,b+528,i,c,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
af= *_i32(a,uint32(b)+12)
if af==0{goto j
}
E=af
H: *_i32(a,uint32(b)+12)=E-1
Fn31597(m,b+E<<4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
ag= *_i32(a,uint32(b)+12)
if ag!=0{E=ag
goto H
}
j:aL= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[aL].(func(*base.Module,int32,int32))(m,i,x)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if o!=45{goto k
}
aN= *_i32(a,uint32(b)+528)
if aN==0{goto k
}
*_i32(a,uint32(b)+536)=1
k:s=b+528
aS= *_i64(a,uint32(l0)+8)
aT= *_i64(a,uint32(s)+8)
*_i64(a,uint32(l0)+8)=aT
aU= *_i64(a,uint32(l0))
aV= *_i64(a,uint32(s))
*_i64(a,uint32(l0))=aV
*_i64(a,uint32(s))=aU
*_i64(a,uint32(s)+8)=aS
Fn31597(m,b+528)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
l=0
goto b
e:c=z
j=j+1
goto g
E: *_u8(a,uint32(c+i))=uint8(k)
z=c+1
goto e
i:ay= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[ay].(func(*base.Module,int32,int32))(m,i,x)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
l=n
goto b
l:ai=aa+F<<2
*_i32(a,uint32(ai))=ah
G=F+1
aH= *_i32(a,uint32(b)+528)
if G<aH{goto I
}
J:al=0
*_i32(a,uint32(b)+536)=al
*_i32(a,uint32(b)+528)=G
q=b+528
r= *_i32(a,uint32(q))
if al<r{goto K
}
if r!=0{goto m
}
n: *_i32(a,uint32(q)+8)=0
m:goto j
L:F=D
ah=base.I32_wrap_i64(L)
goto l
M:Fn14149(m,9722699)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
F:if X== -2{goto M
}
goto d
G:Y=base.I32_ctz(d)
ao=base.I64_extend_i32_u(c)*base.I64_extend_i32_u(Y)
ap=base.I64_div_u_s(ao,int64(28))
if 2147483576<=uint64(ao){goto d
}
aQ=int64(*_i32(a,uint32(b)+532))
if ap<aQ{goto o
}
Z=Fn31607(m,b+528,base.I32_wrap_i64(ap)+1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if Z==0{goto o
}
if Z!= -2{goto d
}
Fn14149(m,9722699)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:aa= *_i32(a,uint32(b)+540)
if c==0{goto N
}
ac=0
A=ac
B=c
p=ac
aq=0
O:aR=int64(*_u8(a,uint32(B+(i-1))))
K=aR<<(uint(base.I64_extend_i32_u(A))%64)|aq
C=A+Y
if 28<=C{goto P
}
ad=C
D=p
L=K
Q:ae=B-1
if ae!=0{A=ad
B=ae
p=D
aq=L
goto O
}
goto L
N:ab=0
F=ab
ah=ab
goto l
P: *_i32(a,uint32(aa+p<<2))=base.I32_wrap_i64(K)&268435455
ad=C-28
D=p+1
L=int64(uint64(K)>>28)
goto Q
I:H=ai+4
aj=G
R: *_i32(a,uint32(H))=0
ak=aj+1
aI= *_i32(a,uint32(b)+528)
if ak<aI{H=H+4
aj=ak
goto R
}
goto J
K:aJ= *_i32(a,uint32(q)+12)
I=aJ+r<<2-4
J=r+1
S:aK= *_i32(a,uint32(I))
if aK!=0{goto m
}
*_i32(a,uint32(q))=J-2
am=1
an=J-am
if am<an{I=I-4
J=an
goto S
}
goto n
goto n
}
func Fn14247(m*base.Module,l0 int32){a:=m.M
var aQ,r,i,N,O,s,P,aR,Q,t,u,R,aS,S,T,U int32
var V,W,aT,X,Y,v,w,Z,aU,aa,ab,ac,ad,ae,x,af int32
var aV,ag,aW,b,y,j,ah,ai,k,aX,aj,aY,aZ,a0,z,a1 int32
var ak,a2,a3,A,a4,a5,a6,a7,a8,al,am,an,a9,B,ba,ao int32
var bb,ap,d,aq,bc,ar,bd,as,at,au,be,c,l,av,C,bf int32
var D,aw,E,F,bg,ax,bh,ay,e,f,n,bi,az,aA,aB,aC int32
var bj,G,H,aD,aE,aF,bk,bl,aG,o,bm,aH,aI,aJ,bn,I int32
var J,bo,K,g,p,bp,L,q,aK,aL,h,bq,aM,br,bs,bt int32
var bu,bv,aN,aO,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var aP,bH,bI int64
_,_,_,_,_,_=aY,br,bx,bz,bC,bF
aQ=m.G0
r=aQ-16
m.G0=r
i= *(*int32)(unsafe.Add(a,_consts[66]))
if i==0{goto d
}
N= *_i32(a,uint32(i))
if N==0{goto d
}
O=N
s=i+4
l:Fn38023(m,O)
a=m.M
P= *_i32(a,uint32(s))
if P!=0{O=P
s=s+4
goto l
}
d:Fn38023(m,i)
a=m.M
aR= *(*int32)(unsafe.Add(a,_consts[67]))
Fn38023(m,aR)
a=m.M
Q= *(*int32)(unsafe.Add(a,_consts[68]))
t= *(*int32)(unsafe.Add(a,_consts[69]))
if 0<t{goto m
}
n:Fn38023(m,Q)
a=m.M
*(*int64)(unsafe.Add(a,_consts[68]))=0
U= *(*int32)(unsafe.Add(a,_consts[70]))
if 0<U{goto o
}
p:ad= *(*int32)(unsafe.Add(a,_consts[71]))
ae= *(*int32)(unsafe.Add(a,_consts[72]))
if 0<ae{goto q
}
r:Fn38023(m,ad)
a=m.M
aW=1
*(*uint16)(unsafe.Add(a,_consts[73]))=uint16(aW)
aP=0
*(*int64)(unsafe.Add(a,_consts[74]))=aP
*(*int64)(unsafe.Add(a,_consts[75]))=aP
b=0
*(*int32)(unsafe.Add(a,_consts[72]))=b
*(*int32)(unsafe.Add(a,_consts[71]))=b
*(*int32)(unsafe.Add(a,_consts[66]))=b
*(*int32)(unsafe.Add(a,_consts[67]))=b
*(*uint16)(unsafe.Add(a,_consts[76]))=uint16(b)
*(*int32)(unsafe.Add(a,_consts[77]))=b
if l0!=0{goto s
}
aj=b
t:aY=28158672
aZ= *(*int32)(unsafe.Add(a,_consts[78]))
Fn38023(m,aZ)
a=m.M
*(*int32)(unsafe.Add(a,_consts[78]))=aj
a0= *(*int32)(unsafe.Add(a,_consts[79]))
*(*int32)(unsafe.Add(a,_consts[80]))=a0
z=0
*(*int32)(unsafe.Add(a,_consts[81]))=z
*(*int32)(unsafe.Add(a,_consts[82]))=z
Fn14251(m,9844351,z)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[83]))
if ak<0{goto b
}
a2= *(*int32)(unsafe.Add(a,_consts[79]))
if a2<=ak{goto b
}
Fn14252(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[83]))
Fn14253(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[80]))=A
a5= *(*int32)(unsafe.Add(a,_consts[79]))
if A<a5{goto u
}
al= *(*int32)(unsafe.Add(a,_consts[67]))
if al!=0{goto v
}
am=9844351
w:an=am
x:Fn14251(m,an,-1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[70]))
if B<=0{goto b
}
ba= *(*int32)(unsafe.Add(a,_consts[84]))
ao= *(*int32)(unsafe.Add(a,_consts[80]))
bb= *(*int32)(unsafe.Add(a,_consts[79]))
ap= *(*int32)(unsafe.Add(a,_consts[85]))
d=ap
aq=B
y:if bb<=ao{goto z
}
bc= *_i32(a,uint32(ba+ao<<2))
ar=bc
A:bd= *_i32(a,uint32(d))
if ar!=bd{goto B
}
at=B-1
*(*int32)(unsafe.Add(a,_consts[70]))=at
bH= *_i64(a,uint32(d+4))
*(*int64)(unsafe.Add(a,_consts[68]))=bH
au=ap+at*12
bI= *_i64(a,uint32(au))
*_i64(a,uint32(d))=bI
be= *_i32(a,uint32(au)+8)
*_i32(a,uint32(d+8))=be
b:c=0
*(*int32)(unsafe.Add(a,_consts[83]))= -1
*(*uint16)(unsafe.Add(a,_consts[86]))=uint16(c)
*(*uint8)(unsafe.Add(a,_consts[87]))=uint8(c)
l=9253544
Fn37763(m)
a=m.M
av=Fn37989(m,l,61)
a=m.M
if l==av{goto C
}
C=av-l
bf=int32(*_u8(a,uint32(C)+uint32(_consts[88])))
if bf!=0{e=c
goto c
}
D= *(*int32)(unsafe.Add(a,_consts[89]))
if D==0{e=c
goto c
}
aw= *_i32(a,uint32(D))
if aw==0{e=c
goto c
}
E=aw
F=D+4
D:bg=Fn38000(m,l,E,C)
a=m.M
if bg==0{goto E
}
F:ay= *_i32(a,uint32(F))
if ay!=0{E=ay
F=F+4
goto D
}
e=c
c:f=e
G:n=0
bi= *(*int32)(unsafe.Add(a,_consts[90]))
if bi<=n{goto H
}
az= *(*int32)(unsafe.Add(a,_consts[91]))
if az==0{goto I
}
aA=0
aB=az+aA
aC= *_i32(a,uint32(aB))
if aA<=aC{G=aC
goto e
}
bj=int32(*_u8(a,uint32(aB)+8))
if bj!=1{G=n
goto e
}
*(*int32)(unsafe.Add(a,_consts[15]))=8
G= -1
e:H=G
f:aD=m.Gophper.Tty_mode(m,H,int32(1))
a=m.M
aE=0
aF=base.B2i32(aD==aE)
*(*uint8)(unsafe.Add(a,_consts[92]))=uint8(aF)
*(*uint8)(unsafe.Add(a,_consts[93]))=uint8(aF)
if f==aE{goto g
}
bk=int32(*_u8(a,uint32(f)))
if bk==0{goto g
}
bl=Fn37990(m,f,9138310)
a=m.M
K=base.B2i32(bl!=0)
g=f
h: *(*uint8)(unsafe.Add(a,_consts[94]))=uint8(K)
p= *(*int32)(unsafe.Add(a,_consts[95]))
if p!=0{goto J
}
K:Fn38023(m,p)
a=m.M
L=1
q=Fn37997(m,g)
a=m.M
aK=q+L
if uint32(aK)<=uint32(L){goto L
}
aL=aK
M:h=Fn38022(m,aL)
a=m.M
if h==0{goto N
}
if q!=0{goto O
}
P: *(*int32)(unsafe.Add(a,_consts[95]))=h
bq=0
*_u8(a,uint32(h+q))=uint8(bq)
aM=h
Q: *(*int32)(unsafe.Add(a,_consts[96]))=aM
br=Fn14238(m)
a=m.M
bs=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if bs!=1{goto i
}
bt=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if bt&1==0{goto i
}
Fn14242(m,8835371)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
i:Fn14240(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
aN= *(*int32)(unsafe.Add(a,_consts[97]))
aO= *(*int32)(unsafe.Add(a,_consts[98]))
if aO!=0{goto R
}
S:bz=Fn37926(m,aN)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
m.G0=r+16
return
m:u=t<<4+Q-16
R=t+1
T:aS= *_i32(a,uint32(u))
Fn38023(m,aS)
a=m.M
S=1
T=R-S
if uint32(S)<uint32(T){u=u-16
R=T
goto T
}
goto n
o:V=U
U:W=V-1
*(*int32)(unsafe.Add(a,_consts[70]))=W
aT= *(*int32)(unsafe.Add(a,_consts[85]))
X=aT+W*12
Y= *_i32(a,uint32(X)+4)
v= *_i32(a,uint32(X)+8)
if 0<v{goto V
}
W:Fn38023(m,Y)
a=m.M
ac= *(*int32)(unsafe.Add(a,_consts[70]))
if 0<ac{V=ac
goto U
}
goto p
V:w=Y+v<<4-16
Z=v+1
X:aU= *_i32(a,uint32(w))
Fn38023(m,aU)
a=m.M
aa=1
ab=Z-aa
if uint32(aa)<uint32(ab){w=w-16
Z=ab
goto X
}
goto W
q:x=ad+4
af=ae
Y:aV= *_i32(a,uint32(x))
Fn38023(m,aV)
a=m.M
ag=af-1
if ag!=0{x=x+8
af=ag
goto Y
}
goto r
N:bE= *(*int32)(unsafe.Add(a,_consts[99]))
bF=Fn37951(m,9722571,24,1,bE)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Z:bB= *(*int32)(unsafe.Add(a,_consts[99]))
bC=Fn37951(m,9722571,24,1,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:y=1
j=Fn37997(m,l0)
a=m.M
ah=j+y
if uint32(ah)<=uint32(y){goto aa
}
ai=ah
ab:k=Fn38022(m,ai)
a=m.M
if k==0{goto Z
}
if j!=0{goto ac
}
ad:aX=0
*_u8(a,uint32(k+j))=uint8(aX)
aj=k
goto t
aa:ai=y
goto ab
ac:base.MemoryCopy(m,k,l0,j)
goto ad
a:return
u:a6= *(*int32)(unsafe.Add(a,_consts[84]))
a7= *_i32(a,uint32(a6+A<<2))
a8= *_i32(a,uint32(a7))
an=a8
goto x
v:am=al
goto w
z:ar=0
goto A
B:as=aq-1
if as==0{goto b
}
d=d+12
aq=as
goto y
C:f=0
goto G
ae:e=ax+1
goto c
E:ax=E+C
bh=int32(*_u8(a,uint32(ax)))
if bh==61{goto ae
}
goto F
H:H=n
goto f
I:H=n
goto f
g:aG=9138310
if aD!=0{K=c
g=aG
goto h
}
o=1
bm= *(*int32)(unsafe.Add(a,_consts[90]))
if bm<=o{goto af
}
aH= *(*int32)(unsafe.Add(a,_consts[91]))
if aH==0{goto ag
}
aI=aH+20
aJ= *_i32(a,uint32(aI))
if 0<=aJ{I=aJ
goto j
}
bn=int32(*_u8(a,uint32(aI)+8))
if bn!=1{I=o
goto j
}
*(*int32)(unsafe.Add(a,_consts[15]))=8
I= -1
j:J=I
k:bo=m.Gophper.Tty_size(m,J,r+8)
a=m.M
K=base.B2i32(bo==0)
g=aG
goto h
af:J=o
goto k
ag:J=o
goto k
J:bp=Fn37990(m,p,g)
a=m.M
if bp==0{aM=p
goto Q
}
goto K
L:aL=L
goto M
O:base.MemoryCopy(m,h,g,q)
goto P
R:bw= *(*int32)(unsafe.Add(a,_consts[100]))
bx=Fn37951(m,bw,1,aO,aN)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[98]))=0
goto S
}
func Fn14423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ao,i,b,k,c,ap,aq,ar,q,f,l,as,at,G,r,s int32
var H,t,I,n,au,av,J,K,u,L,o,aw,ax,N,O,v int32
var P,ay,az,Q,R,aA,j,g,S,T,w,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,x,aK,y,U,z,aL,aM,h,aN,V,A,aO int32
var aP,aQ,W,X,d,B,aR,aS,e,aT,Y,Z,aU,aa,ab,aV int32
var ac,C,aW,aX,ad,aY,aZ,D,E,a0,a1,a2,ae,af,a3,a4 int32
var F,ag,ah,a5,a6,a7,a8,ai,aj,ak,p,al,am,an int32
var a9,ba,bb,bc int64
ao= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l4)+8)=ao
a9= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l4))=a9
i=l2+4
b=l2+8
k=l0+112
c=0
l:ap= *_i32(a,uint32(l0)+84)
if ap!=0{goto c
}
aq=Fn14412(m,l0,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto d
}
if aq!=0{goto c
}
return 0
m:if T==0{goto n
}
*_i32(a,uint32(l1))=g
ai=1
aj= *_i32(a,uint32(l0)+172)
ak=aj+ai
if ak<g{goto o
}
p=ak
p:if base.B2i32(aj<g)&base.B2i32(0<p)!=0{goto q
}
al=1
if p<=al{goto r
}
am=p
s: *_i32(a,uint32(l1))=am
an=1
t:return an
c:q= *_i32(a,uint32(l1))
if q!=0{goto u
}
r= *_i32(a,uint32(l0)+120)
s= *_i32(a,uint32(l0)+76)
H=int32(*_u8(a,uint32(s)))
if H!=32{goto v
}
t=s
I=r
w:n=1
*_i32(a,uint32(l0)+120)=I+n
au= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=au+n
av= *_i32(a,uint32(l0)+84)
J=av-n
*_i32(a,uint32(l0)+84)=J
K=int32(*_i8(a,uint32(t)))
if 0<=K{o=n
goto e
}
u=K&255
if u&224==192{o=2
goto e
}
if u&240==224{o=3
goto e
}
if u&248==240{goto x
}
L=0
y:o=L
e: *_i32(a,uint32(l0)+76)=o+t
if J!=0{goto c
}
aw=Fn14412(m,l0,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto d
}
if aw!=0{goto c
}
return 0
d:return 0
g:w=S&255
switch w-10{case 0,3:goto f
case 1,2:goto a
default:}
if w!=226{goto z
}
aC=int32(*_u8(a,uint32(j)+1))
if aC!=128{goto a
}
aD=int32(*_u8(a,uint32(j)+2))
if aD==168{goto f
}
aE=int32(*_u8(a,uint32(j)+2))
if aE!=169{goto a
}
f:aF= *_i32(a,uint32(l0)+84)
if 1<uint32(aF){goto h
}
aG=Fn14412(m,l0,2)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
if aG!=0{goto h
}
return 0
A:if c<f{goto B
}
Q=c
C:R= *_i32(a,uint32(l0)+76)
aA=int32(*_u8(a,uint32(R)))
j=R
g=Q
S=aA
T=0
goto g
i:if v&255!=9{j=O
g=P
S=v
T=base.B2i32(q==0)
goto g
}
*_i32(a,uint32(l0)+28)=8682883
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9037768
ba= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+32)=ba
ay= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+40)=ay
bb= *_i64(a,uint32(k))
*_i64(a,uint32(l0)+16)=bb
az= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+24)=az
return 0
v:if c<r{goto D
}
N=c
E:O=s
v=H
P=N
goto i
u:f= *_i32(a,uint32(l0)+120)
if q<=f{goto A
}
l= *_i32(a,uint32(l0)+76)
as=int32(*_u8(a,uint32(l)))
if as==32{t=l
I=f
goto w
}
at=int32(*_u8(a,uint32(l)))
if c<f{goto F
}
G=c
G:O=l
v=at
P=G
goto i
F:G=f
goto G
x:L=4
goto y
D:N=r
goto E
B:Q=f
goto C
a:goto m
z:if w!=194{goto a
}
aB=int32(*_u8(a,uint32(j)+1))
if aB==133{goto f
}
goto a
h:aI= *_i32(a,uint32(i))
aJ= *_i32(a,uint32(b))
if uint32(aJ+5)<uint32(aI){goto H
}
x=1
aK= *_i32(a,uint32(i))
y= *_i32(a,uint32(l2))
U=(aK-y)<<(uint(x)%32)
if uint32(U)<=uint32(x){goto I
}
z=U
J:if y!=0{goto K
}
aM=Fn38022(m,z)
a=m.M
h=aM
L:if h==0{goto M
}
aN= *_i32(a,uint32(i))
V= *_i32(a,uint32(l2))
A=aN-V
if A!=0{goto N
}
O:aO= *_i32(a,uint32(b))
*_i32(a,uint32(b))=h+(aO-V)
aP= *_i32(a,uint32(i))
aQ= *_i32(a,uint32(l2))
W=1
*_i32(a,uint32(i))=h+(aP-aQ)<<(uint(W)%32)
*_i32(a,uint32(l2))=h
X=W
P:if X==0{*_i32(a,uint32(l0))=1
return 0
}
H:d= *_i32(a,uint32(l0)+76)
B=int32(*_u8(a,uint32(d)))
switch B-10{case 0:goto Q
case 1,2:goto b
case 3:goto R
default:}
if B==194{goto S
}
if B!=226{goto b
}
aR=int32(*_u8(a,uint32(d)+1))
if aR!=128{goto b
}
aS=int32(*_u8(a,uint32(d)+2))
if aS&254!=168{goto b
}
e=1
*_i32(a,uint32(l0)+76)=d+e
aT=int32(*_u8(a,uint32(d)))
Y= *_i32(a,uint32(b))
*_i32(a,uint32(b))=Y+e
*_u8(a,uint32(Y))=uint8(aT)
Z= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=Z+e
aU=int32(*_u8(a,uint32(Z)))
aa= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aa+e
*_u8(a,uint32(aa))=uint8(aU)
ab= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=ab+e
aV=int32(*_u8(a,uint32(ab)))
ac= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ac+e
*_u8(a,uint32(ac))=uint8(aV)
F=e
j:ag=F
ah= -1
T: *_i32(a,uint32(l0)+120)=0
a5= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=a5+ag
a6= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=a6+1
a7= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=a7+ah
b:a8= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l4)+8)=a8
bc= *_i64(a,uint32(k))
*_i64(a,uint32(l4))=bc
c=g
goto l
I:z=x
goto J
K:aL=Fn38025(m,y,z)
a=m.M
h=aL
goto L
M:X=0
goto P
N:base.MemoryFill(m,h+A,int32(0),A)
goto O
S:a2=int32(*_u8(a,uint32(d)+1))
if a2!=133{goto b
}
ae= *_i32(a,uint32(b))
af=1
*_i32(a,uint32(b))=ae+af
a3=10
*_u8(a,uint32(ae))=uint8(a3)
a4= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=a4+2
F=af
goto j
k:E=1
*_i32(a,uint32(b))=D+E
a0=10
*_u8(a,uint32(D))=uint8(a0)
a1= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=a1+E
F=E
goto j
Q:aZ= *_i32(a,uint32(b))
D=aZ
goto k
R:C= *_i32(a,uint32(b))
aW=int32(*_u8(a,uint32(d)+1))
if aW!=10{D=C
goto k
}
*_i32(a,uint32(b))=C+1
aX=10
*_u8(a,uint32(C))=uint8(aX)
ad=2
aY= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=aY+ad
ag=ad
ah= -2
goto T
n:return 1
o:p=g
goto p
q:an=ai
goto t
r:am=al
goto s
}
func Fn14486(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ai,l,aj,ak,al,am,b,n,o,C,c,D,an,ao,ap,p int32
var aq,E,F,G,H,I,J,d,e,ar,as,K,at,au,q,r int32
var s,t,L,av,N,O,aw,P,ax,ay,f,k,u,Q,g,R int32
var az,aA,aB,v,aC,S,T,U,V,W,X,h,i,aD,aE,Y int32
var aF,aG,w,x,y,z,Z,aH,aa,ab,ac,A,ad,j,ae,aI int32
var aJ,aK,B,aL,af,ag,aM,aN,ah,aO,aP,aQ,aR,aS,aT,aU int32
var aV int32
ai= *_i32(a,uint32(l0)+444)
l= *_i32(a,uint32(l0)+uint32(_consts[101]))
if uint32(l+l1)<uint32(ai){goto i
}
ak= *_i32(a,uint32(l0)+uint32(_consts[104]))
if ak!=0{goto c
}
*_i32(a,uint32(l0)+uint32(_consts[104]))=1
*_i32(a,uint32(l0)+uint32(_consts[105]))=l1
c:al=int32(*(*uint8)(unsafe.Add(a,_consts[106])))
if al==0{b=0
goto j
}
am=Fn37997(m,9510582)
a=m.M
b=am+1
j:n=b+l
o= *_i32(a,uint32(l0)+uint32(_consts[107]))
if uint32(n)<uint32(o){goto d
}
if o!=0{goto k
}
C=256
l:c=C
m:if uint32(c)<=uint32(n){c=c<<1
goto m
}
D= *_i32(a,uint32(l0)+uint32(_consts[112]))
an= *_i32(a,uint32(l0)+uint32(_consts[108]))
ao= *_i32(a,uint32(D))
ap= *_i32(a,uint32(ao)+4)
p=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,D,an,c<<2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if p==0{goto d
}
E= *_i32(a,uint32(l0)+uint32(_consts[107]))
F=(c-E)<<2
if F!=0{goto n
}
o: *_i32(a,uint32(l0)+uint32(_consts[108]))=p
*_i32(a,uint32(l0)+uint32(_consts[107]))=c
d:if b==0{goto e
}
G=b&3
H=l<<2
I= *_i32(a,uint32(l0)+uint32(_consts[108]))
J=0
if 4<=uint32(b){goto p
}
r=J
q:s=r+9510581
t=I+(r<<2+H)
L=G
r:av=int32(*_i8(a,uint32(s)))
*_i32(a,uint32(t))=av
N=1
O=L-N
if O!=0{s=s+N
t=t+4
L=O
goto r
}
e: *_i32(a,uint32(l0)+uint32(_consts[101]))=n
Fn14485(m,l0,2,0,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
P= *_i32(a,uint32(l0)+uint32(_consts[101]))
ax=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
if ax==0{f=0
goto s
}
ay=Fn37997(m,9510589)
a=m.M
f=ay+1
s:k=P+f
u= *_i32(a,uint32(l0)+uint32(_consts[107]))
if uint32(k)<uint32(u){goto f
}
if u!=0{goto t
}
Q=256
u:g=Q
v:if uint32(g)<=uint32(k){g=g<<1
goto v
}
R= *_i32(a,uint32(l0)+uint32(_consts[112]))
az= *_i32(a,uint32(l0)+uint32(_consts[108]))
aA= *_i32(a,uint32(R))
aB= *_i32(a,uint32(aA)+4)
v=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,R,az,g<<2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if v==0{goto f
}
S= *_i32(a,uint32(l0)+uint32(_consts[107]))
T=(g-S)<<2
if T!=0{goto w
}
x: *_i32(a,uint32(l0)+uint32(_consts[108]))=v
*_i32(a,uint32(l0)+uint32(_consts[107]))=g
f:if f==0{goto g
}
U=f&3
V=P<<2
W= *_i32(a,uint32(l0)+uint32(_consts[108]))
X=0
if 4<=uint32(f){goto y
}
x=X
z:y=x+9510588
z=W+(x<<2+V)
Z=U
A:aH=int32(*_i8(a,uint32(y)))
*_i32(a,uint32(z))=aH
aa=1
ab=Z-aa
if ab!=0{y=y+aa
z=z+4
Z=ab
goto A
}
g: *_i32(a,uint32(l0)+uint32(_consts[101]))=k
ac=k+1
A= *_i32(a,uint32(l0)+uint32(_consts[107]))
if uint32(ac)<uint32(A){goto h
}
if A!=0{goto B
}
ad=256
C:j=ad
D:if uint32(j)<=uint32(ac){j=j<<1
goto D
}
ae= *_i32(a,uint32(l0)+uint32(_consts[112]))
aI= *_i32(a,uint32(l0)+uint32(_consts[108]))
aJ= *_i32(a,uint32(ae))
aK= *_i32(a,uint32(aJ)+4)
B=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,ae,aI,j<<2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if B==0{goto h
}
af= *_i32(a,uint32(l0)+uint32(_consts[107]))
ag=(j-af)<<2
if ag!=0{goto E
}
F: *_i32(a,uint32(l0)+uint32(_consts[108]))=B
*_i32(a,uint32(l0)+uint32(_consts[107]))=j
h:aM= *_i32(a,uint32(l0)+uint32(_consts[108]))
*_i32(a,uint32(aM+k<<2))=62
aN= *_i32(a,uint32(l0)+uint32(_consts[101]))
ah=aN+1
*_i32(a,uint32(l0)+uint32(_consts[101]))=ah
aO= *_i32(a,uint32(l2)+64)
if aO==0{goto b
}
aP= *_i32(a,uint32(l2)+8)
if aP==0{goto b
}
if ah!=0{goto G
}
H:aR= *_i32(a,uint32(l0)+420)
if aR!=2{goto I
}
J:aV= *_i32(a,uint32(l0)+uint32(_consts[102]))
if aV==l1{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[102]))=l1
b:return
i:aj= *_i32(a,uint32(l0)+uint32(_consts[102]))
if aj<0{goto K
}
L: *_i32(a,uint32(l0)+uint32(_consts[103]))=l
goto c
K: *_i32(a,uint32(l0)+uint32(_consts[102]))=l1
goto L
k:C=o
goto l
a:return
n:base.MemoryFill(m,p+E<<2,int32(0),F)
goto o
p:d=J
e=H+I
M:ar=int32(*_i8(a,uint32(d)+uint32(_consts[109])))
*_i32(a,uint32(e+12))=ar
as=int32(*_i8(a,uint32(d)+uint32(_consts[110])))
*_i32(a,uint32(e+8))=as
K=4
at=int32(*_i8(a,uint32(d)+uint32(_consts[111])))
*_i32(a,uint32(e+K))=at
au=int32(*_i8(a,uint32(d)+uint32(_consts[106])))
*_i32(a,uint32(e))=au
q=d+K
if b&-4!=q{d=q
e=e+16
goto M
}
if G==0{goto e
}
r=q
goto q
t:Q=u
goto u
w:base.MemoryFill(m,v+S<<2,int32(0),T)
goto x
y:h=X
i=V+W
N:aD=int32(*_i8(a,uint32(h)+uint32(_consts[114])))
*_i32(a,uint32(i+12))=aD
aE=int32(*_i8(a,uint32(h)+uint32(_consts[115])))
*_i32(a,uint32(i+8))=aE
Y=4
aF=int32(*_i8(a,uint32(h)+uint32(_consts[116])))
*_i32(a,uint32(i+Y))=aF
aG=int32(*_i8(a,uint32(h)+uint32(_consts[113])))
*_i32(a,uint32(i))=aG
w=h+Y
if f&-4!=w{h=w
i=i+16
goto N
}
if U==0{goto g
}
x=w
goto z
B:ad=A
goto C
E:base.MemoryFill(m,B+af<<2,int32(0),ag)
goto F
G:Fn14482(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto H
I:aS= *_i32(a,uint32(l0)+uint32(_consts[117]))
Fn14471(m,10,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+uint32(_consts[118]))
*_i32(a,uint32(l0)+uint32(_consts[118]))=aU+1
goto J
}
func Fn16182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,bd,be,e,P,d,at,bf,bg,Q,bh,R,au,bi,av,aw int32
var ax,bj,h,bk,F,bl,bm,bn,bo,bp,z,bq,br,bs,bt,bu int32
var ay,bv,bw,s,bx,by,bz,bA,bB,bC,bD,bE,G,bF,bG,bH int32
var bI,bJ,bK,bL,bM,bN,az,bO,H,I,aA,bP,A,f,bQ,aB int32
var aC,i,S,aD,T,aE,bR,U,aF,bS,aG,p,t,u,aH,V int32
var J,aI,j,B,W,bT,X,aJ,Y,b,K,bU,Z,aK,q,aL int32
var bV,bW,C,g,bX,aM,aN,k,aa,aO,ab,aP,bY,ac,aQ,bZ int32
var aR,r,v,w,aS,ad,L,aT,l,D,ae,b0,af,aU,ag,c int32
var E,aV,b1,b2,b3,b4,aW,b5,N,b6,b7,b8,ah,aX,b9,ca int32
var ai,cb,O,cc,cd,ce,cf,x,aj,ak,al,aY,cg,aZ,y,a0 int32
var ch,a1,a2,a3,ci,am,an,ao,a4,a5,a6,cj,ck,cl,ap,a7 int32
var aq,a8,ar,a9,ba,bb,cm,cn,co,as,bc,cp,cq,cr,cs,ct int32
var cu,cv,cw,n int32
o=0
bd= *_i32(a,uint32(l1))
switch bd-1{case 0,8:goto t
default:n=o
}
d:return n
t:be= *_i32(a,uint32(l2))
switch be-1{case 0,8:default:n=o
goto d
}
e= *_i32(a,uint32(l1)+4)
if e==0{n=o
goto d
}
P= *_i32(a,uint32(e))
if P<=0{n=o
goto d
}
d= *_i32(a,uint32(l2)+4)
if d==0{n=o
goto d
}
at= *_i32(a,uint32(d))
if at<=0{n=o
goto d
}
if l3==0{goto u
}
v:ax=0
bj= *(*int32)(unsafe.Add(a,_consts[119]))
h=m.T0[bj].(func(*base.Module,int32)int32)(m,P<<2)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if h==0{goto w
}
bo= *_i32(a,uint32(e))
bp= *(*int32)(unsafe.Add(a,_consts[119]))
z=m.T0[bp].(func(*base.Module,int32)int32)(m,bo<<2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if z==0{goto x
}
bu= *_i32(a,uint32(e))
ay=bu<<2
if ay!=0{goto y
}
z:bv= *_i32(a,uint32(d))
bw= *(*int32)(unsafe.Add(a,_consts[119]))
s=m.T0[bw].(func(*base.Module,int32)int32)(m,bv<<2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if s==0{goto A
}
bD= *_i32(a,uint32(d))
bE= *(*int32)(unsafe.Add(a,_consts[119]))
G=m.T0[bE].(func(*base.Module,int32)int32)(m,bD<<2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if G==0{goto B
}
bN= *_i32(a,uint32(d))
az=bN<<2
if az!=0{goto C
}
D:bO= *_i32(a,uint32(e))
if bO<=0{aq=ax
goto l
}
H=0
E:I=H<<2
aA=z+I
bP= *_i32(a,uint32(e)+8)
A= *_i32(a,uint32(bP+I))
f=0
if A==f{b=f
goto b
}
bQ= *_i32(a,uint32(A)+4)
if bQ!=9{goto F
}
aB=Fn15418(m,A)
a=m.M
if aB!=0{i=aB
goto m
}
aC= *_i32(a,uint32(A)+12)
if aC==0{b=f
goto b
}
i=aC
m:S= *_i32(a,uint32(i)+4)
if 18<uint32(S){b=f
goto b
}
aD=int32(1)<<(uint(S)%32)
if aD&408==0{goto G
}
U= *_i32(a,uint32(i)+40)
if U==0{b=f
goto b
}
aF=int32(*_u8(a,uint32(U)))
if aF==0{b=f
goto b
}
bS=int32(*_u8(a,uint32(U)+1))
K=bS<<8|aF
f: *_i32(a,uint32(aA))=K
bU= *_i32(a,uint32(d))
if 0<bU{goto H
}
I:a1=H+1
a2= *_i32(a,uint32(e))
if a1<a2{H=a1
goto E
}
am=a2
an=0
J:if am<=0{aq=an
goto l
}
ao=h
a4=0
a5=am
K:a6= *_i32(a,uint32(ao))
if a6!=0{goto L
}
ap=a5
M:a7=a4+1
if a7<ap{ao=ao+4
a4=a7
a5=ap
goto K
}
aq=an
l:a8= *_i32(a,uint32(d))
if 0<a8{goto N
}
O:cp= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[cp].(func(*base.Module,int32))(m,h)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[cr].(func(*base.Module,int32))(m,s)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[ct].(func(*base.Module,int32))(m,z)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[cv].(func(*base.Module,int32))(m,G)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
n=aq
goto d
u:bf= *_i32(a,uint32(d)+8)
bg= *_i32(a,uint32(e)+8)
Q=o
P:bh= *_i32(a,uint32(bg+Q<<2))
R=bf
au=at
Q:bi= *_i32(a,uint32(R))
if bi!=bh{goto R
}
return 1
S:aw=Q+1
if aw!=P{Q=aw
goto P
}
goto v
R:av=au-1
if av!=0{R=R+4
au=av
goto Q
}
goto S
a:return 0
w: *_i32(a,uint32(l0)+8)=15
F= *_i32(a,uint32(l0)+12)
if F==0{n=ax
goto d
}
bl= *_i32(a,uint32(F)+132)
bm= *_i32(a,uint32(F)+128)
Fn15147(m,bl,0,bm,12,F+136)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
return 0
x:Fn16138(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bs].(func(*base.Module,int32))(m,h)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
return 0
y:base.MemoryFill(m,h,int32(0),ay)
goto z
A:Fn16138(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bz].(func(*base.Module,int32))(m,z)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bB].(func(*base.Module,int32))(m,h)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
return 0
B:Fn16138(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bH].(func(*base.Module,int32))(m,z)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bJ].(func(*base.Module,int32))(m,h)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bL].(func(*base.Module,int32))(m,s)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
return 0
C:base.MemoryFill(m,s,int32(0),az)
goto D
n:ci= *_i32(a,uint32(e))
am=ci
an=a3
goto J
T:a3=y^l3
goto n
b:K=b
goto f
F:i=A
goto m
U:aG= *_i32(a,uint32(i)+12)
if aG==0{b=f
goto b
}
p=aG
t=f
u=2
o:aH= *_i32(a,uint32(p)+4)
if 1<uint32(aH-3){j=t
B=u
goto g
}
V= *_i32(a,uint32(p)+40)
if V==0{j=t
B=u
goto g
}
J=int32(*_u8(a,uint32(V)))
if J==0{j=t
B=u
goto g
}
if u==1{goto V
}
aI=int32(*_u8(a,uint32(V)+1))
if aI!=0{goto W
}
j=J
B=1
g:W= *_i32(a,uint32(p)+12)
if W==0{goto p
}
switch aH-5{case 0,9:goto p
default:}
bT= *_i32(a,uint32(W)+4)
if bT!=17{p=W
t=j
u=B
goto o
}
p:if p==i{b=j
goto b
}
X=p
X:aJ= *_i32(a,uint32(X)+24)
if aJ!=0{p=aJ
t=j
u=B
goto o
}
Y= *_i32(a,uint32(X)+20)
if Y==0{b=j
goto b
}
if Y!=i{X=Y
goto X
}
b=j
goto b
G:if aD&6!=0{goto U
}
if S!=18{b=f
goto b
}
T= *_i32(a,uint32(i)+8)
if T==0{b=f
goto b
}
aE=int32(*_u8(a,uint32(T)))
if aE==0{b=f
goto b
}
bR=int32(*_u8(a,uint32(T)+1))
K=bR<<8|aE
goto f
W:b=aI<<8|J
goto b
V:K=J<<8+t
goto f
H:Z=h+I
aK=0
q=aK
aL=aK
Y:if H!=0{goto Z
}
bW= *_i32(a,uint32(d)+8)
C= *_i32(a,uint32(bW+q))
g=0
if C==g{c=g
goto c
}
bX= *_i32(a,uint32(C)+4)
if bX!=9{goto aa
}
aM=Fn15418(m,C)
a=m.M
if aM!=0{k=aM
goto q
}
aN= *_i32(a,uint32(C)+12)
if aN==0{c=g
goto c
}
k=aN
q:aa= *_i32(a,uint32(k)+4)
if 18<uint32(aa){c=g
goto c
}
aO=int32(1)<<(uint(aa)%32)
if aO&408==0{goto ab
}
ac= *_i32(a,uint32(k)+40)
if ac==0{c=g
goto c
}
aQ=int32(*_u8(a,uint32(ac)))
if aQ==0{c=g
goto c
}
bZ=int32(*_u8(a,uint32(ac)+1))
E=bZ<<8|aQ
h: *_i32(a,uint32(q+G))=E
aV=E
ac:b1= *_i32(a,uint32(aA))
if aV!=b1{goto ad
}
b2= *_i32(a,uint32(Z))
if b2!=0{goto i
}
b3= *_i32(a,uint32(e)+8)
b4= *_i32(a,uint32(b3+I))
aW=Fn15408(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(Z))=aW
if aW!=0{goto i
}
*_i32(a,uint32(l0)+8)=15
N= *_i32(a,uint32(l0)+12)
if N==0{goto i
}
b6= *_i32(a,uint32(N)+132)
b7= *_i32(a,uint32(N)+128)
Fn15147(m,b6,0,b7,12,N+136)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
i:ah=q+s
aX= *_i32(a,uint32(ah))
if aX!=0{x=aX
goto j
}
b9= *_i32(a,uint32(d)+8)
ca= *_i32(a,uint32(b9+q))
ai=Fn15408(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(ah))=ai
if ai!=0{x=ai
goto j
}
*_i32(a,uint32(l0)+8)=15
O= *_i32(a,uint32(l0)+12)
if O==0{goto ae
}
cc= *_i32(a,uint32(O)+132)
cd= *_i32(a,uint32(O)+128)
Fn15147(m,cc,0,cd,12,O+136)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(ah))
x=cf
j:aj= *_i32(a,uint32(Z))
if aj==x{goto af
}
if aj==0{goto ag
}
if x==0{goto ah
}
ak=aj
al=x
ai:aY=int32(*_u8(a,uint32(ak)))
cg=int32(*_u8(a,uint32(al)))
if aY!=cg{goto aj
}
aZ=1
if aY!=0{ak=ak+aZ
al=al+aZ
goto ai
}
y=1
e:if y!=l3{goto T
}
ak:a0=aL+1
ch= *_i32(a,uint32(d))
if a0<ch{q=q+4
aL=a0
goto Y
}
goto I
Z:bV= *_i32(a,uint32(q+G))
aV=bV
goto ac
c:E=c
goto h
aa:k=C
goto q
al:aR= *_i32(a,uint32(k)+12)
if aR==0{c=g
goto c
}
r=aR
v=g
w=2
r:aS= *_i32(a,uint32(r)+4)
if 1<uint32(aS-3){l=v
D=w
goto k
}
ad= *_i32(a,uint32(r)+40)
if ad==0{l=v
D=w
goto k
}
L=int32(*_u8(a,uint32(ad)))
if L==0{l=v
D=w
goto k
}
if w==1{goto am
}
aT=int32(*_u8(a,uint32(ad)+1))
if aT!=0{goto an
}
l=L
D=1
k:ae= *_i32(a,uint32(r)+12)
if ae==0{goto s
}
switch aS-5{case 0,9:goto s
default:}
b0= *_i32(a,uint32(ae)+4)
if b0!=17{r=ae
v=l
w=D
goto r
}
s:if r==k{c=l
goto c
}
af=r
ao:aU= *_i32(a,uint32(af)+24)
if aU!=0{r=aU
v=l
w=D
goto r
}
ag= *_i32(a,uint32(af)+20)
if ag==0{c=l
goto c
}
if ag!=k{af=ag
goto ao
}
c=l
goto c
ab:if aO&6!=0{goto al
}
if aa!=18{c=g
goto c
}
ab= *_i32(a,uint32(k)+8)
if ab==0{c=g
goto c
}
aP=int32(*_u8(a,uint32(ab)))
if aP==0{c=g
goto c
}
bY=int32(*_u8(a,uint32(ab)+1))
E=bY<<8|aP
goto h
an:c=aT<<8|L
goto c
am:E=L<<8+v
goto h
ad:if l3==0{goto ak
}
a3=1
goto n
ae:x=0
goto j
af:y=1
goto e
ag:y=0
goto e
ah:y=0
goto e
aj:y=0
goto e
L:cj= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[cj].(func(*base.Module,int32))(m,a6)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(e))
ap=cl
goto M
N:ar=s
a9=0
ba=a8
ap:bb= *_i32(a,uint32(ar))
if bb!=0{goto aq
}
as=ba
ar:bc=a9+1
if bc<as{ar=ar+4
a9=bc
ba=as
goto ap
}
goto O
aq:cm= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[cm].(func(*base.Module,int32))(m,bb)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(d))
as=co
goto ar
}
func Fn16977(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,S,T,i,U,V,W,X,Y,Z,aa,ab,ac,ad,l,ae int32
var af,n,ag,ah,ai,aj,ak,al,am,o,j,an,p,d,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,q int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,r,s,aO,t,e,aP,aQ int32
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,u,a2,a3,v,a4 int32
var a5,k,a6,w,f,x,a7,a8,a9,y,z,ba,bb,bc,bd,be int32
var A,bf,bg,B,bh,bi,C,bj,D,E,g,bk,bl,bm,F,G int32
var H,bn,bo,I,h,bp,bq,br,J,K,L,bs,bt,N,bu,bv int32
var bw,O,c,P,bx,by,b int32
var bz,Q int64
_=bx
R=m.G0
S=m.G4
if R-S<65536{goto p
}
T=m.G0
i=T-16
m.G0=i
*_i32(a,uint32(l0)+180)=0
U= *_i32(a,uint32(l0)+116)
switch U-21{case 0:goto q
default:case 2:goto r
case 3:goto s
case 7:goto t
case 8:goto u
case 16:goto v
case 18:goto h
case 19:goto w
case 20:goto x
case 25:goto y
}
a:b=2
c:m.G0=i+16
return b
p:base.Wasm_trap_unreachable()
for{}
v: *(*int32)(unsafe.Add(a,_consts[15]))=0
A= *_i32(a,uint32(l0)+12)
bf= *_i32(a,uint32(A)+116)
bg=int32(*_u8(a,uint32(bf)+40))
if bg&8!=0{goto e
}
B= *_i32(a,uint32(A))
if B<772{goto e
}
if B==65536{goto e
}
bh=Fn16907(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if bh==1{goto e
}
C=4
if l0!=0{goto z
}
c=1
d:if c!=5{b=C
goto c
}
P= *(*int32)(unsafe.Add(a,_consts[15]))
if base.B2i32(P!=64)&base.B2i32(P!=15)!=0{b=C
goto c
}
*_i32(a,uint32(l0)+52)=1
goto a
y:bb=Fn16907(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
if bb!=1{goto A
}
bd=Fn16653(m,l0,1)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if bd!=0{goto a
}
b=0
goto c
x:a5= *_i32(a,uint32(l0)+952)
if a5!=0{goto a
}
k= *_i32(a,uint32(l0)+12)
a6= *_i32(a,uint32(k)+116)
w= *_i32(a,uint32(a6)+40)
f= *_i32(a,uint32(l0)+1952)
if f&1==0{goto f
}
if w&8!=0{goto g
}
if f&8==0{goto g
}
x= *_i32(a,uint32(k))
if x<772{goto g
}
if x==65536{goto g
}
a7= *_i32(a,uint32(l0)+2616)
if a7!=3{goto f
}
g:if f&4!=0{goto B
}
C:a9= *_i32(a,uint32(l0)+608)
y= *_i32(a,uint32(a9)+20)
if y&80!=0{goto f
}
if base.B2i32(y&4==0)|int32(uint32(f&2)>>1)!=0{goto a
}
f:if w&8!=0{goto i
}
z= *_i32(a,uint32(k))
if z<772{goto i
}
if z==65536{goto i
}
ba=int32(*_u8(a,uint32(l0)+2012))
if ba&1==0{goto a
}
i: *_i32(a,uint32(l0)+2260)=0
goto a
t:aZ= *_i32(a,uint32(l0)+2616)
if aZ==3{goto D
}
u= *_i32(a,uint32(l0)+12)
a2= *_i32(a,uint32(u)+116)
a3=int32(*_u8(a,uint32(a2)+40))
if a3&8!=0{goto j
}
v= *_i32(a,uint32(u))
if v<772{goto j
}
if v==65536{goto j
}
a4=int32(*_u8(a,uint32(l0)+2012))
if a4&1==0{goto a
}
j: *_i32(a,uint32(l0)+2260)=0
goto a
w:aM=Fn16907(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if aM!=1{goto E
}
r= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(r)+116)
aO=int32(*_u8(a,uint32(s)+40))
if aO&8!=0{goto a
}
t= *_i32(a,uint32(r))
if t<772{goto a
}
if t==65536{goto a
}
e=0
aP= *_i32(a,uint32(s)+4)
aQ=m.T0[aP].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l0+1144,l0+1080,e,i+12)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if aQ==0{b=e
goto c
}
aS=Fn16650(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if aS==0{b=e
goto c
}
aU= *_i32(a,uint32(l0)+12)
aV= *_i32(a,uint32(aU)+116)
aW= *_i32(a,uint32(aV)+8)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,l0,290)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX!=0{goto a
}
b=e
goto c
u:aK=Fn16907(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if aK==1{goto a
}
b=4
goto c
h:ak= *_i32(a,uint32(l0)+1856)
if ak==1{goto F
}
o= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(o)+116)
an=int32(*_u8(a,uint32(j)+40))
if an&8!=0{goto k
}
p= *_i32(a,uint32(o))
if p<772{goto k
}
if p==65536{goto k
}
d=0
ao= *_i32(a,uint32(j))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap==0{b=d
goto c
}
ar=Fn16649(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar==0{b=d
goto c
}
at= *_i32(a,uint32(l0)+12)
au= *_i32(a,uint32(at)+116)
av= *_i32(a,uint32(au)+8)
aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,l0,162)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw==0{b=d
goto c
}
ay= *_i32(a,uint32(l0)+2232)
if ay!=2{goto G
}
H:aE= *_i32(a,uint32(l0)+2720)
q= *_i32(a,uint32(aE)+52)
if q==0{goto a
}
aF= *_i32(a,uint32(l0)+2728)
m.T0[q].(func(*base.Module,int32,int32))(m,aF,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
goto a
s:l= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(l)+116)
af=int32(*_u8(a,uint32(ae)+40))
if af&8!=0{goto a
}
n= *_i32(a,uint32(l))
if n<772{goto a
}
if n==65536{goto a
}
bz= *_i64(a,uint32(l0)+2008)
Q=bz&1048576
ag= *_i32(a,uint32(l0)+1856)
if ag==1{goto I
}
if Q==0{goto h
}
aj= *_i32(a,uint32(l0)+1856)
if aj!=2{goto a
}
goto h
r:Z=Fn16907(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z!=1{goto J
}
ab= *_i32(a,uint32(l0)+36)
if ab==256{goto m
}
ac=Fn16314(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac!=0{goto m
}
b=0
goto c
q:V=Fn16907(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V!=1{goto K
}
X=Fn16314(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X!=0{goto a
}
b=0
goto c
b:return 0
K:b=4
goto c
J:b=4
goto c
m: *_i32(a,uint32(l0)+2032)=1
goto a
I:if Q!=0{goto a
}
ah=Fn16907(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==1{goto a
}
b=4
goto c
F:al=Fn16907(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al!=0{goto a
}
b=4
goto c
k:aH= *_i32(a,uint32(j)+8)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,l0,34)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if aI!=0{goto a
}
b=0
goto c
G:az= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(az)+116)
aB= *_i32(a,uint32(aA)+8)
aC=m.T0[aB].(func(*base.Module,int32,int32)int32)(m,l0,161)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC==0{b=d
goto c
}
goto H
E:b=4
goto c
D:a0=Fn16907(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0==1{goto a
}
b=4
goto c
B:a8= *_i32(a,uint32(l0)+2632)
if 0<a8{goto f
}
goto C
A:b=4
goto c
e:bx=Fn17935(m)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
goto a
z:bj= *_i32(a,uint32(l0))
if bj!=0{goto L
}
D= *_i32(a,uint32(l0)+124)
switch D-1{case 0:O=D
goto n
case 1:goto l
default:}
E= *_i32(a,uint32(l0)+52)
if E==3{goto M
}
I=E
N:if I==2{goto O
}
P:bt= *_i32(a,uint32(l0)+52)
N=bt-4
if uint32(N)<5{goto Q
}
o:bu=int32(*_u8(a,uint32(l0)+72))
if bu&2==0{goto l
}
bv= *_i32(a,uint32(l0)+304)
if bv!=0{goto l
}
c=6
goto d
n:c=O
goto d
L:c=1
goto d
Q:bw=int32(*_u8(a,uint32(N)+uint32(_consts[121])))
O=bw
goto n
l:c=5
goto d
M:g= *_i32(a,uint32(l0)+40)
bk=Fn17203(m,g,1)
a=m.M
if bk!=0{goto R
}
bl=Fn17203(m,g,2)
a=m.M
if bl!=0{goto S
}
bm=Fn17203(m,g,4)
a=m.M
if bm!=0{goto T
}
bn= *_i32(a,uint32(l0))
if bn!=0{goto o
}
bo= *_i32(a,uint32(l0)+52)
I=bo
goto N
R:c=2
goto d
S:c=3
goto d
T:F= *_i32(a,uint32(g)+32)
if F==3{goto U
}
G=5
V:if F==2{goto W
}
H=G
X:c=H
goto d
U:G=8
goto V
W:H=7
goto X
O:h= *_i32(a,uint32(l0)+44)
bp=Fn17203(m,h,2)
a=m.M
if bp!=0{goto Y
}
bq=Fn17203(m,h,1)
a=m.M
if bq!=0{goto Z
}
br=Fn17203(m,h,4)
a=m.M
if br!=0{goto aa
}
bs= *_i32(a,uint32(l0))
if bs!=0{goto o
}
goto P
Y:c=3
goto d
Z:c=2
goto d
aa:J= *_i32(a,uint32(h)+32)
if J==3{goto ab
}
K=5
ac:if J==2{goto ad
}
L=K
ae:c=L
goto d
ab:K=8
goto ac
ad:L=7
goto ae
}
func Fn17542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,R,k,s,S,T,U,D,V,b,W,X,Y,E,Z,t int32
var aa,ab,F,ac,ad,ae,G,af,ag,u,ah,ai,n,aj,ak,al int32
var H,am,I,an,ao,ap,aq,ar,as,at,J,au,av,aw,ax,ay int32
var az,aA,aB,aC,v,aD,aE,w,c,o,d,aF,r,aG,aH,aI int32
var x,aJ,K,aK,aL,aM,L,aN,aO,y,aP,aQ,aR,N,aS,p int32
var aT,aU,aV,aW,aX,e,f,g,aY,aZ,O,a0,P,a1,a2,a3 int32
var z,a4,a5,A,a6,q,a7,a8,a9,B,ba,bb,bc,bd,be,bf int32
var bg,C,bh,bi,h,i,j,bj,bk,bl,Q int32
_,_=av,az
l=0
R=m.G0
k=R-32
m.G0=k
*_i32(a,uint32(k)+28)=l2
s=Fn18073(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if s==0{goto i
}
b=Fn17099(m,24146952)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto j
}
t= *_i32(a,uint32(b)+4)
aa=Fn19055(m,s)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(t))=aa
F=Fn17099(m,24126376)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(t)+4)=F
if F==0{goto k
}
if l0==0{goto l
}
ag= *_i32(a,uint32(l0)+12)
u=ag
m:if u<=0{goto d
}
ah=Fn19282(m,l3,k,u,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if 0<ah{goto d
}
h=0
i=l
j=b
b:Fn18030(m,h)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17094(m,j,24146952)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17140(m,i)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Q=0
n:m.G0=k+32
return Q
e:h=l
i=l
j=0
goto b
a:return 0
i:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9135253,64,8429338)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
D=0
Fn17930(m,13,108,D,D)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto e
j:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9135253,69,8429338)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
E=0
Fn17930(m,13,524301,E,E)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
k:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9135253,77,8429338)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
G=0
Fn17930(m,13,524301,G,G)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h=0
i=l
j=b
goto b
d:n=Fn18029(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if n==0{goto o
}
I=0
an=Fn18031(m,n,l0,I,k,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{h=n
i=l
j=b
goto b
}
ap= *_i32(a,uint32(t)+4)
aq=Fn18066(m,n,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq<=0{goto p
}
av=Fn17932(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if l2!= -1{goto f
}
ax=Fn18045(m,n,7,0,k+28)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if 0<ax{goto f
}
*_i32(a,uint32(k)+28)=799
f:az=Fn17933(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn18030(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if s==37{goto q
}
v= -1
r:aD= *_i32(a,uint32(b))
Fn17140(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
w= *_i32(a,uint32(k)+28)
c=0
o=524301
d=Fn17099(m,24147032)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if d==0{e=c
f=o
g=189
goto c
}
r=Fn17054(m,4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if r==0{e=c
f=o
g=193
goto c
}
aH= *_i32(a,uint32(d))
*_i32(a,uint32(aH)+4)=r
aI= *_i32(a,uint32(d))
*_i32(a,uint32(aI))=4
x=Fn18826(m,16,9135253,206)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(r)+8)=x
if x==0{P=c
goto s
}
K=16
*_i32(a,uint32(r))=K
aK=Fn19282(m,l3,x,K,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK<=0{goto t
}
aM= *_i32(a,uint32(d)+4)
if l1<=0{goto u
}
L=l1
v:aN=Fn17000(m,aM,L)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{e=c
f=o
g=222
goto c
}
if v<=0{goto g
}
y=Fn17054(m,2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(d)+8)=y
if y==0{e=c
f=o
g=230
goto c
}
aQ=Fn17000(m,y,v)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto g
}
e=c
f=o
g=234
c:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9135253,g,8429631)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
O=0
Fn17930(m,13,f,O,O)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
P=e
s:Fn17094(m,d,24147032)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17140(m,P)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
z=0
w: *_i32(a,uint32(b))=z
if z==0{goto x
}
q=Fn17099(m,24126696)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if q==0{goto y
}
bb=Fn19055(m,161)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(q))=bb
bd=Fn17039(m,24146952,b,q+4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto z
}
Fn17094(m,b,24146952)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Q=q
goto n
l:u=0
goto m
o:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9135253,92,8429338)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
H=0
Fn17930(m,13,524294,H,H)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h=0
i=l
j=b
goto b
p:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9135253,100,8429338)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
J=0
Fn17930(m,13,114,J,J)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
h=n
i=l
j=b
goto b
q:aC= *_i32(a,uint32(l0)+8)
v=aC
goto r
A:Fn17094(m,d,24147032)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
z=p
goto w
t:e=c
f=524324
g=214
goto c
u:L=2048
goto v
g:if w<=0{goto h
}
if w==163{goto h
}
N=Fn17142(m,w,5,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(d)+12)=N
if N==0{e=c
f=524299
g=243
goto c
}
h:p=Fn17099(m,24126696)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if p==0{goto B
}
aU=Fn19055(m,69)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(p))=aU
aW=Fn17039(m,24147032,d,p+4)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto A
}
e=p
f=o
g=262
goto c
B:e=c
f=524299
g=252
goto c
x:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9135253,130,8429338)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
A=0
Fn17930(m,13,524301,A,A)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
h=0
i=A
j=b
goto b
y:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9135253,137,8429338)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
B=0
Fn17930(m,13,524299,B,B)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h=0
i=B
j=b
goto b
z:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9135253,147,8429338)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
C=0
Fn17930(m,13,524301,C,C)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
h=C
i=q
j=b
goto b
}
func Fn17804(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,aU,l,W,n,aV,aW,X,aX,aY,aZ,Y,a0,u,Z,aa int32
var a1,v,a2,a3,ab,a4,i,a5,a6,a7,w,a8,a9,ba,d,bb int32
var bc,ac,bd,be,ad,bf,bg,b,bh,c,bi,bj,bk,ae,bl,k int32
var bm,bn,af,bo,x,y,z,bp,ag,bq,A,r,ah,ai,aj,B int32
var ak,al,C,D,am,an,E,F,ao,G,H,ap,I,J,aq,ar int32
var as,at,au,av,aw,ax,br,K,ay,az,L,aA,N,O,aB,P int32
var Q,aC,R,S,aD,aE,o,bs,s,bt,bu,bv,bw,T,bx,by int32
var bz,bA,bB,U,bC,p,V,aF,t,bD,bE,bF,bG,aG,bH,bI int32
var bJ,bK,bL,bM,bN,aH,bO,aI,j,aJ,bP,bQ,bR,bS,bT,bU int32
var bV,bW,bX,aK,bY,bZ,b0,b1,b2,aL,b3,b4,b5,b6,b7,b8 int32
var b9,ca,cb,aM,cc,cd,ce,cf,aN,cg,aO,ch,ci,aP,cj,e int32
var f,g,ck,aQ,aR,aS,aT,cl,cm,cn,q int32
h=0
aU=m.G0
l=aU-16
m.G0=l
*_i32(a,uint32(l)+12)=h
W= *_i32(a,uint32(l4)+16)
n= *_i32(a,uint32(l4)+8)
if n==h{goto h
}
if W==0{goto i
}
u=0
Z= *_i32(a,uint32(l4)+8)
if Z==u{v=u
goto d
}
aa= *_i32(a,uint32(Z))
if aa==0{v=u
goto d
}
a1= *_i32(a,uint32(aa))
v=int32(uint32(a1^-1)>>2)&1
d:if v==0{goto j
}
i=Fn17704(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if i==0{goto k
}
a9=Fn17308(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(i))=a9
d=Fn17308(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(i)+4)=d
bc= *_i32(a,uint32(i))
if d!=0{goto l
}
ac=0
m:if ac==0{goto n
}
bg= *_i32(a,uint32(l4)+44)
b=Fn17281(m,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if b!=0{goto o
}
p:Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17929(m,9127215,313,8860432)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
ae=0
Fn17930(m,16,524291,ae,ae)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
e=h
f=b
g=0
b:Fn17705(m,i)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
aQ=0
aR=e
aS=f
aT=g
q:Fn17285(m,aS)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn17305(m,aT)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn17305(m,aR)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
q=aQ
c:m.G0=l+16
return q
h:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9127215,285,8860432)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
X=0
Fn17930(m,16,786690,X,X)
a=m.M
aX=m.ExcPending
if aX==0{q=h
goto c
}
a:return 0
i:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9127215,289,8860432)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Y=0
Fn17930(m,16,125,Y,Y)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
q=h
goto c
j:Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9127215,294,8860432)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ab=0
Fn17930(m,16,159,ab,ab)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
q=h
goto c
k:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9127215,300,8860432)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
w=0
Fn17930(m,16,524330,w,w)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
q=w
goto c
l:ac=bc
goto m
n:Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9127215,306,8860432)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ad=0
Fn17930(m,16,524291,ad,ad)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
e=h
f=h
g=h
goto b
r:k= *_i32(a,uint32(n)+8)
if k==0{goto s
}
x=0
y= *_i32(a,uint32(k)+4)
z=y-1
bp=int32(*_u8(a,uint32(k)+16))
if bp&4!=0{goto t
}
if y==0{goto u
}
br= *_i32(a,uint32(k))
K= *_i32(a,uint32(br+z<<2))
ay=0
az=16
L=int32(uint32(K)>>(uint(az)%32))
if L!=0{goto v
}
aA=ay
w:if L!=0{goto x
}
N=K
y:O=int32(uint32(N)>>8)
if O!=0{goto z
}
aB=0
A:if O!=0{goto B
}
P=N
C:Q=int32(uint32(P)>>4)
if Q!=0{goto D
}
aC=0
E:if Q!=0{goto F
}
R=P
G:S=int32(uint32(R)>>2)
if S!=0{goto H
}
aD=0
I:if S!=0{goto J
}
aE=R
K:o=z<<5|base.B2i32(K!=ay)|aA|aB|aC|aD+base.B2i32(1<uint32(aE))
e:if o<l1<<3{goto L
}
s=l1
M:bt=Fn17317(m,l0,s,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{goto N
}
if s<<3<=o{goto f
}
by=Fn17389(m,c,c,8-o&7)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{goto f
}
Fn17928(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn17929(m,9127215,334,8860432)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
U=0
Fn17930(m,16,524291,U,U)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
e=U
f=b
g=c
goto b
o:c=Fn17308(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if c!=0{goto r
}
goto p
s:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9127215,318,8860432)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
af=0
Fn17930(m,16,524304,af,af)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
e=h
f=b
g=c
goto b
t:ag= *_i32(a,uint32(k)+8)
if 0<ag{goto O
}
aw=x
P:if y!=0{goto Q
}
ax=0
R:o=ax
goto e
O:bq= *_i32(a,uint32(k))
A=bq
r=z
ah=x
ai=ag
aj=x
S:if r!=0{goto T
}
B= -1
U:ak=0
al=16
C= *_i32(a,uint32(A))
D=int32(uint32(C)>>(uint(al)%32))
if D!=0{goto V
}
am=ak
W:an=0
if D!=0{goto X
}
E=C
Y:F=int32(uint32(E)>>8)
if F!=0{goto Z
}
ao=an
aa:if F!=0{goto ab
}
G=E
ac:H=int32(uint32(G)>>4)
if H!=0{goto ad
}
ap=0
ae:if H!=0{goto af
}
I=G
ag:J=int32(uint32(I)>>2)
if J!=0{goto ah
}
aq=0
ai:if J!=0{goto aj
}
ar=I
ak:if r!=0{goto al
}
as=am|base.B2i32(C!=an)|ao|ap|aq+base.B2i32(1<uint32(ar))
am:at=(B^-1)&32+ah+as
au=1
av=ai-au
if av!=0{A=A+4
r=r-au
ah=at
ai=av
aj=B
goto S
}
aw=at
goto P
T:B=aj
goto U
V:am=al
goto W
X:E=D
goto Y
Z:ao=8
goto aa
ab:G=F
goto ac
ad:ap=4
goto ae
af:I=H
goto ag
ah:aq=2
goto ai
aj:ar=J
goto ak
al:as=ak
goto am
Q:ax=aw
goto R
u:o=0
goto e
v:aA=az
goto w
x:N=L
goto y
z:aB=8
goto A
B:P=O
goto C
D:aC=4
goto E
F:R=Q
goto G
H:aD=2
goto I
J:aE=S
goto K
L:bs=base.I32_div_s(o+7,int32(8))
s=bs
goto M
N:Fn17928(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn17929(m,9127215,329,8860432)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
T=0
Fn17930(m,16,524291,T,T)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
e=T
f=b
g=c
goto b
f:p=0
V=p
aF=10
an:if base.B2i32(l2==p)|base.B2i32(l3==p)!=0{goto ao
}
bJ= *_i32(a,uint32(i))
bK=Fn17312(m,bJ,l3)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{j=V
aJ=l2
goto g
}
Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9127215,348,8860432)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aH=0
Fn17930(m,16,524291,aH,aH)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
e=V
f=b
g=c
goto b
ap:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9127215,390,8860432)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aP=0
Fn17930(m,16,176,aP,aP)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
e=j
f=b
g=c
goto b
g:bP= *_i32(a,uint32(i))
bQ= *_i32(a,uint32(n)+92)
bR=Fn17371(m,d,bP,bQ,b)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!=0{goto aq
}
ar:Fn17928(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17929(m,9127215,362,8860432)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aK=0
Fn17930(m,16,524291,aK,aK)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
e=j
f=b
g=c
goto b
as:aI= *_i32(a,uint32(l)+12)
j=aI
aJ=aI
goto g
ao:t=0
bD=Fn17802(m,l4,b,l+12,i,l0,s,t,t,t,t)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto as
}
Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9127215,341,8860432)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
aG=0
Fn17930(m,16,524330,aG,aG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l)+12)
e=bI
f=b
g=c
goto b
at:bZ=Fn17354(m,d,d,c,k)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{goto au
}
b4= *_i32(a,uint32(n)+92)
b5=Fn17371(m,d,d,b4,b)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=0{goto av
}
aw:Fn17928(m)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn17929(m,9127215,375,8860432)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aM=0
Fn17930(m,16,524291,aM,aM)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
e=j
f=b
g=c
goto b
aq:bT= *_i32(a,uint32(n)+92)
bU=Fn17367(m,d,d,W,bT,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU!=0{goto at
}
goto ar
au:Fn17928(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17929(m,9127215,366,8860432)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aL=0
Fn17930(m,16,524291,aL,aL)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
e=j
f=b
g=c
goto b
ax:cd= *_i32(a,uint32(d)+4)
if base.B2i32(cd==0)==0{aQ=i
aR=j
aS=b
aT=c
goto q
}
if base.B2i32(l2!=p)&base.B2i32(l3!=p)!=0{goto ay
}
aO=aF-1
if aO!=0{V=j
aF=aO
goto an
}
goto ap
av:b7= *_i32(a,uint32(n)+92)
b8=Fn17366(m,d,d,aJ,b7,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{goto ax
}
goto aw
ay:Fn17928(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn17929(m,9127215,385,8860432)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aN=0
Fn17930(m,16,157,aN,aN)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
e=j
f=b
g=c
goto b
}
func Fn17864(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,bg,bh,bi,b,c,G,bj,bk,aj,bl,bm,o,bn,ak,al int32
var bo,H,w,bp,bq,br,p,bs,s,bt,bu,am,bv,bw,bx,by int32
var bz,an,I,ao,bA,ap,aq,t,u,bB,bC,bD,q,bE,ar,J int32
var as,bF,at,au,K,bG,bH,av,L,aw,bI,ax,ay,N,bJ,bK int32
var az,O,aA,bL,aB,aC,P,bM,bN,aD,x,Q,bO,R,bP,aE int32
var aF,bQ,aG,bR,y,S,bS,T,bT,aH,aI,bU,aJ,bV,z,U int32
var bW,V,bX,aK,aL,bY,aM,bZ,b0,b1,aN,A,W,b2,X,b3 int32
var aO,aP,b4,aQ,g,h,r,b5,aR,Y,b6,b7,b8,aS,b9,n int32
var ca,cb,cc,aT,cd,aU,Z,i,j,aa,B,ce,cf,cg,f,ch int32
var ci,cj,ck,ab,v,ac,aV,aW,C,ad,cl,ae,cm,aX,aY,cn int32
var aZ,co,cp,a0,cq,cr,a1,D,af,cs,ag,ct,a2,a3,cu,a4 int32
var a5,cv,cw,cx,E,ah,cy,ai,cz,a6,a7,cA,a8,cB,cC,a9 int32
var cD,cE,cF,cG,cH,cI,cJ,ba,cK,cL,F,cM,cN,bb,cO,cP int32
var bc,cQ,cR,cS,cT,cU,k,bd,be,d,e,cV,cW,cX,cY,cZ int32
var bf int64
_,_,_,_,_,_=cB,cF,cQ,cS,cV,cY
l=0
bg=m.G0
bh=m.G4
if bg-bh<65536{goto q
}
bi=m.G0
b=bi-32
m.G0=b
c= *_i32(a,uint32(l1))
G=0
*_i32(a,uint32(b)+8)=G
*_i32(a,uint32(b)+4)=G
bj= *_i32(a,uint32(c))
bk=int32(*_u8(a,uint32(l1)+16))
aj=1
bl=bk|aj
*_u8(a,uint32(l1)+16)=uint8(bl)
bf=0
*_i64(a,uint32(b)+24)=bf
*_i32(a,uint32(b)+12)=c
*_i64(a,uint32(b)+16)=bf
bm= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+24)=bm+aj
o= *_i32(a,uint32(c)+12)
if l0==G{goto r
}
H= *_i32(a,uint32(l1)+8)
w=0
if o==w{p=w
goto f
}
if H<0{p=w
goto f
}
bp= *_i32(a,uint32(o))
if bp<=H{p=w
goto f
}
bq= *_i32(a,uint32(o)+4)
br= *_i32(a,uint32(bq+H<<2))
p=br
f:if p!=0{goto s
}
s=l
t:bt=int32(*_u8(a,uint32(l1)+16))
bu=bt&253
*_u8(a,uint32(l1)+16)=uint8(bu)
am= *_i32(a,uint32(c)+16)
if am==0{goto j
}
bv= *_i32(a,uint32(c)+24)
bw=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,p,l0,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw<=0{goto j
}
by=int32(*_u8(a,uint32(l1)+16))
bz=by|2
*_u8(a,uint32(l1)+16)=uint8(bz)
d=1
e=l
b:cV=Fn17853(m,e)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(b)+16)
cY=Fn17198(m,cX)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(c))=bj
m.G0=b+32
return d
q:base.Wasm_trap_unreachable()
for{}
c:d=0
e=l
goto b
e:b5= *_i32(a,uint32(l1)+8)
if b5==0{goto c
}
aR=0
Y=Fn17205(m,h,133,aR,aR)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if Y<0{goto u
}
n=Fn17854(m,h)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if n==0{goto v
}
aU= *_i32(a,uint32(l1)+8)
if aU<=0{goto w
}
Z=aU+1
i=g
x:j=0
aa= *_i32(a,uint32(c)+12)
B=Z-2
if aa==j{f=j
goto g
}
if B<0{f=j
goto g
}
ce= *_i32(a,uint32(aa))
if ce<=B{f=j
goto g
}
cf= *_i32(a,uint32(aa)+4)
cg= *_i32(a,uint32(cf+B<<2))
f=cg
g:if f!=0{goto y
}
ab=j
v=j
ac=j
aV=j
z:if r==0{goto A
}
co=Fn17886(m,r,ab,f+16)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co==0{k=i
goto d
}
k:a0= *_i32(a,uint32(b)+8)
if a0!=0{goto B
}
C:a1= *_i32(a,uint32(b)+4)
if a1!=0{goto D
}
E:a5=int32(*_u8(a,uint32(l1)+16))
if a5&4!=0{goto h
}
cv= *_i32(a,uint32(c)+4)
if cv==0{goto h
}
if v==0{goto h
}
cw=a5|4
*_u8(a,uint32(l1)+16)=uint8(cw)
cx= *_i32(a,uint32(c)+4)
E=v
ah=cx
F:cy=int32(*_i8(a,uint32(E)))
ai=Fn18778(m,cy)
a=m.M
cz=int32(*_i8(a,uint32(ah)))
a6=Fn18778(m,cz)
a=m.M
if ai!=a6{a8=a6
goto G
}
a7=1
cA=int32(*_u8(a,uint32(E)))
if cA!=0{E=E+a7
ah=ah+a7
goto F
}
a8=ai
G:if ai-a8!=0{k=i
goto d
}
h:cB=Fn17205(m,h,128,Y,0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
a9=0
cD=Fn17205(m,h,133,a9,a9)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!=Y{d=i
e=n
goto b
}
cF=Fn17932(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=int32(*_u8(a,uint32(b)+28))
cI=int32(*_u8(a,uint32(l1)+16))
cJ=cH&251|cI&4
*_u8(a,uint32(b)+28)=uint8(cJ)
*_i32(a,uint32(b)+20)=B
ba= *_i32(a,uint32(b)+12)
cK= *_i32(a,uint32(ba)+8)
cL= *_i32(a,uint32(ac)+52)
F=m.T0[cL].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,aV,n,cK,11248,b+12,11249,ba+28)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=int32(*_u8(a,uint32(b)+28))
bb=cN&2
cO=int32(*_u8(a,uint32(l1)+16))
cP=bb|cO&253
*_u8(a,uint32(l1)+16)=uint8(cP)
if bb!=0{goto H
}
bc=F
I:if bc==0{goto J
}
cS=Fn17933(m)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU=int32(*_u8(a,uint32(b)+28))
if cU&1!=0{d=F
e=n
goto b
}
k=F
d:bd=1
be=Z-bd
if uint32(bd)<uint32(be){Z=be
i=k
goto x
}
d=k
e=n
goto b
r:if o!=0{goto K
}
al=0
L: *_i32(a,uint32(l1)+8)=al
bo= *_i32(a,uint32(l1)+4)
g=l
h=bo
r=l
goto e
K:if o==0{goto M
}
bn= *_i32(a,uint32(o))
ak=bn
N:al=ak
goto L
M:ak= -1
goto N
s:bs= *_i32(a,uint32(p))
s=bs
goto t
j:if l0==0{goto l
}
an= *_i32(a,uint32(l0))
if an==0{goto l
}
I=l0
ao=an
O:bA=Fn37990(m,9147760,ao)
a=m.M
if bA==0{goto P
}
ap=I+20
aq= *_i32(a,uint32(ap))
if aq!=0{I=ap
ao=aq
goto O
}
l:t=0
Q:if t==0{goto c
}
u=0
bB= *_i32(a,uint32(t)+4)
if bB!=5{d=u
e=l
goto b
}
bC= *_i32(a,uint32(t)+8)
bD= *_i32(a,uint32(t)+12)
q=Fn17258(m,bC,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(b)+16)=q
if q==0{goto c
}
if l0==0{goto m
}
ar= *_i32(a,uint32(l0))
if ar==0{goto m
}
J=l0
as=ar
R:bF=Fn37990(m,8916780,as)
a=m.M
if bF==0{goto S
}
at=J+20
au= *_i32(a,uint32(at))
if au!=0{J=at
as=au
goto R
}
m:K=0
T:if K!=0{goto U
}
V:if l0==0{goto n
}
av= *_i32(a,uint32(l0))
if av==0{goto n
}
L=l0
aw=av
W:bI=Fn37990(m,8908572,aw)
a=m.M
if bI==0{goto X
}
ax=L+20
ay= *_i32(a,uint32(ax))
if ay!=0{L=ax
aw=ay
goto W
}
n:N=0
Y:if N!=0{goto Z
}
aa:if l0==0{goto o
}
az= *_i32(a,uint32(l0))
if az==0{goto o
}
O=l0
aA=az
ab:bL=Fn37990(m,8916609,aA)
a=m.M
if bL==0{goto ac
}
aB=O+20
aC= *_i32(a,uint32(aB))
if aC!=0{O=aB
aA=aC
goto ab
}
o:P=0
ad:if P==0{goto i
}
bM=Fn18929(m,P,c)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==0{goto c
}
aD= *_i32(a,uint32(c)+4)
if aD==0{goto i
}
x=aD
Q=8705029
ae:bO=int32(*_i8(a,uint32(x)))
R=Fn18778(m,bO)
a=m.M
bP=int32(*_i8(a,uint32(Q)))
aE=Fn18778(m,bP)
a=m.M
if R!=aE{aG=aE
goto af
}
aF=1
bQ=int32(*_u8(a,uint32(x)))
if bQ!=0{x=x+aF
Q=Q+aF
goto ae
}
aG=R
af:if R-aG==0{goto p
}
bR= *_i32(a,uint32(b)+4)
y=bR
S=8704223
ag:bS=int32(*_i8(a,uint32(y)))
T=Fn18778(m,bS)
a=m.M
bT=int32(*_i8(a,uint32(S)))
aH=Fn18778(m,bT)
a=m.M
if T!=aH{aJ=aH
goto ah
}
aI=1
bU=int32(*_u8(a,uint32(y)))
if bU!=0{y=y+aI
S=S+aI
goto ag
}
aJ=T
ah:if T-aJ==0{goto p
}
bV= *_i32(a,uint32(c)+4)
z=bV
U=8704223
ai:bW=int32(*_i8(a,uint32(z)))
V=Fn18778(m,bW)
a=m.M
bX=int32(*_i8(a,uint32(U)))
aK=Fn18778(m,bX)
a=m.M
if V!=aK{aM=aK
goto aj
}
aL=1
bY=int32(*_u8(a,uint32(z)))
if bY!=0{z=z+aL
U=U+aL
goto ai
}
aM=V
aj:if V-aM!=0{goto i
}
p:bZ=int32(*_u8(a,uint32(l1)+16))
b0=bZ|4
*_u8(a,uint32(l1)+16)=uint8(b0)
i:b1= *_i32(a,uint32(b)+8)
if b1==0{g=u
h=q
r=s
goto e
}
aN= *_i32(a,uint32(b)+4)
if aN==0{g=u
h=q
r=s
goto e
}
A=aN
W=9115272
ak:b2=int32(*_i8(a,uint32(A)))
X=Fn18778(m,b2)
a=m.M
b3=int32(*_i8(a,uint32(W)))
aO=Fn18778(m,b3)
a=m.M
if X!=aO{aQ=aO
goto al
}
aP=1
b4=int32(*_u8(a,uint32(A)))
if b4!=0{A=A+aP
W=W+aP
goto ak
}
aQ=X
al:if X-aQ!=0{g=u
h=q
r=s
goto e
}
*_i32(a,uint32(b)+4)=0
g=u
h=q
r=s
goto e
a:return 0
P:t=I
goto Q
S:K=J
goto T
U:bG=Fn18929(m,K,b+8)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto c
}
goto V
X:N=L
goto Y
Z:bJ=Fn18929(m,N,b+4)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto c
}
goto aa
ac:P=O
goto ad
u:Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9133673,1009,8546302)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aS=0
Fn17930(m,60,524320,aS,aS)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
d=g
e=l
goto b
v:Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9133673,1014,8546302)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
aT=0
Fn17930(m,60,524320,aT,aT)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
d=g
e=0
goto b
w:d=g
e=n
goto b
y:ch= *_i32(a,uint32(f)+12)
ci= *_i32(a,uint32(f)+4)
cj= *_i32(a,uint32(f))
ck= *_i32(a,uint32(f)+8)
ab=ck
v=ch
ac=cj
aV=ci
goto z
A:aW= *_i32(a,uint32(c))
if aW==0{goto k
}
C=aW
ad=ab
am:cl=int32(*_i8(a,uint32(C)))
ae=Fn18778(m,cl)
a=m.M
cm=int32(*_i8(a,uint32(ad)))
aX=Fn18778(m,cm)
a=m.M
if ae!=aX{aZ=aX
goto an
}
aY=1
cn=int32(*_u8(a,uint32(C)))
if cn!=0{C=C+aY
ad=ad+aY
goto am
}
aZ=ae
an:if ae-aZ==0{goto k
}
k=i
goto d
B:cq=Fn17885(m,ac,a0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq==0{k=i
goto d
}
goto C
D:if v==0{k=i
goto d
}
D=a1
af=v
ao:cs=int32(*_i8(a,uint32(D)))
ag=Fn18778(m,cs)
a=m.M
ct=int32(*_i8(a,uint32(af)))
a2=Fn18778(m,ct)
a=m.M
if ag!=a2{a4=a2
goto ap
}
a3=1
cu=int32(*_u8(a,uint32(D)))
if cu!=0{D=D+a3
af=af+a3
goto ao
}
a4=ag
ap:if ag-a4!=0{k=i
goto d
}
goto E
H:bc=0
goto I
J:cQ=Fn17935(m)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
d=F
e=n
goto b
}
func Fn21027(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,aa,ab,p,C,ac,b,D,ad,e,E,ae,n,af,F,G int32
var H,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,f,at int32
var t,au,I,av,aw,ax,ay,az,aA,u,J,o,v,w,c,x int32
var aB,q,aC,K,L,N,y,aD,z,aE,aF,aG,aH,aI,O,r int32
var P,aJ,Q,R,S,i,T,aK,U,aL,A,V,W,aM,s,aN int32
var aO,X,g,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,Y,B,aZ int32
var a0,a1,a2,a3,Z,a4,a5,j,h,k,a6,a7,a8,l,a9 int32
d=0
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(l2)+260)
p= *_i32(a,uint32(ab)+12)
C= *_i32(a,uint32(l2))
ac=m.G0
b=ac-80
m.G0=b
*_i32(a,uint32(b)+76)=aa
*_i32(a,uint32(b)+68)=d
D=p-1454
if uint32(D)<=2{goto k
}
e=d
l:if e==0{l=d
goto d
}
E=p-1454
if 2<uint32(E){l=d
goto d
}
ae= *_i32(a,uint32(E<<2)+uint32(_consts[122]))
n=Fn17069(m,b+76,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if n==0{l=d
goto d
}
F=0
G=b+72
H=b+68
if G!=0{goto m
}
n:if H!=0{goto o
}
p:al= *_i32(a,uint32(b)+68)
am= *_i32(a,uint32(al))
an=Fn19065(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=p{j=F
h=d
k=d
goto c
}
ap=Fn22821(m,C,8543211,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(e))
as= *_i32(a,uint32(ae)+4)
f=Fn21467(m,ar,as,8452663,ap)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if f==0{j=F
h=d
k=d
goto c
}
t=b+60
au= *_i32(a,uint32(b)+68)
if t==0{goto f
}
I= *_i32(a,uint32(au)+4)
if I==0{goto q
}
av= *_i32(a,uint32(I))
*_i32(a,uint32(t))=av
f:aw= *_i32(a,uint32(b)+60)
if aw!= -1{goto r
}
u= *_i32(a,uint32(b)+64)
if u<4{goto b
}
J= *_i32(a,uint32(f))
if J==0{goto e
}
o= *_i32(a,uint32(b)+72)
v= *_i32(a,uint32(o))
w=8
c=J
x=f+w
s:aB= *_i32(a,uint32(c)+4)
if aB==u{goto t
}
u:K= *_i32(a,uint32(x))
if K!=0{c=K
x=x+8
goto s
}
e:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9123640,335,9366886)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(e))
*_i32(a,uint32(b))=aH
Fn17930(m,57,246,8543471,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:j=f
h=d
k=0
c:Fn18829(m,j,9123640,400)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17071(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if h!=0{l=h
goto d
}
Fn20907(m,k)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
l=0
d:m.G0=b+80
if l!=0{goto v
}
w:return l
k:ad= *_i32(a,uint32(D<<2)+uint32(_consts[123]))
e=ad
goto l
a:return 0
m:ag= *_i32(a,uint32(n)+8)
ah= *_i32(a,uint32(ag)+8)
*_i32(a,uint32(G))=ah
ai= *_i32(a,uint32(n)+8)
aj= *_i32(a,uint32(ai))
*_i32(a,uint32(b- -64))=aj
goto n
o:ak= *_i32(a,uint32(n)+4)
*_i32(a,uint32(H))=ak
goto p
q: *_i32(a,uint32(t))= -1
goto f
r:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9123640,312,9366886)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(e))
*_i32(a,uint32(b)+48)=az
Fn17930(m,57,249,8415189,b+48)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
g:O=4-q
r=o+O
if L!=0{goto x
}
i=r
y:if y!=0{goto z
}
s=i
A:if z!=0{goto B
}
X=s
C:if X!=u+o{goto b
}
g=Fn21914(m,C,l2+4,p)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if g==0{goto b
}
aQ= *_i32(a,uint32(c)+24)
if aQ==0{goto h
}
aR= *_i32(a,uint32(b)+72)
aS= *_i32(a,uint32(c)+20)
aT=Fn20911(m,aR+aS,64,g)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto h
}
Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9123640,381,9366886)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(e))
*_i32(a,uint32(b)+32)=aX
Fn17930(m,60,786691,9072368,b+32)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
j=f
h=d
k=g
goto c
D:L= *_i32(a,uint32(c)+24)
N=64
if L|N!=N{goto e
}
y= *_i32(a,uint32(c)+36)
if y!=0{goto E
}
F:z= *_i32(a,uint32(c)+44)
if z==0{goto g
}
aE= *_i32(a,uint32(e)+12)
if z==aE{goto g
}
goto e
i:goto D
t:q= *_i32(a,uint32(c)+8)
if q==4{goto i
}
aC= *_i32(a,uint32(c)+12)
if aC==int32(uint32(int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(v,w))>>(uint(q<<3)%32)){goto i
}
goto u
E:aD= *_i32(a,uint32(e)+4)
if y!=aD{goto e
}
goto F
x:P= *_i32(a,uint32(c)+20)
if 6-q==P{goto G
}
if P!=O{goto b
}
S=r
H:i=S- -64
goto y
G:aJ=int32(*_u16(a,uint32(c)+16))
Q=int32(*_u16(a,uint32(r)))
R=8
if aJ!=(Q<<(uint(R)%32)|int32(uint32(Q)>>(uint(R)%32)))&65535{goto b
}
S=r+2
goto H
z:T=i+4
aK= *_i32(a,uint32(c)+32)
U=o+aK
if T==U{goto I
}
if i!=U{goto b
}
W=i
J:aM= *_i32(a,uint32(e)+4)
s=W+aM
goto A
I:aL= *_i32(a,uint32(c)+28)
A= *_i32(a,uint32(i))
V=8
if aL!=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(A,V){goto b
}
W=T
goto J
B:aN= *_i32(a,uint32(c)+40)
if s!=o+aN{goto b
}
aO= *_i32(a,uint32(e)+12)
X=s+aO
goto C
h:Y= *_i32(a,uint32(c)+36)
if Y==0{goto j
}
B=Fn18826(m,Y,9123640,388)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(g)+124)=B
if B==0{goto K
}
Z= *_i32(a,uint32(c)+36)
if Z==0{goto j
}
a4= *_i32(a,uint32(b)+72)
a5= *_i32(a,uint32(c)+32)
base.MemoryCopy(m,B,a4+a5,Z)
j:j=f
h=g
k=g
goto c
K:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9123640,389,9366886)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(e))
*_i32(a,uint32(b)+16)=a2
Fn17930(m,57,158,8415130,b+16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
j=f
h=d
k=g
goto c
v:a9= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=a9+l1
goto w
}
func Fn21719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,L,b,c,N,O,P,w,Q,i,R,s,S,x,T,t int32
var y,z,U,V,A,W,X,Y,B,Z,aa,ab,ac,C,ad,u int32
var ae,af,D,ag,ah,ai,aj,E,ak,j,al,am,an,k,ao,ap int32
var aq,g,ar,as,at,au,av,F,aw,v,ax,ay,G,H,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,h,aI,aJ,aK,aL,aM,aN,I,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,f,a0,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,l,n,o,p,q,bb,bc,bd,be int32
var bf,bg,d,bh,bi,bj,J,K,bk,bl,bm,e int32
r=0
L=m.G0
b=L-32
m.G0=b
c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+28)=r
N= *_i32(a,uint32(c)+24)
if N==r{goto e
}
i= *_i32(a,uint32(c)+12)
R= *_i32(a,uint32(i)+16)
s=R+32
S= *_i32(a,uint32(i)+8)
x= *_i32(a,uint32(c)+8)
T= *_i32(a,uint32(x)+20)
t=S+T
if l1==0{goto f
}
if l3==0{goto g
}
if l2==0{goto h
}
aa= *_i32(a,uint32(l2))
if uint32(aa)<uint32(t){goto i
}
u= *_i32(a,uint32(i)+20)
*_i32(a,uint32(l2))=t
if l4==0{goto j
}
ah= *_i32(a,uint32(l4))
if uint32(ah)<uint32(s){goto k
}
j=c+12
*_i32(a,uint32(l4))=s
*_i32(a,uint32(b)+20)=32
al= *_i32(a,uint32(x)+20)
*_i32(a,uint32(b)+24)=al
am= *_i32(a,uint32(i)+16)
an= *_i32(a,uint32(i)+8)
k=0
ao= *_i32(a,uint32(c))
ap= *_i32(a,uint32(c)+16)
aq= *_i32(a,uint32(c)+4)
g=Fn18623(m,ao,ap,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if g==0{d=k
goto b
}
as=Fn18413(m,g,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as<=0{goto l
}
au=Fn18414(m,g,l1+an*u,b+24,l3+am*u,b+20)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au<=0{goto m
}
F=b+24
aw= *_i32(a,uint32(b)+24)
v=c+8
ax= *_i32(a,uint32(v))
ay= *_i32(a,uint32(ax)+20)
if aw!=ay{goto n
}
G=8442625
H=b+20
az= *_i32(a,uint32(b)+20)
if az!=32{goto o
}
Fn18622(m,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(c)+12)
aC= *_i32(a,uint32(aB)+8)
*_i32(a,uint32(b)+24)=aC
aD= *_i32(a,uint32(c)+8)
aE= *_i32(a,uint32(aD)+20)
aF= *_i32(a,uint32(c))
aG= *_i32(a,uint32(c)+20)
aH= *_i32(a,uint32(c)+4)
h=Fn18623(m,aF,aG,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if h==0{d=k
goto b
}
aJ=Fn18611(m,h)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ<=0{goto p
}
aL=Fn18615(m,h,b+28)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<=0{goto q
}
aN= *_i32(a,uint32(b)+28)
I=1-u
aO= *_i32(a,uint32(b)+24)
aP=Fn18597(m,aN,8414207,l1+aE*I,aO,b+24)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP<=0{goto r
}
aR= *_i32(a,uint32(b)+24)
aS= *_i32(a,uint32(j))
aT= *_i32(a,uint32(aS)+8)
if aR!=aT{goto s
}
Fn18622(m,h)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(c)+12)
aW= *_i32(a,uint32(aV)+16)
*_i32(a,uint32(b)+20)=aW
aX= *_i32(a,uint32(c))
aY= *_i32(a,uint32(b)+28)
aZ= *_i32(a,uint32(c)+4)
f=Fn18623(m,aX,aY,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if f==0{d=k
goto b
}
a1=Fn18398(m,f)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1<=0{goto t
}
a3= *_i32(a,uint32(c)+20)
a4=Fn18399(m,f,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4<=0{goto u
}
a6=Fn18400(m,f,l3+I<<5,b+20)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6<=0{goto v
}
a8= *_i32(a,uint32(b)+20)
a9= *_i32(a,uint32(j))
ba= *_i32(a,uint32(a9)+16)
if a8==ba{goto w
}
l=f
n=H
o=j
p=G
q=267
d:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9126335,q,8893208)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(o))
be= *_i32(a,uint32(bd))
bf= *_i32(a,uint32(n))
*_i32(a,uint32(b)+4)=bf
*_i32(a,uint32(b))=be
Fn17930(m,57,786691,p,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d=l
b:bh= *_i32(a,uint32(j))
bi= *_i32(a,uint32(bh)+16)
Fn18832(m,l3,bi+32)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
J=d
K=k
x:bk= *_i32(a,uint32(b)+28)
Fn18570(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn18622(m,J)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e=K
c:m.G0=b+32
return e
e:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9126335,156,8893208)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
w=0
Fn17930(m,57,128,w,w)
a=m.M
Q=m.ExcPending
if Q==0{e=r
goto c
}
a:return 0
f:y=0
if l2|l4==y{e=y
goto c
}
if l2!=0{goto y
}
z:z=1
if l4==0{e=z
goto c
}
*_i32(a,uint32(l4))=s
e=z
goto c
y: *_i32(a,uint32(l2))=t
goto z
g:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9126335,172,8893208)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
A=0
Fn17930(m,57,248,8669796,A)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=A
goto c
h:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9126335,178,8893208)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
B=0
Fn17930(m,57,247,8657424,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e=B
goto c
i:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9126335,182,8893208)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
C=0
Fn17930(m,57,106,8795268,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=C
goto c
j:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9126335,190,8893208)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
D=0
Fn17930(m,57,247,8657468,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=D
goto c
k:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9126335,194,8893208)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
E=0
Fn17930(m,57,106,8795320,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=E
goto c
l:d=g
goto b
m:d=g
goto b
n:l=g
n=F
o=v
p=8442583
q=212
goto d
o:l=g
n=H
o=v
p=G
q=218
goto d
p:d=h
goto b
q:d=h
goto b
r:d=h
goto b
s:l=h
n=F
o=j
p=8442541
q=250
goto d
t:d=f
goto b
u:d=f
goto b
v:d=f
goto b
w:J=f
K=1
goto x
}
func Fn21896(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,ah,b,u,j,N,f,k,e,l,n,o,p,q,ai,aj int32
var O,P,ak,x,Q,al,R,am,y,an,ao,ap,r,s,t,g int32
var h,i,S,T,U,aq,ar,V,as,at,au,av,aw,ax,ay,az int32
var aA,aB,z,aC,W,aD,aE,aF,A,aG,aH,aI,aJ,aK,v,B int32
var C,D,aL,aM,aN,E,aO,X,aP,aQ,Y,Z,w,aR,aS,aT int32
var aU,aV,aW,aX,aY,aa,aZ,F,a0,a1,a2,ab,a3,a4,a5,G int32
var a6,a7,a8,a9,ba,ac,H,I,J,ad,ae,af,K,ag,L,bb int32
var bc,bd,be,bf,c int32
d=0
ah=m.G0
b=ah-80
m.G0=b
if l1&3==d{c=d
goto b
}
if l0==0{c=d
goto b
}
u= *_i32(a,uint32(l0)+4)
j=0
*_i32(a,uint32(b)+76)=j
*_i32(a,uint32(b)+72)=j
*_i32(a,uint32(b)+68)=j
*_i32(a,uint32(b)+64)=j
*_i32(a,uint32(b)+60)=j
*_i32(a,uint32(b)+56)=j
if l2==j{v=d
goto e
}
N= *_i32(a,uint32(l2))
if N==0{v=d
goto e
}
f=l2
k=d
e=N
l=d
n=d
o=d
p=d
q=d
p:ai=int32(*_u8(a,uint32(e)))
switch ai-112{case 0:goto q
default:r=k
s=l
t=n
g=o
h=p
i=q
case 3:goto r
}
d:S=f+20
T= *_i32(a,uint32(S))
if T!=0{f=S
k=r
e=T
l=s
n=t
o=g
p=h
q=i
goto p
}
if h==0{goto f
}
U=0
aq=Fn18931(m,h,b+76,b- -64)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{c=U
goto b
}
V= *_i32(a,uint32(b)+64)
if V==0{goto f
}
as= *_i32(a,uint32(u)+52)
if V==as{goto f
}
Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9121993,221,9141785)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(u))
*_i32(a,uint32(b)+32)=av
Fn17930(m,57,105,8824209,b+32)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=U
b:m.G0=b+80
return c
c:c=0
goto b
l:D= *_i32(a,uint32(b)+56)
if D!=0{goto g
}
aL= *_i32(a,uint32(b)+64)
if aL!=0{goto g
}
if C==0{goto g
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9121993,253,9141785)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
E=0
Fn17930(m,57,128,E,E)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=E
goto b
e:B=v
C=base.B2i32(v==0)
goto l
h:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9109877,y,8676386)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+48)=e
Fn17930(m,57,252,9040380,b+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
s:if n==0{r=k
s=l
t=f
g=o
h=p
i=f
goto d
}
y=73
goto h
i:r=k
s=l
t=n
g=o
h=p
i=q
goto d
r:am=Fn37990(m,9072677,e+1)
a=m.M
if am==0{goto s
}
goto i
q:aj=int32(*_u8(a,uint32(e)+1))
switch aj-114{case 0:goto t
default:r=k
s=l
t=n
g=o
h=p
i=q
goto d
case 3:}
Q=int32(*_u8(a,uint32(e)+2))
if Q!=98{goto u
}
al=int32(*_u8(a,uint32(e)+3))
R=al
v:if R!=0{goto i
}
if l==0{r=k
s=f
t=n
g=o
h=f
i=q
goto d
}
y=61
goto h
t:O=int32(*_u8(a,uint32(e)+2))
if O!=105{goto w
}
P=int32(*_u8(a,uint32(e)+3))
if P!=118{goto x
}
ak=int32(*_u8(a,uint32(e)+4))
x=ak
m:if x!=0{goto i
}
if k==0{r=f
s=l
t=n
g=f
h=p
i=q
goto d
}
y=50
goto h
w:x=105-O
goto m
x:x=118-P
goto m
u:R=98-Q
goto v
a:return 0
f:if i==0{goto j
}
if l1&1==0{goto j
}
ax=Fn18931(m,i,b+68,b+56)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto c
}
az= *_i32(a,uint32(b)+56)
if az&-33==0{goto j
}
Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9121993,233,9141785)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
z=0
Fn17930(m,57,154,z,z)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=z
goto b
j:if l1&1!=0{goto y
}
W=0
z:if W==0{goto A
}
aE=Fn18931(m,g,b+72,b+60)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto c
}
A= *_i32(a,uint32(b)+60)
if A==0{goto B
}
aG= *_i32(a,uint32(u)+48)
if A==aG{v=A
goto e
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9121993,244,9141785)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(u))
*_i32(a,uint32(b)+16)=aJ
Fn17930(m,57,105,8824068,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
y:W=g
goto z
A:aD= *_i32(a,uint32(b)+60)
v=aD
goto e
B:B=0
C=1
goto l
g:if D==0{F=B
goto n
}
if C==0{goto C
}
Y=B
Z=D
D:w=0
aR= *_i32(a,uint32(b)+68)
aS= *_i32(a,uint32(b)+72)
aT=Fn20668(m,l0,w,w,aR,Z,aS,Y)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{c=w
goto b
}
aV=Fn20674(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto k
}
Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9121993,263,9141785)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aa=0
Fn17930(m,57,121,aa,aa)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=w
goto b
k:G=1
a6= *_i32(a,uint32(b)+64)
if a6==0{c=G
goto b
}
a7= *_i32(a,uint32(b)+56)
a8= *_i32(a,uint32(b)+60)
if a7==0-a8{c=G
goto b
}
a9= *_i32(a,uint32(l0)+144)
ba= *_i32(a,uint32(b)+76)
ac= *_i32(a,uint32(b)+64)
H=0
if ac==H{L=H
goto o
}
I=a9
J=ba
ad=ac
E:ae=int32(*_u8(a,uint32(I)))
af=int32(*_u8(a,uint32(J)))
if ae==af{goto F
}
L=ae-af
o:if L==0{c=G
goto b
}
Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9121993,279,9141785)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(u))
*_i32(a,uint32(b))=bd
Fn17930(m,57,158,8891125,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn20670(m,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto c
n:if F!=0{goto G
}
ab= *_i32(a,uint32(b)+64)
if ab==0{goto H
}
a3= *_i32(a,uint32(b)+76)
a4=Fn20646(m,l0,a3,ab)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{goto c
}
goto k
C:X= *_i32(a,uint32(b)+60)
aP= *_i32(a,uint32(l0)+156)
if aP&1==0{F=X
goto n
}
aQ= *_i32(a,uint32(b)+56)
Y=X
Z=aQ
goto D
G:a0= *_i32(a,uint32(b)+72)
a1=Fn20649(m,l0,a0,F)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto k
}
goto c
H:c=1
goto b
F:K=1
ag=ad-K
if ag!=0{I=I+K
J=J+K
ad=ag
goto E
}
L=H
goto o
}
func Fn22917(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var t,U,h,o,u,d,v,w,x,p,y int64
var V,W,X,Y,Z,aa,b,z,q,ab,k,ac,ad,A,B,C int32
var e,c,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,D,E,l,F,az,G,aA,H,aB int32
var aC,aD,aE,aF,I,J,aG,aH,aI,i,aJ,aK,aL,aM,aN,aO int32
var aP,K,L,j,N,n,O,P,Q,R,S,aQ,aR,aS,r,T int32
var s,aT,aU,aV,aW,aX,aY,f,g,aZ int32
_,_=ap,ar
t=0
V=m.G0
W=m.G4
if V-W<65536{goto l
}
X=m.G0
m.G0=X-32
if l1==0{goto m
}
b= *_i32(a,uint32(l0)+20)
if b!=0{goto n
}
h=1000000000
o:if l2<0{goto p
}
if l3!=0{goto q
}
A=16
r:B=1
if uint32(l3)<=uint32(B){goto s
}
C=l3
t:e=C
d=l2
c=A
e:if h<d{goto u
}
if l4== -1{goto v
}
aG=int32(*_u8(a,uint32(l0)+17))
if aG&144==0{goto w
}
x:Fn22978(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
y: *_i32(a,uint32(l0)+8)=l1
if l4==15567{goto z
}
*_i32(a,uint32(l0)+36)=l4
if l4!=0{goto A
}
L=8192
B:j=c|L
f: *_u8(a,uint32(l0)+18)=uint8(e)
*_u16(a,uint32(l0)+16)=uint16(j)
N=base.I32_wrap_i64(d)&2147483647
*_i32(a,uint32(l0)+12)=N
n=0
if uint32(e)<2{f=n
goto b
}
if uint32(N)<2{f=n
goto b
}
O= *_i32(a,uint32(l0)+8)
P=int32(*_u8(a,uint32(O)+1))
Q=int32(*_u8(a,uint32(O)))
if Q!=255{goto h
}
if P&255!=254{goto h
}
S=2
C:aQ=Fn22989(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto D
}
aS= *_i32(a,uint32(l0)+12)
r=aS-2
*_i32(a,uint32(l0)+12)=r
if r!=0{goto E
}
F:s=0
aT= *_i32(a,uint32(l0)+8)
aU= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(aT+aU))=uint8(s)
aV= *_i32(a,uint32(l0)+8)
aW= *_i32(a,uint32(l0)+12)
*_u8(a,uint32(aV+aW+1))=uint8(s)
*_u8(a,uint32(l0)+18)=uint8(S)
aX=int32(*_u16(a,uint32(l0)+16))
aY=aX|512
*_u16(a,uint32(l0)+16)=uint16(aY)
f=s
b:g=f
c:aZ=m.G0
m.G0=aZ+32
return g
l:base.Wasm_trap_unreachable()
for{}
m:Y=int32(*_u8(a,uint32(l0)+17))
if Y&144==0{aa=1
*_u16(a,uint32(l0)+16)=uint16(aa)
g=0
goto c
}
Fn22918(m,l0)
a=m.M
Z=m.ExcPending
if Z==0{g=0
goto c
}
a:return 0
n:U=int64(*_i32(a,uint32(b)+120))
h=U
goto o
p:z=1
if l3!=z{goto G
}
ab=Fn37997(m,l1)
a=m.M
e=z
d=base.I64_extend_i32_u(ab)
c=514
goto e
H:k=l1
o=t
I:ac=int32(*_u8(a,uint32(k+1)))
ad=int32(*_u8(a,uint32(k)))
if ac|ad==0{goto J
}
u=o+2
if u<=h{k=k+2
o=u
goto I
}
e=l3
d=h&9223372036854775806+2
c=q
goto e
G:q=514
if 0<=h{goto H
}
e=l3
d=t
c=q
goto e
J:e=l3
d=o
c=q
goto e
q:A=2
goto r
s:C=B
goto t
u:if 4294967293<uint32(l4-1){goto d
}
if l4==15567{goto K
}
m.T0[l4].(func(*base.Module,int32))(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d:aw=int32(*_u8(a,uint32(l0)+17))
if aw&144!=0{goto L
}
ay=1
*_u16(a,uint32(l0)+16)=uint16(ay)
M:D=18
E= *_i32(a,uint32(l0)+20)
if E==0{f=D
goto b
}
l= *_i32(a,uint32(E)+268)
if l==0{f=D
goto b
}
F=18
*_i32(a,uint32(l)+12)=F
az= *_i32(a,uint32(l)+40)
*_i32(a,uint32(l)+40)=az+1
g=F
goto c
K:if b==0{goto i
}
ae= *_i32(a,uint32(b)+356)
if uint32(ae)<=uint32(l1){goto j
}
af= *_i32(a,uint32(b)+348)
if uint32(af)<=uint32(l1){goto N
}
ah= *_i32(a,uint32(b)+352)
if uint32(l1)<uint32(ah){goto j
}
ai= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l1))=ai
*_i32(a,uint32(b)+336)=l1
goto d
i:al= *(*int32)(unsafe.Add(a,_consts[124]))
if al!=0{goto O
}
P:at= *(*int32)(unsafe.Add(a,_consts[125]))
m.T0[at].(func(*base.Module,int32))(m,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto d
j:aj= *_i32(a,uint32(b)+528)
if aj==0{goto i
}
Fn22852(m,b,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto d
N:ag= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l1))=ag
*_i32(a,uint32(b)+344)=l1
goto d
O:am= *(*int32)(unsafe.Add(a,_consts[126]))
an=m.T0[am].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=28166848
aq= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=aq-an
ar=28166884
as= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=as-1
goto P
L:Fn22918(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto M
v:if e==1{goto Q
}
v=2
R:w=0
if l2<w{goto S
}
x=w
T:p=x+d
if p<=32{goto U
}
y=p
V:G=base.I32_wrap_i64(y)
aA= *_i32(a,uint32(l0)+24)
if G<=aA{goto W
}
aD=Fn22914(m,l0,G,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto X
}
aF= *_i32(a,uint32(l0)+8)
I=aF
Y:J=base.I32_wrap_i64(p)
if J==0{j=c
goto f
}
base.MemoryCopy(m,I,l1,J)
j=c
goto f
Q:v=1
goto R
S:x=v
goto T
U:y=32
goto V
W:H= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+8)=H
aB=int32(*_u16(a,uint32(l0)+16))
aC=aB&45
*_u16(a,uint32(l0)+16)=uint16(aC)
I=H
goto Y
X:g=7
goto c
w:aH= *_i32(a,uint32(l0)+24)
if aH==0{goto y
}
goto x
z: *_i32(a,uint32(l0)+32)=l1
i= *_i32(a,uint32(l0)+20)
if i==0{goto g
}
aJ= *_i32(a,uint32(i)+360)
if uint32(aJ)<=uint32(l1){goto g
}
aK= *_i32(a,uint32(i)+348)
if uint32(aK)<=uint32(l1){K=128
goto k
}
aL= *_i32(a,uint32(i)+352)
if uint32(l1)<uint32(aL){goto g
}
aM=int32(*_u16(a,uint32(i)+310))
*_i32(a,uint32(l0)+24)=aM
j=c
goto f
k: *_i32(a,uint32(l0)+24)=K
j=c
goto f
g:aN= *(*int32)(unsafe.Add(a,_consts[126]))
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
K=aO
goto k
A:L=4096
goto B
h:if Q!=254{f=n
goto b
}
R=255
if P&R!=R{f=n
goto b
}
S=3
goto C
D:g=7
goto c
E:T= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,T,T+2,r)
goto F
}
func Fn22942(m*base.Module,l0 int32)int32{a:=m.M
var p,as,n,c,e,q,H,r,h,s,t,I,at,J,au,l int32
var i,u,K,L,av,aw,N,O,P,Q,R,S,v,T,U,V int32
var W,X,w,x,y,d,Y,f,Z,aa,b,ax,ay,az,o,z int32
var ab,ac,ad,ae,af,aA,ag,aB,aC,ah,A,ai,aD,aE,aj,aF int32
var ak,aG,aH,aI,al,aJ,aK,aL,B,C,aM,am,D,an,E,ao int32
var aN,ap,aO,aP,aQ,aR,aS,F,G,aq,j int32
var k,g,aT,aU,ar int64
p=0
as=m.G0
n=as-16
m.G0=n
c= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(c)+104)
if e<=p{goto g
}
q= *_i32(a,uint32(l0)+24)
H=q-1
r= *_i32(a,uint32(c)+100)
h=p
s=r+76
t=e+7
h:I=r+h*48
at= *_i32(a,uint32(I)+20)
if uint32(at)<uint32(q){goto d
}
J= *_i32(a,uint32(I)+16)
au= *_i32(a,uint32(J))
if uint32(au)<=uint32(H){goto b
}
l=J
i=H
i:u= *_i32(a,uint32(l)+8)
if u!=0{goto j
}
av= *_i32(a,uint32(l))
if uint32(av)<=4000{goto k
}
N=l+12
O=base.I32_rem_u_s(i,int32(125))
P= *_i32(a,uint32(N+O<<2))
if P==0{goto b
}
Q=P
R=O
l:if Q==i+1{goto d
}
S=R+1
if S!=125{goto m
}
v=0
n:T= *_i32(a,uint32(N+v<<2))
if T!=0{Q=T
R=v
goto l
}
b:V=h+1
if e<=V{goto e
}
if(e+(h^-1))&7!=0{goto o
}
y=V
p:if uint32(e-h-2)<7{goto e
}
d=r+y*48
Y=e-y
q:f=0
*_i32(a,uint32(d+364))=f
*_i32(a,uint32(d+316))=f
*_i32(a,uint32(d+268))=f
*_i32(a,uint32(d+220))=f
*_i32(a,uint32(d+172))=f
*_i32(a,uint32(d+124))=f
*_i32(a,uint32(d+76))=f
*_i32(a,uint32(d+28))=f
Z=Y-8
if Z!=0{d=d+384
Y=Z
goto q
}
e:aa=int32(*_u8(a,uint32(c)+5))
if aa!=2{goto r
}
B=e
C=q
s:aM= *_i32(a,uint32(c)+56)
*_i32(a,uint32(c)+56)=aM+1
if B<=0{goto t
}
am=0
D=16
an=am
E=am
ao=B
u:aN= *_i32(a,uint32(c)+100)
ap=aN+D
aO= *_i32(a,uint32(ap+4))
if uint32(C)<=uint32(aO){goto v
}
F=E
G=ao
w:aq=an+1
if aq<G{D=D+48
an=aq
E=F
ao=G
goto u
}
j=F
a:m.G0=n+16
return j
g:j=p
goto a
x:j=0
goto a
d:U=h+1
if U!=e{h=U
s=s+48
t=t+7
goto h
}
goto x
j:K=base.I32_div_u_s(i,u)
L= *_i32(a,uint32(l+K<<2)+12)
if L!=0{l=L
i=i-K*u
goto i
}
goto b
k:aw=int32(*_u8(a,uint32(l+int32(uint32(i)>>3))+12))
if int32(uint32(aw)>>(uint(i&7)%32))&1==0{goto b
}
goto d
m:v=S
goto n
o:W=0
X=W
w=s
y: *_i32(a,uint32(w))=0
x=X-1
if W-t&7!=x{X=x
w=w+48
goto y
}
y=h-x+1
goto p
r:b= *_i32(a,uint32(c)+72)
ax= *_i32(a,uint32(b))
if ax!=0{goto f
}
if aa!=4{goto z
}
A:az= *_i32(a,uint32(c))
k=0
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
ac= -1
ad=az
ae=1020
B: *_i32(a,uint32(b)+56)=0
*_i32(a,uint32(b)+48)=8222
*_i32(a,uint32(b)+8)=ac
*_i32(a,uint32(b))=24563448
*_i32(a,uint32(b)+4)=ae
*_i32(a,uint32(b)+52)=ad
f:aC= *_i32(a,uint32(l0)+4)
ah= *_i32(a,uint32(c)+72)
aT=int64(*_u32(a,uint32(c)+56))
aU= *_i64(a,uint32(c)+168)
A= *_i32(a,uint32(l0)+24)
ai=8
*_i32(a,uint32(n)+12)=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(ai)%32))^base.I32_rotr(A,ai)
ar=aT*(aU+4)
aD= *_i32(a,uint32(ah))
aE= *_i32(a,uint32(aD)+12)
aj=m.T0[aE].(func(*base.Module,int32,int32,int32,int64)int32)(m,ah,n+12,4,ar)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
if aj!=0{j=aj
goto a
}
ak= *_i32(a,uint32(c)+72)
aG= *_i32(a,uint32(c)+168)
aH= *_i32(a,uint32(ak))
aI= *_i32(a,uint32(aH)+12)
al=m.T0[aI].(func(*base.Module,int32,int32,int32,int64)int32)(m,ak,aC,aG,ar+4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
if al!=0{j=al
goto a
}
aK= *_i32(a,uint32(l0)+24)
aL= *_i32(a,uint32(c)+104)
B=aL
C=aK
goto s
C:af=0
aA= *_i32(a,uint32(z)+24)
ag=m.T0[aA].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,z,af,b,8222,af)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
if ag!=0{j=ag
goto a
}
goto f
D:o= *(*int32)(unsafe.Add(a,_consts[129]))
z= *_i32(a,uint32(c))
g=0
*_i64(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
if o==0{goto C
}
if o<=0{goto E
}
ab=o
F:ac=o
ad=z
ae=ab
goto B
z:ay=int32(*_u8(a,uint32(c)+22))
if ay==0{goto D
}
goto A
E:ab=1020
goto F
c:return 0
t:j=0
goto a
v:aP= *_i32(a,uint32(ap))
aQ=Fn23115(m,aP,C)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
aS= *_i32(a,uint32(c)+104)
F=aQ|E
G=aS
goto w
}
func Fn24163(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aI,aJ,aK,b,L,j,ac,r,aL,c,aM,aN,N,ad,aO,ae int32
var aP,aQ,e,aR,aS,af,ag,aT,O,ah,P,Q,aU,ai,aV,aW int32
var aj,R,aX,aY,ak,aZ,al,a0,S,am,T,an,a1,l,a2,a3 int32
var a4,U,ao,V,ap,aq,a5,ar,as,a6,at,a7,au,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,g,s,t,u,v,w,x,y int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,f,W,z,A,B,X int32
var C,av,bt,d,aw,bu,bv,bw,bx,by,Y,ax,bz,bA,ay,bB int32
var bC,Z,az,bD,bE,aA,bF,bG,bH,bI,bJ,bK,bL,bM,D,h int32
var k,n,i,E,o,bN,aB,bO,aa,bP,bQ,aC,bR,ab,aD,bS int32
var bT,bU,bV,aE,aF,F,G,H,I,aG,J,K int32
var bW,bX,p,bY,aH,bZ,q,b0,b1 int64
_,_,_=bn,bp,bA
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto p
}
aK=m.G0
b=aK-32
m.G0=b
L=25
if l1<0{F=l2
G=l3
H=L
I=b
goto c
}
j= *_i32(a,uint32(l0)+52)
if j==0{F=l2
G=l3
H=L
I=b
goto c
}
ac= *_i32(a,uint32(j)+16)
if ac<=l1{F=l2
G=l3
H=L
I=b
goto c
}
r= *_i32(a,uint32(l0)+56)
aL= *_i32(a,uint32(l0))
c= *_i32(a,uint32(aL)+12)
aM= *_i32(a,uint32(c)+68)
if aM!=0{goto q
}
ad= *_i32(a,uint32(l0)+60)
if ad&64==0{D=l0
h=l1
k=l2
n=l3
i=r
E=c
o=b
goto e
}
*_i32(a,uint32(l0)+60)=ad& -65
D=l0
h=l1
k=l2
n=l3
i=r
E=c
o=b
e:if i==0{goto i
}
bN= *_i32(a,uint32(E)+68)
if bN!=0{goto i
}
aB=0
if h!=0{goto r
}
aa=aB
s:bP= *_i32(a,uint32(i)+16)
*_i32(a,uint32(k))=bP+aa
bQ= *_i32(a,uint32(i+h<<2)+24)
*_i32(a,uint32(n))=bQ-aa
J=aB
K=o
f:m.G0=K+32
return J
p:base.Wasm_trap_unreachable()
for{}
c:aG=0
*_i32(a,uint32(G))=aG
*_i32(a,uint32(F))=aG
J=H
K=I
goto f
t:aO=int32(*_u8(a,uint32(l0)+60))
if aO&64==0{D=l0
h=l1
k=l2
n=l3
i=r
E=c
o=b
goto e
}
ae=7
aP=Fn22857(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{f=l0
W=l1
z=l2
A=l3
B=ae
X=c
C=b
goto j
}
e=Fn22859(m,base.I64_extend_i32_u(ac<<4))
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if e==0{f=l0
W=l1
z=l2
A=l3
B=ae
X=c
C=b
goto j
}
aS= *_i32(a,uint32(j)+16)
af=aS<<4
if af!=0{goto u
}
v:ag= *_i32(a,uint32(j)+16)
if 0<ag{goto w
}
x:R=Fn24007(m,l0,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(c)+16)
if aY<=0{s=l0
t=l1
u=l2
v=l3
w=R
x=c
y=b
goto g
}
if R!=0{s=l0
t=l1
u=l2
v=l3
w=R
x=c
y=b
goto g
}
p=0
y:ak=0
*_i32(a,uint32(b)+12)=ak
*_i32(a,uint32(b)+8)=ak
aZ= *_i32(a,uint32(l0)+48)
al=Fn24008(m,c,aZ,base.I32_wrap_i64(p),b+12,b+8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if al!=0{g=al
goto d
}
S= *_i32(a,uint32(l0)+52)
am= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(b)+12)
*_i64(a,uint32(b)+24)=p<<32-1
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=S
an= *_i32(a,uint32(S)+16)
if 0<an{goto z
}
A:if T==0{goto B
}
a6= *_i32(a,uint32(c)+76)
if a6==0{goto C
}
D:au= *_i32(a,uint32(c)+84)
if au!=0{goto E
}
bc= *_i32(a,uint32(c)+76)
bd= *_i32(a,uint32(c)+100)
be= *_i32(a,uint32(c)+104)
bf= *_i32(a,uint32(c)+80)
bg= *_i32(a,uint32(bf)+12)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bc,b+16,4,T,am,bd,be,15723)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g=bh
d: *_i64(a,uint32(c)+100)=0
aH=p+1
bZ=int64(*_i32(a,uint32(c)+16))
if bZ<=aH{s=l0
t=l1
u=l2
v=l3
w=g
x=c
y=b
goto g
}
if g==0{p=aH
goto y
}
s=l0
t=l1
u=l2
v=l3
w=g
x=c
y=b
g:bj= *(*int32)(unsafe.Add(a,_consts[124]))
if bj!=0{goto F
}
G:br= *(*int32)(unsafe.Add(a,_consts[125]))
m.T0[br].(func(*base.Module,int32))(m,e)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
f=s
W=t
z=u
A=v
B=w
X=x
C=y
j:av= *_i32(a,uint32(f)+56)
if av!=0{goto H
}
I:bL= *_i32(a,uint32(f)+60)
*_i32(a,uint32(f)+60)=bL& -65
if B!=0{F=z
G=A
H=B
I=C
goto c
}
bM= *_i32(a,uint32(f)+56)
D=f
h=W
k=z
n=A
i=bM
E=X
o=C
goto e
q:aN= *_i32(a,uint32(c)+36)
if aN&-3!=1{goto t
}
N=0
*_i32(a,uint32(l3))=N
*_i32(a,uint32(l2))=N
J=N
K=b
goto f
a:return 0
u:base.MemoryFill(m,e,int32(0),af)
goto v
w:aT= *_i32(a,uint32(j)+20)
O=aT
ah=ag
P=e+12
J:Q= *_i32(a,uint32(O))
if r!=0{goto k
}
aU= *_i32(a,uint32(Q)+8)
if aU==0{goto l
}
ai= *_i32(a,uint32(Q))
bW= *_i64(a,uint32(ai)+24)
aV= *_i32(a,uint32(j)+8)
bX= *_i64(a,uint32(aV)+24)
if bW!=bX{goto l
}
aW= *_i32(a,uint32(ai)+4)
if aW==0{goto k
}
l: *_i32(a,uint32(P))=1
K:aj=ah-1
if aj!=0{O=O+4
ah=aj
P=P+16
goto J
}
goto x
k: *_i32(a,uint32(Q)+8)=0
goto K
z:a1= *_i32(a,uint32(S)+20)
l=0
L:a2= *_i32(a,uint32(a1+l<<2))
a3= *_i32(a,uint32(a2))
a4= *_i32(a,uint32(a3)+32)
U= *_i32(a,uint32(a4)+4)
if U==0{goto m
}
ao= *_i32(a,uint32(U))
if ao<=0{goto n
}
V=U+4
ap=ao
M:bY=int64(*_u32(a,uint32(V)))
if p==bY{goto m
}
aq=ap-1
if aq!=0{V=V+4
ap=aq
goto M
}
n:ar=0
N: *_i32(a,uint32(e+l<<4)+8)=ar
as=l+1
if as!=an{l=as
goto L
}
goto A
m:a5= *_i32(a,uint32(e+l<<4)+12)
if a5!=0{goto n
}
ar=1
goto N
B:g=0
goto d
C:at=Fn24023(m,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if at!=0{g=at
goto d
}
goto D
E:a8= *_i32(a,uint32(c)+76)
a9= *_i32(a,uint32(au)+8)
ba=m.T0[a9].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,a8,b+16,4,T,am,15723)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
g=ba
goto d
F:bk= *(*int32)(unsafe.Add(a,_consts[126]))
bl=m.T0[bk].(func(*base.Module,int32)int32)(m,e)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=28166848
bo= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=bo-bl
bp=28166884
bq= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=bq-1
goto G
H:bt= *_i32(a,uint32(f)+52)
d= *_i32(a,uint32(bt)+8)
q= *_i64(a,uint32(av)+8)
aw=0
bu=m.G0
bv=m.G4
if bu-bv<65536{goto O
}
bw=m.G0
m.G0=bw-32
*_i32(a,uint32(d)+4)=0
*_i64(a,uint32(d)+24)=q
bx= *_i32(a,uint32(d))
switch bx{case 0,4,9:goto b
case 1:goto P
case 2:goto Q
default:}
bG= *_i32(a,uint32(d)+40)
bH=Fn24172(m,bG,q)
a=m.M
if bH==0{goto h
}
bI= *_i32(a,uint32(d)+44)
bJ=Fn24172(m,bI,q)
a=m.M
if bJ!=0{goto h
}
b:bK=m.G0
m.G0=bK+32
goto I
O:base.Wasm_trap_unreachable()
for{}
h:Fn24173(m,d)
a=m.M
goto b
R:Z=d+40
az=aw
S:bD= *_i32(a,uint32(Z))
bE=Fn24172(m,bD,q)
a=m.M
if bE==0{goto h
}
aA=az+1
bF= *_i32(a,uint32(d)+36)
if aA<bF{Z=Z+4
az=aA
goto S
}
goto b
Q:bC= *_i32(a,uint32(d)+36)
if bC<=0{goto b
}
goto R
P:by= *_i32(a,uint32(d)+36)
if by<=0{goto b
}
Y=d+40
ax=aw
T:bz= *_i32(a,uint32(Y))
bA=Fn24172(m,bz,q)
a=m.M
ay=ax+1
bB= *_i32(a,uint32(d)+36)
if ay<bB{Y=Y+4
ax=ay
goto T
}
goto b
i:aC= *_i32(a,uint32(D)+52)
bR= *_i32(a,uint32(aC)+20)
ab= *_i32(a,uint32(bR+h<<2))
aD= *_i32(a,uint32(ab))
bS= *_i32(a,uint32(aD)+4)
if bS!=0{goto o
}
b0= *_i64(a,uint32(aD)+24)
bT= *_i32(a,uint32(aC)+8)
b1= *_i64(a,uint32(bT)+24)
if b0!=b1{goto o
}
bU= *_i32(a,uint32(ab)+4)
*_i32(a,uint32(k))=bU
bV= *_i32(a,uint32(ab)+8)
aF=bV
U: *_i32(a,uint32(n))=aF
J=0
K=o
goto f
r:bO= *_i32(a,uint32(i+h<<2+20))
aa=bO
goto s
o:aE=0
*_i32(a,uint32(k))=aE
aF=aE
goto U
}
func Fn24192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bo,bp,bq,g,k,aA,d,L,n,t,N,aB,aC,u,O,aD int32
var aE,aF,aG,o,P,Q,aH,aI,aJ,v,b,br,aK,aL,R,aM int32
var S,w,x,bs,T,U,V,W,bt,aN,aO,bu,i,aP,X,aQ int32
var Y,y,z,bv,q,Z,aa,bw,aR,bx,aS,aT,A,ab,e,by int32
var bz,aU,aV,bA,bB,bC,ac,ad,bD,bE,bF,bG,r,aW,aX,l int32
var B,C,ae,aY,D,af,aZ,a0,a1,a2,a3,ag,p,ah,a4,a5 int32
var a6,ai,c,bH,a7,a8,aj,a9,ak,E,F,bI,al,am,an,ao int32
var bJ,ba,bb,bK,j,bc,ap,bd,aq,G,H,bL,s,ar,as,bM int32
var be,bN,bf,bg,I,at,au,bh,f,bi,bO,bj,av,bP,bQ,bk int32
var aw,bR,J,bl,h,bS,bT,bm,bn,bU,bV,bW,ax,ay,bX,bY int32
var bZ,b0,K,az int32
var b1 int64
_,_,_,_=bs,bv,bI,bL
bo=m.G0
bp=m.G4
if bo-bp<65536{goto m
}
bq=m.G0
g=bq-48
m.G0=g
if l3!=0{goto n
}
k=0
o:aA=l3
d=g+16
L=0
p:n=aA
q: *_i32(a,uint32(g+4+L<<2))=n-l3
if uint32(k)<=uint32(n){goto r
}
t=n+1
N=int32(*_u8(a,uint32(n)))
if uint32(N)<192{goto s
}
aB=int32(*_u8(a,uint32(N)+uint32(_consts[130])))
if uint32(k)<=uint32(t){o=aB
P=t
goto f
}
aC=k-1-n
u=t
O=aB
t:aD=int32(*_u8(a,uint32(u)))
if aD&192!=128{o=O
P=u
goto f
}
aE=aD&63|O<<6
aF=1
aG=aC-aF
if aG!=0{aC=aG
u=u+aF
O=aE
goto t
}
o=aE
P=k
f:Q=65533
if o&-2048==55296{goto u
}
aH=o
v:if uint32(o)<128{goto w
}
aI=aH
x:if o&-2==65534{goto y
}
aJ=aI
z:v=P
b=aJ
A:br= *_i32(a,uint32(l0))
if br!=0{goto B
}
e=b
C:if e==0{n=v
goto q
}
if uint32(e)<=127{goto D
}
if uint32(e)<=2047{goto E
}
if uint32(e)<=65535{goto F
}
ac=63
ad=128
bD=e&ac|ad
*_u8(a,uint32(d)+3)=uint8(bD)
bE=int32(uint32(e)>>6)&ac|ad
*_u8(a,uint32(d)+2)=uint8(bE)
bF=int32(uint32(e)>>12)&ac|ad
*_u8(a,uint32(d)+1)=uint8(bF)
bG=int32(uint32(e)>>18)&7|240
*_u8(a,uint32(d))=uint8(bG)
r=d+4
a:aW=L+1
if aW!=3{aA=v
d=r
L=aW
goto p
}
aX=1
l=v
B=r
g:if uint32(k)<=uint32(l){goto G
}
C=l+1
ae=int32(*_u8(a,uint32(l)))
if 192<=uint32(ae){goto H
}
ai=C
c=ae
I:bH= *_i32(a,uint32(l0))
if bH!=0{goto J
}
au=c
K:if au==0{l=ai
goto g
}
bh=ai
f=au
L:bi=g+16
bO= *_i32(a,uint32(g)+4)
bj=l-l3
av=m.T0[l5].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,0,bi,B-bi,bO,bj)
a=m.M
bP=m.ExcPending
if bP!=0{goto M
}
if f==0{az=av
goto b
}
if av!=0{az=av
goto b
}
bQ=int32(*_u8(a,uint32(g)+16))
if 192<=uint32(bQ){goto N
}
J=g+16|aX
O:bl=B-J
if bl!=0{goto P
}
Q:h=B+(g+16-J)
if uint32(f)<=127{goto R
}
if uint32(f)<=2047{goto S
}
if uint32(f)<=65535{goto T
}
ax=63
ay=128
bX=f&ax|ay
*_u8(a,uint32(h)+3)=uint8(bX)
bY=int32(uint32(f)>>6)&ax|ay
*_u8(a,uint32(h)+2)=uint8(bY)
bZ=int32(uint32(f)>>12)&ax|ay
*_u8(a,uint32(h)+1)=uint8(bZ)
b0=int32(uint32(f)>>18)&7|240
*_u8(a,uint32(h))=uint8(b0)
K=h+4
c:b1= *_i64(a,uint32(g)+8)
*_i32(a,uint32(g)+12)=bj
*_i64(a,uint32(g)+4)=b1
l=bh
B=K
goto g
m:base.Wasm_trap_unreachable()
for{}
n:k=l3+l4
goto o
b:m.G0=g+48
return az
r:az=0
goto b
s:v=t
b=N
goto A
u:aH=Q
goto v
w:aI=Q
goto x
y:aJ=Q
goto z
B:aK= *_i32(a,uint32(l0)+4)
if b<=127{goto U
}
if uint32(b)<=65535{goto V
}
aS=40
if uint32(b-66560)<uint32(aS){goto W
}
aT=b
X:A=aT
d:ab=A
h:e=ab
goto C
U:if uint32(b-65)<26{goto Y
}
aL=b
Z:ab=aL
goto h
Y:aL=b|32
goto Z
V:R=0
aM= -1
S=162
aa:w=int32(uint32(R+S)>>1)
x=int32(*_u16(a,uint32(w<<2)+uint32(_consts[131])))
bs=base.B2i32(uint32(b)<uint32(x))
if uint32(b)<uint32(x){goto ab
}
T=w
ac:if uint32(b)<uint32(x){goto ad
}
U=S
ae:if uint32(b)<uint32(x){goto af
}
V=w+1
ag:if V<=U{R=V
aM=T
S=U
goto aa
}
W=T<<2
bt=int32(*_u8(a,uint32(W)+uint32(_consts[132])))
aN=int32(*_u16(a,uint32(W)+uint32(_consts[131])))
if uint32(bt+aN)<=uint32(b){i=b
goto i
}
aO=int32(*_u8(a,uint32(W)+uint32(_consts[133])))
if aO&(b^aN)&1!=0{i=b
goto i
}
bu=int32(*_u16(a,uint32(aO&254)+uint32(_consts[134])))
i=(bu+b)&65535
i:if aK==0{A=i
goto d
}
aP=0
X=125
aQ=aP
Y=aP
ah:y=base.I32_div_s(X+Y,int32(2))
z=int32(*_u16(a,uint32(y<<1)+uint32(_consts[135])))
bv=base.B2i32(uint32(i<<3|7)<uint32(z))
if uint32(i<<3|7)<uint32(z){goto ai
}
q=y
aj:if uint32(i<<3|7)<uint32(z){goto ak
}
Z=X
al:if uint32(i<<3|7)<uint32(z){goto am
}
aa=y+1
an:if aa<=Z{X=Z
aQ=q
Y=aa
goto ah
}
if aK!=2{goto ao
}
ap:aR=int32(*_u16(a,uint32(q<<1)+uint32(_consts[135])))
if uint32(int32(uint32(aR)>>3)+aR&7)<uint32(i){A=i
goto d
}
bx=int32(*_u8(a,uint32(q)+uint32(_consts[136])))
ab=bx&127
goto h
ab:T=aM
goto ac
ad:U=w-1
goto ae
af:V=R
goto ag
ai:q=aQ
goto aj
ak:Z=y-1
goto al
am:aa=Y
goto an
ao:bw=int32(*_i8(a,uint32(q)+uint32(_consts[136])))
if bw<0{A=i
goto d
}
goto ap
W:aT=b+aS
goto X
D: *_u8(a,uint32(d))=uint8(e)
r=d+1
goto a
E:by=e&63|128
*_u8(a,uint32(d)+1)=uint8(by)
bz=int32(uint32(e)>>6)|192
*_u8(a,uint32(d))=uint8(bz)
r=d+2
goto a
F:aU=63
aV=128
bA=e&aU|aV
*_u8(a,uint32(d)+2)=uint8(bA)
bB=int32(uint32(e)>>12)|224
*_u8(a,uint32(d))=uint8(bB)
bC=int32(uint32(e)>>6)&aU|aV
*_u8(a,uint32(d)+1)=uint8(bC)
r=d+3
goto a
G:bh=l
f=0
goto L
H:aY=int32(*_u8(a,uint32(ae)+uint32(_consts[130])))
if uint32(k)<=uint32(C){ag=C
p=aY
goto j
}
D=C
af=aY
aZ=k-aX-l
aq:a0=int32(*_u8(a,uint32(D)))
if a0&192!=128{ag=D
p=af
goto j
}
a1=a0&63|af<<6
a2=1
a3=aZ-a2
if a3!=0{D=D+a2
af=a1
aZ=a3
goto aq
}
ag=k
p=a1
j:ah=65533
if p&-2048==55296{goto ar
}
a4=p
as:if uint32(p)<128{goto at
}
a5=a4
au:if p&-2==65534{goto av
}
a6=a5
aw:ai=ag
c=a6
goto I
ar:a4=ah
goto as
at:a5=ah
goto au
av:a6=ah
goto aw
J:a7= *_i32(a,uint32(l0)+4)
if c<=127{goto ax
}
if uint32(c)<=65535{goto ay
}
bf=40
if uint32(c-66560)<uint32(bf){goto az
}
bg=c
aA:I=bg
e:at=I
k:au=at
goto K
ax:if uint32(c-65)<26{goto aB
}
a8=c
aC:at=a8
goto k
aB:a8=c|32
goto aC
ay:aj=0
a9= -1
ak=162
aD:E=int32(uint32(aj+ak)>>1)
F=int32(*_u16(a,uint32(E<<2)+uint32(_consts[131])))
bI=base.B2i32(uint32(c)<uint32(F))
if uint32(c)<uint32(F){goto aE
}
al=E
aF:if uint32(c)<uint32(F){goto aG
}
am=ak
aH:if uint32(c)<uint32(F){goto aI
}
an=E+1
aJ:if an<=am{aj=an
a9=al
ak=am
goto aD
}
ao=al<<2
bJ=int32(*_u8(a,uint32(ao)+uint32(_consts[132])))
ba=int32(*_u16(a,uint32(ao)+uint32(_consts[131])))
if uint32(bJ+ba)<=uint32(c){j=c
goto l
}
bb=int32(*_u8(a,uint32(ao)+uint32(_consts[133])))
if bb&(c^ba)&1!=0{j=c
goto l
}
bK=int32(*_u16(a,uint32(bb&254)+uint32(_consts[134])))
j=(bK+c)&65535
l:if a7==0{I=j
goto e
}
bc=0
ap=125
bd=bc
aq=bc
aK:G=base.I32_div_s(ap+aq,int32(2))
H=int32(*_u16(a,uint32(G<<1)+uint32(_consts[135])))
bL=base.B2i32(uint32(j<<3|7)<uint32(H))
if uint32(j<<3|7)<uint32(H){goto aL
}
s=G
aM:if uint32(j<<3|7)<uint32(H){goto aN
}
ar=ap
aO:if uint32(j<<3|7)<uint32(H){goto aP
}
as=G+1
aQ:if as<=ar{ap=ar
bd=s
aq=as
goto aK
}
if a7!=2{goto aR
}
aS:be=int32(*_u16(a,uint32(s<<1)+uint32(_consts[135])))
if uint32(int32(uint32(be)>>3)+be&7)<uint32(j){I=j
goto e
}
bN=int32(*_u8(a,uint32(s)+uint32(_consts[136])))
at=bN&127
goto k
aE:al=a9
goto aF
aG:am=E-1
goto aH
aI:an=aj
goto aJ
aL:s=bd
goto aM
aN:ar=G-1
goto aO
aP:as=aq
goto aQ
aR:bM=int32(*_i8(a,uint32(s)+uint32(_consts[136])))
if bM<0{I=j
goto e
}
goto aS
az:bg=c+bf
goto aA
M:return 0
N:bk=g+16
aT:aw=bk+1
bR=int32(*_i8(a,uint32(aw)))
if bR< -64{bk=aw
goto aT
}
J=aw
goto O
P:base.MemoryCopy(m,g+16,J,bl)
goto Q
R: *_u8(a,uint32(h))=uint8(f)
K=h+1
goto c
S:bS=f&63|128
*_u8(a,uint32(h)+1)=uint8(bS)
bT=int32(uint32(f)>>6)|192
*_u8(a,uint32(h))=uint8(bT)
K=h+2
goto c
T:bm=63
bn=128
bU=f&bm|bn
*_u8(a,uint32(h)+2)=uint8(bU)
bV=int32(uint32(f)>>12)|224
*_u8(a,uint32(h))=uint8(bV)
bW=int32(uint32(f)>>6)&bm|bn
*_u8(a,uint32(h)+1)=uint8(bW)
K=h+3
goto c
}
func Fn24516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var an,cu,b,cv,cw,cx,cy,ao,cz,g,cA,cB,cC,cD,ap,w int32
var aq,cE,cF,cG,ar,G,as,cH,at,H,au,av,aw,cI,ax,cJ int32
var I,J,cK,n,ay,cL,az,aA,aB,cM,aC,aD,aE,aF,cN,aG int32
var K,L,cO,o,aH,cP,aI,aJ,aK,cQ,aL,aM,aN,aO,cR,aP int32
var aQ,aR,aS,aT,aU,aV,aW,x,aX,aY,N,aZ,a0,a1,cS,a2 int32
var O,P,cT,p,a3,cU,a4,a5,a6,cV,a7,a8,a9,ba,cW,bb int32
var Q,R,cX,q,bc,cY,bd,be,bf,cZ,bg,bh,bi,bj,c0,bk int32
var bl,bm,bn,bo,bp,bq,br,y,bs,bt,S,bu,bv,bw,c1,bx int32
var T,U,by,bz,c2,i,r,bA,V,c3,bB,bC,W,X,bD,bE int32
var c4,Y,Z,bF,bG,c5,bH,bI,bJ,bK,bL,bM,bN,bO,z,bP int32
var bQ,aa,bR,bS,bT,c6,bU,bV,bW,bX,bY,bZ,b0,b1,A,b2 int32
var b3,ab,b4,b5,b6,c7,b7,c8,s,c9,ac,da,b8,db,dc,dd int32
var b9,ca,cb,de,df,cc,B,dg,dh,di,dj,j,t,C,dk,dl int32
var dm,dn,k,D,u,v,do,dp,ad,h,E,dq,l,ae,dr,f int32
var ds,af,cd,e,dt,du,c,dv,ce,dw,dx,dy,dz,dA,d,cf int32
var F,ag,cg,dB,ch,dC,dD,dE,ci,dF,dG,ah int32
var cj,ai,ck,dH,cl,cm,aj,cn,dI,co,cp,cq,ak,al,cr,am int64
var cs,ct,dJ,dK,dL,dM,dN,dO,dP int64
_,_,_=c9,dc,dF
an=0
cu=m.G0
b=cu-288
m.G0=b
cv= *_i32(a,uint32(l0))
cw= *(*int32)(unsafe.Add(a,_consts[137]))
m.T0[cw].(func(*base.Module,int32))(m,cv)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
cy= *(*int32)(unsafe.Add(a,_consts[138]))
ao=m.T0[cy].(func(*base.Module,int32)int32)(m,l1)
a=m.M
cz=m.ExcPending
if cz!=0{goto b
}
*_i32(a,uint32(l0))=ao
if ao==0{goto w
}
g=Fn37934(m,l1,8685424)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
if g==0{ah=an
goto f
}
cB= *_i32(a,uint32(g)+68)
if cB<0{goto x
}
cD=Fn37920(m,g)
a=m.M
ap= *_i32(a,uint32(g)+56)
if cD==0{w=ap
goto g
}
Fn37921(m,g)
a=m.M
w=ap
g:if w<0{goto y
}
aq=w
z:cE=Fn14066(m,aq,b+24)
a=m.M
cF=m.ExcPending
if cF!=0{goto b
}
if cE!= -1{goto A
}
B:ar=0
*_u8(a,uint32(b)+23)=uint8(ar)
G=b+4
*_i32(a,uint32(G)+12)=4095
*_i32(a,uint32(G)+8)=ar
*_i64(a,uint32(G))=0
C:as=Fn24430(m,b+4,g,b+23)
a=m.M
cH=m.ExcPending
if cH!=0{goto b
}
if as==0{goto D
}
E:Fn25153(m,b+4)
a=m.M
dE=m.ExcPending
if dE!=0{goto b
}
ci=as
F:dF=Fn37923(m,g)
a=m.M
dG=m.ExcPending
if dG!=0{goto b
}
ah=ci
f:m.G0=b+288
return ah
b:return 0
w:ah=27
goto f
x:cC= *_i32(a,uint32(g)+56)
w=cC
goto g
y: *(*int32)(unsafe.Add(a,_consts[15]))=8
aq= -1
goto z
A:cG= *_i32(a,uint32(b)+48)
if cG&61440==16384{ci=an
goto F
}
goto B
D:at= *_i32(a,uint32(b+4))
*_i32(a,uint32(b))=at
H=at
G:au=int32(*_u8(a,uint32(H)))
if base.B2i32(au!=32)&base.B2i32(au!=9)==0{goto H
}
aw= *_i32(a,uint32(b))
cI=int32(*_u8(a,uint32(aw)))
if cI==35{goto I
}
ax=5
J:if ax==0{goto a
}
cJ= *_i32(a,uint32(b))
*_i32(a,uint32(b)+284)=cJ
I=b+284
J=b+260
cK= *_i32(a,uint32(I))
*_i64(a,uint32(J))=0
n=0
K:ay=n+cK
cL=int32(*_u8(a,uint32(ay)))
az=32
if cL|az!=az{goto L
}
if n==0{goto M
}
cM= *_i32(a,uint32(I))
*_i32(a,uint32(J))=cM
*_i32(a,uint32(J)+4)=n
*_i32(a,uint32(I))=ay
aC=0
N:aD=aC
O:if aD!=0{goto a
}
aE=b+284
aF= *_i32(a,uint32(aE))
cN=int32(*_u8(a,uint32(aF)))
if cN==32{goto P
}
aG=5
Q:if aG!=0{goto a
}
K=b+284
L=b+276
cO= *_i32(a,uint32(K))
*_i64(a,uint32(L))=0
o=0
R:aH=o+cO
cP=int32(*_u8(a,uint32(aH)))
aI=32
if cP|aI!=aI{goto S
}
if o==0{goto T
}
cQ= *_i32(a,uint32(K))
*_i32(a,uint32(L))=cQ
*_i32(a,uint32(L)+4)=o
*_i32(a,uint32(K))=aH
aL=0
U:aM=aL
V:if aM!=0{goto a
}
aN=b+284
aO= *_i32(a,uint32(aN))
cR=int32(*_u8(a,uint32(aO)))
if cR==32{goto W
}
aP=5
X:if aP!=0{goto a
}
aQ=b+284
aR=b+232
cj=0
*_i64(a,uint32(aR))=cj
aS=8
aT= *_i32(a,uint32(aQ))
aU=int32(*_u8(a,uint32(aT)))
if uint32((aU-58)&255)<246{N=aS
goto h
}
aV=int32(*_u8(a,uint32(aU)+uint32(_consts[139])))
if aV==0{N=aS
goto h
}
aW=aV
x=aT+1
ai=cj
Y:ck=base.I64_extend_i32_u(aW)&15
dH=base.I64_div_s(65535-ck,int64(10))
if dH<ai{goto Z
}
cl=ai*10+ck
aX=int32(*_u8(a,uint32(x)))
if uint32((aX-58)&255)<246{goto aa
}
aY=int32(*_u8(a,uint32(aX)+uint32(_consts[139])))
if aY!=0{aW=aY
x=x+1
ai=cl
goto Y
}
aa: *_i32(a,uint32(aQ))=x
*_i64(a,uint32(aR))=cl
N=0
h:aZ=N
ab:if aZ!=0{goto a
}
a0=b+284
a1= *_i32(a,uint32(a0))
cS=int32(*_u8(a,uint32(a1)))
if cS==32{goto ac
}
a2=5
ad:if a2!=0{goto a
}
O=b+284
P=b+252
cT= *_i32(a,uint32(O))
*_i64(a,uint32(P))=0
p=0
ae:a3=p+cT
cU=int32(*_u8(a,uint32(a3)))
a4=32
if cU|a4!=a4{goto af
}
if p==0{goto ag
}
cV= *_i32(a,uint32(O))
*_i32(a,uint32(P))=cV
*_i32(a,uint32(P)+4)=p
*_i32(a,uint32(O))=a3
a7=0
ah:a8=a7
ai:if a8!=0{goto a
}
a9=b+284
ba= *_i32(a,uint32(a9))
cW=int32(*_u8(a,uint32(ba)))
if cW==32{goto aj
}
bb=5
ak:if bb!=0{goto a
}
Q=b+284
R=b+268
cX= *_i32(a,uint32(Q))
*_i64(a,uint32(R))=0
q=0
al:bc=q+cX
cY=int32(*_u8(a,uint32(bc)))
bd=32
if cY|bd!=bd{goto am
}
if q==0{goto an
}
cZ= *_i32(a,uint32(Q))
*_i32(a,uint32(R))=cZ
*_i32(a,uint32(R)+4)=q
*_i32(a,uint32(Q))=bc
bg=0
ao:bh=bg
ap:if bh!=0{goto a
}
bi=b+284
bj= *_i32(a,uint32(bi))
c0=int32(*_u8(a,uint32(bj)))
if c0==32{goto aq
}
bk=5
ar:if bk!=0{goto a
}
bl=b+284
bm=b+224
cm=0
*_i64(a,uint32(bm))=cm
bn=8
bo= *_i32(a,uint32(bl))
bp=int32(*_u8(a,uint32(bo)))
if uint32((bp-58)&255)<246{S=bn
goto i
}
bq=int32(*_u8(a,uint32(bp)+uint32(_consts[139])))
if bq==0{S=bn
goto i
}
br=bq
y=bo+1
aj=cm
as:cn=base.I64_extend_i32_u(br)&15
dI=base.I64_div_s(65535-cn,int64(10))
if dI<aj{goto at
}
co=aj*10+cn
bs=int32(*_u8(a,uint32(y)))
if uint32((bs-58)&255)<246{goto au
}
bt=int32(*_u8(a,uint32(bs)+uint32(_consts[139])))
if bt!=0{br=bt
y=y+1
aj=co
goto as
}
au: *_i32(a,uint32(bl))=y
*_i64(a,uint32(bm))=co
S=0
i:bu=S
av:if bu!=0{goto a
}
bv=b+284
bw= *_i32(a,uint32(bv))
c1=int32(*_u8(a,uint32(bw)))
if c1==32{goto aw
}
bx=5
ax:if bx!=0{goto a
}
T=b+284
U=b+244
by=17
bz= *_i32(a,uint32(T))
*_i64(a,uint32(U))=0
c2=int32(*_u8(a,uint32(bz)))
if c2!=34{goto ay
}
i=bz
r=0
az:bA=i+1
V=int32(*_u8(a,uint32(i)+1))
if V!=92{goto aA
}
c3=int32(*_u8(a,uint32(i)+2))
if c3==0{W=r
X=bA
goto j
}
bB=1
bC=r+bB
if uint32(by)<uint32(bC){Y=bB
goto k
}
W=bC
X=i+2
j:bD=1
bE=W+bD
if uint32(bE)<=uint32(by){i=X
r=bE
goto az
}
Y=bD
k:Z=Y
l:if Z!=0{goto a
}
bF=b+284
bG= *_i32(a,uint32(bF))
c5=int32(*_u8(a,uint32(bG)))
if c5==32{goto aB
}
bH=5
aC:if bH!=0{goto a
}
bI=b+284
bJ=b+216
cp=0
*_i64(a,uint32(bJ))=cp
bK=8
bL= *_i32(a,uint32(bI))
bM=int32(*_u8(a,uint32(bL)))
if uint32((bM-58)&255)<246{aa=bK
goto m
}
bN=int32(*_u8(a,uint32(bM)+uint32(_consts[139])))
if bN==0{aa=bK
goto m
}
bO=bN
z=bL+1
cq=cp
aD:ak=cq*10+base.I64_extend_i32_u(bO)&15
if 1<ak{goto aE
}
bP=int32(*_u8(a,uint32(z)))
if uint32((bP-58)&255)<246{goto aF
}
bQ=int32(*_u8(a,uint32(bP)+uint32(_consts[139])))
if bQ!=0{bO=bQ
z=z+1
cq=ak
goto aD
}
aF: *_i32(a,uint32(bI))=z
*_i64(a,uint32(bJ))=ak
aa=0
m:bR=aa
aG:if bR!=0{goto a
}
bS=b+284
bT= *_i32(a,uint32(bS))
c6=int32(*_u8(a,uint32(bT)))
if c6==32{goto aH
}
bU=5
aI:if bU!=0{goto a
}
bV=b+284
bW=b+208
al=0
*_i64(a,uint32(bW))=al
bX=8
bY= *_i32(a,uint32(bV))
bZ=int32(*_u8(a,uint32(bY)))
if uint32((bZ-58)&255)<246{ab=bX
goto n
}
b0=int32(*_u8(a,uint32(bZ)+uint32(_consts[139])))
if b0==0{ab=bX
goto n
}
b1=b0
A=bY+1
cr=al
aJ:am=cr*10+base.I64_extend_i32_u(b1)&15
if al<am{goto aK
}
b2=int32(*_u8(a,uint32(A)))
if uint32((b2-58)&255)<246{goto aL
}
b3=int32(*_u8(a,uint32(b2)+uint32(_consts[139])))
if b3!=0{b1=b3
A=A+1
cr=am
goto aJ
}
aL: *_i32(a,uint32(bV))=A
*_i64(a,uint32(bW))=am
ab=0
n:b4=ab
aM:if b4!=0{goto a
}
b5=b+284
b6= *_i32(a,uint32(b5))
c7=int32(*_u8(a,uint32(b6)))
switch c7-10{case 0,3:goto aN
default:b7=6
}
aO:if b7!=0{goto a
}
cs=0
*_i64(a,uint32(b)+168)=cs
c8=m.G0
s=c8-16
m.G0=s
*_i64(a,uint32(s)+8)=cs
ct=1000000000
c9=Fn37745(m,0,ct,s+8)
a=m.M
dJ= *_i64(a,uint32(s)+8)
dK=base.I64_div_u_s(dJ,ct)
m.G0=s+16
ac= *_i32(a,uint32(b)+248)
if ac!=0{goto aP
}
aQ:b8=b+176
db=0
*_u8(a,uint32(b8+ac))=uint8(db)
dc=Fn24792(m,b8,b+168)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
dL= *_i64(a,uint32(b)+168)
if dL<=dK{goto a
}
b9=b+276
ca=b+268
cb=b+260
de= *_i32(a,uint32(b)+232)
df= *_i32(a,uint32(b)+224)
cc=b+252
B= *_i32(a,uint32(cc))
dg= *_i32(a,uint32(cc)+4)
switch dg-2{case 0:goto aR
default:case 6:goto aS
}
o:j=0
d:t=0
C= *_i32(a,uint32(cb))
dk= *_i32(a,uint32(cb)+4)
switch dk-2{case 0:goto aT
default:case 6:goto aU
}
p:k=0
e:if k==0{e=t
goto c
}
if j==0{e=t
goto c
}
D= *_i32(a,uint32(ca)+4)
u= *_i32(a,uint32(b9))
v= *_i32(a,uint32(b9)+4)
if 3<=uint32(v){goto aV
}
if v!=0{goto q
}
ad=u
h=0
r:E= *_i32(a,uint32(ca))
if uint32(D)<3{l=D
ae=E
goto s
}
dq=int32(*_u8(a,uint32(E)))
if dq!=91{l=D
ae=E
goto s
}
l=D-2
ae=E+1
s:if h==0{e=t
goto c
}
if l==0{e=t
goto c
}
dr= *(*int32)(unsafe.Add(a,_consts[140]))
f=m.T0[dr].(func(*base.Module,int32,int32)int32)(m,1,h+l+58)
a=m.M
ds=m.ExcPending
if ds!=0{goto b
}
if f==0{e=t
goto c
}
af=f+56
*_i32(a,uint32(f))=af
if h!=0{goto aW
}
aX:cd=af+h+1
*_i32(a,uint32(f)+12)=cd
if l!=0{goto aY
}
aZ: *_i32(a,uint32(f)+20)=j
*_i32(a,uint32(f)+8)=k
*_u16(a,uint32(f)+16)=uint16(df)
*_u16(a,uint32(f)+4)=uint16(de)
e=f
c:if e==0{goto a
}
dO= *_i64(a,uint32(b)+168)
*_i64(a,uint32(e)+24)=dO
dt=int32(*_u8(a,uint32(e)+48))
dP= *_i64(a,uint32(b)+216)
du=dt&254|base.B2i32(dP!=0)
*_u8(a,uint32(e)+48)=uint8(du)
c=l0+4
dv= *_i32(a,uint32(c)+12)
if 5000<=uint32(dv){goto t
}
a0:d=e+32
*_i32(a,uint32(d)+4)=e
*_i32(a,uint32(d))=c
cf= *_i32(a,uint32(c)+12)
if cf==0{goto a1
}
F= *_i32(a,uint32(c)+4)
ag=F+12
if F!=0{goto a2
}
cg=c
a3:dB= *_i32(a,uint32(cg))
*_i32(a,uint32(d)+8)=F
*_i32(a,uint32(d)+12)=dB
if F!=0{goto a4
}
dC= *_i32(a,uint32(c))
*_i32(a,uint32(dC)+8)=d
*_i32(a,uint32(c))=d
u: *_i32(a,uint32(c)+12)=cf+1
a:dD=int32(*_u8(a,uint32(b)+23))
if dD!=1{goto C
}
goto E
H:av=H+1
*_i32(a,uint32(b))=av
H=av
goto G
I: *_i32(a,uint32(b))=aw+1
ax=0
goto J
L:aA=1
aB=n+aA
if uint32(aB)<=10{n=aB
goto K
}
aC=aA
goto N
M:aD=2
goto O
P: *_i32(a,uint32(aE))=aF+1
aG=0
goto Q
S:aJ=1
aK=o+aJ
if uint32(aK)<=2048{o=aK
goto R
}
aL=aJ
goto U
T:aM=2
goto V
W: *_i32(a,uint32(aN))=aO+1
aP=0
goto X
Z:aZ=7
goto ab
ac: *_i32(a,uint32(a0))=a1+1
a2=0
goto ad
af:a5=1
a6=p+a5
if uint32(a6)<=10{p=a6
goto ae
}
a7=a5
goto ah
ag:a8=2
goto ai
aj: *_i32(a,uint32(a9))=ba+1
bb=0
goto ak
am:be=1
bf=q+be
if uint32(bf)<=2048{q=bf
goto al
}
bg=be
goto ao
an:bh=2
goto ap
aq: *_i32(a,uint32(bi))=bj+1
bk=0
goto ar
at:bu=7
goto av
aw: *_i32(a,uint32(bv))=bw+1
bx=0
goto ax
ay:Z=3
goto l
a5:c4= *_i32(a,uint32(T))
*_i32(a,uint32(U))=c4+1
*_i32(a,uint32(U)+4)=r
*_i32(a,uint32(T))=i+2
Y=0
goto k
aA:if V==0{goto a6
}
if V==34{goto a5
}
W=r
X=bA
goto j
a6:Z=4
goto l
aB: *_i32(a,uint32(bF))=bG+1
bH=0
goto aC
aE:bR=7
goto aG
aH: *_i32(a,uint32(bS))=bT+1
bU=0
goto aI
aK:b4=7
goto aM
aN: *_i32(a,uint32(b5))=b6+1
b7=0
goto aO
aP:da= *_i32(a,uint32(b)+244)
base.MemoryCopy(m,b+176,da,ac)
goto aQ
aS:dM= *_i64(a,uint32(B))
if dM!=3543824036607063144{goto o
}
j=8
goto d
aR:dh=int32(*_u16(a,uint32(B)))
if dh==12648{goto a7
}
di=int32(*_u16(a,uint32(B)))
if di==12904{goto a8
}
dj=int32(*_u16(a,uint32(B)))
if dj!=13160{goto o
}
j=32
goto d
a7:j=8
goto d
a8:j=16
goto d
aU:dN= *_i64(a,uint32(C))
if dN!=3543824036607063144{goto p
}
k=8
goto e
aT:dl=int32(*_u16(a,uint32(C)))
if dl==12648{goto a9
}
dm=int32(*_u16(a,uint32(C)))
if dm==12904{goto ba
}
dn=int32(*_u16(a,uint32(C)))
if dn!=13160{goto p
}
k=32
goto e
a9:k=8
goto e
ba:k=16
goto e
q:dp=int32(*_u8(a,uint32(v+u-1)))
ad=u
h=v-base.B2i32(dp==46)
goto r
aV:do=int32(*_u8(a,uint32(u)))
if do!=91{goto q
}
ad=u+1
h=v-2
goto r
aW:base.MemoryCopy(m,af,ad,h)
goto aX
aY:base.MemoryCopy(m,cd,ae,l)
goto aZ
t:ce= *_i32(a,uint32(c))
dw= *_i32(a,uint32(ce)+4)
Fn24677(m,ce)
a=m.M
dx=m.ExcPending
if dx!=0{goto b
}
dy= *(*int32)(unsafe.Add(a,_consts[137]))
m.T0[dy].(func(*base.Module,int32))(m,dw)
a=m.M
dz=m.ExcPending
if dz!=0{goto b
}
dA= *_i32(a,uint32(c)+12)
if 4999<uint32(dA){goto t
}
goto a0
a1: *_i64(a,uint32(d)+8)=0
*_i32(a,uint32(c))=d
*_i32(a,uint32(c)+4)=d
goto u
a2:cg=ag
goto a3
v: *_i32(a,uint32(ag))=d
goto u
bb: *_i32(a,uint32(c)+4)=d
goto v
a4:ch= *_i32(a,uint32(ag))
if ch==0{goto bb
}
*_i32(a,uint32(ch)+8)=d
goto v
}
func Fn27134(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var P,ay,az,aA,l,aB,aC,A,d,aD,n,aE,aF,Q,R,aG int32
var S,e,T,U,V,aH,W,f,X,o,B,Y,p,C,Z,b int32
var aI,g,aJ,D,aK,aL,aM,aN,aO,aP,aQ,aR,aS,q,E,r int32
var aa,ab,aT,aU,F,h,aV,i,aW,aX,aY,aZ,G,a0,ac,a1 int32
var a2,ad,a3,a4,a5,a6,ae,af,ag,a7,ah,j,ai,aj,ak,a8 int32
var al,k,am,s,H,an,t,I,ao,c,a9,ap,u,v,aq,J int32
var ba,bb,bc,bd,ar,K,as,L,N,at,O,au,av,aw,w,x int32
var ax,y,z,be,bf,bg,bh int32
P=0
ay=m.G0
az=m.G4
if ay-az<65536{goto j
}
aA=m.G0
l=aA-16
m.G0=l
aB= *_i32(a,uint32(l0)+uint32(_consts[141]))
aC=int32(*_u8(a,uint32(aB)+77))
if aC!=0{goto k
}
A=3
l:d=l0+11232
aD= *_i32(a,uint32(l1)+4048)
n= *_i32(a,uint32(aD))
aE=int32(*_u8(a,uint32(n)+155))
if aE&128!=0{goto b
}
aF=int32(*_i8(a,uint32(n)+16))
if 0<aF{goto b
}
Q=int32(*_u8(a,uint32(l3)+uint32(_consts[142])))
R= *_i32(a,uint32(l1)+4084)
if R<0{goto m
}
S=Q
n:e=S>>2
if 16<=e{goto o
}
T=e
p:U=int32(*_u8(a,uint32(l3)+uint32(_consts[143])))
V= *_i32(a,uint32(l1)+4092)
if V<0{goto q
}
W=U
r:f=W>>2
if 16<=f{goto s
}
X=f
t:o=P
u:if f<=o{goto c
}
B=o+X
if B<f{goto v
}
Y=f
w:p=0
x:if e<=p{goto y
}
C=p+T
if C<e{goto z
}
Z=e
A:b=0
B:if b==A{goto d
}
if b!=0{goto C
}
D:g=l1+16+b*1336
aJ= *_i32(a,uint32(l1)+4048)
D= *_i32(a,uint32(aJ))
aK=int32(*_u16(a,uint32(D)+155))
aL= *_i32(a,uint32(l1+6812+aK&7<<2))
if aL!=0{q=0
goto e
}
if b==0{goto E
}
aN=int32(*_u8(a,uint32(D)))
aO= *_i32(a,uint32(g)+4)
aP= *_i32(a,uint32(g)+8)
aQ=int32(*_u8(a,uint32(aN<<2+24791040+aO<<1+aP)))
aR=int32(*_u8(a,uint32(aQ)+uint32(_consts[144])))
aS=Fn27033(m,aR)
a=m.M
q=aS
e:E= *_i32(a,uint32(g)+8)
r=1
aa= *_i32(a,uint32(g)+4)
ab=q<<2&1020
aT= *_i32(a,uint32(ab)+uint32(_consts[145]))
aU= *_i32(a,uint32(ab)+uint32(_consts[146]))
F=q&255
h=o>>(uint(E)%32)
F:if(r<<(uint(E)%32)>>(uint(r)%32)+Y)>>(uint(E)%32)<=h{goto G
}
aV= *_i32(a,uint32(g)+4)
i=p>>(uint(aV)%32)
H:if(r<<(uint(aa)%32)>>(uint(r)%32)+Z)>>(uint(aa)%32)<=i{goto I
}
aW= *_i32(a,uint32(l1)+uint32(_consts[147]))
m.T0[aW].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,d,l1,l2,b,h,i,F)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l1)+uint32(_consts[148]))
m.T0[aY].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,d,l1,l2,b,h,i,F)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
G=l1+b<<1
a0=int32(*_u16(a,uint32(G)+uint32(_consts[149])))
ac=F<<2
a1= *_i32(a,uint32(ac)+uint32(_consts[150]))
a2= *_i32(a,uint32(ac)+uint32(_consts[151]))
ad=a0+a1*a2
*_u16(a,uint32(G)+uint32(_consts[149]))=uint16(ad)
a3=int32(uint32(ad&65520)>>4)
*_u16(a,uint32(G)+uint32(_consts[152]))=uint16(a3)
i=i+aT
goto H
j:base.Wasm_trap_unreachable()
for{}
k:A=1
goto l
c:Fn27196(m,l0,l1,l2,17327)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
m.G0=l+16
return
b:a4= *_i32(a,uint32(l1)+uint32(_consts[153]))
m.T0[a4].(func(*base.Module,int32,int32,int32))(m,d,l1,l3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=int32(*_u8(a,uint32(n)+132))
if a6!=0{goto f
}
ae=0
*_i32(a,uint32(l)+12)=ae
af=int32(*_u8(a,uint32(l3)+uint32(_consts[142])))
ag= *_i32(a,uint32(l1)+4084)
if ag<ae{goto J
}
ah=af
K:j=ah>>2
if 16<=j{goto L
}
ai=j
M:aj=int32(*_u8(a,uint32(l3)+uint32(_consts[143])))
ak= *_i32(a,uint32(l1)+4092)
if ak<0{goto N
}
al=aj
O:k=al>>2
if 16<=k{goto P
}
am=k
Q:s=P
R:if k<=s{goto f
}
H=s+am
if H<k{goto S
}
an=k
T:t=0
U:if j<=t{goto V
}
I=t+ai
if I<j{goto W
}
ao=j
X:c=0
Y:if c==A{goto g
}
if c!=0{goto Z
}
aa:ap=l1+16+c*1336
u= *_i32(a,uint32(ap)+4)
v= *_i32(a,uint32(ap)+8)
aq=int32(*_u8(a,uint32(l3<<2+24791040+u<<1+v)))
J=0
ba= *_i32(a,uint32(l1)+4048)
bb= *_i32(a,uint32(ba))
bc=int32(*_u16(a,uint32(bb)+155))
bd= *_i32(a,uint32(l1+6812+bc&7<<2))
if bd==J{goto ab
}
O=J
ac:au=O<<2
av= *_i32(a,uint32(au)+uint32(_consts[145]))
aw= *_i32(a,uint32(au)+uint32(_consts[146]))
w=1
x=s>>(uint(v)%32)
ax=J
ad:if x<(w<<(uint(v)%32)>>(uint(w)%32)+an)>>(uint(v)%32){goto ae
}
c=c+1
goto Y
m:aG= *_i32(a,uint32(l1+20))
S=R>>(uint(aG+3)%32)+Q
goto n
o:T=16
goto p
q:aH= *_i32(a,uint32(l1+24))
W=V>>(uint(aH+3)%32)+U
goto r
s:X=16
goto t
v:Y=B
goto w
y:o=B
goto u
z:Z=C
goto A
af:p=C
goto x
d:goto af
C:aI=int32(*_u8(a,uint32(l1)+12))
if aI!=1{goto d
}
goto D
E:aM=int32(*_u8(a,uint32(D)+133))
q=aM
goto e
G:b=b+1
goto B
I:h=h+aU
goto F
a:return
f:bf= *_i32(a,uint32(l1)+uint32(_consts[154]))
m.T0[bf].(func(*base.Module,int32,int32))(m,d,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto c
J:a7= *_i32(a,uint32(l1+20))
ah=ag>>(uint(a7+3)%32)+af
goto K
L:ai=16
goto M
N:a8= *_i32(a,uint32(l1+24))
al=ak>>(uint(a8+3)%32)+aj
goto O
P:am=16
goto Q
S:an=H
goto T
V:s=H
goto R
W:ao=I
goto X
ag:t=I
goto U
g:goto ag
Z:a9=int32(*_u8(a,uint32(l1)+12))
if a9!=1{goto g
}
goto aa
ab:ar=int32(*_u8(a,uint32(aq)+uint32(_consts[144])))
if c!=0{goto ah
}
at=ar
ai:O=at&255
goto ac
ah:K=ar&255
as=3
switch K-11{case 0,1:L=as
goto h
case 2,3,4,5:goto aj
case 6:goto ak
case 7:goto al
default:}
if K==4{L=as
goto h
}
aj:L=K
h:N=L
i:at=N
goto ai
ak:N=9
goto i
al:N=10
goto i
ae:y=t>>(uint(u)%32)
z=ax
am:if!(y<(w<<(uint(u)%32)>>(uint(w)%32)+ao)>>(uint(u)%32)){x=x+aw
ax=z
goto ad
}
Fn27142(m,d,l1,l2,n,c,aq,x,y,z,O,l+12)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
y=y+av
z=z+av*aw
goto am
}
func Fn28594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bo,cZ,b,c0,bp,c1,bq,c2,br,c3,bs,bt,bu,bv,bw,bx int32
var by,N,O,o,c,d,ad,e,g,f,h,c4,ae,bz,bA,bB int32
var P,af,ag,ah,Q,ai,c5,c6,bC,aj,bD,ak,al,R,bE,bF int32
var am,bG,bH,bI,bJ,an,ao,ap,D,aq,bK,ar,bL,as,at,S int32
var bM,bN,au,bO,bP,bQ,bR,av,aw,ax,E,ay,az,bS,bT,aA int32
var aB,bU,bV,aC,aD,bW,c7,i,T,U,aE,aF,V,F,aG,G int32
var H,I,bX,aH,bY,aI,aJ,W,bZ,b0,aK,b1,b2,b3,b4,aL int32
var aM,aN,J,aO,aP,b5,aQ,aR,b6,b7,aS,aT,b8 int32
var X,p,b9,ca,q,aU,aV,cb,cc,cd,aW,aX,r,ce,cf,Y float64
var cg,ch,ci,s,cj,ck,t,aY,aZ,cl,cm,cn,a0,a1,u,co float64
var cp,Z,cq,cr,cs,aa,v,ct,cu,w,a2,a3,cv,cw,cx,a4 float64
var a5,x,cy,cz,ab,cA,cB,cC,y,cD,cE,z,a6,a7,cF,cG float64
var cH,a8,a9,A,cI,cJ,ac,cK,cL,cM float64
var K,ba,bb,cN,c8,bc,c9,cO,bd,be,da,db,bf,dc,cP,bg int64
var bh,dd,B,j,cQ,cR,bi,k,cS,cT,bj,L,de,bk,df,cU int64
var C,bl,dg,l,cV,cW,bm,n,cX,cY,bn int64
bo=0
cZ=m.G0
b=cZ-48
m.G0=b
c0= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+36)=c0
bp= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+44)=bp
*_i32(a,uint32(b)+40)=bp
c1= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=c1
bq= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=bq
*_i32(a,uint32(b)+28)=bq
c2= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+12)=c2
br= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+20)=br
*_i32(a,uint32(b)+16)=br
c3= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b))=c3
bs= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+8)=bs
*_i32(a,uint32(b)+4)=bs
bt=l2- -64
bu=l2+32
bv=40
bw=l1+bv
bx=l0+bv
by=l3-l4
X=base.F64_convert_i32_s(int32(255)<<(uint(l4-8)%32))
K=0
N=bo
O=bo
o:if N!=3{goto p
}
*_i32(a,uint32(bt))=O
*_i64(a,uint32(bu))=K
if K==0{goto q
}
s=base.F64_div(base.F64_mul(base.F64_mul(X,base.F64_convert_i32_u(O)),X),base.F64_convert_i64_u(K))
k=base.I64_reinterpret_f64(s)
if k<=4503599627370495{goto r
}
if 9218868437227405311<uint64(k){cp=s
goto i
}
bV= -1023
cS=int64(uint64(k)>>32)
if cS!=1072693248{goto s
}
if base.I32_wrap_i64(k)!=0{bj=k
aC=bV
aD=1072693248
goto a
}
Z=float64(0)
b:cq=base.F64_mul(Z,float64(10))
if base.F64_gt(cq,float64(100))!=0{goto t
}
cr=cq
u:cs=cr
v: *_f64(a,uint32(l2))=cs
if uint32(l3)<=uint32(l4){goto j
}
c7= *_i32(a,uint32(l0)+140)
if c7&8==0{goto j
}
aa=base.F64_convert_i32_s(int32(255)<<(uint(l3-8)%32))
i= -12
T=l2+88
U=0
L=0
w:if i!=0{goto x
}
*_i32(a,uint32(l2)+144)=U
*_i64(a,uint32(l2)+112)=L
if L==0{goto y
}
y=base.F64_div(base.F64_mul(base.F64_mul(aa,base.F64_convert_i32_u(U)),aa),base.F64_convert_i64_u(L))
n=base.I64_reinterpret_f64(y)
if n<=4503599627370495{goto z
}
if 9218868437227405311<uint64(n){cJ=y
goto k
}
b7= -1023
cX=int64(uint64(n)>>32)
if cX!=1072693248{goto A
}
if base.I32_wrap_i64(n)!=0{bn=n
aS=b7
aT=1072693248
goto c
}
ac=float64(0)
d:cK=base.F64_mul(ac,float64(10))
if base.F64_gt(cK,float64(100))!=0{goto B
}
cL=cK
C:cM=cL
D: *_f64(a,uint32(l2)+80)=cM
j:m.G0=b+48
return
p:o=N<<2
c= *_i32(a,uint32(o+(b+24)))
d= *_i32(a,uint32(b+36+o))
ad=c*d
e= *_i32(a,uint32(o+b))
g= *_i32(a,uint32(o+bw))
f= *_i32(a,uint32(b+12+o))
h= *_i32(a,uint32(o+bx))
c4=int32(*_u8(a,uint32(l0)+140))
if c4&8!=0{goto E
}
bK=16
ar=base.I32_div_s(c,bK)
bL=4
as=c-ar<<(uint(bL)%32)
at=base.I32_div_s(d,bK)
S=d-at<<(uint(bL)%32)
if S<=0{goto F
}
bM=d-S
db=Fn28574(m,h+bM,f,g+bM,e,S,c)
a=m.M
bf=db
G:if 0<as{goto H
}
cP=bf
I:au=0
if au<ar{goto J
}
bO=au
K:bP=4
bQ=0
if bQ<at{goto L
}
bR=bQ
M:av=h
aw=g
ax=au
bg=cP
N:if ax!=bO{goto O
}
B=bg
l:az=N+1
*_i32(a,uint32(bt+az<<2))=ad
bS=az<<3
*_i64(a,uint32(bu+bS))=B
if B==0{goto P
}
p=base.F64_div(base.F64_mul(base.F64_mul(X,base.F64_convert_i32_u(ad)),X),base.F64_convert_i64_u(B))
j=base.I64_reinterpret_f64(p)
if j<=4503599627370495{goto Q
}
if 9218868437227405311<uint64(j){cf=p
goto m
}
bT= -1023
cQ=int64(uint64(j)>>32)
if cQ!=1072693248{goto R
}
if base.I32_wrap_i64(j)!=0{bi=j
aA=bT
aB=1072693248
goto e
}
Y=float64(0)
f:cg=base.F64_mul(Y,float64(10))
if base.F64_gt(cg,float64(100))!=0{goto S
}
ch=cg
T:ci=ch
U: *_f64(a,uint32(bS+l2))=ci
K=B+K
N=az
O=O+ad
goto o
E:if l3!=l4{goto V
}
bC=16
aj=base.I32_div_s(c,bC)
bD=4
ak=c-aj<<(uint(bD)%32)
al=base.I32_div_s(d,bC)
R=d-al<<(uint(bD)%32)
if R<=0{goto W
}
bE=d-R
c8=Fn28589(m,h+bE,f,g+bE,e,R,c)
a=m.M
bc=c8
X:if 0<ak{goto Y
}
cO=bc
Z:am=0
if am<aj{goto aa
}
bG=am
ab:bH=4
bI=0
if bI<al{goto ac
}
bJ=bI
ad:an=h
ao=g
ap=am
bd=cO
ae:if ap!=bG{goto af
}
B=bd
goto l
V:ae=0
if ae<c{goto ag
}
bz=ae
ah:bA=0
if bA<d{goto ai
}
bB=bA
aj:P=1
af=g<<(uint(P)%32)
ba=0
ag=h<<(uint(P)%32)
ah=ae
ak:if ah==bz{B=ba
goto l
}
Q=0
ai=bB
bb=ba
al:if ai!=0{goto am
}
af=af+e<<(uint(P)%32)
ba=bb
ag=ag+f<<(uint(P)%32)
ah=ah+1
goto ak
ag:bz=c
goto ah
ai:bB=d
goto aj
am:c5=int32(*_u16(a,uint32(Q+ag)))
c6=int32(*_u16(a,uint32(Q+af)))
cN=base.I64_extend_i32_s(int32(uint32(c5)>>(uint(by)%32))-int32(uint32(c6)>>(uint(by)%32)))
Q=Q+2
ai=ai-1
bb=cN*cN+bb
goto al
W:bc=0
goto X
Y:bF=c-ak
c9=Fn28589(m,h+bF*f,f,g+e*bF,e,d-R,ak)
a=m.M
cO=c9+bc
goto Z
aa:bG=aj
goto ab
ac:bJ=al
goto ad
af:D=0
be=bd
an:if bJ<<4==D{an=an+f<<(uint(bH)%32)
ao=ao+e<<(uint(bH)%32)
ap=ap+1
bd=be
goto ae
}
aq=16
da=Fn28575(m,an+D,f,ao+D,e,aq,aq)
a=m.M
D=D+aq
be=da+be
goto an
F:bf=0
goto G
H:bN=c-as
dc=Fn28574(m,h+bN*f,f,g+e*bN,e,d-S,as)
a=m.M
cP=dc+bf
goto I
J:bO=ar
goto K
L:bR=at
goto M
O:E=0
bh=bg
ao:if bR<<4==E{av=av+f<<(uint(bP)%32)
aw=aw+e<<(uint(bP)%32)
ax=ax+1
bg=bh
goto N
}
ay=16
dd=Fn28574(m,av+E,f,aw+E,e,ay,ay)
a=m.M
E=E+ay
bh=dd+bh
goto ao
P:ci=float64(100)
goto U
m:Y=cf
goto f
e:bU=aB+614242
b9=base.F64_convert_i32_s(int32(uint32(bU)>>20)+aA)
ca=base.F64_mul(b9,float64(0.30102999566361177))
q=base.F64_add(base.F64_reinterpret_i64(bi&4294967295|base.I64_extend_i32_u(bU&1048575+1072079006)<<32),float64(-1))
aU=base.F64_mul(q,base.F64_mul(q,float64(0.5)))
aV=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(q,aU))& -4294967296)
cb=float64(0.4342944818781689)
cc=base.F64_mul(aV,cb)
cd=base.F64_add(ca,cc)
aW=base.F64_div(q,base.F64_add(q,float64(2)))
aX=base.F64_mul(aW,aW)
r=base.F64_mul(aX,aX)
ce=base.F64_add(base.F64_mul(aW,base.F64_add(aU,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(aX,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(q,aV),aU))
cf=base.F64_add(cd,base.F64_add(base.F64_add(cc,base.F64_sub(ca,cd)),base.F64_add(base.F64_mul(ce,cb),base.F64_add(base.F64_mul(b9,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(ce,aV),float64(2.5082946711645275e-11))))))
goto m
ap:cR=base.I64_reinterpret_f64(base.F64_mul(p,float64(1.8014398509481984e+16)))
bi=cR
aA= -1077
aB=base.I32_wrap_i64(int64(uint64(cR)>>32))
goto e
Q:if base.F64_eq(p,float64(0))!=0{goto aq
}
if 0<=j{goto ap
}
Y=base.F64_div(base.F64_sub(p,p),float64(0))
goto f
aq:Y=math.Float64frombits(uint64(0xfff0000000000000))
goto f
R:bi=j
aA=bT
aB=base.I32_wrap_i64(cQ)
goto e
S:ch=float64(100)
goto T
q:cs=float64(100)
goto v
i:Z=cp
goto b
a:bW=aD+614242
cj=base.F64_convert_i32_s(int32(uint32(bW)>>20)+aC)
ck=base.F64_mul(cj,float64(0.30102999566361177))
t=base.F64_add(base.F64_reinterpret_i64(bj&4294967295|base.I64_extend_i32_u(bW&1048575+1072079006)<<32),float64(-1))
aY=base.F64_mul(t,base.F64_mul(t,float64(0.5)))
aZ=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(t,aY))& -4294967296)
cl=float64(0.4342944818781689)
cm=base.F64_mul(aZ,cl)
cn=base.F64_add(ck,cm)
a0=base.F64_div(t,base.F64_add(t,float64(2)))
a1=base.F64_mul(a0,a0)
u=base.F64_mul(a1,a1)
co=base.F64_add(base.F64_mul(a0,base.F64_add(aY,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(a1,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,base.F64_add(base.F64_mul(u,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(t,aZ),aY))
cp=base.F64_add(cn,base.F64_add(base.F64_add(cm,base.F64_sub(ck,cn)),base.F64_add(base.F64_mul(co,cl),base.F64_add(base.F64_mul(cj,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(co,aZ),float64(2.5082946711645275e-11))))))
goto i
ar:cT=base.I64_reinterpret_f64(base.F64_mul(s,float64(1.8014398509481984e+16)))
bj=cT
aC= -1077
aD=base.I32_wrap_i64(int64(uint64(cT)>>32))
goto a
r:if base.F64_eq(s,float64(0))!=0{goto as
}
if 0<=k{goto ar
}
Z=base.F64_div(base.F64_sub(s,s),float64(0))
goto b
as:Z=math.Float64frombits(uint64(0xfff0000000000000))
goto b
s:bj=k
aC=bV
aD=base.I32_wrap_i64(cS)
goto a
t:cr=float64(100)
goto u
x:aE=12
aF= *_i32(a,uint32(i+bx+aE))
V=i+b
F= *_i32(a,uint32(V+24))
aG= *_i32(a,uint32(i+bw+aE))
G= *_i32(a,uint32(V+aE))
H= *_i32(a,uint32(V+48))
I= *_i32(a,uint32(V+36))
bX=16
aH=base.I32_div_s(I,bX)
bY=4
aI=I-aH<<(uint(bY)%32)
aJ=base.I32_div_s(H,bX)
W=H-aJ<<(uint(bY)%32)
if W<=0{goto at
}
bZ=H-W
de=Fn28589(m,aF+bZ,F,aG+bZ,G,W,I)
a=m.M
bk=de
au:if 0<aI{goto av
}
cU=bk
aw:aK=0
if aK<aH{goto ax
}
b1=aK
ay:b2=4
b3=0
if b3<aJ{goto az
}
b4=b3
aA:aL=aF
aM=aG
aN=aK
C=cU
aB:if aN!=b1{goto aC
}
aP=I*H
*_i32(a,uint32(i+l2+160))=aP
*_i64(a,uint32(T+32))=C
if C==0{goto aD
}
v=base.F64_div(base.F64_mul(base.F64_mul(aa,base.F64_convert_i32_u(aP)),aa),base.F64_convert_i64_u(C))
l=base.I64_reinterpret_f64(v)
if l<=4503599627370495{goto aE
}
if 9218868437227405311<uint64(l){cz=v
goto n
}
b5= -1023
cV=int64(uint64(l)>>32)
if cV!=1072693248{goto aF
}
if base.I32_wrap_i64(l)!=0{bm=l
aQ=b5
aR=1072693248
goto g
}
ab=float64(0)
h:cA=base.F64_mul(ab,float64(10))
if base.F64_gt(cA,float64(100))!=0{goto aG
}
cB=cA
aH:cC=cB
aI: *_f64(a,uint32(T))=cC
i=i+4
T=T+8
U=U+aP
L=C+L
goto w
at:bk=0
goto au
av:b0=I-aI
df=Fn28589(m,aF+b0*F,F,aG+G*b0,G,H-W,aI)
a=m.M
cU=df+bk
goto aw
ax:b1=aH
goto ay
az:b4=aJ
goto aA
aC:J=0
bl=C
aJ:if b4<<4==J{aL=aL+F<<(uint(b2)%32)
aM=aM+G<<(uint(b2)%32)
aN=aN+1
C=bl
goto aB
}
aO=16
dg=Fn28575(m,aL+J,F,aM+J,G,aO,aO)
a=m.M
J=J+aO
bl=dg+bl
goto aJ
aD:cC=float64(100)
goto aI
n:ab=cz
goto h
g:b6=aR+614242
ct=base.F64_convert_i32_s(int32(uint32(b6)>>20)+aQ)
cu=base.F64_mul(ct,float64(0.30102999566361177))
w=base.F64_add(base.F64_reinterpret_i64(bm&4294967295|base.I64_extend_i32_u(b6&1048575+1072079006)<<32),float64(-1))
a2=base.F64_mul(w,base.F64_mul(w,float64(0.5)))
a3=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(w,a2))& -4294967296)
cv=float64(0.4342944818781689)
cw=base.F64_mul(a3,cv)
cx=base.F64_add(cu,cw)
a4=base.F64_div(w,base.F64_add(w,float64(2)))
a5=base.F64_mul(a4,a4)
x=base.F64_mul(a5,a5)
cy=base.F64_add(base.F64_mul(a4,base.F64_add(a2,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(a5,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,base.F64_add(base.F64_mul(x,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(w,a3),a2))
cz=base.F64_add(cx,base.F64_add(base.F64_add(cw,base.F64_sub(cu,cx)),base.F64_add(base.F64_mul(cy,cv),base.F64_add(base.F64_mul(ct,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(cy,a3),float64(2.5082946711645275e-11))))))
goto n
aK:cW=base.I64_reinterpret_f64(base.F64_mul(v,float64(1.8014398509481984e+16)))
bm=cW
aQ= -1077
aR=base.I32_wrap_i64(int64(uint64(cW)>>32))
goto g
aE:if base.F64_eq(v,float64(0))!=0{goto aL
}
if 0<=l{goto aK
}
ab=base.F64_div(base.F64_sub(v,v),float64(0))
goto h
aL:ab=math.Float64frombits(uint64(0xfff0000000000000))
goto h
aF:bm=l
aQ=b5
aR=base.I32_wrap_i64(cV)
goto g
aG:cB=float64(100)
goto aH
y:cM=float64(100)
goto D
k:ac=cJ
goto d
c:b8=aT+614242
cD=base.F64_convert_i32_s(int32(uint32(b8)>>20)+aS)
cE=base.F64_mul(cD,float64(0.30102999566361177))
z=base.F64_add(base.F64_reinterpret_i64(bn&4294967295|base.I64_extend_i32_u(b8&1048575+1072079006)<<32),float64(-1))
a6=base.F64_mul(z,base.F64_mul(z,float64(0.5)))
a7=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(z,a6))& -4294967296)
cF=float64(0.4342944818781689)
cG=base.F64_mul(a7,cF)
cH=base.F64_add(cE,cG)
a8=base.F64_div(z,base.F64_add(z,float64(2)))
a9=base.F64_mul(a8,a8)
A=base.F64_mul(a9,a9)
cI=base.F64_add(base.F64_mul(a8,base.F64_add(a6,base.F64_add(base.F64_mul(A,base.F64_add(base.F64_mul(A,base.F64_add(base.F64_mul(A,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(a9,base.F64_add(base.F64_mul(A,base.F64_add(base.F64_mul(A,base.F64_add(base.F64_mul(A,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(z,a7),a6))
cJ=base.F64_add(cH,base.F64_add(base.F64_add(cG,base.F64_sub(cE,cH)),base.F64_add(base.F64_mul(cI,cF),base.F64_add(base.F64_mul(cD,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(cI,a7),float64(2.5082946711645275e-11))))))
goto k
aM:cY=base.I64_reinterpret_f64(base.F64_mul(y,float64(1.8014398509481984e+16)))
bn=cY
aS= -1077
aT=base.I32_wrap_i64(int64(uint64(cY)>>32))
goto c
z:if base.F64_eq(y,float64(0))!=0{goto aN
}
if 0<=n{goto aM
}
ac=base.F64_div(base.F64_sub(y,y),float64(0))
goto d
aN:ac=math.Float64frombits(uint64(0xfff0000000000000))
goto d
A:bn=n
aS=b7
aT=base.I32_wrap_i64(cX)
goto c
B:cL=float64(100)
goto C
}
func Fn29567(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var C,t,D,E,F,G,a7,ai,H,I,f,u,J,aj,v int64
var a8,e,K,L,ak,a9,ba,bb,i,j,w,N,O,P,Q,bc int32
var x,bd,be,y,g,h,al,am,an,ao,R,ap,aq,S,ar,as int32
var at,au,av,T,aw,ax,ay,b,c,U,k,l,n,o,bf,bg int32
var bh,bi,bj,az,bk,bl,V,aA,aB,aC,z,W,X,Y,Z,A int32
var bm,bn,aD,bo,aE,p,aa,bp,aF,ab,aG,aH,aI,ac,ad,ae int32
var q,bq,br,aJ,bs,aK,r,bt,d,bu,bv,bw,aL,bx,by,aM int32
var bz,aN,aO,s,bA,aP,B,aQ,aR int32
var af,ag,aS,aT,aU,aV,ah,aW,aX,aY,aZ,a0,bB,bC,a1,bD float64
var a2,a3,a4,bE,a5,a6 float64
_,_=bh,bA
C=0
a8=m.G0
e=a8-16
m.G0=e
K=l4*1336
L=2
ak=l4<<3
a9= *_i32(a,uint32(l3)+4048)
ba= *_i32(a,uint32(a9))
bb=int32(*_i8(a,uint32(ba)+16))
i=l4
j=l2+l4*72
w=l2
t=C
N=l10+l4<<(uint(L)%32)
O=l11+ak
P=l12+ak
D=C
Q=l3
E=C
f:if l5<i{goto b
}
if i!=0{goto g
}
h:x=K+Q
bd= *_i32(a,uint32(x+20))
be= *_i32(a,uint32(x+24))
y=int32(*_u8(a,uint32(l1<<(uint(L)%32)+24791040+bd<<1+be)))
g=int32(*_u8(a,uint32(y)+uint32(_consts[155])))
h=int32(*_u8(a,uint32(y)+uint32(_consts[156])))
al= *_i32(a,uint32(l2)+uint32(_consts[157]))
if 0<=al{goto i
}
an=1
ao= *_i32(a,uint32(w+K+248))
R=g-(an<<(uint(ao)%32)>>(uint(an)%32)-al)>>(uint(ao)%32)
if R<g{goto j
}
ap=g
k:aq=0
if aq<=R{goto l
}
S=aq
m:ar= *_i32(a,uint32(l2)+uint32(_consts[158]))
if 0<=ar{b=h
c=S
goto c
}
as=ar
at=S
n:au=1
av= *_i32(a,uint32(w+K+244))
T=h-(au<<(uint(av)%32)>>(uint(au)%32)-as)>>(uint(av)%32)
if T<h{goto o
}
aw=h
p:ax=0
if ax<=T{goto q
}
ay=ax
r:b=ay
c=at
c:U=0
if b==U{d=U
goto a
}
if c==0{d=U
goto a
}
k= *_i32(a,uint32(j+40))
l= *_i32(a,uint32(j+24))
n= *_i32(a,uint32(x+44))
o= *_i32(a,uint32(x+28))
if b!=h{goto d
}
if c!=g{goto d
}
bf= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(bf+y*56)+uint32(_consts[159]))
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,k,o,n,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto s
}
bj= *_i32(a,uint32(e))
d=bj
a:bu= *_i32(a,uint32(l2)+uint32(_consts[160]))
bv=int32(*_u8(a,uint32(bu)+140))
if bv&8!=0{goto t
}
aL=3
u:f=base.I64_extend_i32_u(d)
if d==0{goto v
}
af=base.F64_convert_i32_s(b*c)
ag=base.F64_div(base.F64_convert_i32_u(d),af)
bx= *_i32(a,uint32(j+68))
by=int32(*_i16(a,uint32(bx)+2))
aM=by>>(uint(aL)%32)
aS=base.F64_convert_i32_u(aM)
if 1<aM{goto w
}
aT=float64(1)
x:aU=Fn37884(m,base.F64_div(ag,aT))
a=m.M
bz=int32(*_u8(a,uint32(y)+uint32(_consts[161])))
aV=float64(-14.999999)
if base.F64_gt(aU,aV)!=0{goto y
}
ah=aV
z:aW=float64(15.999999)
if base.F64_lt(ah,aW)!=0{goto A
}
aX=aW
B:aY=base.F64_add(aX,float64(15.5))
aZ=base.F64_add(aY,aY)
aN=base.I32_trunc_sat_f64_s(base.F64_floor(aZ))
aO=aN<<3-8
a0=base.F64_sub(aZ,base.F64_convert_i32_s(aN))
bB=Fn29534(m,bz*520+aO+25559136,a0)
a=m.M
*_f64(a,uint32(e))=bB
bC=Fn29534(m,base.F64_gt(ag,float64(16))*520+aO+25561216,a0)
a=m.M
*_f64(a,uint32(e)+8)=bC
a1=float64(0)
bD= *_f64(a,uint32(e))
a2=base.F64_mul(bD,af)
if base.F64_lt(a2,a1)!=0{goto C
}
a3=a2
D:s=base.I32_trunc_sat_f64_s(base.F64_add(a3,float64(0.5)))
if s==0{goto E
}
a4=float64(0)
bE= *_f64(a,uint32(e)+8)
a5=base.F64_mul(base.F64_mul(ag,bE),af)
if base.F64_lt(a5,a4)!=0{goto F
}
a6=a5
G:u=base.I64_trunc_sat_f64_s(base.F64_add(a6,float64(0.5)))
J=int64(*_i32(a,uint32(l2)+uint32(_consts[162])))
bA=base.B2i32(u<<7+(J*base.I64_extend_i32_s(s)+256)>>9<f<<11)
if u<<7+(J*base.I64_extend_i32_s(s)+256)>>9<f<<11{goto H
}
aj=f<<4
I:if u<<7+(J*base.I64_extend_i32_s(s)+256)>>9<f<<11{goto J
}
aP=0
K:v=aj
B=aP
e:if i==0{goto L
}
M:if l10!=0{goto N
}
O:if l11!=0{goto P
}
Q:if l12!=0{goto R
}
S:aQ=8
aR=1336
i=i+1
j=j+72
w=w+aR
t=base.I64_extend_i32_s(B)+t
N=N+4
O=O+aQ
P=P+aQ
D=f+D
Q=Q+aR
E=v+E
goto f
T:if l8!=0{goto U
}
V:if l9!=0{goto W
}
X: *_i64(a,uint32(l7))=E
*_u32(a,uint32(l6))=uint32(t)
m.G0=e+16
return
b:goto T
g:bc=int32(*_u8(a,uint32(l3)+12))
if bc!=1{goto b
}
goto h
i:am= *_i32(a,uint32(l2)+uint32(_consts[158]))
if am<0{as=am
at=g
goto n
}
b=h
c=g
goto c
j:ap=R
goto k
l:S=ap
goto m
o:aw=T
goto p
q:ay=aw
goto r
d:az=(b|c)&3
bk= *_i32(a,uint32(l2)+uint32(_consts[160]))
bl=int32(*_u8(a,uint32(bk)+140))
if bl&8!=0{goto Y
}
if az==0{goto Z
}
bs=m.G0
aK=16
r=bs-aK
m.G0=r
Fn27634(m,l,k,o,n,b,c,r+12,r+8)
a=m.M
bt= *_i32(a,uint32(r)+12)
m.G0=r+aK
d=bt
goto a
s:return
Y:if az==0{goto aa
}
bo=m.G0
aE=16
p=bo-aE
m.G0=p
Fn27709(m,l,k,o,n,b,c,p+8,p)
a=m.M
a7= *_i64(a,uint32(p)+8)
m.G0=p+aE
ai=a7
ab:aa=1
bp= *_i32(a,uint32(l2)+uint32(_consts[163]))
aF=bp<<(uint(aa)%32)-16
d=base.I32_wrap_i64(int64(uint64(ai+base.I64_extend_i32_u(int32(uint32(aa<<(uint(aF)%32))>>(uint(aa)%32))))>>(uint(base.I64_extend_i32_u(aF))%64)))
goto a
aa:V=0
if V<c{goto ac
}
aA=V
ad:aB=0
if aB<b{goto ae
}
aC=aB
af:z=1
W=o<<(uint(z)%32)
X=l<<(uint(z)%32)
Y=V
F=0
ag:if base.B2i32(Y==aA)==0{goto ah
}
ai=F
goto ab
ac:aA=c
goto ad
ae:aC=b
goto af
ah:Z=aC
A=0
G=F
ai:if Z==0{W=W+n<<(uint(z)%32)
X=X+k<<(uint(z)%32)
Y=Y+1
F=G
goto ag
}
bm=int32(*_u16(a,uint32(X+A)))
bn=int32(*_u16(a,uint32(W+A)))
aD=bm-bn
Z=Z-1
A=A+2
G=G+base.I64_extend_i32_u(aD*aD)
goto ai
Z:ab=0
if ab<c{goto aj
}
aG=ab
ak:aH=0
if aH<b{goto al
}
aI=aH
am:ac=l
ad=o
ae=ab
H=0
an:if base.B2i32(ae==aG)==0{goto ao
}
d=base.I32_wrap_i64(H)
goto a
aj:aG=c
goto ak
al:aI=b
goto am
ao:q=0
I=H
ap:if base.B2i32(q==aI)!=0{ac=ac+k
ad=ad+n
ae=ae+1
H=I
goto an
}
bq=int32(*_u8(a,uint32(ac+q)))
br=int32(*_u8(a,uint32(ad+q)))
aJ=bq-br
q=q+1
I=I+base.I64_extend_i32_u(aJ*aJ)
goto ap
t:bw= *_i32(a,uint32(l2)+uint32(_consts[163]))
aL=bw-5
goto u
v:v=0
B=0
goto e
w:aT=base.F64_mul(aS,aS)
goto x
y:ah=aU
goto z
A:aX=ah
goto B
C:a3=a1
goto D
E:v=f<<4
B=0
goto e
F:a6=a4
goto G
H:aj=u
goto I
J:aP=s
goto K
L: *_i32(a,uint32(l2+bb<<(uint(L)%32))+uint32(_consts[164]))=d
goto M
N: *_i32(a,uint32(N))=B
goto O
P: *_i64(a,uint32(O))=f
goto Q
R: *_i64(a,uint32(P))=v
goto S
U: *_u8(a,uint32(l8))=uint8(base.B2i32(t==0))
goto V
W: *_i64(a,uint32(l9))=D<<4
goto X
}
func Fn30130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var c,bl,b,ad,bm,o,bn,ae,bo,bp,B,bq,br,bs,d,bt int32
var e,bu,bv,f,af,ag,bw,ah,ai,u,aj,ak,C,p,al,am int32
var an,ao,ap,aq,D,bx,ar,by,as,E,v,bz,at,F,au,av int32
var aw,ax,ay,az,bA,G,aA,aB,h,aC,bB,aD,bC,bD,bE,H int32
var aE,I,aF,bF,aG,aH,bG,bH,bI,bJ,bK,bL,w,x,J,i int32
var aI,aJ,aK,aL,aM,aN,bM,bN,K,j,k,L,l,N,y,O int32
var aO,aP,aQ,q,bO,P,bP,bQ,aR,z,Q,aS,aT,aU,aV,aW int32
var aX,R,aY,aZ,a0,S,a1,T,a2,U,a3,V,a4,a5,a6,a7 int32
var bR,r,W,n,bS,a8,bT,X,a9,Y,bU,ba,bb,bc,bd,Z int32
var aa,bV,be,bW,bf,bX,bg,bY,bZ,ab,s,t,b0,b1 int32
var g,ac,b2,bh,bi,bj,A,b3,bk int64
_,_=bw,bY
c=0
bl=m.G0
b=bl-80
m.G0=b
*_i32(a,uint32(b)+72)=c
g=0
*_i64(a,uint32(b)+64)=g
*_i64(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
ac=57
ad=16
b2=base.I64_div_u_s(int64(2147418112),ac)
bh=base.I64_extend_i32_u(ad)
if 4294967295<uint64(ac*bh){o=c
goto d
}
if uint64(b2)<uint64(bh){o=c
goto d
}
bm=Fn38022(m,ad*base.I32_wrap_i64(ac))
a=m.M
o=bm
d:if o==0{goto l
}
ae=base.I32_div_s(l9,int32(2))
bo=Fn30107(m,l2,l6,l1,l4,l5,l7,l8,ae,l10)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{s=c
t=c
goto b
}
B=0
bq=Fn30108(m,l4,l5,l1,l6,B,3,B,B,l2,l3,b+8,l8,l9-ae,l10)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{s=c
t=c
goto b
}
bs= *_i32(a,uint32(b)+8)
d=Fn30115(m,1,bs)
a=m.M
if d==0{goto m
}
e= *_i32(a,uint32(d)+4)
bu= *_i32(a,uint32(d)+8)
bv= *_i32(a,uint32(bu))
f= *_i32(a,uint32(bv)+3236)
af=int32(4)<<(uint(f)%32)
ag=4467
bw=base.B2i32(0<f)
if 0<f{goto n
}
ah=ag
o:ai=e*ah+12
if ai!=0{goto p
}
q: *_i32(a,uint32(d)+4)=e
u=d+12
*_i32(a,uint32(d)+8)=u
*_i32(a,uint32(d))=e
if e<=0{goto e
}
aj=u+e<<2
if e!=1{goto r
}
au=u
av=aj
aw=c
s:ax=aw<<2
ay=(av+31)& -32
*_i32(a,uint32(au+ax))=ay
az= *_i32(a,uint32(d)+8)
bA= *_i32(a,uint32(az+ax))
*_i32(a,uint32(bA))=ay+3312
G=az
t:aA=e&3
aB=0
if 4<=uint32(e){goto u
}
aE=aB
v:I=G+aE<<2
aF=aA
w:bF= *_i32(a,uint32(I))
*_i32(a,uint32(bF)+3236)=f
aG=aF-1
if aG!=0{I=I+4
aF=aG
goto w
}
e:aH=0
bG= *_i32(a,uint32(d)+8)
bH= *_i32(a,uint32(bG))
Fn30112(m,l3,aH,aH,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn30131(m,d,b+16)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto x
}
w=0
x=1
J= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+4)
if 32<=i+x{goto y
}
if i<16{aW=w
aX=x
R=i
aY=J
goto f
}
aK=w
aL=x
aM=i
aN=J
z:bM= *_i32(a,uint32(l0)+16)
bN= *_i32(a,uint32(l0)+12)
K=aM
j=bN
k=bM
L=aN
A:if uint32(j+2)<=uint32(k){z=j
Q=k
goto c
}
l= *_i32(a,uint32(l0)+8)
N=k-l
bi=base.I64_extend_i32_s(N)+32768
if 4294967295<uint64(bi){P=l
goto g
}
y=j-l
bj=bi+base.I64_extend_i32_u(y)
if 4294967295<uint64(bj){P=l
goto g
}
O=base.I32_wrap_i64(bj)
if base.B2i32(l!=k)&base.B2i32(uint32(O)<=uint32(N))!=0{z=j
Q=k
goto c
}
aO=int32(uint32(N*3)>>1)
if uint32(O)<uint32(aO){goto B
}
aP=O
C:aQ=aP&-1024+1024
q=Fn30193(m,1,aQ)
a=m.M
if q!=0{goto D
}
bO= *_i32(a,uint32(l0)+8)
P=bO
g: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=P
E:aZ= *_i32(a,uint32(b)+16)
a0= *_i32(a,uint32(b)+28)
if a0<aZ{goto F
}
S=a0
G:a1= *_i32(a,uint32(b)+40)
if a1<S{goto H
}
T=a1
I:a2= *_i32(a,uint32(b)+52)
if a2<T{goto J
}
U=a2
K:a3= *_i32(a,uint32(b)+64)
if a3<U{goto L
}
V=a3
M:a4=0
if a4<V{goto N
}
a5=a4
O:A=base.I64_extend_i32_u(a5)
a6=2
a7=0
if A!=0{goto P
}
Q:bR=Fn38022(m,a6*base.I32_wrap_i64(A))
a=m.M
r=bR
h:if r!=0{goto R
}
bZ= *_i32(a,uint32(l8)+92)
if bZ==0{goto S
}
T:ab=0
i:s=d
t=ab
b:Fn38023(m,t)
a=m.M
Fn38023(m,o)
a=m.M
Fn38023(m,s)
a=m.M
b0= *_i32(a,uint32(b)+24)
Fn38023(m,b0)
a=m.M
b1= *_i32(a,uint32(l8)+92)
m.G0=b+80
return base.B2i32(b1==0)
l:bn= *_i32(a,uint32(l8)+92)
if bn==0{goto U
}
V:s=c
t=c
goto b
U: *_i32(a,uint32(l8)+92)=1
goto V
a:return 0
m:bt= *_i32(a,uint32(l8)+92)
if bt==0{goto W
}
X:s=c
t=c
goto b
W: *_i32(a,uint32(l8)+92)=1
goto X
n:ah=int32(int64(af)+int64(ag))
goto o
p:base.MemoryFill(m,d,int32(0),ai)
goto q
r:ak=4432
if 0<f{goto Y
}
C=ak
Z:p=4
al=u
am=aj
an=c
aa:ao=4
ap=31
aq= -32
D=(am+ap)&aq
*_i32(a,uint32(p+al-ao))=D
bx= *_i32(a,uint32(d)+8)
ar=bx+p
by= *_i32(a,uint32(ar-ao))
as=3312
*_i32(a,uint32(by))=D+as
E=(D+C+ap)&aq
*_i32(a,uint32(ar))=E
v= *_i32(a,uint32(d)+8)
bz= *_i32(a,uint32(v+p))
*_i32(a,uint32(bz))=E+as
at=E+C
F=an+2
if e&2147483646!=F{p=p+8
al=v
am=at
an=F
goto aa
}
if e&1==0{G=v
goto t
}
au=v
av=at
aw=F
goto s
Y:C=int32(int64(af)+int64(ak))
goto Z
u:h=G
aC=aB
ab:bB= *_i32(a,uint32(h))
*_i32(a,uint32(bB)+3236)=f
aD=4
bC= *_i32(a,uint32(h+aD))
*_i32(a,uint32(bC)+3236)=f
bD= *_i32(a,uint32(h+8))
*_i32(a,uint32(bD)+3236)=f
bE= *_i32(a,uint32(h+12))
*_i32(a,uint32(bE)+3236)=f
H=aC+aD
if e&2147483644!=H{h=h+16
aC=H
goto ab
}
if aA==0{goto e
}
aE=H
goto v
x:bL= *_i32(a,uint32(l8)+92)
if bL==0{goto ac
}
ad:ab=c
goto i
ac: *_i32(a,uint32(l8)+92)=1
goto ad
f: *_i32(a,uint32(l0)+4)=aX+R
*_i32(a,uint32(l0))=int32(int64(aW<<(uint(R)%32))|int64(aY))
goto E
y:aI=32
aJ=aI-i
aK=int32(uint32(w)>>(uint(aJ)%32))
aL=x-aJ
aM=aI
aN=int32(int64(w<<(uint(i)%32))|int64(J))
goto z
ae:aW=aK
aX=aL
R=aU
aY=aV
goto f
c: *_u16(a,uint32(z))=uint16(L)
aS=z+2
*_i32(a,uint32(l0)+12)=aS
aT=16
aU=K-aT
aV=int32(uint32(L)>>(uint(aT)%32))
if 31<K{K=aU
j=aS
k=Q
L=aV
goto A
}
goto ae
D:if l==j{goto j
}
if y==0{goto j
}
bP= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,q,bP,y)
j:bQ= *_i32(a,uint32(l0)+8)
Fn38023(m,bQ)
a=m.M
aR=aQ+q
*_i32(a,uint32(l0)+16)=aR
*_i32(a,uint32(l0)+8)=q
z=q+y
Q=aR
goto c
B:aP=aO
goto C
F:S=aZ
goto G
H:T=S
goto I
J:U=T
goto K
L:V=U
goto M
N:a5=V
goto O
P:b3=base.I64_div_u_s(int64(2147418112),A)
bk=base.I64_extend_i32_u(a6)
if 4294967295<uint64(A*bk){r=a7
goto h
}
if uint64(b3)<uint64(bk){r=a7
goto h
}
goto Q
R:W=0
af:n=b+16+W*12
Fn30132(m,l0,o,r,n)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
a8= *_i32(a,uint32(n))
if a8<=0{goto k
}
bT= *_i32(a,uint32(n)+4)
X=0
a9=a8
Y=bT
ag:bU=int32(*_u8(a,uint32(Y)))
if bU==0{goto ah
}
if X!=0{goto k
}
ba=1
ai:bb=1
bc=a9-bb
if bc!=0{X=ba
a9=bc
Y=Y+bb
goto ag
}
bd=0
Z=bd
aa=bd
aj:bV= *_i32(a,uint32(n)+4)
be=0
*_u8(a,uint32(bV+Z))=uint8(be)
bW= *_i32(a,uint32(n)+8)
*_u16(a,uint32(bW+aa))=uint16(be)
bf=Z+1
bX= *_i32(a,uint32(n))
if bf<bX{Z=bf
aa=aa+2
goto aj
}
k:bg=W+1
if bg!=5{W=bg
goto af
}
bY=Fn30133(m,l0,l4,0,l3,b+12,b+16,l8)
a=m.M
ab=r
goto i
ah:ba=X
goto ai
S: *_i32(a,uint32(l8)+92)=1
goto T
}
func Fn30288(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,aF,aG,aH,aI,aJ,J,o,aK,b,t,K,aL,L,aM,aN int32
var aO,k,aP,aQ,aR,aS,N,O,P,c,f,l,p,i,Q,u int32
var v,R,aT,aU,aV,aW,aX,S,T,w,U,V,W,q,aY,x int32
var aZ,a0,a1,y,g,z,d,X,Y,A,Z,B,aa,ab,ac,ad int32
var ae,C,a2,r,a3,a4,j,D,af,a5,ag,ah,a6,E,ai,a7 int32
var aj,ak,a8,al,am,an,F,ao,a9,ap,s,aq,ar,as,h,at int32
var e,au,av,G,aw,H,ax,ay,az,aA,aB,aC,ba,n,aD,bb int32
var aE,bc,bd,be int32
I=0
aF=m.G0
aG=m.G4
if aF-aG<65536{goto d
}
aH=m.G0
m.G0=aH-32
aI= *_i32(a,uint32(l0)+60)
if 0<aI{goto e
}
aE=I
f:bc=Fn30289(m,l0,aE)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=m.G0
m.G0=be+32
return bc
d:base.Wasm_trap_unreachable()
for{}
e:aJ= *_i32(a,uint32(l0)+240)
J=aJ-1
o= *_i32(a,uint32(l0)+344)
aK= *_i32(a,uint32(l0)+68)
b=aK
t=I
g:K=t<<2
aL= *_i32(a,uint32(o+72+K))
L= *_i32(a,uint32(b)+12)
aM= *_i32(a,uint32(o)+16)
aN= *_i32(a,uint32(l0)+4)
aO= *_i32(a,uint32(aN)+32)
k=m.T0[aO].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,aL,L*aM,L,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(o)+16)
if uint32(aQ)<uint32(J){goto h
}
aS= *_i32(a,uint32(b)+32)
N= *_i32(a,uint32(b)+12)
O=base.I32_rem_u_s(aS,N)
if O!=0{goto i
}
P=N
j:c=P
k:f= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+28)
p=base.I32_rem_u_s(l,f)
if 0<p{goto l
}
i=p
m:if c<=0{C=p
goto c
}
Q=l1+K
if i<=0{goto n
}
w=7
U=i<<(uint(w)%32)
V=l<<(uint(w)%32)
W=i&w
q=0
o:aY= *_i32(a,uint32(Q))
x= *_i32(a,uint32(k+q<<2))
aZ= *_i32(a,uint32(l0)+360)
a0= *_i32(a,uint32(aZ)+8)
m.T0[a0].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,b,aY,x,q<<3,0,l)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y=V+x
if U!=0{goto p
}
q:g=int32(*_u16(a,uint32(y-128)))
z=0
if base.B2i32(uint32(i)<8)==z{goto r
}
Z=z
s:B=V+x+Z<<7
aa=W
t: *_u16(a,uint32(B))=uint16(g)
ab=B+128
ac=aa-1
if ac!=0{B=ab
aa=ac
goto t
}
ad=ab
u:ae=q+1
if ae!=c{q=ae
goto o
}
C=ad
c:a2= *_i32(a,uint32(o)+16)
if a2!=J{n=C
goto b
}
r=l+i
a3=base.I32_div_u_s(r,f)
a4= *_i32(a,uint32(b)+12)
if a4<=c{n=r
goto b
}
j=r<<7
if uint32(r)<uint32(f){goto v
}
if f<=0{goto w
}
al=7
am=f<<(uint(al)%32)
an=f&al
F=c
x:ao=k+F<<2
a9= *_i32(a,uint32(ao-4))
ap= *_i32(a,uint32(ao))
if j!=0{goto y
}
z:s=ap
aq=0
ar=a9
A:as=am+ar
h=int32(*_u16(a,uint32(as-128)))
at=0
if 8<=uint32(f){goto B
}
aw=at
C:H=s+aw<<7
ax=an
D: *_u16(a,uint32(H))=uint16(h)
ay=H+128
az=ax-1
if az!=0{H=ay
ax=az
goto D
}
aA=ay
E:aB=aq+1
if uint32(aB)<uint32(a3){s=s+am
aq=aB
ar=as
goto A
}
aC=F+1
ba= *_i32(a,uint32(b)+12)
if aC<ba{F=aC
goto x
}
n=aA
b:aD=t+1
bb= *_i32(a,uint32(l0)+60)
if aD<bb{b=b+84
t=aD
goto g
}
aE=n
goto f
a:return 0
h:aR= *_i32(a,uint32(b)+12)
c=aR
goto k
i:P=O
goto j
l:i=f-p
goto m
n:u=0
v=k
R=c
F:aT= *_i32(a,uint32(Q))
aU= *_i32(a,uint32(v))
aV= *_i32(a,uint32(l0)+360)
aW= *_i32(a,uint32(aV)+8)
m.T0[aW].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,b,aT,aU,u,0,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
S=u+8
T=R-1
if T!=0{u=S
v=v+4
R=T
goto F
}
C=S
goto c
p:base.MemoryFill(m,y,int32(0),U)
goto q
r:d=y
X=z
G: *_u16(a,uint32(d))=uint16(g)
*_u16(a,uint32(d+896))=uint16(g)
*_u16(a,uint32(d+768))=uint16(g)
*_u16(a,uint32(d+640))=uint16(g)
*_u16(a,uint32(d+512))=uint16(g)
*_u16(a,uint32(d+384))=uint16(g)
*_u16(a,uint32(d+256))=uint16(g)
*_u16(a,uint32(d+128))=uint16(g)
Y=d+1024
A=X+8
if i&2147483640!=A{d=Y
X=A
goto G
}
if W==0{ad=Y
goto u
}
Z=A
goto s
v:D=k+c<<2
af=c
H:a5= *_i32(a,uint32(D))
if j!=0{goto I
}
J:ag=D+4
ah=af+1
a6= *_i32(a,uint32(b)+12)
if ah<a6{D=ag
af=ah
goto H
}
n=ag
goto b
I:base.MemoryFill(m,a5,int32(0),j)
goto J
w:E=k+c<<2
ai=c
K:a7= *_i32(a,uint32(E))
if j!=0{goto L
}
M:aj=E+4
ak=ai+1
a8= *_i32(a,uint32(b)+12)
if ak<a8{E=aj
ai=ak
goto K
}
n=aj
goto b
L:base.MemoryFill(m,a7,int32(0),j)
goto M
y:base.MemoryFill(m,ap,int32(0),j)
goto z
B:e=s
au=at
N: *_u16(a,uint32(e))=uint16(h)
*_u16(a,uint32(e+896))=uint16(h)
*_u16(a,uint32(e+768))=uint16(h)
*_u16(a,uint32(e+640))=uint16(h)
*_u16(a,uint32(e+512))=uint16(h)
*_u16(a,uint32(e+384))=uint16(h)
*_u16(a,uint32(e+256))=uint16(h)
*_u16(a,uint32(e+128))=uint16(h)
av=e+1024
G=au+8
if f&2147483640!=G{e=av
au=G
goto N
}
if an==0{aA=av
goto E
}
aw=G
goto C
}
func Fn30292(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,aF,aG,aH,aI,aJ,J,o,aK,b,t,K,aL,L,aM,aN int32
var aO,k,aP,aQ,aR,aS,N,O,P,c,f,l,p,i,Q,u int32
var v,R,aT,aU,aV,aW,aX,S,T,w,U,V,W,q,aY,x int32
var aZ,a0,a1,y,g,z,d,X,Y,A,Z,B,aa,ab,ac,ad int32
var ae,C,a2,r,a3,a4,j,D,af,a5,ag,ah,a6,E,ai,a7 int32
var aj,ak,a8,al,am,an,F,ao,a9,ap,s,aq,ar,as,h,at int32
var e,au,av,G,aw,H,ax,ay,az,aA,aB,aC,ba,n,aD,bb int32
var aE,bc,bd,be int32
I=0
aF=m.G0
aG=m.G4
if aF-aG<65536{goto d
}
aH=m.G0
m.G0=aH-32
aI= *_i32(a,uint32(l0)+60)
if 0<aI{goto e
}
aE=I
f:bc=Fn30289(m,l0,aE)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=m.G0
m.G0=be+32
return bc
d:base.Wasm_trap_unreachable()
for{}
e:aJ= *_i32(a,uint32(l0)+240)
J=aJ-1
o= *_i32(a,uint32(l0)+344)
aK= *_i32(a,uint32(l0)+68)
b=aK
t=I
g:K=t<<2
aL= *_i32(a,uint32(o+72+K))
L= *_i32(a,uint32(b)+12)
aM= *_i32(a,uint32(o)+16)
aN= *_i32(a,uint32(l0)+4)
aO= *_i32(a,uint32(aN)+32)
k=m.T0[aO].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,aL,L*aM,L,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(o)+16)
if uint32(aQ)<uint32(J){goto h
}
aS= *_i32(a,uint32(b)+32)
N= *_i32(a,uint32(b)+12)
O=base.I32_rem_u_s(aS,N)
if O!=0{goto i
}
P=N
j:c=P
k:f= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+28)
p=base.I32_rem_u_s(l,f)
if 0<p{goto l
}
i=p
m:if c<=0{C=p
goto c
}
Q=l1+K
if i<=0{goto n
}
w=7
U=i<<(uint(w)%32)
V=l<<(uint(w)%32)
W=i&w
q=0
o:aY= *_i32(a,uint32(Q))
x= *_i32(a,uint32(k+q<<2))
aZ= *_i32(a,uint32(l0)+360)
a0= *_i32(a,uint32(aZ)+4)
m.T0[a0].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,b,aY,x,q<<3,0,l)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y=V+x
if U!=0{goto p
}
q:g=int32(*_u16(a,uint32(y-128)))
z=0
if base.B2i32(uint32(i)<8)==z{goto r
}
Z=z
s:B=V+x+Z<<7
aa=W
t: *_u16(a,uint32(B))=uint16(g)
ab=B+128
ac=aa-1
if ac!=0{B=ab
aa=ac
goto t
}
ad=ab
u:ae=q+1
if ae!=c{q=ae
goto o
}
C=ad
c:a2= *_i32(a,uint32(o)+16)
if a2!=J{n=C
goto b
}
r=l+i
a3=base.I32_div_u_s(r,f)
a4= *_i32(a,uint32(b)+12)
if a4<=c{n=r
goto b
}
j=r<<7
if uint32(r)<uint32(f){goto v
}
if f<=0{goto w
}
al=7
am=f<<(uint(al)%32)
an=f&al
F=c
x:ao=k+F<<2
a9= *_i32(a,uint32(ao-4))
ap= *_i32(a,uint32(ao))
if j!=0{goto y
}
z:s=ap
aq=0
ar=a9
A:as=am+ar
h=int32(*_u16(a,uint32(as-128)))
at=0
if 8<=uint32(f){goto B
}
aw=at
C:H=s+aw<<7
ax=an
D: *_u16(a,uint32(H))=uint16(h)
ay=H+128
az=ax-1
if az!=0{H=ay
ax=az
goto D
}
aA=ay
E:aB=aq+1
if uint32(aB)<uint32(a3){s=s+am
aq=aB
ar=as
goto A
}
aC=F+1
ba= *_i32(a,uint32(b)+12)
if aC<ba{F=aC
goto x
}
n=aA
b:aD=t+1
bb= *_i32(a,uint32(l0)+60)
if aD<bb{b=b+84
t=aD
goto g
}
aE=n
goto f
a:return 0
h:aR= *_i32(a,uint32(b)+12)
c=aR
goto k
i:P=O
goto j
l:i=f-p
goto m
n:u=0
v=k
R=c
F:aT= *_i32(a,uint32(Q))
aU= *_i32(a,uint32(v))
aV= *_i32(a,uint32(l0)+360)
aW= *_i32(a,uint32(aV)+4)
m.T0[aW].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,b,aT,aU,u,0,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
S=u+8
T=R-1
if T!=0{u=S
v=v+4
R=T
goto F
}
C=S
goto c
p:base.MemoryFill(m,y,int32(0),U)
goto q
r:d=y
X=z
G: *_u16(a,uint32(d))=uint16(g)
*_u16(a,uint32(d+896))=uint16(g)
*_u16(a,uint32(d+768))=uint16(g)
*_u16(a,uint32(d+640))=uint16(g)
*_u16(a,uint32(d+512))=uint16(g)
*_u16(a,uint32(d+384))=uint16(g)
*_u16(a,uint32(d+256))=uint16(g)
*_u16(a,uint32(d+128))=uint16(g)
Y=d+1024
A=X+8
if i&2147483640!=A{d=Y
X=A
goto G
}
if W==0{ad=Y
goto u
}
Z=A
goto s
v:D=k+c<<2
af=c
H:a5= *_i32(a,uint32(D))
if j!=0{goto I
}
J:ag=D+4
ah=af+1
a6= *_i32(a,uint32(b)+12)
if ah<a6{D=ag
af=ah
goto H
}
n=ag
goto b
I:base.MemoryFill(m,a5,int32(0),j)
goto J
w:E=k+c<<2
ai=c
K:a7= *_i32(a,uint32(E))
if j!=0{goto L
}
M:aj=E+4
ak=ai+1
a8= *_i32(a,uint32(b)+12)
if ak<a8{E=aj
ai=ak
goto K
}
n=aj
goto b
L:base.MemoryFill(m,a7,int32(0),j)
goto M
y:base.MemoryFill(m,ap,int32(0),j)
goto z
B:e=s
au=at
N: *_u16(a,uint32(e))=uint16(h)
*_u16(a,uint32(e+896))=uint16(h)
*_u16(a,uint32(e+768))=uint16(h)
*_u16(a,uint32(e+640))=uint16(h)
*_u16(a,uint32(e+512))=uint16(h)
*_u16(a,uint32(e+384))=uint16(h)
*_u16(a,uint32(e+256))=uint16(h)
*_u16(a,uint32(e+128))=uint16(h)
av=e+1024
G=au+8
if f&2147483640!=G{e=av
au=G
goto N
}
if an==0{aA=av
goto E
}
aw=G
goto C
}
func Fn30389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,q,k,n,aL,aM,j,o,r,aN,aO,aP,L,f,N,s int32
var p,t,u,O,aQ,v,g,w,P,Q,R,S,T,b,U,x int32
var V,W,X,y,z,Y,aR,Z,A,B,aa,ab,C,D,aS,ac int32
var c,ad,ae,aT,aU,aV,af,aW,aX,aY,aZ,a0,E,ag,ah,ai int32
var aj,F,ak,al,a1,am,an,G,ao,a2,ap,aq,ar,h,H,as int32
var d,at,au,av,aw,ax,I,ay,az,aA,aB,i,J,aC,e,aD int32
var aE,aF,aG,aH,K,aI,aJ,aK int32
l=0
q= *_i32(a,uint32(l0)+236)
k= *_i32(a,uint32(l1)+12)
n=base.I32_div_s(q,k)
aL= *_i32(a,uint32(l0)+232)
aM= *_i32(a,uint32(l1)+8)
j=base.I32_div_s(aL,aM)
o=n*j
r=base.I32_div_s(o,int32(2))
aN= *_i32(a,uint32(l1)+28)
aO= *_i32(a,uint32(l0)+332)
aP= *_i32(a,uint32(aO)+20)
if aP!=0{goto c
}
L=3
d:f=aN<<(uint(L)%32)
if q<=0{goto b
}
N=f*j
s= *_i32(a,uint32(l0)+28)
p=N-s
if p<=0{goto b
}
t=p&7
u=l
e:O=2
aQ= *_i32(a,uint32(l2+u<<(uint(O)%32)))
v=aQ+s<<1
g=int32(*_u16(a,uint32(v-O)))
if t!=0{goto f
}
S=v
T=p
g:if base.B2i32(4294967288<uint32(s-N))==0{goto h
}
i:W=u+1
if W!=q{u=W
goto e
}
b:if k<=0{goto a
}
if f==0{goto a
}
if 0<n{goto j
}
aB=f&7
i=base.I32_div_s(r,o)
J=0
k:aC= *_i32(a,uint32(l3+J<<2))
if base.B2i32(uint32(f)<8)==0{goto l
}
aH=aC
m:K=aH
aI=aB
n: *_u16(a,uint32(K))=uint16(i)
aJ=aI-1
if aJ!=0{K=K+2
aI=aJ
goto n
}
o:aK=J+1
if aK!=k{J=aK
goto k
}
a:return
c:L=l
goto d
f:w=v
P=t
p: *_u16(a,uint32(w))=uint16(g)
Q=w+2
R=P-1
if R!=0{w=Q
P=R
goto p
}
S=Q
T=p-t
goto g
h:b=S
U=T+8
q: *_u16(a,uint32(b))=uint16(g)
*_u16(a,uint32(b+14))=uint16(g)
*_u16(a,uint32(b+12))=uint16(g)
*_u16(a,uint32(b+10))=uint16(g)
x=8
*_u16(a,uint32(b+x))=uint16(g)
*_u16(a,uint32(b+6))=uint16(g)
*_u16(a,uint32(b+4))=uint16(g)
*_u16(a,uint32(b+2))=uint16(g)
V=U-x
if x<V{b=b+16
U=V
goto q
}
goto i
j:if 0<j{goto r
}
ar=f&7
h=base.I32_div_s(r,o)
H=0
s:as= *_i32(a,uint32(l3+H<<2))
if base.B2i32(uint32(f)<8)==0{goto t
}
ax=as
u:I=ax
ay=ar
v: *_u16(a,uint32(I))=uint16(h)
az=ay-1
if az!=0{I=I+2
ay=az
goto v
}
w:aA=H+1
if aA!=k{H=aA
goto s
}
goto a
r:X=j&7
y=l
z=l
x:Y=2
aR= *_i32(a,uint32(l3+z<<(uint(Y)%32)))
Z=0
A=aR
B=Z
aa=Z
y:ab=0
C=ab
D=ab
z:aS= *_i32(a,uint32(l2+y<<(uint(Y)%32)+D<<2))
ac=aS+B<<1
if base.B2i32(uint32(j)<8)==0{goto A
}
ai=ac
aj=C
B:F=ai
ak=aj
al=X
C:a1=int32(*_i16(a,uint32(F)))
am=ak+a1
an=al-1
if an!=0{F=F+2
ak=am
al=an
goto C
}
G=am
D:ao=D+1
if ao!=n{C=G
D=ao
goto z
}
a2=base.I32_div_s(G+r,o)
*_u16(a,uint32(A))=uint16(a2)
ap=aa+1
if ap!=f{A=A+2
B=j+B
aa=ap
goto y
}
aq=z+1
if aq!=k{y=n+y
z=aq
goto x
}
goto a
A:c=ac
ad=C
ae=j&2147483640
E:aT=int32(*_i16(a,uint32(c+14)))
aU=int32(*_i16(a,uint32(c+12)))
aV=int32(*_i16(a,uint32(c+10)))
af=8
aW=int32(*_i16(a,uint32(c+af)))
aX=int32(*_i16(a,uint32(c+6)))
aY=int32(*_i16(a,uint32(c+4)))
aZ=int32(*_i16(a,uint32(c+2)))
a0=int32(*_i16(a,uint32(c)))
E=aT+(aU+(aV+(aW+(aX+(aY+(aZ+(ad+a0)))))))
ag=c+16
ah=ae-af
if ah!=0{c=ag
ad=E
ae=ah
goto E
}
if X==0{G=E
goto D
}
ai=ag
aj=E
goto B
t:d=as
at=f& -8
F: *_u16(a,uint32(d))=uint16(h)
*_u16(a,uint32(d+14))=uint16(h)
*_u16(a,uint32(d+12))=uint16(h)
*_u16(a,uint32(d+10))=uint16(h)
au=8
*_u16(a,uint32(d+au))=uint16(h)
*_u16(a,uint32(d+6))=uint16(h)
*_u16(a,uint32(d+4))=uint16(h)
*_u16(a,uint32(d+2))=uint16(h)
av=d+16
aw=at-au
if aw!=0{d=av
at=aw
goto F
}
if ar==0{goto w
}
ax=av
goto u
l:e=aC
aD=f& -8
G: *_u16(a,uint32(e))=uint16(i)
*_u16(a,uint32(e+14))=uint16(i)
*_u16(a,uint32(e+12))=uint16(i)
*_u16(a,uint32(e+10))=uint16(i)
aE=8
*_u16(a,uint32(e+aE))=uint16(i)
*_u16(a,uint32(e+6))=uint16(i)
*_u16(a,uint32(e+4))=uint16(i)
*_u16(a,uint32(e+2))=uint16(i)
aF=e+16
aG=aD-aE
if aG!=0{e=aF
aD=aG
goto G
}
if aB==0{goto o
}
aH=aF
goto m
}
func Fn30394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,q,k,n,aL,aM,j,o,r,aN,aO,aP,L,f,N,s int32
var p,t,u,O,aQ,v,g,w,P,Q,R,S,T,b,U,x int32
var V,W,X,y,z,Y,aR,Z,A,B,aa,ab,C,D,aS,ac int32
var c,ad,ae,aT,aU,aV,af,aW,aX,aY,aZ,a0,E,ag,ah,ai int32
var aj,F,ak,al,a1,am,an,G,ao,a2,ap,aq,ar,h,H,as int32
var d,at,au,av,aw,ax,I,ay,az,aA,aB,i,J,aC,e,aD int32
var aE,aF,aG,aH,K,aI,aJ,aK int32
l=0
q= *_i32(a,uint32(l0)+236)
k= *_i32(a,uint32(l1)+12)
n=base.I32_div_s(q,k)
aL= *_i32(a,uint32(l0)+232)
aM= *_i32(a,uint32(l1)+8)
j=base.I32_div_s(aL,aM)
o=n*j
r=base.I32_div_s(o,int32(2))
aN= *_i32(a,uint32(l1)+28)
aO= *_i32(a,uint32(l0)+332)
aP= *_i32(a,uint32(aO)+20)
if aP!=0{goto c
}
L=3
d:f=aN<<(uint(L)%32)
if q<=0{goto b
}
N=f*j
s= *_i32(a,uint32(l0)+28)
p=N-s
if p<=0{goto b
}
t=p&7
u=l
e:O=2
aQ= *_i32(a,uint32(l2+u<<(uint(O)%32)))
v=aQ+s<<1
g=int32(*_u16(a,uint32(v-O)))
if t!=0{goto f
}
S=v
T=p
g:if base.B2i32(4294967288<uint32(s-N))==0{goto h
}
i:W=u+1
if W!=q{u=W
goto e
}
b:if k<=0{goto a
}
if f==0{goto a
}
if 0<n{goto j
}
aB=f&7
i=base.I32_div_s(r,o)
J=0
k:aC= *_i32(a,uint32(l3+J<<2))
if base.B2i32(uint32(f)<8)==0{goto l
}
aH=aC
m:K=aH
aI=aB
n: *_u16(a,uint32(K))=uint16(i)
aJ=aI-1
if aJ!=0{K=K+2
aI=aJ
goto n
}
o:aK=J+1
if aK!=k{J=aK
goto k
}
a:return
c:L=l
goto d
f:w=v
P=t
p: *_u16(a,uint32(w))=uint16(g)
Q=w+2
R=P-1
if R!=0{w=Q
P=R
goto p
}
S=Q
T=p-t
goto g
h:b=S
U=T+8
q: *_u16(a,uint32(b))=uint16(g)
*_u16(a,uint32(b+14))=uint16(g)
*_u16(a,uint32(b+12))=uint16(g)
*_u16(a,uint32(b+10))=uint16(g)
x=8
*_u16(a,uint32(b+x))=uint16(g)
*_u16(a,uint32(b+6))=uint16(g)
*_u16(a,uint32(b+4))=uint16(g)
*_u16(a,uint32(b+2))=uint16(g)
V=U-x
if x<V{b=b+16
U=V
goto q
}
goto i
j:if 0<j{goto r
}
ar=f&7
h=base.I32_div_s(r,o)
H=0
s:as= *_i32(a,uint32(l3+H<<2))
if base.B2i32(uint32(f)<8)==0{goto t
}
ax=as
u:I=ax
ay=ar
v: *_u16(a,uint32(I))=uint16(h)
az=ay-1
if az!=0{I=I+2
ay=az
goto v
}
w:aA=H+1
if aA!=k{H=aA
goto s
}
goto a
r:X=j&7
y=l
z=l
x:Y=2
aR= *_i32(a,uint32(l3+z<<(uint(Y)%32)))
Z=0
A=aR
B=Z
aa=Z
y:ab=0
C=ab
D=ab
z:aS= *_i32(a,uint32(l2+y<<(uint(Y)%32)+D<<2))
ac=aS+B<<1
if base.B2i32(uint32(j)<8)==0{goto A
}
ai=ac
aj=C
B:F=ai
ak=aj
al=X
C:a1=int32(*_u16(a,uint32(F)))
am=ak+a1
an=al-1
if an!=0{F=F+2
ak=am
al=an
goto C
}
G=am
D:ao=D+1
if ao!=n{C=G
D=ao
goto z
}
a2=base.I32_div_s(G+r,o)
*_u16(a,uint32(A))=uint16(a2)
ap=aa+1
if ap!=f{A=A+2
B=j+B
aa=ap
goto y
}
aq=z+1
if aq!=k{y=n+y
z=aq
goto x
}
goto a
A:c=ac
ad=C
ae=j&2147483640
E:aT=int32(*_u16(a,uint32(c+14)))
aU=int32(*_u16(a,uint32(c+12)))
aV=int32(*_u16(a,uint32(c+10)))
af=8
aW=int32(*_u16(a,uint32(c+af)))
aX=int32(*_u16(a,uint32(c+6)))
aY=int32(*_u16(a,uint32(c+4)))
aZ=int32(*_u16(a,uint32(c+2)))
a0=int32(*_u16(a,uint32(c)))
E=aT+(aU+(aV+(aW+(aX+(aY+(aZ+(ad+a0)))))))
ag=c+16
ah=ae-af
if ah!=0{c=ag
ad=E
ae=ah
goto E
}
if X==0{G=E
goto D
}
ai=ag
aj=E
goto B
t:d=as
at=f& -8
F: *_u16(a,uint32(d))=uint16(h)
*_u16(a,uint32(d+14))=uint16(h)
*_u16(a,uint32(d+12))=uint16(h)
*_u16(a,uint32(d+10))=uint16(h)
au=8
*_u16(a,uint32(d+au))=uint16(h)
*_u16(a,uint32(d+6))=uint16(h)
*_u16(a,uint32(d+4))=uint16(h)
*_u16(a,uint32(d+2))=uint16(h)
av=d+16
aw=at-au
if aw!=0{d=av
at=aw
goto F
}
if ar==0{goto w
}
ax=av
goto u
l:e=aC
aD=f& -8
G: *_u16(a,uint32(e))=uint16(i)
*_u16(a,uint32(e+14))=uint16(i)
*_u16(a,uint32(e+12))=uint16(i)
*_u16(a,uint32(e+10))=uint16(i)
aE=8
*_u16(a,uint32(e+aE))=uint16(i)
*_u16(a,uint32(e+6))=uint16(i)
*_u16(a,uint32(e+4))=uint16(i)
*_u16(a,uint32(e+2))=uint16(i)
aF=e+16
aG=aD-aE
if aG!=0{e=aF
aD=aG
goto G
}
if aB==0{goto o
}
aH=aF
goto m
}
func Fn30981(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,Y,Z,aa,c,f,h,ab,ac,ad,ae,af,b,ag,ah,ai int32
var x,aj,ak,al,r,y,am,an,ao,ap,s,aq,ar,as,at,au int32
var av,aw,ax,ay,t,z,A,az,aA,aB,d,B,k,o,aC,aD int32
var u,aE,C,D,p,q,E,v,aF,aG,F,G,aH,H,aI,I int32
var w,J,aJ,K,i,l,aK,aL,aM,aN,aO,aP,aQ,L,aR,aS int32
var N,O,aT,aU,aV,aW,aX,g,P,Q,R,aY,aZ,a0,S,T int32
var a1,U,V,W,X,a2,a3,a4,a5,j,a6,e,a7,a8,a9,ba int32
var bb,bc int32
var bd,be,bf,bg int64
n=0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto i
}
aa=m.G0
c=aa-32
m.G0=c
f= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c)+8)=2
h= *_i32(a,uint32(l0)+496)
if h!=0{goto j
}
k:b=Fn30728(m,f,44,c+8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(c)+8)
if ah!=0{e=b
goto f
}
ai= *_i32(a,uint32(l1)+4)
x=Fn30819(m,l1,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+8)=x
if x!=0{e=b
goto f
}
bd= *_i64(a,uint32(l0)+472)
*_i64(a,uint32(b)+12)=bd
be= *_i64(a,uint32(l0)+464)
*_i64(a,uint32(b)+4)=be
ak= *_i32(a,uint32(l0)+476)
*_i32(a,uint32(b)+20)=ak
al= *_i32(a,uint32(l0)+468)
*_i32(a,uint32(b)+24)=al
r= *_i32(a,uint32(l0)+492)
y= *_i32(a,uint32(r)+36)
if y!=0{goto l
}
m:Q=l0+464
R=b+4
bf= *_i64(a,uint32(R)+8)
*_i64(a,uint32(Q)+8)=bf
bg= *_i64(a,uint32(R))
*_i64(a,uint32(Q))=bg
aY=int32(*_i16(a,uint32(b)+6))
*_i32(a,uint32(l0)+52)=aY
aZ=int32(*_i16(a,uint32(b)+10))
*_i32(a,uint32(l0)+56)=aZ
a0= *_i32(a,uint32(b)+12)
S=65535
T=16
*_i32(a,uint32(l0)+60)=(a0+S)>>(uint(T)%32)
a1= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+64)=(a1+S)>>(uint(T)%32)
U= *_i32(a,uint32(b)+20)
V= *_i32(a,uint32(b)+24)
if V<U{goto n
}
o:a4= *_i32(a,uint32(b)+40)
if a4==0{j=b
goto b
}
*_i32(a,uint32(l0)+496)=b
a5= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=a5|64
j=0
b:Fn30821(m,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
e=j
f:if e!=0{goto p
}
g:bc= *_i32(a,uint32(c)+8)
m.G0=c+32
return bc
i:base.Wasm_trap_unreachable()
for{}
j:ab= *_i32(a,uint32(h)+36)
Fn30730(m,f,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(h)+36)=0
ad= *_i32(a,uint32(h)+28)
Fn30730(m,f,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i64(a,uint32(h)+28)=0
Fn30730(m,f,h)
a=m.M
af=m.ExcPending
if af==0{*_i32(a,uint32(l0)+496)=0
goto k
}
a:return 0
l:am= *_i32(a,uint32(l1)+28)
an= *_i32(a,uint32(l1)+32)
ao= *_i32(a,uint32(l1)+36)
ap= *_i32(a,uint32(y))
s=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,c+12,am,an,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(c)+8)=s
if s==0{goto q
}
t=s
r:if t&255==2{goto s
}
P=t
t:if P!=0{j=b
goto b
}
goto m
q: *_i32(a,uint32(c)+28)=l0+132
*_i32(a,uint32(c)+24)=19735
*_i32(a,uint32(c)+20)=b
ar= *_i32(a,uint32(r)+36)
as= *_i32(a,uint32(ar)+8)
at=m.T0[as].(func(*base.Module,int32)int32)(m,c+12)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(c)+8)=at
av= *_i32(a,uint32(r)+36)
aw= *_i32(a,uint32(av)+4)
m.T0[aw].(func(*base.Module,int32))(m,c+12)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(c)+8)
t=ay
goto r
s:z= *_i32(a,uint32(l1)+4)
if uint32(z)<7{j=b
goto b
}
A= *_i32(a,uint32(l1)+32)
az=int32(*_u8(a,uint32(A)+1))
if 3<uint32(az){j=b
goto b
}
aA= *_i32(a,uint32(A)+2)
if aA!=z{j=b
goto b
}
aB=m.G0
d=aB-16
m.G0=d
*_i32(a,uint32(d)+12)=0
B= *_i32(a,uint32(l1)+28)
k= *_i32(a,uint32(l1)+32)
o= *_i32(a,uint32(l1)+36)
if uint32(o)<uint32(k+101){goto d
}
aC=int32(*_u8(a,uint32(k)+99))
aD=int32(*_u8(a,uint32(k)+100))
u=aC+(k+99+aD<<8)
if uint32(o)<uint32(u+36){g=n
goto c
}
aE=int32(*_u16(a,uint32(u)+18))
if uint32(aE)<18{g=n
goto c
}
C= *_i32(a,uint32(u)+32)
if C==0{g=n
goto c
}
D=C+k
p=D+2
if uint32(o)<uint32(p){goto d
}
q=int32(*_u16(a,uint32(D)))
*_i32(a,uint32(b)+40)=q
if uint32(o)<uint32(p+q<<2){goto d
}
if q==0{g=n
goto c
}
E=0
v=Fn30786(m,B,16,E,q,E,d+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+36)=v
aG= *_i32(a,uint32(d)+12)
if aG!=0{goto e
}
F= *_i32(a,uint32(b)+40)
G=F<<2
aH= *_i32(a,uint32(l0)+92)
H= *_i32(a,uint32(l0)+36)
if H<=0{goto h
}
aI= *_i32(a,uint32(l0)+40)
I=H
w=aI
u:J= *_i32(a,uint32(w))
aJ=int32(*_u16(a,uint32(J)+8))
if aJ!=7{goto v
}
*_i32(a,uint32(l0)+92)=J
h:if G!=0{goto w
}
N=v
O=F
x: *_i32(a,uint32(l0)+92)=aH
Fn37972(m,N,O,16,19736)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(d)+12)
if aU!=0{goto e
}
g=0
c:m.G0=d+16
*_i32(a,uint32(c)+8)=g
P=g
goto t
e:aV= *_i32(a,uint32(b)+36)
Fn30730(m,B,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i64(a,uint32(b)+36)=0
aX= *_i32(a,uint32(d)+12)
g=aX
goto c
d: *_i32(a,uint32(d)+12)=2
goto e
v:K=I-1
if K!=0{I=K
w=w+4
goto u
}
goto h
w:i=v
l=p
y:aK=int32(*_u8(a,uint32(l)))
aL=Fn30765(m,l0,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(i))=aL
aN=int32(*_u8(a,uint32(l+1)))
aO=Fn30765(m,l0,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(i+4))=aO
aQ=int32(*_i16(a,uint32(l+2)))
*_i32(a,uint32(i+12))=0
*_i32(a,uint32(i+8))=aQ
L=l+4
if uint32(L)<uint32(p+G){i=i+16
l=L
goto y
}
aR= *_i32(a,uint32(b)+40)
aS= *_i32(a,uint32(b)+36)
N=aS
O=aR
goto x
n:W=32768
X=16
a2=int32(uint32(V+W)>>(uint(X)%32))
*_u16(a,uint32(l0)+72)=uint16(a2)
a3=int32(uint32(U+W)>>(uint(X)%32))
*_u16(a,uint32(l0)+70)=uint16(a3)
goto o
p:a7= *_i32(a,uint32(e)+36)
Fn30730(m,f,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i64(a,uint32(e)+36)=0
a9= *_i32(a,uint32(e)+28)
Fn30730(m,f,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i64(a,uint32(e)+28)=0
Fn30730(m,f,e)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto g
goto g
}
func Fn31307(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,aW,aX,aY,b,g,aZ,S,a0,T,U,a1,h,c,a2,a3 int32
var V,W,v,X,i,Y,Z,aa,ab,ac,ad,n,e,w,ae,x int32
var af,ag,y,z,A,B,C,ah,o,ai,D,a4,a5,aj,ak,E int32
var F,al,am,a6,an,ao,a7,p,ap,aq,q,ar,as,G,a8,a9 int32
var at,au,H,I,av,aw,ba,ax,ay,bb,r,az,aA,s,aB,aC int32
var J,bc,bd,aD,aE,K,L,aF,aG,be,aH,aI,bf,N,O,P int32
var bg,bh,bi,bj,aJ,aK,t,bk,aL,bl,bm,aM,bn,bo,aN,Q int32
var R,aO,aP,bp,j,k,bq,aQ,br,aR,bs,aS,bt,aT,aU,l int32
var d,f,bu,bv,bw,aV int32
u=0
aW=m.G0
aX=m.G4
if aW-aX<65536{goto g
}
aY=m.G0
b=aY-16
m.G0=b
g= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(b)+8)=0
aZ= *_i32(a,uint32(l0)+556)
S=m.T0[aZ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1129333068,l1,b+4)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
*_i32(a,uint32(b)+12)=S
if S!=0{f=u
goto c
}
T= *_i32(a,uint32(b)+4)
if uint32(T)<12{d=u
goto a
}
U=Fn30818(m,l1,T,b+8)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
*_i32(a,uint32(b)+12)=U
if U!=0{f=u
goto c
}
h= *_i32(a,uint32(b)+8)
c=Fn30728(m,g,20,b+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
a3= *_i32(a,uint32(b)+12)
if a3!=0{f=c
goto c
}
V=int32(*_u16(a,uint32(h)))
W=8
v=V<<(uint(W)%32)|int32(uint32(V)>>(uint(W)%32))
*_u16(a,uint32(c))=uint16(v)
if 1<uint32(v&65535){d=c
goto a
}
X=int32(*_u16(a,uint32(h)+2))
i=8
Y=X<<(uint(i)%32)|int32(uint32(X)>>(uint(i)%32))
*_u16(a,uint32(l0)+712)=uint16(Y)
Z=int32(*_u16(a,uint32(h)+4))
aa=Z<<(uint(i)%32)|int32(uint32(Z)>>(uint(i)%32))
*_u16(a,uint32(l0)+700)=uint16(aa)
ab=int32(*_u16(a,uint32(h)+6))
ac=ab<<(uint(i)%32)|int32(uint32(ab)>>(uint(i)%32))
*_u16(a,uint32(c)+2)=uint16(ac)
ad=aa&65535
n=ad<<1
e= *_i32(a,uint32(b)+4)
if uint32(e)<uint32(n+12){d=c
goto a
}
w= *_i32(a,uint32(h)+8)
ae=8
x=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(ae)%32))^base.I32_rotr(w,ae)
if uint32(e)<=uint32(x){d=c
goto a
}
af=ac&65535
if uint32(e-x)<uint32(af<<2){d=c
goto a
}
if uint32(af)<uint32(Y&65535){d=c
goto a
}
ag=h+12
*_i32(a,uint32(c)+8)=ag
y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+4)=y+x
if v&65535!=1{N=e
O=y
goto e
}
if uint32(e)<uint32(n+24){d=c
goto a
}
z=ag+n
A= *_i32(a,uint32(z)+8)
B= *_i32(a,uint32(z)+4)
C= *_i32(a,uint32(z))
ah=8
o=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(ah)%32))^base.I32_rotr(C,ah)
if o!=0{goto h
}
p=e
ap=y
i:aq=8
q=int32(uint32((B^base.I32_rotr(B,int32(16)))&-16711936)>>(uint(aq)%32))^base.I32_rotr(B,aq)
if q!=0{goto j
}
r=p
az=ap
k:aA=8
s=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(aA)%32))^base.I32_rotr(A,aA)
if s==0{N=r
O=az
goto e
}
if uint32(r)<=uint32(s){d=c
goto a
}
aB=int32(*_u16(a,uint32(l0)+712))
if uint32(r-s)<uint32(aB<<1){d=c
goto a
}
aC=0
J=Fn30786(m,g,2,aC,aB,aC,b+12)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
bd= *_i32(a,uint32(b)+12)
if bd!=0{f=c
goto c
}
aD= *_i32(a,uint32(b)+8)
aE=int32(*_u16(a,uint32(l0)+712))
if aE!=0{goto l
}
f: *_i32(a,uint32(l0)+716)=J
bf= *_i32(a,uint32(b)+4)
N=bf
O=aD
e: *_i32(a,uint32(c)+16)=N
*_i32(a,uint32(c)+12)=O
*_i32(a,uint32(l0)+924)=c
P=0
bg=int32(*_u16(a,uint32(l0)+712))
bh=Fn30732(m,g,4,P,bg,P,b+12)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
*_i32(a,uint32(l0)+724)=bh
bj= *_i32(a,uint32(b)+12)
if bj!=0{f=c
goto c
}
aJ=0
aK=6
t= *_i32(a,uint32(l0)+924)
if t==aJ{l=aK
goto d
}
bk=int32(*_u16(a,uint32(l0)+700))
if uint32(bk)<=uint32(aJ){l=aK
goto d
}
aL=8
bl=int32(*_u16(a,uint32(t)+2))
bm= *_i32(a,uint32(t)+8)
aM=bm+0
bn=int32(*_u8(a,uint32(aM)))
bo=int32(*_u8(a,uint32(aM)+1))
aN=bn<<(uint(aL)%32)|bo
Q=int32(*_u16(a,uint32(l0)+712))
if uint32(bl)<uint32(aN+Q){l=aL
goto d
}
R=0
if Q==R{l=R
goto d
}
aO= *_i32(a,uint32(l0)+724)
aP=2
bp= *_i32(a,uint32(t)+4)
j=aO
k=bp+aN<<(uint(aP)%32)
m:bq=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(j))=uint8(bq)
aQ=1
br=int32(*_u8(a,uint32(k+aQ)))
*_u8(a,uint32(j+aQ))=uint8(br)
aR=2
bs=int32(*_u8(a,uint32(k+aR)))
*_u8(a,uint32(j+aR))=uint8(bs)
aS=3
bt=int32(*_u8(a,uint32(k+aS)))
*_u8(a,uint32(j+aS))=uint8(bt)
aT=4
aU=j+aT
if uint32(aU)<uint32(aO+Q<<(uint(aP)%32)){j=aU
k=k+aT
goto m
}
l=R
d:if l==0{aV=P
goto n
}
d=c
a: *_i32(a,uint32(b)+12)=8
f=d
c:Fn30820(m,l1,b+8)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
Fn30730(m,g,f)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
*_i32(a,uint32(l0)+924)=0
bw= *_i32(a,uint32(b)+12)
aV=bw
n:m.G0=b+16
return aV
g:base.Wasm_trap_unreachable()
for{}
b:return 0
h:if uint32(e)<=uint32(o){d=c
goto a
}
if uint32(e-o)<uint32(n){d=c
goto a
}
ai=0
D=Fn30786(m,g,2,ai,ad,ai,b+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(b)+12)
if a5!=0{f=c
goto c
}
aj= *_i32(a,uint32(b)+8)
ak=int32(*_u16(a,uint32(l0)+700))
if ak!=0{goto o
}
p: *_i32(a,uint32(l0)+708)=D
a7= *_i32(a,uint32(b)+4)
p=a7
ap=aj
goto i
o:E=o+aj
F=D
q:al=int32(*_u16(a,uint32(E)))
am=8
a6=al<<(uint(am)%32)|int32(uint32(al)>>(uint(am)%32))
*_u16(a,uint32(F))=uint16(a6)
an=2
ao=F+an
if uint32(ao)<uint32(D+ak<<1){E=E+an
F=ao
goto q
}
goto p
j:if uint32(p)<=uint32(q){d=c
goto a
}
ar=int32(*_u16(a,uint32(l0)+700))
if uint32(p-q)<uint32(ar<<1){d=c
goto a
}
as=0
G=Fn30786(m,g,2,as,ar,as,b+12)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
a9= *_i32(a,uint32(b)+12)
if a9!=0{f=c
goto c
}
at= *_i32(a,uint32(b)+8)
au=int32(*_u16(a,uint32(l0)+700))
if au!=0{goto r
}
s: *_i32(a,uint32(l0)+704)=G
bb= *_i32(a,uint32(b)+4)
r=bb
az=at
goto k
r:H=q+at
I=G
t:av=int32(*_u16(a,uint32(H)))
aw=8
ba=av<<(uint(aw)%32)|int32(uint32(av)>>(uint(aw)%32))
*_u16(a,uint32(I))=uint16(ba)
ax=2
ay=I+ax
if uint32(ay)<uint32(G+au<<1){H=H+ax
I=ay
goto t
}
goto s
l:K=s+aD
L=J
u:aF=int32(*_u16(a,uint32(K)))
aG=8
be=aF<<(uint(aG)%32)|int32(uint32(aF)>>(uint(aG)%32))
*_u16(a,uint32(L))=uint16(be)
aH=2
aI=L+aH
if uint32(aI)<uint32(J+aE<<1){K=K+aH
L=aI
goto u
}
goto f
goto f
}
func Fn31309(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,ar,as,at,c,P,Q,au,av,R,aw,S,T,U,ax,e int32
var b,ay,az,V,W,o,X,i,Y,d,p,q,aA,r,Z,j int32
var aa,s,t,u,ab,v,aB,w,k,x,ac,l,y,ad,g,z int32
var A,ae,B,af,ag,ah,ai,C,aj,D,E,ak,aC,F,al,G int32
var H,am,I,J,aD,aE,aF,aG,an,aH,ao,aI,K,aJ,aK,ap int32
var aL,aM,f,L,aq,aN,aO,aP,aQ,h,aR,aS,aT,N int32
var O int64
n=0
ar=m.G0
as=m.G4
if ar-as<65536{goto g
}
at=m.G0
c=at-16
m.G0=c
P= *_i32(a,uint32(l0)+100)
Q=0
*_i32(a,uint32(c)+8)=Q
au= *_i32(a,uint32(l0)+924)
if au==Q{N=3
goto e
}
av= *_i32(a,uint32(l0)+556)
R=m.T0[av].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1129270354,l1,c+4)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
*_i32(a,uint32(c)+12)=R
if R!=0{h=n
goto c
}
S= *_i32(a,uint32(l1)+8)
T= *_i32(a,uint32(c)+4)
if uint32(T)<14{h=n
goto c
}
U=Fn30818(m,l1,T,c+8)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(c)+12)=U
if U!=0{h=n
goto c
}
e= *_i32(a,uint32(c)+8)
b=Fn30728(m,P,88,c+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
az= *_i32(a,uint32(c)+12)
if az!=0{h=b
goto c
}
V=int32(*_u16(a,uint32(e)))
W=8
o=V<<(uint(W)%32)|int32(uint32(V)>>(uint(W)%32))
*_u16(a,uint32(b))=uint16(o)
if 1<uint32(o&65535){goto a
}
X=int32(*_u16(a,uint32(e)+2))
i=8
Y=X<<(uint(i)%32)|int32(uint32(X)>>(uint(i)%32))
*_u16(a,uint32(b)+2)=uint16(Y)
d= *_i32(a,uint32(c)+4)
p= *_i32(a,uint32(e)+4)
q=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(p,i)
if uint32(d)<=uint32(q){goto a
}
aA=base.I32_div_u_s(d-q,int32(6))
if uint32(aA)<uint32(Y&65535){goto a
}
r= *_i32(a,uint32(e)+8)
Z=int32(*_u16(a,uint32(e)+12))
j=8
aa=Z<<(uint(j)%32)|int32(uint32(Z)>>(uint(j)%32))
*_u16(a,uint32(b)+4)=uint16(aa)
s=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(r,j)
if uint32(d)<=uint32(s){goto a
}
if uint32(int32(uint32(d-s)>>2))<uint32(aa&65535){goto a
}
if o&65535!=1{f=d
goto d
}
if uint32(d)<34{goto a
}
t=d-4
u= *_i32(a,uint32(e)+14)
ab=8
v=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(ab)%32))^base.I32_rotr(u,ab)
if uint32(t)<=uint32(v){goto a
}
aB=base.I32_div_u_s(t-v,int32(6))
w= *_i32(a,uint32(c)+8)
k=w+v
x= *_i32(a,uint32(k))
ac=8
l=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(ac)%32))^base.I32_rotr(x,ac)
if uint32(aB)<uint32(l){goto a
}
*_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+16)=l
y= *_i32(a,uint32(e)+18)
ad=8
g=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(y,ad)
if uint32(d)<=uint32(g){goto a
}
if g!=0{goto h
}
*_i64(a,uint32(b)+24)=0
ai=k+l*6
i: *_i32(a,uint32(b)+36)=ai
C= *_i32(a,uint32(e)+22)
aj=8
D=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(aj)%32))^base.I32_rotr(C,aj)
if uint32(d)<=uint32(D){goto a
}
E=0
*_i32(a,uint32(b)+76)=E
O=0
*_i64(a,uint32(b)+68)=O
*_i64(a,uint32(b)+52)=O
*_u16(a,uint32(b)+48)=uint16(E)
*_i64(a,uint32(b)+40)=O
if D!=0{goto j
}
ak=E
k: *_i32(a,uint32(b)+32)=ak
aC=int32(*_u8(a,uint32(l0)+788))
if aC&1==0{f=d
goto d
}
F= *_i32(a,uint32(e)+26)
al=8
G=int32(uint32((F^base.I32_rotr(F,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(F,al)
if uint32(d)<=uint32(G){goto a
}
H= *_i32(a,uint32(e)+30)
am=8
I=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(am)%32))^base.I32_rotr(H,am)
if uint32(d)<=uint32(I){goto a
}
if I==0{f=d
goto d
}
J= *_i32(a,uint32(l0)+588)
aD= *_i32(a,uint32(l0)+784)
if aD==0{goto l
}
f:an=b+40
aH= *_i32(a,uint32(J)+52)
ao=m.T0[aH].(func(*base.Module,int32,int32,int32)int32)(m,l0,I+S,an)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
*_i32(a,uint32(c)+12)=ao
if ao!=0{goto a
}
K= *_i32(a,uint32(c)+4)
if G==0{f=K
goto d
}
aJ=int32(*_u16(a,uint32(b)+48))
if aJ==0{f=K
goto d
}
aK= *_i32(a,uint32(J)+48)
ap=m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,G+S,b+68,an,K)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
*_i32(a,uint32(c)+12)=ap
if ap!=0{goto a
}
aM= *_i32(a,uint32(c)+4)
f=aM
d: *_i32(a,uint32(b)+84)=f
L= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=L
*_i32(a,uint32(l0)+928)=b
*_i32(a,uint32(b)+12)=L+s
*_i32(a,uint32(b)+8)=L+q
N=0
e:m.G0=c+16
return N
g:base.Wasm_trap_unreachable()
for{}
b:return 0
c:Fn30820(m,l1,c+8)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
Fn30730(m,P,h)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
aT= *_i32(a,uint32(c)+12)
N=aT
goto e
a:aq= *_i32(a,uint32(l0)+588)
aN= *_i32(a,uint32(aq)+64)
m.T0[aN].(func(*base.Module,int32,int32))(m,l0,b+68)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
aP= *_i32(a,uint32(aq)+60)
m.T0[aP].(func(*base.Module,int32,int32))(m,l0,b+40)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(c)+12)=8
h=b
goto c
h:if uint32(t)<=uint32(g){goto a
}
z=g+w
A= *_i32(a,uint32(z))
ae=8
B=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(ae)%32))^base.I32_rotr(A,ae)
if uint32(int32(uint32(d-g)>>2))<uint32(B){goto a
}
*_i32(a,uint32(b)+28)=z
*_i32(a,uint32(b)+24)=B
af=k+l*6
ag=z+B<<2
if uint32(af)<uint32(ag){goto m
}
ah=ag
n:ai=ah
goto i
m:ah=af
goto n
j:ak=D+w
goto k
l:aE= *_i32(a,uint32(J)+16)
aF=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if aF!=0{goto a
}
goto f
goto f
}
func Fn31995(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,P,b,o,z,A,s,c,p,Q,R,S,T,U,B,V int32
var C,W,X,Y,Z,aa,ab,D,ac,d,h,ad,t,i,ae,u int32
var j,af,ag,ah,ai,aj,v,E,ak,F,q,e,r,al,G,am int32
var an,k,ao,w,ap,H,I,J,g,x,aq,ar,as,at,K,L int32
var au,N,av,y,O,l,aw int32
var f,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int64
var aM int64
_,_,_=W,Y,ah
n=0
P=m.G0
b=P-80
m.G0=b
f=0
*_i64(a,uint32(l3)+60)=f
*_i64(a,uint32(l3)+52)=f
*_i64(a,uint32(l3)+44)=f
*_i64(a,uint32(l3)+36)=f
*_i64(a,uint32(l3)+28)=f
*_i64(a,uint32(l3)+20)=f
*_i64(a,uint32(l3)+12)=f
*_i64(a,uint32(l3)+4)=f
o=l3+68
base.MemoryFill(m,o,n,int32(65))
*_i32(a,uint32(l2)+3204)=n
*_i32(a,uint32(b)+76)=n
z=4
A=l2+z
s=l3+100
c=l3+z
p=n
e:Q= *_i32(a,uint32(l2))
R= *_i32(a,uint32(Q)+8)
S=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,l2,l1,p,b+76)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=1{goto f
}
U= *_i32(a,uint32(b)+76)
B=Fn35519(m,b+12,l1,p,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
C= *_i32(a,uint32(l2)+3204)
*_i32(a,uint32(l2)+3204)=C+1
W=Fn35529(m,A+C<<6,B)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn35521(m,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+76)
ab= *_i32(a,uint32(l2)+3204)
if ab<50{p=aa+p
goto e
}
*_i32(a,uint32(b)+8)=0
g:d=0
h:h=A+d<<6
ad= *_i32(a,uint32(h)+8)
t=int32(*_i16(a,uint32(h)+4))
if t<0{goto i
}
i=t>>5
j:if i==0{g=d
goto b
}
ae= *_i32(a,uint32(h)+16)
if t&2!=0{goto k
}
u=ae
l:j=int32(*_u16(a,uint32(u)))
if j==39{goto m
}
if 2<=i{goto n
}
o:q=0
p:if q==86{g=d
goto b
}
e=q<<4+25839264
r=q
q:al=int32(*_u16(a,uint32(e)))
if j!=al{goto r
}
am=int32(*_u16(a,uint32(e+16)))
if am==j{goto s
}
t:if r<0{g=d
goto b
}
k= *_i32(a,uint32(e+4))
*_u8(a,uint32(l3+84+k))=uint8(i)
*_u8(a,uint32(k+o))=uint8(j)
*_u8(a,uint32(k+s))=uint8(j)
ao=int32(*_u8(a,uint32(e+10)))
*_u8(a,uint32(k+(l3+116)))=uint8(ao)
w=int32(*_i16(a,uint32(e+8)))
if 0<w{goto u
}
J=w
v: *_i32(a,uint32(c+k<<2))=base.I32_extend16_s(J)
g=d
b:x=g+1
*_i32(a,uint32(b)+8)=x
aq= *_i32(a,uint32(l2)+3204)
if x<aq{d=x
goto h
}
w:ar=int32(*_u8(a,uint32(l3)+96))
if ar==0{goto c
}
as=int32(*_u8(a,uint32(l3)+98))
if as==0{goto c
}
at=int32(*_u8(a,uint32(l3)+97))
if at!=0{goto c
}
K=1
*_u8(a,uint32(l3)+129)=uint8(K)
L=115
*_u8(a,uint32(l3)+113)=uint8(L)
*_u8(a,uint32(l3)+97)=uint8(K)
*_u8(a,uint32(l3)+81)=uint8(L)
*_i32(a,uint32(l3)+56)=257
c:au=int32(*_u8(a,uint32(l3)+95))
if au==0{goto d
}
N=int32(*_u8(a,uint32(l3)+79))
if base.B2i32(N!=104)&base.B2i32(N!=75)==0{goto x
}
l=0
*_u8(a,uint32(l3)+126)=uint8(l)
*_u8(a,uint32(l3)+110)=uint8(l)
*_u8(a,uint32(l3)+94)=uint8(l)
*_u8(a,uint32(l3)+78)=uint8(l)
*_i32(a,uint32(l3)+44)=l
d:ax= *_i64(a,uint32(c)+56)
*_i64(a,uint32(l0)+64)=ax
ay= *_i64(a,uint32(c)+48)
*_i64(a,uint32(l0)+56)=ay
az= *_i64(a,uint32(c)+40)
*_i64(a,uint32(l0)+48)=az
aA= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l0)+40)=aA
aB= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l0)+32)=aB
aC= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l0)+24)=aC
aD= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+16)=aD
aE= *_i64(a,uint32(c))
*_i64(a,uint32(l0)+8)=aE
aF= *_i64(a,uint32(o)+8)
*_i64(a,uint32(l0)+80)=aF
aG= *_i64(a,uint32(o))
*_i64(a,uint32(l0)+72)=aG
aH= *_i64(a,uint32(l3)+92)
*_i64(a,uint32(l0)+96)=aH
aI= *_i64(a,uint32(l3)+84)
*_i64(a,uint32(l0)+88)=aI
aJ= *_i64(a,uint32(s))
*_i64(a,uint32(l0)+104)=aJ
aK= *_i64(a,uint32(s)+8)
*_i64(a,uint32(l0)+112)=aK
aL= *_i64(a,uint32(l3)+116)
*_i64(a,uint32(l0)+120)=aL
aM= *_i64(a,uint32(l3)+124)
*_i64(a,uint32(l0)+128)=aM
aw=int32(*_u8(a,uint32(l3)+132))
*_u8(a,uint32(l0)+136)=uint8(aw)
m.G0=b+80
return
f:D=0
*_i32(a,uint32(b)+8)=D
ac= *_i32(a,uint32(l2)+3204)
if ac<=D{goto w
}
goto g
a:return
i:i=ad
goto j
k:u=h+6
goto l
m:af=2
*_u16(a,uint32(b)+16)=uint16(af)
*_i32(a,uint32(b)+12)=26254004
Fn31996(m,l2,b+12,b+8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn35521(m,b+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+8)
g=aj
goto b
n:v=u+2
E=i-1
y:ak=int32(*_u16(a,uint32(v)))
if j!=ak{g=d
goto b
}
F=E-1
if F!=0{v=v+2
E=F
goto y
}
goto o
r:G=r+1
if G!=86{e=e+16
r=G
goto q
}
g=d
goto b
s:an=int32(*_i16(a,uint32(e+26)))
if an<=i{q=r+1
goto p
}
goto t
u:ap=int32(*_u16(a,uint32(h)+8))
H=int32(*_i16(a,uint32(h)+4))
if H<0{goto z
}
I=H>>5
A:J=I+w
goto v
z:I=ap
goto A
x:av=int32(*_u8(a,uint32(l3)+94))
if av!=0{goto d
}
y=1
*_u8(a,uint32(l3)+126)=uint8(y)
O=97
*_u8(a,uint32(l3)+110)=uint8(O)
*_u8(a,uint32(l3)+94)=uint8(y)
*_u8(a,uint32(l3)+78)=uint8(O)
*_u8(a,uint32(l3)+132)=uint8(y)
*_i32(a,uint32(l3)+44)= -259
goto d
}
func Fn33493(m*base.Module,l0 int32)int32{a:=m.M
var Y,Z,aa,g,ab,ac,c,b,ad,h,i,A,ae,af,j,ag int32
var ah,ai,aj,B,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,e,k,ax,ay,l,az,aA,aB,n,aC,aD,aE,o,aF,aG int32
var aH,aI,C,p,aJ,aK,aL,aM,D,E,aN,aO,F,aP,aQ,G int32
var aR,aS,aT,aU,q,aV,aW,aX,aY,aZ,H,a0,a1,a2,I,J int32
var a3,r,a4,a5,a6,a7,K,a8,s,a9,ba,t,bb,bc,bd,be int32
var u,v,L,N,bf,O,bg,bh,w,bi,P,f,bj,d,bk,Q int32
var x,bl,bm,R,S,T,y,bn,bo,bp,U,bq,z,br,bs,V int32
var W,bt int32
var X,bu int64
var bv float64
_,_,_,_,_,_,_,_=ae,ai,am,aq,au,aN,aP,a0
Y=m.G0
Z=m.G4
if Y-Z<65536{goto d
}
aa=m.G0
m.G0=aa-32
g=Fn34278(m,360)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if g!=0{goto e
}
f:bt=m.G0
m.G0=bt+32
return g
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:ac=m.G0
c=ac-16
m.G0=c
b=Fn31847(m,g,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
h=2
*_u16(a,uint32(b)+224)=uint16(h)
i=26254004
*_i32(a,uint32(b)+220)=i
*_u16(a,uint32(b)+160)=uint16(h)
*_i32(a,uint32(b)+156)=i
*_u16(a,uint32(b)+96)=uint16(h)
*_i32(a,uint32(b)+92)=i
*_i32(a,uint32(b))=25883752
A=284
ae=Fn34402(m,b+A,l0+A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
j=0
*_i32(a,uint32(b)+356)=j
X=0
*_i64(a,uint32(b)+344)=X
*_i64(a,uint32(b)+320)=X
*_i32(a,uint32(c)+12)=j
ag= *_i32(a,uint32(b))
ah= *_i32(a,uint32(ag)+108)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,j,1,c+12)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
B=1
ak= *_i32(a,uint32(b))
al= *_i32(a,uint32(ak)+108)
am=m.T0[al].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,B,B,c+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b))
ap= *_i32(a,uint32(ao)+108)
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,2,1,c+12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b))
at= *_i32(a,uint32(as)+108)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,3,1,c+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=m.G0
e=aw-16
m.G0=e
if l0==b{goto b
}
k= *_i32(a,uint32(b)+348)
if k!=0{goto g
}
h: *_i32(a,uint32(b)+348)=0
if l0!=b{goto i
}
j:E=156
aN=Fn35527(m,b+E,l0+E)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
F=220
aP=Fn35527(m,b+F,l0+F)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
G= *_i32(a,uint32(b)+320)
if G!=0{goto k
}
l: *_i32(a,uint32(b)+320)=0
aU= *_i32(a,uint32(l0)+320)
if aU!=0{goto m
}
n:bv= *_f64(a,uint32(l0)+328)
*_f64(a,uint32(b)+328)=bv
aY= *_i32(a,uint32(l0)+340)
*_i32(a,uint32(b)+340)=aY
aZ=int32(*_u8(a,uint32(l0)+352))
*_u8(a,uint32(b)+352)=uint8(aZ)
H=92
a0=Fn35527(m,b+H,l0+H)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u16(a,uint32(l0)+336))
*_u16(a,uint32(b)+336)=uint16(a2)
I=284
J=b+I
Fn34404(m,J,l0+I)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
r= *_i32(a,uint32(b)+324)
if r!=0{goto o
}
p: *_i32(a,uint32(b)+324)=0
Fn35368(m,28248444)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
K= *_i32(a,uint32(l0)+324)
a8= *(*int32)(unsafe.Add(a,_consts[165]))
Fn37808(m,a8)
a=m.M
if K!=0{goto q
}
r:t= *_i32(a,uint32(l0)+356)
if t!=0{goto s
}
t:u= *_i32(a,uint32(b)+344)
if u!=0{goto u
}
v:bh= *_i32(a,uint32(l0)+344)
if bh==0{goto c
}
w=Fn34278(m,152)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if w==0{goto w
}
P=0
base.MemoryFill(m,w,P,int32(152))
*_i32(a,uint32(b)+344)=w
f=P
x:bj= *_i32(a,uint32(l0)+344)
d= *_i32(a,uint32(bj+f))
bk= *_i32(a,uint32(b)+344)
Q=bk+f
x= *_i32(a,uint32(Q))
if d==x{goto y
}
if x!=0{goto z
}
A: *_i32(a,uint32(Q))=d
if d!=0{bm= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=bm+1
}
y:R=f+4
if R!=152{f=R
goto x
}
c:S=0
*_i32(a,uint32(e)+12)=S
T= *_i32(a,uint32(b)+80)
if T==S{goto b
}
y=Fn15043(m,T,25862280,25838992,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if y==0{goto b
}
bo= *_i32(a,uint32(y))
bp= *_i32(a,uint32(bo)+156)
U=m.T0[bp].(func(*base.Module,int32)int32)(m,y)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if U==0{goto b
}
z=Fn34278(m,16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if z==0{goto B
}
Fn33478(m,z,J,U,e+12)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
V=z
C: *_i32(a,uint32(b)+348)=V
b:W=16
m.G0=e+W
m.G0=c+W
goto f
g:Fn33477(m,k)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn33742(m,k)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto h
i:l= *_i32(a,uint32(b)+76)
if l!=0{goto D
}
E:n= *_i32(a,uint32(b)+80)
if n!=0{goto F
}
G:o= *_i32(a,uint32(l0)+76)
if o!=0{goto H
}
C=0
I: *_i32(a,uint32(b)+76)=C
p= *_i32(a,uint32(l0)+80)
if p!=0{goto J
}
D=0
K: *_i32(a,uint32(b)+80)=D
bu= *_i64(a,uint32(l0)+84)
*_i64(a,uint32(b)+84)=bu
goto j
D:az= *_i32(a,uint32(l))
aA= *_i32(a,uint32(az)+4)
m.T0[aA].(func(*base.Module,int32))(m,l)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto E
F:aC= *_i32(a,uint32(n))
aD= *_i32(a,uint32(aC)+4)
m.T0[aD].(func(*base.Module,int32))(m,n)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto G
H:aF= *_i32(a,uint32(o))
aG= *_i32(a,uint32(aF)+12)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,o)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
C=aH
goto I
J:aJ= *_i32(a,uint32(p))
aK= *_i32(a,uint32(aJ)+16)
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,p)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
D=aL
goto K
k:aR=Fn33454(m,G)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn33742(m,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto l
m:q=Fn34278(m,564)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if q!=0{goto L
}
M: *_i32(a,uint32(b)+320)=q
goto n
L:aW= *_i32(a,uint32(l0)+320)
Fn33453(m,q,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto M
o:a4= *_i32(a,uint32(r))
a5= *_i32(a,uint32(a4)+4)
m.T0[a5].(func(*base.Module,int32))(m,r)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto p
q:s=Fn34278(m,840)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if s!=0{goto N
}
O: *_i32(a,uint32(b)+324)=s
goto r
N:Fn33603(m,s,K)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto O
s:bb= *_i32(a,uint32(t))
bc= *_i32(a,uint32(bb)+16)
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,t)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+356)=bd
goto t
u:v=0
P:L=v+u
N= *_i32(a,uint32(L))
if N!=0{goto Q
}
R:O=v+4
if O!=152{v=O
goto P
}
Fn34280(m,u)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(b)+344)=0
goto v
Q:Fn34825(m,N)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(L))=0
goto R
w: *_i32(a,uint32(b)+344)=0
goto c
z:Fn34825(m,x)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto A
B:V=0
goto C
}
func Fn33953(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,bx,H,by,i,c,I,bz,bA,bB,h,ak,al,bC,am,an int32
var bD,ao,ap,aq,j,ar,bE,bF,as,v,J,k,p,w,K,at int32
var bG,au,av,bH,aw,L,bI,ax,ay,az,aA,aB,aC,x,bJ,aD int32
var e,aE,bK,N,O,aF,bL,P,aG,bM,bN,aH,bO,aI,y,aJ int32
var aK,Q,aL,bP,bQ,aM,z,R,l,q,A,S,aN,bR,aO,aP int32
var bS,aQ,T,bT,aR,aS,aT,aU,aV,aW,B,bU,aX,f,aY,bV int32
var U,V,b,aZ,bW,a0,W,bX,a1,X,bY,a2,a3,a4,bZ,Y int32
var b0,a5,b1,a6,d,Z,aa,r,a7,a8,a9,b2,ba,b3,bb,C int32
var ab,n,s,D,ac,bc,b4,bd,be,b5,bf,ad,b6,bg,bh,bi int32
var bj,bk,bl,E,b7,bm,g,bn,b8,ae,af,b9,F,ca,cb,cc int32
var bo,bp,cd,ce,bq,cf,cg,ch,ci,u,G,cj,ag,ah,ck,br int32
var cl,ai,t,bs,cm,cn,co,cp,bt,cq,bu,bv,bw,aj,cr,cs int32
o=l0+380
i:bx= *_i32(a,uint32(l0)+388)
switch bx{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
default:}
v:bv= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(l0)+392)=bv
*_i32(a,uint32(l0)+380)=bv
bw=0
w: *_i32(a,uint32(l0)+388)=bw
goto i
x: *_i32(a,uint32(l1))= -1
return 192
j: *_i32(a,uint32(l0)+380)=aj
cr=Fn33955(m,l0,l2)
a=m.M
cs=m.ExcPending
if cs!=0{goto y
}
if cr!=0{goto i
}
goto x
s:bt= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+392)=bt
cq= *_i32(a,uint32(l0)+396)
if bt!=cq{goto z
}
bu=0
A: *_i32(a,uint32(l0)+388)=bu
goto i
e:bs= *_i32(a,uint32(l0)+4)
cm= *_i32(a,uint32(bs)+8)
cn= *_i32(a,uint32(bs))
co=int32(*_u16(a,uint32(cn+t>>5<<1)))
cp= *_i32(a,uint32(cm+co<<4+t&31<<2))
return cp
u:G= *_i32(a,uint32(l0)+380)
cj= *_i32(a,uint32(l0)+412)
ag=int32(*_i16(a,uint32(l0)+408))
if ag<0{goto B
}
ah=ag>>5
C:if G==ah{goto v
}
*_i32(a,uint32(o))=G+1
if uint32(G)<uint32(ah){goto D
}
ai=65535
E: *_i32(a,uint32(l1))=ai
t=ai
goto e
f:return u
t:cg= *_i32(a,uint32(l0)+380)
ch= *_i32(a,uint32(l0)+396)
if cg==ch{bw=0
goto w
}
ci=Fn33943(m,l0,l1,l0)
a=m.M
u=ci
goto f
r:H= *_i32(a,uint32(l0)+380)
by= *_i32(a,uint32(l0)+384)
if H==by{goto F
}
*_i32(a,uint32(l0)+380)=H+1
i= *_i32(a,uint32(l0)+376)
c=int32(*_u8(a,uint32(i+H)))
*_i32(a,uint32(l1))=c
I=base.I32_extend8_s(c)
if 0<=I{goto G
}
h= *_i32(a,uint32(l0)+384)
if I&-16== -32{goto H
}
if 29<uint32((I+62)&255){goto g
}
aF= *_i32(a,uint32(o))
if aF==h{goto g
}
bL=int32(*_u8(a,uint32(aF+i)))
P=(bL^ -128)&255
if 63<uint32(P){goto g
}
aG= *_i32(a,uint32(l0)+4)
bM= *_i32(a,uint32(aG)+8)
bN= *_i32(a,uint32(aG))
aH=1
bO=int32(*_u16(a,uint32(bN+c<<(uint(aH)%32))+3776))
aI=2
y= *_i32(a,uint32(bM+bO<<(uint(aI)%32)+P<<(uint(aI)%32)))
*_i32(a,uint32(l1))=c<<6&1984|P
aJ= *_i32(a,uint32(l0)+380)
aK=aJ+aH
*_i32(a,uint32(l0)+380)=aK
Q= *_i32(a,uint32(l1))
if Q<192{u=y
goto f
}
aL=int32(*_u8(a,uint32(int32(uint32(Q)>>5))+uint32(_consts[166])))
if aL==0{u=y
goto f
}
bP= *_i32(a,uint32(aL<<2)+uint32(_consts[167]))
if int32(uint32(bP)>>(uint(Q)%32))&1==0{u=y
goto f
}
bQ= *_i32(a,uint32(l0)+384)
if aK==bQ{u=y
goto f
}
aM=0
z= *_i32(a,uint32(l0)+376)
R= *_i32(a,uint32(l0)+380)
l=int32(*_u8(a,uint32(z+R)))
if uint32(l)<204{U=aM
goto l
}
if l!=234{goto I
}
J:q=65533
A=R+1
S= *_i32(a,uint32(l0)+384)
if A==S{f=q
goto b
}
if 224<=uint32(l){goto K
}
aW=A
B=l&31
L:bU=int32(*_u8(a,uint32(aW+z)))
aX=bU^ -128
if 63<uint32(aX&255){f=q
goto b
}
if 1023<uint32(B){goto M
}
if uint32(B)<12{goto N
}
f=aX&255|B<<6
b:aY=int32(*_u8(a,uint32(int32(uint32(f)>>5))+uint32(_consts[168])))
if aY==0{goto O
}
bV= *_i32(a,uint32(aY<<2)+uint32(_consts[169]))
U=int32(uint32(bV)>>(uint(f)%32))&1
l:V=U
m:if V==0{u=y
goto f
}
aj=aJ-1
goto j
F: *_i32(a,uint32(l1))= -1
return 192
G:bz= *_i32(a,uint32(l0)+4)
bA= *_i32(a,uint32(bz)+8)
bB= *_i32(a,uint32(bA+c<<2))
return bB
g:b= *_i32(a,uint32(o))
if 244<c{d=b
goto a
}
if h==b{d=b
goto a
}
if 240<=c{goto P
}
if 224<=c{goto Q
}
if c<194{d=b
goto a
}
b1=int32(*_u8(a,uint32(i+b)))
a6=(b1^ -128)&255
if 63<uint32(a6){d=b
goto a
}
*_i32(a,uint32(o))=b+1
r=c<<6+a6-12288
R: *_i32(a,uint32(l1))=r
if r==65533{goto S
}
a7=int32(uint32(r)>>10)
a8=(a7+55232)&65535
if uint32(a8)<192{goto h
}
a9=int32(*_u8(a,uint32(int32(uint32(a8)>>5))+uint32(_consts[166])))
if a9==0{goto h
}
b2= *_i32(a,uint32(a9<<2)+uint32(_consts[167]))
if int32(uint32(b2)>>(uint(a7)%32))&1==0{goto h
}
ba= *_i32(a,uint32(l0)+380)
b3= *_i32(a,uint32(l0)+384)
if ba==b3{goto h
}
bb=0
C= *_i32(a,uint32(l0)+376)
ab= *_i32(a,uint32(l0)+380)
n=int32(*_u8(a,uint32(C+ab)))
if uint32(n)<204{ae=bb
goto n
}
if n!=234{goto T
}
U:s=65533
D=ab+1
ac= *_i32(a,uint32(l0)+384)
if D==ac{g=s
goto c
}
if 224<=uint32(n){goto V
}
bl=D
E=n&31
W:b7=int32(*_u8(a,uint32(bl+C)))
bm=b7^ -128
if 63<uint32(bm&255){g=s
goto c
}
if 1023<uint32(E){goto X
}
if uint32(E)<12{goto Y
}
g=bm&255|E<<6
c:bn=int32(*_u8(a,uint32(int32(uint32(g)>>5))+uint32(_consts[168])))
if bn==0{goto Z
}
b8= *_i32(a,uint32(bn<<2)+uint32(_consts[169]))
ae=int32(uint32(b8)>>(uint(g)%32))&1
n:af=ae
o:if af==0{goto h
}
aj=ba-4
goto j
H:ak= *_i32(a,uint32(o))
if base.B2i32(h<=ak+1)&base.B2i32(0<=h)!=0{goto g
}
al=c&15
bC=int32(*_u8(a,uint32(al)+uint32(_consts[170])))
am=ak+i
an=int32(*_u8(a,uint32(am)))
if int32(uint32(bC)>>(uint(int32(uint32(an)>>5))%32))&1==0{goto g
}
bD=int32(*_u8(a,uint32(am+1)))
ao=(bD^ -128)&255
if 63<uint32(ao){goto g
}
*_i32(a,uint32(l1))=an<<6&4032|al<<12|ao
ap= *_i32(a,uint32(o))
aq=ap+2
*_i32(a,uint32(o))=aq
j= *_i32(a,uint32(l1))
if j<192{t=j
goto e
}
ar=int32(*_u8(a,uint32(int32(uint32(j)>>5))+uint32(_consts[166])))
if ar==0{t=j
goto e
}
bE= *_i32(a,uint32(ar<<2)+uint32(_consts[167]))
if int32(uint32(bE)>>(uint(j)%32))&1==0{t=j
goto e
}
if j&2096897!=3841{goto aa
}
ab:aj=ap-1
goto j
aa:bF= *_i32(a,uint32(l0)+384)
if aq==bF{t=j
goto e
}
as=0
v= *_i32(a,uint32(l0)+376)
J= *_i32(a,uint32(l0)+380)
k=int32(*_u8(a,uint32(v+J)))
if uint32(k)<204{N=as
goto p
}
if k!=234{goto ac
}
ad:p=65533
w=J+1
K= *_i32(a,uint32(l0)+384)
if w==K{e=p
goto d
}
if 224<=uint32(k){goto ae
}
aC=w
x=k&31
af:bJ=int32(*_u8(a,uint32(aC+v)))
aD=bJ^ -128
if 63<uint32(aD&255){e=p
goto d
}
if 1023<uint32(x){goto ag
}
if uint32(x)<12{goto ah
}
e=aD&255|x<<6
d:aE=int32(*_u8(a,uint32(int32(uint32(e)>>5))+uint32(_consts[168])))
if aE==0{goto ai
}
bK= *_i32(a,uint32(aE<<2)+uint32(_consts[169]))
N=int32(uint32(bK)>>(uint(e)%32))&1
p:O=N
q:if O==0{t=j
goto e
}
goto ab
ac:if uint32((k+28)&255)<10{N=as
goto p
}
goto ad
ae:if uint32(k)<=239{goto aj
}
if 244<uint32(k){e=p
goto d
}
av=int32(*_u8(a,uint32(w+v)))
bH=int32(*_i8(a,uint32(int32(uint32(av)>>4))+uint32(_consts[171])))
aw=k-240
if int32(uint32(bH)>>(uint(aw)%32))&1==0{e=p
goto d
}
L=J+2
if L==K{e=p
goto d
}
bI=int32(*_u8(a,uint32(L+v)))
ax=bI^ -128
if 63<uint32(ax&255){e=p
goto d
}
ay=ax
az=L
aA=av&63|aw<<6
ak:aB=az+1
if aB==K{e=p
goto d
}
aC=aB
x=ay&255|aA<<6
goto af
aj:at=k&15
bG=int32(*_u8(a,uint32(at)+uint32(_consts[170])))
au=int32(*_u8(a,uint32(w+v)))
if int32(uint32(bG)>>(uint(int32(uint32(au)>>5))%32))&1==0{e=p
goto d
}
ay=au&63
az=w
aA=at
goto ak
ag:e=int32(uint32(x)>>4)+55232
goto d
ah:O=0
goto q
ai:O=0
goto q
I:if uint32((l+28)&255)<10{U=aM
goto l
}
goto J
K:if uint32(l)<=239{goto al
}
if 244<uint32(l){f=q
goto b
}
aP=int32(*_u8(a,uint32(A+z)))
bS=int32(*_i8(a,uint32(int32(uint32(aP)>>4))+uint32(_consts[171])))
aQ=l-240
if int32(uint32(bS)>>(uint(aQ)%32))&1==0{f=q
goto b
}
T=R+2
if T==S{f=q
goto b
}
bT=int32(*_u8(a,uint32(T+z)))
aR=bT^ -128
if 63<uint32(aR&255){f=q
goto b
}
aS=aR
aT=T
aU=aP&63|aQ<<6
am:aV=aT+1
if aV==S{f=q
goto b
}
aW=aV
B=aS&255|aU<<6
goto L
al:aN=l&15
bR=int32(*_u8(a,uint32(aN)+uint32(_consts[170])))
aO=int32(*_u8(a,uint32(A+z)))
if int32(uint32(bR)>>(uint(int32(uint32(aO)>>5))%32))&1==0{f=q
goto b
}
aS=aO&63
aT=A
aU=aN
goto am
M:f=int32(uint32(B)>>4)+55232
goto b
N:V=0
goto m
O:V=0
goto m
k: *_i32(a,uint32(o))=aa
r=Z
goto R
an:Z=65533
aa=d
goto k
a:goto an
P:aZ=int32(*_u8(a,uint32(i+b)))
bW=int32(*_u8(a,uint32(int32(uint32(aZ)>>4))+uint32(_consts[172])))
a0=c&7
if int32(uint32(bW)>>(uint(a0)%32))&1==0{d=b
goto a
}
W=b+1
if h==W{goto ao
}
bX=int32(*_u8(a,uint32(i+W)))
a1=bX^128
if 63<uint32(a1){d=W
goto a
}
X=b+2
if h==X{d=h
goto a
}
bY=int32(*_u8(a,uint32(X+i)))
a2=(bY^ -128)&255
if 63<uint32(a2){d=X
goto a
}
Z=a1<<6|a2|(aZ<<12&258048|a0<<18)
aa=b+3
goto k
ao:d=h
goto a
Q:a3=c&15
a4=int32(*_u8(a,uint32(i+b)))
bZ=int32(*_u8(a,uint32(a3)+uint32(_consts[170])))
if int32(uint32(bZ)>>(uint(int32(uint32(a4)>>5))%32))&1==0{d=b
goto a
}
Y=b+1
if Y==h{d=h
goto a
}
b0=int32(*_u8(a,uint32(Y+i)))
a5=(b0^ -128)&255
if 63<uint32(a5){d=Y
goto a
}
Z=a4<<6&4032|a3<<12|a5
aa=b+2
goto k
S:return-195323
h:b9= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(b9))
ca= *_i32(a,uint32(F)+8)
cb= *_i32(a,uint32(F)+32)
if cb<=r{goto ap
}
bo= *_i32(a,uint32(F))
bp=1
cd=int32(*_u16(a,uint32(bo+r>>11<<(uint(bp)%32))+uint32(_consts[173])))
ce=int32(*_u16(a,uint32(bo+int32(uint32(r)>>4)&126+cd<<(uint(bp)%32))))
bq=r&31+ce<<2
aq:cf= *_i32(a,uint32(ca+bq<<2))
return cf
T:if uint32((n+28)&255)<10{ae=bb
goto n
}
goto U
V:if uint32(n)<=239{goto ar
}
if 244<uint32(n){g=s
goto c
}
be=int32(*_u8(a,uint32(D+C)))
b5=int32(*_i8(a,uint32(int32(uint32(be)>>4))+uint32(_consts[171])))
bf=n-240
if int32(uint32(b5)>>(uint(bf)%32))&1==0{g=s
goto c
}
ad=ab+2
if ad==ac{g=s
goto c
}
b6=int32(*_u8(a,uint32(ad+C)))
bg=b6^ -128
if 63<uint32(bg&255){g=s
goto c
}
bh=bg
bi=ad
bj=be&63|bf<<6
as:bk=bi+1
if bk==ac{g=s
goto c
}
bl=bk
E=bh&255|bj<<6
goto W
ar:bc=n&15
b4=int32(*_u8(a,uint32(bc)+uint32(_consts[170])))
bd=int32(*_u8(a,uint32(D+C)))
if int32(uint32(b4)>>(uint(int32(uint32(bd)>>5))%32))&1==0{g=s
goto c
}
bh=bd&63
bi=D
bj=bc
goto as
X:g=int32(uint32(E)>>4)+55232
goto c
Y:af=0
goto o
Z:af=0
goto o
ap:cc= *_i32(a,uint32(F)+36)
bq=cc
goto aq
B:ah=cj
goto C
D:ck= *_i32(a,uint32(l0)+420)
if ag&2!=0{goto at
}
br=ck
au:cl=int32(*_u16(a,uint32(G<<1+br)))
ai=cl
goto E
at:br=l0+410
goto au
z:bu=2
goto A
y:return 0
}
func Fn34336(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,E,c,F,G,H,I,J,K,L,N,O,P,Q,R,l int32
var S,n,T,U,V,W,X,Y,Z,aa,o,ab,p,ac,ad,ae int32
var af,ag,ah,ai,aj,q,ak,r,al,am,an,ao,ap,aq,ar,as int32
var s,at,t,f,au,av,u,aw,v,ax,ay,az,aA,d,aB,w int32
var aC,aD,aE,x,g,aF,aG,aH,y,z,aI,aJ,aK,aL,A,B int32
var aM,aN,aO,aP,i,j,aQ,aR,aS,C,aT,aU,aV,aW,e,k int32
var aX,b int32
var D int64
h=0
E=m.G0
c=E-16
m.G0=c
F= *_i32(a,uint32(l2))
if h<F{b=h
goto b
}
if l0!=0{goto m
}
n: *_i32(a,uint32(l2))=1
b=h
b:m.G0=c+16
return b
o:H=Fn37990(m,l0,9115655)
a=m.M
if H==0{goto p
}
T=Fn37990(m,l0,9113263)
a=m.M
if T==0{goto q
}
ac=Fn37990(m,l0,8868398)
a=m.M
if ac==0{goto r
}
al=Fn37990(m,l0,8868366)
a=m.M
if al!=0{goto s
}
am= *_i32(a,uint32(l2))
if am<=0{goto t
}
t=0
u:f=t
d:if f!=0{e=f
goto c
}
au= *_i32(a,uint32(l2))
if 0<au{b=h
goto b
}
s:Fn35368(m,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[177]))
if u==0{goto v
}
v=Fn35250(m,u,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[178]))
Fn37808(m,ay)
a=m.M
if v!=0{e=v
goto c
}
w:Fn34999(m,14,22305)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l2))
if aA<=0{goto x
}
g=0
y: *_i32(a,uint32(c)+12)=g
aF= *_i32(a,uint32(l2))
if 0<aF{goto z
}
Fn35368(m,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[177]))
if y!=0{goto A
}
z=Fn35240(m,20633,20634,0,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[177]))=z
aJ= *_i32(a,uint32(l2))
if 0<aJ{goto B
}
*_i32(a,uint32(z)+16)=21775
aK= *(*int32)(unsafe.Add(a,_consts[177]))
*_i32(a,uint32(aK)+20)=22306
aL= *(*int32)(unsafe.Add(a,_consts[177]))
A=aL
C:B=Fn35250(m,A,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if B!=0{goto D
}
aP=Fn37997(m,l0)
a=m.M
i=aP+1
j=Fn34278(m,i)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if j!=0{goto E
}
*_i32(a,uint32(l2))=7
B:aR= *(*int32)(unsafe.Add(a,_consts[178]))
Fn37808(m,aR)
a=m.M
Fn34337(m,c+12)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
b=0
goto b
m:G=int32(*_u8(a,uint32(l0)))
if G!=0{goto o
}
goto n
c:k=0
aX= *_i32(a,uint32(l2))
if k<aX{b=k
goto b
}
switch l1{case 0:goto F
case 1:goto G
case 2:goto H
case 3:goto I
default:b=k
goto b
}
p:I= *_i32(a,uint32(l2))
if I<=0{goto J
}
n=0
K:f=n
goto d
J:J= *(*int32)(unsafe.Add(a,_consts[174]))
if J==2{goto e
}
K=Fn35370(m,28250084)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto e
}
N=Fn34495(m,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[176]))=N
Fn34999(m,15,22369)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l2))
*(*int32)(unsafe.Add(a,_consts[175]))=Q
Fn35371(m,28250084)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f:S= *(*int32)(unsafe.Add(a,_consts[176]))
n=S
goto K
e:l= *(*int32)(unsafe.Add(a,_consts[175]))
if l<=0{goto f
}
*_i32(a,uint32(l2))=l
goto f
a:return 0
q:U= *_i32(a,uint32(l2))
if U<=0{goto L
}
p=0
M:f=p
goto d
L:V= *(*int32)(unsafe.Add(a,_consts[179]))
if V==2{goto g
}
W=Fn35370(m,28249756)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto g
}
Fn34333(m,9113263,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l2))
*(*int32)(unsafe.Add(a,_consts[180]))=Z
Fn35371(m,28249756)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
h:ab= *(*int32)(unsafe.Add(a,_consts[181]))
p=ab
goto M
g:o= *(*int32)(unsafe.Add(a,_consts[180]))
if o<=0{goto h
}
*_i32(a,uint32(l2))=o
goto h
r:ad= *_i32(a,uint32(l2))
if ad<=0{goto N
}
r=0
O:f=r
goto d
N:ae= *(*int32)(unsafe.Add(a,_consts[182]))
if ae==2{goto i
}
af=Fn35370(m,28249764)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto i
}
Fn34333(m,8868398,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l2))
*(*int32)(unsafe.Add(a,_consts[183]))=ai
Fn35371(m,28249764)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j:ak= *(*int32)(unsafe.Add(a,_consts[184]))
r=ak
goto O
i:q= *(*int32)(unsafe.Add(a,_consts[183]))
if q<=0{goto j
}
*_i32(a,uint32(l2))=q
goto j
t:an= *(*int32)(unsafe.Add(a,_consts[185]))
if an==2{goto k
}
ao=Fn35370(m,28249772)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto k
}
Fn34333(m,8868366,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l2))
*(*int32)(unsafe.Add(a,_consts[186]))=ar
Fn35371(m,28249772)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l:at= *(*int32)(unsafe.Add(a,_consts[187]))
t=at
goto u
k:s= *(*int32)(unsafe.Add(a,_consts[186]))
if s<=0{goto l
}
*_i32(a,uint32(l2))=s
goto l
v:aw= *(*int32)(unsafe.Add(a,_consts[178]))
Fn37808(m,aw)
a=m.M
goto w
x:d=Fn34278(m,64)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if d==0{goto P
}
D=0
*_i64(a,uint32(d)+44)=D
w=0
*_i32(a,uint32(d)+32)=w
*_i32(a,uint32(d)+52)=w
*_i64(a,uint32(d)+56)=D
*_i32(a,uint32(d))=25896260
Fn34332(m,d,l0,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn34494(m,d,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
x=aD
Q:g=x
goto y
P: *_i32(a,uint32(l2))=7
x=0
goto Q
z:Fn34337(m,c+12)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b=0
goto b
E:if i!=0{goto R
}
S:C=0
*_i32(a,uint32(c)+12)=C
aT= *(*int32)(unsafe.Add(a,_consts[177]))
Fn35252(m,aT,j,g,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[178]))
Fn37808(m,aV)
a=m.M
Fn34337(m,c+12)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if g==0{b=C
goto b
}
e=g
goto c
A:A=y
goto C
D:aN= *(*int32)(unsafe.Add(a,_consts[178]))
Fn37808(m,aN)
a=m.M
Fn34337(m,c+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=B
goto c
R:base.MemoryCopy(m,j,l0,i)
goto S
I:b=e+32
goto b
H:b=e+24
goto b
G:b=e+16
goto b
F:b=e+4
goto b
}
func Fn35394(m*base.Module,l0 int32){a:=m.M
var K,L,N,O,P,o,Q,p,q,r,s,e,c,t,u,v int32
var w,x,R,y,f,l,S,z,g,A,B,C,D,T,E,h int32
var n,U,F,i,d,j,G,V,W,X,Y,Z,aa,b,ab,ac int32
var ad,H,ae,af,ag,ah,ai,I,k,J,aj int32
var ak int64
K=m.G0
L=m.G4
if K-L<65536{goto g
}
N=m.G0
m.G0=N-32
O= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(O)+24)
o= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0)+24)
p=base.I32_div_s(o*Q,int32(100))
q= *_i32(a,uint32(l0)+20)
if q<p{goto h
}
r=q
i:s=P-(o+r)
if s<=0{goto a
}
e=l0+8
c=s
t=10
j:u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(e))
w=v+1
x= *_i32(a,uint32(u)+28)
if x<=w{goto k
}
R= *_i32(a,uint32(u))
y=12
f=R+v*y+y
l=w
l:S= *_i32(a,uint32(f))
if 0<=S{goto m
}
z=l+1
if z<x{f=f+12
l=z
goto l
}
g=0
d:if g==0{goto n
}
d=g
o:j= *_i32(a,uint32(d)+4)
G= *_i32(a,uint32(d)+8)
V= *_i32(a,uint32(G)+4)
if V==0{goto p
}
q:X=int32(*_u8(a,uint32(G)+8))
if X!=0{goto r
}
b=j
s:ab= *_i32(a,uint32(l0)+4)
Fn35261(m,ab,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
ad= *_i32(a,uint32(b)+4)
H=ad-1
*_i32(a,uint32(b)+4)=H
if H!=0{goto b
}
ae= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=ae-1
af= *_i32(a,uint32(b)+8)
if af==0{goto t
}
*_i32(a,uint32(b)+12)=0
b:ak= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=ak+1
I=c-1
if I==0{goto a
}
k=I
c:J=t-1
if J!=0{c=k
t=J
goto j
}
a:aj=m.G0
m.G0=aj+32
return
g:base.Wasm_trap_unreachable()
for{}
h:r=p
goto i
k:g=0
goto d
m: *_i32(a,uint32(e))=l
g=f
goto d
n: *_i32(a,uint32(l0)+8)= -1
A= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(e))
C=B+1
D= *_i32(a,uint32(A)+28)
if D<=C{goto u
}
T= *_i32(a,uint32(A))
E=12
h=T+B*E+E
n=C
v:U= *_i32(a,uint32(h))
if 0<=U{goto w
}
F=n+1
if F<D{h=h+12
n=F
goto v
}
i=0
f:if i==0{goto a
}
d=i
goto o
u:i=0
goto f
w: *_i32(a,uint32(e))=n
i=h
goto f
p:W= *_i32(a,uint32(l0)+40)
if j==W{k=c
goto c
}
goto q
r:Y= *_i32(a,uint32(j)+4)
if Y!=1{k=c
goto c
}
Z= *_i32(a,uint32(j)+8)
if Z!=0{k=c
goto c
}
aa= *_i32(a,uint32(d)+4)
b=aa
goto s
e:return
t:ag= *_i32(a,uint32(b))
ah= *_i32(a,uint32(ag)+4)
m.T0[ah].(func(*base.Module,int32))(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto e
}
goto b
goto b
}
func Fn37034(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,aF,ac,u,ad,D,E,aG,ae,v,af,F,aH,ag,G,ah int32
var H,aI,w,I,J,K,ai,aj,q,aJ,r,ak,f,al,aK,x int32
var L,am,aL,an,N,y,O,ao,aM,ap,P,Q,aq,aN,g,c int32
var h,aO,s,ar,i,as,aP,z,R,at,aQ,au,S,A,T,av int32
var aR,aw,U,V,ax,aS,d,j,k,aT,W,t,ay,l,aU,B int32
var X,az,aV,aA,Y,C,Z,aB,aW,aC,aa,ab,aD,aX,n,o int32
var p,aE,a int32
e=0
if uint32(l1)<=uint32(l0){a=e
goto a
}
if l0==0{a=e
goto a
}
if l1==0{a=e
goto a
}
if l2==0{a=e
goto a
}
aF=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
ac=aF-48
u=ac&255
if 9<uint32(u){a=e
goto a
}
ad=1
D=l0+ad
E=l1-l0
if E==ad{J=D
K=u
goto e
}
aG=int32(*(*uint8)(unsafe.Add(b,uint32(D))))
ae=(aG-48)&255
if 9<uint32(ae){w=D
I=u
goto f
}
v=u*10+ae
if 255<uint32(v){a=e
goto a
}
af=2
F=l0+af
if E==af{J=F
K=v
goto e
}
aH=int32(*(*uint8)(unsafe.Add(b,uint32(F))))
ag=(aH-48)&255
if 9<uint32(ag){w=F
I=v
goto f
}
G=v*10+ag
if 255<uint32(G){a=e
goto a
}
ah=3
H=l0+ah
if E==ah{J=H
K=G
goto e
}
aI=int32(*(*uint8)(unsafe.Add(b,uint32(H))))
if uint32((aI-48)&255)<10{a=e
goto a
}
w=H
I=G
f:if uint32(ac&255)<=9{ai=w
aj=I
q=w
goto g
}
a=e
a:return a
g: *(*uint8)(unsafe.Add(b,uint32(l2)))=uint8(aj)
if uint32(l1)<=uint32(ai){a=e
goto a
}
aJ=int32(*(*uint8)(unsafe.Add(b,uint32(q))))
if aJ!=46{a=e
goto a
}
r=q+1
ak=l1-r
if uint32(ak)<=uint32(l1){goto h
}
f=0
i:if uint32(l1)<=uint32(r){goto j
}
al=0
aK=int32(*(*uint8)(unsafe.Add(b,uint32(r))))
x=(aK-48)&255
if 10<=uint32(x){g=al
c=r
h=al
goto b
}
L=q+2
am=1
if f==am{goto k
}
aL=int32(*(*uint8)(unsafe.Add(b,uint32(L))))
an=(aL-48)&255
if 9<uint32(an){goto l
}
N=0
y=x*10+an
if 255<uint32(y){a=N
goto a
}
O=q+3
ao=2
if f==ao{goto m
}
aM=int32(*(*uint8)(unsafe.Add(b,uint32(O))))
ap=(aM-48)&255
if 9<uint32(ap){g=ao
c=O
h=y
goto b
}
P=y*10+ap
if 255<uint32(P){a=N
goto a
}
Q=q+4
aq=3
if f==aq{goto n
}
aN=int32(*(*uint8)(unsafe.Add(b,uint32(Q))))
if uint32((aN-48)&255)<10{a=N
goto a
}
g=aq
c=Q
h=P
b:if g==0{goto o
}
*(*uint8)(unsafe.Add(b,uint32(l2+1)))=uint8(h)
if uint32(l1)<=uint32(c){goto p
}
aO=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if aO!=46{a=0
goto a
}
s=c+1
ar=l1-s
if uint32(ar)<=uint32(l1){goto q
}
i=0
r:if uint32(l1)<=uint32(s){goto s
}
as=0
aP=int32(*(*uint8)(unsafe.Add(b,uint32(s))))
z=(aP-48)&255
if 10<=uint32(z){d=s
j=as
k=as
goto c
}
R=c+2
at=1
if i==at{goto t
}
aQ=int32(*(*uint8)(unsafe.Add(b,uint32(R))))
au=(aQ-48)&255
if 9<uint32(au){goto u
}
S=0
A=z*10+au
if 255<uint32(A){a=S
goto a
}
T=c+3
av=2
if i==av{goto v
}
aR=int32(*(*uint8)(unsafe.Add(b,uint32(T))))
aw=(aR-48)&255
if 9<uint32(aw){d=T
j=av
k=A
goto c
}
U=A*10+aw
if 255<uint32(U){a=S
goto a
}
V=c+4
ax=3
if i==ax{goto w
}
aS=int32(*(*uint8)(unsafe.Add(b,uint32(V))))
if uint32((aS-48)&255)<10{a=S
goto a
}
d=V
j=ax
k=U
c:if j==0{goto x
}
*(*uint8)(unsafe.Add(b,uint32(l2+2)))=uint8(k)
if uint32(l1)<=uint32(d){goto y
}
aT=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if aT!=46{a=0
goto a
}
W=0
t=d+1
ay=l1-t
if uint32(ay)<=uint32(l1){goto z
}
l=W
A:if uint32(l1)<=uint32(t){goto B
}
aU=int32(*(*uint8)(unsafe.Add(b,uint32(t))))
B=(aU-48)&255
if 10<=uint32(B){n=0
o=t
p=W
goto d
}
X=d+2
az=1
if l==az{goto C
}
aV=int32(*(*uint8)(unsafe.Add(b,uint32(X))))
aA=(aV-48)&255
if 9<uint32(aA){goto D
}
Y=0
C=B*10+aA
if 255<uint32(C){a=Y
goto a
}
Z=d+3
aB=2
if l==aB{goto E
}
aW=int32(*(*uint8)(unsafe.Add(b,uint32(Z))))
aC=(aW-48)&255
if 9<uint32(aC){n=aB
o=Z
p=C
goto d
}
aa=C*10+aC
if 255<uint32(aa){a=Y
goto a
}
ab=d+4
aD=3
if l==aD{goto F
}
aX=int32(*(*uint8)(unsafe.Add(b,uint32(ab))))
if uint32((aX-48)&255)<10{a=Y
goto a
}
n=aD
o=ab
p=aa
d:aE=0
if n==aE{a=aE
goto a
}
*(*uint8)(unsafe.Add(b,uint32(l2+3)))=uint8(p)
return base.B2i32(l1==o)
e:ai=J
aj=K
q=l1
goto g
h:f=ak
goto i
j:g=f
c=r
h=0
goto b
k:g=f
c=L
h=x
goto b
l:g=am
c=L
h=x
goto b
m:g=f
c=O
h=y
goto b
n:g=f
c=Q
h=P
goto b
o:return 0
p:return 0
q:i=ar
goto r
s:d=s
j=i
k=0
goto c
t:d=R
j=i
k=z
goto c
u:d=R
j=at
k=z
goto c
v:d=T
j=i
k=A
goto c
w:d=V
j=i
k=U
goto c
x:return 0
y:return 0
z:l=ay
goto A
B:n=l
o=t
p=W
goto d
C:n=l
o=X
p=B
goto d
D:n=az
o=X
p=B
goto d
E:n=l
o=Z
p=C
goto d
F:n=l
o=ab
p=aa
goto d
}
func Fn37467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var d,o,g,e,K,k,f,p,h,L,i,N,O,P,q,Q int64
var R,S,T,r,U,s,V,l,t,W,b int64
var X,Y,Z,c,u,aa,ab,ac,ad,v,ae,af,w,ag,ah,ai int32
var aj,ak,al,am,j,an,ao,ap,x,aq,ar,as,at,y,au,av int32
var z,aw,ax,ay,az,aA,aB,aC,aD,aE,A,aF,aG,B,aH,aI int32
var C,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,D,E,F,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,G,bg,bh,bi,bj,bk,bl,H,bm,I,n int32
var J,bn int32
_,_=aN,aT
d=0
X=m.G0
Y=m.G4
if X-Y<65536{goto i
}
Z=m.G0
c=Z-96
m.G0=c
switch l4{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
default:case 14:goto p
case 19:goto q
}
W=Fn37489(m,l0,l2,l3,l4)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
b=W
a:m.G0=c+96
return b
i:base.Wasm_trap_unreachable()
for{}
p: *_i64(a,uint32(c))= -4294967276
bm=m.G0
I=bm-16
*_i32(a,uint32(I)+12)=c
n=c
l=int64(1)<<(uint(base.I64_extend_i32_u(int32(19)))%64)
r:J=n+4
*_i32(a,uint32(I)+12)=J
t=int64(*_i32(a,uint32(n)))
if 0<=t{n=J
l=l|int64(1)<<(uint(t)%64)
goto r
}
b=l|63
goto a
q:if uint64(l3)<=23{goto s
}
bf=2110
*_u16(a,uint32(l2)+18)=uint16(bf)
V= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=V|20
G= *_i32(a,uint32(l1)+uint32(_consts[188]))
bg=int32(*_u8(a,uint32(G)+16))
*_u8(a,uint32(l2)+11)=uint8(bg)
bh=int32(*_u8(a,uint32(l1)+15))
if bh!=0{goto t
}
bi= *_i32(a,uint32(l1)+uint32(_consts[189]))
bj= *_i32(a,uint32(G)+12)
bk=m.T0[bj].(func(*base.Module,int32)int32)(m,bi)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
H=bk
u: *_u16(a,uint32(l2)+16)=uint16(H)
b=24
goto a
o:if l1==0{b=d
goto a
}
ba= *_i32(a,uint32(l1)+uint32(_consts[189]))
bb= *_i32(a,uint32(l1)+uint32(_consts[188]))
bc= *_i32(a,uint32(bb)+8)
m.T0[bc].(func(*base.Module,int32))(m,ba)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
be= *_i32(a,uint32(l1)+8)
Fn38023(m,be)
a=m.M
*_i32(a,uint32(l1)+8)=0
Fn38023(m,l1)
a=m.M
b=d
goto a
n:if 8<=uint64(l3){goto v
}
s= -1
w:b=s
goto a
m:a3=int32(*_u8(a,uint32(l1)+16))
if a3==1{goto x
}
a6=0
*_u16(a,uint32(l2)+52)=uint16(a6)
T= *_i64(a,uint32(l2))
r=T&4294967223
*_i64(a,uint32(l2))=r|64
a7=int32(*_u8(a,uint32(l1)+13))
if a7!=1{b=d
goto a
}
U= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l2)+24)=U
*_i64(a,uint32(l2))=r|68
b=d
goto a
l:aY= *_i32(a,uint32(l1)+uint32(_consts[189]))
aZ= *_i32(a,uint32(l1)+uint32(_consts[188]))
a0= *_i32(a,uint32(aZ)+24)
a1=m.T0[a0].(func(*base.Module,int32)int32)(m,aY)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
b=base.I64_extend_i32_u(a1)-1
goto a
k:al= *_i32(a,uint32(l1))
if al!=0{b= -1
goto a
}
g=0
if l3==g{b=g
goto a
}
am=int32(*_u8(a,uint32(l1)+13))
if am!=0{b=g
goto a
}
j=l1+40
e=g
y: *_i64(a,uint32(c)+32)=l3-e
an= *_i32(a,uint32(l1)+uint32(_consts[189]))
ao= *_i32(a,uint32(l1)+uint32(_consts[188]))
ap= *_i32(a,uint32(ao)+36)
x=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,an,l2+base.I32_wrap_i64(e),c+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
K= *_i64(a,uint32(c)+32)
k=K+e
if x==2{goto z
}
f=k
A:switch x-1{case 0:goto B
case 1:goto C
case 2:goto D
default:}
d:if uint64(k)<uint64(l3){e=f
goto y
}
c:if f!=0{goto E
}
aX= *_i32(a,uint32(l1))
if aX!=0{goto F
}
q=0
G:b=q
goto a
j:o= -1
*_i64(a,uint32(l1)+32)=o
u=0
*_u8(a,uint32(l1)+15)=uint8(u)
*_u16(a,uint32(l1)+12)=uint16(u)
*_i64(a,uint32(l1)+24)=0
aa=Fn37502(m,l0,c+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if 0<=aa{goto H
}
I:if l0==0{goto J
}
v=Fn37471(m,l0)
a=m.M
if l1==0{goto f
}
ae= *_i32(a,uint32(v))
*_i32(a,uint32(l1))=ae
af= *_i32(a,uint32(v)+4)
w=af
K: *_i32(a,uint32(l1)+4)=w
f:b=o
goto a
L:ag= *_i32(a,uint32(l1)+uint32(_consts[189]))
ah= *_i32(a,uint32(l1)+uint32(_consts[188]))
ai= *_i32(a,uint32(ah)+20)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,ag,c+32,c+8)
a=m.M
ak=m.ExcPending
if ak==0{b=base.I64_extend_i32_u(aj)-1
goto a
}
b:return 0
H:ac=Fn37485(m,l0,c+8)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if 0<=ac{goto L
}
goto I
J:if l1==0{goto f
}
*_i32(a,uint32(l1))=18
w=0
goto K
C:aV= *_i32(a,uint32(l1))
if aV!=0{goto c
}
if l1!=0{goto M
}
N:goto c
z:f=e
goto A
D:aF=int32(*_u8(a,uint32(l1)+12))
if aF!=0{goto c
}
i=Fn37497(m,l0,j,8192)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if i<0{goto O
}
if i==0{goto P
}
O= *_i64(a,uint32(l1)+32)
if 0<=O{goto Q
}
*_i64(a,uint32(l1)+32)=i
R:aQ= *_i32(a,uint32(l1)+uint32(_consts[189]))
aR= *_i32(a,uint32(l1)+uint32(_consts[188]))
aS= *_i32(a,uint32(aR)+28)
aT=m.T0[aS].(func(*base.Module,int32,int32,int64)int32)(m,aQ,j,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
goto d
B:ar=1
*_u8(a,uint32(l1)+13)=uint8(ar)
as=int32(*_u8(a,uint32(l1)+12))
if as!=0{goto e
}
p=Fn37497(m,l0,j,1)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if p<0{goto S
}
if p==0{goto T
}
U:aC=int32(*_u8(a,uint32(l1)+17))
if aC!=1{goto e
}
if l1!=0{goto V
}
W:goto c
e:h= *_i64(a,uint32(l1)+32)
if h<0{goto X
}
aD=int32(*_u8(a,uint32(l1)+14))
if aD!=1{goto c
}
if uint64(k)<uint64(h){goto c
}
*_i64(a,uint32(l1)+24)=h
aE=1
*_u8(a,uint32(l1)+15)=uint8(aE)
A=base.I32_wrap_i64(h)
if A!=0{goto Y
}
Z:L= *_i64(a,uint32(l1)+24)
b=L
goto a
S:if l0==0{goto aa
}
y=Fn37471(m,l0)
a=m.M
if l1==0{goto g
}
au= *_i32(a,uint32(y))
*_i32(a,uint32(l1))=au
av= *_i32(a,uint32(y)+4)
z=av
ab: *_i32(a,uint32(l1)+4)=z
g:goto c
aa:if l1==0{goto g
}
*_i32(a,uint32(l1))=18
z=0
goto ab
T:aw=1
*_u8(a,uint32(l1)+12)=uint8(aw)
ax= *_i32(a,uint32(l1)+uint32(_consts[189]))
ay= *_i32(a,uint32(l1)+uint32(_consts[188]))
az= *_i32(a,uint32(ay)+32)
aA=m.T0[az].(func(*base.Module,int32)int32)(m,ax)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA==0{goto e
}
goto U
V: *_i32(a,uint32(l1)+4)=25
*_i32(a,uint32(l1))=21
goto W
X:if l1!=0{goto ac
}
ad:goto c
ac: *_i32(a,uint32(l1)+4)=0
*_i32(a,uint32(l1))=20
goto ad
Y:base.MemoryCopy(m,l2,j,A)
goto Z
O:if l0==0{goto ae
}
B=Fn37471(m,l0)
a=m.M
if l1==0{goto h
}
aH= *_i32(a,uint32(B))
*_i32(a,uint32(l1))=aH
aI= *_i32(a,uint32(B)+4)
C=aI
af: *_i32(a,uint32(l1)+4)=C
h:goto c
ae:if l1==0{goto h
}
*_i32(a,uint32(l1))=18
C=0
goto af
P:aJ=1
*_u8(a,uint32(l1)+12)=uint8(aJ)
aK= *_i32(a,uint32(l1)+uint32(_consts[189]))
aL= *_i32(a,uint32(l1)+uint32(_consts[188]))
aM= *_i32(a,uint32(aL)+32)
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,aK)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
N= *_i64(a,uint32(l1)+32)
if 0<=N{goto d
}
*_i64(a,uint32(l1)+32)=0
goto d
Q:aP=0
*_u8(a,uint32(l1)+14)=uint8(aP)
goto R
M: *_i32(a,uint32(l1)+4)=0
*_i32(a,uint32(l1))=20
goto N
E:aW=0
*_u8(a,uint32(l1)+14)=uint8(aW)
P= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l1)+24)=P+f
b=f
goto a
F:q= -1
goto G
x:a4=int32(*_u8(a,uint32(l1)+13))
if a4!=1{S= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=S&4294967223
b=d
goto a
}
a5=int32(*_u8(a,uint32(l1)+15))
if a5!=0{goto ag
}
D= *_i32(a,uint32(l1)+20)
if 4294967293<uint32(D){goto ah
}
E=D
ai:F=E
aj: *_u16(a,uint32(l2)+52)=uint16(F)
Q= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l2)+32)=Q
R= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=R|72
b=d
goto a
ag:F=0
goto aj
ah:E=8
goto ai
v:a8= *_i32(a,uint32(l1))
*_i32(a,uint32(l2))=a8
a9= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+4)=a9
s=8
goto w
s:if l1!=0{goto ak
}
al:b= -1
goto a
ak: *_i32(a,uint32(l1)+4)=0
*_i32(a,uint32(l1))=18
goto al
t:H=0
goto u
}
func Fn37854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ba,cC,b,cD,cE,cF,cG,cH,cI,bb,v,bc,w,bd,be,x int32
var bf,p,an,bg,ao,bh,bi,bj,ap,aq,bk,ar,bl,U,bm,h int32
var y,V,cJ,cK,bn,c,as,bo,z,bp,A,bq,br,B,bs,q int32
var at,bt,au,bu,bv,bw,av,aw,bx,ax,by,W,bz,i,C,X int32
var cL,cM,bA,d,ay,bB,D,bC,E,bD,bE,F,bF,r,az,bG int32
var aA,bH,bI,bJ,aB,aC,bK,aD,bL,Y,bM,j,G,Z,cN,cO int32
var bN,e,aE,bO,H,bP,I,bQ,bR,J,bS,s,aF,bT,aG,bU int32
var bV,bW,aH,aI,bX,aJ,bY,aa,bZ,k,K,ab,cP,cQ,b0,f int32
var aK,b1,L,b2,N,b3,b4,O,b5,t,aL,b6,aM,b7,b8,b9 int32
var aN,aO,ca,aP,cb,ac,cc,l,P,ad,cR,cS,cd,g,aQ,ce int32
var Q,cf,R,cg,ch,S,ci,u,aR,cj,aS,ck,cl,cm,aT,aU int32
var cn,aV,co,ae,cp,n,aW,af,cT,aX,o,ag,ah,ai,aj,ak int32
var aY,al,cU,cq,aZ,a0,cr,cV,cs,a1,a2,ct,cW,cu,a3,a4 int32
var cv,cX,cw,a5,a6,cx,cY,cy,am,a7,cZ,cz,cA,a8,c0,a9 int32
var cB,T int32
var c1,c2,c3 int64
ba=0
cC=m.G0
b=cC-32
m.G0=b
if 6<uint32(l0){T=ba
goto n
}
if l0==6{goto A
}
if l1!=0{goto B
}
c0= *_i32(a,uint32(l0<<2)+uint32(_consts[190]))
a9=c0
C:if a9!=0{goto D
}
cB=9324597
E:T=cB
n:m.G0=b+32
return T
g:T=0
goto n
A:if l1==0{goto F
}
c1= *(*int64)(unsafe.Add(a,_consts[191]))
*_i64(a,uint32(b)+16)=c1
c2= *(*int64)(unsafe.Add(a,_consts[192]))
*_i64(a,uint32(b)+8)=c2
c3= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(b))=c3
if l1&3==0{p=l1
goto h
}
bb=int32(*_u8(a,uint32(l1)))
if bb==0{goto G
}
if bb!=59{goto H
}
y=l1
o:V=y-l1
if V<=23{goto I
}
c=l1
J:as=Fn37852(m,0,b)
a=m.M
if as== -1{goto g
}
if c&3==0{q=c
goto i
}
bo=int32(*_u8(a,uint32(c)))
if bo==0{goto K
}
if bo!=59{goto L
}
C=c
p:X=C-c
if X<=23{goto M
}
d=c
N:ay=Fn37852(m,1,b)
a=m.M
if ay== -1{goto g
}
if d&3==0{r=d
goto j
}
bB=int32(*_u8(a,uint32(d)))
if bB==0{goto O
}
if bB!=59{goto P
}
G=d
q:Z=G-d
if Z<=23{goto Q
}
e=d
R:aE=Fn37852(m,2,b)
a=m.M
if aE== -1{goto g
}
if e&3==0{s=e
goto k
}
bO=int32(*_u8(a,uint32(e)))
if bO==0{goto S
}
if bO!=59{goto T
}
K=e
r:ab=K-e
if ab<=23{goto U
}
f=e
V:aK=Fn37852(m,3,b)
a=m.M
if aK== -1{goto g
}
if f&3==0{t=f
goto l
}
b1=int32(*_u8(a,uint32(f)))
if b1==0{goto W
}
if b1!=59{goto X
}
P=f
s:ad=P-f
if ad<=23{goto Y
}
g=f
Z:aQ=Fn37852(m,4,b)
a=m.M
if aQ== -1{goto g
}
if g&3==0{u=g
goto m
}
ce=int32(*_u8(a,uint32(g)))
if ce==0{goto aa
}
if ce!=59{goto ab
}
aW=g
t:af=aW-g
if af<=23{goto ac
}
ad:aX=Fn37852(m,5,b)
a=m.M
if aX== -1{goto g
}
*(*int32)(unsafe.Add(a,_consts[194]))=aX
*(*int32)(unsafe.Add(a,_consts[195]))=aQ
*(*int32)(unsafe.Add(a,_consts[196]))=aK
*(*int32)(unsafe.Add(a,_consts[197]))=aE
*(*int32)(unsafe.Add(a,_consts[198]))=ay
*(*int32)(unsafe.Add(a,_consts[190]))=as
o=as
ag=aX
ah=ay
ai=aQ
aj=aK
ak=aE
ae:if o!=0{goto af
}
aY=9324597
ag:al=Fn37997(m,aY)
a=m.M
if al!=0{goto ah
}
ai:cU=59
*_u8(a,uint32(al)+uint32(_consts[199]))=uint8(cU)
cq=al+28255361
if ah!=0{goto aj
}
aZ=9324597
ak:a0=Fn37997(m,aZ)
a=m.M
if a0!=0{goto al
}
am:cr=cq+a0
cV=59
*_u8(a,uint32(cr))=uint8(cV)
cs=cr+1
if ak!=0{goto an
}
a1=9324597
ao:a2=Fn37997(m,a1)
a=m.M
if a2!=0{goto ap
}
aq:ct=cs+a2
cW=59
*_u8(a,uint32(ct))=uint8(cW)
cu=ct+1
if aj!=0{goto ar
}
a3=9324597
as:a4=Fn37997(m,a3)
a=m.M
if a4!=0{goto at
}
au:cv=cu+a4
cX=59
*_u8(a,uint32(cv))=uint8(cX)
cw=cv+1
if ai!=0{goto av
}
a5=9324597
aw:a6=Fn37997(m,a5)
a=m.M
if a6!=0{goto ax
}
ay:cx=cw+a6
cY=59
*_u8(a,uint32(cx))=uint8(cY)
cy=cx+1
if ag!=0{goto az
}
am=9324597
aA:a7=Fn37997(m,am)
a=m.M
if a7!=0{goto aB
}
aC:cZ=0
*_u8(a,uint32(cy+a7))=uint8(cZ)
if o==ah{goto aD
}
cz=1
aE:if base.B2i32(o==ak)+cz+base.B2i32(o==aj)+base.B2i32(o==ai)+base.B2i32(o==ag)!=6{goto aF
}
cA=am
aG:T=cA
goto n
F:cD= *(*int32)(unsafe.Add(a,_consts[194]))
cE= *(*int32)(unsafe.Add(a,_consts[195]))
cF= *(*int32)(unsafe.Add(a,_consts[196]))
cG= *(*int32)(unsafe.Add(a,_consts[197]))
cH= *(*int32)(unsafe.Add(a,_consts[198]))
cI= *(*int32)(unsafe.Add(a,_consts[190]))
o=cI
ag=cD
ah=cH
ai=cE
aj=cF
ak=cG
goto ae
a:y=h
goto o
h:an= *_i32(a,uint32(p))
bg= -2139062144
if(16843008-an|an)&bg!=bg{ar=p
goto u
}
ao=p
bh=an
aH:bi=bh^993737531
bj= -2139062144
if(16843008-bi|bi)&bj!=bj{ar=ao
goto u
}
ap=ao+4
aq= *_i32(a,uint32(ap))
bk= -2139062144
if(16843008-aq|aq)&bk==bk{ao=ap
bh=aq
goto aH
}
ar=ap
u:bl=ar-1
aI:U=bl+1
bm=int32(*_u8(a,uint32(U)))
if bm==0{h=U
goto a
}
if bm!=59{bl=U
goto aI
}
h=U
goto a
H:v=l1+1
if v&3==0{goto aJ
}
bc=int32(*_u8(a,uint32(v)))
if bc==0{h=v
goto a
}
if bc==59{h=v
goto a
}
w=l1+2
if w&3==0{goto aK
}
bd=int32(*_u8(a,uint32(w)))
if bd==0{h=w
goto a
}
if bd==59{h=w
goto a
}
be=3
x=l1+be
if x&be==0{goto aL
}
bf=int32(*_u8(a,uint32(x)))
if bf==0{h=x
goto a
}
if bf==59{h=x
goto a
}
p=l1+4
goto h
G:y=l1
goto o
aJ:p=v
goto h
aK:p=w
goto h
aL:p=x
goto h
I:if V!=0{goto aM
}
aN:cJ=0
*_u8(a,uint32(V+b))=uint8(cJ)
cK=int32(*_u8(a,uint32(y)))
if cK!=0{goto aO
}
bn=l1
aP:c=bn
goto J
aM:base.MemoryCopy(m,b,l1,V)
goto aN
aO:bn=y+1
goto aP
b:C=i
goto p
i:at= *_i32(a,uint32(q))
bt= -2139062144
if(16843008-at|at)&bt!=bt{ax=q
goto v
}
au=q
bu=at
aQ:bv=bu^993737531
bw= -2139062144
if(16843008-bv|bv)&bw!=bw{ax=au
goto v
}
av=au+4
aw= *_i32(a,uint32(av))
bx= -2139062144
if(16843008-aw|aw)&bx==bx{au=av
bu=aw
goto aQ
}
ax=av
v:by=ax-1
aR:W=by+1
bz=int32(*_u8(a,uint32(W)))
if bz==0{i=W
goto b
}
if bz!=59{by=W
goto aR
}
i=W
goto b
L:z=c+1
if z&3==0{goto aS
}
bp=int32(*_u8(a,uint32(z)))
if bp==0{i=z
goto b
}
if bp==59{i=z
goto b
}
A=c+2
if A&3==0{goto aT
}
bq=int32(*_u8(a,uint32(A)))
if bq==0{i=A
goto b
}
if bq==59{i=A
goto b
}
br=3
B=c+br
if B&br==0{goto aU
}
bs=int32(*_u8(a,uint32(B)))
if bs==0{i=B
goto b
}
if bs==59{i=B
goto b
}
q=c+4
goto i
K:C=c
goto p
aS:q=z
goto i
aT:q=A
goto i
aU:q=B
goto i
M:if X!=0{goto aV
}
aW:cL=0
*_u8(a,uint32(b+X))=uint8(cL)
cM=int32(*_u8(a,uint32(C)))
if cM!=0{goto aX
}
bA=c
aY:d=bA
goto N
aV:base.MemoryCopy(m,b,c,X)
goto aW
aX:bA=C+1
goto aY
c:G=j
goto q
j:az= *_i32(a,uint32(r))
bG= -2139062144
if(16843008-az|az)&bG!=bG{aD=r
goto w
}
aA=r
bH=az
aZ:bI=bH^993737531
bJ= -2139062144
if(16843008-bI|bI)&bJ!=bJ{aD=aA
goto w
}
aB=aA+4
aC= *_i32(a,uint32(aB))
bK= -2139062144
if(16843008-aC|aC)&bK==bK{aA=aB
bH=aC
goto aZ
}
aD=aB
w:bL=aD-1
a0:Y=bL+1
bM=int32(*_u8(a,uint32(Y)))
if bM==0{j=Y
goto c
}
if bM!=59{bL=Y
goto a0
}
j=Y
goto c
P:D=d+1
if D&3==0{goto a1
}
bC=int32(*_u8(a,uint32(D)))
if bC==0{j=D
goto c
}
if bC==59{j=D
goto c
}
E=d+2
if E&3==0{goto a2
}
bD=int32(*_u8(a,uint32(E)))
if bD==0{j=E
goto c
}
if bD==59{j=E
goto c
}
bE=3
F=d+bE
if F&bE==0{goto a3
}
bF=int32(*_u8(a,uint32(F)))
if bF==0{j=F
goto c
}
if bF==59{j=F
goto c
}
r=d+4
goto j
O:G=d
goto q
a1:r=D
goto j
a2:r=E
goto j
a3:r=F
goto j
Q:if Z!=0{goto a4
}
a5:cN=0
*_u8(a,uint32(b+Z))=uint8(cN)
cO=int32(*_u8(a,uint32(G)))
if cO!=0{goto a6
}
bN=d
a7:e=bN
goto R
a4:base.MemoryCopy(m,b,d,Z)
goto a5
a6:bN=G+1
goto a7
d:K=k
goto r
k:aF= *_i32(a,uint32(s))
bT= -2139062144
if(16843008-aF|aF)&bT!=bT{aJ=s
goto x
}
aG=s
bU=aF
a8:bV=bU^993737531
bW= -2139062144
if(16843008-bV|bV)&bW!=bW{aJ=aG
goto x
}
aH=aG+4
aI= *_i32(a,uint32(aH))
bX= -2139062144
if(16843008-aI|aI)&bX==bX{aG=aH
bU=aI
goto a8
}
aJ=aH
x:bY=aJ-1
a9:aa=bY+1
bZ=int32(*_u8(a,uint32(aa)))
if bZ==0{k=aa
goto d
}
if bZ!=59{bY=aa
goto a9
}
k=aa
goto d
T:H=e+1
if H&3==0{goto ba
}
bP=int32(*_u8(a,uint32(H)))
if bP==0{k=H
goto d
}
if bP==59{k=H
goto d
}
I=e+2
if I&3==0{goto bb
}
bQ=int32(*_u8(a,uint32(I)))
if bQ==0{k=I
goto d
}
if bQ==59{k=I
goto d
}
bR=3
J=e+bR
if J&bR==0{goto bc
}
bS=int32(*_u8(a,uint32(J)))
if bS==0{k=J
goto d
}
if bS==59{k=J
goto d
}
s=e+4
goto k
S:K=e
goto r
ba:s=H
goto k
bb:s=I
goto k
bc:s=J
goto k
U:if ab!=0{goto bd
}
be:cP=0
*_u8(a,uint32(b+ab))=uint8(cP)
cQ=int32(*_u8(a,uint32(K)))
if cQ!=0{goto bf
}
b0=e
bg:f=b0
goto V
bd:base.MemoryCopy(m,b,e,ab)
goto be
bf:b0=K+1
goto bg
e:P=l
goto s
l:aL= *_i32(a,uint32(t))
b6= -2139062144
if(16843008-aL|aL)&b6!=b6{aP=t
goto y
}
aM=t
b7=aL
bh:b8=b7^993737531
b9= -2139062144
if(16843008-b8|b8)&b9!=b9{aP=aM
goto y
}
aN=aM+4
aO= *_i32(a,uint32(aN))
ca= -2139062144
if(16843008-aO|aO)&ca==ca{aM=aN
b7=aO
goto bh
}
aP=aN
y:cb=aP-1
bi:ac=cb+1
cc=int32(*_u8(a,uint32(ac)))
if cc==0{l=ac
goto e
}
if cc!=59{cb=ac
goto bi
}
l=ac
goto e
X:L=f+1
if L&3==0{goto bj
}
b2=int32(*_u8(a,uint32(L)))
if b2==0{l=L
goto e
}
if b2==59{l=L
goto e
}
N=f+2
if N&3==0{goto bk
}
b3=int32(*_u8(a,uint32(N)))
if b3==0{l=N
goto e
}
if b3==59{l=N
goto e
}
b4=3
O=f+b4
if O&b4==0{goto bl
}
b5=int32(*_u8(a,uint32(O)))
if b5==0{l=O
goto e
}
if b5==59{l=O
goto e
}
t=f+4
goto l
W:P=f
goto s
bj:t=L
goto l
bk:t=N
goto l
bl:t=O
goto l
Y:if ad!=0{goto bm
}
bn:cR=0
*_u8(a,uint32(b+ad))=uint8(cR)
cS=int32(*_u8(a,uint32(P)))
if cS!=0{goto bo
}
cd=f
bp:g=cd
goto Z
bm:base.MemoryCopy(m,b,f,ad)
goto bn
bo:cd=P+1
goto bp
f:aW=n
goto t
m:aR= *_i32(a,uint32(u))
cj= -2139062144
if(16843008-aR|aR)&cj!=cj{aV=u
goto z
}
aS=u
ck=aR
bq:cl=ck^993737531
cm= -2139062144
if(16843008-cl|cl)&cm!=cm{aV=aS
goto z
}
aT=aS+4
aU= *_i32(a,uint32(aT))
cn= -2139062144
if(16843008-aU|aU)&cn==cn{aS=aT
ck=aU
goto bq
}
aV=aT
z:co=aV-1
br:ae=co+1
cp=int32(*_u8(a,uint32(ae)))
if cp==0{n=ae
goto f
}
if cp!=59{co=ae
goto br
}
n=ae
goto f
ab:Q=g+1
if Q&3==0{goto bs
}
cf=int32(*_u8(a,uint32(Q)))
if cf==0{n=Q
goto f
}
if cf==59{n=Q
goto f
}
R=g+2
if R&3==0{goto bt
}
cg=int32(*_u8(a,uint32(R)))
if cg==0{n=R
goto f
}
if cg==59{n=R
goto f
}
ch=3
S=g+ch
if S&ch==0{goto bu
}
ci=int32(*_u8(a,uint32(S)))
if ci==0{n=S
goto f
}
if ci==59{n=S
goto f
}
u=g+4
goto m
aa:aW=g
goto t
bs:u=Q
goto m
bt:u=R
goto m
bu:u=S
goto m
ac:if af!=0{goto bv
}
bw:cT=0
*_u8(a,uint32(af+b))=uint8(cT)
goto ad
bv:base.MemoryCopy(m,b,g,af)
goto bw
af:aY=o+8
goto ag
ah:base.MemoryCopy(m,int32(28255360),aY,al)
goto ai
aj:aZ=ah+8
goto ak
al:base.MemoryCopy(m,cq,aZ,a0)
goto am
an:a1=ak+8
goto ao
ap:base.MemoryCopy(m,cs,a1,a2)
goto aq
ar:a3=aj+8
goto as
at:base.MemoryCopy(m,cu,a3,a4)
goto au
av:a5=ai+8
goto aw
ax:base.MemoryCopy(m,cw,a5,a6)
goto ay
az:am=ag+8
goto aA
aB:base.MemoryCopy(m,cy,am,a7)
goto aC
aD:cz=2
goto aE
aF:cA=28255360
goto aG
B:a8=Fn37852(m,l0,l1)
a=m.M
if a8== -1{T=ba
goto n
}
*_i32(a,uint32(l0<<2)+uint32(_consts[190]))=a8
a9=a8
goto C
D:cB=a9+8
goto E
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
