//go:build !arm64 && !amd64

package p164
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p163"
"unsafe"
)
func Fn501(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,ak,g,B,al,n,am,c,C,y,b,o,an,D,ao,z int32
var A,E,F,G,p,H,q,I,ap,aq,J,ar,K,as,L,at int32
var au,av,N,r,h,O,P,Q,aw,ax,s,t,ay,R,az,i int32
var aA,S,aB,T,U,aC,d,V,aD,u,aE,aF,W,aG,aH,aI int32
var X,aJ,Y,Z,aK,e,aa,aL,v,aM,aN,ab,aO,aP,aQ,aR int32
var aS,j,aT,ac,aU,aV,aW,aX,ad,aY,k,l,aZ,ae,a0,af int32
var a1,ag,ah,a2,f,ai,a3,w,a4,a5,aj,a6,a7,a8,a9 int32
_=a7
x=0
ak=m.G0
g=ak-16
m.G0=g
B= *_i32(a,uint32(l0)+28)
if B&-2!=2{goto k
}
c=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto l
}
J=C
m:if J&255==6{goto n
}
K=Fn11520(m,c,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if K!=0{N=K
goto g
}
L= *(*int32)(unsafe.Add(a,_consts[0]))
if L==0{goto o
}
au= *_i32(a,uint32(L)+4)
Fn11503(m,5,1,au+20,0,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b:m.G0=g+16
return
k:Fn11502(m,2,3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
n=0
Fn11503(m,1,n,n,n,n)
a=m.M
am=m.ExcPending
if am==0{goto b
}
a:return
c:if B==2{s=1
goto e
}
O=int32(*_u8(a,uint32(l0)+88))
if O==3{s=1
goto e
}
if O!=2{goto p
}
s=0
e: *_i32(a,uint32(l1)+8)=2
t=Fn567(m,r,h,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if t==0{goto q
}
i=Fn17197(m,24127388)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if i==0{goto r
}
if s!=0{goto h
}
aH=Fn19523(m,i,t)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto h
}
X=Fn17917(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if X==0{goto d
}
Y= *(*int32)(unsafe.Add(a,_consts[1]))
if Y==0{goto s
}
e=Y
t:aa=X
u:aL= *_i32(a,uint32(e)+64)
v=base.I32_rem_s(aL+1,int32(16))
*_i32(a,uint32(e)+64)=v
aM= *_i32(a,uint32(e)+68)
if aM==v{goto v
}
w: *_i32(a,uint32(e+v<<2))=aa
ab=Fn17917(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if ab!=0{aa=ab
goto u
}
d:a7=Fn17198(m,i)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
i:if h==0{goto b
}
Fn20024(m,t)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
g:r=0
h=N
goto c
l:y= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[0]))
if b==0{r=y
h=x
goto c
}
o= *_i32(a,uint32(y)+16)
if o==b{r=y
h=x
goto c
}
an=int32(*_u8(a,uint32(b)+16))
if an&1!=0{goto x
}
G=o
y:p= *_i32(a,uint32(G)+8)
H=base.B2i32(p==b)
if p==b{q=H
goto f
}
if p!=0{G=p
goto y
}
q=H
f:I=q
z:if I!=0{goto A
}
aq=int32(*_u8(a,uint32(l0)+56))
J=aq
goto m
x:D= *_i32(a,uint32(o)+312)
if D==0{goto B
}
ao= *_i32(a,uint32(o)+328)
z=ao
A=D-1
C:E= *_i32(a,uint32(z))
F=base.B2i32(E==b)
if E==b{q=F
goto f
}
if A!=0{z=z+4
A=A-1
goto C
}
q=F
goto f
B:I=0
goto z
A:ap= *_i32(a,uint32(c))
r=ap
h=x
goto c
n:ar= *_i32(a,uint32(c))
N=ar
goto g
o:Fn11503(m,9,1,0,34,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
p:P=l0+80
Q=Fn11523(m,P,3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if Q!=2{s=base.B2i32(Q!=0)
goto e
}
Fn11503(m,9,3,0,2,P)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
q:R=0
Fn10898(m,R,2,9027122,R)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
r:S=Fn17917(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if S==0{goto i
}
T= *(*int32)(unsafe.Add(a,_consts[1]))
if T==0{goto D
}
d=T
E:V=S
F:aD= *_i32(a,uint32(d)+64)
u=base.I32_rem_s(aD+1,int32(16))
*_i32(a,uint32(d)+64)=u
aE= *_i32(a,uint32(d)+68)
if aE==u{goto G
}
H: *_i32(a,uint32(d+u<<2))=V
W=Fn17917(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if W!=0{V=W
goto F
}
goto i
D:U=Fn11492(m,1,72)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=U
d=U
goto E
G:aF=base.I32_rem_s(base.I32_extend8_s(u+1),int32(16))
*_i32(a,uint32(d)+68)=aF
goto H
h:aP=Fn19141(m,i,t)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto j
}
aR=Fn17205(m,i,115,0,g+12)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR<=0{goto j
}
j= *_i32(a,uint32(l0)+64)
aT= *_i32(a,uint32(j)+24)
if aT!=0{goto I
}
Fn13804(m,j+8)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ad= *_i32(a,uint32(g)+12)
aY= *_i32(a,uint32(ad)+4)
k= *_i32(a,uint32(ad))
l=Fn11462(m,(k+28)&-8)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
ae=l+20
if k!=0{goto J
}
K:a0=0
*_u8(a,uint32(k+ae))=uint8(a0)
*_i32(a,uint32(j)+16)=262
*_i32(a,uint32(j)+8)=l
L: *_i32(a,uint32(l1)+8)=3
goto d
s:Z=Fn11492(m,1,72)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=Z
e=Z
goto t
v:aN=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(e)+68)=aN
goto w
j:af=Fn17917(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if af==0{goto d
}
ag= *(*int32)(unsafe.Add(a,_consts[1]))
if ag==0{goto M
}
f=ag
N:ai=af
O:a3= *_i32(a,uint32(f)+64)
w=base.I32_rem_s(a3+1,int32(16))
*_i32(a,uint32(f)+64)=w
a4= *_i32(a,uint32(f)+68)
if a4==w{goto P
}
Q: *_i32(a,uint32(f+w<<2))=ai
aj=Fn17917(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if aj!=0{ai=aj
goto O
}
goto d
I:ac= *_i32(a,uint32(g)+12)
aU= *_i32(a,uint32(ac)+4)
aV= *_i32(a,uint32(ac))
Fn11621(m,j,aU,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto L
J:base.MemoryCopy(m,ae,aY,k)
goto K
M:ah=Fn11492(m,1,72)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=ah
f=ah
goto N
P:a5=base.I32_rem_s(base.I32_extend8_s(w+1),int32(16))
*_i32(a,uint32(f)+68)=a5
goto Q
}
func Fn832(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,c,O,P,Q,R,S,T,h,e,q,U,v,V,W,d int32
var X,Y,n,w,r,s,Z,x,o,i,aa,ab,y,ac,t,b int32
var ad,p,ae,af,u,g,ag,ah,ai,aj,z,ak,al,am,an,ao int32
var A,ap,aq,B,ar,C,as,at,au,D,av,E,aw,ax,ay,F int32
var az,G,aA,aB,aC,aD,l,aE,aF,j,aG,H,I,aH,aI,k int32
var aJ,aK,J,aL int32
var K,L,aM,N,aN int64
f=m.G0
c=f+ -64
m.G0=c
*_i64(a,uint32(c)+40)=2
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f+-32))=f+ -24
P= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(c)+20)=P
*_i32(a,uint32(c)+28)=f+ -12
*_i32(a,uint32(c)+24)=f+ -8
*_i32(a,uint32(c)+16)=f+ -16
Q=Fn11538(m,O,8784305,f+-48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
K= *_i64(a,uint32(c)+40)
if 6<=uint64(K){goto l
}
T= *_i32(a,uint32(c)+48)
h= *_i32(a,uint32(T))
e=h-88
q=h-28
U= *_i32(a,uint32(q))
if U==1{goto m
}
N=K
n:s= *_i32(a,uint32(c)+52)
if s!=0{goto f
}
if N==4{goto f
}
*_i32(a,uint32(l1)+8)=6
Z= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l1))=Z
b:m.G0=c- -64
return
a:return
l:Fn11511(m,3,9274554,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
m:v=0
*_i32(a,uint32(q))=v
if e==v{goto c
}
V= *_i32(a,uint32(e)+32)
if V==0{goto c
}
W= *_i32(a,uint32(e)+36)
if W==0{goto c
}
d= *_i32(a,uint32(e)+28)
if d==0{goto c
}
X= *_i32(a,uint32(d))
if X!=e{goto c
}
Y= *_i32(a,uint32(d)+4)
if 31<uint32(Y-16180){goto c
}
n=0
*_i32(a,uint32(d)+52)=n
L=0
*_i64(a,uint32(d)+44)=L
*_i32(a,uint32(d)+32)=n
*_i32(a,uint32(e)+44)=n
*_i64(a,uint32(e)+20)=L
*_i32(a,uint32(e)+8)=n
w= *_i32(a,uint32(d)+12)
if w!=0{goto o
}
p: *_i64(a,uint32(d)+60)=0
*_i32(a,uint32(d)+36)=0
*_i32(a,uint32(d)+24)=32768
*_i64(a,uint32(d)+16)= -4294967296
*_i64(a,uint32(d)+4)=16180
*_i64(a,uint32(d)+uint32(_consts[4]))= -4294967295
r=d+1332
*_i32(a,uint32(d)+112)=r
*_i32(a,uint32(d)+84)=r
*_i32(a,uint32(d)+80)=r
c:aM= *_i64(a,uint32(c)+40)
N=aM
goto n
o: *_i32(a,uint32(e)+48)=w&1
goto p
f:x=8192
if uint32(s)<=uint32(x){goto q
}
o=s
r:i=Fn11462(m,(o+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i64(a,uint32(i))=94489280513
*_i32(a,uint32(i)+16)=o
*_i64(a,uint32(i)+8)=0
ab= *_i32(a,uint32(c)+56)
*_i32(a,uint32(e))=ab
*_i32(a,uint32(h-76))=i+20
y=h-72
*_i32(a,uint32(y))=o
ac= *_i32(a,uint32(c)+52)
*_i32(a,uint32(h-84))=ac
*_i32(a,uint32(c)+60)=i
t=h-32
b=i
s:ad= *_i32(a,uint32(c)+40)
p=Fn15008(m,e,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(q))=p
af= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(y))
g=af-u
switch p+5{case 0:goto t
default:case 5:goto u
case 6:goto d
case 7:goto v
}
ax=int32(*_u8(a,uint32(b)+4))
if ax&64!=0{goto g
}
ay= *_i32(a,uint32(b))
F=ay-1
*_i32(a,uint32(b))=F
if F!=0{goto g
}
Fn11415(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
g:if uint32(p-3)<4294967287{goto w
}
G=2-p
x:aA= *_i32(a,uint32(G<<2)+uint32(_consts[5]))
*_i32(a,uint32(c))=aA
Fn10898(m,0,2,8635152,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:o=x
goto r
e:aL= *_i32(a,uint32(c)+60)
b=aL
goto s
d:aC=int32(*_u8(a,uint32(b)+4))
if aC&64!=0{goto h
}
aD= *_i32(a,uint32(b))
if aD!=1{goto h
}
l=Fn11467(m,b,1,g,24)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i64(a,uint32(l)+8)=0
*_i32(a,uint32(l)+16)=g
aF= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=aF& -513
k=l
i:aJ=0
*_u8(a,uint32(k+g)+20)=uint8(aJ)
*_i32(a,uint32(l1))=k
aK= *_i32(a,uint32(k)+4)
if aK&64!=0{goto y
}
J=262
z: *_i32(a,uint32(l1)+8)=J
*_i32(a,uint32(c)+60)=k
goto b
v:z= *_i32(a,uint32(t))
if z!=0{goto A
}
at=int32(*_u8(a,uint32(b)+4))
if at&64!=0{goto j
}
au= *_i32(a,uint32(b))
D=au-1
*_i32(a,uint32(b))=D
if D!=0{goto j
}
Fn11415(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j:E=0
Fn10898(m,E,2,9551751,E)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
t:aN= *_i64(a,uint32(c)+40)
if aN!=4{goto d
}
if u!=0{goto d
}
ai=Fn833(m,f+-4,g,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto b
}
goto e
u:if u!=0{goto d
}
ag=Fn833(m,f+-4,g,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto e
}
goto b
A:ak= *_i32(a,uint32(h-24))
al=Fn15011(m,e,z,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(t))
Fn11415(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
A=0
*_i32(a,uint32(t))=A
if al==A{goto e
}
ap=int32(*_u8(a,uint32(b)+4))
if ap&64!=0{goto k
}
aq= *_i32(a,uint32(b))
B=aq-1
*_i32(a,uint32(b))=B
if B!=0{goto k
}
Fn11415(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
k:C=0
Fn10898(m,C,2,9527152,C)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
w:G=9
goto x
h:j=Fn11462(m,(g+28)&-8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(j)+16)=g
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
H=g+1
if H!=0{goto B
}
C:aH=int32(*_u8(a,uint32(b)+4))
if aH&64!=0{k=j
goto i
}
aI= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aI-1
k=j
goto i
B:I=20
base.MemoryCopy(m,j+I,b+I,H)
goto C
y:J=6
goto z
}
func Fn838(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,n,o,p,q,r,s,t,u,v,w,e,c int32
var x,f,g,y,z,A,h,d,B,i,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=n,p,C,E,G,I,K,N,P,R,T,V,X,Z,ab,ad
_,_,_,_,_,_,_,_,_,_,_,_,_=af,ah,aj,al,an,ap,ar,at,av,ax,az,aB,aD
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
b=l-384
m.G0=b
n=Fn11232(m,9138456,10385552)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=Fn11119(m,9511208,10385564)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn10983(m,8663255,12,437)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn10982(m,8663255,12,438)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn10982(m,8738873,23,438)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.MemoryFill(m,b+8,int32(0),int32(376))
u= *(*int32)(unsafe.Add(a,_consts[6]))
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,8450184,14,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e=0
*_i32(a,uint32(b)+368)=e
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=v
c=Fn11597(m,b+8,e,536879136)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=c
*_i32(a,uint32(c)+292)=439
f=27969512
*_i32(a,uint32(c)+280)=f
base.MemoryCopy(m,f,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[7]))=440
*(*int32)(unsafe.Add(a,_consts[8]))=441
*(*int32)(unsafe.Add(a,_consts[9]))=88
*(*int32)(unsafe.Add(a,_consts[10]))=207
g=0
*(*int32)(unsafe.Add(a,_consts[11]))=g
base.MemoryFill(m,b+8,g,int32(376))
y= *(*int32)(unsafe.Add(a,_consts[6]))
z=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,8450199,14,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=0
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=z
d=Fn11597(m,b+8,h,536879136)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[12]))=d
*_i32(a,uint32(d)+292)=442
i=27969616
*_i32(a,uint32(d)+280)=i
base.MemoryCopy(m,i,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[13]))=443
*(*int32)(unsafe.Add(a,_consts[14]))=444
*(*int32)(unsafe.Add(a,_consts[15]))=88
*(*int32)(unsafe.Add(a,_consts[16]))=207
*(*int32)(unsafe.Add(a,_consts[17]))=0
C=Fn11936(m,9238980,10,31,1,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn11936(m,9292503,13,15,1,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn11936(m,9178173,17,-15,1,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn11936(m,9238961,18,31,1,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn11936(m,9292481,21,15,1,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn11936(m,9274420,13,0,1,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn11936(m,9274450,18,1,1,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11936(m,9274469,15,2,1,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn11936(m,9274434,15,3,1,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11936(m,9268398,10,5,1,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11936(m,9274653,11,4,1,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11936(m,9316967,13,1,1,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11936(m,9169373,17,2,1,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11936(m,9301858,8,3,1,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn11936(m,9314620,10,4,1,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11936(m,9170007,21,0,1,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn11939(m,9247969,12,9412154,1,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn11936(m,9252863,11,4896,1,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn11936(m,9267125,7,0,1,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11936(m,9311544,15,1,1,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn11936(m,9196329,14,2,1,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn11936(m,9241092,10,-1,1,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn11936(m,9227338,17,-2,1,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11936(m,9228508,15,-3,1,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn11936(m,9227286,14,-4,1,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn11936(m,9227881,14,-5,1,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11936(m,9227219,18,-6,1,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn13406(m,10385328,l1,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn2423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var Q,c,R,n,S,T,U,V,t,W,u,X,Y,Z,aa,ab int32
var v,w,x,y,ac,ad,ae,z,A,af,ag,ah,ai,B,C,D int32
var E,aj,ak,al,o,F,g,am,d,f,an,h,ao,i,j,p int32
var ap,G,aq,H,q,I,b,k,J,e,K,L,ar,as,at,au int32
var av,aw,ax,ay,N,r,s,az,aA,aB,aC,aD,aE,O,aF,aG int32
var aH,aI,P,l int32
_,_,_,_,_=ap,as,av,ax,az
Q=m.G0
c=Q-48
m.G0=c
if l0==0{goto h
}
R=int32(*_u8(a,uint32(l0)+uint32(_consts[18])))
if R==1{goto i
}
T=1
*_u8(a,uint32(l0)+uint32(_consts[18]))=uint8(T)
U=Fn2419(m,l0,l4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto b
}
t=Fn2420(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if t==0{goto b
}
if 0<l5{goto j
}
k:af=Fn2415(m,l0,9223966,4,l2,l3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto b
}
*_i32(a,uint32(l0)+144)=0
ah=Fn2408(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto b
}
B=l0+148
l:C=int32(*_u8(a,uint32(B)))
if 9<uint32((C-48)&255){goto d
}
D=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((D-48)&255){goto d
}
E=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((E-48)&255){goto d
}
aj=int32(*_u8(a,uint32(l0)+151))
if aj==32{goto m
}
d:ak=Fn2408(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto l
}
b:Fn2411(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
P=0
*_u8(a,uint32(l0)+uint32(_consts[18]))=uint8(P)
l=P
e:m.G0=c+48
return l
h:l=0
goto e
i:n=0
Fn10898(m,n,2,8901525,n)
a=m.M
S=m.ExcPending
if S==0{l=n
goto e
}
a:return 0
j: *_i64(a,uint32(c))=l5
u=Fn11088(m,c+16,20,9012999,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if u<0{goto b
}
Y=Fn2415(m,l0,9183509,4,c+16,u)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto b
}
*_i32(a,uint32(l0)+144)=0
aa=Fn2408(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto b
}
v=l0+148
n:w=int32(*_u8(a,uint32(v)))
if 9<uint32((w-48)&255){goto f
}
x=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((x-48)&255){goto f
}
y=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((y-48)&255){goto f
}
ac=int32(*_u8(a,uint32(l0)+151))
if ac==32{goto o
}
f:ad=Fn2408(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto n
}
goto b
o:z=w*100+x*10+y-5328
*_i32(a,uint32(l0)+144)=z
base.MemoryCopy(m,v,l0+152,int32(4092))
A= *_i32(a,uint32(l0)+uint32(_consts[19]))
if A!=0{goto p
}
q:if z!=350{goto b
}
goto k
p: *_i32(a,uint32(l0)+uint32(_consts[19]))=A-4
goto q
m:o=C*100+D*10+E-5328
*_i32(a,uint32(l0)+144)=o
base.MemoryCopy(m,B,l0+152,int32(4092))
F= *_i32(a,uint32(l0)+uint32(_consts[19]))
if F!=0{goto r
}
s:if base.B2i32(o!=150)&base.B2i32(o!=125)!=0{goto b
}
g=Fn2421(m,t,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if g==0{goto b
}
d=g+12
f=0
c:an= *_i32(a,uint32(g)+4)
h=Fn2417(m,l0,an,d,4096)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
switch h+1{case 0:goto b
case 1:goto t
default:}
if l4!=1{goto u
}
i=h+d
if f&1!=0{goto v
}
q=d
w:I=0
if uint32(i)<=uint32(q){f=I
goto c
}
b=q
k=I
x:J=i-b
e=Fn37982(m,b,13,J)
a=m.M
if e!=0{goto y
}
az=Fn11217(m,l1,b,J)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f=k
goto c
r: *_i32(a,uint32(l0)+uint32(_consts[19]))=F-4
goto s
u:aG=Fn11217(m,l1,d,h)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==h{goto c
}
goto b
t:if f&1!=0{goto z
}
g:Fn2411(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn2409(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto b
}
O= *_i32(a,uint32(l0)+144)
if base.B2i32(O!=250)&base.B2i32(O!=226)!=0{goto b
}
aF=0
*_u8(a,uint32(l0)+uint32(_consts[18]))=uint8(aF)
l=1
goto e
v:j=10
p=int32(*_u8(a,uint32(d)))
ap=base.B2i32(p==j)
if p==j{goto A
}
G=13
B:Fn11215(m,l1,G)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if p==j{goto C
}
H=d
D:q=H
goto w
A:G=j
goto B
C:H=g+13
goto D
y:K=e+1
if uint32(K)<uint32(i){goto E
}
ax=Fn11217(m,l1,b,e-b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
N=1
F:r=N
s=K
G:if uint32(s)<uint32(i){b=s
k=r
goto x
}
f=r
goto c
E:L=e-b
ar=int32(*_u8(a,uint32(e)+1))
if ar==10{goto H
}
av=Fn11217(m,l1,b,L+1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
N=k
goto F
H:as=Fn11217(m,l1,b,L)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn11215(m,l1,10)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
r=k
s=e+2
goto G
z:Fn11215(m,l1,13)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto g
goto g
}
func Fn2557(m*base.Module,l0 int32,l1 int32){a:=m.M
var aj,b,E,ak,l,al,n,d,am,an,o,ao,F,ap,t,u int32
var G,H,I,p,J,q,K,aq,v,ar,as,at,w,au,av,aw int32
var L,ax,x,ay,az,aA,N,aB,y,aC,aD,aE,O,aF,P,aG int32
var aH,r,aI,aJ,aK,z,aL,A,Q,aM,R,f,aN,aO,S,h int32
var aP,B,T,aQ,aR,i,s,U,V,aS,aT,j,aU,aV,aW,W int32
var X,aX,Y,Z,aY,aZ,a0,aa,c,a1,a2,a3,ab,ac,a4,a5 int32
var a6,e,a7,k,a8,a9,ba,ad,bb,ae,bc,af,g,bd,be,ag int32
var bf,bg,bh,C,D,bi,ah,ai,bj,bk,bl int64
_=a8
aj=m.G0
b=aj-80
m.G0=b
E= *_i32(a,uint32(l0)+28)
if uint32(E-6)<=4294967293{goto j
}
n=l0+48
d= *(*int32)(unsafe.Add(a,_consts[20]))
am=int32(*_u8(a,uint32(l0)+56))
if am==8{goto k
}
v=d
l:if v==0{goto m
}
as= *_i32(a,uint32(v)+4)
Fn11503(m,3,1,as+20,0,n)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=b+80
return
j:Fn11502(m,4,5)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
al=m.ExcPending
if al==0{goto b
}
a:return
d:w=l0- -64
au=int32(*_u8(a,uint32(l0)+72))
if au==4{goto n
}
av=Fn11526(m,w,b+72,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto f
}
L=0
Fn11503(m,9,2,L,L,w)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
k:if d==0{goto d
}
an= *_i32(a,uint32(n))
o= *_i32(a,uint32(an)+16)
if o==d{goto d
}
ao=int32(*_u8(a,uint32(d)+16))
if ao&1!=0{goto o
}
I=o
p:p= *_i32(a,uint32(I)+8)
J=base.B2i32(p==d)
if p==d{q=J
goto e
}
if p!=0{I=p
goto p
}
q=J
e:K=q
q:if K!=0{goto d
}
aq= *(*int32)(unsafe.Add(a,_consts[20]))
v=aq
goto l
o:F= *_i32(a,uint32(o)+312)
if F==0{goto r
}
ap= *_i32(a,uint32(o)+328)
t=ap
u=F-1
s:G= *_i32(a,uint32(t))
H=base.B2i32(G==d)
if G==d{q=H
goto e
}
if u!=0{t=t+4
u=u-1
goto s
}
q=H
goto e
r:K=0
goto q
m:Fn11503(m,9,1,0,18,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
f:x=l0+80
ay=int32(*_u8(a,uint32(l0)+88))
if ay==4{goto t
}
az=Fn11526(m,x,b- -64,3)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto g
}
N=0
Fn11503(m,9,3,N,N,x)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
n:bf= *_i64(a,uint32(w))
*_i64(a,uint32(b)+72)=bf
goto f
g:y=l0+96
aC=int32(*_u8(a,uint32(l0)+104))
if aC==4{goto u
}
aD=Fn11526(m,y,b+56,4)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto h
}
O=0
Fn11503(m,9,4,O,O,y)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
t:bg= *_i64(a,uint32(x))
*_i64(a,uint32(b)+64)=bg
goto g
h:if E==4{goto v
}
P=l0+112
aG=int32(*_u8(a,uint32(l0)+120))
if aG==7{r=P
goto i
}
Fn11503(m,9,5,0,6,P)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
u:bh= *_i64(a,uint32(y))
*_i64(a,uint32(b)+56)=bh
goto h
i:C= *_i64(a,uint32(b)+64)
if 2147483648<=uint64(C){goto w
}
D= *_i64(a,uint32(b)+56)
if 2147483648<=uint64(D){goto x
}
aK= *_i32(a,uint32(n))
z= *_i32(a,uint32(aK-8))
if r!=0{goto y
}
ae=0
bc=m.G0
af=32
g=bc-af
m.G0=g
*_i32(a,uint32(g)+20)=ae
*_i32(a,uint32(g)+16)=base.I32_wrap_i64(D)
*_i32(a,uint32(g)+12)=base.I32_wrap_i64(C)
bl=Fn37737(m,ae)
a=m.M
bd=Fn14000(m)
a=m.M
*_i32(a,uint32(g)+28)=bd*base.I32_wrap_i64(bl)
be=Fn2581(m,z,g+12)
a=m.M
m.G0=g+af
if be!=0{goto z
}
ag=2
A: *_i32(a,uint32(l1)+8)=ag
goto b
v:r=0
goto i
w: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
x: *_i32(a,uint32(b)+16)=2147483647
Fn11511(m,4,9102204,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
y:aL= *_i32(a,uint32(r))
A= *_i32(a,uint32(aL)+24)
if A==0{goto B
}
h=Fn11465(m,A,4,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
B= *_i32(a,uint32(r))
T= *_i32(a,uint32(B)+20)
if T!=0{goto C
}
D:a4= *_i32(a,uint32(b)+64)
a5= *_i32(a,uint32(b)+56)
a6=m.G0
e=a6-32
m.G0=e
*_i32(a,uint32(e)+24)=h
*_i32(a,uint32(e)+16)=a5
*_i32(a,uint32(e)+12)=a4
*_i32(a,uint32(e)+20)=A
a7=m.G0
k=a7-16
m.G0=k
*_i64(a,uint32(k)+8)=0
ai=1000000000
a8=Fn37745(m,0,ai,k+8)
a=m.M
bj= *_i64(a,uint32(k)+8)
bk=base.I64_div_u_s(bj,ai)
m.G0=k+16
a9=Fn14000(m)
a=m.M
*_i32(a,uint32(e)+28)=a9*base.I32_wrap_i64(bk)
ba=Fn2581(m,z,e+12)
a=m.M
m.G0=e+32
if ba!=0{goto E
}
ad=2
F: *_i32(a,uint32(l1)+8)=ad
Fn11415(m,h)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
B:Q=0
aM=m.G0
R=32
f=aM-R
m.G0=f
*_i32(a,uint32(f)+20)=Q
*_i32(a,uint32(f)+16)=base.I32_wrap_i64(D)
*_i32(a,uint32(f)+12)=base.I32_wrap_i64(C)
bi=Fn37737(m,Q)
a=m.M
aN=Fn14000(m)
a=m.M
*_i32(a,uint32(f)+28)=aN*base.I32_wrap_i64(bi)
aO=Fn2581(m,z,f+12)
a=m.M
m.G0=f+R
if aO!=0{goto G
}
S=2
H: *_i32(a,uint32(l1)+8)=S
goto b
G:S=3
goto H
C:aQ= *_i32(a,uint32(B)+8)
aR= *_i32(a,uint32(B)+16)
i=aR
s=0
U=T
I:V=int32(*_u8(a,uint32(i+8)))
if V!=0{goto J
}
ab=s
K:ac=U-1
if ac!=0{i=i+(32-aQ<<2&16)
s=ab
U=ac
goto I
}
goto D
J:aS=0
*_u8(a,uint32(b)+55)=uint8(aS)
if V==10{goto L
}
j=i
M:ah=Fn13638(m,j,b+55)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=int32(*_u8(a,uint32(b)+55))
if aV==1{goto N
}
if 2147483648<=uint64(ah){goto O
}
*_u32(a,uint32(h+s<<2))=uint32(ah)
ab=s+1
goto K
L:aT= *_i32(a,uint32(i))
j=aT+8
goto M
N:Fn11415(m,h)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
W=int32(*_u8(a,uint32(j)+8))
if W==10{goto P
}
Y=j
Z=W
Q:switch Z&255-2{case 0,1,16:goto R
case 2:goto S
case 3:goto T
case 4:goto U
case 5:goto V
case 6:goto W
case 7:goto X
case 8,9,13,15:goto Y
case 10:goto Z
case 11:goto aa
case 12:goto ab
case 14:goto ac
case 17:goto ad
default:aa=8793884
}
ae:c=aa
c: *_i32(a,uint32(b)+32)=c
Fn11510(m,5,8753489,b+32)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
R:aa=8787396
goto ae
Y:base.Wasm_trap_unreachable()
for{}
ad:c=8524527
goto c
ac:c=9023364
goto c
ab:c=9017202
goto c
V:c=8423666
goto c
aa:c=8952703
goto c
Z:c=8952984
goto c
X:c=8987399
goto c
U:c=8850815
goto c
T:c=8524692
goto c
S:c=8482294
goto c
W:aY= *_i32(a,uint32(Y))
aZ= *_i32(a,uint32(aY)+16)
a0= *_i32(a,uint32(aZ)+4)
c=a0+20
goto c
P:X= *_i32(a,uint32(j))
aX=int32(*_u8(a,uint32(X)+16))
Y=X+8
Z=aX
goto Q
O:Fn11415(m,h)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+48)=2147483647
Fn11511(m,5,9102013,b+48)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
E:ad=3
goto F
z:ag=3
goto A
}
func Fn4429(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,ah,ai,aj,b,u,ak,v,al,am,C,D,an,d,w,ao int32
var E,ap,aq,x,F,G,H,ar,as,h,y,I,J,K,at,p int32
var q,r,L,N,O,P,au,av,j,g,aw,ax,k,ay,az,Q int32
var aA,aB,aC,aD,z,R,S,A,aE,T,U,V,s,W,aF,aG int32
var aH,X,aI,c,Y,t,l,Z,aa,n,ab,aJ,aK,ac int32
var aL,aM,aN,aO,i,aP,aQ,e,B,ad,ae,o,af,ag int64
f=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto l
}
aj=m.G0
b=aj-576
m.G0=b
u= *_i32(a,uint32(l0)+28)
if uint32(u-5)<=4294967292{goto m
}
v=l0+48
al=int32(*_u8(a,uint32(l0)+56))
if al==6{goto n
}
C=1
D=Fn11520(m,v,C)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if D!=0{d=D
goto g
}
p=v
q=C
r=4
f:L=p
N=q
O=r
P=9
o:Fn11503(m,P,N,0,O,L)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c:m.G0=b+576
return
l:base.Wasm_trap_unreachable()
for{}
b:aN= *_i64(a,uint32(b)+40)
if aN==int64(-9223372036854775807-1){goto p
}
aO= *_i64(a,uint32(b)+32)
if g|base.B2i32(aO!=int64(-9223372036854775807-1))==0{goto q
}
k=Fn4414(m,j,4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if k==0{goto c
}
i= *_i64(a,uint32(b)+40)
if 0<=i{goto r
}
s:az= *_i32(a,uint32(k)+20)
Q=az&7
if Q!=0{goto t
}
aC= *_i32(a,uint32(k))
if 4<uint32(aC-21){goto h
}
aD=int32(*_u8(a,uint32(d)+5))
if aD&2==0{goto h
}
z= *_i32(a,uint32(d)+16)
if z==0{goto u
}
R=d+20
S=z
A=R
v:aE=int32(*_i8(a,uint32(A)))
T=S-base.B2i32(aE< -64)
U=A+1
if uint32(U)<uint32(R+z){S=T
A=U
goto v
}
c=T
e=i
d:if e<0{goto w
}
Y=c
B=e
x:ad=4026531840
if uint64(ad)<=uint64(B){goto y
}
ae=B
z:t=Y
l=base.I32_wrap_i64(ae)
i:if g!=0{n= -1
goto e
}
o= *_i64(a,uint32(b)+32)
if 0<=o{goto A
}
Z=0
if uint32(t)<=uint32(l){n=Z
goto e
}
aa=t-l
if uint64(base.I64_extend_i32_u(aa))<=uint64(0-o){n=Z
goto e
}
n=aa+base.I32_wrap_i64(o)
e:ab=Fn4430(m,d,l,n,k)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l1))=ab
aK= *_i32(a,uint32(ab)+4)
if aK&64!=0{goto B
}
ac=262
C: *_i32(a,uint32(l1)+8)=ac
goto c
D:av= *_i32(a,uint32(y))
j=av
g=h
goto b
m:Fn11502(m,2,4)
a=m.M
ak=m.ExcPending
if ak==0{L=f
N=f
O=f
P=1
goto o
}
a:return
g:w=l0- -64
ao=int32(*_u8(a,uint32(l0)+72))
if ao==4{goto E
}
E=2
ap=Fn11526(m,w,b+40,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto j
}
p=w
q=E
r=f
goto f
n:am= *_i32(a,uint32(v))
d=am
goto g
j:if u==2{goto F
}
x=l0+80
F=int32(*_u8(a,uint32(l0)+88))
if F!=4{goto G
}
aM= *_i64(a,uint32(x))
*_i64(a,uint32(b)+32)=aM
h=0
k:if u!=4{j=f
g=h
goto b
}
y=l0+96
I=int32(*_u8(a,uint32(l0)+104))
if I==6{goto D
}
if I==1{j=f
g=h
goto b
}
J=4
K=Fn11520(m,y,J)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if K!=0{j=K
g=h
goto b
}
p=y
q=J
r=5
goto f
E:aL= *_i64(a,uint32(w))
*_i64(a,uint32(b)+40)=aL
goto j
F:j=f
g=1
goto b
H:H=3
ar=Fn11526(m,x,b+32,H)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{p=x
q=H
r=G
goto f
}
h=0
goto k
G:G=1
if F!=G{goto H
}
*_i64(a,uint32(b)+32)=0
h=1
goto k
p: *_i64(a,uint32(b)+8)=9223372036854775807
*_i64(a,uint32(b))= -9223372036854775807
Fn11511(m,2,9012386,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
q: *_i64(a,uint32(b)+24)=9223372036854775807
*_i64(a,uint32(b)+16)= -9223372036854775807
Fn11511(m,3,9012386,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto c
w:if uint64(base.I64_extend_i32_u(c))<=uint64(0-e){t=c
l=0
goto i
}
t=c
l=c+base.I32_wrap_i64(e)
goto i
r:aP= *_i64(a,uint32(b)+32)
if g|base.B2i32(0<=aP)!=0{Y=0
B=i
goto x
}
goto s
t:aA= *_i32(a,uint32(d)+16)
aB=base.I32_div_u_s(aA,Q)
c=aB
e=i
goto d
h: *_i32(a,uint32(b)+60)=d+20
V= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+56)=V
s=0
*_i32(a,uint32(b)+52)=s
if V==s{c=s
e=i
goto d
}
W=s
I:aF= *_i32(a,uint32(k)+32)
aG=m.T0[aF].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+60,b+56,b- -64,128,b+52)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
X=aG+W
aI= *_i32(a,uint32(b)+56)
if aI!=0{W=X
goto I
}
aQ= *_i64(a,uint32(b)+40)
c=X
e=aQ
goto d
u:c=0
e=i
goto d
y:ae=ad
goto z
A:af=4026531840
if uint64(af)<=uint64(o){goto J
}
ag=o
K:n=base.I32_wrap_i64(ag)
goto e
J:ag=af
goto K
B:ac=6
goto C
}
func Fn4534(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,u,g,o,b,c,f,k,r,F,G,s,v,w,x,t int32
var H,l,n,y,z,A,B,C,D,E,p,j,d,e,i,h int32
q= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1))
g=q+u
if u==0{goto j
}
o=l2+l3<<2
b=l2
c=q
k:f=c+1
k=int32(*_u8(a,uint32(c)))
switch k-14{case 0:goto l
case 1:goto m
default:case 13:goto n
}
l= *_i32(a,uint32(l4))
n=base.I32_extend8_s(k)
if n!=92{goto f
}
if l!=1{goto f
}
*_i32(a,uint32(b))=165
j=f
c:d=b+4
e=j
a:if uint32(g)<=uint32(e){i=d
h=e
goto b
}
if uint32(d)<uint32(o){b=d
c=e
goto k
}
i=d
h=e
b: *_i32(a,uint32(l0))=h
*_i32(a,uint32(l1))=g-h
return(i-l2)>>2
j:i=l2
h=q
goto b
g:d=b+8
e=c+2
goto a
h: *_i32(a,uint32(b))= -1
j=f
goto c
m: *_i32(a,uint32(l4))=0
d=b
e=f
goto a
l: *_i32(a,uint32(l4))=2
d=b
e=f
goto a
n:if g-f<=1{goto o
}
G=int32(*_u8(a,uint32(c)+1))
switch G-36{case 0:goto p
default:goto h
case 4:goto q
}
o: *_i32(a,uint32(b))= -1
r=b+4
if f==g{goto r
}
F=int32(*_u8(a,uint32(f)))
switch F-36{case 0,4:goto s
default:d=r
e=f
goto a
}
r:d=r
e=g
goto a
s:d=r
e=c+2
goto a
q:t=c+3
H=int32(*_u8(a,uint32(c)+2))
switch H-66{case 0,6:goto t
default:case 7:goto u
case 8:goto v
}
if o-b<5{goto w
}
*_i64(a,uint32(b))=176093659135
goto g
p:s=c+3
v=int32(*_u8(a,uint32(c)+2))
if v&253==64{goto x
}
if v==40{goto y
}
if o-b<5{goto z
}
*_i64(a,uint32(b))=158913789951
goto g
x: *_i32(a,uint32(l4))=3
d=b
e=s
goto a
y:if s==g{goto A
}
w=c+4
x=int32(*_u8(a,uint32(c)+3))
if x&253==64{goto B
}
if x==68{goto C
}
if o-b<9{goto D
}
*_i32(a,uint32(b)+8)=40
*_i64(a,uint32(b))=158913789951
d=b+12
e=s
goto a
A: *_i32(a,uint32(b))= -1
i=b+4
h=g
goto b
B: *_i32(a,uint32(l4))=3
d=b
e=w
goto a
C: *_i32(a,uint32(l4))=4
d=b
e=w
goto a
D:i=b
h=c
goto b
z:i=b
h=c
goto b
u: *_i32(a,uint32(l4))=2
d=b
e=t
goto a
v: *_i32(a,uint32(l4))=1
d=b
e=t
goto a
t: *_i32(a,uint32(l4))=0
d=b
e=t
goto a
w:i=b
h=c
goto b
f:if n!=126{goto E
}
if l==1{*_i32(a,uint32(b))=8254
j=f
goto c
}
E:y=(n-33)&255
if 62<uint32(y){goto F
}
if l==2{*_i32(a,uint32(b))=k+65344
j=f
goto c
}
F:if 93<uint32(y){goto i
}
if uint32(l)<3{goto i
}
if f==g{goto G
}
z=int32(*_u8(a,uint32(c)+1))
if 93<uint32((z-33)&255){p= -1
goto d
}
A=k*94+z
B=A-3135
C=A-3102
if l==3{goto H
}
if 7243<uint32(C){goto e
}
E=int32(*_u16(a,uint32(B<<1)+uint32(_consts[21])))
if E!=0{p=E
goto d
}
e:p= -1
d: *_i32(a,uint32(b))=p
j=c+2
goto c
i:if 0<=n{goto I
}
if 62<uint32((n+95)&255){goto h
}
*_i32(a,uint32(b))=k+65216
j=f
goto c
G: *_i32(a,uint32(b))= -1
i=b+4
h=g
goto b
H:if 7840<uint32(C){goto e
}
D=int32(*_u16(a,uint32(B<<1)+uint32(_consts[22])))
if D==0{goto e
}
p=D
goto d
I: *_i32(a,uint32(b))=k
j=f
goto c
}
func Fn5348(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,aR,aS,aT,g,O,P,aU,s,b,E,aV,aW,Q,R,aX int32
var i,S,aY,T,U,V,W,X,Y,Z,aZ,t,a0,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,aa,k,ba,ab,bb,bc,bd,ac,l,ad int32
var be,bf,ae,bg,af,bh,ag,ah,u,bi,ai,F,e,bj,aj,ak int32
var bk,al,am,bl,bm,bn,an,c,bo,n,ao,bp,bq,ap,br,aq int32
var bs,ar,as,v,bt,at,G,o,bu,bv,bw,h,bx,by,j,bz int32
var au,bA,H,I,av,aw,ax,w,ay,x,az,bB,aA,bC,bD,p int32
var aB,bE,bF,aC,bG,aD,bH,aE,aF,y,bI,aG,J,f,bJ,aH int32
var aI,bK,aJ,aK,bL,bM,bN,aL,d,bO,bP,z,aM,aN,aO,aP int32
var bQ,q,K,L,bR,bS,bT,aQ,bU,r,N,bV,bW,bX,bY,bZ int32
var b0,b1,b2,b3,b4,b5,b6,b7 int32
var A,b8,b9,B,ca,cb,C,cc,cd int64
D=0
aR=m.G0
aS=m.G4
if aR-aS<65536{goto y
}
aT=m.G0
g=aT-48
m.G0=g
O= *_i32(a,uint32(l0)+28)
if uint32(O-3)<=4294967293{goto z
}
s= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(s-8))
E=l0+48
aV=int32(*_u8(a,uint32(l0)+56))
if aV==6{goto A
}
Q=1
R=Fn11520(m,E,Q)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if R!=0{i=R
goto j
}
T=Q
U=E
V=4
B:W=V
X=9
Y=T
Z=U
C:Fn11503(m,X,Y,0,W,Z)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
b:m.G0=g+48
return
y:base.Wasm_trap_unreachable()
for{}
k:a0= *_i32(a,uint32(b)+60)
if a0==0{goto D
}
a5= *_i32(a,uint32(i)+16)
if a5==0{goto E
}
a7=int32(*(*uint16)(unsafe.Add(a,_consts[23])))
*_u16(a,uint32(b)+36)=uint16(a7)
a8= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+32)=a8
a9= *_i32(a,uint32(b)+88)
if a9!=0{goto F
}
G:ac=0
if t==ac{goto l
}
l= *_i32(a,uint32(t))
A=13
ad=0
be=int32(*_u8(a,uint32(l)+8))
if be&4!=0{goto H
}
af= *_i32(a,uint32(l)+16)
bh= *_i32(a,uint32(l)+12)
ag= *_i32(a,uint32(af+(bh|base.I32_wrap_i64(A))<<2))
if ag== -1{F=ad
goto e
}
ah=ag
I:u=ah+af
b9= *_i64(a,uint32(u)+16)
if b9!=A{goto m
}
bi= *_i32(a,uint32(u)+24)
if bi!=0{goto m
}
e=u
n:if e==0{goto l
}
bj=int32(*_u8(a,uint32(e)+8))
if bj!=7{goto J
}
n= *_i32(a,uint32(e))
B=0
ao=0
bp=int32(*_u8(a,uint32(n)+8))
if bp&4!=0{goto K
}
aq= *_i32(a,uint32(n)+16)
bs= *_i32(a,uint32(n)+12)
ar= *_i32(a,uint32(aq+(bs|base.I32_wrap_i64(B))<<2))
if ar== -1{G=ao
goto f
}
as=ar
L:v=as+aq
cb= *_i64(a,uint32(v)+16)
if cb!=B{goto o
}
bt= *_i32(a,uint32(v)+24)
if bt!=0{goto o
}
o=v
p:if o==0{goto M
}
bv=int32(*_u8(a,uint32(o)+8))
if bv==6{goto N
}
O:Fn13878(m,8548835,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
z:P=1
Fn11502(m,P,2)
a=m.M
aU=m.ExcPending
if aU==0{W=0
X=P
Y=D
Z=D
goto C
}
a:return
j:if O==1{goto P
}
S=l0- -64
aY=int32(*_u8(a,uint32(l0)+72))
if aY==7{t=S
goto k
}
T=2
U=S
V=6
goto B
A:aW= *_i32(a,uint32(E))
i=aW
goto j
P:t=0
goto k
D:a1= *_i32(a,uint32(l0)+16)
a2= *_i32(a,uint32(a1)+16)
a3= *_i32(a,uint32(a2)+4)
*_i32(a,uint32(g))=a3+20
Fn13876(m,0,9022203,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
E:Fn11516(m,1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
F:aa=0
*_i32(a,uint32(b)+88)=aa
k= *_i32(a,uint32(b)+92)
ba= *_i32(a,uint32(k))
ab=ba-1
*_i32(a,uint32(k))=ab
if ab==aa{goto Q
}
bc= *_i32(a,uint32(k)+4)
if bc&-1008!=0{goto q
}
Fn13207(m,k)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
q: *_i32(a,uint32(b)+92)=0
goto G
Q:Fn13596(m,k)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto q
R:if l1==0{goto b
}
r= *_i32(a,uint32(l1))
N=r-96
bV=int32(*_u8(a,uint32(i)+4))
if bV&64==0{goto S
}
T: *_i32(a,uint32(r-16))=i
*_i32(a,uint32(r-32))=b
bX=int32(*_u16(a,uint32(b)+38))
*_i32(a,uint32(r-60))=bX
*_i32(a,uint32(r-28))=s
bY= *_i32(a,uint32(s))
*_i32(a,uint32(s))=bY+1
bZ= *_i32(a,uint32(b))
b0= *_i32(a,uint32(bZ)+4)
b1=m.T0[b0].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,i,N,t)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1!=0{goto U
}
b5=Fn37990(m,b+32,9432357)
a=m.M
if b5!=0{goto V
}
r:Fn13803(m,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:Fn13876(m,ac,aQ,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto b
g:bR=Fn11547(m,l1,q)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{goto R
}
bT= *(*int32)(unsafe.Add(a,_consts[25]))
if bT!=0{goto b
}
aQ=8547974
goto s
t:aO= *_i32(a,uint32(aM))
aP= *_i32(a,uint32(aN))
if aP&255==0{goto W
}
bQ= *_i32(a,uint32(z)+228)
if bQ!=0{q=z
K=aP
L=aO
goto g
}
aQ=8536700
goto s
l:bP= *_i32(a,uint32(b)+64)
z=bP
aM=b+72
aN=b+80
goto t
e:e=F
goto n
H:b8=int64(*_u32(a,uint32(l)+20))
if uint64(A)<uint64(b8){goto X
}
Y:e=0
goto n
X:bf= *_i32(a,uint32(l)+16)
ae=bf+base.I32_wrap_i64(A)<<4
bg=int32(*_u8(a,uint32(ae)+8))
if bg!=0{F=ae
goto e
}
goto Y
Z:F=ad
goto e
m:ai= *_i32(a,uint32(u)+12)
if ai!= -1{ah=ai
goto I
}
goto Z
J:aj=int32(*_u8(a,uint32(e)+8))
if aj==10{goto aa
}
al=e
am=aj
ab:switch am&255-2{case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3:goto af
case 4:goto ag
case 5:goto ah
case 6:goto ai
case 7:goto aj
case 8,9,13,15:goto ak
case 10:goto al
case 11:goto am
case 12:goto an
case 14:goto ao
case 16:goto ap
case 17:goto aq
default:an=8793884
}
ar:c=an
c: *_i32(a,uint32(g)+32)=c
Fn13878(m,8751797,g+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
ap:an=8787396
goto ar
ad:c=8879606
goto c
ac:c=8905609
goto c
ak:base.Wasm_trap_unreachable()
for{}
aq:c=8524527
goto c
ao:c=9023364
goto c
an:c=9017202
goto c
ah:c=8423666
goto c
am:c=8952703
goto c
al:c=8952984
goto c
aj:c=8987399
goto c
ag:c=8850815
goto c
af:c=8524692
goto c
ae:c=8482294
goto c
ai:bl= *_i32(a,uint32(al))
bm= *_i32(a,uint32(bl)+16)
bn= *_i32(a,uint32(bm)+4)
c=bn+20
goto c
aa:ak= *_i32(a,uint32(e))
bk=int32(*_u8(a,uint32(ak)+16))
al=ak+8
am=bk
goto ab
f:o=G
goto p
K:ca=int64(*_u32(a,uint32(n)+20))
if uint64(B)<uint64(ca){goto as
}
at:o=0
goto p
as:bq= *_i32(a,uint32(n)+16)
ap=bq+base.I32_wrap_i64(B)<<4
br=int32(*_u8(a,uint32(ap)+8))
if br!=0{G=ap
goto f
}
goto at
au:G=ao
goto f
o:at= *_i32(a,uint32(v)+12)
if at!= -1{as=at
goto L
}
goto au
M:Fn13880(m,9517660,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
av:j= *(*int32)(unsafe.Add(a,_consts[26]))
if h==j{goto u
}
bz=int32(*_u8(a,uint32(j)+16))
if bz&1!=0{goto aw
}
ax=h
ax:w= *_i32(a,uint32(ax)+8)
ay=base.B2i32(w==j)
if w==j{x=ay
goto h
}
if w!=0{ax=w
goto ax
}
x=ay
h:az=x
ay:if az!=0{goto u
}
Fn13878(m,8491460,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
N:bw= *_i32(a,uint32(o))
h=Fn12028(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if h!=0{goto av
}
goto O
u:aA= *_i32(a,uint32(h)+228)
if aA==0{goto v
}
bC=int32(*_u8(a,uint32(aA)+4))
if bC&6!=0{goto v
}
Fn13878(m,8639162,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
aw:au= *_i32(a,uint32(h)+312)
if au==0{goto az
}
bA= *_i32(a,uint32(h)+328)
H=bA
I=au-1
aA:av= *_i32(a,uint32(H))
aw=base.B2i32(av==j)
if av==j{x=aw
goto h
}
if I!=0{H=H+4
I=I-1
goto aA
}
x=aw
goto h
az:az=0
goto ay
v:p= *_i32(a,uint32(e))
C=1
aB=0
bE=int32(*_u8(a,uint32(p)+8))
if bE&4!=0{goto aB
}
aD= *_i32(a,uint32(p)+16)
bH= *_i32(a,uint32(p)+12)
aE= *_i32(a,uint32(aD+(bH|base.I32_wrap_i64(C))<<2))
if aE== -1{J=aB
goto i
}
aF=aE
aC:y=aF+aD
cd= *_i64(a,uint32(y)+16)
if cd!=C{goto w
}
bI= *_i32(a,uint32(y)+24)
if bI!=0{goto w
}
f=y
x:if f==0{goto aD
}
bJ=int32(*_u8(a,uint32(f)+8))
if bJ==7{z=h
aM=f
aN=f+8
goto t
}
aH=int32(*_u8(a,uint32(f)+8))
if aH==10{goto aE
}
aJ=f
aK=aH
aF:switch aK&255-2{case 0:goto aG
case 1:goto aH
case 2:goto aI
case 3:goto aJ
case 4:goto aK
case 5:goto aL
case 6:goto aM
case 7:goto aN
case 8,9,13,15:goto aO
case 10:goto aP
case 11:goto aQ
case 12:goto aR
case 14:goto aS
case 16:goto aT
case 17:goto aU
default:aL=8793884
}
aV:d=aL
d: *_i32(a,uint32(g)+16)=d
Fn13878(m,8751537,g+16)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto b
i:f=J
goto x
aB:cc=int64(*_u32(a,uint32(p)+20))
if uint64(C)<uint64(cc){goto aW
}
aX:f=0
goto x
aW:bF= *_i32(a,uint32(p)+16)
aC=bF+base.I32_wrap_i64(C)<<4
bG=int32(*_u8(a,uint32(aC)+8))
if bG!=0{J=aC
goto i
}
goto aX
aY:J=aB
goto i
w:aG= *_i32(a,uint32(y)+12)
if aG!= -1{aF=aG
goto aC
}
goto aY
aD:q=h
K=0
L=D
goto g
aT:aL=8787396
goto aV
aH:d=8879606
goto d
aG:d=8905609
goto d
aO:base.Wasm_trap_unreachable()
for{}
aU:d=8524527
goto d
aS:d=9023364
goto d
aR:d=9017202
goto d
aL:d=8423666
goto d
aQ:d=8952703
goto d
aP:d=8952984
goto d
aN:d=8987399
goto d
aK:d=8850815
goto d
aJ:d=8524692
goto d
aI:d=8482294
goto d
aM:bL= *_i32(a,uint32(aJ))
bM= *_i32(a,uint32(bL)+16)
bN= *_i32(a,uint32(bM)+4)
d=bN+20
goto d
aE:aI= *_i32(a,uint32(f))
bK=int32(*_u8(a,uint32(aI)+16))
aJ=aI+8
aK=bK
goto aF
W:q=z
K=0
L=aO
goto g
S:bW= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bW+1
goto T
U:if K&255==7{goto aZ
}
Fn5349(m,N,l1,q,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
aZ:Fn5349(m,N,l1,q,L)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
V:Fn5343(m,b,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto r
goto r
}
func Fn5690(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,b,z,X,g,Y,h,d,Z,aa,i,ab,A,ac,q,r int32
var B,C,D,j,E,k,F,ad,s,ae,af,ag,l,ah,G,ai int32
var aj,H,n,ak,al,am,o,t,an,ao,u,ap,aq,ar,I,as int32
var at,au,av,aw,c,J,ax,ay,az,K,aA,aB,aC,L,N,v int32
var aD,aE,aF,O,aG,aH,aI,aJ,e,aK,aL,P,aM,Q,w,aN int32
var aO,x,f,aP,aQ,R,aR,S,aS,aT,aU,aV,aW,y,aX,aY int32
var aZ,T,a0,U int32
var a1,a2,p,V int64
_=aV
W=m.G0
b=W-16
m.G0=b
*_i64(a,uint32(b)+8)=512
*_i32(a,uint32(b)+4)=0
z= *_i32(a,uint32(l0)+28)
if uint32(z-5)<=4294967293{goto k
}
h=l0+48
d= *(*int32)(unsafe.Add(a,_consts[27]))
Z=int32(*_u8(a,uint32(l0)+56))
if Z==8{goto l
}
s=d
m:if s==0{goto n
}
af= *_i32(a,uint32(s)+4)
Fn11503(m,3,1,af+20,0,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:m.G0=b+16
return
k:Fn11502(m,3,4)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
Y=m.ExcPending
if Y==0{goto b
}
a:return
c:l=l0- -64
ah=int32(*_u8(a,uint32(l0)+72))
if ah!=6{goto o
}
H= *_i32(a,uint32(l))
if H!=0{n=H
goto g
}
o=0
p:t=l0+80
an=int32(*_u8(a,uint32(l0)+88))
if an!=7{goto q
}
if z==3{goto d
}
u=l0+96
ap=int32(*_u8(a,uint32(l0)+104))
if ap==4{goto r
}
aq=Fn11526(m,u,b+8,4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto d
}
I=0
Fn11503(m,9,4,I,I,u)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
l:if d==0{goto c
}
aa= *_i32(a,uint32(h))
i= *_i32(a,uint32(aa)+16)
if i==d{goto c
}
ab=int32(*_u8(a,uint32(d)+16))
if ab&1!=0{goto s
}
D=i
t:j= *_i32(a,uint32(D)+8)
E=base.B2i32(j==d)
if j==d{k=E
goto e
}
if j!=0{D=j
goto t
}
k=E
e:F=k
u:if F!=0{goto c
}
ad= *(*int32)(unsafe.Add(a,_consts[27]))
s=ad
goto m
s:A= *_i32(a,uint32(i)+312)
if A==0{goto v
}
ac= *_i32(a,uint32(i)+328)
q=ac
r=A-1
w:B= *_i32(a,uint32(q))
C=base.B2i32(B==d)
if B==d{k=C
goto e
}
if r!=0{q=q+4
r=r-1
goto w
}
k=C
goto e
v:F=0
goto u
n:Fn11503(m,9,1,0,18,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
g:ak= *_i32(a,uint32(n)+16)
al=Fn37997(m,n+20)
a=m.M
if ak==al{o=n
goto p
}
Fn11503(m,9,2,0,16,l)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
o:G=Fn11520(m,l,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if G!=0{n=G
goto g
}
Fn11503(m,9,2,0,16,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
q:Fn11503(m,9,3,0,6,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
d:at= *_i32(a,uint32(o)+16)
if at==0{goto x
}
a2= *_i64(a,uint32(b)+8)
if a2&-7951!=0{goto y
}
aw= *_i32(a,uint32(h))
c= *_i32(a,uint32(aw-16))
if c==0{goto z
}
ay=Fn5686(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto A
}
B:p= *_i64(a,uint32(b)+8)
if p&512!=0{goto C
}
aY=Fn5687(m,c,o,t,p,b+4)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY== -1{goto D
}
if p&2048!=0{goto E
}
*_i32(a,uint32(l1)+8)=3
goto b
r:a1= *_i64(a,uint32(u))
*_i64(a,uint32(b)+8)=a1
goto d
x:Fn11516(m,2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
y:Fn11511(m,4,9279586,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
z:J=0
Fn13876(m,J,9048978,J)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
A:K=0
Fn10898(m,K,8,8723608,K)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto B
C:V=p& -513
*_i64(a,uint32(b)+8)=V
aB=Fn5687(m,c,o,t,V|2048,b+4)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB== -1{goto F
}
L= *_i32(a,uint32(b)+4)
N=L+20
v=Fn36649(m,c,N)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if aE&2==0{e=v
goto h
}
if c==0{goto G
}
aF= *_i32(a,uint32(c)+256)
O=aF
H:if O==0{e=v
goto h
}
Fn36628(m,v)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn36614(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn36649(m,c,N)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
e=aI
h:Fn11415(m,L)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if e!=0{goto I
}
if c==0{goto J
}
aM= *_i32(a,uint32(c)+256)
Q=aM
K:w=Q
L:if 7<uint32(w){goto i
}
if int32(1)<<(uint(w)%32)&225==0{goto i
}
if c==0{goto M
}
aN= *_i32(a,uint32(c)+892)
if aN==0{goto N
}
aO= *_i32(a,uint32(c)+884)
x=aO
j:f=Fn5583(m,x)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b))=f+20
Fn10898(m,0,2,8628983,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
R= *_i32(a,uint32(f)+4)
if R&64!=0{goto f
}
aR= *_i32(a,uint32(f))
S=aR-1
*_i32(a,uint32(f))=S
if S!=0{goto f
}
if R&128!=0{goto O
}
Fn11415(m,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
f:Fn36628(m,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
F: *_i32(a,uint32(l1)+8)=2
goto b
G:O=1
goto H
i:if e!=0{goto P
}
Fn36628(m,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
I:if e==0{goto Q
}
aL= *_i32(a,uint32(e)+28)
P=aL
R:w=P
goto L
Q:P=7
goto R
J:Q=1
goto K
M:x=9775526
goto j
N:x=9722635
goto j
O:Fn38023(m,f)
a=m.M
goto f
P:aU= *(*int32)(unsafe.Add(a,_consts[29]))
aV=Fn11547(m,l1,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
y= *_i32(a,uint32(l1))
*_i32(a,uint32(y-8))=0
*_i32(a,uint32(y-12))=e
*_i32(a,uint32(y-16))=c
goto b
D: *_i32(a,uint32(l1)+8)=2
goto b
E:T= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1))=T
a0= *_i32(a,uint32(T)+4)
if a0&64!=0{goto S
}
U=262
T: *_i32(a,uint32(l1)+8)=U
goto b
S:U=6
goto T
}
func Fn5803(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,b,H,I,J,l,K,L,n,N,O,P,Q,g,o,R int32
var S,T,U,V,p,c,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var q,ag,ah,ai,r,s,t,aj,ak,al,am,an,ao,ap,u,aq int32
var v,d,ar,as,k,w,x,at,au,av,h,aw,ax,y,ay,az int32
var aA,z,aB,i,aC,aD,A,aE,aF,aG,B,aH,aI,aJ,C,D int32
var aK,aL,e,f,aM,E,j,aN,aO,F,aP,aQ,aR int32
_,_,_,_,_,_=P,U,Z,aj,an,au
G=m.G0
b=G-128
m.G0=b
H= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+84)=b+116
*_i32(a,uint32(b)+80)=b+124
I=Fn11538(m,H,8696614,b+80)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto b
}
l= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(l)+20)
L= *_i32(a,uint32(K))
n=l-L
N= *_i32(a,uint32(n))
if N!=0{goto g
}
g= *_i32(a,uint32(b)+124)
o= *_i32(a,uint32(b)+116)
if 7<=uint32(o){goto h
}
i: *_i32(a,uint32(b))=g
T= *(*int32)(unsafe.Add(a,_consts[31]))
U=Fn11991(m,T,0,9523846,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+128
return
a:return
g:O= *(*int32)(unsafe.Add(a,_consts[30]))
P=Fn11991(m,O,0,8992082,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
j:p=0
*_i32(a,uint32(b)+92)=p
c=Fn5851(m,g,o,b+92,2,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c==0{goto k
}
ab= *_i32(a,uint32(c)+16)
ac=Fn5825(m,c+20,ab,0,8,b+112,b+120)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto l
}
ap= *_i32(a,uint32(b)+112)
u= *_i32(a,uint32(b)+92)
aq= *_i32(a,uint32(u)+16)
v=1
d=Fn5894(m,ap,u+20,aq,v,b+120,v)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if d==0{goto m
}
i= *_i32(a,uint32(b)+92)
aC=int32(*_u8(a,uint32(i)+4))
if aC&64!=0{goto c
}
aD= *_i32(a,uint32(i))
A=aD-1
*_i32(a,uint32(i))=A
if A!=0{goto c
}
Fn11415(m,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c:aF=int32(*_u8(a,uint32(c)+4))
if aF&64!=0{goto d
}
aG= *_i32(a,uint32(c))
B=aG-1
*_i32(a,uint32(c))=B
if B!=0{goto d
}
Fn11415(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d: *_i32(a,uint32(n))=d
aI=int32(*_u16(a,uint32(d)+122))
if aI&288==0{goto n
}
o:aL= *_i32(a,uint32(b)+124)
e= *_i32(a,uint32(b)+116)
f=Fn11462(m,(e+28)&-8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
E=f+20
if e!=0{goto p
}
q:j=0
*_u8(a,uint32(e+E))=uint8(j)
*_i32(a,uint32(b)+104)=262
*_i32(a,uint32(b)+96)=f
aN= *(*int32)(unsafe.Add(a,_consts[32]))
aO= *_i32(a,uint32(aN)+228)
F= *_i32(a,uint32(l0)+16)
aP= *_i32(a,uint32(F)+16)
Fn12023(m,aO,F,aP,j,1,b+96,j,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn13803(m,b+96)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
h:R= *_i32(a,uint32(g))
S= *_i32(a,uint32(g+3))
if R^1918986352|(S^791624306)==0{goto j
}
goto i
k:X= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+16)=X
Y= *(*int32)(unsafe.Add(a,_consts[31]))
Z=Fn11991(m,Y,0,9523846,b+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
l:ae=int32(*_u8(a,uint32(c)+4))
if ae&64!=0{goto e
}
af= *_i32(a,uint32(c))
q=af-1
*_i32(a,uint32(c))=q
if q!=0{goto e
}
Fn11415(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e:ah= *_i32(a,uint32(b)+92)
Fn11415(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[31]))
s= *_i32(a,uint32(b)+124)
t= *_i32(a,uint32(b)+120)
if t!=0{goto r
}
*_i32(a,uint32(b)+32)=s
an=Fn11991(m,r,0,9569350,b+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
r: *_i32(a,uint32(b)+52)=t
*_i32(a,uint32(b)+48)=s
aj=Fn11991(m,r,0,8632699,b+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b)+120)
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
m:as= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+64)=as
*_i32(a,uint32(b)+68)=c
k= *_i32(a,uint32(b)+120)
if k!=0{goto s
}
w=9844351
t: *_i32(a,uint32(b)+72)=w
if k!=0{goto u
}
x=9844351
v: *_i32(a,uint32(b)+76)=x
at= *(*int32)(unsafe.Add(a,_consts[31]))
au=Fn11991(m,at,0,8606357,b- -64)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h= *_i32(a,uint32(b)+92)
aw=int32(*_u8(a,uint32(h)+4))
if aw&64!=0{goto f
}
ax= *_i32(a,uint32(h))
y=ax-1
*_i32(a,uint32(h))=y
if y!=0{goto f
}
Fn11415(m,h)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f:az=int32(*_u8(a,uint32(c)+4))
if az&64!=0{goto b
}
aA= *_i32(a,uint32(c))
z=aA-1
*_i32(a,uint32(c))=z
if z!=0{goto b
}
Fn11415(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
s:w=9716809
goto t
u:x=k
goto v
n:aJ= *_i32(a,uint32(d)+96)
C=1
*_i32(a,uint32(d)+96)=aJ+C
D= *_i32(a,uint32(b)+112)
aK= *_i32(a,uint32(D)+216)
*_i32(a,uint32(D)+216)=aK+C
goto o
p:base.MemoryCopy(m,E,aL,e)
goto q
}
func Fn6254(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,Z,d,aa,ab,c,ac,ad,ae,af,ag,ah,ai,b,aj,A int32
var ak,o,al,B,am,an,p,ao,C,ap,aq,q,ar,D,as,at int32
var r,s,E,F,G,H,au,I,av,aw,ax,ay,az,aA,aB,t int32
var e,i,aC,J,aD,K,aE,aF,aG,u,L,aH,aI,aJ,aK,N int32
var aL,aM,aN,j,aO,O,P,v,f,w,h,Q,x,R,S,k int32
var l,T,U,aP,aQ,aR,y,aS,aT,g,aU,aV,V,aW,z,aX int32
var W,aY int32
var aZ,a0,X,a1,Y,a2,a3,a4,a5,a6 int64
_,_=ad,aM
n=0
Z=m.G0
d=Z-16
m.G0=d
*_i32(a,uint32(d)+8)=n
aa=int32(*_u8(a,uint32(l0)+24))
if aa==8{goto j
}
k:ac= *(*int32)(unsafe.Add(a,_consts[33]))
ad=Fn11970(m,ac,8421528,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
l: *_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
m:ai=m.G0
b=ai-48
m.G0=b
*_i32(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=0
aj= *_i32(a,uint32(l0)+28)
if aj!=3{goto n
}
o=l0+48
al=int32(*_u8(a,uint32(l0)+56))
if al==4{goto o
}
B=1
am=Fn11526(m,o,b+40,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{r=o
s=B
goto d
}
p:p=l0- -64
ao=int32(*_u8(a,uint32(l0)+72))
if ao==4{goto q
}
C=2
ap=Fn11526(m,p,b+32,C)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{r=p
s=C
goto d
}
r:q=l0+80
ar=int32(*_u8(a,uint32(l0)+88))
if ar==4{goto s
}
D=3
as=Fn11526(m,q,b+24,D)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto t
}
r=q
s=D
d:E=r
F=s
G=9
u:H=0
Fn11503(m,G,F,H,H,E)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
t= -1
e:m.G0=b+48
if t== -1{goto v
}
e= *_i32(a,uint32(d)+4)
i= *_i32(a,uint32(d))
aC=int32(*_u8(a,uint32(c)+148))
if aC&2!=0{goto w
}
aH=Fn6489(m,c,i,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if 0<=aH{goto f
}
Fn11415(m,i)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
x:af=Fn6590(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if 0<=af{goto m
}
Fn6055(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto l
j:ab= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(ab-8))
if c!=0{goto x
}
goto k
a:return
g:a2= *_i64(a,uint32(b)+40)
if a2<0{goto h
}
a3= *_i64(a,uint32(b)+32)
if a3<0{goto h
}
if 0<=Y{goto y
}
h:I=0
Fn10898(m,I,2,8876873,I)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
t= -1
goto e
t:a1= *_i64(a,uint32(b)+24)
Y=a1
goto g
n:A=3
Fn11502(m,A,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
E=n
F=n
G=1
goto u
o:aZ= *_i64(a,uint32(o))
*_i64(a,uint32(b)+40)=aZ
goto p
q:a0= *_i64(a,uint32(p))
*_i64(a,uint32(b)+32)=a0
goto r
s:X= *_i64(a,uint32(q))
*_i64(a,uint32(b)+24)=X
Y=X
goto g
y:Fn6483(m,b+8,3,9285051,7)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
a4= *_i64(a,uint32(b)+40)
Fn6521(m,b+8,a4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
a5= *_i64(a,uint32(b)+32)
Fn6521(m,b+8,a5)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
a6= *_i64(a,uint32(b)+24)
Fn6521(m,b+8,a6)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d))=aA
aB= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d+4))=aB
t=0
goto e
v: *_i32(a,uint32(l1)+8)=2
goto b
f:Fn11415(m,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
N=int32(*_u16(a,uint32(c)+148))
if N==0{goto z
}
if N&2!=0{goto i
}
j=Fn6501(m,c,d+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if j!=0{goto A
}
B: *_i32(a,uint32(l1)+8)=2
goto b
w:J= *_i32(a,uint32(c)+164)
if J!=0{goto C
}
D:Fn13748(m,c+164,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(c)+164)
aG= *_i32(a,uint32(c)+168)
u=aG
L=aF
E:if e!=0{goto F
}
G: *_i32(a,uint32(c)+168)=e+u
goto f
C:aD= *_i32(a,uint32(c)+172)
K= *_i32(a,uint32(c)+168)
if uint32(e)<uint32(aD-K){u=K
L=J
goto E
}
goto D
F:base.MemoryCopy(m,u+L,i,e)
goto G
z:aL= *_i32(a,uint32(d)+8)
aM=Fn6508(m,l0,l1,c,0,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
i:aR= *_i32(a,uint32(d)+8)
y=Fn6595(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(y)+8)=aR
*_i32(a,uint32(y))=4582
aT=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(y)+4)=uint8(aT)
g= *_i32(a,uint32(l0)+16)
aU=int32(*_u8(a,uint32(l0)+24))
if aU!=10{goto H
}
z= *_i32(a,uint32(g)+8)
aX= *_i32(a,uint32(g)+12)
W= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l1)+8)=W
*_i32(a,uint32(l1)+4)=aX
*_i32(a,uint32(l1))=z
if W&65280==0{goto b
}
aY= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aY+1
goto b
A:O=9314852
P=int32(*_u8(a,uint32(j)))
if P==0{goto I
}
v=j+1
f=O
w=6
h=P
J:Q=int32(*_u8(a,uint32(f)))
if h!=Q{k=f
l=h
goto c
}
if Q==0{k=f
l=h
goto c
}
if w==0{k=f
l=h
goto c
}
x=1
R=f+x
S=int32(*_u8(a,uint32(v)))
if S!=0{v=v+x
f=R
w=w-x
h=S
goto J
}
k=R
l=0
c:T=k
U=l
K:aP=int32(*_u8(a,uint32(T)))
Fn11415(m,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if U-aP==0{goto i
}
goto B
I:T=O
U=0
goto K
H:aV= *_i32(a,uint32(l0)+20)
V= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=V
*_i32(a,uint32(l1)+4)=aV
*_i32(a,uint32(l1))=g
if V&65280==0{goto b
}
aW= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aW+1
goto b
}
func Fn6483(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var an,b,E,ao,F,ap,aq,ar,i,G,H,as,I,at,j,au int32
var k,av,aw,J,l,ax,n,c,K,ay,L,az,aA,aB,o,N int32
var p,O,aC,aD,aE,aF,P,q,aG,r,Q,aH,aI,aJ,aK,R int32
var s,aL,S,aM,t,aN,u,aO,aP,T,v,aQ,w,d,U,aR int32
var V,aS,aT,aU,x,W,y,X,aV,aW,aX,aY,Y,z,aZ,A int32
var Z,a0,a1,a2,a3,aa,B,C,ab,a4,a5,a6,a7,ac,D,a8 int32
var ad,e,ae,af,f,ag,ah,ai,g,aj,ak,h,al,am int64
an=m.G0
b=an-32
m.G0=b
E= *_i32(a,uint32(l0))
if E!=0{goto c
}
d:Fn13748(m,l0,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(l0)+4)
i=ar
G=aq
e:H=1
*_i32(a,uint32(l0)+4)=i+H
as=42
*_u8(a,uint32(i+G))=uint8(as)
ad=base.I64_extend_i32_s(l1+H)
I=b+31
if l1<= -2{goto f
}
aw=0
*_u8(a,uint32(b)+31)=uint8(aw)
J=I
f=ad
g:l=J-1
ag=10
ah=base.I64_div_u_s(f,ag)
ax=base.I32_wrap_i64(f-ah*ag)|48
*_u8(a,uint32(l))=uint8(ax)
if 9<uint64(f){J=l
f=ah
goto g
}
n=l
h:c=I-n
K= *_i32(a,uint32(l0))
if K!=0{goto i
}
j:Fn13748(m,l0,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(l0)+4)
o=aB
N=aA
k:if c!=0{goto l
}
m:p=c+o
*_i32(a,uint32(l0)+4)=p
O= *_i32(a,uint32(l0))
if O!=0{goto n
}
o:Fn13748(m,l0,2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(l0)+4)
P=aE
q=aF
p:aG=2573
*_u16(a,uint32(P+q))=uint16(aG)
r=q+2
*_i32(a,uint32(l0)+4)=r
Q= *_i32(a,uint32(l0))
if Q!=0{goto q
}
r:Fn13748(m,l0,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(l0)+4)
R=aJ
s=aK
s: *_i32(a,uint32(l0)+4)=s+1
aL=36
*_u8(a,uint32(R+s))=uint8(aL)
S=b+31
ai=base.I64_extend_i32_s(l3)
if l3<0{goto t
}
aP=0
*_u8(a,uint32(b)+31)=uint8(aP)
T=S
h=ai
u:v=T-1
al=10
am=base.I64_div_u_s(h,al)
aQ=base.I32_wrap_i64(h-am*al)|48
*_u8(a,uint32(v))=uint8(aQ)
if 9<uint64(h){T=v
h=am
goto u
}
w=v
v:d=S-w
U= *_i32(a,uint32(l0))
if U!=0{goto w
}
x:Fn13748(m,l0,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0))
aU= *_i32(a,uint32(l0)+4)
x=aU
W=aT
y:if d!=0{goto z
}
A:y=d+x
*_i32(a,uint32(l0)+4)=y
X= *_i32(a,uint32(l0))
if X!=0{goto B
}
C:Fn13748(m,l0,2)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l0))
aY= *_i32(a,uint32(l0)+4)
Y=aX
z=aY
D:aZ=2573
*_u16(a,uint32(Y+z))=uint16(aZ)
A=z+2
*_i32(a,uint32(l0)+4)=A
Z= *_i32(a,uint32(l0))
if Z!=0{goto E
}
F:Fn13748(m,l0,l3)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(l0)+4)
aa=a2
B=a3
G:if l3!=0{goto H
}
I:C=l3+B
*_i32(a,uint32(l0)+4)=C
ab= *_i32(a,uint32(l0))
if ab!=0{goto J
}
b:Fn13748(m,l0,2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(l0)+4)
ac=a6
D=a7
K:a8=2573
*_u16(a,uint32(ac+D))=uint16(a8)
*_i32(a,uint32(l0)+4)=D+2
m.G0=b+32
return
c:ao= *_i32(a,uint32(l0)+8)
F= *_i32(a,uint32(l0)+4)
if 1<uint32(ao-F){i=F
G=E
goto e
}
goto d
a:return
f:at=0
*_u8(a,uint32(b)+31)=uint8(at)
j=b+30
e=0-ad
L:ae=10
af=base.I64_div_u_s(e,ae)
au=base.I32_wrap_i64(e-af*ae)|48
*_u8(a,uint32(j))=uint8(au)
k=j-1
if 9<uint64(e){j=k
e=af
goto L
}
av=45
*_u8(a,uint32(k))=uint8(av)
n=k
goto h
i:ay= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(ay-L){o=L
N=K
goto k
}
goto j
l:base.MemoryCopy(m,o+N,n,c)
goto m
n:aC= *_i32(a,uint32(l0)+8)
if 2<uint32(aC-p){P=O
q=p
goto p
}
goto o
q:aH= *_i32(a,uint32(l0)+8)
if 1<uint32(aH-r){R=Q
s=r
goto s
}
goto r
t:aM=0
*_u8(a,uint32(b)+31)=uint8(aM)
t=b+30
g=0-ai
M:aj=10
ak=base.I64_div_u_s(g,aj)
aN=base.I32_wrap_i64(g-ak*aj)|48
*_u8(a,uint32(t))=uint8(aN)
u=t-1
if 9<uint64(g){t=u
g=ak
goto M
}
aO=45
*_u8(a,uint32(u))=uint8(aO)
w=u
goto v
w:aR= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l0)+4)
if uint32(d)<uint32(aR-V){x=V
W=U
goto y
}
goto x
z:base.MemoryCopy(m,x+W,w,d)
goto A
B:aV= *_i32(a,uint32(l0)+8)
if 2<uint32(aV-y){Y=X
z=y
goto D
}
goto C
E:a0= *_i32(a,uint32(l0)+8)
if uint32(l3)<uint32(a0-A){aa=Z
B=A
goto G
}
goto F
H:base.MemoryCopy(m,aa+B,l2,l3)
goto I
J:a4= *_i32(a,uint32(l0)+8)
if 2<uint32(a4-C){ac=ab
D=C
goto K
}
goto b
goto b
}
func Fn7001(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,c,C,D,l,b,E,h,n,F,o,G,d,e,H,p int32
var I,J,f,g,K,q,L,N,O,P,i,Q,R,S,T,U int32
var V,W,j,k,X,r,Y,Z,aa,ab,s,ac,ad,ae,af,t int32
var ag,ah,ai,u,v,aj,w,ak,al,am int32
var an,ao,x,ap,aq,y,z,ar,as,at,A,au int64
B=m.G0
c=B-16
m.G0=c
C= *_i32(a,uint32(l1)+uint32(_consts[34]))
D= *_i32(a,uint32(l1)+uint32(_consts[35]))
if l2!=0{goto f
}
l=0
g:an= *_i64(a,uint32(l1)+uint32(_consts[36]))
b=Fn6954(m,C,D,l,an)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
h= *_i32(a,uint32(l1))
n=int32(*_u16(a,uint32(h)+148))
if b==0{goto h
}
o= *_i32(a,uint32(b))
if n&65535!=1{goto i
}
switch o-36{case 0:goto j
default:case 6:goto k
case 7:goto l
case 9:goto m
case 22:goto n
}
Fn11567(m,l1+81960,0)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
a:Fn6952(m,b,1)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
c:m.G0=c+16
return
f:l=l1+82006
goto g
b:return
h:if n&65535!=1{goto o
}
Fn11567(m,l1+81960,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto c
o: *_i32(a,uint32(l0)+8)=2
goto c
i:switch o-36{case 0:goto p
default:case 6:goto q
case 7:goto r
case 9:goto s
case 22:goto t
}
*_i32(a,uint32(l0)+8)=2
goto a
q:ap= *_i64(a,uint32(b)+24)
if 0<=ap{goto d
}
N=int32(*_u8(a,uint32(h)+186))
if N!=1{goto d
}
*_i32(a,uint32(l0)+8)=1
goto a
p:x= *_i64(a,uint32(b)+8)
if x<0{goto u
}
J= *_i32(a,uint32(b)+16)
f=base.I32_wrap_i64(x)
g=Fn11462(m,(f+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
q=g+20
if f!=0{goto v
}
w: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=g
L=0
*_u8(a,uint32(f+q))=uint8(L)
goto a
r:if l2!=0{goto x
}
*_i32(a,uint32(l0)+8)=3
goto a
s: *_i32(a,uint32(l0)+8)=2
goto a
t:ao=int64(*_u32(a,uint32(b)+4))
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=ao
goto a
x:G= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(b)+8)
e=Fn11462(m,(d+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto y
}
z: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=e
I=0
*_u8(a,uint32(d+p))=uint8(I)
goto a
y:base.MemoryCopy(m,p,G,d)
goto z
u: *_i32(a,uint32(l0)+8)=1
goto a
v:base.MemoryCopy(m,q,J,f)
goto w
d:O=Fn13254(m)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=O
aq= *_i64(a,uint32(b)+24)
if 0<aq{goto A
}
B:W= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+8)=W
as= *_i64(a,uint32(c))
*_i64(a,uint32(l0))=as
goto a
C:j= *_i32(a,uint32(c))
k= *_i32(a,uint32(j)+8)
X= *_i32(a,uint32(j)+12)
r= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l0)+8)=r
*_i32(a,uint32(l0)+4)=X
*_i32(a,uint32(l0))=k
if r&65280!=0{goto D
}
E:Fn13803(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
goto a
A:i=0
y=0
F:Q= *_i32(a,uint32(b)+32)
R= *_i32(a,uint32(Q+i))
S= *_i32(a,uint32(l1))
T=int32(*_u8(a,uint32(S)+186))
Fn7002(m,R,T,c)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
z=y+1
ar= *_i64(a,uint32(b)+24)
if z<ar{i=i+4
y=z
goto F
}
V=int32(*_u8(a,uint32(c)+8))
if V==10{goto C
}
goto B
D:Y= *_i32(a,uint32(k))
*_i32(a,uint32(k))=Y+1
goto E
k:u=int32(*_u8(a,uint32(h)+186))
au= *_i64(a,uint32(b)+24)
if 0<=au{w=u
goto e
}
v=0
if u==v{w=v
goto e
}
Fn11566(m,l1+81960)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
goto a
j:t=l1+81960
A= *_i64(a,uint32(b)+8)
if A<0{goto G
}
ah= *_i32(a,uint32(b)+16)
Fn11572(m,t,ah,base.I32_wrap_i64(A))
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto a
l:s=l1+81960
if l2!=0{goto H
}
Fn11567(m,s,1)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
m:Fn11567(m,l1+81960,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto a
n:at=int64(*_u32(a,uint32(b)+4))
Fn11565(m,l1+81960,at)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto a
H:ac= *_i32(a,uint32(b)+16)
ad= *_i32(a,uint32(b)+8)
Fn11572(m,s,ac,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
G:Fn11566(m,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto a
e:Fn7002(m,b,w,l1+81960)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
goto a
}
func Fn7073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var r,d,b,aj,ak,al,am,B,C,an,ao,ap,aq,c,ar,as int32
var D,e,at,E,au,k,F,av,l,aw,s,t,ax,u,v,w int32
var G,H,I,x,J,y,ay,az,aA,K,f,aB,aC,aD,L,N int32
var n,aE,aF,O,aG,aH,aI,P,Q,R,aJ,S,aK,T,U,V int32
var g,aL,i,aM,aN,aO,j,aP,aQ,W,aR,z,A,X,Y,Z int32
var o,aa,p,ab,aS,aT,aU,ac,h,aV,aW,aX,ad,ae,q,aY int32
var aZ,af,a0,a1,a2,ag,a3,ah int32
var ai int64
_,_,_,_=az,aH,aT,a1
r=0
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+44)=r
*_i64(a,uint32(b)+32)=0
aj= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=d+ -20
*_i32(a,uint32(b)+20)=d+ -32
ak=Fn11538(m,aj,8805251,d+-48)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak== -1{goto b
}
ai= *_i64(a,uint32(b)+32)
if ai&-3!=0{goto l
}
if ai==0{c=r
goto f
}
B= *_i32(a,uint32(b)+44)
if B==0{c=r
goto f
}
C=Fn12028(m,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if C==0{goto m
}
*_i32(a,uint32(b)+44)=0
c=C
f:if l2==0{goto n
}
ar=Fn13254(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ar
D= *_i32(a,uint32(b)+44)
if D!=0{goto o
}
T= *_i32(a,uint32(l2)+20)
if T==0{goto b
}
U= *_i32(a,uint32(l2)+16)
V=U+T<<4
g=U
g:aL=int32(*_u8(a,uint32(g)+8))
if aL==0{goto d
}
i= *_i32(a,uint32(g))
aM= *_i32(a,uint32(i)+20)
if aM!=l3{goto d
}
if c==0{goto h
}
aN= *_i32(a,uint32(i))
aO= *_i32(a,uint32(i)+4)
j=Fn12027(m,aN,aO,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if j==0{goto p
}
if j==c{goto h
}
aQ=int32(*_u8(a,uint32(c)+16))
if aQ&1!=0{goto q
}
Z=j
r:o= *_i32(a,uint32(Z)+8)
aa=base.B2i32(o==c)
if o==c{p=aa
goto e
}
if o!=0{Z=o
goto r
}
p=aa
e:ab=p
s:if ab==0{goto d
}
h:aS= *(*int32)(unsafe.Add(a,_consts[37]))
aT=Fn11547(m,d+-16,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
ac= *_i32(a,uint32(b)+48)
h=Fn11436(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(h)+8)=l4
*_i32(a,uint32(h)+4)=i
*_i32(a,uint32(h))=l2
if l6==0{goto i
}
aW=int32(*_u8(a,uint32(l6)+4))
if aW&64!=0{goto i
}
aX= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=aX+1
i:ad=8
*_i32(a,uint32(ac-ad))=ad
*_i32(a,uint32(ac-16))=h
*_i32(a,uint32(h)+16)=l5
*_i32(a,uint32(h)+12)=l6
ae= *_i32(a,uint32(b)+48)
q= *_i32(a,uint32(i))
*_i32(a,uint32(ae)+32)=q
aY=int32(*_u8(a,uint32(q)+4))
if aY&64!=0{goto t
}
aZ= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aZ+1
af=262
u: *_i32(a,uint32(ae)+40)=af
a0= *_i32(a,uint32(l1))
a1=Fn13301(m,a0,d+-16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d:ag=g+16
if ag!=V{g=ag
goto g
}
b:m.G0=b- -64
return
a:return
l:Fn11511(m,2,8862485,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
m:ao= *(*int32)(unsafe.Add(a,_consts[25]))
if ao!=0{goto b
}
ap= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b))=ap
Fn13876(m,0,9003118,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
n: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
o:e=Fn13712(m,D,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
E= *_i32(a,uint32(l2)+20)
if E!=0{goto v
}
w:R= *_i32(a,uint32(e)+4)
if R&64!=0{goto b
}
aJ= *_i32(a,uint32(e))
S=aJ-1
*_i32(a,uint32(e))=S
if S!=0{goto b
}
if R&128!=0{goto x
}
Fn11415(m,e)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
v:au= *_i32(a,uint32(l2)+16)
k=au
F=E<<4
y:av=int32(*_u8(a,uint32(k+8)))
if av==0{goto c
}
l= *_i32(a,uint32(k))
aw= *_i32(a,uint32(l)+20)
if aw!=l3{goto c
}
s= *_i32(a,uint32(l)+4)
if e!=s{goto z
}
A:ay= *(*int32)(unsafe.Add(a,_consts[37]))
az=Fn11547(m,d+-16,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
K= *_i32(a,uint32(b)+48)
f=Fn11436(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(f)+8)=l4
*_i32(a,uint32(f)+4)=l
*_i32(a,uint32(f))=l2
if l6==0{goto j
}
aC=int32(*_u8(a,uint32(l6)+4))
if aC&64!=0{goto j
}
aD= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=aD+1
j:L=8
*_i32(a,uint32(K-L))=L
*_i32(a,uint32(K-16))=f
*_i32(a,uint32(f)+16)=l5
*_i32(a,uint32(f)+12)=l6
N= *_i32(a,uint32(b)+48)
n= *_i32(a,uint32(l))
*_i32(a,uint32(N)+32)=n
aE=int32(*_u8(a,uint32(n)+4))
if aE&64!=0{goto B
}
aF= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aF+1
O=262
C: *_i32(a,uint32(N)+40)=O
aG= *_i32(a,uint32(l1))
aH=Fn13301(m,aG,d+-16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c:P=16
Q=F-P
if Q!=0{k=k+P
F=Q
goto y
}
goto w
z:t= *_i32(a,uint32(s)+16)
ax= *_i32(a,uint32(e)+16)
if t!=ax{goto c
}
u=0
if t==u{y=u
goto k
}
v=s+20
w=e+20
G=t
D:H=int32(*_u8(a,uint32(v)))
I=int32(*_u8(a,uint32(w)))
if H==I{goto E
}
y=H-I
k:if y!=0{goto c
}
goto A
E:x=1
J=G-x
if J!=0{v=v+x
w=w+x
G=J
goto D
}
y=u
goto k
B:O=6
goto C
x:Fn38023(m,e)
a=m.M
goto b
p:a3= *(*int32)(unsafe.Add(a,_consts[25]))
if a3!=0{goto b
}
ah=g+16
if ah!=V{g=ah
goto g
}
goto b
q:W= *_i32(a,uint32(j)+312)
if W==0{goto F
}
aR= *_i32(a,uint32(j)+328)
z=aR
A=W-1
G:X= *_i32(a,uint32(z))
Y=base.B2i32(X==c)
if X==c{p=Y
goto e
}
if A!=0{z=z+4
A=A-1
goto G
}
p=Y
goto e
F:ab=0
goto s
t:af=6
goto u
}
func Fn7193(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,Q,R,b,S,T,U,V,W,p,e,w,X,Y,x,Z int32
var aa,ab,y,ac,f,z,ad,d,ae,A,j,q,af,ag,ah,ai int32
var r,g,aj,ak,al,s,k,am,an,B,ao,l,ap,aq,C,ar int32
var as,D,E,at,au,F,av,aw,t,ax,G,ay,H,I,h,az int32
var aA,c,J,aB,aC,aD,aE,u,i,aF,K,aG,aH,v,n,aI int32
var aJ,L,o,aK,aL,N,aM,aN,aO,O int32
_,_,_,_=ah,ar,aD,aN
P=m.G0
Q=m.G4
if P-Q<65536{goto e
}
R=m.G0
b=R-48
m.G0=b
S=1
*_u8(a,uint32(b)+23)=uint8(S)
T= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+4)=b+23
U=Fn11538(m,T,9600723,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U== -1{goto b
}
W=int32(*_u8(a,uint32(b)+23))
if W==1{goto f
}
g:p= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(p-16))
if e==0{goto h
}
aa=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aa
y= *_i32(a,uint32(e)+124)
if y!=0{goto i
}
j:at=int32(*_u8(a,uint32(p-24)))
if at==0{goto b
}
au=int32(*_u8(a,uint32(b)+24))
if au&1==0{goto b
}
F= *_i32(a,uint32(p-32))
av= *_i32(a,uint32(F)+20)
aw= *_i32(a,uint32(av)+56)
t=m.T0[aw].(func(*base.Module,int32)int32)(m,F)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
G= *_i32(a,uint32(t)+20)
if G==0{goto b
}
ay= *_i32(a,uint32(t)+16)
H=0
I=G
h=ay
k:az=int32(*_u8(a,uint32(t)+8))
if az&4!=0{goto l
}
aA= *_i32(a,uint32(h)+24)
c=aA
J=h+32
m:if c==0{goto d
}
aB=int32(*_u8(a,uint32(h)+8))
switch aB{case 0,12:goto d
default:}
aC= *(*int32)(unsafe.Add(a,_consts[38]))
aD=Fn11547(m,b+32,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
u= *_i32(a,uint32(b)+32)
i=Fn11436(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
K=0
*_i32(a,uint32(i))=K
aG=int32(*_u8(a,uint32(c)+4))
if aG&64==K{goto n
}
o: *_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=0
v=6
*_i32(a,uint32(u-8))=v
*_i32(a,uint32(u-12))=e
*_i32(a,uint32(u-16))=i
*_i32(a,uint32(i)+4)=c
n= *_i32(a,uint32(b)+32)
*_i32(a,uint32(n)+32)=c
aI=int32(*_u8(a,uint32(c)+4))
if aI&64!=0{goto p
}
aJ= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aJ+1
L=262
q: *_i32(a,uint32(n)+40)=L
o= *_i32(a,uint32(e)+4)
*_i32(a,uint32(n)+48)=o
aK=int32(*_u8(a,uint32(o)+4))
if aK&64!=0{goto r
}
aL= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aL+1
N=262
s: *_i32(a,uint32(n)+56)=N
aM= *_i32(a,uint32(l1))
aN=Fn13301(m,aM,b+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d:O=I-1
if O!=0{H=c
I=O
h=J
goto k
}
b:m.G0=b+48
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f: *_i64(a,uint32(b)+24)=23
goto g
h:w= *(*int32)(unsafe.Add(a,_consts[25]))
if w!=0{goto t
}
u:x=0
Fn13876(m,x,8521472,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
t:X= *_i32(a,uint32(w)+16)
Y= *(*int32)(unsafe.Add(a,_consts[39]))
if X==Y{goto b
}
goto u
i:ac= *_i32(a,uint32(e)+120)
f=ac
z=y<<5
v:ad=int32(*_u8(a,uint32(f+8)))
if ad==0{goto c
}
d= *_i32(a,uint32(f+24))
ae= *_i32(a,uint32(l1))
A= *_i32(a,uint32(b)+24)
j= *_i32(a,uint32(f))
q= *_i32(a,uint32(j)+4)
if q&4!=0{goto w
}
if A&q==0{goto c
}
x:ag= *(*int32)(unsafe.Add(a,_consts[38]))
ah=Fn11547(m,b+32,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
r= *_i32(a,uint32(b)+32)
g=Fn11436(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(g))=j
ak=int32(*_u8(a,uint32(d)+4))
if ak&64==0{goto y
}
z: *_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=0
s=6
*_i32(a,uint32(r-8))=s
*_i32(a,uint32(r-12))=e
*_i32(a,uint32(r-16))=g
*_i32(a,uint32(g)+4)=d
k= *_i32(a,uint32(b)+32)
*_i32(a,uint32(k)+32)=d
am=int32(*_u8(a,uint32(d)+4))
if am&64!=0{goto A
}
an= *_i32(a,uint32(d))
*_i32(a,uint32(d))=an+1
B=262
B: *_i32(a,uint32(k)+40)=B
ao= *_i32(a,uint32(j)+20)
l= *_i32(a,uint32(ao)+4)
*_i32(a,uint32(k)+48)=l
ap=int32(*_u8(a,uint32(l)+4))
if ap&64!=0{goto C
}
aq= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aq+1
C=262
D: *_i32(a,uint32(k)+56)=C
ar=Fn13302(m,ae,b+32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c:D=32
E=z-D
if E!=0{f=f+D
z=E
goto v
}
goto j
w:if A&q==0{goto c
}
af= *_i32(a,uint32(j)+20)
if af==e{goto x
}
goto c
y:al= *_i32(a,uint32(d))
*_i32(a,uint32(d))=al+1
goto z
A:B=s
goto B
C:C=s
goto D
l:c=H
J=h+16
goto m
n:aH= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aH+1
goto o
p:L=v
goto q
r:N=v
goto s
}
func Fn7275(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,bf,p,al,am,bg,I,an,ao,ap,bh,bi,k,aq,ar,as int32
var J,K,L,N,bj,bk,c,O,q,at,bl,bm,au,bn,h,bo int32
var bp,bq,br,l,i,bs,av,bt,P,Q,aw,ax,ay,r,az,s int32
var aA,bu,bv,n,t,bw,g,bx,aB,R,by,aC,S,aD,u,v int32
var aE,bz,bA,aF,T,aG,U,w,bB,x,aH,aI,V,bC,bD,bE int32
var d,W,aJ,bF,bG,bH,bI,bJ,b,j,e,bK,aK,bL,X,Y int32
var aL,aM,aN,y,aO,z,aP,bM,bN,aQ,bO,Z,aa,aR,aS,aT int32
var A,aU,B,aV,aW,ab,o,ac,ad,f,aX,bP,aY,bQ,ae,af int32
var aZ,a0,a1,C,a2,D,a3,bR,a4,bS,ag,ah,a5,a6,a7,E int32
var a8,F,a9,ai,ba,bT,G,bU,aj,bV,bW,bX,bb,bY,bZ,bc int32
var b0,bd int32
var be,b1,b2,ak,b3 int64
_,_,_=bq,bI,b1
H=0
bf=m.G0
p=bf-16
m.G0=p
al= *_i32(a,uint32(l0)+28)
if uint32(al-3)<=4294967293{goto y
}
I=l0+48
an=int32(*_u8(a,uint32(l0)+56))
if an!=6{goto z
}
bi= *_i32(a,uint32(I))
k=bi
p:aq=0
if al==1{c=aq
goto f
}
ar=l0- -64
as=int32(*_u8(a,uint32(l0)+72))
if as==8{goto A
}
if as==1{c=aq
goto f
}
J=9
K=ar
L=2
N=19
q:Fn11503(m,J,L,0,N,K)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
a:m.G0=p+16
return
f:O= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(O-16))
if q==0{goto B
}
h= *_i32(a,uint32(q))
if h==0{x=h
goto g
}
if c==0{x=h
goto g
}
bo=int32(*_u8(a,uint32(h)+4))
if bo&16!=0{goto C
}
l= *_i32(a,uint32(c)+16)
i= *_i32(a,uint32(h)+20)
if l!=i{goto D
}
n=h
t=l
E:bw= *_i32(a,uint32(O-12))
if bw==t{x=n
goto g
}
g= *_i32(a,uint32(q)+4)
if n!=0{goto F
}
G:aB=t+104
be= *_i64(a,uint32(g)+8)
if be==0{goto H
}
ak=be
I:R= *_i32(a,uint32(aB)+16)
by= *_i32(a,uint32(aB)+12)
aC= *_i32(a,uint32(R+(by|base.I32_wrap_i64(ak))<<2))
if aC== -1{goto J
}
S=aC+R
aD= *_i32(a,uint32(S)+24)
if aD==g{U=S
goto r
}
u=S
v=aD
K:b3= *_i64(a,uint32(u)+16)
if b3!=ak{goto h
}
if v==0{goto h
}
aE= *_i32(a,uint32(v)+16)
bz= *_i32(a,uint32(g)+16)
if aE!=bz{goto h
}
bA=Fn37983(m,v+20,g+20,aE)
a=m.M
if bA==0{U=u
goto r
}
h:aF= *_i32(a,uint32(u)+12)
if aF== -1{goto L
}
T=aF+R
aG= *_i32(a,uint32(T)+24)
if aG!=g{u=T
v=aG
goto K
}
U=T
r:w=U
s:if w!=0{goto M
}
bB= *_i32(a,uint32(c)+16)
V=bB
N:bC=int32(*_u8(a,uint32(V)+17))
if bC&32!=0{bc=V
goto t
}
*_i32(a,uint32(l1)+8)=3
goto a
A:bk= *_i32(a,uint32(ar))
c=bk
goto f
y:am=1
Fn11502(m,am,2)
a=m.M
bg=m.ExcPending
if bg==0{J=am
K=H
L=H
N=0
goto q
}
b:return
z:ao=1
if an==ao{k=H
goto p
}
ap=Fn11520(m,I,1)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
if ap!=0{k=ap
goto p
}
J=9
K=I
L=ao
N=5
goto q
B:at= *(*int32)(unsafe.Add(a,_consts[25]))
if at!=0{goto O
}
P:au=0
Fn13876(m,au,8521472,au)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
goto a
O:bl= *_i32(a,uint32(at)+16)
bm= *(*int32)(unsafe.Add(a,_consts[39]))
if bl==bm{goto a
}
goto P
t:b0= *_i32(a,uint32(bc)+244)
if b0!=0{goto Q
}
bd=2
R: *_i32(a,uint32(l1)+8)=bd
goto a
u:j= *_i32(a,uint32(d)+4)
e= *_i32(a,uint32(d)+20)
if b==e{o=j
goto d
}
if j&1!=0{o=j
goto d
}
if b==0{ab=j
goto v
}
if 3<uint32(j&7){ab=j
goto v
}
bK=int32(*_u8(a,uint32(e)+16))
if bK&1!=0{goto S
}
aN=b
T:y= *_i32(a,uint32(aN)+8)
aO=base.B2i32(y==e)
if y==e{z=aO
goto i
}
if y!=0{aN=y
goto T
}
z=aO
i:aP=z
U:if aP!=0{goto V
}
bN=int32(*_u8(a,uint32(b)+16))
if bN&1!=0{goto W
}
aT=e
X:A= *_i32(a,uint32(aT)+8)
aU=base.B2i32(A==b)
if A==b{B=aU
goto j
}
if A!=0{aT=A
goto X
}
B=aU
j:aV=B
Y:aW= *_i32(a,uint32(d)+4)
if aV!=0{o=aW
goto d
}
ab=aW
v:if ab&16==0{bc=W
goto t
}
*_i32(a,uint32(l1)+8)=2
goto a
Z:bH= *(*int32)(unsafe.Add(a,_consts[39]))
bI=Fn11970(m,bH,8749854,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
goto a
k:if k==0{goto aa
}
aJ=Fn12028(m,k)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if aJ!=0{b=aJ
goto u
}
*_i32(a,uint32(p))=k
Fn13876(m,0,9003118,p)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
goto a
M:bD= *_i32(a,uint32(c)+16)
bE= *_i32(a,uint32(w))
d=bE
W=bD
goto k
g:if c!=0{goto ab
}
aH=O-12
ac:aI= *_i32(a,uint32(aH))
if x!=0{d=x
W=aI
goto k
}
V=aI
goto N
C:bp= *(*int32)(unsafe.Add(a,_consts[39]))
bq=Fn11970(m,bp,8594083,0)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
goto a
D:bs=int32(*_u8(a,uint32(i)+16))
if bs&1!=0{goto ad
}
ay=l
ae:r= *_i32(a,uint32(ay)+8)
az=base.B2i32(r==i)
if r==i{s=az
goto l
}
if r!=0{ay=r
goto ae
}
s=az
l:aA=s
af:if aA==0{goto Z
}
bu= *_i32(a,uint32(c)+16)
bv= *_i32(a,uint32(q))
n=bv
t=bu
goto E
ad:av= *_i32(a,uint32(l)+312)
if av==0{goto ag
}
bt= *_i32(a,uint32(l)+328)
P=bt
Q=av-1
ah:aw= *_i32(a,uint32(P))
ax=base.B2i32(aw==i)
if aw==i{s=ax
goto l
}
if Q!=0{P=P+4
Q=Q-1
goto ah
}
s=ax
goto l
ag:aA=0
goto af
F:bx=int32(*_u8(a,uint32(n)+4))
if bx&4!=0{d=n
W=t
goto k
}
goto G
H:b1=Fn13772(m,g)
a=m.M
b2= *_i64(a,uint32(g)+8)
ak=b2
goto I
J:w=0
goto s
L:w=0
goto s
ab:aH=c+16
goto ac
aa:b=0
goto u
d:ac=1
switch int32(uint32(o)>>10)&7-ac{case 0:goto e
case 1:ad=ac
goto m
case 2:goto w
case 3:goto x
default:}
switch o&7-2{case 0:ad=ac
goto m
case 1:goto w
case 2:goto x
default:}
e:ai= *_i32(a,uint32(d)+4)
if ai&512!=0{goto ai
}
if ai&128==0{goto c
}
if c==0{goto c
}
G=c
aj:bU= *_i32(a,uint32(d))
aj=G+bU
bV=int32(*_u8(a,uint32(aj)+8))
if bV==0{goto ak
}
bZ=int32(*_u8(a,uint32(aj)+12))
if bZ&2!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto a
S:aK= *_i32(a,uint32(b)+312)
if aK==0{goto al
}
bL= *_i32(a,uint32(b)+328)
X=bL
Y=aK-1
am:aL= *_i32(a,uint32(X))
aM=base.B2i32(aL==e)
if aL==e{z=aM
goto i
}
if Y!=0{X=X+4
Y=Y-1
goto am
}
z=aM
goto i
al:aP=0
goto U
V:bM= *_i32(a,uint32(d)+4)
o=bM
goto d
W:aQ= *_i32(a,uint32(e)+312)
if aQ==0{goto an
}
bO= *_i32(a,uint32(e)+328)
Z=bO
aa=aQ-1
ao:aR= *_i32(a,uint32(Z))
aS=base.B2i32(aR==b)
if aR==b{B=aS
goto j
}
if aa!=0{Z=Z+4
aa=aa-1
goto ao
}
B=aS
goto j
an:aV=0
goto Y
m:f= *_i32(a,uint32(d)+20)
if b==f{goto e
}
aX=0
if base.B2i32(b==aX)|(ad^1)==aX{goto ap
}
aq: *_i32(a,uint32(l1)+8)=2
goto a
x:ad=0
goto m
w:base.Wasm_trap_unreachable()
for{}
ap:bP=int32(*_u8(a,uint32(f)+16))
if bP&1!=0{goto ar
}
a1=b
as:C= *_i32(a,uint32(a1)+8)
a2=base.B2i32(C==f)
if C==f{D=a2
goto n
}
if C!=0{a1=C
goto as
}
D=a2
n:a3=D
at:if a3!=0{goto e
}
bR=int32(*_u8(a,uint32(b)+16))
if bR&1!=0{goto au
}
a7=f
av:E= *_i32(a,uint32(a7)+8)
a8=base.B2i32(E==b)
if E==b{F=a8
goto o
}
if E!=0{a7=E
goto av
}
F=a8
o:a9=F
aw:if a9!=0{goto e
}
goto aq
ar:aY= *_i32(a,uint32(b)+312)
if aY==0{goto ax
}
bQ= *_i32(a,uint32(b)+328)
ae=bQ
af=aY-1
ay:aZ= *_i32(a,uint32(ae))
a0=base.B2i32(aZ==f)
if aZ==f{D=a0
goto n
}
if af!=0{ae=ae+4
af=af-1
goto ay
}
D=a0
goto n
ax:a3=0
goto at
au:a4= *_i32(a,uint32(f)+312)
if a4==0{goto az
}
bS= *_i32(a,uint32(f)+328)
ag=bS
ah=a4-1
aA:a5= *_i32(a,uint32(ag))
a6=base.B2i32(a5==b)
if a5==b{F=a6
goto o
}
if ah!=0{ag=ag+4
ah=ah-1
goto aA
}
F=a6
goto o
az:a9=0
goto aw
c: *_i32(a,uint32(l1)+8)=3
goto a
ai:ba= *_i32(a,uint32(d)+36)
if ba!=0{goto aB
}
if ai&128==0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto a
aB:bT= *_i32(a,uint32(ba)+4)
if bT!=0{goto c
}
*_i32(a,uint32(l1)+8)=2
goto a
ak:bW= *_i32(a,uint32(G)+12)
if uint32(bW)<1073741824{goto c
}
bX=int32(*_u8(a,uint32(aj)+12))
if bX&4==0{goto c
}
bb=Fn13494(m,G)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if bb!=0{G=bb
goto aj
}
goto a
Q:bd=3
goto R
}
func Fn7529(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aZ,a0,a1,b,a2,u,v,X,h,a3,a4,Y,a5,Z,e,a6 int32
var a7,a8,a9,aa,ba,ab,w,x,y,bb,z,ac,ad,bc,bd,ae int32
var be,af,A,ag,B,ah,ai,aj,ak,c,C,bf,al,D,am,n int32
var o,an,bg,bh,ao,E,ap,F,p,bi,G,i,bj,bk,aq,bl int32
var ar,as,at,f,au,bm,H,bn,bo,av,q,bp,bq,br,bs,aw int32
var bt,ax,j,bu,bv,ay,bw,az,k,bx,by,bz,bA,aA,bB,aB int32
var I,J,K,bC,aC,aD,L,aE,aF,bD,bE,bF,N,O,P,aG int32
var bG,aH,aI,aJ,bH,aK,d,Q,bI,aL,R,aM,r,s,aN,bJ int32
var bK,aO,S,aP,T,t,bL,U,l,bM,bN,aQ,bO,aR,g,aS int32
var bP,aT,bQ,bR,bS,aU,aV,bT,bU,bV,bW,aW int32
var aX,bX,bY,V,bZ,aY,b0,b1,W,b2 int64
_,_,_,_,_,_,_,_,_,_=a3,a7,bc,bu,by,bD,bP,bV,bX,b0
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto m
}
a1=m.G0
b=a1-16
m.G0=b
a2= *(*int32)(unsafe.Add(a,_consts[40]))
if a2==0{g=l1
goto b
}
u= *_i32(a,uint32(l1)+4)
if u!=0{goto n
}
as= *_i32(a,uint32(l2)+44)
at=8991167
if as!=0{goto o
}
p:q=0
h:if q==0{g=l1
goto b
}
*_i64(a,uint32(b)+8)=0
bp= *_i32(a,uint32(q)+12)
bq= *_i32(a,uint32(bp)+40)
Fn7692(m,bq,b+4,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b))
aw=Fn15433(m,l2,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if aw!=0{goto q
}
aC= *_i32(a,uint32(b)+4)
aD=Fn37997(m,aC)
a=m.M
L=aD
aE=aD
aF=aC
r:bD=Fn13743(m,b+8,L,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(b)+8)
N=L
O=aE
P=bF
aG=aF
s:if O!=0{goto t
}
u:aH=0
aI= *_i32(a,uint32(b)+8)
*_u8(a,uint32(aI+N)+20)=uint8(aH)
*_i32(a,uint32(aI)+16)=N
aJ= *_i32(a,uint32(b))
if aJ!=0{goto v
}
w:aK= *(*int32)(unsafe.Add(a,_consts[40]))
d= *_i32(a,uint32(b)+8)
aY= *_i64(a,uint32(d)+8)
if aY==0{goto x
}
W=aY
y:Q= *_i32(a,uint32(aK)+16)
bI= *_i32(a,uint32(aK)+12)
aL= *_i32(a,uint32(Q+(bI|base.I32_wrap_i64(W))<<2))
if aL== -1{goto z
}
R=aL+Q
aM= *_i32(a,uint32(R)+24)
if aM==d{T=R
goto i
}
r=R
s=aM
A:b2= *_i64(a,uint32(r)+16)
if b2!=W{goto c
}
if s==0{goto c
}
aN= *_i32(a,uint32(s)+16)
bJ= *_i32(a,uint32(d)+16)
if aN!=bJ{goto c
}
bK=Fn37983(m,s+20,d+20,aN)
a=m.M
if bK==0{T=r
goto i
}
c:aO= *_i32(a,uint32(r)+12)
if aO== -1{goto B
}
S=aO+Q
aP= *_i32(a,uint32(S)+24)
if aP!=d{r=S
s=aP
goto A
}
T=S
i:t=T
j:if t!=0{goto C
}
U=aH
D:l= *_i32(a,uint32(b)+8)
if l==0{goto d
}
bM=int32(*_u8(a,uint32(l)+4))
if bM&64!=0{goto d
}
bN= *_i32(a,uint32(l))
aQ=bN-1
*_i32(a,uint32(l))=aQ
if aQ!=0{goto d
}
Fn11415(m,l)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
d:if U!=0{goto E
}
aR=l1
F:g=aR
b:aS= *_i32(a,uint32(g)+24)
if aS!=0{goto G
}
aW=l0
H:m.G0=b+16
return aW
m:base.Wasm_trap_unreachable()
for{}
n: *_i64(a,uint32(b)+8)=0
v= *_i32(a,uint32(l1)+8)
if v==0{goto I
}
h=Fn37997(m,v)
a=m.M
a3=Fn13743(m,b+8,h,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if h!=0{goto J
}
K:Z= *_i32(a,uint32(b)+8)
*_i32(a,uint32(Z)+16)=h
e=h+1
a6= *_i32(a,uint32(b)+12)
if uint32(a6)<=uint32(e){goto L
}
aa=Z
M:ba=58
*_u8(a,uint32(aa+e+19))=uint8(ba)
ab= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ab)+16)=e
w= *_i32(a,uint32(l1)+4)
x=Fn37997(m,w)
a=m.M
y=e+x
bb= *_i32(a,uint32(b)+12)
if uint32(y)<uint32(bb){af=e
A=y
ag=w
B=x
ah=ab
goto N
}
z=y
ac=w
ad=x
O:bc=Fn13743(m,b+8,z,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ae= *_i32(a,uint32(b)+8)
be= *_i32(a,uint32(ae)+16)
af=be
A=z
ag=ac
B=ad
ah=ae
N:if B!=0{goto P
}
Q:ai=0
aj= *_i32(a,uint32(b)+8)
*_u8(a,uint32(aj+A)+20)=uint8(ai)
*_i32(a,uint32(aj)+16)=A
ak= *(*int32)(unsafe.Add(a,_consts[40]))
c= *_i32(a,uint32(b)+8)
aX= *_i64(a,uint32(c)+8)
if aX==0{goto R
}
V=aX
S:C= *_i32(a,uint32(ak)+16)
bf= *_i32(a,uint32(ak)+12)
al= *_i32(a,uint32(C+(bf|base.I32_wrap_i64(V))<<2))
if al== -1{goto T
}
D=al+C
am= *_i32(a,uint32(D)+24)
if am==c{F=D
goto k
}
n=D
o=am
U:bZ= *_i64(a,uint32(n)+16)
if bZ!=V{goto e
}
if o==0{goto e
}
an= *_i32(a,uint32(o)+16)
bg= *_i32(a,uint32(c)+16)
if an!=bg{goto e
}
bh=Fn37983(m,o+20,c+20,an)
a=m.M
if bh==0{F=n
goto k
}
e:ao= *_i32(a,uint32(n)+12)
if ao== -1{goto V
}
E=ao+C
ap= *_i32(a,uint32(E)+24)
if ap!=c{n=E
o=ap
goto U
}
F=E
k:p=F
l:if p!=0{goto W
}
G=ai
X:i= *_i32(a,uint32(b)+8)
if i==0{goto f
}
bj=int32(*_u8(a,uint32(i)+4))
if bj&64!=0{goto f
}
bk= *_i32(a,uint32(i))
aq=bk-1
*_i32(a,uint32(i))=aq
if aq!=0{goto f
}
Fn11415(m,i)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
f:if G!=0{goto Y
}
ar=l1
Z:g=ar
goto b
I:X=Fn37997(m,u)
a=m.M
z=X
ac=u
ad=X
goto O
a:return 0
J:Y= *_i32(a,uint32(b)+8)
a5= *_i32(a,uint32(Y)+16)
base.MemoryCopy(m,Y+a5+20,v,h)
goto K
L:a7=Fn13743(m,b+8,e,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+8)
aa=a9
goto M
P:base.MemoryCopy(m,af+ah+20,ag,B)
goto Q
R:bX=Fn13772(m,c)
a=m.M
bY= *_i64(a,uint32(c)+8)
V=bY
goto S
T:p=0
goto l
V:p=0
goto l
W:bi= *_i32(a,uint32(p))
G=bi
goto X
Y:ar=G
goto Z
o:f=as
aa:au= *_i32(a,uint32(f)+8)
if au==0{goto g
}
bm=Fn37990(m,au,8922776)
a=m.M
if bm!=0{goto g
}
H= *_i32(a,uint32(f)+36)
if H==0{goto ab
}
bn= *_i32(a,uint32(H)+8)
bo=Fn37990(m,bn,at)
a=m.M
if bo==0{q=f
goto h
}
g:av= *_i32(a,uint32(f)+24)
if av!=0{f=av
goto aa
}
goto p
ab:if at|H!=0{goto g
}
q=f
goto h
q:ax= *_i32(a,uint32(aw)+8)
j=Fn37997(m,ax)
a=m.M
bu=Fn13743(m,b+8,j,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if j!=0{goto ac
}
ad:az= *_i32(a,uint32(b)+8)
*_i32(a,uint32(az)+16)=j
k=j+1
bx= *_i32(a,uint32(b)+12)
if uint32(bx)<=uint32(k){goto ae
}
aA=az
af:bB=58
*_u8(a,uint32(aA+k+19))=uint8(bB)
aB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aB)+16)=k
I= *_i32(a,uint32(b)+4)
J=Fn37997(m,I)
a=m.M
K=k+J
bC= *_i32(a,uint32(b)+12)
if uint32(K)<uint32(bC){N=K
O=J
P=aB
aG=I
goto s
}
L=K
aE=J
aF=I
goto r
ac:ay= *_i32(a,uint32(b)+8)
bw= *_i32(a,uint32(ay)+16)
base.MemoryCopy(m,ay+bw+20,ax,j)
goto ad
ae:by=Fn13743(m,b+8,k,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+8)
aA=bA
goto af
t:bG= *_i32(a,uint32(P)+16)
base.MemoryCopy(m,P+bG+20,aG,O)
goto u
v:Fn11415(m,aJ)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto w
x:b0=Fn13772(m,d)
a=m.M
b1= *_i64(a,uint32(d)+8)
W=b1
goto y
z:t=0
goto j
B:t=0
goto j
C:bL= *_i32(a,uint32(t))
U=bL
goto D
E:aR=U
goto F
G:bP=27997840
aT= *(*int32)(unsafe.Add(a,_consts[41]))
if 4096<=uint32(aT){goto ag
}
aU=aS
aV=aT
ah: *(*int32)(unsafe.Add(a,_consts[41]))=aV+1
bT=m.T0[aU].(func(*base.Module,int32,int32,int32)int32)(m,l0,g,l2)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=27997840
bW= *(*int32)(unsafe.Add(a,_consts[41]))
*(*int32)(unsafe.Add(a,_consts[41]))=bW-1
aW=bT
goto H
ag:Fn13870(m,1,8693820,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(g)+24)
bS= *(*int32)(unsafe.Add(a,_consts[41]))
aU=bR
aV=bS
goto ah
}
func Fn8728(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,ad,d,v,w,ae,af,i,ag,ah,x,y,ai,f,z,A int32
var j,aj,k,l,n,o,ak,al,am,B,an,h,ao,C,ap,D int32
var aq,E,p,F,ar,G,as,H,at,I,q,J,au,K,av,L int32
var aw,N,r,O,ax,P,ay,Q,az,R,s,S,aA,T,aB,U int32
var aC,V,t,W,u,aD,aE,b,g,c,aF,X,aG,aH,aI,Y int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,Z,aX int32
var aa,aY,aZ,ab,a0,a1,a2,a3,a4,a5 int32
var a6,a7,a8,a9,ba,bb,bc,bd,be,ac,bf,bg,bh,bi,bj int64
_,_,_,_,_,_=aJ,aK,aL,aN,aO,aQ
e=0
ad=m.G0
d=ad-32
m.G0=d
v= *_i32(a,uint32(l0)+28)
if uint32(v-3)<=4294967293{goto h
}
af= *(*int32)(unsafe.Add(a,_consts[42]))
i=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto i
}
x=1
y=Fn11520(m,i,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if y!=0{f=y
goto e
}
k=4
l=i
n=9
o=x
f:Fn11503(m,n,o,0,k,l)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:m.G0=d+32
return
c: *(*int32)(unsafe.Add(a,_consts[42]))=1
ao= *(*int32)(unsafe.Add(a,_consts[43]))
C=Fn13251(m,ao,8489132,17)
a=m.M
if C!=0{goto j
}
p=0
k:if p!=0{goto l
}
F=0
m: *_i32(a,uint32(d)+16)=F
ar= *(*int32)(unsafe.Add(a,_consts[43]))
G=Fn13251(m,ar,8497028,17)
a=m.M
if G!=0{goto n
}
q=0
o:if q!=0{goto p
}
J=0
q: *_i32(a,uint32(d)+20)=J
au= *(*int32)(unsafe.Add(a,_consts[43]))
K=Fn13251(m,au,8792260,14)
a=m.M
if K!=0{goto r
}
r=0
s:if r!=0{goto t
}
O=0
u: *_i32(a,uint32(d)+12)=O
ax= *(*int32)(unsafe.Add(a,_consts[43]))
P=Fn13251(m,ax,8997949,17)
a=m.M
if P!=0{goto v
}
s=0
w:if s!=0{goto x
}
S=0
y: *_i32(a,uint32(d)+28)=S
aA= *(*int32)(unsafe.Add(a,_consts[43]))
T=Fn13251(m,aA,8847650,16)
a=m.M
if T!=0{goto z
}
t=0
A:if t!=0{goto B
}
W=0
C: *_i32(a,uint32(d)+24)=W
u=Fn13883(m,8984744)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=m.G0
b=aE-160
m.G0=b
g=Fn37997(m,u)
a=m.M
c=Fn11462(m,(g+28)&-8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
X=c+20
if g!=0{goto D
}
E:aG=0
*_u8(a,uint32(g+X))=uint8(aG)
*_i32(a,uint32(b)+8)=f
aH=int32(*_u8(a,uint32(f)+4))
if aH&64!=0{goto F
}
aI= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aI+1
Y=262
G: *_i32(a,uint32(b)+16)=Y
a6= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(b)+24)=a6
a7= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(b)+32)=a7
a8= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(b)+40)=a8
aJ=28094044
a9= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(b)+52)=a9
ba= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(b)+60)=ba
*(*int32)(unsafe.Add(a,_consts[49]))=0
*(*int64)(unsafe.Add(a,_consts[50]))=0
*(*int32)(unsafe.Add(a,_consts[47]))=4
bb= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(b)+96)=bb
aK=28094080
bc= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(b)+88)=bc
*(*int32)(unsafe.Add(a,_consts[53]))=0
*(*int64)(unsafe.Add(a,_consts[54]))=0
*(*int32)(unsafe.Add(a,_consts[52]))=8
aL=28094076
aM= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(b)+84)=aM
aN=28094068
bd= *(*int64)(unsafe.Add(a,_consts[56]))
*_i64(a,uint32(b)+76)=bd
aO=28094060
be= *(*int64)(unsafe.Add(a,_consts[57]))
*_i64(a,uint32(b)+68)=be
aP=0
*(*uint8)(unsafe.Add(a,_consts[55]))=uint8(aP)
ac=0
*(*int64)(unsafe.Add(a,_consts[56]))=ac
*(*int64)(unsafe.Add(a,_consts[57]))=ac
aQ=28088588
bf= *(*int64)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=0
aR= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+104)=aR
aS= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+48)=aS
aT= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(b)+116)=aT
bg= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(b)+120)=bg
bh= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(b)+128)=bh
bi= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(b)+136)=bi
bj= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(b)+144)=bj
aU= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(b)+152)=aU
*_i64(a,uint32(b)+108)=base.I64_rotl(bf,int64(32))
aV= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(b)+156)=aV
Fn13480(m,b+8,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Z= *_i32(a,uint32(c)+4)
if Z&64!=0{goto d
}
aX= *_i32(a,uint32(c))
aa=aX-1
*_i32(a,uint32(c))=aa
if aa!=0{goto d
}
if Z&128!=0{goto H
}
Fn11415(m,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[60]))=8
Fn13347(m,d+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[68]))
if ab!=0{goto I
}
J:Fn13469(m,b+24)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn13803(m,b+8)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
m.G0=b+160
Fn11415(m,u)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[42]))=af
if h!=0{goto K
}
*_i32(a,uint32(l1)+8)=3
goto b
g:al=Fn10972(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{h=1
goto c
}
B=0
Fn13876(m,B,8663968,B)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
h:w=1
Fn11502(m,w,2)
a=m.M
ae=m.ExcPending
if ae==0{k=0
l=e
n=w
o=e
goto f
}
a:return
e:if v==1{h=e
goto c
}
z=int32(*_u8(a,uint32(l0)+72))
if z==3{goto g
}
if z==2{h=e
goto c
}
A=l0- -64
j=Fn11523(m,A,2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
switch j{case 0:h=e
goto c
default:goto g
case 2:k=j
l=A
n=9
o=j
goto f
}
i:ah= *_i32(a,uint32(i))
f=ah
goto e
j:ap= *_i32(a,uint32(C))
D= *_i32(a,uint32(ap+20))
aq= *(*int32)(unsafe.Add(a,_consts[3]))
if D!=0{goto L
}
E=aq
M:p=E
goto k
L:E=D
goto M
l:F=p+20
goto m
n:as= *_i32(a,uint32(G))
H= *_i32(a,uint32(as+20))
at= *(*int32)(unsafe.Add(a,_consts[3]))
if H!=0{goto N
}
I=at
O:q=I
goto o
N:I=H
goto O
p:J=q+20
goto q
r:av= *_i32(a,uint32(K))
L= *_i32(a,uint32(av+20))
aw= *(*int32)(unsafe.Add(a,_consts[3]))
if L!=0{goto P
}
N=aw
Q:r=N
goto s
P:N=L
goto Q
t:O=r+20
goto u
v:ay= *_i32(a,uint32(P))
Q= *_i32(a,uint32(ay+20))
az= *(*int32)(unsafe.Add(a,_consts[3]))
if Q!=0{goto R
}
R=az
S:s=R
goto w
R:R=Q
goto S
x:S=s+20
goto y
z:aB= *_i32(a,uint32(T))
U= *_i32(a,uint32(aB+20))
aC= *(*int32)(unsafe.Add(a,_consts[3]))
if U!=0{goto T
}
V=aC
U:t=V
goto A
T:V=U
goto U
B:W=t+20
goto C
D:base.MemoryCopy(m,X,u,g)
goto E
F:Y=6
goto G
H:Fn38023(m,c)
a=m.M
goto d
I:Fn11415(m,ab)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=0
goto J
K:Fn10971(m,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn10969(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
goto b
}
func Fn10546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int64)int32{a:=m.M
var o,c,b,V,W,X,C,p,Y,q,Z,r,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var D,au,av,aw,ax,ay,az,E,aA,aB,aC,aD,aE,j,aF,F int32
var aG,aH,G,aI,H,s,t,aJ,d,aK,aL,I,aM,u,aN,aO int32
var aP,aQ,aR,J,aS,k,aT,aU,e,f,aV,aW,K,g,L,N int32
var v,w,l,x,aX,aY,O,aZ,a0,P,Q,a1,a2,a3,R,y int32
var z,S,a4,a5,a6,a7,n,a8,a9,T,ba,bb,bc,A,h,bd int32
var be,bf,bg,bh,bi,bj,U,bk,bl,B,bm,i int32
_,_,_=aD,aO,aT
o=0
c=m.G0
b=c+ -64
m.G0=b
V= *_i32(a,uint32(l2)+4)
W= *_i32(a,uint32(V))
X=int32(*_u8(a,uint32(W)+4))
if X==1{goto h
}
*_i32(a,uint32(l1))=0
q= *_i32(a,uint32(l8)+16)
if q!=0{goto i
}
j:r= *(*int32)(unsafe.Add(a,_consts[69]))
if r!=0{goto k
}
l:ab= *_i32(a,uint32(l2)+8)
ac= *_i32(a,uint32(ab)+60)
m.T0[ac].(func(*base.Module,int32))(m,c+-12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l2)+8)
af= *_i32(a,uint32(ae)+64)
m.T0[af].(func(*base.Module,int32))(m,c+-32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+60)
ai= *_i32(a,uint32(ah)+4)
aj=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,l2,c+-12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto m
}
aq= *_i32(a,uint32(b)+40)
ar= *_i32(a,uint32(aq))
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,l2,c+-32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=1{goto n
}
o:au=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+16)=au
Fn13870(m,2,9094216,c+-48)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l2)+704)
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32,int32))(m,l2+700,6)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
j=o
e:aF= *_i32(a,uint32(b)+60)
F= *_i32(a,uint32(aF)+8)
if F!=0{goto p
}
q:aH= *_i32(a,uint32(b)+40)
G= *_i32(a,uint32(aH)+8)
if G==0{e=j
goto f
}
m.T0[G].(func(*base.Module,int32))(m,c+-32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
e=j
f:if e==0{goto r
}
f=l5+1
if 32769<=uint32(f){goto s
}
K=b-(l5+16)&-16
m.G0=K
g=K
t:if l5!=0{goto u
}
v:L=0
*_u8(a,uint32(l5+g))=uint8(L)
if 2<=uint32(f){goto w
}
z=L
x:S=z+g
a4=int32(*_u8(a,uint32(S)))
a5=base.I32_rem_u_s(z,int32(20))
a6=int32(*_u8(a,uint32(l6+a5)))
a7=a4^a6
*_u8(a,uint32(S))=uint8(a7)
y:n=Fn18600(m,e)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+32)=n
if uint32(n)<=uint32(l5+41){goto z
}
*_i32(a,uint32(l1))=n
A=Fn38022(m,n)
a=m.M
h=Fn18625(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if h==0{goto b
}
be=Fn17948(m,h)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<=0{goto b
}
bg=Fn19386(m,h,4)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg<=0{goto b
}
bi=Fn17953(m,h,A,c+-32,g,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi<=0{goto b
}
U=A
A:Fn18622(m,h)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn18570(m,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
B=U
B:if uint32(f)<32769{i=B
goto c
}
Fn11415(m,g)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
i=B
c:m.G0=b- -64
return i
h:C=l5+1
*_i32(a,uint32(l1))=C
p=Fn38022(m,C)
a=m.M
if l5!=0{goto C
}
D:Y=0
*_u8(a,uint32(l5+p))=uint8(Y)
i=p
goto c
C:base.MemoryCopy(m,p,l4,l5)
goto D
g:s=0
t=Fn11241(m,H,9137603,8,s,s)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if t==0{i=s
goto c
}
d=Fn11229(m,t,-1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if d==0{k=o
goto d
}
aL= *_i32(a,uint32(d)+16)
I=Fn17258(m,d+20,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
u=Fn19135(m,I)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn17198(m,I)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=int32(*_u8(a,uint32(d)+4))
if aQ&64!=0{k=u
goto d
}
aR= *_i32(a,uint32(d))
J=aR-1
*_i32(a,uint32(d))=J
if J!=0{k=u
goto d
}
Fn11415(m,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
k=u
d:aT=Fn11207(m,t,3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
e=k
goto f
i:Z=int32(*_u8(a,uint32(q)))
if Z!=0{H=q
goto g
}
goto j
k:aa=int32(*_u8(a,uint32(r)))
if aa!=0{H=r
goto g
}
goto l
a:return 0
m:al=Fn14000(m)
a=m.M
*_i32(a,uint32(b))=al
Fn13870(m,2,9094257,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l2)+704)
ao= *_i32(a,uint32(an)+4)
m.T0[ao].(func(*base.Module,int32,int32))(m,l2+700,6)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j=o
goto e
E:az= *_i32(a,uint32(b)+48)
E=Fn17258(m,D,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn19135(m,E)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn17198(m,E)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
j=aB
goto e
n:D= *_i32(a,uint32(b)+44)
if D!=0{goto E
}
goto o
p:m.T0[F].(func(*base.Module,int32))(m,c+-12)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto q
r:i=0
goto c
s:aV=Fn11462(m,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
g=aV
goto t
u:base.MemoryCopy(m,g,l4,l5)
goto v
w:N=1
if uint32(f)<=uint32(N){goto F
}
v=f
G:w=l6
l=0
H:x=l+g
aX=int32(*_u8(a,uint32(x)))
aY=base.I32_div_u_s(l,int32(20))
O=w+aY*-20
aZ=int32(*_u8(a,uint32(O)))
a0=aX^aZ
*_u8(a,uint32(x))=uint8(a0)
P=1
Q=x+P
a1=int32(*_u8(a,uint32(Q)))
a2=int32(*_u8(a,uint32(O+P)))
a3=a1^a2
*_u8(a,uint32(Q))=uint8(a3)
R=2
y=l+R
if v&-2!=y{w=w+R
l=y
goto H
}
if v&1==0{goto y
}
z=y
goto x
F:v=N
goto G
z:Fn18570(m,e)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
T= *_i32(a,uint32(l2)+136)
ba= *_i32(a,uint32(T)+556)
bb= *_i32(a,uint32(ba)+4)
m.T0[bb].(func(*base.Module,int32,int32,int32,int32))(m,T,2000,9431854,8841610)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
B=0
goto B
b:Fn38023(m,A)
a=m.M
U=0
goto A
}
func Fn10757(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,Y,Z,k,b,c,l,aa,ab,ac,ad,ae,v,af,n,w int32
var o,x,ag,ah,ai,aj,y,ak,al,am,an,ao,ap,aq,ar,as int32
var z,A,at,au,av,B,aw,ax,ay,p,q,az,aA,C,aB,aC int32
var aD,aE,aF,aG,e,D,E,F,r,aH,aI,G,aJ,aK,aL,H int32
var I,aM,J,aN,K,s,h,L,N,O,P,Q,R,f,aO,aP int32
var aQ,aR,S,aS,aT,aU,aV,aW,aX,aY,aZ,a0,T,a1,a2,a3 int32
var a4,a5,a6,a7,t,u,g,a8,U,i,a9,j,ba,d,V,bb int32
var bc,bd,be,bf,W,bg,bh,bi int64
_=ar
X=m.G0
Y=m.G4
if X-Y<65536{goto f
}
Z=m.G0
m.G0=Z-32
k=1
if l0==0{d=k
goto b
}
b= *_i32(a,uint32(l0))
if b==0{d=k
goto b
}
c= *_i32(a,uint32(b))
if c==0{d=k
goto b
}
l=c+700
aa= *_i32(a,uint32(c)+704)
ab= *_i32(a,uint32(aa)+4)
m.T0[ab].(func(*base.Module,int32,int32))(m,l,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+864)
ae= *_i32(a,uint32(ad)+160)
v=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,c,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if v==1{goto g
}
A= *_i32(a,uint32(b)+88)
at= *_i32(a,uint32(A)+556)
au= *_i32(a,uint32(at))
m.T0[au].(func(*base.Module,int32))(m,A)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
B= *_i32(a,uint32(c)+136)
aw= *_i32(a,uint32(B)+556)
ax= *_i32(a,uint32(aw))
m.T0[ax].(func(*base.Module,int32))(m,B)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+24)=2
p= *_i32(a,uint32(b)+52)
q= *_i32(a,uint32(c)+88)
bd= *_i64(a,uint32(q)+8)
*_i64(a,uint32(p)+8)=bd
be= *_i64(a,uint32(q))
*_i64(a,uint32(p))=be
bf= *_i64(a,uint32(q)+16)
*_i64(a,uint32(p)+16)=bf
az= *_i32(a,uint32(c)+708)
switch az{case 0,2:goto h
default:}
C= *_i32(a,uint32(b)+28)
*_i32(a,uint32(C)+4)=2
aB= *_i32(a,uint32(C))
if aB==0{goto i
}
j:e= *_i32(a,uint32(c)+720)
D= *_i32(a,uint32(b)+48)
if D==0{f=e
goto d
}
E= *_i32(a,uint32(b)+32)
if e==E{f=e
goto d
}
if uint32(e)<uint32(E){goto k
}
H=e
I=D
l:aM= *(*int32)(unsafe.Add(a,_consts[70]))
J=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,I,H*24)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+48)=J
K= *_i32(a,uint32(c)+720)
s= *_i32(a,uint32(b)+32)
if uint32(K)<=uint32(s){f=K
goto d
}
h=s*24+16
L=s
N=J
m:O=0
*_i32(a,uint32(h+N-8))=O
P= *_i32(a,uint32(b)+48)
*_u8(a,uint32(P+h))=uint8(O)
Q=L+1
R= *_i32(a,uint32(c)+720)
if uint32(Q)<uint32(R){h=h+24
L=Q
N=P
goto m
}
f=R
d: *_i32(a,uint32(b)+32)=f
aO= *_i32(a,uint32(b)+28)
*_i32(a,uint32(aO)+8)=f
if f==0{goto c
}
*_i32(a,uint32(b)+24)=3
aP=int32(*_u8(a,uint32(b)+16))
if aP&1!=0{goto n
}
aZ= *_i32(a,uint32(l0)+4)
a0= *_i32(a,uint32(aZ)+12)
*_i32(a,uint32(b)+656)=a0
c:T= *_i32(a,uint32(b)+52)
a1=int32(*_u8(a,uint32(T)+5))
if a1&16!=0{goto o
}
t=T
u=v
p:if u!=0{d=u
goto b
}
g=0
a8= *_i32(a,uint32(c)+708)
if a8!=0{d=g
goto b
}
W= *_i64(a,uint32(t)+8)
if W==0{d=g
goto b
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if U!=1{goto e
}
i= *(*int32)(unsafe.Add(a,_consts[72]))
if i==0{goto e
}
a9= *_i32(a,uint32(i))
if a9==44{goto e
}
bg= *_i64(a,uint32(i)+360)
*_i64(a,uint32(i)+360)=bg+W
e:if U==0{d=g
goto b
}
j= *_i32(a,uint32(c)+788)
if j==0{d=g
goto b
}
ba= *_i32(a,uint32(j))
if ba==44{d=g
goto b
}
bh= *_i64(a,uint32(j)+360)
bi= *_i64(a,uint32(t)+8)
*_i64(a,uint32(j)+360)=bh+bi
d=g
b:V=d
q:bb=m.G0
m.G0=bb+32
return V
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:n= *_i32(a,uint32(b)+88)
w= *_i32(a,uint32(n)+556)
o= *_i32(a,uint32(c)+136)
x= *_i32(a,uint32(o)+520)
if x!=0{goto r
}
ai= *_i32(a,uint32(w))
m.T0[ai].(func(*base.Module,int32))(m,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
s:y= *_i32(a,uint32(b)+52)
ak= *_i32(a,uint32(y)+24)
al= *_i32(a,uint32(ak))
m.T0[al].(func(*base.Module,int32))(m,y)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+52)
ao= *_i32(a,uint32(c)+88)
bc= *_i64(a,uint32(ao)+8)
*_i64(a,uint32(an)+8)=bc
ap= *_i32(a,uint32(c)+704)
aq= *_i32(a,uint32(ap))
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,l)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
z=1
*_u8(a,uint32(b)+40)=uint8(z)
*_i32(a,uint32(b)+24)=z
goto c
r:ag= *_i32(a,uint32(w)+4)
m.T0[ag].(func(*base.Module,int32,int32,int32,int32))(m,n,x,o+513,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto s
h:aA= *_i32(a,uint32(c)+720)
*_i32(a,uint32(b)+32)=aA
V=0
goto q
i:aC= *_i32(a,uint32(c)+864)
aD= *_i32(a,uint32(aC)+164)
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+28)
*_i32(a,uint32(aG))=aE
goto j
k:F=e
r=e*24
t:aH= *_i32(a,uint32(b)+48)
Fn13803(m,aH+r)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
G=F+1
aJ= *_i32(a,uint32(b)+32)
if uint32(G)<uint32(aJ){F=G
r=r+24
goto t
}
aK= *_i32(a,uint32(b)+48)
aL= *_i32(a,uint32(c)+720)
H=aL
I=aK
goto l
n:aQ= *_i32(a,uint32(b)+52)
aR=int32(*_u8(a,uint32(aQ)+4))
if aR&64==0{aX= *_i32(a,uint32(l0)+4)
aY= *_i32(a,uint32(aX)+16)
*_i32(a,uint32(b)+656)=aY
goto c
}
S=1
*_u8(a,uint32(b)+653)=uint8(S)
aS= *_i32(a,uint32(c)+704)
aT= *_i32(a,uint32(aS)+4)
m.T0[aT].(func(*base.Module,int32,int32))(m,l,S)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l0)+4)
aW= *_i32(a,uint32(aV)+12)
*_i32(a,uint32(b)+656)=aW
goto c
o:a2= *_i32(a,uint32(l0)+4)
a3= *_i32(a,uint32(a2)+156)
m.T0[a3].(func(*base.Module,int32))(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn10757(m,l0,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+52)
t=a7
u=a5
goto p
}
func Fn11315(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Y,b,l,g,Z,t,aa,u,ab,ac,n,ad,v,ae,o,af int32
var w,x,ag,ah,h,p,ai,aj,y,z,A,B,C,ak,c,al int32
var am,an,D,ao,ap,aq,E,i,ar,F,as,at,e,G,H,au int32
var av,aw,ax,ay,I,az,J,aA,aB,q,aC,K,aD,r,aE,L int32
var N,aF,aG,j,s,aH,aI,O,P,Q,R,S,aJ,d,aK,aL int32
var aM,T,aN,aO,aP,U,k,aQ,V,aR,aS,f,W,X int32
var aT,aU,aV,aW int64
Y= *_i32(a,uint32(l1)+56)
b=Y+l2<<4
l=int32(*_u8(a,uint32(b)+8))
if l==254{goto a
}
g=int32(*_u8(a,uint32(l3)+8))
if g==255{goto a
}
if base.B2i32(l!=255)&base.B2i32(g!=254)==0{goto g
}
if uint32(g)<252{goto a
}
if l==g{goto h
}
i:ay=int32(*_u8(a,uint32(b)+9))
if ay==0{goto d
}
I= *_i32(a,uint32(b))
az= *_i32(a,uint32(I))
J=az-1
*_i32(a,uint32(I))=J
if J!=0{goto d
}
aA= *_i32(a,uint32(b))
Fn13802(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
d:q= *_i32(a,uint32(l3))
aC= *_i32(a,uint32(l3)+4)
K= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=aC
*_i32(a,uint32(b))=q
if K&65280!=0{goto j
}
k:r= *_i32(a,uint32(l0)+4)
aE= *_i32(a,uint32(r)+40)
L=aE+l2<<5
N= *_i32(a,uint32(L)+12)
if 0<=N{goto l
}
m:S= *_i32(a,uint32(L)+20)
if S==0{goto a
}
aJ= *_i32(a,uint32(l0)+12)
d=S
n:aK= *_i32(a,uint32(d)+4)
if aK<0{goto o
}
aN= *_i32(a,uint32(d)+72)
aO= *_i32(a,uint32(aN))
f=aO
b:W= *_i32(a,uint32(d)+60)
X=aJ+int32(uint32(W)>>3)&536870904
aW= *_i64(a,uint32(X))
*_i64(a,uint32(X))=aW|int64(1)<<(uint(base.I64_extend_i32_u(W))%64)
if f!=0{d=f
goto n
}
a:return
g:Z=int32(*_u8(a,uint32(b)+9))
if Z==0{goto f
}
t= *_i32(a,uint32(b))
aa= *_i32(a,uint32(t))
u=aa-1
*_i32(a,uint32(t))=u
if u!=0{goto f
}
ab= *_i32(a,uint32(b))
Fn13802(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
f:n= *_i32(a,uint32(l3))
ad= *_i32(a,uint32(l3)+4)
v= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+4)=ad
*_i32(a,uint32(b))=n
if v&65280!=0{goto p
}
q:o= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(o)+40)
w=af+l2<<5
x= *_i32(a,uint32(w)+12)
if 0<=x{goto r
}
s:C= *_i32(a,uint32(w)+20)
if C==0{goto a
}
ak= *_i32(a,uint32(l0)+12)
c=C
t:al= *_i32(a,uint32(c)+4)
if al<0{goto u
}
ao= *_i32(a,uint32(c)+72)
ap= *_i32(a,uint32(ao))
e=ap
c:G= *_i32(a,uint32(c)+60)
H=ak+int32(uint32(G)>>3)&536870904
aU= *_i64(a,uint32(H))
*_i64(a,uint32(H))=aU|int64(1)<<(uint(base.I64_extend_i32_u(G))%64)
if e!=0{c=e
goto t
}
goto a
e:return
p:ae= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ae+1
goto q
r:ag= *_i32(a,uint32(l0)+8)
ah= *_i32(a,uint32(o)+36)
h=x
v:p=ah+h*36
ai= *_i32(a,uint32(p))
if l2!=ai{goto w
}
z=24
x:A=ag+int32(uint32(h)>>3)&536870904
aT= *_i64(a,uint32(A))
*_i64(a,uint32(A))=aT|int64(1)<<(uint(base.I64_extend_i32_u(h))%64)
B= *_i32(a,uint32(z+p))
if 0<=B{h=B
goto v
}
goto s
w:aj= *_i32(a,uint32(p)+4)
if aj==l2{goto y
}
y=32
z:z=y
goto x
y:y=28
goto z
A:aq= *_i32(a,uint32(c)+80)
E=D
i=0
B:ar= *_i32(a,uint32(i+aq))
if ar==l2{goto C
}
F=E-1
if F!=0{E=F
i=i+4
goto B
}
e=0
goto c
u:am= *_i32(a,uint32(o)+8)
an= *_i32(a,uint32(c)+64)
D= *_i32(a,uint32(am+an*56)+20)
if D!=0{goto A
}
e=0
goto c
C:as= *_i32(a,uint32(c)+72)
at= *_i32(a,uint32(as+i))
e=at
goto c
h:au= *_i32(a,uint32(l3))
av= *_i32(a,uint32(au)+24)
aw= *_i32(a,uint32(b))
ax= *_i32(a,uint32(aw)+24)
if av==ax{goto a
}
goto i
j:aD= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aD+1
goto k
l:aF= *_i32(a,uint32(l0)+8)
aG= *_i32(a,uint32(r)+36)
j=N
D:s=aG+j*36
aH= *_i32(a,uint32(s))
if l2!=aH{goto E
}
P=24
F:Q=aF+int32(uint32(j)>>3)&536870904
aV= *_i64(a,uint32(Q))
*_i64(a,uint32(Q))=aV|int64(1)<<(uint(base.I64_extend_i32_u(j))%64)
R= *_i32(a,uint32(P+s))
if 0<=R{j=R
goto D
}
goto m
E:aI= *_i32(a,uint32(s)+4)
if aI==l2{goto G
}
O=32
H:P=O
goto F
G:O=28
goto H
I:aP= *_i32(a,uint32(d)+80)
U=T
k=0
J:aQ= *_i32(a,uint32(k+aP))
if aQ==l2{goto K
}
V=U-1
if V!=0{U=V
k=k+4
goto J
}
f=0
goto b
o:aL= *_i32(a,uint32(r)+8)
aM= *_i32(a,uint32(d)+64)
T= *_i32(a,uint32(aL+aM*56)+20)
if T!=0{goto I
}
f=0
goto b
K:aR= *_i32(a,uint32(d)+72)
aS= *_i32(a,uint32(aR+k))
f=aS
goto b
}
func Fn11319(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ag,p,d,ah,J,ai,aj,ak,al,u,v,am,an,K,ao,e int32
var ap,L,aq,ar,as,at,w,au,av,aw,f,ax,N,ay,az,aA int32
var aB,x,aC,aD,g,aE,O,aF,aG,aH,aI,y,aJ,aK,h,aL int32
var P,aM,aN,aO,aP,z,aQ,aR,i,aS,aT,aU,Q,aV,aW,aX int32
var aY,R,aZ,a0,j,a1,S,a2,a3,a4,a5,q,l,A,r,a6 int32
var B,C,n,T,D,U,V,W,E,a7,X,Y,Z,a8,k,a9 int32
var ba,bb,bc,b,bd,aa,ab,be,s int32
var bf,o,ac,F,ad,G,t,bg int64
var c,ae,H,af,bh,I float64
ag=m.G0
p=ag-16
m.G0=p
if l2==0{goto o
}
K= -1
ao=int32(*_u8(a,uint32(l2)+8))
switch ao-1{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
default:s=K
}
e:m.G0=p+16
return s
f:s=0
goto e
g:ab= *_i32(a,uint32(aa))
be= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=be+1
goto f
o:d= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(d))
if uint32(ah)<2{goto v
}
J=Fn13279(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=J
aj=int32(*_u8(a,uint32(d)+4))
if aj&64!=0{u=J
goto h
}
ak= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ak-1
al= *_i32(a,uint32(l0))
u=al
h:v=Fn13301(m,u,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if v==0{goto w
}
an=int32(*_u8(a,uint32(v)+9))
if an!=0{aa=v
goto g
}
goto f
v:u=d
goto h
a:return 0
w:s= -1
goto e
b:bd=int32(*_u8(a,uint32(b)+9))
if bd==0{goto f
}
aa=b
goto g
u:j= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(j))
if uint32(a1)<2{goto x
}
S=Fn13279(m,j)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=S
a3=int32(*_u8(a,uint32(j)+4))
if a3&64!=0{q=S
goto i
}
a4= *_i32(a,uint32(j))
*_i32(a,uint32(j))=a4-1
a5= *_i32(a,uint32(l0))
q=a5
i:l= *_i32(a,uint32(l2))
A=int32(*_i8(a,uint32(l)+20))
if 57<A{goto d
}
r= *_i32(a,uint32(l)+16)
if A<=47{goto y
}
z:B=l+20
C=p+8
n=0
T=int32(*_u8(a,uint32(B)))
D=base.B2i32(T==45)
U=B+D
ac=int64(*_i8(a,uint32(U)))
if base.B2i32(1<uint32(r))&base.B2i32(ac==48)!=0{k=n
goto c
}
if 19<r-D{k=n
goto c
}
F=ac-48
*_i64(a,uint32(C))=F
if T==45{goto A
}
V=1
B:if r!=V{goto C
}
t=F
D:a8=int32(*_u8(a,uint32(B)))
if a8==45{goto E
}
if t<0{k=n
goto c
}
F:k=1
c:if k==0{goto d
}
bg= *_i64(a,uint32(p)+8)
a9=Fn13303(m,q,bg,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
b=a9
goto b
t:c= *_f64(a,uint32(l2))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(c)<<1){goto G
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto H
}
I=c
o=base.I64_trunc_sat_f64_s(c)
j:if base.F64_ne(I,base.F64_convert_i64_s(o))!=0{s=K
goto e
}
i= *_i32(a,uint32(l0))
aS= *_i32(a,uint32(i))
if uint32(aS)<2{goto I
}
Q=Fn13279(m,i)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=Q
aW=int32(*_u8(a,uint32(i)+4))
if aW&64!=0{goto J
}
aX= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aX-1
aY= *_i32(a,uint32(l0))
R=aY
K:aZ=Fn13303(m,R,o,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b=aZ
goto b
s:h= *_i32(a,uint32(l0))
aL= *_i32(a,uint32(h))
if uint32(aL)<2{goto L
}
P=Fn13279(m,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=P
aN=int32(*_u8(a,uint32(h)+4))
if aN&64!=0{z=P
goto k
}
aO= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aO-1
aP= *_i32(a,uint32(l0))
z=aP
k:bf= *_i64(a,uint32(l2))
aQ=Fn13303(m,z,bf,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b=aQ
goto b
r:g= *_i32(a,uint32(l0))
aE= *_i32(a,uint32(g))
if uint32(aE)<2{goto M
}
O=Fn13279(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=O
aG=int32(*_u8(a,uint32(g)+4))
if aG&64!=0{y=O
goto l
}
aH= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aH-1
aI= *_i32(a,uint32(l0))
y=aI
l:aJ=Fn13303(m,y,1,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=aJ
goto b
q:f= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(f))
if uint32(ax)<2{goto N
}
N=Fn13279(m,f)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=N
az=int32(*_u8(a,uint32(f)+4))
if az&64!=0{x=N
goto m
}
aA= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aA-1
aB= *_i32(a,uint32(l0))
x=aB
m:aC=Fn13303(m,x,0,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b=aC
goto b
p:e= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(e))
if uint32(ap)<2{goto O
}
L=Fn13279(m,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=L
ar=int32(*_u8(a,uint32(e)+4))
if ar&64!=0{w=L
goto n
}
as= *_i32(a,uint32(e))
*_i32(a,uint32(e))=as-1
at= *_i32(a,uint32(l0))
w=at
n:au= *(*int32)(unsafe.Add(a,_consts[3]))
av=Fn13286(m,w,au,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b=av
goto b
O:w=e
goto n
N:x=f
goto m
M:y=g
goto l
L:z=h
goto k
G:I=c
o=0
goto j
H:ae=float64(1.8446744073709552e+19)
H=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),ae)),c)
if base.F64_lt(H,float64(0))!=0{goto P
}
af=H
Q:bh= *_f64(a,uint32(l2))
I=bh
o=base.I64_trunc_sat_f64_u(af)
goto j
P:af=base.F64_add(H,ae)
goto Q
I:aT=Fn13303(m,i,o,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b=aT
goto b
J:R=Q
goto K
x:q=j
goto i
d:bb=Fn13286(m,q,l,l1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
b=bb
goto b
y:if A!=45{goto d
}
a6=int32(*_u8(a,uint32(l)+21))
if uint32((a6-58)&255)<246{goto d
}
goto z
A:V=2
goto B
C:W=D^ -1+r
ad=F
E=U+1
R:a7=int32(*_u8(a,uint32(E)))
X=a7-48
if 9<uint32(X&255){k=n
goto c
}
G=ad*10+base.I64_extend_i32_u(X)&255
*_i64(a,uint32(C))=G
Y=1
Z=W-Y
if Z!=0{W=Z
ad=G
E=E+Y
goto R
}
t=G
goto D
E:if t-1<0{k=n
goto c
}
*_i64(a,uint32(C))=0-t
goto F
}
func Fn11606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bz,j,k,w,bA,bB,aB,e,aC,n,H,I,J,bC,bD,aD int32
var aE,bE,bF,K,L,f,bG,N,O,P,aF,aG,aH,Q,aI,R int32
var S,bH,bI,bJ,o,T,bK,bL,U,bM,bN,aJ,aK,g,bO,aL int32
var bP,V,W,aM,aN,aO,x,aP,y,aQ,aR,bQ,p,bR,bS,X int32
var bT,bU,aS,aT,Y,bV,Z,aa,ab,aU,aV,aW,ac,aX,ad,ae int32
var bW,bX,bY,af,bZ,b0,b1,q,ag,b2,b3,ah,b4,b5,aY,aZ int32
var h,i,b6,a0,b7,ai,aj,a1,a2,a3,z,a4,A,a5,b8,a6 int32
var ak,b9,r,ca,cb,al,cc,cd,a7,a8,am,ce,an,ao,ap,a9 int32
var ba,bb,aq,bc,ar,s,as,cf,cg,at,ch,ci,bd,be,B,au int32
var cj,ck,cl,cm,t,cn,co,av,cp,cq,bf,bg,c,cr,bh,d int32
var cs,u,ct,cu,aw,cv,cw,bi,v,C,cx,bj,cy,ax,ay,bk int32
var bl,bm,D,bn,E,bo,cz,bp,cA,az,aA,bq,br,bs,F,bt int32
var G,bu,cB,bv,cC,cD,bw,cE,l,bx,by,b,cF,cG int32
_=cC
bz=m.G0
j=bz-16
m.G0=j
k= *_i32(a,uint32(l0)+16)
w=(k+28)& -8
if 32769<=uint32(w){goto A
}
aB=j-(w+15)&-16
m.G0=aB
e=aB
B: *_i32(a,uint32(e)+16)=k
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
aC=20
n=e+aC
H=l0+aC
if k!=0{goto C
}
D:bE=0
*_u8(a,uint32(n+k))=uint8(bE)
bF=0
*_u8(a,uint32(l4))=uint8(bF)
K= *(*int32)(unsafe.Add(a,_consts[73]))
L= *_i32(a,uint32(K)+260)
if L!=e{goto E
}
F:if l1==0{goto G
}
if l6==0{goto H
}
I:if l2==0{goto d
}
o=l2
J:T= *_i32(a,uint32(o)+16)
bK=int32(*_u8(a,uint32(o)+24))
if bK==8{goto K
}
if T!=0{aK=T
goto L
}
U= *_i32(a,uint32(o)+12)
if U!=0{goto M
}
N:aJ= *_i32(a,uint32(o)+32)
if aJ!=0{o=aJ
goto J
}
d:aK=0
L:g=aK
O: *_i32(a,uint32(l3)+8)=g
if g!=0{goto P
}
Q: *_i32(a,uint32(l3)+8)=l1
q: *_i32(a,uint32(l3)+4)=l1
aR=1
bQ= *_i32(a,uint32(l3)+12)
if bQ!=0{b=aR
goto a
}
if l2==0{goto e
}
p=l2
R:bR=int32(*_u8(a,uint32(p)+24))
if bR==8{goto S
}
X= *_i32(a,uint32(p)+12)
if X!=0{goto T
}
U:aS= *_i32(a,uint32(p)+32)
if aS!=0{p=aS
goto R
}
e:aT=0
V: *_i32(a,uint32(l3)+12)=aT
b=aR
a:if 32769<=uint32(w){goto W
}
r:cG= *(*int32)(unsafe.Add(a,_consts[25]))
m.G0=j+16
return b&base.B2i32(cG==0)
A:bA=Fn11462(m,w)
a=m.M
bB=m.ExcPending
if bB==0{e=bA
goto B
}
b:return 0
C:I=H
J=n
X:bC=int32(*_u8(a,uint32(I)))
bD=int32(*_u8(a,uint32(bC)+uint32(_consts[74])))
*_u8(a,uint32(J))=uint8(bD)
aD=1
aE=I+aD
if uint32(aE)<uint32(H+k){I=aE
J=J+aD
goto X
}
goto D
s:Y= *_i32(a,uint32(K)+264)
if Y!=e{goto Y
}
Z:if l1==0{goto aa
}
bY= *_i32(a,uint32(l1)+8)
if bY==0{goto ab
}
if l6==0{goto ac
}
ad:if l2==0{goto f
}
q=l2
ae:ag= *_i32(a,uint32(q)+16)
b2=int32(*_u8(a,uint32(q)+24))
if b2==8{goto af
}
if ag!=0{aZ=ag
goto ag
}
ah= *_i32(a,uint32(q)+12)
if ah!=0{goto ah
}
ai:aY= *_i32(a,uint32(q)+32)
if aY!=0{q=aY
goto ae
}
f:aZ=0
ag:h=aZ
aj: *_i32(a,uint32(l3)+8)=h
if h==0{goto t
}
i= *_i32(a,uint32(l1)+8)
if h==i{ak=i
goto u
}
b6=int32(*_u8(a,uint32(i)+16))
if b6&1!=0{goto ak
}
a3=h
al:z= *_i32(a,uint32(a3)+8)
a4=base.B2i32(z==i)
if z==i{A=a4
goto g
}
if z!=0{a3=z
goto al
}
A=a4
g:a5=A
am:if a5==0{goto t
}
b8= *_i32(a,uint32(l1)+8)
ak=b8
u: *_i32(a,uint32(l3)+4)=ak
b9= *_i32(a,uint32(l3)+12)
if b9!=0{goto h
}
if l2==0{goto i
}
r=l2
an:ca=int32(*_u8(a,uint32(r)+24))
if ca==8{goto ao
}
al= *_i32(a,uint32(r)+12)
if al!=0{goto ap
}
aq:a7= *_i32(a,uint32(r)+32)
if a7!=0{r=a7
goto an
}
i:a8=0
ar: *_i32(a,uint32(l3)+12)=a8
h:by=1
*_u8(a,uint32(l4))=uint8(by)
b=by
goto a
E:f= *_i32(a,uint32(e)+16)
bG= *_i32(a,uint32(L)+16)
if f!=bG{goto s
}
N=0
if f==N{R=N
goto v
}
O=n
P=L+20
aF=f
as:aG=int32(*_u8(a,uint32(O)))
aH=int32(*_u8(a,uint32(P)))
if aG==aH{goto at
}
R=aG-aH
v:if R!=0{goto s
}
goto F
at:Q=1
aI=aF-Q
if aI!=0{O=O+Q
P=P+Q
aF=aI
goto as
}
R=N
goto v
G:S=0
if l5==S{b=S
goto a
}
bH=Fn11471(m,8876126)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
*_i32(a,uint32(l5))=bH
b=S
goto a
H:Fn13870(m,8192,9042154,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
goto I
K:bL= *_i32(a,uint32(T)+16)
g=bL
goto O
M:bM=int32(*_u8(a,uint32(U)))
if bM!=1{goto d
}
bN= *_i32(a,uint32(U)+12)
if bN!=0{goto d
}
goto N
P:if g==l1{goto q
}
bO=int32(*_u8(a,uint32(l1)+16))
if bO&1!=0{goto au
}
aO=g
av:x= *_i32(a,uint32(aO)+8)
aP=base.B2i32(x==l1)
if x==l1{y=aP
goto j
}
if x!=0{aO=x
goto av
}
y=aP
j:aQ=y
aw:if aQ!=0{goto q
}
goto Q
au:aL= *_i32(a,uint32(g)+312)
if aL==0{goto ax
}
bP= *_i32(a,uint32(g)+328)
V=bP
W=aL-1
ay:aM= *_i32(a,uint32(V))
aN=base.B2i32(aM==l1)
if aM==l1{y=aN
goto j
}
if W!=0{V=V+4
W=W-1
goto ay
}
y=aN
goto j
ax:aQ=0
goto aw
S:bS= *_i32(a,uint32(p)+16)
aT=bS
goto V
T:bT=int32(*_u8(a,uint32(X)))
if bT!=1{goto e
}
bU= *_i32(a,uint32(X)+12)
if bU!=0{goto e
}
goto U
w:am= *_i32(a,uint32(K)+84)
if am!=e{goto az
}
aA:if l2==0{goto k
}
s=l2
aB:as= *_i32(a,uint32(s)+16)
cf=int32(*_u8(a,uint32(s)+24))
if cf==8{goto aC
}
if as!=0{be=as
goto aD
}
at= *_i32(a,uint32(s)+12)
if at!=0{goto aE
}
aF:bd= *_i32(a,uint32(s)+32)
if bd!=0{s=bd
goto aB
}
k:be=0
aD:B=be
aG:if B==0{goto aH
}
if l6==0{goto aI
}
aJ: *_i32(a,uint32(l3)+4)=B
*_i32(a,uint32(l3)+8)=B
cm= *_i32(a,uint32(l3)+12)
if cm!=0{goto h
}
if l2==0{goto l
}
t=l2
aK:cn=int32(*_u8(a,uint32(t)+24))
if cn==8{goto aL
}
av= *_i32(a,uint32(t)+12)
if av!=0{goto aM
}
aN:bf= *_i32(a,uint32(t)+32)
if bf!=0{t=bf
goto aK
}
l:bg=0
aO: *_i32(a,uint32(l3)+12)=bg
goto h
Y:bV= *_i32(a,uint32(Y)+16)
if f!=bV{goto w
}
Z=0
if f==Z{ad=Z
goto x
}
aa=n
ab=Y+20
aU=f
aP:aV=int32(*_u8(a,uint32(aa)))
aW=int32(*_u8(a,uint32(ab)))
if aV==aW{goto aQ
}
ad=aV-aW
x:if ad!=0{goto w
}
goto Z
aQ:ac=1
aX=aU-ac
if aX!=0{aa=aa+ac
ab=ab+ac
aU=aX
goto aP
}
ad=Z
goto x
aa:ae=0
if l5==ae{b=ae
goto a
}
bW=Fn11471(m,8875924)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
*_i32(a,uint32(l5))=bW
b=ae
goto a
ab:af=0
if l5==af{b=af
goto a
}
bZ=Fn11471(m,8485862)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
*_i32(a,uint32(l5))=bZ
b=af
goto a
ac:Fn13870(m,8192,9042111,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
goto ad
af:b3= *_i32(a,uint32(ag)+16)
h=b3
goto aj
ah:b4=int32(*_u8(a,uint32(ah)))
if b4!=1{goto f
}
b5= *_i32(a,uint32(ah)+12)
if b5!=0{goto f
}
goto ai
t:a6= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l3)+8)=a6
ak=a6
goto u
ak:a0= *_i32(a,uint32(h)+312)
if a0==0{goto aR
}
b7= *_i32(a,uint32(h)+328)
ai=b7
aj=a0-1
aS:a1= *_i32(a,uint32(ai))
a2=base.B2i32(a1==i)
if a1==i{A=a2
goto g
}
if aj!=0{ai=ai+4
aj=aj-1
goto aS
}
A=a2
goto g
aR:a5=0
goto am
ao:cb= *_i32(a,uint32(r)+16)
a8=cb
goto ar
ap:cc=int32(*_u8(a,uint32(al)))
if cc!=1{goto i
}
cd= *_i32(a,uint32(al)+12)
if cd!=0{goto i
}
goto aq
y:c=Fn12028(m,l0)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
if c!=0{goto aT
}
if l5==0{goto aU
}
*_i32(a,uint32(j)+4)=H
*_i32(a,uint32(j))=k
bv=0
cC=Fn13850(m,l5,bv,9002849,j)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
b=bv
goto a
az:ce= *_i32(a,uint32(am)+16)
if f!=ce{goto y
}
an=0
if f==an{ar=an
goto z
}
ao=n
ap=am+20
a9=f
aV:ba=int32(*_u8(a,uint32(ao)))
bb=int32(*_u8(a,uint32(ap)))
if ba==bb{goto aW
}
ar=ba-bb
z:if ar!=0{goto y
}
goto aA
aW:aq=1
bc=a9-aq
if bc!=0{ao=ao+aq
ap=ap+aq
a9=bc
goto aV
}
ar=an
goto z
aC:cg= *_i32(a,uint32(as)+16)
B=cg
goto aG
aE:ch=int32(*_u8(a,uint32(at)))
if ch!=1{goto k
}
ci= *_i32(a,uint32(at)+12)
if ci!=0{goto k
}
goto aF
aH:au=0
if l5==au{b=au
goto a
}
cj=Fn11471(m,8876276)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
*_i32(a,uint32(l5))=cj
b=au
goto a
aI:Fn13870(m,8192,9042195,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto b
}
goto aJ
aL:co= *_i32(a,uint32(t)+16)
bg=co
goto aO
aM:cp=int32(*_u8(a,uint32(av)))
if cp!=1{goto l
}
cq= *_i32(a,uint32(av)+12)
if cq!=0{goto l
}
goto aN
c:bx=1
*_u8(a,uint32(l4))=uint8(bx)
*_i32(a,uint32(l3)+8)=l
b=bx
goto a
m:bw= *_i32(a,uint32(l3)+12)
if bw==0{l=c
goto c
}
cE= *_i32(a,uint32(bw)+16)
l=cE
goto c
aT:if l2!=0{goto aX
}
aY: *_i32(a,uint32(l3)+4)=c
goto m
aZ:d= *_i32(a,uint32(bh)+12)
*_i32(a,uint32(l3)+4)=c
if d==0{goto m
}
cs= *_i32(a,uint32(l3)+12)
if cs!=0{goto m
}
if l2==0{goto n
}
u=l2
a0:ct=int32(*_u8(a,uint32(u)+24))
if ct==8{goto a1
}
aw= *_i32(a,uint32(u)+12)
if aw!=0{goto a2
}
a3:bi= *_i32(a,uint32(u)+32)
if bi!=0{u=bi
goto a0
}
n:v=0
a4:if v==0{l=c
goto c
}
C= *_i32(a,uint32(v)+16)
if d!=C{goto a5
}
a6:if d!=c{goto a7
}
a8: *_i32(a,uint32(l3)+12)=v
cB= *_i32(a,uint32(v)+16)
l=cB
goto c
aX:bh= *_i32(a,uint32(l2)+12)
if bh!=0{goto aZ
}
goto aY
a1:cu= *_i32(a,uint32(u)+16)
v=cu
goto a4
a2:cv=int32(*_u8(a,uint32(aw)))
if cv!=1{goto n
}
cw= *_i32(a,uint32(aw)+12)
if cw!=0{goto n
}
goto a3
a5:cx=int32(*_u8(a,uint32(d)+16))
if cx&1!=0{goto a9
}
bm=C
ba:D= *_i32(a,uint32(bm)+8)
bn=base.B2i32(D==d)
if D==d{E=bn
goto o
}
if D!=0{bm=D
goto ba
}
E=bn
o:bo=E
bb:if bo==0{l=c
goto c
}
goto a6
a9:bj= *_i32(a,uint32(C)+312)
if bj==0{goto bc
}
cy= *_i32(a,uint32(C)+328)
ax=cy
ay=bj-1
bd:bk= *_i32(a,uint32(ax))
bl=base.B2i32(bk==d)
if bk==d{E=bl
goto o
}
if ay!=0{ax=ax+4
ay=ay-1
goto bd
}
E=bl
goto o
bc:bo=0
goto bb
a7:cz=int32(*_u8(a,uint32(c)+16))
if cz&1!=0{goto be
}
bs=d
bf:F= *_i32(a,uint32(bs)+8)
bt=base.B2i32(F==c)
if F==c{G=bt
goto p
}
if F!=0{bs=F
goto bf
}
G=bt
p:bu=G
bg:if bu==0{l=c
goto c
}
goto a8
be:bp= *_i32(a,uint32(d)+312)
if bp==0{goto bh
}
cA= *_i32(a,uint32(d)+328)
az=cA
aA=bp-1
bi:bq= *_i32(a,uint32(az))
br=base.B2i32(bq==c)
if bq==c{G=br
goto p
}
if aA!=0{az=az+4
aA=aA-1
goto bi
}
G=br
goto p
bh:bu=0
goto bg
aU:b=0
goto a
W:Fn11415(m,e)
a=m.M
cF=m.ExcPending
if cF!=0{goto b
}
goto r
goto r
}
func Fn11917(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var Q,c,e,i,n,R,S,u,T,v,j,U,V,W,X,Y int32
var Z,w,x,aa,ab,f,o,p,ac,ad,y,ae,z,d,af,ag int32
var ah,A,B,C,ai,aj,ak,al,D,am,an,ao,b,ap,aq,ar int32
var as,at,au,av,E,aw,ax,F,ay,az,G,aA,k,aB,H,g int32
var h,q,I,J,K,r,aC,L,aD,aE,aF,aG,N,aH,aI,aJ int32
var O,P,aK,aL,l,aM,aN,aO,s,t int32
var aP,aQ,aR int64
_=ay
Q=m.G0
c=Q-32
m.G0=c
aP= *(*int64)(unsafe.Add(a,_consts[75]))
if 0<=aP{goto g
}
if l3!=0{goto b
}
aF=int32(*_u8(a,uint32(l2)+4))
if aF&64!=0{goto b
}
aG= *_i32(a,uint32(l2))
N=aG-1
*_i32(a,uint32(l2))=N
if N!=0{goto b
}
Fn11415(m,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b: *_i32(a,uint32(l0)+16)=3
aI=1
*_u8(a,uint32(l0))=uint8(aI)
c:m.G0=c+32
return
d:P= *_i32(a,uint32(l0)+8)
aK=int32(*_u8(a,uint32(l0)+16))
if aK!=6{s=P
goto e
}
aL= *(*int32)(unsafe.Add(a,_consts[79]))
l=m.T0[aL].(func(*base.Module,int32)int32)(m,P)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+8)=l
aN=int32(*_u8(a,uint32(l)+4))
if aN&64==0{s=l
goto e
}
aO=0
*_u8(a,uint32(l0)+17)=uint8(aO)
s=l
e:aR= *_i64(a,uint32(l0)+12)
t=O+h<<4
*_i32(a,uint32(t)+12)=0
*_i64(a,uint32(t)+4)=aR
*_i32(a,uint32(t))=s
*_i32(a,uint32(k)+12)=h
goto c
h:aJ= *_i32(a,uint32(g)+124)
O=aJ
goto d
g:e= *(*int32)(unsafe.Add(a,_consts[76]))
i= *_i32(a,uint32(e)+64)
*_i32(a,uint32(e)+64)=i+1
n= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(i)<uint32(n){goto i
}
*(*int32)(unsafe.Add(a,_consts[77]))=n<<2
S= *_i32(a,uint32(e)+68)
u=Fn11463(m,S,n*112)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(e)+68)=u
v=u
j:j=v+i*28
*_i32(a,uint32(j)+24)=151
*_i64(a,uint32(j)+4)= -1
*_i64(a,uint32(j)+12)=4294967295
U= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(j)+20)=U
if l3==0{goto f
}
V=int32(*_u8(a,uint32(l3)))
if V!=1{goto k
}
l:X=1
*_u8(a,uint32(c)+8)=uint8(X)
*_i32(a,uint32(c)+16)=l2
Y=int32(*_u8(a,uint32(l2)+4))
if Y&64!=0{goto m
}
Z= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=Z+1
w=262
n: *_i32(a,uint32(c)+24)=w
x=0
aa=Fn11847(m,x,61,x,c+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
A=aa
o:B= *(*int32)(unsafe.Add(a,_consts[76]))
C= *_i32(a,uint32(B)+56)
*_i32(a,uint32(B)+56)=C+4
*_i32(a,uint32(A)+12)=C
ai= *_i32(a,uint32(l1)+8)
if ai==1{goto p
}
F=l1
q:ay=Fn11918(m,l0,F,l3,l4,l5)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[76]))
aA= *_i32(a,uint32(G)+68)
k=aA+i*28
aB= *_i32(a,uint32(G)+64)
*_i32(a,uint32(k)+8)=aB
H=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(k)+27)=uint8(H)
if H==1{goto r
}
aE= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(k)+12)=aE
goto c
i:R= *_i32(a,uint32(e)+68)
v=R
goto j
a:return
f:f= *(*int32)(unsafe.Add(a,_consts[76]))
o= *_i32(a,uint32(f)+64)
*_i32(a,uint32(f)+64)=o+1
p= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(o)<uint32(p){goto s
}
*(*int32)(unsafe.Add(a,_consts[77]))=p<<2
ad= *_i32(a,uint32(f)+68)
y=Fn11463(m,ad,p*112)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(f)+68)=y
z=y
t:d=z+o*28
*_i64(a,uint32(d)+4)= -1
*_i32(a,uint32(d)+24)=65605
*_i64(a,uint32(d)+12)=4294967295
af= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(d)+20)=af
ag=Fn11920(m,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(d)+8)=ag
A=d
goto o
k:W=int32(*_u8(a,uint32(l3)+7))
if W&2==0{goto f
}
goto l
m:w=6
goto n
s:ac= *_i32(a,uint32(f)+68)
z=ac
goto t
p:aj= *_i32(a,uint32(l1)+12)
ak=Fn11673(m,9560428,aj,9560404)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=Fn11649(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l1)+12)
ao=int32(*_u16(a,uint32(an)))
if ao==549{goto u
}
E=D
v:aw=Fn11664(m,l1,E)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
F=aw
goto q
u:b=Fn11437(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+16)=11
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
aq=0
*_u8(a,uint32(b)+31)=uint8(aq)
aQ= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(b)+20)=aQ
ar= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(b)+27)=ar
as=Fn11649(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn11653(m,549,as,D)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
E=au
goto v
r:g= *(*int32)(unsafe.Add(a,_consts[76]))
h= *_i32(a,uint32(g)+116)
*_i32(a,uint32(g)+116)=h+1
q= *(*int32)(unsafe.Add(a,_consts[82]))
if uint32(h)<uint32(q){goto h
}
I=q
J=q<<4
w:K=J+256
r=I+16
if uint32(r)<=uint32(h){I=r
J=K
goto w
}
*(*int32)(unsafe.Add(a,_consts[82]))=r
aC= *_i32(a,uint32(g)+124)
L=Fn11463(m,aC,K)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(g)+124)=L
O=L
goto d
}
func Fn11926(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var am,f,an,ao,ap,b,aq,D,o,ar,E,p,F,k,l,G int32
var as,at,H,q,I,r,n,d,au,av,J,s,aw,ax,ay,az int32
var e,t,u,aA,aB,K,aC,L,c,aD,aE,N,aF,aG,O,P int32
var Q,R,aH,g,h,v,S,T,U,w,aI,V,aJ,aK,W,aL int32
var X,aM,aN,x,Y,Z,aa,aO,aP,ab,aQ,aR,aS,aT,aU,ac int32
var y,aV,aW,aX,aY,ad,i,j,z,ae,af,ag,A,aZ,ah,a0 int32
var a1,a2,ai,a3,aj,a4,a5,B,ak int32
var al,a6,a7,C,a8 int64
_=a6
am=m.G0
f=am-32
m.G0=f
an=int32(*_u16(a,uint32(l0)))
if an!=64{goto b
}
ao=int32(*_u8(a,uint32(l0)+16))
if ao!=6{goto b
}
ap= *_i32(a,uint32(l0)+8)
b=Fn13712(m,ap,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[83]))
al= *_i64(a,uint32(b)+8)
if al==0{goto i
}
C=al
j:o= *_i32(a,uint32(D)+16)
ar= *_i32(a,uint32(D)+12)
E= *_i32(a,uint32(o+(ar|base.I32_wrap_i64(C))<<2))
if E== -1{goto k
}
p=E+o
F= *_i32(a,uint32(p)+24)
if F==b{r=p
goto e
}
k=p
l=F
l:a8= *_i64(a,uint32(k)+16)
if a8!=C{goto d
}
if l==0{goto d
}
G= *_i32(a,uint32(l)+16)
as= *_i32(a,uint32(b)+16)
if G!=as{goto d
}
at=Fn37983(m,l+20,b+20,G)
a=m.M
if at==0{r=k
goto e
}
d:H= *_i32(a,uint32(k)+12)
if H== -1{goto m
}
q=H+o
I= *_i32(a,uint32(q)+24)
if I!=b{k=q
l=I
goto l
}
r=q
e:n=r
f:if n==0{goto c
}
d= *_i32(a,uint32(n))
au=int32(*_u8(a,uint32(d)))
if au!=1{goto n
}
ay=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if ay&8!=0{goto c
}
az= *(*int32)(unsafe.Add(a,_consts[76]))
e=az
g:t= *_i32(a,uint32(e)+64)
*_i32(a,uint32(e)+64)=t+1
u= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(t)<uint32(u){goto o
}
*(*int32)(unsafe.Add(a,_consts[77]))=u<<2
aB= *_i32(a,uint32(e)+68)
K=Fn11463(m,aB,u*112)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(e)+68)=K
L=K
p:c=L+t*28
*_i32(a,uint32(c)+4)= -1
*_i32(a,uint32(c)+24)=61
*_i64(a,uint32(c)+8)= -1
*_i32(a,uint32(c)+16)=l1
aD= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(c)+20)=aD
aE= *_i32(a,uint32(d)+44)
N=l1+aE+3
aF=int32(*_u8(a,uint32(d)))
if aF!=1{goto q
}
Q=N
r: *_i32(a,uint32(c)+4)=Q<<4
R=1
*_u8(a,uint32(c)+26)=uint8(R)
aH= *_i32(a,uint32(b)+4)
g= *(*int32)(unsafe.Add(a,_consts[76]))
h= *_i32(a,uint32(g)+116)
*_i32(a,uint32(g)+116)=h+R
v= *(*int32)(unsafe.Add(a,_consts[82]))
if uint32(v)<=uint32(h){goto s
}
aK= *_i32(a,uint32(g)+124)
W=aK
t:aL= *(*int32)(unsafe.Add(a,_consts[79]))
X=m.T0[aL].(func(*base.Module,int32)int32)(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(X)+4)
x=W+h<<4
*_i32(a,uint32(x)+12)=0
*_i32(a,uint32(x))=X
if aN&64|aH&64!=0{goto u
}
Y=262
v: *_i32(a,uint32(x)+8)=Y
*_i32(a,uint32(c)+8)=h
Z= *(*int32)(unsafe.Add(a,_consts[76]))
aa= *_i32(a,uint32(Z)+56)
*_i32(a,uint32(Z)+56)=aa+4
*_i32(a,uint32(c)+12)=aa
w:m.G0=f+32
return
b:aR= *(*int32)(unsafe.Add(a,_consts[85]))
if uint32(aR)<uint32(f){goto x
}
Fn11863(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
c:aO=int32(*_u8(a,uint32(b)+4))
if aO&64!=0{goto b
}
aP= *_i32(a,uint32(b))
ab=aP-1
*_i32(a,uint32(b))=ab
if ab!=0{goto b
}
Fn11415(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
i:a6=Fn13772(m,b)
a=m.M
a7= *_i64(a,uint32(b)+8)
C=a7
goto j
k:n=0
goto f
m:n=0
goto f
n:av=int32(*_u8(a,uint32(d)+7))
if av&2==0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[84]))
if J&512!=0{goto c
}
s= *(*int32)(unsafe.Add(a,_consts[76]))
if J&8192==0{e=s
goto g
}
aw= *_i32(a,uint32(d)+104)
ax= *_i32(a,uint32(s)+104)
if aw==ax{e=s
goto g
}
goto c
o:aA= *_i32(a,uint32(e)+68)
L=aA
goto p
q:aG= *_i32(a,uint32(d)+60)
O= *_i32(a,uint32(d)+20)
if uint32(O)<uint32(l1){goto y
}
P=l1
z:Q=aG+N-P
goto r
y:P=O
goto z
s:S=v
T=v<<4
A:U=T+256
w=S+16
if uint32(w)<=uint32(h){S=w
T=U
goto A
}
*(*int32)(unsafe.Add(a,_consts[82]))=w
aI= *_i32(a,uint32(g)+124)
V=Fn11463(m,aI,U)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(g)+124)=V
W=V
goto t
u:Y=6
goto v
h:a3= *(*int32)(unsafe.Add(a,_consts[79]))
aj=m.T0[a3].(func(*base.Module,int32)int32)(m,l2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(aj)+4)
B=ai+j<<4
*_i32(a,uint32(B)+12)=0
*_i32(a,uint32(B))=aj
if a5&64!=0{goto B
}
ak=ad
C: *_i32(a,uint32(B)+8)=ak
*_i32(a,uint32(y)+16)=l1
*_i32(a,uint32(y)+4)=j
goto w
D:a2= *_i32(a,uint32(i)+124)
ai=a2
goto h
x:aS= *(*int32)(unsafe.Add(a,_consts[86]))
Fn11891(m,f+8,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn11892(m,aS,f+8,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
ac=0
y=Fn11847(m,ac,118,ac,f+8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=1
*_u8(a,uint32(y)+25)=uint8(aW)
aX=int32(*_u8(a,uint32(l2)+4))
if aX&64==0{goto E
}
ad=6
F:i= *(*int32)(unsafe.Add(a,_consts[76]))
j= *_i32(a,uint32(i)+116)
*_i32(a,uint32(i)+116)=j+1
z= *(*int32)(unsafe.Add(a,_consts[82]))
if uint32(j)<uint32(z){goto D
}
ae=z
af=z<<4
G:ag=af+256
A=ae+16
if uint32(A)<=uint32(j){ae=A
af=ag
goto G
}
*(*int32)(unsafe.Add(a,_consts[82]))=A
aZ= *_i32(a,uint32(i)+124)
ah=Fn11463(m,aZ,ag)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(i)+124)=ah
ai=ah
goto h
E:aY= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=aY+1
ad=262
goto F
B:ak=6
goto C
}
func Fn12400(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,d,U,v,V,W,X,w,Y,x,y,z,A,Z,aa,ab int32
var k,ac,B,ad,C,ae,af,ag,ah,ai,b,D,f,aj,E,ak int32
var l,al,am,an,ao,ap,n,aq,ar,as,o,at,F,au,G,av int32
var aw,ax,ay,az,H,aA,j,aB,aC,p,aD,aE,h,aF,aG,aH int32
var aI,c,aJ,aK,aL,aM,i,aN,aO,I,aP,q,J,aQ,aR,g int32
var aS,r,aT,aU,s,K,aV,e,aW,L,aX,N,aY,O,aZ,P int32
var Q,a0,a1,a2,t,a3,R,a4,S,a5,a6,a7,u int32
var a8 int64
T=m.G0
d=T-16
m.G0=d
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(d)+8)=0
U= *_i32(a,uint32(l1)+16)
v=U& -2
V=int32(*_u8(a,uint32(l1)+25))
if V!=1{goto e
}
W=int32(*_u8(a,uint32(l1)+26))
switch W{case 0:goto p
case 1:goto i
default:}
e:z=d+12
A=Fn12088(m,z,v,1,l1,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if A!=0{b=A
D=z
goto j
}
aa=int32(*_u8(a,uint32(l1)+53))
if aa&6==0{goto f
}
ab= *_i32(a,uint32(l1)+32)
k=l0+ab
ac=int32(*_u8(a,uint32(k)+9))
if ac==0{goto f
}
B= *_i32(a,uint32(k))
ad= *_i32(a,uint32(B))
C=ad-1
*_i32(a,uint32(B))=C
if C!=0{goto f
}
ae= *_i32(a,uint32(k))
Fn13802(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f:ag=int32(*_u8(a,uint32(l1)+27))
if ag&6!=0{goto q
}
r:ai= *_i32(a,uint32(l0))
u=ai
k:m.G0=d+16
return u
j:f= *_i32(a,uint32(D))
aj=int32(*_u8(a,uint32(f)+5))
if aj&28==0{goto l
}
E= *(*int32)(unsafe.Add(a,_consts[87]))
if E==0{goto s
}
l=E
t:al= *_i32(a,uint32(f)+20)
if l==al{goto u
}
am=int32(*_u8(a,uint32(f)+5))
if am&8==0{goto v
}
an= *_i32(a,uint32(f)+32)
ao= *_i32(a,uint32(an)+20)
ap=Fn13547(m,ao,l)
a=m.M
n=ap
m:if n!=0{goto l
}
Fn12056(m,f,8411317)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=int32(*_u8(a,uint32(l1)+53))
if ar&6==0{goto g
}
as= *_i32(a,uint32(l1)+32)
o=l0+as
at=int32(*_u8(a,uint32(o)+9))
if at==0{goto g
}
F= *_i32(a,uint32(o))
au= *_i32(a,uint32(F))
G=au-1
*_i32(a,uint32(F))=G
if G!=0{goto g
}
av= *_i32(a,uint32(o))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
g:ax=int32(*_u8(a,uint32(l1)+27))
if ax&6!=0{goto w
}
x:az= *_i32(a,uint32(l0))
u=az
goto k
i:Y= *_i32(a,uint32(l0)+40)
x=Y+v
y= *_i32(a,uint32(x+4))
if y==0{goto e
}
b=y
D=x+8
goto j
p:X= *_i32(a,uint32(l1)+8)
w=1
if uint32(w)<uint32(X&15-w){goto e
}
goto i
a:return 0
q:ah= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ah)+8)=0
goto r
l:H= *_i32(a,uint32(l1)+32)
aA=int32(*_u8(a,uint32(l1)+53))
if aA==8{goto y
}
p=l0+H
aD=int32(*_u8(a,uint32(p)+8))
if aD!=12{h=p
goto n
}
aE= *_i32(a,uint32(p))
h=aE
n:aF=int32(*_u8(a,uint32(l1)+16))
if aF&1==0{c=h
goto b
}
aG=int32(*_u8(a,uint32(h)+8))
if aG==10{c=h
goto b
}
aH=Fn12370(m,b,h,d+8,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{g=b
goto c
}
g=28089048
c:aS=int32(*_u8(a,uint32(l1)+27))
if aS==0{goto o
}
r= *_i32(a,uint32(g))
aT= *_i32(a,uint32(g)+4)
aU= *_i32(a,uint32(l1)+12)
s=l0+aU
K= *_i32(a,uint32(g)+8)
*_i32(a,uint32(s)+8)=K
*_i32(a,uint32(s)+4)=aT
*_i32(a,uint32(s))=r
if K&65280==0{goto o
}
aV= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aV+1
o:e= *_i32(a,uint32(d)+8)
if e==0{goto d
}
aW= *_i32(a,uint32(e))
L=aW-1
*_i32(a,uint32(e))=L
if L==0{goto z
}
N= *_i32(a,uint32(e)+4)
if N==26{goto A
}
P=e
Q=N
B:if Q&-1008!=0{goto d
}
Fn13207(m,P)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
d:a1=int32(*_u8(a,uint32(l1)+53))
if a1&6==0{goto h
}
a2= *_i32(a,uint32(l1)+32)
t=l0+a2
a3=int32(*_u8(a,uint32(t)+9))
if a3==0{goto h
}
R= *_i32(a,uint32(t))
a4= *_i32(a,uint32(R))
S=a4-1
*_i32(a,uint32(R))=S
if S!=0{goto h
}
a5= *_i32(a,uint32(t))
Fn13802(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
h:a7= *_i32(a,uint32(l0))
u=a7+56
goto k
s:ak=Fn12017(m)
a=m.M
l=ak
goto t
u:n=1
goto m
v:n=0
goto m
w:ay= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ay)+8)=0
goto x
b:aJ= *_i32(a,uint32(f)+28)
if aJ&33554431!=0{goto C
}
aM=int32(*_u8(a,uint32(c)+8))
if aM!=10{goto D
}
if c==b{g=b
goto c
}
I= *_i32(a,uint32(c))
aP= *_i32(a,uint32(I))
q=I
J=aP+1
E: *_i32(a,uint32(q))=J
aQ=int32(*_u8(a,uint32(b)+9))
if aQ!=0{goto F
}
G: *_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=q
g=b
goto c
y:j=l0+H
aB=int32(*_u8(a,uint32(j)+8))
if aB!=0{c=j
goto b
}
*_i32(a,uint32(j)+8)=1
aC=int32(*_u8(a,uint32(l1)+53))
if aC==4{h=j
goto n
}
c=j
goto b
C:aK=Fn12401(m,f,b,c,d+8,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
g=aK
goto c
D:i=Fn11437(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i64(a,uint32(i))=111669149697
a8= *_i64(a,uint32(c))
aO= *_i32(a,uint32(c)+8)
*_i32(a,uint32(i)+24)=0
*_i32(a,uint32(i)+16)=aO
*_i64(a,uint32(i)+8)=a8
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=i
q=i
J=2
goto E
F:aR= *_i32(a,uint32(b))
*_i32(a,uint32(d)+8)=aR
goto G
z:Fn13802(m,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto d
A:aY=int32(*_u8(a,uint32(e)+17))
if aY&2==0{goto d
}
O= *_i32(a,uint32(e)+8)
aZ= *_i32(a,uint32(O)+4)
P=O
Q=aZ
goto B
}
func Fn12788(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aM,k,aN,i,aO,o,aP,b,T,U,aQ,aR,V,aS,W,aT int32
var X,Y,p,aU,Z,w,x,c,y,q,aV,z,A,l,aa,B int32
var ab,ac,ad,C,aW,ae,af,ag,aX,j,ah,aY,aZ,ai,a0,aj int32
var a1,ak,al,r,a2,am,D,E,a3,a4,a5,F,a6,an,G,ao int32
var s,t,ap,a7,a8,aq,H,ar,I,J,g,as,a9,K,at,ba int32
var bb,d,au,bc,av,aw,L,bd,be,bf,bg,bh,bi,bj,bk,bl int32
var f,bm,bn,bo,bp,bq,br,e,bs,N,bt,ax,bu,ay,bv,bw int32
var bx,O,by,az,bz,aA,bA,bB,bC,bD,aB,bE,aC,bF,bG,aD int32
var aE,bH,bI,bJ,aF,aG,bK,aH,bL,bM,h int32
var n,bN,bO,aI,P,aJ,Q,u,v,bP,bQ,aK,bR,bS,R,bT int64
var bU,bV int64
var S,bW,aL float64
_,_,_=bF,bI,bR
aM=m.G0
k=aM-16
m.G0=k
*_i32(a,uint32(l0))=l1
aN= *_i32(a,uint32(l1)+8)
i=l0+aN
aO= *_i32(a,uint32(l1)+4)
o=l0+aO
aP=int32(*_u8(a,uint32(o)+8))
if aP==7{goto u
}
bn=int32(*_u8(a,uint32(l1)+16))
if bn&1==0{goto v
}
bq=Fn12784(m,o,i,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
e=bq
b:bs= *_i32(a,uint32(l1)+8)
N=l0+bs
bt=int32(*_u8(a,uint32(N)+9))
if bt==0{goto l
}
ax= *_i32(a,uint32(N))
bu= *_i32(a,uint32(ax))
ay=bu-1
*_i32(a,uint32(ax))=ay
if ay!=0{goto l
}
bv= *_i32(a,uint32(N))
Fn13802(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
l:bx= *_i32(a,uint32(l1)+4)
O=l0+bx
by=int32(*_u8(a,uint32(O)+9))
if by==0{goto m
}
az= *_i32(a,uint32(O))
bz= *_i32(a,uint32(az))
aA=bz-1
*_i32(a,uint32(az))=aA
if aA!=0{goto m
}
bA= *_i32(a,uint32(O))
Fn13802(m,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
m:bC= *(*int32)(unsafe.Add(a,_consts[25]))
if bC!=0{goto w
}
aB=int32(*_u8(a,uint32(l1)+27))
if aB!=18{goto x
}
if e!=0{goto y
}
bF=27830836
bG= *(*int32)(unsafe.Add(a,_consts[88]))
aD=bG-1
*(*int32)(unsafe.Add(a,_consts[88]))=aD
aE= *_i32(a,uint32(l1)+36)
if aD==0{goto z
}
A:bH=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if bH==1{aH=aE
goto n
}
h=aE
d:m.G0=k+16
return h
u:b= *_i32(a,uint32(o))
T=int32(*_u8(a,uint32(i)+8))
if T!=6{goto B
}
c= *_i32(a,uint32(i))
y=int32(*_i8(a,uint32(c)+20))
if 57<y{goto f
}
q= *_i32(a,uint32(c)+16)
if y<=47{goto C
}
D:z=c+20
A=k+8
l=0
aa=int32(*_u8(a,uint32(z)))
B=base.B2i32(aa==45)
ab=z+B
aI=int64(*_i8(a,uint32(ab)))
if base.B2i32(1<uint32(q))&base.B2i32(aI==48)!=0{j=l
goto e
}
if 19<q-B{j=l
goto e
}
P=aI-48
*_i64(a,uint32(A))=P
if aa==45{goto E
}
ac=1
F:if q!=ac{goto G
}
u=P
H:aX=int32(*_u8(a,uint32(z)))
if aX==45{goto I
}
if u<0{j=l
goto e
}
J:j=1
e:if j==0{goto f
}
v= *_i64(a,uint32(k)+8)
ah=0
aY=int32(*_u8(a,uint32(b)+8))
if aY&4!=0{goto K
}
aj= *_i32(a,uint32(b)+16)
a1= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(aj+(a1|base.I32_wrap_i64(v))<<2))
if ak== -1{D=ah
goto h
}
al=ak
L:r=al+aj
bQ= *_i64(a,uint32(r)+16)
if bQ!=v{goto o
}
a2= *_i32(a,uint32(r)+24)
if a2!=0{goto o
}
E=r
p:g=E
i:as=1
a9=int32(*_u8(a,uint32(l1)+16))
if a9&as==0{goto M
}
if g==0{e=as
goto b
}
d=g
N:au=int32(*_u8(a,uint32(d)+8))
if au!=10{goto O
}
bm= *_i32(a,uint32(d))
d=bm+8
goto N
f:aK= *_i64(a,uint32(c)+8)
if aK==0{goto P
}
R=aK
Q:F= *_i32(a,uint32(b)+16)
a6= *_i32(a,uint32(b)+12)
an= *_i32(a,uint32(F+(a6|base.I32_wrap_i64(R))<<2))
if an== -1{goto R
}
G=an+F
ao= *_i32(a,uint32(G)+24)
if ao==c{I=G
goto q
}
s=G
t=ao
S:bT= *_i64(a,uint32(s)+16)
if bT!=R{goto j
}
if t==0{goto j
}
ap= *_i32(a,uint32(t)+16)
a7= *_i32(a,uint32(c)+16)
if ap!=a7{goto j
}
a8=Fn37983(m,t+20,c+20,ap)
a=m.M
if a8==0{I=s
goto q
}
j:aq= *_i32(a,uint32(s)+12)
if aq== -1{goto T
}
H=aq+F
ar= *_i32(a,uint32(H)+24)
if ar!=c{s=H
t=ar
goto S
}
I=H
q:J=I
r:g=J
goto i
U:a3=Fn12782(m,b,i,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[25]))
if a5==0{g=a3
goto i
}
e=0
goto b
B:if T!=4{goto U
}
n= *_i64(a,uint32(i))
*_i64(a,uint32(k)+8)=n
U=0
aQ=int32(*_u8(a,uint32(b)+8))
if aQ&4!=0{goto V
}
W= *_i32(a,uint32(b)+16)
aT= *_i32(a,uint32(b)+12)
X= *_i32(a,uint32(W+(aT|base.I32_wrap_i64(n))<<2))
if X== -1{w=U
goto k
}
Y=X
W:p=Y+W
bO= *_i64(a,uint32(p)+16)
if bO!=n{goto s
}
aU= *_i32(a,uint32(p)+24)
if aU!=0{goto s
}
x=p
t:g=x
goto i
k:x=w
goto t
V:bN=int64(*_u32(a,uint32(b)+20))
if uint64(n)<uint64(bN){goto X
}
Y:x=0
goto t
X:aR= *_i32(a,uint32(b)+16)
V=aR+base.I32_wrap_i64(n)<<4
aS=int32(*_u8(a,uint32(V)+8))
if aS!=0{w=V
goto k
}
goto Y
Z:w=U
goto k
s:Z= *_i32(a,uint32(p)+12)
if Z!= -1{Y=Z
goto W
}
goto Z
C:if y!=45{goto f
}
aV=int32(*_u8(a,uint32(c)+21))
if uint32((aV-58)&255)<246{goto f
}
goto D
E:ac=2
goto F
G:ad=B^ -1+q
aJ=P
C=ab+1
aa:aW=int32(*_u8(a,uint32(C)))
ae=aW-48
if 9<uint32(ae&255){j=l
goto e
}
Q=aJ*10+base.I64_extend_i32_u(ae)&255
*_i64(a,uint32(A))=Q
af=1
ag=ad-af
if ag!=0{ad=ag
aJ=Q
C=C+af
goto aa
}
u=Q
goto H
I:if u-1<0{j=l
goto e
}
*_i64(a,uint32(A))=0-u
goto J
h:E=D
goto p
K:bP=int64(*_u32(a,uint32(b)+20))
if uint64(v)<uint64(bP){goto ab
}
ac:E=0
goto p
ab:aZ= *_i32(a,uint32(b)+16)
ai=aZ+base.I32_wrap_i64(v)<<4
a0=int32(*_u8(a,uint32(ai)+8))
if a0!=0{D=ai
goto h
}
goto ac
ad:D=ah
goto h
o:am= *_i32(a,uint32(r)+12)
if am!= -1{al=am
goto L
}
goto ad
a:return 0
P:bR=Fn13772(m,c)
a=m.M
bS= *_i64(a,uint32(c)+8)
R=bS
goto Q
R:J=0
goto r
T:J=0
goto r
M:K=0
if g==K{e=K
goto b
}
at=int32(*_u8(a,uint32(g)+8))
if uint32(at)<2{e=K
goto b
}
if at!=10{e=1
goto b
}
ba= *_i32(a,uint32(g))
bb=int32(*_u8(a,uint32(ba)+16))
e=base.B2i32(bb!=1)
goto b
O:switch au-3{case 0:goto g
case 1:goto ae
case 2:goto af
case 3:goto ag
case 4:goto ah
case 5:goto ai
case 6:goto aj
default:}
ak:f=0
c:e=f^1
goto b
aj:bl= *_i32(a,uint32(d))
bV= *_i64(a,uint32(bl)+8)
f=base.B2i32(bV!=0)
goto c
ai:bg= *_i32(a,uint32(d))
bh= *_i32(a,uint32(bg)+20)
bi= *_i32(a,uint32(bh)+72)
if bi==3658{goto al
}
bj=Fn13669(m,d)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
f=bj
goto c
ah:be= *_i32(a,uint32(d))
bf= *_i32(a,uint32(be)+24)
f=base.B2i32(bf!=0)
goto c
g:f=1
goto c
ag:av= *_i32(a,uint32(d))
aw= *_i32(a,uint32(av)+16)
if 1<uint32(aw){goto g
}
L=0
if aw==L{f=L
goto c
}
bd=int32(*_u8(a,uint32(av)+20))
if bd==48{f=L
goto c
}
goto g
af:S= *_f64(a,uint32(d))
if base.F64_ne(S,S)!=0{goto am
}
aL=S
an:if base.F64_ne(aL,float64(0))!=0{goto g
}
goto ak
ae:bU= *_i64(a,uint32(d))
f=base.B2i32(bU!=0)
goto c
am:Fn13644(m,18)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bW= *_f64(a,uint32(d))
aL=bW
goto an
al:f=1
goto c
v:bo=Fn12783(m,o,i,l0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
e=bo
goto b
w:bD= *_i32(a,uint32(l0))
h=bD
goto d
n:bL=Fn12112(m,l0,aH)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
h=bL
goto d
ao:if e==0{goto ap
}
bI=27830836
bJ= *(*int32)(unsafe.Add(a,_consts[88]))
aF=bJ-1
*(*int32)(unsafe.Add(a,_consts[88]))=aF
aG= *_i32(a,uint32(l1)+36)
if aF==0{goto aq
}
ar:bK=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if bK!=1{h=aG
goto d
}
aH=aG
goto n
x:if aB==34{goto ao
}
bE= *_i32(a,uint32(l1)+12)
if e!=0{goto as
}
aC=2
at: *_i32(a,uint32(l0+bE)+8)=aC
h=l1+28
goto d
as:aC=3
goto at
y:h=l1+56
goto d
z: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto A
ap:h=l1+56
goto d
aq: *(*int32)(unsafe.Add(a,_consts[88]))=65536
m.Gophper.Yield(m)
a=m.M
goto ar
}
func Fn13354(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aP,b,P,q,aQ,Q,k,R,S,T,aR,U,V,l,aS,aT int32
var W,d,i,aU,X,Y,Z,r,s,aa,aV,ab,aW,ac,t,ad int32
var u,v,aX,aY,ae,e,aZ,af,ag,ah,w,x,ai,a0,aj,a1 int32
var ak,y,al,z,am,a2,n,an,a3,a4,a5,ao,o,a6,A,a7 int32
var ap,B,a8,aq,ar,a9,as,C,f,at,au,ba,bb,bc,av,g int32
var j,bd,aw,ax,ay,D,E,az,be,aA,bf,aB,F,aC,G,H int32
var bg,bh,aD,h,bi,aE,aF,aG,I,J,aH,bj,aI,bk,aJ,K int32
var aK,L,aL,aM,bl,bm,N,bn,bo,p,aN,aO,bp,bq,c int32
var O,br,bs,bt,bu,bv,bw,bx,by int64
aP=m.G0
b=aP-80
m.G0=b
P=2
q= *_i32(a,uint32(l1)+4)
aQ= *_i32(a,uint32(l3)+4)
Q=aQ&262143
if base.B2i32(q&16384==0)&base.B2i32(Q==1022)!=0{c=P
goto b
}
k=q&(Q^ -1)&262143
if k!=0{goto x
}
A=q
y:if A&524288!=0{goto z
}
if A&4194304!=0{goto A
}
as=l1
C=l1+8
B:f=as
at=0
h:au= *_i32(a,uint32(f+4))
if au&524288!=0{goto C
}
if au&16777216==0{goto i
}
bc= *(*int32)(unsafe.Add(a,_consts[73]))
av= *_i32(a,uint32(bc)+264)
g= *_i32(a,uint32(av)+16)
j= *_i32(a,uint32(f))
bd= *_i32(a,uint32(j)+16)
if g!=bd{goto c
}
aw=20
ax=j+aw
ay=av+aw
if ax==ay{goto D
}
if g==0{goto j
}
D=ax
E=ay
az=g
E:be=int32(*_u8(a,uint32(D)))
aA=int32(*_u8(a,uint32(be)+uint32(_consts[74])))
bf=int32(*_u8(a,uint32(E)))
aB=int32(*_u8(a,uint32(bf)+uint32(_consts[74])))
if aA==aB{goto F
}
G=aA-aB
k:if G!=0{goto c
}
H= *_i32(a,uint32(l0)+8)
if H==0{goto c
}
bg=int32(*_u8(a,uint32(l0)+18))
if bg&2!=0{aL=H
goto l
}
N=H
m:bw= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+32)=bw
bn=Fn13358(m,l0,N,l2,b+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
p=bn
n:switch p+1{case 0:goto G
case 1:c=p
goto b
default:}
i:aN=f+8
if uint32(aN)<uint32(C){f=aN
goto h
}
if at&1!=0{goto d
}
H:c=2
b:m.G0=b+80
return c
I:c=0
goto b
x:if k&32768==0{o=k
goto o
}
O= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+72)=O
R=base.I32_wrap_i64(int64(uint64(O)>>32))
if R&256!=0{goto p
}
if R&4194304!=0{goto J
}
U=b+72
V=b+80
K:l=U
L:aS=int32(*_u8(a,uint32(l+7)))
if aS&1==0{goto q
}
aT= *(*int32)(unsafe.Add(a,_consts[73]))
W= *_i32(a,uint32(aT)+264)
d= *_i32(a,uint32(W)+16)
i= *_i32(a,uint32(l))
aU= *_i32(a,uint32(i)+16)
if d!=aU{goto e
}
X=20
Y=i+X
Z=W+X
if Y==Z{goto M
}
if d==0{goto r
}
r=Y
s=Z
aa=d
N:aV=int32(*_u8(a,uint32(r)))
ab=int32(*_u8(a,uint32(aV)+uint32(_consts[74])))
aW=int32(*_u8(a,uint32(s)))
ac=int32(*_u8(a,uint32(aW)+uint32(_consts[74])))
if ab==ac{goto O
}
u=ab-ac
s:if u!=0{goto e
}
v= *_i32(a,uint32(l2)+8)
if v==0{goto e
}
aX=int32(*_u8(a,uint32(l2)+18))
if aX&2!=0{am=v
goto t
}
n=v
f:an=Fn13355(m,l0,n,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if an==0{goto q
}
a4=Fn13356(m,l0,an)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto p
}
q:ao=l+8
if uint32(ao)<uint32(V){l=ao
goto L
}
o=k
o:if o==131072{c=P
goto b
}
if o!=0{goto I
}
a6= *_i32(a,uint32(l1)+4)
A=a6
goto y
p:o=k&229375
goto o
J:S=base.I32_wrap_i64(O)
T=S+4
aR= *_i32(a,uint32(S))
U=T
V=T+aR<<3
goto K
t:a2= *_i32(a,uint32(am)+4)
n=a2
goto f
e:aY= *(*int32)(unsafe.Add(a,_consts[73]))
ae= *_i32(a,uint32(aY)+260)
e= *_i32(a,uint32(ae)+16)
aZ= *_i32(a,uint32(i)+16)
if e!=aZ{n=i
goto f
}
af=20
ag=i+af
ah=ae+af
if ag==ah{goto P
}
if e==0{goto u
}
w=ag
x=ah
ai=e
Q:a0=int32(*_u8(a,uint32(w)))
aj=int32(*_u8(a,uint32(a0)+uint32(_consts[74])))
a1=int32(*_u8(a,uint32(x)))
ak=int32(*_u8(a,uint32(a1)+uint32(_consts[74])))
if aj==ak{goto R
}
z=aj-ak
v:if z!=0{n=i
goto f
}
am=l2
goto t
M:u=0
goto s
r:u=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto s
O:t=1
ad=aa-t
if ad!=0{r=r+t
s=s+t
aa=ad
goto N
}
goto r
P:z=0
goto v
u:z=base.B2i32(uint32(e)<uint32(e))-base.B2i32(uint32(e)<uint32(e))
goto v
R:y=1
al=ai-y
if al!=0{w=w+y
x=x+y
ai=al
goto Q
}
goto u
a:return 0
d:bx= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=bx
Fn13359(m,l0,b+16)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
by= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+8)=by
Fn13359(m,l2,b+8)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c= -1
goto b
z:a7= *_i32(a,uint32(l3)+4)
br= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+64)=br
bs= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+56)=bs
ap=int32(uint32(a7)>>18)&2
B=Fn13357(m,l0,b- -64,l2,b+56)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if ap^B==2{c=B
goto b
}
if B== -1{goto d
}
if ap!=0{goto H
}
c=0
goto b
A:aq= *_i32(a,uint32(l1))
ar=aq+4
a9= *_i32(a,uint32(aq))
as=ar
C=ar+a9<<3
goto B
G:aO=f+8
if uint32(aO)<uint32(C){f=aO
at=1
goto h
}
goto d
C:bt= *_i64(a,uint32(f))
*_i64(a,uint32(b)+48)=bt
bu= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+40)=bu
ba=Fn13357(m,l0,b+48,l2,b+40)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
p=ba
goto n
l:aM= *_i32(a,uint32(aL)+4)
if aM==0{goto i
}
bv= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+24)=bv
bl=Fn13358(m,l0,aM,l2,b+24)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
p=bl
goto n
c:bh= *(*int32)(unsafe.Add(a,_consts[73]))
aD= *_i32(a,uint32(bh)+260)
h= *_i32(a,uint32(aD)+16)
bi= *_i32(a,uint32(j)+16)
if h!=bi{N=j
goto m
}
aE=20
aF=j+aE
aG=aD+aE
if aF==aG{goto S
}
if h==0{goto g
}
I=aF
J=aG
aH=h
T:bj=int32(*_u8(a,uint32(I)))
aI=int32(*_u8(a,uint32(bj)+uint32(_consts[74])))
bk=int32(*_u8(a,uint32(J)))
aJ=int32(*_u8(a,uint32(bk)+uint32(_consts[74])))
if aI==aJ{goto U
}
L=aI-aJ
w:if L!=0{N=j
goto m
}
aL=l0
goto l
D:G=0
goto k
j:G=base.B2i32(uint32(g)<uint32(g))-base.B2i32(uint32(g)<uint32(g))
goto k
F:F=1
aC=az-F
if aC!=0{D=D+F
E=E+F
az=aC
goto E
}
goto j
S:L=0
goto w
g:L=base.B2i32(uint32(h)<uint32(h))-base.B2i32(uint32(h)<uint32(h))
goto w
U:K=1
aK=aH-K
if aK!=0{I=I+K
J=J+K
aH=aK
goto T
}
goto g
goto g
}
func Fn13471(m*base.Module,l0 int32){a:=m.M
var u,au,av,v,c,b,aw,ax,L,ay,az,aA,aB,e,j,N int32
var O,w,P,Q,R,k,S,T,U,x,f,y,g,z,aC,aD int32
var A,V,W,X,o,p,aE,aF,aG,l,B,aH,C,n,aI,q int32
var Y,Z,aa,h,ab,D,ac,ad,E,ae,r,aJ,aK,F,af,d int32
var s,t,ag,ah,aL,ai,aj,ak,al,am,G,H,aM,aN,aO,aP int32
var aQ,I,i,an,ao,aR,ap,aq,aS,aT,aU,ar,aV,as,at,J int32
var K int32
u=Fn13535(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if l0!=0{i=l0
goto e
}
av=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if av!=1{goto b
}
v=4
c= *(*int32)(unsafe.Add(a,_consts[62]))
if uint32(c)<uint32(v){goto b
}
b= *(*int32)(unsafe.Add(a,_consts[61]))
aw= *_i32(a,uint32(b))
if aw== -131072{e=v
j=27831352
goto d
}
ax= *_i32(a,uint32(b))
if ax==65279{e=v
j=27831356
goto d
}
L=2
ay=int32(*_u16(a,uint32(b)))
if ay==65534{e=L
j=27831360
goto d
}
az=int32(*_u16(a,uint32(b)))
if az==65279{e=L
j=27831364
goto d
}
aA=int32(*_u16(a,uint32(b)))
aB=int32(*_u8(a,uint32(b+2)))
if aA^48111|(aB^191)!=0{goto j
}
e=3
j=27831368
d:N= *_i32(a,uint32(j))
if N==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[62]))=c-e
*(*int32)(unsafe.Add(a,_consts[61]))=e+b
i=N
e: *(*int64)(unsafe.Add(a,_consts[91]))=0
*(*int32)(unsafe.Add(a,_consts[92]))=i
if i!=u{goto p
}
an=0
q:if an==0{goto r
}
aS=Fn13531(m,u)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto s
}
aU= *(*int32)(unsafe.Add(a,_consts[92]))
ar=Fn13531(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if ar!=0{goto t
}
as=9878
u:if ar!=0{goto v
}
at=9876
w:J=as
K=at
k: *(*int32)(unsafe.Add(a,_consts[64]))=J
*(*int32)(unsafe.Add(a,_consts[91]))=K
f:return
a:return
b:G= *(*int32)(unsafe.Add(a,_consts[93]))
if G==0{goto f
}
H= *(*int32)(unsafe.Add(a,_consts[94]))
if H==0{goto f
}
if 2<=uint32(H){goto x
}
aQ= *_i32(a,uint32(G))
I=aQ
y:if I==0{goto f
}
i=I
goto e
j:O=0
w=Fn37982(m,b,O,c)
a=m.M
if w==O{goto b
}
P=w-b
if uint32(P)<18{goto g
}
Q=b
R=P
z:k=Fn37982(m,Q,95,R)
a=m.M
if k==0{goto g
}
S=k+1
T=9232385
U=int32(*_u8(a,uint32(S)))
if U!=0{goto A
}
X=T
B:o=X
p=0
h:aE=Fn37838(m,p)
a=m.M
aF=int32(*_u8(a,uint32(o)))
aG=Fn37838(m,aF)
a=m.M
if aE-aG!=0{h=S
goto c
}
l=k+15
B=k+16
C:aH=int32(*_u8(a,uint32(l)))
C=aH-9
if 31<uint32(C){h=l
goto c
}
if int32(1)<<(uint(C)%32)&8388627==0{goto D
}
aa=1
l=l+aa
B=B+aa
goto C
g:D=2
ac=0
ad=c
E:E=1
ae=0
r=Fn37982(m,ac+b,ae,ad-2)
a=m.M
if r==ae{d=D
s=E
goto i
}
aJ=int32(*_u8(a,uint32(r)+1))
if aJ!=0{goto l
}
aK=int32(*_u8(a,uint32(r)+2))
if aK!=0{goto l
}
d=4
s=0
i:t=b
ag=c
F:ah=int32(*_u8(a,uint32(d-1+t)))
aL=int32(*_u8(a,uint32(t)))
if aL==0{goto G
}
if ah&255!=0{goto m
}
aj=27831364
ak=27831356
H:if s&1!=0{goto I
}
al=ak
J:am= *_i32(a,uint32(al))
if am!=0{i=am
goto e
}
goto b
c:ab=w-h
if 17<uint32(ab){Q=h
R=ab
goto z
}
goto g
A:x=k+2
f=T
y=13
g=U
K:z=int32(*_u8(a,uint32(f)))
if z==0{o=f
p=g
goto h
}
if y==0{o=f
p=g
goto h
}
if g!=z{goto L
}
M:A=1
V=f+A
W=int32(*_u8(a,uint32(x)))
if W!=0{x=x+A
f=V
y=y-A
g=W
goto K
}
X=V
goto B
L:aC=Fn37838(m,g)
a=m.M
aD=Fn37838(m,z)
a=m.M
if aC!=aD{o=f
p=g
goto h
}
goto M
N:if Y==59{goto b
}
h=q
goto c
n:goto N
D:if C!=31{h=l
goto c
}
n=B
O:aI=int32(*_u8(a,uint32(n)))
switch aI-9{case 0,1,4,23:goto P
default:case 32:goto Q
}
h=n
goto c
Q:q=n+1
R:Y=int32(*_u8(a,uint32(q)))
Z=Y-9
if 23<uint32(Z){goto n
}
if int32(1)<<(uint(Z)%32)&8388627==0{goto n
}
q=q+1
goto R
P:n=n+1
goto O
l:F=r+(4-b)
if uint32(c)<=uint32(F){d=D
s=E
goto i
}
af=c-F
if 2<uint32(af){ac=F
ad=af
goto E
}
d=D
s=E
goto i
S:aj=27831360
ak=27831352
goto H
o:goto S
m:ai=ag-d
if uint32(d)<=uint32(ai){t=d+t
ag=ai
goto F
}
goto o
G:if ah&255!=0{goto o
}
goto m
I:al=aj
goto J
x:aM= *(*int32)(unsafe.Add(a,_consts[61]))
aN= *(*int32)(unsafe.Add(a,_consts[62]))
aO=Fn13532(m,aM,aN,G,H)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
I=aO
goto y
p:an=u
goto q
r:ao=Fn13531(m,i)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ao!=0{goto T
}
ap=9875
U:if ao!=0{goto V
}
aq=9876
W:J=ap
K=aq
goto k
T:ap=0
goto U
V:aq=0
goto W
s:J=0
K=9877
goto k
t:as=9877
goto u
v:at=0
goto w
}
func Fn13764(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,al,am,an,e,L,ao,N,O,ap,aq,D,ar,as,at,au int32
var P,av,Q,f,aw,ax,ay,az,R,l,b,n,aA,aB,S,T int32
var U,aC,o,aD,V,E,W,aE,aF,p,aG,X,aH,F,g,q int32
var G,aI,r,aJ,aK,aL,aM,aN,s,Y,t,aO,aP,aQ,aR,aS int32
var j,H,Z,aa,ab,aT,u,c,d,I,aU,v,aV,aW,aX,aY int32
var aZ,w,ac,x,a0,a1,a2,a3,a4,h,y,ad,ae,af,a5,ag int32
var z,ah,ai,a6,a7,k,A,a8,J,a9,aj,ba,B,bb,bc,ak int32
var bd,i int32
var C int64
_=aA
K=0
al=m.G0
am=m.G4
if al-am<65536{goto p
}
an=m.G0
e=an-16
m.G0=e
L= *_i32(a,uint32(l0)+32)
if L!=0{goto q
}
N=int32(*_u8(a,uint32(l0)+28))
if N!=0{goto r
}
O= *(*int32)(unsafe.Add(a,_consts[95]))
if O==0{goto s
}
as=m.T0[O].(func(*base.Module,int32)int32)(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{i= -1
goto b
}
au=int32(*_u8(a,uint32(l0)+28))
P=au
t:if P&255!=1{goto u
}
Q= *_i32(a,uint32(l0))
if Q!=0{f=Q
goto e
}
i= -1
b:m.G0=e+16
return i
p:base.Wasm_trap_unreachable()
for{}
f:Fn11415(m,ak)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
i= -1
goto b
g:i=0
goto b
q: *_i32(a,uint32(l1))=L
ao= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l2))=ao
goto g
h:if W!=0{goto i
}
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(l0)+12)
p=m.T0[aF].(func(*base.Module,int32)int32)(m,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
switch p+1{case 0:i=p
goto b
case 1:goto i
default:}
X=Fn11465(m,1,p,32)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1))=X
F=X
g=K
v:q=p-g
G=F+g
aI= *_i32(a,uint32(l0)+4)
if aI!=0{goto w
}
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(l0)+8)
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32)int32)(m,aP,G,q)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
j=aR
j:H= *_i32(a,uint32(l1))
if 0<j{goto x
}
if j<0{ak=H
goto f
}
Z=H
y: *_i32(a,uint32(l0)+36)=g
k=Z
A=g
d: *_i32(a,uint32(l0)+32)=k
if A==0{goto z
}
aj=k
A:ba= *_i32(a,uint32(l0)+36)
B=aj+ba
C=0
*_i64(a,uint32(B)+24)=C
*_i64(a,uint32(B)+16)=C
*_i64(a,uint32(B)+8)=C
*_i64(a,uint32(B))=C
bb= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1))=bb
bc= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l2))=bc
goto g
e:aw=2
*_u8(a,uint32(l0)+28)=uint8(aw)
ax= *_i32(a,uint32(f)+68)
if ax<0{goto B
}
az=Fn37920(m,f)
a=m.M
R= *_i32(a,uint32(f)+56)
if az==0{l=R
goto k
}
Fn37921(m,f)
a=m.M
l=R
k:if l<0{goto C
}
b=l
D:n=0
aA=base.B2i32(b<n)
if b<n{goto l
}
aB= *(*int32)(unsafe.Add(a,_consts[96]))
if aB<=b{goto l
}
S= *(*int32)(unsafe.Add(a,_consts[97]))
if S==0{goto E
}
T=S+b*20
U= *_i32(a,uint32(T))
if 0<=U{o=U
goto c
}
aC=int32(*_u8(a,uint32(T)+8))
if aC!=1{o=b
goto c
}
*(*int32)(unsafe.Add(a,_consts[98]))=8
E=0
F: *_i32(a,uint32(l0)+16)=9935
*_i32(a,uint32(l0)+8)=9936
*_i32(a,uint32(l0)+4)=E
*_i32(a,uint32(l0)+12)=9937
W=E
goto h
r:P=N
goto t
s:ap= *_i32(a,uint32(l0)+20)
aq= *(*int32)(unsafe.Add(a,_consts[99]))
D=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,ap,e+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0))=D
if D!=0{f=D
goto e
}
i= -1
goto b
a:return 0
u:av= *_i32(a,uint32(l0)+4)
W=av
goto h
B:ay= *_i32(a,uint32(f)+56)
l=ay
goto k
C: *(*int32)(unsafe.Add(a,_consts[98]))=8
b= -1
goto D
m:E=V
goto F
c:aD=Fn37767(m,o)
a=m.M
V=aD
goto m
l:if b<n{V=n
goto m
}
o=b
goto c
E:o=b
goto c
i:aa=4096
ab=Fn11454(m,aa)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1))=ab
u=ab
c=K
d=aa
n:I=u+c
aU= *_i32(a,uint32(l0)+4)
if aU!=0{goto G
}
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(l0)+8)
a3=m.T0[a2].(func(*base.Module,int32,int32,int32)int32)(m,a1,I,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
h=a3
o:if 0<h{goto H
}
ag= *_i32(a,uint32(l1))
if h<0{ak=ag
goto f
}
z=ag
ah=d
I: *_i32(a,uint32(l0)+36)=c
if c==0{k=z
A=c
goto d
}
if 31<uint32(ah){k=z
A=c
goto d
}
ai=Fn11467(m,z,c,1,32)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l1))=ai
a7= *_i32(a,uint32(l0)+36)
k=ai
A=a7
goto d
w:if q==0{Z=F
goto y
}
r=0
J:aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(l0)+8)
aL=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,aJ,e+14,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_i8(a,uint32(e)+14))
if aL!=0{goto K
}
s= -1
L:switch s+1{case 0,11:t=r
goto M
default:}
*_u8(a,uint32(r+G))=uint8(s)
Y=r+1
if q!=Y{r=Y
goto J
}
t=q
M:if s!=10{j=t
goto j
}
aO=10
*_u8(a,uint32(t+G))=uint8(aO)
j=t+1
goto j
K:s=aN
goto L
x:F=H
g=j+g
goto v
G:if d==0{goto N
}
v=0
O:aV= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(l0)+8)
aX=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,aV,e+15,1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_i8(a,uint32(e)+15))
if aX!=0{goto P
}
w= -1
Q:switch w+1{case 0,11:x=v
goto R
default:}
*_u8(a,uint32(v+I))=uint8(w)
ac=v+1
if d!=ac{v=ac
goto O
}
x=d
R:if w!=10{h=x
goto o
}
a0=10
*_u8(a,uint32(x+I))=uint8(a0)
h=x+1
goto o
N:z=u
ah=0
goto I
P:w=aZ
goto Q
H:y=h+c
ad= *_i32(a,uint32(l1))
ae=d-h
if ae!=0{u=ad
c=y
d=ae
goto n
}
af=Fn11467(m,ad,y,2,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l1))=af
u=af
c=y
d=y
goto n
z:a8= *_i32(a,uint32(l1))
J=Fn11463(m,a8,32)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l1))=J
*_i32(a,uint32(l0)+32)=J
aj=J
goto A
}
func Fn14400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,S,q,T,U,V,i,r,W,X,b,c,s,Y,Z,aa int32
var ab,ac,d,j,t,ad,u,v,ae,w,af,x,k,ag,y,ah int32
var z,ai,e,f,A,B,aj,g,l,C,D,ak,E,al,am,an int32
var n,F,ao,ap,aq,G,ar,as,at,o,H,I,au,av,aw,J int32
var ax,ay,az,p,K,L,N,O,aA,aB,P,Q,h int32
if l3==0{goto e
}
R= *_i32(a,uint32(l0)+172)
if R!=0{goto e
}
S= *_i32(a,uint32(l0)+32)
q= *_i32(a,uint32(l0)+36)
if uint32(S)<=uint32(q+5){goto g
}
i=q
h:r=1
*_i32(a,uint32(l0)+36)=i+r
W=32
*_u8(a,uint32(i))=uint8(W)
X= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=X+r
e:if l2!=0{goto i
}
j: *_i64(a,uint32(l0)+172)=0
return 1
g:T=Fn14424(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto k
}
V= *_i32(a,uint32(l0)+36)
i=V
goto h
a:return 0
k:return 0
i:b=l1
l:c=int32(*_u8(a,uint32(b)))
s=base.I32_extend8_s(c)
if uint32((c-48)&255)<10{goto b
}
if uint32((c&223-65)&255)<26{goto b
}
switch c-36{case 0,2,3,4,5,6,7,8,9,10,11,22,23,25,27,28,55,57,59,90:goto b
default:}
if 0<=s{g=1
goto c
}
if c&224==192{g=2
goto c
}
if c&240==224{g=3
goto c
}
if c&248!=240{h=b
goto f
}
g=4
c:l=b
C=g
m:D=int32(*_u8(a,uint32(l)))
ak= *_i32(a,uint32(l0)+32)
E= *_i32(a,uint32(l0)+36)
if uint32(ak)<=uint32(E+5){goto n
}
n=E
o:F=1
*_i32(a,uint32(l0)+36)=n+F
ao=37
*_u8(a,uint32(n))=uint8(ao)
ap= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=ap+F
aq= *_i32(a,uint32(l0)+32)
G= *_i32(a,uint32(l0)+36)
if uint32(aq)<=uint32(G+5){goto p
}
o=G
q: *_i32(a,uint32(l0)+36)=o+1
H=D&255
if uint32(H)<160{goto r
}
I=55
s:au=I+int32(uint32(H)>>4)
*_u8(a,uint32(o))=uint8(au)
av= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=av+1
aw= *_i32(a,uint32(l0)+32)
J= *_i32(a,uint32(l0)+36)
if uint32(aw)<=uint32(J+5){goto t
}
p=J
u:K=1
L=l+K
*_i32(a,uint32(l0)+36)=p+K
N=D&15
if uint32(N)<10{goto v
}
O=55
w:aA=O+N
*_u8(a,uint32(p))=uint8(aA)
aB= *_i32(a,uint32(l0)+168)
P=1
*_i32(a,uint32(l0)+168)=aB+P
Q=C-P
if Q!=0{l=L
C=Q
goto m
}
h=L
f:if h!=l1+l2{b=h
goto l
}
goto j
b:Y= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(l0)+36)
if uint32(Y)<=uint32(Z+5){goto x
}
d=s
y:if 0<=base.I32_extend8_s(d){e=d
f=b+1
goto d
}
j=d&255
if j&224==192{goto z
}
if j&240==224{goto A
}
if j&248!=240{B=b
goto B
}
x= *_i32(a,uint32(l0)+36)
k=1
*_i32(a,uint32(l0)+36)=x+k
*_u8(a,uint32(x))=uint8(d)
ag=int32(*_u8(a,uint32(b)+1))
y= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=y+k
*_u8(a,uint32(y))=uint8(ag)
ah=int32(*_u8(a,uint32(b)+2))
z= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=z+k
*_u8(a,uint32(z))=uint8(ah)
ai=int32(*_u8(a,uint32(b)+3))
e=ai
f=b+4
d:A= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=A+1
*_u8(a,uint32(A))=uint8(e)
B=f
B:aj= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=aj+1
h=B
goto f
x:aa=Fn14424(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{ac=int32(*_u8(a,uint32(b)))
d=ac
goto y
}
return 0
z:t= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=t+1
*_u8(a,uint32(t))=uint8(d)
ad=int32(*_u8(a,uint32(b)+1))
e=ad
f=b+2
goto d
A:u= *_i32(a,uint32(l0)+36)
v=1
*_i32(a,uint32(l0)+36)=u+v
*_u8(a,uint32(u))=uint8(d)
ae=int32(*_u8(a,uint32(b)+1))
w= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=w+v
*_u8(a,uint32(w))=uint8(ae)
af=int32(*_u8(a,uint32(b)+2))
e=af
f=b+3
goto d
n:al=Fn14424(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{an= *_i32(a,uint32(l0)+36)
n=an
goto o
}
return 0
p:ar=Fn14424(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{at= *_i32(a,uint32(l0)+36)
o=at
goto q
}
return 0
r:I=48
goto s
t:ax=Fn14424(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{az= *_i32(a,uint32(l0)+36)
p=az
goto u
}
return 0
v:O=48
goto w
}
func Fn14408(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,ac,ad,ae,o,G,af,i,p,q,H,ag,r,I,s,J int32
var t,ah,ai,f,aj,ak,K,al,am,u,an,j,ao,ap,L,aq int32
var ar,as,N,b,v,k,at,au,av,w,aw,d,O,P,ax,ay int32
var az,Q,R,aA,S,aB,l,x,y,T,aC,z,U,A,V,B int32
var aD,aE,g,aF,aG,W,aH,aI,C,aJ,D,X,aK,aL,h,aM int32
var Y,aN,aO,Z,aP,aQ,aa,ab,aR,aS,n,aT,E,aU,aV int32
var aW,c,aX,aY,e,aZ,a0,a1,a2 int64
F= *_i32(a,uint32(l0)+156)
if l2!=0{goto g
}
if F!=0{goto h
}
i:ar=Fn14413(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{return 0
}
h:N=0
b= *_i32(a,uint32(l0)+144)
if b==N{n=N
goto b
}
v= *_i32(a,uint32(b))
if v==11{h=b
goto c
}
if l2!=0{goto j
}
if v!=15{goto k
}
k=0
*_i32(a,uint32(l0)+156)=k
*_i32(a,uint32(l0)+128)=k
*_i32(a,uint32(l0)+144)=b+40
at= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=at+1
au=Fn14413(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{n=k
goto b
}
w= *_i32(a,uint32(l0)+144)
if w==0{n=k
goto b
}
aw= *_i32(a,uint32(w))
d=w
O=aw
l:switch O-11{case 0:h=d
goto c
default:case 5:goto m
}
S= *_i32(a,uint32(l0)+200)
aB= *_i32(a,uint32(l0)+196)
if S==aB{goto n
}
D=S
o: *_i32(a,uint32(D))=15
*_i32(a,uint32(l0)+200)=D+4
X=0
aK=Fn14405(m,l0,l1,X,X)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
return aK
g:if F!=0{goto d
}
ac=Fn14413(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto d
}
o=0
p:G= *_i32(a,uint32(l0)+216)
af= *_i32(a,uint32(l0)+212)
if G==af{goto q
}
j=G
r: *_i32(a,uint32(l0)+216)=j+12
ao= *_i32(a,uint32(o)+24)
*_i32(a,uint32(j)+8)=ao
aW= *_i64(a,uint32(o)+16)
*_i64(a,uint32(j))=aW
*_i32(a,uint32(l0)+156)=0
ap= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=ap+1
L= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=L+40
aq= *_i32(a,uint32(L))
*_i32(a,uint32(l0)+128)=base.B2i32(aq==2)
goto i
d:ae= *_i32(a,uint32(l0)+144)
o=ae
goto p
a:return 0
s: *_i32(a,uint32(l0))=1
return 0
q:i=l0+208
p=l0+216
q=l0+212
H=0
ag= *_i32(a,uint32(q))
r= *_i32(a,uint32(i))
I=ag-r
if 1073741822<I{u=H
goto e
}
s=1
J=I<<(uint(s)%32)
if uint32(J)<=uint32(s){goto t
}
t=J
u:if r!=0{goto v
}
ai=Fn38022(m,t)
a=m.M
f=ai
w:if f==0{u=H
goto e
}
aj= *_i32(a,uint32(p))
ak= *_i32(a,uint32(i))
*_i32(a,uint32(p))=f+(aj-ak)
K=1
al= *_i32(a,uint32(q))
am= *_i32(a,uint32(i))
*_i32(a,uint32(q))=f+(al-am)<<(uint(K)%32)
*_i32(a,uint32(i))=f
u=K
e:if u==0{goto s
}
an= *_i32(a,uint32(p))
j=an
goto r
t:t=s
goto u
v:ah=Fn38025(m,r,t)
a=m.M
f=ah
goto w
k:aT= *_i32(a,uint32(l0)+216)
E=aT-12
*_i32(a,uint32(l0)+216)=E
aU= *_i32(a,uint32(E)+8)
a1= *_i64(a,uint32(E))
aV= *_i32(a,uint32(b)+24)
a2= *_i64(a,uint32(b)+16)
*_i32(a,uint32(l0)+28)=8988584
*_i32(a,uint32(l0)+4)=9575682
*_i64(a,uint32(l0)+32)=a1
*_i32(a,uint32(l0)+40)=aU
*_i64(a,uint32(l0)+16)=a2
*_i32(a,uint32(l0)+24)=aV
*_i32(a,uint32(l0))=4
return 0
b:return n
c:aM= *_i32(a,uint32(l0)+200)
Y=aM-4
*_i32(a,uint32(l0)+200)=Y
aN= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=aN-12
aO= *_i32(a,uint32(Y))
*_i32(a,uint32(l0)+204)=aO
*_i32(a,uint32(l1))=8
Z=0
*_i32(a,uint32(l1)+52)=Z
e=0
*_i64(a,uint32(l1)+44)=e
*_i64(a,uint32(l1)+36)=e
*_i64(a,uint32(l1)+28)=e
*_i64(a,uint32(l1)+20)=e
*_i64(a,uint32(l1)+12)=e
*_i64(a,uint32(l1)+4)=e
aP= *_i32(a,uint32(h)+24)
*_i32(a,uint32(l1)+40)=aP
aZ= *_i64(a,uint32(h)+16)
*_i64(a,uint32(l1)+32)=aZ
aQ= *_i32(a,uint32(h)+36)
*_i32(a,uint32(l1)+52)=aQ
a0= *_i64(a,uint32(h)+28)
*_i64(a,uint32(l1)+44)=a0
*_i32(a,uint32(l0)+156)=Z
aa= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=aa+40
ab=1
aR= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=aR+ab
aS= *_i32(a,uint32(aa))
*_i32(a,uint32(l0)+128)=base.B2i32(aS==2)
n=ab
goto b
m: *_i32(a,uint32(l0)+204)=16
*_i32(a,uint32(l1))=9
P=0
*_i32(a,uint32(l1)+52)=P
c=0
*_i64(a,uint32(l1)+44)=c
*_i64(a,uint32(l1)+36)=c
*_i64(a,uint32(l1)+28)=c
*_i64(a,uint32(l1)+20)=c
*_i64(a,uint32(l1)+12)=c
*_i64(a,uint32(l1)+4)=c
aX= *_i64(a,uint32(d)+16)
*_i64(a,uint32(l1)+32)=aX
ax= *_i32(a,uint32(d)+24)
*_i32(a,uint32(l1)+40)=ax
aY= *_i64(a,uint32(d)+28)
*_i64(a,uint32(l1)+44)=aY
ay= *_i32(a,uint32(d)+36)
*_i32(a,uint32(l1)+52)=ay
*_i64(a,uint32(l1)+12)=8589934593
*_i64(a,uint32(l1)+4)=c
*_i32(a,uint32(l0)+156)=P
az= *_i32(a,uint32(l0)+152)
Q=1
*_i32(a,uint32(l0)+152)=az+Q
R= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=R+40
aA= *_i32(a,uint32(R))
*_i32(a,uint32(l0)+128)=base.B2i32(aA==2)
return Q
j:d=b
O=v
goto l
x: *_i32(a,uint32(l0))=1
return 0
n:l=l0+192
x=l0+200
y=l0+196
T=0
aC= *_i32(a,uint32(y))
z= *_i32(a,uint32(l))
U=aC-z
if 1073741822<U{C=T
goto f
}
A=1
V=U<<(uint(A)%32)
if uint32(V)<=uint32(A){goto y
}
B=V
z:if z!=0{goto A
}
aE=Fn38022(m,B)
a=m.M
g=aE
B:if g==0{C=T
goto f
}
aF= *_i32(a,uint32(x))
aG= *_i32(a,uint32(l))
*_i32(a,uint32(x))=g+(aF-aG)
W=1
aH= *_i32(a,uint32(y))
aI= *_i32(a,uint32(l))
*_i32(a,uint32(y))=g+(aH-aI)<<(uint(W)%32)
*_i32(a,uint32(l))=g
C=W
f:if C==0{goto x
}
aJ= *_i32(a,uint32(x))
D=aJ
goto o
y:B=A
goto z
A:aD=Fn38025(m,z,B)
a=m.M
g=aD
goto B
}
func Fn14841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32)int32{a:=m.M
var f,c5,y,gS,X,c6,p,e,aJ,c7,c8,c9,aK,da,gT,db int32
var gU,dc,dd,aL,gV,gW,gX,aM,de,z,Y,aN,df,aO,d,A int32
var l,dg,b,g,aP,dh,gY,aQ,di,dj,dk,dl,N,aR,aS,Z int32
var gZ,aT,aU,dm,g0,aV,dn,do,dp,dq,dr,aW,aX,aY,aZ,a0 int32
var ds,dt,a1,aa,g1,du,a2,g2,a3,dv,dw,dx,dy,a4,dz,g3 int32
var dA,dB,g4,a5,dC,a6,dD,dE,dF,a7,dG,dH,dI,dJ,g5,a8 int32
var dK,dL,O,a9,ba,ab,g6,bb,bc,dM,g7,bd,dN,dO,dP,be int32
var bf,bg,bh,bi,dQ,dR,bj,ac,g8,ad,bk,g9,bl,dS,dT,dU int32
var dV,dW,dX,dY,dZ,bm,ha,d0,hb,bn,d1,bo,d2,d3,d4,d5 int32
var d6,d7,d8,hc,bp,d9,ea,P,bq,br,ae,hd,bs,bt,eb,he int32
var bu,ec,ed,ee,bv,bw,bx,by,bz,ef,eg,bA,af,hf,ag,bB int32
var hg,bC,eh,ei,ej,ek,el,em,en,bD,hh,eo,hi,bE,ep,bF int32
var eq,er,es,et,eu,ev,Q,ew,bG,ex,ey,ez,eA,R,hj,bH int32
var hk,bI,bJ,eB,bK,eC,eD,eE,eF,eG,hl,bL,bM,bN,eH,S int32
var bO,bP,ah,hm,eI,hn,ai,bQ,ho,bR,eJ,eK,hp,bS,eL,eM int32
var eN,bT,bU,bV,bW,bX,eO,eP,aj,B,hq,q,bY,hr,bZ,b0 int32
var hs,b1,eQ,eR,eS,eT,eU,eV,ht,eW,hu,b2,hv,b3,eX,b4 int32
var eY,eZ,e0,e1,e2,b5,j,n,o,e3,e4,e5,b6,b7,C,e6 int32
var e7,b8,r,s,e8,e9,D,fa,fb,T,b9,ak,t,U,al,u int32
var fc,ca,fd,hw,fe,hx,ff,fg,fh,cb,fi,hy,fj,hz,fk,fl int32
var cc,fm,hA,hB,h,cd,k,hC,hD,hE,E,am,hF,hG,hH,hI int32
var hJ,fn,hK,hL,v,fo,hM,ce,cf,an,fp,fq,ao,ap,fr,hN int32
var fs,hO,ft,cg,aq,fu,fv,ch,hP,fw,hQ,fx,ci,cj,ar,fy int32
var fz,fA,fB,ck,fC,hR,fD,as,hS,V,hT,fE,c,fF,cl,hU int32
var fG,hV,hW,fH,fI,cm,fJ,F,at,G,cn,fK,co,cp,H,fL int32
var fM,fN,fO,fP,cq,fQ,au,cr,hX,hY,fR,cs,fS,fT,av,ct int32
var aw,cu,cv,hZ,h0,fU,h1,h2,cw,cx,ax,fV,cy,fW,fX,w int32
var ay,fY,W,cz,cA,az,aA,x,aB,fZ,h3,f0,f1,h4,f2,h5 int32
var f3,cB,f4,h6,h7,cC,h8,f5,f6,f7,h9,cD,f8,cE,ia,cF int32
var ib,f9,ga,cG,gb,aC,cH,ic,id,gc,cI,aD,I,gd,ge,gf int32
var cJ,gg,gh,cK,gi,cL,ie,ig,gj,cM,gk,J,aE,K,gl,cN int32
var cO,ih,ii,gm,cP,gn,gp,aF,cQ,cR,aG,cS,ij,ik,il,im int32
var cT,cU,aH,gq,cV,gr,gs,gt,gu,gv,cW,cX,gw,gx,in,gy int32
var cY,gz,cZ,io,gA,gB,c0,gC,c1,ip,gD,gE,c2,gF,c3,gG int32
var gH,gI,gJ,c4,gK,L,gL,gM,gN,aI,gO,gP,gQ,gR,iq,i int32
_=hM
f=l3
c5=0
y= -70
if uint32(l11)<3{i=y
goto a
}
if l12!=0{goto u
}
X=3
v:c6=3
p=l11-c6
e=l10+c6
aJ=l10+l11
c7=0
*_i32(a,uint32(l14))=c7
if l5==c7{goto g
}
c8= *_i32(a,uint32(l1))
switch c8{case 0:goto g
case 1:goto w
default:}
if l12!=0{goto x
}
aM=0
y:if uint32(l5)<uint32(1024-aM){goto z
}
de=4
A:z=de+base.B2i32(uint32(16384-aM)<=uint32(l5))
if uint32(p)<uint32(z){i=y
goto a
}
Y=e+z
if l12==0{aO=c5
d=Y
goto h
}
if c8!=2{aO=c5
d=Y
goto h
}
aN= *_i32(a,uint32(l1)+132)
if uint32(p-z)<uint32(aN){i=y
goto a
}
if aN!=0{goto B
}
C:df= *_i32(a,uint32(l1)+132)
aO=df
d=Y+df
h:A=aJ-d
if z==3{goto D
}
C=0
if uint32(A)<17{t=C
goto c
}
if uint32(l5)<12{t=C
goto c
}
e6=6
e7=d+e6
b8=A-e6
r=int32(uint32(l5+3)>>2)
s=Fn14801(m,e7,b8,l4,r,l0)
a=m.M
if 4294967176<uint32(s){goto E
}
if uint32(s-65536)<4294901761{t=C
goto c
}
*_u16(a,uint32(d))=uint16(s)
e8=s+e7
e9=l4+r
D=Fn14801(m,e8,b8-s,e9,r,l0)
a=m.M
if 4294967176<uint32(D){goto F
}
if uint32(D-65536)<4294901761{t=C
goto c
}
*_u16(a,uint32(d)+2)=uint16(D)
fa=D+e8
fb=r+e9
T=Fn14801(m,fa,b8-(D+s),fb,r,l0)
a=m.M
if 4294967176<uint32(T){goto G
}
if uint32(T-65536)<4294901761{t=C
goto c
}
*_u16(a,uint32(d)+4)=uint16(T)
b9=T+fa
ak=Fn14801(m,b9,d+A-b9,fb+r,r*-3+l5,l0)
a=m.M
if 4294967176<uint32(ak){goto H
}
if uint32(ak-65536)<4294901761{t=C
goto c
}
t=ak+b9-d
c:U=t
d:al=U
I:if 4294967175<uint32(al-1){goto J
}
u=al+aO
if l12!=0{goto i
}
if uint32(u)<uint32(l5){goto i
}
if 31<uint32(l5){goto K
}
fc=1
L:ca=base.B2i32(4095<uint32(l5))+fc
fd=ca+l5
if uint32(fd)<=uint32(p){goto M
}
ff= -70
N:h=ff
e:if 4294967176<uint32(h){goto O
}
if h==0{goto P
}
cd= *_i32(a,uint32(l9)+4)
*_i32(a,uint32(l15))=0
if p-h<4{i=y
goto a
}
k=h+e
if 128<=uint32(f){goto Q
}
*_u8(a,uint32(k))=uint8(f)
if f==0{gO=1
goto j
}
E=k+1
k:am=E+1
if l13!=0{goto R
}
hL=252
*_u8(a,uint32(E))=uint8(hL)
v=am
S:fo=aJ-v
hM=base.B2i32(25<uint32(cd))
if uint32(fo)<5{L= -70
goto l
}
ce=l0+1808
cf=1
an=int32(*_u16(a,uint32(l0+1804)))
if an!=0{goto T
}
fp=cf
U:fq=ce+fp<<2
ao=1
ap=f-ao
fr=l7+ap
hN=int32(*_u8(a,uint32(fr)))
fs=fq+hN<<3
hO= *_i32(a,uint32(fs))
ft= *_i32(a,uint32(fs)+4)
cg=l0+1036
aq=int32(*_u16(a,uint32(l0+1032)))
if aq!=0{goto V
}
fu=ao
W:fv=cg+fu<<2
ch=l8+ap
hP=int32(*_u8(a,uint32(ch)))
fw=fv+hP<<3
hQ= *_i32(a,uint32(fw))
fx= *_i32(a,uint32(fw)+4)
ci=l0+3260
cj=1
ar=int32(*_u16(a,uint32(l0+3256)))
if ar!=0{goto X
}
fy=cj
Y:fz=2
fA=ci+fy<<(uint(fz)%32)
fB=int32(*_u8(a,uint32(l6+ap)))
ck=3
fC=fA+fB<<(uint(ck)%32)
hR= *_i32(a,uint32(fC))
fD= *_i32(a,uint32(fC)+4)
as=int32(*_u8(a,uint32(fB)+uint32(_consts[100])))
hS= *_i32(a,uint32(as<<(uint(fz)%32))+uint32(_consts[101]))
V=l2+ap<<(uint(ck)%32)
hT=int32(*_u16(a,uint32(V)+4))
fE=hS&hT
*_i32(a,uint32(v))=fE
c=v+fo-4
fF=v+int32(uint32(as)>>(uint(ck)%32))
if uint32(c)<uint32(fF){goto Z
}
cl=fF
aa:hU=int32(*_u8(a,uint32(fr)))
fG=int32(*_u8(a,uint32(hU)+uint32(_consts[102])))
hV= *_i32(a,uint32(fG<<2)+uint32(_consts[101]))
hW=int32(*_u16(a,uint32(V)+6))
fH=as&7
fI=int32(int64(hV&hW<<(uint(fH)%32))|int64(int32(uint32(fE)>>(uint(as&248)%32))))
*_i32(a,uint32(cl))=fI
cm=fG+fH
fJ=cl+int32(uint32(cm)>>3)
if uint32(c)<uint32(fJ){goto ab
}
F=fJ
ac:at=int32(uint32(fI)>>(uint(cm&504)%32))
G=cm&7
cn=32768
fK=fD+cn
co= -65536
cp=16
H=1
fL=int32(*_u16(a,uint32(ci+(fK&co-fD)>>(uint(int32(uint32(fK)>>(uint(cp)%32)))%32)<<(uint(H)%32)+hR<<(uint(H)%32))))
fM=fx+cn
fN=int32(*_u16(a,uint32(cg+(fM&co-fx)>>(uint(int32(uint32(fM)>>(uint(cp)%32)))%32)<<(uint(H)%32)+hQ<<(uint(H)%32))))
fO=ft+cn
fP=int32(*_u16(a,uint32(ce+(fO&co-ft)>>(uint(int32(uint32(fO)>>(uint(cp)%32)))%32)<<(uint(H)%32)+hO<<(uint(H)%32))))
if 25<uint32(cd){goto ad
}
fU=int32(*_u8(a,uint32(ch)))
h1= *_i32(a,uint32(fU<<2)+uint32(_consts[101]))
h2= *_i32(a,uint32(V))
cw=int32(int64(h1&h2<<(uint(G)%32))|int64(at))
cx=F
ax=G+fU
ae: *_i32(a,uint32(cx))=cw
fV=cx+int32(uint32(ax)>>3)
if uint32(c)<uint32(fV){goto af
}
cy=fV
ag:fW=ax&7
fX=int32(uint32(cw)>>(uint(ax&504)%32))
if 2<=uint32(f){goto ah
}
gu=fL
gv=fX
cW=cy
cX=fW
gw=fP
gx=fN
ai:in= *_i32(a,uint32(an<<2)+uint32(_consts[101]))
gy=int32(int64(in&gw<<(uint(cX)%32))|int64(gv))
*_i32(a,uint32(cW))=gy
cY=cX+an
gz=cW+int32(uint32(cY)>>3)
if uint32(c)<uint32(gz){goto aj
}
cZ=gz
ak:io= *_i32(a,uint32(aq<<2)+uint32(_consts[101]))
gA=cY&7
gB=int32(int64(int32(uint32(gy)>>(uint(cY&131064)%32)))|int64(io&gx<<(uint(gA)%32)))
*_i32(a,uint32(cZ))=gB
c0=gA+aq
gC=cZ+int32(uint32(c0)>>3)
if uint32(c)<uint32(gC){goto al
}
c1=gC
am:ip= *_i32(a,uint32(ar<<2)+uint32(_consts[101]))
gD=c0&7
gE=int32(int64(ip&gu<<(uint(gD)%32))|int64(int32(uint32(gB)>>(uint(c0&131064)%32))))
*_i32(a,uint32(c1))=gE
c2=gD+ar
gF=c1+int32(uint32(c2)>>3)
if uint32(c)<uint32(gF){goto an
}
c3=gF
ao:gG=1
gH=c2&7
*_i32(a,uint32(c3))=int32(int64(int32(uint32(gE)>>(uint(c2&131064)%32)))|int64(gG<<(uint(gH)%32)))
gI=gH+gG
gJ=c3+int32(uint32(gI)>>3)
if uint32(c)<uint32(gJ){goto ap
}
c4=gJ
aq:if uint32(c4)<uint32(c){goto ar
}
as:L= -70
l:if 4294967176<uint32(L){i=L
goto a
}
if l13==0{goto f
}
gL= *_i32(a,uint32(l1)+288)
if gL==0{goto f
}
if 4<=uint32(gL+L){goto f
}
return 0
a:return i
u:gS= *_i32(a,uint32(l1))
X=gS
goto v
w:if uint32(p)<4{i=y
goto a
}
if 31<uint32(l5){goto at
}
dd=1
au:aL=base.B2i32(4095<uint32(l5))+dd
switch aL-2{case 0:goto av
case 1:goto aw
default:}
gV=l5<<3|1
*_u8(a,uint32(e))=uint8(gV)
m:gX=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(e+aL))=uint8(gX)
h=aL+1
goto e
g:if 31<uint32(l5){goto ax
}
c9=1
ay:aK=base.B2i32(4095<uint32(l5))+c9
da=aK+l5
if uint32(da)<=uint32(p){goto az
}
dc= -70
aA:h=dc
goto e
ax:c9=2
goto ay
az:switch aK-2{case 0:goto aB
case 1:goto aC
default:}
gT=l5<<3
*_u8(a,uint32(e))=uint8(gT)
n:if l5!=0{goto aD
}
aE:dc=da
goto aA
aC: *_i32(a,uint32(e))=l5<<4|12
goto n
aB:db=4
gU=l5<<(uint(db)%32)|db
*_u16(a,uint32(e))=uint16(gU)
goto n
aD:base.MemoryCopy(m,e+aK,l4,l5)
goto aE
aw: *_i32(a,uint32(e))=l5<<4|13
goto m
av:gW=l5<<4|5
*_u16(a,uint32(e))=uint16(gW)
goto m
at:dd=2
goto au
x:aM=200
goto y
z:de=3
goto A
B:base.MemoryCopy(m,Y,l1+4,aN)
goto C
D:l=0
if uint32(A)<8{b7=l
goto o
}
dg=4
b=l0+dg
g=d+A-dg
aP=int32(*_u8(a,uint32(l0)))
if base.B2i32(uint32(int32(uint32(aP*l5)>>3)+8)<=uint32(A))&base.B2i32(uint32(aP)<12)==0{goto aF
}
switch aP-8{case 0,1,2:goto aG
case 3:goto aH
default:}
Q=base.I32_rem_s(l5,int32(3))
if Q<=0{goto aI
}
ew=0
if Q!=1{goto aJ
}
eE=l5
eF=ew
eG=l
aK:hl=int32(*_u8(a,uint32(eE+l4-1)))
bL= *_i32(a,uint32(b+hl<<2))
bM=int32(uint32(eF)>>(uint(bL)%32))|bL&-256
bN=bL+eG
aL:eH=bN&255
*_i32(a,uint32(d))=int32(uint32(bM)>>(uint(32-eH)%32))
S=l5-Q
bO=bM
bP=bN&7
ah=d+int32(uint32(eH)>>3)
aM:hm=base.I32_rem_s(S,int32(6))
if hm!=0{goto aN
}
bT=ah
bU=S
bV=bO
bW=bP
aO:if bU<=0{j=bT
n=bV
o=bW
goto b
}
bX=bT
eO=bV
eP=bW
aj=bU-6
aP:B=l4+aj
hq=int32(*_u8(a,uint32(B+5)))
q=2
bY= *_i32(a,uint32(b+hq<<(uint(q)%32)))
hr=int32(*_u8(a,uint32(B+4)))
bZ= *_i32(a,uint32(b+hr<<(uint(q)%32)))
b0=3
hs=int32(*_u8(a,uint32(B+b0)))
b1= *_i32(a,uint32(b+hs<<(uint(q)%32)))
eQ=int32(uint32(int32(uint32(int32(uint32(eO)>>(uint(bY)%32))|bY)>>(uint(bZ)%32))|bZ)>>(uint(b1)%32))|b1
eR=32
eS=b1+(bZ+(eP+bY))
eT=255
eU=eS&eT
*_i32(a,uint32(bX))=int32(uint32(eQ)>>(uint(eR-eU)%32))
eV=bX+int32(uint32(eU)>>(uint(b0)%32))
ht=int32(*_u8(a,uint32(B+q)))
eW= *_i32(a,uint32(b+ht<<(uint(q)%32)))
hu=int32(*_u8(a,uint32(B+1)))
b2= *_i32(a,uint32(b+hu<<(uint(q)%32)))
hv=int32(*_u8(a,uint32(B)))
b3= *_i32(a,uint32(b+hv<<(uint(q)%32)))
eX=b3+(b2+eW)
b4=int32(uint32(int32(uint32(eW)>>(uint(b2)%32))|b2)>>(uint(b3)%32))|int32(uint32(eQ)>>(uint(eX)%32))|b3
eY=7
eZ=eX+eS&eY
e0=eZ&eT
*_i32(a,uint32(eV))=int32(uint32(b4)>>(uint(eR-e0)%32))
e1=eZ&eY
e2=eV+int32(uint32(e0)>>(uint(b0)%32))
b5=6
if uint32(b5)<uint32(aj+b5){bX=e2
eO=b4
eP=e1
aj=aj-b5
goto aP
}
j=e2
n=b4
o=e1
b:e3=o-2147483647
e4=e3&15
*_i32(a,uint32(j))=int32(uint32(int32(uint32(n)>>1)|-2147483648)>>(uint(32-e4)%32))
e5=j+int32(uint32(e4)>>3)
if uint32(g)<uint32(e5){goto aQ
}
b6=e5
aR:if uint32(g)<=uint32(b6){b7=l
goto o
}
b7=base.B2i32(e3&7!=0)-d+b6
o:al=b7
goto I
aF:if l5&-2147483647!=1{goto aS
}
dh=l5-1
gY=int32(*_u8(a,uint32(l4+dh)))
aQ= *_i32(a,uint32(b+gY<<2))
di=aQ& -256
dj=aQ&255
*_i32(a,uint32(d))=int32(uint32(di)>>(uint(32-dj)%32))
dk=d+int32(uint32(dj)>>3)
if uint32(g)<uint32(dk){goto aT
}
dl=dk
aU:N=dh
aR=di
aS=aQ&7
Z=dl
aV:if N&3!=0{goto aW
}
aW=Z
aX=N
aY=aR
aZ=aS
aX:if aX<=0{j=aW
n=aY
o=aZ
goto b
}
a0=aW
ds=aY
dt=aZ
a1=aX+4
aY:aa=l4+a1
g1=int32(*_u8(a,uint32(aa-5)))
du=2
a2= *_i32(a,uint32(b+g1<<(uint(du)%32)))
g2=int32(*_u8(a,uint32(aa-6)))
a3= *_i32(a,uint32(b+g2<<(uint(du)%32)))
dv=int32(uint32(int32(uint32(ds)>>(uint(a2)%32))|a2)>>(uint(a3)%32))|a3&-256
dw=a3+(dt+a2)
dx=dw&255
*_i32(a,uint32(a0))=int32(uint32(dv)>>(uint(32-dx)%32))
dy=a0+int32(uint32(dx)>>3)
if uint32(g)<uint32(dy){goto aZ
}
a4=dy
a0:dz=7
g3=int32(*_u8(a,uint32(aa-dz)))
dA=2
dB= *_i32(a,uint32(b+g3<<(uint(dA)%32)))
g4=int32(*_u8(a,uint32(aa-8)))
a5= *_i32(a,uint32(b+g4<<(uint(dA)%32)))
dC=a5+dB
a6=int32(uint32(dB)>>(uint(a5)%32))|a5&-256|int32(uint32(dv)>>(uint(dC)%32))
dD=dC+dw&dz
dE=dD&255
*_i32(a,uint32(a4))=int32(uint32(a6)>>(uint(32-dE)%32))
dF=a4+int32(uint32(dE)>>3)
if uint32(g)<uint32(dF){goto a1
}
a7=dF
a2:dG=dD&7
dH=4
dI=a1-dH
if uint32(dH)<uint32(dI){a0=a7
ds=a6
dt=dG
a1=dI
goto aY
}
j=a7
n=a6
o=dG
goto b
aS:N=l5
aR=0
aS=l
Z=d
goto aV
aT:dl=g
goto aU
aW:gZ=int32(*_u8(a,uint32(l4+N-1)))
aT=2
aU= *_i32(a,uint32(b+gZ<<(uint(aT)%32)))
dm=N-aT
g0=int32(*_u8(a,uint32(l4+dm)))
aV= *_i32(a,uint32(b+g0<<(uint(aT)%32)))
dn=int32(uint32(int32(uint32(aR)>>(uint(aU)%32))|aU)>>(uint(aV)%32))|aV&-256
do=aV+(aS+aU)
dp=do&255
*_i32(a,uint32(Z))=int32(uint32(dn)>>(uint(32-dp)%32))
dq=Z+int32(uint32(dp)>>3)
if uint32(g)<uint32(dq){goto a3
}
dr=dq
a4:aW=dr
aX=dm
aY=dn
aZ=do&7
goto aX
a3:dr=g
goto a4
aZ:a4=g
goto a0
a1:a7=g
goto a2
aG:if l5&-2147483647!=1{goto a5
}
d8=l5-1
hc=int32(*_u8(a,uint32(l4+d8)))
bp= *_i32(a,uint32(b+hc<<2))
d9=bp& -256
ea=bp&255
*_i32(a,uint32(d))=int32(uint32(d9)>>(uint(32-ea)%32))
P=d8
bq=d9
br=bp&7
ae=d+int32(uint32(ea)>>3)
a6:if P&3!=0{goto a7
}
bv=ae
bw=P
bx=bq
by=br
a8:if bw<=0{j=bv
n=bx
o=by
goto b
}
bz=bv
ef=bx
eg=by
bA=bw+4
a9:af=l4+bA
hf=int32(*_u8(a,uint32(af-5)))
ag=2
bB= *_i32(a,uint32(b+hf<<(uint(ag)%32)))
hg=int32(*_u8(a,uint32(af-6)))
bC= *_i32(a,uint32(b+hg<<(uint(ag)%32)))
eh=int32(uint32(int32(uint32(ef)>>(uint(bB)%32))|bB)>>(uint(bC)%32))|bC
ei=32
ej=bC+(eg+bB)
ek=255
el=ej&ek
*_i32(a,uint32(bz))=int32(uint32(eh)>>(uint(ei-el)%32))
em=3
en=bz+int32(uint32(el)>>(uint(em)%32))
bD=7
hh=int32(*_u8(a,uint32(af-bD)))
eo= *_i32(a,uint32(b+hh<<(uint(ag)%32)))
hi=int32(*_u8(a,uint32(af-8)))
bE= *_i32(a,uint32(b+hi<<(uint(ag)%32)))
ep=bE+eo
bF=int32(uint32(eo)>>(uint(bE)%32))|int32(uint32(eh)>>(uint(ep)%32))|bE
eq=ep+ej&bD
er=eq&ek
*_i32(a,uint32(en))=int32(uint32(bF)>>(uint(ei-er)%32))
es=eq&bD
et=en+int32(uint32(er)>>(uint(em)%32))
eu=4
ev=bA-eu
if uint32(eu)<uint32(ev){bz=et
ef=bF
eg=es
bA=ev
goto a9
}
j=et
n=bF
o=es
goto b
aH:if l5&-2147483647!=1{goto ba
}
dJ=l5-1
g5=int32(*_u8(a,uint32(l4+dJ)))
a8= *_i32(a,uint32(b+g5<<2))
dK=a8& -256
dL=a8&255
*_i32(a,uint32(d))=int32(uint32(dK)>>(uint(32-dL)%32))
O=dJ
a9=dK
ba=a8&7
ab=d+int32(uint32(dL)>>3)
bb:if O&3!=0{goto bc
}
be=ab
bf=O
bg=a9
bh=ba
bd:if bf<=0{j=be
n=bg
o=bh
goto b
}
bi=be
dQ=bg
dR=bh
bj=bf+4
be:ac=l4+bj
g8=int32(*_u8(a,uint32(ac-5)))
ad=2
bk= *_i32(a,uint32(b+g8<<(uint(ad)%32)))
g9=int32(*_u8(a,uint32(ac-6)))
bl= *_i32(a,uint32(b+g9<<(uint(ad)%32)))
dS= -256
dT=int32(uint32(int32(uint32(dQ)>>(uint(bk)%32))|bk)>>(uint(bl)%32))|bl&dS
dU=32
dV=bl+(dR+bk)
dW=255
dX=dV&dW
*_i32(a,uint32(bi))=int32(uint32(dT)>>(uint(dU-dX)%32))
dY=3
dZ=bi+int32(uint32(dX)>>(uint(dY)%32))
bm=7
ha=int32(*_u8(a,uint32(ac-bm)))
d0= *_i32(a,uint32(b+ha<<(uint(ad)%32)))
hb=int32(*_u8(a,uint32(ac-8)))
bn= *_i32(a,uint32(b+hb<<(uint(ad)%32)))
d1=bn+d0
bo=int32(uint32(d0)>>(uint(bn)%32))|bn&dS|int32(uint32(dT)>>(uint(d1)%32))
d2=d1+dV&bm
d3=d2&dW
*_i32(a,uint32(dZ))=int32(uint32(bo)>>(uint(dU-d3)%32))
d4=d2&bm
d5=dZ+int32(uint32(d3)>>(uint(dY)%32))
d6=4
d7=bj-d6
if uint32(d6)<uint32(d7){bi=d5
dQ=bo
dR=d4
bj=d7
goto be
}
j=d5
n=bo
o=d4
goto b
ba:O=l5
a9=0
ba=l
ab=d
goto bb
bc:g6=int32(*_u8(a,uint32(l4+O-1)))
bb=2
bc= *_i32(a,uint32(b+g6<<(uint(bb)%32)))
dM=O-bb
g7=int32(*_u8(a,uint32(l4+dM)))
bd= *_i32(a,uint32(b+g7<<(uint(bb)%32)))
dN=int32(uint32(int32(uint32(a9)>>(uint(bc)%32))|bc)>>(uint(bd)%32))|bd&-256
dO=bd+(ba+bc)
dP=dO&255
*_i32(a,uint32(ab))=int32(uint32(dN)>>(uint(32-dP)%32))
be=ab+int32(uint32(dP)>>3)
bf=dM
bg=dN
bh=dO&7
goto bd
a5:P=l5
bq=0
br=l
ae=d
goto a6
a7:hd=int32(*_u8(a,uint32(l4+P-1)))
bs=2
bt= *_i32(a,uint32(b+hd<<(uint(bs)%32)))
eb=P-bs
he=int32(*_u8(a,uint32(l4+eb)))
bu= *_i32(a,uint32(b+he<<(uint(bs)%32)))
ec=int32(uint32(int32(uint32(bq)>>(uint(bt)%32))|bt)>>(uint(bu)%32))|bu
ed=bu+(br+bt)
ee=ed&255
*_i32(a,uint32(ae))=int32(uint32(ec)>>(uint(32-ee)%32))
bv=ae+int32(uint32(ee)>>3)
bw=eb
bx=ec
by=ed&7
goto a8
aI:S=l5
bO=0
bP=l
ah=d
goto aM
aJ:bG=l5
ex=ew
ey=l
ez=Q&2147483646
bf:eA=bG+l4
R=2
hj=int32(*_u8(a,uint32(eA-R)))
bH= *_i32(a,uint32(b+hj<<(uint(R)%32)))
hk=int32(*_u8(a,uint32(eA-1)))
bI= *_i32(a,uint32(b+hk<<(uint(R)%32)))
bJ=bH+(bI+ey)
eB= -256
bK=bH&eB|int32(uint32(bI&eB|int32(uint32(ex)>>(uint(bI)%32)))>>(uint(bH)%32))
eC=bG-R
eD=ez-R
if eD!=0{bG=eC
ex=bK
ey=bJ
ez=eD
goto bf
}
if Q&1==0{bM=bK
bN=bJ
goto aL
}
eE=eC
eF=bK
eG=bJ
goto aK
aN:eI=l4+S
hn=int32(*_u8(a,uint32(eI-1)))
ai=2
bQ= *_i32(a,uint32(b+hn<<(uint(ai)%32)))
ho=int32(*_u8(a,uint32(eI-ai)))
bR= *_i32(a,uint32(b+ho<<(uint(ai)%32)))
eJ=3
eK=S-eJ
hp=int32(*_u8(a,uint32(l4+eK)))
bS= *_i32(a,uint32(b+hp<<(uint(ai)%32)))
eL=int32(uint32(int32(uint32(int32(uint32(bO)>>(uint(bQ)%32))|bQ)>>(uint(bR)%32))|bR)>>(uint(bS)%32))|bS
eM=bS+(bR+(bP+bQ))
eN=eM&255
*_i32(a,uint32(ah))=int32(uint32(eL)>>(uint(32-eN)%32))
bT=ah+int32(uint32(eN)>>(uint(eJ)%32))
bU=eK
bV=eL
bW=eM&7
goto aO
aQ:b6=g
goto aR
E:U=s
goto d
F:U=D
goto d
G:U=T
goto d
H:U=ak
goto d
J:return 0
i:if 1023<uint32(u){goto bg
}
fg=3
bh:if uint32(z)<uint32(base.B2i32(16383<uint32(u))+fg){goto bi
}
fl=4
cc=l5<<(uint(fl)%32)
switch z-fl{case 0:goto bj
case 1:goto bk
default:}
fm=cc+X+u<<14
*_u16(a,uint32(l10)+3)=uint16(fm)
hA=int32(uint32(fm)>>16)
*_u8(a,uint32(l10)+5)=uint8(hA)
p: *_i32(a,uint32(l14))=1
h=al+d-e
goto e
K:fc=2
goto L
M:switch ca-2{case 0:goto bl
case 1:goto bm
default:}
hw=l5<<3
*_u8(a,uint32(e))=uint8(hw)
q:if l5!=0{goto bn
}
bo:ff=fd
goto N
bm: *_i32(a,uint32(e))=l5<<4|12
goto q
bl:fe=4
hx=l5<<(uint(fe)%32)|fe
*_u16(a,uint32(e))=uint16(hx)
goto q
bn:base.MemoryCopy(m,e+ca,l4,l5)
goto bo
bg:fg=4
goto bh
bi:if 31<uint32(l5){goto bp
}
fh=1
bq:cb=base.B2i32(4095<uint32(l5))+fh
fi=cb+l5
if uint32(fi)<=uint32(p){goto br
}
fk= -70
bs:h=fk
goto e
bp:fh=2
goto bq
br:switch cb-2{case 0:goto bt
case 1:goto bu
default:}
hy=l5<<3
*_u8(a,uint32(e))=uint8(hy)
r:if l5!=0{goto bv
}
bw:fk=fi
goto bs
bu: *_i32(a,uint32(e))=l5<<4|12
goto r
bt:fj=4
hz=l5<<(uint(fj)%32)|fj
*_u16(a,uint32(e))=uint16(hz)
goto r
bv:base.MemoryCopy(m,e+cb,l4,l5)
goto bw
bk:hB=int32(uint32(u)>>10)
*_u8(a,uint32(l10)+7)=uint8(hB)
*_i32(a,uint32(l10)+3)=cc+X+u<<22+12
goto p
bj: *_i32(a,uint32(e))=cc+X+u<<18+8
goto p
O:return h
P:return 0
j:gP=3
gQ=h+gO+gP
gR=l16+gQ<<(uint(gP)%32)-20
*_u16(a,uint32(l10))=uint16(gR)
iq=int32(uint32(gR)>>16)
*_u8(a,uint32(l10)+2)=uint8(iq)
i=gQ
goto a
Q:if!(uint32(f)<=32511){hD=255
*_u8(a,uint32(k))=uint8(hD)
hE=f-32512
*_u16(a,uint32(k)+1)=uint16(hE)
E=k+3
goto k
}
*_u8(a,uint32(k)+1)=uint8(f)
hC=int32(uint32(f)>>8)|128
*_u8(a,uint32(k))=uint8(hC)
E=k+2
goto k
R:hF= *_i32(a,uint32(l1)+284)
if uint32(aJ-am)<uint32(hF){i=y
goto a
}
hG= *_i32(a,uint32(l1)+140)
hH= *_i32(a,uint32(l1)+144)
hI= *_i32(a,uint32(l1)+136)
hJ=hG<<4+hH<<2+hI<<6
*_u8(a,uint32(E))=uint8(hJ)
fn= *_i32(a,uint32(l1)+284)
if fn!=0{goto bx
}
by:hK= *_i32(a,uint32(l1)+284)
v=am+hK
goto S
bx:base.MemoryCopy(m,am,l1+148,fn)
goto by
T:fp=cf<<(uint(an-cf)%32)
goto U
V:fu=ao<<(uint(aq-ao)%32)
goto W
X:fy=cj<<(uint(ar-cj)%32)
goto Y
Z:cl=c
goto aa
ab:F=c
goto ac
ad:cq=24
fQ=0
au=int32(*_u8(a,uint32(ch)))
if uint32(au)<uint32(cq){goto bz
}
if au==24{av=G
ct=F
aw=cq
cu=fQ
cv=at
goto s
}
cr=au-24
hX= *_i32(a,uint32(cr<<2)+uint32(_consts[101]))
hY= *_i32(a,uint32(V))
fR=int32(int64(hX&hY<<(uint(G)%32))|int64(at))
*_i32(a,uint32(F))=fR
cs=G+cr
fS=F+int32(uint32(cs)>>3)
if uint32(c)<uint32(fS){goto bA
}
fT=fS
bB:av=cs&7
ct=fT
aw=cq
cu=cr
cv=int32(uint32(fR)>>(uint(cs&-8)%32))
s:hZ= *_i32(a,uint32(aw<<2)+uint32(_consts[101]))
h0= *_i32(a,uint32(V))
cw=int32(int64(hZ&int32(uint32(h0)>>(uint(cu)%32))<<(uint(av)%32))|int64(cv))
cx=ct
ax=av+aw
goto ae
bz:av=G
ct=F
aw=au
cu=fQ
cv=at
goto s
bA:fT=c
goto bB
af:cy=c
goto ag
ah:w=f<<3+l2-16
ay=fL
fY=fX
W=f-2
cz=cy
cA=fW
az=fP
aA=fN
bC:x=int32(*_u8(a,uint32(l8+W)))
aB=3
fZ=fv+x<<(uint(aB)%32)
h3= *_i32(a,uint32(fZ))
f0=int32(*_u8(a,uint32(l7+W)))
f1=fq+f0<<(uint(aB)%32)
h4= *_i32(a,uint32(f1))
f2=int32(*_u8(a,uint32(W+l6)))
h5= *_i32(a,uint32(fZ)+4)
f3=16
cB=int32(uint32(h5+aA)>>(uint(f3)%32))
f4=2
h6= *_i32(a,uint32(cB<<(uint(f4)%32))+uint32(_consts[101]))
h7= *_i32(a,uint32(f1)+4)
cC=int32(uint32(h7+az)>>(uint(f3)%32))
h8= *_i32(a,uint32(cC<<(uint(f4)%32))+uint32(_consts[101]))
f5=cA+cB
f6=int32(int64(int32(int64(h6&aA<<(uint(cA)%32))|int64(fY)))|int64(h8&az<<(uint(f5)%32)))
*_i32(a,uint32(cz))=f6
f7=fA+f2<<(uint(aB)%32)
h9= *_i32(a,uint32(f7))
cD=f5+cC
f8=cz+int32(uint32(cD)>>(uint(aB)%32))
if uint32(c)<uint32(f8){goto bD
}
cE=f8
bE:ia= *_i32(a,uint32(f7)+4)
cF=int32(uint32(ia+ay)>>16)
ib= *_i32(a,uint32(cF<<2)+uint32(_consts[101]))
f9=cD&7
ga=int32(int64(ib&ay<<(uint(f9)%32))|int64(int32(uint32(f6)>>(uint(cD&262136)%32))))
*_i32(a,uint32(cE))=ga
cG=cF+f9
gb=cE+int32(uint32(cG)>>3)
if uint32(c)<uint32(gb){goto bF
}
aC=gb
bG:cH=int32(*_u8(a,uint32(f2)+uint32(_consts[100])))
ic= *_i32(a,uint32(cH<<2)+uint32(_consts[101]))
id=int32(*_u16(a,uint32(w+4)))
gc=cG&7
cI=int32(int64(ic&id<<(uint(gc)%32))|int64(int32(uint32(ga)>>(uint(cG&131064)%32))))
aD=cH+gc
I=1
gd=int32(*_u16(a,uint32(ce+int32(uint32(az)>>(uint(cC)%32))<<(uint(I)%32)+h4<<(uint(I)%32))))
ge=int32(*_u16(a,uint32(cg+int32(uint32(aA)>>(uint(cB)%32))<<(uint(I)%32)+h3<<(uint(I)%32))))
gf=int32(*_u16(a,uint32(ci+int32(uint32(ay)>>(uint(cF)%32))<<(uint(I)%32)+h9<<(uint(I)%32))))
cJ=int32(*_u8(a,uint32(f0)+uint32(_consts[102])))
if uint32(cJ+cH)<25{goto bH
}
*_i32(a,uint32(aC))=cI
gg=aC+int32(uint32(aD)>>3)
if uint32(c)<uint32(gg){goto bI
}
gh=gg
bJ:cK=gh
gi=int32(uint32(cI)>>(uint(aD&504)%32))
cL=aD&7
bK:ie= *_i32(a,uint32(cJ<<2)+uint32(_consts[101]))
ig=int32(*_u16(a,uint32(w+6)))
gj=int32(int64(ie&ig<<(uint(cL)%32))|int64(gi))
*_i32(a,uint32(cK))=gj
cM=cJ+cL
gk=cK+int32(uint32(cM)>>3)
if uint32(c)<uint32(gk){goto bL
}
J=gk
bM:aE=int32(uint32(gj)>>(uint(cM&1016)%32))
K=cM&7
if 25<uint32(cd){goto bN
}
il= *_i32(a,uint32(x<<2)+uint32(_consts[101]))
im= *_i32(a,uint32(w))
cT=J
cU=int32(int64(il&im<<(uint(K)%32))|int64(aE))
aH=K+x
bO: *_i32(a,uint32(cT))=cU
gq=cT+int32(uint32(aH)>>3)
if uint32(c)<uint32(gq){goto bP
}
cV=gq
bQ:gr=aH&7
gs=int32(uint32(cU)>>(uint(aH&504)%32))
gt=W-1
if uint32(gt)<uint32(f){w=w-8
ay=gf
fY=gs
W=gt
cz=cV
cA=gr
az=gd
aA=ge
goto bC
}
gu=gf
gv=gs
cW=cV
cX=gr
gw=gd
gx=ge
goto ai
bD:cE=c
goto bE
bF:aC=c
goto bG
bH:cK=aC
gi=cI
cL=aD
goto bK
bI:gh=c
goto bJ
bL:J=c
goto bM
bN:gl=0
if uint32(x)<24{goto bR
}
cN=24
if x==cN{aF=K
cQ=J
cR=aE
aG=cN
cS=gl
goto t
}
cO=x-24
ih= *_i32(a,uint32(cO<<2)+uint32(_consts[101]))
ii= *_i32(a,uint32(w))
gm=int32(int64(ih&ii<<(uint(K)%32))|int64(aE))
*_i32(a,uint32(J))=gm
cP=K+cO
gn=J+int32(uint32(cP)>>3)
if uint32(c)<uint32(gn){goto bS
}
gp=gn
bT:aF=cP&7
cQ=gp
cR=int32(uint32(gm)>>(uint(cP&-8)%32))
aG=cN
cS=cO
t:ij= *_i32(a,uint32(aG<<2)+uint32(_consts[101]))
ik= *_i32(a,uint32(w))
cT=cQ
cU=int32(int64(ij&int32(uint32(ik)>>(uint(cS)%32))<<(uint(aF)%32))|int64(cR))
aH=aF+aG
goto bO
bR:aF=K
cQ=J
cR=aE
aG=x
cS=gl
goto t
bS:gp=c
goto bT
bP:cV=c
goto bQ
aj:cZ=c
goto ak
al:c1=c
goto am
an:c3=c
goto ao
ap:c4=c
goto aq
ar:gK=c4+base.B2i32(gI&7!=0)-v
if gK!=0{L=gK
goto l
}
goto as
f:gM=v+L
gN=0
if gM-E<4{i=gN
goto a
}
*_i32(a,uint32(l15))=1
aI=gM-k
if 4294967176<uint32(aI){goto bU
}
if aI==0{i=gN
goto a
}
gO=aI
goto j
bU:return aI
}
func Fn15538(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var au,b,I,J,p,K,L,N,O,P,Q,R,S,d,k,q int32
var r,c,s,t,T,U,V,av,aw,l,ax,ay,az,aA,aB,j int32
var n,o,aC,aD,aE,W,aF,u,aG,X,aH,aI,Y,aJ,Z,aK int32
var v,g,aL,aM,aa,ab,aN,e,w,ac,x,y,ad,ae,f,z int32
var af,aO,ag,ah,A,ai,aj,B,ak,al,C,am,an,D,ao,ap int32
var E,aq,ar,F,as,G,at,h,i,aP,aQ,aR,H int32
_,_,_,_,_=av,ax,aA,aN,aQ
au=m.G0
b=au-16
m.G0=b
if l1==0{goto c
}
if l3&1!=0{goto k
}
I=24056320
l:if l3&4!=0{p=I
goto g
}
if l3&8!=0{p=24056448
goto g
}
if l3&1!=0{goto m
}
J=24056704
n:p=J
g:if l2==0{goto c
}
K=l1+l2
L=b+14
N=b+13
O=b+12
P=b+11
Q=b+10
R=b+9
S=b+8
d=l1
o:k=0
q=d
r= -1
p:c=k+d
s=int32(*_i8(a,uint32(c)))
if 0<=s{goto q
}
if l3&2!=0{l=r
goto h
}
T=r
r:U=1
V=k+U
if uint32(d+(0-l1)+V)<uint32(l2){k=V
q=q+U
r=T
goto p
}
if uint32(d+K-d)<=uint32(d){goto c
}
av=Fn15539(m,l0,K-d,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto d
}
c:m.G0=b+16
return
k:I=24056192
goto l
m:J=24056576
goto n
h:if uint32(d)<uint32(c){goto s
}
t:if 0<=l{goto u
}
*_i32(a,uint32(b))=4
if c==0{goto i
}
if b==0{goto i
}
j=int32(*_i8(a,uint32(c)))
n=j&255
o= *_i32(a,uint32(b))
if 0<=j{goto v
}
if o<2{goto a
}
aC=int32(*_i8(a,uint32(c)+1))
if-65<aC{goto a
}
if uint32(j)<=4294967263{goto w
}
if o==2{goto a
}
aE=int32(*_i8(a,uint32(c)+2))
if-65<aE{goto a
}
if uint32(j)<=4294967279{goto x
}
if uint32(o)<4{goto a
}
aH=int32(*_i8(a,uint32(c)+3))
if-65<aH{goto a
}
*_i32(a,uint32(b))=4
aI=int32(*_u8(a,uint32(c)+1))
Y=n<<18&1835008|aI&63<<12
if uint32(Y-1114112)<4293918720{goto a
}
aJ=int32(*_u8(a,uint32(c)+3))
Z=63
aK=int32(*_u8(a,uint32(c)+2))
g=aJ&Z|aK&Z<<6|Y
e:aL=120
*_u8(a,uint32(b)+6)=uint8(aL)
aM=8998
*_u16(a,uint32(b)+4)=uint16(aM)
aa=65533
if g&2147483646==65534{goto y
}
ab=g
z:aN=base.B2i32(g<0)
if g<0{goto A
}
e=ab
B:w=e&65280
if w!=0{goto C
}
ac=0
D:x=e&16711680
if x!=0{goto E
}
y=ac
F:if w!=0{goto G
}
ad=e
H:if x!=0{goto I
}
ae=ad
J:if ae&15790320!=0{goto K
}
f=y
L:z=int32(uint32(e)>>(uint(f)%32))&15
if uint32(z)<10{goto M
}
af=z+55
N: *_u8(a,uint32(b)+7)=uint8(af)
aO= *_i32(a,uint32(b))
if g<0{goto O
}
ag=aO
P:if f==0{h=b+7
i=S
goto b
}
ah=f-4
A=int32(uint32(e)>>(uint(ah)%32))&15
if uint32(A)<10{goto Q
}
ai=A+55
R: *_u8(a,uint32(b)+8)=uint8(ai)
if ah==0{h=S
i=R
goto b
}
aj=f-8
B=int32(uint32(e)>>(uint(aj)%32))&15
if uint32(B)<10{goto S
}
ak=B+55
T: *_u8(a,uint32(b)+9)=uint8(ak)
if aj==0{h=R
i=Q
goto b
}
al=f-12
C=int32(uint32(e)>>(uint(al)%32))&15
if uint32(C)<10{goto U
}
am=C+55
V: *_u8(a,uint32(b)+10)=uint8(am)
if al==0{h=Q
i=P
goto b
}
an=f-16
D=int32(uint32(e)>>(uint(an)%32))&15
if uint32(D)<10{goto W
}
ao=D+55
X: *_u8(a,uint32(b)+11)=uint8(ao)
if an==0{h=P
i=O
goto b
}
ap=f-20
E=int32(uint32(e)>>(uint(ap)%32))&15
if uint32(E)<10{goto Y
}
aq=E+55
Z: *_u8(a,uint32(b)+12)=uint8(aq)
if ap==0{h=O
i=N
goto b
}
ar=f-24
F=int32(uint32(e)>>(uint(ar)%32))&15
if uint32(F)<10{goto aa
}
as=F+55
ab: *_u8(a,uint32(b)+13)=uint8(as)
if ar==0{h=N
i=L
goto b
}
G=int32(uint32(e)>>(uint(f-28)%32))&15
if uint32(G)<10{goto ac
}
at=G+55
ad: *_u8(a,uint32(b)+14)=uint8(at)
h=L
i=b+15
b:aP=59
*_u8(a,uint32(i))=uint8(aP)
aQ=Fn15539(m,l0,h-b-2,b+4)
a=m.M
aR=m.ExcPending
if aR!=0{goto d
}
H=d+ag+k
ae:if uint32(H-l1)<uint32(l2){d=H
goto o
}
goto c
q:t=int32(*_i8(a,uint32(s+p)))
if t<0{T=t
goto r
}
l=t
goto h
d:return
s:ax=Fn15539(m,l0,q-d,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto d
}
goto t
u:if s==0{goto c
}
az=int32(*_i8(a,uint32(l)+uint32(_consts[103])))
aA=Fn15539(m,l0,az,l+24056833)
a=m.M
aB=m.ExcPending
if aB!=0{goto d
}
H=c+1
goto ae
f:g=v
goto e
j:v= -1
goto f
a: *_i32(a,uint32(b))=0
goto j
i:if b==0{goto j
}
goto a
v:if o<=0{goto a
}
*_i32(a,uint32(b))=1
g=n
goto e
w:if uint32(j)<4294967234{goto a
}
*_i32(a,uint32(b))=2
aD=int32(*_u8(a,uint32(c)+1))
g=n<<6&1984|aD&63
goto e
x: *_i32(a,uint32(b))=3
W=n<<12&61440
aF=int32(*_u8(a,uint32(c)+1))
u=W|aF&63<<6
if uint32(u)<2048{goto a
}
aG=int32(*_u8(a,uint32(c)+2))
X=u|aG&63
if uint32(u)<55296{v=X
goto f
}
if uint32(W)<57344{goto a
}
v=X
goto f
y:ab=aa
goto z
A:e=aa
goto B
C:ac=8
goto D
E:y=16
goto F
G:ad=w
goto H
I:ae=x
goto J
K:f=y|4
goto L
M:af=z|48
goto N
O:ag=1
goto P
Q:ai=A|48
goto R
S:ak=B|48
goto T
U:am=C|48
goto V
W:ao=D|48
goto X
Y:aq=E|48
goto Z
aa:as=F|48
goto ab
ac:at=G|48
goto ad
}
func Fn15781(m*base.Module,l0 int32){a:=m.M
var w,am,d,e,x,J,K,y,L,N,f,O,P,z,i,an int32
var Q,j,k,ao,A,R,B,S,T,U,l,V,W,X,b,ap int32
var aq,n,ar,o,g,Y,Z,C,aa,h,ab,D,ac,p,as,q int32
var r,at,E,ad,F,G,ae,au,af,av,s,H,t,ag,ah,ai int32
var aj,ak,c,aw,ax,u,ay,I,v,al int32
_,_=ao,at
w=0
am=m.G0
d=am-32
m.G0=d
e= *_i32(a,uint32(l0)+4)
x=int32(*_u8(a,uint32(e)))
J=x-42
if 21<uint32(J){goto f
}
if int32(1)<<(uint(J)%32)&2097155==0{goto f
}
K= *_i32(a,uint32(l0)+32)
if K==0{goto g
}
switch x-42{case 0:goto j
case 1:goto k
default:case 21:y=3
goto c
}
g: *_i32(a,uint32(l0)+4)=e+1
d:m.G0=d+32
return
f:if x!=123{goto d
}
L=e+1
*_i32(a,uint32(l0)+4)=L
N=int32(*_u8(a,uint32(e)+1))
if uint32((N-58)&255)<246{l=L
goto e
}
f=e+2
O=N
P=w
z=0
l:if 214748365<=z{goto m
}
*_i32(a,uint32(l0)+4)=f
j=z*10
k=O&255
ao=base.B2i32(-2147483601-k<j)
if-2147483601-k<j{goto n
}
A=P
o:if-2147483601-k<j{goto p
}
R=k-48
q:B=R+j
S=int32(*_u8(a,uint32(f)))
T=f+1
if uint32((S-48)&255)<10{f=T
O=S
P=A
z=B
goto l
}
U=T-1
if A!=0{l=U
goto e
}
if 0<=B{o=B
goto h
}
l=U
e:V=1450
*_i32(a,uint32(l0)+12)=V
W= *_i32(a,uint32(l0))
X=8666470
*_i32(a,uint32(d)+16)=X
b=0
ap=Fn15158(m,b,b,b,b,b,14,V,3,b,X,W,b,l-W,9740734,d+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<=ap{o=b
goto h
}
*_i32(a,uint32(l0)+12)=2
n=0
Fn15147(m,n,n,n,14,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
o=b
h:g= *_i32(a,uint32(l0)+4)
Y=int32(*_u8(a,uint32(g)))
if Y!=44{s=g
H=Y
t=w
goto i
}
Z=g+1
*_i32(a,uint32(l0)+4)=Z
C=int32(*_u8(a,uint32(g)+1))
if C==125{ag=Z
ah=2147483647
goto r
}
if uint32((C-58)&255)<246{goto b
}
aa=0
h=g+2
ab=C
D=aa
ac=aa
s:if 214748365<=D{goto t
}
*_i32(a,uint32(l0)+4)=h
q=D*10
r=ab&255
at=base.B2i32(-2147483601-r<q)
if-2147483601-r<q{goto u
}
E=ac
v:if-2147483601-r<q{goto w
}
ad=r-48
x:F=ad+q
G=int32(*_u8(a,uint32(h)))
ae=h+1
if uint32((G-48)&255)<10{h=ae
ab=G
D=F
ac=E
goto s
}
if E!=0{goto b
}
if F<0{goto b
}
s=ae-1
H=G
t=F
i:if H&255!=125{goto y
}
ag=s
ah=t
r: *_i32(a,uint32(l0)+4)=ag+1
I=ah
z:v= *_i32(a,uint32(l0)+32)
if v==0{goto d
}
*_i32(a,uint32(v)+12)=o
*_i32(a,uint32(v)+8)=8
if I!=0{goto A
}
al=o
B: *_i32(a,uint32(v)+16)=al
goto d
c: *_i32(a,uint32(K)+8)=y
goto g
k:y=5
goto c
j:y=4
goto c
m:i=f
C: *_i32(a,uint32(l0)+4)=i
an=int32(*_u8(a,uint32(i)))
Q=i+1
if uint32((an-48)&255)<10{i=Q
goto C
}
l=Q-1
goto e
n:A=1
goto o
p:R=0
goto q
a:return
y:ai=1450
*_i32(a,uint32(l0)+12)=ai
aj= *_i32(a,uint32(l0))
ak=8666490
*_i32(a,uint32(d))=ak
c=0
aw=Fn15158(m,c,c,c,c,c,14,ai,3,c,ak,aj,c,s-aj,9740734,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<0{goto D
}
E:I=t
goto z
b: *_i32(a,uint32(l0)+12)=1450
Fn15752(m,l0,8666470)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
af= *_i32(a,uint32(l0)+4)
av=int32(*_u8(a,uint32(af)))
s=af
H=av
t=w
goto i
t:p=h
F: *_i32(a,uint32(l0)+4)=p
as=int32(*_u8(a,uint32(p)))
if uint32((as-48)&255)<10{p=p+1
goto F
}
goto b
u:E=1
goto v
w:ad=0
goto x
D: *_i32(a,uint32(l0)+12)=2
u=0
Fn15147(m,u,u,u,14,u)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto E
A:al=I
goto B
}
func Fn15903(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ac,ad,ae,v,af,ag,n,w,ah,x,b,y,z,ai,aj,ak int32
var al,A,am,an,ao,B,ap,aq,ar,as,at,au,av,aw,ax,C int32
var o,ay,c,D,E,az,aA,aB,aC,aD,F,aE,aF,aG,aH,aI int32
var aJ,aK,G,aL,aM,d,H,aN,aO,aP,aQ,p,I,aR,aS,aT int32
var e,J,f,K,L,aU,aV,aW,aX,aY,N,aZ,a0,a1,O,a2 int32
var a3,g,P,a4,a5,a6,a7,q,a8,a9,Q,ba,bb,h,r,i int32
var R,bc,bd,be,bf,S,T,bg,bh,bi,s,U,j,V,W,bj int32
var bk,bl,bm,X,bn,bo,bp,Y,bq,br,Z,bs,bt,k,t,l int32
var aa,bu,bv,bw,bx,ab,by,bz,u,bA,bB,bC int32
_=bA
ac=m.G0
ad=m.G4
if ac-ad<65536{goto q
}
ae=m.G0
m.G0=ae-32
*_i32(a,uint32(l0))=0
if l2!=0{goto r
}
at= *_i32(a,uint32(l1))
switch at-1{case 0:goto s
case 1:goto t
default:}
f:bC=m.G0
m.G0=bC+32
return
q:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l0))=u
bA=Fn15602(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto f
g: *_i32(a,uint32(l0))=s
U= *_i32(a,uint32(l2)+36)
if U!=0{goto u
}
Y= *_i32(a,uint32(l2)+8)
if Y!=0{t=Y
l=0
goto h
}
bq=Fn15592(m,0,9542285)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
k=bq
i:t=k
l=k
h:aa=Fn15592(m,s,t)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0))=aa
if l!=0{goto v
}
ab=aa
w:by=Fn15592(m,ab,9614761)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
u=by
goto b
c:R=Fn15592(m,w,r)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l0))=R
if i!=0{goto x
}
S=R
y:T=Fn15592(m,S,9716804)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l0))=T
bh=Fn15592(m,T,9581499)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
s=bh
goto g
d:r=h
i=h
goto c
j:ba=Fn15592(m,Q,9542285)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
h=ba
goto d
r:v= *_i32(a,uint32(l2)+4)
if 2<=uint32(v-1){goto z
}
if v==2{goto A
}
ar=Fn15578(m,9581371)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
s=ar
goto g
z:af=Fn15578(m,9844351)
a=m.M
ag=m.ExcPending
if ag==0{*_i32(a,uint32(l0))=af
goto f
}
a:return
A:n= *_i32(a,uint32(l2)+20)
w=Fn15578(m,9581371)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0))=w
x= *_i32(a,uint32(n)+36)
if x!=0{goto B
}
B= *_i32(a,uint32(n)+8)
if B!=0{r=B
i=0
goto c
}
ap=Fn15592(m,0,9542285)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h=ap
goto d
B:b= *_i32(a,uint32(n)+8)
y= *_i32(a,uint32(x)+8)
if y==0{goto C
}
ai=Fn15578(m,8391101)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn15592(m,ai,y)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
A=Fn15592(m,ak,8390771)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if b==0{Q=A
goto j
}
an=Fn15592(m,A,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=an
goto d
C:z=0
if b!=0{r=b
i=z
goto c
}
Q=z
goto j
k: *_i32(a,uint32(l0))=e
J= *_i32(a,uint32(l1)+108)
f= *_i32(a,uint32(J)+12)
K= *_i32(a,uint32(J)+16)
if K==0{goto D
}
aV=Fn15578(m,8391101)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn15592(m,aV,K)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
N=Fn15592(m,aX,8390771)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if f==0{O=N
goto l
}
a0=Fn15592(m,N,f)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
g=a0
E:P=Fn15592(m,e,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l0))=P
if g==0{q=P
goto m
}
a5= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[a5].(func(*base.Module,int32))(m,g)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l0))
q=a7
m:a8=Fn15592(m,q,9614761)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
u=a8
goto b
e:I=Fn15592(m,p,9716804)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l0))=I
aS=Fn15592(m,I,9581499)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e=aS
goto k
n:H=Fn15592(m,o,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0))=H
if d==0{p=H
goto e
}
aO= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[aO].(func(*base.Module,int32))(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0))
p=aQ
goto e
o:aL=Fn15592(m,G,9542285)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
d=aL
goto n
s:aJ=Fn15578(m,9844351)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
u=aJ
goto b
t:au= *_i32(a,uint32(l1)+108)
av= *_i32(a,uint32(au))
if av==2{goto F
}
aH=Fn15578(m,9581371)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
e=aH
goto k
F:aw= *_i32(a,uint32(l1)+100)
ax= *_i32(a,uint32(l1)+96)
C= *_i32(a,uint32(aw+ax<<2))
o=Fn15578(m,9581371)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l0))=o
c= *_i32(a,uint32(C)+12)
D= *_i32(a,uint32(C)+16)
if D==0{goto G
}
aA=Fn15578(m,8391101)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn15592(m,aA,D)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
F=Fn15592(m,aC,8390771)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if c==0{G=F
goto o
}
aF=Fn15592(m,F,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d=aF
goto n
G:if c==0{goto H
}
E=Fn15592(m,o,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l0))=E
p=E
goto e
H:G=0
goto o
l:a2=Fn15592(m,O,9542285)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
g=a2
goto E
D:if f==0{goto I
}
L=Fn15592(m,e,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l0))=L
q=L
goto m
I:O=0
goto l
x:bd= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[bd].(func(*base.Module,int32))(m,i)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0))
S=bf
goto y
p:bs=Fn15592(m,Z,9542285)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
k=bs
goto i
u:j= *_i32(a,uint32(l2)+8)
V= *_i32(a,uint32(U)+8)
if V==0{goto J
}
bj=Fn15578(m,8391101)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn15592(m,bj,V)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
X=Fn15592(m,bl,8390771)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if j==0{Z=X
goto p
}
bo=Fn15592(m,X,j)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
k=bo
goto i
J:W=0
if j!=0{t=j
l=W
goto h
}
Z=W
goto p
v:bv= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[bv].(func(*base.Module,int32))(m,l)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l0))
ab=bx
goto w
}
func Fn15914(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var c,b,K,q,h,r,s,L,N,O,P,Q,d,i,R,j int32
var k,t,S,u,T,U,V,W,v,X,Y,Z,aa,ab,e,w int32
var x,ac,ad,ae,af,ag,ah,y,ai,aj,ak,al,am,an,ao,ap int32
var z,aq,A,ar,f,as,B,at,au,l,n,av,aw,ax,ay,az int32
var C,aA,aB,aC,D,aD,aE,aF,aG,aH,E,aI,aJ,aK,F,aL int32
var G,aM,aN,aO,H,aP,aQ,aR,aS,aT,g,aU,o,aV,p,aW int32
var I,aX,aY int32
var J int64
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+60)=0
Fn15903(m,c+-4,l0,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l6==0{goto m
}
ap= *_i32(a,uint32(b)+60)
z=Fn15592(m,ap,l6)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+60)=z
A=Fn15592(m,z,9822789)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f=0
*_i32(a,uint32(b)+32)=f
*_i32(a,uint32(b)+60)=A
J=0
*_i64(a,uint32(b)+36)=J
*_i64(a,uint32(b)+44)=J
Fn15910(m,l0,l2,l1,2,f,f,f,A,c+-32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g:I= *_i32(a,uint32(b)+60)
if I!=0{goto n
}
h:m.G0=b- -64
return
a:return
b:if l4!=0{goto o
}
aR= *_i32(a,uint32(b)+60)
aS=Fn15592(m,aR,9843598)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g=aS
p: *_i32(a,uint32(b)+60)=g
aU= *_i32(a,uint32(l2)+4)
if aU==2{goto q
}
*_i64(a,uint32(b)+16)=0
p=0
Fn15910(m,l0,l2,l1,2,p,p,p,g,c+-48)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto g
i:ax= *_i32(a,uint32(b)+60)
ay=Fn15602(m,c+-8)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
C=Fn15592(m,ax,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+60)=C
aB=Fn15592(m,C,9509715)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+60)=aB
D= *_i32(a,uint32(b)+56)
if D==0{goto b
}
aD= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[aD].(func(*base.Module,int32))(m,D)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
c:av=Fn15578(m,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+56)=av
goto i
j: *_i32(a,uint32(b)+56)=l
if l!=0{goto i
}
n=0
goto c
k:at=Fn15592(m,B,9542285)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l=at
goto j
m:q= *_i32(a,uint32(l2)+4)
h= *_i32(a,uint32(b)+60)
if l3!=0{goto r
}
if q==2{goto s
}
an=Fn15592(m,h,9476658)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+60)=an
goto b
r:if q==2{goto t
}
r=9606217
u:s=Fn15592(m,h,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+60)=s
N= *_i32(a,uint32(l3))
switch N-4{case 0,1:goto v
default:case 10:goto w
case 11:goto x
}
d:d=9606753
e:i=Fn15592(m,s,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+60)=i
j= *_i32(a,uint32(l3)+48)
if j&256!=0{k=8922477
goto l
}
if j&64!=0{k=8917790
goto l
}
if j&128==0{u=i
goto y
}
k=8919839
l:t=Fn15592(m,i,k)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+60)=t
u=t
y:T= *_i32(a,uint32(l3))
switch T-4{case 0,1:goto z
default:case 10:goto A
case 11:goto B
}
f: *_i32(a,uint32(b)+56)=0
v=Fn15592(m,u,9582283)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+60)=v
Y= *_i32(a,uint32(l3)+88)
if Y!=0{goto C
}
e= *_i32(a,uint32(l3)+8)
w= *_i32(a,uint32(l3)+112)
x= *_i32(a,uint32(b)+56)
if x!=0{goto D
}
E:if w==0{goto F
}
ae=Fn15578(m,8391101)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn15592(m,ae,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
y=Fn15592(m,ag,8390771)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if e==0{B=y
goto k
}
aj=Fn15592(m,y,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
l=aj
goto j
t:r=9606264
goto u
x:Q=int32(*_u8(a,uint32(l3)+60))
if Q&1!=0{goto d
}
d=9605818
goto e
w:P=int32(*_u8(a,uint32(l3)+48))
if P&2!=0{goto d
}
d=9605818
goto e
v:O=int32(*_u8(a,uint32(l3)+48))
if O&8!=0{goto d
}
d=9605818
goto e
B:W=int32(*_u8(a,uint32(l3)+60))
if W&1==0{goto b
}
goto f
A:V=int32(*_u8(a,uint32(l3)+48))
if V&2!=0{goto f
}
goto b
z:U=int32(*_u8(a,uint32(l3)+48))
if U&8!=0{goto f
}
goto b
C:Z=Fn15592(m,v,9360960)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+60)=Z
ab= *_i32(a,uint32(l3)+8)
n=ab
goto c
D:ac= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[ac].(func(*base.Module,int32))(m,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto E
F:if e!=0{n=e
goto c
}
B=0
goto k
s:al=Fn15592(m,h,9476694)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+60)=al
goto b
o:aF=Fn15579(m,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+56)=aF
aH= *_i32(a,uint32(b)+60)
E=Fn15592(m,aH,9581389)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+60)=E
aJ=Fn15602(m,c+-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
F=Fn15592(m,E,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+60)=F
G= *_i32(a,uint32(b)+56)
if G!=0{goto G
}
H=F
H:aP=Fn15592(m,H,9822788)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=aP
goto p
G:aM= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[aM].(func(*base.Module,int32))(m,G)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+56)=0
aO= *_i32(a,uint32(b)+60)
H=aO
goto H
q:o=0
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=l5
Fn15910(m,l0,l2,l1,2,l5,o,o,g,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto g
n:aX= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[aX].(func(*base.Module,int32))(m,I)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto h
goto h
}
func Fn15916(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,bR,bS,bT,c,bU,n,bV,bW,bX,bY,bZ,b0,o,aF,g int32
var aG,G,aH,H,I,aI,b1,aJ,p,aK,aL,J,aM,K,L,aN int32
var b2,aO,q,b3,aP,aQ,j,b4,N,aR,O,P,aS,b5,aT,r int32
var aU,b6,b7,aV,b,d,b8,Q,aW,R,S,aX,b9,aY,s,ca int32
var T,aZ,U,V,a0,cb,a1,t,a2,h,a3,W,a4,X,Y,a5 int32
var cc,a6,u,a7,a8,Z,a9,aa,ab,ba,cd,bb,v,ce,bc,w int32
var cf,cg,bd,ac,ch,be,k,ci,ad,bf,ae,af,bg,cj,bh,x int32
var bi,ck,cl,cm,ag,bj,ah,ai,bk,cn,bl,y,co,aj,bm,ak int32
var al,bn,cp,bo,z,bp,f,bq,am,br,an,ao,bs,cq,bt,A int32
var ap,bu,aq,ar,bv,cr,bw,B,as,bx,at,au,by,cs,bz,C int32
var ct,av,bA,aw,ax,bB,cu,bC,D,cv,bD,bE,i,cw,ay,bF int32
var az,aA,bG,cx,bH,E,cy,aB,bI,aC,aD,bJ,cz,bK,F,bL int32
var cA,cB,cC,cD,bM,cE,cF,bN,bO,cG,bP,cH,cI,e,bQ,aE int32
_,_,_,_=b6,ck,cC,cE
l=0
bR=m.G0
bS=m.G4
if bR-bS<65536{goto D
}
bT=m.G0
c=bT-32
m.G0=c
if l1==0{aE=l
goto v
}
if l2==0{o=l
goto w
}
bU= *(*int32)(unsafe.Add(a,_consts[105]))
n=m.T0[bU].(func(*base.Module,int32)int32)(m,8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if n==0{goto E
}
*_i64(a,uint32(n))=0
*_i32(a,uint32(n)+4)=l1
o=n
w:aF= *_i32(a,uint32(l1)+44)
if aF==0{goto d
}
g=aF
F:aG= *_i32(a,uint32(g)+36)
if aG==0{goto G
}
aL=aG
H:J= *_i32(a,uint32(aL)+8)
aM=9151943
if J==aM{goto I
}
if J==0{goto J
}
K=J
L=aM
K:aN=int32(*_u8(a,uint32(K)))
b2=int32(*_u8(a,uint32(L)))
if aN!=b2{goto L
}
aO=1
if aN!=0{K=K+aO
L=L+aO
goto K
}
q=1
e:if q==0{goto x
}
M:Fn15917(m,l0,g)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
x:aP= *_i32(a,uint32(g)+24)
if aP!=0{g=aP
goto F
}
aQ= *_i32(a,uint32(l1)+44)
if aQ==0{goto d
}
j=aQ
N:b4= *_i32(a,uint32(j)+36)
if b4==0{goto O
}
P:aU= *_i32(a,uint32(j)+24)
if aU!=0{j=aU
goto N
}
d:aV= *_i32(a,uint32(l1)+12)
if aV==0{aE=o
goto v
}
b=aV
d=l
Q:b8= *_i32(a,uint32(b)+36)
if b8==0{goto c
}
Q= *_i32(a,uint32(b)+8)
aW=8701625
if Q==aW{goto R
}
if Q==0{goto S
}
R=Q
S=aW
T:aX=int32(*_u8(a,uint32(R)))
b9=int32(*_u8(a,uint32(S)))
if aX!=b9{goto U
}
aY=1
if aX!=0{R=R+aY
S=S+aY
goto T
}
s=1
f:if s==0{goto y
}
ca= *_i32(a,uint32(b)+36)
T= *_i32(a,uint32(ca)+8)
aZ=9151943
if T==aZ{goto V
}
if T==0{goto W
}
U=T
V=aZ
X:a0=int32(*_u8(a,uint32(U)))
cb=int32(*_u8(a,uint32(V)))
if a0!=cb{goto Y
}
a1=1
if a0!=0{U=U+a1
V=V+a1
goto X
}
t=1
g:if t==0{goto y
}
a2= *_i32(a,uint32(b)+44)
if a2!=0{goto Z
}
aa:w=Fn16054(m,29)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if w==0{e=d
goto b
}
cg= *_i32(a,uint32(w))
if cg!=1{goto ab
}
be= *_i32(a,uint32(b)+44)
if be==0{e=d
goto b
}
k=be
ac:ci= *_i32(a,uint32(k)+36)
if ci==0{goto ad
}
ae:bi= *_i32(a,uint32(k)+24)
if bi!=0{k=bi
goto ac
}
e=d
b:bQ= *_i32(a,uint32(b)+24)
if bQ!=0{b=bQ
d=e
goto Q
}
aE=o
v:m.G0=c+32
return aE
D:base.Wasm_trap_unreachable()
for{}
a:return 0
E: *_i32(a,uint32(l0)+16)=2
bW= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bW+1
bX= *_i32(a,uint32(l0)+24)
bY= *_i32(a,uint32(l0)+8)
bZ= *_i32(a,uint32(l0)+4)
Fn15147(m,bX,bY,bZ,16,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
o=l
goto w
G:G= *_i32(a,uint32(g)+8)
aH=9021539
if G==aH{goto af
}
if G==0{goto ag
}
H=G
I=aH
ah:aI=int32(*_u8(a,uint32(H)))
b1=int32(*_u8(a,uint32(I)))
if aI!=b1{goto ai
}
aJ=1
if aI!=0{H=H+aJ
I=I+aJ
goto ah
}
p=1
h:if p==0{goto M
}
aK= *_i32(a,uint32(g)+36)
if aK==0{goto x
}
aL=aK
goto H
af:p=1
goto h
ag:p=0
goto h
ai:p=0
goto h
I:q=1
goto e
J:q=0
goto e
L:q=0
goto e
aj:b6=Fn15912(m,l0,j)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto d
O:N= *_i32(a,uint32(j)+8)
aR=9021539
if N==aR{goto ak
}
if N==0{goto al
}
O=N
P=aR
am:aS=int32(*_u8(a,uint32(O)))
b5=int32(*_u8(a,uint32(P)))
if aS!=b5{goto an
}
aT=1
if aS!=0{O=O+aT
P=P+aT
goto am
}
r=1
i:if r!=0{goto aj
}
goto P
ak:r=1
goto i
al:r=0
goto i
an:r=0
goto i
c:if d!=0{goto z
}
bM=0
*_i32(a,uint32(c)+28)=bM
cE=Fn15902(m,c+28,bM,l1)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
bN=9511227
*_i32(a,uint32(c)+4)=bN
bO= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c))=bO
Fn15910(m,l0,b,3033,2,bO,bN,0,9801735,c)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
bP= *_i32(a,uint32(c)+28)
if bP==0{goto z
}
cH= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[cH].(func(*base.Module,int32))(m,bP)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
z:e=1
goto b
y:cm= *_i32(a,uint32(b)+36)
if cm==0{goto c
}
ag= *_i32(a,uint32(b)+8)
bj=8727533
if ag==bj{goto ao
}
if ag==0{goto ap
}
ah=ag
ai=bj
aq:bk=int32(*_u8(a,uint32(ah)))
cn=int32(*_u8(a,uint32(ai)))
if bk!=cn{goto ar
}
bl=1
if bk!=0{ah=ah+bl
ai=ai+bl
goto aq
}
y=1
j:if y==0{goto c
}
co= *_i32(a,uint32(b)+36)
aj= *_i32(a,uint32(co)+8)
bm=9151943
if aj==bm{goto as
}
if aj==0{goto at
}
ak=aj
al=bm
au:bn=int32(*_u8(a,uint32(ak)))
cp=int32(*_u8(a,uint32(al)))
if bn!=cp{goto av
}
bo=1
if bn!=0{ak=ak+bo
al=al+bo
goto au
}
z=1
k:if z==0{goto c
}
bp= *_i32(a,uint32(b)+44)
if bp==0{e=d
goto b
}
f=bp
aw:bq= *_i32(a,uint32(f)+36)
if bq==0{goto ax
}
ap= *_i32(a,uint32(bq)+8)
bu=9151943
if ap==bu{goto ay
}
if ap==0{goto az
}
aq=ap
ar=bu
aA:bv=int32(*_u8(a,uint32(aq)))
cr=int32(*_u8(a,uint32(ar)))
if bv!=cr{goto aB
}
bw=1
if bv!=0{aq=aq+bw
ar=ar+bw
goto aA
}
B=1
l:if B!=0{goto A
}
as= *_i32(a,uint32(f)+8)
bx=8859716
if as==bx{goto aC
}
if as==0{goto aD
}
at=as
au=bx
aE:by=int32(*_u8(a,uint32(at)))
cs=int32(*_u8(a,uint32(au)))
if by!=cs{goto aF
}
bz=1
if by!=0{at=at+bz
au=au+bz
goto aE
}
C=1
m:if C==0{goto n
}
ct= *_i32(a,uint32(f)+36)
av= *_i32(a,uint32(ct)+8)
bA=8994066
if av==bA{goto aG
}
if av==0{goto aH
}
aw=av
ax=bA
aI:bB=int32(*_u8(a,uint32(aw)))
cu=int32(*_u8(a,uint32(ax)))
if bB!=cu{goto aJ
}
bC=1
if bB!=0{aw=aw+bC
ax=ax+bC
goto aI
}
D=1
o:if D!=0{goto n
}
A:Fn15917(m,l0,f)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
n:bD= *_i32(a,uint32(f)+24)
if bD!=0{f=bD
goto aw
}
bE= *_i32(a,uint32(b)+44)
if bE==0{e=d
goto b
}
i=bE
aK:cw= *_i32(a,uint32(i)+36)
if cw==0{goto B
}
ay= *_i32(a,uint32(i)+8)
bF=8859716
if ay==bF{goto aL
}
if ay==0{goto aM
}
az=ay
aA=bF
aN:bG=int32(*_u8(a,uint32(az)))
cx=int32(*_u8(a,uint32(aA)))
if bG!=cx{goto aO
}
bH=1
if bG!=0{az=az+bH
aA=aA+bH
goto aN
}
E=1
p:if E==0{goto B
}
cy= *_i32(a,uint32(i)+36)
aB= *_i32(a,uint32(cy)+8)
bI=8994066
if aB==bI{goto aP
}
if aB==0{goto aQ
}
aC=aB
aD=bI
aR:bJ=int32(*_u8(a,uint32(aC)))
cz=int32(*_u8(a,uint32(aD)))
if bJ!=cz{goto aS
}
bK=1
if bJ!=0{aC=aC+bK
aD=aD+bK
goto aR
}
F=1
q:if F!=0{goto aT
}
B:bL= *_i32(a,uint32(i)+24)
if bL!=0{i=bL
goto aK
}
e=d
goto b
R:s=1
goto f
S:s=0
goto f
U:s=0
goto f
V:t=1
goto g
W:t=0
goto g
Y:t=0
goto g
Z:h=a2
aU:a3= *_i32(a,uint32(h)+36)
if a3==0{goto aV
}
a8=a3
aW:Z= *_i32(a,uint32(a8)+8)
a9=9151943
if Z==a9{goto aX
}
if Z==0{goto aY
}
aa=Z
ab=a9
aZ:ba=int32(*_u8(a,uint32(aa)))
cd=int32(*_u8(a,uint32(ab)))
if ba!=cd{goto a0
}
bb=1
if ba!=0{aa=aa+bb
ab=ab+bb
goto aZ
}
v=1
r:if v==0{goto C
}
a1:Fn15917(m,l0,h)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
C:bc= *_i32(a,uint32(h)+24)
if bc!=0{h=bc
goto aU
}
goto aa
aV:W= *_i32(a,uint32(h)+8)
a4=8987619
if W==a4{goto a2
}
if W==0{goto a3
}
X=W
Y=a4
a4:a5=int32(*_u8(a,uint32(X)))
cc=int32(*_u8(a,uint32(Y)))
if a5!=cc{goto a5
}
a6=1
if a5!=0{X=X+a6
Y=Y+a6
goto a4
}
u=1
s:if u==0{goto a1
}
a7= *_i32(a,uint32(h)+36)
if a7==0{goto C
}
a8=a7
goto aW
a2:u=1
goto s
a3:u=0
goto s
a5:u=0
goto s
aX:v=1
goto r
aY:v=0
goto r
a0:v=0
goto r
ab:bd= *_i32(a,uint32(w)+8)
ac=0
*_i32(a,uint32(c)+20)=ac
*_i32(a,uint32(c)+16)=bd
Fn15910(m,l0,b,3069,2,bd,ac,ac,9811276,c+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
e=d
goto b
a6:ck=Fn15913(m,l0,k,w,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
e=d
goto b
ad:ad= *_i32(a,uint32(k)+8)
bf=8987619
if ad==bf{goto a7
}
if ad==0{goto a8
}
ae=ad
af=bf
a9:bg=int32(*_u8(a,uint32(ae)))
cj=int32(*_u8(a,uint32(af)))
if bg!=cj{goto ba
}
bh=1
if bg!=0{ae=ae+bh
af=af+bh
goto a9
}
x=1
t:if x!=0{goto a6
}
goto ae
a7:x=1
goto t
a8:x=0
goto t
ba:x=0
goto t
ao:y=1
goto j
ap:y=0
goto j
ar:y=0
goto j
as:z=1
goto k
at:z=0
goto k
av:z=0
goto k
ax:am= *_i32(a,uint32(f)+8)
br=8987619
if am==br{goto bb
}
if am==0{goto bc
}
an=am
ao=br
bd:bs=int32(*_u8(a,uint32(an)))
cq=int32(*_u8(a,uint32(ao)))
if bs!=cq{goto be
}
bt=1
if bs!=0{an=an+bt
ao=ao+bt
goto bd
}
A=1
u:if A==0{goto A
}
goto n
bb:A=1
goto u
bc:A=0
goto u
be:A=0
goto u
ay:B=1
goto l
az:B=0
goto l
aB:B=0
goto l
aC:C=1
goto m
aD:C=0
goto m
aF:C=0
goto m
aG:D=1
goto o
aH:D=0
goto o
aJ:D=0
goto o
aT:cA=Fn16054(m,17)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=Fn15913(m,l0,i,cA,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
e=d
goto b
aL:E=1
goto p
aM:E=0
goto p
aO:E=0
goto p
aP:F=1
goto q
aQ:F=0
goto q
aS:F=0
goto q
}
func Fn17248(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Z,aF,aG,aa,aH,aI,aJ,aK,aL,aM,ab,aN,ac,aO,n,o int32
var aP,aQ,g,ad,ae,b,aR,aS,aT,af,ag,h,p,q,B,C int32
var D,ah,r,e,s,E,ai,aj,F,ak,G,al,am,H,I,J int32
var aU,an,t,aV,f,i,u,j,K,k,v,ao,L,w,d,aW int32
var N,x,ap,aq,O,P,ar,Q,R,S,as,at,au,av,aw,ax int32
var ay,T,aX,y,z,U,V,az,A,l,aA,aB,W,aC,aD,aE int32
var c,aY,aZ,X,a0,Y int32
Z=0
if l2<Z{goto g
}
aI= *_i32(a,uint32(l0)+40)
aJ= *_i32(a,uint32(aI)+40)
aK= *_i32(a,uint32(aJ))
if base.B2i32(aK==1)==0{goto h
}
ac= -1
aO=m.G0
n=aO-240
m.G0=n
o= *_i32(a,uint32(l0)+40)
aP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aP& -16
aQ= *_i32(a,uint32(l0)+20)
if aQ==0{goto i
}
g= -104
if o==0{c=g
goto a
}
ad= *_i32(a,uint32(o))
if ad!=0{goto j
}
b=o
k:aR= *_i32(a,uint32(b)+4)
if aR==0{c=g
goto a
}
if l1!=0{goto c
}
if l2==0{goto c
}
c= -125
a:m.G0=n+240
if 0<=c{goto l
}
if c== -112{Y=ac
goto d
}
Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
Fn17929(m,9124117,1132,9089614)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
X=0
Fn17930(m,32,X-c,X,X)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
Y=ac
d:return Y
g:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
Fn17929(m,9124117,1120,9089614)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
aa=0
Fn17930(m,32,125,aa,aa)
a=m.M
aH=m.ExcPending
if aH==0{return-1
}
b:return 0
h:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
Fn17929(m,9124117,1125,9089614)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
ab=0
Fn17930(m,32,786704,ab,ab)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
return-1
i:c= -120
goto a
j:ae= *_i32(a,uint32(ad)+40)
if ae==0{c=g
goto a
}
b=ae
goto k
c:aS= *_i32(a,uint32(b)+4)
aT= *_i32(a,uint32(b)+8)
af= *_i32(a,uint32(b)+12)
ag= *_i32(a,uint32(b)+20)
h=af
p=ag
q=240
B=n
C=Z
D=aT
m:ah=D-p
if uint32(ah)<uint32(h){goto n
}
r=h
o:if r!=0{goto p
}
H=p
I=C
J=D
q:if I!=0{goto r
}
aU= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aU|9
c= -112
goto a
n:r=ah
goto o
p:if uint32(r)<uint32(q){goto s
}
e=q
t:if e!=0{goto u
}
v:s= *_i32(a,uint32(b)+8)
E= *_i32(a,uint32(b)+20)
if uint32(e)<=uint32(s-E){goto w
}
ak=h
G=E
x:al=e+C
am=q-e
if am!=0{h=ak
p=G
q=am
B=e+B
C=al
D=s
goto m
}
H=G
I=al
J=s
goto q
s:e=r
goto t
u:base.MemoryCopy(m,B,p+aS,e)
goto v
w:ai=h-e
*_i32(a,uint32(b)+12)=ai
aj=e+E
if aj!=s{goto y
}
F=0
z: *_i32(a,uint32(b)+20)=F
ak=ai
G=F
goto x
y:F=aj
goto z
A:an=0
t= *_i32(a,uint32(n))
if uint32(t)<uint32(l2){goto B
}
if uint32(t)<=uint32(l2){f=l2
i=an
goto e
}
aV=int32(*_u8(a,uint32(o)+44))
if aV&1!=0{goto C
}
f=l2
i=t-l2
e:if f!=0{goto D
}
ay=H
T=J
E:if i!=0{goto F
}
G:c=f
goto a
r:if I==240{goto A
}
c= -124
goto a
C: *_i32(a,uint32(b)+12)=af
*_i32(a,uint32(b)+20)=ag
c= -112
goto a
B:f=t
i=an
goto e
D:u=f
j=H
K=0
k=J
v=l1
H:ao=k-j
L= *_i32(a,uint32(b)+12)
if uint32(ao)<uint32(L){goto I
}
w=L
J:if w!=0{goto K
}
av=j
aw=K
ax=k
L:if f!=aw{c=g
goto a
}
ay=av
T=ax
goto E
I:w=ao
goto J
K:if uint32(w)<uint32(u){goto M
}
d=u
N:if v!=0{goto O
}
*_i32(a,uint32(b)+12)=L-d
ar=d+j
if ar!=k{goto P
}
Q=0
Q: *_i32(a,uint32(b)+20)=Q
R=Q
S=k
as=0
R:at=d+K
au=u-d
if au!=0{u=au
j=R
K=at
k=S
v=as
goto H
}
av=R
aw=at
ax=S
goto L
M:d=w
goto N
O:if d!=0{goto S
}
T:N= *_i32(a,uint32(b)+8)
x= *_i32(a,uint32(b)+20)
if uint32(N-x)<uint32(d){P=x
goto f
}
ap= *_i32(a,uint32(b)+12)
if uint32(ap)<uint32(d){P=x
goto f
}
*_i32(a,uint32(b)+12)=ap-d
aq=d+x
if aq!=N{goto U
}
O=0
V: *_i32(a,uint32(b)+20)=O
P=O
f:R=P
S=N
as=d+v
goto R
S:aW= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,v,aW+j,d)
goto T
U:O=aq
goto V
P:Q=ar
goto Q
F:aX= *_i32(a,uint32(b)+12)
y=i
z=aX
U=ay
V=0
W:az=T-U
if uint32(az)<uint32(z){goto X
}
A=z
Y:if A!=0{goto Z
}
aE=V
aa:if aE!=i{c=g
goto a
}
goto G
X:A=az
goto Y
Z:if uint32(A)<uint32(y){goto ab
}
l=y
ac:aA=z-l
*_i32(a,uint32(b)+12)=aA
aB=U+l
if aB!=T{goto ad
}
W=0
ae: *_i32(a,uint32(b)+20)=W
aC=l+V
aD=y-l
if aD!=0{y=aD
z=aA
U=W
V=aC
goto W
}
aE=aC
goto aa
ab:l=A
goto ac
ad:W=aB
goto ae
l:Y=c
goto d
}
func Fn17640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d4,d5,bB,e,h,A,d6,d7,bC,d8,c,Q,R,d9,ea,t int32
var u,f,aB,bD,aC,bE,B,C,bF,bG,aD,bH,bI,aE,bJ,bK int32
var bL,bM,bN,S,eb,bO,aF,bP,aG,bQ,aH,bR,bS,bT,bU,bV int32
var T,bW,ec,U,bX,bY,aI,aJ,V,bZ,b0,ed,W,b1,b2,ee int32
var X,b3,b4,b5,b6,D,b7,ef,Y,b8,aK,aL,Z,b9,ca,eg int32
var aa,cb,cc,eh,ab,cd,ce,cf,l,cg,ei,ej,ek,aM,el,d int32
var ch,ac,ad,em,en,v,w,g,aN,ci,aO,cj,E,F,ck,cl int32
var aP,cm,cn,aQ,co,cp,cq,cr,cs,ae,eo,ct,aR,cu,aS,cv int32
var aT,cw,cx,cy,cz,cA,af,cB,ep,ag,cC,cD,aU,aV,ah,cE int32
var cF,eq,ai,cG,cH,er,aj,cI,cJ,cK,cL,G,cM,es,ak,cN int32
var aW,aX,al,cO,cP,et,am,cQ,cR,eu,an,cS,cT,cU,n,aY int32
var cV,ev,ew,ex,ey,i,ez,eA,eB,eC,eD,eE,eF,eG,b,cW int32
var cX,cY,cZ,c0,aZ,o,p,q,c1,a0,c2,c3,c4,c5,ao,c6 int32
var a1,c7,a2,c8,a3,c9,a4,da,a5,db,H,a6,a7,a8,a9,r int32
var dc,dd,de,df,dg,dh,ba,di,ap,aq,ar,bb,dj,dk,dl,dm int32
var bc,dn,do,dp,dq,dr,bd,ds,be,x,y,z,dt,I,bf,bg int32
var bh,bi,bj,bk,J,K,du,as,bl,dv,dw,L,at,au,av,aw int32
var bm,bn,dx,dy,dz,bo,bp,dA,eH,eI,j,eJ,eK,eL,eM,eN int32
var eO,eP,eQ,dB,eR,ax,bq,eS,dC,br,N,bs int32
var dD,dE,bt,eT,O,dF,dG,dH,ay,dI,eU,dJ,dK,bu,k,s int64
var dL,eV,bv,bw,dM,eW,P,dN,eX,dO,eY,dP,eZ,dQ,e0,bx int64
var dR,e1,e2,dS,e3,e4,az,dT,e5,e6,dU,e7,e8,dV,by,dW int64
var e9,fa,dX,bz,dY,fb,fc,dZ,fd,fe,aA,d0,ff,fg,d1,fh int64
var fi,d2,d3,bA int64
_=d7
d4=m.G0
d5=m.G4
if d4-d5<65536{goto l
}
bB=m.G0
e=bB+ -64
m.G0=e
h= *_i32(a,uint32(l1))
A= *_i32(a,uint32(l1)+4)
d6= *_i32(a,uint32(l1)+12)
if base.B2i32(d6!=0)==0{goto m
}
n:ei=Fn17352(m,l0,l1,24165688,l3)
a=m.M
ej=m.ExcPending
if ej!=0{goto c
}
N=ei
d:m.G0=e- -64
return N
l:base.Wasm_trap_unreachable()
for{}
o:ek=24165688
aM=0
el=m.G0
d=el-16
if l1!=0{goto p
}
ch=aM
q:if ch==0{goto r
}
ac= *_i32(a,uint32(l1))
ad= *(*int32)(unsafe.Add(a,_consts[106]))
em=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if em&4==0{goto s
}
t:v= *(*int32)(unsafe.Add(a,_consts[108]))
w= *_i32(a,uint32(l1)+4)
if v<w{goto u
}
g=w
v:if g<=0{af=aM
goto w
}
aN=ad
ci=aM
aO=ac
cj=g
x:E= *_i32(a,uint32(aN))
F= *_i32(a,uint32(aO))
ck=E^F
cl=31
aP=(E-F^F|ck^E)>>(uint(cl)%32)
*_i32(a,uint32(d)+12)=aP
cm= -1
cn=aP^cm
*_i32(a,uint32(d)+12)=cn
aQ=(F^(E^(F-E)|ck))>>(uint(cl)%32)
*_i32(a,uint32(d)+12)=aQ
co=aQ^cm
*_i32(a,uint32(d)+12)=co
cp=1
cq=co&(aP|ci&cn)|aQ&cp
cr=4
cs=cj-cp
if cs!=0{aN=aN+cr
ci=cq
aO=aO+cr
cj=cs
goto x
}
af=cq
w:if v<=w{G=af
goto e
}
cB=v-g
if cB&1!=0{goto y
}
aU=af
aV=g
z:if cB==1{G=aU
goto e
}
ah=ad+aV<<2
cE=v-aV
cF=aU
A:eq= *_i32(a,uint32(ah))
if eq!=0{goto B
}
ai= -1
C: *_i32(a,uint32(d)+12)=ai
cG= -1
cH=ai^cG
*_i32(a,uint32(d)+12)=cH
er= *_i32(a,uint32(ah+4))
if er!=0{goto D
}
aj=cG
E: *_i32(a,uint32(d)+12)=aj
cI=aj^ -1
*_i32(a,uint32(d)+12)=cI
cJ=1
cK=cI&cJ|aj&(cH&cJ|cF&ai)
cL=cE-2
if cL!=0{ah=ah+8
cE=cL
cF=cK
goto A
}
G=cK
e:if w<=v{n=G
goto a
}
cM=w-g
if cM&1!=0{goto F
}
aW=G
aX=g
G:if cM==1{n=aW
goto a
}
al=ac+aX<<2
cO=w-aX
cP=aW
H:et= *_i32(a,uint32(al))
if et!=0{goto I
}
am= -1
J: *_i32(a,uint32(d)+12)=am
cQ= -1
cR=am^cQ
*_i32(a,uint32(d)+12)=cR
eu= *_i32(a,uint32(al+4))
if eu!=0{goto K
}
an=cQ
L: *_i32(a,uint32(d)+12)=an
cS=an^ -1
*_i32(a,uint32(d)+12)=cS
cT=cS|an&(cR|cP&am)
cU=cO-2
if cU!=0{al=al+8
cO=cU
cP=cT
goto H
}
n=cT
a:aY=n
M:if aY==0{goto N
}
if 0<aY{goto O
}
if l0!=l1{goto P
}
b=h
Q:if 9<=A{goto R
}
S:cX=8
if A<=cX{goto T
}
cY=A
U:cZ=cY<<2
c0=64-cZ
if c0==0{goto f
}
base.MemoryFill(m,cZ+e,int32(0),c0)
f:dD=int64(*_u32(a,uint32(e)+36))
dE=int64(*_u32(a,uint32(e)+32))
bt=dD+dE
eT=int64(*_u32(a,uint32(b)))
O=int64(*_u32(a,uint32(e)+56))
dF=int64(*_u32(a,uint32(e)+48))
dG=int64(*_u32(a,uint32(e)+44))
dH=dF+dG
ay=int64(*_u32(a,uint32(e)+52))
dI=bt+eT-(O+(dH+ay))
*_u32(a,uint32(b))=uint32(dI)
eU=int64(*_u32(a,uint32(b)+4))
dJ=int64(*_u32(a,uint32(e)+40))
dK=dD+dJ
bu=ay+dF
k=32
s=int64(*_u32(a,uint32(e)+60))
dL=eU+(dK-(O+bu))+dI>>(uint(k)%64)-s
*_u32(a,uint32(b)+4)=uint32(dL)
eV=int64(*_u32(a,uint32(b)+8))
bv=dG+dJ
bw=ay+O
dM=eV+(bv-(s+bw))+dL>>(uint(k)%64)
*_u32(a,uint32(b)+8)=uint32(dM)
eW=int64(*_u32(a,uint32(b)+12))
P=1
dN=eW+(ay+dH<<(uint(P)%64)-(s+bt))+dM>>(uint(k)%64)
*_u32(a,uint32(b)+12)=uint32(dN)
eX=int64(*_u32(a,uint32(b)+16))
dO=eX+(O+bu<<(uint(P)%64)-dK)+dN>>(uint(k)%64)
*_u32(a,uint32(b)+16)=uint32(dO)
eY=int64(*_u32(a,uint32(b)+20))
dP=eY+(s+bw<<(uint(P)%64)-bv)+dO>>(uint(k)%64)
*_u32(a,uint32(b)+20)=uint32(dP)
eZ=int64(*_u32(a,uint32(b)+24))
dQ=eZ+(bw-bt+(s+O)<<(uint(P)%64))+dP>>(uint(k)%64)
*_u32(a,uint32(b)+24)=uint32(dQ)
e0=int64(*_u32(a,uint32(b)+28))
bx=e0+(s+dE-(bu+bv)+s<<(uint(P)%64))+dQ>>(uint(k)%64)
*_u32(a,uint32(b)+28)=uint32(bx)
aZ=base.I32_wrap_i64(int64(uint64(bx)>>(uint(k)%64)))
if 0<aZ{goto V
}
if 0<=bx{bo=1
bp=11135
goto g
}
x=b
y=b
z=(aZ^-1)<<5+24166128
dt=8
dR=0
W:e1=int64(*_u32(a,uint32(z)))
e2=int64(*_u32(a,uint32(y)))
dS=e1+(dR+e2)
*_u32(a,uint32(x))=uint32(dS)
I=4
e3=int64(*_u32(a,uint32(z+I)))
e4=int64(*_u32(a,uint32(y+I)))
az=32
dT=e3+e4+int64(uint64(dS)>>(uint(az)%64))
*_u32(a,uint32(x+I))=uint32(dT)
bf=8
e5=int64(*_u32(a,uint32(z+bf)))
e6=int64(*_u32(a,uint32(y+bf)))
dU=e5+e6+int64(uint64(dT)>>(uint(az)%64))
*_u32(a,uint32(x+bf))=uint32(dU)
bg=12
e7=int64(*_u32(a,uint32(z+bg)))
e8=int64(*_u32(a,uint32(y+bg)))
dV=e7+e8+int64(uint64(dU)>>(uint(az)%64))
*_u32(a,uint32(x+bg))=uint32(dV)
by=int64(uint64(dV)>>(uint(az)%64))
bh=16
bi=x+bh
bj=z+bh
bk=y+bh
J=dt-I
if uint32(I)<=uint32(J){x=bi
y=bk
z=bj
dt=J
dR=by
goto W
}
if J==0{bA=by
goto h
}
dW=by
K=0
du=J
X:e9=int64(*_u32(a,uint32(bj+K)))
fa=int64(*_u32(a,uint32(bk+K)))
dX=e9+(dW+fa)
*_u32(a,uint32(bi+K))=uint32(dX)
bz=int64(uint64(dX)>>32)
as=K+4
bl=du-1
if bl!=0{dW=bz
K=as
du=bl
goto X
}
if uint32(J)<4{bA=bz
goto h
}
dv=0
dw=dv
dY=bz
L=dv
Y:at=L+(bi+as)
au=L+(bj+as)
fb=int64(*_u32(a,uint32(au)))
av=L+(bk+as)
fc=int64(*_u32(a,uint32(av)))
dZ=fb+(dY+fc)
*_u32(a,uint32(at))=uint32(dZ)
aw=4
fd=int64(*_u32(a,uint32(au+aw)))
fe=int64(*_u32(a,uint32(av+aw)))
aA=32
d0=fd+(fe+int64(uint64(dZ)>>(uint(aA)%64)))
*_u32(a,uint32(at+aw))=uint32(d0)
bm=8
ff=int64(*_u32(a,uint32(au+bm)))
fg=int64(*_u32(a,uint32(av+bm)))
d1=ff+(fg+int64(uint64(d0)>>(uint(aA)%64)))
*_u32(a,uint32(at+bm))=uint32(d1)
bn=12
fh=int64(*_u32(a,uint32(au+bn)))
fi=int64(*_u32(a,uint32(av+bn)))
d2=fh+(fi+int64(uint64(d1)>>(uint(aA)%64)))
*_u32(a,uint32(at+bn))=uint32(d2)
d3=int64(uint64(d2)>>(uint(aA)%64))
dx=dw+aw
if bl!=dx{dw=dx
dY=d3
L=L+16
goto Y
}
bA=d3
h:dy=base.I32_wrap_i64(bA)
if dy!=0{goto Z
}
dz=11136
aa:bo=dy
bp=dz
g:if bo!=0{goto ab
}
dA=e
ac:eH=m.T0[bp].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,b,24166128,8)
a=m.M
eI=m.ExcPending
if eI!=0{goto c
}
if eH!=0{goto ad
}
j=e
ae:eJ= *_i32(a,uint32(j))
*_i32(a,uint32(b))=eJ
eK= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+4)=eK
eL= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+8)=eL
eM= *_i32(a,uint32(j)+12)
*_i32(a,uint32(b)+12)=eM
eN= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+16)=eN
eO= *_i32(a,uint32(j)+20)
*_i32(a,uint32(b)+20)=eO
eP= *_i32(a,uint32(j)+24)
*_i32(a,uint32(b)+24)=eP
eQ= *_i32(a,uint32(j)+28)
*_i32(a,uint32(b)+28)=eQ
dB=8
*_i32(a,uint32(l0)+4)=dB
eR= *_i32(a,uint32(l0))
ax=dB
bq=eR+32-4
af:eS= *_i32(a,uint32(bq))
if eS!=0{br=ax
goto ag
}
dC=1
if dC<ax{ax=ax-dC
bq=bq-4
goto af
}
br=0
ag: *_i32(a,uint32(l0)+4)=br
if br==0{goto ah
}
i:N=1
goto d
m:d7=24166040
bC=0
d8=m.G0
c=d8-16
if l1==0{goto ai
}
Q= *(*int32)(unsafe.Add(a,_consts[109]))
R= *_i32(a,uint32(l1))
d9=int32(*_u8(a,uint32(l1)+16))
if d9&4==0{goto aj
}
ak:t= *_i32(a,uint32(l1)+4)
u= *(*int32)(unsafe.Add(a,_consts[110]))
if t<u{goto al
}
f=u
am:if f<=0{T=bC
goto an
}
aB=R
bD=bC
aC=Q
bE=f
ao:B= *_i32(a,uint32(aB))
C= *_i32(a,uint32(aC))
bF=B^C
bG=31
aD=(B-C^C|bF^B)>>(uint(bG)%32)
*_i32(a,uint32(c)+12)=aD
bH= -1
bI=aD^bH
*_i32(a,uint32(c)+12)=bI
aE=(C^(B^(C-B)|bF))>>(uint(bG)%32)
*_i32(a,uint32(c)+12)=aE
bJ=aE^bH
*_i32(a,uint32(c)+12)=bJ
bK=1
bL=bJ&(aD|bD&bI)|aE&bK
bM=4
bN=bE-bK
if bN!=0{aB=aB+bM
bD=bL
aC=aC+bM
bE=bN
goto ao
}
T=bL
an:if t<=u{D=T
goto j
}
bW=t-f
if bW&1!=0{goto ap
}
aI=T
aJ=f
aq:if bW==1{D=aI
goto j
}
V=R+aJ<<2
bZ=t-aJ
b0=aI
ar:ed= *_i32(a,uint32(V))
if ed!=0{goto as
}
W= -1
at: *_i32(a,uint32(c)+12)=W
b1= -1
b2=W^b1
*_i32(a,uint32(c)+12)=b2
ee= *_i32(a,uint32(V+4))
if ee!=0{goto au
}
X=b1
av: *_i32(a,uint32(c)+12)=X
b3=X^ -1
*_i32(a,uint32(c)+12)=b3
b4=1
b5=b3&b4|X&(b2&b4|b0&W)
b6=bZ-2
if b6!=0{V=V+8
bZ=b6
b0=b5
goto ar
}
D=b5
j:if u<=t{l=D
goto b
}
b7=u-f
if b7&1!=0{goto aw
}
aK=D
aL=f
ax:if b7==1{l=aK
goto b
}
Z=Q+aL<<2
b9=u-aL
ca=aK
ay:eg= *_i32(a,uint32(Z))
if eg!=0{goto az
}
aa= -1
aA: *_i32(a,uint32(c)+12)=aa
cb= -1
cc=aa^cb
*_i32(a,uint32(c)+12)=cc
eh= *_i32(a,uint32(Z+4))
if eh!=0{goto aB
}
ab=cb
aC: *_i32(a,uint32(c)+12)=ab
cd=ab^ -1
*_i32(a,uint32(c)+12)=cd
ce=cd|ab&(cc|ca&aa)
cf=b9-2
if cf!=0{Z=Z+8
b9=cf
ca=ce
goto ay
}
l=ce
b:cg=l
aD:if cg<0{goto o
}
goto n
ai:cg=0-base.B2i32(l1==0)
goto aD
aE:S= *_i32(a,uint32(l1)+4)
eb= *(*int32)(unsafe.Add(a,_consts[110]))
bO=S-eb
if bO!=0{l=bO
goto b
}
aF=0
if S<=aF{l=aF
goto b
}
bP=S<<2-4
aG=bP+Q
bQ=S+1
aH=R+bP
aF:bR= *_i32(a,uint32(aH))
bS= *_i32(a,uint32(aG))
if bR==bS{goto aG
}
if uint32(bS)<uint32(bR){goto aH
}
bV= -1
aI:l=bV
goto b
aj:ea=int32(*(*uint8)(unsafe.Add(a,_consts[111])))
if ea&4==0{goto aE
}
goto ak
al:f=t
goto am
aG:bT=4
bU=bQ-1
if 2<=bU{aG=aG-bT
bQ=bU
aH=aH-bT
goto aF
}
l=aF
goto b
aH:bV=1
goto aI
ap:ec= *_i32(a,uint32(R+f<<2))
if ec!=0{goto aJ
}
U= -1
aK: *_i32(a,uint32(c)+12)=U
bX=U^ -1
*_i32(a,uint32(c)+12)=bX
bY=1
aI=bX&bY|U&T
aJ=f+bY
goto aq
aJ:U=0
goto aK
as:W=0
goto at
au:X=0
goto av
aw:ef= *_i32(a,uint32(Q+f<<2))
if ef!=0{goto aL
}
Y= -1
aM: *_i32(a,uint32(c)+12)=Y
b8=Y^ -1
*_i32(a,uint32(c)+12)=b8
aK=b8|Y&D
aL=f+1
goto ax
aL:Y=0
goto aM
az:aa=0
goto aA
aB:ab=0
goto aC
c:return 0
p:ch=ek
goto q
r:aY=base.B2i32(l1==0)-0
goto M
aN:ae= *(*int32)(unsafe.Add(a,_consts[108]))
eo= *_i32(a,uint32(l1)+4)
ct=ae-eo
if ct!=0{n=ct
goto a
}
aR=0
if ae<=aR{n=aR
goto a
}
cu=ae<<2-4
aS=cu+ac
cv=ae+1
aT=ad+cu
aO:cw= *_i32(a,uint32(aT))
cx= *_i32(a,uint32(aS))
if cw==cx{goto aP
}
if uint32(cx)<uint32(cw){goto aQ
}
cA= -1
aR:n=cA
goto a
s:en=int32(*_u8(a,uint32(l1)+16))
if en&4==0{goto aN
}
goto t
u:g=v
goto v
aP:cy=4
cz=cv-1
if 2<=cz{aS=aS-cy
cv=cz
aT=aT-cy
goto aO
}
n=aR
goto a
aQ:cA=1
goto aR
y:ep= *_i32(a,uint32(ad+g<<2))
if ep!=0{goto aS
}
ag= -1
aT: *_i32(a,uint32(d)+12)=ag
cC=ag^ -1
*_i32(a,uint32(d)+12)=cC
cD=1
aU=cC&cD|ag&af
aV=g+cD
goto z
aS:ag=0
goto aT
B:ai=0
goto C
D:aj=0
goto E
F:es= *_i32(a,uint32(ac+g<<2))
if es!=0{goto aU
}
ak= -1
aV: *_i32(a,uint32(d)+12)=ak
cN=ak^ -1
*_i32(a,uint32(d)+12)=cN
aW=cN|ak&G
aX=g+1
goto G
aU:ak=0
goto aV
I:am=0
goto J
K:an=0
goto L
N:cV=0
*_i32(a,uint32(l0)+4)=cV
*_i32(a,uint32(l0)+12)=cV
goto i
O:if l0==l1{N=1
goto d
}
ev=Fn17312(m,l0,l1)
a=m.M
ew=m.ExcPending
if ew!=0{goto c
}
N=base.B2i32(ev!=0)
goto d
P:ex=Fn17313(m,l0,8)
a=m.M
ey=m.ExcPending
if ey!=0{goto c
}
if ex!=0{i= *_i32(a,uint32(l0))
ez= *_i32(a,uint32(h))
*_i32(a,uint32(i))=ez
eA= *_i32(a,uint32(h)+4)
*_i32(a,uint32(i)+4)=eA
eB= *_i32(a,uint32(h)+8)
*_i32(a,uint32(i)+8)=eB
eC= *_i32(a,uint32(h)+12)
*_i32(a,uint32(i)+12)=eC
eD= *_i32(a,uint32(h)+16)
*_i32(a,uint32(i)+16)=eD
eE= *_i32(a,uint32(h)+20)
*_i32(a,uint32(i)+20)=eE
eF= *_i32(a,uint32(h)+24)
*_i32(a,uint32(i)+24)=eF
eG= *_i32(a,uint32(h)+28)
*_i32(a,uint32(i)+28)=eG
b=i
goto Q
}
N=0
goto d
R:cW=A<<2-32
if cW!=0{goto aW
}
aX:if A&2147483640!=8{goto f
}
goto S
aW:base.MemoryCopy(m,bB+-32,h+32,cW)
goto aX
T:cY=cX
goto U
V:o=b
p=b
q=aZ<<5+24166096
c1=8
a0=0
aY:c2= *_i32(a,uint32(p))
c3=c2-a0
c4= *_i32(a,uint32(q))
*_i32(a,uint32(o))=c3-c4
if uint32(c2)<uint32(a0){goto aZ
}
c5=0
a0:ao=4
c6= *_i32(a,uint32(p+ao))
a1=c5-base.B2i32(uint32(c3)<uint32(c4))+c6
c7= *_i32(a,uint32(q+ao))
*_i32(a,uint32(o+4))=a1-c7
a2=8
c8= *_i32(a,uint32(p+a2))
a3=c8-base.B2i32(uint32(a1)<uint32(c7))-base.B2i32(uint32(c6)<uint32(a1))
c9= *_i32(a,uint32(q+a2))
*_i32(a,uint32(o+a2))=a3-c9
a4=12
da= *_i32(a,uint32(p+a4))
a5=da-base.B2i32(uint32(a3)<uint32(c9))-base.B2i32(uint32(c8)<uint32(a3))
db= *_i32(a,uint32(q+a4))
*_i32(a,uint32(o+a4))=a5-db
H=base.B2i32(uint32(a5)<uint32(db))+base.B2i32(uint32(da)<uint32(a5))
a6=16
a7=o+a6
a8=q+a6
a9=p+a6
r=c1-ao
if uint32(ao)<=uint32(r){o=a7
p=a9
q=a8
c1=r
a0=H
goto aY
}
if r==0{be=H
goto k
}
if r&1!=0{goto a1
}
df=a7
dg=a9
dh=a8
ba=H
di=r
a2:if r==1{be=ba
goto k
}
ap=df
aq=dg
ar=dh
bb=ba
dj=di
a3:dk= *_i32(a,uint32(aq))
dl=dk-bb
dm= *_i32(a,uint32(ar))
*_i32(a,uint32(ap))=dl-dm
bc=4
dn= *_i32(a,uint32(aq+bc))
do=base.B2i32(uint32(dl)<uint32(dm))+base.B2i32(uint32(dk)<uint32(bb))
dp=dn-do
dq= *_i32(a,uint32(ar+bc))
*_i32(a,uint32(ap+bc))=dp-dq
dr=base.B2i32(uint32(dp)<uint32(dq))+base.B2i32(uint32(dn)<uint32(do))
bd=8
ds=dj-2
if ds!=0{ap=ap+bd
aq=aq+bd
ar=ar+bd
bb=dr
dj=ds
goto a3
}
be=dr
k:bo=be
bp=11135
goto g
aZ:c5= -1
goto a0
a1:dc= *_i32(a,uint32(a9))
dd=dc-H
de= *_i32(a,uint32(a8))
*_i32(a,uint32(a7))=dd-de
bs=20
df=o+bs
dg=p+bs
dh=q+bs
ba=base.B2i32(uint32(dd)<uint32(de))+base.B2i32(uint32(dc)<uint32(H))
di=r-1
goto a2
Z:dz=11135
goto aa
ab:dA=b
goto ac
ad:j=dA
goto ae
ah: *_i32(a,uint32(l0)+12)=0
goto i
}
func Fn17845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,C,D,E,F,d,G,e,H,j,I,h,J,f,K,g int32
var L,i,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce int32
var cf,cg,ch,ci,cj,b,u,ck,v,n,cl,k,w,l,o,p int32
var x,y,cm,cn,q,r,s,z,co,cp,t,cq,cr,A,B,cs int32
c=0
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
m.G0=E-32
Fn17286(m,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=Fn17288(m,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=Fn17288(m,l4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=Fn17288(m,l4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
h=Fn17288(m,l4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=Fn17288(m,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=Fn17288(m,l4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=Fn17288(m,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if i==0{b=c
goto b
}
O= *_i32(a,uint32(l1)+8)
P= *_i32(a,uint32(l2)+8)
Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+128)
S=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,O,P,l4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{b=c
goto b
}
U= *_i32(a,uint32(l1)+16)
V= *_i32(a,uint32(l2)+16)
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W)+128)
Y=m.T0[X].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,U,V,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{b=c
goto b
}
aa= *_i32(a,uint32(l1)+8)
ab= *_i32(a,uint32(l2)+16)
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(ac)+128)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,aa,ab,l4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{b=c
goto b
}
ag= *_i32(a,uint32(l1)+16)
ah= *_i32(a,uint32(l2)+8)
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+128)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,h,ag,ah,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{b=c
goto b
}
am= *_i32(a,uint32(l0)+68)
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+128)
ap=m.T0[ao].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,am,d,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{b=c
goto b
}
ar= *_i32(a,uint32(l0)+40)
as=Fn17355(m,g,i,g,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{b=c
goto b
}
au= *_i32(a,uint32(l0)+40)
av=Fn17355(m,i,h,f,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{b=c
goto b
}
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+128)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,i,g,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{b=c
goto b
}
aB= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(aB)+132)
aD=m.T0[aC].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,d,l4)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{b=c
goto b
}
aF= *_i32(a,uint32(l0)+72)
aG= *_i32(a,uint32(l0)+40)
aH=Fn17362(m,j,aF,2,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{b=c
goto b
}
aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ)+128)
aL=m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,j,d,l4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{b=c
goto b
}
aN= *_i32(a,uint32(l0)+40)
aO=Fn17361(m,g,g,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{b=c
goto b
}
aQ= *_i32(a,uint32(l0)+40)
aR=Fn17358(m,h,f,h,aQ)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{b=c
goto b
}
aT= *_i32(a,uint32(l2)+16)
aU= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(aU)+132)
aW=m.T0[aV].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,aT,h,l4)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{b=c
goto b
}
aY= *_i32(a,uint32(l2)+16)
aZ= *_i32(a,uint32(l3)+8)
a0= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(a0)+128)
a2=m.T0[a1].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,aY,aZ,l4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{b=c
goto b
}
a4= *_i32(a,uint32(l0)+40)
a5=Fn17355(m,d,d,g,a4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{b=c
goto b
}
a7= *_i32(a,uint32(l2)+8)
a8= *_i32(a,uint32(l0)+40)
a9=Fn17358(m,a7,d,f,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{b=c
goto b
}
bb= *_i32(a,uint32(l1)+8)
bc= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(bc)+132)
be=m.T0[bd].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,bb,l4)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{b=c
goto b
}
bg= *_i32(a,uint32(l1)+16)
bh= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(bh)+132)
bj=m.T0[bi].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,bg,l4)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{b=c
goto b
}
bl= *_i32(a,uint32(l0)+68)
bm= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(bm)+128)
bo=m.T0[bn].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,g,bl,l4)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{b=c
goto b
}
bq= *_i32(a,uint32(l1)+8)
br= *_i32(a,uint32(l1)+16)
bs= *_i32(a,uint32(l0)+40)
bt=Fn17355(m,e,bq,br,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{b=c
goto b
}
bv= *_i32(a,uint32(l0))
bw= *_i32(a,uint32(bv)+132)
bx=m.T0[bw].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,e,l4)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{b=c
goto b
}
bz= *_i32(a,uint32(l0)+40)
bA=Fn17358(m,e,e,f,bz)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{b=c
goto b
}
bC= *_i32(a,uint32(l0)+40)
bD=Fn17358(m,e,e,g,bC)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{b=c
goto b
}
bF= *_i32(a,uint32(l0)+40)
bG=Fn17358(m,h,f,i,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{b=c
goto b
}
bI= *_i32(a,uint32(l0))
bJ= *_i32(a,uint32(bI)+132)
bK=m.T0[bJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,h,h,l4)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{b=c
goto b
}
bM= *_i32(a,uint32(l0))
bN= *_i32(a,uint32(bM)+128)
bO=m.T0[bN].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,g,e,l4)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{b=c
goto b
}
bQ= *_i32(a,uint32(l0))
bR= *_i32(a,uint32(bQ)+128)
bS=m.T0[bR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,j,d,l4)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{b=c
goto b
}
bU= *_i32(a,uint32(l1)+8)
bV= *_i32(a,uint32(l0)+40)
bW=Fn17358(m,bU,h,d,bV)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{b=c
goto b
}
bY= *_i32(a,uint32(l0)+40)
bZ=Fn17355(m,h,f,i,bY)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{b=c
goto b
}
b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1)+132)
b3=m.T0[b2].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,g,l4)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{b=c
goto b
}
b5= *_i32(a,uint32(l0))
b6= *_i32(a,uint32(b5)+128)
b7=m.T0[b6].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,f,j,l4)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{b=c
goto b
}
b9= *_i32(a,uint32(l0))
ca= *_i32(a,uint32(b9)+128)
cb=m.T0[ca].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,e,h,l4)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==0{b=c
goto b
}
cd= *_i32(a,uint32(l0)+40)
ce=Fn17361(m,e,e,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{b=c
goto b
}
cg= *_i32(a,uint32(l1)+16)
ch= *_i32(a,uint32(l0)+40)
ci=Fn17355(m,cg,f,e,ch)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
b=base.B2i32(ci!=0)
b:if l4!=0{goto g
}
c:cs=m.G0
m.G0=cs+32
return b
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:u= *_i32(a,uint32(l4)+36)
if u!=0{goto h
}
ck= *_i32(a,uint32(l4)+24)
v=ck-1
*_i32(a,uint32(l4)+24)=v
n= *_i32(a,uint32(l4)+32)
cl= *_i32(a,uint32(l4)+20)
k= *_i32(a,uint32(cl+v<<2))
if uint32(n)<=uint32(k){goto d
}
w= *_i32(a,uint32(l4)+12)
l=n-k
*_i32(a,uint32(l4)+12)=w-l
o=1
p=(w-o)&15
if l&o==0{q=l
r=p
goto e
}
x=1
y=l-x
if p!=0{q=y
r=p-x
goto e
}
cm= *_i32(a,uint32(l4)+4)
cn= *_i32(a,uint32(cm)+320)
*_i32(a,uint32(l4)+4)=cn
q=y
r=15
e:if n==k+o{goto d
}
s=r
z=q
i:if s==0{goto j
}
t=s-1
k:if t!=0{goto l
}
cq= *_i32(a,uint32(l4)+4)
cr= *_i32(a,uint32(cq)+320)
*_i32(a,uint32(l4)+4)=cr
A=15
m:B=z-2
if B!=0{s=A
z=B
goto i
}
d: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=k
goto c
h: *_i32(a,uint32(l4)+36)=u-1
goto c
j:co= *_i32(a,uint32(l4)+4)
cp= *_i32(a,uint32(co)+320)
*_i32(a,uint32(l4)+4)=cp
t=15
goto k
l:A=t-1
goto m
}
func Fn17846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,f int32
var ab,d,ac,t,ad,j,ae,k,af,u,ag,e,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int32
var a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS int32
var v,w,bT,bU,bV,x,bW,bX,bY,y,z,bZ,b0,b1,A,b2 int32
var b3,b4,b5,b6,b7,b8,b9,ca,B,cb,C,cc,cd,ce,cf,D int32
var b,E,cg,F,l,ch,g,G,h,n,o,H,I,ci,cj,p int32
var q,r,J,ck,cl,s,cm,cn,K,L,i,co int32
c=0
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
m.G0=P-32
Q= *_i32(a,uint32(l1)+16)
R= *_i32(a,uint32(Q)+4)
if R==0{goto h
}
U= *_i32(a,uint32(l2)+16)
V= *_i32(a,uint32(U)+4)
if V==0{goto i
}
Fn17286(m,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f=Fn17288(m,l4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=Fn17288(m,l4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
t=Fn17288(m,l4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
j=Fn17288(m,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
k=Fn17288(m,l4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
u=Fn17288(m,l4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=Fn17288(m,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if e==0{b=c
goto b
}
ai= *_i32(a,uint32(l3)+12)
aj= *_i32(a,uint32(l0)+40)
ak=Fn17361(m,k,ai,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{b=c
goto b
}
am= *_i32(a,uint32(l1)+8)
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+128)
ap=m.T0[ao].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,am,k,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{b=c
goto b
}
ar= *_i32(a,uint32(l2)+16)
as= *_i32(a,uint32(l0))
at= *_i32(a,uint32(as)+128)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,ar,e,l4)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{b=c
goto b
}
aw= *_i32(a,uint32(l1)+16)
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+128)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,u,aw,e,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{b=c
goto b
}
aB= *_i32(a,uint32(l0)+72)
aC= *_i32(a,uint32(l0)+40)
aD=Fn17361(m,d,aB,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{b=c
goto b
}
aF= *_i32(a,uint32(l2)+16)
aG= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(aG)+128)
aI=m.T0[aH].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,aF,d,l4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{b=c
goto b
}
aK= *_i32(a,uint32(l1)+16)
aL= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(aL)+132)
aN=m.T0[aM].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,j,aK,l4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{b=c
goto b
}
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP)+128)
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,t,j,d,l4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{b=c
goto b
}
aT= *_i32(a,uint32(l1)+16)
aU= *_i32(a,uint32(l0)+68)
aV= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(aV)+128)
aX=m.T0[aW].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,aT,aU,l4)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{b=c
goto b
}
aZ= *_i32(a,uint32(l3)+8)
a0= *_i32(a,uint32(l1)+8)
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(a1)+128)
a3=m.T0[a2].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,aZ,a0,l4)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{b=c
goto b
}
a5= *_i32(a,uint32(l0)+40)
a6=Fn17355(m,d,d,e,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{b=c
goto b
}
a8= *_i32(a,uint32(l2)+16)
a9= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(a9)+128)
bb=m.T0[ba].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,a8,d,l4)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{b=c
goto b
}
bd= *_i32(a,uint32(l3)+8)
be= *_i32(a,uint32(l1)+16)
bf= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(bf)+128)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,bd,be,l4)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{b=c
goto b
}
bj= *_i32(a,uint32(l1)+8)
bk= *_i32(a,uint32(l0)+40)
bl=Fn17355(m,e,bj,f,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{b=c
goto b
}
bn= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(bn)+128)
bp=m.T0[bo].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,e,d,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{b=c
goto b
}
br= *_i32(a,uint32(l0)+40)
bs=Fn17355(m,e,e,t,br)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{b=c
goto b
}
bu= *_i32(a,uint32(l1)+8)
bv= *_i32(a,uint32(l0)+40)
bw=Fn17358(m,f,f,bu,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{b=c
goto b
}
by= *_i32(a,uint32(l0))
bz= *_i32(a,uint32(by)+132)
bA=m.T0[bz].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,f,l4)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{b=c
goto b
}
bC= *_i32(a,uint32(l2)+8)
bD= *_i32(a,uint32(l0))
bE= *_i32(a,uint32(bD)+128)
bF=m.T0[bE].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,f,bC,l4)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{b=c
goto b
}
bH= *_i32(a,uint32(l0)+40)
bI=Fn17358(m,f,e,f,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{b=c
goto b
}
bK= *_i32(a,uint32(l2)+16)
bL= *_i32(a,uint32(l0))
bM= *_i32(a,uint32(bL)+128)
bN=m.T0[bM].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,bK,k,l4)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{b=c
goto b
}
bP= *_i32(a,uint32(l0))
bQ= *_i32(a,uint32(bP)+128)
bR=m.T0[bQ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,d,j,d,l4)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{b=c
goto b
}
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+148)
if w!=0{goto j
}
x=v
k:bW= *_i32(a,uint32(x)+140)
bX=m.T0[bW].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,d,l4)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{b=c
goto b
}
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+144)
if z!=0{goto l
}
A=y
m:b2= *_i32(a,uint32(l1)+8)
b3= *_i32(a,uint32(A)+128)
b4=m.T0[b3].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b2,u,d,l4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{b=c
goto b
}
b6= *_i32(a,uint32(l1)+12)
b7= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(b7)+128)
b9=m.T0[b8].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b6,f,d,l4)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{b=c
goto b
}
B= *_i32(a,uint32(l1)+16)
cb= *_i32(a,uint32(l0))
C= *_i32(a,uint32(cb)+152)
if C!=0{goto n
}
ce=Fn17316(m,B,1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{b=c
goto b
}
o:D=1
*_i32(a,uint32(l1)+20)=D
b=D
b:if l4!=0{goto p
}
d:i=b
c:co=m.G0
m.G0=co+32
return i
g:base.Wasm_trap_unreachable()
for{}
h:S=Fn17773(m,l0,l1)
a=m.M
T=m.ExcPending
if T==0{i=S
goto c
}
a:return 0
i:W=Fn17760(m,l1,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto q
}
Y=Fn17780(m,l0,l1,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
i=base.B2i32(Y!=0)
goto c
q:i=0
goto c
j:bT=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,d,l4)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{b=c
goto b
}
bV= *_i32(a,uint32(l0))
x=bV
goto k
l:bZ=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,d,l4)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{b=c
goto b
}
b1= *_i32(a,uint32(l0))
A=b1
goto m
n:cc=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,l0,B,l4)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc!=0{goto o
}
b=c
goto b
p:E= *_i32(a,uint32(l4)+36)
if E!=0{goto r
}
cg= *_i32(a,uint32(l4)+24)
F=cg-1
*_i32(a,uint32(l4)+24)=F
l= *_i32(a,uint32(l4)+32)
ch= *_i32(a,uint32(l4)+20)
g= *_i32(a,uint32(ch+F<<2))
if uint32(l)<=uint32(g){goto e
}
G= *_i32(a,uint32(l4)+12)
h=l-g
*_i32(a,uint32(l4)+12)=G-h
n=1
o=(G-n)&15
if h&n==0{p=h
q=o
goto f
}
H=1
I=h-H
if o!=0{p=I
q=o-H
goto f
}
ci= *_i32(a,uint32(l4)+4)
cj= *_i32(a,uint32(ci)+320)
*_i32(a,uint32(l4)+4)=cj
p=I
q=15
f:if l==g+n{goto e
}
r=q
J=p
s:if r==0{goto t
}
s=r-1
u:if s!=0{goto v
}
cm= *_i32(a,uint32(l4)+4)
cn= *_i32(a,uint32(cm)+320)
*_i32(a,uint32(l4)+4)=cn
K=15
w:L=J-2
if L!=0{r=K
J=L
goto s
}
e: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=g
goto d
r: *_i32(a,uint32(l4)+36)=E-1
goto d
t:ck= *_i32(a,uint32(l4)+4)
cl= *_i32(a,uint32(ck)+320)
*_i32(a,uint32(l4)+4)=cl
s=15
goto u
v:K=s-1
goto w
}
func Fn19370(m*base.Module,l0 int32)int32{bg:=m.M
var z,G,H,aV,I,aW,J,aX,K,aY,L,aZ,N,a0,O,a1 int32
var P,a2,Q,a3,R,a4,S,a5,T,a6,U,a7,V,a8,W,a9 int32
var X,ba,Y,bb,Z,bc,bd,aa,ab,A,ac,be,f int32
var ad,b,B,ae,c,af,d,ag,ah,g,ai,aj,h,ak,al,i int64
var am,an,j,ao,ap,k,aq,ar,l,as,at,n,au,av,o,aw int64
var ax,p,ay,az,q,aA,aB,r,aC,aD,s,aE,aF,t,aG,aH int64
var u,aI,aJ,C,aK,a,D,e,aL,aM,aN,v,E,aO,aP,aQ int64
var w,aR,x,aS,aT,y,aU,F,bf int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba
_,_,_=bb,bc,bd
z=base.I32_rotl(l0-2048,int32(23))
if base.B2i32(uint32(z)<=26)&(int32(base.Ui32(int32(67115285))>>(uint(z)%32))&1)==0{if 687736<l0{f=1200
}else{if l0<8{f=0
}else{ad=base.I64_extend_i32_u(l0)*181704
b=ad
G=0
for{H=G+262144
B=int64(uint64(b)>>1)
if 1048575<uint64(b){b=B
G=H
continue
}
break
break
}
aV=base.B2i32(741455<uint64(b))
if 741455<uint64(b){I=131072
}else{I=0
}
if 741455<uint64(b){ae=19
}else{ae=18
}
c=int64(uint64(B*B)>>(uint(ae)%64))
aW=base.B2i32(370727<uint64(c))
if 370727<uint64(c){J=65536
}else{J=0
}
if 370727<uint64(c){af=19
}else{af=18
}
d=int64(uint64(c*c)>>(uint(af)%64))
aX=base.B2i32(370727<uint64(d))
if 370727<uint64(d){K=32768
}else{K=0
}
if 370727<uint64(d){ag=19
}else{ag=18
}
ah=int64(uint64(d*d)>>(uint(ag)%64))
g=ah*ah
aY=base.B2i32(137438953471<uint64(g))
if 137438953471<uint64(g){L=16384
}else{L=0
}
if 137438953471<uint64(g){ai=19
}else{ai=18
}
aj=int64(uint64(g)>>(uint(ai)%64))
h=aj*aj
aZ=base.B2i32(137438953471<uint64(h))
if 137438953471<uint64(h){N=8192
}else{N=0
}
if 137438953471<uint64(h){ak=19
}else{ak=18
}
al=int64(uint64(h)>>(uint(ak)%64))
i=al*al
a0=base.B2i32(137438953471<uint64(i))
if 137438953471<uint64(i){O=4096
}else{O=0
}
if 137438953471<uint64(i){am=19
}else{am=18
}
an=int64(uint64(i)>>(uint(am)%64))
j=an*an
a1=base.B2i32(137438953471<uint64(j))
if 137438953471<uint64(j){P=2048
}else{P=0
}
if 137438953471<uint64(j){ao=19
}else{ao=18
}
ap=int64(uint64(j)>>(uint(ao)%64))
k=ap*ap
a2=base.B2i32(137438953471<uint64(k))
if 137438953471<uint64(k){Q=1024
}else{Q=0
}
if 137438953471<uint64(k){aq=19
}else{aq=18
}
ar=int64(uint64(k)>>(uint(aq)%64))
l=ar*ar
a3=base.B2i32(137438953471<uint64(l))
if 137438953471<uint64(l){R=512
}else{R=0
}
if 137438953471<uint64(l){as=19
}else{as=18
}
at=int64(uint64(l)>>(uint(as)%64))
n=at*at
a4=base.B2i32(137438953471<uint64(n))
if 137438953471<uint64(n){S=256
}else{S=0
}
if 137438953471<uint64(n){au=19
}else{au=18
}
av=int64(uint64(n)>>(uint(au)%64))
o=av*av
a5=base.B2i32(137438953471<uint64(o))
if 137438953471<uint64(o){T=128
}else{T=0
}
if 137438953471<uint64(o){aw=19
}else{aw=18
}
ax=int64(uint64(o)>>(uint(aw)%64))
p=ax*ax
a6=base.B2i32(137438953471<uint64(p))
if 137438953471<uint64(p){U=64
}else{U=0
}
if 137438953471<uint64(p){ay=19
}else{ay=18
}
az=int64(uint64(p)>>(uint(ay)%64))
q=az*az
a7=base.B2i32(137438953471<uint64(q))
if 137438953471<uint64(q){V=32
}else{V=0
}
if 137438953471<uint64(q){aA=19
}else{aA=18
}
aB=int64(uint64(q)>>(uint(aA)%64))
r=aB*aB
a8=base.B2i32(137438953471<uint64(r))
if 137438953471<uint64(r){W=16
}else{W=0
}
if 137438953471<uint64(r){aC=19
}else{aC=18
}
aD=int64(uint64(r)>>(uint(aC)%64))
s=aD*aD
a9=base.B2i32(137438953471<uint64(s))
if 137438953471<uint64(s){X=8
}else{X=0
}
if 137438953471<uint64(s){aE=19
}else{aE=18
}
aF=int64(uint64(s)>>(uint(aE)%64))
t=aF*aF
ba=base.B2i32(137438953471<uint64(t))
if 137438953471<uint64(t){Y=4
}else{Y=0
}
if 137438953471<uint64(t){aG=19
}else{aG=18
}
aH=int64(uint64(t)>>(uint(aG)%64))
u=aH*aH
bb=base.B2i32(137438953471<uint64(u))
if 137438953471<uint64(u){Z=2
}else{Z=0
}
if 137438953471<uint64(u){aI=19
}else{aI=18
}
aJ=int64(uint64(u)>>(uint(aI)%64))
C=18
aK=base.I64_div_u_s(base.I64_extend_i32_u(H|(I|J|K|L|N|O)+P+Q+R+S+T+U+V+W+X+Y+Z+base.B2i32(137438953471<uint64(aJ*aJ)))<<(uint(C)%64),int64(378193))
a=63
D=0
e=int64(uint64(int64(uint64(aK*ad)>>(uint(C)%64))*aK)>>(uint(C)%64))
for{aL=1
aM=D<<(uint(aL)%64)
aN=aM|aL
v=D*aN*6
bc=base.B2i32(uint64(v)<uint64(int64(uint64(e)>>(uint(a)%64))))
if uint64(v)<uint64(int64(uint64(e)>>(uint(a)%64))){E=aN
}else{E=aM
}
aO=1
aP=E<<(uint(aO)%64)
aQ=aP|aO
w=E*aQ*6
aR= -1
x=a-3
aS=0
if uint64(v)<uint64(int64(uint64(e)>>(uint(a)%64))){aT=(v^aR)<<(uint(a)%64)
}else{aT=aS
}
y=aT+e
bd=base.B2i32(uint64(w)<uint64(int64(uint64(y)>>(uint(x)%64))))
if uint64(w)<uint64(int64(uint64(y)>>(uint(x)%64))){aU=(w^aR)<<(uint(x)%64)
}else{aU=aS
}
if uint64(w)<uint64(int64(uint64(y)>>(uint(x)%64))){F=aQ
}else{F=aP
}
if 5<a{a=a-6
D=F
e=aU+y
continue
}
break
break
}
bf=base.I64_div_u_s(int64(uint64(F*2064801792)>>18)-1229455,int64(181704))
aa=(base.I32_wrap_i64(bf)+4)&65528
if uint32(l0)<15361{ab=256
}else{ab=1200
}
if uint32(l0)<7681{A=192
}else{A=ab
}
if uint32(aa)<uint32(A){ac=aa
}else{ac=A
}
f=ac
}
}
}else{be=int32(*(*uint16)(unsafe.Add(bg,uint32(z<<1)+uint32(_consts[112]))))
f=be
}
return f&65535
}
func Fn19740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,b,R,S,T,i,U,d,j,k,V,l,W,X,Y,Z int32
var n,o,aa,p,ab,ac,ad,ae,q,r,af,s,ag,ah,ai,aj int32
var t,u,ak,v,al,am,an,ao,ap,aq,ar,as,at,w,e,x int32
var y,f,z,A,au,av,aw,g,B,C,ax,ay,az,aA,aB,D int32
var aC,E,F,G,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,H,aN int32
var aO,aP,aQ,I,aR,aS,aT,aU,J,aV,aW,aX,aY,K,aZ,a0 int32
var a1,a2,a3,L,a4,a5,h,a6,a7,a8,a9,ba,bb,bc,bd,be int32
var N,O,bf,P,bg,bh,bi,bj,bk,c int32
_,_,_=as,av,bb
Q=m.G0
b=Q-576
m.G0=b
*_i32(a,uint32(b)+572)=l1
R= *_i32(a,uint32(l0))
switch R{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
case 7:goto m
case 8:goto n
default:}
b:bk= *_i32(a,uint32(b)+572)
c=bk
c:m.G0=b+576
return c
o:N=0
O= *_i32(a,uint32(d)+4)
bf= *_i32(a,uint32(O))
if bf!=12{c=N
goto c
}
P= *_i32(a,uint32(O)+4)
bg= *_i32(a,uint32(P)+8)
bh= *_i32(a,uint32(P))
bi=Fn19781(m,9243752,bg,bh,b+572)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{c=N
goto c
}
goto b
d:c=0
goto c
n:ba= *_i32(a,uint32(l0)+4)
bb=Fn17010(m,b+16,256,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn19780(m,9314252,b+16,b+572)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto b
}
goto d
m:L= *_i32(a,uint32(l0)+4)
a4= *_i32(a,uint32(L)+8)
a5= *_i32(a,uint32(L))
h=Fn19801(m,a4,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if h!=0{goto p
}
e: *_i32(a,uint32(b)+572)=0
q:Fn18829(m,h,9126157,195)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
j:K=0
aZ= *_i32(a,uint32(l0)+4)
a0=Fn19864(m,aZ,b+16,256)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{c=K
goto c
}
a2=Fn19780(m,8939961,b+16,b+572)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto b
}
c=K
goto c
l:J= *_i32(a,uint32(l0)+4)
aV= *_i32(a,uint32(J)+8)
aW= *_i32(a,uint32(J))
aX=Fn19781(m,9271213,aV,aW,b+572)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto b
}
goto d
h:I= *_i32(a,uint32(l0)+4)
aR= *_i32(a,uint32(I)+8)
aS= *_i32(a,uint32(I))
aT=Fn19781(m,9212277,aR,aS,b+572)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto b
}
goto d
g:H= *_i32(a,uint32(l0)+4)
aN= *_i32(a,uint32(H)+8)
aO= *_i32(a,uint32(H))
aP=Fn19781(m,8797395,aN,aO,b+572)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto b
}
goto d
k:aL=Fn19780(m,8939459,9342777,b+572)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto b
}
goto d
i:aJ=Fn19780(m,8940843,9342777,b+572)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto b
}
goto d
f:S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(S))
i=Fn19065(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
switch i-1208{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
default:}
if i==649{goto o
}
ap= *_i32(a,uint32(d))
aq=Fn19064(m,b+16,256,ap,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<aq{goto v
}
w=b+272
e=0
w:x=w+e
y=int32(*_u8(a,uint32(e)+uint32(_consts[113])))
if y==0{goto x
}
*_u8(a,uint32(x))=uint8(y)
f=e+1
if 299!=f{e=f
goto w
}
z=w+f
A=e+8934069
y:au=0
*_u8(a,uint32(z))=uint8(au)
av=Fn37997(m,A)
a=m.M
z:aw= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(aw)+4)
B= *_i32(a,uint32(g))
if B==22{goto A
}
E=g
F=B
B:if F==12{goto C
}
D:aH=Fn19780(m,b+272,9342777,b+572)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto b
}
goto d
a:return 0
u:t=0
u= *_i32(a,uint32(d)+4)
ak= *_i32(a,uint32(u))
if ak!=12{c=t
goto c
}
v= *_i32(a,uint32(u)+4)
al= *_i32(a,uint32(v)+8)
am= *_i32(a,uint32(v))
an=Fn19781(m,8774932,al,am,b+572)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto b
}
c=t
goto c
t:q=0
r= *_i32(a,uint32(d)+4)
af= *_i32(a,uint32(r))
if af!=22{c=q
goto c
}
s= *_i32(a,uint32(r)+4)
ag= *_i32(a,uint32(s)+8)
ah= *_i32(a,uint32(s))
ai=Fn19781(m,8940763,ag,ah,b+572)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto b
}
c=q
goto c
s:n=0
o= *_i32(a,uint32(d)+4)
aa= *_i32(a,uint32(o))
if aa!=12{c=n
goto c
}
p= *_i32(a,uint32(o)+4)
ab= *_i32(a,uint32(p)+8)
ac= *_i32(a,uint32(p))
ad=Fn19781(m,8681633,ab,ac,b+572)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto b
}
c=n
goto c
r:j=0
k= *_i32(a,uint32(d)+4)
V= *_i32(a,uint32(k))
if V!=12{c=j
goto c
}
l= *_i32(a,uint32(k)+4)
W= *_i32(a,uint32(l)+8)
X= *_i32(a,uint32(l))
Y=Fn19781(m,8426090,W,X,b+572)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto b
}
c=j
goto c
v: *_i32(a,uint32(b))=b+16
as=Fn17239(m,b+272,300,8627037,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto z
x:z=x
A=8934068+e
goto y
A:C= *_i32(a,uint32(g)+4)
ax= *_i32(a,uint32(C)+8)
ay= *_i32(a,uint32(C))
az=Fn19781(m,b+272,ax,ay,b+572)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto b
}
aB= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(aB)+4)
aC= *_i32(a,uint32(D))
E=D
F=aC
goto B
C:G= *_i32(a,uint32(E)+4)
aD= *_i32(a,uint32(G)+8)
aE= *_i32(a,uint32(G))
aF=Fn19781(m,b+272,aD,aE,b+572)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto b
}
goto D
p:a7=Fn19780(m,8545822,h,b+572)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{goto q
}
goto e
goto e
}
func Fn20409(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,U,B,N,O,c,k,d,q,l,n,o,p,r,s,t int32
var u,V,W,X,Y,Z,P,Q,R,aa,C,ab,A,ac,ad,ae int32
var v,e,w,x,y,z,g,h,i,j,S,T,af,ag,ah,ai int32
var D,aj,ak,al,am,an,E,ao,ap,aq,ar,as,at,F,au,av int32
var aw,ax,ay,az,G,aA,H,aB,aC,aD,I,aE,aF,aG,aH,J int32
var aI,K,aJ,aK,L,aL,aM,b int32
f=0
U=m.G0
B=U-16
m.G0=B
if l0==f{b=f
goto b
}
N=1
if l1==0{b=N
goto b
}
O= *_i32(a,uint32(l1))
if O==0{b=N
goto b
}
c=l1
k=0
d=O
q=f
l=f
n=f
o=f
p=f
r=f
s=f
t=f
u=f
k:V=int32(*_u8(a,uint32(d)))
switch V-105{case 0:goto l
default:v=k
e=q
w=l
x=n
y=o
z=p
g=r
h=s
i=t
j=u
case 2:goto m
case 11:goto n
}
c:S=c+20
T= *_i32(a,uint32(S))
if T!=0{c=S
k=v
d=T
q=e
l=w
n=x
o=y
p=z
r=g
s=h
t=i
u=j
goto k
}
if g==0{goto f
}
af=Fn18902(m,g,12)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto f
}
Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9134896,110,8569015)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
D=0
Fn17930(m,57,104,D,D)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b=D
b:m.G0=B+16
return b
e:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9112625,A,8675447)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(B))=d
Fn17930(m,57,252,9040380,B)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b=0
goto b
o:if l==0{v=k
e=q
w=c
x=n
y=o
z=p
g=r
h=s
i=t
j=c
goto c
}
A=105
goto e
d:v=k
e=q
w=l
x=n
y=o
z=p
g=r
h=s
i=t
j=u
goto c
n:Y=int32(*_u8(a,uint32(d)+1))
switch Y-97{case 0:goto p
default:v=k
e=q
w=l
x=n
y=o
z=p
g=r
h=s
i=t
j=u
goto c
case 11:goto q
}
m:X=Fn37990(m,8762351,d+1)
a=m.M
if X!=0{goto d
}
if o==0{v=k
e=q
w=l
x=n
y=c
z=p
g=r
h=c
i=t
j=u
goto c
}
A=61
goto e
l:W=Fn37990(m,8762365,d+1)
a=m.M
if W!=0{goto d
}
if k==0{v=c
e=q
w=l
x=n
y=o
z=p
g=c
h=s
i=t
j=u
goto c
}
A=50
goto e
q:ab=Fn37990(m,9077079,d+2)
a=m.M
if ab==0{goto o
}
goto d
p:Z=int32(*_u8(a,uint32(d)+2))
if Z!=103{goto d
}
P=int32(*_u8(a,uint32(d)+3))
if P!=0{goto r
}
if n==0{v=k
e=c
w=l
x=c
y=o
z=p
g=r
h=s
i=t
j=u
goto c
}
A=93
goto e
r:if P!=108{goto d
}
Q=int32(*_u8(a,uint32(d)+4))
if Q!=101{goto s
}
R=int32(*_u8(a,uint32(d)+5))
if R!=110{goto t
}
aa=int32(*_u8(a,uint32(d)+6))
C=aa
g:if C!=0{goto d
}
if p==0{v=k
e=q
w=l
x=n
y=o
z=c
g=r
h=s
i=c
j=u
goto c
}
A=84
goto e
s:C=101-Q
goto g
t:C=110-R
goto g
a:return 0
f:if h==0{goto h
}
ak=Fn18902(m,h,32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto h
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9134896,116,8569015)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
E=0
Fn17930(m,57,104,E,E)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b=E
goto b
h:if i==0{goto i
}
ap= *_i32(a,uint32(l0)+684)
aq=Fn18902(m,i,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto i
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9134896,122,8569015)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
F=0
Fn17930(m,57,104,F,F)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b=F
goto b
i:if j==0{goto j
}
av= *_i32(a,uint32(l0)+692)
aw=Fn18902(m,j,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto j
}
Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9134896,128,8569015)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
G=0
Fn17930(m,57,104,G,G)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=G
goto b
j:H=1
if e==0{b=H
goto b
}
aB= *_i32(a,uint32(e)+4)
if aB!=5{goto u
}
aF=int32(*_u8(a,uint32(l0)+80))
if aF&2==0{goto v
}
K= *_i32(a,uint32(e)+12)
if uint32(K-17)<=4294967279{goto w
}
if K==0{b=H
goto b
}
aM= *_i32(a,uint32(e)+8)
base.MemoryCopy(m,aM,l0+628,K)
b=H
goto b
u:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9134896,134,8569015)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
I=0
Fn17930(m,57,104,I,I)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b=I
goto b
v:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9134896,138,8569015)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
J=0
Fn17930(m,57,119,J,J)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b=J
goto b
w:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9134896,142,8569015)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
L=0
Fn17930(m,57,118,L,L)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
b=L
goto b
}
func Fn21036(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,ab,ac,l,C,ad,b,D,ae,e,E,af,h,ag,F,G int32
var H,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,i,au int32
var t,av,I,aw,ax,ay,az,aA,aB,u,J,j,v,w,x,c int32
var aC,n,aD,K,L,N,y,aE,z,aF,aG,aH,aI,aJ,O,o int32
var P,aK,Q,R,S,f,T,aL,U,aM,A,V,W,aN,p,aO int32
var aP,X,q,aQ,B,aR,aS,aT,Y,aU,aV,aW,Z,aX,aY,aZ int32
var aa,r,k,s,a0,a1,a2,g,a3 int32
d=0
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(l2)+260)
l= *_i32(a,uint32(ac)+12)
C= *_i32(a,uint32(l2))
ad=m.G0
b=ad-48
m.G0=b
*_i32(a,uint32(b)+44)=ab
*_i32(a,uint32(b)+36)=d
D=l-1457
if uint32(D)<=2{goto i
}
e=d
j:if e==0{g=d
goto c
}
E=l-1457
if 2<uint32(E){g=d
goto c
}
af= *_i32(a,uint32(E<<2)+uint32(_consts[114]))
h=Fn17069(m,b+44,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if h==0{g=d
goto c
}
F=0
G=b+40
H=b+36
if G!=0{goto k
}
l:if H!=0{goto m
}
n:am= *_i32(a,uint32(b)+36)
an= *_i32(a,uint32(am))
ao=Fn19065(m,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=l{r=F
k=d
s=d
goto e
}
aq=Fn22821(m,C,8543232,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(e))
at= *_i32(a,uint32(af)+4)
i=Fn21467(m,as,at,8452663,aq)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if i==0{r=F
k=d
s=d
goto e
}
t=b+28
av= *_i32(a,uint32(b)+36)
if t==0{goto f
}
I= *_i32(a,uint32(av)+4)
if I==0{goto o
}
aw= *_i32(a,uint32(I))
*_i32(a,uint32(t))=aw
f:ax= *_i32(a,uint32(b)+28)
if ax!= -1{goto p
}
u= *_i32(a,uint32(b)+32)
if u<4{goto b
}
J= *_i32(a,uint32(i))
if J==0{goto d
}
j= *_i32(a,uint32(b)+40)
v= *_i32(a,uint32(j))
w=8
x=i+w
c=J
q:aC= *_i32(a,uint32(c)+4)
if aC==u{goto r
}
s:K= *_i32(a,uint32(x))
if K!=0{x=x+8
c=K
goto q
}
d:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9123696,210,9366908)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(e))
*_i32(a,uint32(b))=aI
Fn17930(m,57,245,8543471,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:r=i
k=0
s=d
e:Fn18829(m,r,9123696,263)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17071(m,h)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if k!=0{g=k
goto c
}
Fn20671(m,s)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
g=0
c:m.G0=b+48
if g!=0{goto t
}
u:return g
i:ae= *_i32(a,uint32(D<<2)+uint32(_consts[115]))
e=ae
goto j
a:return 0
k:ah= *_i32(a,uint32(h)+8)
ai= *_i32(a,uint32(ah)+8)
*_i32(a,uint32(G))=ai
aj= *_i32(a,uint32(h)+8)
ak= *_i32(a,uint32(aj))
*_i32(a,uint32(b+32))=ak
goto l
m:al= *_i32(a,uint32(h)+4)
*_i32(a,uint32(H))=al
goto n
o: *_i32(a,uint32(t))= -1
goto f
p:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9123696,187,9366908)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(e))
*_i32(a,uint32(b)+16)=aA
Fn17930(m,57,249,8415189,b+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
g:O=4-n
o=j+O
if L!=0{goto v
}
f=o
w:if y!=0{goto x
}
p=f
y:if z!=0{goto z
}
X=p
A:if X!=u+j{goto b
}
q=Fn21891(m,C,l2+4,l)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if q==0{goto b
}
B=0
aR= *_i32(a,uint32(c)+24)
if aR!=0{goto B
}
Y=0
C:aU= *_i32(a,uint32(c)+36)
if aU!=0{goto D
}
Z=0
E:aX= *_i32(a,uint32(e)+48)
aY=Fn20668(m,q,B,B,Y,32,Z,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto F
}
aa=B
G:r=i
k=aa
s=q
goto e
H:L= *_i32(a,uint32(c)+24)
N=32
if L|N!=N{goto d
}
y= *_i32(a,uint32(c)+36)
if y!=0{goto I
}
J:z= *_i32(a,uint32(c)+44)
if z==0{goto g
}
aF= *_i32(a,uint32(e)+52)
if z==aF{goto g
}
goto d
h:goto H
r:n= *_i32(a,uint32(c)+8)
if n==4{goto h
}
aD= *_i32(a,uint32(c)+12)
if aD==int32(uint32(int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(v,w))>>(uint(n<<3)%32)){goto h
}
goto s
I:aE= *_i32(a,uint32(e)+48)
if y!=aE{goto d
}
goto J
v:P= *_i32(a,uint32(c)+20)
if 6-n==P{goto K
}
if P!=O{goto b
}
S=o
L:f=S+32
goto w
K:aK=int32(*_u16(a,uint32(c)+16))
Q=int32(*_u16(a,uint32(o)))
R=8
if aK!=(Q<<(uint(R)%32)|int32(uint32(Q)>>(uint(R)%32)))&65535{goto b
}
S=o+2
goto L
x:T=f+4
aL= *_i32(a,uint32(c)+32)
U=j+aL
if T==U{goto M
}
if f!=U{goto b
}
W=f
N:aN= *_i32(a,uint32(e)+48)
p=W+aN
goto y
M:aM= *_i32(a,uint32(c)+28)
A= *_i32(a,uint32(f))
V=8
if aM!=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(A,V){goto b
}
W=T
goto N
z:aO= *_i32(a,uint32(c)+40)
if p!=j+aO{goto b
}
aP= *_i32(a,uint32(e)+52)
X=p+aP
goto A
B:aS= *_i32(a,uint32(b)+40)
aT= *_i32(a,uint32(c)+20)
Y=aS+aT
goto C
D:aV= *_i32(a,uint32(b)+40)
aW= *_i32(a,uint32(c)+32)
Z=aV+aW
goto E
F:aa=q
goto G
t:a3= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=a3+l1
goto u
}
func Fn21552(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,A,s,B,u,t,b,c,d,e,f,g,h,i,K,L int32
var C,D,N,z,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,j,k,l,n,o,p,q,r,E,F,ad,ae,af int32
var ag,ah,G,ai,aj,ak,al,H,am,an,ao,ap,aq,ar,I,as int32
var at,au,av,aw,ax,ay,J,az,aA,aB,w,aC,aD,aE,x int32
var y int64
v=0
A=m.G0
s=A+ -64
m.G0=s
if l0==v{x=v
goto d
}
y=0
*_i64(a,uint32(s)+56)=y
*_i64(a,uint32(s)+48)=y
*_i64(a,uint32(s)+40)=y
*_i64(a,uint32(s)+32)=y
*_i64(a,uint32(s)+24)=y
*_i64(a,uint32(s)+16)=y
*_i64(a,uint32(s)+8)=y
if l1==0{goto e
}
B= *_i32(a,uint32(l1))
if B==0{goto e
}
u=l1
t=B
b=v
c=v
d=v
e=v
f=v
g=v
h=v
i=v
h:K=int32(*_u8(a,uint32(t)))
switch K-100{case 0:goto i
default:j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
case 7:goto j
case 8:goto k
case 9:goto l
case 12:goto m
case 15:goto n
}
a:E=u+20
F= *_i32(a,uint32(E))
if F!=0{u=E
t=F
b=j
c=k
d=l
e=n
f=o
g=p
h=q
i=r
goto h
}
e:ad=Fn21542(m,l0,A+-56)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{x=v
goto d
}
af= *_i32(a,uint32(l0)+4)
if af==0{goto o
}
aj= *_i32(a,uint32(s)+28)
if aj!=0{goto p
}
q:ap= *_i32(a,uint32(s)+32)
if ap!=0{goto r
}
s:av= *_i32(a,uint32(s)+36)
if av!=0{goto t
}
f:x=1
d:m.G0=s- -64
return x
c:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
Fn17929(m,9111922,w,8674020)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(s))=t
Fn17930(m,57,252,9040380,s)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
x=v
goto d
n:ac=Fn37990(m,8498094,t+1)
a=m.M
if ac!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if i!=0{goto u
}
*_i32(a,uint32(s)+24)=u
j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=u
goto a
m:Y=int32(*_u8(a,uint32(t)+1))
if Y!=114{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
Z=int32(*_u8(a,uint32(t)+2))
switch Z-101{case 0:goto v
default:j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
case 10:goto w
}
l:X=Fn37990(m,8986118,t+1)
a=m.M
if X!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if f!=0{goto x
}
*_i32(a,uint32(s)+8)=u
j=b
k=c
l=d
n=e
o=u
p=g
q=h
r=i
goto a
k:W=Fn37990(m,8800060,t+1)
a=m.M
if W!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if e!=0{goto y
}
*_i32(a,uint32(s)+32)=u
j=b
k=c
l=d
n=u
o=f
p=g
q=h
r=i
goto a
j:T=int32(*_u8(a,uint32(t)+1))
if T!=101{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
U=int32(*_u8(a,uint32(t)+2))
if U!=121{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
V=int32(*_u8(a,uint32(t)+3))
if V!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if d!=0{goto z
}
*_i32(a,uint32(s)+20)=u
j=b
k=c
l=u
n=e
o=f
p=g
q=h
r=i
goto a
i:L=int32(*_u8(a,uint32(t)+1))
switch L-97{case 0:goto A
default:j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
case 8:}
O=int32(*_u8(a,uint32(t)+2))
if O!=103{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
P=int32(*_u8(a,uint32(t)+3))
if P!=101{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
Q=int32(*_u8(a,uint32(t)+4))
if Q!=115{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
R=int32(*_u8(a,uint32(t)+5))
if R!=116{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
S=int32(*_u8(a,uint32(t)+6))
if S!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if c!=0{goto B
}
*_i32(a,uint32(s)+16)=u
j=b
k=u
l=d
n=e
o=f
p=g
q=h
r=i
goto a
A:C=int32(*_u8(a,uint32(t)+2))
if C!=116{goto C
}
D=int32(*_u8(a,uint32(t)+3))
if D!=97{goto D
}
N=int32(*_u8(a,uint32(t)+4))
z=N
g:if z!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if b!=0{goto E
}
*_i32(a,uint32(s)+36)=u
j=u
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
C:z=116-C
goto g
D:z=97-D
goto g
E:w=454
goto c
B:w=496
goto c
z:w=535
goto c
y:w=548
goto c
x:w=559
goto c
w:ab=Fn37990(m,8594316,t+3)
a=m.M
if ab!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if h!=0{goto F
}
*_i32(a,uint32(s)+12)=u
j=b
k=c
l=d
n=e
o=f
p=g
q=u
r=i
goto a
v:aa=Fn37990(m,8427485,t+3)
a=m.M
if aa!=0{j=b
k=c
l=d
n=e
o=f
p=g
q=h
r=i
goto a
}
if g==0{*_i32(a,uint32(s)+28)=u
j=b
k=c
l=d
n=e
o=f
p=u
q=h
r=i
goto a
}
w=578
goto c
F:w=589
goto c
u:w=602
goto c
b:return 0
o:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
Fn17929(m,9130851,986,8568493)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
G=0
Fn17930(m,57,125,G,G)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
x=v
goto d
p:ak= *_i32(a,uint32(l0)+32)
Fn18829(m,ak,9130851,991)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
H=0
*_i32(a,uint32(l0)+32)=H
am= *_i32(a,uint32(s)+28)
an=Fn18914(m,am,l0+32,H,l0+36)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an==0{x=v
goto d
}
goto q
r:aq= *_i32(a,uint32(l0)+40)
Fn18829(m,aq,9130851,999)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
I=0
*_i32(a,uint32(l0)+40)=I
as= *_i32(a,uint32(s)+32)
at=Fn18914(m,as,l0+40,I,l0+44)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at==0{x=v
goto d
}
goto s
t:aw= *_i32(a,uint32(l0)+48)
ax= *_i32(a,uint32(l0)+52)
Fn18831(m,aw,ax,9130851,1007)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
J=0
*_i32(a,uint32(l0)+48)=J
az= *_i32(a,uint32(s)+36)
aA=Fn18914(m,az,l0+48,J,l0+52)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA==0{x=v
goto d
}
goto f
goto f
}
func Fn23132(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,E,F,c,G,H,I,J,K,L,N,O,q,P,Q,R int32
var S,T,U,f,V,r,W,g,s,X,Y,Z,aa,ab,ac,ad int32
var h,ae,af,ag,ah,ai,aj,i,ak,j,al,am,k,an,ao,ap int32
var aq,ar,as,at,au,av,t,aw,u,ax,ay,v,az,w,aA,aB int32
var b int32
var aC,x,y,aD,z,l,d,aE,A,n,B,o,p,C,e,aF int64
var aG,aH int64
_,_=I,aq
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
c=F-176
m.G0=c
switch l1-1{case 0:goto e
default:b=12
case 3:goto f
case 4:goto g
case 5:goto h
case 9:goto i
case 11:goto j
case 12:goto k
case 15:goto l
case 19:goto m
case 39:goto n
case 42:goto o
}
a:m.G0=c+176
return b
d:base.Wasm_trap_unreachable()
for{}
i:v= *_i32(a,uint32(l2))
if v<0{goto p
}
w=int32(*_u16(a,uint32(l0)+18))
if v==0{goto q
}
aB=w|4
*_u16(a,uint32(l0)+18)=uint16(aB)
b=0
goto a
k:t= *_i32(a,uint32(l2))
if t<0{goto r
}
u=int32(*_u16(a,uint32(l0)+18))
if t==0{goto s
}
ay=u|16
*_u16(a,uint32(l0)+18)=uint16(ay)
b=0
goto a
j:as= *_i32(a,uint32(l0)+4)
at= *_i32(a,uint32(as)+16)
*_i32(a,uint32(c))=at
au=Fn22877(m,8635152,c)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
*_i32(a,uint32(l2))=au
b=0
goto a
l:ak= *_i32(a,uint32(l0)+4)
aH=int64(*_i32(a,uint32(ak)+8))
j=0
al=Fn22857(m)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al!=0{b=j
goto a
}
k=Fn22859(m,aH)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if k==0{b=j
goto a
}
ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(ao)+8)
aq=Fn22883(m,ap,k)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(l2))=k
b=j
goto a
m:h=0
ae= *_i32(a,uint32(l0)+8)
if ae==h{i=h
goto c
}
af= *_i32(a,uint32(l0)+32)
ag= *(*int32)(unsafe.Add(a,_consts[116]))
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,af,c+32)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=0{i=1
goto c
}
aF= *_i64(a,uint32(c)+40)
aj= *_i32(a,uint32(l0)+8)
aG= *_i64(a,uint32(aj)+8)
i=base.B2i32(aF!=aG)
c: *_i32(a,uint32(l2))=i
b=h
goto a
n:g=0
*_i32(a,uint32(l2))=g
s= *_i32(a,uint32(l0)+36)
if s==g{b=g
goto a
}
X= *_i32(a,uint32(s))
e=0
*_i64(a,uint32(c)+48)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+56)=e
*_i64(a,uint32(c)+48)=5
*_i64(a,uint32(c)+40)=123
Y=1
*_u16(a,uint32(c)+32)=uint16(Y)
Z= *_i32(a,uint32(X)+12)
*_i32(a,uint32(c)+16)=c+32
aa= *(*int32)(unsafe.Add(a,_consts[117]))
ab=m.T0[aa].(func(*base.Module,int32,int32,int32)int32)(m,Z,7,c+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if ab<0{goto t
}
ad=int32(*_u16(a,uint32(c)+32))
*_i32(a,uint32(l2))=base.B2i32(ad!=2)
b=0
goto a
g:O= *_i32(a,uint32(l0)+40)
if O<=0{goto u
}
aC= *_i64(a,uint32(l2))
q=0
P= *_i32(a,uint32(l0)+12)
Q= *(*int32)(unsafe.Add(a,_consts[118]))
R=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,P,c+32)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R!=0{goto v
}
x=int64(*_i32(a,uint32(l0)+40))
y=aC+x-1
aD=base.I64_rem_s(y,x)
z=y-aD
l= *_i64(a,uint32(c)+80)
if z<=l{b=q
goto a
}
d=int64(*_i32(a,uint32(c)+88))
aE=base.I64_rem_s(l,d)
A=l+(aE^ -1)+d
n=z-1
B=n+d
if B<=A{b=q
goto a
}
o=A
w:if o<n{goto x
}
p=n
y:T= *_i32(a,uint32(l0)+12)
z:U= *(*int32)(unsafe.Add(a,_consts[119]))
f=m.T0[U].(func(*base.Module,int32,int32,int32,int64)int32)(m,T,9844351,1,p)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[98]))
W=base.B2i32(0<=f)
if 0<=f{goto A
}
if r==27{goto z
}
A:if W==0{goto B
}
if f!=1{goto C
}
C=p+d
if C<B{o=C
goto w
}
b=0
goto a
h:N= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+40)=N
b=0
goto a
f:L= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l2))=L
b=0
goto a
e:K=int32(*_u8(a,uint32(l0)+16))
*_i32(a,uint32(l2))=K
b=0
goto a
o:G= *_i32(a,uint32(l0)+12)
H= *(*int32)(unsafe.Add(a,_consts[120]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,G)
a=m.M
J=m.ExcPending
if J==0{*_i32(a,uint32(l0)+12)= -1
b=0
goto a
}
b:return 0
u:b=0
goto a
v:b=1802
goto a
x:p=o
goto y
B: *_i32(a,uint32(l0)+20)=r
b=778
goto a
C:b=778
goto a
t:b=3850
goto a
r:aw=int32(*_u16(a,uint32(l0)+18))
*_i32(a,uint32(l2))=int32(uint32(aw)>>4)&1
b=0
goto a
s:ax=u&65519
*_u16(a,uint32(l0)+18)=uint16(ax)
b=0
goto a
p:az=int32(*_u16(a,uint32(l0)+18))
*_i32(a,uint32(l2))=int32(uint32(az)>>2)&1
b=0
goto a
q:aA=w&65531
*_u16(a,uint32(l0)+18)=uint16(aA)
b=0
goto a
}
func Fn23234(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,c,b,n,I,o,d,p,J,K,L,N,O,P int32
var Q,R,S,T,g,U,V,W,q,r,X,s,Y,Z,e,aa int32
var ab,ac,ad,ae,af,t,h,u,ag,ah,ai,aj,i,j,ak,al int32
var v,am,w,an,x,y,ao,ap,aq,f,ar,z,as,A,at,k int32
var B,au,av,aw,l,C,ax,ay,az,aA,aB,aC,aD,aE,aF,D int32
var aG,aH,E,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb int32
_,_,_,_,_,_,_,_,_,_,_,_,_=O,Q,ad,av,ay,aC,aE,aG,aM,aS,aU,a6,a8
F=m.G0
G=m.G4
if F-G<65536{goto g
}
H=m.G0
c=H-16
m.G0=c
b= *_i32(a,uint32(l0)+224)
n= *(*int32)(unsafe.Add(a,_consts[121]))
if n!=0{goto h
}
i:o= *_i32(a,uint32(l0)+144)
if o!=0{goto j
}
k:g=0
*_u8(a,uint32(l0)+4)=uint8(g)
if l1==g{e=g
goto c
}
U=int32(*_u8(a,uint32(l1)+33))
if U&8!=0{e=0
goto c
}
*_i32(a,uint32(c)+12)=0
V=int32(*_u8(a,uint32(l0)+12))
if V!=0{goto b
}
W= *_i32(a,uint32(l0)+28)
if W==0{goto b
}
q= *_i32(a,uint32(l0)+64)
r= *_i32(a,uint32(q))
if r==0{goto b
}
X= *_i32(a,uint32(r)+40)
s=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,q,20,c+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if s==12{goto b
}
Z= *_i32(a,uint32(c)+12)
if s|Z!=0{e=0
goto c
}
b:e=b
c:aa= *_i32(a,uint32(l0)+232)
ab=int32(*_u8(a,uint32(l0)+11))
ac= *_i32(a,uint32(l0)+168)
ad=Fn23235(m,aa,l1,ab,ac,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+232)=0
af= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=af+1
t= *_i32(a,uint32(l0)+96)
if t!=0{goto l
}
m:ag= *_i32(a,uint32(l0)+228)
Fn23113(m,ag,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(l0)+15))
if ai!=0{goto n
}
i= *_i32(a,uint32(l0)+68)
j= *_i32(a,uint32(i))
if j==0{goto d
}
ak=int32(*_u8(a,uint32(l0)+7))
if ak==0{goto o
}
x=i
y=j
p:ao= *_i32(a,uint32(y)+24)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,x,l0+88)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f=ap
q:switch f&255-10{case 0,3:goto r
default:}
d:Fn22970(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
s:A= *(*int32)(unsafe.Add(a,_consts[122]))
if A!=0{goto t
}
u:k= *_i32(a,uint32(l0)+68)
B= *_i32(a,uint32(k))
if B!=0{goto v
}
w:l= *_i32(a,uint32(l0)+64)
C= *_i32(a,uint32(l))
if C!=0{goto x
}
y:if b==0{goto e
}
aA= *(*int32)(unsafe.Add(a,_consts[123]))
if uint32(b)<uint32(aA){goto f
}
aB= *(*int32)(unsafe.Add(a,_consts[124]))
if uint32(aB)<=uint32(b){goto f
}
aC=28167304
aD= *(*int32)(unsafe.Add(a,_consts[125]))
*_i32(a,uint32(b))=aD
*(*int32)(unsafe.Add(a,_consts[125]))=b
aE=28166852
aF= *(*int32)(unsafe.Add(a,_consts[126]))
D=1
*(*int32)(unsafe.Add(a,_consts[126]))=aF-D
aG=28167308
aH= *(*int32)(unsafe.Add(a,_consts[127]))
E=aH+D
*(*int32)(unsafe.Add(a,_consts[127]))=E
aI= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[129]))=base.B2i32(E<aI)
e:aY= *_i32(a,uint32(l0)+228)
aZ= *_i32(a,uint32(aY)+52)
a0= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[a0].(func(*base.Module,int32))(m,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *(*int32)(unsafe.Add(a,_consts[131]))
if a2!=0{goto z
}
A:ba= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[ba].(func(*base.Module,int32))(m,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
m.G0=c+16
return
g:base.Wasm_trap_unreachable()
for{}
h:m.T0[n].(func(*base.Module))(m)
a=m.M
I=m.ExcPending
if I==0{goto i
}
a:return
j:d=o
B:p= *_i32(a,uint32(d)+16)
J= *(*int32)(unsafe.Add(a,_consts[131]))
if J!=0{goto C
}
D:S= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[S].(func(*base.Module,int32))(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if p!=0{d=p
goto B
}
goto k
C:K= *(*int32)(unsafe.Add(a,_consts[133]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=R-1
goto D
l:h=t
E: *_i32(a,uint32(h)+20)=1
u= *_i32(a,uint32(h)+48)
if u!=0{h=u
goto E
}
goto m
n:Fn23174(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto s
o:al= *_i32(a,uint32(j)+20)
v=m.T0[al].(func(*base.Module,int32,int32)int32)(m,i,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if v!=0{f=v
goto q
}
w= *_i32(a,uint32(l0)+68)
an= *_i32(a,uint32(w))
x=w
y=an
goto p
r:ar=6
*_u8(a,uint32(l0)+17)=uint8(ar)
*_i32(a,uint32(l0)+44)=f
if f!=0{goto F
}
z=15574
G: *_i32(a,uint32(l0)+220)=z
goto d
F:z=15573
goto G
t:m.T0[A].(func(*base.Module))(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto u
v:au= *_i32(a,uint32(B)+4)
av=m.T0[au].(func(*base.Module,int32)int32)(m,k)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(k))=0
goto w
x:ax= *_i32(a,uint32(C)+4)
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,l)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l))=0
goto y
f:aJ= *(*int32)(unsafe.Add(a,_consts[133]))
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=28166856
aN= *(*int32)(unsafe.Add(a,_consts[136]))
*(*int32)(unsafe.Add(a,_consts[136]))=aN-aK
aO= *(*int32)(unsafe.Add(a,_consts[131]))
if aO!=0{goto H
}
I:aW= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[aW].(func(*base.Module,int32))(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto e
H:aP= *(*int32)(unsafe.Add(a,_consts[133]))
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=28166848
aT= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=aT-aQ
aU=28166884
aV= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=aV-1
goto I
z:a3= *(*int32)(unsafe.Add(a,_consts[133]))
a4=m.T0[a3].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=28166848
a7= *(*int32)(unsafe.Add(a,_consts[134]))
*(*int32)(unsafe.Add(a,_consts[134]))=a7-a4
a8=28166884
a9= *(*int32)(unsafe.Add(a,_consts[135]))
*(*int32)(unsafe.Add(a,_consts[135]))=a9-1
goto A
}
func Fn24630(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,a1,e,R,a2,a3,g,a4,l,a5,a6,a7,S,ai,h,a8 int32
var a9,ba,aj,T,bb,bc,G,bd,be,n,bf,bg,ak,b,bh,s int32
var j,U,bi,o,z,al,H,p,A,t,u,am,an,ao,B,ap int32
var V,aq,I,ar,bj,W,as,bk,bl,bm,bn,bo,bp,at,C,J int32
var au,K,bq,av,X,aw,ax,ay,az,Y,br,aA,k,aB,L,q int32
var D,v,w,aC,aD,aE,E,aF,Z,aG,N,aH,bs,aa,aI,bt int32
var bu,bv,bw,bx,by,aJ,F,O,aK,P,bz,aL,ab,aM,aN,aO int32
var aP,aQ,bA,bB,bC,bD,bE,bF,i,bG,aR,c,bH,bI,aS,bJ int32
var bK,bL,bM,bN,bO,aT,d,bP,x,bQ,aU,bR,bS,bT,bU,bV int32
var f int32
var bW,bX,bY,aV,bZ,ac,ad,b0,b1,ae,aW,aX,b2,af,aY,ag int64
var Q,ah,aZ,a0,b3,y int64
r=0
a1=m.G0
e=a1-80
m.G0=e
R= *_i32(a,uint32(l0)+8)
a2=int32(*_i8(a,uint32(l2)+144))
if a2<r{h=r
goto g
}
a3= *_i32(a,uint32(l2)+132)
if a3!=0{h=r
goto g
}
g=l1+1256
a4=m.G0
l=a4-16
m.G0=l
a5=int32(*_u8(a,uint32(g)+72))
if a5&1!=0{y=0
goto k
}
bW= *_i64(a,uint32(g)+16)
if bW==0{y=9223372036854775807
goto k
}
Fn25425(m,l)
a=m.M
bX= *_i64(a,uint32(g)+56)
bY= *_i64(a,uint32(l))
if bX==bY{goto p
}
q:S=l1+1312
aV=Fn25427(m,l,S)
a=m.M
if aV<0{goto j
}
bZ= *_i64(a,uint32(g)+48)
ac=bZ+aV
ad= *_i64(a,uint32(g)+32)
if ac<ad{goto j
}
b0= *_i64(a,uint32(l)+8)
*_i64(a,uint32(S)+8)=b0
b1= *_i64(a,uint32(l))
*_i64(a,uint32(S))=b1
ae=base.I64_div_s(ac,ad)
*_i64(a,uint32(g)+48)=ac-ae*ad
aW=9223372036854775807
aX= *_i64(a,uint32(g)+16)
b2=base.I64_div_s(aW,ae)
if b2<aX{goto r
}
af=aX*ae
s:aY= *_i64(a,uint32(g)+40)
ag=af+aY
if base.B2i32(aY<0)^base.B2i32(ag<af)!=0{goto t
}
Q=ag
u:ah= *_i64(a,uint32(g)+24)
if Q<ah{goto v
}
aZ=ah
w:if ah==0{goto x
}
a0=aZ
y: *_i64(a,uint32(g)+40)=a0
j:b3= *_i64(a,uint32(g)+40)
y=b3
k:m.G0=l+16
if y==9223372036854775807{h=10485760
goto g
}
if y<=0{h=0
goto g
}
if 2147483647<=uint64(y){goto z
}
ai=base.I32_wrap_i64(y)
A:h=ai
g:a8= *_i32(a,uint32(l2)+136)
if h==a8{f=r
goto d
}
a9= *_i32(a,uint32(R))
ba= *_i32(a,uint32(l2)+140)
aj= -1
T=Fn25435(m,a9,base.I64_extend_i32_s(ba))
a=m.M
if T==0{G=aj
goto l
}
bb=int32(*_u8(a,uint32(T)+92))
if bb&2!=0{G=aj
goto l
}
bc= *_i32(a,uint32(T)+76)
G=bc
l:bd= *_i32(a,uint32(R))
be= *_i32(a,uint32(l2)+140)
n=Fn25529(m,bd,be,h)
a=m.M
bf=m.ExcPending
if bf!=0{goto e
}
if G<h{goto B
}
if n!=0{goto C
}
*_i32(a,uint32(l2)+136)=h
x=0
if l1==x{f=x
goto d
}
bQ=int32(*_u8(a,uint32(l1)+1075))
if bQ&64==0{f=x
goto d
}
aU= *_i32(a,uint32(l1)+2064)
if aU!=0{goto D
}
m:bS= *_i32(a,uint32(l0))
bT= *_i32(a,uint32(bS)+8)
if bT<=0{f=x
goto d
}
bU= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(e)+52)=h
*_i32(a,uint32(e)+48)=bU
Fn24491(m,l1,l0,9096471,e+48)
a=m.M
bV=m.ExcPending
if bV!=0{goto e
}
f=x
d:m.G0=e+80
return f
p:a6= *_i32(a,uint32(g)+64)
a7= *_i32(a,uint32(l)+8)
if a6==a7{goto j
}
goto q
r:af=aW
goto s
t:Q=ag>>63^int64(-9223372036854775807-1)
goto u
v:aZ=Q
goto w
x:a0=Q
goto y
z:ai=10485760
goto A
e:return 0
B:if n!=0{goto E
}
s=0
j= *_i32(a,uint32(R))
U= *_i32(a,uint32(l2)+140)
bi=m.G0
o=bi-16
m.G0=o
z=h-G
*_i32(a,uint32(o)+12)=z
if z==s{i=r
goto f
}
if U==0{goto F
}
Y=Fn25435(m,j,base.I64_extend_i32_s(U))
a=m.M
if Y==0{goto G
}
br=int32(*_u8(a,uint32(Y)+92))
if br&2!=0{goto H
}
aA=Y
I:k=aA
J:if k==0{i=r
goto f
}
aB= *_i32(a,uint32(k)+64)
L=k+76
q=k- -64
D=k+72
v=o+12
w= *_i32(a,uint32(v))
if 0<w{goto K
}
aa= -524
aI= *_i32(a,uint32(L))
if base.I64_extend_i32_s(aI)+base.I64_extend_i32_s(w)<0{F=aa
goto h
}
bt= *_i32(a,uint32(q))
if bt< -2147483648-w{F=aa
goto h
}
bu= *_i32(a,uint32(D))
if w+2147483647<bu{F=aa
goto h
}
*_i32(a,uint32(L))=w+aI
bv= *_i32(a,uint32(q))
bw= *_i32(a,uint32(v))
*_i32(a,uint32(q))=bv+bw
bx= *_i32(a,uint32(D))
by= *_i32(a,uint32(v))
*_i32(a,uint32(D))=bx-by
aJ=0
*_i32(a,uint32(v))=aJ
F=aJ
h:O=F
n:if O!=0{i=O
goto f
}
aK=0
P= *_i32(a,uint32(o)+12)
if P<=aK{goto L
}
bz= *_i32(a,uint32(k)+68)
aL=0
if aL<aB{goto M
}
ab=aL
N:if uint32(ab)<uint32(P){goto O
}
aM=P
P:aN=bz-aM
aO=0
if aO<aN{goto Q
}
aP=aO
R: *_i32(a,uint32(k)+68)=aP
aQ=P
S:bA=Fn25512(m,j,U,aQ)
a=m.M
bB=m.ExcPending
if bB!=0{goto e
}
i=bA
f:m.G0=o+16
if i!=0{goto T
}
*_i32(a,uint32(l2)+136)=h
if l1==0{f=s
goto d
}
bI=int32(*_u8(a,uint32(l1)+1075))
if bI&64==0{f=s
goto d
}
aS= *_i32(a,uint32(l1)+2064)
if aS!=0{goto U
}
V:bK= *_i32(a,uint32(l0))
bL= *_i32(a,uint32(bK)+8)
if bL<=0{f=s
goto d
}
bM= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(e)+4)=z
*_i32(a,uint32(e))=bM
Fn24491(m,l1,l0,9096215,e)
a=m.M
bN=m.ExcPending
if bN!=0{goto e
}
f=s
goto d
E:bg= *_i32(a,uint32(l2)+140)
switch n+905{case 0:goto W
case 1:goto X
case 2:goto Y
case 3:goto Z
case 4:goto aa
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto ab
case 368:goto ac
case 369:goto ad
case 370:goto ae
case 371:goto af
case 372:goto ag
case 373:goto ah
case 374:goto ai
case 375:goto aj
case 376:goto ak
case 377:goto al
case 378:goto am
case 379:goto an
case 380:goto ao
case 381:goto ap
case 382:goto aq
case 383:goto ar
case 384:goto as
case 386:goto at
case 387:goto au
case 388:goto av
case 389:goto aw
case 390:goto ax
case 391:goto ay
case 392:goto az
case 393:goto aA
case 394:goto aB
case 395:goto aC
case 396:goto aD
case 397:goto aE
case 398:goto aF
case 399:goto aG
case 400:goto aH
case 401:goto aI
case 402:goto aJ
case 403:goto aK
case 404:goto aL
default:}
if n==0{ak=8546698
goto aM
}
ab:ak=8984268
aM:b=ak
a: *_i32(a,uint32(e)+44)=n
*_i32(a,uint32(e)+40)=b
*_i32(a,uint32(e)+36)=h
*_i32(a,uint32(e)+32)=bg
Fn24486(m,l1,9534843,e+32)
a=m.M
bh=m.ExcPending
if bh!=0{goto e
}
f=16
goto d
W:b=8933204
goto a
ac:b=8595096
goto a
X:b=9049275
goto a
Y:b=8849130
goto a
Z:b=9060292
goto a
aa:b=8402354
goto a
ad:b=8932834
goto a
ae:b=8799831
goto a
af:b=8647445
goto a
ag:b=9045665
goto a
ah:b=8941492
goto a
ai:b=9026714
goto a
aj:b=8846342
goto a
ak:b=8782736
goto a
al:b=8671278
goto a
am:b=9215392
goto a
an:b=8735527
goto a
ao:b=8720935
goto a
ap:b=8646998
goto a
aq:b=8646745
goto a
ar:b=9018200
goto a
as:b=8647198
goto a
at:b=8892496
goto a
au:b=8809508
goto a
av:b=8484807
goto a
aw:b=9024240
goto a
ax:b=9049827
goto a
ay:b=8892233
goto a
az:b=9018330
goto a
aA:b=8782116
goto a
aB:b=8846373
goto a
aC:b=9018546
goto a
aD:b=8954436
goto a
aE:b=9049804
goto a
aF:b=9285035
goto a
aG:b=8541680
goto a
aH:b=8647063
goto a
aI:b=8809529
goto a
aJ:b=8742246
goto a
aK:b=8994827
goto a
aL:b=8487519
goto a
L:if z<=0{i=aK
goto f
}
bE=Fn25498(m,j,k,0,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto e
}
i=bE
goto f
aN:if z<=0{i=au
goto f
}
bC=Fn25497(m,j,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto e
}
i=bC
goto f
F:al= *_i32(a,uint32(j)+1520)
H=j+1532
p=j+1520
A=j+1528
t=o+12
u= *_i32(a,uint32(t))
if 0<u{goto aO
}
W= -524
as= *_i32(a,uint32(H))
if base.I64_extend_i32_s(as)+base.I64_extend_i32_s(u)<0{C=W
goto i
}
bk= *_i32(a,uint32(p))
if bk< -2147483648-u{C=W
goto i
}
bl= *_i32(a,uint32(A))
if u+2147483647<bl{C=W
goto i
}
*_i32(a,uint32(H))=u+as
bm= *_i32(a,uint32(p))
bn= *_i32(a,uint32(t))
*_i32(a,uint32(p))=bm+bn
bo= *_i32(a,uint32(A))
bp= *_i32(a,uint32(t))
*_i32(a,uint32(A))=bo-bp
at=0
*_i32(a,uint32(t))=at
C=at
i:J=C
o:if J!=0{i=J
goto f
}
au=0
K= *_i32(a,uint32(o)+12)
if K<=au{goto aN
}
bq= *_i32(a,uint32(j)+1524)
av=0
if av<al{goto aP
}
X=av
aQ:if uint32(X)<uint32(K){goto aR
}
aw=K
aS:ax=bq-aw
ay=0
if ay<ax{goto aT
}
az=ay
aU: *_i32(a,uint32(j)+1524)=az
aQ=K
goto S
aO:am= *_i32(a,uint32(p))
an=0
if an<am{goto aV
}
ao=an
aW:B=ao-u
if 0<=B{goto aX
}
ap= *_i32(a,uint32(H))
if B+2147483647<ap{C= -524
goto i
}
*_i32(a,uint32(H))=ap-B
V= *_i32(a,uint32(A))
aq=0-B
if V<aq{goto aY
}
I=aq
aZ: *_i32(a,uint32(A))=V-I
ar= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ar&(ar>>31)+I
bj= *_i32(a,uint32(t))
*_i32(a,uint32(t))=bj-I
J=0
goto o
aV:ao=am
goto aW
aX: *_i32(a,uint32(p))=B
J=0
goto o
aY:I=V
goto aZ
aP:X=al
goto aQ
aR:aw=X
goto aS
aT:az=ax
goto aU
G:k=0
goto J
H:aA=0
goto I
K:aC= *_i32(a,uint32(q))
aD=0
if aD<aC{goto a0
}
aE=aD
a1:E=aE-w
if 0<=E{goto a2
}
aF= *_i32(a,uint32(L))
if E+2147483647<aF{F= -524
goto h
}
*_i32(a,uint32(L))=aF-E
Z= *_i32(a,uint32(D))
aG=0-E
if Z<aG{goto a3
}
N=aG
a4: *_i32(a,uint32(D))=Z-N
aH= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aH&(aH>>31)+N
bs= *_i32(a,uint32(v))
*_i32(a,uint32(v))=bs-N
O=0
goto n
a0:aE=aC
goto a1
a2: *_i32(a,uint32(q))=E
O=0
goto n
a3:N=Z
goto a4
M:ab=aB
goto N
O:aM=ab
goto P
Q:aP=aN
goto R
T:bG= *_i32(a,uint32(l2)+140)
switch i+905{case 0:goto a5
case 1:goto a6
case 2:goto a7
case 3:goto a8
case 4:goto a9
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto ba
case 368:goto bb
case 369:goto bc
case 370:goto bd
case 371:goto be
case 372:goto bf
case 373:goto bg
case 374:goto bh
case 375:goto bi
case 376:goto bj
case 377:goto bk
case 378:goto bl
case 379:goto bm
case 380:goto bn
case 381:goto bo
case 382:goto bp
case 383:goto bq
case 384:goto br
case 386:goto bs
case 387:goto bt
case 388:goto bu
case 389:goto bv
case 390:goto bw
case 391:goto bx
case 392:goto by
case 393:goto bz
case 394:goto bA
case 395:goto bB
case 396:goto bC
case 397:goto bD
case 398:goto bE
case 399:goto bF
case 400:goto bG
case 401:goto bH
case 402:goto bI
case 403:goto bJ
case 404:goto bK
default:}
if i==0{aR=8546698
goto bL
}
ba:aR=8984268
bL:c=aR
b: *_i32(a,uint32(e)+24)=i
*_i32(a,uint32(e)+20)=c
*_i32(a,uint32(e)+16)=bG
Fn24486(m,l1,9535074,e+16)
a=m.M
bH=m.ExcPending
if bH!=0{goto e
}
f=16
goto d
a5:c=8933204
goto b
bb:c=8595096
goto b
a6:c=9049275
goto b
a7:c=8849130
goto b
a8:c=9060292
goto b
a9:c=8402354
goto b
bc:c=8932834
goto b
bd:c=8799831
goto b
be:c=8647445
goto b
bf:c=9045665
goto b
bg:c=8941492
goto b
bh:c=9026714
goto b
bi:c=8846342
goto b
bj:c=8782736
goto b
bk:c=8671278
goto b
bl:c=9215392
goto b
bm:c=8735527
goto b
bn:c=8720935
goto b
bo:c=8646998
goto b
bp:c=8646745
goto b
bq:c=9018200
goto b
br:c=8647198
goto b
bs:c=8892496
goto b
bt:c=8809508
goto b
bu:c=8484807
goto b
bv:c=9024240
goto b
bw:c=9049827
goto b
bx:c=8892233
goto b
by:c=9018330
goto b
bz:c=8782116
goto b
bA:c=8846373
goto b
bB:c=9018546
goto b
bC:c=8954436
goto b
bD:c=9049804
goto b
bE:c=9285035
goto b
bF:c=8541680
goto b
bG:c=8647063
goto b
bH:c=8809529
goto b
bI:c=8742246
goto b
bJ:c=8994827
goto b
bK:c=8487519
goto b
U:bJ= *_i32(a,uint32(aS)+4)
if bJ<=0{f=s
goto d
}
goto V
C:bO= *_i32(a,uint32(l2)+140)
switch n+905{case 0:goto bM
case 1:goto bN
case 2:goto bO
case 3:goto bP
case 4:goto bQ
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto bR
case 368:goto bS
case 369:goto bT
case 370:goto bU
case 371:goto bV
case 372:goto bW
case 373:goto bX
case 374:goto bY
case 375:goto bZ
case 376:goto b0
case 377:goto b1
case 378:goto b2
case 379:goto b3
case 380:goto b4
case 381:goto b5
case 382:goto b6
case 383:goto b7
case 384:goto b8
case 386:goto b9
case 387:goto ca
case 388:goto cb
case 389:goto cc
case 390:goto cd
case 391:goto ce
case 392:goto cf
case 393:goto cg
case 394:goto ch
case 395:goto ci
case 396:goto cj
case 397:goto ck
case 398:goto cl
case 399:goto cm
case 400:goto cn
case 401:goto co
case 402:goto cp
case 403:goto cq
case 404:goto cr
default:}
if n==0{aT=8546698
goto cs
}
bR:aT=8984268
cs:d=aT
c: *_i32(a,uint32(e)+72)=n
*_i32(a,uint32(e)+68)=d
*_i32(a,uint32(e)+64)=bO
Fn24486(m,l1,9535014,e- -64)
a=m.M
bP=m.ExcPending
if bP!=0{goto e
}
f=16
goto d
bM:d=8933204
goto c
bS:d=8595096
goto c
bN:d=9049275
goto c
bO:d=8849130
goto c
bP:d=9060292
goto c
bQ:d=8402354
goto c
bT:d=8932834
goto c
bU:d=8799831
goto c
bV:d=8647445
goto c
bW:d=9045665
goto c
bX:d=8941492
goto c
bY:d=9026714
goto c
bZ:d=8846342
goto c
b0:d=8782736
goto c
b1:d=8671278
goto c
b2:d=9215392
goto c
b3:d=8735527
goto c
b4:d=8720935
goto c
b5:d=8646998
goto c
b6:d=8646745
goto c
b7:d=9018200
goto c
b8:d=8647198
goto c
b9:d=8892496
goto c
ca:d=8809508
goto c
cb:d=8484807
goto c
cc:d=9024240
goto c
cd:d=9049827
goto c
ce:d=8892233
goto c
cf:d=9018330
goto c
cg:d=8782116
goto c
ch:d=8846373
goto c
ci:d=9018546
goto c
cj:d=8954436
goto c
ck:d=9049804
goto c
cl:d=9285035
goto c
cm:d=8541680
goto c
cn:d=8647063
goto c
co:d=8809529
goto c
cp:d=8742246
goto c
cq:d=8994827
goto c
cr:d=8487519
goto c
D:bR= *_i32(a,uint32(aU)+4)
if bR<=0{f=x
goto d
}
goto m
goto m
}
func Fn25235(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,X,j,c,b,Y,t,Z,u,aa,ab,ac,v,ad,w,l int32
var ae,af,ag,x,ah,y,ai,aj,z,ak,al,A,n,am,an,B int32
var ao,C,o,ap,D,p,d,k,E,aq,ar,as,g,F,at,G int32
var H,au,I,J,K,q,L,av,e,aw,N,r,O,h,ax,ay int32
var P,az,Q,aA,R,aB,aC,aD,aE,f,aF,aG,aH,aI,aJ,aK int32
var aL,S,T,aM,i int32
var s,U,aN,aO,aP,V int64
W=m.G0
X=m.G4
if W-X<65536{goto j
}
j=m.G0
c=j+ -64
m.G0=c
b= *_i32(a,uint32(l0)+8)
Y=Fn24802(m,l1)
a=m.M
s=Fn24396(m,l1,Y)
a=m.M
t=0
*_i32(a,uint32(l2))=t
if l1==t{goto b
}
Z=int32(*_u8(a,uint32(l1)+1075))
if Z&64==0{goto b
}
u= *_i32(a,uint32(l1)+2064)
if u!=0{goto k
}
l:ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+8)
if ac<=0{goto b
}
v=int32(*_u8(a,uint32(b)+28))
if uint32(v)<=7{goto m
}
w=9335120
n:l= *_i32(a,uint32(b)+4)
ae=int32(*_u8(a,uint32(l)+22))
af= *_i32(a,uint32(l)+4)
ag=int32(*_u16(a,uint32(l)+20))
*_i32(a,uint32(c)+60)=ag
*_i32(a,uint32(c)+56)=af
*_i32(a,uint32(c)+48)=w
if ae&1!=0{goto o
}
x=8455570
p: *_i32(a,uint32(c)+52)=x
Fn24491(m,l1,l0,8444145,j+-16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:y= *_i32(a,uint32(b)+4)
ai=int32(*_u8(a,uint32(y)+22))
if ai&1!=0{goto q
}
z=int32(*_u8(a,uint32(b)+28))
if z&3==0{goto r
}
s:ak= *_i32(a,uint32(y)+4)
al=m.G0
A=16
n=al-A
m.G0=n
am=Fn25401(m,1,ak,n+12)
a=m.M
m.G0=n+A
if 0<am{goto t
}
C=int32(*_u8(a,uint32(b)+28))
o= *_i32(a,uint32(b)+4)
ap=int32(*_u8(a,uint32(o)+22))
if ap&4==0{p=C
d=o
goto f
}
D=C|2
*_u8(a,uint32(b)+28)=uint8(D)
p=D
d=o
f:k=0
E=p&255
aq=int32(*_u8(a,uint32(b)+29))
ar=int32(*_u8(a,uint32(b)+30))
as=m.G0
g=as-16
m.G0=g
*_i32(a,uint32(l2))=k
F=b+24
*_i32(a,uint32(F))=k
if s<0{goto u
}
if E&3==0{goto g
}
at=int32(*_u8(a,uint32(d)+22))
if at&1==0{goto g
}
G=0
*_i32(a,uint32(l2))=G
H= *_i32(a,uint32(d)+4)
au=int32(*_u8(a,uint32(d)+22))
I=1
J=int32(uint32(au&2)>>(uint(I)%32))
K=g+12
*_i32(a,uint32(K))=G
q=Fn37997(m,H)
a=m.M
L=q+I
if 108<uint32(L){h=100
goto h
}
av= *(*int32)(unsafe.Add(a,_consts[137]))
e=m.T0[av].(func(*base.Module,int32,int32)int32)(m,1,144)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if e==0{h=27
goto h
}
N=3
*_u16(a,uint32(e)+32)=uint16(N)
*_i64(a,uint32(e)+4)=25769803779
*_i32(a,uint32(e)+24)=e+32
*_i32(a,uint32(e)+16)=q+N
if J!=0{goto v
}
r=L
w:if r!=0{goto x
}
y: *_i32(a,uint32(K))=e
h=0
h:if h!=0{goto z
}
P=Fn25245(m,l1,0,g+12,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l2))=P
if P!=0{goto A
}
Q=27
B:f=Q
c:m.G0=g+16
if f==0{i=k
goto d
}
if f==28{goto C
}
if f==81{i=k
goto d
}
aF=int32(*_u8(a,uint32(b)+28))
if aF&3!=0{goto D
}
E:i=f
d:m.G0=c- -64
return i
j:base.Wasm_trap_unreachable()
for{}
k:aa= *_i32(a,uint32(u)+4)
if aa<=0{goto b
}
goto l
m:ad= *_i32(a,uint32(v<<2)+uint32(_consts[138]))
w=ad
goto n
o:x=8511380
goto p
a:return 0
C:aK= *_i32(a,uint32(b)+4)
aL= *_i32(a,uint32(aK)+4)
S=l1+1096
Fn25425(m,S)
a=m.M
switch int32(1){case 0:T=1360
goto i
case 1:goto F
default:V=0
}
G: *_i64(a,uint32(c)+40)=V
*_i32(a,uint32(c)+32)=aL
Fn24486(m,l1,8570415,j+-32)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
i=28
goto d
r: *_i32(a,uint32(c))=z
Fn24486(m,l1,8433007,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
i=2
goto d
q:aj=1
*_u8(a,uint32(b)+28)=uint8(aj)
goto s
t:an=int32(*_u8(a,uint32(b)+28))
B=an|1
*_u8(a,uint32(b)+28)=uint8(B)
ao= *_i32(a,uint32(b)+4)
p=B
d=ao
goto f
u:f=28
goto c
g:if s==0{goto H
}
U=s
I:if l1==0{goto e
}
aA=int32(*_u8(a,uint32(l1)+1075))
if aA&64==0{goto e
}
R= *_i32(a,uint32(l1)+2064)
if R!=0{goto J
}
K:Fn24489(m,l1,9029749,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e:aD=Fn25268(m,l1,E,d,aq,int32(uint32(ar&4)>>2),U,1,F,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
f=aD
goto c
v:r=q
goto w
x:if J!=0{goto L
}
O=34
M:base.MemoryCopy(m,e+O,H,r)
goto y
L:O=35
goto M
z:if h!=100{f=h
goto c
}
ax= *_i32(a,uint32(d)+4)
*_i32(a,uint32(g))=ax
Fn24486(m,l1,9571128,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f=6
goto c
A:Q=0
goto B
H:U=300000
goto I
J:aB= *_i32(a,uint32(R)+4)
if aB<=0{goto e
}
goto K
D:aG= *_i32(a,uint32(b)+4)
aH= *_i32(a,uint32(aG)+4)
*_i32(a,uint32(c)+16)=aH
Fn24486(m,l1,8626391,j+-48)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto E
i:aN=Fn25427(m,S,l1+1112)
a=m.M
aO= *_i64(a,uint32(l1+T))
aP=base.I64_div_s(aN-aO,int64(1000))
V=aP
goto G
F:T=1368
goto i
}
func Fn29235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var af,aS,d,aT,ag,c,b,w,e,f,aU,aV,aW,ah,aX,g int32
var aY,aZ,a0,a1,ai,a2,aj,n,ak,h,al,x,am,an,i,y int32
var a3,a4,ao,a5,ap,aq,z,A,B,C,D,a6,E,F,G,a7 int32
var H,I,J,a8,ar,a9,j,as,at,o,K,au,av,p,L,ba int32
var aw,bb,k,ax,ay,q,N,az,aA,r,O,bc,P,Q,R,bd int32
var S,T,U,be,aB,aC,bf,aD,V,s,bg,aE,bh,l,aF,aG int32
var t,W,aH,aI,u,X,v,Y,Z,aa,ab,bi int32
var aJ,bj,aK,ac,aL,bk,bl,aM,bm,aN,ad,aO,bn,bo,aP,bp int64
var aQ,ae,aR,bq,br,bs,bt int64
af=0
aS=m.G0
d=aS-288
m.G0=d
aT=int32(*_u8(a,uint32(l3)))
ag=aT<<2
c= *_i32(a,uint32(ag)+uint32(_consts[139]))
b= *_i32(a,uint32(ag)+uint32(_consts[140]))
if c==b{w=af
goto d
}
if b<c{w=base.B2i32(c==b<<1)
goto d
}
w=base.B2i32(b==c<<1)
d:e= *_i32(a,uint32(l3)+12)
f=0
i:aU= *_i32(a,uint32(l3)+44)
if base.B2i32(uint32(f)<12)&base.B2i32(f<aU)!=0{goto j
}
g=0
k:aY= *_i32(a,uint32(l3)+48)
if aY<=g{goto e
}
if 12<=uint32(g){goto e
}
aZ=int32(*_u8(a,uint32(e)+1))
a0=int32(*_u8(a,uint32(e)))
a1=int32(*_u8(a,uint32(g+(l3+30))))
ai=1
a2=aZ+(a0+(a1+l5))+ai
*_u8(a,uint32(g+(d+264)))=uint8(a2)
g=g+ai
goto k
l:aj=0
if aj<c{goto m
}
n=aj
n:ak=0
if ak<b{goto o
}
h=ak
p:al=0
x=1
am=l2<<(uint(x)%32)
an=2
i=l1+b<<(uint(an)%32)
y=c<<(uint(an)%32)
a3=int32(*_i8(a,uint32(l3)+17))
a4=int32(*_i8(a,uint32(l3)+16))
ao=int32(*_u8(a,uint32(l3)+42))
if uint32(ao)<=11{goto q
}
ap=al
r:aq=int32(*_u8(a,uint32(l3)+43))
z=l0
A=l4
B=y+l4-4
C=l0+l2*(b-x)<<(uint(x)%32)
D=af
s:if n!=D{goto t
}
if uint32(aq)<=11{goto u
}
aD=0
v:V=l1
s=0
w:if h!=s{goto x
}
m.G0=d+288
return
j:aV=int32(*_u8(a,uint32(e)))
aW=int32(*_u8(a,uint32(f+(l3+18))))
ah=1
aX=aV+(aW+l5)+ah
*_u8(a,uint32(f+(d+276)))=uint8(aX)
f=f+ah
goto i
e:goto l
m:n=c
goto n
o:h=b
goto p
q:a5= *_i32(a,uint32(ao<<2)+uint32(_consts[141]))
ap=a5
goto r
t:a6= *_i32(a,uint32(l3)+4)
if a6==0{goto y
}
H=h
I=l1
J=C
z:if H!=0{a8=int32(*_i16(a,uint32(J)))
*_i32(a,uint32(I))=a8
H=H-1
I=I+4
J=J+(al-am)
goto z
}
A:ar=0
a9=int32(*_i8(a,uint32(e)))
j=ar-a9
if j==ar{goto a
}
if j<=0{goto B
}
au=0
if au<b{goto C
}
av=au
D:p=l1
L=av
E:if L==0{goto a
}
bk=int64(*_i32(a,uint32(p)))
bl=(int64(1)<<(uint(base.I64_extend_i32_u(j-1))%64)+bk)>>(uint(base.I64_extend_i32_u(j))%64)
*_u32(a,uint32(p))=uint32(bl)
p=p+4
L=L-1
goto E
y:E=h
F=l1
G=z
F:if E==0{goto A
}
a7=int32(*_i16(a,uint32(G)))
*_i32(a,uint32(F))=a7
E=E-1
F=F+4
G=G+am
goto F
G:m.T0[ap].(func(*base.Module,int32,int32,int32,int32))(m,l1,i,a4,d+276)
a=m.M
ba=m.ExcPending
if ba!=0{goto f
}
aw=0
bb=int32(*_i8(a,uint32(e)+1))
k=aw-bb
if k==aw{goto b
}
if k<=0{goto H
}
az=0
if az<b{goto I
}
aA=az
J:r=i
O=aA
K:if O==0{goto b
}
bn=int64(*_i32(a,uint32(r)))
bo=(int64(1)<<(uint(base.I64_extend_i32_u(k-1))%64)+bn)>>(uint(base.I64_extend_i32_u(k))%64)
*_u32(a,uint32(r))=uint32(bo)
r=r+4
O=O-1
goto K
a:goto G
B:as=0
if as<b{goto L
}
at=as
M:o=l1
K=at
N:if K==0{goto a
}
aJ= -2147483648
bj=int64(*_i32(a,uint32(o)))
aK=bj<<(uint(base.I64_extend_i32_u(0-j))%64)
if aK<=aJ{goto O
}
ac=aK
P:if 2147483647<=ac{goto Q
}
aL=ac
R: *_u32(a,uint32(o))=uint32(aL)
o=o+4
K=K-1
goto N
L:at=b
goto M
O:ac=aJ
goto P
Q:aL=2147483647
goto R
C:av=b
goto D
f:return
S:bc= *_i32(a,uint32(l3)+8)
if bc==0{goto T
}
S=h
T=B
U=i
U:if S==0{goto g
}
be= *_i32(a,uint32(U))
*_i32(a,uint32(T))=be
S=S-1
T=T+y
U=U+4
goto U
b:goto S
H:ax=0
if ax<b{goto V
}
ay=ax
W:q=i
N=ay
X:if N==0{goto b
}
aM= -2147483648
bm=int64(*_i32(a,uint32(q)))
aN=bm<<(uint(base.I64_extend_i32_u(0-k))%64)
if aN<=aM{goto Y
}
ad=aN
Z:if 2147483647<=ad{goto aa
}
aO=ad
ab: *_u32(a,uint32(q))=uint32(aO)
q=q+4
N=N-1
goto X
V:ay=b
goto W
Y:ad=aM
goto Z
aa:aO=2147483647
goto ab
I:aA=b
goto J
g:aB=4
aC=2
z=z+aC
A=A+aB
B=B-aB
C=C+aC
D=D+1
goto s
T:P=h
Q=A
R=i
ac:if P==0{goto g
}
bd= *_i32(a,uint32(R))
*_i32(a,uint32(Q))=bd
P=P-1
Q=Q+y
R=R+4
goto ac
u:bf= *_i32(a,uint32(aq<<2)+uint32(_consts[141]))
aD=bf
goto v
x:m.T0[aD].(func(*base.Module,int32,int32,int32,int32))(m,l4+c*s<<2,d,a3,d+264)
a=m.M
bg=m.ExcPending
if bg!=0{goto f
}
aE=0
bh=int32(*_i8(a,uint32(e)+2))
l=aE-bh
if l==aE{goto c
}
if l<=0{goto ad
}
aH=0
if aH<c{goto ae
}
aI=aH
af:u=d
X=aI
ag:if X==0{goto c
}
bq=int64(*_i32(a,uint32(u)))
br=(int64(1)<<(uint(base.I64_extend_i32_u(l-1))%64)+bq)>>(uint(base.I64_extend_i32_u(l))%64)
*_u32(a,uint32(u))=uint32(br)
u=u+4
X=X-1
goto ag
ah:if w==0{goto h
}
v=d
Y=n
ai:if Y==0{goto h
}
bs=int64(*_i32(a,uint32(v)))
bt=int64(uint64(bs*5793+2048)>>12)
*_u32(a,uint32(v))=uint32(bt)
v=v+4
Y=Y-1
goto ai
c:goto ah
ad:aF=0
if aF<c{goto aj
}
aG=aF
ak:t=d
W=aG
al:if W==0{goto c
}
aP= -2147483648
bp=int64(*_i32(a,uint32(t)))
aQ=bp<<(uint(base.I64_extend_i32_u(0-l))%64)
if aQ<=aP{goto am
}
ae=aQ
an:if 2147483647<=ae{goto ao
}
aR=ae
ap: *_u32(a,uint32(t))=uint32(aR)
t=t+4
W=W-1
goto al
aj:aG=c
goto ak
am:ae=aP
goto an
ao:aR=2147483647
goto ap
ae:aI=c
goto af
h:Z=n
aa=d
ab=V
aq:if Z==0{V=V+4
s=s+1
goto w
}
bi= *_i32(a,uint32(aa))
*_i32(a,uint32(ab))=bi
Z=Z-1
aa=aa+4
ab=ab+b<<2
goto aq
}
func Fn29761(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int64,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32,l19 int32){a:=m.M
var W,X,b,Y,q,i,Z,aa,ab,ac,f,bs,bt,ad,bu,bv int32
var I,ae,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,J,K int32
var L,af,bI,bJ,ag,ah,r,bK,bL,bM,ai,bN,c,bO,bP,aj int32
var ak,al,s,bQ,am,t,g,u,an,ao,ap,aq,ar,bR,bS,as int32
var at,j,v,au,av,aw,ax,ay,az,N,w,aA,bT,bU,x,aB int32
var O,bV,aC,l,aD,P,bW,aE,y,aF,bX,aG,aH,z,n,d int32
var bY,Q,bZ,aI,h,aJ,aK,b0,aL,aM,aN,aO,aP,aQ,b1,b2 int32
var aR,aS,k,A,aT,aU,aV,aW,aX,aY,R,B,aZ,b3,b4,C int32
var a0,S,b5,a1,o,a2,T,b6,a3,D,a4,b7,a5,a6,E,p int32
var e,b8,a7,F,a8,a9,U,ba,bb,b9 int32
var bc,bd,be,bf,bg,V,bh,bi,bj,bk,bl,bm,bn,G,H,bo int64
var bp,bq,br,ca int64
_=bQ
W=0
X=1
b=int32(*_i16(a,uint32(l12+l2<<(uint(X)%32))))
Y=l15+b<<2
q= *_i32(a,uint32(Y))
i=l3-X
if i==l2{goto j
}
ac=b>>(uint(l6)%32)
f=l17+ac<<2+b
bs=int32(*_u8(a,uint32(f)+1))
bt=int32(*_u8(a,uint32(bs)+uint32(_consts[142])))
ad=int32(int64(f)+int64(int32(1)<<(uint(l6)%32)))
bu=int32(*_u8(a,uint32(ad+4)))
bv=int32(*_u8(a,uint32(bu)+uint32(_consts[142])))
I=bt+bv
switch l5{case 0:goto k
default:case 2:goto l
}
bE=int32(*_u8(a,uint32(int32(int64(f)+int64(int32(3)<<(uint(l6)%32)))+12)))
bF=int32(*_u8(a,uint32(bE)+uint32(_consts[142])))
bG=int32(*_u8(a,uint32(int32(int64(f)+int64(int32(2)<<(uint(l6)%32)))+8)))
bH=int32(*_u8(a,uint32(bG)+uint32(_consts[142])))
J=bF+(I+bH)
K=int32(int64(f)+int64(int32(4)<<(uint(l6)%32)))+16
f:L=0
if l5|b==L{c=L
goto c
}
af=4
bI=int32(*_u8(a,uint32(K)))
bJ=int32(*_u8(a,uint32(bI)+uint32(_consts[142])))
ag=1
ah=int32(uint32(J+bJ+ag)>>(uint(ag)%32))
if uint32(af)<=uint32(ah){goto m
}
r=ah
n:switch l5{case 0:goto o
case 1:goto p
case 2:goto q
default:c=L
}
c:if q==0{goto r
}
aj=b<<2
ak=l16+aj
al= *_i32(a,uint32(ak))
s= *_i32(a,uint32(aj+l14))
bQ=base.B2i32(l2==i)
am=31
t=q>>(uint(am)%32)
g=q^t-t
u=int32(uint32(q)>>(uint(am)%32))
if l2==i{goto s
}
ap=3
if uint32(ap)<=uint32(g){goto t
}
aq=g
u:ar=l13+c<<5+aq<<2+152
v:bR= *_i32(a,uint32(ar))
if b!=0{goto w
}
bS= *_i32(a,uint32(l13+l10<<3+u<<2+1568))
as=bS
x:at=as+bR
if 3<=uint32(g){goto y
}
Q=at
z:if g==1{goto A
}
aI=127
h=g-1
if uint32(aI)<=uint32(h){goto B
}
aJ=h
C:aK=int32(*_i16(a,uint32(l11+base.B2i32(b!=0)<<1)))
if l18!=0{goto D
}
aL=aK
E:if l2==i{goto F
}
aO=3
if uint32(aO)<=uint32(h){goto G
}
aP=h
H:aQ=l13+c<<5+aP<<2+152
I:b1= *_i32(a,uint32(aQ))
if b!=0{goto J
}
b2= *_i32(a,uint32(l13+l10<<3+u<<2+1568))
aR=b2
K:aS=aR+b1
if 3<=uint32(h){goto L
}
a7=aS
M:F=aL*h>>(uint(l9)%32)^t+u
a8=h^t+u
a9=aJ
U=a7
N:if l19==0{goto O
}
V=int64(*_u8(a,uint32(b+l19)))
bh=V*base.I64_extend_i32_s((s-al)<<(uint(l9)%32))
bi=512
bj=10
bk=V*base.I64_extend_i32_s(s<<(uint(l9)%32))
bl=int64(uint64(bk*bk+bi)>>(uint(bj)%64))
bm=int64(uint64(bh*bh+bi)>>(uint(bj)%64))-bl
if g==1{G=bm
H=0
goto g
}
bn=V*base.I64_extend_i32_s((s-F)<<(uint(l9)%32))
G=bm
H=int64(uint64(bn*bn+512)>>10)-bl
g:bo=7
bp=256
bq=9
if H<<(uint(bo)%64)+(l8*base.I64_extend_i32_s(U)+bp)>>(uint(bq)%64)<G<<(uint(bo)%64)+(l8*base.I64_extend_i32_s(Q)+bp)>>(uint(bq)%64){goto P
}
br=G
bb=Q
Q:b9= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bb+b9
ca= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=ca+br
return
j:if l2==0{goto R
}
Z=l7<<(uint(l6)%32)
if l2<=Z>>3{goto S
}
aa=2
if Z>>(uint(aa)%32)<l2{goto T
}
ab=aa
U:c=ab
goto c
R:c=0
goto c
S:c=1
goto c
T:ab=3
goto U
l:bA=int32(*_u8(a,uint32(f)+3))
bB=int32(*_u8(a,uint32(bA)+uint32(_consts[142])))
bC=int32(*_u8(a,uint32(f)+2))
bD=int32(*_u8(a,uint32(bC)+uint32(_consts[142])))
J=bB+(I+bD)
K=f+4
goto f
k:ae=2
bw=int32(*_u8(a,uint32(int32(int64(f)+int64(ae<<(uint(l6)%32)))+8)))
bx=int32(*_u8(a,uint32(bw)+uint32(_consts[142])))
by=int32(*_u8(a,uint32(ad+5)))
bz=int32(*_u8(a,uint32(by)+uint32(_consts[142])))
J=bx+(I+bz)
K=f+ae
goto f
m:r=af
goto n
q:ai= -1
bN= *_i32(a,uint32(b&int32(int64(ai<<(uint(l6)%32))^int64(ai))<<2)+uint32(_consts[144]))
c=bN+r
goto c
p:bM= *_i32(a,uint32(ac<<2)+uint32(_consts[144]))
c=bM+r
goto c
o:bK= *_i32(a,uint32(l4<<2)+uint32(_consts[143]))
bL=int32(*_i8(a,uint32(bK+b)))
c=r+bL
goto c
r:bO= *_i32(a,uint32(l0))
bP= *_i32(a,uint32(l13+c<<5+152))
*_i32(a,uint32(l0))=bO+bP
return
s:an=3
if uint32(an)<=uint32(g){goto V
}
ao=g
W:ar=l13+c*12+ao<<2+100
goto v
V:ao=an
goto W
t:aq=ap
goto u
w:as=512
goto x
y:j=b>>(uint(l6)%32)
v=j<<(uint(l6)%32)
if l2==i{goto X
}
ay=b-v
az=1
N=int32(int64(az<<(uint(l6)%32))+int64(int32(4)))
w=ay+(l17+N*j)
aA=w+N
bT=int32(*_u8(a,uint32(aA)))
bU=int32(*_u8(a,uint32(w+az)))
x=bT+bU
switch l5{case 0:goto Y
case 1:goto Z
case 2:goto aa
default:n=x
}
d:d=n+14
a:bY=Fn29767(m,g,l13+d*104+1592)
a=m.M
Q=bY+at
goto z
X:if b==0{goto ab
}
au=7
if l5!=0{goto h
}
if 1<b-v{goto h
}
if j<2{d=au
goto a
}
h:if base.B2i32(j==0)&base.B2i32(l5==1)!=0{d=au
goto a
}
av=14
if b==v{goto ac
}
aw=av
ad:if l5!=2{goto ae
}
ax=aw
af:d=ax
goto a
ab:d=0
goto a
ac:aw=7
goto ad
ae:ax=av
goto af
aa:aF=6
bX=int32(*_u8(a,uint32(w+2)))
aG=1
aH=int32(uint32(x+bX+aG)>>(uint(aG)%32))
if uint32(aF)<=uint32(aH){goto ag
}
z=aH
ah:if b==0{d=z
goto a
}
if b!=v{n=z
goto d
}
d=z+7
goto a
Z:aD=6
P=1
bW=int32(*_u8(a,uint32(w+N<<(uint(P)%32))))
aE=int32(uint32(x+bW+P)>>(uint(P)%32))
if uint32(aD)<=uint32(aE){goto ai
}
y=aE
aj:if b==0{d=y
goto a
}
if j!=0{n=y
goto d
}
d=y+7
goto a
Y:aB=6
O=1
bV=int32(*_u8(a,uint32(aA+O)))
aC=int32(uint32(x+bV+O)>>(uint(O)%32))
if uint32(aB)<=uint32(aC){goto ak
}
l=aC
al:if b==0{d=l
goto a
}
if 1<j{n=l
goto d
}
if 1<ay{n=l
goto d
}
d=l+7
goto a
ak:l=aB
goto al
ai:y=aD
goto aj
ag:z=aF
goto ah
A:bZ= *_i32(a,uint32(l13+c<<5+152))
F=0
a8=W
a9=W
U=bZ
goto N
B:aJ=aI
goto C
D:b0=int32(*_u8(a,uint32(b+l18)))
aL=(b0*aK+16)>>5
goto E
F:aM=3
if uint32(aM)<=uint32(h){goto am
}
aN=h
an:aQ=l13+c*12+aN<<2+100
goto I
am:aN=aM
goto an
G:aP=aO
goto H
J:aR=512
goto K
L:k=b>>(uint(l6)%32)
A=k<<(uint(l6)%32)
if l2==i{goto ao
}
aX=b-A
aY=1
R=int32(int64(aY<<(uint(l6)%32))+int64(int32(4)))
B=aX+(l17+R*k)
aZ=B+R
b3=int32(*_u8(a,uint32(aZ)))
b4=int32(*_u8(a,uint32(B+aY)))
C=b3+b4
switch l5{case 0:goto ap
case 1:goto aq
case 2:goto ar
default:p=C
}
e:e=p+14
b:b8=Fn29767(m,h,l13+e*104+1592)
a=m.M
a7=b8+aS
goto M
ao:if b==0{goto as
}
aT=7
if l5!=0{goto i
}
if 1<b-A{goto i
}
if k<2{e=aT
goto b
}
i:if base.B2i32(k==0)&base.B2i32(l5==1)!=0{e=aT
goto b
}
aU=14
if b==A{goto at
}
aV=aU
au:if l5!=2{goto av
}
aW=aV
aw:e=aW
goto b
as:e=0
goto b
at:aV=7
goto au
av:aW=aU
goto aw
ar:a4=6
b7=int32(*_u8(a,uint32(B+2)))
a5=1
a6=int32(uint32(C+b7+a5)>>(uint(a5)%32))
if uint32(a4)<=uint32(a6){goto ax
}
E=a6
ay:if b==0{e=E
goto b
}
if b!=A{p=E
goto e
}
e=E+7
goto b
aq:a2=6
T=1
b6=int32(*_u8(a,uint32(B+R<<(uint(T)%32))))
a3=int32(uint32(C+b6+T)>>(uint(T)%32))
if uint32(a2)<=uint32(a3){goto az
}
D=a3
aA:if b==0{e=D
goto b
}
if k!=0{p=D
goto e
}
e=D+7
goto b
ap:a0=6
S=1
b5=int32(*_u8(a,uint32(aZ+S)))
a1=int32(uint32(C+b5+S)>>(uint(S)%32))
if uint32(a0)<=uint32(a1){goto aB
}
o=a1
aC:if b==0{e=o
goto b
}
if 1<k{p=o
goto e
}
if 1<aX{p=o
goto e
}
e=o+7
goto b
aB:o=a0
goto aC
az:D=a2
goto aA
ax:E=a4
goto ay
O:bc=base.I64_extend_i32_s(F)
bd=base.I64_extend_i32_s(s)<<1
ba=1
be=base.I64_extend_i32_u(l9<<(uint(ba)%32))
if g!=ba{goto aD
}
bf=0
aE:bg=base.I64_extend_i32_s(al)
G=(bg-bd)*bg<<(uint(be)%64)
H=bf
goto g
aD:bf=(bc-bd)*bc<<(uint(be)%64)
goto aE
P: *_i32(a,uint32(Y))=a8
*_i32(a,uint32(ak))=F
*_u8(a,uint32(l17+b>>(uint(l6)%32)<<2+b))=uint8(a9)
br=H
bb=U
goto Q
}
func Fn30520(m*base.Module,l0 int32){a:=m.M
var k,ab,ac,ad,j,ae,af,ag,ah,p,ai,aj,ak,q,al,r int32
var l,am,b,c,e,n,s,t,d,an,ao,ap,aq,ar,as,at int32
var au,av,aw,f,g,u,h,i,ax,ay,v,w,x,az,y,aA int32
var z,A,B,aB,aC,C,D,E,aD,aE,F,G,H,aF,aG,I int32
var J,K,aH,aI,L,N,O,aJ,aK,P,Q,R,aL,aM,S,T int32
var U,aN,aO,V,W,X,o,Y,Z,aa,aP int32
k=0
ab=m.G0
ac=m.G4
if ab-ac<65536{goto b
}
ad=m.G0
m.G0=ad-32
j= *_i32(a,uint32(l0)+428)
ae= *_i32(a,uint32(j)+36)
if ae!=0{goto c
}
d: *_i32(a,uint32(l0)+156)=0
aP=m.G0
m.G0=aP+32
return
b:base.Wasm_trap_unreachable()
for{}
c:af= *_i32(a,uint32(l0)+80)
if af==0{goto a
}
ag= *_i32(a,uint32(l0)+220)
if ag==0{goto a
}
ah= *_i32(a,uint32(l0)+160)
if ah==0{goto a
}
p= *_i32(a,uint32(j)+136)
if p==0{goto e
}
r=p
f:l= *_i32(a,uint32(l0)+36)
if l<=0{goto a
}
am= *_i32(a,uint32(l0)+216)
b=r
c=k
e=l
n=am+76
s=k
t=k
g:d= *_i32(a,uint32(n))
if d==0{goto a
}
an=int32(*_u16(a,uint32(d)))
if an==0{goto a
}
ao=int32(*_u16(a,uint32(d)+2))
if ao==0{goto a
}
ap=int32(*_u16(a,uint32(d)+16))
if ap==0{goto a
}
aq=int32(*_u16(a,uint32(d)+32))
if aq==0{goto a
}
ar=int32(*_u16(a,uint32(d)+18))
if ar==0{goto a
}
as=int32(*_u16(a,uint32(d)+4))
if as==0{goto a
}
at=int32(*_u16(a,uint32(d)+6))
if at==0{goto a
}
au=int32(*_u16(a,uint32(d)+20))
if au==0{goto a
}
av=int32(*_u16(a,uint32(d)+34))
if av==0{goto a
}
aw=int32(*_u16(a,uint32(d)+48))
if aw==0{goto a
}
f= *_i32(a,uint32(l0)+160)
g=f+c
u= *_i32(a,uint32(g))
if u<0{goto a
}
*_i32(a,uint32(b))=u
h= -1
i=b+l*40
ax= *_i32(a,uint32(l0)+144)
if 2<=ax{goto h
}
v=h
i: *_i32(a,uint32(i+4))=v
w=4
x= *_i32(a,uint32(g+w))
*_i32(a,uint32(b+w))=x
az= *_i32(a,uint32(l0)+144)
if 2<=az{goto j
}
z=h
k: *_i32(a,uint32(i+8))=z
A=8
B= *_i32(a,uint32(g+A))
*_i32(a,uint32(b+A))=B
aB= *_i32(a,uint32(l0)+144)
if 2<=aB{goto l
}
C=h
m: *_i32(a,uint32(i+12))=C
D=12
E= *_i32(a,uint32(g+D))
*_i32(a,uint32(b+D))=E
aD= *_i32(a,uint32(l0)+144)
if 2<=aD{goto n
}
F=h
o: *_i32(a,uint32(i+16))=F
G=16
H= *_i32(a,uint32(g+G))
*_i32(a,uint32(b+G))=H
aF= *_i32(a,uint32(l0)+144)
if 2<=aF{goto p
}
I=h
q: *_i32(a,uint32(i+20))=I
J=20
K= *_i32(a,uint32(g+J))
*_i32(a,uint32(b+J))=K
aH= *_i32(a,uint32(l0)+144)
if 2<=aH{goto r
}
L=h
s: *_i32(a,uint32(i+24))=L
N=24
O= *_i32(a,uint32(g+N))
*_i32(a,uint32(b+N))=O
aJ= *_i32(a,uint32(l0)+144)
if 2<=aJ{goto t
}
P=h
u: *_i32(a,uint32(i+28))=P
Q=28
R= *_i32(a,uint32(g+Q))
*_i32(a,uint32(b+Q))=R
aL= *_i32(a,uint32(l0)+144)
if 2<=aL{goto v
}
S=h
w: *_i32(a,uint32(i+32))=S
T=32
U= *_i32(a,uint32(g+T))
*_i32(a,uint32(b+T))=U
aN= *_i32(a,uint32(l0)+144)
if 2<=aN{goto x
}
V=h
y: *_i32(a,uint32(i+36))=V
W=36
X= *_i32(a,uint32(g+W))
*_i32(a,uint32(b+W))=X
if X|U|(R|(O|(K|(H|(E|(x|B))))))!=0{goto z
}
o=s
A:Y=t+1
Z= *_i32(a,uint32(l0)+36)
if Y<Z{b=b+40
c=c+256
e=Z
n=n+84
s=o
t=Y
goto g
}
if o!=0{aa=19464
goto B
}
a:aa=19460
B: *_i32(a,uint32(j)+12)=aa
goto d
e:ai= *_i32(a,uint32(l0)+36)
aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(aj))
q=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,ai*80)
a=m.M
al=m.ExcPending
if al==0{*_i32(a,uint32(j)+136)=q
r=q
goto f
}
return
h:ay= *_i32(a,uint32(f+e<<8+c+4))
v=ay
goto i
j:y=8
aA= *_i32(a,uint32(f+e<<(uint(y)%32)+c+y))
z=aA
goto k
l:aC= *_i32(a,uint32(f+e<<8+c+12))
C=aC
goto m
n:aE= *_i32(a,uint32(f+e<<8+c+16))
F=aE
goto o
p:aG= *_i32(a,uint32(f+e<<8+c+20))
I=aG
goto q
r:aI= *_i32(a,uint32(f+e<<8+c+24))
L=aI
goto s
t:aK= *_i32(a,uint32(f+e<<8+c+28))
P=aK
goto u
v:aM= *_i32(a,uint32(f+e<<8+c+32))
S=aM
goto w
x:aO= *_i32(a,uint32(f+e<<8+c+36))
V=aO
goto y
z:o=1
goto A
}
func Fn30579(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,at,au,av,b,aw,c,K,ax,ay,x,az,aA,aB,aC,aD int32
var aE,L,y,N,aF,z,aG,l,aH,aI,A,O,P,Q,R,aJ int32
var S,n,B,o,T,aK,aL,U,C,aM,aN,V,W,aO,aP,X int32
var D,p,q,E,Y,F,Z,aa,ab,ac,aQ,aR,aS,d,r,g int32
var ad,aT,aU,aV,aW,aX,ae,h,af,ag,G,s,ah,ai,i,t int32
var e,aj,ak,aY,aZ,u,j,v,k,w,al,a0,am,a1,a2,a3 int32
var a4,H,an,ao,ap,aq,I,a5,a6,ar,as,a7,f int32
var a8,a9,ba,bb int64
J=0
at=m.G0
au=m.G4
if at-au<65536{goto g
}
av=m.G0
b=av-48
m.G0=b
aw= *_i32(a,uint32(l0)+412)
c= *_i32(a,uint32(l0)+444)
K= *_i32(a,uint32(l0)+276)
if K==0{goto h
}
ax= *_i32(a,uint32(c)+48)
if ax!=0{l=K
goto c
}
ay= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=0
x= *_i32(a,uint32(l0)+440)
az= *_i32(a,uint32(x)+24)
aA=base.I32_div_s(ay,int32(8))
*_i32(a,uint32(x)+24)=az+aA
aB= *_i32(a,uint32(x)+8)
aC=m.T0[aB].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{f=J
goto b
}
aE= *_i32(a,uint32(l0)+328)
if 0<aE{goto i
}
j: *_i32(a,uint32(c)+28)=0
z= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(c)+48)=z
aG= *_i32(a,uint32(l0)+416)
if aG!=0{l=z
goto c
}
*_i32(a,uint32(c)+16)=0
l=z
c:aH= *_i32(a,uint32(c)+16)
if aH==0{goto k
}
ar=l
l:as=1
if ar==0{f=as
goto b
}
a7= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=a7-1
f=as
b:m.G0=b+48
return f
g:base.Wasm_trap_unreachable()
for{}
h:l=0
goto c
a:return 0
i:L=0
y=c+32
m: *_i32(a,uint32(y))=0
N=L+1
aF= *_i32(a,uint32(l0)+328)
if N<aF{L=N
y=y+4
goto m
}
goto j
k:a8= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b)+8)=a8
a9= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b)+16)=a9
aI= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+24)=aI
*_i32(a,uint32(b)+44)=l0
A= *_i32(a,uint32(l0)+24)
O= *_i32(a,uint32(A))
*_i32(a,uint32(b)+28)=O
P= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+32)=P
Q= *_i32(a,uint32(c)+24)
R= *_i32(a,uint32(c)+20)
aJ= *_i32(a,uint32(l0)+356)
if 0<aJ{goto n
}
H=A
an=Q
ao=P
ap=R
aq=O
o: *_i32(a,uint32(H)+4)=ao
*_i32(a,uint32(H))=aq
I=c+28
a5= *_i32(a,uint32(b)+24)
*_i32(a,uint32(I)+16)=a5
ba= *_i64(a,uint32(b)+16)
*_i64(a,uint32(I)+8)=ba
bb= *_i64(a,uint32(b)+8)
*_i64(a,uint32(I))=bb
*_i32(a,uint32(c)+24)=an
*_i32(a,uint32(c)+20)=ap
a6= *_i32(a,uint32(l0)+276)
ar=a6
goto l
n:S=b+8|4
n=Q
B=R
o=0
T=J
p:aK= *_i32(a,uint32(l1+o))
aL= *_i32(a,uint32(l0+o+360))
U=2
C=aL<<(uint(U)%32)
aM= *_i32(a,uint32(l0+332+C))
aN= *_i32(a,uint32(aM)+20)
V= *_i32(a,uint32(c+52+aN<<(uint(U)%32)))
if n<=7{goto q
}
p=n
q=B
r:E=8
Y= *_i32(a,uint32(V+int32(uint32(q)>>(uint(p-E)%32))&255<<2)+148)
F=Y>>(uint(E)%32)
if E<F{Z=p
aa=F
ab=q
goto e
}
d=Y&255
r=q
g=p-F
s:if d==0{goto t
}
if g<d{goto u
}
ae=g
h=r
v:af= -1
ag=af<<(uint(d)%32)
G=1
s=ae-d
ah=int32(int64(ag)^int64(af))&int32(uint32(h)>>(uint(s)%32))
if ah<G<<(uint(d-G)%32){goto w
}
ai=0
x:i=ai+ah
t=C+S
e= *_i32(a,uint32(t))
aj=0
if base.B2i32(aj<=e)&base.B2i32(e^2147483647<i)==aj{goto y
}
f:ak= *_i32(a,uint32(l0))
*_i32(a,uint32(ak)+20)=6
aY= *_i32(a,uint32(ak))
m.T0[aY].(func(*base.Module,int32))(m,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
u=e
j=s
v=i
k=h
w=t
d:al=u+v
*_i32(a,uint32(w))=al
a0=al<<(uint(aw)%32)
*_u16(a,uint32(aK))=uint16(a0)
am=T+1
a1= *_i32(a,uint32(l0)+356)
if am<a1{n=j
B=k
o=o+4
T=am
goto p
}
a2= *_i32(a,uint32(b)+32)
a3= *_i32(a,uint32(b)+28)
a4= *_i32(a,uint32(l0)+24)
H=a4
an=j
ao=a2
ap=k
aq=a3
goto o
e:ac=Fn30499(m,b+28,ab,Z,V,aa)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if ac<0{f=0
goto b
}
aR= *_i32(a,uint32(b)+36)
aS= *_i32(a,uint32(b)+40)
d=ac
r=aR
g=aS
goto s
q:W=0
aO=Fn30498(m,b+28,B,n,W)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{f=W
goto b
}
X= *_i32(a,uint32(b)+36)
D= *_i32(a,uint32(b)+40)
if D<8{Z=D
aa=1
ab=X
goto e
}
p=D
q=X
goto r
t:ad=C+S
aT= *_i32(a,uint32(ad))
u=aT
j=g
v=0
k=r
w=ad
goto d
u:aU=Fn30498(m,b+28,r,g,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{aW= *_i32(a,uint32(b)+36)
aX= *_i32(a,uint32(b)+40)
ae=aX
h=aW
goto v
}
f=0
goto b
w:ai=int32(int64(ag)+int64(G))
goto x
y:if 0<=e{u=e
j=s
v=i
k=h
w=t
goto d
}
if-2147483648-e<=i{u=e
j=s
v=i
k=h
w=t
goto d
}
goto f
goto f
}
func Fn30781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,b,aD,I,J,aE,aF,aG,aH,aI,aJ,aK,k,l,aL,aM int32
var K,n,o,L,N,O,c,g,p,P,aN,e,q,Q,aO,d int32
var R,h,aP,S,T,r,aQ,U,A,V,W,X,i,f,B,Y int32
var Z,aR,aa,s,t,ab,u,v,j,ac,ad,ae,af,ag,ah,w int32
var ai,aj,ak,C int32
var al,D,E,am,aS,an,ao,ap,aT,aU,aq,ar,as,aV,F,at int64
var au,av,aw,ax,ay,G,aW,az,x,y,z,aX,aA,aY,aB,aZ int64
var aC int64
_,_=aP,aQ
H=0
b= *_i32(a,uint32(l0)+88)
aD=int32(*_u8(a,uint32(l0)+8))
if aD&1!=0{goto h
}
t=b+12
*_i32(a,uint32(t)+24)=0
F=0
*_i64(a,uint32(t)+16)=F
*_i64(a,uint32(t)+8)=F
*_i64(a,uint32(t))=F
ab=65536
*_i32(a,uint32(b)+16)=ab
aj=20
ak=ab
i: *_i32(a,uint32(aj+b))=ak
C=0
c:return C
d:af=23
ag=(ac+32)>>6
if 65535<ag{C=af
goto c
}
ah=(ae+32)>>6
if 65535<ah{C=af
goto c
}
*_u16(a,uint32(b)+14)=uint16(ah)
*_u16(a,uint32(b)+12)=uint16(ag)
G=int64(*_i32(a,uint32(b)+20))
aW=int64(*_i16(a,uint32(l0)+72))
az=G*aW
x=63
y=32768
z=16
w= -64
*_i32(a,uint32(b)+28)=base.I32_wrap_i64(int64(uint64(az+az>>(uint(x)%64)+y)>>(uint(z)%64)))&w
aX=int64(*_i16(a,uint32(l0)+70))
aA=G*aX
*_i32(a,uint32(b)+24)=(base.I32_wrap_i64(int64(uint64(aA+aA>>(uint(x)%64)+y)>>(uint(z)%64)))+63)&w
aY=int64(*_i16(a,uint32(l0)+74))
aB=G*aY
ai=32
*_i32(a,uint32(b)+32)=(base.I32_wrap_i64(int64(uint64(aB+aB>>(uint(x)%64)+y)>>(uint(z)%64)))+ai)&w
aZ=int64(*_i16(a,uint32(l0)+76))
aC=aZ*base.I64_extend_i32_s(ad)
aj=36
ak=(base.I32_wrap_i64(int64(uint64(aC+aC>>(uint(x)%64)+y)>>(uint(z)%64)))+ai)&w
goto i
a:at=int64(*_u16(a,uint32(l0)+68))
au=at*base.I64_extend_i32_s(v)
av=63
aw=32768
ax=16
ay=base.I64_extend_i32_s(j)*at
ac=base.I32_wrap_i64(int64(uint64(ay+ay>>(uint(av)%64)+aw)>>(uint(ax)%64)))
ad=j
ae=base.I32_wrap_i64(int64(uint64(au+au>>(uint(av)%64)+aw)>>(uint(ax)%64)))
goto d
e: *_i32(a,uint32(b)+20)=u
v=u
j=u
goto a
h:I= *_i32(a,uint32(l1))
switch I{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
default:c=H
g=H
}
f:p= *_i32(a,uint32(l1)+4)
P= *_i32(a,uint32(l1)+12)
if P!=0{goto o
}
e=p
p:q= *_i32(a,uint32(l1)+8)
Q= *_i32(a,uint32(l1)+16)
if Q!=0{goto q
}
d=q
r:if p!=0{goto s
}
R=1
t:if R!=0{goto u
}
v:if c==0{goto w
}
r=0
an=base.I64_extend_i32_s(e)
aQ=base.B2i32(e<r)
if e<r{goto x
}
ao=an
y:ap=base.I64_extend_i32_u(c)
aT=base.I64_div_u_s(ao<<16+int64(uint64(ap)>>1),ap)
U=base.I32_wrap_i64(aT)
if e<r{goto z
}
A=U
A: *_i32(a,uint32(b)+16)=A
i=e
f=A
B:if q==0{goto C
}
Z=d
D:switch I{case 0:ac=i
ad=f
ae=Z
goto d
default:case 3:goto E
}
aR= *_i32(a,uint32(b)+20)
v=aR
j=f
goto a
g: *_i32(a,uint32(b)+16)=s
v=s
j=s
goto a
b:L=31
N=o>>(uint(L)%32)
O=n>>(uint(L)%32)
c=n^O-O
g=N^o-N
goto f
k:aL=int32(*_i16(a,uint32(l0)+70))
aM=int32(*_i16(a,uint32(l0)+72))
K=aL-aM
n=K
o=K
goto b
n:k= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=k
l= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+20)=l
if k==0{s=l
goto g
}
if l!=0{v=l
j=k
goto a
}
u=k
goto e
m:aI=int32(*_i16(a,uint32(l0)+76))
aJ=int32(*_i16(a,uint32(l0)+70))
aK=int32(*_i16(a,uint32(l0)+72))
n=aI
o=aJ-aK
goto b
l:aE= *_i32(a,uint32(l0)+60)
aF= *_i32(a,uint32(l0)+52)
aG= *_i32(a,uint32(l0)+64)
aH= *_i32(a,uint32(l0)+56)
n=aE-aF
o=aG-aH
goto b
j:J=int32(*_u16(a,uint32(l0)+68))
c=J
g=J
goto f
o:aN=base.I32_div_s(p*P+36,int32(72))
e=aN
goto p
q:aO=base.I32_div_s(Q*q+36,int32(72))
d=aO
goto r
F:V= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=V
aU=base.I64_div_u_s(D*base.I64_extend_i32_u(c)+am,E)
W=base.I32_wrap_i64(aU)
if d<h{goto G
}
X=W
H:i=X
f=V
goto B
s:R=q
goto t
u:if g==0{goto I
}
h=0
al=base.I64_extend_i32_s(d)
aP=base.B2i32(d<h)
if d<h{goto J
}
D=al
K:E=base.I64_extend_i32_u(g)
am=int64(uint64(E)>>1)
aS=base.I64_div_u_s(D<<16+am,E)
S=base.I32_wrap_i64(aS)
if d<h{goto L
}
T=S
M: *_i32(a,uint32(b)+20)=T
if p==0{goto F
}
goto v
I:return 133
J:D=0-al
goto K
L:T=h-S
goto M
w:return 133
x:ao=0-an
goto y
z:A=r-U
goto A
G:X=0-W
goto H
C: *_i32(a,uint32(b)+20)=f
if c!=0{goto N
}
B=2147483647
O:if i<0{goto P
}
Y=B
Q:Z=Y
goto D
N:aq=base.I64_extend_i32_s(i)
if i<0{goto R
}
ar=aq
S:as=base.I64_extend_i32_u(c)
aV=base.I64_div_u_s(base.I64_extend_i32_u(g)*ar+int64(uint64(as)>>1),as)
B=base.I32_wrap_i64(aV)
goto O
R:ar=0-aq
goto S
P:Y=0-B
goto Q
E:aa= *_i32(a,uint32(b)+20)
if f<aa{u=f
goto e
}
s=aa
goto g
}
func Fn30913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a3,h,ab,ac,c,A,d,a4,i,B,C,ad,e,f,ae,D int32
var E,F,a5,G,af,ag,H,I,J,a6,K,ah,j,ai,aj,a7 int32
var g,ak,b,al,L,N,k,am,an,ao,a8,p,q,ap,aq,O int32
var a9,ba,P,r,s,bb,Q,R,ar,S,as,at,bc,bd,be,au int32
var l,av,T,bf,aw,t,bg,bh,ax,bi,bj,n,U,V,bk,ay int32
var az,aA,aB,bl,bm,bn,aC,aD,bo,bp,aE,W,aF,aG,aH,o int32
var aI,aJ,u,aK,v,w,bq,X,br,aL,bs,aM,bt,Y,aN,aO int32
var Z,aa,aP,bu,aQ,aR,bv,bw int32
var aS,x,aT,aU,bx,aV,y,aW,aX,by,aY,z,aZ,a0,a1,a2 int64
var bz int64
_=bb
a3=m.G0
h=a3-16
m.G0=h
*_i32(a,uint32(h)+12)=0
ab= *_i32(a,uint32(l0)+100)
ac= *_i32(a,uint32(l0)+784)
c= *_i32(a,uint32(ac)+12)
A= *_i32(a,uint32(c))
if uint32(l1)<uint32(A){goto h
}
d=A
i:if d!=0{goto j
}
g=A
k:if uint32(g)<=uint32(d){goto e
}
ak=(g-d)<<2
if ak==0{goto e
}
base.MemoryFill(m,l3+d<<2,int32(0),ak)
e:b= *_i32(a,uint32(ac)+28)
if b==0{goto b
}
al= *_i32(a,uint32(b))
if al==0{T=g
goto f
}
if g==0{goto l
}
L=0
N=g
k=al
m:am=int32(*_u16(a,uint32(k)))
if uint32(am)<2{l=N
goto g
}
an=l3+L<<2
ao= *_i32(a,uint32(an))
a8= *_i32(a,uint32(k)+4)
p=0
n:q=p+a8
ap= *_i32(a,uint32(q+8))
if ao<ap{goto o
}
au=p+8
if am<<3-8!=au{p=au
goto n
}
l=N
g:av=L+1
if uint32(av)<uint32(l){L=av
N=l
k=k+8
goto m
}
T=l
f:bf= *_i32(a,uint32(b)+8)
if bf==0{goto b
}
aw=0
t=Fn30786(m,ab,4,aw,T,aw,h+12)
a=m.M
bg=m.ExcPending
if bg!=0{goto c
}
bh= *_i32(a,uint32(h)+12)
if bh!=0{goto b
}
ax= *_i32(a,uint32(l0)+784)
bi= *_i32(a,uint32(ax)+8)
*_i32(a,uint32(ax)+8)=l3
bj= *_i32(a,uint32(c))
if bj==0{goto d
}
n=0
U=l3
V=t
p:bk= *_i32(a,uint32(U))
ay= *_i32(a,uint32(b)+40)
if ay!=0{goto q
}
aC=n
aD=0
r:bo=Fn30888(m,l0,b+4,aD,aC)
a=m.M
bp=m.ExcPending
if bp!=0{goto c
}
aE=bk+bo<<2
if aE<= -65536{goto s
}
W=aE
t:if 65536<=W{goto u
}
aF=W
v: *_i32(a,uint32(V))=aF
aG=4
aH=n+1
o= *_i32(a,uint32(c))
if uint32(aH)<uint32(o){n=aH
U=U+aG
V=V+aG
goto p
}
if o==0{goto d
}
aI=o&3
aJ=0
if 4<=uint32(o){goto w
}
aN=aJ
x:aO=aN<<2
Z=t+aO
aa=aO+l3
aP=aI
y:bu= *_i32(a,uint32(Z))
*_i32(a,uint32(aa))=bu
aQ=4
aR=aP-1
if aR!=0{Z=Z+aQ
aa=aa+aQ
aP=aR
goto y
}
d:bv= *_i32(a,uint32(l0)+784)
*_i32(a,uint32(bv)+8)=bi
Fn30730(m,ab,t)
a=m.M
bw=m.ExcPending
if bw!=0{goto c
}
b:m.G0=h+16
return
h:d=l1
goto i
j:a4= *_i32(a,uint32(c)+12)
i=a4+12
B=l2
C=l3
ad=d
z:e= *_i32(a,uint32(B))
f= *_i32(a,uint32(i-4))
if f<e{goto A
}
if f<=e{j=0
goto a
}
ag= *_i32(a,uint32(i-8))
if e<=ag{j= -65536
goto a
}
H=e-f
I=f-ag
J=0
aV=base.I64_extend_i32_s(I)
a6=base.B2i32(I<J)
if I<J{goto B
}
y=aV
C:if y==0{goto D
}
aW=base.I64_extend_i32_s(H)
if H<0{goto E
}
aX=aW
F:by=base.I64_div_u_s(aX<<16+int64(uint64(y)>>1),y)
K=base.I32_wrap_i64(by)
G:if base.B2i32(H<0)^a6!=0{goto H
}
ah=K
I:j=ah
a: *_i32(a,uint32(C))=j
ai=4
aj=ad-1
if aj!=0{i=i+24
B=B+ai
C=C+ai
ad=aj
goto z
}
a7= *_i32(a,uint32(c))
g=a7
goto k
A:ae= *_i32(a,uint32(i))
if ae<=e{j=65536
goto a
}
D=e-f
E=ae-f
F=0
aS=base.I64_extend_i32_s(E)
a5=base.B2i32(E<F)
if E<F{goto J
}
x=aS
K:if x==0{goto L
}
aT=base.I64_extend_i32_s(D)
if D<0{goto M
}
aU=aT
N:bx=base.I64_div_u_s(aU<<16+int64(uint64(x)>>1),x)
G=base.I32_wrap_i64(bx)
O:if base.B2i32(D<0)^a5!=0{goto P
}
af=G
Q:j=af
goto a
J:x=0-aS
goto K
L:G=2147483647
goto O
M:aU=0-aT
goto N
P:af=F-G
goto Q
B:y=0-aV
goto C
D:K=2147483647
goto G
E:aX=0-aW
goto F
H:ah=J-K
goto I
l:T=0
goto f
o:aq= *_i32(a,uint32(q))
O=ao-aq
a9= *_i32(a,uint32(q+12))
ba= *_i32(a,uint32(q+4))
P=a9-ba
r=ap-aq
s=0
aY=base.I64_extend_i32_s(r)
bb=base.B2i32(r<s)
if r<s{goto R
}
z=aY
S:if z==0{goto T
}
aZ=base.I64_extend_i32_s(P)
if P<0{goto U
}
a0=aZ
V:a1=base.I64_extend_i32_s(O)
if O<0{goto W
}
a2=a1
X:bz=base.I64_div_u_s(a0*a2+int64(uint64(z)>>1),z)
Q=base.I32_wrap_i64(bz)
Y:R=0
ar=O>>31|1
if P<R{goto Z
}
S=ar
aa:if r<s{goto ab
}
as=S
ac:if as<0{goto ad
}
at=Q
ae:bc= *_i32(a,uint32(k)+4)
bd= *_i32(a,uint32(bc+p+4))
*_i32(a,uint32(an))=at+bd
be= *_i32(a,uint32(c))
l=be
goto g
R:z=0-aY
goto S
T:Q=2147483647
goto Y
U:a0=0-aZ
goto V
W:a2=0-a1
goto X
Z:S=R-ar
goto aa
ab:as=R-S
goto ac
ad:at=s-Q
goto ae
c:return
q:az= *_i32(a,uint32(b)+32)
if uint32(n)<uint32(az){goto af
}
aA=az-1
ag:aB=aA<<2
bl= *_i32(a,uint32(ay+aB))
bm= *_i32(a,uint32(b)+36)
bn= *_i32(a,uint32(bm+aB))
aC=bl
aD=bn
goto r
af:aA=n
goto ag
s:W= -65536
goto t
u:aF=65536
goto v
w:u=0
aK=aJ
ah:v=u+l3
w=u+t
bq= *_i32(a,uint32(w))
*_i32(a,uint32(v))=bq
X=4
br= *_i32(a,uint32(w+X))
*_i32(a,uint32(v+X))=br
aL=8
bs= *_i32(a,uint32(w+aL))
*_i32(a,uint32(v+aL))=bs
aM=12
bt= *_i32(a,uint32(w+aM))
*_i32(a,uint32(v+aM))=bt
Y=aK+X
if o&-4!=Y{u=u+16
aK=Y
goto ah
}
if aI==0{goto d
}
aN=Y
goto x
}
func Fn31007(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,N,O,b,d,t,P,Q,u,R,S,T,U,V,W,v int32
var X,Y,Z,g,aa,w,x,k,ab,y,ac,z,l,ad,f,ae int32
var af,ag,n,ah,ai,aj,ak,al,o,am,an,A,h,i,ao,ap int32
var aq,ar,as,at,B,au,av,aw,C,ax,ay,D,az,aA,c,aB int32
var aC,aD,E,p,aE,aF,aG,aH,aI,aJ,aK,j,aL,aM,aN,aO int32
var aP,aQ,aR,F,aS,aT,q,aU,G,r,aV,H,aW,aX,I,aY int32
var aZ,a0,a1,a2,a3,J,a4,s,a5,K,a6,e int32
_=aS
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
b=O-16
m.G0=b
d= *_i32(a,uint32(l1)+16)
t= *_i32(a,uint32(l0)+492)
P= *_i32(a,uint32(l1)+28)
m.T0[P].(func(*base.Module,int32))(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
u= *_i32(a,uint32(l1))
R= *_i32(a,uint32(l1)+8)
if uint32(R)<=uint32(u){goto h
}
S=int32(*_u8(a,uint32(u)))
if S!=91{goto h
}
T= *_i32(a,uint32(l1)+32)
m.T0[T].(func(*base.Module,int32))(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1)+28)
m.T0[V].(func(*base.Module,int32))(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v= *_i32(a,uint32(l1))
X= *_i32(a,uint32(l1)+8)
if uint32(v)<uint32(X){goto j
}
k: *_i32(a,uint32(l1)+12)=3
b:m.G0=b+16
return
i:base.Wasm_trap_unreachable()
for{}
a:return
h:Z= *_i32(a,uint32(l1)+36)
g=m.T0[Z].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if g<0{goto l
}
w= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1))
if uint32(w)<uint32(x){f=g
goto f
}
k=(w-x)>>3
if g<=k{f=g
goto f
}
ab= *_i32(a,uint32(l1)+348)
if ab!=0{goto m
}
y=Fn30775(m,d,24,b+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l1)+348)=y
z= *_i32(a,uint32(b)+12)
if z!=0{e=z
goto c
}
l=Fn30739(m,y,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+12)=l
if l!=0{e=l
goto c
}
f=k
f:ae= *_i32(a,uint32(l1)+32)
m.T0[ae].(func(*base.Module,int32))(m,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l1)+12)
if ag!=0{goto b
}
n=l1+300
ah= *_i32(a,uint32(l1)+28)
m.T0[ah].(func(*base.Module,int32))(m,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1)+296)
if aj==0{goto n
}
o:an= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1))
if uint32(an)<=uint32(A+4){goto d
}
h=A
i=0
p:ao=int32(*_u8(a,uint32(h)))
if ao!=100{goto d
}
ap=int32(*_u8(a,uint32(h)+1))
if ap!=117{goto d
}
aq=int32(*_u8(a,uint32(h)+2))
if aq!=112{goto d
}
ar= *_i32(a,uint32(l1)+32)
m.T0[ar].(func(*base.Module,int32))(m,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l1)+36)
B=m.T0[at].(func(*base.Module,int32)int32)(m,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0)+128)
aw= *_i32(a,uint32(av)+52)
C= *_i32(a,uint32(l1)+8)
ax= *_i32(a,uint32(l1)+28)
m.T0[ax].(func(*base.Module,int32))(m,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
D= *_i32(a,uint32(l1))
if uint32(C)<=uint32(D){goto g
}
az=int32(*_u8(a,uint32(D)))
if 9<uint32((az-48)&255){goto g
}
aA= *_i32(a,uint32(l1)+36)
c=m.T0[aA].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l1)+32)
m.T0[aC].(func(*base.Module,int32))(m,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if c<0{goto g
}
E= *_i32(a,uint32(l1))
p=E+1
if c<C-p{goto q
}
g:if aw!=0{goto b
}
*_i32(a,uint32(l1)+12)=3
goto b
j:Y=int32(*_u8(a,uint32(v)))
if Y==93{goto b
}
goto k
l: *_i32(a,uint32(l1)+12)=3
goto b
c: *_i32(a,uint32(l1)+12)=e
goto b
m:f=k
goto f
n:ak= *_i32(a,uint32(t))
al= *_i32(a,uint32(ak))
o=m.T0[al].(func(*base.Module,int32,int32,int32)int32)(m,n,f,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+12)=o
if o!=0{e=o
goto c
}
goto o
d:a6= *_i32(a,uint32(l1)+296)
if a6!=0{goto b
}
*_i32(a,uint32(l1)+296)=f
goto b
q: *_i32(a,uint32(l1))=c+E+1
aE= *_i32(a,uint32(l1)+12)
if aE!=0{goto b
}
aF= *_i32(a,uint32(l1)+32)
m.T0[aF].(func(*base.Module,int32))(m,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l1)+12)
if aH!=0{goto b
}
aI= *_i32(a,uint32(l1)+28)
m.T0[aI].(func(*base.Module,int32))(m,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(l1))
if uint32(aK)<=uint32(j+4){goto e
}
aL=int32(*_u8(a,uint32(j)))
if aL!=112{goto e
}
aM=int32(*_u8(a,uint32(j)+1))
if aM!=117{goto e
}
aN=int32(*_u8(a,uint32(j)+2))
if aN!=116{goto e
}
aO= *_i32(a,uint32(l1)+32)
m.T0[aO].(func(*base.Module,int32))(m,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l1)+28)
m.T0[aQ].(func(*base.Module,int32))(m,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e:F= *_i32(a,uint32(l1)+348)
if F!=0{goto r
}
q=B
s:aU= *_i32(a,uint32(l1)+296)
if aU==0{goto t
}
u:a5= *_i32(a,uint32(l1)+8)
K= *_i32(a,uint32(l1))
if uint32(K+4)<uint32(a5){h=K
i=i+1
goto p
}
goto d
r:aS=Fn30743(m,B,i,F,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
q=i
goto s
t:G= *_i32(a,uint32(l0)+172)
if 0<=G{goto v
}
a3= *_i32(a,uint32(l1)+340)
J=m.T0[a3].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,q,p,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+12)=J
s=J
w:if s!=0{e=s
goto c
}
goto u
v:if uint32(c)<uint32(G){goto x
}
r=Fn30839(m,d,p,c,b+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
H= *_i32(a,uint32(b)+12)
if H!=0{e=H
goto c
}
aW= *_i32(a,uint32(t)+16)
m.T0[aW].(func(*base.Module,int32,int32,int32))(m,r,c,4330)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
I= *_i32(a,uint32(l0)+172)
aY= *_i32(a,uint32(l1)+340)
aZ=m.T0[aY].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,q,r+I,c-I)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+12)=aZ
Fn30730(m,d,r)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(b)+12)
s=a2
goto w
x:e=3
goto c
}
func Fn31721(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var af,ag,ah,g,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,b,ax,ay,az,aA,A,aB,B,e,c,j,C,k int32
var l,n,o,D,p,E,q,F,G,H,I,h,J,K,L,N int32
var aC,O,r,aD,P,Q,aE,R,f,d,s,S,t,u,v,w int32
var T,x,U,y,V,W,X,Y,i,Z,aa,ab,ac,aF,ad,aG int32
var z,ae,aH int32
af=m.G0
ag=m.G4
if af-ag<65536{goto d
}
ah=m.G0
g=ah-16
m.G0=g
ai= *_i32(a,uint32(l2))
if 0<ai{goto c
}
aj=Fn37997(m,l1)
a=m.M
if aj!=3{goto b
}
ak=int32(*_u8(a,uint32(l1)))
if ak!=77{goto b
}
al=Fn37990(m,l1,9423704)
a=m.M
if al==0{goto e
}
am=Fn37990(m,l1,9411251)
a=m.M
if am==0{goto f
}
an=Fn37990(m,l1,9401706)
a=m.M
if an==0{goto g
}
ao=Fn37990(m,l1,9395481)
a=m.M
if ao==0{goto h
}
ap=Fn37990(m,l1,9388054)
a=m.M
if ap==0{goto i
}
aq=Fn37990(m,l1,9383325)
a=m.M
if aq==0{goto j
}
ar=Fn37990(m,l1,9373538)
a=m.M
if ar==0{goto k
}
as=Fn37990(m,l1,9369643)
a=m.M
if as==0{goto l
}
at=Fn37990(m,l1,9364450)
a=m.M
if at==0{goto m
}
au=Fn37990(m,l1,9430794)
a=m.M
if au==0{goto n
}
av=Fn37990(m,l1,9423217)
a=m.M
if av==0{goto o
}
aw=Fn37990(m,l1,9408676)
a=m.M
if aw!=0{goto b
}
b=11
a:ax=int32(*_u8(a,uint32(l0)+140))
if ax&8!=0{goto p
}
q: *_i32(a,uint32(l0)+12)=b
A=int32(*_u8(a,uint32(l0)+124))
if A==127{goto r
}
r=A
s: *_u8(a,uint32(l0)+102)=uint8(r)
*_i32(a,uint32(l0)+92)=0
aD=int32(*_u8(a,uint32(l0)+140))
P=aD& -12
*_u8(a,uint32(l0)+140)=uint8(P)
Q=r+1
if Q&255==127{goto t
}
z=Q
ae=P
u: *_u8(a,uint32(l0)+140)=uint8(ae)
*_u8(a,uint32(l0)+122)=uint8(z)
aH=z+1
*_u8(a,uint32(l0)+124)=uint8(aH)
c:m.G0=g+16
return
d:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l2))=1
goto c
e:b=0
goto a
f:b=1
goto a
g:b=2
goto a
h:b=3
goto a
i:b=4
goto a
j:b=5
goto a
k:b=6
goto a
l:b=7
goto a
m:b=8
goto a
n:b=9
goto a
o:b=10
goto a
p: *_i32(a,uint32(g)+12)=0
ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(ay)+128)
m.T0[az].(func(*base.Module,int32,int32))(m,l0,g+12)
a=m.M
aA=m.ExcPending
if aA==0{goto q
}
return
r:aB=1
*_u8(a,uint32(l0)+124)=uint8(aB)
B=0
v:e=int32(*_i8(a,uint32(l0)+124))
c=0
j=127
C= -1
w:k=l0+c
l=int32(*_i8(a,uint32(k+102)))
n=int32(*_i8(a,uint32(k+101)))
o=int32(*_i8(a,uint32(k+100)))
D=base.B2i32(e<o)&base.B2i32(o<j)
if D!=0{goto x
}
p=j
y:E=base.B2i32(e<n)&base.B2i32(n<p)
if E!=0{goto z
}
q=p
A:F=base.B2i32(e<l)&base.B2i32(l<q)
if F!=0{goto B
}
G=q
C:if D!=0{goto D
}
H=C
E:if E!=0{goto F
}
I=H
G:if F!=0{goto H
}
h=I
I:J=c+3
if J!=24{c=J
j=G
C=h
goto w
}
if h<0{O=e
goto J
}
K=1
L=e+K
*_u8(a,uint32(l0)+124)=uint8(L)
*_u8(a,uint32(h+(l0+100)))=uint8(L)
N=B+K
if N!=24{B=N
goto v
}
aC=int32(*_u8(a,uint32(l0)+124))
O=aC
J:r=O+1
goto s
x:p=o
goto y
z:q=n
goto A
B:G=l
goto C
D:H=c
goto E
F:I=c+1
goto G
H:h=c+2
goto I
t:aE=1
*_u8(a,uint32(l0)+124)=uint8(aE)
R=0
K:f=int32(*_i8(a,uint32(l0)+124))
d=0
s=127
S= -1
L:t=l0+d
u=int32(*_i8(a,uint32(t+102)))
v=int32(*_i8(a,uint32(t+101)))
w=int32(*_i8(a,uint32(t+100)))
T=base.B2i32(f<w)&base.B2i32(w<s)
if T!=0{goto M
}
x=s
N:U=base.B2i32(f<v)&base.B2i32(v<x)
if U!=0{goto O
}
y=x
P:V=base.B2i32(f<u)&base.B2i32(u<y)
if V!=0{goto Q
}
W=y
R:if T!=0{goto S
}
X=S
T:if U!=0{goto U
}
Y=X
V:if V!=0{goto W
}
i=Y
X:Z=d+3
if Z!=24{d=Z
s=W
S=i
goto L
}
if i<0{ad=f
goto Y
}
aa=1
ab=f+aa
*_u8(a,uint32(l0)+124)=uint8(ab)
*_u8(a,uint32(i+(l0+100)))=uint8(ab)
ac=R+aa
if ac!=24{R=ac
goto K
}
aF=int32(*_u8(a,uint32(l0)+124))
ad=aF
Y:aG=int32(*_u8(a,uint32(l0)+140))
z=ad+1
ae=aG& -12
goto u
M:x=w
goto N
O:y=v
goto P
Q:W=u
goto R
S:X=d
goto T
U:Y=d+1
goto V
W:i=d+2
goto X
}
func Fn32128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ah,ba,bb,bc,c,bd,be,bf,o,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,ai,bp,bq,aj,p,z,b,g,d,j,br,q,bs,r int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,s,bG,ak int32
var al,bH,bI,A,bJ,bK,bL,bM,am,B,C,bN,D,bO,an,E int32
var F,G,ao,bP,bQ,ap,bR,bS,aq,ar,bT,bU,bV,as,H,at int32
var au,av,aw,I,t,ax,ay,az,J,u,aA,aB,K,aC,aD,v int32
var bW,aE,aF,bX,bY,L,bZ,b0,b1,aG,b2,b3,N,O,aH,P int32
var Q,b4,aI,R,S,b5,aJ,aK,aL,T,aM,b6,aN,aO,b7,b8 int32
var U,b9,ca,cb int32
var aP,aQ,V,k,e,aR,l,cc,h,aS,aT,f,aU,w,aV,aW float64
var W,x,aX,aY,X float64
var n,Y,i,aZ,a0,a1,a2,Z,a3,a4,a5,aa,ab,ac,a6,a7 int64
var ad,ae,y,af,a8,ag,a9 int64
ah=0
aP=float64(0)
ba=m.G0
bb=m.G4
if ba-bb<65536{goto m
}
bc=m.G0
c=bc-16
m.G0=c
if l2==0{goto b
}
bd= *_i32(a,uint32(l3))
if 0<bd{goto b
}
be=Fn31686(m,l0,19,l3)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
o=1
if l1&-2!=4{goto n
}
bg= *_i32(a,uint32(l0)+244)
if bg!=be{goto o
}
bh= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(bh)+140)
bj=m.T0[bi].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l0))
bm= *_i32(a,uint32(bl)+232)
bn=m.T0[bm].(func(*base.Module,int32,int32,int32)int32)(m,l0,bj,l3)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ai=0
bp= *_i32(a,uint32(l3))
if ai<bp{goto b
}
aQ= *_f64(a,uint32(l0)+128)
bq= *_i32(a,uint32(l0)+24)
V= *_f64(a,uint32(l0)+232)
if base.F64_ge(aQ,V)!=0{goto p
}
aj=0
q:p=bq+aj
k=base.F64_add(aQ,base.F64_mul(base.F64_convert_i32_s(p-1),float64(-8.64e+07)))
if base.F64_lt(k,V)==0{b=ai
g=o
e=k
d=p
goto c
}
z=bn-10
if base.F64_ge(base.F64_add(base.F64_mul(base.F64_convert_i32_s(z),float64(8.64e+07)),k),V)==0{b=z
g=o
e=k
d=p
goto c
}
b=z
g=0
e=k
d=p
c:switch l1-3{case 0:goto r
case 1:goto s
case 2:goto t
default:}
Fn31701(m,l0,l1,l2,l3)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
b:m.G0=c+16
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:b=0
g=o
e=aP
d=ah
goto c
o:b=0
g=o
e=aP
d=ah
goto c
p:aj= -10
goto q
s:if g!=0{goto u
}
aG=1
b2= *_i32(a,uint32(l0)+32)
b3=int32(*_u16(a,uint32(l0)+141))
N=b2-int32(uint32(b3)>>3)&15
if N<0{goto v
}
O=N
w:aH=7
P=base.I32_rem_s(O-d+1,aH)
if P<0{goto x
}
Q=P
y:b4=int32(*_u8(a,uint32(l0)+143))
if uint32(Q^7)<uint32(b4){goto z
}
aI=aG
A:R=aI-Q
S=7
b5=base.I32_rem_s(b-d+O,S)
aJ=b-(R+b5)+S
aK=base.I32_rem_s(d+l2*S-R,aJ)
aL=R+aK+aK>>31&aJ
if aL<=1{goto B
}
T=aL
C:if T<b{goto D
}
aM=b
E:x=base.F64_add(base.F64_mul(base.F64_convert_i32_s(aM-1),float64(8.64e+07)),e)
b6= *_i32(a,uint32(l3))
if b6<=0{goto F
}
d:goto b
t:if g!=0{goto G
}
aR=float64(8.64e+07)
l=base.F64_mul(base.F64_convert_i32_s(b),aR)
cc= *_f64(a,uint32(l0)+128)
h=base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2),aR),base.F64_sub(cc,e))
n=base.I64_reinterpret_f64(l)
Y=n<<1
if Y==0{goto h
}
if base.F64_ne(l,l)!=0{goto h
}
i=base.I64_reinterpret_f64(h)
as=2047
H=base.I32_wrap_i64(int64(uint64(i)>>52))&as
if H!=as{goto H
}
h:aS=base.F64_mul(h,l)
f=base.F64_div(aS,aS)
e:if base.F64_lt(f,float64(0))!=0{goto I
}
aU=f
J:w=base.F64_add(e,aU)
bW= *_i32(a,uint32(l3))
if bW<=0{goto K
}
f:goto b
r:j=Fn31686(m,l0,3,l3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(c)+12)=j
q=Fn31686(m,l0,17,l3)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
r= *_i32(a,uint32(l0)+28)
bt= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(bt)+140)
bv=m.T0[bu].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l3))
if 0<bx{goto b
}
if bv==0{goto L
}
if j!=1{s=r
goto g
}
bC= *_i32(a,uint32(l0))
bD= *_i32(a,uint32(bC)+168)
bE=m.T0[bD].(func(*base.Module,int32,int32,int32)int32)(m,l0,q-1,l3)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
s=r-bE
g:bG= *_i32(a,uint32(l3))
if 0<bG{goto b
}
ak=j+l2
*_i32(a,uint32(c+12))=ak
if base.B2i32(l2<0)^base.B2i32(ak<j)!=0{goto M
}
al= *_i32(a,uint32(c)+12)
if uint32(al-53)<=4294967243{goto N
}
ar=al
O:Fn31688(m,l0,3,ar)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn31688(m,l0,17,q)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto b
L:if j<52{s=r
goto g
}
by= *_i32(a,uint32(l0))
bz= *_i32(a,uint32(by)+168)
bA=m.T0[bz].(func(*base.Module,int32,int32,int32)int32)(m,l0,q,l3)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
s=bA+r
goto g
M: *_i32(a,uint32(l3))=1
goto b
N:bH= *_i32(a,uint32(l0))
bI= *_i32(a,uint32(bH)+168)
A=m.T0[bI].(func(*base.Module,int32,int32,int32)int32)(m,l0,q,l3)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(l3))
if 0<bK{goto b
}
bL= *_i32(a,uint32(l0)+32)
bM=int32(*_u16(a,uint32(l0)+141))
am=7
B=base.I32_rem_s(A+bL-(int32(uint32(bM)>>3)&15+s),am)
if B<0{goto P
}
C=B
Q:bN=int32(*_u8(a,uint32(l0)+143))
if uint32(6-C)<uint32(bN){goto R
}
D=A-7
S:bO=int32(*_u16(a,uint32(l0)+141))
an=7
E=base.I32_rem_s(C-(D+int32(uint32(bO)>>3)&15)+2,an)
if E<0{goto T
}
F=E
U:G=1
ao=7
bP=base.I32_div_s(D+F-G,ao)
bQ=int32(*_u8(a,uint32(l0)+143))
ap=bP+base.B2i32(bQ<=ao-F)
bR= *_i32(a,uint32(c)+12)
bS=base.I32_rem_s(ap+bR-G,ap)
aq=bS+G
*_i32(a,uint32(c)+12)=aq
ar=aq
goto O
P:C=B+am
goto Q
R:D=A
goto S
T:F=E+an
goto U
G:Fn31701(m,l0,5,l2,l3)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
H:aZ=i<<1
if uint64(aZ)<=uint64(Y){goto V
}
at=base.I32_wrap_i64(int64(uint64(n)>>52))&2047
if H==0{goto W
}
t=H
Z=i&4503599627370495|4503599627370496
X:if at==0{goto Y
}
u=at
aa=n&4503599627370495|4503599627370496
Z:if u<t{goto aa
}
ad=Z
K=t
ab:ae=ad-aa
if ae<0{y=ad
goto i
}
if ae!=0{y=ae
goto i
}
f=base.F64_mul(h,float64(0))
goto e
V:if Y==aZ{goto ac
}
aT=h
ad:f=aT
goto e
ac:aT=base.F64_mul(h,float64(0))
goto ad
W:au=0
a0=i<<12
if 0<=a0{goto ae
}
I=au
af:t=I
Z=i<<(uint(base.I64_extend_i32_u(1-I))%64)
goto X
ae:a1=a0
av=au
ag:aw=av-1
a2=a1<<1
if 0<=a2{a1=a2
av=aw
goto ag
}
I=aw
goto af
Y:ax=0
a3=n<<12
if 0<=a3{goto ah
}
J=ax
ai:u=J
aa=n<<(uint(base.I64_extend_i32_u(1-J))%64)
goto Z
ah:a4=a3
ay=ax
aj:az=ay-1
a5=a4<<1
if 0<=a5{a4=a5
ay=az
goto aj
}
J=az
goto ai
aa:ab=Z
aA=t
ak:ac=ab-aa
if ac<0{a6=ab
goto j
}
if ac!=0{a6=ac
goto j
}
f=base.F64_mul(h,float64(0))
goto e
al:ad=a7
K=u
goto ab
j:a7=a6<<1
aB=aA-1
if u<aB{ab=a7
aA=aB
goto ak
}
goto al
i:if uint64(y)<=4503599627370495{goto am
}
ag=y
v=K
an:if 0<v{goto ao
}
a9=int64(uint64(ag)>>(uint(base.I64_extend_i32_u(1-v))%64))
ap:f=base.F64_reinterpret_i64(a9|i&int64(-9223372036854775807-1))
goto e
am:af=y
aC=K
aq:aD=aC-1
a8=af<<1
if uint64(af)<2251799813685248{af=a8
aC=aD
goto aq
}
ag=a8
v=aD
goto an
ao:a9=ag-4503599627370496|base.I64_extend_i32_u(v)<<52
goto ap
I:aU=base.F64_add(l,f)
goto J
ar: *_i32(a,uint32(l3))=1
goto f
K:aV=float64(1.838821689216e+17)
if base.F64_gt(w,aV)!=0{goto as
}
aW=float64(-1.84303902528e+17)
if base.F64_lt(w,aW)!=0{goto at
}
bX=Fn34592(m,w)
a=m.M
if bX!=0{goto ar
}
bY=int32(*_u8(a,uint32(l0)+140))
W=w
L=bY
k: *_f64(a,uint32(l0)+128)=W
bZ=L&240|9
*_u8(a,uint32(l0)+140)=uint8(bZ)
base.MemoryFill(m,l0+4,int32(0),int32(120))
b0=2
*_u8(a,uint32(l0)+124)=uint8(b0)
goto f
as:aE=int32(*_u8(a,uint32(l0)+140))
if aE&16!=0{W=aV
L=aE
goto k
}
*_i32(a,uint32(l3))=1
goto f
at:aF=int32(*_u8(a,uint32(l0)+140))
if aF&16!=0{W=aW
L=aF
goto k
}
*_i32(a,uint32(l3))=1
goto f
u:Fn31701(m,l0,4,l2,l3)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto b
v:O=N+7
goto w
x:Q=P+aH
goto y
z:aI=8
goto A
B:T=aG
goto C
D:aM=T
goto E
au: *_i32(a,uint32(l3))=1
goto d
F:aX=float64(1.838821689216e+17)
if base.F64_gt(x,aX)!=0{goto av
}
aY=float64(-1.84303902528e+17)
if base.F64_lt(x,aY)!=0{goto aw
}
b7=Fn34592(m,x)
a=m.M
if b7!=0{goto au
}
b8=int32(*_u8(a,uint32(l0)+140))
X=x
U=b8
l: *_f64(a,uint32(l0)+128)=X
b9=U&240|9
*_u8(a,uint32(l0)+140)=uint8(b9)
base.MemoryFill(m,l0+4,int32(0),int32(120))
ca=2
*_u8(a,uint32(l0)+124)=uint8(ca)
goto d
av:aN=int32(*_u8(a,uint32(l0)+140))
if aN&16!=0{X=aX
U=aN
goto l
}
*_i32(a,uint32(l3))=1
goto d
aw:aO=int32(*_u8(a,uint32(l0)+140))
if aO&16!=0{X=aY
U=aO
goto l
}
*_i32(a,uint32(l3))=1
goto d
}
func Fn33572(m*base.Module)int32{a:=m.M
var I,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,e,ab,z,A,ac int32
var J,bc,K,ad,L,N,bd,ae,be,af,u,f,O,P,v,ag int32
var ah,B,Q,ai,aj,bf,R,bg,bh,bi,bj,o,ak,al,S,p int32
var T,w,am,U,an,ao,C,D,ap,aq,bk,ar,as,V,q,W int32
var x,at,X,au,av,E,F,aw,ax,bl,G,r,b,ay,bm,y int32
var bn,s,h,k,c,az,aA,aB,bo,aC,aD,bp,bq,t,i,l int32
var d,aE,aF,aG,br,aH,aI,bs,bt,aJ,aK,j,bu,bv,aL,Y int32
var g,bw,Z,bx,by,bz,bA,bB,bC,bD,bE,bF,aM,n,bG,aN int32
var bH,bI,bJ,bK,bL,aO,bM,bN,bO,aP,bP,bQ,bR,aQ,bS,bT int32
var bU,bV,bW,H,bX,bY,bZ,b0,b1,aa,b2,b3,b4,b5,aR,b6 int32
var b7 int32
var aS,b8,b9,ca,cb,cc,cd,ce,aT,cf,aU,aV,aW,cg,ch,ci int64
var cj,ck,cl,cm,aX,cn,co,cp,cq,cr,cs,ct,aY,aZ,a0,cu int64
var cv,cw,cx,cy,cz,cA,a1 int64
_,_,_,_=bn,bB,bD,bX
I=0
a2=m.G0
a3=m.G4
if a2-a3<65536{goto m
}
a4=m.G0
m.G0=a4-32
a5= *(*int32)(unsafe.Add(a,_consts[145]))
if a5==2{goto i
}
a6=Fn35370(m,28248812)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto i
}
Fn33793(m,20,21749)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn35368(m,28248820)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[146]))
if ba==0{goto n
}
o:bZ= *(*int32)(unsafe.Add(a,_consts[147]))
Fn37808(m,bZ)
a=m.M
Fn35371(m,28248812)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
i:Fn35368(m,28248820)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[146]))
if aa!=0{goto p
}
aR=I
q:b6= *(*int32)(unsafe.Add(a,_consts[147]))
Fn37808(m,b6)
a=m.M
b7=m.G0
m.G0=b7+32
return aR
m:base.Wasm_trap_unreachable()
for{}
a:return 0
n:bb=m.G0
e=bb-144
m.G0=e
ab=9844351
z=9166225
A=0
Fn37763(m)
a=m.M
ac=Fn37989(m,z,61)
a=m.M
if z==ac{goto r
}
J=ac-z
bc=int32(*_u8(a,uint32(J)+uint32(_consts[148])))
if bc!=0{u=A
goto b
}
K= *(*int32)(unsafe.Add(a,_consts[149]))
if K==0{u=A
goto b
}
ad= *_i32(a,uint32(K))
if ad==0{u=A
goto b
}
L=ad
N=K+4
s:bd=Fn38000(m,z,L,J)
a=m.M
if bd==0{goto t
}
u:af= *_i32(a,uint32(N))
if af!=0{L=af
N=N+4
goto s
}
u=A
b:f=u
v:if f==0{G=ab
goto d
}
O=int32(*_u8(a,uint32(f)))
if O==0{B=I
goto e
}
P=O
v=I
w:if P&255==44{B=v
goto e
}
if uint32((P-48)&255)<10{B=v
goto e
}
ag=v+1
ah=int32(*_u8(a,uint32(v+(f+1))))
if ah!=0{P=ah
v=ag
goto w
}
B=ag
e:Q=f+B
ai=int32(*_u8(a,uint32(Q)))
if 9<uint32((ai-48)&255){R=ai
goto j
}
aj=int32(*_u8(a,uint32(Q)+1))
if 9<uint32((aj-48)&255){R=aj
goto j
}
bf=int32(*_u8(a,uint32(Q)+2))
R=bf
j:if R&255==0{goto c
}
bg=Fn37990(m,f,9196126)
a=m.M
if bg==0{goto c
}
bh=Fn37990(m,f,9196134)
a=m.M
if bh==0{goto c
}
bi=Fn37990(m,f,9196150)
a=m.M
if bi==0{goto c
}
bj=Fn37990(m,f,9196142)
a=m.M
if bj!=0{G=ab
goto d
}
c:o=f+base.B2i32(O==58)
ak=9436906
al=int32(*_u8(a,uint32(o)))
if al==0{goto x
}
S=o+1
p=ak
T=5
w=al
y:am=int32(*_u8(a,uint32(p)))
if w!=am{C=p
D=w
goto f
}
if am==0{C=p
D=w
goto f
}
if T==0{C=p
D=w
goto f
}
U=1
an=p+U
ao=int32(*_u8(a,uint32(S)))
if ao!=0{S=S+U
p=an
T=T-U
w=ao
goto y
}
C=an
D=0
f:ap=C
aq=D
z:bk=int32(*_u8(a,uint32(ap)))
if aq-bk!=0{goto A
}
B:G=o+6
d:r=m.G0
b=r+ -64
m.G0=b
ay=r+ -8
bm=m.G0
y=bm-16
m.G0=y
*_i64(a,uint32(y)+8)=0
aS=1000000000
bn=Fn37745(m,0,aS,y+8)
a=m.M
b8= *_i64(a,uint32(y)+8)
b9=base.I64_div_u_s(b8,aS)
if ay!=0{goto C
}
D:m.G0=y+16
s=Fn37817(m,r+-8,28255244)
a=m.M
ca= *_i64(a,uint32(s)+40)
*_i64(a,uint32(b)+48)=ca
cb= *_i64(a,uint32(s)+24)
*_i64(a,uint32(b)+32)=cb
cc= *_i64(a,uint32(s)+16)
*_i64(a,uint32(b)+24)=cc
cd= *_i64(a,uint32(s)+8)
*_i64(a,uint32(b)+16)=cd
ce= *_i64(a,uint32(s))
*_i64(a,uint32(b)+8)=ce
aT= *_i64(a,uint32(s)+32)
*_i64(a,uint32(b)+40)=aT
h=r+ -56
k=m.G0
c=k+ -64
m.G0=c
cf=Fn37818(m,h)
a=m.M
az=k+ -16
aA=k+ -12
aB=k+ -8
Fn37816(m,az,aA,k+-52,aB)
a=m.M
bo= *_i32(a,uint32(c)+12)
aC= *_i32(a,uint32(c)+52)
aD= *_i32(a,uint32(h)+32)
bp= *_i32(a,uint32(c)+48)
if aD!=bp{goto E
}
aU=0
F:if 0<=aD{goto G
}
aV=0
H:aW=cf-(aV+base.I64_extend_i32_s(aC))
Fn37816(m,az,aA,k+-52,aB)
a=m.M
cg=int64(*_i32(a,uint32(c)+52))
bq=Fn37813(m,aW+cg,k+-48)
a=m.M
if 0<=bq{goto I
}
*(*int32)(unsafe.Add(a,_consts[98]))=61
aX= -1
J:m.G0=c- -64
t=Fn37814(m,r+-8,28255196)
a=m.M
cn= *_i64(a,uint32(t)+40)
*_i64(a,uint32(b)+48)=cn
co= *_i64(a,uint32(t)+32)
*_i64(a,uint32(b)+40)=co
cp= *_i64(a,uint32(t)+24)
*_i64(a,uint32(b)+32)=cp
cq= *_i64(a,uint32(t)+16)
*_i64(a,uint32(b)+24)=cq
cr= *_i64(a,uint32(t)+8)
*_i64(a,uint32(b)+16)=cr
cs= *_i64(a,uint32(t))
*_i64(a,uint32(b)+8)=cs
i=r+ -56
l=m.G0
d=l+ -64
m.G0=d
ct=Fn37818(m,i)
a=m.M
aE=l+ -16
aF=l+ -12
aG=l+ -8
Fn37816(m,aE,aF,l+-52,aG)
a=m.M
br= *_i32(a,uint32(d)+12)
aH= *_i32(a,uint32(d)+52)
aI= *_i32(a,uint32(i)+32)
bs= *_i32(a,uint32(d)+48)
if aI!=bs{goto K
}
aY=0
L:if 0<=aI{goto M
}
aZ=0
N:a0=ct-(aZ+base.I64_extend_i32_s(aH))
Fn37816(m,aE,aF,l+-52,aG)
a=m.M
cu=int64(*_i32(a,uint32(d)+52))
bt=Fn37813(m,a0+cu,l+-48)
a=m.M
if 0<=bt{goto O
}
*(*int32)(unsafe.Add(a,_consts[98]))=61
a1= -1
P:m.G0=d- -64
m.G0=b- -64
aJ=base.I32_wrap_i64(a1-aX)
if base.I32_wrap_i64(aT)!=0{goto Q
}
aK=aJ
R:j=Fn35512(m,e+80,G,-1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(j)+8)
aL=int32(*_i16(a,uint32(j)+4))
if aL<0{goto S
}
Y=aL>>5
T:if Y==0{goto U
}
V:aM=aK* -1000
*_i32(a,uint32(e)+16)=0
n=Fn33568(m,j,e+16)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if n!=0{goto W
}
X:if Y==0{goto k
}
aP=Fn34278(m,136)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if aP==0{goto k
}
bQ=Fn33420(m,aP,aM,j)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
H=bQ
g:bX=Fn35521(m,j)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
m.G0=e+144
*(*int32)(unsafe.Add(a,_consts[146]))=H
goto o
r:f=0
goto v
Y:u=ae+1
goto b
t:ae=L+J
be=int32(*_u8(a,uint32(ae)))
if be==61{goto Y
}
goto u
x:ap=ak
aq=0
goto z
A:ar=9437017
as=int32(*_u8(a,uint32(o)))
if as==0{goto Z
}
V=o+1
q=ar
W=5
x=as
aa:at=int32(*_u8(a,uint32(q)))
if x!=at{E=q
F=x
goto h
}
if at==0{E=q
F=x
goto h
}
if W==0{E=q
F=x
goto h
}
X=1
au=q+X
av=int32(*_u8(a,uint32(V)))
if av!=0{V=V+X
q=au
W=W-X
x=av
goto aa
}
E=au
F=0
h:aw=E
ax=F
ab:bl=int32(*_u8(a,uint32(aw)))
if ax-bl!=0{G=o
goto d
}
goto B
Z:aw=ar
ax=0
goto ab
C: *_i64(a,uint32(ay))=b9
goto D
E:aU=base.I64_extend_i32_s(bo-aC)
goto F
G:aV=aU
goto H
I:ch= *_i64(a,uint32(c)+56)
*_i64(a,uint32(h)+40)=ch
ci= *_i64(a,uint32(c)+48)
*_i64(a,uint32(h)+32)=ci
cj= *_i64(a,uint32(c)+40)
*_i64(a,uint32(h)+24)=cj
ck= *_i64(a,uint32(c)+32)
*_i64(a,uint32(h)+16)=ck
cl= *_i64(a,uint32(c)+24)
*_i64(a,uint32(h)+8)=cl
cm= *_i64(a,uint32(c)+16)
*_i64(a,uint32(h))=cm
aX=aW
goto J
K:aY=base.I64_extend_i32_s(br-aH)
goto L
M:aZ=aY
goto N
O:cv= *_i64(a,uint32(d)+56)
*_i64(a,uint32(i)+40)=cv
cw= *_i64(a,uint32(d)+48)
*_i64(a,uint32(i)+32)=cw
cx= *_i64(a,uint32(d)+40)
*_i64(a,uint32(i)+24)=cx
cy= *_i64(a,uint32(d)+32)
*_i64(a,uint32(i)+16)=cy
cz= *_i64(a,uint32(d)+24)
*_i64(a,uint32(i)+8)=cz
cA= *_i64(a,uint32(d)+16)
*_i64(a,uint32(i))=cA
a1=a0
goto P
Q:aK=aJ+3600
goto R
S:Y=bv
goto T
U: *_i32(a,uint32(e)+12)=25885264
g=e+16
bw=8
*_u16(a,uint32(g)+4)=uint16(bw)
*_i32(a,uint32(g))=26254004
Z= *_i32(a,uint32(e+12))
if Z==0{goto ac
}
by=int32(*_u16(a,uint32(Z+22)))
if by!=0{goto ad
}
bA=360
*_i32(a,uint32(g)+16)=Z
*_u16(a,uint32(g)+4)=uint16(bA)
*_i32(a,uint32(g)+12)=12
l:bB=Fn35529(m,j,g)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn35521(m,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=bF
goto V
ac:bx=2
*_u16(a,uint32(g)+4)=uint16(bx)
goto l
ad:bz=1
*_u16(a,uint32(g)+4)=uint16(bz)
*_i64(a,uint32(g)+12)=0
goto l
W:aN=int32(*_i16(a,uint32(j)+4))
bH= *_i32(a,uint32(j)+8)
bI= *_i32(a,uint32(n))
bJ= *_i32(a,uint32(bI)+32)
bK=m.T0[bJ].(func(*base.Module,int32)int32)(m,n)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==aM{H=n
goto g
}
if aN<0{goto ae
}
aO=aN>>5
af:if 1<uint32(aO-3){H=n
goto g
}
bM= *_i32(a,uint32(n))
bN= *_i32(a,uint32(bM)+4)
m.T0[bN].(func(*base.Module,int32))(m,n)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto X
ae:aO=bH
goto af
k:aQ=Fn33561(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(aQ))
bU= *_i32(a,uint32(bT)+48)
bV=m.T0[bU].(func(*base.Module,int32)int32)(m,aQ)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
H=bV
goto g
p:b2= *_i32(a,uint32(aa))
b3= *_i32(a,uint32(b2)+48)
b4=m.T0[b3].(func(*base.Module,int32)int32)(m,aa)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aR=b4
goto q
}
func Fn33629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var B,b3,d,b4,b,i,j,h,I,ak,b5,b6,b7,S,b8,J int32
var al,aL,b9,K,ca,aM,aN,cb,am,an,cc,ao,aO,z,aP,aQ int32
var aR,G,L,ap,cd,aq,aS,N,T,H,aT,x,ar,ce,as,aU int32
var at,aV,au,C,y,cf,U,aW,cg,av,V,aX,aY,aw,aZ,a0 int32
var a1,W,X,ch,a2,a3,ax,ay,Y,a4,ci,az,Z,aa,aA,cj int32
var a5,a6,a7,aB,a8,ck,a9,ba,k,cl,cm,cn,co,cp,cq,cr int32
var cs,ct,cu,bb,l,cv,D,cw,A,cx,bc,bd,ab,be,bf,cy int32
var bg,bh,n,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,bi,o,cJ int32
var ac,bj,bk,bl,bm,cK,ad,ae,aC,O,cL,bn,bo,bp,aD,bq int32
var cM,br,bs,p,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,bt,q int32
var cX,af,cY,E,cZ,bu,aE,P,bv,bw,c0,bx,by,r,c1,c2 int32
var c3,c4,c5,c6,c7,c8,c9,da,bz,s,db,ag,bA,dc,bB,bC int32
var bD,aF,Q,dd,bE,bF,bG,aG,bH,de,bI,bJ,t,df,dg,dh int32
var di,dj,dk,dl,dm,dn,do,bK,u,dp,ah,dq,F,dr,bL,aH int32
var R,bM,bN,ds,bO,bP,v,dt,du,dv,dw,dx,dy,dz,dA,dB int32
var dC,bQ,w,dD,ai,bR,dE,bS,bT,bU,c,e,f,g,bV,aI int32
var aJ,aK,bW,bX,dF,bY,bZ,b0,b1,aj,b2 int32
B=0
b3=m.G0
d=b3-16
m.G0=d
b4= *_i32(a,uint32(l3)+4)
if b4<=B{goto z
}
b=l2
i=B
j=B
h=B
I=B
A:ak=0
if I<ak{S=ak
goto m
}
b5= *_i32(a,uint32(l3)+4)
if b5<=I{S=ak
goto m
}
b6= *_i32(a,uint32(l3)+12)
b7= *_i32(a,uint32(b6+I<<2))
S=b7
m:b8= *_i32(a,uint32(S)+8)
switch b8{case 0:goto B
case 1:goto C
case 2:goto D
default:case 4:goto E
}
n:aj=0
*_i32(a,uint32(l7))=aj
*_i32(a,uint32(l6))=aj
*_i32(a,uint32(l5))=aj
b2=aj
F:m.G0=d+16
return b2
o: *_i32(a,uint32(l5))=b1
*_i32(a,uint32(l6))=b0
*_i32(a,uint32(l7))=bZ
b2=bY-l2
goto F
z:bY=l2
bZ=B
b0=B
b1=B
goto o
G:bY=bW
bZ=aI
b0=aJ
b1=aK
goto o
p:bW=bV+b
bX=I+1
dF= *_i32(a,uint32(l3)+4)
if bX<dF{b=bW
i=aI
j=aJ
h=aK
I=bX
goto A
}
goto G
a:if c==0{goto n
}
bV=c
aI=e
aJ=f
aK=g
goto p
E:aF=0
Q= -1
dd= *_i32(a,uint32(l1)+8)
bE=int32(*_i16(a,uint32(l1)+4))
if bE<aF{goto H
}
bF=bE>>5
I:if bF<=b{c=aF
e=Q
f=j
g=h
goto a
}
bG=d+12
aG=0
*_i32(a,uint32(bG))=aG
bH= -1
de= *_i32(a,uint32(l1)+8)
bI=int32(*_i16(a,uint32(l1)+4))
if bI<aG{goto J
}
bJ=bI>>5
K:if bJ<=b{ah=bH
goto q
}
t=Fn35538(m,l1,b)
a=m.M
df= *_i32(a,uint32(l0)+572)
if t==df{u=aG
goto b
}
dg= *_i32(a,uint32(l0)+576)
if dg==t{goto L
}
dh= *_i32(a,uint32(l0)+580)
if dh==t{goto M
}
di= *_i32(a,uint32(l0)+584)
if di==t{goto N
}
dj= *_i32(a,uint32(l0)+588)
if dj==t{goto O
}
dk= *_i32(a,uint32(l0)+592)
if dk==t{goto P
}
dl= *_i32(a,uint32(l0)+596)
if dl==t{goto Q
}
dm= *_i32(a,uint32(l0)+600)
if dm==t{goto R
}
dn= *_i32(a,uint32(l0)+604)
if dn==t{goto S
}
do= *_i32(a,uint32(l0)+608)
if do==t{goto T
}
bK=Fn34927(m,t)
a=m.M
if 9<uint32(bK){ah=bH
goto q
}
u=bK
b:dp=Fn35541(m,l1,b,1)
a=m.M
*_i32(a,uint32(bG))=dp-b
ah=u
q:if ah<0{c=aF
e=Q
f=j
g=h
goto a
}
dq= *_i32(a,uint32(d)+12)
F=dq+b
dr= *_i32(a,uint32(l1)+8)
bL=int32(*_i16(a,uint32(l1)+4))
if bL<0{goto U
}
aH=bL>>5
V:if F<aH{goto W
}
bS=Q
bT=F
X:if F<aH{goto Y
}
bU=0
Z:c=bU
e=bS
f=j
g=h
goto a
D:aC=0
O= -1
cL= *_i32(a,uint32(l1)+8)
bn=int32(*_i16(a,uint32(l1)+4))
if bn<aC{goto aa
}
bo=bn>>5
ab:if bo<=b{c=aC
e=i
f=O
g=h
goto a
}
bp=d+8
aD=0
*_i32(a,uint32(bp))=aD
bq= -1
cM= *_i32(a,uint32(l1)+8)
br=int32(*_i16(a,uint32(l1)+4))
if br<aD{goto ac
}
bs=br>>5
ad:if bs<=b{af=bq
goto r
}
p=Fn35538(m,l1,b)
a=m.M
cN= *_i32(a,uint32(l0)+572)
if p==cN{q=aD
goto c
}
cO= *_i32(a,uint32(l0)+576)
if cO==p{goto ae
}
cP= *_i32(a,uint32(l0)+580)
if cP==p{goto af
}
cQ= *_i32(a,uint32(l0)+584)
if cQ==p{goto ag
}
cR= *_i32(a,uint32(l0)+588)
if cR==p{goto ah
}
cS= *_i32(a,uint32(l0)+592)
if cS==p{goto ai
}
cT= *_i32(a,uint32(l0)+596)
if cT==p{goto aj
}
cU= *_i32(a,uint32(l0)+600)
if cU==p{goto ak
}
cV= *_i32(a,uint32(l0)+604)
if cV==p{goto al
}
cW= *_i32(a,uint32(l0)+608)
if cW==p{goto am
}
bt=Fn34927(m,p)
a=m.M
if 9<uint32(bt){af=bq
goto r
}
q=bt
c:cX=Fn35541(m,l1,b,1)
a=m.M
*_i32(a,uint32(bp))=cX-b
af=q
r:if af<0{c=aC
e=i
f=O
g=h
goto a
}
cY= *_i32(a,uint32(d)+8)
E=cY+b
cZ= *_i32(a,uint32(l1)+8)
bu=int32(*_i16(a,uint32(l1)+4))
if bu<0{goto an
}
aE=bu>>5
ao:if E<aE{goto ap
}
bB=O
bC=E
aq:if E<aE{goto ar
}
bD=0
as:c=bD
e=i
f=bB
g=h
goto a
C:aa=0
aA= -1
cj= *_i32(a,uint32(l1)+8)
a5=int32(*_i16(a,uint32(l1)+4))
if a5<aa{goto at
}
a6=a5>>5
au:if a6<=b{c=aa
e=i
f=j
g=aA
goto a
}
a7=d+4
aB=0
*_i32(a,uint32(a7))=aB
a8= -1
ck= *_i32(a,uint32(l1)+8)
a9=int32(*_i16(a,uint32(l1)+4))
if a9<aB{goto av
}
ba=a9>>5
aw:if ba<=b{D=a8
goto s
}
k=Fn35538(m,l1,b)
a=m.M
cl= *_i32(a,uint32(l0)+572)
if k==cl{l=aB
goto d
}
cm= *_i32(a,uint32(l0)+576)
if cm==k{goto ax
}
cn= *_i32(a,uint32(l0)+580)
if cn==k{goto ay
}
co= *_i32(a,uint32(l0)+584)
if co==k{goto az
}
cp= *_i32(a,uint32(l0)+588)
if cp==k{goto aA
}
cq= *_i32(a,uint32(l0)+592)
if cq==k{goto aB
}
cr= *_i32(a,uint32(l0)+596)
if cr==k{goto aC
}
cs= *_i32(a,uint32(l0)+600)
if cs==k{goto aD
}
ct= *_i32(a,uint32(l0)+604)
if ct==k{goto aE
}
cu= *_i32(a,uint32(l0)+608)
if cu==k{goto aF
}
bb=Fn34927(m,k)
a=m.M
if 9<uint32(bb){D=a8
goto s
}
l=bb
d:cv=Fn35541(m,l1,b,1)
a=m.M
*_i32(a,uint32(a7))=cv-b
D=l
s:if D<0{c=aa
e=i
f=j
g=aA
goto a
}
if uint32(D)<=23{goto aG
}
bk=b
bl=0
bm=1
aH:if bm==0{ad=bk
ae=bl
goto j
}
c=aa
e=i
f=j
g=aA
goto a
B:J= *_i32(a,uint32(S)+4)
al=0
aI:aL=al+2
b9=int32(*_u16(a,uint32(J+al)))
if b9!=0{al=aL
goto aI
}
K=(aL-2)>>1
if I!=0{C=J
y=K
goto i
}
ca= *_i32(a,uint32(l1)+8)
aM=int32(*_i16(a,uint32(l1)+4))
if aM<0{goto aJ
}
aN=aM>>5
aK:if aN<=b{C=J
y=K
goto i
}
cb= *_i32(a,uint32(l1)+8)
am=int32(*_i16(a,uint32(l1)+4))
if am<0{goto aL
}
an=am>>5
aM:if uint32(an)<=uint32(b){G=65535
goto h
}
cc= *_i32(a,uint32(l1)+16)
if am&2!=0{goto aN
}
ao=cc
aO:aO=ao+b<<1
z=int32(*_u16(a,uint32(aO)))
if z&63488!=55296{G=z
goto h
}
if z&1024==0{goto aP
}
if b<=0{G=z
goto h
}
aR=int32(*_u16(a,uint32(aO-2)))
if aR&64512!=55296{G=z
goto h
}
G=z+aR<<10-56613888
h:L=G
aQ:ap=0
if L<ap{aq=ap
goto t
}
if uint32(L)<=255{goto aR
}
if 27<uint32(L-8206){aq=ap
goto t
}
aq=base.B2i32(uint32(L-8232)<4294967272)
t:aS=aq
aS:if aS!=0{C=J
y=K
goto i
}
if K<=0{C=J
y=K
goto i
}
N=J
T=K
aT:H=int32(*_u16(a,uint32(N)))
if H&63488!=55296{x=H
goto k
}
if H&1024!=0{x=H
goto k
}
if T==1{x=H
goto k
}
aT=int32(*_u16(a,uint32(N)+2))
if aT&64512!=56320{x=H
goto k
}
x=H<<10+aT-56613888
k:ar=0
if x<ar{as=ar
goto u
}
if uint32(x)<=255{goto aU
}
if 27<uint32(x-8206){as=ar
goto u
}
as=base.B2i32(uint32(x-8232)<4294967272)
u:aU=as
aV:if aU==0{C=N
y=T
goto i
}
if uint32(x)<65536{goto aW
}
at=2
aX:aV=N+at<<1
au=T-at
if 0<au{N=aV
T=au
goto aT
}
C=aV
y=au
i:cf=m.G0
U=cf-16
m.G0=U
aW=int32(*_u16(a,uint32(l1)+4))
if aW&1!=0{Z=255
goto l
}
cg= *_i32(a,uint32(l1)+8)
av=base.I32_extend16_s(aW)
if av<0{goto aY
}
V=av>>5
aZ:if b<V{goto a0
}
aX=V
a1:aY=0
if aY<=b{goto a2
}
aw=aY
a3:aZ=V-aw
if y<aZ{goto a4
}
a0=aZ
a5:a1=0
if a1<=y{goto a6
}
W=a1
a7:if C!=0{goto a8
}
X=0
a9:ch= *_i32(a,uint32(l1)+16)
if av&2!=0{goto ba
}
a2=ch
bb:a3=aw<<1+a2
if C!=0{goto bc
}
ax=0
bd:ay=C+ax<<1
if a3!=ay{goto be
}
if X<0{goto bf
}
az=X
bg:if W==az{goto v
}
Z=int32(uint32(W-az)>>24)|1
l:m.G0=U+16
if base.I32_extend8_s(Z)==0{bV=y
aI=i
aJ=j
aK=h
goto p
}
goto n
aJ:aN=ca
goto aK
aL:an=cb
goto aM
aN:ao=l1+6
goto aO
aP:aP=b+1
if aP==an{G=z
goto h
}
aQ=int32(*_u16(a,uint32(ao+aP<<1)))
if aQ&64512!=56320{G=z
goto h
}
L=z<<10+aQ-56613888
goto aQ
aR:cd=int32(*_u8(a,uint32(L)+uint32(_consts[150])))
aS=int32(uint32(cd)>>2)&1
goto aS
aU:ce=int32(*_u8(a,uint32(x)+uint32(_consts[150])))
aU=int32(uint32(ce)>>2)&1
goto aV
aW:at=1
goto aX
aY:V=cg
goto aZ
a0:aX=b
goto a1
a2:aw=aX
goto a3
a4:a0=y
goto a5
a6:W=a0
goto a7
a8:X=y
goto a9
v:Z=0
goto l
ba:a2=l1+6
goto bb
bc:ax=0
goto bd
be:Y=0
*_i32(a,uint32(U)+12)=Y
a4=Fn35747(m,a3,W,ay,X,65536,Y,Y,U+12)
a=m.M
if a4==Y{goto v
}
Z=int32(uint32(a4)>>24)|1
goto l
bf:ci=Fn35766(m,ay+ax<<1)
a=m.M
az=ci
goto bg
at:a6=cj
goto au
av:ba=ck
goto aw
ax:l=1
goto d
ay:l=2
goto d
az:l=3
goto d
aA:l=4
goto d
aB:l=5
goto d
aC:l=6
goto d
aD:l=7
goto d
aE:l=8
goto d
aF:l=9
goto d
j:c=ad-b
e=i
f=j
g=ae
goto a
bh:cK= *_i32(a,uint32(d)+4)
ad=cK+A
ae=bj
goto j
aG:cw= *_i32(a,uint32(d)+4)
A=cw+b
if l4!=0{goto bi
}
cx= *_i32(a,uint32(l1)+8)
bc=int32(*_i16(a,uint32(l1)+4))
if bc<0{goto bj
}
bd=bc>>5
bk:if bd<=A{goto bl
}
ab=0
be=d+4
*_i32(a,uint32(be))=ab
bf= -1
cy= *_i32(a,uint32(l1)+8)
bg=int32(*_i16(a,uint32(l1)+4))
if bg<ab{goto bm
}
bh=bg>>5
bn:if bh<=A{ac=bf
goto w
}
n=Fn35538(m,l1,A)
a=m.M
cz= *_i32(a,uint32(l0)+572)
if n==cz{o=ab
goto e
}
cA= *_i32(a,uint32(l0)+576)
if cA==n{goto bo
}
cB= *_i32(a,uint32(l0)+580)
if cB==n{goto bp
}
cC= *_i32(a,uint32(l0)+584)
if cC==n{goto bq
}
cD= *_i32(a,uint32(l0)+588)
if cD==n{goto br
}
cE= *_i32(a,uint32(l0)+592)
if cE==n{goto bs
}
cF= *_i32(a,uint32(l0)+596)
if cF==n{goto bt
}
cG= *_i32(a,uint32(l0)+600)
if cG==n{goto bu
}
cH= *_i32(a,uint32(l0)+604)
if cH==n{goto bv
}
cI= *_i32(a,uint32(l0)+608)
if cI==n{goto bw
}
bi=Fn34927(m,n)
a=m.M
if 9<uint32(bi){ac=bf
goto w
}
o=bi
e:cJ=Fn35541(m,l1,A,1)
a=m.M
*_i32(a,uint32(be))=cJ-A
ac=o
w:if 0<=ac{goto bx
}
by:bk=A
bl=D
bm=ab
goto aH
bi:ad=A
ae=D
goto j
bj:bd=cx
goto bk
bl:ad=A
ae=D
goto j
bm:bh=cy
goto bn
bo:o=1
goto e
bp:o=2
goto e
bq:o=3
goto e
br:o=4
goto e
bs:o=5
goto e
bt:o=6
goto e
bu:o=7
goto e
bv:o=8
goto e
bw:o=9
goto e
bx:bj=ac+D*10
if uint32(bj)<24{goto bh
}
goto by
aa:bo=cL
goto ab
ac:bs=cM
goto ad
ae:q=1
goto c
af:q=2
goto c
ag:q=3
goto c
ah:q=4
goto c
ai:q=5
goto c
aj:q=6
goto c
ak:q=7
goto c
al:q=8
goto c
am:q=9
goto c
an:aE=cZ
goto ao
ap:P=0
bv=d+8
*_i32(a,uint32(bv))=P
bw= -1
c0= *_i32(a,uint32(l1)+8)
bx=int32(*_i16(a,uint32(l1)+4))
if bx<P{goto bz
}
by=bx>>5
bA:if by<=E{ag=bw
goto x
}
r=Fn35538(m,l1,E)
a=m.M
c1= *_i32(a,uint32(l0)+572)
if r==c1{s=P
goto f
}
c2= *_i32(a,uint32(l0)+576)
if c2==r{goto bB
}
c3= *_i32(a,uint32(l0)+580)
if c3==r{goto bC
}
c4= *_i32(a,uint32(l0)+584)
if c4==r{goto bD
}
c5= *_i32(a,uint32(l0)+588)
if c5==r{goto bE
}
c6= *_i32(a,uint32(l0)+592)
if c6==r{goto bF
}
c7= *_i32(a,uint32(l0)+596)
if c7==r{goto bG
}
c8= *_i32(a,uint32(l0)+600)
if c8==r{goto bH
}
c9= *_i32(a,uint32(l0)+604)
if c9==r{goto bI
}
da= *_i32(a,uint32(l0)+608)
if da==r{goto bJ
}
bz=Fn34927(m,r)
a=m.M
if 9<uint32(bz){ag=bw
goto x
}
s=bz
f:db=Fn35541(m,l1,E,1)
a=m.M
*_i32(a,uint32(bv))=db-E
ag=s
x:if ag<0{c=P
e=i
f=O
g=h
goto a
}
bA=ag+af*10
if 59<uint32(bA){c=P
e=i
f=O
g=h
goto a
}
dc= *_i32(a,uint32(d)+8)
bB=bA
bC=dc+E
goto aq
bz:by=c0
goto bA
bB:s=1
goto f
bC:s=2
goto f
bD:s=3
goto f
bE:s=4
goto f
bF:s=5
goto f
bG:s=6
goto f
bH:s=7
goto f
bI:s=8
goto f
bJ:s=9
goto f
ar:bD=bC-b
goto as
H:bF=dd
goto I
J:bJ=de
goto K
L:u=1
goto b
M:u=2
goto b
N:u=3
goto b
O:u=4
goto b
P:u=5
goto b
Q:u=6
goto b
R:u=7
goto b
S:u=8
goto b
T:u=9
goto b
U:aH=dr
goto V
W:R=0
bM=d+12
*_i32(a,uint32(bM))=R
bN= -1
ds= *_i32(a,uint32(l1)+8)
bO=int32(*_i16(a,uint32(l1)+4))
if bO<R{goto bK
}
bP=bO>>5
bL:if bP<=F{ai=bN
goto y
}
v=Fn35538(m,l1,F)
a=m.M
dt= *_i32(a,uint32(l0)+572)
if v==dt{w=R
goto g
}
du= *_i32(a,uint32(l0)+576)
if du==v{goto bM
}
dv= *_i32(a,uint32(l0)+580)
if dv==v{goto bN
}
dw= *_i32(a,uint32(l0)+584)
if dw==v{goto bO
}
dx= *_i32(a,uint32(l0)+588)
if dx==v{goto bP
}
dy= *_i32(a,uint32(l0)+592)
if dy==v{goto bQ
}
dz= *_i32(a,uint32(l0)+596)
if dz==v{goto bR
}
dA= *_i32(a,uint32(l0)+600)
if dA==v{goto bS
}
dB= *_i32(a,uint32(l0)+604)
if dB==v{goto bT
}
dC= *_i32(a,uint32(l0)+608)
if dC==v{goto bU
}
bQ=Fn34927(m,v)
a=m.M
if 9<uint32(bQ){ai=bN
goto y
}
w=bQ
g:dD=Fn35541(m,l1,F,1)
a=m.M
*_i32(a,uint32(bM))=dD-F
ai=w
y:if ai<0{c=R
e=Q
f=j
g=h
goto a
}
bR=ai+ah*10
if 59<uint32(bR){c=R
e=Q
f=j
g=h
goto a
}
dE= *_i32(a,uint32(d)+12)
bS=bR
bT=dE+F
goto X
bK:bP=ds
goto bL
bM:w=1
goto g
bN:w=2
goto g
bO:w=3
goto g
bP:w=4
goto g
bQ:w=5
goto g
bR:w=6
goto g
bS:w=7
goto g
bT:w=8
goto g
bU:w=9
goto g
Y:bU=bT-b
goto Z
}
func Fn35170(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,o,k,l,p,O,P,Q,b,q,r,R,S,h,f,s int32
var t,u,T,U,V,W,v,w,X,x,Y,i,Z,e,aa,ab int32
var n,ac,g,y,ad,z,A,ae,af,ag,B,ah,ai,aj,C,D int32
var j,ak,al,am,E,an,ao,ap,aq,ar,as,at,au,F,c,av int32
var G,aw,ax,H,ay,az,I,aA,aB,J,aC,aD,d,aE,aF,K int32
var aG,L,aH int32
var aI int64
_=al
N=int32(*_u8(a,uint32(l1)+8))
if N!=0{goto d
}
o= *_i32(a,uint32(l1)+12)
k= *_i32(a,uint32(l0)+24)
l=int32(*_u8(a,uint32(k)+200))
if l==219{goto g
}
if o&16==0{goto c
}
Fn35368(m,0)
a=m.M
O=m.ExcPending
if O!=0{goto e
}
P= *_i32(a,uint32(k)+40)
Q= *(*int32)(unsafe.Add(a,_consts[151]))
Fn37808(m,Q)
a=m.M
if P!=0{goto c
}
b= *_i32(a,uint32(l0)+24)
q=int32(*_u8(a,uint32(b)+200))
switch q{case 0,12:goto h
default:}
a:at= *_i32(a,uint32(l2))
if 0<at{goto d
}
au= *_i32(a,uint32(l1)+12)
F=au& -17
*_i32(a,uint32(l0)+28)=F
*_i32(a,uint32(l1)+12)=F
c:c= *_i32(a,uint32(l1)+20)
av=Fn38006(m,c,9429972)
a=m.M
if av!=0{goto i
}
H=4096
ay=Fn38006(m,c,9214977)
a=m.M
if ay!=0{d=H
goto b
}
az=Fn38006(m,c,8574409)
a=m.M
if az!=0{d=H
goto b
}
I=8192
aA=Fn38006(m,c,9286461)
a=m.M
if aA!=0{d=I
goto b
}
aB=Fn38006(m,c,8867821)
a=m.M
if aB!=0{d=I
goto b
}
J=16384
aC=Fn38006(m,c,9210835)
a=m.M
if aC!=0{d=J
goto b
}
aD=Fn38006(m,c,8559609)
a=m.M
if aD==0{goto f
}
d=J
b:aE= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aE|d
f:if l==12{goto j
}
k:K= *_i32(a,uint32(k)+224)
if K==0{goto d
}
aG=int32(*_u8(a,uint32(K)+68))
L=base.I32_extend8_s(aG+base.B2i32(l==12))
aH=int32(*_i8(a,uint32(l0)+60))
if L<=aH{goto d
}
*_u8(a,uint32(l0)+60)=uint8(L)
d:return
g:p=o& -17
*_i32(a,uint32(l0)+28)=p
*_i32(a,uint32(l1)+12)=p
goto c
e:return
h:r= *_i32(a,uint32(b)+36)
R= *_i32(a,uint32(r)+148)
if R!= -2147483638{goto a
}
S= *_i32(a,uint32(r)+84)
if S!= -2147483515{goto a
}
h= *_i32(a,uint32(b)+188)
f= *_i32(a,uint32(b)+52)
s=int32(*_u16(a,uint32(f)))
if q==0{goto l
}
v=f+s<<2
w= *_i32(a,uint32(v))
if w&67108864==0{goto a
}
X=int32(*_u16(a,uint32(h+w<<5&2097120)+20))
if X!=37{goto a
}
x= *_i32(a,uint32(v)+32)
if x&2097152==0{goto a
}
Y=int32(*_u16(a,uint32(h+x<<5&2097120)+10))
if Y!=21{goto a
}
m:i= *_i32(a,uint32(b)+196)
if i!=0{goto n
}
*_i32(a,uint32(l2))=3
return
l:t=1
u=f+s<<(uint(t)%32)
T=int32(*_u16(a,uint32(u)))
U=int32(*_u16(a,uint32(h+T<<(uint(t)%32))+20))
if U!=3877{goto a
}
V=int32(*_u16(a,uint32(u)+16))
W=int32(*_u16(a,uint32(h+V<<1)+10))
if W==3861{goto m
}
goto a
n:Z=int32(*_u8(a,uint32(b)+28))
e=Fn34278(m,i+Z<<10+80)
a=m.M
aa=m.ExcPending
if aa!=0{goto e
}
if e==0{goto o
}
ab=int32(*_u8(a,uint32(b)+28))
n=ab<<10
if n!=0{goto p
}
q: *_i32(a,uint32(e)+84)= -2147483638
*_i32(a,uint32(e)+148)= -2147483515
g=n+e
if i!=0{goto r
}
s:y=int32(*_u16(a,uint32(f)))
ad=int32(*_u8(a,uint32(b)+200))
if ad==0{goto t
}
B=f+y<<2
ah= *_i32(a,uint32(B))
ai=21
*_u16(a,uint32(g+ah<<5&2097120)+20)=uint16(ai)
aj= *_i32(a,uint32(B)+32)
C=37
D=aj<<4&1048560
u: *_u16(a,uint32(g+D<<1)+10)=uint16(C)
j=g+i
ak= *_i32(a,uint32(b)+12)
al=Fn37985(m,j,ak+4)
a=m.M
am=Fn37997(m,j)
a=m.M
E=am+j
an=int32(*(*uint16)(unsafe.Add(a,_consts[152])))
*_u16(a,uint32(E)+8)=uint16(an)
aI= *(*int64)(unsafe.Add(a,_consts[153]))
*_i64(a,uint32(E))=aI
Fn35368(m,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto e
}
ap= *_i32(a,uint32(b)+40)
if ap==0{goto v
}
ar= *(*int32)(unsafe.Add(a,_consts[151]))
Fn37808(m,ar)
a=m.M
Fn34280(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto e
}
goto c
o: *_i32(a,uint32(l2))=7
return
p:ac= *_i32(a,uint32(b)+36)
base.MemoryCopy(m,e,ac,n)
goto q
r:base.MemoryCopy(m,g,h,i)
goto s
t:z=1
A=f+y<<(uint(z)%32)
ae=int32(*_u16(a,uint32(A)))
af=3861
*_u16(a,uint32(g+ae<<(uint(z)%32))+20)=uint16(af)
ag=int32(*_u16(a,uint32(A)+16))
C=3877
D=ag
goto u
v: *_i32(a,uint32(b)+216)=j
*_i32(a,uint32(b)+192)=g
*_i32(a,uint32(b)+40)=e
aq= *(*int32)(unsafe.Add(a,_consts[151]))
Fn37808(m,aq)
a=m.M
goto c
i:G=32768
aw=Fn38006(m,c,9429953)
a=m.M
if aw!=0{d=G
goto b
}
ax=Fn38006(m,c,9429961)
a=m.M
if ax!=0{d=G
goto b
}
goto f
j:aF=3
*_u8(a,uint32(l0)+60)=uint8(aF)
goto k
}
func Fn35477(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var af,ag,ah,ai,aj,ak,al,b,d,am,A,an,t,ao,ap,B int32
var aq,o,ar,C,as,at,D,c,E,p,au,av,aw,ax,ay,az int32
var aA,F,q,aB,aC,aD,aE,aF,aG,aH,G,r,aI,aJ,aK,aL int32
var aM,aN,aO,u,H,aP,I,aQ,aR,aS,i,j,J,g,K,e int32
var L,N,v,O,P,Q,R,aT,S,aU,aV,w,T,U,V,aW int32
var W,aX,aY,k,X,f,aZ,a0,a1,a2,a3,a4,Y,Z,aa,a5 int32
var ab,x,l,a6,s,a7,a8,ac,a9,y,n,z,ba,bb,bc,h int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,ad,ae,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK int32
_,_,_,_,_,_,_,_,_,_=av,aC,aJ,aZ,bn,bs,bz,bC,bE,bG
af=m.G0
ag=m.G4
if af-ag<65536{goto o
}
ah=m.G0
m.G0=ah-32
ai= *_i32(a,uint32(l0)+24)
aj= *_i32(a,uint32(l0)+48)
if ai|aj!=0{goto c
}
ak=int32(*_u8(a,uint32(l0)+20))
if ak&1!=0{goto c
}
switch l1&6-1{case 0,2,4:goto p
case 1:goto q
case 3:goto r
case 5:goto s
default:}
c:bK=m.G0
m.G0=bK+32
return l0
o:base.Wasm_trap_unreachable()
for{}
q:Fn35479(m,l0,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto c
p:base.Wasm_trap_unreachable()
for{}
s:Fn35479(m,l0,1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto c
r:al=m.G0
b=al-432
m.G0=b
d=Fn35408(m,b+280,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
A=Fn35403(m,b+128,0,1114111)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
t=Fn35480(m,l0,A)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(t)+16)
B=base.I32_div_s(ap,int32(2))
aq=2
*_u16(a,uint32(b)+64)=uint16(aq)
*_i32(a,uint32(b)+60)=26254004
if 0<B{goto t
}
u:aa= *_i32(a,uint32(l0)+44)
if aa==0{goto v
}
a5= *_i32(a,uint32(aa)+4)
ab=base.B2i32(a5!=0)
w:if ab!=0{goto x
}
y:Fn35410(m,l0,d)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn35521(m,b+60)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn35414(m,A)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=Fn35414(m,d)
a=m.M
bH=m.ExcPending
if bH==0{m.G0=b+432
goto c
}
a:return 0
t:o=0
z:ar= *_i32(a,uint32(t)+8)
C= *_i32(a,uint32(ar+o<<3))
as= *_i32(a,uint32(t)+8)
at= *_i32(a,uint32(as+o<<3+4))
D=at-1
if C<=D{goto A
}
B:Z=o+1
if Z!=B{o=Z
goto z
}
goto u
A:c=C
C:E=0
p=Fn34908(m,c,E,E,b+124,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if p<0{goto g
}
if 32<=uint32(p){goto D
}
ax= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+24)=ax
Fn35513(m,b+60,0,b+24,p)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+16)=az
Fn35440(m,d,b+60)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g:F=0
q=Fn34912(m,c,F,F,b+124,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if q<0{goto h
}
if 32<=uint32(q){goto E
}
aE= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+24)=aE
Fn35513(m,b+60,0,b+24,q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+12)=aG
Fn35440(m,d,b+60)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
h:G=0
r=Fn34910(m,c,G,G,b+124,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if r<0{goto i
}
if 32<=uint32(r){goto F
}
aL= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+24)=aL
Fn35513(m,b+60,0,b+24,r)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+8)=aN
Fn35440(m,d,b+60)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
i:u=b+124
H=0
*_i32(a,uint32(u))=H
if uint32(c)<=55295{goto G
}
if uint32(c)<=65535{goto H
}
if 1114111<uint32(c){i=3596
goto d
}
if 919551<uint32(c){i=13540
goto d
}
aR=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[154])))
aS=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+aR<<1)+uint32(_consts[155])))
i=c&31+aS<<2
d:j=int32(*_u16(a,uint32(i<<1)+uint32(_consts[155])))
if j&8==0{goto I
}
J=int32(uint32(j)>>3)&8190
g=J+26021906
K=int32(*_i16(a,uint32(J)+uint32(_consts[156])))
e=K&65535
if K<0{goto J
}
if e&128==0{goto f
}
L=int32(*_u8(a,uint32(e&127)+uint32(_consts[157])))
N=2
if e&256!=0{goto K
}
v=g+L<<1
L:O=int32(*_u16(a,uint32(v)))
P=int32(uint32(O)>>4)&15
if P==0{goto f
}
*_i32(a,uint32(u))=v+O&15<<1+2
f=P
b:if f<0{goto j
}
if 32<=uint32(f){goto M
}
a1= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+24)=a1
Fn35513(m,b+60,0,b+24,f)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=a3
Fn35440(m,d,b+60)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
j:Y=c+1
if D+1!=Y{c=Y
goto C
}
goto B
D:av=Fn35407(m,d,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto g
E:aC=Fn35407(m,d,q)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto h
F:aJ=Fn35407(m,d,r)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto i
N:f=c^ -1
goto b
e:if k==c{goto O
}
X=H
P:f=X^k
goto b
G:aP=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[155])))
i=c&31+aP<<2
goto d
H:if uint32(c)<56320{goto Q
}
I=0
R:aQ=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+I)+uint32(_consts[155])))
i=c&31+aQ<<2
goto d
Q:I=640
goto R
I:if j&2==0{k=c
goto e
}
k=c+base.I32_extend16_s(j)>>7
goto e
f:if e&512!=0{goto S
}
if j&2==0{goto k
}
if e&16==0{goto k
}
Q=int32(*_u8(a,uint32(e&15)+uint32(_consts[157])))
R=0
if e&256==R{goto T
}
S=g+Q<<2
aU=int32(*_u16(a,uint32(S)))
aV=int32(*_u16(a,uint32(S)+2))
w=aU<<16|aV
U:if e&1024!=0{goto V
}
T=w
W:f=T+c
goto b
J:if c==73{goto X
}
if c!=304{goto f
}
*_i32(a,uint32(u))=26020256
f=2
goto b
X:f=105
goto b
K:v=g+L<<(uint(N)%32)+N
goto L
S:f=c^ -1
goto b
k:if e&2!=0{goto Y
}
if e&1==0{goto N
}
U=0
Z:V=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(U)%32))^int64(int32(-1)))&e)+uint32(_consts[157])))
if e&256==0{goto aa
}
W=g+V<<2
aX=int32(*_u16(a,uint32(W)))
aY=int32(*_u16(a,uint32(W)+2))
k=aX<<16|aY
goto e
T:aT=int32(*_u16(a,uint32(g+Q<<1)))
w=aT
goto U
V:T=R-w
goto W
Y:U=1
goto Z
aa:aW=int32(*_u16(a,uint32(g+V<<1)))
k=aW
goto e
O:X= -1
goto P
M:aZ=Fn35407(m,d,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto j
v:ab=0
goto w
x:x=0
l=Fn34401(m,b+24,9844351,x,x,x)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b)+20)=0
s=Fn34207(m,l,b+20)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(b)+20)
if 0<a8{goto l
}
ac= *_i32(a,uint32(l0)+44)
a9= *_i32(a,uint32(ac)+4)
if a9<=0{goto l
}
y=ac
n=0
ab:z=0
if n<z{h=z
goto m
}
ba= *_i32(a,uint32(y)+4)
if ba<=n{h=z
goto m
}
bb= *_i32(a,uint32(y)+12)
bc= *_i32(a,uint32(bb+n<<2))
h=bc
m:bd=Fn35527(m,b+60,h)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn35578(m,bd,l)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn35440(m,d,b+60)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn35527(m,b+60,h)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn35582(m,bh,s,l,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn35440(m,d,b+60)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn35527(m,b+60,h)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn35579(m,bl,l)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn35440(m,d,b+60)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn35527(m,b+60,h)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=Fn35575(m,bq)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn35440(m,d,b+60)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ad=n+1
ae= *_i32(a,uint32(l0)+44)
bv= *_i32(a,uint32(ae)+4)
if ad<bv{y=ae
n=ad
goto ab
}
l:if s!=0{goto ac
}
n:bz=Fn34397(m,l)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto y
ac:bw= *_i32(a,uint32(s))
bx= *_i32(a,uint32(bw)+4)
m.T0[bx].(func(*base.Module,int32))(m,s)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto n
goto n
}
func Fn35768(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,l,t,E,e,u,n,v,b,o,g,w,x,p,h,F int32
var y,q,z,G,i,A,B,c,j,H,k,C,I,r,D,d int32
var J,K,f int32
s=0
if l2==s{goto e
}
if l3< -1{goto f
}
if l0==0{goto g
}
if l1< -1{goto h
}
if l3<0{goto i
}
e=l3
j:if e==0{goto k
}
u=1
n=e<<(uint(u)%32)
v=n-2
b=int32(*_u16(a,uint32(l2+v)))
o=e-u
if o!=0{goto c
}
if b&-2048==55296{goto c
}
if l1<0{goto l
}
if l1==0{goto m
}
h=l1<<1
n:F=int32(*_u16(a,uint32(l0-2+h)))
if F==b{goto o
}
y=h-2
if y!=0{h=y
goto n
}
return 0
e:return l0
f:return l0
g:return 0
h:return 0
i:l=s
p:t=l+2
E=int32(*_u16(a,uint32(l2+l)))
if E!=0{l=t
goto p
}
e=(t-2)>>1
goto j
k:return l0
a:return f
o:f=l0+h-2
goto a
c:if l1<0{goto q
}
i=l1
r:if i<e{goto s
}
if i==o{goto t
}
A=1
B=l0+i<<(uint(A)%32)
c=B
u:j=c-2
H=int32(*_u16(a,uint32(j)))
if H!=b{goto b
}
if v!=0{goto v
}
D=b
d=j
w:if l0==d{goto d
}
if D&64512!=56320{goto d
}
J=int32(*_u16(a,uint32(d-2)))
if J&64512==55296{goto b
}
d:if c==B{f=d
goto a
}
if b&64512!=55296{f=d
goto a
}
K=int32(*_u16(a,uint32(c)))
if K&64512!=56320{f=d
goto a
}
b:if j!=l0+o<<(uint(A)%32){c=j
goto u
}
return 0
l:g=l0
w=0
x:x=int32(*_u16(a,uint32(g)))
if x==b{goto y
}
p=w
z:if x!=0{g=g+2
w=p
goto x
}
f=p
goto a
y:p=g
goto z
m:return 0
q:q=0
A:z=q+2
G=int32(*_u16(a,uint32(l0+q)))
if G!=0{q=z
goto A
}
i=(z-2)>>1
goto r
s:return 0
t:return 0
v:k=0
B:C=int32(*_u16(a,uint32(c+k-4)))
I=int32(*_u16(a,uint32(k+(l2+n-4))))
if C!=I{goto b
}
r=k-2
if 2-n!=r{k=r
goto B
}
D=C
d=c+r-2
goto w
}
func Fn35944(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bX,c,bY,bZ,b,b0,e,a6,a7,b1,t,b2,a8,f,aF,b3 int32
var a9,ba,bb,b4,Y,aG,bc,bd,Z,B,u,C,aa,be,bf,aH int32
var aI,ab,D,ac,l,b5,g,b6,bg,aJ,bh,bi,ad,E,v,F int32
var ae,bj,bk,aK,aL,af,G,ag,n,bl,aM,bm,ah,aN,bn,bo int32
var ai,aO,bp,bq,br,bs,bt,aP,b7,aQ,bu,bv,aj,H,w,I int32
var ak,bw,bx,aR,aS,al,J,am,o,h,aT,an,ao,by,bz,bA int32
var K,i,b8,b9,ca,cb,cc,bB,aU,bC,bD,ap,L,x,N,aq int32
var bE,bF,aV,aW,ar,O,as,p,bG,P,Q,R,at,cd,aX,au int32
var j,bH,aY,bI,y,bJ,aZ,av,aw,bK,q,ce,cf,a0,bL,bM int32
var ax,S,z,T,ay,bN,bO,a1,a2,az,U,aA,r,cg,ch,ci int32
var cj,ck,cl,cm,cn,co,cp,bP,V,W,X,aB,cq,a3,aC,k int32
var bQ,a4,bR,A,bS,a5,aD,aE,bT,s,cr,cs,ct,cu,d,cv int32
var bU,bV,bW int32
bX=m.G0
c=bX-112
m.G0=c
bY=int32(*(*uint8)(unsafe.Add(a,_consts[158])))
if bY&1!=0{goto ad
}
ae:b=Fn36095(m,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
if b!=0{goto af
}
bW= -1
ag:m.G0=c+112
return bW
ad: *_i32(a,uint32(c)+96)=l1
Fn36001(m,1,9830092,c+96)
a=m.M
bZ=m.ExcPending
if bZ==0{goto ae
}
b:return 0
af:e= -1
a6=61
a7=Fn37989(m,b,a6)
a=m.M
b1=int32(*_u8(a,uint32(a7)))
if b1==a6{goto ah
}
t=0
ai:if t==0{d=e
goto a
}
b2=0
*_u8(a,uint32(t))=uint8(b2)
a8=1
f=t+a8
aF=t-a8
b3=int32(*_i8(a,uint32(aF)))
switch base.I32_rotl(b3-58,int32(31)){case 0:goto aj
case 1:aP=166
goto r
case 2:goto ak
default:case 34:goto al
}
aQ=0
bu=int32(*_u8(a,uint32(b)))
if uint32((bu&223-65)&255)<=25{goto am
}
if 9<uint32((bu-48)&255){goto an
}
w=1
I=aQ
E:ak=int32(*_u8(a,uint32(b+w)))
if ak==0{goto ao
}
if ak==59{goto ap
}
if uint32((ak-48)&255)<10{goto aq
}
if I!=0{am=aQ
goto m
}
if ak!=46{am=aQ
goto m
}
bw=1
w=w+bw
I=bw
goto E
a:Fn36083(m,b,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto b
}
bU= -1
if d==bU{goto ar
}
bV=0
as:bW=bV
goto ag
ah:t=a7
goto ai
j: *_i32(a,uint32(c)+80)=169
ci=Fn36067(m,l0,8390835,c+80)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
if ci== -1{d=e
goto a
}
ck=int32(*_u8(a,uint32(g)))
if ck!=0{goto at
}
au:cn=int32(*_u8(a,uint32(b)))
if cn!=0{goto av
}
aw:bP=0
V=bP
W=bP
ax:X= -1
aB=int32(*_u8(a,uint32(f+V)))
if aB!=92{goto ay
}
a3=V+1
aC=int32(*_u8(a,uint32(f+a3)))
if aC==0{s=X
goto h
}
k=base.I32_extend8_s(aC)
bQ=k-48
if uint32(bQ)<10{a4=bQ
goto F
}
if uint32(k-65)<=5{goto az
}
if k<87{goto G
}
if 5<uint32(k-97){goto G
}
a4=k-87
F:bR=V+2
A=int32(*_i8(a,uint32(f+bR)))
bS=A-48
if uint32(bS)<10{a5=bS
goto H
}
if uint32(A-65)<=5{goto aA
}
if A<87{s=X
goto h
}
if uint32(A-103)<4294967290{s=X
goto h
}
a5=A-87
H:aD=a5+a4<<4
aE=bR
s: *_u8(a,uint32(f+W))=uint8(aD)
bT=1
V=aE+bT
W=W+bT
goto ax
aB:a0=0
bL=int32(*_u8(a,uint32(b)))
if uint32((bL&223-65)&255)<=25{goto aC
}
if 9<uint32((bL-48)&255){goto aD
}
z=1
T=a0
I:ay=int32(*_u8(a,uint32(b+z)))
if ay==0{goto aE
}
if ay==59{goto aF
}
if uint32((ay-48)&255)<10{goto aG
}
if T!=0{aA=a0
goto n
}
if ay!=46{aA=a0
goto n
}
bN=1
z=z+bN
T=bN
goto I
J:aU=0
bC=int32(*_u8(a,uint32(b)))
if uint32((bC&223-65)&255)<=25{goto aH
}
if 9<uint32((bC-48)&255){goto aI
}
x=1
N=aU
K:aq=int32(*_u8(a,uint32(b+x)))
if aq==0{goto aJ
}
if aq==59{goto aK
}
if uint32((aq-48)&255)<10{goto aL
}
if N!=0{as=aU
goto o
}
if aq!=46{as=aU
goto o
}
bE=1
x=x+bE
N=bE
goto K
r:b7=0
*_u8(a,uint32(aF))=uint8(b7)
bB=aP
goto J
ak:aP=165
goto r
aj:a9=0
*_u8(a,uint32(aF))=uint8(a9)
ba=58
bb=Fn37989(m,b,ba)
a=m.M
b4=int32(*_u8(a,uint32(bb)))
if b4==ba{goto aM
}
Y=a9
aN:if Y==0{goto aO
}
b5=0
*_u8(a,uint32(Y))=uint8(b5)
g=Y+1
aP:b6=int32(*_u8(a,uint32(b)))
if b6==0{goto aQ
}
aJ=0
bh=int32(*_u8(a,uint32(b)))
if uint32((bh&223-65)&255)<=25{goto aR
}
if 9<uint32((bh-48)&255){goto aS
}
v=1
F=aJ
L:ae=int32(*_u8(a,uint32(b+v)))
if ae==0{goto aT
}
if ae==59{goto aU
}
if uint32((ae-48)&255)<10{goto aV
}
if F!=0{ag=aJ
goto p
}
if ae!=46{ag=aJ
goto p
}
bj=1
v=v+bj
F=bj
goto L
al:aP=168
goto r
aM:Y=bb
goto aN
aO:aG=0
bc=int32(*_u8(a,uint32(b)))
if uint32((bc&223-65)&255)<=25{goto aW
}
if 9<uint32((bc-48)&255){goto aX
}
u=1
C=aG
M:aa=int32(*_u8(a,uint32(b+u)))
if aa==0{goto aY
}
if aa==59{goto aZ
}
if uint32((aa-48)&255)<10{goto a0
}
if C!=0{ac=aG
goto q
}
if aa!=46{ac=aG
goto q
}
be=1
u=u+be
C=be
goto M
c:if l!=0{g=9844351
goto aP
}
d=e
goto a
q:l=ac
goto c
aY:ac=base.B2i32(C==0)
goto q
N:aH=b+bf
a1:aI=int32(*_u8(a,uint32(aH)+1))
if uint32((aI&223-65)&255)<26{goto t
}
if aI==45{goto t
}
if uint32((aI-48)&255)<=9{goto t
}
l=0
goto c
aW:bd=1
Z=bd
a2:B=int32(*_u8(a,uint32(b+Z)))
if B==0{ac=bd
goto q
}
if B==59{bf=Z
goto N
}
if uint32((B&223-65)&255)<26{goto O
}
if B==45{goto O
}
if!(uint32((B-48)&255)<=9){l=0
goto c
}
O:Z=Z+1
goto a2
aX:l=0
goto c
aZ:if C==0{bf=u
goto N
}
l=0
goto c
a0:u=u+1
C=0
goto M
t:ab=aH+2
a3:D=int32(*_u8(a,uint32(ab)))
if D==0{goto a4
}
if D==59{aH=ab
goto a1
}
if uint32((D&223-65)&255)<26{goto u
}
if D==45{goto u
}
if uint32((D-48)&255)<=9{goto u
}
l=0
goto c
a4:l=1
goto c
u:ab=ab+1
goto a3
P:if uint32((aM&223-65)&255)<=25{goto a5
}
if 9<uint32((aM-48)&255){d=e
goto a
}
bo=int32(*_u8(a,uint32(g)+1))
if bo==0{goto j
}
ai=g+2
aO=bo
bp=0
a6:bq=(aO-58)&255
if uint32(bq)<=245{goto a7
}
bs=int32(*_u8(a,uint32(ai)))
if bs==0{goto j
}
bt=bs
a8:ai=ai+1
aO=bt
bp=base.B2i32(uint32(bq)<246)
goto a6
aQ:bg=int32(*_u8(a,uint32(g)))
if bg!=0{aM=bg
goto P
}
d=e
goto a
d:if n==0{d=e
goto a
}
bl=int32(*_u8(a,uint32(g)))
if bl==0{goto j
}
aM=bl
goto P
p:n=ag
goto d
aT:ag=base.B2i32(F==0)
goto p
Q:aK=b+bk
a9:aL=int32(*_u8(a,uint32(aK)+1))
if uint32((aL&223-65)&255)<26{goto v
}
if aL==45{goto v
}
if uint32((aL-48)&255)<=9{goto v
}
n=0
goto d
aR:bi=1
ad=bi
ba:E=int32(*_u8(a,uint32(b+ad)))
if E==0{ag=bi
goto p
}
if E==59{bk=ad
goto Q
}
if uint32((E&223-65)&255)<26{goto R
}
if E==45{goto R
}
if!(uint32((E-48)&255)<=9){n=0
goto d
}
R:ad=ad+1
goto ba
aS:n=0
goto d
aU:if F==0{bk=v
goto Q
}
n=0
goto d
aV:v=v+1
F=0
goto L
v:af=aK+2
bb:G=int32(*_u8(a,uint32(af)))
if G==0{goto bc
}
if G==59{aK=af
goto a9
}
if uint32((G&223-65)&255)<26{goto w
}
if G==45{goto w
}
if uint32((G-48)&255)<=9{goto w
}
n=0
goto d
bc:n=1
goto d
w:af=af+1
goto bb
a5:bm=int32(*_u8(a,uint32(g)+1))
if bm==0{goto j
}
ah=bm
aN=g+2
bd:if uint32((ah&223-65)&255)<26{goto S
}
if ah&255==45{goto S
}
if 9<uint32((ah-48)&255){d=e
goto a
}
S:bn=int32(*_u8(a,uint32(aN)))
if bn!=0{ah=bn
aN=aN+1
goto bd
}
goto j
a7:if bp|base.B2i32(aO&255!=46)!=0{d=e
goto a
}
br=int32(*_u8(a,uint32(ai)))
if br==0{d=e
goto a
}
bt=br
goto a8
e:if o==0{d=e
goto a
}
h=f
be:aT=int32(*_u8(a,uint32(h)))
if aT!=92{goto bf
}
an=0
ao=int32(*_u8(a,uint32(h)+1))
if ao==an{i=an
goto k
}
by=h+1
if uint32((ao-48)&255)<10{goto T
}
switch ao-40{case 0,1,2,52:K=by
goto l
default:i=an
case 25,26,27,28,29,30,57,58,59,60,61,62:goto T
}
k:if i==0{d=e
goto a
}
b8=int32(*_u8(a,uint32(i)))
if b8==0{goto bg
}
b9=int32(*_u8(a,uint32(f)))
if b9==42{goto bh
}
bi:cb=Fn35942(m,l0,b,f,i)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
d=cb
goto a
m:o=am
goto e
ao:am=base.B2i32(I==0)
goto m
U:aR=b+bx
bj:aS=int32(*_u8(a,uint32(aR)+1))
if uint32((aS&223-65)&255)<26{goto x
}
if aS==45{goto x
}
if uint32((aS-48)&255)<=9{goto x
}
o=0
goto e
am:bv=1
aj=bv
bk:H=int32(*_u8(a,uint32(b+aj)))
if H==0{am=bv
goto m
}
if H==59{bx=aj
goto U
}
if uint32((H&223-65)&255)<26{goto V
}
if H==45{goto V
}
if!(uint32((H-48)&255)<=9){o=0
goto e
}
V:aj=aj+1
goto bk
an:o=0
goto e
ap:if I==0{bx=w
goto U
}
o=0
goto e
aq:w=w+1
I=0
goto E
x:al=aR+2
bl:J=int32(*_u8(a,uint32(al)))
if J==0{goto bm
}
if J==59{aR=al
goto bj
}
if uint32((J&223-65)&255)<26{goto y
}
if J==45{goto y
}
if uint32((J-48)&255)<=9{goto y
}
o=0
goto e
bm:o=1
goto e
y:al=al+1
goto bl
bn:i=0
goto k
l:h=K+1
goto be
bf:switch aT-40{case 0,1:goto bn
case 2:i=h
goto k
default:}
if aT!=0{K=h
goto l
}
i=h
goto k
T:bz=h+2
bA=int32(*_u8(a,uint32(h)+2))
if uint32((bA-48)&255)<10{K=bz
goto l
}
switch bA&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:K=bz
goto l
default:}
if ao!=92{i=an
goto k
}
K=by
goto l
bg:bB=163
goto J
bh:ca=int32(*_u8(a,uint32(t)+2))
if ca==0{goto aB
}
goto bi
f:if p==0{d=e
goto a
}
bG=0
P=bG
Q=bG
bo:R= -1
at=int32(*_u8(a,uint32(f+P)))
if at!=92{goto bp
}
aX=P+1
au=int32(*_u8(a,uint32(f+aX)))
if au==0{q=R
goto i
}
j=base.I32_extend8_s(au)
bH=j-48
if uint32(bH)<10{aY=bH
goto W
}
if uint32(j-65)<=5{goto bq
}
if j<87{goto X
}
if 5<uint32(j-97){goto X
}
aY=j-87
W:bI=P+2
y=int32(*_i8(a,uint32(f+bI)))
bJ=y-48
if uint32(bJ)<10{aZ=bJ
goto Y
}
if uint32(y-65)<=5{goto br
}
if y<87{q=R
goto i
}
if uint32(y-103)<4294967290{q=R
goto i
}
aZ=y-87
Y:av=aZ+aY<<4
aw=bI
z: *_u8(a,uint32(f+Q))=uint8(av)
bK=1
P=aw+bK
Q=Q+bK
goto bo
o:p=as
goto f
aJ:as=base.B2i32(N==0)
goto o
Z:aV=b+bF
bs:aW=int32(*_u8(a,uint32(aV)+1))
if uint32((aW&223-65)&255)<26{goto A
}
if aW==45{goto A
}
if uint32((aW-48)&255)<=9{goto A
}
p=0
goto f
aH:bD=1
ap=bD
bt:L=int32(*_u8(a,uint32(b+ap)))
if L==0{as=bD
goto o
}
if L==59{bF=ap
goto Z
}
if uint32((L&223-65)&255)<26{goto aa
}
if L==45{goto aa
}
if!(uint32((L-48)&255)<=9){p=0
goto f
}
aa:ap=ap+1
goto bt
aI:p=0
goto f
aK:if N==0{bF=x
goto Z
}
p=0
goto f
aL:x=x+1
N=0
goto K
A:ar=aV+2
bu:O=int32(*_u8(a,uint32(ar)))
if O==0{goto bv
}
if O==59{aV=ar
goto bs
}
if uint32((O&223-65)&255)<26{goto B
}
if O==45{goto B
}
if uint32((O-48)&255)<=9{goto B
}
p=0
goto f
bv:p=1
goto f
B:ar=ar+1
goto bu
bw:if q<0{d=e
goto a
}
*_i32(a,uint32(c)+12)=q
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=bB
ce=Fn36067(m,l0,8390497,c)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
d=ce
goto a
i:goto bw
bp:if uint32(at-40)<3{q=R
goto i
}
if at!=0{av=at
aw=P
goto z
}
cd=0
*_u8(a,uint32(f+Q))=uint8(cd)
q=Q
goto i
X:if uint32(au-40)<3{goto bx
}
if au!=92{q=R
goto i
}
av=j
aw=aX
goto z
bq:aY=j-55
goto W
br:aZ=y-55
goto Y
bx:av=j
aw=aX
goto z
g:if r==0{d=e
goto a
}
*_i32(a,uint32(c)+20)=b
*_i32(a,uint32(c)+16)=135
cg=Fn36067(m,l0,8543613,c+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
d=cg
goto a
n:r=aA
goto g
aE:aA=base.B2i32(T==0)
goto n
ab:a1=b+bO
by:a2=int32(*_u8(a,uint32(a1)+1))
if uint32((a2&223-65)&255)<26{goto C
}
if a2==45{goto C
}
if uint32((a2-48)&255)<=9{goto C
}
r=0
goto g
aC:bM=1
ax=bM
bz:S=int32(*_u8(a,uint32(b+ax)))
if S==0{aA=bM
goto n
}
if S==59{bO=ax
goto ab
}
if uint32((S&223-65)&255)<26{goto ac
}
if S==45{goto ac
}
if!(uint32((S-48)&255)<=9){r=0
goto g
}
ac:ax=ax+1
goto bz
aD:r=0
goto g
aF:if T==0{bO=z
goto ab
}
r=0
goto g
aG:z=z+1
T=0
goto I
C:az=a1+2
bA:U=int32(*_u8(a,uint32(az)))
if U==0{goto bB
}
if U==59{a1=az
goto by
}
if uint32((U&223-65)&255)<26{goto D
}
if U==45{goto D
}
if uint32((U-48)&255)<=9{goto D
}
r=0
goto g
bB:r=1
goto g
D:az=az+1
goto bA
at: *_i32(a,uint32(c)+68)=g
*_i32(a,uint32(c)+64)=129
cl=Fn36067(m,l0,8543613,c- -64)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
if cl== -1{d=e
goto a
}
goto au
av: *_i32(a,uint32(c)+52)=b
*_i32(a,uint32(c)+48)=130
co=Fn36067(m,l0,8543613,c+48)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if co== -1{d=e
goto a
}
goto aw
bC:if s<0{d=e
goto a
}
*_i32(a,uint32(c)+40)=s
*_i32(a,uint32(c)+36)=f
*_i32(a,uint32(c)+32)=131
cr=Fn36067(m,l0,8697706,c+32)
a=m.M
cs=m.ExcPending
if cs!=0{goto b
}
if cr== -1{d=e
goto a
}
ct=Fn36067(m,l0,8390571,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
d=ct
goto a
h:goto bC
ay:if uint32(aB-40)<3{s=X
goto h
}
if aB!=0{aD=aB
aE=V
goto s
}
cq=0
*_u8(a,uint32(f+W))=uint8(cq)
s=W
goto h
G:if uint32(aC-40)<3{goto bD
}
if aC!=92{s=X
goto h
}
aD=k
aE=a3
goto s
az:a4=k-55
goto F
aA:a5=A-55
goto H
bD:aD=k
aE=a3
goto s
ar:bV=bU
goto as
}
func Fn36823(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,t,Q,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var aM,c,aN,d,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,J,ag,K,q,r,ah,ai,L,j,k,N,e,s int32
var aj,ak,l,h,a3,a4,n,al,am,a5,O,o,f,P,an,ao int32
var p int32
var i,ap,aq,ar,as,at,au,g,av,aw int64
if uint32(l1)<16{goto k
}
b=l0
t=11
Q=l1
l:if t!=11{goto m
}
i= *_i64(a,uint32(b)+8)
ap=48
R=base.I32_wrap_i64(int64(uint64(i)>>(uint(ap)%64)))
aq=40
S=base.I32_wrap_i64(int64(uint64(i)>>(uint(aq)%64)))
ar=32
T=base.I32_wrap_i64(int64(uint64(i)>>(uint(ar)%64)))
as=24
U=base.I32_wrap_i64(int64(uint64(i)>>(uint(as)%64)))
at=16
V=base.I32_wrap_i64(int64(uint64(i)>>(uint(at)%64)))
au=8
W=base.I32_wrap_i64(int64(uint64(i)>>(uint(au)%64)))
g= *_i64(a,uint32(b))
X=base.I32_wrap_i64(int64(uint64(g)>>56))
Y=base.I32_wrap_i64(int64(uint64(g)>>(uint(ap)%64)))
Z=base.I32_wrap_i64(int64(uint64(g)>>(uint(aq)%64)))
aa=base.I32_wrap_i64(int64(uint64(g)>>(uint(ar)%64)))
ab=base.I32_wrap_i64(int64(uint64(g)>>(uint(as)%64)))
ac=base.I32_wrap_i64(int64(uint64(g)>>(uint(at)%64)))
ad=base.I32_wrap_i64(int64(uint64(g)>>(uint(au)%64)))
ae=base.I32_wrap_i64(i)
af=base.I32_wrap_i64(g)
if(g|i)&-9187201950435737472!=0{u=S
v=R
w=T
x=U
y=V
z=W
A=ae
B=X
C=Y
D=Z
E=aa
F=ab
G=ac
H=ad
I=af
goto f
}
av=9187201950435737471
aw= -9187201950435737472
if(g+av)&(i+av)&aw==aw{J=11
goto n
}
u=S
v=R
w=T
x=U
y=V
z=W
A=ae
B=X
C=Y
D=Z
E=aa
F=ab
G=ac
H=ad
I=af
f:aM=int32(*_u8(a,uint32(b)+15))
c=2
aN= *_i32(a,uint32(aM<<(uint(c)%32))+uint32(_consts[159]))
d=255
aO= *_i32(a,uint32(v&d<<(uint(c)%32))+uint32(_consts[159]))
aP= *_i32(a,uint32(u&d<<(uint(c)%32))+uint32(_consts[159]))
aQ= *_i32(a,uint32(w&d<<(uint(c)%32))+uint32(_consts[159]))
aR= *_i32(a,uint32(x&d<<(uint(c)%32))+uint32(_consts[159]))
aS= *_i32(a,uint32(y&d<<(uint(c)%32))+uint32(_consts[159]))
aT= *_i32(a,uint32(z&d<<(uint(c)%32))+uint32(_consts[159]))
aU= *_i32(a,uint32(A&d<<(uint(c)%32))+uint32(_consts[159]))
aV= *_i32(a,uint32(B<<(uint(c)%32))+uint32(_consts[159]))
aW= *_i32(a,uint32(C&d<<(uint(c)%32))+uint32(_consts[159]))
aX= *_i32(a,uint32(D&d<<(uint(c)%32))+uint32(_consts[159]))
aY= *_i32(a,uint32(E&d<<(uint(c)%32))+uint32(_consts[159]))
aZ= *_i32(a,uint32(F&d<<(uint(c)%32))+uint32(_consts[159]))
a0= *_i32(a,uint32(G&d<<(uint(c)%32))+uint32(_consts[159]))
a1= *_i32(a,uint32(H&d<<(uint(c)%32))+uint32(_consts[159]))
a2= *_i32(a,uint32(I&d<<(uint(c)%32))+uint32(_consts[159]))
J=int32(uint32(aN)>>(uint(int32(uint32(aO)>>(uint(int32(uint32(aP)>>(uint(int32(uint32(aQ)>>(uint(int32(uint32(aR)>>(uint(int32(uint32(aS)>>(uint(int32(uint32(aT)>>(uint(int32(uint32(aU)>>(uint(int32(uint32(aV)>>(uint(int32(uint32(aW)>>(uint(int32(uint32(aX)>>(uint(int32(uint32(aY)>>(uint(int32(uint32(aZ)>>(uint(int32(uint32(a0)>>(uint(int32(uint32(a1)>>(uint(int32(uint32(a2)>>(uint(t)%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32))&31
n:ag=16
K=b+ag
q=Q-ag
if 15<uint32(q){b=K
t=J
Q=q
goto l
}
switch J{case 0:j=l1
k=l0
goto c
default:case 11:goto o
}
r= -1
p:ah=K+r
ai=int32(*_i8(a,uint32(ah)))
L=ai&255
if ai<0{goto q
}
r:r=r-1
goto p
c:if j<=0{p=k
goto d
}
N=j
e=k
s:s=int32(*_u8(a,uint32(e)))
aj=base.I32_extend8_s(s)
if 0<=aj{goto t
}
if s&224==192{l=2
goto g
}
if s&240==224{l=3
goto g
}
if s&248==240{goto u
}
ak=1
v:l=ak
g:if uint32(N)<uint32(l){p=e
goto d
}
h=0
switch l-1{case 0:goto w
case 1:goto h
case 2:goto i
case 3:goto x
default:f=h
}
a:if f==0{p=e
goto d
}
P=l
y:an=P+e
ao=N-P
if 0<ao{N=ao
e=an
goto s
}
p=an
d:return p-l0
k:j=l1
k=l0
goto c
m:ax=int32(*_u8(a,uint32(b)+14))
ay=int32(*_u8(a,uint32(b)+13))
az=int32(*_u8(a,uint32(b)+12))
aA=int32(*_u8(a,uint32(b)+11))
aB=int32(*_u8(a,uint32(b)+10))
aC=int32(*_u8(a,uint32(b)+9))
aD=int32(*_u8(a,uint32(b)+8))
aE=int32(*_u8(a,uint32(b)+7))
aF=int32(*_u8(a,uint32(b)+6))
aG=int32(*_u8(a,uint32(b)+5))
aH=int32(*_u8(a,uint32(b)+4))
aI=int32(*_u8(a,uint32(b)+3))
aJ=int32(*_u8(a,uint32(b)+2))
aK=int32(*_u8(a,uint32(b)+1))
aL=int32(*_u8(a,uint32(b)))
u=ay
v=ax
w=az
x=aA
y=aB
z=aC
A=aD
B=aE
C=aF
D=aG
E=aH
F=aI
G=aJ
H=aK
I=aL
goto f
e:j=q-r
k=ah
goto c
o:j=q
k=K
goto c
q:if L&248==240{goto e
}
if L&224==192{goto e
}
if L&240==224{goto e
}
goto r
t:if aj!=0{P=1
goto y
}
p=e
goto d
u:ak=4
goto v
b:f=base.B2i32(uint32(o&255)<245)
goto a
j:if base.I32_extend8_s(O)< -62{f=h
goto a
}
o=O
goto b
w:a5=int32(*_u8(a,uint32(e)))
O=a5
goto j
h:n=int32(*_i8(a,uint32(e)+1))
al=int32(*_u8(a,uint32(e)))
switch al-224{case 0:goto z
default:case 13:goto A
case 16:goto B
case 20:goto C
}
if n<= -65{O=al
goto j
}
f=h
goto a
i:a4=int32(*_i8(a,uint32(e)+2))
if-65<a4{f=h
goto a
}
goto h
x:a3=int32(*_i8(a,uint32(e)+3))
if-65<a3{f=h
goto a
}
goto i
C:if-113<n{f=h
goto a
}
o=244
goto b
B:if uint32((n- -64)&255)<208{f=h
goto a
}
o=240
goto b
A:if-97<n{f=h
goto a
}
o=237
goto b
z:am=224
if uint32(am)<=uint32((n- -64)&255){o=am
goto b
}
f=h
goto a
}
func Fn36972(m*base.Module,l0 int32,l1 int32){a:=m.M
var an2,b,zN,b6,zO,zP,rz,zQ,rA,zR,zS,zT,zU,rB,rC,zV int32
var b7,zW,zX,rD,zY,rE,zZ,z0,z1,z2,rF,rG,z3,z4,z5,z6 int32
var b8,z7,z8,z9,Aa,Ab,rH,Ac,Ad,rI,Ae,Af,Ag,Ah,Ai,Aj int32
var rJ,Ak,rK,rL,pI,Al,Am,An,b9,Ao,Ap,Aq,Ar,As,rM,At int32
var Au,rN,Av,Aw,Ax,Ay,Az,AA,rO,AB,rP,rQ,AC,AD,ca,AE int32
var AF,rR,AG,rS,AH,AI,AJ,AK,rT,rU,AL,AM,AN,AO,cb,AP int32
var AQ,AR,AS,AT,rV,AU,AV,rW,AW,AX,AY,AZ,A0,A1,rX,A2 int32
var rY,A3,A4,A5,A6,cc,A7,A8,A9,Ba,Bb,rZ,Bc,Bd,r0,Be int32
var Bf,Bg,Bh,Bi,Bj,r1,Bk,r2,Bl,Bm,Bn,Bo,cd,Bp,Bq,Br int32
var Bs,Bt,r3,Bu,Bv,r4,Bw,Bx,By,Bz,BA,BB,r5,BC,r6,BD int32
var BE,BF,BG,ce,BH,BI,BJ,BK,BL,r7,BM,BN,r8,BO,BP,BQ int32
var BR,BS,BT,r9,BU,sa,sb,BV,BW,cf,BX,BY,sc,BZ,sd,B0 int32
var B1,B2,B3,se,sf,B4,B5,B6,B7,cg,B8,B9,Ca,Cb,Cc,sg int32
var Cd,Ce,sh,Cf,Cg,Ch,Ci,Cj,Ck,si,Cl,sj,Cm,Cn,Co,Cp int32
var ch,Cq,Cr,Cs,Ct,Cu,sk,Cv,Cw,sl,Cx,Cy,Cz,CA,CB,CC int32
var sm,CD,sn,CE,CF,CG,CH,ci,CI,CJ,CK,CL,CM,so,CN,CO int32
var sp,CP,CQ,CR,CS,CT,CU,sq,CV,sr,CW,CX,CY,CZ,cj,C0 int32
var C1,C2,C3,C4,ss,C5,C6,st,C7,C8,C9,Da,Db,Dc,su,Dd int32
var sv,De,Df,Dg,Dh,ck,Di,Dj,Dk,Dl,Dm,sw,Dn,Do,sx,Dp int32
var Dq,Dr,Ds,Dt,Du,sy,Dv,sz,Dw,Dx,Dy,Dz,cl,DA,DB,DC int32
var DD,DE,sA,DF,DG,sB,DH,DI,DJ,DK,DL,DM,sC,DN,sD,DO int32
var DP,DQ,DR,cm,DS,DT,DU,DV,DW,sE,DX,DY,sF,DZ,D0,D1 int32
var D2,D3,D4,sG,D5,sH,D6,D7,D8,D9,cn,Ea,Eb,Ec,Ed,Ee int32
var sI,Ef,Eg,sJ,Eh,Ei,Ej,Ek,El,Em,sK,En,sL,Eo,Ep,Eq int32
var Er,co,Es,Et,Eu,Ev,Ew,sM,Ex,Ey,sN,Ez,EA,EB,EC,ED int32
var EE,sO,EF,sP,sQ,EG,cp,EH,EI,sR,EJ,sS,EK,EL,EM,EN int32
var sT,sU,EO,EP,EQ,cq,ER,ES,ET,EU,EV,sV,EW,EX,sW,EY int32
var EZ,E0,E1,E2,E3,sX,E4,sY,E5,E6,E7,cr,E8,E9,Fa,Fb int32
var Fc,sZ,Fd,Fe,s0,Ff,Fg,Fh,Fi,Fj,Fk,s1,Fl,s2,Fm,Fn int32
var Fo,cs,Fp,Fq,Fr,Fs,Ft,s3,Fu,Fv,s4,Fw,Fx,Fy,Fz,FA int32
var FB,s5,FC,s6,FD,FE,FF,ct,FG,FH,FI,FJ,FK,s7,FL,FM int32
var s8,FN,FO,FP,FQ,FR,FS,s9,FT,ta,FU,FV,FW,cu,FX,FY int32
var FZ,F0,F1,tb,F2,F3,tc,F4,F5,F6,F7,F8,F9,td,Ga,te int32
var Gb,Gc,Gd,cv,Ge,Gf,Gg,Gh,Gi,tf,Gj,Gk,tg,Gl,Gm,Gn int32
var Go,Gp,Gq,th,Gr,ti,Gs,Gt,Gu,cw,Gv,Gw,Gx,Gy,Gz,tj int32
var GA,GB,tk,GC,GD,GE,GF,GG,GH,tl,GI,tm,GJ,GK,GL,cx int32
var GM,GN,GO,GP,GQ,tn,GR,GS,to,GT,GU,GV,GW,GX,GY,tp int32
var GZ,tq,G1,G2,G3,cy,G4,G5,G6,G7,G8,tr,G9,Ha,ts,Hb int32
var Hc,Hd,He,Hf,Hg,tt,Hh,tu,Hi,Hj,Hk,cz,Hl,Hm,Hn,Ho int32
var Hp,tv,Hq,Hr,tw,Hs,Ht,Hu,Hv,Hw,Hx,tx,Hy,ty,Hz,HA int32
var HB,cA,HC,HD,HE,HF,HG,tz,HH,HI,tA,HJ,HK,HL,HM,HN int32
var HO,tB,HP,tC,HQ,HR,HS,cB,HT,HU,HV,HW,HX,tD,HY,HZ int32
var tE,H0,H1,H2,H3,H4,H5,tF,H6,tG,H7,H8,H9,cC,Ia,Ib int32
var Ic,Id,Ie,tH,If,Ig,tI,Ih,Ii,Ij,Ik,Il,Im,tJ,In,tK int32
var Io,Ip,Iq,cD,Ir,Is,It,Iu,Iv,tL,Iw,Ix,tM,Iy,Iz,IA int32
var IB,IC,ID,tN,IE,tO,IF,IG,IH,cE,II,IJ,IK,IL,IM,tP int32
var IN,IO,tQ,IP,IQ,IR,IS,IT,IU,tR,IV,tS,IW,IX,IY,cF int32
var IZ,I0,I1,I2,I3,tT,I4,I5,tU,I6,I7,I8,I9,Ja,Jb,tV int32
var Jc,tW,Jd,Je,Jf,cG,Jg,Jh,Ji,Jj,Jk,tX,Jl,Jm,tY,Jn int32
var Jo,Jp,Jq,Jr,Js,tZ,Jt,t0,Ju,Jv,Jw,cH,Jx,Jy,Jz,JA int32
var JB,t1,JC,JD,t2,JE,JF,JG,JH,JI,JJ,t3,JK,t4,JL,JM int32
var JN,cI,JO,JP,JQ,JR,JS,t5,JT,JU,t6,JV,JW,JX,JY,JZ int32
var J0,t7,J1,t8,pJ,J2,J3,J4,cJ,J5,J6,J7,J8,J9,t9,Ka int32
var Kb,ua,Kc,Kd,Ke,Kf,Kg,Kh,ub,Ki,uc,Kj,Kk,Kl,Km,cK int32
var Kn,Ko,Kp,Kq,Kr,ud,Ks,Kt,ue,Ku,Kv,Kw,Kx,Ky,Kz,uf int32
var KA,ug,KB,KC,KD,KE,cL,KF,KG,KH,KI,KJ,uh,KK,KL,ui int32
var KM,KN,KO,KP,KQ,KR,uj,KS,uk,KT,KU,KV,KW,cM,KX,KY int32
var KZ,K0,K1,ul,K2,K3,um,K4,K5,K6,K7,K8,K9,un,La,uo int32
var Lb,Lc,Ld,Le,cN,Lf,Lg,Lh,Li,Lj,up,Lk,Ll,uq,Lm,Ln int32
var Lo,Lp,Lq,Lr,ur,Ls,us,Lt,Lu,Lv,Lw,cO,Lx,Ly,Lz,LA int32
var LB,ut,LC,LD,uu,LE,LF,LG,LH,LI,LJ,uv,LK,uw,LL,LM int32
var LN,LO,cP,LP,LQ,LR,LS,LT,ux,LU,LV,uy,LW,LX,LY,LZ int32
var L0,L1,uz,L2,uA,L3,L4,L5,L6,cQ,L7,L8,L9,Ma,Mb,uB int32
var Mc,Md,uC,Me,Mf,Mg,Mh,Mi,Mj,uD,Mk,uE,Ml,Mm,Mn,Mo int32
var cR,Mp,Mq,Mr,Ms,Mt,uF,Mu,Mv,uG,Mw,Mx,My,Mz,MA,MB int32
var uH,MC,uI,MD,ME,MF,MG,cS,MH,MI,MJ,MK,ML,uJ,MM,MN int32
var uK,MO,MP,MQ,MR,MS,MT,uL,MU,uM,uN,MV,MW,cT,MX,MY int32
var uO,MZ,uP,M0,M1,M2,M3,uQ,uR,M4,M5,M6,M7,M8,cU,M9 int32
var Na,Nb,Nc,Nd,uS,Ne,Nf,uT,Ng,Nh,Ni,Nj,Nk,Nl,uU,Nm int32
var uV,Nn,uW,No,cV,Np,Nq,uX,Nr,uY,Ns,Nt,Nu,Nv,uZ,u0 int32
var Nw,Nx,Ny,Nz,cW,NA,NB,NC,ND,NE,u1,NF,NG,u2,NH,NI int32
var NJ,NK,NL,NM,u3,NN,u4,NO,NP,NQ,NR,NS,NT,NU,cX,NV int32
var NW,NX,NY,NZ,u5,N0,N1,u6,N2,N3,N4,N5,N6,N7,u7,N8 int32
var u8,N9,pK,Oa,Ob,Oc,cY,Od,Oe,Of,Og,Oh,u9,Oi,Oj,va int32
var Ok,Ol,Om,On,Oo,Op,vb,Oq,vc,Or,Os,Ot,Ou,cZ,Ov,Ow int32
var Ox,Oy,Oz,vd,OA,OB,ve,OC,OD,OE,OF,OG,OH,vf,OI,vg int32
var c0,vh,c1,is,it,c,eO,d,eP,pL,e,vi,pM,kg,kh,vj int64
var OJ,eQ,OK,eR,OL,ki,OM,kj,ON,OO,kk,an3,OP,vk,vl,OQ int64
var OR,OS,OT,OU,OV,OW,an4,OX,OY,kl,an5,OZ,O0,an6,O1,O2 int64
var O3,an7,O4,O5,O6,an8,an9,O7,O8,aoa,O9,Pa,aob,aoc,c2,vm int64
var c3,iu,iv,f,eS,g,eT,pN,h,vn,pO,km,kn,vo,Pb,eU int64
var Pc,eV,Pd,ko,Pe,kp,Pf,Pg,kq,aod,Ph,vp,vq,Pi,Pj,Pk int64
var Pl,Pm,Pn,Po,aoe,Pp,Pq,kr,aof,Pr,Ps,aog,Pt,Pu,Pv,aoh int64
var Pw,Px,Py,aoi,aoj,Pz,PA,aok,PB,PC,aol,aom,c4,vr,c5,iw int64
var ix,i,eW,j,eX,pP,k,vs,pQ,ks,kt,vt,PD,eY,PE,eZ int64
var PF,ku,PG,kv,PH,PI,kw,aon,PJ,vu,vv,PK,PL,PM,PN,PO int64
var PP,PQ,aoo,PR,PS,kx,aop,PT,PU,aoq,PV,PW,PX,aor,PY,PZ int64
var P0,aos,aot,P1,P2,aou,P3,P4,aov,aow,c6,vw,c7,iy,iz,l int64
var e0,n,e1,pR,o,vx,pS,ky,kz,vy,P5,e2,P6,e3,P7,kA int64
var P8,kB,P9,Qa,kC,aox,Qb,vz,vA,Qc,Qd,Qe,Qf,Qg,Qh,Qi int64
var aoy,Qj,Qk,kD,aoz,Ql,Qm,aoA,Qn,Qo,Qp,aoB,Qq,Qr,Qs,aoC int64
var aoD,Qt,Qu,aoE,Qv,Qw,aoF,aoG,c8,vB,c9,iA,iB,p,e4,q int64
var e5,pT,r,vC,pU,kE,kF,vD,Qx,e6,Qy,e7,Qz,kG,QA,kH int64
var QB,QC,kI,aoH,QD,vE,vF,QE,QF,QG,QH,QI,QJ,QK,aoI,QL int64
var QM,kJ,aoJ,QN,QO,aoK,QP,QQ,QR,aoL,QS,QT,QU,aoM,aoN,QV int64
var QW,aoO,QX,QY,aoP,aoQ,da,vG,db,iC,iD,s,e8,t,e9,pV int64
var u,vH,pW,kK,kL,vI,QZ,fa,Q0,fb,Q1,kM,Q2,kN,Q3,Q4 int64
var kO,aoR,Q5,vJ,vK,Q6,Q7,Q8,Q9,Ra,Rb,Rc,aoS,Rd,Re,kP int64
var aoT,Rf,Rg,aoU,Rh,Ri,Rj,aoV,Rk,Rl,Rm,aoW,aoX,Rn,Ro,aoY int64
var Rp,Rq,aoZ,ao0,dc,vL,dd,iE,iF,v,fc,w,fd,pX,x,vM int64
var pY,kQ,kR,vN,Rr,fe,Rs,ff,Rt,kS,Ru,kT,Rv,Rw,kU,ao1 int64
var Rx,vO,vP,Ry,Rz,RA,RB,RC,RD,RE,ao2,RF,RG,kV,ao3,RH int64
var RI,ao4,RJ,RK,RL,ao5,RM,RN,RO,ao6,ao7,RP,RQ,ao8,RR,RS int64
var ao9,apa,de,vQ,df,iG,iH,y,fg,z,fh,pZ,A,vR,p0,kW int64
var kX,vS,RT,fi,RU,fj,RV,kY,RW,kZ,RX,RY,k0,apb,RZ,vT int64
var vU,R0,R1,R2,R3,R4,R5,R6,apc,R7,R8,k1,apd,R9,Sa,ape int64
var Sb,Sc,Sd,apf,Se,Sf,Sg,apg,aph,Sh,Si,api,Sj,Sk,apj,apk int64
var dg,vV,dh,iI,iJ,B,fk,C,fl,p1,D,vW,p2,k2,k3,vX int64
var Sl,fm,Sm,fn,Sn,k4,So,k5,Sp,Sq,k6,apl,Sr,vY,vZ,Ss int64
var St,Su,Sv,Sw,Sx,Sy,apm,Sz,SA,k7,apn,SB,SC,apo,SD,SE int64
var SF,app,SG,SH,SI,apq,apr,SJ,SK,aps,SL,SM,apt,apu,di,v0 int64
var dj,iK,iL,E,fo,F,fp,p3,G,v1,p4,k8,k9,v2,SN,fq int64
var SO,fr,SP,la,SQ,lb,SR,SS,lc,apv,ST,v3,v4,SU,SV,SW int64
var SX,SY,SZ,S0,apw,S1,S2,ld,apx,S3,S4,apy,S5,S6,S7,apz int64
var S8,S9,Ta,apA,apB,Tb,Tc,apC,Td,Te,apD,apE,dk,v5,dl,iM int64
var iN,H,fs,I,ft,p5,J,v6,p6,le,lf,v7,Tf,fu,Tg,fv int64
var Th,lg,Ti,lh,Tj,Tk,li,apF,Tl,v8,v9,Tm,Tn,To,Tp,Tq int64
var Tr,Ts,apG,Tt,Tu,lj,apH,Tv,Tw,apI,Tx,Ty,Tz,apJ,TA,TB int64
var TC,apK,apL,TD,TE,apM,TF,TG,apN,apO,dm,wa,dn,iO,iP,K int64
var fw,L,fx,p7,N,wb,p8,lk,ll,wc,TH,fy,TI,fz,TJ,lm int64
var TK,ln,TL,TM,lo,apP,TN,wd,we,TO,TP,TQ,TR,TS,TT,TU int64
var apQ,TV,TW,lp,apR,TX,TY,apS,TZ,T0,T1,apT,T2,T3,T4,apU int64
var apV,T5,T6,apW,T7,T8,apX,apY,do,wf,dp,iQ,iR,O,fA,P int64
var fB,p9,Q,wg,qa,lq,lr,wh,T9,fC,Ua,fD,Ub,ls,Uc,lt int64
var Ud,Ue,lu,apZ,Uf,wi,wj,Ug,Uh,Ui,Uj,Uk,Ul,Um,ap0,Un int64
var Uo,lv,ap1,Up,Uq,ap2,Ur,Us,Ut,ap3,Uu,Uv,Uw,ap4,ap5,Ux int64
var Uy,ap6,Uz,UA,ap7,ap8,dq,wk,dr,iS,iT,R,fE,S,fF,qb int64
var T,wl,qc,lw,lx,wm,UB,fG,UC,fH,UD,ly,UE,lz,UF,UG int64
var lA,ap9,UH,wn,wo,UI,UJ,UK,UL,UM,UN,UO,aqa,UP,UQ,lB int64
var aqb,UR,US,aqc,UT,UU,UV,aqd,UW,UX,UY,aqe,aqf,UZ,U0,aqg int64
var U1,U2,aqh,aqi,ds,wp,dt,iU,iV,U,fI,V,fJ,qd,W,wq int64
var qe,lC,lD,wr,U3,fK,U4,fL,U5,lE,U6,lF,U7,U8,lG,aqj int64
var U9,ws,wt,Va,Vb,Vc,Vd,Ve,Vf,Vg,aqk,Vh,Vi,lH,aql,Vj int64
var Vk,aqm,Vl,Vm,Vn,aqn,Vo,Vp,Vq,aqo,aqp,Vr,Vs,aqq,Vt,Vu int64
var aqr,aqs,du,wu,dv,iW,iX,X,fM,Y,fN,qf,Z,wv,qg,lI int64
var lJ,ww,Vv,fO,Vw,fP,Vx,lK,Vy,lL,Vz,VA,lM,aqt,VB,wx int64
var wy,VC,VD,VE,VF,VG,VH,VI,aqu,VJ,VK,lN,aqv,VL,VM,aqw int64
var VN,VO,VP,aqx,VQ,VR,VS,aqy,aqz,VT,VU,aqA,VV,VW,aqB,aqC int64
var dw,wz,dx,iY,iZ,aa,fQ,ab,fR,qh,ac,wA,qi,lO,lP,wB int64
var VX,fS,VY,fT,VZ,lQ,V0,lR,V1,V2,lS,aqD,V3,wC,wD,V4 int64
var V5,V6,V7,V8,V9,Wa,aqE,Wb,Wc,lT,aqF,Wd,We,aqG,Wf,Wg int64
var Wh,aqH,Wi,Wj,Wk,aqI,aqJ,Wl,Wm,aqK,Wn,Wo,aqL,aqM,dy,wE int64
var dz,i0,i1,ad,fU,ae,fV,qj,af,wF,qk,lU,lV,wG,Wp,fW int64
var Wq,fX,Wr,lW,Ws,lX,Wt,Wu,lY,aqN,Wv,wH,wI,Ww,Wx,Wy int64
var Wz,WA,WB,WC,aqO,WD,WE,lZ,aqP,WF,WG,aqQ,WH,WI,WJ,aqR int64
var WK,WL,WM,aqS,aqT,WN,WO,aqU,WP,WQ,aqV,aqW,dA,wJ,dB,i2 int64
var i3,ag,fY,ah,fZ,ql,ai,wK,qm,l2,l3,wL,WR,f0,WS,f1 int64
var WT,l4,WU,l5,WV,WW,l6,aqX,WX,wM,wN,WY,WZ,W0,W1,W2 int64
var W3,W4,aqY,W5,W6,l7,aqZ,W7,W8,aq0,W9,Xa,Xb,aq1,Xc,Xd int64
var Xe,aq2,aq3,Xf,Xg,aq4,Xh,Xi,aq5,aq6,dC,wO,dD,i4,i5,aj int64
var f2,ak,f3,qn,al,wP,qo,l8,l9,wQ,Xj,f4,Xk,f5,Xl,ma int64
var Xm,mb,Xn,Xo,mc,aq7,Xp,wR,wS,Xq,Xr,Xs,Xt,Xu,Xv,Xw int64
var aq8,Xx,Xy,md,aq9,Xz,XA,ara,XB,XC,XD,arb,XE,XF,XG,arc int64
var ard,XH,XI,are,XJ,XK,arf,arg,dE,wT,dF,i6,i7,am,f6,an int64
var f7,qp,ao,wU,qq,me,mf,wV,XL,f8,XM,f9,XN,mg,XO,mh int64
var XP,XQ,mi,arh,XR,wW,wX,XS,XT,XU,XV,XW,XX,XY,ari,XZ int64
var X0,mj,arj,X1,X2,ark,X3,X4,X5,arl,X6,X7,X8,arm,arn,X9 int64
var Ya,aro,Yb,Yc,arp,arq,dG,wY,dH,i8,i9,ap,ga,aq,gb,qr int64
var ar,wZ,qs,mk,ml,w0,Yd,gc,Ye,gd,Yf,mm,Yg,mn,Yh,Yi int64
var mo,arr,Yj,w1,w2,Yk,Yl,Ym,Yn,Yo,Yp,Yq,ars,Yr,Ys,mp int64
var art,Yt,Yu,aru,Yv,Yw,Yx,arv,Yy,Yz,YA,arw,arx,YB,YC,ary int64
var YD,YE,arz,arA,dI,w3,dJ,ja,jb,as,ge,at,gf,qt,au,w4 int64
var qu,mq,mr,w5,YF,gg,YG,gh,YH,ms,YI,mt,YJ,YK,mu,arB int64
var YL,w6,w7,YM,YN,YO,YP,YQ,YR,YS,arC,YT,YU,mv,arD,YV int64
var YW,arE,YX,YY,YZ,arF,Y0,Y1,Y2,arG,arH,Y3,Y4,arI,Y5,Y6 int64
var arJ,arK,dK,w8,dL,jc,jd,av,gi,aw,gj,qv,ax,w9,qw,mw int64
var mx,xa,Y7,gk,Y8,gl,Y9,my,Za,mz,Zb,Zc,mA,arL,Zd,xb int64
var xc,Ze,Zf,Zg,Zh,Zi,Zj,Zk,arM,Zl,Zm,mB,arN,Zn,Zo,arO int64
var Zp,Zq,Zr,arP,Zs,Zt,Zu,arQ,arR,Zv,Zw,arS,Zx,Zy,arT,arU int64
var dM,xd,dN,je,jf,ay,gm,az,gn,qx,aA,xe,qy,mC,mD,xf int64
var Zz,gp,ZA,gq,ZB,mE,ZC,mF,ZD,ZE,mG,arV,ZF,xg,xh,ZG int64
var ZH,ZI,ZJ,ZK,ZL,ZM,arW,ZN,ZO,mH,arX,ZP,ZQ,arY,ZR,ZS int64
var ZT,arZ,ZU,ZV,ZW,ar0,ar1,ZX,ZY,ar2,ZZ,Z0,ar3,ar4,dO,xi int64
var dP,jg,jh,aB,gr,aC,gs,qz,aD,xj,qA,mI,mJ,xk,Z1,gt int64
var Z2,gu,Z3,mK,Z4,mL,Z5,Z6,mM,ar5,Z7,xl,xm,Z8,Z9,aaa int64
var aab,aac,aad,aae,ar6,aaf,aag,mN,ar7,aah,aai,ar8,aaj,aak,aal,ar9 int64
var aam,aan,aao,asa,asb,aap,aaq,asc,aar,aas,asd,ase,dQ,xn,dR,ji int64
var jj,aE,gv,aF,gw,qB,aG,xo,qC,mO,mP,xp,aat,gx,aau,gy int64
var aav,mQ,aaw,mR,aax,aay,mS,asf,aaz,xq,xr,aaA,aaB,aaC,aaD,aaE int64
var aaF,aaG,asg,aaH,aaI,mT,ash,aaJ,aaK,asi,aaL,aaM,aaN,asj,aaO,aaP int64
var aaQ,ask,asl,aaR,aaS,asm,aaT,aaU,asn,aso,dS,xs,dT,jk,jl,aH int64
var gz,aI,gA,qD,aJ,xt,qE,mU,mV,xu,aaV,gB,aaW,gC,aaX,mW int64
var aaY,mX,aaZ,aa0,mY,asp,aa1,xv,xw,aa2,aa3,aa4,aa5,aa6,aa7,aa8 int64
var asq,aa9,aba,mZ,asr,abb,abc,ass,abd,abe,abf,ast,abg,abh,abi,asu int64
var asv,abj,abk,asw,abl,abm,asx,asy,dU,xx,dV,jm,jn,aK,gD,aL int64
var gE,qF,aM,xy,qG,m0,m1,xz,abn,gF,abo,gG,abp,m2,abq,m3 int64
var abr,abs,m4,asz,abt,xA,xB,abu,abv,abw,abx,aby,abz,abA,asA,abB int64
var abC,m5,asB,abD,abE,asC,abF,abG,abH,asD,abI,abJ,abK,asE,asF,abL int64
var abM,asG,abN,abO,asH,asI,dW,xC,dX,jo,jp,aN,gH,aO,gI,qH int64
var aP,xD,qI,m6,m7,xE,abP,gJ,abQ,gK,abR,m8,abS,m9,abT,abU int64
var na,asJ,abV,xF,xG,abW,abX,abY,abZ,ab0,ab1,ab2,asK,ab3,ab4,nb int64
var asL,ab5,ab6,asM,ab7,ab8,ab9,asN,aca,acb,acc,asO,asP,acd,ace,asQ int64
var acf,acg,asR,asS,dY,xH,dZ,jq,jr,aQ,gL,aR,gM,qJ,aS,xI int64
var qK,nc,nd,xJ,ach,gN,aci,gO,acj,ne,ack,nf,acl,acm,ng,asT int64
var acn,xK,xL,aco,acp,acq,acr,acs,act,acu,asU,acv,acw,nh,asV,acx int64
var acy,asW,acz,acA,acB,asX,acC,acD,acE,asY,asZ,acF,acG,as0,acH,acI int64
var as1,as2,d0,xM,d1,js,jt,aT,gP,aU,gQ,qL,aV,xN,qM,ni int64
var nj,xO,acJ,gR,acK,gS,acL,nk,acM,nl,acN,acO,nm,as3,acP,xP int64
var xQ,acQ,acR,acS,acT,acU,acV,acW,as4,acX,acY,nn,as5,acZ,ac0,as6 int64
var ac1,ac2,ac3,as7,ac4,ac5,ac6,as8,as9,ac7,ac8,ata,ac9,ada,atb,atc int64
var d2,xR,d3,ju,jv,aW,gT,aX,gU,qN,aY,xS,qO,no,np,xT int64
var adb,gV,adc,gW,add,nq,ade,nr,adf,adg,ns,atd,adh,xU,xV,adi int64
var adj,adk,adl,adm,adn,ado,ate,adp,adq,nt,atf,adr,ads,atg,adt,adu int64
var adv,ath,adw,adx,ady,ati,atj,adz,adA,atk,adB,adC,atl,atm,d4,xW int64
var d5,jw,jx,aZ,gX,a0,gY,qP,a1,xX,qQ,nu,nv,xY,adD,gZ int64
var adE,g0,adF,nw,adG,nx,adH,adI,ny,atn,adJ,xZ,x0,adK,adL,adM int64
var adN,adO,adP,adQ,ato,adR,adS,nz,atp,adT,adU,atq,adV,adW,adX,atr int64
var adY,adZ,ad0,ats,att,ad1,ad2,atu,ad3,ad4,atv,atw,d6,x1,d7,jy int64
var jz,a2,g1,a3,g2,qR,a4,x2,qS,nA,nB,x3,ad5,g3,ad6,g4 int64
var ad7,nC,ad8,nD,ad9,aea,nE,atx,aeb,x4,x5,aec,aed,aee,aef,aeg int64
var aeh,aei,aty,aej,aek,nF,atz,ael,aem,atA,aen,aeo,aep,atB,aeq,aer int64
var aes,atC,atD,aet,aeu,atE,aev,aew,atF,atG,d8,x6,d9,jA,jB,a5 int64
var g5,a6,g6,qT,a7,x7,qU,nG,nH,x8,aex,g7,aey,g8,aez,nI int64
var aeA,nJ,aeB,aeC,nK,atH,aeD,x9,ya,aeE,aeF,aeG,aeH,aeI,aeJ,aeK int64
var atI,aeL,aeM,nL,atJ,aeN,aeO,atK,aeP,aeQ,aeR,atL,aeS,aeT,aeU,atM int64
var atN,aeV,aeW,atO,aeX,aeY,atP,atQ,ea,yb,eb,jC,jD,a8,g9,a9 int64
var ha,qV,ba,yc,qW,nM,nN,yd,aeZ,hb,ae0,hc,ae1,nO,ae2,nP int64
var ae3,ae4,nQ,atR,ae5,ye,yf,ae6,ae7,ae8,ae9,afa,afb,afc,atS,afd int64
var afe,nR,atT,aff,afg,atU,afh,afi,afj,atV,afk,afl,afm,atW,atX,afn int64
var afo,atY,afp,afq,atZ,at0,ec,yg,ed,jE,jF,bb,hd,bc,he,qX int64
var bd,yh,qY,nS,nT,yi,afr,hf,afs,hg,aft,nU,afu,nV,afv,afw int64
var nW,at1,afx,yj,yk,afy,afz,afA,afB,afC,afD,afE,at2,afF,afG,nX int64
var at3,afH,afI,at4,afJ,afK,afL,at5,afM,afN,afO,at6,at7,afP,afQ,at8 int64
var afR,afS,at9,aua,ee,yl,ef,jG,jH,be,hh,bf,hi,qZ,bg,ym int64
var q0,nY,nZ,yn,afT,hj,afU,hk,afV,n0,afW,n1,afX,afY,n2,aub int64
var afZ,yo,yp,af0,af1,af2,af3,af4,af5,af6,auc,af7,af8,n3,aud,af9 int64
var aga,aue,agb,agc,agd,auf,age,agf,agg,aug,auh,agh,agi,aui,agj,agk int64
var auj,auk,eg,yq,eh,jI,jJ,bh,hl,bi,hm,q1,bj,yr,q2,n4 int64
var n5,ys,agl,hn,agm,ho,agn,n6,ago,n7,agp,agq,n8,aul,agr,yt int64
var yu,ags,agt,agu,agv,agw,agx,agy,aum,agz,agA,n9,aun,agB,agC,auo int64
var agD,agE,agF,aup,agG,agH,agI,auq,aur,agJ,agK,aus,agL,agM,aut,auu int64
var ei,yv,ej,jK,jL,bk,hp,bl,hq,q3,bm,yw,q4,oa,ob,yx int64
var agN,hr,agO,hs,agP,oc,agQ,od,agR,agS,oe,auv,agT,yy,yz,agU int64
var agV,agW,agX,agY,agZ,ag0,auw,ag1,ag2,of,aux,ag3,ag4,auy,ag5,ag6 int64
var ag7,auz,ag8,ag9,aha,auA,auB,ahb,ahc,auC,ahd,ahe,auD,auE,ek,yA int64
var el,jM,jN,bn,ht,bo,hu,q5,bp,yB,q6,og,oh,yC,ahf,hv int64
var ahg,hw,ahh,oi,ahi,oj,ahj,ahk,ok,auF,ahl,yD,yE,ahm,ahn,aho int64
var ahp,ahq,ahr,ahs,auG,aht,ahu,ol,auH,ahv,ahw,auI,ahx,ahy,ahz,auJ int64
var ahA,ahB,ahC,auK,auL,ahD,ahE,auM,ahF,ahG,auN,auO,em,yF,en,jO int64
var jP,bq,hx,br,hy,q7,bs,yG,q8,om,on,yH,ahH,hz,ahI,hA int64
var ahJ,oo,ahK,op,ahL,ahM,oq,auP,ahN,yI,yJ,ahO,ahP,ahQ,ahR,ahS int64
var ahT,ahU,auQ,ahV,ahW,or,auR,ahX,ahY,auS,ahZ,ah0,ah1,auT,ah2,ah3 int64
var ah4,auU,auV,ah5,ah6,auW,ah7,ah8,auX,auY,eo,yK,ep,jQ,jR,bt int64
var hB,bu,hC,q9,bv,yL,ra,os,ot,yM,ah9,hD,aia,hE,aib,ou int64
var aic,ov,aid,aie,ow,auZ,aif,yN,yO,aig,aih,aii,aij,aik,ail,aim int64
var au0,ain,aio,ox,au1,aip,aiq,au2,air,ais,ait,au3,aiu,aiv,aiw,au4 int64
var au5,aix,aiy,au6,aiz,aiA,au7,au8,eq,yP,er,jS,jT,bw,hF,bx int64
var hG,rb,by,yQ,rc,oy,oz,yR,aiB,hH,aiC,hI,aiD,oA,aiE,oB int64
var aiF,aiG,oC,au9,aiH,yS,yT,aiI,aiJ,aiK,aiL,aiM,aiN,aiO,ava,aiP int64
var aiQ,oD,avb,aiR,aiS,avc,aiT,aiU,aiV,avd,aiW,aiX,aiY,ave,avf,aiZ int64
var ai0,avg,ai1,ai2,avh,avi,es,yU,et,jU,jV,bz,hJ,bA,hK,rd int64
var bB,yV,re,oE,oF,yW,ai3,hL,ai4,hM,ai5,oG,ai6,oH,ai7,ai8 int64
var oI,avj,ai9,yX,yY,aja,ajb,ajc,ajd,aje,ajf,ajg,avk,ajh,aji,oJ int64
var avl,ajj,ajk,avm,ajl,ajm,ajn,avn,ajo,ajp,ajq,avo,avp,ajr,ajs,avq int64
var ajt,aju,avr,avs,eu,yZ,ev,jW,jX,bC,hN,bD,hO,rf,bE,y0 int64
var rg,oK,oL,y1,ajv,hP,ajw,hQ,ajx,oM,ajy,oN,ajz,ajA,oO,avt int64
var ajB,y2,y3,ajC,ajD,ajE,ajF,ajG,ajH,ajI,avu,ajJ,ajK,oP,avv,ajL int64
var ajM,avw,ajN,ajO,ajP,avx,ajQ,ajR,ajS,avy,avz,ajT,ajU,avA,ajV,ajW int64
var avB,avC,ew,y4,ex,jY,jZ,bF,hR,bG,hS,rh,bH,y5,ri,oQ int64
var oR,y6,ajX,hT,ajY,hU,ajZ,oS,aj0,oT,aj1,aj2,oU,avD,aj3,y7 int64
var y8,aj4,aj5,aj6,aj7,aj8,aj9,aka,avE,akb,akc,oV,avF,akd,ake,avG int64
var akf,akg,akh,avH,aki,akj,akk,avI,avJ,akl,akm,avK,akn,ako,avL,avM int64
var ey,y9,ez,j0,j1,bI,hV,bJ,hW,rj,bK,za,rk,oW,oX,zb int64
var akp,hX,akq,hY,akr,oY,aks,oZ,akt,aku,o0,avN,akv,zc,zd,akw int64
var akx,aky,akz,akA,akB,akC,avO,akD,akE,o1,avP,akF,akG,avQ,akH,akI int64
var akJ,avR,akK,akL,akM,avS,avT,akN,akO,avU,akP,akQ,avV,avW,eA,ze int64
var eB,j2,j3,bL,hZ,bM,h0,rl,bN,zf,rm,o2,o3,zg,akR,h1 int64
var akS,h2,akT,o4,akU,o5,akV,akW,o6,avX,akX,zh,zi,akY,akZ,ak0 int64
var ak1,ak2,ak3,ak4,avY,ak5,ak6,o7,avZ,ak7,ak8,av0,ak9,ala,alb,av1 int64
var alc,ald,ale,av2,av3,alf,alg,av4,alh,ali,av5,av6,eC,zj,eD,j4 int64
var j5,bO,h3,bP,h4,rn,bQ,zk,ro,o8,o9,zl,alj,h5,alk,h6 int64
var all,pa,alm,pb,aln,alo,pc,av7,alp,zm,zn,alq,alr,als,alt,alu int64
var alv,alw,av8,alx,aly,pd,av9,alz,alA,awa,alB,alC,alD,awb,alE,alF int64
var alG,awc,awd,alH,alI,awe,alJ,alK,awf,awg,eE,zo,eF,j6,j7,bR int64
var h7,bS,h8,rp,bT,zp,rq,pe,pf,zq,alL,h9,alM,ia,alN,pg int64
var alO,ph,alP,alQ,pi,awh,alR,zr,zs,alS,alT,alU,alV,alW,alX,alY int64
var awi,alZ,al0,pj,awj,al1,al2,awk,al3,al4,al5,awl,al6,al7,al8,awm int64
var awn,al9,ama,awo,amb,amc,awp,awq,eG,zt,eH,j8,j9,bU,ib,bV int64
var ic,rr,bW,zu,rs,pk,pl,zv,amd,id,ame,ie,amf,pm,amg,pn int64
var amh,ami,po,awr,amj,zw,zx,amk,aml,amm,amn,amo,amp,amq,aws,amr int64
var ams,pp,awt,amt,amu,awu,amv,amw,amx,awv,amy,amz,amA,aww,awx,amB int64
var amC,awy,amD,amE,awz,awA,eI,zy,eJ,ka,kb,bX,ig,bY,ih,rt int64
var bZ,zz,ru,pq,pr,zA,amF,ii,amG,ij,amH,ps,amI,pt,amJ,amK int64
var pu,awB,amL,zB,zC,amM,amN,amO,amP,amQ,amR,amS,awC,amT,amU,pv int64
var awD,amV,amW,awE,amX,amY,amZ,awF,am0,am1,am2,awG,awH,am3,am4,awI int64
var am5,am6,awJ,awK,eK,zD,eL,kc,kd,b0,ik,b1,il,rv,b2,zE int64
var rw,pw,px,zF,am7,im,am8,in,am9,py,ana,pz,anb,anc,pA,awL int64
var and,zG,zH,ane,anf,ang,anh,ani,anj,ank,awM,anl,anm,pB,awN,ann int64
var ano,awO,anp,anq,anr,awP,ans,ant,anu,awQ,awR,anv,anw,awS,anx,anz int64
var awT,awU,eM,zI,eN,ke,kf,b3,io,b4,ip,rx,b5,zJ,ry,pC int64
var pD,zK,anA,iq,anB,ir,anC,pE,anD,pF,anE,anF,pG,awV,anG,zL int64
var zM,anH,anI,anJ,anK,anL,anM,anN,awW,anO,anP,pH,awX,anQ,anR,awY int64
var anS,anT,anU,awZ,anV,anW,anX,aw0,aw1,anY,anZ,aw2,an0,an1,aw3,aw4 int64
an2=m.G0
b=an2-144
m.G0=b
zN= *_i32(a,uint32(l1+12))
b6=1
c0=base.I64_extend_i32_s(zN<<(uint(b6)%32))
vh=base.I64_extend_i32_s(zN)
zO= *_i32(a,uint32(l1+16))
c1=base.I64_extend_i32_s(zO)
zP= *_i32(a,uint32(l1+8))
is=base.I64_extend_i32_s(zP<<(uint(b6)%32))
rz= *_i32(a,uint32(l1+20))
it=base.I64_extend_i32_s(rz<<(uint(b6)%32))
zQ= *_i32(a,uint32(l1+4))
c=base.I64_extend_i32_s(zQ<<(uint(b6)%32))
rA= *_i32(a,uint32(l1+24))
eO=base.I64_extend_i32_s(rA)
zR= *_i32(a,uint32(l1))
d=base.I64_extend_i32_s(zR<<(uint(b6)%32))
zS= *_i32(a,uint32(l1+32))
zT=19
eP=base.I64_extend_i32_s(zS*zT)
pL=base.I64_extend_i32_s(zS)
zU= *_i32(a,uint32(l1+36))
rB=38
e=base.I64_extend_i32_s(zU*rB)
rC= *_i32(a,uint32(l1+28))
vi=base.I64_extend_i32_s(rC<<(uint(b6)%32))
pM=base.I64_extend_i32_s(rz)
kg=base.I64_extend_i32_s(zP)
kh=base.I64_extend_i32_s(rC*rB)
vj=base.I64_extend_i32_s(rC)
OJ=c*c0+kg*kg+d*c1+kh*vj+eP*base.I64_extend_i32_s(rA<<(uint(b6)%32))+e*it
eQ=33554432
OK=OJ+eQ
eR=26
OL=c*c1+is*vh+pM*d+eP*vi+e*eO+OK>>(uint(eR)%64)
ki=16777216
OM=OL+ki
kj=25
ON=c0*vh+c1*is+it*c+eO*d+eP*pL+e*vi+OM>>(uint(kj)%64)
OO=ON+eQ
kk=4227858432
an3=ON-OO&kk
*_u32(a,uint32(b+120))=uint32(an3)
OP=base.I64_extend_i32_s(zQ)
vk=base.I64_extend_i32_s(rA*zT)
vl=base.I64_extend_i32_s(zO<<(uint(b6)%32))
OQ=base.I64_extend_i32_s(zR)
OR=base.I64_extend_i32_s(rz*rB)*pM+OQ*OQ+vk*vl+c0*kh+eP*is+c*e
OS=OR+eQ
OT=it*vk+d*OP+c1*kh+eP*c0+e*kg+OS>>(uint(eR)%64)
OU=OT+ki
OV=d*kg+c*OP+vk*eO+it*kh+eP*vl+e*c0+OU>>(uint(kj)%64)
OW=OV+eQ
an4=OV-OW&kk
*_u32(a,uint32(b+104))=uint32(an4)
OX=is*pM+c1*c0+c*eO+d*vj+e*pL+OO>>(uint(eR)%64)
OY=OX+ki
kl=4261412864
an5=OX-OY&kl
*_u32(a,uint32(b+124))=uint32(an5)
OZ=d*vh+c*kg+eO*kh+eP*it+e*c1+OW>>(uint(eR)%64)
O0=OZ+ki
an6=OZ-O0&kl
*_u32(a,uint32(b+108))=uint32(an6)
O1=base.I64_extend_i32_s(zU)
O2=eO*is+c1*c1+c0*it+c*vi+d*pL+e*O1+OY>>(uint(kj)%64)
O3=O2+eQ
an7=O2-O3&kk
*_u32(a,uint32(b+128))=uint32(an7)
O4= -67108864
O5=OJ-OK&O4+O0>>(uint(kj)%64)
O6=O5+eQ
an8=OL-OM&kl+int64(uint64(O6)>>(uint(eR)%64))
*_u32(a,uint32(b+116))=uint32(an8)
an9=O5-O6&kk
*_u32(a,uint32(b+112))=uint32(an9)
O7=c0*eO+pM*vl+is*vj+c*pL+d*O1+O3>>(uint(eR)%64)
O8=O7+ki
aoa=O7-O8&kl
*_u32(a,uint32(b+132))=uint32(aoa)
O9=OR-OS&O4+O8>>(uint(kj)%64)*19
Pa=O9+eQ
aob=OT-OU&kl+int64(uint64(Pa)>>(uint(eR)%64))
*_u32(a,uint32(b+100))=uint32(aob)
aoc=O9-Pa&kk
*_u32(a,uint32(b+96))=uint32(aoc)
zV= *_i32(a,uint32(b+108))
b7=1
c2=base.I64_extend_i32_s(zV<<(uint(b7)%32))
vm=base.I64_extend_i32_s(zV)
zW= *_i32(a,uint32(b+112))
c3=base.I64_extend_i32_s(zW)
zX= *_i32(a,uint32(b+104))
iu=base.I64_extend_i32_s(zX<<(uint(b7)%32))
rD= *_i32(a,uint32(b+116))
iv=base.I64_extend_i32_s(rD<<(uint(b7)%32))
zY= *_i32(a,uint32(b+100))
f=base.I64_extend_i32_s(zY<<(uint(b7)%32))
rE= *_i32(a,uint32(b+120))
eS=base.I64_extend_i32_s(rE)
zZ= *_i32(a,uint32(b+96))
g=base.I64_extend_i32_s(zZ<<(uint(b7)%32))
z0= *_i32(a,uint32(b+128))
z1=19
eT=base.I64_extend_i32_s(z0*z1)
pN=base.I64_extend_i32_s(z0)
z2= *_i32(a,uint32(b+132))
rF=38
h=base.I64_extend_i32_s(z2*rF)
rG= *_i32(a,uint32(b+124))
vn=base.I64_extend_i32_s(rG<<(uint(b7)%32))
pO=base.I64_extend_i32_s(rD)
km=base.I64_extend_i32_s(zX)
kn=base.I64_extend_i32_s(rG*rF)
vo=base.I64_extend_i32_s(rG)
Pb=f*c2+km*km+g*c3+kn*vo+eT*base.I64_extend_i32_s(rE<<(uint(b7)%32))+h*iv
eU=33554432
Pc=Pb+eU
eV=26
Pd=f*c3+iu*vm+pO*g+eT*vn+h*eS+Pc>>(uint(eV)%64)
ko=16777216
Pe=Pd+ko
kp=25
Pf=c2*vm+c3*iu+iv*f+eS*g+eT*pN+h*vn+Pe>>(uint(kp)%64)
Pg=Pf+eU
kq=4227858432
aod=Pf-Pg&kq
*_u32(a,uint32(b+72))=uint32(aod)
Ph=base.I64_extend_i32_s(zY)
vp=base.I64_extend_i32_s(rE*z1)
vq=base.I64_extend_i32_s(zW<<(uint(b7)%32))
Pi=base.I64_extend_i32_s(zZ)
Pj=base.I64_extend_i32_s(rD*rF)*pO+Pi*Pi+vp*vq+c2*kn+eT*iu+f*h
Pk=Pj+eU
Pl=iv*vp+g*Ph+c3*kn+eT*c2+h*km+Pk>>(uint(eV)%64)
Pm=Pl+ko
Pn=g*km+f*Ph+vp*eS+iv*kn+eT*vq+h*c2+Pm>>(uint(kp)%64)
Po=Pn+eU
aoe=Pn-Po&kq
*_u32(a,uint32(b+56))=uint32(aoe)
Pp=iu*pO+c3*c2+f*eS+g*vo+h*pN+Pg>>(uint(eV)%64)
Pq=Pp+ko
kr=4261412864
aof=Pp-Pq&kr
*_u32(a,uint32(b+76))=uint32(aof)
Pr=g*vm+f*km+eS*kn+eT*iv+h*c3+Po>>(uint(eV)%64)
Ps=Pr+ko
aog=Pr-Ps&kr
*_u32(a,uint32(b+60))=uint32(aog)
Pt=base.I64_extend_i32_s(z2)
Pu=eS*iu+c3*c3+c2*iv+f*vn+g*pN+h*Pt+Pq>>(uint(kp)%64)
Pv=Pu+eU
aoh=Pu-Pv&kq
*_u32(a,uint32(b+80))=uint32(aoh)
Pw= -67108864
Px=Pb-Pc&Pw+Ps>>(uint(kp)%64)
Py=Px+eU
aoi=Pd-Pe&kr+int64(uint64(Py)>>(uint(eV)%64))
*_u32(a,uint32(b+68))=uint32(aoi)
aoj=Px-Py&kq
*_u32(a,uint32(b+64))=uint32(aoj)
Pz=c2*eS+pO*vq+iu*vo+f*pN+g*Pt+Pv>>(uint(eV)%64)
PA=Pz+ko
aok=Pz-PA&kr
*_u32(a,uint32(b+84))=uint32(aok)
PB=Pj-Pk&Pw+PA>>(uint(kp)%64)*19
PC=PB+eU
aol=Pl-Pm&kr+int64(uint64(PC)>>(uint(eV)%64))
*_u32(a,uint32(b+52))=uint32(aol)
aom=PB-PC&kq
*_u32(a,uint32(b+48))=uint32(aom)
z3=b+48
z4=b+72
z5=b+60
z6= *_i32(a,uint32(z5))
b8=1
c4=base.I64_extend_i32_s(z6<<(uint(b8)%32))
vr=base.I64_extend_i32_s(z6)
z7=b+64
z8= *_i32(a,uint32(z7))
c5=base.I64_extend_i32_s(z8)
z9=b+56
Aa= *_i32(a,uint32(z9))
iw=base.I64_extend_i32_s(Aa<<(uint(b8)%32))
Ab=b+68
rH= *_i32(a,uint32(Ab))
ix=base.I64_extend_i32_s(rH<<(uint(b8)%32))
Ac=b+52
Ad= *_i32(a,uint32(Ac))
i=base.I64_extend_i32_s(Ad<<(uint(b8)%32))
rI= *_i32(a,uint32(z4))
eW=base.I64_extend_i32_s(rI)
Ae= *_i32(a,uint32(z3))
j=base.I64_extend_i32_s(Ae<<(uint(b8)%32))
Af=b+80
Ag= *_i32(a,uint32(Af))
Ah=19
eX=base.I64_extend_i32_s(Ag*Ah)
pP=base.I64_extend_i32_s(Ag)
Ai=b+84
Aj= *_i32(a,uint32(Ai))
rJ=38
k=base.I64_extend_i32_s(Aj*rJ)
Ak=b+76
rK= *_i32(a,uint32(Ak))
vs=base.I64_extend_i32_s(rK<<(uint(b8)%32))
pQ=base.I64_extend_i32_s(rH)
ks=base.I64_extend_i32_s(Aa)
kt=base.I64_extend_i32_s(rK*rJ)
vt=base.I64_extend_i32_s(rK)
PD=i*c4+ks*ks+j*c5+kt*vt+eX*base.I64_extend_i32_s(rI<<(uint(b8)%32))+k*ix
eY=33554432
PE=PD+eY
eZ=26
PF=i*c5+iw*vr+pQ*j+eX*vs+k*eW+PE>>(uint(eZ)%64)
ku=16777216
PG=PF+ku
kv=25
PH=c4*vr+c5*iw+ix*i+eW*j+eX*pP+k*vs+PG>>(uint(kv)%64)
PI=PH+eY
kw=4227858432
aon=PH-PI&kw
*_u32(a,uint32(z4))=uint32(aon)
PJ=base.I64_extend_i32_s(Ad)
vu=base.I64_extend_i32_s(rI*Ah)
vv=base.I64_extend_i32_s(z8<<(uint(b8)%32))
PK=base.I64_extend_i32_s(Ae)
PL=base.I64_extend_i32_s(rH*rJ)*pQ+PK*PK+vu*vv+c4*kt+eX*iw+i*k
PM=PL+eY
PN=ix*vu+j*PJ+c5*kt+eX*c4+k*ks+PM>>(uint(eZ)%64)
PO=PN+ku
PP=j*ks+i*PJ+vu*eW+ix*kt+eX*vv+k*c4+PO>>(uint(kv)%64)
PQ=PP+eY
aoo=PP-PQ&kw
*_u32(a,uint32(z9))=uint32(aoo)
PR=iw*pQ+c5*c4+i*eW+j*vt+k*pP+PI>>(uint(eZ)%64)
PS=PR+ku
kx=4261412864
aop=PR-PS&kx
*_u32(a,uint32(Ak))=uint32(aop)
PT=j*vr+i*ks+eW*kt+eX*ix+k*c5+PQ>>(uint(eZ)%64)
PU=PT+ku
aoq=PT-PU&kx
*_u32(a,uint32(z5))=uint32(aoq)
PV=base.I64_extend_i32_s(Aj)
PW=eW*iw+c5*c5+c4*ix+i*vs+j*pP+k*PV+PS>>(uint(kv)%64)
PX=PW+eY
aor=PW-PX&kw
*_u32(a,uint32(Af))=uint32(aor)
PY= -67108864
PZ=PD-PE&PY+PU>>(uint(kv)%64)
P0=PZ+eY
aos=PF-PG&kx+int64(uint64(P0)>>(uint(eZ)%64))
*_u32(a,uint32(Ab))=uint32(aos)
aot=PZ-P0&kw
*_u32(a,uint32(z7))=uint32(aot)
P1=c4*eW+pQ*vv+iw*vt+i*pP+j*PV+PX>>(uint(eZ)%64)
P2=P1+ku
aou=P1-P2&kx
*_u32(a,uint32(Ai))=uint32(aou)
P3=PL-PM&PY+P2>>(uint(kv)%64)*19
P4=P3+eY
aov=PN-PO&kx+int64(uint64(P4)>>(uint(eZ)%64))
*_u32(a,uint32(Ac))=uint32(aov)
aow=P3-P4&kw
*_u32(a,uint32(z3))=uint32(aow)
rL=b+48
Fn36970(m,rL,l1,rL)
a=m.M
pI=b+96
Fn36970(m,pI,pI,rL)
a=m.M
Al=b+120
Am=b+108
An= *_i32(a,uint32(Am))
b9=1
c6=base.I64_extend_i32_s(An<<(uint(b9)%32))
vw=base.I64_extend_i32_s(An)
Ao=b+112
Ap= *_i32(a,uint32(Ao))
c7=base.I64_extend_i32_s(Ap)
Aq=b+104
Ar= *_i32(a,uint32(Aq))
iy=base.I64_extend_i32_s(Ar<<(uint(b9)%32))
As=b+116
rM= *_i32(a,uint32(As))
iz=base.I64_extend_i32_s(rM<<(uint(b9)%32))
At=b+100
Au= *_i32(a,uint32(At))
l=base.I64_extend_i32_s(Au<<(uint(b9)%32))
rN= *_i32(a,uint32(Al))
e0=base.I64_extend_i32_s(rN)
Av= *_i32(a,uint32(pI))
n=base.I64_extend_i32_s(Av<<(uint(b9)%32))
Aw=b+128
Ax= *_i32(a,uint32(Aw))
Ay=19
e1=base.I64_extend_i32_s(Ax*Ay)
pR=base.I64_extend_i32_s(Ax)
Az=b+132
AA= *_i32(a,uint32(Az))
rO=38
o=base.I64_extend_i32_s(AA*rO)
AB=b+124
rP= *_i32(a,uint32(AB))
vx=base.I64_extend_i32_s(rP<<(uint(b9)%32))
pS=base.I64_extend_i32_s(rM)
ky=base.I64_extend_i32_s(Ar)
kz=base.I64_extend_i32_s(rP*rO)
vy=base.I64_extend_i32_s(rP)
P5=l*c6+ky*ky+n*c7+kz*vy+e1*base.I64_extend_i32_s(rN<<(uint(b9)%32))+o*iz
e2=33554432
P6=P5+e2
e3=26
P7=l*c7+iy*vw+pS*n+e1*vx+o*e0+P6>>(uint(e3)%64)
kA=16777216
P8=P7+kA
kB=25
P9=c6*vw+c7*iy+iz*l+e0*n+e1*pR+o*vx+P8>>(uint(kB)%64)
Qa=P9+e2
kC=4227858432
aox=P9-Qa&kC
*_u32(a,uint32(Al))=uint32(aox)
Qb=base.I64_extend_i32_s(Au)
vz=base.I64_extend_i32_s(rN*Ay)
vA=base.I64_extend_i32_s(Ap<<(uint(b9)%32))
Qc=base.I64_extend_i32_s(Av)
Qd=base.I64_extend_i32_s(rM*rO)*pS+Qc*Qc+vz*vA+c6*kz+e1*iy+l*o
Qe=Qd+e2
Qf=iz*vz+n*Qb+c7*kz+e1*c6+o*ky+Qe>>(uint(e3)%64)
Qg=Qf+kA
Qh=n*ky+l*Qb+vz*e0+iz*kz+e1*vA+o*c6+Qg>>(uint(kB)%64)
Qi=Qh+e2
aoy=Qh-Qi&kC
*_u32(a,uint32(Aq))=uint32(aoy)
Qj=iy*pS+c7*c6+l*e0+n*vy+o*pR+Qa>>(uint(e3)%64)
Qk=Qj+kA
kD=4261412864
aoz=Qj-Qk&kD
*_u32(a,uint32(AB))=uint32(aoz)
Ql=n*vw+l*ky+e0*kz+e1*iz+o*c7+Qi>>(uint(e3)%64)
Qm=Ql+kA
aoA=Ql-Qm&kD
*_u32(a,uint32(Am))=uint32(aoA)
Qn=base.I64_extend_i32_s(AA)
Qo=e0*iy+c7*c7+c6*iz+l*vx+n*pR+o*Qn+Qk>>(uint(kB)%64)
Qp=Qo+e2
aoB=Qo-Qp&kC
*_u32(a,uint32(Aw))=uint32(aoB)
Qq= -67108864
Qr=P5-P6&Qq+Qm>>(uint(kB)%64)
Qs=Qr+e2
aoC=P7-P8&kD+int64(uint64(Qs)>>(uint(e3)%64))
*_u32(a,uint32(As))=uint32(aoC)
aoD=Qr-Qs&kC
*_u32(a,uint32(Ao))=uint32(aoD)
Qt=c6*e0+pS*vA+iy*vy+l*pR+n*Qn+Qp>>(uint(e3)%64)
Qu=Qt+kA
aoE=Qt-Qu&kD
*_u32(a,uint32(Az))=uint32(aoE)
Qv=Qd-Qe&Qq+Qu>>(uint(kB)%64)*19
Qw=Qv+e2
aoF=Qf-Qg&kD+int64(uint64(Qw)>>(uint(e3)%64))
*_u32(a,uint32(At))=uint32(aoF)
aoG=Qv-Qw&kC
*_u32(a,uint32(pI))=uint32(aoG)
rQ=b+96
AC=b+48
Fn36970(m,rQ,AC,rQ)
a=m.M
AD= *_i32(a,uint32(b+108))
ca=1
c8=base.I64_extend_i32_s(AD<<(uint(ca)%32))
vB=base.I64_extend_i32_s(AD)
AE= *_i32(a,uint32(b+112))
c9=base.I64_extend_i32_s(AE)
AF= *_i32(a,uint32(b+104))
iA=base.I64_extend_i32_s(AF<<(uint(ca)%32))
rR= *_i32(a,uint32(b+116))
iB=base.I64_extend_i32_s(rR<<(uint(ca)%32))
AG= *_i32(a,uint32(b+100))
p=base.I64_extend_i32_s(AG<<(uint(ca)%32))
rS= *_i32(a,uint32(b+120))
e4=base.I64_extend_i32_s(rS)
AH= *_i32(a,uint32(rQ))
q=base.I64_extend_i32_s(AH<<(uint(ca)%32))
AI= *_i32(a,uint32(b+128))
AJ=19
e5=base.I64_extend_i32_s(AI*AJ)
pT=base.I64_extend_i32_s(AI)
AK= *_i32(a,uint32(b+132))
rT=38
r=base.I64_extend_i32_s(AK*rT)
rU= *_i32(a,uint32(b+124))
vC=base.I64_extend_i32_s(rU<<(uint(ca)%32))
pU=base.I64_extend_i32_s(rR)
kE=base.I64_extend_i32_s(AF)
kF=base.I64_extend_i32_s(rU*rT)
vD=base.I64_extend_i32_s(rU)
Qx=p*c8+kE*kE+q*c9+kF*vD+e5*base.I64_extend_i32_s(rS<<(uint(ca)%32))+r*iB
e6=33554432
Qy=Qx+e6
e7=26
Qz=p*c9+iA*vB+pU*q+e5*vC+r*e4+Qy>>(uint(e7)%64)
kG=16777216
QA=Qz+kG
kH=25
QB=c8*vB+c9*iA+iB*p+e4*q+e5*pT+r*vC+QA>>(uint(kH)%64)
QC=QB+e6
kI=4227858432
aoH=QB-QC&kI
*_u32(a,uint32(b+72))=uint32(aoH)
QD=base.I64_extend_i32_s(AG)
vE=base.I64_extend_i32_s(rS*AJ)
vF=base.I64_extend_i32_s(AE<<(uint(ca)%32))
QE=base.I64_extend_i32_s(AH)
QF=base.I64_extend_i32_s(rR*rT)*pU+QE*QE+vE*vF+c8*kF+e5*iA+p*r
QG=QF+e6
QH=iB*vE+q*QD+c9*kF+e5*c8+r*kE+QG>>(uint(e7)%64)
QI=QH+kG
QJ=q*kE+p*QD+vE*e4+iB*kF+e5*vF+r*c8+QI>>(uint(kH)%64)
QK=QJ+e6
aoI=QJ-QK&kI
*_u32(a,uint32(b+56))=uint32(aoI)
QL=iA*pU+c9*c8+p*e4+q*vD+r*pT+QC>>(uint(e7)%64)
QM=QL+kG
kJ=4261412864
aoJ=QL-QM&kJ
*_u32(a,uint32(b+76))=uint32(aoJ)
QN=q*vB+p*kE+e4*kF+e5*iB+r*c9+QK>>(uint(e7)%64)
QO=QN+kG
aoK=QN-QO&kJ
*_u32(a,uint32(b+60))=uint32(aoK)
QP=base.I64_extend_i32_s(AK)
QQ=e4*iA+c9*c9+c8*iB+p*vC+q*pT+r*QP+QM>>(uint(kH)%64)
QR=QQ+e6
aoL=QQ-QR&kI
*_u32(a,uint32(b+80))=uint32(aoL)
QS= -67108864
QT=Qx-Qy&QS+QO>>(uint(kH)%64)
QU=QT+e6
aoM=Qz-QA&kJ+int64(uint64(QU)>>(uint(e7)%64))
*_u32(a,uint32(b+68))=uint32(aoM)
aoN=QT-QU&kI
*_u32(a,uint32(b+64))=uint32(aoN)
QV=c8*e4+pU*vF+iA*vD+p*pT+q*QP+QR>>(uint(e7)%64)
QW=QV+kG
aoO=QV-QW&kJ
*_u32(a,uint32(b+84))=uint32(aoO)
QX=QF-QG&QS+QW>>(uint(kH)%64)*19
QY=QX+e6
aoP=QH-QI&kJ+int64(uint64(QY)>>(uint(e7)%64))
*_u32(a,uint32(b+52))=uint32(aoP)
aoQ=QX-QY&kI
*_u32(a,uint32(AC))=uint32(aoQ)
AL=b+48
AM=b+72
AN=b+60
AO= *_i32(a,uint32(AN))
cb=1
da=base.I64_extend_i32_s(AO<<(uint(cb)%32))
vG=base.I64_extend_i32_s(AO)
AP=b+64
AQ= *_i32(a,uint32(AP))
db=base.I64_extend_i32_s(AQ)
AR=b+56
AS= *_i32(a,uint32(AR))
iC=base.I64_extend_i32_s(AS<<(uint(cb)%32))
AT=b+68
rV= *_i32(a,uint32(AT))
iD=base.I64_extend_i32_s(rV<<(uint(cb)%32))
AU=b+52
AV= *_i32(a,uint32(AU))
s=base.I64_extend_i32_s(AV<<(uint(cb)%32))
rW= *_i32(a,uint32(AM))
e8=base.I64_extend_i32_s(rW)
AW= *_i32(a,uint32(AL))
t=base.I64_extend_i32_s(AW<<(uint(cb)%32))
AX=b+80
AY= *_i32(a,uint32(AX))
AZ=19
e9=base.I64_extend_i32_s(AY*AZ)
pV=base.I64_extend_i32_s(AY)
A0=b+84
A1= *_i32(a,uint32(A0))
rX=38
u=base.I64_extend_i32_s(A1*rX)
A2=b+76
rY= *_i32(a,uint32(A2))
vH=base.I64_extend_i32_s(rY<<(uint(cb)%32))
pW=base.I64_extend_i32_s(rV)
kK=base.I64_extend_i32_s(AS)
kL=base.I64_extend_i32_s(rY*rX)
vI=base.I64_extend_i32_s(rY)
QZ=s*da+kK*kK+t*db+kL*vI+e9*base.I64_extend_i32_s(rW<<(uint(cb)%32))+u*iD
fa=33554432
Q0=QZ+fa
fb=26
Q1=s*db+iC*vG+pW*t+e9*vH+u*e8+Q0>>(uint(fb)%64)
kM=16777216
Q2=Q1+kM
kN=25
Q3=da*vG+db*iC+iD*s+e8*t+e9*pV+u*vH+Q2>>(uint(kN)%64)
Q4=Q3+fa
kO=4227858432
aoR=Q3-Q4&kO
*_u32(a,uint32(AM))=uint32(aoR)
Q5=base.I64_extend_i32_s(AV)
vJ=base.I64_extend_i32_s(rW*AZ)
vK=base.I64_extend_i32_s(AQ<<(uint(cb)%32))
Q6=base.I64_extend_i32_s(AW)
Q7=base.I64_extend_i32_s(rV*rX)*pW+Q6*Q6+vJ*vK+da*kL+e9*iC+s*u
Q8=Q7+fa
Q9=iD*vJ+t*Q5+db*kL+e9*da+u*kK+Q8>>(uint(fb)%64)
Ra=Q9+kM
Rb=t*kK+s*Q5+vJ*e8+iD*kL+e9*vK+u*da+Ra>>(uint(kN)%64)
Rc=Rb+fa
aoS=Rb-Rc&kO
*_u32(a,uint32(AR))=uint32(aoS)
Rd=iC*pW+db*da+s*e8+t*vI+u*pV+Q4>>(uint(fb)%64)
Re=Rd+kM
kP=4261412864
aoT=Rd-Re&kP
*_u32(a,uint32(A2))=uint32(aoT)
Rf=t*vG+s*kK+e8*kL+e9*iD+u*db+Rc>>(uint(fb)%64)
Rg=Rf+kM
aoU=Rf-Rg&kP
*_u32(a,uint32(AN))=uint32(aoU)
Rh=base.I64_extend_i32_s(A1)
Ri=e8*iC+db*db+da*iD+s*vH+t*pV+u*Rh+Re>>(uint(kN)%64)
Rj=Ri+fa
aoV=Ri-Rj&kO
*_u32(a,uint32(AX))=uint32(aoV)
Rk= -67108864
Rl=QZ-Q0&Rk+Rg>>(uint(kN)%64)
Rm=Rl+fa
aoW=Q1-Q2&kP+int64(uint64(Rm)>>(uint(fb)%64))
*_u32(a,uint32(AT))=uint32(aoW)
aoX=Rl-Rm&kO
*_u32(a,uint32(AP))=uint32(aoX)
Rn=da*e8+pW*vK+iC*vI+s*pV+t*Rh+Rj>>(uint(fb)%64)
Ro=Rn+kM
aoY=Rn-Ro&kP
*_u32(a,uint32(A0))=uint32(aoY)
Rp=Q7-Q8&Rk+Ro>>(uint(kN)%64)*19
Rq=Rp+fa
aoZ=Q9-Ra&kP+int64(uint64(Rq)>>(uint(fb)%64))
*_u32(a,uint32(AU))=uint32(aoZ)
ao0=Rp-Rq&kO
*_u32(a,uint32(AL))=uint32(ao0)
A3=b+48
A4=b+72
A5=b+60
A6= *_i32(a,uint32(A5))
cc=1
dc=base.I64_extend_i32_s(A6<<(uint(cc)%32))
vL=base.I64_extend_i32_s(A6)
A7=b+64
A8= *_i32(a,uint32(A7))
dd=base.I64_extend_i32_s(A8)
A9=b+56
Ba= *_i32(a,uint32(A9))
iE=base.I64_extend_i32_s(Ba<<(uint(cc)%32))
Bb=b+68
rZ= *_i32(a,uint32(Bb))
iF=base.I64_extend_i32_s(rZ<<(uint(cc)%32))
Bc=b+52
Bd= *_i32(a,uint32(Bc))
v=base.I64_extend_i32_s(Bd<<(uint(cc)%32))
r0= *_i32(a,uint32(A4))
fc=base.I64_extend_i32_s(r0)
Be= *_i32(a,uint32(A3))
w=base.I64_extend_i32_s(Be<<(uint(cc)%32))
Bf=b+80
Bg= *_i32(a,uint32(Bf))
Bh=19
fd=base.I64_extend_i32_s(Bg*Bh)
pX=base.I64_extend_i32_s(Bg)
Bi=b+84
Bj= *_i32(a,uint32(Bi))
r1=38
x=base.I64_extend_i32_s(Bj*r1)
Bk=b+76
r2= *_i32(a,uint32(Bk))
vM=base.I64_extend_i32_s(r2<<(uint(cc)%32))
pY=base.I64_extend_i32_s(rZ)
kQ=base.I64_extend_i32_s(Ba)
kR=base.I64_extend_i32_s(r2*r1)
vN=base.I64_extend_i32_s(r2)
Rr=v*dc+kQ*kQ+w*dd+kR*vN+fd*base.I64_extend_i32_s(r0<<(uint(cc)%32))+x*iF
fe=33554432
Rs=Rr+fe
ff=26
Rt=v*dd+iE*vL+pY*w+fd*vM+x*fc+Rs>>(uint(ff)%64)
kS=16777216
Ru=Rt+kS
kT=25
Rv=dc*vL+dd*iE+iF*v+fc*w+fd*pX+x*vM+Ru>>(uint(kT)%64)
Rw=Rv+fe
kU=4227858432
ao1=Rv-Rw&kU
*_u32(a,uint32(A4))=uint32(ao1)
Rx=base.I64_extend_i32_s(Bd)
vO=base.I64_extend_i32_s(r0*Bh)
vP=base.I64_extend_i32_s(A8<<(uint(cc)%32))
Ry=base.I64_extend_i32_s(Be)
Rz=base.I64_extend_i32_s(rZ*r1)*pY+Ry*Ry+vO*vP+dc*kR+fd*iE+v*x
RA=Rz+fe
RB=iF*vO+w*Rx+dd*kR+fd*dc+x*kQ+RA>>(uint(ff)%64)
RC=RB+kS
RD=w*kQ+v*Rx+vO*fc+iF*kR+fd*vP+x*dc+RC>>(uint(kT)%64)
RE=RD+fe
ao2=RD-RE&kU
*_u32(a,uint32(A9))=uint32(ao2)
RF=iE*pY+dd*dc+v*fc+w*vN+x*pX+Rw>>(uint(ff)%64)
RG=RF+kS
kV=4261412864
ao3=RF-RG&kV
*_u32(a,uint32(Bk))=uint32(ao3)
RH=w*vL+v*kQ+fc*kR+fd*iF+x*dd+RE>>(uint(ff)%64)
RI=RH+kS
ao4=RH-RI&kV
*_u32(a,uint32(A5))=uint32(ao4)
RJ=base.I64_extend_i32_s(Bj)
RK=fc*iE+dd*dd+dc*iF+v*vM+w*pX+x*RJ+RG>>(uint(kT)%64)
RL=RK+fe
ao5=RK-RL&kU
*_u32(a,uint32(Bf))=uint32(ao5)
RM= -67108864
RN=Rr-Rs&RM+RI>>(uint(kT)%64)
RO=RN+fe
ao6=Rt-Ru&kV+int64(uint64(RO)>>(uint(ff)%64))
*_u32(a,uint32(Bb))=uint32(ao6)
ao7=RN-RO&kU
*_u32(a,uint32(A7))=uint32(ao7)
RP=dc*fc+pY*vP+iE*vN+v*pX+w*RJ+RL>>(uint(ff)%64)
RQ=RP+kS
ao8=RP-RQ&kV
*_u32(a,uint32(Bi))=uint32(ao8)
RR=Rz-RA&RM+RQ>>(uint(kT)%64)*19
RS=RR+fe
ao9=RB-RC&kV+int64(uint64(RS)>>(uint(ff)%64))
*_u32(a,uint32(Bc))=uint32(ao9)
apa=RR-RS&kU
*_u32(a,uint32(A3))=uint32(apa)
Bl=b+48
Bm=b+72
Bn=b+60
Bo= *_i32(a,uint32(Bn))
cd=1
de=base.I64_extend_i32_s(Bo<<(uint(cd)%32))
vQ=base.I64_extend_i32_s(Bo)
Bp=b+64
Bq= *_i32(a,uint32(Bp))
df=base.I64_extend_i32_s(Bq)
Br=b+56
Bs= *_i32(a,uint32(Br))
iG=base.I64_extend_i32_s(Bs<<(uint(cd)%32))
Bt=b+68
r3= *_i32(a,uint32(Bt))
iH=base.I64_extend_i32_s(r3<<(uint(cd)%32))
Bu=b+52
Bv= *_i32(a,uint32(Bu))
y=base.I64_extend_i32_s(Bv<<(uint(cd)%32))
r4= *_i32(a,uint32(Bm))
fg=base.I64_extend_i32_s(r4)
Bw= *_i32(a,uint32(Bl))
z=base.I64_extend_i32_s(Bw<<(uint(cd)%32))
Bx=b+80
By= *_i32(a,uint32(Bx))
Bz=19
fh=base.I64_extend_i32_s(By*Bz)
pZ=base.I64_extend_i32_s(By)
BA=b+84
BB= *_i32(a,uint32(BA))
r5=38
A=base.I64_extend_i32_s(BB*r5)
BC=b+76
r6= *_i32(a,uint32(BC))
vR=base.I64_extend_i32_s(r6<<(uint(cd)%32))
p0=base.I64_extend_i32_s(r3)
kW=base.I64_extend_i32_s(Bs)
kX=base.I64_extend_i32_s(r6*r5)
vS=base.I64_extend_i32_s(r6)
RT=y*de+kW*kW+z*df+kX*vS+fh*base.I64_extend_i32_s(r4<<(uint(cd)%32))+A*iH
fi=33554432
RU=RT+fi
fj=26
RV=y*df+iG*vQ+p0*z+fh*vR+A*fg+RU>>(uint(fj)%64)
kY=16777216
RW=RV+kY
kZ=25
RX=de*vQ+df*iG+iH*y+fg*z+fh*pZ+A*vR+RW>>(uint(kZ)%64)
RY=RX+fi
k0=4227858432
apb=RX-RY&k0
*_u32(a,uint32(Bm))=uint32(apb)
RZ=base.I64_extend_i32_s(Bv)
vT=base.I64_extend_i32_s(r4*Bz)
vU=base.I64_extend_i32_s(Bq<<(uint(cd)%32))
R0=base.I64_extend_i32_s(Bw)
R1=base.I64_extend_i32_s(r3*r5)*p0+R0*R0+vT*vU+de*kX+fh*iG+y*A
R2=R1+fi
R3=iH*vT+z*RZ+df*kX+fh*de+A*kW+R2>>(uint(fj)%64)
R4=R3+kY
R5=z*kW+y*RZ+vT*fg+iH*kX+fh*vU+A*de+R4>>(uint(kZ)%64)
R6=R5+fi
apc=R5-R6&k0
*_u32(a,uint32(Br))=uint32(apc)
R7=iG*p0+df*de+y*fg+z*vS+A*pZ+RY>>(uint(fj)%64)
R8=R7+kY
k1=4261412864
apd=R7-R8&k1
*_u32(a,uint32(BC))=uint32(apd)
R9=z*vQ+y*kW+fg*kX+fh*iH+A*df+R6>>(uint(fj)%64)
Sa=R9+kY
ape=R9-Sa&k1
*_u32(a,uint32(Bn))=uint32(ape)
Sb=base.I64_extend_i32_s(BB)
Sc=fg*iG+df*df+de*iH+y*vR+z*pZ+A*Sb+R8>>(uint(kZ)%64)
Sd=Sc+fi
apf=Sc-Sd&k0
*_u32(a,uint32(Bx))=uint32(apf)
Se= -67108864
Sf=RT-RU&Se+Sa>>(uint(kZ)%64)
Sg=Sf+fi
apg=RV-RW&k1+int64(uint64(Sg)>>(uint(fj)%64))
*_u32(a,uint32(Bt))=uint32(apg)
aph=Sf-Sg&k0
*_u32(a,uint32(Bp))=uint32(aph)
Sh=de*fg+p0*vU+iG*vS+y*pZ+z*Sb+Sd>>(uint(fj)%64)
Si=Sh+kY
api=Sh-Si&k1
*_u32(a,uint32(BA))=uint32(api)
Sj=R1-R2&Se+Si>>(uint(kZ)%64)*19
Sk=Sj+fi
apj=R3-R4&k1+int64(uint64(Sk)>>(uint(fj)%64))
*_u32(a,uint32(Bu))=uint32(apj)
apk=Sj-Sk&k0
*_u32(a,uint32(Bl))=uint32(apk)
BD=b+48
BE=b+72
BF=b+60
BG= *_i32(a,uint32(BF))
ce=1
dg=base.I64_extend_i32_s(BG<<(uint(ce)%32))
vV=base.I64_extend_i32_s(BG)
BH=b+64
BI= *_i32(a,uint32(BH))
dh=base.I64_extend_i32_s(BI)
BJ=b+56
BK= *_i32(a,uint32(BJ))
iI=base.I64_extend_i32_s(BK<<(uint(ce)%32))
BL=b+68
r7= *_i32(a,uint32(BL))
iJ=base.I64_extend_i32_s(r7<<(uint(ce)%32))
BM=b+52
BN= *_i32(a,uint32(BM))
B=base.I64_extend_i32_s(BN<<(uint(ce)%32))
r8= *_i32(a,uint32(BE))
fk=base.I64_extend_i32_s(r8)
BO= *_i32(a,uint32(BD))
C=base.I64_extend_i32_s(BO<<(uint(ce)%32))
BP=b+80
BQ= *_i32(a,uint32(BP))
BR=19
fl=base.I64_extend_i32_s(BQ*BR)
p1=base.I64_extend_i32_s(BQ)
BS=b+84
BT= *_i32(a,uint32(BS))
r9=38
D=base.I64_extend_i32_s(BT*r9)
BU=b+76
sa= *_i32(a,uint32(BU))
vW=base.I64_extend_i32_s(sa<<(uint(ce)%32))
p2=base.I64_extend_i32_s(r7)
k2=base.I64_extend_i32_s(BK)
k3=base.I64_extend_i32_s(sa*r9)
vX=base.I64_extend_i32_s(sa)
Sl=B*dg+k2*k2+C*dh+k3*vX+fl*base.I64_extend_i32_s(r8<<(uint(ce)%32))+D*iJ
fm=33554432
Sm=Sl+fm
fn=26
Sn=B*dh+iI*vV+p2*C+fl*vW+D*fk+Sm>>(uint(fn)%64)
k4=16777216
So=Sn+k4
k5=25
Sp=dg*vV+dh*iI+iJ*B+fk*C+fl*p1+D*vW+So>>(uint(k5)%64)
Sq=Sp+fm
k6=4227858432
apl=Sp-Sq&k6
*_u32(a,uint32(BE))=uint32(apl)
Sr=base.I64_extend_i32_s(BN)
vY=base.I64_extend_i32_s(r8*BR)
vZ=base.I64_extend_i32_s(BI<<(uint(ce)%32))
Ss=base.I64_extend_i32_s(BO)
St=base.I64_extend_i32_s(r7*r9)*p2+Ss*Ss+vY*vZ+dg*k3+fl*iI+B*D
Su=St+fm
Sv=iJ*vY+C*Sr+dh*k3+fl*dg+D*k2+Su>>(uint(fn)%64)
Sw=Sv+k4
Sx=C*k2+B*Sr+vY*fk+iJ*k3+fl*vZ+D*dg+Sw>>(uint(k5)%64)
Sy=Sx+fm
apm=Sx-Sy&k6
*_u32(a,uint32(BJ))=uint32(apm)
Sz=iI*p2+dh*dg+B*fk+C*vX+D*p1+Sq>>(uint(fn)%64)
SA=Sz+k4
k7=4261412864
apn=Sz-SA&k7
*_u32(a,uint32(BU))=uint32(apn)
SB=C*vV+B*k2+fk*k3+fl*iJ+D*dh+Sy>>(uint(fn)%64)
SC=SB+k4
apo=SB-SC&k7
*_u32(a,uint32(BF))=uint32(apo)
SD=base.I64_extend_i32_s(BT)
SE=fk*iI+dh*dh+dg*iJ+B*vW+C*p1+D*SD+SA>>(uint(k5)%64)
SF=SE+fm
app=SE-SF&k6
*_u32(a,uint32(BP))=uint32(app)
SG= -67108864
SH=Sl-Sm&SG+SC>>(uint(k5)%64)
SI=SH+fm
apq=Sn-So&k7+int64(uint64(SI)>>(uint(fn)%64))
*_u32(a,uint32(BL))=uint32(apq)
apr=SH-SI&k6
*_u32(a,uint32(BH))=uint32(apr)
SJ=dg*fk+p2*vZ+iI*vX+B*p1+C*SD+SF>>(uint(fn)%64)
SK=SJ+k4
aps=SJ-SK&k7
*_u32(a,uint32(BS))=uint32(aps)
SL=St-Su&SG+SK>>(uint(k5)%64)*19
SM=SL+fm
apt=Sv-Sw&k7+int64(uint64(SM)>>(uint(fn)%64))
*_u32(a,uint32(BM))=uint32(apt)
apu=SL-SM&k6
*_u32(a,uint32(BD))=uint32(apu)
sb=b+96
BV=b+48
Fn36970(m,sb,BV,sb)
a=m.M
BW= *_i32(a,uint32(b+108))
cf=1
di=base.I64_extend_i32_s(BW<<(uint(cf)%32))
v0=base.I64_extend_i32_s(BW)
BX= *_i32(a,uint32(b+112))
dj=base.I64_extend_i32_s(BX)
BY= *_i32(a,uint32(b+104))
iK=base.I64_extend_i32_s(BY<<(uint(cf)%32))
sc= *_i32(a,uint32(b+116))
iL=base.I64_extend_i32_s(sc<<(uint(cf)%32))
BZ= *_i32(a,uint32(b+100))
E=base.I64_extend_i32_s(BZ<<(uint(cf)%32))
sd= *_i32(a,uint32(b+120))
fo=base.I64_extend_i32_s(sd)
B0= *_i32(a,uint32(sb))
F=base.I64_extend_i32_s(B0<<(uint(cf)%32))
B1= *_i32(a,uint32(b+128))
B2=19
fp=base.I64_extend_i32_s(B1*B2)
p3=base.I64_extend_i32_s(B1)
B3= *_i32(a,uint32(b+132))
se=38
G=base.I64_extend_i32_s(B3*se)
sf= *_i32(a,uint32(b+124))
v1=base.I64_extend_i32_s(sf<<(uint(cf)%32))
p4=base.I64_extend_i32_s(sc)
k8=base.I64_extend_i32_s(BY)
k9=base.I64_extend_i32_s(sf*se)
v2=base.I64_extend_i32_s(sf)
SN=E*di+k8*k8+F*dj+k9*v2+fp*base.I64_extend_i32_s(sd<<(uint(cf)%32))+G*iL
fq=33554432
SO=SN+fq
fr=26
SP=E*dj+iK*v0+p4*F+fp*v1+G*fo+SO>>(uint(fr)%64)
la=16777216
SQ=SP+la
lb=25
SR=di*v0+dj*iK+iL*E+fo*F+fp*p3+G*v1+SQ>>(uint(lb)%64)
SS=SR+fq
lc=4227858432
apv=SR-SS&lc
*_u32(a,uint32(b+72))=uint32(apv)
ST=base.I64_extend_i32_s(BZ)
v3=base.I64_extend_i32_s(sd*B2)
v4=base.I64_extend_i32_s(BX<<(uint(cf)%32))
SU=base.I64_extend_i32_s(B0)
SV=base.I64_extend_i32_s(sc*se)*p4+SU*SU+v3*v4+di*k9+fp*iK+E*G
SW=SV+fq
SX=iL*v3+F*ST+dj*k9+fp*di+G*k8+SW>>(uint(fr)%64)
SY=SX+la
SZ=F*k8+E*ST+v3*fo+iL*k9+fp*v4+G*di+SY>>(uint(lb)%64)
S0=SZ+fq
apw=SZ-S0&lc
*_u32(a,uint32(b+56))=uint32(apw)
S1=iK*p4+dj*di+E*fo+F*v2+G*p3+SS>>(uint(fr)%64)
S2=S1+la
ld=4261412864
apx=S1-S2&ld
*_u32(a,uint32(b+76))=uint32(apx)
S3=F*v0+E*k8+fo*k9+fp*iL+G*dj+S0>>(uint(fr)%64)
S4=S3+la
apy=S3-S4&ld
*_u32(a,uint32(b+60))=uint32(apy)
S5=base.I64_extend_i32_s(B3)
S6=fo*iK+dj*dj+di*iL+E*v1+F*p3+G*S5+S2>>(uint(lb)%64)
S7=S6+fq
apz=S6-S7&lc
*_u32(a,uint32(b+80))=uint32(apz)
S8= -67108864
S9=SN-SO&S8+S4>>(uint(lb)%64)
Ta=S9+fq
apA=SP-SQ&ld+int64(uint64(Ta)>>(uint(fr)%64))
*_u32(a,uint32(b+68))=uint32(apA)
apB=S9-Ta&lc
*_u32(a,uint32(b+64))=uint32(apB)
Tb=di*fo+p4*v4+iK*v2+E*p3+F*S5+S7>>(uint(fr)%64)
Tc=Tb+la
apC=Tb-Tc&ld
*_u32(a,uint32(b+84))=uint32(apC)
Td=SV-SW&S8+Tc>>(uint(lb)%64)*19
Te=Td+fq
apD=SX-SY&ld+int64(uint64(Te)>>(uint(fr)%64))
*_u32(a,uint32(b+52))=uint32(apD)
apE=Td-Te&lc
*_u32(a,uint32(BV))=uint32(apE)
B4=b+48
B5=b+72
B6=b+60
B7= *_i32(a,uint32(B6))
cg=1
dk=base.I64_extend_i32_s(B7<<(uint(cg)%32))
v5=base.I64_extend_i32_s(B7)
B8=b+64
B9= *_i32(a,uint32(B8))
dl=base.I64_extend_i32_s(B9)
Ca=b+56
Cb= *_i32(a,uint32(Ca))
iM=base.I64_extend_i32_s(Cb<<(uint(cg)%32))
Cc=b+68
sg= *_i32(a,uint32(Cc))
iN=base.I64_extend_i32_s(sg<<(uint(cg)%32))
Cd=b+52
Ce= *_i32(a,uint32(Cd))
H=base.I64_extend_i32_s(Ce<<(uint(cg)%32))
sh= *_i32(a,uint32(B5))
fs=base.I64_extend_i32_s(sh)
Cf= *_i32(a,uint32(B4))
I=base.I64_extend_i32_s(Cf<<(uint(cg)%32))
Cg=b+80
Ch= *_i32(a,uint32(Cg))
Ci=19
ft=base.I64_extend_i32_s(Ch*Ci)
p5=base.I64_extend_i32_s(Ch)
Cj=b+84
Ck= *_i32(a,uint32(Cj))
si=38
J=base.I64_extend_i32_s(Ck*si)
Cl=b+76
sj= *_i32(a,uint32(Cl))
v6=base.I64_extend_i32_s(sj<<(uint(cg)%32))
p6=base.I64_extend_i32_s(sg)
le=base.I64_extend_i32_s(Cb)
lf=base.I64_extend_i32_s(sj*si)
v7=base.I64_extend_i32_s(sj)
Tf=H*dk+le*le+I*dl+lf*v7+ft*base.I64_extend_i32_s(sh<<(uint(cg)%32))+J*iN
fu=33554432
Tg=Tf+fu
fv=26
Th=H*dl+iM*v5+p6*I+ft*v6+J*fs+Tg>>(uint(fv)%64)
lg=16777216
Ti=Th+lg
lh=25
Tj=dk*v5+dl*iM+iN*H+fs*I+ft*p5+J*v6+Ti>>(uint(lh)%64)
Tk=Tj+fu
li=4227858432
apF=Tj-Tk&li
*_u32(a,uint32(B5))=uint32(apF)
Tl=base.I64_extend_i32_s(Ce)
v8=base.I64_extend_i32_s(sh*Ci)
v9=base.I64_extend_i32_s(B9<<(uint(cg)%32))
Tm=base.I64_extend_i32_s(Cf)
Tn=base.I64_extend_i32_s(sg*si)*p6+Tm*Tm+v8*v9+dk*lf+ft*iM+H*J
To=Tn+fu
Tp=iN*v8+I*Tl+dl*lf+ft*dk+J*le+To>>(uint(fv)%64)
Tq=Tp+lg
Tr=I*le+H*Tl+v8*fs+iN*lf+ft*v9+J*dk+Tq>>(uint(lh)%64)
Ts=Tr+fu
apG=Tr-Ts&li
*_u32(a,uint32(Ca))=uint32(apG)
Tt=iM*p6+dl*dk+H*fs+I*v7+J*p5+Tk>>(uint(fv)%64)
Tu=Tt+lg
lj=4261412864
apH=Tt-Tu&lj
*_u32(a,uint32(Cl))=uint32(apH)
Tv=I*v5+H*le+fs*lf+ft*iN+J*dl+Ts>>(uint(fv)%64)
Tw=Tv+lg
apI=Tv-Tw&lj
*_u32(a,uint32(B6))=uint32(apI)
Tx=base.I64_extend_i32_s(Ck)
Ty=fs*iM+dl*dl+dk*iN+H*v6+I*p5+J*Tx+Tu>>(uint(lh)%64)
Tz=Ty+fu
apJ=Ty-Tz&li
*_u32(a,uint32(Cg))=uint32(apJ)
TA= -67108864
TB=Tf-Tg&TA+Tw>>(uint(lh)%64)
TC=TB+fu
apK=Th-Ti&lj+int64(uint64(TC)>>(uint(fv)%64))
*_u32(a,uint32(Cc))=uint32(apK)
apL=TB-TC&li
*_u32(a,uint32(B8))=uint32(apL)
TD=dk*fs+p6*v9+iM*v7+H*p5+I*Tx+Tz>>(uint(fv)%64)
TE=TD+lg
apM=TD-TE&lj
*_u32(a,uint32(Cj))=uint32(apM)
TF=Tn-To&TA+TE>>(uint(lh)%64)*19
TG=TF+fu
apN=Tp-Tq&lj+int64(uint64(TG)>>(uint(fv)%64))
*_u32(a,uint32(Cd))=uint32(apN)
apO=TF-TG&li
*_u32(a,uint32(B4))=uint32(apO)
Cm=b+48
Cn=b+72
Co=b+60
Cp= *_i32(a,uint32(Co))
ch=1
dm=base.I64_extend_i32_s(Cp<<(uint(ch)%32))
wa=base.I64_extend_i32_s(Cp)
Cq=b+64
Cr= *_i32(a,uint32(Cq))
dn=base.I64_extend_i32_s(Cr)
Cs=b+56
Ct= *_i32(a,uint32(Cs))
iO=base.I64_extend_i32_s(Ct<<(uint(ch)%32))
Cu=b+68
sk= *_i32(a,uint32(Cu))
iP=base.I64_extend_i32_s(sk<<(uint(ch)%32))
Cv=b+52
Cw= *_i32(a,uint32(Cv))
K=base.I64_extend_i32_s(Cw<<(uint(ch)%32))
sl= *_i32(a,uint32(Cn))
fw=base.I64_extend_i32_s(sl)
Cx= *_i32(a,uint32(Cm))
L=base.I64_extend_i32_s(Cx<<(uint(ch)%32))
Cy=b+80
Cz= *_i32(a,uint32(Cy))
CA=19
fx=base.I64_extend_i32_s(Cz*CA)
p7=base.I64_extend_i32_s(Cz)
CB=b+84
CC= *_i32(a,uint32(CB))
sm=38
N=base.I64_extend_i32_s(CC*sm)
CD=b+76
sn= *_i32(a,uint32(CD))
wb=base.I64_extend_i32_s(sn<<(uint(ch)%32))
p8=base.I64_extend_i32_s(sk)
lk=base.I64_extend_i32_s(Ct)
ll=base.I64_extend_i32_s(sn*sm)
wc=base.I64_extend_i32_s(sn)
TH=K*dm+lk*lk+L*dn+ll*wc+fx*base.I64_extend_i32_s(sl<<(uint(ch)%32))+N*iP
fy=33554432
TI=TH+fy
fz=26
TJ=K*dn+iO*wa+p8*L+fx*wb+N*fw+TI>>(uint(fz)%64)
lm=16777216
TK=TJ+lm
ln=25
TL=dm*wa+dn*iO+iP*K+fw*L+fx*p7+N*wb+TK>>(uint(ln)%64)
TM=TL+fy
lo=4227858432
apP=TL-TM&lo
*_u32(a,uint32(Cn))=uint32(apP)
TN=base.I64_extend_i32_s(Cw)
wd=base.I64_extend_i32_s(sl*CA)
we=base.I64_extend_i32_s(Cr<<(uint(ch)%32))
TO=base.I64_extend_i32_s(Cx)
TP=base.I64_extend_i32_s(sk*sm)*p8+TO*TO+wd*we+dm*ll+fx*iO+K*N
TQ=TP+fy
TR=iP*wd+L*TN+dn*ll+fx*dm+N*lk+TQ>>(uint(fz)%64)
TS=TR+lm
TT=L*lk+K*TN+wd*fw+iP*ll+fx*we+N*dm+TS>>(uint(ln)%64)
TU=TT+fy
apQ=TT-TU&lo
*_u32(a,uint32(Cs))=uint32(apQ)
TV=iO*p8+dn*dm+K*fw+L*wc+N*p7+TM>>(uint(fz)%64)
TW=TV+lm
lp=4261412864
apR=TV-TW&lp
*_u32(a,uint32(CD))=uint32(apR)
TX=L*wa+K*lk+fw*ll+fx*iP+N*dn+TU>>(uint(fz)%64)
TY=TX+lm
apS=TX-TY&lp
*_u32(a,uint32(Co))=uint32(apS)
TZ=base.I64_extend_i32_s(CC)
T0=fw*iO+dn*dn+dm*iP+K*wb+L*p7+N*TZ+TW>>(uint(ln)%64)
T1=T0+fy
apT=T0-T1&lo
*_u32(a,uint32(Cy))=uint32(apT)
T2= -67108864
T3=TH-TI&T2+TY>>(uint(ln)%64)
T4=T3+fy
apU=TJ-TK&lp+int64(uint64(T4)>>(uint(fz)%64))
*_u32(a,uint32(Cu))=uint32(apU)
apV=T3-T4&lo
*_u32(a,uint32(Cq))=uint32(apV)
T5=dm*fw+p8*we+iO*wc+K*p7+L*TZ+T1>>(uint(fz)%64)
T6=T5+lm
apW=T5-T6&lp
*_u32(a,uint32(CB))=uint32(apW)
T7=TP-TQ&T2+T6>>(uint(ln)%64)*19
T8=T7+fy
apX=TR-TS&lp+int64(uint64(T8)>>(uint(fz)%64))
*_u32(a,uint32(Cv))=uint32(apX)
apY=T7-T8&lo
*_u32(a,uint32(Cm))=uint32(apY)
CE=b+48
CF=b+72
CG=b+60
CH= *_i32(a,uint32(CG))
ci=1
do=base.I64_extend_i32_s(CH<<(uint(ci)%32))
wf=base.I64_extend_i32_s(CH)
CI=b+64
CJ= *_i32(a,uint32(CI))
dp=base.I64_extend_i32_s(CJ)
CK=b+56
CL= *_i32(a,uint32(CK))
iQ=base.I64_extend_i32_s(CL<<(uint(ci)%32))
CM=b+68
so= *_i32(a,uint32(CM))
iR=base.I64_extend_i32_s(so<<(uint(ci)%32))
CN=b+52
CO= *_i32(a,uint32(CN))
O=base.I64_extend_i32_s(CO<<(uint(ci)%32))
sp= *_i32(a,uint32(CF))
fA=base.I64_extend_i32_s(sp)
CP= *_i32(a,uint32(CE))
P=base.I64_extend_i32_s(CP<<(uint(ci)%32))
CQ=b+80
CR= *_i32(a,uint32(CQ))
CS=19
fB=base.I64_extend_i32_s(CR*CS)
p9=base.I64_extend_i32_s(CR)
CT=b+84
CU= *_i32(a,uint32(CT))
sq=38
Q=base.I64_extend_i32_s(CU*sq)
CV=b+76
sr= *_i32(a,uint32(CV))
wg=base.I64_extend_i32_s(sr<<(uint(ci)%32))
qa=base.I64_extend_i32_s(so)
lq=base.I64_extend_i32_s(CL)
lr=base.I64_extend_i32_s(sr*sq)
wh=base.I64_extend_i32_s(sr)
T9=O*do+lq*lq+P*dp+lr*wh+fB*base.I64_extend_i32_s(sp<<(uint(ci)%32))+Q*iR
fC=33554432
Ua=T9+fC
fD=26
Ub=O*dp+iQ*wf+qa*P+fB*wg+Q*fA+Ua>>(uint(fD)%64)
ls=16777216
Uc=Ub+ls
lt=25
Ud=do*wf+dp*iQ+iR*O+fA*P+fB*p9+Q*wg+Uc>>(uint(lt)%64)
Ue=Ud+fC
lu=4227858432
apZ=Ud-Ue&lu
*_u32(a,uint32(CF))=uint32(apZ)
Uf=base.I64_extend_i32_s(CO)
wi=base.I64_extend_i32_s(sp*CS)
wj=base.I64_extend_i32_s(CJ<<(uint(ci)%32))
Ug=base.I64_extend_i32_s(CP)
Uh=base.I64_extend_i32_s(so*sq)*qa+Ug*Ug+wi*wj+do*lr+fB*iQ+O*Q
Ui=Uh+fC
Uj=iR*wi+P*Uf+dp*lr+fB*do+Q*lq+Ui>>(uint(fD)%64)
Uk=Uj+ls
Ul=P*lq+O*Uf+wi*fA+iR*lr+fB*wj+Q*do+Uk>>(uint(lt)%64)
Um=Ul+fC
ap0=Ul-Um&lu
*_u32(a,uint32(CK))=uint32(ap0)
Un=iQ*qa+dp*do+O*fA+P*wh+Q*p9+Ue>>(uint(fD)%64)
Uo=Un+ls
lv=4261412864
ap1=Un-Uo&lv
*_u32(a,uint32(CV))=uint32(ap1)
Up=P*wf+O*lq+fA*lr+fB*iR+Q*dp+Um>>(uint(fD)%64)
Uq=Up+ls
ap2=Up-Uq&lv
*_u32(a,uint32(CG))=uint32(ap2)
Ur=base.I64_extend_i32_s(CU)
Us=fA*iQ+dp*dp+do*iR+O*wg+P*p9+Q*Ur+Uo>>(uint(lt)%64)
Ut=Us+fC
ap3=Us-Ut&lu
*_u32(a,uint32(CQ))=uint32(ap3)
Uu= -67108864
Uv=T9-Ua&Uu+Uq>>(uint(lt)%64)
Uw=Uv+fC
ap4=Ub-Uc&lv+int64(uint64(Uw)>>(uint(fD)%64))
*_u32(a,uint32(CM))=uint32(ap4)
ap5=Uv-Uw&lu
*_u32(a,uint32(CI))=uint32(ap5)
Ux=do*fA+qa*wj+iQ*wh+O*p9+P*Ur+Ut>>(uint(fD)%64)
Uy=Ux+ls
ap6=Ux-Uy&lv
*_u32(a,uint32(CT))=uint32(ap6)
Uz=Uh-Ui&Uu+Uy>>(uint(lt)%64)*19
UA=Uz+fC
ap7=Uj-Uk&lv+int64(uint64(UA)>>(uint(fD)%64))
*_u32(a,uint32(CN))=uint32(ap7)
ap8=Uz-UA&lu
*_u32(a,uint32(CE))=uint32(ap8)
CW=b+48
CX=b+72
CY=b+60
CZ= *_i32(a,uint32(CY))
cj=1
dq=base.I64_extend_i32_s(CZ<<(uint(cj)%32))
wk=base.I64_extend_i32_s(CZ)
C0=b+64
C1= *_i32(a,uint32(C0))
dr=base.I64_extend_i32_s(C1)
C2=b+56
C3= *_i32(a,uint32(C2))
iS=base.I64_extend_i32_s(C3<<(uint(cj)%32))
C4=b+68
ss= *_i32(a,uint32(C4))
iT=base.I64_extend_i32_s(ss<<(uint(cj)%32))
C5=b+52
C6= *_i32(a,uint32(C5))
R=base.I64_extend_i32_s(C6<<(uint(cj)%32))
st= *_i32(a,uint32(CX))
fE=base.I64_extend_i32_s(st)
C7= *_i32(a,uint32(CW))
S=base.I64_extend_i32_s(C7<<(uint(cj)%32))
C8=b+80
C9= *_i32(a,uint32(C8))
Da=19
fF=base.I64_extend_i32_s(C9*Da)
qb=base.I64_extend_i32_s(C9)
Db=b+84
Dc= *_i32(a,uint32(Db))
su=38
T=base.I64_extend_i32_s(Dc*su)
Dd=b+76
sv= *_i32(a,uint32(Dd))
wl=base.I64_extend_i32_s(sv<<(uint(cj)%32))
qc=base.I64_extend_i32_s(ss)
lw=base.I64_extend_i32_s(C3)
lx=base.I64_extend_i32_s(sv*su)
wm=base.I64_extend_i32_s(sv)
UB=R*dq+lw*lw+S*dr+lx*wm+fF*base.I64_extend_i32_s(st<<(uint(cj)%32))+T*iT
fG=33554432
UC=UB+fG
fH=26
UD=R*dr+iS*wk+qc*S+fF*wl+T*fE+UC>>(uint(fH)%64)
ly=16777216
UE=UD+ly
lz=25
UF=dq*wk+dr*iS+iT*R+fE*S+fF*qb+T*wl+UE>>(uint(lz)%64)
UG=UF+fG
lA=4227858432
ap9=UF-UG&lA
*_u32(a,uint32(CX))=uint32(ap9)
UH=base.I64_extend_i32_s(C6)
wn=base.I64_extend_i32_s(st*Da)
wo=base.I64_extend_i32_s(C1<<(uint(cj)%32))
UI=base.I64_extend_i32_s(C7)
UJ=base.I64_extend_i32_s(ss*su)*qc+UI*UI+wn*wo+dq*lx+fF*iS+R*T
UK=UJ+fG
UL=iT*wn+S*UH+dr*lx+fF*dq+T*lw+UK>>(uint(fH)%64)
UM=UL+ly
UN=S*lw+R*UH+wn*fE+iT*lx+fF*wo+T*dq+UM>>(uint(lz)%64)
UO=UN+fG
aqa=UN-UO&lA
*_u32(a,uint32(C2))=uint32(aqa)
UP=iS*qc+dr*dq+R*fE+S*wm+T*qb+UG>>(uint(fH)%64)
UQ=UP+ly
lB=4261412864
aqb=UP-UQ&lB
*_u32(a,uint32(Dd))=uint32(aqb)
UR=S*wk+R*lw+fE*lx+fF*iT+T*dr+UO>>(uint(fH)%64)
US=UR+ly
aqc=UR-US&lB
*_u32(a,uint32(CY))=uint32(aqc)
UT=base.I64_extend_i32_s(Dc)
UU=fE*iS+dr*dr+dq*iT+R*wl+S*qb+T*UT+UQ>>(uint(lz)%64)
UV=UU+fG
aqd=UU-UV&lA
*_u32(a,uint32(C8))=uint32(aqd)
UW= -67108864
UX=UB-UC&UW+US>>(uint(lz)%64)
UY=UX+fG
aqe=UD-UE&lB+int64(uint64(UY)>>(uint(fH)%64))
*_u32(a,uint32(C4))=uint32(aqe)
aqf=UX-UY&lA
*_u32(a,uint32(C0))=uint32(aqf)
UZ=dq*fE+qc*wo+iS*wm+R*qb+S*UT+UV>>(uint(fH)%64)
U0=UZ+ly
aqg=UZ-U0&lB
*_u32(a,uint32(Db))=uint32(aqg)
U1=UJ-UK&UW+U0>>(uint(lz)%64)*19
U2=U1+fG
aqh=UL-UM&lB+int64(uint64(U2)>>(uint(fH)%64))
*_u32(a,uint32(C5))=uint32(aqh)
aqi=U1-U2&lA
*_u32(a,uint32(CW))=uint32(aqi)
De=b+48
Df=b+72
Dg=b+60
Dh= *_i32(a,uint32(Dg))
ck=1
ds=base.I64_extend_i32_s(Dh<<(uint(ck)%32))
wp=base.I64_extend_i32_s(Dh)
Di=b+64
Dj= *_i32(a,uint32(Di))
dt=base.I64_extend_i32_s(Dj)
Dk=b+56
Dl= *_i32(a,uint32(Dk))
iU=base.I64_extend_i32_s(Dl<<(uint(ck)%32))
Dm=b+68
sw= *_i32(a,uint32(Dm))
iV=base.I64_extend_i32_s(sw<<(uint(ck)%32))
Dn=b+52
Do= *_i32(a,uint32(Dn))
U=base.I64_extend_i32_s(Do<<(uint(ck)%32))
sx= *_i32(a,uint32(Df))
fI=base.I64_extend_i32_s(sx)
Dp= *_i32(a,uint32(De))
V=base.I64_extend_i32_s(Dp<<(uint(ck)%32))
Dq=b+80
Dr= *_i32(a,uint32(Dq))
Ds=19
fJ=base.I64_extend_i32_s(Dr*Ds)
qd=base.I64_extend_i32_s(Dr)
Dt=b+84
Du= *_i32(a,uint32(Dt))
sy=38
W=base.I64_extend_i32_s(Du*sy)
Dv=b+76
sz= *_i32(a,uint32(Dv))
wq=base.I64_extend_i32_s(sz<<(uint(ck)%32))
qe=base.I64_extend_i32_s(sw)
lC=base.I64_extend_i32_s(Dl)
lD=base.I64_extend_i32_s(sz*sy)
wr=base.I64_extend_i32_s(sz)
U3=U*ds+lC*lC+V*dt+lD*wr+fJ*base.I64_extend_i32_s(sx<<(uint(ck)%32))+W*iV
fK=33554432
U4=U3+fK
fL=26
U5=U*dt+iU*wp+qe*V+fJ*wq+W*fI+U4>>(uint(fL)%64)
lE=16777216
U6=U5+lE
lF=25
U7=ds*wp+dt*iU+iV*U+fI*V+fJ*qd+W*wq+U6>>(uint(lF)%64)
U8=U7+fK
lG=4227858432
aqj=U7-U8&lG
*_u32(a,uint32(Df))=uint32(aqj)
U9=base.I64_extend_i32_s(Do)
ws=base.I64_extend_i32_s(sx*Ds)
wt=base.I64_extend_i32_s(Dj<<(uint(ck)%32))
Va=base.I64_extend_i32_s(Dp)
Vb=base.I64_extend_i32_s(sw*sy)*qe+Va*Va+ws*wt+ds*lD+fJ*iU+U*W
Vc=Vb+fK
Vd=iV*ws+V*U9+dt*lD+fJ*ds+W*lC+Vc>>(uint(fL)%64)
Ve=Vd+lE
Vf=V*lC+U*U9+ws*fI+iV*lD+fJ*wt+W*ds+Ve>>(uint(lF)%64)
Vg=Vf+fK
aqk=Vf-Vg&lG
*_u32(a,uint32(Dk))=uint32(aqk)
Vh=iU*qe+dt*ds+U*fI+V*wr+W*qd+U8>>(uint(fL)%64)
Vi=Vh+lE
lH=4261412864
aql=Vh-Vi&lH
*_u32(a,uint32(Dv))=uint32(aql)
Vj=V*wp+U*lC+fI*lD+fJ*iV+W*dt+Vg>>(uint(fL)%64)
Vk=Vj+lE
aqm=Vj-Vk&lH
*_u32(a,uint32(Dg))=uint32(aqm)
Vl=base.I64_extend_i32_s(Du)
Vm=fI*iU+dt*dt+ds*iV+U*wq+V*qd+W*Vl+Vi>>(uint(lF)%64)
Vn=Vm+fK
aqn=Vm-Vn&lG
*_u32(a,uint32(Dq))=uint32(aqn)
Vo= -67108864
Vp=U3-U4&Vo+Vk>>(uint(lF)%64)
Vq=Vp+fK
aqo=U5-U6&lH+int64(uint64(Vq)>>(uint(fL)%64))
*_u32(a,uint32(Dm))=uint32(aqo)
aqp=Vp-Vq&lG
*_u32(a,uint32(Di))=uint32(aqp)
Vr=ds*fI+qe*wt+iU*wr+U*qd+V*Vl+Vn>>(uint(fL)%64)
Vs=Vr+lE
aqq=Vr-Vs&lH
*_u32(a,uint32(Dt))=uint32(aqq)
Vt=Vb-Vc&Vo+Vs>>(uint(lF)%64)*19
Vu=Vt+fK
aqr=Vd-Ve&lH+int64(uint64(Vu)>>(uint(fL)%64))
*_u32(a,uint32(Dn))=uint32(aqr)
aqs=Vt-Vu&lG
*_u32(a,uint32(De))=uint32(aqs)
Dw=b+48
Dx=b+72
Dy=b+60
Dz= *_i32(a,uint32(Dy))
cl=1
du=base.I64_extend_i32_s(Dz<<(uint(cl)%32))
wu=base.I64_extend_i32_s(Dz)
DA=b+64
DB= *_i32(a,uint32(DA))
dv=base.I64_extend_i32_s(DB)
DC=b+56
DD= *_i32(a,uint32(DC))
iW=base.I64_extend_i32_s(DD<<(uint(cl)%32))
DE=b+68
sA= *_i32(a,uint32(DE))
iX=base.I64_extend_i32_s(sA<<(uint(cl)%32))
DF=b+52
DG= *_i32(a,uint32(DF))
X=base.I64_extend_i32_s(DG<<(uint(cl)%32))
sB= *_i32(a,uint32(Dx))
fM=base.I64_extend_i32_s(sB)
DH= *_i32(a,uint32(Dw))
Y=base.I64_extend_i32_s(DH<<(uint(cl)%32))
DI=b+80
DJ= *_i32(a,uint32(DI))
DK=19
fN=base.I64_extend_i32_s(DJ*DK)
qf=base.I64_extend_i32_s(DJ)
DL=b+84
DM= *_i32(a,uint32(DL))
sC=38
Z=base.I64_extend_i32_s(DM*sC)
DN=b+76
sD= *_i32(a,uint32(DN))
wv=base.I64_extend_i32_s(sD<<(uint(cl)%32))
qg=base.I64_extend_i32_s(sA)
lI=base.I64_extend_i32_s(DD)
lJ=base.I64_extend_i32_s(sD*sC)
ww=base.I64_extend_i32_s(sD)
Vv=X*du+lI*lI+Y*dv+lJ*ww+fN*base.I64_extend_i32_s(sB<<(uint(cl)%32))+Z*iX
fO=33554432
Vw=Vv+fO
fP=26
Vx=X*dv+iW*wu+qg*Y+fN*wv+Z*fM+Vw>>(uint(fP)%64)
lK=16777216
Vy=Vx+lK
lL=25
Vz=du*wu+dv*iW+iX*X+fM*Y+fN*qf+Z*wv+Vy>>(uint(lL)%64)
VA=Vz+fO
lM=4227858432
aqt=Vz-VA&lM
*_u32(a,uint32(Dx))=uint32(aqt)
VB=base.I64_extend_i32_s(DG)
wx=base.I64_extend_i32_s(sB*DK)
wy=base.I64_extend_i32_s(DB<<(uint(cl)%32))
VC=base.I64_extend_i32_s(DH)
VD=base.I64_extend_i32_s(sA*sC)*qg+VC*VC+wx*wy+du*lJ+fN*iW+X*Z
VE=VD+fO
VF=iX*wx+Y*VB+dv*lJ+fN*du+Z*lI+VE>>(uint(fP)%64)
VG=VF+lK
VH=Y*lI+X*VB+wx*fM+iX*lJ+fN*wy+Z*du+VG>>(uint(lL)%64)
VI=VH+fO
aqu=VH-VI&lM
*_u32(a,uint32(DC))=uint32(aqu)
VJ=iW*qg+dv*du+X*fM+Y*ww+Z*qf+VA>>(uint(fP)%64)
VK=VJ+lK
lN=4261412864
aqv=VJ-VK&lN
*_u32(a,uint32(DN))=uint32(aqv)
VL=Y*wu+X*lI+fM*lJ+fN*iX+Z*dv+VI>>(uint(fP)%64)
VM=VL+lK
aqw=VL-VM&lN
*_u32(a,uint32(Dy))=uint32(aqw)
VN=base.I64_extend_i32_s(DM)
VO=fM*iW+dv*dv+du*iX+X*wv+Y*qf+Z*VN+VK>>(uint(lL)%64)
VP=VO+fO
aqx=VO-VP&lM
*_u32(a,uint32(DI))=uint32(aqx)
VQ= -67108864
VR=Vv-Vw&VQ+VM>>(uint(lL)%64)
VS=VR+fO
aqy=Vx-Vy&lN+int64(uint64(VS)>>(uint(fP)%64))
*_u32(a,uint32(DE))=uint32(aqy)
aqz=VR-VS&lM
*_u32(a,uint32(DA))=uint32(aqz)
VT=du*fM+qg*wy+iW*ww+X*qf+Y*VN+VP>>(uint(fP)%64)
VU=VT+lK
aqA=VT-VU&lN
*_u32(a,uint32(DL))=uint32(aqA)
VV=VD-VE&VQ+VU>>(uint(lL)%64)*19
VW=VV+fO
aqB=VF-VG&lN+int64(uint64(VW)>>(uint(fP)%64))
*_u32(a,uint32(DF))=uint32(aqB)
aqC=VV-VW&lM
*_u32(a,uint32(Dw))=uint32(aqC)
DO=b+48
DP=b+72
DQ=b+60
DR= *_i32(a,uint32(DQ))
cm=1
dw=base.I64_extend_i32_s(DR<<(uint(cm)%32))
wz=base.I64_extend_i32_s(DR)
DS=b+64
DT= *_i32(a,uint32(DS))
dx=base.I64_extend_i32_s(DT)
DU=b+56
DV= *_i32(a,uint32(DU))
iY=base.I64_extend_i32_s(DV<<(uint(cm)%32))
DW=b+68
sE= *_i32(a,uint32(DW))
iZ=base.I64_extend_i32_s(sE<<(uint(cm)%32))
DX=b+52
DY= *_i32(a,uint32(DX))
aa=base.I64_extend_i32_s(DY<<(uint(cm)%32))
sF= *_i32(a,uint32(DP))
fQ=base.I64_extend_i32_s(sF)
DZ= *_i32(a,uint32(DO))
ab=base.I64_extend_i32_s(DZ<<(uint(cm)%32))
D0=b+80
D1= *_i32(a,uint32(D0))
D2=19
fR=base.I64_extend_i32_s(D1*D2)
qh=base.I64_extend_i32_s(D1)
D3=b+84
D4= *_i32(a,uint32(D3))
sG=38
ac=base.I64_extend_i32_s(D4*sG)
D5=b+76
sH= *_i32(a,uint32(D5))
wA=base.I64_extend_i32_s(sH<<(uint(cm)%32))
qi=base.I64_extend_i32_s(sE)
lO=base.I64_extend_i32_s(DV)
lP=base.I64_extend_i32_s(sH*sG)
wB=base.I64_extend_i32_s(sH)
VX=aa*dw+lO*lO+ab*dx+lP*wB+fR*base.I64_extend_i32_s(sF<<(uint(cm)%32))+ac*iZ
fS=33554432
VY=VX+fS
fT=26
VZ=aa*dx+iY*wz+qi*ab+fR*wA+ac*fQ+VY>>(uint(fT)%64)
lQ=16777216
V0=VZ+lQ
lR=25
V1=dw*wz+dx*iY+iZ*aa+fQ*ab+fR*qh+ac*wA+V0>>(uint(lR)%64)
V2=V1+fS
lS=4227858432
aqD=V1-V2&lS
*_u32(a,uint32(DP))=uint32(aqD)
V3=base.I64_extend_i32_s(DY)
wC=base.I64_extend_i32_s(sF*D2)
wD=base.I64_extend_i32_s(DT<<(uint(cm)%32))
V4=base.I64_extend_i32_s(DZ)
V5=base.I64_extend_i32_s(sE*sG)*qi+V4*V4+wC*wD+dw*lP+fR*iY+aa*ac
V6=V5+fS
V7=iZ*wC+ab*V3+dx*lP+fR*dw+ac*lO+V6>>(uint(fT)%64)
V8=V7+lQ
V9=ab*lO+aa*V3+wC*fQ+iZ*lP+fR*wD+ac*dw+V8>>(uint(lR)%64)
Wa=V9+fS
aqE=V9-Wa&lS
*_u32(a,uint32(DU))=uint32(aqE)
Wb=iY*qi+dx*dw+aa*fQ+ab*wB+ac*qh+V2>>(uint(fT)%64)
Wc=Wb+lQ
lT=4261412864
aqF=Wb-Wc&lT
*_u32(a,uint32(D5))=uint32(aqF)
Wd=ab*wz+aa*lO+fQ*lP+fR*iZ+ac*dx+Wa>>(uint(fT)%64)
We=Wd+lQ
aqG=Wd-We&lT
*_u32(a,uint32(DQ))=uint32(aqG)
Wf=base.I64_extend_i32_s(D4)
Wg=fQ*iY+dx*dx+dw*iZ+aa*wA+ab*qh+ac*Wf+Wc>>(uint(lR)%64)
Wh=Wg+fS
aqH=Wg-Wh&lS
*_u32(a,uint32(D0))=uint32(aqH)
Wi= -67108864
Wj=VX-VY&Wi+We>>(uint(lR)%64)
Wk=Wj+fS
aqI=VZ-V0&lT+int64(uint64(Wk)>>(uint(fT)%64))
*_u32(a,uint32(DW))=uint32(aqI)
aqJ=Wj-Wk&lS
*_u32(a,uint32(DS))=uint32(aqJ)
Wl=dw*fQ+qi*wD+iY*wB+aa*qh+ab*Wf+Wh>>(uint(fT)%64)
Wm=Wl+lQ
aqK=Wl-Wm&lT
*_u32(a,uint32(D3))=uint32(aqK)
Wn=V5-V6&Wi+Wm>>(uint(lR)%64)*19
Wo=Wn+fS
aqL=V7-V8&lT+int64(uint64(Wo)>>(uint(fT)%64))
*_u32(a,uint32(DX))=uint32(aqL)
aqM=Wn-Wo&lS
*_u32(a,uint32(DO))=uint32(aqM)
D6=b+48
D7=b+72
D8=b+60
D9= *_i32(a,uint32(D8))
cn=1
dy=base.I64_extend_i32_s(D9<<(uint(cn)%32))
wE=base.I64_extend_i32_s(D9)
Ea=b+64
Eb= *_i32(a,uint32(Ea))
dz=base.I64_extend_i32_s(Eb)
Ec=b+56
Ed= *_i32(a,uint32(Ec))
i0=base.I64_extend_i32_s(Ed<<(uint(cn)%32))
Ee=b+68
sI= *_i32(a,uint32(Ee))
i1=base.I64_extend_i32_s(sI<<(uint(cn)%32))
Ef=b+52
Eg= *_i32(a,uint32(Ef))
ad=base.I64_extend_i32_s(Eg<<(uint(cn)%32))
sJ= *_i32(a,uint32(D7))
fU=base.I64_extend_i32_s(sJ)
Eh= *_i32(a,uint32(D6))
ae=base.I64_extend_i32_s(Eh<<(uint(cn)%32))
Ei=b+80
Ej= *_i32(a,uint32(Ei))
Ek=19
fV=base.I64_extend_i32_s(Ej*Ek)
qj=base.I64_extend_i32_s(Ej)
El=b+84
Em= *_i32(a,uint32(El))
sK=38
af=base.I64_extend_i32_s(Em*sK)
En=b+76
sL= *_i32(a,uint32(En))
wF=base.I64_extend_i32_s(sL<<(uint(cn)%32))
qk=base.I64_extend_i32_s(sI)
lU=base.I64_extend_i32_s(Ed)
lV=base.I64_extend_i32_s(sL*sK)
wG=base.I64_extend_i32_s(sL)
Wp=ad*dy+lU*lU+ae*dz+lV*wG+fV*base.I64_extend_i32_s(sJ<<(uint(cn)%32))+af*i1
fW=33554432
Wq=Wp+fW
fX=26
Wr=ad*dz+i0*wE+qk*ae+fV*wF+af*fU+Wq>>(uint(fX)%64)
lW=16777216
Ws=Wr+lW
lX=25
Wt=dy*wE+dz*i0+i1*ad+fU*ae+fV*qj+af*wF+Ws>>(uint(lX)%64)
Wu=Wt+fW
lY=4227858432
aqN=Wt-Wu&lY
*_u32(a,uint32(D7))=uint32(aqN)
Wv=base.I64_extend_i32_s(Eg)
wH=base.I64_extend_i32_s(sJ*Ek)
wI=base.I64_extend_i32_s(Eb<<(uint(cn)%32))
Ww=base.I64_extend_i32_s(Eh)
Wx=base.I64_extend_i32_s(sI*sK)*qk+Ww*Ww+wH*wI+dy*lV+fV*i0+ad*af
Wy=Wx+fW
Wz=i1*wH+ae*Wv+dz*lV+fV*dy+af*lU+Wy>>(uint(fX)%64)
WA=Wz+lW
WB=ae*lU+ad*Wv+wH*fU+i1*lV+fV*wI+af*dy+WA>>(uint(lX)%64)
WC=WB+fW
aqO=WB-WC&lY
*_u32(a,uint32(Ec))=uint32(aqO)
WD=i0*qk+dz*dy+ad*fU+ae*wG+af*qj+Wu>>(uint(fX)%64)
WE=WD+lW
lZ=4261412864
aqP=WD-WE&lZ
*_u32(a,uint32(En))=uint32(aqP)
WF=ae*wE+ad*lU+fU*lV+fV*i1+af*dz+WC>>(uint(fX)%64)
WG=WF+lW
aqQ=WF-WG&lZ
*_u32(a,uint32(D8))=uint32(aqQ)
WH=base.I64_extend_i32_s(Em)
WI=fU*i0+dz*dz+dy*i1+ad*wF+ae*qj+af*WH+WE>>(uint(lX)%64)
WJ=WI+fW
aqR=WI-WJ&lY
*_u32(a,uint32(Ei))=uint32(aqR)
WK= -67108864
WL=Wp-Wq&WK+WG>>(uint(lX)%64)
WM=WL+fW
aqS=Wr-Ws&lZ+int64(uint64(WM)>>(uint(fX)%64))
*_u32(a,uint32(Ee))=uint32(aqS)
aqT=WL-WM&lY
*_u32(a,uint32(Ea))=uint32(aqT)
WN=dy*fU+qk*wI+i0*wG+ad*qj+ae*WH+WJ>>(uint(fX)%64)
WO=WN+lW
aqU=WN-WO&lZ
*_u32(a,uint32(El))=uint32(aqU)
WP=Wx-Wy&WK+WO>>(uint(lX)%64)*19
WQ=WP+fW
aqV=Wz-WA&lZ+int64(uint64(WQ)>>(uint(fX)%64))
*_u32(a,uint32(Ef))=uint32(aqV)
aqW=WP-WQ&lY
*_u32(a,uint32(D6))=uint32(aqW)
Eo=b+48
Ep=b+72
Eq=b+60
Er= *_i32(a,uint32(Eq))
co=1
dA=base.I64_extend_i32_s(Er<<(uint(co)%32))
wJ=base.I64_extend_i32_s(Er)
Es=b+64
Et= *_i32(a,uint32(Es))
dB=base.I64_extend_i32_s(Et)
Eu=b+56
Ev= *_i32(a,uint32(Eu))
i2=base.I64_extend_i32_s(Ev<<(uint(co)%32))
Ew=b+68
sM= *_i32(a,uint32(Ew))
i3=base.I64_extend_i32_s(sM<<(uint(co)%32))
Ex=b+52
Ey= *_i32(a,uint32(Ex))
ag=base.I64_extend_i32_s(Ey<<(uint(co)%32))
sN= *_i32(a,uint32(Ep))
fY=base.I64_extend_i32_s(sN)
Ez= *_i32(a,uint32(Eo))
ah=base.I64_extend_i32_s(Ez<<(uint(co)%32))
EA=b+80
EB= *_i32(a,uint32(EA))
EC=19
fZ=base.I64_extend_i32_s(EB*EC)
ql=base.I64_extend_i32_s(EB)
ED=b+84
EE= *_i32(a,uint32(ED))
sO=38
ai=base.I64_extend_i32_s(EE*sO)
EF=b+76
sP= *_i32(a,uint32(EF))
wK=base.I64_extend_i32_s(sP<<(uint(co)%32))
qm=base.I64_extend_i32_s(sM)
l2=base.I64_extend_i32_s(Ev)
l3=base.I64_extend_i32_s(sP*sO)
wL=base.I64_extend_i32_s(sP)
WR=ag*dA+l2*l2+ah*dB+l3*wL+fZ*base.I64_extend_i32_s(sN<<(uint(co)%32))+ai*i3
f0=33554432
WS=WR+f0
f1=26
WT=ag*dB+i2*wJ+qm*ah+fZ*wK+ai*fY+WS>>(uint(f1)%64)
l4=16777216
WU=WT+l4
l5=25
WV=dA*wJ+dB*i2+i3*ag+fY*ah+fZ*ql+ai*wK+WU>>(uint(l5)%64)
WW=WV+f0
l6=4227858432
aqX=WV-WW&l6
*_u32(a,uint32(Ep))=uint32(aqX)
WX=base.I64_extend_i32_s(Ey)
wM=base.I64_extend_i32_s(sN*EC)
wN=base.I64_extend_i32_s(Et<<(uint(co)%32))
WY=base.I64_extend_i32_s(Ez)
WZ=base.I64_extend_i32_s(sM*sO)*qm+WY*WY+wM*wN+dA*l3+fZ*i2+ag*ai
W0=WZ+f0
W1=i3*wM+ah*WX+dB*l3+fZ*dA+ai*l2+W0>>(uint(f1)%64)
W2=W1+l4
W3=ah*l2+ag*WX+wM*fY+i3*l3+fZ*wN+ai*dA+W2>>(uint(l5)%64)
W4=W3+f0
aqY=W3-W4&l6
*_u32(a,uint32(Eu))=uint32(aqY)
W5=i2*qm+dB*dA+ag*fY+ah*wL+ai*ql+WW>>(uint(f1)%64)
W6=W5+l4
l7=4261412864
aqZ=W5-W6&l7
*_u32(a,uint32(EF))=uint32(aqZ)
W7=ah*wJ+ag*l2+fY*l3+fZ*i3+ai*dB+W4>>(uint(f1)%64)
W8=W7+l4
aq0=W7-W8&l7
*_u32(a,uint32(Eq))=uint32(aq0)
W9=base.I64_extend_i32_s(EE)
Xa=fY*i2+dB*dB+dA*i3+ag*wK+ah*ql+ai*W9+W6>>(uint(l5)%64)
Xb=Xa+f0
aq1=Xa-Xb&l6
*_u32(a,uint32(EA))=uint32(aq1)
Xc= -67108864
Xd=WR-WS&Xc+W8>>(uint(l5)%64)
Xe=Xd+f0
aq2=WT-WU&l7+int64(uint64(Xe)>>(uint(f1)%64))
*_u32(a,uint32(Ew))=uint32(aq2)
aq3=Xd-Xe&l6
*_u32(a,uint32(Es))=uint32(aq3)
Xf=dA*fY+qm*wN+i2*wL+ag*ql+ah*W9+Xb>>(uint(f1)%64)
Xg=Xf+l4
aq4=Xf-Xg&l7
*_u32(a,uint32(ED))=uint32(aq4)
Xh=WZ-W0&Xc+Xg>>(uint(l5)%64)*19
Xi=Xh+f0
aq5=W1-W2&l7+int64(uint64(Xi)>>(uint(f1)%64))
*_u32(a,uint32(Ex))=uint32(aq5)
aq6=Xh-Xi&l6
*_u32(a,uint32(Eo))=uint32(aq6)
sQ=b+48
Fn36970(m,sQ,sQ,b+96)
a=m.M
EG= *_i32(a,uint32(b+60))
cp=1
dC=base.I64_extend_i32_s(EG<<(uint(cp)%32))
wO=base.I64_extend_i32_s(EG)
EH= *_i32(a,uint32(b+64))
dD=base.I64_extend_i32_s(EH)
EI= *_i32(a,uint32(b+56))
i4=base.I64_extend_i32_s(EI<<(uint(cp)%32))
sR= *_i32(a,uint32(b+68))
i5=base.I64_extend_i32_s(sR<<(uint(cp)%32))
EJ= *_i32(a,uint32(b+52))
aj=base.I64_extend_i32_s(EJ<<(uint(cp)%32))
sS= *_i32(a,uint32(b+72))
f2=base.I64_extend_i32_s(sS)
EK= *_i32(a,uint32(sQ))
ak=base.I64_extend_i32_s(EK<<(uint(cp)%32))
EL= *_i32(a,uint32(b+80))
EM=19
f3=base.I64_extend_i32_s(EL*EM)
qn=base.I64_extend_i32_s(EL)
EN= *_i32(a,uint32(b+84))
sT=38
al=base.I64_extend_i32_s(EN*sT)
sU= *_i32(a,uint32(b+76))
wP=base.I64_extend_i32_s(sU<<(uint(cp)%32))
qo=base.I64_extend_i32_s(sR)
l8=base.I64_extend_i32_s(EI)
l9=base.I64_extend_i32_s(sU*sT)
wQ=base.I64_extend_i32_s(sU)
Xj=aj*dC+l8*l8+ak*dD+l9*wQ+f3*base.I64_extend_i32_s(sS<<(uint(cp)%32))+al*i5
f4=33554432
Xk=Xj+f4
f5=26
Xl=aj*dD+i4*wO+qo*ak+f3*wP+al*f2+Xk>>(uint(f5)%64)
ma=16777216
Xm=Xl+ma
mb=25
Xn=dC*wO+dD*i4+i5*aj+f2*ak+f3*qn+al*wP+Xm>>(uint(mb)%64)
Xo=Xn+f4
mc=4227858432
aq7=Xn-Xo&mc
*_u32(a,uint32(b+24))=uint32(aq7)
Xp=base.I64_extend_i32_s(EJ)
wR=base.I64_extend_i32_s(sS*EM)
wS=base.I64_extend_i32_s(EH<<(uint(cp)%32))
Xq=base.I64_extend_i32_s(EK)
Xr=base.I64_extend_i32_s(sR*sT)*qo+Xq*Xq+wR*wS+dC*l9+f3*i4+aj*al
Xs=Xr+f4
Xt=i5*wR+ak*Xp+dD*l9+f3*dC+al*l8+Xs>>(uint(f5)%64)
Xu=Xt+ma
Xv=ak*l8+aj*Xp+wR*f2+i5*l9+f3*wS+al*dC+Xu>>(uint(mb)%64)
Xw=Xv+f4
aq8=Xv-Xw&mc
*_u32(a,uint32(b+8))=uint32(aq8)
Xx=i4*qo+dD*dC+aj*f2+ak*wQ+al*qn+Xo>>(uint(f5)%64)
Xy=Xx+ma
md=4261412864
aq9=Xx-Xy&md
*_u32(a,uint32(b+28))=uint32(aq9)
Xz=ak*wO+aj*l8+f2*l9+f3*i5+al*dD+Xw>>(uint(f5)%64)
XA=Xz+ma
ara=Xz-XA&md
*_u32(a,uint32(b+12))=uint32(ara)
XB=base.I64_extend_i32_s(EN)
XC=f2*i4+dD*dD+dC*i5+aj*wP+ak*qn+al*XB+Xy>>(uint(mb)%64)
XD=XC+f4
arb=XC-XD&mc
*_u32(a,uint32(b+32))=uint32(arb)
XE= -67108864
XF=Xj-Xk&XE+XA>>(uint(mb)%64)
XG=XF+f4
arc=Xl-Xm&md+int64(uint64(XG)>>(uint(f5)%64))
*_u32(a,uint32(b+20))=uint32(arc)
ard=XF-XG&mc
*_u32(a,uint32(b+16))=uint32(ard)
XH=dC*f2+qo*wS+i4*wQ+aj*qn+ak*XB+XD>>(uint(f5)%64)
XI=XH+ma
are=XH-XI&md
*_u32(a,uint32(b+36))=uint32(are)
XJ=Xr-Xs&XE+XI>>(uint(mb)%64)*19
XK=XJ+f4
arf=Xt-Xu&md+int64(uint64(XK)>>(uint(f5)%64))
*_u32(a,uint32(b+4))=uint32(arf)
arg=XJ-XK&mc
*_u32(a,uint32(b))=uint32(arg)
EO=b+24
EP=b+12
EQ= *_i32(a,uint32(EP))
cq=1
dE=base.I64_extend_i32_s(EQ<<(uint(cq)%32))
wT=base.I64_extend_i32_s(EQ)
ER=b+16
ES= *_i32(a,uint32(ER))
dF=base.I64_extend_i32_s(ES)
ET=b+8
EU= *_i32(a,uint32(ET))
i6=base.I64_extend_i32_s(EU<<(uint(cq)%32))
EV=b+20
sV= *_i32(a,uint32(EV))
i7=base.I64_extend_i32_s(sV<<(uint(cq)%32))
EW=b+4
EX= *_i32(a,uint32(EW))
am=base.I64_extend_i32_s(EX<<(uint(cq)%32))
sW= *_i32(a,uint32(EO))
f6=base.I64_extend_i32_s(sW)
EY= *_i32(a,uint32(b))
an=base.I64_extend_i32_s(EY<<(uint(cq)%32))
EZ=b+32
E0= *_i32(a,uint32(EZ))
E1=19
f7=base.I64_extend_i32_s(E0*E1)
qp=base.I64_extend_i32_s(E0)
E2=b+36
E3= *_i32(a,uint32(E2))
sX=38
ao=base.I64_extend_i32_s(E3*sX)
E4=b+28
sY= *_i32(a,uint32(E4))
wU=base.I64_extend_i32_s(sY<<(uint(cq)%32))
qq=base.I64_extend_i32_s(sV)
me=base.I64_extend_i32_s(EU)
mf=base.I64_extend_i32_s(sY*sX)
wV=base.I64_extend_i32_s(sY)
XL=am*dE+me*me+an*dF+mf*wV+f7*base.I64_extend_i32_s(sW<<(uint(cq)%32))+ao*i7
f8=33554432
XM=XL+f8
f9=26
XN=am*dF+i6*wT+qq*an+f7*wU+ao*f6+XM>>(uint(f9)%64)
mg=16777216
XO=XN+mg
mh=25
XP=dE*wT+dF*i6+i7*am+f6*an+f7*qp+ao*wU+XO>>(uint(mh)%64)
XQ=XP+f8
mi=4227858432
arh=XP-XQ&mi
*_u32(a,uint32(EO))=uint32(arh)
XR=base.I64_extend_i32_s(EX)
wW=base.I64_extend_i32_s(sW*E1)
wX=base.I64_extend_i32_s(ES<<(uint(cq)%32))
XS=base.I64_extend_i32_s(EY)
XT=base.I64_extend_i32_s(sV*sX)*qq+XS*XS+wW*wX+dE*mf+f7*i6+am*ao
XU=XT+f8
XV=i7*wW+an*XR+dF*mf+f7*dE+ao*me+XU>>(uint(f9)%64)
XW=XV+mg
XX=an*me+am*XR+wW*f6+i7*mf+f7*wX+ao*dE+XW>>(uint(mh)%64)
XY=XX+f8
ari=XX-XY&mi
*_u32(a,uint32(ET))=uint32(ari)
XZ=i6*qq+dF*dE+am*f6+an*wV+ao*qp+XQ>>(uint(f9)%64)
X0=XZ+mg
mj=4261412864
arj=XZ-X0&mj
*_u32(a,uint32(E4))=uint32(arj)
X1=an*wT+am*me+f6*mf+f7*i7+ao*dF+XY>>(uint(f9)%64)
X2=X1+mg
ark=X1-X2&mj
*_u32(a,uint32(EP))=uint32(ark)
X3=base.I64_extend_i32_s(E3)
X4=f6*i6+dF*dF+dE*i7+am*wU+an*qp+ao*X3+X0>>(uint(mh)%64)
X5=X4+f8
arl=X4-X5&mi
*_u32(a,uint32(EZ))=uint32(arl)
X6= -67108864
X7=XL-XM&X6+X2>>(uint(mh)%64)
X8=X7+f8
arm=XN-XO&mj+int64(uint64(X8)>>(uint(f9)%64))
*_u32(a,uint32(EV))=uint32(arm)
arn=X7-X8&mi
*_u32(a,uint32(ER))=uint32(arn)
X9=dE*f6+qq*wX+i6*wV+am*qp+an*X3+X5>>(uint(f9)%64)
Ya=X9+mg
aro=X9-Ya&mj
*_u32(a,uint32(E2))=uint32(aro)
Yb=XT-XU&X6+Ya>>(uint(mh)%64)*19
Yc=Yb+f8
arp=XV-XW&mj+int64(uint64(Yc)>>(uint(f9)%64))
*_u32(a,uint32(EW))=uint32(arp)
arq=Yb-Yc&mi
*_u32(a,uint32(b))=uint32(arq)
E5=b+24
E6=b+12
E7= *_i32(a,uint32(E6))
cr=1
dG=base.I64_extend_i32_s(E7<<(uint(cr)%32))
wY=base.I64_extend_i32_s(E7)
E8=b+16
E9= *_i32(a,uint32(E8))
dH=base.I64_extend_i32_s(E9)
Fa=b+8
Fb= *_i32(a,uint32(Fa))
i8=base.I64_extend_i32_s(Fb<<(uint(cr)%32))
Fc=b+20
sZ= *_i32(a,uint32(Fc))
i9=base.I64_extend_i32_s(sZ<<(uint(cr)%32))
Fd=b+4
Fe= *_i32(a,uint32(Fd))
ap=base.I64_extend_i32_s(Fe<<(uint(cr)%32))
s0= *_i32(a,uint32(E5))
ga=base.I64_extend_i32_s(s0)
Ff= *_i32(a,uint32(b))
aq=base.I64_extend_i32_s(Ff<<(uint(cr)%32))
Fg=b+32
Fh= *_i32(a,uint32(Fg))
Fi=19
gb=base.I64_extend_i32_s(Fh*Fi)
qr=base.I64_extend_i32_s(Fh)
Fj=b+36
Fk= *_i32(a,uint32(Fj))
s1=38
ar=base.I64_extend_i32_s(Fk*s1)
Fl=b+28
s2= *_i32(a,uint32(Fl))
wZ=base.I64_extend_i32_s(s2<<(uint(cr)%32))
qs=base.I64_extend_i32_s(sZ)
mk=base.I64_extend_i32_s(Fb)
ml=base.I64_extend_i32_s(s2*s1)
w0=base.I64_extend_i32_s(s2)
Yd=ap*dG+mk*mk+aq*dH+ml*w0+gb*base.I64_extend_i32_s(s0<<(uint(cr)%32))+ar*i9
gc=33554432
Ye=Yd+gc
gd=26
Yf=ap*dH+i8*wY+qs*aq+gb*wZ+ar*ga+Ye>>(uint(gd)%64)
mm=16777216
Yg=Yf+mm
mn=25
Yh=dG*wY+dH*i8+i9*ap+ga*aq+gb*qr+ar*wZ+Yg>>(uint(mn)%64)
Yi=Yh+gc
mo=4227858432
arr=Yh-Yi&mo
*_u32(a,uint32(E5))=uint32(arr)
Yj=base.I64_extend_i32_s(Fe)
w1=base.I64_extend_i32_s(s0*Fi)
w2=base.I64_extend_i32_s(E9<<(uint(cr)%32))
Yk=base.I64_extend_i32_s(Ff)
Yl=base.I64_extend_i32_s(sZ*s1)*qs+Yk*Yk+w1*w2+dG*ml+gb*i8+ap*ar
Ym=Yl+gc
Yn=i9*w1+aq*Yj+dH*ml+gb*dG+ar*mk+Ym>>(uint(gd)%64)
Yo=Yn+mm
Yp=aq*mk+ap*Yj+w1*ga+i9*ml+gb*w2+ar*dG+Yo>>(uint(mn)%64)
Yq=Yp+gc
ars=Yp-Yq&mo
*_u32(a,uint32(Fa))=uint32(ars)
Yr=i8*qs+dH*dG+ap*ga+aq*w0+ar*qr+Yi>>(uint(gd)%64)
Ys=Yr+mm
mp=4261412864
art=Yr-Ys&mp
*_u32(a,uint32(Fl))=uint32(art)
Yt=aq*wY+ap*mk+ga*ml+gb*i9+ar*dH+Yq>>(uint(gd)%64)
Yu=Yt+mm
aru=Yt-Yu&mp
*_u32(a,uint32(E6))=uint32(aru)
Yv=base.I64_extend_i32_s(Fk)
Yw=ga*i8+dH*dH+dG*i9+ap*wZ+aq*qr+ar*Yv+Ys>>(uint(mn)%64)
Yx=Yw+gc
arv=Yw-Yx&mo
*_u32(a,uint32(Fg))=uint32(arv)
Yy= -67108864
Yz=Yd-Ye&Yy+Yu>>(uint(mn)%64)
YA=Yz+gc
arw=Yf-Yg&mp+int64(uint64(YA)>>(uint(gd)%64))
*_u32(a,uint32(Fc))=uint32(arw)
arx=Yz-YA&mo
*_u32(a,uint32(E8))=uint32(arx)
YB=dG*ga+qs*w2+i8*w0+ap*qr+aq*Yv+Yx>>(uint(gd)%64)
YC=YB+mm
ary=YB-YC&mp
*_u32(a,uint32(Fj))=uint32(ary)
YD=Yl-Ym&Yy+YC>>(uint(mn)%64)*19
YE=YD+gc
arz=Yn-Yo&mp+int64(uint64(YE)>>(uint(gd)%64))
*_u32(a,uint32(Fd))=uint32(arz)
arA=YD-YE&mo
*_u32(a,uint32(b))=uint32(arA)
Fm=b+24
Fn=b+12
Fo= *_i32(a,uint32(Fn))
cs=1
dI=base.I64_extend_i32_s(Fo<<(uint(cs)%32))
w3=base.I64_extend_i32_s(Fo)
Fp=b+16
Fq= *_i32(a,uint32(Fp))
dJ=base.I64_extend_i32_s(Fq)
Fr=b+8
Fs= *_i32(a,uint32(Fr))
ja=base.I64_extend_i32_s(Fs<<(uint(cs)%32))
Ft=b+20
s3= *_i32(a,uint32(Ft))
jb=base.I64_extend_i32_s(s3<<(uint(cs)%32))
Fu=b+4
Fv= *_i32(a,uint32(Fu))
as=base.I64_extend_i32_s(Fv<<(uint(cs)%32))
s4= *_i32(a,uint32(Fm))
ge=base.I64_extend_i32_s(s4)
Fw= *_i32(a,uint32(b))
at=base.I64_extend_i32_s(Fw<<(uint(cs)%32))
Fx=b+32
Fy= *_i32(a,uint32(Fx))
Fz=19
gf=base.I64_extend_i32_s(Fy*Fz)
qt=base.I64_extend_i32_s(Fy)
FA=b+36
FB= *_i32(a,uint32(FA))
s5=38
au=base.I64_extend_i32_s(FB*s5)
FC=b+28
s6= *_i32(a,uint32(FC))
w4=base.I64_extend_i32_s(s6<<(uint(cs)%32))
qu=base.I64_extend_i32_s(s3)
mq=base.I64_extend_i32_s(Fs)
mr=base.I64_extend_i32_s(s6*s5)
w5=base.I64_extend_i32_s(s6)
YF=as*dI+mq*mq+at*dJ+mr*w5+gf*base.I64_extend_i32_s(s4<<(uint(cs)%32))+au*jb
gg=33554432
YG=YF+gg
gh=26
YH=as*dJ+ja*w3+qu*at+gf*w4+au*ge+YG>>(uint(gh)%64)
ms=16777216
YI=YH+ms
mt=25
YJ=dI*w3+dJ*ja+jb*as+ge*at+gf*qt+au*w4+YI>>(uint(mt)%64)
YK=YJ+gg
mu=4227858432
arB=YJ-YK&mu
*_u32(a,uint32(Fm))=uint32(arB)
YL=base.I64_extend_i32_s(Fv)
w6=base.I64_extend_i32_s(s4*Fz)
w7=base.I64_extend_i32_s(Fq<<(uint(cs)%32))
YM=base.I64_extend_i32_s(Fw)
YN=base.I64_extend_i32_s(s3*s5)*qu+YM*YM+w6*w7+dI*mr+gf*ja+as*au
YO=YN+gg
YP=jb*w6+at*YL+dJ*mr+gf*dI+au*mq+YO>>(uint(gh)%64)
YQ=YP+ms
YR=at*mq+as*YL+w6*ge+jb*mr+gf*w7+au*dI+YQ>>(uint(mt)%64)
YS=YR+gg
arC=YR-YS&mu
*_u32(a,uint32(Fr))=uint32(arC)
YT=ja*qu+dJ*dI+as*ge+at*w5+au*qt+YK>>(uint(gh)%64)
YU=YT+ms
mv=4261412864
arD=YT-YU&mv
*_u32(a,uint32(FC))=uint32(arD)
YV=at*w3+as*mq+ge*mr+gf*jb+au*dJ+YS>>(uint(gh)%64)
YW=YV+ms
arE=YV-YW&mv
*_u32(a,uint32(Fn))=uint32(arE)
YX=base.I64_extend_i32_s(FB)
YY=ge*ja+dJ*dJ+dI*jb+as*w4+at*qt+au*YX+YU>>(uint(mt)%64)
YZ=YY+gg
arF=YY-YZ&mu
*_u32(a,uint32(Fx))=uint32(arF)
Y0= -67108864
Y1=YF-YG&Y0+YW>>(uint(mt)%64)
Y2=Y1+gg
arG=YH-YI&mv+int64(uint64(Y2)>>(uint(gh)%64))
*_u32(a,uint32(Ft))=uint32(arG)
arH=Y1-Y2&mu
*_u32(a,uint32(Fp))=uint32(arH)
Y3=dI*ge+qu*w7+ja*w5+as*qt+at*YX+YZ>>(uint(gh)%64)
Y4=Y3+ms
arI=Y3-Y4&mv
*_u32(a,uint32(FA))=uint32(arI)
Y5=YN-YO&Y0+Y4>>(uint(mt)%64)*19
Y6=Y5+gg
arJ=YP-YQ&mv+int64(uint64(Y6)>>(uint(gh)%64))
*_u32(a,uint32(Fu))=uint32(arJ)
arK=Y5-Y6&mu
*_u32(a,uint32(b))=uint32(arK)
FD=b+24
FE=b+12
FF= *_i32(a,uint32(FE))
ct=1
dK=base.I64_extend_i32_s(FF<<(uint(ct)%32))
w8=base.I64_extend_i32_s(FF)
FG=b+16
FH= *_i32(a,uint32(FG))
dL=base.I64_extend_i32_s(FH)
FI=b+8
FJ= *_i32(a,uint32(FI))
jc=base.I64_extend_i32_s(FJ<<(uint(ct)%32))
FK=b+20
s7= *_i32(a,uint32(FK))
jd=base.I64_extend_i32_s(s7<<(uint(ct)%32))
FL=b+4
FM= *_i32(a,uint32(FL))
av=base.I64_extend_i32_s(FM<<(uint(ct)%32))
s8= *_i32(a,uint32(FD))
gi=base.I64_extend_i32_s(s8)
FN= *_i32(a,uint32(b))
aw=base.I64_extend_i32_s(FN<<(uint(ct)%32))
FO=b+32
FP= *_i32(a,uint32(FO))
FQ=19
gj=base.I64_extend_i32_s(FP*FQ)
qv=base.I64_extend_i32_s(FP)
FR=b+36
FS= *_i32(a,uint32(FR))
s9=38
ax=base.I64_extend_i32_s(FS*s9)
FT=b+28
ta= *_i32(a,uint32(FT))
w9=base.I64_extend_i32_s(ta<<(uint(ct)%32))
qw=base.I64_extend_i32_s(s7)
mw=base.I64_extend_i32_s(FJ)
mx=base.I64_extend_i32_s(ta*s9)
xa=base.I64_extend_i32_s(ta)
Y7=av*dK+mw*mw+aw*dL+mx*xa+gj*base.I64_extend_i32_s(s8<<(uint(ct)%32))+ax*jd
gk=33554432
Y8=Y7+gk
gl=26
Y9=av*dL+jc*w8+qw*aw+gj*w9+ax*gi+Y8>>(uint(gl)%64)
my=16777216
Za=Y9+my
mz=25
Zb=dK*w8+dL*jc+jd*av+gi*aw+gj*qv+ax*w9+Za>>(uint(mz)%64)
Zc=Zb+gk
mA=4227858432
arL=Zb-Zc&mA
*_u32(a,uint32(FD))=uint32(arL)
Zd=base.I64_extend_i32_s(FM)
xb=base.I64_extend_i32_s(s8*FQ)
xc=base.I64_extend_i32_s(FH<<(uint(ct)%32))
Ze=base.I64_extend_i32_s(FN)
Zf=base.I64_extend_i32_s(s7*s9)*qw+Ze*Ze+xb*xc+dK*mx+gj*jc+av*ax
Zg=Zf+gk
Zh=jd*xb+aw*Zd+dL*mx+gj*dK+ax*mw+Zg>>(uint(gl)%64)
Zi=Zh+my
Zj=aw*mw+av*Zd+xb*gi+jd*mx+gj*xc+ax*dK+Zi>>(uint(mz)%64)
Zk=Zj+gk
arM=Zj-Zk&mA
*_u32(a,uint32(FI))=uint32(arM)
Zl=jc*qw+dL*dK+av*gi+aw*xa+ax*qv+Zc>>(uint(gl)%64)
Zm=Zl+my
mB=4261412864
arN=Zl-Zm&mB
*_u32(a,uint32(FT))=uint32(arN)
Zn=aw*w8+av*mw+gi*mx+gj*jd+ax*dL+Zk>>(uint(gl)%64)
Zo=Zn+my
arO=Zn-Zo&mB
*_u32(a,uint32(FE))=uint32(arO)
Zp=base.I64_extend_i32_s(FS)
Zq=gi*jc+dL*dL+dK*jd+av*w9+aw*qv+ax*Zp+Zm>>(uint(mz)%64)
Zr=Zq+gk
arP=Zq-Zr&mA
*_u32(a,uint32(FO))=uint32(arP)
Zs= -67108864
Zt=Y7-Y8&Zs+Zo>>(uint(mz)%64)
Zu=Zt+gk
arQ=Y9-Za&mB+int64(uint64(Zu)>>(uint(gl)%64))
*_u32(a,uint32(FK))=uint32(arQ)
arR=Zt-Zu&mA
*_u32(a,uint32(FG))=uint32(arR)
Zv=dK*gi+qw*xc+jc*xa+av*qv+aw*Zp+Zr>>(uint(gl)%64)
Zw=Zv+my
arS=Zv-Zw&mB
*_u32(a,uint32(FR))=uint32(arS)
Zx=Zf-Zg&Zs+Zw>>(uint(mz)%64)*19
Zy=Zx+gk
arT=Zh-Zi&mB+int64(uint64(Zy)>>(uint(gl)%64))
*_u32(a,uint32(FL))=uint32(arT)
arU=Zx-Zy&mA
*_u32(a,uint32(b))=uint32(arU)
FU=b+24
FV=b+12
FW= *_i32(a,uint32(FV))
cu=1
dM=base.I64_extend_i32_s(FW<<(uint(cu)%32))
xd=base.I64_extend_i32_s(FW)
FX=b+16
FY= *_i32(a,uint32(FX))
dN=base.I64_extend_i32_s(FY)
FZ=b+8
F0= *_i32(a,uint32(FZ))
je=base.I64_extend_i32_s(F0<<(uint(cu)%32))
F1=b+20
tb= *_i32(a,uint32(F1))
jf=base.I64_extend_i32_s(tb<<(uint(cu)%32))
F2=b+4
F3= *_i32(a,uint32(F2))
ay=base.I64_extend_i32_s(F3<<(uint(cu)%32))
tc= *_i32(a,uint32(FU))
gm=base.I64_extend_i32_s(tc)
F4= *_i32(a,uint32(b))
az=base.I64_extend_i32_s(F4<<(uint(cu)%32))
F5=b+32
F6= *_i32(a,uint32(F5))
F7=19
gn=base.I64_extend_i32_s(F6*F7)
qx=base.I64_extend_i32_s(F6)
F8=b+36
F9= *_i32(a,uint32(F8))
td=38
aA=base.I64_extend_i32_s(F9*td)
Ga=b+28
te= *_i32(a,uint32(Ga))
xe=base.I64_extend_i32_s(te<<(uint(cu)%32))
qy=base.I64_extend_i32_s(tb)
mC=base.I64_extend_i32_s(F0)
mD=base.I64_extend_i32_s(te*td)
xf=base.I64_extend_i32_s(te)
Zz=ay*dM+mC*mC+az*dN+mD*xf+gn*base.I64_extend_i32_s(tc<<(uint(cu)%32))+aA*jf
gp=33554432
ZA=Zz+gp
gq=26
ZB=ay*dN+je*xd+qy*az+gn*xe+aA*gm+ZA>>(uint(gq)%64)
mE=16777216
ZC=ZB+mE
mF=25
ZD=dM*xd+dN*je+jf*ay+gm*az+gn*qx+aA*xe+ZC>>(uint(mF)%64)
ZE=ZD+gp
mG=4227858432
arV=ZD-ZE&mG
*_u32(a,uint32(FU))=uint32(arV)
ZF=base.I64_extend_i32_s(F3)
xg=base.I64_extend_i32_s(tc*F7)
xh=base.I64_extend_i32_s(FY<<(uint(cu)%32))
ZG=base.I64_extend_i32_s(F4)
ZH=base.I64_extend_i32_s(tb*td)*qy+ZG*ZG+xg*xh+dM*mD+gn*je+ay*aA
ZI=ZH+gp
ZJ=jf*xg+az*ZF+dN*mD+gn*dM+aA*mC+ZI>>(uint(gq)%64)
ZK=ZJ+mE
ZL=az*mC+ay*ZF+xg*gm+jf*mD+gn*xh+aA*dM+ZK>>(uint(mF)%64)
ZM=ZL+gp
arW=ZL-ZM&mG
*_u32(a,uint32(FZ))=uint32(arW)
ZN=je*qy+dN*dM+ay*gm+az*xf+aA*qx+ZE>>(uint(gq)%64)
ZO=ZN+mE
mH=4261412864
arX=ZN-ZO&mH
*_u32(a,uint32(Ga))=uint32(arX)
ZP=az*xd+ay*mC+gm*mD+gn*jf+aA*dN+ZM>>(uint(gq)%64)
ZQ=ZP+mE
arY=ZP-ZQ&mH
*_u32(a,uint32(FV))=uint32(arY)
ZR=base.I64_extend_i32_s(F9)
ZS=gm*je+dN*dN+dM*jf+ay*xe+az*qx+aA*ZR+ZO>>(uint(mF)%64)
ZT=ZS+gp
arZ=ZS-ZT&mG
*_u32(a,uint32(F5))=uint32(arZ)
ZU= -67108864
ZV=Zz-ZA&ZU+ZQ>>(uint(mF)%64)
ZW=ZV+gp
ar0=ZB-ZC&mH+int64(uint64(ZW)>>(uint(gq)%64))
*_u32(a,uint32(F1))=uint32(ar0)
ar1=ZV-ZW&mG
*_u32(a,uint32(FX))=uint32(ar1)
ZX=dM*gm+qy*xh+je*xf+ay*qx+az*ZR+ZT>>(uint(gq)%64)
ZY=ZX+mE
ar2=ZX-ZY&mH
*_u32(a,uint32(F8))=uint32(ar2)
ZZ=ZH-ZI&ZU+ZY>>(uint(mF)%64)*19
Z0=ZZ+gp
ar3=ZJ-ZK&mH+int64(uint64(Z0)>>(uint(gq)%64))
*_u32(a,uint32(F2))=uint32(ar3)
ar4=ZZ-Z0&mG
*_u32(a,uint32(b))=uint32(ar4)
Gb=b+24
Gc=b+12
Gd= *_i32(a,uint32(Gc))
cv=1
dO=base.I64_extend_i32_s(Gd<<(uint(cv)%32))
xi=base.I64_extend_i32_s(Gd)
Ge=b+16
Gf= *_i32(a,uint32(Ge))
dP=base.I64_extend_i32_s(Gf)
Gg=b+8
Gh= *_i32(a,uint32(Gg))
jg=base.I64_extend_i32_s(Gh<<(uint(cv)%32))
Gi=b+20
tf= *_i32(a,uint32(Gi))
jh=base.I64_extend_i32_s(tf<<(uint(cv)%32))
Gj=b+4
Gk= *_i32(a,uint32(Gj))
aB=base.I64_extend_i32_s(Gk<<(uint(cv)%32))
tg= *_i32(a,uint32(Gb))
gr=base.I64_extend_i32_s(tg)
Gl= *_i32(a,uint32(b))
aC=base.I64_extend_i32_s(Gl<<(uint(cv)%32))
Gm=b+32
Gn= *_i32(a,uint32(Gm))
Go=19
gs=base.I64_extend_i32_s(Gn*Go)
qz=base.I64_extend_i32_s(Gn)
Gp=b+36
Gq= *_i32(a,uint32(Gp))
th=38
aD=base.I64_extend_i32_s(Gq*th)
Gr=b+28
ti= *_i32(a,uint32(Gr))
xj=base.I64_extend_i32_s(ti<<(uint(cv)%32))
qA=base.I64_extend_i32_s(tf)
mI=base.I64_extend_i32_s(Gh)
mJ=base.I64_extend_i32_s(ti*th)
xk=base.I64_extend_i32_s(ti)
Z1=aB*dO+mI*mI+aC*dP+mJ*xk+gs*base.I64_extend_i32_s(tg<<(uint(cv)%32))+aD*jh
gt=33554432
Z2=Z1+gt
gu=26
Z3=aB*dP+jg*xi+qA*aC+gs*xj+aD*gr+Z2>>(uint(gu)%64)
mK=16777216
Z4=Z3+mK
mL=25
Z5=dO*xi+dP*jg+jh*aB+gr*aC+gs*qz+aD*xj+Z4>>(uint(mL)%64)
Z6=Z5+gt
mM=4227858432
ar5=Z5-Z6&mM
*_u32(a,uint32(Gb))=uint32(ar5)
Z7=base.I64_extend_i32_s(Gk)
xl=base.I64_extend_i32_s(tg*Go)
xm=base.I64_extend_i32_s(Gf<<(uint(cv)%32))
Z8=base.I64_extend_i32_s(Gl)
Z9=base.I64_extend_i32_s(tf*th)*qA+Z8*Z8+xl*xm+dO*mJ+gs*jg+aB*aD
aaa=Z9+gt
aab=jh*xl+aC*Z7+dP*mJ+gs*dO+aD*mI+aaa>>(uint(gu)%64)
aac=aab+mK
aad=aC*mI+aB*Z7+xl*gr+jh*mJ+gs*xm+aD*dO+aac>>(uint(mL)%64)
aae=aad+gt
ar6=aad-aae&mM
*_u32(a,uint32(Gg))=uint32(ar6)
aaf=jg*qA+dP*dO+aB*gr+aC*xk+aD*qz+Z6>>(uint(gu)%64)
aag=aaf+mK
mN=4261412864
ar7=aaf-aag&mN
*_u32(a,uint32(Gr))=uint32(ar7)
aah=aC*xi+aB*mI+gr*mJ+gs*jh+aD*dP+aae>>(uint(gu)%64)
aai=aah+mK
ar8=aah-aai&mN
*_u32(a,uint32(Gc))=uint32(ar8)
aaj=base.I64_extend_i32_s(Gq)
aak=gr*jg+dP*dP+dO*jh+aB*xj+aC*qz+aD*aaj+aag>>(uint(mL)%64)
aal=aak+gt
ar9=aak-aal&mM
*_u32(a,uint32(Gm))=uint32(ar9)
aam= -67108864
aan=Z1-Z2&aam+aai>>(uint(mL)%64)
aao=aan+gt
asa=Z3-Z4&mN+int64(uint64(aao)>>(uint(gu)%64))
*_u32(a,uint32(Gi))=uint32(asa)
asb=aan-aao&mM
*_u32(a,uint32(Ge))=uint32(asb)
aap=dO*gr+qA*xm+jg*xk+aB*qz+aC*aaj+aal>>(uint(gu)%64)
aaq=aap+mK
asc=aap-aaq&mN
*_u32(a,uint32(Gp))=uint32(asc)
aar=Z9-aaa&aam+aaq>>(uint(mL)%64)*19
aas=aar+gt
asd=aab-aac&mN+int64(uint64(aas)>>(uint(gu)%64))
*_u32(a,uint32(Gj))=uint32(asd)
ase=aar-aas&mM
*_u32(a,uint32(b))=uint32(ase)
Gs=b+24
Gt=b+12
Gu= *_i32(a,uint32(Gt))
cw=1
dQ=base.I64_extend_i32_s(Gu<<(uint(cw)%32))
xn=base.I64_extend_i32_s(Gu)
Gv=b+16
Gw= *_i32(a,uint32(Gv))
dR=base.I64_extend_i32_s(Gw)
Gx=b+8
Gy= *_i32(a,uint32(Gx))
ji=base.I64_extend_i32_s(Gy<<(uint(cw)%32))
Gz=b+20
tj= *_i32(a,uint32(Gz))
jj=base.I64_extend_i32_s(tj<<(uint(cw)%32))
GA=b+4
GB= *_i32(a,uint32(GA))
aE=base.I64_extend_i32_s(GB<<(uint(cw)%32))
tk= *_i32(a,uint32(Gs))
gv=base.I64_extend_i32_s(tk)
GC= *_i32(a,uint32(b))
aF=base.I64_extend_i32_s(GC<<(uint(cw)%32))
GD=b+32
GE= *_i32(a,uint32(GD))
GF=19
gw=base.I64_extend_i32_s(GE*GF)
qB=base.I64_extend_i32_s(GE)
GG=b+36
GH= *_i32(a,uint32(GG))
tl=38
aG=base.I64_extend_i32_s(GH*tl)
GI=b+28
tm= *_i32(a,uint32(GI))
xo=base.I64_extend_i32_s(tm<<(uint(cw)%32))
qC=base.I64_extend_i32_s(tj)
mO=base.I64_extend_i32_s(Gy)
mP=base.I64_extend_i32_s(tm*tl)
xp=base.I64_extend_i32_s(tm)
aat=aE*dQ+mO*mO+aF*dR+mP*xp+gw*base.I64_extend_i32_s(tk<<(uint(cw)%32))+aG*jj
gx=33554432
aau=aat+gx
gy=26
aav=aE*dR+ji*xn+qC*aF+gw*xo+aG*gv+aau>>(uint(gy)%64)
mQ=16777216
aaw=aav+mQ
mR=25
aax=dQ*xn+dR*ji+jj*aE+gv*aF+gw*qB+aG*xo+aaw>>(uint(mR)%64)
aay=aax+gx
mS=4227858432
asf=aax-aay&mS
*_u32(a,uint32(Gs))=uint32(asf)
aaz=base.I64_extend_i32_s(GB)
xq=base.I64_extend_i32_s(tk*GF)
xr=base.I64_extend_i32_s(Gw<<(uint(cw)%32))
aaA=base.I64_extend_i32_s(GC)
aaB=base.I64_extend_i32_s(tj*tl)*qC+aaA*aaA+xq*xr+dQ*mP+gw*ji+aE*aG
aaC=aaB+gx
aaD=jj*xq+aF*aaz+dR*mP+gw*dQ+aG*mO+aaC>>(uint(gy)%64)
aaE=aaD+mQ
aaF=aF*mO+aE*aaz+xq*gv+jj*mP+gw*xr+aG*dQ+aaE>>(uint(mR)%64)
aaG=aaF+gx
asg=aaF-aaG&mS
*_u32(a,uint32(Gx))=uint32(asg)
aaH=ji*qC+dR*dQ+aE*gv+aF*xp+aG*qB+aay>>(uint(gy)%64)
aaI=aaH+mQ
mT=4261412864
ash=aaH-aaI&mT
*_u32(a,uint32(GI))=uint32(ash)
aaJ=aF*xn+aE*mO+gv*mP+gw*jj+aG*dR+aaG>>(uint(gy)%64)
aaK=aaJ+mQ
asi=aaJ-aaK&mT
*_u32(a,uint32(Gt))=uint32(asi)
aaL=base.I64_extend_i32_s(GH)
aaM=gv*ji+dR*dR+dQ*jj+aE*xo+aF*qB+aG*aaL+aaI>>(uint(mR)%64)
aaN=aaM+gx
asj=aaM-aaN&mS
*_u32(a,uint32(GD))=uint32(asj)
aaO= -67108864
aaP=aat-aau&aaO+aaK>>(uint(mR)%64)
aaQ=aaP+gx
ask=aav-aaw&mT+int64(uint64(aaQ)>>(uint(gy)%64))
*_u32(a,uint32(Gz))=uint32(ask)
asl=aaP-aaQ&mS
*_u32(a,uint32(Gv))=uint32(asl)
aaR=dQ*gv+qC*xr+ji*xp+aE*qB+aF*aaL+aaN>>(uint(gy)%64)
aaS=aaR+mQ
asm=aaR-aaS&mT
*_u32(a,uint32(GG))=uint32(asm)
aaT=aaB-aaC&aaO+aaS>>(uint(mR)%64)*19
aaU=aaT+gx
asn=aaD-aaE&mT+int64(uint64(aaU)>>(uint(gy)%64))
*_u32(a,uint32(GA))=uint32(asn)
aso=aaT-aaU&mS
*_u32(a,uint32(b))=uint32(aso)
GJ=b+24
GK=b+12
GL= *_i32(a,uint32(GK))
cx=1
dS=base.I64_extend_i32_s(GL<<(uint(cx)%32))
xs=base.I64_extend_i32_s(GL)
GM=b+16
GN= *_i32(a,uint32(GM))
dT=base.I64_extend_i32_s(GN)
GO=b+8
GP= *_i32(a,uint32(GO))
jk=base.I64_extend_i32_s(GP<<(uint(cx)%32))
GQ=b+20
tn= *_i32(a,uint32(GQ))
jl=base.I64_extend_i32_s(tn<<(uint(cx)%32))
GR=b+4
GS= *_i32(a,uint32(GR))
aH=base.I64_extend_i32_s(GS<<(uint(cx)%32))
to= *_i32(a,uint32(GJ))
gz=base.I64_extend_i32_s(to)
GT= *_i32(a,uint32(b))
aI=base.I64_extend_i32_s(GT<<(uint(cx)%32))
GU=b+32
GV= *_i32(a,uint32(GU))
GW=19
gA=base.I64_extend_i32_s(GV*GW)
qD=base.I64_extend_i32_s(GV)
GX=b+36
GY= *_i32(a,uint32(GX))
tp=38
aJ=base.I64_extend_i32_s(GY*tp)
GZ=b+28
tq= *_i32(a,uint32(GZ))
xt=base.I64_extend_i32_s(tq<<(uint(cx)%32))
qE=base.I64_extend_i32_s(tn)
mU=base.I64_extend_i32_s(GP)
mV=base.I64_extend_i32_s(tq*tp)
xu=base.I64_extend_i32_s(tq)
aaV=aH*dS+mU*mU+aI*dT+mV*xu+gA*base.I64_extend_i32_s(to<<(uint(cx)%32))+aJ*jl
gB=33554432
aaW=aaV+gB
gC=26
aaX=aH*dT+jk*xs+qE*aI+gA*xt+aJ*gz+aaW>>(uint(gC)%64)
mW=16777216
aaY=aaX+mW
mX=25
aaZ=dS*xs+dT*jk+jl*aH+gz*aI+gA*qD+aJ*xt+aaY>>(uint(mX)%64)
aa0=aaZ+gB
mY=4227858432
asp=aaZ-aa0&mY
*_u32(a,uint32(GJ))=uint32(asp)
aa1=base.I64_extend_i32_s(GS)
xv=base.I64_extend_i32_s(to*GW)
xw=base.I64_extend_i32_s(GN<<(uint(cx)%32))
aa2=base.I64_extend_i32_s(GT)
aa3=base.I64_extend_i32_s(tn*tp)*qE+aa2*aa2+xv*xw+dS*mV+gA*jk+aH*aJ
aa4=aa3+gB
aa5=jl*xv+aI*aa1+dT*mV+gA*dS+aJ*mU+aa4>>(uint(gC)%64)
aa6=aa5+mW
aa7=aI*mU+aH*aa1+xv*gz+jl*mV+gA*xw+aJ*dS+aa6>>(uint(mX)%64)
aa8=aa7+gB
asq=aa7-aa8&mY
*_u32(a,uint32(GO))=uint32(asq)
aa9=jk*qE+dT*dS+aH*gz+aI*xu+aJ*qD+aa0>>(uint(gC)%64)
aba=aa9+mW
mZ=4261412864
asr=aa9-aba&mZ
*_u32(a,uint32(GZ))=uint32(asr)
abb=aI*xs+aH*mU+gz*mV+gA*jl+aJ*dT+aa8>>(uint(gC)%64)
abc=abb+mW
ass=abb-abc&mZ
*_u32(a,uint32(GK))=uint32(ass)
abd=base.I64_extend_i32_s(GY)
abe=gz*jk+dT*dT+dS*jl+aH*xt+aI*qD+aJ*abd+aba>>(uint(mX)%64)
abf=abe+gB
ast=abe-abf&mY
*_u32(a,uint32(GU))=uint32(ast)
abg= -67108864
abh=aaV-aaW&abg+abc>>(uint(mX)%64)
abi=abh+gB
asu=aaX-aaY&mZ+int64(uint64(abi)>>(uint(gC)%64))
*_u32(a,uint32(GQ))=uint32(asu)
asv=abh-abi&mY
*_u32(a,uint32(GM))=uint32(asv)
abj=dS*gz+qE*xw+jk*xu+aH*qD+aI*abd+abf>>(uint(gC)%64)
abk=abj+mW
asw=abj-abk&mZ
*_u32(a,uint32(GX))=uint32(asw)
abl=aa3-aa4&abg+abk>>(uint(mX)%64)*19
abm=abl+gB
asx=aa5-aa6&mZ+int64(uint64(abm)>>(uint(gC)%64))
*_u32(a,uint32(GR))=uint32(asx)
asy=abl-abm&mY
*_u32(a,uint32(b))=uint32(asy)
G1=b+24
G2=b+12
G3= *_i32(a,uint32(G2))
cy=1
dU=base.I64_extend_i32_s(G3<<(uint(cy)%32))
xx=base.I64_extend_i32_s(G3)
G4=b+16
G5= *_i32(a,uint32(G4))
dV=base.I64_extend_i32_s(G5)
G6=b+8
G7= *_i32(a,uint32(G6))
jm=base.I64_extend_i32_s(G7<<(uint(cy)%32))
G8=b+20
tr= *_i32(a,uint32(G8))
jn=base.I64_extend_i32_s(tr<<(uint(cy)%32))
G9=b+4
Ha= *_i32(a,uint32(G9))
aK=base.I64_extend_i32_s(Ha<<(uint(cy)%32))
ts= *_i32(a,uint32(G1))
gD=base.I64_extend_i32_s(ts)
Hb= *_i32(a,uint32(b))
aL=base.I64_extend_i32_s(Hb<<(uint(cy)%32))
Hc=b+32
Hd= *_i32(a,uint32(Hc))
He=19
gE=base.I64_extend_i32_s(Hd*He)
qF=base.I64_extend_i32_s(Hd)
Hf=b+36
Hg= *_i32(a,uint32(Hf))
tt=38
aM=base.I64_extend_i32_s(Hg*tt)
Hh=b+28
tu= *_i32(a,uint32(Hh))
xy=base.I64_extend_i32_s(tu<<(uint(cy)%32))
qG=base.I64_extend_i32_s(tr)
m0=base.I64_extend_i32_s(G7)
m1=base.I64_extend_i32_s(tu*tt)
xz=base.I64_extend_i32_s(tu)
abn=aK*dU+m0*m0+aL*dV+m1*xz+gE*base.I64_extend_i32_s(ts<<(uint(cy)%32))+aM*jn
gF=33554432
abo=abn+gF
gG=26
abp=aK*dV+jm*xx+qG*aL+gE*xy+aM*gD+abo>>(uint(gG)%64)
m2=16777216
abq=abp+m2
m3=25
abr=dU*xx+dV*jm+jn*aK+gD*aL+gE*qF+aM*xy+abq>>(uint(m3)%64)
abs=abr+gF
m4=4227858432
asz=abr-abs&m4
*_u32(a,uint32(G1))=uint32(asz)
abt=base.I64_extend_i32_s(Ha)
xA=base.I64_extend_i32_s(ts*He)
xB=base.I64_extend_i32_s(G5<<(uint(cy)%32))
abu=base.I64_extend_i32_s(Hb)
abv=base.I64_extend_i32_s(tr*tt)*qG+abu*abu+xA*xB+dU*m1+gE*jm+aK*aM
abw=abv+gF
abx=jn*xA+aL*abt+dV*m1+gE*dU+aM*m0+abw>>(uint(gG)%64)
aby=abx+m2
abz=aL*m0+aK*abt+xA*gD+jn*m1+gE*xB+aM*dU+aby>>(uint(m3)%64)
abA=abz+gF
asA=abz-abA&m4
*_u32(a,uint32(G6))=uint32(asA)
abB=jm*qG+dV*dU+aK*gD+aL*xz+aM*qF+abs>>(uint(gG)%64)
abC=abB+m2
m5=4261412864
asB=abB-abC&m5
*_u32(a,uint32(Hh))=uint32(asB)
abD=aL*xx+aK*m0+gD*m1+gE*jn+aM*dV+abA>>(uint(gG)%64)
abE=abD+m2
asC=abD-abE&m5
*_u32(a,uint32(G2))=uint32(asC)
abF=base.I64_extend_i32_s(Hg)
abG=gD*jm+dV*dV+dU*jn+aK*xy+aL*qF+aM*abF+abC>>(uint(m3)%64)
abH=abG+gF
asD=abG-abH&m4
*_u32(a,uint32(Hc))=uint32(asD)
abI= -67108864
abJ=abn-abo&abI+abE>>(uint(m3)%64)
abK=abJ+gF
asE=abp-abq&m5+int64(uint64(abK)>>(uint(gG)%64))
*_u32(a,uint32(G8))=uint32(asE)
asF=abJ-abK&m4
*_u32(a,uint32(G4))=uint32(asF)
abL=dU*gD+qG*xB+jm*xz+aK*qF+aL*abF+abH>>(uint(gG)%64)
abM=abL+m2
asG=abL-abM&m5
*_u32(a,uint32(Hf))=uint32(asG)
abN=abv-abw&abI+abM>>(uint(m3)%64)*19
abO=abN+gF
asH=abx-aby&m5+int64(uint64(abO)>>(uint(gG)%64))
*_u32(a,uint32(G9))=uint32(asH)
asI=abN-abO&m4
*_u32(a,uint32(b))=uint32(asI)
Hi=b+24
Hj=b+12
Hk= *_i32(a,uint32(Hj))
cz=1
dW=base.I64_extend_i32_s(Hk<<(uint(cz)%32))
xC=base.I64_extend_i32_s(Hk)
Hl=b+16
Hm= *_i32(a,uint32(Hl))
dX=base.I64_extend_i32_s(Hm)
Hn=b+8
Ho= *_i32(a,uint32(Hn))
jo=base.I64_extend_i32_s(Ho<<(uint(cz)%32))
Hp=b+20
tv= *_i32(a,uint32(Hp))
jp=base.I64_extend_i32_s(tv<<(uint(cz)%32))
Hq=b+4
Hr= *_i32(a,uint32(Hq))
aN=base.I64_extend_i32_s(Hr<<(uint(cz)%32))
tw= *_i32(a,uint32(Hi))
gH=base.I64_extend_i32_s(tw)
Hs= *_i32(a,uint32(b))
aO=base.I64_extend_i32_s(Hs<<(uint(cz)%32))
Ht=b+32
Hu= *_i32(a,uint32(Ht))
Hv=19
gI=base.I64_extend_i32_s(Hu*Hv)
qH=base.I64_extend_i32_s(Hu)
Hw=b+36
Hx= *_i32(a,uint32(Hw))
tx=38
aP=base.I64_extend_i32_s(Hx*tx)
Hy=b+28
ty= *_i32(a,uint32(Hy))
xD=base.I64_extend_i32_s(ty<<(uint(cz)%32))
qI=base.I64_extend_i32_s(tv)
m6=base.I64_extend_i32_s(Ho)
m7=base.I64_extend_i32_s(ty*tx)
xE=base.I64_extend_i32_s(ty)
abP=aN*dW+m6*m6+aO*dX+m7*xE+gI*base.I64_extend_i32_s(tw<<(uint(cz)%32))+aP*jp
gJ=33554432
abQ=abP+gJ
gK=26
abR=aN*dX+jo*xC+qI*aO+gI*xD+aP*gH+abQ>>(uint(gK)%64)
m8=16777216
abS=abR+m8
m9=25
abT=dW*xC+dX*jo+jp*aN+gH*aO+gI*qH+aP*xD+abS>>(uint(m9)%64)
abU=abT+gJ
na=4227858432
asJ=abT-abU&na
*_u32(a,uint32(Hi))=uint32(asJ)
abV=base.I64_extend_i32_s(Hr)
xF=base.I64_extend_i32_s(tw*Hv)
xG=base.I64_extend_i32_s(Hm<<(uint(cz)%32))
abW=base.I64_extend_i32_s(Hs)
abX=base.I64_extend_i32_s(tv*tx)*qI+abW*abW+xF*xG+dW*m7+gI*jo+aN*aP
abY=abX+gJ
abZ=jp*xF+aO*abV+dX*m7+gI*dW+aP*m6+abY>>(uint(gK)%64)
ab0=abZ+m8
ab1=aO*m6+aN*abV+xF*gH+jp*m7+gI*xG+aP*dW+ab0>>(uint(m9)%64)
ab2=ab1+gJ
asK=ab1-ab2&na
*_u32(a,uint32(Hn))=uint32(asK)
ab3=jo*qI+dX*dW+aN*gH+aO*xE+aP*qH+abU>>(uint(gK)%64)
ab4=ab3+m8
nb=4261412864
asL=ab3-ab4&nb
*_u32(a,uint32(Hy))=uint32(asL)
ab5=aO*xC+aN*m6+gH*m7+gI*jp+aP*dX+ab2>>(uint(gK)%64)
ab6=ab5+m8
asM=ab5-ab6&nb
*_u32(a,uint32(Hj))=uint32(asM)
ab7=base.I64_extend_i32_s(Hx)
ab8=gH*jo+dX*dX+dW*jp+aN*xD+aO*qH+aP*ab7+ab4>>(uint(m9)%64)
ab9=ab8+gJ
asN=ab8-ab9&na
*_u32(a,uint32(Ht))=uint32(asN)
aca= -67108864
acb=abP-abQ&aca+ab6>>(uint(m9)%64)
acc=acb+gJ
asO=abR-abS&nb+int64(uint64(acc)>>(uint(gK)%64))
*_u32(a,uint32(Hp))=uint32(asO)
asP=acb-acc&na
*_u32(a,uint32(Hl))=uint32(asP)
acd=dW*gH+qI*xG+jo*xE+aN*qH+aO*ab7+ab9>>(uint(gK)%64)
ace=acd+m8
asQ=acd-ace&nb
*_u32(a,uint32(Hw))=uint32(asQ)
acf=abX-abY&aca+ace>>(uint(m9)%64)*19
acg=acf+gJ
asR=abZ-ab0&nb+int64(uint64(acg)>>(uint(gK)%64))
*_u32(a,uint32(Hq))=uint32(asR)
asS=acf-acg&na
*_u32(a,uint32(b))=uint32(asS)
Hz=b+24
HA=b+12
HB= *_i32(a,uint32(HA))
cA=1
dY=base.I64_extend_i32_s(HB<<(uint(cA)%32))
xH=base.I64_extend_i32_s(HB)
HC=b+16
HD= *_i32(a,uint32(HC))
dZ=base.I64_extend_i32_s(HD)
HE=b+8
HF= *_i32(a,uint32(HE))
jq=base.I64_extend_i32_s(HF<<(uint(cA)%32))
HG=b+20
tz= *_i32(a,uint32(HG))
jr=base.I64_extend_i32_s(tz<<(uint(cA)%32))
HH=b+4
HI= *_i32(a,uint32(HH))
aQ=base.I64_extend_i32_s(HI<<(uint(cA)%32))
tA= *_i32(a,uint32(Hz))
gL=base.I64_extend_i32_s(tA)
HJ= *_i32(a,uint32(b))
aR=base.I64_extend_i32_s(HJ<<(uint(cA)%32))
HK=b+32
HL= *_i32(a,uint32(HK))
HM=19
gM=base.I64_extend_i32_s(HL*HM)
qJ=base.I64_extend_i32_s(HL)
HN=b+36
HO= *_i32(a,uint32(HN))
tB=38
aS=base.I64_extend_i32_s(HO*tB)
HP=b+28
tC= *_i32(a,uint32(HP))
xI=base.I64_extend_i32_s(tC<<(uint(cA)%32))
qK=base.I64_extend_i32_s(tz)
nc=base.I64_extend_i32_s(HF)
nd=base.I64_extend_i32_s(tC*tB)
xJ=base.I64_extend_i32_s(tC)
ach=aQ*dY+nc*nc+aR*dZ+nd*xJ+gM*base.I64_extend_i32_s(tA<<(uint(cA)%32))+aS*jr
gN=33554432
aci=ach+gN
gO=26
acj=aQ*dZ+jq*xH+qK*aR+gM*xI+aS*gL+aci>>(uint(gO)%64)
ne=16777216
ack=acj+ne
nf=25
acl=dY*xH+dZ*jq+jr*aQ+gL*aR+gM*qJ+aS*xI+ack>>(uint(nf)%64)
acm=acl+gN
ng=4227858432
asT=acl-acm&ng
*_u32(a,uint32(Hz))=uint32(asT)
acn=base.I64_extend_i32_s(HI)
xK=base.I64_extend_i32_s(tA*HM)
xL=base.I64_extend_i32_s(HD<<(uint(cA)%32))
aco=base.I64_extend_i32_s(HJ)
acp=base.I64_extend_i32_s(tz*tB)*qK+aco*aco+xK*xL+dY*nd+gM*jq+aQ*aS
acq=acp+gN
acr=jr*xK+aR*acn+dZ*nd+gM*dY+aS*nc+acq>>(uint(gO)%64)
acs=acr+ne
act=aR*nc+aQ*acn+xK*gL+jr*nd+gM*xL+aS*dY+acs>>(uint(nf)%64)
acu=act+gN
asU=act-acu&ng
*_u32(a,uint32(HE))=uint32(asU)
acv=jq*qK+dZ*dY+aQ*gL+aR*xJ+aS*qJ+acm>>(uint(gO)%64)
acw=acv+ne
nh=4261412864
asV=acv-acw&nh
*_u32(a,uint32(HP))=uint32(asV)
acx=aR*xH+aQ*nc+gL*nd+gM*jr+aS*dZ+acu>>(uint(gO)%64)
acy=acx+ne
asW=acx-acy&nh
*_u32(a,uint32(HA))=uint32(asW)
acz=base.I64_extend_i32_s(HO)
acA=gL*jq+dZ*dZ+dY*jr+aQ*xI+aR*qJ+aS*acz+acw>>(uint(nf)%64)
acB=acA+gN
asX=acA-acB&ng
*_u32(a,uint32(HK))=uint32(asX)
acC= -67108864
acD=ach-aci&acC+acy>>(uint(nf)%64)
acE=acD+gN
asY=acj-ack&nh+int64(uint64(acE)>>(uint(gO)%64))
*_u32(a,uint32(HG))=uint32(asY)
asZ=acD-acE&ng
*_u32(a,uint32(HC))=uint32(asZ)
acF=dY*gL+qK*xL+jq*xJ+aQ*qJ+aR*acz+acB>>(uint(gO)%64)
acG=acF+ne
as0=acF-acG&nh
*_u32(a,uint32(HN))=uint32(as0)
acH=acp-acq&acC+acG>>(uint(nf)%64)*19
acI=acH+gN
as1=acr-acs&nh+int64(uint64(acI)>>(uint(gO)%64))
*_u32(a,uint32(HH))=uint32(as1)
as2=acH-acI&ng
*_u32(a,uint32(b))=uint32(as2)
HQ=b+24
HR=b+12
HS= *_i32(a,uint32(HR))
cB=1
d0=base.I64_extend_i32_s(HS<<(uint(cB)%32))
xM=base.I64_extend_i32_s(HS)
HT=b+16
HU= *_i32(a,uint32(HT))
d1=base.I64_extend_i32_s(HU)
HV=b+8
HW= *_i32(a,uint32(HV))
js=base.I64_extend_i32_s(HW<<(uint(cB)%32))
HX=b+20
tD= *_i32(a,uint32(HX))
jt=base.I64_extend_i32_s(tD<<(uint(cB)%32))
HY=b+4
HZ= *_i32(a,uint32(HY))
aT=base.I64_extend_i32_s(HZ<<(uint(cB)%32))
tE= *_i32(a,uint32(HQ))
gP=base.I64_extend_i32_s(tE)
H0= *_i32(a,uint32(b))
aU=base.I64_extend_i32_s(H0<<(uint(cB)%32))
H1=b+32
H2= *_i32(a,uint32(H1))
H3=19
gQ=base.I64_extend_i32_s(H2*H3)
qL=base.I64_extend_i32_s(H2)
H4=b+36
H5= *_i32(a,uint32(H4))
tF=38
aV=base.I64_extend_i32_s(H5*tF)
H6=b+28
tG= *_i32(a,uint32(H6))
xN=base.I64_extend_i32_s(tG<<(uint(cB)%32))
qM=base.I64_extend_i32_s(tD)
ni=base.I64_extend_i32_s(HW)
nj=base.I64_extend_i32_s(tG*tF)
xO=base.I64_extend_i32_s(tG)
acJ=aT*d0+ni*ni+aU*d1+nj*xO+gQ*base.I64_extend_i32_s(tE<<(uint(cB)%32))+aV*jt
gR=33554432
acK=acJ+gR
gS=26
acL=aT*d1+js*xM+qM*aU+gQ*xN+aV*gP+acK>>(uint(gS)%64)
nk=16777216
acM=acL+nk
nl=25
acN=d0*xM+d1*js+jt*aT+gP*aU+gQ*qL+aV*xN+acM>>(uint(nl)%64)
acO=acN+gR
nm=4227858432
as3=acN-acO&nm
*_u32(a,uint32(HQ))=uint32(as3)
acP=base.I64_extend_i32_s(HZ)
xP=base.I64_extend_i32_s(tE*H3)
xQ=base.I64_extend_i32_s(HU<<(uint(cB)%32))
acQ=base.I64_extend_i32_s(H0)
acR=base.I64_extend_i32_s(tD*tF)*qM+acQ*acQ+xP*xQ+d0*nj+gQ*js+aT*aV
acS=acR+gR
acT=jt*xP+aU*acP+d1*nj+gQ*d0+aV*ni+acS>>(uint(gS)%64)
acU=acT+nk
acV=aU*ni+aT*acP+xP*gP+jt*nj+gQ*xQ+aV*d0+acU>>(uint(nl)%64)
acW=acV+gR
as4=acV-acW&nm
*_u32(a,uint32(HV))=uint32(as4)
acX=js*qM+d1*d0+aT*gP+aU*xO+aV*qL+acO>>(uint(gS)%64)
acY=acX+nk
nn=4261412864
as5=acX-acY&nn
*_u32(a,uint32(H6))=uint32(as5)
acZ=aU*xM+aT*ni+gP*nj+gQ*jt+aV*d1+acW>>(uint(gS)%64)
ac0=acZ+nk
as6=acZ-ac0&nn
*_u32(a,uint32(HR))=uint32(as6)
ac1=base.I64_extend_i32_s(H5)
ac2=gP*js+d1*d1+d0*jt+aT*xN+aU*qL+aV*ac1+acY>>(uint(nl)%64)
ac3=ac2+gR
as7=ac2-ac3&nm
*_u32(a,uint32(H1))=uint32(as7)
ac4= -67108864
ac5=acJ-acK&ac4+ac0>>(uint(nl)%64)
ac6=ac5+gR
as8=acL-acM&nn+int64(uint64(ac6)>>(uint(gS)%64))
*_u32(a,uint32(HX))=uint32(as8)
as9=ac5-ac6&nm
*_u32(a,uint32(HT))=uint32(as9)
ac7=d0*gP+qM*xQ+js*xO+aT*qL+aU*ac1+ac3>>(uint(gS)%64)
ac8=ac7+nk
ata=ac7-ac8&nn
*_u32(a,uint32(H4))=uint32(ata)
ac9=acR-acS&ac4+ac8>>(uint(nl)%64)*19
ada=ac9+gR
atb=acT-acU&nn+int64(uint64(ada)>>(uint(gS)%64))
*_u32(a,uint32(HY))=uint32(atb)
atc=ac9-ada&nm
*_u32(a,uint32(b))=uint32(atc)
H7=b+24
H8=b+12
H9= *_i32(a,uint32(H8))
cC=1
d2=base.I64_extend_i32_s(H9<<(uint(cC)%32))
xR=base.I64_extend_i32_s(H9)
Ia=b+16
Ib= *_i32(a,uint32(Ia))
d3=base.I64_extend_i32_s(Ib)
Ic=b+8
Id= *_i32(a,uint32(Ic))
ju=base.I64_extend_i32_s(Id<<(uint(cC)%32))
Ie=b+20
tH= *_i32(a,uint32(Ie))
jv=base.I64_extend_i32_s(tH<<(uint(cC)%32))
If=b+4
Ig= *_i32(a,uint32(If))
aW=base.I64_extend_i32_s(Ig<<(uint(cC)%32))
tI= *_i32(a,uint32(H7))
gT=base.I64_extend_i32_s(tI)
Ih= *_i32(a,uint32(b))
aX=base.I64_extend_i32_s(Ih<<(uint(cC)%32))
Ii=b+32
Ij= *_i32(a,uint32(Ii))
Ik=19
gU=base.I64_extend_i32_s(Ij*Ik)
qN=base.I64_extend_i32_s(Ij)
Il=b+36
Im= *_i32(a,uint32(Il))
tJ=38
aY=base.I64_extend_i32_s(Im*tJ)
In=b+28
tK= *_i32(a,uint32(In))
xS=base.I64_extend_i32_s(tK<<(uint(cC)%32))
qO=base.I64_extend_i32_s(tH)
no=base.I64_extend_i32_s(Id)
np=base.I64_extend_i32_s(tK*tJ)
xT=base.I64_extend_i32_s(tK)
adb=aW*d2+no*no+aX*d3+np*xT+gU*base.I64_extend_i32_s(tI<<(uint(cC)%32))+aY*jv
gV=33554432
adc=adb+gV
gW=26
add=aW*d3+ju*xR+qO*aX+gU*xS+aY*gT+adc>>(uint(gW)%64)
nq=16777216
ade=add+nq
nr=25
adf=d2*xR+d3*ju+jv*aW+gT*aX+gU*qN+aY*xS+ade>>(uint(nr)%64)
adg=adf+gV
ns=4227858432
atd=adf-adg&ns
*_u32(a,uint32(H7))=uint32(atd)
adh=base.I64_extend_i32_s(Ig)
xU=base.I64_extend_i32_s(tI*Ik)
xV=base.I64_extend_i32_s(Ib<<(uint(cC)%32))
adi=base.I64_extend_i32_s(Ih)
adj=base.I64_extend_i32_s(tH*tJ)*qO+adi*adi+xU*xV+d2*np+gU*ju+aW*aY
adk=adj+gV
adl=jv*xU+aX*adh+d3*np+gU*d2+aY*no+adk>>(uint(gW)%64)
adm=adl+nq
adn=aX*no+aW*adh+xU*gT+jv*np+gU*xV+aY*d2+adm>>(uint(nr)%64)
ado=adn+gV
ate=adn-ado&ns
*_u32(a,uint32(Ic))=uint32(ate)
adp=ju*qO+d3*d2+aW*gT+aX*xT+aY*qN+adg>>(uint(gW)%64)
adq=adp+nq
nt=4261412864
atf=adp-adq&nt
*_u32(a,uint32(In))=uint32(atf)
adr=aX*xR+aW*no+gT*np+gU*jv+aY*d3+ado>>(uint(gW)%64)
ads=adr+nq
atg=adr-ads&nt
*_u32(a,uint32(H8))=uint32(atg)
adt=base.I64_extend_i32_s(Im)
adu=gT*ju+d3*d3+d2*jv+aW*xS+aX*qN+aY*adt+adq>>(uint(nr)%64)
adv=adu+gV
ath=adu-adv&ns
*_u32(a,uint32(Ii))=uint32(ath)
adw= -67108864
adx=adb-adc&adw+ads>>(uint(nr)%64)
ady=adx+gV
ati=add-ade&nt+int64(uint64(ady)>>(uint(gW)%64))
*_u32(a,uint32(Ie))=uint32(ati)
atj=adx-ady&ns
*_u32(a,uint32(Ia))=uint32(atj)
adz=d2*gT+qO*xV+ju*xT+aW*qN+aX*adt+adv>>(uint(gW)%64)
adA=adz+nq
atk=adz-adA&nt
*_u32(a,uint32(Il))=uint32(atk)
adB=adj-adk&adw+adA>>(uint(nr)%64)*19
adC=adB+gV
atl=adl-adm&nt+int64(uint64(adC)>>(uint(gW)%64))
*_u32(a,uint32(If))=uint32(atl)
atm=adB-adC&ns
*_u32(a,uint32(b))=uint32(atm)
Io=b+24
Ip=b+12
Iq= *_i32(a,uint32(Ip))
cD=1
d4=base.I64_extend_i32_s(Iq<<(uint(cD)%32))
xW=base.I64_extend_i32_s(Iq)
Ir=b+16
Is= *_i32(a,uint32(Ir))
d5=base.I64_extend_i32_s(Is)
It=b+8
Iu= *_i32(a,uint32(It))
jw=base.I64_extend_i32_s(Iu<<(uint(cD)%32))
Iv=b+20
tL= *_i32(a,uint32(Iv))
jx=base.I64_extend_i32_s(tL<<(uint(cD)%32))
Iw=b+4
Ix= *_i32(a,uint32(Iw))
aZ=base.I64_extend_i32_s(Ix<<(uint(cD)%32))
tM= *_i32(a,uint32(Io))
gX=base.I64_extend_i32_s(tM)
Iy= *_i32(a,uint32(b))
a0=base.I64_extend_i32_s(Iy<<(uint(cD)%32))
Iz=b+32
IA= *_i32(a,uint32(Iz))
IB=19
gY=base.I64_extend_i32_s(IA*IB)
qP=base.I64_extend_i32_s(IA)
IC=b+36
ID= *_i32(a,uint32(IC))
tN=38
a1=base.I64_extend_i32_s(ID*tN)
IE=b+28
tO= *_i32(a,uint32(IE))
xX=base.I64_extend_i32_s(tO<<(uint(cD)%32))
qQ=base.I64_extend_i32_s(tL)
nu=base.I64_extend_i32_s(Iu)
nv=base.I64_extend_i32_s(tO*tN)
xY=base.I64_extend_i32_s(tO)
adD=aZ*d4+nu*nu+a0*d5+nv*xY+gY*base.I64_extend_i32_s(tM<<(uint(cD)%32))+a1*jx
gZ=33554432
adE=adD+gZ
g0=26
adF=aZ*d5+jw*xW+qQ*a0+gY*xX+a1*gX+adE>>(uint(g0)%64)
nw=16777216
adG=adF+nw
nx=25
adH=d4*xW+d5*jw+jx*aZ+gX*a0+gY*qP+a1*xX+adG>>(uint(nx)%64)
adI=adH+gZ
ny=4227858432
atn=adH-adI&ny
*_u32(a,uint32(Io))=uint32(atn)
adJ=base.I64_extend_i32_s(Ix)
xZ=base.I64_extend_i32_s(tM*IB)
x0=base.I64_extend_i32_s(Is<<(uint(cD)%32))
adK=base.I64_extend_i32_s(Iy)
adL=base.I64_extend_i32_s(tL*tN)*qQ+adK*adK+xZ*x0+d4*nv+gY*jw+aZ*a1
adM=adL+gZ
adN=jx*xZ+a0*adJ+d5*nv+gY*d4+a1*nu+adM>>(uint(g0)%64)
adO=adN+nw
adP=a0*nu+aZ*adJ+xZ*gX+jx*nv+gY*x0+a1*d4+adO>>(uint(nx)%64)
adQ=adP+gZ
ato=adP-adQ&ny
*_u32(a,uint32(It))=uint32(ato)
adR=jw*qQ+d5*d4+aZ*gX+a0*xY+a1*qP+adI>>(uint(g0)%64)
adS=adR+nw
nz=4261412864
atp=adR-adS&nz
*_u32(a,uint32(IE))=uint32(atp)
adT=a0*xW+aZ*nu+gX*nv+gY*jx+a1*d5+adQ>>(uint(g0)%64)
adU=adT+nw
atq=adT-adU&nz
*_u32(a,uint32(Ip))=uint32(atq)
adV=base.I64_extend_i32_s(ID)
adW=gX*jw+d5*d5+d4*jx+aZ*xX+a0*qP+a1*adV+adS>>(uint(nx)%64)
adX=adW+gZ
atr=adW-adX&ny
*_u32(a,uint32(Iz))=uint32(atr)
adY= -67108864
adZ=adD-adE&adY+adU>>(uint(nx)%64)
ad0=adZ+gZ
ats=adF-adG&nz+int64(uint64(ad0)>>(uint(g0)%64))
*_u32(a,uint32(Iv))=uint32(ats)
att=adZ-ad0&ny
*_u32(a,uint32(Ir))=uint32(att)
ad1=d4*gX+qQ*x0+jw*xY+aZ*qP+a0*adV+adX>>(uint(g0)%64)
ad2=ad1+nw
atu=ad1-ad2&nz
*_u32(a,uint32(IC))=uint32(atu)
ad3=adL-adM&adY+ad2>>(uint(nx)%64)*19
ad4=ad3+gZ
atv=adN-adO&nz+int64(uint64(ad4)>>(uint(g0)%64))
*_u32(a,uint32(Iw))=uint32(atv)
atw=ad3-ad4&ny
*_u32(a,uint32(b))=uint32(atw)
IF=b+24
IG=b+12
IH= *_i32(a,uint32(IG))
cE=1
d6=base.I64_extend_i32_s(IH<<(uint(cE)%32))
x1=base.I64_extend_i32_s(IH)
II=b+16
IJ= *_i32(a,uint32(II))
d7=base.I64_extend_i32_s(IJ)
IK=b+8
IL= *_i32(a,uint32(IK))
jy=base.I64_extend_i32_s(IL<<(uint(cE)%32))
IM=b+20
tP= *_i32(a,uint32(IM))
jz=base.I64_extend_i32_s(tP<<(uint(cE)%32))
IN=b+4
IO= *_i32(a,uint32(IN))
a2=base.I64_extend_i32_s(IO<<(uint(cE)%32))
tQ= *_i32(a,uint32(IF))
g1=base.I64_extend_i32_s(tQ)
IP= *_i32(a,uint32(b))
a3=base.I64_extend_i32_s(IP<<(uint(cE)%32))
IQ=b+32
IR= *_i32(a,uint32(IQ))
IS=19
g2=base.I64_extend_i32_s(IR*IS)
qR=base.I64_extend_i32_s(IR)
IT=b+36
IU= *_i32(a,uint32(IT))
tR=38
a4=base.I64_extend_i32_s(IU*tR)
IV=b+28
tS= *_i32(a,uint32(IV))
x2=base.I64_extend_i32_s(tS<<(uint(cE)%32))
qS=base.I64_extend_i32_s(tP)
nA=base.I64_extend_i32_s(IL)
nB=base.I64_extend_i32_s(tS*tR)
x3=base.I64_extend_i32_s(tS)
ad5=a2*d6+nA*nA+a3*d7+nB*x3+g2*base.I64_extend_i32_s(tQ<<(uint(cE)%32))+a4*jz
g3=33554432
ad6=ad5+g3
g4=26
ad7=a2*d7+jy*x1+qS*a3+g2*x2+a4*g1+ad6>>(uint(g4)%64)
nC=16777216
ad8=ad7+nC
nD=25
ad9=d6*x1+d7*jy+jz*a2+g1*a3+g2*qR+a4*x2+ad8>>(uint(nD)%64)
aea=ad9+g3
nE=4227858432
atx=ad9-aea&nE
*_u32(a,uint32(IF))=uint32(atx)
aeb=base.I64_extend_i32_s(IO)
x4=base.I64_extend_i32_s(tQ*IS)
x5=base.I64_extend_i32_s(IJ<<(uint(cE)%32))
aec=base.I64_extend_i32_s(IP)
aed=base.I64_extend_i32_s(tP*tR)*qS+aec*aec+x4*x5+d6*nB+g2*jy+a2*a4
aee=aed+g3
aef=jz*x4+a3*aeb+d7*nB+g2*d6+a4*nA+aee>>(uint(g4)%64)
aeg=aef+nC
aeh=a3*nA+a2*aeb+x4*g1+jz*nB+g2*x5+a4*d6+aeg>>(uint(nD)%64)
aei=aeh+g3
aty=aeh-aei&nE
*_u32(a,uint32(IK))=uint32(aty)
aej=jy*qS+d7*d6+a2*g1+a3*x3+a4*qR+aea>>(uint(g4)%64)
aek=aej+nC
nF=4261412864
atz=aej-aek&nF
*_u32(a,uint32(IV))=uint32(atz)
ael=a3*x1+a2*nA+g1*nB+g2*jz+a4*d7+aei>>(uint(g4)%64)
aem=ael+nC
atA=ael-aem&nF
*_u32(a,uint32(IG))=uint32(atA)
aen=base.I64_extend_i32_s(IU)
aeo=g1*jy+d7*d7+d6*jz+a2*x2+a3*qR+a4*aen+aek>>(uint(nD)%64)
aep=aeo+g3
atB=aeo-aep&nE
*_u32(a,uint32(IQ))=uint32(atB)
aeq= -67108864
aer=ad5-ad6&aeq+aem>>(uint(nD)%64)
aes=aer+g3
atC=ad7-ad8&nF+int64(uint64(aes)>>(uint(g4)%64))
*_u32(a,uint32(IM))=uint32(atC)
atD=aer-aes&nE
*_u32(a,uint32(II))=uint32(atD)
aet=d6*g1+qS*x5+jy*x3+a2*qR+a3*aen+aep>>(uint(g4)%64)
aeu=aet+nC
atE=aet-aeu&nF
*_u32(a,uint32(IT))=uint32(atE)
aev=aed-aee&aeq+aeu>>(uint(nD)%64)*19
aew=aev+g3
atF=aef-aeg&nF+int64(uint64(aew)>>(uint(g4)%64))
*_u32(a,uint32(IN))=uint32(atF)
atG=aev-aew&nE
*_u32(a,uint32(b))=uint32(atG)
IW=b+24
IX=b+12
IY= *_i32(a,uint32(IX))
cF=1
d8=base.I64_extend_i32_s(IY<<(uint(cF)%32))
x6=base.I64_extend_i32_s(IY)
IZ=b+16
I0= *_i32(a,uint32(IZ))
d9=base.I64_extend_i32_s(I0)
I1=b+8
I2= *_i32(a,uint32(I1))
jA=base.I64_extend_i32_s(I2<<(uint(cF)%32))
I3=b+20
tT= *_i32(a,uint32(I3))
jB=base.I64_extend_i32_s(tT<<(uint(cF)%32))
I4=b+4
I5= *_i32(a,uint32(I4))
a5=base.I64_extend_i32_s(I5<<(uint(cF)%32))
tU= *_i32(a,uint32(IW))
g5=base.I64_extend_i32_s(tU)
I6= *_i32(a,uint32(b))
a6=base.I64_extend_i32_s(I6<<(uint(cF)%32))
I7=b+32
I8= *_i32(a,uint32(I7))
I9=19
g6=base.I64_extend_i32_s(I8*I9)
qT=base.I64_extend_i32_s(I8)
Ja=b+36
Jb= *_i32(a,uint32(Ja))
tV=38
a7=base.I64_extend_i32_s(Jb*tV)
Jc=b+28
tW= *_i32(a,uint32(Jc))
x7=base.I64_extend_i32_s(tW<<(uint(cF)%32))
qU=base.I64_extend_i32_s(tT)
nG=base.I64_extend_i32_s(I2)
nH=base.I64_extend_i32_s(tW*tV)
x8=base.I64_extend_i32_s(tW)
aex=a5*d8+nG*nG+a6*d9+nH*x8+g6*base.I64_extend_i32_s(tU<<(uint(cF)%32))+a7*jB
g7=33554432
aey=aex+g7
g8=26
aez=a5*d9+jA*x6+qU*a6+g6*x7+a7*g5+aey>>(uint(g8)%64)
nI=16777216
aeA=aez+nI
nJ=25
aeB=d8*x6+d9*jA+jB*a5+g5*a6+g6*qT+a7*x7+aeA>>(uint(nJ)%64)
aeC=aeB+g7
nK=4227858432
atH=aeB-aeC&nK
*_u32(a,uint32(IW))=uint32(atH)
aeD=base.I64_extend_i32_s(I5)
x9=base.I64_extend_i32_s(tU*I9)
ya=base.I64_extend_i32_s(I0<<(uint(cF)%32))
aeE=base.I64_extend_i32_s(I6)
aeF=base.I64_extend_i32_s(tT*tV)*qU+aeE*aeE+x9*ya+d8*nH+g6*jA+a5*a7
aeG=aeF+g7
aeH=jB*x9+a6*aeD+d9*nH+g6*d8+a7*nG+aeG>>(uint(g8)%64)
aeI=aeH+nI
aeJ=a6*nG+a5*aeD+x9*g5+jB*nH+g6*ya+a7*d8+aeI>>(uint(nJ)%64)
aeK=aeJ+g7
atI=aeJ-aeK&nK
*_u32(a,uint32(I1))=uint32(atI)
aeL=jA*qU+d9*d8+a5*g5+a6*x8+a7*qT+aeC>>(uint(g8)%64)
aeM=aeL+nI
nL=4261412864
atJ=aeL-aeM&nL
*_u32(a,uint32(Jc))=uint32(atJ)
aeN=a6*x6+a5*nG+g5*nH+g6*jB+a7*d9+aeK>>(uint(g8)%64)
aeO=aeN+nI
atK=aeN-aeO&nL
*_u32(a,uint32(IX))=uint32(atK)
aeP=base.I64_extend_i32_s(Jb)
aeQ=g5*jA+d9*d9+d8*jB+a5*x7+a6*qT+a7*aeP+aeM>>(uint(nJ)%64)
aeR=aeQ+g7
atL=aeQ-aeR&nK
*_u32(a,uint32(I7))=uint32(atL)
aeS= -67108864
aeT=aex-aey&aeS+aeO>>(uint(nJ)%64)
aeU=aeT+g7
atM=aez-aeA&nL+int64(uint64(aeU)>>(uint(g8)%64))
*_u32(a,uint32(I3))=uint32(atM)
atN=aeT-aeU&nK
*_u32(a,uint32(IZ))=uint32(atN)
aeV=d8*g5+qU*ya+jA*x8+a5*qT+a6*aeP+aeR>>(uint(g8)%64)
aeW=aeV+nI
atO=aeV-aeW&nL
*_u32(a,uint32(Ja))=uint32(atO)
aeX=aeF-aeG&aeS+aeW>>(uint(nJ)%64)*19
aeY=aeX+g7
atP=aeH-aeI&nL+int64(uint64(aeY)>>(uint(g8)%64))
*_u32(a,uint32(I4))=uint32(atP)
atQ=aeX-aeY&nK
*_u32(a,uint32(b))=uint32(atQ)
Jd=b+24
Je=b+12
Jf= *_i32(a,uint32(Je))
cG=1
ea=base.I64_extend_i32_s(Jf<<(uint(cG)%32))
yb=base.I64_extend_i32_s(Jf)
Jg=b+16
Jh= *_i32(a,uint32(Jg))
eb=base.I64_extend_i32_s(Jh)
Ji=b+8
Jj= *_i32(a,uint32(Ji))
jC=base.I64_extend_i32_s(Jj<<(uint(cG)%32))
Jk=b+20
tX= *_i32(a,uint32(Jk))
jD=base.I64_extend_i32_s(tX<<(uint(cG)%32))
Jl=b+4
Jm= *_i32(a,uint32(Jl))
a8=base.I64_extend_i32_s(Jm<<(uint(cG)%32))
tY= *_i32(a,uint32(Jd))
g9=base.I64_extend_i32_s(tY)
Jn= *_i32(a,uint32(b))
a9=base.I64_extend_i32_s(Jn<<(uint(cG)%32))
Jo=b+32
Jp= *_i32(a,uint32(Jo))
Jq=19
ha=base.I64_extend_i32_s(Jp*Jq)
qV=base.I64_extend_i32_s(Jp)
Jr=b+36
Js= *_i32(a,uint32(Jr))
tZ=38
ba=base.I64_extend_i32_s(Js*tZ)
Jt=b+28
t0= *_i32(a,uint32(Jt))
yc=base.I64_extend_i32_s(t0<<(uint(cG)%32))
qW=base.I64_extend_i32_s(tX)
nM=base.I64_extend_i32_s(Jj)
nN=base.I64_extend_i32_s(t0*tZ)
yd=base.I64_extend_i32_s(t0)
aeZ=a8*ea+nM*nM+a9*eb+nN*yd+ha*base.I64_extend_i32_s(tY<<(uint(cG)%32))+ba*jD
hb=33554432
ae0=aeZ+hb
hc=26
ae1=a8*eb+jC*yb+qW*a9+ha*yc+ba*g9+ae0>>(uint(hc)%64)
nO=16777216
ae2=ae1+nO
nP=25
ae3=ea*yb+eb*jC+jD*a8+g9*a9+ha*qV+ba*yc+ae2>>(uint(nP)%64)
ae4=ae3+hb
nQ=4227858432
atR=ae3-ae4&nQ
*_u32(a,uint32(Jd))=uint32(atR)
ae5=base.I64_extend_i32_s(Jm)
ye=base.I64_extend_i32_s(tY*Jq)
yf=base.I64_extend_i32_s(Jh<<(uint(cG)%32))
ae6=base.I64_extend_i32_s(Jn)
ae7=base.I64_extend_i32_s(tX*tZ)*qW+ae6*ae6+ye*yf+ea*nN+ha*jC+a8*ba
ae8=ae7+hb
ae9=jD*ye+a9*ae5+eb*nN+ha*ea+ba*nM+ae8>>(uint(hc)%64)
afa=ae9+nO
afb=a9*nM+a8*ae5+ye*g9+jD*nN+ha*yf+ba*ea+afa>>(uint(nP)%64)
afc=afb+hb
atS=afb-afc&nQ
*_u32(a,uint32(Ji))=uint32(atS)
afd=jC*qW+eb*ea+a8*g9+a9*yd+ba*qV+ae4>>(uint(hc)%64)
afe=afd+nO
nR=4261412864
atT=afd-afe&nR
*_u32(a,uint32(Jt))=uint32(atT)
aff=a9*yb+a8*nM+g9*nN+ha*jD+ba*eb+afc>>(uint(hc)%64)
afg=aff+nO
atU=aff-afg&nR
*_u32(a,uint32(Je))=uint32(atU)
afh=base.I64_extend_i32_s(Js)
afi=g9*jC+eb*eb+ea*jD+a8*yc+a9*qV+ba*afh+afe>>(uint(nP)%64)
afj=afi+hb
atV=afi-afj&nQ
*_u32(a,uint32(Jo))=uint32(atV)
afk= -67108864
afl=aeZ-ae0&afk+afg>>(uint(nP)%64)
afm=afl+hb
atW=ae1-ae2&nR+int64(uint64(afm)>>(uint(hc)%64))
*_u32(a,uint32(Jk))=uint32(atW)
atX=afl-afm&nQ
*_u32(a,uint32(Jg))=uint32(atX)
afn=ea*g9+qW*yf+jC*yd+a8*qV+a9*afh+afj>>(uint(hc)%64)
afo=afn+nO
atY=afn-afo&nR
*_u32(a,uint32(Jr))=uint32(atY)
afp=ae7-ae8&afk+afo>>(uint(nP)%64)*19
afq=afp+hb
atZ=ae9-afa&nR+int64(uint64(afq)>>(uint(hc)%64))
*_u32(a,uint32(Jl))=uint32(atZ)
at0=afp-afq&nQ
*_u32(a,uint32(b))=uint32(at0)
Ju=b+24
Jv=b+12
Jw= *_i32(a,uint32(Jv))
cH=1
ec=base.I64_extend_i32_s(Jw<<(uint(cH)%32))
yg=base.I64_extend_i32_s(Jw)
Jx=b+16
Jy= *_i32(a,uint32(Jx))
ed=base.I64_extend_i32_s(Jy)
Jz=b+8
JA= *_i32(a,uint32(Jz))
jE=base.I64_extend_i32_s(JA<<(uint(cH)%32))
JB=b+20
t1= *_i32(a,uint32(JB))
jF=base.I64_extend_i32_s(t1<<(uint(cH)%32))
JC=b+4
JD= *_i32(a,uint32(JC))
bb=base.I64_extend_i32_s(JD<<(uint(cH)%32))
t2= *_i32(a,uint32(Ju))
hd=base.I64_extend_i32_s(t2)
JE= *_i32(a,uint32(b))
bc=base.I64_extend_i32_s(JE<<(uint(cH)%32))
JF=b+32
JG= *_i32(a,uint32(JF))
JH=19
he=base.I64_extend_i32_s(JG*JH)
qX=base.I64_extend_i32_s(JG)
JI=b+36
JJ= *_i32(a,uint32(JI))
t3=38
bd=base.I64_extend_i32_s(JJ*t3)
JK=b+28
t4= *_i32(a,uint32(JK))
yh=base.I64_extend_i32_s(t4<<(uint(cH)%32))
qY=base.I64_extend_i32_s(t1)
nS=base.I64_extend_i32_s(JA)
nT=base.I64_extend_i32_s(t4*t3)
yi=base.I64_extend_i32_s(t4)
afr=bb*ec+nS*nS+bc*ed+nT*yi+he*base.I64_extend_i32_s(t2<<(uint(cH)%32))+bd*jF
hf=33554432
afs=afr+hf
hg=26
aft=bb*ed+jE*yg+qY*bc+he*yh+bd*hd+afs>>(uint(hg)%64)
nU=16777216
afu=aft+nU
nV=25
afv=ec*yg+ed*jE+jF*bb+hd*bc+he*qX+bd*yh+afu>>(uint(nV)%64)
afw=afv+hf
nW=4227858432
at1=afv-afw&nW
*_u32(a,uint32(Ju))=uint32(at1)
afx=base.I64_extend_i32_s(JD)
yj=base.I64_extend_i32_s(t2*JH)
yk=base.I64_extend_i32_s(Jy<<(uint(cH)%32))
afy=base.I64_extend_i32_s(JE)
afz=base.I64_extend_i32_s(t1*t3)*qY+afy*afy+yj*yk+ec*nT+he*jE+bb*bd
afA=afz+hf
afB=jF*yj+bc*afx+ed*nT+he*ec+bd*nS+afA>>(uint(hg)%64)
afC=afB+nU
afD=bc*nS+bb*afx+yj*hd+jF*nT+he*yk+bd*ec+afC>>(uint(nV)%64)
afE=afD+hf
at2=afD-afE&nW
*_u32(a,uint32(Jz))=uint32(at2)
afF=jE*qY+ed*ec+bb*hd+bc*yi+bd*qX+afw>>(uint(hg)%64)
afG=afF+nU
nX=4261412864
at3=afF-afG&nX
*_u32(a,uint32(JK))=uint32(at3)
afH=bc*yg+bb*nS+hd*nT+he*jF+bd*ed+afE>>(uint(hg)%64)
afI=afH+nU
at4=afH-afI&nX
*_u32(a,uint32(Jv))=uint32(at4)
afJ=base.I64_extend_i32_s(JJ)
afK=hd*jE+ed*ed+ec*jF+bb*yh+bc*qX+bd*afJ+afG>>(uint(nV)%64)
afL=afK+hf
at5=afK-afL&nW
*_u32(a,uint32(JF))=uint32(at5)
afM= -67108864
afN=afr-afs&afM+afI>>(uint(nV)%64)
afO=afN+hf
at6=aft-afu&nX+int64(uint64(afO)>>(uint(hg)%64))
*_u32(a,uint32(JB))=uint32(at6)
at7=afN-afO&nW
*_u32(a,uint32(Jx))=uint32(at7)
afP=ec*hd+qY*yk+jE*yi+bb*qX+bc*afJ+afL>>(uint(hg)%64)
afQ=afP+nU
at8=afP-afQ&nX
*_u32(a,uint32(JI))=uint32(at8)
afR=afz-afA&afM+afQ>>(uint(nV)%64)*19
afS=afR+hf
at9=afB-afC&nX+int64(uint64(afS)>>(uint(hg)%64))
*_u32(a,uint32(JC))=uint32(at9)
aua=afR-afS&nW
*_u32(a,uint32(b))=uint32(aua)
JL=b+24
JM=b+12
JN= *_i32(a,uint32(JM))
cI=1
ee=base.I64_extend_i32_s(JN<<(uint(cI)%32))
yl=base.I64_extend_i32_s(JN)
JO=b+16
JP= *_i32(a,uint32(JO))
ef=base.I64_extend_i32_s(JP)
JQ=b+8
JR= *_i32(a,uint32(JQ))
jG=base.I64_extend_i32_s(JR<<(uint(cI)%32))
JS=b+20
t5= *_i32(a,uint32(JS))
jH=base.I64_extend_i32_s(t5<<(uint(cI)%32))
JT=b+4
JU= *_i32(a,uint32(JT))
be=base.I64_extend_i32_s(JU<<(uint(cI)%32))
t6= *_i32(a,uint32(JL))
hh=base.I64_extend_i32_s(t6)
JV= *_i32(a,uint32(b))
bf=base.I64_extend_i32_s(JV<<(uint(cI)%32))
JW=b+32
JX= *_i32(a,uint32(JW))
JY=19
hi=base.I64_extend_i32_s(JX*JY)
qZ=base.I64_extend_i32_s(JX)
JZ=b+36
J0= *_i32(a,uint32(JZ))
t7=38
bg=base.I64_extend_i32_s(J0*t7)
J1=b+28
t8= *_i32(a,uint32(J1))
ym=base.I64_extend_i32_s(t8<<(uint(cI)%32))
q0=base.I64_extend_i32_s(t5)
nY=base.I64_extend_i32_s(JR)
nZ=base.I64_extend_i32_s(t8*t7)
yn=base.I64_extend_i32_s(t8)
afT=be*ee+nY*nY+bf*ef+nZ*yn+hi*base.I64_extend_i32_s(t6<<(uint(cI)%32))+bg*jH
hj=33554432
afU=afT+hj
hk=26
afV=be*ef+jG*yl+q0*bf+hi*ym+bg*hh+afU>>(uint(hk)%64)
n0=16777216
afW=afV+n0
n1=25
afX=ee*yl+ef*jG+jH*be+hh*bf+hi*qZ+bg*ym+afW>>(uint(n1)%64)
afY=afX+hj
n2=4227858432
aub=afX-afY&n2
*_u32(a,uint32(JL))=uint32(aub)
afZ=base.I64_extend_i32_s(JU)
yo=base.I64_extend_i32_s(t6*JY)
yp=base.I64_extend_i32_s(JP<<(uint(cI)%32))
af0=base.I64_extend_i32_s(JV)
af1=base.I64_extend_i32_s(t5*t7)*q0+af0*af0+yo*yp+ee*nZ+hi*jG+be*bg
af2=af1+hj
af3=jH*yo+bf*afZ+ef*nZ+hi*ee+bg*nY+af2>>(uint(hk)%64)
af4=af3+n0
af5=bf*nY+be*afZ+yo*hh+jH*nZ+hi*yp+bg*ee+af4>>(uint(n1)%64)
af6=af5+hj
auc=af5-af6&n2
*_u32(a,uint32(JQ))=uint32(auc)
af7=jG*q0+ef*ee+be*hh+bf*yn+bg*qZ+afY>>(uint(hk)%64)
af8=af7+n0
n3=4261412864
aud=af7-af8&n3
*_u32(a,uint32(J1))=uint32(aud)
af9=bf*yl+be*nY+hh*nZ+hi*jH+bg*ef+af6>>(uint(hk)%64)
aga=af9+n0
aue=af9-aga&n3
*_u32(a,uint32(JM))=uint32(aue)
agb=base.I64_extend_i32_s(J0)
agc=hh*jG+ef*ef+ee*jH+be*ym+bf*qZ+bg*agb+af8>>(uint(n1)%64)
agd=agc+hj
auf=agc-agd&n2
*_u32(a,uint32(JW))=uint32(auf)
age= -67108864
agf=afT-afU&age+aga>>(uint(n1)%64)
agg=agf+hj
aug=afV-afW&n3+int64(uint64(agg)>>(uint(hk)%64))
*_u32(a,uint32(JS))=uint32(aug)
auh=agf-agg&n2
*_u32(a,uint32(JO))=uint32(auh)
agh=ee*hh+q0*yp+jG*yn+be*qZ+bf*agb+agd>>(uint(hk)%64)
agi=agh+n0
aui=agh-agi&n3
*_u32(a,uint32(JZ))=uint32(aui)
agj=af1-af2&age+agi>>(uint(n1)%64)*19
agk=agj+hj
auj=af3-af4&n3+int64(uint64(agk)>>(uint(hk)%64))
*_u32(a,uint32(JT))=uint32(auj)
auk=agj-agk&n2
*_u32(a,uint32(b))=uint32(auk)
pJ=b+48
Fn36970(m,pJ,b,pJ)
a=m.M
J2=b+72
J3=b+60
J4= *_i32(a,uint32(J3))
cJ=1
eg=base.I64_extend_i32_s(J4<<(uint(cJ)%32))
yq=base.I64_extend_i32_s(J4)
J5=b+64
J6= *_i32(a,uint32(J5))
eh=base.I64_extend_i32_s(J6)
J7=b+56
J8= *_i32(a,uint32(J7))
jI=base.I64_extend_i32_s(J8<<(uint(cJ)%32))
J9=b+68
t9= *_i32(a,uint32(J9))
jJ=base.I64_extend_i32_s(t9<<(uint(cJ)%32))
Ka=b+52
Kb= *_i32(a,uint32(Ka))
bh=base.I64_extend_i32_s(Kb<<(uint(cJ)%32))
ua= *_i32(a,uint32(J2))
hl=base.I64_extend_i32_s(ua)
Kc= *_i32(a,uint32(pJ))
bi=base.I64_extend_i32_s(Kc<<(uint(cJ)%32))
Kd=b+80
Ke= *_i32(a,uint32(Kd))
Kf=19
hm=base.I64_extend_i32_s(Ke*Kf)
q1=base.I64_extend_i32_s(Ke)
Kg=b+84
Kh= *_i32(a,uint32(Kg))
ub=38
bj=base.I64_extend_i32_s(Kh*ub)
Ki=b+76
uc= *_i32(a,uint32(Ki))
yr=base.I64_extend_i32_s(uc<<(uint(cJ)%32))
q2=base.I64_extend_i32_s(t9)
n4=base.I64_extend_i32_s(J8)
n5=base.I64_extend_i32_s(uc*ub)
ys=base.I64_extend_i32_s(uc)
agl=bh*eg+n4*n4+bi*eh+n5*ys+hm*base.I64_extend_i32_s(ua<<(uint(cJ)%32))+bj*jJ
hn=33554432
agm=agl+hn
ho=26
agn=bh*eh+jI*yq+q2*bi+hm*yr+bj*hl+agm>>(uint(ho)%64)
n6=16777216
ago=agn+n6
n7=25
agp=eg*yq+eh*jI+jJ*bh+hl*bi+hm*q1+bj*yr+ago>>(uint(n7)%64)
agq=agp+hn
n8=4227858432
aul=agp-agq&n8
*_u32(a,uint32(J2))=uint32(aul)
agr=base.I64_extend_i32_s(Kb)
yt=base.I64_extend_i32_s(ua*Kf)
yu=base.I64_extend_i32_s(J6<<(uint(cJ)%32))
ags=base.I64_extend_i32_s(Kc)
agt=base.I64_extend_i32_s(t9*ub)*q2+ags*ags+yt*yu+eg*n5+hm*jI+bh*bj
agu=agt+hn
agv=jJ*yt+bi*agr+eh*n5+hm*eg+bj*n4+agu>>(uint(ho)%64)
agw=agv+n6
agx=bi*n4+bh*agr+yt*hl+jJ*n5+hm*yu+bj*eg+agw>>(uint(n7)%64)
agy=agx+hn
aum=agx-agy&n8
*_u32(a,uint32(J7))=uint32(aum)
agz=jI*q2+eh*eg+bh*hl+bi*ys+bj*q1+agq>>(uint(ho)%64)
agA=agz+n6
n9=4261412864
aun=agz-agA&n9
*_u32(a,uint32(Ki))=uint32(aun)
agB=bi*yq+bh*n4+hl*n5+hm*jJ+bj*eh+agy>>(uint(ho)%64)
agC=agB+n6
auo=agB-agC&n9
*_u32(a,uint32(J3))=uint32(auo)
agD=base.I64_extend_i32_s(Kh)
agE=hl*jI+eh*eh+eg*jJ+bh*yr+bi*q1+bj*agD+agA>>(uint(n7)%64)
agF=agE+hn
aup=agE-agF&n8
*_u32(a,uint32(Kd))=uint32(aup)
agG= -67108864
agH=agl-agm&agG+agC>>(uint(n7)%64)
agI=agH+hn
auq=agn-ago&n9+int64(uint64(agI)>>(uint(ho)%64))
*_u32(a,uint32(J9))=uint32(auq)
aur=agH-agI&n8
*_u32(a,uint32(J5))=uint32(aur)
agJ=eg*hl+q2*yu+jI*ys+bh*q1+bi*agD+agF>>(uint(ho)%64)
agK=agJ+n6
aus=agJ-agK&n9
*_u32(a,uint32(Kg))=uint32(aus)
agL=agt-agu&agG+agK>>(uint(n7)%64)*19
agM=agL+hn
aut=agv-agw&n9+int64(uint64(agM)>>(uint(ho)%64))
*_u32(a,uint32(Ka))=uint32(aut)
auu=agL-agM&n8
*_u32(a,uint32(pJ))=uint32(auu)
Kj=b+48
Kk=b+72
Kl=b+60
Km= *_i32(a,uint32(Kl))
cK=1
ei=base.I64_extend_i32_s(Km<<(uint(cK)%32))
yv=base.I64_extend_i32_s(Km)
Kn=b+64
Ko= *_i32(a,uint32(Kn))
ej=base.I64_extend_i32_s(Ko)
Kp=b+56
Kq= *_i32(a,uint32(Kp))
jK=base.I64_extend_i32_s(Kq<<(uint(cK)%32))
Kr=b+68
ud= *_i32(a,uint32(Kr))
jL=base.I64_extend_i32_s(ud<<(uint(cK)%32))
Ks=b+52
Kt= *_i32(a,uint32(Ks))
bk=base.I64_extend_i32_s(Kt<<(uint(cK)%32))
ue= *_i32(a,uint32(Kk))
hp=base.I64_extend_i32_s(ue)
Ku= *_i32(a,uint32(Kj))
bl=base.I64_extend_i32_s(Ku<<(uint(cK)%32))
Kv=b+80
Kw= *_i32(a,uint32(Kv))
Kx=19
hq=base.I64_extend_i32_s(Kw*Kx)
q3=base.I64_extend_i32_s(Kw)
Ky=b+84
Kz= *_i32(a,uint32(Ky))
uf=38
bm=base.I64_extend_i32_s(Kz*uf)
KA=b+76
ug= *_i32(a,uint32(KA))
yw=base.I64_extend_i32_s(ug<<(uint(cK)%32))
q4=base.I64_extend_i32_s(ud)
oa=base.I64_extend_i32_s(Kq)
ob=base.I64_extend_i32_s(ug*uf)
yx=base.I64_extend_i32_s(ug)
agN=bk*ei+oa*oa+bl*ej+ob*yx+hq*base.I64_extend_i32_s(ue<<(uint(cK)%32))+bm*jL
hr=33554432
agO=agN+hr
hs=26
agP=bk*ej+jK*yv+q4*bl+hq*yw+bm*hp+agO>>(uint(hs)%64)
oc=16777216
agQ=agP+oc
od=25
agR=ei*yv+ej*jK+jL*bk+hp*bl+hq*q3+bm*yw+agQ>>(uint(od)%64)
agS=agR+hr
oe=4227858432
auv=agR-agS&oe
*_u32(a,uint32(Kk))=uint32(auv)
agT=base.I64_extend_i32_s(Kt)
yy=base.I64_extend_i32_s(ue*Kx)
yz=base.I64_extend_i32_s(Ko<<(uint(cK)%32))
agU=base.I64_extend_i32_s(Ku)
agV=base.I64_extend_i32_s(ud*uf)*q4+agU*agU+yy*yz+ei*ob+hq*jK+bk*bm
agW=agV+hr
agX=jL*yy+bl*agT+ej*ob+hq*ei+bm*oa+agW>>(uint(hs)%64)
agY=agX+oc
agZ=bl*oa+bk*agT+yy*hp+jL*ob+hq*yz+bm*ei+agY>>(uint(od)%64)
ag0=agZ+hr
auw=agZ-ag0&oe
*_u32(a,uint32(Kp))=uint32(auw)
ag1=jK*q4+ej*ei+bk*hp+bl*yx+bm*q3+agS>>(uint(hs)%64)
ag2=ag1+oc
of=4261412864
aux=ag1-ag2&of
*_u32(a,uint32(KA))=uint32(aux)
ag3=bl*yv+bk*oa+hp*ob+hq*jL+bm*ej+ag0>>(uint(hs)%64)
ag4=ag3+oc
auy=ag3-ag4&of
*_u32(a,uint32(Kl))=uint32(auy)
ag5=base.I64_extend_i32_s(Kz)
ag6=hp*jK+ej*ej+ei*jL+bk*yw+bl*q3+bm*ag5+ag2>>(uint(od)%64)
ag7=ag6+hr
auz=ag6-ag7&oe
*_u32(a,uint32(Kv))=uint32(auz)
ag8= -67108864
ag9=agN-agO&ag8+ag4>>(uint(od)%64)
aha=ag9+hr
auA=agP-agQ&of+int64(uint64(aha)>>(uint(hs)%64))
*_u32(a,uint32(Kr))=uint32(auA)
auB=ag9-aha&oe
*_u32(a,uint32(Kn))=uint32(auB)
ahb=ei*hp+q4*yz+jK*yx+bk*q3+bl*ag5+ag7>>(uint(hs)%64)
ahc=ahb+oc
auC=ahb-ahc&of
*_u32(a,uint32(Ky))=uint32(auC)
ahd=agV-agW&ag8+ahc>>(uint(od)%64)*19
ahe=ahd+hr
auD=agX-agY&of+int64(uint64(ahe)>>(uint(hs)%64))
*_u32(a,uint32(Ks))=uint32(auD)
auE=ahd-ahe&oe
*_u32(a,uint32(Kj))=uint32(auE)
KB=b+48
KC=b+72
KD=b+60
KE= *_i32(a,uint32(KD))
cL=1
ek=base.I64_extend_i32_s(KE<<(uint(cL)%32))
yA=base.I64_extend_i32_s(KE)
KF=b+64
KG= *_i32(a,uint32(KF))
el=base.I64_extend_i32_s(KG)
KH=b+56
KI= *_i32(a,uint32(KH))
jM=base.I64_extend_i32_s(KI<<(uint(cL)%32))
KJ=b+68
uh= *_i32(a,uint32(KJ))
jN=base.I64_extend_i32_s(uh<<(uint(cL)%32))
KK=b+52
KL= *_i32(a,uint32(KK))
bn=base.I64_extend_i32_s(KL<<(uint(cL)%32))
ui= *_i32(a,uint32(KC))
ht=base.I64_extend_i32_s(ui)
KM= *_i32(a,uint32(KB))
bo=base.I64_extend_i32_s(KM<<(uint(cL)%32))
KN=b+80
KO= *_i32(a,uint32(KN))
KP=19
hu=base.I64_extend_i32_s(KO*KP)
q5=base.I64_extend_i32_s(KO)
KQ=b+84
KR= *_i32(a,uint32(KQ))
uj=38
bp=base.I64_extend_i32_s(KR*uj)
KS=b+76
uk= *_i32(a,uint32(KS))
yB=base.I64_extend_i32_s(uk<<(uint(cL)%32))
q6=base.I64_extend_i32_s(uh)
og=base.I64_extend_i32_s(KI)
oh=base.I64_extend_i32_s(uk*uj)
yC=base.I64_extend_i32_s(uk)
ahf=bn*ek+og*og+bo*el+oh*yC+hu*base.I64_extend_i32_s(ui<<(uint(cL)%32))+bp*jN
hv=33554432
ahg=ahf+hv
hw=26
ahh=bn*el+jM*yA+q6*bo+hu*yB+bp*ht+ahg>>(uint(hw)%64)
oi=16777216
ahi=ahh+oi
oj=25
ahj=ek*yA+el*jM+jN*bn+ht*bo+hu*q5+bp*yB+ahi>>(uint(oj)%64)
ahk=ahj+hv
ok=4227858432
auF=ahj-ahk&ok
*_u32(a,uint32(KC))=uint32(auF)
ahl=base.I64_extend_i32_s(KL)
yD=base.I64_extend_i32_s(ui*KP)
yE=base.I64_extend_i32_s(KG<<(uint(cL)%32))
ahm=base.I64_extend_i32_s(KM)
ahn=base.I64_extend_i32_s(uh*uj)*q6+ahm*ahm+yD*yE+ek*oh+hu*jM+bn*bp
aho=ahn+hv
ahp=jN*yD+bo*ahl+el*oh+hu*ek+bp*og+aho>>(uint(hw)%64)
ahq=ahp+oi
ahr=bo*og+bn*ahl+yD*ht+jN*oh+hu*yE+bp*ek+ahq>>(uint(oj)%64)
ahs=ahr+hv
auG=ahr-ahs&ok
*_u32(a,uint32(KH))=uint32(auG)
aht=jM*q6+el*ek+bn*ht+bo*yC+bp*q5+ahk>>(uint(hw)%64)
ahu=aht+oi
ol=4261412864
auH=aht-ahu&ol
*_u32(a,uint32(KS))=uint32(auH)
ahv=bo*yA+bn*og+ht*oh+hu*jN+bp*el+ahs>>(uint(hw)%64)
ahw=ahv+oi
auI=ahv-ahw&ol
*_u32(a,uint32(KD))=uint32(auI)
ahx=base.I64_extend_i32_s(KR)
ahy=ht*jM+el*el+ek*jN+bn*yB+bo*q5+bp*ahx+ahu>>(uint(oj)%64)
ahz=ahy+hv
auJ=ahy-ahz&ok
*_u32(a,uint32(KN))=uint32(auJ)
ahA= -67108864
ahB=ahf-ahg&ahA+ahw>>(uint(oj)%64)
ahC=ahB+hv
auK=ahh-ahi&ol+int64(uint64(ahC)>>(uint(hw)%64))
*_u32(a,uint32(KJ))=uint32(auK)
auL=ahB-ahC&ok
*_u32(a,uint32(KF))=uint32(auL)
ahD=ek*ht+q6*yE+jM*yC+bn*q5+bo*ahx+ahz>>(uint(hw)%64)
ahE=ahD+oi
auM=ahD-ahE&ol
*_u32(a,uint32(KQ))=uint32(auM)
ahF=ahn-aho&ahA+ahE>>(uint(oj)%64)*19
ahG=ahF+hv
auN=ahp-ahq&ol+int64(uint64(ahG)>>(uint(hw)%64))
*_u32(a,uint32(KK))=uint32(auN)
auO=ahF-ahG&ok
*_u32(a,uint32(KB))=uint32(auO)
KT=b+48
KU=b+72
KV=b+60
KW= *_i32(a,uint32(KV))
cM=1
em=base.I64_extend_i32_s(KW<<(uint(cM)%32))
yF=base.I64_extend_i32_s(KW)
KX=b+64
KY= *_i32(a,uint32(KX))
en=base.I64_extend_i32_s(KY)
KZ=b+56
K0= *_i32(a,uint32(KZ))
jO=base.I64_extend_i32_s(K0<<(uint(cM)%32))
K1=b+68
ul= *_i32(a,uint32(K1))
jP=base.I64_extend_i32_s(ul<<(uint(cM)%32))
K2=b+52
K3= *_i32(a,uint32(K2))
bq=base.I64_extend_i32_s(K3<<(uint(cM)%32))
um= *_i32(a,uint32(KU))
hx=base.I64_extend_i32_s(um)
K4= *_i32(a,uint32(KT))
br=base.I64_extend_i32_s(K4<<(uint(cM)%32))
K5=b+80
K6= *_i32(a,uint32(K5))
K7=19
hy=base.I64_extend_i32_s(K6*K7)
q7=base.I64_extend_i32_s(K6)
K8=b+84
K9= *_i32(a,uint32(K8))
un=38
bs=base.I64_extend_i32_s(K9*un)
La=b+76
uo= *_i32(a,uint32(La))
yG=base.I64_extend_i32_s(uo<<(uint(cM)%32))
q8=base.I64_extend_i32_s(ul)
om=base.I64_extend_i32_s(K0)
on=base.I64_extend_i32_s(uo*un)
yH=base.I64_extend_i32_s(uo)
ahH=bq*em+om*om+br*en+on*yH+hy*base.I64_extend_i32_s(um<<(uint(cM)%32))+bs*jP
hz=33554432
ahI=ahH+hz
hA=26
ahJ=bq*en+jO*yF+q8*br+hy*yG+bs*hx+ahI>>(uint(hA)%64)
oo=16777216
ahK=ahJ+oo
op=25
ahL=em*yF+en*jO+jP*bq+hx*br+hy*q7+bs*yG+ahK>>(uint(op)%64)
ahM=ahL+hz
oq=4227858432
auP=ahL-ahM&oq
*_u32(a,uint32(KU))=uint32(auP)
ahN=base.I64_extend_i32_s(K3)
yI=base.I64_extend_i32_s(um*K7)
yJ=base.I64_extend_i32_s(KY<<(uint(cM)%32))
ahO=base.I64_extend_i32_s(K4)
ahP=base.I64_extend_i32_s(ul*un)*q8+ahO*ahO+yI*yJ+em*on+hy*jO+bq*bs
ahQ=ahP+hz
ahR=jP*yI+br*ahN+en*on+hy*em+bs*om+ahQ>>(uint(hA)%64)
ahS=ahR+oo
ahT=br*om+bq*ahN+yI*hx+jP*on+hy*yJ+bs*em+ahS>>(uint(op)%64)
ahU=ahT+hz
auQ=ahT-ahU&oq
*_u32(a,uint32(KZ))=uint32(auQ)
ahV=jO*q8+en*em+bq*hx+br*yH+bs*q7+ahM>>(uint(hA)%64)
ahW=ahV+oo
or=4261412864
auR=ahV-ahW&or
*_u32(a,uint32(La))=uint32(auR)
ahX=br*yF+bq*om+hx*on+hy*jP+bs*en+ahU>>(uint(hA)%64)
ahY=ahX+oo
auS=ahX-ahY&or
*_u32(a,uint32(KV))=uint32(auS)
ahZ=base.I64_extend_i32_s(K9)
ah0=hx*jO+en*en+em*jP+bq*yG+br*q7+bs*ahZ+ahW>>(uint(op)%64)
ah1=ah0+hz
auT=ah0-ah1&oq
*_u32(a,uint32(K5))=uint32(auT)
ah2= -67108864
ah3=ahH-ahI&ah2+ahY>>(uint(op)%64)
ah4=ah3+hz
auU=ahJ-ahK&or+int64(uint64(ah4)>>(uint(hA)%64))
*_u32(a,uint32(K1))=uint32(auU)
auV=ah3-ah4&oq
*_u32(a,uint32(KX))=uint32(auV)
ah5=em*hx+q8*yJ+jO*yH+bq*q7+br*ahZ+ah1>>(uint(hA)%64)
ah6=ah5+oo
auW=ah5-ah6&or
*_u32(a,uint32(K8))=uint32(auW)
ah7=ahP-ahQ&ah2+ah6>>(uint(op)%64)*19
ah8=ah7+hz
auX=ahR-ahS&or+int64(uint64(ah8)>>(uint(hA)%64))
*_u32(a,uint32(K2))=uint32(auX)
auY=ah7-ah8&oq
*_u32(a,uint32(KT))=uint32(auY)
Lb=b+48
Lc=b+72
Ld=b+60
Le= *_i32(a,uint32(Ld))
cN=1
eo=base.I64_extend_i32_s(Le<<(uint(cN)%32))
yK=base.I64_extend_i32_s(Le)
Lf=b+64
Lg= *_i32(a,uint32(Lf))
ep=base.I64_extend_i32_s(Lg)
Lh=b+56
Li= *_i32(a,uint32(Lh))
jQ=base.I64_extend_i32_s(Li<<(uint(cN)%32))
Lj=b+68
up= *_i32(a,uint32(Lj))
jR=base.I64_extend_i32_s(up<<(uint(cN)%32))
Lk=b+52
Ll= *_i32(a,uint32(Lk))
bt=base.I64_extend_i32_s(Ll<<(uint(cN)%32))
uq= *_i32(a,uint32(Lc))
hB=base.I64_extend_i32_s(uq)
Lm= *_i32(a,uint32(Lb))
bu=base.I64_extend_i32_s(Lm<<(uint(cN)%32))
Ln=b+80
Lo= *_i32(a,uint32(Ln))
Lp=19
hC=base.I64_extend_i32_s(Lo*Lp)
q9=base.I64_extend_i32_s(Lo)
Lq=b+84
Lr= *_i32(a,uint32(Lq))
ur=38
bv=base.I64_extend_i32_s(Lr*ur)
Ls=b+76
us= *_i32(a,uint32(Ls))
yL=base.I64_extend_i32_s(us<<(uint(cN)%32))
ra=base.I64_extend_i32_s(up)
os=base.I64_extend_i32_s(Li)
ot=base.I64_extend_i32_s(us*ur)
yM=base.I64_extend_i32_s(us)
ah9=bt*eo+os*os+bu*ep+ot*yM+hC*base.I64_extend_i32_s(uq<<(uint(cN)%32))+bv*jR
hD=33554432
aia=ah9+hD
hE=26
aib=bt*ep+jQ*yK+ra*bu+hC*yL+bv*hB+aia>>(uint(hE)%64)
ou=16777216
aic=aib+ou
ov=25
aid=eo*yK+ep*jQ+jR*bt+hB*bu+hC*q9+bv*yL+aic>>(uint(ov)%64)
aie=aid+hD
ow=4227858432
auZ=aid-aie&ow
*_u32(a,uint32(Lc))=uint32(auZ)
aif=base.I64_extend_i32_s(Ll)
yN=base.I64_extend_i32_s(uq*Lp)
yO=base.I64_extend_i32_s(Lg<<(uint(cN)%32))
aig=base.I64_extend_i32_s(Lm)
aih=base.I64_extend_i32_s(up*ur)*ra+aig*aig+yN*yO+eo*ot+hC*jQ+bt*bv
aii=aih+hD
aij=jR*yN+bu*aif+ep*ot+hC*eo+bv*os+aii>>(uint(hE)%64)
aik=aij+ou
ail=bu*os+bt*aif+yN*hB+jR*ot+hC*yO+bv*eo+aik>>(uint(ov)%64)
aim=ail+hD
au0=ail-aim&ow
*_u32(a,uint32(Lh))=uint32(au0)
ain=jQ*ra+ep*eo+bt*hB+bu*yM+bv*q9+aie>>(uint(hE)%64)
aio=ain+ou
ox=4261412864
au1=ain-aio&ox
*_u32(a,uint32(Ls))=uint32(au1)
aip=bu*yK+bt*os+hB*ot+hC*jR+bv*ep+aim>>(uint(hE)%64)
aiq=aip+ou
au2=aip-aiq&ox
*_u32(a,uint32(Ld))=uint32(au2)
air=base.I64_extend_i32_s(Lr)
ais=hB*jQ+ep*ep+eo*jR+bt*yL+bu*q9+bv*air+aio>>(uint(ov)%64)
ait=ais+hD
au3=ais-ait&ow
*_u32(a,uint32(Ln))=uint32(au3)
aiu= -67108864
aiv=ah9-aia&aiu+aiq>>(uint(ov)%64)
aiw=aiv+hD
au4=aib-aic&ox+int64(uint64(aiw)>>(uint(hE)%64))
*_u32(a,uint32(Lj))=uint32(au4)
au5=aiv-aiw&ow
*_u32(a,uint32(Lf))=uint32(au5)
aix=eo*hB+ra*yO+jQ*yM+bt*q9+bu*air+ait>>(uint(hE)%64)
aiy=aix+ou
au6=aix-aiy&ox
*_u32(a,uint32(Lq))=uint32(au6)
aiz=aih-aii&aiu+aiy>>(uint(ov)%64)*19
aiA=aiz+hD
au7=aij-aik&ox+int64(uint64(aiA)>>(uint(hE)%64))
*_u32(a,uint32(Lk))=uint32(au7)
au8=aiz-aiA&ow
*_u32(a,uint32(Lb))=uint32(au8)
Lt=b+48
Lu=b+72
Lv=b+60
Lw= *_i32(a,uint32(Lv))
cO=1
eq=base.I64_extend_i32_s(Lw<<(uint(cO)%32))
yP=base.I64_extend_i32_s(Lw)
Lx=b+64
Ly= *_i32(a,uint32(Lx))
er=base.I64_extend_i32_s(Ly)
Lz=b+56
LA= *_i32(a,uint32(Lz))
jS=base.I64_extend_i32_s(LA<<(uint(cO)%32))
LB=b+68
ut= *_i32(a,uint32(LB))
jT=base.I64_extend_i32_s(ut<<(uint(cO)%32))
LC=b+52
LD= *_i32(a,uint32(LC))
bw=base.I64_extend_i32_s(LD<<(uint(cO)%32))
uu= *_i32(a,uint32(Lu))
hF=base.I64_extend_i32_s(uu)
LE= *_i32(a,uint32(Lt))
bx=base.I64_extend_i32_s(LE<<(uint(cO)%32))
LF=b+80
LG= *_i32(a,uint32(LF))
LH=19
hG=base.I64_extend_i32_s(LG*LH)
rb=base.I64_extend_i32_s(LG)
LI=b+84
LJ= *_i32(a,uint32(LI))
uv=38
by=base.I64_extend_i32_s(LJ*uv)
LK=b+76
uw= *_i32(a,uint32(LK))
yQ=base.I64_extend_i32_s(uw<<(uint(cO)%32))
rc=base.I64_extend_i32_s(ut)
oy=base.I64_extend_i32_s(LA)
oz=base.I64_extend_i32_s(uw*uv)
yR=base.I64_extend_i32_s(uw)
aiB=bw*eq+oy*oy+bx*er+oz*yR+hG*base.I64_extend_i32_s(uu<<(uint(cO)%32))+by*jT
hH=33554432
aiC=aiB+hH
hI=26
aiD=bw*er+jS*yP+rc*bx+hG*yQ+by*hF+aiC>>(uint(hI)%64)
oA=16777216
aiE=aiD+oA
oB=25
aiF=eq*yP+er*jS+jT*bw+hF*bx+hG*rb+by*yQ+aiE>>(uint(oB)%64)
aiG=aiF+hH
oC=4227858432
au9=aiF-aiG&oC
*_u32(a,uint32(Lu))=uint32(au9)
aiH=base.I64_extend_i32_s(LD)
yS=base.I64_extend_i32_s(uu*LH)
yT=base.I64_extend_i32_s(Ly<<(uint(cO)%32))
aiI=base.I64_extend_i32_s(LE)
aiJ=base.I64_extend_i32_s(ut*uv)*rc+aiI*aiI+yS*yT+eq*oz+hG*jS+bw*by
aiK=aiJ+hH
aiL=jT*yS+bx*aiH+er*oz+hG*eq+by*oy+aiK>>(uint(hI)%64)
aiM=aiL+oA
aiN=bx*oy+bw*aiH+yS*hF+jT*oz+hG*yT+by*eq+aiM>>(uint(oB)%64)
aiO=aiN+hH
ava=aiN-aiO&oC
*_u32(a,uint32(Lz))=uint32(ava)
aiP=jS*rc+er*eq+bw*hF+bx*yR+by*rb+aiG>>(uint(hI)%64)
aiQ=aiP+oA
oD=4261412864
avb=aiP-aiQ&oD
*_u32(a,uint32(LK))=uint32(avb)
aiR=bx*yP+bw*oy+hF*oz+hG*jT+by*er+aiO>>(uint(hI)%64)
aiS=aiR+oA
avc=aiR-aiS&oD
*_u32(a,uint32(Lv))=uint32(avc)
aiT=base.I64_extend_i32_s(LJ)
aiU=hF*jS+er*er+eq*jT+bw*yQ+bx*rb+by*aiT+aiQ>>(uint(oB)%64)
aiV=aiU+hH
avd=aiU-aiV&oC
*_u32(a,uint32(LF))=uint32(avd)
aiW= -67108864
aiX=aiB-aiC&aiW+aiS>>(uint(oB)%64)
aiY=aiX+hH
ave=aiD-aiE&oD+int64(uint64(aiY)>>(uint(hI)%64))
*_u32(a,uint32(LB))=uint32(ave)
avf=aiX-aiY&oC
*_u32(a,uint32(Lx))=uint32(avf)
aiZ=eq*hF+rc*yT+jS*yR+bw*rb+bx*aiT+aiV>>(uint(hI)%64)
ai0=aiZ+oA
avg=aiZ-ai0&oD
*_u32(a,uint32(LI))=uint32(avg)
ai1=aiJ-aiK&aiW+ai0>>(uint(oB)%64)*19
ai2=ai1+hH
avh=aiL-aiM&oD+int64(uint64(ai2)>>(uint(hI)%64))
*_u32(a,uint32(LC))=uint32(avh)
avi=ai1-ai2&oC
*_u32(a,uint32(Lt))=uint32(avi)
LL=b+48
LM=b+72
LN=b+60
LO= *_i32(a,uint32(LN))
cP=1
es=base.I64_extend_i32_s(LO<<(uint(cP)%32))
yU=base.I64_extend_i32_s(LO)
LP=b+64
LQ= *_i32(a,uint32(LP))
et=base.I64_extend_i32_s(LQ)
LR=b+56
LS= *_i32(a,uint32(LR))
jU=base.I64_extend_i32_s(LS<<(uint(cP)%32))
LT=b+68
ux= *_i32(a,uint32(LT))
jV=base.I64_extend_i32_s(ux<<(uint(cP)%32))
LU=b+52
LV= *_i32(a,uint32(LU))
bz=base.I64_extend_i32_s(LV<<(uint(cP)%32))
uy= *_i32(a,uint32(LM))
hJ=base.I64_extend_i32_s(uy)
LW= *_i32(a,uint32(LL))
bA=base.I64_extend_i32_s(LW<<(uint(cP)%32))
LX=b+80
LY= *_i32(a,uint32(LX))
LZ=19
hK=base.I64_extend_i32_s(LY*LZ)
rd=base.I64_extend_i32_s(LY)
L0=b+84
L1= *_i32(a,uint32(L0))
uz=38
bB=base.I64_extend_i32_s(L1*uz)
L2=b+76
uA= *_i32(a,uint32(L2))
yV=base.I64_extend_i32_s(uA<<(uint(cP)%32))
re=base.I64_extend_i32_s(ux)
oE=base.I64_extend_i32_s(LS)
oF=base.I64_extend_i32_s(uA*uz)
yW=base.I64_extend_i32_s(uA)
ai3=bz*es+oE*oE+bA*et+oF*yW+hK*base.I64_extend_i32_s(uy<<(uint(cP)%32))+bB*jV
hL=33554432
ai4=ai3+hL
hM=26
ai5=bz*et+jU*yU+re*bA+hK*yV+bB*hJ+ai4>>(uint(hM)%64)
oG=16777216
ai6=ai5+oG
oH=25
ai7=es*yU+et*jU+jV*bz+hJ*bA+hK*rd+bB*yV+ai6>>(uint(oH)%64)
ai8=ai7+hL
oI=4227858432
avj=ai7-ai8&oI
*_u32(a,uint32(LM))=uint32(avj)
ai9=base.I64_extend_i32_s(LV)
yX=base.I64_extend_i32_s(uy*LZ)
yY=base.I64_extend_i32_s(LQ<<(uint(cP)%32))
aja=base.I64_extend_i32_s(LW)
ajb=base.I64_extend_i32_s(ux*uz)*re+aja*aja+yX*yY+es*oF+hK*jU+bz*bB
ajc=ajb+hL
ajd=jV*yX+bA*ai9+et*oF+hK*es+bB*oE+ajc>>(uint(hM)%64)
aje=ajd+oG
ajf=bA*oE+bz*ai9+yX*hJ+jV*oF+hK*yY+bB*es+aje>>(uint(oH)%64)
ajg=ajf+hL
avk=ajf-ajg&oI
*_u32(a,uint32(LR))=uint32(avk)
ajh=jU*re+et*es+bz*hJ+bA*yW+bB*rd+ai8>>(uint(hM)%64)
aji=ajh+oG
oJ=4261412864
avl=ajh-aji&oJ
*_u32(a,uint32(L2))=uint32(avl)
ajj=bA*yU+bz*oE+hJ*oF+hK*jV+bB*et+ajg>>(uint(hM)%64)
ajk=ajj+oG
avm=ajj-ajk&oJ
*_u32(a,uint32(LN))=uint32(avm)
ajl=base.I64_extend_i32_s(L1)
ajm=hJ*jU+et*et+es*jV+bz*yV+bA*rd+bB*ajl+aji>>(uint(oH)%64)
ajn=ajm+hL
avn=ajm-ajn&oI
*_u32(a,uint32(LX))=uint32(avn)
ajo= -67108864
ajp=ai3-ai4&ajo+ajk>>(uint(oH)%64)
ajq=ajp+hL
avo=ai5-ai6&oJ+int64(uint64(ajq)>>(uint(hM)%64))
*_u32(a,uint32(LT))=uint32(avo)
avp=ajp-ajq&oI
*_u32(a,uint32(LP))=uint32(avp)
ajr=es*hJ+re*yY+jU*yW+bz*rd+bA*ajl+ajn>>(uint(hM)%64)
ajs=ajr+oG
avq=ajr-ajs&oJ
*_u32(a,uint32(L0))=uint32(avq)
ajt=ajb-ajc&ajo+ajs>>(uint(oH)%64)*19
aju=ajt+hL
avr=ajd-aje&oJ+int64(uint64(aju)>>(uint(hM)%64))
*_u32(a,uint32(LU))=uint32(avr)
avs=ajt-aju&oI
*_u32(a,uint32(LL))=uint32(avs)
L3=b+48
L4=b+72
L5=b+60
L6= *_i32(a,uint32(L5))
cQ=1
eu=base.I64_extend_i32_s(L6<<(uint(cQ)%32))
yZ=base.I64_extend_i32_s(L6)
L7=b+64
L8= *_i32(a,uint32(L7))
ev=base.I64_extend_i32_s(L8)
L9=b+56
Ma= *_i32(a,uint32(L9))
jW=base.I64_extend_i32_s(Ma<<(uint(cQ)%32))
Mb=b+68
uB= *_i32(a,uint32(Mb))
jX=base.I64_extend_i32_s(uB<<(uint(cQ)%32))
Mc=b+52
Md= *_i32(a,uint32(Mc))
bC=base.I64_extend_i32_s(Md<<(uint(cQ)%32))
uC= *_i32(a,uint32(L4))
hN=base.I64_extend_i32_s(uC)
Me= *_i32(a,uint32(L3))
bD=base.I64_extend_i32_s(Me<<(uint(cQ)%32))
Mf=b+80
Mg= *_i32(a,uint32(Mf))
Mh=19
hO=base.I64_extend_i32_s(Mg*Mh)
rf=base.I64_extend_i32_s(Mg)
Mi=b+84
Mj= *_i32(a,uint32(Mi))
uD=38
bE=base.I64_extend_i32_s(Mj*uD)
Mk=b+76
uE= *_i32(a,uint32(Mk))
y0=base.I64_extend_i32_s(uE<<(uint(cQ)%32))
rg=base.I64_extend_i32_s(uB)
oK=base.I64_extend_i32_s(Ma)
oL=base.I64_extend_i32_s(uE*uD)
y1=base.I64_extend_i32_s(uE)
ajv=bC*eu+oK*oK+bD*ev+oL*y1+hO*base.I64_extend_i32_s(uC<<(uint(cQ)%32))+bE*jX
hP=33554432
ajw=ajv+hP
hQ=26
ajx=bC*ev+jW*yZ+rg*bD+hO*y0+bE*hN+ajw>>(uint(hQ)%64)
oM=16777216
ajy=ajx+oM
oN=25
ajz=eu*yZ+ev*jW+jX*bC+hN*bD+hO*rf+bE*y0+ajy>>(uint(oN)%64)
ajA=ajz+hP
oO=4227858432
avt=ajz-ajA&oO
*_u32(a,uint32(L4))=uint32(avt)
ajB=base.I64_extend_i32_s(Md)
y2=base.I64_extend_i32_s(uC*Mh)
y3=base.I64_extend_i32_s(L8<<(uint(cQ)%32))
ajC=base.I64_extend_i32_s(Me)
ajD=base.I64_extend_i32_s(uB*uD)*rg+ajC*ajC+y2*y3+eu*oL+hO*jW+bC*bE
ajE=ajD+hP
ajF=jX*y2+bD*ajB+ev*oL+hO*eu+bE*oK+ajE>>(uint(hQ)%64)
ajG=ajF+oM
ajH=bD*oK+bC*ajB+y2*hN+jX*oL+hO*y3+bE*eu+ajG>>(uint(oN)%64)
ajI=ajH+hP
avu=ajH-ajI&oO
*_u32(a,uint32(L9))=uint32(avu)
ajJ=jW*rg+ev*eu+bC*hN+bD*y1+bE*rf+ajA>>(uint(hQ)%64)
ajK=ajJ+oM
oP=4261412864
avv=ajJ-ajK&oP
*_u32(a,uint32(Mk))=uint32(avv)
ajL=bD*yZ+bC*oK+hN*oL+hO*jX+bE*ev+ajI>>(uint(hQ)%64)
ajM=ajL+oM
avw=ajL-ajM&oP
*_u32(a,uint32(L5))=uint32(avw)
ajN=base.I64_extend_i32_s(Mj)
ajO=hN*jW+ev*ev+eu*jX+bC*y0+bD*rf+bE*ajN+ajK>>(uint(oN)%64)
ajP=ajO+hP
avx=ajO-ajP&oO
*_u32(a,uint32(Mf))=uint32(avx)
ajQ= -67108864
ajR=ajv-ajw&ajQ+ajM>>(uint(oN)%64)
ajS=ajR+hP
avy=ajx-ajy&oP+int64(uint64(ajS)>>(uint(hQ)%64))
*_u32(a,uint32(Mb))=uint32(avy)
avz=ajR-ajS&oO
*_u32(a,uint32(L7))=uint32(avz)
ajT=eu*hN+rg*y3+jW*y1+bC*rf+bD*ajN+ajP>>(uint(hQ)%64)
ajU=ajT+oM
avA=ajT-ajU&oP
*_u32(a,uint32(Mi))=uint32(avA)
ajV=ajD-ajE&ajQ+ajU>>(uint(oN)%64)*19
ajW=ajV+hP
avB=ajF-ajG&oP+int64(uint64(ajW)>>(uint(hQ)%64))
*_u32(a,uint32(Mc))=uint32(avB)
avC=ajV-ajW&oO
*_u32(a,uint32(L3))=uint32(avC)
Ml=b+48
Mm=b+72
Mn=b+60
Mo= *_i32(a,uint32(Mn))
cR=1
ew=base.I64_extend_i32_s(Mo<<(uint(cR)%32))
y4=base.I64_extend_i32_s(Mo)
Mp=b+64
Mq= *_i32(a,uint32(Mp))
ex=base.I64_extend_i32_s(Mq)
Mr=b+56
Ms= *_i32(a,uint32(Mr))
jY=base.I64_extend_i32_s(Ms<<(uint(cR)%32))
Mt=b+68
uF= *_i32(a,uint32(Mt))
jZ=base.I64_extend_i32_s(uF<<(uint(cR)%32))
Mu=b+52
Mv= *_i32(a,uint32(Mu))
bF=base.I64_extend_i32_s(Mv<<(uint(cR)%32))
uG= *_i32(a,uint32(Mm))
hR=base.I64_extend_i32_s(uG)
Mw= *_i32(a,uint32(Ml))
bG=base.I64_extend_i32_s(Mw<<(uint(cR)%32))
Mx=b+80
My= *_i32(a,uint32(Mx))
Mz=19
hS=base.I64_extend_i32_s(My*Mz)
rh=base.I64_extend_i32_s(My)
MA=b+84
MB= *_i32(a,uint32(MA))
uH=38
bH=base.I64_extend_i32_s(MB*uH)
MC=b+76
uI= *_i32(a,uint32(MC))
y5=base.I64_extend_i32_s(uI<<(uint(cR)%32))
ri=base.I64_extend_i32_s(uF)
oQ=base.I64_extend_i32_s(Ms)
oR=base.I64_extend_i32_s(uI*uH)
y6=base.I64_extend_i32_s(uI)
ajX=bF*ew+oQ*oQ+bG*ex+oR*y6+hS*base.I64_extend_i32_s(uG<<(uint(cR)%32))+bH*jZ
hT=33554432
ajY=ajX+hT
hU=26
ajZ=bF*ex+jY*y4+ri*bG+hS*y5+bH*hR+ajY>>(uint(hU)%64)
oS=16777216
aj0=ajZ+oS
oT=25
aj1=ew*y4+ex*jY+jZ*bF+hR*bG+hS*rh+bH*y5+aj0>>(uint(oT)%64)
aj2=aj1+hT
oU=4227858432
avD=aj1-aj2&oU
*_u32(a,uint32(Mm))=uint32(avD)
aj3=base.I64_extend_i32_s(Mv)
y7=base.I64_extend_i32_s(uG*Mz)
y8=base.I64_extend_i32_s(Mq<<(uint(cR)%32))
aj4=base.I64_extend_i32_s(Mw)
aj5=base.I64_extend_i32_s(uF*uH)*ri+aj4*aj4+y7*y8+ew*oR+hS*jY+bF*bH
aj6=aj5+hT
aj7=jZ*y7+bG*aj3+ex*oR+hS*ew+bH*oQ+aj6>>(uint(hU)%64)
aj8=aj7+oS
aj9=bG*oQ+bF*aj3+y7*hR+jZ*oR+hS*y8+bH*ew+aj8>>(uint(oT)%64)
aka=aj9+hT
avE=aj9-aka&oU
*_u32(a,uint32(Mr))=uint32(avE)
akb=jY*ri+ex*ew+bF*hR+bG*y6+bH*rh+aj2>>(uint(hU)%64)
akc=akb+oS
oV=4261412864
avF=akb-akc&oV
*_u32(a,uint32(MC))=uint32(avF)
akd=bG*y4+bF*oQ+hR*oR+hS*jZ+bH*ex+aka>>(uint(hU)%64)
ake=akd+oS
avG=akd-ake&oV
*_u32(a,uint32(Mn))=uint32(avG)
akf=base.I64_extend_i32_s(MB)
akg=hR*jY+ex*ex+ew*jZ+bF*y5+bG*rh+bH*akf+akc>>(uint(oT)%64)
akh=akg+hT
avH=akg-akh&oU
*_u32(a,uint32(Mx))=uint32(avH)
aki= -67108864
akj=ajX-ajY&aki+ake>>(uint(oT)%64)
akk=akj+hT
avI=ajZ-aj0&oV+int64(uint64(akk)>>(uint(hU)%64))
*_u32(a,uint32(Mt))=uint32(avI)
avJ=akj-akk&oU
*_u32(a,uint32(Mp))=uint32(avJ)
akl=ew*hR+ri*y8+jY*y6+bF*rh+bG*akf+akh>>(uint(hU)%64)
akm=akl+oS
avK=akl-akm&oV
*_u32(a,uint32(MA))=uint32(avK)
akn=aj5-aj6&aki+akm>>(uint(oT)%64)*19
ako=akn+hT
avL=aj7-aj8&oV+int64(uint64(ako)>>(uint(hU)%64))
*_u32(a,uint32(Mu))=uint32(avL)
avM=akn-ako&oU
*_u32(a,uint32(Ml))=uint32(avM)
MD=b+48
ME=b+72
MF=b+60
MG= *_i32(a,uint32(MF))
cS=1
ey=base.I64_extend_i32_s(MG<<(uint(cS)%32))
y9=base.I64_extend_i32_s(MG)
MH=b+64
MI= *_i32(a,uint32(MH))
ez=base.I64_extend_i32_s(MI)
MJ=b+56
MK= *_i32(a,uint32(MJ))
j0=base.I64_extend_i32_s(MK<<(uint(cS)%32))
ML=b+68
uJ= *_i32(a,uint32(ML))
j1=base.I64_extend_i32_s(uJ<<(uint(cS)%32))
MM=b+52
MN= *_i32(a,uint32(MM))
bI=base.I64_extend_i32_s(MN<<(uint(cS)%32))
uK= *_i32(a,uint32(ME))
hV=base.I64_extend_i32_s(uK)
MO= *_i32(a,uint32(MD))
bJ=base.I64_extend_i32_s(MO<<(uint(cS)%32))
MP=b+80
MQ= *_i32(a,uint32(MP))
MR=19
hW=base.I64_extend_i32_s(MQ*MR)
rj=base.I64_extend_i32_s(MQ)
MS=b+84
MT= *_i32(a,uint32(MS))
uL=38
bK=base.I64_extend_i32_s(MT*uL)
MU=b+76
uM= *_i32(a,uint32(MU))
za=base.I64_extend_i32_s(uM<<(uint(cS)%32))
rk=base.I64_extend_i32_s(uJ)
oW=base.I64_extend_i32_s(MK)
oX=base.I64_extend_i32_s(uM*uL)
zb=base.I64_extend_i32_s(uM)
akp=bI*ey+oW*oW+bJ*ez+oX*zb+hW*base.I64_extend_i32_s(uK<<(uint(cS)%32))+bK*j1
hX=33554432
akq=akp+hX
hY=26
akr=bI*ez+j0*y9+rk*bJ+hW*za+bK*hV+akq>>(uint(hY)%64)
oY=16777216
aks=akr+oY
oZ=25
akt=ey*y9+ez*j0+j1*bI+hV*bJ+hW*rj+bK*za+aks>>(uint(oZ)%64)
aku=akt+hX
o0=4227858432
avN=akt-aku&o0
*_u32(a,uint32(ME))=uint32(avN)
akv=base.I64_extend_i32_s(MN)
zc=base.I64_extend_i32_s(uK*MR)
zd=base.I64_extend_i32_s(MI<<(uint(cS)%32))
akw=base.I64_extend_i32_s(MO)
akx=base.I64_extend_i32_s(uJ*uL)*rk+akw*akw+zc*zd+ey*oX+hW*j0+bI*bK
aky=akx+hX
akz=j1*zc+bJ*akv+ez*oX+hW*ey+bK*oW+aky>>(uint(hY)%64)
akA=akz+oY
akB=bJ*oW+bI*akv+zc*hV+j1*oX+hW*zd+bK*ey+akA>>(uint(oZ)%64)
akC=akB+hX
avO=akB-akC&o0
*_u32(a,uint32(MJ))=uint32(avO)
akD=j0*rk+ez*ey+bI*hV+bJ*zb+bK*rj+aku>>(uint(hY)%64)
akE=akD+oY
o1=4261412864
avP=akD-akE&o1
*_u32(a,uint32(MU))=uint32(avP)
akF=bJ*y9+bI*oW+hV*oX+hW*j1+bK*ez+akC>>(uint(hY)%64)
akG=akF+oY
avQ=akF-akG&o1
*_u32(a,uint32(MF))=uint32(avQ)
akH=base.I64_extend_i32_s(MT)
akI=hV*j0+ez*ez+ey*j1+bI*za+bJ*rj+bK*akH+akE>>(uint(oZ)%64)
akJ=akI+hX
avR=akI-akJ&o0
*_u32(a,uint32(MP))=uint32(avR)
akK= -67108864
akL=akp-akq&akK+akG>>(uint(oZ)%64)
akM=akL+hX
avS=akr-aks&o1+int64(uint64(akM)>>(uint(hY)%64))
*_u32(a,uint32(ML))=uint32(avS)
avT=akL-akM&o0
*_u32(a,uint32(MH))=uint32(avT)
akN=ey*hV+rk*zd+j0*zb+bI*rj+bJ*akH+akJ>>(uint(hY)%64)
akO=akN+oY
avU=akN-akO&o1
*_u32(a,uint32(MS))=uint32(avU)
akP=akx-aky&akK+akO>>(uint(oZ)%64)*19
akQ=akP+hX
avV=akz-akA&o1+int64(uint64(akQ)>>(uint(hY)%64))
*_u32(a,uint32(MM))=uint32(avV)
avW=akP-akQ&o0
*_u32(a,uint32(MD))=uint32(avW)
uN=b+96
MV=b+48
Fn36970(m,uN,MV,uN)
a=m.M
MW= *_i32(a,uint32(b+108))
cT=1
eA=base.I64_extend_i32_s(MW<<(uint(cT)%32))
ze=base.I64_extend_i32_s(MW)
MX= *_i32(a,uint32(b+112))
eB=base.I64_extend_i32_s(MX)
MY= *_i32(a,uint32(b+104))
j2=base.I64_extend_i32_s(MY<<(uint(cT)%32))
uO= *_i32(a,uint32(b+116))
j3=base.I64_extend_i32_s(uO<<(uint(cT)%32))
MZ= *_i32(a,uint32(b+100))
bL=base.I64_extend_i32_s(MZ<<(uint(cT)%32))
uP= *_i32(a,uint32(b+120))
hZ=base.I64_extend_i32_s(uP)
M0= *_i32(a,uint32(uN))
bM=base.I64_extend_i32_s(M0<<(uint(cT)%32))
M1= *_i32(a,uint32(b+128))
M2=19
h0=base.I64_extend_i32_s(M1*M2)
rl=base.I64_extend_i32_s(M1)
M3= *_i32(a,uint32(b+132))
uQ=38
bN=base.I64_extend_i32_s(M3*uQ)
uR= *_i32(a,uint32(b+124))
zf=base.I64_extend_i32_s(uR<<(uint(cT)%32))
rm=base.I64_extend_i32_s(uO)
o2=base.I64_extend_i32_s(MY)
o3=base.I64_extend_i32_s(uR*uQ)
zg=base.I64_extend_i32_s(uR)
akR=bL*eA+o2*o2+bM*eB+o3*zg+h0*base.I64_extend_i32_s(uP<<(uint(cT)%32))+bN*j3
h1=33554432
akS=akR+h1
h2=26
akT=bL*eB+j2*ze+rm*bM+h0*zf+bN*hZ+akS>>(uint(h2)%64)
o4=16777216
akU=akT+o4
o5=25
akV=eA*ze+eB*j2+j3*bL+hZ*bM+h0*rl+bN*zf+akU>>(uint(o5)%64)
akW=akV+h1
o6=4227858432
avX=akV-akW&o6
*_u32(a,uint32(b+72))=uint32(avX)
akX=base.I64_extend_i32_s(MZ)
zh=base.I64_extend_i32_s(uP*M2)
zi=base.I64_extend_i32_s(MX<<(uint(cT)%32))
akY=base.I64_extend_i32_s(M0)
akZ=base.I64_extend_i32_s(uO*uQ)*rm+akY*akY+zh*zi+eA*o3+h0*j2+bL*bN
ak0=akZ+h1
ak1=j3*zh+bM*akX+eB*o3+h0*eA+bN*o2+ak0>>(uint(h2)%64)
ak2=ak1+o4
ak3=bM*o2+bL*akX+zh*hZ+j3*o3+h0*zi+bN*eA+ak2>>(uint(o5)%64)
ak4=ak3+h1
avY=ak3-ak4&o6
*_u32(a,uint32(b+56))=uint32(avY)
ak5=j2*rm+eB*eA+bL*hZ+bM*zg+bN*rl+akW>>(uint(h2)%64)
ak6=ak5+o4
o7=4261412864
avZ=ak5-ak6&o7
*_u32(a,uint32(b+76))=uint32(avZ)
ak7=bM*ze+bL*o2+hZ*o3+h0*j3+bN*eB+ak4>>(uint(h2)%64)
ak8=ak7+o4
av0=ak7-ak8&o7
*_u32(a,uint32(b+60))=uint32(av0)
ak9=base.I64_extend_i32_s(M3)
ala=hZ*j2+eB*eB+eA*j3+bL*zf+bM*rl+bN*ak9+ak6>>(uint(o5)%64)
alb=ala+h1
av1=ala-alb&o6
*_u32(a,uint32(b+80))=uint32(av1)
alc= -67108864
ald=akR-akS&alc+ak8>>(uint(o5)%64)
ale=ald+h1
av2=akT-akU&o7+int64(uint64(ale)>>(uint(h2)%64))
*_u32(a,uint32(b+68))=uint32(av2)
av3=ald-ale&o6
*_u32(a,uint32(b+64))=uint32(av3)
alf=eA*hZ+rm*zi+j2*zg+bL*rl+bM*ak9+alb>>(uint(h2)%64)
alg=alf+o4
av4=alf-alg&o7
*_u32(a,uint32(b+84))=uint32(av4)
alh=akZ-ak0&alc+alg>>(uint(o5)%64)*19
ali=alh+h1
av5=ak1-ak2&o7+int64(uint64(ali)>>(uint(h2)%64))
*_u32(a,uint32(b+52))=uint32(av5)
av6=alh-ali&o6
*_u32(a,uint32(MV))=uint32(av6)
M4=49
for{M5=b+48
M6=b+72
M7=b+60
M8= *_i32(a,uint32(M7))
cU=1
eC=base.I64_extend_i32_s(M8<<(uint(cU)%32))
zj=base.I64_extend_i32_s(M8)
M9=b+64
Na= *_i32(a,uint32(M9))
eD=base.I64_extend_i32_s(Na)
Nb=b+56
Nc= *_i32(a,uint32(Nb))
j4=base.I64_extend_i32_s(Nc<<(uint(cU)%32))
Nd=b+68
uS= *_i32(a,uint32(Nd))
j5=base.I64_extend_i32_s(uS<<(uint(cU)%32))
Ne=b+52
Nf= *_i32(a,uint32(Ne))
bO=base.I64_extend_i32_s(Nf<<(uint(cU)%32))
uT= *_i32(a,uint32(M6))
h3=base.I64_extend_i32_s(uT)
Ng= *_i32(a,uint32(M5))
bP=base.I64_extend_i32_s(Ng<<(uint(cU)%32))
Nh=b+80
Ni= *_i32(a,uint32(Nh))
Nj=19
h4=base.I64_extend_i32_s(Ni*Nj)
rn=base.I64_extend_i32_s(Ni)
Nk=b+84
Nl= *_i32(a,uint32(Nk))
uU=38
bQ=base.I64_extend_i32_s(Nl*uU)
Nm=b+76
uV= *_i32(a,uint32(Nm))
zk=base.I64_extend_i32_s(uV<<(uint(cU)%32))
ro=base.I64_extend_i32_s(uS)
o8=base.I64_extend_i32_s(Nc)
o9=base.I64_extend_i32_s(uV*uU)
zl=base.I64_extend_i32_s(uV)
alj=bO*eC+o8*o8+bP*eD+o9*zl+h4*base.I64_extend_i32_s(uT<<(uint(cU)%32))+bQ*j5
h5=33554432
alk=alj+h5
h6=26
all=bO*eD+j4*zj+ro*bP+h4*zk+bQ*h3+alk>>(uint(h6)%64)
pa=16777216
alm=all+pa
pb=25
aln=eC*zj+eD*j4+j5*bO+h3*bP+h4*rn+bQ*zk+alm>>(uint(pb)%64)
alo=aln+h5
pc=4227858432
av7=aln-alo&pc
*_u32(a,uint32(M6))=uint32(av7)
alp=base.I64_extend_i32_s(Nf)
zm=base.I64_extend_i32_s(uT*Nj)
zn=base.I64_extend_i32_s(Na<<(uint(cU)%32))
alq=base.I64_extend_i32_s(Ng)
alr=base.I64_extend_i32_s(uS*uU)*ro+alq*alq+zm*zn+eC*o9+h4*j4+bO*bQ
als=alr+h5
alt=j5*zm+bP*alp+eD*o9+h4*eC+bQ*o8+als>>(uint(h6)%64)
alu=alt+pa
alv=bP*o8+bO*alp+zm*h3+j5*o9+h4*zn+bQ*eC+alu>>(uint(pb)%64)
alw=alv+h5
av8=alv-alw&pc
*_u32(a,uint32(Nb))=uint32(av8)
alx=j4*ro+eD*eC+bO*h3+bP*zl+bQ*rn+alo>>(uint(h6)%64)
aly=alx+pa
pd=4261412864
av9=alx-aly&pd
*_u32(a,uint32(Nm))=uint32(av9)
alz=bP*zj+bO*o8+h3*o9+h4*j5+bQ*eD+alw>>(uint(h6)%64)
alA=alz+pa
awa=alz-alA&pd
*_u32(a,uint32(M7))=uint32(awa)
alB=base.I64_extend_i32_s(Nl)
alC=h3*j4+eD*eD+eC*j5+bO*zk+bP*rn+bQ*alB+aly>>(uint(pb)%64)
alD=alC+h5
awb=alC-alD&pc
*_u32(a,uint32(Nh))=uint32(awb)
alE= -67108864
alF=alj-alk&alE+alA>>(uint(pb)%64)
alG=alF+h5
awc=all-alm&pd+int64(uint64(alG)>>(uint(h6)%64))
*_u32(a,uint32(Nd))=uint32(awc)
awd=alF-alG&pc
*_u32(a,uint32(M9))=uint32(awd)
alH=eC*h3+ro*zn+j4*zl+bO*rn+bP*alB+alD>>(uint(h6)%64)
alI=alH+pa
awe=alH-alI&pd
*_u32(a,uint32(Nk))=uint32(awe)
alJ=alr-als&alE+alI>>(uint(pb)%64)*19
alK=alJ+h5
awf=alt-alu&pd+int64(uint64(alK)>>(uint(h6)%64))
*_u32(a,uint32(Ne))=uint32(awf)
awg=alJ-alK&pc
*_u32(a,uint32(M5))=uint32(awg)
Nn=M4-1
if Nn!=0{M4=Nn
continue
}
break
break
}
uW=b+48
Fn36970(m,uW,uW,b+96)
a=m.M
No= *_i32(a,uint32(b+60))
cV=1
eE=base.I64_extend_i32_s(No<<(uint(cV)%32))
zo=base.I64_extend_i32_s(No)
Np= *_i32(a,uint32(b+64))
eF=base.I64_extend_i32_s(Np)
Nq= *_i32(a,uint32(b+56))
j6=base.I64_extend_i32_s(Nq<<(uint(cV)%32))
uX= *_i32(a,uint32(b+68))
j7=base.I64_extend_i32_s(uX<<(uint(cV)%32))
Nr= *_i32(a,uint32(b+52))
bR=base.I64_extend_i32_s(Nr<<(uint(cV)%32))
uY= *_i32(a,uint32(b+72))
h7=base.I64_extend_i32_s(uY)
Ns= *_i32(a,uint32(uW))
bS=base.I64_extend_i32_s(Ns<<(uint(cV)%32))
Nt= *_i32(a,uint32(b+80))
Nu=19
h8=base.I64_extend_i32_s(Nt*Nu)
rp=base.I64_extend_i32_s(Nt)
Nv= *_i32(a,uint32(b+84))
uZ=38
bT=base.I64_extend_i32_s(Nv*uZ)
u0= *_i32(a,uint32(b+76))
zp=base.I64_extend_i32_s(u0<<(uint(cV)%32))
rq=base.I64_extend_i32_s(uX)
pe=base.I64_extend_i32_s(Nq)
pf=base.I64_extend_i32_s(u0*uZ)
zq=base.I64_extend_i32_s(u0)
alL=bR*eE+pe*pe+bS*eF+pf*zq+h8*base.I64_extend_i32_s(uY<<(uint(cV)%32))+bT*j7
h9=33554432
alM=alL+h9
ia=26
alN=bR*eF+j6*zo+rq*bS+h8*zp+bT*h7+alM>>(uint(ia)%64)
pg=16777216
alO=alN+pg
ph=25
alP=eE*zo+eF*j6+j7*bR+h7*bS+h8*rp+bT*zp+alO>>(uint(ph)%64)
alQ=alP+h9
pi=4227858432
awh=alP-alQ&pi
*_u32(a,uint32(b+24))=uint32(awh)
alR=base.I64_extend_i32_s(Nr)
zr=base.I64_extend_i32_s(uY*Nu)
zs=base.I64_extend_i32_s(Np<<(uint(cV)%32))
alS=base.I64_extend_i32_s(Ns)
alT=base.I64_extend_i32_s(uX*uZ)*rq+alS*alS+zr*zs+eE*pf+h8*j6+bR*bT
alU=alT+h9
alV=j7*zr+bS*alR+eF*pf+h8*eE+bT*pe+alU>>(uint(ia)%64)
alW=alV+pg
alX=bS*pe+bR*alR+zr*h7+j7*pf+h8*zs+bT*eE+alW>>(uint(ph)%64)
alY=alX+h9
awi=alX-alY&pi
*_u32(a,uint32(b+8))=uint32(awi)
alZ=j6*rq+eF*eE+bR*h7+bS*zq+bT*rp+alQ>>(uint(ia)%64)
al0=alZ+pg
pj=4261412864
awj=alZ-al0&pj
*_u32(a,uint32(b+28))=uint32(awj)
al1=bS*zo+bR*pe+h7*pf+h8*j7+bT*eF+alY>>(uint(ia)%64)
al2=al1+pg
awk=al1-al2&pj
*_u32(a,uint32(b+12))=uint32(awk)
al3=base.I64_extend_i32_s(Nv)
al4=h7*j6+eF*eF+eE*j7+bR*zp+bS*rp+bT*al3+al0>>(uint(ph)%64)
al5=al4+h9
awl=al4-al5&pi
*_u32(a,uint32(b+32))=uint32(awl)
al6= -67108864
al7=alL-alM&al6+al2>>(uint(ph)%64)
al8=al7+h9
awm=alN-alO&pj+int64(uint64(al8)>>(uint(ia)%64))
*_u32(a,uint32(b+20))=uint32(awm)
awn=al7-al8&pi
*_u32(a,uint32(b+16))=uint32(awn)
al9=eE*h7+rq*zs+j6*zq+bR*rp+bS*al3+al5>>(uint(ia)%64)
ama=al9+pg
awo=al9-ama&pj
*_u32(a,uint32(b+36))=uint32(awo)
amb=alT-alU&al6+ama>>(uint(ph)%64)*19
amc=amb+h9
awp=alV-alW&pj+int64(uint64(amc)>>(uint(ia)%64))
*_u32(a,uint32(b+4))=uint32(awp)
awq=amb-amc&pi
*_u32(a,uint32(b))=uint32(awq)
Nw=99
for{Nx=b+24
Ny=b+12
Nz= *_i32(a,uint32(Ny))
cW=1
eG=base.I64_extend_i32_s(Nz<<(uint(cW)%32))
zt=base.I64_extend_i32_s(Nz)
NA=b+16
NB= *_i32(a,uint32(NA))
eH=base.I64_extend_i32_s(NB)
NC=b+8
ND= *_i32(a,uint32(NC))
j8=base.I64_extend_i32_s(ND<<(uint(cW)%32))
NE=b+20
u1= *_i32(a,uint32(NE))
j9=base.I64_extend_i32_s(u1<<(uint(cW)%32))
NF=b+4
NG= *_i32(a,uint32(NF))
bU=base.I64_extend_i32_s(NG<<(uint(cW)%32))
u2= *_i32(a,uint32(Nx))
ib=base.I64_extend_i32_s(u2)
NH= *_i32(a,uint32(b))
bV=base.I64_extend_i32_s(NH<<(uint(cW)%32))
NI=b+32
NJ= *_i32(a,uint32(NI))
NK=19
ic=base.I64_extend_i32_s(NJ*NK)
rr=base.I64_extend_i32_s(NJ)
NL=b+36
NM= *_i32(a,uint32(NL))
u3=38
bW=base.I64_extend_i32_s(NM*u3)
NN=b+28
u4= *_i32(a,uint32(NN))
zu=base.I64_extend_i32_s(u4<<(uint(cW)%32))
rs=base.I64_extend_i32_s(u1)
pk=base.I64_extend_i32_s(ND)
pl=base.I64_extend_i32_s(u4*u3)
zv=base.I64_extend_i32_s(u4)
amd=bU*eG+pk*pk+bV*eH+pl*zv+ic*base.I64_extend_i32_s(u2<<(uint(cW)%32))+bW*j9
id=33554432
ame=amd+id
ie=26
amf=bU*eH+j8*zt+rs*bV+ic*zu+bW*ib+ame>>(uint(ie)%64)
pm=16777216
amg=amf+pm
pn=25
amh=eG*zt+eH*j8+j9*bU+ib*bV+ic*rr+bW*zu+amg>>(uint(pn)%64)
ami=amh+id
po=4227858432
awr=amh-ami&po
*_u32(a,uint32(Nx))=uint32(awr)
amj=base.I64_extend_i32_s(NG)
zw=base.I64_extend_i32_s(u2*NK)
zx=base.I64_extend_i32_s(NB<<(uint(cW)%32))
amk=base.I64_extend_i32_s(NH)
aml=base.I64_extend_i32_s(u1*u3)*rs+amk*amk+zw*zx+eG*pl+ic*j8+bU*bW
amm=aml+id
amn=j9*zw+bV*amj+eH*pl+ic*eG+bW*pk+amm>>(uint(ie)%64)
amo=amn+pm
amp=bV*pk+bU*amj+zw*ib+j9*pl+ic*zx+bW*eG+amo>>(uint(pn)%64)
amq=amp+id
aws=amp-amq&po
*_u32(a,uint32(NC))=uint32(aws)
amr=j8*rs+eH*eG+bU*ib+bV*zv+bW*rr+ami>>(uint(ie)%64)
ams=amr+pm
pp=4261412864
awt=amr-ams&pp
*_u32(a,uint32(NN))=uint32(awt)
amt=bV*zt+bU*pk+ib*pl+ic*j9+bW*eH+amq>>(uint(ie)%64)
amu=amt+pm
awu=amt-amu&pp
*_u32(a,uint32(Ny))=uint32(awu)
amv=base.I64_extend_i32_s(NM)
amw=ib*j8+eH*eH+eG*j9+bU*zu+bV*rr+bW*amv+ams>>(uint(pn)%64)
amx=amw+id
awv=amw-amx&po
*_u32(a,uint32(NI))=uint32(awv)
amy= -67108864
amz=amd-ame&amy+amu>>(uint(pn)%64)
amA=amz+id
aww=amf-amg&pp+int64(uint64(amA)>>(uint(ie)%64))
*_u32(a,uint32(NE))=uint32(aww)
awx=amz-amA&po
*_u32(a,uint32(NA))=uint32(awx)
amB=eG*ib+rs*zx+j8*zv+bU*rr+bV*amv+amx>>(uint(ie)%64)
amC=amB+pm
awy=amB-amC&pp
*_u32(a,uint32(NL))=uint32(awy)
amD=aml-amm&amy+amC>>(uint(pn)%64)*19
amE=amD+id
awz=amn-amo&pp+int64(uint64(amE)>>(uint(ie)%64))
*_u32(a,uint32(NF))=uint32(awz)
awA=amD-amE&po
*_u32(a,uint32(b))=uint32(awA)
NO=Nw-1
if NO!=0{Nw=NO
continue
}
break
break
}
NP=b+48
Fn36970(m,NP,b,NP)
a=m.M
NQ=50
for{NR=b+48
NS=b+72
NT=b+60
NU= *_i32(a,uint32(NT))
cX=1
eI=base.I64_extend_i32_s(NU<<(uint(cX)%32))
zy=base.I64_extend_i32_s(NU)
NV=b+64
NW= *_i32(a,uint32(NV))
eJ=base.I64_extend_i32_s(NW)
NX=b+56
NY= *_i32(a,uint32(NX))
ka=base.I64_extend_i32_s(NY<<(uint(cX)%32))
NZ=b+68
u5= *_i32(a,uint32(NZ))
kb=base.I64_extend_i32_s(u5<<(uint(cX)%32))
N0=b+52
N1= *_i32(a,uint32(N0))
bX=base.I64_extend_i32_s(N1<<(uint(cX)%32))
u6= *_i32(a,uint32(NS))
ig=base.I64_extend_i32_s(u6)
N2= *_i32(a,uint32(NR))
bY=base.I64_extend_i32_s(N2<<(uint(cX)%32))
N3=b+80
N4= *_i32(a,uint32(N3))
N5=19
ih=base.I64_extend_i32_s(N4*N5)
rt=base.I64_extend_i32_s(N4)
N6=b+84
N7= *_i32(a,uint32(N6))
u7=38
bZ=base.I64_extend_i32_s(N7*u7)
N8=b+76
u8= *_i32(a,uint32(N8))
zz=base.I64_extend_i32_s(u8<<(uint(cX)%32))
ru=base.I64_extend_i32_s(u5)
pq=base.I64_extend_i32_s(NY)
pr=base.I64_extend_i32_s(u8*u7)
zA=base.I64_extend_i32_s(u8)
amF=bX*eI+pq*pq+bY*eJ+pr*zA+ih*base.I64_extend_i32_s(u6<<(uint(cX)%32))+bZ*kb
ii=33554432
amG=amF+ii
ij=26
amH=bX*eJ+ka*zy+ru*bY+ih*zz+bZ*ig+amG>>(uint(ij)%64)
ps=16777216
amI=amH+ps
pt=25
amJ=eI*zy+eJ*ka+kb*bX+ig*bY+ih*rt+bZ*zz+amI>>(uint(pt)%64)
amK=amJ+ii
pu=4227858432
awB=amJ-amK&pu
*_u32(a,uint32(NS))=uint32(awB)
amL=base.I64_extend_i32_s(N1)
zB=base.I64_extend_i32_s(u6*N5)
zC=base.I64_extend_i32_s(NW<<(uint(cX)%32))
amM=base.I64_extend_i32_s(N2)
amN=base.I64_extend_i32_s(u5*u7)*ru+amM*amM+zB*zC+eI*pr+ih*ka+bX*bZ
amO=amN+ii
amP=kb*zB+bY*amL+eJ*pr+ih*eI+bZ*pq+amO>>(uint(ij)%64)
amQ=amP+ps
amR=bY*pq+bX*amL+zB*ig+kb*pr+ih*zC+bZ*eI+amQ>>(uint(pt)%64)
amS=amR+ii
awC=amR-amS&pu
*_u32(a,uint32(NX))=uint32(awC)
amT=ka*ru+eJ*eI+bX*ig+bY*zA+bZ*rt+amK>>(uint(ij)%64)
amU=amT+ps
pv=4261412864
awD=amT-amU&pv
*_u32(a,uint32(N8))=uint32(awD)
amV=bY*zy+bX*pq+ig*pr+ih*kb+bZ*eJ+amS>>(uint(ij)%64)
amW=amV+ps
awE=amV-amW&pv
*_u32(a,uint32(NT))=uint32(awE)
amX=base.I64_extend_i32_s(N7)
amY=ig*ka+eJ*eJ+eI*kb+bX*zz+bY*rt+bZ*amX+amU>>(uint(pt)%64)
amZ=amY+ii
awF=amY-amZ&pu
*_u32(a,uint32(N3))=uint32(awF)
am0= -67108864
am1=amF-amG&am0+amW>>(uint(pt)%64)
am2=am1+ii
awG=amH-amI&pv+int64(uint64(am2)>>(uint(ij)%64))
*_u32(a,uint32(NZ))=uint32(awG)
awH=am1-am2&pu
*_u32(a,uint32(NV))=uint32(awH)
am3=eI*ig+ru*zC+ka*zA+bX*rt+bY*amX+amZ>>(uint(ij)%64)
am4=am3+ps
awI=am3-am4&pv
*_u32(a,uint32(N6))=uint32(awI)
am5=amN-amO&am0+am4>>(uint(pt)%64)*19
am6=am5+ii
awJ=amP-amQ&pv+int64(uint64(am6)>>(uint(ij)%64))
*_u32(a,uint32(N0))=uint32(awJ)
awK=am5-am6&pu
*_u32(a,uint32(NR))=uint32(awK)
N9=NQ-1
if N9!=0{NQ=N9
continue
}
break
break
}
pK=b+96
Fn36970(m,pK,b+48,pK)
a=m.M
Oa=b+120
Ob=b+108
Oc= *_i32(a,uint32(Ob))
cY=1
eK=base.I64_extend_i32_s(Oc<<(uint(cY)%32))
zD=base.I64_extend_i32_s(Oc)
Od=b+112
Oe= *_i32(a,uint32(Od))
eL=base.I64_extend_i32_s(Oe)
Of=b+104
Og= *_i32(a,uint32(Of))
kc=base.I64_extend_i32_s(Og<<(uint(cY)%32))
Oh=b+116
u9= *_i32(a,uint32(Oh))
kd=base.I64_extend_i32_s(u9<<(uint(cY)%32))
Oi=b+100
Oj= *_i32(a,uint32(Oi))
b0=base.I64_extend_i32_s(Oj<<(uint(cY)%32))
va= *_i32(a,uint32(Oa))
ik=base.I64_extend_i32_s(va)
Ok= *_i32(a,uint32(pK))
b1=base.I64_extend_i32_s(Ok<<(uint(cY)%32))
Ol=b+128
Om= *_i32(a,uint32(Ol))
On=19
il=base.I64_extend_i32_s(Om*On)
rv=base.I64_extend_i32_s(Om)
Oo=b+132
Op= *_i32(a,uint32(Oo))
vb=38
b2=base.I64_extend_i32_s(Op*vb)
Oq=b+124
vc= *_i32(a,uint32(Oq))
zE=base.I64_extend_i32_s(vc<<(uint(cY)%32))
rw=base.I64_extend_i32_s(u9)
pw=base.I64_extend_i32_s(Og)
px=base.I64_extend_i32_s(vc*vb)
zF=base.I64_extend_i32_s(vc)
am7=b0*eK+pw*pw+b1*eL+px*zF+il*base.I64_extend_i32_s(va<<(uint(cY)%32))+b2*kd
im=33554432
am8=am7+im
in=26
am9=b0*eL+kc*zD+rw*b1+il*zE+b2*ik+am8>>(uint(in)%64)
py=16777216
ana=am9+py
pz=25
anb=eK*zD+eL*kc+kd*b0+ik*b1+il*rv+b2*zE+ana>>(uint(pz)%64)
anc=anb+im
pA=4227858432
awL=anb-anc&pA
*_u32(a,uint32(Oa))=uint32(awL)
and=base.I64_extend_i32_s(Oj)
zG=base.I64_extend_i32_s(va*On)
zH=base.I64_extend_i32_s(Oe<<(uint(cY)%32))
ane=base.I64_extend_i32_s(Ok)
anf=base.I64_extend_i32_s(u9*vb)*rw+ane*ane+zG*zH+eK*px+il*kc+b0*b2
ang=anf+im
anh=kd*zG+b1*and+eL*px+il*eK+b2*pw+ang>>(uint(in)%64)
ani=anh+py
anj=b1*pw+b0*and+zG*ik+kd*px+il*zH+b2*eK+ani>>(uint(pz)%64)
ank=anj+im
awM=anj-ank&pA
*_u32(a,uint32(Of))=uint32(awM)
anl=kc*rw+eL*eK+b0*ik+b1*zF+b2*rv+anc>>(uint(in)%64)
anm=anl+py
pB=4261412864
awN=anl-anm&pB
*_u32(a,uint32(Oq))=uint32(awN)
ann=b1*zD+b0*pw+ik*px+il*kd+b2*eL+ank>>(uint(in)%64)
ano=ann+py
awO=ann-ano&pB
*_u32(a,uint32(Ob))=uint32(awO)
anp=base.I64_extend_i32_s(Op)
anq=ik*kc+eL*eL+eK*kd+b0*zE+b1*rv+b2*anp+anm>>(uint(pz)%64)
anr=anq+im
awP=anq-anr&pA
*_u32(a,uint32(Ol))=uint32(awP)
ans= -67108864
ant=am7-am8&ans+ano>>(uint(pz)%64)
anu=ant+im
awQ=am9-ana&pB+int64(uint64(anu)>>(uint(in)%64))
*_u32(a,uint32(Oh))=uint32(awQ)
awR=ant-anu&pA
*_u32(a,uint32(Od))=uint32(awR)
anv=eK*ik+rw*zH+kc*zF+b0*rv+b1*anp+anr>>(uint(in)%64)
anw=anv+py
awS=anv-anw&pB
*_u32(a,uint32(Oo))=uint32(awS)
anx=anf-ang&ans+anw>>(uint(pz)%64)*19
anz=anx+im
awT=anh-ani&pB+int64(uint64(anz)>>(uint(in)%64))
*_u32(a,uint32(Oi))=uint32(awT)
awU=anx-anz&pA
*_u32(a,uint32(pK))=uint32(awU)
Or=b+96
Os=b+120
Ot=b+108
Ou= *_i32(a,uint32(Ot))
cZ=1
eM=base.I64_extend_i32_s(Ou<<(uint(cZ)%32))
zI=base.I64_extend_i32_s(Ou)
Ov=b+112
Ow= *_i32(a,uint32(Ov))
eN=base.I64_extend_i32_s(Ow)
Ox=b+104
Oy= *_i32(a,uint32(Ox))
ke=base.I64_extend_i32_s(Oy<<(uint(cZ)%32))
Oz=b+116
vd= *_i32(a,uint32(Oz))
kf=base.I64_extend_i32_s(vd<<(uint(cZ)%32))
OA=b+100
OB= *_i32(a,uint32(OA))
b3=base.I64_extend_i32_s(OB<<(uint(cZ)%32))
ve= *_i32(a,uint32(Os))
io=base.I64_extend_i32_s(ve)
OC= *_i32(a,uint32(Or))
b4=base.I64_extend_i32_s(OC<<(uint(cZ)%32))
OD=b+128
OE= *_i32(a,uint32(OD))
OF=19
ip=base.I64_extend_i32_s(OE*OF)
rx=base.I64_extend_i32_s(OE)
OG=b+132
OH= *_i32(a,uint32(OG))
vf=38
b5=base.I64_extend_i32_s(OH*vf)
OI=b+124
vg= *_i32(a,uint32(OI))
zJ=base.I64_extend_i32_s(vg<<(uint(cZ)%32))
ry=base.I64_extend_i32_s(vd)
pC=base.I64_extend_i32_s(Oy)
pD=base.I64_extend_i32_s(vg*vf)
zK=base.I64_extend_i32_s(vg)
anA=b3*eM+pC*pC+b4*eN+pD*zK+ip*base.I64_extend_i32_s(ve<<(uint(cZ)%32))+b5*kf
iq=33554432
anB=anA+iq
ir=26
anC=b3*eN+ke*zI+ry*b4+ip*zJ+b5*io+anB>>(uint(ir)%64)
pE=16777216
anD=anC+pE
pF=25
anE=eM*zI+eN*ke+kf*b3+io*b4+ip*rx+b5*zJ+anD>>(uint(pF)%64)
anF=anE+iq
pG=4227858432
awV=anE-anF&pG
*_u32(a,uint32(Os))=uint32(awV)
anG=base.I64_extend_i32_s(OB)
zL=base.I64_extend_i32_s(ve*OF)
zM=base.I64_extend_i32_s(Ow<<(uint(cZ)%32))
anH=base.I64_extend_i32_s(OC)
anI=base.I64_extend_i32_s(vd*vf)*ry+anH*anH+zL*zM+eM*pD+ip*ke+b3*b5
anJ=anI+iq
anK=kf*zL+b4*anG+eN*pD+ip*eM+b5*pC+anJ>>(uint(ir)%64)
anL=anK+pE
anM=b4*pC+b3*anG+zL*io+kf*pD+ip*zM+b5*eM+anL>>(uint(pF)%64)
anN=anM+iq
awW=anM-anN&pG
*_u32(a,uint32(Ox))=uint32(awW)
anO=ke*ry+eN*eM+b3*io+b4*zK+b5*rx+anF>>(uint(ir)%64)
anP=anO+pE
pH=4261412864
awX=anO-anP&pH
*_u32(a,uint32(OI))=uint32(awX)
anQ=b4*zI+b3*pC+io*pD+ip*kf+b5*eN+anN>>(uint(ir)%64)
anR=anQ+pE
awY=anQ-anR&pH
*_u32(a,uint32(Ot))=uint32(awY)
anS=base.I64_extend_i32_s(OH)
anT=io*ke+eN*eN+eM*kf+b3*zJ+b4*rx+b5*anS+anP>>(uint(pF)%64)
anU=anT+iq
awZ=anT-anU&pG
*_u32(a,uint32(OD))=uint32(awZ)
anV= -67108864
anW=anA-anB&anV+anR>>(uint(pF)%64)
anX=anW+iq
aw0=anC-anD&pH+int64(uint64(anX)>>(uint(ir)%64))
*_u32(a,uint32(Oz))=uint32(aw0)
aw1=anW-anX&pG
*_u32(a,uint32(Ov))=uint32(aw1)
anY=eM*io+ry*zM+ke*zK+b3*rx+b4*anS+anU>>(uint(ir)%64)
anZ=anY+pE
aw2=anY-anZ&pH
*_u32(a,uint32(OG))=uint32(aw2)
an0=anI-anJ&anV+anZ>>(uint(pF)%64)*19
an1=an0+iq
aw3=anK-anL&pH+int64(uint64(an1)>>(uint(ir)%64))
*_u32(a,uint32(OA))=uint32(aw3)
aw4=an0-an1&pG
*_u32(a,uint32(Or))=uint32(aw4)
Fn36970(m,l0,b+96,l1)
a=m.M
m.G0=b+144
return
}
func Fn37109(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,aN,aO,aP,l,U,B,C,V,aQ,W,n,aR,aS,aT,f int32
var D,X,E,Y,Z,o,g,c,aa,F,ab,ac,p,h,i,ad int32
var G,ae,af,q,aU,b,ag,H,I,ah,aV,ai,r,aj,aW,ak int32
var aX,al,J,K,am,aY,an,s,ao,aZ,a0,ap,L,N,aq,a1 int32
var ar,t,as,d,a2,a3,a4,a5,u,at,O,au,P,a6,j,av int32
var aw,Q,ax,ay,v,az,k,aA,aB,R,aC,aD,w,a7,a8,a9 int32
var aE,ba,bb,bc,bd,be,aF,bf,bg,aG,aH,x,aI,bh,bi,y int32
var z,bj,bk,bl,bm,bn,bo,bp,bq,S,aJ,br,bs,bt,bu,aK int32
var T,e,bv,bw,bx,by,bz,aL,bA,bB,aM,bC,bD int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=a4,a7,ba,bd,bf,bj,bl,bn,bp,br,bt,by,bA,bC
if l0==0{goto b
}
if l1==0{goto b
}
if l2==0{goto b
}
A= *_i32(a,uint32(l1)+12)
if A==0{goto b
}
aN= *_i32(a,uint32(A)+4)
if aN==14{goto w
}
x:aP= *_i32(a,uint32(l2)+100)
if aP==0{goto j
}
l= *_i32(a,uint32(l2)+96)
if l!=0{goto y
}
z:aR= *(*int32)(unsafe.Add(a,_consts[160]))
aS= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[aS].(func(*base.Module,int32,int32,int32))(m,aR,9762962,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
return
b:return
w:aO= *_i32(a,uint32(A)+24)
if aO==0{goto b
}
goto x
j:f=l2
A:D= *_i32(a,uint32(f)+96)
if D==0{goto B
}
C:g=l2
D:c= *_i32(a,uint32(g)+108)
if c==0{goto E
}
F:h=l2
G:i= *_i32(a,uint32(h)+132)
if i== -1{goto H
}
I:if D==0{goto J
}
b=D
K:ag=8792282
if b==ag{goto L
}
if b==0{goto M
}
H=b
I=ag
N:ah=int32(*_u8(a,uint32(H)))
aV=int32(*_u8(a,uint32(I)))
if ah!=aV{goto O
}
ai=1
if ah!=0{H=H+ai
I=I+ai
goto N
}
r=1
d:if r!=0{goto P
}
al=8792203
if b==al{goto Q
}
if b==0{goto R
}
J=b
K=al
S:am=int32(*_u8(a,uint32(J)))
aY=int32(*_u8(a,uint32(K)))
if am!=aY{goto T
}
an=1
if am!=0{J=J+an
K=K+an
goto S
}
s=1
e:if s!=0{goto U
}
ap=8451051
if b==ap{goto V
}
if b==0{goto W
}
L=b
N=ap
X:aq=int32(*_u8(a,uint32(L)))
a1=int32(*_u8(a,uint32(N)))
if aq!=a1{goto Y
}
ar=1
if aq!=0{L=L+ar
N=N+ar
goto X
}
t=1
f:if t==0{goto k
}
as= *_i32(a,uint32(l1)+12)
if as==0{goto c
}
d=as
g:a2= *_i32(a,uint32(d)+4)
if a2==3{goto Z
}
aa:u= *_i32(a,uint32(d)+12)
if u!=0{goto ab
}
ac:O=d
ad:au= *_i32(a,uint32(O)+24)
if au!=0{d=au
goto g
}
P= *_i32(a,uint32(O)+20)
if P==0{goto c
}
a6= *_i32(a,uint32(l2)+16)
if P!=a6{O=P
goto ad
}
c:bC=Fn15551(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
y:U=8792203
if l==U{goto ae
}
if l==0{goto af
}
B=l
C=U
ag:V=int32(*_u8(a,uint32(B)))
aQ=int32(*_u8(a,uint32(C)))
if V!=aQ{goto ah
}
W=1
if V!=0{B=B+W
C=C+W
goto ag
}
n=1
h:if n!=0{goto j
}
goto z
ae:n=1
goto h
af:n=0
goto h
ah:n=0
goto h
a:return
B:if f!=0{goto ai
}
aj:o=0
l:if o!=0{f=o
goto A
}
goto C
ai:X= *_i32(a,uint32(f)+8)
if X!=0{o=X
goto l
}
E=f
ak:Y= *_i32(a,uint32(E)+4)
if Y!=0{o=Y
goto l
}
Z= *_i32(a,uint32(E))
if Z!=0{E=Z
goto ak
}
goto aj
E:if g!=0{goto al
}
am:p=0
m:if p!=0{g=p
goto D
}
goto F
al:aa= *_i32(a,uint32(g)+8)
if aa!=0{p=aa
goto m
}
F=g
an:ab= *_i32(a,uint32(F)+4)
if ab!=0{p=ab
goto m
}
ac= *_i32(a,uint32(F))
if ac!=0{F=ac
goto an
}
goto am
H:if h!=0{goto ao
}
ap:q=0
n:if q!=0{h=q
goto G
}
goto I
ao:ad= *_i32(a,uint32(h)+8)
if ad!=0{q=ad
goto n
}
G=h
aq:ae= *_i32(a,uint32(G)+4)
if ae!=0{q=ae
goto n
}
af= *_i32(a,uint32(G))
if af!=0{G=af
goto aq
}
goto ap
k:j=l2
ar:av= *_i32(a,uint32(j)+112)
if av!= -1{goto as
}
if j!=0{goto at
}
au:v=0
o:if v!=0{j=v
goto ar
}
az=0
av:k=l2
aw:aA= *_i32(a,uint32(k)+120)
if aA== -1{goto ax
}
ay:if az!=0{goto az
}
a7=Fn15573(m,l0,9358516)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l1)+56)
if a9==0{goto aA
}
aE=9599225
ba=Fn15573(m,l0,aE)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l1)+56)
bd=Fn15573(m,l0,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
aF=aE
aB:bf=Fn15573(m,l0,aF)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if c!=0{z=c
goto p
}
aG= *_i32(a,uint32(l1)+60)
if aG!=0{z=aG
goto p
}
aH=0
x= *_i32(a,uint32(l1)+76)
if x==1{S=aH
goto q
}
aI=x-2
if 4<=uint32(aI){goto aC
}
bi= *_i32(a,uint32(aI<<2)+uint32(_consts[162]))
y=bi
r:if y==0{S=aH
goto q
}
z=y
p:bj=Fn15573(m,l0,9358614)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn15573(m,l0,9599225)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn15573(m,l0,z)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn15573(m,l0,9599225)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
S=z
q:switch aA{case 0:aJ=9594605
goto s
case 1:goto aD
default:}
aE:bt=Fn15573(m,l0,9790113)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aK=S
aF:T= *_i32(a,uint32(l1)+12)
if T==0{goto c
}
*_i32(a,uint32(l1)+12)=0
e=T
t:Fn15683(m,l0,l1,e,base.B2i32(i==1),aK)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if i!=0{goto aG
}
aM= *_i32(a,uint32(e)+24)
if aM!=0{e=aM
goto t
}
aH: *_i32(a,uint32(l1)+12)=T
goto c
J:aU= *_i32(a,uint32(l1)+4)
if aU!=13{goto k
}
b=8792282
goto K
L:r=1
goto d
M:r=0
goto d
O:r=0
goto d
P:if c!=0{goto aI
}
aj=9370927
aJ:Fn15658(m,l1,aj)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if i== -1{goto aK
}
ak=i
aL:Fn15660(m,l0,l1,0,ak)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
aI:aj=c
goto aJ
aK:ak=1
goto aL
Q:s=1
goto e
R:s=0
goto e
T:s=0
goto e
U:if c!=0{goto aM
}
ao=9370927
aN:Fn15658(m,l1,ao)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn15660(m,l0,l1,0,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto c
aM:ao=c
goto aN
V:t=1
goto f
W:t=0
goto f
Y:t=0
goto f
Z:a3= *_i32(a,uint32(d)+40)
a4=Fn15573(m,l0,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto aa
ab:at= *_i32(a,uint32(u)+4)
if 17<uint32(at){d=u
goto g
}
if int32(1)<<(uint(at)%32)&131168==0{d=u
goto g
}
goto ac
as:az=base.B2i32(av==1)
goto av
at:aw= *_i32(a,uint32(j)+8)
if aw!=0{v=aw
goto o
}
Q=j
aO:ax= *_i32(a,uint32(Q)+4)
if ax!=0{v=ax
goto o
}
ay= *_i32(a,uint32(Q))
if ay!=0{Q=ay
goto aO
}
goto au
ax:if k!=0{goto aP
}
aQ:w=0
u:if w!=0{k=w
goto aw
}
goto ay
aP:aB= *_i32(a,uint32(k)+8)
if aB!=0{w=aB
goto u
}
R=k
aR:aC= *_i32(a,uint32(R)+4)
if aC!=0{w=aC
goto u
}
aD= *_i32(a,uint32(R))
if aD!=0{R=aD
goto aR
}
goto aQ
az:aK=c
goto aF
aA:aF=9597452
goto aB
aC:if uint32(x-32)<4294967265{y=0
goto r
}
bh= *_i32(a,uint32(x*28)+uint32(_consts[163]))
y=bh
goto r
s:br=Fn15573(m,l0,aJ)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto aE
aD:aJ=9583927
goto s
aG:bw= *_i32(a,uint32(e)+4)
switch bw-8{case 0:goto aS
default:case 6:goto i
}
v:aL= *_i32(a,uint32(e)+24)
if aL!=0{e=aL
goto t
}
bA=Fn15573(m,l0,9843598)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto aH
i:by=Fn15573(m,l0,9843598)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto v
aS:bx= *_i32(a,uint32(e)+24)
if bx==0{goto v
}
goto i
goto i
}
func Fn37560(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,ar,by,v,Z,bz,as,bA,c,f,at,bB,bC,b,bD,bE int32
var bF,bG,au,av,w,aw,bH,bI,g,x,h,ax,bJ,bK,n,bL int32
var bM,ay,y,az,aA,aa,z,ab,aB,aC,o,ac,A,B,C,D int32
var aD,aE,p,aF,d,aG,aH,aI,q,aJ,E,ad,bN,bO,aK,aL int32
var i,bP,bQ,aM,ae,aN,aO,aP,aQ,F,G,aR,aS,aT,aU,aV int32
var H,I,aW,bR,bS,J,bT,aX,bU,aY,bV,aZ,bW,af,ag,a0 int32
var a1,ah,a2,ai,aj,K,ak,a3,al,a4,j,L,k,N,O,P int32
var Q,a5,r,a6,s,bX,bY,R,am,t,bZ,b0,a7,e,a8,u int32
var an,l,b1,b2,a9,ba,S,T,bb,bc,bd,be,bf,U,V,W int32
var bg,b3,b4,bh,b5,bi,bj,b6,bk,b7,bl,bm,b8,bn,b9,ao int32
var ca,cb,X,bo,bp,bq,br,bs,cc,cd,ce,Y,bt,bu,bv,bw int32
var bx,cf,cg,ap int32
aq=0
ar= *_i32(a,uint32(l0)+72)
by= *_i32(a,uint32(l0)+32)
v= *_i32(a,uint32(l0)+20)
Z=by-v
if uint32(ar)<=uint32(Z){c=ar
goto d
}
if 3<=uint32(Z){goto j
}
k:as=1
*_i32(a,uint32(l0)+20)=v+as
bA= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bA+as
return 0
d:f=2
at= *_i32(a,uint32(l0)+48)
bB= *_i32(a,uint32(l0)+64)
bC= *_i32(a,uint32(l0))
b=bC+v
bD=int32(*_u8(a,uint32(b)+2))
bE=int32(*_u8(a,uint32(b)))
bF= *_i32(a,uint32(bE<<(uint(f)%32))+uint32(_consts[164]))
bG=int32(*_u8(a,uint32(b)+1))
au=bF^bG
av=at+bB&(bD<<8^au)<<(uint(f)%32)
w= *_i32(a,uint32(av)+uint32(_consts[165]))
aw=at+au&1023<<(uint(f)%32)
bH= *_i32(a,uint32(aw))
bI= *_i32(a,uint32(l0)+16)
g=bI+v
*_i32(a,uint32(aw))=g
*_i32(a,uint32(av)+uint32(_consts[165]))=g
x=g-bH
h= *_i32(a,uint32(l0)+60)
if uint32(h)<=uint32(x){goto l
}
ax=b-x
bJ=int32(*_u8(a,uint32(ax)))
bK=int32(*_u8(a,uint32(b)))
if bJ!=bK{af=f
ag=0
goto a
}
if uint32(c)<3{y=f
goto e
}
n=f
m:bL=int32(*_u8(a,uint32(n+b)))
bM=int32(*_u8(a,uint32(n+ax)))
if bL!=bM{y=n
goto e
}
ay=n+1
if c!=ay{n=ay
goto m
}
*_i32(a,uint32(l1))=c
*_i32(a,uint32(l1)+4)=x-1
n:aA= *_i32(a,uint32(l0)+52)
aa= *_i32(a,uint32(l0)+56)
z=aA+aa<<3
ab=z+4
aB=g-w
if uint32(h)<=uint32(aB){H=z
I=ab
goto b
}
aC= *_i32(a,uint32(l0)+68)
if aC==0{H=z
I=ab
goto b
}
o=aB
ac=w
A=z
B=ab
C=aq
D=aq
aD=aC
o:if uint32(aa)<uint32(o){goto p
}
aE=0
q:p=aA+(aa-o+aE)<<3
aF=b-o
if uint32(D)<uint32(C){goto r
}
d=C
s:aG=int32(*_u8(a,uint32(aF+d)))
aH=int32(*_u8(a,uint32(d+b)))
if aG!=aH{goto t
}
aI=d+1
if uint32(aI)<uint32(c){goto u
}
q=aI
v:if d==q-1{i=q
goto f
}
aJ=0
E=d+(b+1)
ad=d^ -1
w:bN=int32(*_u8(a,uint32(aJ-o+E)))
bO=int32(*_u8(a,uint32(E)))
if bN==bO{goto x
}
i=0-ad
f:if i==c{goto y
}
bP=int32(*_u8(a,uint32(i+b)))
bQ=int32(*_u8(a,uint32(i+aF)))
aM=bQ
ae=i
aN=bP
z:aO=255
if uint32(aM&aO)<uint32(aN&aO){goto A
}
*_i32(a,uint32(B))=ac
aQ=p
F=A
G=p
aR=C
aS=ae
B:aT=aD-1
if aT==0{H=F
I=G
goto b
}
aU= *_i32(a,uint32(aQ))
aV=g-aU
if uint32(aV)<uint32(h){o=aV
ac=aU
A=F
B=G
C=aR
D=aS
aD=aT
goto o
}
H=F
I=G
b:aW=0
*_i32(a,uint32(I))=aW
*_i32(a,uint32(H))=aW
C:J=1
bT= *_i32(a,uint32(l0)+20)
aX=bT+J
*_i32(a,uint32(l0)+20)=aX
bU= *_i32(a,uint32(l0)+56)
aY=bU+J
bV= *_i32(a,uint32(l0)+60)
if aY!=bV{goto D
}
aZ=0
E: *_i32(a,uint32(l0)+56)=aZ
bW= *_i32(a,uint32(l0)+16)
if bW+aX!= -1{ap=J
goto g
}
bn=J
F:b9= *_i32(a,uint32(l0)+60)
ao=b9^ -1
ca= *_i32(a,uint32(l0)+84)
if ca!=0{goto G
}
H:cd= *_i32(a,uint32(l0)+88)
if cd!=0{goto I
}
J:cg= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=cg-ao
ap=bn
g:return ap
j:bz= *_i32(a,uint32(l0)+80)
if bz!=1{c=Z
goto d
}
goto k
a:a0= *_i32(a,uint32(l0)+68)
a1= *_i32(a,uint32(l0)+52)
ah= *_i32(a,uint32(l0)+56)
a2=3
ai=l1+ag<<(uint(a2)%32)
aj=0
K=a1+ah<<(uint(a2)%32)
ak=K+4
if a0==aj{U=ai
V=K
W=ak
goto c
}
a3=g-w
if uint32(h)<=uint32(a3){U=ai
V=K
W=ak
goto c
}
al=w
a4=a0
j=ai
L=af
k=a3
N=K
O=ak
P=aj
Q=aj
K:if uint32(ah)<uint32(k){goto L
}
a5=0
M:r=a1+(ah-k+a5)<<3
a6=b-k
if uint32(Q)<uint32(P){goto N
}
s=P
O:bX=int32(*_u8(a,uint32(a6+s)))
bY=int32(*_u8(a,uint32(b+s)))
if bX!=bY{u=j
an=L
l=s
goto h
}
R=s+1
if uint32(R)<uint32(c){goto P
}
am=R
Q:if uint32(c)<=uint32(R){e=am
goto i
}
t=R
R:bZ=int32(*_u8(a,uint32(t+(b-k))))
b0=int32(*_u8(a,uint32(b+t)))
if bZ==b0{goto S
}
e=t
i:if uint32(e)<=uint32(L){u=j
an=L
l=e
goto h
}
*_i32(a,uint32(j))=e
*_i32(a,uint32(j)+4)=k-1
a8=j+8
if c==e{goto T
}
u=a8
an=e
l=e
h:b1=int32(*_u8(a,uint32(l+a6)))
b2=int32(*_u8(a,uint32(b+l)))
if uint32(b1)<uint32(b2){goto U
}
*_i32(a,uint32(O))=al
ba=r
S=N
T=r
bb=P
bc=l
V:bd=a4-1
if bd==0{U=u
V=S
W=T
goto c
}
be= *_i32(a,uint32(ba))
bf=g-be
if uint32(bf)<uint32(h){al=be
a4=bd
j=u
L=an
k=bf
N=S
O=T
P=bb
Q=bc
goto K
}
U=u
V=S
W=T
c:bg=0
*_i32(a,uint32(W))=bg
*_i32(a,uint32(V))=bg
bh=U
W:b5= *_i32(a,uint32(l0)+20)
bi=1
bj=b5+bi
*_i32(a,uint32(l0)+20)=bj
b6= *_i32(a,uint32(l0)+56)
bk=b6+bi
b7= *_i32(a,uint32(l0)+60)
if bk!=b7{goto X
}
bl=0
Y: *_i32(a,uint32(l0)+56)=bl
bm=(bh-l1)>>3
b8= *_i32(a,uint32(l0)+16)
if b8+bj!= -1{ap=bm
goto g
}
bn=bm
goto F
l:af=f
ag=0
goto a
e: *_i32(a,uint32(l1))=y
az=1
*_i32(a,uint32(l1)+4)=x-az
if y!=c{af=y
ag=az
goto a
}
goto n
y:bR= *_i32(a,uint32(p))
*_i32(a,uint32(A))=bR
bS= *_i32(a,uint32(p)+4)
*_i32(a,uint32(B))=bS
goto C
p:aE=h
goto q
r:d=D
goto s
t:aM=aG
ae=d
aN=aH
goto z
u:q=c
goto v
x:aK=1
aL=ad-aK
if aL!=aJ-q{E=E+aK
ad=aL
goto w
}
i=q
goto f
A: *_i32(a,uint32(A))=ac
aP=p+4
aQ=aP
F=aP
G=B
aR=ae
aS=D
goto B
D:aZ=aY
goto E
T:b3= *_i32(a,uint32(r))
*_i32(a,uint32(N))=b3
b4= *_i32(a,uint32(r)+4)
*_i32(a,uint32(O))=b4
bh=a8
goto W
L:a5=h
goto M
N:s=Q
goto O
P:am=c
goto Q
S:a7=t+1
if uint32(a7)<uint32(c){t=a7
goto R
}
e=am
goto i
U: *_i32(a,uint32(N))=al
a9=r+4
ba=a9
S=a9
T=O
bb=l
bc=Q
goto V
X:bl=bk
goto Y
G:cb= *_i32(a,uint32(l0)+48)
X=cb
bo=0
Z:bp= *_i32(a,uint32(X))
bq=bp-ao
if uint32(bq)<=uint32(bp){goto aa
}
br=0
ab: *_i32(a,uint32(X))=br
bs=bo+1
cc= *_i32(a,uint32(l0)+84)
if uint32(bs)<uint32(cc){X=X+4
bo=bs
goto Z
}
goto H
aa:br=bq
goto ab
I:ce= *_i32(a,uint32(l0)+52)
Y=ce
bt=0
ac:bu= *_i32(a,uint32(Y))
bv=bu-ao
if uint32(bv)<=uint32(bu){goto ad
}
bw=0
ae: *_i32(a,uint32(Y))=bw
bx=bt+1
cf= *_i32(a,uint32(l0)+88)
if uint32(bx)<uint32(cf){Y=Y+4
bt=bx
goto ac
}
goto J
ad:bw=bv
goto ae
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
