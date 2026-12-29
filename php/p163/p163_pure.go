//go:build !arm64 && !amd64

package p163
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p162"
"unsafe"
)
func Fn544(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,Y,b,i,Z,p,aa,ab,w,x,ac,q,y,j,z,A int32
var ad,ae,af,r,ag,B,ah,ai,s,aj,C,ak,al,D,E,t int32
var u,v,F,G,H,I,am,an,J,d,ao,ap,K,aq,L,ar int32
var as,at,au,k,av,N,aw,g,ax,l,ay,az,aA,aB,aC,aD int32
var aE,aF,O,aG,aH,P,c,aI,Q,aJ,aK,R,aL,h,aM,aN int32
var aO,e,S,aP,T,U,aQ,f,V,aR,n,aS,aT,W,aU,aV int32
var X,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7 int64
o=0
Y=m.G0
b=Y-48
m.G0=b
*_i32(a,uint32(b)+44)=o
*_i64(a,uint32(b)+32)=1
*_i64(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)= -2
i= *_i32(a,uint32(l0)+28)
if uint32(i-7)<=4294967291{goto i
}
p=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa==6{goto j
}
w=1
x=Fn11520(m,p,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if x!=0{q=x
goto e
}
t=p
u=w
v=4
f:F=t
G=v
H=u
I=9
k:Fn11503(m,I,H,0,G,F)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d:m.G0=b+48
return
c:a2= *_i64(a,uint32(b)+16)
if uint64(a2-2147483648)<=18446744069414584319{goto l
}
J=0
d=Fn577(m,l0+80,J,9844351,J,3)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if d==0{goto m
}
L= *_i32(a,uint32(b)+44)
if L!=0{goto n
}
a3= *_i64(a,uint32(b)+32)
at=Fn591(m,a3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
k=at
o:if k!=0{goto g
}
a4= *_i64(a,uint32(b)+32)
if a4==0{goto g
}
Fn18570(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
N=0
Fn10898(m,N,2,8775899,N)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
i:Fn11502(m,3,6)
a=m.M
Z=m.ExcPending
if Z==0{F=o
G=0
H=o
I=1
goto k
}
a:return
e:y= *_i32(a,uint32(q)+16)
if i==3{goto c
}
j=l0+96
z=int32(*_u8(a,uint32(l0)+104))
if z!=6{goto p
}
af= *_i32(a,uint32(j))
*_i32(a,uint32(b)+44)=af
h:if uint32(i)<5{goto c
}
r=l0+112
ag=int32(*_u8(a,uint32(l0)+120))
if ag==4{goto q
}
B=5
ah=Fn11526(m,r,b+24,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{D=r
E=B
goto r
}
s:if i!=6{goto c
}
s=l0+128
aj=int32(*_u8(a,uint32(l0)+136))
if aj==4{goto t
}
C=6
ak=Fn11526(m,s,b+16,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto c
}
D=s
E=C
r:t=D
u=E
v=0
goto f
j:ab= *_i32(a,uint32(p))
q=ab
goto e
p:A=4
if z==A{goto u
}
ad=Fn11533(m,j,b+44,b+32,4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto h
}
t=j
u=A
v=28
goto f
u: *_i32(a,uint32(b)+44)=0
aZ= *_i64(a,uint32(j))
*_i64(a,uint32(b)+32)=aZ
goto h
q:a0= *_i64(a,uint32(r))
*_i64(a,uint32(b)+24)=a0
goto s
t:a1= *_i64(a,uint32(s))
*_i64(a,uint32(b)+16)=a1
goto c
l:Fn11511(m,6,8841438,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto d
m:ap= *(*int32)(unsafe.Add(a,_consts[0]))
if ap==0{goto v
}
w: *_i32(a,uint32(l1)+8)=2
goto d
v:K=0
Fn10898(m,K,2,8415754,K)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto w
g:g=Fn17984(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if g==0{goto x
}
l=0
ay=Fn18449(m,g,b+12,k,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{e=l
goto b
}
aA= *_i32(a,uint32(b)+12)
a5= *_i64(a,uint32(b)+24)
aB=Fn545(m,aA,d,a5)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{e=l
goto b
}
aD= *_i32(a,uint32(b)+12)
a6= *_i64(a,uint32(b)+24)
a7= *_i64(a,uint32(b)+16)
aE=Fn546(m,aD,d,a6,a7)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{e=l
goto b
}
O=q+20
aG=Fn18455(m,g,0,b+8,O,y)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{e=l
goto b
}
P= *_i32(a,uint32(b)+8)
c=Fn11462(m,(P+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(c)+16)=P
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
Q=c+20
aJ=Fn18455(m,g,Q,b+8,O,y)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{e=c
goto b
}
R= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+16)=R
aL=0
*_u8(a,uint32(R+Q))=uint8(aL)
h= *_i32(a,uint32(l0)+64)
aM= *_i32(a,uint32(h)+24)
if aM!=0{goto y
}
Fn13804(m,h+8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(h)+16)=262
*_i32(a,uint32(h)+8)=c
z:X=3
A: *_i32(a,uint32(l1)+8)=X
Fn17985(m,g)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn592(m,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn18570(m,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto d
n:ar=Fn590(m,L+20)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
k=ar
goto o
b:S=Fn17917(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if S!=0{goto B
}
C:Fn11415(m,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
X=2
goto A
x:e=0
goto b
y:Fn11619(m,h,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto z
B:T= *(*int32)(unsafe.Add(a,_consts[1]))
if T==0{goto D
}
f=T
E:V=S
F:aR= *_i32(a,uint32(f)+64)
n=base.I32_rem_s(aR+1,int32(16))
*_i32(a,uint32(f)+64)=n
aS= *_i32(a,uint32(f)+68)
if aS==n{goto G
}
H: *_i32(a,uint32(f+n<<2))=V
W=Fn17917(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if W!=0{V=W
goto F
}
goto C
D:U=Fn11492(m,1,72)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=U
f=U
goto E
G:aT=base.I32_rem_s(base.I32_extend8_s(n+1),int32(16))
*_i32(a,uint32(f)+68)=aT
goto H
}
func Fn1273(m*base.Module,l0 int32,l1 int32){a:=m.M
var ao,ap,aq,b,I,x,J,ar,K,as,at,L,N,O,P,au int32
var av,aw,ax,Q,e,ay,i,az,R,aA,y,z,S,T,U,j int32
var V,k,W,aB,aC,aD,A,aE,l,aF,n,X,aG,Y,aH,aI int32
var aJ,Z,o,p,g,d,aK,aL,q,aM,aa,aN,B,C,ab,ac int32
var ad,r,ae,s,af,aO,D,aP,aQ,aR,E,aS,aT,aU,ag,aV int32
var t,f,u,aW,aX,v,ah,aY,ai,aZ,c,a0,F,a1,a2,G int32
var a3,a4,a5,H,a6,a7,a8,aj,a9,ba,bb,ak,bc,bd,al int32
var be,bf,am,bg,h,an,w int64
ao=m.G0
ap=m.G4
if ao-ap<65536{goto m
}
aq=m.G0
b=aq-32
m.G0=b
*_i64(a,uint32(b)+24)=0
I= *_i32(a,uint32(l0)+28)
if I==3{goto n
}
A=I
o:if A&-2!=2{goto p
}
n=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if X!=6{goto q
}
aJ= *_i32(a,uint32(n))
Z=aJ
r:o=Z
p=0
s:g=l0- -64
d= *(*int32)(unsafe.Add(a,_consts[2]))
aK=int32(*_u8(a,uint32(l0)+72))
if aK==8{goto t
}
D=d
u:if D==0{goto v
}
aQ= *_i32(a,uint32(D)+4)
Fn11503(m,3,2,aQ+20,0,g)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b:m.G0=b+32
return
m:base.Wasm_trap_unreachable()
for{}
c:am= *_i64(a,uint32(b)+24)
if uint64(am-2147483648)<=18446744069414584319{goto w
}
aX= *_i32(a,uint32(u))
v= *_i32(a,uint32(aX-8))
if v==0{goto x
}
if f!=0{goto y
}
c=t
h=am
z:if h==0{goto A
}
a0= *_i32(a,uint32(v)+44)
F= *_i32(a,uint32(a0))
a1=Fn37990(m,F,9139580)
a=m.M
if a1==0{goto B
}
a2=Fn37990(m,F,8942906)
a=m.M
if a2!=0{G=9050426
goto k
}
if-2<h{w=h
goto e
}
G=9427620
k: *_i32(a,uint32(b)+16)=F
Fn10898(m,0,8,G,b+16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
an=0
*_i64(a,uint32(b)+24)=an
w=an
e:a4= *_i32(a,uint32(v)+44)
a5= *_i32(a,uint32(a4)+16)
H=m.T0[a5].(func(*base.Module,int32,int32,int32)int32)(m,v,c,base.I32_wrap_i64(w))
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if H==0{goto C
}
if f==0{goto f
}
ba=int32(*_u8(a,uint32(c)+4))
if ba&64!=0{goto f
}
bb= *_i32(a,uint32(c))
ak=bb-1
*_i32(a,uint32(c))=ak
if ak!=0{goto f
}
Fn11415(m,c)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
f: *_i32(a,uint32(l1))=H
bd= *_i32(a,uint32(H)+4)
if bd&64!=0{goto D
}
al=262
E: *_i32(a,uint32(l1)+8)=al
goto b
n:x=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J!=6{goto F
}
at= *_i32(a,uint32(x))
L=at
G:N=L
O=0
H:P=l0- -64
au=int32(*_u8(a,uint32(l0)+72))
if au==4{goto I
}
av=Fn11526(m,P,b+24,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto d
}
J:ax=int32(*_u8(a,uint32(l0)+88))
if ax!=8{goto d
}
Q=l0+80
e= *(*int32)(unsafe.Add(a,_consts[2]))
if e==0{goto l
}
ay= *_i32(a,uint32(Q))
i= *_i32(a,uint32(ay)+16)
if i==e{goto l
}
az=int32(*_u8(a,uint32(e)+16))
if az&1!=0{goto K
}
U=i
L:j= *_i32(a,uint32(U)+8)
V=base.B2i32(j==e)
if j==e{k=V
goto g
}
if j!=0{U=j
goto L
}
k=V
g:W=k
M:if W==0{goto d
}
l:Fn13870(m,8192,9042790,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[0]))
if aC!=0{goto b
}
t=N
f=O
u=Q
goto c
d:aD= *_i32(a,uint32(l0)+28)
A=aD
goto o
F:if J==7{goto N
}
K=Fn11520(m,x,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if K==0{goto d
}
L=K
goto G
N:ar= *_i32(a,uint32(x))
N=0
O=ar
goto H
a:return
I:be= *_i64(a,uint32(P))
*_i64(a,uint32(b)+24)=be
goto J
K:R= *_i32(a,uint32(i)+312)
if R==0{goto O
}
aA= *_i32(a,uint32(i)+328)
y=aA
z=R-1
P:S= *_i32(a,uint32(y))
T=base.B2i32(S==e)
if S==e{k=T
goto g
}
if z!=0{y=y+4
z=z-1
goto P
}
k=T
goto g
O:W=0
goto M
p:Fn11502(m,2,3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
q:if X==7{goto Q
}
Y=Fn11520(m,n,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if Y!=0{Z=Y
goto r
}
Fn11503(m,9,1,0,26,n)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
Q:aG= *_i32(a,uint32(n))
o=0
p=aG
goto s
h:if A==2{t=o
f=p
u=g
goto c
}
E=l0+80
aS=int32(*_u8(a,uint32(l0)+88))
if aS==4{goto R
}
aT=Fn11526(m,E,b+24,3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{t=o
f=p
u=g
goto c
}
ag=0
Fn11503(m,9,3,ag,ag,E)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
t:if d==0{goto h
}
aL= *_i32(a,uint32(g))
q= *_i32(a,uint32(aL)+16)
if q==d{goto h
}
aM=int32(*_u8(a,uint32(d)+16))
if aM&1!=0{goto S
}
ad=q
T:r= *_i32(a,uint32(ad)+8)
ae=base.B2i32(r==d)
if r==d{s=ae
goto i
}
if r!=0{ad=r
goto T
}
s=ae
i:af=s
U:if af!=0{goto h
}
aO= *(*int32)(unsafe.Add(a,_consts[2]))
D=aO
goto u
S:aa= *_i32(a,uint32(q)+312)
if aa==0{goto V
}
aN= *_i32(a,uint32(q)+328)
B=aN
C=aa-1
W:ab= *_i32(a,uint32(B))
ac=base.B2i32(ab==d)
if ab==d{s=ac
goto i
}
if C!=0{B=B+4
C=C-1
goto W
}
s=ac
goto i
V:af=0
goto U
v:Fn11503(m,9,2,0,18,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
R:bf= *_i64(a,uint32(E))
*_i64(a,uint32(b)+24)=bf
t=o
f=p
u=g
goto c
w: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,3,9101494,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
x:ah=0
Fn13876(m,ah,9049024,ah)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
y:ai=Fn1272(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ai==0{goto b
}
bg= *_i64(a,uint32(b)+24)
c=ai
h=bg
goto z
A:w=0
goto e
B:if 0<=h{w=h
goto e
}
G=9427684
goto k
C:if f==0{goto j
}
a7=int32(*_u8(a,uint32(c)+4))
if a7&64!=0{goto j
}
a8= *_i32(a,uint32(c))
aj=a8-1
*_i32(a,uint32(c))=aj
if aj!=0{goto j
}
Fn11415(m,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
j: *_i32(a,uint32(l1)+8)=2
goto b
D:al=6
goto E
}
func Fn3486(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,Y,c,w,Z,x,aa,y,ab,z,A,B,C,ac,k,D int32
var l,ad,g,ae,E,F,q,af,i,G,n,H,ag,I,J,K int32
var b,d,e,L,f,N,ah,ai,j,o,O,P,aj,r,ak,s int32
var h,al,am,an,ao,ap,Q,aq,R,ar,S,T,as,at,au,U int32
var av,t,aw,ax,ay,az,V,u,aA,aB,W,X,v,aC,aD,aE int32
_,_=am,aA
p=0
Y=m.G0
c=Y-80
m.G0=c
w=1
Z= *_i32(a,uint32(l0)+28)
if Z!=w{goto h
}
y=l0+48
ab=int32(*_u8(a,uint32(l0)+56))
if ab==7{goto i
}
z=y
A=9
B=6
C=1
j:Fn11503(m,A,C,0,B,z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=c+80
return
i:k= *_i32(a,uint32(y))
D= *_i32(a,uint32(l0)+16)
l=D-16
Fn3105(m,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g= *_i32(a,uint32(k)+24)
if g==0{goto k
}
E=g<<6
if 67108863<uint32(g){goto l
}
F=E|4
m:q=Fn34278(m,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if q==0{f=p
goto d
}
*_i32(a,uint32(q))=g
i=q+4
G=g&7
if G!=0{goto n
}
K=i
o:if uint32((g-1)&67108863)<7{f=i
goto d
}
b=K
p:d=2
*_u16(a,uint32(b+452))=uint16(d)
e=26254004
*_i32(a,uint32(b+448))=e
*_u16(a,uint32(b+388))=uint16(d)
*_i32(a,uint32(b+384))=e
*_u16(a,uint32(b+324))=uint16(d)
*_i32(a,uint32(b+320))=e
*_u16(a,uint32(b+260))=uint16(d)
*_i32(a,uint32(b+256))=e
*_u16(a,uint32(b+196))=uint16(d)
*_i32(a,uint32(b+192))=e
*_u16(a,uint32(b+132))=uint16(d)
*_i32(a,uint32(b+128))=e
*_u16(a,uint32(b+68))=uint16(d)
*_i32(a,uint32(b- -64))=e
*_u16(a,uint32(b+4))=uint16(d)
*_i32(a,uint32(b))=e
L=b+512
if L!=i+E{b=L
goto p
}
f=i
d:N= *_i32(a,uint32(k)+20)
if N!=0{goto q
}
r: *_i32(a,uint32(c)+76)=0
as=2
*_u16(a,uint32(c)+16)=uint16(as)
*_i32(a,uint32(c)+12)=26254004
at= *_i32(a,uint32(D-8))
Fn32267(m,at,f,g,c+12,c+76)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
U= *_i32(a,uint32(c)+76)
if 0<U{goto s
}
t=Fn3116(m,c+12,c+76)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if t==0{goto t
}
*_i32(a,uint32(l1))=t
az=int32(*_u8(a,uint32(t)+4))
if az&64!=0{goto u
}
V=262
v:u=V
e: *_i32(a,uint32(l1)+8)=u
aA=Fn35521(m,c+12)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f:if f==0{goto b
}
W=f-4
X= *_i32(a,uint32(W))
if X!=0{goto w
}
g:Fn33742(m,W)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
h:x=1
Fn11502(m,x,x)
a=m.M
aa=m.ExcPending
if aa==0{z=p
A=w
B=p
C=0
goto j
}
a:return
k: *_i32(a,uint32(l1)+8)=6
ae= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l1))=ae
goto b
l:F= -1
goto m
n:n=i
H=G
x:ag=2
*_u16(a,uint32(n+4))=uint16(ag)
*_i32(a,uint32(n))=26254004
I=n- -64
J=H-1
if J!=0{n=I
H=J
goto x
}
K=I
goto o
q:ah= *_i32(a,uint32(k)+8)
ai= *_i32(a,uint32(k)+16)
j=ai
o=0
O=N
y:P=int32(*_u8(a,uint32(j+8)))
if P!=0{goto z
}
S=o
A:T=O-1
if T!=0{j=j+(32-ah<<2&16)
o=S
O=T
goto y
}
goto r
z: *_i32(a,uint32(c)+12)=0
if P==6{goto B
}
r=Fn13649(m,j)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if r==0{goto f
}
s=r
h=r
C:al= *_i32(a,uint32(s)+16)
am=Fn3115(m,f+o<<6,s+20,al,c+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if h==0{goto c
}
ao=int32(*_u8(a,uint32(h)+4))
if ao&64!=0{goto c
}
ap= *_i32(a,uint32(h))
Q=ap-1
*_i32(a,uint32(h))=Q
if Q!=0{goto c
}
Fn11415(m,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c:R= *_i32(a,uint32(c)+12)
if 0<R{goto D
}
S=o+1
goto A
B:aj= *_i32(a,uint32(j))
s=aj
h=0
goto C
D:Fn3102(m,l,R,9382855)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto f
s:Fn3102(m,l,U,8459872)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u=2
goto e
t:ax= *_i32(a,uint32(c)+76)
Fn3102(m,l,ax,9370394)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
u=2
goto e
u:V=6
goto v
w:v=X<<6+f+ -64
E:aC=Fn35521(m,v)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=f{v=v+ -64
goto E
}
goto g
goto g
}
func Fn3631(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,R,b,S,s,T,t,U,j,u,v,w,V,W,x,y int32
var z,A,X,B,Y,n,Z,aa,c,ab,C,ac,ad,ae,g,h int32
var D,E,k,e,F,af,G,ag,H,ah,ai,I,aj,ak,o,J int32
var p,d,al,am,K,an,L,N,O,ao,q,ap,f,aq,i,ar int32
var P,as int32
var Q,at,r int64
l=0
R=m.G0
b=R-32
m.G0=b
Fn3096(m,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i64(a,uint32(b)+16)= -1
s=1
T= *_i32(a,uint32(l0)+28)
if T!=s{goto h
}
j=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==6{goto i
}
if u==4{goto j
}
w=1
V=Fn11533(m,j,b+24,b+16,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto k
}
x=j
y=w
z=9
A=28
l:Fn11503(m,z,y,0,A,x)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:m.G0=b+32
return
a:return
d:Z=Fn3575(m,b+28,n,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z== -1{goto m
}
c= *_i32(a,uint32(b)+28)
if uint32(c)<=55295{goto n
}
if uint32(c)<=65535{goto o
}
if 1114111<uint32(c){g=3596
goto b
}
if 919551<uint32(c){g=13540
goto b
}
ad=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[4])))
ae=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+ad<<1)+uint32(_consts[5])))
g=c&31+ae<<2
b:h=int32(*_u16(a,uint32(g<<1)+uint32(_consts[5])))
if h&8==0{goto p
}
D=3
E=int32(uint32(h)>>(uint(D)%32))&8190
k=E+26021906
e=int32(*_u16(a,uint32(E)+uint32(_consts[6])))
if h&D!=1{goto f
}
if e&16==0{goto f
}
F=int32(*_u8(a,uint32(e&15)+uint32(_consts[7])))
if e&256!=0{goto q
}
af=int32(*_u16(a,uint32(k+F<<1)))
o=af
r:if e&1024!=0{goto s
}
J=o
t:p=J+c
g:d=p
e:al= *_i32(a,uint32(b)+24)
if al!=0{goto u
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
goto c
k:at= *_i64(a,uint32(b)+16)
Y= *_i32(a,uint32(b)+24)
n=Y
r=at
goto d
i:B= *_i32(a,uint32(j))
*_i32(a,uint32(b)+24)=B
n=B
r= -1
goto d
h:t=1
Fn11502(m,t,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
x=l
y=l
z=s
A=0
goto l
j:v=0
*_i32(a,uint32(b)+24)=v
Q= *_i64(a,uint32(j))
*_i64(a,uint32(b)+16)=Q
n=v
r=Q
goto d
m: *_i32(a,uint32(l1)+8)=1
goto c
n:ab=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[5])))
g=c&31+ab<<2
goto b
o:if uint32(c)<56320{goto v
}
C=0
w:ac=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+C)+uint32(_consts[5])))
g=c&31+ac<<2
goto b
v:C=640
goto w
p:if h&3!=1{p=c
goto g
}
d=c+base.I32_extend16_s(h)>>7
goto e
q:I=k+F<<2
aj=int32(*_u16(a,uint32(I)))
ak=int32(*_u16(a,uint32(I)+2))
o=aj<<16|ak
goto r
f:if e&4==0{p=c
goto g
}
G=int32(*_u8(a,uint32(e&3)+uint32(_consts[7])))
if e&256!=0{H=k+G<<2
ah=int32(*_u16(a,uint32(H)))
ai=int32(*_u16(a,uint32(H)+2))
d=ah<<16|ai
goto e
}
ag=int32(*_u16(a,uint32(k+G<<1)))
d=ag
goto e
s:J=0-o
goto t
u:if uint32(d)<=127{goto x
}
if uint32(d)<=2047{goto y
}
if uint32(d)<=65535{goto z
}
an=int32(uint32(d)>>12)&63|128
*_u8(a,uint32(b)+12)=uint8(an)
L=b+13
N=int32(uint32(d)>>18)| -16
O=3
A:ao=int32(uint32(d)>>6)&63|128
*_u8(a,uint32(L))=uint8(ao)
*_u8(a,uint32(b)+11)=uint8(N)
q=O
B:ap=d&63|128
*_u8(a,uint32(b+11+q))=uint8(ap)
f=q+1
C:aq=0
*_u8(a,uint32(f+(b+11)))=uint8(aq)
i=Fn11462(m,(f+28)&56)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(i)+16)=f
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
P=i+20
if f!=0{goto D
}
E: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
as=0
*_u8(a,uint32(f+P))=uint8(as)
goto c
x: *_u8(a,uint32(b)+11)=uint8(d)
f=1
goto C
y:am=int32(uint32(d)>>6)|192
*_u8(a,uint32(b)+11)=uint8(am)
q=1
goto B
z:K=12
L=b+K
N=int32(uint32(d)>>(uint(K)%32))| -32
O=2
goto A
D:base.MemoryCopy(m,P,b+11,f)
goto E
}
func Fn3732(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,F,G,H,I,J,K,b,t,L,N,j,O,g,u int32
var n,P,d,Q,R,k,S,v,T,U,V,W,w,X,Y,x int32
var Z,o,aa,ab,ac,ad,ae,af,ag,p,ah,ai,f,aj,ak,y int32
var z,al,A,B,C,q,am,an,ao,ap,r,s,l,D,h,aq int32
var ar,as,at,E,au,av,aw,i,ax,ay,az int32
var aA int64
_=T
e=m.G0
c=e+ -64
m.G0=c
F= *_i32(a,uint32(l0)+28)
G= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(c)+20)=G
*_i32(a,uint32(c)+24)=e+ -20
*_i32(a,uint32(e+-32))=e+ -16
*_i32(a,uint32(c)+16)=e+ -4
*_i32(a,uint32(c)+28)=e+ -24
H=Fn11538(m,F,8785245,e+-48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto b
}
J= *_i32(a,uint32(c)+60)
K= *_i32(a,uint32(J))
b= *_i32(a,uint32(K-24))
if b==0{goto e
}
N= *_i32(a,uint32(c)+48)
j=e+ -28
O=m.G0
g=O-16
m.G0=g
u=e+ -24
n=g+12
P=m.G0
d=P-32
m.G0=d
*_i64(a,uint32(d)+24)=0
if b!=0{goto f
}
Fn37790(m,9260851,9123575,95,8829117)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c- -64
return
a:return
e:t=0
Fn13876(m,t,9048938,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
c:m.G0=g+16
if i!=0{goto g
}
*_i32(a,uint32(l1)+8)=4
aA=int64(*_i32(a,uint32(c)+36))
*_i64(a,uint32(l1))=aA
goto b
h:if o!=0{i=o
goto c
}
ae= *_i32(a,uint32(g)+12)
af=Fn35910(m,b,ae,0,g+8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!= -1{goto i
}
j:ah= *_i32(a,uint32(b)+4)
i=ah
goto c
k:Fn37790(m,9260558,9123575,98,8829117)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:Fn37790(m,9260634,9123575,97,8829117)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:Fn37790(m,9560263,9123575,96,8829117)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Q= *_i32(a,uint32(b))
R=int32(*_u16(a,uint32(Q)+48))
if R!=2{goto m
}
if u==0{goto l
}
if n==0{goto k
}
*_i32(a,uint32(n))= -1
k=Fn36072(m,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if k==0{goto n
}
*_i32(a,uint32(d)+12)=N
*_i32(a,uint32(d)+8)=129
*_i32(a,uint32(d)+4)=u
*_i32(a,uint32(d))=128
T=Fn36067(m,k,8390504,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn36076(m,k,d+24,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<0{goto o
}
X=Fn35923(m,b,9424207,d+24,0,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x=X
p:Fn36070(m,k,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
o=x
q:m.G0=d+32
goto h
n:v= -10
*_i32(a,uint32(b)+4)=v
o=v
goto q
o:w= -3
*_i32(a,uint32(b)+4)=w
x=w
goto p
r:ai=m.G0
f=ai-16
m.G0=f
*_i32(a,uint32(f)+12)=0
if b!=0{goto s
}
Fn37790(m,9260851,9123575,37,8829157)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:p= *_i32(a,uint32(g)+8)
if p!=0{goto r
}
goto j
t:E= *_i32(a,uint32(g)+8)
if h!=0{goto u
}
av=Fn35914(m,b,E,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
i=av
goto c
v:Fn37790(m,9260668,9123575,40,8829157)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:Fn37790(m,9260433,9123575,39,8829157)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn37790(m,9560263,9123575,38,8829157)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:aj= *_i32(a,uint32(b))
ak=int32(*_u16(a,uint32(aj)+48))
if ak!=2{goto x
}
if p==0{goto w
}
if j==0{goto v
}
y=0
*_i32(a,uint32(j))=y
z=Fn35925(m,b,p,y,f+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if z!=0{h=z
goto d
}
A= *_i32(a,uint32(b)+4)
if A!=0{h=A
goto d
}
B= *_i32(a,uint32(f)+12)
if B==0{goto y
}
q=Fn36074(m,B)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if q!=0{goto z
}
r= -10
A: *_i32(a,uint32(b)+4)=r
s=r
B:l= *_i32(a,uint32(f)+12)
if l==0{h=s
goto d
}
if l!=0{goto C
}
D:h=s
d:m.G0=f+16
goto t
y:C= -4
*_i32(a,uint32(b)+4)=C
h=C
goto d
z: *_i32(a,uint32(f))=j
an=Fn36063(m,q,8390191,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn36070(m,q,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if an==129{s=0
goto B
}
*_i32(a,uint32(j))=0
r= -4
goto A
C:D= *_i32(a,uint32(l)+4)
if D!=0{goto E
}
F:Fn38023(m,l)
a=m.M
goto D
E:Fn38023(m,D)
a=m.M
goto F
u:Fn35911(m,E)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
i=h
goto c
g:ax=Fn35913(m,i)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(c)+4)=i
*_i32(a,uint32(c))=ax
Fn10898(m,0,2,9536425,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4469(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,R,b,u,v,S,o,T,w,U,V,p,x,y,z,W int32
var A,B,C,D,E,F,G,X,Y,k,l,Z,H,I,f,aa int32
var ab,J,ac,ad,e,ae,af,q,K,L,ag,ah,ai,r,aj,ak int32
var al,am,g,an,ao,ap,aq,N,O,ar,P,as,j,at,au,d int32
var av,aw,n,s,t,ax,ay,az,aA,h,aB,Q int32
var aC,c,aD,aE int64
_,_=aj,ao
i=0
R=m.G0
b=R-32
m.G0=b
u= *_i32(a,uint32(l0)+28)
if uint32(u-3)<=4294967293{goto h
}
o=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T==4{goto i
}
w=1
U=Fn11526(m,o,b+16,w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto f
}
A=o
B=w
C=0
j:D=9
E=A
F=C
G=B
k:Fn11503(m,D,G,0,F,E)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g:m.G0=b+32
return
c:c= *_i64(a,uint32(b)+16)
l=Fn4414(m,k,2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if l==0{goto b
}
H= *_i32(a,uint32(l))
switch H+1{case 0,1,2,3,4,5,6,27,28,42,43,44,45,46,80,81,82:goto l
default:}
if 1114111<uint64(c){goto b
}
if uint32(H-21)<=4{goto m
}
r=0
*_u8(a,uint32(b)+24)=uint8(r)
aj=27983540
ak= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[9]))=r
*_u8(a,uint32(b)+27)=uint8(c)
aD=int64(uint64(c)>>8)
*_u8(a,uint32(b)+26)=uint8(aD)
aE=int64(uint64(c)>>16)
*_u8(a,uint32(b)+25)=uint8(aE)
*_i32(a,uint32(b)+28)=r
al= *(*int32)(unsafe.Add(a,_consts[10]))
am= *(*int32)(unsafe.Add(a,_consts[11]))
g=Fn4756(m,b+24,4,23247256,l,al,am,b+28)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=27983540
ap= *(*int32)(unsafe.Add(a,_consts[9]))
aq= *_i32(a,uint32(b)+28)
N=ap+aq
*(*int32)(unsafe.Add(a,_consts[9]))=N
if N==0{j=g
goto e
}
O= *_i32(a,uint32(g)+4)
if O&64!=0{j=0
goto e
}
ar= *_i32(a,uint32(g))
P=ar-1
*_i32(a,uint32(g))=P
if P!=0{j=0
goto e
}
if O&128!=0{goto n
}
Fn11415(m,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
o:j=0
e: *(*int32)(unsafe.Add(a,_consts[9]))=ak
if j==0{goto b
}
h=j
d: *_i32(a,uint32(l1))=h
aB= *_i32(a,uint32(h)+4)
if aB&64!=0{goto p
}
Q=262
q: *_i32(a,uint32(l1)+8)=Q
goto g
r:Y= *_i32(a,uint32(p))
k=Y
goto c
h:v=1
Fn11502(m,v,2)
a=m.M
S=m.ExcPending
if S==0{D=v
E=i
F=i
G=i
goto k
}
a:return
f:if u==1{k=i
goto c
}
p=l0- -64
x=int32(*_u8(a,uint32(l0)+72))
if x==6{goto r
}
if x==1{k=i
goto c
}
y=2
z=Fn11520(m,p,y)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if z!=0{k=z
goto c
}
A=p
B=y
C=5
goto j
i:aC= *_i64(a,uint32(o))
*_i64(a,uint32(b)+16)=aC
goto f
s:d=Fn11437(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=0
*_u8(a,uint32(d)+24)=uint8(aw)
*_i32(a,uint32(d)+16)=4
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
n=base.I32_wrap_i64(c)
s=63
t=128
ax=n&s|t
*_u8(a,uint32(d)+23)=uint8(ax)
ay=int32(uint32(n)>>18)|240
*_u8(a,uint32(d)+20)=uint8(ay)
az=int32(uint32(n)>>6)&s|t
*_u8(a,uint32(d)+22)=uint8(az)
aA=int32(uint32(n)>>12)&s|t
*_u8(a,uint32(d)+21)=uint8(aA)
h=d
goto d
b: *_i32(a,uint32(l1)+8)=2
goto g
l:at= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=at
Fn13880(m,8857364,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
m:if c&2095104==55296{goto b
}
if uint64(c)<=127{goto t
}
if uint64(c)<=2047{goto u
}
if 65535<uint64(c){goto s
}
e=Fn11436(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=0
*_u8(a,uint32(e)+23)=uint8(af)
*_i32(a,uint32(e)+16)=3
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
q=base.I32_wrap_i64(c)
K=63
L=128
ag=q&K|L
*_u8(a,uint32(e)+22)=uint8(ag)
ah=int32(uint32(q)>>12)|224
*_u8(a,uint32(e)+20)=uint8(ah)
ai=int32(uint32(q)>>6)&K|L
*_u8(a,uint32(e)+21)=uint8(ai)
h=e
goto d
t:I= *_i32(a,uint32(base.I32_wrap_i64(c)<<2)+uint32(_consts[12]))
if I==0{goto b
}
h=I
goto d
u:f=Fn11436(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=0
*_u8(a,uint32(f)+22)=uint8(ab)
*_i32(a,uint32(f)+16)=2
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
J=base.I32_wrap_i64(c)
ac=J&63|128
*_u8(a,uint32(f)+21)=uint8(ac)
ad=int32(uint32(J)>>6)|192
*_u8(a,uint32(f)+20)=uint8(ad)
h=f
goto d
n:Fn38023(m,g)
a=m.M
goto o
p:Q=6
goto q
}
func Fn4577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,l,n,D,E,F,G,H,I,w,af,ag,J,K,x,y int32
var z,L,c,j,A,b,ah,N,ai,o,O,P,p,q,aj,ak int32
var Q,f,g,al,am,an,ao,R,k,S,T,U,V,e,ap,B int32
var r,s,W,X,Y,Z,aa,ab,C,aq,ar,ac,ad,as,d,ae int32
var at,au,h,i,t,u int32
v=l1<<1
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(l-n)<uint32(v){goto k
}
x=n
y=l
l:if l1==0{t=x
u=y
goto d
}
z=l0
L=l1
c=x
j=y
m:A=L-1
b= *_i32(a,uint32(z))
if b==0{goto n
}
if uint32(b)<=1119{o=b<<1+22603168
goto e
}
if uint32(b+-8192)<=4351{o=b<<1+22589024
goto e
}
if uint32(b-19968)<=20991{o=b<<1+22574176
goto e
}
N= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(b)<uint32(N){goto h
}
ai= *(*int32)(unsafe.Add(a,_consts[14]))
if uint32(ai)<=uint32(b){goto h
}
o=(b-N)<<1+22656096
e:O=int32(*_u16(a,uint32(o)))
P=32640
if uint32(P)<uint32((O+P)&65535){e=O
goto f
}
h:if b<=65339{goto o
}
switch b-65504{case 0:goto p
case 1:goto q
case 2:goto r
default:}
if b==65340{goto s
}
t:p=22656560
q=1
u:aj=int32(*_u16(a,uint32(p)))
if aj==b{goto v
}
ak=int32(*_u16(a,uint32(p+2)))
if b==ak{V=q
goto i
}
Q=q+2
if Q!=95{p=p+4
q=Q
goto u
}
f=22657088
g=3
w:al=int32(*_u16(a,uint32(f)))
if al==b{goto x
}
am=int32(*_u16(a,uint32(f+2)))
if b==am{goto y
}
an=int32(*_u16(a,uint32(f+4)))
if b==an{goto z
}
ao=int32(*_u16(a,uint32(f+6)))
if b==ao{k=g
goto b
}
R=g+4
if R!=379{f=f+8
g=R
goto w
}
A: *_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=c
Fn4757(m,b,3352,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto g
}
B=A<<1
r= *_i32(a,uint32(l2)+4)
s= *_i32(a,uint32(l2))
if uint32(B)<=uint32(r-s){h=s
i=r
goto c
}
W= *_i32(a,uint32(l2)+24)
X=1
Y=r-W-20
Z=int32(uint32(Y)>>(uint(X)%32))
if uint32(B)<uint32(Z){goto B
}
aa=B
C:ab=aa+Y
C=Fn11479(m,W,X,ab,21)
a=m.M
aq=m.ExcPending
if aq!=0{goto g
}
if C==0{t=s
u=r
goto d
}
ar= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=C
ac=20
ad=C+ac
h=ad+(s-ar)-ac
i=ab+ad
c:if A!=0{z=z+4
L=A
c=h
j=i
goto m
}
t=h
u=i
d: *_i32(a,uint32(l2)+4)=u
*_i32(a,uint32(l2))=t
return
k:D= *_i32(a,uint32(l2)+24)
E=1
F=l-D-20
G=int32(uint32(F)>>(uint(E)%32))
if uint32(v)<uint32(G){goto D
}
H=v
E:I=H+F
w=Fn11479(m,D,E,I,21)
a=m.M
af=m.ExcPending
if af!=0{goto g
}
if w==0{t=n
u=l
goto d
}
ag= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=w
J=20
K=w+J
x=K+(n-ag)-J
y=I+K
goto l
D:H=G
goto E
g:return
n:ah=0
*_u8(a,uint32(c))=uint8(ah)
h=c+1
i=j
goto c
j:h=c+2
i=j
goto c
a:ae=128
at=d|ae
*_u8(a,uint32(c)+1)=uint8(at)
au=int32(uint32(d)>>8)|ae
*_u8(a,uint32(c))=uint8(au)
goto j
F:if 255<uint32(e){d=e
goto a
}
*_u8(a,uint32(c)+1)=uint8(e)
as=142
*_u8(a,uint32(c))=uint8(as)
goto j
f:if uint32(e-32896)<=4294934400{goto A
}
if 127<uint32(e){goto F
}
*_u8(a,uint32(c))=uint8(e)
h=c+1
i=j
goto c
i:e=V+11553
goto f
G:d=8514
goto a
p:d=8561
goto a
q:d=8562
goto a
r:d=8780
goto a
b:S=65535
T=94
U=base.I32_div_u_s(k&S,T)
e=(k-U*T+U<<8+31009)&S
goto f
y:k=g-2
goto b
z:k=g-1
goto b
s:d=8512
goto a
o:if b==165{goto H
}
if b==8741{goto G
}
if b!=65293{goto t
}
d=8541
goto a
H:d=8559
goto a
v:V=q-1
goto i
x:k=g-3
goto b
B:aa=Z
goto C
}
func Fn4618(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,b,i,z,A,B,C,l,n,j,h,f,k,o int32
var p,D,E,F,G,q,H,I,J,K,r,L,N,O,P,s int32
var Q,R,S,T,t,U,V,W,X,d,c,Y,Z,aa,ab,ac int32
var ad,ae,af,u,ag,ah,ai,v,aj,ak,al,e,g,am int32
w=m.G0
x=m.G4
if w-x<65536{goto k
}
y=m.G0
m.G0=y-32
b= *_i32(a,uint32(l1)+28)
switch b&15{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
default:}
a:e=0
e:g=e
f:am=m.G0
m.G0=am+32
return g
k:base.Wasm_trap_unreachable()
for{}
g:if uint32(l0)<=127{goto r
}
u= *_i32(a,uint32(l1)+16)
if uint32(l0-161)<=62{goto s
}
v= -1
aj= *_i32(a,uint32(l1)+24)
ak=m.T0[u].(func(*base.Module,int32,int32)int32)(m,v,aj)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
if ak<0{e=v
goto e
}
goto a
b:Y= *_i32(a,uint32(l1)+24)
Z= *_i32(a,uint32(l1)+16)
aa=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,c,Y)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if 0<=aa{goto a
}
g= -1
goto f
t:c=65506
goto b
d: *_i32(a,uint32(l1)+28)=d
goto a
u:d=b+1
goto d
q:if l0&-9==66{d=0
goto d
}
if l0==73{d=32
goto d
}
*_i32(a,uint32(l1)+28)=b& -16
t= -1
U= *_i32(a,uint32(l1)+24)
V= *_i32(a,uint32(l1)+16)
W=m.T0[V].(func(*base.Module,int32,int32)int32)(m,t,U)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
if 0<=W{goto a
}
e=t
goto e
p:if l0&-3==64{d=128
goto d
}
if l0==63{d=160
goto d
}
*_i32(a,uint32(l1)+28)=b& -16
s= -1
Q= *_i32(a,uint32(l1)+24)
R= *_i32(a,uint32(l1)+16)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,s,Q)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
if 0<=S{goto a
}
e=s
goto e
o:if l0&-3==64{d=128
goto d
}
if l0==40{d=b+1
goto d
}
*_i32(a,uint32(l1)+28)=b& -16
r= -1
L= *_i32(a,uint32(l1)+24)
N= *_i32(a,uint32(l1)+16)
O=m.T0[N].(func(*base.Module,int32,int32)int32)(m,r,L)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
if 0<=O{goto a
}
e=r
goto e
n:switch l0-36{case 0:goto u
default:case 4:goto v
}
*_i32(a,uint32(l1)+28)=b& -16
q= -1
H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+16)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,q,H)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
if 0<=J{goto a
}
e=q
goto e
m:l=b& -16
*_i32(a,uint32(l1)+28)=l
if uint32(l0-33)<=93{goto w
}
p= -1
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,p,D)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if 0<=F{goto a
}
e=p
goto e
l:if l0==27{d=b+2
goto d
}
i=l0-33
if 62<uint32(i){goto i
}
if b!=32{goto i
}
z= *_i32(a,uint32(l1)+24)
A= *_i32(a,uint32(l1)+16)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0+65344,z)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if 0<=B{goto a
}
g= -1
goto f
i:if b!=128{goto x
}
if 94<uint32(i){goto g
}
y: *_i32(a,uint32(l1)+32)=l0
d=b+1
goto d
c:return 0
x:if 94<uint32(i){goto g
}
if b==160{goto y
}
goto g
w:n= *_i32(a,uint32(l1)+32)
j=l0+n*94
if l==128{goto z
}
if 19<uint32(n-33){goto A
}
c=j+54209
goto b
z:h=j-3135
f=j-3102
if f<=170{goto B
}
if 93<uint32(f-1161){goto h
}
k=f<<1+22654238
j:o=int32(*_u16(a,uint32(k)))
if o!=0{c=o
goto b
}
C:c= -1
goto b
h:if uint32(h)<=7807{k=h<<1+22573120
goto j
}
if 375<uint32(f-8305){goto C
}
k=f<<1+22640478
goto j
D:if h==137{goto t
}
goto h
B:switch h-31{case 0:c=65340
goto b
case 1:goto E
case 2:goto F
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto h
case 29:goto G
case 49:goto H
case 50:default:goto D
}
c=65505
goto b
H:c=65504
goto b
G:c=65293
goto b
F:c=8741
goto b
E:c=65374
goto b
A:c= -1
goto b
v:d=b+3
goto d
r:ac= *_i32(a,uint32(l1)+24)
ad= *_i32(a,uint32(l1)+16)
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,l0,ac)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if 0<=ae{goto a
}
g= -1
goto f
s:ag= *_i32(a,uint32(l1)+24)
ah=m.T0[u].(func(*base.Module,int32,int32)int32)(m,l0+65216,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
if 0<=ah{goto a
}
g= -1
goto f
}
func Fn4634(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,V,W,X,b,c,Y,Z,aa,ab,ac,ad,ae,u,i,j int32
var v,w,x,y,z,A,B,k,C,g,l,D,E,F,n,af int32
var ag,ah,ai,o,aj,ak,al,am,an,G,ao,ap,aq,ar,as,H int32
var I,h,J,at,K,L,au,av,aw,ax,f,ay,N,O,p,q int32
var az,r,P,aA,aB,aC,Q,aD,R,aE,S,aF,aG,aH,s,T int32
var aI,aJ,aK,U,aL,t,e,aM int32
d=l0
V=m.G0
W=m.G4
if V-W<65536{goto m
}
X=m.G0
m.G0=X-32
b= *_i32(a,uint32(l1)+56)
c= *_i32(a,uint32(l1)+28)
if c==0{goto n
}
if d==59{goto o
}
*_i32(a,uint32(l1)+28)=c+1
*_u8(a,uint32(c+b))=uint8(d)
f= *_i32(a,uint32(l1)+28)
ay=Fn37982(m,23240464,d,64)
a=m.M
if ay==0{goto f
}
if f==15{goto f
}
if d!=35{goto a
}
if f<=2{goto a
}
p=f
q=0
g:az=0
*_u8(a,uint32(p+b))=uint8(az)
r=b
p:P= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=P-1
if P==0{goto q
}
aA=int32(*_u8(a,uint32(r)))
aB= *_i32(a,uint32(l1)+24)
aC= *_i32(a,uint32(l1)+16)
Q=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,aA,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if Q==0{r=r+1
goto p
}
t=Q
h:e=t
c:aM=m.G0
m.G0=aM+32
return e
m:base.Wasm_trap_unreachable()
for{}
a:t=0
goto h
n:if d==38{goto r
}
Z= *_i32(a,uint32(l1)+24)
aa= *_i32(a,uint32(l1)+16)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,d,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if 0<=ab{goto a
}
e= -1
goto c
r: *_i32(a,uint32(l1)+28)=1
Y=38
*_u8(a,uint32(b))=uint8(Y)
goto a
b:return 0
e:S= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=S+1
aF=59
*_u8(a,uint32(S+b))=uint8(aF)
aG= *_i32(a,uint32(l1)+28)
aH=0
*_u8(a,uint32(b+aG))=uint8(aH)
s=b
s:T= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=T-1
if T==0{goto i
}
aI=int32(*_u8(a,uint32(s)))
aJ= *_i32(a,uint32(l1)+24)
aK= *_i32(a,uint32(l1)+16)
U=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,aI,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if U==0{s=s+1
goto s
}
t=U
goto h
o:ad=int32(*_u8(a,uint32(b)+1))
if ad==35{goto t
}
H=0
*_u8(a,uint32(c+b))=uint8(H)
I= *(*int32)(unsafe.Add(a,_consts[15]))
if I==H{goto e
}
h=22570804
J=I
u:at=Fn37990(m,b+1,J)
a=m.M
if at!=0{goto v
}
L= *_i32(a,uint32(h))
if L==0{goto e
}
au= *_i32(a,uint32(l1)+24)
av= *_i32(a,uint32(l1)+16)
aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,L,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw<0{goto w
}
*_i32(a,uint32(l1)+28)=0
goto a
t:if c<3{goto d
}
ae=int32(*_u8(a,uint32(b)+2))
if ae|32!=120{goto x
}
if c==3{goto y
}
A=3
B=0
k=b+A
C=c-A
z:g=int32(*_u8(a,uint32(k)))
if uint32((g-48)&255)<10{l= -48
goto j
}
if uint32((g-65)&255)<6{l= -55
goto j
}
if 5<uint32((g-97)&255){goto d
}
l= -87
j:D=g+l+B<<4
E=1
F=C-E
if F!=0{B=D
k=k+E
C=F
goto z
}
n=D
A:if uint32(n)<1114112{goto B
}
d:if c<=0{goto k
}
y:o=0
C:aj=int32(*_u8(a,uint32(o+b)))
ak= *_i32(a,uint32(l1)+24)
al= *_i32(a,uint32(l1)+16)
am=m.T0[al].(func(*base.Module,int32,int32)int32)(m,aj,ak)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if 0<=am{goto D
}
e= -1
goto c
l: *_i32(a,uint32(l1)+28)=0
goto a
k:ap= *_i32(a,uint32(l1)+24)
aq= *_i32(a,uint32(l1)+16)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,59,ap)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if 0<=ar{goto l
}
e= -1
goto c
B:af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,n,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if 0<=ah{goto l
}
e= -1
goto c
x:u=2
i=0
j=b+u
v=c-u
E:if 429496729<uint32(i){goto d
}
w=int32(*_u8(a,uint32(j)))
if 9<uint32((w-48)&255){goto d
}
x=1
y=i*10+w-48
z=v-x
if z!=0{i=y
j=j+x
v=z
goto E
}
n=y
goto A
D:G=o+1
ao= *_i32(a,uint32(l1)+28)
if G<ao{o=G
goto C
}
goto k
v:K= *_i32(a,uint32(h+4))
if K!=0{h=h+8
J=K
goto u
}
goto e
w:e= -1
goto c
f:if d!=38{p=f
q=0
goto g
}
N=1
O=f-N
*_i32(a,uint32(l1)+28)=O
p=O
q=N
goto g
q:R=0
*_i32(a,uint32(l1)+28)=R
if q==R{goto a
}
*_i32(a,uint32(l1)+28)=1
aE=38
*_u8(a,uint32(b))=uint8(aE)
goto a
i: *_i32(a,uint32(l1)+28)=0
goto a
goto i
}
func Fn4720(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,q,r,s,k,t,u,v,w,x,y,z,A,d,c,B int32
var o,p,C,D,E,F,h,l,G,H,I,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,e int32
var i,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,j,n,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,b,f,a3 int32
g=0
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
if uint32(l0)<=127{goto h
}
if uint32(l0)<65536{goto i
}
if uint32(l0)<=1114111{goto j
}
z=Fn4752(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=z>>31
e:a3=m.G0
m.G0=a3+32
return f
g:base.Wasm_trap_unreachable()
for{}
d:B= *_i32(a,uint32(l1)+28)
switch B-1{case 0:goto k
case 1:goto l
case 2:goto m
default:}
o= *_i32(a,uint32(l1)+24)
p= *_i32(a,uint32(l1)+16)
if c==0{goto n
}
E=m.T0[p].(func(*base.Module,int32,int32)int32)(m,43,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<0{goto o
}
*_i32(a,uint32(l1)+32)=l0
*_i32(a,uint32(l1)+28)=1
c:b=0
b:f=b
goto e
h:k=1
if uint32(l0&95-65)<26{d=k
c=g
goto d
}
if uint32(l0-47)<11{d=k
c=g
goto d
}
if l0==0{d=k
c=g
goto d
}
if l0==45{d=k
c=g
goto d
}
d=0
c=base.B2i32(l0!=32)&base.B2i32(l0&123!=9)&base.B2i32(l0!=10)&base.B2i32(uint32(l0-42)<4294967293)&base.B2i32(l0&125!=44)&base.B2i32(l0!=58)&base.B2i32(l0!=63)
goto d
i:d=g
c=1
goto d
j:t= *_i32(a,uint32(l1)+8)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,int32(uint32(l0)>>10)+-64|55296,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{goto p
}
w= *_i32(a,uint32(l1)+8)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,l0&1023|56320,l1)
a=m.M
y=m.ExcPending
if y==0{f=x>>31
goto e
}
a:return 0
p:f= -1
goto e
m:j= -1
n= *_i32(a,uint32(l1)+32)
aG=int32(*_u8(a,uint32(int32(uint32(n)>>12)&63)+uint32(_consts[16])))
aH= *_i32(a,uint32(l1)+24)
aI= *_i32(a,uint32(l1)+16)
aJ=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,aG,aH)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ<0{b=j
goto b
}
aL=int32(*_u8(a,uint32(int32(uint32(n)>>6)&63)+uint32(_consts[16])))
aM= *_i32(a,uint32(l1)+24)
aN= *_i32(a,uint32(l1)+16)
aO=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,aL,aM)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<0{b=j
goto b
}
aQ=int32(*_u8(a,uint32(n&63)+uint32(_consts[16])))
aR= *_i32(a,uint32(l1)+24)
aS= *_i32(a,uint32(l1)+16)
aT=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,aQ,aR)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT<0{b=j
goto b
}
if c==0{goto q
}
*_i32(a,uint32(l1)+32)=l0
*_i32(a,uint32(l1)+28)=1
goto c
l:e= -1
i= *_i32(a,uint32(l1)+32)
ae=int32(*_u8(a,uint32(int32(uint32(i)>>14)&63)+uint32(_consts[16])))
af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,ae,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<0{b=e
goto b
}
aj=int32(*_u8(a,uint32(int32(uint32(i)>>8)&63)+uint32(_consts[16])))
ak= *_i32(a,uint32(l1)+24)
al= *_i32(a,uint32(l1)+16)
am=m.T0[al].(func(*base.Module,int32,int32)int32)(m,aj,ak)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am<0{b=e
goto b
}
ao=int32(*_u8(a,uint32(int32(uint32(i)>>2)&63)+uint32(_consts[16])))
ap= *_i32(a,uint32(l1)+24)
aq= *_i32(a,uint32(l1)+16)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,ao,ap)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar<0{b=e
goto b
}
if c==0{goto r
}
*_i32(a,uint32(l1)+28)=3
*_i32(a,uint32(l1)+32)=i<<16&196608|l0
goto c
k:h= -1
l= *_i32(a,uint32(l1)+32)
G=int32(*_u8(a,uint32(int32(uint32(l)>>10)&63)+uint32(_consts[16])))
H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+16)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,G,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<0{b=h
goto b
}
L=int32(*_u8(a,uint32(int32(uint32(l)>>4)&63)+uint32(_consts[16])))
N= *_i32(a,uint32(l1)+24)
O= *_i32(a,uint32(l1)+16)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,L,N)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<0{b=h
goto b
}
if c==0{goto s
}
*_i32(a,uint32(l1)+28)=2
*_i32(a,uint32(l1)+32)=l<<16&983040|l0
goto c
n:C=m.T0[p].(func(*base.Module,int32,int32)int32)(m,l0,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<=C{goto c
}
f= -1
goto e
o:f= -1
goto e
s:R=int32(*_u8(a,uint32(l<<2&60)+uint32(_consts[16])))
S= *_i32(a,uint32(l1)+24)
T= *_i32(a,uint32(l1)+16)
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,R,S)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<0{b=h
goto b
}
if d!=0{goto t
}
u:aa= *_i32(a,uint32(l1)+24)
ab= *_i32(a,uint32(l1)+16)
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,l0,aa)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<0{b=h
goto b
}
*_i32(a,uint32(l1)+28)=0
goto c
t:W= *_i32(a,uint32(l1)+24)
X= *_i32(a,uint32(l1)+16)
Y=m.T0[X].(func(*base.Module,int32,int32)int32)(m,45,W)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{b=h
goto b
}
goto u
r:at=int32(*_u8(a,uint32(i<<4&48)+uint32(_consts[16])))
au= *_i32(a,uint32(l1)+24)
av= *_i32(a,uint32(l1)+16)
aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,at,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<0{b=e
goto b
}
if d!=0{goto v
}
w:aC= *_i32(a,uint32(l1)+24)
aD= *_i32(a,uint32(l1)+16)
aE=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,l0,aC)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE<0{b=e
goto b
}
*_i32(a,uint32(l1)+28)=0
goto c
v:ay= *_i32(a,uint32(l1)+24)
az= *_i32(a,uint32(l1)+16)
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,45,ay)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA<0{b=e
goto b
}
goto w
q:if d!=0{goto x
}
f:aZ= *_i32(a,uint32(l1)+24)
a0= *_i32(a,uint32(l1)+16)
a1=m.T0[a0].(func(*base.Module,int32,int32)int32)(m,l0,aZ)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1<0{b=j
goto b
}
*_i32(a,uint32(l1)+28)=0
goto c
x:aV= *_i32(a,uint32(l1)+24)
aW= *_i32(a,uint32(l1)+16)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,45,aV)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX<0{b=j
goto b
}
goto f
goto f
}
func Fn4728(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,p,q,r,s,t,u,v,w,x,y,z,c,A,l,n int32
var o,B,C,D,E,F,G,H,I,e,i,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,d,g,al,am,an,ao,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,f,k,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,b,h,bi int32
j=0
p=m.G0
q=m.G4
if p-q<65536{goto g
}
r=m.G0
m.G0=r-32
if l0==38{c=j
goto d
}
if l0==0{c=j
goto d
}
if uint32(l0-32)<95{c=j
goto d
}
if uint32(l0)<65536{c=1
goto d
}
if uint32(l0)<=2097151{goto h
}
y=Fn4752(m,l0,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
h=y>>31
e:bi=m.G0
m.G0=bi+32
return h
g:base.Wasm_trap_unreachable()
for{}
d:A= *_i32(a,uint32(l1)+28)
switch A-1{case 0:goto i
case 1:goto j
case 2:goto k
default:}
l= *_i32(a,uint32(l1)+24)
n= *_i32(a,uint32(l1)+16)
if c==0{goto l
}
H=m.T0[n].(func(*base.Module,int32,int32)int32)(m,38,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<0{goto m
}
*_i32(a,uint32(l1)+32)=l0
*_i32(a,uint32(l1)+28)=1
c:b=0
b:h=b
goto e
h:s= *_i32(a,uint32(l1)+8)
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,int32(uint32(l0)>>10)+-64|55296,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t<0{goto n
}
v= *_i32(a,uint32(l1)+8)
w=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l0&1023|56320,l1)
a=m.M
x=m.ExcPending
if x==0{h=w>>31
goto e
}
a:return 0
n:h= -1
goto e
k:f= -1
k= *_i32(a,uint32(l1)+32)
aR=int32(*_u8(a,uint32(int32(uint32(k)>>12)&63)+uint32(_consts[17])))
aS= *_i32(a,uint32(l1)+24)
aT= *_i32(a,uint32(l1)+16)
aU=m.T0[aT].(func(*base.Module,int32,int32)int32)(m,aR,aS)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<0{b=f
goto b
}
aW=int32(*_u8(a,uint32(int32(uint32(k)>>6)&63)+uint32(_consts[17])))
aX= *_i32(a,uint32(l1)+24)
aY= *_i32(a,uint32(l1)+16)
aZ=m.T0[aY].(func(*base.Module,int32,int32)int32)(m,aW,aX)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ<0{b=f
goto b
}
a1=int32(*_u8(a,uint32(k&63)+uint32(_consts[17])))
a2= *_i32(a,uint32(l1)+24)
a3= *_i32(a,uint32(l1)+16)
a4=m.T0[a3].(func(*base.Module,int32,int32)int32)(m,a1,a2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4<0{b=f
goto b
}
if c==0{goto o
}
*_i32(a,uint32(l1)+32)=l0
*_i32(a,uint32(l1)+28)=1
goto c
j:d= -1
g= *_i32(a,uint32(l1)+32)
al=int32(*_u8(a,uint32(int32(uint32(g)>>14)&63)+uint32(_consts[17])))
am= *_i32(a,uint32(l1)+24)
an= *_i32(a,uint32(l1)+16)
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,al,am)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao<0{b=d
goto b
}
aq=int32(*_u8(a,uint32(int32(uint32(g)>>8)&63)+uint32(_consts[17])))
ar= *_i32(a,uint32(l1)+24)
as= *_i32(a,uint32(l1)+16)
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,aq,ar)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<0{b=d
goto b
}
av=int32(*_u8(a,uint32(int32(uint32(g)>>2)&63)+uint32(_consts[17])))
aw= *_i32(a,uint32(l1)+24)
ax= *_i32(a,uint32(l1)+16)
ay=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,av,aw)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<0{b=d
goto b
}
if c==0{goto p
}
*_i32(a,uint32(l1)+28)=3
*_i32(a,uint32(l1)+32)=g<<16&196608|l0
goto c
i:e= -1
i= *_i32(a,uint32(l1)+32)
J=int32(*_u8(a,uint32(int32(uint32(i)>>10)&63)+uint32(_consts[17])))
K= *_i32(a,uint32(l1)+24)
L= *_i32(a,uint32(l1)+16)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,J,K)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N<0{b=e
goto b
}
P=int32(*_u8(a,uint32(int32(uint32(i)>>4)&63)+uint32(_consts[17])))
Q= *_i32(a,uint32(l1)+24)
R= *_i32(a,uint32(l1)+16)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,P,Q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<0{b=e
goto b
}
if c==0{goto q
}
*_i32(a,uint32(l1)+28)=2
*_i32(a,uint32(l1)+32)=i<<16&983040|l0
goto c
l:o= -1
B=m.T0[n].(func(*base.Module,int32,int32)int32)(m,l0,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B<0{b=o
goto b
}
if l0!=38{goto c
}
D= *_i32(a,uint32(l1)+24)
E= *_i32(a,uint32(l1)+16)
F=m.T0[E].(func(*base.Module,int32,int32)int32)(m,45,D)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<=F{goto c
}
b=o
goto b
m:h= -1
goto e
q:U=int32(*_u8(a,uint32(i<<2&60)+uint32(_consts[17])))
V= *_i32(a,uint32(l1)+24)
W= *_i32(a,uint32(l1)+16)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,U,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<0{b=e
goto b
}
Z= *_i32(a,uint32(l1)+24)
aa= *_i32(a,uint32(l1)+16)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,45,Z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab<0{b=e
goto b
}
ad= *_i32(a,uint32(l1)+24)
ae= *_i32(a,uint32(l1)+16)
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,l0,ad)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af<0{b=e
goto b
}
if l0==38{goto r
}
s: *_i32(a,uint32(l1)+28)=0
goto c
r:ah= *_i32(a,uint32(l1)+24)
ai= *_i32(a,uint32(l1)+16)
aj=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,45,ah)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj<0{b=e
goto b
}
goto s
p:aA=int32(*_u8(a,uint32(g<<4&48)+uint32(_consts[17])))
aB= *_i32(a,uint32(l1)+24)
aC= *_i32(a,uint32(l1)+16)
aD=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,aA,aB)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD<0{b=d
goto b
}
aF= *_i32(a,uint32(l1)+24)
aG= *_i32(a,uint32(l1)+16)
aH=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,45,aF)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH<0{b=d
goto b
}
aJ= *_i32(a,uint32(l1)+24)
aK= *_i32(a,uint32(l1)+16)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,l0,aJ)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<0{b=d
goto b
}
if l0==38{goto t
}
u: *_i32(a,uint32(l1)+28)=0
goto c
t:aN= *_i32(a,uint32(l1)+24)
aO= *_i32(a,uint32(l1)+16)
aP=m.T0[aO].(func(*base.Module,int32,int32)int32)(m,45,aN)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP<0{b=d
goto b
}
goto u
o:a6= *_i32(a,uint32(l1)+24)
a7= *_i32(a,uint32(l1)+16)
a8=m.T0[a7].(func(*base.Module,int32,int32)int32)(m,45,a6)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8<0{b=f
goto b
}
ba= *_i32(a,uint32(l1)+24)
bb= *_i32(a,uint32(l1)+16)
bc=m.T0[bb].(func(*base.Module,int32,int32)int32)(m,l0,ba)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc<0{b=f
goto b
}
if l0==38{goto v
}
f: *_i32(a,uint32(l1)+28)=0
goto c
v:be= *_i32(a,uint32(l1)+24)
bf= *_i32(a,uint32(l1)+16)
bg=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,45,be)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg<0{b=f
goto b
}
goto f
goto f
}
func Fn5169(m*base.Module,l0 int32,l1 int32){a:=m.M
var df,b,dg,dh,r,G,di,g,dj,as,n,dk,at,H,au,dl int32
var dm,dn,q,av,k,do,I,aw,ax,ay,az,dp,dq,dr,ds,aA int32
var dt,du,J,aB,aC,aD,aE,dv,dw,dx,dy,dz,dA,dB,dC,l int32
var dD,s,dE,dF,dG,dH,dI,dJ,dK,j,aF,K,aG,L,aH,aI int32
var aJ,aK,aL,N,e,dL,aM,dM,aN,dN,aO,dO,aP,dP,aQ,dQ int32
var aR,dR,aS,dS,aT,dT,aU,dU,aV,dV,aW,dW,aX,dX,aY,dY int32
var aZ,dZ,a0,d0,O,a1,a2,a3,a4,a5,a6,a7,P,t,o,u int32
var v,a8,c,a9,ba,d1,bb,d2,bc,d3,bd,d4,be,d5,bf,d6 int32
var bg,d7,bh,d8,bi,d9,bj,ea,bk,eb,bl,ec,bm,ed,bn,ee int32
var bo,ef,bp,eg,w,Q,bq,br,x,R,S,y,bs,T,bt,bu int32
var bv,bw,bx,eh,U,by,bz,bA,V,W,h,bB,bC,ei,bD,ej int32
var bE,ek,bF,el,bG,em,bH,en,bI,eo,bJ,ep,X,bK,bL,Y int32
var Z,bM,eq,er,bN,bO,aa,ab,ac,bP,bQ,ad,bR,bS,bT,bU int32
var bV,ae,f,es,bW,et,bX,eu,bY,ev,bZ,ew,b0,ex,b1,ey int32
var b2,ez,b3,eA,b4,eB,b5,eC,b6,eD,b7,eE,b8,eF,b9,eG int32
var ca,eH,af,cb,cc,cd,ce,cf,cg,ch,ag,z,p,A,B,ci int32
var d,cj,ck,eI,cl,eJ,cm,eK,cn,eL,co,eM,cp,eN,cq,eO int32
var cr,eP,cs,eQ,ct,eR,cu,eS,cv,eT,cw,eU,cx,eV,cy,eW int32
var cz,eX,C,ah,cA,cB,D,ai,aj,E,cC,ak,cD,cE,cF,cG int32
var cH,eY,al,cI,cJ,cK,am,an,i,cL,cM,eZ,cN,e0,cO,e1 int32
var cP,e2,cQ,e3,cR,e4,cS,e5,cT,e6,ao,cU,cV,ap,aq,cW int32
var e7,e8,cX,cY,cZ,c0,c1,c2,e9,fa,fb,F,c3,c4,c5,c6 int32
var fc,fd,fe,ff,fg,fh,c7,fi,fj,fk,fl,ar,c8,fm,fn,fo int32
var fp,fq,c9,fr,fs,ft,fu,da,db,dc,dd,de,fv,fw,fx,fy int32
var fz,fA,fB int32
var fC,fD,fE,fF int64
_,_,_,_,_=dB,fa,fj,fn,fz
df=m.G0
b=df-176
m.G0=b
dg=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if dg!=0{goto b
}
dh= *(*int32)(unsafe.Add(a,_consts[19]))
r=Fn37997(m,dh)
a=m.M
G= *_i32(a,uint32(l0))
di= *_i32(a,uint32(G)+16)
g=Fn11462(m,r+di+38)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[19]))
if r!=0{goto i
}
j:n=r+g
dk=47
*_u8(a,uint32(n))=uint8(dk)
fC= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(n)+1)=fC
fD= *(*int64)(unsafe.Add(a,_consts[21]))
*_i64(a,uint32(n)+9)=fD
fE= *(*int64)(unsafe.Add(a,_consts[22]))
*_i64(a,uint32(n)+17)=fE
fF= *(*int64)(unsafe.Add(a,_consts[23]))
*_i64(a,uint32(n)+25)=fF
at=n+33
H= *_i32(a,uint32(G)+16)
if H!=0{goto k
}
l:au=at+H
dl=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
*_u8(a,uint32(au)+4)=uint8(dl)
dm= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(au))=dm
dn=Fn37997(m,as)
a=m.M
q=dn+g
m:av=int32(*_u8(a,uint32(q)))
if av!=47{goto n
}
aA=0
*_u8(a,uint32(q))=uint8(aA)
dt=Fn13999(m,g,448)
a=m.M
du=47
*_u8(a,uint32(q))=uint8(du)
if aA<=dt{goto d
}
J= *(*int32)(unsafe.Add(a,_consts[26]))
if J!=20{goto o
}
d:q=q+1
goto m
b:m.G0=b+176
return
a:return
i:base.MemoryCopy(m,g,as,r)
goto j
k:base.MemoryCopy(m,at,G+20,H)
goto l
c:Fn11415(m,g)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto b
p:dz=Fn14094(m,k,2)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz!=0{goto q
}
dC= *_i32(a,uint32(l0)+320)
l=Fn11462(m,dC)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
s=Fn11454(m,4096)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(s)+16)=4075
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
*(*int32)(unsafe.Add(a,_consts[27]))=s
Fn5225(m)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if l1==0{goto r
}
Fn5170(m,l0,b+72,l)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
s:Fn13313(m,27990280)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
j= *(*int32)(unsafe.Add(a,_consts[27]))
aF=1
K= *_i32(a,uint32(l0)+320)
aG=0
if 5552<=uint32(K){goto t
}
t=l
o=K
u=aG
v=aF
u:if o!=0{goto v
}
bN=u
bO=v
w:aa=bN<<16|bO
*_i32(a,uint32(b)+136)=aa
ab=j+20
ac= *_i32(a,uint32(b)+116)
bP=int32(uint32(aa)>>16)
bQ=aa&65535
if 5552<=uint32(ac){goto x
}
z=ab
p=ac
A=bP
B=bQ
y:if p!=0{goto z
}
cX=A
cY=B
A: *_i32(a,uint32(b)+136)=cX<<16|cY
cZ= *_i32(a,uint32(l0)+320)
c0= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+164)=c0
*_i32(a,uint32(b)+160)=ab
*_i32(a,uint32(b)+156)=cZ
*_i32(a,uint32(b)+152)=l
c1=72
*_i32(a,uint32(b)+148)=c1
*_i32(a,uint32(b)+144)=b+c1
c2=Fn14040(m,k,b+144,3)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if c2!=c0+cZ+72{goto B
}
fp=int32(*_u8(a,uint32(j)+4))
if fp&64!=0{goto e
}
fq= *_i32(a,uint32(j))
c9=fq-1
*_i32(a,uint32(j))=c9
if c9!=0{goto e
}
Fn11415(m,j)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
e:Fn11415(m,l)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft=Fn14094(m,k,8)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if ft!=0{goto C
}
D:fz=Fn14042(m,k)
a=m.M
Fn11415(m,g)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
goto b
o:aB= *(*int32)(unsafe.Add(a,_consts[28]))
if aB==0{goto E
}
aD=aB
F:if uint32(J)<=76{goto G
}
aE=0
H:dv=int32(*_u16(a,uint32(aE<<1)+uint32(_consts[29])))
dw= *_i32(a,uint32(aD)+20)
dx=Fn37851(m,dv+26781896,dw)
a=m.M
*_i32(a,uint32(b)+68)=dx
*_i32(a,uint32(b)+64)=g
Fn5134(m,2,9741953,b- -64)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto c
n:if av!=0{goto d
}
*_i32(a,uint32(b)+48)=384
k=Fn14064(m,g,335564800,b+48)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if 0<=k{goto p
}
I= *(*int32)(unsafe.Add(a,_consts[26]))
if I==20{goto c
}
aw= *(*int32)(unsafe.Add(a,_consts[28]))
if aw==0{goto I
}
ay=aw
J:if uint32(I)<=76{goto K
}
az=0
L:dp=int32(*_u16(a,uint32(az<<1)+uint32(_consts[29])))
dq= *_i32(a,uint32(ay)+20)
dr=Fn37851(m,dp+26781896,dq)
a=m.M
*_i32(a,uint32(b)+4)=dr
*_i32(a,uint32(b))=g
Fn5134(m,2,9742004,b)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto c
I:ax=28255024
*(*int32)(unsafe.Add(a,_consts[28]))=ax
ay=ax
goto J
K:az=I
goto L
E:aC=28255024
*(*int32)(unsafe.Add(a,_consts[28]))=aC
aD=aC
goto F
G:aE=J
goto H
q:dB=Fn14042(m,k)
a=m.M
goto c
r:dG=1
*_u8(a,uint32(l0)+296)=uint8(dG)
Fn5170(m,l0,b+72,l)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=0
*_u8(a,uint32(l0)+296)=uint8(dI)
goto s
t:L=l
aH=K
aI=aG
aJ=aF
M:aK=aI
aL=aJ
N= -5552
N:e=L+N
dL=int32(*_u8(a,uint32(e)+uint32(_consts[30])))
aM=aL+dL
dM=int32(*_u8(a,uint32(e)+uint32(_consts[31])))
aN=aM+dM
dN=int32(*_u8(a,uint32(e)+uint32(_consts[32])))
aO=aN+dN
dO=int32(*_u8(a,uint32(e)+uint32(_consts[33])))
aP=aO+dO
dP=int32(*_u8(a,uint32(e)+uint32(_consts[34])))
aQ=aP+dP
dQ=int32(*_u8(a,uint32(e)+uint32(_consts[35])))
aR=aQ+dQ
dR=int32(*_u8(a,uint32(e)+uint32(_consts[36])))
aS=aR+dR
dS=int32(*_u8(a,uint32(e)+uint32(_consts[37])))
aT=aS+dS
dT=int32(*_u8(a,uint32(e)+uint32(_consts[38])))
aU=aT+dT
dU=int32(*_u8(a,uint32(e)+uint32(_consts[39])))
aV=aU+dU
dV=int32(*_u8(a,uint32(e)+uint32(_consts[40])))
aW=aV+dV
dW=int32(*_u8(a,uint32(e)+uint32(_consts[41])))
aX=aW+dW
dX=int32(*_u8(a,uint32(e)+uint32(_consts[42])))
aY=aX+dX
dY=int32(*_u8(a,uint32(e)+uint32(_consts[43])))
aZ=aY+dY
dZ=int32(*_u8(a,uint32(e)+uint32(_consts[44])))
a0=aZ+dZ
d0=int32(*_u8(a,uint32(e)+uint32(_consts[45])))
O=a0+d0
a1=aM+aK+aN+aO+aP+aQ+aR+aS+aT+aU+aV+aW+aX+aY+aZ+a0+O
a2=N+16
if a2!=0{aK=a1
aL=O
N=a2
goto N
}
a3=65521
a4=base.I32_rem_u_s(a1,a3)
a5=base.I32_rem_u_s(O,a3)
a6=5552
a7=L+a6
P=aH-a6
if 5551<uint32(P){L=a7
aH=P
aI=a4
aJ=a5
goto M
}
t=a7
o=P
u=a4
v=a5
goto u
v:if uint32(o)<16{goto O
}
a8=t+o&8176
c=t
a9=u
ba=v
P:d1=int32(*_u8(a,uint32(c)))
bb=ba+d1
d2=int32(*_u8(a,uint32(c+1)))
bc=bb+d2
d3=int32(*_u8(a,uint32(c+2)))
bd=bc+d3
d4=int32(*_u8(a,uint32(c+3)))
be=bd+d4
d5=int32(*_u8(a,uint32(c+4)))
bf=be+d5
d6=int32(*_u8(a,uint32(c+5)))
bg=bf+d6
d7=int32(*_u8(a,uint32(c+6)))
bh=bg+d7
d8=int32(*_u8(a,uint32(c+7)))
bi=bh+d8
d9=int32(*_u8(a,uint32(c+8)))
bj=bi+d9
ea=int32(*_u8(a,uint32(c+9)))
bk=bj+ea
eb=int32(*_u8(a,uint32(c+10)))
bl=bk+eb
ec=int32(*_u8(a,uint32(c+11)))
bm=bl+ec
ed=int32(*_u8(a,uint32(c+12)))
bn=bm+ed
ee=int32(*_u8(a,uint32(c+13)))
bo=bn+ee
ef=int32(*_u8(a,uint32(c+14)))
bp=bo+ef
eg=int32(*_u8(a,uint32(c+15)))
w=bp+eg
Q=bb+a9+bc+bd+be+bf+bg+bh+bi+bj+bk+bl+bm+bn+bo+bp+w
bq=c+16
if bq!=a8{c=bq
a9=Q
ba=w
goto P
}
br=o&15
if br==0{Y=Q
Z=w
goto f
}
x=br
R=Q
S=w
y=a8
Q:bs=x&7
if bs==0{goto R
}
T=y
bt=R
bu=S
bv=bs
S:bw=1
bx=T+bw
eh=int32(*_u8(a,uint32(T)))
U=bu+eh
by=U+bt
bz=bv-bw
if bz!=0{T=bx
bt=by
bu=U
bv=bz
goto S
}
bA=bx
V=by
W=U
T:if uint32(x)<8{Y=V
Z=W
goto f
}
h=bA
bB=V
bC=W
U:ei=int32(*_u8(a,uint32(h)))
bD=bC+ei
ej=int32(*_u8(a,uint32(h+1)))
bE=bD+ej
ek=int32(*_u8(a,uint32(h+2)))
bF=bE+ek
el=int32(*_u8(a,uint32(h+3)))
bG=bF+el
em=int32(*_u8(a,uint32(h+4)))
bH=bG+em
en=int32(*_u8(a,uint32(h+5)))
bI=bH+en
eo=int32(*_u8(a,uint32(h+6)))
bJ=bI+eo
ep=int32(*_u8(a,uint32(h+7)))
X=bJ+ep
bK=X+(bJ+(bI+(bH+(bG+(bF+(bE+(bB+bD)))))))
bL=h+8
if bL!=x+y{h=bL
bB=bK
bC=X
goto U
}
Y=bK
Z=X
f:bM=65521
eq=base.I32_rem_u_s(Z,bM)
er=base.I32_rem_u_s(Y,bM)
bN=er
bO=eq
goto w
O:x=o
R=u
S=v
y=t
goto Q
R:bA=y
V=R
W=S
goto T
x:ad=ab
bR=ac
bS=bP
bT=bQ
V:bU=bS
bV=bT
ae= -5552
W:f=ad+ae
es=int32(*_u8(a,uint32(f)+uint32(_consts[30])))
bW=bV+es
et=int32(*_u8(a,uint32(f)+uint32(_consts[31])))
bX=bW+et
eu=int32(*_u8(a,uint32(f)+uint32(_consts[32])))
bY=bX+eu
ev=int32(*_u8(a,uint32(f)+uint32(_consts[33])))
bZ=bY+ev
ew=int32(*_u8(a,uint32(f)+uint32(_consts[34])))
b0=bZ+ew
ex=int32(*_u8(a,uint32(f)+uint32(_consts[35])))
b1=b0+ex
ey=int32(*_u8(a,uint32(f)+uint32(_consts[36])))
b2=b1+ey
ez=int32(*_u8(a,uint32(f)+uint32(_consts[37])))
b3=b2+ez
eA=int32(*_u8(a,uint32(f)+uint32(_consts[38])))
b4=b3+eA
eB=int32(*_u8(a,uint32(f)+uint32(_consts[39])))
b5=b4+eB
eC=int32(*_u8(a,uint32(f)+uint32(_consts[40])))
b6=b5+eC
eD=int32(*_u8(a,uint32(f)+uint32(_consts[41])))
b7=b6+eD
eE=int32(*_u8(a,uint32(f)+uint32(_consts[42])))
b8=b7+eE
eF=int32(*_u8(a,uint32(f)+uint32(_consts[43])))
b9=b8+eF
eG=int32(*_u8(a,uint32(f)+uint32(_consts[44])))
ca=b9+eG
eH=int32(*_u8(a,uint32(f)+uint32(_consts[45])))
af=ca+eH
cb=bW+bU+bX+bY+bZ+b0+b1+b2+b3+b4+b5+b6+b7+b8+b9+ca+af
cc=ae+16
if cc!=0{bU=cb
bV=af
ae=cc
goto W
}
cd=65521
ce=base.I32_rem_u_s(cb,cd)
cf=base.I32_rem_u_s(af,cd)
cg=5552
ch=ad+cg
ag=bR-cg
if 5551<uint32(ag){ad=ch
bR=ag
bS=ce
bT=cf
goto V
}
z=ch
p=ag
A=ce
B=cf
goto y
z:if uint32(p)<16{goto X
}
ci=z+p&8176
d=z
cj=A
ck=B
Y:eI=int32(*_u8(a,uint32(d)))
cl=ck+eI
eJ=int32(*_u8(a,uint32(d+1)))
cm=cl+eJ
eK=int32(*_u8(a,uint32(d+2)))
cn=cm+eK
eL=int32(*_u8(a,uint32(d+3)))
co=cn+eL
eM=int32(*_u8(a,uint32(d+4)))
cp=co+eM
eN=int32(*_u8(a,uint32(d+5)))
cq=cp+eN
eO=int32(*_u8(a,uint32(d+6)))
cr=cq+eO
eP=int32(*_u8(a,uint32(d+7)))
cs=cr+eP
eQ=int32(*_u8(a,uint32(d+8)))
ct=cs+eQ
eR=int32(*_u8(a,uint32(d+9)))
cu=ct+eR
eS=int32(*_u8(a,uint32(d+10)))
cv=cu+eS
eT=int32(*_u8(a,uint32(d+11)))
cw=cv+eT
eU=int32(*_u8(a,uint32(d+12)))
cx=cw+eU
eV=int32(*_u8(a,uint32(d+13)))
cy=cx+eV
eW=int32(*_u8(a,uint32(d+14)))
cz=cy+eW
eX=int32(*_u8(a,uint32(d+15)))
C=cz+eX
ah=cl+cj+cm+cn+co+cp+cq+cr+cs+ct+cu+cv+cw+cx+cy+cz+C
cA=d+16
if cA!=ci{d=cA
cj=ah
ck=C
goto Y
}
cB=p&15
if cB==0{ap=ah
aq=C
goto g
}
D=cB
ai=ah
aj=C
E=ci
Z:cC=D&7
if cC==0{goto aa
}
ak=E
cD=ai
cE=aj
cF=cC
ab:cG=1
cH=ak+cG
eY=int32(*_u8(a,uint32(ak)))
al=cE+eY
cI=al+cD
cJ=cF-cG
if cJ!=0{ak=cH
cD=cI
cE=al
cF=cJ
goto ab
}
cK=cH
am=cI
an=al
ac:if uint32(D)<8{ap=am
aq=an
goto g
}
i=cK
cL=am
cM=an
ad:eZ=int32(*_u8(a,uint32(i)))
cN=cM+eZ
e0=int32(*_u8(a,uint32(i+1)))
cO=cN+e0
e1=int32(*_u8(a,uint32(i+2)))
cP=cO+e1
e2=int32(*_u8(a,uint32(i+3)))
cQ=cP+e2
e3=int32(*_u8(a,uint32(i+4)))
cR=cQ+e3
e4=int32(*_u8(a,uint32(i+5)))
cS=cR+e4
e5=int32(*_u8(a,uint32(i+6)))
cT=cS+e5
e6=int32(*_u8(a,uint32(i+7)))
ao=cT+e6
cU=ao+(cT+(cS+(cR+(cQ+(cP+(cO+(cL+cN)))))))
cV=i+8
if cV!=D+E{i=cV
cL=cU
cM=ao
goto ad
}
ap=cU
aq=ao
g:cW=65521
e7=base.I32_rem_u_s(aq,cW)
e8=base.I32_rem_u_s(ap,cW)
cX=e8
cY=e7
goto A
X:D=p
ai=A
aj=B
E=z
goto Z
aa:cK=E
am=ai
an=aj
goto ac
B:fa=28254668
fb= *(*int32)(unsafe.Add(a,_consts[26]))
if c2!= -1{goto ae
}
F=fb
af: *(*int32)(unsafe.Add(a,_consts[26]))=F
c3= *(*int32)(unsafe.Add(a,_consts[28]))
if c3==0{goto ag
}
c5=c3
ah:if uint32(F)<=76{goto ai
}
c6=0
aj:fc=int32(*_u16(a,uint32(c6<<1)+uint32(_consts[29])))
fd= *_i32(a,uint32(c5)+20)
fe=Fn37851(m,fc+26781896,fd)
a=m.M
*_i32(a,uint32(b)+36)=fe
*_i32(a,uint32(b)+32)=g
Fn5134(m,2,9741269,b+32)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg=int32(*_u8(a,uint32(j)+4))
if fg&64!=0{goto h
}
fh= *_i32(a,uint32(j))
c7=fh-1
*_i32(a,uint32(j))=c7
if c7!=0{goto h
}
Fn11415(m,j)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
h:fj=Fn14042(m,k)
a=m.M
Fn11415(m,l)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
fl=m.G0
ar=fl-16
m.G0=ar
c8=Fn14097(m,g,ar+12,28254700,28254704,1)
a=m.M
if c8== -1{goto ak
}
fm= *(*int32)(unsafe.Add(a,_consts[46]))
fn=Fn37760(m,c8,fm)
a=m.M
al:m.G0=ar+16
Fn11415(m,g)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
goto b
ae:F=6
goto af
ag:c4=28255024
*(*int32)(unsafe.Add(a,_consts[28]))=c4
c5=c4
goto ah
ai:c6=F
goto aj
ak: *(*int32)(unsafe.Add(a,_consts[26]))=44
goto al
C:da= *(*int32)(unsafe.Add(a,_consts[26]))
db= *(*int32)(unsafe.Add(a,_consts[28]))
if db==0{goto am
}
dd=db
an:if uint32(da)<=76{goto ao
}
de=0
ap:fv=int32(*_u16(a,uint32(de<<1)+uint32(_consts[29])))
fw= *_i32(a,uint32(dd)+20)
fx=Fn37851(m,fv+26781896,fw)
a=m.M
*_i32(a,uint32(b)+20)=fx
*_i32(a,uint32(b)+16)=g
Fn5134(m,2,9741308,b+16)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
goto D
am:dc=28255024
*(*int32)(unsafe.Add(a,_consts[28]))=dc
dd=dc
goto an
ao:de=da
goto ap
}
func Fn5464(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var u,c,i,j,v,w,x,y,z,A,d,k,B,l,C,D int32
var e,E,F,f,G,H,g,I,J,n,K,o,b,L,N,p int32
var q,O,P,r,s,Q,h int32
var R,S,t int64
u=m.G0
c=u-16
m.G0=c
i= -1
j= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(j)+4)
if v==0{h=i
goto c
}
R=int64(*_i32(a,uint32(l0)+32))
if R<=l1{h=i
goto c
}
w=Fn13254(m)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
*_i32(a,uint32(l2)+8)=775
*_i32(a,uint32(l2))=w
y=Fn13254(m)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=y
A= *_i32(a,uint32(j)+8)
d=A+base.I32_wrap_i64(l1)*112
k= *_i32(a,uint32(d)+40)
if k!=0{goto d
}
e:l= *_i32(a,uint32(d)+84)
if l&1!=0{goto f
}
e=l
g:if e&2!=0{goto h
}
f=e
i:if f&8!=0{goto j
}
g=f
k:if g&4!=0{goto l
}
n=g
m:if n&16!=0{goto n
}
o:o= *_i32(a,uint32(d)+96)
switch o{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8:goto x
case 9:goto y
case 10:goto z
case 11:goto A
case 12:goto B
case 13:goto C
case 14:goto D
default:p=o
case 16:goto E
case 242:goto F
case 245:goto G
case 246:goto H
case 247:goto I
case 248:goto J
case 249:goto K
case 250:goto L
case 251:goto M
case 252:goto N
case 253:goto O
case 254:b=9280837
goto a
case 255:goto P
}
Q:q=p-1
if uint32(q)<=15{goto R
}
t=2
S:Fn11550(m,l2,8915958,8,t)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
Fn11557(m,l2,8577833,5,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
r= *_i32(a,uint32(d)+24)
if r!=0{goto T
}
s=9844351
U:Fn11555(m,l2,8952291,5,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
h=0
c:m.G0=c+16
return h
b:return 0
d:Fn11555(m,l2,8867898,9,k)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto e
f:Fn11571(m,c,8793150)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(d)+84)
e=D
goto g
h:Fn11571(m,c,8413203)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F= *_i32(a,uint32(d)+84)
f=F
goto i
j:Fn11571(m,c,8413902)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(d)+84)
g=H
goto k
l:Fn11571(m,c,8413514)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(d)+84)
n=J
goto m
n:Fn11571(m,c,9138100)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto o
a:Fn11555(m,l2,8916298,11,b)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N= *_i32(a,uint32(d)+96)
p=N
goto Q
v:b=9260975
goto a
N:b=9325699
goto a
M:b=9325534
goto a
L:b=9325510
goto a
K:b=9325294
goto a
B:b=9299107
goto a
A:b=9299296
goto a
G:b=9243959
goto a
F:b=9225305
goto a
D:b=9292903
goto a
z:b=9292929
goto a
I:b=9252971
goto a
J:b=9194927
goto a
C:b=9235719
goto a
w:b=9238657
goto a
P:b=9167618
goto a
H:b=9265329
goto a
p:b=9265332
goto a
u:b=9303468
goto a
t:b=9197810
goto a
y:b=9394270
goto a
x:b=9278831
goto a
s:b=9278852
goto a
r:b=9184857
goto a
E:b=9193539
goto a
q:b=9168738
goto a
O:b=9279505
goto a
R:S=int64(*_u8(a,uint32(q)+uint32(_consts[47])))
t=S
goto S
T:s=r
goto U
}
func Fn5610(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bq,c,br,ar,bs,w,bt,x,e,bu,bv,y,bw,as,bx,Q int32
var R,at,au,av,z,aw,A,ax,by,S,bz,bA,T,bB,ay,bC int32
var bD,az,aA,aB,aC,bE,aD,f,aE,bF,bG,bH,aF,bI,bJ,aG int32
var bK,l,n,bL,aH,bM,bN,bO,bP,bQ,bR,bS,aI,bT,aJ,bU int32
var bV,aK,bW,aL,bX,aM,aN,B,bY,aO,U,C,o,bZ,b0,b int32
var b1,b2,aP,b3,b4,b5,V,W,D,b6,b7,X,E,aQ,b8,Y int32
var Z,b9,ca,aR,cb,g,aS,i,F,p,aa,aT,cc,aU,cd,aV int32
var aW,aX,G,H,ab,aY,aZ,ac,a0,a1,ce,ad,ae,cf,cg,a2 int32
var af,q,a3,ag,I,ch,ci,ah,J,a4,cj,ai,aj,ck,cl,a5 int32
var cm,h,a6,j,K,r,ak,a7,cn,a8,co,a9,ba,bb,L,N int32
var al,bc,bd,am,be,bf,cp,an,ao,cq,cr,bg,ap,s,bh,bi int32
var O,t,bj,cs,aq,ct,bk,cu,u,d,cv,bl,cw,cx,cy,cz int32
var cA,k,bm,cB,cC,cD,bn,cE,v,cF,bo int32
var cG,bp,P,cH,cI int64
_,_=bR,cx
bq=m.G0
c=bq-32
m.G0=c
br= *_i32(a,uint32(l0)+28)
if br!=2{goto t
}
x=l0+48
e= *(*int32)(unsafe.Add(a,_consts[48]))
bu=int32(*_u8(a,uint32(l0)+56))
if bu==8{goto u
}
S=e
v:if S==0{goto w
}
bA= *_i32(a,uint32(S)+4)
az=1
aA=3
aB=x
aC=bA+20
x:Fn11503(m,aA,az,aC,0,aB)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
b:m.G0=c+32
return
t:ar=2
Fn11502(m,ar,ar)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
w=0
Fn11503(m,1,w,w,w,w)
a=m.M
bt=m.ExcPending
if bt==0{goto b
}
a:return
l:aD= *_i32(a,uint32(x))
f= *_i32(a,uint32(aD-12))
if f==0{goto y
}
bp= *_i64(a,uint32(c)+8)
if bp<0{goto z
}
if f==0{goto A
}
bH= *_i32(a,uint32(f)+4)
aF=bH
B:if base.I64_extend_i32_s(aF)<=bp{goto C
}
switch l2-2{case 0:goto D
case 1:goto E
case 2:goto F
default:}
bJ= *_i32(a,uint32(c)+8)
aG=Fn36666(m,f,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
l=Fn37997(m,aG)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
aH=n+20
if l!=0{goto G
}
H: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=n
bM=0
*_u8(a,uint32(l+aH))=uint8(bM)
goto b
g:T=l0- -64
bB=int32(*_u8(a,uint32(l0)+72))
if bB==4{goto I
}
ay=2
bC=Fn11526(m,T,c+8,ay)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC!=0{goto l
}
az=ay
aA=9
aB=T
aC=0
goto x
u:if e==0{goto g
}
bv= *_i32(a,uint32(x))
y= *_i32(a,uint32(bv)+16)
if y==e{goto g
}
bw=int32(*_u8(a,uint32(e)+16))
if bw&1!=0{goto J
}
av=y
K:z= *_i32(a,uint32(av)+8)
aw=base.B2i32(z==e)
if z==e{A=aw
goto h
}
if z!=0{av=z
goto K
}
A=aw
h:ax=A
L:if ax!=0{goto g
}
by= *(*int32)(unsafe.Add(a,_consts[48]))
S=by
goto v
J:as= *_i32(a,uint32(y)+312)
if as==0{goto M
}
bx= *_i32(a,uint32(y)+328)
Q=bx
R=as-1
N:at= *_i32(a,uint32(Q))
au=base.B2i32(at==e)
if at==e{A=au
goto h
}
if R!=0{Q=Q+4
R=R-1
goto N
}
A=au
goto h
M:ax=0
goto L
w:Fn11503(m,9,1,0,18,x)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto b
I:cG= *_i64(a,uint32(T))
*_i64(a,uint32(c)+8)=cG
goto l
y:aE=0
Fn13876(m,aE,9048848,aE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto b
z:Fn11511(m,2,9434711,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
A:aF=0
goto B
C:Fn11511(m,2,8508940,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
c: *_i32(a,uint32(l1))=v
cF= *_i32(a,uint32(v)+4)
if cF&64!=0{goto O
}
bo=262
P: *_i32(a,uint32(l1)+8)=bo
goto b
m:Fn36628(m,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
v=bn
goto c
F:cB= *_i32(a,uint32(c)+8)
cC=Fn36669(m,f,cB)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(cC)
goto b
E:bQ= *_i32(a,uint32(aD-16))
bR=27991832
bS= *_i32(a,uint32(c)+8)
aI=Fn36669(m,f,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
P=base.I64_extend_i32_u(aI)
aJ=0
bU=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if bU&4!=0{goto Q
}
aL= *(*int32)(unsafe.Add(a,_consts[50]))
bX= *(*int32)(unsafe.Add(a,_consts[51]))
aM= *_i32(a,uint32(aL+(bX|base.I32_wrap_i64(P))<<2))
if aM== -1{U=aJ
goto i
}
aN=aM
R:B=aN+aL
cI= *_i64(a,uint32(B)+16)
if cI!=P{goto n
}
bY= *_i32(a,uint32(B)+24)
if bY!=0{goto n
}
C=B
o:if C!=0{goto S
}
b=Fn36649(m,bQ,8916213)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b!=0{goto T
}
U:b4= *(*int32)(unsafe.Add(a,_consts[3]))
v=b4
goto c
D:bN= *_i32(a,uint32(c)+8)
bO=Fn36670(m,f,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(bO)
goto b
G:base.MemoryCopy(m,aH,aG,l)
goto H
i:C=U
goto o
Q:cH=int64(*(*uint32)(unsafe.Add(a,_consts[52])))
if uint64(P)<uint64(cH){goto V
}
W:C=0
goto o
V:bV= *(*int32)(unsafe.Add(a,_consts[50]))
aK=bV+base.I32_wrap_i64(P)<<4
bW=int32(*_u8(a,uint32(aK)+8))
if bW!=0{U=aK
goto i
}
goto W
X:U=aJ
goto i
n:aO= *_i32(a,uint32(B)+12)
if aO!= -1{aN=aO
goto R
}
goto X
S:o= *_i32(a,uint32(C))
bZ=int32(*_u8(a,uint32(o)+4))
if bZ&64!=0{v=o
goto c
}
b0= *_i32(a,uint32(o))
*_i32(a,uint32(o))=b0+1
v=o
goto c
Y:if b==0{goto Z
}
b5= *_i32(a,uint32(b))
V=b5
aa:W=9017430
D= -1
if b==0{q=D
goto d
}
b6=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if b6==0{q=D
goto d
}
b7= *_i32(a,uint32(b)+8)
if b7==0{q=D
goto d
}
X=W
ab:E=int32(*_u8(a,uint32(X)))
if E==34{goto j
}
if E==0{goto ac
}
cb=Fn34283(m,E)
a=m.M
if cb==base.I32_extend8_s(E){X=X+1
goto ab
}
j:g=Fn37993(m,W)
a=m.M
if g==0{q=D
goto d
}
aS=int32(*_u8(a,uint32(g)))
if aS!=0{goto ad
}
aZ=g
ae:ac=0
*_u8(a,uint32(aZ))=uint8(ac)
a0= -1
a1= *_i32(a,uint32(b)+4)
if a1<=ac{af=a0
goto p
}
ce= *_i32(a,uint32(b)+8)
ad=ce
ae=ac
af:cf= *_i32(a,uint32(ad))
cg=Fn37990(m,g,cf)
a=m.M
if cg==0{goto ag
}
a2=ae+1
if a1!=a2{ad=ad+28
ae=a2
goto af
}
af=a0
p:Fn38023(m,g)
a=m.M
q=af
d:a3=q
ah:ag=8934105
I= -1
if b==0{s=I
goto e
}
ch=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if ch==0{s=I
goto e
}
ci= *_i32(a,uint32(b)+8)
if ci==0{s=I
goto e
}
ah=ag
ai:J=int32(*_u8(a,uint32(ah)))
if J==34{goto k
}
if J==0{goto aj
}
cm=Fn34283(m,J)
a=m.M
if cm==base.I32_extend8_s(J){ah=ah+1
goto ai
}
k:h=Fn37993(m,ag)
a=m.M
if h==0{s=I
goto e
}
a6=int32(*_u8(a,uint32(h)))
if a6!=0{goto ak
}
bd=h
al:am=0
*_u8(a,uint32(bd))=uint8(am)
be= -1
bf= *_i32(a,uint32(b)+4)
if bf<=am{ap=be
goto q
}
cp= *_i32(a,uint32(b)+8)
an=cp
ao=am
am:cq= *_i32(a,uint32(an))
cr=Fn37990(m,h,cq)
a=m.M
if cr==0{goto an
}
bg=ao+1
if bf!=bg{an=an+28
ao=bg
goto am
}
ap=be
q:Fn38023(m,h)
a=m.M
s=ap
e:bh=s
ao:if V<=0{goto ap
}
bi=0
O=bi
t=bi
aq:bj=Fn36673(m,b,O,a3)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if bj==0{k=t
goto f
}
aq=Fn36673(m,b,O,bh)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if aq==0{k=t
goto f
}
bk=Fn37980(m,bj,0,10)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
u=Fn37997(m,aq)
a=m.M
d=Fn11462(m,(u+28)&-8)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(d)+16)=u
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
bl=d+20
if u!=0{goto ar
}
as:cw=0
*_u8(a,uint32(u+bl))=uint8(cw)
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=d
cx=Fn13303(m,27991832,base.I64_extend_i32_u(bk),c+16)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if t!=0{k=t
goto f
}
if bk!=aI{k=0
goto f
}
cz=int32(*_u8(a,uint32(d)+4))
if cz&64==0{goto at
}
au:k=d
f:bm=O+1
if bm!=V{O=bm
t=k
goto aq
}
bn=k
goto m
T:if b==0{goto av
}
b2= *_i32(a,uint32(b)+28)
aP=b2
aw:if aP==2{goto Y
}
Fn36628(m,b)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto U
av:aP=7
goto aw
Z:V=0
goto aa
ac:aQ= *_i32(a,uint32(b)+4)
if aQ<=0{goto j
}
b8= *_i32(a,uint32(b)+8)
Y=b8
Z=0
ax:b9= *_i32(a,uint32(Y))
ca=Fn37990(m,W,b9)
a=m.M
if ca==0{goto ay
}
aR=Z+1
if aQ!=aR{Y=Y+28
Z=aR
goto ax
}
goto j
ay:a3=Z
goto ah
ad:i=g
F=aS
p=g
aa=0
az:if aa&1!=0{goto aA
}
aU=F&255
if aU==34{goto aB
}
cd=Fn34283(m,aU)
a=m.M
aV=cd
aC:aW=aV
aX=i
aD: *_u8(a,uint32(p))=uint8(aW)
G=aX
H=p+1
ab=aa
r:aY=int32(*_u8(a,uint32(G)+1))
if aY!=0{i=G+1
F=aY
p=H
aa=ab
goto az
}
aZ=H
goto ae
aA:if F&255!=34{aV=F
goto aC
}
aT=34
cc=int32(*_u8(a,uint32(i)+1))
if cc==aT{aW=aT
aX=i+1
goto aD
}
G=i
H=p
ab=0
goto r
aB:G=i
H=p
ab=1
goto r
ag:af=ae
goto p
aj:a4= *_i32(a,uint32(b)+4)
if a4<=0{goto k
}
cj= *_i32(a,uint32(b)+8)
ai=cj
aj=0
aE:ck= *_i32(a,uint32(ai))
cl=Fn37990(m,ag,ck)
a=m.M
if cl==0{goto aF
}
a5=aj+1
if a4!=a5{ai=ai+28
aj=a5
goto aE
}
goto k
aF:bh=aj
goto ao
ak:j=h
K=a6
r=h
ak=0
aG:if ak&1!=0{goto aH
}
a8=K&255
if a8==34{goto aI
}
co=Fn34283(m,a8)
a=m.M
a9=co
aJ:ba=a9
bb=j
aK: *_u8(a,uint32(r))=uint8(ba)
L=bb
N=r+1
al=ak
s:bc=int32(*_u8(a,uint32(L)+1))
if bc!=0{j=L+1
K=bc
r=N
ak=al
goto aG
}
bd=N
goto al
aH:if K&255!=34{a9=K
goto aJ
}
a7=34
cn=int32(*_u8(a,uint32(j)+1))
if cn==a7{ba=a7
bb=j+1
goto aK
}
L=j
N=r
al=0
goto s
aI:L=j
N=r
al=1
goto s
an:ap=ao
goto q
ap:bn=0
goto m
ar:base.MemoryCopy(m,bl,aq,u)
goto as
at:cA= *_i32(a,uint32(d))
*_i32(a,uint32(d))=cA+1
goto au
O:bo=6
goto P
}
func Fn5636(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,K,b,L,N,O,P,k,l,Q,R,S,T,U,V,W int32
var n,X,o,Y,Z,aa,ab,ac,ad,ae,af,p,ag,q,ah,ai int32
var aj,ak,r,s,al,am,an,ao,ap,t,u,aq,v,ar,as,at int32
var au,av,w,x,aw,y,ax,ay,az,d,e,c,f,aA,aB,z int32
var aC,aD,aE,A,g,i,B,aF,j,aG,C,aH,D,aI,aJ,aK int32
var E,aL,F,aM,G,aN,aO,aP,H int32
var I,J int64
_=aO
h=0
K=m.G0
b=K-112
m.G0=b
*_i32(a,uint32(b)+104)=h
L= *_i32(a,uint32(l0)+28)
N= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(b)+68)=N
*_i32(a,uint32(b)+64)=b+104
*_i32(a,uint32(b)+72)=b+92
*_i32(a,uint32(b)+76)=b+88
O=Fn11534(m,L,9207640,b- -64)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto h
}
Z= *_i32(a,uint32(l0)+28)
aa= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(b)+52)=aa
*_i32(a,uint32(b)+48)=b+104
*_i32(a,uint32(b)+56)=b+96
*_i32(a,uint32(b)+60)=b+88
ab=Fn11534(m,Z,9204982,b+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto i
}
ai= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=b+88
*_i32(a,uint32(b)+32)=b+92
aj=Fn11534(m,ai,9208792,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto j
}
as= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+88
*_i32(a,uint32(b)+16)=b+96
at=Fn11534(m,as,9204983,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto k
}
ay= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=ay
Fn13879(m,8758811,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:m.G0=b+112
return
c:c= *_i32(a,uint32(d))
f= *_i32(a,uint32(b)+88)
aA= *_i32(a,uint32(f)+16)
switch aA-1{case 0:goto l
case 1:goto m
default:}
e:Fn13880(m,9580373,0)
a=m.M
aE=m.ExcPending
if aE==0{goto b
}
a:return
h:k= *_i32(a,uint32(b)+92)
l=k+20
Q=Fn37980(m,l,b+96,10)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+96)
T= *_i32(a,uint32(k)+16)
if S!=l+T{goto n
}
V= *_i32(a,uint32(b)+104)
W= *_i32(a,uint32(V))
n=W-16
X= *_i32(a,uint32(n))
if X!=0{d=n
e=Q
goto c
}
o=0
Fn13876(m,o,9048978,o)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
n:Fn13880(m,9047217,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
i:I= *_i64(a,uint32(b)+96)
if I<=0{goto o
}
ae= *_i32(a,uint32(b)+104)
af= *_i32(a,uint32(ae))
p=af-16
ag= *_i32(a,uint32(p))
if ag!=0{goto p
}
q=0
Fn13876(m,q,9048978,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
o:Fn13880(m,9047217,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
p:d=p
e=base.I32_wrap_i64(I)
goto c
j:r= *_i32(a,uint32(b)+92)
s=r+20
al=Fn37980(m,s,b+108,10)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+108)
ao= *_i32(a,uint32(r)+16)
if an!=s+ao{goto q
}
t= *(*int32)(unsafe.Add(a,_consts[56]))
u=0
Fn10898(m,u,8192,9042920,u)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if t!=0{goto r
}
v=0
Fn13876(m,v,8505735,v)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
q:Fn13880(m,9047217,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
r:d=t-16
e=al
goto c
k:J= *_i64(a,uint32(b)+96)
if J<=0{goto s
}
w= *(*int32)(unsafe.Add(a,_consts[56]))
x=0
Fn10898(m,x,8192,9042920,x)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if w!=0{goto t
}
y=0
Fn13876(m,y,8505735,y)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
s:Fn13880(m,9047217,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
t:d=w-16
e=base.I32_wrap_i64(J)
goto c
d:B=Fn36687(m,c,e,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if B!= -1{G=B
goto f
}
if i!=0{goto u
}
F=0
Fn10898(m,F,2,8522290,F)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:g=A
i=1
goto d
v:A=131072
goto g
m:z=393216
aC=int32(*_u16(a,uint32(f)+20))
if aC==11122{goto w
}
aD=int32(*_u16(a,uint32(f)+20))
if aD==11127{A=z
goto g
}
goto e
l:aB=int32(*_u8(a,uint32(f)+20))
switch aB-114{case 0:g=262144
i=h
goto d
default:goto e
case 5:goto v
}
w:g=z
i=h
goto d
f:aN= *(*int32)(unsafe.Add(a,_consts[57]))
aO=Fn11547(m,l1,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
H= *_i32(a,uint32(l1))
*_i32(a,uint32(H-4))=G
*_i32(a,uint32(H-8))=c
goto b
u:j=Fn36693(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if j==0{goto x
}
D=Fn36687(m,c,j,g)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if D!= -1{G=D
goto f
}
aJ=Fn36695(m,c,j)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ== -1{goto y
}
E=8522290
z:Fn10898(m,0,2,E,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
x:C=0
Fn10898(m,C,2,8522329,C)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:E=9239549
goto z
}
func Fn6617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var T,b,h,p,w,U,d,x,y,q,z,s,i,V,W,X int32
var Y,Z,r,aa,A,c,B,ab,e,C,ac,D,ad,t,ae,E int32
var j,F,k,af,G,ag,H,ah,I,ai,J,aj,u,ak,al,am int32
var an,K,ao,ap,aq,L,ar,as,at,au,N,av,aw,ax,ay,az int32
var l,aA,n,O,aB,aC,aD,aE,aF,aG,aH,f,P,Q,o,aI int32
var R,aJ,aK,aL,aM,S,aN,aO,aP,g int32
var aQ,v,aR int64
T=m.G0
b=T-48
m.G0=b
h= -1
p= *_i32(a,uint32(l1)+16)
if p==0{g=h
goto b
}
w=l1+20
U= *_i32(a,uint32(w))
d= *_i32(a,uint32(l0))
x= *_i32(a,uint32(d))
y=base.I32_rem_u_s(U,x)
q=0
z=d
s=x
i:i= *_i32(a,uint32(z)+8)
if uint32(y)<uint32(q){r=s
goto d
}
V= *_i32(a,uint32(i)+4)
if uint32(V+q)<=uint32(y){r=s
goto d
}
W= *_i32(a,uint32(i))
X=Fn6590(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto j
}
Z= *_i32(a,uint32(d))
r=Z
d:aa= *_i32(a,uint32(i)+4)
A=aa+q
if uint32(A)<uint32(r){q=A
z=i
s=r
goto i
}
k:B=0
Fn10898(m,B,2,8953885,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g=h
b:m.G0=b+48
return g
l:e= *_i32(a,uint32(d)+16)
if e==0{goto c
}
C= *_i32(a,uint32(e)+4)
if C&64!=0{goto c
}
ac= *_i32(a,uint32(e))
D=ac-1
*_i32(a,uint32(e))=D
if D!=0{goto c
}
if C&128!=0{goto m
}
Fn11415(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c:t= *_i32(a,uint32(c)+136)
if t==0{goto n
}
ae= *_i32(a,uint32(t)+16)
E=t+20
j=ae
o:F=j+p
k=Fn11462(m,(F+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(k)+16)=F
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
G=k+20
if j!=0{goto p
}
q:if p!=0{goto r
}
s: *_i32(a,uint32(d)+16)=k
aQ=Fn13411(m,8829071,27)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
H= *_i32(a,uint32(d)+16)
if aQ!=0{goto t
}
*_i32(a,uint32(b))=H
am=Fn6514(m,c,0,b+44,9196094,9223099,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
K=am
u:ao=Fn6618(m,c,d+12)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto v
}
w:as= *_i32(a,uint32(b)+44)
at=Fn6489(m,c,as,K)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<0{goto x
}
ay= *_i32(a,uint32(b)+44)
Fn11415(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
l=Fn6501(m,c,b+36)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
n= *_i32(a,uint32(b)+36)
if l!=0{goto e
}
if n== -1{goto e
}
O=0
Fn10898(m,O,2,8653997,O)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g=h
goto b
j:c= *_i32(a,uint32(i))
if c!=0{goto l
}
goto k
a:return 0
m:Fn38023(m,e)
a=m.M
goto c
n:E=23338592
j=17
goto o
p:base.MemoryCopy(m,G,E,j)
goto q
r:base.MemoryCopy(m,j+G,w,p)
goto s
t:v=Fn13411(m,8929809,22)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if 2147483648<=v{goto y
}
if v<=0{goto z
}
u=base.I32_wrap_i64(v)
f: *_i32(a,uint32(b)+28)=u
*_i32(a,uint32(b)+24)=2
*_i32(a,uint32(b)+20)=9175169
*_i32(a,uint32(b)+16)=H
ak=Fn6514(m,c,0,b+44,9174659,8997892,b+16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
K=ak
goto u
y:I=0
Fn10898(m,I,8,9467125,I)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
u=2147483647
goto f
z:J=0
Fn10898(m,J,8,8599835,J)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
u=1440
goto f
A:S=0
Fn10898(m,S,2,8809719,S)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+44)
Fn11415(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
g=h
goto b
v:aR=Fn13411(m,8407095,35)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if aR==0{goto A
}
L=0
Fn10898(m,L,2,8408643,L)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto w
x:N=0
Fn10898(m,N,2,8653997,N)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+44)
Fn11415(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
g=h
goto b
e:if n<0{goto B
}
aD= *_i32(a,uint32(c)+120)
if aD==0{goto g
}
aE=Fn6597(m,c,b+40,b+32,l,n)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto g
}
aG= *_i32(a,uint32(b)+32)
aH= *_i32(a,uint32(b)+40)
f=aG
P=aH
Q=0
C:o=Fn11462(m,(f+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(o)+16)=f
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
R=o+20
if f!=0{goto D
}
E: *_i32(a,uint32(l2))=o
aJ=0
*_u8(a,uint32(f+R))=uint8(aJ)
if Q!=0{goto h
}
aK= *_i32(a,uint32(b)+40)
Fn11415(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
h:Fn11415(m,l)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=0
goto b
B:aC= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l2))=aC
goto h
g: *_i32(a,uint32(b)+32)=n
*_i32(a,uint32(b)+40)=l
f=n
P=l
Q=1
goto C
D:base.MemoryCopy(m,R,P,f)
goto E
}
func Fn7566(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,j,c,r,C,e,D,al,s,am,an,E,t,f,ao,ap int32
var k,l,aq,ar,F,u,v,w,G,x,n,as,y,z,H,I int32
var J,K,L,at,au,av,N,O,P,aw,ax,Q,ay,A,R,S int32
var T,az,U,d,aA,g,V,o,b,aB,p,h,aC,aD,aE,W int32
var X,Y,aF,aG,aH,q,i,Z,aa,aI,aJ,ab,aK,aL,ac,aM int32
var aN,ad,ae,af,aO,ag,ah,ai,aP,aj,ak int32
B=0
j=m.G0
c=j+ -64
m.G0=c
*_i32(a,uint32(l0)+8)=1
if l2==B{goto b
}
r= *_i32(a,uint32(l2)+44)
if r==0{goto f
}
C=8991167
if r!=0{goto k
}
l:t=0
g:if t==0{goto f
}
*_i32(a,uint32(l0)+8)=1
b:m.G0=c- -64
return l0
f:f= *_i32(a,uint32(l2)+12)
if f!=0{goto m
}
ax= *(*int32)(unsafe.Add(a,_consts[3]))
aj=ax
ak=6
n: *_i32(a,uint32(l0)+8)=ak
*_i32(a,uint32(l0))=aj
goto b
k:e=r
o:D= *_i32(a,uint32(e)+8)
if D==0{goto c
}
al=Fn37990(m,D,8796988)
a=m.M
if al!=0{goto c
}
s= *_i32(a,uint32(e)+36)
if s==0{goto p
}
am= *_i32(a,uint32(s)+8)
an=Fn37990(m,am,C)
a=m.M
if an==0{t=e
goto g
}
c:E= *_i32(a,uint32(e)+24)
if E!=0{e=E
goto o
}
goto l
p:if C|s!=0{goto c
}
t=e
goto g
h:ay= *_i32(a,uint32(Q)+40)
A=Fn37997(m,ay)
a=m.M
if A&1!=0{goto q
}
U=int32(uint32(A)>>1)
d=Fn11462(m,(U+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(d)+16)=U
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
if A!=0{goto r
}
ai=0
s:aP=0
*_u8(a,uint32(ai+d)+20)=uint8(aP)
aj=d
ak=262
goto n
m:ao= *_i32(a,uint32(f)+4)
switch ao-3{case 0:goto t
case 1:goto u
default:}
i:if l1!=0{goto v
}
P=8707918
w: *_i32(a,uint32(c))=P
Fn13870(m,1,8968961,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
u:av= *_i32(a,uint32(f)+24)
if av==0{Q=f
goto h
}
goto i
t:ap= *_i32(a,uint32(f)+24)
if ap!=0{goto i
}
k= *_i32(a,uint32(f)+40)
l=k
x:aq=int32(*_u8(a,uint32(l)))
switch aq{case 0:goto y
default:case 9,10,13:goto z
}
A:l=l+1
goto x
y:F=k-1
B:u=F+1
v=int32(*_u8(a,uint32(u)))
if v==32{F=u
goto B
}
if v!=0{goto C
}
K=k
L=0
D:at=0
*_u8(a,uint32(L+K))=uint8(at)
au= *_i32(a,uint32(l2)+12)
Q=au
goto h
z:ar=32
*_u8(a,uint32(l))=uint8(ar)
goto A
C:w=u
G=B
x=v
n=k
E:if x&255!=32{goto j
}
if G&255!=32{goto j
}
y=n
z=32
F:H=w+1
I=int32(*_u8(a,uint32(H)))
if I!=0{w=H
G=z
x=I
n=y
goto E
}
if z&255==32{goto G
}
J=0
H:K=y
L=J
goto D
j: *_u8(a,uint32(n))=uint8(x)
as=int32(*_u8(a,uint32(w)))
y=n+1
z=as
goto F
G:J= -1
goto H
v:N= *_i32(a,uint32(l1)+4)
if N!=0{goto I
}
O=8707918
J:P=O
goto w
I:O=N
goto J
a:return 0
q:if l1!=0{goto K
}
T=8707918
L: *_i32(a,uint32(c)+48)=T
Fn13870(m,1,8540927,j+-16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
K:R= *_i32(a,uint32(l1)+4)
if R!=0{goto M
}
S=8707918
N:T=S
goto L
M:S=R
goto N
r:g=d+20
V=0
o=V
b=V
O:aB= *_i32(a,uint32(l2)+12)
p= *_i32(a,uint32(aB)+40)
h=int32(*_u8(a,uint32(p+o)))
if uint32((h-48)&255)<=9{goto P
}
if uint32((h-97)&255)<=5{goto Q
}
if uint32((h-65)&255)<=5{goto R
}
if l1!=0{goto S
}
Y=8707918
T: *_i32(a,uint32(c)+32)=Y
Fn13870(m,1,9568395,j+-32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l2)+12)
aH= *_i32(a,uint32(aG)+40)
q=aH
d:i=int32(*_u8(a,uint32(o+q+1)))
Z=i-48
if uint32(Z&255)<=9{goto U
}
if uint32((i-97)&255)<=5{goto V
}
if uint32((i-65)&255)<=5{goto W
}
if l1!=0{goto X
}
af=8707918
Y: *_i32(a,uint32(c)+16)=af
Fn13870(m,1,9568395,j+-48)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e:ag=b+1
ah= *_i32(a,uint32(d)+16)
if uint32(ag)<uint32(ah){o=o+2
b=ag
goto O
}
ai=ah
goto s
P:aC=h<<4
*_u8(a,uint32(b+g))=uint8(aC)
q=p
goto d
Q:aD=h<<4-112
*_u8(a,uint32(b+g))=uint8(aD)
q=p
goto d
R:aE=h<<4-112
*_u8(a,uint32(b+g))=uint8(aE)
q=p
goto d
S:W= *_i32(a,uint32(l1)+4)
if W!=0{goto Z
}
X=8707918
aa:Y=X
goto T
Z:X=W
goto aa
U:aa=b+g
aI=int32(*_u8(a,uint32(aa)))
aJ=aI|Z
*_u8(a,uint32(aa))=uint8(aJ)
goto e
V:ab=b+g
aK=int32(*_u8(a,uint32(ab)))
aL=aK|(i-87)
*_u8(a,uint32(ab))=uint8(aL)
goto e
W:ac=b+g
aM=int32(*_u8(a,uint32(ac)))
aN=aM|(i-55)
*_u8(a,uint32(ac))=uint8(aN)
goto e
X:ad= *_i32(a,uint32(l1)+4)
if ad!=0{goto ab
}
ae=8707918
ac:af=ae
goto Y
ab:ae=ad
goto ac
}
func Fn9366(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,b6,d,b7,av,b8,r,b9,ca,aw,ax,cb,ay,az,aA,aB int32
var cc,b,q,cd,s,aC,ce,cf,c,aD,aE,aF,o,aG,aH,aI int32
var t,u,aJ,cg,aK,ch,aL,v,aM,w,ci,cj,e,x,aN,ck int32
var aO,aP,aQ,y,z,aR,cl,aS,cm,aT,A,aU,B,cn,co,f int32
var C,aV,cp,aW,aX,aY,D,E,aZ,cq,a0,cr,a1,F,a2,G int32
var cs,ct,g,H,a3,cu,a4,a5,a6,I,J,a7,cv,a8,cw,a9 int32
var K,ba,L,cx,cy,h,N,bb,cz,bc,bd,be,O,P,bf,cA int32
var bg,cB,bh,Q,bi,R,cC,cD,i,S,bj,cE,bk,bl,bm,T int32
var U,bn,cF,bo,cG,bp,V,bq,W,cH,cI,j,X,br,cJ,bs int32
var bt,bu,Y,Z,bv,cK,bw,cL,bx,aa,by,ab,cM,cN,k,ac int32
var bz,cO,bA,bB,bC,ad,ae,bD,cP,bE,cQ,bF,af,bG,ag,cR int32
var cS,l,ah,bH,cT,bI,bJ,bK,ai,aj,bL,cU,bM,cV,bN,ak int32
var bO,al,cW,cX,n,bP,bQ,cY,bR,bS,bT,am,an,bU,cZ,bV int32
var c0,bW,ao,bX,ap,c1,c2,c3,c4,c5,bY,p,c6,bZ,b0,b1 int32
var aq,ar,b2,c7,b3,c8,b4,as,b5,at,c9,da,db,dc,dd,de int32
var df,dg,dh int32
au=0
b6=m.G0
d=b6-16
m.G0=d
b7= *_i32(a,uint32(l0)+28)
if b7!=2{goto H
}
r=l0- -64
b9=int32(*_u8(a,uint32(l0)+72))
if b9==6{goto I
}
aw=2
ax=Fn11520(m,r,aw)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ax!=0{b=ax
goto d
}
ay=r
az=9
aA=aw
aB=4
J:Fn11503(m,az,aA,0,aB,ay)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
c:m.G0=d+16
return
d:q= *_i32(a,uint32(l0)+48)
cd= *_i32(a,uint32(q)+24)
if cd==0{goto K
}
s= *_i32(a,uint32(q)+8)
aC= *_i32(a,uint32(q)+16)
*_i32(a,uint32(d)+8)=aC
ce= *_i32(a,uint32(q)+12)
*_i32(a,uint32(d)+4)=ce
*_i32(a,uint32(d))=s
if aC&65280==0{c=d
goto e
}
cf= *_i32(a,uint32(s))
*_i32(a,uint32(s))=cf+1
c=d
e:aD= *_i32(a,uint32(b)+16)
aE= *(*int32)(unsafe.Add(a,_consts[58]))
aF= *_i32(a,uint32(aE)+176)
o= *_i32(a,uint32(aF)+16)
if aD==o{goto L
}
e=aD
x=aE
M:aN= *_i32(a,uint32(x)+216)
ck= *_i32(a,uint32(aN)+16)
if ck==e{goto N
}
f=e
C=x
O:aV= *_i32(a,uint32(C)+220)
cp= *_i32(a,uint32(aV)+16)
if cp==f{goto P
}
g=f
H=C
Q:a3= *_i32(a,uint32(H)+180)
cu= *_i32(a,uint32(a3)+16)
if cu==g{goto R
}
h=g
N=H
S:bb= *_i32(a,uint32(N)+120)
cz= *_i32(a,uint32(bb)+16)
if cz==h{goto T
}
i=h
S=N
U:bj= *_i32(a,uint32(S)+184)
cE= *_i32(a,uint32(bj)+16)
if cE==i{goto V
}
j=i
X=S
W:br= *_i32(a,uint32(X)+16)
cJ= *_i32(a,uint32(br)+16)
if cJ==j{goto X
}
k=j
ac=X
Y:bz= *_i32(a,uint32(ac)+212)
cO= *_i32(a,uint32(bz)+16)
if cO==k{goto Z
}
l=k
ah=ac
aa:bH= *_i32(a,uint32(ah)+172)
cT= *_i32(a,uint32(bH)+16)
if cT==l{goto ab
}
n=l
bP=ah
ac:bQ= *_i32(a,uint32(bP)+248)
cY= *_i32(a,uint32(bQ)+16)
if n!=cY{goto f
}
bR=20
bS=b+bR
bT=bQ+bR
if bS==bT{goto ad
}
if n==0{goto g
}
am=bS
an=bT
bU=n
ae:cZ=int32(*_u8(a,uint32(am)))
bV=int32(*_u8(a,uint32(cZ)+uint32(_consts[59])))
c0=int32(*_u8(a,uint32(an)))
bW=int32(*_u8(a,uint32(c0)+uint32(_consts[59])))
if bV==bW{goto af
}
ap=bV-bW
h:if ap!=0{goto f
}
Fn13643(m,c)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
b:if c==d{goto ag
}
i: *_i32(a,uint32(l1)+8)=3
goto c
H:av=2
Fn11502(m,av,av)
a=m.M
b8=m.ExcPending
if b8==0{ay=au
az=1
aA=au
aB=0
goto J
}
a:return
I:ca= *_i32(a,uint32(r))
b=ca
goto d
K:c=q+8
goto e
j:Fn13645(m,c)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto b
ah:Fn13651(m,c)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto b
ai:Fn13650(m,c)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto b
k:Fn13642(m,c)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto b
l:Fn13640(m,c)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto b
L:aG=20
aH=b+aG
aI=aF+aG
if aH==aI{goto aj
}
if o==0{goto m
}
t=aH
u=aI
aJ=o
ak:cg=int32(*_u8(a,uint32(t)))
aK=int32(*_u8(a,uint32(cg)+uint32(_consts[59])))
ch=int32(*_u8(a,uint32(u)))
aL=int32(*_u8(a,uint32(ch)+uint32(_consts[59])))
if aK==aL{goto al
}
w=aK-aL
n:if w==0{goto l
}
ci= *(*int32)(unsafe.Add(a,_consts[58]))
cj= *_i32(a,uint32(b)+16)
e=cj
x=ci
goto M
aj:w=0
goto n
m:w=base.B2i32(uint32(o)<uint32(o))-base.B2i32(uint32(o)<uint32(o))
goto n
al:v=1
aM=aJ-v
if aM!=0{t=t+v
u=u+v
aJ=aM
goto ak
}
goto m
N:aO=20
aP=b+aO
aQ=aN+aO
if aP==aQ{goto am
}
if e==0{goto o
}
y=aP
z=aQ
aR=e
an:cl=int32(*_u8(a,uint32(y)))
aS=int32(*_u8(a,uint32(cl)+uint32(_consts[59])))
cm=int32(*_u8(a,uint32(z)))
aT=int32(*_u8(a,uint32(cm)+uint32(_consts[59])))
if aS==aT{goto ao
}
B=aS-aT
p:if B==0{goto l
}
cn= *(*int32)(unsafe.Add(a,_consts[58]))
co= *_i32(a,uint32(b)+16)
f=co
C=cn
goto O
am:B=0
goto p
o:B=base.B2i32(uint32(e)<uint32(e))-base.B2i32(uint32(e)<uint32(e))
goto p
ao:A=1
aU=aR-A
if aU!=0{y=y+A
z=z+A
aR=aU
goto an
}
goto o
P:aW=20
aX=b+aW
aY=aV+aW
if aX==aY{goto ap
}
if f==0{goto q
}
D=aX
E=aY
aZ=f
aq:cq=int32(*_u8(a,uint32(D)))
a0=int32(*_u8(a,uint32(cq)+uint32(_consts[59])))
cr=int32(*_u8(a,uint32(E)))
a1=int32(*_u8(a,uint32(cr)+uint32(_consts[59])))
if a0==a1{goto ar
}
G=a0-a1
r:if G==0{goto k
}
cs= *(*int32)(unsafe.Add(a,_consts[58]))
ct= *_i32(a,uint32(b)+16)
g=ct
H=cs
goto Q
ap:G=0
goto r
q:G=base.B2i32(uint32(f)<uint32(f))-base.B2i32(uint32(f)<uint32(f))
goto r
ar:F=1
a2=aZ-F
if a2!=0{D=D+F
E=E+F
aZ=a2
goto aq
}
goto q
R:a4=20
a5=b+a4
a6=a3+a4
if a5==a6{goto as
}
if g==0{goto s
}
I=a5
J=a6
a7=g
at:cv=int32(*_u8(a,uint32(I)))
a8=int32(*_u8(a,uint32(cv)+uint32(_consts[59])))
cw=int32(*_u8(a,uint32(J)))
a9=int32(*_u8(a,uint32(cw)+uint32(_consts[59])))
if a8==a9{goto au
}
L=a8-a9
t:if L==0{goto k
}
cx= *(*int32)(unsafe.Add(a,_consts[58]))
cy= *_i32(a,uint32(b)+16)
h=cy
N=cx
goto S
as:L=0
goto t
s:L=base.B2i32(uint32(g)<uint32(g))-base.B2i32(uint32(g)<uint32(g))
goto t
au:K=1
ba=a7-K
if ba!=0{I=I+K
J=J+K
a7=ba
goto at
}
goto s
f:if c==d{goto av
}
aw:c5= *(*int32)(unsafe.Add(a,_consts[58]))
bY= *_i32(a,uint32(c5)+188)
p= *_i32(a,uint32(bY)+16)
c6= *_i32(a,uint32(b)+16)
if p!=c6{goto u
}
bZ=20
b0=b+bZ
b1=bY+bZ
if b0==b1{goto ax
}
if p==0{goto v
}
aq=b0
ar=b1
b2=p
ay:c7=int32(*_u8(a,uint32(aq)))
b3=int32(*_u8(a,uint32(c7)+uint32(_consts[59])))
c8=int32(*_u8(a,uint32(ar)))
b4=int32(*_u8(a,uint32(c8)+uint32(_consts[59])))
if b3==b4{goto az
}
at=b3-b4
w:if at!=0{goto u
}
Fn13880(m,8922144,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto c
aA:c2=int32(*_u8(a,uint32(c)+8))
if c2==6{goto b
}
Fn13646(m,c)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto b
T:bc=20
bd=b+bc
be=bb+bc
if bd==be{goto aB
}
if h==0{goto x
}
O=bd
P=be
bf=h
aC:cA=int32(*_u8(a,uint32(O)))
bg=int32(*_u8(a,uint32(cA)+uint32(_consts[59])))
cB=int32(*_u8(a,uint32(P)))
bh=int32(*_u8(a,uint32(cB)+uint32(_consts[59])))
if bg==bh{goto aD
}
R=bg-bh
y:if R==0{goto aA
}
cC= *(*int32)(unsafe.Add(a,_consts[58]))
cD= *_i32(a,uint32(b)+16)
i=cD
S=cC
goto U
aB:R=0
goto y
x:R=base.B2i32(uint32(h)<uint32(h))-base.B2i32(uint32(h)<uint32(h))
goto y
aD:Q=1
bi=bf-Q
if bi!=0{O=O+Q
P=P+Q
bf=bi
goto aC
}
goto x
V:bk=20
bl=b+bk
bm=bj+bk
if bl==bm{goto aE
}
if i==0{goto z
}
T=bl
U=bm
bn=i
aF:cF=int32(*_u8(a,uint32(T)))
bo=int32(*_u8(a,uint32(cF)+uint32(_consts[59])))
cG=int32(*_u8(a,uint32(U)))
bp=int32(*_u8(a,uint32(cG)+uint32(_consts[59])))
if bo==bp{goto aG
}
W=bo-bp
A:if W==0{goto ai
}
cH= *(*int32)(unsafe.Add(a,_consts[58]))
cI= *_i32(a,uint32(b)+16)
j=cI
X=cH
goto W
aE:W=0
goto A
z:W=base.B2i32(uint32(i)<uint32(i))-base.B2i32(uint32(i)<uint32(i))
goto A
aG:V=1
bq=bn-V
if bq!=0{T=T+V
U=U+V
bn=bq
goto aF
}
goto z
X:bs=20
bt=b+bs
bu=br+bs
if bt==bu{goto aH
}
if j==0{goto B
}
Y=bt
Z=bu
bv=j
aI:cK=int32(*_u8(a,uint32(Y)))
bw=int32(*_u8(a,uint32(cK)+uint32(_consts[59])))
cL=int32(*_u8(a,uint32(Z)))
bx=int32(*_u8(a,uint32(cL)+uint32(_consts[59])))
if bw==bx{goto aJ
}
ab=bw-bx
C:if ab==0{goto ah
}
cM= *(*int32)(unsafe.Add(a,_consts[58]))
cN= *_i32(a,uint32(b)+16)
k=cN
ac=cM
goto Y
aH:ab=0
goto C
B:ab=base.B2i32(uint32(j)<uint32(j))-base.B2i32(uint32(j)<uint32(j))
goto C
aJ:aa=1
by=bv-aa
if by!=0{Y=Y+aa
Z=Z+aa
bv=by
goto aI
}
goto B
Z:bA=20
bB=b+bA
bC=bz+bA
if bB==bC{goto aK
}
if k==0{goto D
}
ad=bB
ae=bC
bD=k
aL:cP=int32(*_u8(a,uint32(ad)))
bE=int32(*_u8(a,uint32(cP)+uint32(_consts[59])))
cQ=int32(*_u8(a,uint32(ae)))
bF=int32(*_u8(a,uint32(cQ)+uint32(_consts[59])))
if bE==bF{goto aM
}
ag=bE-bF
E:if ag==0{goto j
}
cR= *(*int32)(unsafe.Add(a,_consts[58]))
cS= *_i32(a,uint32(b)+16)
l=cS
ah=cR
goto aa
aK:ag=0
goto E
D:ag=base.B2i32(uint32(k)<uint32(k))-base.B2i32(uint32(k)<uint32(k))
goto E
aM:af=1
bG=bD-af
if bG!=0{ad=ad+af
ae=ae+af
bD=bG
goto aL
}
goto D
ab:bI=20
bJ=b+bI
bK=bH+bI
if bJ==bK{goto aN
}
if l==0{goto F
}
ai=bJ
aj=bK
bL=l
aO:cU=int32(*_u8(a,uint32(ai)))
bM=int32(*_u8(a,uint32(cU)+uint32(_consts[59])))
cV=int32(*_u8(a,uint32(aj)))
bN=int32(*_u8(a,uint32(cV)+uint32(_consts[59])))
if bM==bN{goto aP
}
al=bM-bN
G:if al==0{goto j
}
cW= *(*int32)(unsafe.Add(a,_consts[58]))
cX= *_i32(a,uint32(b)+16)
n=cX
bP=cW
goto ac
aN:al=0
goto G
F:al=base.B2i32(uint32(l)<uint32(l))-base.B2i32(uint32(l)<uint32(l))
goto G
aP:ak=1
bO=bL-ak
if bO!=0{ai=ai+ak
aj=aj+ak
bL=bO
goto aO
}
goto F
ad:ap=0
goto h
g:ap=base.B2i32(uint32(n)<uint32(n))-base.B2i32(uint32(n)<uint32(n))
goto h
af:ao=1
bX=bU-ao
if bX!=0{am=am+ao
an=an+ao
bU=bX
goto ae
}
goto g
av:Fn13803(m,d)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto aw
u:Fn11511(m,2,8922394,0)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto c
ax:at=0
goto w
v:at=base.B2i32(uint32(p)<uint32(p))-base.B2i32(uint32(p)<uint32(p))
goto w
az:as=1
b5=b2-as
if b5!=0{aq=aq+as
ar=ar+as
b2=b5
goto ay
}
goto v
ag:dg= *_i32(a,uint32(l0)+48)
Fn11613(m,dg,d)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto i
goto i
}
func Fn9791(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,K,L,N,k,O,P,Q,R,S,g,x,T,U,V,n int32
var W,X,Y,Z,aa,ab,y,ac,ad,ae,o,z,p,af,ag,ah int32
var ai,aj,ak,c,al,am,A,an,ao,ap,aq,ar,as,B,at,au int32
var av,q,C,aw,ax,ay,az,e,aA,D,r,aB,aC,aD,aE,E int32
var aF,aG,aH,aI,h,aJ,aK,s,t,F,l,u,aL,aM,f,aN int32
var G,H,v,aO,aP,d,aQ,aR,aS,w,aT,aU,aV,aW,aX,aY int32
var i,aZ,a0,I,a1,b,a2,j,a3 int32
var a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int64
_=N
J=m.G0
K=m.G4
if J-K<65536{goto o
}
L=m.G0
m.G0=L-32
N=23633176
k=0
O= *(*int32)(unsafe.Add(a,_consts[60]))
if O==0{g=k
goto d
}
P= *(*int32)(unsafe.Add(a,_consts[61]))
if P==0{g=k
goto d
}
Q= *(*int32)(unsafe.Add(a,_consts[62]))
if Q==0{g=k
goto d
}
R= *(*int32)(unsafe.Add(a,_consts[63]))
if R==0{g=k
goto d
}
S= *(*int32)(unsafe.Add(a,_consts[64]))
g=base.B2i32(S!=0)
d:if g!=1{goto p
}
if l0==0{goto q
}
if l0!=0{goto r
}
s:x=2
if l1==0{b=x
goto b
}
if l2==0{b=x
goto b
}
T= *_i32(a,uint32(l2))
if T==0{goto t
}
V= *_i32(a,uint32(l1))
if V!=0{goto u
}
if l1==0{goto v
}
y=1
ac= *_i32(a,uint32(l1)+16)
if ac!=0{o=y
goto g
}
ad= *_i32(a,uint32(l1)+24)
if ad!=0{o=y
goto g
}
ae= *_i32(a,uint32(l1)+28)
o=base.B2i32(ae!=0)
g:z=o
w:if z!=0{goto x
}
c=3
al=Fn9748(m,l0,l2,23633176)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{b=c
goto b
}
A= *_i32(a,uint32(l1)+72)
an= *_i32(a,uint32(l1)+48)
if an==0{goto y
}
if A==0{goto z
}
A:ar=Fn9747(m,l0,l1,23633176)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{b=c
goto b
}
if l0==0{goto B
}
B=1
at= *_i32(a,uint32(l0)+16)
if at!=0{q=B
goto h
}
au= *_i32(a,uint32(l0)+24)
if au!=0{q=B
goto h
}
av= *_i32(a,uint32(l0)+28)
q=base.B2i32(av!=0)
h:C=q
C:if C==0{goto i
}
aw= *_i32(a,uint32(l0)+72)
if aw==0{goto i
}
ax= *_i32(a,uint32(l0)+48)
if ax==0{goto D
}
E: *_i32(a,uint32(l0)+72)=0
i:r=0
F:if r!=0{b=r
goto b
}
aB=Fn9744(m,l0,23633176)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto j
}
b=3
b:Fn9780(m,l0,23633176)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
j=b
e:a3=m.G0
m.G0=a3+32
return j
o:base.Wasm_trap_unreachable()
for{}
p:j=10
goto e
q:j=2
goto e
r:base.MemoryFill(m,l0,int32(0),int32(84))
goto s
t:Fn9780(m,l0,23633176)
a=m.M
U=m.ExcPending
if U==0{j=5
goto e
}
a:return 0
k:bd= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(l0)+64)=bd
j=0
goto e
u:a4= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=a4
n=3
W=Fn9748(m,l0,l1,23633176)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{b=n
goto b
}
Y=Fn9747(m,l0,l1,23633176)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{b=n
goto b
}
aa=Fn9744(m,l0,23633176)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{b=n
goto b
}
a5= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(l0)+56)=a5
goto k
l:bc= *_i64(a,uint32(l2))
*_i64(a,uint32(l0))=bc
goto k
v:z=0
goto w
x:p=3
af=Fn9748(m,l0,l1,23633176)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{b=p
goto b
}
ah=Fn9747(m,l0,l1,23633176)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{b=p
goto b
}
aj=Fn9744(m,l0,23633176)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{b=p
goto b
}
a6= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(l0)+56)=a6
goto l
f:Fn9751(m,l0,23633176)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto l
j:bb= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(l0)+56)=bb
goto f
z:aD=Fn9747(m,l0,l2,23633176)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{b=c
goto b
}
E= *_i32(a,uint32(l1)+48)
if E==0{goto m
}
aF= *_i32(a,uint32(l0)+48)
if aF!=0{goto G
}
aH=23633176
aI= *(*int32)(unsafe.Add(a,_consts[60]))
h=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,aH,16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if h==0{v=0
goto n
}
*_i32(a,uint32(l0)+48)=h
*_i32(a,uint32(h)+8)=0
*_i32(a,uint32(l0)+52)=h
aK= *_i32(a,uint32(l1)+48)
s=h
t=aK
H:a9= *_i64(a,uint32(t))
*_i64(a,uint32(s))=a9
F= *_i32(a,uint32(t)+8)
if F==0{goto m
}
l=s
u=F
I:aL=23633176
aM= *(*int32)(unsafe.Add(a,_consts[60]))
f=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,aL,16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if f==0{goto J
}
ba= *_i64(a,uint32(u))
*_i64(a,uint32(f))=ba
*_i32(a,uint32(l)+8)=f
H= *_i32(a,uint32(u)+8)
if H!=0{l=f
u=H
goto I
}
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(l0)+52)=f
m:v=1
n:if v==0{b=c
goto b
}
aO=Fn9744(m,l0,23633176)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{b=c
goto b
}
d= *_i32(a,uint32(l0)+48)
aQ= *_i32(a,uint32(l0)+72)
if aQ!=0{goto K
}
if d==0{goto c
}
w= *_i32(a,uint32(d)+8)
if w==0{goto c
}
aT= *_i32(a,uint32(d)+4)
aU= *_i32(a,uint32(d))
if aT!=aU{goto c
}
aV= *_i32(a,uint32(w)+4)
aW= *_i32(a,uint32(w))
if aV!=aW{goto c
}
L:aX=23633176
aY= *(*int32)(unsafe.Add(a,_consts[60]))
i=m.T0[aY].(func(*base.Module,int32,int32)int32)(m,aX,16)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if i==0{I=0
goto M
}
*_i32(a,uint32(i)+4)=9510093
*_i32(a,uint32(i))=9510092
a0= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(i)+8)=a0
*_i32(a,uint32(l0)+48)=i
c:I=1
M:if I==0{b=c
goto b
}
goto j
y:if A!=0{goto A
}
ao=Fn9747(m,l0,l2,23633176)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{b=c
goto b
}
aq= *_i32(a,uint32(l1)+56)
if aq==0{a8= *_i64(a,uint32(l2)+56)
*_i64(a,uint32(l0)+56)=a8
goto f
}
a7= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(l0)+56)=a7
goto f
B:C=0
goto C
D:ay=23633176
az= *(*int32)(unsafe.Add(a,_consts[60]))
e=m.T0[az].(func(*base.Module,int32,int32)int32)(m,ay,16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if e==0{r=3
goto F
}
*_i32(a,uint32(e)+8)=0
*_i32(a,uint32(l0)+52)=e
*_i32(a,uint32(l0)+48)=e
D= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(e)+4)=D
*_i32(a,uint32(e))=D
goto E
G:aG= *_i32(a,uint32(l0)+52)
s=aG
t=E
goto H
J: *_i32(a,uint32(l0)+52)=l
G=0
*_i32(a,uint32(l)+8)=G
v=G
goto n
K:if d==0{goto c
}
aR= *_i32(a,uint32(d)+4)
aS= *_i32(a,uint32(d))
if aR==aS{goto L
}
goto c
goto c
}
func Fn10316(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,c,J,K,L,N,O,P,Q,p,R,S,T,l,U,V int32
var W,X,Y,Z,aa,q,j,b,ab,ac,r,ad,s,ae,af,t int32
var ag,e,ah,ai,aj,f,g,u,v,ak,al,am,an,w,n,ao int32
var ap,aq,x,y,ar,as,at,au,av,z,A,B,aw,o,ax,ay int32
var h,C,k,i,D,E,F,d,G,az,H,aA int32
_,_,_,_,_=S,U,W,Y,aa
I=m.G0
c=I-16
m.G0=c
*_i32(a,uint32(c)+12)=0
J= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+12
*_i32(a,uint32(c))=c+8
K=Fn11538(m,J,9600560,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{goto c
}
N= *_i32(a,uint32(c)+8)
if N==0{goto f
}
O= *_i32(a,uint32(c)+12)
if O!=0{goto f
}
Fn11516(m,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:m.G0=c+16
return
a:return
f:Q= *_i32(a,uint32(l0)+16)
p=Q-16
R= *_i32(a,uint32(p))
if R!=0{goto h
}
H=0
Fn13876(m,H,8859413,H)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
h:S=28160004
T= *(*int32)(unsafe.Add(a,_consts[66]))
l=0
*(*int32)(unsafe.Add(a,_consts[66]))=l
U=28159992
V= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=l
W=28160008
X= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=l
Y=28160012
Z= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=0
aa=28160000
q= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=1
j= *_i32(a,uint32(c)+8)
b= *_i32(a,uint32(p))
if b==0{d= -1
goto b
}
if j==0{goto g
}
ab= *_i32(a,uint32(b))
if ab!=0{d= -1
goto b
}
ac= *_i32(a,uint32(b)+20)
if ac!=0{goto g
}
d= -1
b: *(*int32)(unsafe.Add(a,_consts[66]))=T
*(*int32)(unsafe.Add(a,_consts[67]))=V
*(*int32)(unsafe.Add(a,_consts[68]))=X
*(*int32)(unsafe.Add(a,_consts[69]))=Z
*(*int32)(unsafe.Add(a,_consts[70]))=q
if q==0{goto i
}
j:if d==0{goto k
}
G=0
Fn10898(m,G,2,8550737,G)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
g:r= *_i32(a,uint32(b)+152)
if r!=0{goto l
}
m:s= *_i32(a,uint32(b)+140)
if s!=0{goto n
}
o: *_i32(a,uint32(b)+144)=0
t= *_i32(a,uint32(b)+136)
if t!=0{goto p
}
q:if j!=0{goto r
}
F=0
s:d=F
goto b
l:Fn15992(m,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+152)=0
goto m
n:ae= *_i32(a,uint32(b)+144)
if ae==0{goto t
}
u: *_i32(a,uint32(b)+140)=0
goto o
t:Fn15886(m,s)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto u
p:Fn15880(m,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+136)=0
goto q
r:if j!=0{goto v
}
*_i32(a,uint32(b)+144)=1
z=0
*_i32(a,uint32(b)+140)=z
A= *_i32(a,uint32(b)+20)
B=Fn15962(m,z,A,A+4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+152)=B
if B==0{*_i64(a,uint32(b)+140)=0
d= -1
goto b
}
w:o= *_i32(a,uint32(b)+140)
if o!=0{goto x
}
y:ax= *_i32(a,uint32(b)+108)
if ax==0{goto z
}
A:h= *_i32(a,uint32(b)+140)
if h==0{goto d
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=10396
*_i32(a,uint32(h)+4)=b
C= *_i32(a,uint32(h)+88)
if C==0{goto d
}
k=C
B: *_i32(a,uint32(k)+4)=b
*_i32(a,uint32(k)+24)=10396
i= *_i32(a,uint32(k)+92)
if i==0{goto d
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=10396
*_i32(a,uint32(i)+4)=b
D= *_i32(a,uint32(i)+88)
if D!=0{k=D
goto B
}
d: *_i32(a,uint32(b)+8)=4
E=0
*_i32(a,uint32(b)+148)=E
F=E
goto s
v:e=Fn15884(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+108)
if ai==0{goto C
}
D:f=e
E:if f==0{goto e
}
*_i32(a,uint32(f)+4)=b
*_i32(a,uint32(f)+24)=10396
g= *_i32(a,uint32(f)+92)
if g==0{goto e
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=10396
*_i32(a,uint32(g)+4)=b
u= *_i32(a,uint32(g)+88)
if u!=0{f=u
goto E
}
e:v= *_i32(a,uint32(b)+192)
if v!=0{goto F
}
G:al=Fn15904(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+136)=al
Fn15885(m,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
w= *_i32(a,uint32(b)+136)
if w==0{d= -1
goto b
}
n=Fn15952(m,w)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+140)=n
if n==0{goto H
}
x= *_i32(a,uint32(b)+20)
y=Fn15962(m,n,x,x+4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+152)=y
if y!=0{goto w
}
as= *_i32(a,uint32(b)+136)
Fn15880(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+136)=0
au= *_i32(a,uint32(b)+140)
Fn15886(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+140)=0
d= -1
goto b
C:aj= *_i32(a,uint32(b)+188)
if aj==0{goto e
}
goto D
F:ak= *_i32(a,uint32(b)+196)
if e!=0{goto I
}
J:goto G
I: *_i32(a,uint32(e)+136)=ak
*_i32(a,uint32(e)+132)=v
goto J
H:ap= *_i32(a,uint32(b)+136)
Fn15880(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+136)=0
d= -1
goto b
x: *_i32(a,uint32(o)+200)=b
*_i32(a,uint32(o)+196)=10403
goto y
z:ay= *_i32(a,uint32(b)+188)
if ay==0{goto d
}
goto A
i: *(*int32)(unsafe.Add(a,_consts[71]))=1
goto j
k: *_i32(a,uint32(l1)+8)=3
goto c
}
func Fn10585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var s,a3,a4,g,n,b,F,a5,a6,v,G,a7,ab,ac,ad,w int32
var a8,a9,ba,bb,ae,af,H,ag,ah,bc,bd,ai,I,be,aj,ak int32
var J,bf,K,al,x,bg,am,bh,an,y,z,bi,bj,bk,bl,bm int32
var o,bn,ao,bo,ap,L,bp,bq,aq,N,ar,br,bs,as,at,au int32
var O,av,aw,ax,bt,ay,P,bu,bv,d,j,bw,bx,by,bz,bA int32
var t,q,az,Q,bB,h,c,l,e,bC,bD,A,R,bE,aA,aB int32
var aC,B,bF,bG,bH,bI,aD,aE,S,aF,aG,bJ,bK,aH,T,bL int32
var aI,aJ,U,bM,V,aK,C,bN,aL,bO,aM,D,E,bP,bQ,bR int32
var bS,bT,p,bU,aN,bV,aO,W,bW,bX,aP,X,aQ,bY,bZ,aR int32
var aS,aT,Y,aU,aV,aW,b0,aX,Z,b1,b2,f,k,b3,b4,b5 int32
var b6,b7,aY,aZ,a0,a1,i,b8,u,r,a2,aa,b9 int32
_,_=bi,bP
s= *_i32(a,uint32(l0)+48)
a3= *_i32(a,uint32(l0)+88)
a4=int32(*_u8(a,uint32(a3)+5))
if a4&2!=0{goto v
}
if l3!=0{goto w
}
aa=l1
x:b9=0
*_u8(a,uint32(aa))=uint8(b9)
return base.I64_extend_i32_s(aa-l1)
v:if l3!=0{goto y
}
Q=l1
z:bB=0
*_u8(a,uint32(Q))=uint8(bB)
return base.I64_extend_i32_s(Q-l1)
y:g=l2+l3
n=l1
b=l2
A:F=int32(*_u8(a,uint32(b)))
a5= *_i32(a,uint32(s)+24)
if uint32(F)<uint32(a5){goto k
}
a6=int32(*_i16(a,uint32(s)+22))
v=2
switch a6-v{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:d=v
goto c
case 7:goto H
case 8:goto I
case 9:goto J
case 10:goto l
case 11:goto K
case 12:goto L
default:}
G=0
if g-b<2{d=G
goto c
}
a7=int32(*_u8(a,uint32(b)))
if 88<uint32((a7+95)&255){d=G
goto c
}
ab=int32(*_u8(a,uint32(b)+1))
if uint32((ab+-64)&255)<63{goto M
}
ac=ab&255
if uint32(ac)<161{d=G
goto c
}
if ac!=255{goto N
}
ad=0
O:j=ad
f:if j==0{goto k
}
bw=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(n))=uint8(bw)
if j==1{goto m
}
bx=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(n)+1)=uint8(bx)
if j==2{goto P
}
by=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(n)+2)=uint8(by)
if j==3{goto Q
}
bz=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(n)+3)=uint8(bz)
t=b+3
q=n+4
i:az=t+1
if uint32(az)<uint32(g){n=q
b=az
goto A
}
Q=q
goto z
m:t=b
q=n+1
goto i
k:if F==39{goto R
}
*_u8(a,uint32(n))=uint8(F)
goto m
a:j=0
goto f
c:j=d
goto f
l:d=4
goto c
L:aw=0
ax=g-b
if ax<2{d=aw
goto c
}
bt=int32(*_u8(a,uint32(b)))
if uint32((bt+1)&255)<130{d=aw
goto c
}
ay=2
P=int32(*_i8(a,uint32(b)+1))
if P< -1{d=ay
goto c
}
if 192<uint32((P-127)&255){d=ay
goto c
}
if uint32(ax)<4{goto a
}
if 9<uint32((P-48)&255){goto a
}
bu=int32(*_u8(a,uint32(b)+2))
if uint32((bu+1)&255)<130{goto a
}
bv=int32(*_u8(a,uint32(b)+3))
if 10<=uint32((bv-48)&255){goto a
}
goto l
K:at=int32(*_u8(a,uint32(b)))
if 31<=uint32((at+127)&255){goto S
}
if g-b<2{goto a
}
T:O=int32(*_u8(a,uint32(b)+1))
if uint32((O+-64)&255)<63{d=2
goto c
}
if 0<=base.I32_extend8_s(O){goto a
}
if uint32(O&255)<253{goto U
}
av=0
V:j=av
goto f
J:N=0
ar=b+2
if uint32(g)<uint32(ar){d=N
goto c
}
br=int32(*_u8(a,uint32(b)))
switch br&252-216{case 0:goto W
default:case 4:d=N
goto c
}
j=2
goto f
I:if uint32(g)<=uint32(b){goto a
}
o=int32(*_u8(a,uint32(b)))
if uint32(o)<194{goto a
}
if uint32(o)<=223{goto X
}
if uint32(o)<=239{goto Y
}
if 244<uint32(o){goto a
}
if uint32(g)<uint32(b+4){goto a
}
L=int32(*_i8(a,uint32(b)+1))
if-65<L{goto a
}
bp=int32(*_i8(a,uint32(b)+2))
if-65<bp{goto a
}
bq=int32(*_i8(a,uint32(b)+3))
if-65<bq{goto a
}
if base.B2i32(o==240)&base.B2i32(uint32(L)<4294967184)!=0{goto a
}
aq=4
if o!=244{d=aq
goto c
}
if uint32(L)<4294967184{d=aq
goto c
}
goto a
H:y=int32(*_i8(a,uint32(b)))
if 0<=y{goto a
}
z=g-b
bi=base.B2i32(z<2)
if z<2{goto n
}
if 93<uint32((y+95)&255){goto n
}
bj=int32(*_u8(a,uint32(b)+1))
if uint32((bj+1)&255)<162{goto a
}
j=2
goto f
G:if uint32(g)<=uint32(b){goto a
}
x=int32(*_u8(a,uint32(b)))
if uint32(x)<194{goto a
}
if uint32(x)<=223{goto Z
}
if 239<uint32(x){goto a
}
if uint32(g)<uint32(b+3){goto a
}
am=int32(*_i8(a,uint32(b)+1))
if-65<am{goto a
}
bh=int32(*_i8(a,uint32(b)+2))
if-65<bh{goto a
}
an=3
if x!=224{d=an
goto c
}
if uint32(am)<=4294967199{goto a
}
d=an
goto c
F:J=0
if g-b<2{d=J
goto c
}
bf=int32(*_u8(a,uint32(b)))
if 125<uint32((bf+127)&255){d=J
goto c
}
K=int32(*_i8(a,uint32(b)+1))
if uint32((K+-64)&255)<63{goto aa
}
if 0<=K{d=J
goto c
}
if K!= -1{goto ab
}
al=0
ac:j=al
goto f
E:I=0
if g-b<2{d=I
goto c
}
be=int32(*_u8(a,uint32(b)))
if 86<uint32((be+95)&255){d=I
goto c
}
aj=int32(*_u8(a,uint32(b)+1))
if uint32(aj)<161{d=I
goto c
}
if aj!=255{goto ad
}
ak=0
ae:j=ak
goto f
D:ah=0
if g-b<2{d=ah
goto c
}
bc=int32(*_i8(a,uint32(b)))
if 0<=bc{d=ah
goto c
}
bd=int32(*_u8(a,uint32(b)+1))
if 162<=uint32((bd+1)&255){goto af
}
ai=0
ag:j=ai
goto f
C:ae=int32(*_u8(a,uint32(b)))
if 31<=uint32((ae+127)&255){goto ah
}
if g-b<2{goto a
}
ai:H=int32(*_u8(a,uint32(b)+1))
if uint32((H+-64)&255)<63{d=2
goto c
}
if 0<=base.I32_extend8_s(H){goto a
}
if uint32(H&255)<253{goto aj
}
ag=0
ak:j=ag
goto f
B:w=int32(*_i8(a,uint32(b)))
if 0<=w{goto a
}
if 162<=uint32((w+1)&255){goto al
}
if w== -114{goto am
}
if g-b<3{goto a
}
if w!= -113{goto a
}
ba=int32(*_u8(a,uint32(b)+1))
if uint32((ba+1)&255)<162{goto a
}
bb=int32(*_u8(a,uint32(b)+2))
if uint32((bb+1)&255)<162{goto a
}
j=3
goto f
M:j=2
goto f
N:ad=2
goto O
al:a8=int32(*_u8(a,uint32(b)+1))
if uint32((a8+1)&255)<162{goto a
}
d=2
goto c
am:a9=int32(*_u8(a,uint32(b)+1))
if 63<=uint32((a9+95)&255){goto a
}
d=2
goto c
ah:af=0
if g-b<2{d=af
goto c
}
if uint32((ae+32)&255)<29{goto ai
}
d=af
goto c
aj:ag=2
goto ak
af:ai=2
goto ag
ad:ak=2
goto ae
aa:j=2
goto f
ab:al=2
goto ac
Z:if uint32(g)<uint32(b+2){goto a
}
bg=int32(*_i8(a,uint32(b)+1))
if-64<=bg{goto a
}
d=v
goto c
n:if z<2{goto o
}
if y!= -114{goto o
}
bk=int32(*_u8(a,uint32(b)+1))
if 63<=uint32((bk+95)&255){goto a
}
j=2
goto f
o:if z<3{goto a
}
if y!= -113{goto a
}
bl=int32(*_u8(a,uint32(b)+1))
if uint32((bl+1)&255)<162{goto a
}
bm=int32(*_u8(a,uint32(b)+2))
if uint32((bm+1)&255)<162{goto a
}
j=3
goto f
X:if uint32(g)<uint32(b+2){goto a
}
bn=int32(*_i8(a,uint32(b)+1))
if-64<=bn{goto a
}
d=v
goto c
Y:if uint32(g)<uint32(b+3){goto a
}
ao=int32(*_i8(a,uint32(b)+1))
if-65<ao{goto a
}
bo=int32(*_i8(a,uint32(b)+2))
if-65<bo{goto a
}
ap=3
if o!=224{d=ap
goto c
}
if uint32(ao)<=4294967199{goto a
}
d=ap
goto c
W:if uint32(g)<uint32(b+4){d=N
goto c
}
bs=int32(*_u8(a,uint32(ar)))
if bs&252==220{goto an
}
as=0
ao:j=as
goto f
an:as=4
goto ao
S:au=0
if g-b<2{d=au
goto c
}
if uint32((at+32)&255)<29{goto T
}
d=au
goto c
U:av=2
goto V
P:t=b+1
q=n+2
goto i
Q:t=b+2
q=n+3
goto i
R:bA=10023
*_u16(a,uint32(n))=uint16(bA)
t=b
q=n+2
goto i
w:h=l2+l3
c=l2
l=l1
ap:e=int32(*_u8(a,uint32(c)))
bC= *_i32(a,uint32(s)+24)
if uint32(e)<uint32(bC){goto h
}
bD=int32(*_i16(a,uint32(s)+22))
A=2
switch bD-A{case 0:goto aq
case 1:goto ar
case 2:goto as
case 3:goto at
case 4:goto au
case 5:goto av
case 6:f=A
goto d
case 7:goto aw
case 8:goto ax
case 9:goto ay
case 10:goto p
case 11:goto az
case 12:goto aA
default:}
R=0
if h-c<2{f=R
goto d
}
bE=int32(*_u8(a,uint32(c)))
if 88<uint32((bE+95)&255){f=R
goto d
}
aA=int32(*_u8(a,uint32(c)+1))
if uint32((aA+-64)&255)<63{goto aB
}
aB=aA&255
if uint32(aB)<161{f=R
goto d
}
if aB!=255{goto aC
}
aC=0
aD:k=aC
g:if k!=0{goto aE
}
b7=int32(*_u16(a,uint32(s)+20))
switch b7-2{case 0:goto aF
case 1:goto aG
case 2:goto aH
case 3:goto aI
case 4:goto aJ
case 5,8,12:goto h
case 6,9,10:goto aK
case 7:goto aL
case 11:goto aM
default:}
if uint32((e+6)&255)<167{goto h
}
i=e
e: *_u8(a,uint32(l)+1)=uint8(i)
b8=92
*_u8(a,uint32(l))=uint8(b8)
u=c
r=l+2
j:a2=u+1
if uint32(a2)<uint32(h){c=a2
l=r
goto ap
}
aa=r
goto x
q:u=c
r=l+1
goto j
r: *_u8(a,uint32(l))=uint8(e)
goto q
h:switch e{case 0:i=48
goto e
case 1,2,3,4,5,6,7,8,9,11,12,14,15,16,17,18,19,20,21,22,23,24,25,27,28,29,30,31,32,33,35,36,37,38:goto r
case 10:goto aN
case 13:goto aO
case 26:goto aP
case 34,39:goto aQ
default:}
if e!=92{goto r
}
i=e
goto e
b:k=0
goto g
d:k=f
goto g
p:f=4
goto d
aA:aV=0
aW=h-c
if aW<2{f=aV
goto d
}
b0=int32(*_u8(a,uint32(c)))
if uint32((b0+1)&255)<130{f=aV
goto d
}
aX=2
Z=int32(*_i8(a,uint32(c)+1))
if Z< -1{f=aX
goto d
}
if 192<uint32((Z-127)&255){f=aX
goto d
}
if uint32(aW)<4{goto b
}
if 9<uint32((Z-48)&255){goto b
}
b1=int32(*_u8(a,uint32(c)+2))
if uint32((b1+1)&255)<130{goto b
}
b2=int32(*_u8(a,uint32(c)+3))
if 10<=uint32((b2-48)&255){goto b
}
goto p
az:aS=int32(*_u8(a,uint32(c)))
if 31<=uint32((aS+127)&255){goto aR
}
if h-c<2{goto b
}
aS:Y=int32(*_u8(a,uint32(c)+1))
if uint32((Y+-64)&255)<63{f=2
goto d
}
if 0<=base.I32_extend8_s(Y){goto b
}
if uint32(Y&255)<253{goto aT
}
aU=0
aU:k=aU
goto g
ay:X=0
aQ=c+2
if uint32(h)<uint32(aQ){f=X
goto d
}
bY=int32(*_u8(a,uint32(c)))
switch bY&252-216{case 0:goto aV
default:case 4:f=X
goto d
}
k=2
goto g
ax:if uint32(h)<=uint32(c){goto b
}
p=int32(*_u8(a,uint32(c)))
if uint32(p)<194{goto b
}
if uint32(p)<=223{goto aW
}
if uint32(p)<=239{goto aX
}
if 244<uint32(p){goto b
}
if uint32(h)<uint32(c+4){goto b
}
W=int32(*_i8(a,uint32(c)+1))
if-65<W{goto b
}
bW=int32(*_i8(a,uint32(c)+2))
if-65<bW{goto b
}
bX=int32(*_i8(a,uint32(c)+3))
if-65<bX{goto b
}
if base.B2i32(p==240)&base.B2i32(uint32(W)<4294967184)!=0{goto b
}
aP=4
if p!=244{f=aP
goto d
}
if uint32(W)<4294967184{f=aP
goto d
}
goto b
aw:D=int32(*_i8(a,uint32(c)))
if 0<=D{goto b
}
E=h-c
bP=base.B2i32(E<2)
if E<2{goto s
}
if 93<uint32((D+95)&255){goto s
}
bQ=int32(*_u8(a,uint32(c)+1))
if uint32((bQ+1)&255)<162{goto b
}
k=2
goto g
av:if uint32(h)<=uint32(c){goto b
}
C=int32(*_u8(a,uint32(c)))
if uint32(C)<194{goto b
}
if uint32(C)<=223{goto aY
}
if 239<uint32(C){goto b
}
if uint32(h)<uint32(c+3){goto b
}
aL=int32(*_i8(a,uint32(c)+1))
if-65<aL{goto b
}
bO=int32(*_i8(a,uint32(c)+2))
if-65<bO{goto b
}
aM=3
if C!=224{f=aM
goto d
}
if uint32(aL)<=4294967199{goto b
}
f=aM
goto d
au:U=0
if h-c<2{f=U
goto d
}
bM=int32(*_u8(a,uint32(c)))
if 125<uint32((bM+127)&255){f=U
goto d
}
V=int32(*_i8(a,uint32(c)+1))
if uint32((V+-64)&255)<63{goto aZ
}
if 0<=V{f=U
goto d
}
if V!= -1{goto a0
}
aK=0
a1:k=aK
goto g
at:T=0
if h-c<2{f=T
goto d
}
bL=int32(*_u8(a,uint32(c)))
if 86<uint32((bL+95)&255){f=T
goto d
}
aI=int32(*_u8(a,uint32(c)+1))
if uint32(aI)<161{f=T
goto d
}
if aI!=255{goto a2
}
aJ=0
a3:k=aJ
goto g
as:aG=0
if h-c<2{f=aG
goto d
}
bJ=int32(*_i8(a,uint32(c)))
if 0<=bJ{f=aG
goto d
}
bK=int32(*_u8(a,uint32(c)+1))
if 162<=uint32((bK+1)&255){goto a4
}
aH=0
a5:k=aH
goto g
ar:aD=int32(*_u8(a,uint32(c)))
if 31<=uint32((aD+127)&255){goto a6
}
if h-c<2{goto b
}
a7:S=int32(*_u8(a,uint32(c)+1))
if uint32((S+-64)&255)<63{f=2
goto d
}
if 0<=base.I32_extend8_s(S){goto b
}
if uint32(S&255)<253{goto a8
}
aF=0
a9:k=aF
goto g
aq:B=int32(*_i8(a,uint32(c)))
if 0<=B{goto b
}
if 162<=uint32((B+1)&255){goto ba
}
if B== -114{goto bb
}
if h-c<3{goto b
}
if B!= -113{goto b
}
bH=int32(*_u8(a,uint32(c)+1))
if uint32((bH+1)&255)<162{goto b
}
bI=int32(*_u8(a,uint32(c)+2))
if uint32((bI+1)&255)<162{goto b
}
k=3
goto g
aB:k=2
goto g
aC:aC=2
goto aD
ba:bF=int32(*_u8(a,uint32(c)+1))
if uint32((bF+1)&255)<162{goto b
}
f=2
goto d
bb:bG=int32(*_u8(a,uint32(c)+1))
if 63<=uint32((bG+95)&255){goto b
}
f=2
goto d
a6:aE=0
if h-c<2{f=aE
goto d
}
if uint32((aD+32)&255)<29{goto a7
}
f=aE
goto d
a8:aF=2
goto a9
a4:aH=2
goto a5
a2:aJ=2
goto a3
aZ:k=2
goto g
a0:aK=2
goto a1
aY:if uint32(h)<uint32(c+2){goto b
}
bN=int32(*_i8(a,uint32(c)+1))
if-64<=bN{goto b
}
f=A
goto d
s:if E<2{goto t
}
if D!= -114{goto t
}
bR=int32(*_u8(a,uint32(c)+1))
if 63<=uint32((bR+95)&255){goto b
}
k=2
goto g
t:if E<3{goto b
}
if D!= -113{goto b
}
bS=int32(*_u8(a,uint32(c)+1))
if uint32((bS+1)&255)<162{goto b
}
bT=int32(*_u8(a,uint32(c)+2))
if uint32((bT+1)&255)<162{goto b
}
k=3
goto g
aW:if uint32(h)<uint32(c+2){goto b
}
bU=int32(*_i8(a,uint32(c)+1))
if-64<=bU{goto b
}
f=A
goto d
aX:if uint32(h)<uint32(c+3){goto b
}
aN=int32(*_i8(a,uint32(c)+1))
if-65<aN{goto b
}
bV=int32(*_i8(a,uint32(c)+2))
if-65<bV{goto b
}
aO=3
if p!=224{f=aO
goto d
}
if uint32(aN)<=4294967199{goto b
}
f=aO
goto d
aV:if uint32(h)<uint32(c+4){f=X
goto d
}
bZ=int32(*_u8(a,uint32(aQ)))
if bZ&252==220{goto bc
}
aR=0
bd:k=aR
goto g
bc:aR=4
goto bd
aR:aT=0
if h-c<2{f=aT
goto d
}
if uint32((aS+32)&255)<29{goto aS
}
f=aT
goto d
aT:aU=2
goto aU
aE:b3=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(l))=uint8(b3)
if k==1{goto q
}
b4=int32(*_u8(a,uint32(c)+1))
*_u8(a,uint32(l)+1)=uint8(b4)
if k==2{goto be
}
b5=int32(*_u8(a,uint32(c)+2))
*_u8(a,uint32(l)+2)=uint8(b5)
if k==3{goto bf
}
b6=int32(*_u8(a,uint32(c)+3))
*_u8(a,uint32(l)+3)=uint8(b6)
u=c+3
r=l+4
goto j
be:u=c+1
r=l+2
goto j
bf:u=c+2
r=l+3
goto j
aK:if e!=0{goto bg
}
a1=48
bh:i=a1
goto e
u:if e==0{goto h
}
if a0==1{goto h
}
i=e
goto e
bi:if e==143{goto bj
}
aZ=1
bk:a0=aZ
goto u
aM:if 224<uint32((e+96)&255){goto bl
}
if uint32((e+3)&255)<227{goto h
}
i=e
goto e
aL:if e==142{goto bm
}
if uint32((e+95)&255)<94{goto bn
}
if e==143{goto bo
}
aY=1
bp:a0=aY
goto u
aJ:if uint32((e+1)&255)<130{goto h
}
i=e
goto e
aI:if uint32((e+8)&255)<169{goto h
}
i=e
goto e
aH:if uint32((e+1)&255)<162{goto h
}
i=e
goto e
aG:if 224<uint32((e+96)&255){goto bq
}
if uint32((e+3)&255)<227{goto h
}
i=e
goto e
aF:if e==142{goto br
}
if 94<=uint32((e+95)&255){goto bi
}
i=e
goto e
br:i=e
goto e
bq:i=e
goto e
bm:i=e
goto e
bn:i=e
goto e
bo:aY=3
goto bp
bl:i=e
goto e
bj:aZ=3
goto bk
bg:a1=e
goto bh
aP:i=90
goto e
aQ:i=e
goto e
aO:i=114
goto e
aN:i=110
goto e
}
func Fn10792(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,W,X,Y,t,c,Z,aa,b,d,f,ab,ac,ad,ae,u int32
var af,ag,ah,ai,l,v,aj,ak,al,am,w,an,ao,ap,g,x int32
var n,aq,y,i,ar,z,A,h,as,at,au,av,aw,ax,ay,az int32
var aA,o,B,C,j,e,D,E,aB,aC,aD,F,aE,aF,aG,G int32
var p,q,H,aH,aI,aJ,I,aK,J,K,L,N,aL,aM,aN,O int32
var r,P,Q,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,R,a2,a3,a4,S,a5,T,a6,U,a7,a8,a9,ba,bb,V int32
var k,bc int32
var bd,be,bf,bg int64
s=0
W=m.G0
X=m.G4
if W-X<65536{goto h
}
Y=m.G0
m.G0=Y-32
t=0
*_u8(a,uint32(l3))=uint8(t)
c= *_i32(a,uint32(l0)+28)
Z=int32(*_u8(a,uint32(c)+56))
if Z==t{goto i
}
V=s
j:k=V
d:bc=m.G0
m.G0=bc+32
return k
h:base.Wasm_trap_unreachable()
for{}
i:aa= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(c)+48)
d= *_i32(a,uint32(l0))
f=d+700
ab= *_i32(a,uint32(d)+704)
ac= *_i32(a,uint32(ab))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=4{goto k
}
if b==0{goto l
}
l= *_i32(a,uint32(l0)+32)
v= *_i32(a,uint32(l)+4)
aj= *_i32(a,uint32(l))
ak= *_i32(a,uint32(aj))
*_i32(a,uint32(l)+4)=ak
al= *_i32(a,uint32(b)+8)
am= *_i32(a,uint32(al))
w=m.T0[am].(func(*base.Module,int32,int32)int32)(m,d,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
switch w{case 0:goto m
case 1:goto n
default:}
a0=int32(*_u8(a,uint32(b)+16))
if a0!=1{goto b
}
o:a1=1
*_u8(a,uint32(c)+56)=uint8(a1)
R= *_i32(a,uint32(d)+88)
a2= *_i32(a,uint32(R)+24)
a3= *_i32(a,uint32(a2))
m.T0[a3].(func(*base.Module,int32))(m,R)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
S= *_i32(a,uint32(d)+88)
a5=int32(*_u16(a,uint32(b)+18))
*_i32(a,uint32(S))=a5
T=int32(*_u16(a,uint32(b)+20))
*_i32(a,uint32(S)+4)=T
a6= *_i32(a,uint32(d)+704)
U= *_i32(a,uint32(a6)+4)
if T&8!=0{goto p
}
m.T0[U].(func(*base.Module,int32,int32))(m,f,1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
b:a9= *_i32(a,uint32(l0)+32)
Fn10551(m,a9)
a=m.M
ba=m.ExcPending
if ba==0{bb= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(bb)+4)=v
V=w
goto j
}
a:return 0
k:u= *_i32(a,uint32(d)+136)
af= *(*int32)(unsafe.Add(a,_consts[72]))
ag= *_i32(a,uint32(u)+556)
ah= *_i32(a,uint32(ag)+4)
m.T0[ah].(func(*base.Module,int32,int32,int32,int32))(m,u,2014,9431854,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
k=1
goto d
l:k=1
goto d
n:J= *_i32(a,uint32(b)+564)
if J==0{goto e
}
K= *_i32(a,uint32(d)+136)
L=b+557
N=b+44
aL= *_i32(a,uint32(K)+556)
aM= *_i32(a,uint32(aL)+4)
m.T0[aM].(func(*base.Module,int32,int32,int32,int32))(m,K,J,L,N)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
O= *_i32(a,uint32(c)+60)
if O==0{goto e
}
r= *_i32(a,uint32(O)+88)
P= *_i32(a,uint32(r)+556)
Q= *_i32(a,uint32(b)+564)
if Q!=0{goto q
}
aQ= *_i32(a,uint32(P))
m.T0[aQ].(func(*base.Module,int32))(m,r)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e:aS= *_i32(a,uint32(d)+704)
aT= *_i32(a,uint32(aS))
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,f)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=6{goto r
}
s:aZ=1
*_u8(a,uint32(c)+56)=uint8(aZ)
goto b
m:ao=int32(*_u8(a,uint32(b)+16))
if ao!=0{goto o
}
bd= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+32)=bd
*_i32(a,uint32(b)+24)=0
ap= *_i32(a,uint32(c)+60)
if ap!=0{goto t
}
g=39
u:x=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if x!=1{goto f
}
n= *(*int32)(unsafe.Add(a,_consts[74]))
if n==0{goto f
}
aq= *_i32(a,uint32(n))
if g==aq{goto f
}
y=n+g<<3
be= *_i64(a,uint32(y)+8)
*_i64(a,uint32(y)+8)=be+1
f:i= *_i32(a,uint32(d)+788)
if x==0{goto g
}
if i==0{goto g
}
ar= *_i32(a,uint32(i))
if g==ar{goto g
}
z=i+g<<3
bf= *_i64(a,uint32(z)+8)
*_i64(a,uint32(z)+8)=bf+1
g:if l1==0{goto c
}
A= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1))=A
h= *_i32(a,uint32(aa)+12)
as= *_i32(a,uint32(b)+40)
at= *_i32(a,uint32(d)+724)
au=int32(*_u8(a,uint32(at)+52))
av= *_i32(a,uint32(c)+4)
aw=m.T0[av].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,c+32,A,h,as,au,i)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto v
}
o= *_i32(a,uint32(c)+40)
if o==0{goto c
}
if h==0{goto c
}
B= *_i32(a,uint32(l0)+12)
C=0
if h!=1{goto w
}
q=C
x:H=B+q<<4
aH=int32(*_u8(a,uint32(H)+8))
if aH==6{goto y
}
I=s
z: *_i32(a,uint32(o+q<<2))=I
c:aK=1
*_u8(a,uint32(l3))=uint8(aK)
bg= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+24)=bg+1
goto b
t:g=41
goto u
v:ay= *_i32(a,uint32(l0)+32)
Fn10551(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aA)+4)=v
k=1
goto d
w:j=o
e=B
D=C
A:E=0
aB=int32(*_u8(a,uint32(e+8)))
if aB==6{goto B
}
F=E
C: *_i32(a,uint32(j))=F
aE=int32(*_u8(a,uint32(e+24)))
if aE==6{goto D
}
G=E
E: *_i32(a,uint32(j+4))=G
p=D+2
if h&-2!=p{j=j+8
e=e+32
D=p
goto A
}
if h&1==0{goto c
}
q=p
goto x
B:aC= *_i32(a,uint32(e))
aD= *_i32(a,uint32(aC)+16)
F=aD
goto C
D:aF= *_i32(a,uint32(e+16))
aG= *_i32(a,uint32(aF)+16)
G=aG
goto E
y:aI= *_i32(a,uint32(H))
aJ= *_i32(a,uint32(aI)+16)
I=aJ
goto z
q:aO= *_i32(a,uint32(P)+4)
m.T0[aO].(func(*base.Module,int32,int32,int32,int32))(m,r,Q,L,N)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto e
r:aW= *_i32(a,uint32(d)+704)
aX= *_i32(a,uint32(aW)+4)
m.T0[aX].(func(*base.Module,int32,int32))(m,f,1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto s
p:m.T0[U].(func(*base.Module,int32,int32))(m,f,5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
goto b
}
func Fn12283(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,f,U,p,z,A,V,k,n,B,C,D,E,b,q,F int32
var W,X,Y,g,Z,aa,ab,ac,ad,G,ae,H,af,ag,ah,ai int32
var aj,h,ak,al,am,an,ao,I,ap,aq,c,i,ar,J,as,at int32
var au,av,r,aw,d,ax,o,ay,az,s,aA,aB,aC,aD,aE,K int32
var aF,t,aG,e,u,aH,L,aI,l,aJ,v,aK,aL,w,N,aM int32
var j,aN,O,aO,aP,aQ,aR,aS,aT,x,aU,P,aV,Q,aW,aX int32
var aY,y,aZ,R,a0,S,a1,a2,a3 int32
T=m.G0
f=T-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
U= *_i32(a,uint32(l1)+4)
p=l0+U
z=int32(*_u8(a,uint32(p)+8))
if z==12{goto l
}
k=p
n=z
m:B=n&255
if B==7{goto n
}
if B==10{goto o
}
b=k
q=n
p:F=q&255
if F!=8{goto q
}
g= *_i32(a,uint32(b))
Z= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Z+1
aa= *_i32(a,uint32(l1)+8)
ab= *_i32(a,uint32(l1)+32)
Fn12278(m,g,l0+aa,ab,l1,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(g))
G=ad-1
*_i32(a,uint32(g))=G
if G!=0{goto b
}
Fn13596(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:aT= *_i32(a,uint32(l1)+8)
x=l0+aT
aU=int32(*_u8(a,uint32(x)+9))
if aU==0{goto f
}
P= *_i32(a,uint32(x))
aV= *_i32(a,uint32(P))
Q=aV-1
*_i32(a,uint32(P))=Q
if Q!=0{goto f
}
aW= *_i32(a,uint32(x))
Fn13802(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
f:aY= *_i32(a,uint32(l1)+4)
y=l0+aY
aZ=int32(*_u8(a,uint32(y)+9))
if aZ==0{goto g
}
R= *_i32(a,uint32(y))
a0= *_i32(a,uint32(R))
S=a0-1
*_i32(a,uint32(R))=S
if S!=0{goto g
}
a1= *_i32(a,uint32(y))
Fn13802(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
g:a3= *_i32(a,uint32(l0))
m.G0=f+16
return a3+56
l:A= *_i32(a,uint32(p))
V=int32(*_u8(a,uint32(A)+8))
k=A
n=V
goto m
d:aR=int32(*_u8(a,uint32(l1)+27))
if aR==0{goto b
}
aS= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aS)+8)=1
goto b
c:i= *_i32(a,uint32(c))
ar= *_i32(a,uint32(i))
if uint32(ar)<2{goto r
}
J=Fn13279(m,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=J
at=int32(*_u8(a,uint32(i)+4))
if at&64!=0{r=J
goto h
}
au= *_i32(a,uint32(i))
*_i32(a,uint32(i))=au-1
av= *_i32(a,uint32(c))
r=av
h:aw= *_i32(a,uint32(l1)+8)
d=Fn12284(m,r,l0+aw,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if d==0{goto d
}
o= *_i32(a,uint32(l1)+32)
ay=int32(*_u8(a,uint32(d)+9))
if ay==0{e=d
goto i
}
az=int32(*_u8(a,uint32(d)+8))
if az==10{goto s
}
t=d
t:aG= *_i32(a,uint32(t))
*_i32(a,uint32(f)+12)=aG
e=t
i:u= *_i32(a,uint32(o))
aH= *_i32(a,uint32(o)+4)
L= *_i32(a,uint32(o)+8)
*_i32(a,uint32(e)+8)=L
*_i32(a,uint32(e)+4)=aH
*_i32(a,uint32(e))=u
if L&65280==0{l=e
goto j
}
aI= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aI+1
l=e
j:aJ=int32(*_u8(a,uint32(l1)+27))
if aJ==0{goto k
}
v= *_i32(a,uint32(l))
aK= *_i32(a,uint32(l)+4)
aL= *_i32(a,uint32(l1)+12)
w=l0+aL
N= *_i32(a,uint32(l)+8)
*_i32(a,uint32(w)+8)=N
*_i32(a,uint32(w)+4)=aK
*_i32(a,uint32(w))=v
if N&65280==0{goto k
}
aM= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aM+1
k:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aN= *_i32(a,uint32(j))
O=aN-1
*_i32(a,uint32(j))=O
if O==0{goto u
}
aP= *_i32(a,uint32(j)+4)
if aP&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
n:c=k
goto c
o:C= *_i32(a,uint32(k))
D=C+8
E=int32(*_u8(a,uint32(C)+16))
if E==7{c=D
goto c
}
b=D
q=E
goto p
v:if uint32(q&255)<=2{goto w
}
Fn12279(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
q:if F!=6{goto v
}
W= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+W,X,l1,l0)
a=m.M
Y=m.ExcPending
if Y==0{goto b
}
a:return 0
w:if n&255!=10{goto e
}
H= *_i32(a,uint32(k))
af= *_i32(a,uint32(H)+24)
if af==0{goto e
}
ag=Fn12087(m,H)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto e
}
ai=int32(*_u8(a,uint32(l1)+27))
if ai&6==0{goto b
}
aj= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aj)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b))=h
al=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if al!=2{c=b
goto c
}
am= *_i32(a,uint32(h))
*_i32(a,uint32(h))=am+1
Fn13870(m,8192,9041323,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(h))
I=ao-1
*_i32(a,uint32(h))=I
if I!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
r:r=i
goto h
s:s= *_i32(a,uint32(d))
aA= *_i32(a,uint32(s)+24)
if aA!=0{goto x
}
K=s+8
aF=int32(*_u8(a,uint32(s)+17))
if aF==0{e=K
goto i
}
t=K
goto t
x:aB= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(aB)+4)
aD=Fn12092(m,d,o,1,int32(uint32(aC)>>31),f+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l=aD
goto j
u:Fn13802(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
goto b
}
func Fn12716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aN,aO,aP,c,aQ,b,A,W,X,Y,Z,f,k,aa,g,B int32
var r,aR,C,D,o,ab,E,ac,ad,ae,F,aS,af,ag,ah,aT int32
var l,aU,aV,aW,aX,G,H,aY,p,aZ,a0,a1,ai,aj,a2,ak int32
var al,a3,a4,a5,am,d,a6,i,a7,a8,a9,s,ba,an,ao,bb int32
var bc,j,bd,ap,aq,ar,be,I,as,bf,t,bg,bh,q,at,bi int32
var bj,J,K,bk,au,bl,bm,av,bn,e,L,bo,aw,N,ax,u int32
var v,ay,bp,bq,az,O,aA,P,w,br,bs,bt,aB,bu,aC,bv int32
var aD,aE,x,bw,aF,Q,bx,h,aG,aH,aI,by,R,aJ,bz,y int32
var bA int32
var bB,aK,S,aL,T,z,bC,bD,bE,aM,bF,bG,U,bH,n,bI int64
var bJ,bK,V,bL int64
_=bF
aN=m.G0
aO=m.G4
if aN-aO<65536{goto q
}
aP=m.G0
c=aP-32
m.G0=c
aQ= *_i32(a,uint32(l3)+12)
b=l4+aQ
A=int32(*_u8(a,uint32(l0)+8))
if A!=7{goto r
}
Z=l0
s:f= *_i32(a,uint32(Z))
k=l1
t:aa=int32(*_u8(a,uint32(k)+8))
if aa!=4{goto u
}
bB= *_i64(a,uint32(k))
*_i64(a,uint32(c)+24)=bB
i:n= *_i64(a,uint32(c)+24)
bs=int32(*_u8(a,uint32(f)+8))
if bs&4!=0{goto v
}
aC= *_i32(a,uint32(f)+16)
bv= *_i32(a,uint32(f)+12)
aD= *_i32(a,uint32(aC+(bv|base.I32_wrap_i64(n))<<2))
if aD!= -1{goto w
}
x:Q=0
y:if Q!=0{h=Q
goto f
}
bK= *_i64(a,uint32(c)+24)
V=bK
j:Fn12073(m,V)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
h=28089048
f:aG= *_i32(a,uint32(h)+8)
if aG&65280==0{y=h
goto k
}
if aG&255==10{goto z
}
R=h
A:aJ= *_i32(a,uint32(R))
bz= *_i32(a,uint32(aJ))
*_i32(a,uint32(aJ))=bz+1
y=R
k:bL= *_i64(a,uint32(y))
bA= *_i32(a,uint32(y)+8)
*_i32(a,uint32(b)+8)=bA
*_i64(a,uint32(b))=bL
g:m.G0=c+32
return
q:base.Wasm_trap_unreachable()
for{}
l:h=28089048
goto f
c:aM= *_i64(a,uint32(e)+8)
if aM==0{goto B
}
U=aM
C:L= *_i32(a,uint32(f)+16)
bo= *_i32(a,uint32(f)+12)
aw= *_i32(a,uint32(L+(bo|base.I32_wrap_i64(U))<<2))
if aw== -1{goto D
}
N=aw+L
ax= *_i32(a,uint32(N)+24)
if ax==e{P=N
goto m
}
u=N
v=ax
E:bH= *_i64(a,uint32(u)+16)
if bH!=U{goto h
}
if v==0{goto h
}
ay= *_i32(a,uint32(v)+16)
bp= *_i32(a,uint32(e)+16)
if ay!=bp{goto h
}
bq=Fn37983(m,v+20,e+20,ay)
a=m.M
if bq==0{P=u
goto m
}
h:az= *_i32(a,uint32(u)+12)
if az== -1{goto F
}
O=az+L
aA= *_i32(a,uint32(O)+24)
if aA!=e{u=O
v=aA
goto E
}
P=O
m:w=P
n:if w!=0{h=w
goto f
}
Fn12075(m,e)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
goto l
o:if H!=8{goto G
}
i= *_i32(a,uint32(G))
a7= *_i32(a,uint32(i))
*_i32(a,uint32(i))=a7+1
a8=int32(*_u8(a,uint32(l1)+8))
if a8==0{goto H
}
s=l1
I:if l2==1{goto J
}
ao=s
K:bb= *_i32(a,uint32(i)+20)
bc= *_i32(a,uint32(bb)+28)
j=m.T0[bc].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,ao,0,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
if j!=0{goto L
}
*_i32(a,uint32(b)+8)=1
d:bm= *_i32(a,uint32(i))
av=bm-1
*_i32(a,uint32(i))=av
if av!=0{goto g
}
Fn13596(m,i)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
goto g
r:if A!=10{G=l0
H=A
goto o
}
W= *_i32(a,uint32(l0))
X=W+8
Y=int32(*_u8(a,uint32(W)+16))
if Y!=7{G=X
H=Y
goto o
}
Z=X
goto s
M:aV=Fn12082(m,f,k,c+16,l4)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
switch aV-4{case 0:goto N
default:goto l
case 2:goto O
}
P:goto M
Q:aU= *_i32(a,uint32(k))
k=aU+8
goto t
R:g= *_i32(a,uint32(k))
B=int32(*_i8(a,uint32(g)+20))
if 57<B{e=g
goto c
}
r= *_i32(a,uint32(g)+16)
if B<=47{goto S
}
T:C=g+20
D=c+24
o=0
ab=int32(*_u8(a,uint32(C)))
E=base.B2i32(ab==45)
ac=C+E
aK=int64(*_i8(a,uint32(ac)))
if base.B2i32(1<uint32(r))&base.B2i32(aK==48)!=0{l=o
goto e
}
if 19<r-E{l=o
goto e
}
S=aK-48
*_i64(a,uint32(D))=S
if ab==45{goto U
}
ad=1
V:if r!=ad{goto W
}
z=S
X:aT=int32(*_u8(a,uint32(C)))
if aT==45{goto Y
}
if z<0{l=o
goto e
}
Z:l=1
e:if l!=0{goto i
}
e=g
goto c
u:switch aa-6{case 0:goto R
default:goto P
case 4:goto Q
}
S:if B!=45{e=g
goto c
}
aR=int32(*_u8(a,uint32(g)+21))
if uint32((aR-58)&255)<246{e=g
goto c
}
goto T
U:ad=2
goto V
W:ae=E^ -1+r
aL=S
F=ac+1
aa:aS=int32(*_u8(a,uint32(F)))
af=aS-48
if 9<uint32(af&255){l=o
goto e
}
T=aL*10+base.I64_extend_i32_u(af)&255
*_i64(a,uint32(D))=T
ag=1
ah=ae-ag
if ah!=0{ae=ah
aL=T
F=F+ag
goto aa
}
z=T
goto X
Y:if z-1<0{l=o
goto e
}
*_i64(a,uint32(D))=0-z
goto Z
N:bC= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+24)=bC
goto i
O:aX= *_i32(a,uint32(c)+16)
e=aX
goto c
b:return
G:if H==0{goto ab
}
p=G
ac:aZ=int32(*_u8(a,uint32(l1)+8))
if aZ==0{goto ad
}
ae:a1=int32(*_u8(a,uint32(p)+8))
if 2<=uint32(a1){goto af
}
ag: *_i32(a,uint32(b)+8)=1
goto g
ab:Fn12084(m,l4)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
p=28089048
goto ac
ad:Fn12086(m,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
goto ae
af:ai=int32(*_u8(a,uint32(p)+8))
if ai==10{goto ah
}
ak=p
al=ai
ai:switch al&255-2{case 0,1,16:goto aj
case 2:goto ak
case 3:goto al
case 4:goto am
case 5:goto an
case 6:goto ao
case 7:goto ap
case 8,9,13,15:goto aq
case 10:goto ar
case 11:goto as
case 12:goto at
case 14:goto au
case 17:goto av
default:am=8793884
}
aw:d=am
a: *_i32(a,uint32(c))=d
Fn13870(m,2,8422391,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
goto ag
aj:am=8787396
goto aw
aq:base.Wasm_trap_unreachable()
for{}
av:d=8524527
goto a
au:d=9023364
goto a
at:d=9017202
goto a
an:d=8423666
goto a
as:d=8952703
goto a
ar:d=8952984
goto a
ap:d=8987399
goto a
am:d=8850815
goto a
al:d=8524692
goto a
ak:d=8482294
goto a
ao:a3= *_i32(a,uint32(ak))
a4= *_i32(a,uint32(a3)+16)
a5= *_i32(a,uint32(a4)+4)
d=a5+20
goto a
ah:aj= *_i32(a,uint32(p))
a2=int32(*_u8(a,uint32(aj)+16))
ak=aj+8
al=a2
goto ai
H:Fn12086(m,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
s=28089048
goto I
J:ba= *_i32(a,uint32(s)+12)
if ba==1{goto ax
}
an=0
ay:ao=s+an
goto K
ax:an=16
goto ay
L:if j!=b{goto az
}
bh=int32(*_u8(a,uint32(j)+8))
if bh!=10{goto d
}
q= *_i32(a,uint32(b))
at= *_i32(a,uint32(q))
if at==1{goto aA
}
*_i32(a,uint32(q))=at-1
J= *_i32(a,uint32(b))
K= *_i32(a,uint32(J)+8)
bk= *_i32(a,uint32(J)+12)
au= *_i32(a,uint32(J)+16)
*_i32(a,uint32(b)+8)=au
*_i32(a,uint32(b)+4)=bk
*_i32(a,uint32(b))=K
if au&65280==0{goto d
}
bl= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bl+1
goto d
az:ap= *_i32(a,uint32(j)+8)
if ap&65280==0{t=j
goto p
}
if ap&255==10{goto aB
}
I=j
aC:as= *_i32(a,uint32(I))
bf= *_i32(a,uint32(as))
*_i32(a,uint32(as))=bf+1
t=I
p:bD= *_i64(a,uint32(t))
bg= *_i32(a,uint32(t)+8)
*_i32(a,uint32(b)+8)=bg
*_i64(a,uint32(b))=bD
goto d
aB:aq= *_i32(a,uint32(j))
ar=aq+8
be=int32(*_u8(a,uint32(aq)+17))
if be==0{t=ar
goto p
}
I=ar
goto aC
aA:bE= *_i64(a,uint32(q)+8)
bi= *_i32(a,uint32(q)+16)
*_i32(a,uint32(b)+8)=bi
*_i64(a,uint32(b))=bE
Fn11458(m,q)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
goto d
B:bF=Fn13772(m,e)
a=m.M
bG= *_i64(a,uint32(e)+8)
U=bG
goto C
D:w=0
goto n
F:w=0
goto n
v:bI=int64(*_u32(a,uint32(f)+20))
if uint64(bI)<=uint64(n){V=n
goto j
}
bt= *_i32(a,uint32(f)+16)
aB=bt+base.I32_wrap_i64(n)<<4
bu=int32(*_u8(a,uint32(aB)+8))
if bu==0{V=n
goto j
}
h=aB
goto f
w:aE=aD
aD:x=aE+aC
bJ= *_i64(a,uint32(x)+16)
if bJ!=n{goto aE
}
bw= *_i32(a,uint32(x)+24)
if bw==0{Q=x
goto y
}
aE:aF= *_i32(a,uint32(x)+12)
if aF!= -1{aE=aF
goto aD
}
goto x
z:aH= *_i32(a,uint32(h))
aI=aH+8
by=int32(*_u8(a,uint32(aH)+17))
if by==0{y=aI
goto k
}
R=aI
goto A
}
func Fn12790(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,ao,k,C,D,E,ap,F,d,G,H,aq,ar,I,as,J int32
var at,K,L,l,au,N,r,s,av,aw,ax,t,ay,O,P,az int32
var aA,aB,aC,aD,i,u,aE,Q,v,R,n,o,S,aF,aG,T int32
var w,U,x,y,e,V,aH,z,W,aI,aJ,g,X,aK,Y,aL int32
var aM,Z,aa,aN,aO,aP,ab,ac,aQ,b,ad,aR,ae,af,A,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,c,a1,h,a2,a3,ag,a4,ah int32
var a5,a6,ai,aj,a7,a8,a9,ak,al,ba,p,bb,bc,j int32
var q,bd,be,am,bf,bg,bh int64
var B,bi,an float64
_,_,_,_=aL,aO,a5,a8
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+8)
ao= *_i32(a,uint32(l1)+4)
k=l0+ao
C=int32(*_u8(a,uint32(k)+8))
if C!=7{goto q
}
F=k
r:d= *_i32(a,uint32(F))
G=int32(*_u8(a,uint32(f)+8))
if G==6{goto s
}
if G==4{goto t
}
av=Fn12782(m,d,f,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax= *(*int32)(unsafe.Add(a,_consts[0]))
if ax!=0{goto j
}
e=av
k:V=1
aH=int32(*_u8(a,uint32(l1)+16))
if aH&V==0{goto u
}
if e==0{h=V
goto d
}
b=e
v:ad=int32(*_u8(a,uint32(b)+8))
if ad!=10{goto w
}
a1= *_i32(a,uint32(b))
b=a1+8
goto v
c:return j
e:bb=Fn12112(m,l0,p)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
j=bb
goto c
x:ag=int32(*_u8(a,uint32(l1)+27))
if ag!=18{goto y
}
if h!=0{goto z
}
a5=27830836
a6= *(*int32)(unsafe.Add(a,_consts[75]))
ai=a6-1
*(*int32)(unsafe.Add(a,_consts[75]))=ai
aj= *_i32(a,uint32(l1)+36)
if ai==0{goto A
}
B:a7=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if a7==1{p=aj
goto e
}
j=aj
goto c
j:a3= *_i32(a,uint32(l0))
return a3
d:a2= *(*int32)(unsafe.Add(a,_consts[0]))
if a2==0{goto x
}
goto j
s:i= *_i32(a,uint32(f))
u= *_i32(a,uint32(d)+16)
aE= *_i32(a,uint32(d)+12)
am= *_i64(a,uint32(i)+8)
Q= *_i32(a,uint32(u+(aE|base.I32_wrap_i64(am))<<2))
if Q== -1{goto C
}
v=Q+u
R= *_i32(a,uint32(v)+24)
if R==i{x=v
goto l
}
n=v
o=R
D:bf= *_i64(a,uint32(n)+16)
if bf!=am{goto g
}
if o==0{goto g
}
S= *_i32(a,uint32(o)+16)
aF= *_i32(a,uint32(i)+16)
if S!=aF{goto g
}
aG=Fn37983(m,o+20,i+20,S)
a=m.M
if aG==0{x=n
goto l
}
g:T= *_i32(a,uint32(n)+12)
if T== -1{goto E
}
w=T+u
U= *_i32(a,uint32(w)+24)
if U!=i{n=w
o=U
goto D
}
x=w
l:y=x
m:e=y
goto k
n:ay= *_i32(a,uint32(f)+12)
if ay==1{goto F
}
O=0
G:P=f+O
az=int32(*_u8(a,uint32(l1)+16))
if az&1==0{goto H
}
aC=Fn12784(m,t,P,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
h=aC
goto d
q:if C!=10{t=k
goto n
}
D= *_i32(a,uint32(k))
E=D+8
ap=int32(*_u8(a,uint32(D)+16))
if ap!=7{t=E
goto n
}
F=E
goto r
t:q= *_i64(a,uint32(f))
H=0
aq=int32(*_u8(a,uint32(d)+8))
if aq&4!=0{goto I
}
J= *_i32(a,uint32(d)+16)
at= *_i32(a,uint32(d)+12)
K= *_i32(a,uint32(J+(at|base.I32_wrap_i64(q))<<2))
if K== -1{r=H
goto h
}
L=K
J:l=L+J
be= *_i64(a,uint32(l)+16)
if be!=q{goto o
}
au= *_i32(a,uint32(l)+24)
if au!=0{goto o
}
s=l
p:e=s
goto k
h:s=r
goto p
I:bd=int64(*_u32(a,uint32(d)+20))
if uint64(q)<uint64(bd){goto K
}
L:s=0
goto p
K:ar= *_i32(a,uint32(d)+16)
I=ar+base.I32_wrap_i64(q)<<4
as=int32(*_u8(a,uint32(I)+8))
if as!=0{r=I
goto h
}
goto L
M:r=H
goto h
o:N= *_i32(a,uint32(l)+12)
if N!= -1{L=N
goto J
}
goto M
b:return 0
F:O=16
goto G
H:aA=Fn12783(m,t,P,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
h=aA
goto d
C:y=0
goto m
E:y=0
goto m
u:z=0
if e==z{g=z
goto i
}
W=int32(*_u8(a,uint32(e)+8))
if uint32(W)<2{g=z
goto i
}
if W!=10{g=1
goto i
}
aI= *_i32(a,uint32(e))
aJ=int32(*_u8(a,uint32(aI)+16))
g=base.B2i32(aJ!=1)
i:X=int32(*_u8(a,uint32(l1)+27))
if X!=18{goto N
}
if g!=0{goto O
}
aL=27830836
aM= *(*int32)(unsafe.Add(a,_consts[75]))
Z=aM-1
*(*int32)(unsafe.Add(a,_consts[75]))=Z
aa= *_i32(a,uint32(l1)+36)
if Z==0{goto P
}
Q:aN=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aN==1{p=aa
goto e
}
j=aa
goto c
R:if g==0{goto S
}
aO=27830836
aP= *(*int32)(unsafe.Add(a,_consts[75]))
ab=aP-1
*(*int32)(unsafe.Add(a,_consts[75]))=ab
ac= *_i32(a,uint32(l1)+36)
if ab==0{goto T
}
U:aQ=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aQ==1{p=ac
goto e
}
j=ac
goto c
N:if X==34{goto R
}
aK= *_i32(a,uint32(l1)+12)
if g!=0{goto V
}
Y=2
W: *_i32(a,uint32(l0+aK)+8)=Y
return l1+28
V:Y=3
goto W
O:return l1+56
P: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto Q
S:return l1+56
T: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto U
X:h=c^1
goto d
w:switch ad-3{case 0:goto f
case 1:goto Y
case 2:goto Z
case 3:goto aa
case 4:goto ab
case 5:goto ac
case 6:goto ad
default:}
ae:c=0
a:goto X
ad:a0= *_i32(a,uint32(b))
bh= *_i64(a,uint32(a0)+8)
c=base.B2i32(bh!=0)
goto a
ac:aV= *_i32(a,uint32(b))
aW= *_i32(a,uint32(aV)+20)
aX= *_i32(a,uint32(aW)+72)
if aX==3658{goto af
}
aY=Fn13669(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
c=aY
goto a
ab:aT= *_i32(a,uint32(b))
aU= *_i32(a,uint32(aT)+24)
c=base.B2i32(aU!=0)
goto a
f:c=1
goto a
aa:ae= *_i32(a,uint32(b))
af= *_i32(a,uint32(ae)+16)
if 1<uint32(af){goto f
}
A=0
if af==A{c=A
goto a
}
aS=int32(*_u8(a,uint32(ae)+20))
if aS==48{c=A
goto a
}
goto f
Z:B= *_f64(a,uint32(b))
if base.F64_ne(B,B)!=0{goto ag
}
an=B
ah:if base.F64_ne(an,float64(0))!=0{goto f
}
goto ae
Y:bg= *_i64(a,uint32(b))
c=base.B2i32(bg!=0)
goto a
ag:Fn13644(m,18)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
bi= *_f64(a,uint32(b))
an=bi
goto ah
af:c=1
goto a
ai:if h==0{goto aj
}
a8=27830836
a9= *(*int32)(unsafe.Add(a,_consts[75]))
ak=a9-1
*(*int32)(unsafe.Add(a,_consts[75]))=ak
al= *_i32(a,uint32(l1)+36)
if ak==0{goto ak
}
al:ba=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if ba!=1{j=al
goto c
}
p=al
goto e
y:if ag==34{goto ai
}
a4= *_i32(a,uint32(l1)+12)
if h!=0{goto am
}
ah=2
an: *_i32(a,uint32(l0+a4)+8)=ah
return l1+28
am:ah=3
goto an
z:return l1+56
A: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto B
aj:return l1+56
ak: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto al
}
func Fn13303(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var V,W,X,r,s,Y,t,Z,aa,ab,g,ac,ad,ae,af,ag int32
var b,ah,ai,aj,ak,al,am,an,k,ao,ap,u,aq,ar,as,c int32
var at,au,av,aw,v,w,x,l,y,ax,z,ay,A,B,h,az int32
var C,aA,aB,aC,D,E,F,e,aD,G,aE,aF,aG,aH,aI,aJ int32
var H,i,I,n,J,K,o,L,N,O,P,Q,aK,aL,aM,aN int32
var j,R,aO,aP,aQ,aR,p,f,q,aS int32
var S,d,aT,aU,T,U int64
_,_,_,_=aa,ad,af,aB
V=m.G0
W=m.G4
if V-W<65536{goto j
}
X=m.G0
m.G0=X-32
r= *_i32(a,uint32(l0)+8)
if r&4!=0{goto k
}
if r&8!=0{goto l
}
ax= *_i32(a,uint32(l0)+28)
z= *_i32(a,uint32(l0)+16)
ay= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(z+(ay|base.I32_wrap_i64(l1))<<2))
if A!= -1{goto m
}
n:aA= *_i32(a,uint32(l0)+20)
if uint32(aA)<uint32(ax){goto b
}
aB=Fn13288(m,l0,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:D= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=D+1
E= *_i32(a,uint32(l0)+16)
F=D<<5
e=E+F
aD= *_i32(a,uint32(l0)+12)
G=(aD|base.I32_wrap_i64(l1))<<2
aE= *_i32(a,uint32(E+G))
*_i32(a,uint32(e)+12)=aE
aF= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aF+G))=F
aU= *_i64(a,uint32(l0)+40)
if aU<=l1{goto o
}
p: *_i32(a,uint32(e)+24)=0
*_i64(a,uint32(e)+16)=l1
aG= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aG+1
aH= *_i32(a,uint32(l2)+4)
aI= *_i32(a,uint32(l2)+8)
aJ= *_i32(a,uint32(l2))
*_i32(a,uint32(e))=aJ
p=aH
f=e
q=aI
d: *_i32(a,uint32(f)+8)=q
*_i32(a,uint32(f)+4)=p
aS=m.G0
m.G0=aS+32
return f
j:base.Wasm_trap_unreachable()
for{}
e:R= *_i32(a,uint32(l0)+48)
if R!=0{goto q
}
f:aP= *_i32(a,uint32(l2)+4)
aQ= *_i32(a,uint32(l2)+8)
aR= *_i32(a,uint32(l2))
*_i32(a,uint32(j))=aR
p=aP
f=j
q=aQ
goto d
c:H= *_i32(a,uint32(l0)+16)
i=base.I32_wrap_i64(l1)
I=H+i<<4
n= *_i32(a,uint32(l0)+20)
if uint64(l1)<=uint64(base.I64_extend_i32_u(n)){goto g
}
if n==i{goto g
}
J=4
K=n<<(uint(J)%32)
o=K+H+8
L=i<<(uint(J)%32)-K
r: *_i32(a,uint32(o))=0
N=16
O=L-N
if O!=0{o=o+N
L=O
goto r
}
g:P=1
Q=i+P
*_i32(a,uint32(l0)+20)=Q
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(Q)
aK= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aK+P
aL= *_i32(a,uint32(l2)+4)
aM= *_i32(a,uint32(l2)+8)
aN= *_i32(a,uint32(l2))
*_i32(a,uint32(I))=aN
p=aL
f=I
q=aM
goto d
k:s= *_i32(a,uint32(l0)+20)
if uint64(l1)<uint64(base.I64_extend_i32_u(s)){goto s
}
g= *_i32(a,uint32(l0)+28)
S=base.I64_extend_i32_u(g)
if uint64(l1)<uint64(S){goto c
}
if uint64(S)<=uint64(int64(uint64(l1)>>1)){goto h
}
ac= *_i32(a,uint32(l0)+24)
if uint32(ac)<=uint32(int32(uint32(g)>>1)){goto h
}
ad=Fn13260(m,l0,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
s:Y= *_i32(a,uint32(l0)+16)
t=Y+base.I32_wrap_i64(l1)<<4
Z=int32(*_u8(a,uint32(t)+8))
if Z!=0{j=t
goto e
}
aa=Fn13267(m,l0,0)
a=m.M
ab=m.ExcPending
if ab==0{goto b
}
a:return 0
h:if uint32(g)<=uint32(s){goto t
}
u:af=Fn13267(m,l0,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
t: *_i32(a,uint32(l0)+28)=g<<1
goto u
l:b= *_i32(a,uint32(l0)+28)
if uint64(l1)<uint64(base.I64_extend_i32_u(b)){goto v
}
aq=int32(*_u8(a,uint32(l0)+4))
if aq&128!=0{goto w
}
if b==8{goto x
}
av=Fn11462(m,b*40)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
v=av
y:w=0
x=w-b<<1
*_i32(a,uint32(l0)+12)=x
*_i32(a,uint32(l0)+8)=16
l=b<<3
y=v+l
*_i32(a,uint32(l0)+16)=y
if l==w{goto b
}
base.MemoryFill(m,y+x<<2,int32(255),l)
goto b
v:ah=int32(*_u8(a,uint32(l0)+4))
if ah&128!=0{goto z
}
if b==8{goto A
}
am=Fn11462(m,b<<4|8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
k=am
i:ao=20
*_u8(a,uint32(l0)+8)=uint8(ao)
ap= *_i32(a,uint32(l0)+12)
u=k-ap<<2
*_i32(a,uint32(l0)+16)=u
*_i64(a,uint32(u-8))= -1
goto c
z:ai=Fn11413(m,b<<4|8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
k=ai
goto i
A:ak=Fn11446(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
k=ak
goto i
w:ar=Fn11413(m,b*40)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
v=ar
goto y
x:c=Fn11450(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+12)= -16
au=16
*_u8(a,uint32(l0)+8)=uint8(au)
d= -1
*_i64(a,uint32(c))=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+56)=d
*_i32(a,uint32(l0)+16)=c- -64
goto b
m:B=A
B:h=B+z
aT= *_i64(a,uint32(h)+16)
if l1==aT{goto C
}
D:C= *_i32(a,uint32(h)+12)
if C!= -1{B=C
goto B
}
goto n
C:az= *_i32(a,uint32(h)+24)
if az==0{j=h
goto e
}
goto D
o:T=l1+1
if T<l1{goto E
}
U=T
F: *_i64(a,uint32(l0)+40)=U
goto p
E:U=9223372036854775807
goto F
q:m.T0[R].(func(*base.Module,int32))(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto f
goto f
}
func Fn13637(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,ap,d,aq,c,v,l,I,J,h,w,n,ar,K,L,N int32
var as,O,P,Q,R,x,y,o,j,z,A,S,B,C,p,b int32
var g,i,q,r,T,U,V,W,X,at,Y,D,s,t,Z,au int32
var aa,av,aw,ab,k,ac,E,F,ad,ae,ax,af,ay,az,ag,aA int32
var ah,ai,aj,ak,al,aB,am,G,H,e int32
var u,an int64
var aC,ao,aD float64
f=0
ap=m.G0
d=ap-16
m.G0=d
if l1==f{e=f
goto a
}
if l5!=0{goto i
}
j:if l6!=0{goto k
}
l:c=l0
v=l1
m:l=int32(*_u8(a,uint32(c)))
if base.B2i32(5<=uint32(l-9))&base.B2i32(l!=32)==0{goto n
}
*_i32(a,uint32(d)+12)=c
switch l-43{case 0,2:goto o
default:}
h=c
p:w=int32(*_u8(a,uint32(h)))
if uint32((w-48)&255)<=9{goto q
}
if w&255!=46{e=f
goto a
}
as=int32(*_u8(a,uint32(h)+1))
if 9<uint32((as-48)&255){goto r
}
O=h
P=f
Q=f
R=1
s:x=R
y=O
o=f
j=f
z=P
u=0
A=Q
g:if x==0{goto t
}
B=l4
C=2
h:p=C
b=y
g=B
i=z
q=A
b:switch p{case 0:goto u
case 1:goto v
default:}
if l3!=0{goto w
}
if g&1==0{goto x
}
ab=5
y:k=b
ac=ab
ao=float64(0)
z:if k==c+v{goto c
}
E=l0+l1
F=k
A:ad=int32(*_u8(a,uint32(F)))
if base.B2i32(5<=uint32(ad-9))&base.B2i32(ad!=32)==0{goto B
}
if E==k{goto c
}
if l4==0{e=f
goto a
}
if l6==0{goto c
}
ax=1
*_u8(a,uint32(l6))=uint8(ax)
c:if ac==4{goto C
}
aj=5
if l3==0{e=aj
goto a
}
*_f64(a,uint32(l3))=ao
e=aj
a:m.G0=d+16
return e
i: *_i32(a,uint32(l5))=0
goto j
k:aq=0
*_u8(a,uint32(l6))=uint8(aq)
goto l
n:I=1
c=c+I
v=v-I
goto m
o:J=c+1
*_i32(a,uint32(d)+12)=J
h=J
goto p
q:if w&255==48{goto D
}
L=h
E:N=0
O=L
P=N
Q=4
R=N
goto s
D:n=h+1
F: *_i32(a,uint32(d)+12)=n
ar=int32(*_u8(a,uint32(n)))
K=n+1
if ar==48{n=K
goto F
}
L=K-1
goto E
r:e=f
goto a
G:B=o
C=1
goto h
t:S=0
if base.B2i32(base.B2i32(l3==S)&(l4^1)==S)&base.B2i32(19<j)!=0{goto G
}
B=o
C=0
goto h
d:p=2
b=G
g=H
goto b
H:p=0
b=al
i=am
q=5
goto b
I:x=1
y=b
o=g
z=i
A=q
goto g
J:x=0
y=U
o=g
j=j+T
z=i
u=u*10+base.I64_extend_i32_u(r)&255-48
A=q
goto g
x:ak=1
al=b+ak
*_i32(a,uint32(d)+12)=al
aB=int32(*_u8(a,uint32(b)))
if aB==46{goto K
}
am=2
L:goto H
v:if j<20{ab=q
goto y
}
Z=1
if l5==0{G=b
H=Z
goto d
}
au=int32(*_u8(a,uint32(c)))
if au==45{goto M
}
aa=1
N: *_i32(a,uint32(l5))=aa
G=b
H=Z
goto d
u:r=int32(*_u8(a,uint32(b)))
if uint32((r-48)&255)<=9{goto O
}
if base.B2i32(i==0)&base.B2i32(r&255==46)!=0{goto I
}
V=r&255
if V!=101{goto P
}
if 1<uint32(i){s=b
t=g
goto e
}
Q:W=int32(*_u8(a,uint32(b)+1))
switch W-43{case 0,2:goto R
default:Y=W
D=b
}
S:if uint32((Y-48)&255)<10{G=D
H=l4
goto d
}
s=D
t=l4
e:p=1
b=s
g=t
goto b
O:T=1
U=b+T
*_i32(a,uint32(d)+12)=U
goto J
P:if V!=69{s=b
t=g
goto e
}
if uint32(i)<2{goto Q
}
s=b
t=g
goto e
R:X=b+1
*_i32(a,uint32(d)+12)=X
at=int32(*_u8(a,uint32(b)+2))
Y=at
D=X
goto S
M:aa= -1
goto N
w:aC=Fn13787(m,c,d+12)
a=m.M
av=m.ExcPending
if av==0{aw= *_i32(a,uint32(d)+12)
k=aw
ac=5
ao=aC
goto z
}
T:return 0
B:ae=1
E=E-ae
F=F+ae
goto A
C:if j!=19{goto f
}
af=Fn37990(m,k-19,23770208)
a=m.M
if af<0{goto f
}
if af==0{goto U
}
V:if l3!=0{goto W
}
X:ag=5
if l5==0{e=ag
goto a
}
aA=int32(*_u8(a,uint32(c)))
if aA==45{goto Y
}
ah=1
Z: *_i32(a,uint32(l5))=ah
e=ag
goto a
f:ai=4
if l2==0{e=ai
goto a
}
if l==45{goto aa
}
an=u
ab: *_i64(a,uint32(l2))=an
e=ai
goto a
U:ay=int32(*_u8(a,uint32(c)))
if ay==45{goto f
}
goto V
W:aD=Fn13787(m,c,0)
a=m.M
az=m.ExcPending
if az!=0{goto T
}
*_f64(a,uint32(l3))=aD
goto X
Y:ah= -1
goto Z
aa:an=0-u
goto ab
K:am=ak
goto L
}
func Fn14490(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,b,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,z,al,am,c int32
var l,n,A,d,B,an,ao,ap,o,aq,C,D,E,F,G,H int32
var e,f,ar,as,I,at,au,p,q,r,s,J,av,K,L,aw int32
var N,ax,ay,g,k,t,O,h,P,az,aA,aB,u,aC,Q,R int32
var S,T,U,V,i,j,aD,aE,W,aF,aG,v,w,x,y,X int32
var aH,Y,Z,aI,aJ,aK,aL,aM,aN,aO,aP int32
_,_=aj,aO
aa= *_i32(a,uint32(l0)+216)
if aa!=0{goto h
}
b=0
i:ab= *_i32(a,uint32(l0)+uint32(_consts[77]))
if ab==0{goto b
}
Fn14482(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+420)
if ad==2{goto b
}
ae= *_i32(a,uint32(l0)+uint32(_consts[85]))
Fn14471(m,10,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+uint32(_consts[86]))
*_i32(a,uint32(l0)+uint32(_consts[86]))=ag+1
b:ah= *_i32(a,uint32(l0)+uint32(_consts[78]))
if b!=ah{goto j
}
k:ai= *_i32(a,uint32(l0)+444)
aj=Fn14597(m,l0,93,-1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
z= *_i32(a,uint32(l0)+uint32(_consts[77]))
al=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if al==0{c=0
goto l
}
am=Fn37997(m,9165884)
a=m.M
c=am+1
l:l=z+c
n= *_i32(a,uint32(l0)+uint32(_consts[80]))
if uint32(l)<uint32(n){goto c
}
if n!=0{goto m
}
A=256
n:d=A
o:if uint32(d)<=uint32(l){d=d<<1
goto o
}
B= *_i32(a,uint32(l0)+uint32(_consts[87]))
an= *_i32(a,uint32(l0)+uint32(_consts[81]))
ao= *_i32(a,uint32(B))
ap= *_i32(a,uint32(ao)+4)
o=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,B,an,d<<2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if o==0{goto c
}
C= *_i32(a,uint32(l0)+uint32(_consts[80]))
D=(d-C)<<2
if D!=0{goto p
}
q: *_i32(a,uint32(l0)+uint32(_consts[81]))=o
*_i32(a,uint32(l0)+uint32(_consts[80]))=d
c:if c==0{goto d
}
E=c&3
F=z<<2
G= *_i32(a,uint32(l0)+uint32(_consts[81]))
H=0
if 4<=uint32(c){goto r
}
q=H
s:r=q+9165883
s=G+(q<<2+F)
J=E
t:av=int32(*_i8(a,uint32(r)))
*_i32(a,uint32(s))=av
K=1
L=J-K
if L!=0{r=r+K
s=s+4
J=L
goto t
}
d: *_i32(a,uint32(l0)+uint32(_consts[77]))=l
Fn14485(m,l0,2,b,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
N= *_i32(a,uint32(l0)+uint32(_consts[77]))
ax=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if ax==0{g=0
goto u
}
ay=Fn37997(m,9357597)
a=m.M
g=ay+1
u:k=N+g
t= *_i32(a,uint32(l0)+uint32(_consts[80]))
if uint32(k)<uint32(t){goto e
}
if t!=0{goto v
}
O=256
w:h=O
x:if uint32(h)<=uint32(k){h=h<<1
goto x
}
P= *_i32(a,uint32(l0)+uint32(_consts[87]))
az= *_i32(a,uint32(l0)+uint32(_consts[81]))
aA= *_i32(a,uint32(P))
aB= *_i32(a,uint32(aA)+4)
u=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,P,az,h<<2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if u==0{goto e
}
Q= *_i32(a,uint32(l0)+uint32(_consts[80]))
R=(h-Q)<<2
if R!=0{goto y
}
z: *_i32(a,uint32(l0)+uint32(_consts[81]))=u
*_i32(a,uint32(l0)+uint32(_consts[80]))=h
e:if g==0{goto f
}
S=g&3
T=N<<2
U= *_i32(a,uint32(l0)+uint32(_consts[81]))
V=0
if 4<=uint32(g){goto A
}
w=V
B:x=w+9357596
y=U+(w<<2+T)
X=S
C:aH=int32(*_i8(a,uint32(x)))
*_i32(a,uint32(y))=aH
Y=1
Z=X-Y
if Z!=0{x=x+Y
y=y+4
X=Z
goto C
}
f: *_i32(a,uint32(l0)+uint32(_consts[77]))=k
if k==0{goto g
}
Fn14482(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+420)
if aJ==2{goto g
}
aK= *_i32(a,uint32(l0)+uint32(_consts[85]))
Fn14471(m,10,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+uint32(_consts[86]))
*_i32(a,uint32(l0)+uint32(_consts[86]))=aM+1
g:aN= *_i32(a,uint32(l0)+uint32(_consts[78]))
if b!=aN{goto D
}
E:aO=Fn14597(m,l0,93,ai)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
return
h:b=l1
goto i
a:return
j: *_i32(a,uint32(l0)+uint32(_consts[78]))=b
goto k
m:A=n
goto n
p:base.MemoryFill(m,o+C<<2,int32(0),D)
goto q
r:e=H
f=F+G
F:ar=int32(*_i8(a,uint32(e)+uint32(_consts[82])))
*_i32(a,uint32(f+12))=ar
as=int32(*_i8(a,uint32(e)+uint32(_consts[83])))
*_i32(a,uint32(f+8))=as
I=4
at=int32(*_i8(a,uint32(e)+uint32(_consts[84])))
*_i32(a,uint32(f+I))=at
au=int32(*_i8(a,uint32(e)+uint32(_consts[79])))
*_i32(a,uint32(f))=au
p=e+I
if c&-4!=p{e=p
f=f+16
goto F
}
if E==0{goto d
}
q=p
goto s
v:O=t
goto w
y:base.MemoryFill(m,u+Q<<2,int32(0),R)
goto z
A:i=V
j=T+U
G:aD=int32(*_i8(a,uint32(i)+uint32(_consts[89])))
*_i32(a,uint32(j+12))=aD
aE=int32(*_i8(a,uint32(i)+uint32(_consts[90])))
*_i32(a,uint32(j+8))=aE
W=4
aF=int32(*_i8(a,uint32(i)+uint32(_consts[91])))
*_i32(a,uint32(j+W))=aF
aG=int32(*_i8(a,uint32(i)+uint32(_consts[88])))
*_i32(a,uint32(j))=aG
v=i+W
if g&-4!=v{i=v
j=j+16
goto G
}
if S==0{goto f
}
w=v
goto B
D: *_i32(a,uint32(l0)+uint32(_consts[78]))=b
goto E
}
func Fn14633(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,aK,aL,aM,g,e,aN,aO,X,F,Y,G,H,I,Z,J int32
var K,aa,ab,L,ac,ad,ae,af,N,ag,ah,y,l,f,j,n int32
var aP,O,aQ,aR,o,p,P,b,aS,aT,d,Q,c,ai,aU,aj int32
var aV,q,R,aW,ak,aX,S,al,am,aY,aZ,r,a0,an,ao,k int32
var h,ap,T,aq,a1,a2,ar,a3,a4,s,z,as,at,a5,au,a6 int32
var a7,a8,a9,av,ba,aw,bb,bc,ax,U,A,bd,be,bf,t,V int32
var ay,az,aA,aB,aC,aD,W,u,i,B,v,aE,bg,C,bh,aF int32
var aG,w,x,aH,bi,aI,D,aJ,bj,bk,bl int32
_=bh
E=0
aK=m.G0
aL=m.G4
if aK-aL<65536{goto q
}
aM=m.G0
g=aM-32
m.G0=g
if l2!=0{goto r
}
s:Fn14611(m,l0,l1,l2,598)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
g:m.G0=g+32
return
q:base.Wasm_trap_unreachable()
for{}
t:aO=9360642
X=11
if e==0{goto u
}
F=int32(*_u8(a,uint32(e)))
Y=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if F==Y{goto v
}
ac=X
ad=Y
ae=F
w:if ac==0{goto x
}
if base.I32_extend8_s(ad)<base.I32_extend8_s(ae){goto y
}
af= -1
z:N=af
h:y=N
i:l=e
f=E
j=E
j:n=int32(*_u8(a,uint32(l)))
if n!=92{goto A
}
O=j+1
aQ= *_i32(a,uint32(l0)+180)
if aQ==0{o=f
p=O
goto c
}
if y==0{o=f
p=O
goto c
}
aR=47
*_u8(a,uint32(l))=uint8(aR)
l=l+1
j=O
goto j
r:e= *_i32(a,uint32(l2)+24)
if e!=0{goto t
}
goto s
b:return
u:if e!=0{goto B
}
ag= -1
C:if e!=aO{goto D
}
ah=0
E:y=ah
goto i
v:G=e+1
H=9360643
I=X
Z=F
F:J=0
if Z==J{N=J
goto h
}
if I==0{N=J
goto h
}
K=1
aa=I-K
ab=int32(*_u8(a,uint32(H)))
L=int32(*_u8(a,uint32(G)))
if ab==L{G=G+K
H=H+K
I=aa
Z=L
goto F
}
ac=aa
ad=ab
ae=L
goto w
x:y=0
goto i
y:af=1
goto z
B:ag=1
goto C
D:ah=ag
goto E
k:aV= *_i32(a,uint32(l0)+188)
if aV==0{goto l
}
if f==0{goto l
}
q= *_i32(a,uint32(l2)+24)
R=0
if q==R{S=R
goto m
}
aW=int32(*_u8(a,uint32(q)))
if aW==0{S=R
goto m
}
ak=1
aX=Fn37997(m,q+ak)
a=m.M
S=aX+ak
m:al= *_i32(a,uint32(l0)+uint32(_consts[93]))
am=1
aY= *_i32(a,uint32(al))
aZ= *_i32(a,uint32(aY))
r=m.T0[aZ].(func(*base.Module,int32,int32)int32)(m,al,S+f<<(uint(am)%32)+am)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
an=0
ao=int32(*_u8(a,uint32(q)))
if ao!=0{goto G
}
at=an
H:a5=0
*_u8(a,uint32(at+r))=uint8(a5)
au= *_i32(a,uint32(l0)+uint32(_consts[93]))
a6= *_i32(a,uint32(l2)+24)
a7= *_i32(a,uint32(au))
a8= *_i32(a,uint32(a7)+8)
m.T0[a8].(func(*base.Module,int32,int32))(m,au,a6)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
*_i32(a,uint32(l2)+24)=r
l:if j!=0{goto I
}
J:if f!=0{goto K
}
L:if aj!=0{goto g
}
Fn14611(m,l0,l1,l2,580)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
goto g
M:P=e
b=E
N:aS=Fn14453(m,P,g+28)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
d= *_i32(a,uint32(g)+28)
if uint32(d&-33-65)<26{c=b
goto a
}
if uint32(d&-458754-524288)<65534{c=b
goto a
}
if uint32(d&-196610-262144)<65534{c=b
goto a
}
if uint32(d&-65538-131072)<65534{c=b
goto a
}
if uint32(d-65536)<65534{c=b
goto a
}
if uint32(d-65008)<512{c=b
goto a
}
if uint32(d-57344)<7632{c=b
goto a
}
if uint32(d-160)<55136{c=b
goto a
}
if d==126{c=b
goto a
}
if d==95{c=b
goto a
}
if d==64{c=b
goto a
}
Q=d& -3
if Q==61{c=b
goto a
}
if d&-2==58{c=b
goto a
}
if uint32(d-39)<9{c=b
goto a
}
if Q==36{c=b
goto a
}
if Q==33{c=b
goto a
}
if d==37{c=b
goto a
}
if uint32(d-48)<=9{c=b
goto a
}
c=b+base.B2i32(uint32(d-1114110)<4294901762)
a:ai=P+aS+1
aU=int32(*_u8(a,uint32(ai)))
if aU!=0{P=ai
b=c
goto N
}
aj=base.B2i32(c==0)
goto k
c:l=l+1
f=o
j=p
goto j
O:if 162<=uint32((n-127)&255){goto P
}
Q:o=f+1
p=j
goto c
A:if n!=0{goto O
}
aP=int32(*_u8(a,uint32(e)))
if aP!=0{goto M
}
aj=1
goto k
P:if 63<uint32(n){o=f
p=j
goto c
}
if int64(1)<<(uint(base.I64_extend_i32_u(n))%64)&5764607523034234881==0{o=f
p=j
goto c
}
goto Q
G:k=ao
h=an
ap=0
T=q+1
R:if 162<=uint32((k-127)&255){goto S
}
if k&255!=32{goto n
}
aq=0
if ap==aq{s=h
z=aq
goto d
}
*_i32(a,uint32(g))=32
a1=Fn37959(m,h+r,9176509,g)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
s=a1+h
z=1
d:as=int32(*_u8(a,uint32(T)))
if as!=0{k=as
h=s
ap=z
T=T+1
goto R
}
at=s
goto H
n: *_i32(a,uint32(g)+16)=k&255
a3=Fn37959(m,h+r,9176509,g+16)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
s=a3+h
z=1
goto d
o: *_u8(a,uint32(h+r))=uint8(k)
ar=1
s=h+ar
z=ar
goto d
S:if 63<uint32(k&255){goto o
}
if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&5764607523034234881==0{goto o
}
goto n
I:if y!=0{goto T
}
av=553
U:ba= *_i32(a,uint32(l0)+180)
if ba!=0{goto V
}
aw=553
W:Fn14611(m,l0,l1,l2,aw)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
goto J
T:av=576
goto U
V:aw=av
goto W
K:bc= *_i32(a,uint32(l0)+188)
if bc!=0{goto X
}
ax= *_i32(a,uint32(l0)+128)
U= *_i32(a,uint32(l0)+68)
A= *_i32(a,uint32(U)+36)
bd= *_i32(a,uint32(l0)+472)
if bd!=0{goto p
}
be= *_i32(a,uint32(U)+28)
if be!=0{goto p
}
t=0
Y:V=0
ay=base.B2i32(A&8188!=V)|base.B2i32(uint32(ax-3)<2)
if ay!=0{goto Z
}
az=base.B2i32(ax&-3==V)
aa:if A==0{goto ab
}
if base.B2i32(A!=393216)|t!=0{goto ac
}
aI=131072
ad:D=aI
e:if D&393216!=0{goto ae
}
aJ=581
af:Fn14611(m,l0,l1,l2,aJ)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
ae:bk= *_i32(a,uint32(l0)+uint32(_consts[94]))
*_i32(a,uint32(l0)+uint32(_consts[94]))=bk|32
goto L
X:aJ=572
goto af
p:bf= *_i32(a,uint32(l0)+204)
t=base.B2i32(bf==0)
goto Y
Z:az=V
goto aa
ab:aA=131072
if t!=0{goto ag
}
aB=aA
ah:if A!=0{goto ai
}
aC=aB
aj:D=aC
goto e
ag:aB=262144
goto ah
ai:aC=aA
goto aj
ac:aD= *_i32(a,uint32(U)+32)
if az&t==0{goto ak
}
if aD&393216==262144{D=262144
goto e
}
ak:W=0
u=W
i=W
B=24027152
v=W
al:if int32(1)<<(uint(u)%32)&659455!=0{goto am
}
aE=0
an:if aE!=0{w=i
x=v
goto f
}
if ay&base.B2i32(uint32(u-17)<4294967285)!=0{w=i
x=v
goto f
}
bg= *_i32(a,uint32(B+4))
if bg&aD==0{w=i
x=v
goto f
}
C= *_i32(a,uint32(B))
bh=base.B2i32(uint32(i-1)<uint32(C))
if uint32(i-1)<uint32(C){goto ao
}
aF=u
ap:if uint32(i-1)<uint32(C){goto aq
}
aG=C
ar:w=aG
x=aF
f:aH=u+1
if aH!=19{u=aH
i=w
B=B+28
v=x
goto al
}
if w==0{goto as
}
bi= *_i32(a,uint32(x*28)+uint32(_consts[95]))
aI=bi
goto ad
am:aE=t
goto an
ao:aF=v
goto ap
aq:aG=i
goto ar
as:D=0
goto e
}
func Fn14856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Y,L,w,b,bd,Z,aa,be,N,bf,ab,bg,ac,ad,d,ae int32
var C,af,bh,ag,g,ah,bi,ai,bj,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,h,i,D,O,av,bk,bl,aw,ax,E,ay int32
var P,az,aA,aB,j,x,bm,bn,aC,k,Q,bo,bp,aD,l,n int32
var F,aE,e,o,bq,br,aF,aG,G,R,aH,S,bs,aI,aJ,aK int32
var aL,bt,c,y,T,H,U,bu,z,aM,I,aN,aO,aP,p,aQ int32
var aR,aS,aT,aU,A,q,bv,bw,aV,V,r,bx,by,aW,f,J int32
var aX,aY,aZ,a0,a1,s,a2,a3,a4,a5,a6,B,t,bz,bA,a7 int32
var W,u,bB,bC,a8,X,a9,K,v,ba,bb,bc int32
Y= *_i32(a,uint32(l0)+188)
L= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+4)
b=l1-w
bd= *_i32(a,uint32(l0)+184)
Z=int32(1)<<(uint(bd)%32)
if uint32(Z)<uint32(b-L){goto m
}
aa=L
n:be= *_i32(a,uint32(l0)+24)
if be!=0{goto o
}
N=aa
p:bf= *_i32(a,uint32(l0)+192)
ab=32-bf
bg= *_i32(a,uint32(l0)+196)
ac= *_i32(a,uint32(l0)+12)
ad= *_i32(a,uint32(l0)+92)
d= *_i32(a,uint32(l0)+180)
ae= *_i32(a,uint32(l0)+100)
C= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(C){goto d
}
af= -1
bh= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(C){goto q
}
ag=b
r:g=C
s:ah=2
bi= *_i32(a,uint32(g+w))
ai=ad+int32(uint32(bi*-1640531535)>>(uint(ab)%32))<<(uint(ah)%32)
bj= *_i32(a,uint32(ai))
*_i32(a,uint32(ae+g&int32(int64(af<<(uint(Y)%32))^int64(af))<<(uint(ah)%32)))=bj
*_i32(a,uint32(ai))=g
if bh!=0{goto d
}
if g!=ag-1{g=g+1
goto s
}
d:aj=int32(1)<<(uint(bg)%32)
*_i32(a,uint32(l0)+28)=b
ak=3
al= *_i32(a,uint32(l1))
am=al* -1640531535
an= *_i32(a,uint32(ad+int32(uint32(am)>>(uint(ab)%32))<<2))
if uint32(an)<uint32(N){e=ak
o=aj
goto a
}
ao=int32(1)<<(uint(Y)%32)
ap=b-ao
if uint32(ap)<=uint32(b){goto t
}
aq=0
u:ar=1
as=4
at=3
au=l2-at
h=ak
i=an
D=aj
v:O=i+w
av=3
bk= *_i32(a,uint32(O+h-av))
bl= *_i32(a,uint32(l1+h-av))
if bk!=bl{n=h
goto b
}
if uint32(au)<=uint32(l1){goto w
}
aw= *_i32(a,uint32(O))
ax= *_i32(a,uint32(l1))
if aw==ax{goto x
}
l=int32(uint32(base.I32_ctz(aw^ax))>>3)
e:if uint32(l)<=uint32(h){n=h
goto b
}
*_i32(a,uint32(l3))=b+at-i
if l1+l!=l2{n=l
goto b
}
e=l
o=D
a:if o==0{goto y
}
bq= *_i32(a,uint32(d)+92)
br= *_i32(a,uint32(d)+192)
aF= *_i32(a,uint32(bq+int32(uint32(am)>>(uint(32-br)%32))<<2))
aG= *_i32(a,uint32(d)+12)
if uint32(aF)<uint32(aG){goto z
}
G=w+ac
R= *_i32(a,uint32(d))
aH= *_i32(a,uint32(d)+4)
S=R-aH
bs= *_i32(a,uint32(d)+188)
aI=int32(1)<<(uint(bs)%32)
aJ=S-aI
if uint32(aJ)<=uint32(S){goto A
}
aK=0
B:aL=1
bt= *_i32(a,uint32(d)+100)
c=l1+4
y=aF
T=o-aL
H=e
C:U=y+aH
bu= *_i32(a,uint32(U))
if bu!=al{v=H
goto f
}
z=U+4
aM=c+(R-z)
if uint32(aM)<uint32(l2){goto D
}
I=l2
E:aN=I-3
if uint32(c)<uint32(aN){goto F
}
A=z
q=c
G:if uint32(I-1)<=uint32(q){V=A
r=q
goto g
}
bv=int32(*_u16(a,uint32(A)))
bw=int32(*_u16(a,uint32(q)))
if bv!=bw{V=A
r=q
goto g
}
aV=2
V=A+aV
r=q+aV
g:if uint32(r)<uint32(I){goto H
}
aW=r
I:f=aW-c
h:if R==f+z{goto J
}
a9=f
K:K=a9+4
if uint32(K)<=uint32(H){v=H
goto f
}
*_i32(a,uint32(l3))=S+b+3-(y+ac)
if l1+K==l2{bb=K
goto L
}
v=K
f:if uint32(y)<=uint32(aK){goto M
}
if T==0{goto N
}
ba= *_i32(a,uint32(bt+y&(aI-aL)<<2))
if uint32(aG)<=uint32(ba){y=ba
T=T-1
H=v
goto C
}
bb=v
L:return bb
m:aa=b-Z
goto n
o:N=L
goto p
q:ag=C
goto r
t:aq=ap
goto u
O:e=n
o=F
goto a
b:if uint32(i)<=uint32(aq){e=n
o=D
goto a
}
F=D-1
if F==0{e=n
o=F
goto a
}
aE= *_i32(a,uint32(ae+i&(ao-ar)<<2))
if uint32(N)<=uint32(aE){h=n
i=aE
D=F
goto v
}
goto O
i:if uint32(l2-ar)<=uint32(j){k=j
Q=x
goto j
}
bm=int32(*_u16(a,uint32(x)))
bn=int32(*_u16(a,uint32(j)))
if bm!=bn{k=j
Q=x
goto j
}
aC=2
k=j+aC
Q=x+aC
j:if uint32(k)<uint32(l2){goto P
}
aD=k
Q:l=aD-l1
goto e
w:j=l1
x=O
goto i
x:E=0
R:ay=i+(w+as)+E
P=E+(l1+as)
if uint32(au)<=uint32(P){j=P
x=ay
goto i
}
az=E+4
aA= *_i32(a,uint32(ay))
aB= *_i32(a,uint32(P))
if aA==aB{E=az
goto R
}
l=int32(uint32(base.I32_ctz(aB^aA))>>3)+az
goto e
P:bo=int32(*_u8(a,uint32(Q)))
bp=int32(*_u8(a,uint32(k)))
aD=k+base.B2i32(bo==bp)
goto Q
y:return e
z:return e
A:aK=aJ
goto B
S:f=int32(uint32(base.I32_ctz(aO^aP))>>3)
goto h
D:I=aM
goto E
F:aO= *_i32(a,uint32(z))
aP= *_i32(a,uint32(c))
if aO!=aP{goto S
}
bc=8
p=0
T:aQ=p+(l1+bc)
if uint32(aN)<=uint32(aQ){goto U
}
aR=p+4
aS= *_i32(a,uint32(p+(U+bc)))
aT= *_i32(a,uint32(aQ))
if aS==aT{p=aR
goto T
}
f=int32(uint32(base.I32_ctz(aT^aS))>>3)+aR
goto h
U:aU=4
A=z+p+aU
q=c+p+aU
goto G
H:bx=int32(*_u8(a,uint32(V)))
by=int32(*_u8(a,uint32(r)))
aW=r+base.B2i32(bx==by)
goto I
J:J=c+f
aX=l2-3
if uint32(aX)<=uint32(J){goto V
}
aY= *_i32(a,uint32(G))
aZ= *_i32(a,uint32(J))
if aY!=aZ{goto W
}
a0=4
a1=c+f
s=0
X:a2=a1+a0+s
if uint32(aX)<=uint32(a2){goto Y
}
a3=s+4
a4= *_i32(a,uint32(s+(G+a0)))
a5= *_i32(a,uint32(a2))
if a4==a5{s=a3
goto X
}
X=int32(uint32(base.I32_ctz(a4^a5))>>3)+a3
k:a9=X+f
goto K
W:X=int32(uint32(base.I32_ctz(aY^aZ))>>3)
goto k
c:if uint32(u)<uint32(l2){goto Z
}
a8=u
aa:X=a8-J
goto k
l:if uint32(l2-1)<=uint32(t){W=B
u=t
goto c
}
bz=int32(*_u16(a,uint32(B)))
bA=int32(*_u16(a,uint32(t)))
if bz!=bA{W=B
u=t
goto c
}
a7=2
W=B+a7
u=t+a7
goto c
V:B=G
t=J
goto l
Y:a6=4
B=G+s+a6
t=a1+s+a6
goto l
Z:bB=int32(*_u8(a,uint32(W)))
bC=int32(*_u8(a,uint32(u)))
a8=u+base.B2i32(bB==bC)
goto aa
M:return v
N:return v
}
func Fn15673(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,g,t,u,v,w,x,y,z,A,B,C,D,E,F int32
var G,d,H,I,b,h,i,J,K,L,N,O,P,Q,j,R int32
var S,T,U,V,W,X,c,e,k,Y,Z,aa,ab,ac,l,n int32
var ad,ae,af,ag,ah,o,ai,aj,ak,f,al,am,an,p,q,ao int32
var ap,aq,ar,as int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=r,t,v,y,A,D,F,H,J,L,P,T,W,aa,ae,ai
_,_,_=al,ap,ar
r=Fn15539(m,l0,10,9607875)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g= *_i32(a,uint32(l1)+48)
if g!=0{goto h
}
i:x= *_i32(a,uint32(l1)+8)
y=Fn15573(m,l0,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn15539(m,l0,1,9718121)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l1)+36)
switch C-1{case 0:goto j
case 1:goto k
case 2,3:goto l
default:}
b:ar=Fn15539(m,l0,2,9791110)
a=m.M
as=m.ExcPending
if as==0{return
}
a:return
h:t=Fn15573(m,l0,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn15539(m,l0,1,9362624)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto i
l:d= *_i32(a,uint32(l1)+40)
if d==0{goto b
}
H=Fn15539(m,l0,1,9560759)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=d
m:if b==0{goto b
}
h= *_i32(a,uint32(b))
switch h-1{case 0:goto n
case 1:goto o
case 2,3:goto p
default:}
d:c=b
q:if c==d{f=c
goto e
}
e= *_i32(a,uint32(c)+20)
if e==0{goto b
}
k= *_i32(a,uint32(c))
if 1<uint32(k-3){goto f
}
Y= *_i32(a,uint32(e))
if Y==k{goto r
}
s:aa=Fn15539(m,l0,1,9560404)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:ac= *_i32(a,uint32(c)+4)
l=2
n=ac-l
if uint32(n)<=uint32(l){goto t
}
u:ag= *_i32(a,uint32(e)+12)
if c!=ag{c=e
goto q
}
ah= *_i32(a,uint32(e))
switch ah-3{case 0:o=9716808
goto g
case 1:goto v
default:}
w:ak= *_i32(a,uint32(e)+16)
f=ak
e:if f!=d{b=f
goto m
}
al=Fn15539(m,l0,1,9560404)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(d)+4)
p=2
q=an-p
if uint32(p)<uint32(q){goto b
}
ao= *_i32(a,uint32(q<<2)+uint32(_consts[96]))
ap=Fn15539(m,l0,1,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
k:F=Fn15539(m,l0,3,9168895)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
j:D=Fn15539(m,l0,5,9166909)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
n:W=Fn15539(m,l0,7,9328524)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto d
p:if b==d{goto c
}
j= *_i32(a,uint32(b)+20)
if j==0{goto c
}
R= *_i32(a,uint32(j))
if R==h{goto x
}
y:T=Fn15539(m,l0,1,9560759)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c:V= *_i32(a,uint32(b)+12)
f=V
goto e
o:i= *_i32(a,uint32(b)+24)
if i!=0{goto z
}
A:O= *_i32(a,uint32(b)+8)
P=Fn15573(m,l0,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
z:J=Fn15573(m,l0,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn15539(m,l0,1,9362624)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto A
x:S= *_i32(a,uint32(b)+4)
if S==1{goto c
}
goto y
r:Z= *_i32(a,uint32(c)+4)
if Z==1{goto f
}
goto s
t:ad= *_i32(a,uint32(n<<2)+uint32(_consts[96]))
ae=Fn15539(m,l0,1,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto u
g:ai=Fn15539(m,l0,3,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto w
v:o=9603494
goto g
}
func Fn15703(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,o,I,b,J,K,L,N,p,O,f,q,c,r int32
var g,s,h,P,t,u,k,v,w,Q,x,R,S,T,l,U int32
var d,y,i,z,j,V,A,B,n,C,W,D,X,Y,e,E int32
var Z,aa,ab,ac int32
F=m.G0
G=m.G4
if F-G<65536{goto i
}
H=m.G0
m.G0=H-32
o= *_i32(a,uint32(l0)+20)
if o!=0{goto j
}
b=0
k:J= *(*int32)(unsafe.Add(a,_consts[97]))
if J==0{goto c
}
K= *(*int32)(unsafe.Add(a,_consts[98]))
if K==0{goto c
}
L= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[L].(func(*base.Module,int32))(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:p= *_i32(a,uint32(l1)+12)
if p!=0{goto l
}
m:f= *_i32(a,uint32(l1)+48)
if f!=0{goto n
}
d= *_i32(a,uint32(l1)+8)
if d==0{goto b
}
if b!=0{goto o
}
D=d
p:X= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[X].(func(*base.Module,int32))(m,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:e= *_i32(a,uint32(l0)+20)
if e==0{goto d
}
E= *_i32(a,uint32(e)+376)
if 99<E{goto d
}
Z= *_i32(a,uint32(e)+380)
*_i32(a,uint32(l1)+24)=Z
*_i32(a,uint32(e)+380)=l1
*_i32(a,uint32(e)+376)=E+1
e:ac=m.G0
m.G0=ac+32
return
i:base.Wasm_trap_unreachable()
for{}
j:I= *_i32(a,uint32(o)+296)
b=I
goto k
a:return
l:Fn15704(m,l0,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto m
n:q=0
*_i32(a,uint32(f)+8)=q
c= *_i32(a,uint32(f)+12)
if c==q{l=f
goto f
}
if b!=0{goto q
}
x=c
r:R= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[R].(func(*base.Module,int32))(m,x)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l1)+48)
l=T
f:U= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l)+12)=U
*_i32(a,uint32(l1)+8)=0
goto b
q:r= -1
if c==0{k=r
goto g
}
g=b
s:if g==0{k=r
goto g
}
s= *_i32(a,uint32(g)+16)
if s!=0{goto t
}
u:u= *_i32(a,uint32(g)+20)
if u!=0{g=u
goto s
}
k=0
g:v=k
v:w= *_i32(a,uint32(l1)+48)
if v!=0{l=w
goto f
}
Q= *_i32(a,uint32(w)+12)
x=Q
goto r
t:h=s
w:if uint32(c)<uint32(h+20){goto x
}
P= *_i32(a,uint32(h)+4)
if!(uint32(P)<uint32(c)){v=1
goto v
}
x:t= *_i32(a,uint32(h))
if t!=0{h=t
goto w
}
goto u
o:y= -1
if d==0{n=y
goto h
}
i=b
y:if i==0{n=y
goto h
}
z= *_i32(a,uint32(i)+16)
if z!=0{goto z
}
A:B= *_i32(a,uint32(i)+20)
if B!=0{i=B
goto y
}
n=0
h:C=n
B:if C!=0{goto b
}
W= *_i32(a,uint32(l1)+8)
D=W
goto p
z:j=z
C:if uint32(d)<uint32(j+20){goto D
}
V= *_i32(a,uint32(j)+4)
if!(uint32(V)<uint32(d)){C=1
goto B
}
D:A= *_i32(a,uint32(j))
if A!=0{j=A
goto C
}
goto A
d:aa= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[aa].(func(*base.Module,int32))(m,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
goto e
}
func Fn15704(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,S,f,T,U,b,g,w,o,V,p,x,W,X,Y,Z int32
var y,z,q,A,aa,d,B,C,r,D,j,E,k,ab,F,G int32
var s,H,ac,I,ad,ae,af,ag,c,J,ah,ai,e,h,K,l int32
var L,n,aj,N,O,t,P,ak,Q,al,am,an,u,i,R,ao int32
var ap,aq,ar int32
v= *_i32(a,uint32(l0)+20)
if v!=0{goto o
}
f=0
p:T= *_i32(a,uint32(l1)+4)
switch T-9{case 0,4:goto q
default:case 9:goto r
}
b=l1
g=0
b:w= *_i32(a,uint32(b)+4)
switch w-5{case 0,9:goto c
default:}
o= *_i32(a,uint32(b)+12)
if o==0{goto c
}
V= *_i32(a,uint32(o)+20)
if V!=b{goto c
}
b=o
g=g+1
goto b
o:S= *_i32(a,uint32(v)+296)
f=S
goto p
d:return
r:Fn15356(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
q:Fn15366(m,l1)
a=m.M
U=m.ExcPending
if U==0{return
}
a:return
c:p= *_i32(a,uint32(b)+20)
x= *_i32(a,uint32(b)+24)
if w==14{goto g
}
W= *(*int32)(unsafe.Add(a,_consts[97]))
if W==0{goto h
}
X= *(*int32)(unsafe.Add(a,_consts[98]))
if X==0{goto h
}
Y= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[Y].(func(*base.Module,int32))(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h:y= *_i32(a,uint32(b)+4)
if 20<uint32(y){goto e
}
if int32(1)<<(uint(y)%32)&1572866==0{goto e
}
z= *_i32(a,uint32(b)+44)
if z==0{goto e
}
q=z
s:A= *_i32(a,uint32(q)+24)
Fn15703(m,l0,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if A!=0{q=A
goto s
}
e:d= *_i32(a,uint32(b)+40)
if d==b+44{goto i
}
B= *_i32(a,uint32(b)+4)
C=1
r=B-C
if base.B2i32(uint32(r)<=19)&(int32(base.Ui32(int32(786449))>>(uint(r)%32))&C)!=0{goto t
}
if d==0{c=B
goto j
}
if f!=0{goto u
}
I=d
v:ad= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[ad].(func(*base.Module,int32))(m,I)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
i:af= *_i32(a,uint32(b)+4)
c=af
j:if 20<uint32(c){e=c
goto f
}
if int32(1)<<(uint(c)%32)&1572866==0{e=c
goto f
}
J= *_i32(a,uint32(b)+48)
if J==0{e=c
goto f
}
Fn15356(m,J)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+4)
e=ai
f:switch e-3{case 0,5:u=e
goto k
default:}
h= *_i32(a,uint32(b)+8)
if h==0{u=e
goto k
}
if f!=0{goto w
}
Q=h
x:al= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[al].(func(*base.Module,int32))(m,Q)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
y:an= *_i32(a,uint32(b)+4)
u=an
k:switch u-1{case 0,2:goto z
default:}
l:ap= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[ap].(func(*base.Module,int32))(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
g:if x!=0{b=x
goto b
}
if g==0{goto d
}
if p==0{goto d
}
*_i32(a,uint32(p)+12)=0
b=p
g=g-1
goto b
t:ag=int32(*_u8(a,uint32(r)+uint32(_consts[100])))
c=ag
goto j
u:D= -1
if d==0{s=D
goto m
}
j=f
A:if j==0{s=D
goto m
}
E= *_i32(a,uint32(j)+16)
if E!=0{goto B
}
C:G= *_i32(a,uint32(j)+20)
if G!=0{j=G
goto A
}
s=0
m:H=s
D:if H!=0{goto i
}
ac= *_i32(a,uint32(b)+40)
I=ac
goto v
B:k=E
E:if uint32(d)<uint32(k+20){goto F
}
ab= *_i32(a,uint32(k)+4)
if!(uint32(ab)<uint32(d)){H=1
goto D
}
F:F= *_i32(a,uint32(k))
if F!=0{k=F
goto E
}
goto C
w:K= -1
if h==0{t=K
goto n
}
l=f
G:if l==0{t=K
goto n
}
L= *_i32(a,uint32(l)+16)
if L!=0{goto H
}
I:O= *_i32(a,uint32(l)+20)
if O!=0{l=O
goto G
}
t=0
n:P=t
J:if P!=0{goto y
}
ak= *_i32(a,uint32(b)+8)
Q=ak
goto x
H:n=L
K:if uint32(h)<uint32(n+20){goto L
}
aj= *_i32(a,uint32(n)+4)
if!(uint32(aj)<uint32(h)){P=1
goto J
}
L:N= *_i32(a,uint32(n))
if N!=0{n=N
goto K
}
goto I
z:i= *_i32(a,uint32(l0)+20)
if i==0{goto l
}
R= *_i32(a,uint32(i)+368)
if 99<R{goto l
}
ao= *_i32(a,uint32(i)+372)
*_i32(a,uint32(b)+24)=ao
*_i32(a,uint32(i)+372)=b
*_i32(a,uint32(i)+368)=R+1
goto g
}
func Fn15936(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,ad,ae,af,g,v,w,ag,x,k,y,ah,b,ai,aj,z int32
var A,ak,B,C,al,am,D,E,an,ao,ap,F,G,aq,ar,as int32
var H,I,at,au,J,K,av,aw,L,N,ax,ay,az,aA,aB,aC int32
var l,aD,aE,O,h,aF,aG,aH,aI,e,d,P,aJ,n,aK,aL int32
var aM,aN,aO,o,aP,Q,aQ,R,i,aR,aS,aT,S,aU,aV,p int32
var T,f,aW,q,r,aX,U,V,c,W,aY,aZ,X,a0,Y,a1 int32
var a2,Z,aa,a3,ab,s,t,a4,a5,a6,ac,j int32
u=0
ad=m.G0
ae=m.G4
if ad-ae<65536{goto m
}
af=m.G0
g=af-16
m.G0=g
if l1==0{goto n
}
v= *_i32(a,uint32(l1)+4)
if v&2!=0{goto g
}
*_i32(a,uint32(l1)+4)=v|2
w= *_i32(a,uint32(l1)+44)
ag= *_i32(a,uint32(w)+4)
if 0<ag{goto o
}
p:ab= *_i32(a,uint32(l1)+24)
if ab==0{goto g
}
s=ab
q:t= *_i32(a,uint32(s)+12)
if t==0{goto h
}
a4=int32(*_u8(a,uint32(t)+4))
if a4&2!=0{goto h
}
a5=Fn15936(m,l0,t)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
if a5== -1{j= -1
goto f
}
h:ac= *_i32(a,uint32(s))
if ac!=0{s=ac
goto q
}
g:j=0
f:m.G0=g+16
return j
m:base.Wasm_trap_unreachable()
for{}
n:j= -1
goto f
o:x=w
k=u
y=u
r:ah= *_i32(a,uint32(x))
b= *_i32(a,uint32(ah+k))
ai= *_i32(a,uint32(b))
switch ai-4{case 0,1:goto s
default:case 10:goto t
case 11:goto u
case 12:goto v
case 13:goto w
case 14:goto x
case 18,19,20:goto y
}
az=Fn15578(m,9716496)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
aB=Fn15592(m,az,8918323)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
l=Fn15592(m,aB,9822789)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
aE= *_i32(a,uint32(l0))
switch aE-1{case 0:goto z
case 1:O=1818
goto i
default:}
A:if l==0{goto d
}
aG= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[aG].(func(*base.Module,int32))(m,l)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
d:Z=y+1
aa= *_i32(a,uint32(l1)+44)
a3= *_i32(a,uint32(aa)+4)
if Z<a3{x=aa
k=k+4
y=Z
goto r
}
goto p
j:aU=Fn15172(m,S,e,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU==0{goto d
}
p=0
*_i32(a,uint32(g)+12)=p
T= *_i32(a,uint32(b))
switch T-2{case 0,19,20,21,22:goto B
case 1,7,8,9,10,11,16,17,18:q=p
goto k
case 2,3,12:f=36
goto e
case 4,5,6:goto C
case 13:goto D
case 14:goto E
case 15,23:goto F
case 24:goto G
default:}
if T!=2000{q=p
goto k
}
G:f=20
e:aW= *_i32(a,uint32(b+f))
q=aW
k:r= *_i32(a,uint32(b))
if r==1{goto H
}
switch r-1{case 0,3:V=8718872
goto I
case 1:goto J
case 2,8,9,10,11,12,18,19,20:goto K
case 4:goto L
case 5:goto M
case 6:goto N
case 7:goto O
case 13:goto P
case 14:goto Q
case 15:goto R
case 16:goto S
case 17:goto T
case 21:goto U
case 22:goto V
case 23:goto W
case 24:goto X
case 25:goto Y
default:}
switch r-2000{case 0:goto Z
case 1:goto aa
default:}
K:V=8486425
I:c=V
a:W=c
ab:aY=Fn15945(m,g+12,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
X=0
Fn15893(m,l0,1761,q,b,8456005,W,aY,X,X)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
Y= *_i32(a,uint32(g)+12)
if Y==0{goto d
}
a1= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[a1].(func(*base.Module,int32))(m,Y)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
goto d
c:P= *_i32(a,uint32(d))
if P!=0{S=P
goto j
}
aJ= *_i32(a,uint32(l0)+80)
n=Fn15164(m,10,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(d))=n
if n!=0{S=n
goto j
}
aL=Fn15578(m,9716496)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
aN=Fn15592(m,aL,8951758)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
o=Fn15592(m,aN,9822789)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
Q= -1
aQ= *_i32(a,uint32(l0))
switch aQ-1{case 0:goto ac
case 1:R=1818
goto l
default:}
ad:if o==0{j=Q
goto f
}
aS= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[aS].(func(*base.Module,int32))(m,o)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
j=Q
goto f
ae:aI= *_i32(a,uint32(z)+52)
e=A
d=aI+28
goto c
x:L= *_i32(a,uint32(l1)+52)
N= *_i32(a,uint32(b)+4)
ax= *_i32(a,uint32(l1))
if uint32(ax)<=1{e=N
d=L+44
goto c
}
ay= *_i32(a,uint32(L)+52)
e=N
d=ay+44
goto c
y:J= *_i32(a,uint32(l1)+52)
K= *_i32(a,uint32(b)+16)
av= *_i32(a,uint32(l1))
if uint32(av)<=1{e=K
d=J+76
goto c
}
aw= *_i32(a,uint32(J)+52)
e=K
d=aw+76
goto c
v:as=int32(*_u8(a,uint32(b)+36))
if as&8!=0{goto d
}
H= *_i32(a,uint32(l1)+52)
I= *_i32(a,uint32(b)+8)
at= *_i32(a,uint32(l1))
if uint32(at)<=1{e=I
d=H+36
goto c
}
au= *_i32(a,uint32(H)+52)
e=I
d=au+36
goto c
w:ap=int32(*_u8(a,uint32(b)+28))
if ap&2!=0{goto d
}
F= *_i32(a,uint32(l1)+52)
G= *_i32(a,uint32(b)+16)
aq= *_i32(a,uint32(l1))
if uint32(aq)<=1{e=G
d=F+56
goto c
}
ar= *_i32(a,uint32(F)+52)
e=G
d=ar+56
goto c
u:D= *_i32(a,uint32(l1)+52)
E= *_i32(a,uint32(b)+8)
an= *_i32(a,uint32(l1))
if uint32(an)<=1{e=E
d=D+32
goto c
}
ao= *_i32(a,uint32(D)+52)
e=E
d=ao+32
goto c
t:B= *_i32(a,uint32(l1)+52)
C= *_i32(a,uint32(b)+8)
al= *_i32(a,uint32(l1))
if uint32(al)<=1{e=C
d=B+40
goto c
}
am= *_i32(a,uint32(B)+52)
e=C
d=am+40
goto c
s:aj=int32(*_u8(a,uint32(b)+51))
if aj&64!=0{goto d
}
z= *_i32(a,uint32(l1)+52)
A= *_i32(a,uint32(b)+8)
ak= *_i32(a,uint32(l1))
if 1<uint32(ak){goto ae
}
e=A
d=z+28
goto c
b:return 0
i:h=0
Fn15894(m,l0,2,O,h,h,l,8536258,h,h,h)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto A
z:O=3069
goto i
l:i=0
Fn15894(m,l0,2,R,i,i,o,8536258,i,i,i)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
goto ad
ac:R=3069
goto l
E:f=32
goto e
C:f=16
goto e
F:f=24
goto e
B:f=12
goto e
D:f=52
goto e
H:aX= *_i32(a,uint32(b)+88)
if aX==45{goto af
}
U=8718872
ag:W=U
goto ab
af:U=8718586
goto ag
aa:c=8719903
goto a
Z:c=8990488
goto a
J:c=9512072
goto a
W:c=8480609
goto a
V:c=8480585
goto a
U:c=8480636
goto a
X:c=8949671
goto a
O:c=9526375
goto a
N:c=9530713
goto a
M:c=9530657
goto a
T:c=8731458
goto a
R:c=8718477
goto a
S:c=8718454
goto a
Q:c=8731494
goto a
Y:c=8901933
goto a
P:c=8731438
goto a
L:c=8718586
goto a
}
func Fn16093(m*base.Module,l0 int32)int32{a:=m.M
var z,A,B,h,l,C,n,i,o,D,E,j,F,d,G,p int32
var H,I,q,J,K,L,c,r,N,s,O,t,P,Q,e,R int32
var f,S,u,T,v,U,b,V,W,X,Y,Z,aa,ab,ac,k int32
var w,x,ad,y,g,ae int32
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
m.G0=B-32
h= *_i32(a,uint32(l0)+8)
if h==0{goto e
}
if h==0{goto f
}
l= *_i32(a,uint32(h))
C= *_i32(a,uint32(l))
n=base.B2i32(C==l)
g:if n!=0{goto h
}
i=0
i:o= *_i32(a,uint32(l0)+8)
if o==0{goto j
}
D= *_i32(a,uint32(o))
E= *_i32(a,uint32(D))
j=E
k:if j==0{goto l
}
F= *_i32(a,uint32(j)+8)
d=F
m:if d!=0{goto n
}
ab= *_i32(a,uint32(l0)+8)
Fn15479(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
k=i
o:w= *_i32(a,uint32(l0)+8)
if w==0{goto p
}
x= *_i32(a,uint32(w))
ad= *_i32(a,uint32(x))
y=base.B2i32(ad==x)
q:if y==0{i=k
goto i
}
g=k
c:ae=m.G0
m.G0=ae+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:g= -1
goto c
f:n= -1
goto g
h:g=0
goto c
j:j=0
goto k
l:d=0
goto m
n:G= *_i32(a,uint32(d)+4)
p=Fn15578(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(d))
q=Fn15578(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l0)+8)
Fn15479(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c= -1
r=Fn16098(m,l0,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if r<0{b=c
goto b
}
s=Fn16099(m,l0,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if s<0{b=c
goto b
}
t= *_i32(a,uint32(l0)+4)
if t==0{goto r
}
P= *_i32(a,uint32(t))
Q= *_i32(a,uint32(P))
e=Q
s:if e==0{b=c
goto b
}
if e==0{goto t
}
R= *_i32(a,uint32(e)+8)
f=R
u:if f==0{b=c
goto b
}
S= *_i32(a,uint32(f)+4)
if S!=2{b=c
goto b
}
u=1
*_i32(a,uint32(f)+4)=u
T= *_i32(a,uint32(l0))
v=Fn15539(m,T,u,l0+28)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if v<0{b=c
goto b
}
b=r+s+v
b:V= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[V].(func(*base.Module,int32))(m,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[X].(func(*base.Module,int32))(m,q)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if b<0{goto v
}
k=b+i
goto o
a:return 0
r:e=0
goto s
t:f=0
goto u
v:Z= *_i32(a,uint32(l0)+8)
Fn15476(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
g= -1
goto c
p:y= -1
goto q
}
func Fn16099(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,q,r,d,s,e,t,u,i,v,j,w,x,y,f int32
var b,k,l,n,o,p,z,A,B,c int32
g= -1
if l0==0{c=g
goto a
}
if l1==0{c=g
goto a
}
h= *_i32(a,uint32(l0)+4)
if h==0{goto d
}
q= *_i32(a,uint32(h))
r= *_i32(a,uint32(q))
d=r
e:if d==0{b=l1
goto c
}
if d==0{goto f
}
s= *_i32(a,uint32(d)+8)
e=s
g:if e==0{b=l1
goto c
}
t= *_i32(a,uint32(e)+4)
switch t-1{case 0,2:goto h
case 1:goto i
default:b=l1
}
c:if b==0{goto j
}
k=Fn37997(m,b)
a=m.M
l=0
if l<k{goto k
}
n=l
l:o=n
m:p=Fn16100(m,l0,b,o)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if l1==b{c=p
goto a
}
A= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
c=p
a:return c
d:d=0
goto e
f:e=0
goto g
h:if l1!=0{goto n
}
f=0
o:if f==0{c=0
goto a
}
b=f
goto c
i:u= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+40)
if i!=0{goto p
}
q:j=3
r:Fn15538(m,u,l1,-1,j)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return 0
p:v= *_i32(a,uint32(i)+60)
if v!=0{j=1
goto r
}
goto q
b:return 0
n:x=Fn15537(m,l1,8)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
f=x
goto o
j:o=0
goto m
k:n=k
goto l
}
func Fn16100(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,w,e,c,x,y,l,n,z,d,A,B,o,C,D,i int32
var E,j,F,b,G,H,p,I,J,K,L,N,O,P,Q,f int32
var g,R,q,S,r,h,s,T,U,t,V,u,v int32
_,_=x,A
k=0
w=m.G0
e=w-32
m.G0=e
if l0==k{goto f
}
l=0
if l<=l2{goto g
}
n=l
h:if n==0{goto i
}
o= *_i32(a,uint32(l0)+4)
if o==0{goto j
}
C= *_i32(a,uint32(o))
D= *_i32(a,uint32(C))
i=D
k:if i==0{goto l
}
if i==0{goto m
}
E= *_i32(a,uint32(i)+8)
j=E
n:F=m.G0
b=F-16
m.G0=b
if j==0{h=k
goto c
}
G=0
*_u16(a,uint32(b)+14)=uint16(G)
H= *_i32(a,uint32(j)+4)
switch H-1{case 0:goto o
default:h=k
case 3:goto p
case 6:goto q
case 8:goto r
case 10:goto s
case 12,14:goto t
}
c:m.G0=b+16
if 0<=h{s=h
goto d
}
e:v= -1
u:m.G0=e+32
return v
d:T= *_i32(a,uint32(l0)+16)
if T!=0{goto v
}
w:U= *_i32(a,uint32(l0))
t=Fn15539(m,U,l2,l1)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if t<0{goto x
}
u=t+s
y:v=u
goto u
f: *_i32(a,uint32(e))=9831435
c=0
x=Fn15158(m,c,c,c,c,c,25,1,3,c,c,c,c,c,8635152,e)
a=m.M
y=m.ExcPending
if y==0{goto e
}
b:return 0
g:n=l1
goto h
i:z= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(e)+16)=9831028
d=0
A=Fn15158(m,d,d,d,z,d,25,1,3,d,d,d,d,d,8635152,e+16)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto e
j:i=0
goto k
l:s=0
goto d
m:j=0
goto n
a: *_i32(a,uint32(j)+4)=g
R= *_i32(a,uint32(l0))
q=Fn15573(m,R,b+13)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if q<0{goto z
}
r=f+q
A:h=r
goto c
t:P=32
*_u8(a,uint32(b)+13)=uint8(P)
Q=int32(*_u8(a,uint32(l0)+28))
*_u8(a,uint32(b)+14)=uint8(Q)
f=0
g=14
goto a
s:O=32
*_u8(a,uint32(b)+13)=uint8(O)
f=0
g=12
goto a
r:N=32
*_u8(a,uint32(b)+13)=uint8(N)
f=0
g=10
goto a
q:L=23328
*_u16(a,uint32(b)+13)=uint16(L)
f=0
g=8
goto a
p:K=32
*_u8(a,uint32(b)+13)=uint8(K)
f=0
g=5
goto a
o:p=Fn16093(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if p<0{h= -1
goto c
}
J=62
*_u8(a,uint32(b)+13)=uint8(J)
f=p
g=3
goto a
z:r= -1
goto A
v: *_i32(a,uint32(l0)+20)=0
goto w
x:u= -1
goto y
}
func Fn16188(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,N,O,e,y,z,j,f,P,Q,R,S,b,T,U,q int32
var V,W,X,Y,x,Z,r,aa,ab,ac,A,k,g,ad,ae,B int32
var af,c,ag,s,ah,ai,aj,t,ak,al,am,an,u,ao,C,D int32
var E,ap,F,G,v,aq,ar,as,at,H,l,h,au,av,I,aw int32
var d,ax,w,ay,az,aA,n,aB int32
var i,o,p int64
var J,K float64
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
e=O-32
m.G0=e
if l0==0{goto b
}
switch l1{case 0:goto j
case 1:goto k
default:}
*_i32(a,uint32(e))=8536904
Fn16140(m,l0,12,9742251,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:m.G0=e+32
return
i:base.Wasm_trap_unreachable()
for{}
k:u= *_i32(a,uint32(l0)+20)
if u<=0{goto l
}
C=1
D=u-C
*_i32(a,uint32(l0)+20)=D
E= *_i32(a,uint32(l0)+28)
if u!=C{goto m
}
F=0
n: *_i32(a,uint32(l0)+16)=F
G=E+D<<2
v= *_i32(a,uint32(G))
*_i32(a,uint32(G))=0
aq= *_i32(a,uint32(v))
if aq==3{n=v
goto c
}
K=Fn16148(m,l0,v)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0)+12)
Fn16146(m,as,v)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
H= *_i32(a,uint32(l0)+12)
if H==0{goto d
}
l= *_i32(a,uint32(H)+200)
if l==0{goto d
}
h= *_i32(a,uint32(l)+4)
if h==0{goto d
}
*_f64(a,uint32(h)+16)=K
*_i32(a,uint32(h))=3
au= *_i32(a,uint32(h)+24)
*_i32(a,uint32(l)+4)=au
*_i32(a,uint32(h)+24)=0
av= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=av-1
n=h
c:Fn16145(m,l0,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
j:y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(y)+4)
if z==0{goto o
}
x=Fn15408(m,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if x!=0{goto g
}
*_i32(a,uint32(l0)+8)=15
r= *_i32(a,uint32(l0)+12)
if r==0{goto g
}
aa= *_i32(a,uint32(r)+132)
ab= *_i32(a,uint32(r)+128)
Fn15147(m,aa,0,ab,12,r+136)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g:J=Fn16149(m,x)
a=m.M
A= *_i32(a,uint32(l0)+12)
if A==0{goto e
}
k= *_i32(a,uint32(A)+200)
if k==0{goto e
}
g= *_i32(a,uint32(k)+4)
if g==0{goto e
}
*_f64(a,uint32(g)+16)=J
*_i32(a,uint32(g))=3
ad= *_i32(a,uint32(g)+24)
*_i32(a,uint32(k)+4)=ad
*_i32(a,uint32(g)+24)=0
ae= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=ae-1
t=g
f:Fn16145(m,l0,t)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[99]))
m.T0[al].(func(*base.Module,int32))(m,x)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
o:j= *_i32(a,uint32(y)+200)
if j==0{goto h
}
f= *_i32(a,uint32(j)+4)
if f==0{goto h
}
*_i64(a,uint32(f)+16)=0
*_i32(a,uint32(f))=3
P= *_i32(a,uint32(f)+24)
*_i32(a,uint32(j)+4)=P
*_i32(a,uint32(f)+24)=0
Q= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=Q-1
Fn16145(m,l0,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
h:S= *(*int32)(unsafe.Add(a,_consts[101]))
b=m.T0[S].(func(*base.Module,int32)int32)(m,48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if b!=0{goto p
}
*_i32(a,uint32(l0)+8)=15
q= *_i32(a,uint32(l0)+12)
if q!=0{goto q
}
r:Fn16145(m,l0,0)
a=m.M
Y=m.ExcPending
if Y==0{goto b
}
a:return
p:i=0
*_i64(a,uint32(b))=i
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i32(a,uint32(b))=3
Fn16145(m,l0,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
q:V= *_i32(a,uint32(q)+132)
W= *_i32(a,uint32(q)+128)
Fn15147(m,V,0,W,12,q+136)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto r
e:B=0
af= *(*int32)(unsafe.Add(a,_consts[101]))
c=m.T0[af].(func(*base.Module,int32)int32)(m,48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if c!=0{goto s
}
*_i32(a,uint32(l0)+8)=15
s= *_i32(a,uint32(l0)+12)
if s==0{t=B
goto f
}
ah= *_i32(a,uint32(s)+132)
ai= *_i32(a,uint32(s)+128)
Fn15147(m,ah,0,ai,12,s+136)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
t=B
goto f
s:o=0
*_i64(a,uint32(c))=o
*_i64(a,uint32(c)+40)=o
*_i64(a,uint32(c)+32)=o
*_i64(a,uint32(c)+24)=o
*_i64(a,uint32(c)+8)=o
*_f64(a,uint32(c)+16)=J
*_i32(a,uint32(c))=3
t=c
goto f
l: *_i32(a,uint32(e)+16)=8648501
Fn16140(m,l0,23,9742251,e+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
m:ap= *_i32(a,uint32(E+u<<2-8))
F=ap
goto n
d:I=0
aw= *(*int32)(unsafe.Add(a,_consts[101]))
d=m.T0[aw].(func(*base.Module,int32)int32)(m,48)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if d!=0{goto t
}
*_i32(a,uint32(l0)+8)=15
w= *_i32(a,uint32(l0)+12)
if w==0{n=I
goto c
}
ay= *_i32(a,uint32(w)+132)
az= *_i32(a,uint32(w)+128)
Fn15147(m,ay,0,az,12,w+136)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
n=I
goto c
t:p=0
*_i64(a,uint32(d))=p
*_i64(a,uint32(d)+40)=p
*_i64(a,uint32(d)+32)=p
*_i64(a,uint32(d)+24)=p
*_i64(a,uint32(d)+8)=p
*_f64(a,uint32(d)+16)=K
*_i32(a,uint32(d))=3
n=d
goto c
}
func Fn16434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,W,X,Y,c,Z,aa,ab,ac,g,j,ad,ae,af,ag,ah int32
var ai,aj,ak,s,al,am,an,ao,ap,aq,ar,as,t,at,u,au int32
var av,aw,v,ax,w,x,ay,y,z,az,k,aA,l,aB,aC,n int32
var aD,aE,aF,A,B,C,D,E,o,F,G,aG,H,I,J,p int32
var h,e,aH,q,K,L,N,O,P,Q,R,aI,S,T,U,r int32
var i,f,aJ,aK,aL,aM,aN,b int32
var V,aO,aP int64
_=ah
d=0
W=m.G0
X=m.G4
if W-X<65536{goto j
}
Y=m.G0
c=Y-80
m.G0=c
if l0==0{b=d
goto a
}
Z= *_i32(a,uint32(l0))
if Z!=0{b=d
goto a
}
switch l1-33{case 0:goto k
default:case 7:goto l
case 8:goto m
case 17:goto n
case 18:goto o
case 19:goto p
case 43:goto q
case 45:goto r
case 66:goto s
case 67:goto t
case 77:goto u
case 89:goto v
case 90:goto w
case 91:goto x
case 92:goto y
case 93:goto z
case 97:goto A
case 98:goto B
case 103:goto C
}
aK= *_i32(a,uint32(l0)+12)
aL= *_i32(a,uint32(aK)+84)
aM=m.T0[aL].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
b=aM
a:m.G0=c+80
return b
j:base.Wasm_trap_unreachable()
for{}
B:aJ= *_i32(a,uint32(l0)+2024)
b=aJ
goto a
x:q= *_i32(a,uint32(l0)+2020)
K=0
L= -256
N=65024
O=base.B2i32(q!=256)&base.B2i32(q&L!=N)
P=base.B2i32(q!=K)&O
if l2&L==N{goto D
}
Q=(O^1)&base.B2i32(l2!=K)
E:if l2==256{goto F
}
R=Q
G:if R!=0{b=d
goto a
}
aI= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(aI))
T=0
if l2==T{goto H
}
U=l2-769
if uint32(l2-65277)<3{goto g
}
if uint32(U)<4{goto g
}
if l2!=256{f=T
goto c
}
g:r=1
if S!=131071{goto I
}
if uint32(l2-65277)<3{i=l2
goto e
}
if l2!=256{f=r
goto c
}
i=l2
e: *_i32(a,uint32(l0+2024))=i
f=1
c:b=base.B2i32(f!=0)
goto a
A:aH= *_i32(a,uint32(l0)+2020)
b=aH
goto a
w:A= -256
B=65024
C=base.B2i32(l2!=256)&base.B2i32(l2&A!=B)
D=0
E=C&base.B2i32(l2!=D)
o= *_i32(a,uint32(l0)+2024)
if o&A==B{goto J
}
F=(C^ -1)&base.B2i32(o!=D)
K:if o==256{goto L
}
G=F
M:if G!=0{b=d
goto a
}
aG= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(aG))
I=0
if l2==I{goto N
}
J=l2-769
if uint32(l2-65277)<3{goto h
}
if uint32(J)<4{goto h
}
if l2!=256{e=I
goto d
}
h:p=1
if H!=131071{goto O
}
if uint32(l2-65277)<3{h=l2
goto f
}
if l2!=256{e=p
goto d
}
h=l2
f: *_i32(a,uint32(l0+2020))=h
e=1
d:b=base.B2i32(e!=0)
goto a
v:k= -1
aA= *_i32(a,uint32(l0)+1896)
if aA==0{b=k
goto a
}
l=0
if l0==l{n=l
goto i
}
aB= *_i32(a,uint32(l0))
if aB!=0{n=l
goto i
}
aC= *_i32(a,uint32(l0)+128)
n=aC
i:if n!=0{b=k
goto a
}
aD= *_i32(a,uint32(l0)+136)
if aD!=0{b=k
goto a
}
aE= *_i32(a,uint32(l0)+1896)
aF= *_i32(a,uint32(aE)+784)
b=aF&1
goto a
u:if l3==0{goto P
}
z= *_i32(a,uint32(l0)+692)
if z==0{b=d
goto a
}
*_i32(a,uint32(l3))=z
az= *_i32(a,uint32(l0)+696)
b=az
goto a
t:x= *_i32(a,uint32(l0)+1784)
ay= *_i32(a,uint32(x)+16)
y=ay&(l2^ -1)
*_i32(a,uint32(x)+16)=y
b=y
goto a
s:v= *_i32(a,uint32(l0)+1784)
ax= *_i32(a,uint32(v)+16)
w=ax|l2
*_i32(a,uint32(v)+16)=w
b=w
goto a
C: *_i32(a,uint32(l0)+52)=8
b=1
goto a
q:aw= *_i32(a,uint32(l0)+900)
b=aw
goto a
z:if uint32(l2-33)<4294967264{b=d
goto a
}
*_i32(a,uint32(l0)+2048)=l2
t=1
at= *_i32(a,uint32(l0)+2720)
u= *_i32(a,uint32(at)+60)
if u==0{b=t
goto a
}
au= *_i32(a,uint32(l0)+2728)
m.T0[u].(func(*base.Module,int32,int32))(m,au,l2)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
b=t
goto a
y:as= *_i32(a,uint32(l0)+2044)
if uint32(as)<=uint32(l2-1){b=d
goto a
}
*_i32(a,uint32(l0)+2040)=l2
b=1
goto a
p:if uint32(l2-16385)<4294951423{b=d
goto a
}
*_i32(a,uint32(l0)+2044)=l2
an= *_i32(a,uint32(l0)+2040)
if uint32(l2)<uint32(an){goto Q
}
R:ao= *_i32(a,uint32(l0)+2732)
ap= *_i32(a,uint32(l0)+2724)
aq= *_i32(a,uint32(ap)+80)
m.T0[aq].(func(*base.Module,int32,int32))(m,ao,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
b=1
goto a
o:if l2<0{b=d
goto a
}
am= *_i32(a,uint32(l0)+2028)
*_i32(a,uint32(l0)+2028)=l2
b=am
goto a
n:al= *_i32(a,uint32(l0)+2028)
b=al
goto a
r:ak= *_i32(a,uint32(l0)+2016)
s=ak&(l2^ -1)
*_i32(a,uint32(l0)+2016)=s
b=s
goto a
k:ac= *_i32(a,uint32(l0)+2016)
*_i32(a,uint32(l0)+2016)=ac|l2
g=c+32
*_i64(a,uint32(g)+12)= -4294967292
*_i32(a,uint32(g)+8)=l0+2016
*_i32(a,uint32(g)+4)=2
*_i32(a,uint32(g))=8972887
j=c+12
*_i32(a,uint32(j)+16)=0
V=0
*_i64(a,uint32(j)+8)=V
*_i64(a,uint32(j))=V
ad= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+68)=ad
aO= *_i64(a,uint32(c)+20)
*_i64(a,uint32(c)+60)=aO
aP= *_i64(a,uint32(c)+12)
*_i64(a,uint32(c)+52)=aP
ae= *_i32(a,uint32(l0)+2728)
af= *_i32(a,uint32(l0)+2720)
ag= *_i32(a,uint32(af)+72)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,ae,c+32)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
aj= *_i32(a,uint32(l0)+2016)
b=aj
goto a
m:ab= *_i32(a,uint32(l0)+2744)
*_i32(a,uint32(l0)+2744)=l2
b=ab
goto a
l:aa= *_i32(a,uint32(l0)+2744)
b=aa
goto a
b:return 0
Q: *_i32(a,uint32(l0)+2040)=l2
goto R
P:b=2
goto a
J:F=E
goto K
L:G=E
goto M
N:h=0
goto f
O:if H!=65536{e=p
goto d
}
if uint32(J)<4{h=l2
goto f
}
e=p
goto d
D:Q=P
goto E
F:R=P
goto G
H:i=0
goto e
I:if S!=65536{f=r
goto c
}
if uint32(U)<4{i=l2
goto e
}
f=r
goto c
}
func Fn17380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var jC,jD,jE,a4,a5,ad,u,o,a6,jF,dZ,jG,jH,x,Q,ae int32
var a7,a8,af,jI,jJ,a9,jK,jL,ba,jM,jN,bb,d0,jO,jP,d1 int32
var y,i,p,d2,bc,d3,jQ,d4,d5,bd,d6,jR,d7,ag,d8,d9 int32
var ea,eb,ec,be,bf,ed,ee,ef,eg,eh,ei,ah,ai,j,q,ej int32
var bg,ek,jS,el,em,bh,en,jT,eo,aj,ep,eq,er,es,et,bi int32
var bj,eu,ev,ew,ex,ey,ez,ak,al,am,g,eA,h,b,eB,eC int32
var eD,bk,bl,eE,eF,bm,bn,bo,eG,eH,bp,bq,br,bs,eI,eJ int32
var bt,bu,bv,bw,bx,eK,eL,by,bz,bA,bB,bC,bD,eM,eN,bE int32
var bF,bG,bH,bI,bJ,bK,eO,eP,bL,bM,bN,bO,bP,bQ,eQ,eR int32
var bR,bS,bT,bU,bV,eS,eT,bW,bX,bY,bZ,eU,eV,b0,b1,b2 int32
var eW,eX,b3,b4,eY,eZ,b5,e0,e1,e2,e3,b6,b7,e4,e5,b8 int32
var b9,ca,e6,e7,cb,cc,cd,ce,e8,e9,cf,cg,ch,ci,cj,fa int32
var fb,ck,cl,cm,cn,co,cp,fc,fd,cq,cr,cs,ct,cu,cv,cw int32
var fe,ff,cx,cy,cz,cA,cB,cC,fg,fh,cD,cE,cF,cG,cH,fi int32
var fj,cI,cJ,cK,cL,fk,fl,cM,cN,cO,fm,fn,cP,cQ,fo,fp int32
var cR,fq,z,an,v,r,cS,jU,fr,jV,jW,A,R,ao,cT,cU int32
var ap,jX,jY,cV,jZ,j0,cW,j1,j2,cX,fs,j3,j4,ft,fu,fv int32
var cY,aq,B,ar,n,fw,fx,fy,k,fz,fA,fB,as,w,s,cZ int32
var j5,fC,j6,j7,C,S,at,c0,c1,au,j8,j9,c2,ka,kb,c3 int32
var kc,kd,c4,fD,ke,kf,fE,l,fF,t,fG,fH,D,E,F,fI int32
var T,c5,c6,c7,fJ,fK,fL,av,c8,c9,da,db,U,fM,aw,dc int32
var fN,fO,V,ax,ay,az,aA,dd,de,fP,df,dg,G,H,I,fQ int32
var dh,fR,fS,fT,fU,aB,fV,di,fW,dj,fX,dk,fY,dl,fZ,dm int32
var f0,dn,do,f1,f2,f3,aC,aD,aE,aF,W,aG,f4,f5,f6,dp int32
var f7,f8,f9,dq,ga,aH,aI,aJ,dr,gb,gc,gd,ge,ds,gf,gg int32
var gh,gi,gj,dt,gk,du,gl,gm,J,K,L,gn,X,dv,dw,dx int32
var gp,gq,gr,aK,dy,dz,dA,dB,Y,gs,aL,dC,gt,gu,Z,aM int32
var aN,aO,aP,dD,dE,gv,gw,gx,gy,aQ,gz,gA,N,O,P,gB int32
var aa,dF,dG,dH,gC,gD,gE,aR,dI,dJ,dK,dL,ab,gF,aS,dM int32
var gG,gH,ac,aT,aU,aV,aW,dN,dO,gI,gJ,gK,dP,gL,gM,aX int32
var kg,gN,kh int32
var ki,kj,gO,kk,kl,km,kn,c,gP,e,gQ,ko,kp,kq,kr,ks int64
var kt,gR,gS,gT,ku,kv,kw,kx,ky,kz,kA,kB,gU,gV,gW,gX int64
var kC,kD,kE,kF,kG,kH,kI,kJ,kK,kL,gY,gZ,g0,g1,g2,kM int64
var kN,kO,kP,kQ,kR,kS,kT,kU,kV,kW,kX,g3,g4,g5,g6,g7 int64
var g8,kY,kZ,k0,k1,k2,k3,k4,k5,k6,k7,k8,k9,la,lb,g9 int64
var ha,hb,hc,hd,he,hf,lc,ld,le,lf,lg,lh,li,lj,lk,ll int64
var lm,ln,lo,lp,lq,lr,hg,hh,hi,hj,hk,hl,hm,hn,ls,lt int64
var lu,lv,lw,lx,ly,lz,lA,lB,lC,lD,lE,lF,ho,hp,hq,hr int64
var hs,ht,hu,lG,lH,lI,lJ,lK,lL,lM,lN,lO,lP,lQ,lR,hv int64
var hw,hx,hy,hz,hA,lS,lT,lU,lV,lW,lX,lY,lZ,l7,l8,hB int64
var hC,hD,hE,hF,l9,ma,mb,mc,md,me,mf,mg,hG,hH,hI,hJ int64
var mh,mi,mj,mk,ml,mm,hK,hL,hM,mn,mo,mp,mq,hN,hO,mr int64
var ms,hP,mt,mu,hQ,mv,mw,mx,my,d,hR,f,hS,mz,mA,mB int64
var mC,mD,mE,hT,hU,hV,mF,mG,mH,mI,mJ,mK,mL,mM,hW,hX int64
var hY,hZ,mN,mO,mP,mQ,mR,mS,mT,mU,mV,mW,h0,h1,h2,h3 int64
var h4,mX,mY,mZ,m0,m1,m2,m3,m4,m5,m6,m7,m8,h5,h6,h7 int64
var h8,h9,ia,m9,na,nb,nc,nd,ne,nf,ng,nh,ni,nj,nk,nl int64
var nm,ib,ic,id,ie,ig,ih,ii,nn,no,np,nq,nr,ns,nt,nu int64
var nv,nw,nx,ny,nz,nA,nB,nC,ij,ik,il,im,in,io,ip,iq int64
var nD,nE,nF,nG,nH,nI,nJ,nK,nL,nM,nN,nO,nP,nQ,ir,is int64
var it,iu,iv,iw,ix,nR,nS,nT,nU,nV,nW,nX,nY,nZ,n0,n1 int64
var n2,iy,iz,iA,iB,iC,iD,n3,n4,n5,n6,n7,n8,n9,oa,ob int64
var oc,iE,iF,iG,iH,iI,od,oe,of,og,oh,oi,oj,ok,iJ,iK int64
var iL,iM,ol,om,on,oo,op,oq,iN,iO,iP,or,os,ot,ou,iQ int64
var iR,ov,ow,iS,iT,iU,ox,oy,iV,oz,oA,aY,iW,oB,oC,iX int64
var oD,oE,iY,dQ,iZ,i0,oF,oG,i1,dR,i2,oH,oI,i3,oJ,oK int64
var aZ,i4,oL,oM,i5,oN,oO,i6,i7,dS,i8,i9,oP,oQ,ja,oR int64
var oS,a0,jb,oT,oU,jc,oV,oW,jd,dT,je,jf,oX,oY,jg,dU int64
var jh,oZ,o0,ji,o1,o2,a1,jj,o3,o4,jk,o5,o6,jl,jm,dV int64
var jn,jo,o7,o8,jp,o9,pa,a2,jq,pb,pc,jr,pd,pe,js,dW int64
var jt,ju,pf,pg,jv,dX,jw,ph,pi,jx,pj,pk,a3,jy,pl,pm int64
var jz,pn,po,jA,jB,dY int64
_,_,_=jF,jU,j5
jC=m.G0
jD=m.G4
if jC-jD<65536{goto t
}
jE=m.G0
m.G0=jE-32
if l3<=7{goto u
}
d1=1
y=l3<<2
i=l1+y
p=l3-l4
if 0<=p{goto j
}
d2=2
bc=l4<<(uint(d2)%32)-p<<(uint(d2)%32)+i-4
d3=p
v:jQ= *_i32(a,uint32(bc))
if jQ==0{goto w
}
ai= -1
d:j=l2+y
q=l5-l3
if 0<=q{goto k
}
ej=2
bg=l5<<(uint(ej)%32)-q<<(uint(ej)%32)+l2-4
ek=q
x:jS= *_i32(a,uint32(bg))
if jS==0{goto y
}
al= -1
e:switch ai*3+al+4{case 0:goto z
case 1,2:goto A
case 3,4,5,6:goto B
case 7,8:goto C
default:am=d1
}
f:g=l3<<1
if l3==8{goto D
}
fv=2
cY=g<<(uint(fv)%32)
aq=0
B=l6+l3<<4
Fn17378(m,l6+cY,l6,l6+l3<<(uint(fv)%32),l3,aq,aq,B)
a=m.M
Fn17378(m,l0,l1,l2,l3,aq,aq,B)
a=m.M
if l5<l4{goto E
}
ar=l5
F:n=int32(uint32(l3)>>1)
if ar==n{goto G
}
k=l0+cY
if n<ar{goto H
}
fB=l3<<3
if fB!=0{goto I
}
J:if 15<l4{goto l
}
if 16<=l5{goto l
}
if l5<=l4{goto K
}
as=l4
w=j
s=l5
cZ=i
L:if as<=0{goto M
}
fC=k+s<<2
j6= *_i32(a,uint32(cZ))
j7=Fn17290(m,k,w,s,j6)
a=m.M
*_i32(a,uint32(fC))=j7
if as==1{goto a
}
C=as
S=0
N:at=S+fC
c0=4
c1=k+S
au=S+cZ
j8= *_i32(a,uint32(au+c0))
j9=Fn17289(m,c1+c0,w,s,j8)
a=m.M
*_i32(a,uint32(at+c0))=j9
if C==2{goto a
}
c2=8
ka= *_i32(a,uint32(au+c2))
kb=Fn17289(m,c1+c2,w,s,ka)
a=m.M
*_i32(a,uint32(at+c2))=kb
if uint32(C)<4{goto a
}
c3=12
kc= *_i32(a,uint32(au+c3))
kd=Fn17289(m,c1+c3,w,s,kc)
a=m.M
*_i32(a,uint32(at+c3))=kd
if C==4{goto a
}
c4=16
fD=S+c4
ke= *_i32(a,uint32(au+c4))
kf=Fn17289(m,fD+k,w,s,ke)
a=m.M
*_i32(a,uint32(at+c4))=kf
if 5<uint32(C){C=C-4
S=fD
goto N
}
a:fF=g<<2
t=l6+fF
fG=l0+fF
iT=0
fH=0
if g<=fH{goto O
}
if 4<=uint32(g){goto P
}
c8=l6
c9=l0
da=fG
db=g
iZ=iT
Q:i0=iZ
U=fH
fM=db
R:oF=int64(*_u32(a,uint32(da+U)))
oG=int64(*_u32(a,uint32(c9+U)))
i1=oF+(i0+oG)
*_u32(a,uint32(c8+U))=uint32(i1)
dR=int64(uint64(i1)>>32)
aw=U+4
dc=fM-1
if dc!=0{i0=dR
U=aw
fM=dc
goto R
}
if uint32(db)<4{dS=dR
goto m
}
fN=0
fO=fN
i2=dR
V=fN
S:ax=V+(c8+aw)
ay=V+(da+aw)
oH=int64(*_u32(a,uint32(ay)))
az=V+(c9+aw)
oI=int64(*_u32(a,uint32(az)))
i3=oH+(i2+oI)
*_u32(a,uint32(ax))=uint32(i3)
aA=4
oJ=int64(*_u32(a,uint32(ay+aA)))
oK=int64(*_u32(a,uint32(az+aA)))
aZ=32
i4=oJ+(oK+int64(uint64(i3)>>(uint(aZ)%64)))
*_u32(a,uint32(ax+aA))=uint32(i4)
dd=8
oL=int64(*_u32(a,uint32(ay+dd)))
oM=int64(*_u32(a,uint32(az+dd)))
i5=oL+(oM+int64(uint64(i4)>>(uint(aZ)%64)))
*_u32(a,uint32(ax+dd))=uint32(i5)
de=12
oN=int64(*_u32(a,uint32(ay+de)))
oO=int64(*_u32(a,uint32(az+de)))
i6=oN+(oO+int64(uint64(i5)>>(uint(aZ)%64)))
*_u32(a,uint32(ax+de))=uint32(i6)
i7=int64(uint64(i6)>>(uint(aZ)%64))
fP=fO+aA
if dc!=fP{fO=fP
i2=i7
V=V+16
goto S
}
dS=i7
m:df=base.I32_wrap_i64(dS)
T:if am==0{goto U
}
i8=0
gm=0
if g<=gm{goto V
}
if 4<=uint32(g){goto W
}
dy=t
dz=t
dA=l6
dB=g
je=i8
X:jf=je
Y=gm
gs=dB
Y:oX=int64(*_u32(a,uint32(dA+Y)))
oY=int64(*_u32(a,uint32(dz+Y)))
jg=oX+(jf+oY)
*_u32(a,uint32(dy+Y))=uint32(jg)
dU=int64(uint64(jg)>>32)
aL=Y+4
dC=gs-1
if dC!=0{jf=dU
Y=aL
gs=dC
goto Y
}
if uint32(dB)<4{dV=dU
goto n
}
gt=0
gu=gt
jh=dU
Z=gt
Z:aM=Z+(dy+aL)
aN=Z+(dA+aL)
oZ=int64(*_u32(a,uint32(aN)))
aO=Z+(dz+aL)
o0=int64(*_u32(a,uint32(aO)))
ji=oZ+(jh+o0)
*_u32(a,uint32(aM))=uint32(ji)
aP=4
o1=int64(*_u32(a,uint32(aN+aP)))
o2=int64(*_u32(a,uint32(aO+aP)))
a1=32
jj=o1+(o2+int64(uint64(ji)>>(uint(a1)%64)))
*_u32(a,uint32(aM+aP))=uint32(jj)
dD=8
o3=int64(*_u32(a,uint32(aN+dD)))
o4=int64(*_u32(a,uint32(aO+dD)))
jk=o3+(o4+int64(uint64(jj)>>(uint(a1)%64)))
*_u32(a,uint32(aM+dD))=uint32(jk)
dE=12
o5=int64(*_u32(a,uint32(aN+dE)))
o6=int64(*_u32(a,uint32(aO+dE)))
jl=o5+(o6+int64(uint64(jk)>>(uint(a1)%64)))
*_u32(a,uint32(aM+dE))=uint32(jl)
jm=int64(uint64(jl)>>(uint(a1)%64))
gv=gu+aP
if dC!=gv{gu=gv
jh=jm
Z=Z+16
goto Z
}
dV=jm
n:gw=base.I32_wrap_i64(dV)
aa:gx=gw+df
ab:gy=2
aQ=l0+l3<<(uint(gy)%32)
gz=l6+g<<(uint(gy)%32)
jn=0
gA=0
if g<=gA{goto ac
}
if 4<=uint32(g){goto ad
}
dI=aQ
dJ=aQ
dK=gz
dL=g
jt=jn
ae:ju=jt
ab=gA
gF=dL
af:pf=int64(*_u32(a,uint32(dK+ab)))
pg=int64(*_u32(a,uint32(dJ+ab)))
jv=pf+(ju+pg)
*_u32(a,uint32(dI+ab))=uint32(jv)
dX=int64(uint64(jv)>>32)
aS=ab+4
dM=gF-1
if dM!=0{ju=dX
ab=aS
gF=dM
goto af
}
if uint32(dL)<4{dY=dX
goto o
}
gG=0
gH=gG
jw=dX
ac=gG
ag:aT=ac+(dI+aS)
aU=ac+(dK+aS)
ph=int64(*_u32(a,uint32(aU)))
aV=ac+(dJ+aS)
pi=int64(*_u32(a,uint32(aV)))
jx=ph+(jw+pi)
*_u32(a,uint32(aT))=uint32(jx)
aW=4
pj=int64(*_u32(a,uint32(aU+aW)))
pk=int64(*_u32(a,uint32(aV+aW)))
a3=32
jy=pj+(pk+int64(uint64(jx)>>(uint(a3)%64)))
*_u32(a,uint32(aT+aW))=uint32(jy)
dN=8
pl=int64(*_u32(a,uint32(aU+dN)))
pm=int64(*_u32(a,uint32(aV+dN)))
jz=pl+(pm+int64(uint64(jy)>>(uint(a3)%64)))
*_u32(a,uint32(aT+dN))=uint32(jz)
dO=12
pn=int64(*_u32(a,uint32(aU+dO)))
po=int64(*_u32(a,uint32(aV+dO)))
jA=pn+(po+int64(uint64(jz)>>(uint(a3)%64)))
*_u32(a,uint32(aT+dO))=uint32(jA)
jB=int64(uint64(jA)>>(uint(a3)%64))
gI=gH+aW
if dM!=gI{gH=gI
jw=jB
ac=ac+16
goto ag
}
dY=jB
o:gJ=base.I32_wrap_i64(dY)
ah:gK=gJ+gx
if gK==0{goto g
}
dP=l0+l3*12
gL= *_i32(a,uint32(dP))
gM=gL+gK
*_i32(a,uint32(dP))=gM
if uint32(gL)<=uint32(gM){goto g
}
aX=dP+4
ai:kg= *_i32(a,uint32(aX))
gN=kg+1
*_i32(a,uint32(aX))=gN
if gN==0{aX=aX+4
goto ai
}
g:kh=m.G0
m.G0=kh+32
return
t:base.Wasm_trap_unreachable()
for{}
u:a4=l3+l4
a5=l3+l5
if a5<=a4{goto aj
}
ad=a4
u=l2
o=a5
a6=l1
ak:if ad<=0{goto al
}
dZ=l0+o<<2
jG= *_i32(a,uint32(a6))
jH=Fn17290(m,l0,u,o,jG)
a=m.M
*_i32(a,uint32(dZ))=jH
if ad==1{goto b
}
x=ad
Q=0
am:ae=Q+dZ
a7=4
a8=l0+Q
af=Q+a6
jI= *_i32(a,uint32(af+a7))
jJ=Fn17289(m,a8+a7,u,o,jI)
a=m.M
*_i32(a,uint32(ae+a7))=jJ
if x==2{goto b
}
a9=8
jK= *_i32(a,uint32(af+a9))
jL=Fn17289(m,a8+a9,u,o,jK)
a=m.M
*_i32(a,uint32(ae+a9))=jL
if uint32(x)<4{goto b
}
ba=12
jM= *_i32(a,uint32(af+ba))
jN=Fn17289(m,a8+ba,u,o,jM)
a=m.M
*_i32(a,uint32(ae+ba))=jN
if x==4{goto b
}
bb=16
d0=Q+bb
jO= *_i32(a,uint32(af+bb))
jP=Fn17289(m,d0+l0,u,o,jO)
a=m.M
*_i32(a,uint32(ae+bb))=jP
if 5<uint32(x){x=x-4
Q=d0
goto am
}
b:goto g
aj:ad=a5
u=l1
o=a4
a6=l2
goto ak
al:jF=Fn17290(m,l0,u,o,0)
a=m.M
goto b
p:am=d1
goto f
C:Fn17377(m,l6,l1,i,l4,p)
a=m.M
Fn17377(m,l6+y,j,l2,l5,q)
a=m.M
goto p
B:Fn17377(m,l6,l1,i,l4,p)
a=m.M
Fn17377(m,l6+y,l2,j,l5,l3-l5)
a=m.M
am=0
goto f
A:Fn17377(m,l6,i,l1,l4,l4-l3)
a=m.M
Fn17377(m,l6+y,j,l2,l5,q)
a=m.M
am=0
goto f
z:Fn17377(m,l6,i,l1,l4,l4-l3)
a=m.M
Fn17377(m,l6+y,l2,j,l5,l3-l5)
a=m.M
goto p
j:if p<=0{goto q
}
d5=2
bd=p<<(uint(d5)%32)+l4<<(uint(d5)%32)+l1-4
d6=p+1
an:jR= *_i32(a,uint32(bd))
if jR==0{goto ao
}
ai=1
goto d
w:d4=d3+1
if d4!=0{bc=bc-4
d3=d4
goto v
}
goto j
q:ag=0
if l4==ag{ah=ag
goto h
}
d8=(l4-1)<<2
d9= *_i32(a,uint32(l1+d8))
ea= *_i32(a,uint32(i+d8))
if d9!=ea{goto ap
}
if l4<2{ah=ag
goto h
}
ec=l4<<2-8
be=l1+ec
bf=i+ec
ed=l4-1
aq:ee= *_i32(a,uint32(be))
ef= *_i32(a,uint32(bf))
if ee==ef{goto ar
}
if uint32(ef)<uint32(ee){goto as
}
ei= -1
at:ah=ei
h:ai=ah
goto d
ao:d7=d6-1
if 2<=d7{bd=bd-4
d6=d7
goto an
}
goto q
ap:if uint32(ea)<uint32(d9){goto au
}
eb= -1
av:ai=eb
goto d
au:eb=1
goto av
ar:eg=4
eh=ed-1
if 0<eh{be=be-eg
bf=bf-eg
ed=eh
goto aq
}
ah=ag
goto h
as:ei=1
goto at
k:if q<=0{goto r
}
em=2
bh=q<<(uint(em)%32)+l5<<(uint(em)%32)+j-4
en=q+1
aw:jT= *_i32(a,uint32(bh))
if jT==0{goto ax
}
al=1
goto e
y:el=ek+1
if el!=0{bg=bg-4
ek=el
goto x
}
goto k
r:aj=0
if l5==aj{ak=aj
goto i
}
ep=(l5-1)<<2
eq= *_i32(a,uint32(j+ep))
er= *_i32(a,uint32(l2+ep))
if eq!=er{goto ay
}
if l5<2{ak=aj
goto i
}
et=l5<<2-8
bi=j+et
bj=l2+et
eu=l5-1
az:ev= *_i32(a,uint32(bi))
ew= *_i32(a,uint32(bj))
if ev==ew{goto aA
}
if uint32(ew)<uint32(ev){goto aB
}
ez= -1
aC:ak=ez
i:al=ak
goto e
ax:eo=en-1
if 2<=eo{bh=bh-4
en=eo
goto aw
}
goto r
ay:if uint32(er)<uint32(eq){goto aD
}
es= -1
aE:al=es
goto e
aD:es=1
goto aE
aA:ex=4
ey=eu-1
if 0<ey{bi=bi-ex
bj=bj-ex
eu=ey
goto az
}
ak=aj
goto i
aB:ez=1
goto aC
D:eA=g<<2
h=l6+eA
b=l6+32
ki=int64(*_u32(a,uint32(b)))
kj=int64(*_u32(a,uint32(l6)))
gO=ki*kj
*_u32(a,uint32(h))=uint32(gO)
kk=int64(*_u32(a,uint32(b)))
kl=int64(*_u32(a,uint32(l6)+4))
km=int64(*_u32(a,uint32(b)+4))
kn=int64(*_u32(a,uint32(l6)))
c=32
gP=km*kn+int64(uint64(gO)>>(uint(c)%64))
e=4294967295
gQ=kk*kl+gP&e
*_u32(a,uint32(h)+4)=uint32(gQ)
ko=int64(*_u32(a,uint32(b)+8))
kp=int64(*_u32(a,uint32(l6)))
kq=int64(*_u32(a,uint32(b)+4))
kr=int64(*_u32(a,uint32(l6)+4))
eB=base.I32_wrap_i64(int64(uint64(gQ)>>(uint(c)%64)))
eC=eB+base.I32_wrap_i64(int64(uint64(gP)>>(uint(c)%64)))
ks=int64(*_u32(a,uint32(b)))
kt=int64(*_u32(a,uint32(l6)+8))
gR=base.I64_extend_i32_u(eC)+ks*kt
gS=kq*kr+gR&e
gT=ko*kp+gS&e
*_u32(a,uint32(h)+8)=uint32(gT)
ku=int64(*_u32(a,uint32(b)))
kv=int64(*_u32(a,uint32(l6)+12))
kw=int64(*_u32(a,uint32(b)+4))
kx=int64(*_u32(a,uint32(l6)+8))
ky=int64(*_u32(a,uint32(b)+8))
kz=int64(*_u32(a,uint32(l6)+4))
eD=base.I32_wrap_i64(int64(uint64(gR)>>(uint(c)%64)))
bk=eD+base.B2i32(uint32(eC)<uint32(eB))
bl=bk+base.I32_wrap_i64(int64(uint64(gS)>>(uint(c)%64)))
eE=bl+base.I32_wrap_i64(int64(uint64(gT)>>(uint(c)%64)))
kA=int64(*_u32(a,uint32(b)+12))
kB=int64(*_u32(a,uint32(l6)))
gU=base.I64_extend_i32_u(eE)+kA*kB
gV=ky*kz+gU&e
gW=kw*kx+gV&e
gX=ku*kv+gW&e
*_u32(a,uint32(h)+12)=uint32(gX)
kC=int64(*_u32(a,uint32(b)+16))
kD=int64(*_u32(a,uint32(l6)))
kE=int64(*_u32(a,uint32(b)+12))
kF=int64(*_u32(a,uint32(l6)+4))
kG=int64(*_u32(a,uint32(b)+8))
kH=int64(*_u32(a,uint32(l6)+8))
kI=int64(*_u32(a,uint32(b)+4))
kJ=int64(*_u32(a,uint32(l6)+12))
eF=base.B2i32(uint32(bk)<uint32(eD))+base.B2i32(uint32(bl)<uint32(bk))+base.B2i32(uint32(eE)<uint32(bl))
bm=eF+base.I32_wrap_i64(int64(uint64(gU)>>(uint(c)%64)))
bn=bm+base.I32_wrap_i64(int64(uint64(gV)>>(uint(c)%64)))
bo=bn+base.I32_wrap_i64(int64(uint64(gW)>>(uint(c)%64)))
eG=bo+base.I32_wrap_i64(int64(uint64(gX)>>(uint(c)%64)))
kK=int64(*_u32(a,uint32(b)))
kL=int64(*_u32(a,uint32(l6)+16))
gY=base.I64_extend_i32_u(eG)+kK*kL
gZ=kI*kJ+gY&e
g0=kG*kH+gZ&e
g1=kE*kF+g0&e
g2=kC*kD+g1&e
*_u32(a,uint32(h)+16)=uint32(g2)
kM=int64(*_u32(a,uint32(b)))
kN=int64(*_u32(a,uint32(l6)+20))
kO=int64(*_u32(a,uint32(b)+4))
kP=int64(*_u32(a,uint32(l6)+16))
kQ=int64(*_u32(a,uint32(b)+8))
kR=int64(*_u32(a,uint32(l6)+12))
kS=int64(*_u32(a,uint32(b)+12))
kT=int64(*_u32(a,uint32(l6)+8))
kU=int64(*_u32(a,uint32(b)+16))
kV=int64(*_u32(a,uint32(l6)+4))
eH=base.B2i32(uint32(bm)<uint32(eF))+base.B2i32(uint32(bn)<uint32(bm))+base.B2i32(uint32(bo)<uint32(bn))+base.B2i32(uint32(eG)<uint32(bo))
bp=eH+base.I32_wrap_i64(int64(uint64(gY)>>(uint(c)%64)))
bq=bp+base.I32_wrap_i64(int64(uint64(gZ)>>(uint(c)%64)))
br=bq+base.I32_wrap_i64(int64(uint64(g0)>>(uint(c)%64)))
bs=br+base.I32_wrap_i64(int64(uint64(g1)>>(uint(c)%64)))
eI=bs+base.I32_wrap_i64(int64(uint64(g2)>>(uint(c)%64)))
kW=int64(*_u32(a,uint32(b)+20))
kX=int64(*_u32(a,uint32(l6)))
g3=base.I64_extend_i32_u(eI)+kW*kX
g4=kU*kV+g3&e
g5=kS*kT+g4&e
g6=kQ*kR+g5&e
g7=kO*kP+g6&e
g8=kM*kN+g7&e
*_u32(a,uint32(h)+20)=uint32(g8)
kY=int64(*_u32(a,uint32(b)+24))
kZ=int64(*_u32(a,uint32(l6)))
k0=int64(*_u32(a,uint32(b)+20))
k1=int64(*_u32(a,uint32(l6)+4))
k2=int64(*_u32(a,uint32(b)+16))
k3=int64(*_u32(a,uint32(l6)+8))
k4=int64(*_u32(a,uint32(b)+12))
k5=int64(*_u32(a,uint32(l6)+12))
k6=int64(*_u32(a,uint32(b)+8))
k7=int64(*_u32(a,uint32(l6)+16))
k8=int64(*_u32(a,uint32(b)+4))
k9=int64(*_u32(a,uint32(l6)+20))
eJ=base.B2i32(uint32(bp)<uint32(eH))+base.B2i32(uint32(bq)<uint32(bp))+base.B2i32(uint32(br)<uint32(bq))+base.B2i32(uint32(bs)<uint32(br))+base.B2i32(uint32(eI)<uint32(bs))
bt=eJ+base.I32_wrap_i64(int64(uint64(g3)>>(uint(c)%64)))
bu=bt+base.I32_wrap_i64(int64(uint64(g4)>>(uint(c)%64)))
bv=bu+base.I32_wrap_i64(int64(uint64(g5)>>(uint(c)%64)))
bw=bv+base.I32_wrap_i64(int64(uint64(g6)>>(uint(c)%64)))
bx=bw+base.I32_wrap_i64(int64(uint64(g7)>>(uint(c)%64)))
eK=bx+base.I32_wrap_i64(int64(uint64(g8)>>(uint(c)%64)))
la=int64(*_u32(a,uint32(b)))
lb=int64(*_u32(a,uint32(l6)+24))
g9=base.I64_extend_i32_u(eK)+la*lb
ha=k8*k9+g9&e
hb=k6*k7+ha&e
hc=k4*k5+hb&e
hd=k2*k3+hc&e
he=k0*k1+hd&e
hf=kY*kZ+he&e
*_u32(a,uint32(h)+24)=uint32(hf)
lc=int64(*_u32(a,uint32(b)))
ld=int64(*_u32(a,uint32(l6)+28))
le=int64(*_u32(a,uint32(b)+4))
lf=int64(*_u32(a,uint32(l6)+24))
lg=int64(*_u32(a,uint32(b)+8))
lh=int64(*_u32(a,uint32(l6)+20))
li=int64(*_u32(a,uint32(b)+12))
lj=int64(*_u32(a,uint32(l6)+16))
lk=int64(*_u32(a,uint32(b)+16))
ll=int64(*_u32(a,uint32(l6)+12))
lm=int64(*_u32(a,uint32(b)+20))
ln=int64(*_u32(a,uint32(l6)+8))
lo=int64(*_u32(a,uint32(b)+24))
lp=int64(*_u32(a,uint32(l6)+4))
eL=base.B2i32(uint32(bt)<uint32(eJ))+base.B2i32(uint32(bu)<uint32(bt))+base.B2i32(uint32(bv)<uint32(bu))+base.B2i32(uint32(bw)<uint32(bv))+base.B2i32(uint32(bx)<uint32(bw))+base.B2i32(uint32(eK)<uint32(bx))
by=eL+base.I32_wrap_i64(int64(uint64(g9)>>(uint(c)%64)))
bz=by+base.I32_wrap_i64(int64(uint64(ha)>>(uint(c)%64)))
bA=bz+base.I32_wrap_i64(int64(uint64(hb)>>(uint(c)%64)))
bB=bA+base.I32_wrap_i64(int64(uint64(hc)>>(uint(c)%64)))
bC=bB+base.I32_wrap_i64(int64(uint64(hd)>>(uint(c)%64)))
bD=bC+base.I32_wrap_i64(int64(uint64(he)>>(uint(c)%64)))
eM=bD+base.I32_wrap_i64(int64(uint64(hf)>>(uint(c)%64)))
lq=int64(*_u32(a,uint32(b)+28))
lr=int64(*_u32(a,uint32(l6)))
hg=base.I64_extend_i32_u(eM)+lq*lr
hh=lo*lp+hg&e
hi=lm*ln+hh&e
hj=lk*ll+hi&e
hk=li*lj+hj&e
hl=lg*lh+hk&e
hm=le*lf+hl&e
hn=lc*ld+hm&e
*_u32(a,uint32(h)+28)=uint32(hn)
ls=int64(*_u32(a,uint32(b)+28))
lt=int64(*_u32(a,uint32(l6)+4))
lu=int64(*_u32(a,uint32(b)+24))
lv=int64(*_u32(a,uint32(l6)+8))
lw=int64(*_u32(a,uint32(b)+20))
lx=int64(*_u32(a,uint32(l6)+12))
ly=int64(*_u32(a,uint32(b)+16))
lz=int64(*_u32(a,uint32(l6)+16))
lA=int64(*_u32(a,uint32(b)+12))
lB=int64(*_u32(a,uint32(l6)+20))
lC=int64(*_u32(a,uint32(b)+8))
lD=int64(*_u32(a,uint32(l6)+24))
eN=base.B2i32(uint32(by)<uint32(eL))+base.B2i32(uint32(bz)<uint32(by))+base.B2i32(uint32(bA)<uint32(bz))+base.B2i32(uint32(bB)<uint32(bA))+base.B2i32(uint32(bC)<uint32(bB))+base.B2i32(uint32(bD)<uint32(bC))+base.B2i32(uint32(eM)<uint32(bD))
bE=eN+base.I32_wrap_i64(int64(uint64(hg)>>(uint(c)%64)))
bF=bE+base.I32_wrap_i64(int64(uint64(hh)>>(uint(c)%64)))
bG=bF+base.I32_wrap_i64(int64(uint64(hi)>>(uint(c)%64)))
bH=bG+base.I32_wrap_i64(int64(uint64(hj)>>(uint(c)%64)))
bI=bH+base.I32_wrap_i64(int64(uint64(hk)>>(uint(c)%64)))
bJ=bI+base.I32_wrap_i64(int64(uint64(hl)>>(uint(c)%64)))
bK=bJ+base.I32_wrap_i64(int64(uint64(hm)>>(uint(c)%64)))
eO=bK+base.I32_wrap_i64(int64(uint64(hn)>>(uint(c)%64)))
lE=int64(*_u32(a,uint32(b)+4))
lF=int64(*_u32(a,uint32(l6)+28))
ho=base.I64_extend_i32_u(eO)+lE*lF
hp=lC*lD+ho&e
hq=lA*lB+hp&e
hr=ly*lz+hq&e
hs=lw*lx+hr&e
ht=lu*lv+hs&e
hu=ls*lt+ht&e
*_u32(a,uint32(h)+32)=uint32(hu)
lG=int64(*_u32(a,uint32(b)+8))
lH=int64(*_u32(a,uint32(l6)+28))
lI=int64(*_u32(a,uint32(b)+12))
lJ=int64(*_u32(a,uint32(l6)+24))
lK=int64(*_u32(a,uint32(b)+16))
lL=int64(*_u32(a,uint32(l6)+20))
lM=int64(*_u32(a,uint32(b)+20))
lN=int64(*_u32(a,uint32(l6)+16))
lO=int64(*_u32(a,uint32(b)+24))
lP=int64(*_u32(a,uint32(l6)+12))
eP=base.B2i32(uint32(bE)<uint32(eN))+base.B2i32(uint32(bF)<uint32(bE))+base.B2i32(uint32(bG)<uint32(bF))+base.B2i32(uint32(bH)<uint32(bG))+base.B2i32(uint32(bI)<uint32(bH))+base.B2i32(uint32(bJ)<uint32(bI))+base.B2i32(uint32(bK)<uint32(bJ))+base.B2i32(uint32(eO)<uint32(bK))
bL=eP+base.I32_wrap_i64(int64(uint64(ho)>>(uint(c)%64)))
bM=bL+base.I32_wrap_i64(int64(uint64(hp)>>(uint(c)%64)))
bN=bM+base.I32_wrap_i64(int64(uint64(hq)>>(uint(c)%64)))
bO=bN+base.I32_wrap_i64(int64(uint64(hr)>>(uint(c)%64)))
bP=bO+base.I32_wrap_i64(int64(uint64(hs)>>(uint(c)%64)))
bQ=bP+base.I32_wrap_i64(int64(uint64(ht)>>(uint(c)%64)))
eQ=bQ+base.I32_wrap_i64(int64(uint64(hu)>>(uint(c)%64)))
lQ=int64(*_u32(a,uint32(b)+28))
lR=int64(*_u32(a,uint32(l6)+8))
hv=base.I64_extend_i32_u(eQ)+lQ*lR
hw=lO*lP+hv&e
hx=lM*lN+hw&e
hy=lK*lL+hx&e
hz=lI*lJ+hy&e
hA=lG*lH+hz&e
*_u32(a,uint32(h)+36)=uint32(hA)
lS=int64(*_u32(a,uint32(b)+28))
lT=int64(*_u32(a,uint32(l6)+12))
lU=int64(*_u32(a,uint32(b)+24))
lV=int64(*_u32(a,uint32(l6)+16))
lW=int64(*_u32(a,uint32(b)+20))
lX=int64(*_u32(a,uint32(l6)+20))
lY=int64(*_u32(a,uint32(b)+16))
lZ=int64(*_u32(a,uint32(l6)+24))
eR=base.B2i32(uint32(bL)<uint32(eP))+base.B2i32(uint32(bM)<uint32(bL))+base.B2i32(uint32(bN)<uint32(bM))+base.B2i32(uint32(bO)<uint32(bN))+base.B2i32(uint32(bP)<uint32(bO))+base.B2i32(uint32(bQ)<uint32(bP))+base.B2i32(uint32(eQ)<uint32(bQ))
bR=eR+base.I32_wrap_i64(int64(uint64(hv)>>(uint(c)%64)))
bS=bR+base.I32_wrap_i64(int64(uint64(hw)>>(uint(c)%64)))
bT=bS+base.I32_wrap_i64(int64(uint64(hx)>>(uint(c)%64)))
bU=bT+base.I32_wrap_i64(int64(uint64(hy)>>(uint(c)%64)))
bV=bU+base.I32_wrap_i64(int64(uint64(hz)>>(uint(c)%64)))
eS=bV+base.I32_wrap_i64(int64(uint64(hA)>>(uint(c)%64)))
l7=int64(*_u32(a,uint32(b)+12))
l8=int64(*_u32(a,uint32(l6)+28))
hB=base.I64_extend_i32_u(eS)+l7*l8
hC=lY*lZ+hB&e
hD=lW*lX+hC&e
hE=lU*lV+hD&e
hF=lS*lT+hE&e
*_u32(a,uint32(h)+40)=uint32(hF)
l9=int64(*_u32(a,uint32(b)+16))
ma=int64(*_u32(a,uint32(l6)+28))
mb=int64(*_u32(a,uint32(b)+20))
mc=int64(*_u32(a,uint32(l6)+24))
md=int64(*_u32(a,uint32(b)+24))
me=int64(*_u32(a,uint32(l6)+20))
eT=base.B2i32(uint32(bR)<uint32(eR))+base.B2i32(uint32(bS)<uint32(bR))+base.B2i32(uint32(bT)<uint32(bS))+base.B2i32(uint32(bU)<uint32(bT))+base.B2i32(uint32(bV)<uint32(bU))+base.B2i32(uint32(eS)<uint32(bV))
bW=eT+base.I32_wrap_i64(int64(uint64(hB)>>(uint(c)%64)))
bX=bW+base.I32_wrap_i64(int64(uint64(hC)>>(uint(c)%64)))
bY=bX+base.I32_wrap_i64(int64(uint64(hD)>>(uint(c)%64)))
bZ=bY+base.I32_wrap_i64(int64(uint64(hE)>>(uint(c)%64)))
eU=bZ+base.I32_wrap_i64(int64(uint64(hF)>>(uint(c)%64)))
mf=int64(*_u32(a,uint32(b)+28))
mg=int64(*_u32(a,uint32(l6)+16))
hG=base.I64_extend_i32_u(eU)+mf*mg
hH=md*me+hG&e
hI=mb*mc+hH&e
hJ=l9*ma+hI&e
*_u32(a,uint32(h)+44)=uint32(hJ)
mh=int64(*_u32(a,uint32(b)+28))
mi=int64(*_u32(a,uint32(l6)+20))
mj=int64(*_u32(a,uint32(b)+24))
mk=int64(*_u32(a,uint32(l6)+24))
eV=base.B2i32(uint32(bW)<uint32(eT))+base.B2i32(uint32(bX)<uint32(bW))+base.B2i32(uint32(bY)<uint32(bX))+base.B2i32(uint32(bZ)<uint32(bY))+base.B2i32(uint32(eU)<uint32(bZ))
b0=eV+base.I32_wrap_i64(int64(uint64(hG)>>(uint(c)%64)))
b1=b0+base.I32_wrap_i64(int64(uint64(hH)>>(uint(c)%64)))
b2=b1+base.I32_wrap_i64(int64(uint64(hI)>>(uint(c)%64)))
eW=b2+base.I32_wrap_i64(int64(uint64(hJ)>>(uint(c)%64)))
ml=int64(*_u32(a,uint32(b)+20))
mm=int64(*_u32(a,uint32(l6)+28))
hK=base.I64_extend_i32_u(eW)+ml*mm
hL=mj*mk+hK&e
hM=mh*mi+hL&e
*_u32(a,uint32(h)+48)=uint32(hM)
mn=int64(*_u32(a,uint32(b)+24))
mo=int64(*_u32(a,uint32(l6)+28))
eX=base.B2i32(uint32(b0)<uint32(eV))+base.B2i32(uint32(b1)<uint32(b0))+base.B2i32(uint32(b2)<uint32(b1))+base.B2i32(uint32(eW)<uint32(b2))
b3=eX+base.I32_wrap_i64(int64(uint64(hK)>>(uint(c)%64)))
b4=b3+base.I32_wrap_i64(int64(uint64(hL)>>(uint(c)%64)))
eY=b4+base.I32_wrap_i64(int64(uint64(hM)>>(uint(c)%64)))
mp=int64(*_u32(a,uint32(b)+28))
mq=int64(*_u32(a,uint32(l6)+24))
hN=base.I64_extend_i32_u(eY)+mp*mq
hO=mn*mo+hN&e
*_u32(a,uint32(h)+52)=uint32(hO)
mr=int64(*_u32(a,uint32(b)+28))
ms=int64(*_u32(a,uint32(l6)+28))
eZ=base.B2i32(uint32(b3)<uint32(eX))+base.B2i32(uint32(b4)<uint32(b3))+base.B2i32(uint32(eY)<uint32(b4))
b5=eZ+base.I32_wrap_i64(int64(uint64(hN)>>(uint(c)%64)))
e0=b5+base.I32_wrap_i64(int64(uint64(hO)>>(uint(c)%64)))
hP=mr*ms+base.I64_extend_i32_u(e0)
*_u32(a,uint32(h)+56)=uint32(hP)
*_i32(a,uint32(h)+60)=base.I32_wrap_i64(int64(uint64(hP)>>(uint(c)%64)))+(base.B2i32(uint32(b5)<uint32(eZ))+base.B2i32(uint32(e0)<uint32(b5)))
mt=int64(*_u32(a,uint32(l2)))
mu=int64(*_u32(a,uint32(l1)))
hQ=mt*mu
*_u32(a,uint32(l0))=uint32(hQ)
mv=int64(*_u32(a,uint32(l2)))
mw=int64(*_u32(a,uint32(l1)+4))
mx=int64(*_u32(a,uint32(l2)+4))
my=int64(*_u32(a,uint32(l1)))
d=32
hR=mx*my+int64(uint64(hQ)>>(uint(d)%64))
f=4294967295
hS=mv*mw+hR&f
*_u32(a,uint32(l0)+4)=uint32(hS)
mz=int64(*_u32(a,uint32(l2)+8))
mA=int64(*_u32(a,uint32(l1)))
mB=int64(*_u32(a,uint32(l2)+4))
mC=int64(*_u32(a,uint32(l1)+4))
e1=base.I32_wrap_i64(int64(uint64(hS)>>(uint(d)%64)))
e2=e1+base.I32_wrap_i64(int64(uint64(hR)>>(uint(d)%64)))
mD=int64(*_u32(a,uint32(l2)))
mE=int64(*_u32(a,uint32(l1)+8))
hT=base.I64_extend_i32_u(e2)+mD*mE
hU=mB*mC+hT&f
hV=mz*mA+hU&f
*_u32(a,uint32(l0)+8)=uint32(hV)
mF=int64(*_u32(a,uint32(l2)))
mG=int64(*_u32(a,uint32(l1)+12))
mH=int64(*_u32(a,uint32(l2)+4))
mI=int64(*_u32(a,uint32(l1)+8))
mJ=int64(*_u32(a,uint32(l2)+8))
mK=int64(*_u32(a,uint32(l1)+4))
e3=base.I32_wrap_i64(int64(uint64(hT)>>(uint(d)%64)))
b6=e3+base.B2i32(uint32(e2)<uint32(e1))
b7=b6+base.I32_wrap_i64(int64(uint64(hU)>>(uint(d)%64)))
e4=b7+base.I32_wrap_i64(int64(uint64(hV)>>(uint(d)%64)))
mL=int64(*_u32(a,uint32(l2)+12))
mM=int64(*_u32(a,uint32(l1)))
hW=base.I64_extend_i32_u(e4)+mL*mM
hX=mJ*mK+hW&f
hY=mH*mI+hX&f
hZ=mF*mG+hY&f
*_u32(a,uint32(l0)+12)=uint32(hZ)
mN=int64(*_u32(a,uint32(l2)+16))
mO=int64(*_u32(a,uint32(l1)))
mP=int64(*_u32(a,uint32(l2)+12))
mQ=int64(*_u32(a,uint32(l1)+4))
mR=int64(*_u32(a,uint32(l2)+8))
mS=int64(*_u32(a,uint32(l1)+8))
mT=int64(*_u32(a,uint32(l2)+4))
mU=int64(*_u32(a,uint32(l1)+12))
e5=base.B2i32(uint32(b6)<uint32(e3))+base.B2i32(uint32(b7)<uint32(b6))+base.B2i32(uint32(e4)<uint32(b7))
b8=e5+base.I32_wrap_i64(int64(uint64(hW)>>(uint(d)%64)))
b9=b8+base.I32_wrap_i64(int64(uint64(hX)>>(uint(d)%64)))
ca=b9+base.I32_wrap_i64(int64(uint64(hY)>>(uint(d)%64)))
e6=ca+base.I32_wrap_i64(int64(uint64(hZ)>>(uint(d)%64)))
mV=int64(*_u32(a,uint32(l2)))
mW=int64(*_u32(a,uint32(l1)+16))
h0=base.I64_extend_i32_u(e6)+mV*mW
h1=mT*mU+h0&f
h2=mR*mS+h1&f
h3=mP*mQ+h2&f
h4=mN*mO+h3&f
*_u32(a,uint32(l0)+16)=uint32(h4)
mX=int64(*_u32(a,uint32(l2)))
mY=int64(*_u32(a,uint32(l1)+20))
mZ=int64(*_u32(a,uint32(l2)+4))
m0=int64(*_u32(a,uint32(l1)+16))
m1=int64(*_u32(a,uint32(l2)+8))
m2=int64(*_u32(a,uint32(l1)+12))
m3=int64(*_u32(a,uint32(l2)+12))
m4=int64(*_u32(a,uint32(l1)+8))
m5=int64(*_u32(a,uint32(l2)+16))
m6=int64(*_u32(a,uint32(l1)+4))
e7=base.B2i32(uint32(b8)<uint32(e5))+base.B2i32(uint32(b9)<uint32(b8))+base.B2i32(uint32(ca)<uint32(b9))+base.B2i32(uint32(e6)<uint32(ca))
cb=e7+base.I32_wrap_i64(int64(uint64(h0)>>(uint(d)%64)))
cc=cb+base.I32_wrap_i64(int64(uint64(h1)>>(uint(d)%64)))
cd=cc+base.I32_wrap_i64(int64(uint64(h2)>>(uint(d)%64)))
ce=cd+base.I32_wrap_i64(int64(uint64(h3)>>(uint(d)%64)))
e8=ce+base.I32_wrap_i64(int64(uint64(h4)>>(uint(d)%64)))
m7=int64(*_u32(a,uint32(l2)+20))
m8=int64(*_u32(a,uint32(l1)))
h5=base.I64_extend_i32_u(e8)+m7*m8
h6=m5*m6+h5&f
h7=m3*m4+h6&f
h8=m1*m2+h7&f
h9=mZ*m0+h8&f
ia=mX*mY+h9&f
*_u32(a,uint32(l0)+20)=uint32(ia)
m9=int64(*_u32(a,uint32(l2)+24))
na=int64(*_u32(a,uint32(l1)))
nb=int64(*_u32(a,uint32(l2)+20))
nc=int64(*_u32(a,uint32(l1)+4))
nd=int64(*_u32(a,uint32(l2)+16))
ne=int64(*_u32(a,uint32(l1)+8))
nf=int64(*_u32(a,uint32(l2)+12))
ng=int64(*_u32(a,uint32(l1)+12))
nh=int64(*_u32(a,uint32(l2)+8))
ni=int64(*_u32(a,uint32(l1)+16))
nj=int64(*_u32(a,uint32(l2)+4))
nk=int64(*_u32(a,uint32(l1)+20))
e9=base.B2i32(uint32(cb)<uint32(e7))+base.B2i32(uint32(cc)<uint32(cb))+base.B2i32(uint32(cd)<uint32(cc))+base.B2i32(uint32(ce)<uint32(cd))+base.B2i32(uint32(e8)<uint32(ce))
cf=e9+base.I32_wrap_i64(int64(uint64(h5)>>(uint(d)%64)))
cg=cf+base.I32_wrap_i64(int64(uint64(h6)>>(uint(d)%64)))
ch=cg+base.I32_wrap_i64(int64(uint64(h7)>>(uint(d)%64)))
ci=ch+base.I32_wrap_i64(int64(uint64(h8)>>(uint(d)%64)))
cj=ci+base.I32_wrap_i64(int64(uint64(h9)>>(uint(d)%64)))
fa=cj+base.I32_wrap_i64(int64(uint64(ia)>>(uint(d)%64)))
nl=int64(*_u32(a,uint32(l2)))
nm=int64(*_u32(a,uint32(l1)+24))
ib=base.I64_extend_i32_u(fa)+nl*nm
ic=nj*nk+ib&f
id=nh*ni+ic&f
ie=nf*ng+id&f
ig=nd*ne+ie&f
ih=nb*nc+ig&f
ii=m9*na+ih&f
*_u32(a,uint32(l0)+24)=uint32(ii)
nn=int64(*_u32(a,uint32(l2)))
no=int64(*_u32(a,uint32(l1)+28))
np=int64(*_u32(a,uint32(l2)+4))
nq=int64(*_u32(a,uint32(l1)+24))
nr=int64(*_u32(a,uint32(l2)+8))
ns=int64(*_u32(a,uint32(l1)+20))
nt=int64(*_u32(a,uint32(l2)+12))
nu=int64(*_u32(a,uint32(l1)+16))
nv=int64(*_u32(a,uint32(l2)+16))
nw=int64(*_u32(a,uint32(l1)+12))
nx=int64(*_u32(a,uint32(l2)+20))
ny=int64(*_u32(a,uint32(l1)+8))
nz=int64(*_u32(a,uint32(l2)+24))
nA=int64(*_u32(a,uint32(l1)+4))
fb=base.B2i32(uint32(cf)<uint32(e9))+base.B2i32(uint32(cg)<uint32(cf))+base.B2i32(uint32(ch)<uint32(cg))+base.B2i32(uint32(ci)<uint32(ch))+base.B2i32(uint32(cj)<uint32(ci))+base.B2i32(uint32(fa)<uint32(cj))
ck=fb+base.I32_wrap_i64(int64(uint64(ib)>>(uint(d)%64)))
cl=ck+base.I32_wrap_i64(int64(uint64(ic)>>(uint(d)%64)))
cm=cl+base.I32_wrap_i64(int64(uint64(id)>>(uint(d)%64)))
cn=cm+base.I32_wrap_i64(int64(uint64(ie)>>(uint(d)%64)))
co=cn+base.I32_wrap_i64(int64(uint64(ig)>>(uint(d)%64)))
cp=co+base.I32_wrap_i64(int64(uint64(ih)>>(uint(d)%64)))
fc=cp+base.I32_wrap_i64(int64(uint64(ii)>>(uint(d)%64)))
nB=int64(*_u32(a,uint32(l2)+28))
nC=int64(*_u32(a,uint32(l1)))
ij=base.I64_extend_i32_u(fc)+nB*nC
ik=nz*nA+ij&f
il=nx*ny+ik&f
im=nv*nw+il&f
in=nt*nu+im&f
io=nr*ns+in&f
ip=np*nq+io&f
iq=nn*no+ip&f
*_u32(a,uint32(l0)+28)=uint32(iq)
nD=int64(*_u32(a,uint32(l2)+28))
nE=int64(*_u32(a,uint32(l1)+4))
nF=int64(*_u32(a,uint32(l2)+24))
nG=int64(*_u32(a,uint32(l1)+8))
nH=int64(*_u32(a,uint32(l2)+20))
nI=int64(*_u32(a,uint32(l1)+12))
nJ=int64(*_u32(a,uint32(l2)+16))
nK=int64(*_u32(a,uint32(l1)+16))
nL=int64(*_u32(a,uint32(l2)+12))
nM=int64(*_u32(a,uint32(l1)+20))
nN=int64(*_u32(a,uint32(l2)+8))
nO=int64(*_u32(a,uint32(l1)+24))
fd=base.B2i32(uint32(ck)<uint32(fb))+base.B2i32(uint32(cl)<uint32(ck))+base.B2i32(uint32(cm)<uint32(cl))+base.B2i32(uint32(cn)<uint32(cm))+base.B2i32(uint32(co)<uint32(cn))+base.B2i32(uint32(cp)<uint32(co))+base.B2i32(uint32(fc)<uint32(cp))
cq=fd+base.I32_wrap_i64(int64(uint64(ij)>>(uint(d)%64)))
cr=cq+base.I32_wrap_i64(int64(uint64(ik)>>(uint(d)%64)))
cs=cr+base.I32_wrap_i64(int64(uint64(il)>>(uint(d)%64)))
ct=cs+base.I32_wrap_i64(int64(uint64(im)>>(uint(d)%64)))
cu=ct+base.I32_wrap_i64(int64(uint64(in)>>(uint(d)%64)))
cv=cu+base.I32_wrap_i64(int64(uint64(io)>>(uint(d)%64)))
cw=cv+base.I32_wrap_i64(int64(uint64(ip)>>(uint(d)%64)))
fe=cw+base.I32_wrap_i64(int64(uint64(iq)>>(uint(d)%64)))
nP=int64(*_u32(a,uint32(l2)+4))
nQ=int64(*_u32(a,uint32(l1)+28))
ir=base.I64_extend_i32_u(fe)+nP*nQ
is=nN*nO+ir&f
it=nL*nM+is&f
iu=nJ*nK+it&f
iv=nH*nI+iu&f
iw=nF*nG+iv&f
ix=nD*nE+iw&f
*_u32(a,uint32(l0)+32)=uint32(ix)
nR=int64(*_u32(a,uint32(l2)+8))
nS=int64(*_u32(a,uint32(l1)+28))
nT=int64(*_u32(a,uint32(l2)+12))
nU=int64(*_u32(a,uint32(l1)+24))
nV=int64(*_u32(a,uint32(l2)+16))
nW=int64(*_u32(a,uint32(l1)+20))
nX=int64(*_u32(a,uint32(l2)+20))
nY=int64(*_u32(a,uint32(l1)+16))
nZ=int64(*_u32(a,uint32(l2)+24))
n0=int64(*_u32(a,uint32(l1)+12))
ff=base.B2i32(uint32(cq)<uint32(fd))+base.B2i32(uint32(cr)<uint32(cq))+base.B2i32(uint32(cs)<uint32(cr))+base.B2i32(uint32(ct)<uint32(cs))+base.B2i32(uint32(cu)<uint32(ct))+base.B2i32(uint32(cv)<uint32(cu))+base.B2i32(uint32(cw)<uint32(cv))+base.B2i32(uint32(fe)<uint32(cw))
cx=ff+base.I32_wrap_i64(int64(uint64(ir)>>(uint(d)%64)))
cy=cx+base.I32_wrap_i64(int64(uint64(is)>>(uint(d)%64)))
cz=cy+base.I32_wrap_i64(int64(uint64(it)>>(uint(d)%64)))
cA=cz+base.I32_wrap_i64(int64(uint64(iu)>>(uint(d)%64)))
cB=cA+base.I32_wrap_i64(int64(uint64(iv)>>(uint(d)%64)))
cC=cB+base.I32_wrap_i64(int64(uint64(iw)>>(uint(d)%64)))
fg=cC+base.I32_wrap_i64(int64(uint64(ix)>>(uint(d)%64)))
n1=int64(*_u32(a,uint32(l2)+28))
n2=int64(*_u32(a,uint32(l1)+8))
iy=base.I64_extend_i32_u(fg)+n1*n2
iz=nZ*n0+iy&f
iA=nX*nY+iz&f
iB=nV*nW+iA&f
iC=nT*nU+iB&f
iD=nR*nS+iC&f
*_u32(a,uint32(l0)+36)=uint32(iD)
n3=int64(*_u32(a,uint32(l2)+28))
n4=int64(*_u32(a,uint32(l1)+12))
n5=int64(*_u32(a,uint32(l2)+24))
n6=int64(*_u32(a,uint32(l1)+16))
n7=int64(*_u32(a,uint32(l2)+20))
n8=int64(*_u32(a,uint32(l1)+20))
n9=int64(*_u32(a,uint32(l2)+16))
oa=int64(*_u32(a,uint32(l1)+24))
fh=base.B2i32(uint32(cx)<uint32(ff))+base.B2i32(uint32(cy)<uint32(cx))+base.B2i32(uint32(cz)<uint32(cy))+base.B2i32(uint32(cA)<uint32(cz))+base.B2i32(uint32(cB)<uint32(cA))+base.B2i32(uint32(cC)<uint32(cB))+base.B2i32(uint32(fg)<uint32(cC))
cD=fh+base.I32_wrap_i64(int64(uint64(iy)>>(uint(d)%64)))
cE=cD+base.I32_wrap_i64(int64(uint64(iz)>>(uint(d)%64)))
cF=cE+base.I32_wrap_i64(int64(uint64(iA)>>(uint(d)%64)))
cG=cF+base.I32_wrap_i64(int64(uint64(iB)>>(uint(d)%64)))
cH=cG+base.I32_wrap_i64(int64(uint64(iC)>>(uint(d)%64)))
fi=cH+base.I32_wrap_i64(int64(uint64(iD)>>(uint(d)%64)))
ob=int64(*_u32(a,uint32(l2)+12))
oc=int64(*_u32(a,uint32(l1)+28))
iE=base.I64_extend_i32_u(fi)+ob*oc
iF=n9*oa+iE&f
iG=n7*n8+iF&f
iH=n5*n6+iG&f
iI=n3*n4+iH&f
*_u32(a,uint32(l0)+40)=uint32(iI)
od=int64(*_u32(a,uint32(l2)+16))
oe=int64(*_u32(a,uint32(l1)+28))
of=int64(*_u32(a,uint32(l2)+20))
og=int64(*_u32(a,uint32(l1)+24))
oh=int64(*_u32(a,uint32(l2)+24))
oi=int64(*_u32(a,uint32(l1)+20))
fj=base.B2i32(uint32(cD)<uint32(fh))+base.B2i32(uint32(cE)<uint32(cD))+base.B2i32(uint32(cF)<uint32(cE))+base.B2i32(uint32(cG)<uint32(cF))+base.B2i32(uint32(cH)<uint32(cG))+base.B2i32(uint32(fi)<uint32(cH))
cI=fj+base.I32_wrap_i64(int64(uint64(iE)>>(uint(d)%64)))
cJ=cI+base.I32_wrap_i64(int64(uint64(iF)>>(uint(d)%64)))
cK=cJ+base.I32_wrap_i64(int64(uint64(iG)>>(uint(d)%64)))
cL=cK+base.I32_wrap_i64(int64(uint64(iH)>>(uint(d)%64)))
fk=cL+base.I32_wrap_i64(int64(uint64(iI)>>(uint(d)%64)))
oj=int64(*_u32(a,uint32(l2)+28))
ok=int64(*_u32(a,uint32(l1)+16))
iJ=base.I64_extend_i32_u(fk)+oj*ok
iK=oh*oi+iJ&f
iL=of*og+iK&f
iM=od*oe+iL&f
*_u32(a,uint32(l0)+44)=uint32(iM)
ol=int64(*_u32(a,uint32(l2)+28))
om=int64(*_u32(a,uint32(l1)+20))
on=int64(*_u32(a,uint32(l2)+24))
oo=int64(*_u32(a,uint32(l1)+24))
fl=base.B2i32(uint32(cI)<uint32(fj))+base.B2i32(uint32(cJ)<uint32(cI))+base.B2i32(uint32(cK)<uint32(cJ))+base.B2i32(uint32(cL)<uint32(cK))+base.B2i32(uint32(fk)<uint32(cL))
cM=fl+base.I32_wrap_i64(int64(uint64(iJ)>>(uint(d)%64)))
cN=cM+base.I32_wrap_i64(int64(uint64(iK)>>(uint(d)%64)))
cO=cN+base.I32_wrap_i64(int64(uint64(iL)>>(uint(d)%64)))
fm=cO+base.I32_wrap_i64(int64(uint64(iM)>>(uint(d)%64)))
op=int64(*_u32(a,uint32(l2)+20))
oq=int64(*_u32(a,uint32(l1)+28))
iN=base.I64_extend_i32_u(fm)+op*oq
iO=on*oo+iN&f
iP=ol*om+iO&f
*_u32(a,uint32(l0)+48)=uint32(iP)
or=int64(*_u32(a,uint32(l2)+24))
os=int64(*_u32(a,uint32(l1)+28))
fn=base.B2i32(uint32(cM)<uint32(fl))+base.B2i32(uint32(cN)<uint32(cM))+base.B2i32(uint32(cO)<uint32(cN))+base.B2i32(uint32(fm)<uint32(cO))
cP=fn+base.I32_wrap_i64(int64(uint64(iN)>>(uint(d)%64)))
cQ=cP+base.I32_wrap_i64(int64(uint64(iO)>>(uint(d)%64)))
fo=cQ+base.I32_wrap_i64(int64(uint64(iP)>>(uint(d)%64)))
ot=int64(*_u32(a,uint32(l2)+28))
ou=int64(*_u32(a,uint32(l1)+24))
iQ=base.I64_extend_i32_u(fo)+ot*ou
iR=or*os+iQ&f
*_u32(a,uint32(l0)+52)=uint32(iR)
ov=int64(*_u32(a,uint32(l2)+28))
ow=int64(*_u32(a,uint32(l1)+28))
fp=base.B2i32(uint32(cP)<uint32(fn))+base.B2i32(uint32(cQ)<uint32(cP))+base.B2i32(uint32(fo)<uint32(cQ))
cR=fp+base.I32_wrap_i64(int64(uint64(iQ)>>(uint(d)%64)))
fq=cR+base.I32_wrap_i64(int64(uint64(iR)>>(uint(d)%64)))
iS=ov*ow+base.I64_extend_i32_u(fq)
*_u32(a,uint32(l0)+56)=uint32(iS)
*_i32(a,uint32(l0)+60)=base.I32_wrap_i64(int64(uint64(iS)>>(uint(d)%64)))+(base.B2i32(uint32(cR)<uint32(fp))+base.B2i32(uint32(fq)<uint32(cR)))
z=l0+eA
if l5<=l4{goto aF
}
an=l4
v=j
r=l5
cS=i
aG:if an<=0{goto aH
}
fr=z+r<<2
jV= *_i32(a,uint32(cS))
jW=Fn17290(m,z,v,r,jV)
a=m.M
*_i32(a,uint32(fr))=jW
if an==1{goto c
}
A=an
R=0
aI:ao=R+fr
cT=4
cU=z+R
ap=R+cS
jX= *_i32(a,uint32(ap+cT))
jY=Fn17289(m,cU+cT,v,r,jX)
a=m.M
*_i32(a,uint32(ao+cT))=jY
if A==2{goto c
}
cV=8
jZ= *_i32(a,uint32(ap+cV))
j0=Fn17289(m,cU+cV,v,r,jZ)
a=m.M
*_i32(a,uint32(ao+cV))=j0
if uint32(A)<4{goto c
}
cW=12
j1= *_i32(a,uint32(ap+cW))
j2=Fn17289(m,cU+cW,v,r,j1)
a=m.M
*_i32(a,uint32(ao+cW))=j2
if A==4{goto c
}
cX=16
fs=R+cX
j3= *_i32(a,uint32(ap+cX))
j4=Fn17289(m,fs+z,v,r,j3)
a=m.M
*_i32(a,uint32(ao+cX))=j4
if 5<uint32(A){A=A-4
R=fs
goto aI
}
c:ft=64-(l4+l5)<<2
if ft==0{goto a
}
fu=2
base.MemoryFill(m,z+l4<<(uint(fu)%32)+l5<<(uint(fu)%32),int32(0),ft)
goto a
aF:an=l5
v=i
r=l4
cS=j
goto aG
aH:jU=Fn17290(m,z,v,r,0)
a=m.M
goto c
E:ar=l4
goto F
G:fw=l0+cY
Fn17378(m,fw,i,j,n,l4-n,l5-n,B)
a=m.M
fx=l3&2147483646
fy=(g-fx)<<2
if fy==0{goto a
}
base.MemoryFill(m,fw+fx<<2,int32(0),fy)
goto a
H:Fn17380(m,k,i,j,n,l4-n,l5-n,B)
a=m.M
fz=(g-(l4+l5))<<2
if fz==0{goto a
}
fA=2
base.MemoryFill(m,k+l4<<(uint(fA)%32)+l5<<(uint(fA)%32),int32(0),fz)
goto a
I:base.MemoryFill(m,k,int32(0),fB)
goto J
l:fE=n
aJ:l=base.I32_div_s(fE,int32(2))
if l<ar{goto aK
}
if base.B2i32(l!=l4)&base.B2i32(l!=l5)!=0{fE=l
goto aJ
}
Fn17378(m,k,i,j,l,l4-l,l5-l,B)
a=m.M
goto a
K:as=l5
w=i
s=l4
cZ=j
goto L
M:j5=Fn17290(m,k,w,s,0)
a=m.M
goto a
aK:Fn17380(m,k,i,j,l,l4-l,l5-l,B)
a=m.M
goto a
O:df=0
goto T
P:D=l6
E=l0
F=fG
fI=g
iU=iT
aL:ox=int64(*_u32(a,uint32(F)))
oy=int64(*_u32(a,uint32(E)))
iV=ox+(iU+oy)
*_u32(a,uint32(D))=uint32(iV)
T=4
oz=int64(*_u32(a,uint32(F+T)))
oA=int64(*_u32(a,uint32(E+T)))
aY=32
iW=oz+oA+int64(uint64(iV)>>(uint(aY)%64))
*_u32(a,uint32(D+T))=uint32(iW)
c5=8
oB=int64(*_u32(a,uint32(F+c5)))
oC=int64(*_u32(a,uint32(E+c5)))
iX=oB+oC+int64(uint64(iW)>>(uint(aY)%64))
*_u32(a,uint32(D+c5))=uint32(iX)
c6=12
oD=int64(*_u32(a,uint32(F+c6)))
oE=int64(*_u32(a,uint32(E+c6)))
iY=oD+oE+int64(uint64(iX)>>(uint(aY)%64))
*_u32(a,uint32(D+c6))=uint32(iY)
dQ=int64(uint64(iY)>>(uint(aY)%64))
c7=16
fJ=D+c7
fK=F+c7
fL=E+c7
av=fI-T
if uint32(T)<=uint32(av){D=fJ
E=fL
F=fK
fI=av
iU=dQ
goto aL
}
if av==0{dS=dQ
goto m
}
c8=fJ
c9=fL
da=fK
db=av
iZ=dQ
goto Q
U:dg=0
if g<=dg{goto aM
}
if 4<=uint32(g){goto aN
}
aD=t
aE=l6
aF=t
W=g
aG=dg
aO:if W&1!=0{goto aP
}
f7=aD
f8=aE
f9=aF
dq=aG
ga=W
aQ:if W==1{du=dq
goto s
}
aH=f7
aI=f8
aJ=f9
dr=dq
gb=ga
aR:gc= *_i32(a,uint32(aI))
gd=gc-dr
ge= *_i32(a,uint32(aJ))
*_i32(a,uint32(aH))=gd-ge
ds=4
gf= *_i32(a,uint32(aI+ds))
gg=base.B2i32(uint32(gd)<uint32(ge))+base.B2i32(uint32(gc)<uint32(dr))
gh=gf-gg
gi= *_i32(a,uint32(aJ+ds))
*_i32(a,uint32(aH+ds))=gh-gi
gj=base.B2i32(uint32(gh)<uint32(gi))+base.B2i32(uint32(gf)<uint32(gg))
dt=8
gk=gb-2
if gk!=0{aH=aH+dt
aI=aI+dt
aJ=aJ+dt
dr=gj
gb=gk
goto aR
}
du=gj
s:gl=du
aS:gx=df-gl
goto ab
aM:gl=0
goto aS
aN:G=t
H=l6
I=t
fQ=g
dh=dg
aT:fR= *_i32(a,uint32(H))
fS=fR-dh
fT= *_i32(a,uint32(I))
*_i32(a,uint32(G))=fS-fT
if uint32(fR)<uint32(dh){goto aU
}
fU=0
aV:aB=4
fV= *_i32(a,uint32(H+aB))
di=fU-base.B2i32(uint32(fS)<uint32(fT))+fV
fW= *_i32(a,uint32(I+aB))
*_i32(a,uint32(G+4))=di-fW
dj=8
fX= *_i32(a,uint32(H+dj))
dk=fX-base.B2i32(uint32(di)<uint32(fW))-base.B2i32(uint32(fV)<uint32(di))
fY= *_i32(a,uint32(I+dj))
*_i32(a,uint32(G+dj))=dk-fY
dl=12
fZ= *_i32(a,uint32(H+dl))
dm=fZ-base.B2i32(uint32(dk)<uint32(fY))-base.B2i32(uint32(fX)<uint32(dk))
f0= *_i32(a,uint32(I+dl))
*_i32(a,uint32(G+dl))=dm-f0
dn=base.B2i32(uint32(dm)<uint32(f0))+base.B2i32(uint32(fZ)<uint32(dm))
do=16
f1=G+do
f2=I+do
f3=H+do
aC=fQ-aB
if uint32(aB)<=uint32(aC){G=f1
H=f3
I=f2
fQ=aC
dh=dn
goto aT
}
if aC==0{du=dn
goto s
}
aD=f1
aE=f3
aF=f2
W=aC
aG=dn
goto aO
aU:fU= -1
goto aV
aP:f4= *_i32(a,uint32(aE))
f5=f4-aG
f6= *_i32(a,uint32(aF))
*_i32(a,uint32(aD))=f5-f6
dp=4
f7=aD+dp
f8=aE+dp
f9=aF+dp
dq=base.B2i32(uint32(f5)<uint32(f6))+base.B2i32(uint32(f4)<uint32(aG))
ga=W-1
goto aQ
V:gw=0
goto aa
W:J=t
K=t
L=l6
gn=g
i9=i8
aW:oP=int64(*_u32(a,uint32(L)))
oQ=int64(*_u32(a,uint32(K)))
ja=oP+(i9+oQ)
*_u32(a,uint32(J))=uint32(ja)
X=4
oR=int64(*_u32(a,uint32(L+X)))
oS=int64(*_u32(a,uint32(K+X)))
a0=32
jb=oR+oS+int64(uint64(ja)>>(uint(a0)%64))
*_u32(a,uint32(J+X))=uint32(jb)
dv=8
oT=int64(*_u32(a,uint32(L+dv)))
oU=int64(*_u32(a,uint32(K+dv)))
jc=oT+oU+int64(uint64(jb)>>(uint(a0)%64))
*_u32(a,uint32(J+dv))=uint32(jc)
dw=12
oV=int64(*_u32(a,uint32(L+dw)))
oW=int64(*_u32(a,uint32(K+dw)))
jd=oV+oW+int64(uint64(jc)>>(uint(a0)%64))
*_u32(a,uint32(J+dw))=uint32(jd)
dT=int64(uint64(jd)>>(uint(a0)%64))
dx=16
gp=J+dx
gq=L+dx
gr=K+dx
aK=gn-X
if uint32(X)<=uint32(aK){J=gp
K=gr
L=gq
gn=aK
i9=dT
goto aW
}
if aK==0{dV=dT
goto n
}
dy=gp
dz=gr
dA=gq
dB=aK
je=dT
goto X
ac:gJ=0
goto ah
ad:N=aQ
O=aQ
P=gz
gB=g
jo=jn
aX:o7=int64(*_u32(a,uint32(P)))
o8=int64(*_u32(a,uint32(O)))
jp=o7+(jo+o8)
*_u32(a,uint32(N))=uint32(jp)
aa=4
o9=int64(*_u32(a,uint32(P+aa)))
pa=int64(*_u32(a,uint32(O+aa)))
a2=32
jq=o9+pa+int64(uint64(jp)>>(uint(a2)%64))
*_u32(a,uint32(N+aa))=uint32(jq)
dF=8
pb=int64(*_u32(a,uint32(P+dF)))
pc=int64(*_u32(a,uint32(O+dF)))
jr=pb+pc+int64(uint64(jq)>>(uint(a2)%64))
*_u32(a,uint32(N+dF))=uint32(jr)
dG=12
pd=int64(*_u32(a,uint32(P+dG)))
pe=int64(*_u32(a,uint32(O+dG)))
js=pd+pe+int64(uint64(jr)>>(uint(a2)%64))
*_u32(a,uint32(N+dG))=uint32(js)
dW=int64(uint64(js)>>(uint(a2)%64))
dH=16
gC=N+dH
gD=P+dH
gE=O+dH
aR=gB-aa
if uint32(aa)<=uint32(aR){N=gC
O=gE
P=gD
gB=aR
jo=dW
goto aX
}
if aR==0{dY=dW
goto o
}
dI=gC
dJ=gE
dK=gD
dL=aR
jt=dW
goto ae
}
func Fn19247(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var G,bf,b,ab,bg,ac,e,ad,bh,H,ae,af,ag,ah,ai,aj int32
var ak,bi,bj,bk,bl,x,al,am,bm,I,y,bn,bo,z,bp,c int32
var f,g,an,bq,l,A,ao,n,br,bs,J,ap,aq,s,ar,as int32
var t,K,L,at,au,bt,av,bu,N,bv,bw,aw,B,ax,j,bx int32
var by,bz,ay,az,aA,bA,bB,aB,bC,O,aC,bD,bE,bF,bG,bH int32
var P,aD,bI,bJ,bK,aE,aF,aG,bL,aH,Q,bM,bN,aI,aJ,aK int32
var bO,aL,R,bP,aM,bQ,bR,C,bS,d,h,i,aN,bT,o,D int32
var aO,p,bU,bV,S,aP,aQ,u,aR,aS,v,T,U,aT,aU,bW int32
var aV,bX,V,bY,bZ,aW,E,aX,k,b0,b1,b2,aY,aZ,a0,b3 int32
var b4,a1,b5,W,a2,b6,b7,b8,b9,ca,X,a3,cb,Y,a4,a5 int32
var w,cc,q,a6,cd,ce,a7,a8,a9,ba,cf,cg,bb,ch,ci,cj int32
var bc,Z,ck,cl,r int32
var F,bd,be,aa,cm int64
_=cd
G=0
bf=m.G0
b=bf-32
m.G0=b
*_i32(a,uint32(b)+24)=l3
*_i32(a,uint32(b)+28)=l2
*_i32(a,uint32(b)+20)=G
if l1==G{goto k
}
ac= *_i32(a,uint32(l1))
if 0<ac{goto l
}
bb=l3
m:if bb!=0{goto n
}
bc=1
Z=b+20
o:ck= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=ck+bc
cl= *_i32(a,uint32(b)+20)
r=cl
a:m.G0=b+32
return r
k:ab=1
if l3==0{r=ab
goto a
}
bg=0
*_u8(a,uint32(l2))=uint8(bg)
r=ab
goto a
l:e=l1+ac*24-16
ad=G
p:bh= *_i32(a,uint32(e))
if bh==0{goto b
}
H= *_i32(a,uint32(b)+20)
if H!=0{goto q
}
r:bi=int32(*_u8(a,uint32(e)+12))
if bi&1!=0{goto s
}
bk= *_i32(a,uint32(e)+8)
if bk!=2{goto t
}
bl= *_i32(a,uint32(b)+24)
switch bl{case 0:I=1
y=b+20
goto g
case 1:x=0
goto c
default:}
x=45
c:al= *_i32(a,uint32(b)+28)
*_u8(a,uint32(al))=uint8(x)
am=1
*_i32(a,uint32(b)+28)=al+am
bm= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bm+am
I= -1
y=b+24
g:bn= *_i32(a,uint32(y))
*_i32(a,uint32(y))=bn+I
t:bo= *_i32(a,uint32(e))
z=Fn19255(m,l0,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto d
}
if z==0{goto u
}
c=b+28
f=b+24
g=b+20
an=0
bq= *_i32(a,uint32(g))
l=Fn37997(m,z)
a=m.M
*_i32(a,uint32(g))=bq+l
if l!=0{goto v
}
t=an
w:K= *_i32(a,uint32(f))
L=t&255
at=base.B2i32(L!=0)
if uint32(K)<=uint32(at){goto x
}
if L!=0{goto y
}
B=K
z:ax=1
if uint32(B)<uint32(at+l+ax){goto A
}
j=l
B:if j!=0{goto C
}
az=B
D:if t&255!=0{goto E
}
F:if uint32(l)<=uint32(j){goto h
}
bE= *_i32(a,uint32(f))
if bE!=1{goto h
}
bF= *_i32(a,uint32(c))
bG=0
*_u8(a,uint32(bF))=uint8(bG)
bH= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bH+1
P=f
aD= -1
G:bI= *_i32(a,uint32(P))
*_i32(a,uint32(P))=bI+aD
h:bJ= *_i32(a,uint32(e)+8)
switch bJ{case 0:goto i
case 1:goto H
default:}
b:ba=ad+1
cf= *_i32(a,uint32(l1))
if ba<cf{e=e-24
ad=ba
goto p
}
cg= *_i32(a,uint32(b)+24)
bb=cg
goto m
q:ae= *_i32(a,uint32(b)+24)
switch ae{case 0:ai=1
aj=H
ak=b+20
goto I
case 1:af=0
goto J
default:}
af=44
J:ag= *_i32(a,uint32(b)+28)
*_u8(a,uint32(ag))=uint8(af)
ah=1
*_i32(a,uint32(b)+28)=ag+ah
*_i32(a,uint32(b)+20)=H+ah
ai= -1
aj=ae
ak=b+24
I: *_i32(a,uint32(ak))=ai+aj
goto r
s:bj= *_i32(a,uint32(b)+24)
switch bj{case 0:I=1
y=b+20
goto g
case 1:x=0
goto c
default:}
x=63
goto c
d:return 0
u:r=0
goto a
v:A=z
ao=l
n=an
K:br=int32(*_i8(a,uint32(A)))
bs=Fn18775(m,br,7)
a=m.M
if bs!=0{s=n
goto e
}
J=int32(*_u8(a,uint32(A)))
if J==46{s=n
goto e
}
if J==95{s=n
goto e
}
if n&255!=0{goto L
}
ap=39
M:if J==39{goto N
}
aq=ap
O:s=aq
e:ar=1
as=ao-ar
if as!=0{A=A+ar
ao=as
n=s
goto K
}
t=s
goto w
L:ap=n
goto M
N:aq=34
goto O
x:if L!=0{goto P
}
au=0
Q:P=g
aD=au
goto G
P:au=2
goto Q
y:bt= *_i32(a,uint32(c))
if K!=1{goto R
}
av=0
S: *_u8(a,uint32(bt))=uint8(av)
bu= *_i32(a,uint32(g))
N=1
*_i32(a,uint32(g))=bu+N
bv= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bv+N
bw= *_i32(a,uint32(f))
aw=bw-N
*_i32(a,uint32(f))=aw
B=aw
goto z
R:av=t
goto S
A:j=B-ax
goto B
C:if j!=0{goto T
}
U:by= *_i32(a,uint32(c))
*_i32(a,uint32(c))=by+j
bz= *_i32(a,uint32(f))
ay=bz-j
*_i32(a,uint32(f))=ay
az=ay
goto D
T:bx= *_i32(a,uint32(c))
base.MemoryCopy(m,bx,z,j)
goto U
E:switch az{case 0:O=g
aC=1
goto V
case 1:aA=0
goto W
default:}
aA=t
W:bA= *_i32(a,uint32(c))
*_u8(a,uint32(bA))=uint8(aA)
bB= *_i32(a,uint32(c))
aB=1
*_i32(a,uint32(c))=bB+aB
bC= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bC+aB
O=f
aC= -1
V:bD= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bD+aC
goto F
i:bN= *_i32(a,uint32(b)+24)
switch bN{case 0:aL=1
R=b+20
goto X
case 1:aI=0
goto Y
default:}
aI=61
Y:aJ= *_i32(a,uint32(b)+28)
*_u8(a,uint32(aJ))=uint8(aI)
aK=1
*_i32(a,uint32(b)+28)=aJ+aK
bO= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bO+aK
aL= -1
R=b+24
X:bP= *_i32(a,uint32(R))
*_i32(a,uint32(R))=bP+aL
aM=0
bQ= *_i32(a,uint32(e)+4)
switch bQ{case 0:goto Z
case 1:goto aa
default:r=aM
goto a
}
H:bK= *_i32(a,uint32(b)+24)
switch bK{case 0:aH=1
Q=b+20
goto ab
case 1:aE=0
goto ac
default:}
aE=33
ac:aF= *_i32(a,uint32(b)+28)
*_u8(a,uint32(aF))=uint8(aE)
aG=1
*_i32(a,uint32(b)+28)=aF+aG
bL= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bL+aG
aH= -1
Q=b+24
ab:bM= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=bM+aH
goto i
aa:F= *_i64(a,uint32(e)+16)
if F<0{goto ad
}
Y=1
ae:bd=F>>63
be=F^bd-bd
if 10<=uint64(be){goto af
}
w=Y
ag:cc= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=cc+w
q= *_i32(a,uint32(b)+24)
if q==0{goto b
}
*_i64(a,uint32(b))=F
a6= *_i32(a,uint32(b)+28)
cd=Fn17239(m,a6,q,9012999,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto d
}
a7=q-w
if uint32(a7)<=uint32(q){goto ah
}
a8=0
ai: *_i32(a,uint32(b)+24)=a8
if uint32(q)<uint32(w){goto aj
}
a9=w
ak: *_i32(a,uint32(b)+28)=a6+a9
goto b
Z:bR= *_i32(a,uint32(e)+16)
C=Fn19258(m,l0,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto d
}
if C==0{r=aM
goto a
}
d=b+28
h=b+24
i=b+20
aN=0
bT= *_i32(a,uint32(i))
o=Fn37997(m,C)
a=m.M
*_i32(a,uint32(i))=bT+o
if o!=0{goto al
}
v=aN
am:T= *_i32(a,uint32(h))
U=v&255
aT=base.B2i32(U!=0)
if uint32(T)<=uint32(aT){goto an
}
if U!=0{goto ao
}
E=T
ap:aX=1
if uint32(E)<uint32(aT+o+aX){goto aq
}
k=o
ar:if k!=0{goto as
}
aZ=E
at:if v&255!=0{goto au
}
av:if uint32(o)<=uint32(k){goto j
}
b7= *_i32(a,uint32(h))
if b7!=1{goto j
}
b8= *_i32(a,uint32(d))
b9=0
*_u8(a,uint32(b8))=uint8(b9)
ca= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ca+1
X=h
a3= -1
aw:cb= *_i32(a,uint32(X))
*_i32(a,uint32(X))=cb+a3
j:goto b
al:D=C
aO=o
p=aN
ax:bU=int32(*_i8(a,uint32(D)))
bV=Fn18775(m,bU,7)
a=m.M
if bV!=0{u=p
goto f
}
S=int32(*_u8(a,uint32(D)))
if S==46{u=p
goto f
}
if S==95{u=p
goto f
}
if p&255!=0{goto ay
}
aP=39
az:if S==39{goto aA
}
aQ=aP
aB:u=aQ
f:aR=1
aS=aO-aR
if aS!=0{D=D+aR
aO=aS
p=u
goto ax
}
v=u
goto am
ay:aP=p
goto az
aA:aQ=34
goto aB
an:if U!=0{goto aC
}
aU=0
aD:X=i
a3=aU
goto aw
aC:aU=2
goto aD
ao:bW= *_i32(a,uint32(d))
if T!=1{goto aE
}
aV=0
aF: *_u8(a,uint32(bW))=uint8(aV)
bX= *_i32(a,uint32(i))
V=1
*_i32(a,uint32(i))=bX+V
bY= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bY+V
bZ= *_i32(a,uint32(h))
aW=bZ-V
*_i32(a,uint32(h))=aW
E=aW
goto ap
aE:aV=v
goto aF
aq:k=E-aX
goto ar
as:if k!=0{goto aG
}
aH:b1= *_i32(a,uint32(d))
*_i32(a,uint32(d))=b1+k
b2= *_i32(a,uint32(h))
aY=b2-k
*_i32(a,uint32(h))=aY
aZ=aY
goto at
aG:b0= *_i32(a,uint32(d))
base.MemoryCopy(m,b0,C,k)
goto aH
au:switch aZ{case 0:W=i
a2=1
goto aI
case 1:a0=0
goto aJ
default:}
a0=v
aJ:b3= *_i32(a,uint32(d))
*_u8(a,uint32(b3))=uint8(a0)
b4= *_i32(a,uint32(d))
a1=1
*_i32(a,uint32(d))=b4+a1
b5= *_i32(a,uint32(i))
*_i32(a,uint32(i))=b5+a1
W=h
a2= -1
aI:b6= *_i32(a,uint32(W))
*_i32(a,uint32(W))=b6+a2
goto av
ad:Y=2
goto ae
af:a4=Y
aa=be
aK:a5=a4+1
cm=base.I64_div_u_s(aa,int64(10))
if 99<uint64(aa){a4=a5
aa=cm
goto aK
}
w=a5
goto ag
ah:a8=a7
goto ai
aj:a9=q
goto ak
n:ch= *_i32(a,uint32(b)+28)
ci=0
*_u8(a,uint32(ch))=uint8(ci)
cj= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=cj+1
bc= -1
Z=b+24
goto o
}
func Fn19921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var S,c,T,U,e,V,k,W,X,l,Y,Z,aa,ab,ac,ad int32
var f,ae,g,n,af,ag,o,p,q,r,s,t,u,v,w,x int32
var y,z,A,B,C,D,E,F,G,b,ah,ai,h,aj,ak,al int32
var H,am,I,an,ao,ap,J,aq,ar,as,at,au,av,aw,K,ax int32
var ay,d,az,L,aA,aB,N,i,aC,aD,aE,aF,aG,aH,O,aI int32
var P,aJ,aK,Q,aL,aM,aN,aO,R,aP,aQ,aR,j int32
_,_=W,aJ
S=m.G0
c=S-16
m.G0=c
if l0==0{goto h
}
k= *_i32(a,uint32(l0)+72)
if k!=0{goto i
}
j:l= *_i32(a,uint32(l0)+20)
if l!=0{goto k
}
l:aa= *_i32(a,uint32(l0)+88)
Fn19894(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
ac= *_i32(a,uint32(l0)+84)
Fn19522(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
f=l0+128
Fn18789(m,5,l0,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g=0
*_i32(a,uint32(l0)+24)=g
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
*_i64(a,uint32(l0)+12)=0
base.MemoryFill(m,l0+76,g,int32(72))
if l1==g{goto m
}
af= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+72)=af
ag= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+48)=ag
o= *_i32(a,uint32(l1)+32)
if o!=0{goto n
}
p=12244
o: *_i32(a,uint32(l0)+40)=p
q= *_i32(a,uint32(l1)+28)
if q!=0{goto p
}
r=12245
q: *_i32(a,uint32(l0)+36)=r
s= *_i32(a,uint32(l1)+24)
if s!=0{goto r
}
t=12246
s: *_i32(a,uint32(l0)+32)=t
u= *_i32(a,uint32(l1)+20)
if u!=0{goto t
}
v=12252
u: *_i32(a,uint32(l0)+28)=v
w= *_i32(a,uint32(l1)+36)
if w!=0{goto v
}
x=12251
w: *_i32(a,uint32(l0)+44)=x
y= *_i32(a,uint32(l1)+44)
if y!=0{goto x
}
z=12250
y: *_i32(a,uint32(l0)+52)=z
A= *_i32(a,uint32(l1)+48)
if A!=0{goto z
}
B=12249
A: *_i32(a,uint32(l0)+56)=B
C= *_i32(a,uint32(l1)+52)
if C!=0{goto B
}
D=12248
C: *_i32(a,uint32(l0)+60)=D
E= *_i32(a,uint32(l1)+56)
if E!=0{goto D
}
F=12247
E: *_i32(a,uint32(l0)+64)=F
G= *_i32(a,uint32(l1)+60)
if G!=0{goto F
}
G: *_i32(a,uint32(l0)+68)=12253
b=Fn19935(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+20)=b
if b==0{goto c
}
if l1!=0{I=b
goto d
}
ai= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=ai|17
H:J=Fn19944(m,8497425)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if J==0{goto I
}
au= *_i32(a,uint32(l0)+20)
av=Fn19938(m,au,J)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto b
}
K= *_i32(a,uint32(l0)+20)
ax= *_i32(a,uint32(K)+28)
if ax!=0{goto e
}
ay= *_i32(a,uint32(K)+24)
d=Fn19718(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
L=0
if L<=d{goto J
}
N=L
K:i=N
L:if i==0{goto e
}
aC= *_i32(a,uint32(l0)+20)
aD= *_i32(a,uint32(i)+4)
*_i32(a,uint32(aC)+28)=aD
e:aE=Fn18786(m,5,l0,f)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{j=1
goto f
}
Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9118514,3081,8499852)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
O=0
Fn17930(m,11,524303,O,O)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:P= *_i32(a,uint32(l0)+72)
if P!=0{goto M
}
N:Q= *_i32(a,uint32(l0)+20)
if Q!=0{goto O
}
P:aN= *_i32(a,uint32(l0)+88)
Fn19894(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
R=0
*_i32(a,uint32(l0)+88)=R
aP= *_i32(a,uint32(l0)+84)
Fn19522(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l0)+84)=0
Fn18789(m,5,l0,f)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i64(a,uint32(l0)+128)=0
j=R
f:m.G0=c+16
return j
h:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118514,2960,8499852)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e=0
Fn17930(m,11,786690,e,e)
a=m.M
V=m.ExcPending
if V==0{j=e
goto f
}
a:return 0
i:W=m.T0[k].(func(*base.Module,int32)int32)(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
goto j
k:Y= *_i32(a,uint32(l0)+124)
if Y==0{goto Q
}
R: *_i32(a,uint32(l0)+20)=0
goto l
Q:Fn19936(m,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto R
d:an= *_i32(a,uint32(l1)+16)
ao=Fn19938(m,I,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto b
}
goto H
c:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9118514,3053,8499852)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
H=0
Fn17930(m,11,524301,H,H)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
F: *_i32(a,uint32(l0)+68)=G
h=Fn19935(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0)+20)=h
if h!=0{I=h
goto d
}
goto c
m: *_i32(a,uint32(l0)+40)=12244
n=0
*_i32(a,uint32(l0)+72)=n
*_i32(a,uint32(l0)+36)=12245
*_i32(a,uint32(l0)+32)=12246
*_i32(a,uint32(l0)+64)=12247
*_i32(a,uint32(l0)+60)=12248
*_i32(a,uint32(l0)+56)=12249
*_i32(a,uint32(l0)+52)=12250
*_i32(a,uint32(l0)+48)=n
*_i32(a,uint32(l0)+44)=12251
*_i32(a,uint32(l0)+28)=12252
goto G
n:p=o
goto o
p:r=q
goto q
r:t=s
goto s
t:v=u
goto u
v:x=w
goto w
x:z=y
goto y
z:B=A
goto A
B:D=C
goto C
D:F=E
goto E
I:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9118514,3284,8496711)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(c))=8497425
Fn17930(m,11,121,8607885,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
J:if!(uint32(d)<=9){aA= *(*int32)(unsafe.Add(a,_consts[102]))
aB=Fn19453(m,aA,d-10)
a=m.M
N=aB
goto K
}
i=d*28+27911664
goto L
M:aJ=m.T0[P].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
goto N
O:aL= *_i32(a,uint32(l0)+124)
if aL==0{goto S
}
g: *_i32(a,uint32(l0)+20)=0
goto P
S:Fn19936(m,Q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto g
goto g
}
func Fn20040(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,b,I int32
var J,K,L,N,O,P,Q,R,d,aG,S,T,U,V,W,X int32
var Y,Z,aa,ab,f,aH,aI,aJ,aK,aL,aM,aN,aO,c,n,o int32
var p,q,r,s,t,e,ac,u,v,w,x,y,z,A,B,g int32
var ad,h,j,ae,aP,aQ,aR,af,ag,aS,ah,aT,C,ai,aU,aj int32
var aV,aW,ak,al,am,D,an,aX,aY,i,k,ao,aZ,a0,ap,E int32
var F,a1,G,aq,ar,as,H,a2 int32
var a3,a4,a5,a6 int64
l=0
at=m.G0
au=m.G4
if at-au<65536{goto k
}
av=m.G0
m.G0=av-32
aw= *(*int32)(unsafe.Add(a,_consts[103]))
ax= *(*int32)(unsafe.Add(a,_consts[104]))
ay= *(*int32)(unsafe.Add(a,_consts[105]))
az= *(*int32)(unsafe.Add(a,_consts[106]))
aA= *(*int32)(unsafe.Add(a,_consts[107]))
aB= *(*int32)(unsafe.Add(a,_consts[108]))
aC= *(*int32)(unsafe.Add(a,_consts[109]))
aD= *(*int32)(unsafe.Add(a,_consts[110]))
aE= *(*int32)(unsafe.Add(a,_consts[111]))
aF= *(*int32)(unsafe.Add(a,_consts[112]))
b=l1
I=aw
J=ax
K=ay
L=az
N=aA
O=aB
P=aC
Q=aD
R=aE
d=aF
c:aG= *_i32(a,uint32(b))
switch aG{case 0:goto l
default:f=d
case 40:goto m
case 41:goto n
case 42:goto o
case 43:goto p
case 44:goto q
case 45:goto r
case 46:goto s
case 48:goto t
case 49:goto u
case 50:goto v
}
a:b=b+8
d=f
goto c
k:base.Wasm_trap_unreachable()
for{}
g:a2=m.G0
m.G0=a2+32
return H
h:H=as
goto g
l:aH= *(*int32)(unsafe.Add(a,_consts[113]))
aI= *(*int32)(unsafe.Add(a,_consts[114]))
aJ= *(*int32)(unsafe.Add(a,_consts[115]))
aK= *(*int32)(unsafe.Add(a,_consts[116]))
aL= *(*int32)(unsafe.Add(a,_consts[117]))
aM= *(*int32)(unsafe.Add(a,_consts[118]))
aN= *(*int32)(unsafe.Add(a,_consts[119]))
aO= *(*int32)(unsafe.Add(a,_consts[120]))
c=l1
n=aH
o=aI
p=aJ
q=aK
r=aL
s=aM
t=aN
e=aO
d:ac= *_i32(a,uint32(c))
switch ac-96{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:g=e
goto b
case 5:goto A
case 6:goto B
case 7:goto C
case 8:goto D
default:}
if ac!=0{g=e
goto b
}
ad=1
E:if ad==0{as=l
goto h
}
h=l1
j=l
ae=l
i:aP= *_i32(a,uint32(h))
switch aP{case 0:goto F
default:af=j
case 2:goto G
case 4:goto H
}
I:h=h+8
j=af
goto i
s:if d!=0{f=d
goto a
}
ab= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[112]))=ab
f=ab
goto a
r:if R!=0{f=d
goto a
}
aa= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[111]))=aa
b=b+8
R=aa
goto c
q:if Q!=0{f=d
goto a
}
Z= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[110]))=Z
b=b+8
Q=Z
goto c
v:if P!=0{f=d
goto a
}
Y= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[109]))=Y
b=b+8
P=Y
goto c
t:if O!=0{f=d
goto a
}
X= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[108]))=X
b=b+8
O=X
goto c
u:if N!=0{f=d
goto a
}
W= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[107]))=W
b=b+8
N=W
goto c
p:if L!=0{f=d
goto a
}
V= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[106]))=V
b=b+8
L=V
goto c
o:if K!=0{f=d
goto a
}
U= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[105]))=U
b=b+8
K=U
goto c
n:if J!=0{f=d
goto a
}
T= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[104]))=T
b=b+8
J=T
goto c
m:if I!=0{f=d
goto a
}
S= *_i32(a,uint32(b+4))
*(*int32)(unsafe.Add(a,_consts[103]))=S
b=b+8
I=S
goto c
b:c=c+8
e=g
goto d
e:ad=0
goto E
x:B= *_i32(a,uint32(c+4))
if e==0{goto J
}
if B==e{g=e
goto b
}
goto e
D:A= *_i32(a,uint32(c+4))
if t==0{goto K
}
if A==t{g=e
goto b
}
goto e
z:z= *_i32(a,uint32(c+4))
if s==0{goto L
}
if z==s{g=e
goto b
}
goto e
C:y= *_i32(a,uint32(c+4))
if r==0{goto M
}
if y==r{g=e
goto b
}
goto e
w:x= *_i32(a,uint32(c+4))
if q==0{goto N
}
if x==q{g=e
goto b
}
goto e
B:w= *_i32(a,uint32(c+4))
if p==0{goto O
}
if w==p{g=e
goto b
}
goto e
y:v= *_i32(a,uint32(c+4))
if o==0{goto P
}
if v==o{g=e
goto b
}
goto e
A:u= *_i32(a,uint32(c+4))
if n==0{goto Q
}
if u==n{g=e
goto b
}
goto e
Q: *(*int32)(unsafe.Add(a,_consts[113]))=u
c=c+8
n=u
goto d
P: *(*int32)(unsafe.Add(a,_consts[114]))=v
c=c+8
o=v
goto d
O: *(*int32)(unsafe.Add(a,_consts[115]))=w
c=c+8
p=w
goto d
N: *(*int32)(unsafe.Add(a,_consts[116]))=x
c=c+8
q=x
goto d
M: *(*int32)(unsafe.Add(a,_consts[117]))=y
c=c+8
r=y
goto d
L: *(*int32)(unsafe.Add(a,_consts[118]))=z
c=c+8
s=z
goto d
K: *(*int32)(unsafe.Add(a,_consts[119]))=A
c=c+8
t=A
goto d
J: *(*int32)(unsafe.Add(a,_consts[120]))=B
g=B
goto b
F:if j==0{goto R
}
ag=Fn22815(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto f
}
*_i32(a,uint32(l3))=ag
if ag!=0{goto S
}
ai=0
T:Fn22816(m,ai)
a=m.M
aU=m.ExcPending
if aU!=0{goto f
}
aj=0
*_i32(a,uint32(l3))=aj
H=aj
goto g
H:aR= *_i32(a,uint32(h+4))
af=aR
goto I
G:aQ= *_i32(a,uint32(h+4))
h=h+8
ae=aQ
goto i
R:H=0
goto g
f:return 0
U:aV=m.T0[j].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto f
}
if C!=0{goto V
}
W:ak= *_i32(a,uint32(l3))
if ak!=0{goto X
}
Y:al= *_i32(a,uint32(l3))
if al!=0{goto Z
}
aa:am= *_i32(a,uint32(l3))
if am!=0{goto ab
}
ac: *_i32(a,uint32(l2))=24369424
D=0
an=24369472
aX= *(*int32)(unsafe.Add(a,_consts[121]))
if aX==D{goto ad
}
ae:as=1
goto h
S:ah=Fn20054(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto f
}
C= *_i32(a,uint32(l3))
if ah!=0{goto U
}
ai=C
goto T
V: *_i32(a,uint32(C)+4)=aV
goto W
X: *_i32(a,uint32(ak))=l0
goto Y
Z: *_i32(a,uint32(al)+8)=ah
goto aa
ab: *_i32(a,uint32(am)+12)=ae
goto ac
ad:aY= *(*int32)(unsafe.Add(a,_consts[122]))
if aY!=0{goto af
}
G=an
aq=D
ag:ar=aq<<4
a5= *_i64(a,uint32(G)+8)
*_i64(a,uint32(ar)+uint32(_consts[123]))=a5
a6= *_i64(a,uint32(G))
*_i64(a,uint32(ar)+uint32(_consts[121]))=a6
goto ae
af:i=an
k=D
ah:ao= *_i32(a,uint32(i+16))
if ao!=0{goto ai
}
j:ap=k<<4
a3= *_i64(a,uint32(i)+8)
*_i64(a,uint32(ap)+uint32(_consts[123]))=a3
a4= *_i64(a,uint32(i))
*_i64(a,uint32(ap)+uint32(_consts[121]))=a4
E=k+1
aj:F=i+20
a1= *_i32(a,uint32(F))
if a1!=0{i=F
k=E
goto ah
}
G=F
aq=E
goto ag
ai:aZ=m.T0[ao].(func(*base.Module)int32)(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto f
}
if aZ==0{E=k
goto aj
}
goto j
goto j
}
func Fn21059(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,X,Y,Z,b,aa,e,ab,A,B,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,C,D,E,F,j,G,f,H,c,al,am,an,n int32
var I,ao,ap,aq,ar,as,at,au,av,k,aw,J,K,o,p,L int32
var ax,N,ay,q,az,O,aA,P,aB,aC,aD,aE,aF,aG,aH,aI int32
var l,r,h,aJ,s,aK,Q,aL,i,aM,t,aN,aO,aP,u,v int32
var w,aQ,aR,R,aS,d,aT,aU,aV,x,y,S,T,U,aW,aX int32
var aY,aZ,a0,a1,a2,V int32
var z,a3,a4,a5,a6,W,a7,a8 int64
_,_,_,_,_,_=ae,ai,aE,aH,aU,aW
g=0
X=m.G0
Y=m.G4
if X-Y<65536{goto i
}
Z=m.G0
b=Z-176
m.G0=b
aa= *_i32(a,uint32(l0))
e=Fn20062(m,aa,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
A= -1
*_i32(a,uint32(b)+132)=A
*_i32(a,uint32(b)+128)=A
*_i32(a,uint32(b)+124)=0
if e!=0{goto j
}
V=g
k:m.G0=b+176
return V
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:B=123
ac=Fn17207(m,e,b+144,16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=16{goto l
}
ae=Fn17932(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+172)=b+144
ag=Fn21044(m,b+172,16,b+136,b+140,b+132,b+128)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn17933(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ag<=0{d=g
goto b
}
*_i32(a,uint32(l0)+8)=l2
ak= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(ak))
D= *_i32(a,uint32(b)+132)
if D!=0{goto m
}
if C!=6{d=g
goto b
}
n:E= *_i32(a,uint32(b)+140)
F= *_i32(a,uint32(b)+128)
j=int32(uint32(E+7)>>3)
if D!=0{goto o
}
if F!=0{goto p
}
G=4
f=int32(uint32(E+15)>>(uint(G)%32))*5+j<<1+G
c:if 102400<uint32(f){goto q
}
H=0
c=Fn18826(m,f,9119092,133)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if c==0{x=e
y=H
goto e
}
*_i32(a,uint32(b)+172)=c
am=Fn17207(m,e,c,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=f{goto r
}
if l2!=0{goto s
}
I= *_i32(a,uint32(b)+128)
if I!=0{L=I
goto t
}
u:ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(ao)+12)
if ap!=0{goto v
}
w:K= *_i32(a,uint32(b)+128)
if l2==0{p=K
goto x
}
o=K
f:if l2&2==0{d=c
goto b
}
p=o
x:if p==0{d=c
goto b
}
L=p
t:ax= *_i32(a,uint32(l0)+4)
N= *_i32(a,uint32(ax)+16)
if N==0{d=c
goto b
}
*_i32(a,uint32(b)+172)=c
ay= *_i32(a,uint32(b)+140)
q=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,b+172,ay,L)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+124)=q
if q==0{d=c
goto b
}
O=q
y:aA= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(aA)+20)
if P!=0{goto z
}
Fn18829(m,c,9119092,180)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn17198(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g: *_i32(a,uint32(b)+28)=2
l=b+32
*_i64(a,uint32(l)+12)= -4294967292
*_i32(a,uint32(l)+8)=b+28
*_i32(a,uint32(l)+4)=1
*_i32(a,uint32(l))=8922776
r=0
h=b+8
aJ= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(aJ)+4)
if s==r{Q=r
goto A
}
aK=Fn37997(m,s)
a=m.M
Q=aK
A: *_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=Q
*_i32(a,uint32(h)+8)=s
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8916780
aL= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=aL
a3= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=a3
a4= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=a4
i=b+8
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=4
*_i32(a,uint32(i)+8)=b+124
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=8990795
aM= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+88)=aM
a5= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+80)=a5
a6= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=a6
t=b+8
*_i32(a,uint32(t)+16)=0
W=0
*_i64(a,uint32(t)+8)=W
*_i64(a,uint32(t))=W
aN= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+108)=aN
a7= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+100)=a7
a8= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+92)=a8
aO=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,b+32,l4)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
x=r
y=aO
e:S=x
T=y
U=0
B:aW=Fn17198(m,S)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn18829(m,U,9119092,202)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(b)+124)
a0= *_i32(a,uint32(l0)+4)
a1= *_i32(a,uint32(a0)+24)
m.T0[a1].(func(*base.Module,int32))(m,aZ)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
V=T
goto k
h:x=0
y=1
goto e
b:Fn18829(m,d,9119092,180)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn17198(m,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto h
d:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9119092,u,8983300)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
R=0
Fn17930(m,9,w,R,R)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
d=v
goto b
l:u=111
v=g
w=B
goto d
m:if C==116{goto n
}
d=g
goto b
o:if F==0{f=j<<1- -64
goto c
}
f=j*3+44
goto c
p:f=j+4
goto c
q:u=130
v=g
w=128
goto d
r:u=138
v=c
w=B
goto d
s:n= *_i32(a,uint32(b)+128)
if l2&1==0{o=n
goto f
}
if n==0{goto u
}
o=n
goto f
v:z=0
*_i64(a,uint32(b)+48)=z
*_i64(a,uint32(b)+40)=z
*_i64(a,uint32(b)+32)=z
aq=Fn18940(m,b+32,l5,l6)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{S=e
T=H
U=c
goto B
}
*_i32(a,uint32(b)+172)=c
as= *_i32(a,uint32(b)+140)
at= *_i32(a,uint32(b)+128)
au= *_i32(a,uint32(l0)+4)
av= *_i32(a,uint32(au)+12)
k=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,b+172,as,at)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+124)=k
if k!=0{goto C
}
J=l2
D:if J!=0{d=c
goto b
}
if k!=0{O=k
goto y
}
goto w
C:J=0
goto D
z:m.T0[P].(func(*base.Module,int32,int32))(m,O,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+124)
Fn18829(m,c,9119092,180)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn17198(m,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aC==0{goto h
}
goto g
goto g
}
func Fn21596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,ae,H,P,d,c,e,f,g,h,r,s,i,j,t,u int32
var v,w,af,ag,ah,ai,Q,R,aj,K,ak,S,T,al,L,am int32
var an,E,ao,ap,aq,x,y,z,A,k,l,B,C,n,o,p int32
var q,U,V,F,G,I,J,N,O,W,ar,X,as,at,au,av int32
var aw,Y,ax,Z,ay,az,aa,aA,aB,aC,aD,aE,ab,aF,ac,aG int32
var aH,ad,aI,aJ,aK,aL,aM,aN,D int32
b=0
ae=m.G0
H=ae-16
m.G0=H
if l0==b{goto m
}
if l1==0{F=b
G=b
I=b
J=b
N=b
O=b
goto h
}
P= *_i32(a,uint32(l1))
if P==0{F=b
G=b
I=b
J=b
N=b
O=b
goto h
}
d=l1
c=P
e=b
f=b
g=b
h=b
r=b
s=b
i=b
j=b
t=b
u=b
v=b
w=b
n:af=int32(*_u8(a,uint32(c)))
switch af-100{case 0:goto o
default:x=e
y=f
z=g
A=h
k=r
l=s
B=i
C=j
n=t
o=u
p=v
q=w
case 5:goto p
case 12:goto q
case 15:goto r
}
b:U=d+20
V= *_i32(a,uint32(U))
if V!=0{d=U
c=V
e=x
f=y
g=z
h=A
r=k
s=l
i=B
j=C
t=n
u=o
v=p
w=q
goto n
}
F=k
G=l
I=n
J=o
N=p
O=q
h:W= *_i32(a,uint32(l0))
if W==0{goto s
}
ar= *_i32(a,uint32(W)+4)
X=ar
t:as=Fn20070(m,l0+4,N,O,X)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto u
}
if F==0{goto f
}
au= *_i32(a,uint32(l0)+12)
av= *_i32(a,uint32(l0)+16)
Fn18831(m,au,av,9131056,206)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
Y=l0+12
ax= *_i32(a,uint32(F)+12)
if ax==0{goto v
}
az= *_i32(a,uint32(F)+8)
if az==0{goto f
}
aa=0
aA=Fn18914(m,F,Y,aa,l0+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{D=aa
goto c
}
f:if G==0{goto g
}
aC= *_i32(a,uint32(l0)+20)
aD= *_i32(a,uint32(l0)+24)
Fn18831(m,aC,aD,9131056,206)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i64(a,uint32(l0)+20)=0
ab=l0+20
aF= *_i32(a,uint32(G)+12)
if aF==0{goto w
}
aH= *_i32(a,uint32(G)+8)
if aH==0{goto g
}
ad=0
aI=Fn18914(m,G,ab,ad,l0+24)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{D=ad
goto c
}
g:if I==0{goto i
}
aK=Fn18895(m,I,l0+40)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto i
}
D=0
c:m.G0=H+16
return D
m:D=0
goto c
d:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9112180,E,8674169)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(H))=c
Fn17930(m,57,252,9040380,H)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
D=0
goto c
x:if f==0{x=e
y=d
z=g
A=h
k=r
l=d
B=i
C=j
n=t
o=u
p=v
q=w
goto b
}
E=119
goto d
e:x=e
y=f
z=g
A=h
k=r
l=s
B=i
C=j
n=t
o=u
p=v
q=w
goto b
r:an=Fn37990(m,8498094,c+1)
a=m.M
if an==0{goto x
}
goto e
q:ak=int32(*_u8(a,uint32(c)+1))
switch ak-97{case 0:goto y
default:x=e
y=f
z=g
A=h
k=r
l=s
B=i
C=j
n=t
o=u
p=v
q=w
goto b
case 17:goto z
}
p:ah=int32(*_u8(a,uint32(c)+1))
switch ah-100{case 0:goto A
default:x=e
y=f
z=g
A=h
k=r
l=s
B=i
C=j
n=t
o=u
p=v
q=w
goto b
case 16:goto B
}
o:ag=Fn37990(m,8464904,c+1)
a=m.M
if ag!=0{goto e
}
if e==0{x=d
y=f
z=g
A=h
k=r
l=s
B=i
C=j
n=t
o=u
p=d
q=w
goto b
}
E=52
goto d
B:Q=int32(*_u8(a,uint32(c)+2))
if Q!=101{goto C
}
R=int32(*_u8(a,uint32(c)+3))
if R!=114{goto D
}
aj=int32(*_u8(a,uint32(c)+4))
K=aj
j:if K!=0{goto e
}
if j==0{x=e
y=f
z=g
A=h
k=r
l=s
B=i
C=d
n=t
o=d
p=v
q=w
goto b
}
E=80
goto d
A:ai=int32(*_u8(a,uint32(c)+2))
if ai!=0{goto e
}
if h==0{x=e
y=f
z=g
A=d
k=r
l=s
B=i
C=j
n=d
o=u
p=v
q=w
goto b
}
E=69
goto d
C:K=101-Q
goto j
D:K=114-R
goto j
z:am=Fn37990(m,8594315,c+2)
a=m.M
if am!=0{goto e
}
if g==0{x=e
y=f
z=d
A=h
k=r
l=s
B=i
C=j
n=t
o=u
p=v
q=d
goto b
}
E=107
goto d
y:S=int32(*_u8(a,uint32(c)+2))
if S!=115{goto E
}
T=int32(*_u8(a,uint32(c)+3))
if T!=115{goto F
}
al=int32(*_u8(a,uint32(c)+4))
L=al
k:if L!=0{goto e
}
if i==0{x=e
y=f
z=g
A=h
k=d
l=s
B=d
C=j
n=t
o=u
p=v
q=w
goto b
}
E=96
goto d
E:L=115-S
goto k
F:L=115-T
goto k
a:return 0
s:X=0
goto t
u:D=0
goto c
v:Z=Fn18826(m,1,9131056,211)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(Y))=Z
if Z!=0{goto f
}
D=0
goto c
w:ac=Fn18826(m,1,9131056,211)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(ab))=ac
if ac!=0{goto g
}
D=0
goto c
i:if J!=0{goto G
}
l:D=1
goto c
G:aM=Fn18906(m,J,l0+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{D=0
goto c
}
goto l
goto l
}
func Fn22170(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,e,aA,k,aB,aC,aD,b,f,I,aE,aF,aG,aH,l,g int32
var aI,aJ,aK,aL,J,aM,n,aN,aO,w,aP,aQ,K,L,aR,N int32
var O,P,aS,x,aT,Q,R,o,aU,y,S,T,aV,aW,aX,aY int32
var p,U,aZ,a0,V,W,d,z,A,B,X,q,Y,a1,a2,Z int32
var aa,a3,a4,ab,ac,C,D,ad,ae,af,r,ag,ah,a5,a6,ai int32
var aj,ak,s,al,t,a7,E,am,an,a8,u,h,i,ao,a9,F int32
var ap,aq,ba,G,ar,as,bb,at,au,bc,av,bd,aw,v,ax,be int32
var H,ay,az,c int32
j=0
e= *_i32(a,uint32(l0)+140)
aA= *_i32(a,uint32(e)+8)
if aA==j{c=j
goto a
}
k= *_i32(a,uint32(l0)+96)
if l3==0{b=e
goto f
}
if l4==0{b=e
goto f
}
aB=Fn22181(m,l0,2,l3,l4)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if aB==0{c=j
goto a
}
aD= *_i32(a,uint32(l0)+140)
b=aD
f:if l2==0{p=j
goto c
}
f=b+238
I= *_i32(a,uint32(l0)+132)
if I!=0{goto g
}
h:aE= *_i32(a,uint32(b)+8)
aF= *_i32(a,uint32(b))
aG=Fn17991(m,aE,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if aG==0{goto i
}
l=l1
g=l2
j:aI= *_i32(a,uint32(b)+8)
aJ= *_i32(a,uint32(l0)+132)
aK=Fn17992(m,aI,f,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if aK==0{goto k
}
J= *_i32(a,uint32(b)+8)
aM= *_i32(a,uint32(b)+12)
if uint32(g)<uint32(aM){goto l
}
w=0
aP=Fn17993(m,J,l,w)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aP==0{c=w
goto a
}
K= *_i32(a,uint32(b)+12)
L=g-K
if L==0{p=w
goto c
}
aR= *_i32(a,uint32(l0)+132)
N=f+aR
O=1
P=N-O
aS=int32(*_u8(a,uint32(P)))
x=aS+O
*_u8(a,uint32(P))=uint8(x)
if x&255==x{goto d
}
aT= *_i32(a,uint32(l0)+132)
Q=aT-1
if Q==0{goto d
}
R=Q
o=N-2
m:aU=int32(*_u8(a,uint32(o)))
y=aU+1
*_u8(a,uint32(o))=uint8(y)
if y&255==y{goto d
}
S=1
T=R-S
if T!=0{R=T
o=o-S
goto m
}
d:aV= *_i32(a,uint32(b)+8)
aW= *_i32(a,uint32(b))
aX=Fn17991(m,aV,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX!=0{l=l+K
g=L
goto j
}
c=0
a:return c
b:return 0
c:U=0
aZ=Fn22181(m,l0,3,U,U)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if aZ==0{c=p
goto a
}
V=16
W=e+V
d= *_i32(a,uint32(l0)+132)
if d==0{goto n
}
z=d+e
if d==1{goto o
}
A=0
B=A
X=A
p:q=z+B
Y=q+15
a1=int32(*_u8(a,uint32(q+126)))
a2=int32(*_u8(a,uint32(Y)))
Z=a1+(X+a2)
*_u8(a,uint32(Y))=uint8(Z)
aa=q+14
a3=int32(*_u8(a,uint32(q+125)))
a4=int32(*_u8(a,uint32(aa)))
ab=8
ac=a3+(a4+int32(uint32(Z)>>(uint(ab)%32)))
*_u8(a,uint32(aa))=uint8(ac)
C=int32(uint32(ac)>>(uint(ab)%32))
D=B-2
if A-d&-2!=D{B=D
X=C
goto p
}
ad=z+D
ae=ad+15
if d&1==0{aj=C
ak=ae
goto q
}
af=C
r=ae
ag=ad+127
r:ah=1
a5=int32(*_u8(a,uint32(ag-ah)))
a6=int32(*_u8(a,uint32(r)))
ai=a5+(af+a6)
*_u8(a,uint32(r))=uint8(ai)
aj=int32(uint32(ai)>>8)
ak=r-ah
q:s= *_i32(a,uint32(l0)+132)
if aj==0{u=s
goto e
}
if s==d{u=s
goto e
}
al=d-s
t=ak
s:a7=int32(*_u8(a,uint32(t)))
E=a7+1
*_u8(a,uint32(t))=uint8(E)
if E&255==E{goto t
}
am=1
an=al+am
if an!=0{al=an
t=t-am
goto s
}
t:a8= *_i32(a,uint32(l0)+132)
u=a8
e:h=u+W
i=1
ao=h-i
a9=int32(*_u8(a,uint32(ao)))
F=255
ap=a9+k&F
*_u8(a,uint32(ao))=uint8(ap)
aq=h-2
ba=int32(*_u8(a,uint32(aq)))
G=8
ar=ba+int32(uint32(ap)>>(uint(G)%32))+int32(uint32(k)>>8)&F
*_u8(a,uint32(aq))=uint8(ar)
as=h-3
bb=int32(*_u8(a,uint32(as)))
at=bb+int32(uint32(ar)>>(uint(G)%32))+int32(uint32(k)>>(uint(V)%32))&F
*_u8(a,uint32(as))=uint8(at)
au=h-4
bc=int32(*_u8(a,uint32(au)))
av=bc+int32(uint32(at)>>(uint(G)%32))+int32(uint32(k)>>24)
*_u8(a,uint32(au))=uint8(av)
if uint32(av)<256{c=i
goto a
}
bd= *_i32(a,uint32(l0)+132)
aw=bd-4
if aw==0{c=i
goto a
}
v=h-5
ax=aw
u:be=int32(*_u8(a,uint32(v)))
H=be+1
*_u8(a,uint32(v))=uint8(H)
if H&255==H{c=i
goto a
}
ay=1
az=ax-ay
if az!=0{v=v-ay
ax=az
goto u
}
c=i
goto a
g:base.MemoryCopy(m,f,b+16,I)
goto h
i:return 0
k:return 0
l:n=0
aN=Fn17993(m,J,f,n)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if aN==0{c=n
goto a
}
if g==0{p=n
goto c
}
base.MemoryCopy(m,l,f,g)
p=n
goto c
n:u=0
goto e
o:af=0
r=d+W-1
ag=z+127
goto r
}
func Fn22830(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,J,K,b,L,j,t,c,N,O,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,u,v,k,d,l,w int32
var x,e,f,y,aL,g,aM,aN,z,aO,aP,aQ,A,aR,aS,aT int32
var B,aU,aV,aW,n,o,p,h,C,aX,aY,aZ,q,D,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,r,E,i,be int32
var bf,bg,F,bh int32
var s,bi,G,bj,bk,H int64
I=m.G0
J=m.G4
if I-J<65536{goto b
}
K=m.G0
m.G0=K-32
b=l0+208
s=0
*_i64(a,uint32(b)+364)=s
*_i64(a,uint32(b)+48)=s
*_i64(a,uint32(b)+56)=s
if l2==12{goto c
}
G=0
*_i64(a,uint32(b)+72)=G
*_i64(a,uint32(b)+64)=G
j=b- -64
if uint32(l2)<16{goto d
}
t=l2
c=l1
e:N=int32(*_u8(a,uint32(b)+64))
O=int32(*_u8(a,uint32(c)))
P=N^O
*_u8(a,uint32(b)+64)=uint8(P)
Q=int32(*_u8(a,uint32(b)+65))
R=int32(*_u8(a,uint32(c+1)))
S=Q^R
*_u8(a,uint32(b)+65)=uint8(S)
T=int32(*_u8(a,uint32(b)+66))
U=int32(*_u8(a,uint32(c+2)))
V=T^U
*_u8(a,uint32(b)+66)=uint8(V)
W=int32(*_u8(a,uint32(b)+67))
X=int32(*_u8(a,uint32(c+3)))
Y=W^X
*_u8(a,uint32(b)+67)=uint8(Y)
Z=int32(*_u8(a,uint32(b)+68))
aa=int32(*_u8(a,uint32(c+4)))
ab=Z^aa
*_u8(a,uint32(b)+68)=uint8(ab)
ac=int32(*_u8(a,uint32(b)+69))
ad=int32(*_u8(a,uint32(c+5)))
ae=ac^ad
*_u8(a,uint32(b)+69)=uint8(ae)
af=int32(*_u8(a,uint32(b)+70))
ag=int32(*_u8(a,uint32(c+6)))
ah=af^ag
*_u8(a,uint32(b)+70)=uint8(ah)
ai=int32(*_u8(a,uint32(b)+71))
aj=int32(*_u8(a,uint32(c+7)))
ak=ai^aj
*_u8(a,uint32(b)+71)=uint8(ak)
al=int32(*_u8(a,uint32(b)+72))
am=int32(*_u8(a,uint32(c+8)))
an=al^am
*_u8(a,uint32(b)+72)=uint8(an)
ao=int32(*_u8(a,uint32(b)+73))
ap=int32(*_u8(a,uint32(c+9)))
aq=ao^ap
*_u8(a,uint32(b)+73)=uint8(aq)
ar=int32(*_u8(a,uint32(b)+74))
as=int32(*_u8(a,uint32(c+10)))
at=ar^as
*_u8(a,uint32(b)+74)=uint8(at)
au=int32(*_u8(a,uint32(b)+75))
av=int32(*_u8(a,uint32(c+11)))
aw=au^av
*_u8(a,uint32(b)+75)=uint8(aw)
ax=int32(*_u8(a,uint32(b)+76))
ay=int32(*_u8(a,uint32(c+12)))
az=ax^ay
*_u8(a,uint32(b)+76)=uint8(az)
aA=int32(*_u8(a,uint32(b)+77))
aB=int32(*_u8(a,uint32(c+13)))
aC=aA^aB
*_u8(a,uint32(b)+77)=uint8(aC)
aD=int32(*_u8(a,uint32(b)+78))
aE=int32(*_u8(a,uint32(c+14)))
aF=aD^aE
*_u8(a,uint32(b)+78)=uint8(aF)
aG=int32(*_u8(a,uint32(b)+79))
aH=int32(*_u8(a,uint32(c+15)))
aI=aG^aH
*_u8(a,uint32(b)+79)=uint8(aI)
aJ= *_i32(a,uint32(b)+360)
m.T0[aJ].(func(*base.Module,int32,int32))(m,j,l0+304)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
u=16
v=c+u
k=t-u
if 15<uint32(k){t=k
c=v
goto e
}
d=k
l=v
f:if d!=0{goto g
}
h:a2=int32(*_u8(a,uint32(b)+75))
a3=a2^int32(uint32(l2)>>29)
*_u8(a,uint32(b)+75)=uint8(a3)
a4=int32(*_u8(a,uint32(b)+76))
a5=a4^int32(uint32(l2)>>21)
*_u8(a,uint32(b)+76)=uint8(a5)
a6=int32(*_u8(a,uint32(b)+77))
a7=a6^int32(uint32(l2)>>13)
*_u8(a,uint32(b)+77)=uint8(a7)
a8=int32(*_u8(a,uint32(b)+78))
a9=a8^int32(uint32(l2)>>5)
*_u8(a,uint32(b)+78)=uint8(a9)
ba=int32(*_u8(a,uint32(b)+79))
bb=ba^l2<<3
*_u8(a,uint32(b)+79)=uint8(bb)
bc= *_i32(a,uint32(b)+360)
m.T0[bc].(func(*base.Module,int32,int32))(m,j,l0+304)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
bj= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b))=bj
bk= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+8)=bk
r= *_i32(a,uint32(b)+76)
E=8
i=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(r,E)+1
i:H=0
*_i64(a,uint32(b)+72)=H
*_i64(a,uint32(b)+64)=H
be= *_i32(a,uint32(b)+376)
bf= *_i32(a,uint32(b)+372)
m.T0[bf].(func(*base.Module,int32,int32,int32))(m,b,l0+240,be)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
F=8
*_i32(a,uint32(b)+12)=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(F)%32))^base.I32_rotr(i,F)
bh=m.G0
m.G0=bh+32
return 1
b:base.Wasm_trap_unreachable()
for{}
c:L= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=L
bi= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=bi
*_i32(a,uint32(b)+12)=16777216
i=2
goto i
d:d=l2
l=l1
goto f
a:return 0
g:w=d&3
x=0
if 4<=uint32(d){goto j
}
o=x
k:p=l+o
h=b+o- -64
C=w
l:aX=int32(*_u8(a,uint32(h)))
aY=int32(*_u8(a,uint32(p)))
aZ=aX^aY
*_u8(a,uint32(h))=uint8(aZ)
q=1
D=C-q
if D!=0{p=p+q
h=h+q
C=D
goto l
}
m:a0= *_i32(a,uint32(b)+360)
m.T0[a0].(func(*base.Module,int32,int32))(m,j,l0+304)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto h
j:e=x
n:f=b+e
y=f- -64
aL=int32(*_u8(a,uint32(y)))
g=l+e
aM=int32(*_u8(a,uint32(g)))
aN=aL^aM
*_u8(a,uint32(y))=uint8(aN)
z=f+65
aO=int32(*_u8(a,uint32(z)))
aP=int32(*_u8(a,uint32(g+1)))
aQ=aO^aP
*_u8(a,uint32(z))=uint8(aQ)
A=f+66
aR=int32(*_u8(a,uint32(A)))
aS=int32(*_u8(a,uint32(g+2)))
aT=aR^aS
*_u8(a,uint32(A))=uint8(aT)
B=f+67
aU=int32(*_u8(a,uint32(B)))
aV=int32(*_u8(a,uint32(g+3)))
aW=aU^aV
*_u8(a,uint32(B))=uint8(aW)
n=e+4
if d&12!=n{e=n
goto n
}
if w==0{goto m
}
o=n
goto k
}
func Fn23428(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var F,h,e,G,H,I,J,s,l,n,K,L,c,N,O,P int32
var Q,R,S,T,f,g,U,V,W,X,d,Y,Z,aa,ab,ac int32
var ad,i,j,ae,af,o,ag,t,u,v,ah,w,x,ai,b,aj int32
var y,z,ak,al,am,A,B,C,an,D,ao,ap,p,E,q,aq int32
var r,ar,as,at,au,av,aw,ax,ay int32
var k int64
F=m.G0
h=F-32
m.G0=h
e= *_i32(a,uint32(l0)+248)
if e==0{goto g
}
G=int32(*_u8(a,uint32(l0)+220))
if G==1{goto k
}
I= *_i32(a,uint32(e)+4)
J=int32(*_i16(a,uint32(e)+34))
s=12
l=I+J*s
n=l-s
K=int32(*_u16(a,uint32(l-4)))
if K!=0{goto c
}
if l2==0{goto e
}
L= *_i32(a,uint32(l2)+4)
switch L-6{case 0:goto l
case 1:goto m
default:}
c:as= *_i32(a,uint32(n))
*_i32(a,uint32(h)+16)=as
Fn22913(m,l0,9590413,h+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g:if l1==0{goto f
}
au= *_i32(a,uint32(l0))
Fn22853(m,au,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f:m.G0=h+32
return
n:aw= *_i32(a,uint32(l0))
Fn22853(m,aw,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn23491(m,l0,e,n,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto f
k:Fn22913(m,l0,8565468,0)
a=m.M
H=m.ExcPending
if H==0{goto g
}
a:return
h:ag= *_i32(a,uint32(e)+28)
*_i32(a,uint32(e)+28)=o|ag
t=l-2
u=int32(*_u16(a,uint32(t)))
v=u|o
*_u16(a,uint32(t))=uint16(v)
if u&1==0{goto i
}
if v&96==0{goto i
}
Fn22913(m,l0,9170933,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i:w=0
if l1==w{r=w
goto j
}
x=int32(*_u8(a,uint32(l1)))
if x!=60{goto o
}
ai= *_i32(a,uint32(l0))
b=Fn22872(m,ai,52)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if b==0{goto n
}
k=0
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b))=k
*_i64(a,uint32(b)+8)=k
y=0
*_i32(a,uint32(b)+48)=y
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+16)=k
z=1
*_i32(a,uint32(b)+24)=z
ak=65535
*_u16(a,uint32(b)+34)=uint16(ak)
al=173
*_u8(a,uint32(b))=uint8(al)
*_i32(a,uint32(b)+12)=l1
am= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+4)=am&4194824
A= *_i32(a,uint32(l1)+24)
if y<A{goto p
}
C=z
q:an= *_i32(a,uint32(l0))
D= *_i32(a,uint32(an)+132)
if C<=D{q=b
goto r
}
*_i32(a,uint32(h))=D
Fn22913(m,l0,9538071,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*_u8(a,uint32(b)))
p=b
E=ap
s:if E&255==72{r=p
goto j
}
q=p
r:aq=int32(*_u8(a,uint32(l-7)))
*_u8(a,uint32(q)+1)=uint8(aq)
r=q
j:Fn23491(m,l0,e,n,r)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto f
l:d= *_i32(a,uint32(l2))
if d==0{goto c
}
Y=int32(*_u8(a,uint32(d)))
if Y&223!=83{i=d
j=115
goto d
}
Z=int32(*_u8(a,uint32(d)+1))
if Z&223!=84{goto t
}
aa=int32(*_u8(a,uint32(d)+2))
if aa&223!=79{goto u
}
ab=int32(*_u8(a,uint32(d)+3))
if ab&223!=82{goto v
}
ac=int32(*_u8(a,uint32(d)+4))
if ac&223!=69{goto w
}
ad=int32(*_u8(a,uint32(d)+5))
if ad&223==68{goto x
}
i=d+5
j=100
d:ae=int32(*_u8(a,uint32(i)))
af=int32(*_u8(a,uint32(ae)+uint32(_consts[124])))
if j!=af{goto c
}
x:o=64
goto h
e:W=int32(*_u16(a,uint32(e)+36))
X=W-1
*_u16(a,uint32(e)+36)=uint16(X)
o=32
goto h
m:c= *_i32(a,uint32(l2))
if c==0{goto c
}
N=int32(*_u8(a,uint32(c)))
if N&223!=86{f=c
g=118
goto b
}
O=int32(*_u8(a,uint32(c)+1))
if O&223!=73{goto y
}
P=int32(*_u8(a,uint32(c)+2))
if P&223!=82{goto z
}
Q=int32(*_u8(a,uint32(c)+3))
if Q&223!=84{goto A
}
R=int32(*_u8(a,uint32(c)+4))
if R&223!=85{goto B
}
S=int32(*_u8(a,uint32(c)+5))
if S&223!=65{goto C
}
T=int32(*_u8(a,uint32(c)+6))
if T&223==76{goto e
}
f=c+6
g=108
b:U=int32(*_u8(a,uint32(f)))
V=int32(*_u8(a,uint32(U)+uint32(_consts[124])))
if g!=V{goto c
}
goto e
y:f=c+1
g=105
goto b
z:f=c+2
g=114
goto b
A:f=c+3
g=116
goto b
B:f=c+4
g=117
goto b
C:f=c+5
g=97
goto b
t:i=d+1
j=116
goto d
u:i=d+2
j=111
goto d
v:i=d+3
j=114
goto d
w:i=d+4
j=101
goto d
o:p=l1
E=x
goto s
p:B=A+1
*_i32(a,uint32(b)+24)=B
C=B
goto q
}
func Fn24885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,B,C,b,D,i,E,h,F,c,G,H,d,I,g,J int32
var K,j,L,k,N,O,P,Q,R,l,n,o,p,q,S,r int32
var T,U,V,s,W,X,Y,Z,aa,ab,ac,ad,ae,af,e,ag int32
var ah,t,ai,aj,ak,al,am,u,an,ao,ap,aq,ar,v,as,at int32
var au,av,w,aw,ax,x,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,y,aN,aO,z,aP,aQ,aR int32
var f int64
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
b=C-48
m.G0=b
D=int32(*_u8(a,uint32(l0)+18))
if l2!=0{goto i
}
i=0
j:E=D&251|i
*_u8(a,uint32(l0)+18)=uint8(E)
h=0
*_u16(a,uint32(l0)+16)=uint16(h)
*_i32(a,uint32(l3))=h
f=0
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+32)=f
*_i32(a,uint32(b))=l0
F= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=F
c=b+24
*_i32(a,uint32(c)+8)=h
*_i64(a,uint32(c))=f
*_i64(a,uint32(b)+16)=73014444032
G=int32(*_u16(a,uint32(l0)+14))
H=int32(*_u16(a,uint32(l0)+12))
d=G&H
*_u16(a,uint32(b)+8)=uint16(d)
if d&32==0{goto f
}
I= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(I)+28)
if g!=0{goto k
}
l:j= *_i32(a,uint32(b))
L=32
*_u16(a,uint32(j)+16)=uint16(L)
*_i32(a,uint32(b)+12)=9264706
k=4
*_i32(a,uint32(b)+16)=k
N=int32(*_u8(a,uint32(j)+18))
if N&k==0{goto m
}
n:if g==0{goto o
}
Q= *_i32(a,uint32(g))
Fn25222(m,Q,c)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
a:ax= *_i32(a,uint32(b)+36)
if ax!=0{goto c
}
x= *_i32(a,uint32(b)+12)
if x==0{goto c
}
*_i32(a,uint32(l0)+8)=x
ay= *_i32(a,uint32(c)+4)
if ay!=0{goto p
}
q:aB= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(aB)+20)
if aC==0{goto g
}
aD= *_i32(a,uint32(b)+12)
aE=Fn37997(m,aD)
a=m.M
aF= *_i32(a,uint32(c)+8)
aG= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(aG)+20)
if uint32(aE+aF)<=uint32(aH){goto g
}
Fn24512(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
g:aJ= *_i32(a,uint32(b)+36)
if aJ!=0{goto c
}
aK= *_i32(a,uint32(b)+12)
aL= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(aL)+4)
y=m.T0[aM].(func(*base.Module,int32,int32,int32)int32)(m,l1,aK,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(b)+36)=y
if y!=0{goto c
}
*_i32(a,uint32(l3))=1
aO= *_i32(a,uint32(c)+4)
if aO!=0{goto r
}
z=16
s:aP= *_i32(a,uint32(b+z))
*_i32(a,uint32(l0)+4)=aP
c:Fn24512(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR= *_i32(a,uint32(b)+36)
m.G0=b+48
return aR
h:base.Wasm_trap_unreachable()
for{}
i:i=4
goto j
f:l=8
if d&l!=0{goto t
}
n=4
if d&n==0{goto u
}
o=n
p=9385427
q=5
v:S= *_i32(a,uint32(b))
*_u16(a,uint32(S)+16)=uint16(o)
*_i32(a,uint32(b)+16)=q
*_i32(a,uint32(b)+12)=p
goto a
k:J= *_i32(a,uint32(g)+4)
K=int32(*_u8(a,uint32(J)))
if K!=0{goto f
}
goto l
m:O=int32(*_u8(a,uint32(l1)+1076))
if O&128==0{goto a
}
goto n
o:Fn25222(m,9844351,c)
a=m.M
P=m.ExcPending
if P==0{goto a
}
b:return 0
u:r= *_i32(a,uint32(l1)+2092)
if r==0{goto d
}
T= *_i32(a,uint32(r)+8)
U=int32(*_u8(a,uint32(T)))
if U==0{goto d
}
if d&256==0{goto d
}
Fn24333(m,l1,b+44,b+40)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
s= *_i32(a,uint32(b))
W=256
*_u16(a,uint32(s)+16)=uint16(W)
*_i64(a,uint32(b)+16)=60129542157
*_i32(a,uint32(b)+12)=9231935
X=int32(*_u8(a,uint32(s)+18))
if X&4==0{goto w
}
x:Z= *_i32(a,uint32(b)+4)
aa= *_i32(a,uint32(Z)+28)
ab= *_i32(a,uint32(b)+44)
ac= *_i32(a,uint32(b)+40)
ad=Fn25230(m,aa,ab,ac,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(b)+36)=ad
goto a
t:o=l
p=9385405
q=6
goto v
d:af= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(af)+28)
if e==0{goto e
}
ag= *_i32(a,uint32(e)+8)
ah=int32(*_u8(a,uint32(ag)))
if ah==0{goto e
}
if d&128==0{goto e
}
t= *_i32(a,uint32(b))
ai=128
*_u16(a,uint32(t)+16)=uint16(ai)
*_i32(a,uint32(b)+16)=13
*_i32(a,uint32(b)+12)=9405288
aj=int32(*_u8(a,uint32(t)+18))
if aj&4==0{goto y
}
z:al=Fn25231(m,e,c)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(b)+36)=al
goto a
w:Y=int32(*_u8(a,uint32(l1)+1076))
if Y&128==0{goto a
}
goto x
e:if d&2!=0{goto A
}
if d&1==0{goto a
}
v= *_i32(a,uint32(b))
as=1
*_u16(a,uint32(v)+16)=uint16(as)
*_i64(a,uint32(b)+16)=12884901890
*_i32(a,uint32(b)+12)=9249465
at=int32(*_u8(a,uint32(v)+18))
if at&4==0{goto B
}
C:if e!=0{goto D
}
w=9844351
E:Fn25222(m,w,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
goto a
y:ak=int32(*_u8(a,uint32(l1)+1076))
if ak&128==0{goto a
}
goto z
A:u= *_i32(a,uint32(b))
an=2
*_u16(a,uint32(u)+16)=uint16(an)
*_i32(a,uint32(b)+16)=1
*_i32(a,uint32(b)+12)=9249592
ao=int32(*_u8(a,uint32(u)+18))
if ao&4==0{goto F
}
G:aq=Fn25221(m,e,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(b)+36)=aq
goto a
F:ap=int32(*_u8(a,uint32(l1)+1076))
if ap&128==0{goto a
}
goto G
B:au=int32(*_u8(a,uint32(l1)+1076))
if au&128==0{goto a
}
goto C
D:av= *_i32(a,uint32(e))
w=av
goto E
p:az=Fn24886(m,l0,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
*_i32(a,uint32(b)+36)=az
goto q
r:z=20
goto s
}
func Fn26212(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var k,ad,b,l,ae,f,af,n,ag,E,ah,F,G,H,ai,c int32
var aj,o,I,J,h,K,ak,g,al,p,am,L,an,ao,ap,d int32
var aq,ar,N,as,at,O,q,r,P,au,av,Q,R,S,aw,i int32
var T,ax,s,t,ay,U,V,az,aA,e,aB,aC,W,aD,aE,X int32
var aF,aG,aH,j,u,aI,aJ,Y,aK,aL,aM,Z,aN,v,w,x int32
var aO,aP,y,z,aQ,aa,aR,aS,A,ab,aT,B,C,D,aU,aV int32
var ac,aW,aX int64
k=0
ad=m.G0
b=ad-32
m.G0=b
l= *_i32(a,uint32(l0)+uint32(_consts[125]))
ae=int32(*_u8(a,uint32(l)+77))
*_i32(a,uint32(b)+24)=k
ac=0
*_i64(a,uint32(b)+16)=ac
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=ac
if ae!=0{goto i
}
f=3
j:af= *_i32(a,uint32(l0)+480)
n=base.I32_div_s(af+15,int32(16))
ag=int32(*_u8(a,uint32(l)+67))
if ag==0{goto k
}
E=base.B2i32(1<l3)
ah= *_i32(a,uint32(l0)+uint32(_consts[126]))
if ah==0{goto l
}
F=E
m:I=k
J=F
h=0
n:K=l0+14144
ak= *_i32(a,uint32(l0)+uint32(_consts[127]))
g=0
o:if g!=12{goto p
}
ao= *_i32(a,uint32(l0)+uint32(_consts[128]))
if ao!=h{goto q
}
r:d=0
s:if d!=12{goto t
}
if l4==0{goto a
}
at= *_i32(a,uint32(l1))
if at==0{goto a
}
if l3!=ak{goto u
}
if J==0{goto a
}
s=l3
t=l3*420-412
v:if s<2{goto a
}
ay= *_i32(a,uint32(l1))
U=ay+t
V=U+12
az= *_i32(a,uint32(l0)+uint32(_consts[128]))
if az!=h{goto w
}
x:e=0
y:if e!=12{goto z
}
s=s-1
t=t-420
goto v
i:f=1
goto j
l:if 1<l3{goto A
}
G=48
B:H=2
ai= *_i32(a,uint32(l0)+484)
c=0
C:if c==f<<(uint(H)%32){goto D
}
if c!=0{goto E
}
o=0
F: *_i32(a,uint32(c+b))=int32(4096)<<(uint(2-o)%32)
*_i32(a,uint32(b+16+c))=(ai<<(uint(H)%32)+12)& -16>>(uint(o)%32)*G
c=c+4
goto C
k:F=base.B2i32(1<l3)
goto m
A:G=n<<4
goto B
D:I=1
J=E
h=38016
goto n
E:aj= *_i32(a,uint32(l)+96)
o=aj
goto F
p:al= *_i32(a,uint32(b+16+g))
p=l0+g
am= *_i32(a,uint32(p)+uint32(_consts[129]))
if al!=am{goto G
}
H:g=g+4
goto o
G:L= *_i32(a,uint32(p)+uint32(_consts[130]))
if L!=0{goto I
}
J: *_i32(a,uint32(p)+uint32(_consts[130]))=0
goto H
I:an= *_i32(a,uint32(L-4))
Fn38023(m,an)
a=m.M
goto J
q:ap= *_i32(a,uint32(l0)+uint32(_consts[131]))
Fn26114(m,ap)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[131]))=0
goto r
t:aq= *_i32(a,uint32(d+b))
ar= *_i32(a,uint32(d+(l0+14172)))
if aq!=ar{goto K
}
L:d=d+4
goto s
K:N=d+K
as= *_i32(a,uint32(N))
Fn26114(m,as)
a=m.M
*_i32(a,uint32(N))=0
goto L
a:aE= *_i32(a,uint32(l0)+uint32(_consts[132]))
if n!=aE{goto M
}
N: *_i32(a,uint32(l0)+uint32(_consts[128]))=h
aW= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+uint32(_consts[133]))=aW
aF= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[134]))=aF
aX= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+uint32(_consts[129]))=aX
aG= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+uint32(_consts[135]))=aG
*_i32(a,uint32(l0)+uint32(_consts[127]))=l3
*_i32(a,uint32(l0)+uint32(_consts[132]))=n
if I==0{goto b
}
Fn26214(m,l0,K,l0+14168,f)
a=m.M
aH=m.ExcPending
if aH!=0{goto c
}
j=0
O:if j!=f<<2{goto P
}
if l3<2{goto b
}
if l4==0{goto d
}
aM= *_i32(a,uint32(l1))
if aM!=0{goto e
}
Z=420
if l3!=0{goto Q
}
R:v=l3*Z
w=Fn26112(m,v)
a=m.M
if w==0{goto f
}
if v!=0{goto S
}
T:x=w
U: *_i32(a,uint32(l1))=x
if x!=0{goto e
}
aO= *_i32(a,uint32(l0)+44)
Fn26098(m,aO,2,8664273,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
e:y=l3
z=l3*420-412
V:if y<2{goto d
}
aQ= *_i32(a,uint32(l1))
aa=aQ+z
Fn26214(m,l0,aa,aa+12,f)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
y=y-1
z=z-420
goto V
u:O= *_i32(a,uint32(l0)+uint32(_consts[127]))
q=O
r=O*420-412
W:if q<=1{goto X
}
av= *_i32(a,uint32(l1))
Q=av+r
R=Q+12
S=0
aw= *_i32(a,uint32(R))
Fn26114(m,aw)
a=m.M
*_i32(a,uint32(R))=S
i=S
Y:if i==12{goto Z
}
T=Q+i
ax= *_i32(a,uint32(T))
Fn26114(m,ax)
a=m.M
*_i32(a,uint32(T))=0
i=i+4
goto Y
X:P= *_i32(a,uint32(l1))
if P!=0{goto aa
}
ab: *_i32(a,uint32(l1))=0
goto a
aa:au= *_i32(a,uint32(P-4))
Fn38023(m,au)
a=m.M
goto ab
Z:q=q-1
r=r-420
goto W
w:aA= *_i32(a,uint32(V))
Fn26114(m,aA)
a=m.M
*_i32(a,uint32(V))=0
goto x
z:aB= *_i32(a,uint32(e+b))
aC= *_i32(a,uint32(e+(l0+14172)))
if aB!=aC{goto ac
}
ad:e=e+4
goto y
ac:W=e+U
aD= *_i32(a,uint32(W))
Fn26114(m,aD)
a=m.M
*_i32(a,uint32(W))=0
goto ad
M:X= *_i32(a,uint32(l2))
if X!=0{goto ae
}
af:goto N
ae:Fn26114(m,X)
a=m.M
*_i32(a,uint32(l2))=0
goto af
b:m.G0=b+32
return
c:return
P:u=l0+j
aI= *_i32(a,uint32(u)+uint32(_consts[130]))
if aI!=0{goto g
}
aJ= *_i32(a,uint32(u)+uint32(_consts[129]))
Y=Fn26111(m,8,aJ)
a=m.M
*_i32(a,uint32(u)+uint32(_consts[130]))=Y
if Y!=0{goto g
}
aK= *_i32(a,uint32(l0)+44)
Fn26098(m,aK,2,9160264,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
g:j=j+4
goto O
d:aS= *_i32(a,uint32(l2))
if aS!=0{goto b
}
A= *_i32(a,uint32(l0)+uint32(_consts[132]))
ab=4
if A!=0{goto ag
}
ah:B=A*ab
C=Fn26112(m,B)
a=m.M
if C==0{goto h
}
if B!=0{goto ai
}
aj:D=C
ak: *_i32(a,uint32(l2))=D
if D!=0{goto b
}
aU= *_i32(a,uint32(l0)+44)
Fn26098(m,aU,2,8495819,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
goto b
f:x=0
goto U
Q:aN=base.I32_div_u_s(int32(2147418101),l3)
if uint32(aN)<uint32(Z){goto f
}
goto R
S:base.MemoryFill(m,w,int32(0),v)
goto T
h:D=0
goto ak
ag:aT=base.I32_div_u_s(int32(2147418101),A)
if uint32(aT)<uint32(ab){goto h
}
goto ah
ai:base.MemoryFill(m,C,int32(0),B)
goto aj
}
func Fn27212(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32){a:=m.M
var d,aY,aZ,aa,b,g,a0,ab,a1,ac,a2,h,a3,a4,a5,a6 int32
var ad,ae,af,ag,ah,ai,aj,ak,a7,al,am,u,e,f,v,c int32
var an,w,a8,ao,ap,aq,ar,as,at,au,av,x,y,z,A,i int32
var aw,j,k,l,B,C,D,E,a9,ba,ax,bb,F,bc,ay,G int32
var az,aA,H,n,aB,aC,o,bd,aD,I,J,aE,aF,be,aG,K int32
var aH,aI,L,p,aJ,aK,q,bf,aL,N,O,aM,aN,P,Q,R int32
var aO,aP,aQ,aR,aS,S,T,U,r,V,W,bg,X,s,aT,aU int32
var t,bh,aV,Y,Z,aW,aX int32
d=0
aY= *_i32(a,uint32(l0)+204)
if aY<=d{aZ= *_i32(a,uint32(l0)+636)
aa=base.B2i32(aZ!=0)
}else{aa=1
}
b=l14-8
g= *_i32(a,uint32(l0)+292)
a0= *_i32(a,uint32(l0)+288)
ab= *_i32(a,uint32(l0)+636)
if ab==0{a1= *_i32(a,uint32(l0)+620)
ac=int32(1)<<(uint(l14)%32)
a2= *_i32(a,uint32(l0)+616)
h=128
a3= *_i32(a,uint32(l0)+612)
a4= *_i32(a,uint32(l0)+604)
a5= *_i32(a,uint32(l0)+600)
a6= *_i32(a,uint32(l0)+608)
ae=a1<<(uint(b)%32)-ac
af=a2-h
ag=a3-h
ah=a4-h
ai=a5-h
aj=a6<<(uint(b)%32)-ac
}else{ad=64
ae=d
af=ad
ag=d
ah=ad
ai=d
aj=0
}
ak=0
a7= *_i32(a,uint32(l0)+628)
if a7!=0{al=int32(235)<<(uint(b)%32)
if l17!=0{am=al
}else{am=int32(240)<<(uint(b)%32)
}
e=int32(256)<<(uint(b)%32)-1
f=am
v=al
c=int32(16)<<(uint(b)%32)
}else{u=int32(256)<<(uint(b)%32)-1
e=u
f=u
v=u
c=0
}
an=1
w=an<<(uint(g-1)%32)
a8= *_i32(a,uint32(l0)+120)
ao=l12<<(uint(l15^an)%32)
ap=0
if ap<ao{aq=ao
}else{aq=ap
}
ar=l13<<(uint(l16^1)%32)
as=0
if as<ar{at=ar
}else{at=as
}
au=l11<<2
av=l6<<1
x=l3
y=l4
z=l8
A=l9
i=d
for{if i!=aq{aw=l2+i<<(uint(l15)%32)*l5<<1
j=aw
k=x
l=y
B=at
C=A
D=z
E=aw
for{if B==0{break
}
if l16!=0{a9=int32(*_u16(a,uint32(j)))
ba=int32(*_u16(a,uint32(j+2)))
ax=1
F=int32(uint32(a9+ba+ax)>>(uint(ax)%32))
}else{bb=int32(*_u16(a,uint32(E)))
F=bb
}
if aa!=0{bc= *_i32(a,uint32(D))
ay=int32(*_u16(a,uint32(k)))
G=(ai*ay+F*ah)>>6+aj
if G<e{az=G
}else{az=e
}
aA=0
if aA<=G{H=az
}else{H=aA
}
n=l14-8
aB=H>>(uint(n)%32)
aC=l1+1024+aB<<2
o= *_i32(a,uint32(aC))
if n==0{I=o
}else{if aB==255{I=o
}else{bd= *_i32(a,uint32(aC+4))
aD= -1
I=int32(int64((bd-o)*(H&int32(int64(aD<<(uint(n)%32))^int64(aD))))+int64(int32(1)<<(uint(l14-9)%32)))>>(uint(n)%32)+o
}
}
J=int32(int64(bc*I)+int64(w))>>(uint(g)%32)+ay
if J<f{aE=J
}else{aE=f
}
if J<c{aF=c
}else{aF=aE
}
*_u16(a,uint32(k))=uint16(aF)
}else{}
if base.B2i32(ab!=ak)|base.B2i32(ak<a0)!=0{be= *_i32(a,uint32(C))
aG=int32(*_u16(a,uint32(l)))
K=(ag*aG+F*af)>>6+ae
if K<e{aH=K
}else{aH=e
}
aI=0
if aI<=K{L=aH
}else{L=aI
}
p=l14-8
aJ=L>>(uint(p)%32)
aK=l1+2048+aJ<<2
q= *_i32(a,uint32(aK))
if p==0{N=q
}else{if aJ==255{N=q
}else{bf= *_i32(a,uint32(aK+4))
aL= -1
N=int32(int64((bf-q)*(L&int32(int64(aL<<(uint(p)%32))^int64(aL))))+int64(int32(1)<<(uint(l14-9)%32)))>>(uint(p)%32)+q
}
}
O=int32(int64(be*N)+int64(w))>>(uint(g)%32)+aG
if O<f{aM=O
}else{aM=f
}
if O<c{aN=c
}else{aN=aM
}
*_u16(a,uint32(l))=uint16(aN)
}else{}
P=4
Q=2
j=j+P
k=k+Q
l=l+Q
B=B-1
C=C+P
D=D+P
E=E+Q
continue
break
}
x=x+av
y=y+av
z=z+au
A=A+au
i=i+1
continue
}
break
break
}
if a8<=0{}else{R=0
aO=l12<<1
if R<aO{aP=aO
}else{aP=R
}
aQ=l13<<1
aR=0
if aR<aQ{aS=aQ
}else{aS=aR
}
S=l2
T=l7
U=R
for{if U==aP{break
}
r=S
V=T
W=aS
for{if W!=0{bg= *_i32(a,uint32(V))
X=int32(*_u16(a,uint32(r)))
s=l14-8
aT=X>>(uint(s)%32)
aU=l1+aT<<2
t= *_i32(a,uint32(aU))
if s==0{Y=t
}else{if aT==255{Y=t
}else{bh= *_i32(a,uint32(aU+4))
aV= -1
Y=int32(int64((bh-t)*(X&int32(int64(aV<<(uint(s)%32))^int64(aV))))+int64(int32(1)<<(uint(l14-9)%32)))>>(uint(s)%32)+t
}
}
Z=int32(int64(bg*Y)+int64(w))>>(uint(g)%32)+X
if Z<v{aW=Z
}else{aW=v
}
if Z<c{aX=c
}else{aX=aW
}
*_u16(a,uint32(r))=uint16(aX)
r=r+2
V=V+4
W=W-1
continue
}
break
break
}
S=S+l5<<1
T=T+l10<<2
U=U+1
continue
break
}
}
return
}
func Fn27256(m*base.Module,l0 int32)int32{a:=m.M
var d,aL,b,i,c,j,k,l,n,o,p,q,ac,B,C,D int32
var E,aM,aN,aO,e,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,ad int32
var F,G,aZ,t,H,a0,ae,af,r,u,ag,I,ah,ai,J,a1 int32
var K,a2,a3,aj,v,w,ak,f,L,N,O,x,P,y,Q,R int32
var s,g,S,al,T,U,a4,am,V,an,ao,ap,aq,a5,ar,a6 int32
var a7,a8,a9,as,z,at,au,av,W,h,aw,ax,ay,X,az,aA int32
var Y,aB,aC,aD,ba,aE,bb,bc,bd,Z,be,aF,aG,aH,aa,aI int32
var aJ,bf,ab,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,aK,A int32
var br int64
d=0
aL=m.G0
b=aL-48
m.G0=b
i=l0+2824
c=l0+1696
j=d
k=d
l=d
n=d
o=d
p=d
q=d
ac= -1
B=d
C=d
D=d
E=d
h:switch ac-1{case 0:W=j
h=k
aw=l
ax=n
ay=o
X=p
az=q
aA=B
Y=C
aB=D
aC=E
goto d
case 1:goto i
default:}
aM= *_i32(a,uint32(l0)+2824)
aN= *_i32(a,uint32(aM)+228)
aO= *_i32(a,uint32(aN)+uint32(_consts[136]))
if 2<=aO{goto j
}
k: *_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+24)=l
*_i32(a,uint32(b)+28)=q
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+44)=i
*_i32(a,uint32(b)+40)=c
Fn27229(m,c,l0+192,l0+1076)
a=m.M
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+24)=l
*_i32(a,uint32(b)+28)=q
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+44)=i
e= *_i32(a,uint32(i))
aP= *_i32(a,uint32(c)+196)
if uint32(aP-1)<2{goto a
}
aQ= *_i32(a,uint32(e)+uint32(_consts[137]))
if aQ!=0{goto a
}
aR=int32(*_u8(a,uint32(c)+876))
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(c)+946))
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(c)+1096))
if aT!=0{goto a
}
aU=int32(*_u8(a,uint32(c)+302))
if aU!=0{goto a
}
aV=int32(*_u8(a,uint32(c)+252))
if aV!=0{goto a
}
aW= *_i32(a,uint32(c)+1080)
if aW!=2{goto a
}
aX= *_i32(a,uint32(c)+1032)
if aX<2{goto a
}
aY=int32(*_u8(a,uint32(c)+1098))
if aY==0{goto a
}
e:K=0
*_u8(a,uint32(b)+11)=uint8(K)
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+24)=l
*_i32(a,uint32(b)+28)=q
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+44)=i
a2= *_i32(a,uint32(i))
Fn28618(m,a2,c,b+11)
a=m.M
a3=m.ExcPending
if a3!=0{Z=K
goto c
}
aj=K
v=c
w=i
ak=0
l:L=l
O=n
P=o
Q=q
s=ak
S=aj
T=D
f=L
N=O
x=P
y=Q
R=s
g=S
al=T
f:if R==0{goto m
}
if al!=0{goto n
}
*_i32(a,uint32(f)+208)=1
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+28)=y
*_i32(a,uint32(b)+32)=x
*_i32(a,uint32(b)+36)=N
*_i32(a,uint32(b)+40)=v
*_i32(a,uint32(b)+44)=w
a7=int32(*_u8(a,uint32(b)+11))
Fn29047(m,x,v,a7)
a=m.M
a8=m.ExcPending
if a8!=0{Z=g
goto c
}
a9= *_i32(a,uint32(y))
*_i32(a,uint32(a9)+208)=0
s=0
S=N+1
R=s
g=S
goto f
b:m.G0=b+48
return A
o:bq= *_i32(a,uint32(X))
aK=0
*_i32(a,uint32(bq)+208)=aK
A=aK
goto b
c:be=int32(m.ExcTag)
br=int64(m.ExcVals[0])
m.ExcPending=0
if be==0{goto p
}
m.ExcPending=1
q:return 0
d:if aB!=0{goto r
}
*_i32(a,uint32(h)+208)=1
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+16)=X
*_i32(a,uint32(b)+20)=W
*_i32(a,uint32(b)+24)=aw
*_i32(a,uint32(b)+28)=az
*_i32(a,uint32(b)+32)=ay
*_i32(a,uint32(b)+36)=ax
*_i32(a,uint32(b)+40)=Y
*_i32(a,uint32(b)+44)=aC
bc=int32(*_u8(a,uint32(b)+11))
Fn29047(m,W,Y,bc)
a=m.M
bd=m.ExcPending
if bd!=0{Z=aA
goto c
}
goto o
i:aj=B
v=C
w=E
ak=1
goto l
j: *_i32(a,uint32(l0)+1088)=0
goto k
a:ad= *_i32(a,uint32(e)+208)
if ad<2{goto e
}
F=ad-1
G=e+4
s:if F==0{goto t
}
ai= *_i32(a,uint32(G))
J= *_i32(a,uint32(ai)+uint32(_consts[138]))
if J!=0{goto u
}
v:F=F-1
G=G+4
goto s
t:aZ= *_i32(a,uint32(e)+228)
t=int32(*_u8(a,uint32(aZ)+uint32(_consts[139])))
H=e+t<<2
a0= *_i32(a,uint32(e)+uint32(_consts[140]))
ae=a0-t
af=0
if af<ae{goto w
}
r=af
x:u=r<<2
ag=0
I=base.B2i32(u==ag)
if I==ag{goto y
}
z:if r!=0{goto A
}
B:if I==0{goto C
}
D:ah=r<<5
if ah!=0{goto E
}
F:if I==0{goto G
}
H: *_i32(a,uint32(e)+208)=1
goto e
w:r=ae
goto x
y:base.MemoryFill(m,H+12524,int32(0),u)
goto z
A:base.MemoryFill(m,e+t+13524,int32(0),r)
goto B
C:base.MemoryFill(m,H+6524,int32(0),u)
goto D
E:base.MemoryFill(m,e+t<<5+14024,int32(255),ah)
goto F
G:base.MemoryFill(m,H+22024,int32(255),u)
goto H
u: *_i32(a,uint32(ai)+uint32(_consts[138]))=0
a1= *_i32(a,uint32(J))
*_i32(a,uint32(J))=a1-1
goto v
I:as=0
z= *_i32(a,uint32(U)+232)
if z==as{A=as
goto b
}
at= *_i32(a,uint32(z)+uint32(_consts[141]))
au=at+212
av=b+4
if av==0{goto J
}
*_i32(a,uint32(au)+4)=1
*_i32(a,uint32(au))=av
W=z
h=at
aw=f
ax=g
ay=x
X=z+243788
az=y
aA=g
Y=v
aB=0
aC=w
goto d
m:U= *_i32(a,uint32(w))
a4= *_i32(a,uint32(U)+208)
if a4<=g{goto I
}
am=2
V= *_i32(a,uint32(U+g<<(uint(am)%32)))
an= *_i32(a,uint32(V)+uint32(_consts[141]))
ao=an+212
ap=b+4
if ap!=0{*_i32(a,uint32(ao)+4)=am
*_i32(a,uint32(ao))=ap
L=an
O=g
P=V
Q=V+243788
s=1
T=0
f=L
N=O
x=P
y=Q
R=s
al=T
goto f
}
base.Wasm_trap_unreachable()
for{}
n:aq=0
*_i32(a,uint32(f)+208)=aq
a5= *_i32(a,uint32(f)+4)
if a5!=0{goto K
}
ar=aq
L: *_i32(a,uint32(l0))=ar
a6= *_i32(a,uint32(f))
A=a6
goto b
K:ar=f+8
goto L
J:base.Wasm_trap_unreachable()
for{}
r:aD=0
*_i32(a,uint32(h)+208)=aD
ba= *_i32(a,uint32(h)+4)
if ba!=0{goto M
}
aE=aD
N: *_i32(a,uint32(l0))=aE
bb= *_i32(a,uint32(h))
A=bb
goto b
M:aE=h+8
goto N
p:aF=int32(br)
m.G0=b
aG=4
aH= *_i32(a,uint32(aF+aG))
aa= *_i32(a,uint32(aF))
aI=b+aG
aJ= *_i32(a,uint32(aa)+4)
if aJ==0{goto g
}
if aI==0{goto g
}
bf= *_i32(a,uint32(aa))
if bf==aI{goto O
}
ab=0
P:if ab!=0{goto Q
}
Fn14365(m,aa,aH)
a=m.M
bp=m.ExcPending
if bp!=0{goto q
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
O:ab=aJ
goto P
Q:bg= *_i32(a,uint32(b)+44)
bh= *_i32(a,uint32(b)+40)
bi= *_i32(a,uint32(b)+36)
bj= *_i32(a,uint32(b)+32)
bk= *_i32(a,uint32(b)+28)
bl= *_i32(a,uint32(b)+24)
bm= *_i32(a,uint32(b)+20)
bn= *_i32(a,uint32(b)+16)
bo= *_i32(a,uint32(b)+12)
j=bm
k=bo
l=bl
n=bi
o=bj
p=bn
q=bk
ac=ab
B=Z
C=bh
D=aH
E=bg
goto h
}
func Fn29328(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32,l19 int32,l20 int32,l21 int32,l22 int32,l23 int32,l24 int32,l25 int32,l26 int32,l27 int32)int32{a:=m.M
var aW,d,U,c,u,V,W,X,Y,v,w,x,aX,Z,aY,aZ int32
var e,a0,b,y,f,aa,ab,ac,ad,g,ae,af,a1,a2,ag,a3 int32
var ah,ai,z,o,h,a4,a5,aj,ak,al,am,an,ao,ap,aq,p int32
var ar,i,as,j,q,at,r,a6,A,B,C,a7,au,av,aw,a8 int32
var D,ax,a9,ba,E,F,G,H,I,J,ay,bb,bc,bd,be,az int32
var aA,aB,bf,K,L,N,aC,aD,aE,O,aF,P,aG,k,aH,aI int32
var aJ,aK,l,aL,aM,bg,bh,aN,bi,aO,aP,Q,s,n,bj,bk int32
var aQ,aR,aS,aT,R,S,T,aU,bl,bm,bn,bo,aV int32
var bp,bq,t,br,bs int64
aW=m.G0
d=aW-32
m.G0=d
U=1
c=l8
u=l9
e:if 0<l10{goto f
}
V=base.B2i32(l9<c)
g:if V!=1{goto a
}
W=0
if W<c{goto h
}
X=W
i:Y=0
*_i32(a,uint32(d)+12)=Y
*_u8(a,uint32(d)+11)=uint8(Y)
v=X
w=d+16
x=l7-l6
j:if v!=0{goto k
}
e=0
a0=m.G0
b=a0-4208
m.G0=b
y=d+16
*_i32(a,uint32(b)+24)=y
*_i32(a,uint32(b)+28)=b+4128
*_i32(a,uint32(b)+16)=l25
*_i32(a,uint32(b)+20)=b+32
f=b+8
if f!=0{goto l
}
m:aa=0
if aa<l26{goto n
}
ab=aa
o:ac=1
if c<=ac{goto p
}
ad=c
q:g=e
r:if g!=ab{goto s
}
an=0
if an<c{goto t
}
ao=an
u:ap=0
if ap<l26{goto v
}
aq=ap
w:p=c<<1
ar=c<<2
i=e
as=l25
j=e
x:if j==50{goto y
}
q=i^1
at=q<<2
r= *_i32(a,uint32(at+(b+24)))
bq= *_i64(a,uint32(b)+8)
t=0
*_i64(a,uint32(b)+uint32(_consts[142]))=t
*_i64(a,uint32(b)+uint32(_consts[143]))=t
*_i64(a,uint32(b)+uint32(_consts[144]))=t
*_i64(a,uint32(b)+uint32(_consts[145]))=t
a6=int32(*_i16(a,uint32(l5)))
if ar!=0{goto z
}
A:A=aq
B=as
C=l5
B:if A!=0{goto C
}
E=ao
F=b+4176
G=r
H=b+4144
I=a6
D:if E!=0{goto E
}
bf= *_i32(a,uint32(b+24+i<<2))
K=0
if p==K{P=K
goto b
}
L=r
N=bf
aC=p
F:aD=int32(*_u8(a,uint32(L)))
aE=int32(*_u8(a,uint32(N)))
if aD==aE{goto G
}
P=aD-aE
b:if P==0{goto H
}
aG= *_i32(a,uint32(b+16+at))
k=b+8
if k!=0{goto I
}
J:aH=0
if aH<l26{goto K
}
aI=aH
L:aJ=1
if c<=aJ{goto M
}
aK=c
N:l=0
O:if l!=aI{goto P
}
bs= *_i64(a,uint32(b)+8)
if bs<=bq{goto Q
}
R=q
S=j
T=i
c:if S==50{goto R
}
aU=T
S:if aU==0{goto d
}
if p!=0{goto T
}
U:if l26==0{goto d
}
base.MemoryCopy(m,l25,b+32,l26)
d:m.G0=b+4208
Fn29329(m,l0,l1,l2,l3,l4,l5,d+16,c,l13,l14,l11,l15,l16,l17,l18,l19,l20,l21,l22,l23,l24,d+12,d+11,l27)
a=m.M
bl=m.ExcPending
if bl!=0{goto V
}
*_i32(a,uint32(l12))=c
bm=int32(*_u8(a,uint32(d)+11))
if bm==0{goto W
}
*_i32(a,uint32(l12))=l9
a:m.G0=d+32
return u
f:V=base.B2i32(c<l9)
goto g
h:X=c
goto i
k:aX=base.I32_div_s(x,c)
Z=2
aY=base.I32_div_s(aX,Z)
aZ=aY+l6
*_u16(a,uint32(w))=uint16(aZ)
v=v-1
w=w+Z
x=x+(l7<<(uint(U)%32)-l6<<(uint(U)%32))
goto j
l: *_i64(a,uint32(f))=0
goto m
n:ab=l26
goto o
p:ad=ac
goto q
s:ae=1
af=l5+g<<(uint(ae)%32)
a1=int32(*_i16(a,uint32(af)))
a2=int32(*_i16(a,uint32(y)))
ag=l25+g
a3=0
*_u8(a,uint32(ag))=uint8(a3)
ah=a1-a2
ai=ah>>31
z=d+18
o=ae
h=ah^ai-ai
X:if o==ad{goto Y
}
a4=int32(*_i16(a,uint32(af)))
a5=int32(*_i16(a,uint32(z)))
aj=a4-a5
ak=aj>>31
al=aj^ak-ak
if uint32(al)<uint32(h){goto Z
}
am=h
aa:z=z+2
o=o+1
h=am
goto X
Y:if f!=0{goto ab
}
ac:g=g+1
goto r
ab:bp= *_i64(a,uint32(f))
*_i64(a,uint32(f))=bp+base.I64_extend_i32_u(h*h)
goto ac
Z: *_u8(a,uint32(ag))=uint8(o)
am=al
goto aa
t:ao=c
goto u
v:aq=l26
goto w
y:R=i
S=50
T=e
goto c
z:base.MemoryFill(m,b+4144,int32(0),ar)
goto A
Q:i=q
as=aG
j=j+1
goto x
C:a7=int32(*_u8(a,uint32(B)))
au=2
av=a7<<(uint(au)%32)
aw=av+(b+4176)
a8= *_i32(a,uint32(aw))
D=1
*_i32(a,uint32(aw))=a8+D
ax=b+4144+av
a9= *_i32(a,uint32(ax))
ba=int32(*_i16(a,uint32(C)))
*_i32(a,uint32(ax))=a9+ba
A=A-D
B=B+D
C=C+au
goto B
E:J= *_i32(a,uint32(F))
if J==0{goto ad
}
bd= *_i32(a,uint32(H))
be=base.I32_div_s(bd+J>>1,J)
az=I
aA=be
ae: *_u16(a,uint32(G))=uint16(aA)
aB=4
E=E-1
F=F+aB
G=G+2
H=H+aB
I=az
goto D
ad:ay=I*1103515245+12345
bb=base.I32_rem_u_s(int32(uint32(ay)>>16)&32767,l26)
bc=int32(*_u16(a,uint32(l5+bb<<1)))
az=ay
aA=bc
goto ae
G:O=1
aF=aC-O
if aF!=0{L=L+O
N=N+O
aC=aF
goto F
}
P=K
goto b
H:R=q
S=j
T=e
goto c
I: *_i64(a,uint32(k))=0
goto J
K:aI=l26
goto L
M:aK=aJ
goto N
P:aL=1
aM=l5+l<<(uint(aL)%32)
bg=int32(*_i16(a,uint32(aM)))
bh=int32(*_i16(a,uint32(r)))
aN=aG+l
bi=0
*_u8(a,uint32(aN))=uint8(bi)
aO=bg-bh
aP=aO>>31
Q=r+2
s=aL
n=aO^aP-aP
af:if s==aK{goto ag
}
bj=int32(*_i16(a,uint32(aM)))
bk=int32(*_i16(a,uint32(Q)))
aQ=bj-bk
aR=aQ>>31
aS=aQ^aR-aR
if uint32(aS)<uint32(n){goto ah
}
aT=n
ai:Q=Q+2
s=s+1
n=aT
goto af
ag:if k!=0{goto aj
}
ak:l=l+1
goto O
aj:br= *_i64(a,uint32(k))
*_i64(a,uint32(k))=br+base.I64_extend_i32_u(n*n)
goto ak
ah: *_u8(a,uint32(aN))=uint8(s)
aT=aS
goto ai
R:aU=R
goto S
T:base.MemoryCopy(m,y,b+4128,p)
goto U
V:return 0
W:bn= *_i32(a,uint32(d)+12)
if bn==0{goto al
}
aV=c
am:c=c+l10
u=aV
goto e
al:bo= *_i32(a,uint32(l0)+uint32(_consts[146]))
if bo==2{goto a
}
aV=u
goto am
}
func Fn29461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bN,bO,aj,O,ak,al,P,am,bP,an,ao,bQ,e,ap,aq,Q int32
var ar,as,at,R,au,av,aw,S,ax,bR,ay,az,aA,aB,T,aC int32
var aD,aE,aF,aG,U,aH,aI,aJ,aK,aL,V,aM,aN,aO,aP,aQ int32
var aR,aS,W,aT,aU,aV,aW,aX,X,aY,aZ,a0,a1,a2,Y,a3 int32
var a4,a5,Z,aa,ab,f,a6,ac,ad,a7,a8,a9,ba,ae,bS,bb int32
var bc,bT,bd,be,bf,af,ag,ah,ai,bg,bU,bV,bW int32
var b float64
var c,d,g,h,i,bh,j,bi,bj,bk,k,l,n,bl,o,bm float32
var bn,bo,p,q,r,bp,s,bq,br,bs,t,u,v,bt,w,bu float32
var bv,bw,x,y,z,bx,A,by,bz,bA,B,C,D,bB,E,bC float32
var bD,bE,F,G,H,bF,I,bG,bH,bI,J,K,L,bJ,N,bK float32
var bL,bM float32
bN= *_i32(a,uint32(l0)+532)
bO= *_i32(a,uint32(l0)+uint32(_consts[125]))
aj= *_i32(a,uint32(bO)+72)
switch aj-8{case 0:O=25074960
goto a
default:an=65535
case 2:goto l
case 4:goto m
}
n:if l1!=0{goto o
}
ao=1
p: *_i32(a,uint32(l0)+uint32(_consts[147]))=ao
*_i32(a,uint32(l0)+uint32(_consts[148]))=base.B2i32(l1!=0)
bQ= *_i32(a,uint32(l0)+532)
*_i32(a,uint32(l0)+uint32(_consts[149]))=bQ>>6+3
e=base.I32_extend16_s(an)>>(uint(aj-8)%32)
if l2!=0{goto q
}
c=base.F32_convert_i32_s(e)
d=base.F32_convert_i32_u(e*e)
bR=int32(*_u8(a,uint32(l0)))
if bR&253!=0{goto r
}
x=base.F32_add(base.F32_add(base.F32_mul(d,float32(-1.30790995e-05)),base.F32_mul(c,float32(0.012892405))),float32(-0.00748388))
aP=base.I32_reinterpret_f32(x)
aQ=int32(uint32(aP)>>23)&255
if uint32(aQ)<=149{goto s
}
bz=x
t:bA=bz
u:aR=base.I32_trunc_sat_f32_s(bA)
aS=0
if aS<aR{goto v
}
W=aS
w:if 15<=W{goto x
}
aT=W
y:B=base.F32_add(base.F32_add(base.F32_mul(d,float32(2.9167343e-06)),base.F32_mul(c,float32(0.0027798624))),float32(0.0079405))
aU=base.I32_reinterpret_f32(B)
aV=int32(uint32(aU)>>23)&255
if uint32(aV)<=149{goto z
}
bD=B
A:bE=bD
B:aW=base.I32_trunc_sat_f32_s(bE)
aX=0
if aX<aW{goto C
}
X=aX
D:if 3<=X{goto E
}
aY=X
F:F=base.F32_add(base.F32_add(base.F32_mul(d,float32(3.3731974e-06)),base.F32_mul(c,float32(0.008070594))),float32(0.0187634))
aZ=base.I32_reinterpret_f32(F)
a0=int32(uint32(aZ)>>23)&255
if uint32(a0)<=149{goto G
}
bH=F
H:bI=bH
I:a1=base.I32_trunc_sat_f32_s(bI)
a2=0
if a2<a1{goto J
}
Y=a2
K:if 15<=Y{goto L
}
a3=Y
M:J=base.F32_add(base.F32_add(base.F32_mul(d,float32(3.2651783e-06)),base.F32_mul(c,float32(0.00035520183))),float32(0.00228092))
a4=base.I32_reinterpret_f32(J)
a5=int32(uint32(a4)>>23)&255
if uint32(a5)<=149{goto N
}
bL=J
O:bM=bL
P:Z=aT
aa=aY
ab=a3
f=base.I32_trunc_sat_f32_s(bM)
c:a6=2
*_i32(a,uint32(l0)+uint32(_consts[150]))=ab<<(uint(a6)%32)|aa
ac=0
if ac<f{goto Q
}
ad=ac
R:if 3<=ad{goto S
}
a7=ad
T:if l3!=0{goto U
}
a8=Z<<(uint(a6)%32)|a7
V: *_i32(a,uint32(l0)+uint32(_consts[151]))=a8
if l1!=0{goto W
}
ba= *_i32(a,uint32(l0)+504)
if ba==0{goto b
}
ae=0
bS= *_i32(a,uint32(l0)+480)
bb=base.I32_div_s(bS+15,int32(16))
if ae<bb{goto X
}
bc=ae
Y:bT= *_i32(a,uint32(l0)+484)
bd=base.I32_div_s(bT+15,int32(16))
be=0
if be<bd{goto Z
}
bf=be
aa:af=ae
ag=ba
ab:if af==bc{goto b
}
ah=bf
ai=ag
ac:if ah!=0{goto ad
}
bW= *_i32(a,uint32(l0)+512)
af=af+1
ag=ag+bW<<6
goto ab
a:ak=bN+0
al=0
if al<ak{goto ae
}
P=al
af:if 255<=P{goto ag
}
am=P
ah:bP=int32(*_u16(a,uint32(O+am<<1)))
an=bP
goto n
m:O=25075984
goto a
l:O=25075472
goto a
ae:P=ak
goto af
ag:am=255
goto ah
o:ao=2
goto p
q:b=base.F64_convert_i32_s(e)
ap=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(base.F64_mul(b,float64(-6.79500136e-06)),b),base.F64_mul(b,float64(0.0102695586))),float64(0.136126802)))
aq=0
if aq<ap{goto ai
}
Q=aq
aj:if 15<=Q{goto ak
}
ar=Q
al:as=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(base.F64_mul(b,float64(-7.79934857e-06)),b),base.F64_mul(b,float64(0.0065895783))),float64(0.881045025)))
at=0
if at<as{goto am
}
R=at
an:if 3<=R{goto ao
}
au=R
ap:av=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(base.F64_mul(b,float64(5.88217781e-06)),b),base.F64_mul(b,float64(0.00610391455))),float64(0.0995043102)))
aw=0
if aw<av{goto aq
}
S=aw
ar:if 15<=S{goto as
}
ax=S
at:Z=ar
aa=au
ab=ax
f=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(base.F64_mul(b,float64(-9.99613695e-08)),b),base.F64_mul(b,float64(-1.79361339e-05))),float64(1.17022324)))
goto c
ai:Q=ap
goto aj
ak:ar=15
goto al
am:R=as
goto an
ao:au=3
goto ap
aq:S=av
goto ar
as:ax=15
goto at
r:g=base.F32_add(base.F32_add(base.F32_mul(d,float32(-7.095069e-07)),base.F32_mul(c,float32(0.0034628846))),float32(0.00887099))
ay=base.I32_reinterpret_f32(g)
az=int32(uint32(ay)>>23)&255
if uint32(az)<=149{goto au
}
bj=g
av:bk=bj
aw:aA=base.I32_trunc_sat_f32_s(bk)
aB=0
if aB<aA{goto ax
}
T=aB
ay:if 15<=T{goto az
}
aC=T
aA:k=base.F32_add(base.F32_add(base.F32_mul(d,float32(-5.7629734e-07)),base.F32_mul(c,float32(0.0013993345))),float32(0.03831067))
aD=base.I32_reinterpret_f32(k)
aE=int32(uint32(aD)>>23)&255
if uint32(aE)<=149{goto aB
}
bn=k
aC:bo=bn
aD:aF=base.I32_trunc_sat_f32_s(bo)
aG=0
if aG<aF{goto aE
}
U=aG
aF:if 3<=U{goto aG
}
aH=U
aH:p=base.F32_add(base.F32_add(base.F32_mul(d,float32(-2.3593946e-06)),base.F32_mul(c,float32(0.0068615186))),float32(0.02709886))
aI=base.I32_reinterpret_f32(p)
aJ=int32(uint32(aI)>>23)&255
if uint32(aJ)<=149{goto aI
}
br=p
aJ:bs=br
aK:aK=base.I32_trunc_sat_f32_s(bs)
aL=0
if aL<aK{goto aL
}
V=aL
aM:if 15<=V{goto aN
}
aM=V
aO:t=base.F32_add(base.F32_add(base.F32_mul(d,float32(2.3874085e-07)),base.F32_mul(c,float32(0.00028223585))),float32(0.05576307))
aN=base.I32_reinterpret_f32(t)
aO=int32(uint32(aN)>>23)&255
if uint32(aO)<=149{goto aP
}
bv=t
aQ:bw=bv
aR:Z=aC
aa=aH
ab=aM
f=base.I32_trunc_sat_f32_s(bw)
goto c
au:if uint32(az)<=125{goto aS
}
h=base.F32_abs(g)
i=base.F32_sub(base.F32_add(base.F32_add(h,float32(8.388608e+06)),float32(-8.388608e+06)),h)
if base.F32_gt(i,float32(0.5))!=0{goto aT
}
bh=base.F32_add(h,i)
if base.F32_le(i,float32(-0.5))==0{j=bh
goto d
}
j=base.F32_add(bh,float32(1))
d:if ay<0{goto aU
}
bi=j
aV:bj=bi
goto av
aS:bk=base.F32_mul(g,float32(0))
goto aw
aT:j=base.F32_add(base.F32_add(h,i),float32(-1))
goto d
aU:bi=base.F32_neg(j)
goto aV
ax:T=aA
goto ay
az:aC=15
goto aA
aB:if uint32(aE)<=125{goto aW
}
l=base.F32_abs(k)
n=base.F32_sub(base.F32_add(base.F32_add(l,float32(8.388608e+06)),float32(-8.388608e+06)),l)
if base.F32_gt(n,float32(0.5))!=0{goto aX
}
bl=base.F32_add(l,n)
if base.F32_le(n,float32(-0.5))==0{o=bl
goto e
}
o=base.F32_add(bl,float32(1))
e:if aD<0{goto aY
}
bm=o
aZ:bn=bm
goto aC
aW:bo=base.F32_mul(k,float32(0))
goto aD
aX:o=base.F32_add(base.F32_add(l,n),float32(-1))
goto e
aY:bm=base.F32_neg(o)
goto aZ
aE:U=aF
goto aF
aG:aH=3
goto aH
aI:if uint32(aJ)<=125{goto a0
}
q=base.F32_abs(p)
r=base.F32_sub(base.F32_add(base.F32_add(q,float32(8.388608e+06)),float32(-8.388608e+06)),q)
if base.F32_gt(r,float32(0.5))!=0{goto a1
}
bp=base.F32_add(q,r)
if base.F32_le(r,float32(-0.5))==0{s=bp
goto f
}
s=base.F32_add(bp,float32(1))
f:if aI<0{goto a2
}
bq=s
a3:br=bq
goto aJ
a0:bs=base.F32_mul(p,float32(0))
goto aK
a1:s=base.F32_add(base.F32_add(q,r),float32(-1))
goto f
a2:bq=base.F32_neg(s)
goto a3
aL:V=aK
goto aM
aN:aM=15
goto aO
aP:if uint32(aO)<=125{goto a4
}
u=base.F32_abs(t)
v=base.F32_sub(base.F32_add(base.F32_add(u,float32(8.388608e+06)),float32(-8.388608e+06)),u)
if base.F32_gt(v,float32(0.5))!=0{goto a5
}
bt=base.F32_add(u,v)
if base.F32_le(v,float32(-0.5))==0{w=bt
goto g
}
w=base.F32_add(bt,float32(1))
g:if aN<0{goto a6
}
bu=w
a7:bv=bu
goto aQ
a4:bw=base.F32_mul(t,float32(0))
goto aR
a5:w=base.F32_add(base.F32_add(u,v),float32(-1))
goto g
a6:bu=base.F32_neg(w)
goto a7
s:if uint32(aQ)<=125{goto a8
}
y=base.F32_abs(x)
z=base.F32_sub(base.F32_add(base.F32_add(y,float32(8.388608e+06)),float32(-8.388608e+06)),y)
if base.F32_gt(z,float32(0.5))!=0{goto a9
}
bx=base.F32_add(y,z)
if base.F32_le(z,float32(-0.5))==0{A=bx
goto h
}
A=base.F32_add(bx,float32(1))
h:if aP<0{goto ba
}
by=A
bb:bz=by
goto t
a8:bA=base.F32_mul(x,float32(0))
goto u
a9:A=base.F32_add(base.F32_add(y,z),float32(-1))
goto h
ba:by=base.F32_neg(A)
goto bb
v:W=aR
goto w
x:aT=15
goto y
z:if uint32(aV)<=125{goto bc
}
C=base.F32_abs(B)
D=base.F32_sub(base.F32_add(base.F32_add(C,float32(8.388608e+06)),float32(-8.388608e+06)),C)
if base.F32_gt(D,float32(0.5))!=0{goto bd
}
bB=base.F32_add(C,D)
if base.F32_le(D,float32(-0.5))==0{E=bB
goto i
}
E=base.F32_add(bB,float32(1))
i:if aU<0{goto be
}
bC=E
bf:bD=bC
goto A
bc:bE=base.F32_mul(B,float32(0))
goto B
bd:E=base.F32_add(base.F32_add(C,D),float32(-1))
goto i
be:bC=base.F32_neg(E)
goto bf
C:X=aW
goto D
E:aY=3
goto F
G:if uint32(a0)<=125{goto bg
}
G=base.F32_abs(F)
H=base.F32_sub(base.F32_add(base.F32_add(G,float32(8.388608e+06)),float32(-8.388608e+06)),G)
if base.F32_gt(H,float32(0.5))!=0{goto bh
}
bF=base.F32_add(G,H)
if base.F32_le(H,float32(-0.5))==0{I=bF
goto j
}
I=base.F32_add(bF,float32(1))
j:if aZ<0{goto bi
}
bG=I
bj:bH=bG
goto H
bg:bI=base.F32_mul(F,float32(0))
goto I
bh:I=base.F32_add(base.F32_add(G,H),float32(-1))
goto j
bi:bG=base.F32_neg(I)
goto bj
J:Y=a1
goto K
L:a3=15
goto M
N:if uint32(a5)<=125{goto bk
}
K=base.F32_abs(J)
L=base.F32_sub(base.F32_add(base.F32_add(K,float32(8.388608e+06)),float32(-8.388608e+06)),K)
if base.F32_gt(L,float32(0.5))!=0{goto bl
}
bJ=base.F32_add(K,L)
if base.F32_le(L,float32(-0.5))==0{N=bJ
goto k
}
N=base.F32_add(bJ,float32(1))
k:if a4<0{goto bm
}
bK=N
bn:bL=bK
goto O
bk:bM=base.F32_mul(J,float32(0))
goto P
bl:N=base.F32_add(base.F32_add(K,L),float32(-1))
goto k
bm:bK=base.F32_neg(N)
goto bn
Q:ad=f
goto R
S:a7=3
goto T
U:a8=ac
goto V
b:return
W:a9=0
*_i32(a,uint32(l0)+uint32(_consts[152]))=a9
*_i32(a,uint32(l0)+uint32(_consts[153]))=a9
goto b
X:bc=bb
goto Y
Z:bf=bd
goto aa
ad:bg= *_i32(a,uint32(ai))
bU=int32(*_u16(a,uint32(bg)+155))
bV=bU&34815
*_u16(a,uint32(bg)+155)=uint16(bV)
ah=ah-1
ai=ai- -64
goto ac
}
func Fn30019(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aB,aC,v,aD,aE,w,x,aF,aG,y,aH,aI,z,A,c,n int32
var aJ,aK,B,aL,aM,C,D,aN,aO,E,aP,aQ,F,G,o,H int32
var aR,aS,I,aT,aU,J,K,aV,aW,L,aX,aY,N,O,P,aZ int32
var a0,Q,a1,a2,R,S,a3,a4,T,a5,a6,U,V,W,X,d int32
var a7,a8,p,q,Y,Z,aa,ab,a9,ba,ac,b,ad,e,i,f int32
var bb,ae,af,bc,g,j,bd,ag,ah,k,h,r,ai,aj,s,ak int32
var al,am,an,ao,ap,aq,ar,as,be,bf,bg,l,t,u,at,au int32
var av,aw,bh,bi,ax,ay,bj,az,aA,bk,bl,bm int32
aB=int32(*_u8(a,uint32(l0)+99))
aC=int32(*_u8(a,uint32(l1)+99))
v=aB-aC
aD=int32(*_u8(a,uint32(l0)+96))
aE=int32(*_u8(a,uint32(l1)+96))
w=aD-aE
x=v+w
aF=int32(*_u8(a,uint32(l0)+98))
aG=int32(*_u8(a,uint32(l1)+98))
y=aF-aG
aH=int32(*_u8(a,uint32(l0)+97))
aI=int32(*_u8(a,uint32(l1)+97))
z=aH-aI
A=y+z
c=3
n=(x+A)<<(uint(c)%32)
aJ=int32(*_u8(a,uint32(l0)+3))
aK=int32(*_u8(a,uint32(l1)+3))
B=aJ-aK
aL=int32(*_u8(a,uint32(l0)))
aM=int32(*_u8(a,uint32(l1)))
C=aL-aM
D=B+C
aN=int32(*_u8(a,uint32(l0)+2))
aO=int32(*_u8(a,uint32(l1)+2))
E=aN-aO
aP=int32(*_u8(a,uint32(l0)+1))
aQ=int32(*_u8(a,uint32(l1)+1))
F=aP-aQ
G=E+F
o=(D+G)<<(uint(c)%32)
H=n+o
aR=int32(*_u8(a,uint32(l0)+67))
aS=int32(*_u8(a,uint32(l1)+67))
I=aR-aS
aT=int32(*_u8(a,uint32(l0)+64))
aU=int32(*_u8(a,uint32(l1)+64))
J=aT-aU
K=I+J
aV=int32(*_u8(a,uint32(l0)+66))
aW=int32(*_u8(a,uint32(l1)+66))
L=aV-aW
aX=int32(*_u8(a,uint32(l0)+65))
aY=int32(*_u8(a,uint32(l1)+65))
N=aX-aY
O=L+N
P=(K+O)<<(uint(c)%32)
aZ=int32(*_u8(a,uint32(l0)+35))
a0=int32(*_u8(a,uint32(l1)+35))
Q=aZ-a0
a1=int32(*_u8(a,uint32(l0)+32))
a2=int32(*_u8(a,uint32(l1)+32))
R=a1-a2
S=Q+R
a3=int32(*_u8(a,uint32(l0)+34))
a4=int32(*_u8(a,uint32(l1)+34))
T=a3-a4
a5=int32(*_u8(a,uint32(l0)+33))
a6=int32(*_u8(a,uint32(l1)+33))
U=a5-a6
V=T+U
W=(S+V)<<(uint(c)%32)
X=P+W
d=4
a7=int32(uint32(H-X)>>(uint(d)%32))
*_u16(a,uint32(l2)+16)=uint16(a7)
a8=int32(uint32(X+H)>>(uint(d)%32))
*_u16(a,uint32(l2))=uint16(a8)
p=(x-A)<<(uint(c)%32)
q=(D-G)<<(uint(c)%32)
Y=p+q
Z=(K-O)<<(uint(c)%32)
aa=(S-V)<<(uint(c)%32)
ab=Z+aa
a9=int32(uint32(Y-ab)>>(uint(d)%32))
*_u16(a,uint32(l2)+20)=uint16(a9)
ba=int32(uint32(Y+ab)>>(uint(d)%32))
*_u16(a,uint32(l2)+4)=uint16(ba)
ac=o-n
b=2217
ad=W-P
e= -5352
i=51000
f=16
bb=int32(uint32(ac*b+ad*e+i)>>(uint(f)%32))
*_u16(a,uint32(l2)+24)=uint16(bb)
ae=q-p
af=aa-Z
bc=int32(uint32(ae*b+af*e+i)>>(uint(f)%32))
*_u16(a,uint32(l2)+28)=uint16(bc)
g=5352
j=12000
bd=int32(uint32(ac*g+ad*b+j)>>(uint(f)%32))+base.B2i32(n!=o)
*_u16(a,uint32(l2)+8)=uint16(bd)
ag=z-y
ah=w-v
k=1812
h=9
r=(ag*b+ah*g+k)>>(uint(h)%32)
ai=F-E
aj=C-B
s=(ai*b+aj*g+k)>>(uint(h)%32)
ak=7
al=r+s+ak
am=N-L
an=J-I
ao=(am*b+an*g+k)>>(uint(h)%32)
ap=U-T
aq=R-Q
ar=(ap*b+aq*g+k)>>(uint(h)%32)
as=ao+ar
be=int32(uint32(al-as)>>(uint(d)%32))
*_u16(a,uint32(l2)+18)=uint16(be)
bf=int32(uint32(al+as)>>(uint(d)%32))
*_u16(a,uint32(l2)+2)=uint16(bf)
bg=int32(uint32(ae*g+af*b+j)>>(uint(f)%32))+base.B2i32(q!=p)
*_u16(a,uint32(l2)+12)=uint16(bg)
l=937
t=(ag*e+ah*b+l)>>(uint(h)%32)
u=(ai*e+aj*b+l)>>(uint(h)%32)
at=t+u+ak
au=(am*e+an*b+l)>>(uint(h)%32)
av=(ap*e+aq*b+l)>>(uint(h)%32)
aw=au+av
bh=int32(uint32(at-aw)>>(uint(d)%32))
*_u16(a,uint32(l2)+22)=uint16(bh)
bi=int32(uint32(at+aw)>>(uint(d)%32))
*_u16(a,uint32(l2)+6)=uint16(bi)
ax=s-r
ay=ar-ao
bj=int32(uint32(ax*b+ay*e+i)>>(uint(f)%32))
*_u16(a,uint32(l2)+26)=uint16(bj)
az=u-t
aA=av-au
bk=int32(uint32(az*b+aA*e+i)>>(uint(f)%32))
*_u16(a,uint32(l2)+30)=uint16(bk)
bl=int32(uint32(ax*g+ay*b+j)>>(uint(f)%32))+base.B2i32(r!=s)
*_u16(a,uint32(l2)+10)=uint16(bl)
bm=int32(uint32(az*g+aA*b+j)>>(uint(f)%32))+base.B2i32(u!=t)
*_u16(a,uint32(l2)+14)=uint16(bm)
return
}
func Fn30345(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,o,b,p,W,X,Y,Z,c,q,r,aa,ab,s,ac,ad int32
var ae,t,af,ag,d,u,v,ah,ai,w,aj,ak,al,x,am,an int32
var ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD int32
var e,y,z,k,A,aE,aF,B,aG,aH,aI,C,aJ,aK,f,D int32
var E,aL,F,aM,aN,aO,G,aP,aQ,g,H,I,aR,J,aS,aT int32
var aU,K,aV,aW,l,aX,h,L,N,aY,O,aZ,a0,a1,P,a2 int32
var a3,Q,n,a4,i,R,S,a5,T,a6,a7,a8,U,a9,ba,V int32
if l2!=0{goto j
}
j=l1
k:if l2!=0{goto l
}
o=88
m:b= *_i32(a,uint32(l0+o+l1<<2))
if b==0{goto n
}
o:Z= *_i32(a,uint32(b)+276)
if Z==0{goto p
}
q:return
j:j=l1+16
goto k
l:o=104
goto m
n:p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+24)=j
*_i32(a,uint32(p)+20)=50
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W))
m.T0[X].(func(*base.Module,int32))(m,l0)
a=m.M
Y=m.ExcPending
if Y==0{goto o
}
a:return
p:c= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(c))
r=1
*_i32(a,uint32(c))=q+r
aa=255
*_u8(a,uint32(q))=uint8(aa)
ab= *_i32(a,uint32(c)+4)
s=ab-r
*_i32(a,uint32(c)+4)=s
if s!=0{goto b
}
ac= *_i32(a,uint32(c)+12)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto b
}
t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+20)=24
af= *_i32(a,uint32(t))
m.T0[af].(func(*base.Module,int32))(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:d= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(d))
v=1
*_i32(a,uint32(d))=u+v
ah=196
*_u8(a,uint32(u))=uint8(ah)
ai= *_i32(a,uint32(d)+4)
w=ai-v
*_i32(a,uint32(d)+4)=w
if w!=0{goto c
}
aj= *_i32(a,uint32(d)+12)
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto c
}
x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+20)=24
am= *_i32(a,uint32(x))
m.T0[am].(func(*base.Module,int32))(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c:ao=int32(*_u8(a,uint32(b)+16))
ap=int32(*_u8(a,uint32(b)+15))
aq=int32(*_u8(a,uint32(b)+14))
ar=int32(*_u8(a,uint32(b)+13))
as=int32(*_u8(a,uint32(b)+12))
at=int32(*_u8(a,uint32(b)+11))
au=int32(*_u8(a,uint32(b)+10))
av=int32(*_u8(a,uint32(b)+9))
aw=int32(*_u8(a,uint32(b)+8))
ax=int32(*_u8(a,uint32(b)+7))
ay=int32(*_u8(a,uint32(b)+6))
az=int32(*_u8(a,uint32(b)+5))
aA=int32(*_u8(a,uint32(b)+4))
aB=int32(*_u8(a,uint32(b)+3))
aC=int32(*_u8(a,uint32(b)+2))
aD=int32(*_u8(a,uint32(b)+1))
e= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(e))
z=1
*_i32(a,uint32(e))=y+z
k=ao+(ap+(aq+(ar+(as+(at+(au+(av+(aw+(ax+(ay+(az+(aA+(aB+(aC+aD))))))))))))))
A=k+19
aE=int32(uint32(A)>>8)
*_u8(a,uint32(y))=uint8(aE)
aF= *_i32(a,uint32(e)+4)
B=aF-z
*_i32(a,uint32(e)+4)=B
if B!=0{goto d
}
aG= *_i32(a,uint32(e)+12)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto d
}
C= *_i32(a,uint32(l0))
*_i32(a,uint32(C)+20)=24
aJ= *_i32(a,uint32(C))
m.T0[aJ].(func(*base.Module,int32))(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
d:f= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(f))
E=1
*_i32(a,uint32(f))=D+E
*_u8(a,uint32(D))=uint8(A)
aL= *_i32(a,uint32(f)+4)
F=aL-E
*_i32(a,uint32(f)+4)=F
if F!=0{goto e
}
aM= *_i32(a,uint32(f)+12)
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto e
}
G= *_i32(a,uint32(l0))
*_i32(a,uint32(G)+20)=24
aP= *_i32(a,uint32(G))
m.T0[aP].(func(*base.Module,int32))(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
e:g= *_i32(a,uint32(l0)+24)
H= *_i32(a,uint32(g))
I=1
*_i32(a,uint32(g))=H+I
*_u8(a,uint32(H))=uint8(j)
aR= *_i32(a,uint32(g)+4)
J=aR-I
*_i32(a,uint32(g)+4)=J
if J!=0{goto f
}
aS= *_i32(a,uint32(g)+12)
aT=m.T0[aS].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto f
}
K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+20)=24
aV= *_i32(a,uint32(K))
m.T0[aV].(func(*base.Module,int32))(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f:l=0
r:aX=int32(*_u8(a,uint32(l+(b+1))))
h= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(h))
N=1
*_i32(a,uint32(h))=L+N
*_u8(a,uint32(L))=uint8(aX)
aY= *_i32(a,uint32(h)+4)
O=aY-N
*_i32(a,uint32(h)+4)=O
if O!=0{goto g
}
aZ= *_i32(a,uint32(h)+12)
a0=m.T0[aZ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{goto g
}
P= *_i32(a,uint32(l0))
*_i32(a,uint32(P)+20)=24
a2= *_i32(a,uint32(P))
m.T0[a2].(func(*base.Module,int32))(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
g:Q=l+1
if Q!=16{l=Q
goto r
}
if k!=0{goto s
}
h: *_i32(a,uint32(b)+276)=1
goto q
s:n=0
t:a4=int32(*_u8(a,uint32(n+(b+17))))
i= *_i32(a,uint32(l0)+24)
R= *_i32(a,uint32(i))
S=1
*_i32(a,uint32(i))=R+S
*_u8(a,uint32(R))=uint8(a4)
a5= *_i32(a,uint32(i)+4)
T=a5-S
*_i32(a,uint32(i)+4)=T
if T!=0{goto i
}
a6= *_i32(a,uint32(i)+12)
a7=m.T0[a6].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{goto i
}
U= *_i32(a,uint32(l0))
*_i32(a,uint32(U)+20)=24
a9= *_i32(a,uint32(U))
m.T0[a9].(func(*base.Module,int32))(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
i:V=n+1
if uint32(V)<uint32(k){n=V
goto t
}
goto h
goto h
}
func Fn30514(m*base.Module,l0 int32){a:=m.M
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
if o!=0{aa=19457
goto B
}
a:aa=19453
B: *_i32(a,uint32(j)+16)=aa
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
func Fn30560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,K,aQ,L,aR,N,aS,z,O,P,Q,R,S,T,U,V int32
var W,h,k,X,Y,Z,aa,ab,ac,i,j,l,n,o,p,A int32
var B,ad,ae,q,af,aT,c,ag,aU,b,r,aV,C,aW,aX,ah int32
var aY,aZ,f,s,d,t,a0,a1,u,a2,a3,D,a4,e,v,ai int32
var a5,w,a6,aj,a7,a8,ak,a9,E,ba,bb,bc,bd,F,be,al int32
var bf,bg,am,bh,bi,an,ao,ap,aq,ar,as,at,au,av,aw,G int32
var H,ax,ay,az,aA,aB,aC,bj,aD,aE,bk,bl,aF,bm,g,aG int32
var bn,I,aH,bo,x,aI,aJ,aK,bp,aL,bq,aM,aN,br,aO,bs int32
var bt,bu,J,bv,aP,bw,bx,by int32
y=2
K=l2<<(uint(y)%32)
aQ= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(K+aQ))
aR= *_i32(a,uint32(l1)+4)
N= *_i32(a,uint32(aR+K))
aS= *_i32(a,uint32(l1))
z=3
O=aS+l2<<(uint(z)%32)
P= *_i32(a,uint32(O)+4)
Q= *_i32(a,uint32(O))
R= *_i32(a,uint32(l0)+140)
S= *_i32(a,uint32(R&z<<(uint(y)%32))+uint32(_consts[154]))
T=1
U= *_i32(a,uint32((R+T)&z<<(uint(y)%32))+uint32(_consts[154]))
V= *_i32(a,uint32(l3)+4)
W= *_i32(a,uint32(l3))
h= *_i32(a,uint32(l0)+324)
k= *_i32(a,uint32(l0)+452)
X= *_i32(a,uint32(k)+52)
Y= *_i32(a,uint32(k)+48)
Z= *_i32(a,uint32(k)+44)
aa= *_i32(a,uint32(k)+40)
ab= *_i32(a,uint32(l0)+112)
ac=int32(uint32(ab)>>(uint(T)%32))
if ac!=0{i=S
j=U
l=W
n=Q
o=P
p=V
A=L
B=N
ad=ac
for{ae=7
q=510
af=int32(uint32(i)>>(uint(ae)%32))&q
aT=int32(*_i16(a,uint32(B)))
c=2
ag=aT<<(uint(c)%32)
aU= *_i32(a,uint32(Z+ag))
b=1
r=h+aU<<(uint(b)%32)
aV=int32(*_i16(a,uint32(n+c)))
C=aV<<(uint(b)%32)
aW=int32(*_i16(a,uint32(af+(r+C))))
aX=int32(*_i16(a,uint32(A)))
ah=aX<<(uint(c)%32)
aY= *_i32(a,uint32(Y+ah))
aZ= *_i32(a,uint32(ag+X))
f=16
s=h+(aY+aZ)>>(uint(f)%32)<<(uint(b)%32)
d=8
t=254
a0=int32(*_u16(a,uint32(s+C+int32(uint32(i)>>(uint(d)%32))&t)))
a1= *_i32(a,uint32(ah+aa))
u=h+a1<<(uint(b)%32)
a2=int32(*_u16(a,uint32(u+C+af)))
a3=int32(*_i16(a,uint32(n)))
D=a3<<(uint(b)%32)
a4=int32(*_u16(a,uint32(s+D+i&t)))
e=3
v=2016
ai=i<<(uint(b)%32)&q
a5=int32(*_u16(a,uint32(ai+(D+u))))
w=63488
a6=int32(*_i16(a,uint32(r+D+ai)))
aj=int32(uint32(a6)>>(uint(e)%32))
a7=a4<<(uint(e)%32)&v|a5<<(uint(d)%32)&w|aj
*_u16(a,uint32(l))=uint16(a7)
a8=int32(uint32((a0<<(uint(e)%32)&v|a2<<(uint(d)%32)&w|int32(uint32(aW)>>(uint(e)%32)))<<(uint(f)%32)|aj)>>(uint(f)%32))
*_u16(a,uint32(l+c))=uint16(a8)
ak=int32(uint32(j)>>(uint(ae)%32))&q
a9=int32(*_i16(a,uint32(o+c)))
E=a9<<(uint(b)%32)
ba=int32(*_i16(a,uint32(ak+(r+E))))
bb=int32(*_u16(a,uint32(s+E+int32(uint32(j)>>(uint(d)%32))&t)))
bc=int32(*_u16(a,uint32(E+u+ak)))
bd=int32(*_i16(a,uint32(o)))
F=bd<<(uint(b)%32)
be=int32(*_u16(a,uint32(s+F+j&t)))
al=j<<(uint(b)%32)&q
bf=int32(*_u16(a,uint32(al+(F+u))))
bg=int32(*_i16(a,uint32(r+F+al)))
am=int32(uint32(bg)>>(uint(e)%32))
bh=be<<(uint(e)%32)&v|bf<<(uint(d)%32)&w|am
*_u16(a,uint32(p))=uint16(bh)
bi=int32(uint32((bb<<(uint(e)%32)&v|bc<<(uint(d)%32)&w|int32(uint32(ba)>>(uint(e)%32)))<<(uint(f)%32)|am)>>(uint(f)%32))
*_u16(a,uint32(p+c))=uint16(bi)
an=4
ao=o+an
ap=l+d
aq=n+an
ar=p+d
as=base.I32_rotl(j,f)
at=base.I32_rotl(i,f)
au=A+c
av=B+c
aw=ad-b
if aw!=0{i=at
j=as
l=ap
n=aq
o=ao
p=ar
A=au
B=av
ad=aw
continue
}
break
break
}
G=at
H=as
ax=ap
ay=aq
az=ao
aA=ar
aB=au
aC=av
}else{G=S
H=U
ax=W
ay=Q
az=P
aA=V
aB=L
aC=N
}
if ab&1!=0{bj=int32(*_i16(a,uint32(aB)))
aD=2
aE=bj<<(uint(aD)%32)
bk= *_i32(a,uint32(Y+aE))
bl=int32(*_i16(a,uint32(aC)))
aF=bl<<(uint(aD)%32)
bm= *_i32(a,uint32(X+aF))
g=1
aG=h+(bk+bm)>>16<<(uint(g)%32)
bn=int32(*_i16(a,uint32(ay)))
I=bn<<(uint(g)%32)
aH=254
bo=int32(*_u16(a,uint32(aG+I+G&aH)))
x=3
aI=2016
aJ=510
aK=G<<(uint(g)%32)&aJ
bp= *_i32(a,uint32(aE+aa))
aL=h+bp<<(uint(g)%32)
bq=int32(*_u16(a,uint32(aK+(aL+I))))
aM=8
aN=63488
br= *_i32(a,uint32(aF+Z))
aO=h+br<<(uint(g)%32)
bs=int32(*_i16(a,uint32(aO+I+aK)))
bt=bo<<(uint(x)%32)&aI|bq<<(uint(aM)%32)&aN|int32(uint32(bs)>>(uint(x)%32))
*_u16(a,uint32(ax))=uint16(bt)
bu=int32(*_i16(a,uint32(az)))
J=bu<<(uint(g)%32)
bv=int32(*_u16(a,uint32(aG+J+H&aH)))
aP=H<<(uint(g)%32)&aJ
bw=int32(*_u16(a,uint32(aP+(aL+J))))
bx=int32(*_i16(a,uint32(J+aO+aP)))
by=bv<<(uint(x)%32)&aI|bw<<(uint(aM)%32)&aN|int32(uint32(bx)>>(uint(x)%32))
*_u16(a,uint32(aA))=uint16(by)
}else{}
return
}
func Fn30846(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,ae,af,b,ag,e,v,ah,ai,aj,w,x,f,k,l,n int32
var y,ak,z,al,am,i,o,A,B,an,ao,ap,p,C,D,E int32
var g,q,F,aq,ar,as,G,H,I,J,K,L,N,at,d,O int32
var au,av,aw,P,j,Q,r,h,R,ax,S,ay,az,aA,T,U int32
var V,s,W,X,Y,aB,aC,aD,t,Z,aa,aE,aF,u,aG,ab int32
var ac,c int32
_=aB
ad=m.G0
ae=m.G4
if ad-ae<65536{goto n
}
af=m.G0
b=af-16
m.G0=b
ag= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+8)
if uint32(ag)<=uint32(e+3){goto d
}
v= *_i32(a,uint32(l0)+20)
if v!=0{goto o
}
w= *_i32(a,uint32(l0))
if w!=0{goto p
}
*_i32(a,uint32(l0)+8)=e+4
c=2
a:m.G0=b+16
return c
n:base.Wasm_trap_unreachable()
for{}
e:k= *_i32(a,uint32(x))
l=f+4
*_i32(a,uint32(l0)+8)=l
n=2
y=8
if int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(y)%32))^base.I32_rotr(k,y)!=l1{c=n
goto a
}
ak= *_i32(a,uint32(l0)+4)
if uint32(f+7)<uint32(ak){goto q
}
r:c=85
goto a
d:c=85
goto a
o:ah=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,b+12,4)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=4{goto d
}
aj= *_i32(a,uint32(l0)+8)
x=b+12
f=aj
goto e
b:return 0
p:x=w+e
f=e
goto e
f: *_i32(a,uint32(l0)+8)=g
*_i32(a,uint32(b)+8)=0
if uint32(E)<=uint32(q+21){goto g
}
F= *_i32(a,uint32(l0)+20)
if F!=0{goto s
}
G= *_i32(a,uint32(l0))
if G!=0{goto t
}
*_i32(a,uint32(l0)+8)=q+22
c=n
goto a
h:D= *_i32(a,uint32(l0)+4)
if uint32(p)<=uint32(D){E=D
g=p
q=C
goto f
}
c=85
goto a
u:i= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=i+4
o=i+20
A= *_i32(a,uint32(l0)+20)
if A==0{p=o
C=i
goto h
}
B=0
an=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,o,B,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an!=0{goto v
}
ap= *_i32(a,uint32(l0)+4)
E=ap
g=o
q=i
goto f
q:z= *_i32(a,uint32(l0)+20)
if z==0{goto w
}
al=m.T0[z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l,b+12,4)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al==4{goto u
}
goto r
w: *_i32(a,uint32(l0)+8)=f+8
p=f+24
C=l
goto h
v:c=85
goto a
i:J=int32(*_u16(a,uint32(H)))
*_i32(a,uint32(l0)+8)=I+2
K=8
L=(J<<(uint(K)%32)|int32(uint32(J)>>(uint(K)%32)))&65535
if L==0{c=n
goto a
}
N=0
x:at= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+8)
if uint32(at)<=uint32(d+3){goto j
}
O= *_i32(a,uint32(l0)+20)
if O!=0{goto y
}
P= *_i32(a,uint32(l0))
if P==0{goto z
}
j=d
Q=d+P
A:r= *_i32(a,uint32(Q))
h=j+4
*_i32(a,uint32(l0)+8)=h
R=8
if int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(R)%32))^base.I32_rotr(r,R)==2{goto B
}
t=j+12
Z= *_i32(a,uint32(l0)+20)
if Z==0{u=t
goto k
}
aa=0
aE=m.T0[Z].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,t,aa,aa)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE==0{ab=t
goto l
}
c=85
goto a
g:c=85
goto a
s:aq=m.T0[F].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,b+12,2)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq!=2{goto g
}
as= *_i32(a,uint32(l0)+8)
H=b+12
I=as
goto i
t:H=G+g
I=g
goto i
C:c=85
goto a
j:goto C
c:ac=N+1
if uint32(ac)<uint32(L){N=ac
goto x
}
c=2
goto a
l: *_i32(a,uint32(l0)+8)=ab
*_i32(a,uint32(b)+8)=0
goto c
k:aG= *_i32(a,uint32(l0)+4)
if uint32(u)<=uint32(aG){ab=u
goto l
}
c=85
goto a
z: *_i32(a,uint32(l0)+8)=d+4
u=d+12
goto k
y:au=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,d,b+12,4)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if au!=4{goto j
}
aw= *_i32(a,uint32(l0)+8)
j=aw
Q=b+12
goto A
B:ax= *_i32(a,uint32(l0)+4)
if uint32(ax)<=uint32(j+7){goto m
}
S= *_i32(a,uint32(l0)+20)
if S!=0{goto D
}
T= *_i32(a,uint32(l0))
if T==0{goto E
}
U=h
V=T+h
F:s= *_i32(a,uint32(V))
W=8
X=U
Y=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(s,W)
G: *_i32(a,uint32(l0)+8)=X+4
aB=Fn30806(m,l0,b+8)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD= *_i32(a,uint32(b)+8)
if aD!=0{goto c
}
*_i32(a,uint32(l2))=Y
c=0
goto a
E:X=h
Y=0
goto G
m: *_i32(a,uint32(b)+8)=85
goto c
D:ay=m.T0[S].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,h,b+12,4)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay!=4{goto m
}
aA= *_i32(a,uint32(l0)+8)
U=aA
V=b+12
goto F
}
func Fn31697(m*base.Module,l0 int32,l1 int32){a:=m.M
var as,at,au,b,av,H,aw,ax,ay,az,aA,aB,I,aC,i,aD int32
var J,q,K,e,aE,f,aF,aG,aH,r,L,aI,N,O,aJ,s int32
var P,aK,Q,j,aL,R,S,t,u,v,w,T,U,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,V,k,aX,W,x,X,g,y int32
var h,c,Y,aY,Z,l,aa,aZ,a0,a1,a2,a3,ab,a4,ac,z int32
var A,ad,a5,a6,a7,a8,n,a9,ba,ae,B,af,bb,ag,o,p int32
var ah,C,ai,D,bc,bd,E,F,aj,be,bf,bg,bh,bi,d,ak int32
var bj,al,am,an,bk,bl,bm,bn int32
var ao,ap,aq,ar,G float64
as=m.G0
at=m.G4
if as-at<65536{goto h
}
au=m.G0
b=au-32
m.G0=b
av= *_i32(a,uint32(l1))
if 0<av{goto a
}
H= *_i32(a,uint32(l0)+136)
ao= *_f64(a,uint32(l0)+128)
aw= *_i32(a,uint32(H))
ax= *_i32(a,uint32(aw)+24)
m.T0[ax].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,H,ao,0,b+20,b+16,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
az= *_i32(a,uint32(l1))
if 0<az{goto a
}
*_i64(a,uint32(l0)+116)=282578783371521
*_i64(a,uint32(l0)+108)=72340172838076673
*_i64(a,uint32(l0)+100)=72057598349672448
aA= *_i32(a,uint32(b)+16)
aB= *_i32(a,uint32(b)+20)
ap=base.F64_add(ao,base.F64_convert_i32_s(aA+aB))
I=b+12
aq=base.F64_convert_i32_s(int32(86400000))
ar=base.F64_floor(base.F64_div(ap,aq))
if I!=0{goto i
}
j:G=base.F64_add(ar,float64(2.440588e+06))
if base.F64_gt(G,float64(2.147483647e+09))|base.F64_lt(G,float64(-2.147483648e+09))!=0{goto k
}
aC=1
*_u8(a,uint32(l0)+120)=uint8(aC)
i=base.I32_trunc_sat_f64_s(G)
*_i32(a,uint32(l0)+84)=i
*_i32(a,uint32(b)+28)=i
aD= *_i32(a,uint32(l1))
if 0<aD{goto c
}
J=i+ -2440588
*_i32(a,uint32(b+28))=J
if 1^base.B2i32(J<i)!=0{goto l
}
q= *_i32(a,uint32(b)+28)
K=l0+152
e=l0+158
aE=m.G0
f=aE-16
m.G0=f
*_i32(a,uint32(f)+12)=q
aF=Fn32145(m,q,e,l1)
a=m.M
*_i32(a,uint32(K))=aF
aG= *_i32(a,uint32(l1))
if 0<aG{goto f
}
aH=Fn34595(m,q,719162,f+12)
a=m.M
if aH!=0{goto m
}
r=0
L=1
aI= *_i32(a,uint32(f)+12)
N=base.I32_rem_s(aI+L,int32(7))
if N<r{goto n
}
O=L
o:aJ=O+N
*_u8(a,uint32(b+27))=uint8(aJ)
s= *_i32(a,uint32(K))
if s&3!=0{goto p
}
aK=base.I32_rem_s(s,int32(100))
if aK!=0{goto q
}
j=int32(*_i16(a,uint32(e)))
aL=base.I32_rem_s(s,int32(400))
if aL!=0{goto r
}
R=j
S=base.B2i32(60<j)
s:t=12
u=S
v=R
w=1
g:if u!=0{goto t
}
T=0
u:U=base.I32_div_s((T+v)*12-6,int32(367))
*_u8(a,uint32(l0+156))=uint8(U)
aM=int32(*_u8(a,uint32(e)))
aN=int32(*_u8(a,uint32(t<<1+U<<24>>23)+uint32(_consts[155])))
aO=aM-aN
*_u8(a,uint32(l0+157))=uint8(aO)
f:m.G0=f+16
aP= *_i32(a,uint32(l1))
if 0<aP{goto c
}
aQ=1
*_u8(a,uint32(l0)+107)=uint8(aQ)
aR=int32(*_i8(a,uint32(b)+27))
*_i32(a,uint32(l0)+32)=aR
c:aS= *_i32(a,uint32(l0)+84)
aT= *_i32(a,uint32(l0))
aU= *_i32(a,uint32(aT)+192)
m.T0[aU].(func(*base.Module,int32,int32,int32))(m,l0,aS,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
aW= *_i32(a,uint32(l1))
if 0<aW{goto d
}
V=1
*_u8(a,uint32(l0)+118)=uint8(V)
k= *_i32(a,uint32(l0)+32)
aX=int32(*_u16(a,uint32(l0)+141))
W=int32(uint32(aX)>>3)&15
x=k-W
if x<0{goto v
}
X=V
w: *_i32(a,uint32(l0)+76)=X+x
g=7
y=base.I32_rem_s(x+g,g)
h= *_i32(a,uint32(l0)+80)
c= *_i32(a,uint32(l0)+28)
Y=base.I32_rem_s(k-(W+c)+7001,g)
aY=base.I32_div_s(c+Y-1,g)
Z=int32(*_u8(a,uint32(l0)+143))
l=aY+base.B2i32(uint32(Z)<=uint32(g-Y))
if l==0{goto x
}
a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(a7)+168)
n=m.T0[a8].(func(*base.Module,int32,int32,int32)int32)(m,l0,h,l1)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
ba= *_i32(a,uint32(l1))
if 0<ba{goto d
}
if c<n-5{o=h
p=l
goto e
}
ae=7
B=base.I32_rem_s(y-c+n,ae)
if B<0{goto y
}
af=B
z:if uint32(6-af)<uint32(Z){o=h
p=l
goto e
}
bb=base.B2i32(n<c-y+7)
if n<c-y+7{goto A
}
ag=l
B:o=bb+h
p=ag
e: *_i32(a,uint32(l0)+72)=o
*_i32(a,uint32(l0)+16)=p
ah= *_i32(a,uint32(l0)+24)
C=1
ai=ah-C
D=7
bc=base.I32_div_s(ai,D)
*_i32(a,uint32(l0)+36)=bc+C
bd=int32(*_u16(a,uint32(l0)+141))
E=base.I32_rem_s(k-(ah+int32(uint32(bd)>>3)&15)+C,D)
if E<0{goto C
}
F=E
D:aj=7
be=base.I32_div_s(F+ai,aj)
bf=int32(*_u8(a,uint32(l0)+143))
*_i32(a,uint32(l0)+20)=be+base.B2i32(bf<=aj-F)
d:bg= *_i32(a,uint32(l1))
if 0<bg{goto a
}
bh= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+64)=bh
bi= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+68)=bi
d= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+88)=d
ak=base.I32_div_s(d,int32(3600000))
*_i32(a,uint32(l0)+48)=ak
bj=base.I32_div_s(d,int32(43200000))
*_i32(a,uint32(l0)+40)=bj
al=1000
am=base.I32_div_s(d,al)
an=60
bk=base.I32_rem_s(am,an)
*_i32(a,uint32(l0)+56)=bk
bl=base.I32_div_s(d,int32(60000))
bm=base.I32_rem_s(bl,an)
*_i32(a,uint32(l0)+52)=bm
*_i32(a,uint32(l0)+60)=d-am*al
bn=base.I32_rem_s(base.I32_extend16_s(ak),int32(12))
*_i32(a,uint32(l0)+44)=bn
a:m.G0=b+32
return
h:base.Wasm_trap_unreachable()
for{}
b:return
i: *_i32(a,uint32(I))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(ap),base.F64_mul(ar,aq)))
goto j
k: *_i32(a,uint32(l1))=1
goto a
l: *_i32(a,uint32(l1))=1
goto c
m: *_i32(a,uint32(l1))=1
goto f
n:O=8
goto o
p:P=int32(*_i16(a,uint32(e)))
t=r
u=base.B2i32(59<P)
v=P
w=2
goto g
q:Q=int32(*_i16(a,uint32(e)))
R=Q
S=base.B2i32(60<Q)
goto s
r:t=r
u=base.B2i32(59<j)
v=j
w=2
goto g
t:T=w
goto u
v:X=8
goto w
x:aa=h-1
aZ= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(aZ)+168)
a1=m.T0[a0].(func(*base.Module,int32,int32,int32)int32)(m,l0,aa,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
a3= *_i32(a,uint32(l1))
if 0<a3{goto d
}
ab=a1+c
a4=int32(*_u16(a,uint32(l0)+141))
ac=7
z=base.I32_rem_s(k-(ab+int32(uint32(a4)>>3)&15)+1,ac)
if z<0{goto E
}
A=z
F:ad=7
a5=base.I32_div_s(ab+A-1,ad)
a6=int32(*_u8(a,uint32(l0)+143))
o=aa
p=a5+base.B2i32(a6<=ad-A)
goto e
E:A=z+ac
goto F
y:af=B+ae
goto z
A:ag=1
goto B
C:F=E+D
goto D
}
func Fn31730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,aH,aI,aJ,j,aK,T,aL,aM,r,d,k,s,f,U,V int32
var W,t,X,u,v,w,Y,x,y,Z,aa,ab,ac,z,ad,g int32
var A,B,aN,ae,e,C,l,D,h,af,ag,ah,E,ai,F,G int32
var H,aj,I,J,aO,aP,K,n,ak,o,L,al,am,an,ao,aQ int32
var c,aR,N,ap,aq,ar,as,O,aS,aT,at,aU,aV,au,P,av int32
var i,p,aW,aX,aw,aY,aZ,a0,ax,a1,ay,a2,a3,a4,a5,az int32
var Q,R,S,aA,a6,a7,a8,a9,aB,ba,bb,aC,bc,aD,bd,be int32
var bf,bg,bh,b int32
var aE,bi,aF,aG int64
q=0
aH=m.G0
aI=m.G4
if aH-aI<65536{goto i
}
aJ=m.G0
j=aJ-16
m.G0=j
aK= *_i32(a,uint32(l3))
if 0<aK{b=q
goto a
}
T=l0+100
aL=int32(*_i8(a,uint32(l0)+104))
aM=int32(*_i8(a,uint32(l0)+105))
r=q
d=5
k=24
s=25830132
f=q
j:U=0
V=base.B2i32(31<d)<<2
W= *_i32(a,uint32(V+(r<<5+25830128)))
if W!= -1{goto k
}
x=U
l:if x<=f{g=k
A=f
goto e
}
if d<32{goto m
}
y=d&31
Z=base.B2i32(y!=5)|base.B2i32(base.I32_extend8_s(aL)<base.I32_extend8_s(aM))
if Z!=0{goto n
}
aa=k
o:if Z!=0{goto p
}
ab=5
q:ac=ab
z=aa
r:if ac==z{goto s
}
ad=f
t:g=z
A=ad
e:B=r+1
aN= *_i32(a,uint32(B<<5)+uint32(_consts[156]))
if int64(1)<<(uint(base.I64_extend_i32_u(B))%64)&16909312==0{r=B
d=aN
k=g
s=s+32
f=A
goto j
}
if g==24{goto u
}
an=g
v:ao=0
aQ=m.G0
c=aQ-16
m.G0=c
aR= *_i32(a,uint32(l3))
if ao<aR{i=ao
goto c
}
*_i32(a,uint32(c)+12)=0
N=int32(*_i8(a,uint32(l0)+107))
ap=int32(*_i8(a,uint32(l0)+118))
if ap!=0{goto w
}
x:if N<=0{goto d
}
as= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(c)+12)=as
O=0
aS=int32(*_u16(a,uint32(l0)+141))
aT=Fn34595(m,as,O-int32(uint32(aS)>>3)&15,c+12)
a=m.M
if aT==O{goto d
}
*_i32(a,uint32(l3))=1
i=O
c:m.G0=c+16
p=0
aW= *_i32(a,uint32(l3))
if p<aW{b=p
goto a
}
aX=int32(*_u16(a,uint32(l0)+141))
aw=0
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY)+160)
aE=m.T0[aZ].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,l1,aw,aw,l3)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
ax=l1+1
*_i32(a,uint32(j+12))=ax
if 0^base.B2i32(ax<l1)!=0{goto y
}
a1= *_i32(a,uint32(j)+12)
ay=0
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(a2)+160)
bi=m.T0[a3].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,a1,ay,ay,l3)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(l3))
if 0<a5{b=p
goto a
}
aF=32
aG=base.I64_rem_s((aE<<(uint(aF)%64)+4294967296)>>(uint(aF)%64)+1,int64(7))
switch an-3{case 0:goto z
default:b=l1
case 2:goto A
}
a:m.G0=j+16
return b
i:base.Wasm_trap_unreachable()
for{}
k:t=U
X=W
u=V+s
B:v=int32(*_i8(a,uint32(X+T)))
if v==0{g=k
A=f
goto e
}
if v<t{goto C
}
w=v
D:Y= *_i32(a,uint32(u))
if Y!= -1{t=w
X=Y
u=u+4
goto B
}
x=w
goto l
C:w=t
goto D
m:ac=d
z=d
goto r
n:aa=y
goto o
p:ab=y
goto q
s:ad=x
goto t
u:ae=0
e=3
C=ae
l=24
D=25830516
h=ae
E:af=0
ag=base.B2i32(31<e)<<2
ah= *_i32(a,uint32(ag+(C<<5+25830128))+384)
if ah!= -1{goto F
}
I=af
G:if I<=h{o=l
L=h
goto f
}
if e<32{goto H
}
J=e&31
if J==5{goto I
}
J:K=J
n=J
g:if K==n{goto K
}
ak=h
L:o=n
L=ak
f:al=C+1
am= *_i32(a,uint32(al<<5)+uint32(_consts[157]))
if am!= -1{e=am
C=al
l=o
D=D+32
h=L
goto E
}
an=o
goto v
F:E=af
ai=ah
F=ag+D
M:G=int32(*_i8(a,uint32(ai+T)))
if G==0{o=l
L=h
goto f
}
if G<E{goto N
}
H=G
O:aj= *_i32(a,uint32(F))
if aj!= -1{E=H
ai=aj
F=F+4
goto M
}
I=H
goto G
N:H=E
goto O
H:K=e
n=e
goto g
I:aO=int32(*_i8(a,uint32(l0)+104))
aP=int32(*_i8(a,uint32(l0)+105))
if aP<=aO{K=5
n=l
goto g
}
goto J
K:ak=I
goto L
d:aV= *_i32(a,uint32(c)+12)
au=7
P=base.I32_rem_s(aV,au)
if P<0{goto P
}
av=P
Q:i=av
goto c
R:at= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(c)+12)=at
aU=Fn34595(m,at,-1,c+12)
a=m.M
if aU==0{goto d
}
*_i32(a,uint32(l3))=1
i=0
goto c
w:aq=0
if aq<N{goto S
}
ar=aq
T:if ar<ap{goto R
}
goto x
S:ar=N
goto T
P:av=P+au
goto Q
b:return 0
y: *_i32(a,uint32(l3))=1
b=p
goto a
A:ba= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(ba)+140)
aC=m.T0[bb].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
aD=0
bd= *_i32(a,uint32(l3))
if aD<bd{b=aD
goto a
}
if aC!=0{goto h
}
be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+80)
bg=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,l0,3)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
if l2<bg{goto h
}
b=l1+1
goto a
z:if aG<0{goto U
}
az=1
V:Q=(base.I32_wrap_i64(aG)+az)&255-int32(uint32(aX)>>3)&15
if Q<0{goto W
}
R=Q
X:S=7-R
aA=int32(*_u8(a,uint32(l0)+143))
if l2==1{goto Y
}
a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(a6)+80)
a8=m.T0[a7].(func(*base.Module,int32,int32)int32)(m,l0,3)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
if l2<a8{goto Z
}
if aA<=S{goto aa
}
aB=1
ab:b=l1+base.B2i32(base.I32_wrap_i64(bi)<=base.I32_wrap_i64(aE)+(l2*7+i)+S+aB-7)
goto a
U:az=8
goto V
W:R=Q+7
goto X
Y:b=l1-base.B2i32(i<R)&base.B2i32(aA<=S)
goto a
Z:b=l1
goto a
aa:aB= -6
goto ab
h:if l2==1{b=l1-base.B2i32(aC!=0)
goto a
}
b=l1
goto a
}
func Fn32017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bG,bH,bI,b,bJ,bK,bL,bM,A,aK,bN,aL,B,aM,ai,bO int32
var bP,P,bQ,aN,aj,bR,bS,C,Q,aO,ak,aP,bT,aQ,bU,bV int32
var aR,aS,aT,bW,bX,bY,bZ,b0,al,D,b1,aU,E,aV,am,b2 int32
var b3,R,b4,aW,an,b5,b6,F,S,aX,ao,aY,b7,aZ,b8,b9 int32
var a0,a1,ap,j,aq,T,a2,a3,ca,cb,cc,cd,ce,G,cf,cg int32
var ch,ci,cj,ck,c,k,cl,U,cm,cn,co,cp,cq,u,V,a4 int32
var cr,cs,W,a5,ct,f,a6,cu,cv,cw,cx,cy,cz,cA,a7,cB int32
var a8,cC,a9,l,cD,cE,cF,cG,cH,H,ar,X,cI,cJ,v,as int32
var at,cK,ba,au,bb,bc,cL,bd,cM,cN,be,cO,cP,cQ,cR,d int32
var n,cS,Y,cT,cU,cV,cW,cX,w,Z,bf,cY,cZ,aa,bg,c0 int32
var g,bh,c1,c2,c3,c4,c5,c6,c7,bi,c8,bj,c9,bk,o,da int32
var db,bl,dc,dd,de,df,dg,e,p,dh,ab,di,dj,dk,dl,dm int32
var x,ac,bm,dn,do,ad,bn,dp,h,bo,dq,dr,ds,dt,du,dv int32
var dw,bp,dx,bq,dy,br,q,dz,dA,i,y,r,I,s,av,dB int32
var bs,J,bt,aw,dC,dD,ae,dE,ax,dF,dG,K,af,bu,ay,bv int32
var dH,bw,dI,dJ,bx,az,dK,by,aA,aB,z,dL,dM,aC,aD,bz int32
var dN,dO,dP,dQ,L,t,aE,dR,bA,N,bB,aF,dS,dT,ag,dU int32
var aG,dV,dW,O,ah,bC,aH,bD,dX,bE,dY,dZ,bF,aI,aJ,d0 int32
_,_,_=cD,da,dz
bG=m.G0
bH=m.G4
if bG-bH<65536{goto F
}
bI=m.G0
b=bI-160
m.G0=b
*_i32(a,uint32(b)+148)=l1
bJ= *_i32(a,uint32(l2))
bK= *_i32(a,uint32(bJ)+44)
m.T0[bK].(func(*base.Module,int32,int32,int32))(m,b+124,l2,l4)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(l4))
if 0<bM{goto b
}
A=b+124
aK=0
bN= *_i32(a,uint32(A)+16)
if bN<=aK{aS=aK
goto G
}
aL= *_i32(a,uint32(A))
if aL!=0{goto H
}
P= *_i32(a,uint32(l2)+4)
bQ= *_i32(a,uint32(A)+4)
aN=0
aj= *_i32(a,uint32(bQ+aN))
if aN<=aj{goto I
}
bS= *_i32(a,uint32(P)+12)
C=P
Q=bS+aj&2147483647
i: *_i32(a,uint32(b+148))=Q
aO= *_i32(a,uint32(A)+8)
if aO!=0{goto J
}
bU= *_i32(a,uint32(A)+12)
bV= *_i32(a,uint32(bU+0))
aR=bV
K: *_i32(a,uint32(l2)+12)=aR
aS=1
G:if aS==0{goto b
}
aT=0
L:bW= *_i32(a,uint32(b)+148)
bX= *_i32(a,uint32(l2))
bY= *_i32(a,uint32(bX)+44)
m.T0[bY].(func(*base.Module,int32,int32,int32))(m,b+100,l2,l4)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l4))
if 0<b0{goto b
}
al=0
D=b+100
b1= *_i32(a,uint32(D)+16)
if b1<=al{a1=al
goto M
}
aU= *_i32(a,uint32(D))
if aU!=0{goto N
}
R= *_i32(a,uint32(l2)+4)
b4= *_i32(a,uint32(D)+4)
aW=0
an= *_i32(a,uint32(b4+aW))
if aW<=an{goto O
}
b6= *_i32(a,uint32(R)+12)
F=R
S=b6+an&2147483647
j: *_i32(a,uint32(b+148))=S
aX= *_i32(a,uint32(D)+8)
if aX!=0{goto P
}
b8= *_i32(a,uint32(D)+12)
b9= *_i32(a,uint32(b8+0))
a0=b9
Q: *_i32(a,uint32(l2)+12)=a0
a1=1
M:if a1==0{goto R
}
ap=0
j=ap
aq=ap
T= -1
a2=ap
S:a3= *_i32(a,uint32(b)+148)
ca=Fn37990(m,a3,9025783)
a=m.M
if ca==0{goto T
}
dc=Fn37990(m,a3,9049794)
a=m.M
if dc!=0{i=j
y=aq
r=T
goto k
}
*_i32(a,uint32(b)+20)=0
dd= *_i32(a,uint32(l2))
de= *_i32(a,uint32(dd)+16)
df=m.T0[de].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+20,l4)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+156)=df
e=b+36
p= *_i32(a,uint32(b)+20)
dh=8
*_u16(a,uint32(e)+4)=uint16(dh)
*_i32(a,uint32(e))=26254004
ab= *_i32(a,uint32(b+156))
if ab==0{goto U
}
if p< -1{goto l
}
if 0&base.B2i32(p== -1)!=0{goto l
}
if p== -1{goto V
}
dj=int32(*_u16(a,uint32(ab+p<<1)))
if dj!=0{goto l
}
x=p
ac=8
r:if x<=1023{goto W
}
*_i32(a,uint32(e)+8)=x
bm=ac| -32
X: *_i32(a,uint32(e)+16)=ab
*_u16(a,uint32(e)+4)=uint16(bm)
*_i32(a,uint32(e)+12)=x+1
s:dn= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+16)=dn
do= *_i32(a,uint32(e)+8)
ad=int32(*_i16(a,uint32(e)+4))
if ad<0{goto Y
}
bn=ad>>5
Z:switch bn-1{case 0:goto aa
case 1:goto ab
default:}
c:q= -1
d:dz=Fn35521(m,e)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
i=j
y=aq
r=q
k:I=b+100
s=a2+1
av=0
if s<av{az=av
goto t
}
dB= *_i32(a,uint32(I)+16)
if dB<=s{az=av
goto t
}
bs= *_i32(a,uint32(I))
if bs!=0{goto ac
}
ae= *_i32(a,uint32(l2)+4)
dE= *_i32(a,uint32(I)+4)
ax= *_i32(a,uint32(dE+s<<2))
if 0<=ax{goto ad
}
dG= *_i32(a,uint32(ae)+12)
K=ae
af=dG+ax&2147483647
m: *_i32(a,uint32(b+148))=af
bu= *_i32(a,uint32(I)+8)
if bu!=0{goto ae
}
dI= *_i32(a,uint32(I)+12)
dJ= *_i32(a,uint32(dI+s<<2))
bx=dJ
af: *_i32(a,uint32(l2)+12)=bx
az=1
t:if az!=0{j=i
aq=y
T=r
a2=s
goto S
}
if y<2{goto ag
}
if r== -1{goto ah
}
by=r
ai: *_i32(a,uint32(i))=by
aD=i
bz=y
aj: *_i32(a,uint32(aD+bz<<2))= -1
dN= *(*int32)(unsafe.Add(a,_consts[158]))
Fn35252(m,dN,bW,aD,l4)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP= *_i32(a,uint32(l4))
Fn34280(m,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if 0<dP{goto b
}
L=b+124
t=aT+1
aE=0
if t<aE{aI=aE
goto u
}
dR= *_i32(a,uint32(L)+16)
if dR<=t{aI=aE
goto u
}
bA= *_i32(a,uint32(L))
if bA!=0{goto ak
}
ag= *_i32(a,uint32(l2)+4)
dU= *_i32(a,uint32(L)+4)
aG= *_i32(a,uint32(dU+t<<2))
if 0<=aG{goto al
}
dW= *_i32(a,uint32(ag)+12)
O=ag
ah=dW+aG&2147483647
n: *_i32(a,uint32(b+148))=ah
bC= *_i32(a,uint32(L)+8)
if bC!=0{goto am
}
dY= *_i32(a,uint32(L)+12)
dZ= *_i32(a,uint32(dY+t<<2))
bF=dZ
an: *_i32(a,uint32(l2)+12)=bF
aI=1
u:if aI==0{goto b
}
aT=t
goto L
F:base.Wasm_trap_unreachable()
for{}
a:return
b:m.G0=b+160
return
H:B= *_i32(a,uint32(l2)+4)
aM= *_i32(a,uint32(B)+20)
ai=int32(*_u16(a,uint32(aL+0)))
if!(ai<aM){bP= *_i32(a,uint32(B)+12)
C=B
Q=bP+ai-aM
goto i
}
bO= *_i32(a,uint32(B)+4)
C=B
Q=bO+ai
goto i
I:bR= *_i32(a,uint32(P)+4)
C=P
Q=bR+aj
goto i
J:ak=int32(*_u16(a,uint32(aO+0)))
aP= *_i32(a,uint32(C)+32)
if aP<=ak{goto ao
}
aQ=ak
ap:aR=aQ|1610612736
goto K
ao:bT= *_i32(a,uint32(C)+28)
aQ=bT+(ak-aP)
goto ap
aq:Fn34280(m,aJ)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
goto b
o:goto aq
v:z=Fn34278(m,12)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if z==0{goto ar
}
*_i32(a,uint32(z)+8)=0
*_i64(a,uint32(z))=0
Fn34280(m,aA)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if aB== -1{goto as
}
aC=aB
at: *_i32(a,uint32(z)+4)=aC
*_i32(a,uint32(z))=aC
aD=z
bz=2
goto aj
N:E= *_i32(a,uint32(l2)+4)
aV= *_i32(a,uint32(E)+20)
am=int32(*_u16(a,uint32(aU+0)))
if!(am<aV){b3= *_i32(a,uint32(E)+12)
F=E
S=b3+am-aV
goto j
}
b2= *_i32(a,uint32(E)+4)
F=E
S=b2+am
goto j
O:b5= *_i32(a,uint32(R)+4)
F=R
S=b5+an
goto j
P:ao=int32(*_u16(a,uint32(aX+0)))
aY= *_i32(a,uint32(F)+32)
if aY<=ao{goto au
}
aZ=ao
av:a0=aZ|1610612736
goto Q
au:b7= *_i32(a,uint32(F)+28)
aZ=b7+(ao-aY)
goto av
R:aA=al
aB= -1
goto v
w: *_i32(a,uint32(l4))=7
aJ=j
goto o
T:cb= *_i32(a,uint32(l2))
cc= *_i32(a,uint32(cb)+12)
cd=m.T0[cc].(func(*base.Module,int32)int32)(m,l2)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto aw
}
cF= *_i32(a,uint32(l2))
cG= *_i32(a,uint32(cF)+40)
m.T0[cG].(func(*base.Module,int32,int32,int32))(m,b+20,l2,l4)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
H= *_i32(a,uint32(b)+28)
if H< -1{goto w
}
ar=H<<2+8
X=Fn34278(m,ar)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if X==0{goto w
}
if ar!=0{goto ax
}
ay:Fn34280(m,j)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if 0<H{goto az
}
aA:i=X
y=H+1
r=T
goto k
aw:G=Fn34278(m,12)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if G==0{goto aB
}
*_i32(a,uint32(G)+8)=0
*_i64(a,uint32(G))=0
Fn34280(m,j)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(b)+20)=0
ch= *_i32(a,uint32(l2))
ci= *_i32(a,uint32(ch)+16)
cj=m.T0[ci].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+20,l4)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(b)+156)=cj
c=b+36
k= *_i32(a,uint32(b)+20)
cl=8
*_u16(a,uint32(c)+4)=uint16(cl)
*_i32(a,uint32(c))=26254004
U= *_i32(a,uint32(b+156))
if U==0{goto aC
}
if k< -1{goto p
}
if 0&base.B2i32(k== -1)!=0{goto p
}
if k== -1{goto aD
}
cn=int32(*_u16(a,uint32(U+k<<1)))
if cn!=0{goto p
}
u=k
V=8
x:if u<=1023{goto aE
}
*_i32(a,uint32(c)+8)=u
a4=V| -32
aF: *_i32(a,uint32(c)+16)=U
*_u16(a,uint32(c)+4)=uint16(a4)
*_i32(a,uint32(c)+12)=u+1
y:cr= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+8)=cr
cs= *_i32(a,uint32(c)+8)
W=int32(*_i16(a,uint32(c)+4))
if W<0{goto aG
}
a5=W>>5
aH:switch a5-1{case 0:goto aI
case 1:goto aJ
default:}
e:l= -1
f: *_i32(a,uint32(G)+4)=l
cD=Fn35521(m,c)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
i=G
y=2
r=T
goto k
aB: *_i32(a,uint32(l4))=7
aJ=j
goto o
aC:cm=2
*_u16(a,uint32(c)+4)=uint16(cm)
goto y
aD:if k!= -1{u=k
V=8
goto x
}
cp=Fn35766(m,U)
a=m.M
cq=int32(*_u16(a,uint32(c)+4))
u=cp
V=cq
goto x
p:co=1
*_u16(a,uint32(c)+4)=uint16(co)
*_i64(a,uint32(c)+12)=0
goto y
aE:a4=V&31|u<<5
goto aF
z:l=a9
goto f
aK:cC= *_i32(a,uint32(a8<<2)+uint32(_consts[159]))
a9=cC
goto z
aI:cA= *_i32(a,uint32(c)+16)
if W&2!=0{goto aL
}
a7=cA
aM:cB=int32(*_u16(a,uint32(a7)))
a8=(cB-72)&65535
if uint32(a8)<36{goto aK
}
goto e
aJ:ct= *_i32(a,uint32(c)+16)
if W&2!=0{goto aN
}
f=ct
aO:a6=int32(*_u16(a,uint32(f)))
switch a6-72{case 0:goto aP
case 1,2:goto e
case 3:goto aQ
default:}
if a6!=104{goto e
}
cu=int32(*_u16(a,uint32(f)+2))
if cu==98{goto aR
}
cv=int32(*_u16(a,uint32(f)+2))
if cv!=66{goto e
}
l=5
goto f
aG:a5=cs
goto aH
aP:cy=int32(*_u16(a,uint32(f)+2))
if cy==98{goto aS
}
cz=int32(*_u16(a,uint32(f)+2))
if cz!=66{goto e
}
l=9
goto f
aQ:cw=int32(*_u16(a,uint32(f)+2))
if cw==98{a9=6
goto z
}
cx=int32(*_u16(a,uint32(f)+2))
if cx!=66{goto e
}
l=7
goto f
aN:f=b+42
goto aO
aR:l=4
goto f
aS:l=8
goto f
aL:a7=b+42
goto aM
ax:base.MemoryFill(m,X,int32(0),ar)
goto ay
az:v=0
as=X+4
aT:at=b+20
if v<0{goto A
}
cK= *_i32(a,uint32(at)+8)
if cK<=v{goto A
}
ba= *_i32(a,uint32(at))
if ba!=0{goto aU
}
cM= *_i32(a,uint32(at)+4)
cN= *_i32(a,uint32(cM+v<<2))
be=cN
aV: *_i32(a,uint32(l2)+12)=be
A: *_i32(a,uint32(b)+156)=0
cO= *_i32(a,uint32(l2))
cP= *_i32(a,uint32(cO)+16)
cQ=m.T0[cP].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+156,l4)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_i32(a,uint32(b)+152)=cQ
d=b+36
n= *_i32(a,uint32(b)+156)
cS=8
*_u16(a,uint32(d)+4)=uint16(cS)
*_i32(a,uint32(d))=26254004
Y= *_i32(a,uint32(b+152))
if Y==0{goto aW
}
if n< -1{goto q
}
if 0&base.B2i32(n== -1)!=0{goto q
}
if n== -1{goto aX
}
cU=int32(*_u16(a,uint32(Y+n<<1)))
if cU!=0{goto q
}
w=n
Z=8
B:if w<=1023{goto aY
}
*_i32(a,uint32(d)+8)=w
bf=Z| -32
aZ: *_i32(a,uint32(d)+16)=Y
*_u16(a,uint32(d)+4)=uint16(bf)
*_i32(a,uint32(d)+12)=w+1
C:cY= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+12)=cY
cZ= *_i32(a,uint32(d)+8)
aa=int32(*_i16(a,uint32(d)+4))
if aa<0{goto a0
}
bg=aa>>5
a1:switch bg-1{case 0:goto a2
case 1:goto a3
default:}
g:o= -1
h: *_i32(a,uint32(as))=o
da=Fn35521(m,d)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
bl=v+1
if H!=bl{v=bl
as=as+4
goto aT
}
goto aA
aU:au=int32(*_u16(a,uint32(ba+v<<1)))
bb= *_i32(a,uint32(l2)+4)
bc= *_i32(a,uint32(bb)+32)
if bc<=au{goto a4
}
bd=au
a5:be=bd|1610612736
goto aV
a4:cL= *_i32(a,uint32(bb)+28)
bd=cL+(au-bc)
goto a5
aW:cT=2
*_u16(a,uint32(d)+4)=uint16(cT)
goto C
aX:if n!= -1{w=n
Z=8
goto B
}
cW=Fn35766(m,Y)
a=m.M
cX=int32(*_u16(a,uint32(d)+4))
w=cW
Z=cX
goto B
q:cV=1
*_u16(a,uint32(d)+4)=uint16(cV)
*_i64(a,uint32(d)+12)=0
goto C
aY:bf=Z&31|w<<5
goto aZ
D:o=bk
goto h
a6:c9= *_i32(a,uint32(bj<<2)+uint32(_consts[159]))
bk=c9
goto D
a2:c7= *_i32(a,uint32(d)+16)
if aa&2!=0{goto a7
}
bi=c7
a8:c8=int32(*_u16(a,uint32(bi)))
bj=(c8-72)&65535
if uint32(bj)<36{goto a6
}
goto g
a3:c0= *_i32(a,uint32(d)+16)
if aa&2!=0{goto a9
}
g=c0
ba:bh=int32(*_u16(a,uint32(g)))
switch bh-72{case 0:goto bb
case 1,2:goto g
case 3:goto bc
default:}
if bh!=104{goto g
}
c1=int32(*_u16(a,uint32(g)+2))
if c1==98{goto bd
}
c2=int32(*_u16(a,uint32(g)+2))
if c2!=66{goto g
}
o=5
goto h
a0:bg=cZ
goto a1
bb:c5=int32(*_u16(a,uint32(g)+2))
if c5==98{goto be
}
c6=int32(*_u16(a,uint32(g)+2))
if c6!=66{goto g
}
o=9
goto h
bc:c3=int32(*_u16(a,uint32(g)+2))
if c3==98{bk=6
goto D
}
c4=int32(*_u16(a,uint32(g)+2))
if c4!=66{goto g
}
o=7
goto h
a9:g=b+42
goto ba
bd:o=4
goto h
be:o=8
goto h
a7:bi=b+42
goto a8
U:di=2
*_u16(a,uint32(e)+4)=uint16(di)
goto s
V:if p!= -1{x=p
ac=8
goto r
}
dl=Fn35766(m,ab)
a=m.M
dm=int32(*_u16(a,uint32(e)+4))
x=dl
ac=dm
goto r
l:dk=1
*_u16(a,uint32(e)+4)=uint16(dk)
*_i64(a,uint32(e)+12)=0
goto s
W:bm=ac&31|x<<5
goto X
E:q=br
goto d
bf:dy= *_i32(a,uint32(bq<<2)+uint32(_consts[159]))
br=dy
goto E
aa:dw= *_i32(a,uint32(e)+16)
if ad&2!=0{goto bg
}
bp=dw
bh:dx=int32(*_u16(a,uint32(bp)))
bq=(dx-72)&65535
if uint32(bq)<36{goto bf
}
goto c
ab:dp= *_i32(a,uint32(e)+16)
if ad&2!=0{goto bi
}
h=dp
bj:bo=int32(*_u16(a,uint32(h)))
switch bo-72{case 0:goto bk
case 1,2:goto c
case 3:goto bl
default:}
if bo!=104{goto c
}
dq=int32(*_u16(a,uint32(h)+2))
if dq==98{goto bm
}
dr=int32(*_u16(a,uint32(h)+2))
if dr!=66{goto c
}
q=5
goto d
Y:bn=do
goto Z
bk:du=int32(*_u16(a,uint32(h)+2))
if du==98{goto bn
}
dv=int32(*_u16(a,uint32(h)+2))
if dv!=66{goto c
}
q=9
goto d
bl:ds=int32(*_u16(a,uint32(h)+2))
if ds==98{br=6
goto E
}
dt=int32(*_u16(a,uint32(h)+2))
if dt!=66{goto c
}
q=7
goto d
bi:h=b+42
goto bj
bm:q=4
goto d
bn:q=8
goto d
bg:bp=b+42
goto bh
ac:J= *_i32(a,uint32(l2)+4)
bt= *_i32(a,uint32(J)+20)
aw=int32(*_u16(a,uint32(bs+s<<1)))
if!(aw<bt){dD= *_i32(a,uint32(J)+12)
K=J
af=dD+aw-bt
goto m
}
dC= *_i32(a,uint32(J)+4)
K=J
af=dC+aw
goto m
ad:dF= *_i32(a,uint32(ae)+4)
K=ae
af=dF+ax
goto m
ae:ay=int32(*_u16(a,uint32(bu+s<<1)))
bv= *_i32(a,uint32(K)+32)
if bv<=ay{goto bo
}
bw=ay
bp:bx=bw|1610612736
goto af
bo:dH= *_i32(a,uint32(K)+28)
bw=dH+(ay-bv)
goto bp
ag:aA=i
aB=r
goto v
ah:dK= *_i32(a,uint32(i)+4)
by=dK
goto ai
ar: *_i32(a,uint32(l4))=7
aJ=aA
goto o
as:aC=1
goto at
ak:N= *_i32(a,uint32(l2)+4)
bB= *_i32(a,uint32(N)+20)
aF=int32(*_u16(a,uint32(bA+t<<1)))
if!(aF<bB){dT= *_i32(a,uint32(N)+12)
O=N
ah=dT+aF-bB
goto n
}
dS= *_i32(a,uint32(N)+4)
O=N
ah=dS+aF
goto n
al:dV= *_i32(a,uint32(ag)+4)
O=ag
ah=dV+aG
goto n
am:aH=int32(*_u16(a,uint32(bC+t<<1)))
bD= *_i32(a,uint32(O)+32)
if bD<=aH{goto bq
}
bE=aH
br:bF=bE|1610612736
goto an
bq:dX= *_i32(a,uint32(O)+28)
bE=dX+(aH-bD)
goto br
}
func Fn33198(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,a0,g,aq,ar,w,a1,x,y,n,z,as,A,at,a2,au int32
var a3,h,B,a4,C,av,D,E,a5,F,G,o,H,a6,I,J int32
var b,aw,ax,ay,az,aA,aB,K,aC,aD,p,L,a7,aE,c,aF int32
var e,aG,a8,aH,aI,k,N,aJ,a9,O,q,aK,aL,P,aM,r int32
var ba,aN,aO,aP,aQ,bb,Q,R,bc,l,s,S,bd,be,bf,bg int32
var T,bh,U,V,d,i,t,W,bi,X,aR,bj,bk,bl,Y,bm int32
var Z,aa,u,ab,aS,ac,aT,bn,aU,bo,j,ad,bp,ae,aV,af int32
var ag,bq,ah,ai,aj,aW,aX,ak,br,bs,al,aY,am,an,bt,ao int32
var ap,f int32
var aZ int64
_,_=bk,br
v=0
a0=m.G0
g=a0-16
m.G0=g
aq=int32(*_u16(a,uint32(l2)+4))
if aq&1!=0{goto r
}
ar=aq&30
s: *_u16(a,uint32(l2)+4)=uint16(ar)
w= *_i32(a,uint32(l0)+8)
a1= *_i32(a,uint32(w)+8)
x=int32(*_i16(a,uint32(w)+4))
if x<0{goto t
}
y=x>>5
u:if y<=l1{o=l1
goto e
}
n=l1
z=w
as=x
A=l1<<1
at=y
v:if uint32(n)<uint32(at){goto w
}
h=65535
x:B=0
if h<B{C=B
goto f
}
if uint32(h)<=255{goto y
}
if 27<uint32(h-8206){C=B
goto f
}
C=base.B2i32(uint32(h-8232)<4294967272)
f:av=C
z:if av==0{o=n
goto e
}
D=n+1
E= *_i32(a,uint32(l0)+8)
a5= *_i32(a,uint32(E)+8)
F=int32(*_i16(a,uint32(E)+4))
if F<0{goto A
}
G=F>>5
B:if D<G{n=D
z=E
as=F
A=A+2
at=G
goto v
}
o=D
e:H= *_i32(a,uint32(l0)+8)
a6= *_i32(a,uint32(H)+8)
I=int32(*_i16(a,uint32(H)+4))
if I<0{goto C
}
J=I>>5
D:if J<=o{f=v
goto a
}
b=o
aw=H
ax=I
ay=J
az=v
aA=v
E:aB=b<<1
K=aw
aC=ax
aD=ay
p=aA
F:L=0
if uint32(aD)<=uint32(b){goto G
}
a7= *_i32(a,uint32(K)+16)
if aC&2!=0{goto H
}
aE=a7
I:c=int32(*_u16(a,uint32(aE+aB)))
if 93<uint32((c-33)&65535){d=c
i=L
goto b
}
if 48<=uint32(c){goto J
}
e=base.B2i32(c!=45)
g:if c==45{goto K
}
if c==95{goto L
}
aG=int32(*_u16(a,uint32(l2)+4))
if uint32(aG)<32{goto c
}
a8= *_i32(a,uint32(l2)+8)
aH=base.I32_extend16_s(aG)
if aH<0{goto M
}
aI=aH>>5
N:k=1
N=aI-k
aJ=int32(*_u16(a,uint32(l2)+4))
if aJ&k!=0{goto O
}
a9= *_i32(a,uint32(l2)+8)
O=base.I32_extend16_s(aJ)
if O<0{goto P
}
q=O>>5
Q:if N<q{goto R
}
aK=q
S:aL=0
if aL<=N{goto T
}
P=aL
U:aM=q-P
if k<aM{goto V
}
r=aM
W:ba= *_i32(a,uint32(l2)+16)
aN=25878940
if k!=r{goto X
}
aO=1
if r==0{Q=aO
goto h
}
if O&2!=0{goto Y
}
aP=ba
Z:aQ=P<<1+aP
if aQ==aN{Q=aO
goto h
}
bb=Fn35777(m,aQ,aN,r)
a=m.M
Q=base.B2i32(bb==0)
h:R=Q
i: *_i32(a,uint32(g)+8)=25878940
if R==0{goto c
}
bc= *_i32(a,uint32(l2)+8)
l=int32(*_i16(a,uint32(l2)+4))
if l<0{goto aa
}
s=l>>5
ab:S=s-1
if S!=0{goto j
}
if l&1==0{goto j
}
bd=int32(*_u8(a,uint32(l2)+4))
if bd&1!=0{goto ac
}
ad:if e&1==0{goto d
}
f=b
a:m.G0=g+16
return f
r:ar=2
goto s
t:y=a1
goto u
w:a2= *_i32(a,uint32(z)+16)
if as&2!=0{goto ae
}
au=a2
af:a3=int32(*_u16(a,uint32(au+A)))
h=a3
goto x
ae:au=z+6
goto af
y:a4=int32(*_u8(a,uint32(h)+uint32(_consts[160])))
av=int32(uint32(a4)>>2)&1
goto z
A:G=a5
goto B
C:J=a6
goto D
ag:f=am
goto a
k:am=0
an= *_i32(a,uint32(l0)+8)
bt= *_i32(a,uint32(an)+8)
ao=int32(*_i16(a,uint32(an)+4))
if ao<am{goto ah
}
ap=ao>>5
ai:if al<ap{b=al
aw=an
ax=ao
ay=ap
az=am
aA=aY
goto E
}
goto ag
aj: *_u16(a,uint32(g)+14)=uint16(d)
br=Fn35502(m,l2,g+14,0,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto l
}
if i&1!=0{f=p
goto a
}
al=t
aY=p
goto k
m:if aX&1!=0{f=ak
goto a
}
al=aW
aY=ak
goto k
b:t=b+1
W=0
if d<W{X=W
goto n
}
if uint32(d)<=255{goto ak
}
if 27<uint32(d-8206){X=W
goto n
}
X=base.B2i32(uint32(d-8232)<4294967272)
n:aR=X
al:if aR==0{goto aj
}
bj=32
*_u16(a,uint32(g)+12)=uint16(bj)
bk=Fn35502(m,l2,g+12,0,1)
a=m.M
bl=m.ExcPending
if bl!=0{goto l
}
Y= *_i32(a,uint32(l0)+8)
bm= *_i32(a,uint32(Y)+8)
Z=int32(*_i16(a,uint32(Y)+4))
if Z<0{goto am
}
aa=Z>>5
an:if aa<=t{aj=t
goto o
}
u=t
ab=Y
aS=Z
ac=aB+2
aT=aa
ao:if uint32(u)<uint32(aT){goto ap
}
j=65535
aq:ad=0
if j<ad{ae=ad
goto p
}
if uint32(j)<=255{goto ar
}
if 27<uint32(j-8206){ae=ad
goto p
}
ae=base.B2i32(uint32(j-8232)<4294967272)
p:aV=ae
as:if aV==0{aj=u
goto o
}
af=u+1
ag= *_i32(a,uint32(l0)+8)
bq= *_i32(a,uint32(ag)+8)
ah=int32(*_i16(a,uint32(ag)+4))
if ah<0{goto at
}
ai=ah>>5
au:if af<ai{u=af
ab=ag
aS=ah
ac=ac+2
aT=ai
goto ao
}
aj=af
o:aW=aj
aX=i
ak=p
goto m
av:aW=b
aX=e
ak=b
goto m
G:d=65535
i=L
goto b
H:aE=K+6
goto I
q:if uint32(c)<=122{d=c
i=L
goto b
}
e=1
goto g
J:aF=c-58
if 39<=uint32(aF&65535){goto q
}
aZ=base.I64_extend_i32_u(aF)&65535
if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(aZ)%64)))&1==0{goto q
}
e=base.I32_wrap_i64(int64(base.Ui64(int64(403726925951))>>(uint(aZ)%64)))
goto g
K:d=c
i=e
goto b
L:d=c
i=e
goto b
c:goto av
M:aI=a8
goto N
O:R=0
goto i
P:q=a9
goto Q
R:aK=N
goto S
T:P=aK
goto U
V:r=k
goto W
X:R=0
goto i
Y:aP=l2+6
goto Z
d:T= *_i32(a,uint32(l0)+8)
bh= *_i32(a,uint32(T)+8)
U=int32(*_i16(a,uint32(T)+4))
if U<0{goto aw
}
V=U>>5
ax:if b<V{K=T
aC=U
aD=V
p=b
goto F
}
f=az
goto a
j:if s==0{goto c
}
if s<=1024{goto ay
}
*_i32(a,uint32(l2)+8)=S
bg=l|65504
*_u16(a,uint32(l2)+4)=uint16(bg)
if e&1==0{goto d
}
f=b
goto a
aa:s=bc
goto ab
ac:be=2
*_u16(a,uint32(l2)+4)=uint16(be)
goto ad
ay:bf=l&31|S<<5
*_u16(a,uint32(l2)+4)=uint16(bf)
if e&1==0{goto d
}
f=b
goto a
aw:V=bh
goto ax
ak:bi=int32(*_u8(a,uint32(d)+uint32(_consts[160])))
aR=int32(uint32(bi)>>2)&1
goto al
l:return 0
am:aa=bm
goto an
ap:bn= *_i32(a,uint32(ab)+16)
if aS&2!=0{goto az
}
aU=bn
aA:bo=int32(*_u16(a,uint32(aU+ac)))
j=bo
goto aq
az:aU=ab+6
goto aA
ar:bp=int32(*_u8(a,uint32(j)+uint32(_consts[160])))
aV=int32(uint32(bp)>>2)&1
goto as
at:ai=bq
goto au
ah:ap=bt
goto ai
}
func Fn33202(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aW,h,aX,al,I,J,am,K,L,d,i,j,s,an,b,aY int32
var N,l,aZ,a0,a1,a2,O,t,P,y,ao,n,a3,Q,ap,a4 int32
var R,u,a5,a6,S,a7,T,U,a8,a9,V,W,ba,X,aq,e int32
var ar,as,at,o,Y,bb,bc,au,k,Z,bd,aa,av,be,bf,p int32
var ab,aw,ac,ad,z,bg,f,ax,bh,ay,az,r,bi,ae,af,bj int32
var ag,aA,g,aB,aC,aD,q,A,bk,bl,bm,bn,aE,aF,bo,aG int32
var aH,bp,B,bq,br,C,bs,D,E,v,w,F,bt,ah,aI,bu int32
var aJ,bv,aK,G,aL,aM,aN,aO,aP,x,bw,ai,aj,ak,aQ,aR int32
var bx,aS,by,aT,H,aU,aV,bz,bA,c int32
_,_,_,_=a1,a5,bb,be
aW=m.G0
h=aW-16
m.G0=h
aX= *_i32(a,uint32(l3))
if 0<aX{goto o
}
al=int32(*_u16(a,uint32(l2)+4))
if al&1!=0{goto p
}
I=al&30
q: *_u16(a,uint32(l2)+4)=uint16(I)
J= *_i32(a,uint32(l0)+8)
am= *_i32(a,uint32(J)+8)
K=int32(*_i16(a,uint32(J)+4))
if K<0{goto r
}
L=K>>5
s:if l1<L{goto t
}
f=l1
ax=I
u:bh= *_i32(a,uint32(l2)+8)
ay=base.I32_extend16_s(ax)
if ay<0{goto v
}
az=ay>>5
w:if az<=0{goto x
}
r=0
y:bi= *_i32(a,uint32(l2)+8)
ae=int32(*_i16(a,uint32(l2)+4))
if ae<0{goto z
}
af=ae>>5
A:if uint32(af)<=uint32(r){q=65535
goto b
}
bj= *_i32(a,uint32(l2)+16)
if ae&2!=0{goto B
}
ag=bj
C:aA=ag+r<<1
g=int32(*_u16(a,uint32(aA)))
if g&63488!=55296{q=g
goto b
}
if g&1024==0{goto D
}
if r<=0{q=g
goto b
}
aD=int32(*_u16(a,uint32(aA-2)))
if aD&64512!=55296{q=g
goto b
}
q=g+aD<<10-56613888
b:A=q
E:if A&-2048==55296{goto F
}
if uint32(A-65533)<=2{goto G
}
if uint32(A)<65536{goto H
}
aE=2
I:aF=aE+r
bo= *_i32(a,uint32(l2)+8)
aG=int32(*_i16(a,uint32(l2)+4))
if aG<0{goto J
}
aH=aG>>5
K:if aF<aH{r=aF
goto y
}
c=f
a:m.G0=h+16
return c
o:c=l1
goto a
p:I=2
goto q
d:bs=m.G0
D=bs-16
m.G0=D
E= *_i32(a,uint32(l0)+20)
if E!=0{goto L
}
M:m.G0=D+16
c=C
goto a
i:bq= *_i32(a,uint32(l3))
if 0<bq{c=B
goto a
}
*_i32(a,uint32(l0)+24)=8957758
*_i32(a,uint32(l3))=3
br= *_i32(a,uint32(l0)+20)
if br==0{c=B
goto a
}
C=B
goto d
N: *_i32(a,uint32(l0)+24)=8849207
*_i32(a,uint32(l3))=3
bp= *_i32(a,uint32(l0)+20)
if bp==0{c=j
goto a
}
C=j
goto d
r:L=am
goto s
t:d=l1
i=J
j=L
s=K
an=am
O:b=d+1
if uint32(j)<=uint32(d){k=65535
goto g
}
aY= *_i32(a,uint32(i)+16)
if s&2!=0{goto P
}
N=aY
Q:l=int32(*_u16(a,uint32(N+d<<1)))
if 93<uint32((l-33)&65535){k=l
goto g
}
if 48<=uint32(l){goto R
}
S:if l!=39{z=d
goto h
}
if base.B2i32(j<=b)|base.B2i32(uint32(j)<=uint32(b))!=0{goto j
}
aZ=int32(*_u16(a,uint32(N+b<<1)))
if aZ!=39{goto j
}
a0=39
*_u16(a,uint32(h)+10)=uint16(a0)
a1=Fn35502(m,l2,h+10,0,1)
a=m.M
a2=m.ExcPending
if a2!=0{goto e
}
p=d+2
f:ab= *_i32(a,uint32(l0)+8)
aw= *_i32(a,uint32(ab)+8)
ac=int32(*_i16(a,uint32(ab)+4))
if ac<0{goto T
}
ad=ac>>5
U:if p<ad{d=p
i=ab
j=ad
s=ac
an=aw
goto O
}
z=p
h:bg=int32(*_u16(a,uint32(l2)+4))
f=z
ax=bg
goto u
g:Z=0
if k<Z{aa=Z
goto k
}
if uint32(k)<=255{goto V
}
if 27<uint32(k-8206){aa=Z
goto k
}
aa=base.B2i32(uint32(k-8232)<4294967272)
k:av=aa
W:if av!=0{z=d
goto h
}
*_u16(a,uint32(h)+14)=uint16(k)
be=Fn35502(m,l2,h+14,0,1)
a=m.M
bf=m.ExcPending
if bf!=0{goto e
}
p=b
goto f
P:N=i+6
goto Q
X:if b==j{goto Y
}
a9= *_i32(a,uint32(i)+8)
V=int32(*_i16(a,uint32(i)+4))
if V<0{goto Z
}
W=V>>5
aa:if uint32(W)<=uint32(b){o=65535
goto c
}
ba= *_i32(a,uint32(i)+16)
if V&2!=0{goto ab
}
X=ba
ac:aq=X+b<<1
e=int32(*_u16(a,uint32(aq)))
if e&63488!=55296{o=e
goto c
}
if e&1024==0{goto ad
}
if b<=0{o=e
goto c
}
at=int32(*_u16(a,uint32(aq-2)))
if at&64512!=55296{o=e
goto c
}
o=e+at<<10-56613888
c:Y=o
ae:bb=Fn35532(m,l2,Y)
a=m.M
bc=m.ExcPending
if bc!=0{goto e
}
if uint32(Y)<65536{goto af
}
au=2
ag:p=au+b
goto f
R:switch l-58{case 0,1,2,3,4,5,6,33,35,36,37,38:z=d
goto h
default:case 34:goto X
}
if uint32(l)<123{k=l
goto g
}
goto S
j:if s<0{goto ah
}
O=s>>5
ai:if b==O{B=b
goto i
}
t=b
P=i
y=O
ao=s
aj:n=t+1
if uint32(y)<=uint32(t){R=65535
u=n
goto l
}
a3= *_i32(a,uint32(P)+16)
if ao&2!=0{goto ak
}
Q=a3
al:ap=int32(*_u16(a,uint32(Q+t<<1)))
if ap!=39{R=ap
u=n
goto l
}
if base.B2i32(y<=n)|base.B2i32(uint32(y)<=uint32(n))!=0{p=n
goto f
}
a4=int32(*_u16(a,uint32(Q+n<<1)))
if a4!=39{p=n
goto f
}
R=39
u=t+2
l: *_u16(a,uint32(h)+12)=uint16(R)
a5=Fn35502(m,l2,h+12,0,1)
a=m.M
a6=m.ExcPending
if a6!=0{goto e
}
S= *_i32(a,uint32(l0)+8)
a7= *_i32(a,uint32(S)+8)
T=int32(*_i16(a,uint32(S)+4))
if T<0{goto am
}
U=T>>5
an:if U!=u{t=u
P=S
y=U
ao=T
goto aj
}
B=u
goto i
e:return 0
ah:O=an
goto ai
ak:Q=P+6
goto al
am:U=a7
goto an
Y:a8= *_i32(a,uint32(l3))
if a8<=0{goto N
}
c=j
goto a
Z:W=a9
goto aa
ab:X=i+6
goto ac
ad:ar=d+2
if ar==W{o=e
goto c
}
as=int32(*_u16(a,uint32(X+ar<<1)))
if as&64512!=56320{o=e
goto c
}
Y=e<<10+as-56613888
goto ae
af:au=1
goto ag
V:bd=int32(*_u8(a,uint32(k)+uint32(_consts[160])))
av=int32(uint32(bd)>>2)&1
goto W
T:ad=aw
goto U
v:az=bh
goto w
x:c=f
goto a
z:af=bi
goto A
B:ag=l2+6
goto C
D:aB=r+1
if aB==af{q=g
goto b
}
aC=int32(*_u16(a,uint32(ag+aB<<1)))
if aC&64512!=56320{q=g
goto b
}
A=g<<10+aC-56613888
goto E
F:bk= *_i32(a,uint32(l3))
if 0<bk{goto ao
}
*_i32(a,uint32(l0)+24)=8894809
*_i32(a,uint32(l3))=3
bl= *_i32(a,uint32(l0)+20)
if bl!=0{C=f
goto d
}
c=f
goto a
ao:c=f
goto a
G:bm= *_i32(a,uint32(l3))
if 0<bm{goto ap
}
*_i32(a,uint32(l0)+24)=9285761
*_i32(a,uint32(l3))=3
bn= *_i32(a,uint32(l0)+20)
if bn!=0{C=f
goto d
}
c=f
goto a
ap:c=f
goto a
H:aE=1
goto I
J:aH=bo
goto K
L: *_i32(a,uint32(E))=0
v= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(E)+4)=v
w= *_i32(a,uint32(l0)+8)
if v<16{G=0
goto m
}
F=v-15
bt= *_i32(a,uint32(w)+8)
ah=int32(*_i16(a,uint32(w)+4))
if ah<0{goto aq
}
aI=ah>>5
ar:if uint32(aI)<=uint32(F){G=F
goto m
}
bu= *_i32(a,uint32(w)+16)
if ah&2!=0{goto as
}
aJ=bu
at:bv=int32(*_u16(a,uint32(F<<1+aJ)))
if bv&64512==56320{goto au
}
aK=F
av:G=aK
m:aL=v-G
aM=8
aN=E+aM
Fn35542(m,w,G,aL,aN)
a=m.M
*_i32(a,uint32(D)+12)=aN
aO= *_i32(a,uint32(l0)+20)
aP=0
*_u16(a,uint32(aO+aL<<1+aM))=uint16(aP)
x= *_i32(a,uint32(l0)+8)
bw= *_i32(a,uint32(x)+8)
ai=int32(*_i16(a,uint32(x)+4))
if ai<aP{goto aw
}
aj=ai>>5
ax:ak= *_i32(a,uint32(l0)+36)
aQ=aj-ak
if aQ<16{H=aQ
goto n
}
aR=ak+14
if uint32(aj)<=uint32(aR){H=15
goto n
}
bx= *_i32(a,uint32(x)+16)
if ai&2!=0{goto ay
}
aS=bx
az:by=int32(*_u16(a,uint32(aR<<1+aS)))
if by&64512==55296{goto aA
}
aT=15
aB:H=aT
n:aU=40
aV=aO+aU
Fn35542(m,x,ak,H,aV)
a=m.M
*_i32(a,uint32(D)+8)=aV
bz= *_i32(a,uint32(l0)+20)
bA=0
*_u16(a,uint32(bz+H<<1+aU))=uint16(bA)
goto M
aq:aI=bt
goto ar
as:aJ=w+6
goto at
au:aK=v-14
goto av
aw:aj=bw
goto ax
ay:aS=x+6
goto az
aA:aT=14
goto aB
}
func Fn34536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,as,n,at,au,s,o,t,d,p,g,G,av,aw,H,ax int32
var k,I,J,l,ay,az,q,aA,K,aB,L,N,u,O,P,aC int32
var v,Q,R,aD,S,aE,T,aF,U,V,w,aG,x,e,y,z int32
var aH,aI,c,aJ,aK,W,X,aL,aM,Y,A,aN,Z,aa,B,aO int32
var aP,aQ,ab,aR,aS,f,h,aT,ac,C,i,aU,ad,D,ae,aV int32
var af,aW,aX,ag,ah,aY,aZ,a0,a1,a2,ai,E,a3,r,a4,aj int32
var a5,a6,a7,a8,a9,j,ba,bb,ak,al,am,an,F,ao,ap,aq int32
var ar,bc,bd int32
_,_,_,_,_,_=aZ,a1,a5,a8,ba,bc
b= *_i32(a,uint32(l0)+4)
as=m.G0
n=as-80
m.G0=n
at= *_i32(a,uint32(l5)+8)
au= *_i32(a,uint32(l5)+16)
if at==au{goto l
}
s=Fn34575(m,b,l1,l2)
a=m.M
if s==l1{goto m
}
o= *_i32(a,uint32(l5)+8)
t= *_i32(a,uint32(l5)+16)
if uint32(t)<=uint32(o){f=t
goto a
}
d=t
e:p=d-2
g=int32(*_u16(a,uint32(p)))
if g&63488!=55296{goto n
}
if g&1024!=0{goto o
}
H=0
p:if H==0{goto q
}
k= *_i32(a,uint32(b)+32)
I=d-4
J=int32(*_u16(a,uint32(I)))
if J&64512!=55296{w=k
goto f
}
l=g+J<<10-56613888
ay= *_i32(a,uint32(k)+16)
if ay<=l{goto r
}
q= *_i32(a,uint32(k))
aA=int32(*_u8(a,uint32(k)+22))
if aA!=0{goto s
}
K=2040
t:aB=int32(*_u16(a,uint32(q+l>>14<<1+K)))
L=int32(*_i16(a,uint32(q+int32(uint32(l)>>8)&62+aB<<1)))
N=L&65535
u=int32(uint32(l)>>4)
O=u&31
if 0<=L{goto u
}
v=1
Q=2
R=q+N&32767<<(uint(v)%32)+u&24<<(uint(v)%32)+int32(uint32(O)>>(uint(Q)%32))&6
aD=int32(*_u16(a,uint32(R)))
S=u&7<<(uint(v)%32)
aE=int32(*_u16(a,uint32(R+S)+2))
T=aD<<(uint(S+Q)%32)&196608|aE
v:aF= *_i32(a,uint32(b)+32)
U=aF
V=T+l&15
w:x=l
e=I
y=U
z=V
g:aH=int32(*_u16(a,uint32(b)+4))
if uint32(x)<uint32(aH){f=d
goto a
}
aI= *_i32(a,uint32(y)+4)
c=int32(*_u16(a,uint32(aI+z<<1)))
aJ=int32(*_u16(a,uint32(b)+10))
if uint32(c)<=uint32(aJ){f=d
goto a
}
aK=int32(*_u16(a,uint32(b)+12))
if c==aK|1{f=d
goto a
}
W=int32(*_u16(a,uint32(b)+22))
X=base.B2i32(uint32(W)<=uint32(c))
if X==0{goto x
}
aM=int32(*_u16(a,uint32(b)+30))
if uint32(c)<uint32(aM){goto y
}
if uint32(c)<64513{f=d
goto a
}
if c==65024{f=d
goto a
}
d:aP=int32(*_u16(a,uint32(b)+18))
if uint32(c)<uint32(aP){h=e
goto c
}
if X==0{goto z
}
if uint32(c)<64513{h=e
goto c
}
if c==65024{h=e
goto c
}
if uint32(o)<uint32(e){d=e
goto e
}
f=e
a:h=f
c:aT= *_i32(a,uint32(l5)+16)
ac=aT-h
C=ac>>1
i=Fn35508(m,n+16,h,C)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
ad= *_i32(a,uint32(l5)+16)
D= *_i32(a,uint32(l5)+8)
if ac<ad-D{goto A
}
*_i32(a,uint32(l5)+16)=D
af= *_i32(a,uint32(l5)+4)
aW= *_i32(a,uint32(af)+12)
aX=int32(*_u16(a,uint32(af)+4))
if aX&2!=0{goto B
}
ag=aW
C: *_i32(a,uint32(l5)+20)=ag
ah=D
D: *_i32(a,uint32(l5)+12)=ah
aY=0
*_u8(a,uint32(l5)+24)=uint8(aY)
aZ=Fn35527(m,l4,i)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1=Fn35502(m,i,l1,0,(s-l1)>>1)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
*_i32(a,uint32(n)+12)=l1
ai=int32(*_u16(a,uint32(i)+4))
E=base.I32_extend16_s(ai)
if ai&17!=0{r=0
goto h
}
if E&2!=0{r=i+6
goto h
}
a3= *_i32(a,uint32(i)+16)
r=a3
h:a4= *_i32(a,uint32(i)+8)
if E<0{goto E
}
aj=E>>5
F:a5=Fn34574(m,b,r,r+aj<<1,l5,l6)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
a7= *_i32(a,uint32(l6))
a8=Fn35521(m,i)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
if 0<a7{goto i
}
j=s
j:if l3!=0{goto G
}
if l2!=0{goto H
}
ak=0
al=int32(*_u16(a,uint32(j)))
if al==ak{ap=j
goto I
}
am=j
an=al
J:if an==0{goto K
}
F=am+2
ao=int32(*_u16(a,uint32(F)))
if ao!=ak{am=F
an=ao
goto J
}
ap=F
I:aq=ap
L:ar=aq
M:bc=Fn34550(m,l5,j,ar,l6)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
i:m.G0=n+80
return
l:j=l1
goto j
m:j=l1
goto j
n:G= *_i32(a,uint32(b)+32)
av= *_i32(a,uint32(G))
aw=int32(*_u16(a,uint32(av+int32(uint32(g)>>5)&2046)))
x=g
e=p
y=G
z=aw+g&63
goto g
f:aG= *_i32(a,uint32(w)+12)
x=g
e=p
y=w
z=aG-1
goto g
o:H=base.B2i32(p!=o)
goto p
q:ax= *_i32(a,uint32(b)+32)
w=ax
goto f
r:az= *_i32(a,uint32(k)+12)
U=k
V=az-2
goto w
s:K=128
goto t
u:P=1
aC=int32(*_u16(a,uint32(q+O<<(uint(P)%32)+N<<(uint(P)%32))))
T=aC
goto v
k:aN= *_i32(a,uint32(b)+36)
if uint32(c)<uint32(A&65535){goto N
}
Z=c+W-A
O:aa=aN+Z&65534
B=int32(*_u16(a,uint32(aa)))
if 511<uint32(B){goto d
}
if uint32(B)<256{f=d
goto a
}
if B&128==0{f=d
goto a
}
aO=int32(*_u16(a,uint32(aa-2)))
if uint32(aO)<256{f=d
goto a
}
goto d
x:aL=int32(*_u16(a,uint32(b)+26))
A=aL
goto k
y:Y=int32(*_u16(a,uint32(b)+26))
if uint32(Y)<=uint32(c){A=Y
goto k
}
if 3<=uint32(c&6){goto d
}
f=d
goto a
N:Z=c
goto O
z:aQ= *_i32(a,uint32(b)+36)
ab=aQ+c&65534
aR=int32(*_u8(a,uint32(ab)))
if aR&128==0{h=e
goto c
}
aS=int32(*_u16(a,uint32(ab-2)))
if uint32(aS)<256{h=e
goto c
}
if uint32(o)<uint32(e){d=e
goto e
}
f=e
goto a
b:return
A:ae=ad-C<<1
*_i32(a,uint32(l5)+16)=ae
aV= *_i32(a,uint32(l5)+20)
*_i32(a,uint32(l5)+20)=aV+C
ah=ae
goto D
B:ag=29
goto C
E:aj=a4
goto F
G:ba=Fn34574(m,b,j,l2,l5,l6)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
goto i
H:ar=l2
goto M
K:aq=0
goto L
}
func Fn34968(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,U,f,V,B,l,g,W,X,C,D,Y,E,F,Z,h int32
var s,t,u,aa,v,j,n,ab,ac,ad,G,ae,af,w,H,ag int32
var ah,ai,aj,x,ak,I,b,o,c,al,y,am,e,d,p,an int32
var J,q,r,ao,ap,aq,ar,K,as,at,z,L,au,N,O,av int32
var aw,P,Q,R,S,ax,T,A,ay,az,aA,aB,k int32
_,_,_=ai,ay,aA
i=0
U=m.G0
f=U-16
m.G0=f
V= *_i32(a,uint32(l1))
if i<V{k=i
goto b
}
B= *_i32(a,uint32(l0)+4)
if B!=0{x=B
goto e
}
l= *_i32(a,uint32(l0)+96)
g= *_i32(a,uint32(l)+4)
if g==0{k=i
goto b
}
if g<=0{goto p
}
X= *_i32(a,uint32(l)+16)
C= *_i32(a,uint32(X+g<<2-4))
D= *_i32(a,uint32(l0))
if g==1{h=C
s=i
t= -1
u=D
goto f
}
Y= *_i32(a,uint32(l)+16)
E=2
F=g-E
Z= *_i32(a,uint32(Y+F<<(uint(E)%32)))
h=C
s=Z
t=F
u=D
f:Fn35898(m,l,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
v=l0+24
j=int32(*_i16(a,uint32(l0)+28))
n=h&65535
if n!=0{goto g
}
if j&1==0{goto g
}
ab=int32(*_u8(a,uint32(v)+4))
if ab&1!=0{goto q
}
c:w=s<<1+u
if 131072<=uint32(h){goto r
}
ah=int32(*_u16(a,uint32(w)))
*_u16(a,uint32(f)+14)=uint16(ah)
ai=Fn35502(m,v,f+14,0,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
x=w+2
e:ak= *_i32(a,uint32(l0)+12)
if ak<0{goto s
}
*_i32(a,uint32(l0)+92)= -1
*_i32(a,uint32(l0)+4)=0
d:k=1
b:m.G0=f+16
return k
p:W= *_i32(a,uint32(l0))
h=0
s=i
t=g-2
u=W
goto f
a:return 0
g:ad= *_i32(a,uint32(l0)+32)
if j<0{goto t
}
G=j>>5
u:if uint32(G)<=uint32(n){goto c
}
if uint32(n)<=1023{goto v
}
*_i32(a,uint32(l0)+32)=n
af=j|65504
*_u16(a,uint32(l0)+28)=uint16(af)
goto c
q:ac=2
*_u16(a,uint32(v)+4)=uint16(ac)
goto c
t:G=ad
goto u
v:ae=j&31|h<<5
*_u16(a,uint32(l0)+28)=uint16(ae)
goto c
r:H=Fn34969(m,l0,w,int32(uint32(h)>>16),l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if H!=0{x=H
goto e
}
goto d
s:I=l0+24
b=x
h:o=b+2
c=int32(*_u16(a,uint32(b)))
if 64<=uint32(c){goto w
}
e=c
d=o
x:p= *_i32(a,uint32(l0)+88)
if p<=0{goto y
}
an= *_i32(a,uint32(l0)+32)
J=int32(*_i16(a,uint32(l0)+28))
if J<0{goto z
}
q=J>>5
A:if p!=q{goto B
}
*_i32(a,uint32(l0)+92)= -1
*_i32(a,uint32(l0)+4)=0
goto d
C:aA=Fn35502(m,I,d,0,p-q)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(f)+4)=d
*_i32(a,uint32(l0)+92)= -1
*_i32(a,uint32(l0)+4)=0
goto d
i:ay=Fn35502(m,I,d,0,A)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(f)+8)=d
b=d+A<<1
goto h
D:T=e-47
if p<q+T{goto C
}
A=T
goto i
j:if e!=0{goto E
}
aw=int32(*_u16(a,uint32(d)))
P=aw
Q=d+2
F:R=1
S=Fn34969(m,l0,Q,P+R,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if S!=0{b=S
goto h
}
k=R
goto b
B:if 48<=uint32(e){goto D
}
goto j
y:if uint32(e)<48{goto j
}
A=e-47
goto i
G:if base.I32_extend16_s(c)<0{goto H
}
if uint32(c)<=16447{z=int32(uint32(c)>>6)-1
goto k
}
if 32703<uint32(c){goto I
}
ap=int32(*_u16(a,uint32(o)))
z=ap|c<<10&33488896-16842752
k: *_i32(a,uint32(l0)+92)=z
L= *_i32(a,uint32(l0)+88)
if L<=0{goto l
}
au= *_i32(a,uint32(l0)+32)
N=int32(*_i16(a,uint32(l0)+28))
if N<0{goto J
}
O=N>>5
K:if O!=L{goto l
}
m: *_i32(a,uint32(l0)+4)=0
goto d
w:al=int32(*_u8(a,uint32(l0)+20))
if al==0{goto G
}
if uint32(c)<16448{y=o
goto n
}
if uint32(c)<=32703{goto L
}
y=b+6
n:am=0
*_u8(a,uint32(l0)+20)=uint8(am)
e=c&63
d=y
goto x
L:y=b+4
goto n
z:q=an
goto A
l:av=1
*_u8(a,uint32(l0)+20)=uint8(av)
*_i32(a,uint32(l0)+4)=b
k=1
goto b
I:as=int32(*_u16(a,uint32(b)+4))
at=int32(*_u16(a,uint32(b)+2))
z=as|at<<16
goto k
o: *_i32(a,uint32(l0)+92)=K
goto m
M:aq=int32(*_u16(a,uint32(b)+4))
ar=int32(*_u16(a,uint32(b)+2))
K=aq|ar<<16
goto o
H:r=c&32767
if uint32(r)<16384{K=r
goto o
}
if r==32767{goto M
}
ao=int32(*_u16(a,uint32(o)))
*_i32(a,uint32(l0)+92)=ao|r<<16-1073741824
goto m
J:O=au
goto K
E:P=e
Q=d
goto F
}
func Fn35509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ac,e,j,ad,y,b,ae,af,ag,z,ah,A,ai,B,aj,C int32
var ak,D,E,F,al,am,an,p,q,k,f,r,ao,G,l,H int32
var I,ap,J,K,L,aq,ar,as,at,n,c,N,s,au,O,t int32
var av,P,u,aw,Q,v,g,d,ax,R,w,h,S,ay,T,az int32
var x,U,aA,aB,o,V,W,aC,X,Y,Z,aa,ab,aD,aE,aF int32
var i int32
ac=m.G0
e=ac+ -64
m.G0=e
j=int32(*_u16(a,uint32(l0)+4))
if j&17!=0{i=0
goto b
}
ad= *_i32(a,uint32(l0)+12)
if j&2!=0{goto o
}
y=ad
p:if l1== -1{goto q
}
b=l1
r:if l5!=0{goto c
}
if j&8!=0{goto c
}
if j&4!=0{goto s
}
z=j
t:ah= *_i32(a,uint32(l0)+12)
if z&2!=0{goto u
}
A=ah
v:if b<=A{i=1
goto b
}
c:if l2<0{goto w
}
if uint32(l2)<30{goto h
}
B=29
if B<b{goto h
}
aj=int32(*_u16(a,uint32(l0)+4))
k=B
f=aj
x:r=0
ao= *_i32(a,uint32(l0)+8)
G=base.I32_extend16_s(f)
if G<r{goto y
}
l=G>>5
z:H=f&2
if H==0{goto A
}
if l3==0{n=r
goto d
}
if k<30{n=r
goto d
}
if l<=0{c=e
goto e
}
I=l<<1
if I==0{c=e
goto e
}
base.MemoryCopy(m,e,l0+6,I)
c=e
e:N=(k<<1+20)& -16
s=Fn34278(m,N)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if s!=0{goto B
}
av=1
*_u16(a,uint32(l0)+4)=uint16(av)
*_i64(a,uint32(l0)+12)=0
if k<=b{goto i
}
if b<30{g=c
d=2
goto f
}
P=(b<<1+20)& -16
u=Fn34278(m,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if u==0{goto C
}
Q=1
*_i32(a,uint32(u))=Q
v=4
*_i32(a,uint32(l0)+16)=u+v
*_i32(a,uint32(l0)+12)=int32(uint32(P-v)>>(uint(Q)%32))
g=c
d=v
f: *_u16(a,uint32(l0)+4)=uint16(d)
if l3!=0{goto D
}
*_u16(a,uint32(l0)+4)=uint16(d)
j:if f&4==0{goto g
}
o=g-4
V= *_i32(a,uint32(o))
W=1
*_i32(a,uint32(o))=V-W
if V!=W{goto g
}
if l4!=0{goto E
}
Fn34280(m,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g:i=1
b:m.G0=e- -64
return i
o:y=29
goto p
q:b=y
goto r
s:ae= *_i32(a,uint32(l0)+16)
af= *_i32(a,uint32(ae-4))
if 1<af{goto c
}
ag=int32(*_u16(a,uint32(l0)+4))
z=ag
goto t
u:A=29
goto v
E: *_i32(a,uint32(l4))=o
goto g
i:X=0
if H==X{goto F
}
Y=X
G: *_u16(a,uint32(l0)+4)=uint16(f)
if f&4==0{goto k
}
Z=Y-4
aa= *_i32(a,uint32(Z))
ab=1
*_i32(a,uint32(Z))=aa-ab
if aa!=ab{goto k
}
aD= *_i32(a,uint32(l0)+16)
Fn34280(m,aD-4)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
k:aF=1
*_u16(a,uint32(l0)+4)=uint16(aF)
*_i64(a,uint32(l0)+12)=0
i=0
goto b
C: *_i64(a,uint32(l0)+12)=0
goto i
d:if 30<=k{c=n
goto e
}
g=n
d=2
goto f
A:at= *_i32(a,uint32(l0)+16)
n=at
goto d
H:if q&4==0{goto l
}
ap= *_i32(a,uint32(l0)+16)
J=ap-4
K= *_i32(a,uint32(J))
L=1
*_i32(a,uint32(J))=K-L
if K!=L{goto l
}
aq= *_i32(a,uint32(l0)+16)
Fn34280(m,aq-4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l:as=1
*_u16(a,uint32(l0)+4)=uint16(as)
*_i64(a,uint32(l0)+12)=0
i=0
goto b
m:if 2147483638<=p{goto H
}
k=p
f=q
goto x
w:ai=int32(*_u16(a,uint32(l0)+4))
p=b
q=ai
goto m
h:C=int32(*_u16(a,uint32(l0)+4))
if b<=l2{p=l2
q=C
goto m
}
if C&4==0{goto n
}
ak= *_i32(a,uint32(l0)+16)
D=ak-4
E= *_i32(a,uint32(D))
F=1
*_i32(a,uint32(D))=E-F
if E!=F{goto n
}
al= *_i32(a,uint32(l0)+16)
Fn34280(m,al-4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
n:an=1
*_u16(a,uint32(l0)+4)=uint16(an)
*_i64(a,uint32(l0)+12)=0
i=0
goto b
a:return 0
y:l=ao
goto z
B:O=1
*_i32(a,uint32(s))=O
t=4
*_i32(a,uint32(l0)+16)=s+t
*_i32(a,uint32(l0)+12)=int32(uint32(N-t)>>(uint(O)%32))
g=c
d=t
goto f
D:ax= *_i32(a,uint32(l0)+12)
R=d&2
if R!=0{goto I
}
w=ax
J:if w<l{goto K
}
h=l
L:if g!=0{goto M
}
x=d
N:if 1023<h{goto O
}
U=x
P:aA=U&31|h<<5
*_u16(a,uint32(l0)+4)=uint16(aA)
goto j
I:w=29
goto J
K:h=w
goto L
O: *_i32(a,uint32(l0)+8)=h
aB=x|65504
*_u16(a,uint32(l0)+4)=uint16(aB)
goto j
M:if h<=0{U=d
goto P
}
S=h<<1
if S!=0{goto Q
}
R:az=int32(*_u16(a,uint32(l0)+4))
x=az
goto N
Q:ay= *_i32(a,uint32(l0)+16)
if R!=0{goto S
}
T=ay
T:base.MemoryCopy(m,T,g,S)
goto R
S:T=l0+6
goto T
F: *_i32(a,uint32(l0)+16)=c
Y=c
goto G
}
func Fn36009(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,b,c,G,H,I,J,K,L,g,s,t,N,O,P,Q int32
var u,R,e,S,T,v,U,V,W,X,l,h,Y,Z,aa,i int32
var j,w,ab,ac,ad,n,ae,af,ag,ah,ai,aj,o,p,x,ak int32
var y,al,z,A,am,an,q,ao,ap,k,aq,ar,as,r,at,f int32
var au,av,aw,ax,ay,az,aA,aB,B,aC,C,aD,aE,aF,aG,D int32
var E,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,d int32
_,_,_=J,ac,ah
F=m.G0
b=F-304
m.G0=b
c= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+44)=0
G= *(*int32)(unsafe.Add(a,_consts[161]))
H=Fn36101(m,c,3,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto k
}
L= *_i32(a,uint32(l0))
g= *_i32(a,uint32(L)+212)
if g!=0{goto l
}
s=0
*_u8(a,uint32(b)+48)=uint8(s)
t=Fn36008(m,27933216,s,b+48)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if t==0{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[162]))
if O==0{goto d
}
*_i32(a,uint32(b)+32)=b+48
Fn36001(m,-1,9801890,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d:if t<0{goto m
}
Q= *(*int32)(unsafe.Add(a,_consts[163]))
u=Q
n:R= *(*int32)(unsafe.Add(a,_consts[164]))
e=m.T0[R].(func(*base.Module,int32,int32)int32)(m,u,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if e==0{goto o
}
*_i32(a,uint32(b)+44)=e
Fn36104(m,c,27933680,20,9155339)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[161]))
Fn36104(m,c,W,20,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l= *_i32(a,uint32(l0))
if g!=0{i=g
j=l
goto e
}
h= *(*int32)(unsafe.Add(a,_consts[163]))
*_i32(a,uint32(l)+212)=h
if h==0{goto p
}
Y= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[Y].(func(*base.Module,int32))(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0))
i=h
j=aa
e:w= *_i32(a,uint32(j)+216)
if w!=0{goto q
}
r:n= *(*int32)(unsafe.Add(a,_consts[166]))
if n==0{goto f
}
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+216)
if n==af{goto f
}
ag= *(*int32)(unsafe.Add(a,_consts[167]))
ah=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,i,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f: *_i32(a,uint32(l1)+32)=4
s:aj= *_i32(a,uint32(b)+44)
o=l2
t:p=int32(*_u8(a,uint32(o)))
switch p-46{case 0:goto g
case 1,2,3,4,5,6,7,8,9,10,11:goto u
case 12:goto h
default:}
if p==0{goto h
}
u:if uint32((p-48)&255)<=9{goto g
}
x=l2
v:ak= *(*int32)(unsafe.Add(a,_consts[168]))
y=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l0,aj,x)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if y!=0{f=y
goto i
}
z= *_i32(a,uint32(b)+44)
A= *_i32(a,uint32(l0))
am= *_i32(a,uint32(A)+304)
switch am{case 0,3:k=A
goto w
default:}
an= *(*int32)(unsafe.Add(a,_consts[169]))
q=m.T0[an].(func(*base.Module,int32,int32,int32)int32)(m,l0,z,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l0)+4)=q
if q!=0{f=q
goto i
}
ap= *_i32(a,uint32(l0))
k=ap
w:aq= *_i32(a,uint32(k)+328)
if aq==0{goto c
}
ar= *_i32(a,uint32(k)+320)
as= *(*int32)(unsafe.Add(a,_consts[170]))
r=m.T0[as].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,z,ar,k+324)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+4)=r
if r==0{goto c
}
f=r
i:if 0<=f{goto c
}
au=int32(*_u8(a,uint32(c)+20))
av=au&252
*_u8(a,uint32(c)+20)=uint8(av)
aw= *_i32(a,uint32(b)+44)
ax= *(*int32)(unsafe.Add(a,_consts[171]))
ay=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,c,aw,f)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{d=1
goto b
}
aA= *_i32(a,uint32(b)+44)
aB= *(*int32)(unsafe.Add(a,_consts[172]))
B=m.T0[aB].(func(*base.Module,int32,int32,int32,int32)int32)(m,aA,f,b+48,256)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if B!=0{goto x
}
y:aG= *(*int32)(unsafe.Add(a,_consts[162]))
if aG!=0{goto z
}
A:aI= *(*int32)(unsafe.Add(a,_consts[161]))
Fn36105(m,c,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn36105(m,c,27933680)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l1)+32)=3
d= -1
b:m.G0=b+304
return d
m:d= -1
goto b
a:return 0
k:J=Fn36101(m,c,7,b+44)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto s
l:u=g
goto n
o:T= *(*int32)(unsafe.Add(a,_consts[162]))
if T==0{goto B
}
v= -1
Fn36001(m,v,9812093,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=v
goto b
B:d= -1
goto b
p:i=0
j=l
goto e
q:ab= *_i32(a,uint32(j)+220)
ac=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,i,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto r
c:aL=int32(*(*uint8)(unsafe.Add(a,_consts[162])))
if aL&8!=0{goto C
}
j: *_i32(a,uint32(l1)+32)=3
d=0
goto b
D:x=0
goto v
h:goto D
g:o=o+1
goto t
x:C= *_i32(a,uint32(l0)+8)
if C!=0{goto E
}
F:aE=Fn36095(m,B)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+8)=aE
goto y
E:Fn36083(m,C,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto F
z:D= *_i32(a,uint32(l0)+8)
if D!=0{goto G
}
E=9844351
H: *_i32(a,uint32(b)+16)=E
Fn36001(m,-1,9801914,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto A
G:E=D
goto H
C:aM= *_i32(a,uint32(b)+44)
aN= *(*int32)(unsafe.Add(a,_consts[173]))
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,aM)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+44)
aR= *(*int32)(unsafe.Add(a,_consts[174]))
aS=m.T0[aR].(func(*base.Module,int32)int32)(m,aQ)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b)+4)=aS
*_i32(a,uint32(b))=aO
Fn36001(m,8,9733060,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto j
goto j
}
func Fn36167(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var T,bC,bD,bE,g,w,bF,i,bG,bH,bI,aK,bJ,bK,bL,bM int32
var bN,aL,bO,bP,bQ,bR,o,C,bS,U,aM,q,bT,V,D,bU int32
var bV,bW,bX,bY,aN,W,bZ,E,X,h,b0,aO,aP,Y,aQ,x int32
var b1,b2,b3,b4,b5,aR,b6,aS,b7,b8,b9,ca,cb,aT,cc,cd int32
var ce,aU,cf,k,cg,Z,b,ch,aV,y,e,ci,r,l,F,aW int32
var aX,aY,aZ,cj,z,ck,a0,cl,cm,aa,a1,cn,G,a2,co,cp int32
var ab,cq,cr,cs,ct,cu,ac,ad,a3,H,a4,ae,I,a5,af,cv int32
var ag,ah,a6,ai,aj,ak,s,cw,a7,a8,cx,a9,A,f,cy,t int32
var n,J,ba,bb,bc,bd,cz,B,cA,be,cB,cC,al,bf,cD,K int32
var bg,cE,cF,am,bh,bi,cG,an,L,bj,cH,bk,bl,cI,ao,bm int32
var d,cJ,cK,cL,cM,cN,ap,aq,bn,N,bo,ar,O,bp,as,cO int32
var at,au,bq,av,aw,ax,u,cP,br,P,ay,bs,az,cQ,cR,cS int32
var bt,j,cT,bu,cU,Q,bv,cV,c,aA,p,cW,cX,bw,cY,cZ int32
var c0,c1,c2,aB,aC,bx,R,by,aD,S,bz,aE,c3,aF,aG,bA int32
var aH,aI,aJ,v,c4,c5,bB int32
_,_,_=bO,b5,cc
T=0
bC=m.G0
bD=m.G4
if bC-bD<65536{goto y
}
bE=m.G0
g=bE-32
m.G0=g
w= *_i32(a,uint32(l3)+4)
bF= *_i32(a,uint32(l3))
i= *_i32(a,uint32(bF)+8)
if l2==1{goto z
}
bP=Fn36203(m,i,l0,w)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto h
}
if bP==0{goto d
}
bR=int32(*_u8(a,uint32(w)+12))
if bR&1!=0{goto d
}
if l2<=0{P=T
goto q
}
o=T
C=T
A:bS= *_i32(a,uint32(i)+76)
U=bS&2
if U==0{goto r
}
aM=2
q=l1+C<<(uint(aM)%32)
bT=Fn36264(m,q,aM)
a=m.M
V=255
D=1
bU=int32(*_u16(a,uint32(bT&V<<(uint(D)%32))+uint32(_consts[175])))
bV=Fn36264(m,q,D)
a=m.M
bW=int32(*_u16(a,uint32(bV&V<<(uint(D)%32))+uint32(_consts[176])))
bX=Fn36264(m,q,0)
a=m.M
bY=int32(*_u16(a,uint32(bX&V<<(uint(D)%32))+uint32(_consts[176])))
aN=bU+bW+bY
if 1846<uint32(aN){E= -1
goto s
}
W=int32(*_i16(a,uint32(aN<<1)+uint32(_consts[177])))
if 0<=W{goto B
}
C:E= -1
s:if E<0{goto r
}
X=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
h=Fn38022(m,X)
a=m.M
if h==0{goto j
}
b0=int32(*_u8(a,uint32(h-4)))
if b0&3==0{goto j
}
if X==0{goto j
}
base.MemoryFill(m,h,int32(0),X)
j:if h==0{goto i
}
*_i32(a,uint32(h))=1
aO=E<<2
aP= *_i32(a,uint32(aO)+uint32(_consts[178]))
if 0<aP{goto D
}
E:b7= *_i32(a,uint32(i)+12)
if b7<=1{goto F
}
G:aT= *_i32(a,uint32(q))
cc=Fn36144(m,h+48,aT,aT)
a=m.M
an=h
t: *_i32(a,uint32(g+12+o<<2))=an
L=o+1
H:bj=C+1
if bj!=l2{o=L
C=bj
goto A
}
if L!=1{P=L
goto q
}
cH= *_i32(a,uint32(g)+12)
c=cH
I:aA=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
p=Fn38022(m,aA)
a=m.M
if p==0{goto k
}
cW=int32(*_u8(a,uint32(p-4)))
if cW&3==0{goto k
}
if aA==0{goto k
}
base.MemoryFill(m,p,int32(0),aA)
k:if p!=0{goto J
}
cX= *_i32(a,uint32(l3)+12)
bw=0
*_i32(a,uint32(cX))=bw
if c==bw{goto l
}
cY=m.G0
cZ=m.G4
if cY-cZ<65536{goto K
}
c0=m.G0
m.G0=c0-32
if c==0{goto a
}
c1= *_i32(a,uint32(c))
switch c1{case 0:goto L
case 1:goto M
default:case 3:goto N
case 4:goto O
case 5:goto P
case 6:goto Q
case 7,8:goto R
}
a:c4=m.G0
m.G0=c4+32
Fn38023(m,c)
a=m.M
l:bB= -5
S:m.G0=g+32
return bB
y:base.Wasm_trap_unreachable()
for{}
d:bB=0
goto S
J: *_i32(a,uint32(p)+12)=c
*_i32(a,uint32(p))=8
c5= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(l3)+12)=p+16
*_i32(a,uint32(c5))=p
goto d
q:ay=7
bs=g+12
az=0
cQ=m.G0
cR=m.G4
if cQ-cR<65536{goto T
}
cS=m.G0
m.G0=cS-32
if P<=0{Q=az
goto m
}
bt=1
j=Fn38024(m,bt,56)
a=m.M
if P==bt{goto U
}
if j==0{Q=az
goto m
}
bu=Fn36165(m,ay,P-1,g+16)
a=m.M
if bu==0{goto V
}
*_i32(a,uint32(j))=ay
*_i32(a,uint32(j)+16)=bu
cU= *_i32(a,uint32(bs))
*_i32(a,uint32(j)+12)=cU
W:Q=j
m:bv=Q
X:cV=m.G0
m.G0=cV+32
c=bv
goto I
i:if o<=0{goto l
}
ao=g+12
bm=o
Y:d= *_i32(a,uint32(ao))
if d!=0{goto Z
}
aa:br=bm-1
if br!=0{ao=ao+4
bm=br
goto Y
}
goto l
ab:bk= *_i32(a,uint32(l1))
bl=w+int32(uint32(bk)>>3)&536870908
cI= *_i32(a,uint32(bl)+16)
*_i32(a,uint32(bl)+16)=int32(int64(cI)|int64(int32(1)<<(uint(bk)%32)))
goto d
z:bG=Fn36203(m,i,l0,w)
a=m.M
bH=m.ExcPending
if bH!=0{goto h
}
bI= *_i32(a,uint32(w)+12)
aK=bI&1
if bG!=0{goto ac
}
if aK==0{goto d
}
ad:bJ= *_i32(a,uint32(i)+12)
if bJ<=1{goto ae
}
af:aL= *_i32(a,uint32(l1))
bO=Fn36144(m,w+48,aL,aL)
a=m.M
goto d
h:return 0
ac:if aK==0{goto ad
}
goto d
ae:bK= *_i32(a,uint32(l1))
bL= *_i32(a,uint32(i)+24)
bM=m.T0[bL].(func(*base.Module,int32)int32)(m,bK)
a=m.M
bN=m.ExcPending
if bN!=0{goto h
}
if bM==1{goto ab
}
goto af
ag:bh= *_i32(a,uint32(q))
bi=h+int32(uint32(bh)>>3)&536870908
cG= *_i32(a,uint32(bi)+16)
*_i32(a,uint32(bi)+16)=int32(int64(cG)|int64(int32(1)<<(uint(bh)%32)))
an=h
goto t
r:cd= *_i32(a,uint32(l1+C<<2))
ce= *_i32(a,uint32(i)+28)
aU=m.T0[ce].(func(*base.Module,int32,int32)int32)(m,cd,g+25)
a=m.M
cf=m.ExcPending
if cf!=0{goto h
}
if o!=0{goto ah
}
ai:Z=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
b=Fn38022(m,Z)
a=m.M
if b==0{goto n
}
ch=int32(*_u8(a,uint32(b-4)))
if ch&3==0{goto n
}
if Z==0{goto n
}
base.MemoryFill(m,b,int32(0),Z)
n:if b==0{goto i
}
aV=b+24
*_i32(a,uint32(b)+16)=aV
*_i32(a,uint32(b)+12)=aV
y=g+25
e=y+aU-y
if 0<e{goto aj
}
ak:ab=0
u:if ab!=0{goto al
}
if U!=0{goto am
}
a7=4
an:a8=b+a7
cx= *_i32(a,uint32(a8))
if U!=0{goto ao
}
a9=2097152
ap: *_i32(a,uint32(a8))=cx|a9
an=b
goto t
B:bZ=Fn36263(m,q,W<<2+27934112,1)
a=m.M
if bZ==0{E=W
goto s
}
goto C
D:Y=aO+27934120
aQ=aP
aq:x= *_i32(a,uint32(Y))
b1= *_i32(a,uint32(i)+12)
if b1<=1{goto ar
}
as:b5=Fn36144(m,h+48,x,x)
a=m.M
at:aS=aQ-1
if aS!=0{Y=Y+4
aQ=aS
goto aq
}
goto E
au:aR=h+16+int32(uint32(x)>>3)&536870908
b6= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=int32(int64(b6)|int64(int32(1)<<(uint(x)%32)))
goto at
ar:b2= *_i32(a,uint32(i)+24)
b3=m.T0[b2].(func(*base.Module,int32)int32)(m,x)
a=m.M
b4=m.ExcPending
if b4!=0{goto h
}
if b3==1{goto au
}
goto as
F:b8= *_i32(a,uint32(q))
b9= *_i32(a,uint32(i)+24)
ca=m.T0[b9].(func(*base.Module,int32)int32)(m,b8)
a=m.M
cb=m.ExcPending
if cb!=0{goto h
}
if ca==1{goto ag
}
goto G
av:A=g+25
f=A+aU-A
if 0<f{goto aw
}
ax:am=0
v:if am<0{goto i
}
L=o
goto H
ah:k= *_i32(a,uint32(o<<2+g+8))
cg= *_i32(a,uint32(k))
if cg==0{goto av
}
goto ai
aj:ci= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(b)+12)
l=ci-r
F=l+e
aW= *_i32(a,uint32(b)+48)
aX=0
if base.B2i32(F<24)&base.B2i32(aW<=aX)==aX{goto ay
}
a1=r+l
if e!=0{goto az
}
aA:cn=0
*_u8(a,uint32(e+a1))=uint8(cn)
w:cp= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+16)=cp+l+e
goto ak
o:a2=G+l
if e!=0{goto aB
}
aC:co=0
*_u8(a,uint32(e+a2))=uint8(co)
*_i32(a,uint32(b)+48)=aY
*_i32(a,uint32(b)+12)=G
goto w
ay:aY=F+16
if aY<=aW{goto aD
}
if b+24==r{goto aE
}
a0=F+17
if r!=0{goto aF
}
cm=Fn38022(m,a0)
a=m.M
aa=cm
aG:if aa!=0{G=aa
goto o
}
ab= -5
goto u
aD:aZ=r+l
if e!=0{goto aH
}
aI:cj=0
*_u8(a,uint32(e+aZ))=uint8(cj)
goto w
aH:base.MemoryCopy(m,aZ,y,e)
goto aI
aE:z=Fn38022(m,F+17)
a=m.M
if z==0{goto aJ
}
if l<=0{G=z
goto o
}
if l!=0{goto aK
}
aL:ck=0
*_u8(a,uint32(z+l))=uint8(ck)
G=z
goto o
aJ:ab= -5
goto u
aK:base.MemoryCopy(m,z,r,l)
goto aL
aF:cl=Fn38025(m,r,a0)
a=m.M
aa=cl
goto aG
az:base.MemoryCopy(m,a1,y,e)
goto aA
aB:base.MemoryCopy(m,a2,y,e)
goto aC
al:cq=m.G0
cr=m.G4
if cq-cr<65536{goto aM
}
cs=m.G0
m.G0=cs-32
if b==0{goto b
}
ct= *_i32(a,uint32(b))
switch ct{case 0:goto aN
case 1:goto aO
default:case 3:goto aP
case 4:goto aQ
case 5:goto aR
case 6:goto aS
case 7,8:goto aT
}
b:cw=m.G0
m.G0=cw+32
Fn38023(m,b)
a=m.M
goto i
aM:base.Wasm_trap_unreachable()
for{}
e:Fn38023(m,s)
a=m.M
goto b
aS:aj= *_i32(a,uint32(b)+12)
if aj!=0{goto aU
}
aV:ak= *_i32(a,uint32(b)+32)
if ak==0{goto b
}
Fn36136(m,ak)
a=m.M
s=ak
goto e
aQ:ai= *_i32(a,uint32(b)+12)
if ai==0{goto b
}
Fn36136(m,ai)
a=m.M
s=ai
goto e
aP:a6= *_i32(a,uint32(b)+40)
if a6==0{goto b
}
s=a6
goto e
aR:af= *_i32(a,uint32(b)+12)
if af!=0{goto aW
}
aX:cv= *_i32(a,uint32(b)+16)
if cv!=3{goto b
}
ag= *_i32(a,uint32(b)+20)
if ag!=0{goto aY
}
aZ:ah= *_i32(a,uint32(b)+24)
if ah==0{goto b
}
Fn36136(m,ah)
a=m.M
s=ah
goto e
aO:I= *_i32(a,uint32(b)+48)
if I==0{goto b
}
a5= *_i32(a,uint32(I))
if a5==0{s=I
goto e
}
Fn38023(m,a5)
a=m.M
s=I
goto e
aT:ad= *_i32(a,uint32(b)+12)
if ad!=0{goto a0
}
a1:a3= *_i32(a,uint32(b)+16)
if a3==0{goto b
}
H=a3
a2:a4= *_i32(a,uint32(H)+16)
ae= *_i32(a,uint32(H)+12)
if ae!=0{goto a3
}
a4:Fn38023(m,H)
a=m.M
if a4!=0{H=a4
goto a2
}
goto b
aN:cu= *_i32(a,uint32(b)+48)
if cu==0{goto b
}
ac= *_i32(a,uint32(b)+12)
if ac==0{goto b
}
if ac!=b+24{s=ac
goto e
}
goto b
a0:Fn36136(m,ad)
a=m.M
Fn38023(m,ad)
a=m.M
goto a1
a3:Fn36136(m,ae)
a=m.M
Fn38023(m,ae)
a=m.M
goto a4
aW:Fn36136(m,af)
a=m.M
Fn38023(m,af)
a=m.M
goto aX
aY:Fn36136(m,ag)
a=m.M
Fn38023(m,ag)
a=m.M
goto aZ
aU:Fn36136(m,aj)
a=m.M
Fn38023(m,aj)
a=m.M
goto aV
am:a7=20
goto an
ao:a9=2
goto ap
aw:cy= *_i32(a,uint32(k)+16)
t= *_i32(a,uint32(k)+12)
n=cy-t
J=n+f
ba= *_i32(a,uint32(k)+48)
bb=0
if base.B2i32(J<24)&base.B2i32(ba<=bb)==bb{goto a5
}
bf=t+n
if f!=0{goto a6
}
a7:cD=0
*_u8(a,uint32(f+bf))=uint8(cD)
x:cF= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+16)=cF+n+f
goto ax
p:bg=K+n
if f!=0{goto a8
}
a9:cE=0
*_u8(a,uint32(f+bg))=uint8(cE)
*_i32(a,uint32(k)+48)=bc
*_i32(a,uint32(k)+12)=K
goto x
a5:bc=J+16
if bc<=ba{goto ba
}
if k+24==t{goto bb
}
be=J+17
if t!=0{goto bc
}
cC=Fn38022(m,be)
a=m.M
al=cC
bd:if al!=0{K=al
goto p
}
am= -5
goto v
ba:bd=t+n
if f!=0{goto be
}
bf:cz=0
*_u8(a,uint32(f+bd))=uint8(cz)
goto x
be:base.MemoryCopy(m,bd,A,f)
goto bf
bb:B=Fn38022(m,J+17)
a=m.M
if B==0{goto bg
}
if n<=0{K=B
goto p
}
if n!=0{goto bh
}
bi:cA=0
*_u8(a,uint32(B+n))=uint8(cA)
K=B
goto p
bg:am= -5
goto v
bh:base.MemoryCopy(m,B,t,n)
goto bi
bc:cB=Fn38025(m,t,be)
a=m.M
al=cB
goto bd
a6:base.MemoryCopy(m,bf,A,f)
goto a7
a8:base.MemoryCopy(m,bg,A,f)
goto a9
Z:cJ=m.G0
cK=m.G4
if cJ-cK<65536{goto bj
}
cL=m.G0
m.G0=cL-32
if d==0{goto c
}
cM= *_i32(a,uint32(d))
switch cM{case 0:goto bk
case 1:goto bl
default:case 3:goto bm
case 4:goto bn
case 5:goto bo
case 6:goto bp
case 7,8:goto bq
}
c:cP=m.G0
m.G0=cP+32
Fn38023(m,d)
a=m.M
goto aa
bj:base.Wasm_trap_unreachable()
for{}
f:Fn38023(m,u)
a=m.M
goto c
bp:aw= *_i32(a,uint32(d)+12)
if aw!=0{goto br
}
bs:ax= *_i32(a,uint32(d)+32)
if ax==0{goto c
}
Fn36136(m,ax)
a=m.M
u=ax
goto f
bn:av= *_i32(a,uint32(d)+12)
if av==0{goto c
}
Fn36136(m,av)
a=m.M
u=av
goto f
bm:bq= *_i32(a,uint32(d)+40)
if bq==0{goto c
}
u=bq
goto f
bo:as= *_i32(a,uint32(d)+12)
if as!=0{goto bt
}
bu:cO= *_i32(a,uint32(d)+16)
if cO!=3{goto c
}
at= *_i32(a,uint32(d)+20)
if at!=0{goto bv
}
bw:au= *_i32(a,uint32(d)+24)
if au==0{goto c
}
Fn36136(m,au)
a=m.M
u=au
goto f
bl:O= *_i32(a,uint32(d)+48)
if O==0{goto c
}
bp= *_i32(a,uint32(O))
if bp==0{u=O
goto f
}
Fn38023(m,bp)
a=m.M
u=O
goto f
bq:aq= *_i32(a,uint32(d)+12)
if aq!=0{goto bx
}
by:bn= *_i32(a,uint32(d)+16)
if bn==0{goto c
}
N=bn
bz:bo= *_i32(a,uint32(N)+16)
ar= *_i32(a,uint32(N)+12)
if ar!=0{goto bA
}
bB:Fn38023(m,N)
a=m.M
if bo!=0{N=bo
goto bz
}
goto c
bk:cN= *_i32(a,uint32(d)+48)
if cN==0{goto c
}
ap= *_i32(a,uint32(d)+12)
if ap==0{goto c
}
if ap!=d+24{u=ap
goto f
}
goto c
bx:Fn36136(m,aq)
a=m.M
Fn38023(m,aq)
a=m.M
goto by
bA:Fn36136(m,ar)
a=m.M
Fn38023(m,ar)
a=m.M
goto bB
bt:Fn36136(m,as)
a=m.M
Fn38023(m,as)
a=m.M
goto bu
bv:Fn36136(m,at)
a=m.M
Fn38023(m,at)
a=m.M
goto bw
br:Fn36136(m,aw)
a=m.M
Fn38023(m,aw)
a=m.M
goto bs
T:base.Wasm_trap_unreachable()
for{}
U:if j==0{Q=az
goto m
}
*_i32(a,uint32(j))=ay
cT= *_i32(a,uint32(bs))
*_i32(a,uint32(j)+12)=cT
goto W
V:Fn36136(m,j)
a=m.M
Fn38023(m,j)
a=m.M
bv=0
goto X
K:base.Wasm_trap_unreachable()
for{}
g:Fn38023(m,v)
a=m.M
goto a
Q:aI= *_i32(a,uint32(c)+12)
if aI!=0{goto bC
}
bD:aJ= *_i32(a,uint32(c)+32)
if aJ==0{goto a
}
Fn36136(m,aJ)
a=m.M
v=aJ
goto g
O:aH= *_i32(a,uint32(c)+12)
if aH==0{goto a
}
Fn36136(m,aH)
a=m.M
v=aH
goto g
N:bA= *_i32(a,uint32(c)+40)
if bA==0{goto a
}
v=bA
goto g
P:aE= *_i32(a,uint32(c)+12)
if aE!=0{goto bE
}
bF:c3= *_i32(a,uint32(c)+16)
if c3!=3{goto a
}
aF= *_i32(a,uint32(c)+20)
if aF!=0{goto bG
}
bH:aG= *_i32(a,uint32(c)+24)
if aG==0{goto a
}
Fn36136(m,aG)
a=m.M
v=aG
goto g
M:S= *_i32(a,uint32(c)+48)
if S==0{goto a
}
bz= *_i32(a,uint32(S))
if bz==0{v=S
goto g
}
Fn38023(m,bz)
a=m.M
v=S
goto g
R:aC= *_i32(a,uint32(c)+12)
if aC!=0{goto bI
}
bJ:bx= *_i32(a,uint32(c)+16)
if bx==0{goto a
}
R=bx
bK:by= *_i32(a,uint32(R)+16)
aD= *_i32(a,uint32(R)+12)
if aD!=0{goto bL
}
bM:Fn38023(m,R)
a=m.M
if by!=0{R=by
goto bK
}
goto a
L:c2= *_i32(a,uint32(c)+48)
if c2==0{goto a
}
aB= *_i32(a,uint32(c)+12)
if aB==0{goto a
}
if aB!=c+24{v=aB
goto g
}
goto a
bI:Fn36136(m,aC)
a=m.M
Fn38023(m,aC)
a=m.M
goto bJ
bL:Fn36136(m,aD)
a=m.M
Fn38023(m,aD)
a=m.M
goto bM
bE:Fn36136(m,aE)
a=m.M
Fn38023(m,aE)
a=m.M
goto bF
bG:Fn36136(m,aF)
a=m.M
Fn38023(m,aF)
a=m.M
goto bH
bC:Fn36136(m,aI)
a=m.M
Fn38023(m,aI)
a=m.M
goto bD
}
func Fn36969(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,e,I,J,K,L,N,w,O,P,x,Q,R,S int32
var T,U,V,y,W,z int32
var f,A,g,l,n,b,h,c,i,u,d,B,v,o,p,C int64
var X,j,Y,k,Z,q,aa,r,ab,ac,s,az,ad,D,E,ae int64
var af,ag,ah,ai,aj,ak,aA,al,am,t,aB,an,ao,aC,ap,aq int64
var ar,aD,as,at,au,aE,aF,av,aw,aG,ax,ay,aH,aI int64
F=24
G=12
H= *_i32(a,uint32(l1+G))
e=1
f=base.I64_extend_i32_s(H<<(uint(e)%32))
A=base.I64_extend_i32_s(H)
I=16
J= *_i32(a,uint32(l1+I))
g=base.I64_extend_i32_s(J)
K=8
L= *_i32(a,uint32(l1+K))
l=base.I64_extend_i32_s(L<<(uint(e)%32))
N=20
w= *_i32(a,uint32(l1+N))
n=base.I64_extend_i32_s(w<<(uint(e)%32))
O=4
P= *_i32(a,uint32(l1+O))
b=base.I64_extend_i32_s(P<<(uint(e)%32))
x= *_i32(a,uint32(l1+F))
h=base.I64_extend_i32_s(x)
Q= *_i32(a,uint32(l1))
c=base.I64_extend_i32_s(Q<<(uint(e)%32))
R=32
S= *_i32(a,uint32(l1+R))
T=19
i=base.I64_extend_i32_s(S*T)
u=base.I64_extend_i32_s(S)
U=36
V= *_i32(a,uint32(l1+U))
y=38
d=base.I64_extend_i32_s(V*y)
W=28
z= *_i32(a,uint32(l1+W))
B=base.I64_extend_i32_s(z<<(uint(e)%32))
v=base.I64_extend_i32_s(w)
o=base.I64_extend_i32_s(L)
p=base.I64_extend_i32_s(z*y)
C=base.I64_extend_i32_s(z)
X=b*f+o*o+c*g+p*C+i*base.I64_extend_i32_s(x<<(uint(e)%32))+d*n
j=33554432
Y=X+j
k=26
Z=b*g+l*A+v*c+i*B+d*h+Y>>(uint(k)%64)
q=16777216
aa=Z+q
r=25
ab=f*A+g*l+n*b+h*c+i*u+d*B+aa>>(uint(r)%64)
ac=ab+j
s=4227858432
az=ab-ac&s
*_u32(a,uint32(l0+F))=uint32(az)
ad=base.I64_extend_i32_s(P)
D=base.I64_extend_i32_s(x*T)
E=base.I64_extend_i32_s(J<<(uint(e)%32))
ae=base.I64_extend_i32_s(Q)
af=base.I64_extend_i32_s(w*y)*v+ae*ae+D*E+f*p+i*l+b*d
ag=af+j
ah=n*D+c*ad+g*p+i*f+d*o+ag>>(uint(k)%64)
ai=ah+q
aj=c*o+b*ad+D*h+n*p+i*E+d*f+ai>>(uint(r)%64)
ak=aj+j
aA=aj-ak&s
*_u32(a,uint32(l0+K))=uint32(aA)
al=l*v+g*f+b*h+c*C+d*u+ac>>(uint(k)%64)
am=al+q
t=4261412864
aB=al-am&t
*_u32(a,uint32(l0+W))=uint32(aB)
an=c*A+b*o+h*p+i*n+d*g+ak>>(uint(k)%64)
ao=an+q
aC=an-ao&t
*_u32(a,uint32(l0+G))=uint32(aC)
ap=base.I64_extend_i32_s(V)
aq=h*l+g*g+f*n+b*B+c*u+d*ap+am>>(uint(r)%64)
ar=aq+j
aD=aq-ar&s
*_u32(a,uint32(l0+R))=uint32(aD)
as= -67108864
at=X-Y&as+ao>>(uint(r)%64)
au=at+j
aE=Z-aa&t+int64(uint64(au)>>(uint(k)%64))
*_u32(a,uint32(l0+N))=uint32(aE)
aF=at-au&s
*_u32(a,uint32(l0+I))=uint32(aF)
av=f*h+v*E+l*C+b*u+c*ap+ar>>(uint(k)%64)
aw=av+q
aG=av-aw&t
*_u32(a,uint32(l0+U))=uint32(aG)
ax=af-ag&as+aw>>(uint(r)%64)*19
ay=ax+j
aH=ah-ai&t+int64(uint64(ay)>>(uint(k)%64))
*_u32(a,uint32(l0+O))=uint32(aH)
aI=ax-ay&s
*_u32(a,uint32(l0))=uint32(aI)
return
}
func Fn37131(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,ax,S,D,T,U,E,A,n,i,B,u,F,V,ay,az int32
var aA,j,W,X,v,aB,C,aC,aD,Y,aE,aF,aG,aH,o,w int32
var aI,aJ,aK,aL,aM,Z,f,aa,aN,aO,ab,p,ac,l,aP,aQ int32
var aR,aS,aT,aU,aV,aW,ad,x,aX,G,c,ae,af,q,aY,aZ int32
var a0,a1,a2,a3,a4,ag,r,a5,a6,a7,a8,a9,ba,bb,H,bc int32
var b,ah,I,ai,bd,be,J,bf,K,aj,s,bg,bh,bi,bj,bk int32
var bl,bm,bn,bo,ak,bp,bq,al,br,am,bs,an,bt,bu,bv,bw int32
var ao,L,ap,bx,by,N,bz,O,t,P,aq,Q,ar,as,y,e int32
var R,bA,g,at,bB,z,d,au,av,bC,h,aw float32
k=0
if l0==k{e=k
goto a
}
if l1==0{e=k
goto a
}
if l2==0{goto v
}
if l2!=0{goto w
}
x:E=0
j:A=E
y:if A==0{e=k
goto a
}
if l2==A{e=k
goto a
}
n=k
i=A
B=k
z:u= *_i32(a,uint32(i)+40)
if u==0{j=B
goto h
}
F= *_i32(a,uint32(l1)+4)
if 20<uint32(F){e=n
goto a
}
V=int32(1)<<(uint(F)%32)
if V&2097016!=0{j=B
goto h
}
if V&132==0{goto A
}
B:aA= *_i32(a,uint32(l1)+8)
j=aA
h:R=float32(-1.2345789e+07)
if j==0{f=n
g=R
goto i
}
W= *_i32(a,uint32(l0)+56)
X= *_i32(a,uint32(l0)+60)
v=0
aB=m.G0
C=aB-16
m.G0=C
if u==v{o=v
goto f
}
if j==0{o=v
goto f
}
aC= *_i32(a,uint32(u)+4)
if aC==0{o=v
goto f
}
aD= *_i32(a,uint32(u)+16)
Y=0
aE=Fn15169(m,aD,j,W,X,Y)
a=m.M
aF=Fn15170(m,u,j,W,X,aE,C+12)
a=m.M
aG= *_i32(a,uint32(C)+12)
if aG==Y{o=v
goto f
}
aH= *_i32(a,uint32(aF)+16)
o=aH
f:m.G0=C+16
if o==0{f=n
g=R
goto i
}
w=o
C:aI= *_i32(a,uint32(l0)+56)
aJ= *_i32(a,uint32(l0)+60)
aK=Fn37122(m,l0,w,l1,aI,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
if aK==1{goto D
}
Z= *_i32(a,uint32(w))
if Z!=0{w=Z
goto C
}
f=n
g=R
i:aa= *_i32(a,uint32(l1)+4)
switch aa-1{case 0:goto E
case 1:p=56
goto d
case 2,3:goto F
default:G=aa
c=f
d=g
case 6:goto G
case 7:goto H
case 8,12:goto I
}
J:if 13<uint32(G){b=c
h=d
goto b
}
ae=int32(1)<<(uint(G)%32)
if ae&8712==0{goto K
}
ag=i+52
L:r= *_i32(a,uint32(ag))
if r==0{b=c
h=d
goto b
}
if c==0{goto k
}
av= *_f32(a,uint32(r)+4)
if base.F32_gt(av,d)!=0{goto k
}
if base.F32_ne(d,av)!=0{b=c
h=d
goto b
}
a5= *_i32(a,uint32(r)+20)
a6= *_i32(a,uint32(a5)+76)
a7= *_i32(a,uint32(c)+76)
if a6<=a7{b=c
h=d
goto b
}
k:a8= *_i32(a,uint32(l0)+56)
a9= *_i32(a,uint32(l0)+60)
ba=Fn37122(m,l0,r,l1,a8,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
if ba!=1{ag=r
goto L
}
H=r
M:bC= *_f32(a,uint32(H)+4)
bc= *_i32(a,uint32(H)+20)
b=bc
h=bC
b:ah=0
I= *_i32(a,uint32(l1)+4)
if 13<uint32(I){J=ah
goto l
}
ai=int32(1)<<(uint(I)%32)
if ai&410==0{goto N
}
be=int32(*_u16(a,uint32(l1)+58))
J=int32(uint32(be)>>12)
l:K=J
m:if K&1!=0{goto O
}
bo= *_i32(a,uint32(l0)+220)
if bo==0{t=b
goto e
}
ak= *_i32(a,uint32(l0)+68)
if ak!=0{goto P
}
al= *_i32(a,uint32(l1)+32)
br= *_i32(a,uint32(al))
if br==0{goto Q
}
an=0
bt= *_i32(a,uint32(l0)+100)
Fn37099(m,l0,an,bt,9812347,an)
a=m.M
bu=m.ExcPending
if bu!=0{goto c
}
*_i32(a,uint32(l0)+92)=2
return 0
a:return e
v:ax= *_i32(a,uint32(l0))
A=ax
goto y
w:S= *_i32(a,uint32(l2)+8)
if S!=0{E=S
goto j
}
D=l2
R:T= *_i32(a,uint32(D)+4)
if T!=0{E=T
goto j
}
U= *_i32(a,uint32(D))
if U!=0{D=U
goto R
}
goto x
S:e=P
goto a
A:if F!=1{e=n
goto a
}
ay= *_i32(a,uint32(l1)+8)
az=int32(*_u8(a,uint32(ay)))
if az==32{j=B
goto h
}
goto B
c:return 0
D:bA= *_f32(a,uint32(w)+4)
aM= *_i32(a,uint32(w)+20)
f=aM
g=bA
goto i
d:ac= *_i32(a,uint32(i+p))
if ac==0{x=f
z=g
goto g
}
l=ac
T:if f==0{goto n
}
at= *_f32(a,uint32(l)+4)
if base.F32_gt(at,g)!=0{goto n
}
if base.F32_ne(g,at)!=0{x=f
z=g
goto g
}
aP= *_i32(a,uint32(l)+20)
aQ= *_i32(a,uint32(aP)+76)
aR= *_i32(a,uint32(f)+76)
if aQ<=aR{x=f
z=g
goto g
}
n:aS= *_i32(a,uint32(l0)+56)
aT= *_i32(a,uint32(l0)+60)
aU=Fn37122(m,l0,l,l1,aS,aT)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
if aU==1{goto U
}
ad= *_i32(a,uint32(l))
if ad!=0{l=ad
goto T
}
x=f
z=g
g:aX= *_i32(a,uint32(l1)+4)
G=aX
c=x
d=z
goto J
H:p=72
goto d
F:p=64
goto d
I:p=44
goto d
G:p=68
goto d
E:aN= *_i32(a,uint32(l1)+8)
aO=int32(*_u8(a,uint32(aN)))
if aO==32{goto V
}
ab=52
W:p=ab
goto d
V:ab=44
goto W
U:bB= *_f32(a,uint32(l)+4)
aW= *_i32(a,uint32(l)+20)
x=aW
z=bB
goto g
K:if ae&384==0{b=c
h=d
goto b
}
af=i+52
X:q= *_i32(a,uint32(af))
if q==0{b=c
h=d
goto b
}
if c==0{goto o
}
au= *_f32(a,uint32(q)+4)
if base.F32_gt(au,d)!=0{goto o
}
if base.F32_ne(d,au)!=0{b=c
h=d
goto b
}
aY= *_i32(a,uint32(q)+20)
aZ= *_i32(a,uint32(aY)+76)
a0= *_i32(a,uint32(c)+76)
if aZ<=a0{b=c
h=d
goto b
}
o:a1= *_i32(a,uint32(l0)+56)
a2= *_i32(a,uint32(l0)+60)
a3=Fn37122(m,l0,q,l1,a1,a2)
a=m.M
a4=m.ExcPending
if a4!=0{goto c
}
if a3!=1{af=q
goto X
}
H=q
goto M
Y:if t!=0{e=t
goto a
}
P=0
if i!=0{goto Z
}
p:y=0
q:if y==0{e=P
goto a
}
if l2!=y{n=P
i=y
B=j
goto z
}
goto S
e:goto Y
aa:bf= *_i32(a,uint32(l1)+92)
K=bf>>27
goto m
N:if ai&8704!=0{goto aa
}
if I!=2{J=ah
goto l
}
bd= *_i32(a,uint32(l1)+40)
K=int32(uint32(bd)>>27)
goto m
O:aj=i+48
ab:s= *_i32(a,uint32(aj))
if s==0{t=b
goto e
}
if b==0{goto r
}
aw= *_f32(a,uint32(s)+4)
if base.F32_gt(aw,h)!=0{goto r
}
if base.F32_ne(h,aw)!=0{e=b
goto a
}
bg= *_i32(a,uint32(s)+20)
bh= *_i32(a,uint32(bg)+76)
bi= *_i32(a,uint32(b)+76)
if bh<=bi{e=b
goto a
}
r:bj= *_i32(a,uint32(l0)+56)
bk= *_i32(a,uint32(l0)+60)
bl=Fn37122(m,l0,s,l1,bj,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto c
}
if bl!=1{aj=s
goto ab
}
bn= *_i32(a,uint32(s)+20)
t=bn
goto e
s:bv=Fn37156(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto c
}
if bv== -1{goto ac
}
ao=0
L= *_i32(a,uint32(l1)+4)
if 13<uint32(L){N=ao
goto t
}
ap=int32(1)<<(uint(L)%32)
if ap&410==0{goto ad
}
by=int32(*_u16(a,uint32(l1)+58))
N=int32(uint32(by)>>12)
t:O=N
u:if O&1!=0{goto b
}
t=b
goto e
P:bp= *_i32(a,uint32(ak)+24)
bq= *_i32(a,uint32(l0)+216)
if bq<=bp{t=b
goto e
}
goto s
Q:am=Fn37195(m,l0,al)
a=m.M
bs=m.ExcPending
if bs!=0{goto c
}
*_i32(a,uint32(l0)+68)=am
if am!=0{goto s
}
return 0
ac:return 0
ae:bz= *_i32(a,uint32(l1)+92)
O=bz>>27
goto u
ad:if ap&8704!=0{goto ae
}
if L!=2{N=ao
goto t
}
bx= *_i32(a,uint32(l1)+40)
O=int32(uint32(bx)>>27)
goto u
Z:aq= *_i32(a,uint32(i)+8)
if aq!=0{y=aq
goto q
}
Q=i
af:ar= *_i32(a,uint32(Q)+4)
if ar!=0{y=ar
goto q
}
as= *_i32(a,uint32(Q))
if as!=0{Q=as
goto af
}
goto p
goto p
}
func Fn37555(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,aJ,q,A,N,aK,c,B,aL,aM,b,aN,aO,k,aP int32
var aQ,O,P,aR,aS,Q,C,R,S,aT,d,T,U,D,r,l int32
var aU,aV,V,W,s,t,E,u,aW,aX,X,Y,v,Z,g,n int32
var aY,aZ,aa,w,a0,a1,a2,ab,ac,a3,ad,a4,ae,a5,F,af int32
var ag,ah,G,H,ai,aj,ak,e,h,al,f,am,a6,an,a7,a8 int32
var a9,ba,ao,o,bb,bc,ap,i,aq,x,j,ar,as,p,bd,at int32
var au,be,av,bf,aw,ax,bg,ay,bh,I,bi,bj,y,az,aA,aB int32
var aC,aD,bk,bl,bm,z,aE,aF,aG,aH,aI,bn,bo,J int32
K=0
L= *_i32(a,uint32(l0)+72)
aJ= *_i32(a,uint32(l0)+32)
q= *_i32(a,uint32(l0)+20)
A=aJ-q
if uint32(L)<=uint32(A){c=L
goto d
}
if 3<uint32(A){c=A
goto d
}
N=1
*_i32(a,uint32(l0)+20)=q+N
aK= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aK+N
return 0
d:B= *_i32(a,uint32(l0)+48)
aL= *_i32(a,uint32(l0)+64)
aM= *_i32(a,uint32(l0))
b=aM+q
aN=int32(*_u8(a,uint32(b)+2))
aO=int32(*_u8(a,uint32(b)))
k=2
aP= *_i32(a,uint32(aO<<(uint(k)%32))+uint32(_consts[179]))
aQ=int32(*_u8(a,uint32(b)+1))
O=aP^aQ
P=aN<<8^O
aR=int32(*_u8(a,uint32(b)+3))
aS= *_i32(a,uint32(aR<<(uint(k)%32))+uint32(_consts[179]))
Q=B+aL&(P^aS<<5)<<(uint(k)%32)
C= *_i32(a,uint32(Q)+uint32(_consts[180]))
R=B+O&1023<<(uint(k)%32)
S= *_i32(a,uint32(R))
aT= *_i32(a,uint32(l0)+16)
d=aT+q
*_i32(a,uint32(R))=d
T=B+P&65535<<(uint(k)%32)
U= *_i32(a,uint32(T)+uint32(_consts[181]))
*_i32(a,uint32(T)+uint32(_consts[181]))=d
*_i32(a,uint32(Q)+uint32(_consts[180]))=d
D=1
r=d-S
l= *_i32(a,uint32(l0)+60)
if uint32(l)<=uint32(r){s=D
t=K
E=D
goto e
}
aU=int32(*_u8(a,uint32(b-r)))
aV=int32(*_u8(a,uint32(b)))
if aU!=aV{s=D
t=K
E=1
goto e
}
V=2
*_i32(a,uint32(l1))=V
W=1
*_i32(a,uint32(l1)+4)=r-W
s=V
t=W
E=0
e:if S==U{goto b
}
u=d-U
if uint32(l)<=uint32(u){goto b
}
aW=int32(*_u8(a,uint32(b-u)))
aX=int32(*_u8(a,uint32(b)))
if aW!=aX{goto b
}
X=3
Y=1
*_i32(a,uint32(l1+t<<(uint(X)%32))+4)=u-Y
v=X
Z=0-u
g=t+Y
k:if uint32(c)<=uint32(v){w=v
goto f
}
n=v
l:aY=int32(*_u8(a,uint32(n+(b+Z))))
aZ=int32(*_u8(a,uint32(n+b)))
if aY!=aZ{w=n
goto f
}
aa=n+1
if c!=aa{n=aa
goto l
}
*_i32(a,uint32(l1+g<<3-8))=c
m:a0= *_i32(a,uint32(l0)+52)
a1= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(a0+a1<<2))=C
a2= *_i32(a,uint32(l0)+20)
ab=1
ac=a2+ab
*_i32(a,uint32(l0)+20)=ac
a3= *_i32(a,uint32(l0)+56)
ad=a3+ab
a4= *_i32(a,uint32(l0)+60)
if ad!=a4{goto n
}
ae=0
o: *_i32(a,uint32(l0)+56)=ae
a5= *_i32(a,uint32(l0)+16)
if a5+ac== -1{ay=g
goto g
}
J=g
h:return J
g:bh= *_i32(a,uint32(l0)+60)
I=bh^ -1
bi= *_i32(a,uint32(l0)+84)
if bi!=0{goto p
}
q:bl= *_i32(a,uint32(l0)+88)
if bl!=0{goto r
}
s:bo= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=bo-I
J=ay
goto h
i:ag= *_i32(a,uint32(l0)+68)
ah= *_i32(a,uint32(l0)+52)
G= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(ah+G<<2))=C
H=l1+af<<3
ai=d-C
if uint32(l)<=uint32(ai){p=H
goto a
}
if ag==0{p=H
goto a
}
aj=3
if uint32(F)<=uint32(aj){goto t
}
ak=F
u:e=ak
h=ai
al=ag
f=H
v:if uint32(G)<uint32(h){goto w
}
am=0
x:a6= *_i32(a,uint32(ah+(G-h)<<2+am<<2))
an=b-h
a7=int32(*_u8(a,uint32(an+e)))
a8=int32(*_u8(a,uint32(b+e)))
if a7!=a8{goto y
}
a9=int32(*_u8(a,uint32(an)))
ba=int32(*_u8(a,uint32(b)))
if a9!=ba{goto z
}
ao=1
if uint32(c)<2{i=ao
goto j
}
o=ao
A:bb=int32(*_u8(a,uint32(o+(b-h))))
bc=int32(*_u8(a,uint32(o+b)))
if bb!=bc{i=o
goto j
}
ap=o+1
if c!=ap{o=ap
goto A
}
i=c
j:if uint32(i)<=uint32(e){goto B
}
*_i32(a,uint32(f))=i
*_i32(a,uint32(f)+4)=h-1
aq=f+8
if i==c{p=aq
goto a
}
x=i
j=aq
c:ar=al-1
if ar==0{p=j
goto a
}
as=d-a6
if uint32(as)<uint32(l){e=x
h=as
al=ar
f=j
goto v
}
p=j
a:bd= *_i32(a,uint32(l0)+20)
at=1
au=bd+at
*_i32(a,uint32(l0)+20)=au
be= *_i32(a,uint32(l0)+56)
av=be+at
bf= *_i32(a,uint32(l0)+60)
if av!=bf{goto C
}
aw=0
D: *_i32(a,uint32(l0)+56)=aw
ax=(p-l1)>>3
bg= *_i32(a,uint32(l0)+16)
if bg+au!= -1{J=ax
goto h
}
ay=ax
goto g
b:if E!=0{F=s
af=0
goto i
}
v=s
Z=0-r
g=1
goto k
f: *_i32(a,uint32(l1+g<<3-8))=w
if w!=c{F=w
af=g
goto i
}
goto m
n:ae=ad
goto o
t:ak=aj
goto u
w:am=l
goto x
y:x=e
j=f
goto c
z:x=e
j=f
goto c
B:x=e
j=f
goto c
C:aw=av
goto D
p:bj= *_i32(a,uint32(l0)+48)
y=bj
az=0
E:aA= *_i32(a,uint32(y))
aB=aA-I
if uint32(aB)<=uint32(aA){goto F
}
aC=0
G: *_i32(a,uint32(y))=aC
aD=az+1
bk= *_i32(a,uint32(l0)+84)
if uint32(aD)<uint32(bk){y=y+4
az=aD
goto E
}
goto q
F:aC=aB
goto G
r:bm= *_i32(a,uint32(l0)+52)
z=bm
aE=0
H:aF= *_i32(a,uint32(z))
aG=aF-I
if uint32(aG)<=uint32(aF){goto I
}
aH=0
J: *_i32(a,uint32(z))=aH
aI=aE+1
bn= *_i32(a,uint32(l0)+88)
if uint32(aI)<uint32(bn){z=z+4
aE=aI
goto H
}
goto s
I:aH=aG
goto J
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
