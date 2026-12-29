//go:build !arm64 && !amd64

package p192
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p191"
"math"
"unsafe"
)
func Fn417(m*base.Module,l0 int32){a:=m.M
var aX,aY,aZ,p,a0,a1,a2,i,j,k,d,R,S,T,U,V int32
var W,q,X,Y,r,Z,aa,s,ab,ac,ad,ae,t,u,v,w int32
var af,ag,x,ah,ai,aj,b,ak,y,al,a3,a4,a5,a6,a7,a8 int32
var am,z,A,an,a9,e,ba,bb,bc,bd,l,n,f,ao,ap,aq int32
var ar,as,at,B,au,av,C,aw,ax,D,ay,az,aA,aB,E,F int32
var G,H,aC,aD,I,aE,aF,aG,c,aH,J,aI,be,bf,bg,bh int32
var bi,bj,aJ,K,L,aK,bk,g,bl,bm,bn,bo,bp,aL,bq,br int32
var aM,bs,bt,aN,bu,bv,bw,bx,aO,by,aP,bz,aQ,bA,bB,aR int32
var aS,aT,bC,bD,N,h,O,aU,P,bE,o,bF,bG,bH,bI,bJ int32
var bK,bL,aV,bM,aW,bN,bO int32
var Q int64
_,_=bc,bn
aX=m.G0
aY=m.G4
if aX-aY<65536{goto n
}
aZ=m.G0
m.G0=aZ-32
p= *_i32(a,uint32(l0))
if p!=0{goto o
}
p:a0= *_i32(a,uint32(l0)+4)
switch a0-1{case 0:goto q
case 1:goto r
default:case 11:goto s
case 13:goto t
case 14,15:goto b
case 16:goto u
case 17:goto v
}
e:Fn15359(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
b:bO=m.G0
m.G0=bO+32
return
n:base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(p))=0
goto p
q:aR= *_i32(a,uint32(l0)+36)
if aR==0{goto j
}
aS= *_i32(a,uint32(aR)+16)
if aS&1==0{goto j
}
aT=aS& -2
bC= *_i32(a,uint32(aT)+4)
m.T0[bC].(func(*base.Module,int32,int32))(m,aT,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
j:N= *_i32(a,uint32(l0)+48)
if N==0{goto e
}
h= *_i32(a,uint32(l0)+32)
if h==0{goto e
}
O=N
w:aU= *_i32(a,uint32(O))
if aU!=0{O=aU
goto w
}
P= *_i32(a,uint32(h)+52)
if P==0{goto x
}
bM= *_i32(a,uint32(P))
*_i32(a,uint32(O))=bM
aW=P
y: *_i32(a,uint32(aW))=N
z: *_i32(a,uint32(l0)+48)=0
goto e
t:if p==0{goto A
}
B:Fn15358(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
v:aO= *_i32(a,uint32(l0)+36)
if aO!=0{goto C
}
D: *_i32(a,uint32(l0)+4)=1
goto e
s:aL= *_i32(a,uint32(l0)+8)
if aL!=0{goto E
}
F:aM= *_i32(a,uint32(l0)+52)
if aM!=0{goto G
}
H:aN= *_i32(a,uint32(l0)+56)
if aN!=0{goto I
}
J:bw= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[bw].(func(*base.Module,int32))(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
u:a2= *_i32(a,uint32(l0)+48)
if a2==6{goto b
}
i= *_i32(a,uint32(l0)+20)
if i==0{goto k
}
j= *_i32(a,uint32(i)+48)
k= *_i32(a,uint32(l0)+8)
d=0
if j==d{e=d
goto c
}
if k==0{e=d
goto c
}
R= *_i32(a,uint32(j)+4)
if R==0{e=d
goto c
}
S= *_i32(a,uint32(j)+16)
T=base.I32_rotl(S,int32(15))
U=S^15104
V=int32(*_u8(a,uint32(k)))
if V!=0{goto K
}
s=U
ab=T
L:ac= *_i32(a,uint32(j))
ad=s*81
ae=7
t=5
u=base.I32_rotl(ad+base.I32_rotl(ab+s*9,ae)*t,ae)*t
v=u^ad+base.I32_rotl(u,int32(14))
w=v^u+base.I32_rotl(v,int32(26))
af=w^v+base.I32_rotl(w,t)
ag=af^w+base.I32_rotl(af,int32(24))
x=R-1
ah=ag&x
ai=ac+ah*20
aj= *_i32(a,uint32(ai))
if aj==0{e=d
goto c
}
b=ai
ak=aj
y=0
M:if ak!=ag|-2147483648{goto f
}
al= *_i32(a,uint32(b)+4)
a3= *_i32(a,uint32(j)+12)
if a3==0{goto g
}
if k!=al{goto g
}
a4= *_i32(a,uint32(b)+8)
if a4!=0{goto g
}
a5= *_i32(a,uint32(b)+12)
if a5==0{goto l
}
g:a6=Fn37990(m,al,k)
a=m.M
if a6!=0{goto f
}
a7= *_i32(a,uint32(b)+8)
if a7!=0{goto f
}
a8= *_i32(a,uint32(b)+12)
if a8==0{goto l
}
f:am=y+(ah+1)
if am&x!=0{goto N
}
z=ac
O:A= *_i32(a,uint32(z))
if A==0{e=d
goto c
}
an=y+1
if uint32(an)<=uint32((am-A)&x){b=z
ak=A
y=an
goto M
}
e=d
c:if e==l0{goto P
}
Q:l= *_i32(a,uint32(i)+60)
n= *_i32(a,uint32(l0)+8)
f=0
if l==f{g=f
goto d
}
if n==0{g=f
goto d
}
ao= *_i32(a,uint32(l)+4)
if ao==0{g=f
goto d
}
ap= *_i32(a,uint32(l)+16)
aq=base.I32_rotl(ap,int32(15))
ar=ap^15104
as=int32(*_u8(a,uint32(n)))
if as!=0{goto R
}
D=ar
ay=aq
S:az= *_i32(a,uint32(l))
aA=D*81
aB=7
E=5
F=base.I32_rotl(aA+base.I32_rotl(ay+D*9,aB)*E,aB)*E
G=F^aA+base.I32_rotl(F,int32(14))
H=G^F+base.I32_rotl(G,int32(26))
aC=H^G+base.I32_rotl(H,E)
aD=aC^H+base.I32_rotl(aC,int32(24))
I=ao-1
aE=aD&I
aF=az+aE*20
aG= *_i32(a,uint32(aF))
if aG==0{g=f
goto d
}
c=aF
aH=aG
J=0
T:if aH!=aD|-2147483648{goto h
}
aI= *_i32(a,uint32(c)+4)
be= *_i32(a,uint32(l)+12)
if be==0{goto i
}
if n!=aI{goto i
}
bf= *_i32(a,uint32(c)+8)
if bf!=0{goto i
}
bg= *_i32(a,uint32(c)+12)
if bg==0{goto m
}
i:bh=Fn37990(m,aI,n)
a=m.M
if bh!=0{goto h
}
bi= *_i32(a,uint32(c)+8)
if bi!=0{goto h
}
bj= *_i32(a,uint32(c)+12)
if bj==0{goto m
}
h:aJ=J+(aE+1)
if aJ&I!=0{goto U
}
K=az
V:L= *_i32(a,uint32(K))
if L==0{g=f
goto d
}
aK=J+1
if uint32(aK)<=uint32((aJ-L)&I){c=K
aH=L
J=aK
goto T
}
g=f
d:if g!=l0{goto k
}
bl= *_i32(a,uint32(i)+60)
bm= *_i32(a,uint32(l0)+8)
bn=Fn15185(m,bl,bm,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
k:Fn15109(m,l0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
r:Fn15363(m,l0)
a=m.M
a1=m.ExcPending
if a1==0{goto b
}
a:return
K:W=V
q=k+1
X=U
Y=T
W:r=(X+W&255)*9
Z=base.I32_rotl(r+Y,int32(7))*5
aa=int32(*_u8(a,uint32(q)))
if aa!=0{W=aa
q=q+1
X=r
Y=Z
goto W
}
s=r
ab=Z
goto L
X:a9= *_i32(a,uint32(b)+16)
e=a9
goto c
l:goto X
N:z=b+20
goto O
P:ba= *_i32(a,uint32(i)+48)
bb= *_i32(a,uint32(l0)+8)
bc=Fn15185(m,ba,bb,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto Q
R:at=as
B=n+1
au=ar
av=aq
Y:C=(au+at&255)*9
aw=base.I32_rotl(C+av,int32(7))*5
ax=int32(*_u8(a,uint32(B)))
if ax!=0{at=ax
B=B+1
au=C
av=aw
goto Y
}
D=C
ay=aw
goto S
Z:bk= *_i32(a,uint32(c)+16)
g=bk
goto d
m:goto Z
U:K=c+20
goto V
E:bq= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[bq].(func(*base.Module,int32))(m,aL)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto F
G:bs= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[bs].(func(*base.Module,int32))(m,aM)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto H
I:bu= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[bu].(func(*base.Module,int32))(m,aN)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto J
C:Fn15354(m,aO)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
goto D
A:aP= *_i32(a,uint32(l0)+48)
Fn15180(m,aP,178,aP)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
aQ= *_i32(a,uint32(l0)+60)
Fn15180(m,aQ,178,aQ)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto B
x:bE= *(*int32)(unsafe.Add(a,_consts[1]))
o=m.T0[bE].(func(*base.Module,int32)int32)(m,24)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(h)+52)=o
if o==0{goto z
}
Q=0
*_i64(a,uint32(o)+16)=Q
*_i64(a,uint32(o)+8)=Q
*_i64(a,uint32(o))=Q
bG= *_i32(a,uint32(h)+52)
*_i32(a,uint32(bG)+4)=18
bH=Fn15578(m,8994066)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(h)+52)
*_i32(a,uint32(bJ)+8)=bH
bK=Fn15578(m,8792038)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aV= *_i32(a,uint32(h)+52)
*_i32(a,uint32(aV)+12)=bK
aW=aV
goto y
}
func Fn756(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,e,u,v,w,c,x,j,y,k,z,g,A,B,C int32
var D,E,l,n,F,G,H,I,J,K,L,N,h,o,O,d int32
var f,P,p,Q,q,R,S,T,U,V,W,r,X,Y,Z,aa int32
var i,s,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av int32
_,_,_,_=L,Z,ah,as
t=m.G0
b=t-96
m.G0=b
*_i32(a,uint32(b)+64)=0
e= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=b+68
v=Fn11538(m,u,9223099,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
c=e-72
x=int32(*_u8(a,uint32(c)))
if x==0{goto e
}
k= *_i32(a,uint32(b)+68)
z= *_i32(a,uint32(k)+16)
if z==0{goto f
}
g= *_i32(a,uint32(l0)+32)
if g==0{goto c
}
A= *_i32(a,uint32(g)+12)
B=int32(*_u8(a,uint32(A)))
if B==1{goto c
}
C= *_i32(a,uint32(g))
D=int32(*_u8(a,uint32(C)+27))
if D!=0{goto c
}
E= *_i32(a,uint32(e-68))
l=0
n=Fn22904(m,E,k+20,l,l,b- -64)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if n!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
a:return
e:j=0
Fn13876(m,j,9048417,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f: *_i32(a,uint32(l1)+8)=2
goto b
c:K= *(*int32)(unsafe.Add(a,_consts[2]))
L=Fn11547(m,b+72,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h= *_i32(a,uint32(b)+72)
*_i32(a,uint32(h-12))=c
o= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(o))
*_i32(a,uint32(o))=O+1
d=h-16
*_i32(a,uint32(b)+92)=d
f=e-68
P= *_i32(a,uint32(f))
p= *_i32(a,uint32(b)+68)
Q= *_i32(a,uint32(p)+16)
q=Fn22908(m,P,p+20,Q,d,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if q!=0{goto i
}
r=h-8
X=1
*_u8(a,uint32(r))=uint8(X)
Y= *(*int32)(unsafe.Add(a,_consts[3]))
Z=Fn11547(m,l1,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i= *_i32(a,uint32(l1))
s=i-20
*_i32(a,uint32(s))=d
*_i32(a,uint32(i-24))=c
*_i64(a,uint32(i-12))=4294967295
ab= *_i32(a,uint32(d))
ac=Fn22901(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac&-2==100{goto j
}
aj= *(*int32)(unsafe.Add(a,_consts[4]))
if aj==0{goto k
}
d:ar= *_i32(a,uint32(d))
as=Fn22907(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=0
*_u8(a,uint32(r))=uint8(au)
Fn13803(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:G= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+32)=G
Fn743(m,c,n,8635152,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+64)
Fn22860(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto h
i:S= *_i32(a,uint32(f))
T=Fn22924(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+16)=T
Fn743(m,c,q,8621706,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn13803(m,b+72)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:Fn13516(m,e-32,b+92)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(s))
ag= *_i32(a,uint32(af))
ah=Fn22903(m,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
k:ak= *_i32(a,uint32(f))
al=Fn23098(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(f))
ao=Fn22924(m,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b))=ao
Fn743(m,c,al,8621674,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
goto d
}
func Fn1008(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,b,j,H,d,I,k,J,K,v,L,N,l,n,o,O int32
var P,Q,w,R,e,c,S,p,f,T,x,U,q,r,y,z int32
var A,g,B,h,C,V,W,s,X,D,Y,Z,t,aa,i,ab int32
var ac,u,ad,E,ae,F,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap int32
var aq,ar,as int64
G=m.G0
b=G-288
m.G0=b
*_i64(a,uint32(b)+280)=0
*_i32(a,uint32(b)+276)=0
j= *_i32(a,uint32(l0)+28)
if uint32(j-4)<=4294967292{goto i
}
k=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==6{goto j
}
v=Fn11520(m,k,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if v!=0{l=v
goto f
}
Fn11503(m,9,1,0,4,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+288
return
i:Fn11502(m,1,3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return
f:n=1
if j==n{i=n
goto c
}
o=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==4{goto k
}
P=Fn11526(m,o,b+280,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto g
}
w=0
Fn11503(m,9,2,w,w,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
j:K= *_i32(a,uint32(k))
l=K
goto f
c:ar= *_i64(a,uint32(b)+280)
if 2147483648<=ar{goto l
}
if 8<=uint32(i-1){goto m
}
*(*int32)(unsafe.Add(a,_consts[5]))=b+16
u= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(b+272))=u
ad= *_i32(a,uint32(u)+12)
*_i32(a,uint32(u)+12)=ad+1
E=l+20
ae= *_i32(a,uint32(l)+16)
F=0
af=Fn1060(m,b+276,E,E+ae,F,F,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto n
}
ai= *_i32(a,uint32(b)+276)
as= *_i64(a,uint32(b)+280)
aj=Fn1058(m,ai,as,i,b+272)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b)+272)
am=Fn1051(m,al,aj)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=am
h:Fn1045(m,b+276)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn1045(m,b+272)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[5]))=0
goto b
g:if j!=3{i=n
goto c
}
e=l0+80
c= *(*int32)(unsafe.Add(a,_consts[7]))
S=int32(*_u8(a,uint32(l0)+88))
if S==8{goto o
}
s=c
p:if s==0{goto q
}
D=3
Y= *_i32(a,uint32(s)+4)
Fn11503(m,D,D,Y+20,0,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
k:aq= *_i64(a,uint32(o))
*_i64(a,uint32(b)+280)=aq
goto g
d:aa= *_i32(a,uint32(t-8))
i=aa
goto c
o:p= *_i32(a,uint32(e))
if c==0{t=p
goto d
}
f= *_i32(a,uint32(p)+16)
if f==c{t=p
goto d
}
T=int32(*_u8(a,uint32(c)+16))
if T&1!=0{goto r
}
A=f
s:g= *_i32(a,uint32(A)+8)
B=base.B2i32(g==c)
if g==c{h=B
goto e
}
if g!=0{A=g
goto s
}
h=B
e:C=h
t:if C!=0{goto u
}
W= *(*int32)(unsafe.Add(a,_consts[7]))
s=W
goto p
r:x= *_i32(a,uint32(f)+312)
if x==0{goto v
}
U= *_i32(a,uint32(f)+328)
q=U
r=x-1
w:y= *_i32(a,uint32(q))
z=base.B2i32(y==c)
if y==c{h=z
goto e
}
if r!=0{q=q+4
r=r-1
goto w
}
h=z
goto e
v:C=0
goto t
u:V= *_i32(a,uint32(e))
t=V
goto d
q:Fn11503(m,9,3,0,18,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
l: *_i32(a,uint32(b)+8)=2147483647
*_i64(a,uint32(b))=int64(-9223372036854775807-1)
Fn11511(m,2,9101269,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
m:Fn11511(m,3,8971602,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
n:Fn11511(m,1,9057686,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto h
goto h
}
func Fn1503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,N,b,O,P,j,Q,s,z,t,c,e,u,A,v,B int32
var R,S,C,T,k,D,E,F,U,V,W,l,X,Y,w,Z int32
var aa,ab,G,H,x,ac,f,I,ad,n,d,ae,J,af,ag,ah int32
var ai,o,g,aj,ak,al,y,p,am,h,i,an,K,ao,q,ap int32
var aq,ar,L,as int32
_,_,_=aa,ah,aq
r=0
N=m.G0
b=N-80
m.G0=b
Fn13253(m,b+24,r,r,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn13265(m,b+24)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if l2!=0{goto h
}
i:x= *_i32(a,uint32(b)+44)
if x!=0{goto j
}
k:Fn13313(m,b+24)
a=m.M
as=m.ExcPending
if as==0{m.G0=b+80
return
}
a:return
h:j=l2
l:Q= *_i32(a,uint32(j)+4)
if Q!=1{goto f
}
s=0
z=j+44
m:t= *_i32(a,uint32(z))
if t!=0{s=t
z=t+24
goto m
}
if s==0{goto f
}
c=s
n:e= *_i32(a,uint32(c)+36)
if e==0{goto b
}
u= *(*int32)(unsafe.Add(a,_consts[8]))
A=0
v= *_i32(a,uint32(e)+16)
if u==v{goto o
}
if v&1!=0{goto p
}
B=v
q:if B!=0{k=A
goto d
}
R= *_i32(a,uint32(e)+8)
S=Fn15581(m,R,u)
a=m.M
if S==0{k=A
goto d
}
C=1
T= *_i32(a,uint32(e)+16)
if T!=0{k=C
goto d
}
*_i32(a,uint32(e)+16)=u
k=C
d:D=k
r:if D==0{goto b
}
E= *_i32(a,uint32(c)+12)
if E==0{goto b
}
F= *_i32(a,uint32(E)+40)
if F==0{goto b
}
U= *_i32(a,uint32(c)+36)
V= *_i32(a,uint32(U)+12)
if V!=0{goto s
}
l=0
t:X=Fn1574(m,l0,l,F)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+16)=13
*_i32(a,uint32(b)+8)=X
if l!=0{goto u
}
w=9844351
v:Z=Fn37997(m,w)
a=m.M
aa=Fn13291(m,b+24,w,Z,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:G= *_i32(a,uint32(c)+28)
if G!=0{c=G
goto n
}
f:H= *_i32(a,uint32(j)+20)
if H!=0{j=H
goto l
}
goto i
o:D=1
goto r
p:B=0
goto q
s:W= *_i32(a,uint32(c)+8)
l=W
goto t
u:w=l
goto v
j:ac= *_i32(a,uint32(b)+40)
f=ac+x<<5-32
I=x
w:ad=int32(*_u8(a,uint32(f+8)))
if ad==0{goto c
}
n= *_i32(a,uint32(f))
d= *_i32(a,uint32(f+24))
ae= *_i32(a,uint32(d)+16)
if ae==0{goto x
}
y:ag= *(*int32)(unsafe.Add(a,_consts[9]))
ah=Fn11547(m,b+8,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
o=1
g= *_i32(a,uint32(b)+8)
aj= *_i32(a,uint32(d)+16)
if aj==0{y=o
goto g
}
*_i32(a,uint32(g)+32)=d
ak=int32(*_u8(a,uint32(d)+4))
if ak&64!=0{y=6
goto g
}
al= *_i32(a,uint32(d))
*_i32(a,uint32(d))=al+1
y=262
g: *_i32(a,uint32(g)+40)=y
if n==0{q=o
goto e
}
p= *_i32(a,uint32(n)+8)
if p==0{q=o
goto e
}
am=int32(*_u8(a,uint32(p)))
if am==0{q=o
goto e
}
h=Fn37997(m,p)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
K=i+20
if h!=0{goto z
}
A:ao=0
*_u8(a,uint32(h+K))=uint8(ao)
*_i32(a,uint32(g)+48)=i
q=262
e: *_i32(a,uint32(g)+56)=q
Fn1735(m,l2,g- -64,l3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn13302(m,l1,b+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c:L=I-1
if L!=0{f=f-32
I=L
goto w
}
goto k
x:if n==0{goto c
}
J= *_i32(a,uint32(n)+8)
if J==0{goto c
}
af=int32(*_u8(a,uint32(J)))
if af==0{goto c
}
goto y
z:base.MemoryCopy(m,K,p,h)
goto A
}
func Fn1846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var V,b,g,h,q,c,W,r,f,s,t,u,X,v,Y,w int32
var d,Z,x,aa,ab,y,ac,z,i,A,l,ad,B,ae,af,ag int32
var j,C,k,ah,D,n,E,F,G,H,o,I,J,ai,K,L int32
var N,O,e,P,aj,Q,ak,R,al,S,am,T,an,ao,ap,p int32
var U,aq,ar int32
_,_=ao,aq
V=m.G0
b=V-16
m.G0=b
if l3!=0{goto e
}
g=9844351
f:h= *_i32(a,uint32(l0))
q= *_i32(a,uint32(h))
if uint32(q)<2{i=h
goto b
}
*_i32(a,uint32(h))=q-1
c=Fn13279(m,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0))=c
r= *_i32(a,uint32(c)+20)
if r==0{i=c
goto b
}
f= *_i32(a,uint32(c)+16)
s=r<<5
t=32
u=s-t
if u&t==0{goto g
}
w=f
h:if u==0{i=c
goto b
}
d=w
i:Z=int32(*_u8(a,uint32(d+8)))
if Z!=0{goto j
}
k:ab=int32(*_u8(a,uint32(d+40)))
if ab!=0{goto l
}
m:z=d- -64
if z!=f+s{d=z
goto i
}
i=c
b:A=Fn13251(m,i,g,l4)
a=m.M
if A==0{goto n
}
j= *_i32(a,uint32(A))
C= *_i32(a,uint32(j))
if uint32(C)<2{p=j
goto c
}
*_i32(a,uint32(j))=C-1
k=Fn13279(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
D= *_i32(a,uint32(k)+20)
if D==0{goto d
}
n= *_i32(a,uint32(k)+16)
E=4
F=D<<(uint(E)%32)
G=F-16
H=(int32(uint32(G)>>(uint(E)%32))+1)&3
if H!=0{goto o
}
O=n
p:if uint32(G)<48{goto d
}
e=O
q:P=e+8
aj=int32(*_u8(a,uint32(P)))
if aj!=0{goto r
}
s:Q=e+24
ak=int32(*_u8(a,uint32(Q)))
if ak!=0{goto t
}
u:R=e+40
al=int32(*_u8(a,uint32(R)))
if al!=0{goto v
}
w:S=e+56
am=int32(*_u8(a,uint32(S)))
if am!=0{goto x
}
y:T=e- -64
if T!=n+F{e=T
goto q
}
d:an= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=k
ao=Fn13293(m,an,g,l4,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
p=k
c: *_i32(a,uint32(b))=l1
if l2!=0{goto z
}
U=12
A: *_i32(a,uint32(b)+8)=U
aq=Fn13302(m,p,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
m.G0=b+16
return
e:g=l3
goto f
a:return
g:X=int32(*_u8(a,uint32(f)+8))
if X!=0{goto B
}
C:w=f+32
goto h
B:v= *_i32(a,uint32(f))
Y= *_i32(a,uint32(v))
*_i32(a,uint32(v))=Y+1
goto C
j:x= *_i32(a,uint32(d))
aa= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aa+1
goto k
l:y= *_i32(a,uint32(d+32))
ac= *_i32(a,uint32(y))
*_i32(a,uint32(y))=ac+1
goto m
n:l=Fn11440(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
B=0
Fn13253(m,l,8,B,B)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=l
Fn13292(m,af,g,l4,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
p=l
goto c
o:o=n
I=H<<4
D:J=o+8
ai=int32(*_u8(a,uint32(J)))
if ai!=0{goto E
}
F:K=16
L=o+K
N=I-K
if N!=0{o=L
I=N
goto D
}
O=L
goto p
E: *_i32(a,uint32(J))=12
goto F
r: *_i32(a,uint32(P))=12
goto s
t: *_i32(a,uint32(Q))=12
goto u
v: *_i32(a,uint32(R))=12
goto w
x: *_i32(a,uint32(S))=12
goto y
z:U=13
goto A
}
func Fn1988(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var K,L,N,b,O,P,Q,e,f,R,r,S,T,g,h,U int32
var i,V,W,s,X,Y,j,t,u,v,Z,aa,w,d,x,y int32
var k,l,ab,z,A,ac,ad,B,c,C,ae,af,ag,D,n,o int32
var ah,ai,aj,E,ak,al,am,F,G,H,I,an,p,q,ao,ap int32
var J,aq,ar int32
K=m.G0
L=m.G4
if K-L<65536{goto d
}
N=m.G0
b=N-16
m.G0=b
O= *_i32(a,uint32(l0)+8)
if O==0{goto e
}
if l1==0{goto c
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e))
R= *_i32(a,uint32(e)+4)
r= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l1)+8)=r
*_i32(a,uint32(l1)+4)=R
*_i32(a,uint32(l1))=f
if r&65280==0{goto c
}
S= *_i32(a,uint32(f))
*_i32(a,uint32(f))=S+1
c:T= *_i32(a,uint32(l0)+8)
g=T-1
*_i32(a,uint32(l0)+8)=g
h= *_i32(a,uint32(l0))
if g==0{goto f
}
j=h+g<<4
t= *_i32(a,uint32(j))
u= *_i32(a,uint32(j)+4)
v= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=t
Fn13803(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+8)
w=int32(uint32(aa)>>1)
if w==0{goto g
}
d=0
h:x=1
y=d<<(uint(x)%32)
k=y|x
l=y+2
ab= *_i32(a,uint32(l0)+8)
if uint32(l)<uint32(ab){goto i
}
c=k
j:C=c<<4
ae= *_i32(a,uint32(l0))
af=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,b,C+ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if 0<=af{goto k
}
D= *_i32(a,uint32(l0))
n=D+d<<4
o=C+D
ah= *_i32(a,uint32(o)+8)
*_i32(a,uint32(n)+8)=ah
ai= *_i32(a,uint32(o)+4)
*_i32(a,uint32(n)+4)=ai
aj= *_i32(a,uint32(o))
*_i32(a,uint32(n))=aj
if uint32(c)<uint32(w){d=c
goto h
}
E=c
l:ak= *_i32(a,uint32(b)+4)
al= *_i32(a,uint32(b)+8)
am= *_i32(a,uint32(b))
F=E
G=am
H=ak
I=al
m:an= *_i32(a,uint32(l0))
p=an+F<<4
*_i32(a,uint32(p)+8)=I
*_i32(a,uint32(p)+4)=H
*_i32(a,uint32(p))=G
q= *_i32(a,uint32(l0)+4)
if uint32(q)<16{goto b
}
ao= *_i32(a,uint32(l0)+8)
if uint32(int32(uint32(q)>>2))<uint32(ao){goto b
}
ap= *_i32(a,uint32(l0))
J=int32(uint32(q)>>1)
aq=Fn11463(m,ap,J<<4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0)+4)=J
*_i32(a,uint32(l0))=aq
b:m.G0=b+16
return
d:base.Wasm_trap_unreachable()
for{}
e:P= *(*int32)(unsafe.Add(a,_consts[10]))
Fn1920(m,P,8891695,0)
a=m.M
Q=m.ExcPending
if Q==0{*_i32(a,uint32(l1)+8)=1
goto b
}
a:return
f:Fn13803(m,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
i= *_i32(a,uint32(l0)+4)
if uint32(i)<16{goto b
}
V= *_i32(a,uint32(l0)+8)
if uint32(int32(uint32(i)>>2))<uint32(V){goto b
}
W= *_i32(a,uint32(l0))
s=int32(uint32(i)>>1)
X=Fn11463(m,W,s<<4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+4)=s
*_i32(a,uint32(l0))=X
goto b
g:F=0
G=t
H=u
I=v
goto m
i:z= *_i32(a,uint32(l0))
A=4
ac=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,z+k<<(uint(A)%32),z+l<<(uint(A)%32))
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<0{goto n
}
B=k
o:c=B
goto j
n:B=l
goto o
k:E=d
goto l
}
func Fn2363(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var q,f,r,s,g,t,u,v,w,d,c,x,l,n,y,h int32
var z,A,B,o,C,i,D,E,F,G,j,H,k,I,J,K int32
var e,p,L,N,O,P,Q,R,S,T,b int32
_=w
q=m.G0
f=q-16
m.G0=f
r= *_i32(a,uint32(l0))
s= *_i32(a,uint32(r)+16)
if 321<=uint32(s){goto d
}
w=base.B2i32(l1&1048576==0)
if l1&1048576==0{goto e
}
d=1097
f:c=Fn11462(m,(d+28)&1272)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
l=c+20
if d!=0{goto g
}
h:y=0
*_u8(a,uint32(d+l))=uint8(y)
h=Fn694(m,c,f+12)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=int32(*_u8(a,uint32(c)+4))
if A&64!=0{goto c
}
B= *_i32(a,uint32(c))
o=B-1
*_i32(a,uint32(c))=o
if o!=0{goto c
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c:if h==0{goto i
}
G= *_i32(a,uint32(f)+12)
j=Fn695(m,G,h)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if j==0{goto j
}
e=0
p= *_i32(a,uint32(l0))
L= *_i32(a,uint32(p)+16)
N= *(*int32)(unsafe.Add(a,_consts[11]))
O=Fn675(m,h,p+20,L,e,e,j,N)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Fn696(m,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if 0<=O{b=e
goto a
}
R= *(*int32)(unsafe.Add(a,_consts[4]))
if R!=0{b=e
goto a
}
if l1&268435456!=0{goto k
}
Fn13803(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if l1&134217728!=0{goto l
}
*_i32(a,uint32(l0)+8)=2
b=e
a:m.G0=f+16
return b
d:g=0
t= *(*int32)(unsafe.Add(a,_consts[4]))
if t!=0{b=g
goto a
}
if l1&268435456!=0{goto m
}
Fn13803(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if l1&134217728!=0{goto n
}
*_i32(a,uint32(l0)+8)=2
b=g
goto a
m:Fn13803(m,l0)
a=m.M
u=m.ExcPending
if u==0{*_i32(a,uint32(l0)+8)=1
b= -1
goto a
}
b:return 0
n: *_i32(a,uint32(l0)+8)=1
b=g
goto a
e:d=1072
goto f
g:if l1&1048576==0{goto o
}
n=21238784
p:base.MemoryCopy(m,l,n,d)
goto h
o:n=21239888
goto p
i:i=0
D= *(*int32)(unsafe.Add(a,_consts[4]))
if D!=0{b=i
goto a
}
if l1&268435456!=0{goto q
}
Fn13803(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if l1&134217728!=0{goto r
}
*_i32(a,uint32(l0)+8)=2
b=i
goto a
q:Fn13803(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
r: *_i32(a,uint32(l0)+8)=1
b=i
goto a
j:k=0
I= *(*int32)(unsafe.Add(a,_consts[4]))
if I!=0{b=k
goto a
}
if l1&268435456!=0{goto s
}
Fn13803(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if l1&134217728!=0{goto t
}
*_i32(a,uint32(l0)+8)=2
b=k
goto a
s:Fn13803(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
t: *_i32(a,uint32(l0)+8)=1
b=k
goto a
k:Fn13803(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
l: *_i32(a,uint32(l0)+8)=1
b=e
goto a
}
func Fn2375(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,d,B,C,D,E,F,G,b,H,I,J,K,e,l,f int32
var n,L,o,N,O,P,Q,R,j,p,q,r,S,T,U,s int32
var t,u,v,V,k,w,i,W,x,y,X,c,Y,Z,g,h int32
var aa,z,ab int32
_=I
A=m.G0
d=A-32
m.G0=d
B= *_i32(a,uint32(l0)+28)
C= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(d)+20)=C
*_i32(a,uint32(d)+16)=d+28
D=Fn11538(m,B,9242667,d+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto c
}
F= *_i32(a,uint32(d)+28)
G= *_i32(a,uint32(F))
b= *_i32(a,uint32(G-8))
if b==0{goto e
}
K=m.G0
e=K-4112
m.G0=e
if b==0{c=0
goto b
}
l= *_i32(a,uint32(b)+uint32(_consts[13]))
if l!=0{c=l
goto b
}
*_i32(a,uint32(e))=9310080
f=0
n=Fn11086(m,e+16,4096,9834883,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o=0
*_i32(a,uint32(b)+uint32(_consts[14]))=o
*_u8(a,uint32(b)+148)=uint8(o)
N= *_i32(a,uint32(b))
O=Fn2414(m,b,N,e+16,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=n{c=f
goto b
}
*_i32(a,uint32(b)+144)=0
Q=Fn2408(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{c=f
goto b
}
j=b+148
f:p=int32(*_u8(a,uint32(j)))
if 9<uint32((p-48)&255){goto d
}
q=int32(*_u8(a,uint32(b)+149))
if 9<uint32((q-48)&255){goto d
}
r=int32(*_u8(a,uint32(b)+150))
if 9<uint32((r-48)&255){goto d
}
S=int32(*_u8(a,uint32(b)+151))
if S==32{goto g
}
d:T=Fn2408(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto f
}
c=f
b:m.G0=e+4112
if c==0{goto h
}
g=Fn37997(m,c)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
z=h+20
if g!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=h
ab=0
*_u8(a,uint32(g+z))=uint8(ab)
c:m.G0=d+32
return
a:return
e:H= *(*int32)(unsafe.Add(a,_consts[15]))
I=Fn11970(m,H,9048492,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
g:s=p*100+q*10+r-5328
*_i32(a,uint32(b)+144)=s
base.MemoryCopy(m,j,b+152,int32(4092))
t= *_i32(a,uint32(b)+uint32(_consts[14]))
if t!=0{goto k
}
l:if s!=257{c=f
goto b
}
u=34
v=Fn37989(m,j,u)
a=m.M
V=int32(*_u8(a,uint32(v)))
if V==u{goto m
}
k=0
n:if k==0{c=f
goto b
}
w=1
i=k+w
W=Fn37997(m,i)
a=m.M
x=Fn37984(m,i,34,W+w)
a=m.M
if x==0{c=f
goto b
}
y=Fn11472(m,i,x-i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[13]))=y
c=y
goto b
k: *_i32(a,uint32(b)+uint32(_consts[14]))=t-4
goto l
m:k=v
goto n
h:Y=int32(*_u8(a,uint32(b)+148))
if Y!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto c
o: *_i32(a,uint32(d))=b+148
Fn10898(m,0,2,8635152,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto p
i:base.MemoryCopy(m,z,c,g)
goto j
}
func Fn2429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var c,v,b,w,f,x,y,z,g,A,h,B,C,D,E,F int32
var i,j,k,l,G,H,I,n,o,J,K,L,N,p,q,r int32
var s,O,P,Q,e,t,u,R,S,T,U,V,W,d int32
c=0
v=m.G0
b=v-48
m.G0=b
if l0==c{d=c
goto c
}
w=int32(*_u8(a,uint32(l0)+uint32(_consts[16])))
if w==1{goto f
}
y=Fn2419(m,l0,l4)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
g=Fn2420(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if g==0{goto b
}
if 0<l5{goto g
}
h:J=Fn2415(m,l0,9225182,4,l1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto b
}
*_i32(a,uint32(l0)+144)=0
L=Fn2408(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto b
}
p=l0+148
i:q=int32(*_u8(a,uint32(p)))
if 9<uint32((q-48)&255){goto d
}
r=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((r-48)&255){goto d
}
s=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((s-48)&255){goto d
}
O=int32(*_u8(a,uint32(l0)+151))
if O==32{goto j
}
d:P=Fn2408(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto i
}
b:Fn2411(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=c
c:m.G0=b+48
return d
f:f=0
Fn10898(m,f,2,8901525,f)
a=m.M
x=m.ExcPending
if x==0{d=c
goto c
}
a:return 0
g: *_i64(a,uint32(b))=l5
h=Fn11088(m,b+16,20,9012999,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h<0{goto b
}
C=Fn2415(m,l0,9183509,4,b+16,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto b
}
*_i32(a,uint32(l0)+144)=0
E=Fn2408(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto b
}
i=l0+148
k:j=int32(*_u8(a,uint32(i)))
if 9<uint32((j-48)&255){goto e
}
k=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((k-48)&255){goto e
}
l=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((l-48)&255){goto e
}
G=int32(*_u8(a,uint32(l0)+151))
if G==32{goto l
}
e:H=Fn2408(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto k
}
goto b
l:n=j*100+k*10+l-5328
*_i32(a,uint32(l0)+144)=n
base.MemoryCopy(m,i,l0+152,int32(4092))
o= *_i32(a,uint32(l0)+uint32(_consts[14]))
if o!=0{goto m
}
n:if n!=350{goto b
}
goto h
m: *_i32(a,uint32(l0)+uint32(_consts[14]))=o-4
goto n
j:e=q*100+r*10+s-5328
*_i32(a,uint32(l0)+144)=e
base.MemoryCopy(m,p,l0+152,int32(4092))
t= *_i32(a,uint32(l0)+uint32(_consts[14]))
if t!=0{goto o
}
p:if base.B2i32(e!=150)&base.B2i32(e!=125)!=0{goto b
}
u=Fn2421(m,g,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if u==0{goto b
}
S=0
*_u8(a,uint32(l0)+uint32(_consts[17]))=uint8(S)
*_i32(a,uint32(l0)+uint32(_consts[18]))=l3
*_i32(a,uint32(l0)+uint32(_consts[19]))=u
T=1
*_u8(a,uint32(l0)+uint32(_consts[20]))=uint8(T)
U=Fn2430(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=U
goto c
o: *_i32(a,uint32(l0)+uint32(_consts[14]))=t-4
goto p
}
func Fn2928(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,p,j,c,q,d,r,s,t,e,u,g,v,w,k int32
var x,h,y,l,C,i,n,o,z,A,D,E,F,f,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac int32
B=m.G0
b=B-16
m.G0=b
p=56
j= *_i32(a,uint32(l1)+20)
c=int32(uint32(j)>>3)&63
if uint32(c)<uint32(p){q=p
}else{q=120
}
d=q-c
r=d<<3
s=r+j
*_i32(a,uint32(l1)+20)=s
t= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=t+int32(uint32(d)>>29)+base.B2i32(uint32(s)<uint32(r))
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b)+12)=t
e=64-c
if uint32(e)<=uint32(d){u=l1+28
if e!=0{base.MemoryCopy(m,u+c,int32(21276864),e)
}else{}
Fn2927(m,l1,u)
a=m.M
if uint32(c^127)<uint32(d){g=e
for{Fn2927(m,l1,g+21276864)
a=m.M
v=g- -64
if uint32(g+127)<uint32(d){g=v
continue
}
break
break
}
w=v
}else{w=e
}
k=w
x=0
}else{k=0
x=c
}
h=l1+28
y=d-k
if y!=0{base.MemoryCopy(m,x+h,k+21276864,y)
}else{}
l= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=l- -64
C= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=C+base.B2i32(4294967231<uint32(l))
i=int32(uint32(l)>>3)&63
if 56<=uint32(i){n=64-i
if n!=0{base.MemoryCopy(m,i+h,b+8,n)
}else{}
Fn2927(m,l1,h)
a=m.M
o=n
z=0
}else{o=0
z=i
}
A=8-o
if A!=0{base.MemoryCopy(m,z+h,b+8+o,A)
}else{}
D=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(D)
E=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(E)
F= *_i32(a,uint32(l1))
f=8
G=int32(uint32(F)>>(uint(f)%32))
*_u8(a,uint32(l0)+1)=uint8(G)
H= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(H)
I=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(I)
J=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(J)
K= *_i32(a,uint32(l1)+4)
L=int32(uint32(K)>>(uint(f)%32))
*_u8(a,uint32(l0)+5)=uint8(L)
N= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(N)
O=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(O)
P=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(P)
Q= *_i32(a,uint32(l1)+8)
R=int32(uint32(Q)>>(uint(f)%32))
*_u8(a,uint32(l0)+9)=uint8(R)
S= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(S)
T=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(T)
U=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(U)
V= *_i32(a,uint32(l1)+12)
W=int32(uint32(V)>>(uint(f)%32))
*_u8(a,uint32(l0)+13)=uint8(W)
X= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(X)
Y=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(Y)
Z=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(Z)
aa= *_i32(a,uint32(l1)+16)
ab=int32(uint32(aa)>>(uint(f)%32))
*_u8(a,uint32(l0)+17)=uint8(ab)
ac= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(ac)
base.MemoryFill(m,l1,int32(0),int32(92))
m.G0=b+16
return
}
func Fn3045(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var j,Y,b,v,Z,E,aa,c,ab,d,ac,ad,F,ae,e,w int32
var h,k,i,g,x,G,H,af,ag,ah,ai,f,aj,ak,y,I int32
var J,z,l,A,B,C,al,D,K,L,n,am,an,ao,N,ap int32
var o,p,q,O,r,s,P,Q,aq,t,R,S,T,U,ar,V int32
var as,W,X,u int32
_=al
j=0
Y=m.G0
b=Y-32
m.G0=b
*_i32(a,uint32(l0))= -1
v=Fn3037(m,l3,l4,b+8,21322912,l6)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if v!=0{goto g
}
c=Fn14354(m,21322912,l6)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d= *_i32(a,uint32(b)+8)
if c== -1{goto h
}
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+20)=l2
if l2==0{goto i
}
ae= *_i32(a,uint32(d)+16)
e=d+20
w=ae
h=e
k=j
i= -1
g=j
j:x= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=b+28
*_i32(a,uint32(b)+12)=4
if x!=0{goto k
}
G=0
l:if x!=0{goto m
}
H=0
n:af=Fn14357(m,c,G,H,b+16,b+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+12)
if ah==4{r=k
s=g
goto e
}
if af!= -1{f=k
goto b
}
ai= *(*int32)(unsafe.Add(a,_consts[21]))
switch ai-1{case 0:f=k
goto b
default:case 24:goto o
case 27:goto p
}
f=6
b:if uint32(g)<uint32(l5){o=w
p=h
q=i
goto c
}
aj= *_i32(a,uint32(b)+28)
ak= *_i32(a,uint32(h))
if aj==ak{goto q
}
J=0
z=h-e
if 5<=uint32(z){goto r
}
n=J
s:am= *_i32(a,uint32(b)+28)
an= *_i32(a,uint32(n+e))
if am!=an{goto f
}
ao= *_i32(a,uint32(d)+16)
N=n+4
o=ao-N
p=e+N
q=int32(uint32(z-n)>>2)+i
c:O=g+1
if x!=0{w=o
h=p
k=f
i=q
g=O
goto j
}
r=f
s=O
e:if d==0{t=r
R=s
goto t
}
P=r
Q=s
u:Fn11415(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
t=P
R=Q
t:S= *_i32(a,uint32(c))
if S!= -1{goto v
}
w:T= *_i32(a,uint32(c)+4)
if T!= -1{goto x
}
y:U= *_i32(a,uint32(c)+8)
if U!= -1{goto z
}
A:ar= *_i32(a,uint32(c)+20)
Fn38023(m,ar)
a=m.M
V= *_i32(a,uint32(c)+24)
as= *_i32(a,uint32(c)+20)
if V!=as{goto B
}
C:Fn38023(m,c)
a=m.M
if uint32(R)<uint32(l5){goto D
}
W=t
E:if t!=0{goto F
}
X=W
G:u=X
d:m.G0=b+32
return u
a:return 0
g:E= *_i32(a,uint32(b)+8)
if E==0{u=v
goto d
}
Fn11415(m,E)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
u=v
goto d
h:if d!=0{goto H
}
I:ad= *(*int32)(unsafe.Add(a,_consts[21]))
if ad==28{goto J
}
F=1
K:u=F
goto d
H:Fn11415(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto I
J:F=2
goto K
i:P=j
Q=j
goto u
k:G=b+24
goto l
m:H=b+20
goto n
o:f=4
goto b
p:f=5
goto b
f:ap= *_i32(a,uint32(d)+16)
o=ap
p=e
q= -1
goto c
q:if i== -1{goto L
}
y=i
M:I=w-4
if I!=0{goto N
}
*_i32(a,uint32(l0))=y
if l7==0{r=f
s=g
goto e
}
goto f
L:y=g
goto M
N:o=I
p=h+4
q=y
goto c
r:l=J
A=4
O:B= *_i32(a,uint32(e+A))
C= *_i32(a,uint32(e+l))
al=base.B2i32(B==C)
if B==C{goto P
}
D=0
Q:if B==C{goto R
}
K=l
S:L=A-K+4
if uint32(L)<uint32(z){l=D
A=L
goto O
}
n=D
goto s
P:D=l+4
goto Q
R:K=0
goto S
v:Fn37849(m,S)
a=m.M
goto w
x:Fn37849(m,T)
a=m.M
goto y
z:Fn37849(m,U)
a=m.M
goto A
B:Fn38023(m,V)
a=m.M
goto C
D:W=9
goto E
F:X=t
goto G
}
func Fn3591(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,U,b,V,r,W,k,s,t,X,Y,Z,o,aa,u,ab int32
var ac,v,w,x,y,z,A,B,ad,ae,af,ag,c,ah,ai,C int32
var aj,ak,al,g,h,D,E,e,l,F,G,H,am,I,an,ao int32
var p,J,K,L,ap,N,aq,ar,i,d,as,at,O,au,P,Q int32
var R,av,q,aw,f,ax,j,ay,S,az int32
var T,aA,aB,aC int64
n=0
U=m.G0
b=U-48
m.G0=b
Fn3096(m,n)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
T=0
*_i64(a,uint32(b)+32)=T
*_i64(a,uint32(b)+16)=T
r= *_i32(a,uint32(l0)+28)
if uint32(r-3)<=4294967293{goto j
}
k=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s!=6{goto k
}
Z= *_i32(a,uint32(k))
*_i32(a,uint32(b)+28)=Z
h:if r==1{goto e
}
o=l0- -64
aa=int32(*_u8(a,uint32(l0)+72))
if aa==4{goto l
}
u=2
ab=Fn11526(m,o,b+32,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto e
}
v=o
w=u
x=9
m:y=v
z=w
A=x
B=0
n:Fn11503(m,A,z,0,B,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f:m.G0=b+48
return
a:return
e:ae= *_i32(a,uint32(b)+28)
aC= *_i64(a,uint32(b)+16)
af=Fn3575(m,b+44,ae,aC)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af== -1{goto o
}
c= *_i32(a,uint32(b)+44)
ah= *_i32(a,uint32(b)+32)
if uint32(c)<=55295{goto p
}
if uint32(c)<=65535{goto q
}
if 1114111<uint32(c){g=3596
goto d
}
if 919551<uint32(c){g=13540
goto d
}
ak=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[22])))
al=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+ak<<1)+uint32(_consts[23])))
g=c&31+al<<2
d:h=int32(*_u16(a,uint32(g<<1)+uint32(_consts[23])))
if h&8==0{goto r
}
D=int32(uint32(h)>>3)&8190
E=int32(*_i16(a,uint32(D)+uint32(_consts[24])))
if 0<=E{goto g
}
if ah&7==0{goto s
}
if c==73{goto t
}
if c!=304{goto g
}
d=105
b:as= *_i32(a,uint32(b)+28)
if as!=0{goto u
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
goto f
j:Fn11502(m,1,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v=n
w=n
x=1
goto m
k:if s==4{goto v
}
t=1
X=Fn11533(m,k,b+28,b+16,t)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto h
}
y=k
z=t
A=9
B=28
goto n
v: *_i32(a,uint32(b)+28)=0
aA= *_i64(a,uint32(k))
*_i64(a,uint32(b)+16)=aA
goto h
l:aB= *_i64(a,uint32(o))
*_i64(a,uint32(b)+32)=aB
goto e
o: *_i32(a,uint32(l1)+8)=1
goto f
c:d=i
goto b
p:ai=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[23])))
g=c&31+ai<<2
goto d
q:if uint32(c)<56320{goto w
}
C=0
x:aj=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+C)+uint32(_consts[23])))
g=c&31+aj<<2
goto d
w:C=640
goto x
r:if h&2==0{i=c
goto c
}
d=c+base.I32_extend16_s(h)>>7
goto b
g:e=E&65535
if e&512!=0{i=c
goto c
}
l=D+26021906
if e&16!=0{goto y
}
F=0
z:if F==0{goto A
}
G=int32(*_u8(a,uint32(e&15)+uint32(_consts[25])))
H=0
if e&256==H{goto B
}
I=l+G<<2
an=int32(*_u16(a,uint32(I)))
ao=int32(*_u16(a,uint32(I)+2))
p=an<<16|ao
C:if e&1024!=0{goto D
}
J=p
E:d=J+c
goto b
s:if c==73{goto F
}
if c==304{i=c
goto c
}
goto g
F:d=105
goto b
t:d=305
goto b
i:L=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(K)%32))^int64(int32(-1)))&e)+uint32(_consts[25])))
if e&256==0{goto G
}
N=l+L<<2
aq=int32(*_u16(a,uint32(N)))
ar=int32(*_u16(a,uint32(N)+2))
i=aq<<16|ar
goto c
H:if e&1==0{i=c
goto c
}
K=0
goto i
y:F=h&2
goto z
A:if e&2==0{goto H
}
K=1
goto i
B:am=int32(*_u16(a,uint32(l+G<<1)))
p=am
goto C
D:J=H-p
goto E
G:ap=int32(*_u16(a,uint32(l+L<<1)))
d=ap
goto b
u:if uint32(d)<=127{goto I
}
if uint32(d)<=2047{goto J
}
if uint32(d)<=65535{goto K
}
au=int32(uint32(d)>>12)&63|128
*_u8(a,uint32(b)+12)=uint8(au)
P=b+13
Q=int32(uint32(d)>>18)| -16
R=3
L:av=int32(uint32(d)>>6)&63|128
*_u8(a,uint32(P))=uint8(av)
*_u8(a,uint32(b)+11)=uint8(Q)
q=R
M:aw=d&63|128
*_u8(a,uint32(b+11+q))=uint8(aw)
f=q+1
N:ax=0
*_u8(a,uint32(f+(b+11)))=uint8(ax)
j=Fn11462(m,(f+28)&56)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(j)+16)=f
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
S=j+20
if f!=0{goto O
}
P: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
az=0
*_u8(a,uint32(f+S))=uint8(az)
goto f
I: *_u8(a,uint32(b)+11)=uint8(d)
f=1
goto N
J:at=int32(uint32(d)>>6)|192
*_u8(a,uint32(b)+11)=uint8(at)
q=1
goto M
K:O=12
P=b+O
Q=int32(uint32(d)>>(uint(O)%32))| -32
R=2
goto L
O:base.MemoryCopy(m,S,b+11,f)
goto P
}
func Fn3779(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,k,V,t,A,B,h,l,W,X,Y,n,C,D,Z int32
var aa,o,ab,p,d,b,i,E,F,ac,G,ad,ae,H,u,q int32
var I,v,J,af,K,ag,w,L,N,ah,ai,aj,ak,g,al,O int32
var r,x,P,y,Q,am,an,ao,R,e,ap,S,z,T,U,aq int32
var s,ar,j int32
_=Y
f=0
c=(l1+3)& -4
k= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(k)+8)
if V==f{goto f
}
t=k+4
A= *_i32(a,uint32(t))
if A==0{goto d
}
B=f
h=A
g:l= *_i32(a,uint32(h)+20)
if c==l{goto h
}
Y=base.B2i32(uint32(l)<uint32(c))
if uint32(l)<uint32(c){goto i
}
n=h
j:if uint32(l)<uint32(c){goto k
}
C=8
l:D= *_i32(a,uint32(h+C))
if D!=0{B=n
h=D
goto g
}
if n==0{goto d
}
Z=Fn3754(m,k,n,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o=Z
e:if o!=0{ab= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ab+1
return o
}
f:p=c+4
if p==0{j=f
goto b
}
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d))
i= *_i32(a,uint32(b)+4)
E=i+p
F= *_i32(a,uint32(b)+8)
if uint32(E)<=uint32(F){goto m
}
ac= *_i32(a,uint32(d)+12)
if ac== -1{j=f
goto b
}
if i==0{goto n
}
K=(F-i)& -4
if 5<=uint32(K){goto o
}
p:g=Fn4329(m,1,20)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if g!=0{goto q
}
e=0
r: *_i32(a,uint32(b)+12)=e
if e==0{j=f
goto b
}
*_i32(a,uint32(d))=e
*_i32(a,uint32(e)+16)=b
ap= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=ap+1
S= *_i32(a,uint32(e)+4)
z=e
T=S
U=S+p
s: *_i32(a,uint32(z)+4)=U
aq= *_i32(a,uint32(z))
s=aq+T
t:if s==0{j=f
goto b
}
ar= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ar+1
*_i32(a,uint32(s))=c
j=s+4
b:return j
d:o=0
goto e
h:W=Fn3754(m,k,h,t)
a=m.M
X=m.ExcPending
if X==0{o=W
goto e
}
a:return 0
i:n=B
goto j
k:C=4
goto l
m:z=b
T=i
U=E
goto s
n:if d==0{goto c
}
if b==0{goto c
}
G= *_i32(a,uint32(b))
if G!=0{goto u
}
c:H=0
*_i32(a,uint32(b)+4)=H
u=(c+7)& -4
q= *_i32(a,uint32(d)+8)
if uint32(q)<=uint32(u^-1){goto v
}
I=H
w:if uint32(q)<uint32(u){goto x
}
v=q
y: *_i32(a,uint32(b)+8)=v
J=Fn4327(m,v)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b))=J
*_i32(a,uint32(b)+4)=p
s=J
goto t
u:ad=Fn4330(m,G)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b))=ad
goto c
v:I=q
goto w
x:v=u+I
goto y
o:ag= *_i32(a,uint32(b))
w=4
L=K-w
*_i32(a,uint32(ag+i))=L
N= *_i32(a,uint32(l0)+4)
ah= *_i32(a,uint32(b))
ai= *_i32(a,uint32(b)+4)
Fn3753(m,N,N+w,L,ah+ai+w)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=ak
goto p
q:O=0
*_i32(a,uint32(g)+4)=O
r= *_i32(a,uint32(d)+8)
x=(c+7)& -4
if uint32(r)<=uint32(x^-1){goto z
}
P=O
A:if uint32(r)<uint32(x){goto B
}
y=r
C: *_i32(a,uint32(g)+8)=y
Q=Fn4327(m,y)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(g))=Q
if Q!=0{goto D
}
an=Fn4330(m,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
R=an
E:e=R
goto r
z:P=r
goto A
B:y=P+x
goto C
D:R=g
goto E
}
func Fn4166(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,w,n,x,y,o,z,A,B,h,C,D,E,p,F int32
var G,c,H,I,J,K,L,N,O,q,P,Q,R,i,S,T int32
var U,r,V,W,d,X,Y,Z,s,j,k,t,g,aa,l,ab int32
var b,ac int32
var ad,e,ae,f int64
u=m.G0
v=m.G4
if u-v<65536{goto d
}
w=m.G0
m.G0=w-32
n=int32(*_u8(a,uint32(l1)))
switch n-45{case 0:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16:goto c
case 17:goto f
default:}
if n!=0{goto c
}
K=int32(*_u8(a,uint32(l0)+128))
if K!=1{goto c
}
L= *_i32(a,uint32(l0)+44)
N= *_i32(a,uint32(l0)+80)
Fn3912(m,L,N,13)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q= *_i32(a,uint32(l0)+32)
ae= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(q)+16)=ae
P=int32(*_u8(a,uint32(l0)+120))
if P&16==0{goto g
}
i=q
h:S=int32(*_u8(a,uint32(i)+44))
if S&1!=0{goto i
}
r=i
j:V= *_i32(a,uint32(l0)+12)
W= *_i32(a,uint32(l0)+8)
d=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,l0,r,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto k
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
Z= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=Z
b=l2
b:ac=m.G0
m.G0=ac+32
return b
d:base.Wasm_trap_unreachable()
for{}
c:s= *_i32(a,uint32(l0)+72)
j= *_i32(a,uint32(l0)+68)
if uint32(s)<uint32(j+1){goto l
}
l=j
m:ab=45
*_u8(a,uint32(l))=uint8(ab)
*_i32(a,uint32(l0))=3093
*_i32(a,uint32(l0)+68)=l+1
b=l1
goto b
f: *_i32(a,uint32(l0))=3087
x= *_i32(a,uint32(l0)+44)
Fn3912(m,x,l1,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
o= *_i32(a,uint32(l0)+32)
ad= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(o)+16)=ad
z=int32(*_u8(a,uint32(l0)+120))
if z&16==0{goto n
}
h=o
o:C=int32(*_u8(a,uint32(h)+44))
if C&1!=0{goto p
}
p=h
q:F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+8)
c=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,l0,p,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto r
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
J= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=J
b=l1+1
goto b
e: *_i32(a,uint32(l0))=3094
b=l1+1
goto b
a:return 0
n:Fn4163(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+32)
h=B
goto o
p:Fn4164(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+32)
p=E
goto q
r:I= *_i32(a,uint32(l0)+124)
if I==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
g:Fn4163(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+32)
i=R
goto h
i:Fn4164(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+32)
r=U
goto j
k:Y= *_i32(a,uint32(l0)+124)
if Y==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
s: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
l:k= *_i32(a,uint32(l0)+64)
t=s-k+4097
g=Fn4328(m,k,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+64)=g
if g==0{goto s
}
*_i32(a,uint32(l0)+72)=g+t
l=g+(j-k)
goto m
}
func Fn4520(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,w,x,p,y,z,A,j,B,C,D,E,q,F int32
var G,d,c,H,k,I,f,r,J,K,l,L,g,N,n,O int32
var o,e,s,P,h,i,Q,t,R int32
u=m.G0
b=u-48
m.G0=b
*_i32(a,uint32(b)+36)=0
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+36
w=Fn11538(m,v,9599903,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w== -1{goto c
}
p= *_i32(a,uint32(b)+36)
if p!=0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[26]))
F= *_i32(a,uint32(q)+108)
G= *_i32(a,uint32(q)+104)
d=G
c=F
f:if d&1!=0{goto g
}
k=b+16
h:if d&2!=0{goto i
}
f=k
j:r=12
if d&r==r{goto k
}
if d&4!=0{goto l
}
l=f
m:if d&8==0{g=l
goto d
}
L=115
*_u8(a,uint32(l))=uint8(L)
g=l+1
d:if d&16!=0{goto n
}
n=g
o:if d&32!=0{goto p
}
o=n
q:if c==27934020{e=106
goto a
}
if c==27933980{e=117
goto a
}
if c==27933940{e=103
goto a
}
if c==27933900{e=99
goto a
}
if c==27933704{e=114
goto a
}
if c==27934060{e=122
goto a
}
if c==27933820{e=98
goto a
}
if c!=27933860{s=o
goto r
}
e=100
a: *_u8(a,uint32(o))=uint8(e)
s=o+1
r:P=0
*_u8(a,uint32(s))=uint8(P)
h=Fn37997(m,b+16)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
t=i+20
if h!=0{goto s
}
t: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
R=0
*_u8(a,uint32(h+t))=uint8(R)
c:m.G0=b+48
return
b:return
e: *_i32(a,uint32(b)+44)=0
y= *_i32(a,uint32(b)+32)
z=Fn4511(m,p,y,b+44,b+40)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{goto c
}
j= *(*int32)(unsafe.Add(a,_consts[26]))
B= *_i32(a,uint32(j)+108)
C= *_i32(a,uint32(b)+40)
*_i32(a,uint32(j)+108)=C
D= *_i32(a,uint32(j)+104)
E= *_i32(a,uint32(b)+44)
*_i32(a,uint32(j)+104)=E
d=D
c=B
goto f
g:H=105
*_u8(a,uint32(b)+16)=uint8(H)
k=b+16|1
goto h
i:I=120
*_u8(a,uint32(k))=uint8(I)
f=k+1
goto j
k:J=112
*_u8(a,uint32(f))=uint8(J)
g=f+1
goto d
l:K=109
*_u8(a,uint32(f))=uint8(K)
l=f+1
goto m
n:N=108
*_u8(a,uint32(g))=uint8(N)
n=g+1
goto o
p:O=110
*_u8(a,uint32(n))=uint8(O)
o=n+1
goto q
s:base.MemoryCopy(m,t,b+16,h)
goto t
}
func Fn4545(m*base.Module,l0 int32)int32{a:=m.M
var l,x,e,n,i,y,j,o,p,q,f,g,h,z,A,r int32
var b,c,B,C,D,E,s,d,t,u,v,k,w int32
if uint32(l0)<=1119{e=l0<<1+22603168
goto b
}
if l0==8254{f=65662
goto a
}
if uint32(l0+-8192)<=4351{e=l0<<1+22589024
goto b
}
if uint32(l0-19968)<=20991{e=l0<<1+22574176
goto b
}
l= *(*int32)(unsafe.Add(a,_consts[27]))
if uint32(l0)<uint32(l){goto e
}
x= *(*int32)(unsafe.Add(a,_consts[28]))
if uint32(x)<=uint32(l0){goto e
}
e=(l0-l)<<1+22656096
b:n=int32(*_u16(a,uint32(e)))
if n!=0{j=n
goto f
}
i:if l0<=65292{goto j
}
switch l0-65504{case 0:goto k
case 1:goto l
case 2:goto m
default:}
if l0!=65293{goto n
}
return 8541
o:return 8514
g:return w+11553
c:return k
a:g=22656560
h=1
p:z=int32(*_u16(a,uint32(g)))
if z==l0{goto q
}
A=int32(*_u16(a,uint32(g+2)))
if l0==A{w=h
goto g
}
r=h+2
if r!=95{g=g+4
h=r
goto p
}
b=22657088
c=3
r:B=int32(*_u16(a,uint32(b)))
if B!=l0{goto s
}
d=c-3
d:t=65535
u=94
v=base.I32_div_u_s(d&t,u)
k=(d-v*u+v<<8+31009)&t
goto c
f:o=65535
p=j&o
q=32640
if uint32((j+q)&o)<=uint32(q){f=p
goto a
}
k=p
goto c
e:i=l0-57344
if 1879<uint32(i){goto i
}
y=base.I32_div_u_s(i&65535,int32(94))
j=y*162+i+32545
goto f
h:f=0
goto a
t:if l0==8741{goto o
}
goto h
j:if l0==0{goto u
}
if l0!=165{goto t
}
f=65628
goto a
u:return l0
m:return 8780
l:return 8562
k:return 8561
n:if l0!=65340{goto h
}
return 8512
q:w=h-1
goto g
v:d=c-1
goto d
w:d=c-2
goto d
s:C=int32(*_u16(a,uint32(b+2)))
if l0==C{goto w
}
D=int32(*_u16(a,uint32(b+4)))
if l0==D{goto v
}
E=int32(*_u16(a,uint32(b+6)))
if l0==E{d=c
goto d
}
s=c+4
if s!=379{b=b+8
c=s
goto r
}
k=f
goto c
}
func Fn4550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,t,h,c,b,g,d,u,n,v,I,w,x,y,z,J int32
var A,B,C,o,D,E,F,p,q,r,G,s,K,H,j,e int32
var f,i,k int32
l= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l1))
h=l+t
if t==0{goto f
}
if l3==0{goto f
}
c=l2
b=l
j:g=b+1
d=int32(*_u8(a,uint32(b)))
switch d-14{case 0:goto k
case 1:goto l
default:case 13:goto m
}
if uint32((d-33)&255)<=93{goto n
}
if base.I32_extend8_s(d)<0{goto g
}
K= *_i32(a,uint32(l4))
H=K
o:if H!=0{goto g
}
*_i32(a,uint32(c))=d
j=g
c:e=j
f=c+4
a:if uint32(h)<=uint32(e){i=e
k=f
goto d
}
if uint32(f)<uint32(l2+l3<<2){c=f
b=e
goto j
}
i=e
k=f
d: *_i32(a,uint32(l0))=i
*_i32(a,uint32(l1))=h-i
return(k-l2)>>2
f:i=l
k=l2
goto d
k: *_i32(a,uint32(l4))=1
e=g
f=c
goto a
l: *_i32(a,uint32(l4))=0
e=g
f=c
goto a
m:if h-g<=2{goto p
}
x=b+4
y=int32(*_u8(a,uint32(b)+2))
z=int32(*_u8(a,uint32(b)+1))
if z!=36{goto e
}
if y!=41{goto e
}
J=int32(*_u8(a,uint32(b)+3))
if J!=67{goto e
}
*_i32(a,uint32(l4))=0
e=x
f=c
goto a
p: *_i32(a,uint32(c))= -1
u=c+4
if uint32(h)<=uint32(g){e=g
f=u
goto a
}
n=b+2
if uint32(n)<uint32(h){goto q
}
v=n
r:I=int32(*_u8(a,uint32(b)+1))
if I==36{goto s
}
w=n
t:e=w
f=u
goto a
q:v=b+3
goto r
s:w=v
goto t
e: *_i32(a,uint32(c))= -1
if z==36{goto u
}
A=b+2
v:if y==41{goto w
}
B=A
x:j=B
goto c
u:A=b+3
goto v
w:B=x
goto x
g: *_i32(a,uint32(c))= -1
j=g
goto c
n:C= *_i32(a,uint32(l4))
if C!=1{H=C
goto o
}
if g==h{goto y
}
o=int32(*_u8(a,uint32(b)+1))
if 93<uint32((o-33)&255){s= -1
goto h
}
if uint32(d)<=70{goto z
}
if d==73{goto b
}
if 125<uint32(d){goto b
}
p= -13414
q=22832304
r=188
i:G=int32(*_u16(a,uint32(q+d*r+o<<1+p)))
if G!=0{s=G
goto h
}
b:s= -1
h: *_i32(a,uint32(c))=s
j=b+2
goto c
y: *_i32(a,uint32(c))= -1
i=h
k=c+4
goto d
z:D= -254
E=22805696
F=380
if d!=34{p=D
q=E
r=F
goto i
}
if uint32(o)<102{p=D
q=E
r=F
goto i
}
goto b
goto b
}
func Fn4851(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,H,b,n,I,o,J,i,K,p,L,N,q,r,s,t int32
var O,P,g,j,u,Q,R,c,v,S,w,T,U,V,x,y int32
var h,z,A,W,d,X,e,f,Y,B,Z,aa,C,D,E,ab int32
var ac,k,F,ad,G,ae,af,ag,ah,ai,aj,ak int64
l=0
H=m.G0
b=H-16
m.G0=b
n=1
I= *_i32(a,uint32(l0)+28)
if I!=n{goto f
}
i=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==4{goto g
}
p=1
L=Fn11526(m,i,b+8,p)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{goto d
}
q=i
r=9
s=p
h:t=0
Fn11503(m,r,s,t,t,q)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
a:m.G0=b+16
return
d:P= *_i32(a,uint32(l0)+16)
g=P-16
j= *_i32(a,uint32(g))
if j==0{goto i
}
if j==0{goto j
}
R= *_i32(a,uint32(j)+104)
c=R
k:k= *_i64(a,uint32(b)+8)
F=k+1008
if 7<uint64(F){goto l
}
switch base.I32_wrap_i64(F)-1{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:}
ah= *_i64(a,uint32(c)+48)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ah
goto a
f:o=1
Fn11502(m,o,o)
a=m.M
J=m.ExcPending
if J==0{q=l
r=n
s=l
goto h
}
b:return
g:ac= *_i64(a,uint32(i))
*_i64(a,uint32(b)+8)=ac
goto d
i:u=0
Fn13876(m,u,9058008,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
goto a
j:c=0
goto k
t:E=0
Fn10898(m,E,2,9056260,E)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto a
l:if uint64(k-4)<2{goto u
}
G=k
v:T= *_i32(a,uint32(g))
ae=Fn36448(m,T,base.I32_wrap_i64(G))
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend32_s(ae)
goto a
u:v= *_i32(a,uint32(g))
if v==0{goto w
}
S= *_i32(a,uint32(v)+36)
w=S
x:if w==0{goto t
}
ad= *_i64(a,uint32(b)+8)
G=ad
goto v
w:w=0
goto x
o:ak=int64(*_i32(a,uint32(c)+32))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ak
goto a
n:aj= *_i64(a,uint32(c)+40)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aj
goto a
q:ai=int64(*_i32(a,uint32(c)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ai
goto a
r:y= *_i32(a,uint32(g))
h=b+4
if y==0{goto y
}
if h!=0{goto z
}
A:A= *_i32(a,uint32(y)+544)
if A==0{goto B
}
W=Fn1794(m,A)
a=m.M
d=W
c:X= *_i32(a,uint32(b)+4)
if X!=0{goto e
}
if d==0{goto e
}
e=Fn37997(m,d)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
B=f+20
if e!=0{goto C
}
D:Z=0
*_u8(a,uint32(e+B))=uint8(Z)
C=f
D=262
E: *_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1))=C
goto a
s:V=int32(*_u8(a,uint32(c)+1))
if V!=0{goto F
}
x=2
G: *_i32(a,uint32(l1)+8)=x
goto a
m:ag= *_i64(a,uint32(c)+24)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ag
goto a
p:af= *_i64(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=af
goto a
F:x=3
goto G
H:d=z
goto c
y:z=0
if h==z{goto H
}
*_i32(a,uint32(h))=38
d=0
goto c
z: *_i32(a,uint32(h))=0
goto A
B:d=0
goto c
e:aa= *(*int32)(unsafe.Add(a,_consts[29]))
C=aa
D=6
goto E
C:base.MemoryCopy(m,B,d,e)
goto D
}
func Fn5638(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,e,v,K,h,L,i,c,N,O,j,P,w,Q,n,o int32
var x,y,z,k,A,l,B,R,p,S,T,U,q,V,W,X int32
var C,Y,D,E,Z,F,aa,ab,r,b,ac,ad,ae,s,d,af int32
var ag,ah,ai,aj,g,ak,al,f,am,G,an,ao,t int32
var ap,u,H,I int64
J=m.G0
e=J-16
m.G0=e
*_i64(a,uint32(e)+8)=8192
v= *_i32(a,uint32(l0)+28)
if uint32(v-3)<=4294967293{goto h
}
i=l0+48
c= *(*int32)(unsafe.Add(a,_consts[30]))
N=int32(*_u8(a,uint32(l0)+56))
if N==8{goto i
}
p=c
j:if p==0{goto k
}
T= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,T+20,0,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:m.G0=e+16
return
h:Fn11502(m,1,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
L=m.ExcPending
if L==0{goto b
}
a:return
c:if v==1{goto d
}
q=l0- -64
V=int32(*_u8(a,uint32(l0)+72))
if V==4{goto l
}
W=Fn11526(m,q,e+8,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto d
}
C=0
Fn11503(m,9,2,C,C,q)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
i:if c==0{goto c
}
O= *_i32(a,uint32(i))
j= *_i32(a,uint32(O)+16)
if j==c{goto c
}
P=int32(*_u8(a,uint32(c)+16))
if P&1!=0{goto m
}
z=j
n:k= *_i32(a,uint32(z)+8)
A=base.B2i32(k==c)
if k==c{l=A
goto e
}
if k!=0{z=k
goto n
}
l=A
e:B=l
o:if B!=0{goto c
}
R= *(*int32)(unsafe.Add(a,_consts[30]))
p=R
goto j
m:w= *_i32(a,uint32(j)+312)
if w==0{goto p
}
Q= *_i32(a,uint32(j)+328)
n=Q
o=w-1
q:x= *_i32(a,uint32(n))
y=base.B2i32(x==c)
if x==c{l=y
goto e
}
if o!=0{n=n+4
o=o-1
goto q
}
l=y
goto e
p:B=0
goto o
k:Fn11503(m,9,1,0,18,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
d:D= *_i32(a,uint32(i))
E=D-8
Z= *_i32(a,uint32(E))
if Z==0{goto r
}
u= *_i64(a,uint32(e)+8)
if u<0{goto s
}
H=4026531840
if uint64(H)<=uint64(u){goto t
}
I=u
u:r=base.I32_wrap_i64(I)
b=Fn11462(m,(r+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(b))=94489280513
*_i32(a,uint32(b)+16)=r
*_i64(a,uint32(b)+8)=0
ad= *_i32(a,uint32(E))
ae= *_i32(a,uint32(D-4))
s=b+20
d=Fn36690(m,ad,ae,s,r)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if d<0{goto v
}
ah=0
*_u8(a,uint32(d+s))=uint8(ah)
ai=int32(*_u8(a,uint32(b)+4))
if ai&64!=0{goto f
}
aj= *_i32(a,uint32(b))
if aj!=1{goto f
}
g=Fn11467(m,b,1,d,24)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=d
al= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=al& -513
t=g
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=t
goto b
l:ap= *_i64(a,uint32(q))
*_i64(a,uint32(e)+8)=ap
goto d
r:F=0
Fn13876(m,F,9048890,F)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
s:Fn11511(m,2,9435460,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
t:I=H
goto u
v:Fn11415(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:f=Fn11462(m,(d+28)&-8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
G=d+1
if G!=0{goto w
}
x:an=int32(*_u8(a,uint32(b)+4))
if an&64!=0{t=f
goto g
}
ao= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ao-1
t=f
goto g
w:base.MemoryCopy(m,f+20,s,G)
goto x
}
func Fn5705(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var au,k,b,av,J,aw,K,ax,L,N,s,ay,az,O,aA,aB int32
var P,aC,Q,l,R,aD,n,d,S,t,g,u,i,T,v,U int32
var V,o,p,W,X,aE,Y,c,aF,aG,Z,aa,w,aH,aI,ab int32
var ac,x,y,z,ad,ae,af,A,ag,B,ah,aJ,q,ai,aj,r int32
var C,ak,al,aK,aL,am,an,e,f,aM,ao,aN,D,E,aO,ap int32
var aq,aP,F,G,aQ,ar,h,aR,H,aS,aT,as,j,at,aU,aV int32
var aW,aX,aY,I int32
_,_=aK,aR
au=m.G0
k=au-16
m.G0=k
b=Fn11440(m)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
J=0
Fn13253(m,b,64,J,J)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
K=int32(*_u8(a,uint32(l0)))
if l1!=1{goto h
}
if K&255!=47{goto h
}
ax= *_i32(a,uint32(l2)+24)
if ax!=0{goto i
}
e:aA=Fn11205(m,23295852,b,0,8685424)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
I=aA
j:m.G0=k+16
return I
b:return 0
c:P= *_i32(a,uint32(l2)+20)
if P!=0{goto n
}
o:e= *_i32(a,uint32(b)+20)
f= *_i32(a,uint32(b+32))
aM= *_i32(a,uint32(b)+8)
ao=aM&4
if ao==0{goto p
}
aq=3
if uint32(e)<=uint32(f){j=aq
goto d
}
aP= *_i32(a,uint32(b)+16)
F=f
G=aP+f<<4+8
q:aQ=int32(*_u8(a,uint32(G)))
if aQ!=0{h=F
goto f
}
ar=F+1
if e!=ar{F=ar
G=G+16
goto q
}
j=aq
d:at=j
r:if at!=3{goto s
}
aX=Fn11205(m,23295852,b,0,8685424)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
I=aX
goto j
i:L=base.B2i32(K&255==47)
N=l1-L
if uint32(N)<5{goto c
}
s=l0+L
ay= *_i32(a,uint32(s))
az=int32(*_u8(a,uint32(s+4)))
if ay^1634234414|(az^114)!=0{goto c
}
if N==5{goto e
}
O=int32(*_u8(a,uint32(s)+5))
if O==92{goto e
}
if O!=47{goto c
}
goto e
h:if l1==0{goto c
}
goto i
n:aC= *_i32(a,uint32(l2)+16)
Q=l1^ -1
l=aC+24
R=P<<5
t:aD=int32(*_u8(a,uint32(l-16)))
if aD==0{goto a
}
n= *_i32(a,uint32(l))
d= *_i32(a,uint32(n)+16)
if uint32(d)<=uint32(l1){goto u
}
v:c=n+20
aF=int32(*_u8(a,uint32(l0)))
if aF==47{goto w
}
x=0
if l1==x{B=x
goto k
}
y=c
z=l0
ad=l1
x:ae=int32(*_u8(a,uint32(y)))
af=int32(*_u8(a,uint32(z)))
if ae==af{goto y
}
B=ae-af
k:if B!=0{goto a
}
ah=l1+c
aJ=int32(*_u8(a,uint32(ah)))
if aJ!=47{goto a
}
q=ah+1
ai=d+Q
aj=Fn37982(m,q,47,ai)
a=m.M
if aj==0{r=ai
C=q
goto l
}
r=aj+(l1+(q+Q)^ -1)
C=q
l:if r==0{goto a
}
ak=r
al=C
z: *_i32(a,uint32(k)+8)=1
aK=Fn13293(m,b,al,ak,k)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
a:am=32
an=R-am
if an!=0{l=l+am
R=an
goto t
}
goto o
u:if d==0{goto a
}
if uint32(d)<uint32(l1){goto a
}
if l1==0{goto A
}
S=int32(*_u8(a,uint32(n+20)))
if S==0{goto B
}
t=n+21
g=l0
u=l1-1
i=S
C:T=int32(*_u8(a,uint32(g)))
if i!=T{o=g
p=i
goto g
}
if T==0{o=g
p=i
goto g
}
if u==0{o=g
p=i
goto g
}
v=1
U=g+v
V=int32(*_u8(a,uint32(t)))
if V!=0{t=t+v
g=U
u=u-v
i=V
goto C
}
o=U
p=0
g:W=o
X=p
D:aE=int32(*_u8(a,uint32(W)))
Y=X-aE
E:if Y==0{goto a
}
goto v
A:Y=0
goto E
B:W=l0
X=0
goto D
w:aG=int32(*_u8(a,uint32(c)))
Z=base.B2i32(aG==47)
aa=d-Z
if uint32(aa)<5{goto m
}
w=c+Z
aH= *_i32(a,uint32(w))
aI=int32(*_u8(a,uint32(w+4)))
if aH^1634234414|(aI^114)!=0{goto m
}
if aa==5{goto a
}
ab=int32(*_u8(a,uint32(w)+5))
if ab==47{goto a
}
if ab==92{goto a
}
m:ac=Fn37982(m,c,47,d)
a=m.M
if ac==0{ak=d
al=c
goto z
}
r=ac-c
C=c
goto l
y:A=1
ag=ad-A
if ag!=0{y=y+A
z=z+A
ad=ag
goto x
}
B=x
goto k
f:aR=base.B2i32(uint32(e)<=uint32(h))
if uint32(e)<=uint32(h){goto F
}
H=2
G:if ao!=0{j=H
goto d
}
if uint32(e)<=uint32(h){j=H
goto d
}
aS= *_i32(a,uint32(b)+16)
aT= *_i32(a,uint32(aS+h<<5)+24)
if aT!=0{goto H
}
as=2
I:j=as
goto d
p:if uint32(e)<=uint32(f){h=f
goto f
}
aN= *_i32(a,uint32(b)+16)
D=f
E=aN+f<<5+8
J:aO=int32(*_u8(a,uint32(E)))
if aO!=0{h=D
goto f
}
ap=D+1
if e!=ap{D=ap
E=E+32
goto J
}
at=3
goto r
F:H=3
goto G
H:as=1
goto I
s:Fn13340(m,b,309,4305,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
aV=Fn11205(m,23295852,b,0,8685424)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
I=aV
goto j
}
func Fn5895(m*base.Module,l0 int32)int32{a:=m.M
var d,c,f,b,I,J,K,g,L,N,s,O,P,Q,t,R int32
var S,T,U,V,W,u,X,v,w,Y,Z,x,aa,y,e,ab int32
var z,ac,h,i,j,ad,A,k,l,n,B,C,D,o,E,p int32
var F,G,ae,af,ag,q,H,ah,ai,aj,ak,al,am,r int32
var an,ao,ap,aq,ar,as,at int64
_=al
d=m.G0
c=d+ -64
m.G0=c
f= *_i32(a,uint32(l0))
b=Fn11450(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.MemoryCopy(m,b,f,int32(272))
J=int32(*_u16(a,uint32(b)+268))
K=J&65279
*_u16(a,uint32(b)+268)=uint16(K)
g= *_i32(a,uint32(b))
L=int32(*_u8(a,uint32(g)+4))
if L&64==0{goto f
}
g:s= *_i32(a,uint32(b)+12)
if s!=0{goto h
}
i:t= *_i32(a,uint32(b)+236)
if t!=0{goto j
}
k:Fn5838(m,b+240)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn13253(m,d+-56,128,4334,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn13322(m,d+-56,f+40,4444)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn13319(m,d+-56,4445,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
an= *_i64(a,uint32(c)+56)
*_i64(a,uint32(b)+88)=an
ao= *_i64(a,uint32(c)+48)
*_i64(a,uint32(b)+80)=ao
ap= *_i64(a,uint32(c)+40)
*_i64(a,uint32(b)+72)=ap
aq= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+64)=aq
ar= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+56)=ar
as= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+48)=as
at= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+40)=at
u=0
Fn13253(m,b+152,4,u,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
v=b+96
w=0
Fn13253(m,v,4,w,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn13322(m,v,f+96,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[31]))
if x!=0{goto l
}
m:ae= *_i32(a,uint32(b))
*_i32(a,uint32(c)+16)=13
*_i32(a,uint32(c)+8)=b
af=Fn13284(m,27992512,ae,d+-56)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{r= -1
goto c
}
*(*int64)(unsafe.Add(a,_consts[32]))=0
q=0
*(*int32)(unsafe.Add(a,_consts[33]))=q
H= *_i32(a,uint32(b)+16)
if H==q{goto d
}
ah= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+16)=13
*_i32(a,uint32(c)+8)=b
ai=Fn13291(m,27992576,ah,H,d+-56)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto d
}
ak= *_i32(a,uint32(b))
al=Fn13309(m,27992512,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
r= -1
c:m.G0=c- -64
return r
a:return 0
f:N= *_i32(a,uint32(g))
*_i32(a,uint32(g))=N+1
goto g
h:O= *_i32(a,uint32(b)+16)
P=Fn11472(m,s,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+12)=P
goto i
j:R=Fn11471(m,t)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+236)=R
goto k
l:aa= *(*int32)(unsafe.Add(a,_consts[34]))
y=x<<5
e=aa
n:ab=int32(*_u8(a,uint32(e+8)))
if ab==0{goto b
}
z= *_i32(a,uint32(e))
ac= *_i32(a,uint32(z))
h= *_i32(a,uint32(ac))
i= *_i32(a,uint32(b))
if h!=i{goto o
}
p: *_i32(a,uint32(z))=b
b:F=32
G=y-F
if G!=0{y=G
e=e+F
goto n
}
goto m
o:j= *_i32(a,uint32(h)+16)
ad= *_i32(a,uint32(i)+16)
if j!=ad{goto b
}
A=20
k=0
if j==k{p=k
goto e
}
l=h+A
n=i+A
B=j
q:C=int32(*_u8(a,uint32(l)))
D=int32(*_u8(a,uint32(n)))
if C==D{goto r
}
p=C-D
e:if p!=0{goto b
}
goto p
r:o=1
E=B-o
if E!=0{l=l+o
n=n+o
B=E
goto q
}
p=k
goto e
d: *_i32(a,uint32(l0))=b
r=q
goto c
}
func Fn5943(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,g,h,i,L,d,j,k,N,O,P,Q,c,e,R int32
var S,T,U,l,n,V,W,o,p,q,X,Y,r,Z,aa,ab int32
var ac,ad,s,t,u,ae,af,v,w,ag,x,ah,ai,aj,ak,al int32
var am,y,z,f,an int32
var ao,A,B,ap,aq,C,D,E,F,G,H,ar,as,I,J int64
_,_=R,T
K=m.G0
b=K-208
m.G0=b
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto f
}
if g==0{goto c
}
d=l0+48
j=int32(*_u8(a,uint32(l0)+56))
if j==4{goto g
}
k=1
if j==k{goto c
}
N=Fn11526(m,d,b+32,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{y=9
z=d
f=k
goto d
}
ao= *_i64(a,uint32(b)+32)
F=ao
h:t=base.I32_wrap_i64(F)
u=b+112
if 16<=uint32(t){goto i
}
ae=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if ae==0{goto j
}
k:v=t<<4
ar= *_i64(a,uint32(v)+uint32(_consts[36]))
*_i64(a,uint32(u)+8)=ar
as= *_i64(a,uint32(v)+uint32(_consts[37]))
*_i64(a,uint32(u))=as
w=0
l:if w<0{goto m
}
x=Fn13254(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=x
Fn13263(m,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
I= *_i64(a,uint32(b)+112)
if I== -1{goto n
}
Fn11565(m,l1,I)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
o:J= *_i64(a,uint32(b)+120)
if J== -1{goto p
}
Fn11565(m,l1,J)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:m.G0=b+208
return
d:Fn11503(m,y,f,0,f,z)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
f:h=1
i=0
Fn11502(m,i,h)
a=m.M
L=m.ExcPending
if L==0{y=h
z=i
f=0
goto d
}
a:return
g:E= *_i64(a,uint32(d))
*_i64(a,uint32(b)+32)=E
F=E
goto h
c:P=Fn13254(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=P
c=23311952
e=8913207
q: *_i32(a,uint32(b)+16)=e
R=Fn11088(m,b+112,80,8618865,b+16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b))=e
T=Fn11088(m,b+32,80,8611532,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l= *_i32(a,uint32(c))
n=b+192
if 16<=uint32(l){goto r
}
V=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if V==0{goto s
}
t:o=l<<4
ap= *_i64(a,uint32(o)+uint32(_consts[36]))
*_i64(a,uint32(n)+8)=ap
aq= *_i64(a,uint32(o)+uint32(_consts[37]))
*_i64(a,uint32(n))=aq
p=0
u:if 0<=p{goto v
}
aa= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[38]))=aa
ab= *_i32(a,uint32(l1))
Fn13315(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e:s= *_i32(a,uint32(c+12))
if s!=0{c=c+8
e=s
goto q
}
goto b
w:Fn11550(m,l1,b+112,r,D)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto e
r: *(*int32)(unsafe.Add(a,_consts[21]))=28
p= -1
goto u
s:base.MemoryFill(m,int32(28118064),int32(255),int32(256))
A=1024
*(*int64)(unsafe.Add(a,_consts[39]))=A
*(*int64)(unsafe.Add(a,_consts[40]))=A
B=8388608
*(*int64)(unsafe.Add(a,_consts[41]))=B
*(*int64)(unsafe.Add(a,_consts[42]))=B
W=1
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(W)
goto t
v:q=Fn37997(m,b+32)
a=m.M
C= *_i64(a,uint32(b)+192)
if C== -1{goto x
}
Fn11550(m,l1,b+32,q,C)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
y:r=Fn37997(m,b+112)
a=m.M
D= *_i64(a,uint32(b)+200)
if D!= -1{goto w
}
Fn11556(m,l1,b+112,r,9035553,9)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
x:Fn11556(m,l1,b+32,q,9035553,9)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto y
i: *(*int32)(unsafe.Add(a,_consts[21]))=28
w= -1
goto l
j:base.MemoryFill(m,int32(28118064),int32(255),int32(256))
G=1024
*(*int64)(unsafe.Add(a,_consts[39]))=G
*(*int64)(unsafe.Add(a,_consts[40]))=G
H=8388608
*(*int64)(unsafe.Add(a,_consts[41]))=H
*(*int64)(unsafe.Add(a,_consts[42]))=H
af=1
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(af)
goto k
m: *_i32(a,uint32(l1)+8)=2
ag= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[38]))=ag
goto b
n:Fn11572(m,l1,9035553,9)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto o
p:Fn11572(m,l1,9035553,9)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
goto b
}
func Fn6075(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,r,Q,R,d int32
var i,S,s,T,t,U,V,W,l,u,X,Y,Z,aa,g,ab int32
var ac,v,w,n,e,o,h,x,p,y,z,j,k,A,B,ad int32
var ae,af,C,ag,ah,ai,aj,ak,f,al,am,D,an,q,ao,E int32
var ap int32
_,_=J,aj
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[43]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=int32(*_u8(a,uint32(b)+148))
if P&2!=0{goto j
}
Fn6483(m,c,0,9194817,5)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c))
S=int32(*_u8(a,uint32(b)+148))
if S&2!=0{goto k
}
X=Fn6489(m,b,i,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<=X{goto d
}
Fn11415(m,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j:r=0
Fn10898(m,r,1,9601635,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=Fn6501(m,b,c+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if g==0{goto e
}
ac= *_i32(a,uint32(c)+12)
if ac==6{goto m
}
Fn11415(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e:ah=int32(*_u16(a,uint32(b)+148))
if ah==0{goto n
}
ai= *(*int32)(unsafe.Add(a,_consts[43]))
aj=Fn11970(m,ai,9601454,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
al=int32(*_u8(a,uint32(l0)+24))
if al!=10{goto o
}
q= *_i32(a,uint32(f)+8)
ao= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=ao
*_i32(a,uint32(l1))=q
if E&65280==0{goto b
}
ap= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ap+1
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+164)
W= *_i32(a,uint32(b)+168)
l=W
u=V
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:T= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(T-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,i,d)
goto t
m:v=9194816
w=int32(*_u8(a,uint32(g)))
if w==0{goto u
}
n=g+1
e=v
o=5
h=w
v:x=int32(*_u8(a,uint32(e)))
if h!=x{j=e
k=h
goto c
}
if x==0{j=e
k=h
goto c
}
if o==0{j=e
k=h
goto c
}
p=1
y=e+p
z=int32(*_u8(a,uint32(n)))
if z!=0{n=n+p
e=y
o=o-p
h=z
goto v
}
j=y
k=0
c:A=j
B=k
w:ad=int32(*_u8(a,uint32(A)))
Fn11415(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if B-ad!=0{goto e
}
Fn6591(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
C=0
*_u16(a,uint32(b)+148)=uint16(C)
*_i32(a,uint32(b)+88)=1
*_i64(a,uint32(b)+128)=0
*_u8(a,uint32(b)+93)=uint8(C)
*_i32(a,uint32(l1)+8)=3
goto b
u:A=v
B=0
goto w
n: *_i32(a,uint32(l1)+8)=2
goto b
o:am= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
an= *_i32(a,uint32(f))
*_i32(a,uint32(f))=an+1
goto b
}
func Fn6623(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var F,b,g,G,r,H,l,s,t,h,u,n,d,I,J,K int32
var L,N,i,O,v,e,w,P,o,Q,x,f,y,c,R,z int32
var S,A,T,B,U,p,V,W,C,X,D,Y,Z,aa,ab,j int32
var ac,E,ad,ae,af,ag,ah,ai,aj,ak,al,k int32
var am,q int64
F=m.G0
b=F-16
m.G0=b
g= *_i32(a,uint32(l1)+16)
if g==0{k= -1
goto b
}
am=Fn13411(m,8829071,27)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if am!=0{k=0
goto b
}
r=l1+20
H= *_i32(a,uint32(r))
l= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l))
t=base.I32_rem_u_s(H,s)
h=0
u=l
n=s
h:d= *_i32(a,uint32(u)+8)
if uint32(t)<uint32(h){i=n
goto e
}
I= *_i32(a,uint32(d)+4)
if uint32(I+h)<=uint32(t){i=n
goto e
}
J= *_i32(a,uint32(d))
K=Fn6590(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto i
}
N= *_i32(a,uint32(l))
i=N
e:O= *_i32(a,uint32(d)+4)
v=O+h
if uint32(v)<uint32(i){h=v
u=d
n=i
goto h
}
j:w=0
Fn10898(m,w,2,8953885,w)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:k= -1
b:m.G0=b+16
return k
a:return 0
k:o= *_i32(a,uint32(e)+136)
if o==0{goto l
}
Q= *_i32(a,uint32(o)+16)
x=o+20
f=Q
m:y=g+f
c=Fn11462(m,(y+28)&-8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c)+16)=y
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
z=c+20
if f!=0{goto n
}
o:if g!=0{goto p
}
q:q=Fn13411(m,8929809,22)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 2147483648<=q{goto r
}
if q<=0{goto s
}
p=base.I32_wrap_i64(q)
f: *_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=c
V=Fn6514(m,e,0,b+12,9295743,9090595,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
C= *_i32(a,uint32(c)+4)
if C&64!=0{goto d
}
X= *_i32(a,uint32(c))
D=X-1
*_i32(a,uint32(c))=D
if D!=0{goto d
}
if C&128!=0{goto t
}
Fn11415(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:Z= *_i32(a,uint32(b)+12)
aa=Fn6489(m,e,Z,V)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if 0<=aa{goto u
}
v:E=0
Fn10898(m,E,2,8653997,E)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+12)
Fn11415(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
i:e= *_i32(a,uint32(d))
if e!=0{goto k
}
goto j
l:x=23338592
f=17
goto m
n:base.MemoryCopy(m,z,x,f)
goto o
p:base.MemoryCopy(m,f+z,r,g)
goto q
r:A=0
Fn10898(m,A,8,9467125,A)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
p=2147483647
goto f
s:B=0
Fn10898(m,B,8,8599835,B)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=1440
goto f
t:Fn38023(m,c)
a=m.M
goto d
w:ag= *_i32(a,uint32(b)+12)
Fn11415(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+8)
if ai!=2{goto g
}
aj=int32(*_u8(a,uint32(j)))
if aj!=58{goto g
}
Fn11415(m,j)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
k=0
goto b
u:j=Fn6501(m,e,b+8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if j!=0{goto w
}
goto v
g:Fn11415(m,j)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
goto c
}
func Fn7477(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,F,c,b,d,G,H,I,J,K,o,h,p,q,i,L int32
var r,j,s,k,t,N,O,P,u,Q,R,e,S,v,w,T int32
var f,U,l,V,W,x,X,Y,y,Z,aa,g,ab,z,ac,ad int32
var A,ae,B,C,af,ag,ah,ai,aj,n,ak,al,am,an,ao,D int32
var ap,aq int32
_=al
E=m.G0
F=m.G4
if E-F<65536{goto h
}
c=m.G0
b=c+ -64
m.G0=b
d=0
*_i32(a,uint32(b)+56)=d
*_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=d
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -12
*_i32(a,uint32(c+-44))=c+ -24
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -16
*_i32(a,uint32(b)+8)=c+ -8
*_i32(a,uint32(b)+12)=c+ -20
H=Fn11538(m,G,9599862,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto b
}
J= *_i32(a,uint32(b)+48)
if J==0{goto i
}
o= *_i32(a,uint32(l0)+16)
h=o-72
p= *_i32(a,uint32(h))
if p!=0{goto j
}
k:i=0
Fn13876(m,i,9022258,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r=i
l:j= *_i32(a,uint32(o-44))
if j!=0{goto m
}
e=r
n:if e==0{goto c
}
S= *_i32(a,uint32(e)+4)
if S==1{f=e
goto d
}
v= *_i32(a,uint32(e)+20)
if v!=0{f=v
goto d
}
c:w=0
Fn10898(m,w,2,8493016,w)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b- -64
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:Fn11516(m,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
j:q= *_i32(a,uint32(p))
if q!=0{r=q
goto l
}
goto k
d:U= *_i32(a,uint32(b)+60)
l=Fn15347(m,U,c+-28)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if l==0{goto o
}
g=l
p:ab= *_i32(a,uint32(b)+52)
z=Fn15437(m,f,g,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if z==0{goto e
}
ad= *_i32(a,uint32(z)+4)
if ad==16{goto e
}
A=0
Fn10898(m,A,2,8532496,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
q:if l!=0{goto r
}
f:D= *_i32(a,uint32(b)+36)
if D==0{goto b
}
ap= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[ap].(func(*base.Module,int32))(m,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
m:s= *_i32(a,uint32(h))
if s!=0{goto s
}
t:t=0
Fn13876(m,t,9022258,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
u:if uint32(j)<=3{goto v
}
u=k
w:Q=Fn7461(m,h,u,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=Q
goto n
s:k= *_i32(a,uint32(s))
if k!=0{goto u
}
goto t
v:O=int32(*_u8(a,uint32(j)+uint32(_consts[44])))
P= *_i32(a,uint32(k+O))
u=P
goto w
o:W= *_i32(a,uint32(b)+40)
if W==0{aa= *_i32(a,uint32(b)+60)
g=aa
goto p
}
x= *_i32(a,uint32(b)+36)
if x!=0{goto x
}
y:y=0
Fn10898(m,y,2,8994333,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
x:X= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[X].(func(*base.Module,int32))(m,x)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto y
e:B= *_i32(a,uint32(b)+52)
if B==0{goto z
}
C=Fn15434(m,f,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C!=0{n=C
goto g
}
ag= *_i32(a,uint32(b)+52)
ah= *_i32(a,uint32(b)+36)
ai=Fn15353(m,f,ag,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
n=ai
g:ak= *_i32(a,uint32(b)+56)
al=Fn15374(m,f,n,g,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto q
z:n=0
goto g
r:an= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[an].(func(*base.Module,int32))(m,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto f
goto f
}
func Fn7578(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ae,b,F,af,p,G,q,d,ag,ah,H,ai,I,e,aj,ak int32
var al,am,J,an,K,r,s,t,ao,L,u,N,O,ap,aq,ar int32
var v,P,w,x,as,Q,at,au,R,c,y,av,S,z,T,j int32
var k,U,aw,ax,V,A,W,B,l,X,n,f,ay,az,Y,aA int32
var aB,C,Z,aC,aD,g,aE,aF,aa,aG,o,aH,aI,aJ,D,h int32
var i,aK,ab,aL,aM,ac int32
var ad,aN,aO,E,aP int64
_,_,_,_=ag,ak,ap,aN
ae=m.G0
b=ae-16
m.G0=b
F= *(*int32)(unsafe.Add(a,_consts[45]))
if F==0{goto b
}
af= *_i32(a,uint32(F)+60)
if af==0{goto b
}
p= *_i32(a,uint32(l2)+8)
if p==0{goto b
}
*_i64(a,uint32(b)+8)=0
G= *_i32(a,uint32(l2)+36)
if G==0{goto d
}
q= *_i32(a,uint32(G)+8)
if q==0{goto d
}
d=Fn37997(m,q)
a=m.M
ag=Fn13743(m,b+8,d,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if d!=0{goto j
}
k:I= *_i32(a,uint32(b)+8)
*_i32(a,uint32(I)+16)=d
e=d+1
aj= *_i32(a,uint32(b)+12)
if uint32(aj)<=uint32(e){goto l
}
J=I
m:an=58
*_u8(a,uint32(e+J+19))=uint8(an)
K= *_i32(a,uint32(b)+8)
*_i32(a,uint32(K)+16)=e
r= *_i32(a,uint32(l2)+8)
s=Fn37997(m,r)
a=m.M
t=e+s
ao= *_i32(a,uint32(b)+12)
if uint32(ao)<=uint32(t){u=t
N=r
O=s
goto e
}
v=t
P=r
w=s
x=K
n:if w!=0{goto o
}
p:Q= *_i32(a,uint32(b)+8)
at=0
*_u8(a,uint32(Q+v)+20)=uint8(at)
*_i32(a,uint32(Q)+16)=v
au= *(*int32)(unsafe.Add(a,_consts[45]))
R= *_i32(a,uint32(au)+60)
c= *_i32(a,uint32(b)+8)
ad= *_i64(a,uint32(c)+8)
if ad==0{goto q
}
E=ad
r:y= *_i32(a,uint32(R)+16)
av= *_i32(a,uint32(R)+12)
S= *_i32(a,uint32(y+(av|base.I32_wrap_i64(E))<<2))
if S== -1{goto s
}
z=S+y
T= *_i32(a,uint32(z)+24)
if T==c{B=z
goto f
}
j=z
k=T
t:aP= *_i64(a,uint32(j)+16)
if aP!=E{goto c
}
if k==0{goto c
}
U= *_i32(a,uint32(k)+16)
aw= *_i32(a,uint32(c)+16)
if U!=aw{goto c
}
ax=Fn37983(m,k+20,c+20,U)
a=m.M
if ax==0{B=j
goto f
}
c:V= *_i32(a,uint32(j)+12)
if V== -1{goto u
}
A=V+y
W= *_i32(a,uint32(A)+24)
if W!=c{j=A
k=W
goto t
}
B=A
f:l=B
g:if l==0{goto h
}
X= *_i32(a,uint32(l))
n= *_i32(a,uint32(X)+28)
if n==0{goto h
}
f= *_i32(a,uint32(b)+8)
if f!=0{goto v
}
Z=n
w: *_i32(a,uint32(b)+12)=0
aC=Fn7529(m,l0,Z,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
ac=aC
x:m.G0=b+16
return ac
b:o=Fn15087(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn15682(m,o,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if o==0{goto y
}
aJ= *_i32(a,uint32(o))
D=aJ
z:h=Fn37997(m,D)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
ab=i+20
if h!=0{goto A
}
B: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=i
aL=0
*_u8(a,uint32(h+ab))=uint8(aL)
Fn15092(m,o)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
ac=l0
goto x
e:ap=Fn13743(m,b+8,u,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b)+8)
v=u
P=N
w=O
x=ar
goto n
d:L=Fn37997(m,p)
a=m.M
u=L
N=p
O=L
goto e
a:return 0
j:H= *_i32(a,uint32(b)+8)
ai= *_i32(a,uint32(H)+16)
base.MemoryCopy(m,H+ai+20,q,d)
goto k
l:ak=Fn13743(m,b+8,e,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(b)+8)
J=am
goto m
o:as= *_i32(a,uint32(x)+16)
base.MemoryCopy(m,x+as+20,P,w)
goto p
h:g= *_i32(a,uint32(b)+8)
if g==0{goto b
}
aE=int32(*_u8(a,uint32(g)+4))
if aE&64!=0{goto b
}
aF= *_i32(a,uint32(g))
aa=aF-1
*_i32(a,uint32(g))=aa
if aa!=0{goto b
}
Fn11415(m,g)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
q:aN=Fn13772(m,c)
a=m.M
aO= *_i64(a,uint32(c)+8)
E=aO
goto r
s:l=0
goto g
u:l=0
goto g
v:ay=int32(*_u8(a,uint32(f)+4))
if ay&64!=0{C=n
goto i
}
az= *_i32(a,uint32(f))
Y=az-1
*_i32(a,uint32(f))=Y
if Y!=0{C=n
goto i
}
Fn11415(m,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(X)+28)
C=aB
i: *_i32(a,uint32(b)+8)=0
Z=C
goto w
y:D=0
goto z
A:base.MemoryCopy(m,ab,D,h)
goto B
}
func Fn8665(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,k,y,d,z,l,A,B,n,C,D,g,o,p,E int32
var F,h,G,q,H,e,I,r,J,K,f,s,t,L,N,O int32
var P,Q,R,S,c,u,T,U,i,j,V,v,W,w int32
var X,Y,Z int64
_=P
x=m.G0
b=x-112
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+80)=0
if k&-2!=2{goto e
}
l=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A!=7{goto f
}
n=l0- -64
C=Fn11608(m,n,b+32,b+12,b+80)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto g
}
Fn11603(m,b+12)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if k!=2{goto h
}
*_i32(a,uint32(l1)+8)=1
d:e= *_i32(a,uint32(l))
I= *_i32(a,uint32(e)+24)
if I==0{goto b
}
*_i32(a,uint32(b)+56)=l1
*_i64(a,uint32(b)+68)=4294967298
*_i32(a,uint32(b)+60)=b+80
r= *_i32(a,uint32(e)+20)
if r==0{goto b
}
J= *_i32(a,uint32(e)+8)
K= *_i32(a,uint32(e)+16)
f=K
s=r
i:t=f+8
L=int32(*_u8(a,uint32(t)))
if L==0{goto c
}
N= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+88)=N
X= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+80)=X
Y= *_i64(a,uint32(f))
O= *_i32(a,uint32(t))
*_i32(a,uint32(b)+104)=O
*_i64(a,uint32(b)+96)=Y
P=Fn12021(m,b+32,b+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,b+80)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(l1)+8))
switch S{case 0:goto j
default:case 10:goto k
}
c:w=s-1
if w!=0{f=f+(32-J<<2&16)
s=w
goto i
}
b:m.G0=b+112
return
e:Fn11502(m,2,3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
z=m.ExcPending
if z==0{goto b
}
a:return
f:Fn11503(m,9,1,0,6,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
g:g= *_i32(a,uint32(b)+80)
if g!=0{goto l
}
o=9
m:if g!=0{goto n
}
p=12
o:Fn11503(m,o,2,g,p,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l:o=2
goto m
n:p=0
goto o
h:h= *_i32(a,uint32(l0)+80)
G= *_i32(a,uint32(l0)+84)
q= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l1)+8)=q
*_i32(a,uint32(l1)+4)=G
*_i32(a,uint32(l1))=h
if q&65280==0{goto d
}
H= *_i32(a,uint32(h))
*_i32(a,uint32(h))=H+1
goto d
j: *_i32(a,uint32(l1)+8)=1
goto b
k:c= *_i32(a,uint32(l1))
u= *_i32(a,uint32(c))
if u==1{goto p
}
*_i32(a,uint32(c))=u-1
i= *_i32(a,uint32(l1))
j= *_i32(a,uint32(i)+8)
V= *_i32(a,uint32(i)+12)
v= *_i32(a,uint32(i)+16)
*_i32(a,uint32(l1)+8)=v
*_i32(a,uint32(l1)+4)=V
*_i32(a,uint32(l1))=j
if v&65280==0{goto c
}
W= *_i32(a,uint32(j))
*_i32(a,uint32(j))=W+1
goto c
p:Z= *_i64(a,uint32(c)+8)
T= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l1)+8)=T
*_i64(a,uint32(l1))=Z
Fn11458(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
goto c
}
func Fn8675(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,aj,l,ak,L,al,N,O,am,P,an,s,t,u,v,ao int32
var n,w,o,ap,aq,ar,as,Q,at,au,c,d,R,S,x,av int32
var aw,T,e,y,ax,ay,az,aA,aB,U,aC,f,g,V,z,p int32
var aD,A,B,j,W,C,X,Y,Z,D,aE,aa,ab,ac,aF,h int32
var aG,aH,aI,aJ,k,aK,aL,ad,aM,b,aN,i,E,aO,F,aP int32
var ae,aQ,G,H,af,q,ag int32
var aR,ah,I,ai,J,r,aS int64
K=0
aj=m.G0
l=aj-16
m.G0=l
ak= *_i32(a,uint32(l0)+28)
if ak!=2{goto j
}
N=6
O=9
am=int32(*_u8(a,uint32(l0)+56))
if am!=7{goto k
}
P=l0- -64
an=int32(*_u8(a,uint32(l0)+72))
if an==7{goto l
}
s=P
t=O
u=N
v=2
g:Fn11503(m,t,v,0,u,s)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c:m.G0=l+16
return
l:n= *_i32(a,uint32(l0)+48)
w= *_i32(a,uint32(n)+24)
o= *_i32(a,uint32(P))
ap= *_i32(a,uint32(o)+24)
if w!=ap{goto m
}
if w==0{goto n
}
ar=Fn13257(m,w)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ar
Q= *_i32(a,uint32(n)+20)
if Q==0{goto c
}
at= *_i32(a,uint32(n)+8)
au= *_i32(a,uint32(n)+16)
c=0
d=au
R=Q
o:S=int32(*_u8(a,uint32(d)+8))
if S==0{q=c
goto f
}
x= *_i32(a,uint32(o)+20)
if uint32(x)<=uint32(c){q=c
goto f
}
av= *_i32(a,uint32(o)+16)
aw= *_i32(a,uint32(o)+8)
T=32-aw<<2&16
e=av+c*T
y=c
p:ax=int32(*_u8(a,uint32(e+8)))
if ax!=0{goto q
}
af=y+1
if x!=af{e=e+T
y=af
goto p
}
q=x
f:ag=R-1
if ag!=0{c=q
d=d+(32-at<<2&16)
R=ag
goto o
}
goto c
j:L=2
Fn11502(m,L,L)
a=m.M
al=m.ExcPending
if al==0{s=K
t=1
u=K
v=0
goto g
}
a:return
k:s=l0+48
t=O
u=N
v=1
goto g
m:Fn11511(m,1,8538284,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
n: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto c
q:switch S-4{case 0:goto r
default:case 2:goto s
}
U=Fn13655(m,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f=U
g=U
t:V= *_i32(a,uint32(l1))
z=int32(*_i8(a,uint32(g)+20))
if 57<z{goto d
}
p= *_i32(a,uint32(g)+16)
if z<=47{goto u
}
v:A=g+20
B=l+8
j=0
W=int32(*_u8(a,uint32(A)))
C=base.B2i32(W==45)
X=A+C
ah=int64(*_i8(a,uint32(X)))
if base.B2i32(1<uint32(p))&base.B2i32(ah==48)!=0{h=j
goto b
}
if 19<p-C{h=j
goto b
}
I=ah-48
*_i64(a,uint32(B))=I
if W==45{goto w
}
Y=1
x:if p!=Y{goto y
}
r=I
z:aF=int32(*_u8(a,uint32(A)))
if aF==45{goto A
}
if r<0{h=j
goto b
}
B:h=1
b:if h==0{goto d
}
aS= *_i64(a,uint32(l)+8)
aG=Fn13303(m,V,aS,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
k=aG
C:if f==0{b=k
goto e
}
aK=int32(*_u8(a,uint32(f)+4))
if aK&64!=0{b=k
goto e
}
aL= *_i32(a,uint32(f))
ad=aL-1
*_i32(a,uint32(f))=ad
if ad!=0{b=k
goto e
}
Fn11415(m,f)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b=k
e:aN=int32(*_u8(a,uint32(b)+9))
if aN==0{goto h
}
i= *_i32(a,uint32(b))
E= *_i32(a,uint32(i))
aO=int32(*_u8(a,uint32(b)+8))
if aO!=10{goto D
}
if E!=1{goto E
}
F= *_i32(a,uint32(i)+8)
aP= *_i32(a,uint32(i)+12)
ae= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=ae
*_i32(a,uint32(b)+4)=aP
*_i32(a,uint32(b))=F
if ae&65280==0{goto h
}
aQ= *_i32(a,uint32(F))
G=aQ
H=F
i: *_i32(a,uint32(H))=G+1
h:q=y+1
goto f
s:aB= *_i32(a,uint32(d))
f=0
g=aB
goto t
r:ay= *_i32(a,uint32(l1))
aR= *_i64(a,uint32(d))
az=Fn13303(m,ay,aR,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=az
goto e
d:aI=Fn13286(m,V,g,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
k=aI
goto C
u:if z!=45{goto d
}
aD=int32(*_u8(a,uint32(g)+21))
if uint32((aD-58)&255)<246{goto d
}
goto v
w:Y=2
goto x
y:Z=C^ -1+p
ai=I
D=X+1
F:aE=int32(*_u8(a,uint32(D)))
aa=aE-48
if 9<uint32(aa&255){h=j
goto b
}
J=ai*10+base.I64_extend_i32_u(aa)&255
*_i64(a,uint32(B))=J
ab=1
ac=Z-ab
if ac!=0{Z=ac
ai=J
D=D+ab
goto F
}
r=J
goto z
A:if r-1<0{h=j
goto b
}
*_i64(a,uint32(B))=0-r
goto B
D:G=E
H=i
goto i
E:G=E
H=i
goto i
}
func Fn9117(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var l,n,A,h,i,B,o,a,p,q,C,e,R,S,T,U int32
var V,W,c,f,r,s,g,D,j,t,E,F,G,X,u,H int32
var I,v,Y,J,K int32
var w,x,d,y,L,N,O int64
var k,P,z,Q float64
l=0
n=l0+20
A= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h=n+A
if A==l{a=n
goto b
}
i=n
h:B=int32(*(*uint8)(unsafe.Add(b,uint32(i))))
if base.B2i32(5<=uint32(B-9))&base.B2i32(B!=32)!=0{a=i
goto b
}
o=i+1
if uint32(o)<uint32(h){i=o
goto h
}
a=o
b:if uint32(h)<=uint32(a){e=h
goto c
}
p=h
i:q=p-1
C=int32(*(*uint8)(unsafe.Add(b,uint32(q))))
if base.B2i32(5<=uint32(C-9))&base.B2i32(C!=32)!=0{e=p
goto c
}
if uint32(a)<uint32(q){p=q
goto i
}
e=a
c:if e-a<2{c=a
goto a
}
switch l1-2{case 0:goto j
default:c=a
case 6:goto k
case 14:goto l
}
a:w=base.I64_extend_i32_s(l1)
x=base.I64_div_s(int64(9223372036854775807),w)
if uint32(e)<=uint32(c){goto m
}
f=c
d=0
k=float64(0)
r=l
s=l
d:g=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
D=g-48
if uint32(D&255)<10{j=D
goto e
}
if uint32((g-65)&255)<=25{goto n
}
if 25<uint32((g-97)&255){goto o
}
j=g-87
e:t=j&255
if t<l1{goto p
}
o:E=1
F=r+E
G=f+E
if uint32(G)<uint32(e){f=G
r=F
goto d
}
L=d
Q=k
I=F
v=s
q:if 0<I{goto r
}
s:if v!=0{goto t
}
J=4
u:if v!=0{goto v
}
N=L
w:K=J
O=N
x: *(*int32)(unsafe.Add(b,uint32(l2)+8))=K
*(*int64)(unsafe.Add(b,uint32(l2)))=O
return
j:V=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if V!=48{c=a
goto a
}
W=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if W|32!=98{c=a
goto a
}
c=a+2
goto a
k:T=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if T!=48{c=a
goto a
}
U=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if U|32!=111{c=a
goto a
}
c=a+2
goto a
l:R=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if R!=48{c=a
goto a
}
S=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if S|32!=120{c=a
goto a
}
c=a+2
goto a
m:K=4
O=0
goto x
p:if s!=0{goto y
}
if x<=d{goto z
}
A:y=d*w+base.I64_extend_i32_u(j)&255
z=k
u=0
B:H=f+1
if uint32(H)<uint32(e){f=H
d=y
k=z
s=u
goto d
}
L=y
Q=z
I=r
v=u
goto q
n:j=g-55
goto e
y:P=k
C:y=d
z=base.F64_add(base.F64_mul(P,base.F64_convert_i32_u(l1)),base.F64_convert_i32_u(t))
u=1
goto B
f:Fn13870(m,8,8739958,0)
b=m.M
X=m.ExcPending
if X!=0{goto g
}
P=base.F64_convert_i64_s(d)
goto C
z:if d!=x{goto f
}
if base.I32_wrap_i64(x*w)^-1<t{goto f
}
goto A
g:return
r:Fn13870(m,8192,9050226,0)
b=m.M
Y=m.ExcPending
if Y!=0{goto g
}
goto s
t:J=5
goto u
v:N=base.I64_reinterpret_f64(Q)
goto w
}
func Fn9286(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ay,b,s,az,y,aA,aB,aC,U,aD,V,W,aE,aF,t,u int32
var v,aG,z,aH,aI,aJ,X,aK,Y,aL,aM,A,o,Z,j,p int32
var h,c,aN,aO,w,B,aa,ab,ac,aP,ad,aQ,C,q,aR,D int32
var E,F,ae,af,ag,G,ah,H,ai,I,aS,d,aj,e,J,f int32
var ak,al,am,k,K,x,aT,l,an,aU,aV,ao,aW,ap,L,N int32
var O,P,aq,aX,Q,ar,R,i,r,aY,aZ,as,at,a0,a1,au int32
var n,g,av,S,aw,ax,a2,T,a3 int32
ay=m.G0
b=ay-32
m.G0=b
s= *_i32(a,uint32(l1))
az=int32(*_u8(a,uint32(l1)+8))
if az==6{t=l1
u=s
goto d
}
*_i32(a,uint32(b)+16)=s
y= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=y
aA= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=aA
if y&65280!=0{goto i
}
U=y
j:if U&255==6{goto k
}
V=b+16
W=Fn11532(m,V,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if W!=0{t=V
u=W
goto d
}
Fn11508(m,1,4,b+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
aw=b+16
ax=l2
l:Fn13803(m,aw)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
T=ax
m:if T==b{goto n
}
f:m.G0=b+32
return
d:v= *_i32(a,uint32(l2))
aG=int32(*_u8(a,uint32(l2)+8))
if aG==6{A=l2
o=v
goto e
}
*_i32(a,uint32(b))=v
z= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=z
aH= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=aH
if z&65280!=0{goto o
}
X=z
p:if X&255==6{goto q
}
Y=Fn11532(m,b,2)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if Y!=0{A=b
o=Y
goto e
}
Fn11508(m,2,4,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
S=b
r:if t!=b+16{T=S
goto m
}
aw=t
ax=S
goto l
i:aB= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aB+1
aC=int32(*_u8(a,uint32(b)+24))
U=aC
goto j
k:aD= *_i32(a,uint32(b)+16)
t=b+16
u=aD
goto d
b:return
e:Z=20
j=o+Z
p= *_i32(a,uint32(u)+16)
h=u+Z
c= *_i32(a,uint32(o)+16)
switch c{case 0:g=h
goto a
case 1:goto s
default:}
w=0
if uint32(p)<uint32(c){g=w
goto a
}
B=h+p
if base.B2i32(1023<uint32(p))&base.B2i32(9<=uint32(c))==0{goto t
}
I=0
aS=m.G0
d=aS-1024
m.G0=d
aj=c-1
if uint32(B-h)<=uint32(aj){goto u
}
e=c+1
J= -1024
v:f=d+J
*_i32(a,uint32(f+1052))=e
*_i32(a,uint32(f+1048))=e
*_i32(a,uint32(f+1044))=e
*_i32(a,uint32(f+1040))=e
*_i32(a,uint32(f+1036))=e
*_i32(a,uint32(f+1032))=e
*_i32(a,uint32(f+1028))=e
*_i32(a,uint32(f+1024))=e
ak=J+32
if ak!=0{J=ak
goto v
}
al=3
am=c&al
if uint32(al)<=uint32(aj){goto w
}
N=I
x:O=c-N
P=j+N
aq=am
y:aX=int32(*_u8(a,uint32(P)))
*_i32(a,uint32(d+aX<<2))=O
Q=1
ar=aq-Q
if ar!=0{O=O-Q
P=P+Q
aq=ar
goto y
}
z:R=B-c
if uint32(R)<uint32(h){goto A
}
i=h
B:r=0
C:aY=int32(*_u8(a,uint32(j+r)))
aZ=int32(*_u8(a,uint32(i+r)))
if aY!=aZ{goto D
}
as=r+1
if c!=as{r=as
goto C
}
n=i
c:m.G0=d+1024
g=n
a:if g!=0{goto E
}
av=2
F: *_i32(a,uint32(l0)+8)=av
S=A
goto r
o:aI= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aI+1
aJ=int32(*_u8(a,uint32(b)+8))
X=aJ
goto p
q:aK= *_i32(a,uint32(b))
A=b
o=aK
goto e
s:aN=int32(*_i8(a,uint32(j)))
aO=Fn37982(m,h,aN,p)
a=m.M
g=aO
goto a
t:if p-c<0{g=w
goto a
}
aa=c-2
ab=B-c
ac=1
aP=int32(*_i8(a,uint32(j)))
ad=c-ac
aQ=int32(*_u8(a,uint32(j+ad)))
C=h
G:q=Fn37982(m,C,aP,ab+ac-C)
a=m.M
if q==0{g=w
goto a
}
aR=int32(*_u8(a,uint32(q+ad)))
if aQ!=aR{goto g
}
D=0
if aa==D{H=D
goto h
}
E=o+21
F=q+1
ae=aa
H:af=int32(*_u8(a,uint32(E)))
ag=int32(*_u8(a,uint32(F)))
if af==ag{goto I
}
H=af-ag
h:if H!=0{goto g
}
g=q
goto a
J:g=w
goto a
g:ai=q+1
if uint32(ai)<=uint32(ab){C=ai
goto G
}
goto J
I:G=1
ah=ae-G
if ah!=0{E=E+G
F=F+G
ae=ah
goto H
}
H=D
goto h
u:n=I
goto c
w:k=c
K=I
K:x=j+K
aT=int32(*_u8(a,uint32(x)))
l=2
*_i32(a,uint32(d+aT<<(uint(l)%32)))=k
an=1
aU=int32(*_u8(a,uint32(x+an)))
*_i32(a,uint32(d+aU<<(uint(l)%32)))=k-an
aV=int32(*_u8(a,uint32(x+l)))
*_i32(a,uint32(d+aV<<(uint(l)%32)))=k-l
ao=3
aW=int32(*_u8(a,uint32(x+ao)))
*_i32(a,uint32(d+aW<<(uint(l)%32)))=k-ao
ap=4
L=K+ap
if c&-4!=L{k=k-ap
K=L
goto K
}
if am==0{goto z
}
N=L
goto x
A:n=0
goto c
L:n=at
goto c
D:if c==r{goto M
}
at=0
if i==R{n=at
goto c
}
a0=int32(*_u8(a,uint32(i+c)))
a1= *_i32(a,uint32(d+a0<<2))
au=i+a1
if uint32(au)<=uint32(R){i=au
goto B
}
goto L
M:n=i
goto c
E:av=3
goto F
n:Fn13803(m,T)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
goto f
goto f
}
func Fn9451(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,b,o,p,E,q,r,s,t,F,u,k,v,G,j,H int32
var I,l,J,K,d,L,N,w,O,n,P,c,e,Q,R,S int32
var g,T,U,h,V,x,y,z,A,W,X,Y,f,Z,B,aa int32
var ab,ac,i,ad,ae,C,af int32
_=ab
D=m.G0
b=D-16
m.G0=b
*_i64(a,uint32(b)+8)=0
o= *_i32(a,uint32(l0)+28)
if uint32(o-3)<=4294967293{goto f
}
if o==1{j=0
goto c
}
q=int32(*_u8(a,uint32(l0)+72))
if q==3{j=1
goto c
}
r=2
if q==r{goto g
}
s=l0- -64
t=Fn11523(m,s,2)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if t!=2{goto h
}
u=9
k=r
v=s
i:Fn11503(m,u,k,0,k,v)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
a:m.G0=b+16
return
c:H=Fn9450(m,l0+48,1,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
l= *_i32(a,uint32(b)+8)
if l!=0{goto j
}
k:d= *_i32(a,uint32(b)+8)
if H== -1{goto l
}
if j!=0{goto m
}
aa= *_i32(a,uint32(d)+16)
ab=Fn10962(m,d+20,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
i= *_i32(a,uint32(b)+8)
if i==0{goto a
}
ad=int32(*_u8(a,uint32(i)+4))
if ad&64!=0{goto a
}
ae= *_i32(a,uint32(i))
C=ae-1
*_i32(a,uint32(i))=C
if C!=0{goto a
}
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
h:j=base.B2i32(t!=0)
goto c
g:j=0
goto c
f:p=1
Fn11502(m,p,2)
a=m.M
E=m.ExcPending
if E==0{u=p
k=0
v=0
goto i
}
b:return
j:J= *_i32(a,uint32(l)+16)
K=0
*_u8(a,uint32(l+J)+20)=uint8(K)
goto k
l:if d==0{goto a
}
L=int32(*_u8(a,uint32(d)+4))
if L&64!=0{goto a
}
N= *_i32(a,uint32(d))
w=N-1
*_i32(a,uint32(d))=w
if w!=0{goto a
}
Fn11415(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto a
m:if d!=0{goto n
}
Y= *(*int32)(unsafe.Add(a,_consts[29]))
f=Y
d: *_i32(a,uint32(l1))=f
Z= *_i32(a,uint32(f)+4)
if Z&64!=0{goto o
}
B=262
p: *_i32(a,uint32(l1)+8)=B
goto a
n:n=0
P= *_i32(a,uint32(d)+16)
*_u8(a,uint32(d+P)+20)=uint8(n)
c= *_i32(a,uint32(b)+8)
if c==n{f=n
goto d
}
e= *_i32(a,uint32(c)+16)
Q= *_i32(a,uint32(b)+12)
if uint32(Q)<=uint32(e){goto q
}
R=int32(*_u8(a,uint32(c)+4))
if R&64!=0{goto e
}
S= *_i32(a,uint32(c))
if S!=1{goto e
}
g=Fn11467(m,c,1,e,24)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=e
U= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=U& -513
*_i32(a,uint32(b)+12)=e
f=g
goto d
q:f=c
goto d
e:h=Fn11462(m,(e+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(h)+16)=e
*_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
x= *_i32(a,uint32(c)+16)
if uint32(e)<uint32(x){goto r
}
y=x
s:z=y+1
if z!=0{goto t
}
u:W=int32(*_u8(a,uint32(c)+4))
if W&64==0{goto v
}
w: *_i32(a,uint32(b)+12)=e
f=h
goto d
r:y=e
goto s
t:A=20
base.MemoryCopy(m,h+A,c+A,z)
goto u
v:X= *_i32(a,uint32(c))
*_i32(a,uint32(c))=X-1
goto w
o:B=6
goto p
}
func Fn10012(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,aK,n,c,aL,S,T,j,v,U,w,aM,V,W,X,aN int32
var aO,aP,aQ,aR,aS,x,o,Y,y,aT,Z,z,k,aa,aU,aV int32
var aW,ab,aX,aY,aZ,ac,A,ad,a0,l,b,ae,af,B,a1,ag int32
var a2,h,C,D,a3,a4,ah,p,a5,ai,aj,E,F,a6,a7,a8 int32
var a9,q,G,H,ba,bb,ak,r,bc,al,am,I,J,bd,be,bf int32
var bg,bh,an,ao,bi,K,L,ap,bj,aq,ar,bk,as,bl,bm,bn int32
var bo,at,bp,au,f,s,t,bq,br,bs,av,e,aw,ax,ay,az int32
var bt,d,aA,aB,N,bu,O,bv,bw,aC,aD,aE,aF,aG,P,g int32
var bx,by,bz,aH,bA,bB,bC,aI,bD,bE,Q,R,aJ,bF,u,bG int32
var bH,bI,bJ,bK,bL,bM int32
_,_=bn,bK
i=0
aK=m.G0
n=aK-16
m.G0=n
c= *_i32(a,uint32(l1))
*_i32(a,uint32(n)+12)=i
aL=int32(*_u8(a,uint32(l2)+12))
if aL!=0{goto a
}
S= *_i32(a,uint32(c))
if S&16!=0{goto a
}
switch S&15-1{case 0,1:goto l
case 2:goto m
default:}
a:m.G0=n+16
return
m:at= *_i32(a,uint32(c)+12)
if at==0{goto a
}
bp= *_i32(a,uint32(at)+4)
if bp==0{goto a
}
au=1
f=Fn38024(m,au,16)
a=m.M
*_i32(a,uint32(f)+4)=au
*_i32(a,uint32(f))=3
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+16)=7684
*_i64(a,uint32(s))=0
*_i64(a,uint32(s)+8)=24
*_i32(a,uint32(f)+12)=s
t= *_i32(a,uint32(c)+12)
if t!=0{goto n
}
br= *_i32(a,4)
if br!=0{av=0
goto f
}
u=i
g:bG= *_i32(a,uint32(f)+12)
bH= *_i32(a,uint32(bG)+4)
if bH!=0{goto o
}
Fn10004(m,f)
a=m.M
bM=m.ExcPending
if bM!=0{goto c
}
goto a
l:T= *_i32(a,uint32(c)+12)
j= *_i32(a,uint32(T)+8)
v= *_i32(a,uint32(T))
if j!=0{goto p
}
aQ= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(l0)+12)
aS=base.I32_rem_u_s(int32(-1237862857),aR)
x=0
o=0
Y=aQ+aS<<2
q:y=0
aT= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(aT))
if Z==y{A=y
goto h
}
z=Z
r:k= *_i32(a,uint32(z))
aa= *_i32(a,uint32(k)+12)
if j==0{goto s
}
if aa==1{goto b
}
aV= *_i32(a,uint32(k)+8)
if x!=aV{goto b
}
aW=int32(*_u8(a,uint32(o)))
ab= *_i32(a,uint32(k)+4)
aX=int32(*_u8(a,uint32(ab)))
if aW!=aX{goto b
}
aY=Fn37983(m,o,ab,x)
a=m.M
if aY!=0{goto b
}
t:aZ= *_i32(a,uint32(k))
*_i32(a,uint32(n+12))=aZ
A=1
h:if A!=0{goto u
}
bk= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bk+1
as= *_i32(a,uint32(c)+12)
bl= *_i32(a,uint32(as)+8)
bm= *_i32(a,uint32(as))
bn=Fn9887(m,l0,bl,bm,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto c
}
goto a
p:if v==0{goto v
}
U=5381
w=j
w:aM=int32(*_i8(a,uint32(w)))
V=aM^U*33
W=w+1
if uint32(W)<uint32(j+v){U=V
w=W
goto w
}
X=V
x:aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(l0)+12)
aP=base.I32_rem_u_s(X,aO)
x=v
o=j
Y=aN+aP<<2
goto q
v:X=5381
goto x
y:A=y
goto h
b:ac= *_i32(a,uint32(z)+8)
if ac!=0{z=ac
goto r
}
goto y
s:if aa==0{goto b
}
aU= *_i32(a,uint32(k)+4)
if aU==o{goto t
}
goto b
u:ad=9581404
a0=0
l=Fn37997(m,ad)
a=m.M
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(a0)
ae=1
*_i32(a,uint32(b)+12)=ae
af=l+ae
*_i32(a,uint32(b)+4)=af
*_i32(a,uint32(b))=l
B=Fn38022(m,af)
a=m.M
*_i32(a,uint32(b)+8)=B
if l!=0{goto z
}
A:a1=0
*_u8(a,uint32(l+B))=uint8(a1)
ag= *_i32(a,uint32(c)+12)
a2= *_i32(a,uint32(ag)+8)
h= *_i32(a,uint32(ag))
C= *_i32(a,uint32(b)+4)
if C==0{goto d
}
D= *_i32(a,uint32(b))
if D==0{goto d
}
if uint32(C-1)<uint32(h+D){goto d
}
a3= *_i32(a,uint32(b)+8)
E=a3
F=D
i:if h!=0{goto B
}
C:a6= *_i32(a,uint32(b)+8)
a7= *_i32(a,uint32(b))
a8=0
*_u8(a,uint32(a6+a7+h))=uint8(a8)
a9= *_i32(a,uint32(b))
*_i32(a,uint32(b))=a9+h
q=1
G= *_i32(a,uint32(b)+4)
if G==0{goto e
}
H= *_i32(a,uint32(b))
if H==0{goto e
}
if uint32(G-1)<uint32(q+H){goto e
}
ba= *_i32(a,uint32(b)+8)
I=ba
J=H
j:base.MemoryCopy(m,I+J,int32(9582284),q)
bd= *_i32(a,uint32(b)+8)
be= *_i32(a,uint32(b))
bf=0
*_u8(a,uint32(bd+be+q))=uint8(bf)
bg= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bg+q
*_i32(a,uint32(l2))=17
bh= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(l2)+4)=bh
an= *_i32(a,uint32(b)+8)
ao= *_i32(a,uint32(l2)+8)
if ao!=0{goto D
}
E:bi=Fn37997(m,an)
a=m.M
K=bi+1
L=Fn38022(m,K)
a=m.M
if L==0{goto k
}
if K==0{goto k
}
base.MemoryCopy(m,L,an,K)
k:ap=1
*_u8(a,uint32(l2)+12)=uint8(ap)
*_i32(a,uint32(l2)+8)=L
bj= *_i32(a,uint32(b)+12)
aq=bj-ap
*_i32(a,uint32(b)+12)=aq
if aq==0{goto F
}
G:goto a
z:base.MemoryCopy(m,B,ad,l)
goto A
d:a4= *_i32(a,uint32(b)+8)
ah=h+1024
p=Fn38025(m,a4,C+ah)
a=m.M
*_i32(a,uint32(b)+8)=p
a5= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=a5+ah
ai= *_i32(a,uint32(b))
if ai!=0{E=p
F=ai
goto i
}
aj=0
*_u8(a,uint32(p))=uint8(aj)
E=p
F=aj
goto i
B:base.MemoryCopy(m,E+F,a2,h)
goto C
e:bb= *_i32(a,uint32(b)+8)
ak=1025
r=Fn38025(m,bb,G+ak)
a=m.M
*_i32(a,uint32(b)+8)=r
bc= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bc+ak
al= *_i32(a,uint32(b))
if al!=0{I=r
J=al
goto j
}
am=0
*_u8(a,uint32(r))=uint8(am)
I=r
J=am
goto j
D:Fn38023(m,ao)
a=m.M
goto E
F:ar= *_i32(a,uint32(b)+8)
if ar!=0{goto H
}
I:Fn38023(m,b)
a=m.M
goto G
H:Fn38023(m,ar)
a=m.M
goto I
c:return
f:e=av
aw=t
ax=i
ay=i
J:az=e+8
bt=int32(*_u8(a,uint32(az)))
if bt&16==0{goto K
}
Q=aw
R=ax
L:aJ=ay+1
bF= *_i32(a,uint32(Q)+4)
if uint32(aJ)<uint32(bF){e=e+24
aw=Q
ax=R
ay=aJ
goto J
}
u=R
goto g
M:bs= *_i32(a,uint32(t)+12)
av=bs
goto f
n:bq= *_i32(a,uint32(t)+4)
if bq!=0{goto M
}
u=i
goto g
K:d= *_i32(a,uint32(f)+12)
aA= *_i32(a,uint32(d)+4)
aB=aA+1
N= *_i32(a,uint32(d))
if uint32(aB)<=uint32(N){goto N
}
if N!=0{goto O
}
O=32
P: *_i32(a,uint32(d))=O
bv= *_i32(a,uint32(d)+12)
bw= *_i32(a,uint32(d)+8)
aC=Fn38025(m,bv,bw*O)
a=m.M
*_i32(a,uint32(d)+12)=aC
aD= *_i32(a,uint32(d)+4)
aE=aD
aF=aC
aG=aD+1
Q: *_i32(a,uint32(d)+4)=aG
P= *_i32(a,uint32(d)+8)
g=aF+P*aE
if P!=0{goto R
}
S:bx= *_i32(a,uint32(e))
by= *_i32(a,uint32(e+4))
bz= *_i32(a,uint32(az))
aH= *_i32(a,uint32(c)+8)
bA= *_i32(a,uint32(e+16))
bB= *_i32(a,uint32(e+20))
*_i32(a,uint32(g)+8)=bz&240
*_i32(a,uint32(g)+4)=by
*_i32(a,uint32(g))=bx
if aH!=0{goto T
}
aI=0
U: *_i32(a,uint32(g)+20)=bB
*_i32(a,uint32(g)+16)=bA
*_i32(a,uint32(g)+12)=aI
bD= *_i32(a,uint32(e+12))
bE= *_i32(a,uint32(c)+12)
Q=bE
R=bD
goto L
N:bu= *_i32(a,uint32(d)+12)
aE=aA
aF=bu
aG=aB
goto Q
O:O=int32(uint32(N*3)>>1)
goto P
R:base.MemoryFill(m,g,int32(0),P)
goto S
T:bC=Fn9955(m,aH)
a=m.M
aI=bC
goto U
o:bI= *_i32(a,uint32(u)+8)
bJ= *_i32(a,uint32(u))
bK=Fn9887(m,l0,bI,bJ,f)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
goto a
goto a
}
func Fn10510(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,ac,ad,n,b,ae,af,v,ag,o,c,w,x,p,y,ah int32
var z,e,j,q,ai,aj,r,A,ak,k,B,f,C,s,d,D int32
var E,F,G,h,g,al,H,t,I,i,J,am,an,K,ao,L int32
var N,l,O,P,Q,ap,aq,R,S,ar,as,T,at,U,V int32
var W,au,X,Y,av,u,Z,aw int64
var aa float64
ab= *_i32(a,uint32(l0)+28)
if ab!=0{goto e
}
ad= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(ad-32))
if n!=0{goto f
}
g:Fn13880(m,8521288,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return
e:Fn11501(m)
a=m.M
ac=m.ExcPending
if ac==0{return
}
a:return
h:af=int32(*_u8(a,uint32(n)+14))
if af==1{goto i
}
o=b+8
c= *_i32(a,uint32(b)+92)
w= *_i32(a,uint32(c))
if w==0{goto j
}
x=w
p=0
k:y=p<<2
ah= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(y+ah))
if z!=0{goto l
}
k=x
m:B=p+1
if uint32(B)<uint32(k){x=k
p=B
goto k
}
f=k
n:C=1
if uint32(f)<257{l=C
goto b
}
X= *_i64(a,uint32(c)+8)
aa=base.F64_convert_i64_u(X)
if base.F64_ge(aa,base.F64_mul(base.F64_convert_i32_u(f),float64(0.01)))!=0{l=C
goto b
}
s=f
o:d=int32(uint32(s)>>1)
if uint32(s)<514{goto p
}
if base.F64_gt(base.F64_mul(base.F64_convert_i32_u(d),float64(0.01)),aa)!=0{s=d
goto o
}
p:if f==d{l=1
goto b
}
D=4
E=0
if d==E{h=E
goto d
}
Y=base.I64_extend_i32_u(d)*base.I64_extend_i32_u(D)
F=base.I32_wrap_i64(Y)
if uint32(d|D)<65536{h=F
goto d
}
if base.I32_wrap_i64(int64(uint64(Y)>>32))!=0{goto q
}
G=F
r:h=G
d:g=Fn38022(m,h)
a=m.M
if g==0{goto c
}
al=int32(*_u8(a,uint32(g-4)))
if al&3==0{goto c
}
if h==0{goto c
}
base.MemoryFill(m,g,int32(0),h)
c:if g!=0{goto s
}
N=0
if o!=0{goto t
}
u:l=N
b:O=l
v:if O!=0{goto w
}
U= -1
x:if U!=0{goto y
}
V=3
z: *_i32(a,uint32(l1)+8)=V
return
f:b= *_i32(a,uint32(n))
if b!=0{goto h
}
goto g
i:v=0
Fn13876(m,v,9049254,v)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return
j:f=0
goto n
l:e=z
j=0
A:W= *_i64(a,uint32(e)+8)
if W== -1{goto B
}
*_i64(a,uint32(e)+16)=W
aj= *_i32(a,uint32(e)+24)
r=aj
A=e
C:if r!=0{e=r
j=A
goto A
}
ak= *_i32(a,uint32(c))
k=ak
goto m
B:q= *_i32(a,uint32(e)+24)
if j!=0{goto D
}
ai= *_i32(a,uint32(c)+16)
*_i32(a,uint32(ai+y))=q
E:Fn38023(m,e)
a=m.M
au= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+8)=au-1
r=q
A=j
goto C
D: *_i32(a,uint32(j)+24)=q
goto E
q:G= -1
goto r
s:H= *_i32(a,uint32(c)+16)
if X!=0{goto F
}
G:Fn38023(m,H)
a=m.M
*_i32(a,uint32(c))=d
*_i32(a,uint32(c)+16)=g
O=1
goto v
F:t=0
H:I= *_i32(a,uint32(H+t<<2))
if I!=0{goto I
}
J:L=t+1
if L!=f{t=L
goto H
}
goto G
I:i=I
K:J= *_i32(a,uint32(i)+24)
am= *_i32(a,uint32(i)+28)
an=base.I32_rem_u_s(am,d)
K=g+an<<2
ao= *_i32(a,uint32(K))
*_i32(a,uint32(i)+24)=ao
*_i32(a,uint32(K))=i
if J!=0{i=J
goto K
}
goto J
t: *_i32(a,uint32(o)+4)=N
*_i32(a,uint32(o))=14
goto u
w:P=0
av= *_i64(a,uint32(b)+48)
if av!=0{goto L
}
S=P
M:ar=int32(*_u8(a,uint32(b)+40))
if ar==1{goto N
}
O:at= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+24)=at
U=0|S
goto x
L:Q=P
u=0
P:ap=Fn37522(m,b,u,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
R=ap|Q
Z=u+1
aw= *_i64(a,uint32(b)+48)
if uint64(Z)<uint64(aw){Q=R
u=Z
goto P
}
S=R
goto M
N:as= *_i32(a,uint32(b)+36)
Fn37516(m,as)
a=m.M
T=0
*_u8(a,uint32(b)+40)=uint8(T)
*_i32(a,uint32(b)+36)=T
goto O
y:V=2
goto z
}
func Fn11283(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,P,c,b,t,Q,u,R,v,j,S,k,w,T,U,V int32
var x,W,l,y,X,Y,n,z,Z,A,o,B,aa,ab,p,C int32
var D,ac,g,ad,E,F,ae,af,ag,ah,ai,G,H,q,aj,e int32
var I,r,h,ak,al,J,s,am,an,d int32
var f,K,L,ao,ap,N,O,aq,ar int64
_,_=R,W
i=0
P=m.G0
c=P-32
m.G0=c
b= *_i32(a,uint32(l0)+4)
if b==i{d=i
goto a
}
t= *_i32(a,uint32(b))
if t== -1{d=i
goto a
}
Q=int32(*_u8(a,uint32(b)+4))
if Q!=0{goto h
}
u=0
i:f= *_i64(a,uint32(b)+8)
R=base.B2i32(f!= -1)
if f!= -1{goto j
}
v=0
k:j=Fn14035(m,t,l1,l2,v)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if j<=0{goto l
}
e=j
m:I= *_i32(a,uint32(l0)+116)
if I==0{d=e
goto a
}
r= *_i32(a,uint32(I)+20)
if r==0{d=e
goto a
}
h= *_i32(a,uint32(r))
if h==0{d=e
goto a
}
ak=int32(*_u8(a,uint32(h)+12))
if ak&1==0{d=e
goto a
}
al= *_i32(a,uint32(h)+16)
J=al+e
*_i32(a,uint32(h)+16)=J
s=0
am= *_i32(a,uint32(h)+20)
Fn11210(m,r,7,s,s,s,J,am)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
d=e
a:m.G0=c+32
return d
h:u=64
goto i
j:v=u
goto k
b:return 0
l:k=j
n:w= *(*int32)(unsafe.Add(a,_consts[21]))
if w!=6{g=w
goto c
}
T=int32(*_u8(a,uint32(b)+4))
if T!=1{goto o
}
U=0
*_u8(a,uint32(b)+5)=uint8(U)
V= *_i32(a,uint32(b))
*_i32(a,uint32(c)+28)=2
*_i32(a,uint32(c)+24)=V
x= -1
W=base.B2i32(f== -1)
if f== -1{l=x
goto d
}
K= *_i64(a,uint32(b)+8)
if 2147482<uint64(K){l=x
goto d
}
L=1000
ao= *_i64(a,uint32(b)+16)
ap=base.I64_div_s(ao,L)
l=base.I32_wrap_i64(K*L+ap)
d:y=Fn14047(m,c+24,1,l)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y=int32(*_i16(a,uint32(c)+30))
if 0<y{goto p
}
n=y
q:if n==0{goto r
}
if 0<n{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[21]))
if z!=27{g=z
goto c
}
s:Z= *_i32(a,uint32(b))
*_i32(a,uint32(c)+28)=2
*_i32(a,uint32(c)+24)=Z
A= -1
if f== -1{o=A
goto f
}
N= *_i64(a,uint32(b)+8)
if 2147482<uint64(N){o=A
goto f
}
O=1000
aq= *_i64(a,uint32(b)+16)
ar=base.I64_div_s(aq,O)
o=base.I32_wrap_i64(N*O+ar)
f:B=Fn14047(m,c+24,1,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab=int32(*_i16(a,uint32(c)+30))
if 0<B{goto t
}
p=B
u:if p==0{goto v
}
if 0<p{goto e
}
C= *(*int32)(unsafe.Add(a,_consts[21]))
if C==27{goto s
}
g=C
c:ad=int32(*_u8(a,uint32(l0)+101))
if ad&1!=0{d=k
goto a
}
E=0
F=Fn10949(m,g,E,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(c)+8)=F
*_i32(a,uint32(c)+4)=g
*_i32(a,uint32(c))=l2
Fn11193(m,l0,0,2,1,54,8619322,c)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
Fn11415(m,F)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
d=k
goto a
w:e=q
goto m
e:ah= *_i32(a,uint32(b))
ai=int32(*_u8(a,uint32(b)+4))
if ai!=0{goto x
}
G=0
y:if f!= -1{goto z
}
H=0
A:q=Fn14035(m,ah,l1,l2,H)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if q<=0{k=q
goto n
}
goto w
o:d=0
goto a
g:ac=1
*_u8(a,uint32(b)+5)=uint8(ac)
g=D
goto c
p:n=Y
goto q
r:D=6
goto g
t:p=ab
goto u
v:D=27
goto g
x:G=64
goto y
z:H=G
goto A
}
func Fn11928(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,x,y,z,A,B,f,g,C,D,E,F,h,G,H,i int32
var j,I,J,K,k,L,N,O,l,n,o,P,Q,p,q,r int32
var d,R,S,s,c,t,u,T,b,U,v,V,w,W int32
var X int64
_,_=y,Q
switch l1-1{case 0:e=int32(*_u8(a,uint32(l3)+26))
if e==1{x=1
*_u8(a,uint32(l0))=uint8(x)
y=28088596
z= *(*int32)(unsafe.Add(a,_consts[46]))
A= *_i32(a,uint32(z)+124)
B= *_i32(a,uint32(l3)+8)
f=4
g=A+B<<(uint(f)%32)
X= *_i64(a,uint32(g))
C= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l0)+16)=C
*_i64(a,uint32(l0)+8)=X
D= *(*int32)(unsafe.Add(a,_consts[46]))
E= *_i32(a,uint32(D)+124)
F= *_i32(a,uint32(l3)+8)
h=0
*_i32(a,uint32(E+F<<(uint(f)%32))+8)=h
*_i32(a,uint32(l3)+4)= -1
*_i32(a,uint32(l3)+24)=h
*_i64(a,uint32(l3)+8)= -1
return
}
G=512
*_u16(a,uint32(l3)+26)=uint16(G)
H= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l3)+8)= -1
*_i32(a,uint32(l3)+4)=H
i= *(*int32)(unsafe.Add(a,_consts[46]))
j= *_i32(a,uint32(i)+44)
*_i32(a,uint32(i)+44)=j+1
*_i32(a,uint32(l3)+12)=j
I=2
*_u8(a,uint32(l0))=uint8(I)
*_u8(a,uint32(l3)+25)=uint8(e)
*_i32(a,uint32(l3)+16)=6
J=51
*_u8(a,uint32(l3)+24)=uint8(J)
K= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l0)+8)=K
return
case 1:k=0
*_i32(a,uint32(l3)+16)=k
L=53
*_u8(a,uint32(l3)+24)=uint8(L)
N=int32(*_u8(a,uint32(l2)+26))
*_u8(a,uint32(l3)+25)=uint8(N)
O= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l3)+4)=O
l= *(*int32)(unsafe.Add(a,_consts[46]))
n= *_i32(a,uint32(l)+44)
*_i32(a,uint32(l)+44)=n+1
*_i32(a,uint32(l3)+12)=n
o=2
*_u8(a,uint32(l0))=uint8(o)
*_u8(a,uint32(l3)+27)=uint8(o)
P= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l0)+8)=P
*_i32(a,uint32(l2)+4)= -1
*_i32(a,uint32(l2)+24)=k
*_i64(a,uint32(l2)+8)= -1
return
default: *_i32(a,uint32(l2)+16)=l1
Q=28088596
p= *(*int32)(unsafe.Add(a,_consts[46]))
q= *_i32(a,uint32(p)+44)
r=1
*_i32(a,uint32(p)+44)=q+r
*_i32(a,uint32(l3)+12)=q
d=2
*_u8(a,uint32(l0))=uint8(d)
*_u8(a,uint32(l3)+27)=uint8(d)
R=56
*_u8(a,uint32(l3)+24)=uint8(R)
S= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l0)+8)=S
s= *(*int32)(unsafe.Add(a,_consts[46]))
c= *_i32(a,uint32(s)+44)
*_i32(a,uint32(s)+44)=c+r
*_i32(a,uint32(l3)+4)=c
t=l1<<(uint(d)%32)+12
if 32<=uint32(t){u= *(*int32)(unsafe.Add(a,_consts[46]))
T= *_i32(a,uint32(u)+44)
*_i32(a,uint32(u)+44)=T+int32(uint32(t)>>4)-1
}else{}
if l2!=l3{b=l3-24
for{U=int32(*_u8(a,uint32(b+20)))
switch U-54{case 0:w=b+8
W= *_i32(a,uint32(w))
if W!= -1{}else{*_i32(a,uint32(w))=c
}
case 1:v=b+8
V= *_i32(a,uint32(v))
if V!= -1{}else{*_i32(a,uint32(b))=c
*_i32(a,uint32(v))=c
}
default:}
if b-4!=l2{b=b-28
continue
}
break
break
}
}else{}
return
}
}
func Fn11956(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var z,c,A,B,C,D,i,E,F,G,j,k,H,l,I,J int32
var K,L,N,O,e,P,f,Q,n,d,o,R,p,S,q,T int32
var U,r,s,b,V,g,W,X,t,u,Y,v,w,Z,aa int32
var ab,x,ac,y,h,ad int64
_,_=J,N
z=m.G0
c=z-16
m.G0=c
if l2==0{goto b
}
A=int32(*_u8(a,uint32(l2)+8))
if A!=6{goto c
}
B= *_i32(a,uint32(l2))
C=int32(*_u8(a,uint32(B)+4))
if C&64!=0{goto c
}
Fn11823(m,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c:i= *_i32(a,uint32(l0)+216)
if i==0{goto d
}
E=int32(*_u8(a,uint32(l0)))
if E!=2{goto d
}
F= *(*int32)(unsafe.Add(a,_consts[47]))
G= *_i32(a,uint32(F+i))
j=G+12
f:k= *_i32(a,uint32(j))
*_i32(a,uint32(c))=l1
H= *_i32(a,uint32(l1)+4)
if H&64!=0{goto g
}
l=262
h: *_i32(a,uint32(c)+8)=l
I=int32(*_u8(a,uint32(l2)+8))
if I==4{goto i
}
L= *_i32(a,uint32(l2))
N=Fn13285(m,k,L,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:x=1
e= *_i32(a,uint32(l0)+180)
if e==0{h=x
goto e
}
P= *_i32(a,uint32(l0)+168)
f=P<<2&16
Q= *_i32(a,uint32(l0)+176)
n=32
d=Q+((n-f)*e+f)-n
o=e
j:R=int32(*_u8(a,uint32(d+8)))
if R!=0{goto k
}
l:q=o-1
if q!=0{d=d+(f| -32)
o=q
goto j
}
h=x
e: *_i32(a,uint32(c)+8)=11
r= *_i32(a,uint32(l0)+4)
if l2!=0{goto m
}
s=104
n:b=Fn11413(m,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+40)=r
g=64
*_i32(a,uint32(b)+32)=g
*_i64(a,uint32(b)+8)=1028
*_i64(a,uint32(b))=940597837825
*_i32(a,uint32(b)+16)=b+32
W= *_i32(a,uint32(r)+4)
*_i64(a,uint32(b)+72)=4
*_i64(a,uint32(b)+64)=h
*_i64(a,uint32(b)+52)=274877906944
*_i32(a,uint32(b)+20)=b+56
*_i32(a,uint32(b)+88)=l1
*_i32(a,uint32(b)+80)=g
*_i32(a,uint32(b)+24)=b+80
*_i32(a,uint32(b)+100)=0
X= *_i32(a,uint32(l1)+4)
if X&g!=0{goto o
}
t=262
p: *_i32(a,uint32(b)+96)=t
if W&64!=0{goto q
}
u=262
r: *_i32(a,uint32(b)+48)=u
if l2!=0{goto s
}
v=0
t: *_i32(a,uint32(b)+28)=v
*_i32(a,uint32(c))=b
w=Fn11626(m,l0,l1,c,1,0)
a=m.M
Z=m.ExcPending
if Z==0{aa= *_i32(a,uint32(w)+12)
*_i32(a,uint32(w)+12)=aa|64
m.G0=c+16
return
}
a:return
d:j=l0+352
goto f
g:l=6
goto h
i:ab= *_i64(a,uint32(l2))
J=Fn13300(m,k,ab,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
u:T= *_i32(a,uint32(p))
U= *_i32(a,uint32(T)+20)
ac= *_i64(a,uint32(U)+8)
y=32
h=(ac<<(uint(y)%64)+4294967296)>>(uint(y)%64)
goto e
k:p= *_i32(a,uint32(d))
S=int32(*_u8(a,uint32(p)+12))
if S&64!=0{goto u
}
goto l
m:s=128
goto n
o:t=6
goto p
q:u=6
goto r
s: *_i32(a,uint32(b)+104)=64
*_i32(a,uint32(b)+124)=0
Y= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+120)=Y
ad= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+112)=ad
v=b+104
goto t
}
func Fn12113(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,p,d,K,L,h,N,O,q,i,r,e,j,P,Q,k int32
var R,S,s,t,u,v,l,T,w,U,V,x,n,W,o,X int32
var Y,b,y,z,Z,aa,ab,ac,A,B,ad,ae,af,C,ag,g int32
var ah,D,f,ai,aj,E,ak,al,am,an,ao,ap,c,F,aq,G int32
var H,ar,as,at,I,au,av,aw,ax int32
var ay int64
_,_,_=ap,ar,av
J= *(*int32)(unsafe.Add(a,_consts[4]))
if J==0{goto f
}
g:return
f:p= *(*int32)(unsafe.Add(a,_consts[48]))
if p==0{goto b
}
d=p
h:K=int32(*_u8(a,uint32(d)+24))
if K==8{goto i
}
h= *_i32(a,uint32(d)+12)
if h!=0{goto j
}
k:q= *_i32(a,uint32(d)+32)
if q!=0{d=q
goto h
}
b:i=0
l:if i!=0{goto m
}
r= *(*int32)(unsafe.Add(a,_consts[48]))
if r==0{goto c
}
e=r
n:j= *_i32(a,uint32(e)+16)
P=int32(*_u8(a,uint32(e)+24))
if P==8{goto o
}
if j!=0{t=j
goto p
}
k= *_i32(a,uint32(e)+12)
if k!=0{goto q
}
r:s= *_i32(a,uint32(e)+32)
if s!=0{e=s
goto n
}
c:t=0
p:u=t
s:v=u
l=1245184
t:T= *_i32(a,uint32(l0)+44)
w=T+3
U=int32(*_u8(a,uint32(l0)))
if U!=1{goto u
}
x=w
v:n=x<<4
W= *(*int32)(unsafe.Add(a,_consts[49]))
o= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(W-o)<uint32(n){goto w
}
*(*int32)(unsafe.Add(a,_consts[50]))=o+n
b=o
y=l
x:z=0
*_i32(a,uint32(b)+28)=z
*_i32(a,uint32(b)+24)=y
*_i32(a,uint32(b)+16)=v
*_i32(a,uint32(b)+12)=l0
Z= *(*int32)(unsafe.Add(a,_consts[48]))
if Z==z{goto y
}
aa=Fn12041(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[48]))
A=aa
B=ac
z: *_i32(a,uint32(b)+32)=B
*_i32(a,uint32(b)+36)=A
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=0
ad= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b))=ad
ae= *_i32(a,uint32(l0)+60)
if ae!=0{goto A
}
B:C= *_i32(a,uint32(l0)+36)
if C!=0{f=C
goto d
}
ag= *_i32(a,uint32(l0)+56)
g=Fn11462(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+36)=g
D= *_i32(a,uint32(l0)+56)
if D==0{f=g
goto d
}
base.MemoryFill(m,g,int32(0),D)
f=g
d:if f&1!=0{goto C
}
E=f
D: *(*int32)(unsafe.Add(a,_consts[48]))=b
*_i32(a,uint32(b)+40)=E
ak= *(*int32)(unsafe.Add(a,_consts[51]))
if ak!= -1{goto E
}
F:am= *(*int32)(unsafe.Add(a,_consts[52]))
m.T0[am].(func(*base.Module,int32))(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=int32(*_u8(a,uint32(b)+26))
if ao&4!=0{goto G
}
*(*int32)(unsafe.Add(a,_consts[50]))=b
goto g
i:L= *_i32(a,uint32(d)+16)
i=L
goto l
j:N=int32(*_u8(a,uint32(h)))
if N!=1{goto b
}
O= *_i32(a,uint32(h)+12)
if O!=0{goto b
}
goto k
m:v=i
l=1245960
goto t
o:Q= *_i32(a,uint32(j)+16)
u=Q
goto s
q:R=int32(*_u8(a,uint32(k)))
if R!=1{goto c
}
S= *_i32(a,uint32(k)+12)
if S!=0{goto c
}
goto r
u:V= *_i32(a,uint32(l0)+60)
x=V+w
goto v
w:X=Fn12045(m,n)
a=m.M
Y=m.ExcPending
if Y==0{b=X
y=l|262144
goto x
}
a:return
y:A=28089216
B=0
goto z
A:Fn12042(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto B
C:ai= *(*int32)(unsafe.Add(a,_consts[47]))
aj= *_i32(a,uint32(ai+f))
E=aj
goto D
E:Fn13608(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto F
G:ap=28089384
c= *(*int32)(unsafe.Add(a,_consts[53]))
F= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[53]))=F
ay= *_i64(a,uint32(F))
*(*int64)(unsafe.Add(a,_consts[50]))=ay
aq= *_i32(a,uint32(c)+4)
G=aq-c
if G==16384{goto H
}
I= *(*int32)(unsafe.Add(a,_consts[54]))
if 31<uint32(I){goto e
}
au= *(*int32)(unsafe.Add(a,_consts[55]))
if G!=au{goto e
}
av=28090640
aw= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(c)+8)=aw
*(*int32)(unsafe.Add(a,_consts[54]))=I+1
*(*int32)(unsafe.Add(a,_consts[56]))=c
return
H:H= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(H)<=31{goto I
}
Fn11415(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return
I:ar=28090648
as= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(c)+8)=as
*(*int32)(unsafe.Add(a,_consts[57]))=H+1
*(*int32)(unsafe.Add(a,_consts[58]))=c
return
e:Fn11415(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
return
}
func Fn12157(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,E,h,F,c,b,g,G,l,H,I,n,J,K,o,L int32
var p,N,q,O,r,s,e,P,Q,t,R,u,v,S,w,T int32
var x,f,U,y,i,V,z,W,A,X,Y,B,Z,aa,ab,ac int32
var ad,j,ae,C,af,D,ag,ah,ai,d,aj int32
_=ab
k= *_i32(a,uint32(l1)+8)
E= *_i32(a,uint32(l1)+4)
h=l0+E
F=int32(*_u8(a,uint32(h)+8))
if F==6{goto e
}
*_i32(a,uint32(l0))=l1
aa= *_i32(a,uint32(l1)+12)
ab=Fn13677(m,l0+aa,h,k)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1)+4)
j=l0+ad
ae=int32(*_u8(a,uint32(j)+9))
if ae==0{goto c
}
C= *_i32(a,uint32(j))
af= *_i32(a,uint32(C))
D=af-1
*_i32(a,uint32(C))=D
if D!=0{goto c
}
ag= *_i32(a,uint32(j))
Fn13802(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:ai= *_i32(a,uint32(l0))
d=ai
b:return d+28
f:Fn13872(m,1,8734349,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:c= *_i32(a,uint32(k))
b= *_i32(a,uint32(h))
g= *_i32(a,uint32(b)+16)
if g==0{goto g
}
p= *_i32(a,uint32(b)+4)
N= *_i32(a,uint32(c)+4)
q=p&N&512
if p&64!=0{goto d
}
O= *_i32(a,uint32(b))
if O!=1{goto d
}
r= *_i32(a,uint32(c)+16)
if uint32(-25-r)<uint32(g){goto f
}
s=g+r
e=Fn11467(m,b,1,s,24)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e)+16)=s
Q= *_i32(a,uint32(e)+4)
t=Q& -513
*_i32(a,uint32(e)+4)=t
*_i64(a,uint32(e)+8)=0
R= *_i32(a,uint32(c)+16)
u=R+1
if u!=0{goto h
}
i: *_i32(a,uint32(e)+4)=t|q
S= *_i32(a,uint32(l1)+12)
w=l0+S
*_i32(a,uint32(w)+8)=262
*_i32(a,uint32(w))=e
d=l1
goto b
g:G= *_i32(a,uint32(l1)+12)
l=l0+G
*_i32(a,uint32(l))=c
H=int32(*_u8(a,uint32(c)+4))
if H&64!=0{goto j
}
I= *_i32(a,uint32(c))
*_i32(a,uint32(c))=I+1
n=262
k: *_i32(a,uint32(l)+8)=n
J=int32(*_u8(a,uint32(b)+4))
if J&64!=0{d=l1
goto b
}
K= *_i32(a,uint32(b))
o=K-1
*_i32(a,uint32(b))=o
if o!=0{d=l1
goto b
}
Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=l1
goto b
j:n=6
goto k
a:return 0
d:T= *_i32(a,uint32(c)+16)
x=T+g
f=Fn11462(m,(x+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(f)+16)=x
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
y=f+20
i= *_i32(a,uint32(b)+16)
if i!=0{goto l
}
m:V= *_i32(a,uint32(c)+16)
z=V+1
if z!=0{goto n
}
o: *_i32(a,uint32(f)+4)=q|22
W= *_i32(a,uint32(l1)+12)
A=l0+W
*_i32(a,uint32(A))=f
*_i32(a,uint32(A)+8)=262
X=int32(*_u8(a,uint32(b)+4))
if X&64!=0{d=l1
goto b
}
Y= *_i32(a,uint32(b))
B=Y-1
*_i32(a,uint32(b))=B
if B!=0{d=l1
goto b
}
Fn11415(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=l1
goto b
h:v=20
base.MemoryCopy(m,e+g+v,c+v,u)
goto i
l:base.MemoryCopy(m,y,b+20,i)
goto m
n:base.MemoryCopy(m,y+i,c+20,z)
goto o
}
func Fn12336(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,b,p,G,H,I,q,J,r,s,t,u,K,L,h,N int32
var v,O,w,P,Q,R,S,T,c,x,U,g,y,V,i,W int32
var X,j,Y,z,Z,A,aa,ab,ac,ad,k,ae,af,ag,ah,ai int32
var B,aj,l,ak,f,al,d,am,n,an,ao,o,C,ap,e,aq int32
var D,ar,as,at,au,E int32
var av int64
F=m.G0
b=F-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
p= *_i32(a,uint32(l1)+16)
G=int32(*_u8(a,uint32(l1)+25))
if G!=1{goto d
}
H=int32(*_u8(a,uint32(l1)+26))
switch H{case 0:goto j
case 1:goto e
default:}
d:t=b+12
u=Fn12088(m,t,p,1,l1,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if u!=0{c=u
x=t
goto f
}
L= *_i32(a,uint32(l1)+32)
h=l0+L
N=int32(*_u8(a,uint32(h)+9))
if N==0{goto g
}
v= *_i32(a,uint32(h))
O= *_i32(a,uint32(v))
w=O-1
*_i32(a,uint32(v))=w
if w!=0{goto g
}
P= *_i32(a,uint32(h))
Fn13802(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g:R=int32(*_u8(a,uint32(l1)+27))
if R&6!=0{goto k
}
l:T= *_i32(a,uint32(l0))
E=T
m:m.G0=b+16
return E
f:U= *_i32(a,uint32(l1)+32)
g=l0+U
y= *_i32(a,uint32(x))
V= *_i32(a,uint32(y)+28)
if V&33554431!=0{goto n
}
ac=int32(*_u8(a,uint32(c)+9))
if ac==0{f=c
goto h
}
ad=int32(*_u8(a,uint32(c)+8))
if ad==10{goto o
}
l=c
p:ak= *_i32(a,uint32(l))
*_i32(a,uint32(b)+8)=ak
f=l
h:av= *_i64(a,uint32(g))
al= *_i32(a,uint32(g)+8)
*_i32(a,uint32(f)+8)=al
*_i64(a,uint32(f))=av
d=f
b:am=int32(*_u8(a,uint32(l1)+27))
if am==0{goto i
}
n= *_i32(a,uint32(d))
an= *_i32(a,uint32(d)+4)
ao= *_i32(a,uint32(l1)+12)
o=l0+ao
C= *_i32(a,uint32(d)+8)
*_i32(a,uint32(o)+8)=C
*_i32(a,uint32(o)+4)=an
*_i32(a,uint32(o))=n
if C&65280==0{goto i
}
ap= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ap+1
i:e= *_i32(a,uint32(b)+8)
if e==0{goto c
}
aq= *_i32(a,uint32(e))
D=aq-1
*_i32(a,uint32(e))=D
if D==0{goto q
}
as= *_i32(a,uint32(e)+4)
if as&-1008!=0{goto c
}
Fn13207(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c:au= *_i32(a,uint32(l0))
E=au+56
goto m
e:J= *_i32(a,uint32(l0)+40)
r=J+p
s= *_i32(a,uint32(r+4))
if s==0{goto d
}
c=s
x=r+8
goto f
j:I= *_i32(a,uint32(l1)+8)
q=1
if uint32(q)<uint32(I&15-q){goto d
}
goto e
a:return 0
k:S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+S)+8)=0
goto l
n:i=Fn12308(m,y,c,g,b+8,1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l1)+32)
j=l0+X
Y=int32(*_u8(a,uint32(j)+9))
if Y==0{d=i
goto b
}
z= *_i32(a,uint32(j))
Z= *_i32(a,uint32(z))
A=Z-1
*_i32(a,uint32(z))=A
if A!=0{d=i
goto b
}
aa= *_i32(a,uint32(j))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=i
goto b
o:k= *_i32(a,uint32(c))
ae= *_i32(a,uint32(k)+24)
if ae!=0{goto r
}
B=k+8
aj=int32(*_u8(a,uint32(k)+17))
if aj==0{f=B
goto h
}
l=B
goto p
r:af= *_i32(a,uint32(l0)+12)
ag= *_i32(a,uint32(af)+4)
ah=Fn12092(m,c,g,2,int32(uint32(ag)>>31),b+8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=ah
goto b
q:Fn13802(m,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
goto c
}
func Fn12365(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,D,e,f,p,q,r,E,F,b,s,t,G,u int32
var h,v,H,I,i,J,K,g,L,N,O,P,Q,R,j,w int32
var S,T,c,k,U,V,W,X,Y,Z,d,aa,l,ab,ac,n int32
var x,ad,ae,af,ag,o,ah,y,ai,z,aj,ak,al,am int32
_=Y
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
m.G0=C-32
*_i32(a,uint32(l0))=l1
D= *_i32(a,uint32(l1)+4)
e=l0+D
f= *_i32(a,uint32(l1)+32)
p= *_i32(a,uint32(l1)+8)
q=int32(*_u8(a,uint32(l1)+53))
if q&6!=0{goto i
}
switch q-1{case 0:goto j
default:b=0
case 7:goto k
}
c:s=int32(*_u8(a,uint32(e)+8))
if s!=8{goto l
}
u=e
m:h= *_i32(a,uint32(u))
v= *_i32(a,uint32(p))
H= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l1)+44)
i=H+I
J= *_i32(a,uint32(h)+20)
K= *_i32(a,uint32(J)+36)
g=m.T0[K].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,v,2,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if g==0{goto n
}
N=int32(*_u8(a,uint32(g)+8))
switch N-10{case 0:goto o
default:c=g
case 5:goto p
}
q:k= *_i32(a,uint32(i)+8)
if k==0{goto f
}
U= *_i32(a,uint32(k)+28)
if U&33554431==0{goto f
}
Fn12358(m,k,c,b,l1,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=c
g:aa=int32(*_u8(a,uint32(l1)+27))
if aa==0{goto b
}
l= *_i32(a,uint32(d))
ab= *_i32(a,uint32(d)+4)
ac= *_i32(a,uint32(l1)+12)
n=l0+ac
x= *_i32(a,uint32(d)+8)
*_i32(a,uint32(n)+8)=x
*_i32(a,uint32(n)+4)=ab
*_i32(a,uint32(n))=l
if x&65280==0{goto b
}
ad= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ad+1
b:af=int32(*_u8(a,uint32(l1)+53))
if af&6==0{goto d
}
ag= *_i32(a,uint32(l1)+32)
o=l0+ag
ah=int32(*_u8(a,uint32(o)+9))
if ah==0{goto d
}
y= *_i32(a,uint32(o))
ai= *_i32(a,uint32(y))
z=ai-1
*_i32(a,uint32(y))=z
if z!=0{goto d
}
aj= *_i32(a,uint32(o))
Fn13802(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d:al= *_i32(a,uint32(l0))
am=m.G0
m.G0=am+32
return al+56
h:base.Wasm_trap_unreachable()
for{}
i:b=l0+f
goto c
k:r=l0+f
E=int32(*_u8(a,uint32(r)+8))
if E!=0{b=r
goto c
}
Fn12090(m,f,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=28089048
goto c
j:b=f
goto c
a:return 0
n:Fn12359(m,h,v,i,b,l1,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
o:j= *_i32(a,uint32(g))
w=j+8
S= *_i32(a,uint32(j)+24)
if S==0{c=w
goto q
}
Fn12339(m,j,b,l1,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=w
goto g
p:Q=int32(*_u8(a,uint32(l1)+27))
if Q==0{goto b
}
R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R)+8)=1
goto b
e:Fn12307(m,e,p,l1,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
r:Fn12084(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto e
l:switch s{case 0:goto r
default:goto e
case 10:}
t= *_i32(a,uint32(e))
G=int32(*_u8(a,uint32(t)+16))
if G!=8{goto e
}
u=t+8
goto m
f:W= *_i32(a,uint32(l1)+16)
X= *_i32(a,uint32(W<<2)+uint32(_consts[59]))
Y=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,c,c,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=c
goto g
}
func Fn12369(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,e,E,h,F,G,b,H,o,I,p,J,q,c,K,L int32
var N,f,O,P,r,Q,i,s,R,S,g,T,j,U,V,k int32
var t,W,d,X,u,Y,v,Z,w,aa,x,y,ab,ac,l,ad int32
var z,ae,A,af,ag,ah,n,ai,B,aj,C,ak,al,am int32
var an int64
D=m.G0
e=D-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
E= *_i32(a,uint32(l1)+8)
h=l0+E
F=int32(*_u8(a,uint32(h)+8))
if F==12{goto h
}
b=h
i:H= *_i32(a,uint32(l1)+4)
o=l0+H
I=int32(*_u8(a,uint32(o)+8))
if I!=12{goto j
}
q=int32(*_u8(a,uint32(b)+8))
c= *_i32(a,uint32(o))
K= *_i32(a,uint32(l1)+16)
if K==1{goto k
}
if q&255==10{goto d
}
f=Fn11437(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i64(a,uint32(f))=111669149697
an= *_i64(a,uint32(b))
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+24)=0
*_i32(a,uint32(f)+16)=P
*_i64(a,uint32(f)+8)=an
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=f
i=f
s=2
l: *_i32(a,uint32(i))=s
R=int32(*_u8(a,uint32(c)+9))
if R!=0{goto m
}
n: *_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=i
g=c
c:T=int32(*_u8(a,uint32(l1)+27))
if T==0{goto e
}
j= *_i32(a,uint32(g))
U= *_i32(a,uint32(g)+4)
V= *_i32(a,uint32(l1)+12)
k=l0+V
t= *_i32(a,uint32(g)+8)
*_i32(a,uint32(k)+8)=t
*_i32(a,uint32(k)+4)=U
*_i32(a,uint32(k))=j
if t&65280==0{goto e
}
W= *_i32(a,uint32(j))
*_i32(a,uint32(j))=W+1
e:d= *_i32(a,uint32(e)+12)
if d==0{goto b
}
X= *_i32(a,uint32(d))
u=X-1
*_i32(a,uint32(d))=u
if u==0{goto o
}
v= *_i32(a,uint32(d)+4)
if v==26{goto p
}
x=d
y=v
q:if y&-1008!=0{goto b
}
Fn13207(m,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:ac= *_i32(a,uint32(l1)+8)
l=l0+ac
ad=int32(*_u8(a,uint32(l)+9))
if ad==0{goto f
}
z= *_i32(a,uint32(l))
ae= *_i32(a,uint32(z))
A=ae-1
*_i32(a,uint32(z))=A
if A!=0{goto f
}
af= *_i32(a,uint32(l))
Fn13802(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f:ah= *_i32(a,uint32(l1)+4)
n=l0+ah
ai=int32(*_u8(a,uint32(n)+9))
if ai==0{goto g
}
B= *_i32(a,uint32(n))
aj= *_i32(a,uint32(B))
C=aj-1
*_i32(a,uint32(B))=C
if C!=0{goto g
}
ak= *_i32(a,uint32(n))
Fn13802(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g:am= *_i32(a,uint32(l0))
m.G0=e+16
return am+28
h:G= *_i32(a,uint32(h))
b=G
goto i
j:p=0
Fn13876(m,p,8521714,p)
a=m.M
J=m.ExcPending
if J==0{g=28089048
goto c
}
a:return 0
d:if b==c{g=c
goto c
}
r= *_i32(a,uint32(b))
Q= *_i32(a,uint32(r))
i=r
s=Q+1
goto l
k:if q&255==10{goto d
}
L=Fn12370(m,c,b,e+12,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=L
goto c
m:S= *_i32(a,uint32(c))
*_i32(a,uint32(e)+12)=S
goto n
o:Fn13802(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
p:Z=int32(*_u8(a,uint32(d)+17))
if Z&2==0{goto b
}
w= *_i32(a,uint32(d)+8)
aa= *_i32(a,uint32(w)+4)
x=w
y=aa
goto q
}
func Fn12437(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,J,c,t,u,v,K,d,e,L,N,i,O,w,j int32
var k,l,x,y,z,n,A,o,P,Q,R,g,h,p,S,B int32
var T,C,U,V,W,X,D,Y,Z,E,F,aa,ab,ac,ad,G int32
var ae,af,H,I,ag,ah,ai,aj,q int32
var ak,al,am,an int64
var ao,ap,aq,ar,r,s float64
_,_=Y,ae
f= *_i32(a,uint32(l1)+8)
b=l0+f
J= *_i32(a,uint32(l1)+4)
c=l0+J
t=int32(*_u8(a,uint32(c)+8))
if t!=4{goto j
}
u=int32(*_u8(a,uint32(b)+8))
if u!=4{goto k
}
al= *_i64(a,uint32(c))
am= *_i64(a,uint32(b))
if al!=am{goto c
}
g:G=int32(*_u8(a,uint32(l1)+27))
if G!=34{goto l
}
ae=27830836
af= *(*int32)(unsafe.Add(a,_consts[60]))
H=af-1
*(*int32)(unsafe.Add(a,_consts[60]))=H
I= *_i32(a,uint32(l1)+36)
if H==0{goto m
}
n:ag=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if ag!=1{q=I
goto d
}
ah=Fn12112(m,l0,I)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return ah
d:return q
c:D=int32(*_u8(a,uint32(l1)+27))
if D!=34{goto o
}
return l1+56
b:W=Fn12436(m,l0,l1,c,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
q=W
goto d
p:K=int32(*_u8(a,uint32(b)+8))
if K!=6{goto b
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto q
}
L=int32(*_i8(a,uint32(d)+20))
if L<=57{goto r
}
s:i= *_i32(a,uint32(d)+16)
O= *_i32(a,uint32(e)+16)
if i!=O{goto t
}
w=20
j=0
if i==j{o=j
goto h
}
k=d+w
l=e+w
x=i
u:y=int32(*_u8(a,uint32(k)))
z=int32(*_u8(a,uint32(l)))
if y==z{goto v
}
o=y-z
h:g=base.B2i32(o==0)
h=f
e:p=l0+h
S=int32(*_u8(a,uint32(p)+9))
if S==0{goto i
}
B= *_i32(a,uint32(p))
T= *_i32(a,uint32(B))
C=T-1
*_i32(a,uint32(B))=C
if C!=0{goto i
}
U= *_i32(a,uint32(p))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i:if g!=0{goto g
}
goto c
f:if base.F64_eq(s,r)!=0{goto g
}
goto c
w:v=int32(*_u8(a,uint32(b)+8))
if v!=5{goto x
}
aq= *_f64(a,uint32(c))
ar= *_f64(a,uint32(b))
r=aq
s=ar
goto f
j:switch t-5{case 0:goto w
case 1:goto p
default:goto b
}
k:if u!=5{goto b
}
ak= *_i64(a,uint32(c))
ao= *_f64(a,uint32(b))
r=base.F64_convert_i64_s(ak)
s=ao
goto f
x:if v!=4{goto b
}
ap= *_f64(a,uint32(c))
an= *_i64(a,uint32(b))
r=ap
s=base.F64_convert_i64_s(an)
goto f
q:g=1
h=f
goto e
y:P=Fn13716(m,d,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l1)+8)
g=P
h=R
goto e
r:N=int32(*_i8(a,uint32(e)+20))
if N<58{goto y
}
goto s
t:g=0
h=f
goto e
v:n=1
A=x-n
if A!=0{k=k+n
l=l+n
x=A
goto u
}
o=j
goto h
a:return 0
o:if D!=18{ad= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ad)+8)=2
return l1+28
}
Y=27830836
Z= *(*int32)(unsafe.Add(a,_consts[60]))
E=Z-1
*(*int32)(unsafe.Add(a,_consts[60]))=E
F= *_i32(a,uint32(l1)+36)
if E==0{goto z
}
A:aa=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if aa!=1{q=F
goto d
}
ab=Fn12112(m,l0,F)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return ab
z: *(*int32)(unsafe.Add(a,_consts[60]))=65536
m.Gophper.Yield(m)
a=m.M
goto A
B:aj= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aj)+8)=3
return l1+28
l:if G!=18{goto B
}
return l1+56
m: *(*int32)(unsafe.Add(a,_consts[60]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
}
func Fn12499(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,L,q,N,O,c,P,Q,R,S,r,T,U,b int32
var V,h,W,X,Y,Z,k,aa,d,f,ab,s,t,l,ac,ad int32
var u,v,ae,af,ag,ah,w,x,n,ai,y,z,i,A,aj,B int32
var C,D,E,F,o,ak,p,al,am,e,G,H,an,j,ao,g int32
var ap int32
I=m.G0
J=m.G4
if I-J<65536{goto d
}
K=m.G0
m.G0=K-32
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
q=Fn12035(m,0,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l1)+12)
c=l0+O
if q==0{goto e
}
Q=Fn11547(m,c,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto f
}
r= *_i32(a,uint32(c))
T= *_i32(a,uint32(r)+20)
U= *_i32(a,uint32(T)+64)
b=m.T0[U].(func(*base.Module,int32)int32)(m,r)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if b==0{goto g
}
t=int32(*_u8(a,uint32(b)))
if t==2{goto h
}
w=t
i:x= *_i32(a,uint32(c))
n= *_i32(a,uint32(l1)+16)
ai= *_i32(a,uint32(b)+44)
y=n+ai+3
if w&255==1{D=n
E=x
F=y
goto j
}
z=y
i=n
A=x
k:aj= *_i32(a,uint32(b)+60)
B= *_i32(a,uint32(b)+20)
if uint32(B)<uint32(i){goto l
}
C=i
m:D=i
E=A
F=aj+z-C
j:o=F<<4
ak= *(*int32)(unsafe.Add(a,_consts[49]))
p= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(ak-p)<uint32(o){goto n
}
*(*int32)(unsafe.Add(a,_consts[50]))=p+o
e=p
G=2097928
o: *_i32(a,uint32(e)+28)=D
*_i32(a,uint32(e)+24)=G
*_i32(a,uint32(e)+16)=E
*_i32(a,uint32(e)+12)=b
H= *_i32(a,uint32(c))
an= *_i32(a,uint32(H))
*_i32(a,uint32(H))=an+1
j=e
c:ao= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(j)+32)=ao
*_i32(a,uint32(l0)+4)=j
g=l1+28
b:ap=m.G0
m.G0=ap+32
return g
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e: *_i32(a,uint32(c)+8)=0
P= *_i32(a,uint32(l0))
g=P
goto b
f: *_i32(a,uint32(c)+8)=0
S= *_i32(a,uint32(l0))
g=S
goto b
g:h= *_i32(a,uint32(l1)+16)
if h!=0{goto p
}
W=int32(*_u8(a,uint32(l1)+52))
if W==60{X= *_i32(a,uint32(l0))
g=X+56
goto b
}
p:Y= *(*int32)(unsafe.Add(a,_consts[4]))
if Y!=0{goto q
}
k=h<<4+48
aa= *(*int32)(unsafe.Add(a,_consts[49]))
d= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(aa-d)<uint32(k){goto r
}
*(*int32)(unsafe.Add(a,_consts[50]))=d+k
*_i32(a,uint32(d)+12)=23690928
*_i32(a,uint32(d)+28)=h
s=0
*_i32(a,uint32(d)+24)=s
*_i32(a,uint32(d)+16)=s
j=d
goto c
q:Z= *_i32(a,uint32(l0))
g=Z
goto b
r:f=Fn12045(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(f)+28)=h
*_i32(a,uint32(f)+24)=262144
*_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+12)=23690928
j=f
goto c
h:l= *_i32(a,uint32(b)+36)
if l&1!=0{goto s
}
u=l
t:if u!=0{goto u
}
Fn12102(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(b)))
w=ah
goto i
s:ac= *(*int32)(unsafe.Add(a,_consts[47]))
ad= *_i32(a,uint32(ac+l))
u=ad
goto t
u:v= *_i32(a,uint32(l1)+16)
ae= *_i32(a,uint32(b)+44)
af= *_i32(a,uint32(c))
z=v+ae+3
i=v
A=af
goto k
l:C=B
goto m
n:al=Fn12045(m,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
e=al
G=2360072
goto o
}
func Fn12577(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,c,ar,K,as,s,at,d,g,L,e,t,k,au,u,v int32
var j,N,w,O,P,Q,x,av,R,S,T,aw,h,ax,ay,az int32
var aA,aB,b,y,aC,U,z,V,l,n,W,aD,aE,X,A,Y int32
var B,o,aF,aG,aH,Z,aI,aa,aJ,ab,ac,p,aK,ad,C,aL int32
var f,ae,af,ag,aM,D,ah,aN,q,aO,ai,aP,aQ,E,aR,aj int32
var aS,ak,aT,aU,aV,F,aW,al,aX,am,aY,aZ,a0 int32
var a1,an,G,ao,H,r,a2,ap,a3,a4,I,a5,i,a6,a7,a8 int64
var J,a9 int64
_=a3
aq=m.G0
c=aq-16
m.G0=c
*_i32(a,uint32(l0))=l1
ar= *_i32(a,uint32(l1)+8)
K=l0+ar
as= *_i32(a,uint32(l1)+4)
s=l0+as
at=int32(*_u8(a,uint32(s)+8))
if at==7{goto n
}
Fn12576(m,s,K,l1,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
o:aQ= *_i32(a,uint32(l1)+8)
E=l0+aQ
aR=int32(*_u8(a,uint32(E)+9))
if aR==0{goto g
}
aj= *_i32(a,uint32(E))
aS= *_i32(a,uint32(aj))
ak=aS-1
*_i32(a,uint32(aj))=ak
if ak!=0{goto g
}
aT= *_i32(a,uint32(E))
Fn13802(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
g:aV= *_i32(a,uint32(l1)+4)
F=l0+aV
aW=int32(*_u8(a,uint32(F)+9))
if aW==0{goto h
}
al= *_i32(a,uint32(F))
aX= *_i32(a,uint32(al))
am=aX-1
*_i32(a,uint32(al))=am
if am!=0{goto h
}
aY= *_i32(a,uint32(F))
Fn13802(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
h:a0= *_i32(a,uint32(l0))
m.G0=c+16
return a0+28
b:ae= *_i32(a,uint32(f)+8)
if ae&65280==0{q=f
goto i
}
if ae&255==10{goto p
}
D=f
q:ah= *_i32(a,uint32(D))
aN= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=aN+1
q=D
i:a9= *_i64(a,uint32(q))
aO= *_i32(a,uint32(l1)+12)
ai=l0+aO
aP= *_i32(a,uint32(q)+8)
*_i32(a,uint32(ai)+8)=aP
*_i64(a,uint32(ai))=a9
goto o
e:i= *_i64(a,uint32(c)+8)
aG=int32(*_u8(a,uint32(d)+8))
if aG&4!=0{goto r
}
aa= *_i32(a,uint32(d)+16)
aJ= *_i32(a,uint32(d)+12)
ab= *_i32(a,uint32(aa+(aJ|base.I32_wrap_i64(i))<<2))
if ab!= -1{goto s
}
t:C=0
u:if C!=0{f=C
goto b
}
a8= *_i64(a,uint32(c)+8)
J=a8
j:Fn12073(m,J)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
f=28089048
goto b
k:f=28089048
goto b
c:ap= *_i64(a,uint32(b)+8)
if ap==0{goto v
}
I=ap
w:y= *_i32(a,uint32(d)+16)
aC= *_i32(a,uint32(d)+12)
U= *_i32(a,uint32(y+(aC|base.I32_wrap_i64(I))<<2))
if U== -1{goto x
}
z=U+y
V= *_i32(a,uint32(z)+24)
if V==b{B=z
goto l
}
l=z
n=V
y:a5= *_i64(a,uint32(l)+16)
if a5!=I{goto f
}
if n==0{goto f
}
W= *_i32(a,uint32(n)+16)
aD= *_i32(a,uint32(b)+16)
if W!=aD{goto f
}
aE=Fn37983(m,n+20,b+20,W)
a=m.M
if aE==0{B=l
goto l
}
f:X= *_i32(a,uint32(l)+12)
if X== -1{goto z
}
A=X+y
Y= *_i32(a,uint32(A)+24)
if Y!=b{l=A
n=Y
goto y
}
B=A
l:o=B
m:if o!=0{f=o
goto b
}
Fn12075(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto k
n:d= *_i32(a,uint32(s))
g=K
A:L=int32(*_u8(a,uint32(g)+8))
if L!=4{goto B
}
a1= *_i64(a,uint32(g))
*_i64(a,uint32(c)+8)=a1
goto e
C:ay=Fn12082(m,d,g,c,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
switch ay-4{case 0:goto D
default:goto k
case 2:goto E
}
F:goto C
G:ax= *_i32(a,uint32(g))
g=ax+8
goto A
H:e= *_i32(a,uint32(g))
t=int32(*_i8(a,uint32(e)+20))
if 57<t{b=e
goto c
}
k= *_i32(a,uint32(e)+16)
if t<=47{goto I
}
J:u=e+20
v=c+8
j=0
N=int32(*_u8(a,uint32(u)))
w=base.B2i32(N==45)
O=u+w
an=int64(*_i8(a,uint32(O)))
if base.B2i32(1<uint32(k))&base.B2i32(an==48)!=0{h=j
goto d
}
if 19<k-w{h=j
goto d
}
G=an-48
*_i64(a,uint32(v))=G
if N==45{goto K
}
P=1
L:if k!=P{goto M
}
r=G
N:aw=int32(*_u8(a,uint32(u)))
if aw==45{goto O
}
if r<0{h=j
goto d
}
P:h=1
d:if h!=0{goto e
}
b=e
goto c
B:switch L-6{case 0:goto H
default:goto F
case 4:goto G
}
I:if t!=45{b=e
goto c
}
au=int32(*_u8(a,uint32(e)+21))
if uint32((au-58)&255)<246{b=e
goto c
}
goto J
K:P=2
goto L
M:Q=w^ -1+k
ao=G
x=O+1
Q:av=int32(*_u8(a,uint32(x)))
R=av-48
if 9<uint32(R&255){h=j
goto d
}
H=ao*10+base.I64_extend_i32_u(R)&255
*_i64(a,uint32(v))=H
S=1
T=Q-S
if T!=0{Q=T
ao=H
x=x+S
goto Q
}
r=H
goto N
O:if r-1<0{h=j
goto d
}
*_i64(a,uint32(v))=0-r
goto P
D:a2= *_i64(a,uint32(c))
*_i64(a,uint32(c)+8)=a2
goto e
E:aA= *_i32(a,uint32(c))
b=aA
goto c
a:return 0
v:a3=Fn13772(m,b)
a=m.M
a4= *_i64(a,uint32(b)+8)
I=a4
goto w
x:o=0
goto m
z:o=0
goto m
r:a6=int64(*_u32(a,uint32(d)+20))
if uint64(a6)<=uint64(i){J=i
goto j
}
aH= *_i32(a,uint32(d)+16)
Z=aH+base.I32_wrap_i64(i)<<4
aI=int32(*_u8(a,uint32(Z)+8))
if aI==0{J=i
goto j
}
f=Z
goto b
s:ac=ab
R:p=ac+aa
a7= *_i64(a,uint32(p)+16)
if a7!=i{goto S
}
aK= *_i32(a,uint32(p)+24)
if aK==0{C=p
goto u
}
S:ad= *_i32(a,uint32(p)+12)
if ad!= -1{ac=ad
goto R
}
goto t
p:af= *_i32(a,uint32(f))
ag=af+8
aM=int32(*_u8(a,uint32(af)+17))
if aM==0{q=ag
goto i
}
D=ag
goto q
}
func Fn12586(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,G,f,H,I,J,K,o,L,g,N,O,h,P int32
var Q,c,p,q,R,S,T,b,U,V,W,r,X,Y,s,t int32
var u,Z,i,v,aa,e,ab,w,ac,ad,d,x,ae,af,j,k int32
var ag,y,ah,ai,l,aj,z,ak,A,al,am,an,n,ao,B,ap int32
var C,aq,ar,as,at int32
var au,av int64
D=m.G0
E=m.G4
if D-E<65536{goto h
}
F=m.G0
m.G0=F-32
*_i32(a,uint32(l0))=l1
G= *_i32(a,uint32(l1)+4)
f=l0+G
H=int32(*_u8(a,uint32(f)+8))
if H!=8{goto i
}
o= *_i32(a,uint32(f))
L= *_i32(a,uint32(l1)+8)
g=l0+L
N=int32(*_u8(a,uint32(g)+8))
if N==6{goto j
}
h=Fn13649(m,g)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if h!=0{c=h
p=h
goto d
}
Q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Q)+8)=0
a:ai= *_i32(a,uint32(l1)+8)
l=l0+ai
aj=int32(*_u8(a,uint32(l)+9))
if aj==0{goto e
}
z= *_i32(a,uint32(l))
ak= *_i32(a,uint32(z))
A=ak-1
*_i32(a,uint32(z))=A
if A!=0{goto e
}
al= *_i32(a,uint32(l))
Fn13802(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
e:an= *_i32(a,uint32(l1)+4)
n=l0+an
ao=int32(*_u8(a,uint32(n)+9))
if ao==0{goto f
}
B= *_i32(a,uint32(n))
ap= *_i32(a,uint32(B))
C=ap-1
*_i32(a,uint32(B))=C
if C!=0{goto f
}
aq= *_i32(a,uint32(n))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
f:as= *_i32(a,uint32(l0))
at=m.G0
m.G0=at+32
return as+28
h:base.Wasm_trap_unreachable()
for{}
i:I= *_i32(a,uint32(l1)+8)
Fn11496(m,f,l0+I)
a=m.M
J=m.ExcPending
if J==0{K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=1
goto a
}
b:return 0
d:q=0
R= *_i32(a,uint32(l1)+12)
S= *_i32(a,uint32(o)+20)
T= *_i32(a,uint32(S)+20)
b=m.T0[T].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,o,p,q,q,l0+R)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if c==0{goto c
}
V=int32(*_u8(a,uint32(c)+4))
if V&64!=0{goto c
}
W= *_i32(a,uint32(c))
r=W-1
*_i32(a,uint32(c))=r
if r!=0{goto c
}
Fn11415(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c:Y= *_i32(a,uint32(l1)+12)
if l0+Y!=b{goto k
}
ad=int32(*_u8(a,uint32(b)+8))
if ad!=10{goto a
}
d= *_i32(a,uint32(b))
x= *_i32(a,uint32(d))
if x==1{goto l
}
*_i32(a,uint32(d))=x-1
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
ag= *_i32(a,uint32(j)+12)
y= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+8)=y
*_i32(a,uint32(b)+4)=ag
*_i32(a,uint32(b))=k
if y&65280==0{goto a
}
ah= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ah+1
goto a
j:O= *_i32(a,uint32(g))
c=0
p=O
goto d
k:s= *_i32(a,uint32(b)+8)
if s&65280==0{e=b
goto g
}
if s&255==10{goto m
}
i=b
n:v= *_i32(a,uint32(i))
aa= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aa+1
e=i
g:au= *_i64(a,uint32(e))
ab= *_i32(a,uint32(l1)+12)
w=l0+ab
ac= *_i32(a,uint32(e)+8)
*_i32(a,uint32(w)+8)=ac
*_i64(a,uint32(w))=au
goto a
m:t= *_i32(a,uint32(b))
u=t+8
Z=int32(*_u8(a,uint32(t)+17))
if Z==0{e=u
goto g
}
i=u
goto n
l:av= *_i64(a,uint32(d)+8)
ae= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=ae
*_i64(a,uint32(b))=av
Fn11458(m,d)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
goto a
}
func Fn12592(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,L,e,g,o,p,q,r,s,t,N,O,P,Q int32
var u,v,R,h,S,T,i,U,V,c,w,x,W,X,Y,b int32
var Z,aa,ab,y,ac,ad,z,A,B,ae,j,C,af,f,ag,D int32
var ah,ai,d,E,aj,ak,k,l,al,F,am,an,n,ao,G,ap int32
var H,aq,ar,as,at int32
var au,av int64
I=m.G0
J=m.G4
if I-J<65536{goto h
}
K=m.G0
m.G0=K-32
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
e=l0+L
g=int32(*_u8(a,uint32(e)+8))
if g==8{u=e
goto d
}
if g==10{goto i
}
s=g
t=e
j:if s==0{goto k
}
l:O= *_i32(a,uint32(l1)+8)
Fn11496(m,t,l0+O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Q)+8)=1
a:an= *_i32(a,uint32(l1)+8)
n=l0+an
ao=int32(*_u8(a,uint32(n)+9))
if ao==0{goto e
}
G= *_i32(a,uint32(n))
ap= *_i32(a,uint32(G))
H=ap-1
*_i32(a,uint32(G))=H
if H!=0{goto e
}
aq= *_i32(a,uint32(n))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
e:as= *_i32(a,uint32(l0))
at=m.G0
m.G0=at+32
return as+28
h:base.Wasm_trap_unreachable()
for{}
d:v= *_i32(a,uint32(u))
R= *_i32(a,uint32(l1)+8)
h=l0+R
S=int32(*_u8(a,uint32(h)+8))
if S==6{goto m
}
i=Fn13649(m,h)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if i!=0{c=i
w=i
goto f
}
V= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+V)+8)=0
goto a
i:o= *_i32(a,uint32(e))
p=8
q=o+p
r=int32(*_u8(a,uint32(o)+16))
if r==p{u=q
goto d
}
s=r
t=q
goto j
k:Fn12084(m,l0)
a=m.M
N=m.ExcPending
if N==0{goto l
}
b:return 0
f:x=0
W= *_i32(a,uint32(l1)+12)
X= *_i32(a,uint32(v)+20)
Y= *_i32(a,uint32(X)+20)
b=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,v,w,x,x,l0+W)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if c==0{goto c
}
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{goto c
}
ab= *_i32(a,uint32(c))
y=ab-1
*_i32(a,uint32(c))=y
if y!=0{goto c
}
Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
c:ad= *_i32(a,uint32(l1)+12)
if l0+ad!=b{goto n
}
ai=int32(*_u8(a,uint32(b)+8))
if ai!=10{goto a
}
d= *_i32(a,uint32(b))
E= *_i32(a,uint32(d))
if E==1{goto o
}
*_i32(a,uint32(d))=E-1
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+8)
al= *_i32(a,uint32(k)+12)
F= *_i32(a,uint32(k)+16)
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=al
*_i32(a,uint32(b))=l
if F&65280==0{goto a
}
am= *_i32(a,uint32(l))
*_i32(a,uint32(l))=am+1
goto a
m:T= *_i32(a,uint32(h))
c=0
w=T
goto f
n:z= *_i32(a,uint32(b)+8)
if z&65280==0{f=b
goto g
}
if z&255==10{goto p
}
j=b
q:C= *_i32(a,uint32(j))
af= *_i32(a,uint32(C))
*_i32(a,uint32(C))=af+1
f=j
g:au= *_i64(a,uint32(f))
ag= *_i32(a,uint32(l1)+12)
D=l0+ag
ah= *_i32(a,uint32(f)+8)
*_i32(a,uint32(D)+8)=ah
*_i64(a,uint32(D))=au
goto a
p:A= *_i32(a,uint32(b))
B=A+8
ae=int32(*_u8(a,uint32(A)+17))
if ae==0{f=B
goto g
}
j=B
goto q
o:av= *_i64(a,uint32(d)+8)
aj= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=aj
*_i64(a,uint32(b))=av
Fn11458(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
goto a
}
func Fn12763(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,d,N,g,k,s,t,u,v,w,x,O,P,Q int32
var y,R,S,T,z,f,h,U,V,A,W,X,l,Y,Z,aa int32
var b,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,B,al,n,am,an int32
var C,ao,c,ap,o,aq,D,p,i,ar,E,as,at,F,G,H int32
var q,au,r,av,aw,e,I,ax,j int32
J=m.G0
K=m.G4
if J-K<65536{goto g
}
L=m.G0
d=L-16
m.G0=d
*_i32(a,uint32(l0))=l1
N= *_i32(a,uint32(l1)+4)
g=l0+N
k=int32(*_u8(a,uint32(g)+8))
if k==8{z=g
goto d
}
if k==10{goto h
}
w=g
x=k
i:if x!=0{y=w
goto e
}
Fn12084(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[4]))
if P==0{y=28089048
goto e
}
Q= *_i32(a,uint32(l0))
j=Q
b:m.G0=d+16
return j
g:base.Wasm_trap_unreachable()
for{}
d:f= *_i32(a,uint32(z))
*_i32(a,uint32(d)+12)=f
h= *_i32(a,uint32(f)+16)
U= *_i32(a,uint32(l0)+40)
V= *_i32(a,uint32(l1)+12)
A=U+V
W= *_i32(a,uint32(A))
if h==W{goto j
}
l= *_i32(a,uint32(l1)+8)
Y= *_i32(a,uint32(l))
Z= *_i32(a,uint32(f)+20)
aa= *_i32(a,uint32(Z)+60)
b=m.T0[aa].(func(*base.Module,int32,int32,int32)int32)(m,d+12,Y,l+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if b==0{goto k
}
ah=int32(*_u8(a,uint32(b)+6))
if ah&12!=0{goto f
}
ai= *_i32(a,uint32(d)+12)
if ai!=f{goto f
}
aj= *_i32(a,uint32(l0)+40)
ak= *_i32(a,uint32(l1)+12)
B=aj+ak
*_i32(a,uint32(B)+4)=b
*_i32(a,uint32(B))=h
f:al=int32(*_u8(a,uint32(b)))
if al!=2{c=b
goto c
}
n= *_i32(a,uint32(b)+36)
if n&1!=0{goto l
}
C=n
m:if C!=0{c=b
goto c
}
Fn12102(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=b
c:ap=int32(*_u8(a,uint32(c)+4))
if ap&16!=0{goto n
}
o= *_i32(a,uint32(d)+12)
aq= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aq+1
D=o
p=2097928
o:i= *_i32(a,uint32(l1)+16)
ar= *_i32(a,uint32(c)+44)
E=i+ar+3
as=int32(*_u8(a,uint32(c)))
if as!=1{goto p
}
H=E
q:q=H<<4
au= *(*int32)(unsafe.Add(a,_consts[49]))
r= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(au-r)<uint32(q){goto r
}
*(*int32)(unsafe.Add(a,_consts[50]))=r+q
e=r
I=p
s: *_i32(a,uint32(e)+28)=i
*_i32(a,uint32(e)+24)=I
*_i32(a,uint32(e)+16)=D
*_i32(a,uint32(e)+12)=c
ax= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(e)+32)=ax
j=l1+28
goto b
h:s= *_i32(a,uint32(g))
t=8
u=s+t
v=int32(*_u8(a,uint32(s)+16))
if v==t{z=u
goto d
}
w=u
x=v
goto i
e:R= *_i32(a,uint32(l1)+8)
Fn12754(m,y,R)
a=m.M
S=m.ExcPending
if S==0{T= *_i32(a,uint32(l0))
j=T
goto b
}
a:return 0
j:X= *_i32(a,uint32(A+4))
c=X
goto c
k:ac= *(*int32)(unsafe.Add(a,_consts[4]))
if ac==0{goto t
}
u:ag= *_i32(a,uint32(l0))
j=ag
goto b
t:ad= *_i32(a,uint32(f)+16)
ae= *_i32(a,uint32(l))
Fn12076(m,ad,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto u
l:am= *(*int32)(unsafe.Add(a,_consts[47]))
an= *_i32(a,uint32(am+n))
C=an
goto m
n: *_i32(a,uint32(d)+12)=h
D=h
p=0
goto o
p:at= *_i32(a,uint32(c)+60)
F= *_i32(a,uint32(c)+20)
if uint32(F)<uint32(i){goto v
}
G=i
w:H=at+E-G
goto q
v:G=F
goto w
r:av=Fn12045(m,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e=av
I=p|262144
goto s
}
func Fn12819(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ap,F,G,i,aq,b,ar,as,H,v,I,J,f,at,au,av int32
var aw,ax,ay,j,az,aA,K,aB,L,N,aC,O,aD,c,aE,k int32
var aF,P,aG,w,x,Q,R,S,l,T,n,U,V,o,aH,aI int32
var W,aJ,X,Y,aK,Z,aL,d,aM,p,aN,aa,aO,y,z,ab int32
var ac,ad,q,ae,r,af,A,g,aP,aQ,aR,ag,h,B,aS,aT int32
var C,aU,aV,ah,ai,e,aW,s,aX,aj,aY,D,E,ak,al,am int32
var t,an,u,ao,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
ap= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(ap)+28)
G=F-12
i= *_i32(a,uint32(G))
aq= *_i32(a,uint32(l1)+4)
b=l0+aq
ar=int32(*_u8(a,uint32(b)+8))
if int32(uint32(i)>>(uint(ar)%32))&1!=0{goto l
}
*_i32(a,uint32(l0))=l1
if i&29360128==0{goto c
}
as=int32(*_u8(a,uint32(b)+8))
if as!=8{goto c
}
H=F-16
if i&4194304!=0{goto m
}
o= *_i32(a,uint32(H))
aH=int32(*_u8(a,uint32(o)+4))
if aH&32!=0{goto n
}
Z=Fn12035(m,o,388)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if Z==0{goto c
}
d=Z
j:aM= *_i32(a,uint32(b))
p= *_i32(a,uint32(aM)+16)
if p==d{goto a
}
aN=int32(*_u8(a,uint32(d)+16))
if aN&1!=0{goto o
}
ad=p
p:q= *_i32(a,uint32(ad)+8)
ae=base.B2i32(q==d)
if q==d{r=ae
goto d
}
if q!=0{ad=q
goto p
}
r=ae
d:af=r
q:if af!=0{goto a
}
c:A= *_i32(a,uint32(G))
if A&4096!=0{goto r
}
s:if A&32768==0{goto e
}
aR=int32(*_u8(a,uint32(b)+8))
if aR!=8{goto e
}
ag= *(*int32)(unsafe.Add(a,_consts[48]))
if ag==0{goto f
}
h=ag
t:B= *_i32(a,uint32(h)+16)
aS=int32(*_u8(a,uint32(h)+24))
if aS==8{goto u
}
if B!=0{ai=B
goto v
}
C= *_i32(a,uint32(h)+12)
if C!=0{goto w
}
x:ah= *_i32(a,uint32(h)+32)
if ah!=0{h=ah
goto t
}
f:ai=0
v:e=ai
y:if e==0{goto e
}
aW= *_i32(a,uint32(b))
s= *_i32(a,uint32(aW)+16)
if s==e{goto a
}
aX=int32(*_u8(a,uint32(e)+16))
if aX&1!=0{goto z
}
am=s
A:t= *_i32(a,uint32(am)+8)
an=base.B2i32(t==e)
if t==e{u=an
goto g
}
if t!=0{am=t
goto A
}
u=an
g:ao=u
B:if ao!=0{goto a
}
e:aZ= *(*int32)(unsafe.Add(a,_consts[48]))
a0= *_i32(a,uint32(aZ)+12)
a1= *_i32(a,uint32(a0)+4)
a2=Fn12049(m,A,b,int32(uint32(a1)>>31),0)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2!=0{goto a
}
C:a8= *_i32(a,uint32(l0)+12)
Fn12063(m,a8,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
ba= *_i32(a,uint32(l0))
return ba
l:return l1+28
a:return l1+28
D:a4= *_i32(a,uint32(b))
a5= *_i32(a,uint32(a4)+16)
a6=Fn12061(m,v,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if a6==0{goto C
}
goto a
m:v= *_i32(a,uint32(H))
if i&524288!=0{goto D
}
I= *_i32(a,uint32(v))
if I==0{goto c
}
J=v+4
f=J
E:at=int32(*_u8(a,uint32(f+6)))
if at&8!=0{goto F
}
j= *_i32(a,uint32(f))
az=int32(*_u8(a,uint32(j)+4))
if az&32!=0{goto G
}
O=Fn12035(m,j,388)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if O==0{goto h
}
c=O
k:aE= *_i32(a,uint32(b))
k= *_i32(a,uint32(aE)+16)
if k==c{goto a
}
aF=int32(*_u8(a,uint32(c)+16))
if aF&1!=0{goto H
}
S=k
I:l= *_i32(a,uint32(S)+8)
T=base.B2i32(l==c)
if l==c{n=T
goto i
}
if l!=0{S=l
goto I
}
n=T
i:U=n
J:if U!=0{goto a
}
h:V=f+8
if uint32(V)<uint32(J+I<<3){f=V
goto E
}
goto c
F:au= *_i32(a,uint32(f))
av= *_i32(a,uint32(b))
aw= *_i32(a,uint32(av)+16)
ax=Fn12061(m,au,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax==0{goto h
}
goto a
b:return 0
G:aA= *(*int32)(unsafe.Add(a,_consts[62]))
K= *_i32(a,uint32(j))
if uint32(int32(uint32(K-1)>>2))<uint32(aA){goto K
}
L:N=Fn12027(m,j,0,128)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if N!=0{c=N
goto k
}
goto h
K:aB= *(*int32)(unsafe.Add(a,_consts[47]))
L= *_i32(a,uint32(aB+K))
if L!=0{c=L
goto k
}
goto L
H:P= *_i32(a,uint32(k)+312)
if P==0{goto M
}
aG= *_i32(a,uint32(k)+328)
w=aG
x=P-1
N:Q= *_i32(a,uint32(w))
R=base.B2i32(Q==c)
if Q==c{n=R
goto i
}
if x!=0{w=w+4
x=x-1
goto N
}
n=R
goto i
M:U=0
goto J
n:aI= *(*int32)(unsafe.Add(a,_consts[62]))
W= *_i32(a,uint32(o))
if uint32(int32(uint32(W-1)>>2))<uint32(aI){goto O
}
P:Y=Fn12027(m,o,0,128)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if Y!=0{d=Y
goto j
}
goto c
O:aJ= *(*int32)(unsafe.Add(a,_consts[47]))
X= *_i32(a,uint32(aJ+W))
if X!=0{d=X
goto j
}
goto P
o:aa= *_i32(a,uint32(p)+312)
if aa==0{goto Q
}
aO= *_i32(a,uint32(p)+328)
y=aO
z=aa-1
R:ab= *_i32(a,uint32(y))
ac=base.B2i32(ab==d)
if ab==d{r=ac
goto d
}
if z!=0{y=y+4
z=z-1
goto R
}
r=ac
goto d
Q:af=0
goto q
r:g=0
aP=Fn11607(m,b,g,g,g,g,g)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aP!=0{goto a
}
goto s
u:aT= *_i32(a,uint32(B)+16)
e=aT
goto y
w:aU=int32(*_u8(a,uint32(C)))
if aU!=1{goto f
}
aV= *_i32(a,uint32(C)+12)
if aV!=0{goto f
}
goto x
z:aj= *_i32(a,uint32(s)+312)
if aj==0{goto S
}
aY= *_i32(a,uint32(s)+328)
D=aY
E=aj-1
T:ak= *_i32(a,uint32(D))
al=base.B2i32(ak==e)
if ak==e{u=al
goto g
}
if E!=0{D=D+4
E=E-1
goto T
}
u=al
goto g
S:ao=0
goto B
}
func Fn12934(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,x,y,z,A,B,l,c,f,C,D,n,E,F,d,G int32
var H,o,I,J,e,p,g,h,K,q,L,N,O,r,P,Q int32
var i,j,R,s,S,T,k,U,t,V,u,W,X,Y,Z,aa int32
var v int32
var ab,ac,w,ad int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
x=int32(*_u8(a,uint32(b)+204))
if x&2!=0{goto e
}
Fn13803(m,b+56)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn13803(m,b+72)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *_i32(a,uint32(l1)+4)
c=l0+l
f=int32(*_u8(a,uint32(c)+8))
C= *_i32(a,uint32(l0)+12)
D=int32(*_u8(a,uint32(C)+5))
if D&16!=0{goto f
}
if f==0{goto g
}
e=c
p=f
h:if p&255==10{goto i
}
ac= *_i64(a,uint32(e))
N= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+64)=N
*_i64(a,uint32(b)+56)=ac
O=int32(*_u8(a,uint32(e)+9))
if O==0{goto b
}
r= *_i32(a,uint32(e))
P= *_i32(a,uint32(r))
*_i32(a,uint32(r))=P+1
b:Q= *_i32(a,uint32(l1)+8)
i=l0+Q
j= *_i32(a,uint32(i))
R= *_i32(a,uint32(i)+4)
s= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+80)=s
*_i32(a,uint32(b)+76)=R
*_i32(a,uint32(b)+72)=j
if s&65280!=0{goto j
}
k:T= *_i32(a,uint32(l1)+8)
k=l0+T
U=int32(*_u8(a,uint32(k)+9))
if U==0{goto c
}
t= *_i32(a,uint32(k))
V= *_i32(a,uint32(t))
u=V-1
*_i32(a,uint32(t))=u
if u!=0{goto c
}
W= *_i32(a,uint32(k))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:Y=int32(*_u8(a,uint32(b)+80))
if Y!=4{goto d
}
w= *_i64(a,uint32(b)+72)
ad= *_i64(a,uint32(b)+112)
if w<=ad{goto d
}
*_i64(a,uint32(b)+112)=w
d:Z=int32(*_u8(a,uint32(l1)+27))
if Z!=0{goto l
}
*_i32(a,uint32(b)+104)=0
m: *_i32(a,uint32(l0))=l1
return 1
e:y=Fn12917(m,l0,l1)
a=m.M
z=m.ExcPending
if z==0{return y
}
a:return 0
f:switch f{case 0:goto n
default:case 10:goto o
}
p:d=Fn11437(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(d))=111669149698
*_i32(a,uint32(d)+24)=0
H= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=778
ab= *_i64(a,uint32(c))
*_i32(a,uint32(c))=d
*_i32(a,uint32(d)+16)=H
*_i64(a,uint32(d)+8)=ab
o=d
q: *_i32(a,uint32(b)+64)=778
*_i32(a,uint32(b)+56)=o
goto b
n: *_i32(a,uint32(c)+8)=1
goto p
o:n= *_i32(a,uint32(c))
E= *_i32(a,uint32(n))
*_i32(a,uint32(n))=E+1
F= *_i32(a,uint32(c))
o=F
goto q
g:Fn12090(m,l,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
e=28089048
p=J
goto h
i:g= *_i32(a,uint32(e))
h= *_i32(a,uint32(g)+8)
K= *_i32(a,uint32(g)+12)
q= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+64)=q
*_i32(a,uint32(b)+60)=K
*_i32(a,uint32(b)+56)=h
if q&65280==0{goto b
}
L= *_i32(a,uint32(h))
*_i32(a,uint32(h))=L+1
goto b
j:S= *_i32(a,uint32(j))
*_i32(a,uint32(j))=S+1
goto k
l:aa= *_i32(a,uint32(l1)+12)
v=l0+aa
*_i32(a,uint32(b)+104)=v
*_i32(a,uint32(v)+8)=1
goto m
}
func Fn13043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,v,g,w,x,y,z,h,A,i,B,C,D,E,j,F int32
var G,H,e,I,J,k,K,l,L,N,n,d,O,o,P,Q int32
var R,p,f,S,q,T,U,V,W,X,Y,c,r,Z,s,t int32
var aa,ab,ac,u,ad,ae,af,ag,ah int32
var ai int64
_,_,_=Y,aa,ae
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l0)+40)
g= *_i32(a,uint32(l1)+16)
w= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1)+4)
y= *_i32(a,uint32(x))
z= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(h)+12)
i=b+16
B= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(b)+28)
D=int32(*_u8(a,uint32(b)+27))
if D&8!=0{goto f
}
j=0
g:F= *_i32(a,uint32(h)+104)
Fn13722(m,l0+z,A,i,B,C,b+48,j,0,F,l1+20,v+g&-4,y,g&3,w)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(b)+27))
if H&8==0{goto d
}
e= *_i32(a,uint32(b)+44)
I=int32(*_u8(a,uint32(e)+4))
if I&64!=0{goto d
}
J= *_i32(a,uint32(e))
k=J-1
*_i32(a,uint32(e))=k
if k!=0{goto d
}
Fn13315(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:l= *_i32(a,uint32(b)+12)
L=int32(*_u8(a,uint32(l)+6))
if L&4!=0{goto h
}
i:n= *_i32(a,uint32(b)+24)
if n&2097152!=0{goto j
}
if n&4194304==0{goto b
}
p= *_i32(a,uint32(b)+12)
f=p-48
S= *_i32(a,uint32(f))
q=S-1
*_i32(a,uint32(f))=q
if q==0{goto k
}
U= *_i32(a,uint32(p-44))
if U&-1008!=0{goto b
}
Fn13207(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:W= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=W
X=int32(*_u8(a,uint32(b)+26))
if X&4!=0{goto l
}
*(*int32)(unsafe.Add(a,_consts[50]))=b
c:ah= *_i32(a,uint32(l0))
return ah+28
f:E= *_i32(a,uint32(b)+44)
j=E
goto g
a:return 0
h:Fn13573(m,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto i
j:d= *_i32(a,uint32(i))
O= *_i32(a,uint32(d))
o=O-1
*_i32(a,uint32(d))=o
if o==0{goto m
}
Q= *_i32(a,uint32(d)+4)
if Q&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
m:Fn13596(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
k:Fn13596(m,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
l:Y=28089384
c= *(*int32)(unsafe.Add(a,_consts[53]))
r= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[53]))=r
ai= *_i64(a,uint32(r))
*(*int64)(unsafe.Add(a,_consts[50]))=ai
Z= *_i32(a,uint32(c)+4)
s=Z-c
if s==16384{goto n
}
u= *(*int32)(unsafe.Add(a,_consts[54]))
if 31<uint32(u){goto e
}
ad= *(*int32)(unsafe.Add(a,_consts[55]))
if s!=ad{goto e
}
ae=28090640
af= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(c)+8)=af
*(*int32)(unsafe.Add(a,_consts[54]))=u+1
*(*int32)(unsafe.Add(a,_consts[56]))=c
goto c
n:t= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(t)<=31{goto o
}
Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
o:aa=28090648
ab= *(*int32)(unsafe.Add(a,_consts[58]))
*_i32(a,uint32(c)+8)=ab
*(*int32)(unsafe.Add(a,_consts[57]))=t+1
*(*int32)(unsafe.Add(a,_consts[58]))=c
goto c
e:Fn11415(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
goto c
}
func Fn13308(m*base.Module,l0 int32,l1 int32){a:=m.M
var O,P,Q,f,i,R,S,p,j,q,r,s,k,c,t,T int32
var u,U,v,V,W,X,Y,w,x,g,Z,l,n,aa,h,b int32
var y,z,ab,A,d,o,B,C,ac,ad,D,E,F,e,ae,G int32
var H,I,af,J,K,L,N,ag,ah,ai,aj int32
var ak int64
O=m.G0
P=m.G4
if O-P<65536{goto f
}
Q=m.G0
f=Q-16
m.G0=f
i= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(l0)+12)
S= *_i32(a,uint32(l1)+16)
p= *_i32(a,uint32(i+(R|S)<<2))
j=l1-i
if p!=j{goto g
}
k=0
h:c= *_i32(a,uint32(l1)+24)
if c!=0{goto i
}
j:v= *_i32(a,uint32(l1)+12)
if k!=0{goto k
}
V= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(l0)+12)
X= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(V+(W|X)<<2))=v
l:Y= *_i32(a,uint32(l0)+24)
w=1
*_i32(a,uint32(l0)+24)=Y-w
x= *_i32(a,uint32(l0)+20)
g=x-w
if g!=int32(uint32(j)>>5){goto a
}
*_i32(a,uint32(l0)+20)=g
if g==0{b=g
goto c
}
Z= *_i32(a,uint32(l0)+16)
l=g
n=Z+x<<5-56
m:aa=int32(*_u8(a,uint32(n)))
if aa!=0{b=l
goto c
}
h=l-1
*_i32(a,uint32(l0)+20)=h
if h!=0{l=h
n=n-32
goto m
}
b=h
c:y= *_i32(a,uint32(l0)+32)
if uint32(y)<uint32(b){goto n
}
z=b
o: *_i32(a,uint32(l0)+32)=z
ab=int32(*_u8(a,uint32(l0)+10))
if ab==0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[64]))
if A==0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[65]))
o=12
B=A*o
C=B-o
ac=base.I32_div_u_s(C,o)
if ac&1==0{goto p
}
F=d
q:if uint32(C)<12{goto a
}
e=F
r:ae= *_i32(a,uint32(e))
if l0==ae{goto s
}
t:af= *_i32(a,uint32(e+12))
if l0==af{goto u
}
v:N=e+24
if N!=d+B{e=N
goto r
}
a:ag= *_i32(a,uint32(l0)+48)
if ag!=0{goto w
}
*_i32(a,uint32(l1)+8)=0
d:m.G0=f+16
return
f:base.Wasm_trap_unreachable()
for{}
g:q=p
x:r=q+i
s= *_i32(a,uint32(r)+12)
if s!=j{q=s
goto x
}
k=r
goto h
i:t= *_i32(a,uint32(c)+4)
if t&64!=0{goto b
}
T= *_i32(a,uint32(c))
u=T-1
*_i32(a,uint32(c))=u
if u!=0{goto b
}
if t&128!=0{goto y
}
Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto e
}
b: *_i32(a,uint32(l1)+24)=0
goto j
y:Fn38023(m,c)
a=m.M
goto b
e:return
k: *_i32(a,uint32(k)+12)=v
goto l
n:z=y
goto o
p:ad= *_i32(a,uint32(d))
if l0==ad{goto z
}
A:F=d+12
goto q
z:D= *_i32(a,uint32(d)+4)
if uint32(D)<uint32(b){goto B
}
E=b
C: *_i32(a,uint32(d)+4)=E
goto A
B:E=D
goto C
s:G=e+4
H= *_i32(a,uint32(G))
if uint32(H)<uint32(b){goto D
}
I=b
E: *_i32(a,uint32(G))=I
goto t
D:I=H
goto E
u:J=e+16
K= *_i32(a,uint32(J))
if uint32(K)<uint32(b){goto F
}
L=b
G: *_i32(a,uint32(J))=L
goto v
F:L=K
goto G
w:ah= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=0
*_i32(a,uint32(f)+8)=ah
ak= *_i64(a,uint32(l1))
*_i64(a,uint32(f))=ak
ai= *_i32(a,uint32(l0)+48)
m.T0[ai].(func(*base.Module,int32))(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto e
}
goto d
goto d
}
func Fn13480(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,i,b,c,o,w,x,e,y,z,d,A,B,p,q,C int32
var D,j,f,k,E,g,F,G,H,I,r,J,K,L,N,O int32
var P,l,s,Q,t,R,S,T,h,U,V,u,W,X,Y,Z int32
var aa int32
var n int64
v=m.G0
i=v-16
m.G0=i
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+16)
o=c+32
w=int32(*_u8(a,uint32(b)+4))
if w&64!=0{goto b
}
x= *_i32(a,uint32(b))
if x!=1{goto b
}
e=Fn11467(m,b,1,o,24)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=o
z= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=z& -513
j=e
c: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=j
f=j+c
k=0
*_u8(a,uint32(f)+52)=uint8(k)
n=0
*_i64(a,uint32(f)+44)=n
*_i64(a,uint32(f)+36)=n
*_i64(a,uint32(f)+28)=n
*_i64(a,uint32(f)+20)=n
*(*int32)(unsafe.Add(a,_consts[66]))=k
*(*int32)(unsafe.Add(a,_consts[67]))=k
E= *_i32(a,uint32(l0))
g=E+20
F=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if F==k{goto e
}
*(*int32)(unsafe.Add(a,_consts[76]))=0
*(*int32)(unsafe.Add(a,_consts[77]))=c
*(*int32)(unsafe.Add(a,_consts[78]))=g
G=Fn13535(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13471(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[79]))
if r!=0{goto f
}
l=g
s=c
g: *(*int32)(unsafe.Add(a,_consts[69]))=l
*(*int32)(unsafe.Add(a,_consts[70]))=l+s
Q= *(*int32)(unsafe.Add(a,_consts[66]))
if Q!=0{goto h
}
t=l
i: *(*int32)(unsafe.Add(a,_consts[66]))=t
h:R=int32(*_u8(a,uint32(l1)+4))
if R&64==0{goto j
}
k: *(*int32)(unsafe.Add(a,_consts[71]))=l1
T=0
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(T)
*(*int32)(unsafe.Add(a,_consts[73]))=1
*(*int64)(unsafe.Add(a,_consts[74]))=0
h= *(*int32)(unsafe.Add(a,_consts[75]))
if h!=0{goto l
}
m:m.G0=i+16
return
b:d=Fn11462(m,(c+60)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(d)+16)=o
*_i64(a,uint32(d))=94489280513
*_i64(a,uint32(d)+8)=0
B= *_i32(a,uint32(b)+16)
p=B+1
if p!=0{goto n
}
o:C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{j=d
goto c
}
D= *_i32(a,uint32(b))
*_i32(a,uint32(b))=D-1
j=d
goto c
a:return
n:q=20
base.MemoryCopy(m,d+q,b+q,p)
goto o
p:X= *(*int32)(unsafe.Add(a,_consts[80]))
Y=Fn13530(m,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(i))=Y
Fn13872(m,64,8856924,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e: *(*int32)(unsafe.Add(a,_consts[69]))=g
*(*int32)(unsafe.Add(a,_consts[70]))=g+c
t=g
goto i
f:J= *(*int32)(unsafe.Add(a,_consts[78]))
K= *(*int32)(unsafe.Add(a,_consts[77]))
L=m.T0[r].(func(*base.Module,int32,int32,int32,int32)int32)(m,28094116,28094120,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto p
}
O= *(*int32)(unsafe.Add(a,_consts[81]))
P= *(*int32)(unsafe.Add(a,_consts[76]))
l=P
s=O
goto g
j:S= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=S+1
goto k
l:U=int32(*_u8(a,uint32(h)+4))
if U&64!=0{goto d
}
V= *_i32(a,uint32(h))
u=V-1
*_i32(a,uint32(h))=u
if u!=0{goto d
}
Fn11415(m,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[75]))=0
goto m
}
func Fn13601(m*base.Module,l0 int32){a:=m.M
var O,P,Q,b,R,c,S,T,i,U,s,j,k,l,V,t int32
var d,W,u,v,w,n,o,x,p,y,z,q,X,r,A,B int32
var C,Y,Z,aa,D,ab,E,F,ac,ad,ae,af,g,ag,f,ah int32
var h,G,ai,H,aj,I,J,e,ak,al,K,L,am,an,N,ao int32
var ap,aq,ar int32
O=m.G0
P=m.G4
if O-P<65536{goto h
}
Q=m.G0
b=Q-32
m.G0=b
R= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(R)+232)
if c==0{goto a
}
S= *_i32(a,uint32(l0)+12)
if 1073741823<uint32(S){goto a
}
T= *(*int32)(unsafe.Add(a,_consts[82]))
if T!=0{goto a
}
i= *_i32(a,uint32(c)+4)
if i&6==0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[48]))
if U!=0{goto i
}
if i&4!=0{goto j
}
E=9037322
k:if i&1!=0{goto l
}
F=E
m:ac= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(ac)+4)
*_i32(a,uint32(b)+4)=ad
*_i32(a,uint32(b))=F
Fn13870(m,2,9050155,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
a:m.G0=b+32
return
h:base.Wasm_trap_unreachable()
for{}
n:Fn13872(m,16,8715603,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
c:af= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=af+1
g= *(*int32)(unsafe.Add(a,_consts[4]))
if g==0{goto o
}
if l0==g{goto n
}
h= *(*int32)(unsafe.Add(a,_consts[48]))
if h!=0{goto p
}
J=0
q:e=0
*(*int32)(unsafe.Add(a,_consts[4]))=e
ak= *_i32(a,uint32(l0)+16)
Fn12023(m,c,l0,ak,e,e,e,e,e)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
K= *(*int32)(unsafe.Add(a,_consts[48]))
if K!=0{goto r
}
s:L= *(*int32)(unsafe.Add(a,_consts[4]))
if L!=0{goto t
}
*(*int32)(unsafe.Add(a,_consts[4]))=g
e:an= *_i32(a,uint32(l0))
N=an-1
*_i32(a,uint32(l0))=N
if N==0{goto u
}
ap= *_i32(a,uint32(l0)+4)
if ap&-1008!=0{goto a
}
Fn13207(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
goto a
i:s= *(*int32)(unsafe.Add(a,_consts[48]))
if s!=0{goto v
}
w:d=0
f:W= *_i32(a,uint32(c)+12)
if d==W{goto c
}
u= *_i32(a,uint32(c)+4)
if u&4==0{goto x
}
r=u
y:if d!=0{goto z
}
A=8925341
A:if r&4!=0{goto B
}
B=9037322
C:if r&1!=0{goto D
}
C=B
E:Y= *_i32(a,uint32(l0)+16)
Z= *_i32(a,uint32(Y)+4)
if d!=0{goto F
}
D=9844351
G: *_i32(a,uint32(b)+28)=D
*_i32(a,uint32(b)+24)=A
*_i32(a,uint32(b)+20)=Z
*_i32(a,uint32(b)+16)=C
Fn13876(m,0,8606612,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto a
v:j=s
H:k= *_i32(a,uint32(j)+12)
if k!=0{goto I
}
J:t= *_i32(a,uint32(j)+32)
if t!=0{j=t
goto H
}
goto w
I:l= *_i32(a,uint32(k)+12)
V=int32(*_u8(a,uint32(k)))
if V!=1{d=l
goto f
}
if l!=0{d=l
goto f
}
goto J
x:v= *_i32(a,uint32(c)+16)
if v!=0{goto K
}
w=c
L:n= *_i32(a,uint32(w)+12)
if n!=0{goto M
}
N:if d==0{goto O
}
p=d
P:y=base.B2i32(n==p)
if y==0{goto Q
}
R:q=y
g:if q!=0{goto c
}
X= *_i32(a,uint32(c)+4)
r=X
goto y
K:w=v
goto L
M:o=n
S:if d==o{goto T
}
x= *_i32(a,uint32(o)+8)
if x!=0{o=x
goto S
}
goto N
T:q=1
goto g
O:q=0
goto g
Q:z= *_i32(a,uint32(p)+8)
if z!=0{p=z
goto P
}
goto R
z:A=9606436
goto A
B:B=8891405
goto C
D:C=9114399
goto E
F:aa= *_i32(a,uint32(d)+4)
D=aa+20
goto G
b:return
j:E=8891405
goto k
l:F=9114399
goto m
o:ag= *_i32(a,uint32(l0)+16)
f=0
Fn12023(m,c,l0,ag,f,f,f,f,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto e
p:G= *_i32(a,uint32(h)+12)
if G==0{goto d
}
ai=int32(*_u8(a,uint32(G)))
if ai==1{goto d
}
H= *_i32(a,uint32(h))
aj=int32(*_u8(a,uint32(H)+24))
if aj==149{goto d
}
*(*int32)(unsafe.Add(a,_consts[83]))=H
d:I= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(h))=I
J=I
goto q
r: *(*int32)(unsafe.Add(a,_consts[83]))=J
*_i32(a,uint32(K))=28089832
goto s
t:Fn11962(m,L,g)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto e
u:Fn13596(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto a
goto a
}
func Fn14017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,q,n,C,r,b,D,c,E,s,f,t,d,g,u,v int32
var o,h,i,w,x,e,j,y,z,A,k,F,p,G,H,I int32
var J,B,K,L,N int32
_,_,_,_,_,_=G,H,I,K,L,N
l=l1& -24577
q=l-3
if uint32(q)<=4{goto g
}
switch l0-1{case 0,1:goto b
case 2:goto c
default:n=5
}
d: *(*int32)(unsafe.Add(a,_consts[21]))=n
return-1
h:b=Fn14064(m,8511363,67108864,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<=b{goto i
}
B= -1
j:return B
c: *(*int32)(unsafe.Add(a,_consts[21]))=66
return-1
k:C= *_i32(a,uint32(q<<2)+uint32(_consts[84]))
r= *_i32(a,uint32(C)+4)
if 0<=r{goto h
}
goto c
b:n=58
goto d
g:switch l0-1{case 0,1:goto b
case 2:goto k
default:n=5
goto d
}
e:L=Fn14042(m,b)
a=m.M
N=Fn14042(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[21]))=48
return-1
l:K=Fn37744(m,b)
a=m.M
return-1
a:return 0
i:c=Fn14064(m,8511363,67108864,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c<0{goto l
}
s= *(*int32)(unsafe.Add(a,_consts[85]))
f= *(*int32)(unsafe.Add(a,_consts[86]))
if f<=b{goto m
}
o=f
h=s
n:i=h+b*12
*_i64(a,uint32(i))=12884901888
*_i32(a,uint32(i)+8)=l
w=1
x=int32(uint32(l1)>>14)&w
*_u8(a,uint32(i)+1)=uint8(x)
*_u8(a,uint32(i))=uint8(w)
if uint32(o)<=uint32(c){goto o
}
A=h
p:k=A+c*12
*_i64(a,uint32(k))=12884901888
*_i32(a,uint32(k)+8)=l
*_u8(a,uint32(k)+1)=uint8(x)
F=1
*_u8(a,uint32(k))=uint8(F)
p=m.Gophper.Sock_pair(m,b,c,r,l2)
a=m.M
if p!=0{goto q
}
*_i32(a,uint32(l3)+4)=c
*_i32(a,uint32(l3))=b
B=0
goto j
m:if f!=0{goto r
}
t=64
s:d=t
t:if d<=b{d=d<<1
goto t
}
g=Fn38025(m,s,d*12)
a=m.M
if g==0{goto e
}
u= *(*int32)(unsafe.Add(a,_consts[86]))
v=(d-u)*12
if v!=0{goto u
}
v: *(*int32)(unsafe.Add(a,_consts[86]))=d
*(*int32)(unsafe.Add(a,_consts[85]))=g
o=d
h=g
goto n
r:t=f
goto s
u:base.MemoryFill(m,g+u*12,int32(0),v)
goto v
o:e=o
w:if e<=c{e=e<<1
goto w
}
j=Fn38025(m,h,e*12)
a=m.M
if j==0{goto e
}
y= *(*int32)(unsafe.Add(a,_consts[86]))
z=(e-y)*12
if z!=0{goto x
}
y: *(*int32)(unsafe.Add(a,_consts[86]))=e
*(*int32)(unsafe.Add(a,_consts[85]))=j
A=j
goto p
x:base.MemoryFill(m,j+y*12,int32(0),z)
goto y
q:G=Fn14042(m,b)
a=m.M
H=Fn14042(m,c)
a=m.M
if p==27{goto z
}
f: *(*int32)(unsafe.Add(a,_consts[21]))=p
return-1
z:I=Fn14117(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto f
goto f
}
func Fn14043(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var S,h,T,U,d,V,t,u,v,W,q,b,X,w,Y,r int32
var Z,x,aa,ab,ac,c,ad,g,y,ae,z,A,B,af,k,C int32
var D,E,ag,l,s,n,F,G,ah,ai,o,H,I,J,K,aj int32
var ak,i,al,j,L,p,am,N,f,an,ao,e int32
var ap,aq,ar,as,O,P,at,au,av,Q,R int64
_=ae
S=m.G0
h=S-16
m.G0=h
*_i32(a,uint32(h)+12)=l2+4
if uint32(l1-5)<=1{goto l
}
d= *_i32(a,uint32(l2))
if l0<0{goto m
}
V= *(*int32)(unsafe.Add(a,_consts[87]))
if V<=l0{goto n
}
t= *(*int32)(unsafe.Add(a,_consts[88]))
if t==0{goto o
}
u=t+l0*20
v= *_i32(a,uint32(u))
if 0<=v{q=v
goto h
}
W=int32(*_u8(a,uint32(u)+8))
if W!=1{q=l0
goto h
}
*(*int32)(unsafe.Add(a,_consts[21]))=8
q= -1
h:b=q
f:if 0<=b{goto p
}
q:e= -1
a:m.G0=h+16
return e
l:T=Fn14065(m,l0)
a=m.M
U=m.ExcPending
if U==0{e=T
goto a
}
return 0
m:b=l0
goto f
n:b=l0
goto f
o:b=l0
goto f
p:X= *(*int32)(unsafe.Add(a,_consts[86]))
if b<X{goto r
}
s:x=0
aa= *(*int32)(unsafe.Add(a,_consts[89]))
if aa==b{goto t
}
if 1<uint32(l1-7){goto i
}
ac=m.G0
c=ac-48
m.G0=c
ad=int32(*_u16(a,uint32(d)+2))
if ad!=0{goto u
}
g=0
y= *(*int32)(unsafe.Add(a,_consts[87]))
ae=base.B2i32(b<g)
if b<g{goto j
}
if y<=b{goto j
}
z= *(*int32)(unsafe.Add(a,_consts[88]))
if z==0{goto v
}
A=z+b*20
B= *_i32(a,uint32(A))
if 0<=B{k=B
goto e
}
af=int32(*_u8(a,uint32(A)+8))
if af!=1{k=b
goto e
}
*(*int32)(unsafe.Add(a,_consts[21]))=8
s=0
w:if s!=0{goto x
}
n=9844351
y:F=Fn37997(m,n)
a=m.M
ap= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(c)+24)=ap
aq= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(c)+16)=aq
ar= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(c)+8)=ar
as= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(c))=as
O= *_i64(a,uint32(d)+16)
P= *_i64(a,uint32(d)+8)
G=int32(*_i16(a,uint32(d)))
if l1==7{goto z
}
ai=m.Gophper.File_range_lock(m,b,n,F,G,P,O)
a=m.M
o=ai
A:if o==0{goto k
}
if o==44{goto k
}
*(*int32)(unsafe.Add(a,_consts[21]))=o
i= -1
c:m.G0=c+48
e=i
goto a
B:switch l1-1{case 0,1:e=w
goto a
case 2:goto C
case 3:goto D
default:}
*(*int32)(unsafe.Add(a,_consts[21]))=28
goto q
r:w=0
Y= *(*int32)(unsafe.Add(a,_consts[85]))
r=Y+b*12
Z=int32(*_u8(a,uint32(r)))
if Z!=0{goto B
}
goto s
i: *_i32(a,uint32(h))=d
al=m.G0
j=al-32
m.G0=j
switch l1-1{case 0:f=l1
goto b
case 1:goto E
case 2:goto F
case 3:goto G
default:case 6,7,8:goto H
}
*(*int32)(unsafe.Add(a,_consts[21]))=28
g:f= -1
b:m.G0=j+32
e=f
goto a
t:switch l1-7{case 0:case 1,2:e=x
goto a
default:goto i
}
ab=2
*_u16(a,uint32(d))=uint16(ab)
e=x
goto a
u: *(*int32)(unsafe.Add(a,_consts[21]))=28
i= -1
goto c
d:s=l
goto w
e:if y<=k{l=g
goto d
}
C= *(*int32)(unsafe.Add(a,_consts[88]))
if C==0{l=g
goto d
}
D=C+k*20
E= *_i32(a,uint32(D)+12)
if E==0{l=g
goto d
}
ag= *_i32(a,uint32(D)+16)
*_i32(a,uint32(c+44))=ag
l=E
goto d
j:if b<g{l=g
goto d
}
k=b
goto e
v:k=b
goto e
x:n=s
goto y
k:if l1==7{goto I
}
J=0
if 1023<b{i=J
goto c
}
K=base.I32_div_s(b,int32(8))
aj=int32(*_u8(a,uint32(K)+uint32(_consts[94])))
ak=int32(int64(aj)|int64(int32(1)<<(uint(b&7)%32)))
*_u8(a,uint32(K)+uint32(_consts[94]))=uint8(ak)
i=J
goto c
z:ah=m.Gophper.File_range_test(m,b,n,F,G,P,O,c)
a=m.M
o=ah
goto A
I:H=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(d))=uint16(H)
I=0
if H==2{i=I
goto c
}
at= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d)+8)=at
au= *_i64(a,uint32(c)+16)
*_i64(a,uint32(d)+16)=au
av= *_i64(a,uint32(c)+24)
*_u32(a,uint32(d)+24)=uint32(av)
i=I
goto c
H: *(*int32)(unsafe.Add(a,_consts[21]))=58
goto g
G: *_i32(a,uint32(j)+8)=h+4
am= *_i32(a,uint32(h))
N=Fn37747(m,b,am&4095)
a=m.M
if N==0{goto J
}
*(*int32)(unsafe.Add(a,_consts[21]))=N
goto g
F:L=Fn37746(m,b,j+8)
a=m.M
if L!=0{goto K
}
Q= *_i64(a,uint32(j)+16)
R=Q&64
p=int32(*_u16(a,uint32(j)+10))
if Q&16386!=0{goto L
}
if R!=0{goto M
}
f=p|134217728
goto b
E:f=0
goto b
K: *(*int32)(unsafe.Add(a,_consts[21]))=L
goto g
L:if R==0{f=p|67108864
goto b
}
f=p|335544320
goto b
M:f=p|268435456
goto b
J:f=0
goto b
D:ao=int32(uint32(d)>>2)&1
*_u8(a,uint32(r)+1)=uint8(ao)
e=w
goto a
C:an=int32(*_u8(a,uint32(r)+1))
e=an<<2&4|335544320
goto a
}
func Fn14208(m*base.Module,l0 int32,l1 int64){a:=m.M
var D,b,E,i,F,G,j,k,H,I,l,n,J,K,o,L int32
var p,q,N,O,r,s,P,t,u,d,f,v,w,Q,x,y int32
var R,S,T,U,e,V,W,X int32
var z,c,g,A,h,Y,Z,B,aa,ab,C,ac,ad,ae,af,ag int64
D=m.G0
b=D-80
m.G0=b
if 100000001<=uint64(l1){goto b
}
Fn14153(m,b+36,b+20)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i=Fn31610(m,b+4,8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if i!=0{goto f
}
j=0
*_i32(a,uint32(b)+76)=j
*_i64(a,uint32(b)+68)=1
*_i32(a,uint32(b)+60)=j
*_i64(a,uint32(b)+52)=12884901889
*_i32(a,uint32(b)+64)=b+68
k=Fn31601(m,b+52,b+36)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k!=0{goto g
}
l=0
*_i32(a,uint32(b)+76)=l
*_i64(a,uint32(b)+68)=1
*_i32(a,uint32(b)+60)=l
*_i64(a,uint32(b)+52)=12884901889
*_i32(a,uint32(b)+64)=b+68
n=Fn31601(m,b+52,b+20)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if n!=0{goto h
}
if l1!=0{goto i
}
j:u= *_i32(a,uint32(b)+36)
if u==0{goto k
}
C=l1-base.I64_popcnt(l1)
ac=base.I64_div_u_s(C,int64(28))
if uint64(base.I64_extend_i32_s(u)+ac-76695842)<=18446744073632855772{goto b
}
x=b+36
y=Fn31619(m,x,base.I32_wrap_i64(C),x)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if y==0{goto c
}
if y!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:e=b+36
ad= *_i64(a,uint32(l0)+8)
ae= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l0)+8)=ae
af= *_i64(a,uint32(l0))
ag= *_i64(a,uint32(e))
*_i64(a,uint32(l0))=ag
*_i64(a,uint32(e))=af
*_i64(a,uint32(e)+8)=ad
Fn31597(m,b+36)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn31597(m,b+20)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn31597(m,b+4)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
m.G0=b+80
return
l:Fn14149(m,9722699)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
f:if i!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:if k!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:if n!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:if s== -2{goto l
}
goto b
i:z=base.I64_clz(l1)^63
o=base.I32_wrap_i64(z)+1
c=1
g=z
n:A=1
h=int64(uint64(l1)>>(uint(g)%64))-A|A
if uint64(h)<=uint64(c){goto o
}
Fn14209(m,b+4,c+2,int64(uint64(h-c)>>1))
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Y=int64(*_i32(a,uint32(b)+4))
Z=int64(*_i32(a,uint32(b)+20))
if 76695843<=Y+Z{goto b
}
p=b+20
q=Fn31618(m,p,b+4,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if q==0{B=h
goto d
}
if q!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:goto j
d:aa=int64(*_i32(a,uint32(b)+20))
ab=int64(*_i32(a,uint32(b)+36))
if 76695843<=aa+ab{goto b
}
r=b+36
s=Fn31618(m,r,b+20,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if s!=0{goto m
}
t=o-1
if 0<t{o=t
c=B
g=g-1
goto n
}
goto p
o:B=c
goto d
k:d=b+36
f=0
*_i32(a,uint32(d))=f
*_i32(a,uint32(d)+8)=f
v= *_i32(a,uint32(d)+4)
if v<=f{goto e
}
w=v<<2
if w==0{goto e
}
Q= *_i32(a,uint32(d)+12)
base.MemoryFill(m,Q,int32(0),w)
e:goto c
goto c
}
func Fn14522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,I,J,K,t,b,L,u,N,k,O,c,v,w,l int32
var d,x,y,n,e,z,A,o,f,B,C,p,g,D,E,q int32
var h,F,G,r,H,s int32
var P int64
i=23844992
j= -592
i:I= *_i32(a,uint32(j)+uint32(_consts[95]))
J=Fn38006(m,I,l0)
a=m.M
if J!=0{goto j
}
t=j+4
if t!=0{i=i+12
j=t
goto i
}
b=0
if l0==b{k=b
goto a
}
L=int32(*_u8(a,uint32(l0)))
if L==0{k=b
goto a
}
u=1
N=Fn37997(m,l0+u)
a=m.M
k=N+u
a:if k!=7{s=b
goto b
}
O=int32(*_u8(a,uint32(l0)))
if O!=35{s=b
goto b
}
c=int32(*_i8(a,uint32(l0)+1))
v=c-48
if uint32(v&255)<=9{l=v
goto c
}
if uint32((c-97)&255)<=5{goto k
}
if 6<=uint32((c-65)&255){goto l
}
w=c-55
m:l=w
c:d=int32(*_i8(a,uint32(l0)+2))
x=d-48
if uint32(x&255)<=9{n=x
goto d
}
if uint32((d-97)&255)<=5{goto n
}
if 6<=uint32((d-65)&255){goto o
}
y=d-55
p:n=y
d: *_i32(a,uint32(l1))=n+l<<4
e=int32(*_i8(a,uint32(l0)+3))
z=e-48
if uint32(z&255)<=9{o=z
goto e
}
if uint32((e-97)&255)<=5{goto q
}
if 6<=uint32((e-65)&255){goto r
}
A=e-55
s:o=A
e:f=int32(*_i8(a,uint32(l0)+4))
B=f-48
if uint32(B&255)<=9{p=B
goto f
}
if uint32((f-97)&255)<=5{goto t
}
if 6<=uint32((f-65)&255){goto u
}
C=f-55
v:p=C
f: *_i32(a,uint32(l1)+4)=p+o<<4
g=int32(*_i8(a,uint32(l0)+5))
D=g-48
if uint32(D&255)<=9{q=D
goto g
}
if uint32((g-97)&255)<=5{goto w
}
if 6<=uint32((g-65)&255){goto x
}
E=g-55
y:q=E
g:h=int32(*_i8(a,uint32(l0)+6))
F=h-48
if uint32(F&255)<=9{r=F
goto h
}
if uint32((h-97)&255)<=5{goto z
}
if 6<=uint32((h-65)&255){goto A
}
G=h-55
B:r=G
h:H=r+q<<4
C: *_i32(a,uint32(l1)+8)=H
s=1
b:return s
j:P= *_i64(a,uint32(i))
*_i64(a,uint32(l1))=P
K= *_i32(a,uint32(i+8))
H=K
goto C
k:l=c-87
goto c
l:w= -1
goto m
n:n=d-87
goto d
o:y= -1
goto p
q:o=e-87
goto e
r:A= -1
goto s
t:p=f-87
goto f
u:C= -1
goto v
w:q=g-87
goto g
x:E= -1
goto y
z:r=h-87
goto h
A:G= -1
goto B
}
func Fn14621(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,b,u,g,k,l,n,o,p,f,d,v,w,x,y,z int32
var A,B,C,q,r,D,h,i,j,E,F,e,G,H,s,I int32
var J,K,L,N,O,P,Q,R,S,c int32
var T int64
t=m.G0
b=t-192
m.G0=b
Fn14620(m,l2,b+128,64)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g= *_i32(a,uint32(l5))
if g==0{goto d
}
l= *_i32(a,uint32(g)+24)
if l!=0{goto e
}
n=9260975
f:o= *_i32(a,uint32(g)+20)
if o!=0{goto g
}
p=9260975
h:f=n
d=p
i:switch l3-547{case 0,1,3,75,111:goto j
default:c=0
case 4,43,51,76:goto k
case 5,7,8,35,37:goto l
case 6,25,29,31,33,34,42,57,58,67,101,102,103,109:goto m
case 49,50:goto n
case 59:goto o
case 79:goto p
case 96:goto q
}
b:m.G0=b+192
return c
a:return 0
d:k=9260975
f=k
d=k
goto i
e:n=l
goto f
g:p=o
goto h
q:P= *_i32(a,uint32(l0)+68)
Q= *_i32(a,uint32(l0)+uint32(_consts[96]))
T= *_i64(a,uint32(Q)+288)
*_i64(a,uint32(P))=base.I64_rotl(T,int64(32))
*_i32(a,uint32(b)+112)=b+128
R=Fn14781(m,l0,643,l4,b+112)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=R
goto b
p: *_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+100)=f
*_i32(a,uint32(b)+96)=b+128
N=Fn14780(m,l0,l2,626,l4,b+96)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
j: *_i32(a,uint32(b)+84)=f
*_i32(a,uint32(b)+80)=b+128
K=Fn14780(m,l0,l2,l3,l4,b+80)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=K
goto b
n:q= *_i32(a,uint32(l0)+68)
r= *_i32(a,uint32(q)+40)
D= *_i32(a,uint32(q)+36)
if r!=0{goto r
}
h=D
s:i=0
if base.I32_popcnt(h)!=1{e=i
goto c
}
j=base.I32_ctz(h)
if 18<uint32(j){e=i
goto c
}
if int32(base.Ui32(int32(401407))>>(uint(j)%32))&1==0{e=i
goto c
}
E= *_i32(a,uint32(j<<2)+uint32(_consts[97]))
F= *_i32(a,uint32(E)+16)
e=F
c:if e!=0{goto t
}
G=Fn14774(m,507)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s=G
u: *_i32(a,uint32(b)+72)=s
*_i32(a,uint32(b)+68)=d
*_i32(a,uint32(b)+64)=b+128
I=Fn14780(m,l0,l2,l3,l4,b- -64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
goto b
l: *_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=b+128
B=Fn14780(m,l0,l2,l3,l4,b+48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
goto b
k: *_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=b+128
z=Fn14780(m,l0,l2,l3,l4,b+32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
goto b
m: *_i32(a,uint32(b)+16)=b+128
x=Fn14780(m,l0,l2,l3,l4,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
goto b
o: *_i32(a,uint32(b))=d
v=Fn14780(m,l0,l2,606,l4,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto b
r:h=r
goto s
t:s=e
goto u
}
func Fn14832(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,j,k,v,U,l,V,W,X,w,Y,b,Z,aa,ab int32
var ac,ad,c,f,e,x,n,o,h,y,z,A,B,C,g,D int32
var E,ae,F,i,d,af,G,H,ag,p,ah,I,J,q,r,K int32
var L,N,O,P,Q,R,s,S,T int32
var ai int64
t=0
u= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(l1))
k=(u-j)>>3
v=k+1
U= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(l0)+8)
if uint32(v)<=uint32(U-l){goto c
}
T= -70
d:return T
c:V= *_i32(a,uint32(l1)+8)
W= *_i32(a,uint32(l1)+12)
X= *_i32(a,uint32(l0)+4)
w=X+l<<4
Y=m.G0
b=Y-16
Z= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=Z
ai= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=ai
if u!=j{goto e
}
R=t
f: *_i32(a,uint32(l0)+8)=l+v
s=w+k<<4
S=0
*_i32(a,uint32(s)+8)=S
*_i32(a,uint32(s)+4)=W-(R+V)
*_i32(a,uint32(s))=S
T=0
goto d
e:aa= *_i32(a,uint32(l1)+40)
ab= *_i32(a,uint32(b)+8)
ac= *_i32(a,uint32(b)+4)
ad= *_i32(a,uint32(b))
c=w
f=j
e=ad
x=t
n=aa
o=ab
h=ac
y=k
g:z=c+12
A=0
*_i32(a,uint32(z))=A
B=4
C=c+B
g=int32(*_u16(a,uint32(f+B)))
*_i32(a,uint32(C))=g
D=c+8
E=int32(*_u16(a,uint32(f+6)))
*_i32(a,uint32(D))=E+3
if n==A{goto h
}
i:i=g
b:d= *_i32(a,uint32(f))
if uint32(d-1)<=2{goto j
}
G=3
H=d-G
*_i32(a,uint32(c))=H
if uint32(d)<=uint32(G){goto a
}
q=H
r=h
k: *_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b)+8)=r
*_i32(a,uint32(b))=q
K=q
L=r
N=e
l:O=1
P=x+i
Q=y-O
if Q!=0{c=c+16
f=f+8
e=K
x=P
n=n-O
o=L
h=N
y=Q
goto g
}
R=P
goto f
h:ae= *_i32(a,uint32(l1)+36)
switch ae-1{case 0:goto m
case 1:default:i=g
goto b
}
*_i32(a,uint32(D))=E+65539
goto i
m:F=g|65536
*_i32(a,uint32(C))=F
i=F
goto b
a:p=d-base.B2i32(g!=0)
switch p{case 0:K=e
L=o
N=h
goto l
default:case 3:goto n
}
ah= *_i32(a,uint32(b+p<<2))
I=ah
o:if p==1{goto p
}
J=h
q:q=I
r=J
goto k
r:ag= *_i32(a,uint32(b+d<<2))
*_i32(a,uint32(c))=ag
goto a
j: *_i32(a,uint32(z))=d
if i!=0{goto s
}
if d!=3{goto r
}
*_i32(a,uint32(c))=e-1
goto a
s:af= *_i32(a,uint32(b+d<<2-4))
*_i32(a,uint32(c))=af
goto a
n:I=e-1
goto o
p:J=o
goto q
}
func Fn15126(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,ac,ad,ae,c,af,n,b,d,ag,ah,o,w,ai,aj,x int32
var g,h,E,p,F,y,ak,al,am,q,G,H,I,i,an,J int32
var z,A,ao,ap,aq,r,s,ar,as,at,au,av,aw,K,L,ax int32
var B,N,O,f,j,t,ay,az,P,Q,aA,aB,u,R,e,S int32
var T,C,aC,aD,U,V,W,D,aE,X,aF,aG,aH,Y,Z,k int32
var aI,aJ,aa,ab,aK,aL,l int32
v=0
ac=m.G0
ad=m.G4
if ac-ad<65536{goto o
}
ae=m.G0
c=ae-16
m.G0=c
af= *_i32(a,uint32(l1))
n=0
*_i32(a,uint32(l1))=n
b= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+20)
if d==n{o=n
goto f
}
ag=int32(*_u8(a,uint32(d)+20))
if ag&3!=0{o=n
goto f
}
ah= *_i32(a,uint32(d)+8)
o=ah
f:if o|l2==0{l=v
goto a
}
w=0
if d==w{x=w
goto g
}
ai=int32(*_u8(a,uint32(d)+20))
if ai&3!=0{x=w
goto g
}
aj= *_i32(a,uint32(d))
x=aj
g:g=af
h=o
E=v
p=x
F=v
p:y=0
if b==y{q=y
goto h
}
ak=int32(*_u8(a,uint32(b)+20))
if ak&3!=0{q=y
goto h
}
al= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(b)+8)
q=al-am
h:G=base.B2i32(uint32(h)<1073741824)
if uint32(h)<1073741824{goto q
}
H=1073741823
r: *_i32(a,uint32(c)+8)=H
I=1073741823
if uint32(I)<=uint32(q){goto s
}
i=q
t:an=base.B2i32(uint32(i)<uint32(g))
if uint32(i)<uint32(g){goto u
}
J=g
v: *_i32(a,uint32(c)+12)=J
z= *_i32(a,uint32(l0)+12)
A=0
if b==A{r=A
goto i
}
ao=int32(*_u8(a,uint32(b)+20))
if ao&3!=0{r=A
goto i
}
ap= *_i32(a,uint32(b))
aq= *_i32(a,uint32(b)+8)
r=ap+aq
i:s= *_i32(a,uint32(z)+4)
ar=int32(*_u8(a,uint32(z)+24))
if ar&2!=0{goto w
}
if s==0{goto j
}
av= *_i32(a,uint32(c)+8)
aw= *_i32(a,uint32(z)+12)
K=base.B2i32(l2!=0)&G
L=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aw,r,c+12,p,c+8,K)
a=m.M
ax=m.ExcPending
if ax!=0{goto k
}
B= *_i32(a,uint32(c)+8)
N=0
if K&base.B2i32(L==N)==N{f=L
j=B
goto l
}
if B!=av{goto x
}
O=0
y:f=O
j=B
l:t= *_i32(a,uint32(c)+12)
if b==0{goto c
}
ay=int32(*_u8(a,uint32(b)+20))
if ay&7!=0{goto c
}
az= *_i32(a,uint32(b)+12)
P= *_i32(a,uint32(b)+8)
if uint32(az-P)<uint32(t){goto c
}
Q=t+P
*_i32(a,uint32(b)+8)=Q
aA=0
aB= *_i32(a,uint32(b))
*_u8(a,uint32(aB+Q))=uint8(aA)
c:u=f&(f>>31)
switch u+4{case 0:U=u
goto m
case 1,4:goto z
case 2:goto A
default:V=u
W=1
}
B: *_i32(a,uint32(l0)+28)=W
l=V
a:m.G0=c+16
return l
o:base.Wasm_trap_unreachable()
for{}
A: *_i32(a,uint32(l0)+28)=81
l=u
goto a
j:k=0
*_i32(a,uint32(c)+8)=k
*_i32(a,uint32(c)+12)=k
if b==k{goto d
}
aI=int32(*_u8(a,uint32(b)+20))
if aI&7!=0{goto d
}
aJ= *_i32(a,uint32(b)+12)
aa= *_i32(a,uint32(b)+8)
if uint32(aJ-aa)<uint32(k){goto d
}
ab=k+aa
*_i32(a,uint32(b)+8)=ab
aK=0
aL= *_i32(a,uint32(b))
*_u8(a,uint32(aL+ab))=uint8(aK)
d: *_i32(a,uint32(l0)+28)=1
l= -1
goto a
C:if d==0{goto b
}
if e==0{goto b
}
aE= *_i32(a,uint32(d)+20)
if aE&3!=0{goto b
}
X= *_i32(a,uint32(d)+8)
if uint32(X)<uint32(e){goto b
}
*_i32(a,uint32(d)+8)=X-e
aF= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aF+e
aG= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=aG-e
b:aH= *_i32(a,uint32(l0)+32)
Y=e+aH
if uint32(Y)<uint32(e){goto D
}
Z=Y
E: *_i32(a,uint32(l0)+32)=Z
*_i32(a,uint32(l1))=R
l=0
goto a
q:H=h
goto r
s:i=I
goto t
u:J=i
goto v
w:if s==0{goto j
}
as=m.T0[s].(func(*base.Module,int32,int32,int32,int32)int32)(m,r,c+12,p,c+8)
a=m.M
at=m.ExcPending
if at==0{au= *_i32(a,uint32(c)+8)
f=as
j=au
goto l
}
k:return 0
x:O= -2
goto y
n:goto C
e:if D==0{g=g-t
h=h-j
E=e
p=j+p
F=R
goto p
}
goto n
m:V=U
W=2
goto B
z:R=t+F
e=j+E
if base.B2i32(an==0)&base.B2i32(uint32(h)<=1073741823)!=0{goto n
}
S=0
T=base.B2i32(f== -3)&base.B2i32(uint32(g)<=uint32(i))|G&base.B2i32(S<=f)
if T!=0{goto F
}
C=S
G:if T!=0{D=C
goto e
}
if f!= -3{D=C
goto e
}
aC=Fn15075(m,b,4096)
a=m.M
aD=m.ExcPending
if aD!=0{goto k
}
if 0<=aC{D=0
goto e
}
U= -4
goto m
F:C=3
goto G
D:Z= -1
goto E
}
func Fn15194(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,c,d,b,s,t,e,k,l,n,h,u,v,i int32
var w,x,y,f,o,j,z,g int32
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
c=r-16
m.G0=c
if l0==0{goto d
}
d= *_i32(a,uint32(l0)+56)
b= *_i32(a,uint32(l0)+60)
if d<b{goto e
}
if b<=0{goto f
}
t=int32(*_u8(a,uint32(l0)+362))
if t&8!=0{goto g
}
e=256
h:if uint32(e)<=uint32(b){goto i
}
k=1
l=int32(uint32(b+k)>>(uint(k)%32))
if e-l<b{goto j
}
n=l+b
k:h=n
l:u= *_i32(a,uint32(l0)+64)
v= *(*int32)(unsafe.Add(a,_consts[98]))
i=m.T0[v].(func(*base.Module,int32,int32)int32)(m,u,h<<2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if i==0{goto m
}
*_i32(a,uint32(l0)+60)=h
*_i32(a,uint32(l0)+64)=i
y= *_i32(a,uint32(l0)+56)
f=y
o=i
n: *_i32(a,uint32(o+f<<2))=l1
*_i32(a,uint32(l0)+56)=f+1
*_i32(a,uint32(l0)+52)=l1
g=f
b:m.G0=c+16
return g
c:base.Wasm_trap_unreachable()
for{}
d:g=0
goto b
i: *_i32(a,uint32(c))=d
j=0
Fn15275(m,l0,1,114,3,j,j,j,d,9744317,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g= -1
goto b
e:s= *_i32(a,uint32(l0)+64)
f=d
o=s
goto n
f:h=10
goto l
g:e=2048
goto h
j:n=e
goto k
a:return 0
m:Fn15273(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g= -1
goto b
}
func Fn15211(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,L,f,c,N,O,y,o,z,p,q,A,B,r,C,s int32
var D,E,h,g,i,F,t,G,j,u,H,I,J,P,v,w int32
var x,K,Q,R,a,k,l,S,n,T,d int32
e=0
L=m.G0
f=L-32
m.G0=f
c= *(*int32)(unsafe.Add(b,uint32(l1)))
if c==e{goto h
}
N=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
if N!=38{goto f
}
O=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
if O!=35{goto f
}
y=c+2
o=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if o==59{goto i
}
if o!=120{goto j
}
E=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
if E==59{goto k
}
h=e
g=E
i=c+3
l:F=255
t=g&F
G=48
if uint32((g-G)&F)<=9{j=t+h<<4-G
goto g
}
if uint32((g-97)&255)<=5{j=h<<4+t-87
goto g
}
if 5<uint32((g-65)&255){goto m
}
j=h<<4+t-55
g:if 1114112<=j{goto n
}
u=j
o:H=i+1
I=int32(*(*uint8)(unsafe.Add(b,uint32(H))))
if I!=59{h=u
g=I
i=H
goto l
}
a=u
k=i+2
c: *(*int32)(unsafe.Add(b,uint32(l1)))=k
if 1114112<=a{goto p
}
if a<=255{goto q
}
if uint32(a-65536)<4294957056{goto r
}
if 8190<=uint32(a-57344){goto d
}
d=a
a:m.G0=f+32
return d
h:d=e
goto a
f:Fn15278(m,l0,8,0)
b=m.M
R=m.ExcPending
if R!=0{goto b
}
d=e
goto a
m:K=0
Fn15278(m,l0,6,K)
b=m.M
Q=m.ExcPending
if Q!=0{goto b
}
a=K
k=i
goto c
e:a=v
k=w+x
goto c
i:v=e
w=1
x=y
goto e
s:J=0
Fn15278(m,l0,7,J)
b=m.M
P=m.ExcPending
if P!=0{goto b
}
v=J
w=0
x=q
goto e
j:z=e
p=o
q=y
t:if 9<uint32((p-48)&255){goto s
}
A=1114112
B=z*10+p&255-48
if A<=B{goto u
}
r=B
v:C=1
s=q+C
D=int32(*(*uint8)(unsafe.Add(b,uint32(s))))
if D!=59{z=r
p=D
q=s
goto t
}
v=r
w=C
x=s
goto e
u:r=A
goto v
k:a=e
k=c+4
goto c
n:u=1114112
goto o
b:return 0
p: *(*int32)(unsafe.Add(b,uint32(f)))=a
l=0
Fn15275(m,l0,1,9,3,l,l,l,a,9732034,f)
b=m.M
S=m.ExcPending
if S!=0{goto b
}
d=l
goto a
d: *(*int32)(unsafe.Add(b,uint32(f)+16))=a
n=0
Fn15275(m,l0,1,9,3,n,n,n,a,9771462,f+16)
b=m.M
T=m.ExcPending
if T!=0{goto b
}
d=n
goto a
q:if 31<a{goto w
}
if 13<uint32(a){goto d
}
if int32(1)<<(uint(a)%32)&9728==0{goto d
}
d=a
goto a
w:d=a
goto a
r:d=a
goto a
}
func Fn15647(m*base.Module)int32{a:=m.M
var t,u,b,v,i,w,j,x,f,y,k,l,c,z,g,n int32
var A,o,B,C,p,D,E,q,F,d,G,h,H int32
var e,r,s int64
Fn15344(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[1]))
b=m.T0[u].(func(*base.Module,int32)int32)(m,520)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto d
}
e:return 0
a:return 0
d:base.MemoryFill(m,b,int32(0),int32(520))
i=Fn15095(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+296)=i
if i==0{goto b
}
j= *_i32(a,uint32(b))
if j==0{goto f
}
k=j
g:l=0
base.MemoryFill(m,k,l,int32(128))
c= *_i32(a,uint32(b))
if c==l{goto c
}
z= *_i32(a,uint32(c)+108)
if z!=0{goto c
}
*_i32(a,uint32(c))=10319
e=0
*_i64(a,uint32(c)+4)=e
*_i64(a,uint32(c)+12)=e
g=0
*_i32(a,uint32(c)+96)=g
*_i32(a,uint32(c)+20)=10324
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+32)=e
*_i32(a,uint32(c)+40)=g
*_i32(a,uint32(c)+100)=10340
*_i32(a,uint32(c)+68)=10336
*_i32(a,uint32(c)+64)=g
*_i32(a,uint32(c)+60)=10334
*_i32(a,uint32(c)+56)=10333
*_i32(a,uint32(c)+52)=10332
*_i32(a,uint32(c)+48)=10331
*_i32(a,uint32(c)+44)=10330
*_i64(a,uint32(c)+104)=4294967296
n=10317
*_i32(a,uint32(c)+92)=n
*_i32(a,uint32(c)+88)=n
*_i32(a,uint32(c)+84)=10316
*_i32(a,uint32(c)+80)=10338
*_i32(a,uint32(c)+76)=10337
*_i32(a,uint32(c)+72)=10349
c: *_i32(a,uint32(b)+4)=b
A= *(*int32)(unsafe.Add(a,_consts[1]))
o=m.T0[A].(func(*base.Module,int32)int32)(m,4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+48)=o
if o==0{goto b
}
*_i32(a,uint32(b)+44)=1
r=0
*_i64(a,uint32(b)+36)=r
*_i32(a,uint32(b)+172)=0
*_i32(a,uint32(b)+28)= -1
*_i64(a,uint32(b)+20)=r
C= *(*int32)(unsafe.Add(a,_consts[1]))
p=m.T0[C].(func(*base.Module,int32)int32)(m,40)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+64)=p
if p==0{goto b
}
*_i32(a,uint32(b)+60)=10
*_i64(a,uint32(b)+52)=0
E= *(*int32)(unsafe.Add(a,_consts[1]))
q=m.T0[E].(func(*base.Module,int32)int32)(m,40)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+196)=q
if q==0{goto b
}
*_i32(a,uint32(b)+192)=10
s=0
*_i64(a,uint32(b)+184)=s
d=0
*_i32(a,uint32(b)+460)=d
*_i64(a,uint32(b)+452)=s
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=4294967296
*_i32(a,uint32(b)+116)=10314
*_i32(a,uint32(b)+112)=10315
*_i32(a,uint32(b)+284)=d
*_i32(a,uint32(b)+204)=d
G= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(b)+136)=2
*_i32(a,uint32(b)+32)=1
*_i32(a,uint32(b)+208)=G
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+68)=d
*_i32(a,uint32(b)+108)=b
h=b+72
if h!=0{goto h
}
i:return b
b:Fn15304(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto e
f:x= *(*int32)(unsafe.Add(a,_consts[1]))
f=m.T0[x].(func(*base.Module,int32)int32)(m,128)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b))=f
if f==0{goto b
}
k=f
goto g
h: *_i32(a,uint32(h)+8)=0
*_i64(a,uint32(h))=0
goto i
}
func Fn16239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,S,T,U,j,V,W,e,X,s,Y,Z,t,aa,k,b int32
var i,u,ab,ac,v,ad,w,o,x,ae,y,z,af,ag,A,ah int32
var ai,B,aj,ak,C,al,D,am,an,ao,ap,aq,ar,l,as,E int32
var at,c,au,av,aw,p,ax,F,ay,az,g,aA,aB,aC,aD,aE int32
var aF,q,aG,aH,h,G,H,aI,I,aJ,aK,aL,n,J,aM,K int32
var r,L,aN,N,O,aO,aP,P,aQ,aR,Q,aS,aT,R,aU,aV int32
var aW,aX,aY,aZ,d int32
f=0
S=m.G0
T=m.G4
if S-T<65536{goto g
}
U=m.G0
j=U-16
m.G0=j
if l1==0{goto h
}
Fn15344(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if l0==0{goto i
}
t=Fn16181(m,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if t==0{d=f
goto c
}
k=l0
b=t
i=f
j:u= *_i32(a,uint32(k)+212)
Fn16240(m,b,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(k)+212)=u
ac= *_i32(a,uint32(b)+8)
if ac!=0{goto k
}
ap= *_i32(a,uint32(b))
aq=int32(*_u8(a,uint32(ap)))
if aq!=0{goto l
}
l= *_i32(a,uint32(b)+32)
as= *_i32(a,uint32(l))
if as<2{goto e
}
E= *_i32(a,uint32(l)+12)
if E<0{goto e
}
at= *_i32(a,uint32(l)+8)
c=at+E*40
au=m.G0
av=m.G4
if au-av<65536{goto m
}
aw=m.G0
m.G0=aw-32
p= *_i32(a,uint32(b)+32)
ax= *_i32(a,uint32(c))
switch ax-10{case 0:goto n
case 1:goto d
default:}
b:h= *_i32(a,uint32(b)+12)
if h!=0{goto o
}
p:H= *_i32(a,uint32(c)+4)
if H!= -1{goto q
}
r:I= *_i32(a,uint32(c)+8)
if I!= -1{goto s
}
t:if h==0{goto d
}
aK= *_i32(a,uint32(h)+212)
*_i32(a,uint32(h)+212)=aK-1
d:aL=m.G0
m.G0=aL+32
*_i32(a,uint32(k)+212)=u
e: *_i32(a,uint32(b)+32)=0
n=l
u:J= *_i32(a,uint32(b)+28)
if J!=0{goto v
}
w:R= *_i32(a,uint32(b)+32)
if R!=0{goto x
}
y:aV= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[aV].(func(*base.Module,int32))(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if i!=0{goto z
}
f:if n==0{d=0
goto c
}
aY=Fn15578(m,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(n)+16)=aY
d=n
c:m.G0=j+16
return d
g:base.Wasm_trap_unreachable()
for{}
h:d=f
goto c
a:return 0
i:W= *(*int32)(unsafe.Add(a,_consts[1]))
e=m.T0[W].(func(*base.Module,int32)int32)(m,216)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if e==0{d=f
goto c
}
base.MemoryFill(m,e,int32(0),int32(216))
*_i64(a,uint32(e)+68)= -1
s=Fn16181(m,l1,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if s!=0{goto A
}
Fn16180(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=f
goto c
A:k=e
b=s
i=e
goto j
k:v= *_i32(a,uint32(b)+28)
if v!=0{goto B
}
C:C= *_i32(a,uint32(b)+32)
if C!=0{goto D
}
E:D=0
am= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[am].(func(*base.Module,int32))(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if i==0{d=D
goto c
}
Fn16180(m,i)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=D
goto c
B:ad= *_i32(a,uint32(b)+20)
if 0<ad{goto F
}
B=v
G:aj= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[aj].(func(*base.Module,int32))(m,B)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto C
F:w=0
o=w
x=w
H:ae= *_i32(a,uint32(b)+28)
y= *_i32(a,uint32(ae+o))
z= *_i32(a,uint32(b)+12)
if z!=0{goto I
}
Fn16142(m,y)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
J:A=x+1
ah= *_i32(a,uint32(b)+20)
if A<ah{o=o+4
x=A
goto H
}
ai= *_i32(a,uint32(b)+28)
B=ai
goto G
I:Fn16146(m,z,y)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto J
D:Fn16141(m,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto E
l: *_i32(a,uint32(j))=8738576
Fn16140(m,b,7,9742251,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
n=f
goto u
m:base.Wasm_trap_unreachable()
for{}
n:F= *_i32(a,uint32(c)+4)
if F== -1{goto b
}
ay= *_i32(a,uint32(c)+8)
if ay!= -1{goto b
}
az= *_i32(a,uint32(p)+8)
g=az+F*40
aA= *_i32(a,uint32(g))
if aA!=10{goto b
}
aB= *_i32(a,uint32(g)+12)
if aB!=6{goto b
}
aC= *_i32(a,uint32(g)+8)
if aC!= -1{goto b
}
aD= *_i32(a,uint32(g)+16)
if aD!=1{goto b
}
aE= *_i32(a,uint32(g)+20)
if aE!=0{goto b
}
aF= *_i32(a,uint32(c)+12)
q=aF-4
if 9<uint32(q){goto b
}
if int32(base.Ui32(int32(519))>>(uint(q)%32))&1==0{goto b
}
aG=int32(*_u8(a,uint32(q)+uint32(_consts[100])))
*_i32(a,uint32(c)+12)=aG
aH= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+4)=aH
goto b
o:G= *_i32(a,uint32(h)+212)
if 4999<G{goto d
}
*_i32(a,uint32(h)+212)=G+1
goto p
q:aI= *_i32(a,uint32(p)+8)
Fn16241(m,b,aI+H*40)
a=m.M
goto r
s:aJ= *_i32(a,uint32(p)+8)
Fn16241(m,b,aJ+I*40)
a=m.M
goto t
v:aM= *_i32(a,uint32(b)+20)
if 0<aM{goto K
}
Q=J
L:aS= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[aS].(func(*base.Module,int32))(m,Q)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto w
K:K=0
r=K
L=K
M:aN= *_i32(a,uint32(b)+28)
N= *_i32(a,uint32(aN+r))
O= *_i32(a,uint32(b)+12)
if O!=0{goto N
}
Fn16142(m,N)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
O:P=L+1
aQ= *_i32(a,uint32(b)+20)
if P<aQ{r=r+4
L=P
goto M
}
aR= *_i32(a,uint32(b)+28)
Q=aR
goto L
N:Fn16146(m,O,N)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto O
x:Fn16141(m,R)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto y
z:Fn16180(m,i)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto f
goto f
}
func Fn16583(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var g,o,p,h,q,i,e,b,r,c,j,s,k,d,l,t int32
var u,v,w,x,n,y,f,z int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,P,Q int64
var R,S,T int64
g=0
if 65536<=uint32(l6){goto e
}
if l7!=0{goto f
}
i=0
g:e=l4+i- -64
b=Fn18826(m,e,9133275,468)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{f=g
goto d
}
if l4!=0{goto h
}
i:c=l4+b
A= *_i64(a,uint32(l0)+284)
*_i64(a,uint32(c)+24)=A
B= *_i64(a,uint32(l0)+276)
*_i64(a,uint32(c)+16)=B
C= *_i64(a,uint32(l0)+268)
*_i64(a,uint32(c)+8)=C
D= *_i64(a,uint32(l0)+260)
*_i64(a,uint32(c))=D
E= *_i64(a,uint32(l0)+228)
*_i64(a,uint32(c+32))=E
F= *_i64(a,uint32(l0)+236)
*_i64(a,uint32(c+40))=F
G= *_i64(a,uint32(l0)+244)
*_i64(a,uint32(c+48))=G
H= *_i64(a,uint32(l0)+252)
*_i64(a,uint32(c+56))=H
if l7==0{goto c
}
j=8
s=l6<<(uint(j)%32)|int32(uint32(l6&65280)>>(uint(j)%32))
*_u16(a,uint32(c- -64))=uint16(s)
if l5|l6==0{goto c
}
if l6==0{goto c
}
base.MemoryCopy(m,c+66,l5,l6)
c:I= *_i64(a,uint32(b))
k=b+7
J= *_i64(a,uint32(k))
if I^7359009808620022883|(J^7234303221339941222)==0{goto b
}
K= *_i64(a,uint32(b))
L= *_i64(a,uint32(k))
if K^7359007571227862387|(L^7234303221339941222)==0{goto b
}
N= *_i64(a,uint32(b))
O= *_i64(a,uint32(b+5))
if N^8295756293687435629|(O^8387235652276789362)==0{goto b
}
P= *_i64(a,uint32(b))
Q= *_i64(a,uint32(b+8))
R= *_i64(a,uint32(b+14))
if P^7234298801751881829|(Q^2338042707385085216)|(R^8387235652276789362)==0{goto b
}
S= *_i64(a,uint32(b))
T= *_i64(a,uint32(b+5))
if S^7021244194802460011|(T^7957695011080990840)==0{goto b
}
d=0
l= *_i32(a,uint32(l0)+1896)
t= *_i32(a,uint32(l)+4)
u=Fn16580(m,l0,b,e,d,d,d,d,d,d,l+72,t,l1,l2,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=u
d:Fn18831(m,b,e,9133275,528)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return f
e:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9133275,454,8804094)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=0
Fn17930(m,20,524550,h,h)
a=m.M
q=m.ExcPending
if q==0{return 0
}
a:return 0
f:i=l6+2
goto g
h:base.MemoryCopy(m,b,l3,l4)
goto i
b:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9133275,526,8804094)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n=0
Fn17930(m,20,367,n,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=g
goto d
}
func Fn16644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,b,l,D,s,E,F,t,G,n,H,I,J,K,o,L int32
var p,N,O,P,u,Q,j,e,v,R,w,S,k,f,T,d int32
var g,U,c,h,V,i,W,q,X,x,Y,y,Z,aa,z,ab int32
var r,ac,A int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,B,an,ao int64
C=m.G0
b=C-176
m.G0=b
*_i32(a,uint32(b)+28)=1
l=Fn18080(m,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
s= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(s))
F= *_i32(a,uint32(s)+672)
t=Fn18405(m,E,9286641,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=Fn18401(m,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn18407(m,t)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if n==0{goto c
}
p=Fn18082(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if p<=0{goto d
}
j=b+32
*_i64(a,uint32(j)+12)= -4294967292
*_i32(a,uint32(j)+8)=b+28
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=8972887
e=b+8
v=0
if l==v{w=v
goto e
}
R=Fn37997(m,l)
a=m.M
w=R
e: *_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=w
*_i32(a,uint32(e)+8)=l
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8464842
S= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=S
ad= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=ad
ae= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=ae
k=b+72
if l3!=0{goto f
}
d=k
g:if l2!=0{goto h
}
c=d
i:h=b+8
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=6
*_i32(a,uint32(h)+8)=24122146
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=8427316
V= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+16)=V
aj= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=aj
ak= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c))=ak
i=b+8
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=7
*_i32(a,uint32(i)+8)=24122165
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=8799992
W= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+36)=W
al= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+28)=al
am= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+20)=am
q=b+8
*_i32(a,uint32(q)+16)=0
B=0
*_i64(a,uint32(q)+8)=B
*_i64(a,uint32(q))=B
X= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+56)=X
an= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+48)=an
ao= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+40)=ao
x=Fn18403(m,n,l5,p,b+32)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
y=base.B2i32(0<x)
if 0<x{r=y
goto b
}
Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9133211,224,8510561)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
z=0
Fn16899(m,l0,80,786691,z,z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
r=y
b:Fn18402(m,n)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
A=r
j:m.G0=b+176
return A
a:return 0
c:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9133211,190,8510561)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o=0
Fn16899(m,l0,80,786691,o,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
A=o
goto j
d:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9133211,197,8510561)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
u=0
Fn16899(m,l0,80,786691,u,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r=0
goto b
f:f=b+8
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=l4
*_i32(a,uint32(f)+8)=l3
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=24122142
T= *_i32(a,uint32(b)+24)
*_i32(a,uint32(k)+16)=T
af= *_i64(a,uint32(b)+16)
*_i64(a,uint32(k)+8)=af
ag= *_i64(a,uint32(b)+8)
*_i64(a,uint32(k))=ag
d=b+92
goto g
h:g=b+8
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=p
*_i32(a,uint32(g)+8)=l2
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=8498039
U= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+16)=U
ah= *_i64(a,uint32(b)+16)
*_i64(a,uint32(d)+8)=ah
ai= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d))=ai
c=d+20
goto i
}
func Fn16796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,ag,c,ah,ai,aj,ak,H,I,J,e,al,am,an,K,h int32
var p,q,ao,ap,aq,i,ar,as,r,at,s,au,av,aw,x,L int32
var ax,N,f,d,ay,y,j,t,az,aA,aB,g,O,aC,z,P int32
var aD,Q,R,aE,k,l,aF,aG,S,T,aH,aI,aJ,aK,U,A int32
var V,aL,B,u,W,X,Y,aM,v,Z,aN,aa,n,C,aO,aP int32
var aQ,ab,D,E,aR,F,ac,aS,ad,G,aT,aU,aV,o,aW,ae int32
var aX,aY,aZ,a0,af,a1,a2,w int32
b=0
ag=m.G0
c=ag-16
m.G0=c
*_i32(a,uint32(c)+12)=b
ah= *_i32(a,uint32(l0)+12)
ai= *_i32(a,uint32(ah)+116)
aj= *_i32(a,uint32(ai)+40)
if l0==b{f=b
goto b
}
ak= *_i32(a,uint32(l0))
if ak!=0{f=b
goto b
}
H= *_i32(a,uint32(l0)+1000)
if H==0{goto o
}
e=H
p:al=Fn16615(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{f=b
goto b
}
if e==0{goto q
}
an= *_i32(a,uint32(e))
K=an
r:if K<=0{f=b
goto b
}
h=0
p=b
s:q=0
if e==q{i=q
goto g
}
if h<0{i=q
goto g
}
ao= *_i32(a,uint32(e))
if ao<=h{i=q
goto g
}
ap= *_i32(a,uint32(e)+4)
aq= *_i32(a,uint32(ap+h<<2))
i=aq
g:ar=Fn16617(m,l0,i,65537,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{x=p
goto j
}
if p!=0{s=p
goto k
}
r=Fn19435(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if r!=0{goto t
}
u:if r!=0{s=r
goto k
}
d=0
l:if d==0{goto v
}
ay= *_i32(a,uint32(d))
y=ay
w:if y<=0{goto m
}
j=b
x:t=0
if d==t{g=t
goto h
}
if j<0{g=t
goto h
}
az= *_i32(a,uint32(d))
if az<=j{g=t
goto h
}
aA= *_i32(a,uint32(d)+4)
aB= *_i32(a,uint32(aA+j<<2))
g=aB
h:if aj&8!=0{goto y
}
aC= *_i32(a,uint32(g)+32)
z=base.B2i32(771<aC)
z:P= *_i32(a,uint32(g)+16)
aD= *_i32(a,uint32(g)+20)
if l1==0{goto A
}
B:Q=base.B2i32(P&132|aD&8!=0)
if(Q|z)&base.B2i32(l1==1)!=0{goto i
}
if Q&base.B2i32(l1==2)!=0{goto i
}
R=j+1
if y==R{goto m
}
j=R
goto x
d:m.G0=c+16
return w
m:Fn19439(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
w=b
goto d
b:d=f
goto l
o:I= *_i32(a,uint32(l0)+4)
if I==0{f=b
goto b
}
J= *_i32(a,uint32(I)+8)
if J==0{f=b
goto b
}
e=J
goto p
a:return 0
q:K= -1
goto r
C:f=x
goto b
j:L=h+1
if e==0{goto D
}
ax= *_i32(a,uint32(e))
N=ax
E:if L<N{h=L
p=x
goto s
}
goto C
k:au=Fn19448(m,s,i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{x=s
goto j
}
Fn19439(m,s)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=0
goto l
t: *_i32(a,uint32(r)+24)=10599
goto u
D:N= -1
goto E
v:y= -1
goto w
F:Fn19439(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
k=c+12
l=c+8
aF= *_i32(a,uint32(l0)+1784)
aG=int32(*_u16(a,uint32(aF)+18))
switch aG&3-1{case 0:goto G
case 1:goto H
case 2:goto I
default:}
S= *_i32(a,uint32(l0)+2160)
if S==0{goto J
}
*_i32(a,uint32(k))=S
aJ= *_i32(a,uint32(l0)+2156)
*_i32(a,uint32(l))=aJ
e:aK= *_i32(a,uint32(c)+8)
if aK==0{w=b
goto d
}
U=0
A=U
V=U
K:aL= *_i32(a,uint32(c)+12)
B=int32(*_u16(a,uint32(aL+A)))
u=0
*_i32(a,uint32(c)+4)=u
W=c+4
X= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(X)+980)
if Y==u{n=u
goto n
}
aM= *_i32(a,uint32(X)+976)
v=aM
Z=Y
L:aN=int32(*_u16(a,uint32(v+16)))
if B!=aN{goto M
}
n=v
n:if n==0{goto N
}
C=0
aO= *_i32(a,uint32(l0)+12)
aP= *_i32(a,uint32(aO)+116)
aQ= *_i32(a,uint32(aP)+40)
ab=n+aQ&8
D= *_i32(a,uint32(ab)+20)
if D<C{o=C
goto f
}
E= *_i32(a,uint32(ab)+24)
if E<0{o=C
goto f
}
if E!=0{goto O
}
F=1
P:if D!=0{goto Q
}
G=F
R:aT= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(aT)+116)
aV=int32(*_u8(a,uint32(aU)+40))
if aV&8!=0{o=G
goto f
}
o=G
f:if W!=0{goto S
}
T:if o==0{goto c
}
aW= *_i32(a,uint32(c)+4)
ae=int32(*_u16(a,uint32(aW)+16))
if l1==0{goto U
}
if 255<uint32(ae&65535){goto c
}
aZ=Fn16596(m,l0,B,131076)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto c
}
V:w=1
goto d
y:O= *_i32(a,uint32(g)+40)
z=base.B2i32(O!=256)&base.B2i32(O<65277)
goto z
i:goto F
A:if(base.B2i32(P&258!=0)|z)&1!=0{goto i
}
goto B
H: *_i32(a,uint32(k))=24119626
*_i32(a,uint32(l))=1
goto e
G: *_i32(a,uint32(k))=24119624
*_i32(a,uint32(l))=1
goto e
I: *_i32(a,uint32(k))=24119624
*_i32(a,uint32(l))=2
goto e
J:T= *_i32(a,uint32(l0)+4)
aH= *_i32(a,uint32(T)+400)
*_i32(a,uint32(k))=aH
aI= *_i32(a,uint32(T)+396)
*_i32(a,uint32(l))=aI
goto e
W:w=b
goto d
c:af=V+1
a1= *_i32(a,uint32(c)+8)
if uint32(af)<uint32(a1){A=A+2
V=af
goto K
}
goto W
M:aa=Z-1
if aa!=0{v=v+40
Z=aa
goto L
}
n=u
goto n
N:o=0
goto f
O:aR=Fn16941(m,l0,l2,E)
a=m.M
F=base.B2i32(aR<=0)
goto P
Q:ac=0
aS=Fn16941(m,l0,l3,D)
a=m.M
if ac<=aS{goto X
}
ad=ac
Y:G=ad
goto R
X:ad=F
goto Y
S: *_i32(a,uint32(W))=n
goto T
U:if ae&65280!=256{goto c
}
aX=Fn16596(m,l0,B,131076)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto V
}
goto c
goto c
}
func Fn17302(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,O,b,P,Q,h,i,j,z,e,k,l,A,R,n,S int32
var o,B,C,D,T,E,f,g,p,q,r,s,F,t,d,u int32
var v,c,w,G,H,U,V,W,X,x,I,J,K,Y,L,N int32
y=0
O=m.G0
b=O-16
m.G0=b
P=Fn17313(m,l0,l1)
a=m.M
Q=m.ExcPending
if Q!=0{return 0
}
if P!=0{h=int32(1)<<(uint(l4)%32)
if uint32(l4)<=3{if l1<=0{}else{i=l2
j=y
for{z=0
e=i
k=l3
l=z
A=z
for{R= *_i32(a,uint32(e))
if k!=0{n=0
}else{n= -1
}
*_i32(a,uint32(b)+12)=n
S= *_i32(a,uint32(e+4))
if l|1==l3{o= -1
}else{o=0
}
*_i32(a,uint32(b)+12)=o
B=S&o|(R&n|A)
C=2
D=l+C
if D!=h{e=e+8
k=k-C
l=D
A=B
continue
}
break
break
}
T= *_i32(a,uint32(l0))
*_i32(a,uint32(T+j<<2))=B
E=j+1
if E!=l1{i=i+h<<2
j=E
continue
}
break
break
}
}
}else{if l1<=0{}else{f=l4-2
g=l3>>(uint(f)%32)
if g!=0{p=0
}else{p= -1
}
if g==3{q= -1
}else{q=0
}
if g==2{r= -1
}else{r=0
}
if g==1{s= -1
}else{s=0
}
F=1
t=F<<(uint(f)%32)
d=2
u=l2
v=y
for{c=u
w=(t-F)&l3
G=0
H=t
for{U= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=p
V= *_i32(a,uint32(c+t<<(uint(d)%32)))
*_i32(a,uint32(b)+12)=s
W= *_i32(a,uint32(c+d<<(uint(f)%32)<<(uint(d)%32)))
*_i32(a,uint32(b)+12)=r
X= *_i32(a,uint32(c+int32(3)<<(uint(f)%32)<<(uint(d)%32)))
*_i32(a,uint32(b)+12)=q
if w!=0{x=0
}else{x= -1
}
*_i32(a,uint32(b)+12)=x
I=x&(X&q|(W&r|(s&V|U&p)))|G
J=1
K=H-J
if K!=0{c=c+4
w=w-J
G=I
H=K
continue
}
break
break
}
Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y+v<<2))=I
L=v+1
if L!=l1{u=u+h<<(uint(d)%32)
v=L
continue
}
break
break
}
}
}
*_i32(a,uint32(l0)+4)=l1
N=1
}else{N=0
}
m.G0=b+16
return N
}
func Fn17620(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,V,y,g,z,W,e,b,r,X,A,h,B,i,Y,Z int32
var aa,j,C,ab,s,D,ac,E,ad,ae,F,af,G,t,ag,H int32
var u,ah,I,J,c,K,k,ai,aj,ak,l,n,al,L,am,o int32
var an,ao,ap,p,N,aq,O,v,P,ar,Q,f,as,R,S,at int32
var au,T,av,aw,d,q,ax,U,ay,az,aA,aB,aC,w int32
x=0
V=m.G0
y=16
g=V-y
m.G0=g
*_i32(a,uint32(g)+12)=x
z= -1
W=m.G0
e=W-y
m.G0=e
*_i32(a,uint32(e)+12)=x
b=g+12
if b!=0{goto j
}
u=1
k:if l0==0{goto l
}
ah= *_i32(a,uint32(l0))
I=ah
m:if I<=0{goto n
}
J=2
c=0
o:if b!=0{goto p
}
o=0
if l0==o{p=o
goto c
}
if c<0{p=o
goto c
}
an= *_i32(a,uint32(l0))
if an<=c{p=o
goto c
}
ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(ao+c<<2))
p=ap
c:N=Fn17617(m,p,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if N== -1{goto d
}
O=N
q:v=O+J+2
P=c+1
if l0==0{goto r
}
ar= *_i32(a,uint32(l0))
Q=ar
s:if P<Q{J=v
c=P
goto o
}
if 65535<uint32(v){goto d
}
f=v
t:if b==0{d=f
goto b
}
as= *_i32(a,uint32(b))
R=f-2
S=8
at=R<<(uint(S)%32)|int32(uint32(R&65280)>>(uint(S)%32))
*_u16(a,uint32(as))=uint16(at)
if u==0{d=f
goto b
}
au= *_i32(a,uint32(b))
*_i32(a,uint32(b))=au+f
d=f
b:m.G0=e+16
if d== -1{w=z
goto g
}
q=Fn17054(m,4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
U= *_i32(a,uint32(g)+12)
if q==0{goto u
}
Fn17053(m,q,U,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=Fn17107(m,q,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17052(m,q)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
w=aA
g:m.G0=g+16
return w
j:r= *_i32(a,uint32(b))
if r!=0{H=r
goto h
}
if l0==0{goto v
}
X= *_i32(a,uint32(l0))
A=X
w:if A<=0{goto x
}
h=0
B=2
y:i=0
if l0==i{j=i
goto e
}
if h<0{j=i
goto e
}
Y= *_i32(a,uint32(l0))
if Y<=h{j=i
goto e
}
Z= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(Z+h<<2))
j=aa
e:C=Fn17617(m,j,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if C== -1{goto z
}
s=C+B+2
D=h+1
if l0==0{goto A
}
ac= *_i32(a,uint32(l0))
E=ac
B:if D<E{h=D
B=s
goto y
}
if uint32(s)<65536{G=s
goto i
}
z:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9122469,328,9182811)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
F=0
Fn17930(m,50,105,F,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d= -1
goto b
h: *_i32(a,uint32(e)+12)=H+2
u=base.B2i32(r!=0)
goto k
i:t=Fn18826(m,G,9122469,331)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b))=t
if t!=0{H=t
goto h
}
d= -1
goto b
v:A= -1
goto w
x:G=2
goto i
a:return 0
A:E= -1
goto B
d:T= -1
if u!=0{d=T
goto b
}
av= *_i32(a,uint32(b))
Fn18829(m,av,9122469,366)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b))=0
d=T
goto b
l:I= -1
goto m
n:f=2
goto t
p:K= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+12)=K+2
k=0
if l0==k{l=k
goto f
}
if c<0{l=k
goto f
}
ai= *_i32(a,uint32(l0))
if ai<=c{l=k
goto f
}
aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(aj+c<<2))
l=ak
f:n=Fn17617(m,l,e+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if n== -1{goto d
}
L=8
am=n<<(uint(L)%32)|int32(uint32(n&65280)>>(uint(L)%32))
*_u16(a,uint32(K))=uint16(am)
O=n
goto q
r:Q= -1
goto s
u:Fn18829(m,U,9122469,402)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
w=z
goto g
}
func Fn17834(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,P,Q,R,S,T,U,V,v,W,X,k,Y,b,w,Z int32
var x,aa,e,ab,f,ac,h,ad,y,ae,z,af,ag,g,A,ah int32
var ai,aj,ak,l,B,C,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,D,aE,E,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,F,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,d,G,a3,H,n,a4,i,I,j,o,p int32
var J,K,a5,a6,q,r,s,L,a7,a8,t,a9,ba,N,O,bb int32
var u,bc int32
c=0
P=m.G0
Q=m.G4
if P-Q<65536{goto j
}
R=m.G0
m.G0=R-32
S=Fn17777(m,l0,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto k
}
if l4!=0{b=l4
w=c
goto d
}
X= *_i32(a,uint32(l0)+104)
k=Fn17281(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if k!=0{b=k
w=k
goto d
}
u=0
e:bc=m.G0
m.G0=bc+32
return u
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9127565,511,8586075)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
v=0
Fn17930(m,16,106,v,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
u=0
goto e
d:Fn17286(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
x=Fn17288(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=Fn17288(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f=Fn17288(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=Fn17288(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if h==0{d=c
goto b
}
y= *_i32(a,uint32(l1)+16)
ae= *_i32(a,uint32(l0))
z= *_i32(a,uint32(ae)+148)
if z==0{goto l
}
af=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,x,y,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{d=c
goto b
}
g=x
m:A=0
ah= *_i32(a,uint32(g)+4)
if ah!=1{l=A
goto f
}
ai= *_i32(a,uint32(g))
aj= *_i32(a,uint32(ai))
if aj!=1{l=A
goto f
}
ak= *_i32(a,uint32(g)+12)
l=base.B2i32(ak==0)
f:B= *_i32(a,uint32(l0))
if l!=0{goto n
}
az= *_i32(a,uint32(B)+140)
aA=m.T0[az].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,g,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto o
}
E= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(E)+144)
if aF==0{goto p
}
aJ= *_i32(a,uint32(l0)+40)
aK=Fn17360(m,f,e,aJ,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{d=c
goto b
}
q:if l2!=0{goto r
}
s:if l3==0{goto c
}
F= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(F)+144)
if aR==0{goto t
}
aV= *_i32(a,uint32(l0)+40)
aW=Fn17359(m,h,f,e,aV,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{d=c
goto b
}
u:aY= *_i32(a,uint32(l1)+12)
aZ= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(aZ)+128)
a1=m.T0[a0].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l3,aY,h,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{d=c
goto b
}
c:d=1
b:if b!=0{goto v
}
g:Fn17285(m,w)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
u=d
goto e
l:g=y
goto m
n:C= *_i32(a,uint32(B)+148)
if C!=0{goto w
}
if l2!=0{goto x
}
y:if l3==0{goto c
}
aw= *_i32(a,uint32(l1)+12)
ax=Fn17312(m,l3,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto c
}
d=c
goto b
w:if l2!=0{goto z
}
A:if l3==0{goto c
}
ao= *_i32(a,uint32(l1)+12)
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+148)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l3,ao,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto c
}
d=c
goto b
z:al= *_i32(a,uint32(l1)+8)
am=m.T0[C].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l2,al,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{d=c
goto b
}
goto A
x:at= *_i32(a,uint32(l1)+8)
au=Fn17312(m,l2,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{d=c
goto b
}
goto y
o:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9127565,561,8586075)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
D=0
Fn17930(m,16,524291,D,D)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
d=c
goto b
p:aG= *_i32(a,uint32(E)+132)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,e,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto q
}
d=c
goto b
r:aM= *_i32(a,uint32(l1)+8)
aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(aN)+128)
aP=m.T0[aO].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l2,aM,f,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{d=c
goto b
}
goto s
t:aS= *_i32(a,uint32(F)+128)
aT=m.T0[aS].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,h,f,e,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto u
}
d=c
goto b
v:G= *_i32(a,uint32(b)+36)
if G!=0{goto B
}
a3= *_i32(a,uint32(b)+24)
H=a3-1
*_i32(a,uint32(b)+24)=H
n= *_i32(a,uint32(b)+32)
a4= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(a4+H<<2))
if uint32(n)<=uint32(i){goto h
}
I= *_i32(a,uint32(b)+12)
j=n-i
*_i32(a,uint32(b)+12)=I-j
o=1
p=(I-o)&15
if j&o==0{q=j
r=p
goto i
}
J=1
K=j-J
if p!=0{q=K
r=p-J
goto i
}
a5= *_i32(a,uint32(b)+4)
a6= *_i32(a,uint32(a5)+320)
*_i32(a,uint32(b)+4)=a6
q=K
r=15
i:if n==i+o{goto h
}
s=r
L=q
C:if s==0{goto D
}
t=s-1
E:if t!=0{goto F
}
a9= *_i32(a,uint32(b)+4)
ba= *_i32(a,uint32(a9)+320)
*_i32(a,uint32(b)+4)=ba
N=15
G:O=L-2
if O!=0{s=N
L=O
goto C
}
h: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=i
goto g
B: *_i32(a,uint32(b)+36)=G-1
goto g
D:a7= *_i32(a,uint32(b)+4)
a8= *_i32(a,uint32(a7)+320)
*_i32(a,uint32(b)+4)=a8
t=15
goto E
F:N=t-1
goto G
}
func Fn19988(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var u,I,b,i,v,w,l,J,K,x,L,n,y,N,O,o int32
var e,P,Q,R,S,T,U,V,W,X,d,Y,Z,aa,ab,ac int32
var z,ad,ae,A,af,B,f,p,j,ag,ah,ai,c,aj,C,g int32
var k,ak,al,am,h,an,ao,ap,aq,ar,D,as,E,F,G,at int32
var H,au,av,q,aw,ax,ay,r,az,aA,aB,s,aC,t int32
_=aq
u=0
I=m.G0
b=I-16
m.G0=b
i= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=u
v=1048576
if v<=l2{goto h
}
w=l2
i:l=b+8
if l==0{goto j
}
n=0
y=Fn17078(m,l,b+12,w,24362968,l4,l5,l6,l7,n,n,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if y<=0{goto k
}
l:o=y
m:if o<=0{t=o
goto e
}
e= *_i32(a,uint32(l0))
if e!=0{goto n
}
o:W=Fn19986(m,b+4,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d= *_i32(a,uint32(b)+4)
if W==0{goto f
}
Y= *_i32(a,uint32(d)+8)
Z= *_i32(a,uint32(b)+12)
aa=Fn17402(m,Y,Z-i)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto b
}
ac= *_i32(a,uint32(b)+12)
z=ac-i
if z!=0{goto p
}
q:A= *_i32(a,uint32(b)+8)
if A==0{goto r
}
af= *_i32(a,uint32(A))
B=af
s:if 0<B{goto t
}
u:au=Fn19989(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto f
}
q= *_i32(a,uint32(b)+8)
if q!=0{goto v
}
w:Fn19451(m,q,12274)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0))=d
*_i32(a,uint32(d)+4)=0
ax= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1))=ax
t=1
e:m.G0=b+16
return t
h:w=v
goto i
j:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9133343,140,8709878)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
x=0
Fn17930(m,13,786690,x,x)
a=m.M
L=m.ExcPending
if L==0{o=0
goto m
}
a:return 0
k:Fn17098(m,l,24362968)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto l
n:P= *_i32(a,uint32(e)+8)
Fn17401(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(e))
Fn19451(m,R,12010)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(e)+12)
Fn18829(m,T,9131762,126)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn18829(m,e,9131762,127)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0))=0
goto o
g:r= *_i32(a,uint32(b)+8)
if r!=0{goto x
}
y:Fn19451(m,r,12275)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9131762,210,8821417)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
s=0
Fn17930(m,13,524554,s,s)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
t=s
goto e
b:Fn17094(m,d,24362904)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto g
f:if d==0{goto g
}
goto b
p:ad= *_i32(a,uint32(d)+8)
ae= *_i32(a,uint32(ad)+4)
base.MemoryCopy(m,ae,i,z)
goto q
r:B= -1
goto s
t:f=0
z:p= *_i32(a,uint32(b)+8)
j=0
if p==j{c=j
goto c
}
if f<0{c=j
goto c
}
ag= *_i32(a,uint32(p))
if ag<=f{c=j
goto c
}
ah= *_i32(a,uint32(p)+4)
ai= *_i32(a,uint32(ah+f<<2))
c=ai
c:if c==0{goto A
}
aj= *_i32(a,uint32(c))
C=aj
B:if 0<C{goto C
}
D:F=f+1
G= *_i32(a,uint32(b)+8)
if G==0{goto E
}
at= *_i32(a,uint32(G))
H=at
F:if F<H{f=F
goto z
}
goto u
A:C= -1
goto B
C:g=0
G:k=0
if c==k{h=k
goto d
}
if g<0{h=k
goto d
}
ak= *_i32(a,uint32(c))
if ak<=g{h=k
goto d
}
al= *_i32(a,uint32(c)+4)
am= *_i32(a,uint32(al+g<<2))
h=am
d: *_i32(a,uint32(h)+8)=f
an= *_i32(a,uint32(d))
ao=Fn19448(m,an,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto b
}
aq=Fn19454(m,c,g,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
D=g+1
if c==0{goto H
}
as= *_i32(a,uint32(c))
E=as
I:if D<E{g=D
goto G
}
goto D
H:E= -1
goto I
E:H= -1
goto F
v: *_i32(a,uint32(q)+24)=12273
goto w
x: *_i32(a,uint32(r)+24)=12273
goto y
}
func Fn20397(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,W,X,Y,D,dN,dO,dP,v,Z,aa,ab,ac,E,F,G int32
var w,H,I,q,d,aU,e,dQ,ad,ae,r,J,aV,K,dR,s int32
var dS,b,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,dT,L,N int32
var x,O,af,ag,a7,ah,ai,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var bh,bi,bj,bk,f,bl,bm,g,bn,bo,bp,bq,br,bs,bt,h int32
var bu,bv,i,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,bN,aj,ak,al,bO,bP,bQ,bR,bS,bT,bU,bV int32
var am,an,ao,bW,bX,bY,bZ,b0,b1,b2,ap,aq,ar,b3,b4,b5 int32
var b6,b7,b8,as,at,au,b9,ca,cb,cc,t,cd,y,ce,cf,dU int32
var cg,dV,dW,av,dX,dY,dZ,aw,P,d0,d1,d2,ch,Q,ci,d3 int32
var cj,ck,ax,ay,az,aA,j,d4,c,cl,cm,cn,co,cp,cq,cr int32
var cs,ct,cu,cv,d5,R,S,z,T,aB,aC,cw,aD,aE,cx,cy int32
var cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,k,cK,cL,l,cM int32
var cN,cO,cP,cQ,cR,cS,n,cT,cU,o,cV,cW,cX,cY,cZ,c0 int32
var c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,aF,aG,aH,dd int32
var de,df,dg,dh,di,dj,dk,aI,aJ,aK,dl,dm,dn,do,dp,dq int32
var dr,aL,aM,aN,ds,dt,du,dv,dw,dx,aO,aP,aQ,dy,dz,dA int32
var dB,u,dC,A,dD,dE,d6,dF,d7,d8,aR,d9,ea,eb,aS,U int32
var ec,ed,ee,dG,ef,dH,eg,dI,B,dJ,dK,eh,dL,ei,ej,dM int32
var ek,el,em,aT,V,en,eo,ep int32
var p int64
_=dR
C= *_i32(a,uint32(l0)+240)
if C==0{goto e
}
if l3==0{goto a
}
if 63<uint32(C){goto a
}
W=l1
X=l2
Y=l3
D=C
f:dN=int32(*_u8(a,uint32(D+(l0+176))))
dO=int32(*_u8(a,uint32(X)))
dP=dN^dO
*_u8(a,uint32(W))=uint8(dP)
v=1
Z=Y-v
aa=W+v
ab=D+v
ac=X+v
if Y==v{E=aa
F=ac
G=ab
w=Z
goto b
}
if uint32(D)<63{W=aa
X=ac
Y=Z
D=ab
goto f
}
E=aa
F=ac
G=ab
w=Z
b: *_i32(a,uint32(l0)+240)=G
if w==0{goto c
}
if G!=64{H=E
I=F
q=w
goto d
}
*_i32(a,uint32(l0)+240)=0
H=E
I=F
q=w
d:d=l0+160
aU=q& -64
if aU!=0{goto g
}
ax=H
ay=I
h:az=q&63
if az==0{goto c
}
p=0
*_i64(a,uint32(l0)+232)=p
*_i64(a,uint32(l0)+224)=p
*_i64(a,uint32(l0)+216)=p
*_i64(a,uint32(l0)+208)=p
*_i64(a,uint32(l0)+200)=p
*_i64(a,uint32(l0)+192)=p
*_i64(a,uint32(l0)+184)=p
*_i64(a,uint32(l0)+176)=p
aA=l0+176
j=l0+128
d4=m.G0
c=d4+ -64
cl= *_i32(a,uint32(d)+12)
cm= *_i32(a,uint32(d)+8)
cn= *_i32(a,uint32(d)+4)
co= *_i32(a,uint32(j)+28)
cp= *_i32(a,uint32(j)+24)
cq= *_i32(a,uint32(j)+20)
cr= *_i32(a,uint32(j)+16)
cs= *_i32(a,uint32(j)+12)
ct= *_i32(a,uint32(j)+8)
cu= *_i32(a,uint32(j)+4)
cv= *_i32(a,uint32(j))
d5= *_i32(a,uint32(d))
R=aA
S=aA
z=64
T=d5
i:aB=cv
aC=cu
cw=T
aD=ct
aE=cs
cx=1634760805
cy=cr
cz=857760878
cA=cn
cB=2036477234
cC=cp
cD=cl
cE=co
cF=cq
cG=cm
cH=1797285236
cI=22
j:cJ=aE+cH
k=16
cK=base.I32_rotl(cD^cJ,k)
cL=cK+cE
l=12
cM=base.I32_rotl(cL^aE,l)
cN=cM+cJ
cO=aB+cx
cP=base.I32_rotl(cw^cO,k)
cQ=cP+cy
cR=base.I32_rotl(cQ^aB,l)
cS=cR+cO
n=8
cT=base.I32_rotl(cS^cP,n)
cU=cT+cQ
o=7
cV=base.I32_rotl(cU^cR,o)
cW=cN+cV
cX=aD+cB
cY=base.I32_rotl(cG^cX,k)
cZ=cY+cC
c0=base.I32_rotl(cZ^aD,l)
c1=c0+cX
c2=base.I32_rotl(c1^cY,n)
c3=base.I32_rotl(cW^c2,k)
c4=aC+cz
c5=base.I32_rotl(cA^c4,k)
c6=c5+cF
c7=base.I32_rotl(c6^aC,l)
c8=c7+c4
c9=base.I32_rotl(c8^c5,n)
da=c9+c6
db=c3+da
dc=base.I32_rotl(db^cV,l)
aF=dc+cW
aG=base.I32_rotl(aF^c3,n)
aH=aG+db
dd=base.I32_rotl(aH^dc,o)
de=base.I32_rotl(cK^cN,n)
df=de+cL
dg=base.I32_rotl(df^cM,o)
dh=dg+c1
di=base.I32_rotl(dh^c9,k)
dj=di+cU
dk=base.I32_rotl(dj^dg,l)
aI=dk+dh
aJ=base.I32_rotl(aI^di,n)
aK=aJ+dj
dl=base.I32_rotl(aK^dk,o)
dm=cZ+c2
dn=base.I32_rotl(dm^c0,o)
do=dn+c8
dp=base.I32_rotl(do^cT,k)
dq=dp+df
dr=base.I32_rotl(dq^dn,l)
aL=dr+do
aM=base.I32_rotl(aL^dp,n)
aN=aM+dq
ds=base.I32_rotl(aN^dr,o)
dt=base.I32_rotl(c7^da,o)
du=dt+cS
dv=base.I32_rotl(de^du,k)
dw=dv+dm
dx=base.I32_rotl(dw^dt,l)
aO=dx+du
aP=base.I32_rotl(aO^dv,n)
aQ=aP+dw
dy=base.I32_rotl(aQ^dx,o)
dz=2
dA=cI-dz
if uint32(dz)<uint32(dA){aB=dd
aC=dy
cw=aM
aD=ds
aE=dl
cx=aO
cy=aK
cz=aL
cA=aJ
cB=aI
cC=aQ
cD=aP
cE=aN
cF=aH
cG=aG
cH=aF
cI=dA
goto j
}
*_i32(a,uint32(c)+60)=aP+cl
*_i32(a,uint32(c)+56)=aG+cm
*_i32(a,uint32(c)+52)=aJ+cn
*_i32(a,uint32(c)+48)=aM+T
*_i32(a,uint32(c)+44)=aN+co
*_i32(a,uint32(c)+40)=aQ+cp
*_i32(a,uint32(c)+36)=aH+cq
*_i32(a,uint32(c)+32)=aK+cr
*_i32(a,uint32(c)+28)=dl+cs
*_i32(a,uint32(c)+24)=ds+ct
*_i32(a,uint32(c)+20)=dy+cu
*_i32(a,uint32(c)+16)=dd+cv
*_i32(a,uint32(c)+12)=aF+1797285236
*_i32(a,uint32(c)+8)=aI+2036477234
*_i32(a,uint32(c)+4)=aL+857760878
*_i32(a,uint32(c))=aO+1634760805
dB=64
if uint32(dB)<=uint32(z){goto k
}
u=z
l:dC=0
if z!=1{goto m
}
U=dC
n:ec=int32(*_u8(a,uint32(U+c)))
ed=int32(*_u8(a,uint32(S+U)))
ee=ec^ed
*_u8(a,uint32(R+U))=uint8(ee)
o:dG=z-u
if dG!=0{R=R+u
S=S+u
z=dG
T=T+1
goto i
}
ef= *_i32(a,uint32(l0)+160)
dH=ef+1
*_i32(a,uint32(l0)+160)=dH
if dH==0{goto p
}
q:dI=0
if az!=1{goto r
}
V=dI
s:en=int32(*_u8(a,uint32(V+aA)))
eo=int32(*_u8(a,uint32(ay+V)))
ep=en^eo
*_u8(a,uint32(ax+V))=uint8(ep)
t: *_i32(a,uint32(l0)+240)=az
c:return 1
e:H=l1
I=l2
q=l3
goto d
a:E=l1
F=l2
G=C
w=l3
goto b
g:e=l0+128
dQ= *_i32(a,uint32(l0)+160)
ad=H
ae=I
r=dQ
J=aU
u:aV=6
K=r+int32(uint32(J)>>(uint(aV)%32))
dR=base.B2i32(uint32(K)<uint32(r))
if uint32(K)<uint32(r){goto v
}
s=J
w:if s!=0{goto x
}
y:if uint32(K)<uint32(r){goto z
}
Q=K
A: *_i32(a,uint32(d))=Q
ci=J-s
if Q==0{goto B
}
C:cj=ad+s
ck=ae+s
if ci!=0{ad=cj
ae=ck
r=Q
J=ci
goto u
}
ax=cj
ay=ck
goto h
v:s=0-r<<(uint(aV)%32)
goto w
x:dS=m.G0
b=dS+ -64
aW= *_i32(a,uint32(d)+12)
aX= *_i32(a,uint32(d)+8)
aY= *_i32(a,uint32(d)+4)
aZ= *_i32(a,uint32(e)+28)
a0= *_i32(a,uint32(e)+24)
a1= *_i32(a,uint32(e)+20)
a2= *_i32(a,uint32(e)+16)
a3= *_i32(a,uint32(e)+12)
a4= *_i32(a,uint32(e)+8)
a5= *_i32(a,uint32(e)+4)
a6= *_i32(a,uint32(e))
dT= *_i32(a,uint32(d))
L=ad
N=ae
x=s
O=dT
D:af=a6
ag=a5
a7=O
ah=a4
ai=a3
a8=1634760805
a9=a2
ba=857760878
bb=aY
bc=2036477234
bd=a0
be=aW
bf=aZ
bg=a1
bh=aX
bi=1797285236
bj=22
E:bk=ai+bi
f=16
bl=base.I32_rotl(be^bk,f)
bm=bl+bf
g=12
bn=base.I32_rotl(bm^ai,g)
bo=bn+bk
bp=af+a8
bq=base.I32_rotl(a7^bp,f)
br=bq+a9
bs=base.I32_rotl(br^af,g)
bt=bs+bp
h=8
bu=base.I32_rotl(bt^bq,h)
bv=bu+br
i=7
bw=base.I32_rotl(bv^bs,i)
bx=bo+bw
by=ah+bc
bz=base.I32_rotl(bh^by,f)
bA=bz+bd
bB=base.I32_rotl(bA^ah,g)
bC=bB+by
bD=base.I32_rotl(bC^bz,h)
bE=base.I32_rotl(bx^bD,f)
bF=ag+ba
bG=base.I32_rotl(bb^bF,f)
bH=bG+bg
bI=base.I32_rotl(bH^ag,g)
bJ=bI+bF
bK=base.I32_rotl(bJ^bG,h)
bL=bK+bH
bM=bE+bL
bN=base.I32_rotl(bM^bw,g)
aj=bN+bx
ak=base.I32_rotl(aj^bE,h)
al=ak+bM
bO=base.I32_rotl(al^bN,i)
bP=base.I32_rotl(bl^bo,h)
bQ=bP+bm
bR=base.I32_rotl(bQ^bn,i)
bS=bR+bC
bT=base.I32_rotl(bS^bK,f)
bU=bT+bv
bV=base.I32_rotl(bU^bR,g)
am=bV+bS
an=base.I32_rotl(am^bT,h)
ao=an+bU
bW=base.I32_rotl(ao^bV,i)
bX=bA+bD
bY=base.I32_rotl(bX^bB,i)
bZ=bY+bJ
b0=base.I32_rotl(bZ^bu,f)
b1=b0+bQ
b2=base.I32_rotl(b1^bY,g)
ap=b2+bZ
aq=base.I32_rotl(ap^b0,h)
ar=aq+b1
b3=base.I32_rotl(ar^b2,i)
b4=base.I32_rotl(bI^bL,i)
b5=b4+bt
b6=base.I32_rotl(bP^b5,f)
b7=b6+bX
b8=base.I32_rotl(b7^b4,g)
as=b8+b5
at=base.I32_rotl(as^b6,h)
au=at+b7
b9=base.I32_rotl(au^b8,i)
ca=2
cb=bj-ca
if uint32(ca)<uint32(cb){af=bO
ag=b9
a7=aq
ah=b3
ai=bW
a8=as
a9=ao
ba=ap
bb=an
bc=am
bd=au
be=at
bf=ar
bg=al
bh=ak
bi=aj
bj=cb
goto E
}
*_i32(a,uint32(b)+60)=at+aW
*_i32(a,uint32(b)+56)=ak+aX
*_i32(a,uint32(b)+52)=an+aY
*_i32(a,uint32(b)+48)=aq+O
*_i32(a,uint32(b)+44)=ar+aZ
*_i32(a,uint32(b)+40)=au+a0
*_i32(a,uint32(b)+36)=al+a1
*_i32(a,uint32(b)+32)=ao+a2
*_i32(a,uint32(b)+28)=bW+a3
*_i32(a,uint32(b)+24)=b3+a4
*_i32(a,uint32(b)+20)=b9+a5
*_i32(a,uint32(b)+16)=bO+a6
*_i32(a,uint32(b)+12)=aj+1797285236
*_i32(a,uint32(b)+8)=am+2036477234
*_i32(a,uint32(b)+4)=ap+857760878
*_i32(a,uint32(b))=as+1634760805
cc=64
if uint32(cc)<=uint32(x){goto F
}
t=x
G:cd=0
if x!=1{goto H
}
P=cd
I:d0=int32(*_u8(a,uint32(P+b)))
d1=int32(*_u8(a,uint32(N+P)))
d2=d0^d1
*_u8(a,uint32(L+P))=uint8(d2)
J:ch=x-t
if ch!=0{L=L+t
N=N+t
x=ch
O=O+1
goto D
}
goto y
F:t=cc
goto G
H:y=cd
K:ce=L+y
cf=y+b
dU=int32(*_u8(a,uint32(cf)))
cg=N+y
dV=int32(*_u8(a,uint32(cg)))
dW=dU^dV
*_u8(a,uint32(ce))=uint8(dW)
av=1
dX=int32(*_u8(a,uint32(cf+av)))
dY=int32(*_u8(a,uint32(cg+av)))
dZ=dX^dY
*_u8(a,uint32(ce+av))=uint8(dZ)
aw=y+2
if t&126!=aw{y=aw
goto K
}
if t&1==0{goto J
}
P=aw
goto I
z:Q=0
goto A
B:d3= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=d3+1
goto C
k:u=dB
goto l
m:A=dC
L:dD=R+A
dE=A+c
d6=int32(*_u8(a,uint32(dE)))
dF=S+A
d7=int32(*_u8(a,uint32(dF)))
d8=d6^d7
*_u8(a,uint32(dD))=uint8(d8)
aR=1
d9=int32(*_u8(a,uint32(dE+aR)))
ea=int32(*_u8(a,uint32(dF+aR)))
eb=d9^ea
*_u8(a,uint32(dD+aR))=uint8(eb)
aS=A+2
if u&126!=aS{A=aS
goto L
}
if u&1==0{goto o
}
U=aS
goto n
p:eg= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=eg+1
goto q
r:B=dI
M:dJ=ax+B
dK=l0+B
eh=int32(*_u8(a,uint32(dK+176)))
dL=ay+B
ei=int32(*_u8(a,uint32(dL)))
ej=eh^ei
*_u8(a,uint32(dJ))=uint8(ej)
dM=1
ek=int32(*_u8(a,uint32(dK+177)))
el=int32(*_u8(a,uint32(dL+dM)))
em=ek^el
*_u8(a,uint32(dJ+dM))=uint8(em)
aT=B+2
if q&62!=aT{B=aT
goto M
}
if q&1==0{goto t
}
V=aT
goto s
}
func Fn21085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,N,b,C,D,c,j,k,l,n,o,p,q,r,s,O int32
var P,Q,R,S,y,T,U,V,t,u,v,w,e,f,g,h int32
var E,F,x,W,X,Y,Z,G,aa,H,ab,ac,z,A,ad,I int32
var ae,af,ag,J,K,ah,ai,aj,ak,B,al,am,L,i int32
d=0
N=m.G0
b=N-16
m.G0=b
if l0==d{goto d
}
C=1
if l1==0{i=C
goto b
}
D= *_i32(a,uint32(l1))
if D==0{i=C
goto b
}
c=l1
j=D
k=0
l=d
n=d
o=d
p=d
q=d
r=d
s=d
h:O=int32(*_u8(a,uint32(j)))
switch O-99{case 0:goto i
default:t=k
u=l
v=n
w=o
e=p
f=q
g=r
h=s
case 12:goto j
case 13:goto k
case 16:goto l
}
c:E=c+20
F= *_i32(a,uint32(E))
if F!=0{c=E
j=F
k=t
l=u
n=v
o=w
p=e
q=f
r=g
s=h
goto h
}
if e==0{goto g
}
x=0
*_i32(a,uint32(b)+12)=x
*_i32(a,uint32(b)+8)=x
W=Fn18929(m,e,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{i=x
goto b
}
if g!=0{goto m
}
n:G= *_i32(a,uint32(l0))
if G==0{goto o
}
aa= *_i32(a,uint32(G)+4)
H=aa
p:ab= *_i32(a,uint32(l0)+12)
Fn18028(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
z=0
*_i32(a,uint32(l0)+12)=z
A= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=base.B2i32(A!=z)
if A==z{goto g
}
ad= *_i32(a,uint32(b)+8)
I=Fn18049(m,H,A,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+12)=I
if I==0{i=x
goto b
}
g:if h!=0{goto q
}
r:J=1
if f==0{i=J
goto b
}
K=0
*_i32(a,uint32(b)+12)=K
ah=Fn18912(m,f,b+12,K)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto d
}
aj= *_i32(a,uint32(l0)+40)
Fn18829(m,aj,9118415,1191)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
B= *_i32(a,uint32(b)+12)
al=int32(*_u8(a,uint32(B)))
if al!=0{goto s
}
Fn18829(m,B,9118415,1195)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
L=0
t: *_i32(a,uint32(l0)+40)=L
i=J
b:m.G0=b+16
return i
d:i=0
goto b
e:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9108725,y,8672230)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b))=j
Fn17930(m,57,252,9040380,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
u:if l==0{t=k
u=c
v=n
w=o
e=p
f=q
g=r
h=c
goto c
}
y=81
goto e
f:t=k
u=l
v=n
w=o
e=p
f=q
g=r
h=s
goto c
l:S=Fn37990(m,8552161,j+1)
a=m.M
if S==0{goto u
}
goto f
k:R=Fn37990(m,8594314,j+1)
a=m.M
if R!=0{goto f
}
if n==0{t=k
u=l
v=c
w=o
e=p
f=q
g=c
h=s
goto c
}
y=70
goto e
j:Q=Fn37990(m,8543197,j+1)
a=m.M
if Q!=0{goto f
}
if o==0{t=k
u=l
v=n
w=c
e=p
f=c
g=r
h=s
goto c
}
y=59
goto e
i:P=Fn37990(m,8667469,j+1)
a=m.M
if P!=0{goto f
}
if k==0{t=c
u=l
v=n
w=o
e=c
f=q
g=r
h=s
goto c
}
y=48
goto e
a:return 0
m:Y=Fn18929(m,g,b+8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{i=x
goto b
}
goto n
o:H=0
goto p
q:af=Fn18895(m,h,l0+4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto d
}
goto r
s:L=B
goto t
}
func Fn21529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var u,b,c,v,j,k,e,g,w,x,y,z,A,B,C,D int32
var l,E,F,n,o,h,d,p,G,H,q,r,i,s,f,I int32
var J,K int32
var t,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int64
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int64
_=D
u=m.G0
b=u-192
m.G0=b
if l1==0{goto c
}
if l2==0{goto c
}
*_i32(a,uint32(b)+60)=l2
c=Fn17984(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if c==0{goto c
}
j=64
if uint32(j)<=uint32(l2){goto d
}
k=l2
e: *_i32(a,uint32(b)+12)=k
e=b+16
*_i64(a,uint32(e)+12)= -4294967292
*_i32(a,uint32(e)+8)=b+12
*_i32(a,uint32(e)+4)=2
*_i32(a,uint32(e))=8872313
g=b+128
*_i32(a,uint32(g)+16)=0
t=0
*_i64(a,uint32(g)+8)=t
*_i64(a,uint32(g))=t
w= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+52)=w
L= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+44)=L
N= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+36)=N
x=Fn17987(m,c,l0,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=1{goto b
}
z=Fn17992(m,c,b+60,4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=1{goto b
}
B=Fn17992(m,c,l3,l4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=1{goto b
}
D=base.B2i32(uint32(l2)<65)
if uint32(l2)<65{goto f
}
l=b+128
g:E=Fn17994(m,c,l,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if uint32(l2)<65{goto b
}
if E!=1{goto b
}
O= *_i64(a,uint32(b)+152)
*_i64(a,uint32(l1)+24)=O
P= *_i64(a,uint32(b)+144)
*_i64(a,uint32(l1)+16)=P
Q= *_i64(a,uint32(b)+136)
*_i64(a,uint32(l1)+8)=Q
R= *_i64(a,uint32(b)+128)
*_i64(a,uint32(l1))=R
n=32
o=l1+n
h=l2-n
if 65<=uint32(h){goto h
}
s=o
f=h
i:ae= *_i64(a,uint32(b)+184)
*_i64(a,uint32(b)+120)=ae
af= *_i64(a,uint32(b)+176)
*_i64(a,uint32(b)+112)=af
ag= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+104)=ag
ah= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+96)=ah
ai= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+88)=ai
aj= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+80)=aj
ak= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+72)=ak
al= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+64)=al
I=Fn21531(m,l0,b+128,f,b- -64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto b
}
if f==0{goto b
}
base.MemoryCopy(m,s,b+128,f)
b:Fn17985(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:m.G0=b+192
return
a:return
d:k=j
goto e
f:l=l1
goto g
h:d=o
p=h
j:S= *_i64(a,uint32(b)+184)
*_i64(a,uint32(b)+120)=S
T= *_i64(a,uint32(b)+176)
*_i64(a,uint32(b)+112)=T
U= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+104)=U
V= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+96)=V
W= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+88)=W
X= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+80)=X
Y= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+72)=Y
Z= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+64)=Z
G=Fn21531(m,l0,b+128,64,b- -64)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto b
}
aa= *_i64(a,uint32(b)+152)
*_i64(a,uint32(d)+24)=aa
ab= *_i64(a,uint32(b)+144)
*_i64(a,uint32(d)+16)=ab
ac= *_i64(a,uint32(b)+136)
*_i64(a,uint32(d)+8)=ac
ad= *_i64(a,uint32(b)+128)
*_i64(a,uint32(d))=ad
q=32
r=d+q
i=p-q
if 64<uint32(i){d=r
p=i
goto j
}
s=r
f=i
goto i
}
func Fn22050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,n,o,p,q,f,r,g,h,s,t,u,i,v,w,b int32
var c,x,j,y,z,A,B,C,D,E,k,l,F int32
var G,H,I,J,d,K,L,N,O,P,Q,R,S int64
e=l2
n=Fn22051(m,l0,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n!=0{goto d
}
e:return 0
b:w=m.G0
b=w+ -64
m.G0=b
base.MemoryFill(m,l0+32,int32(0),int32(88))
G= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(l0)+24)=G
H= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(l0)+16)=H
I= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(l0)+8)=I
J= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(l0))=J
c=l0+120
x=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(l0)+116)=x
j= *_i32(a,uint32(c))
*_i32(a,uint32(l0))=j^1779033703
y= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+4)=y^ -1150833019
z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+8)=z^1013904242
A= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+12)=A^ -1521486534
B= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+16)=B^1359893119
C= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l0)+20)=C^ -1694144372
D= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l0)+24)=D^528734635
E= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+28)=E^1541459225
d=0
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
k=int32(uint32(j)>>8)&255
if k!=0{goto f
}
g:l=64
*_i32(a,uint32(l0)+112)=l
K= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0)+104)=K
L= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+96)=L
N= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+88)=N
O= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+80)=O
P= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+72)=P
Q= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+64)=Q
R= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+56)=R
S= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+48)=S
Fn18832(m,b,l)
a=m.M
F=m.ExcPending
if F==0{m.G0=b- -64
return 1
}
a:return 0
d:if l1!=0{goto h
}
s=int32(*_u8(a,uint32(l0)+121))
if s!=0{goto b
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9127607,119,8499726)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
i=0
Fn17930(m,57,114,i,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto e
h:if uint32(e-33)<=4294967263{goto i
}
g=l0+152
if e!=0{goto j
}
k:if 31<uint32(e){goto c
}
h=32-e
if h==0{goto c
}
base.MemoryFill(m,e+g,int32(0),h)
c: *_u8(a,uint32(l0+120)+1)=uint8(e)
goto b
i:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9127607,96,8411928)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,57,105,f,f)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return 0
j:base.MemoryCopy(m,g,l1,e)
goto k
f:base.MemoryCopy(m,b,l0+152,k)
goto g
}
func Fn22085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,H,p,u,n,e,f,j,g,h,I,J,K,L,N,O int32
var P,q,Q,R,S,b,i,c,d,v,w,x,T,y,U,V int32
var z,W,r,k,A,X,Y,B,C,s,Z,D,E,F,aa,ab int32
var ac,ad,t,G,ae,af,ag,l int32
o=0
H=m.G0
p=H-16
m.G0=p
if l0==o{goto j
}
if l1==0{goto f
}
u= *_i32(a,uint32(l1))
if u==0{goto f
}
n=l1
e=o
f=o
j=u
g=o
h=o
k:I=int32(*_u8(a,uint32(j)))
switch I-100{case 0:goto l
default:b=e
i=f
c=g
d=h
case 7:goto m
case 12:goto n
case 16:goto o
}
a:v=n+20
w= *_i32(a,uint32(v))
if w!=0{n=v
e=b
f=i
j=w
g=c
h=d
goto k
}
x= *_i32(a,uint32(l0))
if x==0{goto p
}
T= *_i32(a,uint32(x)+4)
y=T
q:if c==0{goto g
}
U=Fn20070(m,l0+8,c,i,y)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if U!=0{goto g
}
l=0
c:m.G0=p+16
return l
j:l=0
goto c
e:l=1
goto c
f:ag= *_i32(a,uint32(l0))
if ag!=0{}
r:goto e
d:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
Fn17929(m,9109098,q,8673712)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(p))=j
Fn17930(m,57,252,9040380,p)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
l=0
goto c
o:P=Fn37990(m,8870717,j+1)
a=m.M
if P!=0{b=e
i=f
c=g
d=h
goto a
}
if h==0{b=e
i=f
c=g
d=n
goto a
}
q=186
goto d
n:O=Fn37990(m,8594314,j+1)
a=m.M
if O!=0{b=e
i=f
c=g
d=h
goto a
}
if f==0{b=e
i=n
c=g
d=h
goto a
}
q=175
goto d
m:K=int32(*_u8(a,uint32(j)+1))
if K!=101{b=e
i=f
c=g
d=h
goto a
}
L=int32(*_u8(a,uint32(j)+2))
if L!=121{b=e
i=f
c=g
d=h
goto a
}
N=int32(*_u8(a,uint32(j)+3))
if N!=0{b=e
i=f
c=g
d=h
goto a
}
if e==0{b=n
i=f
c=g
d=h
goto a
}
q=162
goto d
l:J=Fn37990(m,8464904,j+1)
a=m.M
if J!=0{b=e
i=f
c=g
d=h
goto a
}
if g==0{b=e
i=f
c=n
d=h
goto a
}
q=128
goto d
b:return 0
p:y=0
goto q
g:if b!=0{goto s
}
t:if d==0{goto e
}
ae=Fn18900(m,d,l0+24)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae!=0{goto e
}
l=0
goto c
s:z=0
W= *_i32(a,uint32(b)+4)
if W!=5{l=z
goto c
}
r= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(l0)+16)
if A!=0{goto u
}
v:B=1
if uint32(k)<=uint32(B){goto w
}
C=k
x:s=Fn18826(m,C,9119998,185)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(l0)+16)=s
D=0
if s==D{G=D
goto y
}
if k==0{goto h
}
if k==0{goto h
}
base.MemoryCopy(m,s,r,k)
h: *_i32(a,uint32(l0)+20)=k
E= *_i32(a,uint32(l0+8))
if r==0{goto z
}
A:ab= *_i32(a,uint32(l0)+4)
ac=Fn18689(m,ab,r,k,E)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
t=ac
i:G=t
y:if G==0{l=z
goto c
}
goto t
u:X= *_i32(a,uint32(l0)+20)
Fn18831(m,A,X,9119998,183)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto v
w:C=B
goto x
z:F=1
aa= *_i32(a,uint32(l0)+24)
if aa!=0{t=F
goto i
}
if E==0{t=F
goto i
}
goto A
goto r
}
func Fn22900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,H,b,r,s,e,I,t,J,f,u,g,v,j,K,L int32
var k,N,O,l,w,n,P,Q,x,R,c,h,S,T,y,o int32
var z,A,U,B,V,W,X,p,C,D,E,Y,q,Z,i,aa int32
var ab,F,G int32
d=0
H=m.G0
b=H-32
m.G0=b
*_i32(a,uint32(l5))=d
if l0==d{goto g
}
r=9018971
s=int32(*_u8(a,uint32(l0)+97))
switch s-109{case 0:goto h
case 1,2,3,4,5,6,7,8:e=r
goto b
case 9:goto i
default:}
if s!=186{e=r
goto b
}
h:e=9056975
b: *_i32(a,uint32(b)+16)=e
Fn22847(m,21,8657264,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
j: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=148759
*_i32(a,uint32(b))=8900726
t=21
Fn22847(m,t,9158234,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
G=t
k:m.G0=b+32
return G
l:f= *_i32(a,uint32(l0)+20)
if f<=0{goto c
}
u= *_i32(a,uint32(l0)+16)
if f!=1{goto m
}
w=d
n:n= *_i32(a,uint32(u+w<<4)+4)
if n==0{goto c
}
P= *_i32(a,uint32(n)+4)
Q= *_i32(a,uint32(n))
*_i32(a,uint32(P)+4)=Q
c:x=Fn23073(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if x!=0{goto o
}
p:q=0
Z=int32(*_u8(a,uint32(l0)+87))
if Z==q{F=q
goto q
}
i=q
d:aa=Fn22912(m,l0,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
F=aa
q: *_i32(a,uint32(l0)+456)=0
G=F
goto k
i:if l1!=0{goto l
}
goto j
g:e=9260975
goto b
a:return 0
m:g=u+20
v=d
r:j= *_i32(a,uint32(g-16))
if j!=0{goto s
}
t:k= *_i32(a,uint32(g))
if k!=0{goto u
}
v:l=v+2
if f&2147483646!=l{g=g+32
v=l
goto r
}
if f&1==0{goto c
}
w=l
goto n
s:K= *_i32(a,uint32(j)+4)
L= *_i32(a,uint32(j))
*_i32(a,uint32(K)+4)=L
goto t
u:N= *_i32(a,uint32(k)+4)
O= *_i32(a,uint32(k))
*_i32(a,uint32(N)+4)=O
goto v
o:c=x
h=0
w:S=int32(*_u8(a,uint32(l0)+87))
if S!=0{i=c
goto d
}
if c!=513{goto e
}
if 25<=h{goto e
}
D=h+1
x:E=Fn23073(m,l0,l1,l2,l3,l4,l5,l6)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if E!=0{c=E
h=D
goto w
}
goto p
e:if c!=17{i=c
goto d
}
T= *_i32(a,uint32(l0)+56)
if T!=0{goto f
}
y= *_i32(a,uint32(l0)+20)
if y<=0{goto f
}
o=12
z=0
A=y
y:U= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(U+o))
V=int32(*_u8(a,uint32(B)+78))
if V&8!=0{goto z
}
p=A
A:C=z+1
if C<p{o=o+16
z=C
A=p
goto y
}
f:if h==0{D=1
goto x
}
i=17
goto d
z:Fn22949(m,B)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+20)
p=X
goto A
}
func Fn23177(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var u,R,b,S,T,g,U,V,W,v,X,h,w,Y,Z,aa int32
var e,ab,ac,x,ad,i,ae,af,y,ag,j,d,ah,k,ai,aj int32
var z,ak,A,B,C,l,D,E,n,f,F,al,am,an,ao,o int32
var p,G,H,I,q,J,ap,K,L,N,O,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,r,s,c int32
var P,t,Q,aB,aC,aD int64
_,_=av,ax
u=0
R=m.G0
b=R-16
m.G0=b
*_i32(a,uint32(l2))=u
S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+24)
g=m.T0[T].(func(*base.Module,int32,int32)int32)(m,l0,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if g!=0{c=g
goto a
}
P= *_i64(a,uint32(b)+8)
if P<16{c=g
goto a
}
V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(V)+8)
v=m.T0[W].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b,4,P-16)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if v!=0{c=v
goto a
}
h=0
w=int32(*_u8(a,uint32(b)+3))
Y=int32(*_u8(a,uint32(b)+1))
Z=int32(*_u8(a,uint32(b)))
aa=int32(*_u8(a,uint32(b)+2))
e=w|(Y<<16|Z<<24|aa<<8)
t=base.I64_extend_i32_u(e)
if uint64(l1)<=uint64(t){c=h
goto a
}
if e==0{c=h
goto a
}
Q= *_i64(a,uint32(b)+8)
if Q-16<t{c=h
goto a
}
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+8)
x=m.T0[ac].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b,4,Q-12)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if x!=0{c=x
goto a
}
i= *_i32(a,uint32(b))
aB= *_i64(a,uint32(b)+8)
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+8)
y=m.T0[af].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,b,8,aB-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if y!=0{c=y
goto a
}
aC= *_i64(a,uint32(b))
if aC!= -2926318169871755815{c=0
goto a
}
j=e+6
d=Fn22859(m,base.I64_extend_i32_u(j))
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if d==0{goto e
}
if j!=0{goto f
}
g:k=d+4
aD= *_i64(a,uint32(b)+8)
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+8)
z=m.T0[aj].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,k,e,aD-t-16)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if z!=0{goto c
}
A=8
B=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(A)%32))^base.I32_rotr(i,A)
C=3
l=w&C
D=0
if uint32(C)<=uint32(e-1){goto h
}
G=B
H=D
i:I=G
q=H+d+4
J=l
j:ap=int32(*_i8(a,uint32(q)))
K=I-ap
L=1
N=J-L
if N!=0{I=K
q=q+L
J=N
goto j
}
O=K
k:if O!=0{goto c
}
aq=int32(*_u8(a,uint32(k)))
if aq==0{goto c
}
r=0
s=k
d: *_i32(a,uint32(l2))=s
c=r
a:m.G0=b+16
return c
b:return 0
e:r=7
s=u
goto d
f:base.MemoryFill(m,d,int32(0),j)
goto g
c:ar= *(*int32)(unsafe.Add(a,_consts[105]))
if ar!=0{goto l
}
m:az= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[az].(func(*base.Module,int32))(m,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
r=z
s=0
goto d
h:E=B
n=D
n:f=n+d
F=4
al=int32(*_i8(a,uint32(f+F)))
am=int32(*_i8(a,uint32(f+5)))
an=int32(*_i8(a,uint32(f+6)))
ao=int32(*_i8(a,uint32(f+7)))
o=E-(al+am+an+ao)
p=n+F
if e-l!=p{E=o
n=p
goto n
}
if l==0{O=o
goto k
}
G=o
H=p
goto i
l:as= *(*int32)(unsafe.Add(a,_consts[107]))
at=m.T0[as].(func(*base.Module,int32)int32)(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
av=28166848
aw= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=aw-at
ax=28166884
ay= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=ay-1
goto m
}
func Fn23301(m*base.Module,l0 int32)int32{a:=m.M
var C,b,D,E,l,n,d,F,o,G,p,q,H,r,I,h int32
var J,K,i,e,s,t,L,f,N,O,j,u,P,v,w,Q int32
var R,k,x,S,y,T,g,z,A,U,B,V,c int32
C=m.G0
b=C-96
m.G0=b
D=int32(*_u16(a,uint32(l0)+24))
E=int32(*_u8(a,uint32(l0)+10))
l= *_i32(a,uint32(l0)+56)
n=int32(*_u8(a,uint32(l0)+9))
d=l+n
F=int32(*_u8(a,uint32(d)+5))
o=8
G=int32(*_u8(a,uint32(d)+6))
p=1
q=(F<<(uint(o)%32)|G-p)&65535
H=int32(*_u8(a,uint32(d)+7))
r=q+H+p
I= *_i32(a,uint32(l0)+52)
h= *_i32(a,uint32(I)+40)
J=int32(*_u8(a,uint32(d)+2))
K=int32(*_u8(a,uint32(d)+1))
i=J|K<<(uint(o)%32)
if i==0{g=r
goto c
}
if uint32(i)<=uint32(q){goto e
}
e=i
s=r
f:if h-4<e{goto g
}
f=e+l
N=int32(*_u8(a,uint32(f)+2))
O=int32(*_u8(a,uint32(f)+3))
j=N<<8|O
if uint32(j)<=3{goto h
}
v=e+j
w=s+j
Q=int32(*_u8(a,uint32(f)+1))
R=int32(*_u8(a,uint32(f)))
k=Q|R<<8
if uint32(v+4)<=uint32(k){e=k
s=w
goto f
}
if k!=0{goto i
}
if uint32(v)<=uint32(h){g=w
goto c
}
*_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=75380
*_i32(a,uint32(b)+48)=8713303
y=11
Fn22847(m,y,9158234,b+48)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c=y
a:m.G0=b+96
return c
e: *_i32(a,uint32(b)+88)=9116851
*_i32(a,uint32(b)+84)=75357
*_i32(a,uint32(b)+80)=8713303
B=11
Fn22847(m,B,9158234,b+80)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
c=B
goto a
c:if g<=h{goto j
}
d: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=75392
*_i32(a,uint32(b))=8713303
A=11
Fn22847(m,A,9158234,b)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
c=A
goto a
g: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=75362
*_i32(a,uint32(b)+16)=8713303
t=11
Fn22847(m,t,9158234,b+16)
a=m.M
L=m.ExcPending
if L==0{c=t
goto a
}
b:return 0
h: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=75368
*_i32(a,uint32(b)+32)=8713303
u=11
Fn22847(m,u,9158234,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c=u
goto a
i: *_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=75376
*_i32(a,uint32(b)+64)=8713303
x=11
Fn22847(m,x,9158234,b- -64)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
c=x
goto a
k: *_i32(a,uint32(l0)+20)=(g-z)&65535
c=0
goto a
j:z=E+n+D<<1+8
if z<=g{goto k
}
goto d
goto d
}
func Fn23761(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,i,f,k,l,n,o,p,q,r,s,t,u,v,j,w int32
var g,c,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,h,b,T,U,V,W,X,Y,Z int32
var d,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
_,_,_,_,_,_=p,r,L,O,ae,ag
e= *_i32(a,uint32(l1)+40)
if e&17408==0{goto b
}
if e&1024==0{goto e
}
i=int32(*_u8(a,uint32(l1)+28))
if i&1==0{goto e
}
f= *_i32(a,uint32(l1)+32)
if f!=0{goto j
}
j=i
k: *_i32(a,uint32(l1)+32)=0
w=j&254
*_u8(a,uint32(l1)+28)=uint8(w)
return
b:return
e:if e&16384==0{goto b
}
g= *_i32(a,uint32(l1)+32)
if g==0{goto b
}
c= *_i32(a,uint32(g)+16)
if c!=0{goto l
}
h=g
m:if l0==0{d=h
goto f
}
b=h
d:T= *_i32(a,uint32(l0)+356)
if uint32(T)<=uint32(b){goto g
}
U= *_i32(a,uint32(l0)+348)
if uint32(U)<=uint32(b){goto n
}
W= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(W){goto g
}
X= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=X
*_i32(a,uint32(l0)+336)=b
c: *_i32(a,uint32(l1)+32)=0
goto b
j:k= *(*int32)(unsafe.Add(a,_consts[105]))
if k!=0{goto o
}
p:t= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[t].(func(*base.Module,int32))(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(l1)+28))
j=v
goto k
o:l= *(*int32)(unsafe.Add(a,_consts[107]))
n=m.T0[l].(func(*base.Module,int32)int32)(m,f)
a=m.M
o=m.ExcPending
if o==0{p=28166848
q= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=q-n
r=28166884
s= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=s-1
goto p
}
a:return
f:if d==0{goto c
}
aa= *(*int32)(unsafe.Add(a,_consts[105]))
if aa!=0{goto q
}
r:ai= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[ai].(func(*base.Module,int32))(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
l:if l0==0{goto h
}
x= *_i32(a,uint32(l0)+356)
if uint32(x)<=uint32(c){goto i
}
y= *_i32(a,uint32(l0)+348)
if uint32(y)<=uint32(c){goto s
}
B= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(B){goto i
}
C= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=C
*_i32(a,uint32(l0)+336)=c
D= *_i32(a,uint32(l1)+32)
b=D
goto d
h:H= *(*int32)(unsafe.Add(a,_consts[105]))
if H!=0{goto t
}
u:Q= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[Q].(func(*base.Module,int32))(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1)+32)
h=S
goto m
i:E= *_i32(a,uint32(l0)+528)
if E==0{goto h
}
Fn22852(m,l0,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l1)+32)
b=G
goto d
s:z= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=z
*_i32(a,uint32(l0)+344)=c
A= *_i32(a,uint32(l1)+32)
b=A
goto d
t:I= *(*int32)(unsafe.Add(a,_consts[107]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=28166848
N= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=N-J
O=28166884
P= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=P-1
goto u
g:Y= *_i32(a,uint32(l0)+528)
if Y==0{d=b
goto f
}
Fn22852(m,l0,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
n:V= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=V
*_i32(a,uint32(l0)+344)=b
goto c
q:ab= *(*int32)(unsafe.Add(a,_consts[107]))
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=28166848
af= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=af-ac
ag=28166884
ah= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=ah-1
goto r
}
func Fn23912(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,P,Q,R,S,T,U,V,W,v float64
var c,b,X,aV,j,w,g,d,aW,aX,aY,Y,Z,aa,C,D int32
var ab,ac,ad,ae,E,k,af,aZ,a0,ag,ah,a1,ai,l,a2,a3 int32
var n,x,h,e,a4,a5,a6,aj,ak,al,F,G,am,an,ao,ap int32
var H,o,aq,a7,a8,ar,as,a9,at,p,au,ba,av,aw,ax,ay int32
var I,az,y,bb,bc,bd,be,bf,aA,bg,z,aB,A,bh,bi,J int32
var aC,bj,q,B,i,f,bk,bl,bm,aD,aE,aF,K,L,aG,aH int32
var aI,aJ,N,r,aK,bn,bo,aL,aM,bp,aN,s,bq,br,aO,aP int32
var bs,aQ,aR,bt,aS,O,aT,aU,bu,t int32
u=float64(0)
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+32)=c+ -12
*_i32(a,uint32(b)+36)=c+ -16
X=1
aV=m.G0
j=aV-16
*_i32(a,uint32(j)+12)=c+ -32
w=l0
g=8996428
d=0
i:aW=int32(*_u8(a,uint32(g)+1))
aX=int32(*_i8(a,uint32(g)+2))
aY=int32(*_u16(a,uint32(aX<<1)+uint32(_consts[110])))
Y=int32(*_u8(a,uint32(g)+3))
Z=int32(*_u8(a,uint32(g)))
if Z==48{goto j
}
aa=Z-49
C=w
D=aa
ab=0
k:ac=int32(*_u8(a,uint32(C)))
if uint32((ac-58)&255)<246{l=d
goto a
}
ad=1
ae=ab*10+ac-48
if D&255!=0{C=C+ad
D=D-ad
ab=ae
goto k
}
E=w+aa&255+1
k=ae
l:if k<base.I32_extend8_s(aW-48){l=d
goto a
}
if aY<k{l=d
goto a
}
if Y==0{goto m
}
a0=int32(*_u8(a,uint32(E)))
if Y!=a0{l=d
goto a
}
ag= *_i32(a,uint32(j)+12)
ah=4
*_i32(a,uint32(j)+12)=ag+ah
a1= *_i32(a,uint32(ag))
*_i32(a,uint32(a1))=k
ai=1
w=E+ai
g=g+ah
d=d+ai
goto i
b:m.G0=b- -64
return t
n:if l!=2{t=X
goto b
}
a2=int32(*_u8(a,uint32(l0)+5))
if a2==58{goto o
}
*_i32(a,uint32(b)+44)=0
y=l0+5
v=u
e:bb=0
*_u8(a,uint32(l1)+40)=uint8(bb)
bc=1
*_u8(a,uint32(l1)+42)=uint8(bc)
bd= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1)+20)=bd
be= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+24)=be
bf=int32(*_u8(a,uint32(l1)+44))
aA=bf& -2
*_u8(a,uint32(l1)+44)=uint8(aA)
bg= *_i32(a,uint32(b)+44)
*_f64(a,uint32(l1)+32)=base.F64_add(v,base.F64_convert_i32_s(bg))
z=y
p:aB=1
A=z+aB
bh=int32(*_u8(a,uint32(z)))
bi=int32(*_u8(a,uint32(bh)+uint32(_consts[111])))
if bi&aB!=0{z=A
goto p
}
*_i32(a,uint32(l1)+28)=0
J=int32(*_u8(a,uint32(A-1)))
switch J-43{case 0:goto q
default:case 2:aC= -1
goto f
}
if J&223==90{aQ=aA
aR=A
goto g
}
t=base.B2i32(J!=0)
goto b
a:goto n
j:E=w
k=0
goto l
m:af= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=af+4
aZ= *_i32(a,uint32(af))
*_i32(a,uint32(aZ))=k
l=d+1
goto a
o: *_i32(a,uint32(b)+16)=c+ -20
a3=m.G0
n=a3-16
*_i32(a,uint32(n)+12)=c+ -48
x=l0+6
h=8996440
e=0
r:a4=int32(*_u8(a,uint32(h)+1))
a5=int32(*_i8(a,uint32(h)+2))
a6=int32(*_u16(a,uint32(a5<<1)+uint32(_consts[110])))
aj=int32(*_u8(a,uint32(h)+3))
ak=int32(*_u8(a,uint32(h)))
if ak==48{goto s
}
al=ak-49
F=x
G=al
am=0
t:an=int32(*_u8(a,uint32(F)))
if uint32((an-58)&255)<246{p=e
goto c
}
ao=1
ap=am*10+an-48
if G&255!=0{F=F+ao
G=G-ao
am=ap
goto t
}
H=x+al&255+1
o=ap
u:if o<base.I32_extend8_s(a4-48){p=e
goto c
}
if a6<o{p=e
goto c
}
if aj==0{goto v
}
a8=int32(*_u8(a,uint32(H)))
if aj!=a8{p=e
goto c
}
ar= *_i32(a,uint32(n)+12)
as=4
*_i32(a,uint32(n)+12)=ar+as
a9= *_i32(a,uint32(ar))
*_i32(a,uint32(a9))=o
at=1
x=H+at
h=h+as
e=e+at
goto r
w:if p!=1{t=X
goto b
}
au=l0+8
ba=int32(*_u8(a,uint32(l0)+8))
if ba!=46{y=au
v=u
goto e
}
av=int32(*_u8(a,uint32(l0)+9))
if uint32((av-58)&255)<246{y=au
v=u
goto e
}
aw=av
ax=l0+9
P=u
Q=float64(1)
x:R=float64(10)
ay=255
S=base.F64_add(base.F64_add(base.F64_mul(P,R),base.F64_convert_i32_u(aw&ay)),float64(-48))
T=base.F64_mul(Q,R)
I=ax+1
az=int32(*_u8(a,uint32(I)))
if 245<uint32((az-58)&ay){aw=az
ax=I
P=S
Q=T
goto x
}
U=float64(0.999)
V=base.F64_div(S,T)
if base.F64_gt(V,U)!=0{goto y
}
W=V
z:y=I
v=W
goto e
c:goto w
s:H=x
o=0
goto u
v:aq= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=aq+4
a7= *_i32(a,uint32(aq))
*_i32(a,uint32(a7))=o
p=e+1
goto c
y:W=U
goto z
h:O=aS
A:aT=int32(*_u8(a,uint32(O)))
aU=1
bu=int32(*_u8(a,uint32(aT)+uint32(_consts[111])))
if bu&aU!=0{O=O+aU
goto A
}
t=base.B2i32(aT!=0)
goto b
g:bt=aQ&231|8
*_u8(a,uint32(l1)+44)=uint8(bt)
aS=aR
goto h
f: *_i32(a,uint32(b)+4)=c+ -8
*_i32(a,uint32(b))=c+ -4
bj=m.G0
q=bj-16
*_i32(a,uint32(q)+12)=b
B=A
i=8996436
f=0
B:bk=int32(*_u8(a,uint32(i)+1))
bl=int32(*_i8(a,uint32(i)+2))
bm=int32(*_u16(a,uint32(bl<<1)+uint32(_consts[110])))
aD=int32(*_u8(a,uint32(i)+3))
aE=int32(*_u8(a,uint32(i)))
if aE==48{goto C
}
aF=aE-49
K=B
L=aF
aG=0
D:aH=int32(*_u8(a,uint32(K)))
if uint32((aH-58)&255)<246{s=f
goto d
}
aI=1
aJ=aG*10+aH-48
if L&255!=0{K=K+aI
L=L-aI
aG=aJ
goto D
}
N=B+aF&255+1
r=aJ
E:if r<base.I32_extend8_s(bk-48){s=f
goto d
}
if bm<r{s=f
goto d
}
if aD==0{goto F
}
bo=int32(*_u8(a,uint32(N)))
if aD!=bo{s=f
goto d
}
aL= *_i32(a,uint32(q)+12)
aM=4
*_i32(a,uint32(q)+12)=aL+aM
bp= *_i32(a,uint32(aL))
*_i32(a,uint32(bp))=r
aN=1
B=N+aN
i=i+aM
f=f+aN
goto B
q:aC=1
goto f
G:if s!=2{t=1
goto b
}
bq= *_i32(a,uint32(b)+56)
br= *_i32(a,uint32(b)+60)
aO=bq+br*60
*_i32(a,uint32(l1)+28)=aO*aC
aP=z+6
if aO!=0{aS=aP
goto h
}
bs=int32(*_u8(a,uint32(l1)+44))
aQ=bs
aR=aP
goto g
d:goto G
C:N=B
r=0
goto E
F:aK= *_i32(a,uint32(q)+12)
*_i32(a,uint32(q)+12)=aK+4
bn= *_i32(a,uint32(aK))
*_i32(a,uint32(bn))=r
s=f+1
goto d
}
func Fn24054(m*base.Module,l0 int32)int32{a:=m.M
var B,b,c,o,p,q,i,r,s,j,C,D,E,F,G,H int32
var I,J,K,L,N,k,t,O,P,Q,R,S,T,U,V,W int32
var X,d,l,n,u,Y,v,f,w,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,g,x,y,z,ak,h,A,al,am,an,ao,ap int32
var e int64
_,_,_,_,_,_=G,I,S,U,ad,af
B=m.G0
b=B-48
m.G0=b
c= *_i32(a,uint32(l0)+104)
if c!=0{goto b
}
c:d= *_i32(a,uint32(l0)+12)
if d!=0{goto d
}
e:A=0
*_i32(a,uint32(l0)+36)=A
e=0
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+32)=e
*_i32(a,uint32(b)+40)=A
al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(al)+40)
if am!=0{goto f
}
g:Fn24056(m,l0,1,9844351,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn24018(m,l0,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=0
m.G0=b+48
return ap
b:o= *_i32(a,uint32(c))
p=1
*_i32(a,uint32(c))=o-p
if o<=p{goto h
}
i: *_i32(a,uint32(l0)+104)=0
goto c
h:q= *_i32(a,uint32(c)+28)
if 0<q{goto j
}
k:O= *(*int32)(unsafe.Add(a,_consts[105]))
if O!=0{goto l
}
m:W= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[W].(func(*base.Module,int32))(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto i
j:i=c+40
r=q
s=0
n:j= *_i32(a,uint32(i))
if j!=0{goto o
}
k=r
p:t=s+1
if t<k{i=i+12
r=k
s=t
goto n
}
goto k
o:C= *(*int32)(unsafe.Add(a,_consts[105]))
if C!=0{goto q
}
r:K= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[K].(func(*base.Module,int32))(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c)+28)
k=N
goto p
q:D= *(*int32)(unsafe.Add(a,_consts[107]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,j)
a=m.M
F=m.ExcPending
if F==0{G=28166848
H= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=J-1
goto r
}
a:return 0
l:P= *(*int32)(unsafe.Add(a,_consts[107]))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=28166848
T= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=T-Q
U=28166884
V= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=V-1
goto m
d:l= *_i32(a,uint32(d)+12)
if 0<l{goto s
}
y=l
t:z=y<<2
if z!=0{goto u
}
v:h=0
*_i32(a,uint32(l0)+48)=h
*_i32(a,uint32(l0)+40)=h
*_i32(a,uint32(l0)+16)=h
*_i32(a,uint32(d)+8)=h
goto e
s:n=0
u=l
w:Y= *_i32(a,uint32(d)+20)
v= *_i32(a,uint32(Y+n<<2))
if v!=0{goto x
}
g=u
y:x=n+1
if x<g{n=x
u=g
goto w
}
y=g
goto t
x:f=v
z:w= *_i32(a,uint32(f))
Z= *(*int32)(unsafe.Add(a,_consts[105]))
if Z!=0{goto A
}
B:ah= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[ah].(func(*base.Module,int32))(m,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if w!=0{f=w
goto z
}
aj= *_i32(a,uint32(d)+12)
g=aj
goto y
A:aa= *(*int32)(unsafe.Add(a,_consts[107]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28166848
ae= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=ae-ab
af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=ag-1
goto B
u:ak= *_i32(a,uint32(d)+20)
base.MemoryFill(m,ak,int32(0),z)
goto v
f: *_i64(a,uint32(b)+16)=1
goto g
}
func Fn24164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a3,k,b,a4,S,T,B,U,V,W,e,C,X,Y,Z,D int32
var aa,l,ab,r,ac,E,ad,ae,F,s,af,ag,ah,ai,aj,ak int32
var a5,al,f,a6,t,n,c,a7,am,G,a8,a9,ba,an,ao,ap int32
var g,H,aq,ar,as,I,at,o,au,u,av,J,aw,ax,K,v int32
var ay,az,aA,aB,aC,aD,bb,aE,h,bc,w,p,aF,aG,d,L int32
var aH,N,aI,aJ,aK,i,O,aL,aM,aN,P,aO,q,aP,x,aQ int32
var Q,aR,aS,R,y,aT,aU,aV,aW,aX,aY,bd,aZ,j,be,z int32
var A,a0,a1,a2 int32
a3=m.G0
k=a3-16
m.G0=k
b= *_i32(a,uint32(l1))
a4= *_i32(a,uint32(l1)+4)
if uint32(a4)<=uint32(b){S= -1
*_i32(a,uint32(l2))=S
a2=S
}else{T=int32(*_i8(a,uint32(b)))
B=T&255
if 0<=T{t=1
n=B
}else{U=int32(*_i8(a,uint32(b)+1))
V=U&255
if 0<=U{t=2
n=B<<7&16256|V
}else{W=int32(*_i8(a,uint32(b)+2))
if 0<=W{t=3
n=V<<7&16256|B<<14&2080768|W
}else{e=k+8
C=int32(*_i8(a,uint32(b)))
if 0<=C{*_i64(a,uint32(e))=base.I64_extend_i32_u(C)&255
f=1
}else{X=255
Y=C&X
Z=int32(*_i8(a,uint32(b)+1))
D=Z&X
if 0<=Z{*_i64(a,uint32(e))=base.I64_extend_i32_u(Y<<7&16256|D)
f=2
}else{aa=int32(*_i8(a,uint32(b)+2))
l=(aa&127|Y<<14)&2080895
if 0<=aa{*_i64(a,uint32(e))=base.I64_extend_i32_u(l|D<<7&16256)
f=3
}else{ab=int32(*_i8(a,uint32(b)+3))
r=(D<<14|ab&127)&2080895
if 0<=ab{*_i64(a,uint32(e))=base.I64_extend_i32_u(r|l<<7)
f=4
}else{ac=int32(*_u8(a,uint32(b)+4))
E=ac|l<<14
ad=base.I32_extend8_s(ac)
if 0<=ad{*_i64(a,uint32(e))=base.I64_extend_i32_u(E|r<<7)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
f=5
}else{ae=int32(*_i8(a,uint32(b)+5))
F=ae&255|r<<14
s=r|l<<7
if 0<=ae{*_i64(a,uint32(e))=base.I64_extend_i32_u(F|E<<7&266354560)|base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
f=6
}else{af=int32(*_i8(a,uint32(b)+6))
ag=af&255|E<<14
if 0<=af{ah=7
*_i64(a,uint32(e))=base.I64_extend_i32_u(ag&-266354561|F<<(uint(ah)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
f=ah
}else{ai=int32(*_i8(a,uint32(b)+7))
aj=ai&255|F<<14
ak=ag&2080895
if 0<=ai{*_i64(a,uint32(e))=base.I64_extend_i32_u(aj&-266354561|ak<<7)|base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
f=8
}else{a5=int32(*_u8(a,uint32(b)+8))
al=15
*_i64(a,uint32(e))=base.I64_extend_i32_u(aj<<8&532709120|(a5|ak<<(uint(al)%32)))|base.I64_extend_i32_u(int32(uint32(ad)>>3)&al|s<<4)<<32
f=9
}
}
}
}
}
}
}
}
a6= *_i32(a,uint32(k)+8)
t=f
n=a6&2147483647
}
}
}
c=t+b
*_i32(a,uint32(l1))=c
if n!=1{a7= *_i32(a,uint32(l3))
a0=n
a1=a7
}else{am=int32(*_i8(a,uint32(c)))
G=am&255
a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8)+12)
ba= *_i32(a,uint32(a9)+16)
if 0<=am{w=1
p=G
}else{an=int32(*_i8(a,uint32(c)+1))
ao=an&255
if 0<=an{w=2
p=G<<7&16256|ao
}else{ap=int32(*_i8(a,uint32(c)+2))
if 0<=ap{w=3
p=ao<<7&16256|G<<14&2080768|ap
}else{g=k+8
H=int32(*_i8(a,uint32(c)))
if 0<=H{*_i64(a,uint32(g))=base.I64_extend_i32_u(H)&255
h=1
}else{aq=255
ar=H&aq
as=int32(*_i8(a,uint32(c)+1))
I=as&aq
if 0<=as{*_i64(a,uint32(g))=base.I64_extend_i32_u(ar<<7&16256|I)
h=2
}else{at=int32(*_i8(a,uint32(c)+2))
o=(at&127|ar<<14)&2080895
if 0<=at{*_i64(a,uint32(g))=base.I64_extend_i32_u(o|I<<7&16256)
h=3
}else{au=int32(*_i8(a,uint32(c)+3))
u=(I<<14|au&127)&2080895
if 0<=au{*_i64(a,uint32(g))=base.I64_extend_i32_u(u|o<<7)
h=4
}else{av=int32(*_u8(a,uint32(c)+4))
J=av|o<<14
aw=base.I32_extend8_s(av)
if 0<=aw{*_i64(a,uint32(g))=base.I64_extend_i32_u(J|u<<7)|base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
h=5
}else{ax=int32(*_i8(a,uint32(c)+5))
K=ax&255|u<<14
v=u|o<<7
if 0<=ax{*_i64(a,uint32(g))=base.I64_extend_i32_u(K|J<<7&266354560)|base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
h=6
}else{ay=int32(*_i8(a,uint32(c)+6))
az=ay&255|J<<14
if 0<=ay{aA=7
*_i64(a,uint32(g))=base.I64_extend_i32_u(az&-266354561|K<<(uint(aA)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
h=aA
}else{aB=int32(*_i8(a,uint32(c)+7))
aC=aB&255|K<<14
aD=az&2080895
if 0<=aB{*_i64(a,uint32(g))=base.I64_extend_i32_u(aC&-266354561|aD<<7)|base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
h=8
}else{bb=int32(*_u8(a,uint32(c)+8))
aE=15
*_i64(a,uint32(g))=base.I64_extend_i32_u(aC<<8&532709120|(bb|aD<<(uint(aE)%32)))|base.I64_extend_i32_u(int32(uint32(aw)>>3)&aE|v<<4)<<32
h=9
}
}
}
}
}
}
}
}
bc= *_i32(a,uint32(k)+8)
w=h
p=bc&2147483647
}
}
}
aF=ba-1
if p<aF{aG=p
}else{aG=aF
}
*_i32(a,uint32(l2))=aG
d=w+c
*_i32(a,uint32(l1))=d
L=0
*_i32(a,uint32(l3))=L
aH=int32(*_i8(a,uint32(d)))
N=aH&255
if L<=aH{z=1
A=N
}else{aI=int32(*_i8(a,uint32(d)+1))
aJ=aI&255
if 0<=aI{z=2
A=N<<7&16256|aJ
}else{aK=int32(*_i8(a,uint32(d)+2))
if 0<=aK{z=3
A=aJ<<7&16256|N<<14&2080768|aK
}else{i=k+8
O=int32(*_i8(a,uint32(d)))
if 0<=O{*_i64(a,uint32(i))=base.I64_extend_i32_u(O)&255
j=1
}else{aL=255
aM=O&aL
aN=int32(*_i8(a,uint32(d)+1))
P=aN&aL
if 0<=aN{*_i64(a,uint32(i))=base.I64_extend_i32_u(aM<<7&16256|P)
j=2
}else{aO=int32(*_i8(a,uint32(d)+2))
q=(aO&127|aM<<14)&2080895
if 0<=aO{*_i64(a,uint32(i))=base.I64_extend_i32_u(q|P<<7&16256)
j=3
}else{aP=int32(*_i8(a,uint32(d)+3))
x=(P<<14|aP&127)&2080895
if 0<=aP{*_i64(a,uint32(i))=base.I64_extend_i32_u(x|q<<7)
j=4
}else{aQ=int32(*_u8(a,uint32(d)+4))
Q=aQ|q<<14
aR=base.I32_extend8_s(aQ)
if 0<=aR{*_i64(a,uint32(i))=base.I64_extend_i32_u(Q|x<<7)|base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
j=5
}else{aS=int32(*_i8(a,uint32(d)+5))
R=aS&255|x<<14
y=x|q<<7
if 0<=aS{*_i64(a,uint32(i))=base.I64_extend_i32_u(R|Q<<7&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
j=6
}else{aT=int32(*_i8(a,uint32(d)+6))
aU=aT&255|Q<<14
if 0<=aT{aV=7
*_i64(a,uint32(i))=base.I64_extend_i32_u(aU&-266354561|R<<(uint(aV)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
j=aV
}else{aW=int32(*_i8(a,uint32(d)+7))
aX=aW&255|R<<14
aY=aU&2080895
if 0<=aW{*_i64(a,uint32(i))=base.I64_extend_i32_u(aX&-266354561|aY<<7)|base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
j=8
}else{bd=int32(*_u8(a,uint32(d)+8))
aZ=15
*_i64(a,uint32(i))=base.I64_extend_i32_u(aX<<8&532709120|(bd|aY<<(uint(aZ)%32)))|base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|y<<4)<<32
j=9
}
}
}
}
}
}
}
}
be= *_i32(a,uint32(k)+8)
z=j
A=be&2147483647
}
}
}
*_i32(a,uint32(l1))=z+d
a0=A
a1=L
}
a2=a0+a1-2
}
*_i32(a,uint32(l3))=a2
m.G0=k+16
return
}
func Fn24199(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,Z,s,t,e,i,aa,u,v,w,n,f,o,x,y,z int32
var A,B,j,ab,C,D,g,E,F,p,h,ac,G,H,q,k int32
var ad,I,J,K,L,N,d,l,O,P,Q,R,S,T,U,V int32
var r,ae,W,X,Y,b int32
c=0
if l1<=c{goto i
}
Z=int32(*_u8(a,uint32(l0)))
s=Z-97
if int32(1)<<(uint(s)%32)&1065233!=0{goto j
}
t=0
k:if t!=0{n=c
goto b
}
e=1
if l1==e{f=e
o=e
goto d
}
i=e
l:aa=int32(*_u8(a,uint32(l0+i)))
u=aa-97
if int32(1)<<(uint(u)%32)&17842449!=0{goto m
}
v=0
n:if v!=0{n=i
goto b
}
w=i+1
if l1!=w{i=w
goto l
}
f=l1
o=e
d:x=f+1
if l1<=x{b=c
goto a
}
y=int32(*_u8(a,uint32(l0+x)))
z=y-97
if int32(1)<<(uint(z)%32)&1065233!=0{goto o
}
A=0
p:if A==0{goto q
}
r:B=f+2
if B==l1{b=c
goto a
}
j=B
s:ab=int32(*_u8(a,uint32(l0+j)))
C=ab-97
if 20<uint32(C){goto e
}
if int32(1)<<(uint(C)%32)&1065233==0{goto e
}
D=j+1
if l1!=D{j=D
goto s
}
b=c
a:return b
b:f=n
o=0
goto d
i:n=c
goto b
j:t=base.B2i32(uint32(s)<=20)
goto k
m:v=base.B2i32(uint32(u)<=24)
goto n
f:E=g+2
F=l0+E
p=0
h=l1-E
if h<=p{d=p
l=1
goto c
}
ac=int32(*_u8(a,uint32(F)))
G=ac-97
if int32(1)<<(uint(G)%32)&17842449!=0{goto t
}
H=0
u:if H==0{goto v
}
N=p
w:d=N
l=0
c:O=d+1
if h<=O{goto g
}
P=int32(*_u8(a,uint32(F+O)))
Q=P-97
if int32(1)<<(uint(Q)%32)&1065233!=0{goto x
}
R=0
y:if R==0{goto z
}
h:if d+2==h{goto g
}
T=d+g+4
U=1
V=T-l1
r=l0+T
A:ae=int32(*_u8(a,uint32(r)))
W=ae-97
if 20<uint32(W){b=U
goto a
}
if int32(1)<<(uint(W)%32)&1065233==0{b=U
goto a
}
X=1
Y=V+X
if Y!=0{V=Y
r=r+X
goto A
}
g:b=0
goto a
o:A=base.B2i32(uint32(z)<=20)
goto p
q:if o^1|base.B2i32(y!=121)!=0{g=f
goto f
}
goto r
B:g=j-1
goto f
e:goto B
t:H=base.B2i32(uint32(G)<=24)
goto u
v:q=1
if h==q{d=q
l=q
goto c
}
k=3
C:ad=int32(*_u8(a,uint32(k+(l0+g))))
I=ad-97
if int32(1)<<(uint(I)%32)&17842449!=0{goto D
}
J=0
E:if J!=0{goto F
}
K=1
L=k+K
if l1-g!=L{k=L
goto C
}
d=h
l=K
goto c
F:N=k-2
goto w
D:J=base.B2i32(uint32(I)<=24)
goto E
x:R=base.B2i32(uint32(Q)<=20)
goto y
z:S=1
if l^S|base.B2i32(P!=121)!=0{b=S
goto a
}
goto h
goto h
}
func Fn24583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,a5,b,a6,C,a7,a8,a9,ba,n,o,D,p,h,q,r int32
var s,bb,e,E,F,G,H,bc,I,J,K,L,bd,N,O,P int32
var be,Q,bf,bg,bh,t,u,bi,f,R,S,T,U,bj,V,W int32
var X,Y,bk,Z,v,w,bl,g,aa,ab,ac,ad,bm,c,ae,bn int32
var i,x,af,ag,ah,ai,bo,j,aj,ak,bp,al,d,am,bq,k int32
var y,an,ao,ap,aq,br,l,ar,as,bs,at,au,av,bt,bu,bv int32
var aw,ax,ay,az,aA,bw,bx,by,aB,bz,aC,aD,aE,aF,bA,bB int32
var bC,aG,bD,aH,aI,aJ,bE,bF,bG,aK,aL,aM,aN,bH,bI,bJ int32
var aO,aP,aQ,aR,bK,bL,bM,aS,aT,aU,aV,bN,bO,bP,aW,aX int32
var aY,aZ,bQ,bR,bS,a0,bT,bU,bV,bW,a1,bX,bY,a2,bZ,b0 int32
var b1,b2,b3,z,a3,a4,A int32
B=0
a5=m.G0
b=a5-32
m.G0=b
a6= *_i32(a,uint32(l0)+488)
*_i32(a,uint32(b)+24)=a6
C=1
a7= *_i32(a,uint32(l0)+16)
a8= *_i32(a,uint32(a7)+440)
if a8&2==B{n=C
goto e
}
a9=int32(*_u8(a,uint32(l0)+1072))
if a9&64==0{n=C
goto e
}
ba= *_i32(a,uint32(l0)+712)
*_i32(a,uint32(b)+28)=ba
n=2
e:o=B
k:D= *_i32(a,uint32(b+24+o<<2))
if D!=0{goto l
}
m:a4=o+1
if a4!=n{o=a4
goto k
}
A=0
f:m.G0=b+32
return A
l:p=D
n:h= *_i32(a,uint32(p))
*_i32(a,uint32(b)+12)=h
q=b+12
r=b+16
s=Fn37997(m,h)
a=m.M
bb= *_i32(a,uint32(q))
*_i64(a,uint32(r))=0
e=0
o:E=e+bb
F=int32(*_u8(a,uint32(E)))
if F==0{goto g
}
if F==59{goto g
}
G=1
H=e+G
if uint32(H)<=uint32(s){e=H
goto o
}
I=G
p:J=I
q:if J!=0{goto b
}
K=b+12
L= *_i32(a,uint32(K))
bd=int32(*_u8(a,uint32(L)))
if bd==59{goto r
}
N=5
s:if N!=0{goto b
}
O=b+12
P= *_i32(a,uint32(O))
be=int32(*_u8(a,uint32(P)))
if be==0{goto t
}
Q=5
u:if Q!=0{goto b
}
bf= *_i32(a,uint32(b)+16)
bg= *_i32(a,uint32(b)+20)
bh=Fn37982(m,bf,58,bg)
a=m.M
if bh!=0{goto b
}
al=1
v:d=b+16
am= *_i32(a,uint32(d)+4)
if am==0{goto c
}
bq= *_i32(a,uint32(d))
k=am-1
y=bq
w:an=int32(*_u8(a,uint32(y)))
if base.B2i32(an!=32)&base.B2i32(an!=9)==0{goto x
}
br= *_i32(a,uint32(d))
l=k
y:ar=int32(*_u8(a,uint32(l+br)))
if base.B2i32(ar!=32)&base.B2i32(ar!=9)!=0{goto c
}
*_i32(a,uint32(d)+4)=l
as=l-1
if as!= -1{l=as
goto y
}
c:bs= *_i32(a,uint32(l0)+2100)
if bs!=0{goto z
}
A:ax=int32(*_u8(a,uint32(l0)+2163))
if ax==2{goto B
}
aC=ax
C:if aC&255==3{goto D
}
E:bD=int32(*_u8(a,uint32(l0)+279))
if bD&2!=0{goto F
}
G:aL=b+16
aM=8724337
aN=Fn37997(m,aM)
a=m.M
bH= *_i32(a,uint32(aL)+4)
if aN==bH{goto H
}
aO=0
I:if aO!=0{goto a
}
if base.B2i32(l1<20)==0{goto J
}
K:aT=b+16
aU=8725768
aV=Fn37997(m,aU)
a=m.M
bN= *_i32(a,uint32(aT)+4)
if aV==bN{goto L
}
aW=0
M:if aW==0{goto N
}
O:bT=int32(*_u8(a,uint32(l0)+1075))
if bT&2!=0{goto P
}
bU= *_i32(a,uint32(l0)+1576)
bV= *_i32(a,uint32(l0)+1580)
bW=Fn24798(m,bU,bV)
a=m.M
a1=bW
Q:if a1==0{goto a
}
R:if al!=0{goto S
}
*_i32(a,uint32(b))=h
b2=Fn25396(m,l2,9834883,b)
a=m.M
b3=m.ExcPending
if b3!=0{goto h
}
z=b2
T:if z!=0{A=z
goto f
}
a:a3= *_i32(a,uint32(p)+4)
if a3!=0{p=a3
goto n
}
goto m
b: *_i32(a,uint32(b)+12)=h
t=b+12
u=b+16
bi= *_i32(a,uint32(t))
*_i64(a,uint32(u))=0
f=0
U:R=f+bi
S=int32(*_u8(a,uint32(R)))
if S==0{goto i
}
if S==58{goto i
}
T=1
U=f+T
if uint32(U)<=uint32(s){f=U
goto U
}
V=T
V:W=V
W:if W!=0{goto a
}
X=b+12
Y= *_i32(a,uint32(X))
bk=int32(*_u8(a,uint32(Y)))
if bk==58{goto X
}
Z=5
Y:if Z!=0{goto a
}
v=b+12
w=b+4
bl= *_i32(a,uint32(v))
*_i64(a,uint32(w))=0
g=0
Z:aa=g+bl
ab=int32(*_u8(a,uint32(aa)))
if int32(1)<<(uint(ab)%32)&9217!=0{goto aa
}
ac=0
ab:if ac==0{goto ac
}
if g==0{goto j
}
bm= *_i32(a,uint32(v))
*_i32(a,uint32(w))=bm
*_i32(a,uint32(w)+4)=g
*_i32(a,uint32(v))=aa
j:c=b+4
ae= *_i32(a,uint32(c)+4)
if ae==0{goto d
}
bn= *_i32(a,uint32(c))
i=ae-1
x=bn
ad:af=int32(*_u8(a,uint32(x)))
if base.B2i32(af!=32)&base.B2i32(af!=9)==0{goto ae
}
bo= *_i32(a,uint32(c))
j=i
af:aj=int32(*_u8(a,uint32(j+bo)))
if base.B2i32(aj!=32)&base.B2i32(aj!=9)!=0{goto d
}
*_i32(a,uint32(c)+4)=j
ak=j-1
if ak!= -1{j=ak
goto af
}
d:bp= *_i32(a,uint32(b)+8)
if bp==0{goto a
}
al=0
goto v
ag:if e==0{goto ah
}
bc= *_i32(a,uint32(q))
*_i32(a,uint32(r))=bc
*_i32(a,uint32(r)+4)=e
*_i32(a,uint32(q))=E
I=0
goto p
g:goto ag
ah:J=2
goto q
r: *_i32(a,uint32(K))=L+1
N=0
goto s
t: *_i32(a,uint32(O))=P+1
Q=0
goto u
ai:if f==0{goto aj
}
bj= *_i32(a,uint32(t))
*_i32(a,uint32(u))=bj
*_i32(a,uint32(u)+4)=f
*_i32(a,uint32(t))=R
V=0
goto V
i:goto ai
aj:W=2
goto W
X: *_i32(a,uint32(X))=Y+1
Z=0
goto Y
aa:ac=base.B2i32(uint32(ab)<=13)
goto ab
ac:ad=g+1
if uint32(ad)<=uint32(s){g=ad
goto Z
}
goto j
ae: *_i32(a,uint32(c)+4)=i
ag=1
ah=x+ag
*_i32(a,uint32(c))=ah
ai=i-ag
if ai!= -1{i=ai
x=ah
goto ad
}
goto d
x: *_i32(a,uint32(d)+4)=k
ao=1
ap=y+ao
*_i32(a,uint32(d))=ap
aq=k-ao
if aq!= -1{k=aq
y=ap
goto w
}
goto c
z:at=b+16
au=8455890
av=Fn37997(m,au)
a=m.M
bt= *_i32(a,uint32(at)+4)
if av==bt{goto ak
}
aw=0
al:if aw!=0{goto a
}
goto A
ak:bu= *_i32(a,uint32(at))
bv=Fn25110(m,bu,au,av)
a=m.M
aw=base.B2i32(bv!=0)
goto al
B:ay=b+16
az=8924402
aA=Fn37997(m,az)
a=m.M
bw= *_i32(a,uint32(ay)+4)
if aA==bw{goto am
}
aB=0
an:if aB!=0{goto a
}
bz=int32(*_u8(a,uint32(l0)+2163))
aC=bz
goto C
am:bx= *_i32(a,uint32(ay))
by=Fn25110(m,bx,az,aA)
a=m.M
aB=base.B2i32(by!=0)
goto an
D:aD=b+16
aE=8924402
aF=Fn37997(m,aE)
a=m.M
bA= *_i32(a,uint32(aD)+4)
if aF==bA{goto ao
}
aG=0
ap:if aG!=0{goto a
}
goto E
ao:bB= *_i32(a,uint32(aD))
bC=Fn25110(m,bB,aE,aF)
a=m.M
aG=base.B2i32(bC!=0)
goto ap
F:aH=b+16
aI=8826541
aJ=Fn37997(m,aI)
a=m.M
bE= *_i32(a,uint32(aH)+4)
if aJ==bE{goto aq
}
aK=0
ar:if aK!=0{goto a
}
goto G
aq:bF= *_i32(a,uint32(aH))
bG=Fn25110(m,bF,aI,aJ)
a=m.M
aK=base.B2i32(bG!=0)
goto ar
H:bI= *_i32(a,uint32(aL))
bJ=Fn25110(m,bI,aM,aN)
a=m.M
aO=base.B2i32(bJ!=0)
goto I
J:aP=b+16
aQ=8857894
aR=Fn37997(m,aQ)
a=m.M
bK= *_i32(a,uint32(aP)+4)
if aR==bK{goto as
}
aS=0
at:if aS!=0{goto a
}
goto K
as:bL= *_i32(a,uint32(aP))
bM=Fn25110(m,bL,aQ,aR)
a=m.M
aS=base.B2i32(bM!=0)
goto at
L:bO= *_i32(a,uint32(aT))
bP=Fn25110(m,bO,aU,aV)
a=m.M
aW=base.B2i32(bP!=0)
goto M
N:aX=b+16
aY=8957696
aZ=Fn37997(m,aY)
a=m.M
bQ= *_i32(a,uint32(aX)+4)
if aZ==bQ{goto au
}
a0=0
av:if a0==0{goto R
}
goto O
au:bR= *_i32(a,uint32(aX))
bS=Fn25110(m,bR,aY,aZ)
a=m.M
a0=base.B2i32(bS!=0)
goto av
P:a1=1
goto Q
S:bX= *_i32(a,uint32(b)+16)
bY= *_i32(a,uint32(b)+20)
a2=Fn25394(m,l2,bX,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto h
}
if a2!=0{A=a2
goto f
}
b0=Fn25394(m,l2,9835949,3)
a=m.M
b1=m.ExcPending
if b1==0{z=b0
goto T
}
h:return 0
}
func Fn24899(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,t,u,f,c,e,v,b,w,k,l,x,y,z,A,B int32
var C,D,E,g,F,G,H,I,n,J,K,o,p,L,q,N int32
var h,i,O,P,d,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,r,ao,ap int32
var j int32
var aq int64
s=m.G0
t=m.G4
if s-t<65536{goto i
}
u=m.G0
f=u-16
m.G0=f
c= *_i32(a,uint32(l0)+16)
e=Fn25192(m,c,8746239)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=Fn24524(m,l0,8398622)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if e==0{goto j
}
if b==0{goto k
}
k= *_i32(a,uint32(l0)+1072)
if l1!=0{goto l
}
g=0
if k&1!=0{d=g
goto b
}
F= *_i32(a,uint32(b)+28)
if F==0{goto m
}
aq= *_i64(a,uint32(l0)+128)
if 0<aq{goto d
}
n:I=int32(*_u8(a,uint32(l0)+2166))
if I&1!=0{goto d
}
n= *_i32(a,uint32(l0)+496)
if n==0{d=g
goto b
}
J= *_i32(a,uint32(n)+8)
if J==0{d=g
goto b
}
d:K=int32(*_u8(a,uint32(l0)+2166))
if K&1==0{goto o
}
f: *_i32(a,uint32(f))=9844351
q=Fn24833(m,l0,e,8635152,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if q!=0{d=q
goto b
}
h=12
g: *_i32(a,uint32(e)+128)=h
p:i=Fn24830(m,l0,e,1,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(e)+128)
if P==0{d=i
goto b
}
if i==0{goto p
}
d=i
b:Q= *_i32(a,uint32(b)+4)
R= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[R].(func(*base.Module,int32))(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+4)=0
T= *_i32(a,uint32(b)+8)
U= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[U].(func(*base.Module,int32))(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+8)=0
W= *_i32(a,uint32(b)+12)
X= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[X].(func(*base.Module,int32))(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+12)=0
Z= *_i32(a,uint32(b)+16)
aa= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[aa].(func(*base.Module,int32))(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+16)=0
ac= *_i32(a,uint32(b)+20)
ad= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[ad].(func(*base.Module,int32))(m,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+20)=0
af= *_i32(a,uint32(b)+24)
ag= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[ag].(func(*base.Module,int32))(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+24)=0
ai= *_i32(a,uint32(b)+28)
aj= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[aj].(func(*base.Module,int32))(m,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+28)=0
al= *_i32(a,uint32(b)+32)
am= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[am].(func(*base.Module,int32))(m,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
r=0
*_i32(a,uint32(b)+32)=r
*_i32(a,uint32(b))=r
ao=int32(*_u8(a,uint32(b)+40))
ap=ao&254
*_u8(a,uint32(b)+40)=uint8(ap)
j=d
h:m.G0=f+16
return j
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:j=2
goto h
k:j=0
goto h
l:if k&1073741824==0{goto e
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto q
}
z= *(*int32)(unsafe.Add(a,_consts[113]))
if z<=0{goto e
}
r:Fn24494(m,l0,8530194,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e:if c==0{goto c
}
switch int32(1){case 0:goto s
case 1:goto t
case 2:goto u
default:}
c:d=l1
goto b
q:x= *_i32(a,uint32(l)+4)
if x<=0{goto e
}
y= *(*int32)(unsafe.Add(a,_consts[113]))
if 0<y{goto r
}
goto e
u:D=Fn24323(m,c)
a=m.M
if D!=0{goto c
}
E= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=E|4
goto c
t:C= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=C|4
goto c
s:B= *_i32(a,uint32(c)+440)
*_i32(a,uint32(c)+440)=B& -5
goto c
m:G= *_i32(a,uint32(b)+8)
if G!=0{goto d
}
H= *_i32(a,uint32(b)+12)
if H==0{goto n
}
goto d
o:o=10
p= *_i32(a,uint32(l0)+496)
if p==0{h=o
goto g
}
L= *_i32(a,uint32(p)+8)
if L==0{h=o
goto g
}
goto f
goto f
}
func Fn25210(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,b,c,v,d,w,x,y,e,f,z,g,h,A,i,B int32
var j,C,D,E,k,l,F,n,o,G,H,p,I,J,K,q int32
var r,L,s,t,N int32
var O,P int64
u=m.G0
b=u-80
m.G0=b
c= *_i32(a,uint32(l0)+36)
switch c{case 0:goto a
case 1:goto c
default:}
i= *_i32(a,uint32(l0)+40)
if c<i{goto d
}
if l1==0{goto a
}
H=int32(*_u8(a,uint32(l1)+1075))
if H&64==0{goto a
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto e
}
K= *(*int32)(unsafe.Add(a,_consts[114]))
if K<=0{goto a
}
f:q=int32(*_u8(a,uint32(l0)+24))
r=q&15
if uint32(r)<=10{goto g
}
s=9335120
h:O= *_i64(a,uint32(l0)+8)
P= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b+56))=P
*_i64(a,uint32(b+48))=O
*_i32(a,uint32(b)+36)=s
*_i32(a,uint32(b)+32)=l2
if 0<=base.I32_extend8_s(q){goto i
}
t=9844351
j: *_i32(a,uint32(b)+40)=t
Fn24502(m,l1,9160474,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
a:m.G0=b+80
return
c:if l1==0{goto a
}
v=int32(*_u8(a,uint32(l1)+1075))
if v&64==0{goto a
}
d= *_i32(a,uint32(l1)+2064)
if d!=0{goto k
}
y= *(*int32)(unsafe.Add(a,_consts[114]))
if y<=0{goto a
}
l:e=int32(*_u8(a,uint32(l0)+24))
f=e&15
if uint32(f)<=10{goto m
}
g=9335120
n: *_i32(a,uint32(b)+68)=g
*_i32(a,uint32(b)+64)=l2
if 0<=base.I32_extend8_s(e){goto o
}
h=9844351
p: *_i32(a,uint32(b)+72)=h
Fn24502(m,l1,9158483,b- -64)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto a
k:w= *_i32(a,uint32(d)+4)
if w<=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[114]))
if 0<x{goto l
}
goto a
m:z= *_i32(a,uint32(f<<2)+uint32(_consts[115]))
g=z
goto n
o:h=9265103
goto p
b:return
d:if l1==0{goto a
}
B=int32(*_u8(a,uint32(l1)+1075))
if B&64==0{goto a
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto q
}
E= *(*int32)(unsafe.Add(a,_consts[114]))
if E<=0{goto a
}
r:k=int32(*_u8(a,uint32(l0)+24))
l=k&15
if uint32(l)<=10{goto s
}
n=9335120
t: *_i32(a,uint32(b+16))=i
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=l2
if 0<=base.I32_extend8_s(k){goto u
}
o=9844351
v: *_i32(a,uint32(b)+8)=o
Fn24502(m,l1,9534707,b)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
q:C= *_i32(a,uint32(j)+4)
if C<=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[114]))
if 0<D{goto r
}
goto a
s:F= *_i32(a,uint32(l<<2)+uint32(_consts[115]))
n=F
goto t
u:o=9265103
goto v
e:I= *_i32(a,uint32(p)+4)
if I<=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[114]))
if 0<J{goto f
}
goto a
g:L= *_i32(a,uint32(r<<2)+uint32(_consts[115]))
s=L
goto h
i:t=9265103
goto j
}
func Fn25248(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,b,d,D,p,f,E,q,r,F,G,H,I,J,c,K int32
var g,L,N,k,s,h,O,P,t,Q,u,v,e,l,i,n int32
var R,S,T,o,U,V,W,w,j,X,Y,Z,aa,ab,ac,x int32
var y,ad,z,ae,af,ag,ah,ai,aj,A,ak,B,al int32
var am,an int64
C=m.G0
b=C-304
m.G0=b
d= *_i32(a,uint32(l0)+40)
if d==0{goto d
}
D=int32(*_u8(a,uint32(d)+4))
if D&8==0{goto d
}
f=d+128
h:if d==0{goto e
}
if f!=d+128{goto e
}
Fn24447(m,l0,3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e:if l1&3==0{goto b
}
q=b+24
r= *_i32(a,uint32(l2)+4)
F=Fn37997(m,r)
a=m.M
*_i32(a,uint32(q)+4)=F
*_i32(a,uint32(q))=r
G=65
*_u8(a,uint32(b)+34)=uint8(G)
H=int32(*_u16(a,uint32(l2)+20))
*_u16(a,uint32(b)+32)=uint16(H)
I= *_i32(a,uint32(b)+28)
J= *(*int32)(unsafe.Add(a,_consts[116]))
c=m.T0[J].(func(*base.Module,int32,int32)int32)(m,1,I+40)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c!=0{goto i
}
j:s=0
h=Fn25246(m,l0,c,l1,s,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if h!=0{goto k
}
b:B= *_i32(a,uint32(l0)+40)
if B==0{goto c
}
if f!=B+128{goto c
}
Fn24449(m,l0,3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:m.G0=b+304
return
d:p= *_i32(a,uint32(l0)+20)
if p==0{goto c
}
f=p+164
goto h
a:return
i: *_i32(a,uint32(c)+28)=1
g= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+24)=g
L=int32(*_u16(a,uint32(b)+32))
*_u16(a,uint32(c)+32)=uint16(L)
if g==0{goto f
}
if g==0{goto f
}
N= *_i32(a,uint32(b)+24)
base.MemoryCopy(m,c+37,N,g)
f:k=l0+1096
Fn25425(m,k)
a=m.M
am= *_i64(a,uint32(k)+8)
*_i64(a,uint32(c)+16)=am
an= *_i64(a,uint32(k))
*_i64(a,uint32(c)+8)=an
goto j
l:ac= *_i32(a,uint32(j)+28)
x=1
y=ac+x
*_i32(a,uint32(j)+28)=y
*_i32(a,uint32(j)+28)=y-x
ad=int32(*_u8(a,uint32(l0)+1075))
if ad&64==0{goto b
}
z= *_i32(a,uint32(l0)+2064)
if z!=0{goto m
}
ag= *(*int32)(unsafe.Add(a,_consts[117]))
if ag<=0{goto b
}
n:ah= *_i32(a,uint32(l2)+4)
ai=int32(*_u16(a,uint32(l2)+20))
if uint32(l1)<=7{goto o
}
A=9335120
p: *_i32(a,uint32(b)+8)=A
*_i32(a,uint32(b)+4)=ai
*_i32(a,uint32(b))=ah
Fn24497(m,l0,8607800,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
k:P=int32(*_u8(a,uint32(b)+34))
*_u8(a,uint32(b)+36)=uint8(P)
t=b+36|1
Q= *_i32(a,uint32(b)+24)
u=254
v= *_i32(a,uint32(b)+28)
if uint32(u)<=uint32(v){goto q
}
e=v
r:if e==0{goto g
}
l=t
i=Q
n=e-1
s:R=int32(*_u8(a,uint32(i)))
S=int32(*_u8(a,uint32(R)+uint32(_consts[118])))
*_u8(a,uint32(l))=uint8(S)
T=int32(*_u8(a,uint32(i)))
if T==0{goto g
}
o=1
if n!=0{l=l+o
i=i+o
n=n-o
goto s
}
g:U=int32(*_u16(a,uint32(b)+32))
*_i32(a,uint32(b)+16)=U
V=Fn24725(m,e+t,7,8444654,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
w=V+e+2
*_i32(a,uint32(b)+300)=w
j=Fn24533(m,f,b+36,w,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if j!=0{goto l
}
Y= *_i32(a,uint32(h))
Fn24373(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[aa].(func(*base.Module,int32))(m,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
q:e=u
goto r
m:ae= *_i32(a,uint32(z)+4)
if ae<=0{goto b
}
af= *(*int32)(unsafe.Add(a,_consts[117]))
if 0<af{goto n
}
goto b
o:aj= *_i32(a,uint32(l1<<2)+uint32(_consts[119]))
A=aj
goto p
}
func Fn26076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var p,d,q,b,r,c,s,f,t,i,g,u,h,v,j,w int32
var k,l,x,y,n,o,z,A,e,D,E,F int32
var B,G,H,I,J,K,L,N,O,P,C,Q,R int64
if l3==1{goto f
}
p=l3
g:if 32767<l1{goto h
}
d=l3
i:if l2==1{goto j
}
q=l2
k:if 32767<l0{goto l
}
b=l2
m:r=l0>>31
c=l0^r-r
switch l4-1{case 0:goto n
case 1:goto o
case 2:goto p
default:}
C=16
Q=base.I64_div_s(base.I64_extend_i32_u(c)<<(uint(C)%64),base.I64_extend_i32_s(b))
*_u32(a,uint32(l7))=uint32(Q)
R=base.I64_div_s(base.I64_extend_i32_s(l1)<<(uint(C)%64),base.I64_extend_i32_s(d))
*_u32(a,uint32(l8))=uint32(R)
k=0
l= *_i32(a,uint32(l7))
x=1
if l<k{goto q
}
y=int32(uint32(l)>>(uint(x)%32))
r: *_i32(a,uint32(l5))=y
n=0
o= *_i32(a,uint32(l8))
z=1
if o<n{goto s
}
A=int32(uint32(o)>>(uint(z)%32))
t:e=A
a: *_i32(a,uint32(l6))=e
u:if l0<0{goto v
}
w:return
f:p=l1
goto g
h:d=p
goto i
j:q=l0
goto k
l:b=q
goto m
n:if b<=c{goto x
}
if l0<2{goto b
}
if uint32(b)<2{goto b
}
O=base.I64_div_s(base.I64_extend_i32_u(c)<<16-65537,base.I64_extend_i32_u(b-1))
*_u32(a,uint32(l7))=uint32(O)
j=0
c: *_i32(a,uint32(l5))=j
b:P=base.I64_div_s(base.I64_extend_i32_s(l1)<<16,base.I64_extend_i32_s(d))
w=base.I32_wrap_i64(P)
*_i32(a,uint32(l8))=w
e=w>>1
goto a
o:if b<=c{goto y
}
if l0<2{goto d
}
if uint32(b)<2{goto d
}
J=base.I64_div_s(base.I64_extend_i32_u(c)<<16-65537,base.I64_extend_i32_u(b-1))
*_u32(a,uint32(l7))=uint32(J)
i=0
e: *_i32(a,uint32(l5))=i
d:if d<=l1{goto z
}
if l1<2{goto u
}
L=base.I64_div_u_s(base.I64_extend_i32_u(l1)<<16-65537,base.I64_extend_i32_u(d-1))
*_u32(a,uint32(l8))=uint32(L)
e=0
goto a
p:B=16
G=base.I64_div_s(base.I64_extend_i32_u(c)<<(uint(B)%64),base.I64_extend_i32_s(b))
*_u32(a,uint32(l7))=uint32(G)
H=base.I64_div_s(base.I64_extend_i32_s(l1)<<(uint(B)%64),base.I64_extend_i32_s(d))
*_u32(a,uint32(l8))=uint32(H)
s=0
*_i32(a,uint32(l5))=s
e=s
goto a
y:I=base.I64_div_s(base.I64_extend_i32_u(c)<<16,base.I64_extend_i32_s(b))
f=base.I32_wrap_i64(I)
*_i32(a,uint32(l7))=f
t=0
if f<t{i=32768-int32(uint32(t-f)>>1)
goto e
}
i=int32(uint32(f)>>1)-32768
goto e
z:K=base.I64_div_s(base.I64_extend_i32_s(l1)<<16,base.I64_extend_i32_s(d))
g=base.I32_wrap_i64(K)
*_i32(a,uint32(l8))=g
u=0
if g<u{e=32768-int32(uint32(u-g)>>1)
goto a
}
e=int32(uint32(g)>>1)-32768
goto a
x:N=base.I64_div_s(base.I64_extend_i32_u(c)<<16,base.I64_extend_i32_s(b))
h=base.I32_wrap_i64(N)
*_i32(a,uint32(l7))=h
v=0
if h<v{j=32768-int32(uint32(v-h)>>1)
goto c
}
j=int32(uint32(h)>>1)-32768
goto c
q:y=k-int32(uint32(k-l)>>(uint(x)%32))
goto r
s:A=n-int32(uint32(n-o)>>(uint(z)%32))
goto t
v:D= *_i32(a,uint32(l5))
E= *_i32(a,uint32(l7))
*_i32(a,uint32(l5))=D+E*(b-1)
F= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=0-F
goto w
}
func Fn27173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,aH,aI,H,I,aJ,d,J,K,b,e,L,N,O,c,f int32
var aK,aL,P,Q,R,S,q,g,T,U,r,s,V,W,X,Y int32
var Z,aa,t,h,i,u,v,aM,ab,ac,ad,ae,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,af,ag,ah,w,x,aW,ai,aj,ak,aX,al int32
var aY,aZ,am,an,j,ao,y,a0,ap,aq,ar,k,z,l,as,at int32
var a1,a2,a3,a4,au,av,aw,ax,ay,az,A,n,o,B,C,a5 int32
var aA,aB,aC,aD,a6,a7,a8,a9,D,ba,bb,aE,aF,aG,E,F int32
var G int32
p=0
aH=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
if aH==p{G=p
goto a
}
aI= *_i32(a,uint32(l0)+480)
H= *_i32(a,uint32(l1))
I=aI-H
aJ= *_i32(a,uint32(l1)+4048)
d= *_i32(a,uint32(aJ))
J=int32(*_u8(a,uint32(d)))
K=int32(*_u8(a,uint32(J)+uint32(_consts[121])))
if I<K{goto h
}
b=K
i:e= *_i32(a,uint32(l0)+484)
L= *_i32(a,uint32(l1)+4)
N=e-L
O=int32(*_u8(a,uint32(J)+uint32(_consts[122])))
if N<O{goto j
}
c=O
k:f=H*e+L
aK=int32(*_u8(a,uint32(l0)+uint32(_consts[123])))
if aK==0{goto l
}
if l2!=0{goto m
}
aO=int32(*_u8(a,uint32(d)+132))
if aO==0{goto c
}
aP=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
if aP!=0{goto n
}
o:aS=Fn27179(m,l0,l1,l3,1)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aU= *_i32(a,uint32(l0)+216)
aV= *_i32(a,uint32(aU)+80)
af=aS&255
ag=0
if ag<b{goto p
}
ah=ag
q:w=aV+f
x=ah
r:if x!=0{goto s
}
return af
a:return G
h:b=I
goto i
j:c=N
goto k
l:aL= *_i32(a,uint32(l0)+216)
P= *_i32(a,uint32(aL)+80)
Q= *_i32(a,uint32(l0)+uint32(_consts[124]))
if Q!=0{goto t
}
T=0
if T<b{goto u
}
U=T
v:r=U
s=P+f
w:if r==0{goto d
}
if c!=0{goto x
}
y:r=r-1
s=s+e
goto w
d:V=0
W= *_i32(a,uint32(l0)+uint32(_consts[124]))
if W==V{goto z
}
X=0
if X<b{goto A
}
Y=X
B:Z=0
if Z<c{goto C
}
aa=Z
D:t=2147483647
h=V
E:if h==Y{ae=t
goto e
}
i=t
u=f+W
v=aa
F:if v!=0{goto G
}
t=i
h=h+1
goto E
t:R=0
if R<b{goto H
}
S=R
I:q=S
g=f
J:if q==0{goto d
}
if c!=0{goto K
}
L:q=q-1
g=g+e
goto J
H:S=b
goto I
K:base.MemoryCopy(m,P+g,Q+g,c)
goto L
u:U=b
goto v
x:base.MemoryFill(m,s,int32(0),c)
goto y
M:return ae
e:goto M
z:ae=0
goto e
A:Y=b
goto B
C:aa=c
goto D
G:aM= *_i32(a,uint32(l0)+484)
ab=int32(*_u8(a,uint32(u+h*aM)))
if uint32(i)<uint32(ab){goto N
}
ac=ab
O:ad=1
i=ac
u=u+ad
v=v-ad
goto F
N:ac=i
goto O
c:aW=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
if aW!=0{goto P
}
a8=Fn27179(m,l0,l1,l3,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
D=a8
f:ba= *_i32(a,uint32(l0)+216)
bb= *_i32(a,uint32(ba)+80)
aE=D&255
aF=0
if aF<b{goto Q
}
aG=aF
R:E=bb+f
F=aG
S:if F!=0{goto T
}
G=aE
goto a
m:aN=int32(*_u8(a,uint32(l0)+uint32(_consts[125])))
if aN==0{G=p
goto a
}
goto c
n:aQ=int32(*_u16(a,uint32(d)+155))
aR=aQ&65527
*_u16(a,uint32(d)+155)=uint16(aR)
goto o
b:return 0
p:ah=b
goto q
s:if c!=0{goto U
}
V:w=w+e
x=x-1
goto r
U:base.MemoryFill(m,w,af,c)
goto V
P:ai= *_i32(a,uint32(l1)+4056)
aj=0
ak= *_i32(a,uint32(l1)+4060)
if ak!=0{goto W
}
al=aj
X:aY= *_i32(a,uint32(l1)+uint32(_consts[127]))
if ai!=0{goto Y
}
am=aj
Z:an=6
j=aY+am*an+al*an
ao=j+12490
y=Fn27039(m,l3+8,ao,2)
a=m.M
a0=int32(*_u8(a,uint32(l3)+32))
if a0!=0{goto aa
}
ab:a3=int32(*_u16(a,uint32(d)+155))
a4=y<<3&8|a3&65527
*_u16(a,uint32(d)+155)=uint16(a4)
if y&1!=0{goto ac
}
a6=Fn27179(m,l0,l1,l3,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
D=a6
goto f
W:aX=int32(*_u16(a,uint32(ak)+155))
al=int32(uint32(aX)>>3)&1
goto X
Y:aZ=int32(*_u16(a,uint32(ai)+155))
am=int32(uint32(aZ)>>3)&1
goto Z
aa:ap=4
aq=int32(*_u16(a,uint32(j)+uint32(_consts[128])))
ar=int32(uint32(aq)>>(uint(ap)%32))+ap
k=ao
z=0
ad:l=int32(*_u16(a,uint32(k)))
if z<base.I32_extend8_s(y){goto ae
}
as=l-int32(uint32(l)>>(uint(ar)%32))
af: *_u16(a,uint32(k))=uint16(as)
at=z+1
if 1!=at{k=k+2
z=at
goto ad
}
a1=int32(*_u16(a,uint32(j)+uint32(_consts[128])))
a2=a1+base.B2i32(uint32(aq)<32)
*_u16(a,uint32(j)+uint32(_consts[128]))=uint16(a2)
goto ab
ae:as=l+(32768-l)>>(uint(ar)%32)
goto af
ac:au=0
av= *_i32(a,uint32(l0)+uint32(_consts[124]))
if av==au{goto ag
}
aw=0
if aw<b{goto ah
}
ax=aw
ai:ay=0
if ay<c{goto aj
}
az=ay
ak:A=2147483647
n=au
al:if n==ax{aD=A
goto g
}
o=A
B=f+av
C=az
am:if C!=0{goto an
}
A=o
n=n+1
goto al
ao:D=aD
goto f
g:goto ao
ag:aD=0
goto g
ah:ax=b
goto ai
aj:az=c
goto ak
an:a5= *_i32(a,uint32(l0)+484)
aA=int32(*_u8(a,uint32(B+n*a5)))
if uint32(o)<uint32(aA){goto ap
}
aB=aA
aq:aC=1
o=aB
B=B+aC
C=C-aC
goto am
ap:aB=o
goto aq
Q:aG=b
goto R
T:if c!=0{goto ar
}
as:E=E+e
F=F-1
goto S
ar:base.MemoryFill(m,E,aE,c)
goto as
}
func Fn29120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var D,ct,n,d,ag,cu,E,ah,cv,h,ai,s,i,t,u,cw int32
var cx,v,aj,cy,cz,cA,cB,ak,cC,cD,cE,cF,cG,cH,al,cI int32
var cJ,am,cK,w,F,cL,cM,an,x,ao,ap,cN,cO,cP,cQ,b int32
var cR,c,k,l,cS,aq,cT,cU,cV,cW,ar,cX,as,at,au,cY int32
var av,aw,cZ,c0,ax,c1,ay,az,aA,c2,c3,aB,G,aC,aD,aE int32
var aF,c4,c5,aG,aH,c6,aI,c7,c8,aJ,aK,aL,c9,da,aM,aN int32
var db,dc,aO,dd,aP,H,de,df,aQ,aR,aS,I,dg,dh,aT,aU int32
var di,aV,dj,dk,dl,dm,aW,aX,aY,dn,do,dp,dq,aZ,a0,dr int32
var ds,a1,dt,a2,J,du,dv,a3,a4,a5,K,dw,dx,a6,a7,dy int32
var a8,L,a9,dz,ba,bb,bc,N,bd,dA,be,bf,bg,bh,bi,bj int32
var bk,bl,dB,bm,bn,bo,bp,bq,O,br,bs,bt,P,dC,dD,bu int32
var bv,bw,Q,bx,R,dE,dF,by,bz,dG,dH,S,bA,bB,dI,bC int32
var bD,bE,bF,T,bG,dJ,bH,bI,bJ,bK,bL,bM,bN,bO,bP,dK int32
var bQ,dL,bR,dM,dN,bS,dO,dP,bT,dQ,dR,bU,dS,dT,dU,dV int32
var bV,dW,dX,bW,dY,dZ,d0,d1,d2,e,f,d3,d4,d5,bX,g int32
var d6,U,d7,d8,bY,d9,bZ,ea,V,eb,ec,ed,b0,b1,b2,ee int32
var ef,eg,y,eh,ei,W,ej,ek,b3,b4,b5,el,b6,em,en,X int32
var Y,eo,b7,b8,b9,ep,eq,er,es,z,et,ca,cb,Z,aa,A int32
var eu,ab,cc,ac,cd,ad,ce,B,cf,cg,ch,ci,o,ev,ae,ew int32
var C,cj,p,j,ck,ex,ey,cl,q,cm,cn,ez,eA,co,r,cp int32
var eB,eC,eD,eE,eF,eG,cq,eH,eI,eJ,cr,eK,eL,eM,cs,eN int64
var eO,eP,eQ,eR,eS,eT,eU,eV,af int64
D=0
ct=m.G0
n=ct-16
m.G0=n
d= *_i32(a,uint32(l6)+4)
ag=d+l0*72
cu= *_i32(a,uint32(ag)+8)
E=cu+l1<<6
ah=l1<<1
cv= *_i32(a,uint32(ag)+16)
h=int32(*_u16(a,uint32(ah+cv)))
ai=7
s=d+224
i=d+l0*1336+240
t=int32(*_u8(a,uint32(i)))
u= *_i32(a,uint32(l6))
cw=int32(*_u8(a,uint32(u)+uint32(_consts[129])))
cx= *_i32(a,uint32(d)+uint32(_consts[130]))
v= *_i32(a,uint32(cx))
aj=int32(*_u16(a,uint32(v)+155))
cy= *_i32(a,uint32(s+aj&ai<<2)+uint32(_consts[131]))
if cy!=0{x=D
goto e
}
if int32(1)<<(uint(l5)%32)&399376!=0{x=D
goto e
}
if t==0{goto n
}
ak=aj&128
if ak!=0{goto h
}
cC=int32(*_i8(a,uint32(v)+16))
if 0<cC{goto h
}
cD=int32(*_u8(a,uint32(v)+3))
cE=int32(*_u8(a,uint32(cD)+uint32(_consts[134])))
cF=int32(*_u8(a,uint32(cE)+uint32(_consts[135])))
w=cF
F=D
i:cL=Fn29115(m,l5,F,cw)
a=m.M
cM= *_i32(a,uint32(cL<<6+w&255<<2)+uint32(_consts[136]))
if cM!=0{goto o
}
an=0
p:x=an
e:ao=x&255
ap=l5<<(uint(ai)%32)+25324160+ao<<3
cN=int32(*_u8(a,uint32(l6)+13))
if cN!=0{goto q
}
cO= *_i32(a,uint32(d)+uint32(_consts[130]))
cP= *_i32(a,uint32(cO))
cQ= *_i32(a,uint32(i)+72)
b=cQ+l3
cR= *_i32(a,uint32(i)+76)
c=cR+l2
k=n+8
l=0
switch l5{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
default:}
bo=1
bp=l5<<2
bq= *_i32(a,uint32(bp)+uint32(_consts[137]))
if bq<=bo{goto v
}
O=bq
w:br= *_i32(a,uint32(bp)+uint32(_consts[138]))
bs=0
bt=bs
P=bs
x:dC=int32(*_u8(a,uint32(b+P)))
dD=int32(*_i8(a,uint32(int32(uint32(dC)>>3))+uint32(_consts[139])))
bu=bt+dD
bv=P+1
if O!=bv{bt=bu
P=bv
goto x
}
bw=1
if br<=bw{goto y
}
Q=br
z:bx=bu
R=0
A:dE=int32(*_u8(a,uint32(c+R)))
dF=int32(*_i8(a,uint32(int32(uint32(dE)>>3))+uint32(_consts[139])))
by=bx+dF
bz=R+1
if Q!=bz{bx=by
R=bz
goto A
}
dG=int32(*_i8(a,uint32(by)+uint32(_consts[140])))
*_i32(a,uint32(k)+4)=dG
if l0==0{goto B
}
bQ=0
switch l5-4{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8:goto K
case 9:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 13:goto P
case 14:goto Q
default:e=bQ
f=bQ
}
a:d3=int32(*_u8(a,uint32(l4)+uint32(_consts[141])))
d4=int32(*_u8(a,uint32(l5)+uint32(_consts[142])))
d5=int32(*_u8(a,uint32(d4)+uint32(_consts[141])))
if uint32(d5)<uint32(d3){goto R
}
bX=7
S:g=e+f+bX
b: *_i32(a,uint32(k))=g
d6= *_i32(a,uint32(d)+uint32(_consts[143]))
U=d6+l0<<2
d7= *_i32(a,uint32(U+12))
d8= *_i32(a,uint32(d)+uint32(_consts[144]))
bY=1
d9=int32(*_u16(a,uint32(d8+t<<(uint(bY)%32))+78))
bZ=int32(uint32(d9)>>4)
ea= *_i32(a,uint32(U+24))
V=bZ+ea+l1
eb= *_i32(a,uint32(n)+8)
*_u8(a,uint32(V))=uint8(eb)
*_u16(a,uint32(d7+bZ<<(uint(bY)%32)+ah))=uint16(h)
if h==0{goto T
}
ee= *_i32(a,uint32(U))
ef= *_i32(a,uint32(d)+uint32(_consts[144]))
eg=int32(*_u16(a,uint32(ef+t<<1)+78))
y=ee+eg<<2+l1<<6
eh=int32(*_u16(a,uint32(cP)+155))
if 12<uint32(l5){goto j
}
if int32(1)<<(uint(l5)%32)&6160==0{goto j
}
W=1024
k:ej=int32(*_u8(a,uint32(u)+uint32(_consts[145])))
if ej!=0{goto U
}
V:b3=W
W:b4=b3<<2
if b4!=0{goto X
}
Y:b5=d+l5<<6+ao<<2
el= *_i32(a,uint32(b5)+uint32(_consts[146]))
b6=1
*_i32(a,uint32(b5)+uint32(_consts[146]))=el+b6
em=int32(*_u8(a,uint32(u)+uint32(_consts[147])))
if em==b6{goto Z
}
aa:ep= *_i32(a,uint32(y))
if ep==0{z=y
goto l
}
eq=int32(*_u8(a,uint32(V)))
er=int32(*_u8(a,uint32(n)+12))
es=eq|er<<4
*_u8(a,uint32(V))=uint8(es)
z=y
l:if h!=0{goto ab
}
ci=0
ac:o=ci&255
ev= *_i32(a,uint32(i)+76)
ae=ev+l2
ew= *_i32(a,uint32(i)+72)
C=ew+l3
cj=l5<<2
p= *_i32(a,uint32(cj)+uint32(_consts[148]))
j= *_i32(a,uint32(cj)+uint32(_consts[149]))
if o==0{goto ad
}
ck= *_i32(a,uint32(d)+uint32(_consts[150]))
if ck<0{goto ae
}
if j==0{goto f
}
base.MemoryFill(m,C,o,j)
f:cn= *_i32(a,uint32(d)+uint32(_consts[151]))
if 0<=cn{goto g
}
ez=int32(*_u8(a,uint32(l4)+uint32(_consts[152])))
eA= *_i32(a,uint32(s+l0*1336+24))
co=(ez+cn>>(uint(eA+3)%32))>>2-l2
if p<co{goto af
}
r=co
ag:if r!=0{goto ah
}
ai:cp=p-r
if cp==0{goto d
}
base.MemoryFill(m,r+ae,int32(0),cp)
d:m.G0=n+16
return
n:cz= *_i32(a,uint32(d)+uint32(_consts[132]))
cA= *_i32(a,uint32(d)+uint32(_consts[133]))
cB=int32(*_u8(a,uint32(cz+cA*l2+l3)))
x=cB
goto e
h:cG= *_i32(a,uint32(d)+uint32(_consts[132]))
cH= *_i32(a,uint32(d)+uint32(_consts[133]))
al=s+t*1336
cI= *_i32(a,uint32(al)+24)
cJ= *_i32(a,uint32(al)+20)
am=int32(*_u8(a,uint32(int32(int64(cG+cH*(l2<<(uint(cI)%32)))+int64(l3<<(uint(cJ)%32))))))
if ak!=0{w=am
F=1
goto i
}
cK=int32(*_i8(a,uint32(v)+16))
w=am
F=base.B2i32(0<cK)
goto i
o:an=w
goto p
q:z=E
goto l
c:g=0
goto b
u:a2=l
J=l
aj:du=int32(*_u8(a,uint32(b+J)))
dv=int32(*_i8(a,uint32(int32(uint32(du)>>3))+uint32(_consts[139])))
a3=a2+dv
a4=J+1
if a4!=8{a2=a3
J=a4
goto aj
}
a5=a3
K=0
ak:dw=int32(*_u8(a,uint32(c+K)))
dx=int32(*_i8(a,uint32(int32(uint32(dw)>>3))+uint32(_consts[139])))
a6=a5+dx
a7=K+1
if a7!=8{a5=a6
K=a7
goto ak
}
dy=int32(*_i8(a,uint32(a6)+uint32(_consts[140])))
*_i32(a,uint32(k)+4)=dy
if l0==0{goto al
}
eB= *_i64(a,uint32(b))
bm=10
if uint32((l4-bm)&255)<6{goto am
}
bn=7
an:eC= *_i64(a,uint32(c))
g=base.B2i32(eB!=0)+bn+base.B2i32(eC!=0)
goto b
t:aP=l
H=l
ao:de=int32(*_u8(a,uint32(b+H)))
df=int32(*_i8(a,uint32(int32(uint32(de)>>3))+uint32(_consts[139])))
aQ=aP+df
aR=H+1
if aR!=4{aP=aQ
H=aR
goto ao
}
aS=aQ
I=0
ap:dg=int32(*_u8(a,uint32(c+I)))
dh=int32(*_i8(a,uint32(int32(uint32(dg)>>3))+uint32(_consts[139])))
aT=aS+dh
aU=I+1
if aU!=4{aS=aT
I=aU
goto ap
}
di=int32(*_i8(a,uint32(aT)+uint32(_consts[140])))
*_i32(a,uint32(k)+4)=di
if l0==0{goto aq
}
ds= *_i32(a,uint32(b))
if int32(1)<<(uint(l4)%32)&3211136!=0{goto ar
}
a1=7
as:dt= *_i32(a,uint32(c))
g=base.B2i32(ds!=0)+a1+base.B2i32(dt!=0)
goto b
s:ay=l
az=1
aA=l
at:c2=int32(*_u8(a,uint32(b+aA)))
c3=int32(*_i8(a,uint32(int32(uint32(c2)>>3))+uint32(_consts[139])))
aB=ay+c3
G=1
aC=0
if az&G!=0{ay=aB
az=aC
aA=G
goto at
}
aD=aB
aE=aC
aF=G
au:c4=int32(*_u8(a,uint32(c+aE)))
c5=int32(*_i8(a,uint32(int32(uint32(c4)>>3))+uint32(_consts[139])))
aG=aD+c5
aH=1
if aF&aH!=0{aD=aG
aE=aH
aF=0
goto au
}
c6=int32(*_i8(a,uint32(aG)+uint32(_consts[140])))
*_i32(a,uint32(k)+4)=c6
if l0==0{goto av
}
dc=int32(*_u16(a,uint32(b)))
if int32(1)<<(uint(l4)%32)&3997680!=0{goto aw
}
aO=7
ax:dd=int32(*_u16(a,uint32(c)))
g=base.B2i32(dc!=0)+aO+base.B2i32(dd!=0)
goto b
r:cS=int32(*_u8(a,uint32(b)))
aq=3
cT=int32(*_i8(a,uint32(int32(uint32(cS)>>(uint(aq)%32)))+uint32(_consts[139])))
cU=int32(*_u8(a,uint32(c)))
cV=int32(*_i8(a,uint32(int32(uint32(cU)>>(uint(aq)%32)))+uint32(_consts[139])))
cW=int32(*_i8(a,uint32(cT+cV)+uint32(_consts[140])))
*_i32(a,uint32(k)+4)=cW
if l0==0{goto ay
}
c0=int32(*_u8(a,uint32(b)))
if l4!=0{goto az
}
ax=7
aA:c1=int32(*_u8(a,uint32(c)))
g=base.B2i32(c0!=0)+ax+base.B2i32(c1!=0)
goto b
ay:if l4==0{goto c
}
ar=4
cX=int32(*_u8(a,uint32(b)))
as=cX&7
if uint32(ar)<=uint32(as){goto aB
}
at=as
aC:au=4
cY=int32(*_u8(a,uint32(c)))
av=cY&7
if uint32(au)<=uint32(av){goto aD
}
aw=av
aE:cZ=int32(*_u8(a,uint32(at*5+aw)+uint32(_consts[153])))
g=cZ
goto b
aB:at=ar
goto aC
aD:aw=au
goto aE
az:ax=10
goto aA
av:if l4==3{goto c
}
aI=4
c7=int32(*_u8(a,uint32(b)+1))
c8=int32(*_u8(a,uint32(b)))
aJ=(c7|c8)&7
if uint32(aI)<=uint32(aJ){goto aF
}
aK=aJ
aG:aL=4
c9=int32(*_u8(a,uint32(c)+1))
da=int32(*_u8(a,uint32(c)))
aM=(c9|da)&7
if uint32(aL)<=uint32(aM){goto aH
}
aN=aM
aI:db=int32(*_u8(a,uint32(aK*5+aN)+uint32(_consts[153])))
g=db
goto b
aF:aK=aI
goto aG
aH:aN=aL
goto aI
aw:aO=10
goto ax
aq:if l4==6{goto c
}
aV=4
dj=int32(*_u8(a,uint32(b)+3))
dk=int32(*_u8(a,uint32(b)+2))
dl=int32(*_u8(a,uint32(b)+1))
dm=int32(*_u8(a,uint32(b)))
aW=(dj|(dk|(dl|dm)))&7
if uint32(aV)<=uint32(aW){goto aJ
}
aX=aW
aK:aY=4
dn=int32(*_u8(a,uint32(c)+3))
do=int32(*_u8(a,uint32(c)+2))
dp=int32(*_u8(a,uint32(c)+1))
dq=int32(*_u8(a,uint32(c)))
aZ=(dn|(do|(dp|dq)))&7
if uint32(aY)<=uint32(aZ){goto aL
}
a0=aZ
aM:dr=int32(*_u8(a,uint32(aX*5+a0)+uint32(_consts[153])))
g=dr
goto b
aJ:aX=aV
goto aK
aL:a0=aY
goto aM
ar:a1=10
goto as
al:if l4==9{goto c
}
a8=0
L=a8
a9=a8
aN:dz=int32(*_u8(a,uint32(b+L)))
ba=a9|dz
bb=L+1
if bb!=8{L=bb
a9=ba
goto aN
}
bc=0
N=bc
bd=bc
aO:dA=int32(*_u8(a,uint32(N+c)))
be=bd|dA
bf=N+1
if bf!=8{N=bf
bd=be
goto aO
}
bg=4
bh=ba&7
if uint32(bg)<=uint32(bh){goto aP
}
bi=bh
aQ:bj=4
bk=be&7
if uint32(bj)<=uint32(bk){goto aR
}
bl=bk
aS:dB=int32(*_u8(a,uint32(bi*5+bl)+uint32(_consts[153])))
g=dB
goto b
aP:bi=bg
goto aQ
aR:bl=bj
goto aS
am:bn=bm
goto an
v:O=bo
goto w
y:Q=bw
goto z
B:dH=int32(*_u8(a,uint32(l5)+uint32(_consts[142])))
if l4==dH{goto c
}
S=b
bA=0
bB=O
aT:dI=int32(*_u8(a,uint32(S)))
bC=bA|dI
bD=1
bE=bB-bD
if bE!=0{S=S+bD
bA=bC
bB=bE
goto aT
}
bF=0
T=c
bG=Q
aU:dJ=int32(*_u8(a,uint32(T)))
bH=bF|dJ
bI=1
bJ=bG-bI
if bJ!=0{bF=bH
T=T+bI
bG=bJ
goto aU
}
bK=4
bL=bC&7
if uint32(bK)<=uint32(bL){goto aV
}
bM=bL
aW:bN=4
bO=bH&7
if uint32(bN)<=uint32(bO){goto aX
}
bP=bO
aY:dK=int32(*_u8(a,uint32(bM*5+bP)+uint32(_consts[153])))
g=dK
goto b
aV:bM=bK
goto aW
aX:bP=bN
goto aY
Q:d2= *_i32(a,uint32(c))
eT= *_i64(a,uint32(b)+8)
eU= *_i64(a,uint32(b))
e=base.B2i32(eT|eU!=0)
f=base.B2i32(d2!=0)
goto a
P:d1= *_i32(a,uint32(b))
eR= *_i64(a,uint32(c)+8)
eS= *_i64(a,uint32(c))
e=base.B2i32(d1!=0)
f=base.B2i32(eR|eS!=0)
goto a
O:d0=int32(*_u16(a,uint32(c)))
eQ= *_i64(a,uint32(b))
e=base.B2i32(eQ!=0)
f=base.B2i32(d0!=0)
goto a
N:eP= *_i64(a,uint32(c))
dZ=int32(*_u16(a,uint32(b)))
e=base.B2i32(dZ!=0)
f=base.B2i32(eP!=0)
goto a
M:dX=int32(*_u8(a,uint32(c)))
bW=0
dY= *_i32(a,uint32(b))
e=base.B2i32(dY!=bW)
f=base.B2i32(dX!=bW)
goto a
L:dV= *_i32(a,uint32(c))
bV=0
dW=int32(*_u8(a,uint32(b)))
e=base.B2i32(dW!=bV)
f=base.B2i32(dV!=bV)
goto a
K:eM= *_i64(a,uint32(c))
cs=0
eN= *_i64(a,uint32(b)+8)
eO= *_i64(a,uint32(b))
e=base.B2i32(eN|eO!=cs)
f=base.B2i32(eM!=cs)
goto a
J:eJ= *_i64(a,uint32(b))
cr=0
eK= *_i64(a,uint32(c)+8)
eL= *_i64(a,uint32(c))
e=base.B2i32(eJ!=cr)
f=base.B2i32(eK|eL!=cr)
goto a
C:eF= *_i64(a,uint32(c)+8)
eG= *_i64(a,uint32(c))
cq=0
eH= *_i64(a,uint32(b)+8)
eI= *_i64(a,uint32(b))
e=base.B2i32(eH|eI!=cq)
f=base.B2i32(eF|eG!=cq)
goto a
I:dU= *_i32(a,uint32(c))
eE= *_i64(a,uint32(b))
e=base.B2i32(eE!=0)
f=base.B2i32(dU!=0)
goto a
H:eD= *_i64(a,uint32(c))
dT= *_i32(a,uint32(b))
e=base.B2i32(dT!=0)
f=base.B2i32(eD!=0)
goto a
G:dR=int32(*_u16(a,uint32(c)))
bU=0
dS= *_i32(a,uint32(b))
e=base.B2i32(dS!=bU)
f=base.B2i32(dR!=bU)
goto a
F:dP= *_i32(a,uint32(c))
bT=0
dQ=int32(*_u16(a,uint32(b)))
e=base.B2i32(dQ!=bT)
f=base.B2i32(dP!=bT)
goto a
E:dN=int32(*_u8(a,uint32(c)))
bS=0
dO=int32(*_u16(a,uint32(b)))
e=base.B2i32(dO!=bS)
f=base.B2i32(dN!=bS)
goto a
D:dL=int32(*_u16(a,uint32(c)))
bR=0
dM=int32(*_u8(a,uint32(b)))
e=base.B2i32(dM!=bR)
f=base.B2i32(dL!=bR)
goto a
R:bX=10
goto S
T:ec= *_i32(a,uint32(i)+76)
ed= *_i32(a,uint32(i)+72)
b0=l5<<2
b1= *_i32(a,uint32(b0)+uint32(_consts[148]))
b2= *_i32(a,uint32(b0)+uint32(_consts[149]))
if b2==0{goto aZ
}
base.MemoryFill(m,ed+l3,int32(0),b2)
aZ:if b1==0{goto a0
}
base.MemoryFill(m,ec+l2,int32(0),b1)
a0:goto d
j:if uint32((l5-17)&255)<2{W=512
goto k
}
ei= *_i32(a,uint32(l5<<2)+uint32(_consts[154]))
W=ei
goto k
U:ek= *_i32(a,uint32(u+253536+eh&7<<2)+132)
if ek&64!=0{b3=0
goto W
}
goto V
X:base.MemoryCopy(m,y,E,b4)
goto Y
Z:en= *_i32(a,uint32(ap))
eV= *_i64(a,uint32(d)+uint32(_consts[155]))
X=en+h<<1-2
Y=h
af=eV
a1:if!(Y<=0){eo=int32(*_i16(a,uint32(X)))
b7=2
b8= *_i32(a,uint32(E+eo<<(uint(b7)%32)))
b9=b8>>31
X=X-b7
Y=Y-1
af=af+base.I64_extend_i32_u(b8^b9-b9)
goto a1
}
*_i64(a,uint32(d)+uint32(_consts[155]))=af
goto aa
ab:et= *_i32(a,uint32(ap))
ca=0
if ca<h{goto a2
}
cb=ca
a3:Z=et
aa=cb
A=0
a4:if aa==0{ad=A
goto m
}
eu=int32(*_i16(a,uint32(Z)))
ab= *_i32(a,uint32(z+eu<<2))
if ab!=0{goto a5
}
cd=A
a6:Z=Z+2
aa=aa-1
A=cd
goto a4
a2:cb=h
goto a3
a7:ce=7
if ce<=ad{goto a8
}
B=ad
a9:cf= *_i32(a,uint32(z))
if cf!=0{goto ba
}
cg=B
bb:if cf<0{goto bc
}
ch=cg
bd:ci=ch
goto ac
m:goto a7
a5:cc=ab>>31
ac=A+(ab^cc-cc)
if 7<ac{ad=ac
goto m
}
cd=ac
goto a6
a8:B=ce
goto a9
ba:cg=B+16
goto bb
bc:ch=B|8
goto bd
g:if p==0{goto d
}
base.MemoryFill(m,ae,o,p)
goto d
ad:if j==0{goto g
}
base.MemoryFill(m,C,int32(0),j)
goto g
ae:ex=int32(*_u8(a,uint32(l4)+uint32(_consts[156])))
ey= *_i32(a,uint32(s+l0*1336+20))
cl=(ex+ck>>(uint(ey+3)%32))>>2-l3
if j<cl{goto be
}
q=cl
bf:if q!=0{goto bg
}
bh:cm=j-q
if cm==0{goto f
}
base.MemoryFill(m,q+C,int32(0),cm)
goto f
be:q=j
goto bf
bg:base.MemoryFill(m,C,o,q)
goto bh
af:r=p
goto ag
ah:base.MemoryFill(m,ae,o,r)
goto ai
}
func Fn29177(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,f,g,h,i,j,k,l,n,o,p,q,r,s,t,ag int64
var ah,ai,aj,ak,al,am int64
var c,aa,ab,ac,u,v,w,x,y,z,A,B,C,D,E,F int32
var G,e,b,H,I,J,K,L,N,O,P,Q,R,S,ad,ae int32
var af,an,ao,ap,aq,ar,as,at,au,av,aw int32
var T,U,V,W,X,Y,Z,ax,ay,az float64
d=0
c=0
T=float64(0)
*_i64(a,uint32(l0)+48)=d
if c<l2{aa=l2
}else{aa=c
}
ab=0
if ab<l3{ac=l3
}else{ac=ab
}
u=l1
v= -1
f=d
w=c
U=T
x=c
g=d
y=c
z=c
A=c
h=d
i=d
B=c
C=c
D=c
E=c
V=T
F=c
j=d
k=d
W=T
l=d
G=c
for{if base.B2i32(G==aa)==0{e=v
b=u
n=f
H=w
X=U
I=x
o=g
J=y
K=z
L=A
p=h
q=i
N=B
O=C
P=D
Q=E
Y=V
R=F
r=j
s=k
Z=W
t=l
S=ac
for{if S!=0{ad= *_i32(a,uint32(b+68))
if ad!= -1{ae=ad
}else{ae=e
}
if e== -1{af=ae
}else{af=e
}
ag= *_i64(a,uint32(b))
ah= *_i64(a,uint32(b+96))
an= *_i32(a,uint32(b+88))
ao= *_i32(a,uint32(b+80))
ai= *_i64(a,uint32(b+104))
ap= *_i32(a,uint32(b+92))
aq= *_i32(a,uint32(b+84))
ar= *_i32(a,uint32(b+76))
aj= *_i64(a,uint32(b+32))
ak= *_i64(a,uint32(b+24))
as= *_i32(a,uint32(b+48))
at= *_i32(a,uint32(b+72))
ax= *_f64(a,uint32(b+56))
au= *_i32(a,uint32(b+40))
av= *_i32(a,uint32(b- -64))
ay= *_f64(a,uint32(b+112))
aw= *_i32(a,uint32(b+44))
al= *_i64(a,uint32(b+8))
am= *_i64(a,uint32(b+16))
az= *_f64(a,uint32(b+120))
e=af
b=b+128
n=n+ah
H=H+an
X=base.F64_add(ax,X)
I=I+ao
o=o+ai
J=J+ap
K=K+aq
L=L+ar
p=p+aj
q=q+ak
N=N+as
O=O+at
P=P+au
Q=Q+av
Y=base.F64_add(ay,Y)
R=R+aw
r=r+al
s=s+am
Z=base.F64_add(az,Z)
t=t+ag
S=S-1
continue
}
break
break
}
u=u+l3<<7
v=e
f=n
w=H
U=X
x=I
g=o
y=J
z=K
A=L
h=p
i=q
B=N
C=O
D=P
E=Q
V=Y
F=R
j=r
k=s
W=Z
l=t
G=G+1
continue
}
break
break
}
*_i64(a,uint32(l0)+16)=k
*_f64(a,uint32(l0)+120)=W
*_f64(a,uint32(l0)+112)=V
*_i32(a,uint32(l0)+44)=F
*_i64(a,uint32(l0)+8)=j
*_i32(a,uint32(l0)+64)=E
*_i32(a,uint32(l0)+72)=C
*_f64(a,uint32(l0)+56)=U
*_i32(a,uint32(l0)+40)=D
*_i32(a,uint32(l0)+48)=B
*_i64(a,uint32(l0)+104)=g
*_i32(a,uint32(l0)+92)=y
*_i32(a,uint32(l0)+84)=z
*_i32(a,uint32(l0)+76)=A
*_i64(a,uint32(l0)+32)=h
*_i64(a,uint32(l0)+24)=i
*_i64(a,uint32(l0)+96)=f
*_i32(a,uint32(l0)+88)=w
*_i32(a,uint32(l0)+80)=x
*_i64(a,uint32(l0))=l
*_i32(a,uint32(l0)+68)=v
return
}
func Fn29308(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,Y,j,Z,k,C,D,E,l,b,d,n,o,F,e,G int32
var H,I,J,aa,ab,f,p,K,L,g,q,N,r,s,t,O int32
var u,v,w,P,Q,R,S,ac,ad,h,x,T,U,y,z,A int32
var V int32
var ae,af,B,ag,ah,ai,i,aj,ak,W,X float32
c=0
Y=m.G0
j=Y-1024
m.G0=j
Z= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+8)
if c<k{C=k
}else{C=c
}
D=l1+96
E=l1+52
l=l0
b=Z
d=c
n=c
for{if d==C{break
}
u=0
v=d<<2
w= *_i32(a,uint32(l1+12+v))
if u<w{P=w
}else{P=u
}
Q=0
if Q<b{R=b
}else{R=Q
}
S=j+n<<9
ac= *_i32(a,uint32(v+D))
ad= *_i32(a,uint32(v+E))
h=u
x=ad
for{if h==P{break
}
U=h<<2
ai= *_f32(a,uint32(ac+U))
y=R
z=l
i=ai
A=x
for{if y!=0{aj= *_f32(a,uint32(A))
ak= *_f32(a,uint32(z))
V=4
y=y-1
z=z+V
i=base.F32_add(base.F32_mul(aj,ak),i)
A=A+V
continue
}
break
break
}
W=float32(0)
if base.F32_gt(i,W)!=0{X=i
}else{X=W
}
*_f32(a,uint32(S+U))=X
h=h+1
x=x+b<<2
continue
break
}
T=1
l=S
b=w
d=d+T
n=n^T
continue
break
}
o=0
if o<b{F=b
}else{F=o
}
e= *_i32(a,uint32(l1)+4)
G=0
if G<e{H=e
}else{H=G
}
I=2
J=k<<(uint(I)%32)
aa= *_i32(a,uint32(D+J))
ab= *_i32(a,uint32(J+E))
f=o
p=ab
for{if f==H{break
}
N=f<<2
af= *_f32(a,uint32(aa+N))
r=F
s=l
B=af
t=p
for{if r!=0{ag= *_f32(a,uint32(t))
ah= *_f32(a,uint32(s))
O=4
r=r-1
s=s+O
B=base.F32_add(base.F32_mul(ag,ah),B)
t=t+O
continue
}
break
break
}
*_f32(a,uint32(l2+N))=B
f=f+1
p=p+b<<(uint(I)%32)
continue
break
}
K=0
if K<e{L=e
}else{L=K
}
g=l2
q=L
for{if q!=0{ae= *_f32(a,uint32(g))
*_f32(a,uint32(g))=base.F32_mul(base.F32_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_promote_f32(base.F32_mul(ae,float32(512))),float64(0.5)))),float32(0.001953125))
g=g+4
q=q-1
continue
}
break
break
}
m.G0=j+1024
return
}
func Fn29630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var b,ay,P,Q,n,R,az,o,p,aA,aB,aC,aD,B,q,S int32
var C,T,aE,D,U,r,V,E,F,aF,aG,s,W,c,G,H int32
var X,g,e,Y,aH,aI,aJ,aK,Z,aa,t,ab,u,f,h,v int32
var ac,aL,aM,ad,I,ae,af,ag,J,aN,aO,aP,ah,i,j,w int32
var x,ai,k,l,aj,ak,al,y,am,an,z,A,ao,ap,K,aq int32
var ar,aQ,as,d,aR,at,aS,aT,aU,au,aV,aW,aX,L,av,aY int32
var aZ,a0,a1,a2,a3 int32
var N,aw,O,ax,a4,a5,a6,a7,a8 int64
b=l2
ay= *_i32(a,uint32(l1)+uint32(_consts[130]))
P= *_i32(a,uint32(ay))
Q=1
n=l0+243744
if 7<uint32((b-Q)&255){o=0
goto d
}
R= *_i32(a,uint32(n+b<<2+216))
if R== -1{o=0
goto d
}
az= *_i32(a,uint32(n+R<<2+396))
o=az
d:if o!=0{goto k
}
p=0
l:aA= *_i32(a,uint32(p)+24)
aB= *_i32(a,uint32(l0)+uint32(_consts[157]))
if aA==aB{goto m
}
B=Q
n:q=l1+224
S=0
C= *_i32(a,uint32(l0+b<<2)+uint32(_consts[159]))
if 7<uint32((b-1)&255){D=S
goto e
}
T= *_i32(a,uint32(l0+b&255<<2)+uint32(_consts[160]))
if T== -1{D=0
goto e
}
aE= *_i32(a,uint32(l0+T<<2)+uint32(_consts[161]))
D=aE
e:if D!=C{goto o
}
U=S
p:if C!=0{goto q
}
r=0
r:V=b<<2
E=l1+V
F=2147483647
*_i32(a,uint32(E)+uint32(_consts[162]))=F
*_i32(a,uint32(E)+uint32(_consts[163]))=F
*_i32(a,uint32(E)+uint32(_consts[164]))=F
aF= *_i32(a,uint32(l0)+uint32(_consts[165]))
aG=int32(*_u8(a,uint32(aF)+77))
*_i32(a,uint32(l3+V+512))= -2147450880
s=0
W=B&base.B2i32(r!=s)
if W!=0{goto s
}
c=p
t:if c==0{goto a
}
G=l1+11376
if aG!=0{goto u
}
H=3
v:if r!=0{g=s
goto c
}
if 7<uint32((b-1)&255){g=s
goto c
}
X= *_i32(a,uint32(l0+b<<2)+uint32(_consts[160]))
if X== -1{g=s
goto c
}
g=l0+X<<4+244012
c:e=l4+b*60
Y=0
aH= *_i32(a,uint32(c)+40)
*_i32(a,uint32(e))=aH
aI= *_i32(a,uint32(c)+32)
*_i32(a,uint32(e)+16)=aI
aJ= *_i32(a,uint32(c)+44)
*_i32(a,uint32(e)+20)=aJ
aK= *_i32(a,uint32(c)+48)
*_i32(a,uint32(e)+40)=aK
Z= *_i32(a,uint32(c)+36)
*_i32(a,uint32(e)+36)=Z
*_i32(a,uint32(e)+56)=Z
if Y<H{goto w
}
aa=Y
x:t= *_i32(a,uint32(q)+4)
ab=1
u= *_i32(a,uint32(q))
f=e
h=0
v=l1+248
y:if base.B2i32(h==aa)==0{goto z
}
ak=l1+4664
al=l1+6520
y=0
am=l1+12568
Fn26978(m,n,q,P,b,l1+12536,ak,al,y,am,l1+12600)
a=m.M
an=4
a4= *_i64(a,uint32(al+b<<(uint(an)%32)))
*_i64(a,uint32(l1+b<<3)+uint32(_consts[167]))=a4
z=G+b<<5
A=ak+b<<6
a5= *_i64(a,uint32(A))
*_i64(a,uint32(z))=a5
a6= *_i64(a,uint32(A)+8)
*_i64(a,uint32(z)+8)=a6
a7= *_i64(a,uint32(A)+16)
*_i64(a,uint32(z)+16)=a7
a8= *_i64(a,uint32(A)+24)
*_i64(a,uint32(z)+24)=a8
ao=int32(*_u8(a,uint32(l0)+uint32(_consts[168])))
ap=b<<2
K=l3+ap
aq=K+416
ar=K+448
aQ=m.G0
as=16
d=aQ-as
m.G0=d
aR=255
*_u8(a,uint32(d)+15)=uint8(aR)
*_u8(a,uint32(d)+14)=uint8(b)
at=d+14
Fn27629(m,d+8,y,at,y,G)
a=m.M
aS= *_i32(a,uint32(d)+8)
*_i32(a,uint32(aq))=aS
Fn27632(m,aq,ao)
a=m.M
Fn27629(m,d+an,y,at,1,G)
a=m.M
aT= *_i32(a,uint32(d)+4)
*_i32(a,uint32(ar))=aT
Fn27632(m,ar,ao)
a=m.M
m.G0=d+as
aU= *_i32(a,uint32(am+ap))
*_i32(a,uint32(K+480))=aU
au=0
aV= *_i32(a,uint32(l0)+uint32(_consts[169]))
if aV!=0{L=au
goto f
}
aW= *_i32(a,uint32(l0)+uint32(_consts[170]))
if aW<=0{L=au
goto f
}
aX=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
L=base.B2i32(aX==1)
f:if l7!=0{goto a
}
if uint32(l5)<3{goto a
}
if(L|B)&1!=0{goto a
}
if l6!=0{goto A
}
av=0
B:if av!=0{goto a
}
aY= *_i32(a,uint32(e))
aZ= *_i32(a,uint32(c)+32)
Fn29537(m,l0,l1,aY,aZ,b,l5)
a=m.M
a0=m.ExcPending
if a0!=0{goto g
}
a:a1=int32(*_u8(a,uint32(l0)+uint32(_consts[166])))
if a1==1{goto C
}
h: *_u8(a,uint32(l8))=uint8(W)
a3=1
*_u8(a,uint32(P)+25)=uint8(a3)
return
k:p=o+1228
goto l
m:aC= *_i32(a,uint32(p)+16)
aD= *_i32(a,uint32(l0)+uint32(_consts[158]))
B=base.B2i32(aC!=aD)
goto n
o:U=C+1228
goto p
q:r=U
goto r
s:c=r
goto t
u:H=1
goto v
w:aa=H
goto x
z:ac= *_i32(a,uint32(v))
aL= *_i32(a,uint32(l1)+uint32(_consts[130]))
aM= *_i32(a,uint32(aL))
ad=int32(*_u8(a,uint32(aM)))
if u&ab==0{I=u
goto i
}
if ac==0{I=u
goto i
}
I=u-base.B2i32(int32(1)<<(uint(ad)%32)&131077!=0)
i:if h!=0{goto D
}
ae=24
E:if h!=0{goto F
}
af=16
G:ag= *_i32(a,uint32(v-4))
if t&ab==0{J=t
goto j
}
if ag==0{J=t
goto j
}
J=t-base.B2i32(int32(1)<<(uint(ad)%32)&65539!=0)
j:aN= *_i32(a,uint32(c+ae))
aO= *_i32(a,uint32(c+af))
aP= *_i32(a,uint32(f+16))
ah=2
i=I<<(uint(ah)%32)>>(uint(ac)%32)
j=J<<(uint(ah)%32)>>(uint(ag)%32)
if g==0{k=j
l=i
goto b
}
w= *_i32(a,uint32(g))
if w== -1{k=j
l=i
goto b
}
x= *_i32(a,uint32(g)+4)
if x== -1{k=j
l=i
goto b
}
ai=16384
if base.B2i32(w==ai)&base.B2i32(x==ai)!=0{k=j
l=i
goto b
}
N=base.I64_extend_i32_s(w<<3-131072)+base.I64_extend_i32_s(w)*base.I64_extend_i32_s(j)
if N<0{goto H
}
aw=int64(uint64(N+128)>>8)
I:O=base.I64_extend_i32_s(x<<3-131072)+base.I64_extend_i32_s(x)*base.I64_extend_i32_s(i)
if O<0{goto J
}
ax=int64(uint64(O+128)>>8)
K:k=base.I32_wrap_i64(aw)>>6
l=base.I32_wrap_i64(ax)>>6
b:aj= *_i32(a,uint32(f))
*_i32(a,uint32(f+12))=aN
*_i32(a,uint32(f+8))=aO
*_i32(a,uint32(f+4))=aj
*_i32(a,uint32(f))=aj+l*aP+k
f=f+20
h=h+1
v=v+1336
goto y
D:ae=28
goto E
F:af=20
goto G
H:aw=0-int64(uint64(128-N)>>8)
goto I
J:ax=0-int64(uint64(128-O)>>8)
goto K
A:av=base.B2i32(b!=1)
goto B
g:return
C:Fn26796(m,n,q)
a=m.M
a2=m.ExcPending
if a2!=0{goto g
}
goto h
goto h
}
func Fn30021(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,b,aq int32
var H,I,ar,as,at,J,K,L,N,O,P,Q,R,S,T,U int32
var V,W,X,au,Y,Z,av,aw,ax,aa,ab,ac,ad,ae,af,ay int32
var ag,ah,az,aA,aB,ai,aj,ak,al,am,an,aC,ao,ap,aD,aE int32
var aF int32
c=int32(*_i16(a,uint32(l0)+352))
d=int32(*_i16(a,uint32(l0)+288))
e=c+d
f=int32(*_i16(a,uint32(l0)+320))
g=int32(*_i16(a,uint32(l0)+256))
h=f+g
i=e+h
j=int32(*_i16(a,uint32(l0)+96))
k=int32(*_i16(a,uint32(l0)+32))
l=j+k
n=int32(*_i16(a,uint32(l0)+64))
o=int32(*_i16(a,uint32(l0)))
p=n+o
q=l+p
r=i+q
s=int32(*_i16(a,uint32(l0)+480))
t=int32(*_i16(a,uint32(l0)+416))
u=s+t
v=int32(*_i16(a,uint32(l0)+448))
w=int32(*_i16(a,uint32(l0)+384))
x=v+w
y=u+x
z=int32(*_i16(a,uint32(l0)+224))
A=int32(*_i16(a,uint32(l0)+160))
B=z+A
C=int32(*_i16(a,uint32(l0)+192))
D=int32(*_i16(a,uint32(l0)+128))
E=C+D
F=B+E
G=y+F
b=1
aq=int32(uint32(r-G)>>(uint(b)%32))
*_u16(a,uint32(l1)+24)=uint16(aq)
H=q-i
I=F-y
ar=int32(uint32(H-I)>>(uint(b)%32))
*_u16(a,uint32(l1)+16)=uint16(ar)
as=int32(uint32(H+I)>>(uint(b)%32))
*_u16(a,uint32(l1)+8)=uint16(as)
at=int32(uint32(r+G)>>(uint(b)%32))
*_u16(a,uint32(l1))=uint16(at)
J=d-c
K=g-f
L=J+K
N=k-j
O=o-n
P=N+O
Q=L+P
R=t-s
S=w-v
T=R+S
U=A-z
V=D-C
W=U+V
X=T+W
au=int32(uint32(Q-X)>>(uint(b)%32))
*_u16(a,uint32(l1)+26)=uint16(au)
Y=P-L
Z=W-T
av=int32(uint32(Y-Z)>>(uint(b)%32))
*_u16(a,uint32(l1)+18)=uint16(av)
aw=int32(uint32(Y+Z)>>(uint(b)%32))
*_u16(a,uint32(l1)+10)=uint16(aw)
ax=int32(uint32(Q+X)>>(uint(b)%32))
*_u16(a,uint32(l1)+2)=uint16(ax)
aa=K-J
ab=O-N
ac=aa+ab
ad=S-R
ae=V-U
af=ad+ae
ay=int32(uint32(ac-af)>>(uint(b)%32))
*_u16(a,uint32(l1)+28)=uint16(ay)
ag=ab-aa
ah=ae-ad
az=int32(uint32(ag-ah)>>(uint(b)%32))
*_u16(a,uint32(l1)+20)=uint16(az)
aA=int32(uint32(ah+ag)>>(uint(b)%32))
*_u16(a,uint32(l1)+12)=uint16(aA)
aB=int32(uint32(ac+af)>>(uint(b)%32))
*_u16(a,uint32(l1)+4)=uint16(aB)
ai=h-e
aj=p-l
ak=ai+aj
al=x-u
am=E-B
an=al+am
aC=int32(uint32(ak-an)>>(uint(b)%32))
*_u16(a,uint32(l1)+30)=uint16(aC)
ao=aj-ai
ap=am-al
aD=int32(uint32(ao-ap)>>(uint(b)%32))
*_u16(a,uint32(l1)+22)=uint16(aD)
aE=int32(uint32(ao+ap)>>(uint(b)%32))
*_u16(a,uint32(l1)+14)=uint16(aE)
aF=int32(uint32(ak+an)>>(uint(b)%32))
*_u16(a,uint32(l1)+6)=uint16(aF)
return
}
func Fn30072(m*base.Module){a:=m.M
var G,H,e,I,d,b,f,g,h,i,j,k,l,n,o,p int32
var q,r,s,c,t,u,v,w,x,y,z,A,B,C,D,E int32
var F,J int32
G= *(*int32)(unsafe.Add(a,_consts[172]))
H= *(*int32)(unsafe.Add(a,_consts[173]))
if G!=H{e= *(*int32)(unsafe.Add(a,_consts[172]))
I= *(*int32)(unsafe.Add(a,_consts[174]))
if e!=I{d=18890
*(*int32)(unsafe.Add(a,_consts[175]))=d
*(*int32)(unsafe.Add(a,_consts[176]))=d
*(*int32)(unsafe.Add(a,_consts[177]))=18891
*(*int32)(unsafe.Add(a,_consts[178]))=18892
*(*int32)(unsafe.Add(a,_consts[179]))=18893
*(*int32)(unsafe.Add(a,_consts[180]))=18894
*(*int32)(unsafe.Add(a,_consts[181]))=18895
*(*int32)(unsafe.Add(a,_consts[182]))=18896
*(*int32)(unsafe.Add(a,_consts[183]))=18897
*(*int32)(unsafe.Add(a,_consts[184]))=18898
*(*int32)(unsafe.Add(a,_consts[185]))=18899
*(*int32)(unsafe.Add(a,_consts[186]))=18900
*(*int32)(unsafe.Add(a,_consts[187]))=18901
*(*int32)(unsafe.Add(a,_consts[188]))=18902
*(*int32)(unsafe.Add(a,_consts[189]))=18903
*(*int32)(unsafe.Add(a,_consts[190]))=d
b=18904
*(*int32)(unsafe.Add(a,_consts[191]))=b
*(*int32)(unsafe.Add(a,_consts[192]))=b
f=18905
*(*int32)(unsafe.Add(a,_consts[193]))=f
g=18906
*(*int32)(unsafe.Add(a,_consts[194]))=g
h=18907
*(*int32)(unsafe.Add(a,_consts[195]))=h
i=18908
*(*int32)(unsafe.Add(a,_consts[196]))=i
j=18909
*(*int32)(unsafe.Add(a,_consts[197]))=j
k=18910
*(*int32)(unsafe.Add(a,_consts[198]))=k
l=18911
*(*int32)(unsafe.Add(a,_consts[199]))=l
n=18912
*(*int32)(unsafe.Add(a,_consts[200]))=n
o=18913
*(*int32)(unsafe.Add(a,_consts[201]))=o
p=18914
*(*int32)(unsafe.Add(a,_consts[202]))=p
q=18915
*(*int32)(unsafe.Add(a,_consts[203]))=q
r=18916
*(*int32)(unsafe.Add(a,_consts[204]))=r
s=18917
*(*int32)(unsafe.Add(a,_consts[205]))=s
*(*int32)(unsafe.Add(a,_consts[206]))=b
*(*int32)(unsafe.Add(a,_consts[207]))=b
*(*int32)(unsafe.Add(a,_consts[208]))=b
*(*int32)(unsafe.Add(a,_consts[209]))=f
*(*int32)(unsafe.Add(a,_consts[210]))=g
*(*int32)(unsafe.Add(a,_consts[211]))=h
*(*int32)(unsafe.Add(a,_consts[212]))=i
*(*int32)(unsafe.Add(a,_consts[213]))=j
*(*int32)(unsafe.Add(a,_consts[214]))=k
*(*int32)(unsafe.Add(a,_consts[215]))=l
*(*int32)(unsafe.Add(a,_consts[216]))=n
*(*int32)(unsafe.Add(a,_consts[217]))=o
*(*int32)(unsafe.Add(a,_consts[218]))=p
*(*int32)(unsafe.Add(a,_consts[219]))=q
*(*int32)(unsafe.Add(a,_consts[220]))=r
*(*int32)(unsafe.Add(a,_consts[221]))=s
*(*int32)(unsafe.Add(a,_consts[222]))=b
*(*int32)(unsafe.Add(a,_consts[223]))=18918
*(*int32)(unsafe.Add(a,_consts[224]))=18919
*(*int32)(unsafe.Add(a,_consts[225]))=18920
*(*int32)(unsafe.Add(a,_consts[226]))=18921
*(*int32)(unsafe.Add(a,_consts[227]))=18922
*(*int32)(unsafe.Add(a,_consts[228]))=18923
*(*int32)(unsafe.Add(a,_consts[229]))=18924
*(*int32)(unsafe.Add(a,_consts[230]))=18925
*(*int32)(unsafe.Add(a,_consts[231]))=18926
*(*int32)(unsafe.Add(a,_consts[174]))=e
}else{}
*(*int32)(unsafe.Add(a,_consts[232]))=18984
*(*int32)(unsafe.Add(a,_consts[233]))=18985
*(*int32)(unsafe.Add(a,_consts[234]))=18986
*(*int32)(unsafe.Add(a,_consts[235]))=18987
*(*int32)(unsafe.Add(a,_consts[236]))=18988
*(*int32)(unsafe.Add(a,_consts[237]))=18989
*(*int32)(unsafe.Add(a,_consts[238]))=18990
*(*int32)(unsafe.Add(a,_consts[239]))=18991
*(*int32)(unsafe.Add(a,_consts[240]))=18992
*(*int32)(unsafe.Add(a,_consts[241]))=18993
*(*int32)(unsafe.Add(a,_consts[242]))=18994
*(*int32)(unsafe.Add(a,_consts[243]))=18995
*(*int32)(unsafe.Add(a,_consts[244]))=18996
*(*int32)(unsafe.Add(a,_consts[245]))=18997
*(*int32)(unsafe.Add(a,_consts[246]))=18998
c=18999
*(*int32)(unsafe.Add(a,_consts[247]))=c
*(*int32)(unsafe.Add(a,_consts[248]))=c
t=19000
*(*int32)(unsafe.Add(a,_consts[249]))=t
u=19001
*(*int32)(unsafe.Add(a,_consts[250]))=u
v=19002
*(*int32)(unsafe.Add(a,_consts[251]))=v
w=19003
*(*int32)(unsafe.Add(a,_consts[252]))=w
x=19004
*(*int32)(unsafe.Add(a,_consts[253]))=x
y=19005
*(*int32)(unsafe.Add(a,_consts[254]))=y
z=19006
*(*int32)(unsafe.Add(a,_consts[255]))=z
A=19007
*(*int32)(unsafe.Add(a,_consts[256]))=A
B=19008
*(*int32)(unsafe.Add(a,_consts[257]))=B
C=19009
*(*int32)(unsafe.Add(a,_consts[258]))=C
D=19010
*(*int32)(unsafe.Add(a,_consts[259]))=D
E=19011
*(*int32)(unsafe.Add(a,_consts[260]))=E
F=19012
*(*int32)(unsafe.Add(a,_consts[261]))=F
*(*int32)(unsafe.Add(a,_consts[262]))=c
*(*int32)(unsafe.Add(a,_consts[263]))=c
*(*int32)(unsafe.Add(a,_consts[264]))=c
*(*int32)(unsafe.Add(a,_consts[265]))=t
*(*int32)(unsafe.Add(a,_consts[266]))=u
*(*int32)(unsafe.Add(a,_consts[267]))=v
*(*int32)(unsafe.Add(a,_consts[268]))=w
*(*int32)(unsafe.Add(a,_consts[269]))=x
*(*int32)(unsafe.Add(a,_consts[270]))=y
*(*int32)(unsafe.Add(a,_consts[271]))=z
*(*int32)(unsafe.Add(a,_consts[272]))=A
*(*int32)(unsafe.Add(a,_consts[273]))=B
*(*int32)(unsafe.Add(a,_consts[274]))=C
*(*int32)(unsafe.Add(a,_consts[275]))=D
*(*int32)(unsafe.Add(a,_consts[276]))=E
*(*int32)(unsafe.Add(a,_consts[277]))=F
*(*int32)(unsafe.Add(a,_consts[278]))=c
J= *(*int32)(unsafe.Add(a,_consts[172]))
*(*int32)(unsafe.Add(a,_consts[173]))=J
}else{}
return
}
func Fn30079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,ak,al,J,K,f,o,b,e,k,p,h,l,am,an,q int32
var L,r,s,ao,ap,t,u,v,N,O,P,Q,R,aq,S,ar int32
var T,w,x,y,z,U,V,W,X,c,A,B,Y,Z,i,C int32
var as,at,j,aa,ab,ac,au,ad,ae,af,av,aw,ax int32
var g,n,D,ay,az,ag,E,F,G,H,aA,aB,ah,ai,I,aC int64
var aD,aj int64
d=0
g=0
*_i64(a,uint32(l4))=g
*_i64(a,uint32(l4)+8)=g
*_i64(a,uint32(l4)+16)=g
*_i64(a,uint32(l3)+8)=g
*_i64(a,uint32(l3)+16)=281470681743360
ak= *_i32(a,uint32(l1))
al= *_i32(a,uint32(l0))
J=ak+al
if l2<2{goto d
}
K=4
f=1
o=l1+K
b=J
e=d
k=d
p=l0+K
n=g
h=d
l=d
D=1
e:am= *_i32(a,uint32(o))
an= *_i32(a,uint32(p))
q=am+an
if b==q{goto f
}
L=f-e
if b==0{t=k
F=n
u=h
v=l
goto b
}
*_i32(a,uint32(l3)+20)=e
r=f+l-e
*_i32(a,uint32(l3)+12)=r
s=k+b*L
*_i32(a,uint32(l3)+8)=s
if uint32(b)<=255{goto g
}
ao= *(*int32)(unsafe.Add(a,_consts[237]))
az=m.T0[ao].(func(*base.Module,int32)int64)(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
ag=az
h:E=n+ag*(D-base.I64_extend_i32_u(e))
*_i64(a,uint32(l3))=E
if uint32(b)<=uint32(h){t=s
F=E
u=h
v=r
goto b
}
*_i32(a,uint32(l3)+16)=b
t=s
F=E
u=b
v=r
b:N=base.B2i32(b!=0)
O=2
P=l4+N<<(uint(O)%32)
Q=3
R=base.B2i32(Q<L)
aq= *_i32(a,uint32(P))
*_i32(a,uint32(P))=R+aq
S=l4+8+N<<(uint(Q)%32)+R<<(uint(O)%32)
ar= *_i32(a,uint32(S))
*_i32(a,uint32(S))=f+(ar-e)
T=q
w=f
x=t
G=F
y=u
z=v
U=q
i:V=4
W=f+1
if l2!=W{f=W
o=o+V
b=T
e=w
k=x
p=p+V
n=G
h=y
l=z
D=D+1
goto e
}
X=l2
c=U
A=w
B=x
H=G
Y=y
Z=z
j:i=X-A
if c==0{j=B
I=H
goto c
}
*_i32(a,uint32(l3)+20)=A
*_i32(a,uint32(l3)+12)=i+Z
C=B+i*c
*_i32(a,uint32(l3)+8)=C
if uint32(c)<=255{goto k
}
as= *(*int32)(unsafe.Add(a,_consts[237]))
aB=m.T0[as].(func(*base.Module,int32)int64)(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
ah=aB
l:ai=H+ah*base.I64_extend_i32_s(i)
if uint32(c)<=uint32(Y){j=C
I=ai
goto c
}
*_i32(a,uint32(l3)+16)=c
j=C
I=ai
c:aa=base.B2i32(c!=0)
ab=2
ac=l4+aa<<(uint(ab)%32)
au= *_i32(a,uint32(ac))
ad=3
ae=base.B2i32(ad<i)
*_i32(a,uint32(ac))=au+ae
af=l4+aa<<(uint(ad)%32)+ae<<(uint(ab)%32)
av= *_i32(a,uint32(af)+8)
*_i32(a,uint32(af)+8)=av+i
if uint32(j)<=255{goto m
}
aw= *(*int32)(unsafe.Add(a,_consts[237]))
aD=m.T0[aw].(func(*base.Module,int32)int64)(m,j)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
aj=aD
n: *_i64(a,uint32(l3))=aj-I
return
d:X=1
c=J
A=d
B=d
H=g
Y=d
Z=d
goto j
f:T=b
w=e
x=k
G=n
y=h
z=l
U=b
goto i
g:ay= *_i64(a,uint32(b<<3)+uint32(_consts[279]))
ag=ay
goto h
a:return
k:aA= *_i64(a,uint32(c<<3)+uint32(_consts[279]))
ah=aA
goto l
m:aC= *_i64(a,uint32(j<<3)+uint32(_consts[279]))
aj=aC
goto n
}
func Fn30312(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var O,P,Q,f,l,R,S,b,e,n,o,p,q,r,s,g int32
var h,i,t,u,v,w,x,y,z,d,A,c,B,C,D,j int32
var E,F,G,H,I,T,J,k,U,K,V,W,X,L,N,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah int32
O=m.G0
P=m.G4
if O-P<65536{goto d
}
Q=m.G0
m.G0=Q-32
f=int32(*_i16(a,uint32(l2)))
l= -1
R= *_i32(a,uint32(l0)+56)
S= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(l4))=int32(int64(f)+int64(l<<(uint(R+(S^l))%32)))
b= *_i32(a,uint32(l0)+360)
e=l5-1
if e==0{goto b
}
n=e&3
if n!=0{goto e
}
w=l2
x=f
y=l4
z=e
f:if uint32(l5-2)<3{goto b
}
d=w
A=x
c=y+16
B=z
g:C=int32(*_i16(a,uint32(d+2)))
*_i32(a,uint32(c-12))=C-A
D=8
j=4
E=int32(*_i16(a,uint32(d+j)))
*_i32(a,uint32(c-D))=E-C
F=int32(*_i16(a,uint32(d+6)))
*_i32(a,uint32(c-j))=F-E
G=d+D
H=int32(*_i16(a,uint32(G)))
*_i32(a,uint32(c))=H-F
I=B-j
if I!=0{d=G
A=H
c=c+16
B=I
goto g
}
b:T= *_i32(a,uint32(l0)+200)
if T==0{goto c
}
J=b+l1<<2
k=J+52
U= *_i32(a,uint32(k))
K=U-1
*_i32(a,uint32(k))=K
if K!=0{goto c
}
V= *_i32(a,uint32(l0)+200)
W= *_i32(a,uint32(l0)+264)
X=base.I32_div_u_s(V,W)
*_i32(a,uint32(k))=X
*_i32(a,uint32(J+12))=19174
a:ah=m.G0
m.G0=ah+32
return
d:base.Wasm_trap_unreachable()
for{}
e:o=l2
p=f
q=l4
r=n
s=e
h:g=q+4
h=o+2
i=int32(*_i16(a,uint32(h)))
*_i32(a,uint32(g))=i-p
t=1
u=s-t
v=r-t
if v!=0{o=h
p=i
q=g
r=v
s=u
goto h
}
w=h
x=i
y=g
z=u
goto f
c:L= *_i32(a,uint32(l0)+316)
switch L-1{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 6:goto o
default:}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+24)=L
*_i32(a,uint32(N)+20)=16
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(Y)+28)=Z
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(aa)+32)=ab
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(ac)+36)=ad
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae))
m.T0[af].(func(*base.Module,int32))(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto p
}
goto a
o: *_i32(a,uint32(b+l1<<2+12))=19181
goto a
n: *_i32(a,uint32(b+l1<<2+12))=19180
goto a
m: *_i32(a,uint32(b+l1<<2+12))=19179
goto a
l: *_i32(a,uint32(b+l1<<2+12))=19178
goto a
k: *_i32(a,uint32(b+l1<<2+12))=19177
goto a
j: *_i32(a,uint32(b+l1<<2+12))=19176
goto a
i: *_i32(a,uint32(b+l1<<2+12))=19175
goto a
p:return
}
func Fn30322(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var O,P,Q,f,l,R,S,b,e,n,o,p,q,r,s,g int32
var h,i,t,u,v,w,x,y,z,d,A,c,B,C,D,j int32
var E,F,G,H,I,T,J,k,U,K,V,W,X,L,N,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah int32
O=m.G0
P=m.G4
if O-P<65536{goto d
}
Q=m.G0
m.G0=Q-32
f=int32(*_u16(a,uint32(l2)))
l= -1
R= *_i32(a,uint32(l0)+56)
S= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(l4))=int32(int64(f)+int64(l<<(uint(R+(S^l))%32)))
b= *_i32(a,uint32(l0)+360)
e=l5-1
if e==0{goto b
}
n=e&3
if n!=0{goto e
}
w=l2
x=f
y=l4
z=e
f:if uint32(l5-2)<3{goto b
}
d=w
A=x
c=y+16
B=z
g:C=int32(*_u16(a,uint32(d+2)))
*_i32(a,uint32(c-12))=C-A
D=8
j=4
E=int32(*_u16(a,uint32(d+j)))
*_i32(a,uint32(c-D))=E-C
F=int32(*_u16(a,uint32(d+6)))
*_i32(a,uint32(c-j))=F-E
G=d+D
H=int32(*_u16(a,uint32(G)))
*_i32(a,uint32(c))=H-F
I=B-j
if I!=0{d=G
A=H
c=c+16
B=I
goto g
}
b:T= *_i32(a,uint32(l0)+200)
if T==0{goto c
}
J=b+l1<<2
k=J+52
U= *_i32(a,uint32(k))
K=U-1
*_i32(a,uint32(k))=K
if K!=0{goto c
}
V= *_i32(a,uint32(l0)+200)
W= *_i32(a,uint32(l0)+264)
X=base.I32_div_u_s(V,W)
*_i32(a,uint32(k))=X
*_i32(a,uint32(J+12))=19185
a:ah=m.G0
m.G0=ah+32
return
d:base.Wasm_trap_unreachable()
for{}
e:o=l2
p=f
q=l4
r=n
s=e
h:g=q+4
h=o+2
i=int32(*_u16(a,uint32(h)))
*_i32(a,uint32(g))=i-p
t=1
u=s-t
v=r-t
if v!=0{o=h
p=i
q=g
r=v
s=u
goto h
}
w=h
x=i
y=g
z=u
goto f
c:L= *_i32(a,uint32(l0)+316)
switch L-1{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 6:goto o
default:}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+24)=L
*_i32(a,uint32(N)+20)=16
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(Y)+28)=Z
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(aa)+32)=ab
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(ac)+36)=ad
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae))
m.T0[af].(func(*base.Module,int32))(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto p
}
goto a
o: *_i32(a,uint32(b+l1<<2+12))=19192
goto a
n: *_i32(a,uint32(b+l1<<2+12))=19191
goto a
m: *_i32(a,uint32(b+l1<<2+12))=19190
goto a
l: *_i32(a,uint32(b+l1<<2+12))=19189
goto a
k: *_i32(a,uint32(b+l1<<2+12))=19188
goto a
j: *_i32(a,uint32(b+l1<<2+12))=19187
goto a
i: *_i32(a,uint32(b+l1<<2+12))=19186
goto a
p:return
}
func Fn31082(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,ap,b,e,K,u,L,aq,ar,as,at,au,N,O,v,av int32
var P,aw,Q,j,c,f,ax,R,ay,az,w,g,x,S,aA,y int32
var k,h,z,A,i,B,l,n,aB,C,D,T,E,U,V,F int32
var o,p,aC,G,H,W,I,X,Y,Z,aa,q,ab,r,aD,aE int32
var ac,aF,ad,ae,aG,aH,d int32
var af,s,ag,ah,ai,aj,aI,ak,t,al,am,an,ao,aJ int64
_,_=aB,aC
J=0
ap=m.G0
b=ap-16
m.G0=b
*_i32(a,uint32(b)+12)=J
e= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(e)+8)
u=3
if l3!=0{goto g
}
L=l2
h:if L!=0{d=u
goto a
}
aq=0
*_u8(a,uint32(l0))=uint8(aq)
if l2!=0{goto i
}
j:as= *_i32(a,uint32(e)+3108)
if uint32(as)<=uint32(l1){d=u
goto a
}
at= *_i32(a,uint32(l0)+20)
au= *_i32(a,uint32(e)+3112)
N=au+l1<<3
O= *_i32(a,uint32(N))
v=O+1
av= *_i32(a,uint32(l0)+24)
P=Fn30786(m,K,4,at,v,av,b+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
*_i32(a,uint32(l0)+24)=P
Q= *_i32(a,uint32(b)+12)
if Q!=0{d=Q
goto a
}
*_i32(a,uint32(l0)+20)=v
if v!=0{goto k
}
l: *_i32(a,uint32(l0)+8)=l1
if l2==0{goto d
}
aD= *_i32(a,uint32(l0)+12)
aE= *_i32(a,uint32(l0)+16)
ac=Fn30786(m,K,4,aD,l2,aE,b+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
*_i32(a,uint32(l0)+16)=ac
ad= *_i32(a,uint32(b)+12)
if ad!=0{d=ad
goto a
}
ae=l2<<2
if ae==0{goto d
}
base.MemoryCopy(m,ac,l3,ae)
d:aG=1
*_u8(a,uint32(l0))=uint8(aG)
*_i32(a,uint32(l0)+12)=l2
aH= *_i32(a,uint32(b)+12)
d=aH
a:m.G0=b+16
return d
g:L=J
goto h
i:ar=int32(*_u16(a,uint32(e)+3116))
if l2!=ar{d=u
goto a
}
goto j
c:return 0
k:j=0
c=P
m:if j==0{goto n
}
f=j<<2
ax= *_i32(a,uint32(N)+4)
R= *_i32(a,uint32(f+ax-4))
ay= *_i32(a,uint32(e)+3120)
if uint32(ay)<=uint32(R){goto o
}
if l2==0{goto p
}
az= *_i32(a,uint32(e)+3124)
*_i32(a,uint32(c+f))=65536
w=8
g=c
x=l3
S=l2
q:aA= *_i32(a,uint32(az+R<<2))
y=aA+w
k= *_i32(a,uint32(y-4))
if k==0{q=g
goto e
}
h= *_i32(a,uint32(x))
if k==h{q=g
goto e
}
z= *_i32(a,uint32(y-8))
if h<=z{goto f
}
A= *_i32(a,uint32(y))
if A<=h{goto f
}
i= *_i32(a,uint32(g+f))
if k<=h{goto r
}
B=h-z
l=k-z
n=0
af=base.I64_extend_i32_s(l)
aB=base.B2i32(l<n)
if l<n{goto s
}
s=af
t:if s==0{goto u
}
ag=base.I64_extend_i32_s(B)
if B<0{goto v
}
ah=ag
w:ai=base.I64_extend_i32_s(i)
if i<0{goto x
}
aj=ai
y:aI=base.I64_div_u_s(ah*aj+int64(uint64(s)>>1),s)
C=base.I32_wrap_i64(aI)
z:D=0
T=i>>31|1
if B<D{goto A
}
E=T
B:if l<n{goto C
}
U=E
D:if U<0{goto E
}
V=C
F:Z=V
G:aa= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(aa+f))=Z
q=aa
e:ab=S-1
if ab!=0{w=w+12
g=q
x=x+4
S=ab
goto q
}
r=q
b:if j!=O{j=j+1
c=r
goto m
}
goto l
n: *_i32(a,uint32(c))=65536
r=c
goto b
o:d=3
goto a
p: *_i32(a,uint32(c+f))=0
r=c
goto b
r:F=A-h
o=A-k
p=0
ak=base.I64_extend_i32_s(o)
aC=base.B2i32(o<p)
if o<p{goto H
}
t=ak
I:if t==0{goto J
}
al=base.I64_extend_i32_s(F)
if F<0{goto K
}
am=al
L:an=base.I64_extend_i32_s(i)
if i<0{goto M
}
ao=an
N:aJ=base.I64_div_u_s(am*ao+int64(uint64(t)>>1),t)
G=base.I32_wrap_i64(aJ)
O:H=0
W=i>>31|1
if F<H{goto P
}
I=W
Q:if o<p{goto R
}
X=I
S:if X<0{goto T
}
Y=G
U:Z=Y
goto G
f: *_i32(a,uint32(g+f))=0
r=g
goto b
s:s=0-af
goto t
u:C=2147483647
goto z
v:ah=0-ag
goto w
x:aj=0-ai
goto y
A:E=D-T
goto B
C:U=D-E
goto D
E:V=n-C
goto F
H:t=0-ak
goto I
J:G=2147483647
goto O
K:am=0-al
goto L
M:ao=0-an
goto N
P:I=H-W
goto Q
R:X=H-I
goto S
T:Y=p-G
goto U
}
func Fn33372(m*base.Module,l0 int32)int32{a:=m.M
var k,q,l,n,g,J,ak,K,r,L,N,d,O,e,al,P int32
var am,an,ao,s,t,Q,u,v,R,w,S,ap,T,U,V,h int32
var aq,ar,i,as,at,b,W,au,av,aw,X,ax,ay,Y,az,aA int32
var aB,Z,o,aC,aa,aD,ab,x,aE,aF,aG,aH,y,z,aI,aJ int32
var aK,aL,A,ac,B,c,aM,f,aN,aO,aP,aQ,ad,aR,aS,aT int32
var ae,aU,aV,j,aW,af,p,aX,ag,aY,ah,C,aZ,a0,a1,a2 int32
var D,E,a3,a4,a5,a6,F,ai,G,a7,a8,H,a9,ba,bb,I int32
var aj int64
_=a7
k=0
q=m.G0
l=q+ -64
m.G0=l
n= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(n)+44)
J= *_i32(a,uint32(n)+16)
ak= *_i32(a,uint32(n)+20)
if J&12!=0{goto i
}
K=k
j:r=g^(J<<8^K)
if g<=0{h=r
goto c
}
L=g&3
N= *_i32(a,uint32(n)+40)
if 4<=uint32(g){goto k
}
Q=r
u=k
l:v=N+u<<2
R=Q
w=u
S=L
m:ap= *_i32(a,uint32(v))
T=int32(int64(ap<<(uint(w)%32))^int64(R))
U=1
V=S-U
if V!=0{v=v+4
R=T
w=w+U
S=V
goto m
}
h=T
c:aq= *_i32(a,uint32(l0)+4)
ar= *_i32(a,uint32(aq)+16)
if ar==0{goto n
}
*_i32(a,uint32(l)+60)=0
i=Fn33371(m,l0,q+-4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l)+60)
if at<=0{goto o
}
H=k
p:if i==0{I=H
goto d
}
a9=Fn35414(m,i)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn33742(m,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
I=H
d:m.G0=l- -64
return I
i:K=ak
goto j
k:d=N
O=r
e=k
q:al= *_i32(a,uint32(d))
P=4
am= *_i32(a,uint32(d+P))
an= *_i32(a,uint32(d+8))
ao= *_i32(a,uint32(d+12))
s=int32(int64(int32(int64(int32(int64(int32(int64(al<<(uint(e)%32))^int64(O)))^int64(am<<(uint(e+1)%32))))^int64(an<<(uint(e+2)%32))))^int64(ao<<(uint(e+3)%32)))
t=e+P
if t!=g&2147483644{d=d+16
O=s
e=t
goto q
}
if L==0{h=s
goto c
}
Q=s
u=t
goto l
n:I=h
goto d
a:return 0
o:b=q+ -52
W=0
*_i32(a,uint32(b)+44)=W
*_i32(a,uint32(b)+16)=i
*_i32(a,uint32(b))=26273368
if i==W{goto r
}
au=Fn35421(m,i)
a=m.M
*_i32(a,uint32(b)+20)=au-1
av= *_i32(a,uint32(b)+16)
aw=Fn35401(m,av)
a=m.M
*_i32(a,uint32(b)+40)=aw
X=0
*_i32(a,uint32(b)+32)=X
*_i64(a,uint32(b)+24)= -4294967296
ax= *_i32(a,uint32(b)+20)
if ax<X{goto e
}
ay= *_i32(a,uint32(b)+16)
Y=0
az=Fn35423(m,ay,Y)
a=m.M
*_i32(a,uint32(b)+32)=az
aA= *_i32(a,uint32(b)+16)
aB=Fn35422(m,aA,Y)
a=m.M
*_i32(a,uint32(b)+28)=aB
e:Z=0
*_i32(a,uint32(b)+12)=Z
*_i32(a,uint32(b)+36)=Z
o= *_i32(a,uint32(b)+32)
aC= *_i32(a,uint32(b)+28)
if o<=aC{goto s
}
aa= *_i32(a,uint32(b)+24)
aD= *_i32(a,uint32(b)+20)
if aa<aD{goto t
}
z= *_i32(a,uint32(b)+36)
aI= *_i32(a,uint32(b)+40)
if aI<=z{ac=0
goto u
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=z+1
aJ= *_i32(a,uint32(b)+16)
aK= *_i32(a,uint32(aJ)+44)
aL=Fn35883(m,aK,z)
a=m.M
A=aL
f: *_i32(a,uint32(b)+12)=A
ac=1
u:if ac==0{goto v
}
B=h
w:c= *_i32(a,uint32(b)+4)
if c<0{G=B
goto g
}
aM= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(aM))
aN= *_i32(a,uint32(f)+8)
if uint32(c)<=55295{goto x
}
if uint32(c)<=65535{goto y
}
if 1114111<uint32(c){j=128
goto b
}
aS= *_i32(a,uint32(f)+32)
if aS<=c{goto z
}
ae= *_i32(a,uint32(f))
aU=int32(*_u16(a,uint32(ae+int32(uint32(c)>>10)&4194302)+uint32(_consts[280])))
aV=int32(*_u16(a,uint32(ae+int32(uint32(c)>>4)&126+aU<<1)))
j=c&31+aV<<2
b:aW= *_i32(a,uint32(aN+j<<2))
af=B^aW
p= *_i32(a,uint32(b)+32)
aX= *_i32(a,uint32(b)+28)
if p<=aX{goto A
}
ag= *_i32(a,uint32(b)+24)
aY= *_i32(a,uint32(b)+20)
if ag<aY{goto B
}
E= *_i32(a,uint32(b)+36)
a3= *_i32(a,uint32(b)+40)
if a3<=E{ai=0
goto C
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=E+1
a4= *_i32(a,uint32(b)+16)
a5= *_i32(a,uint32(a4)+44)
a6=Fn35883(m,a5,E)
a=m.M
F=a6
h: *_i32(a,uint32(b)+12)=F
ai=1
C:if ai!=0{B=af
goto w
}
G=af
g:a7=Fn35724(m,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
H=G
goto p
r: *_i32(a,uint32(b)+40)=0
aj=4294967295
*_i64(a,uint32(b)+20)=aj
*_i64(a,uint32(b)+28)=aj
goto e
s: *_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b)+32)=o+1
A=0
goto f
t:ab=1
x=aa+ab
*_i32(a,uint32(b)+24)=x
aE= *_i32(a,uint32(b)+16)
aF=Fn35423(m,aE,x)
a=m.M
*_i32(a,uint32(b)+32)=aF
aG= *_i32(a,uint32(b)+16)
aH=Fn35422(m,aG,x)
a=m.M
*_i32(a,uint32(b)+28)=aH
y= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=y
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b)+32)=y+ab
A=0
goto f
v:G=h
goto g
x:aO= *_i32(a,uint32(f))
aP=int32(*_u16(a,uint32(aO+int32(uint32(c)>>4)&268435454)))
j=c&31+aP<<2
goto b
y:aQ= *_i32(a,uint32(f))
if uint32(c)<56320{goto D
}
ad=0
E:aR=int32(*_u16(a,uint32(aQ+ad+int32(uint32(c)>>4)&268435454)))
j=c&31+aR<<2
goto b
D:ad=640
goto E
z:aT= *_i32(a,uint32(f)+36)
j=aT
goto b
A: *_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b)+32)=p+1
F=0
goto h
B:ah=1
C=ag+ah
*_i32(a,uint32(b)+24)=C
aZ= *_i32(a,uint32(b)+16)
a0=Fn35423(m,aZ,C)
a=m.M
*_i32(a,uint32(b)+32)=a0
a1= *_i32(a,uint32(b)+16)
a2=Fn35422(m,a1,C)
a=m.M
*_i32(a,uint32(b)+28)=a2
D= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=D
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b)+32)=D+ah
F=0
goto h
}
func Fn33377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,F,G,j,H,I,k,l,n,J,K,f,L,N,o,d int32
var O,e,P,c,Q,R,p,S,g,T,U,V,b,q,W,X int32
var Y,Z,r,aa,ab,ac,h,ad,ae,s,i,t,af,ag,ah,ai int32
var u,v,aj,ak,al,am,w,an,ao,ap,x,y,z,A,B,aq int32
var ar,as,at,C,au,av,aw,D,ax,ay int32
E= *_i32(a,uint32(l3))
if 0<E{goto i
}
switch l1{case 0:f=2048
goto d
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:d=16
goto b
case 7:goto r
default:}
*_i32(a,uint32(l3))=1
return
s: *_i32(a,uint32(l3))=7
return
i:return
b:if l2==d{goto t
}
e= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(P)+20)
if l2!= -1{goto l
}
if e!=c{goto l
}
Q= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=Q&base.I32_rotl(int32(-2),l1)
return
d:L= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(L)+16)
if N&f!=0{goto u
}
o=16
v:d=o
goto b
o:f=1024
goto d
r:f=2
goto d
q:J= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(J)+16)
d=K>>12
goto b
p:f=1
goto d
n:H= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(H)+16)
k=I&768
if k==512{goto w
}
l=25
x:if k!=0{goto y
}
n=16
z:d=n
goto b
m:F= *_i32(a,uint32(l0)+8)
G=int32(*_u8(a,uint32(F)+16))
if G&12!=0{goto A
}
j=21
B:d=j
goto b
A:j=20
goto B
w:l=24
goto x
y:n=l
goto z
u:o=17
goto v
t:O= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=int32(int64(O)|int64(int32(1)<<(uint(l1)%32)))
return
l:R= *_i32(a,uint32(e)+8)
if R<2{goto C
}
p=Fn34278(m,824)
a=m.M
S=m.ExcPending
if S!=0{goto j
}
if p==0{goto s
}
g=Fn33144(m,p,e)
a=m.M
T=m.ExcPending
if T!=0{goto j
}
Fn34825(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto j
}
*_i32(a,uint32(l0)+8)=g
V= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+8)=V+1
b=g
D:switch l1-1{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
case 4:goto I
case 5:goto J
case 6:goto K
default:}
q=2048
W= *_i32(a,uint32(c)+16)
X= *_i32(a,uint32(l3))
if X<=0{goto L
}
a:au= *_i32(a,uint32(l3))
if 0<au{goto i
}
av= *_i32(a,uint32(l0)+4)
aw=Fn33162(m,av,b,b+56)
a=m.M
*_i32(a,uint32(b)+52)=aw
D=int32(1)<<(uint(l1)%32)
if l2== -1{goto M
}
ay= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=int32(int64(ay)|int64(D))
goto i
C:b=e
goto D
j:return
K:B=2
aq= *_i32(a,uint32(c)+16)
ar= *_i32(a,uint32(l3))
if ar<=0{goto N
}
e:goto a
J:y=1
z=l2+y
if y<<(uint(z)%32)&393217!=0{goto O
}
A=0
P:if A!=0{goto a
}
*_i32(a,uint32(l3))=1
return
I:an= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(l3))
if ao<=0{goto Q
}
k:goto a
H:v=1
aj= *_i32(a,uint32(c)+16)
ak= *_i32(a,uint32(l3))
if ak<=0{goto R
}
f:goto a
G:t=1024
af= *_i32(a,uint32(c)+16)
ag= *_i32(a,uint32(l3))
if ag<=0{goto S
}
g:goto a
F:ad= *_i32(a,uint32(c)+16)
ae= *_i32(a,uint32(l3))
if ae<=0{goto T
}
c:goto a
E:aa= *_i32(a,uint32(c)+16)
ab= *_i32(a,uint32(l3))
if ab<=0{goto U
}
h:goto a
L:switch l2+1{case 0:goto V
default:case 17:goto W
case 18:goto X
}
*_i32(a,uint32(l3))=1
goto a
V:r= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=(W^r)&q^r
goto a
W:Z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=Z& -2049
goto a
X:Y= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=Y|q
goto a
U:ac= *_i32(a,uint32(b)+16)
h=ac& -13
switch l2+1{case 0:goto Y
default:case 21:goto Z
case 22:goto aa
}
*_i32(a,uint32(l3))=1
goto h
Y: *_i32(a,uint32(b)+16)=h|aa&12
goto h
Z: *_i32(a,uint32(b)+16)=h|4
goto h
aa: *_i32(a,uint32(b)+16)=h
goto h
T:s= *_i32(a,uint32(b)+16)
i=s& -769
switch l2+1{case 0:goto ab
default:case 17:goto ac
case 25:goto ad
case 26:goto ae
}
*_i32(a,uint32(l3))=1
goto c
ab: *_i32(a,uint32(b)+16)=i|ad&768
goto c
ae: *_i32(a,uint32(b)+16)=s|768
goto c
ad: *_i32(a,uint32(b)+16)=i|512
goto c
ac: *_i32(a,uint32(b)+16)=i
goto c
S:switch l2+1{case 0:goto af
default:case 17:goto ag
case 18:goto ah
}
*_i32(a,uint32(l3))=1
goto g
af:u= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=(af^u)&t^u
goto g
ag:ai= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=ai& -1025
goto g
ah:ah= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=ah|t
goto g
R:switch l2+1{case 0:goto ai
default:case 17:goto aj
case 18:goto ak
}
*_i32(a,uint32(l3))=1
goto f
ai:w= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=(aj^w)&v^w
goto f
aj:am= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=am& -2
goto f
ak:al= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=al|v
goto f
Q:ap= *_i32(a,uint32(b)+16)
x=ap& -61441
switch l2+1{case 0:goto al
case 1,2,3,4,16:goto am
default:}
*_i32(a,uint32(l3))=1
goto k
al: *_i32(a,uint32(b)+16)=x|an&61440
goto k
am: *_i32(a,uint32(b)+16)=x|l2<<12
goto k
O:A=base.B2i32(uint32(z)<=18)
goto P
N:switch l2+1{case 0:goto an
default:case 17:goto ao
case 18:goto ap
}
*_i32(a,uint32(l3))=1
goto e
an:C= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=(aq^C)&B^C
goto e
ao:at= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=at& -3
goto e
ap:as= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=as|B
goto e
M:ax= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=ax&int32(int64(D)^int64(int32(-1)))
return
}
func Fn33835(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,z,A,d,i,B,b,C,j,D,k,E,e,F,l,G int32
var n,H,I,J,K,L,N,O,o,P,Q,R,S,c,T,f int32
var g,U,p,V,q,r,W,h,X,Y,s,t,Z,aa,ab,ac int32
var ad,ae,u,v,af,ag,w,ah,ai,x,aj int32
_,_=I,ac
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
m.G0=A-32
c:d= *_i32(a,uint32(l0)+380)
switch d{case 0:goto g
default:case 2:goto h
}
if d<3{goto d
}
c= *_i32(a,uint32(l0)+388)
T= *_i32(a,uint32(l0)+408)
f=int32(*_i16(a,uint32(l0)+404))
if f<0{goto i
}
g=f>>5
j:if c==g{goto d
}
*_i32(a,uint32(l0)+388)=c+1
if uint32(c)<uint32(g){goto k
}
q=65535
l: *_i32(a,uint32(l1))=q
a:v= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(v)+8)
ag= *_i32(a,uint32(v))
w= *_i32(a,uint32(l1))
ah=int32(*_u16(a,uint32(ag+w>>5<<1)))
ai= *_i32(a,uint32(af+ah<<4+w&31<<2))
x=ai
m:aj=m.G0
m.G0=aj+32
return x
f:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l0)+380)=u
goto c
h:N= *_i32(a,uint32(l0)+388)
O= *_i32(a,uint32(l0)+392)
if N==O{u=0
goto e
}
o= *_i32(a,uint32(l0)+376)
P= *_i32(a,uint32(o)+44)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,o)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l1))=Q
S= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+388)=S+1
goto a
g:i= *_i32(a,uint32(l0)+376)
B= *_i32(a,uint32(i)+44)
b=m.T0[B].(func(*base.Module,int32)int32)(m,i)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
*_i32(a,uint32(l1))=b
if 0<=b{goto n
}
o:x=192
goto m
b:return 0
n:if uint32(b)<192{goto a
}
j=int32(*_u8(a,uint32(int32(uint32(b)>>5))+uint32(_consts[281])))
if j==0{goto a
}
D= *_i32(a,uint32(j<<2)+uint32(_consts[282]))
if int32(uint32(D)>>(uint(b)%32))&1==0{goto a
}
if b&2096897!=3841{goto p
}
q:n= *_i32(a,uint32(l0)+376)
H= *_i32(a,uint32(n)+48)
I=m.T0[H].(func(*base.Module,int32)int32)(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K=Fn33836(m,l0,l2)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if K!=0{goto c
}
*_i32(a,uint32(l1))= -1
goto o
p:k= *_i32(a,uint32(l0)+376)
E= *_i32(a,uint32(k)+40)
e=m.T0[E].(func(*base.Module,int32)int32)(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if e<768{goto a
}
l=int32(*_u8(a,uint32(int32(uint32(e)>>5))+uint32(_consts[283])))
if l==0{goto a
}
G= *_i32(a,uint32(l<<2)+uint32(_consts[284]))
if int32(uint32(G)>>(uint(e)%32))&1==0{goto a
}
goto q
d:switch d-1{case 0:goto r
default:case 3:goto s
}
t:ae= *_i32(a,uint32(l0)+392)
*_i32(a,uint32(l0)+384)=ae
u=0
goto e
i:g=T
goto j
k:U= *_i32(a,uint32(l0)+416)
if f&2!=0{goto u
}
p=U
v:V=int32(*_u16(a,uint32(c<<1+p)))
q=V
goto l
u:p=l0+406
goto v
s:t= *_i32(a,uint32(l0)+376)
Z= *_i32(a,uint32(l0)+392)
aa= *_i32(a,uint32(l0)+384)
ab= *_i32(a,uint32(t)+28)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32)int32)(m,t,Z-aa,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto t
r:r= *_i32(a,uint32(l0)+376)
W= *_i32(a,uint32(r)+24)
h=m.T0[W].(func(*base.Module,int32,int32)int32)(m,r,1)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(l0)+384)=h
*_i32(a,uint32(l0)+388)=h
Y= *_i32(a,uint32(l0)+392)
if h!=Y{goto w
}
s=0
x: *_i32(a,uint32(l0)+380)=s
goto c
w:s=2
goto x
}
func Fn33976(m*base.Module,l0 int32)int32{a:=m.M
var A,U,V,W,k,X,b,Y,B,C,Z,aa,ab,ac,ad,l int32
var ae,af,ag,ah,D,n,ai,aj,ak,d,o,p,e,E,F,q int32
var al,am,an,ao,ap,f,g,G,h,H,r,s,t,aq,ar,I int32
var u,v,w,x,J,as,at,K,y,z,c,i,au,L,av,aw int32
var N,ax,O,ay,j,P,Q,az,aA,R,S,T,aB,aC int32
_,_=Z,ab
A=0
U=m.G0
V=m.G4
if U-V<65536{goto f
}
W=m.G0
m.G0=W-32
k=Fn34278(m,88)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if k!=0{goto g
}
h:aC=m.G0
m.G0=aC+32
return k
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:b=Fn34168(m,k,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+84)= -1
*_i64(a,uint32(b)+76)=0
*_i32(a,uint32(b))=25890032
if b!=l0{goto i
}
j:goto h
i:if b!=l0{goto k
}
l:d= *_i32(a,uint32(b)+80)
o= *_i32(a,uint32(b)+76)
if o!=0{goto m
}
I=b+80
u= *_i32(a,uint32(l0)+80)
if d<u{goto n
}
*_i32(a,uint32(I))=u
b:aB= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(b)+84)=aB
goto j
k:B=4
C=b+B
Z=Fn35527(m,C,l0+B)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35554(m,C)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+72)=ad
l= *_i32(a,uint32(l0)+68)
if l!=0{goto o
}
D=0
p:n= *_i32(a,uint32(b)+68)
if n!=0{goto q
}
r: *_i32(a,uint32(b)+68)=D
goto l
o:ae= *_i32(a,uint32(l))
af= *_i32(a,uint32(ae)+12)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,l)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
D=ag
goto p
q:ai= *_i32(a,uint32(n))
aj= *_i32(a,uint32(ai)+4)
m.T0[aj].(func(*base.Module,int32))(m,n)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto r
d: *_i32(a,uint32(z))=y
if K==0{goto b
}
if y<=0{goto b
}
c=0
i=1
s:au= *_i32(a,uint32(l0)+76)
L= *_i32(a,uint32(au+c))
av= *_i32(a,uint32(L))
aw= *_i32(a,uint32(av)+12)
N=m.T0[aw].(func(*base.Module,int32)int32)(m,L)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
O= *_i32(a,uint32(b)+76)
*_i32(a,uint32(O+c))=N
if N==0{goto e
}
ay= *_i32(a,uint32(z))
if i<ay{c=c+4
i=i+1
goto s
}
goto b
c:J=Fn34278(m,v<<2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+76)=J
at= *_i32(a,uint32(w))
K=J
y=at
z=x
goto d
m:if 0<d{goto t
}
h=o
H=d
u:r=b+80
s= *_i32(a,uint32(l0)+80)
if s<=H{K=h
y=s
z=r
goto d
}
t=l0+80
if h==0{v=s
w=t
x=r
goto c
}
Fn34280(m,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(t))
v=ar
w=t
x=r
goto c
t:p=o
e=A
E=A
F=d
v:q= *_i32(a,uint32(p+e))
if q!=0{goto w
}
f=p
g=F
x: *_i32(a,uint32(f+e))=0
G=E+1
if G<g{p=f
e=e+4
E=G
F=g
goto v
}
h=f
H=g
goto u
w:al= *_i32(a,uint32(q))
am= *_i32(a,uint32(al)+4)
m.T0[am].(func(*base.Module,int32))(m,q)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+80)
ap= *_i32(a,uint32(b)+76)
f=ap
g=ao
goto x
n:v=u
w=l0+80
x=I
goto c
e:if c==0{goto b
}
j=c-4
P=i
Q=O
y:az= *_i32(a,uint32(j+Q))
Fn34280(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
R= *_i32(a,uint32(b)+76)
*_i32(a,uint32(R+j))=0
S=1
T=P-S
if S<T{j=j-4
P=T
Q=R
goto y
}
goto b
goto e
}
func Fn35552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var D,E,F,ak,G,g,H,c,r,b,al,I,h,J,s,K int32
var t,L,u,am,N,i,O,d,P,Q,R,e,v,f,j,S int32
var an,w,k,T,U,l,x,ao,y,n,ap,z,aq,o,V,W int32
var A,X,Y,Z,aa,p,ar,ab,ac,as,ad,q,ae,af,B,ag int32
var ah,ai,aj,at,au,C int32
_=at
D=int32(*_u16(a,uint32(l0)+4))
if D&1!=0{goto a
}
E=int32(*_u16(a,uint32(l2)+4))
if E&1!=0{goto a
}
F=int32(*_u16(a,uint32(l4)+4))
if F&1!=0{goto a
}
if l3<0{goto a
}
ak= *_i32(a,uint32(l2)+8)
G=base.I32_extend16_s(E)
if G<0{goto b
}
g=G>>5
c:H=0
if g<=H{goto d
}
c=H
e:r=g-c
if l3<r{goto f
}
b=r
g:if b==0{goto a
}
al= *_i32(a,uint32(l0)+8)
I=base.I32_extend16_s(D)
if I<0{goto h
}
h=I>>5
i:J=0
if h<=J{goto j
}
s=J
k:K=h-s
if l1<K{goto l
}
t=K
m:L=0
if L<=l1{goto n
}
u=L
o:if u<=0{goto a
}
if u<b{goto a
}
am= *_i32(a,uint32(l4)+8)
N=base.I32_extend16_s(F)
if N<0{goto p
}
i=N>>5
q:O=0
if i<=O{goto r
}
d=O
s:P=i-d
if l5<P{goto t
}
Q=P
u:R=0
if R<=l5{goto v
}
e=R
w:v=6
f=s
j=t
x:S=int32(*_u16(a,uint32(l2)+4))
if S&1!=0{goto a
}
if r<0{goto a
}
an= *_i32(a,uint32(l2)+8)
w=base.I32_extend16_s(S)
if w<0{goto y
}
k=w>>5
z:if c<k{goto A
}
T=k
B:U=0
if U<=c{goto C
}
l=U
D:x=k-l
if x<=0{goto a
}
if l<0{goto a
}
ao= *_i32(a,uint32(l2)+16)
if w&2!=0{goto E
}
y=ao
F:if y==0{goto a
}
n=int32(*_i16(a,uint32(l0)+4))
if n&1!=0{goto a
}
ap= *_i32(a,uint32(l0)+16)
if n&2!=0{goto G
}
z=ap
H:aq= *_i32(a,uint32(l0)+8)
if n<0{goto I
}
o=n>>5
J:if f<o{goto K
}
V=o
L:W=0
if W<=f{goto M
}
A=W
N:X=o-A
if j<X{goto O
}
Y=X
P:if b<x{goto Q
}
Z=x
R:aa=Fn35764(m,z+A<<1,Y,y+l<<1,Z)
a=m.M
if aa==0{goto a
}
p=(aa-z)>>1
if p<0{goto a
}
ar= *_i32(a,uint32(l4)+16)
ab=int32(*_u16(a,uint32(l4)+4))
if ab&2!=0{goto S
}
ac=ar
T:as= *_i32(a,uint32(l4)+8)
ad=base.I32_extend16_s(ab)
if ad<0{goto U
}
q=ad>>5
V:if d<q{goto W
}
ae=q
X:af=0
if af<=d{goto Y
}
B=af
Z:ag=q-B
if e<ag{goto aa
}
ah=ag
ab:ai=0
if ai<=e{goto ac
}
aj=ai
ad:at=Fn35518(m,l0,p,b,ac,B,aj)
a=m.M
au=m.ExcPending
if au!=0{goto ae
}
C=f+j-(b+p)
if C<=0{goto a
}
if b<=C{f=e+p
j=C
goto x
}
a:return
b:g=ak
goto c
d:c=g
goto e
f:b=l3
goto g
h:h=al
goto i
j:s=h
goto k
l:t=l1
goto m
n:u=t
goto o
p:i=am
goto q
r:d=i
goto s
t:Q=l5
goto u
v:e=Q
goto w
y:k=an
goto z
A:T=c
goto B
C:l=T
goto D
E:y=l2+v
goto F
G:z=l0+v
goto H
I:o=aq
goto J
K:V=f
goto L
M:A=V
goto N
O:Y=j
goto P
Q:Z=b
goto R
S:ac=l4+v
goto T
U:q=as
goto V
W:ae=d
goto X
Y:B=ae
goto Z
aa:ah=e
goto ab
ac:aj=ah
goto ad
ae:return
}
func Fn36056(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var al,am,d,p,an,ao,ap,h,q,C,r,D,E,i,j,F int32
var G,H,I,s,J,k,K,b,t,l,L,N,u,O,P,Q int32
var c,v,R,w,n,S,T,U,x,V,y,W,X,aq,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,z,ai,aj,o,A,B,ak,ar int32
var as,at,e,f,g int32
if l1!=0{goto g
}
Fn37790(m,9260270,9132116,159,8491831)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a: *_i32(a,uint32(l1)+4)=f
*_i32(a,uint32(l1))=e
return g
d:e=c
f=O
g=q
goto a
h:Fn37790(m,9560245,9132116,98,8464180)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
i:Fn37790(m,9260470,9132116,97,8464180)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
g:if l0==0{goto i
}
al=int32(*_u16(a,uint32(l0)))
if al!=2{goto h
}
am= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(l0)+24)
p=am-d
if p<=0{k=d
goto c
}
an= *_i32(a,uint32(l0)+20)
if an!=d{goto j
}
ap=int32(*_u8(a,uint32(d)))
h=ap
k:q= -1
C=1
r=d+C
D=p-C
E=31
if h&E!=E{b=r
t=h
l=D
goto e
}
if p==1{k=r
goto c
}
i=D
j=r
F=h
l:G=F<<8
H=int32(*_i8(a,uint32(j)))
I=G|H&255
if 0<=H{goto m
}
s=j+1
if 16777215<uint32(G){k=s
goto c
}
J=1
if uint32(J)<uint32(i){i=i-J
j=s
F=I
goto l
}
k=s
c:e=0
f=k
g= -1
goto a
e: *_i32(a,uint32(l1)+4)=b
*_i32(a,uint32(l1))=l
L=0
if t== -1{e=L
f=b
g=q
goto a
}
if l==0{e=L
f=b
g=q
goto a
}
N=1
u=l-N
O=b+N
P=int32(*_i8(a,uint32(b)))
Q=P&255
if 0<=P{o=Q
A=u
B=O
goto f
}
c=Q&127
if uint32(c-5)<4294967292{goto d
}
if uint32(u)<uint32(c){goto d
}
v=b+2
R=u-c
w=int32(*_u8(a,uint32(b)+1))
n=c-1
if n==0{o=w
A=R
B=v
goto f
}
S=n&3
if S!=0{goto n
}
aa=n
ab=w
ac=v
o:if 3<=uint32(c-2){goto p
}
aj=ab
q:o=aj
A=R
B=b+c+1
f:if uint32(A)<uint32(o){goto r
}
ak=t
s:e=o
f=B
g=ak
goto a
m:K=1
b=j+K
t=I
l=i-K
goto e
j:ao= *_i32(a,uint32(l0)+8)
h=ao
goto k
n:T=n
U=w
x=v
V=S
t:y=1
W=T-y
X=x+y
aq=int32(*_u8(a,uint32(x)))
Y=aq|U<<8
Z=V-y
if Z!=0{T=W
U=Y
x=X
V=Z
goto t
}
aa=W
ab=Y
ac=X
goto o
p:ad=aa
ae=ac-4
u:af=4
ag=ae+af
ah=ad-af
if ah!=0{ad=ah
ae=ag
goto u
}
z= *_i32(a,uint32(ag))
ai=8
aj=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(ai)%32))^base.I32_rotr(z,ai)
goto q
r:ak= -1
goto s
b:return 0
}
func Fn36995(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aB,b,p,q,L,r,aC,N,aD,O,aE,P,aF,Q,aG,aH int32
var B,aI,aJ,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,C,al,am,an,s,ao,D,ap,t int32
var aq,E,ar,u,as,v,at,au,F,w,c,d,e,x,aK,G int32
var aL,y,f,av,aM,z,aN,g,aO,h,H,aP,aw,aQ,ax,aR int32
var ay,i,aS,I,aT,J,aU,az,j,K,aV,aW,aX,k,aY,aZ int32
var a0,l,a1,a2,a3,n,a4,aA,a5,a6,o,a7,a8,a9,A,ba int32
var bb,bc,bd int32
aB=m.G0
b=aB-304
m.G0=b
p= -32
for{q=l0+p
L=32
r=l1+p
aC=int32(*_u8(a,uint32(r+L)))
*_u8(a,uint32(q+L))=uint8(aC)
N=33
aD=int32(*_u8(a,uint32(r+N)))
*_u8(a,uint32(q+N))=uint8(aD)
O=34
aE=int32(*_u8(a,uint32(r+O)))
*_u8(a,uint32(q+O))=uint8(aE)
P=35
aF=int32(*_u8(a,uint32(r+P)))
*_u8(a,uint32(q+P))=uint8(aF)
Q=p+4
if Q!=0{p=Q
continue
}
break
break
}
aG=int32(*_u8(a,uint32(l0)))
aH=aG&248
*_u8(a,uint32(l0))=uint8(aH)
B=l0+31
aI=int32(*_u8(a,uint32(B)))
aJ=aI&63|64
*_u8(a,uint32(B))=uint8(aJ)
Fn36982(m,b+48,l0)
a=m.M
R= *_i32(a,uint32(b)+128)
S= *_i32(a,uint32(b)+88)
T= *_i32(a,uint32(b)+132)
U= *_i32(a,uint32(b)+92)
V= *_i32(a,uint32(b)+136)
W= *_i32(a,uint32(b)+96)
X= *_i32(a,uint32(b)+140)
Y= *_i32(a,uint32(b)+100)
Z= *_i32(a,uint32(b)+144)
aa= *_i32(a,uint32(b)+104)
ab= *_i32(a,uint32(b)+148)
ac= *_i32(a,uint32(b)+108)
ad= *_i32(a,uint32(b)+152)
ae= *_i32(a,uint32(b)+112)
af= *_i32(a,uint32(b)+156)
ag= *_i32(a,uint32(b)+116)
ah= *_i32(a,uint32(b)+160)
ai= *_i32(a,uint32(b)+120)
aj= *_i32(a,uint32(b)+124)
ak= *_i32(a,uint32(b)+164)
*_i32(a,uint32(b)+292)=aj+ak
*_i32(a,uint32(b)+288)=ah+ai
*_i32(a,uint32(b)+284)=af+ag
*_i32(a,uint32(b)+280)=ad+ae
*_i32(a,uint32(b)+276)=ab+ac
*_i32(a,uint32(b)+272)=Z+aa
*_i32(a,uint32(b)+268)=X+Y
*_i32(a,uint32(b)+264)=V+W
*_i32(a,uint32(b)+260)=U+T
*_i32(a,uint32(b)+256)=R+S
*_i32(a,uint32(b)+244)=ak-aj
*_i32(a,uint32(b)+240)=ah-ai
*_i32(a,uint32(b)+236)=af-ag
*_i32(a,uint32(b)+232)=ad-ae
*_i32(a,uint32(b)+228)=ab-ac
*_i32(a,uint32(b)+224)=Z-aa
*_i32(a,uint32(b)+220)=X-Y
*_i32(a,uint32(b)+216)=V-W
*_i32(a,uint32(b)+212)=T-U
*_i32(a,uint32(b)+208)=R-S
C=b+208
Fn36968(m,C,C)
a=m.M
Fn36970(m,b,b+256,C)
a=m.M
al= *_i32(a,uint32(b+32))
am=28
an= *_i32(a,uint32(b+am))
s=24
ao= *_i32(a,uint32(b+s))
D=20
ap= *_i32(a,uint32(b+D))
t=16
aq= *_i32(a,uint32(b+t))
E=12
ar= *_i32(a,uint32(b+E))
u=8
as= *_i32(a,uint32(b+u))
v=4
at= *_i32(a,uint32(b+v))
au= *_i32(a,uint32(b))
F= *_i32(a,uint32(b+36))
w=19
c=25
d=26
e=((al+(an+(ao+(ap+(aq+(ar+(as+(at+(au+int32(uint32(F*w+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+F)>>(uint(c)%32)*w+au
*_u8(a,uint32(l0))=uint8(e)
x=2
aK=int32(uint32(e)>>(uint(t)%32))
*_u8(a,uint32(l0+x))=uint8(aK)
G=1
aL=int32(uint32(e)>>(uint(u)%32))
*_u8(a,uint32(l0+G))=uint8(aL)
y=5
f=at+e>>(uint(d)%32)
av=14
aM=int32(uint32(f)>>(uint(av)%32))
*_u8(a,uint32(l0+y))=uint8(aM)
z=6
aN=int32(uint32(f)>>(uint(z)%32))
*_u8(a,uint32(l0+v))=uint8(aN)
g=3
aO=int32(uint32(e)>>(uint(s)%32))&g|f<<(uint(x)%32)
*_u8(a,uint32(l0+g))=uint8(aO)
h=as+f>>(uint(c)%32)
H=13
aP=int32(uint32(h)>>(uint(H)%32))
*_u8(a,uint32(l0+u))=uint8(aP)
aw=7
aQ=int32(uint32(h)>>(uint(y)%32))
*_u8(a,uint32(l0+aw))=uint8(aQ)
ax=22
aR=h<<(uint(g)%32)|int32(uint32(f&29360128)>>(uint(ax)%32))
*_u8(a,uint32(l0+z))=uint8(aR)
ay=11
i=ar+h>>(uint(d)%32)
aS=int32(uint32(i)>>(uint(ay)%32))
*_u8(a,uint32(l0+ay))=uint8(aS)
I=10
aT=int32(uint32(i)>>(uint(g)%32))
*_u8(a,uint32(l0+I))=uint8(aT)
J=21
aU=i<<(uint(y)%32)|int32(uint32(h&65011712)>>(uint(J)%32))
*_u8(a,uint32(l0+9))=uint8(aU)
az=15
j=aq+i>>(uint(c)%32)
K=18
aV=int32(uint32(j)>>(uint(K)%32))
*_u8(a,uint32(l0+az))=uint8(aV)
aW=int32(uint32(j)>>(uint(I)%32))
*_u8(a,uint32(l0+av))=uint8(aW)
aX=int32(uint32(j)>>(uint(x)%32))
*_u8(a,uint32(l0+H))=uint8(aX)
k=ap+j>>(uint(d)%32)
*_u8(a,uint32(l0+t))=uint8(k)
aY=j<<(uint(z)%32)|int32(uint32(i&33030144)>>(uint(w)%32))
*_u8(a,uint32(l0+E))=uint8(aY)
aZ=int32(uint32(k)>>(uint(t)%32))
*_u8(a,uint32(l0+K))=uint8(aZ)
a0=int32(uint32(k)>>(uint(u)%32))
*_u8(a,uint32(l0+17))=uint8(a0)
l=ao+k>>(uint(c)%32)
a1=int32(uint32(l)>>(uint(az)%32))
*_u8(a,uint32(l0+J))=uint8(a1)
a2=int32(uint32(l)>>(uint(aw)%32))
*_u8(a,uint32(l0+D))=uint8(a2)
a3=int32(uint32(k)>>(uint(s)%32))&G|l<<(uint(G)%32)
*_u8(a,uint32(l0+w))=uint8(a3)
n=an+l>>(uint(d)%32)
a4=int32(uint32(n)>>(uint(H)%32))
*_u8(a,uint32(l0+s))=uint8(a4)
aA=23
a5=int32(uint32(n)>>(uint(y)%32))
*_u8(a,uint32(l0+aA))=uint8(a5)
a6=n<<(uint(g)%32)|int32(uint32(l&58720256)>>(uint(aA)%32))
*_u8(a,uint32(l0+ax))=uint8(a6)
o=al+n>>(uint(c)%32)
a7=int32(uint32(o)>>(uint(E)%32))
*_u8(a,uint32(l0+27))=uint8(a7)
a8=int32(uint32(o)>>(uint(v)%32))
*_u8(a,uint32(l0+d))=uint8(a8)
a9=o<<(uint(v)%32)|int32(uint32(n&31457280)>>(uint(J)%32))
*_u8(a,uint32(l0+c))=uint8(a9)
A=F+o>>(uint(d)%32)
ba=int32(uint32(A)>>(uint(I)%32))
*_u8(a,uint32(l0+30))=uint8(ba)
bb=int32(uint32(A)>>(uint(x)%32))
*_u8(a,uint32(l0+29))=uint8(bb)
bc=int32(uint32(A&33292288)>>(uint(K)%32))
*_u8(a,uint32(B))=uint8(bc)
bd=A<<(uint(z)%32)|int32(uint32(o&66060288)>>(uint(D)%32))
*_u8(a,uint32(l0+am))=uint8(bd)
m.G0=b+304
return 0
}
func Fn37296(m*base.Module,l0 int32,l1 int32){a:=m.M
var aq,ar,as,at,b,au,B,C,f,i,D,E,p,av,F,G int32
var aw,H,ax,j,t,I,J,K,k,u,L,v,w,ay,N,O int32
var P,Q,R,az,aA,aB,aC,aD,aE,aF,S,aG,g,aH,q,T int32
var U,V,aI,W,X,c,aJ,x,aK,Y,aL,y,Z,aa,ab,ac int32
var aM,d,aN,aO,z,e,aP,ad,ae,h,l,af,ag,r,aQ,ah int32
var ai,aR,aj,aS,n,A,ak,al,am,o,s,aT,aU,aV,aW,aX int32
var aY,aZ,a0,an,a1,a2,a3,a4,a5,a6,a7,a8 int32
var ao,ap float64
aq=m.G0
ar=m.G4
if aq-ar<65536{goto k
}
as=m.G0
m.G0=as-32
if uint32(l1-4)<=4294967293{goto l
}
if 3<=uint32(l1){goto m
}
n:S=0
aG=m.G0
g=aG-32
m.G0=g
if l0==S{goto o
}
q= *_i32(a,uint32(l0)+20)
if 0<q{goto p
}
q: *_i32(a,uint32(g)+16)=9007568
Fn16140(m,l0,10,9742251,g+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l0)+8)=10
z=0
h:m.G0=g+32
e=Fn16150(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ad=0
if e==ad{goto r
}
ae=int32(*_u8(a,uint32(e)))
if ae==0{goto s
}
h=e
l=ae
af=ad
t:ag=h+1
if 0<=base.I32_extend8_s(l){n=ag
goto f
}
r= -1
aQ=int32(*_i8(a,uint32(ag)))
if-65<aQ{o=r
goto d
}
ah=h+2
ai=224
if l&ai!=ai{n=ah
goto f
}
aR=int32(*_i8(a,uint32(ah)))
if-65<aR{o=r
goto d
}
aj=240
if l&aj==aj{goto u
}
n=h+3
f:A=af+1
ak=int32(*_u8(a,uint32(n)))
if ak!=0{h=n
l=ak
af=A
goto t
}
al=0
if al<A{goto v
}
am=al
w:o=am
d:s=o
i:if s<=0{goto x
}
if z!=0{goto y
}
an=9161142
z:a1=Fn15466(m,e,an)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn16176(m,a1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn16145(m,l0,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if e==0{goto c
}
a6= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[a6].(func(*base.Module,int32))(m,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c:a8=m.G0
m.G0=a8+32
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn16139(m,l0,12)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
goto c
a:return
m:b=Fn16150(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
B=0
if b==B{goto A
}
C=int32(*_u8(a,uint32(b)))
if C==0{goto B
}
f=b
i=C
D=B
C:E=f+1
if 0<=base.I32_extend8_s(i){j=E
goto g
}
p= -1
av=int32(*_i8(a,uint32(E)))
if-65<av{k=p
goto e
}
F=f+2
G=224
if i&G!=G{j=F
goto g
}
aw=int32(*_i8(a,uint32(F)))
if-65<aw{k=p
goto e
}
H=240
if i&H==H{goto D
}
j=f+3
g:t=D+1
I=int32(*_u8(a,uint32(j)))
if I!=0{f=j
i=I
D=t
goto C
}
J=0
if J<t{goto E
}
K=J
F:k=K
e:u=k
j:if u==5{goto G
}
H:az=Fn16175(m,9844351)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn16145(m,l0,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[aC].(func(*base.Module,int32))(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto c
I:aE= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[aE].(func(*base.Module,int32))(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto n
A:u= -1
goto j
B:u=0
goto j
D:if i&248!=240{k=p
goto e
}
ax=int32(*_i8(a,uint32(f)+3))
if-65<ax{k=p
goto e
}
j=f+4
goto g
E:K=t
goto F
G:L=9370927
if L!=b{goto J
}
K:Q=0
L:R=Q
M:if R==0{goto I
}
goto H
J:if b==0{goto N
}
v=L
w=b
O:ay=int32(*_u8(a,uint32(v)))
N=int32(*_u8(a,uint32(w)))
O=ay-N
if O!=0{Q=O
goto L
}
P=1
if N!=0{v=v+P
w=w+P
goto O
}
goto K
N:R=1
goto M
o: *_i32(a,uint32(g))=9007568
Fn16140(m,0,10,9742251,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
z=S
goto h
P:x=0
aK= *_i32(a,uint32(c))
switch aK-1{case 0,8:goto Q
case 1:goto R
case 2:goto S
case 3:goto T
default:d=x
}
b:aN= *_i32(a,uint32(l0)+12)
Fn16146(m,aN,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
z=d
goto h
p:T=1
U=q-T
*_i32(a,uint32(l0)+20)=U
V= *_i32(a,uint32(l0)+28)
if q!=T{goto U
}
W=0
V: *_i32(a,uint32(l0)+16)=W
X=V+U<<2
c= *_i32(a,uint32(X))
*_i32(a,uint32(X))=0
if c!=0{goto P
}
goto q
U:aI= *_i32(a,uint32(V+q<<2-8))
W=aI
goto V
R:aM= *_i32(a,uint32(c)+8)
d=aM
goto b
S:ao= *_f64(a,uint32(c)+16)
ap=float64(0)
d=base.F64_gt(ao,ap)|base.F64_lt(ao,ap)
goto b
T:y= *_i32(a,uint32(c)+24)
if y==0{d=x
goto b
}
if y==0{goto W
}
Z=Fn37997(m,y)
a=m.M
aa=0
if aa<Z{goto X
}
ab=aa
Y:ac=ab
Z:d=base.B2i32(ac!=0)
goto b
Q:Y= *_i32(a,uint32(c)+4)
if Y==0{d=x
goto b
}
aL= *_i32(a,uint32(Y))
d=base.B2i32(aL!=0)
goto b
W:ac=0
goto Z
X:ab=Z
goto Y
r:s= -1
goto i
s:s=0
goto i
u:if l&248!=240{o=r
goto d
}
aS=int32(*_i8(a,uint32(h)+3))
if-65<aS{o=r
goto d
}
n=h+4
goto f
v:am=A
goto w
x:if s<0{goto aa
}
ab:aW=Fn16175(m,9844351)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn16145(m,l0,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *(*int32)(unsafe.Add(a,_consts[0]))
m.T0[aZ].(func(*base.Module,int32))(m,e)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto c
aa:aT= *(*int32)(unsafe.Add(a,_consts[285]))
aU= *(*int32)(unsafe.Add(a,_consts[286]))
m.T0[aU].(func(*base.Module,int32,int32,int32))(m,aT,9793093,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto ab
y:an=9557693
goto z
}
func Fn37884(m*base.Module,l0 float64)float64{a:=m.M
var d,h,i int64
var j,b,k,l,e,z,A,n,o,p,B,C,D,E,F,G float64
var H,I,J,q,K,r,s,L,N,O,c,t,u,v,f,P float64
var Q,R,S,T,U,V,w float64
var x,y,g int32
d=base.I64_reinterpret_f64(l0)
if uint64(d-4606800540372828160)<=581272283906047{goto a
}
x=base.I32_wrap_i64(int64(uint64(d)>>48))
if uint32(x-32752)<=4294934559{goto b
}
h=d
c:i=h-4604367669032910848
g=base.I32_wrap_i64(int64(uint64(i)>>46))&63<<4
K= *_f64(a,uint32(g)+uint32(_consts[299]))
r=base.F64_add(K,base.F64_convert_i64_s(i>>52))
s= *(*float64)(unsafe.Add(a,_consts[287]))
L= *_f64(a,uint32(g)+uint32(_consts[300]))
N= *_f64(a,uint32(g)+uint32(_consts[301]))
O= *_f64(a,uint32(g)+uint32(_consts[302]))
c=base.F64_mul(L,base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496),N),O))
t=base.F64_reinterpret_i64(base.I64_reinterpret_f64(c)& -4294967296)
u=base.F64_mul(s,t)
v=base.F64_add(r,u)
f=base.F64_mul(c,c)
P= *(*float64)(unsafe.Add(a,_consts[303]))
Q= *(*float64)(unsafe.Add(a,_consts[304]))
R= *(*float64)(unsafe.Add(a,_consts[305]))
S= *(*float64)(unsafe.Add(a,_consts[306]))
T= *(*float64)(unsafe.Add(a,_consts[307]))
U= *(*float64)(unsafe.Add(a,_consts[308]))
V= *(*float64)(unsafe.Add(a,_consts[298]))
w=base.F64_add(v,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(base.F64_mul(f,f),base.F64_add(base.F64_mul(c,P),Q)),base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(c,R),S)),base.F64_add(base.F64_mul(c,T),U)))),base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c,t),s),base.F64_mul(V,c)),base.F64_add(u,base.F64_sub(r,v)))))
d:return w
a:j= *(*float64)(unsafe.Add(a,_consts[287]))
b=base.F64_add(l0,float64(-1))
k=base.F64_reinterpret_i64(base.I64_reinterpret_f64(b)& -4294967296)
l=base.F64_mul(j,k)
e=base.F64_mul(b,b)
z= *(*float64)(unsafe.Add(a,_consts[288]))
A= *(*float64)(unsafe.Add(a,_consts[289]))
n=base.F64_mul(e,base.F64_add(base.F64_mul(b,z),A))
o=base.F64_add(l,n)
p=base.F64_mul(e,e)
B= *(*float64)(unsafe.Add(a,_consts[290]))
C= *(*float64)(unsafe.Add(a,_consts[291]))
D= *(*float64)(unsafe.Add(a,_consts[292]))
E= *(*float64)(unsafe.Add(a,_consts[293]))
F= *(*float64)(unsafe.Add(a,_consts[294]))
G= *(*float64)(unsafe.Add(a,_consts[295]))
H= *(*float64)(unsafe.Add(a,_consts[296]))
I= *(*float64)(unsafe.Add(a,_consts[297]))
J= *(*float64)(unsafe.Add(a,_consts[298]))
return base.F64_add(o,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(p,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(b,B),C)),base.F64_add(base.F64_mul(b,D),E))),base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(b,F),G)),base.F64_add(base.F64_mul(b,H),I)))),base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b,k),j),base.F64_mul(b,J)),base.F64_add(n,base.F64_sub(l,o)))))
b:if base.F64_eq(l0,float64(0))!=0{goto e
}
if d==9218868437227405312{w=l0
goto d
}
y=32752
if base.B2i32(x&y!=y)&base.B2i32(0<=d)==0{goto f
}
h=base.I64_reinterpret_f64(base.F64_mul(l0,float64(4.503599627370496e+15)))-234187180623265792
goto c
e:return math.Float64frombits(uint64(0xfff0000000000000))
f:q=base.F64_sub(l0,l0)
return base.F64_div(q,q)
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
