//go:build !arm64 && !amd64

package p156
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p155"
"unsafe"
)
func Fn510(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,ar,g,H,as,l,at,c,I,A,b,n,au,J,av,B int32
var C,K,L,N,o,O,p,P,aw,ax,Q,ay,R,az,S,aA int32
var aB,aC,T,q,h,D,aD,aE,U,aF,V,aG,W,X,aH,aI int32
var r,s,aJ,Y,aK,Z,t,aL,aM,aa,aN,aO,aP,ab,aQ,d int32
var aR,E,aS,aT,u,aU,ac,ad,aV,F,v,G,aW,w,aX,aY int32
var aZ,a0,a1,i,a2,ae,a3,a4,a5,a6,af,a7,j,k,a8,ag int32
var a9,ah,ba,ai,aj,bb,e,ak,bc,x,bd,be,al,bf,bg,bh int32
var bi,am,bj,an,ao,bk,f,ap,bl,y,bm,bn,aq,bo,bp,bq int32
var br int32
_=bg
z=0
ar=m.G0
g=ar-16
m.G0=g
H= *_i32(a,uint32(l0)+28)
if uint32(H-6)<=4294967293{goto n
}
c=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto o
}
Q=I
p:if Q&255==6{goto q
}
R=Fn11520(m,c,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if R!=0{T=R
goto g
}
S= *(*int32)(unsafe.Add(a,_consts[0]))
if S==0{goto r
}
aB= *_i32(a,uint32(S)+4)
Fn11503(m,5,1,aB+20,0,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:m.G0=g+16
return
n:Fn11502(m,4,5)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
at=m.ExcPending
if at==0{goto b
}
a:return
c:D=l0+96
aD=int32(*_u8(a,uint32(l0)+104))
if aD==6{goto s
}
U=Fn11520(m,D,4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if U!=0{W=U
goto h
}
V=4
Fn11503(m,9,V,0,V,D)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
g:q=0
h=T
goto c
o:A= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[0]))
if b==0{q=A
h=z
goto c
}
n= *_i32(a,uint32(A)+16)
if n==b{q=A
h=z
goto c
}
au=int32(*_u8(a,uint32(b)+16))
if au&1!=0{goto t
}
N=n
u:o= *_i32(a,uint32(N)+8)
O=base.B2i32(o==b)
if o==b{p=O
goto e
}
if o!=0{N=o
goto u
}
p=O
e:P=p
v:if P!=0{goto w
}
ax=int32(*_u8(a,uint32(l0)+56))
Q=ax
goto p
t:J= *_i32(a,uint32(n)+312)
if J==0{goto x
}
av= *_i32(a,uint32(n)+328)
B=av
C=J-1
y:K= *_i32(a,uint32(B))
L=base.B2i32(K==b)
if K==b{p=L
goto e
}
if C!=0{B=B+4
C=C-1
goto y
}
p=L
goto e
x:P=0
goto v
w:aw= *_i32(a,uint32(c))
q=aw
h=z
goto c
q:ay= *_i32(a,uint32(c))
T=ay
goto g
r:Fn11503(m,9,1,0,34,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
h:if H==4{goto z
}
X=l0+112
aH=int32(*_u8(a,uint32(l0)+120))
if aH==7{r=X
goto i
}
Fn11503(m,9,5,0,6,X)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
s:aE= *_i32(a,uint32(D))
W=aE
goto h
i: *_i32(a,uint32(l1)+8)=2
s=Fn567(m,q,h,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if s==0{goto A
}
Z=0
t=Fn577(m,l0+80,Z,9844351,Z,3)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if t==0{goto B
}
aO=Fn19830(m,s,t)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{goto C
}
d=0
if r==d{F=d
v=d
goto j
}
aR= *_i32(a,uint32(r))
E=Fn13251(m,aR,8935187,13)
a=m.M
if E==0{u=d
goto k
}
aS=int32(*_u8(a,uint32(E)+8))
if aS!=6{u=d
goto k
}
aT= *_i32(a,uint32(E))
u=aT+20
k:aU= *_i32(a,uint32(r))
ac=Fn13251(m,aU,8533887,10)
a=m.M
if ac==0{F=u
v=d
goto j
}
ad=Fn574(m,ac)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if ad==0{goto d
}
F=u
v=ad
j:G=Fn19154(m,W+20,F,t,s,v)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if G!=0{goto D
}
am=Fn17917(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if am==0{goto l
}
an= *(*int32)(unsafe.Add(a,_consts[1]))
if an==0{goto E
}
f=an
F:ap=am
G:bl= *_i32(a,uint32(f)+64)
y=base.I32_rem_s(bl+1,int32(16))
*_i32(a,uint32(f)+64)=y
bm= *_i32(a,uint32(f)+68)
if bm==y{goto H
}
I: *_i32(a,uint32(f+y<<2))=ap
aq=Fn17917(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if aq!=0{ap=aq
goto G
}
l:Fn573(m,v)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
d:Fn18570(m,t)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if h==0{goto b
}
Fn20024(m,s)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
z:r=0
goto i
A:Y=0
Fn10898(m,Y,2,9027122,Y)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
B:aM= *(*int32)(unsafe.Add(a,_consts[2]))
if aM!=0{goto d
}
aa=0
Fn10898(m,aa,2,9402730,aa)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto d
C:ab=0
Fn10898(m,ab,2,8470708,ab)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto d
D:w=Fn17197(m,24127388)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if w==0{goto f
}
aY=Fn19169(m,w,G)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto f
}
a0=Fn17205(m,w,115,0,g+12)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0<=0{goto f
}
i= *_i32(a,uint32(l0)+64)
a2= *_i32(a,uint32(i)+24)
if a2!=0{goto J
}
Fn13804(m,i+8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
af= *_i32(a,uint32(g)+12)
a7= *_i32(a,uint32(af)+4)
j= *_i32(a,uint32(af))
k=Fn11462(m,(j+28)&-8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ag=k+20
if j!=0{goto K
}
L:a9=0
*_u8(a,uint32(j+ag))=uint8(a9)
*_i32(a,uint32(i)+16)=262
*_i32(a,uint32(i)+8)=k
M: *_i32(a,uint32(l1)+8)=3
m:bg=Fn17198(m,w)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn19143(m,G)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto l
f:ah=Fn17917(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if ah==0{goto m
}
ai= *(*int32)(unsafe.Add(a,_consts[1]))
if ai==0{goto N
}
e=ai
O:ak=ah
P:bc= *_i32(a,uint32(e)+64)
x=base.I32_rem_s(bc+1,int32(16))
*_i32(a,uint32(e)+64)=x
bd= *_i32(a,uint32(e)+68)
if bd==x{goto Q
}
R: *_i32(a,uint32(e+x<<2))=ak
al=Fn17917(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if al!=0{ak=al
goto P
}
goto m
J:ae= *_i32(a,uint32(g)+12)
a3= *_i32(a,uint32(ae)+4)
a4= *_i32(a,uint32(ae))
Fn11621(m,i,a3,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto M
K:base.MemoryCopy(m,ag,a7,j)
goto L
N:aj=Fn11492(m,1,72)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=aj
e=aj
goto O
Q:be=base.I32_rem_s(base.I32_extend8_s(x+1),int32(16))
*_i32(a,uint32(e)+68)=be
goto R
E:ao=Fn11492(m,1,72)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=ao
f=ao
goto F
H:bn=base.I32_rem_s(base.I32_extend8_s(y+1),int32(16))
*_i32(a,uint32(f)+68)=bn
goto I
}
func Fn781(m*base.Module,l0 int32)int32{a:=m.M
var l,K,b,j,t,L,N,k,u,O,c,v,P,Q,d,n int32
var R,S,w,T,U,V,W,X,Y,x,Z,aa,ab,ac,y,ad int32
var z,o,ae,af,h,ag,ah,ai,aj,ak,al,am,an,A,ao,ap int32
var aq,i,ar,as,at,au,p,e,av,aw,ax,B,ay,az,aA,C int32
var aB,aC,aD,aE,aF,D,aG,aH,aI,aJ,aK,aL,q,aM,aN,aO int32
var E,aP,aQ,aR,aS,aT,r,f,aU,aV,aW,F,aX,aY,aZ,a0 int32
var a1,G,a2,H,g int32
var a3,I,J,a4,a5,a6,a7,a8,a9,ba,bb,bc int64
var s float64
l=0
K=m.G0
b=K-144
m.G0=b
j= *_i32(a,uint32(l0)+12)
if j==l{g=l
goto c
}
t= *_i32(a,uint32(j)+20)
if t==0{g=l
goto c
}
L= *_i32(a,uint32(j)+8)
N= *_i32(a,uint32(j)+16)
k=N
u=t
i:O=int32(*_u8(a,uint32(k+8)))
if O==0{goto b
}
c= *_i32(a,uint32(k))
v=c+24
P=int32(*_u8(a,uint32(c)+32))
if P==10{goto j
}
d=v
k:n=int32(*_u8(a,uint32(d)+8))
if n==1{goto l
}
I= *_i64(a,uint32(c)+16)
J=I-1
if uint64(J)<=4{goto m
}
aS= *_i32(a,uint32(l0)+4)
bb= *_i64(a,uint32(c))
*_i64(a,uint32(b)+24)=bb
*_i64(a,uint32(b)+16)=I
Fn743(m,aS,0,9011690,b+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g= -1
c:m.G0=b+144
return g
n:g=0
goto c
b:H=u-1
if H!=0{k=k+(32-L<<2&16)
u=H
goto i
}
goto n
j:Q= *_i32(a,uint32(v))
d=Q+8
goto k
l:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(c))
w=Fn23024(m,R,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if w==0{goto b
}
U= *_i32(a,uint32(l0)+4)
a3= *_i64(a,uint32(c))
*_i64(a,uint32(b))=a3
Fn743(m,U,w,9011738,b)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return 0
d:aU= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(c))
aW= *_i32(a,uint32(r)+16)
F=Fn23025(m,aU,aV,r+20,aW,-1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if F!=0{goto o
}
e:if f==0{goto b
}
a0=int32(*_u8(a,uint32(f)+4))
if a0&64!=0{goto b
}
a1= *_i32(a,uint32(f))
G=a1-1
*_i32(a,uint32(f))=G
if G!=0{goto b
}
Fn11415(m,f)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
m:switch base.I32_wrap_i64(J)-1{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
default:}
Fn13640(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(c))
a4= *_i64(a,uint32(d))
x=Fn23023(m,X,Y,a4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if x==0{goto b
}
aa= *_i32(a,uint32(l0)+4)
a5= *_i64(a,uint32(c))
*_i64(a,uint32(b)+32)=a5
Fn743(m,aa,x,9011738,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
s:aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(c))
E=Fn23024(m,aN,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if E==0{goto b
}
aQ= *_i32(a,uint32(l0)+4)
ba= *_i64(a,uint32(c))
*_i64(a,uint32(b)+128)=ba
Fn743(m,aQ,E,9011738,b+128)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
q:if n==6{goto t
}
q=Fn13649(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if q!=0{r=q
f=q
goto d
}
g= -1
goto c
r:switch n-6{case 0:goto u
default:case 3:goto v
}
at=Fn13655(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
p=at
w:if p==0{goto x
}
e=p
f:av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(c))
ax= *_i32(a,uint32(e)+16)
B=Fn23020(m,av,aw,e+20,ax,-1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(e)+4))
if az&64!=0{goto g
}
aA= *_i32(a,uint32(e))
C=aA-1
*_i32(a,uint32(e))=C
if C!=0{goto g
}
Fn11415(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g:if B==0{goto b
}
aC= *_i32(a,uint32(l0)+4)
a7= *_i64(a,uint32(c))
*_i64(a,uint32(b)+80)=a7
Fn743(m,aC,B,9011738,b+80)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
p:Fn13642(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
s= *_f64(a,uint32(d))
y= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(c))
z=ad-1
o=Fn23021(m,y,z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if o!=0{goto h
}
af= *_i32(a,uint32(y)+100)
h=af+z*40
ag=int32(*_u8(a,uint32(h)+17))
if ag&144!=0{goto y
}
ai=1
*_u16(a,uint32(h)+16)=uint16(ai)
z:if base.F64_ne(s,s)!=0{goto h
}
aj=8
*_u16(a,uint32(h)+16)=uint16(aj)
*_f64(a,uint32(h))=s
h:if o==0{goto b
}
ak= *_i32(a,uint32(l0)+4)
a6= *_i64(a,uint32(c))
*_i64(a,uint32(b)+48)=a6
Fn743(m,ak,o,9011738,b+48)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
y:Fn22918(m,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto z
A:aJ= *_i32(a,uint32(l0)+4)
a9= *_i64(a,uint32(c))
*_i64(a,uint32(b)+96)=a9
Fn743(m,aJ,0,9016225,b+96)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g= -1
goto c
x:aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(c))
D=Fn23024(m,aE,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if D==0{goto b
}
aH= *_i32(a,uint32(l0)+4)
a8= *_i64(a,uint32(c))
*_i64(a,uint32(b)+64)=a8
Fn743(m,aH,D,9011738,b- -64)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
u:i= *_i32(a,uint32(d))
ar=int32(*_u8(a,uint32(i)+4))
if ar&64!=0{e=i
goto f
}
as= *_i32(a,uint32(i))
*_i32(a,uint32(i))=as+1
e=i
goto f
v:am= *(*int32)(unsafe.Add(a,_consts[3]))
an= *(*int32)(unsafe.Add(a,_consts[4]))
A=Fn13506(m,d,8783558,am,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if A==0{goto A
}
ap=Fn11229(m,A,-1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
p=ap
goto w
t:aL= *_i32(a,uint32(d))
r=aL
f=0
goto d
o:aY= *_i32(a,uint32(l0)+4)
bc= *_i64(a,uint32(c))
*_i64(a,uint32(b)+112)=bc
Fn743(m,aY,F,9011738,b+112)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto e
goto e
}
func Fn939(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,ad,c,ae,h,af,ag,e,p,ah,A,ai,aj,q,ak,B int32
var al,am,r,an,C,ao,ap,s,t,D,E,F,G,aq,d,H int32
var ar,b,I,J,as,n,at,K,au,L,av,N,aw,O,P,u int32
var ax,ay,az,aA,aB,v,aC,f,aD,aE,aF,w,aG,aH,aI,i int32
var Q,aJ,R,aK,aL,S,aM,aN,aO,aP,j,aQ,g,k,aR,aS int32
var aT,T,aU,aV,l,U,V,W,aW,x,X,aX,aY,aZ,a0,a1 int32
var Y,y,a2 int32
var a3,a4,a5,Z,aa,a6,ab,ac,z,a7 int64
_,_=aY,a0
o=0
ad=m.G0
c=ad-32
m.G0=c
ae= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(c)+24)=4294967295
*_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=1
h= *_i32(a,uint32(l0)+28)
if 5<=uint32(h){goto k
}
if h==0{d=o
goto b
}
ag=int32(*_u8(a,uint32(l0)+56))
if ag!=1{goto l
}
e=0
m:if h==1{d=e
goto b
}
p=l0- -64
ah=int32(*_u8(a,uint32(l0)+72))
if ah==4{goto n
}
A=2
ai=Fn11526(m,p,c+24,A)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{s=p
t=A
goto g
}
o:if uint32(h)<3{d=e
goto b
}
q=l0+80
ak=int32(*_u8(a,uint32(l0)+88))
if ak==4{goto p
}
B=3
al=Fn11526(m,q,c+16,B)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{s=q
t=B
goto g
}
q:if h!=4{d=e
goto b
}
r=l0+96
an=int32(*_u8(a,uint32(l0)+104))
if an==4{goto r
}
C=4
ao=Fn11526(m,r,c+8,C)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{d=e
goto b
}
s=r
t=C
g:D=s
E=t
F=9
s:G=0
Fn11503(m,F,E,G,G,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h:m.G0=c+32
return
b:Z= *_i64(a,uint32(c)+16)
if Z<0{goto t
}
b=ae-96
aa= *_i64(a,uint32(c)+24)
I=base.I32_wrap_i64(Z)
a6= *_i64(a,uint32(c)+8)
J=0
as=m.G0
n=as-16
m.G0=n
at=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
if at==J{goto u
}
if 4294967296<=aa{goto v
}
ab=1
ac=a6-ab
if uint64(ac)<=uint64(ab){goto w
}
N=0
Fn10898(m,N,2,8917671,N)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d:m.G0=n+16
goto h
k:Fn11502(m,0,4)
a=m.M
af=m.ExcPending
if af==0{D=o
E=o
F=1
goto s
}
a:return
l:e=l0+48
goto m
n:a3= *_i64(a,uint32(p))
*_i64(a,uint32(c)+24)=a3
goto o
p:a4= *_i64(a,uint32(q))
*_i64(a,uint32(c)+16)=a4
goto q
r:a5= *_i64(a,uint32(r))
*_i64(a,uint32(c)+8)=a5
d=e
goto b
t:H=0
Fn10898(m,H,1,8661206,H)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto h
u:K=0
Fn13876(m,K,8641926,K)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto d
v:L=0
Fn10898(m,L,1,9017939,L)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto d
i: *_i64(a,uint32(b)+56)=0
P=0
*_i32(a,uint32(b)+36)=P
*_i32(a,uint32(b)+20)=P
*_i32(a,uint32(b)+16)=O
if I!=0{goto x
}
u=100
y: *_i32(a,uint32(b)+24)=u
ax=Fn926(m,u)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+28)=ax
az= *_i32(a,uint32(b)+24)
aA=Fn926(m,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
z=0
*_i64(a,uint32(b)+88)=z
v=0
*_u16(a,uint32(b)+64)=uint16(v)
*_i64(a,uint32(b)+8)=aa
*_i32(a,uint32(b)+32)=aA
*_i32(a,uint32(b)+80)=v
*_i64(a,uint32(b)+72)=z
*_i64(a,uint32(b)+48)=z
if d==v{goto c
}
aC=int32(*_u8(a,uint32(d)+8))
switch aC-6{case 0:goto z
case 1:goto A
default:}
c:a2=1
*_u16(a,uint32(b))=uint16(a2)
goto d
B:O=534
goto i
w:if base.I32_wrap_i64(ac)-1!=0{O=533
goto i
}
goto B
x:u=I
goto y
A:j= *_i32(a,uint32(d))
aQ=m.G0
g=aQ-16
m.G0=g
if j==0{y=J
goto j
}
*_i32(a,uint32(g)+8)=4
*_i64(a,uint32(g))=1
k=Fn11440(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(j)+24)
Fn13253(m,k,aS,501,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
T= *_i32(a,uint32(j)+20)
if T==0{y=k
goto j
}
aU= *_i32(a,uint32(j)+8)
aV= *_i32(a,uint32(j)+16)
l=aV
U=T
C:V=int32(*_u8(a,uint32(l+8)))
switch V{case 0:goto e
default:x=l
X=V
case 10:goto D
}
E:if X&255==6{goto F
}
a7= *_i64(a,uint32(x))
a0=Fn13303(m,k,a7,g)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
e:Y=U-1
if Y!=0{l=l+(32-aU<<2&16)
U=Y
goto C
}
y=k
j:m.G0=g+16
*_i32(a,uint32(b)+52)=y
goto c
z:f= *_i32(a,uint32(d))
aD= *_i32(a,uint32(f)+16)
if aD==0{goto c
}
aE=int32(*_u8(a,uint32(f)+4))
if aE&64==0{goto G
}
H: *_i32(a,uint32(b)+48)=f
w=Fn693(m,f)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+40)=w
if w!=0{goto I
}
aH= *_i32(a,uint32(d))
*_i32(a,uint32(n))=aH+20
Fn10898(m,0,1,8625309,n)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
i= *_i32(a,uint32(b)+48)
Q= *_i32(a,uint32(i)+4)
if Q&64!=0{goto f
}
aJ= *_i32(a,uint32(i))
R=aJ-1
*_i32(a,uint32(i))=R
if R!=0{goto f
}
if Q&128!=0{goto J
}
Fn11415(m,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f: *_i32(a,uint32(b)+48)=0
aL= *_i32(a,uint32(b)+40)
S=aL
K:aM= *_i32(a,uint32(S))
aN= *(*int32)(unsafe.Add(a,_consts[6]))
aO=Fn672(m,aM,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+44)=aO
goto c
G:aF= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aF+1
goto H
I:S=w
goto K
J:Fn38023(m,i)
a=m.M
goto f
D:W= *_i32(a,uint32(l))
aW=int32(*_u8(a,uint32(W)+16))
x=W+8
X=aW
goto E
F:aX= *_i32(a,uint32(x))
aY=Fn13286(m,k,aX,g)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto e
goto e
}
func Fn1019(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,bH,b,af,ag,bI,h,ah,K,l,t,bJ,ai,bK,L,N int32
var aj,ak,al,u,am,v,an,bL,bM,ao,ap,aq,ar,bN,bO,bP int32
var bQ,as,at,bR,au,av,bS,bT,bU,aw,c,bV,bW,i,ax,O int32
var ay,az,aA,bX,bY,w,aB,P,bZ,aC,b0,b1,aD,b2,b3,b4 int32
var b5,b6,Q,b7,R,b8,aE,aF,b9,ca,aG,aH,S,cb,cc,cd int32
var ce,cf,cg,x,T,ch,ci,aI,cj,y,aJ,ck,z,U,cl,cm int32
var aK,cn,A,aL,co,cp,cq,j,cr,cs,n,ct,V,cu,aM,B int32
var W,cv,aN,cw,cx,aO,C,aP,cy,o,p,aQ,cz,X,aR,aS int32
var cA,aT,cB,aU,aV,aW,D,aX,E,aY,aZ,a0,a1,a2,a3,d int32
var e,a4,a5,a6,a7,a8,a9,ba,bb,cC,k,cD,cE,q,cF,Y int32
var cG,bc,F,Z,cH,bd,cI,cJ,be,G,bf,cK,r,s,bg,cL int32
var aa,bh,bi,cM,bj,cN,bk,bl,bm,H,bn,I,bo,bp,bq,br int32
var bs,bt,f,g,bu,bv,bw,bx,by,bz,bA,bB,bC,cO,cP,ab int32
var ac,ad,ae,cQ int32
var bD,cR,cS,cT,bE,bF,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3 int64
var bG,c4,c5,c6,c7,c8,c9,da,db,dc,dd int64
_=ce
J=0
bD=0
bH=m.G0
b=bH-112
m.G0=b
*_i32(a,uint32(b)+104)=J
*_i64(a,uint32(b)+96)=bD
*_i64(a,uint32(b)+88)=bD
af= *_i32(a,uint32(l0)+28)
if uint32(af-3)<=4294967293{goto p
}
h=l0+48
ah=int32(*_u8(a,uint32(l0)+56))
if ah==8{goto q
}
ao=ah
r:ap=ao&255
if ap!=6{goto s
}
bW= *_i32(a,uint32(h))
*_i32(a,uint32(b)+104)=bW
t:i=0
c:ax=1
if af==ax{w=ax
goto d
}
O=l0- -64
ay=int32(*_u8(a,uint32(l0)+72))
if ay!=4{goto u
}
cS= *_i64(a,uint32(O))
*_i64(a,uint32(b)+88)=cS
w=0
d:aB=0
*_i32(a,uint32(b)+84)=aB
P= *_i32(a,uint32(b)+104)
cT= *_i64(a,uint32(b)+96)
*_i32(a,uint32(b)+108)=aB
if i!=0{goto v
}
if P==0{goto w
}
aD=P+20
b2= *_i32(a,uint32(P)+16)
b3=Fn1060(m,b+84,aD,aD+b2,0,b+108,1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{goto x
}
b6= *_i32(a,uint32(b)+108)
Q=b6
y:if 0<=Q{R=Q
goto m
}
*_i32(a,uint32(b)+16)=2147483647
Fn11511(m,1,9102204,b+16)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
e:if i!=0{goto f
}
Fn1045(m,b+84)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
f:m.G0=b+112
return
g:Fn11503(m,ae,ac,0,ad,ab)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto f
p:ag=1
Fn11502(m,ag,2)
a=m.M
bI=m.ExcPending
if bI==0{ab=J
ac=J
ad=0
ae=ag
goto g
}
a:return
q:K= *_i32(a,uint32(h))
l= *(*int32)(unsafe.Add(a,_consts[7]))
if l==0{i=K
goto c
}
t= *_i32(a,uint32(K)+16)
if t==l{i=K
goto c
}
bJ=int32(*_u8(a,uint32(l)+16))
if bJ&1!=0{goto z
}
al=t
A:u= *_i32(a,uint32(al)+8)
am=base.B2i32(u==l)
if u==l{v=am
goto h
}
if u!=0{al=u
goto A
}
v=am
h:an=v
B:if an!=0{goto C
}
bM=int32(*_u8(a,uint32(l0)+56))
ao=bM
goto r
z:ai= *_i32(a,uint32(t)+312)
if ai==0{goto D
}
bK= *_i32(a,uint32(t)+328)
L=bK
N=ai-1
E:aj= *_i32(a,uint32(L))
ak=base.B2i32(aj==l)
if aj==l{v=ak
goto h
}
if N!=0{L=L+4
N=N-1
goto E
}
v=ak
goto h
D:an=0
goto B
C:bL= *_i32(a,uint32(h))
i=bL
goto c
s:if ap==4{goto F
}
ar=1
bN=Fn11533(m,h,b+104,b+96,ar)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto t
}
bP= *(*int32)(unsafe.Add(a,_consts[7]))
bQ= *_i32(a,uint32(bP)+4)
as=int32(*_u8(a,uint32(h)+8))
if as==10{goto G
}
au=h
av=as
H:switch av&255-2{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
case 4:goto M
case 5:goto N
case 6:goto O
case 7:goto P
case 8,9,13,15:goto Q
case 10:goto R
case 11:goto S
case 12:goto T
case 14:goto U
case 16:goto V
case 17:goto W
default:aw=8793884
}
X:c=aw
b: *_i32(a,uint32(b)+36)=c
*_i32(a,uint32(b)+32)=bQ
Fn11510(m,1,8757232,b+32)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
ab=h
ac=1
ad=0
ae=ar
goto g
F:aq=0
*_i32(a,uint32(b)+104)=aq
cR= *_i64(a,uint32(h))
*_i64(a,uint32(b)+96)=cR
i=aq
goto c
V:aw=8787396
goto X
J:c=8879606
goto b
I:c=8905609
goto b
Q:base.Wasm_trap_unreachable()
for{}
W:c=8524527
goto b
U:c=9023364
goto b
T:c=9017202
goto b
N:c=8423666
goto b
S:c=8952703
goto b
R:c=8952984
goto b
P:c=8987399
goto b
M:c=8850815
goto b
L:c=8524692
goto b
K:c=8482294
goto b
O:bS= *_i32(a,uint32(au))
bT= *_i32(a,uint32(bS)+16)
bU= *_i32(a,uint32(bT)+4)
c=bU+20
goto b
G:at= *_i32(a,uint32(h))
bR=int32(*_u8(a,uint32(at)+16))
au=at+8
av=bR
goto H
Y:aA=2
bX=Fn11526(m,O,b+88,aA)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{ab=O
ac=aA
ad=az
ae=9
goto g
}
w=0
goto d
u:az=1
if ay!=az{goto Y
}
*_i64(a,uint32(b)+88)=0
w=1
goto d
Z:x= *_i32(a,uint32(b)+80)
T= *_i32(a,uint32(x)+4)
if T==0{goto i
}
ch= *_i32(a,uint32(x)+8)
ci= *_i32(a,uint32(x))
aI=ch+ci
cj=int32(*_u8(a,uint32(aI+T-1)))
if cj!=0{goto i
}
y=T-1
aa: *_i32(a,uint32(x)+4)=y
aJ=y-1
ck=int32(*_u8(a,uint32(aJ+aI)))
if ck!=0{goto i
}
if y!=0{y=aJ
goto aa
}
i:z= *_i32(a,uint32(b)+76)
U= *_i32(a,uint32(z)+4)
if U==0{goto j
}
cl= *_i32(a,uint32(z)+8)
cm= *_i32(a,uint32(z))
aK=cl+cm
cn=int32(*_u8(a,uint32(aK+U-1)))
if cn!=0{goto j
}
A=U-1
ab: *_i32(a,uint32(z)+4)=A
aL=A-1
co=int32(*_u8(a,uint32(aL+aK)))
if co!=0{goto j
}
if A!=0{A=aL
goto ab
}
j:if i==0{goto ac
}
ad:cq= *_i32(a,uint32(b)+80)
j= *(*int32)(unsafe.Add(a,_consts[7]))
cr= *_i32(a,uint32(j)+24)
cs= *_i32(a,uint32(j)+16)
n=Fn11462(m,(cr-int32(uint32(cs^-1)>>30)&1)<<4- -64)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
bF=0
*_i64(a,uint32(n)+8)=bF
*_i64(a,uint32(n))=bF
V=n+16
Fn13598(m,V,j)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aM=0
*_i32(a,uint32(V)+24)=aM
B= *_i32(a,uint32(j)+24)
if B==aM{goto k
}
W=n+48
cv=int32(*_u8(a,uint32(j)+19))
if cv&2==0{goto n
}
aN= *_i32(a,uint32(j)+216)
if aN==0{goto n
}
cw= *(*int32)(unsafe.Add(a,_consts[8]))
cx= *_i32(a,uint32(cw+aN))
aO=cx
ae:C= *_i32(a,uint32(aO))
aP=C+B<<4
cy=int32(*_u8(a,uint32(j)))
if cy!=1{goto af
}
aW=B&3
if aW!=0{goto ag
}
a2=W
a3=C
ah:if uint32((B-1)&268435455)<3{goto k
}
d=a2
e=a3
ai:cW= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=cW
cX= *_i64(a,uint32(e))
*_i64(a,uint32(d))=cX
a4=24
cY= *_i64(a,uint32(e+a4))
*_i64(a,uint32(d+a4))=cY
a5=16
cZ= *_i64(a,uint32(e+a5))
*_i64(a,uint32(d+a5))=cZ
a6=40
c0= *_i64(a,uint32(e+a6))
*_i64(a,uint32(d+a6))=c0
a7=32
c1= *_i64(a,uint32(e+a7))
*_i64(a,uint32(d+a7))=c1
a8=48
c2= *_i64(a,uint32(e+a8))
*_i64(a,uint32(d+a8))=c2
a9=56
c3= *_i64(a,uint32(e+a9))
*_i64(a,uint32(d+a9))=c3
ba= -64
bb=e-ba
if bb!=aP{d=d-ba
e=bb
goto ai
}
k: *_i32(a,uint32(n)+4)=0
*_i32(a,uint32(n)+8)=cq
cC= *_i32(a,uint32(b)+76)
k= *(*int32)(unsafe.Add(a,_consts[7]))
cD= *_i32(a,uint32(k)+24)
cE= *_i32(a,uint32(k)+16)
q=Fn11462(m,(cD-int32(uint32(cE^-1)>>30)&1)<<4- -64)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
bG=0
*_i64(a,uint32(q)+8)=bG
*_i64(a,uint32(q))=bG
Y=q+16
Fn13598(m,Y,k)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
bc=0
*_i32(a,uint32(Y)+24)=bc
F= *_i32(a,uint32(k)+24)
if F==bc{goto l
}
Z=q+48
cH=int32(*_u8(a,uint32(k)+19))
if cH&2==0{goto o
}
bd= *_i32(a,uint32(k)+216)
if bd==0{goto o
}
cI= *(*int32)(unsafe.Add(a,_consts[8]))
cJ= *_i32(a,uint32(cI+bd))
be=cJ
aj:G= *_i32(a,uint32(be))
bf=G+F<<4
cK=int32(*_u8(a,uint32(k)))
if cK!=1{goto ak
}
bm=F&3
if bm!=0{goto al
}
bs=Z
bt=G
am:if uint32((F-1)&268435455)<3{goto l
}
f=bs
g=bt
an:c6= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=c6
c7= *_i64(a,uint32(g))
*_i64(a,uint32(f))=c7
bu=24
c8= *_i64(a,uint32(g+bu))
*_i64(a,uint32(f+bu))=c8
bv=16
c9= *_i64(a,uint32(g+bv))
*_i64(a,uint32(f+bv))=c9
bw=40
da= *_i64(a,uint32(g+bw))
*_i64(a,uint32(f+bw))=da
bx=32
db= *_i64(a,uint32(g+bx))
*_i64(a,uint32(f+bx))=db
by=48
dc= *_i64(a,uint32(g+by))
*_i64(a,uint32(f+by))=dc
bz=56
dd= *_i64(a,uint32(g+bz))
*_i64(a,uint32(f+bz))=dd
bA= -64
bB=g-bA
if bB!=bf{f=f-bA
g=bB
goto an
}
l: *_i32(a,uint32(q)+4)=S
*_i32(a,uint32(q)+8)=cC
bC=776
*_i32(a,uint32(b)+64)=bC
*_i32(a,uint32(b)+56)=V
*_i32(a,uint32(b)+48)=bC
*_i32(a,uint32(b)+40)=Y
cO=Fn13259(m,b+56,b+40)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cO
goto f
m:bE= *_i64(a,uint32(b)+88)
if 2147483648<=uint64(bE){goto ao
}
aE=0
*_i32(a,uint32(b)+76)=aE
*_i32(a,uint32(b)+80)=aE
aF= *_i32(a,uint32(l0)+16)
b9= *_i32(a,uint32(aF-8))
ca= *_i32(a,uint32(b)+84)
if w!=0{goto ap
}
S=base.I32_wrap_i64(bE)
aq:cb=Fn1037(m,b9,ca,b+80,b+76,S)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb!=0{goto Z
}
cd= *(*int32)(unsafe.Add(a,_consts[9]))
ce=Fn11991(m,cd,0,8698491,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto e
v:bZ= *_i32(a,uint32(i-8))
*_i32(a,uint32(b)+84)=bZ
aC= *_i32(a,uint32(i-12))
*_i32(a,uint32(b)+108)=aC
Q=aC
goto y
w:b0=Fn1042(m,cT)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(b)+84)=b0
R=0
goto m
x:Fn11511(m,1,9057686,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto e
ao: *_i32(a,uint32(b))=2147483647
Fn11511(m,2,9102204,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto e
ap:aG= *_i32(a,uint32(aF-12))
if uint32(R)<uint32(aG){goto ar
}
aH=R
as:S=aH
goto aq
ar:aH=aG
goto as
ac:Fn1045(m,b+84)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto ad
n:aO=j+32
goto ae
af:o=W
p=C
at:aQ=4
cz= *_i32(a,uint32(p+aQ))
X= *_i32(a,uint32(p))
aR=8
aS= *_i32(a,uint32(p+aR))
*_i32(a,uint32(o+aR))=aS
*_i32(a,uint32(o+aQ))=cz
*_i32(a,uint32(o))=X
if aS&65280!=0{goto au
}
av:aT=12
cB= *_i32(a,uint32(p+aT))
*_i32(a,uint32(o+aT))=cB
aU=16
aV=p+aU
if aV!=aP{o=o+aU
p=aV
goto at
}
goto k
au:cA= *_i32(a,uint32(X))
*_i32(a,uint32(X))=cA+1
goto av
ag:D=W
aX=aW
E=C
aw:cU= *_i64(a,uint32(E)+8)
*_i64(a,uint32(D)+8)=cU
cV= *_i64(a,uint32(E))
*_i64(a,uint32(D))=cV
aY=16
aZ=D+aY
a0=E+aY
a1=aX-1
if a1!=0{D=aZ
aX=a1
E=a0
goto aw
}
a2=aZ
a3=a0
goto ah
o:be=k+32
goto aj
ak:r=Z
s=G
ax:bg=4
cL= *_i32(a,uint32(s+bg))
aa= *_i32(a,uint32(s))
bh=8
bi= *_i32(a,uint32(s+bh))
*_i32(a,uint32(r+bh))=bi
*_i32(a,uint32(r+bg))=cL
*_i32(a,uint32(r))=aa
if bi&65280!=0{goto ay
}
az:bj=12
cN= *_i32(a,uint32(s+bj))
*_i32(a,uint32(r+bj))=cN
bk=16
bl=s+bk
if bl!=bf{r=r+bk
s=bl
goto ax
}
goto l
ay:cM= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=cM+1
goto az
al:H=Z
bn=bm
I=G
aA:c4= *_i64(a,uint32(I)+8)
*_i64(a,uint32(H)+8)=c4
c5= *_i64(a,uint32(I))
*_i64(a,uint32(H))=c5
bo=16
bp=H+bo
bq=I+bo
br=bn-1
if br!=0{H=bp
bn=br
I=bq
goto aA
}
bs=bp
bt=bq
goto am
}
func Fn1080(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,aH,aI,aJ,b,S,G,T,H,k,l,I,aK,aL,U,V int32
var W,u,v,aM,aN,aO,aP,X,Y,aQ,Z,aa,aR,aS,aT,ab int32
var d,aU,aV,aW,aX,aY,aZ,a0,ac,a1,a2,a3,a4,w,a5,a6 int32
var J,x,a7,ad,a8,ae,a9,ba,y,z,bb,af,bc,A,bd,be int32
var ag,bf,bg,ah,bh,bi,j,K,L,bj,bk,bl,bm,bn,bo,ai int32
var N,aj,O,n,o,P,bp,bq,ak,al,am,B,C,br,bs,bt int32
var bu,bv,bw,bx,by,an,bz,bA,bB,bC,D,bD,bE,ao,E,bF int32
var ap,bG,p,bH,bI,bJ,aq,ar,bK,as,at,bL,bM,bN,au,e int32
var bO,bP,q,F,bQ,av,bR,r,bS,bT,bU,aw,ax,bV,ay,az int32
var bW,bX,bY,aA,f,bZ,b0,s,t,h,b1,b2,b3,aB,b4,b5 int32
var b6,b7,b8,b9,ca,cb,cc,cd,aC,aD,ce,aE,aF,cf,cg,ch int32
var aG,g,ci,i int32
var Q,R int64
c=0
aH=m.G0
aI=m.G4
if aH-aI<65536{goto w
}
aJ=m.G0
b=aJ-96
m.G0=b
S=8543976
G=0
T=int32(*_u8(a,uint32(l0)))
if T==G{u=S
v=G
goto j
}
H=l0+1
k=S
l=T
x:I=int32(*_u8(a,uint32(k)))
if I==0{goto y
}
if l==I{goto o
}
aK=Fn37838(m,l)
a=m.M
aL=Fn37838(m,I)
a=m.M
if aK==aL{goto o
}
u=k
v=l
j:aM=Fn37838(m,v)
a=m.M
aN=int32(*_u8(a,uint32(u)))
aO=Fn37838(m,aN)
a=m.M
if aM-aO==0{goto z
}
ai=8544340
N=0
aj=int32(*_u8(a,uint32(l0)))
if aj==N{B=ai
C=N
goto k
}
O=l0+1
n=ai
o=aj
A:P=int32(*_u8(a,uint32(n)))
if P==0{goto B
}
if o==P{goto p
}
bp=Fn37838(m,o)
a=m.M
bq=Fn37838(m,P)
a=m.M
if bp==bq{goto p
}
B=n
C=o
k:br=Fn37838(m,C)
a=m.M
bs=int32(*_u8(a,uint32(B)))
bt=Fn37838(m,bs)
a=m.M
if br-bt!=0{i=c
goto g
}
*_i32(a,uint32(b)+92)=3
if l1==0{goto C
}
bu=int32(*_u8(a,uint32(l1)+8))
switch bu-7{case 0:goto q
case 1:goto D
default:}
aC=int32(*_u8(a,uint32(l1)+8))
if aC==10{goto E
}
aE=l1
aF=aC
F:switch aF&255-2{case 0,1,16:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5:goto K
case 6:goto L
case 7:goto M
case 8,9,13,15:goto N
case 10:goto O
case 11:goto P
case 12:goto Q
case 14:goto R
case 17:goto S
default:aG=8793884
}
T:g=aG
b: *_i32(a,uint32(b)+16)=g
Fn10898(m,8738827,2,8753737,b+16)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
f:i=0
g:m.G0=b+96
return i
w:base.Wasm_trap_unreachable()
for{}
U:u=V
v=G
goto j
y:u=k
v=l
goto j
o:U=1
V=k+U
W=int32(*_u8(a,uint32(H)))
if W!=0{H=H+U
k=V
l=W
goto x
}
goto U
z: *_i32(a,uint32(b)+92)=3
if l1==0{A=c
goto h
}
aP=int32(*_u8(a,uint32(l1)+8))
switch aP-2{case 0:A=c
goto h
case 1:goto r
default:case 5:goto s
case 6:goto V
}
X=int32(*_u8(a,uint32(l1)+8))
if X==10{goto W
}
Z=l1
aa=X
X:switch aa&255-2{case 0,1,16:goto Y
case 2:goto Z
case 3:goto aa
case 4:goto ab
case 5:goto ac
case 6:goto ad
case 7:goto ae
case 8,9,13,15:goto af
case 10:goto ag
case 11:goto ah
case 12:goto ai
case 14:goto aj
case 17:goto ak
default:ab=8793884
}
al:d=ab
c: *_i32(a,uint32(b))=d
Fn10898(m,8738827,2,8755396,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto f
l:bj=0
*_u8(a,uint32(j)+66)=uint8(bj)
bk=int32(*_u8(a,uint32(j)+65))
bl=bk&252|(K|L)
*_u8(a,uint32(j)+65)=uint8(bl)
bm= *_i32(a,uint32(b)+92)
bn=Fn11127(m,10391996,j,l2,1,bm)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
i=bn
goto g
t:bf=Fn13668(m,ag)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf&1!=0{goto am
}
ah=0
an:bh=Fn1081(m,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
j=bh
K=y
L=ah
goto l
h:bd=Fn1081(m,l2)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
j=bd
K=A
L=c
goto l
m:a5=Fn11128(m,l1,b+92)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5== -1{goto f
}
J=0
x=Fn13251(m,w,9039757,12)
a=m.M
if x==J{y=J
goto u
}
a7=int32(*_u8(a,uint32(x)+8))
if a7==12{goto ao
}
ae=x
ap:a9=Fn13668(m,ae)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
y=a9
u:z=Fn13251(m,w,8795776,5)
a=m.M
if z!=0{goto aq
}
ar:A=y
goto h
as:ac= *_i32(a,uint32(l1))
a1= *_i32(a,uint32(ac)+20)
a2= *_i32(a,uint32(a1)+56)
a3=m.T0[a2].(func(*base.Module,int32)int32)(m,ac)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
w=a3
goto m
s:a0= *_i32(a,uint32(l1))
w=a0
goto m
r:aY=Fn1081(m,l2)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
j=aY
K=c
L=2
goto l
V:Fn10898(m,8738827,8192,9078434,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[2]))
if aW!=0{i=c
goto g
}
aX=int32(*_u8(a,uint32(l1)+8))
switch aX-2{case 0:A=c
goto h
case 1:goto r
default:w=c
goto m
case 5:goto s
case 6:goto as
}
Y:ab=8787396
goto al
af:base.Wasm_trap_unreachable()
for{}
ak:d=8524527
goto c
aj:d=9023364
goto c
ai:d=9017202
goto c
ac:d=8423666
goto c
ah:d=8952703
goto c
ag:d=8952984
goto c
ae:d=8987399
goto c
ab:d=8850815
goto c
aa:d=8524692
goto c
Z:d=8482294
goto c
ad:aR= *_i32(a,uint32(Z))
aS= *_i32(a,uint32(aR)+16)
aT= *_i32(a,uint32(aS)+4)
d=aT+20
goto c
W:Y= *_i32(a,uint32(l1))
aQ=int32(*_u8(a,uint32(Y)+16))
Z=Y+8
aa=aQ
goto X
a:return 0
ao:ad= *_i32(a,uint32(x))
a8=int32(*_u8(a,uint32(ad)+8))
if a8==0{y=J
goto u
}
ae=ad
goto ap
aq:bb=int32(*_u8(a,uint32(z)+8))
if bb!=12{ag=z
goto t
}
af= *_i32(a,uint32(z))
bc=int32(*_u8(a,uint32(af)+8))
if bc!=0{ag=af
goto t
}
goto ar
am:ah=2
goto an
at:B=al
C=N
goto k
B:B=n
C=o
goto k
p:ak=1
al=n+ak
am=int32(*_u8(a,uint32(O)))
if am!=0{O=O+ak
n=al
o=am
goto A
}
goto at
i:h=Fn1081(m,l2)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(h)+72)=t
*_i32(a,uint32(h)+68)=s
b2=Fn15057(m,h,s,t)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2!=0{goto au
}
b9=int32(*_u8(a,uint32(h)+65))
ca=b9|4
*_u8(a,uint32(h)+65)=uint8(ca)
cb= *_i32(a,uint32(b)+92)
cc=Fn11127(m,10392012,h,l2,1,cb)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
i=cc
goto g
C:s=4
t=c
goto i
n:bD=Fn11128(m,l1,b+92)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD== -1{goto f
}
ao=4
E=Fn13251(m,D,8572928,6)
a=m.M
if E==0{q=ao
goto v
}
bF=int32(*_u8(a,uint32(E)+8))
if bF==12{goto av
}
p=E
aw:bH=0
*_u8(a,uint32(b)+91)=uint8(bH)
Q=Fn13638(m,p,b+91)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=int32(*_u8(a,uint32(b)+91))
if bJ==1{goto ax
}
if uint64(Q-10)<=18446744073709551606{goto ay
}
q=base.I32_wrap_i64(Q)
v:F=Fn13251(m,D,8806241,4)
a=m.M
if F==0{s=q
t=c
goto i
}
bQ=int32(*_u8(a,uint32(F)+8))
if bQ==12{goto az
}
r=F
aA:bS=0
*_u8(a,uint32(b)+91)=uint8(bS)
R=Fn13638(m,r,b+91)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=int32(*_u8(a,uint32(b)+91))
if bU==1{goto aB
}
if 251<=uint64(R){goto aC
}
s=q
t=base.I32_wrap_i64(R)
goto i
aD:an= *_i32(a,uint32(l1))
bz= *_i32(a,uint32(an)+20)
bA= *_i32(a,uint32(bz)+56)
bB=m.T0[bA].(func(*base.Module,int32)int32)(m,an)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
D=bB
goto n
q:by= *_i32(a,uint32(l1))
D=by
goto n
D:Fn10898(m,8738827,8192,9078547,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[2]))
if bw!=0{i=c
goto g
}
bx=int32(*_u8(a,uint32(l1)+8))
switch bx-7{case 0:goto q
case 1:goto aD
default:D=0
goto n
}
av:ap= *_i32(a,uint32(E))
bG=int32(*_u8(a,uint32(ap)+8))
if bG==0{q=ao
goto v
}
p=ap
goto aw
ax:aq=int32(*_u8(a,uint32(p)+8))
if aq==10{goto aE
}
as=p
at=aq
aF:switch at&255-2{case 0,1,16:goto aG
case 2:goto aH
case 3:goto aI
case 4:goto aJ
case 5:goto aK
case 6:goto aL
case 7:goto aM
case 8,9,13,15:goto aN
case 10:goto aO
case 11:goto aP
case 12:goto aQ
case 14:goto aR
case 17:goto aS
default:au=8793884
}
aT:e=au
d: *_i32(a,uint32(b)+64)=e
Fn10898(m,8738827,2,8752762,b- -64)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
i=c
goto g
aG:au=8787396
goto aT
aN:base.Wasm_trap_unreachable()
for{}
aS:e=8524527
goto d
aR:e=9023364
goto d
aQ:e=9017202
goto d
aK:e=8423666
goto d
aP:e=8952703
goto d
aO:e=8952984
goto d
aM:e=8987399
goto d
aJ:e=8850815
goto d
aI:e=8524692
goto d
aH:e=8482294
goto d
aL:bL= *_i32(a,uint32(as))
bM= *_i32(a,uint32(bL)+16)
bN= *_i32(a,uint32(bM)+4)
e=bN+20
goto d
aE:ar= *_i32(a,uint32(p))
bK=int32(*_u8(a,uint32(ar)+16))
as=ar+8
at=bK
goto aF
ay: *_i64(a,uint32(b)+80)=Q
Fn10898(m,8738827,2,8758398,b+80)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto f
az:av= *_i32(a,uint32(F))
bR=int32(*_u8(a,uint32(av)+8))
if bR==0{s=q
t=c
goto i
}
r=av
goto aA
aB:aw=int32(*_u8(a,uint32(r)+8))
if aw==10{goto aU
}
ay=r
az=aw
aV:switch az&255-2{case 0,1,16:goto aW
case 2:goto aX
case 3:goto aY
case 4:goto aZ
case 5:goto a0
case 6:goto a1
case 7:goto a2
case 8,9,13,15:goto a3
case 10:goto a4
case 11:goto a5
case 12:goto a6
case 14:goto a7
case 17:goto a8
default:aA=8793884
}
a9:f=aA
e: *_i32(a,uint32(b)+32)=f
Fn10898(m,8738827,2,8752819,b+32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto f
aW:aA=8787396
goto a9
a3:base.Wasm_trap_unreachable()
for{}
a8:f=8524527
goto e
a7:f=9023364
goto e
a6:f=9017202
goto e
a0:f=8423666
goto e
a5:f=8952703
goto e
a4:f=8952984
goto e
a2:f=8987399
goto e
aZ:f=8850815
goto e
aY:f=8524692
goto e
aX:f=8482294
goto e
a1:bW= *_i32(a,uint32(ay))
bX= *_i32(a,uint32(bW)+16)
bY= *_i32(a,uint32(bX)+4)
f=bY+20
goto e
aU:ax= *_i32(a,uint32(r))
bV=int32(*_u8(a,uint32(ax)+16))
ay=ax+8
az=bV
goto aV
aC: *_i64(a,uint32(b)+48)=R
Fn10898(m,8738827,2,8758463,b+48)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto f
au:aB= *_i32(a,uint32(h))
if l2!=0{goto ba
}
Fn11415(m,aB)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(h)+16)
Fn11415(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn11415(m,h)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto f
ba:Fn38023(m,aB)
a=m.M
b4= *_i32(a,uint32(h)+16)
Fn38023(m,b4)
a=m.M
Fn38023(m,h)
a=m.M
goto f
G:aG=8787396
goto T
N:base.Wasm_trap_unreachable()
for{}
S:g=8524527
goto b
R:g=9023364
goto b
Q:g=9017202
goto b
K:g=8423666
goto b
P:g=8952703
goto b
O:g=8952984
goto b
M:g=8987399
goto b
J:g=8850815
goto b
I:g=8524692
goto b
H:g=8482294
goto b
L:cf= *_i32(a,uint32(aE))
cg= *_i32(a,uint32(cf)+16)
ch= *_i32(a,uint32(cg)+4)
g=ch+20
goto b
E:aD= *_i32(a,uint32(l1))
ce=int32(*_u8(a,uint32(aD)+16))
aE=aD+8
aF=ce
goto F
}
func Fn1287(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var at,b,F,au,G,H,e,I,J,av,aw,ax,ay,j,n,K int32
var L,N,O,P,o,Q,R,az,S,T,U,k,aA,aB,aC,V int32
var p,q,aD,f,aE,aF,W,X,aG,aH,aI,Y,Z,aJ,aa,aK int32
var aL,ab,ac,ad,aM,aN,aO,ae,r,s,aP,g,aQ,aR,af,ag int32
var aS,t,aT,aU,ah,aV,ai,aW,aj,aX,aY,aZ,a0,a1,a2,ak int32
var u,v,a3,h,a4,a5,al,a6,a7,a8,l,w,x,a9,ba,bb int32
var am,d,y,z,bc,i,bd,be,an,A,B,C,ao,ap,aq,D int32
var ar,E,as,bf,bg,bh,bi,c int32
var bj,bk int64
at=m.G0
b=at-48
m.G0=b
F= *_i32(a,uint32(l0)+4)
if F!=0{goto o
}
if l2==0{goto p
}
G=l2&3
H=5381
if 4<=uint32(l2){goto q
}
O=l1
P=H
r:o=O
Q=P
R=G
s:az=int32(*_u8(a,uint32(o)))
S=az^Q*33
T=1
U=R-T
if U!=0{o=o+T
Q=S
R=U
goto s
}
k=S
d: *_i32(a,uint32(b))=k
aA= *_i32(a,uint32(l0))
aB=Fn11225(m,aA,base.I64_extend_i32_u(k<<3&2040),0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if aB== -1{goto e
}
V=8
p=V
q=b+V
f:aD= *_i32(a,uint32(l0))
f=Fn11211(m,aD,q,p)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if f== -1{goto t
}
u:W= -1
if f==W{c=W
goto a
}
if f==0{goto e
}
X=p-f
if X!=0{p=X
q=f+q
goto f
}
aG= *_i32(a,uint32(b+12))
*_i32(a,uint32(l0+20))=aG
aH= *_i32(a,uint32(l0)+20)
if aH==0{goto v
}
aI= *_i32(a,uint32(b+8))
*_i32(a,uint32(l0+16))=aI
Y= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+8)=Y
Z= *_i32(a,uint32(l0)+20)
aJ=base.I32_rem_u_s(int32(uint32(Y)>>8),Z)
aa=aJ<<3
*_i32(a,uint32(b))=aa
aK= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+12)=aK+aa
aL= *_i32(a,uint32(l0)+4)
ab=aL
ac=Z
w:if uint32(ac)<=uint32(ab){goto x
}
ad=b+12
y:aM= *_i32(a,uint32(l0))
bj=int64(*_u32(a,uint32(l0)+12))
aN=Fn11225(m,aM,bj,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if aN== -1{goto g
}
ae=8
r=ae
s=b+ae
h:aP= *_i32(a,uint32(l0))
g=Fn11211(m,aP,s,r)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if g== -1{goto z
}
A:af= -1
if g==af{c=af
goto a
}
if g==0{goto g
}
ag=r-g
if ag!=0{r=ag
s=g+s
goto h
}
aS= *_i32(a,uint32(ad))
*_i32(a,uint32(b+4))=aS
t=0
aT= *_i32(a,uint32(b)+4)
if aT==t{c=t
goto a
}
aU= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aU+1
ah= *_i32(a,uint32(l0)+16)
aV= *_i32(a,uint32(l0)+12)
ai=aV+8
aW= *_i32(a,uint32(l0)+20)
if ai==ah+aW<<3{goto B
}
aj=ai
C: *_i32(a,uint32(l0)+12)=aj
aX= *_i32(a,uint32(b+8))
*_i32(a,uint32(b))=aX
aY= *_i32(a,uint32(b))
aZ= *_i32(a,uint32(l0)+8)
if aY!=aZ{goto c
}
a0= *_i32(a,uint32(l0))
bk=int64(*_u32(a,uint32(b)+4))
a1=Fn11225(m,a0,bk,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if a1== -1{goto i
}
ak=8
u=ak
v=b+ak
j:a3= *_i32(a,uint32(l0))
h=Fn11211(m,a3,v,u)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if h== -1{goto D
}
E:if h== -1{goto F
}
if h==0{goto i
}
al=u-h
if al!=0{u=al
v=h+v
goto j
}
a6= *_i32(a,uint32(b+8))
*_i32(a,uint32(b))=a6
a7= *_i32(a,uint32(b))
if a7!=l2{goto c
}
if l2!=0{goto G
}
H:bf= *_i32(a,uint32(ad))
*_i32(a,uint32(l0+28))=bf
bg= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+24)=l2+bg+8
c=1
a:m.G0=b+48
return c
i: *(*int32)(unsafe.Add(a,_consts[10]))=65
c= -1
goto a
g: *(*int32)(unsafe.Add(a,_consts[10]))=65
c= -1
goto a
e: *(*int32)(unsafe.Add(a,_consts[10]))=65
c= -1
goto a
o:au= *_i32(a,uint32(l0)+20)
ab=F
ac=au
goto w
p:k=5381
goto d
q:e=l1
I=H
J=l2& -4
I:av=int32(*_u8(a,uint32(e+3)))
aw=int32(*_u8(a,uint32(e+2)))
ax=int32(*_u8(a,uint32(e+1)))
ay=int32(*_u8(a,uint32(e)))
j=33
n=av^(aw^(ax^(ay^I*j)*j)*j)*j
K=4
L=e+K
N=J-K
if N!=0{e=L
I=n
J=N
goto I
}
if G==0{k=n
goto d
}
O=L
P=n
goto r
b:return 0
t:aF= *(*int32)(unsafe.Add(a,_consts[10]))
if aF==27{goto f
}
goto u
v:c=0
goto a
x:c=0
goto a
J:c=t
goto a
z:aR= *(*int32)(unsafe.Add(a,_consts[10]))
if aR==27{goto h
}
goto A
B:aj=ah
goto C
c:bh= *_i32(a,uint32(l0)+4)
bi= *_i32(a,uint32(l0)+20)
if uint32(bh)<uint32(bi){goto y
}
goto J
D:a5= *(*int32)(unsafe.Add(a,_consts[10]))
if a5==27{goto j
}
goto E
F:c= -1
goto a
k:c= -1
goto a
l: *(*int32)(unsafe.Add(a,_consts[10]))=65
goto k
G:a8= *_i32(a,uint32(b)+4)
l=l2
w=a8+8
x=l1
K:a9= *_i32(a,uint32(l0))
ba=Fn11225(m,a9,base.I64_extend_i32_u(w),0)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
if ba== -1{goto l
}
am=32
if uint32(am)<=uint32(l){goto L
}
d=l
M:y=b+16
z=d
m:bc= *_i32(a,uint32(l0))
i=Fn11211(m,bc,y,z)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
if i== -1{goto N
}
O:if i== -1{goto k
}
if i==0{goto l
}
an=z-i
if an!=0{y=i+y
z=an
goto m
}
A=0
if d==A{E=A
goto n
}
B=b+16
C=x
ao=d
P:ap=int32(*_u8(a,uint32(B)))
aq=int32(*_u8(a,uint32(C)))
if ap==aq{goto Q
}
E=ap-aq
n:if E!=0{goto c
}
as=l-d
if as!=0{l=as
w=d+w
x=d+x
goto K
}
goto H
L:d=am
goto M
N:be= *(*int32)(unsafe.Add(a,_consts[10]))
if be==27{goto m
}
goto O
Q:D=1
ar=ao-D
if ar!=0{B=B+D
C=C+D
ao=ar
goto P
}
E=A
goto n
}
func Fn2422(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,b,S,c,n,o,T,U,V,W,p,X,q,Y,Z,aa int32
var ab,ac,r,s,t,u,ad,ae,af,v,w,e,x,f,y,z int32
var A,g,h,B,i,k,ag,ah,C,D,E,ai,F,aj,G,ak int32
var H,al,am,an,ao,ap,I,J,K,L,aq,ar,as,N,O,P int32
var l,Q,j,at,au,av,aw,ax,ay,az,aA,aB,aC,d int32
R=m.G0
b=R-4160
m.G0=b
if l0==0{goto h
}
if l1==0{goto i
}
S= *_i32(a,uint32(l0)+uint32(_consts[11]))
if S==2{goto c
}
c=0
*_i32(a,uint32(l0)+uint32(_consts[11]))=c
n=128
*_i32(a,uint32(b)+60)=n
o=l0+4272
base.MemoryFill(m,o,c,n)
T= *_i32(a,uint32(l0))
U=Fn14028(m,T,o,b+60)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if U<0{d=c
goto a
}
W=int32(*_u16(a,uint32(l0)+uint32(_consts[12])))
if W!=2{goto f
}
*_i32(a,uint32(b)+48)=9178380
p=Fn11086(m,b- -64,4096,9834883,b+48)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
q=0
*_i32(a,uint32(l0)+uint32(_consts[13]))=q
*_u8(a,uint32(l0)+148)=uint8(q)
Y= *_i32(a,uint32(l0))
Z=Fn2414(m,l0,Y,b- -64,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z!=p{d=c
goto a
}
*_i32(a,uint32(l0)+144)=0
ab=Fn2408(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if ab==0{d=c
goto a
}
r=l0+148
j:s=int32(*_u8(a,uint32(r)))
if 9<uint32((s-48)&255){goto d
}
t=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((t-48)&255){goto d
}
u=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((u-48)&255){goto d
}
ad=int32(*_u8(a,uint32(l0)+151))
if ad==32{goto k
}
d:ae=Fn2408(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae!=0{goto j
}
d=c
a:m.G0=b+4160
return d
h:d=0
goto a
c:d=1
goto a
i: *_i32(a,uint32(l0)+uint32(_consts[11]))=0
goto c
b:return 0
f: *_i32(a,uint32(b)+32)=9178446
G=Fn11086(m,b- -64,4096,9834883,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
H=0
*_i32(a,uint32(l0)+uint32(_consts[13]))=H
*_u8(a,uint32(l0)+148)=uint8(H)
al= *_i32(a,uint32(l0))
am=Fn2414(m,l0,al,b- -64,G)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am!=G{d=c
goto a
}
*_i32(a,uint32(l0)+144)=0
ao=Fn2408(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if ao==0{d=c
goto a
}
I=l0+148
l:J=int32(*_u8(a,uint32(I)))
if 9<uint32((J-48)&255){goto e
}
K=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((K-48)&255){goto e
}
L=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((L-48)&255){goto e
}
aq=int32(*_u8(a,uint32(l0)+151))
if aq==32{goto m
}
e:ar=Fn2408(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar!=0{goto l
}
d=c
goto a
k:v=s*100+t*10+u-5328
*_i32(a,uint32(l0)+144)=v
base.MemoryCopy(m,r,l0+152,int32(4092))
w= *_i32(a,uint32(l0)+uint32(_consts[13]))
if w!=0{goto n
}
o:if v!=229{goto f
}
e=l0+149
p:x=int32(*_u8(a,uint32(e-1)))
if x==0{d=c
goto a
}
if x!=40{goto q
}
f=int32(*_u8(a,uint32(e)))
if f==0{goto r
}
y=e
z=0
A=f
s:g=z+base.B2i32(A&255==f)
h=y+1
B=int32(*_u8(a,uint32(h)))
if B==0{i=h
k=g
goto g
}
if uint32(g)<3{y=h
z=g
A=B
goto s
}
i=h
k=g
g: *_i32(a,uint32(b)+60)=k
ag=Fn37980(m,i,b+56,10)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
C=65535
D=ag&C
E=8
ai=(D<<(uint(E)%32)|int32(uint32(D)>>(uint(E)%32)))&C
*_u16(a,uint32(l0)+uint32(_consts[14]))=uint16(ai)
F= *_i32(a,uint32(b)+56)
if i==F{d=c
goto a
}
aj=int32(*_u8(a,uint32(F)))
if aj!=f{d=c
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[11]))=2
goto c
n: *_i32(a,uint32(l0)+uint32(_consts[13]))=w-4
goto o
q:e=e+1
goto p
r:i=e
k=0
goto g
m:N=J*100+K*10+L-5328
*_i32(a,uint32(l0)+144)=N
base.MemoryCopy(m,I,l0+152,int32(4092))
O= *_i32(a,uint32(l0)+uint32(_consts[13]))
if O!=0{goto t
}
u:if N!=227{d=c
goto a
}
P=l0+147
v:l=P+1
Q=int32(*_u8(a,uint32(l)))
if Q!=0{goto w
}
x: *_i32(a,uint32(b+20))=b+84
*_i32(a,uint32(b+16))=b+80
j=b- -64
*_i32(a,uint32(b)+12)=j|12
*_i32(a,uint32(b)+8)=j|8
*_i32(a,uint32(b)+4)=j|4
*_i32(a,uint32(b))=j
at=Fn37960(m,l,8442308,b)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at!=6{d=c
goto a
}
av=int32(*_u8(a,uint32(b)+80))
aw=int32(*_u16(a,uint32(b)+84))
ax=av|aw<<8
ay= *_i32(a,uint32(l0)+uint32(_consts[15]))
if ay!=0{goto y
}
z: *_i32(a,uint32(l0)+uint32(_consts[11]))=2
*_u16(a,uint32(l0)+uint32(_consts[14]))=uint16(ax)
goto c
t: *_i32(a,uint32(l0)+uint32(_consts[13]))=O-4
goto u
w:if uint32((Q-58)&255)<246{P=l
goto v
}
goto x
y:az= *_i32(a,uint32(b)+72)
aA=int32(*_u8(a,uint32(b)+64))
aB= *_i32(a,uint32(b)+68)
aC= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l0)+uint32(_consts[16]))=az<<16&16711680|(aA|aB<<8&65280)|aC<<24
goto z
}
func Fn3563(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,az,u,aA,R,aB,E,aC,aD,S,T,aE,F,G,aF,aG int32
var U,V,aH,H,v,aI,i,W,aJ,z,A,X,Y,Z,aa,aK int32
var d,f,aL,n,aM,ab,r,aN,aO,aP,aQ,aR,j,aS,aT,ac int32
var aU,aV,ad,aW,ae,af,aX,h,aY,o,aZ,ag,s,a0,a1,a2 int32
var a3,a4,k,B,a5,a6,a7,w,a8,a9,C,ba,bb,ah,bc,ai int32
var bd,aj,I,be,J,ak,bf,al,bg,bh,am,bi,b,bj,c,bk int32
var p,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,q int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,an,D int32
var K,L,N,ao,t,bN,bO,bP,bQ,O,bR,bS,bT,bU,x,ap int32
var aq,e,bV,bW,bX,bY,bZ,b0,b1,b2,ar,l,b3,y,b4,b5 int32
var b6,as,at,au,av,aw,ax,ay,b7 int32
var b8,b9,P,Q int64
_,_,_,_=bN,bP,bR,bT
g=0
az=m.G0
u=az-16
m.G0=u
Fn3096(m,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
R= *_i32(a,uint32(l0)+28)
if R&-2!=2{goto p
}
E=l0+48
aC=int32(*_u8(a,uint32(l0)+56))
if aC==6{goto q
}
S=1
T=Fn11520(m,E,S)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if T==0{at=S
au=E
goto i
}
F=T
r:G=l0- -64
aF=int32(*_u8(a,uint32(l0)+72))
if aF==6{goto s
}
U=2
V=Fn11520(m,G,U)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if V==0{at=U
au=G
goto i
}
H=V
t:v= *_i32(a,uint32(l0)+16)
Fn3096(m,v-16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
i= *_i32(a,uint32(v-8))
if i==0{goto u
}
z= *_i32(a,uint32(F)+16)
if 0<=z{goto v
}
w:X=15
*_i32(a,uint32(v-12))=X
aq=X
x: *(*int32)(unsafe.Add(a,_consts[17]))=aq
e= *_i32(a,uint32(v-12))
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
ar=9160398
G:l=ar
b: *_i32(a,uint32(u)+4)=l
*_i32(a,uint32(u))=e
Fn10898(m,0,2,8634750,u)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
g:m.G0=u+16
return
a:return
j:Fn11503(m,ay,aw,0,av,ax)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto g
p:Fn11502(m,2,3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
av=g
aw=g
ax=g
ay=1
goto j
i:av=4
aw=at
ax=au
ay=9
goto j
q:aD= *_i32(a,uint32(E))
F=aD
goto r
s:aG= *_i32(a,uint32(G))
H=aG
goto t
u:W=0
Fn13876(m,W,8664634,W)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto g
H:if R==2{goto k
}
y= *_i32(a,uint32(l0)+80)
b4= *_i32(a,uint32(y)+24)
if b4!=0{goto I
}
Fn13804(m,y+8)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(y)+16)=4
*_i64(a,uint32(y)+8)=base.I64_extend_i32_s(x)
k:if x!=0{goto J
}
as=2
K: *_i32(a,uint32(l1)+8)=as
goto g
L:Y=20
Z=F+Y
aa=H+Y
aK=m.G0
d=aK-160
m.G0=d
f=v-12
aL= *_i32(a,uint32(f))
if aL<=0{goto M
}
h:aS= *_i32(a,uint32(f))
if 0<aS{x=g
goto l
}
if base.B2i32(-2<A)&base.B2i32(-1<=z)==0{goto N
}
if z<0{goto O
}
ac=z
P: *_i32(a,uint32(d)+92)=ac
*_i32(a,uint32(d)+88)=Z
b8= *_i64(a,uint32(d)+88)
*_i64(a,uint32(d)+8)=b8
Fn35523(m,d+96,d+8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if A<0{goto Q
}
ad=A
R: *_i32(a,uint32(d)+20)=ad
*_i32(a,uint32(d)+16)=aa
b9= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d))=b9
Fn35523(m,d+24,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ae=d+96
af=d+24
aX=m.G0
h=aX-192
m.G0=h
aY= *_i32(a,uint32(f))
if aY<=0{goto S
}
T:B=0
m:a5= *_i32(a,uint32(f))
if 0<a5{O=g
goto n
}
a6=int32(*_u8(a,uint32(B)+8))
if a6&7==0{goto U
}
a7=2
*_u16(a,uint32(h)+132)=uint16(a7)
*_i32(a,uint32(h)+128)=26254004
w=Fn33902(m,i,ae,h+128,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=2
*_u16(a,uint32(h)+68)=uint16(a9)
*_i32(a,uint32(h)+64)=26254004
C=Fn33902(m,i,af,h- -64,f)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(f))
if 0<bb{t=g
goto f
}
ah=int32(*_u16(a,uint32(h)+132))
if ah&1!=0{goto V
}
ai=int32(*_u16(a,uint32(h)+68))
if ai&1!=0{t=g
goto f
}
bd= *_i32(a,uint32(w)+8)
aj=base.I32_extend16_s(ah)
if aj<0{goto W
}
I=aj>>5
X:be= *_i32(a,uint32(C)+8)
J=base.I32_extend16_s(ai)
if J<0{goto Y
}
ak=J>>5
Z:if I!=ak{t=g
goto f
}
bf= *_i32(a,uint32(C)+16)
if J&2!=0{goto aa
}
al=bf
ab:bg= *_i32(a,uint32(w)+16)
bh=int32(*_u16(a,uint32(w)+4))
if bh&2!=0{goto ac
}
am=bg
ad:bi=Fn37983(m,am,al,I<<1)
a=m.M
if base.B2i32(bi==0)==0{t=g
goto f
}
ae:b=h+36
*_i32(a,uint32(b)+24)=0
P=0
*_i64(a,uint32(b)+16)=P
*_i64(a,uint32(b)+8)=P
*_i64(a,uint32(b))=P
Fn33912(m,ae,b,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=h+8
*_i32(a,uint32(c)+24)=0
Q=0
*_i64(a,uint32(c)+16)=Q
*_i64(a,uint32(c)+8)=Q
*_i64(a,uint32(c))=Q
Fn33912(m,af,c,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
p=1
bl= *_i32(a,uint32(c))
bm= *_i32(a,uint32(b))
if bl&bm!=0{q=p
goto e
}
bn= *_i32(a,uint32(c)+4)
bo= *_i32(a,uint32(b)+4)
if bn&bo!=0{q=p
goto e
}
bp= *_i32(a,uint32(c)+8)
bq= *_i32(a,uint32(b)+8)
if bp&bq!=0{q=p
goto e
}
br= *_i32(a,uint32(c)+12)
bs= *_i32(a,uint32(b)+12)
if br&bs!=0{q=p
goto e
}
bt= *_i32(a,uint32(c)+16)
bu= *_i32(a,uint32(b)+16)
if bt&bu!=0{q=p
goto e
}
bv= *_i32(a,uint32(c)+20)
bw= *_i32(a,uint32(b)+20)
if bv&bw!=0{q=p
goto e
}
bx= *_i32(a,uint32(c)+24)
by= *_i32(a,uint32(b)+24)
q=base.B2i32(bx&by!=0)
e:if q!=0{D=p
goto o
}
bz= *_i32(a,uint32(b)+24)
bA= *_i32(a,uint32(b)+20)
bB= *_i32(a,uint32(b)+16)
bC= *_i32(a,uint32(b)+12)
bD= *_i32(a,uint32(b)+8)
bE= *_i32(a,uint32(b))
bF= *_i32(a,uint32(b)+4)
if bz|(bA|(bB|(bC|(bD|(bE|bF)))))==0{D=2
goto o
}
bG= *_i32(a,uint32(c)+24)
bH= *_i32(a,uint32(c)+20)
bI= *_i32(a,uint32(c)+16)
bJ= *_i32(a,uint32(c)+12)
bK= *_i32(a,uint32(c)+8)
bL= *_i32(a,uint32(c))
bM= *_i32(a,uint32(c)+4)
if bG|(bH|(bI|(bJ|(bK|(bL|bM)))))==0{goto af
}
an=6
ag:D=an
o:K= *_i32(a,uint32(B)+8)
if K&1!=0{goto ah
}
L=D&6
ai:if K&2!=0{goto aj
}
N=L&5
ak:if K&4!=0{goto al
}
ao=N&3
am:t=ao
f:bN=Fn35521(m,C)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn35521(m,w)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
O=t
n:m.G0=h+192
bR=Fn35521(m,d+24)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn35521(m,d+96)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
x=O
l:m.G0=d+160
ap= *_i32(a,uint32(f))
if ap<=0{goto H
}
aq=ap
goto x
v:A= *_i32(a,uint32(H)+16)
if 0<=A{goto L
}
goto w
M:if i==0{goto an
}
n=3
aM= *_i32(a,uint32(i)+4)
if aM!=944111087{j=n
goto c
}
ab= *_i32(a,uint32(i)+12)
if ab==0{goto h
}
r= *_i32(a,uint32(ab))
if r==0{j=n
goto c
}
aN= *_i32(a,uint32(r))
if aN!=944111087{j=n
goto c
}
aO=int32(*_u8(a,uint32(r)+4))
if aO!=2{j=n
goto c
}
aP=int32(*_u8(a,uint32(r)+5))
if aP!=0{j=n
goto c
}
aQ=int32(*_u8(a,uint32(r)+6))
if aQ!=0{j=n
goto c
}
aR=int32(*_u8(a,uint32(r)+7))
if aR==0{goto h
}
j=n
c: *_i32(a,uint32(f))=j
goto h
an:j=1
goto c
N: *_i32(a,uint32(f))=1
x=g
goto l
O:aT=Fn37997(m,Z)
a=m.M
ac=aT
goto P
Q:aV=Fn37997(m,aa)
a=m.M
ad=aV
goto R
S:if i==0{goto ao
}
o=3
aZ= *_i32(a,uint32(i)+4)
if aZ!=944111087{k=o
goto d
}
ag= *_i32(a,uint32(i)+12)
if ag==0{B=i
goto m
}
s= *_i32(a,uint32(ag))
if s==0{k=o
goto d
}
a0= *_i32(a,uint32(s))
if a0!=944111087{k=o
goto d
}
a1=int32(*_u8(a,uint32(s)+4))
if a1!=2{k=o
goto d
}
a2=int32(*_u8(a,uint32(s)+5))
if a2!=0{k=o
goto d
}
a3=int32(*_u8(a,uint32(s)+6))
if a3!=0{k=o
goto d
}
a4=int32(*_u8(a,uint32(s)+7))
if a4==0{B=i
goto m
}
k=o
d: *_i32(a,uint32(f))=k
goto T
ao:k=1
goto d
U: *_i32(a,uint32(f))=27
O=g
goto n
V:bc=int32(*_u16(a,uint32(h)+68))
if bc&1!=0{goto ae
}
t=g
goto f
W:I=bd
goto X
Y:ak=be
goto Z
aa:al=C+6
goto ab
ac:am=w+6
goto ad
af:an=2
goto ag
ah:L=D
goto ai
aj:N=L
goto ak
al:ao=N
goto am
y:bV= *_i32(a,uint32(e<<2)+uint32(_consts[18]))
l=bV
goto b
z:bW= *_i32(a,uint32(e<<2)+uint32(_consts[19]))
l=bW
goto b
A:bX= *_i32(a,uint32(e<<2)+uint32(_consts[20]))
l=bX
goto b
B:bY= *_i32(a,uint32(e<<2)+uint32(_consts[21]))
l=bY
goto b
C:bZ= *_i32(a,uint32(e<<2)+uint32(_consts[22]))
l=bZ
goto b
D:b0= *_i32(a,uint32(e<<2)+uint32(_consts[23]))
l=b0
goto b
E:b1= *_i32(a,uint32(e<<2)+uint32(_consts[24]))
l=b1
goto b
F:b2= *_i32(a,uint32(e<<2)+uint32(_consts[25]))
ar=b2
goto G
I:Fn11616(m,y,base.I64_extend_i32_s(x))
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto k
J:as=3
goto K
}
func Fn3845(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,p,D,E,V,W,X,e,q,h,Y,Z,r,c,aa,ab int32
var s,i,t,ac,F,ad,ae,af,G,ag,ah,u,ai,aj,ak,H int32
var al,am,an,ao,ap,j,v,aq,ar,as,at,k,au,av,aw,ax int32
var ay,az,aA,aB,l,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO,I,aP,aQ,aR,aS,J,aT,aU,aV,K,L,aW,aX,aY int32
var aZ,g,a0,b,a1,a2,w,n,x,a3,N,O,a4,P,a5,a6 int32
var y,a7,a8,a9,ba,bb,bc,z,bd,be,bf,Q,bg,bh,bi,bj int32
var bk,o,A,d,bl,bm,B,C,bn,R,S,bo,bp,bq,T,U int32
f=l1
l:p= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(p)+4)=2716
D= *_i32(a,uint32(f)+56)
if D!=10{goto m
}
Fn3865(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
I=Fn3864(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if I!=0{f=I
goto l
}
aQ= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(aQ)+52)
aS=0
*_u8(a,uint32(l0)+160)=uint8(aS)
*_i32(a,uint32(l0)+164)=aR
return 1
f:return U
g: *_i32(a,uint32(l0)+164)=12
bq= *_i32(a,uint32(l0)+20)
T=1
*_u8(a,uint32(bq)+51)=uint8(T)
U=T
goto f
c:bm= *_i32(a,uint32(l0)+32)
B=bm+16
n:C=B-12
bn=int32(*_u8(a,uint32(B-8)))
if bn!=1{B=C
goto n
}
R=C-4
*_i32(a,uint32(l0)+32)=R
S= *_i32(a,uint32(l0)+20)
bo= *_i32(a,uint32(C))
*_i32(a,uint32(S)+16)=bo
bp= *_i32(a,uint32(R))
*_i32(a,uint32(S)+4)=bp
goto g
b:switch d{case 0:U=1
goto f
default:goto c
case 2:goto o
}
h:g= *_i32(a,uint32(l0)+4)
a0= *_i32(a,uint32(g)+4)
b=Fn3826(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if b==0{goto p
}
w= *_i32(a,uint32(g)+4)
n= *_i32(a,uint32(w)+4)
if n!=0{goto q
}
*_i32(a,uint32(w))=b
N=w
r: *_i32(a,uint32(N)+4)=b
O=1
*_i32(a,uint32(b))=O
a4= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=O
*_i32(a,uint32(b)+4)=a4
P=2
a5= *_i32(a,uint32(l0)+8)
a6= *_i32(a,uint32(a5)+4)
y=Fn3779(m,a6,P)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+8)=y
if y==0{o=P
goto d
}
a8=42
*_u8(a,uint32(y))=uint8(a8)
a9= *_i32(a,uint32(b)+8)
ba=0
*_u8(a,uint32(a9)+1)=uint8(ba)
*_i32(a,uint32(b)+12)=1
bb= *_i32(a,uint32(f)+12)
Fn3865(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==42{goto s
}
t:bj=Fn3858(m,l0,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
o=bj
d:A=o
i:d=A
goto b
u:if E!=124{goto c
}
goto h
v:aY=Fn3857(m,l0,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
d=aY
goto b
w:J= *_i32(a,uint32(l0)+4)
aT= *_i32(a,uint32(J)+12)
if 1<uint32(aT){goto c
}
aU= *_i32(a,uint32(J)+4)
aV= *_i32(a,uint32(aU))
if aV==0{goto c
}
K= *_i32(a,uint32(l0)+32)
L=K-12
*_i32(a,uint32(l0)+32)=L
aW= *_i32(a,uint32(L))
*_i32(a,uint32(p)+4)=aW
aX= *_i32(a,uint32(K-8))
*_i32(a,uint32(p)+16)=aX
return 1
m:switch D-1{case 0:goto x
default:goto c
case 3:goto v
case 11:goto y
case 17:case 20:goto z
case 27:goto w
}
Fn3865(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
k=Fn3864(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if k==0{goto A
}
ay= *_i32(a,uint32(k)+56)
switch ay-1{case 0:goto B
case 1:goto C
default:goto c
case 17:goto D
}
z:Fn3865(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn3851(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=ar
goto b
x:e= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(e)+4)
h= *_i32(a,uint32(q)+24)
Y= *_i32(a,uint32(e)+8)
if Y==0{r=h&511+1|h&-512
goto j
}
if uint32(h)<512{r=1
goto j
}
Z= *_i32(a,uint32(e)+12)
if Z!=1{goto E
}
r=h&-512|1
j: *_i32(a,uint32(q)+24)=r
E:c=Fn3826(m,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if c==0{goto F
}
s= *_i32(a,uint32(e)+4)
i= *_i32(a,uint32(s)+4)
if i!=0{goto G
}
*_i32(a,uint32(s))=c
F=s
H: *_i32(a,uint32(F)+4)=c
*_i32(a,uint32(c))=2
ad= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+12)=1
*_i32(a,uint32(c)+4)=ad
ae= *_i32(a,uint32(l0)+8)
af= *_i32(a,uint32(ae)+4)
G=Fn3909(m,f,c+8,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if G!=0{j=G
goto e
}
Fn3865(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
u=Fn3864(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if u==0{goto I
}
H=0
al= *_i32(a,uint32(u)+56)
if al!=12{j=H
goto e
}
am= *_i32(a,uint32(u)+12)
if am!=124{j=H
goto e
}
Fn3865(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn3858(m,l0,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
j=ao
e:v=j
k:d=v
goto b
y:E= *_i32(a,uint32(f)+12)
switch E-42{case 0:goto h
case 1,2,3:goto c
case 4:default:goto u
}
Fn3865(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn3850(m,l0)
a=m.M
X=m.ExcPending
if X==0{d=W
goto b
}
a:return 0
F:ab=0
*_u8(a,uint32(l0)+160)=uint8(ab)
*_i32(a,uint32(l0)+164)=2
v=1
goto k
G:t= *_i32(a,uint32(i)+40)
if t!=0{goto J
}
K: *_i32(a,uint32(c)+40)=t
*_i32(a,uint32(c)+44)=i
*_i32(a,uint32(i)+40)=c
ac= *_i32(a,uint32(e)+4)
F=ac
goto H
J: *_i32(a,uint32(t)+44)=c
goto K
I:aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(aj)+52)
v=ak
goto k
A:av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(av)+52)
ax=0
*_u8(a,uint32(l0)+160)=uint8(ax)
*_i32(a,uint32(l0)+164)=aw
return 1
C:aM=Fn3856(m,l0,k,2716)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
d=aM
goto b
D:Fn3865(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
l=Fn3864(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if l==0{goto L
}
aG= *_i32(a,uint32(l)+56)
switch aG-1{case 0:goto M
case 1:goto N
default:goto g
}
B:az=Fn3852(m,l0,k)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d=az
goto b
L:aD= *_i32(a,uint32(l0))
aE= *_i32(a,uint32(aD)+52)
aF=0
*_u8(a,uint32(l0)+160)=uint8(aF)
*_i32(a,uint32(l0)+164)=aE
return 1
N:aK=Fn3855(m,l0,l)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=aK
goto b
M:aH= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(aH)+4)=2717
aI=Fn3854(m,l0,l)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d=aI
goto b
p:a2=0
*_u8(a,uint32(l0)+160)=uint8(a2)
*_i32(a,uint32(l0)+164)=2
A=1
goto i
q:x= *_i32(a,uint32(n)+40)
if x!=0{goto O
}
P: *_i32(a,uint32(b)+40)=x
*_i32(a,uint32(b)+44)=n
*_i32(a,uint32(n)+40)=b
a3= *_i32(a,uint32(g)+4)
N=a3
goto r
O: *_i32(a,uint32(x)+44)=b
goto P
s:z=Fn3864(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if z==0{goto Q
}
Q=0
bg= *_i32(a,uint32(z)+56)
if bg!=12{o=Q
goto d
}
bh= *_i32(a,uint32(z)+12)
if bh!=124{o=Q
goto d
}
Fn3865(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto t
Q:be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+52)
A=bf
goto i
o:bl=0
*_u8(a,uint32(l0)+160)=uint8(bl)
*_i32(a,uint32(l0)+164)=2
return 1
}
func Fn4317(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bQ,bR,bS,bT,bU,bV,bW,bX,bY,c,bZ,b0,g,C,b1,b2 int32
var e,b3,b4,ax,b5,b6,b7,ay,b8,b9,az,ca,cb,cc,cd,ce int32
var cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,n,cq,cr,cs,aA int32
var aB,ct,cu,cv,cw,cx,cy,cz,cA,o,h,cB,cC,aC,b,cD int32
var cE,aD,cF,cG,aE,aF,D,i,E,k,aG,F,aH,aI,p,q int32
var aJ,aK,cH,cI,aL,cJ,f,cK,G,aM,aN,aO,cL,aP,aQ,H int32
var I,aR,aS,cM,aT,aU,aV,r,cN,J,aW,aX,aY,cO,aZ,a0 int32
var K,L,a1,a2,cP,a3,a4,a5,s,cQ,a6,a7,a8,a9,cR,ba int32
var bb,N,O,bc,bd,cS,be,bf,bg,t,u,P,cT,cU,cV,Q int32
var R,S,cW,bh,cX,bi,T,bj,bk,cY,bl,bm,bn,cZ,bo,bp int32
var U,V,bq,br,c0,bs,bt,bu,v,W,c1,c2,X,Y,Z,c3 int32
var bv,c4,bw,aa,bx,c5,ab,ac,ad,c6,by,c7,bz,ae,c8,w int32
var c9,bA,bB,da,af,ag,ah,db,bC,dc,bD,ai,bE,dd,aj,ak int32
var al,de,bF,df,bG,am,dg,an,bH,dh,ao,ap,aq,di,bI,dj int32
var bJ,ar,dk,dl,as,at,au,dm,bK,dn,bL,av,d,x,aw,do int32
var j,y,l,z,dp,bM,bN,bO,A,B,dq,dr,ds,bP,dt,du int32
_,_,_,_,_,_,_,_=b6,cb,ch,cj,co,cq,cu,cz
bQ= *_i32(a,uint32(l1)+40)
switch bQ-2{case 0:goto q
default:case 2:goto r
case 3:goto s
}
t:bP= *_i32(a,uint32(l0)+4)
dt= *_i32(a,uint32(bP)+124)
if dt==0{goto u
}
v: *_i32(a,uint32(l0)+48)=3205
return 0
q:j= *_i32(a,uint32(l1)+16)
y= *_i32(a,uint32(l1)+20)
if uint32(y)<=uint32(j){goto w
}
l=j
z=j
x:dp=int32(*_u8(a,uint32(l)))
bM=dp-9
if 23<uint32(bM){goto y
}
if int32(1)<<(uint(bM)%32)&8388627==0{goto z
}
bN=1
bO=l+bN
if bO!=y{l=bO
z=z+bN
goto x
}
A=y
B=y
f: *_i32(a,uint32(l1)+16)=B
dq= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=dq+(A-j)
*_i32(a,uint32(l0)+60)=0
dr= *_i32(a,uint32(l1)+16)
ds= *_i32(a,uint32(l1)+20)
if dr!=ds{goto t
}
return 1
s: *_i32(a,uint32(l0)+48)=3205
bX= *_i32(a,uint32(l0)+4)
bY= *_i32(a,uint32(l1)+40)
c=Fn4115(m,bX,bY,2)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if c==0{b=0
goto A
}
b0= *_i32(a,uint32(c)+16)
g= *_i32(a,uint32(b0)+84)
C= *_i32(a,uint32(l1)+24)
if C!=0{goto B
}
*_i32(a,uint32(c)+52)=0
l:cj=Fn3788(m,c+56,g,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(c)+56)
if cl!=0{goto m
}
h=2
d:if h!=0{goto C
}
aC=c
D:b=aC
A:if b==0{goto E
}
aD= *_i32(a,uint32(b)+52)
if aD!=16{goto n
}
cF= *_i32(a,uint32(b)+60)
if cF!=0{goto n
}
cG= *_i32(a,uint32(b)+68)
if cG!=19{goto o
}
aE= *_i32(a,uint32(b)+64)
aF=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if aF==0{goto F
}
D=8524459
i=aE
E=18
k=aF
G:aG=int32(*_u8(a,uint32(i)))
if k!=aG{p=i
q=k
goto g
}
if aG==0{p=i
q=k
goto g
}
if E==0{p=i
q=k
goto g
}
F=1
aH=i+F
aI=int32(*_u8(a,uint32(D)))
if aI!=0{D=D+F
i=aH
E=E-F
k=aI
goto G
}
p=aH
q=0
g:aJ=p
aK=q
H:cH=int32(*_u8(a,uint32(aJ)))
if aK-cH==0{goto o
}
n:Fn4265(m,l0,l1,5)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
o:aL= *_i32(a,uint32(l0)+4)
cJ= *_i32(a,uint32(aL)+124)
if cJ!=0{goto c
}
f=1
if aD!=16{d=f
goto b
}
cK= *_i32(a,uint32(l1)+44)
if cK&4!=0{d=f
goto b
}
G= *_i32(a,uint32(b)+60)
if G!=0{goto I
}
J:cY= *_i32(a,uint32(b)+68)
if cY==58{goto K
}
L:W= *_i32(a,uint32(b)+60)
if W==0{goto c
}
c1= *_i32(a,uint32(b)+68)
if c1==0{goto M
}
bA=W
N:if uint32(bA)<32{goto c
}
bB=2
da= *_i32(a,uint32(b)+56)
af=9437894
ag=da
ah=31
O:db=int32(*_u8(a,uint32(af)))
bC=int32(*_u8(a,uint32(db)+uint32(_consts[27])))
dc=int32(*_u8(a,uint32(ag)))
bD=int32(*_u8(a,uint32(dc)+uint32(_consts[27])))
if bC!=bD{goto P
}
ai=1
if ah!=0{af=af+ai
ag=ag+ai
ah=ah-ai
goto O
}
P:if bC==bD{d=bB
goto b
}
bE= *_i32(a,uint32(b)+60)
if uint32(bE)<36{an=bE
goto p
}
dd= *_i32(a,uint32(b)+56)
aj=9438396
ak=dd
al=35
Q:de=int32(*_u8(a,uint32(aj)))
bF=int32(*_u8(a,uint32(de)+uint32(_consts[27])))
df=int32(*_u8(a,uint32(ak)))
bG=int32(*_u8(a,uint32(df)+uint32(_consts[27])))
if bF!=bG{goto R
}
am=1
if al!=0{aj=aj+am
ak=ak+am
al=al-am
goto Q
}
R:if bF==bG{d=bB
goto b
}
dg= *_i32(a,uint32(b)+60)
an=dg
p:if uint32(an)<32{goto c
}
bH=2
dh= *_i32(a,uint32(b)+56)
ao=9437959
ap=dh
aq=31
S:di=int32(*_u8(a,uint32(ao)))
bI=int32(*_u8(a,uint32(di)+uint32(_consts[27])))
dj=int32(*_u8(a,uint32(ap)))
bJ=int32(*_u8(a,uint32(dj)+uint32(_consts[27])))
if bI!=bJ{goto T
}
ar=1
if aq!=0{ao=ao+ar
ap=ap+ar
aq=aq-ar
goto S
}
T:if bI==bJ{d=bH
goto b
}
dk= *_i32(a,uint32(b)+60)
if uint32(dk)<36{goto c
}
dl= *_i32(a,uint32(b)+56)
as=9438469
at=dl
au=35
U:dm=int32(*_u8(a,uint32(as)))
bK=int32(*_u8(a,uint32(dm)+uint32(_consts[27])))
dn=int32(*_u8(a,uint32(at)))
bL=int32(*_u8(a,uint32(dn)+uint32(_consts[27])))
if bK!=bL{goto V
}
av=1
if au!=0{as=as+av
at=at+av
au=au-av
goto U
}
V:if base.B2i32(bK==bL)==0{goto c
}
d=bH
b: *_i32(a,uint32(aL)+52)=d
c:x= *_i32(a,uint32(l0)+4)
aw= *_i32(a,uint32(x)+36)
if aw!=0{goto W
}
*_i32(a,uint32(x)+32)=b
X: *_i32(a,uint32(b)+24)=aw
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+28)=x
*_i32(a,uint32(x)+36)=b
do= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(do)+60)=b
return 1
r:bR= *_i32(a,uint32(l0)+4)
bS=Fn4274(m,l0,l1,bR)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{goto Y
}
bU= *_i32(a,uint32(l0)+60)
if bU==0{goto Z
}
aa:bV= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(bV)+8)=0
bW= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bW)+144)=3
return 1
a:return 0
Y:return 1
Z: *_i32(a,uint32(l0)+60)=16
goto aa
e:h=o
goto d
ab:aB=c- -64
ct= *_i32(a,uint32(n)+24)
cu=Fn3788(m,aB,g,ct)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(c)+64)
if cw==0{o=ay
goto e
}
cx= *_i32(a,uint32(n)+20)
cy= *_i32(a,uint32(n)+24)
cz=Fn3793(m,aB,g,cx,cy)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
h=0
goto d
m:cq=Fn3788(m,c- -64,g,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(c)+64)
if cs!=0{goto ac
}
aA=2
ad:o=aA
goto e
ae:cm= *_i32(a,uint32(e)+20)
cn= *_i32(a,uint32(e)+24)
co=Fn3793(m,ax,g,cm,cn)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
n= *_i32(a,uint32(e)+28)
if n!=0{goto ab
}
goto m
B:b1= *_i32(a,uint32(C)+16)
b2= *_i32(a,uint32(b1)+28)
*_i32(a,uint32(c)+52)=b2
e= *_i32(a,uint32(C)+28)
if e==0{goto l
}
b3= *_i32(a,uint32(e)+16)
b4= *_i32(a,uint32(b3)+28)
switch b4-24{case 0:goto af
default:goto l
case 9:}
az=c- -64
ca= *_i32(a,uint32(e)+24)
cb=Fn3788(m,az,g,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(c)+64)
if cd==0{h=2
goto d
}
ce= *_i32(a,uint32(e)+8)
if ce==0{o=0
goto e
}
cf= *_i32(a,uint32(e)+20)
cg= *_i32(a,uint32(e)+24)
ch=Fn3793(m,az,g,cf,cg)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
h=0
goto d
af:ax=c+56
b5= *_i32(a,uint32(e)+24)
b6=Fn3788(m,ax,g,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
ay=2
b8= *_i32(a,uint32(c)+56)
if b8==0{o=ay
goto e
}
b9= *_i32(a,uint32(e)+8)
if b9!=0{goto ae
}
h=0
goto d
ac:aA=0
goto ad
C:cB=Fn3930(m,c)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aC=cB
goto D
E: *_i32(a,uint32(l0)+60)=2
cD= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cD)+8)=0
cE= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(cE)+144)=3
return 1
F:aJ=aE
aK=0
goto H
I:if G==36{goto ag
}
J=G
ah:if J==34{goto ai
}
a6=J
aj:if a6==4{goto ak
}
al:u= -440
am:P= *_i32(a,uint32(u)+uint32(_consts[28]))
cT= *_i32(a,uint32(b)+60)
if uint32(P)<=uint32(cT){goto an
}
ao:bk=u+8
if bk!=0{u=bk
goto am
}
goto J
ag:aM= *_i32(a,uint32(b)+56)
aN=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
aO=int32(*_u8(a,uint32(aN)+uint32(_consts[27])))
cL=int32(*_u8(a,uint32(aM)))
aP=int32(*_u8(a,uint32(cL)+uint32(_consts[27])))
aQ=base.B2i32(aO==aP)
if aN==0{r=aQ
goto h
}
if aO!=aP{r=aQ
goto h
}
H=9438644
I=aM+1
ap:aR=int32(*_u8(a,uint32(H)))
aS=int32(*_u8(a,uint32(aR)+uint32(_consts[27])))
cM=int32(*_u8(a,uint32(I)))
aT=int32(*_u8(a,uint32(cM)+uint32(_consts[27])))
aU=base.B2i32(aS==aT)
if aR==0{r=aU
goto h
}
aV=1
if aS==aT{H=H+aV
I=I+aV
goto ap
}
r=aU
h:if r!=0{d=f
goto b
}
cN= *_i32(a,uint32(b)+60)
J=cN
goto ah
ai:aW= *_i32(a,uint32(b)+56)
aX=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
aY=int32(*_u8(a,uint32(aX)+uint32(_consts[27])))
cO=int32(*_u8(a,uint32(aW)))
aZ=int32(*_u8(a,uint32(cO)+uint32(_consts[27])))
a0=base.B2i32(aY==aZ)
if aX==0{s=a0
goto i
}
if aY!=aZ{s=a0
goto i
}
K=9250869
L=aW+1
aq:a1=int32(*_u8(a,uint32(K)))
a2=int32(*_u8(a,uint32(a1)+uint32(_consts[27])))
cP=int32(*_u8(a,uint32(L)))
a3=int32(*_u8(a,uint32(cP)+uint32(_consts[27])))
a4=base.B2i32(a2==a3)
if a1==0{s=a4
goto i
}
a5=1
if a2==a3{K=K+a5
L=L+a5
goto aq
}
s=a4
i:if s!=0{d=f
goto b
}
cQ= *_i32(a,uint32(b)+60)
a6=cQ
goto aj
ak:a7= *_i32(a,uint32(b)+56)
a8=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
a9=int32(*_u8(a,uint32(a8)+uint32(_consts[27])))
cR=int32(*_u8(a,uint32(a7)))
ba=int32(*_u8(a,uint32(cR)+uint32(_consts[27])))
bb=base.B2i32(a9==ba)
if a8==0{t=bb
goto j
}
if a9!=ba{t=bb
goto j
}
N=9259184
O=a7+1
ar:bc=int32(*_u8(a,uint32(N)))
bd=int32(*_u8(a,uint32(bc)+uint32(_consts[27])))
cS=int32(*_u8(a,uint32(O)))
be=int32(*_u8(a,uint32(cS)+uint32(_consts[27])))
bf=base.B2i32(bd==be)
if bc==0{t=bf
goto j
}
bg=1
if bd==be{N=N+bg
O=O+bg
goto ar
}
t=bf
j:if t!=0{d=f
goto b
}
goto al
an:cU= *_i32(a,uint32(u)+uint32(_consts[32]))
cV= *_i32(a,uint32(b)+56)
if P==0{goto as
}
Q=cU
R=cV
S=P-1
at:cW=int32(*_u8(a,uint32(Q)))
bh=int32(*_u8(a,uint32(cW)+uint32(_consts[27])))
cX=int32(*_u8(a,uint32(R)))
bi=int32(*_u8(a,uint32(cX)+uint32(_consts[27])))
if bh!=bi{goto au
}
T=1
if S!=0{Q=Q+T
R=R+T
S=S-T
goto at
}
au:bj=base.B2i32(bh==bi)
av:if bj!=0{d=f
goto b
}
goto ao
as:bj=1
goto av
K:bl= *_i32(a,uint32(b)+64)
bm=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
bn=int32(*_u8(a,uint32(bm)+uint32(_consts[27])))
cZ=int32(*_u8(a,uint32(bl)))
bo=int32(*_u8(a,uint32(cZ)+uint32(_consts[27])))
bp=base.B2i32(bn==bo)
if bm==0{v=bp
goto k
}
if bn!=bo{v=bp
goto k
}
U=8997312
V=bl+1
aw:bq=int32(*_u8(a,uint32(U)))
br=int32(*_u8(a,uint32(bq)+uint32(_consts[27])))
c0=int32(*_u8(a,uint32(V)))
bs=int32(*_u8(a,uint32(c0)+uint32(_consts[27])))
bt=base.B2i32(br==bs)
if bq==0{v=bt
goto k
}
bu=1
if br==bs{U=U+bu
V=V+bu
goto aw
}
v=bt
k:if v!=0{d=f
goto b
}
goto L
M:if uint32(W)<32{goto c
}
c2= *_i32(a,uint32(b)+56)
X=9437894
Y=c2
Z=31
ax:c3=int32(*_u8(a,uint32(X)))
bv=int32(*_u8(a,uint32(c3)+uint32(_consts[27])))
c4=int32(*_u8(a,uint32(Y)))
bw=int32(*_u8(a,uint32(c4)+uint32(_consts[27])))
if bv!=bw{goto ay
}
aa=1
if Z!=0{X=X+aa
Y=Y+aa
Z=Z-aa
goto ax
}
ay:if bv==bw{d=f
goto b
}
bx= *_i32(a,uint32(b)+60)
if 36<=uint32(bx){goto az
}
w=bx
aA:if w==0{goto c
}
c9= *_i32(a,uint32(b)+68)
if c9==0{an=w
goto p
}
bA=w
goto N
az:c5= *_i32(a,uint32(b)+56)
ab=9438396
ac=c5
ad=35
aB:c6=int32(*_u8(a,uint32(ab)))
by=int32(*_u8(a,uint32(c6)+uint32(_consts[27])))
c7=int32(*_u8(a,uint32(ac)))
bz=int32(*_u8(a,uint32(c7)+uint32(_consts[27])))
if by!=bz{goto aC
}
ae=1
if ad!=0{ab=ab+ae
ac=ac+ae
ad=ad-ae
goto aB
}
aC:if by==bz{d=f
goto b
}
c8= *_i32(a,uint32(b)+60)
w=c8
goto aA
W: *_i32(a,uint32(aw)+20)=b
goto X
w:A=j
B=j
goto f
y:A=z
B=l
goto f
z:A=z
B=l
goto f
u:Fn4265(m,l0,l1,4)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(bP)+52)=1
goto v
}
func Fn4539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var r,z,h,a,e,w,i,n,s,I,A,J,B,t,C,D int32
var o,j,k,u,v,E,p,x,g,F,G,H,y,f,c,d int32
var q,l int32
r= *(*int32)(unsafe.Add(b,uint32(l0)))
z= *(*int32)(unsafe.Add(b,uint32(l1)))
h=r+z
if z==0{goto l
}
if uint32(l3)<2{goto m
}
a=l2
e=r
n:w=e+1
i=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if i==27{goto o
}
B= *(*int32)(unsafe.Add(b,uint32(l4)))
t=base.I32_extend8_s(i)
if 62<uint32((t-33)&255){goto i
}
if B!=32{goto i
}
*(*int32)(unsafe.Add(b,uint32(a)))=i+65344
e:c=a+4
d=w
b:if uint32(h)<=uint32(d){q=c
l=d
goto d
}
if uint32(c)<uint32(l2+l3<<2-4){a=c
e=d
goto n
}
q=c
l=d
d: *(*int32)(unsafe.Add(b,uint32(l0)))=l
*(*int32)(unsafe.Add(b,uint32(l1)))=h-l
return(q-l2)>>2
l:q=l2
l=r
goto d
m:q=l2
l=r
goto d
a:c=f+4
d=e+2
goto b
p: *(*int32)(unsafe.Add(b,uint32(a)))=65506
f=a
goto a
f: *(*int32)(unsafe.Add(b,uint32(a)))= -1
q=a+4
l=h
goto d
o:if h-w<2{goto f
}
n=e+3
s=int32(*(*uint8)(unsafe.Add(b,uint32(e)+2)))
I=int32(*(*uint8)(unsafe.Add(b,uint32(e)+1)))
switch I-36{case 0:goto q
default:case 4:goto r
}
*(*int32)(unsafe.Add(b,uint32(a)))= -1
c=a+4
d=e+2
goto b
j: *(*int32)(unsafe.Add(b,uint32(a)))= -1
c=a+4
d=n
goto b
r:if s&247==66{goto s
}
if s&255!=73{goto j
}
*(*int32)(unsafe.Add(b,uint32(l4)))=32
c=a
d=n
goto b
q:if s&253==64{goto t
}
if s&255!=40{goto j
}
if n==h{goto f
}
A=e+4
J=int32(*(*uint8)(unsafe.Add(b,uint32(e)+3)))
if J&253==64{goto u
}
*(*int32)(unsafe.Add(b,uint32(a)))= -1
c=a+4
d=A
goto b
t: *(*int32)(unsafe.Add(b,uint32(l4)))=128
c=a
d=n
goto b
u: *(*int32)(unsafe.Add(b,uint32(l4)))=128
c=a
d=A
goto b
s: *(*int32)(unsafe.Add(b,uint32(l4)))=0
c=a
d=n
goto b
i:if t<33{goto k
}
if B!=128{goto k
}
if w==h{goto f
}
C=int32(*(*uint8)(unsafe.Add(b,uint32(e)+1)))
if uint32((C-33)&255)<=93{goto v
}
*(*int32)(unsafe.Add(b,uint32(a)))= -1
f=a
goto a
k:if 0<=t{goto w
}
if uint32((t+95)&255)<=62{goto x
}
*(*int32)(unsafe.Add(b,uint32(a)))= -1
goto e
v:D=i*94+C
o=D-3135
j=D-3102
if uint32(j)<=170{goto y
}
if 657<uint32(j-7929){g=o
goto c
}
k=j+2035
if 8304<uint32(j){g=k
goto c
}
if k==10064{goto z
}
if uint32(j-8115)<=8{goto A
}
if k==10231{goto B
}
if k!=10288{goto C
}
u=8419
v=48
g: *(*int32)(unsafe.Add(b,uint32(a)))=v
E=a+4
*(*int32)(unsafe.Add(b,uint32(E)))=u
f=E
goto a
h: *(*int32)(unsafe.Add(b,uint32(a)))=y
f=a
goto a
c:if uint32(g-1128)<=93{goto D
}
if 7807<uint32(g){goto E
}
F=g<<1+22573120
F:G=int32(*(*uint16)(unsafe.Add(b,uint32(F))))
if G!=0{goto G
}
H= -1
H:y=H
goto h
I:if o==137{goto p
}
g=o
goto c
y:switch o-31{case 0:y=65340
goto h
case 1:goto J
case 2:goto K
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:g=o
goto c
case 29:goto L
case 49:goto M
case 50:default:goto I
}
*(*int32)(unsafe.Add(b,uint32(a)))=65505
f=a
goto a
M: *(*int32)(unsafe.Add(b,uint32(a)))=65504
f=a
goto a
L: *(*int32)(unsafe.Add(b,uint32(a)))=65293
f=a
goto a
K: *(*int32)(unsafe.Add(b,uint32(a)))=8741
f=a
goto a
J: *(*int32)(unsafe.Add(b,uint32(a)))=65374
f=a
goto a
C:p=int32(*(*uint16)(unsafe.Add(b,uint32(k<<1)+uint32(_consts[34]))))
if 61440<uint32(p){goto N
}
if 57344<uint32(p){goto O
}
x=p
P:if x==0{g=k
goto c
}
y=x
goto h
z:u=127477
v=127471
goto g
A:u=8419
v=j-8066
goto g
B:u=127480
v=127482
goto g
N: *(*int32)(unsafe.Add(b,uint32(a)))=p|65536
f=a
goto a
O:x=p|983040
goto P
D:F=g<<1+22654304
goto F
E: *(*int32)(unsafe.Add(b,uint32(a)))= -1
f=a
goto a
G:H=G
goto H
w: *(*int32)(unsafe.Add(b,uint32(a)))=i
goto e
x: *(*int32)(unsafe.Add(b,uint32(a)))=i+65216
goto e
}
func Fn4546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,R,S,T,U,V,W,B,ba,bb,X,Y,Z,aa,C int32
var c,d,f,b,ab,bc,w,ac,D,bd,E,ad,ae,af,x,y int32
var z,be,bf,ag,k,l,bg,bh,bi,bj,ah,r,ai,aj,ak,F int32
var al,e,am,an,ao,ap,aq,ar,as,G,bk,bl,at,au,s,av int32
var bm,bn,bo,H,aw,ax,ay,az,aA,aB,I,bp,bq,aC,aD,t int32
var aE,br,bs,bt,J,bu,K,aF,aG,aH,aI,aJ,aK,L,bv,bw int32
var aL,aM,u,aN,bx,by,bz,aO,N,aP,bA,aQ,aR,aS,aT,aU int32
var aV,O,bB,bC,aW,aX,v,aY,bD,bE,bF,P,bG,bH,bI,bJ int32
var n,o,aZ,i,j,bK,a0,a1,a2,a3,a4,a5,a6,Q,bL,bM int32
var a7,a8,A,a9,bN,bO,g,h int32
p= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(l2))
if uint32(p-q)<uint32(l1){goto n
}
if l1==0{i=q
j=p
goto o
}
Z=q
aa=p
p:C=l0
c=Z
d=aa
f=l1+3
q:b= *_i32(a,uint32(C))
if uint32(b)<=1119{w=b<<1+22603168
goto f
}
if b==8254{x=65662
goto d
}
if uint32(b+-8192)<=4351{w=b<<1+22589024
goto f
}
if uint32(b-19968)<=20991{w=b<<1+22574176
goto f
}
ab= *(*int32)(unsafe.Add(a,_consts[35]))
if uint32(b)<uint32(ab){goto i
}
bc= *(*int32)(unsafe.Add(a,_consts[36]))
if uint32(bc)<=uint32(b){goto i
}
w=(b-ab)<<1+22656096
f:ac=int32(*_u16(a,uint32(w)))
if ac!=0{E=ac
goto j
}
r:if b<=65292{goto s
}
switch b-65504{case 0:goto t
case 1:goto u
case 2:goto v
default:}
if b!=65293{goto w
}
e=8541
a:if e!=0{goto x
}
am=b
y:if am!=0{goto k
}
if uint32(e)<=127{goto z
}
if uint32(e-160)<=63{goto A
}
if uint32(e)<=37502{goto B
}
if uint32(e)<65536{goto k
}
if uint32(d-c)<uint32(f){goto C
}
v=c
aY=d
D:bD= *_i32(a,uint32(l2)+8)
if bD!=1{goto E
}
P=v
F:bG=e&127
*_u8(a,uint32(P))=uint8(bG)
n=aY
o=P+1
e:aZ=f-1
if aZ!=3{C=C+4
c=o
d=n
f=aZ
goto q
}
i=o
j=n
o:if l3==0{g=i
h=j
goto b
}
bK= *_i32(a,uint32(l2)+8)
if bK==0{g=i
h=j
goto b
}
if uint32(j-i)<=2{goto G
}
A=i
a9=j
H:bN=66
*_u8(a,uint32(A)+2)=uint8(bN)
bO=10267
*_u16(a,uint32(A))=uint16(bO)
g=A+3
h=a9
b: *_i32(a,uint32(l2)+4)=h
*_i32(a,uint32(l2))=g
return
n:R= *_i32(a,uint32(l2)+24)
S=1
T=p-R-20
U=int32(uint32(T)>>(uint(S)%32))
if uint32(l1)<uint32(U){goto I
}
V=l1
J:W=V+T
B=Fn11479(m,R,S,W,21)
a=m.M
ba=m.ExcPending
if ba!=0{goto c
}
if B==0{g=q
h=p
goto b
}
bb= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=B
X=20
Y=B+X
Z=Y+(q-bb)-X
aa=W+Y
goto p
I:V=U
goto J
c:return
K:e=8514
goto a
l:e=al+11553
goto a
g:e=F
goto a
d:y=22656560
z=1
L:be=int32(*_u16(a,uint32(y)))
if be==b{goto M
}
bf=int32(*_u16(a,uint32(y+2)))
if b==bf{al=z
goto l
}
ag=z+2
if ag!=95{y=y+4
z=ag
goto L
}
k=22657088
l=3
N:bg=int32(*_u16(a,uint32(k)))
if bg!=b{goto O
}
r=l-3
h:ai=65535
aj=94
ak=base.I32_div_u_s(r&ai,aj)
F=(r-ak*aj+ak<<8+31009)&ai
goto g
j:ad=65535
ae=E&ad
af=32640
if uint32((E+af)&ad)<=uint32(af){x=ae
goto d
}
F=ae
goto g
i:D=b-57344
if 1879<uint32(D){goto r
}
bd=base.I32_div_u_s(D&65535,int32(94))
E=bd*162+D+32545
goto j
m:x=0
goto d
P:if b==8741{goto K
}
goto m
s:if b==0{goto Q
}
if b!=165{goto P
}
x=65628
goto d
Q:e=b
goto a
v:e=8780
goto a
u:e=8562
goto a
t:e=8561
goto a
w:if b!=65340{goto m
}
e=8512
goto a
M:al=z-1
goto l
R:r=l-1
goto h
S:r=l-2
goto h
O:bh=int32(*_u16(a,uint32(k+2)))
if b==bh{goto S
}
bi=int32(*_u16(a,uint32(k+4)))
if b==bi{goto R
}
bj=int32(*_u16(a,uint32(k+6)))
if b==bj{r=l
goto h
}
ah=l+4
if ah!=379{k=k+8
l=ah
goto N
}
F=x
goto g
k: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3338,l2)
a=m.M
bH=m.ExcPending
if bH!=0{goto c
}
bI= *_i32(a,uint32(l2)+4)
bJ= *_i32(a,uint32(l2))
n=bI
o=bJ
goto e
x:am=0
goto y
z:if uint32(d-c)<uint32(f){goto T
}
s=c
av=d
U:bm= *_i32(a,uint32(l2)+8)
if bm!=0{goto V
}
H=s
W: *_u8(a,uint32(H))=uint8(e)
n=av
o=H+1
goto e
T:an= *_i32(a,uint32(l2)+24)
ao=1
ap=d-an-20
aq=int32(uint32(ap)>>(uint(ao)%32))
if uint32(f)<uint32(aq){goto X
}
ar=f
Y:as=ar+ap
G=Fn11479(m,an,ao,as,21)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if G==0{g=c
h=d
goto b
}
bl= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=G
at=20
au=G+at
s=au+(c-bl)-at
av=au+as
goto U
X:ar=aq
goto Y
V:bn=66
*_u8(a,uint32(s)+2)=uint8(bn)
bo=10267
*_u16(a,uint32(s))=uint16(bo)
*_i32(a,uint32(l2)+8)=0
H=s+3
goto W
A:if uint32(d-c)<uint32(f){goto Z
}
t=c
aE=d
aa:br= *_i32(a,uint32(l2)+8)
if br!=2{goto ab
}
J=t
ac:bu=e&127
*_u8(a,uint32(J))=uint8(bu)
n=aE
o=J+1
goto e
Z:aw= *_i32(a,uint32(l2)+24)
ax=1
ay=d-aw-20
az=int32(uint32(ay)>>(uint(ax)%32))
if uint32(f)<uint32(az){goto ad
}
aA=f
ae:aB=aA+ay
I=Fn11479(m,aw,ax,aB,21)
a=m.M
bp=m.ExcPending
if bp!=0{goto c
}
if I==0{g=c
h=d
goto b
}
bq= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=I
aC=20
aD=I+aC
t=aD+(c-bq)-aC
aE=aD+aB
goto aa
ad:aA=az
goto ae
ab:bs=73
*_u8(a,uint32(t)+2)=uint8(bs)
bt=10267
*_u16(a,uint32(t))=uint16(bt)
*_i32(a,uint32(l2)+8)=2
J=t+3
goto ac
B:K=f+1
if uint32(d-c)<uint32(K){goto af
}
u=c
aN=d
ag:bx= *_i32(a,uint32(l2)+8)
if bx!=3{goto ah
}
N=u
ai:aP=8
bA=e<<(uint(aP)%32)|int32(uint32(e&65280)>>(uint(aP)%32))
*_u16(a,uint32(N))=uint16(bA)
n=aN
o=N+2
goto e
af:aF= *_i32(a,uint32(l2)+24)
aG=1
aH=d-aF-20
aI=int32(uint32(aH)>>(uint(aG)%32))
if uint32(K)<uint32(aI){goto aj
}
aJ=K
ak:aK=aJ+aH
L=Fn11479(m,aF,aG,aK,21)
a=m.M
bv=m.ExcPending
if bv!=0{goto c
}
if L==0{g=c
h=d
goto b
}
bw= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=L
aL=20
aM=L+aL
u=aM+(c-bw)-aL
aN=aM+aK
goto ag
aj:aJ=aI
goto ak
ah:by=66
*_u8(a,uint32(u)+2)=uint8(by)
bz=9243
*_u16(a,uint32(u))=uint16(bz)
aO=3
*_i32(a,uint32(l2)+8)=aO
N=u+aO
goto ai
C:aQ= *_i32(a,uint32(l2)+24)
aR=1
aS=d-aQ-20
aT=int32(uint32(aS)>>(uint(aR)%32))
if uint32(f)<uint32(aT){goto al
}
aU=f
am:aV=aU+aS
O=Fn11479(m,aQ,aR,aV,21)
a=m.M
bB=m.ExcPending
if bB!=0{goto c
}
if O==0{g=c
h=d
goto b
}
bC= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=O
aW=20
aX=O+aW
v=aX+(c-bC)-aW
aY=aX+aV
goto D
al:aU=aT
goto am
E:bE=74
*_u8(a,uint32(v)+2)=uint8(bE)
bF=10267
*_u16(a,uint32(v))=uint16(bF)
*_i32(a,uint32(l2)+8)=1
P=v+3
goto F
G:a0= *_i32(a,uint32(l2)+24)
a1=1
a2=3
a3=j-a0-20
a4=int32(uint32(a3)>>(uint(a1)%32))
if uint32(a4)<=uint32(a2){goto an
}
a5=a4
ao:a6=a5+a3
Q=Fn11479(m,a0,a1,a6,21)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
if Q==0{g=i
h=j
goto b
}
bM= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Q
a7=20
a8=Q+a7
A=a8+(i-bM)-a7
a9=a6+a8
goto H
an:a5=a2
goto ao
}
func Fn4561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var r,w,s,a,n,t,k,x,F,h,y,G,H,c,z,I int32
var A,J,o,B,p,C,v,i,j,K,L,N,O,D,e,f int32
var E,g,d,u,q,l int32
r= *(*int32)(unsafe.Add(b,uint32(l0)))
w= *(*int32)(unsafe.Add(b,uint32(l1)))
s=r+w
if w==0{goto g
}
if uint32(l3)<2{goto h
}
a=l2
n=r
i:t=n+1
k=int32(*(*uint8)(unsafe.Add(b,uint32(n))))
x=base.I32_extend8_s(k)
if 0<=x{goto j
}
if uint32((x+95)&255)<=62{goto k
}
if t==s{goto l
}
F=int32(*(*uint8)(unsafe.Add(b,uint32(n)+1)))
h=n+2
y=1
G=int32(*(*uint16)(unsafe.Add(b,uint32(F<<(uint(y)%32))+uint32(_consts[37]))))
H=int32(*(*uint16)(unsafe.Add(b,uint32(k<<(uint(y)%32))+uint32(_consts[38]))))
c=G+H
if uint32(c)<=137{goto m
}
if uint32(c-9400)<=939{goto n
}
if uint32(c-1128)<=93{goto o
}
if 7807<uint32(c){goto p
}
e:L=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[39]))))
e=a
f=L
b:if f!=0{goto q
}
E= -1
r: *(*int32)(unsafe.Add(b,uint32(e)))=E
g=e
d=h
a:u=g+4
if uint32(s)<=uint32(d){q=u
l=d
goto d
}
if uint32(u)<uint32(l2+l3<<2-4){a=u
n=d
goto i
}
q=u
l=d
d: *(*int32)(unsafe.Add(b,uint32(l0)))=l
*(*int32)(unsafe.Add(b,uint32(l1)))=s-l
return(q-l2)>>2
g:q=l2
l=r
goto d
h:q=l2
l=r
goto d
j: *(*int32)(unsafe.Add(b,uint32(a)))=k
g=a
d=t
goto a
k: *(*int32)(unsafe.Add(b,uint32(a)))=k+65216
g=a
d=t
goto a
l: *(*int32)(unsafe.Add(b,uint32(a)))= -1
q=a+4
l=s
goto d
s:e=a
f=p|65536
goto b
t:e=a
f=o|65536
goto b
p:if uint32(c-8272)<=375{goto u
}
if uint32(c-10716)<=387{goto v
}
if uint32(c-8836)<=1879{goto w
}
if uint32(k-253)<3{goto f
}
if k==160{goto f
}
if k!=128{D=h
goto x
}
f:D=t
x: *(*int32)(unsafe.Add(b,uint32(a)))= -1
g=a
d=D
goto a
m:switch c-31{case 0:goto y
case 1:goto z
case 2:goto A
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto e
case 29:goto B
case 49:goto C
case 50:goto D
default:}
if c!=137{goto e
}
*(*int32)(unsafe.Add(b,uint32(a)))=65506
g=a
d=h
goto a
D: *(*int32)(unsafe.Add(b,uint32(a)))=65505
g=a
d=h
goto a
C: *(*int32)(unsafe.Add(b,uint32(a)))=65504
g=a
d=h
goto a
B: *(*int32)(unsafe.Add(b,uint32(a)))=65293
g=a
d=h
goto a
A: *(*int32)(unsafe.Add(b,uint32(a)))=8741
g=a
d=h
goto a
z: *(*int32)(unsafe.Add(b,uint32(a)))=65374
g=a
d=h
goto a
y: *(*int32)(unsafe.Add(b,uint32(a)))=65340
g=a
d=h
goto a
n:if uint32(c)<=9670{goto E
}
if 375<uint32(c-9964){goto F
}
if c==10064{goto G
}
if uint32(c-10150)<=8{goto H
}
if c==10231{goto I
}
if c==10288{goto J
}
p=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[34]))))
if 61440<uint32(p){goto s
}
if 57344<uint32(p){goto K
}
C=p
L:v=C
M:if v!=0{e=a
f=v
goto b
}
F:e=a
f=c+48508
goto b
c: *(*int32)(unsafe.Add(b,uint32(a)))=j
e=a+4
f=i
goto b
N:i=127482
j=127479
goto c
E:switch c-9408{case 0:i=127480
j=127466
goto c
case 1:goto N
default:}
if uint32(c-9541)<=5{goto O
}
if c==9660{goto P
}
o=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[40]))))
if 61440<uint32(o){goto t
}
if 57344<uint32(o){goto Q
}
B=o
R:v=B
goto M
O:z=c<<1
I=int32(*(*int8)(unsafe.Add(b,uint32(z)+uint32(_consts[41]))))
A=127397
J=int32(*(*int8)(unsafe.Add(b,uint32(z)+uint32(_consts[42]))))
i=I+A
j=J+A
goto c
P:i=8419
j=35
goto c
Q:B=o|983040
goto R
G:i=127477
j=127471
goto c
H:i=8419
j=c-10101
goto c
I:i=127480
j=127482
goto c
J:i=8419
j=48
goto c
K:C=p|983040
goto L
o:K=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[43]))))
e=a
f=K
goto b
u:N=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[44]))))
e=a
f=N
goto b
v:O=int32(*(*uint16)(unsafe.Add(b,uint32(c<<1)+uint32(_consts[45]))))
e=a
f=O
goto b
w:e=a
f=c+48508
goto b
q:E=f
goto r
}
func Fn4821(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,b3,b,a1,b4,a2,b5,a3,a4,a5,a6,b6,b7,e,b8,C int32
var b9,ca,cb,cc,cd,ce,ab,ac,ad,ae,cf,af,W,a7,a8,cg int32
var ag,X,a9,ah,ba,ch,ci,f,g,l,h,bb,cj,bc,ck,D int32
var bd,ai,E,cl,cm,aj,ak,cn,be,co,al,am,cp,bf,an,F int32
var G,H,n,cq,bg,cr,ao,ap,cs,bh,ct,aq,ar,cu,bi,Y int32
var bj,o,I,bk,cv,p,bl,c,q,cw,bm,as,cx,at,au,cy int32
var bn,av,cz,aw,ax,cA,bo,i,bp,bq,cB,cC,ay,az,cD,br int32
var aA,aB,cE,bs,r,s,J,K,L,t,cF,bt,cG,aC,aD,cH int32
var bu,cI,aE,aF,cJ,bv,Z,bw,u,N,bx,cK,cL,O,cM,cN int32
var cO,cP,j,cQ,cR,v,by,d,w,cS,bz,aG,cT,aH,aI,cU int32
var bA,aJ,cV,aK,aL,cW,bB,k,bC,bD,cX,cY,aM,aN,cZ,bE int32
var aO,aP,c0,bF,x,y,P,Q,R,z,c1,bG,c2,aQ,aR,c3 int32
var bH,c4,aS,aT,c5,bI,aa,bJ,A,aU,bK,c6,S,c7,c8,aV int32
var bL,bM,c9,bN,da,bO,db,bP,bQ,aW,bR,dc,aX,bS,bT,bU int32
var dd,bV,bW,T,B,U,bX,aY,de,df,dg,dh,bY,bZ,aZ,b0 int32
var di,a0 int32
var dj,dk,b1,dl,dm,b2 int64
V=0
b3=m.G0
b=b3-80
m.G0=b
a1=1
b4= *_i32(a,uint32(l0)+28)
if b4!=a1{goto y
}
a3=l0+48
a4=1
a5=6
a6=9
b6=int32(*_u8(a,uint32(l0)+56))
if b6==10{goto z
}
e=a3
A:b8=int32(*_u8(a,uint32(e)+8))
if b8!=7{ab=e
ac=a6
ad=a4
ae=a5
goto n
}
C= *_i32(a,uint32(e))
b9= *_i32(a,uint32(C))
if uint32(b9)<2{goto j
}
ca=Fn13279(m,C)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=ca
cc=int32(*_u8(a,uint32(C)+4))
if cc&64!=0{goto j
}
cd= *_i32(a,uint32(C))
*_i32(a,uint32(C))=cd-1
ce=int32(*_u8(a,uint32(e)+8))
if ce==7{goto j
}
ab=e
ac=a6
ad=a4
ae=a5
n:Fn11503(m,ac,ad,0,ae,ab)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
k:m.G0=b+80
return
j:af= *_i32(a,uint32(l0)+16)
W=af-16
a7= *_i32(a,uint32(W))
if a7==0{goto B
}
if a7!=0{}
ag=af-8
*_i64(a,uint32(ag))=0
X=af-4
a9=0
ah= *_i32(a,uint32(e))
ba= *_i32(a,uint32(ah)+20)
if ba!=0{goto C
}
aY=a9
D:de= *_i32(a,uint32(W))
df=Fn36484(m,de,aY)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+72)=df
Fn36548(m,aY)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
bY= *_i32(a,uint32(b)+72)
*_i32(a,uint32(X))=0
*_i32(a,uint32(ag))=bY
switch bY{case 0,15,21,22,24,32:goto E
default:}
bZ= *_i32(a,uint32(W))
aZ=0
if bZ==aZ{a0=aZ
goto o
}
b0= *_i32(a,uint32(bZ)+540)
if b0==0{a0=aZ
goto o
}
di= *_i32(a,uint32(b0)+24)
a0=di
o: *_i32(a,uint32(X))=a0
*_i32(a,uint32(l1)+8)=2
goto k
y:a2=1
Fn11502(m,a2,a2)
a=m.M
b5=m.ExcPending
if b5==0{ab=V
ac=a1
ad=V
ae=V
goto n
}
a:return
z:b7= *_i32(a,uint32(a3))
e=b7+8
goto A
B:a8=0
Fn13876(m,a8,9058008,a8)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto k
C:ch= *_i32(a,uint32(ah)+8)
ci= *_i32(a,uint32(ah)+16)
f=ci
g=0
l=a9
h=V
bb=ba
F:cj=int32(*_u8(a,uint32(f+8)))
switch cj{case 0:T=g
B=l
U=h
goto i
default:case 7:goto G
}
bc=g+1
*_i32(a,uint32(b))=bc
Fn10898(m,0,2,8422570,b)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
T=bc
B=l
U=h
i:bX=bb-1
if bX!=0{f=f+(32-ch<<2&16)
g=T
l=B
h=U
bb=bX
goto F
}
aY=B
goto D
G:D= *_i32(a,uint32(f))
bd= *_i32(a,uint32(D)+24)
if 2<=bd{goto H
}
bS=l
bT=h
I:bU=2
*_i32(a,uint32(b)+48)=g+bU
Fn10898(m,0,bU,8459980,b+48)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bV=bS
bW=bT
J:T=g+1
B=bV
U=bW
goto i
H:ai=b+76
E= *_i32(a,uint32(D)+20)
cl=int32(*_u8(a,uint32(D)+8))
if cl&4!=0{goto K
}
if E!=0{goto L
}
*_i32(a,uint32(ai))=0
p:F= *_i32(a,uint32(f))
G=0
H= *_i32(a,uint32(F)+20)
n= *_i32(a,uint32(b+76))
cq= *_i32(a,uint32(F)+8)
bg=cq&4
if bg!=0{goto M
}
if uint32(H)<=uint32(n){o=G
goto b
}
ct= *_i32(a,uint32(F)+16)
aq=n
ar=ct+n<<5+8
N:cu=int32(*_u8(a,uint32(ar)))
if cu!=0{Y=aq
goto q
}
bi=aq+1
if H!=bi{aq=bi
ar=ar+32
goto N
}
o=G
b:I=o
O:if I==0{goto P
}
p= *_i32(a,uint32(f))
bl=b+76
c= *_i32(a,uint32(p)+20)
q= *_i32(a,uint32(bl))
cw= *_i32(a,uint32(p)+8)
bm=cw&4
if bm!=0{goto Q
}
av= -1
if uint32(c)<=uint32(q){s=av
goto c
}
cz= *_i32(a,uint32(p)+16)
aw=q
ax=cz+q<<5+8
R:cA=int32(*_u8(a,uint32(ax)))
if cA!=0{i=aw
bp=av
goto r
}
bo=aw+1
if c!=bo{aw=bo
ax=ax+32
goto R
}
s=av
c:if s!= -1{goto S
}
T:bx=g+1
*_i32(a,uint32(b)+32)=bx
Fn10898(m,0,2,9095880,b+32)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
T=bx
B=l
U=h
goto i
l: *_i32(a,uint32(ai))=an
goto p
s:an=E
goto l
L:co= *_i32(a,uint32(D)+16)
al=0
am=co+8
U:cp=int32(*_u8(a,uint32(am)))
if cp!=0{an=al
goto l
}
bf=al+1
if E!=bf{al=bf
am=am+32
goto U
}
goto s
V:cm= *_i32(a,uint32(D)+16)
aj=0
ak=cm+8
W:cn=int32(*_u8(a,uint32(ak)))
if cn!=0{an=aj
goto l
}
be=aj+1
if E!=be{aj=be
ak=ak+16
goto W
}
goto s
K:if E!=0{goto V
}
*_i32(a,uint32(ai))=0
goto p
q:if uint32(H)<=uint32(Y){o=G
goto b
}
bj= *_i32(a,uint32(F)+16)
if bg!=0{goto X
}
o=bj+Y<<5
goto b
M:if uint32(H)<=uint32(n){o=G
goto b
}
cr= *_i32(a,uint32(F)+16)
ao=n
ap=cr+n<<4+8
Y:cs=int32(*_u8(a,uint32(ap)))
if cs!=0{Y=ao
goto q
}
bh=ao+1
if H!=bh{ao=bh
ap=ap+16
goto Y
}
o=G
goto b
X:I=bj+Y<<4
goto O
P:bk=g+1
*_i32(a,uint32(b)+16)=bk
Fn10898(m,0,2,9095840,b+16)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
T=bk
B=l
U=h
goto i
Z:cL=int32(*_u8(a,uint32(I)+8))
if cL==6{goto aa
}
cO=Fn13655(m,I)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
j=cO
t:cQ=int32(*_u8(a,uint32(N)+8))
if cQ==4{goto ab
}
dk=Fn13641(m,N,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
b1=dk
ac:if bd!=2{goto ad
}
aV=h
bL=0
ae:bM=Fn36546(m,l,j+20,base.I32_wrap_i64(b1)&65535,bL,b+72)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
bN= *_i32(a,uint32(j)+4)
if bN&64!=0{goto m
}
da= *_i32(a,uint32(j))
bO=da-1
*_i32(a,uint32(j))=bO
if bO!=0{goto m
}
if bN&128!=0{goto af
}
Fn11415(m,j)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
m:bP= *_i32(a,uint32(b)+72)
*_i32(a,uint32(X))=0
*_i32(a,uint32(ag))=bP
switch bP{case 0,15,21,22,24,32:bV=bM
bW=aV
goto J
default:}
bQ= *_i32(a,uint32(W))
aW=0
if bQ==aW{aX=aW
goto u
}
bR= *_i32(a,uint32(bQ)+540)
if bR==0{aX=aW
goto u
}
dc= *_i32(a,uint32(bR)+24)
aX=dc
u: *_i32(a,uint32(X))=aX
bS=bM
bT=aV
goto I
r:if uint32(c)<=uint32(i){s=bp
goto c
}
bq=c-1
if bm!=0{goto ag
}
if i==bq{r=c
goto d
}
cC= *_i32(a,uint32(p)+16)
aA=cC+i<<5+40
aB=i+1
ah:cE=int32(*_u8(a,uint32(aA)))
if cE==0{goto ai
}
r=aB
d: *_i32(a,uint32(bl))=r
s=0
goto c
Q:as= -1
if uint32(c)<=uint32(q){s=as
goto c
}
cx= *_i32(a,uint32(p)+16)
at=q
au=cx+q<<4+8
aj:cy=int32(*_u8(a,uint32(au)))
if cy!=0{i=at
bp=as
goto r
}
bn=at+1
if c!=bn{at=bn
au=au+16
goto aj
}
s=as
goto c
ak:ay=cB+i<<4+24
az=i+1
al:cD=int32(*_u8(a,uint32(ay)))
if cD==0{goto am
}
r=az
goto d
ag:if i==bq{r=c
goto d
}
cB= *_i32(a,uint32(p)+16)
goto ak
am:br=az+1
if br!=c{ay=ay+16
az=br
goto al
}
r=c
goto d
ai:bs=aB+1
if bs!=c{aA=aA+32
aB=bs
goto ah
}
r=c
goto d
S:J= *_i32(a,uint32(f))
K=0
L= *_i32(a,uint32(J)+20)
t= *_i32(a,uint32(b+76))
cF= *_i32(a,uint32(J)+8)
bt=cF&4
if bt!=0{goto an
}
if uint32(L)<=uint32(t){u=K
goto e
}
cI= *_i32(a,uint32(J)+16)
aE=t
aF=cI+t<<5+8
ao:cJ=int32(*_u8(a,uint32(aF)))
if cJ!=0{Z=aE
goto v
}
bv=aE+1
if L!=bv{aE=bv
aF=aF+32
goto ao
}
u=K
e:N=u
ap:if N!=0{goto Z
}
goto T
v:if uint32(L)<=uint32(Z){u=K
goto e
}
bw= *_i32(a,uint32(J)+16)
if bt!=0{goto aq
}
u=bw+Z<<5
goto e
an:if uint32(L)<=uint32(t){u=K
goto e
}
cG= *_i32(a,uint32(J)+16)
aC=t
aD=cG+t<<4+8
ar:cH=int32(*_u8(a,uint32(aD)))
if cH!=0{Z=aC
goto v
}
bu=aC+1
if L!=bu{aC=bu
aD=aD+16
goto ar
}
u=K
goto e
aq:N=bw+Z<<4
goto ap
aa:O= *_i32(a,uint32(I))
cM=int32(*_u8(a,uint32(O)+4))
if cM&64!=0{j=O
goto t
}
cN= *_i32(a,uint32(O))
*_i32(a,uint32(O))=cN+1
j=O
goto t
ab:dj= *_i64(a,uint32(N))
b1=dj
goto ac
ad:v= *_i32(a,uint32(f))
by=b+76
d= *_i32(a,uint32(v)+20)
w= *_i32(a,uint32(by))
cS= *_i32(a,uint32(v)+8)
bz=cS&4
if bz!=0{goto as
}
aJ= -1
if uint32(d)<=uint32(w){y=aJ
goto f
}
cV= *_i32(a,uint32(v)+16)
aK=w
aL=cV+w<<5+8
at:cW=int32(*_u8(a,uint32(aL)))
if cW!=0{k=aK
bC=aJ
goto w
}
bB=aK+1
if d!=bB{aK=bB
aL=aL+32
goto at
}
y=aJ
f:if y!= -1{goto au
}
bK=h
av: *_i32(a,uint32(b)+64)=g+1
Fn10898(m,0,2,9095920,b- -64)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
S=bK
aw:c7=int32(*_u8(a,uint32(S)+8))
if c7==4{goto ax
}
dm=Fn13641(m,S,0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
b2=dm
ay:aV=S
bL=base.I32_wrap_i64(b2)
goto ae
w:if uint32(d)<=uint32(k){y=bC
goto f
}
bD=d-1
if bz!=0{goto az
}
if k==bD{x=d
goto g
}
cY= *_i32(a,uint32(v)+16)
aO=cY+k<<5+40
aP=k+1
aA:c0=int32(*_u8(a,uint32(aO)))
if c0==0{goto aB
}
x=aP
g: *_i32(a,uint32(by))=x
y=0
goto f
as:aG= -1
if uint32(d)<=uint32(w){y=aG
goto f
}
cT= *_i32(a,uint32(v)+16)
aH=w
aI=cT+w<<4+8
aC:cU=int32(*_u8(a,uint32(aI)))
if cU!=0{k=aH
bC=aG
goto w
}
bA=aH+1
if d!=bA{aH=bA
aI=aI+16
goto aC
}
y=aG
goto f
aD:aM=cX+k<<4+24
aN=k+1
aE:cZ=int32(*_u8(a,uint32(aM)))
if cZ==0{goto aF
}
x=aN
goto g
az:if k==bD{x=d
goto g
}
cX= *_i32(a,uint32(v)+16)
goto aD
aF:bE=aN+1
if bE!=d{aM=aM+16
aN=bE
goto aE
}
x=d
goto g
aB:bF=aP+1
if bF!=d{aO=aO+32
aP=bF
goto aA
}
x=d
goto g
au:P= *_i32(a,uint32(f))
Q=0
R= *_i32(a,uint32(P)+20)
z= *_i32(a,uint32(b+76))
c1= *_i32(a,uint32(P)+8)
bG=c1&4
if bG!=0{goto aG
}
if uint32(R)<=uint32(z){A=Q
goto h
}
c4= *_i32(a,uint32(P)+16)
aS=z
aT=c4+z<<5+8
aH:c5=int32(*_u8(a,uint32(aT)))
if c5!=0{aa=aS
goto x
}
bI=aS+1
if R!=bI{aS=bI
aT=aT+32
goto aH
}
A=Q
h:aU=A
aI:if aU!=0{S=aU
goto aw
}
bK=0
goto av
x:if uint32(R)<=uint32(aa){A=Q
goto h
}
bJ= *_i32(a,uint32(P)+16)
if bG!=0{goto aJ
}
A=bJ+aa<<5
goto h
aG:if uint32(R)<=uint32(z){A=Q
goto h
}
c2= *_i32(a,uint32(P)+16)
aQ=z
aR=c2+z<<4+8
aK:c3=int32(*_u8(a,uint32(aR)))
if c3!=0{aa=aQ
goto x
}
bH=aQ+1
if R!=bH{aQ=bH
aR=aR+16
goto aK
}
A=Q
goto h
aJ:aU=bJ+aa<<4
goto aI
ax:dl= *_i64(a,uint32(S))
b2=dl
goto ay
af:Fn38023(m,j)
a=m.M
goto m
E: *_i32(a,uint32(l1)+8)=3
goto k
}
func Fn4836(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,aa,ab,f,ac,ad,k,l,w,x,ae,af,ag,c,ah,b int32
var y,ai,aj,ak,al,am,an,g,z,ao,ap,aq,ar,A,n,as int32
var d,B,at,C,au,D,av,E,aw,F,G,H,o,I,ax,J int32
var ay,K,L,az,h,p,aA,q,r,aB,aC,N,s,aD,O,aE int32
var P,aF,aG,aH,aI,Q,aJ,R,i,t,S,j,T,e,U,V int32
var u,W,aK,v,aL,X,aM,Y,aN,aO int32
var aP,aQ,aR,aS,aT,aU int64
_,_=am,aF
Z=m.G0
aa=m.G4
if Z-aa<65536{goto j
}
ab=m.G0
f=ab-16
m.G0=f
ac= *_i32(a,uint32(l0)+28)
if ac!=0{goto k
}
*_i32(a,uint32(f)+12)=3558
k= *_i32(a,uint32(l0)+16)
l=k-16
w= *_i32(a,uint32(l))
if w==0{goto l
}
if w!=0{}
af=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=af
c= *_i32(a,uint32(l))
ah=m.G0
b=ah-400
m.G0=b
y=Fn36487(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
switch y{case 0,15,21,22,23,24,25,32,42:goto m
default:e=y
}
b:m.G0=b+400
if 4294967293<uint32(e-11){goto c
}
U=k-4
*_i32(a,uint32(U))=0
*_i32(a,uint32(k-8))=e
switch e{case 0,15,21,22,24,32:goto c
default:}
V= *_i32(a,uint32(l))
u=0
if V==u{v=u
goto f
}
W= *_i32(a,uint32(V)+540)
if W==0{v=u
goto f
}
aK= *_i32(a,uint32(W)+24)
v=aK
f: *_i32(a,uint32(U))=v
aL=int32(*_u8(a,uint32(l1)+9))
if aL==0{goto g
}
X= *_i32(a,uint32(l1))
aM= *_i32(a,uint32(X))
Y=aM-1
*_i32(a,uint32(X))=Y
if Y!=0{goto g
}
aN= *_i32(a,uint32(l1))
Fn13802(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
c:m.G0=f+16
return
j:base.Wasm_trap_unreachable()
for{}
k:Fn11501(m)
a=m.M
ad=m.ExcPending
if ad==0{goto c
}
a:return
l:x=0
Fn13876(m,x,9058008,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
m:aj=int32(*_u8(a,uint32(c)+1))
if aj&2!=0{goto n
}
am=Fn36565(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g=0
o: *_i32(a,uint32(b))=g
z=Fn37958(m,b+48,350,8447544,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if 350<=uint32(z){goto p
}
*_i32(a,uint32(b)+36)=4
*_i32(a,uint32(b)+28)=z
*_i32(a,uint32(b)+20)=16
*_i32(a,uint32(b)+32)=9836142
*_i32(a,uint32(b)+16)=9605160
*_i32(a,uint32(b)+24)=b+48
if c==0{goto q
}
ar= *_i32(a,uint32(c)+36)
A=ar
r:if A!=0{goto s
}
t: *_i32(a,uint32(b)+12)=0
L=Fn36503(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if L!=0{goto u
}
v:R=g+1
if R!=200{g=R
goto o
}
i=0
t= *_i32(a,uint32(c)+540)
if t==i{j=i
goto e
}
aT= *_i64(a,uint32(t)+8)
aU= *_i64(a,uint32(c)+112)
if aT!=aU{j=i
goto e
}
S= *_i32(a,uint32(t)+20)
if 42<uint32(S){j=1
goto e
}
j=base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(S))%64)))
e:if j&1!=0{goto w
}
T=i
x:e=T
goto b
n:ak=Fn36456(m,c,28,9381758,9554827,53)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=ak
goto b
p:ap=Fn36456(m,c,17,9373070,9542504,40)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=ap
goto b
q:A=0
goto r
s:n=0
y:if c==0{goto z
}
as= *_i32(a,uint32(c)+40)
d=as+n*16800
A:if base.B2i32(uint32(g)<64)==0{goto B
}
C:I=Fn36455(m,d,b+16,3,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
switch I{case 0,15,21,22,23,24,25,32,42:goto h
default:e=I
goto b
}
D:goto t
z:d=0
goto A
h:J=n+1
if c==0{goto E
}
ay= *_i32(a,uint32(c)+36)
K=ay
F:if uint32(J)<uint32(K){n=J
goto y
}
goto D
B:B=128
if d==0{o=B
goto i
}
if d!=0{goto G
}
C=255
H:if C==255{o=B
goto i
}
if d!=0{goto I
}
D=255
J:if d!=0{goto K
}
E=255
L:if d!=0{goto M
}
F=255
N:G=D|E<<8|F<<16
H=66583
o=base.B2i32(uint32(H)<uint32(G))-base.B2i32(uint32(G)<uint32(H))
i:if 0<=base.I32_extend8_s(o){goto h
}
goto C
G:at=int32(*_u8(a,uint32(d)+92))
C=at
goto H
I:au=int32(*_u8(a,uint32(d)+93))
D=au
goto J
K:av=int32(*_u8(a,uint32(d)+94))
E=av
goto L
M:aw=int32(*_u8(a,uint32(d)+92))
F=aw
goto N
E:K=0
goto F
u:h=L
O:p=Fn36535(m,h,b+48,350,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
switch p-9{case 0:goto P
default:e=p
goto b
case 12:goto d
case 16:goto Q
}
R:goto v
d:Q=Fn36503(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if Q!=0{h=Q
goto O
}
goto R
P:aP= *_i64(a,uint32(b)+48)
aQ= *_i64(a,uint32(b)+56)
aR= *_i64(a,uint32(b- -64))
aS=int64(*_u32(a,uint32(b+72)))
if aP^4998806806551153731|(aQ^7812699856749679186)|(aR^7020112502258231141|(aS^1684611170))!=0{e=p
goto b
}
Fn36467(m,h)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn36466(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto d
Q:q=5
S:r=q+1
aB=int32(*_i8(a,uint32(b+48+q)))
if uint32(aB-33)<94{q=r
goto S
}
aC=0
*_u8(a,uint32(b+r+47))=uint8(aC)
N=1
s=f+12
T:aD= *_i32(a,uint32(s))
O=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,b+48|5,r-6,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if O==0{goto U
}
aF=Fn36461(m,h,O,9400109)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto d
U:P=N-1
if P!=0{N=P
s=s+4
goto T
}
goto d
w:T=19
goto x
}
func Fn5242(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ac,a6,d,ad,a7,a8,ae,af,ag,ah,ai,y,r,a9,ba,z int32
var s,A,aj,bb,bc,ak,bd,al,am,an,be,bf,ao,t,bg,ap int32
var h,B,aq,bh,bi,bj,bk,ar,u,C,bl,bm,bn,bo,bp,as int32
var bq,br,bs,at,bt,bu,bv,bw,bx,by,bz,bA,D,bB,E,bC int32
var bD,bE,bF,bG,bH,bI,bJ,bK,bL,b,bM,bN,w,au,bO,bP int32
var F,av,bQ,G,H,aw,bR,bS,i,bT,j,bU,ax,ay,I,e int32
var J,az,bV,bW,bX,bY,aA,K,bZ,k,b0,b1,aB,g,b2,b3 int32
var x,b4,b5,L,b6,aC,N,O,P,aD,aE,aF,Q,aG,R,S int32
var aH,b7,T,aI,aJ,aK,b8,aL,aM,b9,U,ca,cb,cc,l,cd int32
var aN,aO,aP,f,ce,n,cf,aQ,V,cg,p,ch,aR,aS,W,c int32
var X,aT,ci,cj,ck,cl,aU,cm,aV,Y,aW,cn,o,aX,v,co int32
var cp,cq,aY,cr,cs,ct,cu,cv,cw,cx,q,cy,Z int32
var cz,cA,aZ,cB,a0,cC,a1,cD,cE,cF,cG,cH,cI,cJ,a2,cK int64
var a3,cL,aa,cM,cN,cO,a4,cP,a5,cQ,ab,cR,cS int64
var cT,cU float64
ac=0
a6=m.G0
d=a6-48
m.G0=d
ad= *(*int32)(unsafe.Add(a,_consts[46]))
a7= *(*int32)(unsafe.Add(a,_consts[47]))
if a7!=0{goto u
}
v:cz= *(*int64)(unsafe.Add(a,_consts[48]))
cA= *(*int64)(unsafe.Add(a,_consts[49]))
Fn11392(m,l0,cz,cA)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ae= *_i32(a,uint32(l0)+304)
if ae==0{goto d
}
af= *_i32(a,uint32(l0)+68)
if af==0{goto d
}
ag= *_i32(a,uint32(l0)+312)
ah=ag+ae<<4
ai= *_i32(a,uint32(l0)+72)
y=ag
r=ai
w:a9=int32(*_u8(a,uint32(r)+24))
if a9==145{goto x
}
am=y
y:an=r+28
if uint32(an)<uint32(ai+af*28){y=am
r=an
goto w
}
d: *(*int32)(unsafe.Add(a,_consts[46]))=ad
Fn5224(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[50]))
ao=bf+48
t= *_i32(a,uint32(l0))
aZ= *_i64(a,uint32(t)+8)
if aZ==0{goto z
}
a0=aZ
A:bg= *_i32(a,uint32(ao))
cC= *(*int64)(unsafe.Add(a,_consts[51]))
a1=cC^a0
cD=int64(*_u32(a,uint32(ao)+12))
cE=base.I64_rem_u_s(a1,cD)
ap= *_i32(a,uint32(bg+base.I32_wrap_i64(cE)<<2))
if ap!=0{goto B
}
C:u=0
k:if u==0{goto l
}
C= *_i32(a,uint32(u)+16)
bl=int32(*_u8(a,uint32(C)+296))
if bl!=0{goto l
}
if l1==0{goto m
}
bm=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if bm==1{goto D
}
E:Fn5243(m,l1,u)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
m:Fn5223(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn5163(m,l0,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
q=C
c:cy=1
*_u8(a,uint32(l2))=uint8(cy)
Z=q
n:m.G0=d+48
return Z
u: *(*int32)(unsafe.Add(a,_consts[46]))=ad|4096
goto v
a:return 0
x:ba= *_i32(a,uint32(r)+4)
z= *_i32(a,uint32(ba)+16)
s=y
F:A= *_i32(a,uint32(s+4))
if A==z{goto o
}
aj= *_i32(a,uint32(A)+16)
bb= *_i32(a,uint32(z)+16)
if aj==bb{goto G
}
H:ak=s+16
if uint32(ak)<uint32(ah){s=ak
goto F
}
goto d
I:bd= *_i32(a,uint32(r)+16)
*_i32(a,uint32(s+12))=bd
al=s+16
if uint32(ah)<=uint32(al){goto d
}
am=al
goto y
o:goto I
G:bc=Fn37983(m,A+20,z+20,aj)
a=m.M
if bc==0{goto o
}
goto H
l:as= *(*int32)(unsafe.Add(a,_consts[50]))
bq= *_i32(a,uint32(as)+56)
br= *_i32(a,uint32(as)+60)
if bq==br{goto J
}
Fn5225(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
D=Fn5201(m,l0,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
E=Fn5217(m,D)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[53]))=E
if E==0{goto K
}
if D!=0{goto L
}
M:Fn13316(m,27990280)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b=Fn5216(m,l0,1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn13313(m,27990280)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
w= *_i32(a,uint32(b))
if w==0{F=ac
goto p
}
au=w+20
bO=Fn38006(m,au,8683154)
a=m.M
if bO==0{F=ac
goto p
}
bP=Fn38006(m,au,9439340)
a=m.M
F=base.B2i32(bP==0)
p: *_u8(a,uint32(b)+297)=uint8(F)
av= *_i32(a,uint32(b)+316)
bQ= *_i32(a,uint32(b)+320)
G=av+bQ
H= *(*int32)(unsafe.Add(a,_consts[53]))
if G!=H{goto N
}
i=w
O:bT= *(*int32)(unsafe.Add(a,_consts[50]))
j=bT+48
a2= *_i64(a,uint32(i)+8)
if a2==0{goto P
}
a3=a2
Q:bU= *_i32(a,uint32(j))
cL= *(*int64)(unsafe.Add(a,_consts[51]))
aa=cL^a3
ax= *_i32(a,uint32(j)+12)
cM=base.I64_rem_u_s(aa,base.I64_extend_i32_u(ax))
ay=bU+base.I32_wrap_i64(cM)<<2
I= *_i32(a,uint32(ay))
if I!=0{goto R
}
S:K= *_i32(a,uint32(j)+8)
if ax!=K{goto T
}
aB=0
U:g=aB
q:if g==0{goto b
}
b2= *_i32(a,uint32(b))
*_i32(a,uint32(d)+16)=b2+20
Fn5134(m,3,9564007,d+16)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if l1==0{goto b
}
x= *_i32(a,uint32(l1)+16)
if 7<=uint32(x){goto V
}
W:L= *_i32(a,uint32(b))
if L==l1{goto b
}
b6= *_i32(a,uint32(L)+16)
if x==b6{goto X
}
Y:S= *(*int32)(unsafe.Add(a,_consts[54]))
if S==0{goto f
}
aH= *_i32(a,uint32(S)+4)
if aH<=0{goto f
}
b7= *_i32(a,uint32(S))
T=b7
aI=aH
Z:aJ= *_i32(a,uint32(T))
aK= *_i32(a,uint32(aJ)+12)
if uint32(l1)<uint32(aK){goto r
}
b8= *_i32(a,uint32(aJ)+4)
if uint32(aK+b8)<=uint32(l1){goto r
}
aM=1
aa:if aM!=0{f=l1
goto g
}
b9= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b9+1
U=Fn5233(m,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if l1==U{goto ab
}
if U==0{goto s
}
f=U
g:ce= *(*int32)(unsafe.Add(a,_consts[50]))
n=ce+48
cf=int32(*_u8(a,uint32(g)+20))
if cf!=1{p=g
goto ac
}
aQ=g
ad:V= *_i32(a,uint32(aQ)+16)
cg=int32(*_u8(a,uint32(V)+20))
if cg!=0{aQ=V
goto ad
}
p=V
ac:a4= *_i64(a,uint32(f)+8)
if a4==0{goto ae
}
a5=a4
af:ch= *_i32(a,uint32(n))
cQ= *(*int64)(unsafe.Add(a,_consts[51]))
ab=cQ^a5
aR= *_i32(a,uint32(n)+12)
cR=base.I64_rem_u_s(ab,base.I64_extend_i32_u(aR))
aS=ch+base.I32_wrap_i64(cR)<<2
W= *_i32(a,uint32(aS))
if W!=0{goto ag
}
ah:Y= *_i32(a,uint32(n)+8)
if aR!=Y{goto ai
}
aX=0
aj:v=aX
e:if v!=0{goto ak
}
Fn5134(m,4,9601286,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *(*int32)(unsafe.Add(a,_consts[54]))
aY=1
*_u8(a,uint32(cq)+16)=uint8(aY)
Fn5231(m,aY)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
b:ct= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+344)=(ct+7)& -8
Fn5223(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *(*int32)(unsafe.Add(a,_consts[47]))
if cv==0{q=b
goto c
}
Fn5169(m,b,1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if cx!=1{q=b
goto c
}
q=b
goto c
z:cB=Fn13772(m,t)
a=m.M
a0=cB
goto A
B:h=ap
al:cF= *_i64(a,uint32(h))
if cF!=a1{goto h
}
B= *_i32(a,uint32(h)+8)
if t!=B{goto am
}
an:bj=int32(*_u8(a,uint32(h)+20))
if bj!=1{goto ao
}
bk= *_i32(a,uint32(h)+16)
u=bk
goto k
h:ar= *_i32(a,uint32(h)+12)
if ar!=0{h=ar
goto al
}
goto C
am:aq= *_i32(a,uint32(B)+16)
bh= *_i32(a,uint32(t)+16)
if aq!=bh{goto h
}
bi=Fn37983(m,B+20,t+20,aq)
a=m.M
if bi!=0{goto h
}
goto an
ao:u=h
goto k
D:cG= *_i64(a,uint32(l0)+288)
cH= *_i64(a,uint32(C)+288)
if cG!=cH{goto m
}
goto E
J:Fn5134(m,4,9601286,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[54]))
bt=1
*_u8(a,uint32(at)+16)=uint8(bt)
cT= *(*float64)(unsafe.Add(a,_consts[56]))
bu= *_i32(a,uint32(at)+12)
cI= *(*int64)(unsafe.Add(a,_consts[57]))
if base.F64_le(cT,base.F64_div(base.F64_convert_i32_u(bu),base.F64_convert_i64_s(cI)))!=0{goto ap
}
aq:Fn5223(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *(*int32)(unsafe.Add(a,_consts[47]))
if bx==0{goto ar
}
by=Fn5244(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
q=by
goto c
ap:Fn5232(m,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto aq
ar:Z=l0
goto n
K:Fn13313(m,27990280)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
cU= *(*float64)(unsafe.Add(a,_consts[56]))
bE= *(*int32)(unsafe.Add(a,_consts[54]))
bF= *_i32(a,uint32(bE)+12)
cJ= *(*int64)(unsafe.Add(a,_consts[57]))
if base.F64_le(cU,base.F64_div(base.F64_convert_i32_u(bF),base.F64_convert_i64_s(cJ)))!=0{goto as
}
at:Fn5223(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *(*int32)(unsafe.Add(a,_consts[47]))
if bI==0{goto au
}
bJ=Fn5244(m,l0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
q=bJ
goto c
as:Fn5232(m,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto at
au:Z=l0
goto n
L:base.MemoryFill(m,E,int32(0),D)
goto M
N: *_i32(a,uint32(d)+36)=av
*_i32(a,uint32(d)+32)=w+20
*_i32(a,uint32(d)+40)=G
*_i32(a,uint32(d)+44)=H
if uint32(G)<uint32(H){goto av
}
aw=2
aw:Fn5134(m,aw,9723131,d+32)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b))
i=bS
goto O
av:aw=1
goto aw
P:cK=Fn13772(m,i)
a=m.M
a3=cK
goto Q
R:e=I
ax:cN= *_i64(a,uint32(e))
if cN!=aa{goto i
}
J= *_i32(a,uint32(e)+8)
if i!=J{goto ay
}
az:bX=int32(*_u8(a,uint32(e)+20))
if bX==1{goto aA
}
*_i32(a,uint32(e)+16)=b
g=e
goto q
i:aA= *_i32(a,uint32(e)+12)
if aA!=0{e=aA
goto ax
}
goto S
ay:az= *_i32(a,uint32(J)+16)
bV= *_i32(a,uint32(i)+16)
if az!=bV{goto i
}
bW=Fn37983(m,J+20,i+20,az)
a=m.M
if bW!=0{goto i
}
goto az
aA:bY= *_i32(a,uint32(e)+16)
*_i32(a,uint32(bY)+16)=b
g=e
goto q
T: *_i32(a,uint32(j)+8)=K+1
bZ= *_i32(a,uint32(j)+4)
k=bZ+K*24
b0= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=b0+1
b1=0
*_i32(a,uint32(k)+12)=I
*_u8(a,uint32(k)+20)=uint8(b1)
*_i32(a,uint32(k)+16)=b
*_i32(a,uint32(k)+8)=i
*_i64(a,uint32(k))=aa
*_i32(a,uint32(ay))=k
aB=k
goto U
V:b4= *_i32(a,uint32(l1)+20)
b5= *_i32(a,uint32(l1+23))
if b4^1918986352|(b5^791624306)==0{goto b
}
goto W
X:aC=20
N=0
if x==N{R=N
goto t
}
O=L+aC
P=l1+aC
aD=x
aB:aE=int32(*_u8(a,uint32(O)))
aF=int32(*_u8(a,uint32(P)))
if aE==aF{goto aC
}
R=aE-aF
t:if R==0{goto b
}
goto Y
aC:Q=1
aG=aD-Q
if aG!=0{O=O+Q
P=P+Q
aD=aG
goto aB
}
R=N
goto t
s:Fn5231(m,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
f:aM=0
goto aa
r:aL=aI-1
if aL!=0{T=T+4
aI=aL
goto Z
}
goto f
ab:cb= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cb-1
cc= *_i32(a,uint32(l1)+16)
l=Fn5217(m,(cc+28)&-8)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if l==0{goto s
}
*_i64(a,uint32(l))=369367187458
cO= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l)+8)=cO
aN= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l)+16)=aN
aO=aN+1
if aO==0{f=l
goto g
}
aP=20
base.MemoryCopy(m,l+aP,l1+aP,aO)
f=l
goto g
ae:cP=Fn13772(m,f)
a=m.M
a5=cP
goto af
ag:c=W
aD:cS= *_i64(a,uint32(c))
if cS!=ab{goto j
}
X= *_i32(a,uint32(c)+8)
if f!=X{goto aE
}
aF:ck=int32(*_u8(a,uint32(c)+20))
if ck==1{goto aG
}
if p!=0{goto aH
}
*_i32(a,uint32(c)+16)=g
v=c
goto e
j:aV= *_i32(a,uint32(c)+12)
if aV!=0{c=aV
goto aD
}
goto ah
aE:aT= *_i32(a,uint32(X)+16)
ci= *_i32(a,uint32(f)+16)
if aT!=ci{goto j
}
cj=Fn37983(m,X+20,f+20,aT)
a=m.M
if cj!=0{goto j
}
goto aF
aG:if p==0{cl= *_i32(a,uint32(c)+16)
*_i32(a,uint32(cl)+16)=g
v=c
goto e
}
*_i32(a,uint32(c)+16)=p
v=c
goto e
aH:aU=1
*_u8(a,uint32(c)+20)=uint8(aU)
*_i32(a,uint32(c)+16)=p
cm= *_i32(a,uint32(n)+16)
*_i32(a,uint32(n)+16)=cm-aU
v=c
goto e
ai:aW=1
*_i32(a,uint32(n)+8)=Y+aW
cn= *_i32(a,uint32(n)+4)
o=cn+Y*24
*_i32(a,uint32(o)+12)=W
*_u8(a,uint32(o)+20)=uint8(aW)
*_i32(a,uint32(o)+16)=p
*_i32(a,uint32(o)+8)=f
*_i64(a,uint32(o))=ab
*_i32(a,uint32(aS))=o
aX=o
goto aj
ak: *_i32(a,uint32(d))=l1+20
Fn5134(m,3,9563881,d)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto b
goto b
}
func Fn5292(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,am,b,l,an,s,ao,C,ap,aq,t,D,E,F,ar,as int32
var u,v,G,at,au,av,h,H,aw,n,d,ax,c,i,I,r int32
var w,J,K,o,ay,az,aA,aB,L,N,O,P,x,Q,R,S int32
var T,U,V,g,W,X,Y,Z,aa,ab,ac,ad,f,aC,aD,ae int32
var af,y,z,A,B,aE int32
var ag,p,aF,aG,ah,ai,aH,j,k,q,aj,aI,ak,aJ,aK,aL int64
var al,aM,aN int64
e=0
ag=0
am=m.G0
b=am-80
m.G0=b
*_i64(a,uint32(b)+72)=ag
*_i64(a,uint32(b)+64)=ag
p=4
*_i64(a,uint32(b)+56)=p
l= *_i32(a,uint32(l0)+28)
if 6<=uint32(l){goto j
}
if l==0{h=e
j=p
goto c
}
s=l0+48
ao=int32(*_u8(a,uint32(l0)+56))
if ao==4{goto k
}
C=1
ap=Fn11526(m,s,b+72,C)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap==0{ae=s
af=C
goto f
}
l:if l==1{h=e
j=p
goto c
}
t=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D!=4{goto m
}
aG= *_i64(a,uint32(t))
ah=aG
n: *_i64(a,uint32(b)+64)=ah
o:if uint32(l)<3{goto p
}
u=l0+80
if l==3{h=u
j=p
goto c
}
v=l0+96
G=4
at=int32(*_u8(a,uint32(l0)+104))
if at==G{goto q
}
au=Fn11526(m,v,b+56,4)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if au==0{ae=v
af=G
goto f
}
aH= *_i64(a,uint32(b)+56)
h=u
j=aH
c:k=0
*_i64(a,uint32(b)+8)=k
H=0
*(*int32)(unsafe.Add(a,_consts[10]))=H
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+48)=k
aw= *_i32(a,uint32(b)+72)
n= *_i32(a,uint32(b)+64)
d=b+8
ax=m.G0
c=ax-48
m.G0=c
i=base.I32_wrap_i64(j)
if i&-16777232!=0{goto r
}
I=i&14
s:if I==0{goto t
}
r= -1
switch aw{case 0:w=r
goto d
case 1:goto u
case 2:goto v
default:}
*(*int32)(unsafe.Add(a,_consts[10]))=28
f=r
a:m.G0=c+48
if f== -1{goto w
}
Fn5293(m,17,b+8,h)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(l1)+8)=3
g:m.G0=b+80
return
e:Fn11503(m,B,z,0,A,y)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto g
j:Fn11502(m,0,5)
a=m.M
an=m.ExcPending
if an==0{y=e
z=e
A=e
B=1
goto e
}
b:return
f:y=ae
z=af
A=0
B=9
goto e
k:aF= *_i64(a,uint32(s))
*_i64(a,uint32(b)+72)=aF
goto l
m:E=1
if D==E{ah=0
goto n
}
F=2
ar=Fn11526(m,t,b- -64,F)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar!=0{goto o
}
y=t
z=F
A=E
B=9
goto e
p:h=0
j=p
goto c
q:ai= *_i64(a,uint32(v))
*_i64(a,uint32(b)+56)=ai
h=u
j=ai
goto c
r:I=H
goto s
t: *(*int32)(unsafe.Add(a,_consts[10]))=28
f= -1
goto a
d:q=0
*_i64(a,uint32(c)+8)=q
*_i64(a,uint32(c))=q
*_i32(a,uint32(c)+44)=0
*_i64(a,uint32(c)+32)=q
*_i64(a,uint32(c)+24)=q
*_i64(a,uint32(c)+16)=q
J=i&4
if J!=0{goto x
}
K=3
h:o=m.Gophper.Proc_wait(m,w,K,c+44,c+16)
a=m.M
if o== -27{goto y
}
if 0<o{goto z
}
x=0
if x<=o{Q=x
R=x
S=e
T=e
U=e
V=e
goto i
}
A: *(*int32)(unsafe.Add(a,_consts[10]))=0-o
f= -1
goto a
B:w=0-n
goto d
v:if n<0{goto C
}
if n!=1{goto B
}
*(*int32)(unsafe.Add(a,_consts[10]))=12
f=r
goto a
u:if 0<n{w=n
goto d
}
*(*int32)(unsafe.Add(a,_consts[10]))=28
f= -1
goto a
C: *(*int32)(unsafe.Add(a,_consts[10]))=28
f=r
goto a
x:K=i&1|int32(uint32(i)>>23)
goto h
i:if J==0{goto D
}
W=Q
X=o
Y=R
Z=S
aa=T
ab=U
ac=V
E:if d==0{goto F
}
*_i32(a,uint32(d)+28)=aa
*_i32(a,uint32(d)+24)=ab
*_i32(a,uint32(d)+20)=Y
*_i32(a,uint32(d)+16)=W
*_i32(a,uint32(d)+12)=X
*_i32(a,uint32(d)+8)=Z
ad=0
*_i32(a,uint32(d)+4)=ad
*_i32(a,uint32(d))=ac
aM= *_i64(a,uint32(c))
*_i64(a,uint32(d)+32)=aM
aN= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d)+40)=aN
f=ad
goto a
y:ay=Fn14117(m)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay!=0{goto h
}
goto A
z:aj=0
*_i64(a,uint32(c))=aj
*_i64(a,uint32(c)+8)=aj
aA= *_i32(a,uint32(c)+44)
aB=Fn14085(m)
a=m.M
L= *_i32(a,uint32(c)+44)
N=L&127
if N!=0{goto G
}
O=int32(uint32(L)>>8)&255
H:if aA&127!=0{goto I
}
P=1
J:aI= *_i64(a,uint32(c)+24)
ak=10000
aJ=base.I64_div_s(aI,ak)
aK= *_i64(a,uint32(c)+16)
aL=base.I64_div_s(aK,ak)
Q=aB
R=O
S=P
T=base.I32_wrap_i64(aJ)
U=base.I32_wrap_i64(aL)
V=17
goto i
G:O=N
goto H
I:P=2
goto J
D:if i&1!=0{al=0
*_i64(a,uint32(c)+8)=al
*_i64(a,uint32(c))=al
g=0
W=g
X=g
Y=g
Z=g
aa=g
ab=g
ac=g
goto E
}
*(*int32)(unsafe.Add(a,_consts[10]))=12
f= -1
goto a
F:f=0
goto a
w:aC= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[58]))=aC
*_i32(a,uint32(l1)+8)=2
goto g
}
func Fn5375(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,ab,ac,ad,b,v,w,ae,x,y,z,A,B,C,D,E int32
var af,k,d,h,ag,ah,ai,aj,e,l,F,ak,c,al,G,am int32
var an,ao,r,H,i,ap,aq,s,I,ar,as,at,t,J,au,f int32
var K,L,n,av,aw,o,N,O,ax,u,ay,P,az,aA,aB,aC int32
var aD,Q,aE,R,p,g,S,aF,T,aG,U,aH,aI,aJ,q,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,V,W,aV,aW,aX,aY int32
var aZ,a0,a1,a2,X,a3,a4,a5,a6,a7,a8,a9,ba,Y int32
var bb,Z,aa int64
_=am
j=0
ab=m.G0
ac=m.G4
if ab-ac<65536{goto l
}
ad=m.G0
b=ad-80
m.G0=b
v= *_i32(a,uint32(l0)+28)
if 2<=uint32(v){goto m
}
if v==0{k=j
goto c
}
y=l0+48
z=7
A=int32(*_u8(a,uint32(l0)+56))
if A==z{goto n
}
if A==1{k=j
goto c
}
B=9
C=y
D=z
E=1
o:Fn11503(m,B,E,0,D,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:m.G0=b+80
return
l:base.Wasm_trap_unreachable()
for{}
c:d= *_i32(a,uint32(l0)+16)
h=d-32
ag= *_i32(a,uint32(h))
if ag==0{goto p
}
e=d-82
l=int32(*_u16(a,uint32(e)))
if l&16!=0{goto q
}
c=d-96
if l&1==0{r=l
goto f
}
al= *_i32(a,uint32(c))
G= *_i32(a,uint32(al)+40)
if G==0{r=l
goto f
}
am=m.T0[G].(func(*base.Module,int32)int32)(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=int32(*_u16(a,uint32(e)))
r=ao
f:H=r|32
*_u16(a,uint32(e))=uint16(H)
i=d-88
ap= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(i))=ap
aq=int32(*(*uint16)(unsafe.Add(a,_consts[60])))
*_u16(a,uint32(i)+4)=uint16(aq)
if k!=0{goto r
}
R=H
s:if R&12==0{goto t
}
aM=Fn5377(m,c,2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto d
}
aO=Fn37990(m,i,9432357)
a=m.M
if aO!=0{goto u
}
v: *_i32(a,uint32(l1)+8)=2
goto b
m:w=1
Fn11502(m,0,w)
a=m.M
ae=m.ExcPending
if ae==0{x=0
B=w
C=x
D=j
E=x
goto o
}
a:return
n:k=y
goto c
p:ah= *_i32(a,uint32(d)+16)
ai= *_i32(a,uint32(ah)+4)
*_i32(a,uint32(b))=ai+20
Fn13876(m,0,9022203,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
q:F=0
Fn13876(m,F,8852646,F)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
d:aR= *_i32(a,uint32(c))
aS= *_i32(a,uint32(aR)+4)
aT=m.T0[aS].(func(*base.Module,int32)int32)(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto w
}
a8=Fn37990(m,i,9432357)
a=m.M
if a8!=0{goto x
}
g: *_i32(a,uint32(l1)+8)=2
goto b
r:s=d-80
I= *_i32(a,uint32(s))
if I!=0{goto y
}
z:t= *_i32(a,uint32(k))
J= *_i32(a,uint32(t)+20)
if J!=0{goto A
}
B:aE=int32(*_u16(a,uint32(e)))
R=aE
goto s
y:Fn13313(m,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(s))
Fn11459(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(s))=0
goto z
A:au= *_i32(a,uint32(t)+16)
f=au
K=0
L=J
n=j
C:av=int32(*_u8(a,uint32(t)+8))
if av&4!=0{goto D
}
aw= *_i32(a,uint32(f)+24)
bb= *_i64(a,uint32(f)+16)
o=aw
Z=bb
N=n
O=f+32
E:ax=int32(*_u8(a,uint32(f)+8))
if ax==0{goto h
}
base.MemoryFill(m,b+8,int32(0),int32(72))
if o!=0{goto F
}
aa=Z
G: *_i32(a,uint32(b)+72)=2
*_i64(a,uint32(b)+40)=aa
u= *_i32(a,uint32(f))
ay= *_i32(a,uint32(f)+4)
P= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+16)=P
*_i32(a,uint32(b)+12)=ay
*_i32(a,uint32(b)+8)=u
if P&65280!=0{goto H
}
I:aA=Fn5376(m,b+8,c,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto h
}
aC=int32(*_u8(a,uint32(b)+16))
if aC!=0{goto J
}
K: *_i32(a,uint32(l1)+8)=2
goto b
D:o=K
Z=base.I64_extend_i32_u(n)
N=n+1
O=f+16
goto E
h:Q=L-1
if Q!=0{f=O
K=o
L=Q
n=N
goto C
}
goto B
F: *_i32(a,uint32(b)+48)=o
aa= -1
goto G
H:az= *_i32(a,uint32(u))
*_i32(a,uint32(u))=az+1
goto I
J:Fn13803(m,b+8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto K
t:p=d-12
g= *_i32(a,uint32(p))
if g!=0{goto L
}
M:U=d-16
aH= *_i32(a,uint32(U))
aI=Fn5430(m,c,aH,p)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
switch aI+1{case 0:goto N
case 1:goto O
default:goto d
}
L:S= *_i32(a,uint32(g)+4)
if S&64!=0{goto e
}
aF= *_i32(a,uint32(g))
T=aF-1
*_i32(a,uint32(g))=T
if T!=0{goto e
}
if S&128!=0{goto P
}
Fn11415(m,g)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e: *_i32(a,uint32(p))=0
goto M
P:Fn38023(m,g)
a=m.M
goto e
N: *_i32(a,uint32(l1)+8)=2
goto b
O:q= *_i32(a,uint32(U))
aK=int32(*_u8(a,uint32(q)+4))
if aK&64==0{goto Q
}
R: *_i32(a,uint32(p))=q
goto d
Q:aL= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aL+1
goto R
u:aP= *_i32(a,uint32(h))
Fn5343(m,aP,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto v
i: *_i32(a,uint32(l1)+8)=Y
goto b
w:V=int32(*_u16(a,uint32(e)))
W=V&65503
*_u16(a,uint32(e))=uint16(W)
if V&1!=0{goto j
}
aV= *_i32(a,uint32(h))
aW=int32(*_u8(a,uint32(aV)+16))
if aW&8==0{goto k
}
aX= *_i32(a,uint32(d-68))
if aX!=0{goto k
}
aY=Fn5373(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=int32(*_u16(a,uint32(e)))
a1=a0|1
*_u16(a,uint32(e))=uint16(a1)
if aY==0{Y=2
goto i
}
j:X=3
a3=Fn5377(m,c,X)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{Y=X
goto i
}
a5=Fn37990(m,i,9432357)
a=m.M
if a5!=0{goto S
}
T: *_i32(a,uint32(l1)+8)=2
goto b
k:a2=W|1
*_u16(a,uint32(e))=uint16(a2)
goto j
S:a6= *_i32(a,uint32(h))
Fn5343(m,a6,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto T
x:a9= *_i32(a,uint32(h))
Fn5343(m,a9,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto g
goto g
}
func Fn5578(m*base.Module,l0 int32){a:=m.M
var n,t,g,u,v,c,w,x,y,f,z,o,A,h,B,C int32
var D,i,E,p,F,j,G,q,H,k,I,r,J,d,K,L int32
var N,b,O,P,Q,l,R,s,S,e,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int64
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int64
n=0
base.MemoryFill(m,l0,n,int32(264))
Fn13253(m,l0+208,n,n,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=Fn11413(m,48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(g)+16)=22
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=644245094401
v=0
*_u8(a,uint32(g)+42)=uint8(v)
*_i32(a,uint32(l0)+44)=g
V= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(g)+20)=V
W= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(g)+28)=W
X= *(*int64)(unsafe.Add(a,_consts[63]))
*_i64(a,uint32(g)+34)=X
c=Fn11413(m,64)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(c)+16)=43
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
x=0
*_u8(a,uint32(c)+63)=uint8(x)
*_i32(a,uint32(l0)+48)=c
Y= *(*int64)(unsafe.Add(a,_consts[64]))
*_i64(a,uint32(c)+20)=Y
Z= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(c)+28)=Z
aa= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(c)+36)=aa
ab= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(c)+44)=ab
ac= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(c)+52)=ac
y= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(c)+59)=y
f=Fn11413(m,56)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
o=32
*_i32(a,uint32(f)+16)=o
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=644245094401
A=0
*_u8(a,uint32(f)+52)=uint8(A)
*_i32(a,uint32(l0)+52)=f
ad= *(*int64)(unsafe.Add(a,_consts[70]))
*_i64(a,uint32(f)+20)=ad
ae= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(f)+28)=ae
af= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(f)+36)=af
ag= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(f)+44)=ag
h=Fn11413(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(h)+16)=11
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=644245094401
C=0
*_u8(a,uint32(h)+31)=uint8(C)
*_i32(a,uint32(l0)+56)=h
ah= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(h)+20)=ah
D= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(h)+27)=D
i=Fn11413(m,136)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
p=109
*_i32(a,uint32(i)+16)=p
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=644245094401
base.MemoryCopy(m,i+20,int32(8768045),p)
*_i32(a,uint32(l0)+60)=i
F=0
*_u8(a,uint32(i)+129)=uint8(F)
j=Fn11413(m,704)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=679
*_i32(a,uint32(j)+16)=q
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=644245094401
base.MemoryCopy(m,j+20,int32(8768155),q)
*_i32(a,uint32(l0)+64)=j
H=0
*_u8(a,uint32(j)+699)=uint8(H)
k=Fn11413(m,216)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r=188
*_i32(a,uint32(k)+16)=r
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=644245094401
base.MemoryCopy(m,k+20,int32(8815854),r)
*_i32(a,uint32(l0)+68)=k
J=0
*_u8(a,uint32(k)+208)=uint8(J)
d=Fn11413(m,72)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(d)+16)=44
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=644245094401
L=0
*_u8(a,uint32(d)+64)=uint8(L)
*_i32(a,uint32(l0)+72)=d
ai= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(d)+20)=ai
aj= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(d)+28)=aj
ak= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(d)+36)=ak
al= *(*int64)(unsafe.Add(a,_consts[79]))
*_i64(a,uint32(d)+44)=al
am= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(d)+52)=am
N= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(d)+60)=N
b=Fn11413(m,80)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+16)=57
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
an= *(*int64)(unsafe.Add(a,_consts[82]))
*_i64(a,uint32(b)+20)=an
ao= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b)+28)=ao
ap= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(b)+36)=ap
aq= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(b)+44)=aq
ar= *(*int64)(unsafe.Add(a,_consts[86]))
*_i64(a,uint32(b)+52)=ar
as= *(*int64)(unsafe.Add(a,_consts[87]))
*_i64(a,uint32(b)+60)=as
at= *(*int64)(unsafe.Add(a,_consts[88]))
*_i64(a,uint32(b)+68)=at
P=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
*_u8(a,uint32(b)+76)=uint8(P)
*_i32(a,uint32(l0)+76)=b
Q=0
*_u8(a,uint32(b)+77)=uint8(Q)
l=Fn11413(m,560)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
s=537
*_i32(a,uint32(l)+16)=s
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=644245094401
base.MemoryCopy(m,l+20,int32(8816043),s)
*_i32(a,uint32(l0)+80)=l
S=0
*_u8(a,uint32(l)+557)=uint8(S)
e=Fn11413(m,64)
a=m.M
T=m.ExcPending
if T==0{*_i32(a,uint32(e)+16)=40
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
U=0
*_u8(a,uint32(e)+60)=uint8(U)
*_i32(a,uint32(l0)+84)=e
au= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(e)+20)=au
av= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(e)+28)=av
aw= *(*int64)(unsafe.Add(a,_consts[92]))
*_i64(a,uint32(e)+36)=aw
ax= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(e)+44)=ax
ay= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(e)+52)=ay
return
}
a:return
}
func Fn6376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,aP,b,r,aQ,s,aR,aS,S,T,aT,U,V,t,aU,i int32
var W,X,Y,aV,g,Z,u,aa,ab,ac,aW,j,k,l,n,aX int32
var aY,c,v,d,aZ,ad,a0,w,ae,x,a1,h,af,y,z,ag int32
var a2,ah,a3,ai,A,aj,B,a4,ak,C,D,al,a5,am,a6,an int32
var E,ao,F,a7,ap,G,H,aq,a8,ar,a9,as,I,at,J,au int32
var ba,K,av,aw,ax,ay,az,aA,aB,aC,aD,aE,L,N,O,o int32
var P,Q,R,bb,bc,bd,be,aF,bf,aG,bg,p,aH,bh,bi,aI int32
var bj,bk,bl,aJ,bm,bn,bo,aK,bp,aL,bq,br,q,aM,bs,bt int32
var aN,bu,bv,bw,bx,aO,by,bz,bA,bB,e int32
f=0
aP=m.G0
b=aP-32
m.G0=b
*_i32(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=0
*_u16(a,uint32(b)+14)=uint16(f)
r= *_i32(a,uint32(l0)+28)
if uint32(r-5)<=4294967292{goto s
}
s=l0+48
aR=int32(*_u8(a,uint32(l0)+56))
if aR==6{goto t
}
S=1
T=Fn11520(m,s,S)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if T!=0{U=T
goto j
}
j=s
k=4
l=S
n=9
c:Fn11503(m,n,l,0,k,j)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e= -1
b:m.G0=b+32
return e
e:bb=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,N+P,l2,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn6526(m,b+16,U,l1,l5)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn6520(m,b+16,L)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
aF= *_i32(a,uint32(i)+20)
if aF!=0{goto u
}
v:if Q!=0{goto f
}
Fn6484(m,b+16,9207132,7)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aL= *_i32(a,uint32(o)+20)
if aL==0{goto f
}
bq= *_i32(a,uint32(o)+8)
br= *_i32(a,uint32(o)+16)
q=br
aM=aL
w:bs=int32(*_u8(a,uint32(q+8)))
switch bs{case 0:goto k
default:aN=q
case 10:goto x
}
y:bu=Fn6374(m,b+16,aN)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!= -1{goto k
}
bw= *_i32(a,uint32(b)+16)
Fn11415(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
e= -1
goto b
l:aE=0
L=az
N=aA
O=aE
o=aD
P=aE
Q=aB
R=aC
goto e
m:ay=1
az=aw
aA=ax
aB=ay
aC=ay
aD=0
goto l
n:a1= *_i32(a,uint32(c)+16)
if a1!=3{goto g
}
h=c+20
af=9252758
if h==af{goto z
}
y=h
z=af
ag=3
A:a2=int32(*_u8(a,uint32(y)))
ah=int32(*_u8(a,uint32(a2)+uint32(_consts[95])))
a3=int32(*_u8(a,uint32(z)))
ai=int32(*_u8(a,uint32(a3)+uint32(_consts[95])))
if ah==ai{goto B
}
B=ah-ai
o:if B==0{goto h
}
a4= *_i32(a,uint32(c)+16)
if a4!=3{goto g
}
ak=9249447
if h==ak{goto C
}
C=h
D=ak
al=3
D:a5=int32(*_u8(a,uint32(C)))
am=int32(*_u8(a,uint32(a5)+uint32(_consts[95])))
a6=int32(*_u8(a,uint32(D)))
an=int32(*_u8(a,uint32(a6)+uint32(_consts[95])))
if am==an{goto E
}
F=am-an
p:if F==0{goto h
}
a7= *_i32(a,uint32(c)+16)
if a7!=3{goto g
}
ap=9176236
if h==ap{goto F
}
G=h
H=ap
aq=3
G:a8=int32(*_u8(a,uint32(G)))
ar=int32(*_u8(a,uint32(a8)+uint32(_consts[95])))
a9=int32(*_u8(a,uint32(H)))
as=int32(*_u8(a,uint32(a9)+uint32(_consts[95])))
if ar==as{goto H
}
J=ar-as
q:if J==0{goto h
}
g:au=0
Fn10898(m,au,2,9575860,au)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
e=v
goto b
I:if c!=0{x=0
goto n
}
aw=d
ax=d+2
goto m
J:if c!=0{x=g
goto n
}
ae=1
az=d
aA=d<<(uint(ae)%32)+3
aB=0
aC=ae
aD=g
goto l
K:w= *_i32(a,uint32(i)+24)
if w==0{goto L
}
aw=w
ax=w+2
goto m
d:v= -1
d= *_i32(a,uint32(i)+24)
if d==0{e=v
goto b
}
if g==0{goto I
}
aZ= *_i32(a,uint32(g)+24)
if aZ==d{goto J
}
ad=0
Fn10898(m,ad,2,9600999,ad)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
e=v
goto b
M:aY= *_i32(a,uint32(u))
c=aY
goto d
s:Fn11502(m,2,4)
a=m.M
aQ=m.ExcPending
if aQ==0{j=f
k=f
l=f
n=1
goto c
}
a:return 0
j:V=l0- -64
t=9
aU=int32(*_u8(a,uint32(l0)+72))
if aU!=7{goto N
}
i= *_i32(a,uint32(V))
if r==2{goto K
}
W=l0+80
X=7
Y=int32(*_u8(a,uint32(l0)+88))
if Y!=X{goto O
}
aV= *_i32(a,uint32(W))
g=aV
P:Z=0
if r!=4{c=Z
goto d
}
u=l0+96
aa=int32(*_u8(a,uint32(l0)+104))
if aa==6{goto M
}
if aa==1{c=Z
goto d
}
ab=4
ac=Fn11520(m,u,ab)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if ac!=0{c=ac
goto d
}
j=u
k=5
l=ab
n=t
goto c
t:aS= *_i32(a,uint32(s))
U=aS
goto j
N:j=V
k=6
l=2
n=t
goto c
O:if Y==1{g=0
goto P
}
j=W
k=X
l=3
n=t
goto c
L:e= -1
goto b
h:K=2
av=d+K
if g==0{goto Q
}
L=d
N=d+av+1
O=c
o=x
P=K
Q=0
R=f
goto e
z:B=0
goto o
R:B=0
goto o
B:A=1
aj=ag-A
if aj!=0{y=y+A
z=z+A
ag=aj
goto A
}
goto R
C:F=0
goto p
S:F=0
goto p
E:E=1
ao=al-E
if ao!=0{C=C+E
D=D+E
al=ao
goto D
}
goto S
F:J=0
goto q
T:J=0
goto q
H:I=1
at=aq-I
if at!=0{G=G+I
H=H+I
aq=at
goto G
}
goto T
Q:L=d
N=av
O=c
o=x
P=K
Q=1
R=f
goto e
u:bf= *_i32(a,uint32(i)+8)
if l5!=0{goto U
}
aG=0
V:bg= *_i32(a,uint32(i)+16)
p=bg
aH=aF
W:bh=int32(*_u8(a,uint32(p+8)))
switch bh{case 0:goto i
default:aI=p
case 10:goto X
}
Y:Fn6527(m,b+16,aI,l1,aG)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if l5==0{goto i
}
bk=int32(*_u16(a,uint32(b)+14))
bl=int32(*_u16(a,uint32(l5)))
if bk==bl{goto i
}
aJ=0
Fn10898(m,aJ,2,9599659,aJ)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(b)+16)
Fn11415(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
e= -1
goto b
U:aG=b+14
goto V
i:aK=aH-1
if aK!=0{p=p+(32-bf<<2&16)
aH=aK
goto W
}
goto v
X:bi= *_i32(a,uint32(p))
aI=bi+8
goto Y
f:if R==0{goto Z
}
r:bA= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=bA
bB= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=bB
e=0
goto b
k:aO=aM-1
if aO!=0{q=q+(32-bq<<2&16)
aM=aO
goto w
}
goto f
x:bt= *_i32(a,uint32(q))
aN=bt+8
goto y
Z:Fn6484(m,b+16,9292668,9)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn6524(m,b+16,O)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto r
goto r
}
func Fn7677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Y,Z,aa,ab,r,ac,s,ad,t,ae,af,ag,v,b,w,ah int32
var c,ai,aj,ak,al,x,y,am,an,d,ao,ap,aq,ar,z,A int32
var as,e,at,au,av,aw,B,C,ax,f,ay,az,aA,aB,D,E int32
var aC,g,aD,aE,aF,aG,F,G,aH,aI,h,aJ,aK,aL,aM,H int32
var I,aN,i,aO,aP,aQ,aR,J,K,aS,j,aT,aU,aV,aW,L int32
var N,aX,aY,aZ,a0,k,l,a1,a2,a3,a4,O,P,a5,n,a6 int32
var a7,a8,a9,Q,R,ba,o,bb,bc,bd,be,S,T,bf,p,bg int32
var bh,bi,bj,U,bk,u,V,bl,bm,W,q,bn,bo,bp,X,bq int32
var br,bs,bt,bu int32
_,_,_,_,_,_,_,_,_,_,_,_,_=ae,aj,ap,au,az,aE,aK,aP,aU,a2,a7,bc,bh
Y=m.G0
Z=m.G4
if Y-Z<65536{goto d
}
aa=m.G0
m.G0=aa-32
ab= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l3))
if r==0{goto e
}
ac= *_i32(a,uint32(r)+16)
s=ac+1
ad= *_i32(a,uint32(l3)+4)
if uint32(s)<uint32(ad){v=r
b=s
goto f
}
t=s
g:ae=Fn13743(m,l3,t,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l3))
v=ag
b=t
f: *_u8(a,uint32(v+b+19))=uint8(ab)
w= *_i32(a,uint32(l3))
*_i32(a,uint32(w)+16)=b
ah= *_i32(a,uint32(l0)+4)
c=b+1
ai= *_i32(a,uint32(l3)+4)
if uint32(ai)<=uint32(c){goto h
}
x=w
i: *_u8(a,uint32(x+c+19))=uint8(ah)
y= *_i32(a,uint32(l3))
*_i32(a,uint32(y)+16)=c
am= *_i32(a,uint32(l0)+4)
an=int32(uint32(am)>>8)
d=b+2
ao= *_i32(a,uint32(l3)+4)
if uint32(ao)<=uint32(d){goto j
}
z=y
k: *_u8(a,uint32(z+d+19))=uint8(an)
A= *_i32(a,uint32(l3))
*_i32(a,uint32(A)+16)=d
as=int32(*_u16(a,uint32(l0)+6))
e=b+3
at= *_i32(a,uint32(l3)+4)
if uint32(at)<=uint32(e){goto l
}
B=A
m: *_u8(a,uint32(B+e+19))=uint8(as)
C= *_i32(a,uint32(l3))
*_i32(a,uint32(C)+16)=e
ax=int32(*_u8(a,uint32(l0)+7))
f=b+4
ay= *_i32(a,uint32(l3)+4)
if uint32(ay)<=uint32(f){goto n
}
D=C
o: *_u8(a,uint32(D+f+19))=uint8(ax)
E= *_i32(a,uint32(l3))
*_i32(a,uint32(E)+16)=f
aC= *_i32(a,uint32(l0)+8)
g=b+5
aD= *_i32(a,uint32(l3)+4)
if uint32(aD)<=uint32(g){goto p
}
F=E
q: *_u8(a,uint32(F+g+19))=uint8(aC)
G= *_i32(a,uint32(l3))
*_i32(a,uint32(G)+16)=g
aH= *_i32(a,uint32(l0)+8)
aI=int32(uint32(aH)>>8)
h=b+6
aJ= *_i32(a,uint32(l3)+4)
if uint32(aJ)<=uint32(h){goto r
}
H=G
s: *_u8(a,uint32(H+h+19))=uint8(aI)
I= *_i32(a,uint32(l3))
*_i32(a,uint32(I)+16)=h
aN=int32(*_u16(a,uint32(l0)+10))
i=b+7
aO= *_i32(a,uint32(l3)+4)
if uint32(aO)<=uint32(i){goto t
}
J=I
u: *_u8(a,uint32(J+i+19))=uint8(aN)
K= *_i32(a,uint32(l3))
*_i32(a,uint32(K)+16)=i
aS=int32(*_u8(a,uint32(l0)+11))
j=b+8
aT= *_i32(a,uint32(l3)+4)
if uint32(aT)<=uint32(j){goto v
}
L=K
w: *_u8(a,uint32(L+j+19))=uint8(aS)
N= *_i32(a,uint32(l3))
*_i32(a,uint32(N)+16)=j
aX= *_i32(a,uint32(l0))
switch aX{case 0:goto x
case 1,2,3:goto y
case 4:goto z
case 5:goto A
default:}
b:bu=m.G0
m.G0=bu+32
return
d:base.Wasm_trap_unreachable()
for{}
e:t=1
goto g
a:return
h:aj=Fn13743(m,l3,c,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l3))
x=al
goto i
j:ap=Fn13743(m,l3,d,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l3))
z=ar
goto k
l:au=Fn13743(m,l3,e,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l3))
B=aw
goto m
n:az=Fn13743(m,l3,f,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l3))
D=aB
goto o
p:aE=Fn13743(m,l3,g,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l3))
F=aG
goto q
r:aK=Fn13743(m,l3,h,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l3))
H=aM
goto s
t:aP=Fn13743(m,l3,i,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(l3))
J=aR
goto u
v:aU=Fn13743(m,l3,j,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l3))
L=aW
goto w
A:bs= *_i32(a,uint32(l0)+12)
Fn7650(m,bs,l1,l3)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
z:bq= *_i32(a,uint32(l0)+12)
Fn7647(m,bq,l3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
y:a0= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(a0)+24)
l=b+9
a1= *_i32(a,uint32(l3)+4)
if uint32(a1)<=uint32(l){goto B
}
O=N
C: *_u8(a,uint32(O+l+19))=uint8(k)
P= *_i32(a,uint32(l3))
*_i32(a,uint32(P)+16)=l
a5=int32(uint32(k)>>8)
n=b+10
a6= *_i32(a,uint32(l3)+4)
if uint32(a6)<=uint32(n){goto D
}
Q=P
E: *_u8(a,uint32(n+Q+19))=uint8(a5)
R= *_i32(a,uint32(l3))
*_i32(a,uint32(R)+16)=n
ba=int32(uint32(k)>>16)
o=b+11
bb= *_i32(a,uint32(l3)+4)
if uint32(bb)<=uint32(o){goto F
}
S=R
G: *_u8(a,uint32(S+o+19))=uint8(ba)
T= *_i32(a,uint32(l3))
*_i32(a,uint32(T)+16)=o
bf=int32(uint32(k)>>24)
p=b+12
bg= *_i32(a,uint32(l3)+4)
if uint32(bg)<=uint32(p){goto H
}
U=T
I: *_u8(a,uint32(U+p+19))=uint8(bf)
bk= *_i32(a,uint32(l3))
*_i32(a,uint32(bk)+16)=p
u= *_i32(a,uint32(l0)+12)
V= *_i32(a,uint32(u)+20)
if V==0{goto b
}
bl= *_i32(a,uint32(u)+8)
bm= *_i32(a,uint32(u)+16)
W=V
q=bm
J:bn=int32(*_u8(a,uint32(q+8)))
if bn!=0{goto K
}
c:X=W-1
if X!=0{W=X
q=32-bl<<2&16+q
goto J
}
goto b
x:aY= *_i32(a,uint32(l0)+12)
Fn7650(m,aY,l2,l3)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
B:a2=Fn13743(m,l3,l,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(l3))
O=a4
goto C
D:a7=Fn13743(m,l3,n,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l3))
Q=a9
goto E
F:bc=Fn13743(m,l3,o,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l3))
S=be
goto G
H:bh=Fn13743(m,l3,p,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l3))
U=bj
goto I
K:bo= *_i32(a,uint32(q))
Fn7677(m,bo,l1,l2,l3)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto c
goto c
}
func Fn7917(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,E,F,G,H,I,J,o,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,p,c,ai,aj,ak,al,q,am,e,i,r int32
var f,j,k,s,an,ao,t,d,ap,aq,l,u,ar,as,at,au int32
var av,aw int32
var v,ax,ay,az,aA,aB,w,aC,aD,aE,aF,x,g,n,h int64
_,_=V,at
y=m.G0
b=y-112
m.G0=b
*_i64(a,uint32(b)+72)=2
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+48))=b- -64
*_i32(a,uint32(b+52))=b+80
*_i32(a,uint32(b+56))=b+88
*_i32(a,uint32(b+60))=b+72
*_i32(a,uint32(b)+32)=b+96
*_i32(a,uint32(b)+36)=b+104
*_i32(a,uint32(b)+40)=b+68
*_i32(a,uint32(b)+44)=b+108
A=Fn11538(m,z,8784330,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto e
}
v= *_i64(a,uint32(b)+96)
if v<=0{goto f
}
if 4294967295<=uint64(v){goto g
}
o= *_i32(a,uint32(b)+68)
if o== -1{goto h
}
ax= *_i64(a,uint32(b)+80)
if ax<=0{goto i
}
ay= *_i64(a,uint32(b)+88)
if uint64(ay-4294967296)<=18446744069414584320{goto j
}
az= *_i64(a,uint32(b)+72)
if uint64(az-3)<=18446744073709551613{goto k
}
if o==0{goto l
}
m:Y= *_i32(a,uint32(b)+64)
if Y!=16{goto n
}
aA= *_i64(a,uint32(b)+80)
if aA<=0{goto o
}
aB= *_i64(a,uint32(b)+88)
if aB<=8191{goto p
}
p= *_i32(a,uint32(b)+96)
c=Fn11462(m,(p+28)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(c)+16)=p
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
w= *_i64(a,uint32(b)+72)
if w==2{goto q
}
x=w
r:e=c+20
g= *_i64(a,uint32(b)+96)
i= *_i32(a,uint32(b)+104)
n=int64(*_u32(a,uint32(b)+68))
r= *_i32(a,uint32(b)+108)
h= *_i64(a,uint32(b)+80)
f= *_i32(a,uint32(b)+88)
switch base.I32_wrap_i64(x)-1{case 0:goto s
case 1:goto t
default:}
*(*int32)(unsafe.Add(a,_consts[10]))=28
l= -1
d:u=l
u:if u!=0{goto v
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
av= *_i32(a,uint32(b)+96)
aw=0
*_u8(a,uint32(c+av+20))=uint8(aw)
b:m.G0=b+112
return
a:return
e:C= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
f:Fn11511(m,1,9435437,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
g:Fn11511(m,1,8583743,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
h:Fn11511(m,2,8583743,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
i:Fn11511(m,4,9435437,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
j:Fn11511(m,5,9435437,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
k:U= *(*int32)(unsafe.Add(a,_consts[96]))
V=Fn11970(m,U,8776544,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
l:Fn13870(m,2,8998563,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto m
n:Fn11511(m,3,8839293,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
o: *_i32(a,uint32(b))=1
Fn11511(m,4,9098386,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
p: *_i32(a,uint32(b)+16)=8192
Fn11511(m,5,9098386,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[2]))
Fn7880(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
q:aC= *_i64(a,uint32(b)+96)
aj= *_i32(a,uint32(b)+104)
aD=int64(*_u32(a,uint32(b)+68))
ak= *_i32(a,uint32(b)+108)
aE= *_i64(a,uint32(b)+80)
al= *_i32(a,uint32(b)+88)
q=Fn36961(m,c+20,aC,aj,aD,ak,aE,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if q!= -1{u=q
goto u
}
aF= *_i64(a,uint32(b)+72)
x=aF
goto r
t:ap=Fn36961(m,e,g,i,n,r,h,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
l=ap
goto d
s:j=base.I32_wrap_i64(g)
if j!=0{goto w
}
x:if 4294967296<=uint64(g){goto y
}
if uint64(g)<=15{goto z
}
if base.B2i32(uint32(f)<2147483649)&base.B2i32(uint64(h|n)<=4294967295)==0{goto A
}
if base.B2i32(8191<uint32(f))&base.B2i32(3<=uint64(h))==0{goto B
}
if e==i{goto C
}
k=0
s=1
an=Fn36959(m,base.I32_wrap_i64(h),int32(uint32(f)>>10),s,i,base.I32_wrap_i64(n),r,16,e,j,k,k,s)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto D
}
t=k
E:d=t
c:l=d
goto d
w:base.MemoryFill(m,e,int32(0),j)
goto x
y: *(*int32)(unsafe.Add(a,_consts[10]))=22
d= -1
goto c
z: *(*int32)(unsafe.Add(a,_consts[10]))=28
d= -1
goto c
A: *(*int32)(unsafe.Add(a,_consts[10]))=22
d= -1
goto c
B: *(*int32)(unsafe.Add(a,_consts[10]))=28
d= -1
goto c
C: *(*int32)(unsafe.Add(a,_consts[10]))=28
d= -1
goto c
D:t= -1
goto E
v:Fn11415(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[96]))
at=Fn11970(m,as,8647430,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
goto b
}
func Fn10852(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,W,X,o,C,s,Y,Z,aa,b,D,ab,ac,f,E,F int32
var G,g,H,t,ad,ae,I,af,ag,J,ah,ai,u,K,v,L int32
var h,i,N,w,d,p,q,x,c,aj,ak,O,P,y,z,r int32
var A,Q,R,al,am,an,e,ao,S,ap,j int32
var aq,ar,as,at,k,au,av,aw,ax,l,ay,az,aA,aB,n,B int64
var T,U int64
V=m.G0
W=m.G4
if V-W<65536{goto i
}
X=m.G0
o=X-16
m.G0=o
C=1
s= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(l0)+788)
aa= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(s))
D= *_i32(a,uint32(s)+4)
ab=Fn10846(m,l1,s,Y,Z,aa,l0+700,b,D,4)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if ab!=0{j=C
goto c
}
f= *_i32(a,uint32(l1))
if f==0{goto j
}
E=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1)+12)=uint8(E)
if f==1{goto k
}
F=1
G=b+F
g=f-F
H=255
if E&H==H{goto l
}
w=int32(*_u8(a,uint32(G)))
if uint32(w)<=250{goto m
}
switch w-251{case 0:goto n
case 1:goto o
case 2:goto p
default:}
if uint32(g)<9{goto q
}
at= *_i64(a,uint32(b)+2)
k=at
d=b+10
d: *_i64(a,uint32(l1)+16)=k
p=935
q=b-d+f
if q==0{e=p
goto a
}
x=int32(*_u8(a,uint32(d)))
if uint32(x)<=250{goto r
}
switch x-251{case 0:goto s
case 1:goto t
case 2:goto u
default:}
if uint32(q)<9{e=p
goto a
}
ax= *_i64(a,uint32(d)+1)
l=ax
c=d+9
e: *_i64(a,uint32(l1)+24)=l
if uint32(f)<uint32(c-b+4){goto v
}
aj=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(l1)+32)=uint16(aj)
ak=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(l1)+34)=uint16(ak)
O=c+4
P=O-b
if uint32(f)<=uint32(P){goto h
}
y=int32(*_u8(a,uint32(O)))
if uint32(y)<=250{goto w
}
z=f-P
switch y-251{case 0:goto x
case 1:goto y
case 2:goto z
default:}
if uint32(z)<9{goto A
}
aB=int64(*_u32(a,uint32(c)+5))
n=aB
r=c+13
g:if n==0{goto h
}
A=r
B=n
B:T=base.I64_extend_i32_u(b+D-A)
if uint64(B)<uint64(T){goto C
}
U=T
D:Q=base.I32_wrap_i64(U)
*_i32(a,uint32(l1)+40)=Q
R=0
al= *(*int32)(unsafe.Add(a,_consts[97]))
am=m.T0[al].(func(*base.Module,int32,int32,int32)int32)(m,A,Q,R)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i32(a,uint32(l1)+36)=am
j=R
c:m.G0=o+16
return j
i:base.Wasm_trap_unreachable()
for{}
b:return 0
a: *_i32(a,uint32(o))=e
Fn10898(m,0,2,9514357,o)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
S=0
Fn10898(m,S,2,9038125,S)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
j=C
goto c
j:e=910
goto a
k:e=915
goto a
l: *_i32(a,uint32(l1)+564)=2000
t=0
ad= *(*int32)(unsafe.Add(a,_consts[98]))
*_i32(a,uint32(l1)+557)=ad
ae=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
*_u8(a,uint32(l1)+561)=uint8(ae)
I=l1+44
if uint32(g)<3{i=t
goto f
}
af=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+564)=af
ag=int32(*_u8(a,uint32(b)+3))
if ag!=35{goto E
}
if uint32(g)<8{i=t
goto f
}
J=l1+557
ah=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(J)+4)=uint8(ah)
ai= *_i32(a,uint32(b)+4)
*_i32(a,uint32(J))=ai
u=b+9
F:K=0
v=G-u+g
if v==K{i=K
goto f
}
L=512
if L<=v{goto G
}
h=v
H:if h==0{i=h
goto f
}
base.MemoryCopy(m,I,u,h)
i=h
f:N=0
*_u8(a,uint32(l1)+562)=uint8(N)
*_u8(a,uint32(i+I))=uint8(N)
j=t
goto c
E:u=b+3
goto F
G:h=L
goto H
m:k=base.I64_extend_i32_u(w)
d=b+2
goto d
p:if uint32(g)<4{goto I
}
ar=int64(*_u16(a,uint32(b)+2))
as=int64(*_u8(a,uint32(b)+4))
k=ar|as<<16
d=b+5
goto d
o:if uint32(g)<3{goto J
}
aq=int64(*_u16(a,uint32(b)+2))
k=aq
d=b+4
goto d
n:k= -1
d=b+2
goto d
J:e=929
goto a
I:e=929
goto a
q:e=929
goto a
r:l=base.I64_extend_i32_u(x)
c=d+1
goto e
u:if uint32(q)<4{e=p
goto a
}
av=int64(*_u16(a,uint32(d)+1))
aw=int64(*_u8(a,uint32(d)+3))
l=av|aw<<16
c=d+4
goto e
t:if uint32(q)<3{e=p
goto a
}
au=int64(*_u16(a,uint32(d)+1))
l=au
c=d+3
goto e
s:l= -1
c=d+1
goto e
v:e=939
goto a
h: *_i64(a,uint32(l1)+36)=0
j=0
goto c
w:n=base.I64_extend_i32_u(y)
r=c+5
goto g
z:if uint32(z)<4{goto K
}
az=int64(*_u16(a,uint32(c)+5))
aA=int64(*_u8(a,uint32(c)+7))
n=az|aA<<16
r=c+8
goto g
y:if uint32(z)<3{goto L
}
ay=int64(*_u16(a,uint32(c)+5))
n=ay
r=c+7
goto g
x:A=c+5
B= -1
goto B
L:e=950
goto a
K:e=950
goto a
A:e=950
goto a
C:U=B
goto D
}
func Fn11335(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,P,aA,aB,aC,Q,c,R,S,z,f,q,h,i,aD,g int32
var A,j,r,T,s,U,aE,V,W,aF,X,Y,B,t,k,C int32
var Z,aa,ab,ac,u,ad,aG,aH,D,aI,aJ,aK,ae,aL,af,aM int32
var ag,ah,ai,aj,E,F,l,G,v,H,ak,aN,I,al,aO,aP int32
var aQ,n,w,am,aR,J,an,aS,aT,aU,K,x,ao,aV,L,ap int32
var aW,aX,e,aq,ar,aY,aZ,a0,d,a1,y,a2,N,as,a3,o int32
var at,a4,a5,au,av,a6,p,a7,a8,aw,O,a9,ba,bb,bc,bd int32
var ax,be,bf,ay,az,bg int32
b= *_i32(a,uint32(l1)+8)
P=b+l2*56
*_i32(a,uint32(P)+4)=1
aA= *_i32(a,uint32(l0)+68)
Fn11336(m,aA,l1,P)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+92)
if aC==0{goto e
}
Q=b+8
c= *_i32(a,uint32(l1)+16)
R=1
l:if R==0{goto e
}
S=0
z=S
f=S
m:q= *_i32(a,uint32(l0)+100)
h=z<<4
i=q+h
aD= *_i32(a,uint32(i))
g= *_i32(a,uint32(c+aD<<2))
A=g*56
j= *_i32(a,uint32(b+A)+4)
if j<0{l=q
G=g
v=f
H=j
goto f
}
r= *_i32(a,uint32(i)+4)
if r==0{k=g
C=j
goto g
}
T= *_i32(a,uint32(c+r<<2))
if g==T{k=g
C=j
goto g
}
s=A+Q
U=T*56-A
n:aE= *_i32(a,uint32(s-4))
if aE<0{goto o
}
X=56
Y=U-X
if Y!=0{s=s+X
U=Y
goto n
}
B=g
t=j
p:if t<0{l=q
G=B
v=f
H=t
goto f
}
k=B
C=t
g:Z= *_i32(a,uint32(i)+8)
if Z==0{e=f
goto b
}
aa= *_i32(a,uint32(c+Z<<2))
if k==aa{e=f
goto b
}
ab=56
ac=k*ab
u=ac+Q
ad=aa*ab-ac
q:aG= *_i32(a,uint32(u-4))
if aG<0{goto r
}
ag=56
ah=ad-ag
if ah!=0{u=u+ag
ad=ah
goto q
}
ai=q
aj=k
E=f
F=C
s:if 0<=F{e=E
goto b
}
l=ai
G=aj
v=E
H=F
f: *_i32(a,uint32(b+G*56)+4)=H|32
ak= *_i32(a,uint32(l+h)+4)
if ak==0{n=l
w=v
goto h
}
aN= *_i32(a,uint32(c+ak<<2))
I=b+aN*56
al= *_i32(a,uint32(I)+4)
*_i32(a,uint32(I)+4)=al|64
if al<0{n=l
w=v
goto h
}
aO= *_i32(a,uint32(l0)+68)
Fn11336(m,aO,l1,I)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+100)
n=aQ
w=1
h:am= *_i32(a,uint32(n+h)+8)
if am==0{K=n
x=w
goto i
}
aR= *_i32(a,uint32(c+am<<2))
J=b+aR*56
an= *_i32(a,uint32(J)+4)
*_i32(a,uint32(J)+4)=an|128
if an<0{K=n
x=w
goto i
}
aS= *_i32(a,uint32(l0)+68)
Fn11336(m,aS,l1,J)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+100)
K=aU
x=1
i:ao= *_i32(a,uint32(K+h)+12)
if ao==0{e=x
goto b
}
aV= *_i32(a,uint32(c+ao<<2))
L=b+aV*56
ap= *_i32(a,uint32(L)+4)
*_i32(a,uint32(L)+4)=ap|256
if ap<0{e=x
goto b
}
aW= *_i32(a,uint32(l0)+68)
Fn11336(m,aW,l1,L)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=1
b:aq=z+1
ar= *_i32(a,uint32(l0)+92)
if uint32(aq)<uint32(ar){z=aq
f=e
goto m
}
if e!=0{R=ar
goto l
}
e:aY=int32(*_u8(a,uint32(l1)+20))
if aY&32==0{goto j
}
aZ= *_i32(a,uint32(l1))
if aZ==0{goto j
}
a0= *_i32(a,uint32(l1)+16)
d=b
t:a1= *_i32(a,uint32(d)+4)
if a1<0{goto d
}
y= *_i32(a,uint32(d)+8)
a2= *_i32(a,uint32(d)+12)
if uint32(y+a2)<=uint32(y){goto d
}
N=y*28
as=y
u:a3= *_i32(a,uint32(l0)+68)
o=a3+N
at=int32(*_u8(a,uint32(o+24)))
if at!=70{goto v
}
a5= *_i32(a,uint32(o+16))
if a5!=2{goto c
}
w:au=o-28
av= *_i32(a,uint32(l0)+68)
if uint32(av)<=uint32(au){goto x
}
k:O=0
y:if O==0{goto c
}
a9= *_i32(a,uint32(l0)+68)
ba=base.I32_div_s(O-a9,int32(7))
bb= *_i32(a,uint32(a0+ba))
bc= *_i32(a,uint32(b+bb*56)+4)
if 0<=bc{goto c
}
bd= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bd|2048
d:ay=56
az=d+ay
bg= *_i32(a,uint32(l1))
if uint32(az)<uint32(b+bg*ay){d=az
goto t
}
j:return
a:return
o:V= *_i32(a,uint32(s))
*_i32(a,uint32(i))=V
W= *_i32(a,uint32(c+V<<2))
aF= *_i32(a,uint32(b+W*56)+4)
B=W
t=aF
goto p
r:if r==0{goto z
}
D=r
A: *_i32(a,uint32(i))=D
aI= *_i32(a,uint32(l0)+68)
aJ= *_i32(a,uint32(c+D<<2))
Fn11336(m,aI,l1,b+aJ*56)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
ae= *_i32(a,uint32(l0)+100)
aL= *_i32(a,uint32(ae+h))
af= *_i32(a,uint32(c+aL<<2))
aM= *_i32(a,uint32(b+af*56)+4)
ai=ae
aj=af
E=1
F=aM
goto s
z:aH= *_i32(a,uint32(u))
D=aH
goto A
c:ax=as+1
be= *_i32(a,uint32(d)+12)
bf= *_i32(a,uint32(d)+8)
if uint32(ax)<uint32(be+bf){N=N+28
as=ax
goto u
}
goto d
v:if at!=127{goto c
}
a4= *_i32(a,uint32(o+16))
if a4!=1{goto w
}
goto c
x:a6= *_i32(a,uint32(o)+4)
p=au
B:a7=int32(*_u8(a,uint32(p+27)))
if a7&6==0{goto C
}
a8= *_i32(a,uint32(p+12))
if a8==a6{O=p
goto y
}
C:aw=p-28
if uint32(av)<=uint32(aw){p=aw
goto B
}
goto k
goto k
}
func Fn12027(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,ap,aq,ar,I,as,at,r,au,J,g,s,k,av,i,aw int32
var K,L,N,ax,t,u,v,ay,az,O,P,aA,aB,aC,b,Q int32
var w,aD,R,x,S,l,n,T,aE,aF,U,y,V,z,o,f int32
var aG,aH,W,aI,A,B,X,Y,aJ,C,aK,aL,Z,aM,aN,aO int32
var aP,D,aQ,aR,aa,aS,e,aT,aU,aV,ab,aW,aX,ac,E,F int32
var ad,aY,ae,af,ag,ah,aZ,a0,ai,a1,a2,a3,a4,a5,a6,aj int32
var j,a7,p,ak,a8,a9,ba,h,bb,bc,bd,be,q,bf,bg,bh int32
var al,bi,bj,bk,bl,bm,am,bn,bo,bp,bq,an,br,c,d,bs int32
var ao,bt,bu,G,bv,bw int64
_,_,_,_=bb,bc,bj,bt
H=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto o
}
ar=m.G0
I=32
m.G0=ar-I
as=int32(*_u8(a,uint32(l0)+4))
if as&I==0{g=H
goto g
}
at= *(*int32)(unsafe.Add(a,_consts[100]))
r= *_i32(a,uint32(l0))
if uint32(at)<=uint32(int32(uint32(r-1)>>2)){g=H
goto g
}
au= *(*int32)(unsafe.Add(a,_consts[8]))
J= *_i32(a,uint32(au+r))
if J!=0{c=J
goto a
}
g=r
g:if l1!=0{b=l1
goto h
}
s=0
k= *_i32(a,uint32(l0)+16)
if k==s{c=s
goto a
}
av=int32(*_u8(a,uint32(l0)+20))
if av==92{goto p
}
aB=Fn13712(m,l0,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
b=aB
h:Q= *(*int32)(unsafe.Add(a,_consts[101]))
ao= *_i64(a,uint32(b)+8)
if ao==0{goto q
}
G=ao
r:w= *_i32(a,uint32(Q)+16)
aD= *_i32(a,uint32(Q)+12)
R= *_i32(a,uint32(w+(aD|base.I32_wrap_i64(G))<<2))
if R== -1{goto s
}
x=R+w
S= *_i32(a,uint32(x)+24)
if S==b{z=x
goto i
}
l=x
n=S
t:bv= *_i64(a,uint32(l)+16)
if bv!=G{goto d
}
if n==0{goto d
}
T= *_i32(a,uint32(n)+16)
aE= *_i32(a,uint32(b)+16)
if T!=aE{goto d
}
aF=Fn37983(m,n+20,b+20,T)
a=m.M
if aF==0{z=l
goto i
}
d:U= *_i32(a,uint32(l)+12)
if U== -1{goto u
}
y=U+w
V= *_i32(a,uint32(y)+24)
if V!=b{l=y
n=V
goto t
}
z=y
i:o=z
j:if o!=0{goto v
}
if l2&128==0{goto w
}
x:D=0
if l1!=0{c=D
goto a
}
aQ=int32(*_u8(a,uint32(b)+4))
if aQ&64!=0{c=D
goto a
}
aR= *_i32(a,uint32(b))
aa=aR-1
*_i32(a,uint32(b))=aa
if aa!=0{c=D
goto a
}
Fn11415(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
d=0
c:bs=m.G0
m.G0=bs+32
return d
o:base.Wasm_trap_unreachable()
for{}
a:d=c
goto c
p:if k==1{c=s
goto a
}
i=Fn11462(m,(k+27)&-8)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
K=1
*_i32(a,uint32(i)+16)=k-K
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
L=i+20
N=l0+21
ax= *_i32(a,uint32(l0)+16)
t=ax-K
if t!=0{goto y
}
z:aA=0
*_u8(a,uint32(L+t))=uint8(aA)
b=i
goto h
b:return 0
y:u=N
v=L
A:ay=int32(*_u8(a,uint32(u)))
az=int32(*_u8(a,uint32(ay)+uint32(_consts[95])))
*_u8(a,uint32(v))=uint8(az)
O=1
P=u+O
if uint32(P)<uint32(N+t){u=P
v=v+O
goto A
}
goto z
q:bt=Fn13772(m,b)
a=m.M
bu= *_i64(a,uint32(b)+8)
G=bu
goto r
s:o=0
goto j
u:o=0
goto j
v:f= *_i32(a,uint32(o))
if l1!=0{goto e
}
aG=int32(*_u8(a,uint32(b)+4))
if aG&64!=0{goto e
}
aH= *_i32(a,uint32(b))
W=aH-1
*_i32(a,uint32(b))=W
if W!=0{goto e
}
Fn11415(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
e:A= *_i32(a,uint32(f)+16)
if A&8==0{goto B
}
if g==0{goto C
}
if A&128!=0{goto k
}
aN=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if aN&1==0{goto k
}
d=f
goto c
B:if l2&1024==0{goto D
}
E:X= *(*int32)(unsafe.Add(a,_consts[103]))
if X!=0{goto F
}
Y=Fn11440(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[103]))=Y
C=0
Fn13253(m,Y,C,C,C)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
aL= *(*int32)(unsafe.Add(a,_consts[103]))
Z=aL
G:Fn13296(m,Z,base.I64_extend_i32_u(f))
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
d=f
goto c
D:B=0
if l2&2048==B{c=B
goto a
}
if A&1048576==0{c=B
goto a
}
goto E
F:Z=X
goto G
C:d=f
goto c
k:aO= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(aO+g))=f
d=f
goto c
H:e=0
aT= *(*int32)(unsafe.Add(a,_consts[104]))
if aT==e{goto I
}
if l1==0{goto J
}
a2=Fn13298(m,28089440,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2!=0{goto l
}
d=0
goto c
w:aP=int32(*(*uint8)(unsafe.Add(a,_consts[102])))
if aP==0{goto H
}
goto x
I:if l1!=0{c=e
goto a
}
aU=int32(*_u8(a,uint32(b)+4))
if aU&64!=0{c=e
goto a
}
aV= *_i32(a,uint32(b))
ab=aV-1
*_i32(a,uint32(b))=ab
if ab!=0{c=e
goto a
}
Fn11415(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
d=0
goto c
K:bp=int32(*_u8(a,uint32(b)+4))
if bp&64!=0{c=e
goto a
}
bq= *_i32(a,uint32(b))
an=bq-1
*_i32(a,uint32(b))=an
if an!=0{c=e
goto a
}
Fn11415(m,b)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
d=0
goto c
l:a6=int32(*_u8(a,uint32(l0)+20))
if a6==92{goto L
}
a9=int32(*_u8(a,uint32(l0)+4))
if a9&64==0{goto M
}
N:h=l0
O:bb=28090440
bw= *(*int64)(unsafe.Add(a,_consts[105]))
*(*int64)(unsafe.Add(a,_consts[105]))= -1
bc=28090436
bd= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=0
be= *(*int32)(unsafe.Add(a,_consts[104]))
q=m.T0[be].(func(*base.Module,int32,int32)int32)(m,h,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
*(*int64)(unsafe.Add(a,_consts[105]))=bw
*(*int32)(unsafe.Add(a,_consts[106]))=bd
bg=int32(*_u8(a,uint32(h)+4))
if bg&64!=0{goto m
}
bh= *_i32(a,uint32(h))
al=bh-1
*_i32(a,uint32(h))=al
if al!=0{goto m
}
Fn11415(m,h)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
m:bj=Fn13309(m,28089440,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if l1!=0{goto f
}
bl=int32(*_u8(a,uint32(b)+4))
if bl&64!=0{goto f
}
bm= *_i32(a,uint32(b))
am=bm-1
*_i32(a,uint32(b))=am
if am!=0{goto f
}
Fn11415(m,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
f:if q==0{goto P
}
if g==0{c=q
goto a
}
bo= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(bo+g))=q
c=q
goto a
n:a4=Fn13298(m,28089440,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
if a4==0{goto K
}
goto l
J:aX=int32(*_u8(a,uint32(l0)+4))
if aX&32!=0{goto n
}
ac= *_i32(a,uint32(l0)+16)
if ac==0{goto Q
}
E=l0+20
F=ac-1
R:ad=int32(*_u8(a,uint32(E)))
aY= *_i32(a,uint32(int32(uint32(ad)>>3)&28)+uint32(_consts[107]))
ae=int32(1)<<(uint(ad)%32)&aY
af=0
if ae==af{goto S
}
ag=1
if F!=0{E=E+ag
F=F-ag
goto R
}
S:ah=base.B2i32(ae!=af)
T:if ah!=0{goto n
}
aZ=int32(*_u8(a,uint32(b)+4))
if aZ&64!=0{c=e
goto a
}
a0= *_i32(a,uint32(b))
ai=a0-1
*_i32(a,uint32(b))=ai
if ai!=0{c=e
goto a
}
Fn11415(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
d=0
goto c
Q:ah=1
goto T
L:aj= *_i32(a,uint32(l0)+16)
j=Fn11462(m,(aj+27)&-8)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
p=aj-1
*_i32(a,uint32(j)+16)=p
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
ak=j+20
if p!=0{goto U
}
V:a8=0
*_u8(a,uint32(p+ak))=uint8(a8)
h=j
goto O
U:base.MemoryCopy(m,ak,l0+21,p)
goto V
M:ba= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ba+1
goto N
P:d=0
goto c
}
func Fn12304(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var W,e,X,j,l,z,A,B,b,n,Y,Z,aa,ab,p,ac int32
var C,ad,D,ae,af,f,ag,ah,E,ai,aj,F,ak,al,am,q int32
var an,G,ao,H,ap,aq,ar,I,as,J,at,au,av,K,aw,ax int32
var ay,r,az,L,aA,N,aB,aC,aD,aE,g,aF,aG,aH,aI,aJ int32
var O,aK,aL,P,aM,aN,c,h,aO,Q,aP,aQ,aR,aS,s,aT int32
var d,aU,aV,t,aW,aX,u,aY,aZ,a0,a1,a2,R,a3,v,a4 int32
var k,a5,o,a6,w,a7,a8,x,S,a9,i,ba,T,bb,bc,bd int32
var be,y,bf,U,bg,V,bh,bi,bj,bk,bl int32
var bm int64
W=m.G0
e=W-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
X= *_i32(a,uint32(l1)+4)
j=l0+X
l=int32(*_u8(a,uint32(j)+8))
if l==7{goto l
}
if l==10{goto m
}
b=j
n=l
n:if n!=8{goto o
}
f= *_i32(a,uint32(b))
ag= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ag+1
ah= *_i32(a,uint32(l1)+8)
E=l0+ah
ai=int32(*_u8(a,uint32(E)+8))
if ai!=0{goto p
}
Fn12086(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
F=28089048
q:ak= *_i32(a,uint32(l1)+32)
Fn12278(m,f,F,l0+ak,l1,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l1)+32)
q=l0+am
an=int32(*_u8(a,uint32(q)+9))
if an==0{goto f
}
G= *_i32(a,uint32(q))
ao= *_i32(a,uint32(G))
H=ao-1
*_i32(a,uint32(G))=H
if H!=0{goto f
}
ap= *_i32(a,uint32(q))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f:ar= *_i32(a,uint32(f))
I=ar-1
*_i32(a,uint32(f))=I
if I!=0{goto b
}
Fn13596(m,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:bl= *_i32(a,uint32(l0))
m.G0=e+16
return bl+56
c:be= *_i32(a,uint32(l1)+32)
y=l0+be
bf=int32(*_u8(a,uint32(y)+9))
if bf==0{goto g
}
U= *_i32(a,uint32(y))
bg= *_i32(a,uint32(U))
V=bg-1
*_i32(a,uint32(U))=V
if V!=0{goto g
}
bh= *_i32(a,uint32(y))
Fn13802(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g:bj=int32(*_u8(a,uint32(l1)+27))
if bj==0{goto b
}
bk= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bk)+8)=1
goto b
d:h= *_i32(a,uint32(c))
aO= *_i32(a,uint32(h))
if uint32(aO)<2{goto r
}
Q=Fn13279(m,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=Q
aQ=int32(*_u8(a,uint32(h)+4))
if aQ&64!=0{s=Q
goto h
}
aR= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aR-1
aS= *_i32(a,uint32(c))
s=aS
h:aT= *_i32(a,uint32(l1)+8)
d=Fn12284(m,s,l0+aT,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if d==0{goto c
}
aV= *_i32(a,uint32(l1)+32)
t=l0+aV
aW=int32(*_u8(a,uint32(d)+9))
if aW==0{k=d
goto i
}
aX=int32(*_u8(a,uint32(d)+8))
if aX==10{goto s
}
v=d
t:a4= *_i32(a,uint32(v))
*_i32(a,uint32(e)+12)=a4
k=v
i:bm= *_i64(a,uint32(t))
a5= *_i32(a,uint32(t)+8)
*_i32(a,uint32(k)+8)=a5
*_i64(a,uint32(k))=bm
o=k
u:a6=int32(*_u8(a,uint32(l1)+27))
if a6==0{goto j
}
w= *_i32(a,uint32(o))
a7= *_i32(a,uint32(o)+4)
a8= *_i32(a,uint32(l1)+12)
x=l0+a8
S= *_i32(a,uint32(o)+8)
*_i32(a,uint32(x)+8)=S
*_i32(a,uint32(x)+4)=a7
*_i32(a,uint32(x))=w
if S&65280==0{goto j
}
a9= *_i32(a,uint32(w))
*_i32(a,uint32(w))=a9+1
j:i= *_i32(a,uint32(e)+12)
if i==0{goto b
}
ba= *_i32(a,uint32(i))
T=ba-1
*_i32(a,uint32(i))=T
if T==0{goto v
}
bc= *_i32(a,uint32(i)+4)
if bc&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
l:c=j
goto d
m:z= *_i32(a,uint32(j))
A=z+8
B=int32(*_u8(a,uint32(z)+16))
if B==7{c=A
goto d
}
b=A
n=B
goto n
w:if uint32(n)<=2{goto x
}
Fn12279(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
P= *_i32(a,uint32(l1)+8)
aM=int32(*_u8(a,uint32(l0+P)+8))
if aM!=0{goto c
}
Fn12090(m,P,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto c
o:if n!=6{goto w
}
Y= *_i32(a,uint32(l1)+8)
Z= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+Y,l0+Z,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l1)+32)
p=l0+ab
ac=int32(*_u8(a,uint32(p)+9))
if ac==0{goto b
}
C= *_i32(a,uint32(p))
ad= *_i32(a,uint32(C))
D=ad-1
*_i32(a,uint32(C))=D
if D!=0{goto b
}
ae= *_i32(a,uint32(p))
Fn13802(m,ae)
a=m.M
af=m.ExcPending
if af==0{goto b
}
a:return 0
p:F=E
goto q
x:if l!=10{goto e
}
J= *_i32(a,uint32(j))
at= *_i32(a,uint32(J)+24)
if at==0{goto e
}
au=Fn12087(m,J)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto e
}
K= *_i32(a,uint32(l1)+8)
aw=int32(*_u8(a,uint32(l0+K)+8))
if aw==0{goto y
}
z:ay= *_i32(a,uint32(l1)+32)
r=l0+ay
az=int32(*_u8(a,uint32(r)+9))
if az==0{goto k
}
L= *_i32(a,uint32(r))
aA= *_i32(a,uint32(L))
N=aA-1
*_i32(a,uint32(L))=N
if N!=0{goto k
}
aB= *_i32(a,uint32(r))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
k:aD=int32(*_u8(a,uint32(l1)+27))
if aD&6==0{goto b
}
aE= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aE)+8)=0
goto b
e:g=Fn13254(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b))=g
aG=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aG!=2{c=b
goto d
}
aH= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aH+1
Fn13870(m,8192,9041323,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(g))
O=aJ-1
*_i32(a,uint32(g))=O
if O!=0{c=b
goto d
}
Fn13315(m,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
y:Fn12090(m,K,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto z
r:s=h
goto h
s:u= *_i32(a,uint32(d))
aY= *_i32(a,uint32(u)+24)
if aY!=0{goto A
}
R=u+8
a3=int32(*_u8(a,uint32(u)+17))
if a3==0{k=R
goto i
}
v=R
goto t
A:aZ= *_i32(a,uint32(l0)+12)
a0= *_i32(a,uint32(aZ)+4)
a1=Fn12092(m,d,t,2,int32(uint32(a0)>>31),e+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
o=a1
goto u
v:Fn13802(m,i)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
goto b
}
func Fn12387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ah,b,ai,aj,f,ak,g,al,c,t,j,G,H,I,am,u int32
var an,ao,ap,aq,ar,v,as,J,w,at,K,au,av,aw,ax,k int32
var L,ay,N,az,x,o,y,aA,O,z,P,p,q,Q,aB,aC int32
var R,A,S,B,r,T,aD,aE,C,aF,aG,aH,l,aI,aJ,s int32
var aK,aL,aM,aN,aO,U,aP,d,V,W,X,aQ,aR,e,aS,aT int32
var aU,aV,aW,aX,aY,aZ,n,a0,a1,Y,a2,D,Z,a3,a4,h int32
var a5,E,a6,a7,F,aa,a8,i,a9,ab,ba,ac,bb,ad,bc,ae int32
var af,bd int32
var ag,be,bf,bg int64
ah=m.G0
b=ah-32
m.G0=b
ai= *_i32(a,uint32(l4)+40)
aj= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(b)+12)=0
f= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(f)+16)
g=ai+aj&-2
al= *_i32(a,uint32(g))
if ak==al{goto o
}
*_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
e:T= *_i32(a,uint32(l1))
aD= *_i32(a,uint32(f)+20)
aE= *_i32(a,uint32(aD)+36)
C=m.T0[aE].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,T,1,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if C==0{goto p
}
aO=int32(*_u8(a,uint32(C)+8))
if aO!=15{U=C
goto h
}
*_i32(a,uint32(b)+24)=15
c:aP= *_i32(a,uint32(g)+8)
d=aP
b:V=int32(*_u8(a,uint32(b)+24))
if V!=12{goto q
}
e= *_i32(a,uint32(b)+16)
aS=int32(*_u8(a,uint32(l3)+16))
if aS&1==0{goto i
}
aT=int32(*_u8(a,uint32(l2)+8))
if aT==10{goto i
}
aU=Fn12370(m,e,l2,b+12,l4)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
h=aU
d:a5=int32(*_u8(a,uint32(l3)+27))
if a5==0{goto j
}
E= *_i32(a,uint32(h))
a6= *_i32(a,uint32(h)+4)
a7= *_i32(a,uint32(l3)+12)
F=l4+a7
aa= *_i32(a,uint32(h)+8)
*_i32(a,uint32(F)+8)=aa
*_i32(a,uint32(F)+4)=a6
*_i32(a,uint32(F))=E
if aa&65280==0{goto j
}
a8= *_i32(a,uint32(E))
*_i32(a,uint32(E))=a8+1
j:i= *_i32(a,uint32(b)+12)
if i==0{goto f
}
a9= *_i32(a,uint32(i))
ab=a9-1
*_i32(a,uint32(i))=ab
if ab==0{goto r
}
ac= *_i32(a,uint32(i)+4)
if ac==26{goto s
}
ae=i
af=ac
t:if af&-1008!=0{goto f
}
Fn13207(m,ae)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
f:m.G0=b+32
return
o:c= *_i32(a,uint32(g)+8)
t= *_i32(a,uint32(g)+4)
if 16<=t{goto u
}
if 0<t{goto e
}
k= *_i32(a,uint32(f)+24)
if k==0{goto e
}
L= *_i32(a,uint32(k))
if 2<=uint32(L){goto v
}
x=k
w:o= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x)+16)
aA= *_i32(a,uint32(x)+12)
ag= *_i64(a,uint32(o)+8)
O= *_i32(a,uint32(y+(aA|base.I32_wrap_i64(ag))<<2))
if O== -1{goto x
}
z=O+y
P= *_i32(a,uint32(z)+24)
if P==o{B=z
goto k
}
p=z
q=P
y:be= *_i64(a,uint32(p)+16)
if be!=ag{goto g
}
if q==0{goto g
}
Q= *_i32(a,uint32(q)+16)
aB= *_i32(a,uint32(o)+16)
if Q!=aB{goto g
}
aC=Fn37983(m,q+20,o+20,Q)
a=m.M
if aC==0{B=p
goto k
}
g:R= *_i32(a,uint32(p)+12)
if R== -1{goto z
}
A=R+y
S= *_i32(a,uint32(A)+24)
if S!=o{p=A
q=S
goto y
}
B=A
k:r=B
l:if r==0{goto e
}
*_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=r
d=c
goto b
u:j=t+f
G=int32(*_u8(a,uint32(j)+8))
if G==0{goto e
}
*_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=j
if c==0{goto A
}
H= *_i32(a,uint32(c)+4)
if H&7296==0{d=c
goto b
}
if H&128!=0{goto B
}
I= *(*int32)(unsafe.Add(a,_consts[108]))
if I==0{goto C
}
u=I
D:an= *_i32(a,uint32(c)+20)
if u==an{goto E
}
ao=int32(*_u8(a,uint32(c)+5))
if ao&8==0{goto F
}
ap= *_i32(a,uint32(c)+32)
aq= *_i32(a,uint32(ap)+20)
ar=Fn13547(m,aq,u)
a=m.M
v=ar
m:if v!=0{d=c
goto b
}
as=int32(*_u8(a,uint32(j)+8))
J=as
G:if J&255==8{goto H
}
av=int32(*_u8(a,uint32(c)+4))
if av&128!=0{goto I
}
Fn12056(m,c,8411317)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
J: *_i32(a,uint32(b)+24)=15
d=c
goto b
A:d=0
goto b
B:J=G
goto G
C:am=Fn12017(m)
a=m.M
u=am
goto D
E:v=1
goto m
F:v=0
goto m
H:w= *_i32(a,uint32(j))
at= *_i32(a,uint32(j)+4)
K= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+24)=K
*_i32(a,uint32(b)+20)=at
*_i32(a,uint32(b)+16)=w
if K&65280==0{d=c
goto b
}
au= *_i32(a,uint32(w))
*_i32(a,uint32(w))=au+1
d=c
goto b
I:Fn12054(m,c)
a=m.M
aw=m.ExcPending
if aw==0{goto J
}
a:return
v:ay=int32(*_u8(a,uint32(k)+4))
if ay&64==0{goto K
}
L:N=Fn13279(m,k)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(f)+24)=N
x=N
goto w
K: *_i32(a,uint32(k))=L-1
goto L
x:r=0
goto l
z:r=0
goto l
h: *_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=U
goto c
p:aG= *_i32(a,uint32(f)+20)
aH= *_i32(a,uint32(aG)+20)
l=m.T0[aH].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,T,1,g,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if l==b+16{goto M
}
aN= *(*int32)(unsafe.Add(a,_consts[2]))
if aN==0{U=l
goto h
}
*_i32(a,uint32(b)+24)=15
goto c
M:aJ=int32(*_u8(a,uint32(l)+8))
if aJ!=10{goto c
}
s= *_i32(a,uint32(l))
aK= *_i32(a,uint32(s))
if aK!=1{goto c
}
bf= *_i64(a,uint32(s)+8)
aL= *_i32(a,uint32(s)+16)
*_i32(a,uint32(l)+8)=aL
*_i64(a,uint32(l))=bf
Fn11458(m,s)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto c
q:W=28089048
if V==15{h=W
goto d
}
X=0
Fn13876(m,X,8522529,X)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn13803(m,b+16)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
h=W
goto d
i:if d==0{goto n
}
aW= *_i32(a,uint32(d)+28)
if aW&33554431==0{goto n
}
aX=Fn12401(m,d,e,l2,b+12,l4)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
h=aX
goto d
n:aZ=int32(*_u8(a,uint32(l2)+8))
if aZ!=10{goto N
}
if l2==e{h=e
goto d
}
Y= *_i32(a,uint32(l2))
a2= *_i32(a,uint32(Y))
D=Y
Z=a2+1
O: *_i32(a,uint32(D))=Z
a3=int32(*_u8(a,uint32(e)+9))
if a3!=0{goto P
}
Q: *_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=D
h=e
goto d
N:n=Fn11437(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i64(a,uint32(n))=111669149697
*_i32(a,uint32(n)+24)=0
a1= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=778
bg= *_i64(a,uint32(l2))
*_i32(a,uint32(l2))=n
*_i32(a,uint32(n)+16)=a1
*_i64(a,uint32(n)+8)=bg
D=n
Z=2
goto O
P:a4= *_i32(a,uint32(e))
*_i32(a,uint32(b)+12)=a4
goto Q
r:Fn13802(m,i)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto f
s:bb=int32(*_u8(a,uint32(i)+17))
if bb&2==0{goto f
}
ad= *_i32(a,uint32(i)+8)
bc= *_i32(a,uint32(ad)+4)
ae=ad
af=bc
goto t
}
func Fn13036(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,O,P,Q,R,y,e,i,j,S,T,k,U,V,W,b int32
var f,l,n,X,Y,o,Z,aa,ab,c,g,p,q,ac,ad,r int32
var ae,af,ag,d,ah,ai,aj,s,ak,z,al,A,am,an,ao,ap int32
var t,aq,B,ar,C,as,at,au,av,u,aw,D,ax,E,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,v,aH,F,aI,G,aJ,aK,aL,aM int32
var aN,aO,w,aP,H,aQ,I,aR,aS,aT,aU,aV,aW,x,aX,J int32
var aY,K,aZ,a0,a1,a2,L,a3,a4,a5,N,a6 int32
_=a1
h=0
O=m.G0
P=m.G4
if O-P<65536{goto n
}
Q=m.G0
m.G0=Q-32
*_i32(a,uint32(l0))=l1
R= *_i32(a,uint32(l1)+12)
y=l0+R
*_i32(a,uint32(y)+8)=1
e= *_i32(a,uint32(l1)+4)
i=int32(*_u8(a,uint32(l1)+25))
if i&6!=0{goto o
}
switch i-1{case 0:goto p
default:b=h
case 7:goto q
}
b:f= *_i32(a,uint32(l1)+8)
l=int32(*_u8(a,uint32(l1)+26))
if l&6!=0{goto r
}
switch l-1{case 0:goto s
default:c=h
case 7:goto t
}
c:g= *_i32(a,uint32(l1)+32)
p=int32(*_u8(a,uint32(l1)+53))
if p&6!=0{goto u
}
switch p-1{case 0:goto v
default:d=h
case 7:goto w
}
d:ah= *(*int32)(unsafe.Add(a,_consts[2]))
if ah!=0{goto x
}
aB= *(*int32)(unsafe.Add(a,_consts[109]))
aC= *_i32(a,uint32(l1)+16)
aD= *_i32(a,uint32(aB+aC<<2))
m.T0[aD].(func(*base.Module,int32,int32,int32,int32))(m,y,b,c,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=int32(*_u8(a,uint32(l1)+25))
if aF&6==0{goto i
}
aG= *_i32(a,uint32(l1)+4)
v=l0+aG
aH=int32(*_u8(a,uint32(v)+9))
if aH==0{goto j
}
F= *_i32(a,uint32(v))
aI= *_i32(a,uint32(F))
G=aI-1
*_i32(a,uint32(F))=G
if G!=0{goto j
}
aJ= *_i32(a,uint32(v))
Fn13802(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=int32(*_u8(a,uint32(l1)+25))
if aL&6==0{goto i
}
j:aM= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0+aM)+8)=0
i:aN=int32(*_u8(a,uint32(l1)+26))
if aN&6==0{goto k
}
aO= *_i32(a,uint32(l1)+8)
w=l0+aO
aP=int32(*_u8(a,uint32(w)+9))
if aP==0{goto l
}
H= *_i32(a,uint32(w))
aQ= *_i32(a,uint32(H))
I=aQ-1
*_i32(a,uint32(H))=I
if I!=0{goto l
}
aR= *_i32(a,uint32(w))
Fn13802(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(l1)+26))
if aT&6==0{goto k
}
l:aU= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0+aU)+8)=0
k:aV=int32(*_u8(a,uint32(l1)+53))
if aV&6==0{goto e
}
aW= *_i32(a,uint32(l1)+32)
x=l0+aW
aX=int32(*_u8(a,uint32(x)+9))
if aX==0{goto e
}
J= *_i32(a,uint32(x))
aY= *_i32(a,uint32(J))
K=aY-1
*_i32(a,uint32(J))=K
if K!=0{goto e
}
aZ= *_i32(a,uint32(x))
Fn13802(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
e:a1=27830836
a2= *(*int32)(unsafe.Add(a,_consts[110]))
L=a2-1
*(*int32)(unsafe.Add(a,_consts[110]))=L
if L==0{goto y
}
z:a3=int32(*(*uint8)(unsafe.Add(a,_consts[111])))
if a3==1{goto A
}
m:a5= *_i32(a,uint32(l0))
N=a5+56
B:a6=m.G0
m.G0=a6+32
return N
n:base.Wasm_trap_unreachable()
for{}
o:if i==2{goto C
}
j=l0+e
S=int32(*_u8(a,uint32(j)+8))
if S!=10{b=j
goto b
}
T= *_i32(a,uint32(j))
b=T+8
goto b
C:b=l0+e
goto b
q:k=l0+e
U=int32(*_u8(a,uint32(k)+8))
switch U{case 0:goto D
default:b=k
goto b
case 10:goto E
}
p:b=e
goto b
E:W= *_i32(a,uint32(k))
b=W+8
goto b
D:Fn12090(m,e,l0)
a=m.M
V=m.ExcPending
if V==0{b=28089048
goto b
}
a:return 0
r:if l==2{goto F
}
n=l0+f
X=int32(*_u8(a,uint32(n)+8))
if X!=10{c=n
goto c
}
Y= *_i32(a,uint32(n))
c=Y+8
goto c
F:c=l0+f
goto c
t:o=l0+f
Z=int32(*_u8(a,uint32(o)+8))
switch Z{case 0:goto G
default:c=o
goto c
case 10:goto H
}
s:c=f
goto c
H:ab= *_i32(a,uint32(o))
c=ab+8
goto c
G:Fn12090(m,f,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=28089048
goto c
u:if p==2{goto I
}
q=l0+g
ac=int32(*_u8(a,uint32(q)+8))
if ac!=10{d=q
goto d
}
ad= *_i32(a,uint32(q))
d=ad+8
goto d
I:d=l0+g
goto d
w:r=l0+g
ae=int32(*_u8(a,uint32(r)+8))
switch ae{case 0:goto J
default:d=r
goto d
case 10:goto K
}
v:d=g
goto d
K:ag= *_i32(a,uint32(r))
d=ag+8
goto d
J:Fn12090(m,g,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=28089048
goto d
x:ai=int32(*_u8(a,uint32(l1)+25))
if ai&6==0{goto f
}
aj= *_i32(a,uint32(l1)+4)
s=l0+aj
ak=int32(*_u8(a,uint32(s)+9))
if ak==0{goto f
}
z= *_i32(a,uint32(s))
al= *_i32(a,uint32(z))
A=al-1
*_i32(a,uint32(z))=A
if A!=0{goto f
}
am= *_i32(a,uint32(s))
Fn13802(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:ao=int32(*_u8(a,uint32(l1)+26))
if ao&6==0{goto g
}
ap= *_i32(a,uint32(l1)+8)
t=l0+ap
aq=int32(*_u8(a,uint32(t)+9))
if aq==0{goto g
}
B= *_i32(a,uint32(t))
ar= *_i32(a,uint32(B))
C=ar-1
*_i32(a,uint32(B))=C
if C!=0{goto g
}
as= *_i32(a,uint32(t))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g:au=int32(*_u8(a,uint32(l1)+53))
if au&6==0{goto h
}
av= *_i32(a,uint32(l1)+32)
u=l0+av
aw=int32(*_u8(a,uint32(u)+9))
if aw==0{goto h
}
D= *_i32(a,uint32(u))
ax= *_i32(a,uint32(D))
E=ax-1
*_i32(a,uint32(D))=E
if E!=0{goto h
}
ay= *_i32(a,uint32(u))
Fn13802(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
h:aA= *_i32(a,uint32(l0))
N=aA
goto B
y: *(*int32)(unsafe.Add(a,_consts[110]))=65536
m.Gophper.Yield(m)
a=m.M
goto z
A:Fn12099(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto m
goto m
}
func Fn13604(m*base.Module,l0 int32,l1 int32){a:=m.M
var ax,b,H,I,J,k,t,c,ay,g,az,K,aA,L,aB,N int32
var aC,O,P,aD,Q,aE,i,u,aF,v,aG,R,aH,w,x,aI int32
var aJ,aK,aL,aM,S,T,U,aN,q,V,aO,W,aP,X,Y,Z int32
var y,aQ,aR,aS,aa,aT,f,aU,aV,aW,r,ab,z,A,ac,aX int32
var aY,aZ,a0,ad,a1,a2,a3,ae,af,a4,ag,h,ah,ai,d,aj int32
var a5,j,B,a6,C,a7,ak,a8,D,E,e,al,am,a9,l,ba int32
var bb,bc,bd,be,bf,bg,an,bh,bi,bj,bk,bl,bm,ao,ap,n int32
var bn,aq,o,ar,as,bo,bp,bq,F,at,br,p,bs,G,bt,bu int32
var s,au,bv,av,bw int32
var bx,by,bz,bA,bB,bC,bD,aw int64
_=bl
ax=m.G0
b=ax-16
m.G0=b
H= *_i32(a,uint32(l1)+16)
I= *_i32(a,uint32(H)+236)
J= *_i32(a,uint32(H)+24)
if J!=0{goto n
}
f= *_i32(a,uint32(l1)+24)
if f==0{r=f
goto e
}
if I!=0{r=f
goto e
}
aU= *_i32(a,uint32(l1)+20)
if aU!=23768808{ab=f
goto h
}
aV=int32(*_u8(a,uint32(f)+4))
if aV&64==0{goto o
}
p: *_i32(a,uint32(l0)+24)=f
b:m.G0=b+16
return
c:if I==0{goto b
}
n= *_i32(a,uint32(l0)+16)
bn=int32(*_u8(a,uint32(n)+18))
if bn&32==0{goto i
}
aq= *_i32(a,uint32(n)+24)
if aq==0{goto i
}
o=l0+44
ar=0
as=aq
q:bo=int32(*_u8(a,uint32(o-4)))
if bo!=0{goto r
}
F=as
s:at=ar+1
if uint32(at)<uint32(F){o=o+16
ar=at
as=F
goto q
}
i:br= *_i32(a,uint32(n)+236)
p=0
Fn12023(m,br,l0,n,p,p,p,p,p)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
G= *_i32(a,uint32(l0)+16)
bt=int32(*_u8(a,uint32(G)+18))
if bt&32==0{goto b
}
bu= *_i32(a,uint32(G)+24)
if bu==0{goto b
}
s=l0+44
au=0
t:bv= *_i32(a,uint32(s))
*_i32(a,uint32(s))=bv& -3
av=au+1
bw= *_i32(a,uint32(G)+24)
if uint32(av)<uint32(bw){s=s+16
au=av
goto t
}
goto b
h:z= *_i32(a,uint32(ab)+24)
if z==0{goto c
}
A= *_i32(a,uint32(l0)+24)
if A==0{goto u
}
aZ= *_i32(a,uint32(A)+20)
Fn13270(m,A,aZ+z,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
v:ad= *_i32(a,uint32(l0)+24)
a1= *_i32(a,uint32(ad)+8)
a2= *_i32(a,uint32(l1)+24)
a3= *_i32(a,uint32(a2)+8)
*_i32(a,uint32(ad)+8)=a1|a3&32
ae= *_i32(a,uint32(l1)+24)
af= *_i32(a,uint32(ae)+20)
if af==0{goto c
}
a4= *_i32(a,uint32(ae)+16)
ag=32
h=a4
ah=af<<5
w:ai=int32(*_u8(a,uint32(h+8)))
if ai==0{goto j
}
d= *_i32(a,uint32(h+24))
bz= *_i64(a,uint32(h+16))
aj= *_i32(a,uint32(h))
if ai==12{goto x
}
bA= *_i64(a,uint32(h+4))
*_i64(a,uint32(b)+4)=bA
*_i32(a,uint32(b))=aj
a5=int32(*_u8(a,uint32(b)+9))
if a5==0{goto f
}
j= *_i32(a,uint32(b))
B= *_i32(a,uint32(j))
a6=int32(*_u8(a,uint32(b)+8))
if a6!=10{goto y
}
if B!=1{goto z
}
C= *_i32(a,uint32(j)+8)
a7= *_i32(a,uint32(j)+12)
ak= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+8)=ak
*_i32(a,uint32(b)+4)=a7
*_i32(a,uint32(b))=C
if ak&65280==0{goto f
}
a8= *_i32(a,uint32(C))
D=a8
E=C
k: *_i32(a,uint32(E))=D+1
f:e= *_i32(a,uint32(l0)+24)
if d!=0{goto A
}
bl=Fn13300(m,e,bz,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
j:ao=32
ap=ah-ao
if ap!=0{h=h+ao
ah=ap
goto w
}
goto c
e:if r==0{goto c
}
ab=r
goto h
n:k=0
B:t=l0+k
c=t+32
ay=int32(*_u8(a,uint32(t+41)))
if ay==0{goto d
}
g= *_i32(a,uint32(c))
az= *_i32(a,uint32(g))
K=az-1
*_i32(a,uint32(g))=K
if K==0{goto C
}
L= *_i32(a,uint32(g)+4)
if L==26{goto D
}
O=g
P=L
E:if P&-1008!=0{goto d
}
Fn13207(m,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d:Q=k+(l1+32)
bx= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(c)+8)=bx
by= *_i64(a,uint32(Q))
*_i64(a,uint32(c))=by
aE=int32(*_u8(a,uint32(c)+9))
if aE==0{goto l
}
i= *_i32(a,uint32(c))
u= *_i32(a,uint32(i))
aF=int32(*_u8(a,uint32(c)+8))
if aF!=10{goto F
}
if u!=1{goto G
}
v= *_i32(a,uint32(i)+8)
aG= *_i32(a,uint32(i)+12)
R= *_i32(a,uint32(i)+16)
*_i32(a,uint32(c)+8)=R
*_i32(a,uint32(c)+4)=aG
*_i32(a,uint32(c))=v
if R&65280==0{goto l
}
aH= *_i32(a,uint32(v))
w=aH
x=v
m: *_i32(a,uint32(x))=w+1
l:aI=int32(*_u8(a,uint32(t+40)))
if aI!=10{goto g
}
aJ= *_i32(a,uint32(c))
aK= *_i32(a,uint32(aJ)+24)
if aK==0{goto g
}
aL= *_i32(a,uint32(l0)+16)
aM= *_i32(a,uint32(aL)+224)
S= *_i32(a,uint32(aM+k>>2))
if S==0{goto H
}
y=S
I:aQ= *_i32(a,uint32(y)+28)
if aQ&33554431==0{goto g
}
aR= *_i32(a,uint32(c))
Fn12096(m,aR+24,y)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g:aa=k+16
if J<<4!=aa{k=aa
goto B
}
aT= *_i32(a,uint32(l1)+24)
r=aT
goto e
C:Fn13802(m,g)
a=m.M
aA=m.ExcPending
if aA==0{goto d
}
a:return
D:aB=int32(*_u8(a,uint32(g)+17))
if aB&2==0{goto d
}
N= *_i32(a,uint32(g)+8)
aC= *_i32(a,uint32(N)+4)
O=N
P=aC
goto E
F:w=u
x=i
goto m
G:w=u
x=i
goto m
H:T= *_i32(a,uint32(l0)+16)
U= *_i32(a,uint32(T)+124)
if U!=0{goto J
}
K:Z=0
L:y=Z
goto I
J:aN= *_i32(a,uint32(T)+120)
q=aN
V=U<<5
M:aO=int32(*_u8(a,uint32(q+8)))
if aO!=0{goto N
}
O:X=32
Y=V-X
if Y!=0{q=q+X
V=Y
goto M
}
goto K
N:W= *_i32(a,uint32(q))
aP= *_i32(a,uint32(W))
if aP==c-l0{Z=W
goto L
}
goto O
o:aW= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aW+1
goto p
u:ac=Fn13257(m,z)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l0)+24)=ac
Fn13265(m,ac)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto v
x: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=l0+ag+(aj-(l1+ag))
goto f
y:D=B
E=j
goto k
z:D=B
E=j
goto k
A:al= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=al+1
bB= *_i64(a,uint32(b))
am=al<<5
a9= *_i32(a,uint32(e)+16)
l=am+a9
ba= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l)+8)=ba
*_i64(a,uint32(l))=bB
bb=int32(*_u8(a,uint32(d)+4))
if bb&64!=0{goto P
}
bc= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=bc& -17
bd=int32(*_u8(a,uint32(d)+4))
if bd&64==0{goto Q
}
R:bC= *_i64(a,uint32(d)+8)
if bC==0{bf= *_i32(a,uint32(d)+16)
bD=Fn13773(m,d+20,bf)
a=m.M
*_i64(a,uint32(d)+8)=bD
}
P: *_i32(a,uint32(l)+24)=d
aw= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l)+16)=aw
bg= *_i32(a,uint32(e)+12)
an=(bg|base.I32_wrap_i64(aw))<<2
bh= *_i32(a,uint32(e)+16)
bi= *_i32(a,uint32(an+bh))
*_i32(a,uint32(l)+12)=bi
bj= *_i32(a,uint32(e)+16)
*_i32(a,uint32(bj+an))=am
bk= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=bk+1
goto j
Q:be= *_i32(a,uint32(d))
*_i32(a,uint32(d))=be+1
goto R
r:bp= *_i32(a,uint32(o))
*_i32(a,uint32(o))=bp|2
bq= *_i32(a,uint32(n)+24)
F=bq
goto s
}
func Fn13619(m*base.Module,l0 int32){a:=m.M
var ac,ad,ae,j,af,u,ag,d,ah,ai,v,aj,k,ak,w,al int32
var x,q,r,y,am,l,an,ao,z,ap,A,aq,B,ar,as,at int32
var C,D,n,au,av,c,aw,ax,E,ay,az,aA,F,o,G,e int32
var aB,H,aC,I,aD,aE,J,aF,K,aG,aH,aI,p,aJ,aK,L int32
var aL,f,aM,aN,N,aO,b,aP,aQ,O,aR,aS,aT,P,aU,Q int32
var aV,aW,aX,aY,R,s,S,aZ,T,g,U,h,a0,a1,V,a2 int32
var i,a3,a4,W,a5,a6,X,a7,Y,a8,a9,Z,t,aa,ba,bb int32
var bc,ab,bd,be,bf int32
var bg int64
ac=m.G0
ad=m.G4
if ac-ad<65536{goto p
}
ae=m.G0
j=ae-16
m.G0=j
af=int32(*_u8(a,uint32(l0)+7))
if af&4==0{goto j
}
u= *_i32(a,uint32(l0)+36)
if u==0{goto j
}
Fn11415(m,u)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
j:d= *_i32(a,uint32(l0)+8)
if d==0{goto d
}
ah=int32(*_u8(a,uint32(d)+4))
if ah&64!=0{goto d
}
ai= *_i32(a,uint32(d))
v=ai-1
*_i32(a,uint32(d))=v
if v!=0{goto d
}
Fn11415(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:k= *_i32(a,uint32(l0)+84)
if k==0{goto e
}
ak= *_i32(a,uint32(k))
w=ak-1
*_i32(a,uint32(k))=w
if w!=0{goto e
}
Fn11457(m,k)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
x= *_i32(a,uint32(l0)+80)
if x!=0{goto q
}
r:as=int32(*_u8(a,uint32(l0)+7))
if as&16==0{goto f
}
at= *_i32(a,uint32(l0)+8)
if at!=0{goto f
}
C= *_i32(a,uint32(l0)+64)
if C==0{goto f
}
D= *_i32(a,uint32(l0)+68)
n=D
s:au=int32(*_u8(a,uint32(n+24)))
if au!=210{goto b
}
av= *_i32(a,uint32(n+32))
c= *_i32(a,uint32(av))
aw=int32(*_u8(a,uint32(c)+4))
if aw&64!=0{goto b
}
ax= *_i32(a,uint32(c))
E=ax-1
*_i32(a,uint32(c))=E
if E!=0{goto b
}
Fn13313(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(c)+4))
if az&128!=0{goto t
}
Fn11415(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:F=n+28
if uint32(F)<uint32(D+C*28){n=F
goto s
}
f:o= *_i32(a,uint32(l0)+124)
if o!=0{goto u
}
v:aH= *_i32(a,uint32(l0)+68)
Fn11415(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
p= *_i32(a,uint32(l0)+104)
aJ=int32(*_u8(a,uint32(p)+4))
if aJ&64!=0{goto k
}
aK= *_i32(a,uint32(p))
L=aK-1
*_i32(a,uint32(p))=L
if L!=0{goto k
}
Fn11415(m,p)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
k:f= *_i32(a,uint32(l0)+40)
if f==0{goto g
}
aM=int32(*_u8(a,uint32(f)+4))
if aM&64!=0{goto g
}
aN= *_i32(a,uint32(f))
N=aN-1
*_i32(a,uint32(f))=N
if N!=0{goto g
}
Fn11415(m,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
g:b= *_i32(a,uint32(l0)+32)
if b==0{goto c
}
aP=int32(*_u8(a,uint32(b)+4))
if aP&64!=0{goto c
}
aQ= *_i32(a,uint32(b))
O=aQ-1
*_i32(a,uint32(b))=O
if O!=0{goto c
}
Fn13313(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(b)+4))
if aS&128!=0{goto w
}
Fn11415(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c:P= *_i32(a,uint32(l0)+96)
if P!=0{goto x
}
y:Q= *_i32(a,uint32(l0)+100)
if Q!=0{goto z
}
A:aW=int32(*(*uint8)(unsafe.Add(a,_consts[112])))
if aW&2==0{goto l
}
aX=int32(*_u8(a,uint32(l0)+7))
if aX&2==0{goto l
}
Fn13523(m,28093036,9914,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
l:R= *_i32(a,uint32(l0)+28)
if R!=0{goto B
}
C:Y= *_i32(a,uint32(l0)+76)
if Y!=0{goto D
}
m:a9= *_i32(a,uint32(l0)+120)
if a9==0{goto e
}
Z=0
t=Z
aa=Z
E:ba= *_i32(a,uint32(l0)+128)
bb= *_i32(a,uint32(ba+t))
Fn13619(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ab=aa+1
bd= *_i32(a,uint32(l0)+120)
if uint32(ab)<uint32(bd){t=t+4
aa=ab
goto E
}
be= *_i32(a,uint32(l0)+128)
Fn11415(m,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
e:m.G0=j+16
return
p:base.Wasm_trap_unreachable()
for{}
a:return
q:q= *_i32(a,uint32(l0)+60)
if q!=0{goto F
}
B=x
G:Fn11415(m,B)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto r
F:r=q<<2-4
y=q
H:am= *_i32(a,uint32(l0)+80)
l= *_i32(a,uint32(am+r))
an=int32(*_u8(a,uint32(l)+4))
if an&64!=0{goto n
}
ao= *_i32(a,uint32(l))
z=ao-1
*_i32(a,uint32(l))=z
if z!=0{goto n
}
Fn11415(m,l)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
n:A=y-1
if A!=0{r=r-4
y=A
goto H
}
aq= *_i32(a,uint32(l0)+80)
B=aq
goto G
t:Fn38023(m,c)
a=m.M
goto b
u:G= *_i32(a,uint32(l0)+116)
if G!=0{goto I
}
K=o
J:Fn11415(m,K)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto v
I:e=o
K:aB=int32(*_u8(a,uint32(e+9)))
if aB==0{goto o
}
H= *_i32(a,uint32(e))
aC= *_i32(a,uint32(H))
I=aC-1
*_i32(a,uint32(H))=I
if I!=0{goto o
}
aD= *_i32(a,uint32(e))
Fn13802(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
o:J=e+16
if uint32(J)<uint32(o+G<<4){e=J
goto K
}
aF= *_i32(a,uint32(l0)+124)
K=aF
goto J
w:Fn38023(m,b)
a=m.M
goto c
x:Fn11415(m,P)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto y
z:Fn11415(m,Q)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto A
B:s= *_i32(a,uint32(l0)+4)
S=R+s<<18>>31&-20
aZ= *_i32(a,uint32(l0)+20)
T=aZ+int32(uint32(s&8192)>>13)+int32(uint32(s)>>14)&1
if T!=0{goto L
}
M:Fn11415(m,S)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto C
L:g=S
U=T
N:h= *_i32(a,uint32(g))
if h==0{goto h
}
a0=int32(*_u8(a,uint32(h)+4))
if a0&64!=0{goto h
}
a1= *_i32(a,uint32(h))
V=a1-1
*_i32(a,uint32(h))=V
if V!=0{goto h
}
Fn11415(m,h)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
h:i= *_i32(a,uint32(g+16))
if i==0{goto i
}
a3=int32(*_u8(a,uint32(i)+4))
if a3&64!=0{goto i
}
a4= *_i32(a,uint32(i))
W=a4-1
*_i32(a,uint32(i))=W
if W!=0{goto i
}
Fn11415(m,i)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
i:bg= *_i64(a,uint32(g+4))
*_i64(a,uint32(j)+8)=bg
Fn13621(m,j+8,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
X=U-1
if X!=0{g=g+20
U=X
goto N
}
goto M
D:Fn13315(m,Y)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto m
goto m
}
func Fn13626(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,j,aj,ak,al,k,am,an,C,d,ao,D,E,p,b,l int32
var q,r,c,s,t,ap,aq,F,G,u,ar,as,e,at,H,v int32
var h,I,au,n,w,x,av,aw,J,K,ax,L,N,ay,az,aA int32
var aB,O,P,o,Q,R,aC,y,S,T,z,U,V,W,f,g int32
var aD,aE,X,Y,aF,Z,aG,aa,ab,aH,ac,aI,ad,ae,af,A int32
var i,aJ,aK,ag,aL,aM,ah,ai,aN int32
B=m.G0
j= *_i32(a,uint32(l0)+64)
aj= *_i32(a,uint32(l0)+68)
ak= *_i32(a,uint32(l0)+60)
al= *_i32(a,uint32(l0)+44)
k=al<<2
if 32769<=uint32(k){goto j
}
C=B-(k+15)&-16
m.G0=C
d=C
k:ao= *_i32(a,uint32(l0)+44)
D=ao<<2
if D!=0{goto l
}
m:if j!=0{goto n
}
o:T= *_i32(a,uint32(l0)+88)
if uint32(T)<2{goto e
}
z= *_i32(a,uint32(l0)+96)
U=12
V=T*U
W=z+V-U
f=W
g=z
p:aD= *_i32(a,uint32(g))
aE= *_i32(a,uint32(f))
*_i32(a,uint32(g))=aE
X=4
Y=g+X
aF= *_i32(a,uint32(Y))
Z=f+X
aG= *_i32(a,uint32(Z))
*_i32(a,uint32(Y))=aG
aa=8
ab=g+aa
aH= *_i32(a,uint32(ab))
ac=f+aa
aI= *_i32(a,uint32(ac))
*_i32(a,uint32(ab))=aI
*_i32(a,uint32(f))=aD
*_i32(a,uint32(Z))=aF
*_i32(a,uint32(ac))=aH
ad=12
ae=g+ad
af=f-ad
if uint32(ae)<uint32(af){f=af
g=ae
goto p
}
A=V-12
i=z
q:aJ= *_i32(a,uint32(i+4))
aK= *_i32(a,uint32(i+16))
if uint32(aK)<uint32(aJ){goto r
}
ah=12
ai=i+ah
if uint32(ai)<uint32(W){A=A-ah
i=ai
goto q
}
e:if 32769<=uint32(k){goto s
}
f:m.G0=B
return
j:am=Fn11462(m,k)
a=m.M
an=m.ExcPending
if an==0{d=am
goto k
}
b:return
l:base.MemoryFill(m,d,int32(255),D)
goto m
n:E=aj+j*28
p= -3-ak
b=E
l=j
q=j+1
r=E+16
t:c=l-1
s=b-4
t=int32(*_u8(a,uint32(s)))
if t==156{goto c
}
ap=int32(*_u8(a,uint32(b-1)))
if ap&6==0{goto d
}
switch t-55{case 0,17:goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16:goto u
default:}
if t==147{goto d
}
u:aq= *_i32(a,uint32(b-16))
F=int32(uint32(aq)>>4)+p
G=d+F<<2
u= *_i32(a,uint32(G))
if u== -1{goto d
}
if u!=l{goto v
}
w: *_i32(a,uint32(G))= -1
d:as=int32(*_u8(a,uint32(b-3)))
if as&6==0{goto a
}
e=int32(*_u8(a,uint32(s)))
at= *_i32(a,uint32(b-24))
H=int32(uint32(at)>>4)+p
v=d+H<<2
h= *_i32(a,uint32(v))
if h== -1{goto x
}
I=base.B2i32(e==127)
if base.B2i32(I==0)&base.B2i32(e!=70)!=0{goto a
}
au=int32(*_u8(a,uint32(b-12)))
if au&1==0{goto a
}
n=r
w=q
y:x=int32(*_u8(a,uint32(n+8)))
if base.B2i32(x!=127)&base.B2i32(x!=70)!=0{goto g
}
av=int32(*_u8(a,uint32(n)))
if av&1==0{goto g
}
n=n+28
w=w+1
goto y
c:S=28
if c!=0{b=b-S
l=c
q=q-1
r=r-S
goto t
}
goto o
v:Fn13627(m,l0,F,c,u,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
goto w
a:aA=int32(*_u8(a,uint32(b-2)))
if aA&6==0{goto c
}
aB= *_i32(a,uint32(b-20))
O=int32(uint32(aB)>>4)+p
P=d+O<<2
o= *_i32(a,uint32(P))
Q=int32(*_u8(a,uint32(s)))
if base.B2i32(Q!=126)&base.B2i32(Q!=78)==0{goto z
}
if o!= -1{goto c
}
y=c
h: *_i32(a,uint32(P))=y
goto c
x:switch e-155{case 0,12,32,33,40,41,42:goto a
case 1,2,3,4,5,6,7,8,9,10,11,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,34,35,36,37,38,39:goto i
default:}
switch e-98{case 0,3:goto a
case 1,2:goto i
default:}
if e==48{goto a
}
i: *_i32(a,uint32(v))=c-base.B2i32(e==137)
goto a
A:aw= *_i32(a,uint32(l0)+68)
J=aw+h*28
K=base.B2i32(x==124)+w
if h!=K{goto B
}
C: *_i32(a,uint32(v))=c
L=b-20
N=h-c
*_i32(a,uint32(L))=N
ay=int32(*_u8(a,uint32(J)+16))
if ay&1==0{goto a
}
az= *_i32(a,uint32(J)+8)
*_i32(a,uint32(L))=az+N
goto a
g:goto A
B:Fn13628(m,l0,H,I,K,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
goto C
z:if o== -1{goto c
}
R= -1
if o==l{y=R
goto h
}
Fn13627(m,l0,O,c,o,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
y=R
goto h
r:ag=12
aL=base.I32_div_s(A,ag)
Fn13751(m,i,aL+1,ag,9915,9916)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto e
s:Fn11415(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
goto f
goto f
}
func Fn14489(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,am,an,ao,ap,aq,ar,as,C,at,au,b,k,l,D int32
var c,E,av,aw,ax,n,ay,F,G,H,I,J,K,d,e,az int32
var aA,L,aB,aC,o,p,q,r,N,aD,O,P,Q,h,R,aE int32
var S,s,aF,T,i,U,aG,V,t,aH,W,j,X,aI,Y,u int32
var aJ,aK,aL,Z,aM,aN,aO,aP,aa,ab,v,ac,f,ad,aQ,aR int32
var aS,w,aT,ae,af,aU,aV,ag,x,ah,y,ai,g,aj,aW,aX int32
var aY,z,aZ,ak,al,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
_,_,_,_=ao,ar,aK,a2
A= *_i32(a,uint32(l0)+444)
B= *_i32(a,uint32(l0)+uint32(_consts[113]))
if uint32(B+l1)<uint32(A){goto h
}
an= *_i32(a,uint32(l0)+uint32(_consts[114]))
if an!=0{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[114]))=1
*_i32(a,uint32(l0)+uint32(_consts[115]))=l1
b:ao=Fn14597(m,l0,93,-1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+408)
ar=Fn14597(m,l0,84,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
C= *_i32(a,uint32(l0)+uint32(_consts[113]))
at=int32(*(*uint8)(unsafe.Add(a,_consts[116])))
if at==0{b=0
goto i
}
au=Fn37997(m,8788631)
a=m.M
b=au+1
i:k=C+b
l= *_i32(a,uint32(l0)+uint32(_consts[117]))
if uint32(k)<uint32(l){goto c
}
if l!=0{goto j
}
D=256
k:c=D
l:if uint32(c)<=uint32(k){c=c<<1
goto l
}
E= *_i32(a,uint32(l0)+uint32(_consts[118]))
av= *_i32(a,uint32(l0)+uint32(_consts[119]))
aw= *_i32(a,uint32(E))
ax= *_i32(a,uint32(aw)+4)
n=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,E,av,c<<2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if n==0{goto c
}
F= *_i32(a,uint32(l0)+uint32(_consts[117]))
G=(c-F)<<2
if G!=0{goto m
}
n: *_i32(a,uint32(l0)+uint32(_consts[119]))=n
*_i32(a,uint32(l0)+uint32(_consts[117]))=c
c:if b==0{goto d
}
H=b&3
I=C<<2
J= *_i32(a,uint32(l0)+uint32(_consts[119]))
K=0
if 4<=uint32(b){goto o
}
p=K
p:q=p+8788630
r=J+(p<<2+I)
N=H
q:aD=int32(*_i8(a,uint32(q)))
*_i32(a,uint32(r))=aD
O=1
P=N-O
if P!=0{q=q+O
r=r+4
N=P
goto q
}
d: *_i32(a,uint32(l0)+uint32(_consts[113]))=k
Q= *_i32(a,uint32(l2)+20)
if Q!=0{goto r
}
s:s=0
t:if s!=0{goto u
}
v:T= *_i32(a,uint32(l2)+20)
if T!=0{goto w
}
x:t=0
y:if t!=0{goto z
}
A:W= *_i32(a,uint32(l2)+20)
if W!=0{goto B
}
C:u=0
D:if u!=0{goto E
}
F:aK=Fn14597(m,l0,84,aq)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Z= *_i32(a,uint32(l2)+40)
if Z==0{goto e
}
aM= *_i32(a,uint32(l0)+68)
aN= *_i32(a,uint32(aM)+84)
aO=int32(*_u8(a,uint32(aN+Z-1)))
if aO!=63{goto e
}
aP= *_i32(a,uint32(l0)+uint32(_consts[113]))
x=aP
G:ah=x+1
y= *_i32(a,uint32(l0)+uint32(_consts[117]))
if uint32(ah)<uint32(y){goto f
}
if y!=0{goto H
}
ai=256
I:g=ai
J:if uint32(g)<=uint32(ah){g=g<<1
goto J
}
aj= *_i32(a,uint32(l0)+uint32(_consts[118]))
aW= *_i32(a,uint32(l0)+uint32(_consts[119]))
aX= *_i32(a,uint32(aj))
aY= *_i32(a,uint32(aX)+4)
z=m.T0[aY].(func(*base.Module,int32,int32,int32)int32)(m,aj,aW,g<<2)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if z==0{goto f
}
ak= *_i32(a,uint32(l0)+uint32(_consts[117]))
al=(g-ak)<<2
if al!=0{goto K
}
L: *_i32(a,uint32(l0)+uint32(_consts[119]))=z
*_i32(a,uint32(l0)+uint32(_consts[117]))=g
f:a0= *_i32(a,uint32(l0)+uint32(_consts[119]))
*_i32(a,uint32(a0+x<<2))=62
a1= *_i32(a,uint32(l0)+uint32(_consts[113]))
*_i32(a,uint32(l0)+uint32(_consts[113]))=a1+1
a2=Fn14597(m,l0,93,A)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(l0)+uint32(_consts[113]))
if a4!=0{goto M
}
N:a6= *_i32(a,uint32(l0)+420)
if a6!=2{goto O
}
P:ba= *_i32(a,uint32(l0)+uint32(_consts[120]))
if l1!=ba{goto Q
}
R:return
h:am= *_i32(a,uint32(l0)+uint32(_consts[120]))
if am<0{goto S
}
T: *_i32(a,uint32(l0)+uint32(_consts[121]))=B
goto b
S: *_i32(a,uint32(l0)+uint32(_consts[120]))=l1
goto T
a:return
j:D=l
goto k
m:base.MemoryFill(m,n+F<<2,int32(0),G)
goto n
o:d=K
e=I+J
U:az=int32(*_i8(a,uint32(d)+uint32(_consts[122])))
*_i32(a,uint32(e+12))=az
aA=int32(*_i8(a,uint32(d)+uint32(_consts[123])))
*_i32(a,uint32(e+8))=aA
L=4
aB=int32(*_i8(a,uint32(d)+uint32(_consts[124])))
*_i32(a,uint32(e+L))=aB
aC=int32(*_i8(a,uint32(d)+uint32(_consts[116])))
*_i32(a,uint32(e))=aC
o=d+L
if b&-4!=o{d=o
e=e+16
goto U
}
if H==0{goto d
}
p=o
goto p
r:h=Q
V:R= *_i32(a,uint32(h)+4)
if R==0{goto W
}
aE= *_i32(a,uint32(R))
if aE==158{s=h
goto t
}
W:S= *_i32(a,uint32(h))
if S!=0{h=S
goto V
}
goto s
u:Fn14501(m,l0,l1,l2,s)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto v
w:i=T
X:U= *_i32(a,uint32(i)+4)
if U==0{goto Y
}
aG= *_i32(a,uint32(U))
if aG==49{t=i
goto y
}
Y:V= *_i32(a,uint32(i))
if V!=0{i=V
goto X
}
goto x
z:Fn14501(m,l0,l1,l2,t)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto A
B:j=W
Z:X= *_i32(a,uint32(j)+20)
if X==0{goto aa
}
aI=Fn14443(m,X,8926658)
a=m.M
if aI==0{u=j
goto D
}
aa:Y= *_i32(a,uint32(j))
if Y!=0{j=Y
goto Z
}
goto C
E:Fn14501(m,l0,l1,l2,u)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto F
e:aa= *_i32(a,uint32(l0)+uint32(_consts[113]))
ab=aa+1
v= *_i32(a,uint32(l0)+uint32(_consts[117]))
if uint32(ab)<uint32(v){goto g
}
if v!=0{goto ab
}
ac=256
ac:f=ac
ad:if uint32(f)<=uint32(ab){f=f<<1
goto ad
}
ad= *_i32(a,uint32(l0)+uint32(_consts[118]))
aQ= *_i32(a,uint32(l0)+uint32(_consts[119]))
aR= *_i32(a,uint32(ad))
aS= *_i32(a,uint32(aR)+4)
w=m.T0[aS].(func(*base.Module,int32,int32,int32)int32)(m,ad,aQ,f<<2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if w==0{goto g
}
ae= *_i32(a,uint32(l0)+uint32(_consts[117]))
af=(f-ae)<<2
if af!=0{goto ae
}
af: *_i32(a,uint32(l0)+uint32(_consts[119]))=w
*_i32(a,uint32(l0)+uint32(_consts[117]))=f
g:aU= *_i32(a,uint32(l0)+uint32(_consts[119]))
*_i32(a,uint32(aU+aa<<2))=63
aV= *_i32(a,uint32(l0)+uint32(_consts[113]))
ag=aV+1
*_i32(a,uint32(l0)+uint32(_consts[113]))=ag
x=ag
goto G
ab:ac=v
goto ac
ae:base.MemoryFill(m,w+ae<<2,int32(0),af)
goto af
H:ai=y
goto I
K:base.MemoryFill(m,z+ak<<2,int32(0),al)
goto L
M:Fn14482(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto N
O:a7= *_i32(a,uint32(l0)+uint32(_consts[125]))
Fn14471(m,10,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l0)+uint32(_consts[126]))
*_i32(a,uint32(l0)+uint32(_consts[126]))=a9+1
goto P
Q: *_i32(a,uint32(l0)+uint32(_consts[120]))=l1
goto R
}
func Fn14992(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,bA,p,q,Q,R,S,r,T,U,V,W,X,s,c int32
var bB,Y,bC,Z,bD,aa,bE,ab,bF,ac,bG,ad,bH,ae,bI,af int32
var bJ,ag,bK,ah,bL,ai,bM,aj,bN,ak,bO,al,bP,am,bQ,t int32
var an,ao,ap,k,l,aq,u,f,ar,as,at,au,b,av,aw,ax int32
var bR,ay,bS,az,bT,aA,bU,aB,bV,aC,bW,aD,bX,aE,bY,aF int32
var bZ,aG,b0,aH,b1,aI,b2,aJ,b3,aK,b4,aL,b5,aM,aN,b6 int32
var n,v,aO,aP,o,w,i,x,y,aQ,aR,aS,z,aT,aU,aV int32
var A,aW,aX,b7,B,aY,aZ,a0,a1,C,D,a2,g,a3,a4,b8 int32
var a5,b9,a6,ca,a7,cb,E,a8,a9,ba,j,F,bb,cc,bc,bd int32
var G,be,bf,bg,H,bh,bi,cd,I,bj,bk,bl,bm,J,K,bn int32
var h,bo,bp,ce,bq,cf,br,cg,bs,ch,L,bt,bu,bv,N,O int32
var bw,ci,cj,bx,by,bz,P int32
d=l0&65535
e=int32(uint32(l0)>>16)
if l2==1{goto f
}
if l1!=0{goto g
}
bz=1
h:P=bz
b:return P
f:bA=int32(*_u8(a,uint32(l1)))
p=d+bA
if 65520<uint32(p){goto i
}
q=p
j:Q=q+e
R=Q<<16
if 65520<uint32(Q){goto k
}
S=R
l:P=S|q
goto b
i:q=p-65521
goto j
k:S=R+983040
goto l
g:if 16<=uint32(l2){goto m
}
if l2==0{j=d
F=e
goto c
}
aR=l2&3
if aR==0{goto n
}
aS=l2
z=l1
aT=d
aU=e
aV=aR
o:A=1
aW=z+A
aX=aS-A
b7=int32(*_u8(a,uint32(z)))
B=aT+b7
aY=B+aU
aZ=aV-A
if aZ!=0{aS=aX
z=aW
aT=B
aU=aY
aV=aZ
goto o
}
a0=aX
a1=aW
C=B
D=aY
p:if uint32(l2)<4{j=C
F=D
goto c
}
a2=a0
g=a1
a3=C
a4=D
q:b8=int32(*_u8(a,uint32(g)))
a5=a3+b8
b9=int32(*_u8(a,uint32(g+1)))
a6=a5+b9
ca=int32(*_u8(a,uint32(g+2)))
a7=a6+ca
cb=int32(*_u8(a,uint32(g+3)))
E=a7+cb
a8=E+(a7+(a6+(a4+a5)))
a9=4
ba=a2-a9
if ba!=0{a2=ba
g=g+a9
a3=E
a4=a8
goto q
}
j=E
F=a8
c:bb=65521
cc=base.I32_rem_u_s(F,bb)
if 65520<uint32(j){goto r
}
bc=j
s:P=cc<<16|bc
goto b
d:bz=by<<16|bx
goto h
a:bw=65521
ci=base.I32_rem_u_s(O,bw)
cj=base.I32_rem_u_s(N,bw)
bx=cj
by=ci
goto d
e:if uint32(i)<4{N=J
O=K
goto a
}
bn=bl
h=bm
bo=J
bp=K
t:ce=int32(*_u8(a,uint32(h)))
bq=bo+ce
cf=int32(*_u8(a,uint32(h+1)))
br=bq+cf
cg=int32(*_u8(a,uint32(h+2)))
bs=br+cg
ch=int32(*_u8(a,uint32(h+3)))
L=bs+ch
bt=L+(bs+(br+(bp+bq)))
bu=4
bv=bn-bu
if bv!=0{bn=bv
h=h+bu
bo=L
bp=bt
goto t
}
N=L
O=bt
goto a
u:bd=i
G=w
be=x
bf=y
bg=aQ
v:H=1
bh=G+H
bi=bd-H
cd=int32(*_u8(a,uint32(G)))
I=be+cd
bj=I+bf
bk=bg-H
if bk!=0{bd=bi
G=bh
be=I
bf=bj
bg=bk
goto v
}
bl=bi
bm=bh
J=I
K=bj
goto e
m:if 5552<=uint32(l2){goto w
}
ar=l1
as=l2
at=d
au=e
x:b=ar
av=as
aw=at
ax=au
y:bR=int32(*_u8(a,uint32(b)))
ay=aw+bR
bS=int32(*_u8(a,uint32(b+1)))
az=ay+bS
bT=int32(*_u8(a,uint32(b+2)))
aA=az+bT
bU=int32(*_u8(a,uint32(b+3)))
aB=aA+bU
bV=int32(*_u8(a,uint32(b+4)))
aC=aB+bV
bW=int32(*_u8(a,uint32(b+5)))
aD=aC+bW
bX=int32(*_u8(a,uint32(b+6)))
aE=aD+bX
bY=int32(*_u8(a,uint32(b+7)))
aF=aE+bY
bZ=int32(*_u8(a,uint32(b+8)))
aG=aF+bZ
b0=int32(*_u8(a,uint32(b+9)))
aH=aG+b0
b1=int32(*_u8(a,uint32(b+10)))
aI=aH+b1
b2=int32(*_u8(a,uint32(b+11)))
aJ=aI+b2
b3=int32(*_u8(a,uint32(b+12)))
aK=aJ+b3
b4=int32(*_u8(a,uint32(b+13)))
aL=aK+b4
b5=int32(*_u8(a,uint32(b+14)))
aM=aL+b5
aN=15
b6=int32(*_u8(a,uint32(b+aN)))
n=aM+b6
v=ay+ax+az+aA+aB+aC+aD+aE+aF+aG+aH+aI+aJ+aK+aL+aM+n
aO=16
aP=b+aO
o=av-aO
if uint32(aN)<uint32(o){b=aP
av=o
aw=n
ax=v
goto y
}
if o==0{N=n
O=v
goto a
}
w=aP
i=o
x=n
y=v
z:aQ=i&3
if aQ!=0{goto u
}
bl=i
bm=w
J=x
K=y
goto e
w:r=l1
T=l2
U=d
V=e
A:W=U
X=V
s=0
B:c=r+s
bB=int32(*_u8(a,uint32(c)))
Y=W+bB
bC=int32(*_u8(a,uint32(c+1)))
Z=Y+bC
bD=int32(*_u8(a,uint32(c+2)))
aa=Z+bD
bE=int32(*_u8(a,uint32(c+3)))
ab=aa+bE
bF=int32(*_u8(a,uint32(c+4)))
ac=ab+bF
bG=int32(*_u8(a,uint32(c+5)))
ad=ac+bG
bH=int32(*_u8(a,uint32(c+6)))
ae=ad+bH
bI=int32(*_u8(a,uint32(c+7)))
af=ae+bI
bJ=int32(*_u8(a,uint32(c+8)))
ag=af+bJ
bK=int32(*_u8(a,uint32(c+9)))
ah=ag+bK
bL=int32(*_u8(a,uint32(c+10)))
ai=ah+bL
bM=int32(*_u8(a,uint32(c+11)))
aj=ai+bM
bN=int32(*_u8(a,uint32(c+12)))
ak=aj+bN
bO=int32(*_u8(a,uint32(c+13)))
al=ak+bO
bP=int32(*_u8(a,uint32(c+14)))
am=al+bP
bQ=int32(*_u8(a,uint32(c+15)))
t=am+bQ
an=Y+X+Z+aa+ab+ac+ad+ae+af+ag+ah+ai+aj+ak+al+am+t
ao=s+16
if ao!=5552{W=t
X=an
s=ao
goto B
}
ap=65521
k=base.I32_rem_u_s(an,ap)
l=base.I32_rem_u_s(t,ap)
aq=5552
u=r+aq
f=T-aq
if 5551<uint32(f){r=u
T=f
U=l
V=k
goto A
}
if f==0{bx=l
by=k
goto d
}
if uint32(f)<16{w=u
i=f
x=l
y=k
goto z
}
ar=u
as=f
at=l
au=k
goto x
n:a0=l2
a1=l1
C=d
D=e
goto p
r:bc=j-bb
goto s
}
func Fn15303(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,ae,af,f,ag,v,ah,w,ai,p,aj,h,x,b,y,z int32
var ak,al,A,B,am,an,C,ao,i,j,D,E,F,ap,G,H int32
var aq,k,g,I,ar,as,J,at,au,K,L,av,N,aw,ax,ay int32
var l,n,O,P,Q,az,R,S,aA,o,T,aB,aC,U,aD,aE int32
var aF,V,aG,W,aH,q,aI,r,s,X,aJ,Y,aK,Z,aL,aa int32
var aM,aN,ab,aO,aP,aQ,d,aR,aS,e,aT,c,aU int32
var t,ac,u int64
ad=m.G0
ae=m.G4
if ad-ae<65536{goto f
}
af=m.G0
m.G0=af-32
f= -1
if l0==0{c=f
goto b
}
ag= *_i32(a,uint32(l0)+296)
if ag==0{goto g
}
h:w= *_i32(a,uint32(l0))
if w==0{goto i
}
h=w
j:if l1==0{goto k
}
ak= *_i32(a,uint32(l1)+108)
if ak== -554844497{goto l
}
base.MemoryFill(m,h,int32(0),int32(128))
al= *_i32(a,uint32(l0))
base.MemoryCopy(m,al,l1,int32(112))
m:if l2!=0{goto n
}
A=l0
o:B=A
p: *_i32(a,uint32(l0)+4)=B
*_i64(a,uint32(l0)+300)=0
am= *_i32(a,uint32(l0)+48)
if am==0{goto q
}
r:i=0
if l0==i{k=i
goto c
}
j= *_i32(a,uint32(l0)+40)
if j<=0{k=i
goto c
}
D=1
E=j-D
*_i32(a,uint32(l0)+40)=E
F= *_i32(a,uint32(l0)+48)
if j!=D{goto s
}
G=i
t: *_i32(a,uint32(l0)+36)=G
H=F+E<<2
aq= *_i32(a,uint32(H))
*_i32(a,uint32(H))=0
k=aq
c:if k!=0{goto u
}
v:t=0
*_i64(a,uint32(l0)+36)=t
*_i64(a,uint32(l0)+88)=t
*_i64(a,uint32(l0)+20)=t
T=0
*_i32(a,uint32(l0)+172)=T
*_i64(a,uint32(l0)+28)=4294967295
aB= *_i32(a,uint32(l0)+64)
if aB==T{goto w
}
x: *_i64(a,uint32(l0)+52)=0
aE= *_i32(a,uint32(l0)+196)
if aE==0{goto y
}
z: *_i64(a,uint32(l0)+184)=0
W= *_i32(a,uint32(l0)+244)
if W==0{goto A
}
r=W
B:s=1
*_i32(a,uint32(l0)+236)=s
*_i32(a,uint32(r))= -1
*_i32(a,uint32(l0)+232)=r
*_i32(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+12)=s
*_i64(a,uint32(l0)+356)=17592186044417
*_i32(a,uint32(l0)+100)=s
X= *(*int32)(unsafe.Add(a,_consts[127]))
*_i32(a,uint32(l0)+276)=X
if X!=0{goto C
}
D:Y= *(*int32)(unsafe.Add(a,_consts[128]))
*_i32(a,uint32(l0)+104)=Y
if Y!=0{goto E
}
F:Z= *(*int32)(unsafe.Add(a,_consts[129]))
*_i32(a,uint32(l0)+268)=Z
if Z!=0{goto G
}
H:aa= *(*int32)(unsafe.Add(a,_consts[130]))
*_i32(a,uint32(l0)+208)=aa
if aa==0{goto I
}
J:ab= *(*int32)(unsafe.Add(a,_consts[131]))
*_i32(a,uint32(l0)+16)=ab
if ab!=0{goto K
}
L:aP= *(*int32)(unsafe.Add(a,_consts[132]))
if aP==0{goto M
}
N: *_i32(a,uint32(l0)+116)=10314
*_i32(a,uint32(l0)+112)=10315
*_i32(a,uint32(l0)+136)=2
d=0
*_i32(a,uint32(l0)+216)=d
*_i32(a,uint32(l0)+204)=d
*_i32(a,uint32(l0)+68)=d
*_i32(a,uint32(l0)+444)=d
*_i32(a,uint32(l0)+284)=d
*_i32(a,uint32(l0)+248)=d
*_i32(a,uint32(l0)+480)=5
*_i64(a,uint32(l0)+464)=1
ac=0
*_i64(a,uint32(l0)+80)=ac
*_i64(a,uint32(l0)+72)=ac
*_i32(a,uint32(l0)+108)=l0
aR= *_i32(a,uint32(l0)+484)
if aR!=0{c=d
goto b
}
aS= *(*int32)(unsafe.Add(a,_consts[133]))
e=m.T0[aS].(func(*base.Module,int32)int32)(m,28)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if e!=0{goto O
}
P: *_i32(a,uint32(l0)+484)=e
if e!=0{c=d
goto b
}
c= -1
b:aU=m.G0
m.G0=aU+32
return c
f:base.Wasm_trap_unreachable()
for{}
g:v=Fn15095(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+296)=v
if v==0{c=f
goto b
}
goto h
a:return 0
i:ai= *(*int32)(unsafe.Add(a,_consts[133]))
p=m.T0[ai].(func(*base.Module,int32)int32)(m,128)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0))=p
if p==0{c=f
goto b
}
h=p
goto j
k:x=0
base.MemoryFill(m,h,x,int32(128))
b= *_i32(a,uint32(l0))
if b==x{goto Q
}
*_i32(a,uint32(b)+124)=0
*_i32(a,uint32(b)+120)=10351
*_i32(a,uint32(b)+116)=10352
*_i32(a,uint32(b)+60)=10334
*_i32(a,uint32(b)+56)=10333
*_i32(a,uint32(b)+108)= -554844497
*_i32(a,uint32(b)+104)=10341
*_i32(a,uint32(b))=10319
*_i32(a,uint32(b)+96)=10339
*_i32(a,uint32(b)+20)=10324
*_i32(a,uint32(b)+16)=10323
*_i32(a,uint32(b)+12)=10322
*_i32(a,uint32(b)+8)=10321
*_i32(a,uint32(b)+4)=10320
*_i32(a,uint32(b)+36)=10328
*_i32(a,uint32(b)+32)=10327
*_i32(a,uint32(b)+24)=10325
*_i32(a,uint32(b)+100)=10340
y=10336
*_i32(a,uint32(b)+68)=y
*_i32(a,uint32(b)+64)=10335
*_i32(a,uint32(b)+52)=10332
*_i32(a,uint32(b)+48)=10331
*_i32(a,uint32(b)+44)=10330
*_i32(a,uint32(b)+40)=10329
*_i32(a,uint32(b)+28)=10326
z=10317
*_i32(a,uint32(b)+92)=z
*_i32(a,uint32(b)+88)=z
*_i32(a,uint32(b)+84)=10316
*_i32(a,uint32(b)+80)=10338
*_i32(a,uint32(b)+76)=10337
*_i32(a,uint32(b)+72)=y
Q:B=l0
goto p
l:base.MemoryCopy(m,h,l1,int32(128))
goto m
n:A=l2
goto o
q:an= *(*int32)(unsafe.Add(a,_consts[133]))
C=m.T0[an].(func(*base.Module,int32)int32)(m,20)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l0)+44)=5
*_i32(a,uint32(l0)+48)=C
if C==0{c=f
goto b
}
goto r
s:ap= *_i32(a,uint32(F+j<<2-8))
G=ap
goto t
u:g=k
R:I= *_i32(a,uint32(g)+4)
if I!=0{goto S
}
T:J= *_i32(a,uint32(g)+48)
if J!=0{goto U
}
V:K= *_i32(a,uint32(g)+40)
if K==0{goto d
}
L= *_i32(a,uint32(g)+12)
if L==0{goto d
}
m.T0[K].(func(*base.Module,int32))(m,L)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d:N= *_i32(a,uint32(g))
if N!=0{goto W
}
X:ax= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[ax].(func(*base.Module,int32))(m,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l=0
if l0==l{o=l
goto e
}
n= *_i32(a,uint32(l0)+40)
if n<=0{o=l
goto e
}
O=1
P=n-O
*_i32(a,uint32(l0)+40)=P
Q= *_i32(a,uint32(l0)+48)
if n!=O{goto Y
}
R=l
Z: *_i32(a,uint32(l0)+36)=R
S=Q+P<<2
aA= *_i32(a,uint32(S))
*_i32(a,uint32(S))=0
o=aA
e:if o!=0{g=o
goto R
}
goto v
S:ar= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[ar].(func(*base.Module,int32))(m,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto T
U:at= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[at].(func(*base.Module,int32))(m,J)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto V
W:Fn15548(m,N)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto X
Y:az= *_i32(a,uint32(Q+n<<2-8))
R=az
goto Z
w:aC= *(*int32)(unsafe.Add(a,_consts[133]))
U=m.T0[aC].(func(*base.Module,int32)int32)(m,40)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l0)+60)=10
*_i32(a,uint32(l0)+64)=U
if U==0{c=f
goto b
}
goto x
y:aF= *(*int32)(unsafe.Add(a,_consts[133]))
V=m.T0[aF].(func(*base.Module,int32)int32)(m,40)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+192)=10
*_i32(a,uint32(l0)+196)=V
if V==0{c=f
goto b
}
goto z
A:aH= *(*int32)(unsafe.Add(a,_consts[133]))
q=m.T0[aH].(func(*base.Module,int32)int32)(m,40)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+240)=10
*_i32(a,uint32(l0)+244)=q
if q==0{c=f
goto b
}
r=q
goto B
C:aJ= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=aJ|4
goto D
E:aK= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=aK|16
goto F
G:aL= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=aL|128
goto H
I:aM= *_i32(a,uint32(l0))
*_i32(a,uint32(aM)+72)=10349
aN= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=aN|256
goto J
K:aO= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=aO|2
goto L
M:aQ= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=aQ|64
goto N
O:u=0
*_i64(a,uint32(e)+16)=u
*_i32(a,uint32(e)+24)=0
*_i64(a,uint32(e)+8)=u
*_i64(a,uint32(e))=u
*_i32(a,uint32(e)+20)=2147483647
goto P
}
func Fn16909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,o,p,d,g,q,r,s,t,u,v,b,w,x,y,z int32
var A,B,C,h,i,D,j,k,E,F,l,G,H,I,e,J int32
var K,c,L,N,O,P,n,Q int32
f= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(f)+116)
p= *_i32(a,uint32(o)+40)
d=p&8
if d!=0{goto e
}
g= *_i32(a,uint32(f))
if g<772{goto e
}
if g==65536{goto e
}
q= *_i32(a,uint32(l0)+116)
switch q-1{case 0:goto m
default:case 2:goto n
case 3,4:goto o
case 7:goto p
case 12:goto q
case 41:goto r
case 42:goto s
}
a:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
Fn17929(m,9121391,420,8717849)
a=m.M
P=m.ExcPending
if P!=0{goto d
}
n=0
Fn16899(m,l0,10,244,n,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
return 0
e:w= *_i32(a,uint32(l0)+116)
switch w-1{case 0:goto t
default:case 2:goto u
case 3,4:goto v
case 5:goto f
case 6:goto g
case 7:goto w
case 9:goto x
case 10:goto y
case 12:goto z
case 19:goto A
case 49:goto B
}
b:if l1!=257{goto a
}
if d==0{goto a
}
*_i32(a,uint32(l0)+52)=3
e=0
*_i32(a,uint32(l0)+180)=e
if l0==e{c=e
goto i
}
J= *_i32(a,uint32(l0))
if J!=0{c=e
goto i
}
K= *_i32(a,uint32(l0)+40)
c=K
i:L= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=L& -16
N= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=N|9
return 0
c: *_i32(a,uint32(l0)+116)=b
return 1
m:switch l1-4{case 0:b=10
goto c
default:goto a
case 9:goto C
case 20:goto D
}
s:if l1!=20{goto a
}
b=12
goto c
o:if l1!=15{goto a
}
b=43
goto c
p:if l1!=11{goto a
}
b=4
goto c
r:r= *_i32(a,uint32(l0)+952)
if r!=0{goto E
}
switch l1-11{case 0:goto F
default:goto a
case 2:b=8
goto c
}
n:if l1!=8{goto a
}
b=42
goto c
q:if l1!=2{goto a
}
b=3
goto c
E:if l1!=20{goto a
}
b=12
goto c
F:b=4
goto c
C:t= *_i32(a,uint32(l0)+2616)
if t!=1{goto a
}
*_i32(a,uint32(l0)+2616)=4
u=Fn16971(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto d
}
if u==0{goto a
}
b=8
goto c
D:s=int32(*_u8(a,uint32(l0)+225))
if s&32!=0{goto a
}
b=49
goto c
d:return 0
t:if l1!=0{goto b
}
*_i32(a,uint32(l0)+116)=45
return 1
y:if l1!=20{goto b
}
*_i32(a,uint32(l0)+116)=12
return 1
x:if l1!=257{goto a
}
*_i32(a,uint32(l0)+116)=11
return 1
A:I= *_i32(a,uint32(l0)+2132)
if I!=0{goto G
}
if l1!=257{goto a
}
*_i32(a,uint32(l0)+116)=11
return 1
j: *_i32(a,uint32(l0)+116)=9
return 1
w:if l1!=14{goto b
}
goto j
H:G= *_i32(a,uint32(l0)+608)
H=int32(*_u8(a,uint32(G)+20))
if H&84!=0{goto a
}
*_i32(a,uint32(l0)+116)=8
return 1
k: *_i32(a,uint32(l0)+116)=7
return 1
I:if l1!=12{goto b
}
goto k
g:switch l1-13{case 0:goto H
case 1:goto j
default:goto b
}
f:F= *_i32(a,uint32(l0)+608)
l= *_i32(a,uint32(F)+16)
if l&422!=0{goto I
}
if l1!=12{goto g
}
if l&72!=0{goto k
}
goto g
v:if l1!=22{goto f
}
E= *_i32(a,uint32(l0)+2108)
if E==0{goto f
}
*_i32(a,uint32(l0)+116)=6
return 1
u:x= *_i32(a,uint32(l0)+952)
if x!=0{goto J
}
if l1!=3{goto l
}
if d==0{goto l
}
*_i32(a,uint32(l0)+116)=2
return 1
B:if l1!=2{goto b
}
*_i32(a,uint32(l0)+116)=3
return 1
z:if l1==2{goto K
}
if l1!=3{goto b
}
if d==0{goto b
}
*_i32(a,uint32(l0)+116)=2
return 1
K: *_i32(a,uint32(l0)+116)=3
return 1
J:y= *_i32(a,uint32(l0)+2132)
if y!=0{goto L
}
if l1!=257{goto a
}
*_i32(a,uint32(l0)+116)=11
return 1
L:if l1!=4{goto b
}
*_i32(a,uint32(l0)+116)=10
return 1
l:z= *_i32(a,uint32(l0)+36)
if z<769{goto h
}
A= *_i32(a,uint32(l0)+2200)
if A==0{goto h
}
if l1!=257{goto h
}
B= *_i32(a,uint32(l0)+1896)
C= *_i32(a,uint32(B)+740)
if C!=0{*_i32(a,uint32(l0)+116)=11
h=1
*_i32(a,uint32(l0)+952)=h
return h
}
h:i= *_i32(a,uint32(l0)+608)
D=int32(*_u8(a,uint32(i)+20))
if D&84==0{goto M
}
j= *_i32(a,uint32(i)+16)
if j&422==0{goto N
}
if l1!=12{goto b
}
O: *_i32(a,uint32(l0)+116)=7
return 1
M:if l1!=11{goto b
}
*_i32(a,uint32(l0)+116)=4
return 1
N:if j&72!=0{goto P
}
k=0
Q:if k!=0{goto O
}
if l1!=14{goto b
}
*_i32(a,uint32(l0)+116)=9
return 1
P:k=base.B2i32(l1==12)
goto Q
G:if l1!=4{goto b
}
*_i32(a,uint32(l0)+116)=10
return 1
}
func Fn17365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,dY,r,dZ,d0,d1,aX,d2,d3,d4,aY,d5,h,d6,b,d7 int32
var d8,d9,ea,eb,aZ,a0,a1,a2,w,x,G,H,I,a3,ec,ed int32
var ee,ef,a4,a5,a6,J,a7,eg,a8,a9,ba,bb,bc,c,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,K int32
var eh,ei,ej,ek,bK,bL,bM,d,el,em,en,eo,ep,eq,er,es int32
var bN,L,et,bO,eu,k,e,bP,ev,bQ,ew,bR,ex,bS,ey,bT int32
var ez,bU,bV,s,l,bW,eA,bX,bY,eB,bZ,N,eC,b0,b1,b2 int32
var eD,b3,O,b4,b5,P,eE,b6,b7,b8,eF,Q,R,S,eG,b9 int32
var eH,T,y,ca,cb,cc,U,cd,ce,V,W,cf,cg,X,Y,ch int32
var Z,aa,ci,ab,ac,cj,ck,cl,cm,cn,co,cp,cq,eI,ad,cr int32
var cs,ae,ct,af,ag,cu,ah,ai,cv,aj,ak,cw,cx,z,al,am int32
var an,eJ,cy,eK,ao,A,cz,cA,cB,ap,cC,cD,aq,ar,cE,cF int32
var as,at,cG,au,av,cH,aw,ax,cI,cJ,cK,cL,cM,cN,cO,cP int32
var eL,ay,cQ,cR,az,cS,aA,aB,cT,aC,aD,cU,aE,aF,cV,cW int32
var B,aG,cX,cY,cZ,c0,c1,aH,c2,eM,eN,C,c3,c4,eO,c5 int32
var D,eP,eQ,c6,eR,n,f,c7,eS,c8,eT,c9,eU,da,eV,db int32
var eW,dc,dd,t,o,de,eX,df,dg,eY,dh,aI,eZ,di,dj,dk int32
var e0,dl,aJ,dm,dn,aK,e1,do,dp,dq,e2,e3,e4,u,e5,e6 int32
var aL,e7,e8,p,g,dr,e9,ds,fa,dt,fb,du,fc,dv,fd,dw int32
var dx,v,q,dy,fe,dz,dA,ff,dB,aM,fg,dC,dD,dE,fh,dF int32
var aN,dG,dH,aO,fi,dI,dJ,dK,fj,fk,fl,dL,dM,dN,dO,dP int32
var fm,fn,fo,fp,i,dQ,fq,dR,aP,fr,E,dS,F,aQ,aR,dT int32
var dU,fs,ft,aS,aT,aU,dV,fu,fv,aV,fw,fx,dW,dX,aW int32
j=0
dY=m.G0
r=dY-16
m.G0=r
dZ= *_i32(a,uint32(l2)+4)
if dZ==j{goto l
}
d2= *_i32(a,uint32(l1)+4)
if d2==0{goto m
}
Fn17286(m,l3)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
h=Fn17288(m,l3)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
b=Fn17288(m,l3)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if b==0{i=j
goto b
}
d8=Fn17385(m,b,l2)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if d8==0{i=j
goto b
}
ea=Fn17385(m,l0,l1)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea==0{i=j
goto b
}
aZ= *_i32(a,uint32(l0)+8)
if aZ<=0{goto n
}
a0= *_i32(a,uint32(b)+8)
a1=0
if a1<a0{goto o
}
a2=a1
p:w=1
x=0
G=a2
H=j
I=j
a3=aZ
q:if G!=0{goto r
}
bb=H
bc=I
s:c=bc^ -1
bd=bb<<5
t:be=1
bf=c&be
bg=int32(uint32(c)>>(uint(be)%32))&bf
bh=int32(uint32(c)>>2)&bg
bi=int32(uint32(c)>>3)&bh
bj=int32(uint32(c)>>4)&bi
bk=int32(uint32(c)>>5)&bj
bl=int32(uint32(c)>>6)&bk
bm=int32(uint32(c)>>7)&bl
bn=int32(uint32(c)>>8)&bm
bo=int32(uint32(c)>>9)&bn
bp=int32(uint32(c)>>10)&bo
bq=int32(uint32(c)>>11)&bp
br=int32(uint32(c)>>12)&bq
bs=int32(uint32(c)>>13)&br
bt=int32(uint32(c)>>14)&bs
bu=int32(uint32(c)>>15)&bt
bv=int32(uint32(c)>>16)&bu
bw=int32(uint32(c)>>17)&bv
bx=int32(uint32(c)>>18)&bw
by=int32(uint32(c)>>19)&bx
bz=int32(uint32(c)>>20)&by
bA=int32(uint32(c)>>21)&bz
bB=int32(uint32(c)>>22)&bA
bC=int32(uint32(c)>>23)&bB
bD=int32(uint32(c)>>24)&bC
bE=int32(uint32(c)>>25)&bD
bF=int32(uint32(c)>>26)&bE
bG=int32(uint32(c)>>27)&bF
bH=int32(uint32(c)>>28)&bG
bI=int32(uint32(c)>>29)&bH
bJ=int32(uint32(c)>>30)&bI
K=bd|bf+bg+bh+bi+bj+bk+bl+bm+bn+bo+bp+bq+br+bs+bt+bu+bv+bw+bx+by+bz+bA+bB+bC+bD+bE+bF+bG+bH+bI+bJ+int32(uint32(c)>>31)&bJ
eh=Fn17389(m,l0,l0,K)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if eh==0{i=j
goto b
}
ej=Fn17389(m,b,b,K)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if ej==0{i=j
goto b
}
bK= *_i32(a,uint32(l0)+4)
bL= *_i32(a,uint32(b)+4)
if bL<bK{goto u
}
bM=bL
v:d=bM+1
el=Fn17313(m,l0,d)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el==0{i=j
goto b
}
en=Fn17313(m,b,d)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en==0{i=j
goto b
}
ep=Fn17313(m,h,d)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep==0{i=j
goto b
}
er= *_i32(a,uint32(l0))
es= *_i32(a,uint32(er))
bN= -1
L=0
et= *_i32(a,uint32(b)+4)
bO= *_i32(a,uint32(l0)+4)
eu=m.G0
k=eu-16
if(es^bN)&1!=0{goto w
}
e=L
x: *_i32(a,uint32(k)+12)=e
bP=e&(bO^et)
*_i32(a,uint32(l0)+4)=bO^bP
ev= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=ev^bP
bQ= *_i32(a,uint32(l0)+12)
ew= *_i32(a,uint32(b)+12)
*_i32(a,uint32(k)+12)=e
bR=e&(bQ^ew)
*_i32(a,uint32(l0)+12)=bQ^bR
ex= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ex^bR
bS= *_i32(a,uint32(l0)+16)
ey= *_i32(a,uint32(b)+16)
*_i32(a,uint32(k)+12)=e
bT=e&(bS^ey)&4
*_i32(a,uint32(l0)+16)=bS^bT
ez= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=ez^bT
if d<=0{goto c
}
bU= *_i32(a,uint32(b))
bV= *_i32(a,uint32(l0))
if d!=1{goto y
}
b4=L
z:b5=b4<<2
P=bU+b5
eE= *_i32(a,uint32(P))
b6=b5+bV
b7= *_i32(a,uint32(b6))
*_i32(a,uint32(k)+12)=e
b8=e&(b7^eE)
*_i32(a,uint32(b6))=b7^b8
eF= *_i32(a,uint32(P))
*_i32(a,uint32(P))=eF^b8
c:Q=0
R= *_i32(a,uint32(l0)+4)
S=R-1
eG=int32(*_u8(a,uint32(l0)+16))
if eG&4!=0{goto A
}
if R==0{goto B
}
eI= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(eI+S<<2))
cr=0
cs=16
ae=int32(uint32(ad)>>(uint(cs)%32))
if ae!=0{goto C
}
ct=cr
D:if ae!=0{goto E
}
af=ad
F:ag=int32(uint32(af)>>8)
if ag!=0{goto G
}
cu=0
H:if ag!=0{goto I
}
ah=af
J:ai=int32(uint32(ah)>>4)
if ai!=0{goto K
}
cv=0
L:if ai!=0{goto M
}
aj=ah
N:ak=int32(uint32(aj)>>2)
if ak!=0{goto O
}
cw=0
P:if ak!=0{goto Q
}
cx=aj
R:z=S<<5|base.B2i32(ad!=cr)|ct|cu|cv|cw+base.B2i32(1<uint32(cx))
d:al=0
am= *_i32(a,uint32(b)+4)
an=am-1
eJ=int32(*_u8(a,uint32(b)+16))
if eJ&4!=0{goto S
}
if am==0{goto T
}
eL= *_i32(a,uint32(b))
ay= *_i32(a,uint32(eL+an<<2))
cQ=0
cR=16
az=int32(uint32(ay)>>(uint(cR)%32))
if az!=0{goto U
}
cS=cQ
V:if az!=0{goto W
}
aA=ay
X:aB=int32(uint32(aA)>>8)
if aB!=0{goto Y
}
cT=0
Z:if aB!=0{goto aa
}
aC=aA
ab:aD=int32(uint32(aC)>>4)
if aD!=0{goto ac
}
cU=0
ad:if aD!=0{goto ae
}
aE=aC
af:aF=int32(uint32(aE)>>2)
if aF!=0{goto ag
}
cV=0
ah:if aF!=0{goto ai
}
cW=aE
aj:B=an<<5|base.B2i32(ay!=cQ)|cS|cT|cU|cV+base.B2i32(1<uint32(cW))
e:if B<z{goto ak
}
aG=B
al:if aG< -1{goto am
}
cX=3
cY=aG*cX+cX
cZ=0
if cZ<cY{goto an
}
c0=cZ
ao:c1=1
aH=c1
c2=c0+c1
ap:eM= *_i32(a,uint32(b))
eN= *_i32(a,uint32(eM))
C=0
c3=C-aH
c4=31
eO= *_i32(a,uint32(b)+4)
c5= -1
D=eN&int32(uint32(c3)>>(uint(c4)%32))&(int32(uint32(eO-1)>>(uint(c4)%32))^c5)
eP= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=D^eP
eQ= *_i32(a,uint32(b)+4)
c6= *_i32(a,uint32(l0)+4)
eR=m.G0
n=eR-16
if D!=0{goto aq
}
f=C
ar: *_i32(a,uint32(n)+12)=f
c7=f&(c6^eQ)
*_i32(a,uint32(l0)+4)=c6^c7
eS= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=eS^c7
c8= *_i32(a,uint32(l0)+12)
eT= *_i32(a,uint32(b)+12)
*_i32(a,uint32(n)+12)=f
c9=f&(c8^eT)
*_i32(a,uint32(l0)+12)=c8^c9
eU= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=eU^c9
da= *_i32(a,uint32(l0)+16)
eV= *_i32(a,uint32(b)+16)
*_i32(a,uint32(n)+12)=f
db=f&(da^eV)&4
*_i32(a,uint32(l0)+16)=da^db
eW= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=eW^db
if d<=0{goto f
}
dc= *_i32(a,uint32(b))
dd= *_i32(a,uint32(l0))
if d!=1{goto as
}
dm=C
at:dn=dm<<2
aK=dc+dn
e1= *_i32(a,uint32(aK))
do=dn+dd
dp= *_i32(a,uint32(do))
*_i32(a,uint32(n)+12)=f
dq=f&(dp^e1)
*_i32(a,uint32(do))=dp^dq
e2= *_i32(a,uint32(aK))
*_i32(a,uint32(aK))=e2^dq
f:e3=Fn17348(m,h,b,l0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if e3==0{goto au
}
u=0
e5= *_i32(a,uint32(b))
e6= *_i32(a,uint32(e5))
aL= *_i32(a,uint32(b)+4)
e7= *_i32(a,uint32(h)+4)
e8=m.G0
p=e8-16
if e6&int32(uint32(u-aL)>>31)!=0{goto av
}
g=u
aw: *_i32(a,uint32(p)+12)=g
dr=g&(aL^e7)
*_i32(a,uint32(b)+4)=aL^dr
e9= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=e9^dr
ds= *_i32(a,uint32(b)+12)
fa= *_i32(a,uint32(h)+12)
*_i32(a,uint32(p)+12)=g
dt=g&(ds^fa)
*_i32(a,uint32(b)+12)=ds^dt
fb= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+12)=fb^dt
du= *_i32(a,uint32(b)+16)
fc= *_i32(a,uint32(h)+16)
*_i32(a,uint32(p)+12)=g
dv=g&(du^fc)&4
*_i32(a,uint32(b)+16)=du^dv
fd= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=fd^dv
if d<=0{goto g
}
dw= *_i32(a,uint32(h))
dx= *_i32(a,uint32(b))
if d!=1{goto ax
}
dG=u
ay:dH=dG<<2
aO=dw+dH
fi= *_i32(a,uint32(aO))
dI=dH+dx
dJ= *_i32(a,uint32(dI))
*_i32(a,uint32(p)+12)=g
dK=g&(dJ^fi)
*_i32(a,uint32(dI))=dJ^dK
fj= *_i32(a,uint32(aO))
*_i32(a,uint32(aO))=fj^dK
g:fk=Fn17386(m,b,b)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if fk==0{i=u
goto b
}
dL=0
if D!=0{goto az
}
dM=aH
aA:dN=1
dO=c2-dN
if dO!=0{aH=(dL-D)&c3|dM+dN
c2=dO
goto ap
}
am:dP=0
*_i32(a,uint32(l0)+12)=dP
fm=Fn17387(m,l0,l0,K)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if fm==0{i=dP
goto b
}
fo=Fn17386(m,l0,l0)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
i=base.B2i32(fo!=0)
b:if l3!=0{goto aB
}
h:aW=i
i:m.G0=r+16
return aW
l:d0=Fn17312(m,l0,l1)
a=m.M
d1=m.ExcPending
if d1==0{aX=0
*_i32(a,uint32(l0)+12)=aX
aW=base.B2i32(d0!=aX)
goto i
}
a:return 0
m:d3=Fn17312(m,l0,l2)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
aY=0
*_i32(a,uint32(l0)+12)=aY
aW=base.B2i32(d3!=aY)
goto i
n:c= -1
bd=0
goto t
o:a2=a0
goto p
r:ec= *_i32(a,uint32(b))
ed= *_i32(a,uint32(ec+x))
ee= *_i32(a,uint32(l0))
ef= *_i32(a,uint32(ee+x))
a4=w-1
*_i32(a,uint32(r)+8)=a4
a5=0
*_i32(a,uint32(r)+12)=a5-w
a6=ed|ef
if a6!=0{goto aC
}
J=w
aD:a7=J+H
eg= *_i32(a,uint32(r)+12)
a8=eg&a6|I&a4
a9=1
ba=a3-a9
if ba!=0{w=J
x=x+4
G=G-a9
H=a7
I=a8
a3=ba
goto q
}
bb=a7
bc=a8
goto s
aC:J=a5
goto aD
u:bM=bK
goto v
w:e=bN
goto x
y:s=bV
l=bU
bW=L
aE:eA= *_i32(a,uint32(l))
bX= *_i32(a,uint32(s))
*_i32(a,uint32(k)+12)=e
bY=e&(bX^eA)
*_i32(a,uint32(s))=bX^bY
eB= *_i32(a,uint32(l))
*_i32(a,uint32(l))=eB^bY
bZ=4
N=l+bZ
eC= *_i32(a,uint32(N))
b0=s+bZ
b1= *_i32(a,uint32(b0))
*_i32(a,uint32(k)+12)=e
b2=e&(b1^eC)
*_i32(a,uint32(b0))=b1^b2
eD= *_i32(a,uint32(N))
*_i32(a,uint32(N))=eD^b2
b3=8
O=bW+2
if d&2147483646!=O{s=s+b3
l=l+b3
bW=O
goto aE
}
if d&1==0{goto c
}
b4=O
goto z
A:b9= *_i32(a,uint32(l0)+8)
if 0<b9{goto aF
}
cp=Q
aG:if R!=0{goto aH
}
cq=0
aI:z=cq
goto d
aF:eH= *_i32(a,uint32(l0))
T=eH
y=S
ca=Q
cb=b9
cc=Q
aJ:if y!=0{goto aK
}
U= -1
aL:cd=0
ce=16
V= *_i32(a,uint32(T))
W=int32(uint32(V)>>(uint(ce)%32))
if W!=0{goto aM
}
cf=cd
aN:cg=0
if W!=0{goto aO
}
X=V
aP:Y=int32(uint32(X)>>8)
if Y!=0{goto aQ
}
ch=cg
aR:if Y!=0{goto aS
}
Z=X
aT:aa=int32(uint32(Z)>>4)
if aa!=0{goto aU
}
ci=0
aV:if aa!=0{goto aW
}
ab=Z
aX:ac=int32(uint32(ab)>>2)
if ac!=0{goto aY
}
cj=0
aZ:if ac!=0{goto a0
}
ck=ab
a1:if y!=0{goto a2
}
cl=cf|base.B2i32(V!=cg)|ch|ci|cj+base.B2i32(1<uint32(ck))
a3:cm=(U^-1)&32+ca+cl
cn=1
co=cb-cn
if co!=0{T=T+4
y=y-cn
ca=cm
cb=co
cc=U
goto aJ
}
cp=cm
goto aG
aK:U=cc
goto aL
aM:cf=ce
goto aN
aO:X=W
goto aP
aQ:ch=8
goto aR
aS:Z=Y
goto aT
aU:ci=4
goto aV
aW:ab=aa
goto aX
aY:cj=2
goto aZ
a0:ck=ac
goto a1
a2:cl=cd
goto a3
aH:cq=cp
goto aI
B:z=0
goto d
C:ct=cs
goto D
E:af=ae
goto F
G:cu=8
goto H
I:ah=ag
goto J
K:cv=4
goto L
M:aj=ai
goto N
O:cw=2
goto P
Q:cx=ak
goto R
S:cy= *_i32(a,uint32(b)+8)
if 0<cy{goto a4
}
cO=al
a5:if am!=0{goto a6
}
cP=0
a7:B=cP
goto e
a4:eK= *_i32(a,uint32(b))
ao=eK
A=an
cz=al
cA=cy
cB=al
a8:if A!=0{goto a9
}
ap= -1
ba:cC=0
cD=16
aq= *_i32(a,uint32(ao))
ar=int32(uint32(aq)>>(uint(cD)%32))
if ar!=0{goto bb
}
cE=cC
bc:cF=0
if ar!=0{goto bd
}
as=aq
be:at=int32(uint32(as)>>8)
if at!=0{goto bf
}
cG=cF
bg:if at!=0{goto bh
}
au=as
bi:av=int32(uint32(au)>>4)
if av!=0{goto bj
}
cH=0
bk:if av!=0{goto bl
}
aw=au
bm:ax=int32(uint32(aw)>>2)
if ax!=0{goto bn
}
cI=0
bo:if ax!=0{goto bp
}
cJ=aw
bq:if A!=0{goto br
}
cK=cE|base.B2i32(aq!=cF)|cG|cH|cI+base.B2i32(1<uint32(cJ))
bs:cL=(ap^-1)&32+cz+cK
cM=1
cN=cA-cM
if cN!=0{ao=ao+4
A=A-cM
cz=cL
cA=cN
cB=ap
goto a8
}
cO=cL
goto a5
a9:ap=cB
goto ba
bb:cE=cD
goto bc
bd:as=ar
goto be
bf:cG=8
goto bg
bh:au=at
goto bi
bj:cH=4
goto bk
bl:aw=av
goto bm
bn:cI=2
goto bo
bp:cJ=ax
goto bq
br:cK=cC
goto bs
a6:cP=cO
goto a7
T:B=0
goto e
U:cS=cR
goto V
W:aA=az
goto X
Y:cT=8
goto Z
aa:aC=aB
goto ab
ac:cU=4
goto ad
ae:aE=aD
goto af
ag:cV=2
goto ah
ai:cW=aF
goto aj
ak:aG=z
goto al
an:c0=cY
goto ao
au:i=0
goto b
aq:f=c5
goto ar
as:t=dd
o=dc
de=C
bt:eX= *_i32(a,uint32(o))
df= *_i32(a,uint32(t))
*_i32(a,uint32(n)+12)=f
dg=f&(df^eX)
*_i32(a,uint32(t))=df^dg
eY= *_i32(a,uint32(o))
*_i32(a,uint32(o))=eY^dg
dh=4
aI=o+dh
eZ= *_i32(a,uint32(aI))
di=t+dh
dj= *_i32(a,uint32(di))
*_i32(a,uint32(n)+12)=f
dk=f&(dj^eZ)
*_i32(a,uint32(di))=dj^dk
e0= *_i32(a,uint32(aI))
*_i32(a,uint32(aI))=e0^dk
dl=8
aJ=de+2
if d&2147483646!=aJ{t=t+dl
o=o+dl
de=aJ
goto bt
}
if d&1==0{goto f
}
dm=aJ
goto at
av:g= -1
goto aw
ax:v=dx
q=dw
dy=u
bu:fe= *_i32(a,uint32(q))
dz= *_i32(a,uint32(v))
*_i32(a,uint32(p)+12)=g
dA=g&(dz^fe)
*_i32(a,uint32(v))=dz^dA
ff= *_i32(a,uint32(q))
*_i32(a,uint32(q))=ff^dA
dB=4
aM=q+dB
fg= *_i32(a,uint32(aM))
dC=v+dB
dD= *_i32(a,uint32(dC))
*_i32(a,uint32(p)+12)=g
dE=g&(dD^fg)
*_i32(a,uint32(dC))=dD^dE
fh= *_i32(a,uint32(aM))
*_i32(a,uint32(aM))=fh^dE
dF=8
aN=dy+2
if d&2147483646!=aN{v=v+dF
q=q+dF
dy=aN
goto bu
}
if d&1==0{goto g
}
dG=aN
goto ay
az:dM=dL
goto aA
aB:dQ= *_i32(a,uint32(l3)+36)
if dQ!=0{goto bv
}
fq= *_i32(a,uint32(l3)+24)
dR=fq-1
*_i32(a,uint32(l3)+24)=dR
aP= *_i32(a,uint32(l3)+32)
fr= *_i32(a,uint32(l3)+20)
E= *_i32(a,uint32(fr+dR<<2))
if uint32(aP)<=uint32(E){goto j
}
dS= *_i32(a,uint32(l3)+12)
F=aP-E
*_i32(a,uint32(l3)+12)=dS-F
aQ=1
aR=(dS-aQ)&15
if F&aQ==0{aS=F
aT=aR
goto k
}
dT=1
dU=F-dT
if aR!=0{aS=dU
aT=aR-dT
goto k
}
fs= *_i32(a,uint32(l3)+4)
ft= *_i32(a,uint32(fs)+320)
*_i32(a,uint32(l3)+4)=ft
aS=dU
aT=15
k:if aP==E+aQ{goto j
}
aU=aT
dV=aS
bw:if aU==0{goto bx
}
aV=aU-1
by:if aV!=0{goto bz
}
fw= *_i32(a,uint32(l3)+4)
fx= *_i32(a,uint32(fw)+320)
*_i32(a,uint32(l3)+4)=fx
dW=15
bA:dX=dV-2
if dX!=0{aU=dW
dV=dX
goto bw
}
j: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=E
goto h
bv: *_i32(a,uint32(l3)+36)=dQ-1
goto h
bx:fu= *_i32(a,uint32(l3)+4)
fv= *_i32(a,uint32(fu)+320)
*_i32(a,uint32(l3)+4)=fv
aV=15
goto by
bz:dW=aV-1
goto bA
}
func Fn17446(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,as,b,i,at,au,av,U,aw,ax,ay,v,j,k,p,g int32
var C,V,W,q,X,az,aA,aB,r,aC,D,E,w,h,f,aD int32
var c,F,aE,Y,Z,G,aF,aa,H,aG,ab,I,aH,ac,J,aI int32
var ad,ae,aJ,n,aK,af,l,o,ag,K,ah,aL,ai,aM,aj,aN int32
var aO,aP,aQ,aR,s,t,aS,ak,al,am,an,x,u,y,L,z int32
var aT,aU,ao,N,O,aV,P,aW,Q,ap,aX,A,R,S,T,d int32
var e,aY,aZ,aq,a0,a1,a2,a3,a4,a5,ar int32
_,_,_,_,_=ax,aN,aP,a1,a4
B=0
as=m.G0
b=as-16
m.G0=b
i=Fn17400(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if i==0{goto k
}
ax=Fn17932(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
v=B
j=B
k=B
e:p=2
g=v
f:C=g-j
if uint32(C)<=uint32(p){goto l
}
h=C
f=g
m:aD= *_i32(a,uint32(i)+4)
c=aD+j
*_i32(a,uint32(b)+12)=c
if uint32(h)<2{goto n
}
F=c+1
*_i32(a,uint32(b)+12)=F
aE=int32(*_u8(a,uint32(c)))
Y=31
if aE&Y!=Y{goto o
}
Z=h-2
if Z==0{n=F
goto d
}
G=c+2
*_i32(a,uint32(b)+12)=G
aF=int32(*_i8(a,uint32(c)+1))
if 0<=aF{l=G
o=Z
goto c
}
aa=h-3
if aa==0{n=G
goto d
}
H=c+3
*_i32(a,uint32(b)+12)=H
aG=int32(*_i8(a,uint32(c)+2))
if 0<=aG{l=H
o=aa
goto c
}
ab=h-4
if ab==0{n=H
goto d
}
I=c+4
*_i32(a,uint32(b)+12)=I
aH=int32(*_i8(a,uint32(c)+3))
if 0<=aH{l=I
o=ab
goto c
}
ac=h-5
if ac==0{n=I
goto d
}
J=c+5
*_i32(a,uint32(b)+12)=J
aI=int32(*_i8(a,uint32(c)+4))
if 0<=aI{l=J
o=ac
goto c
}
ad=h-6
if ad==0{n=J
goto d
}
ae=c+6
*_i32(a,uint32(b)+12)=ae
aJ=int32(*_i8(a,uint32(c)+5))
if 0<=aJ{l=ae
o=ad
goto c
}
d=123
e=190
b:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9124929,e,8700881)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
aq=0
Fn17930(m,13,d,aq,aq)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
h:a1=Fn17935(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17401(m,i)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
p:ar= -1
q:m.G0=b+16
return ar
r: *_i32(a,uint32(l1))=i
a4=Fn17935(m)
a=m.M
a5=m.ExcPending
if a5==0{ar=T
goto q
}
a:return 0
k:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9124929,125,8700881)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
U=0
Fn17930(m,13,524295,U,U)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto p
s:if 0<=T{goto r
}
d=155
e=314
goto b
t: *_i32(a,uint32(b)+12)=c
ah=Fn17043(m,b+12,b+8,b+4,b,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if ah&128!=0{goto u
}
v:aR= *_i32(a,uint32(b)+12)
s=aR-c+j
if ah&1!=0{goto w
}
t= *_i32(a,uint32(b)+8)
if k==0{goto g
}
if t!=0{goto g
}
aS= *_i32(a,uint32(b)+4)
if aS!=0{goto g
}
ak=k-1
if ak!=0{v=f
j=s
k=ak
goto e
}
T=s
x:goto s
l:V=524295
W=138
q=p-C
X=q+g
if uint32(X)<uint32(q){d=V
e=W
goto b
}
az=Fn17403(m,i,X)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{d=V
e=W
goto b
}
aB= *_i32(a,uint32(i)+4)
r=Fn17207(m,l0,aB+g,q)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if r<=0{goto y
}
w=r+g
if uint32(w)<uint32(r){goto z
}
if uint32(r)<uint32(q){p=q
g=w
goto f
}
h=w-j
f=w
goto m
y:D=142
E=157
if g!=j{d=D
e=E
goto b
}
if r!=0{d=D
e=E
goto b
}
if k!=0{d=D
e=E
goto b
}
goto h
z:d=155
e=163
goto b
n:d=142
e=179
goto b
c:ag=int32(*_i8(a,uint32(l)))
if 0<=ag{goto i
}
K=ag&127
if 4<uint32(K){goto A
}
if uint32(K)<=uint32(o-1){goto i
}
p=l-c+K+1
g=f
goto f
o:l=F
o=h-1
goto c
d:aK=int32(*_i8(a,uint32(n)))
if aK<0{goto B
}
af=2
C:p=n-c+af
g=f
goto f
B:af=3
goto C
i:goto t
A:d=155
e=216
goto b
u:ai=Fn17921(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if ai<0{goto D
}
aj=8388607
E:if aj&ai!=155{goto h
}
aN=Fn17933(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn17932(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto v
D:aj=2147483647
goto E
w:if k!= -1{v=f
j=s
k=k+1
goto e
}
d=123
e=246
goto b
g:al=f-s
if uint32(t)<=uint32(al){A=t
R=f
goto j
}
am=155
an=266
x=t-al
if x<0{d=am
e=an
goto b
}
if uint32(f^-1)<uint32(x){d=am
e=an
goto b
}
if x==0{A=t
R=f
goto j
}
u=16384
y=x
L=f
F:if uint32(y)<uint32(u){goto G
}
z=u
H:aT=Fn17403(m,i,z+L)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto I
}
ao=y-z
N=z
O=L
J:aV= *_i32(a,uint32(i)+4)
P=Fn17207(m,l0,aV+O,N)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if P<=0{goto K
}
Q=P+O
ap=N-P
if ap!=0{N=ap
O=Q
goto J
}
if ao!=0{u=u<<(uint(base.B2i32(uint32(u)<1073741823))%32)
y=ao
L=Q
goto F
}
aX= *_i32(a,uint32(b)+8)
A=aX
R=Q
j:S=A+s
if uint32(S)<uint32(A){goto L
}
if k!=0{v=R
j=S
goto e
}
T=S
goto x
G:z=y
goto H
I:d=524295
e=280
goto b
K:d=142
e=287
goto b
L:d=155
e=302
goto b
}
func Fn18067(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ag,j,B,e,C,D,E,ah,ai,aj,F,G,ak,al,am,H int32
var an,ao,I,J,ap,v,aq,ar,as,d,K,at,au,av,f,L int32
var aw,b,k,l,N,ax,w,ay,h,az,aA,O,aB,P,x,aC int32
var Q,R,aD,S,y,aE,T,U,aF,V,g,aG,z,p,aH,n int32
var aI,aJ,aK,aL,W,aM,aN,aO,q,r,s,aP,aQ,c,aR,aS int32
var aT,aU,aV,X,aW,t,aX,Y,aY,aZ,a0,a1,Z,aa,ab,a2 int32
var A,a3,a4,ac,a5,u,o,a6,a7,ad,a8,i int32
var a9,ba,ae,bb,bc,bd,be,af int64
ag=m.G0
j=ag-16
m.G0=j
B= -1
if l0==0{o=B
goto b
}
e= *_i32(a,uint32(l0))
if e==0{o=B
goto b
}
C= *_i32(a,uint32(e)+16)
if C&16777216==0{goto h
}
av= *_i32(a,uint32(e)+36)
if av==0{goto c
}
*_i32(a,uint32(j)+12)=l1
f=0
*_i32(a,uint32(j)+8)=f
L=j+8
aw=m.G0
b=aw-96
m.G0=b
*_i32(a,uint32(b)+92)=f
k=b+32
*_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=f
*_i32(a,uint32(k)+8)=f
*_i32(a,uint32(k)+4)=5
*_i32(a,uint32(k))=8780980
l=b+12
N=0
*_i32(a,uint32(l)+16)= -1
*_i32(a,uint32(l)+12)=N
*_i32(a,uint32(l)+8)=N
*_i32(a,uint32(l)+4)=5
*_i32(a,uint32(l))=8569919
ax= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=ax
a9= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=a9
ba= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=ba
w=b+12
*_i32(a,uint32(w)+16)=0
ae=0
*_i64(a,uint32(w)+8)=ae
*_i64(a,uint32(w))=ae
ay= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=ay
bb= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=bb
bc= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=bc
h= -1
az=Fn18046(m,l0,b+32)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{r=f
s=h
goto e
}
O=b+32
if O==0{goto i
}
aB= *_i32(a,uint32(O)+16)
P=base.B2i32(aB!= -1)
j:x=0
aC= *_i32(a,uint32(b)+48)
Q=base.B2i32(P==x)|base.B2i32(aC==x)
R=b+52
if R==x{goto k
}
aD= *_i32(a,uint32(R)+16)
S=base.B2i32(aD!= -1)
l:y=0
aE= *_i32(a,uint32(b)+68)
T=base.B2i32(S==y)|base.B2i32(aE==y)
if Q!=0{goto m
}
U=y
n:if U!=0{r=f
s=h
goto e
}
aF= *_i32(a,uint32(L)+4)
*_i32(a,uint32(b)+92)=aF
if T!=0{goto o
}
V=1
p:g=b+32+V*20
aG= *_i32(a,uint32(g))
z= *_i32(a,uint32(g)+16)
p=Fn18826(m,z,9133708,1112)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if p==0{r=f
s=h
goto e
}
*_i32(a,uint32(b)+8)=p
n=b+12
*_i32(a,uint32(n)+16)= -1
*_i32(a,uint32(n)+12)=z
*_i32(a,uint32(n)+8)=p
*_i32(a,uint32(n)+4)=5
*_i32(a,uint32(n))=aG
aI= *_i32(a,uint32(b)+28)
*_i32(a,uint32(g)+16)=aI
bd= *_i64(a,uint32(b)+20)
*_i64(a,uint32(g)+8)=bd
be= *_i64(a,uint32(b)+12)
*_i64(a,uint32(g))=be
aJ=Fn18046(m,l0,b+32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{q=h
goto f
}
if g==0{goto q
}
aL= *_i32(a,uint32(g)+16)
W=base.B2i32(aL!= -1)
r:if W==0{q=h
goto f
}
aM=Fn17122(m,b+92,b+8,z)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{q=h
goto f
}
aO= *_i32(a,uint32(b)+92)
*_i32(a,uint32(L)+4)=aO
q=1
f:r=p
s=q
e:Fn18829(m,r,9133708,1130)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
m.G0=b+96
u=s
s:if 0<u{i=u
goto d
}
o=u
b:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9133708,139,8430699)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ad=0
Fn17930(m,6,122,ad,ad)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
i=o
d:m.G0=j+16
return i|i>>31
c:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9133708,137,8430699)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ac=0
Fn17930(m,6,107,ac,ac)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
i= -2
goto d
g:if A!= -2{u=A
goto s
}
goto c
t:aQ=m.G0
c=aQ-48
m.G0=c
if l1!=0{goto u
}
ab=0
v:m.G0=c+48
A=ab
goto g
h:D=C&983047
switch D-65537{case 0,2:goto c
case 1:goto w
default:}
switch D-6{case 0:case 1:goto c
default:goto t
}
v=0
if l1==v{o=v
goto b
}
if l2==0{o=v
goto b
}
aq= *_i32(a,uint32(l2)+20)
ar= *_i32(a,uint32(l2)+16)
as=m.G0
d=as-32
m.G0=d
*_i32(a,uint32(d)+28)=l1
*_i32(a,uint32(d)+24)=aq
*_i32(a,uint32(d)+12)=l2
K=4
*_i32(a,uint32(d)+8)=K
*_i32(a,uint32(d)+4)=ar
*_i32(a,uint32(d)+20)=d+K
*_i32(a,uint32(d)+16)=0
at=Fn17039(m,24173736,d+20,d+28)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
m.G0=d+32
A=base.B2i32(at!=0)
goto g
w:E= *_i32(a,uint32(e)+36)
if E!=0{goto x
}
F=0
G= *_i32(a,uint32(e)+28)
if G!=0{goto y
}
ak= *_i32(a,uint32(e))
al=Fn19057(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
H=al
z:an=Fn18058(m,F,F,H,8694376)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
I=an
A:J=1
if I==0{i=J
goto d
}
Fn17036(m,l1,5,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
i=J
goto d
x:ah= *_i32(a,uint32(e)+24)
ai=Fn18058(m,E,ah,0,8694376)
a=m.M
aj=m.ExcPending
if aj==0{I=ai
goto A
}
a:return 0
y:H=G
goto z
i:P=0
goto j
k:S=0
goto l
m:U=T
goto n
o:V=0-Q
goto p
q:W=0
goto r
B:Fn18774(m,9513208,9133708,75)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u: *_i32(a,uint32(c)+44)=l0+12
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=16
*_i32(a,uint32(c)+8)=c+44
*_i32(a,uint32(c)+4)=7
*_i32(a,uint32(c))=8438336
*_i32(a,uint32(c)+36)=0
af=0
*_i64(a,uint32(c)+28)=af
*_i64(a,uint32(c)+20)=af
aR= *_i32(a,uint32(l0))
aS= *_i32(a,uint32(l0)+144)
aT=Fn18393(m,aR,aS,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(c)+44)
X=Fn18070(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if 17<=uint32(X){goto B
}
t=Fn17054(m,4)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if t!=0{goto C
}
aa=0
D:ab=aa
goto v
C:if aT!=0{goto E
}
Y=0
F:aY=Fn17049(m,t,Y,X)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto G
}
Fn17036(m,l1,4,t)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Z=1
H:aa=Z
goto D
E:Y=aV
goto F
G:Fn17052(m,t)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Z=0
goto H
}
func Fn18120(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,Q,R,S,i,T,U,V,W,t,u,X,o,v,c,p int32
var Y,Z,aa,ab,q,j,ac,ad,ae,k,af,ag,w,ah,ai,aj int32
var ak,al,am,l,f,an,d,x,ao,ap,y,aq,ar,as,at,z int32
var au,A,av,aw,B,ax,r,ay,b,az,aA,C,aB,aC,g,aD int32
var aE,D,aF,aG,n,aH,aI,aJ,aK,aL,aM,E,aN,aO,aP,aQ int32
var aR,aS,F,aT,aU,aV,G,aW,s,aX,aY,aZ,a0,a1,a2,a3 int32
var H,a4,a5,a6,I,h,a7,a8,a9,J,ba,K,bb,bc,L,N int32
var bd,be,bf,bg,O,bh,bi,e,bj int32
P=m.G0
Q=m.G4
if P-Q<65536{goto g
}
R=m.G0
m.G0=R-32
S= *_i32(a,uint32(l1)+28)
if S==0{goto h
}
i:bj=m.G0
m.G0=bj+32
return
g:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(l1)+28)=1
i=Fn18107(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l1)+16)
V=int32(*_u8(a,uint32(l1)+24))
if base.B2i32(i!=U)==V&1{goto b
}
if i==0{goto j
}
W= *_i32(a,uint32(i)+108)
t=W
k:u= *_i32(a,uint32(l1))
if u==0{goto l
}
X= *_i32(a,uint32(u))
o=X
m:if o<=0{goto b
}
v=o-1
c=0
p=0
n:Y=int32(*_u8(a,uint32(l1)+24))
if Y&1!=0{goto o
}
q= *_i32(a,uint32(l1))
j=0
if q==j{k=j
goto e
}
if c<0{k=j
goto e
}
ac= *_i32(a,uint32(q))
if ac<=c{k=j
goto e
}
ad= *_i32(a,uint32(q)+4)
ae= *_i32(a,uint32(ad+c<<2))
k=ae
e:af=Fn17885(m,l0,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto d
}
p:w= *_i32(a,uint32(l0)+48)
if w!=0{goto q
}
r:al= *_i32(a,uint32(l1)+16)
if i!=al{goto s
}
t:l= *_i32(a,uint32(l1)+20)
f=0
an=m.G0
d=an-32
m.G0=d
if l0!=0{goto u
}
x=f
v:if x==0{goto w
}
ar= *_i32(a,uint32(l)+52)
if ar!=0{goto x
}
A=Fn18107(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if A==0{goto y
}
aw= *_i32(a,uint32(A)+108)
B=aw
z:ax= *_i32(a,uint32(l0)+24)
r=m.T0[ax].(func(*base.Module,int32)int32)(m,B)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if r==0{e=f
goto c
}
b=Fn18827(m,16,9133638,240)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if b!=0{goto A
}
B:a2= *_i32(a,uint32(l0)+28)
m.T0[a2].(func(*base.Module,int32))(m,r)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e=f
c:m.G0=d+32
if e!=0{goto b
}
if c==v{goto b
}
C:c=c+1
p=p+4
goto n
b: *_i32(a,uint32(l1)+28)=0
goto i
a:return
j:t=0
goto k
l:o= -1
goto m
d:if c==v{goto b
}
goto C
o:Z= *_i32(a,uint32(l1)+4)
aa= *_i32(a,uint32(Z+p))
ab= *_i32(a,uint32(l0)+4)
if aa==ab{goto p
}
goto d
q:ah= *_i32(a,uint32(l1)+20)
ai= *_i32(a,uint32(ah))
aj=m.T0[w].(func(*base.Module,int32,int32)int32)(m,t,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto d
}
goto r
s:am= *_i32(a,uint32(l0)+56)
if am==0{goto d
}
goto t
u:x=l
goto v
w:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9133638,331,8671912)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
y=0
Fn17930(m,59,786690,y,y)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=f
goto c
x:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9133638,336,8671912)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
z=0
Fn17930(m,59,786689,z,z)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e=f
goto c
y:B=0
goto z
D:H=Fn19249(m,n,g,8908895)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if H!=0{goto E
}
F: *_i32(a,uint32(b)+4)=r
*_i32(a,uint32(b))=l0
I= *_i32(a,uint32(l)+12)
if I!=0{K=I
goto f
}
h=Fn19435(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if h!=0{goto G
}
H: *_i32(a,uint32(l)+12)=h
if h!=0{K=h
goto f
}
Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9133638,303,8455902)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
J=0
Fn17930(m,59,524303,J,J)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
I:L=0
N= *_i32(a,uint32(b))
if N!=0{goto J
}
O=L
K: *_i32(a,uint32(b)+4)=0
Fn18106(m,O)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b))=0
Fn18829(m,b,9133638,292)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e=L
goto c
A:aA= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aA+1
C=Fn18107(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if C==0{goto L
}
aC= *_i32(a,uint32(C)+40)
g=aC
M:if l0==0{goto N
}
aG= *_i32(a,uint32(l0)+16)
n=aG
O:if n==0{goto P
}
aL=Fn19249(m,n,g,8452211)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
E=Fn19250(m,g,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+8)=E
if E!=0{goto D
}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9133638,262,8436353)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+8)
if l0==0{goto Q
}
aU= *_i32(a,uint32(l0)+12)
aV= *_i32(a,uint32(aU)+4)
G=aV
R: *_i32(a,uint32(d)+20)=G
*_i32(a,uint32(d)+16)=aQ
Fn17930(m,60,524558,9522743,d+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
S:s= *_i32(a,uint32(b))
if s!=0{goto T
}
U: *_i32(a,uint32(b)+4)=0
Fn18106(m,s)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b))=0
Fn18829(m,b,9133638,292)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto B
L:g=0
goto M
N:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9128963,490,8593642)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
D=0
Fn17930(m,59,786690,D,D)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
n=0
goto O
P:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9133638,252,8436353)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(d))=aJ
Fn17930(m,60,524558,8613804,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto S
Q:Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9128963,479,8593740)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
F=0
Fn17930(m,59,786690,F,F)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
G=0
goto R
T:aX= *_i32(a,uint32(b)+4)
aY= *_i32(a,uint32(s)+28)
m.T0[aY].(func(*base.Module,int32))(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto U
E:a5=Fn19250(m,g,H)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b)+12)=a5
goto F
f:bb=Fn19448(m,K,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if 0<bb{e=1
goto c
}
goto I
G: *_i32(a,uint32(h)+24)=11353
goto H
J:bd= *_i32(a,uint32(b)+4)
be= *_i32(a,uint32(N)+28)
m.T0[be].(func(*base.Module,int32))(m,bd)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(b))
O=bg
goto K
}
func Fn19403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aS,cy,cz,cA,i,cB,b,cC,cD,e,cE,k,cF,s,S,T int32
var U,cG,aT,cH,V,x,aU,aV,aW,W,aX,aY,X,Y,aZ,a0 int32
var Z,aa,a1,ab,ac,a2,ad,ae,a3,a4,a5,a6,a7,a8,a9,ba int32
var cI,af,bb,bc,ag,bd,ah,ai,be,aj,ak,bf,al,am,bg,bh int32
var an,d,c,cJ,y,cK,cL,bi,cM,cN,cO,ao,ap,aq,cP,bj int32
var bk,cQ,bl,cR,cS,cT,cU,bm,cV,cW,cX,bn,cY,cZ,bo,ar int32
var bp,c0,bq,as,c1,c2,p,at,c3,j,br,bs,z,A,c4,c5 int32
var q,r,l,au,bt,av,bu,t,u,bv,bw,aw,bx,by,ax,bz int32
var bA,bB,bC,bD,B,c6,bE,ay,bF,az,bG,aA,bH,bI,bJ,bK int32
var bL,C,bM,c7,D,bN,bO,aB,aC,E,bP,bQ,c8,F,bR,bS int32
var c9,G,bT,bU,bV,bW,v,bX,da,H,bY,aD,aE,I,bZ,b0 int32
var db,J,b1,b2,dc,K,b3,b4,b5,o,b6,dd,de,b7,df,b8 int32
var dg,dh,di,dj,dk,aF,aG,dl,dm,dn,b9,do,dp,dq,dr,aH int32
var ca,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,n,dC,dD,dE,cb int32
var dF,L,dG,dH,cc,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS int32
var dT,dU,dV,dW,dX,cd,ce,aI,N,dY,w,cf,cg,ch,dZ,d0 int32
var aJ,aK,ci,cj,ck,cl,cm,O,P,cn,co,d1,cp,f,g,h int32
var cq,d2,cr,aL,d3,Q,cs,R,aM,aN,ct,cu,d4,d5,aO,aP int32
var aQ,cv,d6,d7,aR,d8,d9,cw,cx,ea,eb,ec int32
var ed,ee int64
aS=0
cy=m.G0
cz=m.G4
if cy-cz<65536{goto p
}
cA=m.G0
m.G0=cA-32
i= -1
cB= *_i32(a,uint32(l3)+4)
b=Fn17281(m,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if b==0{f=aS
g=aS
h=i
goto b
}
Fn17286(m,b)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
e=Fn17288(m,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
k=Fn17288(m,b)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
s= *_i32(a,uint32(l3)+16)
S=0
T= *_i32(a,uint32(s)+4)
U=T-1
cG=int32(*_u8(a,uint32(s)+16))
if cG&4!=0{goto q
}
if T==0{goto r
}
cI= *_i32(a,uint32(s))
af= *_i32(a,uint32(cI+U<<2))
bb=0
bc=16
ag=int32(uint32(af)>>(uint(bc)%32))
if ag!=0{goto s
}
bd=bb
t:if ag!=0{goto u
}
ah=af
v:ai=int32(uint32(ah)>>8)
if ai!=0{goto w
}
be=0
x:if ai!=0{goto y
}
aj=ah
z:ak=int32(uint32(aj)>>4)
if ak!=0{goto A
}
bf=0
B:if ak!=0{goto C
}
al=aj
D:am=int32(uint32(al)>>2)
if am!=0{goto E
}
bg=0
F:if am!=0{goto G
}
bh=al
H:an=U<<5|base.B2i32(af!=bb)|bd|be|bf|bg+base.B2i32(1<uint32(bh))
h:d=base.I32_div_s(an+7,int32(8))
c=Fn18826(m,d,9127193,344)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if k==0{f=d
g=c
h=i
goto b
}
if c==0{f=d
g=c
h=i
goto b
}
switch l4-1{case 0:goto I
default:case 2:goto J
case 4:goto K
}
Fn17928(m)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
Fn17929(m,9127193,359,8473003)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
bm=0
Fn17930(m,4,118,bm,bm)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
f=d
g=c
h=i
b:if b!=0{goto L
}
i:Fn17285(m,b)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn18831(m,g,f,9127193,438)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=m.G0
m.G0=ec+32
return h
p:base.Wasm_trap_unreachable()
for{}
a:return 0
q:aT= *_i32(a,uint32(s)+8)
if 0<aT{goto M
}
a9=S
N:if T!=0{goto O
}
ba=0
P:an=ba
goto h
M:cH= *_i32(a,uint32(s))
V=cH
x=U
aU=S
aV=aT
aW=S
Q:if x!=0{goto R
}
W= -1
S:aX=0
aY=16
X= *_i32(a,uint32(V))
Y=int32(uint32(X)>>(uint(aY)%32))
if Y!=0{goto T
}
aZ=aX
U:a0=0
if Y!=0{goto V
}
Z=X
W:aa=int32(uint32(Z)>>8)
if aa!=0{goto X
}
a1=a0
Y:if aa!=0{goto Z
}
ab=Z
aa:ac=int32(uint32(ab)>>4)
if ac!=0{goto ab
}
a2=0
ac:if ac!=0{goto ad
}
ad=ab
ae:ae=int32(uint32(ad)>>2)
if ae!=0{goto af
}
a3=0
ag:if ae!=0{goto ah
}
a4=ad
ai:if x!=0{goto aj
}
a5=aZ|base.B2i32(X!=a0)|a1|a2|a3+base.B2i32(1<uint32(a4))
ak:a6=(W^-1)&32+aU+a5
a7=1
a8=aV-a7
if a8!=0{V=V+4
x=x-a7
aU=a6
aV=a8
aW=W
goto Q
}
a9=a6
goto N
R:W=aW
goto S
T:aZ=aY
goto U
V:Z=Y
goto W
X:a1=8
goto Y
Z:ab=aa
goto aa
ab:a2=4
goto ac
ad:ad=ac
goto ae
af:a3=2
goto ag
ah:a4=ae
goto ai
aj:a5=aX
goto ak
O:ba=a9
goto P
r:an=0
goto h
s:bd=bc
goto t
u:ah=ag
goto v
w:be=8
goto x
y:aj=ai
goto z
A:bf=4
goto B
C:al=ak
goto D
E:bg=2
goto F
G:bh=am
goto H
f:if as<=0{f=d
g=c
h=i
goto b
}
c1=Fn17317(m,c,d,e)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1==0{f=d
g=c
h=i
goto b
}
p= *_i32(a,uint32(l3)+16)
at=0
c3=m.G0
j=c3-16
if p!=0{goto al
}
br=at
am:if br==0{goto an
}
z= *_i32(a,uint32(p))
A= *_i32(a,uint32(e))
c4=int32(*_u8(a,uint32(e)+16))
if c4&4==0{goto ao
}
ap:q= *_i32(a,uint32(e)+4)
r= *_i32(a,uint32(p)+4)
if q<r{goto aq
}
l=r
ar:if l<=0{C=at
goto as
}
au=A
bt=at
av=z
bu=l
at:t= *_i32(a,uint32(au))
u= *_i32(a,uint32(av))
bv=t^u
bw=31
aw=(t-u^u|bv^t)>>(uint(bw)%32)
*_i32(a,uint32(j)+12)=aw
bx= -1
by=aw^bx
*_i32(a,uint32(j)+12)=by
ax=(u^(t^(u-t)|bv))>>(uint(bw)%32)
*_i32(a,uint32(j)+12)=ax
bz=ax^bx
*_i32(a,uint32(j)+12)=bz
bA=1
bB=bz&(aw|bt&by)|ax&bA
bC=4
bD=bu-bA
if bD!=0{au=au+bC
bt=bB
av=av+bC
bu=bD
goto at
}
C=bB
as:if q<=r{v=C
goto j
}
bM=q-l
if bM&1!=0{goto au
}
aB=C
aC=l
av:if bM==1{v=aB
goto j
}
E=A+aC<<2
bP=q-aC
bQ=aB
aw:c8= *_i32(a,uint32(E))
if c8!=0{goto ax
}
F= -1
ay: *_i32(a,uint32(j)+12)=F
bR= -1
bS=F^bR
*_i32(a,uint32(j)+12)=bS
c9= *_i32(a,uint32(E+4))
if c9!=0{goto az
}
G=bR
aA: *_i32(a,uint32(j)+12)=G
bT=G^ -1
*_i32(a,uint32(j)+12)=bT
bU=1
bV=bT&bU|G&(bS&bU|bQ&F)
bW=bP-2
if bW!=0{E=E+8
bP=bW
bQ=bV
goto aw
}
v=bV
j:if r<=q{o=v
goto c
}
bX=r-l
if bX&1!=0{goto aB
}
aD=v
aE=l
aC:if bX==1{o=aD
goto c
}
I=z+aE<<2
bZ=r-aE
b0=aD
aD:db= *_i32(a,uint32(I))
if db!=0{goto aE
}
J= -1
aF: *_i32(a,uint32(j)+12)=J
b1= -1
b2=J^b1
*_i32(a,uint32(j)+12)=b2
dc= *_i32(a,uint32(I+4))
if dc!=0{goto aG
}
K=b1
aH: *_i32(a,uint32(j)+12)=K
b3=K^ -1
*_i32(a,uint32(j)+12)=b3
b4=b3|K&(b2|b0&J)
b5=bZ-2
if b5!=0{I=I+8
bZ=b5
b0=b4
goto aD
}
o=b4
c:b6=o
aI:if 0<=b6{goto aJ
}
b8= *_i32(a,uint32(l3)+88)
if b8&2!=0{goto aK
}
aF=b8
aL:if aF&128!=0{goto aM
}
aG=Fn19404(m,l3,b)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if aG==0{goto aN
}
dp=Fn19359(m,e,aG,b)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if dp==0{f=d
g=c
h=i
goto b
}
dr= *_i32(a,uint32(l3)+88)
aH=aG
ca=dr
aO:if ca&32!=0{goto k
}
ds= *_i32(a,uint32(l3)+8)
if ds==1{goto k
}
dt= *_i32(a,uint32(l3)+28)
if dt==0{goto d
}
du= *_i32(a,uint32(l3)+32)
if du==0{goto d
}
dv= *_i32(a,uint32(l3)+36)
if dv==0{goto d
}
dw= *_i32(a,uint32(l3)+40)
if dw==0{goto d
}
dx= *_i32(a,uint32(l3)+44)
if dx==0{goto d
}
k:dy= *_i32(a,uint32(l3)+12)
dz= *_i32(a,uint32(dy)+20)
dA=m.T0[dz].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,e,l3,b)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA!=0{goto l
}
f=d
g=c
h=i
goto b
I:if d-11<l0{goto aP
}
cZ=256
*_u16(a,uint32(c))=uint16(cZ)
bo=c+2
ar=d-l0-3
if ar!=0{goto aQ
}
aR:bp=ar+bo
c0=0
*_u8(a,uint32(bp))=uint8(c0)
if l0!=0{goto aS
}
aT:bq=1
aU:as=bq
goto f
J:cR=Fn19399(m,c,d,l1,l0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
as=cR
goto f
K:y=d-l0
if y<=1{goto aV
}
if y==2{goto aW
}
cO=107
*_u8(a,uint32(c))=uint8(cO)
ao=c+1
if 4<=uint32(y){goto aX
}
aq=ao
aY:cP=186
*_u8(a,uint32(aq))=uint8(cP)
bj=aq
aZ:bk=bj+1
if l0!=0{goto a0
}
a1:cQ=204
*_u8(a,uint32(l0+bk))=uint8(cQ)
bl=1
a2:as=bl
goto f
aV:Fn17928(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn17929(m,9135686,56,9422574)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
bi=0
Fn17930(m,4,110,bi,bi)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
bl= -1
goto a2
aW:cN=106
*_u8(a,uint32(c))=uint8(cN)
bj=c
goto aZ
aX:ap=y-3
if ap!=0{goto a3
}
a4:aq=ao+ap
goto aY
a3:base.MemoryFill(m,ao,int32(187),ap)
goto a4
a0:base.MemoryCopy(m,bk,l1,l0)
goto a1
aP:Fn17928(m)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn17929(m,9135599,38,9419278)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
bn=0
Fn17930(m,4,110,bn,bn)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
bq=0
goto aU
aQ:base.MemoryFill(m,bo,int32(255),ar)
goto aR
aS:base.MemoryCopy(m,bp+1,l1,l0)
goto aT
al:br=e
goto am
an:bs=0
b6=base.B2i32(p==bs)-base.B2i32(e==bs)
goto aI
a5:B= *_i32(a,uint32(e)+4)
c6= *_i32(a,uint32(p)+4)
bE=B-c6
if bE!=0{o=bE
goto c
}
ay=0
if B<=ay{o=ay
goto c
}
bF=B<<2-4
az=bF+z
bG=B+1
aA=A+bF
a6:bH= *_i32(a,uint32(aA))
bI= *_i32(a,uint32(az))
if bH==bI{goto a7
}
if uint32(bI)<uint32(bH){goto a8
}
bL= -1
a9:o=bL
goto c
ao:c5=int32(*_u8(a,uint32(p)+16))
if c5&4==0{goto a5
}
goto ap
aq:l=q
goto ar
a7:bJ=4
bK=bG-1
if 2<=bK{az=az-bJ
bG=bK
aA=aA-bJ
goto a6
}
o=ay
goto c
a8:bL=1
goto a9
au:c7= *_i32(a,uint32(A+l<<2))
if c7!=0{goto ba
}
D= -1
bb: *_i32(a,uint32(j)+12)=D
bN=D^ -1
*_i32(a,uint32(j)+12)=bN
bO=1
aB=bN&bO|D&C
aC=l+bO
goto av
ba:D=0
goto bb
ax:F=0
goto ay
az:G=0
goto aA
aB:da= *_i32(a,uint32(z+l<<2))
if da!=0{goto bc
}
H= -1
bd: *_i32(a,uint32(j)+12)=H
bY=H^ -1
*_i32(a,uint32(j)+12)=bY
aD=bY|H&v
aE=l+1
goto aC
bc:H=0
goto bd
aE:J=0
goto aF
aG:K=0
goto aH
aJ:Fn17928(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn17929(m,9127193,370,8473003)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
b7=0
Fn17930(m,4,132,b7,b7)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
f=d
g=c
h=i
goto b
aK:dg= *_i32(a,uint32(l3)+108)
dh= *_i32(a,uint32(l3)+16)
di=Fn17376(m,l3+92,dg,dh,b)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di==0{f=d
g=c
h=i
goto b
}
dk= *_i32(a,uint32(l3)+88)
aF=dk
goto aL
l:if aH!=0{goto be
}
bf:if l4==5{goto bg
}
co=k
bh:if d<0{goto bi
}
d1=Fn17320(m,co,l2,d,0,1)
a=m.M
cp=d1
bj:f=d
g=c
h=cp
goto b
d:n=Fn17308(m)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if n==0{goto bk
}
L= *_i32(a,uint32(l3)+24)
if L==0{goto bl
}
ed= *_i64(a,uint32(L))
*_i64(a,uint32(n))=ed
ee= *_i64(a,uint32(L)+8)
*_i64(a,uint32(n)+8)=ee
dK= *_i32(a,uint32(L)+16)
dL= *_i32(a,uint32(n)+16)
*_i32(a,uint32(n)+16)=dK&-4|(dL&1|4)|2
dM= *_i32(a,uint32(l3)+16)
dN= *_i32(a,uint32(l3)+92)
dO= *_i32(a,uint32(l3)+12)
dP= *_i32(a,uint32(dO)+24)
dQ=m.T0[dP].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,k,e,n,dM,b,dN)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Fn17307(m,n)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dQ==0{f=d
g=c
h=i
goto b
}
goto l
aM:aH=0
ca=aF
goto aO
aN:Fn17928(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn17929(m,9127193,382,8473003)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
b9=0
Fn17930(m,4,786691,b9,b9)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
f=d
g=c
h=i
goto b
bk:Fn17928(m)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Fn17929(m,9127193,396,8473003)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
cb=0
Fn17930(m,4,524291,cb,cb)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
f=d
g=c
h=i
goto b
bl:Fn17928(m)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn17929(m,9127193,400,8473003)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
cc=0
Fn17930(m,4,179,cc,cc)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn17307(m,n)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
f=d
g=c
h=i
goto b
be:dT=Fn19405(m,aH,k,b)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if dT==0{f=d
g=c
h=i
goto b
}
goto bf
bg:dV= *_i32(a,uint32(l3)+16)
dW=Fn17351(m,e,dV,k)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW==0{f=d
g=c
h=i
goto b
}
if e!=0{goto bm
}
cd=0
bn:if cd==0{goto bo
}
aI= *_i32(a,uint32(k)+12)
if aI!=0{goto bp
}
N=1
bq:dY= *_i32(a,uint32(e)+12)
if aI!=dY{O=N
goto e
}
w= *_i32(a,uint32(k)+4)
cf= *_i32(a,uint32(e)+4)
if cf<w{O=N
goto e
}
if aI!=0{goto br
}
cg= -1
bs:if w<cf{goto m
}
if w<=0{goto bt
}
ch=w<<2-4
dZ= *_i32(a,uint32(k))
d0= *_i32(a,uint32(e))
aJ=ch+dZ
aK=d0+ch
ci=w+1
bu:cj= *_i32(a,uint32(aJ))
ck= *_i32(a,uint32(aK))
if uint32(ck)<uint32(cj){O=N
goto e
}
if uint32(cj)<uint32(ck){goto m
}
cl=4
cm=ci-1
if 2<=cm{aJ=aJ-cl
aK=aK-cl
ci=cm
goto bu
}
P=0
g:if 0<P{goto bv
}
cn=k
bw:co=cn
goto bh
bm:cd=k
goto bn
bo:if k!=0{goto bx
}
ce=base.B2i32(e!=0)
by:P=ce
goto g
bx:ce= -1
goto by
bp:N= -1
goto bq
e:P=O
goto g
br:cg=1
goto bs
m:O=cg
goto e
bt:P=0
goto g
bv:cn=e
goto bw
bi:cp= -1
goto bj
L:cq= *_i32(a,uint32(b)+36)
if cq!=0{goto bz
}
d2= *_i32(a,uint32(b)+24)
cr=d2-1
*_i32(a,uint32(b)+24)=cr
aL= *_i32(a,uint32(b)+32)
d3= *_i32(a,uint32(b)+20)
Q= *_i32(a,uint32(d3+cr<<2))
if uint32(aL)<=uint32(Q){goto n
}
cs= *_i32(a,uint32(b)+12)
R=aL-Q
*_i32(a,uint32(b)+12)=cs-R
aM=1
aN=(cs-aM)&15
if R&aM==0{aO=R
aP=aN
goto o
}
ct=1
cu=R-ct
if aN!=0{aO=cu
aP=aN-ct
goto o
}
d4= *_i32(a,uint32(b)+4)
d5= *_i32(a,uint32(d4)+320)
*_i32(a,uint32(b)+4)=d5
aO=cu
aP=15
o:if aL==Q+aM{goto n
}
aQ=aP
cv=aO
bA:if aQ==0{goto bB
}
aR=aQ-1
bC:if aR!=0{goto bD
}
d8= *_i32(a,uint32(b)+4)
d9= *_i32(a,uint32(d8)+320)
*_i32(a,uint32(b)+4)=d9
cw=15
bE:cx=cv-2
if cx!=0{aQ=cw
cv=cx
goto bA
}
n: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=Q
goto i
bz: *_i32(a,uint32(b)+36)=cq-1
goto i
bB:d6= *_i32(a,uint32(b)+4)
d7= *_i32(a,uint32(d6)+320)
*_i32(a,uint32(b)+4)=d7
aR=15
goto bC
bD:cw=aR-1
goto bE
}
func Fn23624(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,an,e,d,C,ao,p,D,E,ap,b,h,q,F,G,r int32
var H,I,J,s,K,aq,ar,L,N,O,P,Q,R,S,i,as int32
var at,t,u,v,T,au,av,U,V,w,W,j,aw,ax,X,ay int32
var az,aA,Y,aB,aC,aD,x,aE,Z,aa,aF,ab,ac,k,y,aG int32
var aH,aI,ad,aJ,z,aK,ae,af,aL,ag,aM,aN,aO,aP,aQ,ah int32
var aR,c,ai,aS,aT,aU,aV,aW,aX,aY,aZ,aj,f,a0,A,a1 int32
var a2,ak,a3,g,a4,l,a5,al,a6,a7,a8,n,B,a9,ba,bb int32
var bc,am,bd int32
_,_=aw,a1
o=0
an=m.G0
e=an-16
m.G0=e
d= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l1)+20)
if C==o{goto h
}
ao= *_i32(a,uint32(d)+16)
p=ao+12
D= -1
i:E=D+1
ap= *_i32(a,uint32(p))
if ap!=C{p=p+16
D=E
goto i
}
b=E
j:h= *_i32(a,uint32(l1)+24)
q= *_i32(a,uint32(l1)+4)
F=int32(*_u8(a,uint32(q)))
if F==0{goto k
}
G=F
r=q+1
H=o
l:I=(H+G&223)* -1640531535
J=int32(*_u8(a,uint32(r)))
if J!=0{G=J
r=r+1
H=I
goto l
}
s=I
m:K= *_i32(a,uint32(h)+20)
if K!=0{goto n
}
N=h+12
O=h+16
o:P=28167332
Q= *_i32(a,uint32(N))
if Q==0{w=P
goto d
}
R=O
S=Q
p:i= *_i32(a,uint32(R))
as= *_i32(a,uint32(i)+16)
if s!=as{goto f
}
at= *_i32(a,uint32(i)+12)
t=at
u=q
q:v=int32(*_u8(a,uint32(t)))
T=int32(*_u8(a,uint32(u)))
if v==T{goto r
}
au=int32(*_u8(a,uint32(v)+uint32(_consts[135])))
av=int32(*_u8(a,uint32(T)+uint32(_consts[135])))
if au!=av{goto f
}
s:U=1
t=t+U
u=u+U
goto q
h:b= -32768
goto j
k:s=o
goto m
n:aq= *_i32(a,uint32(h)+8)
ar=base.I32_rem_u_s(s,aq)
L=K+ar<<3
N=L
O=L+4
goto o
d:W= *_i32(a,uint32(w)+8)
if W==0{goto b
}
j= *_i32(a,uint32(d)+364)
if j==0{goto b
}
aw=base.B2i32(b==1)
ax= *_i32(a,uint32(d)+16)
X= *_i32(a,uint32(ax+b<<4))
ay=int32(*_u8(a,uint32(d)+181))
if ay!=0{goto t
}
az=int32(*_u8(a,uint32(l0)+220))
if az!=0{goto u
}
aA= *_i32(a,uint32(d)+368)
if b==1{goto v
}
Y=16
w:aB= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(W))
aD= *_i32(a,uint32(l0)+260)
x=m.T0[j].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aA,Y,aB,aC,X,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if x==1{goto x
}
if x&-3==0{goto y
}
Z=1
aa=8720278
z:Fn22913(m,l0,aa,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+12)=Z
c:m.G0=e+16
return
A:w=P
goto d
f:V=S-1
if V!=0{R=i
S=V
goto p
}
goto A
r:if v!=0{goto s
}
w=i
goto d
b:ag= *_i32(a,uint32(l0)+8)
if ag==0{goto B
}
c=ag
C:ai=b<<4
aS= *_i32(a,uint32(d)+16)
aT= *_i32(a,uint32(ai+aS))
aU= *_i32(a,uint32(l1))
*_i32(a,uint32(e)+4)=aU
*_i32(a,uint32(e))=aT
Fn23496(m,l0,9571866,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l0))
aX= *_i32(a,uint32(aW)+16)
aY= *_i32(a,uint32(aX+ai)+12)
aZ= *_i32(a,uint32(aY))
aj=aZ+1
f= *_i32(a,uint32(l0)+8)
a0= *_i32(a,uint32(f)+112)
A= *_i32(a,uint32(f)+108)
if a0<=A{goto D
}
ak=1
*_i32(a,uint32(f)+108)=A+ak
a3= *_i32(a,uint32(f)+104)
g=a3+A*20
*_i32(a,uint32(g)+16)=0
*_i32(a,uint32(g)+12)=aj
*_i32(a,uint32(g)+8)=ak
*_i32(a,uint32(g)+4)=b
*_i32(a,uint32(g))=102
E:a4= *_i32(a,uint32(l1))
l= *_i32(a,uint32(c)+108)
a5= *_i32(a,uint32(c)+112)
if a5<=l{goto F
}
*_i32(a,uint32(c)+108)=l+1
a8= *_i32(a,uint32(c)+104)
n=a8+l*20
*_i32(a,uint32(n)+16)=0
*_i64(a,uint32(n)+8)=0
*_i32(a,uint32(n)+4)=b
*_i32(a,uint32(n))=156
B=l
G:a9= *_i32(a,uint32(c))
ba=int32(*_u8(a,uint32(a9)+87))
if ba!=0{goto c
}
bb= *_i32(a,uint32(c)+104)
if B<0{goto H
}
am=B
I:Fn23046(m,c,bb+am*20,a4,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto c
e:aG=int32(*_u8(a,uint32(k)+181))
if aG!=0{goto b
}
aH=int32(*_u8(a,uint32(l0)+220))
if aH!=0{goto b
}
aI= *_i32(a,uint32(k)+368)
if b==1{goto J
}
ad=8656933
K:aJ= *_i32(a,uint32(l0)+260)
z=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aI,9,ad,0,X,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if z==1{goto L
}
if z&-3==0{goto M
}
ae=1
af=8720278
N:Fn22913(m,l0,af,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l0)+12)=ae
goto c
t:k=d
y=j
goto e
u:k=d
y=j
goto e
y:if x!=0{goto c
}
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+364)
if ac==0{goto b
}
k=ab
y=ac
goto e
v:Y=14
goto w
a:return
x:Z=23
aa=9021922
goto z
M:if z!=0{goto c
}
goto b
J:ad=8656914
goto K
L:ae=23
af=9021922
goto N
B:aM= *_i32(a,uint32(l0)+120)
if aM!=0{goto g
}
aN= *_i32(a,uint32(l0))
aO=int32(*_u8(a,uint32(aN)+80))
if aO&8!=0{goto g
}
aP=int32(*_u16(a,uint32(l0)+27))
aQ=aP|128
*_u16(a,uint32(l0)+27)=uint16(aQ)
g:ah=Fn23043(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ah==0{goto c
}
c=ah
goto C
D:a1=Fn23055(m,f,102,b,1,aj)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto E
F:al=0
a6=Fn23055(m,c,156,b,al,al)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
B=a6
goto G
H:bc= *_i32(a,uint32(c)+108)
am=bc-1
goto I
}
func Fn23813(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,ax,ay,az,g,H,I,aA,aB,aC,aD,aE,b,k,u,aF int32
var aG,J,aH,aI,aJ,l,K,h,L,N,aK,aL,aM,aN,aO,c int32
var f,v,aP,aQ,O,aR,aS,aT,i,d,P,Q,aU,aV,aW,aX int32
var e,aY,R,aZ,n,o,w,p,x,a0,S,T,U,V,W,X int32
var A,Y,q,Z,B,aa,ab,ac,ad,C,y,z,D,ae,af,ag int32
var ah,ai,aj,E,ak,r,al,F,am,an,ao,ap,aq,ar,G,a1 int32
var as,at,au,a2,av,aw,j,s,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be int32
_,_,_=aW,a8,ba
t=0
ax=m.G0
ay=m.G4
if ax-ay<65536{goto n
}
az=m.G0
m.G0=az-32
g= *_i32(a,uint32(l2))
H=int32(*_u16(a,uint32(g)+16))
I=514
if H&I!=I{goto f
}
aA=int32(*_u8(a,uint32(g)+18))
if aA!=1{goto f
}
aB= *_i32(a,uint32(g)+8)
b=g
k=aB
g:u=int32(*_u16(a,uint32(b)+16))
if u&2==0{goto h
}
aF=int32(*_u8(a,uint32(b)+18))
if aF!=1{goto h
}
aG= *_i32(a,uint32(b)+12)
l=aG
c:K=0
if l1!=2{i=K
d=9844351
goto b
}
h= *_i32(a,uint32(l2)+4)
L=int32(*_u16(a,uint32(h)+16))
N=514
if L&N!=N{goto i
}
aK=int32(*_u8(a,uint32(h)+18))
if aK!=1{goto i
}
aL= *_i32(a,uint32(h)+8)
c=h
f=aL
j:v=int32(*_u16(a,uint32(c)+16))
if v&2==0{goto k
}
aP=int32(*_u8(a,uint32(c)+18))
if aP!=1{goto k
}
aQ= *_i32(a,uint32(c)+12)
i=aQ
d=f
b:if k==0{goto e
}
if d==0{goto e
}
P=base.I32_div_s(l,int32(2))
Q= *_i32(a,uint32(l0))
aU= *_i32(a,uint32(Q)+20)
aV= *_i32(a,uint32(aU)+120)
if aV<=P{goto o
}
e=Fn22859(m,base.I64_extend_i32_s(P+1))
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if e!=0{goto p
}
Fn22993(m,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
j=0
s=t
d:Fn22991(m,l0,j,s-j,0,15565)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
q:be=m.G0
m.G0=be+32
return
n:base.Wasm_trap_unreachable()
for{}
f:if H&1!=0{b=g
k=t
goto g
}
aC=Fn22866(m,g,1)
a=m.M
aD=m.ExcPending
if aD==0{aE= *_i32(a,uint32(l2))
b=aE
k=aC
goto g
}
a:return
h:if u&16!=0{goto r
}
if u&1!=0{l=0
goto c
}
aI=Fn22983(m,b,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
l=aI
goto c
r:J= *_i32(a,uint32(b)+12)
if u&1024==0{l=J
goto c
}
aH= *_i32(a,uint32(b))
l=aH+J
goto c
i:if L&1!=0{c=h
f=0
goto j
}
aM=Fn22866(m,h,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l2)+4)
c=aO
f=aM
goto j
k:if v&16!=0{goto s
}
if v&1!=0{i=K
d=f
goto b
}
aS=Fn22983(m,c,1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
i=aS
d=f
goto b
s:O= *_i32(a,uint32(c)+12)
if v&1024==0{i=O
d=f
goto b
}
aR= *_i32(a,uint32(c))
i=aR+O
d=f
goto b
e:goto q
l:a4= *(*int32)(unsafe.Add(a,_consts[136]))
if a4!=0{goto t
}
u:bc= *(*int32)(unsafe.Add(a,_consts[137]))
m.T0[bc].(func(*base.Module,int32))(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto e
o: *_i32(a,uint32(l0)+20)=18
aW=Fn22917(m,Q,8861223,-1,1,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
j=t
s=t
goto d
v:n=R
o=k
w=e
m:p=o+1
x=n&255
a0=int32(*_u8(a,uint32(x)+uint32(_consts[138])))
if a0&8==0{goto w
}
G=int32(*_u8(a,uint32(p)))
a1=int32(*_u8(a,uint32(G)+uint32(_consts[138])))
if a1&8==0{goto l
}
as=25
at=31
au=9
a2=(G<<(uint(as)%32)>>(uint(at)%32)&au+G)&15|(x<<(uint(as)%32)>>(uint(at)%32)&au+n)<<4
*_u8(a,uint32(w))=uint8(a2)
av=w+1
aw=int32(*_u8(a,uint32(o)+2))
if aw!=0{n=aw
o=o+2
w=av
goto m
}
j=e
s=av
goto d
p:R=int32(*_u8(a,uint32(k)))
if R!=0{goto v
}
j=e
s=e
goto d
w:if uint32(n&255)<192{goto x
}
S=int32(*_u8(a,uint32(x)+uint32(_consts[139])))
T=int32(*_i8(a,uint32(p)))
if-65<T{goto y
}
U=T
V=S
W=p
z:X=U&63|V<<6
A=W+1
Y=int32(*_i8(a,uint32(A)))
if Y< -64{U=Y
V=X
W=A
goto z
}
q=X
Z=A
A:B=65533
if q&-2048==55296{goto B
}
aa=q
C:if uint32(q)<128{goto D
}
ab=aa
E:if q&-2==65534{goto F
}
ac=ab
G:ad=ac
C=Z
H:y=d
I:if uint32(i+d)<=uint32(y){goto l
}
z=y+1
D=int32(*_u8(a,uint32(y)))
if uint32(D)<192{goto J
}
ae=int32(*_u8(a,uint32(D)+uint32(_consts[139])))
af=int32(*_i8(a,uint32(z)))
if-65<af{goto K
}
ag=ae
ah=z
ai=af
L:aj=ai&63|ag<<6
E=ah+1
ak=int32(*_i8(a,uint32(E)))
if ak< -64{ag=aj
ah=E
ai=ak
goto L
}
r=aj
al=E
M:F=65533
if r&-2048==55296{goto N
}
am=r
O:if uint32(r)<128{goto P
}
an=am
Q:if r&-2==65534{goto R
}
ao=an
S:ap=ao
aq=al
T:if ad!=ap{y=aq
goto I
}
ar=int32(*_u8(a,uint32(C)))
if ar!=0{n=ar
o=C
goto m
}
j=e
s=w
goto d
x:ad=x
C=p
goto H
y:q=S
Z=p
goto A
B:aa=B
goto C
D:ab=B
goto E
F:ac=B
goto G
J:ap=D
aq=z
goto T
K:r=ae
al=z
goto M
N:am=F
goto O
P:an=F
goto Q
R:ao=F
goto S
t:a5= *(*int32)(unsafe.Add(a,_consts[140]))
a6=m.T0[a5].(func(*base.Module,int32)int32)(m,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=28166848
a9= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=a9-a6
ba=28166884
bb= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=bb-1
goto u
}
func Fn24672(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,L,N,b,O,P,c,Q,n,i,R,r,S,T,U,V int32
var s,o,W,X,t,Y,Z,u,aa,v,d,ab,ac,w,ad,ae int32
var af,x,ag,ah,ai,y,aj,e,ak,al,z,am,an,ao,ap,aq int32
var f,ar,as,p,at,A,au,av,aw,ax,ay,B,az,aA,aB,aC int32
var aD,C,aE,aF,aG,aH,aI,aJ,j,aK,g,aL,aM,aN,D,aO int32
var E,aP,F,aQ,aR,aS,k,G,H,l,q,aT,aU,I,aV,aW int32
var aX,J,aY,aZ,a0,h int32
K=m.G0
L=m.G4
if K-L<65536{goto o
}
N=m.G0
b=N-80
m.G0=b
O=int32(*_u8(a,uint32(l0)+17))
if O&1!=0{goto p
}
c= *_i32(a,uint32(l0)+8)
Q=int32(*_u8(a,uint32(c)+9))
n=Q&254
if n==4{goto q
}
i=9196789
r:if l1==0{goto d
}
R=int32(*_u8(a,uint32(l1)+1075))
if R&64==0{goto d
}
r= *_i32(a,uint32(l1)+2064)
if r!=0{goto s
}
t:T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+8)
if U<=0{goto d
}
*_i32(a,uint32(b)+64)=i
Fn24491(m,l1,l0,8635152,b- -64)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d:s=base.B2i32(n==4)
u:o= *_i32(a,uint32(l0)+4)
if o!=0{goto v
}
w:u=0
*_u8(a,uint32(l2))=uint8(u)
aa=int32(*_u8(a,uint32(c)+10))
if aa&1==u{goto x
}
aU=int32(*_u8(a,uint32(l0)+17))
I=1
aV=aU|I
*_u8(a,uint32(l0)+17)=uint8(aV)
*_u8(a,uint32(l2))=uint8(I)
k:h=0
c:m.G0=b+80
return h
o:base.Wasm_trap_unreachable()
for{}
p:P=1
*_u8(a,uint32(l2))=uint8(P)
goto k
q:i=9240196
goto r
s:S= *_i32(a,uint32(r)+4)
if S<=0{goto d
}
goto t
a:return 0
v:W= *_i32(a,uint32(o))
X= *_i32(a,uint32(W)+16)
t=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,o,l1,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if t!=0{h=t
goto c
}
Z=int32(*_u8(a,uint32(l2)))
if Z!=1{goto k
}
goto w
h:aZ=int32(*_u8(a,uint32(c)+10))
a0=aZ|1
*_u8(a,uint32(c)+10)=uint8(a0)
goto u
b:aX= *_i32(a,uint32(c)+4)
J=Fn24462(m,l0,aX,10,s)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if J!=0{h=J
goto c
}
goto h
i: *_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=i
Fn24486(m,l1,9032625,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
h=7
goto c
x:v= *_i32(a,uint32(l0)+4)
if v==0{goto l
}
d=Fn24327(m,v,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if d==0{goto l
}
if l1==0{goto y
}
ac=int32(*_u8(a,uint32(l1)+1075))
if ac&64==0{e=d
goto e
}
w= *_i32(a,uint32(l1)+2064)
if w!=0{goto z
}
A: *_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=i
Fn24489(m,l1,9039865,b+48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=d
e:ak=Fn37990(m,e,9433128)
a=m.M
if ak!=0{f=e
goto m
}
if l1==0{goto b
}
al=int32(*_u8(a,uint32(l1)+1075))
if al&64==0{goto b
}
z= *_i32(a,uint32(l1)+2064)
if z!=0{goto B
}
C:an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+8)
if ao<=0{goto b
}
Fn24491(m,l1,l0,9433173,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
m:ar=Fn37990(m,f,9425313)
a=m.M
if ar==0{goto D
}
aA=int32(*_u8(a,uint32(f)))
if aA!=104{goto i
}
aB=int32(*_u8(a,uint32(f)+1))
if aB!=50{goto i
}
aC=int32(*_u8(a,uint32(f)+2))
if aC!=0{goto i
}
if l1==0{goto f
}
aD=int32(*_u8(a,uint32(l1)+1075))
if aD&64==0{goto f
}
C= *_i32(a,uint32(l1)+2064)
if C!=0{goto E
}
F:aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(aF)+8)
if aG<=0{goto f
}
Fn24491(m,l1,l0,9411384,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f:aI= *_i32(a,uint32(c)+4)
aJ=m.G0
j=aJ-16
m.G0=j
*_i32(a,uint32(j)+12)=0
aK= *(*int32)(unsafe.Add(a,_consts[143]))
g=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,1,176)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if g==0{goto G
}
Fn24797(m,g+72,aI)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(g)+172))
if n==4{goto H
}
D=0
I:aO=aN&239|D
*_u8(a,uint32(g)+172)=uint8(aO)
E=Fn24308(m,j+12,27921176,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if E!=0{l=E
q=g
goto n
}
F= *_i32(a,uint32(j)+12)
aQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=F
aR=int32(*_u8(a,uint32(l0)+16))
aS= *_i32(a,uint32(l0)+12)
k=F
J: *_u8(a,uint32(k)+16)=uint8(aR)
*_i32(a,uint32(k)+12)=aS
G= *_i32(a,uint32(k)+4)
if G!=0{k=G
goto J
}
*_i32(a,uint32(k)+4)=aQ
H=0
l=H
q=H
n:Fn24464(m,q)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
m.G0=j+16
if l!=0{h=l
goto c
}
goto h
y:aq=Fn37990(m,d,9433128)
a=m.M
if aq==0{goto b
}
f=d
goto m
l:if l1==0{goto j
}
af=int32(*_u8(a,uint32(l1)+1075))
if af&64==0{goto j
}
x= *_i32(a,uint32(l1)+2064)
if x!=0{goto K
}
L: *_i32(a,uint32(b)+32)=i
Fn24489(m,l1,9039842,b+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j:ai=int32(*_u8(a,uint32(c)+8))
y=(ai-1)&255
if 7<uint32(y){e=9425313
goto e
}
aj= *_i32(a,uint32(y<<2)+uint32(_consts[144]))
e=aj
goto e
z:ad= *_i32(a,uint32(w)+4)
if ad<=0{e=d
goto e
}
goto A
K:ag= *_i32(a,uint32(x)+4)
if ag<=0{goto j
}
goto L
B:am= *_i32(a,uint32(z)+4)
if am<=0{goto b
}
goto C
D:as=int32(*_u8(a,uint32(c)+8))
if as==1{goto M
}
p=11
N:if l1==0{goto g
}
at=int32(*_u8(a,uint32(l1)+1075))
if at&64==0{goto g
}
A= *_i32(a,uint32(l1)+2064)
if A!=0{goto O
}
P:av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(av)+8)
if aw<=0{goto g
}
*_i32(a,uint32(b))=p-10
Fn24491(m,l1,l0,9095324,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
g:ay= *_i32(a,uint32(c)+4)
B=Fn24462(m,l0,ay,p,s)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if B==0{goto h
}
h=B
goto c
M:p=10
goto N
O:au= *_i32(a,uint32(A)+4)
if au<=0{goto g
}
goto P
E:aE= *_i32(a,uint32(C)+4)
if aE<=0{goto f
}
goto F
G:l=27
q=0
goto n
H:D=16
goto I
}
func Fn25212(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var e,b,w,x,f,g,y,n,z,A,B,C,D,h,E,o int32
var F,G,H,p,q,I,J,K,L,r,c,N,O,P,Q,R int32
var S,T,i,j,k,l,U,s,V,W,t,X,Y,u,d int32
var v,Z,aa,ab,ac,ad,ae,af,ag int64
e=m.G0
b=e+ -64
m.G0=b
if l3<0{goto h
}
v= *_i64(a,uint32(l1)+8)
if 0<v{goto i
}
f=int32(*_u8(a,uint32(l1)+25))
switch l2& -33{case 0:goto j
case 1:goto k
case 2:goto l
default:case 4:goto m
case 5:goto n
case 6:goto o
case 8:c=136
goto a
case 12:goto p
case 16:goto q
case 20:goto r
case 64:goto s
case 68:goto t
}
*_i32(a,uint32(b)+32)=l2
Fn24486(m,l0,8433070,e+-32)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
d=43
c:m.G0=b- -64
return d
h: *_i64(a,uint32(b))=l3
Fn24486(m,l0,9012225,b)
a=m.M
w=m.ExcPending
if w==0{d=55
goto c
}
b:return 0
i: *_i64(a,uint32(b)+16)=v
Fn24486(m,l0,8485566,e+-48)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
d=55
goto c
a:if l2&3!=0{goto u
}
v:if l2&16==0{goto d
}
if uint64(l3)<126{goto d
}
Fn24486(m,l0,8861019,0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
d=100
goto c
k:if f&1!=0{goto w
}
r= -127
x:c=r
goto a
t:Fn24486(m,l0,9035000,0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
d=43
goto c
s:c=138
goto a
r:Fn24486(m,l0,9035039,0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
d=43
goto c
q:c=137
goto a
p:Fn24486(m,l0,9035078,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
d=43
goto c
o:if f&1!=0{goto y
}
q=2
z:c=q
goto a
l:if f&1!=0{goto A
}
p= -126
B:c=p
goto a
n:c=(f^ -1)&1
goto a
m:if f&1!=0{goto C
}
Fn24486(m,l0,8880003,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
d=43
goto c
j:if f&1!=0{goto D
}
Fn24486(m,l0,8751318,0)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
d=43
goto c
D:g=128
if l0==0{c=g
goto a
}
y=int32(*_u8(a,uint32(l0)+1075))
if y&64==0{c=g
goto a
}
n= *_i32(a,uint32(l0)+2064)
if n!=0{goto E
}
B= *(*int32)(unsafe.Add(a,_consts[145]))
if B<=0{c=g
goto a
}
F:Fn24502(m,l0,8397713,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=g
goto a
E:z= *_i32(a,uint32(n)+4)
if z<=0{c=g
goto a
}
A= *(*int32)(unsafe.Add(a,_consts[145]))
if 0<A{goto F
}
c=g
goto a
C:h=0
if l0==h{c=h
goto a
}
E=int32(*_u8(a,uint32(l0)+1075))
if E&64==0{c=h
goto a
}
o= *_i32(a,uint32(l0)+2064)
if o!=0{goto G
}
H:Fn24489(m,l0,9071963,0)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
c=h
goto a
G:F= *_i32(a,uint32(o)+4)
if F<=0{c=h
goto a
}
goto H
A:p= -128
goto B
y:q=0
goto z
w:r= -128
goto x
u:N=int32(*_u8(a,uint32(l1)+25))
O=N&254|int32(uint32(l2)>>2)&1
*_u8(a,uint32(l1)+25)=uint8(O)
goto v
d:if l2&64==0{goto e
}
if uint64(l3)<126{goto e
}
Fn24486(m,l0,8860950,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
d=100
goto c
e:if l2&8==0{goto f
}
if uint64(l3)<126{goto f
}
Fn24486(m,l0,8861088,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
d=100
goto c
f: *_u8(a,uint32(l1)+24)=uint8(c)
*_u8(a,uint32(b)+50)=uint8(c)
if 65536<=uint64(l3){goto I
}
if 126<=uint64(l3){goto J
}
i=6
j=base.I32_wrap_i64(l3)| -128
k=e+ -12
l=e+ -13
g: *_i64(a,uint32(l1)+8)=l3
*_i64(a,uint32(l1))=l3
*_u8(a,uint32(l))=uint8(j)
Fn25220(m,l1,l0,8858628)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
s=Fn24955(m,l0,l1+20,4)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if s!=0{d=s
goto c
}
*_i32(a,uint32(l1)+16)=0
W= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(k))=W
t=Fn24281(m,l4,e+-14,i,e+-20)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if t!=0{d=t
goto c
}
Y= *_i32(a,uint32(b)+44)
if Y!=i{goto K
}
u=0
L:d=u
goto c
I:S=255
*_u8(a,uint32(b)+51)=uint8(S)
Z=int64(uint64(l3)>>8)
*_u8(a,uint32(b)+58)=uint8(Z)
aa=int64(uint64(l3)>>16)
*_u8(a,uint32(b)+57)=uint8(aa)
ab=int64(uint64(l3)>>24)
*_u8(a,uint32(b)+56)=uint8(ab)
ac=int64(uint64(l3)>>32)
*_u8(a,uint32(b)+55)=uint8(ac)
ad=int64(uint64(l3)>>40)
*_u8(a,uint32(b)+54)=uint8(ad)
ae=int64(uint64(l3)>>48)
*_u8(a,uint32(b)+53)=uint8(ae)
af=int64(uint64(l3)>>56)
*_u8(a,uint32(b)+52)=uint8(af)
i=14
j=base.I32_wrap_i64(l3)
k=e+ -4
l=e+ -5
goto g
J:T=254
*_u8(a,uint32(b)+51)=uint8(T)
ag=int64(uint64(l3)>>8)
*_u8(a,uint32(b)+52)=uint8(ag)
i=8
j=base.I32_wrap_i64(l3)
k=e+ -10
l=e+ -11
goto g
K:u=55
goto L
}
func Fn25244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var af,b,g,ag,E,F,e,ah,G,H,ai,n,q,aj,r,ak int32
var I,J,h,s,o,t,al,am,an,u,ao,ap,aq,K,v,ar int32
var as,L,N,at,i,w,p,x,au,av,aw,y,ax,ay,az,O int32
var aA,aB,c,z,aC,P,Q,aD,aE,aF,aG,aH,R,aI,aJ,aK int32
var aL,d,A,aM,aN,aO,S,aP,aQ,aR,aS,T,aT,U,V,W int32
var f,j,aU,X,Y,k,l,Z,aV,aW,aa,aX,aY,aZ,a0,a1 int32
var a2,ab,ac,a3 int32
var B,ad,a4,a5,a6,a7,ae,a8,a9,ba,C,D,bb int64
af=m.G0
b=af-400
m.G0=b
g= *_i32(a,uint32(l0)+40)
if g==0{goto g
}
ag=int32(*_u8(a,uint32(g)+4))
if ag&8==0{goto g
}
e=g+128
q:if g==0{goto h
}
if e!=g+128{goto h
}
Fn24447(m,l0,3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h:if e==0{goto b
}
G=b+384
H= *_i32(a,uint32(l2)+4)
ai=Fn37997(m,H)
a=m.M
*_i32(a,uint32(G)+4)=ai
*_i32(a,uint32(G))=H
n=l1&3
if n!=0{goto r
}
q=72
s: *_u8(a,uint32(b)+394)=uint8(q)
*_u8(a,uint32(b)+116)=uint8(q)
aj=int32(*_u16(a,uint32(l2)+20))
*_u16(a,uint32(b)+392)=uint16(aj)
r=b+116|1
ak= *_i32(a,uint32(b)+384)
I=254
J= *_i32(a,uint32(b)+388)
if uint32(I)<=uint32(J){goto t
}
h=J
u:if h==0{goto i
}
s=r
o=ak
t=h-1
v:al=int32(*_u8(a,uint32(o)))
am=int32(*_u8(a,uint32(al)+uint32(_consts[146])))
*_u8(a,uint32(s))=uint8(am)
an=int32(*_u8(a,uint32(o)))
if an==0{goto i
}
u=1
if t!=0{s=s+u
o=o+u
t=t-u
goto v
}
i:ao=int32(*_u16(a,uint32(b)+392))
*_i32(a,uint32(b)+64)=ao
ap=Fn24725(m,h+r,7,8444654,b- -64)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
K=ap+h+2
*_i32(a,uint32(b)+380)=K
v=Fn24535(m,e,b+116,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if n==0{c=v
goto j
}
if v!=0{c=v
goto j
}
as=int32(*_u8(a,uint32(l0)+2165))
if as&128==0{goto b
}
L=b+80
*_i32(a,uint32(L)+4)=1
*_i32(a,uint32(L))=9511338
N=65
*_u8(a,uint32(b)+394)=uint8(N)
*_u8(a,uint32(b)+116)=uint8(N)
at=int32(*_u16(a,uint32(l2)+20))
*_u16(a,uint32(b)+392)=uint16(at)
B= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+384)=B
ad=int64(uint64(B)>>32)
if 254<=uint64(ad){goto w
}
i=base.I32_wrap_i64(ad)
x:if i==0{goto k
}
w=r
p=base.I32_wrap_i64(B)
x=i-1
y:au=int32(*_u8(a,uint32(p)))
av=int32(*_u8(a,uint32(au)+uint32(_consts[146])))
*_u8(a,uint32(w))=uint8(av)
aw=int32(*_u8(a,uint32(p)))
if aw==0{goto k
}
y=1
if x!=0{w=w+y
p=p+y
x=x-y
goto y
}
k:ax=int32(*_u16(a,uint32(b)+392))
*_i32(a,uint32(b)+48)=ax
ay=Fn24725(m,i+b+117,7,8444654,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
O=ay+i+2
*_i32(a,uint32(b)+380)=O
aA=Fn24535(m,e,b+116,O)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=aA
j:if c==0{goto b
}
a4= *_i64(a,uint32(l0)+728)
if a4== -1{d=c
goto e
}
z=l0+1096
Fn25425(m,z)
a=m.M
a5= *_i64(a,uint32(z)+8)
*_i64(a,uint32(b)+88)=a5
a6= *_i64(a,uint32(z))
*_i64(a,uint32(b)+80)=a6
a7= *_i64(a,uint32(l0)+728)
*_i64(a,uint32(b)+104)=a7
ae=0
*_i64(a,uint32(b)+96)=ae
a8= *_i64(a,uint32(c)+8)
if a8==ae{goto z
}
A:P=b+80
Q=c+8
a9= *_i64(a,uint32(P))
ba= *_i64(a,uint32(Q))
C=a9-ba
if 9223372036854774<C{goto B
}
if C< -9223372036854774{goto C
}
aD= *_i32(a,uint32(P)+8)
aE= *_i32(a,uint32(Q)+8)
aF=base.I32_div_s(aD-aE,int32(1000))
D=base.I64_extend_i32_s(aF)+C*1000
l:aG= *_i32(a,uint32(c))
bb= *_i64(a,uint32(b)+104)
if D<<(uint(base.I64_extend_i32_u(base.B2i32(aG==0)))%64)<bb{d=c
goto e
}
aH=int32(*_u8(a,uint32(l0)+1075))
if aH&64==0{goto m
}
R= *_i32(a,uint32(l0)+2064)
if R!=0{goto D
}
E:Fn24489(m,l0,9053699,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
m:aK= *_i32(a,uint32(b)+380)
Fn24534(m,e,b+116,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=0
e:A=0
if n==A{f=d
j=A
goto n
}
if d==0{f=d
j=A
goto n
}
aM=int32(*_u8(a,uint32(d)+35))
if aM&l1!=n{goto b
}
aN=int32(*_u8(a,uint32(d)+36))
if aN&l1==0{goto F
}
U= *_i32(a,uint32(d))
if U!=0{goto G
}
V=6
H:if U!=0{goto I
}
W=0
J:f=W
j=V
n:if j!=0{goto o
}
if f==0{goto o
}
aU= *_i32(a,uint32(f)+28)
*_i32(a,uint32(f)+28)=aU+1
k=f
l=0
f:Z= *_i32(a,uint32(l0)+40)
if Z==0{goto p
}
if e!=Z+128{goto p
}
Fn24449(m,l0,3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
p:aW=int32(*_u8(a,uint32(l0)+1075))
if aW&64==0{goto c
}
aa= *_i32(a,uint32(l0)+2064)
if aa!=0{goto K
}
aZ= *(*int32)(unsafe.Add(a,_consts[147]))
if aZ<=0{goto c
}
L:a0= *_i32(a,uint32(l2)+4)
a1=int32(*_u16(a,uint32(l2)+20))
if uint32(l1)<=7{goto M
}
ab=9335120
N:if k!=0{goto O
}
ac=9604287
P: *_i32(a,uint32(b+16))=ac
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=ab
*_i32(a,uint32(b)+4)=a1
*_i32(a,uint32(b))=a0
Fn24497(m,l0,9001841,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c: *_i32(a,uint32(l3))=k
m.G0=b+400
return l
g:E= *_i32(a,uint32(l0)+20)
if E!=0{goto Q
}
F=0
R:e=F
goto q
Q:F=E+164
goto R
a:return 0
b:Y=0
k=Y
l=Y
goto f
r:q=65
goto s
t:h=I
goto u
w:i=254
goto x
z:aC= *_i32(a,uint32(c)+16)
if aC==0{d=c
goto e
}
goto A
B:D=9223372036854775807
goto l
C:D=int64(-9223372036854775807-1)
goto l
D:aI= *_i32(a,uint32(R)+4)
if aI<=0{goto m
}
goto E
F:aO=int32(*_u8(a,uint32(l0)+1075))
if aO&64==0{goto d
}
S= *_i32(a,uint32(l0)+2064)
if S!=0{goto S
}
aR= *(*int32)(unsafe.Add(a,_consts[147]))
if aR<=0{goto d
}
T:if uint32(l1)<=7{goto U
}
T=9335120
V: *_i32(a,uint32(b)+32)=T
Fn24497(m,l0,8586724,b+32)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d:k=0
l=6
goto f
S:aP= *_i32(a,uint32(S)+4)
if aP<=0{goto d
}
aQ= *(*int32)(unsafe.Add(a,_consts[147]))
if 0<aQ{goto T
}
goto d
U:aS= *_i32(a,uint32(l1<<2)+uint32(_consts[148]))
T=aS
goto V
G:V=0
goto H
I:W=d
goto J
o:if j!=0{goto W
}
X=f
X:k=X
l=j
goto f
W:X=0
goto X
K:aX= *_i32(a,uint32(aa)+4)
if aX<=0{goto c
}
aY= *(*int32)(unsafe.Add(a,_consts[147]))
if 0<aY{goto L
}
goto c
M:a2= *_i32(a,uint32(l1<<2)+uint32(_consts[148]))
ab=a2
goto N
O:ac=9844351
goto P
}
func Fn27571(m*base.Module,l0 int32){a:=m.M
var I,ap,J,aq,ar,K,L,N,t,O,P,as,Q,u,v,k int32
var R,S,T,e,at,au,av,aw,l,n,w,ax,ay,x,U,V int32
var y,o,az,W,z,A,aA,aB,aC,aD,aE,X,b,Y,p,q int32
var c,Z,aF,B,aG,aa,C,ab,ac,aH,ad,f,r,g,h,ae int32
var af,aI,aJ,aK,d,ag,ah,i,j,aL,ai,s,D,aj,E,aM int32
var aN,aO,aP,F,G,aQ,aR,aS,ak,aT,aU,aV,aW,al,aX,am int32
var aY,an,H,aZ,ao,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9 float64
I=0
ap=int32(*_u8(a,uint32(l0)+uint32(_consts[149])))
*_u8(a,uint32(l0)+uint32(_consts[150]))=uint8(ap)
J=l0+243744
aq=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if aq==I{goto d
}
ar=int32(*_u8(a,uint32(l0)+uint32(_consts[152])))
if ar==0{goto d
}
K= *_i32(a,uint32(l0)+uint32(_consts[153]))
L=0
if L<K{goto l
}
N=L
m:t= *_i32(a,uint32(l0)+uint32(_consts[154]))
O=0
if O<t{goto n
}
P=O
o:as= *_i32(a,uint32(l0)+uint32(_consts[155]))
Q= *_i32(a,uint32(l0)+uint32(_consts[156]))
u=as
v=I
p:if v==N{goto d
}
k=0
q:if k==P{goto r
}
R=k+u
S=int32(*_u8(a,uint32(R)))
if Q<S{goto s
}
T=S
t: *_u8(a,uint32(R))=uint8(T)
k=k+1
goto q
d:e= *_i32(a,uint32(l0)+uint32(_consts[157]))
at= *_i32(a,uint32(l0)+uint32(_consts[158]))
*_i32(a,uint32(e)+4)=at
au= *_i32(a,uint32(l0)+uint32(_consts[159]))
av= *_i32(a,uint32(l0)+uint32(_consts[160]))
aw= *_i32(a,uint32(l0)+uint32(_consts[161]))
*_i64(a,uint32(e)+uint32(_consts[162]))= -1
*_i32(a,uint32(e)+36)=aw
*_i32(a,uint32(e)+68)=av
*_i32(a,uint32(e)+72)=au
l=1
n=e+40
u:if l!=8{goto v
}
x= *_i32(a,uint32(l0)+uint32(_consts[163]))
U= *_i32(a,uint32(l0)+uint32(_consts[161]))
V= *_i32(a,uint32(l0)+uint32(_consts[157]))
y=0
o=1
w:if base.B2i32(o==8)==0{goto x
}
W= *_i32(a,uint32(l0)+uint32(_consts[165]))
z= *_i32(a,uint32(l0)+uint32(_consts[166]))
if z<3{goto y
}
if 5<uint32(z){goto z
}
A=6
if z!=5{b=A
goto a
}
if x&2==0{b=A
goto a
}
aA= *_i32(a,uint32(V)+44)
if uint32(aA-U-3)<4294967291{goto A
}
aB= *_i32(a,uint32(l0)+uint32(_consts[167]))
if uint32(aB)<2{b=A
goto a
}
aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+uint32(_consts[168]))
aE= *_i32(a,uint32(aD))
a9= *_f64(a,uint32(aE+U*240)+32)
if base.F64_lt(a9,float64(100))!=0{goto B
}
X=6
C:b=X
a:if uint32(b)<uint32(W){goto D
}
Y=W
E:p=y
q=0
c=x
F:if 3<uint32(q){goto f
}
if p<=Y{goto f
}
Z=int32(*_i8(a,uint32(q)+uint32(_consts[169])))
aF=int32(*_u8(a,uint32(Z)+uint32(_consts[164])))
if c&aF!=0{goto G
}
ab=p
ac=c
H:p=ab
q=q+1
c=ac
goto F
l:N=K
goto m
n:P=t
goto o
r:u=u+t
v=v+1
goto p
s:T=Q
goto t
v:w=Fn26790(m,J,l)
a=m.M
if w!=0{goto I
}
J:l=l+1
n=n+4
goto u
I:ax= *_i32(a,uint32(w)+4)
*_i32(a,uint32(n-32))=ax
ay= *_i32(a,uint32(w)+36)
*_i32(a,uint32(n))=ay
goto J
x:az=int32(*_u8(a,uint32(o)+uint32(_consts[164])))
y=y+base.B2i32(x&az!=0)
o=o+1
goto w
y:b=7
goto a
z:b=4
goto a
A:b=5
goto a
B:X=5
goto C
D:Y=b
goto E
K:aH=65535
*_u16(a,uint32(l0)+uint32(_consts[171]))=uint16(aH)
ad=2147483647
f=1
r=589924
g=ad
h=ad
L:if base.B2i32(f==8)==0{goto M
}
aL= *_i32(a,uint32(l0)+uint32(_consts[173]))
ai=aL+40
s=1
D=l0+259732
N:if s!=8{goto O
}
G=0
*_i32(a,uint32(l0)+uint32(_consts[174]))=G
*_i32(a,uint32(l0)+uint32(_consts[175]))=G
aQ= *_i32(a,uint32(l0)+uint32(_consts[176]))
if aQ==G{goto P
}
Q: *_i64(a,uint32(l0)+uint32(_consts[177]))=0
aS= *_i32(a,uint32(l0)+uint32(_consts[178]))
if aS!=0{goto R
}
ak=4
S: *_u8(a,uint32(l0)+uint32(_consts[179]))=uint8(ak)
aT=int32(*_u8(a,uint32(l0)+uint32(_consts[180])))
aU=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
aV=aT|aU
*_u8(a,uint32(l0)+uint32(_consts[182]))=uint8(aV)
aW=int32(*_u8(a,uint32(l0)+uint32(_consts[183])))
if aW&253!=0{goto T
}
al=0
U: *_u8(a,uint32(l0)+uint32(_consts[184]))=uint8(al)
Fn27572(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto g
}
am=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
if am!=2{H=am
goto h
}
aY= *_i32(a,uint32(l0)+uint32(_consts[177]))
if aY!=0{H=2
goto h
}
an=0
*_u8(a,uint32(l0)+uint32(_consts[184]))=uint8(an)
H=an
h:aZ=int32(*_u8(a,uint32(l0)+uint32(_consts[183])))
if H!=0{goto V
}
ao=0
W:if ao==0{goto X
}
a0= *_i32(a,uint32(l0)+uint32(_consts[185]))
if a0==0{goto e
}
a1= *_i32(a,uint32(l0)+uint32(_consts[186]))
if a1!=0{goto e
}
*_i32(a,uint32(l0)+uint32(_consts[185]))=0
e:a2= *_i32(a,uint32(l0)+uint32(_consts[178]))
if a2!=0{goto b
}
a3=int32(*_u8(a,uint32(l0)+uint32(_consts[187])))
if a3!=2{goto b
}
a4= *_i32(a,uint32(l0)+uint32(_consts[188]))
if a4!=0{goto b
}
a5=1
*_u8(a,uint32(l0)+uint32(_consts[187]))=uint8(a5)
return
f:goto K
G:B=(Z-2)&255
if 4<uint32(B){C=c
goto i
}
if int32(base.Ui32(int32(27))>>(uint(B)%32))&1==0{C=c
goto i
}
aG= *_i32(a,uint32(B<<2)+uint32(_consts[170]))
aa=aG&c
*_i32(a,uint32(l0)+uint32(_consts[163]))=aa
C=aa
i:ab=p-1
ac=C
goto H
M:ae=l0+r
af=0
*_i32(a,uint32(ae))=af
aI=int32(*_u8(a,uint32(f)+uint32(_consts[164])))
if c&aI==af{i=g
j=h
goto c
}
aJ= *_i32(a,uint32(r+V-589884))
aK= *_i32(a,uint32(l0)+uint32(_consts[161]))
d=aJ-aK
*_i32(a,uint32(ae))=d
if 0<=d{goto j
}
ag=d>>31
ah=d^ag-ag
if g<=ah{goto j
}
*_u8(a,uint32(l0)+uint32(_consts[171]))=uint8(f)
i=ah
j=h
c:f=f+1
r=r+4
g=i
h=j
goto L
j:if h<=d{i=g
j=h
goto c
}
if d<=0{i=g
j=h
goto c
}
*_u8(a,uint32(l0)+uint32(_consts[172]))=uint8(f)
i=g
j=d
goto c
O:aj=Fn26790(m,J,s)
a=m.M
E=0
aM= *_i32(a,uint32(ai))
if aM==E{F=E
goto k
}
if aj==0{F=E
goto k
}
aN= *_i32(a,uint32(aj)+4)
aO= *_i32(a,uint32(l0)+uint32(_consts[158]))
aP=Fn26791(m,ai,aN,aO)
a=m.M
F=base.B2i32(0<aP)
k: *_i32(a,uint32(D))=F
s=s+1
D=D+4
goto N
b:return
Y:a6=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
if a6==2{goto Z
}
aa:Fn27572(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto g
}
goto b
P:aR= *_i32(a,uint32(l0)+uint32(_consts[189]))
if aR==0{goto Y
}
goto Q
R:ak=0
goto S
T:al=2
goto U
g:return
V:ao=aZ&253
goto W
X: *_i64(a,uint32(l0)+uint32(_consts[190]))=0
goto e
Z:a7=0
*_u8(a,uint32(l0)+uint32(_consts[184]))=uint8(a7)
goto aa
}
func Fn29192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var e,be,b,aG,aH,bf,h,i,G,j,H,k,I,J,K,bg int32
var bh,l,L,n,N,aI,o,O,P,aJ,bi,bj,bk,p,q,Q int32
var r,R,s,S,T,U,bl,bm,t,V,u,W,aK,v,X,Y int32
var aL,bn,bo,Z,aa,ab,ac,ad,ae,f,af,ag,ah,aM,ai,aj int32
var ak,al,w,bp,aN,c,x,bq,aO,d,am,aP,aQ,an,aR,aS int32
var br,bs,bt,bu,ao,ap,aq,y,bv,bw,bx,by,ar,as,at,aT int32
var au,av,aw,ax,z,aU,ay,az,aA,aB,aC,A,bz,bA,bB,bC int32
var bD,aV,bE,bF,aW,aX,aY,g,B,bG,aZ,bH,bI,bJ int32
var a0,a1,aD,aE,a2,a3,aF,a4,bK,C,bL,bM,bN,a5,bO,D float64
var bP,bQ,bR,a6,a7,a8,E,a9,ba,bb,F,bc,bd,bS float64
e=0
be=m.G0
b=be-640
m.G0=b
aG=l3*l6
aH=l0+aG+l2
bf=m.G0
h=bf-160
m.G0=h
i= -1
G=aH-l6
b:if i!=9{goto c
}
l=0
L=h
d:if l!=8{goto e
}
m.G0=h+160
bk=m.G0
p=bk-160
m.G0=p
q= -1
Q=aH-l6
f:if q!=9{goto g
}
t=0
V=p
h:if t!=8{goto i
}
m.G0=p+160
Z=e
aa=e
ab=e
ac=e
ad=b+128
ae=b
j:if aa!=8{goto k
}
ak=1
a0=base.F64_convert_i32_s(Z+ak)
a1=base.F64_convert_i32_s(ac+ak)
aD=base.F64_convert_i32_s(ab)
aE=base.F64_div(float64(1),base.F64_sub(base.F64_mul(a0,a1),base.F64_mul(aD,aD)))
a2=base.F64_mul(aE,base.F64_neg(aD))
al=e
l:if al==4{goto a
}
a3= *_f64(a,uint32(l8))
aF= *_f64(a,uint32(l7))
a4=base.F64_floor(aF)
w=b+624
bp=m.G0
aN=32
c=bp-aN
m.G0=c
Fn29197(m,base.F64_sub(aF,a4),c)
a=m.M
bK= *_f64(a,uint32(c))
C=float64(16384)
*_i32(a,uint32(w))=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bK,C)))
bL= *_f64(a,uint32(c)+8)
*_i32(a,uint32(w)+4)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bL,C)))
bM= *_f64(a,uint32(c)+16)
*_i32(a,uint32(w)+8)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bM,C)))
bN= *_f64(a,uint32(c)+24)
*_i32(a,uint32(w)+12)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bN,C)))
m.G0=c+aN
a5=base.F64_floor(a3)
x=b+608
bq=m.G0
aO=32
d=bq-aO
m.G0=d
Fn29197(m,base.F64_sub(a3,a5),d)
a=m.M
bO= *_f64(a,uint32(d))
D=float64(16384)
*_i32(a,uint32(x))=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bO,D)))
bP= *_f64(a,uint32(d)+8)
*_i32(a,uint32(x)+4)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bP,D)))
bQ= *_f64(a,uint32(d)+16)
*_i32(a,uint32(x)+8)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bQ,D)))
bR= *_f64(a,uint32(d)+24)
*_i32(a,uint32(x)+12)=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(bR,D)))
m.G0=d+aO
am=l2+base.I32_trunc_sat_f64_s(a4)
if am<l4{goto m
}
aP=l4
n:if am< -9{goto o
}
aQ=aP
p:an=l3+base.I32_trunc_sat_f64_s(a5)
if an<l5{goto q
}
aR=l5
r:if an< -9{goto s
}
aS=aR
t:br= *_i32(a,uint32(b)+636)
bs= *_i32(a,uint32(b)+632)
bt= *_i32(a,uint32(b)+628)
bu= *_i32(a,uint32(b)+624)
ao=l1-ak+(aQ+l6*(aS-1))
ap=b+256
aq= -1
u:if aq==10{goto v
}
g=ao
B=0
w:if B==32{goto x
}
bG=int32(*_u8(a,uint32(g)))
aZ=g+1
bH=int32(*_u8(a,uint32(aZ)))
bI=int32(*_u8(a,uint32(g+2)))
bJ=int32(*_u8(a,uint32(g+3)))
*_i32(a,uint32(B+ap))=(bu*bG+bt*bH+bs*bI+br*bJ+128)>>8
g=aZ
B=B+4
goto w
y:i=i+1
G=l6+G
goto b
c:j=0
H=G
z:if j==8{goto y
}
k= -1
I=0
J=25382720
A:if k!=2{bg=int32(*_u8(a,uint32(k+H)))
bh=int32(*_u16(a,uint32(J)))
k=k+1
I=bg*bh+I
J=J+2
goto A
}
K=1
*_u16(a,uint32(h+16+i<<4+j<<(uint(K)%32)))=uint16(I)
j=j+K
H=H+K
goto z
B:l=l+1
L=L+16
goto d
e:n=0
N=L
C:if n==8{goto B
}
aI=0
o=aI
O=aI
P=N
D:if o!=6{bi=int32(*_u16(a,uint32(P)))
bj=int32(*_u16(a,uint32(o)+uint32(_consts[191])))
o=o+2
O=bi*bj+O
P=P+16
goto D
}
aJ=1
*_u16(a,uint32(b+128+l<<4+n<<(uint(aJ)%32)))=uint16(O)
n=n+aJ
N=N+2
goto C
E:q=q+1
Q=l6+Q
goto f
g:r=0
R=Q
F:if r==8{goto E
}
s= -1
S=0
T=25382726
G:if s!=2{bl=int32(*_u8(a,uint32(s+R)))
bm=int32(*_u16(a,uint32(T)))
s=s+1
S=bl*bm+S
T=T+2
goto G
}
U=1
*_u16(a,uint32(p+16+q<<4+r<<(uint(U)%32)))=uint16(S)
r=r+U
R=R+U
goto F
H:t=t+1
V=V+16
goto h
i:u=0
W=V
I:if u==8{goto H
}
aK=0
v=aK
X=aK
Y=W
J:if v!=6{bn=int32(*_u16(a,uint32(Y)))
bo=int32(*_u16(a,uint32(v)+uint32(_consts[192])))
v=v+2
X=bn*bo+X
Y=Y+16
goto J
}
aL=1
*_u16(a,uint32(b+t<<4+u<<(uint(aL)%32)))=uint16(X)
u=u+aL
W=W+2
goto I
k:f=0
af=Z
ag=ab
ah=ac
K:if f!=16{ai=int32(*_i16(a,uint32(f+ae)))
aj=int32(*_i16(a,uint32(f+ad)))
f=f+2
af=aj*aj+af
ag=ai*aj+ag
ah=ai*ai+ah
goto K
}
aM=16
Z=af
aa=aa+1
ab=ag
ac=ah
ad=ad+aM
ae=ae+aM
goto j
L:m.G0=b+640
return
a:goto L
m:aP=am
goto n
o:aQ= -9
goto p
q:aR=an
goto r
s:aS= -9
goto t
v:y=0
bv= *_i32(a,uint32(b)+620)
bw= *_i32(a,uint32(b)+616)
bx= *_i32(a,uint32(b)+612)
by= *_i32(a,uint32(b)+608)
ar=y
as=b+256
at=y
aT=y
au=b+128
av=b
aw=l0+(l2+aG)
ax=y
M:if ax!=8{goto N
}
a6=float64(2)
a7=base.F64_convert_i32_s(ar)
a8=base.F64_convert_i32_s(at)
E=base.F64_add(base.F64_mul(base.F64_mul(aE,a1),a7),base.F64_mul(a2,a8))
if base.F64_gt(E,a6)!=0{goto O
}
a9=E
P:if base.F64_lt(E,float64(-2))!=0{goto Q
}
ba=a9
R: *_f64(a,uint32(l7))=base.F64_add(aF,ba)
bb=float64(2)
F=base.F64_add(base.F64_mul(a2,a7),base.F64_mul(base.F64_mul(aE,a0),a8))
if base.F64_gt(F,bb)!=0{goto S
}
bc=F
T:if base.F64_lt(F,float64(-2))!=0{goto U
}
bd=bc
V:bS= *_f64(a,uint32(l8))
*_f64(a,uint32(l8))=base.F64_add(bd,bS)
if base.F64_lt(base.F64_add(base.F64_abs(E),base.F64_abs(F)),float64(0.125))==0{al=al+1
goto l
}
goto a
N:z= -32
aU=ar
ay=av
az=au
aA=at
aB=aT
aC=aw
W:if z==0{aY=16
ar=aU
as=as+32
at=aA
aT=aB
au=au+aY
av=av+aY
aw=l6+aw
ax=ax+1
goto M
}
A=z+as
bz= *_i32(a,uint32(A+32))
bA= *_i32(a,uint32(A- -64))
bB= *_i32(a,uint32(A+96))
bC= *_i32(a,uint32(A+128))
bD=int32(*_u8(a,uint32(aC)))
aV=(bz*by+bA*bx+bB*bw+bC*bv+65536)>>17-bD<<3
bE=int32(*_i16(a,uint32(ay)))
bF=int32(*_i16(a,uint32(az)))
aW=2
aX=aV*bF+aB
z=z+4
aU=aX
ay=ay+aW
az=az+aW
aA=aV*bE+aA
aB=aX
aC=aC+1
goto W
O:a9=a6
goto P
Q:ba=float64(-2)
goto R
S:bc=bb
goto T
U:bd=float64(-2)
goto V
x:ao=ao+l6
ap=ap+32
aq=aq+1
goto u
}
func Fn29370(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var aB,H,I,aC,aD,aE,aF,aG,b,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,J,aR,aS,aT,K,aU,aV,aW,aX,L,o,p,q int32
var aY,r,aZ,a0,a1,s,a2,N,a3,t,a4,O,a5,a6,a7,a8 int32
var a9,ba,P,u,v,w,bb,x,bc,g,y,bd,Q,R,S,T int32
var be,U,V,bf,bg,bh,bi,h,bj,bk,z,W,bl,X,Y,bm int32
var bn,Z,aa,bo,bp,A,ab,bq,ac,ad,br,bs,ae,af,bt,bu int32
var B,bv,bw,C,ag,ah,ai,aj,bx,ak,al,by,bz,bA,bB,bC int32
var am,bD,D,bE,bF,bG,bH,bI,d,bJ,E,an,bK,bL,ao,ap int32
var aq,ar,bM,bN,bO,bP,bQ,bR,e,as,F,bS,at,au,av,aw int32
var bT,ax,ay,bU,c,i,bV,bW,az,j,k,aA,f,bX,bY,G int32
var l,n,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,b9 int64
aB=l8
H=0
I= *_i32(a,uint32(l0)+uint32(_consts[173]))
aC= *_i32(a,uint32(I)+100)
aD= *_i32(a,uint32(I)+96)
Fn29348(m,l0,l1,l2,l4,l5,l7)
a=m.M
aE= *_i32(a,uint32(l2)+uint32(_consts[193]))
Fn29354(m,l0,l2,l4,l5,l7,H,H)
a=m.M
aF=m.ExcPending
if aF!=0{goto d
}
aG= *_i32(a,uint32(l2)+uint32(_consts[12]))
b= *_i32(a,uint32(aG))
*_u8(a,uint32(b)+1)=uint8(aB)
Fn27576(m,l0,l2,l9,l4,l5,l7,l6)
a=m.M
aH=m.ExcPending
if aH!=0{goto d
}
if l6==0{goto o
}
Fn29356(m,l0,l1,l2,l3,1,l7)
a=m.M
a0=m.ExcPending
if a0!=0{goto d
}
a:c= *_i32(a,uint32(l2)+uint32(_consts[194]))
i=l2+11376
bV= *_i32(a,uint32(l2)+uint32(_consts[12]))
bW= *_i32(a,uint32(bV))
az=bW+16
j=int32(*_i8(a,uint32(az)))
k=int32(*_i8(a,uint32(az)+1))
if k<=0{G=j
goto g
}
aA=5
if base.B2i32(j<aA)&base.B2i32(uint32(aA)<=uint32(k))!=0{goto l
}
f=0
p:if f==9{goto l
}
bX=int32(*_u8(a,uint32(f)+uint32(_consts[195])))
if bX==j&255{goto q
}
m:f=f+1
goto p
d:return
e:a1=int32(*_i8(a,uint32(b)+17))
if 0<a1{goto r
}
s:a3= *_i32(a,uint32(l0)+uint32(_consts[196]))
if a3==0{goto b
}
t= *_i32(a,uint32(l0)+uint32(_consts[173]))
a4= *_i32(a,uint32(t)+32)
O=(a4-1)&(l4|l5)
a5=int32(*_u8(a,uint32(t)+28))
if a5==l7{goto t
}
if O!=0{goto b
}
u:a7= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l2)+uint32(_consts[197]))=a7
a8= *_i32(a,uint32(l0)+uint32(_consts[198]))
if a8==0{goto b
}
a9= *_i32(a,uint32(l0)+uint32(_consts[199]))
if a9!=0{goto v
}
bc=int32(*_u8(a,uint32(b)+150))
*_u8(a,uint32(l2)+uint32(_consts[200]))=uint8(bc)
b:g=l0+243744
y=int32(*_u16(a,uint32(b)+155))
if y&64!=0{goto w
}
bg=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if bg!=0{goto x
}
y:if y&128==0{goto z
}
A: *_i64(a,uint32(l2)+uint32(_consts[201]))=0
h=l2+6986
bj=int32(*_u8(a,uint32(l2)+uint32(_consts[202])))
bk=int32(*_u8(a,uint32(l2)+uint32(_consts[16])))
if bk!=1{goto h
}
z= *_i32(a,uint32(l2)+uint32(_consts[203]))
W=int32(*_i8(a,uint32(z)+16))
bl=int32(*_u8(a,uint32(z)+155))
X=0
if base.B2i32(bl&128==X)&base.B2i32(W<=X)!=0{goto h
}
Y=h+W
bm=int32(*_u8(a,uint32(Y)))
bn=bm+1
*_u8(a,uint32(Y))=uint8(bn)
Z=int32(*_i8(a,uint32(z)+17))
if Z<=0{goto h
}
aa=Z+h
bo=int32(*_u8(a,uint32(aa)))
bp=bo+1
*_u8(a,uint32(aa))=uint8(bp)
h:if bj&1==0{goto i
}
A= *_i32(a,uint32(l2)+uint32(_consts[204]))
ab=int32(*_i8(a,uint32(A)+16))
bq=int32(*_u8(a,uint32(A)+155))
ac=0
if base.B2i32(bq&128==ac)&base.B2i32(ab<=ac)!=0{goto i
}
ad=ab+h
br=int32(*_u8(a,uint32(ad)))
bs=br+1
*_u8(a,uint32(ad))=uint8(bs)
ae=int32(*_i8(a,uint32(A)+17))
if ae<=0{goto i
}
af=ae+h
bt=int32(*_u8(a,uint32(af)))
bu=bt+1
*_u8(a,uint32(af))=uint8(bu)
i:B=int32(*_i8(a,uint32(b)+17))
bv=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
if bv!=2{C=B
goto n
}
if B<=0{C=B
goto n
}
*_i32(a,uint32(l2)+uint32(_consts[205]))=1
bw=int32(*_u8(a,uint32(b)+17))
C=bw
n:ag=int32(*_i8(a,uint32(b)+16))
ah=base.I32_extend8_s(C)
ai=1
if ag<=ai{goto B
}
aj=ag
C:bx=Fn26805(m,g,aj)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[206]))=bx
ak=1
if ah<=ak{goto D
}
al=ah
E:by=Fn26805(m,g,al)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[207]))=by
j:bz=int32(*_u8(a,uint32(l1)+uint32(_consts[208])))
if bz!=0{goto F
}
G:bA= *_i32(a,uint32(l0)+uint32(_consts[209]))
if uint32(bA-2147483647)<=2147483649{goto H
}
I:am=int32(*_u16(a,uint32(b)+155))
if am&128==0{goto J
}
D=1
K:bE=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if bE!=0{goto L
}
if D==0{goto a
}
M:bG=int32(*_u8(a,uint32(l0)+uint32(_consts[182])))
if bG==1{goto N
}
F=0
O:bS=int32(*_u8(a,uint32(b)+17))
if bS==0{goto a
}
if F==0{goto a
}
at=int32(*_u8(a,uint32(b)+24))
au=1
av=2
aw=l2+l7<<3+base.B2i32(at==au)<<(uint(av)%32)
bT= *_i32(a,uint32(aw)+uint32(_consts[210]))
*_i32(a,uint32(aw)+uint32(_consts[210]))=bT+au
if F!=av{goto a
}
ax=2
ay=l2+base.B2i32(at==ax)<<(uint(ax)%32)
bU= *_i32(a,uint32(ay)+uint32(_consts[211]))
*_i32(a,uint32(ay)+uint32(_consts[211]))=bU+1
goto a
o:aI= *_i32(a,uint32(l2)+uint32(_consts[194]))
aJ= *_i32(a,uint32(l2)+uint32(_consts[212]))
*_i32(a,uint32(aI)+78)=aJ
Fn29356(m,l0,l1,l2,l3,0,l7)
a=m.M
aK=m.ExcPending
if aK!=0{goto d
}
aL=int32(*_u16(a,uint32(l2)+uint32(_consts[212])))
aM=int32(*_u8(a,uint32(l7)+uint32(_consts[213])))
aN=int32(*_u8(a,uint32(l7)+uint32(_consts[214])))
aO=aL+aM*aN
*_u16(a,uint32(l2)+uint32(_consts[212]))=uint16(aO)
aP=int32(*_u8(a,uint32(l2)+236))
if aP==1{goto P
}
Q:K= *_i32(a,uint32(l0)+uint32(_consts[173]))
aU=int32(*_u8(a,uint32(K)+28))
if l7!=aU{goto e
}
aV=int32(*_u8(a,uint32(b)+132))
if aV!=1{goto e
}
aW= *_i32(a,uint32(l0)+uint32(_consts[198]))
if aW==0{goto e
}
aX=int32(*_u8(a,uint32(K)+77))
if aX!=0{goto R
}
L=4
S:o=L
p=b+151
q=l2+7085
T:if o!=0{goto U
}
aZ=int32(*_u8(a,uint32(l2)+uint32(_consts[200])))
*_u8(a,uint32(b)+150)=uint8(aZ)
goto e
P:aQ=int32(*_u16(a,uint32(l2)+uint32(_consts[215])))
J=int32(*_u8(a,uint32(l7<<2+24791040+aD<<1+aC)))
aR=int32(*_u8(a,uint32(J)+uint32(_consts[213])))
aS=int32(*_u8(a,uint32(J)+uint32(_consts[214])))
aT=aQ+aR*aS
*_u16(a,uint32(l2)+uint32(_consts[215]))=uint16(aT)
goto Q
R:L=2
goto S
U:aY=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(p))=uint8(aY)
r=1
o=o-r
p=p+r
q=q+r
goto T
r:s=int32(*_u16(a,uint32(b)+155))
if s&512!=0{goto V
}
W:N=s&65279
X: *_u16(a,uint32(b)+155)=uint16(N)
goto s
Y:N=s|256
goto X
V:a2=int32(*_u8(a,uint32(b)+75))
if a2!=0{goto Y
}
goto W
t:if O!=0{goto b
}
a6=int32(*_u8(a,uint32(b)+132))
if a6==0{goto u
}
goto b
v:ba=int32(*_u8(a,uint32(t)+77))
if ba!=0{goto Z
}
P=4
aa:u=P
v=l2+7085
w=b+151
ab:if u==0{goto b
}
bb=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(bb)
x=1
u=u-x
v=v+x
w=w+x
goto ab
Z:P=2
goto aa
w: *_i32(a,uint32(l2)+uint32(_consts[216]))=1
bd=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
if bd==2{goto ac
}
ad:Q=int32(*_i8(a,uint32(b)+16))
R=int32(*_i8(a,uint32(b)+17))
S=1
if Q<=S{goto ae
}
T=Q
af:be=Fn26805(m,g,T)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[206]))=be
U=1
if R<=U{goto ag
}
V=R
ah:bf=Fn26805(m,g,V)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[207]))=bf
goto j
ac: *_i32(a,uint32(l2)+uint32(_consts[205]))=1
goto ad
ae:T=S
goto af
ag:V=U
goto ah
x:bh=int32(*_u8(a,uint32(l0+y&7<<2)+uint32(_consts[217])))
if bh&32!=0{goto j
}
goto y
z:bi=int32(*_i8(a,uint32(b)+16))
if bi<=0{goto j
}
goto A
B:aj=ai
goto C
D:al=ak
goto E
F:Fn29377(m,g,l2)
a=m.M
goto G
H:bB=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
if bB!=1{goto a
}
bC= *_i32(a,uint32(l0)+uint32(_consts[218]))
if bC<=0{goto a
}
goto I
J:bD=int32(*_i8(a,uint32(b)+16))
D=base.B2i32(0<bD)
goto K
L:bF=int32(*_u8(a,uint32(l0+am&7<<2)+uint32(_consts[217])))
if base.B2i32(bF&32==0)&D!=0{goto M
}
goto a
N:bH= *_i32(a,uint32(l2)+uint32(_consts[219]))
bI=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
d=0
bJ=int32(*_u8(a,uint32(b)+26))
if bJ==d{e=d
goto c
}
E=int32(*_u8(a,uint32(b)))
an= *_i32(a,uint32(l2)+uint32(_consts[220]))
if an!=0{goto k
}
bK=int32(*_i8(a,uint32(b)+16))
bL=int32(*_u8(a,uint32(bH+bK*36)+32))
if uint32(bL)<2{goto k
}
ao=int32(*_u8(a,uint32(b)+2))
if base.B2i32(ao!=15)&base.B2i32(ao!=23)!=0{goto k
}
ap=int32(*_u8(a,uint32(E)+uint32(_consts[214])))
aq=int32(*_u8(a,uint32(E)+uint32(_consts[213])))
if uint32(ap)<uint32(aq){goto ai
}
ar=aq
aj:if 7<uint32(ar){e=d
goto c
}
k:bM=Fn29381(m,E)
a=m.M
if bM==0{e=d
goto c
}
bN=int32(*_u8(a,uint32(b)+2))
if uint32((bN-25)&255)<244{e=d
goto c
}
bO=int32(*_i8(a,uint32(b)+17))
if 0<=bO{e=d
goto c
}
if an!=0{goto f
}
if bI==0{goto f
}
bP=int32(*_u8(a,uint32(b)+25))
if bP==0{goto f
}
bQ= *_i32(a,uint32(l2)+uint32(_consts[206]))
bR=Fn26782(m,bQ)
a=m.M
if bR!=0{goto f
}
as=2
ak:F=as
goto O
c:as=e
goto ak
ai:ar=ap
goto aj
f:e=1
goto c
al:l=base.I32_extend8_s(G)&255
n=i+l<<5
b1= *_i64(a,uint32(n)+24)
*_i64(a,uint32(c)+24)=b1
b2= *_i64(a,uint32(n)+16)
*_i64(a,uint32(c)+16)=b2
b3= *_i64(a,uint32(n)+8)
*_i64(a,uint32(c)+8)=b3
b4= *_i64(a,uint32(n))
*_i64(a,uint32(c))=b4
b5= *_i64(a,uint32(i+l<<3)+928)
*_i64(a,uint32(c)+32)=b5
bZ=int32(*_u16(a,uint32(i+l<<1)+1224))
*_u16(a,uint32(c)+76)=uint16(bZ)
b0=int32(*_u8(a,uint32(i+l)+1160))
*_u8(a,uint32(c)+40)=uint8(b0)
b6= *_i64(a,uint32(l2)+uint32(_consts[221]))
*_i64(a,uint32(c)+44)=b6
b7= *_i64(a,uint32(l2)+uint32(_consts[222]))
*_i64(a,uint32(c)+52)=b7
b8= *_i64(a,uint32(l2)+uint32(_consts[223]))
*_i64(a,uint32(c)+60)=b8
b9= *_i64(a,uint32(l2)+uint32(_consts[224]))
*_i64(a,uint32(c)+68)=b9
*_i32(a,uint32(l2)+uint32(_consts[193]))=aE
return
g:goto al
l:G=k<<2+j-13
goto g
am:G=f+20
goto g
q:bY=int32(*_u8(a,uint32(f)+uint32(_consts[225])))
if bY==k&255{goto am
}
goto m
goto m
}
func Fn30051(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ar,c,as,at,au,f,av,aw,e,ax,ay,F,s,az,aA,G int32
var t,aB,aC,H,u,aD,aE,I,b,J,aF,g,h,K,L,N int32
var aG,O,P,aH,Q,d,aI,i,R,j,S,aJ,aK,aL,v,T int32
var w,U,aM,V,W,X,aN,k,Y,l,Z,aO,aP,aQ,x,aa int32
var y,ab,z,ac,ad,aR,aS,n,ae,o,af,aT,aU,aV,A,ag int32
var B,ah,aW,ai,aj,ak,p,al,q,am,aX,aY,aZ,C,an,D int32
var ao,E,ap,aq,a0,r,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk int32
ar=m.G0
c=ar-256
m.G0=c
as= *_i32(a,uint32(l0)+24)
at= *_i32(a,uint32(l0)+28)
au=int32(*_u8(a,uint32(at)))
f= *_i32(a,uint32(l0)+8)
av= *_i32(a,uint32(l0)+20)
aw=int32(*_u16(a,uint32(l3<<1)+uint32(_consts[226])))
e=av+aw
ax= *(*int32)(unsafe.Add(a,_consts[227]))
m.T0[ax].(func(*base.Module,int32,int32,int32))(m,f+16,e,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
F=e+128
s=c- -64
az= *(*int32)(unsafe.Add(a,_consts[227]))
m.T0[az].(func(*base.Module,int32,int32,int32))(m,f+144,F,s)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
G=e+8
t=c+128
aB= *(*int32)(unsafe.Add(a,_consts[227]))
m.T0[aB].(func(*base.Module,int32,int32,int32))(m,f+24,G,t)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
H=e+136
u=c+192
aD= *(*int32)(unsafe.Add(a,_consts[227]))
m.T0[aD].(func(*base.Module,int32,int32,int32))(m,f+152,H,u)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
I=as+int32(uint32(au)>>5)&3*744
b=I+408
J= *_i32(a,uint32(l0)+304)
if J!=0{goto b
}
c:r=I+856
a1= *(*int32)(unsafe.Add(a,_consts[228]))
a2=m.T0[a1].(func(*base.Module,int32,int32,int32)int32)(m,c,l1+584,r)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[228]))
a5=m.T0[a4].(func(*base.Module,int32,int32,int32)int32)(m,s,l1+648,r)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *(*int32)(unsafe.Add(a,_consts[228]))
a8=m.T0[a7].(func(*base.Module,int32,int32,int32)int32)(m,t,l1+712,r)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[228]))
bb=m.T0[ba].(func(*base.Module,int32,int32,int32)int32)(m,u,l1+776,r)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[229]))
m.T0[bd].(func(*base.Module,int32,int32,int32,int32))(m,e,c,l2,1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[229]))
m.T0[bf].(func(*base.Module,int32,int32,int32,int32))(m,F,s,l2+128,1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[229]))
m.T0[bh].(func(*base.Module,int32,int32,int32,int32))(m,G,t,l2+8,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *(*int32)(unsafe.Add(a,_consts[229]))
m.T0[bj].(func(*base.Module,int32,int32,int32,int32))(m,H,u,l2+136,1)
a=m.M
bk=m.ExcPending
if bk==0{m.G0=c+256
return a5<<18|a2<<16|a8<<20|bb<<22
}
a:return 0
b:aF= *_i32(a,uint32(l0))
g= *_i32(a,uint32(b)+576)
h=0
K=1
d:L=h<<1
N=l0+300+L
aG=int32(*_i8(a,uint32(N)))
O=3
P=L+(J+aF<<2)
aH=int32(*_i8(a,uint32(P)))
Q=7
d=c+h<<(uint(Q)%32)
aI=int32(*_u16(a,uint32(d)))
i=base.I32_extend16_s(int32(uint32(aG<<(uint(O)%32)+aH*Q)>>(uint(O)%32))+aI)
R=i>>31
j=i^R-R
if j<=g{goto e
}
S=0
aJ=int32(*_u16(a,uint32(b)+448))
aK= *_i32(a,uint32(b)+512)
aL=int32(*_u16(a,uint32(b)+480))
v=aJ*int32(uint32(aK+aL*j)>>17)
if i<S{goto f
}
T=v
g:w=j-v
U=T
h: *_u16(a,uint32(d))=uint16(U)
aM=int32(*_u16(a,uint32(d)+32))
V=0
if i<V{goto i
}
W=w
j:X=W>>1
aN=int32(*_i8(a,uint32(P)+1))
k=base.I32_extend16_s(aM+(X+int32(uint32(aN*7)>>3)))
Y=k>>31
l=k^Y-Y
if g<l{goto k
}
y=l
ab=0
l: *_u16(a,uint32(d)+32)=uint16(ab)
z=0
if k<z{goto m
}
ac=y
n:ad=ac>>1
aR=int32(*_u16(a,uint32(d)+64))
aS=int32(*_i8(a,uint32(N)+1))
n=base.I32_extend16_s(aR+(aS+int32(uint32(X*7)>>3)))
ae=n>>31
o=n^ae-ae
if o<=g{goto o
}
af=0
aT=int32(*_u16(a,uint32(b)+448))
aU= *_i32(a,uint32(b)+512)
aV=int32(*_u16(a,uint32(b)+480))
A=aT*int32(uint32(aU+aV*o)>>17)
if n<af{goto p
}
ag=A
q:B=o-A
ah=ag
r: *_u16(a,uint32(d)+64)=uint16(ah)
aW=int32(*_u16(a,uint32(d)+96))
ai=0
if n<ai{goto s
}
aj=B
t:ak=aj>>1
p=base.I32_extend16_s(aW+(ak+int32(uint32(ad*7)>>3)))
al=p>>31
q=p^al-al
if g<q{goto u
}
D=q
ao=z
v: *_u16(a,uint32(d)+96)=uint16(ao)
E=l1+868+h*3
*_u8(a,uint32(E)+1)=uint8(ak)
*_u8(a,uint32(E))=uint8(ad)
ap=0
if p<ap{goto w
}
aq=D
x:a0=int32(uint32(aq)>>1)
*_u8(a,uint32(E)+2)=uint8(a0)
if K!=0{h=1
K=0
goto d
}
goto c
e:w=j
U=0
goto h
f:T=S-v
goto g
i:W=V-w
goto j
k:Z=0
aO=int32(*_u16(a,uint32(b)+448))
aP= *_i32(a,uint32(b)+512)
aQ=int32(*_u16(a,uint32(b)+480))
x=aO*int32(uint32(aP+aQ*l)>>17)
if k<Z{goto y
}
aa=x
z:y=l-x
ab=aa
goto l
y:aa=Z-x
goto z
m:ac=z-y
goto n
o:B=o
ah=0
goto r
p:ag=af-A
goto q
s:aj=ai-B
goto t
u:am=0
aX=int32(*_u16(a,uint32(b)+448))
aY= *_i32(a,uint32(b)+512)
aZ=int32(*_u16(a,uint32(b)+480))
C=aX*int32(uint32(aY+aZ*q)>>17)
if p<am{goto A
}
an=C
B:D=q-C
ao=an
goto v
A:an=am-C
goto B
w:aq=ap-D
goto x
}
func Fn30274(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,c,l,b,n,o,p,q,r,s,t,u,d,v,w,x int32
var y,z,A,B,C,D,e,E,F,G,H,I,J,K,L,N int32
var f,O,P,Q,R,S,T,U,V,W,g,X,Y,Z,aa,ab int32
var ac,ad,ae,af,h,ag,ah,ai,aj,ak,al,am,an,ao,i,ap int32
var aq,ar,as,at,au,av,aw,ax,j,ay,az,aA,aB,aC,aD,aE int32
var aF int32
k= *_i32(a,uint32(l0))
c=k+l1
l=int32(*_u8(a,uint32(c)))
b=128
*_f32(a,uint32(l2))=base.F32_convert_i32_s(l-b)
n=int32(*_u8(a,uint32(c)+1))
*_f32(a,uint32(l2)+4)=base.F32_convert_i32_s(n-b)
o=int32(*_u8(a,uint32(c)+2))
*_f32(a,uint32(l2)+8)=base.F32_convert_i32_s(o-b)
p=int32(*_u8(a,uint32(c)+3))
*_f32(a,uint32(l2)+12)=base.F32_convert_i32_s(p-b)
q=int32(*_u8(a,uint32(c)+4))
*_f32(a,uint32(l2)+16)=base.F32_convert_i32_s(q-b)
r=int32(*_u8(a,uint32(c)+5))
*_f32(a,uint32(l2)+20)=base.F32_convert_i32_s(r-b)
s=int32(*_u8(a,uint32(c)+6))
*_f32(a,uint32(l2)+24)=base.F32_convert_i32_s(s-b)
t=int32(*_u8(a,uint32(c)+7))
*_f32(a,uint32(l2)+28)=base.F32_convert_i32_s(t-b)
u= *_i32(a,uint32(l0)+4)
d=u+l1
v=int32(*_u8(a,uint32(d)))
*_f32(a,uint32(l2)+32)=base.F32_convert_i32_s(v-b)
w=int32(*_u8(a,uint32(d)+1))
*_f32(a,uint32(l2)+36)=base.F32_convert_i32_s(w-b)
x=int32(*_u8(a,uint32(d)+2))
*_f32(a,uint32(l2)+40)=base.F32_convert_i32_s(x-b)
y=int32(*_u8(a,uint32(d)+3))
*_f32(a,uint32(l2)+44)=base.F32_convert_i32_s(y-b)
z=int32(*_u8(a,uint32(d)+4))
*_f32(a,uint32(l2)+48)=base.F32_convert_i32_s(z-b)
A=int32(*_u8(a,uint32(d)+5))
*_f32(a,uint32(l2)+52)=base.F32_convert_i32_s(A-b)
B=int32(*_u8(a,uint32(d)+6))
*_f32(a,uint32(l2)+56)=base.F32_convert_i32_s(B-b)
C=int32(*_u8(a,uint32(d)+7))
*_f32(a,uint32(l2)+60)=base.F32_convert_i32_s(C-b)
D= *_i32(a,uint32(l0)+8)
e=D+l1
E=int32(*_u8(a,uint32(e)))
*_f32(a,uint32(l2)+64)=base.F32_convert_i32_s(E-b)
F=int32(*_u8(a,uint32(e)+1))
*_f32(a,uint32(l2)+68)=base.F32_convert_i32_s(F-b)
G=int32(*_u8(a,uint32(e)+2))
*_f32(a,uint32(l2)+72)=base.F32_convert_i32_s(G-b)
H=int32(*_u8(a,uint32(e)+3))
*_f32(a,uint32(l2)+76)=base.F32_convert_i32_s(H-b)
I=int32(*_u8(a,uint32(e)+4))
*_f32(a,uint32(l2)+80)=base.F32_convert_i32_s(I-b)
J=int32(*_u8(a,uint32(e)+5))
*_f32(a,uint32(l2)+84)=base.F32_convert_i32_s(J-b)
K=int32(*_u8(a,uint32(e)+6))
*_f32(a,uint32(l2)+88)=base.F32_convert_i32_s(K-b)
L=int32(*_u8(a,uint32(e)+7))
*_f32(a,uint32(l2)+92)=base.F32_convert_i32_s(L-b)
N= *_i32(a,uint32(l0)+12)
f=N+l1
O=int32(*_u8(a,uint32(f)))
*_f32(a,uint32(l2)+96)=base.F32_convert_i32_s(O-b)
P=int32(*_u8(a,uint32(f)+1))
*_f32(a,uint32(l2)+100)=base.F32_convert_i32_s(P-b)
Q=int32(*_u8(a,uint32(f)+2))
*_f32(a,uint32(l2)+104)=base.F32_convert_i32_s(Q-b)
R=int32(*_u8(a,uint32(f)+3))
*_f32(a,uint32(l2)+108)=base.F32_convert_i32_s(R-b)
S=int32(*_u8(a,uint32(f)+4))
*_f32(a,uint32(l2)+112)=base.F32_convert_i32_s(S-b)
T=int32(*_u8(a,uint32(f)+5))
*_f32(a,uint32(l2)+116)=base.F32_convert_i32_s(T-b)
U=int32(*_u8(a,uint32(f)+6))
*_f32(a,uint32(l2)+120)=base.F32_convert_i32_s(U-b)
V=int32(*_u8(a,uint32(f)+7))
*_f32(a,uint32(l2)+124)=base.F32_convert_i32_s(V-b)
W= *_i32(a,uint32(l0)+16)
g=W+l1
X=int32(*_u8(a,uint32(g)))
*_f32(a,uint32(l2)+128)=base.F32_convert_i32_s(X-b)
Y=int32(*_u8(a,uint32(g)+1))
*_f32(a,uint32(l2)+132)=base.F32_convert_i32_s(Y-b)
Z=int32(*_u8(a,uint32(g)+2))
*_f32(a,uint32(l2)+136)=base.F32_convert_i32_s(Z-b)
aa=int32(*_u8(a,uint32(g)+3))
*_f32(a,uint32(l2)+140)=base.F32_convert_i32_s(aa-b)
ab=int32(*_u8(a,uint32(g)+4))
*_f32(a,uint32(l2)+144)=base.F32_convert_i32_s(ab-b)
ac=int32(*_u8(a,uint32(g)+5))
*_f32(a,uint32(l2)+148)=base.F32_convert_i32_s(ac-b)
ad=int32(*_u8(a,uint32(g)+6))
*_f32(a,uint32(l2)+152)=base.F32_convert_i32_s(ad-b)
ae=int32(*_u8(a,uint32(g)+7))
*_f32(a,uint32(l2)+156)=base.F32_convert_i32_s(ae-b)
af= *_i32(a,uint32(l0)+20)
h=af+l1
ag=int32(*_u8(a,uint32(h)))
*_f32(a,uint32(l2)+160)=base.F32_convert_i32_s(ag-b)
ah=int32(*_u8(a,uint32(h)+1))
*_f32(a,uint32(l2)+164)=base.F32_convert_i32_s(ah-b)
ai=int32(*_u8(a,uint32(h)+2))
*_f32(a,uint32(l2)+168)=base.F32_convert_i32_s(ai-b)
aj=int32(*_u8(a,uint32(h)+3))
*_f32(a,uint32(l2)+172)=base.F32_convert_i32_s(aj-b)
ak=int32(*_u8(a,uint32(h)+4))
*_f32(a,uint32(l2)+176)=base.F32_convert_i32_s(ak-b)
al=int32(*_u8(a,uint32(h)+5))
*_f32(a,uint32(l2)+180)=base.F32_convert_i32_s(al-b)
am=int32(*_u8(a,uint32(h)+6))
*_f32(a,uint32(l2)+184)=base.F32_convert_i32_s(am-b)
an=int32(*_u8(a,uint32(h)+7))
*_f32(a,uint32(l2)+188)=base.F32_convert_i32_s(an-b)
ao= *_i32(a,uint32(l0)+24)
i=ao+l1
ap=int32(*_u8(a,uint32(i)))
*_f32(a,uint32(l2)+192)=base.F32_convert_i32_s(ap-b)
aq=int32(*_u8(a,uint32(i)+1))
*_f32(a,uint32(l2)+196)=base.F32_convert_i32_s(aq-b)
ar=int32(*_u8(a,uint32(i)+2))
*_f32(a,uint32(l2)+200)=base.F32_convert_i32_s(ar-b)
as=int32(*_u8(a,uint32(i)+3))
*_f32(a,uint32(l2)+204)=base.F32_convert_i32_s(as-b)
at=int32(*_u8(a,uint32(i)+4))
*_f32(a,uint32(l2)+208)=base.F32_convert_i32_s(at-b)
au=int32(*_u8(a,uint32(i)+5))
*_f32(a,uint32(l2)+212)=base.F32_convert_i32_s(au-b)
av=int32(*_u8(a,uint32(i)+6))
*_f32(a,uint32(l2)+216)=base.F32_convert_i32_s(av-b)
aw=int32(*_u8(a,uint32(i)+7))
*_f32(a,uint32(l2)+220)=base.F32_convert_i32_s(aw-b)
ax= *_i32(a,uint32(l0)+28)
j=ax+l1
ay=int32(*_u8(a,uint32(j)))
*_f32(a,uint32(l2)+224)=base.F32_convert_i32_s(ay-b)
az=int32(*_u8(a,uint32(j)+1))
*_f32(a,uint32(l2)+228)=base.F32_convert_i32_s(az-b)
aA=int32(*_u8(a,uint32(j)+2))
*_f32(a,uint32(l2)+232)=base.F32_convert_i32_s(aA-b)
aB=int32(*_u8(a,uint32(j)+3))
*_f32(a,uint32(l2)+236)=base.F32_convert_i32_s(aB-b)
aC=int32(*_u8(a,uint32(j)+4))
*_f32(a,uint32(l2)+240)=base.F32_convert_i32_s(aC-b)
aD=int32(*_u8(a,uint32(j)+5))
*_f32(a,uint32(l2)+244)=base.F32_convert_i32_s(aD-b)
aE=int32(*_u8(a,uint32(j)+6))
*_f32(a,uint32(l2)+248)=base.F32_convert_i32_s(aE-b)
aF=int32(*_u8(a,uint32(j)+7))
*_f32(a,uint32(l2)+252)=base.F32_convert_i32_s(aF-b)
return
}
func Fn30399(m*base.Module,l0 int32)int32{a:=m.M
var ag,ah,ai,c,aj,ak,al,u,am,an,ao,e,ap,aq,ar,as int32
var at,au,av,aw,v,j,ax,w,ay,az,aA,aB,aC,aD,x,aE int32
var aF,y,aG,z,A,aH,aI,aJ,k,B,aK,aL,aM,aN,aO,l int32
var f,aP,C,d,D,E,F,G,H,I,J,K,aQ,aR,aS,aT int32
var aU,aV,aW,n,g,o,p,q,h,r,L,N,O,i,aX,b int32
var s,P,Q,R,aY,aZ,a0,S,a1,T,a2,a3,a4,U,a5,a6 int32
var V,W,a7,X,a8,a9,Y,ba,bb,bc,Z,bd,aa,ab,be,bf int32
var ac,ad,bg,ae,bh,bi,bj,bk,af,bl,t,bm int32
ag=m.G0
ah=m.G4
if ag-ah<65536{goto f
}
ai=m.G0
m.G0=ai-32
c= *_i32(a,uint32(l0)+436)
aj= *_i32(a,uint32(c)+20)
if aj!=0{goto b
}
ak= *_i32(a,uint32(l0)+440)
al= *_i32(a,uint32(ak)+4)
u=m.T0[al].(func(*base.Module,int32)int32)(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
switch u-1{case 0:goto g
case 1:goto h
default:z=u
}
i:t=z
d:bm=m.G0
m.G0=bm+32
return t
f:base.Wasm_trap_unreachable()
for{}
c:k= *_i32(a,uint32(l0)+36)
if 11<=k{goto j
}
l=k
k:if e!=0{goto l
}
f=8
m: *_i64(a,uint32(l0)+308)=4294967297
if l<=0{goto n
}
aP= *_i32(a,uint32(l0)+216)
C=1
d=aP+12
D=C
E=l
F=C
G=0
o:H=d-4
I= *_i32(a,uint32(H))
if 4294967292<=uint32(I-5){goto p
}
q:K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+20)=18
aQ= *_i32(a,uint32(K))
m.T0[aQ].(func(*base.Module,int32))(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0)+36)
aT= *_i32(a,uint32(d))
aU= *_i32(a,uint32(l0)+312)
aV= *_i32(a,uint32(H))
aW= *_i32(a,uint32(l0)+308)
n=aU
g=aS
o=aW
p=aT
q=aV
r:if p<n{goto s
}
h=p
t: *_i32(a,uint32(l0)+312)=h
if q<o{goto u
}
r=q
v: *_i32(a,uint32(l0)+308)=r
L=G+1
if L<g{d=d+84
D=h
E=g
F=r
G=L
goto o
}
*_i32(a,uint32(l0)+316)=f
if 0<g{goto w
}
N=h
x:if e!=0{goto y
}
O=3
z:ac=N
ad=O
A:bg= *_i32(a,uint32(l0)+32)
ae=ac<<(uint(ad)%32)
bh=base.I32_div_s(int32(int64(bg)+int64(ae))-1,ae)
*_i32(a,uint32(l0)+320)=bh
bi= *_i32(a,uint32(l0)+328)
bj= *_i32(a,uint32(l0)+36)
if bj<=bi{goto B
}
af=1
C: *_i32(a,uint32(c)+24)=0
bl= *_i32(a,uint32(l0)+436)
*_i32(a,uint32(bl)+16)=af
t=1
goto d
e:A= *_i32(a,uint32(l0))
*_i32(a,uint32(A)+24)=j
*_i32(a,uint32(A)+20)=15
aH= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(aH))
m.T0[aI].(func(*base.Module,int32))(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto c
D:switch j-8{case 0,4:goto c
default:goto e
}
b:z=2
goto i
h: *_i32(a,uint32(c)+20)=1
aB= *_i32(a,uint32(c)+24)
if aB!=0{goto E
}
y= *_i32(a,uint32(l0)+144)
aG= *_i32(a,uint32(l0)+152)
if aG<=y{goto b
}
*_i32(a,uint32(l0)+152)=y
goto b
g:an= *_i32(a,uint32(c)+24)
if an!=0{goto F
}
ax= *_i32(a,uint32(c)+16)
if ax==0{goto G
}
H:Fn30397(m,l0)
a=m.M
aA=m.ExcPending
if aA==0{t=1
goto d
}
a:return 0
F:ao= *_i32(a,uint32(l0)+420)
e= *_i32(a,uint32(ao)+12)
ap= *_i32(a,uint32(l0)+32)
if ap<=65500{goto I
}
J:ar= *_i32(a,uint32(l0))
*_i64(a,uint32(ar)+20)=281320357888041
as= *_i32(a,uint32(l0))
at= *_i32(a,uint32(as))
m.T0[at].(func(*base.Module,int32))(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0)+420)
aw= *_i32(a,uint32(av)+12)
v=aw
K:j= *_i32(a,uint32(l0)+212)
if v==0{goto D
}
if 4294967281<=uint32(j-17){goto c
}
goto e
I:aq= *_i32(a,uint32(l0)+28)
if aq<65501{v=e
goto K
}
goto J
G:w= *_i32(a,uint32(l0))
*_i32(a,uint32(w)+20)=35
ay= *_i32(a,uint32(w))
m.T0[ay].(func(*base.Module,int32))(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto H
E:aC= *_i32(a,uint32(l0)+440)
aD= *_i32(a,uint32(aC)+16)
if aD==0{goto b
}
x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+20)=59
aE= *_i32(a,uint32(x))
m.T0[aE].(func(*base.Module,int32))(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
j:B= *_i32(a,uint32(l0))
*_i32(a,uint32(B)+24)=k
*_i32(a,uint32(B)+20)=26
aK= *_i32(a,uint32(l0))
*_i32(a,uint32(aK)+28)=10
aL= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(aL))
m.T0[aM].(func(*base.Module,int32))(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+36)
l=aO
goto k
l:f=1
goto m
w:if e!=0{goto L
}
i=3
M:aX= *_i32(a,uint32(l0)+216)
b=aX
s=64
P=0
N: *_i32(a,uint32(b+36))=f
Q=b+28
R=b+8
aY= *_i32(a,uint32(R))
aZ= *_i32(a,uint32(l0)+28)
a0= *_i32(a,uint32(l0)+308)
S=a0<<(uint(i)%32)
a1=base.I32_div_s(int32(int64(aY*aZ)+int64(S))-1,S)
*_i32(a,uint32(Q))=a1
T=b+12
a2= *_i32(a,uint32(T))
a3= *_i32(a,uint32(l0)+32)
a4= *_i32(a,uint32(l0)+312)
U=a4<<(uint(i)%32)
a5=base.I32_div_s(int32(int64(a2*a3)+int64(U))-1,U)
*_i32(a,uint32(b+32))=a5
a6= *_i32(a,uint32(l0)+420)
V=a6+s
W=40
*_i32(a,uint32(V-W))=0
a7= *_i32(a,uint32(Q))
X=1
*_i32(a,uint32(V))=a7-X
a8= *_i32(a,uint32(R))
a9= *_i32(a,uint32(l0)+28)
Y= *_i32(a,uint32(l0)+308)
ba=base.I32_div_s(a8*a9+Y-X,Y)
*_i32(a,uint32(b+W))=ba
bb= *_i32(a,uint32(T))
bc= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(l0)+312)
bd=base.I32_div_s(bb*bc+Z-1,Z)
*_i32(a,uint32(b+76))=0
aa=1
*_i32(a,uint32(b+48))=aa
*_i32(a,uint32(b+44))=bd
ab=P+aa
be= *_i32(a,uint32(l0)+36)
if ab<be{b=b+84
s=s+4
P=ab
goto N
}
bf= *_i32(a,uint32(l0)+312)
ac=bf
ad=i
goto A
n: *_i32(a,uint32(l0)+316)=f
N=1
goto x
p:J= *_i32(a,uint32(d))
if 4294967291<uint32(J-5){n=D
g=E
o=F
p=J
q=I
goto r
}
goto q
s:h=n
goto t
u:r=o
goto v
y:O=0
goto z
L:i=0
goto M
B:bk= *_i32(a,uint32(l0)+220)
af=base.B2i32(bk!=0)
goto C
}
func Fn31351(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,d,S,aL,l,T,U,x,n,aM,f,V,aN,aO,aP,aQ int32
var aR,e,aS,aT,y,z,o,aU,W,X,A,g,Y,B,C,Z int32
var s,aa,ab,ac,aV,aW,ad,ae,af,ag,ah,ai,D,aj,c,ak int32
var al,aX,aY,t,p,aZ,a0,a1,a2,a3,a4,am,an,E,a5,a6 int32
var h,F,ao,a7,ap,a8,i,aq,G,ar,as,at,au,a9,ba,H int32
var j,av,u,bb,bc,bd,be,I,J,K,aw,ax,ay,az,L,k int32
var N,q,aA,O,aB,aC,v,w,aD,aE,bf,aF,aG,r,aH,aI int32
var bg,aJ,aK,b int32
var P,Q int64
R=0
*_i32(a,uint32(l2))=R
d=l0+884
S= *_i32(a,uint32(l0)+88)
aL=int32(*_u8(a,uint32(l0)+904))
if aL==R{goto g
}
h:h=6
if l1==0{b=h
goto a
}
if S==0{b=h
goto a
}
F= *_i32(a,uint32(l0)+900)
ao=Fn37997(m,l1)
a=m.M
if ao==0{b=h
goto a
}
if F==0{b=h
goto a
}
a7= *_i32(a,uint32(d))
ap=a7+8
a8=int32(*_u16(a,uint32(S)+14))
i=ap
aq=F
G=ap+F<<2
i:ar=int32(*_u8(a,uint32(i+3)))
as=int32(*_u8(a,uint32(i+2)))
at=8
au=ar|as<<(uint(at)%32)
a9=int32(*_u8(a,uint32(i+1)))
ba=int32(*_u8(a,uint32(i)))
if a8==a9|ba<<(uint(at)%32){goto j
}
aK=aq-1
if aK!=0{i=i+4
aq=aK
G=G+au*10
goto i
}
b=h
a:return b
g:P=0
*_i64(a,uint32(d))=P
*_i64(a,uint32(d)+8)=P
*_i64(a,uint32(d)+16)=P
l=8
T=int32(*_u16(a,uint32(l0)+152))
if T==0{b=l
goto a
}
U= *_i32(a,uint32(l0)+156)
x= *_i32(a,uint32(l0)+104)
n=U
k:aM= *_i32(a,uint32(n))
if aM==1111770656{goto l
}
m:V=n+16
if uint32(V)<uint32(U+T<<4){n=V
goto k
}
b=l
goto a
n:aN= *_i32(a,uint32(n+8))
aO=Fn30803(m,x,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto d
}
if uint32(f)<8{b=l
goto a
}
if aO!=0{b=l
goto a
}
aQ=Fn30818(m,x,f,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto d
}
if aQ!=0{b=l
goto a
}
e= *_i32(a,uint32(l0)+884)
*_i32(a,uint32(l0)+888)=e+f
aS=int32(*_u8(a,uint32(e)+1))
aT=int32(*_u8(a,uint32(e)))
if aS|aT<<8!=1{goto c
}
y= *_i32(a,uint32(e)+4)
z=8
o=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(z)%32))^base.I32_rotr(y,z)
if uint32(o)<uint32(z){goto c
}
aU=int32(*_u8(a,uint32(e)+2))
W=8
X=aU<<(uint(W)%32)
A=int32(*_u8(a,uint32(e)+3))
g=X|A
if uint32(int32(uint32(o-W)>>2))<uint32(g){goto c
}
if uint32(f)<=uint32(o){goto c
}
*_i32(a,uint32(l0)+900)=g
*_i32(a,uint32(l0)+896)=f-o
Y=e+o
*_i32(a,uint32(l0)+892)=Y
B=e+8
C=B+g<<2
if g==0{E=C
goto f
}
Z=A&3
if Z!=0{goto o
}
ai=B
D=C
aj=g
p:if uint32(A|X-1)<3{E=D
goto f
}
c=ai
ak=D
al=aj
q:aX=int32(*_u8(a,uint32(c+3)))
aY=int32(*_u8(a,uint32(c+2)))
t=8
p=10
aZ=int32(*_u8(a,uint32(c+7)))
a0=int32(*_u8(a,uint32(c+6)))
a1=int32(*_u8(a,uint32(c+11)))
a2=int32(*_u8(a,uint32(c+p)))
a3=int32(*_u8(a,uint32(c+15)))
a4=int32(*_u8(a,uint32(c+14)))
am=ak+(aX|aY<<(uint(t)%32))*p+(aZ|a0<<(uint(t)%32))*p+(a1|a2<<(uint(t)%32))*p+(a3|a4<<(uint(t)%32))*p
an=al-4
if an!=0{c=c+16
ak=am
al=an
goto q
}
E=am
f:if uint32(E)<=uint32(Y){goto r
}
c:Fn30820(m,x,d)
a=m.M
a5=m.ExcPending
if a5!=0{goto d
}
Q=0
*_i64(a,uint32(d)+16)=Q
*_i64(a,uint32(d)+8)=Q
*_i64(a,uint32(d))=Q
return 8
l:f= *_i32(a,uint32(n+12))
if f!=0{goto n
}
goto m
d:return 0
r:a6=1
*_u8(a,uint32(l0)+904)=uint8(a6)
goto h
o:s=B
aa=C
ab=g
ac=Z
s:aV=int32(*_u8(a,uint32(s+3)))
aW=int32(*_u8(a,uint32(s+2)))
ad=aa+(aV|aW<<8)*10
ae=1
af=ab-ae
ag=s+4
ah=ac-ae
if ah!=0{s=ag
aa=ad
ab=af
ac=ah
goto s
}
ai=ag
D=ad
aj=af
goto p
j:if au==0{b=h
goto a
}
H=0
t:j=H+G
av=int32(*_u8(a,uint32(j+5)))
if av&16==0{goto b
}
u= *_i32(a,uint32(l0)+896)
bb=int32(*_u8(a,uint32(j+3)))
bc=int32(*_u8(a,uint32(j+1)))
bd=int32(*_u8(a,uint32(j)))
be=int32(*_u8(a,uint32(j+2)))
I=bb|(bc<<16|bd<<24|be<<8)
if uint32(u)<=uint32(I){goto b
}
J=u-I
if uint32(J)<=uint32(ao){goto b
}
K= *_i32(a,uint32(j+6))
aw= *_i32(a,uint32(l0)+892)
ax=aw+I
if J==0{goto u
}
ay=int32(*_u8(a,uint32(l1)))
if ay==0{goto v
}
az=1
L=l1+az
k=ax
N=J-az
q=ay
w:aA=int32(*_u8(a,uint32(k)))
if q!=aA{v=k
w=q
goto e
}
if aA==0{v=k
w=q
goto e
}
if N==0{v=k
w=q
goto e
}
O=1
aB=k+O
aC=int32(*_u8(a,uint32(L)))
if aC!=0{L=L+O
k=aB
N=N-O
q=aC
goto w
}
v=aB
w=0
e:aD=v
aE=w
x:bf=int32(*_u8(a,uint32(aD)))
aF=aE-bf
y:if aF!=0{goto b
}
aG=8
r=int32(uint32((K^base.I32_rotr(K,int32(16)))&-16711936)>>(uint(aG)%32))^base.I32_rotr(K,aG)
switch av&15{case 0,1:goto z
case 2:goto A
case 3:goto B
default:}
b:aJ=H+10
if ar*10+as*2560!=aJ{H=aJ
goto t
}
b=6
goto a
u:aF=0
goto y
v:aD=ax
aE=0
goto x
B: *_i32(a,uint32(l2)+4)=r
*_i32(a,uint32(l2))=3
return 0
A: *_i32(a,uint32(l2)+4)=r
*_i32(a,uint32(l2))=2
return 0
z:if uint32(u)<=uint32(r){goto b
}
aH=r+aw
aI=0
bg=Fn37982(m,aH,aI,u-r)
a=m.M
if bg==aI{goto b
}
*_i32(a,uint32(l2)+4)=aH
*_i32(a,uint32(l2))=1
return 0
}
func Fn31395(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,T,c,U,B,r,e,s,f,V,W,C,X,Y,D,Z int32
var aa,ab,E,F,ac,ad,ae,g,t,G,af,H,I,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,u,as,J,at,au,v,av int32
var K,aw,ax,w,ay,L,az,aA,x,aB,N,aC,aD,y,aE,O int32
var aF,aG,z,aH,P,aI,aJ,A,aK,Q,aL,aM,R,aN,S,aO int32
var aP,aQ,aR,aS,aT,j,h,i,k,l,n,o,p,d,b int32
q=0
T=m.G0
c=T-16
m.G0=c
U=Fn37990(m,l1,8475002)
a=m.M
if U==q{goto g
}
ac=Fn37990(m,l1,8474987)
a=m.M
if ac==0{goto h
}
ae=Fn37990(m,l1,8504348)
a=m.M
if ae==0{goto i
}
ah=Fn37990(m,l1,8552139)
a=m.M
if ah==0{goto j
}
aO=Fn37990(m,l1,8853346)
a=m.M
if aO!=0{goto k
}
if l3!=0{goto l
}
aT=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(l0)+20)=uint8(aT)
d:b=0
a:m.G0=c+16
return b
g:B=6
if l3!=0{b=B
goto a
}
r= *_i32(a,uint32(l2))
e=25753100
s=25750984
f=2
m:V= *_i32(a,uint32(s)+8)
if r==V{goto n
}
o:C= *_i32(a,uint32(e-8))
X= *_i32(a,uint32(C)+8)
if r==X{goto p
}
q:D= *_i32(a,uint32(e-4))
Z= *_i32(a,uint32(D)+8)
if r==Z{goto r
}
s:ab= *_i32(a,uint32(e))
E=f+3
if E!=89{e=e+12
s=ab
f=E
goto m
}
b=B
goto a
e: *_i32(a,uint32(l0)+12)=F
goto d
t:F=f-2
goto e
u: *_i32(a,uint32(l0)+12)=f-1
goto d
n:W= *_i32(a,uint32(s)+16)
if W==10{goto t
}
goto o
p:Y= *_i32(a,uint32(C)+16)
if Y==10{goto u
}
goto q
r:aa= *_i32(a,uint32(D)+16)
if aa==10{F=f
goto e
}
goto s
h:if l3==0{ad= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+16)=ad
goto d
}
b=6
goto a
i:if l3!=0{goto v
}
g= *_i32(a,uint32(l2))
if g==0{goto w
}
t= *_i32(a,uint32(g)+116)
*_i32(a,uint32(c)+12)=t
if t==0{goto x
}
I=t
y:ag= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(I)+12)=ag
goto d
v:b=6
goto a
w:b=35
goto a
x:G=Fn31388(m,g,c+12,l0)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if G!=0{b=G
goto a
}
*_i32(a,uint32(g)+120)=20097
H= *_i32(a,uint32(c)+12)
*_i32(a,uint32(g)+116)=H
I=H
goto y
c:return 0
f:d=6
if j<0{b=d
goto a
}
if h<0{b=d
goto a
}
if i<0{b=d
goto a
}
if l<0{b=d
goto a
}
if p<0{b=d
goto a
}
if o<0{b=d
goto a
}
if n<0{b=d
goto a
}
if k<0{b=d
goto a
}
if h<j{b=d
goto a
}
if i<h{b=d
goto a
}
if l<i{b=d
goto a
}
if 500<p{b=d
goto a
}
if 500<uint32(o){b=d
goto a
}
if 500<uint32(n){b=d
goto a
}
if 500<uint32(k){b=d
goto a
}
*_i32(a,uint32(l0)+52)=k
*_i32(a,uint32(l0)+48)=l
*_i32(a,uint32(l0)+44)=n
*_i32(a,uint32(l0)+40)=i
*_i32(a,uint32(l0)+36)=o
*_i32(a,uint32(l0)+32)=h
*_i32(a,uint32(l0)+28)=p
*_i32(a,uint32(l0)+24)=j
goto d
j:if l3==0{goto z
}
aq=Fn37981(m,l2,c+8,10)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
u= *_i32(a,uint32(c)+8)
as=int32(*_u8(a,uint32(u)))
if as!=44{goto b
}
if l2==u{goto b
}
J=u+1
at=Fn37981(m,J,c+8,10)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
v= *_i32(a,uint32(c)+8)
av=int32(*_u8(a,uint32(v)))
if av!=44{goto b
}
if J==v{goto b
}
K=v+1
aw=Fn37981(m,K,c+8,10)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
w= *_i32(a,uint32(c)+8)
ay=int32(*_u8(a,uint32(w)))
if ay!=44{goto b
}
if w==K{goto b
}
L=w+1
az=Fn37981(m,L,c+8,10)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
x= *_i32(a,uint32(c)+8)
aB=int32(*_u8(a,uint32(x)))
if aB!=44{goto b
}
if x==L{goto b
}
N=x+1
aC=Fn37981(m,N,c+8,10)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
y= *_i32(a,uint32(c)+8)
aE=int32(*_u8(a,uint32(y)))
if aE!=44{goto b
}
if y==N{goto b
}
O=y+1
aF=Fn37981(m,O,c+8,10)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
z= *_i32(a,uint32(c)+8)
aH=int32(*_u8(a,uint32(z)))
if aH!=44{goto b
}
if z==O{goto b
}
P=z+1
aI=Fn37981(m,P,c+8,10)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
A= *_i32(a,uint32(c)+8)
aK=int32(*_u8(a,uint32(A)))
if aK!=44{goto b
}
if A==P{goto b
}
Q=A+1
aL=Fn37981(m,Q,c+8,10)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
R= *_i32(a,uint32(c)+8)
aN=int32(*_u8(a,uint32(R)))
S=32
if aN|S!=S{goto b
}
if Q!=R{j=aq
h=aw
i=aC
k=aL
l=aI
n=aF
o=az
p=at
goto f
}
b:b=6
goto a
z:ai= *_i32(a,uint32(l2)+28)
aj= *_i32(a,uint32(l2)+24)
ak= *_i32(a,uint32(l2)+20)
al= *_i32(a,uint32(l2)+16)
am= *_i32(a,uint32(l2)+12)
an= *_i32(a,uint32(l2)+8)
ao= *_i32(a,uint32(l2)+4)
ap= *_i32(a,uint32(l2))
j=ap
h=an
i=al
k=ai
l=aj
n=ak
o=am
p=ao
goto f
k:b=12
goto a
l:aP=Fn37981(m,l2,0,10)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
if aP!=0{aS=1
*_u8(a,uint32(l0)+20)=uint8(aS)
b=q
goto a
}
aR=0
*_u8(a,uint32(l0)+20)=uint8(aR)
b=q
goto a
}
func Fn31831(m*base.Module,l0 int32,l1 int32){b:=m.M
var e,f,c,a,d int32
_=e
if l0!=l1{goto a
}
b:return
a:e=Fn32290(m,l0,l1)
b=m.M
f=m.ExcPending
if f!=0{goto c
}
c=12
a=0
d:d=int32(*(*uint16)(unsafe.Add(b,uint32(l1+c+a))))
*(*uint16)(unsafe.Add(b,uint32(l0+c+a)))=uint16(d)
if d!=0{a=a+2
goto d
}
goto b
c:return
}
func Fn32508(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var x,ag,b,ah,f,y,ai,aj,ak,al,z,d,am,an,ao,g int32
var k,ap,aq,A,ar,as,at,au,av,l,B,e,c,h,C,aw int32
var ax,ay,az,aA,D,aB,aC,n,o,aD,aE,E,aF,aG,p,F int32
var G,aH,aI,H,I,aJ,aK,i,q,J,aL,aM,aN,aO,aP,r int32
var K,aQ,L,aR,N,aS,aT,s,aU,t,O,P,Q,aV,aW,aX int32
var aY,aZ,R,S,T,a0,U,V,W,a1,a2,a3,a4,a5,X,Y int32
var a6,a7,j,a8,a9,u,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var Z,aa,ab,ac,v,bk,ad,bl,bm,w,ae,bn,bo,bp,bq,br int32
var bs,bt,bu,bv int32
var af,bw int64
_,_,_,_,_,_,_,_,_,_,_,_,_=aj,at,aJ,aN,aS,aX,a3,a6,bd,bg,bq,bs,bu
x=0
ag=m.G0
b=ag-400
m.G0=b
ah=int32(*_u8(a,uint32(l2)+644))
if ah&1!=0{goto h
}
i:m.G0=b+400
return
h:f=b+336
y=13
*_u8(a,uint32(f)+10)=uint8(y)
*_u16(a,uint32(f)+8)=uint16(y)
*_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f))=25849780
Fn32512(m,b+80,l0,b+336,l3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn32298(m,b+336)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*_u16(a,uint32(b)+84))
if 32<=uint32(al){goto j
}
k:bu=Fn35521(m,b+80)
a=m.M
bv=m.ExcPending
if bv==0{goto i
}
a:return
j:af=0
*_i64(a,uint32(b)+392)=af
z=0
*_i32(a,uint32(b)+388)=z
*_u8(a,uint32(b)+352)=uint8(z)
*_i32(a,uint32(b)+348)=8
*_i32(a,uint32(b)+344)=b+356
*_i64(a,uint32(b)+336)=af
d=Fn32464(m,l1,b+336,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(d))
switch an-1{case 0:goto l
case 1:goto m
default:s=x
}
d:aU= *_i32(a,uint32(d)+8)
t= *_i32(a,uint32(aU+s<<2))
O= *_i32(a,uint32(t)+8)
P=O>>31
if O^P-P==1{goto e
}
Q=Fn34402(m,b+200,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn32513(m,b+16,Q,8653675,l3)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn34397(m,Q)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(b)+24)
R=int32(*_i16(a,uint32(b)+20))
if R<0{goto n
}
S=R>>5
o:if S!=1{goto b
}
T=Fn35521(m,b+16)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
U= *_i32(a,uint32(t)+8)
V=U>>31
if U^V-V==1{goto e
}
W=Fn34402(m,b+164,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn32513(m,T,W,8427316,l3)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn34397(m,W)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(b)+24)
X=int32(*_i16(a,uint32(b)+20))
if X<0{goto p
}
Y=X>>5
q:if Y!=1{goto b
}
a6=Fn35521(m,T)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
e:j=b+144
a8= *(*int32)(unsafe.Add(a,_consts[230]))
a9= *_i32(a,uint32(t))
u= *_i32(a,uint32(a8+a9<<2))
*_i32(a,uint32(j))=u
if u==0{goto r
}
ba=Fn37997(m,u)
a=m.M
*_i32(a,uint32(j)+4)=ba
s:bw= *_i64(a,uint32(j))
*_i64(a,uint32(b)+8)=bw
Fn32477(m,b+152,b+8,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn32512(m,b+16,l0,b+152,l3)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn32298(m,b+152)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b:bi= *_i32(a,uint32(b)+388)
Fn33742(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Z= *_i32(a,uint32(b)+340)
if 0<Z{goto t
}
u:bn=int32(*_u8(a,uint32(b)+352))
if bn!=0{goto v
}
f:bq=Fn35529(m,l2+640,b+16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=Fn35521(m,b+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto k
g:bg=Fn35521(m,b+272)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
m: *_i32(a,uint32(l3))=5
bf=2
*_u16(a,uint32(b)+20)=uint16(bf)
*_i32(a,uint32(b)+16)=26254004
goto b
l:ao= *_i32(a,uint32(d)+8)
g= *_i32(a,uint32(d)+4)
k=g-1
ap= *_i32(a,uint32(ao+k<<2))
aq= *_i32(a,uint32(ap)+8)
if aq<0{goto w
}
i=x
q=k
x:if q<=i{s=i
goto d
}
J=Fn34402(m,b+272,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn32513(m,b+16,J,8590170,l3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn34397(m,J)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+24)
r=int32(*_i16(a,uint32(b)+20))
if r<0{goto y
}
K=r>>5
z:if K!=1{goto b
}
aQ= *_i32(a,uint32(b)+32)
if r&2!=0{goto A
}
L=aQ
B:aR=int32(*_u16(a,uint32(L)))
if aR==48{goto C
}
N=q
D:aS=Fn35521(m,b+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
s=N
goto d
w:A=Fn34402(m,b+236,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn32513(m,b+272,A,8662110,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn34397(m,A)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+280)
l=int32(*_i16(a,uint32(b)+276))
if l<0{goto E
}
B=l>>5
F:if B!=1{goto G
}
aA= *_i32(a,uint32(b)+288)
if l&2!=0{goto H
}
D=aA
I:aB=int32(*_u16(a,uint32(D)))
if aB!=49{goto J
}
aG= *_i32(a,uint32(d)+8)
p=aG
F= -1
K:G=F+1
aH= *_i32(a,uint32(p))
aI= *_i32(a,uint32(aH)+8)
if 0<=aI{p=p+4
F=G
goto K
}
H=G
I=k
L:aJ=Fn35521(m,b+272)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
i=H
q=I
goto x
E:B=av
goto F
G:e=b+16
c=b+272
*_i32(a,uint32(e))=26254004
h=int32(*_i16(a,uint32(c)+4))
*_u16(a,uint32(e)+4)=uint16(h)
if h&2!=0{goto M
}
aw= *_i32(a,uint32(c)+16)
*_i32(a,uint32(e)+16)=aw
ax= *_i32(a,uint32(c)+12)
*_i32(a,uint32(e)+12)=ax
if h<0{goto N
}
O:az=1
*_u16(a,uint32(c)+4)=uint16(az)
*_i64(a,uint32(c)+12)=0
c:goto g
M:if e==c{goto c
}
C=h>>5<<1
if C==0{goto c
}
base.MemoryCopy(m,b+22,b+278,C)
goto c
N:ay= *_i32(a,uint32(c)+8)
*_i32(a,uint32(e)+8)=ay
goto O
P:H=0
I=n-1
goto L
H:D=b+278
goto I
J:if 0<g{goto Q
}
R:aF=2
*_u16(a,uint32(b)+20)=uint16(aF)
*_i32(a,uint32(b)+16)=26254004
goto g
Q:aC= *_i32(a,uint32(d)+8)
n=g
o=aC+g<<2-4
S:aD= *_i32(a,uint32(o))
aE= *_i32(a,uint32(aD)+8)
if 0<=aE{goto P
}
E=n-1
if 0<E{n=E
o=o-4
goto S
}
goto R
y:K=aP
goto z
A:L=b+22
goto B
C:N=i
goto D
n:S=aZ
goto o
p:Y=a5
goto q
r: *_i32(a,uint32(j)+4)=0
goto s
t:aa=0
ab=aa
ac=Z
v=aa
T:bk= *_i32(a,uint32(b)+344)
ad= *_i32(a,uint32(bk+v))
if ad!=0{goto U
}
w=ac
V:ae=ab+1
if ae<w{ab=ae
ac=w
v=v+4
goto T
}
goto u
U:Fn33742(m,ad)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(b)+340)
w=bm
goto V
v:bo= *_i32(a,uint32(b)+344)
Fn34280(m,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto f
goto f
}
func Fn33110(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,ae,u,af,j,b,R,k,v,S,w,l,T,ag,U,g int32
var d,ah,ai,n,V,o,x,h,c,y,W,f,aj,p,ak,z int32
var A,B,X,C,al,Y,am,Z,q,an,D,E,F,r,ao,G int32
var H,I,aa,J,ap,ab,aq,s,ar,K,L,N,O,as,ac,at int32
var i,au,P,av,t,aw,e,ad,ax,ay,az,aA,aB int32
_,_=ay,aA
Q=0
ae=m.G0
u=ae+ -64
m.G0=u
af= *_i32(a,uint32(l1))
if Q<af{goto d
}
j= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(b)+8)
k=int32(*_i16(a,uint32(b)+4))
if k<0{goto j
}
v=k>>5
k:if v<=j{h=k
c=j
y=R
goto e
}
S=k
w=j<<1
l=j
T=v
l:if uint32(T)<=uint32(l){d=Q
goto a
}
ag= *_i32(a,uint32(b)+16)
if S&2!=0{goto m
}
U=ag
n:g=int32(*_u16(a,uint32(U+w)))
if uint32((g-48)&65535)<10{goto o
}
if uint32((g-97)&65535)<26{goto p
}
if g==32{goto q
}
switch g-33{case 0:d=17
goto a
case 1,2,3,5,6,7,8,9,10,12,14,15,16,17,18,19,20,21,22,23,24,27,29,30:goto f
case 4:goto r
case 11:goto s
case 13:goto t
case 25:goto u
case 26:goto v
case 28:goto w
case 31:goto x
default:}
if g==126{goto y
}
if g!=8230{goto f
}
d=9
a: *_i32(a,uint32(l0)+76)=d
ah= *_i32(a,uint32(b)+8)
ai=int32(*_u16(a,uint32(b)+4))
h=ai
c=l
y=ah
e:W=base.I32_extend16_s(h)
if W<0{goto z
}
f=W>>5
A:if f<=c{goto B
}
aj= *_i32(a,uint32(l0)+76)
switch aj-1{case 0:goto C
case 1,2,4,5,8,12,15,17:goto D
default:case 6:goto E
case 9:goto F
case 16:goto G
}
*_i32(a,uint32(l1))=65792
e=c+1
b:ad=Fn35519(m,u,b,c,e-c)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
ay=Fn35529(m,l0+12,ad)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
aA=Fn35521(m,ad)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
*_i32(a,uint32(l0)+8)=e
d:m.G0=u- -64
return
j:v=R
goto k
H:h=o
c=n
y=V
goto e
q: *_i32(a,uint32(l0)+76)=4
n=l+1
*_i32(a,uint32(l0)+8)=n
V= *_i32(a,uint32(b)+8)
o=int32(*_i16(a,uint32(b)+4))
if o<0{goto I
}
x=o>>5
J:if n<x{S=o
w=w+2
l=n
T=x
goto l
}
goto H
m:U=b+6
goto n
o:d=1
goto a
p:d=10
goto a
s:d=2
goto a
t:d=7
goto a
v:d=3
goto a
u:d=5
goto a
f:d=0
goto a
y:d=18
goto a
x:d=6
goto a
r:d=13
goto a
w:d=16
goto a
I:x=V
goto J
z:f=y
goto A
B: *_i32(a,uint32(l0)+76)=30
goto d
E:i=c+1
if base.B2i32(f<=i)|base.B2i32(uint32(f)<=uint32(i))!=0{e=i
goto b
}
au= *_i32(a,uint32(b)+16)
if h&2!=0{goto K
}
P=au
L:av=int32(*_u16(a,uint32(P+i<<1)))
if av!=46{e=i
goto b
}
t=c+2
if base.B2i32(f<=t)|base.B2i32(uint32(f)<=uint32(t))==0{goto M
}
N: *_i32(a,uint32(l0)+76)=8
e=t
goto b
G:O=c+1
if uint32(f)<=uint32(O){goto g
}
as= *_i32(a,uint32(b)+16)
if h&2!=0{goto O
}
ac=as
P:at=int32(*_u16(a,uint32(O<<1+ac)))
if at!=61{goto g
}
e=c+2
goto b
D:e=c+1
goto b
F:r=c+1
ao= *_i32(a,uint32(b)+8)
G=int32(*_i16(a,uint32(b)+4))
if G<0{goto Q
}
H=G>>5
R:if base.B2i32(H<=r)|base.B2i32(uint32(H)<=uint32(r))!=0{N=r
goto h
}
I=r
aa=G
J=c<<1+2
S:ap= *_i32(a,uint32(b)+16)
if aa&2!=0{goto T
}
ab=ap
U:aq=int32(*_u16(a,uint32(ab+J)))
if 25<uint32((aq-97)&65535){N=I
goto h
}
*_i32(a,uint32(l0)+76)=10
s=I+1
ar= *_i32(a,uint32(b)+8)
K=int32(*_i16(a,uint32(b)+4))
if K<0{goto V
}
L=K>>5
W:if base.B2i32(s<L)&base.B2i32(uint32(s)<uint32(L))!=0{I=s
aa=K
J=J+2
goto S
}
N=s
h: *_i32(a,uint32(l0)+76)=10
e=N
goto b
C:p=c+1
ak= *_i32(a,uint32(b)+8)
z=int32(*_i16(a,uint32(b)+4))
if z<0{goto X
}
A=z>>5
Y:if base.B2i32(A<=p)|base.B2i32(uint32(A)<=uint32(p))!=0{F=p
goto i
}
B=p
X=z
C=c<<1+2
Z:al= *_i32(a,uint32(b)+16)
if X&2!=0{goto aa
}
Y=al
ab:am=int32(*_u16(a,uint32(Y+C)))
if 9<uint32((am-48)&65535){F=B
goto i
}
Z=1
*_i32(a,uint32(l0)+76)=Z
q=B+Z
an= *_i32(a,uint32(b)+8)
D=int32(*_i16(a,uint32(b)+4))
if D<0{goto ac
}
E=D>>5
ad:if base.B2i32(q<E)&base.B2i32(uint32(q)<uint32(E))!=0{B=q
X=D
C=C+2
goto Z
}
F=q
i: *_i32(a,uint32(l0)+76)=1
e=F
goto b
X:A=ak
goto Y
aa:Y=b+6
goto ab
ac:E=an
goto ad
Q:H=ao
goto R
T:ab=b+6
goto U
V:L=ar
goto W
g: *_i32(a,uint32(l0)+76)=0
e=O
goto b
O:ac=b+6
goto P
K:P=b+6
goto L
ae: *_i32(a,uint32(l0)+76)=9
e=c+3
goto b
M:aw=int32(*_u16(a,uint32(P+t<<1)))
if aw==46{goto ae
}
goto N
c:return
}
func Fn33206(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,aB,Q,f,w,b,n,aC,aD,aE,aF,x,aG,y,R,aH int32
var S,T,U,aI,V,W,X,aJ,Y,Z,aa,aK,g,ab,z,ac int32
var aL,ad,ae,aM,af,ag,ah,aN,A,ai,aj,ak,al,aO,aP,aQ int32
var B,C,D,o,p,aR,aS,h,E,am,F,c,q,an,G,H int32
var I,i,ao,aT,aU,j,J,ap,K,d,r,aq,L,N,O,k int32
var ar,aV,aW,as int32
var s,l,t,at,au,av,aw,ax,aX,e,u,ay,az,aA,P,aY int64
v=0
aB= *_i32(a,uint32(l2))
if v<aB{goto e
}
Q=l0+7212
f=v
w=v
j:b=f&65535
if b!=384{goto k
}
Z=8192
aa= *_i32(a,uint32(l1))
aK= *_i32(a,uint32(aa)+8)
g=Z
ab=aa
z=Z
ac=aK
l:aL= *_i32(a,uint32(ab))
ad=4
ae=int32(uint32(g)>>(uint(ad)%32))&4094
aM=int32(*_u16(a,uint32(aL+ae)))
af= *_i32(a,uint32(ac+aM<<(uint(ad)%32)+g&31<<2))
if af!=192{goto m
}
ag= *_i32(a,uint32(l1)+16)
ah= *_i32(a,uint32(ag))
aN= *_i32(a,uint32(ah))
A=g
ai=ah
aj=ag
ak=z
al=aN+ae
n:aO= *_i32(a,uint32(ai)+8)
aP=int32(*_u16(a,uint32(al)))
aQ= *_i32(a,uint32(aO+aP<<4+A&31<<2))
B=A
C=aQ
D=aj
o=ak
g:p=l0+24+w<<4
aR=Fn33208(m,l0,D,B,C,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto o
}
aw=4311744768
*_i64(a,uint32(p))=aw
*_i64(a,uint32(l0)+8)=aw
ax=0
*_i64(a,uint32(l0)+16)=ax
*_i64(a,uint32(p)+8)=ax
b:if o&65535!=0{goto h
}
P= *_i64(a,uint32(l0)+8)
if base.B2i32(P!=4311744768)&base.B2i32(P&-4294967296==4294967296)!=0{goto h
}
aY= *_i64(a,uint32(l0)+16)
Fn33209(m,l0,511,P,aY,l2)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i64(a,uint32(l0)+32)=0
*_i64(a,uint32(l0)+24)=6442450944
h:as=1
f=o+as
w=w+as
goto j
e:return
k:if b==8256{goto p
}
y= *_i32(a,uint32(l1))
R= *_i32(a,uint32(y)+8)
if uint32(b)<=55295{g=b
ab=y
z=f
ac=R
goto l
}
aH= *_i32(a,uint32(y))
if uint32(b)<56320{goto q
}
S=0
r:T=4
U=int32(uint32(b)>>(uint(T)%32))&4094
aI=int32(*_u16(a,uint32(aH+S+U)))
V= *_i32(a,uint32(R+aI<<(uint(T)%32)+b&31<<2))
if V!=192{goto s
}
W= *_i32(a,uint32(l1)+16)
X= *_i32(a,uint32(W))
aJ= *_i32(a,uint32(X))
if uint32(f&65535)<56320{goto t
}
Y=0
u:A=b
ai=X
aj=W
ak=f
al=aJ+Y+U
goto n
p:n= *_i32(a,uint32(l0)+uint32(_consts[231]))
if-1<=n{goto v
}
w:aD=Fn35909(m,l0+7192,n+1,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto e
}
aF= *_i32(a,uint32(l0)+uint32(_consts[231]))
x=aF
x: *_i32(a,uint32(l0)+uint32(_consts[231]))=x+1
aG= *_i32(a,uint32(l0)+uint32(_consts[232]))
*_i64(a,uint32(aG+x<<3))=511
goto e
v:aC= *_i32(a,uint32(l0)+uint32(_consts[233]))
if n<aC{x=n
goto x
}
goto w
a:return
q:S=640
goto r
s:B=b
C=V
D=l1
o=f
goto g
t:Y=640
goto u
m:B=g
C=af
D=l1
o=z
goto g
c:if e&-4294967296==4294967296{goto b
}
if e==0{goto b
}
if 0<j{goto b
}
u=e& -49153
J= *_i32(a,uint32(l0)+uint32(_consts[234]))
if J==0{goto y
}
ap= *_i32(a,uint32(l0)+uint32(_consts[235]))
K=base.I32_div_s(J,int32(2))
ay= *_i64(a,uint32(ap+K<<3))
if u==ay{k=K
goto f
}
d=K
r=0
aq=J
az=ay
z:if uint64(u)<uint64(az){goto A
}
if d==r{goto B
}
L=d
N=aq
C:O=base.I32_div_s(L+N,int32(2))
aA= *_i64(a,uint32(ap+O<<3))
if u!=aA{d=O
r=L
aq=N
az=aA
goto z
}
k=O
f:if 0<=k{goto b
}
ar=k
D:Fn35908(m,Q,u,ar^-1,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
i:Fn35908(m,Q,t,ao^-1,l2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l2))
aX= *_i64(a,uint32(l0)+16)
e=aX
j=aU
goto c
d:if 0<=i{e=l
j=h
goto c
}
ao=i
goto i
E:i= -2-c
goto d
o:s= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(p))=s
l= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(p)+8)=l
h= *_i32(a,uint32(l2))
if s&-4294967296==4294967296{e=l
j=h
goto c
}
if s==0{e=l
j=h
goto c
}
if 0<h{e=l
j=h
goto c
}
t=s& -49153
E= *_i32(a,uint32(l0)+uint32(_consts[234]))
if E==0{goto F
}
am= *_i32(a,uint32(l0)+uint32(_consts[235]))
F=base.I32_div_s(E,int32(2))
at= *_i64(a,uint32(am+F<<3))
if t==at{i=F
goto d
}
c=F
q=0
an=E
au=at
G:if uint64(t)<uint64(au){goto H
}
if c==q{goto E
}
G=c
H=an
I:I=base.I32_div_s(G+H,int32(2))
av= *_i64(a,uint32(am+I<<3))
if t!=av{c=I
q=G
an=H
au=av
goto G
}
i=I
goto d
F:ao= -1
goto i
H:if c==q{i=c^ -1
goto d
}
G=q
H=c
goto I
y:ar= -1
goto D
B:k= -2-d
goto f
A:if d==r{k=d^ -1
goto f
}
L=r
N=d
goto C
}
func Fn33820(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aV,aW,aX,c,D,p,aY,aZ,a0,a1,a2,q,a3,a4,a5,a6 int32
var a7,b,r,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk int32
var bl,s,t,bm,bn,u,v,bo,bp,bq,br,bs,bt,w,E,F int32
var bu,j,e,bv,g,bw,x,bx,k,by,G,H,bz,bA,bB,I int32
var J,K,L,bC,bD,bE,bF,N,O,P,Q,R,bG,bH,bI,bJ int32
var S,T,U,V,W,bK,bL,bM,bN,X,y,Y,Z,bO,bP,bQ int32
var bR,aa,z,ab,ac,bS,bT,bU,bV,ad,ae,af,ag,bW,bX,bY int32
var bZ,ah,A,ai,aj,b0,b1,b2,b3,ak,B,al,am,b4,b5,b6 int32
var b7,an,ao,ap,aq,b8,b9,ca,cb,ar,as,at,au,cc,cd,ce int32
var cf,av,aw,cg,ch,ci,cj,ck,cl,ax,ay,cm,cn,az,aA,co int32
var cp,cq,cr,cs,aB,aC,ct,cu,aD,aE,cv,cw,cx,cy,cz,cA int32
var aF,aG,cB,cC,aH,cD,cE,cF,cG,cH,cI,aI,aJ,cJ,cK,aK int32
var cL,cM,cN,cO,cP,cQ,aL,aM,cR,cS,aN,cT,cU,cV,cW,cX int32
var cY,aO,aP,cZ,c0,aQ,c1,c2,c3,c4,c5,c6,c7,c8,c9,da int32
var db,dc,d,dd,l,aR,aS,de,n,f,df,h,dg,C,dh,o int32
var di,aT,aU,dj,i int32
_,_,_,_,_,_,_,_,_,_,_=bs,bA,cg,cj,cq,cv,cy,cG,cO,cT,cW
aV=m.G0
aW=m.G4
if aV-aW<65536{goto x
}
aX=m.G0
c=aX-96
m.G0=c
D= -1
if l0==0{i=D
goto c
}
p=Fn15043(m,l0,25837900,25884568,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if p!=0{goto y
}
q=Fn15043(m,l0,25837900,25880552,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if q==0{i=D
goto c
}
a4= *_i32(a,uint32(q))
a5= *_i32(a,uint32(a4)+132)
a6=m.T0[a5].(func(*base.Module,int32)int32)(m,q)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
b=a6
z:r=0
*_i32(a,uint32(c)+92)=r
switch l1{case 0:goto A
case 1:goto B
case 2:goto C
case 3:goto D
case 4:goto E
case 5:goto F
case 6:goto G
case 7:goto H
case 8:goto I
case 9:goto J
case 10:goto K
case 11:goto L
case 12:goto M
case 13:goto N
case 14:goto O
case 15:goto P
case 16:goto Q
case 17:goto R
case 18:goto S
case 19:goto T
case 20:goto U
case 21:goto V
case 22:goto W
case 23:goto X
case 24:goto Y
case 25:goto Z
case 26:goto aa
case 27:goto ab
case 28:goto ac
case 29:goto ad
case 30:goto ae
case 31:goto af
default:d=r
}
a:dd= *_i32(a,uint32(c)+92)
if dd<=l2{i=r
goto c
}
*_i32(a,uint32(c)+20)=l3
l=d+l2<<6
aR=c+20
aS=128
de= *_i32(a,uint32(l)+8)
n=int32(*_i16(a,uint32(l)+4))
if n<0{goto ag
}
f=n>>5
ah:df= *_i32(a,uint32(l4))
if df<=0{goto ai
}
aT=f
aj:aU=aT
ak:dj= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+12)=dj
i=aU
c:m.G0=c+96
return i
x:base.Wasm_trap_unreachable()
for{}
b:return 0
y:aZ= *_i32(a,uint32(p))
a0= *_i32(a,uint32(aZ)+136)
a1=m.T0[a0].(func(*base.Module,int32)int32)(m,p)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
b=a1
goto z
ab:db= *_i32(a,uint32(b)+296)
*_i32(a,uint32(c+92))=db
dc= *_i32(a,uint32(b)+292)
d=dc
goto a
aa:c9= *_i32(a,uint32(b)+296)
*_i32(a,uint32(c+92))=c9
da= *_i32(a,uint32(b)+292)
d=da
goto a
Z:c7= *_i32(a,uint32(b)+296)
*_i32(a,uint32(c+92))=c7
c8= *_i32(a,uint32(b)+292)
d=c8
goto a
Y:c5= *_i32(a,uint32(b)+288)
*_i32(a,uint32(c+92))=c5
c6= *_i32(a,uint32(b)+284)
d=c6
goto a
X:c3= *_i32(a,uint32(b)+288)
*_i32(a,uint32(c+92))=c3
c4= *_i32(a,uint32(b)+284)
d=c4
goto a
W:c1= *_i32(a,uint32(b)+288)
*_i32(a,uint32(c+92))=c1
c2= *_i32(a,uint32(b)+284)
d=c2
goto a
ad:cT=2
switch int32(1){case 0:goto al
case 1:goto am
default:aQ=0
}
an:d=aQ
goto a
T:cL=0
switch int32(1){case 0:goto ao
case 1:goto ap
default:aN=cL
}
aq:d=aN
goto a
S:cD=1
switch cD{case 0:goto ar
case 1:goto as
default:aK=0
}
at:d=aK
goto a
ac:aE=0
cv=2
switch aE{case 0:goto au
case 1:goto av
default:aH=aE
}
aw:d=aH
goto a
R:aA=0
switch aA{case 0:goto ax
case 1:goto ay
default:aD=aA
}
az:d=aD
goto a
Q:aw=0
cg=1
switch aw{case 0:goto aA
case 1:goto aB
default:az=aw
}
aC:d=az
goto a
P:as=2
switch int32(1){case 0:goto aD
case 1:goto aE
default:av=0
}
aF:d=av
goto a
V:ao=3
switch int32(1){case 0:goto aG
case 1:goto aH
default:ar=0
}
aI:d=ar
goto a
O:B=0
switch int32(1){case 0:goto aJ
case 1:goto aK
default:an=B
}
aL:d=an
goto a
N:A=1
switch A{case 0:goto aM
case 1:goto aN
default:ak=0
}
aO:d=ak
goto a
M:ae=2
switch int32(1){case 0:goto aP
case 1:goto aQ
default:ah=0
}
aR:d=ah
goto a
L:z=0
switch int32(1){case 0:goto aS
case 1:goto aT
default:ad=z
}
aU:d=ad
goto a
K:y=1
switch y{case 0:goto aV
case 1:goto aW
default:aa=0
}
aX:d=aa
goto a
J:T=0
U=2
switch T{case 0:goto aY
case 1:goto aZ
default:X=T
}
a0:d=X
goto a
U:O=0
P=3
switch O{case 0:goto a1
case 1:goto a2
default:S=O
}
a3:d=S
goto a
I:I=0
J=2
switch I{case 0:goto a4
case 1:goto a5
default:N=I
}
a6:d=N
goto a
G:bq=2
*_u16(a,uint32(c)+32)=uint16(bq)
*_i32(a,uint32(c)+28)=26254004
if l3|128!=0{goto a7
}
a8:bs=Fn35528(m,c+28,b+352)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
*_i32(a,uint32(c)+24)=l3
w=c+28
E=c+24
F=128
bu= *_i32(a,uint32(w)+8)
j=int32(*_i16(a,uint32(w)+4))
if j<0{goto a9
}
e=j>>5
ba:bv= *_i32(a,uint32(l4))
if bv<=0{goto bb
}
G=e
bc:H=G
bd:bz= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+16)=bz
bA=Fn35521(m,c+28)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
i=H
goto c
af:switch int32(0){case 0:u=152
v=148
goto f
case 1:goto be
default:}
u=144
v=140
f:bo= *_i32(a,uint32(b+u))
*_i32(a,uint32(c+92))=bo
bp= *_i32(a,uint32(b+v))
d=bp
goto a
ae:switch int32(1){case 0:s=152
t=148
goto g
case 1:goto bf
default:}
s=144
t=140
g:bm= *_i32(a,uint32(b+s))
*_i32(a,uint32(c+92))=bm
bn= *_i32(a,uint32(b+t))
d=bn
goto a
F:bk= *_i32(a,uint32(b)+144)
*_i32(a,uint32(c+92))=bk
bl= *_i32(a,uint32(b)+140)
d=bl
goto a
E:bi= *_i32(a,uint32(b)+88)
*_i32(a,uint32(c+92))=bi
bj= *_i32(a,uint32(b)+84)
d=bj
goto a
D:bg= *_i32(a,uint32(b)+80)
*_i32(a,uint32(c+92))=bg
bh= *_i32(a,uint32(b)+76)
d=bh
goto a
C:be= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c+92))=be
bf= *_i32(a,uint32(b)+36)
d=bf
goto a
B:bc= *_i32(a,uint32(b)+32)
*_i32(a,uint32(c+92))=bc
bd= *_i32(a,uint32(b)+28)
d=bd
goto a
H:ba= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c+92))=ba
bb= *_i32(a,uint32(b)+12)
d=bb
goto a
A:a8= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c+92))=a8
a9= *_i32(a,uint32(b)+4)
d=a9
goto a
bf:s=160
t=156
goto g
be:u=160
v=156
goto f
a7:Fn35555(m,c+28,l3,128)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
goto a8
a9:e=bu
goto ba
bb:if j&1!=0{goto bg
}
g= *_i32(a,uint32(E))
if g!=0{goto bh
}
bg: *_i32(a,uint32(l4))=1
H=e
goto bd
bh:if e<=0{k=g
goto d
}
if F<e{k=g
goto d
}
bw= *_i32(a,uint32(w)+16)
if j&2!=0{goto bi
}
x=bw
bj:if x==g{k=g
goto d
}
Fn35776(m,g,x,e)
a=m.M
bx= *_i32(a,uint32(E))
k=bx
d:by=Fn35780(m,k,F,e,l4)
a=m.M
G=by
goto bc
bi:x=c+34
goto bj
h:bC=int32(*_u8(a,uint32(L+J)))
bD= *_i32(a,uint32(b+bC))
*_i32(a,uint32(c+92))=bD
bE=int32(*_u8(a,uint32(J+K)))
bF= *_i32(a,uint32(b+bE))
N=bF
goto a6
a5:K=25883556
L=25883552
goto h
a4:K=25883548
L=25883544
goto h
i:bG=int32(*_u8(a,uint32(R+P)))
bH= *_i32(a,uint32(b+bG))
*_i32(a,uint32(c+92))=bH
bI=int32(*_u8(a,uint32(P+Q)))
bJ= *_i32(a,uint32(b+bI))
S=bJ
goto a3
a2:Q=25883572
R=25883568
goto i
a1:Q=25883564
R=25883560
goto i
j:bK=int32(*_u8(a,uint32(W+U)))
bL= *_i32(a,uint32(b+bK))
*_i32(a,uint32(c+92))=bL
bM=int32(*_u8(a,uint32(U+V)))
bN= *_i32(a,uint32(b+bM))
X=bN
goto a0
aZ:V=25883572
W=25883568
goto j
aY:V=25883564
W=25883560
goto j
k:bO=int32(*_u8(a,uint32(Z+y)))
bP= *_i32(a,uint32(b+bO))
*_i32(a,uint32(c+92))=bP
bQ=int32(*_u8(a,uint32(y+Y)))
bR= *_i32(a,uint32(b+bQ))
aa=bR
goto aX
aW:Y=25883556
Z=25883552
goto k
aV:Y=25883548
Z=25883544
goto k
l:bS=int32(*_u8(a,uint32(ac+z)))
bT= *_i32(a,uint32(b+bS))
*_i32(a,uint32(c+92))=bT
bU=int32(*_u8(a,uint32(z+ab)))
bV= *_i32(a,uint32(b+bU))
ad=bV
goto aU
aT:ab=25883556
ac=25883552
goto l
aS:ab=25883548
ac=25883544
goto l
m:bW=int32(*_u8(a,uint32(ag+ae)))
bX= *_i32(a,uint32(b+bW))
*_i32(a,uint32(c+92))=bX
bY=int32(*_u8(a,uint32(ae+af)))
bZ= *_i32(a,uint32(b+bY))
ah=bZ
goto aR
aQ:af=25883556
ag=25883552
goto m
aP:af=25883548
ag=25883544
goto m
n:b0=int32(*_u8(a,uint32(aj+A)))
b1= *_i32(a,uint32(b+b0))
*_i32(a,uint32(c+92))=b1
b2=int32(*_u8(a,uint32(A+ai)))
b3= *_i32(a,uint32(b+b2))
ak=b3
goto aO
aN:ai=25883572
aj=25883568
goto n
aM:ai=25883564
aj=25883560
goto n
o:b4=int32(*_u8(a,uint32(am+B)))
b5= *_i32(a,uint32(b+b4))
*_i32(a,uint32(c+92))=b5
b6=int32(*_u8(a,uint32(B+al)))
b7= *_i32(a,uint32(b+b6))
an=b7
goto aL
aK:al=25883572
am=25883568
goto o
aJ:al=25883564
am=25883560
goto o
p:b8=int32(*_u8(a,uint32(aq+ao)))
b9= *_i32(a,uint32(b+b8))
*_i32(a,uint32(c+92))=b9
ca=int32(*_u8(a,uint32(ao+ap)))
cb= *_i32(a,uint32(b+ca))
ar=cb
goto aI
aH:ap=25883572
aq=25883568
goto p
aG:ap=25883564
aq=25883560
goto p
q:cc=int32(*_u8(a,uint32(au+as)))
cd= *_i32(a,uint32(b+cc))
*_i32(a,uint32(c+92))=cd
ce=int32(*_u8(a,uint32(as+at)))
cf= *_i32(a,uint32(b+ce))
av=cf
goto aF
aE:at=25883572
au=25883568
goto q
aD:at=25883564
au=25883560
goto q
r:cm= *_i32(a,uint32(ay+b))
*_i32(a,uint32(c+92))=cm
cn= *_i32(a,uint32(b+ax))
az=cn
goto aC
aB:cj=2
ck=int32(*(*uint16)(unsafe.Add(a,_consts[236])))
cl=int32(*(*uint16)(unsafe.Add(a,_consts[237])))
ax=ck
ay=cl
goto r
aA:ch=int32(*(*uint8)(unsafe.Add(a,_consts[238])))
ci=int32(*(*uint8)(unsafe.Add(a,_consts[239])))
ax=ch
ay=ci
goto r
s:ct= *_i32(a,uint32(aC+b))
*_i32(a,uint32(c+92))=ct
cu= *_i32(a,uint32(b+aB))
aD=cu
goto az
ay:cq=0
cr=int32(*(*uint16)(unsafe.Add(a,_consts[240])))
cs=int32(*(*uint16)(unsafe.Add(a,_consts[241])))
aB=cr
aC=cs
goto s
ax:co=int32(*(*uint8)(unsafe.Add(a,_consts[242])))
cp=int32(*(*uint8)(unsafe.Add(a,_consts[243])))
aB=co
aC=cp
goto s
t:cB= *_i32(a,uint32(aG+b))
*_i32(a,uint32(c+92))=cB
cC= *_i32(a,uint32(b+aF))
aH=cC
goto aw
av:cy=4
cz=int32(*(*uint16)(unsafe.Add(a,_consts[244])))
cA=int32(*(*uint16)(unsafe.Add(a,_consts[245])))
aF=cz
aG=cA
goto t
au:cw=int32(*(*uint8)(unsafe.Add(a,_consts[246])))
cx=int32(*(*uint8)(unsafe.Add(a,_consts[247])))
aF=cw
aG=cx
goto t
u:cJ= *_i32(a,uint32(aJ+b))
*_i32(a,uint32(c+92))=cJ
cK= *_i32(a,uint32(b+aI))
aK=cK
goto at
as:cG=2
cH=int32(*(*uint16)(unsafe.Add(a,_consts[236])))
cI=int32(*(*uint16)(unsafe.Add(a,_consts[237])))
aI=cH
aJ=cI
goto u
ar:cE=int32(*(*uint8)(unsafe.Add(a,_consts[238])))
cF=int32(*(*uint8)(unsafe.Add(a,_consts[239])))
aI=cE
aJ=cF
goto u
v:cR= *_i32(a,uint32(aM+b))
*_i32(a,uint32(c+92))=cR
cS= *_i32(a,uint32(b+aL))
aN=cS
goto aq
ap:cO=0
cP=int32(*(*uint16)(unsafe.Add(a,_consts[240])))
cQ=int32(*(*uint16)(unsafe.Add(a,_consts[241])))
aL=cP
aM=cQ
goto v
ao:cM=int32(*(*uint8)(unsafe.Add(a,_consts[242])))
cN=int32(*(*uint8)(unsafe.Add(a,_consts[243])))
aL=cM
aM=cN
goto v
w:cZ= *_i32(a,uint32(aP+b))
*_i32(a,uint32(c+92))=cZ
c0= *_i32(a,uint32(b+aO))
aQ=c0
goto an
am:cW=4
cX=int32(*(*uint16)(unsafe.Add(a,_consts[244])))
cY=int32(*(*uint16)(unsafe.Add(a,_consts[245])))
aO=cX
aP=cY
goto w
al:cU=int32(*(*uint8)(unsafe.Add(a,_consts[246])))
cV=int32(*(*uint8)(unsafe.Add(a,_consts[247])))
aO=cU
aP=cV
goto w
ag:f=de
goto ah
ai:if n&1!=0{goto bk
}
h= *_i32(a,uint32(aR))
if h!=0{goto bl
}
bk: *_i32(a,uint32(l4))=1
aU=f
goto ak
bl:if f<=0{o=h
goto e
}
if aS<f{o=h
goto e
}
dg= *_i32(a,uint32(l)+16)
if n&2!=0{goto bm
}
C=dg
bn:if C==h{o=h
goto e
}
Fn35776(m,h,C,f)
a=m.M
dh= *_i32(a,uint32(aR))
o=dh
e:di=Fn35780(m,o,aS,f,l4)
a=m.M
aT=di
goto aj
bm:C=l+6
goto bn
}
func Fn33882(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,aS,aT,aU,q,B,i,b,aV,aW,ak,al,d,r,aX,aY int32
var aZ,a0,a1,a2,a3,K,C,a4,T,a5,s,a6,a7,am,t,a8 int32
var a9,u,ba,bb,bc,bd,be,bf,L,bg,l,an,ao,bh,bi,bj int32
var bk,ap,aq,ar,as,at,bl,D,U,N,au,O,bm,bn,av,V int32
var W,aw,ax,j,c,bo,bp,ay,az,e,v,bq,br,bs,bt,bu int32
var bv,bw,P,E,bx,X,by,w,bz,bA,aA,x,bB,bC,y,bD int32
var bE,bF,bG,bH,bI,Q,bJ,n,aB,aC,bK,bL,bM,bN,aD,aE int32
var aF,aG,aH,bO,F,Y,G,Z,bP,aa,ab,bQ,bR,aI,bS,bT int32
var bU,R,bV,ac,o,bW,aJ,bX,aK,k,f,p,bY,bZ,z,b0 int32
var b1,b2,b3,H,aL,b4,b5,b6,aM,ad,b7,aN,b8,ae,aO,af int32
var ag,h,g,S,aP,b9,ca,ah,I,cb,cc,aQ,cd,J,ce,aR int32
var cf,ai,aj int32
A=0
aS= *_i32(a,uint32(l1))
if A<aS{goto b
}
aT= *_i32(a,uint32(l0)+3136)
if aT==0{goto z
}
q= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(l0)+8)
i=int32(*_u16(a,uint32(B)))
b= *(*int32)(unsafe.Add(a,_consts[248]))
aV=int32(*_u16(a,uint32(b)+4))
if uint32(i)<uint32(aV){N=A
goto h
}
aW= *_i32(a,uint32(b)+40)
ak=int32(*_u8(a,uint32(aW+int32(uint32(i)>>8))))
if ak==0{N=A
goto h
}
if int32(1)<<(uint(int32(uint32(i)>>5)&7)%32)&ak==0{N=A
goto h
}
if i&64512!=55296{d=i
goto i
}
if q==1{d=i
goto i
}
al=int32(*_u16(a,uint32(B)+2))
if al&64512!=56320{d=i
goto i
}
d=i<<10+al-56613888
i:if d&-1024!=55296{goto A
}
T=1
a5=int32(*_u16(a,uint32(b)+22))
if uint32(T)<uint32(a5){l=T
goto e
}
s=T
B:a6=int32(*_u16(a,uint32(b)+30))
if uint32(a6)<=uint32(s){D=0
goto c
}
a7=int32(*_u16(a,uint32(b)+26))
if uint32(a7)<=uint32(s){l=s
goto e
}
am=s&6
if 3<=uint32(am){goto C
}
U=int32(uint32(am)>>1)
q:N=int32(uint32(U)>>8)
h: *_u8(a,uint32(l0)+3104)=uint8(N)
au=1
O=q-au
bm=int32(*_u16(a,uint32(B+O<<(uint(au)%32))))
if bm&64512!=56320{V=O
goto r
}
if q<2{V=O
goto r
}
bn=int32(*_u16(a,uint32(B+q<<1-4)))
if bn&64512==55296{goto D
}
av=O
E:V=av
r:W=0
aw=V<<1
ax=B+aw
j=int32(*_u16(a,uint32(ax)))
c= *(*int32)(unsafe.Add(a,_consts[248]))
bo=int32(*_u16(a,uint32(c)+4))
if uint32(j)<uint32(bo){G=W
goto f
}
bp= *_i32(a,uint32(c)+40)
ay=int32(*_u8(a,uint32(bp+int32(uint32(j)>>8))))
if ay==0{G=W
goto f
}
if int32(1)<<(uint(int32(uint32(j)>>5)&7)%32)&ay==0{G=W
goto f
}
if j&64512!=55296{e=j
goto j
}
if aw+2==q<<1{e=j
goto j
}
az=int32(*_u16(a,uint32(ax)+2))
if az&64512!=56320{e=j
goto j
}
e=j<<10+az-56613888
j:if e&-1024!=55296{goto F
}
X=1
by=int32(*_u16(a,uint32(c)+22))
if uint32(X)<uint32(by){n=X
goto g
}
w=X
G:bz=int32(*_u16(a,uint32(c)+30))
if uint32(bz)<=uint32(w){F=0
goto d
}
bA=int32(*_u16(a,uint32(c)+26))
if uint32(bA)<=uint32(w){n=w
goto g
}
aA=w&6
if 3<=uint32(aA){goto H
}
Y=int32(uint32(aA)>>1)
s:G=Y
f: *_u8(a,uint32(l0)+3105)=uint8(G)
Z= *_i32(a,uint32(l0)+1052)
if Z!=0{goto I
}
J:aa= *_i32(a,uint32(l0)+12)
ab= *_i32(a,uint32(l0)+3128)
if ab==0{goto K
}
bT= *_i32(a,uint32(l0)+8)
Fn33878(m,ab,bT,aa,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
R=ab
L:bV= *_i32(a,uint32(l1))
if 0<bV{goto b
}
ac= *_i32(a,uint32(l0)+20)
o=l0+24
if ac==o{goto t
}
if ac==0{goto t
}
Fn34280(m,ac)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
t:aJ=Fn33875(m,R,l1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if aJ!= -1{goto M
}
aR=0
cf= *_i32(a,uint32(l1))
if aR<cf{goto b
}
*_i32(a,uint32(o))=0
ai=o
aj=aR
u: *_i32(a,uint32(l0)+16)=aj
*_i32(a,uint32(l0)+20)=ai
b:return
z:aU=0
*_u8(a,uint32(l0)+3104)=uint8(aU)
G=A
goto f
c:U=D
goto q
e:an=0
ao=l&65535
bh=int32(*_u16(a,uint32(b)+10))
if uint32(ao)<=uint32(bh){D=an
goto c
}
bi=int32(*_u16(a,uint32(b)+12))
if ao==bi|1{D=an
goto c
}
bj= *_i32(a,uint32(b)+36)
bk=int32(*_u16(a,uint32(b)+22))
ap=int32(*_u16(a,uint32(b)+26))
if uint32(l&65535)<uint32(ap){goto N
}
aq=bk+(l-ap)
O:ar=bj+aq&65534
as=int32(*_u16(a,uint32(ar)))
at=int32(uint32(as)>>8)
if as&128==0{D=at
goto c
}
bl=int32(*_u8(a,uint32(ar-1)))
D=bl<<8|at
goto c
A:r= *_i32(a,uint32(b)+32)
aX= *_i32(a,uint32(r)+4)
if uint32(d)<=65535{goto P
}
if uint32(d)<=1114111{goto Q
}
a3= *_i32(a,uint32(r)+12)
K=a3-1
k:C=int32(*_u16(a,uint32(aX+K<<1)))
a4=int32(*_u16(a,uint32(b)+22))
if uint32(C)<uint32(a4){l=C
goto e
}
if uint32(C)<64512{s=C
goto B
}
U=int32(uint32(C)>>1)&255*257
goto q
P:aY= *_i32(a,uint32(r))
aZ=int32(*_u16(a,uint32(aY+int32(uint32(d)>>5)&134217726)))
K=aZ+d&63
goto k
Q:a0= *_i32(a,uint32(r)+16)
if!(a0<=d){a2=Fn35190(m,r,d)
a=m.M
K=a2
goto k
}
a1= *_i32(a,uint32(r)+12)
K=a1-2
goto k
C:t= *_i32(a,uint32(b)+32)
a8= *_i32(a,uint32(t)+4)
a9=int32(*_u16(a,uint32(b)+24))
u=d+int32(uint32(s)>>3)-a9
if uint32(u)<=65535{goto R
}
if uint32(u)<=1114111{goto S
}
bf= *_i32(a,uint32(t)+12)
L=bf-1
l:bg=int32(*_u16(a,uint32(a8+L<<1)))
l=bg
goto e
R:ba= *_i32(a,uint32(t))
bb=int32(*_u16(a,uint32(ba+int32(uint32(u)>>5)&134217726)))
L=bb+u&63
goto l
S:bc= *_i32(a,uint32(t)+16)
if!(bc<=u){be=Fn35190(m,t,u)
a=m.M
L=be
goto l
}
bd= *_i32(a,uint32(t)+12)
L=bd-2
goto l
N:aq=l
goto O
D:av=q-2
goto E
d:Y=F
goto s
g:aB=0
aC=n&65535
bK=int32(*_u16(a,uint32(c)+10))
if uint32(aC)<=uint32(bK){F=aB
goto d
}
bL=int32(*_u16(a,uint32(c)+12))
if aC==bL|1{F=aB
goto d
}
bM= *_i32(a,uint32(c)+36)
bN=int32(*_u16(a,uint32(c)+22))
aD=int32(*_u16(a,uint32(c)+26))
if uint32(n&65535)<uint32(aD){goto T
}
aE=bN+(n-aD)
U:aF=bM+aE&65534
aG=int32(*_u16(a,uint32(aF)))
aH=int32(uint32(aG)>>8)
if aG&128==0{F=aH
goto d
}
bO=int32(*_u8(a,uint32(aF-1)))
F=bO<<8|aH
goto d
F:v= *_i32(a,uint32(c)+32)
bq= *_i32(a,uint32(v)+4)
if uint32(e)<=65535{goto V
}
if uint32(e)<=1114111{goto W
}
bw= *_i32(a,uint32(v)+12)
P=bw-1
m:E=int32(*_u16(a,uint32(bq+P<<1)))
bx=int32(*_u16(a,uint32(c)+22))
if uint32(E)<uint32(bx){n=E
goto g
}
if uint32(E)<64512{w=E
goto G
}
Y=int32(uint32(E)>>1)&255*257
goto s
V:br= *_i32(a,uint32(v))
bs=int32(*_u16(a,uint32(br+int32(uint32(e)>>5)&134217726)))
P=bs+e&63
goto m
W:bt= *_i32(a,uint32(v)+16)
if!(bt<=e){bv=Fn35190(m,v,e)
a=m.M
P=bv
goto m
}
bu= *_i32(a,uint32(v)+12)
P=bu-2
goto m
H:x= *_i32(a,uint32(c)+32)
bB= *_i32(a,uint32(x)+4)
bC=int32(*_u16(a,uint32(c)+24))
y=e+int32(uint32(w)>>3)-bC
if uint32(y)<=65535{goto X
}
if uint32(y)<=1114111{goto Y
}
bI= *_i32(a,uint32(x)+12)
Q=bI-1
n:bJ=int32(*_u16(a,uint32(bB+Q<<1)))
n=bJ
goto g
X:bD= *_i32(a,uint32(x))
bE=int32(*_u16(a,uint32(bD+int32(uint32(y)>>5)&134217726)))
Q=bE+y&63
goto n
Y:bF= *_i32(a,uint32(x)+16)
if!(bF<=y){bH=Fn35190(m,x,y)
a=m.M
Q=bH
goto n
}
bG= *_i32(a,uint32(x)+12)
Q=bG-2
goto n
T:aE=n
goto U
I:if l0+1056!=Z{goto Z
}
aa: *_i32(a,uint32(l0)+1052)=0
goto J
Z:Fn34280(m,Z)
a=m.M
bP=m.ExcPending
if bP==0{goto aa
}
a:return
K:bQ= *_i32(a,uint32(l0)+3112)
bR= *_i32(a,uint32(l0)+8)
aI=Fn33873(m,bQ,bR,aa,l1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l0)+3128)=aI
R=aI
goto L
M:aK=aJ
k=0
f=o
p=256
ab:bY= *_i32(a,uint32(l1))
if 0<bY{goto ac
}
bZ= *_i32(a,uint32(l0)+3140)
z=bZ&aK
b0=int32(*_u8(a,uint32(l0)+3148))
if b0!=0{goto ad
}
b3= *_i32(a,uint32(l0)+3136)
if b3<3{H=z
goto o
}
if z==0{aL=65535
goto ae
}
H=z
o:if H==0{h=k
g=f
S=p
goto v
}
aL=H
ae:b4=Fn33060(m,R)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(l1))
if 0<b6{af=f
ag=p
goto w
}
if uint32(p)<=uint32(k){goto af
}
ae=f
aO=p
ag: *_i32(a,uint32(ae+k<<2))=aL
af=ae
ag=aO
w:h=k+1
g=af
S=ag
v:aP=Fn33875(m,R,l1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if aP!= -1{aK=aP
k=h
f=g
p=S
goto ab
}
ca= *_i32(a,uint32(l1))
if 0<ca{goto ah
}
if uint32(h)<uint32(S){goto ai
}
ah=h<<2
I=Fn34278(m,ah+4)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if I!=0{goto aj
}
*_i32(a,uint32(l1))=7
J=g
p:if J==o{goto b
}
Fn34280(m,J)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto b
ac:J=f
goto p
ad:b1= *_i32(a,uint32(l0)+3144)
if uint32(b1)<=uint32(z){H=z
goto o
}
b2= *_i32(a,uint32(l0)+3136)
if b2<=2{h=k
g=f
S=p
goto v
}
H=z& -65536
goto o
af:aM=k+(aa+1)-b4
ad=Fn34278(m,aM<<2)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if ad!=0{goto ak
}
*_i32(a,uint32(l1))=7
af=f
ag=p
goto w
x:ae=ad
aO=aM
goto ag
ak:aN=k<<2
if aN!=0{goto al
}
am:if f==o{goto x
}
Fn34280(m,f)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto x
al:base.MemoryCopy(m,ad,f,aN)
goto am
ah:J=g
goto p
ai: *_i32(a,uint32(g+h<<2))=0
ai=g
aj=h
goto u
aj:if ah!=0{goto an
}
ao:if g!=o{goto ap
}
y:aQ=0
*_i32(a,uint32(I+h<<2))=aQ
cd= *_i32(a,uint32(l1))
if cd<=aQ{ai=I
aj=h
goto u
}
J=I
goto p
an:base.MemoryCopy(m,I,g,ah)
goto ao
ap:Fn34280(m,g)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto y
goto y
}
func Fn34904(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,t,X,Y,Z,e,g,u,aa,ab,ac,f,v,ad,ae,af int32
var ag,ah,ai,aj,ak,al,c,b,d,am,an,ao,ap,w,aq,ar int32
var x,as,y,at,au,av,z,aw,ax,A,ay,B,az,aA,aB,C int32
var aC,aD,D,aE,E,aF,aG,aH,F,aI,aJ,G,aK,H,aL,I int32
var aM,aN,j,J,aO,aP,K,L,k,aQ,N,l,O,P,n,h int32
var Q,o,p,aR,aS,aT,R,S,q,i,T,U,r,aU,V,s int32
var aV,aW,aX int32
if uint32(l0)<=55295{goto e
}
if uint32(l0)<=65535{goto f
}
if 1114111<uint32(l0){e=3596
goto c
}
if 919551<uint32(l0){e=13540
goto c
}
Y=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[249])))
Z=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+Y<<1)+uint32(_consts[250])))
e=l0&31+Z<<2
c:g=int32(*_u16(a,uint32(e<<1)+uint32(_consts[250])))
if g&8==0{goto g
}
f=int32(uint32(g)>>3)&8190
v=int32(*_i16(a,uint32(f)+uint32(_consts[251])))
if v<0{goto h
}
if l0==305{goto b
}
if l0!=105{goto d
}
aj= *_i32(a,uint32(l1))
ak= *_i32(a,uint32(l1)+4)
m.T0[ak].(func(*base.Module,int32,int32))(m,aj,73)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return
b:return
e:W=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[250])))
e=l0&31+W<<2
goto c
f:if uint32(l0)<56320{goto i
}
t=0
j:X=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+t)+uint32(_consts[250])))
e=l0&31+X<<2
goto c
i:t=640
goto j
g:if g&3==0{goto b
}
u=base.I32_extend16_s(g)>>7
if u==0{goto b
}
aa= *_i32(a,uint32(l1))
ab= *_i32(a,uint32(l1)+4)
m.T0[ab].(func(*base.Module,int32,int32))(m,aa,l0+u)
a=m.M
ac=m.ExcPending
if ac==0{return
}
a:return
d:c=f+26021906
b=v&65535
d=b&256
if b&1!=0{goto k
}
l:if b&2!=0{goto m
}
n:if b&4!=0{goto o
}
p:if b&8!=0{goto q
}
r:if b&16!=0{goto s
}
t:if b&64!=0{goto u
}
N=0
l=0
v:if b&128!=0{goto w
}
q=N
x:if l==0{goto b
}
i=0
y:T=1
U=i+T
r=int32(*_u16(a,uint32(q+i<<(uint(T)%32))))
if r&64512!=55296{goto z
}
aU=int32(*_u16(a,uint32(q+U<<1)))
V=aU+r<<10-56613888
s=i+2
A:aV= *_i32(a,uint32(l1))
aW= *_i32(a,uint32(l1)+4)
m.T0[aW].(func(*base.Module,int32,int32))(m,aV,V)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if s<l{i=s
goto y
}
goto b
h:if l0!=304{goto B
}
ag= *_i32(a,uint32(l1))
ah= *_i32(a,uint32(l1)+12)
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,ag,26020256,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
B:if l0!=73{goto d
}
ad= *_i32(a,uint32(l1))
ae= *_i32(a,uint32(l1)+4)
m.T0[ae].(func(*base.Module,int32,int32))(m,ad,105)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
k:am= *_i32(a,uint32(l1))
if d==0{goto C
}
ao=int32(*_u16(a,uint32(f)+uint32(_consts[252])))
ap=int32(*_u16(a,uint32(f)+uint32(_consts[253])))
w=ao<<16|ap
D:aq= *_i32(a,uint32(l1)+4)
m.T0[aq].(func(*base.Module,int32,int32))(m,am,w)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto l
C:an=int32(*_u16(a,uint32(f)+uint32(_consts[252])))
w=an
goto D
m:x=int32(*_u8(a,uint32(b&1)+uint32(_consts[254])))
as= *_i32(a,uint32(l1))
if d!=0{goto E
}
av=int32(*_u16(a,uint32(c+x<<1)))
z=av
F:aw= *_i32(a,uint32(l1)+4)
m.T0[aw].(func(*base.Module,int32,int32))(m,as,z)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto n
E:y=c+x<<2
at=int32(*_u16(a,uint32(y)))
au=int32(*_u16(a,uint32(y)+2))
z=at<<16|au
goto F
o:A=int32(*_u8(a,uint32(b&3)+uint32(_consts[254])))
ay= *_i32(a,uint32(l1))
if d!=0{goto G
}
aB=int32(*_u16(a,uint32(c+A<<1)))
C=aB
H:aC= *_i32(a,uint32(l1)+4)
m.T0[aC].(func(*base.Module,int32,int32))(m,ay,C)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto p
G:B=c+A<<2
az=int32(*_u16(a,uint32(B)))
aA=int32(*_u16(a,uint32(B)+2))
C=az<<16|aA
goto H
q:D=int32(*_u8(a,uint32(b&7)+uint32(_consts[254])))
aE= *_i32(a,uint32(l1))
if d!=0{goto I
}
aH=int32(*_u16(a,uint32(c+D<<1)))
F=aH
J:aI= *_i32(a,uint32(l1)+4)
m.T0[aI].(func(*base.Module,int32,int32))(m,aE,F)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto r
I:E=c+D<<2
aF=int32(*_u16(a,uint32(E)))
aG=int32(*_u16(a,uint32(E)+2))
F=aF<<16|aG
goto J
s:G=int32(*_u8(a,uint32(b&15)+uint32(_consts[254])))
aK= *_i32(a,uint32(l1))
H=0
if d==H{goto K
}
I=c+G<<2
aM=int32(*_u16(a,uint32(I)))
aN=int32(*_u16(a,uint32(I)+2))
j=aM<<16|aN
L:if b&1024!=0{goto M
}
J=j
N:aO= *_i32(a,uint32(l1)+4)
m.T0[aO].(func(*base.Module,int32,int32))(m,aK,J+l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto t
K:aL=int32(*_u16(a,uint32(c+G<<1)))
j=aL
goto L
M:J=H-j
goto N
u:K=int32(*_u8(a,uint32(b&63)+uint32(_consts[254])))
L=2
if d!=0{goto O
}
k=c+K<<1
P:aQ=int32(*_u16(a,uint32(k)))
N=k+2
l=aQ&15
goto v
O:k=c+K<<(uint(L)%32)+L
goto P
w:O=int32(*_u8(a,uint32(b&127)+uint32(_consts[254])))
P=2
if d!=0{goto Q
}
n=c+O<<1
R:h=int32(*_u16(a,uint32(n)))
Q=15
o=n+h&Q<<1+2
p=int32(uint32(h)>>4)&Q
if p!=0{goto S
}
R=o
T:S=30
q=R+int32(uint32(h)>>7)&S+int32(uint32(h)>>11)&S
goto x
Q:n=c+O<<(uint(P)%32)+P
goto R
S:aR= *_i32(a,uint32(l1))
aS= *_i32(a,uint32(l1)+12)
m.T0[aS].(func(*base.Module,int32,int32,int32))(m,aR,o,p)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
R=o+p<<1
goto T
z:V=r
s=U
goto A
}
func Fn35849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var A,aC,aD,aE,B,ad,ae,C,aF,aG,aH,aI,aJ,f,t,u int32
var af,D,aK,l,aL,ag,g,b,n,v,R,o,E,aM,aN,aO int32
var F,ah,ai,aj,ak,w,h,aP,aQ,al,am,an,S,i,d,x int32
var T,G,aR,aS,ao,aT,p,H,q,U,I,V,aU,aV,ap,W int32
var aW,aX,aY,J,K,aq,ar,aZ,a0,X,L,N,O,P,as,at int32
var au,av,aw,j,c,k,y,z,ax,r,e,s,Q,ay,az,a1 int32
var a2,aA,a3,a4,a5,Y,Z,a6,aB,a7,a8,aa,ab,ac,a9,ba int32
var bb int32
_=a9
A=0
aC=m.G0
aD=m.G4
if aC-aD<65536{goto l
}
aE=m.G0
m.G0=aE-32
if l4==0{goto b
}
if l3!=0{goto m
}
B=23070
n:ad=base.B2i32(l1<l2)
ae= *_i32(a,uint32(l0)+32)
C= *_i32(a,uint32(l0)+52)
if C==0{goto o
}
aI= *_i32(a,uint32(C)+uint32(_consts[255]))
aJ= *_i32(a,uint32(C)+uint32(_consts[256]))
f=A
t=aI
u=aJ
af=C+144128
p:D= *_i32(a,uint32(af))
aK= *_i32(a,uint32(l0)+24)
l=m.T0[B].(func(*base.Module,int32,int32)int32)(m,l5,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if l2<=l1{goto q
}
if ae<=l1{goto r
}
ag= -1
g=l1
b=l1
n=A
v=ag
R=ag
s:o=b+2048
if l2<o{goto t
}
E=o
u:if b<=65535{goto v
}
if f!=0{goto w
}
aN= *_i32(a,uint32(l0)+52)
aO= *_i32(a,uint32(aN+int32(uint32(b)>>9)&8388604))
F=aO
x:if F!=R{w=E
h=F
goto c
}
if b-g<=2047{w=E
h=F
goto c
}
j=g
c=o
k=n
y=v
z=R
d:ax=base.B2i32(c<l2)
if l2<=c{r=j
e=c
s=k
Q=ax
goto e
}
if c<ae{g=j
b=c
n=k
v=y
R=z
goto s
}
r=j
e=c
s=k
Q=ax
e:if Q==0{goto y
}
if f!=0{goto z
}
aA= *_i32(a,uint32(l0)+52)
a3= *_i32(a,uint32(aA)+uint32(_consts[257]))
a4= *_i32(a,uint32(aA)+uint32(_consts[258]))
a5= *_i32(a,uint32(a3+a4<<2-16))
Y=a5
f:Z=m.T0[B].(func(*base.Module,int32,int32)int32)(m,l5,Y)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if Z!=s{goto A
}
aB=l2
B:aa=aB
ab=s
ac=r
g:a9=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,l5,ac,aa-1,ab)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
b:bb=m.G0
m.G0=bb+32
return
l:base.Wasm_trap_unreachable()
for{}
m:B=l3
goto n
o:aF=int32(*_u16(a,uint32(l0)+22))
aG=int32(*_u16(a,uint32(l0)+20))
aH= *_i32(a,uint32(l0))
f=aH
t=aF
u=aG
af=l0+8
goto p
a:return
q:r=l1
e=l1
s=A
Q=ad
goto e
r:r=l1
e=l1
s=A
Q=ad
goto e
t:E=l2
goto u
c:if h==u{goto C
}
al=5
am=63
an=int32(uint32(b)>>(uint(al)%32))&am
if 2048<=uint32(b^w){goto D
}
S=int32(uint32(w)>>(uint(al)%32))&am
E:if uint32(an)<uint32(S){goto F
}
at=g
au=b
av=n
aw=v
G:j=at
c=au
k=av
y=aw
z=h
goto d
H:ah=b&1024
ai=ah+56320
if ai<l2{goto I
}
aj=l2
J:if ah!=0{goto K
}
ak=2048
L:w=aj
h=ak
goto c
v:if b&-2048==55296{goto H
}
w=E
h=b>>5
goto c
w:aM=int32(*_u16(a,uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[259])))
F=aM
goto x
I:aj=ai
goto J
K:ak=1728
goto L
C:if n==l{goto M
}
if b<=g{goto N
}
aP=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,l5,g,b-1,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{j=b
c=o
k=l
y=t
z=u
goto d
}
goto b
M:j=g
c=o
k=l
y=v
z=u
goto d
N:j=b
c=o
k=l
y=t
z=u
goto d
D:S=64
goto E
F:i=g
d=b
x=n
T=v
G=an
O:if f!=0{goto P
}
aS= *_i32(a,uint32(l0)+52)
ao=2
aT= *_i32(a,uint32(aS+h<<(uint(ao)%32)+G<<(uint(ao)%32)+2176))
p=aT
Q:if p!=T{goto h
}
if d-i<32{goto h
}
L=i
N=d+32
O=x
P=T
i:as=G+1
if as!=S{i=L
d=N
x=O
T=P
G=as
goto O
}
at=L
au=N
av=O
aw=P
goto G
h:if t!=p{goto R
}
if x==l{goto S
}
if d<=i{X=d
goto j
}
aZ=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,l5,i,d-1,x)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto b
}
X=d
j:L=X
N=d+32
O=l
P=t
goto i
P:aR=int32(*_u16(a,uint32(f+h<<1+G<<1)))
p=aR<<2
goto Q
R:H=i
q=d
U=D+p<<2
I=x
V=0
T:if D!=0{goto U
}
aV=int32(*_u16(a,uint32(V+(f+p<<1))))
ap=aV
V:W=m.T0[B].(func(*base.Module,int32,int32)int32)(m,l5,ap)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if W==I{J=H
K=I
goto k
}
if q<=H{goto W
}
aX=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,l5,H,q-1,I)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto b
}
J=q
K=W
k:aq=q+1
ar=V+2
if ar!=64{H=J
q=aq
U=U+4
I=K
V=ar
goto T
}
L=J
N=aq
O=K
P=p
goto i
U:aU= *_i32(a,uint32(U))
ap=aU
goto V
W:J=q
K=W
goto k
S:X=i
goto j
A:if e<=r{aa=l2
ab=Z
ac=e
goto g
}
a7=m.T0[l4].(func(*base.Module,int32,int32,int32,int32)int32)(m,l5,r,e-1,s)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto b
}
aa=l2
ab=Z
ac=e
goto g
y:if e<l2{goto X
}
ay=l2
Y:aB=ay
goto B
X:ay=e
goto Y
z:az= *_i32(a,uint32(l0)+36)
if D==0{a2=int32(*_u16(a,uint32(f+az<<1)))
Y=a2
goto f
}
a1= *_i32(a,uint32(D+az<<2))
Y=a1
goto f
}
func Fn35975(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,b,r,h,i,j,s,t,u,v,k,w,x,y,z,A int32
var f,B,l,C,D,E,d,F,G,H,I,J,c,K,n,L int32
var o,N,O,P,Q,R,S,T,U,V,W,g,X,Y,p,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,e int32
var am,an,ao,ap,aq int64
q=m.G0
b=q-224
m.G0=b
r=int32(*(*uint8)(unsafe.Add(a,_consts[260])))
if r&1!=0{goto h
}
i:t= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+200)=t
am= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+192)=am
an= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+184)=an
ao= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+176)=ao
ap= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+168)=ap
aq= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+160)=aq
*_i32(a,uint32(b)+128)=b+220
*_i32(a,uint32(b)+132)=b+216
u=Fn36063(m,b+160,8498142,b+128)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto j
}
k= *_i32(a,uint32(b)+216)
switch k-74{case 0:goto k
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,23,24:goto e
case 22:goto l
case 25:goto m
default:}
if k!=0{goto e
}
Fn37790(m,9436554,9121030,1601,8461800)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:if l4!=0{goto n
}
j=9298180
o: *_i32(a,uint32(b)+148)=j
*_i32(a,uint32(b)+144)=l2
Fn36001(m,1,9777832,b+144)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto i
n:h= *_i32(a,uint32(l4)+16)
if h!=0{goto p
}
i=9298180
q:j=i
goto o
p:i=h
goto q
a:return 0
c:m.G0=b+224
return e
j: *_i32(a,uint32(l0)+4)= -4
e=0
goto c
b:if d== -1{goto r
}
F= *_i32(a,uint32(b)+156)
G= *_i32(a,uint32(b)+152)
H= *_i32(a,uint32(b)+168)
*_u8(a,uint32(F+G))=uint8(H)
I= *_i32(a,uint32(l0))
J=int32(*_u16(a,uint32(I)+4))
c=Fn36072(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c==0{goto s
}
n= *_i32(a,uint32(l4)+16)
if n!=0{goto t
}
u:o= *_i32(a,uint32(b)+216)
switch o-74{case 0:goto v
default:case 22:goto w
case 25:goto x
}
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+8)=b+152
V=Fn36067(m,c,9240645,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
g=V
d:if g== -1{goto y
}
Y= *_i32(a,uint32(b)+216)
if Y==74{goto f
}
p= *_i32(a,uint32(b)+184)
Z= *_i32(a,uint32(b)+188)
aa=Fn36068(m,c,p,Z-p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+188)
ad= *_i32(a,uint32(b)+184)
if aa==ac-ad{goto z
}
A: *_i32(a,uint32(l0)+4)= -3
Fn36070(m,c,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=0
goto c
e: *_i32(a,uint32(b)+64)=b+152
D=Fn36063(m,b+160,8768923,b- -64)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=D
goto b
m: *_i32(a,uint32(b)+116)=b+208
*_i32(a,uint32(b)+112)=b+152
f=Fn36063(m,b+160,8929232,b+112)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l= *_i32(a,uint32(l4)+24)
if l!= -1{goto B
}
if l3==0{d=f
goto b
}
C= *_i32(a,uint32(b)+208)
if C&-2!=2{goto C
}
*_i32(a,uint32(b)+208)=2
d=f
goto b
k: *_i32(a,uint32(b)+96)=b+152
z=Fn36063(m,b+160,8784280,b+96)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=z
goto b
l: *_i32(a,uint32(b)+84)=b+152
*_i32(a,uint32(b)+80)=b+212
x=Fn36063(m,b+160,8775100,b+80)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d=x
goto b
B: *_i32(a,uint32(b)+208)=l
d=f
goto b
C: *_i32(a,uint32(b)+208)=0
d=f
goto b
r: *_i32(a,uint32(l0)+4)= -4
e=0
goto c
s: *_i32(a,uint32(l0)+4)= -10
e=0
goto c
t:Fn36094(m,n,b+152)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto u
x: *_i32(a,uint32(b)+48)=l2
*_i32(a,uint32(b)+52)=99
S= *_i32(a,uint32(b)+208)
*_i32(a,uint32(b)+60)=S
*_i32(a,uint32(b)+56)=b+152
T=Fn36067(m,c,8996332,b+48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g=T
goto d
v: *_i32(a,uint32(b)+36)=74
*_i32(a,uint32(b)+32)=l2
*_i32(a,uint32(b)+40)=b+152
Q=Fn36067(m,c,8390567,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=Q
goto d
w: *_i32(a,uint32(b)+16)=l2
*_i32(a,uint32(b)+20)=96
N= *_i32(a,uint32(b)+212)
*_i32(a,uint32(b)+24)=N
*_i32(a,uint32(b)+28)=b+152
O=Fn36067(m,c,9240668,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
g=O
goto d
y: *_i32(a,uint32(l0)+4)= -3
Fn36070(m,c,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=0
goto c
f:ah=int32(*(*uint8)(unsafe.Add(a,_consts[260])))
if ah&2!=0{goto D
}
g:al= *_i32(a,uint32(b)+216)
*_i32(a,uint32(l5))=al
e=c
goto c
z:ae=Fn36067(m,c,8390471,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!= -1{goto f
}
goto A
D:Fn36001(m,-1,9791842,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[260]))
Fn36082(m,aj,c,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto g
goto g
}
func Fn37189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ar,as,at,c,au,E,av,aw,F,ax,ay,az,G,p,H,I int32
var h,d,e,i,aA,j,aB,J,K,L,N,q,O,P,Q,r int32
var R,S,T,U,k,s,V,t,W,X,Y,u,Z,aa,v,w int32
var x,ab,ac,y,z,A,ad,aC,aD,aE,b,aF,aG,aH,aI,ae int32
var l,aJ,f,aK,af,aL,ag,ah,aM,aN,aO,ai,aP,n,aQ,aR int32
var aS,aT,aU,aV,g,aW,aX,aY,aZ,aj,a0,a1,ak,B,al,a2 int32
var a3,am,C,an,a4,a5,a6,a7,ao,D,ap,aq,o int32
ar=m.G0
as=m.G4
if ar-as<65536{goto j
}
at=m.G0
c=at-48
m.G0=c
au= *_i32(a,uint32(l0))
switch au-1{case 0:goto k
case 1:goto c
default:}
if 101<=l5{goto l
}
*_i32(a,uint32(l0))=1
Fn37193(m,l0,l1,l5)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if l2!=0{goto m
}
n:h=0
e:if h!=0{goto o
}
p: *_i32(a,uint32(l0))=2
c:m.G0=c+48
return
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(c)+32)=l3
E=0
Fn37099(m,E,l1,E,9736823,c+32)
a=m.M
av=m.ExcPending
if av==0{*_i32(a,uint32(l0))=2
aw= *_i32(a,uint32(l1)+148)
*_i32(a,uint32(l1)+148)=aw+1
goto c
}
a:return
l: *_i32(a,uint32(c))=l3
F=0
Fn37099(m,F,l1,F,9736888,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l1)+148)
*_i32(a,uint32(l1)+148)=ay+1
goto c
m:G= *_i32(a,uint32(l2)+8)
if G!=0{h=G
goto e
}
p=l2
q:H= *_i32(a,uint32(p)+4)
if H!=0{h=H
goto e
}
I= *_i32(a,uint32(p))
if I!=0{p=I
goto q
}
goto n
o:d=h
r:e= *_i32(a,uint32(d)+80)
if e==0{goto f
}
i=0
aA=m.G0
j=aA-16
m.G0=j
if e==i{b=i
goto b
}
if l3==0{b=i
goto b
}
aB= *_i32(a,uint32(e)+4)
if aB==0{b=i
goto b
}
J= *_i32(a,uint32(e)+16)
K=base.I32_rotl(J,int32(15))
L=J^15104
N=int32(*_u8(a,uint32(l3)))
if N!=0{goto s
}
T=K
U=L
t:k=U*9
s=base.I32_rotl(T+k,int32(7))*5
if l4==0{v=s
w=k
goto g
}
V=int32(*_u8(a,uint32(l4)))
if V==0{v=s
w=k
goto g
}
t=l4+1
W=V
X=s
Y=k
u:u=(Y+W&255)*9
Z=base.I32_rotl(u+X,int32(7))*5
aa=int32(*_u8(a,uint32(t)))
if aa!=0{t=t+1
W=aa
X=Z
Y=u
goto u
}
v=Z
w=u
g:x=0
ab=w*9
ac=5
y=base.I32_rotl(v+ab,int32(7))*ac
z=y^ab+base.I32_rotl(y,int32(14))
A=z^y+base.I32_rotl(z,int32(26))
ad=A^z+base.I32_rotl(A,ac)
aC=Fn15170(m,e,l3,l4,x,ad^A+base.I32_rotl(ad,int32(24)),j+12)
a=m.M
aD= *_i32(a,uint32(j)+12)
if aD==x{b=x
goto b
}
aE= *_i32(a,uint32(aC)+16)
b=aE
b:m.G0=j+16
if b==0{goto f
}
*_i32(a,uint32(c)+16)=l3
aF= *(*int32)(unsafe.Add(a,_consts[261]))
aG= *(*int32)(unsafe.Add(a,_consts[262]))
m.T0[aG].(func(*base.Module,int32,int32,int32))(m,aF,9736105,c+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn37193(m,b,l1,l5)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
ae= *_i32(a,uint32(b)+4)
if ae!=0{goto v
}
w:a0= *_i32(a,uint32(d)+80)
Fn15187(m,a0,l3,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
ak= *_i32(a,uint32(b)+4)
if ak!=0{goto x
}
y:am= *_i32(a,uint32(b)+8)
if am!=0{goto z
}
A:a6= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[a6].(func(*base.Module,int32))(m,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
f:if d!=0{goto B
}
h:o=0
i:if o!=0{d=o
goto r
}
goto p
s:q=l3+1
O=N
P=K
Q=L
C:r=(Q+O&255)*9
R=base.I32_rotl(r+P,int32(7))*5
S=int32(*_u8(a,uint32(q)))
if S!=0{q=q+1
O=S
P=R
Q=r
goto C
}
T=R
U=r
goto t
v:l=ae
D:aJ= *_i32(a,uint32(l0)+4)
f=aJ
E:if f==0{goto F
}
aK= *_i32(a,uint32(f)+4)
af= *_i32(a,uint32(aK)+52)
aL= *_i32(a,uint32(af)+68)
ag= *_i32(a,uint32(l)+4)
ah= *_i32(a,uint32(ag)+52)
aM= *_i32(a,uint32(ah)+68)
if aL==aM{goto G
}
H:ai= *_i32(a,uint32(f))
if ai!=0{f=ai
goto E
}
aP= *(*int32)(unsafe.Add(a,_consts[133]))
n=m.T0[aP].(func(*base.Module,int32)int32)(m,8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if n!=0{goto I
}
aR= *(*int32)(unsafe.Add(a,_consts[263]))
aS= *(*int32)(unsafe.Add(a,_consts[264]))
m.T0[aS].(func(*base.Module,int32,int32,int32))(m,aR,9768470,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
J: *_i32(a,uint32(f))=n
d:aj= *_i32(a,uint32(l))
if aj!=0{l=aj
goto D
}
goto w
I: *_i64(a,uint32(n))=0
*_i32(a,uint32(n)+4)=ag
goto J
F:aU= *_i32(a,uint32(l)+4)
aV= *(*int32)(unsafe.Add(a,_consts[133]))
g=m.T0[aV].(func(*base.Module,int32)int32)(m,8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if g==0{goto K
}
*_i64(a,uint32(g))=0
*_i32(a,uint32(g)+4)=aU
*_i32(a,uint32(l0)+4)=g
goto d
G:aN= *_i32(a,uint32(af)+76)
aO= *_i32(a,uint32(ah)+76)
if aN==aO{goto d
}
goto H
K:aX= *(*int32)(unsafe.Add(a,_consts[263]))
aY= *(*int32)(unsafe.Add(a,_consts[264]))
m.T0[aY].(func(*base.Module,int32,int32,int32))(m,aX,9768470,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+4)=g
goto d
x:B=ak
L:al= *_i32(a,uint32(B))
a2= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[a2].(func(*base.Module,int32))(m,B)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if al!=0{B=al
goto L
}
goto y
z:C=am
M:an= *_i32(a,uint32(C))
a4= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[a4].(func(*base.Module,int32))(m,C)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if an!=0{C=an
goto M
}
goto A
B:ao= *_i32(a,uint32(d)+8)
if ao!=0{o=ao
goto i
}
D=d
N:ap= *_i32(a,uint32(D)+4)
if ap!=0{o=ap
goto i
}
aq= *_i32(a,uint32(D))
if aq!=0{D=aq
goto N
}
goto h
goto h
}
func Fn37193(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,b,d,e,h,i,j,ai,k,aj,D,E,F,G,q,H int32
var I,J,r,K,L,N,O,l,s,P,t,Q,R,S,u,T int32
var U,v,w,x,V,W,y,z,A,X,ak,al,am,c,an,ao int32
var ap,Y,n,aq,f,ar,Z,as,aa,ab,at,au,av,ac,aw,o int32
var ax,ay,az,aA,aB,aC,g,aD,aE,aF,aG,ad,ae,B,af,ag int32
var p,ah,aH,aI int32
C= *_i32(a,uint32(l0)+8)
if C!=0{goto i
}
j: *_i32(a,uint32(l0)+8)=0
return
i:b=C
k:if l1==0{goto c
}
d=l1
l:e= *_i32(a,uint32(d)+80)
if e==0{goto e
}
h= *_i32(a,uint32(b)+4)
i= *_i32(a,uint32(b)+8)
j=0
ai=m.G0
k=ai-16
m.G0=k
if e==j{c=j
goto b
}
if h==0{c=j
goto b
}
aj= *_i32(a,uint32(e)+4)
if aj==0{c=j
goto b
}
D= *_i32(a,uint32(e)+16)
E=base.I32_rotl(D,int32(15))
F=D^15104
G=int32(*_u8(a,uint32(h)))
if G!=0{goto m
}
N=E
O=F
n:l=O*9
s=base.I32_rotl(N+l,int32(7))*5
if i==0{v=s
w=l
goto f
}
P=int32(*_u8(a,uint32(i)))
if P==0{v=s
w=l
goto f
}
t=i+1
Q=P
R=s
S=l
o:u=(S+Q&255)*9
T=base.I32_rotl(u+R,int32(7))*5
U=int32(*_u8(a,uint32(t)))
if U!=0{t=t+1
Q=U
R=T
S=u
goto o
}
v=T
w=u
f:x=0
V=w*9
W=5
y=base.I32_rotl(v+V,int32(7))*W
z=y^V+base.I32_rotl(y,int32(14))
A=z^y+base.I32_rotl(z,int32(26))
X=A^z+base.I32_rotl(A,W)
ak=Fn15170(m,e,h,i,x,X^A+base.I32_rotl(X,int32(24)),k+12)
a=m.M
al= *_i32(a,uint32(k)+12)
if al==x{c=x
goto b
}
am= *_i32(a,uint32(ak)+16)
c=am
b:m.G0=k+16
if c==0{goto e
}
an= *_i32(a,uint32(b)+4)
ao= *_i32(a,uint32(b)+8)
Fn37189(m,c,l1,d,an,ao,l2+1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Y= *_i32(a,uint32(c)+4)
if Y==0{goto c
}
n=Y
p:aq= *_i32(a,uint32(l0)+4)
f=aq
q:if f==0{goto r
}
ar= *_i32(a,uint32(f)+4)
Z= *_i32(a,uint32(ar)+52)
as= *_i32(a,uint32(Z)+68)
aa= *_i32(a,uint32(n)+4)
ab= *_i32(a,uint32(aa)+52)
at= *_i32(a,uint32(ab)+68)
if as==at{goto s
}
t:ac= *_i32(a,uint32(f))
if ac!=0{f=ac
goto q
}
aw= *(*int32)(unsafe.Add(a,_consts[133]))
o=m.T0[aw].(func(*base.Module,int32)int32)(m,8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if o!=0{goto u
}
ay= *(*int32)(unsafe.Add(a,_consts[263]))
az= *(*int32)(unsafe.Add(a,_consts[264]))
m.T0[az].(func(*base.Module,int32,int32,int32))(m,ay,9768470,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
v: *_i32(a,uint32(f))=o
d:ad= *_i32(a,uint32(n))
if ad!=0{n=ad
goto p
}
c:ah= *_i32(a,uint32(b))
aH= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[aH].(func(*base.Module,int32))(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if ah!=0{b=ah
goto k
}
goto j
e:if d!=0{goto w
}
g:p=0
h:if p!=0{d=p
goto l
}
goto c
m:q=h+1
H=G
I=E
J=F
x:r=(J+H&255)*9
K=base.I32_rotl(r+I,int32(7))*5
L=int32(*_u8(a,uint32(q)))
if L!=0{q=q+1
H=L
I=K
J=r
goto x
}
N=K
O=r
goto n
a:return
u: *_i64(a,uint32(o))=0
*_i32(a,uint32(o)+4)=aa
goto v
r:aB= *_i32(a,uint32(n)+4)
aC= *(*int32)(unsafe.Add(a,_consts[133]))
g=m.T0[aC].(func(*base.Module,int32)int32)(m,8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if g==0{goto y
}
*_i64(a,uint32(g))=0
*_i32(a,uint32(g)+4)=aB
*_i32(a,uint32(l0)+4)=g
goto d
s:au= *_i32(a,uint32(Z)+76)
av= *_i32(a,uint32(ab)+76)
if au==av{goto d
}
goto t
y:aE= *(*int32)(unsafe.Add(a,_consts[263]))
aF= *(*int32)(unsafe.Add(a,_consts[264]))
m.T0[aF].(func(*base.Module,int32,int32,int32))(m,aE,9768470,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+4)=g
goto d
w:ae= *_i32(a,uint32(d)+8)
if ae!=0{p=ae
goto h
}
B=d
z:af= *_i32(a,uint32(B)+4)
if af!=0{p=af
goto h
}
ag= *_i32(a,uint32(B))
if ag!=0{B=ag
goto z
}
goto g
goto g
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
